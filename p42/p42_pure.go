//go:build !arm64 && !amd64

package p42

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p41"
	"sync/atomic"
	"unsafe"
)

func Fn784(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, eY, c, ao, eZ, e0, e1, e2, e3, e4, aa, e5, e6, e7, e8, cA int32
	var e9, cB, bI, ap, aZ, a0, a1, a2, fa, d, a3, fb, fc, fd, cC, fe int32
	var cD, ff, fg, fh, cE, fi, cF, cG, cH, l, cI, fj, fk, fl, fm, fn int32
	var fo, fp, fq, fr, fs, ft, fu, fv, fw, fx, fy, fz, fA, fB, fC, fD int32
	var fE, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, cJ, cK, H, n int32
	var o, e, g, h, f, O, G, aq, fQ, fR, fS, fT, fU, fV, ab, bJ int32
	var fW, fX, fY, fZ, cL, f0, bK, w, cM, f1, a4, cN, f2, f3, f4, f5 int32
	var f6, bL, f7, f8, ar, bM, f9, ga, gb, gc, gd, cO, ge, a5, cP, a6 int32
	var cQ, gf, gg, gh, gi, gj, gk, cR, a7, gl, cS, gm, as, cT, gn, gp int32
	var gq, gr, gs, bN, cU, gt, cV, cW, cX, gu, a8, cY, a9, cZ, gv, gw int32
	var gx, gy, gz, gA, ba, c0, gB, c1, gC, gD, bO, bP, gE, bQ, gF, bR int32
	var at, c2, gG, gH, gI, gJ, gK, bS, gL, gM, c3, c4, gN, bT, c5, c6 int32
	var gO, bU, bb, bV, c7, c8, I, ac, ad, au, c9, gP, bc, gQ, av, da int32
	var db, gR, dc, dd, aw, bd, gS, be, gT, bW, gU, de, bX, bY, bZ, df int32
	var dg, dh, b0, di, b1, W, P, ax, ay, gV, dj, dk, J, X, az, gW int32
	var gX, gY, gZ, g0, g1, ae, b2, g2, g3, g4, g5, dl, g6, b3, aA, bf int32
	var dm, g7, g8, g9, ha, hb, dn, hc, aB, do, hd, he, hf, hg, b4, hh int32
	var bg, hi, dp, hj, dq, Y, af, hk, bh, hl, dr, hm, ds, K, ag, D int32
	var Q, p, L, R, aC, hn, ho, hp, hq, hr, hs, ah, dt, ht, hu, hv int32
	var hw, du, hx, b5, aD, bi, dv, hy, hz, hA, hB, hC, aE, hD, hE, dw int32
	var b6, b7, aF, dx, dy, bj, hF, bk, dz, hG, dA, dB, dC, hH, aG, dD int32
	var bl, bm, dE, aH, dF, dG, b8, dH, bn, dI, hI, b9, dJ, dK, dL, dM int32
	var dN, dO, dP, dQ, aI, dR, hJ, hK, hL, hM, dS, dT, N, ca, Z, E int32
	var hN, S, dU, hO, dV, hP, cb, dW, hQ, cc, bo, hR, hS, cd, dX, dY int32
	var ce, cf, dZ, d0, d1, cg, d2, d3, d4, hT, aJ, hU, hV, hW, hX, hY int32
	var hZ, ai, ch, h0, h1, h2, h3, d5, h4, ci, aK, bp, d6, h5, h6, h7 int32
	var h8, h9, cj, ia, ib, aL, ck, ic, id, ie, ig, ih, d7, F, aM, d8 int32
	var bq, br, d9, aN, ea, eb, cl, ec, cm, A, cn, B, ii, aO, ij, ik int32
	var il, im, in, io, aj, ed, ip, iq, ir, is, ee, it, ef, bs, bt, eg int32
	var iu, iv, iw, ix, iy, eh, iz, aP, ei, iA, iB, iC, iD, iE, T, bu int32
	var aQ, iF, iG, iH, iI, iJ, iK, ak, ej, iL, iM, iN, iO, ek, iP, el int32
	var bv, bw, em, iQ, iR, iS, iT, iU, co, iV, iW, en, cp, cq, aR, eo int32
	var ep, bx, iX, by, eq, bz, er, iY, cr, es, bA, et, iZ, i0, i1, i2 int32
	var i3, i4, eu, cs, ev, i5, ew, aS, ex, i6, i7, i8, i9, ja, ey, ct int32
	var cu, jb, jc, q, x, y, r, s, t, u, z, ez, al, i, U, C int32
	var v, jd, eA, eB, V, cv, aT, je, jf, jg, jh, ji, jj, am, eC, jk int32
	var jl, jm, jn, eD, jo, eE, cw, bB, eF, jp, jq, jr, js, jt, eG, ju int32
	var jv, eH, jw, aU, eI, jx, jy, jz, jA, eJ, jB, eK, eL, bC, jC, cx int32
	var eM, bD, bE, bF, jD, jE, eN, eO, eP, jF, bG, jG, cy, jH, eQ, cz int32
	var bH, eR, jI, eS, eT, jJ, eU, eV, eW, jK, j, k, jL, aV, aW, aX int32
	var jM, jN, jO, jP, jQ, jR, jS, jT, jU, jV, jW, eX int32
	var aY, jX, jY, jZ, j0 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = gr, gJ, gT, gV, hg, hi, hl, hM, hS, iD, i9, jA, jG
	an = 0
	eY = m.G0
	c = eY - 496
	m.G0 = c
	ao = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ao == an {
		aa = 1
		goto i
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	e0 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if eZ != e0 {
		aa = 0
		goto i
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(ao)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+36))
	m.StepsLeft = b - 1
	e3 = m.T0[e2].(func(*base.Module, int32) int32)(m, ao)
	a = m.M
	b = m.StepsLeft
	if e3 != -1 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aa = 1
i:
	if l1 == 0 {
		goto S
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if e5 != e6 {
		goto T
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)+36))
	m.StepsLeft = b - 1
	cA = m.T0[e8].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	e9 = base.B2i32(cA == -1)
	if aa^e9 == 0 {
		goto j
	}
	if cA == -1 {
		goto U
	}
	cB = l1
V:
	bI = cB
u:
	ap = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ap
	aY = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ap
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aY
	aZ = c + 72
	a0 = c + 56
	a1 = c + 40
	a2 = c + 24
	fa = m.G0
	d = fa - 32
	m.G0 = d
	a3 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l2 != 0 {
		goto W
	}
	ff = 25946656
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ff
	fg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if fg != -1 {
		goto X
	}
Y:
	fh = *(*int32)(unsafe.Add(a, _consts[1]))
	cE = fh - 1
	fi = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	cF = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if uint32((fi-cF)>>2) <= uint32(cE) {
		goto k
	}
	cG = cE
	cH = cF
Z:
	l = *(*int32)(unsafe.Add(a, uint32(cH+cG<<2)))
	if l == 0 {
		goto k
	}
	cI = d + 12
	fj = *(*int32)(unsafe.Add(a, uint32(l)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+44))
	m.StepsLeft = b - 1
	m.T0[fk].(func(*base.Module, int32, int32))(m, cI, l)
	a = m.M
	b = m.StepsLeft
	fl = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c+92))) = fl
	fm = *(*int32)(unsafe.Add(a, uint32(l)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+32))
	m.StepsLeft = b - 1
	m.T0[fn].(func(*base.Module, int32, int32))(m, cI, l)
	a = m.M
	b = m.StepsLeft
	fo = int32(*(*int8)(unsafe.Add(a, uint32(a2)+11)))
	if fo < 0 {
		goto aa
	}
ab:
	fq = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(a2)+8)) = fq
	jX = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(a2))) = jX
	fr = *(*int32)(unsafe.Add(a, uint32(l)))
	fs = *(*int32)(unsafe.Add(a, uint32(fr)+28))
	m.StepsLeft = b - 1
	m.T0[fs].(func(*base.Module, int32, int32))(m, d+12, l)
	a = m.M
	b = m.StepsLeft
	ft = int32(*(*int8)(unsafe.Add(a, uint32(a1)+11)))
	if ft < 0 {
		goto ac
	}
ad:
	fv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = fv
	jY = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(a1))) = jY
	fw = *(*int32)(unsafe.Add(a, uint32(l)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)+12))
	m.StepsLeft = b - 1
	fy = m.T0[fx].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c+91))) = uint8(fy)
	fz = *(*int32)(unsafe.Add(a, uint32(l)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+16))
	m.StepsLeft = b - 1
	fB = m.T0[fA].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(c+90))) = uint8(fB)
	fC = *(*int32)(unsafe.Add(a, uint32(l)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)+20))
	m.StepsLeft = b - 1
	m.T0[fD].(func(*base.Module, int32, int32))(m, d+12, l)
	a = m.M
	b = m.StepsLeft
	fE = int32(*(*int8)(unsafe.Add(a, uint32(aZ)+11)))
	if fE < 0 {
		goto ae
	}
af:
	fG = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aZ)+8)) = fG
	jZ = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = jZ
	fH = *(*int32)(unsafe.Add(a, uint32(l)))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+24))
	m.StepsLeft = b - 1
	m.T0[fI].(func(*base.Module, int32, int32))(m, d+12, l)
	a = m.M
	b = m.StepsLeft
	fJ = int32(*(*int8)(unsafe.Add(a, uint32(a0)+11)))
	if fJ < 0 {
		goto ag
	}
ah:
	fL = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(a0)+8)) = fL
	j0 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(a0))) = j0
	fM = *(*int32)(unsafe.Add(a, uint32(l)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+36))
	m.StepsLeft = b - 1
	fO = m.T0[fN].(func(*base.Module, int32) int32)(m, l)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+4))) = fO
	m.G0 = d + 32
	fP = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = fP
	cJ = l4 & 512
	cK = c + 96
	H = bI
	n = c + 496
	o = l10
	e = cK
	g = cK
	h = an
	f = 187
	O = an
	G = an
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aq == 0 {
		ab = 1
		goto l
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if fQ != fR {
		ab = 0
		goto l
	}
	fS = *(*int32)(unsafe.Add(a, uint32(aq)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+36))
	m.StepsLeft = b - 1
	fU = m.T0[fT].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	b = m.StepsLeft
	if fU != -1 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ab = 1
l:
	if H == 0 {
		goto ak
	}
	fW = *(*int32)(unsafe.Add(a, uint32(H)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if fW != fX {
		goto al
	}
	fY = *(*int32)(unsafe.Add(a, uint32(H)))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY)+36))
	m.StepsLeft = b - 1
	cL = m.T0[fZ].(func(*base.Module, int32) int32)(m, H)
	a = m.M
	b = m.StepsLeft
	f0 = base.B2i32(cL == -1)
	if cL == -1 {
		goto am
	}
	bK = H
an:
	if ab == f0 {
		al = bK
		i = e
		U = g
		C = h
		v = f
		goto d
	}
	w = bK
v:
	cM = c + 92 + O
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	switch f1 {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	case 3:
		goto ar
	case 4:
		goto as
	default:
		q = w
		x = n
		y = o
		r = e
		s = g
		t = h
		u = f
		z = G
	}
b:
	ez = O + 1
	if ez != 4 {
		H = q
		n = x
		o = y
		e = r
		g = s
		h = t
		f = u
		O = ez
		G = z
		goto ai
	}
	al = q
	i = r
	U = s
	C = t
	v = u
d:
	if C == 0 {
		goto w
	}
	jd = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eA = int32(*(*int8)(unsafe.Add(a, uint32(C)+11)))
	if eA < 0 {
		goto at
	}
	eB = eA
au:
	if uint32(eB) < 2 {
		goto w
	}
	V = al
	cv = 1
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aT == 0 {
		am = 1
		goto m
	}
	je = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	jf = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if je != jf {
		am = 0
		goto m
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aT)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+36))
	m.StepsLeft = b - 1
	ji = m.T0[jh].(func(*base.Module, int32) int32)(m, aT)
	a = m.M
	b = m.StepsLeft
	if ji != -1 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	am = 1
m:
	if V == 0 {
		goto ax
	}
	jk = *(*int32)(unsafe.Add(a, uint32(V)+12))
	jl = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if jk != jl {
		goto ay
	}
	jm = *(*int32)(unsafe.Add(a, uint32(V)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)+36))
	m.StepsLeft = b - 1
	eD = m.T0[jn].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	b = m.StepsLeft
	jo = base.B2i32(eD == -1)
	if am == jo {
		j = i
		k = v
		goto a
	}
	if eD == -1 {
		goto az
	}
	eE = V
aA:
	cw = eE
x:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)))
	eF = *(*int32)(unsafe.Add(a, uint32(bB)+12))
	jp = *(*int32)(unsafe.Add(a, uint32(bB)+16))
	if eF == jp {
		goto aB
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(eF))))
	eG = jt
aC:
	ju = *(*int32)(unsafe.Add(a, uint32(C)))
	jv = int32(*(*int8)(unsafe.Add(a, uint32(C)+11)))
	if jv < 0 {
		goto aD
	}
	eH = C
aE:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(eH+cv))))
	if jw != eG&255 {
		j = i
		k = v
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	eI = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	jx = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if eI == jx {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = eI + 1
aG:
	eJ = cv + 1
	jB = *(*int32)(unsafe.Add(a, uint32(C)+4))
	eK = int32(*(*int8)(unsafe.Add(a, uint32(C)+11)))
	if eK < 0 {
		goto aH
	}
	eL = eK
aI:
	if uint32(eJ) < uint32(eL) {
		V = cw
		cv = eJ
		goto av
	}
w:
	bC = 1
	if base.B2i32(i == U)|base.B2i32(U-i < 5) != 0 {
		aV = i
		aW = bC
		aX = v
		goto g
	}
	jC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cx = int32(*(*int8)(unsafe.Add(a, uint32(c)+83)))
	if cx < 0 {
		goto aJ
	}
	eM = cx
aK:
	if eM == 0 {
		aV = i
		aW = bC
		aX = v
		goto g
	}
	bD = U - 4
	if uint32(i) < uint32(bD) {
		goto aL
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if cx < 0 {
		goto aM
	}
	eU = c + 72
aN:
	eV = eU
aO:
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if 125 < uint32((eW-1)&255) {
		aV = i
		aW = bC
		aX = v
		goto g
	}
	jK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if uint32(jK-1) < uint32(eW) {
		aV = i
		aW = bC
		aX = v
		goto g
	}
	j = i
	k = v
a:
	jL = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = jL | 4
	aV = j
	aW = 0
	aX = k
g:
	jM = int32(*(*int8)(unsafe.Add(a, uint32(c)+19)))
	if jM < 0 {
		goto aP
	}
aQ:
	jO = int32(*(*int8)(unsafe.Add(a, uint32(c)+35)))
	if jO < 0 {
		goto aR
	}
aS:
	jQ = int32(*(*int8)(unsafe.Add(a, uint32(c)+51)))
	if jQ < 0 {
		goto aT
	}
aU:
	jS = int32(*(*int8)(unsafe.Add(a, uint32(c)+67)))
	if jS < 0 {
		goto aV
	}
aW:
	jU = int32(*(*int8)(unsafe.Add(a, uint32(c)+83)))
	if jU < 0 {
		goto aX
	}
aY:
	m.StepsLeft = b - 1
	m.T0[aX].(func(*base.Module, int32))(m, aV)
	a = m.M
	b = m.StepsLeft
	eX = aW
aZ:
	m.G0 = c + 496
	m.StepsLeft = b
	return eX
R:
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = base.B2i32(e4 == 0)
	goto i
j:
	jW = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = jW | 4
	eX = an
	goto aZ
S:
	if aa != 0 {
		goto j
	}
	bI = 0
	goto u
T:
	if aa != 0 {
		bI = l1
		goto u
	}
	goto j
U:
	cB = 0
	goto V
k:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	fb = 25946664
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fb
	fc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	if fc != -1 {
		goto a0
	}
a1:
	fd = *(*int32)(unsafe.Add(a, _consts[3]))
	cC = fd - 1
	fe = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	cD = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if uint32((fe-cD)>>2) <= uint32(cC) {
		goto k
	}
	cG = cC
	cH = cD
	goto Z
a0:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946664, d+28, 186)
	a = m.M
	b = m.StepsLeft
	goto a1
X:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946656, d+28, 186)
	a = m.M
	b = m.StepsLeft
	goto Y
aa:
	fp = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.StepsLeft = b - 1
	Fn1062(m, fp)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	fu = *(*int32)(unsafe.Add(a, uint32(a1)))
	m.StepsLeft = b - 1
	Fn1062(m, fu)
	a = m.M
	b = m.StepsLeft
	goto ad
ae:
	fF = *(*int32)(unsafe.Add(a, uint32(aZ)))
	m.StepsLeft = b - 1
	Fn1062(m, fF)
	a = m.M
	b = m.StepsLeft
	goto af
ag:
	fK = *(*int32)(unsafe.Add(a, uint32(a0)))
	m.StepsLeft = b - 1
	Fn1062(m, fK)
	a = m.M
	b = m.StepsLeft
	goto ah
c:
	m.StepsLeft = b - 1
	Fn624(m, 8518526, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	fV = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = base.B2i32(fV == 0)
	goto l
ak:
	bJ = 0
	if ab == bJ {
		w = bJ
		goto v
	}
	al = bJ
	i = e
	U = g
	C = h
	v = f
	goto d
al:
	if ab != 0 {
		w = H
		goto v
	}
	al = H
	i = e
	U = g
	C = h
	v = f
	goto d
am:
	bK = 0
	goto an
e:
	if p == L {
		goto a2
	}
	if ag == 0 {
		goto a3
	}
	if D != L {
		goto a4
	}
	aM = D - p
	if D == p {
		goto a5
	}
	d8 = aM << 1
a6:
	if 2147483647 <= uint32(aM) {
		goto a7
	}
	bq = d8
a8:
	if R == 187 {
		goto a9
	}
	m.StepsLeft = b - 1
	d9 = Fn1064(m, p, bq)
	a = m.M
	b = m.StepsLeft
	if d9 == 0 {
		goto c
	}
	aN = d9
y:
	ea = aN + bq&-4
	eb = aN
	cl = aM + aN
	ec = 188
ba:
	*(*int32)(unsafe.Add(a, uint32(cl))) = ag
	cm = ea
	A = eb
	cn = cl + 4
	B = ec
z:
	ii = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ii <= 0 {
		ct = F
		cu = Q
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aO == 0 {
		aj = 1
		goto n
	}
	ij = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	ik = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	if ij != ik {
		aj = 0
		goto n
	}
	il = *(*int32)(unsafe.Add(a, uint32(aO)))
	im = *(*int32)(unsafe.Add(a, uint32(il)+36))
	m.StepsLeft = b - 1
	in = m.T0[im].(func(*base.Module, int32) int32)(m, aO)
	a = m.M
	b = m.StepsLeft
	if in != -1 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aj = 1
n:
	if F == 0 {
		goto bc
	}
	ip = *(*int32)(unsafe.Add(a, uint32(F)+12))
	iq = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if ip != iq {
		goto bd
	}
	ir = *(*int32)(unsafe.Add(a, uint32(F)))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+36))
	m.StepsLeft = b - 1
	ee = m.T0[is].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	it = base.B2i32(ee == -1)
	if aj == it {
		j = A
		k = B
		goto a
	}
	if ee == -1 {
		goto be
	}
	ef = F
bf:
	bs = ef
B:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)))
	eg = *(*int32)(unsafe.Add(a, uint32(bt)+12))
	iu = *(*int32)(unsafe.Add(a, uint32(bt)+16))
	if eg == iu {
		goto bg
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	eh = iy
bh:
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+91)))
	if iz != eh&255 {
		j = A
		k = B
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	ei = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	iA = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	if ei == iA {
		goto bi
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = ei + 1
bj:
	iE = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if iE <= 0 {
		ct = bs
		cu = Q
		goto A
	}
	T = bs
	bu = Q
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aQ == 0 {
		ak = 1
		goto o
	}
	iF = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	iG = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if iF != iG {
		ak = 0
		goto o
	}
	iH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+36))
	m.StepsLeft = b - 1
	iJ = m.T0[iI].(func(*base.Module, int32) int32)(m, aQ)
	a = m.M
	b = m.StepsLeft
	if iJ != -1 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ak = 1
o:
	if T == 0 {
		goto bm
	}
	iL = *(*int32)(unsafe.Add(a, uint32(T)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if iL != iM {
		goto bn
	}
	iN = *(*int32)(unsafe.Add(a, uint32(T)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+36))
	m.StepsLeft = b - 1
	ek = m.T0[iO].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	b = m.StepsLeft
	iP = base.B2i32(ek == -1)
	if ak == iP {
		j = A
		k = B
		goto a
	}
	if ek == -1 {
		goto bo
	}
	el = T
bp:
	bv = el
C:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	em = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	iQ = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if em == iQ {
		goto bq
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	co = iU
br:
	if base.I32_extend8_s(co) < 0 {
		j = A
		k = B
		goto a
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(iV+co&255<<2))))
	if iW&64 == 0 {
		j = A
		k = B
		goto a
	}
	en = *(*int32)(unsafe.Add(a, uint32(l9)))
	if bu == en {
		goto bs
	}
	cr = bu
	es = en
bt:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	et = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(bA)+16))
	if et == iZ {
		goto bu
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	eu = i4
	cs = es
bv:
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(l9))) = cs + ev
	*(*uint8)(unsafe.Add(a, uint32(cs))) = uint8(eu)
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ew = i5 - ev
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ew
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	ex = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if ex == i6 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+12)) = ex + 1
	ey = ew
bx:
	if 0 < ey {
		T = bv
		bu = cr
		goto bk
	}
	ct = bv
	cu = cr
A:
	jb = *(*int32)(unsafe.Add(a, uint32(l9)))
	jc = *(*int32)(unsafe.Add(a, uint32(l8)))
	if jb == jc {
		j = A
		k = B
		goto a
	}
	q = ct
	x = cm
	y = cu
	r = A
	s = cn
	t = h
	u = B
	z = G
	goto b
D:
	N = w
	ca = dT
	Z = dS
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ca == 0 {
		goto by
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aJ == 0 {
		ai = 1
		goto p
	}
	hU = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	hV = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if hU != hV {
		ai = 0
		goto p
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aJ)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+36))
	m.StepsLeft = b - 1
	hY = m.T0[hX].(func(*base.Module, int32) int32)(m, aJ)
	a = m.M
	b = m.StepsLeft
	if hY != -1 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ai = 1
p:
	if N == 0 {
		goto bA
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if h0 != h1 {
		goto bB
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(N)))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+36))
	m.StepsLeft = b - 1
	d5 = m.T0[h3].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	h4 = base.B2i32(d5 == -1)
	if d5 == -1 {
		goto bC
	}
	ci = N
bD:
	if ai == h4 {
		q = ci
		x = n
		y = o
		r = e
		s = g
		t = h
		u = f
		z = Z
		goto b
	}
	aK = ci
F:
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	d6 = *(*int32)(unsafe.Add(a, uint32(bp)+12))
	h5 = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	if d6 == h5 {
		goto bE
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(d6))))
	cj = h9
bF:
	if base.I32_extend8_s(cj) < 0 {
		q = aK
		x = n
		y = o
		r = e
		s = g
		t = h
		u = f
		z = Z
		goto b
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(ia+cj&255<<2))))
	if ib&1 == 0 {
		q = aK
		x = n
		y = o
		r = e
		s = g
		t = h
		u = f
		z = Z
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)))
	ck = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	ic = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	if ck == ic {
		goto bG
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = ck + 1
	d7 = ih
bH:
	N = aK
	ca = 0
	Z = d7
	goto E
bI:
	dS = G
	dT = 1
	goto D
as:
	K = w
	ag = 0
	D = n
	Q = o
	p = e
	L = g
	R = f
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aC == 0 {
		ah = 1
		goto q
	}
	hn = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	ho = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if hn != ho {
		ah = 0
		goto q
	}
	hp = *(*int32)(unsafe.Add(a, uint32(aC)))
	hq = *(*int32)(unsafe.Add(a, uint32(hp)+36))
	m.StepsLeft = b - 1
	hr = m.T0[hq].(func(*base.Module, int32) int32)(m, aC)
	a = m.M
	b = m.StepsLeft
	if hr != -1 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ah = 1
q:
	if K == 0 {
		goto bL
	}
	ht = *(*int32)(unsafe.Add(a, uint32(K)+12))
	hu = *(*int32)(unsafe.Add(a, uint32(K)+16))
	if ht != hu {
		goto bM
	}
	hv = *(*int32)(unsafe.Add(a, uint32(K)))
	hw = *(*int32)(unsafe.Add(a, uint32(hv)+36))
	m.StepsLeft = b - 1
	du = m.T0[hw].(func(*base.Module, int32) int32)(m, K)
	a = m.M
	b = m.StepsLeft
	hx = base.B2i32(du == -1)
	if du == -1 {
		goto bN
	}
	b5 = K
bO:
	if ah == hx {
		F = b5
		goto e
	}
	aD = b5
G:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)))
	dv = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	hy = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	if dv == hy {
		goto bP
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	aE = hC
bQ:
	if base.I32_extend8_s(aE) < 0 {
		goto H
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(hD+aE&255<<2))))
	if hE&64 == 0 {
		goto H
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l9)))
	if dw != Q {
		b9 = dw
		dJ = Q
		goto I
	}
	b6 = 1
	b7 = *(*int32)(unsafe.Add(a, uint32(l8)))
	aF = Q - b7
	dx = aF << (uint(b6) % 32)
	if uint32(dx) <= uint32(b6) {
		goto bR
	}
	dy = dx
bS:
	if 2147483647 <= uint32(aF) {
		goto bT
	}
	bj = dy
bU:
	hF = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	if hF == 187 {
		goto bV
	}
	m.StepsLeft = b - 1
	dz = Fn1064(m, b7, bj)
	a = m.M
	b = m.StepsLeft
	if dz != 0 {
		bn = dz
		goto r
	}
	goto c
aq:
	if h|base.B2i32(uint32(O) < 2) == 0 {
		goto bW
	}
	bU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bb = int32(*(*int8)(unsafe.Add(a, uint32(c)+67)))
	if bb < 0 {
		goto bX
	}
	bV = c + 56
bY:
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if O == 0 {
		W = bV
		P = bb
		ax = c7
		ay = bU
		goto h
	}
	c8 = int32(uint32(bb) >> 31)
	I = bV
	ac = bb
	ad = c7
	au = bU
bZ:
	c9 = 1
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(cM-c9))))
	if uint32(c9) < uint32(gP) {
		W = I
		P = ac
		ax = ad
		ay = au
		goto h
	}
	if c8 != 0 {
		goto b0
	}
	bc = ac
b1:
	if bc == 0 {
		aw = I
		goto s
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	av = I
	da = bc
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	if db < 0 {
		aw = av
		goto s
	}
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ+db<<2))))
	if gR&1 == 0 {
		aw = av
		goto s
	}
	dc = 1
	dd = da - dc
	if dd != 0 {
		av = av + dc
		da = dd
		goto b2
	}
	aw = I + bc
s:
	bd = aw - I
	gS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	be = int32(*(*int8)(unsafe.Add(a, uint32(c)+19)))
	gT = base.B2i32(be < 0)
	if be < 0 {
		goto b3
	}
	bW = be
b4:
	if uint32(bW) < uint32(bd) {
		W = I
		P = ac
		ax = ad
		ay = au
		goto h
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if be < 0 {
		goto b5
	}
	de = c + 8
b6:
	bX = 0
	if bd == bX {
		b1 = bX
		goto J
	}
	bY = de + bW - bd
	bZ = I
	df = bd
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bZ))))
	if dg == dh {
		goto b8
	}
	b1 = dg - dh
J:
	if b1 != 0 {
		W = I
		P = ac
		ax = ad
		ay = au
		goto h
	}
	W = aw
	P = ac
	ax = ad
	ay = au
h:
	gV = base.B2i32(P < 0)
	if P < 0 {
		goto b9
	}
	dj = c + 56
ca:
	if P < 0 {
		goto cb
	}
	dk = P
cc:
	if W == dj+dk {
		Y = w
		af = W
		goto f
	}
	J = w
	X = W
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)))
	if az == 0 {
		ae = 1
		goto t
	}
	gW = *(*int32)(unsafe.Add(a, uint32(az)+12))
	gX = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if gW != gX {
		ae = 0
		goto t
	}
	gY = *(*int32)(unsafe.Add(a, uint32(az)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)+36))
	m.StepsLeft = b - 1
	g0 = m.T0[gZ].(func(*base.Module, int32) int32)(m, az)
	a = m.M
	b = m.StepsLeft
	if g0 != -1 {
		goto ce
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	ae = 1
t:
	if J == 0 {
		goto cf
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	g3 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	if g2 != g3 {
		goto cg
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(J)))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+36))
	m.StepsLeft = b - 1
	dl = m.T0[g5].(func(*base.Module, int32) int32)(m, J)
	a = m.M
	b = m.StepsLeft
	g6 = base.B2i32(dl == -1)
	if dl == -1 {
		goto ch
	}
	b3 = J
ci:
	if ae == g6 {
		Y = b3
		af = X
		goto f
	}
	aA = b3
K:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	dm = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	g7 = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if dm == g7 {
		goto cj
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	dn = hb
ck:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(X))))
	if hc != dn&255 {
		Y = aA
		af = X
		goto f
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	do = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	hd = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if do == hd {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = do + 1
cm:
	b4 = X + 1
	hh = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bg = int32(*(*int8)(unsafe.Add(a, uint32(c)+67)))
	hi = base.B2i32(bg < 0)
	if bg < 0 {
		goto cn
	}
	dp = c + 56
co:
	hj = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bg < 0 {
		goto cp
	}
	dq = bg
cq:
	if b4 != dp+dq {
		J = aA
		X = b4
		goto cd
	}
	Y = aA
	af = b4
f:
	if cJ == 0 {
		q = Y
		x = n
		y = o
		r = e
		s = g
		t = h
		u = f
		z = G
		goto b
	}
	hk = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bh = int32(*(*int8)(unsafe.Add(a, uint32(c)+67)))
	hl = base.B2i32(bh < 0)
	if bh < 0 {
		goto cr
	}
	dr = c + 56
cs:
	hm = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bh < 0 {
		goto ct
	}
	ds = bh
cu:
	if af == dr+ds {
		q = Y
		x = n
		y = o
		r = e
		s = g
		t = h
		u = f
		z = G
		goto b
	}
	j = e
	k = f
	goto a
ar:
	ge = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a5 = int32(*(*int8)(unsafe.Add(a, uint32(c)+51)))
	if a5 < 0 {
		goto cv
	}
	cP = a5
cw:
	if cP == 0 {
		cX = a5
		goto L
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cQ = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	gf = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	if cQ == gf {
		goto cx
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	cR = gk
	a7 = a5
cy:
	gl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if base.I32_extend8_s(a7) < 0 {
		goto cz
	}
	cS = c + 40
cA:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if gm != cR&255 {
		cX = a7
		goto L
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	cT = *(*int32)(unsafe.Add(a, uint32(as)+12))
	gn = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if cT == gn {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = cT + 1
	bN = a7
cC:
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(cU)
	gt = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if base.I32_extend8_s(bN) < cU {
		goto cD
	}
	cV = bN & 255
cE:
	if 1 < uint32(cV) {
		goto cF
	}
	cW = h
cG:
	q = w
	x = n
	y = o
	r = e
	s = g
	t = cW
	u = f
	z = G
	goto b
M:
	dS = cO
	dT = 0
	goto D
cH:
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(bM))))
	*(*int32)(unsafe.Add(a, uint32(ar)+12)) = bM + 1
	cO = gd
	goto M
ao:
	if O != 3 {
		goto bI
	}
	al = w
	i = e
	U = g
	C = h
	v = f
	goto d
ap:
	if O == 3 {
		al = w
		i = e
		U = g
		C = h
		v = f
		goto d
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cN = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if cN == f2 {
		goto cI
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	bL = f6
cJ:
	if base.I32_extend8_s(bL) < 0 {
		j = e
		k = f
		goto a
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7+bL&255<<2))))
	if f8&1 == 0 {
		j = e
		k = f
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)))
	bM = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if bM != f9 {
		goto cH
	}
	ga = *(*int32)(unsafe.Add(a, uint32(ar)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+40))
	m.StepsLeft = b - 1
	gc = m.T0[gb].(func(*base.Module, int32) int32)(m, ar)
	a = m.M
	b = m.StepsLeft
	cO = gc
	goto M
cI:
	f3 = *(*int32)(unsafe.Add(a, uint32(a4)))
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+36))
	m.StepsLeft = b - 1
	f5 = m.T0[f4].(func(*base.Module, int32) int32)(m, a4)
	a = m.M
	b = m.StepsLeft
	bL = f5
	goto cJ
L:
	gu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(c)+35)))
	if a8 < 0 {
		goto cK
	}
	cY = a8
cL:
	if cY != 0 {
		goto cM
	}
	bO = a8
	bP = cX
cN:
	gE = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if base.I32_extend8_s(bO) < 0 {
		goto cO
	}
	bQ = bO & 255
cP:
	gF = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if base.I32_extend8_s(bP) < 0 {
		goto cQ
	}
	bR = bP & 255
cR:
	if bR == 0 {
		goto cS
	}
	if bQ == 0 {
		goto N
	}
	j = e
	k = f
	goto a
cv:
	cP = ge
	goto cw
cx:
	gg = *(*int32)(unsafe.Add(a, uint32(a6)))
	gh = *(*int32)(unsafe.Add(a, uint32(gg)+36))
	m.StepsLeft = b - 1
	gi = m.T0[gh].(func(*base.Module, int32) int32)(m, a6)
	a = m.M
	b = m.StepsLeft
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	cR = gi
	a7 = gj
	goto cy
cz:
	cS = gl
	goto cA
cB:
	gp = *(*int32)(unsafe.Add(a, uint32(as)))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+40))
	m.StepsLeft = b - 1
	gr = m.T0[gq].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	b = m.StepsLeft
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	bN = gs
	goto cC
cD:
	cV = gt
	goto cE
cF:
	cW = c + 40
	goto cG
N:
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(base.B2i32(bR != 0))
	q = w
	x = n
	y = o
	r = e
	s = g
	t = h
	u = f
	z = G
	goto b
cS:
	if bQ == 0 {
		q = w
		x = n
		y = o
		r = e
		s = g
		t = h
		u = f
		z = G
		goto b
	}
	goto N
cT:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(at)+12))
	gG = *(*int32)(unsafe.Add(a, uint32(at)+16))
	if c2 == gG {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = c2 + 1
	bS = ba
cV:
	gL = 1
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(gL)
	gM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if base.I32_extend8_s(bS) < 0 {
		goto cW
	}
	c3 = bS & 255
cX:
	if 1 < uint32(c3) {
		goto cY
	}
	c4 = h
cZ:
	q = w
	x = n
	y = o
	r = e
	s = g
	t = c4
	u = f
	z = G
	goto b
cK:
	cY = gu
	goto cL
cM:
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	cZ = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	gv = *(*int32)(unsafe.Add(a, uint32(a9)+16))
	if cZ == gv {
		goto c0
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	ba = a8
	c0 = gA
c1:
	gB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if base.I32_extend8_s(ba) < 0 {
		goto c2
	}
	c1 = c + 24
c3:
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if gC == c0&255 {
		goto cT
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	bO = ba
	bP = gD
	goto cN
c0:
	gw = *(*int32)(unsafe.Add(a, uint32(a9)))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+36))
	m.StepsLeft = b - 1
	gy = m.T0[gx].(func(*base.Module, int32) int32)(m, a9)
	a = m.M
	b = m.StepsLeft
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	ba = gz
	c0 = gy
	goto c1
c2:
	c1 = gB
	goto c3
cO:
	bQ = gE
	goto cP
cQ:
	bR = gF
	goto cR
cU:
	gH = *(*int32)(unsafe.Add(a, uint32(at)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+40))
	m.StepsLeft = b - 1
	gJ = m.T0[gI].(func(*base.Module, int32) int32)(m, at)
	a = m.M
	b = m.StepsLeft
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	bS = gK
	goto cV
cW:
	c3 = gM
	goto cX
cY:
	c4 = c + 24
	goto cZ
bW:
	if cJ != 0 {
		goto c4
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+95)))
	if base.B2i32(O == 2)&base.B2i32(gN != 0) == 0 {
		q = w
		x = n
		y = o
		r = e
		s = g
		t = 0
		u = f
		z = G
		goto b
	}
c4:
	bT = int32(*(*int8)(unsafe.Add(a, uint32(c)+67)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bT < 0 {
		goto c5
	}
	c6 = c + 56
c6:
	gO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	c8 = int32(uint32(bT) >> 31)
	I = c6
	ac = bT
	ad = gO
	au = c5
	goto bZ
c5:
	c6 = c5
	goto c6
bX:
	bV = bU
	goto bY
b0:
	bc = ad
	goto b1
b3:
	bW = gS
	goto b4
b5:
	de = gU
	goto b6
b8:
	b0 = 1
	di = df - b0
	if di != 0 {
		bY = bY + b0
		bZ = bZ + b0
		df = di
		goto b7
	}
	b1 = bX
	goto J
b9:
	dj = ay
	goto ca
cb:
	dk = ax
	goto cc
ce:
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ae = base.B2i32(g1 == 0)
	goto t
cf:
	b2 = 0
	if ae == b2 {
		aA = b2
		goto K
	}
	Y = b2
	af = X
	goto f
cg:
	if ae != 0 {
		aA = J
		goto K
	}
	Y = J
	af = X
	goto f
ch:
	b3 = 0
	goto ci
cj:
	g8 = *(*int32)(unsafe.Add(a, uint32(bf)))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+36))
	m.StepsLeft = b - 1
	ha = m.T0[g9].(func(*base.Module, int32) int32)(m, bf)
	a = m.M
	b = m.StepsLeft
	dn = ha
	goto ck
cl:
	he = *(*int32)(unsafe.Add(a, uint32(aB)))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+40))
	m.StepsLeft = b - 1
	hg = m.T0[hf].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	b = m.StepsLeft
	goto cm
cn:
	dp = hh
	goto co
cp:
	dq = hj
	goto cq
cr:
	dr = hk
	goto cs
ct:
	ds = hm
	goto cu
bK:
	hs = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = base.B2i32(hs == 0)
	goto q
bL:
	dt = 0
	if ah != 0 {
		F = dt
		goto e
	}
	aD = dt
	goto G
bM:
	if ah != 0 {
		aD = K
		goto G
	}
	F = K
	goto e
bN:
	b5 = 0
	goto bO
O:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	dR = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if dR == hJ {
		goto c7
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = dR + 1
c8:
	K = aD
	ag = dQ
	D = dL
	Q = dM
	p = dN
	L = dO
	R = dP
	goto bJ
I:
	dK = 1
	*(*int32)(unsafe.Add(a, uint32(l9))) = b9 + dK
	*(*uint8)(unsafe.Add(a, uint32(b9))) = uint8(aE)
	dL = D
	dM = dJ
	dN = p
	dO = L
	dP = R
	dQ = ag + dK
	goto O
r:
	*(*int32)(unsafe.Add(a, uint32(l8))) = bn
	dI = aF + bn
	*(*int32)(unsafe.Add(a, uint32(l9))) = dI
	*(*int32)(unsafe.Add(a, uint32(l8)+4)) = 188
	hI = *(*int32)(unsafe.Add(a, uint32(l8)))
	b9 = dI
	dJ = hI + bj
	goto I
H:
	hG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	dA = int32(*(*int8)(unsafe.Add(a, uint32(c)+83)))
	if dA < 0 {
		goto c9
	}
	dB = dA
da:
	dC = 0
	if base.B2i32(dB == dC)|base.B2i32(ag == dC) != 0 {
		F = aD
		goto e
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+90)))
	if hH != aE&255 {
		F = aD
		goto e
	}
	if D == L {
		goto db
	}
	dF = D
	dG = p
	b8 = L
	dH = R
dc:
	*(*int32)(unsafe.Add(a, uint32(b8))) = ag
	dL = dF
	dM = Q
	dN = dG
	dO = b8 + 4
	dP = dH
	dQ = 0
	goto O
bP:
	hz = *(*int32)(unsafe.Add(a, uint32(bi)))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)+36))
	m.StepsLeft = b - 1
	hB = m.T0[hA].(func(*base.Module, int32) int32)(m, bi)
	a = m.M
	b = m.StepsLeft
	aE = hB
	goto bQ
bR:
	dy = b6
	goto bS
bT:
	bj = -1
	goto bU
bV:
	m.StepsLeft = b - 1
	bk = Fn1061(m, bj)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		goto c
	}
	if aF == 0 {
		bn = bk
		goto r
	}
	base.MemoryCopy(m, bk, b7, aF)
	bn = bk
	goto r
c9:
	dB = hG
	goto da
db:
	aG = D - p
	if D == p {
		goto dd
	}
	dD = aG << 1
de:
	if 2147483647 <= uint32(aG) {
		goto df
	}
	bl = dD
dg:
	if R == 187 {
		goto dh
	}
	m.StepsLeft = b - 1
	dE = Fn1064(m, p, bl)
	a = m.M
	b = m.StepsLeft
	if dE == 0 {
		goto c
	}
	aH = dE
P:
	dF = aH + bl&-4
	dG = aH
	b8 = aG + aH
	dH = 188
	goto dc
dd:
	dD = 4
	goto de
df:
	bl = -1
	goto dg
dh:
	m.StepsLeft = b - 1
	bm = Fn1061(m, bl)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		goto c
	}
	if aG == 0 {
		aH = bm
		goto P
	}
	base.MemoryCopy(m, bm, p, aG)
	aH = bm
	goto P
c7:
	hK = *(*int32)(unsafe.Add(a, uint32(aI)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+40))
	m.StepsLeft = b - 1
	hM = m.T0[hL].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	b = m.StepsLeft
	goto c8
by:
	E = c + 8
	hN = base.I32_extend8_s(Z)
	S = int32(*(*int8)(unsafe.Add(a, uint32(E)+11)))
	if 0 <= S {
		goto di
	}
	dV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	hP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	cb = hP & 2147483647
	dW = cb - 1
	if dV != dW {
		goto dj
	}
	if 2147483639 <= uint32(cb) {
		goto dk
	}
	cc = cb
	bo = dW
dl:
	hR = *(*int32)(unsafe.Add(a, uint32(E)+8))
	hS = base.B2i32(S < 0)
	if S < 0 {
		goto dm
	}
	cd = 10
dn:
	dX = cd << 1
	if uint32(dX) < uint32(cc) {
		goto do
	}
	dY = dX
dp:
	if 1073741811 < uint32(cd) {
		goto dq
	}
	ce = dY&2147483640 + 8
dr:
	m.StepsLeft = b - 1
	cf = Fn909(m, ce)
	a = m.M
	b = m.StepsLeft
	dZ = *(*int32)(unsafe.Add(a, uint32(E)))
	if bo != 0 {
		goto ds
	}
dt:
	if S < 0 {
		goto du
	}
dv:
	*(*int32)(unsafe.Add(a, uint32(E))) = cf
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = ce | -2147483648
	d1 = cf
	cg = bo
dw:
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = cg + 1
	d2 = d1
	d3 = cg
dx:
	d4 = d2 + d3
	hT = 0
	*(*uint8)(unsafe.Add(a, uint32(d4)+1)) = uint8(hT)
	*(*uint8)(unsafe.Add(a, uint32(d4))) = uint8(hN)
	ca = 1
	goto E
dk:
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
di:
	dU = 10
	if S == dU {
		cc = 11
		bo = dU
		goto dl
	}
	hO = (S + 1) & 127
	*(*uint8)(unsafe.Add(a, uint32(E)+11)) = uint8(hO)
	d2 = E
	d3 = S
	goto dx
dj:
	hQ = *(*int32)(unsafe.Add(a, uint32(E)))
	d1 = hQ
	cg = dV
	goto dw
dm:
	cd = hR&2147483647 - 1
	goto dn
do:
	dY = cc
	goto dp
dq:
	ce = 2147483640
	goto dr
ds:
	if S < 0 {
		goto dy
	}
	d0 = E
dz:
	base.MemoryCopy(m, cf, d0, bo)
	goto dt
dy:
	d0 = dZ
	goto dz
du:
	m.StepsLeft = b - 1
	Fn1062(m, dZ)
	a = m.M
	b = m.StepsLeft
	goto dv
bz:
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	ai = base.B2i32(hZ == 0)
	goto p
bA:
	ch = 0
	if ai == ch {
		aK = ch
		goto F
	}
	q = ch
	x = n
	y = o
	r = e
	s = g
	t = h
	u = f
	z = Z
	goto b
bB:
	if ai != 0 {
		aK = N
		goto F
	}
	q = N
	x = n
	y = o
	r = e
	s = g
	t = h
	u = f
	z = Z
	goto b
bC:
	ci = 0
	goto bD
bE:
	h6 = *(*int32)(unsafe.Add(a, uint32(bp)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+36))
	m.StepsLeft = b - 1
	h8 = m.T0[h7].(func(*base.Module, int32) int32)(m, bp)
	a = m.M
	b = m.StepsLeft
	cj = h8
	goto bF
bG:
	id = *(*int32)(unsafe.Add(a, uint32(aL)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+40))
	m.StepsLeft = b - 1
	ig = m.T0[ie].(func(*base.Module, int32) int32)(m, aL)
	a = m.M
	b = m.StepsLeft
	d7 = ig
	goto bH
a2:
	cm = D
	A = p
	cn = L
	B = R
	goto z
a3:
	cm = D
	A = p
	cn = L
	B = R
	goto z
a4:
	ea = D
	eb = p
	cl = L
	ec = R
	goto ba
a5:
	d8 = 4
	goto a6
a7:
	bq = -1
	goto a8
a9:
	m.StepsLeft = b - 1
	br = Fn1061(m, bq)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto c
	}
	if aM == 0 {
		aN = br
		goto y
	}
	base.MemoryCopy(m, br, p, aM)
	aN = br
	goto y
bb:
	io = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = base.B2i32(io == 0)
	goto n
bc:
	ed = 0
	if aj == ed {
		bs = ed
		goto B
	}
	j = A
	k = B
	goto a
bd:
	if aj != 0 {
		bs = F
		goto B
	}
	j = A
	k = B
	goto a
be:
	ef = 0
	goto bf
bg:
	iv = *(*int32)(unsafe.Add(a, uint32(bt)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+36))
	m.StepsLeft = b - 1
	ix = m.T0[iw].(func(*base.Module, int32) int32)(m, bt)
	a = m.M
	b = m.StepsLeft
	eh = ix
	goto bh
bi:
	iB = *(*int32)(unsafe.Add(a, uint32(aP)))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+40))
	m.StepsLeft = b - 1
	iD = m.T0[iC].(func(*base.Module, int32) int32)(m, aP)
	a = m.M
	b = m.StepsLeft
	goto bj
bl:
	iK = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = base.B2i32(iK == 0)
	goto o
bm:
	ej = 0
	if ak == ej {
		bv = ej
		goto C
	}
	j = A
	k = B
	goto a
bn:
	if ak != 0 {
		bv = T
		goto C
	}
	j = A
	k = B
	goto a
bo:
	el = 0
	goto bp
bq:
	iR = *(*int32)(unsafe.Add(a, uint32(bw)))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+36))
	m.StepsLeft = b - 1
	iT = m.T0[iS].(func(*base.Module, int32) int32)(m, bw)
	a = m.M
	b = m.StepsLeft
	co = iT
	goto br
bs:
	cp = 1
	cq = *(*int32)(unsafe.Add(a, uint32(l8)))
	aR = bu - cq
	eo = aR << (uint(cp) % 32)
	if uint32(eo) <= uint32(cp) {
		goto dA
	}
	ep = eo
dB:
	if 2147483647 <= uint32(aR) {
		goto dC
	}
	bx = ep
dD:
	iX = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	if iX == 187 {
		goto dE
	}
	m.StepsLeft = b - 1
	eq = Fn1064(m, cq, bx)
	a = m.M
	b = m.StepsLeft
	if eq == 0 {
		goto c
	}
	bz = eq
Q:
	*(*int32)(unsafe.Add(a, uint32(l8))) = bz
	er = bz + aR
	*(*int32)(unsafe.Add(a, uint32(l9))) = er
	*(*int32)(unsafe.Add(a, uint32(l8)+4)) = 188
	iY = *(*int32)(unsafe.Add(a, uint32(l8)))
	cr = iY + bx
	es = er
	goto bt
dA:
	ep = cp
	goto dB
dC:
	bx = -1
	goto dD
dE:
	m.StepsLeft = b - 1
	by = Fn1061(m, bx)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto c
	}
	if aR == 0 {
		bz = by
		goto Q
	}
	base.MemoryCopy(m, by, cq, aR)
	bz = by
	goto Q
bu:
	i0 = *(*int32)(unsafe.Add(a, uint32(bA)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+36))
	m.StepsLeft = b - 1
	i2 = m.T0[i1].(func(*base.Module, int32) int32)(m, bA)
	a = m.M
	b = m.StepsLeft
	i3 = *(*int32)(unsafe.Add(a, uint32(l9)))
	eu = i2
	cs = i3
	goto bv
bw:
	i7 = *(*int32)(unsafe.Add(a, uint32(aS)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+40))
	m.StepsLeft = b - 1
	i9 = m.T0[i8].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	b = m.StepsLeft
	ja = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ey = ja
	goto bx
at:
	eB = jd
	goto au
aw:
	jj = *(*int32)(unsafe.Add(a, uint32(l0)))
	am = base.B2i32(jj == 0)
	goto m
ax:
	eC = 0
	if am == eC {
		cw = eC
		goto x
	}
	j = i
	k = v
	goto a
ay:
	if am != 0 {
		cw = V
		goto x
	}
	j = i
	k = v
	goto a
az:
	eE = 0
	goto aA
aB:
	jq = *(*int32)(unsafe.Add(a, uint32(bB)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)+36))
	m.StepsLeft = b - 1
	js = m.T0[jr].(func(*base.Module, int32) int32)(m, bB)
	a = m.M
	b = m.StepsLeft
	eG = js
	goto aC
aD:
	eH = ju
	goto aE
aF:
	jy = *(*int32)(unsafe.Add(a, uint32(aU)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+40))
	m.StepsLeft = b - 1
	jA = m.T0[jz].(func(*base.Module, int32) int32)(m, aU)
	a = m.M
	b = m.StepsLeft
	goto aG
aH:
	eL = jB
	goto aI
aJ:
	eM = jC
	goto aK
aL:
	bE = i
	bF = bD
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = *(*int32)(unsafe.Add(a, uint32(bE)))
	jE = *(*int32)(unsafe.Add(a, uint32(bF)))
	*(*int32)(unsafe.Add(a, uint32(bE))) = jE
	*(*int32)(unsafe.Add(a, uint32(bF))) = jD
	eN = 4
	eO = bE + eN
	eP = bF - eN
	if uint32(eO) < uint32(eP) {
		bE = eO
		bF = eP
		goto dF
	}
	jF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bG = int32(*(*int8)(unsafe.Add(a, uint32(c)+83)))
	jG = base.B2i32(bG < 0)
	if bG < 0 {
		goto dG
	}
	cy = c + 72
dH:
	jH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bG < 0 {
		goto dI
	}
	eQ = bG
dJ:
	cz = i
	bH = cy
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	if uint32((eR-1)&255) <= 125 {
		goto dL
	}
dM:
	eS = bH + base.B2i32(1 < cy+eQ-bH)
	eT = cz + 4
	if uint32(eT) < uint32(bD) {
		cz = eT
		bH = eS
		goto dK
	}
	eV = eS
	goto aO
dG:
	cy = jF
	goto dH
dI:
	eQ = jH
	goto dJ
dL:
	jI = *(*int32)(unsafe.Add(a, uint32(cz)))
	if jI != eR {
		j = i
		k = v
		goto a
	}
	goto dM
aM:
	eU = jJ
	goto aN
aP:
	jN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1062(m, jN)
	a = m.M
	b = m.StepsLeft
	goto aQ
aR:
	jP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn1062(m, jP)
	a = m.M
	b = m.StepsLeft
	goto aS
aT:
	jR = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn1062(m, jR)
	a = m.M
	b = m.StepsLeft
	goto aU
aV:
	jT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn1062(m, jT)
	a = m.M
	b = m.StepsLeft
	goto aW
aX:
	jV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn1062(m, jV)
	a = m.M
	b = m.StepsLeft
	goto aY
}
func Fn956(m *base.Module, l0 float64, l1 int32) float64 {
	var c, d, a float64
	var e, f, g, h, b int32
	if 1024 <= l1 {
		c = base.F64_mul(l0, float64(8.98846567431158e+307))
		if uint32(l1) < 2047 {
			a = c
			b = l1 - 1023
		} else {
			e = 3069
			if uint32(e) <= uint32(l1) {
				f = e
			} else {
				f = l1
			}
			a = base.F64_mul(c, float64(8.98846567431158e+307))
			b = f - 2046
		}
	} else {
		if -1023 < l1 {
			a = l0
			b = l1
		} else {
			d = base.F64_mul(l0, float64(2.004168360008973e-292))
			if 4294965304 < uint32(l1) {
				a = d
				b = l1 + 969
			} else {
				g = -2960
				if uint32(l1) <= uint32(g) {
					h = g
				} else {
					h = l1
				}
				a = base.F64_mul(d, float64(2.004168360008973e-292))
				b = h + 1938
			}
		}
	}
	return base.F64_mul(a, base.F64_reinterpret_i64(base.I64_extend_i32_u(b+1023)<<52))
}
func Fn1823(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eY, c, eZ, H, L, e0, ah, aO, i, e1, e2, e3, e4, e5, e6, cg int32
	var e7, e8, e9, aP, fa, d, ai, fb, X, ch, fc, fd, aQ, fe, ff, Y int32
	var aR, fg, fh, fi, aj, fj, fk, ci, aS, fl, fm, D, fn, aT, k, cj int32
	var ck, cl, fo, fp, ak, al, fq, cm, fr, fs, ft, cn, co, cp, cq, aU int32
	var fu, t, cr, cs, ct, fv, cu, fw, fx, aV, cv, cw, aW, fy, fz, fA int32
	var Z, aX, cx, cy, aY, cz, cA, aZ, cB, E, cC, fB, fC, cD, fD, fE int32
	var a0, fF, cE, fG, fH, fI, fJ, fK, fL, fM, fN, fO, cF, cG, am, l int32
	var fP, fQ, cH, fR, cI, fS, fT, cJ, fU, cK, e, cL, N, fV, fW, cM int32
	var a1, a2, cN, cO, fX, fY, fZ, f0, f1, f2, cP, f3, f4, x, cQ, f5 int32
	var f6, f7, f8, f9, a3, cR, ga, gb, gc, a4, gd, ge, cS, cT, gf, cU int32
	var cV, gg, a5, a6, gh, cW, cX, gi, cY, cZ, c0, n, gj, c1, O, I int32
	var p, aa, c2, gk, gl, c3, c4, c5, gm, gn, gp, c6, a7, c7, a8, c8 int32
	var c9, da, gq, an, ao, a9, db, ba, gr, ap, bb, aq, bc, gs, ar, dc int32
	var gt, dd, gu, as, bd, de, be, bf, df, dg, bg, gv, at, dh, gw, di int32
	var gx, bh, bi, gy, bj, bk, dj, dk, dl, gz, dm, bl, bm, ab, gA, dn int32
	var gB, gC, P, bn, au, gD, gE, av, aw, do, gF, gG, gH, dp, s, gI int32
	var gJ, dq, dr, ds, bo, dt, du, dv, ac, bp, dw, gK, gL, gM, gN, gO int32
	var gP, bq, gQ, dx, gR, gS, gT, gU, gV, br, gW, gX, gY, gZ, g0, dy int32
	var j, bs, ax, dz, dA, g1, dB, g2, g3, bt, dC, dD, bu, g4, bv, g5 int32
	var g6, F, dE, dF, bw, dG, bx, dH, dI, dJ, dK, by, dL, J, ad, g7 int32
	var g8, dM, g9, ha, hb, dN, hc, hd, he, hf, hg, hh, hi, hj, dO, ay int32
	var o, hk, hl, dP, hm, dQ, hn, ho, dR, hp, dS, f, dT, Q, hq, hr int32
	var dU, bz, bA, dV, dW, hs, ht, hu, hv, hw, hx, dX, hy, hz, y, dY int32
	var hA, hB, hC, hD, hE, bB, dZ, hF, hG, hH, bC, hI, hJ, d0, hK, hL int32
	var bD, hM, hN, hO, bE, hP, hQ, hR, ae, hS, hT, bF, bG, az, d1, hU int32
	var bH, bI, hV, hW, d2, hX, d3, hY, u, R, hZ, h0, d4, h1, d5, g int32
	var d6, S, d7, h2, h3, d8, bJ, bK, bL, d9, h4, h5, h6, h7, h8, h9 int32
	var ea, ia, ib, z, eb, ic, id, ie, ig, ih, bM, ec, ii, ij, ik, bN int32
	var il, im, in, io, ed, ip, iq, ir, is, it, iu, aA, iv, ee, ef, iw int32
	var ix, iy, iz, T, iA, iB, eg, v, iC, iD, iE, aB, aC, eh, ei, ej int32
	var iF, ek, af, el, iG, iH, iI, em, iJ, iK, iL, bO, bP, en, iM, iN int32
	var iO, aD, eo, iP, iQ, iR, iS, iT, bQ, iU, aE, iV, ep, U, K, eq int32
	var aF, bR, bS, er, iW, iX, iY, es, bT, iZ, et, q, bU, eu, i0, i1 int32
	var bV, bW, i2, i3, bX, ev, ew, i4, i5, i6, A, bY, bZ, i7, i8, ex int32
	var i9, ey, ja, B, aG, aH, b0, b1, jb, jc, ez, jd, eA, eB, b2, b3 int32
	var je, jf, eC, jg, eD, jh, ji, jj, jk, jl, aI, aJ, aK, jm, jn, jo int32
	var eE, jp, jq, jr, eF, eG, js, jt, ju, jv, jw, jx, jy, aL, jz, eH int32
	var eI, jA, jB, jC, w, V, jD, jE, eJ, jF, eK, h, eL, W, eM, jG int32
	var jH, eN, b4, b5, b6, eO, jI, jJ, jK, jL, jM, jN, eP, jO, jP, C int32
	var eQ, jQ, jR, jS, jT, jU, b7, eR, jV, jW, jX, b8, jY, jZ, r, eS int32
	var eT, aM, j0, j1, j2, j3, j4, j5, b9, j6, j7, eU, ag, j8, j9, eV int32
	var ka, G, ca, kb int32
	var cb, cc, kc, kd, ke, cd, eW, kf, eX, ce, aN, kg, kh, ki, cf int64
	_, _, _, _, _, _, _, _, _ = f4, gd, hz, hI, ib, il, it, jP, jY
	eY = m.G0
	c = eY - 208
	m.G0 = c
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	if cb&-17179869184 != -532575944704 {
		goto W
	}
	eV = 1
X:
	m.G0 = c + 208
	m.StepsLeft = b
	return eV
h:
	ka = m.G0
	G = ka - 1056
	m.G0 = G
	*(*int32)(unsafe.Add(a, uint32(G)+16)) = 8579281
	ca = G + 32
	m.StepsLeft = b - 1
	Fn3720(m, ca, 8452071, G+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(G))) = ca
	kb = *(*int32)(unsafe.Add(a, _consts[4]))
	m.StepsLeft = b - 1
	Fn973(m, kb, 8631474, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ca
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if cb&-4294967296 == -498216206336 {
		goto Y
	}
	m.StepsLeft = b - 1
	eZ = Fn6871(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	H = eZ
Z:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = H
	L = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = L
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = c + 108
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ah
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = e0
	aO = 0
	if H == aO {
		ag = aO
		goto i
	}
	i = c + 116
	e1 = *(*int32)(unsafe.Add(a, uint32(H)))
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(e1)+4)))
	if e2&16 == 0 {
		aB = H
		aC = ah
		goto q
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if e6 != 25377512 {
		aB = H
		aC = ah
		goto q
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cg == 0 {
		goto aa
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(cg)))
	e8 = *(*int32)(unsafe.Add(a, uint32(e7)))
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)))
	if e9 != 25377512 {
		aB = H
		aC = ah
		goto q
	}
	aP = l3
ab:
	fa = m.G0
	d = fa - 240
	m.G0 = d
	ai = c + 120
	fb = 0
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(fb)
	X = 1
	ch = *(*int32)(unsafe.Add(a, uint32(i)))
	fc = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	fd = *(*int32)(unsafe.Add(a, uint32(fc-12)))
	if fd != 0 {
		v = X
		goto b
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(ch)))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+8)))
	if fe&4 != 0 {
		v = X
		goto b
	}
	ff = *(*int32)(unsafe.Add(a, uint32(aQ)))
	Y = *(*int32)(unsafe.Add(a, uint32(ff)))
	if Y == 25377512 {
		goto D
	}
	if base.B2i32(uint32(Y) < 25494656)&base.B2i32(25493792 <= uint32(Y)) != 0 {
		v = X
		goto b
	}
	aR = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aR == 0 {
		goto D
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if fg != 0 {
		v = X
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	if fh != 0 {
		v = X
		goto b
	}
D:
	fi = *(*int32)(unsafe.Add(a, uint32(l1)))
	aj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fj = *(*int32)(unsafe.Add(a, uint32(aP)))
	if fj != 0 {
		goto ac
	}
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	fl = *(*int32)(unsafe.Add(a, uint32(aS)+928))
	if fl != aj {
		goto r
	}
	fm = *(*int32)(unsafe.Add(a, uint32(aS)+932))
	if fm != aQ {
		goto r
	}
	D = *(*int32)(unsafe.Add(a, uint32(aS)+936))
	if D == 0 {
		goto r
	}
	fn = 1
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(fn)
	aT = *(*int32)(unsafe.Add(a, uint32(i)))
	k = *(*int32)(unsafe.Add(a, uint32(l1)))
	cj = *(*int32)(unsafe.Add(a, uint32(D)+4))
	ck = 1023
	cl = int32(uint32(cj)>>11) & ck
	if cl == ck {
		goto ad
	}
	t = cl
	cr = cj
ae:
	cs = int32(uint32(cr)>>6) & 31
	if uint32(t) <= uint32(cs) {
		goto s
	}
	ct = t - cs
	fv = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(fv-16)))
	fw = *(*int32)(unsafe.Add(a, uint32(D)))
	fx = *(*int32)(unsafe.Add(a, uint32(fw)))
	if fx != 25358736 {
		goto af
	}
ag:
	aV = 16
	cv = ct<<3 + aV
	if uint32(cv) <= uint32(aV) {
		goto ah
	}
	cw = cv
ai:
	aW = int32(uint32(int32(1)<<(uint(0-base.I32_clz(cw-1))%32))>>3) - 2
aj:
	if uint32(aW) <= uint32(cu) {
		goto s
	}
	m.StepsLeft = b - 1
	fy = Fn6987(m, k, l0, cu, aW)
	a = m.M
	b = m.StepsLeft
	if fy != 0 {
		goto s
	}
	v = 0
b:
	m.G0 = d + 240
	if v == 0 {
		ag = aO
		goto i
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if iC != 0 {
		ag = 1
		goto i
	}
	iD = *(*int32)(unsafe.Add(a, uint32(L)))
	iE = *(*int32)(unsafe.Add(a, uint32(c)+116))
	aB = iE
	aC = iD
q:
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25358704
	eh = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = eh
	ei = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ei
	ej = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ej
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = iF
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 148
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aB
	ek = c + 120
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ek
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 27
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = eh
	el = 25361960
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = el
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 240518168576
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = c + 60
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = c + 52
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = ej
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+195)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = af
	m.StepsLeft = b - 1
	iG = Fn6680(m, ek, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = el
	iH = *(*int32)(unsafe.Add(a, uint32(c)+148))
	iI = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(iH))) = iI
	em = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if em != 0 {
		goto ak
	}
al:
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+120))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iK
	if iG != 0 {
		goto am
	}
	b9 = af
an:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 25358724
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(j6))) = j7
	eU = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if eU == ei {
		ag = b9
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, eU)
	a = m.M
	b = m.StepsLeft
	ag = b9
i:
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(j8))) = j9
	eV = ag
	goto X
Y:
	H = base.I32_wrap_i64(cb)
	goto Z
aa:
	aP = 25376192
	goto ab
t:
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 44
	*(*int64)(unsafe.Add(a, uint32(d)+60)) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25377500
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l0 | 1
	cW = d + 68
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cW
	cX = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cX
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = gh
	gi = *(*int32)(unsafe.Add(a, uint32(i)))
	cY = *(*int32)(unsafe.Add(a, uint32(gi)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+4))
	c0 = cZ & 15
	if c0 != 0 {
		goto ao
	}
	hR = 1
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(hR)
ap:
	ae = 0
E:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l0 + 48
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + 28
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = hS
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = -523986010112
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = hT
	if ae != 0 {
		goto aq
	}
ar:
	ef = 1
as:
	iw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ix = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(iw))) = ix
	iy = *(*int32)(unsafe.Add(a, uint32(d)+28))
	iz = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(iy))) = iz
	T = ef
j:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25377500
	iA = *(*int32)(unsafe.Add(a, uint32(d)+44))
	iB = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iB
	eg = *(*int32)(unsafe.Add(a, uint32(d)+56))
	if eg == cW {
		v = T
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, eg)
	a = m.M
	b = m.StepsLeft
	v = T
	goto b
ac:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+4)))
	ci = 0
	a5 = base.B2i32(fk&15 == ci)
	a6 = ci
	goto t
r:
	gf = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	cU = gf & 15
	cV = 0
	if base.B2i32(Y != 25377512)|cU != 0 {
		a5 = base.B2i32(cU == cV)
		a6 = cV
		goto t
	}
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(aj)+8)))
	a5 = 1
	a6 = base.B2i32(gg&18433 == 0)
	goto t
s:
	fz = *(*int32)(unsafe.Add(a, uint32(k)))
	fA = *(*int32)(unsafe.Add(a, uint32(fz)+4))
	Z = int32(uint32(fA)>>6) & 31
	aX = 0
	if base.B2i32(Z == aX)|base.B2i32(t == aX) == aX {
		goto at
	}
au:
	if uint32(Z) < uint32(t) {
		goto av
	}
aw:
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if E == 0 {
		goto k
	}
	cC = E & -1048576
	fB = *(*int32)(unsafe.Add(a, uint32(cC)))
	if fB == 0 {
		goto ax
	}
	fC = *(*int32)(unsafe.Add(a, uint32(E-8)))
	cD = fC & -4
ay:
	fD = *(*int32)(unsafe.Add(a, uint32(cD)))
	fE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fD)+8))))
	if fE == 0 {
		goto k
	}
	a0 = E & -1048576
	fF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a0|int32(uint32(E)>>6)&16380-192)))))
	if int32(uint32(fF)>>(uint(int32(uint32(E)>>3))%32))&1 != 0 {
		goto k
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+16)))
	if fG == 1 {
		goto az
	}
aA:
	fL = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(E&-4096)+4)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, fL, E, fN)
	a = m.M
	b = m.StepsLeft
k:
	fO = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(D))
	if t == fO {
		goto aB
	}
	cF = 16
	cG = 0
	am = cG
	l = cG
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fP = *(*int32)(unsafe.Add(a, uint32(aT)))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	cH = int32(uint32(fQ)>>6) & 31
	if uint32(l) < uint32(cH) {
		goto aD
	}
	fR = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	cI = fR - cH<<3 + am
aE:
	fS = *(*int32)(unsafe.Add(a, uint32(k)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+4))
	cJ = int32(uint32(fT)>>6) & 31
	if uint32(l) < uint32(cJ) {
		goto aF
	}
	fU = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cK = fU - cJ<<3 + am
aG:
	cc = *(*int64)(unsafe.Add(a, uint32(cI)))
	*(*int64)(unsafe.Add(a, uint32(cK))) = cc
	if uint64(cc) < 18446743571198377984 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cc)&-1048576)))
	if e == 0 {
		goto d
	}
	cL = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if cL != k {
		goto u
	}
	N = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(l) < uint32(N) {
		goto aH
	}
	fW = *(*int32)(unsafe.Add(a, uint32(e)+196))
	cM = fW + N
	if uint32(cM) < uint32(l) {
		goto u
	}
	a1 = cM
aI:
	if uint32(l) < uint32(N) {
		goto aJ
	}
	a2 = N
aK:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = a2
	cN = l + 1
	if uint32(cN) < uint32(a1) {
		goto aL
	}
	cO = cN
aM:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = cO - a2
d:
	cS = 1
	cT = l + cS
	if t != cT {
		am = am + 8
		l = cT
		goto aC
	}
	v = cS
	goto b
ad:
	fo = *(*int32)(unsafe.Add(a, uint32(D)))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(fp+5))))
	al = *(*int32)(unsafe.Add(a, uint32(D)+16))
	if al == 0 {
		aU = ak
		goto F
	}
	fq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cm = fq&15 - 1
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if fr&8 != 0 {
		goto aN
	}
	ft = *(*int32)(unsafe.Add(a, uint32(al+cm<<2)+44))
	cn = ft
aO:
	co = int32(uint32(cn) >> 8)
	if co == 16777215 {
		aU = ak
		goto F
	}
	cp = co + 1
	if uint32(ak) < uint32(cp) {
		goto aP
	}
	cq = ak
aQ:
	aU = cq
F:
	fu = *(*int32)(unsafe.Add(a, uint32(D)+4))
	t = aU
	cr = fu
	goto ae
aN:
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(al+cm<<1)+36)))
	cn = fs
	goto aO
aP:
	cq = cp
	goto aQ
af:
	if uint32(ct) < 7 {
		aW = 6
		goto aj
	}
	goto ag
ah:
	cw = aV
	goto ai
at:
	cx = k + 16
	if uint32(t) < uint32(Z) {
		goto aR
	}
	cy = Z
aS:
	aY = cx
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(aY))) = -523986010112
	cz = aY + 8
	if uint32(cz) < uint32(cx+cy<<3) {
		aY = cz
		goto aT
	}
	goto au
aR:
	cy = t
	goto aS
av:
	cA = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aZ = cA
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(aZ))) = -523986010112
	cB = aZ + 8
	if uint32(cB) < uint32(cA+(t-Z)<<3) {
		aZ = cB
		goto aU
	}
	goto aw
ax:
	cD = cC + 32
	goto ay
az:
	fH = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	fI = *(*int32)(unsafe.Add(a, uint32(fH)+68))
	fJ = m.G1
	fK = *(*int32)(unsafe.Add(a, uint32(fJ+172)))
	if fI != fK {
		goto k
	}
	goto aA
aB:
	v = 1
	goto b
aD:
	cI = aT + cF + l<<3
	goto aE
aF:
	cK = k + cF + l<<3
	goto aG
u:
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if fX != 1 {
		goto d
	}
	fY = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if fY != 0 {
		goto d
	}
	if cL != 0 {
		goto aV
	}
aW:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = k
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	f1 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(f0) < uint32(f1) {
		goto d
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+272)))
	if f2 == 0 {
		goto aX
	}
aY:
	x = *(*int32)(unsafe.Add(a, uint32(e)+256))
	cQ = *(*int32)(unsafe.Add(a, uint32(x)+144))
	f5 = *(*int32)(unsafe.Add(a, uint32(cQ)))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+968))
	if f6 == 3 {
		goto G
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(x)+204))
	if f7 != 99 {
		goto G
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x)+208)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(x)+20))
	a3 = f9 - 1
	cR = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if uint32(cR) <= uint32(a3) {
		goto aZ
	}
	ga = *(*int32)(unsafe.Add(a, uint32(x)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(ga+a3<<2)))
	*(*int32)(unsafe.Add(a, uint32(x)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(x))) = gb - -1048576
	gc = *(*int32)(unsafe.Add(a, uint32(cQ)))
	a4 = *(*int32)(unsafe.Add(a, uint32(gc)+68))
	gd = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(a4)+1260)), base.Ui32(int32(1))))
	ge = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a4)+1276)), uint32(ge))
	m.StepsLeft = b - 1
	Fn7353(m, a4)
	a = m.M
	b = m.StepsLeft
G:
	goto d
aH:
	if uint32(l+1) < uint32(N) {
		goto u
	}
	fV = *(*int32)(unsafe.Add(a, uint32(e)+196))
	a1 = fV + N
	goto aI
aJ:
	a2 = l
	goto aK
aL:
	cO = a1
	goto aM
aV:
	m.StepsLeft = b - 1
	fZ = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if fZ == 0 {
		goto h
	}
	goto aW
aX:
	cP = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+272)) = uint8(cP)
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+252))
	f4 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f3)+2284)), base.Ui32(cP)))
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn10874(m, a3, cR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(dr))) = dq
	ae = s
	goto E
ao:
	n = d + 52
	gj = *(*int32)(unsafe.Add(a, uint32(cY)+16))
	c1 = 48
	O = a6
	I = c0
	p = gj
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = I - 1
	c2 = *(*int32)(unsafe.Add(a, uint32(p)))
	if c2&8 != 0 {
		goto a0
	}
	gl = *(*int32)(unsafe.Add(a, uint32(p+aa<<2)+44))
	c3 = gl
a1:
	if c3&2 == 0 {
		P = 0
		goto H
	}
	c4 = p + I<<2
	c5 = *(*int32)(unsafe.Add(a, uint32(aP)))
	if c5 != 0 {
		goto a2
	}
	c6 = c2
a3:
	if c6&8 == 0 {
		goto a4
	}
	c7 = 1
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(p+aa<<(uint(c7)%32))+36)))
	if a8&24 != 0 {
		T = c7
		goto j
	}
	c8 = a8
	c9 = base.B2i32(a8&255 == 7) & O
a5:
	kc = int64(*(*uint32)(unsafe.Add(a, uint32(c4))))
	da = *(*int32)(unsafe.Add(a, uint32(d)+60))
	gq = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if da == gq {
		goto a6
	}
	dn = da
a7:
	gB = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int64)(unsafe.Add(a, uint32(gB+dn<<3))) = base.I64_extend_i32_u(c8) | kc<<32
	gC = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = gC + 1
	P = c9
H:
	if base.B2i32(cZ&c1 != c1) == 0 {
		goto a8
	}
	if I != 1 {
		O = P
		I = aa
		goto v
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if gG&16 == 0 {
		goto I
	}
	gH = *(*int32)(unsafe.Add(a, uint32(p)+36))
	O = P
	I = 8
	p = gH
	goto v
a9:
	dp = 1
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(dp)
	s = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if P&dp == 0 {
		ae = s
		goto E
	}
	if s == 0 {
		goto ap
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l1)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI)))
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = dq
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gJ
	dr = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(l1)))
	bo = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	du = 48
	if dt&du == du {
		goto l
	}
	dv = *(*int32)(unsafe.Add(a, uint32(i)))
	ac = *(*int32)(unsafe.Add(a, uint32(dv)))
	bp = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dw = 48
	if bp&dw == dw {
		goto l
	}
	gK = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if gK != 0 {
		goto l
	}
	gL = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if gL != 16 {
		goto l
	}
	if (bp^dt)&1984 == 0 {
		goto ba
	}
bb:
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	gP = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 200
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = l0 + 44
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = gP
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = gO
	bq = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	dx = *(*int32)(unsafe.Add(a, uint32(gQ)))
	gR = *(*int32)(unsafe.Add(a, uint32(dx)))
	gS = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	gT = *(*int32)(unsafe.Add(a, uint32(i)))
	gU = *(*int32)(unsafe.Add(a, uint32(gT)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	m.StepsLeft = b - 1
	br = Fn5880(m, l0, gR, int32(uint32(gS)>>6)&31, d+208, gV&15, 16, bq)
	a = m.M
	b = m.StepsLeft
	gW = *(*int32)(unsafe.Add(a, uint32(d)+200))
	gX = *(*int32)(unsafe.Add(a, uint32(d)+204))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gX
	if br == bq {
		bE = bq
		goto J
	}
	gY = *(*int32)(unsafe.Add(a, uint32(br)+4))
	gZ = *(*int32)(unsafe.Add(a, uint32(i)))
	g0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	dy = gY
	j = g0
	bs = br
	ax = gZ
bc:
	dz = int32(uint32(dy)>>6) & 31
	if uint32(s) <= uint32(dz) {
		goto w
	}
	dA = s - dz
	g1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(g1-16)))
	g2 = *(*int32)(unsafe.Add(a, uint32(bs)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if g3 != 25358736 {
		goto bd
	}
be:
	bt = 16
	dC = dA<<3 + bt
	if uint32(dC) <= uint32(bt) {
		goto bf
	}
	dD = dC
bg:
	bu = int32(uint32(int32(1)<<(uint(0-base.I32_clz(dD-1))%32))>>3) - 2
bh:
	if uint32(bu) <= uint32(dB) {
		goto w
	}
	m.StepsLeft = b - 1
	g4 = Fn6987(m, j, l0, dB, bu)
	a = m.M
	b = m.StepsLeft
	if g4 != 0 {
		goto w
	}
	bE = 0
J:
	hP = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hQ
	T = bE
	goto j
a0:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(p+aa<<1)+36)))
	c3 = gk
	goto a1
bi:
	c8 = a7
	c9 = base.B2i32(a7&231 == 7) & O
	goto a5
a2:
	gm = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.StepsLeft = b - 1
	Fn6985(m, d+200, c5, l0, gm)
	a = m.M
	b = m.StepsLeft
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+204)))
	if gn == 0 {
		gp = *(*int32)(unsafe.Add(a, uint32(p)))
		c6 = gp
		goto a3
	}
	P = O
	goto H
a4:
	a7 = *(*int32)(unsafe.Add(a, uint32(p+aa<<2)+44))
	if a7&24 == 0 {
		goto bi
	}
	T = 1
	goto j
a6:
	an = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if an == d+68 {
		goto bj
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if ao == 0 {
		goto bk
	}
	if uint32(ao) <= 134217727 {
		goto bl
	}
	ba = *(*int32)(unsafe.Add(a, uint32(n)))
	if ba&1 != 0 {
		goto bm
	}
	gr = 1
	*(*uint8)(unsafe.Add(a, uint32(ba)+74)) = uint8(gr)
	ab = 0
m:
	if ab == 0 {
		goto bn
	}
	gA = *(*int32)(unsafe.Add(a, uint32(d)+60))
	dn = gA
	goto a7
x:
	bb = ap << 3
	m.StepsLeft = b - 1
	aq = Fn1061(m, bb)
	a = m.M
	b = m.StepsLeft
	if d+68 == an {
		goto bo
	}
	if aq == 0 {
		goto bp
	}
	bh = aq
	bi = an
bq:
	gy = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if gy == 0 {
		goto br
	}
	bj = bi
	bk = bh
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(bk))) = ke
	dj = 8
	dk = bj + dj
	dl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(dk) < uint32(dl+gz<<3) {
		bj = dk
		bk = bk + dj
		goto bs
	}
	dm = dl
bt:
	m.StepsLeft = b - 1
	Fn1062(m, dm)
	a = m.M
	b = m.StepsLeft
	bl = bh
K:
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bl
	bm = 1
L:
	ab = bm
	goto m
bj:
	ap = 32
	goto x
bk:
	ap = 1
	goto x
bl:
	a9 = 1
	db = ao << 4
	ap = ao<<(uint(a9)%32) | base.B2i32(7 < uint32(a9<<(uint(0-base.I32_clz(db-a9))%32)-db))
	goto x
bm:
	m.StepsLeft = b - 1
	Fn6732(m, ba&-2)
	a = m.M
	b = m.StepsLeft
	ab = 0
	goto m
bo:
	if aq == 0 {
		goto bu
	}
	as = aq
	bd = an
bv:
	de = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if de == 0 {
		bl = as
		goto K
	}
	be = bd
	bf = as
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = kd
	df = 8
	dg = be + df
	if uint32(dg) < uint32(bd+de<<3) {
		be = dg
		bf = bf + df
		goto bw
	}
	bl = as
	goto K
bu:
	bc = *(*int32)(unsafe.Add(a, uint32(n)))
	if bc&1 == 0 {
		goto bx
	}
	ar = 0
	dc = bc & -2
	gt = *(*int32)(unsafe.Add(a, uint32(dc)+112))
	m.StepsLeft = b - 1
	dd = Fn5610(m, gt, ar, bb, ar, dc)
	a = m.M
	b = m.StepsLeft
	if dd == ar {
		bm = ar
		goto L
	}
	gu = *(*int32)(unsafe.Add(a, uint32(n)+4))
	as = dd
	bd = gu
	goto bv
bx:
	gs = 1
	*(*uint8)(unsafe.Add(a, uint32(bc)+73)) = uint8(gs)
	ab = 0
	goto m
bp:
	bg = *(*int32)(unsafe.Add(a, uint32(n)))
	if bg&1 == 0 {
		goto by
	}
	at = 0
	dh = bg & -2
	gw = *(*int32)(unsafe.Add(a, uint32(dh)+112))
	m.StepsLeft = b - 1
	di = Fn5610(m, gw, at, bb, at, dh)
	a = m.M
	b = m.StepsLeft
	if di == at {
		bm = at
		goto L
	}
	gx = *(*int32)(unsafe.Add(a, uint32(n)+4))
	bh = di
	bi = gx
	goto bq
by:
	gv = 1
	*(*uint8)(unsafe.Add(a, uint32(bg)+73)) = uint8(gv)
	ab = 0
	goto m
br:
	dm = bi
	goto bt
bn:
	T = 0
	goto j
I:
	goto a9
a8:
	bn = I
	au = p
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bn) <= 1 {
		goto bA
	}
	av = au
	aw = bn - 1
bB:
	do = 2
	gF = *(*int32)(unsafe.Add(a, uint32(aw<<(uint(do)%32)+av)))
	if gF == do {
		bn = aw
		au = av
		goto bz
	}
	O = P
	I = aw
	p = av
	goto v
bA:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if gD&16 == 0 {
		goto I
	}
	gE = *(*int32)(unsafe.Add(a, uint32(au)+36))
	av = gE
	aw = 8
	goto bB
ba:
	gM = *(*int32)(unsafe.Add(a, uint32(bo)))
	gN = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gM == gN {
		dy = bp
		j = ds
		bs = ac
		ax = dv
		goto bc
	}
	goto bb
w:
	bv = 0
	g5 = *(*int32)(unsafe.Add(a, uint32(j)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	F = int32(uint32(g6)>>6) & 31
	if F == bv {
		bx = bv
		goto M
	}
	if s == 0 {
		bx = F
		goto M
	}
	dE = j + 16
	if uint32(s) < uint32(F) {
		goto bC
	}
	dF = F
bD:
	bw = dE
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(bw))) = -523986010112
	dG = bw + 8
	if uint32(dG) < uint32(dE+dF<<3) {
		bw = dG
		goto bE
	}
	bx = F
M:
	if uint32(s) <= uint32(F) {
		goto N
	}
	dH = bx - F
	dI = s - F
	if uint32(dI) <= uint32(dH) {
		goto N
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dK = 3
	by = dJ + dH<<(uint(dK)%32)
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(by))) = -523986010112
	dL = by + 8
	if uint32(dL) < uint32(dJ+dI<<(uint(dK)%32)) {
		by = dL
		goto bF
	}
N:
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	if J == 0 {
		goto n
	}
	ad = J & -1048576
	g7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if g7 == 0 {
		goto bG
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(J-8)))
	dM = g8 & -4
bH:
	g9 = *(*int32)(unsafe.Add(a, uint32(dM)))
	ha = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g9)+8))))
	if ha == 0 {
		goto n
	}
	hb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad+int32(uint32(J)>>6)&16380-192)))))
	if int32(uint32(hb)>>(uint(int32(uint32(J)>>3))%32))&1 != 0 {
		goto n
	}
	dN = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+16)))
	if hc == 1 {
		goto bI
	}
bJ:
	hh = *(*int32)(unsafe.Add(a, uint32(dN)+4))
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(J&-4096)+4)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, hh, J, hj)
	a = m.M
	b = m.StepsLeft
n:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(bs))
	dO = 16
	ay = bv
	o = 0
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hk = *(*int32)(unsafe.Add(a, uint32(ax)))
	hl = *(*int32)(unsafe.Add(a, uint32(hk)+4))
	dP = int32(uint32(hl)>>6) & 31
	if uint32(o) < uint32(dP) {
		goto bL
	}
	hm = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	dQ = hm - dP<<3 + ay
bM:
	hn = *(*int32)(unsafe.Add(a, uint32(j)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	dR = int32(uint32(ho)>>6) & 31
	if uint32(o) < uint32(dR) {
		goto bN
	}
	hp = *(*int32)(unsafe.Add(a, uint32(j)+8))
	dS = hp - dR<<3 + ay
bO:
	cd = *(*int64)(unsafe.Add(a, uint32(dQ)))
	*(*int64)(unsafe.Add(a, uint32(dS))) = cd
	if uint64(cd) < 18446743571198377984 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cd)&-1048576)))
	if f == 0 {
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if dT != j {
		goto y
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(o) < uint32(Q) {
		goto bP
	}
	hr = *(*int32)(unsafe.Add(a, uint32(f)+196))
	dU = hr + Q
	if uint32(dU) < uint32(o) {
		goto y
	}
	bz = dU
bQ:
	if uint32(o) < uint32(Q) {
		goto bR
	}
	bA = Q
bS:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = bA
	dV = o + 1
	if uint32(dV) < uint32(bz) {
		goto bT
	}
	dW = dV
bU:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = dW - bA
e:
	d0 = o + 1
	if s != d0 {
		ay = ay + 8
		o = d0
		goto bK
	}
	hK = *(*int32)(unsafe.Add(a, uint32(i)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hM = *(*int32)(unsafe.Add(a, uint32(l1)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	*(*int32)(unsafe.Add(a, uint32(bD)+936)) = hN
	*(*int32)(unsafe.Add(a, uint32(bD)+932)) = hL
	hO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(bD)+928)) = hO
	bE = 1
	goto J
bd:
	if uint32(dA) < 7 {
		bu = 6
		goto bh
	}
	goto be
bf:
	dD = bt
	goto bg
bC:
	dF = s
	goto bD
bG:
	dM = ad + 32
	goto bH
bI:
	hd = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	he = *(*int32)(unsafe.Add(a, uint32(hd)+68))
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf+172)))
	if he != hg {
		goto n
	}
	goto bJ
bL:
	dQ = ax + dO + o<<3
	goto bM
bN:
	dS = j + dO + o<<3
	goto bO
y:
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if hs != 1 {
		goto e
	}
	ht = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if ht != 0 {
		goto e
	}
	if dT != 0 {
		goto bV
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = j
	hv = *(*int32)(unsafe.Add(a, uint32(f)+172))
	hw = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(hv) < uint32(hw) {
		goto e
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(f)+272)))
	if hx == 0 {
		goto bX
	}
bY:
	y = *(*int32)(unsafe.Add(a, uint32(f)+256))
	dY = *(*int32)(unsafe.Add(a, uint32(y)+144))
	hA = *(*int32)(unsafe.Add(a, uint32(dY)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)+968))
	if hB == 3 {
		goto O
	}
	hC = *(*int32)(unsafe.Add(a, uint32(y)+204))
	if hC != 99 {
		goto O
	}
	hD = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y)+208)) = hD
	hE = *(*int32)(unsafe.Add(a, uint32(y)+20))
	bB = hE - 1
	dZ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if uint32(dZ) <= uint32(bB) {
		goto bZ
	}
	hF = *(*int32)(unsafe.Add(a, uint32(y)+8))
	hG = *(*int32)(unsafe.Add(a, uint32(hF+bB<<2)))
	*(*int32)(unsafe.Add(a, uint32(y)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(y))) = hG - -1048576
	hH = *(*int32)(unsafe.Add(a, uint32(dY)))
	bC = *(*int32)(unsafe.Add(a, uint32(hH)+68))
	hI = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bC)+1260)), base.Ui32(int32(1))))
	hJ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bC)+1276)), uint32(hJ))
	m.StepsLeft = b - 1
	Fn7353(m, bC)
	a = m.M
	b = m.StepsLeft
O:
	goto e
bP:
	if uint32(o+1) < uint32(Q) {
		goto y
	}
	hq = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bz = hq + Q
	goto bQ
bR:
	bA = o
	goto bS
bT:
	dW = bz
	goto bU
bV:
	m.StepsLeft = b - 1
	hu = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if hu == 0 {
		goto h
	}
	goto bW
bX:
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+272)) = uint8(dX)
	hy = *(*int32)(unsafe.Add(a, uint32(f)+252))
	hz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(hy)+2284)), base.Ui32(dX)))
	goto bY
bZ:
	m.StepsLeft = b - 1
	Fn10874(m, bB, dZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	bF = d + 36
	bG = ae<<3 - 8
	az = ae - 1
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if uint32(az) < uint32(d1) {
		goto b1
	}
	iu = m.G0
	aA = iu - 16
	m.G0 = aA
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(aA))) = az
	m.StepsLeft = b - 1
	iv = Fn10873(m, 8584077, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = iv
	base.Wasm_trap_unreachable()
	for {
	}
b2:
	goto ar
c:
	ee = az - 1
	if ee != -1 {
		bG = bG - 8
		az = ee
		goto b0
	}
	goto b2
b1:
	hU = *(*int32)(unsafe.Add(a, uint32(d)+56))
	eW = *(*int64)(unsafe.Add(a, uint32(hU+bG)))
	kf = int64(uint64(eW) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(d)+36)) = uint32(kf)
	bH = int32(uint32(base.I32_wrap_i64(eW)) >> 8)
	bI = *(*int32)(unsafe.Add(a, uint32(i)))
	hV = *(*int32)(unsafe.Add(a, uint32(bI)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)+4))
	d2 = int32(uint32(hW)>>6) & 31
	if uint32(bH) < uint32(d2) {
		goto b3
	}
	hX = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	d3 = hX + (bH-d2)<<3
b4:
	eX = *(*int64)(unsafe.Add(a, uint32(d3)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = eX
	if a5 != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = -1
	in = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 200 | 4
	*(*int64)(unsafe.Add(a, uint32(d)+232)) = eX
	*(*int64)(unsafe.Add(a, uint32(d)+220)) = 0
	io = 127
	*(*uint16)(unsafe.Add(a, uint32(d)+216)) = uint16(io)
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = cX
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = in
	ed = d + 196
	m.StepsLeft = b - 1
	ip = Fn7000(m, l0, l1, bF, d+216, ed)
	a = m.M
	b = m.StepsLeft
	iq = *(*int32)(unsafe.Add(a, uint32(d)+204))
	ir = *(*int32)(unsafe.Add(a, uint32(d)+208))
	*(*int32)(unsafe.Add(a, uint32(iq))) = ir
	if ip == 0 {
		goto P
	}
	is = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if is == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	it = Fn1070(m, ed, l0, l1, bF)
	a = m.M
	b = m.StepsLeft
P:
	ef = 0
	goto as
b3:
	d3 = bI + bH<<3 + 16
	goto b4
b5:
	m.StepsLeft = b - 1
	hY = Fn5893(m, l0, l1, bF, 7, d+200)
	a = m.M
	b = m.StepsLeft
	if hY == 0 {
		goto P
	}
	u = *(*int32)(unsafe.Add(a, uint32(d)+200))
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	hZ = *(*int32)(unsafe.Add(a, uint32(R)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+4))
	d4 = int32(uint32(h0)>>6) & 31
	if uint32(u) < uint32(d4) {
		goto b6
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	d5 = h1 + (u-d4)<<3
b7:
	ce = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(d5))) = ce
	if uint64(ce) < 18446743571198377984 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ce)&-1048576)))
	if g == 0 {
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if d6 != R {
		goto z
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(u) < uint32(S) {
		goto b8
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	d8 = h3 + S
	if uint32(d8) < uint32(u) {
		goto z
	}
	bJ = u + 1
	bK = d8
b9:
	if uint32(u) < uint32(S) {
		goto ca
	}
	bL = S
cb:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = bL
	if uint32(bJ) < uint32(bK) {
		goto cc
	}
	d9 = bJ
cd:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = d9 - bL
	goto c
b6:
	d5 = R + u<<3 + 16
	goto b7
z:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if h4 != 1 {
		goto c
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(R&-1048576)))
	if h5 != 0 {
		goto c
	}
	if d6 != 0 {
		goto ce
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = R
	h7 = *(*int32)(unsafe.Add(a, uint32(g)+172))
	h8 = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(h7) < uint32(h8) {
		goto c
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+272)))
	if h9 == 0 {
		goto cg
	}
ch:
	z = *(*int32)(unsafe.Add(a, uint32(g)+256))
	eb = *(*int32)(unsafe.Add(a, uint32(z)+144))
	ic = *(*int32)(unsafe.Add(a, uint32(eb)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+968))
	if id == 3 {
		goto Q
	}
	ie = *(*int32)(unsafe.Add(a, uint32(z)+204))
	if ie != 99 {
		goto Q
	}
	ig = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(z)+208)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(z)+20))
	bM = ih - 1
	ec = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if uint32(ec) <= uint32(bM) {
		goto ci
	}
	ii = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ij = *(*int32)(unsafe.Add(a, uint32(ii+bM<<2)))
	*(*int32)(unsafe.Add(a, uint32(z)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(z))) = ij - -1048576
	ik = *(*int32)(unsafe.Add(a, uint32(eb)))
	bN = *(*int32)(unsafe.Add(a, uint32(ik)+68))
	il = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bN)+1260)), base.Ui32(int32(1))))
	im = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bN)+1276)), uint32(im))
	m.StepsLeft = b - 1
	Fn7353(m, bN)
	a = m.M
	b = m.StepsLeft
Q:
	goto c
b8:
	d7 = u + 1
	if uint32(d7) < uint32(S) {
		goto z
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bJ = d7
	bK = h2 + S
	goto b9
ca:
	bL = u
	goto cb
cc:
	d9 = bK
	goto cd
ce:
	m.StepsLeft = b - 1
	h6 = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if h6 == 0 {
		goto h
	}
	goto cf
cg:
	ea = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+272)) = uint8(ea)
	ia = *(*int32)(unsafe.Add(a, uint32(g)+252))
	ib = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ia)+2284)), base.Ui32(ea)))
	goto ch
ci:
	m.StepsLeft = b - 1
	Fn10874(m, bM, ec)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	Fn1062(m, em)
	a = m.M
	b = m.StepsLeft
	goto al
am:
	iL = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = L
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = iL
	bP = *(*int32)(unsafe.Add(a, uint32(l1)))
	en = *(*int32)(unsafe.Add(a, uint32(bP)))
	iM = *(*int32)(unsafe.Add(a, uint32(en)))
	iN = *(*int32)(unsafe.Add(a, uint32(iM)))
	if iN != 25377512 {
		aD = bO
		goto R
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(en)+8)))
	if iO&2 != 0 {
		aD = bO
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bP
	aD = bP
R:
	eo = 1
	if aD == 0 {
		bQ = eo
		goto S
	}
	iP = *(*int32)(unsafe.Add(a, uint32(c)+116))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ)+4))
	if iR&16 == 0 {
		bQ = 1
		goto S
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aD)))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(iS)+4)))
	bQ = base.B2i32(iT&15 != 0)
S:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 48
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = iU
	aE = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = iV
	ep = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if ep == 0 {
		aM = eo
		goto o
	}
	U = c + 16
	K = c + 32
	eq = c + 128
	aF = 0
	bR = 1
	bS = 0
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if uint32(aF) < uint32(er) {
		goto ck
	}
	jy = m.G0
	aL = jy - 16
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL)+4)) = er
	*(*int32)(unsafe.Add(a, uint32(aL))) = aF
	m.StepsLeft = b - 1
	jz = Fn10873(m, 8584077, aL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = jz
	base.Wasm_trap_unreachable()
	for {
	}
o:
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(j0))) = j1
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(j2))) = j3
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(j4))) = j5
	b9 = aM
	goto an
cl:
	aM = 0
	goto o
f:
	goto cl
a:
	eS = 1
	eT = aF + eS
	if ep != eT {
		aF = eT
		bR = r
		bS = bS + 4
		goto cj
	}
	aM = eS
	goto o
g:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if eH == 0 {
		goto T
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if eI&1 != 0 {
		goto T
	}
	if bQ == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn6985(m, c+120, eH, l0, eI)
	a = m.M
	b = m.StepsLeft
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if jA == 0 {
		goto U
	}
T:
	m.StepsLeft = b - 1
	jB = Fn6838(m, l0, l1, K, U, 1)
	a = m.M
	b = m.StepsLeft
	if jB != 0 {
		r = q
		goto a
	}
	goto f
cm:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	iW = *(*int32)(unsafe.Add(a, uint32(c)+64))
	iX = *(*int32)(unsafe.Add(a, uint32(iW+bS)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = iX
	iY = *(*int32)(unsafe.Add(a, uint32(l3)))
	if iY == 0 {
		q = bR
		goto cn
	}
	m.StepsLeft = b - 1
	es = Fn6849(m, l0, l3, K, c+120)
	a = m.M
	b = m.StepsLeft
	bT = es & bR
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if es != 0 {
		goto co
	}
	et = 1
cp:
	switch et {
	case 0:
		q = bT
	default:
		aM = bT
		goto o
	case 4:
		r = bT
		goto a
	}
cn:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+116))
	eu = *(*int32)(unsafe.Add(a, uint32(bU)))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(eu)+4)))
	if i0&16 == 0 {
		goto p
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(eu)))
	bV = *(*int32)(unsafe.Add(a, uint32(i1)))
	if base.B2i32(25493792 <= uint32(bV))&base.B2i32(uint32(bV) < 25494656) != 0 {
		goto p
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if bW != 0 {
		goto cq
	}
cr:
	bX = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if bX&1 == 0 {
		goto A
	}
	ev = int32(uint32(bX) >> 1)
	ew = *(*int32)(unsafe.Add(a, uint32(bU)+12))
	i4 = *(*int32)(unsafe.Add(a, uint32(ew-12)))
	if uint32(i4) <= uint32(ev) {
		goto A
	}
	aN = *(*int64)(unsafe.Add(a, uint32(ew+ev<<3)))
	i5 = base.B2i32(aN&-4294967296 == -506806140928)
	if i5&base.B2i32(base.I32_wrap_i64(aN) != 1) != 0 {
		goto cm
	}
	if aN&-4294967296 == -506806140928 {
		goto A
	}
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = aN
	goto g
co:
	et = iZ << 2 & 4
	goto cp
p:
	m.StepsLeft = b - 1
	jm = Fn1824(m, l0, i, K, c+7)
	a = m.M
	b = m.StepsLeft
	if jm == 0 {
		goto f
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if jn != 1 {
		r = q
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = aE
	jo = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(aE))) = c + 120
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = jo
	eE = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = base.I64_extend_i32_u(eE) | -498216206336
	jp = *(*int32)(unsafe.Add(a, uint32(eE)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	jr = *(*int32)(unsafe.Add(a, uint32(jq)))
	eF = *(*int32)(unsafe.Add(a, uint32(jr)+20))
	if eF != 0 {
		goto cs
	}
ct:
	m.StepsLeft = b - 1
	js = Fn6978(m, l0, i, eq, K, U)
	a = m.M
	b = m.StepsLeft
	jt = *(*int32)(unsafe.Add(a, uint32(c)+120))
	ju = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(jt))) = ju
	if js != 0 {
		goto g
	}
	goto f
cq:
	i2 = *(*int32)(unsafe.Add(a, uint32(bW)+12))
	if i2 != 0 {
		goto p
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if i3 != 0 {
		goto p
	}
	goto cr
A:
	m.StepsLeft = b - 1
	Fn6985(m, c+120, bU, l0, bX)
	a = m.M
	b = m.StepsLeft
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if i6 == 0 {
		r = q
		goto a
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if A&2 == 0 {
		r = q
		goto a
	}
	if A&24 == 0 {
		goto cu
	}
	ja = m.G0
	B = ja - 16
	m.G0 = B
	aG = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(B))) = aG
	kh = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aH
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = kh | -498216206336
	if A&24 == 0 {
		goto cv
	}
	*(*int64)(unsafe.Add(a, uint32(U))) = -523986010112
	if A&16 == 0 {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	jj = Fn7009(m, l0, i, B+8, K, A, U)
	a = m.M
	b = m.StepsLeft
	jk = *(*int32)(unsafe.Add(a, uint32(B)))
	jl = *(*int32)(unsafe.Add(a, uint32(B)+4))
	aI = jl
	aJ = jj
	aK = jk
B:
	*(*int32)(unsafe.Add(a, uint32(aK))) = aI
	m.G0 = B + 16
	if aJ != 0 {
		goto g
	}
	goto f
cu:
	bY = int32(uint32(A) >> 8)
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+116))
	i7 = *(*int32)(unsafe.Add(a, uint32(bZ)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7)+4))
	ex = int32(uint32(i8)>>6) & 31
	if uint32(bY) < uint32(ex) {
		goto cy
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	ey = i9 + (bY-ex)<<3
cz:
	kg = *(*int64)(unsafe.Add(a, uint32(ey)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = kg
	goto g
cy:
	ey = bZ + bY<<3 + 16
	goto cz
cv:
	b0 = int32(uint32(A) >> 8)
	b1 = *(*int32)(unsafe.Add(a, uint32(i)))
	jb = *(*int32)(unsafe.Add(a, uint32(b1)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	ez = int32(uint32(jc)>>6) & 31
	if uint32(b0) < uint32(ez) {
		goto cA
	}
	jd = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	eA = jd + (b0-ez)<<3
cB:
	ki = *(*int64)(unsafe.Add(a, uint32(eA)))
	*(*int64)(unsafe.Add(a, uint32(U))) = ki
	aI = aH
	aJ = 1
	aK = aG
	goto B
cA:
	eA = b1 + b0<<3 + 16
	goto cB
cw:
	eB = 1
	if A&8 == 0 {
		aI = aH
		aJ = eB
		aK = aG
		goto B
	}
	b2 = int32(uint32(A) >> 8)
	b3 = *(*int32)(unsafe.Add(a, uint32(i)))
	je = *(*int32)(unsafe.Add(a, uint32(b3)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+4))
	eC = int32(uint32(jf)>>6) & 31
	if uint32(b2) < uint32(eC) {
		goto cC
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	eD = jg + (b2-eC)<<3
cD:
	jh = *(*int32)(unsafe.Add(a, uint32(eD)))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	if ji == 0 {
		aI = aH
		aJ = eB
		aK = aG
		goto B
	}
	goto cx
cC:
	eD = b3 + b2<<3 + 16
	goto cD
cE:
	m.StepsLeft = b - 1
	jv = m.T0[eG].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, eq, K, U)
	a = m.M
	b = m.StepsLeft
	jw = *(*int32)(unsafe.Add(a, uint32(c)+120))
	jx = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(jw))) = jx
	if jv != 0 {
		goto g
	}
	goto f
cs:
	eG = *(*int32)(unsafe.Add(a, uint32(eF)+12))
	if eG != 0 {
		goto cE
	}
	goto ct
U:
	m.StepsLeft = b - 1
	jC = Fn5893(m, l0, c+44, K, 7, c+120)
	a = m.M
	b = m.StepsLeft
	if jC == 0 {
		goto f
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+120))
	V = *(*int32)(unsafe.Add(a, uint32(c)+44))
	jD = *(*int32)(unsafe.Add(a, uint32(V)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD)+4))
	eJ = int32(uint32(jE)>>6) & 31
	if uint32(w) < uint32(eJ) {
		goto cF
	}
	jF = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eK = jF + (w-eJ)<<3
cG:
	cf = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(eK))) = cf
	if uint64(cf) < 18446743571198377984 {
		r = q
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cf)&-1048576)))
	if h == 0 {
		r = q
		goto a
	}
	eL = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if eL != V {
		goto C
	}
	W = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(w) < uint32(W) {
		goto cH
	}
	jH = *(*int32)(unsafe.Add(a, uint32(h)+196))
	eN = jH + W
	if uint32(eN) < uint32(w) {
		goto C
	}
	b4 = eN
	b5 = w + 1
cI:
	if uint32(w) < uint32(W) {
		goto cJ
	}
	b6 = W
cK:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = b6
	if uint32(b5) < uint32(b4) {
		goto cL
	}
	eO = b5
cM:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = eO - b6
	r = q
	goto a
cF:
	eK = V + w<<3 + 16
	goto cG
C:
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if jI != 1 {
		r = q
		goto a
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(V&-1048576)))
	if jJ != 0 {
		r = q
		goto a
	}
	if eL != 0 {
		goto cN
	}
cO:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = w
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = V
	jL = *(*int32)(unsafe.Add(a, uint32(h)+172))
	jM = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(jL) < uint32(jM) {
		r = q
		goto a
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+272)))
	if jN == 0 {
		goto cP
	}
cQ:
	C = *(*int32)(unsafe.Add(a, uint32(h)+256))
	eQ = *(*int32)(unsafe.Add(a, uint32(C)+144))
	jQ = *(*int32)(unsafe.Add(a, uint32(eQ)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+968))
	if jR == 3 {
		goto V
	}
	jS = *(*int32)(unsafe.Add(a, uint32(C)+204))
	if jS != 99 {
		goto V
	}
	jT = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C)+208)) = jT
	jU = *(*int32)(unsafe.Add(a, uint32(C)+20))
	b7 = jU - 1
	eR = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if uint32(eR) <= uint32(b7) {
		goto cR
	}
	jV = *(*int32)(unsafe.Add(a, uint32(C)+8))
	jW = *(*int32)(unsafe.Add(a, uint32(jV+b7<<2)))
	*(*int32)(unsafe.Add(a, uint32(C)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(C))) = jW - -1048576
	jX = *(*int32)(unsafe.Add(a, uint32(eQ)))
	b8 = *(*int32)(unsafe.Add(a, uint32(jX)+68))
	jY = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(b8)+1260)), base.Ui32(int32(1))))
	jZ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b8)+1276)), uint32(jZ))
	m.StepsLeft = b - 1
	Fn7353(m, b8)
	a = m.M
	b = m.StepsLeft
V:
	r = q
	goto a
cH:
	eM = w + 1
	if uint32(eM) < uint32(W) {
		goto C
	}
	jG = *(*int32)(unsafe.Add(a, uint32(h)+196))
	b4 = jG + W
	b5 = eM
	goto cI
cJ:
	b6 = w
	goto cK
cL:
	eO = b4
	goto cM
cN:
	m.StepsLeft = b - 1
	jK = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if jK == 0 {
		goto h
	}
	goto cO
cP:
	eP = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+272)) = uint8(eP)
	jO = *(*int32)(unsafe.Add(a, uint32(h)+252))
	jP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(jO)+2284)), base.Ui32(eP)))
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn10874(m, b7, eR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1900(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var gZ, b, o, g0, g1, g2, dh, g3, g4, g5, U, g6, g7, g8, g9, ha int32
	var bs, di, hb, hc, k, bt, hd, C, ah, i, bu, he, hf, hg, bv, bw int32
	var hh, dj, hi, dk, hj, hk, hl, D, E, bx, dl, r, hm, dm, ai, dn int32
	var hn, ho, hp, do, hq, hr, hs, dp, by, bz, j, e, dq, ht, aj, dr int32
	var bA, ds, dt, bB, du, dv, bC, F, bD, hu, hv, bE, ak, dw, hw, al int32
	var dx, am, dy, an, bF, dz, hx, hy, bG, hz, hA, dA, dB, dC, dD, bH int32
	var dE, hB, hC, dF, dG, hD, p, hE, hF, dH, ao, G, ap, dI, bI, aq int32
	var l, dJ, hG, ar, bJ, dK, hH, dL, dM, hI, hJ, hK, bK, bL, bM, hL int32
	var hM, dN, hN, dO, hO, dP, hP, hQ, hR, dQ, dR, hS, hT, hU, hV, hW int32
	var hX, hY, hZ, dS, dT, h0, h1, h2, h3, h4, dU, h5, h6, h7, dV, dW int32
	var h8, h9, ia, ib, ic, id, ie, as, ig, dX, ih, H, dY, dZ, bN, ii int32
	var d0, bO, ij, ik, il, im, in, io, ip, iq, ir, is, bP, it, iu, d1 int32
	var at, iv, iw, d2, ix, au, iy, iz, d3, d4, d5, d6, d7, V, iA, s int32
	var d8, iB, iC, iD, d9, iE, ea, iF, d, bQ, iG, W, iH, iI, av, eb int32
	var iJ, aw, ec, bR, ed, ee, bS, ef, eg, bT, I, bU, iK, iL, bV, ax int32
	var eh, iM, ay, ei, az, ej, aA, bW, ek, iN, iO, bX, el, iP, iQ, aB int32
	var bY, em, bZ, iR, iS, en, iT, eo, iU, b0, b1, ep, eq, J, b2, iV int32
	var iW, b3, aC, er, iX, aD, es, aE, et, aF, b4, eu, iY, iZ, b5, i0 int32
	var ev, i1, i2, ew, i3, f, b6, i4, i5, ex, ey, K, i6, i7, ez, i8 int32
	var i9, ja, jb, q, eA, jc, jd, eB, je, jf, jg, jh, ji, jj, jk, jl int32
	var jm, X, eC, eD, eE, b7, jn, eF, jo, t, jp, eG, eH, jq, aG, u int32
	var jr, eI, js, aH, eJ, b8, eK, eL, b9, eM, eN, ca, L, cb, jt, ju int32
	var cc, aI, eO, jv, aJ, eP, aK, eQ, aL, cd, eR, jw, jx, ce, jy, eS int32
	var jz, eT, eU, cf, eV, jA, cg, Y, ch, jB, jC, eW, jD, eX, jE, eY int32
	var eZ, ci, jF, cj, ck, e0, jG, e1, e2, e3, jH, cl, cm, N, jI, e4 int32
	var jJ, aM, e5, cn, e6, e7, co, e8, e9, cp, O, cq, jK, jL, cr, aN int32
	var fa, jM, aO, fb, aP, fc, aQ, cs, fd, jN, jO, ct, fe, jP, v, ff int32
	var Z, jQ, fg, cu, fh, fi, P, aR, fj, jR, fk, fl, fm, fn, jS, aS int32
	var cv, jT, jU, aT, aU, fo, jV, aa, aV, fp, aW, fq, cw, fr, fs, ft int32
	var jW, fu, jX, ab, jY, fv, fw, jZ, fx, cx, w, h, x, ac, j0, fy int32
	var j1, j2, fz, j3, j4, j5, fA, cy, cz, j6, j7, fB, j8, fC, j9, fD int32
	var ka, cA, cB, fE, fF, Q, cC, kb, kc, cD, aX, fG, kd, aY, fH, aZ int32
	var fI, a0, cE, fJ, ke, kf, cF, kg, fK, kh, ki, fL, y, cG, a1, kj int32
	var kk, a2, a3, fM, kl, km, kn, fN, fO, fP, fQ, a4, a5, fR, fS, fT int32
	var ko, fU, cH, kp, fV, fW, kq, g, kr, fX, n, z, R, cI, fY, ks int32
	var kt, ku, fZ, kv, a6, a7, cJ, f0, cK, kw, a8, cL, a9, cM, kx, ba int32
	var f1, ky, f2, kz, bb, cN, f3, cO, cP, f4, f5, cQ, kA, bc, f6, kB int32
	var f7, kC, cR, cS, kD, cT, cU, f8, f9, ga, kE, gb, cV, cW, ad, kF int32
	var gc, kG, kH, gd, A, bd, cX, kI, kJ, be, bf, ge, kK, kL, kM, gf int32
	var gg, cY, gh, cZ, bg, gi, kN, c0, gj, kO, c1, c2, kP, gk, kQ, gl int32
	var kR, kS, kT, gm, kU, kV, kW, gn, gp, kX, kY, kZ, k0, k1, k2, k3 int32
	var bh, k4, gq, k5, gr, k6, c3, c4, gs, gt, S, c5, k7, k8, c6, bi int32
	var gu, k9, bj, gv, bk, gw, bl, c7, gx, la, lb, c8, lc, gy, ld, le int32
	var gz, ae, lf, lg, c9, da, db, gA, lh, li, lj, lk, gB, ll, bm, lm int32
	var dc, ln, lo, gC, T, gD, af, dd, gE, gF, ag, gG, lp, lq, gH, bn int32
	var gI, gJ, lr, gK, de, gL, gM, ls, lt, lu, lv, lw, lx, gN, B, ly int32
	var lz, df, lA, lB, lC, gO, lD, bo, lE int32
	var dg, gP, lF, lG, gQ, bp, bq, lH, lI, gR, lJ, lK, br, gS, lL, lM int64
	var lN, gT, gU, gV, lO, lP, lQ, lR, lS, gW, lT, lU, lV, gX, lW, lX int64
	var lY, lZ, gY, l3, l4, l5, l6, l7, l8 int64
	_, _, _ = g4, g7, lA
	gZ = m.G0
	b = gZ - 432
	m.G0 = b
	o = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = o
	if o != 0 {
		goto af
	}
ag:
	if l1 != 0 {
		goto ah
	}
	bs = 8637704
ai:
	dg = *(*int64)(unsafe.Add(a, uint32(bs)))
	gP = dg & -4294967296
	if gP == -498216206336 {
		goto aj
	}
	if dg&-17179869184 == -532575944704 {
		goto ak
	}
	m.StepsLeft = c - 1
	hc = Fn6871(m, l0, bs)
	a = m.M
	c = m.StepsLeft
	k = hc
al:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = k
	bt = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = bt
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	C = b + 100
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hd
	ah = 0
	if k == ah {
		B = ah
		goto b
	}
	i = b + 108
	bu = *(*int32)(unsafe.Add(a, uint32(k)))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+4)))
	if he&16 == 0 {
		D = k
		E = C
		goto f
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+8)))
	if hf&4 != 0 {
		D = k
		E = C
		goto f
	}
	hg = *(*int32)(unsafe.Add(a, uint32(bu)))
	bv = *(*int32)(unsafe.Add(a, uint32(hg)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if bw != 0 {
		goto am
	}
	if bv != 25380952 {
		goto o
	}
	D = k
	E = C
f:
	*(*int64)(unsafe.Add(a, uint32(b)+332)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 25358704
	bx = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = bx
	dl = b + 340
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = dl
	r = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = r
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = hm
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = bt
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = D
	dm = b + 136
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dm
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = ai
	*(*int64)(unsafe.Add(a, uint32(b)+192)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = 27
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = bx
	dn = 25361960
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = 103079215104
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = b + 324
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = b + 316
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+211)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = ai
	m.StepsLeft = c - 1
	hn = Fn6680(m, dm, l0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dn
	ho = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hp = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(ho))) = hp
	do = *(*int32)(unsafe.Add(a, uint32(b)+192))
	if do != 0 {
		goto an
	}
ao:
	hq = *(*int32)(unsafe.Add(a, uint32(b)+136))
	hr = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(hq))) = hr
	if hn == 0 {
		at = ah
		goto y
	}
	hs = *(*int32)(unsafe.Add(a, uint32(r)))
	dp = b + 136 | 4
	*(*int32)(unsafe.Add(a, uint32(r))) = dp
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 8
	by = 0
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = by
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = bx
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 8637788
	bz = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = bz
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = hs
	j = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if j != 0 {
		goto ap
	}
	dF = dp
	dG = 0
aq:
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = dG
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = 2
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = hD
	p = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = p
	gQ = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gQ
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = hE
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = gQ
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 0
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = hF
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 32 | 4
	bp = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25377396
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = bp
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bp
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = dF
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	if j != 0 {
		goto ar
	}
	dZ = by
as:
	bN = 0
	ii = *(*int32)(unsafe.Add(a, uint32(b)+156))
	m.StepsLeft = c - 1
	d0 = Fn1191(m, l0, dZ, ii, bN)
	a = m.M
	c = m.StepsLeft
	if d0 == bN {
		bO = bN
		goto z
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(d0) | -498216206336
	bO = 1
z:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 25377396
	ij = *(*int32)(unsafe.Add(a, uint32(b)+36))
	ik = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(ij))) = ik
	il = *(*int32)(unsafe.Add(a, uint32(b)+112))
	im = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(il))) = im
	in = *(*int32)(unsafe.Add(a, uint32(b)+80))
	io = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(in))) = io
	ip = *(*int32)(unsafe.Add(a, uint32(b)+296))
	iq = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(b)+124))
	is = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(ir))) = is
	bP = bO
at:
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 8637672
	it = *(*int32)(unsafe.Add(a, uint32(b)+140))
	iu = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(it))) = iu
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if d1 == bz {
		at = bP
		goto y
	}
	m.StepsLeft = c - 1
	Fn1062(m, d1)
	a = m.M
	c = m.StepsLeft
	at = bP
y:
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 25358724
	iv = *(*int32)(unsafe.Add(a, uint32(b)+316))
	iw = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(iv))) = iw
	d2 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if d2 == dl {
		B = at
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, d2)
	a = m.M
	c = m.StepsLeft
	B = at
b:
	ly = *(*int32)(unsafe.Add(a, uint32(b)+100))
	lz = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(ly))) = lz
	df = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if df != 0 {
		goto au
	}
av:
	m.G0 = b + 432
	m.StepsLeft = c
	return B
af:
	g0 = 8429958
	g1 = 8444506
	g2 = b + 20
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	g3 = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(g3) <= uint32(dh) {
		goto aw
	}
ax:
	g4 = 4
	g5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+4))))
	U = g5 + dh*40
	g6 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U))), uint32(g0))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U)+4)), uint32(g1))
	g7 = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U)+8)), uint32(g2))
	g8 = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U)+32)), uint32(g8))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U)+24)), uint32(g6))
	g9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	ha = g9 + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+8)), uint32(ha))
	goto ag
aw:
	m.StepsLeft = c - 1
	Fn5250(m, o)
	a = m.M
	c = m.StepsLeft
	goto ax
ay:
	gO = 0
	lD = m.G0
	bo = lD - 16
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = gO
	*(*int32)(unsafe.Add(a, uint32(bo))) = gO
	m.StepsLeft = c - 1
	lE = Fn10873(m, 8584077, bo)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = lE
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	bs = l2 + 16
	goto ai
aj:
	k = base.I32_wrap_i64(dg)
	goto al
ak:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if gP == -532575944704 {
		goto az
	}
	di = 8529440
aA:
	*(*int32)(unsafe.Add(a, uint32(b))) = di
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = 0
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = hb
	B = 0
	goto b
az:
	di = 8480040
	goto aA
o:
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 312 | 4
	d3 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = d3
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 8637788
	d4 = 1
	d5 = l0 | d4
	*(*int32)(unsafe.Add(a, uint32(b)+328)) = d5
	d6 = b + 352
	*(*int32)(unsafe.Add(a, uint32(b)+332)) = d6
	d7 = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = d7
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = iz
	*(*int32)(unsafe.Add(a, uint32(b)+344)) = 8
	V = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = V
	gR = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = gR
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = iA
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = V
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gR
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 296
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = b + 416
	*(*uint8)(unsafe.Add(a, uint32(b)+88)) = uint8(d3)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0
	s = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d8 = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	iB = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[8])))
	if d8 == iB {
		goto aB
	}
	d9 = d8
aC:
	iE = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[9])))
	ea = iE + d9<<3
	*(*int32)(unsafe.Add(a, uint32(ea))) = 669
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = b + 80
	iF = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	*(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7]))) = iF + 1
aD:
	d = b + 328
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iG = *(*int32)(unsafe.Add(a, uint32(bQ)+12))
	W = *(*int32)(unsafe.Add(a, uint32(iG-12)))
	if W == 0 {
		aB = W
		bY = bQ
		goto A
	}
	iH = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if uint32(W) <= uint32(iH) {
		aB = W
		bY = bQ
		goto A
	}
	iI = *(*int32)(unsafe.Add(a, uint32(b)+336))
	av = W - iI
	eb = b + 352
	if av == 1 {
		goto aE
	}
aF:
	aw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ec = 1
	if av == ec {
		goto aG
	}
	bS = av + aw
	if base.B2i32(uint32(bS) < uint32(av))|base.B2i32(134217727 < uint32(bS)) != 0 {
		bT = 0
		goto B
	}
	ef = 1
	eg = 3
	bT = int32(uint32(ef<<(uint(0-base.I32_clz(bS<<(uint(eg)%32)-ef))%32)) >> (uint(eg) % 32))
B:
	I = bT
C:
	if I == 0 {
		goto aH
	}
	iL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if iL != eb {
		goto aI
	}
	bV = I
aJ:
	m.StepsLeft = c - 1
	ax = Fn163(m, d, bV)
	a = m.M
	c = m.StepsLeft
	if ax != 0 {
		goto aK
	}
aL:
	bX = base.B2i32(ax != 0)
D:
	if bX == 0 {
		goto c
	}
	el = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iP = *(*int32)(unsafe.Add(a, uint32(el)+12))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP-12)))
	aB = iQ
	bY = el
A:
	if aB != 0 {
		goto aM
	}
	f = bY
aN:
	b6 = b + 304
	i4 = *(*int32)(unsafe.Add(a, uint32(f)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	ex = *(*int32)(unsafe.Add(a, uint32(i5)))
	if base.B2i32(uint32(ex) < 25493792)|base.B2i32(25494656 <= uint32(ex)) != 0 {
		goto k
	}
	ey = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if ey == 0 {
		goto aO
	}
	t = ey
aP:
	if uint32(t) < 268435454 {
		goto aQ
	}
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	eG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jp + eG
	eH = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 129, eH, eG)
	a = m.M
	c = m.StepsLeft
	jq = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jq - 1
	T = eH
l:
	gD = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if gD == 0 {
		goto p
	}
	af = *(*int32)(unsafe.Add(a, uint32(gD)+112))
	dd = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[7])))
	if dd == 0 {
		goto p
	}
	gE = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[9])))
	gF = dd << 3
	ag = gE
	gG = gF
aR:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lp = *(*int32)(unsafe.Add(a, uint32(ag)))
	if lp != 669 {
		goto E
	}
	lq = *(*int32)(unsafe.Add(a, uint32(ag+4)))
	if lq != b+80 {
		goto E
	}
	gH = ag + 8
	if uint32(gH) < uint32(gE+gF) {
		goto aS
	}
	de = dd
aT:
	if de == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[7]))) = de - 1
p:
	ls = *(*int32)(unsafe.Add(a, uint32(b)+296))
	lt = *(*int32)(unsafe.Add(a, uint32(b)+300))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lt
	lu = *(*int32)(unsafe.Add(a, uint32(b)+416))
	lv = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(lu))) = lv
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = 8637672
	lw = *(*int32)(unsafe.Add(a, uint32(b)+316))
	lx = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(lw))) = lx
	gN = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if gN == d6 {
		B = T
		goto b
	}
	m.StepsLeft = c - 1
	Fn1062(m, gN)
	a = m.M
	c = m.StepsLeft
	B = T
	goto b
am:
	if bv == 25380952 {
		D = k
		E = C
		goto f
	}
	hh = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if hh != 0 {
		D = k
		E = C
		goto f
	}
	dj = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if dj == 0 {
		goto o
	}
	m.StepsLeft = c - 1
	hi = m.T0[dj].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	c = m.StepsLeft
	if hi == 0 {
		B = ah
		goto b
	}
	dk = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hj = *(*int32)(unsafe.Add(a, uint32(dk)))
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+8)))
	if hk&4 == 0 {
		goto o
	}
	hl = *(*int32)(unsafe.Add(a, uint32(bt)))
	D = dk
	E = hl
	goto f
an:
	m.StepsLeft = c - 1
	Fn1062(m, do)
	a = m.M
	c = m.StepsLeft
	goto ao
aU:
	ix = m.G0
	au = ix - 16
	m.G0 = au
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(au))) = l
	m.StepsLeft = c - 1
	iy = Fn10873(m, 8584077, au)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = iy
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if 9 <= uint32(j) {
		goto aV
	}
	dA = bz
	dB = 0
aW:
	dC = 3
	dD = dA + dB<<(uint(dC)%32)
	bH = dD
aX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(bH))) = -523986010112
	dE = bH + 8
	if uint32(dE) < uint32(dD+j<<(uint(dC)%32)) {
		bH = dE
		goto aX
	}
	hB = *(*int32)(unsafe.Add(a, uint32(r)))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+160))
	dF = hB
	dG = hC + j
	goto aq
aV:
	e = b + 152
	dq = b + 176
	if j == 1 {
		goto aY
	}
aZ:
	aj = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dr = 1
	if j == dr {
		goto a0
	}
	bB = j + aj
	if base.B2i32(uint32(bB) < uint32(j))|base.B2i32(134217727 < uint32(bB)) != 0 {
		bC = 0
		goto F
	}
	du = 1
	dv = 3
	bC = int32(uint32(du<<(uint(0-base.I32_clz(bB<<(uint(dv)%32)-du))%32)) >> (uint(dv) % 32))
F:
	F = bC
G:
	if F == 0 {
		goto a1
	}
	hv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hv != dq {
		goto a2
	}
	bE = F
a3:
	m.StepsLeft = c - 1
	ak = Fn163(m, e, bE)
	a = m.M
	c = m.StepsLeft
	if ak != 0 {
		goto a4
	}
a5:
	bG = base.B2i32(ak != 0)
H:
	if bG == 0 {
		goto a6
	}
	hz = *(*int32)(unsafe.Add(a, uint32(b)+160))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+156))
	dA = hA
	dB = hz
	goto aW
a2:
	m.StepsLeft = c - 1
	am = Fn163(m, e, F)
	a = m.M
	c = m.StepsLeft
	if am != 0 {
		goto a7
	}
a8:
	bG = base.B2i32(am != 0)
	goto H
aY:
	ht = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ht == dq {
		bE = 16
		goto a3
	}
	goto aZ
a0:
	if aj == 0 {
		bC = dr
		goto F
	}
	if 134217727 < uint32(aj) {
		F = 0
		goto G
	}
	bA = 1
	ds = aj << (uint(bA) % 32)
	dt = ds << 3
	F = base.B2i32(7 < uint32(bA<<(uint(0-base.I32_clz(dt-bA))%32)-dt)) | ds
	goto G
a1:
	bD = *(*int32)(unsafe.Add(a, uint32(e)))
	if bD&1 != 0 {
		goto a9
	}
	hu = 1
	*(*uint8)(unsafe.Add(a, uint32(bD)+74)) = uint8(hu)
ba:
	bG = 0
	goto H
a9:
	m.StepsLeft = c - 1
	Fn6732(m, bD&-2)
	a = m.M
	c = m.StepsLeft
	goto ba
a4:
	dw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	hw = *(*int32)(unsafe.Add(a, uint32(e)+8))
	al = 0
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dx = al + dw
	if !(uint32(dx) < uint32(dw+hw<<3)) {
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = bE
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = ak
		goto a5
	}
	lF = *(*int64)(unsafe.Add(a, uint32(dx)))
	*(*int64)(unsafe.Add(a, uint32(al+ak))) = lF
	al = al + 8
	goto bb
a7:
	dy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = 0
	bF = dy
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dz = an + dy
	hx = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if !(uint32(dz) < uint32(bF+hx<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, bF)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(e)+16)) = F
		*(*int32)(unsafe.Add(a, uint32(e)+4)) = am
		goto a8
	}
	lG = *(*int64)(unsafe.Add(a, uint32(dz)))
	*(*int64)(unsafe.Add(a, uint32(an+am))) = lG
	hy = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = an + 8
	bF = hy
	goto bc
a6:
	bP = 0
	goto at
ar:
	dH = b + 48
	ao = b + 88
	G = b + 132
	ap = b + 424
	dI = 0
	bI = dI
	aq = dI
	l = by
bd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	if uint32(aq) < uint32(dJ) {
		goto be
	}
	ie = m.G0
	as = ie - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(as))) = aq
	m.StepsLeft = c - 1
	ig = Fn10873(m, 8584077, as)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ig
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	dZ = H
	goto as
g:
	dY = aq + 1
	if j != dY {
		bI = bI + 4
		aq = dY
		l = H
		goto bd
	}
	goto bf
d:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if uint32(dX) <= uint32(l) {
		goto aU
	}
	ih = *(*int32)(unsafe.Add(a, uint32(b)+156))
	lI = *(*int64)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(ih+l<<3))) = lI
	H = l + 1
	goto g
bg:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
be:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+328))
	ar = *(*int32)(unsafe.Add(a, uint32(hG+bI)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = ar
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+108))
	dK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(dK)+4)))
	if hH&16 != 0 {
		goto bh
	}
	hY = *(*int32)(unsafe.Add(a, uint32(dK)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	dS = *(*int32)(unsafe.Add(a, uint32(hZ)+20))
	if dS != 0 {
		goto bi
	}
bj:
	m.StepsLeft = c - 1
	h0 = Fn7007(m, l0, i, G, dH)
	a = m.M
	c = m.StepsLeft
	if h0 != 0 {
		goto I
	}
h:
	bO = 0
	goto z
bh:
	if ar&1 == 0 {
		goto J
	}
	dL = int32(uint32(ar) >> 1)
	dM = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	hI = *(*int32)(unsafe.Add(a, uint32(dM-12)))
	if uint32(hI) <= uint32(dL) {
		goto J
	}
	bq = *(*int64)(unsafe.Add(a, uint32(dM+dL<<3)))
	hJ = base.B2i32(bq&-4294967296 == -506806140928)
	if hJ&base.B2i32(base.I32_wrap_i64(bq) != 1) != 0 {
		goto bg
	}
	if bq&-4294967296 != -506806140928 {
		*(*int64)(unsafe.Add(a, uint32(b)+88)) = bq
		goto d
	}
J:
	m.StepsLeft = c - 1
	Fn6985(m, b+24, bJ, l0, ar)
	a = m.M
	c = m.StepsLeft
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+28)))
	if hK == 0 {
		H = l
		goto g
	}
	bK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if bK&2 == 0 {
		H = l
		goto g
	}
	if bK&24 == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = p
	hO = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b + 416
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = hO
	dP = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_extend_i32_u(dP) | -498216206336
	hP = *(*int32)(unsafe.Add(a, uint32(dP)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)))
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	dQ = *(*int32)(unsafe.Add(a, uint32(hR)+20))
	if dQ != 0 {
		goto bl
	}
bm:
	m.StepsLeft = c - 1
	hS = Fn6978(m, l0, i, ap, G, ao)
	a = m.M
	c = m.StepsLeft
	hT = *(*int32)(unsafe.Add(a, uint32(b)+416))
	hU = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hU
	if hS != 0 {
		goto d
	}
	goto h
bk:
	bL = int32(uint32(bK) >> 8)
	bM = *(*int32)(unsafe.Add(a, uint32(b)+108))
	hL = *(*int32)(unsafe.Add(a, uint32(bM)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+4))
	dN = int32(uint32(hM)>>6) & 31
	if uint32(bL) < uint32(dN) {
		goto bn
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	dO = hN + (bL-dN)<<3
bo:
	lH = *(*int64)(unsafe.Add(a, uint32(dO)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = lH
	goto d
bn:
	dO = bM + bL<<3 + 16
	goto bo
bp:
	m.StepsLeft = c - 1
	hV = m.T0[dR].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, ap, G, ao)
	a = m.M
	c = m.StepsLeft
	hW = *(*int32)(unsafe.Add(a, uint32(b)+416))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hX
	if hV != 0 {
		goto d
	}
	goto h
bl:
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+12))
	if dR != 0 {
		goto bp
	}
	goto bm
I:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+72)))
	if h2 == 0 {
		H = l
		goto g
	}
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if h3&8 == 0 {
		H = l
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+416)) = p
	h4 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = b + 416
	*(*int32)(unsafe.Add(a, uint32(b)+420)) = h4
	dU = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+424)) = base.I64_extend_i32_u(dU) | -498216206336
	h5 = *(*int32)(unsafe.Add(a, uint32(dU)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	dV = *(*int32)(unsafe.Add(a, uint32(h7)+20))
	if dV != 0 {
		goto bq
	}
br:
	m.StepsLeft = c - 1
	h8 = Fn6978(m, l0, i, ap, G, ao)
	a = m.M
	c = m.StepsLeft
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+416))
	ia = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(h9))) = ia
	if h8 != 0 {
		goto d
	}
	goto h
bs:
	m.StepsLeft = c - 1
	h1 = m.T0[dT].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, i, G, dH)
	a = m.M
	c = m.StepsLeft
	if h1 == 0 {
		goto h
	}
	goto I
bi:
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+20))
	if dT != 0 {
		goto bs
	}
	goto bj
bt:
	m.StepsLeft = c - 1
	ib = m.T0[dW].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, ap, G, ao)
	a = m.M
	c = m.StepsLeft
	ic = *(*int32)(unsafe.Add(a, uint32(b)+416))
	id = *(*int32)(unsafe.Add(a, uint32(b)+420))
	*(*int32)(unsafe.Add(a, uint32(ic))) = id
	if ib != 0 {
		goto d
	}
	goto h
bq:
	dW = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	if dW != 0 {
		goto bt
	}
	goto br
bu:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 0
	goto aD
aB:
	m.StepsLeft = c - 1
	iC = Fn11146(m, s+5184, 8)
	a = m.M
	c = m.StepsLeft
	if iC == 0 {
		goto bu
	}
	iD = *(*int32)(unsafe.Add(a, uint32(s)+uint32(_consts[7])))
	d9 = iD
	goto aC
e:
	dc = 0
	ln = *(*int32)(unsafe.Add(a, uint32(b)+336))
	lo = *(*int32)(unsafe.Add(a, uint32(b)+332))
	m.StepsLeft = c - 1
	gC = Fn1191(m, l0, ln, lo, dc)
	a = m.M
	c = m.StepsLeft
	if gC == dc {
		T = dc
		goto l
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(gC) | -498216206336
	T = 1
	goto l
bv:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	ll = m.G0
	bm = ll - 16
	m.G0 = bm
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = eW
	*(*int32)(unsafe.Add(a, uint32(bm))) = Y
	m.StepsLeft = c - 1
	lm = Fn10873(m, 8584077, bm)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = lm
	base.Wasm_trap_unreachable()
	for {
	}
c:
	T = 0
	goto l
aI:
	m.StepsLeft = c - 1
	az = Fn163(m, d, I)
	a = m.M
	c = m.StepsLeft
	if az != 0 {
		goto bx
	}
by:
	bX = base.B2i32(az != 0)
	goto D
aE:
	iJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if iJ == eb {
		bV = 16
		goto aJ
	}
	goto aF
aG:
	if aw == 0 {
		bT = ec
		goto B
	}
	if 134217727 < uint32(aw) {
		I = 0
		goto C
	}
	bR = 1
	ed = aw << (uint(bR) % 32)
	ee = ed << 3
	I = base.B2i32(7 < uint32(bR<<(uint(0-base.I32_clz(ee-bR))%32)-ee)) | ed
	goto C
aH:
	bU = *(*int32)(unsafe.Add(a, uint32(d)))
	if bU&1 != 0 {
		goto bz
	}
	iK = 1
	*(*uint8)(unsafe.Add(a, uint32(bU)+74)) = uint8(iK)
bA:
	bX = 0
	goto D
bz:
	m.StepsLeft = c - 1
	Fn6732(m, bU&-2)
	a = m.M
	c = m.StepsLeft
	goto bA
aK:
	eh = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ay = 0
bB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ei = ay + eh
	if !(uint32(ei) < uint32(eh+iM<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = bV
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = ax
		goto aL
	}
	lJ = *(*int64)(unsafe.Add(a, uint32(ei)))
	*(*int64)(unsafe.Add(a, uint32(ay+ax))) = lJ
	ay = ay + 8
	goto bB
bx:
	ej = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = 0
	bW = ej
bC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ek = aA + ej
	iN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(ek) < uint32(bW+iN<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, bW)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = I
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = az
		goto by
	}
	lK = *(*int64)(unsafe.Add(a, uint32(ek)))
	*(*int64)(unsafe.Add(a, uint32(aA+az))) = lK
	iO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = aA + 8
	bW = iO
	goto bC
aM:
	em = aB
	bZ = 0
bD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iR = *(*int32)(unsafe.Add(a, uint32(b)+108))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+12))
	br = *(*int64)(unsafe.Add(a, uint32(iS+bZ)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = br
	gS = br & -4294967296
	if base.B2i32(base.I32_wrap_i64(br) != 1)&base.B2i32(gS == -506806140928) != 0 {
		goto bv
	}
	if gS != -506806140928 {
		goto bE
	}
bF:
	ew = em - 1
	if ew != 0 {
		em = ew
		bZ = bZ + 8
		goto bD
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	f = i3
	goto aN
bE:
	en = *(*int32)(unsafe.Add(a, uint32(b)+336))
	iT = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if en == iT {
		goto bG
	}
	ev = en
	gT = br
bH:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int64)(unsafe.Add(a, uint32(i1+ev<<3))) = gT
	i2 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = i2 + 1
	goto bF
bG:
	eo = b + 352
	iU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if iU == eo {
		b3 = 16
		goto bI
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if b0 == 0 {
		goto bJ
	}
	if 134217727 < uint32(b0) {
		J = 0
		goto K
	}
	b1 = 1
	ep = b0 << (uint(b1) % 32)
	eq = ep << 3
	J = base.B2i32(7 < uint32(b1<<(uint(0-base.I32_clz(eq-b1))%32)-eq)) | ep
K:
	if J == 0 {
		goto bK
	}
	iW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if iW != eo {
		goto bL
	}
	b3 = J
bI:
	m.StepsLeft = c - 1
	aC = Fn163(m, d, b3)
	a = m.M
	c = m.StepsLeft
	if aC != 0 {
		goto bM
	}
bN:
	b5 = base.B2i32(aC != 0)
L:
	if b5 == 0 {
		goto c
	}
	lN = *(*int64)(unsafe.Add(a, uint32(b)+304))
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+336))
	ev = i0
	gT = lN
	goto bH
bL:
	m.StepsLeft = c - 1
	aE = Fn163(m, d, J)
	a = m.M
	c = m.StepsLeft
	if aE != 0 {
		goto bO
	}
bP:
	b5 = base.B2i32(aE != 0)
	goto L
bJ:
	J = 1
	goto K
bK:
	b2 = *(*int32)(unsafe.Add(a, uint32(d)))
	if b2&1 != 0 {
		goto bQ
	}
	iV = 1
	*(*uint8)(unsafe.Add(a, uint32(b2)+74)) = uint8(iV)
bR:
	b5 = 0
	goto L
bQ:
	m.StepsLeft = c - 1
	Fn6732(m, b2&-2)
	a = m.M
	c = m.StepsLeft
	goto bR
bM:
	er = *(*int32)(unsafe.Add(a, uint32(d)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aD = 0
bS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	es = aD + er
	if !(uint32(es) < uint32(er+iX<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = b3
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aC
		goto bN
	}
	lL = *(*int64)(unsafe.Add(a, uint32(es)))
	*(*int64)(unsafe.Add(a, uint32(aD+aC))) = lL
	aD = aD + 8
	goto bS
bO:
	et = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = 0
	b4 = et
bT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eu = aF + et
	iY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(eu) < uint32(b4+iY<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, b4)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = J
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aE
		goto bP
	}
	lM = *(*int64)(unsafe.Add(a, uint32(eu)))
	*(*int64)(unsafe.Add(a, uint32(aF+aE))) = lM
	iZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aF = aF + 8
	b4 = iZ
	goto bT
k:
	jE = *(*int32)(unsafe.Add(a, uint32(b)+344))
	eY = *(*int32)(unsafe.Add(a, uint32(b)+108))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	ci = *(*int32)(unsafe.Add(a, uint32(eZ)+16))
	if ci != 0 {
		goto bU
	}
	N = 0
bV:
	jI = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if uint32(jE) < uint32(N+jI) {
		goto bW
	}
	v = eZ
	ff = eY
bX:
	Z = 0
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if jQ&16 == Z {
		ab = Z
		goto i
	}
	fg = *(*int32)(unsafe.Add(a, uint32(v)+4))
	cu = fg & 15
	if cu == 0 {
		ab = Z
		goto i
	}
	fh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fi = 48
	if fg&fi == fi {
		goto bY
	}
	aa = fh
	aV = cu
bZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aa)))
	aW = aa + aV<<2
	fq = aV
	cw = aa + aV<<1 + 34
b0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if fp&8 == 0 {
		goto b1
	}
	fs = int32(*(*uint16)(unsafe.Add(a, uint32(cw))))
	ft = 0
	if base.B2i32(fs&24 == ft)|base.B2i32(fs&2 == ft) != 0 {
		goto q
	}
b2:
	jW = *(*int32)(unsafe.Add(a, uint32(aW)))
	if jW&7 != 4 {
		goto M
	}
q:
	fu = fq - 1
	if fu != 0 {
		aW = aW - 4
		fq = fu
		cw = cw - 2
		goto b0
	}
	if fp&16 == 0 {
		ab = Z
		goto i
	}
	jX = *(*int32)(unsafe.Add(a, uint32(aa)+36))
	aa = jX
	aV = 8
	goto bZ
aQ:
	aG = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if uint32(aG) < uint32(t) {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = t
	if t == 0 {
		goto k
	}
b4:
	cg = 0
	Y = cg
	ch = cg
b5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b)+108))
	m.StepsLeft = c - 1
	jC = Fn6154(m, jB, l0, Y, b6)
	a = m.M
	c = m.StepsLeft
	if jC == 0 {
		T = cg
		goto l
	}
	eW = *(*int32)(unsafe.Add(a, uint32(b)+336))
	if uint32(eW) <= uint32(Y) {
		goto bw
	}
	jD = *(*int32)(unsafe.Add(a, uint32(b)+332))
	lQ = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(jD+ch))) = lQ
	eX = Y + 1
	if t != eX {
		Y = eX
		ch = ch + 8
		goto b5
	}
	goto k
m:
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = 0
	goto k
aO:
	K = 0
	i6 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(i6-16))))
	if i7&8 != 0 {
		q = K
		goto a
	}
	gU = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if gU&-4294967296 == -515396075520 {
		q = K
		goto a
	}
	ez = base.I32_wrap_i64(gU)
	if ez == 0 {
		q = K
		goto a
	}
	gV = *(*int64)(unsafe.Add(a, uint32(ez+40)))
	if base.B2i32(gV&8 == 0) == 0 {
		goto b6
	}
	if gV&16 == 0 {
		q = K
		goto a
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if i8 != 0 {
		q = K
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if i9 != 0 {
		q = K
		goto a
	}
	ja = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if ja != 0 {
		q = 1
		goto a
	}
	jb = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	q = base.B2i32(jb != 0)
a:
	eA = q
b7:
	if eA != 0 {
		goto m
	}
	jc = *(*int32)(unsafe.Add(a, uint32(f)+12))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(jc-16))))
	if jd&8 == 0 {
		goto m
	}
	eB = *(*int32)(unsafe.Add(a, uint32(f+16)))
	je = *(*int32)(unsafe.Add(a, uint32(eB)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)))
	jg = *(*int32)(unsafe.Add(a, uint32(jf)))
	if jg != 25489056 {
		goto m
	}
	jh = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if jh == 0 {
		goto m
	}
	ji = *(*int32)(unsafe.Add(a, uint32(eB+16)))
	jj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ji)+8))))
	jk = *(*int32)(unsafe.Add(a, uint32(f+32)))
	jl = *(*int32)(unsafe.Add(a, uint32(f)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	X = *(*int32)(unsafe.Add(a, uint32(jm)))
	if base.B2i32(uint32(X) < 25493792)|base.B2i32(25494656 <= uint32(X)) != 0 {
		goto b8
	}
	eC = 25494368
	if uint32(X) < uint32(eC) {
		goto b9
	}
	eD = eC
ca:
	if uint32(X) < 25494080 {
		goto cb
	}
	eE = eD
cc:
	b7 = base.I32_div_s(X-eE, int32(24))
	if base.B2i32(14 < uint32(b7))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(b7)%32))&1 == 0) != 0 {
		goto cd
	}
	jn = *(*int32)(unsafe.Add(a, uint32(b7<<2)+uint32(_consts[10])))
	eF = jn
ce:
	jo = base.I32_div_u_s(jj-jk, eF)
	t = jo
	goto aP
b6:
	eA = 1
	goto b7
cd:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
b8:
	eF = 1
	goto ce
b9:
	eD = 25494080
	goto ca
cb:
	eE = 25493792
	goto cc
b3:
	u = t - aG
	jr = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if uint32(jr-aG) < uint32(u) {
		goto cf
	}
	eS = aG
cg:
	jz = *(*int32)(unsafe.Add(a, uint32(b)+332))
	eT = 3
	eU = jz + eS<<(uint(eT)%32)
	cf = eU
ch:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(cf))) = -523986010112
	eV = cf + 8
	if uint32(eV) < uint32(eU+u<<(uint(eT)%32)) {
		cf = eV
		goto ch
	}
	jA = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = jA + u
	goto b4
cf:
	eI = b + 352
	if u == 1 {
		goto ci
	}
cj:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	eJ = 1
	if u == eJ {
		goto ck
	}
	b9 = u + aH
	if base.B2i32(uint32(b9) < uint32(u))|base.B2i32(134217727 < uint32(b9)) != 0 {
		ca = 0
		goto N
	}
	eM = 1
	eN = 3
	ca = int32(uint32(eM<<(uint(0-base.I32_clz(b9<<(uint(eN)%32)-eM))%32)) >> (uint(eN) % 32))
N:
	L = ca
O:
	if L == 0 {
		goto cl
	}
	ju = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ju != eI {
		goto cm
	}
	cc = L
cn:
	m.StepsLeft = c - 1
	aI = Fn163(m, d, cc)
	a = m.M
	c = m.StepsLeft
	if aI != 0 {
		goto co
	}
cp:
	ce = base.B2i32(aI != 0)
P:
	if ce == 0 {
		goto c
	}
	jy = *(*int32)(unsafe.Add(a, uint32(b)+336))
	eS = jy
	goto cg
cm:
	m.StepsLeft = c - 1
	aK = Fn163(m, d, L)
	a = m.M
	c = m.StepsLeft
	if aK != 0 {
		goto cq
	}
cr:
	ce = base.B2i32(aK != 0)
	goto P
ci:
	js = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if js == eI {
		cc = 16
		goto cn
	}
	goto cj
ck:
	if aH == 0 {
		ca = eJ
		goto N
	}
	if 134217727 < uint32(aH) {
		L = 0
		goto O
	}
	b8 = 1
	eK = aH << (uint(b8) % 32)
	eL = eK << 3
	L = base.B2i32(7 < uint32(b8<<(uint(0-base.I32_clz(eL-b8))%32)-eL)) | eK
	goto O
cl:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if cb&1 != 0 {
		goto cs
	}
	jt = 1
	*(*uint8)(unsafe.Add(a, uint32(cb)+74)) = uint8(jt)
ct:
	ce = 0
	goto P
cs:
	m.StepsLeft = c - 1
	Fn6732(m, cb&-2)
	a = m.M
	c = m.StepsLeft
	goto ct
co:
	eO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = 0
cu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eP = aJ + eO
	if !(uint32(eP) < uint32(eO+jv<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = cc
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aI
		goto cp
	}
	lO = *(*int64)(unsafe.Add(a, uint32(eP)))
	*(*int64)(unsafe.Add(a, uint32(aJ+aI))) = lO
	aJ = aJ + 8
	goto cu
cq:
	eQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = 0
	cd = eQ
cv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eR = aL + eQ
	jw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(eR) < uint32(cd+jw<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, cd)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = L
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aK
		goto cr
	}
	lP = *(*int64)(unsafe.Add(a, uint32(eR)))
	*(*int64)(unsafe.Add(a, uint32(aL+aK))) = lP
	jx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = aL + 8
	cd = jx
	goto cv
bU:
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	if jF&16 == 0 {
		goto cw
	}
	cj = 0
	ck = ci
cx:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(ck)+40))
	if e0 != 0 {
		goto cy
	}
	e1 = 8
	e2 = cj + e1
	e3 = *(*int32)(unsafe.Add(a, uint32(ck)+36))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if jH&16 != 0 {
		cj = e2
		ck = e3
		goto cx
	}
	cl = e2
	cm = e1
Q:
	N = cl + cm
	goto bV
cw:
	cl = 0
	cm = 8
	goto Q
cy:
	jG = *(*int32)(unsafe.Add(a, uint32(e0)+28))
	cl = cj
	cm = jG
	goto Q
bW:
	e4 = b + 352
	if N == 1 {
		goto cz
	}
cA:
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e5 = 1
	if N == e5 {
		goto cB
	}
	co = N + aM
	if base.B2i32(uint32(co) < uint32(N))|base.B2i32(134217727 < uint32(co)) != 0 {
		cp = 0
		goto R
	}
	e8 = 1
	e9 = 3
	cp = int32(uint32(e8<<(uint(0-base.I32_clz(co<<(uint(e9)%32)-e8))%32)) >> (uint(e9) % 32))
R:
	O = cp
S:
	if O == 0 {
		goto cC
	}
	jL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if jL != e4 {
		goto cD
	}
	cr = O
cE:
	m.StepsLeft = c - 1
	aN = Fn163(m, d, cr)
	a = m.M
	c = m.StepsLeft
	if aN != 0 {
		goto cF
	}
cG:
	ct = base.B2i32(aN != 0)
T:
	if ct == 0 {
		goto c
	}
	fe = *(*int32)(unsafe.Add(a, uint32(b)+108))
	jP = *(*int32)(unsafe.Add(a, uint32(fe)))
	v = jP
	ff = fe
	goto bX
cD:
	m.StepsLeft = c - 1
	aP = Fn163(m, d, O)
	a = m.M
	c = m.StepsLeft
	if aP != 0 {
		goto cH
	}
cI:
	ct = base.B2i32(aP != 0)
	goto T
cz:
	jJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if jJ == e4 {
		cr = 16
		goto cE
	}
	goto cA
cB:
	if aM == 0 {
		cp = e5
		goto R
	}
	if 134217727 < uint32(aM) {
		O = 0
		goto S
	}
	cn = 1
	e6 = aM << (uint(cn) % 32)
	e7 = e6 << 3
	O = base.B2i32(7 < uint32(cn<<(uint(0-base.I32_clz(e7-cn))%32)-e7)) | e6
	goto S
cC:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	if cq&1 != 0 {
		goto cJ
	}
	jK = 1
	*(*uint8)(unsafe.Add(a, uint32(cq)+74)) = uint8(jK)
cK:
	ct = 0
	goto T
cJ:
	m.StepsLeft = c - 1
	Fn6732(m, cq&-2)
	a = m.M
	c = m.StepsLeft
	goto cK
cF:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aO = 0
cL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fb = aO + fa
	if !(uint32(fb) < uint32(fa+jM<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = cr
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
		goto cG
	}
	lR = *(*int64)(unsafe.Add(a, uint32(fb)))
	*(*int64)(unsafe.Add(a, uint32(aO+aN))) = lR
	aO = aO + 8
	goto cL
cH:
	fc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = 0
	cs = fc
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fd = aQ + fc
	jN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(fd) < uint32(cs+jN<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, cs)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP
		goto cI
	}
	lS = *(*int64)(unsafe.Add(a, uint32(fd)))
	*(*int64)(unsafe.Add(a, uint32(aQ+aP))) = lS
	jO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aQ = aQ + 8
	cs = jO
	goto cM
cN:
	if ab == 0 {
		goto cO
	}
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 140
	*(*int64)(unsafe.Add(a, uint32(b)+156)) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = d5
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25377500
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d7
	fU = b + 164
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fU
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ko
	cH = *(*int32)(unsafe.Add(a, uint32(ff)))
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cH
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 124
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = kp
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = l0 + 20
	fV = *(*int32)(unsafe.Add(a, uint32(cH)+4))
	fW = fV & 15
	if fW == 0 {
		goto cP
	}
	g = b + 148
	kr = *(*int32)(unsafe.Add(a, uint32(cH)+16))
	fX = 48
	n = kr
	z = fW
	R = 0
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cI = z - 1
	fY = *(*int32)(unsafe.Add(a, uint32(n+z<<2)))
	if fY&7 != 4 {
		goto cQ
	}
	A = R
cR:
	if base.B2i32(fV&fX != fX) == 0 {
		goto cS
	}
	if z != 1 {
		z = cI
		R = A
		goto r
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if kL&16 == 0 {
		goto U
	}
	kM = *(*int32)(unsafe.Add(a, uint32(n)+36))
	n = kM
	z = 8
	R = A
	goto r
i:
	goto cN
M:
	ab = 1
	goto i
bY:
	P = fh
	aR = cu
cT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fj = aR - 1
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if jR&8 != 0 {
		goto cU
	}
	fl = 2
	fm = *(*int32)(unsafe.Add(a, uint32(P+fj<<(uint(fl)%32))+44))
	fn = 0
	if base.B2i32(fm&24 == fn)|base.B2i32(fm&fl == fn) != 0 {
		goto s
	}
cV:
	jS = *(*int32)(unsafe.Add(a, uint32(P+aR<<2)))
	if jS&7 != 4 {
		goto M
	}
s:
	aS = P
	cv = aR
cW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(cv) <= 1 {
		goto cX
	}
	aT = aS
	aU = cv - 1
cY:
	fo = 2
	jV = *(*int32)(unsafe.Add(a, uint32(aU<<(uint(fo)%32)+aT)))
	if jV == fo {
		aS = aT
		cv = aU
		goto cW
	}
	P = aT
	aR = aU
	goto cT
cU:
	fk = int32(*(*uint16)(unsafe.Add(a, uint32(P+fj<<1)+36)))
	if fk&24 == 0 {
		goto s
	}
	if fk&2 != 0 {
		goto cV
	}
	goto s
cX:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	if jT&16 == 0 {
		ab = Z
		goto i
	}
	jU = *(*int32)(unsafe.Add(a, uint32(aS)+36))
	aT = jU
	aU = 8
	goto cY
b1:
	fr = *(*int32)(unsafe.Add(a, uint32(aW+40)))
	if fr&24 == 0 {
		goto q
	}
	if fr&2 != 0 {
		goto b2
	}
	goto q
cO:
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if jY&16 == 0 {
		goto e
	}
	fv = *(*int32)(unsafe.Add(a, uint32(v)+4))
	fw = fv & 15
	if fw == 0 {
		goto e
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(v)+16))
	fx = 48
	cx = *(*int32)(unsafe.Add(a, uint32(b)+336))
	w = fw
	h = jZ
	x = cx
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = w - 1
	j0 = *(*int32)(unsafe.Add(a, uint32(h)))
	fy = j0 & 8
	if fy != 0 {
		goto cZ
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(h+ac<<2)+44))
	fz = j2
c0:
	if fz&2 == 0 {
		y = x
		goto V
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(h+w<<2)))
	if j3&7 == 4 {
		y = x
		goto V
	}
	if fy != 0 {
		goto c1
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(h+ac<<2)+44))
	fA = j5
c2:
	cy = int32(uint32(fA) >> 8)
	cz = *(*int32)(unsafe.Add(a, uint32(b)+108))
	j6 = *(*int32)(unsafe.Add(a, uint32(cz)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+4))
	fB = int32(uint32(j7)>>6) & 31
	if uint32(cy) < uint32(fB) {
		goto c3
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	fC = j8 + (cy-fB)<<3
c4:
	gW = *(*int64)(unsafe.Add(a, uint32(fC)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = gW
	j9 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if j9 == x {
		goto c5
	}
	fK = x
	gX = gW
c6:
	kh = *(*int32)(unsafe.Add(a, uint32(b)+332))
	*(*int64)(unsafe.Add(a, uint32(kh+fK<<3))) = gX
	ki = *(*int32)(unsafe.Add(a, uint32(b)+336))
	fL = ki + 1
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = fL
	y = fL
V:
	if base.B2i32(fv&fx != fx) == 0 {
		goto c7
	}
	if 1 < uint32(w) {
		w = ac
		x = y
		goto t
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if km&16 == 0 {
		goto W
	}
	kn = *(*int32)(unsafe.Add(a, uint32(h)+36))
	w = 8
	h = kn
	x = y
	goto t
c8:
	if cx == y {
		goto e
	}
	fN = 3
	fO = cx << (uint(fN) % 32)
	fP = y<<(uint(fN)%32) - 8
	if fP <= fO {
		goto e
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+332))
	a4 = fP + fQ
	a5 = fO + fQ
c9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lW = *(*int64)(unsafe.Add(a, uint32(a5)))
	lX = *(*int64)(unsafe.Add(a, uint32(a4)))
	*(*int64)(unsafe.Add(a, uint32(a5))) = lX
	*(*int64)(unsafe.Add(a, uint32(a4))) = lW
	fR = 8
	fS = a5 + fR
	fT = a4 - fR
	if uint32(fS) < uint32(fT) {
		a4 = fT
		a5 = fS
		goto c9
	}
	goto e
cZ:
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(h+ac<<1)+36)))
	fz = j1
	goto c0
c1:
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(h+ac<<1)+36)))
	fA = j4
	goto c2
c3:
	fC = cz + cy<<3 + 16
	goto c4
c5:
	fD = b + 352
	ka = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ka == fD {
		cD = 16
		goto da
	}
	cA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cA == 0 {
		goto db
	}
	if 134217727 < uint32(cA) {
		Q = 0
		goto X
	}
	cB = 1
	fE = cA << (uint(cB) % 32)
	fF = fE << 3
	Q = base.B2i32(7 < uint32(cB<<(uint(0-base.I32_clz(fF-cB))%32)-fF)) | fE
X:
	if Q == 0 {
		goto dc
	}
	kc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if kc != fD {
		goto dd
	}
	cD = Q
da:
	m.StepsLeft = c - 1
	aX = Fn163(m, d, cD)
	a = m.M
	c = m.StepsLeft
	if aX != 0 {
		goto de
	}
df:
	cF = base.B2i32(aX != 0)
Y:
	if cF == 0 {
		goto c
	}
	lV = *(*int64)(unsafe.Add(a, uint32(b)+304))
	kg = *(*int32)(unsafe.Add(a, uint32(b)+336))
	fK = kg
	gX = lV
	goto c6
dd:
	m.StepsLeft = c - 1
	aZ = Fn163(m, d, Q)
	a = m.M
	c = m.StepsLeft
	if aZ != 0 {
		goto dg
	}
dh:
	cF = base.B2i32(aZ != 0)
	goto Y
db:
	Q = 1
	goto X
dc:
	cC = *(*int32)(unsafe.Add(a, uint32(d)))
	if cC&1 != 0 {
		goto di
	}
	kb = 1
	*(*uint8)(unsafe.Add(a, uint32(cC)+74)) = uint8(kb)
dj:
	cF = 0
	goto Y
di:
	m.StepsLeft = c - 1
	Fn6732(m, cC&-2)
	a = m.M
	c = m.StepsLeft
	goto dj
de:
	fG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kd = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = 0
dk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fH = aY + fG
	if !(uint32(fH) < uint32(fG+kd<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = cD
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aX
		goto df
	}
	lT = *(*int64)(unsafe.Add(a, uint32(fH)))
	*(*int64)(unsafe.Add(a, uint32(aY+aX))) = lT
	aY = aY + 8
	goto dk
dg:
	fI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = 0
	cE = fI
dl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fJ = a0 + fI
	ke = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(fJ) < uint32(cE+ke<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, cE)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = Q
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aZ
		goto dh
	}
	lU = *(*int64)(unsafe.Add(a, uint32(fJ)))
	*(*int64)(unsafe.Add(a, uint32(a0+aZ))) = lU
	kf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = a0 + 8
	cE = kf
	goto dl
W:
	goto c8
c7:
	cG = w
	a1 = h
dm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(cG) <= 1 {
		goto dn
	}
	a2 = a1
	a3 = cG - 1
do:
	fM = 2
	kl = *(*int32)(unsafe.Add(a, uint32(a3<<(uint(fM)%32)+a2)))
	if kl == fM {
		cG = a3
		a1 = a2
		goto dm
	}
	w = a3
	h = a2
	x = y
	goto t
dn:
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if kj&16 == 0 {
		goto W
	}
	kk = *(*int32)(unsafe.Add(a, uint32(a1)+36))
	a2 = kk
	a3 = 8
	goto do
Z:
	lh = *(*int32)(unsafe.Add(a, uint32(b)+124))
	li = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(lh))) = li
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25377500
	lj = *(*int32)(unsafe.Add(a, uint32(b)+140))
	lk = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(lj))) = lk
	gB = *(*int32)(unsafe.Add(a, uint32(b)+152))
	if fU != gB {
		goto dp
	}
dq:
	if gA != 0 {
		goto e
	}
	goto c
u:
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	gA = db
	goto Z
cP:
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 112
	c9 = l0 + 48
	da = kq
	db = 1
	goto u
dr:
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 2
	gf = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = gf
	gg = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = gg
	if A == 0 {
		goto ds
	}
	cY = b + 120
	gh = b + 40
	cZ = A<<3 - 8
	bg = A - 1
dt:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gi = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if uint32(bg) < uint32(gi) {
		goto du
	}
	k3 = m.G0
	bh = k3 - 16
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(bh))) = bg
	m.StepsLeft = c - 1
	k4 = Fn10873(m, 8584077, bh)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = k4
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if ks&8 != 0 {
		goto dv
	}
	ku = *(*int32)(unsafe.Add(a, uint32(n+cI<<2)+44))
	fZ = ku
dw:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if kv == R {
		goto dx
	}
	gc = R
dy:
	kG = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int64)(unsafe.Add(a, uint32(kG+gc<<3))) = base.I64_extend_i32_u(fZ) | base.I64_extend_i32_u(fY)<<32
	kH = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gd = kH + 1
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = gd
	A = gd
	goto cR
dv:
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(n+cI<<1)+36)))
	fZ = kt
	goto dw
dx:
	a6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a6 == b+164 {
		goto dz
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if a7 == 0 {
		goto dA
	}
	if uint32(a7) <= 134217727 {
		goto dB
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)))
	if cK&1 != 0 {
		goto dC
	}
	kw = 1
	*(*uint8)(unsafe.Add(a, uint32(cK)+74)) = uint8(kw)
	ad = 0
n:
	if ad == 0 {
		goto dD
	}
	kF = *(*int32)(unsafe.Add(a, uint32(b)+156))
	gc = kF
	goto dy
v:
	cL = a8 << 3
	m.StepsLeft = c - 1
	a9 = Fn1061(m, cL)
	a = m.M
	c = m.StepsLeft
	if b+164 == a6 {
		goto dE
	}
	if a9 == 0 {
		goto dF
	}
	cR = a9
	cS = a6
dG:
	kD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if kD == 0 {
		goto dH
	}
	cT = cS
	cU = cR
dI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lZ = *(*int64)(unsafe.Add(a, uint32(cT)))
	*(*int64)(unsafe.Add(a, uint32(cU))) = lZ
	f8 = 8
	f9 = cT + f8
	ga = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(f9) < uint32(ga+kE<<3) {
		cT = f9
		cU = cU + f8
		goto dI
	}
	gb = ga
dJ:
	m.StepsLeft = c - 1
	Fn1062(m, gb)
	a = m.M
	c = m.StepsLeft
	cV = cR
aa:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cV
	cW = 1
ab:
	ad = cW
	goto n
dz:
	a8 = 32
	goto v
dA:
	a8 = 1
	goto v
dB:
	cJ = 1
	f0 = a7 << 4
	a8 = a7<<(uint(cJ)%32) | base.B2i32(7 < uint32(cJ<<(uint(0-base.I32_clz(f0-cJ))%32)-f0))
	goto v
dC:
	m.StepsLeft = c - 1
	Fn6732(m, cK&-2)
	a = m.M
	c = m.StepsLeft
	ad = 0
	goto n
dE:
	if a9 == 0 {
		goto dK
	}
	bb = a9
	cN = a6
dL:
	f3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if f3 == 0 {
		cV = bb
		goto aa
	}
	cO = cN
	cP = bb
dM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lY = *(*int64)(unsafe.Add(a, uint32(cO)))
	*(*int64)(unsafe.Add(a, uint32(cP))) = lY
	f4 = 8
	f5 = cO + f4
	if uint32(f5) < uint32(cN+f3<<3) {
		cO = f5
		cP = cP + f4
		goto dM
	}
	cV = bb
	goto aa
dK:
	cM = *(*int32)(unsafe.Add(a, uint32(g)))
	if cM&1 == 0 {
		goto dN
	}
	ba = 0
	f1 = cM & -2
	ky = *(*int32)(unsafe.Add(a, uint32(f1)+112))
	m.StepsLeft = c - 1
	f2 = Fn5610(m, ky, ba, cL, ba, f1)
	a = m.M
	c = m.StepsLeft
	if f2 == ba {
		cW = ba
		goto ab
	}
	kz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bb = f2
	cN = kz
	goto dL
dN:
	kx = 1
	*(*uint8)(unsafe.Add(a, uint32(cM)+73)) = uint8(kx)
	ad = 0
	goto n
dF:
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	if cQ&1 == 0 {
		goto dO
	}
	bc = 0
	f6 = cQ & -2
	kB = *(*int32)(unsafe.Add(a, uint32(f6)+112))
	m.StepsLeft = c - 1
	f7 = Fn5610(m, kB, bc, cL, bc, f6)
	a = m.M
	c = m.StepsLeft
	if f7 == bc {
		cW = bc
		goto ab
	}
	kC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cR = f7
	cS = kC
	goto dG
dO:
	kA = 1
	*(*uint8)(unsafe.Add(a, uint32(cQ)+73)) = uint8(kA)
	ad = 0
	goto n
dH:
	gb = cS
	goto dJ
dD:
	gA = 0
	goto Z
U:
	goto dr
cS:
	bd = n
	cX = z
dP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(cX) <= 1 {
		goto dQ
	}
	be = bd
	bf = cX - 1
dR:
	ge = 2
	kK = *(*int32)(unsafe.Add(a, uint32(bf<<(uint(ge)%32)+be)))
	if kK == ge {
		bd = be
		cX = bf
		goto dP
	}
	n = be
	z = bf
	R = A
	goto r
dQ:
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if kI&16 == 0 {
		goto U
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(bd)+36))
	be = kJ
	bf = 8
	goto dR
ds:
	c9 = gf
	da = gg
	db = 1
	goto u
j:
	lf = *(*int32)(unsafe.Add(a, uint32(b)+112))
	lg = *(*int32)(unsafe.Add(a, uint32(b)+116))
	c9 = lf
	da = lg
	db = ae
	goto u
dS:
	ae = 1
	goto j
w:
	gz = bg - 1
	if gz != -1 {
		cZ = cZ - 8
		bg = gz
		goto dt
	}
	goto dS
x:
	gq = *(*int32)(unsafe.Add(a, uint32(b)+336))
	k5 = *(*int32)(unsafe.Add(a, uint32(b)+344))
	if gq == k5 {
		goto dT
	}
	gy = gq
dU:
	ld = *(*int32)(unsafe.Add(a, uint32(b)+332))
	l7 = *(*int64)(unsafe.Add(a, uint32(b)+304))
	*(*int64)(unsafe.Add(a, uint32(ld+gy<<3))) = l7
	le = *(*int32)(unsafe.Add(a, uint32(b)+336))
	*(*int32)(unsafe.Add(a, uint32(b)+336)) = le + 1
	goto w
dV:
	ae = 0
	goto j
du:
	kN = *(*int32)(unsafe.Add(a, uint32(b)+152))
	gY = *(*int64)(unsafe.Add(a, uint32(kN+cZ)))
	l3 = int64(uint64(gY) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(b)+120)) = uint32(l3)
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+108))
	gj = *(*int32)(unsafe.Add(a, uint32(c0)))
	kO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	if gj != kO {
		goto ac
	}
	c1 = base.I32_wrap_i64(gY)
	if c1&24 != 0 {
		goto ac
	}
	if c1&2 == 0 {
		goto w
	}
	c2 = int32(uint32(c1) >> 8)
	kP = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	gk = int32(uint32(kP)>>6) & 31
	if uint32(c2) < uint32(gk) {
		goto dW
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	gl = kQ + (c2-gk)<<3
dX:
	l4 = *(*int64)(unsafe.Add(a, uint32(gl)))
	*(*int64)(unsafe.Add(a, uint32(b)+304)) = l4
	goto x
ac:
	m.StepsLeft = c - 1
	kR = Fn1824(m, l0, i, cY, b+24)
	a = m.M
	c = m.StepsLeft
	if kR == 0 {
		goto dV
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+24)))
	if kS == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = V
	kT = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = b + 32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = kT
	gm = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(gm) | -498216206336
	kU = *(*int32)(unsafe.Add(a, uint32(gm)))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)))
	kW = *(*int32)(unsafe.Add(a, uint32(kV)))
	gn = *(*int32)(unsafe.Add(a, uint32(kW)+20))
	if gn != 0 {
		goto dY
	}
dZ:
	m.StepsLeft = c - 1
	kX = Fn6978(m, l0, i, gh, cY, b6)
	a = m.M
	c = m.StepsLeft
	kY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(kY))) = kZ
	if kX != 0 {
		goto x
	}
	ae = 0
	goto j
dW:
	gl = c0 + c2<<3 + 16
	goto dX
d0:
	m.StepsLeft = c - 1
	k0 = m.T0[gp].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, gh, cY, b6)
	a = m.M
	c = m.StepsLeft
	k1 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	k2 = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k2
	if k0 != 0 {
		goto x
	}
	ae = 0
	goto j
dY:
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+12))
	if gp != 0 {
		goto d0
	}
	goto dZ
dT:
	gr = b + 352
	k6 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k6 == gr {
		c6 = 16
		goto d1
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if c3 == 0 {
		goto d2
	}
	if 134217727 < uint32(c3) {
		S = 0
		goto ad
	}
	c4 = 1
	gs = c3 << (uint(c4) % 32)
	gt = gs << 3
	S = base.B2i32(7 < uint32(c4<<(uint(0-base.I32_clz(gt-c4))%32)-gt)) | gs
ad:
	if S == 0 {
		goto d3
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if k8 != gr {
		goto d4
	}
	c6 = S
d1:
	m.StepsLeft = c - 1
	bi = Fn163(m, d, c6)
	a = m.M
	c = m.StepsLeft
	if bi != 0 {
		goto d5
	}
d6:
	c8 = base.B2i32(bi != 0)
ae:
	if c8 == 0 {
		ae = 0
		goto j
	}
	lc = *(*int32)(unsafe.Add(a, uint32(b)+336))
	gy = lc
	goto dU
d4:
	m.StepsLeft = c - 1
	bk = Fn163(m, d, S)
	a = m.M
	c = m.StepsLeft
	if bk != 0 {
		goto d7
	}
d8:
	c8 = base.B2i32(bk != 0)
	goto ae
d2:
	S = 1
	goto ad
d3:
	c5 = *(*int32)(unsafe.Add(a, uint32(d)))
	if c5&1 != 0 {
		goto d9
	}
	k7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c5)+74)) = uint8(k7)
ea:
	c8 = 0
	goto ae
d9:
	m.StepsLeft = c - 1
	Fn6732(m, c5&-2)
	a = m.M
	c = m.StepsLeft
	goto ea
d5:
	gu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	k9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bj = 0
eb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gv = bj + gu
	if !(uint32(gv) < uint32(gu+k9<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = c6
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = bi
		goto d6
	}
	l5 = *(*int64)(unsafe.Add(a, uint32(gv)))
	*(*int64)(unsafe.Add(a, uint32(bj+bi))) = l5
	bj = bj + 8
	goto eb
d7:
	gw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = 0
	c7 = gw
ec:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gx = bl + gw
	la = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(gx) < uint32(c7+la<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, c7)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = S
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = bk
		goto d8
	}
	l6 = *(*int64)(unsafe.Add(a, uint32(gx)))
	*(*int64)(unsafe.Add(a, uint32(bl+bk))) = l6
	lb = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bl = bl + 8
	c7 = lb
	goto ec
dp:
	m.StepsLeft = c - 1
	Fn1062(m, gB)
	a = m.M
	c = m.StepsLeft
	goto dq
E:
	gL = 8
	gM = gG - gL
	if gM != 0 {
		ag = ag + gL
		gG = gM
		goto aR
	}
	goto p
aS:
	bn = gH
ed:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gI = 8
	l8 = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(bn-gI))) = l8
	gJ = bn + gI
	lr = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[9])))
	gK = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[7])))
	if uint32(gJ) < uint32(lr+gK<<3) {
		bn = gJ
		goto ed
	}
	de = gK
	goto aT
au:
	lA = 8
	lB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(df)+8))))
	lC = lB - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(df)+8)), uint32(lC))
	goto av
}
func Fn2664(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, g5, c, bF, g6, bG, g7, g8, g9, ha, bH, c8, c9, hb, da, bI int32
	var db, hc, dc, hd, dd, de, he, hf, hg, hh, hi, hj, hk, df, hl, dg int32
	var hm, bJ, hn, ho, aA, aB, aC, d, dh, di, hp, dj, dk, hq, hr, dl int32
	var dm, hs, ht, dn, do, dp, dq, dr, ds, dt, du, hu, hv, dv, dw, hw int32
	var dx, hx, k, dy, V, bK, hy, dz, dA, dB, hz, dC, hA, hB, dD, hC int32
	var dE, dF, dG, dH, hD, dI, hE, hF, dJ, hG, hH, hI, dK, hJ, hK, hL int32
	var hM, hN, dL, hO, hP, hQ, hR, bL, Y, hS, dM, dN, dO, hT, dP, dQ int32
	var hU, dR, bM, dS, hV, dT, dU, hW, aD, C, bN, dV, hX, hY, aE, dW int32
	var bO, bP, dX, hZ, h0, h1, dY, h2, h3, h4, h5, h6, dZ, bQ, y, h int32
	var D, l, Z, h7, aa, h8, ab, h9, aF, ia, aG, d0, aH, bR, d1, d2 int32
	var aI, bS, ib, bT, aJ, bU, bV, d3, d4, E, F, n, ac, ic, ad, id int32
	var ae, ie, aK, ig, aL, d5, aM, bW, d6, d7, aN, bX, ih, bY, aO, bZ int32
	var b0, d8, ii, d9, ij, b1, v, ea, eb, ik, ec, ed, il, ee, im, in int32
	var ef, io, ip, eg, iq, eh, b2, ei, ir, ej, is, aP, ek, b3, el, it int32
	var iu, em, en, eo, iv, iw, ix, iy, ep, af, eq, b4, iz, er, iA, iB int32
	var es, iC, et, eu, i, G, H, o, ag, iD, ah, iE, ai, iF, aQ, iG int32
	var aR, ev, aS, b5, ew, ex, aT, b6, iH, b7, aU, b8, b9, ey, ez, I int32
	var J, p, aj, iI, ak, iJ, al, iK, aV, iL, aW, eA, aX, ca, eB, eC int32
	var aY, cb, iM, cc, aZ, cd, ce, eD, iN, eE, cf, eF, iO, eG, iP, eH int32
	var eI, eJ, eK, iQ, eL, cg, eM, iR, eN, eO, iS, a0, a1, ch, eP, iT int32
	var iU, a2, eQ, ci, cj, eR, iV, iW, iX, eS, iY, eT, iZ, i0, i1, i2 int32
	var eU, ck, z, j, K, q, am, i3, an, i4, ao, i5, a3, i6, a4, eV int32
	var a5, cl, eW, eX, a6, cm, i7, cn, a7, co, cp, eY, eZ, L, N, r int32
	var ap, i8, aq, i9, ar, ja, a8, jb, a9, e0, ba, cq, e1, e2, bb, cr int32
	var jc, cs, bc, ct, cu, e3, jd, e4, bd, e5, e6, je, e7, jf, jg, cv int32
	var w, e8, e9, jh, fa, fb, ji, fc, jj, jk, fd, jl, fe, O, jm, jn int32
	var ff, jo, jp, jq, cw, jr, fg, fh, fi, js, fj, jt, fk, ju, fl, fm int32
	var fn, fo, jv, fp, cx, fq, jw, fr, fs, jx, cy, jy, ft, fu, jz, jA int32
	var fv, jB, jC, be, P, fw, fx, fy, jD, cz, x, fz, fA, jE, fB, fC int32
	var jF, fD, jG, jH, fE, jI, fF, jJ, fG, fH, fI, fJ, fK, jK, fL, cA int32
	var fM, jL, fN, fO, jM, cB, jN, fP, fQ, jO, jP, fR, jQ, fS, jR, jS int32
	var fT, jT, cC, jU, jV, jW, fU, jX, as, bf, bg, jY, jZ, j0, j1, fV int32
	var j2, fW, fX, at, f, fY, W, fZ, f0, j3, f1, f2, j4, f3, au, f4 int32
	var j5, f5, j6, j7, j8, j9, ka, f6, cD, bh, kb, kc, f7, f8, f9, kd int32
	var ke, A, kf, kg, ga, kh, B, ki, kj, kk, gb, kl, km, kn, ko, gc int32
	var cE, kp, cF, kq, cG, kr, ks, kt, ku, kv, bi, kw, kx, bj, ky, kz int32
	var kA, kB, kC, kD, kE, kF, kG, cH, kH, gd, kI, g, ge, gf, gg, bk int32
	var gh, kJ, kK, kL, cI, kM, cJ, kN, kO, kP, kQ, kR, bl, kS, kT, kU int32
	var kV, kW, bm, kX, gi, bn, kY, cK, kZ, k0, bo, gj, k1, k2, av, gk int32
	var cL, gl, gm, gn, k3, gp, gq, k4, k5, gr, gs, Q, k6, k7, gt, k8 int32
	var k9, la, cM, lb, gu, gv, lc, bp, gw, gx, ld, aw, gy, gz, le, gA int32
	var gB, lf, lg, gC, gD, cN, gE, R, lh, li, gF, lj, lk, ll, cO, lm int32
	var gG, gH, ln, bq, gI, gJ, gK, lo, ax, gL, gM, lp, gN, gO, lq, lr int32
	var gP, gQ, cP, ls, gR, br, bs, lt, lu, bt, cQ, cR, cS, lv, lw, cT int32
	var lx, ly, S, lz, gS, gT, gU, lA, gV, gW, lB, lC, gX, lD, lE, lF int32
	var gY, bu, bv, lG, lH, bw, cU, cV, cW, lI, lJ, cX, lK, lL, T, U int32
	var bx, lM, lN, cY, gZ, by, lO, lP, bz, cZ, c0, c1, lQ, lR, c2, lS int32
	var lT, t, lU, lV, lW, ay, lX, g0, lY, c3, lZ, az, l2, l3, l4, bA int32
	var l5, l6, bB, c4, c5, c6, l7, l8, c7, l9, ma, u, mb, mc, md, bC int32
	var e, me, g1, bD, mf, mg, mh, g2, bE, mi, mj, mk, ml, mm, X, mn int32
	var mo int32
	var g3, mp, mq, g4, mr, ms int64
	_, _, _, _, _, _ = ib, ih, iH, iM, i7, jc
	s = 0
	g5 = m.G0
	c = g5 - 160
	m.G0 = c
	bF = l0 + 628
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	g3 = *(*int64)(unsafe.Add(a, uint32(bF+g6<<5)))
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g7 = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	*(*int32)(unsafe.Add(a, uint32(bG)+16)) = c + 116
	g8 = 9
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(g8)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = g7
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bG + 16
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)+8))
	bH = *(*int32)(unsafe.Add(a, uint32(ha)+4))
	if bH&2|int32(uint32(bH&16384)>>14)&base.B2i32(bH&6 != s) == s {
		goto ad
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if c8 != 0 {
		goto ae
	}
	bI = 0
	db = c + 76
	m.StepsLeft = b - 1
	hc = Fn3324(m, l0+948, db, bI)
	a = m.M
	b = m.StepsLeft
	if hc == bI {
		X = bI
		goto e
	}
	dc = db
af:
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if hd == 58 {
		goto ag
	}
	bJ = 1
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hn + bJ
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ho - bJ) & 3
	aA = bJ
	aB = s
	aC = s
k:
	d = l0 + 948
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dh != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	hq = Fn3324(m, d, c+76, 2)
	a = m.M
	b = m.StepsLeft
	if hq == 0 {
		goto ai
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	dl = hr
aj:
	dm = dl & 255
	if dm == 15 {
		goto ak
	}
	if dm == 58 {
		goto al
	}
	dq = 262
am:
	m.StepsLeft = b - 1
	Fn11114(m, l0, dq, 0, 1)
	a = m.M
	b = m.StepsLeft
ai:
	X = 0
e:
	mn = *(*int32)(unsafe.Add(a, uint32(c)+116))
	mo = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mo
	m.G0 = c + 160
	m.StepsLeft = b
	return X
an:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	aA = 1
	aB = s
	aC = s
	goto k
ae:
	c9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c8 - c9
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	da = (hb + c9) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = da
	dc = l0 + da<<5 + 624
	goto af
ag:
	dd = 1
	de = 128
	he = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hf = *(*int32)(unsafe.Add(a, uint32(he)+8))
	hg = *(*int32)(unsafe.Add(a, uint32(hf)+4))
	if hg&16386 != 2 {
		aA = s
		aB = dd
		aC = de
		goto k
	}
	hh = *(*int32)(unsafe.Add(a, uint32(l0)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)+4))
	m.StepsLeft = b - 1
	hj = m.T0[hi].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(hj)+26)))
	if hk != 0 {
		hl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		dg = *(*int32)(unsafe.Add(a, uint32(hl)+8))
		hm = *(*int32)(unsafe.Add(a, uint32(dg)+4))
		*(*int32)(unsafe.Add(a, uint32(dg)+4)) = hm | 16384
		aA = s
		aB = dd
		aC = de
		goto k
	}
	df = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, df, 1)
	a = m.M
	b = m.StepsLeft
	X = df
	goto e
ak:
	dr = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(dr)
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(dr)
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ds != 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	hu = Fn3324(m, d, c+159, 1)
	a = m.M
	b = m.StepsLeft
	if hu == 0 {
		goto b
	}
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dv = 1
	dw = hv + dv
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dw
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dx = (hw - dv) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dx
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+159)))
	k = dw
	dy = hx
	V = dx
ap:
	bK = dy & 255
	switch bK - 40 {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29:
		goto m
	case 18:
		goto as
	case 23:
		goto at
	case 30:
		goto au
	default:
	}
	if bK != 2 {
		goto m
	}
	hy = 1095
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(hy)
	av = 0
h:
	gk = base.I32_wrap_i64(g3)
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	if base.B2i32(cL != 1094)&aB != 0 {
		goto av
	}
	if cL == 1095 {
		goto aw
	}
	if cL == 1093 {
		goto ax
	}
	gS = 11
ay:
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(gS)
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gT != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	lB = Fn3324(m, d, c+128, 2)
	a = m.M
	b = m.StepsLeft
	if lB == 0 {
		goto aA
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	gX = lC
aB:
	if gX&255 == 16 {
		goto aC
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 264, 0, 1)
	a = m.M
	b = m.StepsLeft
aA:
	e = 0
a:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if me == 0 {
		X = e
		goto e
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if g1 != 0 {
		goto aD
	}
aE:
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if g2 != 0 {
		goto aF
	}
aG:
	ml = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mm = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mm
	X = e
	goto e
ah:
	di = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dh - di
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dj = (hp + di) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dj
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dj<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(dk)
	dl = dk
	goto aj
al:
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ht = *(*int32)(unsafe.Add(a, uint32(hs)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(ht)+4))
	if int32(uint32(dn&16384)>>14) != 0 {
		goto aH
	}
	do = 221
aI:
	if dn&6 != 0 {
		goto aJ
	}
	dp = 221
aK:
	dq = dp
	goto am
aH:
	do = 262
	goto aI
aJ:
	dp = do
	goto aK
b:
	e = 0
	goto a
ao:
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(dt+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(du)
	k = ds
	dy = du
	V = dt
	goto ap
c:
	kC = *(*int32)(unsafe.Add(a, uint32(l0)))
	kD = *(*int32)(unsafe.Add(a, uint32(kC)+4))
	m.StepsLeft = b - 1
	kE = m.T0[kD].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(kE)+20)))
	if kF == 1 {
		goto aL
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if kG != 0 {
		goto an
	}
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kH = *(*int32)(unsafe.Add(a, uint32(cH)+20))
	*(*int32)(unsafe.Add(a, uint32(cH)+20)) = c + 76
	gd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(gd)
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(kI)+80))
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+36))
	gg = gf + gd
	*(*int32)(unsafe.Add(a, uint32(ge)+36)) = gg
	bk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cH + 20
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kH
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gf
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = g
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if gg == bk {
		goto aM
	}
	kK = *(*int32)(unsafe.Add(a, uint32(gh)+8))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	cI = *(*int32)(unsafe.Add(a, uint32(g)+144))
	if cI == 0 {
		goto aN
	}
	kW = *(*int32)(unsafe.Add(a, uint32(g)+140))
	bm = *(*int32)(unsafe.Add(a, uint32(kW+cI<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(g)+144)) = cI - 1
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+392)))
	if kX == 0 {
		goto n
	}
	gi = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if gi == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, gi)
	a = m.M
	b = m.StepsLeft
n:
	base.MemoryFill(m, bm, int32(0), int32(393))
	bn = bm
o:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bn
	if bn == 0 {
		goto b
	}
	kY = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(kY)
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cK + 16
	kZ = *(*int32)(unsafe.Add(a, uint32(cK)+16))
	*(*int32)(unsafe.Add(a, uint32(cK)+16)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = kZ
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+159)))
	switch k0 - 41 {
	case 0:
		bo = 1058
		goto i
	default:
	case 17:
		goto aO
	case 22:
		goto aP
	case 29:
		goto aQ
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8604647
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	kz = *(*int32)(unsafe.Add(a, uint32(c)+128))
	kA = *(*int32)(unsafe.Add(a, uint32(c)+136))
	kB = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn2623(m, kz, kA, kB, 0)
	a = m.M
	b = m.StepsLeft
	e = f
	goto a
aS:
	m.StepsLeft = b - 1
	Fn11114(m, d, 134, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
aT:
	kx = m.G0
	bj = kx - 16
	m.G0 = bj
	*(*int32)(unsafe.Add(a, uint32(bj)+4)) = ci
	*(*int32)(unsafe.Add(a, uint32(bj))) = a2
	m.StepsLeft = b - 1
	ky = Fn10873(m, 8584077, bj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ky
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	kv = m.G0
	bi = kv - 16
	m.G0 = bi
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(bi))) = aE
	m.StepsLeft = b - 1
	kw = Fn10873(m, 8584077, bi)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = kw
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	ku = 1095
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(ku)
	av = W
	goto h
aW:
	kr = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ks = *(*int32)(unsafe.Add(a, uint32(c)+148))
	kt = *(*int32)(unsafe.Add(a, uint32(c)+152))
	m.StepsLeft = b - 1
	Fn2623(m, kr, ks, kt, 0)
	a = m.M
	b = m.StepsLeft
	e = f
	goto a
aX:
	m.StepsLeft = b - 1
	Fn11114(m, d, 134, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
j:
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if jY != 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	j0 = Fn3324(m, d, c+128, 1)
	a = m.M
	b = m.StepsLeft
	if j0 == 0 {
		goto b
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = j1 + fV
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fW = (j2 - fV) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fW
	fX = fW
aZ:
	at = *(*int32)(unsafe.Add(a, uint32(l0+(fX<<5+32)&96+628)))
	f = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l0
	fY = 1
	m.StepsLeft = b - 1
	W = Fn2649(m, l0, fY, l1, fY, c+128, f)
	a = m.M
	b = m.StepsLeft
	if W == f {
		e = f
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fZ != 0 {
		goto a0
	}
	f2 = c + 114
	m.StepsLeft = b - 1
	j4 = Fn3324(m, d, f2, 1)
	a = m.M
	b = m.StepsLeft
	if j4 == 0 {
		e = f
		goto a
	}
	f3 = f2
a1:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(f3))))
	f4 = base.B2i32(au == 65)
	if f4|base.B2i32(au == 94) == 0 {
		goto a2
	}
a3:
	if f4|base.B2i32(au == 94) == 0 {
		goto a4
	}
	f6 = base.B2i32(au != 65)
	if f6|(bg^1) == 0 {
		goto a5
	}
	if bf^1|f6 == 0 {
		goto a6
	}
	if au == 94 {
		goto a7
	}
	cD = 1094
a8:
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(cD)
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(W)+2)))
	if kb&1 == 0 {
		goto a9
	}
	f7 = bh - 1015
	if f7 == 0 {
		goto p
	}
	if f7 == 15 {
		goto q
	}
ba:
	if uint32((bh-1014)&65535) < 4 {
		goto f
	}
	if bh == 1028 {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn2623(m, l0, at, 162, 0)
	a = m.M
	b = m.StepsLeft
	e = f
	goto a
g:
	bf = as
	bg = 0
	goto j
r:
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jW + fU
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jX - fU) & 3
	as = Y
	goto g
s:
	cC = 1
	jU = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jU + cC
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jV - cC) & 3
	bf = 0
	bg = cC
	goto j
m:
	if aA^1|base.B2i32(bK != 57) != 0 {
		goto bc
	}
	if k != 0 {
		goto bd
	}
	fK = c + 128
	m.StepsLeft = b - 1
	jK = Fn3324(m, d, fK, 1)
	a = m.M
	b = m.StepsLeft
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if jK == 0 {
		cB = fL
		goto t
	}
	cA = fL
	fM = fK
be:
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(fM))))
	if jL == 57 {
		cB = cA
		goto t
	}
	fN = 1
	fO = cA + fN
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fO
	jM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jM - fN) & 3
	cB = fO
t:
	if cB != 0 {
		goto bf
	}
	fP = c + 128
	fQ = 0
	m.StepsLeft = b - 1
	jO = Fn3324(m, d, fP, fQ)
	a = m.M
	b = m.StepsLeft
	if jO == fQ {
		goto b
	}
	jP = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jP + fR
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jQ - fR) & 3
	fS = fP
bg:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(fS))))
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fT = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jS + fT
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jT - fT) & 3
	bf = base.B2i32(jR == 65)
	bg = s
	goto j
at:
	if k != 0 {
		goto bh
	}
	fo = c + 128
	m.StepsLeft = b - 1
	jv = Fn3324(m, d, fo, 1)
	a = m.M
	b = m.StepsLeft
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if jv == 0 {
		cy = fp
		goto u
	}
	cx = fp
	fq = fo
bi:
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	if jw == 63 {
		cy = cx
		goto u
	}
	fr = 1
	fs = cx + fr
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fs
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jx - fr) & 3
	cy = fs
u:
	if cy != 0 {
		goto bj
	}
	fu = 0
	m.StepsLeft = b - 1
	jz = Fn3324(m, d, c+128, fu)
	a = m.M
	b = m.StepsLeft
	if jz == fu {
		goto b
	}
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jA + fv
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jB - fv) & 3
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	be = jC
bk:
	switch be&255 - 11 {
	case 0, 2:
		goto c
	default:
	}
	if uint32((be-56)&255) < 16 {
		goto c
	}
	P = be & 255
	if base.B2i32(uint32(P-73) < 6)|base.B2i32(P == 17) != 0 {
		goto c
	}
	if P == 94 {
		goto s
	}
	fw = 28
	if uint32(fw) <= uint32((P-fw)&255) {
		goto bl
	}
bm:
	fy = 1
bn:
	if fy == 0 {
		goto s
	}
	jD = m.G0
	cz = jD - 16
	m.G0 = cz
	x = d - 948
	fz = *(*int32)(unsafe.Add(a, uint32(x)+756))
	if fz != 0 {
		goto bo
	}
	fC = cz + 15
	m.StepsLeft = b - 1
	jF = Fn3324(m, d, fC, 0)
	a = m.M
	b = m.StepsLeft
	if jF == 0 {
		goto v
	}
	fD = fC
bp:
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(fD))))
	if jG == P {
		goto v
	}
	jH = *(*int32)(unsafe.Add(a, uint32(x)+756))
	fE = 1
	*(*int32)(unsafe.Add(a, uint32(x)+756)) = jH + fE
	jI = *(*int32)(unsafe.Add(a, uint32(x)+752))
	*(*int32)(unsafe.Add(a, uint32(x)+752)) = (jI - fE) & 3
v:
	m.G0 = cz + 16
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if uint32(fF) <= 125 {
		goto bq
	}
	fG = 8573029
br:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fG
	m.StepsLeft = b - 1
	Fn11114(m, l0, 297, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
au:
	if k != 0 {
		goto bs
	}
	eK = c + 128
	m.StepsLeft = b - 1
	iQ = Fn3324(m, d, eK, 1)
	a = m.M
	b = m.StepsLeft
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if iQ == 0 {
		a0 = eL
		goto w
	}
	cg = eL
	eM = eK
bt:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	if iR == 70 {
		a0 = cg
		goto w
	}
	eN = 1
	eO = cg + eN
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eO
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iS - eN) & 3
	a0 = eO
w:
	a1 = l0 + 624
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eP = a1 + ch<<5
	if a0 != 0 {
		goto bu
	}
	eT = 0
	m.StepsLeft = b - 1
	iZ = Fn3324(m, d, c+128, eT)
	a = m.M
	b = m.StepsLeft
	if iZ == eT {
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	i1 = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eU = i0 + 1
	ck = i2
	z = i1
bv:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eU
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ck - 1) & 3
	j = l0 + 88
	K = *(*int32)(unsafe.Add(a, uint32(j)+532))
	q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(K) < uint32(q) {
		goto bw
	}
	m.StepsLeft = b - 1
	Fn10874(m, K, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hI = *(*int32)(unsafe.Add(a, uint32(hH)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(hI)+4))
	if dK&16390 == 2 {
		goto bx
	}
	bL = dK
by:
	Y = 0
	if base.B2i32(bL&6 == Y)|base.B2i32(bL&16384 == Y) != 0 {
		as = Y
		goto g
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+159)))
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dM != 0 {
		goto bz
	}
	dQ = c + 128
	m.StepsLeft = b - 1
	hU = Fn3324(m, d, dQ, 1)
	a = m.M
	b = m.StepsLeft
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if hU == 0 {
		aD = dR
		goto x
	}
	bM = dR
	dS = dQ
bA:
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if hV == hS {
		aD = bM
		goto x
	}
	dT = 1
	dU = bM + dT
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dU
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hW - dT) & 3
	aD = dU
x:
	C = l0 + 624
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dV = C + bN<<5
	if aD != 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	h3 = Fn3324(m, d, c+128, 1)
	a = m.M
	b = m.StepsLeft
	if h3 == 0 {
		goto b
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	h5 = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dZ = h4 + 1
	bQ = h6
	y = h5
bC:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dZ
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bQ - 1) & 3
	h = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(h)+532))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(D) < uint32(l) {
		goto bD
	}
	m.StepsLeft = b - 1
	Fn10874(m, D, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	if k != 0 {
		goto bE
	}
	dH = c + 128
	m.StepsLeft = b - 1
	hD = Fn3324(m, d, dH, 1)
	a = m.M
	b = m.StepsLeft
	if hD == 0 {
		goto c
	}
	dI = dH
bF:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if hE == 41 {
		goto c
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hF + dJ
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hG - dJ) & 3
	goto c
aq:
	if k != 0 {
		goto bG
	}
	dB = c + 128
	m.StepsLeft = b - 1
	hz = Fn3324(m, d, dB, 1)
	a = m.M
	b = m.StepsLeft
	if hz == 0 {
		goto y
	}
	dC = dB
bH:
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if hA == 40 {
		goto y
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hB + dD
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hC - dD) & 3
y:
	m.StepsLeft = b - 1
	dE = Fn2653(m, l0, l1, 1057, c+114, c+72)
	a = m.M
	b = m.StepsLeft
	if dE == 0 {
		goto b
	}
	av = dE
	goto h
bG:
	dz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = k - dz
	dA = (V + dz) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dA
	dC = l0 + dA<<5 + 624
	goto bH
bE:
	dF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = k - dF
	dG = (V + dF) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dG
	dI = l0 + dG<<5 + 624
	goto bF
bx:
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+4))
	m.StepsLeft = b - 1
	hL = m.T0[hK].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(hL)+26)))
	if hM != 0 {
		hN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		dL = *(*int32)(unsafe.Add(a, uint32(hN)+8))
		hO = *(*int32)(unsafe.Add(a, uint32(dL)+4))
		*(*int32)(unsafe.Add(a, uint32(dL)+4)) = hO | 16384
		hP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		hQ = *(*int32)(unsafe.Add(a, uint32(hP)+8))
		hR = *(*int32)(unsafe.Add(a, uint32(hQ)+4))
		bL = hR
		goto by
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
bz:
	dN = 1
	dO = dM - dN
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dO
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dP = (hT + dN) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dP
	bM = dO
	dS = l0 + dP<<5 + 624
	goto bA
z:
	if d9&255 != 70 {
		goto r
	}
	ij = m.G0
	b1 = ij - 16
	m.G0 = b1
	v = d - 948
	ea = *(*int32)(unsafe.Add(a, uint32(v)+756))
	if ea != 0 {
		goto bI
	}
	ed = b1 + 15
	m.StepsLeft = b - 1
	il = Fn3324(m, d, ed, 1)
	a = m.M
	b = m.StepsLeft
	if il == 0 {
		goto A
	}
	ee = ed
bJ:
	im = int32(*(*uint8)(unsafe.Add(a, uint32(ee))))
	if im == 70 {
		goto A
	}
	in = *(*int32)(unsafe.Add(a, uint32(v)+756))
	ef = 1
	*(*int32)(unsafe.Add(a, uint32(v)+756)) = in + ef
	io = *(*int32)(unsafe.Add(a, uint32(v)+752))
	*(*int32)(unsafe.Add(a, uint32(v)+752)) = (io - ef) & 3
A:
	m.G0 = b1 + 16
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eg = C + ip<<5
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if iq == 0 {
		goto B
	}
	eh = c + 128
	b2 = l0 + 88
	ei = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	ej = 0
	is = *(*int32)(unsafe.Add(a, uint32(b2)+528))
	aP = ir - is
	ek = aP + 1
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if uint32(ek) < uint32(b3) {
		goto bK
	}
	en = ej
	eo = ej
bL:
	*(*uint8)(unsafe.Add(a, uint32(eh)+1)) = uint8(eo)
	*(*uint8)(unsafe.Add(a, uint32(eh))) = uint8(en)
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+129)))
	if iv == 0 {
		goto bM
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if iw == 0 {
		goto B
	}
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(C+(ix+1)&3<<5))))
	cf = iy
bN:
	if uint32((cf-56)&255) < 16 {
		goto c
	}
	eF = cf & 255
	if base.B2i32(uint32(eF-73) < 6)|base.B2i32(eF == 17) != 0 {
		goto c
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eG = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iO + eG
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = iP&3 ^ eG
	as = Y
	goto g
bB:
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	aE = hX - hY
	dW = aE + 1
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bO) <= uint32(dW) {
		goto aX
	}
	if uint32(bO) <= uint32(aE) {
		goto aU
	}
	bP = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	hZ = *(*int32)(unsafe.Add(a, uint32(dX+aE<<2)))
	if uint32(bP) < uint32(hZ) {
		goto bO
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(dX+dW<<2)))
	if !(uint32(h0) <= uint32(bP)) {
		h1 = int32(*(*uint8)(unsafe.Add(a, uint32(C+(bN+1)&3<<5))))
		d9 = h1
		goto z
	}
bO:
	dY = (bN + 1) & 3
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(C+dY<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(h2)
	dZ = aD
	bQ = dY
	y = bP
	goto bC
C:
	d4 = C + bQ<<5
	E = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	F = *(*int32)(unsafe.Add(a, uint32(h)+532))
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(F) < uint32(n) {
		goto bP
	}
	m.StepsLeft = b - 1
	Fn10874(m, F, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	m.StepsLeft = b - 1
	Fn10874(m, aI, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bR:
	m.StepsLeft = b - 1
	Fn10874(m, aF, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	m.StepsLeft = b - 1
	Fn10874(m, ab, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	m.StepsLeft = b - 1
	Fn10874(m, aa, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	Z = *(*int32)(unsafe.Add(a, uint32(h)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(Z+D<<2)))
	if uint32(h7) <= uint32(y) {
		goto bU
	}
	aG = 0
bV:
	d0 = l - 2
	if uint32(d0) <= uint32(aG) {
		goto bW
	}
	aH = aG
	bR = d0
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d1 = 1
	d2 = int32(uint32(bR-aH)>>(uint(d1)%32)) + aH
	aI = d2 + d1
	if uint32(l) <= uint32(aI) {
		goto bQ
	}
	bS = *(*int32)(unsafe.Add(a, uint32(Z+aI<<2)))
	ib = base.B2i32(uint32(y) < uint32(bS))
	if uint32(y) < uint32(bS) {
		goto bY
	}
	bT = bR
bZ:
	if uint32(y) < uint32(bS) {
		goto b0
	}
	aJ = aI
b1:
	if uint32(aJ) < uint32(bT) {
		aH = aJ
		bR = bT
		goto bX
	}
	bU = aJ
b2:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = bU
	bV = bU
D:
	d3 = bV
	goto C
bU:
	aa = D + 1
	if uint32(l) <= uint32(aa) {
		goto bT
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(Z+aa<<2)))
	if uint32(y) < uint32(h8) {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = aa
	ab = D + 2
	if uint32(l) <= uint32(ab) {
		goto bS
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(Z+ab<<2)))
	if uint32(y) < uint32(h9) {
		bV = aa
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = ab
	aF = D + 3
	if uint32(l) <= uint32(aF) {
		goto bR
	}
	ia = *(*int32)(unsafe.Add(a, uint32(Z+aF<<2)))
	if uint32(y) < uint32(ia) {
		bV = ab
		goto D
	}
	aG = aF
	goto bV
b3:
	d3 = D
	goto C
bW:
	bU = aG
	goto b2
bY:
	bT = d2
	goto bZ
b0:
	aJ = aH
	goto b1
E:
	if d3 != d8 {
		goto r
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	d9 = ii
	goto z
b4:
	m.StepsLeft = b - 1
	Fn10874(m, aN, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	m.StepsLeft = b - 1
	Fn10874(m, aK, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	m.StepsLeft = b - 1
	Fn10874(m, ae, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	m.StepsLeft = b - 1
	Fn10874(m, ad, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	ac = *(*int32)(unsafe.Add(a, uint32(h)+4))
	ic = *(*int32)(unsafe.Add(a, uint32(ac+F<<2)))
	if uint32(ic) <= uint32(E) {
		goto b8
	}
	aL = 0
b9:
	d5 = n - 2
	if uint32(d5) <= uint32(aL) {
		goto ca
	}
	aM = aL
	bW = d5
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = 1
	d7 = int32(uint32(bW-aM)>>(uint(d6)%32)) + aM
	aN = d7 + d6
	if uint32(n) <= uint32(aN) {
		goto b4
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ac+aN<<2)))
	ih = base.B2i32(uint32(E) < uint32(bX))
	if uint32(E) < uint32(bX) {
		goto cc
	}
	bY = bW
cd:
	if uint32(E) < uint32(bX) {
		goto ce
	}
	aO = aN
cf:
	if uint32(aO) < uint32(bY) {
		aM = aO
		bW = bY
		goto cb
	}
	bZ = aO
cg:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = bZ
	b0 = bZ
F:
	d8 = b0
	goto E
b8:
	ad = F + 1
	if uint32(n) <= uint32(ad) {
		goto b7
	}
	id = *(*int32)(unsafe.Add(a, uint32(ac+ad<<2)))
	if uint32(E) < uint32(id) {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = ad
	ae = F + 2
	if uint32(n) <= uint32(ae) {
		goto b6
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ac+ae<<2)))
	if uint32(E) < uint32(ie) {
		b0 = ad
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = ae
	aK = F + 3
	if uint32(n) <= uint32(aK) {
		goto b5
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ac+aK<<2)))
	if uint32(E) < uint32(ig) {
		b0 = ae
		goto F
	}
	aL = aK
	goto b9
ch:
	d8 = F
	goto E
ca:
	bZ = aL
	goto cg
cc:
	bY = d7
	goto cd
ce:
	aO = aM
	goto cf
bI:
	eb = 1
	*(*int32)(unsafe.Add(a, uint32(v)+756)) = ea - eb
	ik = *(*int32)(unsafe.Add(a, uint32(v)+752))
	ec = (ik + eb) & 3
	*(*int32)(unsafe.Add(a, uint32(v)+752)) = ec
	ee = v + ec<<5 + 624
	goto bJ
B:
	ep = c + 128
	af = d - 948
	eq = *(*int32)(unsafe.Add(a, uint32(af)+756))
	if eq != 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	iB = Fn3324(m, d, ep, 0)
	a = m.M
	b = m.StepsLeft
	es = iB
cj:
	if es == 0 {
		goto b
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	et = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iC + et
	eu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (eu - et) & 3
	i = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(eg)+8))
	H = *(*int32)(unsafe.Add(a, uint32(i)+532))
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(H) < uint32(o) {
		goto ck
	}
	m.StepsLeft = b - 1
	Fn10874(m, H, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cl:
	m.StepsLeft = b - 1
	Fn10874(m, aP, b3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	if uint32(b3) <= uint32(aP) {
		goto cl
	}
	el = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	it = *(*int32)(unsafe.Add(a, uint32(el+aP<<2)))
	if uint32(it) <= uint32(ei) {
		goto cm
	}
	em = 0
cn:
	en = em
	eo = 1
	goto bL
cm:
	iu = *(*int32)(unsafe.Add(a, uint32(el+ek<<2)))
	em = base.B2i32(uint32(ei) < uint32(iu))
	goto cn
bM:
	m.StepsLeft = b - 1
	Fn11114(m, d, 134, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
ci:
	b4 = 1
	*(*int32)(unsafe.Add(a, uint32(af)+756)) = eq - b4
	iz = *(*int32)(unsafe.Add(a, uint32(af)+752))
	er = (iz + b4) & 3
	*(*int32)(unsafe.Add(a, uint32(af)+752)) = er
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(af+er<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ep))) = uint8(iA)
	es = b4
	goto cj
G:
	ez = C + eu<<5
	I = *(*int32)(unsafe.Add(a, uint32(ez)+4))
	J = *(*int32)(unsafe.Add(a, uint32(i)+532))
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(J) < uint32(p) {
		goto co
	}
	m.StepsLeft = b - 1
	Fn10874(m, J, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	m.StepsLeft = b - 1
	Fn10874(m, aT, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	m.StepsLeft = b - 1
	Fn10874(m, aQ, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	m.StepsLeft = b - 1
	Fn10874(m, ai, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	m.StepsLeft = b - 1
	Fn10874(m, ah, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	ag = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iD = *(*int32)(unsafe.Add(a, uint32(ag+H<<2)))
	if uint32(iD) <= uint32(G) {
		goto ct
	}
	aR = 0
cu:
	ev = o - 2
	if uint32(ev) <= uint32(aR) {
		goto cv
	}
	aS = aR
	b5 = ev
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = 1
	ex = int32(uint32(b5-aS)>>(uint(ew)%32)) + aS
	aT = ex + ew
	if uint32(o) <= uint32(aT) {
		goto cp
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(ag+aT<<2)))
	iH = base.B2i32(uint32(G) < uint32(b6))
	if uint32(G) < uint32(b6) {
		goto cx
	}
	b7 = b5
cy:
	if uint32(G) < uint32(b6) {
		goto cz
	}
	aU = aT
cA:
	if uint32(aU) < uint32(b7) {
		aS = aU
		b5 = b7
		goto cw
	}
	b8 = aU
cB:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = b8
	b9 = b8
H:
	ey = b9
	goto G
ct:
	ah = H + 1
	if uint32(o) <= uint32(ah) {
		goto cs
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ag+ah<<2)))
	if uint32(G) < uint32(iE) {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = ah
	ai = H + 2
	if uint32(o) <= uint32(ai) {
		goto cr
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ag+ai<<2)))
	if uint32(G) < uint32(iF) {
		b9 = ah
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = ai
	aQ = H + 3
	if uint32(o) <= uint32(aQ) {
		goto cq
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ag+aQ<<2)))
	if uint32(G) < uint32(iG) {
		b9 = ai
		goto H
	}
	aR = aQ
	goto cu
cC:
	ey = H
	goto G
cv:
	b8 = aR
	goto cB
cx:
	b7 = ex
	goto cy
cz:
	aU = aS
	goto cA
I:
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if ey != eD {
		goto cD
	}
	eE = iN
cE:
	cf = eE
	goto bN
cF:
	m.StepsLeft = b - 1
	Fn10874(m, aY, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cG:
	m.StepsLeft = b - 1
	Fn10874(m, aV, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	m.StepsLeft = b - 1
	Fn10874(m, al, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	m.StepsLeft = b - 1
	Fn10874(m, ak, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
co:
	aj = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(aj+J<<2)))
	if uint32(iI) <= uint32(I) {
		goto cJ
	}
	aW = 0
cK:
	eA = p - 2
	if uint32(eA) <= uint32(aW) {
		goto cL
	}
	aX = aW
	ca = eA
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eB = 1
	eC = int32(uint32(ca-aX)>>(uint(eB)%32)) + aX
	aY = eC + eB
	if uint32(p) <= uint32(aY) {
		goto cF
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aj+aY<<2)))
	iM = base.B2i32(uint32(I) < uint32(cb))
	if uint32(I) < uint32(cb) {
		goto cN
	}
	cc = ca
cO:
	if uint32(I) < uint32(cb) {
		goto cP
	}
	aZ = aY
cQ:
	if uint32(aZ) < uint32(cc) {
		aX = aZ
		ca = cc
		goto cM
	}
	cd = aZ
cR:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = cd
	ce = cd
J:
	eD = ce
	goto I
cJ:
	ak = J + 1
	if uint32(p) <= uint32(ak) {
		goto cI
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(aj+ak<<2)))
	if uint32(I) < uint32(iJ) {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = ak
	al = J + 2
	if uint32(p) <= uint32(al) {
		goto cH
	}
	iK = *(*int32)(unsafe.Add(a, uint32(aj+al<<2)))
	if uint32(I) < uint32(iK) {
		ce = ak
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = al
	aV = J + 3
	if uint32(p) <= uint32(aV) {
		goto cG
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aj+aV<<2)))
	if uint32(I) < uint32(iL) {
		ce = al
		goto J
	}
	aW = aV
	goto cK
cS:
	eD = J
	goto I
cL:
	cd = aW
	goto cR
cN:
	cc = eC
	goto cO
cP:
	aZ = aX
	goto cQ
cD:
	eE = 1
	goto cE
bs:
	eH = 1
	eI = k - eH
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eI
	eJ = (V + eH) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eJ
	cg = eI
	eM = l0 + eJ<<5 + 624
	goto bt
K:
	e5 = 255
	e6 = bd & e5
	if base.B2i32(e6 == 17)|base.B2i32(uint32((bd-56)&e5) < 16) == 0 {
		goto cT
	}
	if e6 != 65 {
		goto c
	}
	jg = m.G0
	cv = jg - 16
	m.G0 = cv
	w = d - 948
	e8 = *(*int32)(unsafe.Add(a, uint32(w)+756))
	if e8 != 0 {
		goto cU
	}
	fb = cv + 15
	m.StepsLeft = b - 1
	ji = Fn3324(m, d, fb, 0)
	a = m.M
	b = m.StepsLeft
	if ji == 0 {
		goto L
	}
	fc = fb
cV:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if jj == 65 {
		goto L
	}
	jk = *(*int32)(unsafe.Add(a, uint32(w)+756))
	fd = 1
	*(*int32)(unsafe.Add(a, uint32(w)+756)) = jk + fd
	jl = *(*int32)(unsafe.Add(a, uint32(w)+752))
	*(*int32)(unsafe.Add(a, uint32(w)+752)) = (jl - fd) & 3
L:
	m.G0 = cv + 16
	fe = c + 128
	O = d - 948
	jm = *(*int32)(unsafe.Add(a, uint32(O)+756))
	if jm != 0 {
		goto cW
	}
	m.StepsLeft = b - 1
	jp = Fn3324(m, d, fe, 1)
	a = m.M
	b = m.StepsLeft
	if jp != 0 {
		goto cX
	}
	fg = 0
cY:
	fh = fg
cZ:
	if fh == 0 {
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if js == 110 {
		goto c0
	}
	fk = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fi + fk
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ju&3 ^ fk
	as = 0
	goto g
bu:
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	a2 = iT - iU
	eQ = a2 + 1
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(ci) <= uint32(eQ) {
		goto aS
	}
	if uint32(ci) <= uint32(a2) {
		goto aT
	}
	cj = *(*int32)(unsafe.Add(a, uint32(eP)+8))
	eR = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	iV = *(*int32)(unsafe.Add(a, uint32(eR+a2<<2)))
	if uint32(cj) < uint32(iV) {
		goto c1
	}
	iW = *(*int32)(unsafe.Add(a, uint32(eR+eQ<<2)))
	if !(uint32(iW) <= uint32(cj)) {
		iX = int32(*(*uint8)(unsafe.Add(a, uint32(a1+(ch+1)&3<<5))))
		bd = iX
		goto K
	}
c1:
	eS = (ch + 1) & 3
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(a1+eS<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(iY)
	eU = a0
	ck = eS
	z = cj
	goto bv
M:
	eZ = a1 + ck<<5
	L = *(*int32)(unsafe.Add(a, uint32(eZ)+4))
	N = *(*int32)(unsafe.Add(a, uint32(j)+532))
	r = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(N) < uint32(r) {
		goto c2
	}
	m.StepsLeft = b - 1
	Fn10874(m, N, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	m.StepsLeft = b - 1
	Fn10874(m, a6, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c4:
	m.StepsLeft = b - 1
	Fn10874(m, a3, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	m.StepsLeft = b - 1
	Fn10874(m, ao, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c6:
	m.StepsLeft = b - 1
	Fn10874(m, an, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	am = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(am+K<<2)))
	if uint32(i3) <= uint32(z) {
		goto c7
	}
	a4 = 0
c8:
	eV = q - 2
	if uint32(eV) <= uint32(a4) {
		goto c9
	}
	a5 = a4
	cl = eV
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = 1
	eX = int32(uint32(cl-a5)>>(uint(eW)%32)) + a5
	a6 = eX + eW
	if uint32(q) <= uint32(a6) {
		goto c3
	}
	cm = *(*int32)(unsafe.Add(a, uint32(am+a6<<2)))
	i7 = base.B2i32(uint32(z) < uint32(cm))
	if uint32(z) < uint32(cm) {
		goto db
	}
	cn = cl
dc:
	if uint32(z) < uint32(cm) {
		goto dd
	}
	a7 = a6
de:
	if uint32(a7) < uint32(cn) {
		a5 = a7
		cl = cn
		goto da
	}
	co = a7
df:
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = co
	cp = co
N:
	eY = cp
	goto M
c7:
	an = K + 1
	if uint32(q) <= uint32(an) {
		goto c6
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(am+an<<2)))
	if uint32(z) < uint32(i4) {
		goto dg
	}
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = an
	ao = K + 2
	if uint32(q) <= uint32(ao) {
		goto c5
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(am+ao<<2)))
	if uint32(z) < uint32(i5) {
		cp = an
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = ao
	a3 = K + 3
	if uint32(q) <= uint32(a3) {
		goto c4
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(am+a3<<2)))
	if uint32(z) < uint32(i6) {
		cp = ao
		goto N
	}
	a4 = a3
	goto c8
dg:
	eY = K
	goto M
c9:
	co = a4
	goto df
db:
	cn = eX
	goto dc
dd:
	a7 = a5
	goto de
O:
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(eZ))))
	if e3 != eY {
		goto dh
	}
	e4 = jd
di:
	bd = e4
	goto K
dj:
	m.StepsLeft = b - 1
	Fn10874(m, bb, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dk:
	m.StepsLeft = b - 1
	Fn10874(m, a8, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dl:
	m.StepsLeft = b - 1
	Fn10874(m, ar, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	m.StepsLeft = b - 1
	Fn10874(m, aq, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c2:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+4))
	i8 = *(*int32)(unsafe.Add(a, uint32(ap+N<<2)))
	if uint32(i8) <= uint32(L) {
		goto dn
	}
	a9 = 0
do:
	e0 = r - 2
	if uint32(e0) <= uint32(a9) {
		goto dp
	}
	ba = a9
	cq = e0
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = 1
	e2 = int32(uint32(cq-ba)>>(uint(e1)%32)) + ba
	bb = e2 + e1
	if uint32(r) <= uint32(bb) {
		goto dj
	}
	cr = *(*int32)(unsafe.Add(a, uint32(ap+bb<<2)))
	jc = base.B2i32(uint32(L) < uint32(cr))
	if uint32(L) < uint32(cr) {
		goto dr
	}
	cs = cq
ds:
	if uint32(L) < uint32(cr) {
		goto dt
	}
	bc = bb
du:
	if uint32(bc) < uint32(cs) {
		ba = bc
		cq = cs
		goto dq
	}
	ct = bc
dv:
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = ct
	cu = ct
P:
	e3 = cu
	goto O
dn:
	aq = N + 1
	if uint32(r) <= uint32(aq) {
		goto dm
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ap+aq<<2)))
	if uint32(L) < uint32(i9) {
		goto dw
	}
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = aq
	ar = N + 2
	if uint32(r) <= uint32(ar) {
		goto dl
	}
	ja = *(*int32)(unsafe.Add(a, uint32(ap+ar<<2)))
	if uint32(L) < uint32(ja) {
		cu = aq
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = ar
	a8 = N + 3
	if uint32(r) <= uint32(a8) {
		goto dk
	}
	jb = *(*int32)(unsafe.Add(a, uint32(ap+a8<<2)))
	if uint32(L) < uint32(jb) {
		cu = ar
		goto P
	}
	a9 = a8
	goto do
dw:
	e3 = N
	goto O
dp:
	ct = a9
	goto dv
dr:
	cs = e2
	goto ds
dt:
	bc = ba
	goto du
dh:
	e4 = 1
	goto di
cT:
	if uint32((bd-73)&255) < 6 {
		goto c
	}
	je = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	e7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = je + e7
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jf - e7) & 3
	as = 0
	goto g
cU:
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(w)+756)) = e8 - e9
	jh = *(*int32)(unsafe.Add(a, uint32(w)+752))
	fa = (jh + e9) & 3
	*(*int32)(unsafe.Add(a, uint32(w)+752)) = fa
	fc = w + fa<<5 + 624
	goto cV
cW:
	jn = *(*int32)(unsafe.Add(a, uint32(O)+752))
	ff = 1
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(O+(jn+ff)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(fe))) = uint8(jo)
	fh = ff
	goto cZ
cX:
	jq = *(*int32)(unsafe.Add(a, uint32(O)+756))
	cw = 1
	*(*int32)(unsafe.Add(a, uint32(O)+756)) = jq + cw
	jr = *(*int32)(unsafe.Add(a, uint32(O)+752))
	*(*int32)(unsafe.Add(a, uint32(O)+752)) = (jr - cw) & 3
	fg = cw
	goto cY
c0:
	fj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fi + fj
	jt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jt - fj) & 3
	goto c
bh:
	fl = 1
	fm = k - fl
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fm
	fn = (V + fl) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fn
	cx = fm
	fq = l0 + fn<<5 + 624
	goto bi
bj:
	jy = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(jy+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(ft)
	be = ft
	goto bk
dx:
	fy = base.B2i32(uint32((P-25)&255) < 3)
	goto bn
bl:
	fx = P - 72
	if base.B2i32(35 <= uint32(fx&255))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(fx))%64)))&1 == 0) != 0 {
		goto dx
	}
	goto bm
bo:
	fA = 1
	*(*int32)(unsafe.Add(a, uint32(x)+756)) = fz - fA
	jE = *(*int32)(unsafe.Add(a, uint32(x)+752))
	fB = (jE + fA) & 3
	*(*int32)(unsafe.Add(a, uint32(x)+752)) = fB
	fD = x + fB<<5 + 624
	goto bp
bq:
	jJ = *(*int32)(unsafe.Add(a, uint32(fF<<2)+uint32(_consts[11])))
	fG = jJ
	goto br
bc:
	bf = 0
	bg = s
	goto j
bd:
	fH = 1
	fI = k - fH
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fI
	fJ = (V + fH) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fJ
	cA = fI
	fM = l0 + fJ<<5 + 624
	goto be
bf:
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fS = l0 + (jN+1)&3<<5 + 624
	goto bg
aY:
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fX = jZ
	goto aZ
a0:
	f0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fZ - f0
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f1 = (j3 + f0) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = f1
	f3 = l0 + f1<<5 + 624
	goto a1
a2:
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = j5 + f5
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (j6 - f5) & 3
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if j7 != 1 {
		goto aV
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ka = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn2623(m, j8, j9, ka, 0)
	a = m.M
	b = m.StepsLeft
	e = f
	goto a
a5:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8424367
	m.StepsLeft = b - 1
	Fn2623(m, l0, at, 164, c)
	a = m.M
	b = m.StepsLeft
	e = f
	goto a
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8497331
	m.StepsLeft = b - 1
	Fn2623(m, l0, at, 164, c+16)
	a = m.M
	b = m.StepsLeft
	e = f
	goto a
a7:
	cD = 1093
	goto a8
Q:
	if gc&65535 == 1094 {
		goto dy
	}
	cF = 0
	m.StepsLeft = b - 1
	kq = Fn2649(m, l0, cF, l1, 1, cF, cF)
	a = m.M
	b = m.StepsLeft
	cG = kq
dz:
	if cG == 0 {
		e = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cG
	av = W
	goto h
f:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
	kn = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if kn == 1 {
		goto aR
	}
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	gc = ko
	goto Q
p:
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gb = *(*int32)(unsafe.Add(a, uint32(kk)+8))
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(gb)+33)))
	km = kl & 65023
	*(*uint16)(unsafe.Add(a, uint32(gb)+33)) = uint16(km)
	goto f
q:
	f8 = *(*int32)(unsafe.Add(a, uint32(W)+16))
	if f8 == 536871040 {
		goto dA
	}
	if f8 != 536870925 {
		goto f
	}
	f9 = 8432773
dB:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f9
	kd = 0
	ke = m.G0
	A = ke - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = at
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(kd)
	m.StepsLeft = b - 1
	kf = Fn2739(m, l0, A+4, 171, A+12)
	a = m.M
	b = m.StepsLeft
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if 3 <= uint32(kg) {
		goto dC
	}
	m.G0 = A + 16
	if kf != 0 {
		goto f
	}
	e = f
	goto a
a9:
	switch bh - 1015 {
	case 0:
		goto p
	default:
		goto ba
	case 8, 12:
	case 15:
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	kc = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if kc == 1 {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
	gc = cD
	goto Q
dA:
	f9 = 8482065
	goto dB
dC:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	ga = 0
	kh = m.G0
	B = kh - 16
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = ga
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = at
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(ga)
	m.StepsLeft = b - 1
	ki = Fn2739(m, l0, B+4, 162, B+12)
	a = m.M
	b = m.StepsLeft
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if 3 <= uint32(kj) {
		goto dD
	}
	m.G0 = B + 16
	if ki != 0 {
		goto f
	}
	e = f
	goto a
dD:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	cE = 0
	m.StepsLeft = b - 1
	kp = Fn2650(m, l0, cE, l1, 1, cE, cE)
	a = m.M
	b = m.StepsLeft
	cG = kp
	goto dz
aL:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 280, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
aM:
	kJ = *(*int32)(unsafe.Add(a, uint32(gh)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, kJ, 133, c+48, 2)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
aN:
	kM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	cJ = kM + 1
	kN = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(kN) < uint32(cJ) {
		goto dE
	}
dF:
	kP = *(*int32)(unsafe.Add(a, uint32(g)+148))
	if uint32(kP) < uint32(cJ) {
		goto dG
	}
dH:
	m.StepsLeft = b - 1
	bl = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		base.MemoryFill(m, bl, int32(0), int32(400))
		kS = *(*int32)(unsafe.Add(a, uint32(g)))
		kT = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(kS+kT<<2))) = bl
		kU = *(*int32)(unsafe.Add(a, uint32(g)+4))
		*(*int32)(unsafe.Add(a, uint32(g)+4)) = kU + 1
		bn = bl
		goto o
	}
R:
	kV = 1
	*(*uint8)(unsafe.Add(a, uint32(kL)+73)) = uint8(kV)
	bn = 0
	goto o
dE:
	m.StepsLeft = b - 1
	kO = Fn2953(m, g, 1)
	a = m.M
	b = m.StepsLeft
	if kO == 0 {
		goto R
	}
	goto dF
dG:
	kQ = *(*int32)(unsafe.Add(a, uint32(g)+144))
	m.StepsLeft = b - 1
	kR = Fn2953(m, g+140, cJ-kQ)
	a = m.M
	b = m.StepsLeft
	if kR == 0 {
		goto R
	}
	goto dH
i:
	m.StepsLeft = b - 1
	gj = Fn2653(m, l0, l1, bo, c+114, c+72)
	a = m.M
	b = m.StepsLeft
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k2
	if gj != 0 {
		av = gj
		goto h
	}
	e = 0
	goto a
aQ:
	bo = 1059
	goto i
aP:
	bo = 1078
	goto i
aO:
	bo = 1060
	goto i
av:
	gl = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, gk, 683, gl)
	a = m.M
	b = m.StepsLeft
	e = gl
	goto a
S:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = av
	bx = 0
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = bx
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(U)+2)))
	lN = lM & 248
	*(*uint8)(unsafe.Add(a, uint32(U)+2)) = uint8(lN)
	*(*int64)(unsafe.Add(a, uint32(U)+4)) = g4&-4294967296 | g3&4294967295
	m.StepsLeft = b - 1
	cY = Fn2680(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if cY == bx {
		e = bx
		goto a
	}
	gZ = l0 + 920
	mr = int64(*(*uint32)(unsafe.Add(a, uint32(cY)+8)))
	by = *(*int32)(unsafe.Add(a, uint32(gZ)+4))
	lO = *(*int32)(unsafe.Add(a, uint32(by)+32))
	if uint32(lO) <= 27 {
		goto dI
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if bz == 0 {
		goto T
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	c0 = (0-cZ)&7 + cZ
	c1 = c0 + 28
	lQ = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if base.B2i32(uint32(lQ) < uint32(c1))|base.B2i32(uint32(c1) < uint32(cZ)) != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = c1
	if c0 != 0 {
		t = c0
		goto U
	}
T:
	m.StepsLeft = b - 1
	lR = Fn2611(m, by, 28)
	a = m.M
	b = m.StepsLeft
	c2 = lR
dJ:
	if c2 != 0 {
		t = c2
		goto U
	}
	lS = *(*int32)(unsafe.Add(a, uint32(gZ)))
	lT = 1
	*(*uint8)(unsafe.Add(a, uint32(lS)+73)) = uint8(lT)
	ay = 0
dK:
	if ay == 0 {
		e = bx
		goto a
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if lX == 0 {
		goto dL
	}
	g0 = c + 76
	lY = 2
	c3 = 0
	lZ = m.G0
	az = lZ - 16
	m.G0 = az
	m.StepsLeft = b - 1
	l2 = Fn2617(m, l0, g0)
	a = m.M
	b = m.StepsLeft
	if l2 == c3 {
		bC = c3
		goto l
	}
	m.StepsLeft = b - 1
	Fn2678(m, az+8, l0, g0)
	a = m.M
	b = m.StepsLeft
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+12)))
	if l3 == 0 {
		bC = c3
		goto l
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	l5 = *(*int32)(unsafe.Add(a, uint32(bA)+32))
	if uint32(l5) <= 27 {
		goto dM
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if bB == 0 {
		goto V
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	c5 = (0-c4)&7 + c4
	c6 = c5 + 28
	l7 = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if base.B2i32(uint32(l7) < uint32(c6))|base.B2i32(uint32(c6) < uint32(c4)) != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = c6
	if c5 != 0 {
		u = c5
		goto W
	}
V:
	m.StepsLeft = b - 1
	l8 = Fn2611(m, bA, 28)
	a = m.M
	b = m.StepsLeft
	c7 = l8
dN:
	if c7 != 0 {
		u = c7
		goto W
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ma = 1
	*(*uint8)(unsafe.Add(a, uint32(l9)+73)) = uint8(ma)
	bC = 0
l:
	m.G0 = az + 16
	e = bC
	goto a
aw:
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gm != 0 {
		goto dO
	}
	m.StepsLeft = b - 1
	k4 = Fn3324(m, d, c+128, 2)
	a = m.M
	b = m.StepsLeft
	if k4 == 0 {
		goto dP
	}
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	gr = k5
dQ:
	if gr&255 == 2 {
		goto dR
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 283, 0, 1)
	a = m.M
	b = m.StepsLeft
dP:
	e = 0
	goto a
dR:
	gs = c + 128
	Q = d - 948
	k6 = *(*int32)(unsafe.Add(a, uint32(Q)+756))
	if k6 != 0 {
		goto dS
	}
	m.StepsLeft = b - 1
	k9 = Fn3324(m, d, gs, 1)
	a = m.M
	b = m.StepsLeft
	if k9 != 0 {
		goto dT
	}
	gu = 0
dU:
	gv = gu
dV:
	if gv == 0 {
		goto d
	}
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if lc != 2 {
		goto dW
	}
	gx = 0
dX:
	ld = m.G0
	aw = ld - 16
	m.G0 = aw
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gy != 0 {
		goto dY
	}
	m.StepsLeft = b - 1
	lf = Fn3324(m, l0+948, aw+15, 2)
	a = m.M
	b = m.StepsLeft
	if lf == 0 {
		goto dZ
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+15)))
	gC = lg
d0:
	if 2 == gC {
		goto d1
	}
	gD = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 282, gD)
	a = m.M
	b = m.StepsLeft
	cN = gD
X:
	m.G0 = aw + 16
	if cN == 0 {
		goto d
	}
	gE = c + 128
	R = d - 948
	lh = *(*int32)(unsafe.Add(a, uint32(R)+756))
	if lh != 0 {
		goto d2
	}
	m.StepsLeft = b - 1
	lk = Fn3324(m, d, gE, 1)
	a = m.M
	b = m.StepsLeft
	if lk != 0 {
		goto d3
	}
	gG = 0
d4:
	gH = gG
d5:
	if gH == 0 {
		goto d
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if ln != 16 {
		goto d6
	}
	gJ = 0
d7:
	gK = 16
	lo = m.G0
	ax = lo - gK
	m.G0 = ax
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gL != 0 {
		goto d8
	}
	m.StepsLeft = b - 1
	lq = Fn3324(m, l0+948, ax+15, 2)
	a = m.M
	b = m.StepsLeft
	if lq == 0 {
		goto d9
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+15)))
	gP = lr
ea:
	if gK == gP {
		goto eb
	}
	gQ = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 264, gQ)
	a = m.M
	b = m.StepsLeft
	cP = gQ
Y:
	m.G0 = ax + 16
	if cP == 0 {
		goto d
	}
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mp = *(*int64)(unsafe.Add(a, uint32(bF+ls<<5)))
	gR = l0 + 920
	br = 28
	bs = *(*int32)(unsafe.Add(a, uint32(gR)+4))
	lt = *(*int32)(unsafe.Add(a, uint32(bs)+32))
	if uint32(lt) < uint32(br) {
		goto ec
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		goto Z
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	cR = (0-cQ)&7 + cQ
	cS = cR + br
	lv = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if base.B2i32(uint32(lv) < uint32(cS))|base.B2i32(uint32(cS) < uint32(cQ)) != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = cS
	if cR != 0 {
		S = cR
		goto aa
	}
Z:
	m.StepsLeft = b - 1
	lw = Fn2611(m, bs, br)
	a = m.M
	b = m.StepsLeft
	cT = lw
ed:
	if cT != 0 {
		S = cT
		goto aa
	}
	lx = *(*int32)(unsafe.Add(a, uint32(gR)))
	ly = 1
	*(*uint8)(unsafe.Add(a, uint32(lx)+73)) = uint8(ly)
	S = 0
aa:
	if S == 0 {
		goto d
	}
	lz = 1095
	*(*uint16)(unsafe.Add(a, uint32(S))) = uint16(lz)
	*(*int32)(unsafe.Add(a, uint32(S)+24)) = gJ
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = gx
	U = S
	g4 = mp
	goto S
dO:
	gn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gm - gn
	k3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gp = (k3 + gn) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gp
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+gp<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(gq)
	gr = gq
	goto dQ
d:
	e = 0
	goto a
dS:
	k7 = *(*int32)(unsafe.Add(a, uint32(Q)+752))
	gt = 1
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(Q+(k7+gt)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(gs))) = uint8(k8)
	gv = gt
	goto dV
dT:
	la = *(*int32)(unsafe.Add(a, uint32(Q)+756))
	cM = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+756)) = la + cM
	lb = *(*int32)(unsafe.Add(a, uint32(Q)+752))
	*(*int32)(unsafe.Add(a, uint32(Q)+752)) = (lb - cM) & 3
	gu = cM
	goto dU
dW:
	bp = 0
	m.StepsLeft = b - 1
	gw = Fn2649(m, l0, bp, l1, 1, bp, bp)
	a = m.M
	b = m.StepsLeft
	if gw == bp {
		goto d
	}
	gx = gw
	goto dX
dY:
	gz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gy - gz
	le = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gA = (le + gz) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gA
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+gA<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(aw)+15)) = uint8(gB)
	gC = gB
	goto d0
dZ:
	cN = 0
	goto X
d1:
	cN = 1
	goto X
d2:
	li = *(*int32)(unsafe.Add(a, uint32(R)+752))
	gF = 1
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(R+(li+gF)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(gE))) = uint8(lj)
	gH = gF
	goto d5
d3:
	ll = *(*int32)(unsafe.Add(a, uint32(R)+756))
	cO = 1
	*(*int32)(unsafe.Add(a, uint32(R)+756)) = ll + cO
	lm = *(*int32)(unsafe.Add(a, uint32(R)+752))
	*(*int32)(unsafe.Add(a, uint32(R)+752)) = (lm - cO) & 3
	gG = cO
	goto d4
d6:
	bq = 0
	m.StepsLeft = b - 1
	gI = Fn2649(m, l0, bq, l1, 1, bq, bq)
	a = m.M
	b = m.StepsLeft
	if gI == bq {
		goto d
	}
	gJ = gI
	goto d7
d8:
	gM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gL - gM
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gN = (lp + gM) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gN
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(l0+gN<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ax)+15)) = uint8(gO)
	gP = gO
	goto ea
d9:
	cP = 0
	goto Y
eb:
	cP = 1
	goto Y
ec:
	m.StepsLeft = b - 1
	lu = Fn2612(m, bs, br)
	a = m.M
	b = m.StepsLeft
	cT = lu
	goto ed
ax:
	gS = 10
	goto ay
aC:
	lD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	mq = *(*int64)(unsafe.Add(a, uint32(bF+lD<<5)))
	lE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lF = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	gY = l0 + 920
	bu = 28
	bv = *(*int32)(unsafe.Add(a, uint32(gY)+4))
	lG = *(*int32)(unsafe.Add(a, uint32(bv)+32))
	if uint32(lG) < uint32(bu) {
		goto ee
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	if bw == 0 {
		goto ab
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bw)+4))
	cV = (0-cU)&7 + cU
	cW = cV + bu
	lI = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if base.B2i32(uint32(lI) < uint32(cW))|base.B2i32(uint32(cW) < uint32(cU)) != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = cW
	if cV != 0 {
		T = cV
		goto ac
	}
ab:
	m.StepsLeft = b - 1
	lJ = Fn2611(m, bv, bu)
	a = m.M
	b = m.StepsLeft
	cX = lJ
ef:
	if cX != 0 {
		T = cX
		goto ac
	}
	lK = *(*int32)(unsafe.Add(a, uint32(gY)))
	lL = 1
	*(*uint8)(unsafe.Add(a, uint32(lK)+73)) = uint8(lL)
	T = 0
ac:
	if T == 0 {
		goto eg
	}
	*(*uint16)(unsafe.Add(a, uint32(T))) = uint16(lF)
	*(*int32)(unsafe.Add(a, uint32(T)+24)) = lE
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = 0
	U = T
	g4 = mq
	goto S
az:
	gU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gT - gU
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gV = (lA + gU) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = gV
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+gV<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(gW)
	gX = gW
	goto aB
ee:
	m.StepsLeft = b - 1
	lH = Fn2612(m, bv, bu)
	a = m.M
	b = m.StepsLeft
	cX = lH
	goto ef
eg:
	e = 0
	goto a
U:
	lU = 1054
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(lU)
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = aC
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = cY
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	lW = lV & 248
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(lW)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = base.I64_extend_i32_u(gk) | mr<<32
	ay = t
	goto dK
dI:
	m.StepsLeft = b - 1
	lP = Fn2612(m, by, 28)
	a = m.M
	b = m.StepsLeft
	c2 = lP
	goto dJ
dL:
	X = ay
	goto e
W:
	mb = 1077
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(mb)
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	md = mc & 248
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(md)
	ms = *(*int64)(unsafe.Add(a, uint32(ay)+4))
	*(*uint8)(unsafe.Add(a, uint32(u)+24)) = uint8(lY)
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = ms
	bC = u
	goto l
dM:
	m.StepsLeft = b - 1
	l6 = Fn2612(m, bA, 28)
	a = m.M
	b = m.StepsLeft
	c7 = l6
	goto dN
aD:
	bD = *(*int32)(unsafe.Add(a, uint32(c)+92))
	mf = *(*int32)(unsafe.Add(a, uint32(bD)+700))
	mg = *(*int32)(unsafe.Add(a, uint32(bD)+704))
	*(*int32)(unsafe.Add(a, uint32(mf+mg<<2))) = g1
	mh = *(*int32)(unsafe.Add(a, uint32(bD)+704))
	*(*int32)(unsafe.Add(a, uint32(bD)+704)) = mh + 1
	goto aE
aF:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+84))
	mi = *(*int32)(unsafe.Add(a, uint32(bE)+140))
	mj = *(*int32)(unsafe.Add(a, uint32(bE)+144))
	*(*int32)(unsafe.Add(a, uint32(mi+mj<<2))) = g2
	mk = *(*int32)(unsafe.Add(a, uint32(bE)+144))
	*(*int32)(unsafe.Add(a, uint32(bE)+144)) = mk + 1
	goto aG
}
func Fn2979(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, fZ, c, f0, cl, cm, cn, co, f1, ba, f2, f3, bb, aA, r, f4 int32
	var cp, l, f5, f6, f7, cq, f8, f9, cr, bc, ga, bd, cs, gb, gc, gd int32
	var be, ge, gf, gg, ct, gh, cu, n, gi, gj, gk, cv, gl, gm, cw, bf int32
	var gn, bg, cx, gp, gq, gr, bh, gs, gt, gu, cy, gv, gw, gx, gy, cz int32
	var gz, gA, ad, y, gB, bi, gC, bj, gD, gE, g, cA, bk, gF, gG, gH int32
	var gI, gJ, cB, bl, gK, cC, gL, gM, o, gN, gO, cD, cE, gP, ae, gQ int32
	var cF, gR, gS, gT, gU, G, bm, bn, aB, cG, cH, gV, cI, gW, cJ, gX int32
	var cK, gY, bo, af, cL, bp, O, aC, cM, cN, cO, aD, cP, aE, bq, br int32
	var cQ, aF, aG, e, aH, gZ, cR, cS, cT, aI, g0, f, g1, U, cU, cV int32
	var cW, g2, cX, g3, g4, g5, aJ, cY, cZ, g6, c0, g7, g8, g9, aK, c1 int32
	var ha, c2, hb, c3, hc, c4, c5, hd, c6, c7, c8, he, hf, V, c9, aL int32
	var da, bs, db, dc, hg, dd, hh, de, hi, df, hj, dg, bt, bu, dh, bv int32
	var aM, hk, hl, aN, bw, bx, by, hm, hn, bz, ho, hp, u, hq, hr, hs int32
	var di, ht, aO, hu, hv, aP, bA, bB, bC, hw, hx, bD, hy, hz, z, hA int32
	var hB, hC, H, dj, dk, bE, hD, hE, dl, dm, hF, p, hG, P, dn, hH int32
	var hI, do, hJ, dp, dq, hK, dr, hL, ds, hM, hN, dt, du, dv, dw, dx int32
	var hO, dy, hP, dz, hQ, hR, hS, hT, d, W, ag, X, hU, C, hV, hW int32
	var hX, dA, bF, hY, hZ, h0, h1, bG, h2, h3, bH, h4, dB, dC, h5, bI int32
	var h6, h7, bJ, h8, dD, dE, aQ, Y, h9, ia, aR, bK, ib, ic, id, ie int32
	var ig, ih, ii, dF, ij, dG, dH, dI, dJ, ik, il, dK, im, dL, in, io int32
	var dM, dN, ip, iq, ir, is, it, iu, iv, dO, bL, iw, dP, ix, dQ, I int32
	var dR, dS, bM, iy, bN, iz, iA, bO, iB, dT, dU, iC, dV, dW, iD, iE int32
	var aS, iF, dX, dY, bP, iG, iH, iI, iJ, dZ, iK, iL, d0, J, d1, iM int32
	var iN, bQ, iO, iP, bR, d2, d3, aT, iQ, iR, iS, d4, aU, iT, iU, iV int32
	var iW, d5, aV, iX, iY, iZ, d6, aW, i0, i1, i2, i3, i4, i5, d7, aX int32
	var i6, i7, i8, d8, aY, i9, ja, jb, jc, jd, je, jf, v, jg, jh, d9 int32
	var ji, jj, aZ, a0, ea, eb, bS, Q, ec, ed, ee, a1, a2, ef, a3, bT int32
	var bU, eg, a4, a5, jk, a6, jl, eh, ah, jm, jn, ei, A, jo, jp, R int32
	var jq, j, ej, jr, js, ek, ai, jt, w, bV, ju, jv, jw, jx, bW, jy int32
	var jz, jA, jB, jC, jD, jE, jF, jG, jH, S, el, jI, jJ, em, en, jK int32
	var jL, aj, jM, eo, ep, bX, jN, x, eq, a7, jO, jP, jQ, er, es, et int32
	var eu, ev, ew, ex, ey, jR, bY, jS, bZ, k, ez, jT, ak, jU, b0, eA int32
	var eB, eC, jV, eD, jW, jX, al, b1, eE, eF, eG, jY, eH, jZ, j0, am int32
	var b2, eI, eJ, eK, j1, eL, j2, b3, j3, eM, j4, q, j5, K, b4, eN int32
	var j6, j7, b5, eO, j8, j9, b6, eP, eQ, eR, eS, ka, kb, kc, eT, kd int32
	var b7, ke, kf, kg, kh, ki, eU, eV, kj, kk, eW, eX, eY, kl, km, kn int32
	var ko, kp, eZ, kq, e0, e1, kr, ks, kt, h, ku, kv, kw, an, kx, ao int32
	var e2, e3, e4, ky, e5, kz, kA, kB, kC, ap, aq, e6, e7, e8, kD, e9 int32
	var kE, kF, kG, kH, ar, as, fa, fb, fc, kI, fd, kJ, kK, kL, kM, kN int32
	var kO, s, fe, kP, kQ, kR, kS, kT, ff, kU, fg, fh, kV, kW, fi, fj int32
	var kX, Z, kY, D, fk, fl, b8, fm, b9, kZ, fn, k0, ca, k1, k2, fo int32
	var k3, a8, k4, L, cb, fp, k5, k6, cc, fq, k7, k8, cd, fr, fs, ft int32
	var fu, k9, ce, la, lb, fv, fw, lc, i, ld, le, lf, at, lg, au, fx int32
	var fy, fz, lh, fA, li, lj, lk, ll, av, aw, fB, fC, fD, lm, fE, ln int32
	var lo, lp, lq, ax, ay, fF, fG, fH, lr, fI, ls, lt, lu, lv, lw, lx int32
	var t, fJ, ly, lz, lA, lB, lC, fK, lD, fL, fM, lE, lF, fN, fO, lG int32
	var aa, lH, E, fP, fQ, cf, fR, cg, lI, fS, lJ, ch, lK, lL, lM, fT int32
	var fU, lN, lO int32
	var fV, ab, ac, fW, ci, cj, az, F, a9, lP, ck, lQ, lR, lS, lT, lU int64
	var lV, lW, lX, lY, lZ, l6, l7, l8, l9, ma, mb, mc, md, fX, me, mf int64
	var mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq, mr, ms, mt, mu, mv int64
	var mw, fY, mx, B, N, my, mz, mA, mB int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ga, gn, gK, j3, j5, km, kn, ko, kp, kq, kr, kQ, kR, kS, kT, kU
	_, _, _, _, _, _, _, _, _ = kV, k2, lz, lA, lB, lC, lD, lE, lL
	T = 0
	fZ = m.G0
	c = fZ - 3472
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+2988)) = T
	*(*int32)(unsafe.Add(a, uint32(c)+2980)) = l0 + 12
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 2980
	*(*int32)(unsafe.Add(a, uint32(c)+2984)) = f0
	*(*uint8)(unsafe.Add(a, uint32(c)+2924)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+2872)) = uint8(T)
	*(*int64)(unsafe.Add(a, uint32(c)+2936)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2928)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+2944)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+2976)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+2972)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+2964)) = T
	*(*uint8)(unsafe.Add(a, uint32(c)+2952)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+2968)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+2948)) = l0 + 184
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+2956)) = cl + 7456
	*(*int32)(unsafe.Add(a, uint32(c)+2868)) = c + 2868
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if cm != 0 {
		goto N
	}
O:
	ba = 1
m:
	f2 = *(*int32)(unsafe.Add(a, uint32(l0+ba<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+2960)) = f2
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 2804
	*(*int32)(unsafe.Add(a, uint32(c)+2816)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+2800)) = 25380828
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+2840)) = uint8(bb)
	*(*int64)(unsafe.Add(a, uint32(c)+2820)) = 4
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(bb)
	fV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+2844)) = fV
	*(*int64)(unsafe.Add(a, uint32(c)+2828)) = fV
	*(*int32)(unsafe.Add(a, uint32(c)+2852)) = bb
	aA = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+2804)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+2808)) = f3
	r = c + 2812
	f4 = *(*int32)(unsafe.Add(a, _consts[12]))
	if f4 != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2812)) = 2
	cu = c + 2868
	m.StepsLeft = b - 1
	n = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if n == 0 {
		goto Q
	}
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(n))) = gk
	cv = 1
	gl = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[13])), base.Ui32(cv)))
	gm = 10
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(gm)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = gl + cv
	m.StepsLeft = b - 1
	cw = Fn933(m, n+20)
	a = m.M
	b = m.StepsLeft
	if cw != 0 {
		goto R
	}
	ac = 0
	*(*int64)(unsafe.Add(a, uint32(n)+88)) = ac
	*(*int64)(unsafe.Add(a, uint32(n)+44)) = ac
	*(*int64)(unsafe.Add(a, uint32(n)+52)) = ac
	*(*int64)(unsafe.Add(a, uint32(n)+60)) = ac
	*(*int64)(unsafe.Add(a, uint32(n)+68)) = ac
	*(*int64)(unsafe.Add(a, uint32(n)+76)) = ac
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+84)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(n)+106)) = uint8(bf)
	*(*uint16)(unsafe.Add(a, uint32(n)+104)) = uint16(bf)
	*(*int64)(unsafe.Add(a, uint32(n)+96)) = 4294967296
	gn = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(int32(1))))
S:
	bg = *(*int32)(unsafe.Add(a, uint32(r)+36))
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = n
	if bg != 0 {
		goto T
	}
	bh = n
U:
	if bh == 0 {
		goto V
	}
	gs = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	gt = Fn6907(m, bh, cu, gs)
	a = m.M
	b = m.StepsLeft
	cy = gt
W:
	if cy == 0 {
		goto h
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	if 3 <= uint32(gv) {
		goto i
	}
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gx = *(*int32)(unsafe.Add(a, uint32(gw)+72))
	gy = *(*int32)(unsafe.Add(a, uint32(gx+56)))
	cz = gy + 832
X:
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+2864)) = uint8(gz)
	gA = *(*int32)(unsafe.Add(a, uint32(cz)))
	*(*int32)(unsafe.Add(a, uint32(c)+2852)) = gA
	ad = l0 + 1044
	*(*int32)(unsafe.Add(a, uint32(c)+2776)) = ad
	y = c + 2780
	fW = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = fW
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = fW
	gB = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	*(*int32)(unsafe.Add(a, uint32(ad)+24)) = gB + 1
	bi = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if bi != 0 {
		goto Y
	}
Z:
	bj = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	if bj != 0 {
		goto aa
	}
ab:
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l2
	g = c + 104
	cA = 0
	bk = *(*int32)(unsafe.Add(a, uint32(r)+4))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+21)))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+22)))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+18)))
	gI = (gF | gG ^ -1) & base.B2i32(gH != 4)
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(gI)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cA
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = cA
	ci = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ci
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ci
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = ci
	gJ = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = gJ
	cB = c + 112
	m.StepsLeft = b - 1
	Fn2609(m, cB, 512)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(r)+36))
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = bl
	if bl != 0 {
		goto ac
	}
ad:
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(g)+104)) = cC
	cj = 4294967296
	*(*int64)(unsafe.Add(a, uint32(g)+68)) = cj
	*(*int64)(unsafe.Add(a, uint32(g)+112)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(g)+96)) = 36
	*(*int64)(unsafe.Add(a, uint32(g)+156)) = cj
	*(*int64)(unsafe.Add(a, uint32(g)+188)) = cj
	*(*int64)(unsafe.Add(a, uint32(g)+208)) = 68719476736
	az = 0
	*(*int64)(unsafe.Add(a, uint32(g)+216)) = az
	*(*int64)(unsafe.Add(a, uint32(g)+200)) = 8
	*(*int64)(unsafe.Add(a, uint32(g)+228)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+224)) = 16
	*(*int32)(unsafe.Add(a, uint32(g)+240)) = cB
	*(*int64)(unsafe.Add(a, uint32(g)+248)) = 27
	*(*int32)(unsafe.Add(a, uint32(g)+264)) = cC
	*(*int64)(unsafe.Add(a, uint32(g)+256)) = az
	*(*int64)(unsafe.Add(a, uint32(g)+276)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = c + 180
	*(*int32)(unsafe.Add(a, uint32(g)+108)) = c + 224
	*(*int32)(unsafe.Add(a, uint32(g)+152)) = c + 268
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = c + 300
	*(*int64)(unsafe.Add(a, uint32(g)+288)) = az
	*(*int32)(unsafe.Add(a, uint32(g)+272)) = 4
	gL = *(*int32)(unsafe.Add(a, uint32(c)+2816))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(gL)+13)))
	o = 0
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = o
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+488)) = F
	*(*uint8)(unsafe.Add(a, uint32(c)+480)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+456)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+448)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(gM)
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+416)) = F
	*(*uint8)(unsafe.Add(a, uint32(c)+424)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+528)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+520)) = 27
	*(*int32)(unsafe.Add(a, uint32(c)+506)) = o
	gN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+505)) = uint8(gN)
	*(*int32)(unsafe.Add(a, uint32(c)+501)) = o
	gO = 12
	*(*uint8)(unsafe.Add(a, uint32(c)+500)) = uint8(gO)
	cD = c + 2868
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = cD
	*(*uint8)(unsafe.Add(a, uint32(c)+552)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(c)+544)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+564)) = r
	a9 = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c)+568)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+576)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+584)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+592)) = a9
	*(*int64)(unsafe.Add(a, uint32(c)+600)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+608)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+616)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+632)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+640)) = o
	*(*int32)(unsafe.Add(a, uint32(c)+2768)) = o
	*(*int64)(unsafe.Add(a, uint32(c)+624)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(c)+2760)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+1704)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+1696)) = uint8(o)
	*(*uint8)(unsafe.Add(a, uint32(c)+648)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = c + 2776
	cE = c + 344
	m.StepsLeft = b - 1
	gP = Fn3218(m, c+408, cD, r, cE, gE+24128, o, o)
	a = m.M
	b = m.StepsLeft
	if gP == o {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+564))
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if gQ == 6 {
		goto ae
	}
af:
	m.StepsLeft = b - 1
	gT = Fn2973(m, c+96, c+2868)
	a = m.M
	b = m.StepsLeft
	if gT == 0 {
		goto c
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2760)))
	if gU == 0 {
		goto f
	}
	ck = 0
	*(*int64)(unsafe.Add(a, uint32(c)+3124)) = ck
	*(*int64)(unsafe.Add(a, uint32(c)+3092)) = ck
	*(*int64)(unsafe.Add(a, uint32(c)+3060)) = ck
	G = c + 2328
	bm = c + 2456
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	aB = G + bn<<5
	lQ = *(*int64)(unsafe.Add(a, uint32(aB)))
	*(*int64)(unsafe.Add(a, uint32(c)+3016)) = lQ
	lR = *(*int64)(unsafe.Add(a, uint32(aB)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+3024)) = lR
	lS = *(*int64)(unsafe.Add(a, uint32(aB)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+3032)) = lS
	lT = *(*int64)(unsafe.Add(a, uint32(aB)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+3040)) = lT
	cG = c + 3056
	cH = c + 2476
	gV = *(*int32)(unsafe.Add(a, uint32(cH)))
	cI = c + 2472
	gW = *(*int32)(unsafe.Add(a, uint32(cI)))
	cJ = c + 2464
	gX = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = c + 2468
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	bo = c + 2460
	af = *(*int32)(unsafe.Add(a, uint32(bo)))
	if af == 0 {
		goto n
	}
	cL = 0
	if af != 1 {
		goto ag
	}
	br = cL
ah:
	cQ = 5
	aF = cG + br<<(uint(cQ)%32)
	aG = G + (br+bn+1)&3<<(uint(cQ)%32)
	l8 = *(*int64)(unsafe.Add(a, uint32(aG)+24))
	*(*int64)(unsafe.Add(a, uint32(aF)+24)) = l8
	l9 = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	*(*int64)(unsafe.Add(a, uint32(aF)+16)) = l9
	ma = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(aF))) = mb
n:
	e = c + 1704
	aH = c + 3016
	gZ = *(*int32)(unsafe.Add(a, uint32(c)+2756))
	cR = *(*int32)(unsafe.Add(a, uint32(c)+172))
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3471)) = uint8(cS)
	cT = cS
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = 0
	g0 = m.G0
	f = g0 - 208
	m.G0 = f
	g1 = cT & 1
	*(*uint8)(unsafe.Add(a, uint32(f)+191)) = uint8(g1)
	U = c + 2652
	cU = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if cU != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	g4 = Fn3351(m, U, f+190, 1)
	a = m.M
	b = m.StepsLeft
	if g4 == 0 {
		v = aI
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(e)+756))
	aJ = g5
ak:
	if l5 == 0 {
		aK = aJ
		goto o
	}
	if aJ != 0 {
		goto al
	}
	m.StepsLeft = b - 1
	g8 = Fn3351(m, U, f+190, 1)
	a = m.M
	b = m.StepsLeft
	if g8 == 0 {
		v = aI
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(e)+756))
	aK = g9
o:
	if aK != 0 {
		goto am
	}
	c3 = 0
	m.StepsLeft = b - 1
	hc = Fn3351(m, U, f+190, c3)
	a = m.M
	b = m.StepsLeft
	if hc == c3 {
		v = aI
		goto a
	}
an:
	if l4 != 0 {
		goto ao
	}
ap:
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(f)+190)))
	V = hf
aq:
	c9 = 28
	aL = 255
	da = V & aL
	if base.B2i32(uint32((V-c9)&aL) < uint32(c9))|base.B2i32(uint32((V-73)&aL) < 6)|(base.B2i32(da == 17)|base.B2i32(uint32((V-56)&aL) < 16)) != 0 {
		goto p
	}
	switch da - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto p
	default:
	}
	if 2 < uint32((V-25)&255) {
		goto ar
	}
p:
	bs = *(*int32)(unsafe.Add(a, uint32(e)+752))
	db = e + bs<<5
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db)+624)))
	if uint32((dc-17)&255) <= 1 {
		goto as
	}
	dd = (dc - 25) & 255
	if uint32(dd) <= 81 {
		goto at
	}
	de = 0
au:
	bt = bs
	bu = de
q:
	dh = c + 2332
	mc = *(*int64)(unsafe.Add(a, uint32(dh+bt<<5)))
	bv = c + 2624
	aM = *(*int32)(unsafe.Add(a, uint32(e)+924))
	hk = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	if uint32(hk) <= 27 {
		goto av
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if aN == 0 {
		goto r
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bx = (0-bw)&7 + bw
	by = bx + 28
	hm = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if base.B2i32(uint32(hm) < uint32(by))|base.B2i32(uint32(by) < uint32(bw)) != 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = by
	if bx != 0 {
		u = bx
		goto s
	}
r:
	m.StepsLeft = b - 1
	hn = Fn2611(m, aM, 28)
	a = m.M
	b = m.StepsLeft
	bz = hn
aw:
	if bz != 0 {
		u = bz
		goto s
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bv)))
	hp = 1
	*(*uint8)(unsafe.Add(a, uint32(ho)+73)) = uint8(hp)
	v = 0
a:
	m.G0 = f + 208
	if v != 0 {
		goto ax
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2760)))
	if jg == 0 {
		goto f
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2468)))
	if jh&4 != 0 {
		goto c
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3471)))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(c)+400)))
	if d9 == ji {
		goto c
	}
	*(*uint8)(unsafe.Add(a, uint32(cK))) = uint8(gY)
	*(*int32)(unsafe.Add(a, uint32(cH))) = gV
	*(*int32)(unsafe.Add(a, uint32(cI))) = gW
	*(*int32)(unsafe.Add(a, uint32(cJ))) = gX
	*(*int32)(unsafe.Add(a, uint32(bo))) = af
	*(*int32)(unsafe.Add(a, uint32(c)+2756)) = gZ
	jj = *(*int32)(unsafe.Add(a, uint32(bm)))
	aZ = G + jj<<5
	me = *(*int64)(unsafe.Add(a, uint32(aH)+24))
	*(*int64)(unsafe.Add(a, uint32(aZ)+24)) = me
	mf = *(*int64)(unsafe.Add(a, uint32(aH)+16))
	*(*int64)(unsafe.Add(a, uint32(aZ)+16)) = mf
	mg = *(*int64)(unsafe.Add(a, uint32(aH)+8))
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = mg
	mh = *(*int64)(unsafe.Add(a, uint32(aH)))
	*(*int64)(unsafe.Add(a, uint32(aZ))) = mh
	a0 = *(*int32)(unsafe.Add(a, uint32(bo)))
	if a0 == 0 {
		goto t
	}
	ea = *(*int32)(unsafe.Add(a, uint32(bm)))
	eb = 0
	if a0 != 1 {
		goto ay
	}
	bU = eb
az:
	eg = 5
	a4 = G + (bU+ea+1)&3<<(uint(eg)%32)
	a5 = cG + bU<<(uint(eg)%32)
	mq = *(*int64)(unsafe.Add(a, uint32(a5)+24))
	*(*int64)(unsafe.Add(a, uint32(a4)+24)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(a5)+16))
	*(*int64)(unsafe.Add(a, uint32(a4)+16)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(a5)+8))
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = ms
	mt = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(a4))) = mt
t:
	jk = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if jk != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = cR
	a6 = d9 & 1
	*(*uint8)(unsafe.Add(a, uint32(c)+400)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(c)+3471)) = uint8(a6)
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2760)))
	if jl != 0 {
		cT = a6
		goto ai
	}
f:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
N:
	cn = 2
	co = *(*int32)(unsafe.Add(a, uint32(cl)+568))
	if co == 0 {
		ba = cn
		goto m
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(cm)+296))
	if f1 != co {
		ba = cn
		goto m
	}
	goto O
i:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
u:
	lN = *(*int32)(unsafe.Add(a, uint32(c)+2980))
	lO = *(*int32)(unsafe.Add(a, uint32(c)+2984))
	*(*int32)(unsafe.Add(a, uint32(lN))) = lO
	m.G0 = c + 3472
	m.StepsLeft = b
	return fU
j:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25396552
	la = *(*int32)(unsafe.Add(a, uint32(c)+44))
	lb = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(la))) = lb
	fv = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if fv != 0 {
		goto aC
	}
aD:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if fw != 0 {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	Fn11125(m, c+96, 25396176, 25379072)
	a = m.M
	b = m.StepsLeft
	mA = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = mA
	mB = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = mB
	lc = *(*int32)(unsafe.Add(a, uint32(c)+2776))
	m.StepsLeft = b - 1
	Fn2614(m, lc, c+24)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(c)+2776))
	ld = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if ld != 0 {
		goto v
	}
	le = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if uint32(le) < 52428801 {
		goto v
	}
	lf = m.G0
	at = lf - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 0
	lg = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if lg != 0 {
		goto w
	}
aG:
	ll = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ll != 0 {
		goto aH
	}
aI:
	lq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if lq != 0 {
		goto aJ
	}
aK:
	m.G0 = at + 16
v:
	*(*int32)(unsafe.Add(a, uint32(c)+2800)) = 25380828
	lv = *(*int32)(unsafe.Add(a, uint32(c)+2804))
	lw = *(*int32)(unsafe.Add(a, uint32(c)+2808))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lw
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	if 3 <= uint32(lx) {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+2848))
	if t == 0 {
		goto k
	}
	fJ = 1
	ly = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(t))), base.Ui32(fJ)))
	if ly != fJ {
		goto k
	}
	m.StepsLeft = b - 1
	lz = Fn5928(m, t+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lA = Fn5928(m, t+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lB = Fn5928(m, t+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	lC = Fn5928(m, t+60)
	a = m.M
	b = m.StepsLeft
	fK = *(*int32)(unsafe.Add(a, uint32(t)+56))
	if fK != 0 {
		goto aL
	}
aM:
	m.StepsLeft = b - 1
	fL = Fn932(m, t+20)
	a = m.M
	b = m.StepsLeft
	if fL == 0 {
		goto aN
	}
	lF = m.G1
	*(*int32)(unsafe.Add(a, uint32(lF+40))) = fL
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	L = c + 2992
	cb = *(*int32)(unsafe.Add(a, uint32(L)+152))
	if cb == 0 {
		goto x
	}
	fp = 1
	k5 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cb))), base.Ui32(fp)))
	if k5 != fp {
		goto x
	}
	m.StepsLeft = b - 1
	k6 = Fn2132(m, cb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, k6)
	a = m.M
	b = m.StepsLeft
x:
	m.StepsLeft = b - 1
	Fn3245(m, c+3140)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(L)+72))
	if cc == 0 {
		goto y
	}
	fq = 1
	k7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cc))), base.Ui32(fq)))
	if k7 != fq {
		goto y
	}
	m.StepsLeft = b - 1
	k8 = Fn1119(m, cc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, k8)
	a = m.M
	b = m.StepsLeft
y:
	cd = c + 3012
	m.StepsLeft = b - 1
	Fn2610(m, cd)
	a = m.M
	b = m.StepsLeft
	fr = *(*int32)(unsafe.Add(a, uint32(L)+36))
	*(*int32)(unsafe.Add(a, uint32(L)+36)) = 0
	if fr != 0 {
		goto aP
	}
aQ:
	fs = *(*int32)(unsafe.Add(a, uint32(L)+28))
	*(*int32)(unsafe.Add(a, uint32(L)+28)) = 0
	if fs != 0 {
		goto aR
	}
aS:
	ft = *(*int32)(unsafe.Add(a, uint32(cd)))
	*(*int32)(unsafe.Add(a, uint32(cd))) = 0
	if ft != 0 {
		goto aT
	}
aU:
	fu = *(*int32)(unsafe.Add(a, uint32(L)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 0
	if fu != 0 {
		goto aV
	}
aW:
	ce = 0
	goto j
aX:
	fo = 0
	k3 = m.G0
	a8 = k3 - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = fo
	*(*int32)(unsafe.Add(a, uint32(a8))) = fo
	m.StepsLeft = b - 1
	k4 = Fn10873(m, 8584077, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = k4
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+2800)) = 25380828
	kM = *(*int32)(unsafe.Add(a, uint32(c)+2804))
	kN = *(*int32)(unsafe.Add(a, uint32(c)+2808))
	*(*int32)(unsafe.Add(a, uint32(kM))) = kN
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	if 3 <= uint32(kO) {
		goto i
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+2848))
	if s == 0 {
		goto l
	}
	fe = 1
	kP = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(s))), base.Ui32(fe)))
	if kP != fe {
		goto l
	}
	m.StepsLeft = b - 1
	kQ = Fn5928(m, s+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kR = Fn5928(m, s+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kS = Fn5928(m, s+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kT = Fn5928(m, s+60)
	a = m.M
	b = m.StepsLeft
	ff = *(*int32)(unsafe.Add(a, uint32(s)+56))
	if ff != 0 {
		goto aY
	}
aZ:
	m.StepsLeft = b - 1
	fg = Fn932(m, s+20)
	a = m.M
	b = m.StepsLeft
	if fg == 0 {
		goto a0
	}
	kW = m.G1
	*(*int32)(unsafe.Add(a, uint32(kW+40))) = fg
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
P:
	*(*int32)(unsafe.Add(a, uint32(c)+2812)) = 3
	cp = c + 2868
	m.StepsLeft = b - 1
	l = Fn1061(m, 108)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto a1
	}
	f7 = 0
	*(*int32)(unsafe.Add(a, uint32(l))) = f7
	cq = 1
	f8 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[13])), base.Ui32(cq)))
	f9 = 10
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(f9)
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = f8 + cq
	m.StepsLeft = b - 1
	cr = Fn933(m, l+20)
	a = m.M
	b = m.StepsLeft
	if cr != 0 {
		goto a2
	}
	ab = 0
	*(*int64)(unsafe.Add(a, uint32(l)+88)) = ab
	*(*int64)(unsafe.Add(a, uint32(l)+44)) = ab
	*(*int64)(unsafe.Add(a, uint32(l)+52)) = ab
	*(*int64)(unsafe.Add(a, uint32(l)+60)) = ab
	*(*int64)(unsafe.Add(a, uint32(l)+68)) = ab
	*(*int64)(unsafe.Add(a, uint32(l)+76)) = ab
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+84)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(l)+106)) = uint8(bc)
	*(*uint16)(unsafe.Add(a, uint32(l)+104)) = uint16(bc)
	*(*int64)(unsafe.Add(a, uint32(l)+96)) = 4294967296
	ga = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(int32(1))))
a3:
	bd = *(*int32)(unsafe.Add(a, uint32(r)+36))
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = l
	if bd != 0 {
		goto a4
	}
	be = l
a5:
	if be == 0 {
		goto a6
	}
	ge = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = b - 1
	gf = Fn6907(m, be, cp, ge)
	a = m.M
	b = m.StepsLeft
	ct = gf
a7:
	if ct == 0 {
		goto h
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2864)))
	if uint32(gh) < 3 {
		cz = 25396540
		goto X
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	gg = m.G1
	*(*int32)(unsafe.Add(a, uint32(gg+40))) = cr
	m.StepsLeft = b - 1
	Fn990(m, 8530056)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = 8605919
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	f5 = *(*int32)(unsafe.Add(a, uint32(cp)))
	f6 = 1
	*(*uint8)(unsafe.Add(a, uint32(f5)+73)) = uint8(f6)
	goto a3
a4:
	cs = 1
	gb = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bd))), base.Ui32(cs)))
	if gb == cs {
		goto a8
	}
a9:
	gd = *(*int32)(unsafe.Add(a, uint32(r)+36))
	be = gd
	goto a5
a8:
	m.StepsLeft = b - 1
	gc = Fn1119(m, bd)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, gc)
	a = m.M
	b = m.StepsLeft
	goto a9
a6:
	ct = 0
	goto a7
R:
	gu = m.G1
	*(*int32)(unsafe.Add(a, uint32(gu+40))) = cw
	m.StepsLeft = b - 1
	Fn990(m, 8530056)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = 8605919
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	gi = *(*int32)(unsafe.Add(a, uint32(cu)))
	gj = 1
	*(*uint8)(unsafe.Add(a, uint32(gi)+73)) = uint8(gj)
	goto S
T:
	cx = 1
	gp = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(bg))), base.Ui32(cx)))
	if gp == cx {
		goto ba
	}
bb:
	gr = *(*int32)(unsafe.Add(a, uint32(r)+36))
	bh = gr
	goto U
ba:
	m.StepsLeft = b - 1
	gq = Fn1119(m, bg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, gq)
	a = m.M
	b = m.StepsLeft
	goto bb
V:
	cy = 0
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(y))) = bi
	gC = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = gC
	goto Z
aa:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bj
	gD = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = gD
	goto ab
ac:
	gK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bl))), base.Ui32(int32(1))))
	goto ad
c:
	m.StepsLeft = b - 1
	Fn11125(m, c+96, 25396176, 25379072)
	a = m.M
	b = m.StepsLeft
	my = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = my
	mz = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = mz
	kt = *(*int32)(unsafe.Add(a, uint32(c)+2776))
	m.StepsLeft = b - 1
	Fn2614(m, kt, c+8)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(c)+2776))
	ku = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if ku != 0 {
		goto z
	}
	kv = *(*int32)(unsafe.Add(a, uint32(h)+36))
	if uint32(kv) < 52428801 {
		goto z
	}
	kw = m.G0
	an = kw - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	kx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if kx != 0 {
		goto A
	}
bc:
	kC = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if kC != 0 {
		goto bd
	}
be:
	kH = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if kH != 0 {
		goto bf
	}
bg:
	m.G0 = an + 16
z:
	goto h
ae:
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+28)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3000)) = uint8(cF)
	if cF == 0 {
		goto bh
	}
	lP = *(*int64)(unsafe.Add(a, uint32(ae)+20))
	*(*int64)(unsafe.Add(a, uint32(c)+2992)) = lP
bi:
	m.StepsLeft = b - 1
	gS = Fn3229(m, c+568, c+2868, c+112, cE, ae+8, c+2992)
	a = m.M
	b = m.StepsLeft
	if gS == 0 {
		goto c
	}
	goto af
bh:
	gR = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+2992)) = gR
	goto bi
ag:
	bp = cL
	O = c + 3088
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = O - 32
	cM = bp + bn
	cN = 3
	cO = 5
	aD = G + (cM+1)&cN<<(uint(cO)%32)
	lU = *(*int64)(unsafe.Add(a, uint32(aD)+24))
	*(*int64)(unsafe.Add(a, uint32(aC)+24)) = lU
	lV = *(*int64)(unsafe.Add(a, uint32(aD)+16))
	*(*int64)(unsafe.Add(a, uint32(aC)+16)) = lV
	lW = *(*int64)(unsafe.Add(a, uint32(aD)+8))
	*(*int64)(unsafe.Add(a, uint32(aC)+8)) = lW
	lX = *(*int64)(unsafe.Add(a, uint32(aD)))
	*(*int64)(unsafe.Add(a, uint32(aC))) = lX
	cP = 2
	aE = G + (cM+cP)&cN<<(uint(cO)%32)
	lY = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(O))) = lY
	lZ = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*int64)(unsafe.Add(a, uint32(O)+8)) = lZ
	l6 = *(*int64)(unsafe.Add(a, uint32(aE)+16))
	*(*int64)(unsafe.Add(a, uint32(O)+16)) = l6
	l7 = *(*int64)(unsafe.Add(a, uint32(aE)+24))
	*(*int64)(unsafe.Add(a, uint32(O)+24)) = l7
	bq = bp + cP
	if af&-2 != bq {
		bp = bq
		O = O - -64
		goto bj
	}
	if af&1 == 0 {
		goto n
	}
	br = bq
	goto ah
ax:
	eh = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ah = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+3460)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(c)+2992)) = uint8(ah)
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2760)))
	if jm == ah {
		goto f
	}
	jn = *(*int32)(unsafe.Add(a, uint32(c)+2768))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = e
	ei = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(ei)
	A = c + 2992
	m.StepsLeft = b - 1
	jo = Fn2966(m, g, A, jn, c+40, eh)
	a = m.M
	b = m.StepsLeft
	if jo == ei {
		bX = ah
		goto B
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3460)))
	if jp == 0 {
		goto f
	}
	R = 0
	jq = m.G0
	j = jq - 304
	m.G0 = j
	ej = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ej)+96))))
	if jr != 0 {
		goto bk
	}
	ek = *(*int32)(unsafe.Add(a, uint32(A)))
	ai = *(*int32)(unsafe.Add(a, uint32(v)+20))
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(A)+444)))
	if jt == 0 {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = A
	mv = int64(*(*uint32)(unsafe.Add(a, uint32(ai)+4)))
	mw = int64(*(*uint32)(unsafe.Add(a, uint32(ai)+8)))
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+284)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(j)+240)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(j)+236)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(j)+220)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(j)+216)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(j)+152)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(j)+148)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(j)+84)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(j)+80)) = uint8(w)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ek
	fY = 4294967296
	*(*int64)(unsafe.Add(a, uint32(j)+296)) = mw | fY
	*(*int64)(unsafe.Add(a, uint32(j)+288)) = mv | fY
	bV = j + 8
	m.StepsLeft = b - 1
	ju = Fn3122(m, bV)
	a = m.M
	b = m.StepsLeft
	if ju == w {
		S = R
		goto d
	}
	m.StepsLeft = b - 1
	jv = Fn3042(m, A, ai)
	a = m.M
	b = m.StepsLeft
	if jv == 0 {
		S = R
		goto d
	}
	m.StepsLeft = b - 1
	jw = Fn3123(m, bV)
	a = m.M
	b = m.StepsLeft
	if jw == 0 {
		S = R
		goto d
	}
	jx = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	bW = 0
	m.StepsLeft = b - 1
	jy = Fn3021(m, A, jx-12, bW, bW)
	a = m.M
	b = m.StepsLeft
	if jy == bW {
		S = R
		goto d
	}
	m.StepsLeft = b - 1
	jz = Fn3124(m, bV)
	a = m.M
	b = m.StepsLeft
	if jz == 0 {
		S = R
		goto d
	}
	jA = *(*int32)(unsafe.Add(a, uint32(ek)+64))
	if jA == 0 {
		goto bn
	}
bo:
	jE = *(*int32)(unsafe.Add(a, uint32(j)+8))
	jF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+64))
	m.StepsLeft = b - 1
	jH = Fn3041(m, jE, jG)
	a = m.M
	b = m.StepsLeft
	S = jH
d:
	m.StepsLeft = b - 1
	Fn3043(m, j+8)
	a = m.M
	b = m.StepsLeft
	el = S
bp:
	m.G0 = j + 304
	if el == 0 {
		bX = ah
		goto B
	}
	jI = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if jI == 0 {
		goto aX
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+564))
	em = *(*int32)(unsafe.Add(a, uint32(jJ)+4))
	en = *(*int32)(unsafe.Add(a, uint32(em)+52))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+96))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+4))
	mx = *(*int64)(unsafe.Add(a, uint32(eh)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+200))
	jM = *(*int32)(unsafe.Add(a, uint32(em)+48))
	*(*int32)(unsafe.Add(a, uint32(aj)+20)) = jM
	*(*int64)(unsafe.Add(a, uint32(aj)+12)) = mx
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = jL
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 0
	eo = 1073741823
	if uint32(eo) <= uint32(en) {
		goto bq
	}
	ep = en
br:
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = ep
	bX = 1
B:
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3460)))
	if jN != 0 {
		goto bs
	}
bt:
	if bX == 0 {
		goto c
	}
	jR = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = c + 44
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25396552
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+76)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+84)) = B
	bY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bY
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = jR
	*(*int32)(unsafe.Add(a, uint32(c)+3008)) = bY
	*(*int64)(unsafe.Add(a, uint32(c)+2992)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+2997)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+3052)) = bY
	*(*int64)(unsafe.Add(a, uint32(c)+3012)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+3020)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+3028)) = B
	jS = *(*int32)(unsafe.Add(a, _consts[14]))
	*(*int32)(unsafe.Add(a, uint32(c)+3060)) = jS
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+164))
	k = c + 3012
	ez = 512
	jT = m.G0
	ak = jT - 16
	m.G0 = ak
	jU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if jU != 0 {
		goto C
	}
bu:
	jX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if jX != 0 {
		goto bv
	}
bw:
	j0 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if j0 != 0 {
		goto bx
	}
by:
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = ez
	*(*int32)(unsafe.Add(a, uint32(k)+28)) = ez
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = b3
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = b3
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = b3
	m.G0 = ak + 16
	*(*int32)(unsafe.Add(a, uint32(c)+3064)) = bZ
	if bZ != 0 {
		goto bz
	}
bA:
	*(*int64)(unsafe.Add(a, uint32(c)+3140)) = 0
	N = 17179869184
	*(*int64)(unsafe.Add(a, uint32(c)+3132)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+3124)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+3116)) = 34359738368
	*(*int64)(unsafe.Add(a, uint32(c)+3108)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+3100)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+3092)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+3084)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+3076)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+3068)) = N
	*(*int32)(unsafe.Add(a, uint32(c)+3000)) = 1
	eM = c + 2992
	m.StepsLeft = b - 1
	Fn3234(m, eM, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	j4 = Fn3236(m, l0, r, eM, c+52)
	a = m.M
	b = m.StepsLeft
	if j4 == 0 {
		goto aO
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+3064))
	if q != 0 {
		goto bB
	}
bC:
	K = c + 2992
	b4 = *(*int32)(unsafe.Add(a, uint32(K)+152))
	if b4 == 0 {
		goto D
	}
	eN = 1
	j6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b4))), base.Ui32(eN)))
	if j6 != eN {
		goto D
	}
	m.StepsLeft = b - 1
	j7 = Fn2132(m, b4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, j7)
	a = m.M
	b = m.StepsLeft
D:
	m.StepsLeft = b - 1
	Fn3245(m, c+3140)
	a = m.M
	b = m.StepsLeft
	b5 = *(*int32)(unsafe.Add(a, uint32(K)+72))
	if b5 == 0 {
		goto E
	}
	eO = 1
	j8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(b5))), base.Ui32(eO)))
	if j8 != eO {
		goto E
	}
	m.StepsLeft = b - 1
	j9 = Fn1119(m, b5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, j9)
	a = m.M
	b = m.StepsLeft
E:
	b6 = c + 3012
	m.StepsLeft = b - 1
	Fn2610(m, b6)
	a = m.M
	b = m.StepsLeft
	eP = *(*int32)(unsafe.Add(a, uint32(K)+36))
	*(*int32)(unsafe.Add(a, uint32(K)+36)) = 0
	if eP != 0 {
		goto bD
	}
bE:
	eQ = *(*int32)(unsafe.Add(a, uint32(K)+28))
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = 0
	if eQ != 0 {
		goto bF
	}
bG:
	eR = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	if eR != 0 {
		goto bH
	}
bI:
	eS = *(*int32)(unsafe.Add(a, uint32(K)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = 0
	if eS != 0 {
		goto bJ
	}
bK:
	kb = *(*int32)(unsafe.Add(a, uint32(c)+68))
	kc = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if kc == 1 {
		goto bL
	}
	eT = kb
bM:
	kd = *(*int32)(unsafe.Add(a, uint32(eT)))
	*(*int32)(unsafe.Add(a, uint32(c)+2988)) = kd
	m.StepsLeft = b - 1
	b7 = Fn6904(m, q, l0)
	a = m.M
	b = m.StepsLeft
	if b7 != 0 {
		goto bN
	}
bO:
	eY = 1
	kl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(eY)))
	if kl != eY {
		ce = b7
		goto j
	}
	m.StepsLeft = b - 1
	km = Fn5928(m, q+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kn = Fn5928(m, q+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ko = Fn5928(m, q+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	kp = Fn5928(m, q+60)
	a = m.M
	b = m.StepsLeft
	eZ = *(*int32)(unsafe.Add(a, uint32(q)+56))
	if eZ != 0 {
		goto bP
	}
bQ:
	m.StepsLeft = b - 1
	e0 = Fn932(m, q+20)
	a = m.M
	b = m.StepsLeft
	if e0 == 0 {
		goto bR
	}
	ks = m.G1
	*(*int32)(unsafe.Add(a, uint32(ks+40))) = e0
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
aj:
	cV = 1
	cW = cU - cV
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = cW
	g2 = *(*int32)(unsafe.Add(a, uint32(e)+752))
	cX = (g2 + cV) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = cX
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(e+cX<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f)+190)) = uint8(g3)
	aJ = cW
	goto ak
al:
	cY = 1
	cZ = aJ - cY
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = cZ
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+752))
	c0 = (g6 + cY) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = c0
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+c0<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f)+190)) = uint8(g7)
	aK = cZ
	goto o
am:
	c1 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = aK - c1
	ha = *(*int32)(unsafe.Add(a, uint32(e)+752))
	c2 = (ha + c1) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = c2
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(e+c2<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f)+190)) = uint8(hb)
	goto an
ao:
	c4 = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if c4 != 0 {
		goto bS
	}
	c8 = 0
	m.StepsLeft = b - 1
	he = Fn3351(m, U, f+190, c8)
	a = m.M
	b = m.StepsLeft
	if he == c8 {
		v = aI
		goto a
	}
	goto ap
bS:
	c5 = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = c4 - c5
	hd = *(*int32)(unsafe.Add(a, uint32(e)+752))
	c6 = (hd + c5) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = c6
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(e+c6<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f)+190)) = uint8(c7)
	V = c7
	goto aq
ar:
	hi = *(*int32)(unsafe.Add(a, uint32(e)+756))
	df = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = hi + df
	hj = *(*int32)(unsafe.Add(a, uint32(e)+752))
	dg = (hj - df) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = dg
	bt = dg
	bu = 0
	goto q
as:
	hg = *(*int32)(unsafe.Add(a, uint32(db+624)+16))
	bt = bs
	bu = hg
	goto q
at:
	hh = *(*int32)(unsafe.Add(a, uint32(dd<<2)+uint32(_consts[15])))
	de = hh
	goto au
s:
	hq = 1047
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(hq)
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	hs = hr & 248
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(hs)
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+24)) = uint8(di)
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = di
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = mc
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = u
	ht = *(*int32)(unsafe.Add(a, uint32(e)+752))
	md = *(*int64)(unsafe.Add(a, uint32(dh+ht<<5)))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+924))
	hu = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	if uint32(hu) <= 31 {
		goto bT
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP == 0 {
		goto F
	}
	bA = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	bB = (0-bA)&7 + bA
	bC = bB + 32
	hw = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if base.B2i32(uint32(hw) < uint32(bC))|base.B2i32(uint32(bC) < uint32(bA)) != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = bC
	if bB != 0 {
		z = bB
		goto G
	}
F:
	m.StepsLeft = b - 1
	hx = Fn2611(m, aO, 32)
	a = m.M
	b = m.StepsLeft
	bD = hx
bU:
	if bD != 0 {
		z = bD
		goto G
	}
	hy = *(*int32)(unsafe.Add(a, uint32(bv)))
	hz = 1
	*(*uint8)(unsafe.Add(a, uint32(hy)+73)) = uint8(hz)
	v = 0
	goto a
av:
	m.StepsLeft = b - 1
	hl = Fn2612(m, aM, 28)
	a = m.M
	b = m.StepsLeft
	bz = hl
	goto aw
G:
	hA = 1096
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(hA)
	fX = 0
	*(*int64)(unsafe.Add(a, uint32(z)+24)) = fX
	*(*int64)(unsafe.Add(a, uint32(z)+12)) = fX
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = md
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = z + 16
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	hC = hB & 248
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(hC)
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = z
	H = 0
	dj = 544
	if l5 != 0 {
		goto bV
	}
	dk = 800
bW:
	if l4 != 0 {
		goto bX
	}
	bE = dk
bY:
	hD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(hD)+20)))
	if hE&1 != 0 {
		goto bZ
	}
	dl = bE
b0:
	dm = 0
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+191)))
	m.StepsLeft = b - 1
	p = Fn2631(m, e, u, bu, dl, dm, hF, l4, l5)
	a = m.M
	b = m.StepsLeft
	if p == dm {
		v = H
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(e)+12))
	P = hG + 304
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(p)+68)))
	if dn&7 == 1 {
		goto b1
	}
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(p)+33)))
	dt = 2
	du = dn & 6
	if du == 4 {
		goto b2
	}
	dv = 0
b3:
	if du == 2 {
		goto b4
	}
	dw = dv
b5:
	dx = hN&-4 | dw | 1
	*(*uint16)(unsafe.Add(a, uint32(p)+33)) = uint16(dx)
	hO = 2
	*(*uint8)(unsafe.Add(a, uint32(p)+32)) = uint8(hO)
	dy = dx
b6:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(P)+99)))
	dz = dy&-17 | hP<<4&16
	*(*uint16)(unsafe.Add(a, uint32(p)+33)) = uint16(dz)
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+98)))
	hR = dz&65503 | hQ<<5&32
	*(*uint16)(unsafe.Add(a, uint32(p)+33)) = uint16(hR)
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(p)+88)))
	hT = hS | 1024
	*(*uint16)(unsafe.Add(a, uint32(p)+88)) = uint16(hT)
	d = f + 12
	W = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ag = c + 1720
	X = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(d))) = ag
	hU = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hU
	*(*int32)(unsafe.Add(a, uint32(ag))) = d
	C = 0
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = C
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(C)
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = U
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(C)
	hV = *(*int32)(unsafe.Add(a, uint32(W)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = hV
	hW = *(*int32)(unsafe.Add(a, uint32(W)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = hW
	hX = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d)+124)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = hX
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = -1
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = c + 3471
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = f + 144
	dA = *(*int32)(unsafe.Add(a, uint32(X)+440))
	*(*int32)(unsafe.Add(a, uint32(X)+440)) = dA + 1
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = C
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = dA
	bF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+4)))
	if hY&4 != 0 {
		goto b7
	}
b8:
	aQ = m.G0
	Y = aQ + -64
	m.G0 = Y
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+160))
	if h9 == -1 {
		goto b9
	}
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(aR)))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+4)))
	if ib&4 != 0 {
		goto ca
	}
cb:
	ix = *(*int32)(unsafe.Add(a, uint32(d)+108))
	m.StepsLeft = b - 1
	dQ = Fn3154(m, ix+280, bK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = dQ
	I = base.B2i32(dQ != 0)
b:
	m.G0 = Y - -64
	if I == 0 {
		bR = H
		goto H
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+916)))
	dS = int32(uint32(dR)>>1) & 3
	if dS == 2 {
		goto I
	}
	if l5 != 0 {
		goto cc
	}
	bM = 0
cd:
	iy = bM | dR&249
	*(*uint8)(unsafe.Add(a, uint32(e)+916)) = uint8(iy)
	bN = *(*int32)(unsafe.Add(a, uint32(e)+944))
	if bN == 0 {
		goto I
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+916)))
	iA = iz&249 | bM
	*(*uint8)(unsafe.Add(a, uint32(bN)+916)) = uint8(iA)
I:
	bO = 0
	m.StepsLeft = b - 1
	iB = Fn2882(m, e, bO, l4, f+184, bO, l3, 1)
	a = m.M
	b = m.StepsLeft
	if iB == bO {
		J = H
		goto e
	}
	dT = *(*int32)(unsafe.Add(a, uint32(e)+756))
	if dT != 0 {
		goto ce
	}
	m.StepsLeft = b - 1
	iD = Fn3351(m, U, f+190, 1)
	a = m.M
	b = m.StepsLeft
	if iD == 0 {
		J = H
		goto e
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+190)))
	aS = iE
cf:
	if aS != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = u
	dY = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bP)+96))))
	if iG != 0 {
		goto ch
	}
	*(*int32)(unsafe.Add(a, uint32(f)+204)) = bv
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = bP
	*(*int32)(unsafe.Add(a, uint32(f)+200)) = dY + 212
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = dY + 240
	m.StepsLeft = b - 1
	iI = Fn3105(m, f+192, f+8)
	a = m.M
	b = m.StepsLeft
	if iI == 0 {
		J = H
		goto e
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	dZ = 0
	m.StepsLeft = b - 1
	iK = Fn2622(m, e, dZ)
	a = m.M
	b = m.StepsLeft
	if iK == dZ {
		J = H
		goto e
	}
	m.StepsLeft = b - 1
	iL = Fn2949(m, e)
	a = m.M
	b = m.StepsLeft
	if iL != 0 {
		goto ci
	}
	d0 = 0
cj:
	J = d0
e:
	d1 = dS << 1
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+916)))
	iN = d1 | iM&249
	*(*uint8)(unsafe.Add(a, uint32(e)+916)) = uint8(iN)
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+944))
	if bQ == 0 {
		bR = J
		goto H
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(bQ)+916)))
	iP = iO&249 | d1
	*(*uint8)(unsafe.Add(a, uint32(bQ)+916)) = uint8(iP)
	bR = J
H:
	d2 = *(*int32)(unsafe.Add(a, uint32(d)+120))
	if d2 != f+144 {
		goto ck
	}
cl:
	d3 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	if d3 != 0 {
		goto cm
	}
cn:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if d4 != 0 {
		goto co
	}
cp:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if iW != 0 {
		goto cq
	}
cr:
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if i5 != 0 {
		goto cs
	}
ct:
	je = *(*int32)(unsafe.Add(a, uint32(d)))
	jf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(je))) = jf
	v = bR
	goto a
bT:
	m.StepsLeft = b - 1
	hv = Fn2612(m, aO, 32)
	a = m.M
	b = m.StepsLeft
	bD = hv
	goto bU
bV:
	dk = dj
	goto bW
bX:
	bE = dj
	goto bY
bZ:
	dl = bE&551 | 16
	goto b0
b1:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(P)+94)))
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(p)+33)))
	do = hH | hI&-2
	*(*uint16)(unsafe.Add(a, uint32(p)+33)) = uint16(do)
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(P)+95)))
	dp = 2
	dq = do&-3 | hJ<<1&dp
	*(*uint16)(unsafe.Add(a, uint32(p)+33)) = uint16(dq)
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(P)+96)))
	dr = dq&-5 | hK<<(uint(dp)%32)&4
	*(*uint16)(unsafe.Add(a, uint32(p)+33)) = uint16(dr)
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(P)+97)))
	ds = dr&-9 | hL<<3&8
	*(*uint16)(unsafe.Add(a, uint32(p)+33)) = uint16(ds)
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(P)+93)))
	*(*uint8)(unsafe.Add(a, uint32(p)+32)) = uint8(hM)
	dy = ds
	goto b6
b2:
	dv = dt
	goto b3
b4:
	dw = dt
	goto b5
cu:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(bF)+68)))
	if hZ&6656 != 512 {
		goto J
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(bF)+60))
	if h0 == 0 {
		goto J
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if h1 != 0 {
		goto cv
	}
	bG = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bG + 20
	h2 = *(*int32)(unsafe.Add(a, uint32(bG)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h2
	*(*int32)(unsafe.Add(a, uint32(bG)+20)) = f + 36
	h3 = *(*int32)(unsafe.Add(a, uint32(W)+80))
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bH
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = h3
	h4 = *(*int32)(unsafe.Add(a, uint32(W)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bH
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = h4
	dB = *(*int32)(unsafe.Add(a, uint32(X)+444))
	dC = 1
	*(*int32)(unsafe.Add(a, uint32(X)+444)) = dB + dC
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(dC)
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = bH
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = dB
J:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if h5 != 0 {
		goto cu
	}
	bI = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bI + 20
	h6 = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = h6
	*(*int32)(unsafe.Add(a, uint32(bI)+20)) = f + 72
	h7 = *(*int32)(unsafe.Add(a, uint32(W)+80))
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = bJ
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(W)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = bJ
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = h8
	dD = *(*int32)(unsafe.Add(a, uint32(X)+444))
	dE = 1
	*(*int32)(unsafe.Add(a, uint32(X)+444)) = dD + dE
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(dE)
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = bJ
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = dD
	goto b8
g:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b9:
	ia = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(Y))) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, ia, 133, Y)
	a = m.M
	b = m.StepsLeft
	I = 0
	goto b
ca:
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(aR)+68)))
	if ic&6656 != 512 {
		goto K
	}
	id = *(*int32)(unsafe.Add(a, uint32(aR)+60))
	if id == 0 {
		goto K
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if ie == 0 {
		goto g
	}
	ig = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if ig == -1 {
		goto cw
	}
	ii = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	dF = Fn2640(m, ii, bK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dF
	if dF == 0 {
		goto cx
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if ij == 0 {
		goto g
	}
	dG = 0
	dH = aQ + -28
	dI = f + 36
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(dJ)+60))
	il = int32(*(*uint16)(unsafe.Add(a, uint32(dJ)+68)))
	if il&6144 != 0 {
		goto cy
	}
	dK = ik
cz:
	m.StepsLeft = b - 1
	Fn2725(m, dH, dI, dK)
	a = m.M
	b = m.StepsLeft
	im = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	if im == 0 {
		goto g
	}
	dL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	in = *(*int32)(unsafe.Add(a, uint32(dL)+60))
	io = int32(*(*uint16)(unsafe.Add(a, uint32(dL)+68)))
	if io&6144 != 0 {
		goto cA
	}
	dM = in
cB:
	dN = 0
	m.StepsLeft = b - 1
	ip = Fn2726(m, dI, d, dH, dM, 5, -1, dN)
	a = m.M
	b = m.StepsLeft
	if ip == dN {
		I = dG
		goto b
	}
K:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(d)+92)))
	if iq == 0 {
		goto g
	}
	ir = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if ir == -1 {
		goto cC
	}
	it = *(*int32)(unsafe.Add(a, uint32(d)+68))
	iu = *(*int32)(unsafe.Add(a, uint32(d)+8))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)))
	m.StepsLeft = b - 1
	dO = Fn2640(m, it, iv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = dO
	bL = 0
	if dO == bL {
		I = bL
		goto b
	}
	iw = *(*int32)(unsafe.Add(a, uint32(d)+100))
	m.StepsLeft = b - 1
	dP = Fn3154(m, iw+280, bK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = dP
	if dP == 0 {
		I = bL
		goto b
	}
	goto cb
cw:
	ih = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, ih, 133, aQ+-48)
	a = m.M
	b = m.StepsLeft
	I = 0
	goto b
cx:
	I = 0
	goto b
cy:
	dK = dG
	goto cz
cA:
	dM = 0
	goto cB
cC:
	is = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(Y)+32)) = 8409645
	m.StepsLeft = b - 1
	Fn2639(m, is, 133, aQ+-32)
	a = m.M
	b = m.StepsLeft
	I = 0
	goto b
cc:
	bM = 2
	goto cd
ce:
	dU = 1
	*(*int32)(unsafe.Add(a, uint32(e)+756)) = dT - dU
	iC = *(*int32)(unsafe.Add(a, uint32(e)+752))
	dV = (iC + dU) & 3
	*(*int32)(unsafe.Add(a, uint32(e)+752)) = dV
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(e+dV<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f)+190)) = uint8(dW)
	aS = dW
	goto cf
cg:
	if uint32(aS) <= 125 {
		goto cD
	}
	dX = 8573029
cE:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = dX
	*(*int32)(unsafe.Add(a, uint32(f))) = 8397584
	m.StepsLeft = b - 1
	Fn11114(m, e, 224, f, 1)
	a = m.M
	b = m.StepsLeft
	J = H
	goto e
cD:
	iF = *(*int32)(unsafe.Add(a, uint32(aS<<2)+uint32(_consts[11])))
	dX = iF
	goto cE
ch:
	iH = 1
	*(*uint8)(unsafe.Add(a, uint32(bP)+76)) = uint8(iH)
	J = H
	goto e
ci:
	d0 = iJ
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn1062(m, d2)
	a = m.M
	b = m.StepsLeft
	goto cl
cm:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+108))
	iQ = *(*int32)(unsafe.Add(a, uint32(aT)+420))
	iR = *(*int32)(unsafe.Add(a, uint32(aT)+424))
	*(*int32)(unsafe.Add(a, uint32(iQ+iR<<2))) = d3
	iS = *(*int32)(unsafe.Add(a, uint32(aT)+424))
	*(*int32)(unsafe.Add(a, uint32(aT)+424)) = iS + 1
	goto cn
co:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+100))
	iT = *(*int32)(unsafe.Add(a, uint32(aU)+420))
	iU = *(*int32)(unsafe.Add(a, uint32(aU)+424))
	*(*int32)(unsafe.Add(a, uint32(iT+iU<<2))) = d4
	iV = *(*int32)(unsafe.Add(a, uint32(aU)+424))
	*(*int32)(unsafe.Add(a, uint32(aU)+424)) = iV + 1
	goto cp
cq:
	d5 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	if d5 != 0 {
		goto cF
	}
cG:
	d6 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if d6 != 0 {
		goto cH
	}
cI:
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+60))
	i4 = *(*int32)(unsafe.Add(a, uint32(d)+64))
	*(*int32)(unsafe.Add(a, uint32(i3))) = i4
	goto cr
cF:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+76))
	iX = *(*int32)(unsafe.Add(a, uint32(aV)+700))
	iY = *(*int32)(unsafe.Add(a, uint32(aV)+704))
	*(*int32)(unsafe.Add(a, uint32(iX+iY<<2))) = d5
	iZ = *(*int32)(unsafe.Add(a, uint32(aV)+704))
	*(*int32)(unsafe.Add(a, uint32(aV)+704)) = iZ + 1
	goto cG
cH:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+68))
	i0 = *(*int32)(unsafe.Add(a, uint32(aW)+140))
	i1 = *(*int32)(unsafe.Add(a, uint32(aW)+144))
	*(*int32)(unsafe.Add(a, uint32(i0+i1<<2))) = d6
	i2 = *(*int32)(unsafe.Add(a, uint32(aW)+144))
	*(*int32)(unsafe.Add(a, uint32(aW)+144)) = i2 + 1
	goto cI
cs:
	d7 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if d7 != 0 {
		goto cJ
	}
cK:
	d8 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	if d8 != 0 {
		goto cL
	}
cM:
	jc = *(*int32)(unsafe.Add(a, uint32(d)+24))
	jd = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(jc))) = jd
	goto ct
cJ:
	aX = *(*int32)(unsafe.Add(a, uint32(d)+40))
	i6 = *(*int32)(unsafe.Add(a, uint32(aX)+700))
	i7 = *(*int32)(unsafe.Add(a, uint32(aX)+704))
	*(*int32)(unsafe.Add(a, uint32(i6+i7<<2))) = d7
	i8 = *(*int32)(unsafe.Add(a, uint32(aX)+704))
	*(*int32)(unsafe.Add(a, uint32(aX)+704)) = i8 + 1
	goto cK
cL:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+32))
	i9 = *(*int32)(unsafe.Add(a, uint32(aY)+140))
	ja = *(*int32)(unsafe.Add(a, uint32(aY)+144))
	*(*int32)(unsafe.Add(a, uint32(i9+ja<<2))) = d8
	jb = *(*int32)(unsafe.Add(a, uint32(aY)+144))
	*(*int32)(unsafe.Add(a, uint32(aY)+144)) = jb + 1
	goto cM
ay:
	bS = eb
	Q = c + 3088
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = bS + ea
	ed = 3
	ee = 5
	a1 = G + (ec+1)&ed<<(uint(ee)%32)
	a2 = Q - 32
	mi = *(*int64)(unsafe.Add(a, uint32(a2)+24))
	*(*int64)(unsafe.Add(a, uint32(a1)+24)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(a2)+16))
	*(*int64)(unsafe.Add(a, uint32(a1)+16)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(a2)+8))
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = mk
	ml = *(*int64)(unsafe.Add(a, uint32(a2)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = ml
	ef = 2
	a3 = G + (ec+ef)&ed<<(uint(ee)%32)
	mm = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(a3))) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(Q)+8))
	*(*int64)(unsafe.Add(a, uint32(a3)+8)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(Q)+16))
	*(*int64)(unsafe.Add(a, uint32(a3)+16)) = mo
	mp = *(*int64)(unsafe.Add(a, uint32(Q)+24))
	*(*int64)(unsafe.Add(a, uint32(a3)+24)) = mp
	bT = bS + ef
	if a0&-2 != bT {
		bS = bT
		Q = Q - -64
		goto cN
	}
	if a0&1 == 0 {
		goto t
	}
	bU = bT
	goto az
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = cR
	goto aB
bk:
	js = 1
	*(*uint8)(unsafe.Add(a, uint32(ej)+76)) = uint8(js)
	el = R
	goto bp
bl:
	mu = int64(*(*uint32)(unsafe.Add(a, uint32(ai)+4)))
	*(*int64)(unsafe.Add(a, uint32(A)+440)) = mu | 4294967296
	goto bm
bn:
	jB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(A)+400))
	m.StepsLeft = b - 1
	jD = Fn3132(m, jB, jC+240, v)
	a = m.M
	b = m.StepsLeft
	if jD == 0 {
		S = R
		goto d
	}
	goto bo
bq:
	ep = eo
	goto br
bs:
	x = c + 2992
	eq = *(*int32)(unsafe.Add(a, uint32(x)+372))
	if eq != 0 {
		goto cO
	}
cP:
	er = *(*int32)(unsafe.Add(a, uint32(x)+316))
	if er != c+3320 {
		goto cQ
	}
cR:
	es = *(*int32)(unsafe.Add(a, uint32(x)+256))
	if es != 4 {
		goto cS
	}
cT:
	et = *(*int32)(unsafe.Add(a, uint32(x)+240))
	if et != 4 {
		goto cU
	}
cV:
	eu = *(*int32)(unsafe.Add(a, uint32(x)+224))
	if eu != 4 {
		goto cW
	}
cX:
	ev = *(*int32)(unsafe.Add(a, uint32(x)+208))
	if ev != 16 {
		goto cY
	}
cZ:
	ew = *(*int32)(unsafe.Add(a, uint32(x)+192))
	if ew != 16 {
		goto c0
	}
c1:
	ex = *(*int32)(unsafe.Add(a, uint32(x)+96))
	if ex != c+3100 {
		goto c2
	}
c3:
	ey = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if ey != c+3020 {
		goto c4
	}
c5:
	goto bt
cO:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)+368))
	jO = *(*int32)(unsafe.Add(a, uint32(a7)+140))
	jP = *(*int32)(unsafe.Add(a, uint32(a7)+144))
	*(*int32)(unsafe.Add(a, uint32(jO+jP<<2))) = eq
	jQ = *(*int32)(unsafe.Add(a, uint32(a7)+144))
	*(*int32)(unsafe.Add(a, uint32(a7)+144)) = jQ + 1
	*(*int32)(unsafe.Add(a, uint32(x)+372)) = 0
	goto cP
cQ:
	m.StepsLeft = b - 1
	Fn1062(m, er)
	a = m.M
	b = m.StepsLeft
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn1062(m, es)
	a = m.M
	b = m.StepsLeft
	goto cT
cU:
	m.StepsLeft = b - 1
	Fn1062(m, et)
	a = m.M
	b = m.StepsLeft
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn1062(m, eu)
	a = m.M
	b = m.StepsLeft
	goto cX
cY:
	m.StepsLeft = b - 1
	Fn1062(m, ev)
	a = m.M
	b = m.StepsLeft
	goto cZ
c0:
	m.StepsLeft = b - 1
	Fn1062(m, ew)
	a = m.M
	b = m.StepsLeft
	goto c1
c2:
	m.StepsLeft = b - 1
	Fn1062(m, ex)
	a = m.M
	b = m.StepsLeft
	goto c3
c4:
	m.StepsLeft = b - 1
	Fn1062(m, ey)
	a = m.M
	b = m.StepsLeft
	goto c5
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(k)))
	eA = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = eA
	eB = *(*int32)(unsafe.Add(a, uint32(b0)))
	*(*int32)(unsafe.Add(a, uint32(b0))) = eA
	eC = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = eB
	if eC != 0 {
		goto c6
	}
	eD = eB
c7:
	if eD == 0 {
		goto c8
	}
c9:
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, b0)
	a = m.M
	b = m.StepsLeft
	jW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if jW != 0 {
		goto C
	}
	goto bu
c6:
	m.StepsLeft = b - 1
	Fn2133(m, eC)
	a = m.M
	b = m.StepsLeft
	jV = *(*int32)(unsafe.Add(a, uint32(k)))
	eD = jV
	goto c7
c8:
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 0
	goto c9
bv:
	al = c + 3020
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(al)))
	eE = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(b1)))
	*(*int32)(unsafe.Add(a, uint32(b1))) = eE
	eG = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(al))) = eF
	if eG != 0 {
		goto db
	}
	eH = eF
dc:
	if eH == 0 {
		goto dd
	}
de:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, b1)
	a = m.M
	b = m.StepsLeft
	jZ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if jZ != 0 {
		goto da
	}
	goto bw
db:
	m.StepsLeft = b - 1
	Fn2133(m, eG)
	a = m.M
	b = m.StepsLeft
	jY = *(*int32)(unsafe.Add(a, uint32(al)))
	eH = jY
	goto dc
dd:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	goto de
bx:
	am = c + 3028
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(am)))
	eI = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = eI
	eJ = *(*int32)(unsafe.Add(a, uint32(b2)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = eI
	eK = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = eJ
	if eK != 0 {
		goto dg
	}
	eL = eJ
dh:
	if eL == 0 {
		goto di
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, b2)
	a = m.M
	b = m.StepsLeft
	j2 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	if j2 != 0 {
		goto df
	}
	goto by
dg:
	m.StepsLeft = b - 1
	Fn2133(m, eK)
	a = m.M
	b = m.StepsLeft
	j1 = *(*int32)(unsafe.Add(a, uint32(am)))
	eL = j1
	goto dh
di:
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 0
	goto dj
bz:
	j3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bZ))), base.Ui32(int32(1))))
	goto bA
bB:
	j5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(int32(1))))
	goto bC
bD:
	m.StepsLeft = b - 1
	Fn2133(m, eP)
	a = m.M
	b = m.StepsLeft
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn2133(m, eQ)
	a = m.M
	b = m.StepsLeft
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn2133(m, eR)
	a = m.M
	b = m.StepsLeft
	goto bI
bJ:
	m.StepsLeft = b - 1
	ka = Fn2131(m, eS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ka)
	a = m.M
	b = m.StepsLeft
	goto bK
bL:
	eT = c - -64
	goto bM
bN:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+4)))
	if ke != 0 {
		goto dk
	}
dl:
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+17)))
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+3000)) = ki
	eU = l0 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+2992)) = eU
	eV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 2992
	*(*int32)(unsafe.Add(a, uint32(c)+2996)) = eV
	if kh|kg != 0 {
		goto dm
	}
	m.StepsLeft = b - 1
	Fn2504(m, l0, c+3000)
	a = m.M
	b = m.StepsLeft
	kj = *(*int32)(unsafe.Add(a, uint32(c)+2996))
	kk = *(*int32)(unsafe.Add(a, uint32(c)+2992))
	eW = kj
	eX = kk
dn:
	*(*int32)(unsafe.Add(a, uint32(eX))) = eW
	goto bO
dk:
	kf = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(q)+92)) = kf
	goto dl
dm:
	eW = eV
	eX = eU
	goto dn
do:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	ce = b7
	goto j
bP:
	if uint32(eZ) <= 2 {
		goto dp
	}
dq:
	*(*int32)(unsafe.Add(a, uint32(q)+56)) = 0
	goto bQ
dp:
	m.StepsLeft = b - 1
	kq = Fn5928(m, q+48)
	a = m.M
	b = m.StepsLeft
	goto dq
bR:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if 8 <= uint32(e1) {
		goto dr
	}
	m.StepsLeft = b - 1
	kr = Fn5928(m, q+8)
	a = m.M
	b = m.StepsLeft
ds:
	goto do
dr:
	if uint32(e1) < 11 {
		goto ds
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)))
	e2 = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(ao))) = e2
	e4 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = e3
	if e4 != 0 {
		goto dt
	}
	e5 = e3
du:
	if e5 == 0 {
		goto dv
	}
dw:
	kz = *(*int32)(unsafe.Add(a, uint32(h)+36))
	kA = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = kz + (ao - kA)
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, ao)
	a = m.M
	b = m.StepsLeft
	kB = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if kB != 0 {
		goto A
	}
	goto bc
dt:
	m.StepsLeft = b - 1
	Fn2133(m, e4)
	a = m.M
	b = m.StepsLeft
	ky = *(*int32)(unsafe.Add(a, uint32(h)))
	e5 = ky
	goto du
dv:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 0
	goto dw
bd:
	ap = h + 8
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	e6 = 0
	*(*int32)(unsafe.Add(a, uint32(ap))) = e6
	e7 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(aq))) = e6
	e8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = e7
	if e8 != 0 {
		goto dy
	}
	e9 = e7
dz:
	if e9 == 0 {
		goto dA
	}
dB:
	kE = *(*int32)(unsafe.Add(a, uint32(h)+36))
	kF = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = kE + (aq - kF)
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, aq)
	a = m.M
	b = m.StepsLeft
	kG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if kG != 0 {
		goto dx
	}
	goto be
dy:
	m.StepsLeft = b - 1
	Fn2133(m, e8)
	a = m.M
	b = m.StepsLeft
	kD = *(*int32)(unsafe.Add(a, uint32(ap)))
	e9 = kD
	goto dz
dA:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	goto dB
bf:
	ar = h + 16
dC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(ar))) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = fa
	fc = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*int32)(unsafe.Add(a, uint32(ar))) = fb
	if fc != 0 {
		goto dD
	}
	fd = fb
dE:
	if fd == 0 {
		goto dF
	}
dG:
	kJ = *(*int32)(unsafe.Add(a, uint32(h)+36))
	kK = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = kJ + (as - kK)
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, as)
	a = m.M
	b = m.StepsLeft
	kL = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if kL != 0 {
		goto dC
	}
	goto bg
dD:
	m.StepsLeft = b - 1
	Fn2133(m, fc)
	a = m.M
	b = m.StepsLeft
	kI = *(*int32)(unsafe.Add(a, uint32(ar)))
	fd = kI
	goto dE
dF:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = 0
	goto dG
l:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+2820))
	if fi != 4 {
		goto dH
	}
dI:
	fj = *(*int32)(unsafe.Add(a, uint32(c)+2972))
	if fj != 0 {
		goto dJ
	}
dK:
	Z = c + 2868
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+84)))
	if kY != 1 {
		goto L
	}
	D = *(*int32)(unsafe.Add(a, uint32(Z)+80))
	if D == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn3108(m, D+560)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3108(m, D+280)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3109(m, D)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, uint32(D)+140))
	if fk != D+152 {
		goto dL
	}
dM:
	fl = *(*int32)(unsafe.Add(a, uint32(D)))
	if fl != D+12 {
		goto dN
	}
dO:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
L:
	b8 = *(*int32)(unsafe.Add(a, uint32(Z)+60))
	fm = *(*int32)(unsafe.Add(a, uint32(Z)+64))
	if fm != 0 {
		goto dP
	}
	ca = b8
dQ:
	if ca != 52 {
		goto dR
	}
dS:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+56)))
	if k1 != 0 {
		goto dT
	}
dU:
	fU = 0
	goto u
dV:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto l
aY:
	if uint32(ff) <= 2 {
		goto dW
	}
dX:
	*(*int32)(unsafe.Add(a, uint32(s)+56)) = 0
	goto aZ
dW:
	m.StepsLeft = b - 1
	kU = Fn5928(m, s+48)
	a = m.M
	b = m.StepsLeft
	goto dX
a0:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if 8 <= uint32(fh) {
		goto dY
	}
	m.StepsLeft = b - 1
	kV = Fn5928(m, s+8)
	a = m.M
	b = m.StepsLeft
dZ:
	goto dV
dY:
	if uint32(fh) < 11 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	m.StepsLeft = b - 1
	Fn1062(m, fi)
	a = m.M
	b = m.StepsLeft
	goto dI
dJ:
	kX = *(*int32)(unsafe.Add(a, uint32(c)+2976))
	m.StepsLeft = b - 1
	Fn3111(m, c+2868, fj, kX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+2972)) = 0
	goto dK
dL:
	m.StepsLeft = b - 1
	Fn1062(m, fk)
	a = m.M
	b = m.StepsLeft
	goto dM
dN:
	m.StepsLeft = b - 1
	Fn1062(m, fl)
	a = m.M
	b = m.StepsLeft
	goto dO
dP:
	b9 = b8
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	kZ = Fn3110(m, b9)
	a = m.M
	b = m.StepsLeft
	fn = 52
	if uint32(kZ+fn) < uint32(b8+fm*52) {
		b9 = b9 + fn
		goto d0
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(Z)+60))
	ca = k0
	goto dQ
dR:
	m.StepsLeft = b - 1
	Fn1062(m, ca)
	a = m.M
	b = m.StepsLeft
	goto dS
dT:
	m.StepsLeft = b - 1
	k2 = Fn3110(m, c+2872)
	a = m.M
	b = m.StepsLeft
	goto dU
aP:
	m.StepsLeft = b - 1
	Fn2133(m, fr)
	a = m.M
	b = m.StepsLeft
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn2133(m, fs)
	a = m.M
	b = m.StepsLeft
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn2133(m, ft)
	a = m.M
	b = m.StepsLeft
	goto aU
aV:
	m.StepsLeft = b - 1
	k9 = Fn2131(m, fu)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, k9)
	a = m.M
	b = m.StepsLeft
	goto aW
aC:
	m.StepsLeft = b - 1
	Fn1062(m, fv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = 0
	goto aD
aE:
	m.StepsLeft = b - 1
	Fn1062(m, fw)
	a = m.M
	b = m.StepsLeft
	goto aF
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)))
	fx = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = fx
	fy = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int32)(unsafe.Add(a, uint32(au))) = fx
	fz = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = fy
	if fz != 0 {
		goto d1
	}
	fA = fy
d2:
	if fA == 0 {
		goto d3
	}
d4:
	li = *(*int32)(unsafe.Add(a, uint32(i)+36))
	lj = *(*int32)(unsafe.Add(a, uint32(au)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = li + (au - lj)
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, au)
	a = m.M
	b = m.StepsLeft
	lk = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if lk != 0 {
		goto w
	}
	goto aG
d1:
	m.StepsLeft = b - 1
	Fn2133(m, fz)
	a = m.M
	b = m.StepsLeft
	lh = *(*int32)(unsafe.Add(a, uint32(i)))
	fA = lh
	goto d2
d3:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 0
	goto d4
aH:
	av = i + 8
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(av))) = fB
	fC = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(aw))) = fB
	fD = *(*int32)(unsafe.Add(a, uint32(av)))
	*(*int32)(unsafe.Add(a, uint32(av))) = fC
	if fD != 0 {
		goto d6
	}
	fE = fC
d7:
	if fE == 0 {
		goto d8
	}
d9:
	ln = *(*int32)(unsafe.Add(a, uint32(i)+36))
	lo = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ln + (aw - lo)
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, aw)
	a = m.M
	b = m.StepsLeft
	lp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if lp != 0 {
		goto d5
	}
	goto aI
d6:
	m.StepsLeft = b - 1
	Fn2133(m, fD)
	a = m.M
	b = m.StepsLeft
	lm = *(*int32)(unsafe.Add(a, uint32(av)))
	fE = lm
	goto d7
d8:
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	goto d9
aJ:
	ax = i + 16
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = fF
	fG = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = fF
	fH = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ax))) = fG
	if fH != 0 {
		goto eb
	}
	fI = fG
ec:
	if fI == 0 {
		goto ed
	}
ee:
	ls = *(*int32)(unsafe.Add(a, uint32(i)+36))
	lt = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = ls + (ay - lt)
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, ay)
	a = m.M
	b = m.StepsLeft
	lu = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if lu != 0 {
		goto ea
	}
	goto aK
eb:
	m.StepsLeft = b - 1
	Fn2133(m, fH)
	a = m.M
	b = m.StepsLeft
	lr = *(*int32)(unsafe.Add(a, uint32(ax)))
	fI = lr
	goto ec
ed:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = 0
	goto ee
k:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+2820))
	if fN != 4 {
		goto ef
	}
eg:
	fO = *(*int32)(unsafe.Add(a, uint32(c)+2972))
	if fO != 0 {
		goto eh
	}
ei:
	aa = c + 2868
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+84)))
	if lH != 1 {
		goto M
	}
	E = *(*int32)(unsafe.Add(a, uint32(aa)+80))
	if E == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn3108(m, E+560)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3108(m, E+280)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3109(m, E)
	a = m.M
	b = m.StepsLeft
	fP = *(*int32)(unsafe.Add(a, uint32(E)+140))
	if fP != E+152 {
		goto ej
	}
ek:
	fQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if fQ != E+12 {
		goto el
	}
em:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
M:
	cf = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	fR = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	if fR != 0 {
		goto en
	}
	ch = cf
eo:
	if ch != 52 {
		goto ep
	}
eq:
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+56)))
	if lK != 0 {
		goto er
	}
es:
	lM = *(*int32)(unsafe.Add(a, uint32(c)+2988))
	if ce != 0 {
		goto et
	}
	fT = 0
eu:
	fU = fT
	goto u
ev:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto k
aL:
	if uint32(fK) <= 2 {
		goto ew
	}
ex:
	*(*int32)(unsafe.Add(a, uint32(t)+56)) = 0
	goto aM
ew:
	m.StepsLeft = b - 1
	lD = Fn5928(m, t+48)
	a = m.M
	b = m.StepsLeft
	goto ex
aN:
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if 8 <= uint32(fM) {
		goto ey
	}
	m.StepsLeft = b - 1
	lE = Fn5928(m, t+8)
	a = m.M
	b = m.StepsLeft
ez:
	goto ev
ey:
	if uint32(fM) < 11 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	m.StepsLeft = b - 1
	Fn1062(m, fN)
	a = m.M
	b = m.StepsLeft
	goto eg
eh:
	lG = *(*int32)(unsafe.Add(a, uint32(c)+2976))
	m.StepsLeft = b - 1
	Fn3111(m, c+2868, fO, lG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+2972)) = 0
	goto ei
ej:
	m.StepsLeft = b - 1
	Fn1062(m, fP)
	a = m.M
	b = m.StepsLeft
	goto ek
el:
	m.StepsLeft = b - 1
	Fn1062(m, fQ)
	a = m.M
	b = m.StepsLeft
	goto em
en:
	cg = cf
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	lI = Fn3110(m, cg)
	a = m.M
	b = m.StepsLeft
	fS = 52
	if uint32(lI+fS) < uint32(cf+fR*52) {
		cg = cg + fS
		goto eA
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	ch = lJ
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn1062(m, ch)
	a = m.M
	b = m.StepsLeft
	goto eq
er:
	m.StepsLeft = b - 1
	lL = Fn3110(m, c+2872)
	a = m.M
	b = m.StepsLeft
	goto es
et:
	fT = lM
	goto eu
}
func Fn3880(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, e, B, Y, Z, O, aa, dX, br, P, dY, dZ, ab, d0, d1, d2 int32
	var bs, at, d3, bt, d4, d5, bu, bv, d6, bw, d7, bx, d8, by, bz, bA int32
	var bB, bC, au, bD, f, av, r, aw, ax, ay, bE, d9, C, ea, eb, ec int32
	var ed, ee, ef, eg, eh, bF, az, aA, ei, ej, ek, aB, bG, bH, bI, el int32
	var em, en, eo, ac, s, bJ, aC, bK, bL, aD, bM, bN, ep, bO, eq, er int32
	var es, bP, aE, aF, aG, aH, ad, bQ, bR, bS, bT, t, aI, g, aJ, aK int32
	var aL, bU, et, D, eu, ev, ew, ex, ey, ez, eA, eB, bV, bW, bX, eC int32
	var eD, eE, bY, bZ, b0, eF, eG, eH, eI, q, b1, b2, eJ, eK, E, eL int32
	var eM, b3, b4, b5, b6, b7, b8, b9, ca, aM, F, cb, cc, aN, G, cd int32
	var eN, eO, eP, aO, eQ, aP, eR, ce, cf, ae, cg, eS, w, ch, eT, eU int32
	var Q, eV, eW, eX, eY, eZ, x, aQ, k, aR, aS, aT, e0, ci, e1, e2 int32
	var e3, cj, e4, ck, e5, cl, cm, aU, H, cn, e6, e7, e8, aV, e9, aW int32
	var fa, co, cp, af, cq, fb, fc, fd, fe, cr, cs, ff, z, I, ct, cu int32
	var R, fg, cv, aX, aY, v, cw, cx, cy, cz, J, cA, cB, fh, fi, fj int32
	var aZ, fk, a0, fl, cC, cD, a1, d, fm, cE, fn, fo, fp, cF, fq, cG int32
	var fr, ag, cH, fs, cI, cJ, ft, a2, fu, cK, cL, fv, ah, cM, fw, cN int32
	var fx, cO, cP, cQ, cR, fy, cS, a3, fz, cT, fA, fB, S, fC, fD, fE int32
	var fF, fG, l, a4, y, a5, a6, a7, fH, cU, fI, fJ, fK, cV, fL, cW int32
	var fM, cX, cY, a8, fN, fO, fP, fQ, cZ, c0, c1, c2, h, a9, c3, c4 int32
	var c5, fR, fS, ba, fT, fU, c6, fV, fW, fX, fY, c7, fZ, c8, f0, c9 int32
	var da, db, T, dc, f1, f2, f3, bb, f4, f5, A, f6, f7, f8, f9, ga int32
	var gb, ai, dd, gc, gd, U, bc, ge, gf, gg, aj, gh, de, gi, gj, K int32
	var ak, gk, gl, df, gm, bd, i, n, gn, gp, be, gq, gr, dg, gs, gt int32
	var gu, gv, dh, gw, di, gx, dj, dk, gy, bf, gz, gA, al, gB, gC, dl int32
	var gD, am, an, gE, gF, dm, gG, dn, u, bg, gH, do, gI, bh, gJ, dp int32
	var dq, gK, bi, dr, gL, ds, gM, dt, du, dv, dw, dx, dy, L, bj, gN int32
	var gO, gP, gQ, bk, dz, gR, bl, bm, gS, gT, V, ao, gU, gV, dA, gW int32
	var W, dB, gX, gY, dC, gZ, X, j, o, g0, g1, bn, g2, g3, dD, g4 int32
	var g5, g6, g7, dE, g8, dF, g9, dG, dH, ha, bo, hb, hc, ap, hd, he int32
	var dI, hf, aq, ar, hg, hh, dJ, hi, dK, p, N, hj, dL, hk, bp, hl int32
	var dM, dN, hm, bq, dO, hn, dP, ho, dQ, dR, dS, dT, dU, dV, hp, dW int32
	var hq, as, hr int32
	var hs, ht, hu, hv int64
	_, _, _ = eR, fa, fl
	c = l0
	e = l1
	B = l2
	Y = l3
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = e - c
	O = base.I32_div_s(Z, int32(20))
	switch O {
	case 0, 1:
		goto b
	case 2:
		goto t
	case 3:
		goto u
	case 4:
		goto v
	case 5:
		goto w
	default:
	}
	if Z <= 479 {
		goto x
	}
	if B == 0 {
		goto y
	}
	c1 = 20
	c2 = e - c1
	h = c + int32(uint32(O)>>1)*c1
	if 2561 <= uint32(Z) {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3971(m, h, c, c2)
	a = m.M
	b = m.StepsLeft
A:
	db = 1
	T = B - db
	dc = Y & db
	if dc != 0 {
		goto B
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(c-8)))
	if f3 == 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bb == 0 {
		goto a
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(c-12)))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)))
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if uint32(f5) < uint32(f6) {
		L = A
		bj = bb
		goto h
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f8 = base.B2i32(A == 4)
	if f8 == 0 {
		goto C
	}
D:
	f9 = *(*int32)(unsafe.Add(a, uint32(e-8)))
	if f9 == 0 {
		goto a
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(c)))
	ai = *(*int32)(unsafe.Add(a, uint32(A)))
	dd = e - 12
	gc = *(*int32)(unsafe.Add(a, uint32(dd)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if uint32(gd) <= uint32(ai) {
		goto E
	}
	aj = c
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gh = *(*int32)(unsafe.Add(a, uint32(aj+32)))
	if gh == 0 {
		goto a
	}
	de = aj + 20
	gi = *(*int32)(unsafe.Add(a, uint32(aj+28)))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)))
	if uint32(gj) <= uint32(ai) {
		aj = de
		goto F
	}
	K = de
i:
	if uint32(K) < uint32(e) {
		goto G
	}
	bd = e
H:
	if uint32(K) < uint32(bd) {
		goto I
	}
	u = K
J:
	bg = u - 20
	if c == bg {
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(bg)))
	*(*int32)(unsafe.Add(a, uint32(c))) = gH
	do = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if do != 4 {
		goto K
	}
L:
	gI = *(*int32)(unsafe.Add(a, uint32(u-16)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gI
	bh = u - 8
	gJ = *(*int32)(unsafe.Add(a, uint32(bh)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gJ
	dp = 4
	dq = u - dp
	gK = *(*int32)(unsafe.Add(a, uint32(dq)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gK
	bi = u - 12
	dr = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dr == dp {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dr
	dt = 0
	*(*int32)(unsafe.Add(a, uint32(dq))) = dt
	*(*int32)(unsafe.Add(a, uint32(bi))) = 4
	*(*int32)(unsafe.Add(a, uint32(bh))) = dt
e:
	*(*int32)(unsafe.Add(a, uint32(bg))) = gb
	du = u - 12
	dv = *(*int32)(unsafe.Add(a, uint32(du)))
	if dv != 4 {
		goto N
	}
O:
	dw = 4
	*(*int32)(unsafe.Add(a, uint32(u-dw))) = f7
	*(*int32)(unsafe.Add(a, uint32(u-8))) = bb
	*(*int32)(unsafe.Add(a, uint32(u-16))) = ga
	if A == 4 {
		goto P
	}
	dx = A
Q:
	*(*int32)(unsafe.Add(a, uint32(du))) = dx
	c = u
	B = T
	Y = 0
	goto d
a:
	dW = 0
	hq = m.G0
	as = hq - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = dW
	*(*int32)(unsafe.Add(a, uint32(as))) = dW
	m.StepsLeft = b - 1
	hr = Fn10873(m, 8584077, as)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = hr
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b
	return
b:
	goto R
h:
	gN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gO = base.B2i32(L == 4)
	if gO == 0 {
		goto S
	}
T:
	if bj != 0 {
		goto U
	}
	goto a
u:
	dy = 20
	m.StepsLeft = b - 1
	Fn3971(m, c, c+dy, e-dy)
	a = m.M
	b = m.StepsLeft
	goto b
w:
	bC = 20
	m.StepsLeft = b - 1
	Fn3970(m, c, c+bC, c+40, c+60, e-bC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
v:
	bB = 20
	m.StepsLeft = b - 1
	Fn3969(m, c, c+bB, c+40, e-bB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
t:
	aa = e - 8
	dX = *(*int32)(unsafe.Add(a, uint32(aa)))
	if dX == 0 {
		goto a
	}
	br = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if br == 0 {
		goto a
	}
	P = e - 12
	dY = *(*int32)(unsafe.Add(a, uint32(P)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if uint32(d0) <= uint32(dZ) {
		goto b
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ab != 4 {
		goto V
	}
W:
	d2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(c)))
	at = e - 20
	d3 = *(*int32)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(c))) = d3
	bt = e - 16
	d4 = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = d4
	d5 = *(*int32)(unsafe.Add(a, uint32(aa)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d5
	bu = 4
	bv = e - bu
	d6 = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = d6
	bw = *(*int32)(unsafe.Add(a, uint32(P)))
	if bw != bu {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	d7 = *(*int32)(unsafe.Add(a, uint32(aa)))
	bx = d7 << 2
	if bx != 0 {
		goto Y
	}
Z:
	*(*int32)(unsafe.Add(a, uint32(at))) = bs
	by = *(*int32)(unsafe.Add(a, uint32(P)))
	if by == 4 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, by)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(aa))) = br
	*(*int32)(unsafe.Add(a, uint32(bt))) = d2
	*(*int32)(unsafe.Add(a, uint32(bv))) = d1
	bz = 4
	if ab == bz {
		goto aa
	}
	bA = ab
ab:
	*(*int32)(unsafe.Add(a, uint32(P))) = bA
	m.StepsLeft = b
	return
V:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bw
	*(*int32)(unsafe.Add(a, uint32(at))) = bs
	goto j
Y:
	d8 = *(*int32)(unsafe.Add(a, uint32(P)))
	base.MemoryCopy(m, int32(4), d8, bx)
	goto Z
aa:
	bA = bz
	goto ab
x:
	au = c + 20
	bD = base.B2i32(e == c) | base.B2i32(au == e)
	if Y&1 != 0 {
		goto ac
	}
	if bD != 0 {
		goto b
	}
	aI = au
	aJ = c
	aL = c - 32
	t = aI
	g = aJ
	aK = aL
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if bU == 0 {
		goto a
	}
	et = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if et == 0 {
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(g)+28))
	eu = *(*int32)(unsafe.Add(a, uint32(D)))
	ev = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if uint32(eu) < uint32(ew) {
		goto ae
	}
af:
	b9 = 20
	ca = t + b9
	if ca != e {
		aI = ca
		aJ = t
		aL = aK + b9
		t = aI
		g = aJ
		aK = aL
		goto ad
	}
	goto b
ac:
	if bD != 0 {
		goto b
	}
	av = c
	aw = au
	ay = 0
	f = av
	r = aw
	ax = ay
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if bE == 0 {
		goto a
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if d9 == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(f)+28))
	ea = *(*int32)(unsafe.Add(a, uint32(C)))
	eb = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)))
	if uint32(ea) < uint32(ec) {
		goto ah
	}
ai:
	bS = 20
	bT = r + bS
	if bT != e {
		av = r
		aw = bT
		ay = ax + bS
		f = av
		r = aw
		ax = ay
		goto ag
	}
	goto b
ah:
	ed = *(*int32)(unsafe.Add(a, uint32(f)+36))
	ee = *(*int32)(unsafe.Add(a, uint32(r)))
	ef = base.B2i32(C == 4)
	if ef == 0 {
		goto aj
	}
ak:
	eg = *(*int32)(unsafe.Add(a, uint32(f)+24))
	eh = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(r))) = eh
	bF = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if bF != 4 {
		goto al
	}
am:
	az = f + 12
	aA = f + 8
	ei = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = ei
	ej = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = ej
	ek = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = ek
	aB = f + 16
	bG = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if bG != 4 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = 4
ao:
	bI = f + 4
	if f == c {
		goto ap
	}
	el = *(*int32)(unsafe.Add(a, uint32(f-8)))
	if el == 0 {
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(C)))
	en = *(*int32)(unsafe.Add(a, uint32(f-12)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)))
	if uint32(eo) <= uint32(em) {
		aE = az
		aF = f
		aG = bI
		aH = aB
		ad = aA
		goto k
	}
	ac = ax
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = ac + c
	hs = *(*int64)(unsafe.Add(a, uint32(s-20)))
	*(*int64)(unsafe.Add(a, uint32(s))) = hs
	bJ = 12
	aC = s - 8
	ht = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(s+bJ))) = ht
	bK = 4
	bL = s - bK
	aD = s - bJ
	bM = *(*int32)(unsafe.Add(a, uint32(aD)))
	if bM == bK {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 4
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(bL))) = bN
	*(*int32)(unsafe.Add(a, uint32(aC))) = bN
	*(*int32)(unsafe.Add(a, uint32(s+8))) = bM
as:
	if ac == 20 {
		bP = c
		goto at
	}
	ep = *(*int32)(unsafe.Add(a, uint32(s-28)))
	if ep == 0 {
		goto a
	}
	bO = ac - 20
	eq = *(*int32)(unsafe.Add(a, uint32(C)))
	er = *(*int32)(unsafe.Add(a, uint32(s-32)))
	es = *(*int32)(unsafe.Add(a, uint32(er)))
	if uint32(eq) < uint32(es) {
		ac = bO
		goto aq
	}
	bP = bO + c
at:
	aE = aC
	aF = bP
	aG = s - 16
	aH = bL
	ad = aD
k:
	*(*int32)(unsafe.Add(a, uint32(aF))) = ee
	bQ = *(*int32)(unsafe.Add(a, uint32(ad)))
	if bQ != 4 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(aE))) = bE
	*(*int32)(unsafe.Add(a, uint32(aG))) = eg
	*(*int32)(unsafe.Add(a, uint32(aH))) = ed
	if C == 4 {
		goto aw
	}
	bR = C
ax:
	*(*int32)(unsafe.Add(a, uint32(ad))) = bR
	goto ai
aj:
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = 4
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1062(m, bF)
	a = m.M
	b = m.StepsLeft
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = bG
	*(*int32)(unsafe.Add(a, uint32(aA))) = 4
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(aB))) = bH
	*(*int32)(unsafe.Add(a, uint32(az))) = bH
	goto ao
ap:
	aE = az
	aF = c
	aG = bI
	aH = aB
	ad = aA
	goto k
ar:
	*(*int32)(unsafe.Add(a, uint32(s+8))) = 4
	goto as
au:
	m.StepsLeft = b - 1
	Fn1062(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto av
aw:
	bR = 4
	goto ax
ae:
	ex = *(*int32)(unsafe.Add(a, uint32(g)+36))
	ey = *(*int32)(unsafe.Add(a, uint32(t)))
	ez = base.B2i32(D == 4)
	if ez == 0 {
		goto ay
	}
az:
	eA = *(*int32)(unsafe.Add(a, uint32(g)+24))
	eB = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(t))) = eB
	bV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bV != 4 {
		goto aA
	}
aB:
	bW = g + 12
	bX = g + 8
	eC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = eC
	eD = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = eD
	eE = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = eE
	bY = g + 16
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bZ != 4 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = 4
aD:
	eF = *(*int32)(unsafe.Add(a, uint32(g-8)))
	if eF == 0 {
		goto a
	}
	eG = *(*int32)(unsafe.Add(a, uint32(D)))
	eH = *(*int32)(unsafe.Add(a, uint32(g-12)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	if uint32(eI) <= uint32(eG) {
		goto aE
	}
	q = aK
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = *(*int64)(unsafe.Add(a, uint32(q+12)))
	*(*int64)(unsafe.Add(a, uint32(q+32))) = hu
	hv = *(*int64)(unsafe.Add(a, uint32(q+24)))
	*(*int64)(unsafe.Add(a, uint32(q+44))) = hv
	b1 = q + 20
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if b2 == 4 {
		goto aG
	}
	*(*int32)(unsafe.Add(a, uint32(q+28))) = 0
	*(*int32)(unsafe.Add(a, uint32(q+40))) = b2
	*(*int64)(unsafe.Add(a, uint32(b1))) = 4
aH:
	eJ = *(*int32)(unsafe.Add(a, uint32(q+4)))
	if eJ == 0 {
		goto a
	}
	eK = *(*int32)(unsafe.Add(a, uint32(q)))
	E = q - 20
	eL = *(*int32)(unsafe.Add(a, uint32(D)))
	eM = *(*int32)(unsafe.Add(a, uint32(eK)))
	if uint32(eL) < uint32(eM) {
		q = E
		goto aF
	}
	b3 = E + 36
	b4 = E + 40
	b5 = E + 44
	b6 = E + 32
	b7 = E + 48
aI:
	*(*int32)(unsafe.Add(a, uint32(b3))) = eA
	*(*int32)(unsafe.Add(a, uint32(b6))) = ey
	*(*int32)(unsafe.Add(a, uint32(b5))) = bU
	*(*int32)(unsafe.Add(a, uint32(b7))) = ex
	if D == 4 {
		goto aJ
	}
	b8 = D
aK:
	*(*int32)(unsafe.Add(a, uint32(b4))) = b8
	goto af
ay:
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 4
	goto az
aA:
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(bX))) = 4
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(bY))) = b0
	*(*int32)(unsafe.Add(a, uint32(bW))) = b0
	goto aD
aE:
	b3 = g + 4
	b4 = bX
	b5 = bW
	b6 = g
	b7 = bY
	goto aI
aG:
	*(*int32)(unsafe.Add(a, uint32(q+40))) = 4
	goto aH
aJ:
	b8 = 4
	goto aK
y:
	if e == c {
		goto b
	}
	aM = int32(uint32(O-2) >> 1)
	F = aM
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM < F {
		goto l
	}
	cb = 1
	cc = F << (uint(cb) % 32)
	aN = cc | cb
	G = c + aN*20
	cd = cc + 2
	if cd < O {
		goto aM
	}
	ae = G
	cg = aN
aN:
	eS = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if eS == 0 {
		goto a
	}
	w = c + F*20
	ch = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if ch == 0 {
		goto a
	}
	eT = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)))
	Q = *(*int32)(unsafe.Add(a, uint32(w)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(eU) < uint32(eV) {
		goto l
	}
	eW = *(*int32)(unsafe.Add(a, uint32(w)+16))
	eX = base.B2i32(Q == 4)
	if eX == 0 {
		goto aO
	}
aP:
	eY = *(*int32)(unsafe.Add(a, uint32(w)+4))
	eZ = *(*int32)(unsafe.Add(a, uint32(w)))
	aQ = w
	aR = ae
	aT = cg
	x = aQ
	k = aR
	aS = aT
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(x))) = e0
	ci = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if ci != 4 {
		goto aR
	}
aS:
	e1 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = e2
	e3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = e3
	cj = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cj == 4 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = cj
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 4
m:
	if aS <= aM {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(k))) = eZ
	cr = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if cr != 4 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = eW
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = eY
	if Q == 4 {
		goto aY
	}
	cs = Q
aZ:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = cs
l:
	if F != 0 {
		F = F - 1
		goto aL
	}
	ff = base.I32_div_u_s(Z, int32(20))
	z = e
	I = ff
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I < 2 {
		goto c
	}
	ct = *(*int32)(unsafe.Add(a, uint32(c)+16))
	cu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fg = base.B2i32(R == 4)
	if fg == 0 {
		goto a1
	}
a2:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aX = *(*int32)(unsafe.Add(a, uint32(c)))
	aY = 0
	v = c
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = 1
	cx = aY << (uint(cw) % 32)
	cy = cx | cw
	cz = 20
	J = v + aY*cz
	cA = J + cz
	cB = cx + 2
	if I <= cB {
		goto a4
	}
	fh = *(*int32)(unsafe.Add(a, uint32(J+32)))
	if fh == 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(J+52)))
	if fi == 0 {
		goto a
	}
	fj = *(*int32)(unsafe.Add(a, uint32(J+28)))
	aZ = *(*int32)(unsafe.Add(a, uint32(fj)))
	fk = *(*int32)(unsafe.Add(a, uint32(J+48)))
	a0 = *(*int32)(unsafe.Add(a, uint32(fk)))
	fl = base.B2i32(uint32(aZ) < uint32(a0))
	if uint32(aZ) < uint32(a0) {
		goto a5
	}
	cC = cy
a6:
	if uint32(aZ) < uint32(a0) {
		goto a7
	}
	cD = cA
a8:
	a1 = cC
	d = cD
a9:
	fm = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(v))) = fm
	cE = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if cE != 4 {
		goto ba
	}
bb:
	fn = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = fp
	cF = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cF == 4 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = cF
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4
n:
	if a1 <= int32(uint32(I-2)>>1) {
		aY = a1
		v = d
		goto a3
	}
	ag = z - 20
	if ag == d {
		goto bd
	}
	fs = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(d))) = fs
	cI = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cI != 4 {
		goto be
	}
bf:
	cJ = z - 16
	ft = *(*int32)(unsafe.Add(a, uint32(cJ)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ft
	a2 = z - 8
	fu = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = fu
	cK = 4
	cL = z - cK
	fv = *(*int32)(unsafe.Add(a, uint32(cL)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fv
	ah = z - 12
	cM = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cM != cK {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	cN = fw << 2
	if cN != 0 {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(ag))) = aX
	cO = *(*int32)(unsafe.Add(a, uint32(ah)))
	if cO == 4 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, cO)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(a2))) = cu
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cv
	*(*int32)(unsafe.Add(a, uint32(cL))) = ct
	if R == 4 {
		goto bj
	}
	cP = R
bk:
	*(*int32)(unsafe.Add(a, uint32(ah))) = cP
	cQ = d - c + 20
	if cQ < 21 {
		goto c
	}
	cR = 20
	fy = base.I32_div_u_s(cQ, cR)
	cS = int32(uint32(fy-2) >> 1)
	a3 = c + cS*cR
	fz = *(*int32)(unsafe.Add(a, uint32(a3)+12))
	if fz == 0 {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cT == 0 {
		goto a
	}
	fA = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(fA)))
	S = *(*int32)(unsafe.Add(a, uint32(d)+8))
	fC = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(fC) <= uint32(fB) {
		goto c
	}
	fD = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fE = base.B2i32(S == 4)
	if fE == 0 {
		goto bl
	}
bm:
	fF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(d)))
	a4 = a3
	a5 = d
	a7 = cS
	l = a4
	y = a5
	a6 = a7
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(y))) = fH
	cU = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if cU != 4 {
		goto bo
	}
bp:
	fI = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fJ
	fK = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = fK
	cV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cV == 4 {
		goto bq
	}
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = cV
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = 4
p:
	if a6 != 0 {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(l))) = fG
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if cZ != 4 {
		goto bt
	}
bu:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = fD
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = fF
	if S == 4 {
		goto bv
	}
	c0 = S
bw:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = c0
c:
	if 2 < uint32(I) {
		z = z - 20
		I = I - 1
		goto a0
	}
	goto b
aM:
	eN = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if eN == 0 {
		goto a
	}
	eO = *(*int32)(unsafe.Add(a, uint32(G)+32))
	if eO == 0 {
		goto a
	}
	eP = *(*int32)(unsafe.Add(a, uint32(G)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(eP)))
	eQ = *(*int32)(unsafe.Add(a, uint32(G)+28))
	aP = *(*int32)(unsafe.Add(a, uint32(eQ)))
	eR = base.B2i32(uint32(aO) < uint32(aP))
	if uint32(aO) < uint32(aP) {
		goto bx
	}
	ce = aN
by:
	if uint32(aO) < uint32(aP) {
		goto bz
	}
	cf = 0
bA:
	ae = G + cf
	cg = ce
	goto aN
bx:
	ce = cd
	goto by
bz:
	cf = 20
	goto bA
aO:
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = 4
	goto aP
aR:
	m.StepsLeft = b - 1
	Fn1062(m, ci)
	a = m.M
	b = m.StepsLeft
	goto aS
aT:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 4
	e4 = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ck = e4 << 2
	if ck == 0 {
		goto m
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	base.MemoryCopy(m, int32(4), e5, ck)
	goto m
aU:
	cl = 1
	cm = aS << (uint(cl) % 32)
	aU = cm | cl
	H = c + aU*20
	cn = cm + 2
	if cn < O {
		goto bB
	}
	af = H
	cq = aU
bC:
	fb = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if fb == 0 {
		goto a
	}
	fc = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(fc)))
	fe = *(*int32)(unsafe.Add(a, uint32(Q)))
	if uint32(fe) <= uint32(fd) {
		aQ = k
		aR = af
		aT = cq
		x = aQ
		k = aR
		aS = aT
		goto aQ
	}
	goto aV
bB:
	e6 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if e6 == 0 {
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(H)+32))
	if e7 == 0 {
		goto a
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(e8)))
	e9 = *(*int32)(unsafe.Add(a, uint32(H)+28))
	aW = *(*int32)(unsafe.Add(a, uint32(e9)))
	fa = base.B2i32(uint32(aV) < uint32(aW))
	if uint32(aV) < uint32(aW) {
		goto bD
	}
	co = aU
bE:
	if uint32(aV) < uint32(aW) {
		goto bF
	}
	cp = 0
bG:
	af = H + cp
	cq = co
	goto bC
bD:
	co = cn
	goto bE
bF:
	cp = 20
	goto bG
aW:
	m.StepsLeft = b - 1
	Fn1062(m, cr)
	a = m.M
	b = m.StepsLeft
	goto aX
aY:
	cs = 4
	goto aZ
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
	goto a2
a4:
	a1 = cy
	d = cA
	goto a9
a5:
	cC = cB
	goto a6
a7:
	cD = J + 40
	goto a8
ba:
	m.StepsLeft = b - 1
	Fn1062(m, cE)
	a = m.M
	b = m.StepsLeft
	goto bb
bc:
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = 4
	fq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cG = fq << 2
	if cG == 0 {
		goto n
	}
	fr = *(*int32)(unsafe.Add(a, uint32(d)+8))
	base.MemoryCopy(m, int32(4), fr, cG)
	goto n
bd:
	*(*int32)(unsafe.Add(a, uint32(d))) = aX
	cH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cH != 4 {
		goto bH
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ct
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cu
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = cv
	if R == 4 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = R
	goto c
bH:
	m.StepsLeft = b - 1
	Fn1062(m, cH)
	a = m.M
	b = m.StepsLeft
	goto bI
bJ:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4
	goto c
be:
	m.StepsLeft = b - 1
	Fn1062(m, cI)
	a = m.M
	b = m.StepsLeft
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cM
	*(*int32)(unsafe.Add(a, uint32(ag))) = aX
	goto o
bh:
	fx = *(*int32)(unsafe.Add(a, uint32(ah)))
	base.MemoryCopy(m, int32(4), fx, cN)
	goto bi
bj:
	cP = 4
	goto bk
bl:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 4
	goto bm
bo:
	m.StepsLeft = b - 1
	Fn1062(m, cU)
	a = m.M
	b = m.StepsLeft
	goto bp
bq:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 4
	fL = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cW = fL << 2
	if cW == 0 {
		goto p
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l)+8))
	base.MemoryCopy(m, int32(4), fM, cW)
	goto p
br:
	cX = 1
	cY = int32(uint32(a6-cX) >> (uint(cX) % 32))
	a8 = c + cY*20
	fN = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	if fN == 0 {
		goto a
	}
	fO = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(fP) < uint32(fQ) {
		a4 = a8
		a5 = l
		a7 = cY
		l = a4
		y = a5
		a6 = a7
		goto bn
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn1062(m, cZ)
	a = m.M
	b = m.StepsLeft
	goto bu
bv:
	c0 = 4
	goto bw
z:
	m.StepsLeft = b - 1
	Fn3971(m, c, h, c2)
	a = m.M
	b = m.StepsLeft
	a9 = 20
	c3 = h - a9
	c4 = 40
	m.StepsLeft = b - 1
	Fn3971(m, c+a9, c3, e-c4)
	a = m.M
	b = m.StepsLeft
	c5 = h + a9
	m.StepsLeft = b - 1
	Fn3971(m, c+c4, c5, e-60)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3971(m, c3, h, c5)
	a = m.M
	b = m.StepsLeft
	fR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ba = *(*int32)(unsafe.Add(a, uint32(c)+8))
	fT = base.B2i32(ba == 4)
	if fT == 0 {
		goto bK
	}
bL:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c6 = *(*int32)(unsafe.Add(a, uint32(c)))
	fV = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(c))) = fV
	fW = *(*int32)(unsafe.Add(a, uint32(h)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fX
	fY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fY
	c7 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c7 != 4 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	fZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	c8 = fZ << 2
	if c8 != 0 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(h))) = c6
	c9 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if c9 == 4 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, c9)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fR
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = fS
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = fU
	if ba == 4 {
		goto bP
	}
	da = ba
bQ:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = da
	goto A
bK:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
	goto bL
bM:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(h))) = c6
	goto q
bN:
	f0 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	base.MemoryCopy(m, int32(4), f0, c8)
	goto bO
bP:
	da = 4
	goto bQ
B:
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	L = f1
	bj = f2
	goto h
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
	goto D
E:
	U = c + 32
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bc = U - 12
	if uint32(e) <= uint32(bc) {
		K = bc
		goto i
	}
	ge = *(*int32)(unsafe.Add(a, uint32(U)))
	if ge == 0 {
		goto a
	}
	gf = *(*int32)(unsafe.Add(a, uint32(U-4)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	if uint32(gg) <= uint32(ai) {
		U = U + 20
		goto bR
	}
	K = bc
	goto i
G:
	ak = dd
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	if gk == 0 {
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(ak)))
	df = ak - 20
	gm = *(*int32)(unsafe.Add(a, uint32(gl)))
	if uint32(ai) < uint32(gm) {
		ak = df
		goto bS
	}
	bd = df + 12
	goto H
I:
	i = K
	n = bd
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	gp = *(*int32)(unsafe.Add(a, uint32(i)+12))
	be = *(*int32)(unsafe.Add(a, uint32(i)+8))
	gq = base.B2i32(be == 4)
	if gq == 0 {
		goto bU
	}
bV:
	gr = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dg = *(*int32)(unsafe.Add(a, uint32(i)))
	gs = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(i))) = gs
	gt = *(*int32)(unsafe.Add(a, uint32(n)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = gt
	gu = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = gu
	gv = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = gv
	dh = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dh != 4 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 4
	gw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	di = gw << 2
	if di != 0 {
		goto bX
	}
bY:
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	dj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dj == 4 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, dj)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = gn
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = gp
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = gr
	if be == 4 {
		goto bZ
	}
	dk = be
b0:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dk
	gy = *(*int32)(unsafe.Add(a, uint32(i)+32))
	if gy == 0 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(A)))
	gz = *(*int32)(unsafe.Add(a, uint32(i)+28))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	if uint32(bf) < uint32(gA) {
		goto b1
	}
	al = i + 48
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = *(*int32)(unsafe.Add(a, uint32(al+4)))
	if gB == 0 {
		goto a
	}
	gC = *(*int32)(unsafe.Add(a, uint32(al)))
	dl = al + 20
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	if uint32(gD) <= uint32(bf) {
		al = dl
		goto b2
	}
	am = dl - 28
b3:
	an = n - 12
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gE = *(*int32)(unsafe.Add(a, uint32(an+4)))
	if gE == 0 {
		goto a
	}
	gF = *(*int32)(unsafe.Add(a, uint32(an)))
	dm = an - 20
	gG = *(*int32)(unsafe.Add(a, uint32(gF)))
	if uint32(bf) < uint32(gG) {
		an = dm
		goto b4
	}
	dn = dm + 12
	if uint32(am) < uint32(dn) {
		i = am
		n = dn
		goto bT
	}
	u = am
	goto J
bU:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = 4
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dh
	*(*int32)(unsafe.Add(a, uint32(n))) = dg
	goto r
bX:
	gx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	base.MemoryCopy(m, int32(4), gx, di)
	goto bY
bZ:
	dk = 4
	goto b0
b1:
	am = i + 20
	goto b3
K:
	m.StepsLeft = b - 1
	Fn1062(m, do)
	a = m.M
	b = m.StepsLeft
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	gL = *(*int32)(unsafe.Add(a, uint32(bh)))
	ds = gL << 2
	if ds == 0 {
		goto e
	}
	gM = *(*int32)(unsafe.Add(a, uint32(bi)))
	base.MemoryCopy(m, int32(4), gM, ds)
	goto e
N:
	m.StepsLeft = b - 1
	Fn1062(m, dv)
	a = m.M
	b = m.StepsLeft
	goto O
P:
	dx = dw
	goto Q
S:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 4
	goto T
f:
	if uint32(V) < uint32(X) {
		goto b5
	}
	p = V
b6:
	N = p - 20
	if c == N {
		goto g
	}
	hj = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(c))) = hj
	dL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if dL != 4 {
		goto b7
	}
b8:
	hk = *(*int32)(unsafe.Add(a, uint32(p-16)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = hk
	bp = p - 8
	hl = *(*int32)(unsafe.Add(a, uint32(bp)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = hl
	dM = 4
	dN = p - dM
	hm = *(*int32)(unsafe.Add(a, uint32(dN)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hm
	bq = p - 12
	dO = *(*int32)(unsafe.Add(a, uint32(bq)))
	if dO == dM {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = dO
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(dN))) = dQ
	*(*int32)(unsafe.Add(a, uint32(bq))) = 4
	*(*int32)(unsafe.Add(a, uint32(bp))) = dQ
g:
	*(*int32)(unsafe.Add(a, uint32(N))) = gQ
	dR = p - 12
	dS = *(*int32)(unsafe.Add(a, uint32(dR)))
	if dS != 4 {
		goto ca
	}
cb:
	dT = 4
	*(*int32)(unsafe.Add(a, uint32(p-dT))) = gN
	*(*int32)(unsafe.Add(a, uint32(p-8))) = bj
	*(*int32)(unsafe.Add(a, uint32(p-16))) = gP
	if L == 4 {
		goto cc
	}
	dU = L
cd:
	*(*int32)(unsafe.Add(a, uint32(dR))) = dU
	if uint32(X) <= uint32(V) {
		goto ce
	}
cf:
	m.StepsLeft = b - 1
	Fn3880(m, c, N, T, dc)
	a = m.M
	b = m.StepsLeft
	c = p
	B = T
	Y = 0
	goto d
cg:
	W = e - 12
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = W + 12
	if uint32(dB) <= uint32(V) {
		X = dB
		goto f
	}
	gX = *(*int32)(unsafe.Add(a, uint32(W+4)))
	if gX == 0 {
		goto a
	}
	gY = *(*int32)(unsafe.Add(a, uint32(W)))
	dC = W - 20
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	if uint32(bm) <= uint32(gZ) {
		W = dC
		goto ch
	}
	X = dC + 12
	goto f
U:
	gP = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gQ = *(*int32)(unsafe.Add(a, uint32(c)))
	bk = 0
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dz = bk + c
	gR = *(*int32)(unsafe.Add(a, uint32(dz+32)))
	if gR == 0 {
		goto a
	}
	bl = bk + 20
	bm = *(*int32)(unsafe.Add(a, uint32(L)))
	gS = *(*int32)(unsafe.Add(a, uint32(dz+28)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)))
	if uint32(gT) < uint32(bm) {
		bk = bl
		goto ci
	}
	V = bl + c
	if bl == 20 {
		goto cg
	}
	ao = e - 12
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ao+4)))
	if gU == 0 {
		goto a
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ao)))
	dA = ao - 20
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	if uint32(bm) <= uint32(gW) {
		ao = dA
		goto cj
	}
	X = dA + 12
	goto f
b5:
	j = V
	o = X
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	g1 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bn = *(*int32)(unsafe.Add(a, uint32(j)+8))
	g2 = base.B2i32(bn == 4)
	if g2 == 0 {
		goto cl
	}
cm:
	g3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(j)))
	g4 = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(j))) = g4
	g5 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = g5
	g6 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = g6
	g7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = g7
	dE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dE != 4 {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 4
	g8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	dF = g8 << 2
	if dF != 0 {
		goto co
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(o))) = dD
	dG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if dG == 4 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, dG)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = g0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = g1
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = g3
	if bn == 4 {
		goto cq
	}
	dH = bn
cr:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = dH
	ha = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if ha == 0 {
		goto a
	}
	bo = *(*int32)(unsafe.Add(a, uint32(L)))
	hb = *(*int32)(unsafe.Add(a, uint32(j)+28))
	hc = *(*int32)(unsafe.Add(a, uint32(hb)))
	if uint32(bo) <= uint32(hc) {
		goto cs
	}
	ap = j + 48
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ap+4)))
	if hd == 0 {
		goto a
	}
	he = *(*int32)(unsafe.Add(a, uint32(ap)))
	dI = ap + 20
	hf = *(*int32)(unsafe.Add(a, uint32(he)))
	if uint32(hf) < uint32(bo) {
		ap = dI
		goto ct
	}
	aq = dI - 28
cu:
	ar = o - 12
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hg = *(*int32)(unsafe.Add(a, uint32(ar+4)))
	if hg == 0 {
		goto a
	}
	hh = *(*int32)(unsafe.Add(a, uint32(ar)))
	dJ = ar - 20
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	if uint32(bo) <= uint32(hi) {
		ar = dJ
		goto cv
	}
	dK = dJ + 12
	if uint32(aq) < uint32(dK) {
		j = aq
		o = dK
		goto ck
	}
	p = aq
	goto b6
cl:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = 4
	goto cm
cn:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = dE
	*(*int32)(unsafe.Add(a, uint32(o))) = dD
	goto s
co:
	g9 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	base.MemoryCopy(m, int32(4), g9, dF)
	goto cp
cq:
	dH = 4
	goto cr
cs:
	aq = j + 20
	goto cu
b7:
	m.StepsLeft = b - 1
	Fn1062(m, dL)
	a = m.M
	b = m.StepsLeft
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 4
	hn = *(*int32)(unsafe.Add(a, uint32(bp)))
	dP = hn << 2
	if dP == 0 {
		goto g
	}
	ho = *(*int32)(unsafe.Add(a, uint32(bq)))
	base.MemoryCopy(m, int32(4), ho, dP)
	goto g
ca:
	m.StepsLeft = b - 1
	Fn1062(m, dS)
	a = m.M
	b = m.StepsLeft
	goto cb
cc:
	dU = dT
	goto cd
ce:
	m.StepsLeft = b - 1
	dV = Fn3972(m, c, N)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hp = Fn3972(m, p, e)
	a = m.M
	b = m.StepsLeft
	if hp != 0 {
		goto cw
	}
	if dV != 0 {
		c = p
		B = T
		goto d
	}
	goto cf
cw:
	if dV == 0 {
		e = N
		B = T
		goto d
	}
	goto b
	goto b
}
func Fn4232(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cc, b, l, e, H, cd, ce, cf, ai, aj, ak, al, am, an, ao, cg int32
	var ap, aq, g, u, v, ch, ci, ar, as, cj, at, au, I, n, ck, cl int32
	var J, cm, cn, co, cp, cq, av, w, o, d, f, cr, cs, ct, cu, cv int32
	var aw, x, K, cw, L, cx, N, ax, ay, cy, cz, cA, cB, az, cC, cD int32
	var aA, cE, cF, O, cG, cH, aB, aC, aD, cI, aE, cJ, p, P, q, Q int32
	var R, cK, aF, aG, aH, cL, aI, aJ, cM, cN, cO, cP, y, S, cQ, cR int32
	var aK, aL, aM, aN, cS, cT, cU, cV, cW, cX, aO, z, T, cY, cZ, U int32
	var V, aP, W, c0, c1, c2, aQ, c3, A, c4, aR, aS, aT, c5, c6, h int32
	var r, aU, c7, c8, aV, aW, aX, c9, da, X, db, dc, aY, dd, de, df int32
	var dg, dh, di, aZ, a0, a1, a2, dj, dk, a3, a4, a5, dl, dm, dn, B int32
	var Y, do, dp, a6, dq, a7, a8, a9, ba, dr, ds, dt, bb, du, Z, bc int32
	var dv, dw, aa, ab, dx, ac, dy, dz, C, D, dA, bd, be, bf, dB, dC int32
	var i, j, bg, dD, dE, bh, bi, bj, dF, dG, E, dH, bk, bl, dI, dJ int32
	var dK, bm, dL, dM, dN, dO, dP, bn, dQ, dR, bo, bp, bq, br, dS, dT int32
	var bs, bt, bu, dU, dV, bv, dW, dX, dY, dZ, d0, F, ad, d1, d2, bw int32
	var d3, bx, by, bz, bA, d4, d5, d6, bB, d7, d8, ae, d9, bC, ea, bD int32
	var s, bE, eb, ec, k, t, ed, bF, ee, bG, ef, eg, af, eh, ei, ej int32
	var ek, el, em, en, eo, ep, eq, bH, er, es, bI, bJ, bK, et, eu, ev int32
	var ew, bL, ex, ey, bM, bN, bO, bP, bQ, ez, bR, bS, bT, eA, eB, ag int32
	var eC, eD, bU, bV, bW, eE, G, ah, eF, eG, bX, eH, bY, bZ, b0, b1 int32
	var eI, eJ, eK, eL, eM, eN, b2, eO, eP, b3, b4, b5, eQ, b6, eR, b7 int32
	var b8, b9, ca, eS, cb, eT, eU, eV int32
	cc = m.G0
	b = cc - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	e = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l < e {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	an = e + 1
z:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = an
	o = 2097152
	d = l1 + 36
	f = ao
b:
	cr = int32(*(*int8)(unsafe.Add(a, uint32(l1)+40)))
	if 0 <= cr {
		goto A
	}
	m.StepsLeft = c - 1
	Fn4249(m, b+10, l1, b+16, b+12)
	a = m.M
	c = m.StepsLeft
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cW == 1 {
		goto B
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)))
	switch aO - 38 {
	case 0:
		goto C
	default:
	case 7:
		goto D
	}
c:
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	ae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = d9
	switch ae {
	case 0, 4:
		bC = 0
		goto l
	case 1, 2, 3:
		goto E
	default:
	}
d:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
m:
	v = l1 + 36
	if u != 94 {
		goto F
	}
	if g < e {
		goto G
	}
	ci = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ci)
	ar = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ar
	as = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = e + as
	o = ar
	d = v
	f = as
	goto b
H:
	cg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(cg+l))))
	aq = l + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aq
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ap
	g = aq
	u = ap
	goto m
y:
	H = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	cd = base.B2i32(uint32(H) <= uint32(b))
	if uint32(H) <= uint32(b) {
		goto H
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if ce == 1 {
		goto I
	}
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	ak = -1
	if 65535 < uint32(aj) {
		goto J
	}
	al = ak
K:
	if aj == 2097152 {
		goto L
	}
	am = al
M:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = am + l
	an = e
	goto z
I:
	cf = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	g = l
	u = cf
	goto m
J:
	al = -2
	goto K
L:
	am = ak
	goto M
N:
	cq = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(cq)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = e
	av = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = av
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = w
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = g - w
	o = av
	d = v
	f = w
	goto b
n:
	if I != 93 {
		o = I
		d = v
		f = base.B2i32(u == 94)
		goto b
	}
	if n < e {
		goto O
	}
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(co)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = e + 1
f:
	cp = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cp)
	goto a
F:
	I = u
	n = g
	goto n
P:
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(cj+g))))
	au = g + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = au
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = at
	I = at
	n = au
	goto n
G:
	if uint32(H) <= uint32(b) {
		goto P
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if ch == 0 {
		goto N
	}
	o = 94
	d = v
	f = 1
	goto b
O:
	if cd != 0 {
		cm = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		cn = int32(*(*uint8)(unsafe.Add(a, uint32(cm+n))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = n + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cn
		goto f
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if ck != 0 {
		goto f
	}
	cl = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(cl)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	J = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = n - J
	goto f
e:
	eV = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(eV)
	goto a
A:
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if cs == 0 {
		goto Q
	}
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = c - 1
	Fn4248(m, l1, cu, b+28, b+16)
	a = m.M
	c = m.StepsLeft
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cv != 0 {
		goto e
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)))
	if aw != 45 {
		p = aw
		goto g
	}
	x = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if K <= x {
		goto S
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(b) < uint32(cw) {
		goto T
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(cx+x))))
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = x + ax
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = N
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if base.B2i32(N == 93)|base.B2i32(ay != ax) != 0 {
		q = N
		Q = ay
		goto h
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = c - 1
	Fn4248(m, l1, cy, b+20, b+12)
	a = m.M
	c = m.StepsLeft
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cz != 0 {
		goto e
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if cA == 0 {
		goto U
	}
V:
	az = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if cC&144 == 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 27
	O = az
Y:
	cG = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	cH = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aB = -1
	if 65535 < uint32(O) {
		goto Z
	}
	aC = aB
aa:
	if O == 2097152 {
		goto ab
	}
	aD = aC
ac:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cH + aD
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	aE = cI
ad:
	cJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(cJ)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aE
	goto e
ae:
	y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if y < S {
		goto af
	}
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(cU)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = S + 1
o:
	cV = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cV)
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	cM = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(cM)
	cN = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cN)
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cP
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cO + aJ
	goto a
S:
	cL = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = K + aI
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(aI)
	aJ = -1
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(cK)
	aF = -1
	if 65535 < uint32(R) {
		goto ag
	}
	aG = aF
ah:
	if R == 2097152 {
		goto ai
	}
	aH = aG
aj:
	aJ = aH
	goto p
Q:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if ct == 0 {
		R = o
		goto q
	}
	goto e
ak:
	if Q != 0 {
		goto ae
	}
	R = q
	goto q
h:
	goto ak
g:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if P != 1 {
		q = p
		Q = P
		goto h
	}
	if p != 93 {
		goto R
	}
	q = p
	Q = P
	goto h
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	L = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = L
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(L)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = x - L
	aE = K
	goto ad
al:
	aA = *(*int32)(unsafe.Add(a, uint32(d)))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(cE) <= uint32(cF) {
		p = aA
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 29
	O = aA
	goto Y
U:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if cB&1 == 0 {
		goto al
	}
	goto V
W:
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if cD&1 == 0 {
		p = az
		goto g
	}
	goto X
Z:
	aC = -2
	goto aa
ab:
	aD = aB
	goto ac
ag:
	aG = -2
	goto ah
ai:
	aH = aF
	goto aj
af:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(b) < uint32(cQ)) {
		cS = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		cT = int32(*(*uint8)(unsafe.Add(a, uint32(cS+y))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = y + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cT
		goto o
	}
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(cR)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = S
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	aK = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aK
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(aK)
	aL = -1
	if 65535 < uint32(q) {
		goto am
	}
	aM = aL
an:
	if q == 2097152 {
		goto ao
	}
	aN = aM
ap:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aN + y
	goto o
am:
	aM = -2
	goto an
ao:
	aN = aL
	goto ap
B:
	cX = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cX)
	goto a
C:
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if bc <= Z {
		goto c
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv+Z))))
	if dw != 38 {
		goto c
	}
	aa = 0
	ab = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ab == aa {
		ac = aa
		goto r
	}
	if 3 <= uint32(ab-1) {
		goto aq
	}
	dx = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	ac = dx
r:
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if dy == 0 {
		goto ar
	}
	C = ac
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	D = *(*int32)(unsafe.Add(a, uint32(d)))
	if D != 38 {
		goto at
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if i < j {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 30
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(dE)
	bh = j
	bi = i
	bj = -1
aw:
	dF = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(dF)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bh
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	dG = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(dG)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bi + bj
	goto a
D:
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if T <= z {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(cY+z))))
	if cZ != 45 {
		goto c
	}
	U = 0
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if V == U {
		W = U
		goto s
	}
	if 3 <= uint32(V-1) {
		goto ax
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if f&aP != 0 {
		goto ay
	}
	W = aP
s:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if c0 != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(c1)
	a3 = z
	a4 = T
	a5 = -1
az:
	dl = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(dl)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = a4
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	dm = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(dm)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = a3 + a5
	goto a
aA:
	dn = m.G0
	B = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if B < Y {
		goto aB
	}
	dt = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(dt)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = Y + 1
i:
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bb)
	du = W & bb
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(du)
	goto a
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	if A != 45 {
		goto aC
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	r = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if h < r {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 30
	c8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(c8)
	aV = h
	aW = r
	aX = -1
aF:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(c9)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aW
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	da = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(da)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aV + aX
	goto a
ay:
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(c2)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = T
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 32
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(aQ)
	c3 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(c3)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = z - aQ
	goto a
ax:
	if V == 4 {
		W = U
		goto s
	}
	goto d
aG:
	di = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(di)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	aZ = -1
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 65535 < uint32(a0) {
		goto aH
	}
	a1 = aZ
aI:
	if a0 == 2097152 {
		goto aJ
	}
	a2 = a1
aK:
	dj = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dk = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	a3 = dk
	a4 = dj
	a5 = a2
	goto az
aL:
	dh = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(dh)
	goto a
aM:
	X = h + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = X
	if X < r {
		goto aN
	}
	de = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(de)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = r + 1
u:
	m.StepsLeft = c - 1
	Fn4249(m, b+26, l1, b+20, b+28)
	a = m.M
	c = m.StepsLeft
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if df != 1 {
		goto aO
	}
	goto aL
aC:
	if A == 93 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 30
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(c4)
	aR = -1
	if 65535 < uint32(A) {
		goto aP
	}
	aS = aR
aQ:
	if A == 2097152 {
		goto aR
	}
	aT = aS
aS:
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	c6 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aV = c6
	aW = c5
	aX = aT
	goto aF
aP:
	aS = -2
	goto aQ
aR:
	aT = aR
	goto aS
aD:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(aU+h))))
	if c7 == 45 {
		goto aM
	}
	goto aE
aN:
	db = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(b) < uint32(db)) {
		dd = int32(*(*uint8)(unsafe.Add(a, uint32(X+aU))))
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = dd
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = h + 2
		goto u
	}
	dc = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = r
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = h
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aY
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(aY)
	goto u
aO:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if dg != 1 {
		goto aG
	}
	goto t
aH:
	a1 = -2
	goto aI
aJ:
	a2 = aZ
	goto aK
aB:
	do = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(dn) < uint32(do)) {
		dr = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		ds = int32(*(*uint8)(unsafe.Add(a, uint32(dr+B))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = B + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ds
		goto i
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if dp != 0 {
		goto i
	}
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a6
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(a6)
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(dq)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = Y
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	a8 = -1
	if 65535 < uint32(a7) {
		goto aT
	}
	a9 = a8
aU:
	if a7 == 2097152 {
		goto aV
	}
	ba = a9
aW:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ba + B
	goto i
aT:
	a9 = -2
	goto aU
aV:
	ba = a8
	goto aW
aq:
	if ab == 4 {
		ac = aa
		goto r
	}
	goto d
aX:
	if C&f == 1 {
		goto aY
	}
	d0 = m.G0
	F = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if F < ad {
		goto aZ
	}
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(d6)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ad + 1
j:
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(bB)
	d7 = C & bB
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(d7)
	goto a
v:
	dU = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(dU)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bt
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	dV = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(dV)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bs + bu
	goto a
ar:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	dz = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(dz)
	bs = Z
	bt = bc
	bu = -1
	goto v
a0:
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(dR)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	bo = -1
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 65535 < uint32(bp) {
		goto a1
	}
	bq = bo
a2:
	if bp == 2097152 {
		goto a3
	}
	br = bq
a4:
	dS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dT = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bs = dT
	bt = dS
	bu = br
	goto v
a5:
	E = i + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = E
	if E < j {
		goto a6
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2097152
	bm = j + 1
a7:
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bm
a8:
	m.StepsLeft = c - 1
	Fn4249(m, b+26, l1, b+20, b+28)
	a = m.M
	c = m.StepsLeft
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if dM == 1 {
		goto a9
	}
	dO = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch dO {
	case 0, 4:
		bn = 0
		goto w
	case 1, 2, 3:
		goto ba
	default:
		goto d
	}
at:
	if D == 93 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 30
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(dA)
	bd = -1
	if 65535 < uint32(D) {
		goto bb
	}
	be = bd
bc:
	if D == 2097152 {
		goto bd
	}
	bf = be
be:
	dB = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dC = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bh = dB
	bi = dC
	bj = bf
	goto aw
bb:
	be = -2
	goto bc
bd:
	bf = bd
	goto be
au:
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(bg+i))))
	if dD == 38 {
		goto a5
	}
	goto av
a6:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(b) < uint32(dH) {
		goto bf
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(E+bg))))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bl
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = i + 2
	if bl != 38 {
		goto a8
	}
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(dI)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = E
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 31
	dJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(dJ)
	dK = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(dK)
	goto a
bf:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = i
	bk = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bk
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bk)
	bm = j
	goto a7
a9:
	dN = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(dN)
	goto a
w:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if dQ != 0 {
		C = bn & C
		goto as
	}
	goto a0
ba:
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	bn = dP
	goto w
a1:
	bq = -2
	goto a2
a3:
	br = bo
	goto a4
aY:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 32
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(dW)
	dX = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(dX)
	dY = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = dZ
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dY - bv
	goto a
aZ:
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(d0) < uint32(d1)) {
		d4 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		d5 = int32(*(*uint8)(unsafe.Add(a, uint32(d4+F))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = F + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = d5
		goto j
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if d2 != 0 {
		goto j
	}
	bw = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bw
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bw)
	d3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(d3)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ad
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	by = -1
	if 65535 < uint32(bx) {
		goto bg
	}
	bz = by
bh:
	if bx == 2097152 {
		goto bi
	}
	bA = bz
bj:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bA + F
	goto j
bg:
	bz = -2
	goto bh
bi:
	bA = by
	goto bj
l:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ae
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if ea == 1 {
		goto bk
	}
	ag = aO
bl:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	eC = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(eC)
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bU = -1
	if 65535 < uint32(ag) {
		goto bm
	}
	bV = bU
bn:
	if ag == 2097152 {
		goto bo
	}
	bW = bV
bp:
	b9 = eD
	ca = bW
bq:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ca + b9
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	cb = eS
br:
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(eT)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cb
	eU = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(eU)
	goto a
E:
	bC = d8
	goto l
bs:
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(b7)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	b8 = t + b7
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = b8
	b9 = b8
	ca = -1
	goto bq
bt:
	eE = m.G0
	G = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if G < ah {
		goto bu
	}
	eK = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(eK)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ah + 1
k:
	if s&f == 1 {
		goto bv
	}
	b6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b6)
	eR = s & b6
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(eR)
	goto a
bk:
	bD = ae
	s = bC
bw:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bE = *(*int32)(unsafe.Add(a, uint32(d)))
	if bE != 45 {
		goto bx
	}
	k = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if t <= k {
		goto bs
	}
	ed = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(ed+k))))
	if bF == 45 {
		goto by
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(b) < uint32(eg) {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bF
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = k + 1
	if bD != 0 {
		goto bA
	}
	ek = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn4249(m, b+26, l1, b+20, b+28)
	a = m.M
	c = m.StepsLeft
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if el == 1 {
		goto bB
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if en != 0 {
		goto bC
	}
	et = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(et) < uint32(ek) {
		goto bD
	}
	bP = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = bP
	bS = bP
	bT = s
bE:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if eA != 0 {
		bD = bS
		s = bT
		goto bw
	}
	eB = *(*int32)(unsafe.Add(a, uint32(d)))
	ag = eB
	goto bl
bF:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch bQ {
	case 0, 4:
		bR = 0
		goto x
	case 1, 2, 3:
		goto bG
	default:
		goto d
	}
bx:
	if bE == 93 {
		goto bt
	}
	m.StepsLeft = c - 1
	Fn4249(m, b+26, l1, b+20, b+28)
	a = m.M
	c = m.StepsLeft
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if eb != 1 {
		goto bF
	}
	ec = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ec)
	goto a
by:
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ee)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 30
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bG)
	ef = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ef)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k - bG
	goto a
bz:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = af
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(af)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k - af
	cb = t
	goto br
bA:
	eh = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(eh)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 27
	ei = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ei)
	ej = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ej)
	goto a
bB:
	em = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(em)
	goto a
bC:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 27
	eo = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(eo)
	ep = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ep)
	eq = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(eq)
	bH = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	er = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	es = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = es
	bI = -1
	if 65535 < uint32(bH) {
		goto bH
	}
	bJ = bI
bI:
	if bH == 2097152 {
		goto bJ
	}
	bK = bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = er + bK
	goto a
bH:
	bJ = -2
	goto bI
bJ:
	bK = bI
	goto bK
bD:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 29
	eu = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(eu)
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ev)
	ew = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ew)
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	ex = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ey
	bM = -1
	if 65535 < uint32(bL) {
		goto bL
	}
	bN = bM
bM:
	if bL == 2097152 {
		goto bN
	}
	bO = bN
bO:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = ex + bO
	goto a
bL:
	bN = -2
	goto bM
bN:
	bO = bM
	goto bO
x:
	bS = bQ
	bT = bR | s
	goto bE
bG:
	ez = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	bR = ez
	goto x
bm:
	bV = -2
	goto bn
bo:
	bW = bU
	goto bp
bu:
	eF = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(eE) < uint32(eF)) {
		eI = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		eJ = int32(*(*uint8)(unsafe.Add(a, uint32(eI+G))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = G + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = eJ
		goto k
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if eG != 0 {
		goto k
	}
	bX = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bX
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bX)
	eH = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(eH)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ah
	bY = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	bZ = -1
	if 65535 < uint32(bY) {
		goto bP
	}
	b0 = bZ
bQ:
	if bY == 2097152 {
		goto bR
	}
	b1 = b0
bS:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b1 + G
	goto k
bP:
	b0 = -2
	goto bQ
bR:
	b1 = bZ
	goto bS
bv:
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if eL == 0 {
		goto bT
	}
bU:
	eQ = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(eQ)
	goto a
bT:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 32
	eM = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(eM)
	eN = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(eN)
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	eP = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = eP
	b3 = -1
	if 65535 < uint32(b2) {
		goto bV
	}
	b4 = b3
bW:
	if b2 == 2097152 {
		goto bX
	}
	b5 = b4
bY:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = eO + b5
	goto bU
bV:
	b4 = -2
	goto bW
bX:
	b5 = b3
	goto bY
}
func Fn4249(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, d, aZ, ad, a0, a1, ae, af, ag, o, i, ah, a2, a3, a4, ai int32
	var aj, ak, al, am, C, a5, a6, an, ao, D, n, E, ap, a7, a8, a9 int32
	var aq, ar, as, ba, bb, bc, F, bd, be, bf, at, u, bg, bh, v, G int32
	var H, I, bi, bj, J, j, bk, K, L, bl, au, bm, bn, av, bo, p int32
	var e, bp, bq, aw, w, br, bs, x, N, O, P, bt, bu, Q, f, bv int32
	var R, S, bw, ax, y, z, T, bx, by, ay, bz, az, aA, aB, aC, bA int32
	var bB, bC, c, bD, bE, bF, aD, bG, bH, bI, q, r, aE, aF, g, A int32
	var aG, aH, aI, bJ, aJ, bK, bL, U, aK, aL, aM, bM, aN, bN, bO, s int32
	var t, V, W, aO, bP, bQ, aP, aQ, X, Y, aR, bR, bS, Z, k, l int32
	var bT, aa, ab, bU, B, ac, bV, bW, aS, bX, aT, aU, aV, aW, bY, bZ int32
	var b0, aX, b1, aY, b2, b3, b4, b5, b6, b7, b8, b9, ca int32
	h = m.G0
	d = h + -64
	m.G0 = d
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	switch aZ - 91 {
	case 0:
		goto n
	case 1:
		goto o
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b - 1
	b7 = Fn4257(m, l1)
	a = m.M
	b = m.StepsLeft
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if b8 == 1 {
		goto q
	}
	ca = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ca)
	*(*int32)(unsafe.Add(a, uint32(l3))) = b7
a:
	m.G0 = d - -64
	m.StepsLeft = b
	return
n:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	m.StepsLeft = b - 1
	Fn4232(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto a
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if a0 <= ad {
		aY = 2097152
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(a1+ad))))
	if ae != 113 {
		aY = ae
		goto h
	}
	af = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	o = ag + af
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = o
	i = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if o < i {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	C = i + 1
s:
	a5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = C
	E = 2097152
	ap = C
t:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if a7 == 0 {
		goto u
	}
v:
	ba = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ba)
	goto a
h:
	b2 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4228(m, h+-52, l1, aY, 0, b2)
	a = m.M
	b = m.StepsLeft
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if b3 == 1 {
		goto w
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if b5 != 1 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(b6)
	goto a
x:
	if n < i {
		goto y
	}
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = i + 1
f:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = at
	u = *(*int32)(unsafe.Add(a, uint32(at)))
	bg = *(*int32)(unsafe.Add(a, uint32(u)+32))
	if uint32(bg) <= 11 {
		goto z
	}
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if v == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(v)+4))
	H = (0-G)&7 + G
	I = H + 12
	bi = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if base.B2i32(uint32(bi) < uint32(I))|base.B2i32(uint32(I) < uint32(G)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = I
	if H != 0 {
		j = H
		goto A
	}
i:
	m.StepsLeft = b - 1
	bj = Fn2611(m, u, 12)
	a = m.M
	b = m.StepsLeft
	J = bj
B:
	if J == 0 {
		goto C
	}
	j = J
A:
	bk = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	K = *(*int32)(unsafe.Add(a, uint32(h+-52)))
	L = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = K
	*(*int32)(unsafe.Add(a, uint32(j))) = L
	if L < K {
		goto D
	}
	au = 0
E:
	*(*int32)(unsafe.Add(a, uint32(j))) = au
	bm = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bn
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = h + -36
	av = 0
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if bo != 1 {
		aa = av
		ab = j
		goto j
	}
	p = av
	e = j
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	switch bp - 124 {
	case 0:
		goto G
	case 1:
		aa = p
		ab = e
		goto j
	default:
	}
	m.StepsLeft = b - 1
	c = Fn4257(m, l1)
	a = m.M
	b = m.StepsLeft
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bD != 0 {
		aX = 0
		goto H
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if bE&1 != 0 {
		goto I
	}
	V = c
J:
	W = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if W < aO {
		goto K
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aP = 1
	aQ = aO<<(uint(aP)%32) | aP
	m.StepsLeft = b - 1
	X = Fn11164(m, bQ, aQ, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < Y {
		goto L
	}
	Z = Y
M:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(e))) = X
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Z + 1
	*(*int32)(unsafe.Add(a, uint32(X+Z<<2))) = V
	k = p
	l = e
b:
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if bT != 0 {
		p = k
		e = l
		goto F
	}
	aa = k
	ab = l
j:
	bU = *(*int32)(unsafe.Add(a, uint32(ab+8)))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ac = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if B < ac {
		goto N
	}
	b0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(b0)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ac + 1
g:
	aX = (aa | base.B2i32(bU != 1)) & 1
H:
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(b1)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(aX)
	goto a
k:
	if D == 123 {
		goto x
	}
	E = D
	ap = n
	goto t
O:
	a6 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(a6+o))))
	ao = ag + 2
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ao
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = an
	D = an
	n = ao
	goto k
r:
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	a2 = base.B2i32(uint32(ah) <= uint32(d))
	if uint32(ah) <= uint32(d) {
		goto O
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if a3 == 1 {
		goto P
	}
	ai = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ai
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	ak = -1
	if 65535 < uint32(aj) {
		goto Q
	}
	al = ak
R:
	if aj == 2097152 {
		goto S
	}
	am = al
T:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = am + o
	C = i
	goto s
P:
	a4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	D = a4
	n = o
	goto k
Q:
	al = -2
	goto R
S:
	am = ak
	goto T
u:
	a8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(a8)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 8
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(a9)
	aq = -1
	if 65535 < uint32(E) {
		goto U
	}
	ar = aq
V:
	if E == 2097152 {
		goto W
	}
	as = ar
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = as + ap
	goto v
U:
	ar = -2
	goto V
W:
	as = aq
	goto X
y:
	if a2 != 0 {
		bd = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		be = int32(*(*uint8)(unsafe.Add(a, uint32(bd+n))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = n + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = be
		goto f
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bb != 0 {
		goto f
	}
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bc)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = i
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	F = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = F
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(F)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = n - F
	goto f
C:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = b - 1
	bh = Fn2612(m, u, 12)
	a = m.M
	b = m.StepsLeft
	J = bh
	goto B
D:
	m.StepsLeft = b - 1
	bl = Fn3989(m, bk, K)
	a = m.M
	b = m.StepsLeft
	au = bl
	goto E
G:
	bq = *(*int32)(unsafe.Add(a, uint32(e+8)))
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aw
	w = *(*int32)(unsafe.Add(a, uint32(aw)))
	br = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if uint32(br) <= 11 {
		goto Y
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto l
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)+4))
	O = (0-N)&7 + N
	P = O + 12
	bt = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if base.B2i32(uint32(bt) < uint32(P))|base.B2i32(uint32(P) < uint32(N)) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = P
	if O != 0 {
		f = O
		goto Z
	}
l:
	m.StepsLeft = b - 1
	bu = Fn2611(m, w, 12)
	a = m.M
	b = m.StepsLeft
	Q = bu
aa:
	if Q == 0 {
		goto ab
	}
	f = Q
Z:
	bv = *(*int32)(unsafe.Add(a, uint32(h+-56)))
	R = *(*int32)(unsafe.Add(a, uint32(h+-4)))
	S = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	if S < R {
		goto ac
	}
	ax = 0
ad:
	*(*int32)(unsafe.Add(a, uint32(f))) = ax
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	y = p | base.B2i32(bq != 1)
	z = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if z < T {
		goto ae
	}
	bC = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bC)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = T + 1
	k = y
	l = f
	goto b
ab:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	bs = Fn2612(m, w, 12)
	a = m.M
	b = m.StepsLeft
	Q = bs
	goto aa
ac:
	m.StepsLeft = b - 1
	bw = Fn3989(m, bv, R)
	a = m.M
	b = m.StepsLeft
	ax = bw
	goto ad
ae:
	bx = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(d) < uint32(bx)) {
		bA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA+z))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = z + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bB
		k = y
		l = f
		goto b
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if by != 0 {
		k = y
		l = f
		goto b
	}
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ay
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ay)
	bz = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = T
	az = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	aA = -1
	if 65535 < uint32(az) {
		goto af
	}
	aB = aA
ag:
	if az == 2097152 {
		goto ah
	}
	aC = aB
ai:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aC + z
	k = y
	l = f
	goto b
af:
	aB = -2
	goto ag
ah:
	aC = aA
	goto ai
I:
	if uint32(c) <= 55295 {
		goto aj
	}
	if uint32(c) <= 65535 {
		goto ak
	}
	if 1114111 < uint32(c) {
		q = 3596
		goto d
	}
	if 919551 < uint32(c) {
		q = 13540
		goto d
	}
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[16]))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+bH<<1)+uint32(_consts[17]))))
	q = c&31 + bI<<2
d:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(q<<1)+uint32(_consts[17]))))
	if r&8 == 0 {
		goto al
	}
	aE = int32(uint32(r)>>3) & 8190
	aF = int32(*(*int16)(unsafe.Add(a, uint32(aE)+uint32(_consts[18]))))
	if 0 <= aF {
		goto am
	}
	if c == 73 {
		goto an
	}
	if c == 304 {
		s = c
		goto c
	}
am:
	g = aF & 65535
	if g&512 != 0 {
		s = c
		goto c
	}
	A = aE + 25593970
	if g&16 != 0 {
		goto ao
	}
	aG = 0
ap:
	if aG == 0 {
		goto aq
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(g&15)+uint32(_consts[19]))))
	aI = 0
	if g&256 == aI {
		goto ar
	}
	aJ = A + aH<<2
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(aJ)+2)))
	U = bK<<16 | bL
as:
	if g&1024 != 0 {
		goto at
	}
	aK = U
au:
	t = c + aK
e:
	V = t
	goto J
c:
	t = s
	goto e
aj:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[17]))))
	q = c&31 + bF<<2
	goto d
ak:
	if uint32(c) < 56320 {
		goto av
	}
	aD = 0
aw:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+aD)+uint32(_consts[17]))))
	q = c&31 + bG<<2
	goto d
av:
	aD = 640
	goto aw
al:
	if r&2 == 0 {
		s = c
		goto c
	}
	t = c + base.I32_extend16_s(r)>>7
	goto e
an:
	t = 105
	goto e
m:
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(aL)%32))^int64(int32(-1)))&g)+uint32(_consts[19]))))
	if g&256 == 0 {
		goto ax
	}
	aN = A + aM<<2
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(aN)+2)))
	s = bN<<16 | bO
	goto c
ay:
	if g&1 == 0 {
		s = c
		goto c
	}
	aL = 0
	goto m
ao:
	aG = r & 2
	goto ap
aq:
	if g&2 == 0 {
		goto ay
	}
	aL = 1
	goto m
ar:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(A+aH<<1))))
	U = bJ
	goto as
at:
	aK = aI - U
	goto au
ax:
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(A+aM<<1))))
	t = bM
	goto e
K:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = W + 1
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(bP+W<<2))) = V
	k = p
	l = e
	goto b
L:
	aR = Y << 2
	if aR != 0 {
		goto az
	}
aA:
	bS = *(*int32)(unsafe.Add(a, uint32(e)+8))
	Z = bS
	goto M
az:
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, X, bR, aR)
	goto aA
N:
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if !(uint32(d) < uint32(bV)) {
		bY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
		bZ = int32(*(*uint8)(unsafe.Add(a, uint32(bY+B))))
		*(*int32)(unsafe.Add(a, uint32(l1)+44)) = B + 1
		*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bZ
		goto g
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bW != 0 {
		goto g
	}
	aS = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aS
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(aS)
	bX = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ac
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	aU = -1
	if 65535 < uint32(aT) {
		goto aB
	}
	aV = aU
aC:
	if aT == 2097152 {
		goto aD
	}
	aW = aV
aE:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aW + B
	goto g
aB:
	aV = -2
	goto aC
aD:
	aW = aU
	goto aE
w:
	b4 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(b4)
	goto a
q:
	b9 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(b9)
	goto a
}
func Fn5229(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var fp, bU, bV, bW, bX, bY, fq, bZ, b0, b1, az, b2, b3, b4, b5, aA int64
	var fr, b6, b7, fs int64
	var s, aB, aC, b8, f, b9, ft, ca, X, cb, fu, cc, fv, H, Y, fw int32
	var aD, fx, d, fy, cd, fz, aE, ce, aF, fA, fB, fC, aG, fD, fE, Z int32
	var fF, fG, cf, fH, fI, fJ, aa, fK, cg, aH, fL, fM, aI, ch, aJ, fN int32
	var fO, fP, aK, fQ, fR, ab, fS, fT, ci, fU, ac, ad, fV, fW, cj, fX int32
	var ck, aL, fY, fZ, f0, aM, cl, f1, cm, aN, cn, f2, co, f3, O, f4 int32
	var f5, aO, cp, aP, f6, f7, f8, aQ, f9, ga, ae, gb, gc, cq, gd, af int32
	var ge, gf, cr, gg, cs, gh, ct, aR, gi, gj, cu, b, cv, cw, gk, I int32
	var J, cx, cy, cz, cA, cB, gl, x, gm, gn, gp, gq, aS, gr, D, gs int32
	var o, gt, gu, gv, gw, y, cC, cD, aT, gx, cE, gy, gz, aU, gA, gB int32
	var ag, h, B, ah, gC, gD, cF, gE, cG, gF, gG, gH, cH, gI, gJ, aV int32
	var gK, gL, gM, cI, cJ, gN, gO, gP, cK, gQ, gR, gS, cL, gT, gU, aW int32
	var gV, gW, gX, cM, gY, gZ, g0, g1, g2, cN, aX, g3, g4, cO, g5, cP int32
	var cQ, g6, g7, g8, cR, g9, ha, hb, cS, hc, hd, aY, he, hf, hg, cT int32
	var hh, hi, hj, hk, hl, cU, cV, cW, hm, hn, ho, cX, hp, hq, hr, cY int32
	var hs, ht, aZ, hu, hv, hw, cZ, hx, hy, hz, hA, hB, c0, ai, hC, a0 int32
	var hD, c1, c2, hE, hF, c3, c4, hG, hH, hI, c5, hJ, hK, hL, c6, hM int32
	var hN, a1, hO, hP, hQ, c7, hR, hS, hT, hU, hV, c8, a2, hW, hX, c9 int32
	var da, hY, hZ, h0, db, h1, h2, h3, dc, h4, h5, a3, h6, h7, h8, dd int32
	var h9, ia, ib, ic, id, de, P, ie, ig, a4, ih, df, E, k, ii, K int32
	var ij, ik, il, a5, Q, dg, dh, a6, im, di, in, io, a7, ip, iq, aj int32
	var g, dj, q, z, dk, ir, p, is, it, ak, iu, iv, dl, iw, a8, ix int32
	var iy, dm, dn, do, iz, iA, iB, iC, iD, dp, iE, dq, iF, dr, ds, iG int32
	var R, iH, iI, iJ, dt, iK, l, i, iL, a9, iM, ba, du, bb, iN, bc int32
	var dv, al, iO, S, dw, dx, dy, dz, dA, am, dB, dC, bd, be, iP, an int32
	var ao, dD, iQ, dE, bf, dF, dG, iR, dH, iS, dI, T, dJ, dK, dL, iT int32
	var iU, iV, dM, iW, iX, iY, dN, iZ, i0, bg, i1, i2, i3, dO, i4, i5 int32
	var i6, i7, i8, dP, ap, dQ, i9, bh, dR, ja, jb, jc, dS, jd, je, jf int32
	var dT, jg, jh, bi, ji, jj, jk, dU, jl, jm, jn, jo, jp, dV, bj, dW int32
	var jq, jr, js, dX, jt, ju, jv, dY, jw, jx, dZ, aq, jy, d0, d1, jz int32
	var jA, jB, d2, jC, jD, jE, d3, jF, jG, bk, jH, jI, jJ, d4, jK, jL int32
	var jM, jN, jO, d5, ar, jP, as, jQ, jR, jS, d6, jT, d7, jU, bl, d8 int32
	var d9, jV, jW, jX, jY, bm, jZ, ea, j0, eb, j1, j2, j3, j4, j5, j6 int32
	var j7, j8, j9, ka, ec, kb, ed, kc, kd, ke, ee, kf, kg, kh, ki, kj int32
	var ef, eg, kk, kl, km, eh, kn, ko, kp, ei, kq, kr, bn, ks, kt, ku int32
	var ej, kv, kw, kx, ky, kz, ek, bo, el, em, n, C, kA, r, kB, kC int32
	var kD, kE, kF, kG, kH, en, j, kI, kJ, t, kK, kL, kM, kN, kO, eo int32
	var ep, u, eq, kP, kQ, kR, kS, kT, kU, kV, at, L, kW, kX, bp, kY int32
	var er, kZ, es, v, au, N, et, eu, ev, k0, k1, k2, k3, ew, ex, U int32
	var bq, k4, V, ey, ez, eA, br, eB, bs, eC, av, bt, bu, bv, bw, k5 int32
	var eD, eE, bx, eF, by, eG, eH, bz, bA, bB, eI, k6, bC, eJ, bD, eK int32
	var bE, bF, bG, eL, eM, F, bH, k7, eN, k8, eO, bI, k9, la, eP, eQ int32
	var lb, lc, eR, ld, eS, eT, le, lf, eU, lg, lh, li, lj, lk, W, bJ int32
	var eV, eW, w, eX, ll, lm, ln, lo, lp, lq, lr, aw, bK, ls, lt, bL int32
	var bM, lu, lv, bN, lw, lx, A, eY, eZ, e0, ly, lz, lA, e1, lB, lC int32
	var lD, e2, lE, lF, bO, lG, lH, lI, e3, lJ, lK, lL, lM, lN, e4, e5 int32
	var lO, lP, lQ, e6, lR, lS, lT, e7, lU, lV, bP, lW, lX, lY, e8, lZ int32
	var e9, l4, l5, fa, l6, G, ax, l7, l8, l9, ma, mb, mc, md, me, fb int32
	var fc, fd, mf, mg, mh, mi, mj, mk, ay, ml, e, mm, mn, mo, fe, bQ int32
	var bR, mp, mq, ff, mr, fg, bS, fh, fi, ms, fj, fk, fl, mt, mu, fm int32
	var mv, mw, mx, my, fn, bT, mz, mA, mB, mC, mD, mE, fo int32
	fp = l0
	s = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	aC = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*uint32)(unsafe.Add(a, uint32(aC)+88)) = uint32(fp)
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = b8
	f = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	ft = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(aB-8))) = 4294967296
	ca = 12
	X = aB - ca
	*(*int32)(unsafe.Add(a, uint32(X))) = ft + 48
	*(*int32)(unsafe.Add(a, uint32(b9))) = X
	cb = aB - 16
	*(*int32)(unsafe.Add(a, uint32(cb))) = ca
	fu = *(*int32)(unsafe.Add(a, uint32(f)+132))
	*(*int32)(unsafe.Add(a, uint32(fu)+36)) = X
	cc = *(*int32)(unsafe.Add(a, uint32(f)+112))
	fv = *(*int32)(unsafe.Add(a, uint32(cc)+60))
	*(*int32)(unsafe.Add(a, uint32(cc)+60)) = cb
	H = *(*int32)(unsafe.Add(a, uint32(l3)))
	Y = aC + 88
	fw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	aD = fw + 72
	fx = m.G0
	d = fx - 384
	m.G0 = d
	fy = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = fy + b8
	cd = *(*int32)(unsafe.Add(a, uint32(H)+16))
	fz = *(*int32)(unsafe.Add(a, uint32(cd)+92))
	if fz == s {
		goto K
	}
	fI = *(*int32)(unsafe.Add(a, uint32(cd)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	aa = fJ
o:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if fK&32 == 0 {
		goto j
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if cg&3 != 0 {
		goto j
	}
	aH = *(*int32)(unsafe.Add(a, uint32(cg)+28))
	if aH == 0 {
		goto j
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+68)))
	if fL != 1 {
		goto j
	}
	fM = 2
	*(*uint8)(unsafe.Add(a, uint32(aH)+68)) = uint8(fM)
j:
	aI = *(*int32)(unsafe.Add(a, uint32(H)+60))
	ch = aI & 3
	if 2 <= uint32(ch) {
		goto L
	}
	aK = aI & -4
	fQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)))))
	if fQ&1 != 0 {
		goto M
	}
	ab = aK
N:
	fS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)))))
	if fS&1 != 0 {
		goto O
	}
	ci = ab
P:
	fU = *(*int32)(unsafe.Add(a, uint32(ci+32)))
	ac = fU
t:
	ad = f + 16
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ad
	fV = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = fV
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ac
	fW = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	cj = *(*int32)(unsafe.Add(a, uint32(ac+52)))
	if cj != 0 {
		goto Q
	}
	ck = 0
R:
	aL = ck + fW
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	fZ = *(*int32)(unsafe.Add(a, uint32(fY<<2)+uint32(_consts[20])))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fZ
	m.StepsLeft = c - 1
	Fn4321(m, f, l2, 8590628, d+16)
	a = m.M
	c = m.StepsLeft
	f0 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aM = *(*int32)(unsafe.Add(a, uint32(f0)+48))
	if aM == 0 {
		goto u
	}
	cl = *(*int32)(unsafe.Add(a, uint32(aL)+1))
	f1 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if uint32(f1) <= uint32(cl) {
		goto u
	}
	cm = aM + 8
	if cm != 0 {
		goto S
	}
	aN = 4
T:
	if aN != 0 {
		goto U
	}
	cn = 4
V:
	f2 = *(*int32)(unsafe.Add(a, uint32(cl<<2+cn)))
	co = 24
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f + co
	f3 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = d + co
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = f3
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = f2 & -8
	m.StepsLeft = c - 1
	Fn4323(m, f, H, l2)
	a = m.M
	c = m.StepsLeft
	O = d + 32
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if f4&3 == 2 {
		goto p
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	if f5&1 != 0 {
		goto p
	}
	aO = *(*int32)(unsafe.Add(a, uint32(H)+60))
	cp = aO & 3
	if 2 <= uint32(cp) {
		goto W
	}
	aQ = aO & -4
	f9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)))))
	if f9&1 != 0 {
		goto X
	}
	ae = aQ
Y:
	gb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	if gb&1 != 0 {
		goto Z
	}
	cq = ae
aa:
	gd = *(*int32)(unsafe.Add(a, uint32(cq+32)))
	af = gd
v:
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = ad
	ge = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = d + 368
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = ge
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = af
	gf = *(*int32)(unsafe.Add(a, uint32(l2+12)))
	cr = *(*int32)(unsafe.Add(a, uint32(af+52)))
	if cr != 0 {
		goto ab
	}
	cs = s
ac:
	gh = *(*int32)(unsafe.Add(a, uint32(H)+16))
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l2+17))))
	aR = 16
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(l2+aR))))
	gj = *(*int32)(unsafe.Add(a, uint32(f)+68))
	cu = 48
	b = d + cu
	cv = 4
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = b | cv
	cw = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(cw)
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25412100
	bU = 34359738368
	*(*int64)(unsafe.Add(a, uint32(d)+132)) = bU
	gk = 32
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(gk)
	I = 0
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = I
	bV = 0
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = bV
	J = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(J)
	*(*int64)(unsafe.Add(a, uint32(d)+280)) = bU
	*(*int32)(unsafe.Add(a, uint32(d)+272)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = f + 68
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gj
	cx = d + 76
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cx
	cy = d + 144
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = cy
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = Y
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = I
	*(*uint8)(unsafe.Add(a, uint32(d)+352)) = uint8(cw)
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = I
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = gf + cs
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = d + 376
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = f
	*(*int64)(unsafe.Add(a, uint32(d)+324)) = bV
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = -64512
	cz = d + 288
	*(*int32)(unsafe.Add(a, uint32(d)+276)) = cz
	cA = 3
	cB = gi & cA
	*(*uint8)(unsafe.Add(a, uint32(d)+353)) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(d)+355)) = uint8(ct)
	*(*uint8)(unsafe.Add(a, uint32(d)+354)) = uint8(base.B2i32(ct|cB == I))
	gl = m.G0
	x = gl - aR
	m.G0 = x
	gm = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = gm + J
	gn = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = gn + J
	gp = *(*int32)(unsafe.Add(a, uint32(b)+316))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)))
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = gq
	aS = *(*int32)(unsafe.Add(a, uint32(b)+288))
	gr = *(*int32)(unsafe.Add(a, uint32(aS)+48))
	*(*int32)(unsafe.Add(a, uint32(aS)+48)) = x + cv
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aS + cu
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = gr
	D = x + 12
	gs = m.G0
	o = gs - aR
	m.G0 = o
	gt = *(*int32)(unsafe.Add(a, uint32(b)+296))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt))))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu<<(uint(cA)%32))+uint32(_consts[22]))))
	if gv&128 == I {
		E = s
		goto d
	}
	gw = *(*int32)(unsafe.Add(a, uint32(b)+312))
	y = *(*int32)(unsafe.Add(a, uint32(gw)))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+288))
	cD = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = c - 1
	Fn6985(m, o+8, y, cC, cD)
	a = m.M
	c = m.StepsLeft
	bW = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if bW&1095216660480 == 0 {
		goto ad
	}
	bY = bW
	h = y
ae:
	B = base.I32_wrap_i64(bY)
	if B&24 != 0 {
		E = s
		goto d
	}
	ah = int32(uint32(B) >> 8)
	gC = *(*int32)(unsafe.Add(a, uint32(h)))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+4))
	cF = int32(uint32(gD)>>6) & 31
	if uint32(ah) < uint32(cF) {
		goto af
	}
	gE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cG = gE + (ah-cF)<<3
ag:
	fq = int64(*(*uint32)(unsafe.Add(a, uint32(cG)+4)))
	if fq<<32 == -506806140928 {
		E = s
		goto d
	}
	if h == y {
		goto ah
	}
	aV = y + 16
	gK = *(*int32)(unsafe.Add(a, uint32(aV)))
	if gK == h {
		goto ai
	}
	c2 = 0
	hE = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = c - 1
	Fn11169(m, b, c2, hE, 4, c2, 20)
	a = m.M
	c = m.StepsLeft
	hF = *(*int32)(unsafe.Add(a, uint32(aV)))
	c3 = d + 64
	c4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if c4 == hG {
		goto aj
	}
	c5 = c4
ak:
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hK = 101
	*(*uint8)(unsafe.Add(a, uint32(c5+hJ))) = uint8(hK)
	hL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c6 = hL + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c6
	a1 = c6
al:
	hO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hO == a1 {
		goto am
	}
	c7 = a1
an:
	hR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hS = 0
	*(*uint8)(unsafe.Add(a, uint32(c7+hR))) = uint8(hS)
	hT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hT + 1
ao:
	hV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hV + c8
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = a2 + c8
	m.StepsLeft = c - 1
	Fn4706(m, b, a2)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(hF), 5)
	a = m.M
	c = m.StepsLeft
	hW = *(*int32)(unsafe.Add(a, uint32(aV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	m.StepsLeft = c - 1
	Fn11169(m, b, a2, hX, 4, 0, 20)
	a = m.M
	c = m.StepsLeft
	c9 = d + 64
	da = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hY = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if da == hY {
		goto ap
	}
	db = da
aq:
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	h2 = 101
	*(*uint8)(unsafe.Add(a, uint32(db+h1))) = uint8(h2)
	h3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dc = h3 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dc
	a3 = dc
ar:
	h6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if h6 == a3 {
		goto as
	}
	dd = a3
at:
	h9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(dd+h9))) = uint8(ia)
	ib = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ib + 1
au:
	id = *(*int32)(unsafe.Add(a, uint32(b)+68))
	de = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = id + de
	P = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = P + de
	m.StepsLeft = c - 1
	Fn4706(m, b, P)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(h), 5)
	a = m.M
	c = m.StepsLeft
	ie = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = c - 1
	Fn11169(m, b, P, ie, 4, 0, 20)
	a = m.M
	c = m.StepsLeft
	ig = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = int32(uint32(B) >> 8)
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	df = int32(uint32(ih)>>6) & 31
	if uint32(a4) < uint32(df) {
		goto av
	}
	m.StepsLeft = c - 1
	Fn4705(m, b, P, (a4-df)<<3)
	a = m.M
	c = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8501770
	E = 1
d:
	m.G0 = o + 16
	if E != 0 {
		ax = J
		goto k
	}
	k = 0
	ii = m.G0
	K = ii - 16
	m.G0 = K
	ij = *(*int32)(unsafe.Add(a, uint32(b)+296))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(ij))))
	il = int32(*(*uint8)(unsafe.Add(a, uint32(ik<<3)+uint32(_consts[22]))))
	if il&128 == k {
		n = k
		goto a
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+312))
	Q = *(*int32)(unsafe.Add(a, uint32(a5)))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+288))
	dh = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = c - 1
	Fn6985(m, K+8, Q, dg, dh)
	a = m.M
	c = m.StepsLeft
	bZ = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if base.B2i32(bZ&1095216660480 == 0) == 0 {
		goto aw
	}
	a6 = Q
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if a6 == Q {
		goto ay
	}
	di = *(*int32)(unsafe.Add(a, uint32(a6)))
	in = int32(*(*uint8)(unsafe.Add(a, uint32(di)+8)))
	if in&128 == 0 {
		n = k
		goto a
	}
	io = *(*int32)(unsafe.Add(a, uint32(di)))
	a7 = *(*int32)(unsafe.Add(a, uint32(io)+8))
	if a7 == 0 {
		n = k
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(a7)))
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(ip)+4)))
	if iq&16 == 0 {
		n = k
		goto a
	}
	aj = a7
az:
	m.StepsLeft = c - 1
	Fn6985(m, K+8, aj, dg, dh)
	a = m.M
	c = m.StepsLeft
	b0 = *(*int64)(unsafe.Add(a, uint32(K)+8))
	if b0&1095216660480 == 0 {
		a6 = aj
		goto ax
	}
	b1 = b0
	g = aj
aA:
	dj = *(*int32)(unsafe.Add(a, uint32(a5)))
	if g == dj {
		n = k
		goto a
	}
	q = base.I32_wrap_i64(b1)
	z = *(*int32)(unsafe.Add(a, uint32(dj+16)))
	dk = *(*int32)(unsafe.Add(a, uint32(b)+296))
	if dk != 0 {
		goto aB
	}
	if q&8 == 0 {
		n = k
		goto a
	}
aC:
	p = int32(uint32(q) >> 8)
	is = *(*int32)(unsafe.Add(a, uint32(g)))
	it = *(*int32)(unsafe.Add(a, uint32(is)+4))
	ak = int32(uint32(it)>>6) & 31
	iu = base.B2i32(uint32(ak) <= uint32(p))
	if iu == 0 {
		goto aD
	}
	iv = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dl = iv + (p-ak)<<3
aE:
	iw = *(*int32)(unsafe.Add(a, uint32(dl)))
	a8 = *(*int32)(unsafe.Add(a, uint32(iw)))
	if a8 == 0 {
		n = k
		goto a
	}
	ix = *(*int32)(unsafe.Add(a, uint32(a8)))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)))
	dm = *(*int32)(unsafe.Add(a, uint32(iy)))
	if base.B2i32(dm != 25515568)&base.B2i32(dm != 25515592) != 0 {
		n = k
		goto a
	}
	az = *(*int64)(unsafe.Add(a, uint32(a8+16)))
	if az&7 == 3 {
		n = k
		goto a
	}
	if az&224 == 0 {
		goto aF
	}
	if 24641535 < uint32(base.I32_wrap_i64(az)) {
		n = k
		goto a
	}
	dn = 4
aG:
	do = *(*int32)(unsafe.Add(a, uint32(z)))
	iz = *(*int32)(unsafe.Add(a, uint32(do)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz)))
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(iA)+6)))
	if iB&2 == 0 {
		R = s
		goto l
	}
	iC = *(*int32)(unsafe.Add(a, uint32(z+56)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+840))
	if iD == 0 {
		R = s
		goto l
	}
	dp = 1
	if uint32(ak) <= uint32(p) {
		goto aH
	}
	dq = g + p<<3 + 16
aI:
	iF = *(*int32)(unsafe.Add(a, uint32(dq)))
	dr = *(*int32)(unsafe.Add(a, uint32(iF)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr+16)))
	if ds&224|base.B2i32(ds&7 == 6) != 0 {
		R = dp
		goto l
	}
	b2 = int64(*(*uint32)(unsafe.Add(a, uint32(dr+32))))
	if b2 == 0 {
		R = dp
		goto l
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(b2))+8)))
	R = base.B2i32(iG&14 != 0)
l:
	if g != z {
		goto f
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+305)))
	if iH != 0 {
		goto f
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(do)+9)))
	if iI&128 == 0 {
		goto f
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(D)))
	dt = *(*int32)(unsafe.Add(a, uint32(b)+288))
	iK = *(*int32)(unsafe.Add(a, uint32(dt)+84))
	m.StepsLeft = c - 1
	l = Fn7024(m, iK+2448, dt, z)
	a = m.M
	c = m.StepsLeft
	if l == 0 {
		goto aJ
	}
	al = 0
	if iJ&1 == al {
		goto aK
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8612110
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	mD = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(b9))) = mD
	mE = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(mE)+60)) = fv
	*(*int32)(unsafe.Add(a, uint32(aC)+88)) = 0
	if bT != 0 {
		goto aM
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = c
	return -506806140916
q:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aE = *(*int32)(unsafe.Add(a, uint32(H)+60))
	ce = aE & 3
	if 2 <= uint32(ce) {
		goto aN
	}
	aG = aE & -4
	fD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)))))
	if fD&1 != 0 {
		goto aO
	}
	Z = aG
aP:
	fF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	if fF&1 != 0 {
		goto aQ
	}
	cf = Z
aR:
	fH = *(*int32)(unsafe.Add(a, uint32(cf+32)))
	aa = fH
	goto o
aN:
	if ce == 3 {
		goto q
	}
	aF = aE & -4
	fA = 0
	fB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF)))))
	if fB&1 == fA {
		aa = aF
		goto o
	}
	fC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF)))))
	aa = fC & -8
	goto o
aO:
	fE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aG)))))
	Z = fE & -8
	goto aP
aQ:
	fG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	cf = fG & -8
	goto aR
L:
	if ch == 3 {
		goto q
	}
	aJ = aI & -4
	fN = 0
	fO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)))))
	if fO&1 == fN {
		ac = aJ
		goto t
	}
	fP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ)))))
	ac = fP & -8
	goto t
M:
	fR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK)))))
	ab = fR & -8
	goto N
O:
	fT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ab)))))
	ci = fT & -8
	goto P
Q:
	fX = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	ck = fX + 33
	goto R
u:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
S:
	aN = cm
	goto T
U:
	cn = aN
	goto V
p:
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+5)))
	switch mj - 15 {
	case 0, 2:
		goto aS
	default:
	}
	ay = 0
	ml = m.G0
	e = ml - 48
	m.G0 = e
	*(*uint16)(unsafe.Add(a, uint32(e)+28)) = uint16(ay)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ay
	mm = *(*int32)(unsafe.Add(a, uint32(O)))
	mn = *(*int32)(unsafe.Add(a, uint32(Y)))
	m.StepsLeft = c - 1
	mo = Fn6855(m, f, mm, mn, e+12, e+24)
	a = m.M
	c = m.StepsLeft
	if mo == ay {
		goto m
	}
	b6 = *(*int64)(unsafe.Add(a, uint32(e)+24))
	if b6&1095216660480 == 0 {
		goto m
	}
	fe = base.I32_wrap_i64(b6)
	if fe&24 != 0 {
		goto m
	}
	bQ = int32(uint32(fe) >> 8)
	bR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	mp = *(*int32)(unsafe.Add(a, uint32(bR)))
	mq = *(*int32)(unsafe.Add(a, uint32(mp)+4))
	ff = int32(uint32(mq)>>6) & 31
	if uint32(bQ) < uint32(ff) {
		goto aT
	}
	mr = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	fg = mr + (bQ-ff)<<3
aU:
	b7 = *(*int64)(unsafe.Add(a, uint32(fg)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = b7
	if b7 == -506806140928 {
		goto m
	}
	fn = 1
aV:
	m.G0 = e + 48
	if fn != 0 {
		goto w
	}
	bT = 0
x:
	mz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	mA = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mA
	mB = *(*int32)(unsafe.Add(a, uint32(d)+36))
	mC = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(mB))) = mC
	m.G0 = d + 384
	goto aL
W:
	if cp == 3 {
		goto q
	}
	aP = aO & -4
	f6 = 0
	f7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)))))
	if f7&1 == f6 {
		af = aP
		goto v
	}
	f8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP)))))
	af = f8 & -8
	goto v
X:
	ga = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ)))))
	ae = ga & -8
	goto Y
Z:
	gc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	cq = gc & -8
	goto aa
ab:
	gg = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	cs = gg + 33
	goto ac
ad:
	aT = y
aW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if aT == y {
		goto aX
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aT)))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+8)))
	if gy&128 == 0 {
		E = s
		goto d
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cE)))
	aU = *(*int32)(unsafe.Add(a, uint32(gz)+8))
	if aU == 0 {
		E = s
		goto d
	}
	gA = *(*int32)(unsafe.Add(a, uint32(aU)))
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(gA)+4)))
	if gB&16 == 0 {
		E = s
		goto d
	}
	ag = aU
aY:
	m.StepsLeft = c - 1
	Fn6985(m, o+8, ag, cC, cD)
	a = m.M
	c = m.StepsLeft
	bX = *(*int64)(unsafe.Add(a, uint32(o)+8))
	if bX&1095216660480 == 0 {
		aT = ag
		goto aW
	}
	bY = bX
	h = ag
	goto ae
aX:
	gx = *(*int32)(unsafe.Add(a, uint32(y+16)))
	ag = gx
	goto aY
af:
	cG = h + ah<<3 + 16
	goto ag
ah:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = c - 1
	gG = Fn4767(m, b, h, gF, B, o+8)
	a = m.M
	c = m.StepsLeft
	if gG == 0 {
		cH = 0
		gI = *(*int32)(unsafe.Add(a, uint32(h)))
		gJ = *(*int32)(unsafe.Add(a, uint32(gI)+4))
		m.StepsLeft = c - 1
		Fn11169(m, b, cH, (ah-int32(uint32(gJ)>>6)&31)<<3, cH, 1, 7)
		a = m.M
		c = m.StepsLeft
		goto e
	}
	gH = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = c - 1
	Fn4768(m, b, h, 0, B, gH)
	a = m.M
	c = m.StepsLeft
	goto e
ai:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 0
	gL = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = c - 1
	gM = Fn4767(m, b, h, gL, B, o+8)
	a = m.M
	c = m.StepsLeft
	if gM != 0 {
		goto aZ
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(y+16)))
	cO = *(*int32)(unsafe.Add(a, uint32(g4+56)))
	g5 = *(*int32)(unsafe.Add(a, uint32(cO)+1032))
	cP = d + 64
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	g6 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cQ == g6 {
		goto a0
	}
	cR = cQ
a1:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ha = 30
	*(*uint8)(unsafe.Add(a, uint32(cR+g9))) = uint8(ha)
	hb = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cS = hb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cS
	aY = cS
a2:
	he = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if he == aY {
		goto a3
	}
	cT = aY
a4:
	hh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hi = 0
	*(*uint8)(unsafe.Add(a, uint32(cT+hh))) = uint8(hi)
	hj = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hj + 1
a5:
	hl = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cU = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hl + cU
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(g5), 0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(cO+1032), cU)
	a = m.M
	c = m.StepsLeft
	cV = d + 64
	cW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	hm = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cW == hm {
		goto a6
	}
	cX = cW
a7:
	hp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hq = 101
	*(*uint8)(unsafe.Add(a, uint32(cX+hp))) = uint8(hq)
	hr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cY = hr + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cY
	aZ = cY
a8:
	hu = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if hu == aZ {
		goto a9
	}
	cZ = aZ
ba:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	hy = 0
	*(*uint8)(unsafe.Add(a, uint32(cZ+hx))) = uint8(hy)
	hz = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hz + 1
bb:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+68))
	c0 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = hB + c0
	ai = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai + c0
	m.StepsLeft = c - 1
	Fn4706(m, b, ai)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(h), 5)
	a = m.M
	c = m.StepsLeft
	hC = *(*int32)(unsafe.Add(a, uint32(h)))
	a0 = int32(uint32(B) >> 8)
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	c1 = int32(uint32(hD)>>6) & 31
	if uint32(a0) < uint32(c1) {
		goto bc
	}
	m.StepsLeft = c - 1
	Fn4705(m, b, ai, (a0-c1)<<3)
	a = m.M
	c = m.StepsLeft
bd:
	goto e
aZ:
	cI = d + 64
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	gN = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if cJ == gN {
		goto be
	}
	cK = cJ
bf:
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gR = 101
	*(*uint8)(unsafe.Add(a, uint32(cK+gQ))) = uint8(gR)
	gS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cL = gS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = cL
	aW = cL
bg:
	gV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if gV == aW {
		goto bh
	}
	cM = aW
bi:
	gY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	gZ = 0
	*(*uint8)(unsafe.Add(a, uint32(cM+gY))) = uint8(gZ)
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = g0 + 1
bj:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cN = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g2 + cN
	aX = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = aX + cN
	m.StepsLeft = c - 1
	Fn4706(m, b, aX)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(h), 5)
	a = m.M
	c = m.StepsLeft
	g3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = c - 1
	Fn4768(m, b, h, aX, B, g3)
	a = m.M
	c = m.StepsLeft
	goto e
bk:
	gT = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(gT)
	gU = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aW = gU
	goto bg
be:
	m.StepsLeft = c - 1
	gO = Fn1773(m, cI, 1)
	a = m.M
	c = m.StepsLeft
	if gO == 0 {
		goto bk
	}
	gP = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cK = gP
	goto bf
bl:
	g1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(g1)
	goto bj
bh:
	m.StepsLeft = c - 1
	gW = Fn1773(m, cI, 1)
	a = m.M
	c = m.StepsLeft
	if gW == 0 {
		goto bl
	}
	gX = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cM = gX
	goto bi
bm:
	hc = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(hc)
	hd = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aY = hd
	goto a2
a0:
	m.StepsLeft = c - 1
	g7 = Fn11088(m, cP, 1, 64)
	a = m.M
	c = m.StepsLeft
	if g7 == 0 {
		goto bm
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cR = g8
	goto a1
bn:
	hk = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(hk)
	goto a5
a3:
	m.StepsLeft = c - 1
	hf = Fn11088(m, cP, 1, 64)
	a = m.M
	c = m.StepsLeft
	if hf == 0 {
		goto bn
	}
	hg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cT = hg
	goto a4
bo:
	hs = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(hs)
	ht = *(*int32)(unsafe.Add(a, uint32(b)+20))
	aZ = ht
	goto a8
a6:
	m.StepsLeft = c - 1
	hn = Fn1773(m, cV, 1)
	a = m.M
	c = m.StepsLeft
	if hn == 0 {
		goto bo
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cX = ho
	goto a7
bp:
	hA = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(hA)
	goto bb
a9:
	m.StepsLeft = c - 1
	hv = Fn1773(m, cV, 1)
	a = m.M
	c = m.StepsLeft
	if hv == 0 {
		goto bp
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	cZ = hw
	goto ba
bc:
	m.StepsLeft = c - 1
	Fn4702(m, b, ai, a0<<3+16)
	a = m.M
	c = m.StepsLeft
	goto bd
bq:
	hM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(hM)
	hN = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a1 = hN
	goto al
aj:
	m.StepsLeft = c - 1
	hH = Fn1773(m, c3, 1)
	a = m.M
	c = m.StepsLeft
	if hH == 0 {
		goto bq
	}
	hI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c5 = hI
	goto ak
br:
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(hU)
	goto ao
am:
	m.StepsLeft = c - 1
	hP = Fn1773(m, c3, 1)
	a = m.M
	c = m.StepsLeft
	if hP == 0 {
		goto br
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	c7 = hQ
	goto an
bs:
	h4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(h4)
	h5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	a3 = h5
	goto ar
ap:
	m.StepsLeft = c - 1
	hZ = Fn1773(m, c9, 1)
	a = m.M
	c = m.StepsLeft
	if hZ == 0 {
		goto bs
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	db = h0
	goto aq
bt:
	ic = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ic)
	goto au
as:
	m.StepsLeft = c - 1
	h7 = Fn1773(m, c9, 1)
	a = m.M
	c = m.StepsLeft
	if h7 == 0 {
		goto bt
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dd = h8
	goto at
av:
	m.StepsLeft = c - 1
	Fn4702(m, b, P, a4<<3+16)
	a = m.M
	c = m.StepsLeft
	goto e
k:
	l7 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(l7))) = l8
	m.G0 = x + 16
	if ax == 0 {
		goto y
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(d)+376))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(d)+352)))
	mb = 0
	*(*uint16)(unsafe.Add(a, uint32(d)+382)) = uint16(mb)
	m.StepsLeft = c - 1
	mc = Fn4344(m, f, b, ma, l9, gh, l2, 1, d+382)
	a = m.M
	c = m.StepsLeft
	if mc != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 8511851
	m.StepsLeft = c - 1
	Fn4977(m, 32, 8535008, d)
	a = m.M
	c = m.StepsLeft
bu:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25412100
	fb = *(*int32)(unsafe.Add(a, uint32(d)+276))
	if cz != fb {
		goto bv
	}
bw:
	fc = *(*int32)(unsafe.Add(a, uint32(d)+128))
	if cy != fc {
		goto bx
	}
by:
	fd = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cx != fd {
		goto bz
	}
bA:
	mf = *(*int32)(unsafe.Add(a, uint32(d)+56))
	mg = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(mf))) = mg
	mh = *(*int32)(unsafe.Add(a, uint32(d)+368))
	mi = *(*int32)(unsafe.Add(a, uint32(d)+372))
	*(*int32)(unsafe.Add(a, uint32(mh))) = mi
	goto p
a:
	m.G0 = K + 16
	if n != 0 {
		ax = J
		goto k
	}
	C = 0
	kA = m.G0
	r = kA - 16
	m.G0 = r
	kB = *(*int32)(unsafe.Add(a, uint32(b)+296))
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(kB))))
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(kC<<3)+uint32(_consts[22]))))
	if kD&128 != 0 {
		G = C
		goto c
	}
	kE = *(*int32)(unsafe.Add(a, uint32(b)+292))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(kF)+40)))
	if kG&32 != 0 {
		G = C
		goto c
	}
	kH = *(*int32)(unsafe.Add(a, uint32(b)+312))
	en = *(*int32)(unsafe.Add(a, uint32(kH)))
	if en == 0 {
		goto z
	}
	j = en
bB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kI = *(*int32)(unsafe.Add(a, uint32(j)))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)))
	t = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(t)+6)))
	if kK&2 != 0 {
		goto bC
	}
	if base.B2i32(base.B2i32(t == 25511584)|base.B2i32(t == 25511464)|base.B2i32(t == 25511488)|base.B2i32(t == 25511512)|base.B2i32(t == 25511536)|base.B2i32(t == 25511608)|base.B2i32(t == 25511672)|base.B2i32(t == 25511560) == 0)|base.B2i32(t == 25511648) != 0 {
		G = C
		goto c
	}
	kN = *(*int32)(unsafe.Add(a, uint32(b)+288))
	kO = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = c - 1
	Fn6985(m, r+8, j, kN, kO)
	a = m.M
	c = m.StepsLeft
	b5 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if b5&1095216660480 != 0 {
		aA = b5
		goto A
	}
	eo = *(*int32)(unsafe.Add(a, uint32(j)))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)))
	u = *(*int32)(unsafe.Add(a, uint32(ep)))
	eq = 0
	if base.B2i32(base.B2i32(u == 25511560)|base.B2i32(u == 25511672)|(base.B2i32(u == 25511648)|base.B2i32(u == 25511608))|(base.B2i32(u == 25511536)|base.B2i32(u == 25511512)|(base.B2i32(u == 25511488)|base.B2i32(u == 25511584))) == eq)&base.B2i32(u != 25511464) == eq {
		goto bD
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(eo)+4)))
	if kQ&48 != 0 {
		goto B
	}
	kR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if kR != 25500332 {
		goto B
	}
	kS = *(*int32)(unsafe.Add(a, uint32(j+24)))
	at = kS
C:
	if at != 0 {
		j = at
		goto bB
	}
z:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	b1 = bZ
	g = Q
	goto aA
ay:
	im = *(*int32)(unsafe.Add(a, uint32(Q+16)))
	aj = im
	goto az
aB:
	if q&8 == 0 {
		n = k
		goto a
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if ir != 197 {
		goto aC
	}
	n = k
	goto a
aD:
	dl = g + p<<3 + 16
	goto aE
aF:
	dn = 3
	goto aG
aH:
	iE = *(*int32)(unsafe.Add(a, uint32(g)+8))
	dq = iE + (p-ak)<<3
	goto aI
r:
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+305)))
	jR = *(*int32)(unsafe.Add(a, uint32(g)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+4))
	d6 = int32(uint32(jS)>>6) & 31
	if uint32(p) < uint32(d6) {
		goto bE
	}
	jT = *(*int32)(unsafe.Add(a, uint32(g)+8))
	d7 = jT + (p-d6)<<3
bF:
	if jQ != 0 {
		goto b
	}
	jU = *(*int32)(unsafe.Add(a, uint32(d7)))
	bl = *(*int32)(unsafe.Add(a, uint32(jU)))
	d8 = *(*int32)(unsafe.Add(a, uint32(bl+16)))
	if d8&224|base.B2i32(d8&7 == 6) != 0 {
		goto b
	}
	b3 = int64(*(*uint32)(unsafe.Add(a, uint32(bl+32))))
	if b3 == 0 {
		goto b
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+288))
	jV = *(*int32)(unsafe.Add(a, uint32(d9)+88))
	jW = *(*int32)(unsafe.Add(a, uint32(bl)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	if jV != jY {
		goto b
	}
	bm = base.I32_wrap_i64(b3)
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+8)))
	if jZ&15 != 0 {
		goto b
	}
	ea = *(*int32)(unsafe.Add(a, uint32(z)))
	j0 = *(*int32)(unsafe.Add(a, uint32(ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(j0)))
	j1 = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	if j1&524304 != 16 {
		goto b
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(ea)+4))
	if j2&2000 == 16 {
		goto b
	}
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+4)))
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+6)))
	j5 = *(*int32)(unsafe.Add(a, uint32(d9)+112))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)+344))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)))
	m.StepsLeft = c - 1
	j8 = m.T0[j7].(func(*base.Module, int32, int32, int32) int32)(m, eb, j3, j4)
	a = m.M
	c = m.StepsLeft
	if j8 == 0 {
		goto b
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(g)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	ec = int32(uint32(ka)>>6) & 31
	if uint32(p) < uint32(ec) {
		goto bG
	}
	kb = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ed = kb + (p-ec)<<3
bH:
	kc = *(*int32)(unsafe.Add(a, uint32(ed)))
	kd = *(*int32)(unsafe.Add(a, uint32(kc)))
	ke = *(*int32)(unsafe.Add(a, uint32(kd+32)))
	ee = 1
	m.StepsLeft = c - 1
	Fn11169(m, b, as, ke, ee, ee, 54)
	a = m.M
	c = m.StepsLeft
	em = 8458445
bI:
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = em
	n = 1
	goto a
f:
	dY = 0
	jw = *(*int32)(unsafe.Add(a, uint32(a5)))
	jx = *(*int32)(unsafe.Add(a, uint32(jw)))
	m.StepsLeft = c - 1
	Fn11169(m, b, dY, jx, 4, dY, 20)
	a = m.M
	c = m.StepsLeft
	dZ = 0
	m.StepsLeft = c - 1
	aq = Fn11177(m, b, dZ, dZ, 104)
	a = m.M
	c = m.StepsLeft
	jy = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = c - 1
	Fn11169(m, b, aq, jy, 4, 0, 20)
	a = m.M
	c = m.StepsLeft
	if g != z {
		goto bJ
	}
	m.StepsLeft = c - 1
	Fn4758(m, b, g, q, aq, 0, 1)
	a = m.M
	c = m.StepsLeft
	as = aq
	goto r
aJ:
	i = *(*int32)(unsafe.Add(a, uint32(b)+288))
	iL = *(*int32)(unsafe.Add(a, uint32(i)+1100))
	if 2 <= iL {
		goto bK
	}
bL:
	goto f
bK:
	*(*int32)(unsafe.Add(a, uint32(i)+1100)) = 0
	a9 = i + 1104
	iM = *(*int32)(unsafe.Add(a, uint32(i)+1104))
	if a9 == iM {
		goto bM
	}
bN:
	*(*int64)(unsafe.Add(a, uint32(i)+1120)) = -523986010112
	bb = i + 1128
	iN = *(*int32)(unsafe.Add(a, uint32(i)+1128))
	if bb == iN {
		goto bO
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(i)+1140)) = 0
	goto bL
bM:
	*(*int64)(unsafe.Add(a, uint32(i)+1120)) = -523986010112
	ba = *(*int32)(unsafe.Add(a, uint32(i)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+1104)) = ba + 3936
	du = *(*int32)(unsafe.Add(a, uint32(ba)+3940))
	*(*int32)(unsafe.Add(a, uint32(i)+1108)) = du
	*(*int32)(unsafe.Add(a, uint32(du))) = a9
	*(*int32)(unsafe.Add(a, uint32(ba)+3940)) = a9
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(i)+1140)) = 0
	bc = *(*int32)(unsafe.Add(a, uint32(i)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+1128)) = bc + 3816
	dv = *(*int32)(unsafe.Add(a, uint32(bc)+3820))
	*(*int32)(unsafe.Add(a, uint32(i)+1132)) = dv
	*(*int32)(unsafe.Add(a, uint32(dv))) = bb
	*(*int32)(unsafe.Add(a, uint32(bc)+3820)) = bb
	goto bP
D:
	if dJ == 0 {
		goto f
	}
	dK = d + 64
	dL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iT = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dL == iT {
		goto bQ
	}
	dM = dL
bR:
	iW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	iX = 101
	*(*uint8)(unsafe.Add(a, uint32(dM+iW))) = uint8(iX)
	iY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dN = iY + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dN
	bg = dN
bS:
	i1 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if i1 == bg {
		goto bT
	}
	dO = bg
bU:
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	i5 = 0
	*(*uint8)(unsafe.Add(a, uint32(dO+i4))) = uint8(i5)
	i6 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = i6 + 1
bV:
	i8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dP = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = i8 + dP
	ap = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ap + dP
	m.StepsLeft = c - 1
	Fn4706(m, b, ap)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(z), 5)
	a = m.M
	c = m.StepsLeft
	dQ = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if dQ == -1 {
		goto bW
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bh = d + 64
	dR = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ja = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dR == ja {
		goto bX
	}
	dS = dR
bY:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	je = 28
	*(*uint8)(unsafe.Add(a, uint32(dS+jd))) = uint8(je)
	jf = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dT = jf + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dT
	bi = dT
bZ:
	ji = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ji == bi {
		goto b0
	}
	dU = bi
b1:
	jl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jm = 0
	*(*uint8)(unsafe.Add(a, uint32(dU+jl))) = uint8(jm)
	jn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jn + 1
b2:
	jp = *(*int32)(unsafe.Add(a, uint32(b)+68))
	dV = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jp + dV
	m.StepsLeft = c - 1
	Fn4706(m, b, ap)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(z), 6)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(l), dV)
	a = m.M
	c = m.StepsLeft
	bj = 0
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(dQ), bj)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(int32(uint32(q)>>12)), bj)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(int32(2)<<(uint(int32(uint32(q)>>7)&30)%32)), bj)
	a = m.M
	c = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if dW == jq {
		goto b3
	}
	dX = dW
b4:
	jt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*uint8)(unsafe.Add(a, uint32(dX+jt))) = uint8(base.B2i32(i9 == 0))
	ju = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ju + 1
b5:
	as = ap
	goto r
aK:
	iO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if iO == -1 {
		T = al
		goto g
	}
	S = int32(uint32(q) >> 12)
	dw = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if uint32(S) < uint32(dw) {
		goto b6
	}
	am = S + 1
	dB = am << 2
	dC = *(*int32)(unsafe.Add(a, uint32(l)))
	if dC == 0 {
		goto b7
	}
	m.StepsLeft = c - 1
	be = Fn1064(m, dC, dB)
	a = m.M
	c = m.StepsLeft
	if be == 0 {
		T = al
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = be
	iP = *(*int32)(unsafe.Add(a, uint32(l)+4))
	an = iP
	ao = be
b8:
	if an == am {
		goto E
	}
	dD = (am - an) << 2
	if dD == 0 {
		goto E
	}
	base.MemoryFill(m, ao+an<<2, int32(0), dD)
E:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = am
	iQ = *(*int32)(unsafe.Add(a, uint32(ao+S<<2)))
	dE = iQ
	bf = int32(uint32(q)>>7) & 30
	dF = ao
b9:
	dG = S << 2
	*(*int32)(unsafe.Add(a, uint32(dF+dG))) = dE & int32(int64(int32(3)<<(uint(bf)%32))^int64(int32(-1)))
	iR = *(*int32)(unsafe.Add(a, uint32(l)))
	dH = iR + dG
	iS = *(*int32)(unsafe.Add(a, uint32(dH)))
	dI = 1
	*(*int32)(unsafe.Add(a, uint32(dH))) = int32(int64(iS) | int64(dI<<(uint(bf)%32)))
	dJ = dI
	goto D
g:
	dJ = T
	goto D
ca:
	T = 0
	goto g
cb:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8601810
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	dx = 1
	dy = *(*int32)(unsafe.Add(a, uint32(l)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy+S<<2)))
	dA = int32(uint32(q)>>7) & 30
	switch int32(uint32(dz)>>(uint(dA)%32))&3 - dx {
	case 0:
		T = dx
		goto g
	case 1:
		goto ca
	case 2:
		goto cb
	default:
		dE = dz
		bf = dA
		dF = dy
		goto b9
	}
b7:
	m.StepsLeft = c - 1
	bd = Fn1061(m, dB)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = bd
	if bd != 0 {
		an = dw
		ao = bd
		goto b8
	}
	T = al
	goto g
cc:
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(iZ)
	i0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bg = i0
	goto bS
bQ:
	m.StepsLeft = c - 1
	iU = Fn1773(m, dK, 1)
	a = m.M
	c = m.StepsLeft
	if iU == 0 {
		goto cc
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dM = iV
	goto bR
cd:
	i7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(i7)
	goto bV
bT:
	m.StepsLeft = c - 1
	i2 = Fn1773(m, dK, 1)
	a = m.M
	c = m.StepsLeft
	if i2 == 0 {
		goto cd
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dO = i3
	goto bU
bW:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8620486
	base.Wasm_trap_unreachable()
	for {
	}
ce:
	jg = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(jg)
	jh = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bi = jh
	goto bZ
bX:
	m.StepsLeft = c - 1
	jb = Fn1773(m, bh, 1)
	a = m.M
	c = m.StepsLeft
	if jb == 0 {
		goto ce
	}
	jc = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dS = jc
	goto bY
cf:
	jo = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(jo)
	goto b2
b0:
	m.StepsLeft = c - 1
	jj = Fn1773(m, bh, 1)
	a = m.M
	c = m.StepsLeft
	if jj == 0 {
		goto cf
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dU = jk
	goto b1
cg:
	jv = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(jv)
	goto b5
b3:
	m.StepsLeft = c - 1
	jr = Fn1773(m, bh, 1)
	a = m.M
	c = m.StepsLeft
	if jr == 0 {
		goto cg
	}
	js = *(*int32)(unsafe.Add(a, uint32(b)+20))
	dX = js
	goto b4
bJ:
	d0 = d + 64
	d1 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	jz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if d1 == jz {
		goto ch
	}
	d2 = d1
ci:
	jC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jD = 101
	*(*uint8)(unsafe.Add(a, uint32(d2+jC))) = uint8(jD)
	jE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d3 = jE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = d3
	bk = d3
cj:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if jH == bk {
		goto ck
	}
	d4 = bk
cl:
	jK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	jL = 0
	*(*uint8)(unsafe.Add(a, uint32(d4+jK))) = uint8(jL)
	jM = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = jM + 1
cm:
	jO = *(*int32)(unsafe.Add(a, uint32(b)+68))
	d5 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = jO + d5
	ar = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ar + d5
	m.StepsLeft = c - 1
	Fn4706(m, b, ar)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(g), 5)
	a = m.M
	c = m.StepsLeft
	jP = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = c - 1
	Fn11169(m, b, ar, jP, 4, 0, 20)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4758(m, b, g, q, ar, 0, 1)
	a = m.M
	c = m.StepsLeft
	as = aq
	goto r
cn:
	jF = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(jF)
	jG = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bk = jG
	goto cj
ch:
	m.StepsLeft = c - 1
	jA = Fn1773(m, d0, 1)
	a = m.M
	c = m.StepsLeft
	if jA == 0 {
		goto cn
	}
	jB = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d2 = jB
	goto ci
co:
	jN = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(jN)
	goto cm
ck:
	m.StepsLeft = c - 1
	jI = Fn1773(m, d0, 1)
	a = m.M
	c = m.StepsLeft
	if jI == 0 {
		goto co
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	d4 = jJ
	goto cl
bE:
	d7 = g + p<<3 + 16
	goto bF
b:
	if R != 0 {
		goto cp
	}
	el = as
cq:
	m.StepsLeft = c - 1
	Fn4743(m, b, dn, g, q, el)
	a = m.M
	c = m.StepsLeft
	em = 8458377
	goto bI
bG:
	ed = g + p<<3 + 16
	goto bH
cp:
	kf = *(*int32)(unsafe.Add(a, uint32(b)+288))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+88))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+72))
	ki = *(*int32)(unsafe.Add(a, uint32(kh+56)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki)+840))
	ef = d + 64
	eg = *(*int32)(unsafe.Add(a, uint32(b)+20))
	kk = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if eg == kk {
		goto cr
	}
	eh = eg
cs:
	kn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ko = 101
	*(*uint8)(unsafe.Add(a, uint32(eh+kn))) = uint8(ko)
	kp = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ei = kp + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ei
	bn = ei
ct:
	ks = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if ks == bn {
		goto cu
	}
	ej = bn
cv:
	kv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	kw = 0
	*(*uint8)(unsafe.Add(a, uint32(ej+kv))) = uint8(kw)
	kx = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = kx + 1
cw:
	kz = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ek = 1
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = kz + ek
	bo = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bo + ek
	m.StepsLeft = c - 1
	Fn4706(m, b, bo)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn4707(m, b, base.I64_extend_i32_u(kj), 5)
	a = m.M
	c = m.StepsLeft
	el = bo
	goto cq
cx:
	kq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(kq)
	kr = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bn = kr
	goto ct
cr:
	m.StepsLeft = c - 1
	kl = Fn1773(m, ef, 1)
	a = m.M
	c = m.StepsLeft
	if kl == 0 {
		goto cx
	}
	km = *(*int32)(unsafe.Add(a, uint32(b)+20))
	eh = km
	goto cs
cy:
	ky = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(ky)
	goto cw
cu:
	m.StepsLeft = c - 1
	kt = Fn1773(m, ef, 1)
	a = m.M
	c = m.StepsLeft
	if kt == 0 {
		goto cy
	}
	ku = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ej = ku
	goto cv
c:
	m.G0 = r + 16
	if G != 0 {
		ax = J
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8531279
	ax = 0
	goto k
A:
	if aA&24 != 0 {
		G = C
		goto c
	}
	L = int32(uint32(base.I32_wrap_i64(aA)) >> 8)
	kW = *(*int32)(unsafe.Add(a, uint32(j)))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+4))
	bp = int32(uint32(kX)>>6) & 31
	if uint32(L) < uint32(bp) {
		goto cz
	}
	kY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	er = kY + (L-bp)<<3
cA:
	fr = int64(*(*uint32)(unsafe.Add(a, uint32(er)+4)))
	if fr<<32 == -506806140928 {
		G = C
		goto c
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(b)+312))
	es = *(*int32)(unsafe.Add(a, uint32(kZ)))
	if es != 0 {
		goto cB
	}
	bL = bp
	bM = C
cC:
	if uint32(L) < uint32(bL) {
		goto cD
	}
	m.StepsLeft = c - 1
	lv = Fn11175(m, b, bM, L-bL, 91)
	a = m.M
	c = m.StepsLeft
	bN = lv
cE:
	lw = *(*int32)(unsafe.Add(a, uint32(j)))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	A = *(*int32)(unsafe.Add(a, uint32(lx)))
	eY = 0
	if base.B2i32(base.B2i32(A == 25511560)|base.B2i32(A == 25511672)|(base.B2i32(A == 25511648)|base.B2i32(A == 25511608))|(base.B2i32(A == 25511536)|base.B2i32(A == 25511512)|(base.B2i32(A == 25511488)|base.B2i32(A == 25511584))) == eY)&base.B2i32(A != 25511464) == eY {
		goto cF
	}
cG:
	e4 = d + 64
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	lO = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e5 == lO {
		goto cH
	}
	e6 = e5
cI:
	lR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lS = 140
	*(*uint8)(unsafe.Add(a, uint32(e6+lR))) = uint8(lS)
	lT = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e7 = lT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e7
	bP = e7
cJ:
	lW = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if lW == bP {
		goto cK
	}
	e8 = bP
cL:
	lZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	e9 = 1
	*(*uint8)(unsafe.Add(a, uint32(e8+lZ))) = uint8(e9)
	l4 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l4 + e9
cM:
	fa = 1
	l6 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = l6 + fa
	m.StepsLeft = c - 1
	Fn4706(m, b, bN)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = 8511788
	G = fa
	goto c
bC:
	kL = *(*int32)(unsafe.Add(a, uint32(b)+288))
	kM = *(*int32)(unsafe.Add(a, uint32(D)))
	m.StepsLeft = c - 1
	Fn6985(m, r+8, j, kL, kM)
	a = m.M
	c = m.StepsLeft
	b4 = *(*int64)(unsafe.Add(a, uint32(r)+8))
	if b4&1095216660480 == 0 {
		G = C
		goto c
	}
	aA = b4
	goto A
bD:
	kP = *(*int32)(unsafe.Add(a, uint32(j+16)))
	at = kP
	goto C
B:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(u)+6)))
	if kT&2 != 0 {
		goto z
	}
	kU = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	kV = *(*int32)(unsafe.Add(a, uint32(kU)+72))
	at = kV
	goto C
cz:
	er = j + L<<3 + 16
	goto cA
cB:
	v = es
	au = C
cN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = *(*int32)(unsafe.Add(a, uint32(v)))
	et = *(*int32)(unsafe.Add(a, uint32(N)))
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	if eu == 25511584 {
		goto cO
	}
	if eu != 25511608 {
		W = N
		goto n
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(N)+8)))
	if lk&2 != 0 {
		goto h
	}
	W = N
n:
	m.StepsLeft = c - 1
	Fn11169(m, b, au, W, 4, 0, 20)
	a = m.M
	c = m.StepsLeft
h:
	if v == j {
		bK = au
		goto F
	}
	m.StepsLeft = c - 1
	bJ = Fn11177(m, b, au, 0, 104)
	a = m.M
	c = m.StepsLeft
	eV = *(*int32)(unsafe.Add(a, uint32(v)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	w = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = 0
	if base.B2i32(base.B2i32(w == 25511560)|base.B2i32(w == 25511672)|(base.B2i32(w == 25511648)|base.B2i32(w == 25511608))|(base.B2i32(w == 25511536)|base.B2i32(w == 25511512)|(base.B2i32(w == 25511488)|base.B2i32(w == 25511584))) == eX)&base.B2i32(w != 25511464) == eX {
		goto cP
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(eV)+4)))
	if lm&48 != 0 {
		goto G
	}
	ln = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if ln != 25500332 {
		goto G
	}
	lo = *(*int32)(unsafe.Add(a, uint32(v+24)))
	aw = lo
H:
	if aw != 0 {
		v = aw
		au = bJ
		goto cN
	}
	bK = bJ
F:
	ls = *(*int32)(unsafe.Add(a, uint32(j)))
	lt = *(*int32)(unsafe.Add(a, uint32(ls)+4))
	bL = int32(uint32(lt)>>6) & 31
	bM = bK
	goto cC
cO:
	ev = *(*int32)(unsafe.Add(a, uint32(v+24)))
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(ev+16))))
	if k0&32 == 0 {
		W = N
		goto n
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(ev+32)))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(k1)+42)))
	if k2&1 != 0 {
		W = N
		goto n
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(et)+4))
	ew = *(*int32)(unsafe.Add(a, uint32(k3)+656))
	if ew == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = v
	ex = 8
	U = r + ex
	bq = ew + ex
	k4 = *(*int32)(unsafe.Add(a, uint32(bq)+52))
	if k4 == 0 {
		goto cQ
	}
	V = *(*int32)(unsafe.Add(a, uint32(bq)+48))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bq)+40)))
	ez = 32 - ey
	if V != 0 {
		goto cR
	}
	eA = 0
cS:
	br = V + eA<<2
	eB = -2
	bs = *(*int32)(unsafe.Add(a, uint32(r+4)))
	eC = bs * -480352335
	if uint32(eC) <= 1 {
		goto cT
	}
	av = eC & eB
cU:
	bt = int32(uint32(av) >> (uint(ey) % 32))
	bu = br + bt<<3
	bv = V + bt<<2
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	if bw == 0 {
		bE = bu
		bF = bv
		goto I
	}
	if av == bw&-2 {
		goto cV
	}
cW:
	eD = -1
	eE = int32(int64(eD<<(uint(ez)%32)) ^ int64(eD))
	bx = eE & (bt + 1)
	eF = br + bx<<3
	by = V + bx<<2
	eG = *(*int32)(unsafe.Add(a, uint32(by)))
	if eG == 0 {
		bE = eF
		bF = by
		goto I
	}
	eH = bx
	bz = 2
	bA = eF
	bB = eG
	eI = by
cX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if av == bB&-2 {
		goto cY
	}
cZ:
	bC = (eH + bz) & eE
	eJ = br + bC<<3
	bD = V + bC<<2
	eK = *(*int32)(unsafe.Add(a, uint32(bD)))
	if eK != 0 {
		eH = bC
		bz = bz + 1
		bA = eJ
		bB = eK
		eI = bD
		goto cX
	}
	bE = eJ
	bF = bD
I:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = bF
	*(*int32)(unsafe.Add(a, uint32(U))) = bE
s:
	eU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if eU == 0 {
		goto h
	}
	lg = *(*int32)(unsafe.Add(a, uint32(r)+12))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	if uint32(lh) <= 1 {
		goto h
	}
	li = *(*int32)(unsafe.Add(a, uint32(eU)+4))
	if li == 0 {
		goto h
	}
	lj = *(*int32)(unsafe.Add(a, uint32(v)))
	W = lj
	goto n
cQ:
	*(*int64)(unsafe.Add(a, uint32(U))) = 0
	goto s
cR:
	eA = int32(1) << (uint(ez) % 32)
	goto cS
cT:
	av = eB
	goto cU
J:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(U))) = bG
	if uint32(eL) < 2 {
		goto i
	}
	F = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	bH = F & -1048576
	k7 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if k7 != 0 {
		goto i
	}
	eN = bH - -64
	k8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eN+int32(uint32(F)>>6)&16380-256)))))
	eO = int32(uint32(F) >> 3)
	if int32(uint32(k8)>>(uint(eO)%32))&1 != 0 {
		goto i
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+32))
	k9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bI)+8))))
	if k9 != 0 {
		goto c0
	}
	ld = *(*int32)(unsafe.Add(a, uint32(bI)+12))
	if ld == 1 {
		goto i
	}
	eS = 1
	eT = eO&131071 + eS
	le = 0
	lf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eN+int32(uint32(eT)>>3)&32764-256)))))
	if int32(uint32(lf)>>(uint(eT)%32))&eS == le {
		goto i
	}
	m.StepsLeft = c - 1
	Fn3593(m, F)
	a = m.M
	c = m.StepsLeft
i:
	goto s
cV:
	k5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if k5 == bs {
		bG = bu
		eL = bw
		eM = bv
		goto J
	}
	goto cW
cY:
	k6 = *(*int32)(unsafe.Add(a, uint32(bA)))
	if k6 == bs {
		bG = bA
		eL = bB
		eM = eI
		goto J
	}
	goto cZ
c0:
	la = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	eP = 7
	eQ = F & eP
	if eQ == eP {
		goto c1
	}
	eR = eQ
c2:
	m.StepsLeft = c - 1
	Fn3508(m, la, F&-8, eR)
	a = m.M
	c = m.StepsLeft
	goto s
c1:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(F&-4096)+4)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb<<2)+uint32(_consts[6])))
	eR = lc
	goto c2
cP:
	ll = *(*int32)(unsafe.Add(a, uint32(v+16)))
	aw = ll
	goto H
G:
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(w)+6)))
	if lp&2 != 0 {
		bK = bJ
		goto F
	}
	lq = *(*int32)(unsafe.Add(a, uint32(eW)+4))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)+72))
	aw = lr
	goto H
cD:
	m.StepsLeft = c - 1
	lu = Fn11175(m, b, bM, L<<3+16, 87)
	a = m.M
	c = m.StepsLeft
	bN = lu
	goto cE
cF:
	eZ = d + 64
	e0 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	ly = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if e0 == ly {
		goto c3
	}
	e1 = e0
c4:
	lB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lC = 5
	*(*uint8)(unsafe.Add(a, uint32(e1+lB))) = uint8(lC)
	lD = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e2 = lD + 1
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e2
	bO = e2
c5:
	lG = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if lG == bO {
		goto c6
	}
	e3 = bO
c7:
	lJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	lK = 0
	*(*uint8)(unsafe.Add(a, uint32(e3+lJ))) = uint8(lK)
	lL = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = lL + 1
c8:
	lN = *(*int32)(unsafe.Add(a, uint32(b)+68))
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = lN + 1
	m.StepsLeft = c - 1
	Fn4706(m, b, bN)
	a = m.M
	c = m.StepsLeft
	goto cG
c9:
	lE = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lE)
	lF = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bO = lF
	goto c5
c3:
	m.StepsLeft = c - 1
	lz = Fn11088(m, eZ, 1, 64)
	a = m.M
	c = m.StepsLeft
	if lz == 0 {
		goto c9
	}
	lA = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e1 = lA
	goto c4
da:
	lM = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lM)
	goto c8
c6:
	m.StepsLeft = c - 1
	lH = Fn11088(m, eZ, 1, 64)
	a = m.M
	c = m.StepsLeft
	if lH == 0 {
		goto da
	}
	lI = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e3 = lI
	goto c7
db:
	lU = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(lU)
	lV = *(*int32)(unsafe.Add(a, uint32(b)+20))
	bP = lV
	goto cJ
cH:
	m.StepsLeft = c - 1
	lP = Fn11088(m, e4, 1, 64)
	a = m.M
	c = m.StepsLeft
	if lP == 0 {
		goto db
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e6 = lQ
	goto cI
dc:
	l5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+60)) = uint8(l5)
	goto cM
cK:
	m.StepsLeft = c - 1
	lX = Fn11088(m, e4, 1, 64)
	a = m.M
	c = m.StepsLeft
	if lX == 0 {
		goto dc
	}
	lY = *(*int32)(unsafe.Add(a, uint32(b)+20))
	e8 = lY
	goto cL
y:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+18)))
	me = md + 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+18)) = uint8(me)
	goto bu
bv:
	m.StepsLeft = c - 1
	Fn1062(m, fb)
	a = m.M
	c = m.StepsLeft
	goto bw
bx:
	m.StepsLeft = c - 1
	Fn1062(m, fc)
	a = m.M
	c = m.StepsLeft
	goto by
bz:
	m.StepsLeft = c - 1
	Fn1062(m, fd)
	a = m.M
	c = m.StepsLeft
	goto bA
w:
	bT = 1
	goto x
aS:
	m.StepsLeft = c - 1
	mk = Fn4327(m, f, Y, O, aD)
	a = m.M
	c = m.StepsLeft
	if mk != 0 {
		goto w
	}
	bT = 0
	goto x
m:
	bS = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+44)) = uint16(bS)
	fh = 12
	fi = f + fh
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = fi
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = bS
	ms = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ms
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fi
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bS
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e + fh
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = e + 24
	fj = e + 32
	fk = e + 20
	fl = e + 40
	m.StepsLeft = c - 1
	mt = Fn6854(m, f, O, Y, fj, fk, fl)
	a = m.M
	c = m.StepsLeft
	if mt != 0 {
		goto dd
	}
	fm = ay
de:
	mv = *(*int32)(unsafe.Add(a, uint32(e)+12))
	mw = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	my = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(mx))) = my
	fn = fm
	goto aV
aT:
	fg = bR + bQ<<3 + 16
	goto aU
dd:
	m.StepsLeft = c - 1
	mu = Fn4329(m, f, fj, fk, O, fl, aD)
	a = m.M
	c = m.StepsLeft
	fm = mu
	goto de
aM:
	fo = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	fs = *(*int64)(unsafe.Add(a, uint32(fo)+72))
	*(*int64)(unsafe.Add(a, uint32(fo)+72)) = -523986010112
	m.StepsLeft = c
	return fs
}
func Fn5612(m *base.Module, l0 int32) int32 {
	var d uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fF, cj, fG, aW, aa, fH, ck, aX, aY, cl, fI, cm, cn, co, cp, ab int32
	var ac, fJ, cq, ad, aZ, cr, fK, cs, ct, cu, cv, cw, cx, a0, a1, fL int32
	var fM, cy, cz, cA, cB, cC, cD, cE, a2, fN, cF, fO, a3, a4, fP, fQ int32
	var i, cG, cH, cI, j, cJ, cK, cL, cM, cN, cO, cP, cQ, cR, cS, ae int32
	var cT, h, fR, fS, fT, fU, fV, af, fW, fX, a5, fY, fZ, f0, z, f1 int32
	var f2, cU, cV, a6, ag, cW, f3, f4, cX, cY, a7, cZ, a8, f5, c0, f6 int32
	var ah, f7, f8, f9, c1, ai, ga, gb, gc, c2, c3, c4, c5, c6, c7, c8 int32
	var c9, da, db, dc, gd, a9, ba, ge, gf, gg, bb, bc, gh, gi, gj, bd int32
	var be, gk, gl, gm, gn, bf, bg, gp, gq, gr, bh, bi, gs, gt, gu, bj int32
	var bk, gv, gw, bl, gx, dd, bm, gy, de, bn, gz, df, dg, dh, di, dj int32
	var dk, gA, aj, gB, gC, gD, dl, dm, gE, D, gF, E, dn, do, dp, gG int32
	var dq, gH, gI, gJ, gK, F, dr, ds, dt, gL, du, gM, gN, gO, gP, G int32
	var dv, dw, dx, gQ, dy, gR, gS, gT, l, dz, n, dA, o, dB, gU, H int32
	var gV, I, dC, dD, dE, gW, dF, gX, gY, gZ, g0, J, dG, dH, dI, g1 int32
	var dJ, g2, g3, g4, g5, K, dK, dL, dM, g6, dN, g7, g8, g9, p, dO int32
	var q, dP, r, dQ, ha, L, hb, N, dR, dS, dT, hc, dU, hd, he, hf int32
	var hg, O, dV, dW, dX, hh, dY, hi, hj, hk, hl, P, dZ, d0, d1, hm int32
	var d2, hn, ho, hp, s, d3, t, d4, u, d5, d6, hq, ak, bo, hr, hs int32
	var ht, al, bp, hu, hv, hw, am, bq, hx, hy, hz, an, br, hA, hB, hC int32
	var ao, bs, hD, hE, hF, ap, bt, hG, hH, hI, aq, bu, hJ, hK, hL, ar int32
	var bv, hM, hN, hO, as, bw, hP, hQ, hR, at, bx, hS, hT, hU, au, by int32
	var hV, hW, hX, av, bz, hY, hZ, h0, aw, bA, h1, h2, h3, ax, bB, h4 int32
	var h5, h6, ay, bC, h7, h8, bD, d7, d8, d9, h9, az, bE, ia, ib, bF int32
	var ea, aA, g, eb, ic, ec, id, ie, ig, ih, ii, ed, ij, bG, v, aB int32
	var ee, ef, eg, aC, eh, ei, ej, ek, aD, el, bH, ik, em, en, eo, il int32
	var im, Q, bI, in, bJ, bK, io, ep, eq, ip, er, es, et, bL, iq, eu int32
	var ev, ir, aE, is, it, iu, iv, aF, bM, iw, ix, bN, ew, bO, e, ex int32
	var iy, iz, iA, iB, iC, ey, iD, ez, eA, iE, iF, eB, iG, bP, bQ, iH int32
	var eC, aG, eD, iI, f, eE, iJ, iK, iL, iM, iN, eF, iO, eG, eH, iP int32
	var iQ, eI, eJ, iR, iS, R, bR, iT, bS, bT, iU, eK, eL, iV, eM, eN int32
	var eO, bU, iW, eP, aH, iX, iY, eQ, bV, bW, eR, iZ, A, aI, i0, bX int32
	var i1, i2, i3, i4, i5, i6, i7, i8, i9, eS, aJ, ja, jb, eT, bY, bZ int32
	var eU, jc, B, aK, jd, b0, je, jf, jg, jh, ji, jj, jk, jl, jm, eV int32
	var b1, jn, jo, c, b2, eW, aL, aM, jp, jq, jr, eX, js, b3, eY, jt int32
	var ju, S, b4, jv, b5, b6, jw, eZ, e0, jx, e1, e2, e3, b7, e4, aN int32
	var aO, jy, jz, jA, e5, jB, b8, b9, e6, aP, aQ, jC, jD, jE, e7, jF int32
	var ca, e8, jG, jH, T, cb, jI, cc, cd, jJ, e9, fa, jK, fb, fc, fd int32
	var ce, fe, aR, aS, jL, jM, jN, ff, jO, cf, cg, fg, aT, aU, jP, jQ int32
	var jR, fh, jS, ch, fi, jT, jU, U, jV, V, fj, fk, fl, jW, fm, jX int32
	var jY, jZ, j0, W, X, fn, fo, fp, j1, fq, j2, j3, j4, j5, Y, Z int32
	var fr, fs, ft, j6, fu, j7, j8, j9, w, fv, x, fw, y, fx, C, fy int32
	var ka, fz, fA, kb, kc, fB, kd, ke, fC, kf, kg, kh, ki, ci, kj, kk int32
	var fD, kl int32
	var k, aV, fE int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = fF, fN, fT, fV, f2, f6, f9, gc, gx, gy, gz, gD, ii, ip, iq, iu
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = iz, iA, iB, iC, iD, iE, iK, iL, iM, iN, iO, iP, iV, iW, jr, jx
	_, _, _, _, _, _, _ = jA, jE, jK, jN, jR, kj, kl
	fF = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, _consts[23])), base.Ui32(int32(1))))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[24])))
	if cj != 0 {
		goto Y
	}
Z:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[25])))
	if 128 < fG {
		goto aa
	}
	aW = 0
ab:
	if aW == 0 {
		goto ac
	}
	fy = aW
ad:
	ka = m.G1
	fz = 40
	*(*int32)(unsafe.Add(a, uint32(ka+fz))) = fy
	fA = 8529987
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb+fz)))
	m.StepsLeft = b - 1
	fB = Fn927(m, kc)
	a = m.M
	b = m.StepsLeft
	kd = *(*int32)(unsafe.Add(a, _consts[26]))
	if kd < 0 {
		goto ae
	}
	m.StepsLeft = b - 1
	ke = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	fC = ke
af:
	kf = *(*int32)(unsafe.Add(a, _consts[27]))
	kg = *(*int32)(unsafe.Add(a, _consts[28]))
	kh = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if kh == 0 {
		goto ag
	}
	m.StepsLeft = b - 1
	ki = Fn1018(m, fA)
	a = m.M
	b = m.StepsLeft
	ci = 25925896
	m.StepsLeft = b - 1
	kj = Fn985(m, fA, ki, 1, ci)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, ci)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, ci)
	a = m.M
	b = m.StepsLeft
ag:
	m.StepsLeft = b - 1
	kk = Fn1018(m, fB)
	a = m.M
	b = m.StepsLeft
	fD = 25925896
	m.StepsLeft = b - 1
	kl = Fn985(m, fB, kk, 1, fD)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, fD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = kg
	*(*int32)(unsafe.Add(a, _consts[27])) = kf
	if base.B2i32(fC == 0) == 0 {
		goto ah
	}
ai:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
	goto Z
e:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	aW = 28
	goto ab
ac:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[30])))
	if aa != 0 {
		goto aj
	}
ak:
	co = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[31])))
	if co != 0 {
		goto al
	}
am:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[32])))
	if cp != 0 {
		goto an
	}
ao:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[33]))) = 0
	if ab != 0 {
		goto ap
	}
aq:
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[34]))) = 0
	if cv != 0 {
		goto ar
	}
as:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[35])))
	if cw != 0 {
		goto at
	}
au:
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[36]))) = 0
	if cx != 0 {
		goto av
	}
aw:
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[37]))) = 0
	if a0 != 0 {
		goto ax
	}
ay:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[38])))
	if cy != 0 {
		goto az
	}
aA:
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[39])))
	if cz != 0 {
		goto aB
	}
aC:
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[40])))
	if cA != 0 {
		goto aD
	}
aE:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[41])))
	if cB != 0 {
		goto aF
	}
aG:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[42])))
	if cC != 0 {
		goto aH
	}
aI:
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[43])))
	if cD != 0 {
		goto aJ
	}
aK:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[44])))
	if cE != 0 {
		goto aL
	}
aM:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[45])))
	fN = base.B2i32(128 < a2)
	if 128 < a2 {
		goto aN
	}
	cF = 0
aO:
	if 128 < a2 {
		C = cF
		goto a
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[46]))))
	if fO != 0 {
		goto k
	}
	a3 = l0 + 7144
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[47])))
	if a4 == a3 {
		goto k
	}
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(fP))) = a4
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48])))
	*(*int32)(unsafe.Add(a, uint32(a4)+4)) = fQ
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[48]))) = a3
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[47]))) = a3
k:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[49]))) = 0
	if i != 0 {
		goto aP
	}
aQ:
	j = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[50]))) = 0
	if j != 0 {
		goto aR
	}
aS:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[51])))
	if cM != 0 {
		goto aT
	}
aU:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[52])))
	if cN != 0 {
		goto aV
	}
aW:
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[53])))
	if cO != 0 {
		goto aX
	}
aY:
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[54])))
	if cP != 0 {
		goto aZ
	}
a0:
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[55])))
	if cQ != 0 {
		goto a1
	}
a2:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[56])))
	if cR != 0 {
		goto a3
	}
a4:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[57])))
	if cS != 0 {
		goto a5
	}
a6:
	ae = l0 + 5824
	cT = m.G0
	h = cT + -64
	m.G0 = h
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[58])))
	if fR == 0 {
		goto l
	}
	k = 0
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+56)) = k
	fS = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = k
	m.StepsLeft = b - 1
	fT = Fn3480(m, fS, cT+-48)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = k
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = k
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	*(*int64)(unsafe.Add(a, uint32(h))) = k
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = k
	m.StepsLeft = b - 1
	fV = Fn3480(m, fU, h)
	a = m.M
	b = m.StepsLeft
	af = 0
	m.StepsLeft = b - 1
	Fn3678(m, ae, ae, af)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn3678(m, ae, l0+5896, af)
	a = m.M
	b = m.StepsLeft
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	m.StepsLeft = b - 1
	Fn3489(m, fW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[58]))) = af
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[61]))) = af
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[62]))) = k
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[63]))))
	if fX == 1 {
		goto a7
	}
a8:
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[64]))) = aV
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[65]))) = aV
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[66]))) = aV
	*(*int64)(unsafe.Add(a, uint32(l0)+uint32(_consts[67]))) = aV
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68])))
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+uint32(_consts[69]))))
	if fY == 1 {
		goto a9
	}
	z = a5
ba:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+3184)))
	if f1 != 1 {
		goto l
	}
	f2 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(z)+3188)), base.Ui32(int32(1))))
	cU = *(*int32)(unsafe.Add(a, uint32(z)+112))
	cV = cU << 2
	a6 = *(*int32)(unsafe.Add(a, uint32(z)+108))
	if cU == 0 {
		a7 = a6
		goto m
	}
	ag = a6
	cW = cV
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(ag)))
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(f3)+16)))
	if f4 != 1 {
		a7 = ag
		goto m
	}
	cX = 4
	cY = cW - cX
	if cY != 0 {
		ag = ag + cX
		cW = cY
		goto bb
	}
n:
	f6 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(z)+3188)), base.Ui32(int32(1))))
l:
	m.G0 = h - -64
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[60]))) = 0
	if ah != 0 {
		goto bc
	}
bd:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[70])))
	if c1 != 4 {
		goto be
	}
bf:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[59]))) = 0
	if ai != 0 {
		goto bg
	}
bh:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[71])))
	if c2 != l0+6804 {
		goto bi
	}
bj:
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[72])))
	if c3 != 0 {
		goto bk
	}
bl:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[73])))
	if c4 != l0+6704 {
		goto bm
	}
bn:
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[74])))
	if c5 != 4 {
		goto bo
	}
bp:
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[75])))
	if c6 != 4 {
		goto bq
	}
br:
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[76])))
	if c7 != l0+6636 {
		goto bs
	}
bt:
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[77])))
	if c8 != 0 {
		goto bu
	}
bv:
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[78])))
	if c9 != 0 {
		goto bw
	}
bx:
	da = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[79])))
	if da != 4 {
		goto by
	}
bz:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[80])))
	if db != 0 {
		goto bA
	}
bB:
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[81])))
	if dc != 4 {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[82]))) = 25400100
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[83]))))
	if gd != 0 {
		goto o
	}
	a9 = l0 + 5764
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[84])))
	if ba == a9 {
		goto o
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(ge))) = ba
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[85])))
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = gf
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[85]))) = a9
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[84]))) = a9
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[86]))) = 25400100
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[87]))))
	if gg != 0 {
		goto p
	}
	bb = l0 + 5700
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88])))
	if bc == bb {
		goto p
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(gh))) = bc
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89])))
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = gi
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[89]))) = bb
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[88]))) = bb
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[90]))) = 25400100
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[91]))))
	if gj != 0 {
		goto q
	}
	bd = l0 + 5636
	be = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92])))
	if be == bd {
		goto q
	}
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(gk))) = be
	gl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93])))
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = gl
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[93]))) = bd
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[92]))) = bd
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))) = 25404632
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[95]))))
	if 3 <= uint32(gm) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[94]))) = 25400100
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[96]))))
	if gn != 0 {
		goto r
	}
	bf = l0 + 5516
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97])))
	if bg == bf {
		goto r
	}
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(gp))) = bg
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98])))
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = gq
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[98]))) = bf
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[97]))) = bf
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[99]))) = 25400100
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[100]))))
	if gr != 0 {
		goto s
	}
	bh = l0 + 5452
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101])))
	if bi == bh {
		goto s
	}
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(gs))) = bi
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102])))
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = gt
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[102]))) = bh
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[101]))) = bh
s:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[103]))) = 25400100
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[104]))))
	if gu != 0 {
		goto t
	}
	bj = l0 + 5380
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105])))
	if bk == bj {
		goto t
	}
	gv = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(gv))) = bk
	gw = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106])))
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = gw
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[106]))) = bj
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[105]))) = bj
t:
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[107])))
	gx = base.B2i32(128 < bl)
	if 128 < bl {
		goto bE
	}
	dd = 0
bF:
	if 128 < bl {
		C = dd
		goto a
	}
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[108])))
	gy = base.B2i32(128 < bm)
	if 128 < bm {
		goto bG
	}
	de = 0
bH:
	if 128 < bm {
		C = de
		goto a
	}
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[109])))
	gz = base.B2i32(128 < bn)
	if 128 < bn {
		goto bI
	}
	df = 0
bJ:
	if 128 < bn {
		C = df
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[110])))
	if dg != l0+5252 {
		goto bK
	}
bL:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[9])))
	if dh != l0+5196 {
		goto bM
	}
bN:
	di = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[111])))
	if di != l0+5152 {
		goto bO
	}
bP:
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[112])))
	if dj != l0+5108 {
		goto bQ
	}
bR:
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[113])))
	if dk != l0+5056 {
		goto bS
	}
bT:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[114]))))
	if gA != 0 {
		goto bU
	}
bV:
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[115]))) = 0
	if aj != 0 {
		goto bW
	}
bX:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[116])))
	if dl != l0+4324 {
		goto bY
	}
bZ:
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[117])))
	if dm != 0 {
		goto b0
	}
b1:
	gE = m.G0
	D = gE - 16
	m.G0 = D
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[118]))) = 0
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119])))
	if gF != 0 {
		goto u
	}
b2:
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[120])))
	if gK != 0 {
		goto v
	}
b3:
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[121])))
	if gP != 0 {
		goto w
	}
b4:
	m.G0 = D + 16
	l = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[122]))) = 0
	if l != 0 {
		goto b5
	}
b6:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123]))) = 0
	if n != 0 {
		goto b7
	}
b8:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = 0
	if o != 0 {
		goto b9
	}
ca:
	gU = m.G0
	H = gU - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[125]))) = 0
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if gV != 0 {
		goto x
	}
cb:
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	if g0 != 0 {
		goto y
	}
cc:
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	if g5 != 0 {
		goto z
	}
cd:
	m.G0 = H + 16
	p = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))) = 0
	if p != 0 {
		goto ce
	}
cf:
	q = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130]))) = 0
	if q != 0 {
		goto cg
	}
ch:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131]))) = 0
	if r != 0 {
		goto ci
	}
cj:
	ha = m.G0
	L = ha - 16
	m.G0 = L
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[132]))) = 0
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	if hb != 0 {
		goto A
	}
ck:
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if hg != 0 {
		goto B
	}
cl:
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
	if hl != 0 {
		goto C
	}
cm:
	m.G0 = L + 16
	s = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136]))) = 0
	if s != 0 {
		goto cn
	}
co:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137]))) = 0
	if t != 0 {
		goto cp
	}
cq:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138]))) = 0
	if u != 0 {
		goto cr
	}
cs:
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+3968))
	if d6 != 0 {
		goto ct
	}
cu:
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3956)))
	if hq != 0 {
		goto D
	}
	ak = l0 + 3948
	bo = *(*int32)(unsafe.Add(a, uint32(ak)))
	if bo == ak {
		goto D
	}
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+3952))
	*(*int32)(unsafe.Add(a, uint32(hr))) = bo
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+3952))
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = hs
	*(*int32)(unsafe.Add(a, uint32(l0)+3952)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+3948)) = ak
D:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3944)))
	if ht != 0 {
		goto E
	}
	al = l0 + 3936
	bp = *(*int32)(unsafe.Add(a, uint32(al)))
	if bp == al {
		goto E
	}
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+3940))
	*(*int32)(unsafe.Add(a, uint32(hu))) = bp
	hv = *(*int32)(unsafe.Add(a, uint32(l0)+3940))
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = hv
	*(*int32)(unsafe.Add(a, uint32(l0)+3940)) = al
	*(*int32)(unsafe.Add(a, uint32(l0)+3936)) = al
E:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3932)))
	if hw != 0 {
		goto F
	}
	am = l0 + 3924
	bq = *(*int32)(unsafe.Add(a, uint32(am)))
	if bq == am {
		goto F
	}
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+3928))
	*(*int32)(unsafe.Add(a, uint32(hx))) = bq
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+3928))
	*(*int32)(unsafe.Add(a, uint32(bq)+4)) = hy
	*(*int32)(unsafe.Add(a, uint32(l0)+3928)) = am
	*(*int32)(unsafe.Add(a, uint32(l0)+3924)) = am
F:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3920)))
	if hz != 0 {
		goto G
	}
	an = l0 + 3912
	br = *(*int32)(unsafe.Add(a, uint32(an)))
	if br == an {
		goto G
	}
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+3916))
	*(*int32)(unsafe.Add(a, uint32(hA))) = br
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+3916))
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = hB
	*(*int32)(unsafe.Add(a, uint32(l0)+3916)) = an
	*(*int32)(unsafe.Add(a, uint32(l0)+3912)) = an
G:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3908)))
	if hC != 0 {
		goto H
	}
	ao = l0 + 3900
	bs = *(*int32)(unsafe.Add(a, uint32(ao)))
	if bs == ao {
		goto H
	}
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+3904))
	*(*int32)(unsafe.Add(a, uint32(hD))) = bs
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+3904))
	*(*int32)(unsafe.Add(a, uint32(bs)+4)) = hE
	*(*int32)(unsafe.Add(a, uint32(l0)+3904)) = ao
	*(*int32)(unsafe.Add(a, uint32(l0)+3900)) = ao
H:
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3896)))
	if hF != 0 {
		goto I
	}
	ap = l0 + 3888
	bt = *(*int32)(unsafe.Add(a, uint32(ap)))
	if bt == ap {
		goto I
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+3892))
	*(*int32)(unsafe.Add(a, uint32(hG))) = bt
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+3892))
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = hH
	*(*int32)(unsafe.Add(a, uint32(l0)+3892)) = ap
	*(*int32)(unsafe.Add(a, uint32(l0)+3888)) = ap
I:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3884)))
	if hI != 0 {
		goto J
	}
	aq = l0 + 3876
	bu = *(*int32)(unsafe.Add(a, uint32(aq)))
	if bu == aq {
		goto J
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l0)+3880))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = bu
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+3880))
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = hK
	*(*int32)(unsafe.Add(a, uint32(l0)+3880)) = aq
	*(*int32)(unsafe.Add(a, uint32(l0)+3876)) = aq
J:
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3872)))
	if hL != 0 {
		goto K
	}
	ar = l0 + 3864
	bv = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bv == ar {
		goto K
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+3868))
	*(*int32)(unsafe.Add(a, uint32(hM))) = bv
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+3868))
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = hN
	*(*int32)(unsafe.Add(a, uint32(l0)+3868)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+3864)) = ar
K:
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3860)))
	if hO != 0 {
		goto L
	}
	as = l0 + 3852
	bw = *(*int32)(unsafe.Add(a, uint32(as)))
	if bw == as {
		goto L
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+3856))
	*(*int32)(unsafe.Add(a, uint32(hP))) = bw
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+3856))
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = hQ
	*(*int32)(unsafe.Add(a, uint32(l0)+3856)) = as
	*(*int32)(unsafe.Add(a, uint32(l0)+3852)) = as
L:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3848)))
	if hR != 0 {
		goto M
	}
	at = l0 + 3840
	bx = *(*int32)(unsafe.Add(a, uint32(at)))
	if bx == at {
		goto M
	}
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+3844))
	*(*int32)(unsafe.Add(a, uint32(hS))) = bx
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+3844))
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = hT
	*(*int32)(unsafe.Add(a, uint32(l0)+3844)) = at
	*(*int32)(unsafe.Add(a, uint32(l0)+3840)) = at
M:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3836)))
	if hU != 0 {
		goto N
	}
	au = l0 + 3828
	by = *(*int32)(unsafe.Add(a, uint32(au)))
	if by == au {
		goto N
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+3832))
	*(*int32)(unsafe.Add(a, uint32(hV))) = by
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+3832))
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = hW
	*(*int32)(unsafe.Add(a, uint32(l0)+3832)) = au
	*(*int32)(unsafe.Add(a, uint32(l0)+3828)) = au
N:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3824)))
	if hX != 0 {
		goto O
	}
	av = l0 + 3816
	bz = *(*int32)(unsafe.Add(a, uint32(av)))
	if bz == av {
		goto O
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+3820))
	*(*int32)(unsafe.Add(a, uint32(hY))) = bz
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+3820))
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = hZ
	*(*int32)(unsafe.Add(a, uint32(l0)+3820)) = av
	*(*int32)(unsafe.Add(a, uint32(l0)+3816)) = av
O:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3812)))
	if h0 != 0 {
		goto P
	}
	aw = l0 + 3804
	bA = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bA == aw {
		goto P
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+3808))
	*(*int32)(unsafe.Add(a, uint32(h1))) = bA
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+3808))
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = h2
	*(*int32)(unsafe.Add(a, uint32(l0)+3808)) = aw
	*(*int32)(unsafe.Add(a, uint32(l0)+3804)) = aw
P:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3800)))
	if h3 != 0 {
		goto Q
	}
	ax = l0 + 3792
	bB = *(*int32)(unsafe.Add(a, uint32(ax)))
	if bB == ax {
		goto Q
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+3796))
	*(*int32)(unsafe.Add(a, uint32(h4))) = bB
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+3796))
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = h5
	*(*int32)(unsafe.Add(a, uint32(l0)+3796)) = ax
	*(*int32)(unsafe.Add(a, uint32(l0)+3792)) = ax
Q:
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3788)))
	if h6 != 0 {
		goto R
	}
	ay = l0 + 3780
	bC = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bC == ay {
		goto R
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+3784))
	*(*int32)(unsafe.Add(a, uint32(h7))) = bC
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+3784))
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = h8
	*(*int32)(unsafe.Add(a, uint32(l0)+3784)) = ay
	*(*int32)(unsafe.Add(a, uint32(l0)+3780)) = ay
R:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+3752))
	*(*int32)(unsafe.Add(a, uint32(l0)+3752)) = 0
	if bD != 0 {
		goto cv
	}
cw:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+3728))
	if d8 != 4 {
		goto cx
	}
cy:
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+3716))
	if d9 != 4 {
		goto cz
	}
cA:
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3712)))
	if h9 != 0 {
		goto S
	}
	az = l0 + 3704
	bE = *(*int32)(unsafe.Add(a, uint32(az)))
	if bE == az {
		goto S
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+3708))
	*(*int32)(unsafe.Add(a, uint32(ia))) = bE
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+3708))
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = ib
	*(*int32)(unsafe.Add(a, uint32(l0)+3708)) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+3704)) = az
S:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+3440))
	ea = *(*int32)(unsafe.Add(a, uint32(l0)+3444))
	if ea != 0 {
		goto cB
	}
	bG = bF
cC:
	if l0+3452 != bG {
		goto cD
	}
cE:
	v = l0 + 976
	aB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ee = 0
	ef = *(*int32)(unsafe.Add(a, _consts[139]))
	eg = *(*int32)(unsafe.Add(a, _consts[4]))
	if base.B2i32(aB == ee)|base.B2i32(aB == ef)|base.B2i32(aB == eg) == ee {
		goto cF
	}
cG:
	aC = *(*int32)(unsafe.Add(a, uint32(v)+8))
	eh = 0
	if base.B2i32(aC == eh)|base.B2i32(ef == aC)|base.B2i32(eg == aC) == eh {
		goto cH
	}
cI:
	ei = *(*int32)(unsafe.Add(a, uint32(v)+2280))
	if ei != 8 {
		goto cJ
	}
cK:
	ej = *(*int32)(unsafe.Add(a, uint32(v)+2256))
	if ej != l0+3244 {
		goto cL
	}
cM:
	ek = *(*int32)(unsafe.Add(a, uint32(v)+2240))
	if ek != l0+3228 {
		goto cN
	}
cO:
	aD = *(*int32)(unsafe.Add(a, uint32(v)+48))
	el = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if el == 0 {
		goto T
	}
	bH = aD
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(bH+32))))
	if uint32(ik) < 3 {
		goto cQ
	}
	goto e
a:
	fy = C
	goto ad
aj:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+uint32(_consts[140]))))
	ck = int32(1) << (uint(32-fH) % 32)
	aX = aa
	aY = ck<<2 + aa + 16
	cl = ck
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = *(*int32)(unsafe.Add(a, uint32(aX)))
	if uint32(fI) < 2 {
		goto U
	}
	cm = *(*int32)(unsafe.Add(a, uint32(aY)))
	if cm == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, cm)
	a = m.M
	b = m.StepsLeft
U:
	cn = cl - 1
	if cn != 0 {
		aX = aX + 4
		aY = aY + 48
		cl = cn
		goto cR
	}
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto ak
al:
	m.StepsLeft = b - 1
	Fn1062(m, co)
	a = m.M
	b = m.StepsLeft
	goto am
an:
	m.StepsLeft = b - 1
	Fn1062(m, cp)
	a = m.M
	b = m.StepsLeft
	goto ao
ap:
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if ac != 0 {
		goto cS
	}
cT:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	goto aq
cS:
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(ab))))
	cq = int32(1) << (uint(32-fJ) % 32)
	ad = cq<<2 + ac + 8
	aZ = ac
	cr = cq
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(aZ)))
	if uint32(fK) < 2 {
		goto V
	}
	cs = *(*int32)(unsafe.Add(a, uint32(ad)))
	ct = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = ct
	if cs == ct {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
V:
	cu = cr - 1
	if cu != 0 {
		ad = ad + 12
		aZ = aZ + 4
		cr = cu
		goto cU
	}
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto cT
ar:
	m.StepsLeft = b - 1
	Fn1062(m, cv)
	a = m.M
	b = m.StepsLeft
	goto as
at:
	m.StepsLeft = b - 1
	Fn1062(m, cw)
	a = m.M
	b = m.StepsLeft
	goto au
av:
	m.StepsLeft = b - 1
	Fn1062(m, cx)
	a = m.M
	b = m.StepsLeft
	goto aw
ax:
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if a1 != 0 {
		goto cV
	}
cW:
	m.StepsLeft = b - 1
	Fn1062(m, a0)
	a = m.M
	b = m.StepsLeft
	goto ay
cV:
	fL = *(*int32)(unsafe.Add(a, uint32(a1)))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	m.StepsLeft = b - 1
	m.T0[fM].(func(*base.Module, int32))(m, a1)
	a = m.M
	b = m.StepsLeft
	goto cW
az:
	m.StepsLeft = b - 1
	Fn1062(m, cy)
	a = m.M
	b = m.StepsLeft
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
	goto aC
aD:
	m.StepsLeft = b - 1
	Fn1062(m, cA)
	a = m.M
	b = m.StepsLeft
	goto aE
aF:
	m.StepsLeft = b - 1
	Fn1062(m, cB)
	a = m.M
	b = m.StepsLeft
	goto aG
aH:
	m.StepsLeft = b - 1
	Fn1062(m, cC)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	m.StepsLeft = b - 1
	Fn1062(m, cD)
	a = m.M
	b = m.StepsLeft
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn1062(m, cE)
	a = m.M
	b = m.StepsLeft
	goto aM
aN:
	cF = 28
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn2610(m, i)
	a = m.M
	b = m.StepsLeft
	cG = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	if cG != 0 {
		goto cX
	}
cY:
	cH = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	if cH != 0 {
		goto cZ
	}
c0:
	cI = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = 0
	if cI != 0 {
		goto c1
	}
c2:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto aQ
cX:
	m.StepsLeft = b - 1
	Fn2133(m, cG)
	a = m.M
	b = m.StepsLeft
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn2133(m, cH)
	a = m.M
	b = m.StepsLeft
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn2133(m, cI)
	a = m.M
	b = m.StepsLeft
	goto c2
aR:
	m.StepsLeft = b - 1
	Fn2610(m, j)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	if cJ != 0 {
		goto c3
	}
c4:
	cK = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
	if cK != 0 {
		goto c5
	}
c6:
	cL = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = 0
	if cL != 0 {
		goto c7
	}
c8:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto aS
c3:
	m.StepsLeft = b - 1
	Fn2133(m, cJ)
	a = m.M
	b = m.StepsLeft
	goto c4
c5:
	m.StepsLeft = b - 1
	Fn2133(m, cK)
	a = m.M
	b = m.StepsLeft
	goto c6
c7:
	m.StepsLeft = b - 1
	Fn2133(m, cL)
	a = m.M
	b = m.StepsLeft
	goto c8
aT:
	m.StepsLeft = b - 1
	Fn1062(m, cM)
	a = m.M
	b = m.StepsLeft
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn1062(m, cO)
	a = m.M
	b = m.StepsLeft
	goto aY
aZ:
	m.StepsLeft = b - 1
	Fn1062(m, cP)
	a = m.M
	b = m.StepsLeft
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn1062(m, cQ)
	a = m.M
	b = m.StepsLeft
	goto a2
a3:
	m.StepsLeft = b - 1
	Fn1062(m, cR)
	a = m.M
	b = m.StepsLeft
	goto a4
a5:
	m.StepsLeft = b - 1
	Fn1062(m, cS)
	a = m.M
	b = m.StepsLeft
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[141]))) = 0
	goto a8
a9:
	fZ = 0
	*(*uint16)(unsafe.Add(a, uint32(a5)+uint32(_consts[142]))) = uint16(fZ)
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[68])))
	z = f0
	goto ba
m:
	cZ = cV + a6
	if a7 == cZ {
		goto n
	}
	a8 = a7
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(a8)))
	m.StepsLeft = b - 1
	Fn3679(m, ae, f5)
	a = m.M
	b = m.StepsLeft
	c0 = a8 + 4
	if c0 != cZ {
		a8 = c0
		goto c9
	}
	goto n
bc:
	f7 = *(*int32)(unsafe.Add(a, uint32(ah)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+8))
	m.StepsLeft = b - 1
	f9 = m.T0[f8].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto bd
be:
	m.StepsLeft = b - 1
	Fn1062(m, c1)
	a = m.M
	b = m.StepsLeft
	goto bf
bg:
	ga = *(*int32)(unsafe.Add(a, uint32(ai)))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+8))
	m.StepsLeft = b - 1
	gc = m.T0[gb].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto bh
bi:
	m.StepsLeft = b - 1
	Fn1062(m, c2)
	a = m.M
	b = m.StepsLeft
	goto bj
bk:
	m.StepsLeft = b - 1
	Fn1062(m, c3)
	a = m.M
	b = m.StepsLeft
	goto bl
bm:
	m.StepsLeft = b - 1
	Fn1062(m, c4)
	a = m.M
	b = m.StepsLeft
	goto bn
bo:
	m.StepsLeft = b - 1
	Fn1062(m, c5)
	a = m.M
	b = m.StepsLeft
	goto bp
bq:
	m.StepsLeft = b - 1
	Fn1062(m, c6)
	a = m.M
	b = m.StepsLeft
	goto br
bs:
	m.StepsLeft = b - 1
	Fn1062(m, c7)
	a = m.M
	b = m.StepsLeft
	goto bt
bu:
	m.StepsLeft = b - 1
	Fn1062(m, c8)
	a = m.M
	b = m.StepsLeft
	goto bv
bw:
	m.StepsLeft = b - 1
	Fn1062(m, c9)
	a = m.M
	b = m.StepsLeft
	goto bx
by:
	m.StepsLeft = b - 1
	Fn1062(m, da)
	a = m.M
	b = m.StepsLeft
	goto bz
bA:
	m.StepsLeft = b - 1
	Fn1062(m, db)
	a = m.M
	b = m.StepsLeft
	goto bB
bC:
	m.StepsLeft = b - 1
	Fn1062(m, dc)
	a = m.M
	b = m.StepsLeft
	goto bD
bE:
	dd = 28
	goto bF
bG:
	de = 28
	goto bH
bI:
	df = 28
	goto bJ
bK:
	m.StepsLeft = b - 1
	Fn1062(m, dg)
	a = m.M
	b = m.StepsLeft
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
	goto bN
bO:
	m.StepsLeft = b - 1
	Fn1062(m, di)
	a = m.M
	b = m.StepsLeft
	goto bP
bQ:
	m.StepsLeft = b - 1
	Fn1062(m, dj)
	a = m.M
	b = m.StepsLeft
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn1062(m, dk)
	a = m.M
	b = m.StepsLeft
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn3776(m, l0+4400)
	a = m.M
	b = m.StepsLeft
	goto bV
bW:
	gB = *(*int32)(unsafe.Add(a, uint32(aj)))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)))
	m.StepsLeft = b - 1
	gD = m.T0[gC].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn1062(m, dl)
	a = m.M
	b = m.StepsLeft
	goto bZ
b0:
	m.StepsLeft = b - 1
	Fn1062(m, dm)
	a = m.M
	b = m.StepsLeft
	goto b1
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124])))
	dn = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = dn
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124]))) = do
	if dp != 0 {
		goto da
	}
	dq = do
db:
	if dq == 0 {
		goto dc
	}
dd:
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[143])))
	gI = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[143]))) = gH + (E - gI)
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, E)
	a = m.M
	b = m.StepsLeft
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119])))
	if gJ != 0 {
		goto u
	}
	goto b2
da:
	m.StepsLeft = b - 1
	Fn2133(m, dp)
	a = m.M
	b = m.StepsLeft
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[124])))
	dq = gG
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[119]))) = 0
	goto dd
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123])))
	dr = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123]))) = dr
	ds = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F))) = dr
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123]))) = ds
	if dt != 0 {
		goto de
	}
	du = ds
df:
	if du == 0 {
		goto dg
	}
dh:
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[143])))
	gN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[143]))) = gM + (F - gN)
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, F)
	a = m.M
	b = m.StepsLeft
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[120])))
	if gO != 0 {
		goto v
	}
	goto b3
de:
	m.StepsLeft = b - 1
	Fn2133(m, dt)
	a = m.M
	b = m.StepsLeft
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[123])))
	du = gL
	goto df
dg:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[120]))) = 0
	goto dh
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[122])))
	dv = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[122]))) = dv
	dw = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G))) = dv
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[122])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[122]))) = dw
	if dx != 0 {
		goto di
	}
	dy = dw
dj:
	if dy == 0 {
		goto dk
	}
dl:
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[143])))
	gS = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[143]))) = gR + (G - gS)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, G)
	a = m.M
	b = m.StepsLeft
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[121])))
	if gT != 0 {
		goto w
	}
	goto b4
di:
	m.StepsLeft = b - 1
	Fn2133(m, dx)
	a = m.M
	b = m.StepsLeft
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[122])))
	dy = gQ
	goto dj
dk:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[121]))) = 0
	goto dl
b5:
	if l != 0 {
		goto dm
	}
dn:
	goto b6
dm:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + 16
	dz = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if dz != 0 {
		goto do
	}
dp:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto dn
do:
	m.StepsLeft = b - 1
	Fn2133(m, dz)
	a = m.M
	b = m.StepsLeft
	goto dp
b7:
	if n != 0 {
		goto dq
	}
dr:
	goto b8
dq:
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 16
	dA = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	if dA != 0 {
		goto ds
	}
dt:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn2133(m, dA)
	a = m.M
	b = m.StepsLeft
	goto dt
b9:
	if o != 0 {
		goto du
	}
dv:
	goto ca
du:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + 16
	dB = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	if dB != 0 {
		goto dw
	}
dx:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn2133(m, dB)
	a = m.M
	b = m.StepsLeft
	goto dx
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	dC = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131]))) = dC
	dD = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(I))) = dC
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131]))) = dD
	if dE != 0 {
		goto dy
	}
	dF = dD
dz:
	if dF == 0 {
		goto dA
	}
dB:
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[144])))
	gY = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[144]))) = gX + (I - gY)
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, I)
	a = m.M
	b = m.StepsLeft
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126])))
	if gZ != 0 {
		goto x
	}
	goto cb
dy:
	m.StepsLeft = b - 1
	Fn2133(m, dE)
	a = m.M
	b = m.StepsLeft
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[131])))
	dF = gW
	goto dz
dA:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[126]))) = 0
	goto dB
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	dG = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130]))) = dG
	dH = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(J))) = dG
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130]))) = dH
	if dI != 0 {
		goto dC
	}
	dJ = dH
dD:
	if dJ == 0 {
		goto dE
	}
dF:
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[144])))
	g3 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[144]))) = g2 + (J - g3)
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, J)
	a = m.M
	b = m.StepsLeft
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127])))
	if g4 != 0 {
		goto y
	}
	goto cc
dC:
	m.StepsLeft = b - 1
	Fn2133(m, dI)
	a = m.M
	b = m.StepsLeft
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[130])))
	dJ = g1
	goto dD
dE:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[127]))) = 0
	goto dF
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))) = dK
	dL = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = dK
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129]))) = dL
	if dM != 0 {
		goto dG
	}
	dN = dL
dH:
	if dN == 0 {
		goto dI
	}
dJ:
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[144])))
	g8 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[144]))) = g7 + (K - g8)
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, K)
	a = m.M
	b = m.StepsLeft
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128])))
	if g9 != 0 {
		goto z
	}
	goto cd
dG:
	m.StepsLeft = b - 1
	Fn2133(m, dM)
	a = m.M
	b = m.StepsLeft
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[129])))
	dN = g6
	goto dH
dI:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[128]))) = 0
	goto dJ
ce:
	if p != 0 {
		goto dK
	}
dL:
	goto cf
dK:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p + 16
	dO = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	if dO != 0 {
		goto dM
	}
dN:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto dL
dM:
	m.StepsLeft = b - 1
	Fn2133(m, dO)
	a = m.M
	b = m.StepsLeft
	goto dN
cg:
	if q != 0 {
		goto dO
	}
dP:
	goto ch
dO:
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + 16
	dP = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(q))) = 0
	if dP != 0 {
		goto dQ
	}
dR:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto dP
dQ:
	m.StepsLeft = b - 1
	Fn2133(m, dP)
	a = m.M
	b = m.StepsLeft
	goto dR
ci:
	if r != 0 {
		goto dS
	}
dT:
	goto cj
dS:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = r + 16
	dQ = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r))) = 0
	if dQ != 0 {
		goto dU
	}
dV:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto dT
dU:
	m.StepsLeft = b - 1
	Fn2133(m, dQ)
	a = m.M
	b = m.StepsLeft
	goto dV
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	dR = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138]))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(N))) = dR
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138]))) = dS
	if dT != 0 {
		goto dW
	}
	dU = dS
dX:
	if dU == 0 {
		goto dY
	}
dZ:
	hd = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[145])))
	he = *(*int32)(unsafe.Add(a, uint32(N)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[145]))) = hd + (N - he)
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, N)
	a = m.M
	b = m.StepsLeft
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133])))
	if hf != 0 {
		goto A
	}
	goto ck
dW:
	m.StepsLeft = b - 1
	Fn2133(m, dT)
	a = m.M
	b = m.StepsLeft
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[138])))
	dU = hc
	goto dX
dY:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[133]))) = 0
	goto dZ
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137])))
	dV = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137]))) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = dV
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137]))) = dW
	if dX != 0 {
		goto d0
	}
	dY = dW
d1:
	if dY == 0 {
		goto d2
	}
d3:
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[145])))
	hj = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[145]))) = hi + (O - hj)
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, O)
	a = m.M
	b = m.StepsLeft
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134])))
	if hk != 0 {
		goto B
	}
	goto cl
d0:
	m.StepsLeft = b - 1
	Fn2133(m, dX)
	a = m.M
	b = m.StepsLeft
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[137])))
	dY = hh
	goto d1
d2:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[134]))) = 0
	goto d3
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	dZ = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136]))) = dZ
	d0 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = dZ
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136]))) = d0
	if d1 != 0 {
		goto d4
	}
	d2 = d0
d5:
	if d2 == 0 {
		goto d6
	}
d7:
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[145])))
	ho = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[145]))) = hn + (P - ho)
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, P)
	a = m.M
	b = m.StepsLeft
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135])))
	if hp != 0 {
		goto C
	}
	goto cm
d4:
	m.StepsLeft = b - 1
	Fn2133(m, d1)
	a = m.M
	b = m.StepsLeft
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[136])))
	d2 = hm
	goto d5
d6:
	*(*int32)(unsafe.Add(a, uint32(l0)+uint32(_consts[135]))) = 0
	goto d7
cn:
	if s != 0 {
		goto d8
	}
d9:
	goto co
d8:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = s + 16
	d3 = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = 0
	if d3 != 0 {
		goto ea
	}
eb:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn2133(m, d3)
	a = m.M
	b = m.StepsLeft
	goto eb
cp:
	if t != 0 {
		goto ec
	}
ed:
	goto cq
ec:
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = t + 16
	d4 = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(t))) = 0
	if d4 != 0 {
		goto ee
	}
ef:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto ed
ee:
	m.StepsLeft = b - 1
	Fn2133(m, d4)
	a = m.M
	b = m.StepsLeft
	goto ef
cr:
	if u != 0 {
		goto eg
	}
eh:
	goto cs
eg:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = u + 16
	d5 = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*int32)(unsafe.Add(a, uint32(u))) = 0
	if d5 != 0 {
		goto ei
	}
ej:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto eh
ei:
	m.StepsLeft = b - 1
	Fn2133(m, d5)
	a = m.M
	b = m.StepsLeft
	goto ej
ct:
	m.StepsLeft = b - 1
	Fn1062(m, d6)
	a = m.M
	b = m.StepsLeft
	goto cu
cv:
	d7 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if d7 != 4 {
		goto ek
	}
el:
	m.StepsLeft = b - 1
	Fn1062(m, bD)
	a = m.M
	b = m.StepsLeft
	goto cw
ek:
	m.StepsLeft = b - 1
	Fn1062(m, d7)
	a = m.M
	b = m.StepsLeft
	goto el
cx:
	m.StepsLeft = b - 1
	Fn1062(m, d8)
	a = m.M
	b = m.StepsLeft
	goto cy
cz:
	m.StepsLeft = b - 1
	Fn1062(m, d9)
	a = m.M
	b = m.StepsLeft
	goto cA
cB:
	aA = bF
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
	if g != 0 {
		goto en
	}
eo:
	ed = aA + 4
	if uint32(ed) < uint32(bF+ea<<2) {
		aA = ed
		goto em
	}
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+3440))
	bG = ij
	goto cC
en:
	eb = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if eb != 4 {
		goto ep
	}
eq:
	ic = *(*int32)(unsafe.Add(a, uint32(g)+52))
	m.StepsLeft = b - 1
	Fn1062(m, ic)
	a = m.M
	b = m.StepsLeft
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = ec
	fE = 0
	*(*int64)(unsafe.Add(a, uint32(g)+52)) = fE
	id = *(*int32)(unsafe.Add(a, uint32(g)+36))
	m.StepsLeft = b - 1
	Fn1062(m, id)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ec
	*(*int64)(unsafe.Add(a, uint32(g)+36)) = fE
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if 5 <= uint32(ie) {
		goto e
	}
	ig = *(*int32)(unsafe.Add(a, uint32(g)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+52))
	m.StepsLeft = b - 1
	ii = m.T0[ih].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn1062(m, eb)
	a = m.M
	b = m.StepsLeft
	goto eq
cD:
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn964(m, aB)
	a = m.M
	b = m.StepsLeft
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn964(m, aC)
	a = m.M
	b = m.StepsLeft
	goto cI
cJ:
	m.StepsLeft = b - 1
	Fn1062(m, ei)
	a = m.M
	b = m.StepsLeft
	goto cK
cL:
	m.StepsLeft = b - 1
	Fn1062(m, ej)
	a = m.M
	b = m.StepsLeft
	goto cM
cN:
	m.StepsLeft = b - 1
	Fn1062(m, ek)
	a = m.M
	b = m.StepsLeft
	goto cO
T:
	if aD != 2176 {
		goto er
	}
es:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+940))
	if en != l0+952 {
		goto et
	}
eu:
	eo = l0 + 884
	il = *(*int32)(unsafe.Add(a, uint32(eo)))
	if il == 0 {
		goto f
	}
	im = *(*int32)(unsafe.Add(a, uint32(eo)+12))
	if im == 0 {
		goto f
	}
	Q = l0 + 896
ev:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(Q)))
	in = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(Q))), base.Ui32(bI), base.Ui32(bI|-2147483648)))
	if bI != in {
		goto ev
	}
	bJ = l0 + 892
ew:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	io = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bJ))), base.Ui32(bK), base.Ui32(bK+1)))
	if bK != io {
		goto ew
	}
	ep = 2147483647
	eq = 0
	ip = base.AtomicNotify(m, bJ, eq, ep)
	er = *(*int32)(unsafe.Add(a, uint32(Q)))
	if er&ep == eq {
		goto f
	}
	es = er
ex:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, Q, 0, es)
	a = m.M
	b = m.StepsLeft
	et = *(*int32)(unsafe.Add(a, uint32(Q)))
	if et&2147483647 != 0 {
		es = et
		goto ex
	}
f:
	bL = *(*int32)(unsafe.Add(a, uint32(l0+860)))
	iq = base.B2i32(128 < bL)
	if 128 < bL {
		goto ey
	}
	eu = 0
ez:
	if 128 < bL {
		C = eu
		goto a
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l0)+844))
	if ev != 12 {
		goto eA
	}
eB:
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	if ir != 0 {
		goto eC
	}
eD:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+748))
	*(*int32)(unsafe.Add(a, uint32(l0)+748)) = 0
	if aE != 0 {
		goto eE
	}
eF:
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+700)))
	if iv != 0 {
		goto W
	}
	aF = l0 + 692
	bM = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bM == aF {
		goto W
	}
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	*(*int32)(unsafe.Add(a, uint32(iw))) = bM
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+696))
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = ix
	*(*int32)(unsafe.Add(a, uint32(l0)+696)) = aF
	*(*int32)(unsafe.Add(a, uint32(l0)+692)) = aF
W:
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	ew = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if ew != 0 {
		goto eG
	}
	bP = bN
eH:
	if l0+608 != bP {
		goto eI
	}
eJ:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+520))
	if bQ != 0 {
		goto eK
	}
eL:
	eJ = l0 + 464
	iR = *(*int32)(unsafe.Add(a, uint32(eJ)))
	if iR == 0 {
		goto g
	}
	iS = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	if iS == 0 {
		goto g
	}
	R = l0 + 476
eM:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(R)))
	iT = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(R))), base.Ui32(bR), base.Ui32(bR|-2147483648)))
	if bR != iT {
		goto eM
	}
	bS = l0 + 472
eN:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(bS)))
	iU = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bS))), base.Ui32(bT), base.Ui32(bT+1)))
	if bT != iU {
		goto eN
	}
	eK = 2147483647
	eL = 0
	iV = base.AtomicNotify(m, bS, eL, eK)
	eM = *(*int32)(unsafe.Add(a, uint32(R)))
	if eM&eK == eL {
		goto g
	}
	eN = eM
eO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, R, 0, eN)
	a = m.M
	b = m.StepsLeft
	eO = *(*int32)(unsafe.Add(a, uint32(R)))
	if eO&2147483647 != 0 {
		eN = eO
		goto eO
	}
g:
	bU = *(*int32)(unsafe.Add(a, uint32(l0+440)))
	iW = base.B2i32(128 < bU)
	if 128 < bU {
		goto eP
	}
	eP = 0
eQ:
	if 128 < bU {
		C = eP
		goto a
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if aH != 0 {
		goto eR
	}
eS:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+392))
	if aJ != 0 {
		goto eT
	}
eU:
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+336))
	*(*int32)(unsafe.Add(a, uint32(l0)+336)) = 0
	if b1 != 0 {
		goto eV
	}
eW:
	c = l0 + 88
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if eW != 0 {
		goto eX
	}
	b3 = b2
eY:
	if b3 != 16 {
		goto eZ
	}
e0:
	eY = l0 + 240
	jt = *(*int32)(unsafe.Add(a, uint32(eY)))
	if jt == 0 {
		goto h
	}
	ju = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	if ju == 0 {
		goto h
	}
	S = l0 + 252
e1:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(S)))
	jv = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(S))), base.Ui32(b4), base.Ui32(b4|-2147483648)))
	if b4 != jv {
		goto e1
	}
	b5 = l0 + 248
e2:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)))
	jw = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(b5))), base.Ui32(b6), base.Ui32(b6+1)))
	if b6 != jw {
		goto e2
	}
	eZ = 2147483647
	e0 = 0
	jx = base.AtomicNotify(m, b5, e0, eZ)
	e1 = *(*int32)(unsafe.Add(a, uint32(S)))
	if e1&eZ == e0 {
		goto h
	}
	e2 = e1
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, S, 0, e2)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(S)))
	if e3&2147483647 != 0 {
		e2 = e3
		goto e3
	}
h:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if e4 != 0 {
		goto e4
	}
	b8 = b7
e5:
	if b8 != 4 {
		goto e6
	}
e7:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if e6 != 0 {
		goto e8
	}
	ca = b9
e9:
	if ca != 4 {
		goto fa
	}
fb:
	e8 = l0 + 168
	jG = *(*int32)(unsafe.Add(a, uint32(e8)))
	if jG == 0 {
		goto i
	}
	jH = *(*int32)(unsafe.Add(a, uint32(e8)+12))
	if jH == 0 {
		goto i
	}
	T = l0 + 180
fc:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(T)))
	jI = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(T))), base.Ui32(cb), base.Ui32(cb|-2147483648)))
	if cb != jI {
		goto fc
	}
	cc = l0 + 176
fd:
	d++
	if d&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	jJ = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(cc))), base.Ui32(cd), base.Ui32(cd+1)))
	if cd != jJ {
		goto fd
	}
	e9 = 2147483647
	fa = 0
	jK = base.AtomicNotify(m, cc, fa, e9)
	fb = *(*int32)(unsafe.Add(a, uint32(T)))
	if fb&e9 == fa {
		goto i
	}
	fc = fb
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn1032(m, T, 0, fc)
	a = m.M
	b = m.StepsLeft
	fd = *(*int32)(unsafe.Add(a, uint32(T)))
	if fd&2147483647 != 0 {
		fc = fd
		goto fe
	}
i:
	ce = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fe = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if fe != 0 {
		goto ff
	}
	cf = ce
fg:
	if cf != 4 {
		goto fh
	}
fi:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	fg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if fg != 0 {
		goto fj
	}
	ch = cg
fk:
	if ch != 4 {
		goto fl
	}
fm:
	fi = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if fi != 0 {
		goto fn
	}
fo:
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	m.StepsLeft = b - 1
	Fn1062(m, jT)
	a = m.M
	b = m.StepsLeft
	jU = m.G0
	U = jU - 16
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if jV != 0 {
		goto X
	}
fp:
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j0 != 0 {
		goto fq
	}
fr:
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j5 != 0 {
		goto fs
	}
ft:
	m.G0 = U + 16
	w = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if w != 0 {
		goto fu
	}
fv:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if x != 0 {
		goto fw
	}
fx:
	y = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if y != 0 {
		goto fy
	}
fz:
	m.StepsLeft = b
	return l0
cQ:
	em = bH + 2176
	if uint32(em) < uint32(aD+el*2176) {
		bH = em
		goto cP
	}
	goto T
er:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto es
et:
	m.StepsLeft = b - 1
	Fn1062(m, en)
	a = m.M
	b = m.StepsLeft
	goto eu
ey:
	eu = 28
	goto ez
eA:
	m.StepsLeft = b - 1
	Fn1062(m, ev)
	a = m.M
	b = m.StepsLeft
	goto eB
eC:
	m.StepsLeft = b - 1
	Fn6431(m, l0+752)
	a = m.M
	b = m.StepsLeft
	goto eD
eE:
	is = *(*int32)(unsafe.Add(a, uint32(aE)))
	it = *(*int32)(unsafe.Add(a, uint32(is)))
	m.StepsLeft = b - 1
	iu = m.T0[it].(func(*base.Module, int32) int32)(m, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto eF
eG:
	bO = bN
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(bO+8)))
	if e == 0 {
		goto j
	}
	ex = 1
	iy = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(ex)))
	if iy != ex {
		goto j
	}
	m.StepsLeft = b - 1
	iz = Fn5928(m, e+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iA = Fn5928(m, e+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iB = Fn5928(m, e+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iC = Fn5928(m, e+60)
	a = m.M
	b = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(e)+56))
	if ey != 0 {
		goto fB
	}
fC:
	m.StepsLeft = b - 1
	ez = Fn932(m, e+20)
	a = m.M
	b = m.StepsLeft
	if ez == 0 {
		goto fD
	}
	iF = m.G1
	*(*int32)(unsafe.Add(a, uint32(iF+40))) = ez
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
fE:
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	bP = iG
	goto eH
j:
	eB = bO + 16
	if uint32(eB) < uint32(bN+ew<<4) {
		bO = eB
		goto fA
	}
	goto fE
fF:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto j
fB:
	if uint32(ey) <= 2 {
		goto fG
	}
fH:
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	goto fC
fG:
	m.StepsLeft = b - 1
	iD = Fn5928(m, e+48)
	a = m.M
	b = m.StepsLeft
	goto fH
fD:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if 8 <= uint32(eA) {
		goto fI
	}
	m.StepsLeft = b - 1
	iE = Fn5928(m, e+8)
	a = m.M
	b = m.StepsLeft
fJ:
	goto fF
fI:
	if uint32(eA) < 11 {
		goto fJ
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
eI:
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	goto eJ
eK:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+512)))
	eC = int32(1) << (uint(32-iH) % 32)
	aG = bQ
	eD = eC
fK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iI = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(iI) < 2 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(aG+eC<<2)))
	if f == 0 {
		goto d
	}
	eE = 1
	iJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(eE)))
	if iJ != eE {
		goto d
	}
	m.StepsLeft = b - 1
	iK = Fn5928(m, f+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iL = Fn5928(m, f+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iM = Fn5928(m, f+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	iN = Fn5928(m, f+60)
	a = m.M
	b = m.StepsLeft
	eF = *(*int32)(unsafe.Add(a, uint32(f)+56))
	if eF != 0 {
		goto fL
	}
fM:
	m.StepsLeft = b - 1
	eG = Fn932(m, f+20)
	a = m.M
	b = m.StepsLeft
	if eG == 0 {
		goto fN
	}
	iQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(iQ+40))) = eG
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
fO:
	m.StepsLeft = b - 1
	Fn1062(m, bQ)
	a = m.M
	b = m.StepsLeft
	goto eL
d:
	eI = eD - 1
	if eI != 0 {
		aG = aG + 4
		eD = eI
		goto fK
	}
	goto fO
fP:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto d
fL:
	if uint32(eF) <= 2 {
		goto fQ
	}
fR:
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 0
	goto fM
fQ:
	m.StepsLeft = b - 1
	iO = Fn5928(m, f+48)
	a = m.M
	b = m.StepsLeft
	goto fR
fN:
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(f)+16)))
	if 8 <= uint32(eH) {
		goto fS
	}
	m.StepsLeft = b - 1
	iP = Fn5928(m, f+8)
	a = m.M
	b = m.StepsLeft
fT:
	goto fP
fS:
	if uint32(eH) < 11 {
		goto fT
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
eP:
	eP = 28
	goto eQ
eR:
	iX = m.G1
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+408)))
	eQ = int32(1) << (uint(32-iY) % 32)
	bV = aH
	bW = aH + eQ<<2
	eR = eQ
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(bV)))
	if uint32(iZ) < 2 {
		goto b
	}
	A = *(*int32)(unsafe.Add(a, uint32(bW)))
	if A == 0 {
		goto b
	}
	aI = A & -1048576
	i0 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if i0 != 0 {
		goto b
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	i1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bX)+8))))
	if i1 == 0 {
		goto b
	}
	i2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI+int32(uint32(A)>>6)&16380-192)))))
	if int32(uint32(i2)>>(uint(int32(uint32(A)>>3))%32))&1 != 0 {
		goto b
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+16)))
	if i3 == 1 {
		goto fV
	}
fW:
	i7 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(A&-4096)+4)))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, i7, A, i9)
	a = m.M
	b = m.StepsLeft
b:
	eS = eR - 1
	if eS != 0 {
		bV = bV + 4
		bW = bW + 12
		eR = eS
		goto fU
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto eS
fV:
	i4 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+68))
	i6 = *(*int32)(unsafe.Add(a, uint32(iX+172)))
	if i5 != i6 {
		goto b
	}
	goto fW
eT:
	ja = m.G1
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+384)))
	eT = int32(1) << (uint(32-jb) % 32)
	bY = aJ
	bZ = aJ + eT<<2
	eU = eT
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jc = *(*int32)(unsafe.Add(a, uint32(bY)))
	if uint32(jc) < 2 {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if B == 0 {
		goto c
	}
	aK = B & -1048576
	jd = *(*int32)(unsafe.Add(a, uint32(aK)))
	if jd != 0 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	je = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b0)+8))))
	if je == 0 {
		goto c
	}
	jf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK+int32(uint32(B)>>6)&16380-192)))))
	if int32(uint32(jf)>>(uint(int32(uint32(B)>>3))%32))&1 != 0 {
		goto c
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+16)))
	if jg == 1 {
		goto fY
	}
fZ:
	jk = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(B&-4096)+4)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl<<2)+uint32(_consts[6])))
	m.StepsLeft = b - 1
	Fn3508(m, jk, B, jm)
	a = m.M
	b = m.StepsLeft
c:
	eV = eU - 1
	if eV != 0 {
		bY = bY + 4
		bZ = bZ + 12
		eU = eV
		goto fX
	}
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
	goto eU
fY:
	jh = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)+68))
	jj = *(*int32)(unsafe.Add(a, uint32(ja+172)))
	if ji != jj {
		goto c
	}
	goto fZ
eV:
	jn = *(*int32)(unsafe.Add(a, uint32(b1)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+4))
	m.StepsLeft = b - 1
	m.T0[jo].(func(*base.Module, int32))(m, b1)
	a = m.M
	b = m.StepsLeft
	goto eW
eX:
	aL = b2
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)))
	*(*int32)(unsafe.Add(a, uint32(aL))) = 0
	if aM != 0 {
		goto f1
	}
f2:
	eX = aL + 16
	if uint32(eX) < uint32(b2+eW<<4) {
		aL = eX
		goto f0
	}
	js = *(*int32)(unsafe.Add(a, uint32(c)+204))
	b3 = js
	goto eY
f1:
	jp = *(*int32)(unsafe.Add(a, uint32(aM)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp)))
	m.StepsLeft = b - 1
	jr = m.T0[jq].(func(*base.Module, int32) int32)(m, aM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto f2
eZ:
	m.StepsLeft = b - 1
	Fn1062(m, b3)
	a = m.M
	b = m.StepsLeft
	goto e0
e4:
	aN = b7
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	*(*int32)(unsafe.Add(a, uint32(aN))) = 0
	if aO != 0 {
		goto f4
	}
f5:
	e5 = aN + 4
	if uint32(e5) < uint32(b7+e4<<2) {
		aN = e5
		goto f3
	}
	jB = *(*int32)(unsafe.Add(a, uint32(c)+140))
	b8 = jB
	goto e5
f4:
	jy = *(*int32)(unsafe.Add(a, uint32(aO)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	m.StepsLeft = b - 1
	jA = m.T0[jz].(func(*base.Module, int32) int32)(m, aO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto f5
e6:
	m.StepsLeft = b - 1
	Fn1062(m, b8)
	a = m.M
	b = m.StepsLeft
	goto e7
e8:
	aP = b9
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
	if aQ != 0 {
		goto f7
	}
f8:
	e7 = aP + 4
	if uint32(e7) < uint32(b9+e6<<2) {
		aP = e7
		goto f6
	}
	jF = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ca = jF
	goto e9
f7:
	jC = *(*int32)(unsafe.Add(a, uint32(aQ)))
	jD = *(*int32)(unsafe.Add(a, uint32(jC)))
	m.StepsLeft = b - 1
	jE = m.T0[jD].(func(*base.Module, int32) int32)(m, aQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto f8
fa:
	m.StepsLeft = b - 1
	Fn1062(m, ca)
	a = m.M
	b = m.StepsLeft
	goto fb
ff:
	aR = ce
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	*(*int32)(unsafe.Add(a, uint32(aR))) = 0
	if aS != 0 {
		goto ga
	}
gb:
	ff = aR + 4
	if uint32(ff) < uint32(ce+fe<<2) {
		aR = ff
		goto f9
	}
	jO = *(*int32)(unsafe.Add(a, uint32(c)+68))
	cf = jO
	goto fg
ga:
	jL = *(*int32)(unsafe.Add(a, uint32(aS)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	m.StepsLeft = b - 1
	jN = m.T0[jM].(func(*base.Module, int32) int32)(m, aS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
	goto gb
fh:
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
	goto fi
fj:
	aT = cg
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	*(*int32)(unsafe.Add(a, uint32(aT))) = 0
	if aU != 0 {
		goto gd
	}
ge:
	fh = aT + 4
	if uint32(fh) < uint32(cg+fg<<2) {
		aT = fh
		goto gc
	}
	jS = *(*int32)(unsafe.Add(a, uint32(c)+56))
	ch = jS
	goto fk
gd:
	jP = *(*int32)(unsafe.Add(a, uint32(aU)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	m.StepsLeft = b - 1
	jR = m.T0[jQ].(func(*base.Module, int32) int32)(m, aU)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto ge
fl:
	m.StepsLeft = b - 1
	Fn1062(m, ch)
	a = m.M
	b = m.StepsLeft
	goto fm
fn:
	m.StepsLeft = b - 1
	Fn1062(m, fi)
	a = m.M
	b = m.StepsLeft
	goto fo
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = fj
	fk = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int32)(unsafe.Add(a, uint32(V))) = fj
	fl = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = fk
	if fl != 0 {
		goto gf
	}
	fm = fk
gg:
	if fm == 0 {
		goto gh
	}
gi:
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	jY = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = jX + (V - jY)
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, V)
	a = m.M
	b = m.StepsLeft
	jZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if jZ != 0 {
		goto X
	}
	goto fp
gf:
	m.StepsLeft = b - 1
	Fn2133(m, fl)
	a = m.M
	b = m.StepsLeft
	jW = *(*int32)(unsafe.Add(a, uint32(l0)))
	fm = jW
	goto gg
gh:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto gi
fq:
	W = l0 + 8
gj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)))
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = fn
	fo = *(*int32)(unsafe.Add(a, uint32(X)))
	*(*int32)(unsafe.Add(a, uint32(X))) = fn
	fp = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(W))) = fo
	if fp != 0 {
		goto gk
	}
	fq = fo
gl:
	if fq == 0 {
		goto gm
	}
gn:
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j3 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j2 + (X - j3)
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, X)
	a = m.M
	b = m.StepsLeft
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if j4 != 0 {
		goto gj
	}
	goto fr
gk:
	m.StepsLeft = b - 1
	Fn2133(m, fp)
	a = m.M
	b = m.StepsLeft
	j1 = *(*int32)(unsafe.Add(a, uint32(W)))
	fq = j1
	goto gl
gm:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto gn
fs:
	Y = l0 + 16
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	fr = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = fr
	fs = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = fr
	ft = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = fs
	if ft != 0 {
		goto gq
	}
	fu = fs
gr:
	if fu == 0 {
		goto gs
	}
gt:
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j8 = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = j7 + (Z - j8)
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, Z)
	a = m.M
	b = m.StepsLeft
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if j9 != 0 {
		goto gp
	}
	goto ft
gq:
	m.StepsLeft = b - 1
	Fn2133(m, ft)
	a = m.M
	b = m.StepsLeft
	j6 = *(*int32)(unsafe.Add(a, uint32(Y)))
	fu = j6
	goto gr
gs:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
	goto gt
fu:
	if w != 0 {
		goto gu
	}
gv:
	goto fv
gu:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = w + 16
	fv = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	if fv != 0 {
		goto gw
	}
gx:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto gv
gw:
	m.StepsLeft = b - 1
	Fn2133(m, fv)
	a = m.M
	b = m.StepsLeft
	goto gx
fw:
	if x != 0 {
		goto gy
	}
gz:
	goto fx
gy:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = x + 16
	fw = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	if fw != 0 {
		goto gA
	}
gB:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto gz
gA:
	m.StepsLeft = b - 1
	Fn2133(m, fw)
	a = m.M
	b = m.StepsLeft
	goto gB
fy:
	if y != 0 {
		goto gC
	}
gD:
	goto fz
gC:
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = y + 16
	fx = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = 0
	if fx != 0 {
		goto gE
	}
gF:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto gD
gE:
	m.StepsLeft = b - 1
	Fn2133(m, fx)
	a = m.M
	b = m.StepsLeft
	goto gF
ae:
	fC = 0
	goto af
ah:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto ai
}
func Fn7176(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var gr uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var at, gs, c, cQ, gt, cR, gu, gv, gw, cS, cT, bl, gx, gy, bm, gz int32
	var cU, cV, h, cW, gA, x, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK int32
	var cX, gL, cY, cZ, c0, gM, gN, gO, au, aa, av, gP, bn, aw, Q, bo int32
	var ax, gQ, bp, bq, c1, gR, v, c2, gS, gT, gU, c3, ay, az, gV, br int32
	var aA, ab, bs, aB, gW, bt, bu, bv, c4, bw, gX, bx, c5, gY, gZ, g0 int32
	var g1, aC, g2, g3, aD, g4, g5, aE, g6, aF, g7, by, aG, c6, g8, c7 int32
	var c8, aH, g9, c9, da, db, dc, bz, bA, bB, bC, bD, ha, bE, aI, hb int32
	var bF, bG, hc, aJ, hd, he, dd, de, hf, hg, df, hh, hi, dg, hj, hk int32
	var hl, hm, bH, hn, ho, dh, hp, di, hq, i, hr, g, dj, hs, ac, ht int32
	var bI, dk, dl, dm, hu, dn, hv, hw, ad, bJ, do, dp, dq, hx, dr, hy int32
	var hz, ae, bK, ds, dt, du, hA, dv, hB, bL, R, hC, bM, hD, bN, hE int32
	var hF, f, s, dw, D, dx, hG, dy, dz, hH, hI, dA, hJ, hK, dB, hL int32
	var hM, hN, hO, bO, hP, hQ, dC, hR, hS, bP, dD, hT, hU, bQ, dE, dF int32
	var hV, r, hW, dG, hX, bR, dH, dI, dJ, aK, hY, bS, dK, dL, dM, aL int32
	var hZ, h0, bT, dN, h1, S, h2, T, dO, bU, dP, dQ, dR, k, dS, dT int32
	var h3, bV, dU, dV, h4, dW, dX, dY, dZ, d0, d1, d2, d3, bW, h5, aM int32
	var d4, l, d5, d6, h6, bX, d7, d8, h7, d9, ea, eb, ec, ed, ee, af int32
	var y, E, ef, eg, eh, ei, ag, ah, h8, ej, h9, ia, ib, ic, id, ie int32
	var ig, ih, aN, ek, bY, el, ii, bZ, em, ij, ik, il, im, b0, en, z int32
	var in, b1, ai, t, eo, b2, ep, eq, io, aO, aP, b3, er, b4, U, ip int32
	var es, iq, ir, V, F, aQ, et, b5, is, b6, b7, it, iu, iv, iw, ix int32
	var iy, iz, iA, aR, b8, iB, b9, eu, iC, ev, aS, ew, ca, iD, cb, iE int32
	var iF, iG, iH, iI, iJ, iK, iL, aT, cc, ex, ey, ez, W, iM, iN, eA int32
	var eB, eC, aU, eD, eE, eF, eG, iO, iP, X, aV, iQ, eH, eI, A, cd int32
	var B, aW, ce, aX, eJ, iR, cf, iS, iT, iU, iV, cg, iW, iX, iY, eK int32
	var iZ, eL, G, aj, eM, ch, eN, ci, cj, i0, eO, eP, eQ, ck, eR, eS int32
	var eT, eU, cl, aY, i1, eV, eW, eX, eY, aZ, i2, eZ, cm, i3, i4, i5 int32
	var i6, e0, a0, i7, a1, H, I, Y, cn, co, i8, e1, e2, i9, ja, jb int32
	var jc, cp, a2, e3, e, a3, a4, e4, jd, e5, ak, je, jf, e6, e7, Z int32
	var jg, cq, e8, jh, e9, ji, jj, cr, fa, C, fb, j, jk, jl, jm, jn int32
	var jo, jp, jq, jr, cs, fc, js, jt, ct, fd, cu, ju, fe, jv, cv, jw int32
	var jx, jy, jz, jA, J, jB, cw, cx, ff, jC, jD, jE, jF, jG, cy, fg int32
	var fh, a5, jH, d, fi, fj, n, fk, fl, jI, cz, fm, fn, jJ, fo, fp int32
	var fq, fr, cA, fs, cB, ft, jK, jL, fu, o, fv, fw, jM, cC, fx, fy int32
	var jN, fz, fA, fB, fC, cD, fD, K, jO, fE, fF, fG, jP, cE, jQ, fH int32
	var fI, jR, fJ, p, a6, fK, fL, fM, jS, cF, jT, fN, jU, fO, jV, jW int32
	var cG, fP, fQ, fR, jX, fS, jY, jZ, cH, j0, j1, j2, j3, fT, q, a7 int32
	var fU, fV, fW, j4, cI, j5, fX, j6, fY, fZ, j7, a8, j8, j9, ka, kb int32
	var f0, f1, f2, a9, f3, kc, ba, kd, f4, ke, bb, kf, kg, kh, ki, bc int32
	var kj, f5, kk, bd, kl, u, al, am, be, km, kn, ko, kp, f6, an, bf int32
	var cJ, f7, w, bg, kq, kr, ks, f8, f9, cK, cL, ao, ap, kt, bh, ku int32
	var cM, ga, aq, bi, cN, kv, gb, kw, gc, kx, bj, gd, ge, ky, L, kz int64
	var gf, kA, N, gg, kB, gh, cO, kC, kD, bk, kE, cP, gi, gj, kF, O int64
	var gk, gl, kG, P, gm, gn, kH, ar, gp, gq, kI, as, kJ int64
	_, _, _, _, _, _, _ = gQ, gW, hb, hn, hp, hP, hR
	at = 0
	gs = m.G0
	c = gs - 512
	m.G0 = c
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cQ == at {
		goto az
	}
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	gu = *(*int32)(unsafe.Add(a, uint32(cR)+288))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+344))
	gw = *(*int32)(unsafe.Add(a, uint32(l0+gv)+176))
	cS = 16
	cT = *(*int32)(unsafe.Add(a, uint32(gw+cS)))
	bl = *(*int32)(unsafe.Add(a, uint32(cT+cS)))
	gx = *(*int32)(unsafe.Add(a, uint32(cT)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)))
	bm = *(*int32)(unsafe.Add(a, uint32(gy)))
	if base.B2i32(bm == 25454080)|base.B2i32(bm == 25454032)|base.B2i32(bm == 25454056) != 0 {
		goto aA
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if gz != 0 {
		goto aB
	}
	cU = 24
aC:
	cV = bl + cU
aD:
	if cV != cQ {
		goto aE
	}
	h = cR
aF:
	cW = c + 508
	gA = m.G0
	x = gA - 48
	m.G0 = x
	gB = *(*int32)(unsafe.Add(a, uint32(h)+320))
	if uint32(l2) < uint32(gB) {
		goto aG
	}
	gD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if gD == 2 {
		goto aH
	}
	gI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+308))))
	if gI != 0 {
		goto aI
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h)+300))
	gL = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if uint32(gL-1) < 2 {
		au = cX
		goto c
	}
h:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b:
	kt = m.G0
	bh = kt - 16
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(bh))) = ao
	m.StepsLeft = b - 1
	ku = Fn10873(m, 8584077, bh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = ku
	base.Wasm_trap_unreachable()
	for {
	}
i:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.G0 = cK + 512
	m.StepsLeft = b
	return cL
k:
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(w)+496)))
	if kq != 0 {
		goto aJ
	}
aK:
	f8 = *(*int32)(unsafe.Add(a, uint32(w)+472))
	f9 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+472)) = f9
	if f8 == f9 {
		cK = w
		cL = bg
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, f8)
	a = m.M
	b = m.StepsLeft
	cK = w
	cL = bg
	goto j
l:
	f7 = *(*int32)(unsafe.Add(a, uint32(an)+316))
	if f7 == cJ {
		w = an
		bg = bf
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, f7)
	a = m.M
	b = m.StepsLeft
	w = an
	bg = bf
	goto k
d:
	km = *(*int32)(unsafe.Add(a, uint32(u)+240))
	kn = *(*int32)(unsafe.Add(a, uint32(u)+244))
	*(*int32)(unsafe.Add(a, uint32(km))) = kn
	*(*int32)(unsafe.Add(a, uint32(u)+256)) = 25520200
	ko = *(*int32)(unsafe.Add(a, uint32(u)+260))
	kp = *(*int32)(unsafe.Add(a, uint32(u)+264))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kp
	f6 = *(*int32)(unsafe.Add(a, uint32(u)+268))
	if f6 == be {
		an = u
		bf = al
		cJ = am
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, f6)
	a = m.M
	b = m.StepsLeft
	an = u
	bf = al
	cJ = am
	goto l
aL:
	f5 = 0
	kk = m.G0
	bd = kk - 16
	m.G0 = bd
	*(*int32)(unsafe.Add(a, uint32(bd)+4)) = f5
	*(*int32)(unsafe.Add(a, uint32(bd))) = f5
	m.StepsLeft = b - 1
	kl = Fn10873(m, 8584077, bd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = kl
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	ki = m.G0
	bc = ki - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = e2
	*(*int32)(unsafe.Add(a, uint32(bc))) = I
	m.StepsLeft = b - 1
	kj = Fn10873(m, 8584077, bc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = kj
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25517672
	kg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(kg))) = kh
	u = c
	al = cg
	am = z
	be = X
	goto d
aO:
	f4 = 0
	ke = m.G0
	bb = ke - 16
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = f4
	*(*int32)(unsafe.Add(a, uint32(bb))) = f4
	m.StepsLeft = b - 1
	kf = Fn10873(m, 8584077, bb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = kf
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	kc = m.G0
	ba = kc - 16
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(ba))) = B
	m.StepsLeft = b - 1
	kd = Fn10873(m, 8584077, ba)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = kd
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
H:
	f3 = 0
	m.StepsLeft = b - 1
	Fn11038(m, l1, 402, f3, 3)
	a = m.M
	b = m.StepsLeft
	cK = c
	cL = f3
	goto j
aE:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607208
	base.Wasm_trap_unreachable()
	for {
	}
az:
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	h = gt
	goto aF
aA:
	cV = bl
	goto aD
aB:
	cU = 96
	goto aC
aR:
	dG = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if dG != 0 {
		goto aS
	}
aT:
	aK = *(*int32)(unsafe.Add(a, uint32(r)+164))
	if aK == 0 {
		goto I
	}
	hY = *(*int32)(unsafe.Add(a, uint32(r)+160))
	bS = hY
	dK = aK << 3
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = *(*int64)(unsafe.Add(a, uint32(bS)))
	gc = kw & 510
	if base.B2i32(gc == 210)|base.B2i32(gc == 232) != 0 {
		goto H
	}
	dL = 8
	dM = dK - dL
	if dM != 0 {
		bS = bS + dL
		dK = dM
		goto aU
	}
	aL = r + 160
	switch aK {
	case 0:
		goto I
	case 1:
		goto aV
	default:
	}
	bT = aL | 2
aW:
	dN = bT & 3
	if 2 <= uint32(dN) {
		goto aX
	}
	S = at
aY:
	if aK == 1 {
		goto aZ
	}
	bj = base.I64_extend_i32_u(aL | 2)
a0:
	T = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+496)) = uint8(T)
	*(*uint8)(unsafe.Add(a, uint32(c)+476)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = T
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = bj
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bj
	dO = base.I32_wrap_i64(bj)
	switch dO&3 - 1 {
	case 0:
		goto a1
	case 1:
		goto a2
	case 2:
		goto i
	default:
		dP = S
	}
a3:
	dQ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dQ
	af = dQ
	y = dP
e:
	E = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if E == 0 {
		goto J
	}
	ef = 1
	eg = 0
	if E == eg {
		ag = eg
		goto K
	}
	gg = base.I64_extend_i32_u(E) * base.I64_extend_i32_u(ef)
	eh = base.I32_wrap_i64(gg)
	if uint32(E|ef) < 65536 {
		ag = eh
		goto K
	}
	if base.I32_wrap_i64(int64(uint64(gg)>>32)) != 0 {
		goto a4
	}
	ei = eh
a5:
	ag = ei
K:
	m.StepsLeft = b - 1
	ah = Fn1061(m, ag)
	a = m.M
	b = m.StepsLeft
	if ah == 0 {
		goto L
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(ah-4))))
	ej = 0
	if base.B2i32(h8&3 == ej)|base.B2i32(ag == ej) != 0 {
		goto L
	}
	base.MemoryFill(m, ah, int32(0), ag)
L:
	if ah == 0 {
		goto a6
	}
	bY = ah
a7:
	el = *(*int32)(unsafe.Add(a, uint32(c)+472))
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = bY
	if el != 0 {
		goto a8
	}
	bZ = bY
a9:
	em = 0
	if af&base.B2i32(bZ != em) != 0 {
		goto ba
	}
	if bZ == 0 {
		w = c
		bg = em
		goto k
	}
J:
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = 0
	b0 = 1
	en = l1 | b0
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = en
	z = c + 336
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = z
	in = *(*int32)(unsafe.Add(a, uint32(r)+20))
	b1 = in + y
	if uint32(b1) <= uint32(b0) {
		goto bb
	}
	ai = b1
bc:
	if 9 <= uint32(b1) {
		goto bd
	}
	eA = z
	eB = at
be:
	eC = 4
	aU = eA + eB<<(uint(eC)%32)
	eD = aU + ai<<(uint(eC)%32)
	eE = aU + 16
	if uint32(eE) < uint32(eD) {
		goto bf
	}
	eF = eE
bg:
	eG = (eF+(aU^-1))&-16 + 16
	if eG != 0 {
		goto bh
	}
bi:
	iO = *(*int32)(unsafe.Add(a, uint32(c)+320))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = iO + ai
	iP = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + 260
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 25520200
	X = c + 280
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = X
	aV = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = iP
	iQ = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + 240
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = l1 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = iQ
	eH = 0 - y
	eI = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if eH == eI {
		e = c
		a3 = z
		a4 = X
		goto M
	}
	A = c + 268
	cd = 0
	B = cd
	aW = eI
	ce = cd
	aX = cd
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if uint32(eJ) <= uint32(B) {
		goto aP
	}
	iR = *(*int32)(unsafe.Add(a, uint32(c)+316))
	cf = iR + ce
	if B == aW {
		goto bk
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if uint32(B) < uint32(iT) {
		goto bl
	}
	gh = -523986010112
bm:
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = gh
	if uint32(aW) <= uint32(B) {
		ao = B
		ap = aW
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cO = *(*int64)(unsafe.Add(a, uint32(iV+aX)))
	*(*int64)(unsafe.Add(a, uint32(c)+232)) = cO
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cO
	cg = 0
	m.StepsLeft = b - 1
	iW = Fn7431(m, l1, c+248, c+16, cf, 1)
	a = m.M
	b = m.StepsLeft
	if iW == cg {
		u = c
		al = cg
		am = z
		be = X
		goto d
	}
	if 237 < uint64(cO&510) {
		goto N
	}
	iX = *(*int32)(unsafe.Add(a, uint32(cf)))
	iY = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(aV))) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = iX
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25517672
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = iY
	eK = *(*int32)(unsafe.Add(a, uint32(c)+272))
	iZ = *(*int32)(unsafe.Add(a, uint32(c)+276))
	if eK == iZ {
		goto bn
	}
	eZ = eK
bo:
	cm = eZ + 1
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = cm
	if cm == 0 {
		goto aO
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+268))
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(i3+cm<<2-4))) = i4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25517672
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(i5))) = i6
N:
	e0 = B + 1
	a0 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(e0) < uint32(a0+y) {
		B = e0
		aW = a0
		ce = ce + 16
		aX = aX + 8
		goto bj
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if i7 == 0 {
		e = c
		a3 = z
		a4 = X
		goto M
	}
	if a0 != eH {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = 0
	e = c
	a3 = z
	a4 = X
M:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = l1
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if e4 != 0 {
		goto br
	}
	e5 = 0
bs:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = e5
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+132))
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = ak
	if ak != 0 {
		goto bt
	}
	e7 = 0
bu:
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = e7
	Z = l1 + 1212
	jg = *(*int32)(unsafe.Add(a, uint32(l1)+1212))
	if Z == jg {
		goto bv
	}
	e9 = 0
bw:
	ji = 256
	*(*uint16)(unsafe.Add(a, uint32(e)+57)) = uint16(ji)
	kD = *(*int64)(unsafe.Add(a, uint32(l1)+1224))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = kD
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+1232)))
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(jj)
	if e9 != 0 {
		goto bx
	}
by:
	C = 0
	fb = l1 + 1224
	*(*uint8)(unsafe.Add(a, uint32(fb)+8)) = uint8(C)
	bk = 0
	*(*int64)(unsafe.Add(a, uint32(fb))) = bk
	j = e + 24
	*(*int32)(unsafe.Add(a, uint32(l1)+132)) = j
	*(*int64)(unsafe.Add(a, uint32(e)+60)) = bk
	*(*int32)(unsafe.Add(a, uint32(e)+96)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = en
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = C
	*(*int32)(unsafe.Add(a, uint32(e)+224)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+216)) = bk
	*(*uint8)(unsafe.Add(a, uint32(e)+160)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(e)+152)) = C
	*(*int64)(unsafe.Add(a, uint32(e)+144)) = bk
	*(*int32)(unsafe.Add(a, uint32(l1)+136)) = j
	jk = *(*int32)(unsafe.Add(a, uint32(l1)+124))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = jk
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = e + 104
	*(*int32)(unsafe.Add(a, uint32(l1)+124)) = j
	jl = *(*int32)(unsafe.Add(a, uint32(e)+316))
	jm = *(*int32)(unsafe.Add(a, uint32(e)+508))
	m.StepsLeft = b - 1
	jn = m.T0[jm].(func(*base.Module, int32, int32) int32)(m, jl, l0)
	a = m.M
	b = m.StepsLeft
	jo = *(*int32)(unsafe.Add(a, uint32(j)))
	jp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(jo)+136)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(j)))
	jr = *(*int32)(unsafe.Add(a, uint32(j)+44))
	*(*int32)(unsafe.Add(a, uint32(jq)+124)) = jr
	cs = *(*int32)(unsafe.Add(a, uint32(j)+200))
	if cs == C {
		goto O
	}
	fc = 1
	js = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(cs))), base.Ui32(fc)))
	if js != fc {
		goto O
	}
	m.StepsLeft = b - 1
	jt = Fn7094(m, cs)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, jt)
	a = m.M
	b = m.StepsLeft
O:
	ct = *(*int32)(unsafe.Add(a, uint32(j)+60))
	fd = *(*int32)(unsafe.Add(a, uint32(j)+64))
	if fd != 0 {
		goto bz
	}
	cv = ct
bA:
	if e+104 != cv {
		goto bB
	}
bC:
	m.StepsLeft = b - 1
	Fn6919(m, e+72, 0)
	a = m.M
	b = m.StepsLeft
	jw = *(*int32)(unsafe.Add(a, uint32(j)))
	jx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(jw)+132)) = jx
	jy = *(*int32)(unsafe.Add(a, uint32(j)))
	jz = *(*int32)(unsafe.Add(a, uint32(j)+28))
	*(*int32)(unsafe.Add(a, uint32(jy)+1228)) = jz
	jA = *(*int32)(unsafe.Add(a, uint32(j)+24))
	J = *(*int32)(unsafe.Add(a, uint32(j)))
	jB = *(*int32)(unsafe.Add(a, uint32(J)+1212))
	cw = J + 1212
	if jB == cw {
		goto bD
	}
bE:
	*(*int32)(unsafe.Add(a, uint32(J)+1224)) = jA
	jC = *(*int32)(unsafe.Add(a, uint32(j)))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(j)+32)))
	*(*uint8)(unsafe.Add(a, uint32(jC)+1232)) = uint8(jD)
	m.StepsLeft = b - 1
	Fn5188(m, e+44)
	a = m.M
	b = m.StepsLeft
	if jn == 0 {
		u = e
		al = C
		am = a3
		be = a4
		goto d
	}
	jE = *(*int32)(unsafe.Add(a, uint32(e)+320))
	if jE == 0 {
		goto aL
	}
	jF = *(*int32)(unsafe.Add(a, uint32(l3)))
	jG = *(*int32)(unsafe.Add(a, uint32(e)+316))
	cy = 0
	*(*uint8)(unsafe.Add(a, uint32(e+31))) = uint8(cy)
	*(*uint16)(unsafe.Add(a, uint32(e)+29)) = uint16(cy)
	fg = *(*int32)(unsafe.Add(a, uint32(e)+472))
	*(*uint8)(unsafe.Add(a, uint32(e)+28)) = uint8(base.B2i32(fg != cy))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = fg
	kE = *(*int64)(unsafe.Add(a, uint32(e)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = kE
	cP = *(*int64)(unsafe.Add(a, uint32(e)+464))
	fh = e + 8
	a5 = jF - 16
	jH = m.G0
	d = jH - 112
	m.G0 = d
	if cP&3 == 0 {
		goto bF
	}
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = cP
	fi = base.I32_wrap_i64(cP)
	switch fi&3 - 1 {
	case 0:
		goto bG
	case 1:
		goto bH
	case 2:
		goto i
	default:
	}
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 510
	gi = 0
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = gi
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = gi
	K = 0
f:
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(fh)+4)))
	if jO == 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	fE = Fn1190(m, l1)
	a = m.M
	b = m.StepsLeft
	fF = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = fF
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = fE
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 44
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = fG
	if fE == 0 {
		goto bJ
	}
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l1 + 52
	jP = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = jP
	cE = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if K == cE {
		goto m
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if jQ != 3 {
		goto m
	}
	gm = *(*int64)(unsafe.Add(a, uint32(d)+80))
	if uint64(gm&510) < 238 {
		goto bK
	}
	fH = int32(uint32(base.I32_wrap_i64(gm)) >> 1)
bL:
	switch fH&255 - 111 {
	case 0, 16:
		fI = -4
		goto P
	default:
	case 13, 14, 15:
		goto bM
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	bP = *(*int32)(unsafe.Add(a, uint32(hS)+288))
	dD = *(*int32)(unsafe.Add(a, uint32(bP)+40))
	if uint32(dD) <= uint32(l2) {
		ao = l2
		ap = dD
		goto b
	}
	hT = *(*int32)(unsafe.Add(a, uint32(bP)+36))
	hU = *(*int32)(unsafe.Add(a, uint32(hT+l2<<2)))
	bQ = hU & 16777215
	dE = *(*int32)(unsafe.Add(a, uint32(bP)+32))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+24))
	if uint32(dF) <= uint32(bQ) {
		ao = bQ
		ap = dF
		goto b
	}
	hV = *(*int32)(unsafe.Add(a, uint32(dE)+20))
	r = *(*int32)(unsafe.Add(a, uint32(hV+bQ<<2)))
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+15)))
	if hW == 1 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8619528
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	hG = m.G1
	dy = 40
	*(*int32)(unsafe.Add(a, uint32(hG+dy))) = bG
	dz = 8530192
	hH = m.G1
	hI = *(*int32)(unsafe.Add(a, uint32(hH+dy)))
	m.StepsLeft = b - 1
	dA = Fn927(m, hI)
	a = m.M
	b = m.StepsLeft
	hJ = *(*int32)(unsafe.Add(a, _consts[26]))
	if hJ < 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	hK = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dB = hK
bQ:
	hL = *(*int32)(unsafe.Add(a, _consts[27]))
	hM = *(*int32)(unsafe.Add(a, _consts[28]))
	hN = int32(*(*uint8)(unsafe.Add(a, _consts[146])))
	if hN == 0 {
		goto bR
	}
	m.StepsLeft = b - 1
	hO = Fn1018(m, dz)
	a = m.M
	b = m.StepsLeft
	bO = 25925896
	m.StepsLeft = b - 1
	hP = Fn985(m, dz, hO, 1, bO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bO)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bO)
	a = m.M
	b = m.StepsLeft
bR:
	m.StepsLeft = b - 1
	hQ = Fn1018(m, dA)
	a = m.M
	b = m.StepsLeft
	dC = 25925896
	m.StepsLeft = b - 1
	hR = Fn985(m, dA, hQ, 1, dC)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = hM
	*(*int32)(unsafe.Add(a, _consts[27])) = hL
	if base.B2i32(dB == 0) == 0 {
		goto bS
	}
bT:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = Q
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = 34359738369
	di = 16
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = x + di
	hq = m.G0
	i = hq - 1952
	m.G0 = i
	cM = 0
	*(*int64)(unsafe.Add(a, uint32(i)+1896)) = cM
	*(*int64)(unsafe.Add(a, uint32(i)+1904)) = cM
	*(*int64)(unsafe.Add(a, uint32(i)+1912)) = cM
	*(*int32)(unsafe.Add(a, uint32(i)+1936)) = 0
	hr = *(*int32)(unsafe.Add(a, _consts[147]))
	*(*int32)(unsafe.Add(a, uint32(i)+1944)) = hr
	g = i + 1896
	dj = 8192
	hs = m.G0
	ac = hs - di
	m.G0 = ac
	ht = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ht != 0 {
		goto Q
	}
bW:
	hw = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if hw != 0 {
		goto bX
	}
bY:
	hz = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if hz != 0 {
		goto bZ
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = dj
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = dj
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = bL
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = bL
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = bL
	m.G0 = ac + 16
	*(*int32)(unsafe.Add(a, uint32(i)+1872)) = g
	R = i + 1876
	ga = 0
	*(*int64)(unsafe.Add(a, uint32(R))) = ga
	*(*int64)(unsafe.Add(a, uint32(R)+8)) = ga
	hC = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = hC + 1
	bM = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bM != 0 {
		goto b1
	}
b2:
	bN = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if bN != 0 {
		goto b3
	}
b4:
	hF = m.G1
	*(*int32)(unsafe.Add(a, uint32(hF+164))) = i + 1864
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(i)+1864)) = aq
	f = i + 8
	s = 0
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = s
	*(*int64)(unsafe.Add(a, uint32(f))) = 28
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = s
	dw = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(dw)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = s
	bi = 4
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = bi
	*(*int64)(unsafe.Add(a, uint32(f)+84)) = aq
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = aq
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 27
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 4
	m.StepsLeft = b - 1
	Fn4371(m, i+104)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+776)) = s
	cN = 8
	*(*int64)(unsafe.Add(a, uint32(f)+768)) = cN
	*(*int32)(unsafe.Add(a, uint32(f)+788)) = s
	*(*int32)(unsafe.Add(a, uint32(f)+800)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+780)) = 16
	*(*int32)(unsafe.Add(a, uint32(f)+812)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+792)) = cN
	*(*int32)(unsafe.Add(a, uint32(f)+824)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+804)) = bi
	*(*int32)(unsafe.Add(a, uint32(f)+836)) = s
	*(*int64)(unsafe.Add(a, uint32(f)+816)) = bi
	*(*uint16)(unsafe.Add(a, uint32(f)+840)) = uint16(dw)
	*(*int64)(unsafe.Add(a, uint32(f)+828)) = cN
	D = i + 852
	*(*int64)(unsafe.Add(a, uint32(D)+460)) = aq
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(D)+468)) = aq
	*(*int32)(unsafe.Add(a, uint32(D))) = i + 864
	dx = i + 1332
	*(*int32)(unsafe.Add(a, uint32(D)+484)) = dx
	*(*int32)(unsafe.Add(a, uint32(D)+480)) = dx
	*(*int32)(unsafe.Add(a, uint32(D)+476)) = i + 1324
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
b5:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	he = m.G1
	dd = 40
	*(*int32)(unsafe.Add(a, uint32(he+dd))) = c2
	de = 8530256
	hf = m.G1
	hg = *(*int32)(unsafe.Add(a, uint32(hf+dd)))
	m.StepsLeft = b - 1
	df = Fn927(m, hg)
	a = m.M
	b = m.StepsLeft
	hh = *(*int32)(unsafe.Add(a, _consts[26]))
	if hh < 0 {
		goto b7
	}
	m.StepsLeft = b - 1
	hi = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dg = hi
b8:
	hj = *(*int32)(unsafe.Add(a, _consts[27]))
	hk = *(*int32)(unsafe.Add(a, _consts[28]))
	hl = int32(*(*uint8)(unsafe.Add(a, _consts[148])))
	if hl == 0 {
		goto b9
	}
	m.StepsLeft = b - 1
	hm = Fn1018(m, de)
	a = m.M
	b = m.StepsLeft
	bH = 25925896
	m.StepsLeft = b - 1
	hn = Fn985(m, de, hm, 1, bH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, bH)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, bH)
	a = m.M
	b = m.StepsLeft
b9:
	m.StepsLeft = b - 1
	ho = Fn1018(m, df)
	a = m.M
	b = m.StepsLeft
	dh = 25925896
	m.StepsLeft = b - 1
	hp = Fn985(m, df, ho, 1, dh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[28])) = hk
	*(*int32)(unsafe.Add(a, _consts[27])) = hj
	if base.B2i32(dg == 0) == 0 {
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	hc = m.G0
	aJ = hc - 16
	m.G0 = aJ
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = av
	*(*int32)(unsafe.Add(a, uint32(aJ))) = Q
	m.StepsLeft = b - 1
	hd = Fn10873(m, 8584077, aJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = hd
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(c+24))) = bo
	c1 = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if c1 != -1 {
		goto ce
	}
	v = h + 8
	*(*int32)(unsafe.Add(a, uint32(x))) = v
	m.StepsLeft = b - 1
	c2 = Fn1044(m, v)
	a = m.M
	b = m.StepsLeft
	if c2 != 0 {
		goto b6
	}
	gS = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if 0 < gS {
		goto R
	}
cf:
	c3 = 0
	ay = *(*int32)(unsafe.Add(a, uint32(x)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+112))
	if az == c3 {
		aF = c3
		goto S
	}
	gV = *(*int32)(unsafe.Add(a, uint32(ay)+108))
	br = az
	aA = 0
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = int32(uint32(br-aA)>>1) + aA
	if uint32(az) <= uint32(ab) {
		goto ch
	}
	bs = gV + ab<<4
	aB = *(*int32)(unsafe.Add(a, uint32(bs)))
	if l2 == aB {
		goto ci
	}
	gW = base.B2i32(uint32(l2) < uint32(aB))
	if uint32(l2) < uint32(aB) {
		goto cj
	}
	bt = br
ck:
	if uint32(l2) < uint32(aB) {
		goto cl
	}
	bu = ab + 1
cm:
	if bt != bu {
		br = bt
		aA = bu
		goto cg
	}
	aF = 0
S:
	*(*int32)(unsafe.Add(a, uint32(cW))) = aF
	if aF == 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	g7 = Fn11036(m, h+32, 2147483647, -1)
	a = m.M
	b = m.StepsLeft
	if g7 != 0 {
		goto bU
	}
	by = 0
	aG = *(*int32)(unsafe.Add(a, uint32(v)))
	c6 = aG & 128
	g8 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c7 = aG & 15
	if c7 == by {
		bA = by
		bB = by
		goto n
	}
	c8 = m.G1
	aH = c8 + 52
	g9 = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	c9 = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if g9 != c9&1073741823 {
		bF = 63
		goto o
	}
	if aG&3 != 1 {
		goto T
	}
	da = *(*int32)(unsafe.Add(a, uint32(v)+20))
	if da == 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = da - 1
	bG = 0
cn:
	if bG != 0 {
		goto bO
	}
co:
	m.G0 = x + 48
	goto bN
p:
	av = *(*int32)(unsafe.Add(a, uint32(aa)+844))
	if av != 0 {
		goto cp
	}
cq:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8585064
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	gC = *(*int32)(unsafe.Add(a, uint32(h)+296))
	aa = gC
	goto p
aH:
	gE = *(*int32)(unsafe.Add(a, uint32(h)+312))
	gF = *(*int32)(unsafe.Add(a, uint32(h)+288))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+8))
	gH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gE+(l2-gG)<<3)))))
	aa = gH
	goto p
cr:
	*(*int32)(unsafe.Add(a, _consts[5])) = 8607507
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = au
	goto p
cs:
	c0 = *(*int32)(unsafe.Add(a, uint32(h)+300))
	gM = *(*int32)(unsafe.Add(a, uint32(c0)+8))
	switch gM - 1 {
	case 0:
		goto ct
	case 1:
		au = c0
		goto c
	default:
		goto h
	}
cu:
	cY = *(*int32)(unsafe.Add(a, uint32(h)+300))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+8))
	if cZ == 1 {
		au = cY
		goto c
	}
	if cZ != 2 {
		goto h
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8591462
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	gJ = *(*int32)(unsafe.Add(a, uint32(h)+304))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+8))
	switch gK - 1 {
	case 0:
		goto cu
	case 1:
		goto cs
	default:
		goto h
	}
ct:
	gN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)+308))))
	if gN == 0 {
		goto cr
	}
	gO = *(*int32)(unsafe.Add(a, uint32(h)+304))
	au = gO
	goto c
cp:
	gP = *(*int32)(unsafe.Add(a, uint32(aa)+840))
	bn = av
	aw = 0
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(uint32(bn-aw)>>1) + aw
	if uint32(av) <= uint32(Q) {
		goto cc
	}
	bo = gP + Q<<3
	ax = *(*int32)(unsafe.Add(a, uint32(bo)))
	if l2 == ax {
		goto cd
	}
	gQ = base.B2i32(uint32(l2) < uint32(ax))
	if uint32(l2) < uint32(ax) {
		goto cw
	}
	bp = bn
cx:
	if uint32(l2) < uint32(ax) {
		goto cy
	}
	bq = Q + 1
cz:
	if bp != bq {
		bn = bp
		aw = bq
		goto cv
	}
	goto cq
cw:
	bp = Q
	goto cx
cy:
	bq = aw
	goto cz
ce:
	gR = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	*(*int32)(unsafe.Add(a, uint32(cW))) = gR + c1
	goto co
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	gT = Fn1039(m, h+32, v, 0)
	a = m.M
	b = m.StepsLeft
	if gT != 0 {
		goto b5
	}
	gU = *(*int32)(unsafe.Add(a, uint32(h)+220))
	if 0 < gU {
		goto R
	}
	goto cf
cA:
	g5 = m.G0
	aE = g5 - 16
	m.G0 = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = c5
	*(*int32)(unsafe.Add(a, uint32(aE))) = bw
	m.StepsLeft = b - 1
	g6 = Fn10873(m, 8584077, aE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = g6
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	g3 = m.G0
	aD = g3 - 16
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = c4
	*(*int32)(unsafe.Add(a, uint32(aD))) = bv
	m.StepsLeft = b - 1
	g4 = Fn10873(m, 8584077, aD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = g4
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	g1 = m.G0
	aC = g1 - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = az
	*(*int32)(unsafe.Add(a, uint32(aC))) = ab
	m.StepsLeft = b - 1
	g2 = Fn10873(m, 8584077, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[5])) = g2
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	bv = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(ay)+76))
	if uint32(c4) <= uint32(bv) {
		goto cB
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	gX = *(*int32)(unsafe.Add(a, uint32(ay)+72))
	bx = *(*int32)(unsafe.Add(a, uint32(gX+bv<<2)))
	c5 = *(*int32)(unsafe.Add(a, uint32(bx)+76))
	if uint32(c5) <= uint32(bw) {
		goto cA
	}
	gY = *(*int32)(unsafe.Add(a, uint32(bx)+16))
	gZ = *(*int32)(unsafe.Add(a, uint32(bx)+72))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ+bw*28)))
	aF = gY + g0
	goto S
cj:
	bt = ab
	goto ck
cl:
	bu = aA
	goto cm
o:
	bG = bF
	goto cn
n:
	bC = h + 12
cC:
	gr++
	if gr&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	ha = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(bC))), base.Ui32(bD), base.Ui32(bA)))
	if bD != ha {
		goto cC
	}
	bE = 0
	if base.B2i32(c7 == bE)|base.B2i32(c6 == bE) == bE {
		goto cD
	}
cE:
	aI = 0
	if base.B2i32(g8 == aI)&base.B2i32(aI <= bD) != 0 {
		bF = aI
		goto o
	}
	hb = base.AtomicNotify(m, bC, int32(0), int32(1))
	bF = aI
	goto o
T:
	if c6 != 0 {
		goto cF
	}
cG:
	db = c9 << 1 & (aG << 29) >> 31 & 2147483647
	dc = *(*int32)(unsafe.Add(a, uint32(v)+12))
	bz = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(dc))) = bz
	if bz == c8+124 {
		bA = db
		bB = aH
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(bz-4))) = dc
	bA = db
	bB = aH
	goto n
cF:
	*(*int32)(unsafe.Add(a, uint32(aH)+80)) = h + 24
	goto cG
cD:
	*(*int32)(unsafe.Add(a, uint32(bB)+80)) = 0
	goto cE
b7:
	dg = 0
	goto b8
ca:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto cb
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(g)))
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(g))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(bI)))
	*(*int32)(unsafe.Add(a, uint32(bI))) = dk
	dm = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = dl
	if dm != 0 {
		goto cH
	}
	dn = dl
cI:
	if dn == 0 {
		goto cJ
	}
cK:
	*(*int32)(unsafe.Add(a, uint32(ac)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, bI)
	a = m.M
	b = m.StepsLeft
	hv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if hv != 0 {
		goto Q
	}
	goto bW
cH:
	m.StepsLeft = b - 1
	Fn2133(m, dm)
	a = m.M
	b = m.StepsLeft
	hu = *(*int32)(unsafe.Add(a, uint32(g)))
	dn = hu
	goto cI
cJ:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto cK
bX:
	ad = i + 1904
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(ad)))
	do = 0
	*(*int32)(unsafe.Add(a, uint32(ad))) = do
	dp = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = do
	dq = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = dp
	if dq != 0 {
		goto cM
	}
	dr = dp
cN:
	if dr == 0 {
		goto cO
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, bJ)
	a = m.M
	b = m.StepsLeft
	hy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if hy != 0 {
		goto cL
	}
	goto bY
cM:
	m.StepsLeft = b - 1
	Fn2133(m, dq)
	a = m.M
	b = m.StepsLeft
	hx = *(*int32)(unsafe.Add(a, uint32(ad)))
	dr = hx
	goto cN
cO:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	goto cP
bZ:
	ae = i + 1912
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ae)))
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(ae))) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(bK)))
	*(*int32)(unsafe.Add(a, uint32(bK))) = ds
	du = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(ae))) = dt
	if du != 0 {
		goto cR
	}
	dv = dt
cS:
	if dv == 0 {
		goto cT
	}
cU:
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, bK)
	a = m.M
	b = m.StepsLeft
	hB = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if hB != 0 {
		goto cQ
	}
	goto b0
cR:
	m.StepsLeft = b - 1
	Fn2133(m, du)
	a = m.M
	b = m.StepsLeft
	hA = *(*int32)(unsafe.Add(a, uint32(ae)))
	dv = hA
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = 0
	goto cU
b1:
	*(*int32)(unsafe.Add(a, uint32(R))) = bM
	hD = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = hD
	goto b2
b3:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = bN
	hE = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	*(*int32)(unsafe.Add(a, uint32(R)+12)) = hE
	goto b4
bP:
	dB = 0
	goto bQ
bS:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bT
aS:
	hX = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bR = hX
	dH = dG << 3
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kv = *(*int64)(unsafe.Add(a, uint32(bR)))
	gb = kv & 510
	if base.B2i32(gb == 210)|base.B2i32(gb == 232) != 0 {
		goto H
	}
	dI = 8
	dJ = dH - dI
	if dJ != 0 {
		bR = bR + dI
		dH = dJ
		goto cV
	}
	goto aT
U:
	k = c + 24
	dS = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ge = *(*int64)(unsafe.Add(a, uint32(k)))
	dT = base.I32_wrap_i64(ge)
	switch dT&3 - 1 {
	case 0:
		goto cW
	case 1:
		goto cX
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 510
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	goto U
a2:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = 510
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = 0
	dR = *(*int32)(unsafe.Add(a, uint32(dO&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = dR
	if dR != 0 {
		goto U
	}
	af = T
	y = S
	goto e
I:
	bU = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+496)) = uint8(bU)
	*(*uint8)(unsafe.Add(a, uint32(c)+476)) = uint8(bU)
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = bU
	gd = 0
	*(*int64)(unsafe.Add(a, uint32(c)+464)) = gd
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gd
	dP = at
	goto a3
aV:
	hZ = *(*int32)(unsafe.Add(a, uint32(aL)))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)))
	bT = h0<<2 | 1
	goto aW
aX:
	if dN == 3 {
		goto i
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(bT&-4)+4))
	S = base.B2i32(1 < uint32(h1))
	goto aY
aZ:
	h2 = *(*int32)(unsafe.Add(a, uint32(aL)))
	kx = *(*int64)(unsafe.Add(a, uint32(h2)))
	bj = kx<<2 | 1
	goto a0
V:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if d0 == d1 {
		af = T
		y = S
		goto e
	}
	d2 = d0
	d3 = d1
	bW = T
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if h5 == 3 {
		goto cZ
	}
	aM = bW
c0:
	d4 = d2 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = d4
	if d4 == d3 {
		af = aM
		y = S
		goto e
	}
	l = c + 24
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gf = *(*int64)(unsafe.Add(a, uint32(l)))
	d6 = base.I32_wrap_i64(gf)
	switch d6&3 - 1 {
	case 0:
		goto c1
	case 1:
		goto c2
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = L
	goto V
c3:
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 4294967298
	goto q
c4:
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = 8589934592
	goto q
c5:
	m.StepsLeft = b - 1
	Fn10874(m, bV, dV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	if dS == 0 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 3
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = L
	dX = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = dX
	if uint64(L&510) < 238 {
		goto c7
	}
	dY = int32(uint32(base.I32_wrap_i64(L)) >> 1)
c8:
	switch dY&255 - 111 {
	case 0, 16:
		dZ = 4
		goto X
	default:
	case 13, 14, 15:
		goto c9
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	L = int64(uint64(ge) >> 2)
	goto W
cX:
	h3 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bV = h3 + (dS ^ -1)
	dU = dT & -4
	dV = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	if uint32(dV) <= uint32(bV) {
		goto c5
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(dU)))
	ky = *(*int64)(unsafe.Add(a, uint32(h4+bV<<3)))
	L = ky
	goto W
c6:
	if uint64(L&510) < 238 {
		goto da
	}
	dW = int32(uint32(base.I32_wrap_i64(L)) >> 1)
db:
	switch dW&255 - 111 {
	case 0, 16:
		goto c4
	default:
	case 13, 14:
		goto c3
	case 15:
		goto dc
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	*(*int64)(unsafe.Add(a, uint32(k)+36)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = 1
	goto q
da:
	dW = 111
	goto db
X:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = dZ + dX
	goto V
c9:
	dZ = 8
	goto X
c7:
	dY = 111
	goto c8
dd:
	af = aM
	y = S
	goto e
cZ:
	kz = *(*int64)(unsafe.Add(a, uint32(c)+48))
	aM = base.B2i32(uint64(kz&510) < 238) | bW
	goto c0
Y:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+36))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ed != ee {
		d2 = ed
		d3 = ee
		bW = aM
		goto cY
	}
	goto dd
r:
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = N
	goto Y
de:
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 4294967298
	goto r
df:
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = 8589934592
	goto r
dg:
	m.StepsLeft = b - 1
	Fn10874(m, bX, d8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	if d5 == 0 {
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 3
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = N
	ea = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = ea
	if uint64(N&510) < 238 {
		goto di
	}
	eb = int32(uint32(base.I32_wrap_i64(N)) >> 1)
dj:
	switch eb&255 - 111 {
	case 0, 16:
		ec = 4
		goto aa
	default:
	case 13, 14, 15:
		goto dk
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	N = int64(uint64(gf) >> 2)
	goto Z
c2:
	h6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bX = h6 + (d5 ^ -1)
	d7 = d6 & -4
	d8 = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	if uint32(d8) <= uint32(bX) {
		goto dg
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(d7)))
	kA = *(*int64)(unsafe.Add(a, uint32(h7+bX<<3)))
	N = kA
	goto Z
dh:
	if uint64(N&510) < 238 {
		goto dl
	}
	d9 = int32(uint32(base.I32_wrap_i64(N)) >> 1)
dm:
	switch d9&255 - 111 {
	case 0, 16:
		goto df
	default:
	case 13, 14:
		goto de
	case 15:
		goto dn
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
dn:
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 1
	goto r
dl:
	d9 = 111
	goto dm
aa:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = ec + ea
	goto Y
dk:
	ec = 8
	goto aa
di:
	eb = 111
	goto dj
a4:
	ei = -1
	goto a5
a6:
	h9 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	ia = m.G1
	ib = *(*int32)(unsafe.Add(a, uint32(ia+172)))
	ic = *(*int32)(unsafe.Add(a, uint32(ib)+112))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+968))
	if id != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3511(m, h9+832)
	a = m.M
	b = m.StepsLeft
	switch int32(1) {
	case 0:
		goto do
	case 1:
		goto dp
	case 2:
		goto dq
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	bY = ek
	goto a7
ab:
	goto dr
s:
	ek = 0
	goto ab
t:
	if aN != 0 {
		ek = aN
		goto ab
	}
	if l1 == 0 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto s
do:
	m.StepsLeft = b - 1
	ih = Fn1061(m, E)
	a = m.M
	b = m.StepsLeft
	aN = ih
	goto t
dq:
	m.StepsLeft = b - 1
	ig = Fn1064(m, 0, E)
	a = m.M
	b = m.StepsLeft
	aN = ig
	goto t
dp:
	m.StepsLeft = b - 1
	ie = Fn1063(m, E, 1)
	a = m.M
	b = m.StepsLeft
	aN = ie
	goto t
a8:
	m.StepsLeft = b - 1
	Fn1062(m, el)
	a = m.M
	b = m.StepsLeft
	ii = *(*int32)(unsafe.Add(a, uint32(c)+472))
	bZ = ii
	goto a9
ba:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(c)+496)))
	if ij != 0 {
		goto aQ
	}
	ik = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = c + 480
	il = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+488)) = uint8(il)
	im = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+496)) = uint8(im)
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = 25519716
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = l1 + 68
	*(*int32)(unsafe.Add(a, uint32(c)+480)) = ik
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = c + 464
	goto J
bb:
	ai = b0
	goto bc
bd:
	t = c + 312
	if ai != 1 {
		goto ds
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if aO == c+336 {
		goto dt
	}
	aP = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if aP == 0 {
		goto du
	}
	if 67108863 < uint32(aP) {
		goto u
	}
	b3 = 1
	er = aP << 5
	V = aP<<(uint(b3)%32) | base.B2i32(15 < uint32(b3<<(uint(0-base.I32_clz(er-b3))%32)-er))
	F = aO
v:
	if c+336 == F {
		goto dv
	}
	aS = V << 4
	m.StepsLeft = b - 1
	ew = Fn1064(m, F, aS)
	a = m.M
	b = m.StepsLeft
	if ew != 0 {
		ex = ew
		goto ac
	}
	ca = *(*int32)(unsafe.Add(a, uint32(t)))
	if ca&1 == 0 {
		goto dw
	}
	cb = ca & -2
	iE = *(*int32)(unsafe.Add(a, uint32(cb)+112))
	iF = m.G1
	iG = *(*int32)(unsafe.Add(a, uint32(iF+172)))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)+112))
	iI = *(*int32)(unsafe.Add(a, uint32(iH)+968))
	if iI != 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn3511(m, iE+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto dx
	case 1:
		goto dy
	case 2:
		goto dz
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a:
	if W == 0 {
		goto dA
	}
	iM = *(*int32)(unsafe.Add(a, uint32(c)+320))
	iN = *(*int32)(unsafe.Add(a, uint32(c)+316))
	eA = iN
	eB = iM
	goto be
u:
	b4 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b4&1 != 0 {
		goto dB
	}
	ir = 1
	*(*uint8)(unsafe.Add(a, uint32(b4)+74)) = uint8(ir)
	W = 0
	goto a
ds:
	eo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	b2 = eo + ai
	if base.B2i32(uint32(b2) < uint32(eo))|base.B2i32(67108863 < uint32(b2)) != 0 {
		goto u
	}
	ep = 4
	eq = (0 - base.I32_clz(b2<<(uint(ep)%32)-1)) & 31
	if uint32(eq) < uint32(ep) {
		goto u
	}
	io = *(*int32)(unsafe.Add(a, uint32(t)+4))
	V = int32(uint32(int32(1)<<(uint(eq)%32)) >> 4)
	F = io
	goto v
dt:
	V = 16
	F = aO
	goto v
du:
	V = 1
	F = aO
	goto v
dB:
	U = b4 & -2
	if U != 0 {
		goto dC
	}
dD:
	W = 0
	goto a
dC:
	ip = *(*int32)(unsafe.Add(a, uint32(U)+160))
	es = 1
	*(*int32)(unsafe.Add(a, uint32(U)+160)) = ip + es
	m.StepsLeft = b - 1
	Fn1069(m, U, 129, 0)
	a = m.M
	b = m.StepsLeft
	iq = *(*int32)(unsafe.Add(a, uint32(U)+160))
	*(*int32)(unsafe.Add(a, uint32(U)+160)) = iq - es
	goto dD
ad:
	W = ez
	goto a
ae:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = V
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = ey
	ez = 1
	goto ad
dv:
	aQ = V << 4
	m.StepsLeft = b - 1
	et = Fn1061(m, aQ)
	a = m.M
	b = m.StepsLeft
	if et == 0 {
		goto dE
	}
	b9 = et
	eu = F
dF:
	iC = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ev = iC << 4
	if ev != 0 {
		goto dG
	}
dH:
	ey = b9
	goto ae
dE:
	b5 = *(*int32)(unsafe.Add(a, uint32(t)))
	if b5&1 == 0 {
		goto dI
	}
	b6 = 0
	b7 = b5 & -2
	it = *(*int32)(unsafe.Add(a, uint32(b7)+112))
	iu = m.G1
	iv = *(*int32)(unsafe.Add(a, uint32(iu+172)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)+112))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+968))
	if ix != 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn3511(m, it+832)
	a = m.M
	b = m.StepsLeft
	switch b6 {
	case 0:
		goto dJ
	case 1:
		goto dK
	case 2:
		goto dL
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	is = 1
	*(*uint8)(unsafe.Add(a, uint32(b5)+73)) = uint8(is)
	W = 0
	goto a
dM:
	if b8 == 0 {
		ez = b6
		goto ad
	}
	iB = *(*int32)(unsafe.Add(a, uint32(t)+4))
	b9 = b8
	eu = iB
	goto dF
af:
	goto dM
x:
	b8 = 0
	goto af
y:
	if aR != 0 {
		b8 = aR
		goto af
	}
	if b7 == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn6684(m, b7)
	a = m.M
	b = m.StepsLeft
	goto x
dJ:
	m.StepsLeft = b - 1
	iA = Fn1061(m, aQ)
	a = m.M
	b = m.StepsLeft
	aR = iA
	goto y
dL:
	m.StepsLeft = b - 1
	iz = Fn1064(m, b6, aQ)
	a = m.M
	b = m.StepsLeft
	aR = iz
	goto y
dK:
	m.StepsLeft = b - 1
	iy = Fn1063(m, aQ, 1)
	a = m.M
	b = m.StepsLeft
	aR = iy
	goto y
dG:
	base.MemoryCopy(m, b9, eu, ev)
	goto dH
ac:
	ey = ex
	goto ae
dw:
	iD = 1
	*(*uint8)(unsafe.Add(a, uint32(ca)+73)) = uint8(iD)
	W = 0
	goto a
dN:
	if cc != 0 {
		ex = cc
		goto ac
	}
	W = 0
	goto a
ag:
	goto dN
w:
	cc = 0
	goto ag
z:
	if aT != 0 {
		cc = aT
		goto ag
	}
	if cb == 0 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn6684(m, cb)
	a = m.M
	b = m.StepsLeft
	goto w
dx:
	m.StepsLeft = b - 1
	iL = Fn1061(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = iL
	goto z
dz:
	m.StepsLeft = b - 1
	iK = Fn1064(m, F, aS)
	a = m.M
	b = m.StepsLeft
	aT = iK
	goto z
dy:
	m.StepsLeft = b - 1
	iJ = Fn1063(m, aS, 1)
	a = m.M
	b = m.StepsLeft
	aT = iJ
	goto z
dA:
	an = c
	bf = 0
	cJ = z
	goto l
bf:
	eF = eD
	goto bg
bh:
	base.MemoryFill(m, aU, int32(0), eG)
	goto bi
bk:
	iS = *(*int32)(unsafe.Add(a, uint32(c)+472))
	*(*int32)(unsafe.Add(a, uint32(cf))) = iS
	goto N
bl:
	iU = *(*int32)(unsafe.Add(a, uint32(l3)))
	kB = *(*int64)(unsafe.Add(a, uint32(iU+aX)))
	gh = kB
	goto bm
bn:
	eL = 0
	G = *(*int32)(unsafe.Add(a, uint32(A)))
	if G != A+12 {
		goto dO
	}
	eM = 0
	m.StepsLeft = b - 1
	ch = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if ch == eM {
		aZ = eM
		goto A
	}
	eN = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if eN != 0 {
		goto dP
	}
dQ:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 16
	*(*int32)(unsafe.Add(a, uint32(A))) = ch
dR:
	eY = 1
dS:
	aZ = eY
A:
	if aZ == 0 {
		goto aN
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	eZ = i2
	goto bo
ah:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = eW
	*(*int32)(unsafe.Add(a, uint32(A))) = eX
	goto dR
dT:
	ck = 1
	eR = 0
	eS = 3
	eT = aj << (uint(eS) % 32)
	eU = aj<<(uint(ck)%32) | base.B2i32(uint32(eS) < uint32(ck<<(uint(eR-base.I32_clz(eT-ck))%32)-eT))
	m.StepsLeft = b - 1
	cl = Fn1061(m, eU<<2)
	a = m.M
	b = m.StepsLeft
	if cl == eR {
		eY = eL
		goto dS
	}
	aY = eL
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aY+G)))
	*(*int32)(unsafe.Add(a, uint32(aY+cl))) = i1
	eV = aY + 4
	if uint32(G+eV) < uint32(G+aj<<2) {
		aY = eV
		goto dU
	}
	eW = eU
	eX = cl
	goto ah
dV:
	m.StepsLeft = b - 1
	eQ = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	if eQ != 0 {
		eW = 1
		eX = eQ
		goto ah
	}
	aZ = 0
	goto A
dO:
	aj = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aj == 0 {
		goto dV
	}
	if uint32(aj) < 268435456 {
		goto dT
	}
	aZ = 0
	goto A
dP:
	ci = ch
	cj = G
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(cj)))
	*(*int32)(unsafe.Add(a, uint32(ci))) = i0
	eO = 4
	eP = cj + eO
	if uint32(eP) < uint32(G+eN<<2) {
		ci = ci + eO
		cj = eP
		goto dW
	}
	goto dQ
bp:
	a1 = 0
	H = a1
	I = a1
	Y = a0
	cn = a1
	co = a1
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if H == Y {
		cp = I
		a2 = Y
		goto ai
	}
	if uint32(Y) <= uint32(H) {
		ao = H
		ap = Y
		goto b
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	kC = *(*int64)(unsafe.Add(a, uint32(i8+cn)))
	if 237 < uint64(kC&510) {
		cp = I
		a2 = Y
		goto ai
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if uint32(e1) <= uint32(H) {
		ao = H
		ap = e1
		goto b
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+272))
	if uint32(e2) <= uint32(I) {
		goto aM
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+316))
	ja = *(*int32)(unsafe.Add(a, uint32(c)+268))
	jb = *(*int32)(unsafe.Add(a, uint32(ja+I<<2)))
	*(*int32)(unsafe.Add(a, uint32(i9+co))) = jb
	jc = *(*int32)(unsafe.Add(a, uint32(r)+20))
	cp = I + 1
	a2 = jc
ai:
	e3 = H + 1
	if uint32(e3) < uint32(a2+y) {
		H = e3
		I = cp
		Y = a2
		cn = cn + 8
		co = co + 16
		goto dX
	}
	goto bq
br:
	jd = *(*int32)(unsafe.Add(a, uint32(e4)))
	e5 = jd
	goto bs
bt:
	je = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+34)))
	if jf != 0 {
		goto dY
	}
	e6 = je
dZ:
	e7 = e6
	goto bu
dY:
	e6 = ak
	goto dZ
bv:
	*(*int32)(unsafe.Add(a, uint32(l1)+1224)) = 0
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1212)) = cq + 3816
	e8 = *(*int32)(unsafe.Add(a, uint32(cq)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1216)) = e8
	*(*int32)(unsafe.Add(a, uint32(e8))) = Z
	*(*int32)(unsafe.Add(a, uint32(cq)+3820)) = Z
	jh = *(*int32)(unsafe.Add(a, uint32(l1)+1212))
	e9 = base.B2i32(jh == Z)
	goto bw
bx:
	*(*int32)(unsafe.Add(a, uint32(l1)+1224)) = 0
	cr = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1212)) = cr + 3816
	fa = *(*int32)(unsafe.Add(a, uint32(cr)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1216)) = fa
	*(*int32)(unsafe.Add(a, uint32(fa))) = Z
	*(*int32)(unsafe.Add(a, uint32(cr)+3820)) = Z
	goto by
bz:
	cu = ct
d0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ju = Fn4944(m, cu)
	a = m.M
	b = m.StepsLeft
	fe = 40
	if uint32(ju+fe) < uint32(ct+fd*40) {
		cu = cu + fe
		goto d0
	}
	jv = *(*int32)(unsafe.Add(a, uint32(j)+60))
	cv = jv
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn1062(m, cv)
	a = m.M
	b = m.StepsLeft
	goto bC
bD:
	*(*int32)(unsafe.Add(a, uint32(J)+1224)) = 0
	cx = *(*int32)(unsafe.Add(a, uint32(J)+112))
	*(*int32)(unsafe.Add(a, uint32(J)+1212)) = cx + 3816
	ff = *(*int32)(unsafe.Add(a, uint32(cx)+3820))
	*(*int32)(unsafe.Add(a, uint32(J)+1216)) = ff
	*(*int32)(unsafe.Add(a, uint32(ff))) = cw
	*(*int32)(unsafe.Add(a, uint32(cx)+3820)) = cw
	goto bE
g:
	m.G0 = d + 112
	u = e
	al = a9
	am = a3
	be = a4
	goto d
bF:
	*(*int64)(unsafe.Add(a, uint32(a5))) = -523986010112
	a9 = 1
	goto g
aj:
	n = d + 56
	fk = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gj = *(*int64)(unsafe.Add(a, uint32(n)))
	fl = base.I32_wrap_i64(gj)
	switch fl&3 - 1 {
	case 0:
		goto d1
	case 1:
		goto d2
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
bG:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 510
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 1
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 0
	goto aj
bH:
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = 510
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = 0
	fj = *(*int32)(unsafe.Add(a, uint32(fi&-4)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = fj
	if fj != 0 {
		goto aj
	}
	K = 0
	goto f
ak:
	cA = *(*int32)(unsafe.Add(a, uint32(d)+68))
	fs = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cA == fs {
		K = cA
		goto f
	}
	cB = fs
	ft = cA
d3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jK = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if jK == 3 {
		goto al
	}
	gk = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gk
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gk
	m.StepsLeft = b - 1
	jL = Fn7433(m, l1, jG, d+16, a5)
	a = m.M
	b = m.StepsLeft
	if jL != 0 {
		goto al
	}
	a9 = 0
	goto g
B:
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = O
	goto ak
d4:
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = 4294967298
	goto B
d5:
	*(*int64)(unsafe.Add(a, uint32(n)+32)) = 8589934592
	goto B
d6:
	m.StepsLeft = b - 1
	Fn10874(m, cz, fn)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	if fk == 0 {
		goto d7
	}
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 3
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = O
	fp = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = fp
	if uint64(O&510) < 238 {
		goto d8
	}
	fq = int32(uint32(base.I32_wrap_i64(O)) >> 1)
d9:
	switch fq&255 - 111 {
	case 0, 16:
		fr = 4
		goto an
	default:
	case 13, 14, 15:
		goto ea
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	O = int64(uint64(gj) >> 2)
	goto am
d2:
	jI = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cz = jI + (fk ^ -1)
	fm = fl & -4
	fn = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	if uint32(fn) <= uint32(cz) {
		goto d6
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(fm)))
	kF = *(*int64)(unsafe.Add(a, uint32(jJ+cz<<3)))
	O = kF
	goto am
d7:
	if uint64(O&510) < 238 {
		goto eb
	}
	fo = int32(uint32(base.I32_wrap_i64(O)) >> 1)
ec:
	switch fo&255 - 111 {
	case 0, 16:
		goto d5
	default:
	case 13, 14:
		goto d4
	case 15:
		goto ed
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	*(*int64)(unsafe.Add(a, uint32(n)+36)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = 1
	goto B
eb:
	fo = 111
	goto ec
an:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = fr + fp
	goto ak
ea:
	fr = 8
	goto an
d8:
	fq = 111
	goto d9
ee:
	K = cD
	goto f
al:
	fu = ft + 1
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = fu
	if fu == cB {
		K = cB
		goto f
	}
	o = d + 56
	fv = *(*int32)(unsafe.Add(a, uint32(o)+12))
	gl = *(*int64)(unsafe.Add(a, uint32(o)))
	fw = base.I32_wrap_i64(gl)
	switch fw&3 - 1 {
	case 0:
		goto ef
	case 1:
		goto eg
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	cD = *(*int32)(unsafe.Add(a, uint32(d)+68))
	fD = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cD != fD {
		cB = fD
		ft = cD
		goto d3
	}
	goto ee
C:
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = P
	goto ao
eh:
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = 4294967298
	goto C
ei:
	*(*int64)(unsafe.Add(a, uint32(o)+32)) = 8589934592
	goto C
ej:
	m.StepsLeft = b - 1
	Fn10874(m, cC, fy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if fv == 0 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 3
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = P
	fA = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = fA
	if uint64(P&510) < 238 {
		goto el
	}
	fB = int32(uint32(base.I32_wrap_i64(P)) >> 1)
em:
	switch fB&255 - 111 {
	case 0, 16:
		fC = 4
		goto aq
	default:
	case 13, 14, 15:
		goto en
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	P = int64(uint64(gl) >> 2)
	goto ap
eg:
	jM = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cC = jM + (fv ^ -1)
	fx = fw & -4
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	if uint32(fy) <= uint32(cC) {
		goto ej
	}
	jN = *(*int32)(unsafe.Add(a, uint32(fx)))
	kG = *(*int64)(unsafe.Add(a, uint32(jN+cC<<3)))
	P = kG
	goto ap
ek:
	if uint64(P&510) < 238 {
		goto eo
	}
	fz = int32(uint32(base.I32_wrap_i64(P)) >> 1)
ep:
	switch fz&255 - 111 {
	case 0, 16:
		goto ei
	default:
	case 13, 14:
		goto eh
	case 15:
		goto eq
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	*(*int64)(unsafe.Add(a, uint32(o)+36)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 1
	goto C
eo:
	fz = 111
	goto ep
aq:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = fC + fA
	goto ao
en:
	fC = 8
	goto aq
el:
	fB = 111
	goto em
bI:
	a9 = 1
	goto g
ar:
	*(*int32)(unsafe.Add(a, uint32(f0))) = f2
	a9 = f1
	goto g
bJ:
	f0 = fF
	f1 = 0
	f2 = fG
	goto ar
m:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 1
	fJ = K - cE
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = fJ
	if cE != 0 {
		goto er
	}
	cG = K
	fP = fJ
es:
	if cG == fP {
		goto D
	}
	fQ = d + 52
	fR = d + 32
	jX = *(*int32)(unsafe.Add(a, uint32(fh)))
	fS = cG
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jY = *(*int32)(unsafe.Add(a, uint32(d)+88))
	if jY == 3 {
		goto eu
	}
	m.StepsLeft = b - 1
	j2 = Fn1173(m, l1, fQ, a5)
	a = m.M
	b = m.StepsLeft
	if j2 != 0 {
		goto as
	}
	a8 = 0
E:
	j8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int32)(unsafe.Add(a, uint32(j8))) = j9
	ka = *(*int32)(unsafe.Add(a, uint32(d)+44))
	kb = *(*int32)(unsafe.Add(a, uint32(d)+48))
	f0 = ka
	f1 = a8
	f2 = kb
	goto ar
P:
	jR = *(*int32)(unsafe.Add(a, uint32(d)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = jR + fI
	goto m
bM:
	fI = -8
	goto P
bK:
	fH = 111
	goto bL
er:
	p = d + 56
	a6 = *(*int32)(unsafe.Add(a, uint32(p)+12))
	gn = *(*int64)(unsafe.Add(a, uint32(p)))
	fK = base.I32_wrap_i64(gn)
	switch fK&3 - 1 {
	case 0:
		goto ev
	case 1:
		goto ew
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
at:
	jV = *(*int32)(unsafe.Add(a, uint32(d)+68))
	jW = *(*int32)(unsafe.Add(a, uint32(d)+64))
	cG = jW
	fP = jV
	goto es
F:
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ar
	goto at
ex:
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = 4294967298
	goto F
ey:
	*(*int64)(unsafe.Add(a, uint32(p)+32)) = 8589934592
	goto F
ez:
	m.StepsLeft = b - 1
	Fn10874(m, a6, fM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	if uint64(ar&510) < 238 {
		goto eA
	}
	cF = base.I32_wrap_i64(int64(uint64(ar) >> 1))
eB:
	jT = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if jT == a6+1 {
		goto eC
	}
	switch cF&255 - 111 {
	case 0, 16:
		fN = -4
		goto av
	default:
	case 13, 14, 15:
		goto eD
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
ev:
	ar = int64(uint64(gn) >> 2)
	goto au
ew:
	fL = fK & -4
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+4))
	if uint32(fM) <= uint32(a6) {
		goto ez
	}
	jS = *(*int32)(unsafe.Add(a, uint32(fL)))
	kH = *(*int64)(unsafe.Add(a, uint32(jS+a6<<3)))
	ar = kH
	goto au
eA:
	cF = 111
	goto eB
eC:
	switch cF&255 - 111 {
	case 0, 16:
		goto ey
	default:
	case 13, 14:
		goto ex
	case 15:
		goto eE
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
eE:
	*(*int64)(unsafe.Add(a, uint32(p)+36)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = 1
	goto F
av:
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = 3
	*(*int64)(unsafe.Add(a, uint32(p)+24)) = ar
	jU = *(*int32)(unsafe.Add(a, uint32(p)+16))
	fO = jU + fN
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = fO
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = fO
	goto at
eD:
	fN = -8
	goto av
D:
	kJ = int64(*(*uint32)(unsafe.Add(a, uint32(d)+52)))
	*(*int64)(unsafe.Add(a, uint32(a5))) = kJ | -498216206336
	a8 = 1
	goto E
as:
	j3 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	fT = j3 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = fT
	if fT == fS {
		goto D
	}
	q = d + 56
	a7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	gq = *(*int64)(unsafe.Add(a, uint32(q)))
	fU = base.I32_wrap_i64(gq)
	switch fU&3 - 1 {
	case 0:
		goto eF
	case 1:
		goto eG
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
eu:
	gp = *(*int64)(unsafe.Add(a, uint32(d)+80))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gp
	jZ = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = gp
	cH = 0
	m.StepsLeft = b - 1
	j0 = Fn7433(m, l1, jX+jZ, d+8, fR)
	a = m.M
	b = m.StepsLeft
	if j0 == cH {
		a8 = cH
		goto E
	}
	m.StepsLeft = b - 1
	j1 = Fn1173(m, l1, fQ, fR)
	a = m.M
	b = m.StepsLeft
	if j1 == 0 {
		a8 = cH
		goto E
	}
	goto as
aw:
	fZ = *(*int32)(unsafe.Add(a, uint32(d)+64))
	j7 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if fZ != j7 {
		fS = fZ
		goto et
	}
	goto D
G:
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = as
	goto aw
eH:
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = 4294967298
	goto G
eI:
	*(*int64)(unsafe.Add(a, uint32(q)+32)) = 8589934592
	goto G
eJ:
	m.StepsLeft = b - 1
	Fn10874(m, a7, fW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	if uint64(as&510) < 238 {
		goto eK
	}
	cI = base.I32_wrap_i64(int64(uint64(as) >> 1))
eL:
	j5 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if j5 == a7+1 {
		goto eM
	}
	switch cI&255 - 111 {
	case 0, 16:
		fX = -4
		goto ay
	default:
	case 13, 14, 15:
		goto eN
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
eF:
	as = int64(uint64(gq) >> 2)
	goto ax
eG:
	fV = fU & -4
	fW = *(*int32)(unsafe.Add(a, uint32(fV)+4))
	if uint32(fW) <= uint32(a7) {
		goto eJ
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(fV)))
	kI = *(*int64)(unsafe.Add(a, uint32(j4+a7<<3)))
	as = kI
	goto ax
eK:
	cI = 111
	goto eL
eM:
	switch cI&255 - 111 {
	case 0, 16:
		goto eI
	default:
	case 13, 14:
		goto eH
	case 15:
		goto eO
	}
	*(*int32)(unsafe.Add(a, _consts[5])) = 8599373
	base.Wasm_trap_unreachable()
	for {
	}
eO:
	*(*int64)(unsafe.Add(a, uint32(q)+36)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = 1
	goto G
ay:
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = 3
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = as
	j6 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	fY = j6 + fX
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = fY
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = fY
	goto aw
eN:
	fX = -8
	goto ay
aJ:
	kr = *(*int32)(unsafe.Add(a, uint32(w)+484))
	ks = *(*int32)(unsafe.Add(a, uint32(w)+480))
	*(*int32)(unsafe.Add(a, uint32(kr))) = ks
	goto aK
}
func Fn8452(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var kY, c, dW, kZ, k0, dX, k1, dY, k2, dZ, k3, k4, k5, d0, d1, d2 int32
	var k6, bL, d3, d4, bM, d5, d6, d7, d8, bN, k7, d9, ea, i, j, h int32
	var ax, aX, eb, bg, bO, bP, k8, k9, ay, l, bh, ac, bQ, v, la, ec int32
	var ed, lb, w, bR, aY, ee, lc, ef, ld, le, bS, lf, lg, lh, bT, li int32
	var eg, eh, lj, lk, ll, lm, ei, ln, lo, d, lp, ad, ej, lq, az, bU int32
	var bi, aA, bV, bW, bX, lr, ls, ek, el, bY, bZ, b0, lt, lu, em, en int32
	var b1, b2, eo, lv, lw, lx, ly, lz, bj, ae, b3, x, lA, ep, eq, lB int32
	var y, b4, aZ, er, lC, es, lD, lE, b5, lF, lG, lH, b6, lI, et, eu int32
	var lJ, lK, lL, lM, ev, lN, lO, e, lP, af, ew, lQ, aB, b7, bk, aC int32
	var b8, b9, ca, lR, lS, ex, ey, cb, cc, cd, lT, lU, ez, eA, ce, cf int32
	var eB, lV, lW, lX, lY, lZ, bl, aD, cg, z, l3, eC, eD, l4, A, ch int32
	var a0, eE, l5, eF, l6, l7, ci, l8, l9, ma, mb, mc, eG, eH, md, me int32
	var mf, mg, eI, mh, mi, eJ, mj, mk, eK, ml, n, bm, ag, cj, B, mm int32
	var eL, eM, mn, C, ck, a1, eN, mo, eO, mp, mq, cl, mr, ms, mt, cm int32
	var mu, eP, eQ, mv, mw, mx, my, eR, mz, mA, f, mB, ah, eS, mC, aE int32
	var cn, bn, aF, co, cp, cq, mD, mE, eT, eU, cr, cs, ct, mF, mG, eV int32
	var eW, cu, cv, eX, mH, mI, mJ, mK, mL, bo, aG, cw, D, mM, eY, eZ int32
	var mN, E, cx, a2, e0, mO, e1, mP, mQ, cy, mR, mS, mT, mU, mV, e2 int32
	var e3, mW, mX, mY, mZ, e4, m0, m1, m2, m3, e5, m4, cz, o, bp, ai int32
	var cA, F, m5, e6, e7, m6, G, cB, a3, e8, m7, e9, m8, m9, cC, na int32
	var nb, nc, cD, nd, fa, fb, ne, nf, ng, nh, fc, ni, nj, g, nk, aj int32
	var fd, nl, aH, cE, bq, aI, cF, cG, cH, nm, nn, fe, ff, cI, cJ, cK int32
	var no, np, fg, fh, cL, cM, fi, nq, nr, ns, nt, nu, br, aJ, cN, H int32
	var nv, fj, fk, nw, I, cO, a4, fl, nx, fm, ny, nz, cP, nA, nB, nC int32
	var nD, nE, fn, fo, nF, nG, nH, nI, fp, nJ, nK, nL, nM, fq, nN, fr int32
	var av, aw, nO, fs, ft, cQ, cR, nP, nQ, nR, nS, fu, nT, fv, nU, fw int32
	var nV, fx, fy, fz, fA, fB, nW, cS, cT, Q, nX, ak, nY, nZ, n0, fC int32
	var fD, cU, n1, n2, n3, fE, n4, n5, fF, fG, fH, n6, n7, n8, fI, n9 int32
	var fJ, oa, fK, ob, oc, aK, od, cV, a5, oe, R, of, og, oh, fL, fM int32
	var cW, oi, oj, fN, fO, ok, ol, fP, fQ, fR, om, a6, fS, on, oo, op int32
	var fT, oq, fU, or, fV, cX, S, os, al, ot, ou, ov, fW, fX, cY, ow int32
	var ox, oy, fY, oz, oA, fZ, f0, f1, oB, oC, oD, f2, oE, f3, oF, f4 int32
	var oG, oH, T, f5, oI, bs, aL, oJ, f6, f7, f8, oK, oL, f9, oM, ga int32
	var oN, gb, oO, gc, oP, cZ, c0, U, oQ, am, oR, oS, oT, gd, ge, c1 int32
	var oU, oV, oW, gf, oX, oY, gg, gh, gi, oZ, o0, o1, gj, o2, gk, o3 int32
	var gl, o4, o5, aM, o6, c2, a7, o7, V, o8, o9, pa, gm, gn, c3, pb int32
	var pc, gp, gq, pd, pe, gr, gs, gt, pf, a8, gu, pg, ph, pi, gv, pj int32
	var gw, pk, gx, pl, pm, gy, pn, gz, po, gA, pp, pq, pr, gB, ps, gC int32
	var pt, gD, c4, W, pu, an, pv, pw, px, gE, gF, c5, py, pz, pA, gG int32
	var pB, pC, gH, gI, gJ, pD, pE, pF, gK, pG, gL, pH, gM, pI, pJ, ao int32
	var pK, pL, pM, gN, pN, pO, gO, pP, gP, pQ, gQ, pR, pS, gR, pT, gS int32
	var pU, gT, pV, pW, pX, gU, pY, gV, pZ, gW, aN, p0, c6, a9, p1, X int32
	var p2, p3, p4, gX, gY, c7, p5, p6, gZ, g0, p7, p8, g1, g2, g3, p9 int32
	var ba, g4, qa, qb, qc, g5, qd, g6, qe, g7, c8, Y, qf, ap, qg, qh int32
	var qi, g8, g9, c9, qj, qk, ql, ha, qm, qn, hb, hc, hd, qo, qp, qq int32
	var he, qr, hf, qs, hg, qt, qu, hh, aq, qv, qw, qx, hi, qy, qz, hj int32
	var qA, hk, qB, hl, qC, qD, hm, qE, hn, qF, ho, qG, qH, qI, hp, qJ int32
	var hq, qK, hr, hs, qL, ht, hu, da, qM, hv, hw, db, qN, hx, hy, qO int32
	var hz, hA, dc, qP, hB, hC, dd, qQ, hD, hE, Z, ar, qR, k, qS, qT int32
	var qU, hF, hG, de, df, qV, hH, qW, bt, qX, as, u, hI, qY, hJ, qZ int32
	var hK, hL, bb, q0, aO, q1, hM, r, q2, q3, q4, q5, hN, bu, dg, aP int32
	var hO, hP, s, q6, dh, q7, q8, q9, hQ, hR, hS, ra, rb, di, bc, rc int32
	var aa, rd, re, rf, hT, hU, dj, rg, rh, hV, hW, ri, rj, hX, hY, hZ int32
	var rk, bd, h0, rl, rm, rn, h1, ro, h2, rp, h3, dk, ab, rq, at, rr int32
	var rs, rt, h4, h5, dl, ru, rv, rw, h6, rx, ry, h7, h8, h9, rz, rA int32
	var rB, ia, rC, ib, rD, ic, rE, id, rF, ie, ig, rG, ih, ii, rH, ij int32
	var ik, rI, il, im, rJ, in, io, rK, ip, iq, bv, t, rL, au, rM, aQ int32
	var rN, rO, ir, is, it, iu, dm, rP, iv, bw, rQ, rR, rS, rT, iw, rU int32
	var rV, ix, iy, iz, rW, rX, rY, iA, rZ, iB, r0, iC, r1, r2, iD, r3 int32
	var r4, iE, iF, r5, iG, iH, r6, iI, iJ, r7, iK, iL, r8, iM, iN, r9 int32
	var iO, iP, p, bx, sa, J, dn, sb, do, sc, dp, iQ, dq, dr, iR, sd int32
	var iS, iT, iU, iV, iW, iX, iY, K, L, iZ, se, i0, sf, i1, sg, i2 int32
	var sh, by, si, sj, sk, sl, i3, i4, i5, sm, sn, so, i6, sp, i7, sq int32
	var i8, sr, i9, ja, ss, jb, st, jc, su, jd, je, be, sv, ds, dt, sw int32
	var jf, sx, jg, sy, jh, sz, ji, sA, jj, jk, jl, jm, du, dv, dw, jn int32
	var jo, jp, dx, jq, dy, jr, sB, js, sC, jt, sD, sE, ju, sF, jv, sG int32
	var sH, jw, sI, jx, sJ, jy, q, sK, N, dz, sL, dA, sM, dB, jz, dC int32
	var dD, jA, sN, jB, jC, jD, jE, jF, jG, jH, O, P, jI, sO, jJ, sP int32
	var jK, sQ, jL, sR, bz, sS, sT, sU, sV, jM, jN, jO, sW, sX, sY, jP int32
	var sZ, jQ, s0, jR, s1, jS, jT, s2, jU, s3, jV, s4, jW, jX, bf, s5 int32
	var dE, dF, s6, jY, s7, jZ, s8, j0, s9, j1, ta, j2, j3, j4, j5, dG int32
	var dH, dI, j6, j7, j8, dJ, j9, dK, ka, tb, kb, tc, kc, kd, ke, aR int32
	var kf, td, dL, te, kg, bA, kh, tf, dM, tg, bB, th, ti, bC, dN, ki int32
	var bD, dO, aS, tj, dP, aT, tk, kj, kk, kl, tl, km, kn, tm, bE, tn int32
	var to, ko, tp, tq, kp, tr, kq, ts, kr, tt, tu, ks, tv, kt, tw, tx int32
	var dQ, aU, ty, ku, kv, kw, tz, tA, kx, tB, tC, ky, tD, tE, kz, tF int32
	var kA, tG, kB, tH, kC, kD, kE, bF, kF, kG, tI, dR, tJ, kH, bG, kI int32
	var tK, dS, tL, bH, tM, tN, bI, dT, kJ, bJ, dU, aV, tO, dV, aW, tP int32
	var kK, kL, kM, tQ, kN, kO, tR, bK, tS, tT, tU, tV, tW, kP, tX, kQ int32
	var tY, kR, tZ, t0, kS, t1, kT, t2, kU, t3, t4, kV, t5, kW, t6, kX int32
	var t7, t8 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lf, lF, l8, mb, mr, mR, mU, na, nA, nD, n6, om, on, oB, oK, oZ
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = pf, pg, pD, pM, p9, qa, qo, qx, rk, rl, rz, rS, rW, sE, tl, tm
	_, _, _, _, _, _ = to, tu, tz, tQ, tR, tS
	kY = m.G0
	c = kY - 400
	m.G0 = c
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if dW == 0 {
		goto br
	}
	k4 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+328)) = uint16(k4)
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 25837860
	switch dW - 1 {
	case 0:
		goto bs
	case 1:
		goto bt
	default:
	}
bu:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = c + 400
	m.StepsLeft = b
	return l2
br:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if kZ&4 == 0 {
		goto C
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dX = k0 - 4
	k1 = *(*int32)(unsafe.Add(a, uint32(dX)))
	dY = k1 - 1
	*(*int32)(unsafe.Add(a, uint32(dX))) = dY
	if dY != 0 {
		goto C
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	dZ = k2 - 4
	if dZ == 25542640 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, dZ)
	a = m.M
	b = m.StepsLeft
C:
	k3 = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(k3)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
	goto m
D:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	eb = 0
	bg = base.B2i32(aX != eb)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bP = base.B2i32(bO != eb)
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	if k9 != 1 {
		goto bv
	}
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = ay
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = c + 269
	*(*uint16)(unsafe.Add(a, uint32(c)+268)) = uint16(ay)
	if base.B2i32(bO == ay)|base.B2i32(aX == ay) == ay {
		goto bw
	}
	if bO == 0 {
		goto as
	}
at:
	n = c + 260
	m.StepsLeft = b - 1
	bm = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	ag = c + 196
	cj = m.G0
	B = cj + -64
	m.G0 = B
	mm = *(*int32)(unsafe.Add(a, uint32(ag)))
	if 0 < mm {
		f = n
		goto b
	}
	eL = 0
	if h|base.B2i32(bm == eL) != 0 {
		goto bx
	}
	eM = eL
by:
	if eM == 0 {
		goto bz
	}
	if bm < 0 {
		goto bA
	}
	C = bm
bB:
	if C <= 0 {
		f = n
		goto b
	}
	ck = *(*int32)(unsafe.Add(a, uint32(n)))
	a1 = *(*int32)(unsafe.Add(a, uint32(n)+52))
	eN = ck + a1
	if eN == h {
		goto bC
	}
	if base.B2i32(uint32(h) < uint32(ck))|base.B2i32(uint32(eN) <= uint32(h)) != 0 {
		goto au
	}
	mq = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if C < mq-a1 {
		goto au
	}
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(B)+60)) = cl
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(B)+16)) = uint16(cl)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = cj + -47
	m.StepsLeft = b - 1
	mr = Fn8440(m, cj+-56, h, C, ag)
	a = m.M
	b = m.StepsLeft
	ms = *(*int32)(unsafe.Add(a, uint32(B)+8))
	mt = *(*int32)(unsafe.Add(a, uint32(B)+60))
	m.StepsLeft = b - 1
	cm = Fn8440(m, n, ms, mt, ag)
	a = m.M
	b = m.StepsLeft
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if mu == cl {
		f = cm
		goto b
	}
	eP = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if eP == 25542640 {
		f = cm
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, eP)
	a = m.M
	b = m.StepsLeft
	f = cm
b:
	m.G0 = B - -64
	mB = *(*int32)(unsafe.Add(a, uint32(f)+52))
	ah = mB + 2
	eS = 0
	mC = *(*int32)(unsafe.Add(a, uint32(ag)))
	if eS < mC {
		cu = eS
		goto E
	}
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ah <= aE {
		cu = 1
		goto E
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bn = cn + 1
	aF = ah + aE
	if base.B2i32(aF <= ah)|base.B2i32(aF <= 0) != 0 {
		goto av
	}
	m.StepsLeft = b - 1
	co = Fn1061(m, aF)
	a = m.M
	b = m.StepsLeft
	if co == 0 {
		goto av
	}
	if cn < 0 {
		goto aw
	}
	if bn < aE {
		goto bD
	}
	cp = aE
bE:
	if cp < aF {
		goto bF
	}
	cq = aF
bG:
	if cq == 0 {
		goto aw
	}
	mD = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, co, mD, cq)
aw:
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if mE == 0 {
		goto ax
	}
	eT = *(*int32)(unsafe.Add(a, uint32(f)))
	if eT == 25542640 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn1062(m, eT)
	a = m.M
	b = m.StepsLeft
ax:
	eU = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(eU)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aF
	*(*int32)(unsafe.Add(a, uint32(f))) = co
	cv = eU
ay:
	if cv != 0 {
		goto bH
	}
bI:
	m.StepsLeft = b - 1
	bo = Fn1018(m, j)
	a = m.M
	b = m.StepsLeft
	aG = c + 196
	cw = m.G0
	D = cw + -64
	m.G0 = D
	mM = *(*int32)(unsafe.Add(a, uint32(aG)))
	if 0 < mM {
		goto c
	}
	eY = 0
	if j|base.B2i32(bo == eY) != 0 {
		goto bJ
	}
	eZ = eY
bK:
	if eZ == 0 {
		goto bL
	}
	if bo < 0 {
		goto bM
	}
	E = bo
bN:
	if E <= 0 {
		goto c
	}
	cx = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	e0 = cx + a2
	if e0 == j {
		goto bO
	}
	if base.B2i32(uint32(j) < uint32(cx))|base.B2i32(uint32(e0) <= uint32(j)) != 0 {
		goto az
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if E < mQ-a2 {
		goto az
	}
	cy = 0
	*(*int32)(unsafe.Add(a, uint32(D)+60)) = cy
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(D)+16)) = uint16(cy)
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = cw + -47
	m.StepsLeft = b - 1
	mR = Fn8440(m, cw+-56, j, E, aG)
	a = m.M
	b = m.StepsLeft
	mS = *(*int32)(unsafe.Add(a, uint32(D)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(D)+60))
	m.StepsLeft = b - 1
	mU = Fn8440(m, f, mS, mT, aG)
	a = m.M
	b = m.StepsLeft
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if mV == cy {
		goto c
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if e2 == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, e2)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = D - -64
	m2 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if 0 < m2 {
		goto as
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	e5 = 0
	m.StepsLeft = b - 1
	Fn8453(m, l0, m3, c+324, e5)
	a = m.M
	b = m.StepsLeft
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+328)))
	cz = m4 & 1
	if cz == e5 {
		goto bP
	}
	if aX != 0 {
		goto aA
	}
	av = cz
	aw = bg
u:
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+268)))
	if nO == 0 {
		goto aB
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if fs == 25542640 {
		goto aB
	}
	m.StepsLeft = b - 1
	Fn1062(m, fs)
	a = m.M
	b = m.StepsLeft
aB:
	ft = int32(*(*uint16)(unsafe.Add(a, uint32(c)+328)))
	if uint32(ft) < 32 {
		cQ = av
		cR = aw
		goto aC
	}
	if ft&1 == 0 {
		fx = av
		fy = aw
		goto aD
	}
	cQ = av
	cR = aw
aC:
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	m.StepsLeft = b - 1
	Fn8453(m, l0, h, c+324, base.B2i32(nP == 768))
	a = m.M
	b = m.StepsLeft
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+328)))
	if nQ&1 == 0 {
		fx = cQ
		fy = cR
		goto aD
	}
	nR = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if nR&4 == 0 {
		goto F
	}
	nS = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	fu = nS - 4
	nT = *(*int32)(unsafe.Add(a, uint32(fu)))
	fv = nT - 1
	*(*int32)(unsafe.Add(a, uint32(fu))) = fv
	if fv != 0 {
		goto F
	}
	nU = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	fw = nU - 4
	if fw == 25542640 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, fw)
	a = m.M
	b = m.StepsLeft
F:
	nV = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(nV)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
v:
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = 25837860
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+328)))
	if t3&4 == 0 {
		goto m
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(c)+340))
	kV = t4 - 4
	t5 = *(*int32)(unsafe.Add(a, uint32(kV)))
	kW = t5 - 1
	*(*int32)(unsafe.Add(a, uint32(kV))) = kW
	if kW != 0 {
		goto m
	}
	t6 = *(*int32)(unsafe.Add(a, uint32(c)+340))
	kX = t6 - 4
	if kX == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, kX)
	a = m.M
	b = m.StepsLeft
	goto m
bt:
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if k6 != 0 {
		goto bQ
	}
	bL = 8409831
bR:
	d3 = l1 + 23
	d4 = l1 + 17
	bM = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	d5 = *(*int32)(unsafe.Add(a, uint32(bM)+12))
	if d5 == 0 {
		i = d3
		j = d4
		h = bL
		ax = 8637602
		goto D
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	if d6 != 0 {
		goto bS
	}
	d7 = 8637602
	d8 = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if d8 != 0 {
		goto bT
	}
	bN = d7
bU:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if k7 == 64 {
		goto bV
	}
	d9 = bN
bW:
	ea = d9
bX:
	i = d3
	j = d4
	h = bL
	ax = ea + d5
	goto D
bs:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+5)))
	if k5 != 0 {
		goto bY
	}
	d0 = 8409831
bZ:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+18)))
	if d1 != 0 {
		goto b0
	}
	d2 = 8637602
b1:
	i = l1 + 14
	j = l1 + 9
	h = d0
	ax = d2
	goto D
bY:
	d0 = l1 + 5
	goto bZ
b0:
	d2 = l1 + d1 + 19
	goto b1
bQ:
	bL = l1 + 5
	goto bR
bS:
	ea = d6
	goto bX
bT:
	bN = d8
	goto bU
bV:
	d9 = d7
	goto bW
aD:
	fz = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+264)) = uint16(fz)
	fA = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = fA
	*(*uint16)(unsafe.Add(a, uint32(c)+200)) = uint16(fz)
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = fA
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = fB
	if fx == fB {
		goto n
	}
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if nW == 513 {
		goto b2
	}
b3:
	aK = l0 + 44
	od = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if od == 768 {
		goto b4
	}
	cX = 0
	S = c + 196
	os = m.G0
	al = os - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = cX
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = cX
	ot = *(*int32)(unsafe.Add(a, uint32(aK)))
	ou = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+8)))
	switch ou {
	case 0:
		cY = 8637602
		goto G
	case 1:
		goto b5
	case 2:
		goto b6
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	cQ = bP
	cR = bg
	goto aC
aE:
	av = bP
	aw = fr
	goto u
aA:
	o = c + 260
	m.StepsLeft = b - 1
	bp = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	ai = c + 196
	cA = m.G0
	F = cA + -64
	m.G0 = F
	m5 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if 0 < m5 {
		g = o
		goto d
	}
	e6 = 0
	if h|base.B2i32(bp == e6) != 0 {
		goto b7
	}
	e7 = e6
b8:
	if e7 == 0 {
		goto b9
	}
	if bp < 0 {
		goto ca
	}
	G = bp
cb:
	if G <= 0 {
		g = o
		goto d
	}
	cB = *(*int32)(unsafe.Add(a, uint32(o)))
	a3 = *(*int32)(unsafe.Add(a, uint32(o)+52))
	e8 = cB + a3
	if e8 == h {
		goto cc
	}
	if base.B2i32(uint32(h) < uint32(cB))|base.B2i32(uint32(e8) <= uint32(h)) != 0 {
		goto aF
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if G < m9-a3 {
		goto aF
	}
	cC = 0
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = cC
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(F)+16)) = uint16(cC)
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = cA + -47
	m.StepsLeft = b - 1
	na = Fn8440(m, cA+-56, h, G, ai)
	a = m.M
	b = m.StepsLeft
	nb = *(*int32)(unsafe.Add(a, uint32(F)+8))
	nc = *(*int32)(unsafe.Add(a, uint32(F)+60))
	m.StepsLeft = b - 1
	cD = Fn8440(m, o, nb, nc, ai)
	a = m.M
	b = m.StepsLeft
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if nd == cC {
		g = cD
		goto d
	}
	fa = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if fa == 25542640 {
		g = cD
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, fa)
	a = m.M
	b = m.StepsLeft
	g = cD
d:
	m.G0 = F - -64
	nk = *(*int32)(unsafe.Add(a, uint32(g)+52))
	aj = nk + 2
	fd = 0
	nl = *(*int32)(unsafe.Add(a, uint32(ai)))
	if fd < nl {
		cL = fd
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aj <= aH {
		cL = 1
		goto H
	}
	cE = *(*int32)(unsafe.Add(a, uint32(g)+52))
	bq = cE + 1
	aI = aj + aH
	if base.B2i32(aI <= aj)|base.B2i32(aI <= 0) != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	cF = Fn1061(m, aI)
	a = m.M
	b = m.StepsLeft
	if cF == 0 {
		goto aG
	}
	if cE < 0 {
		goto aH
	}
	if bq < aH {
		goto cd
	}
	cG = aH
ce:
	if cG < aI {
		goto cf
	}
	cH = aI
cg:
	if cH == 0 {
		goto aH
	}
	nm = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, cF, nm, cH)
aH:
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if nn == 0 {
		goto aI
	}
	fe = *(*int32)(unsafe.Add(a, uint32(g)))
	if fe == 25542640 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn1062(m, fe)
	a = m.M
	b = m.StepsLeft
aI:
	ff = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(ff)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aI
	*(*int32)(unsafe.Add(a, uint32(g))) = cF
	cM = ff
aJ:
	if cM != 0 {
		goto ch
	}
ci:
	m.StepsLeft = b - 1
	br = Fn1018(m, i)
	a = m.M
	b = m.StepsLeft
	aJ = c + 196
	cN = m.G0
	H = cN + -64
	m.G0 = H
	nv = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if 0 < nv {
		goto e
	}
	fj = 0
	if i|base.B2i32(br == fj) != 0 {
		goto cj
	}
	fk = fj
ck:
	if fk == 0 {
		goto cl
	}
	if br < 0 {
		goto cm
	}
	I = br
cn:
	if I <= 0 {
		goto e
	}
	cO = *(*int32)(unsafe.Add(a, uint32(g)))
	a4 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	fl = cO + a4
	if fl == i {
		goto co
	}
	if base.B2i32(uint32(i) < uint32(cO))|base.B2i32(uint32(fl) <= uint32(i)) != 0 {
		goto aK
	}
	nz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if I < nz-a4 {
		goto aK
	}
	cP = 0
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = cP
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(cP)
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = cN + -47
	m.StepsLeft = b - 1
	nA = Fn8440(m, cN+-56, i, I, aJ)
	a = m.M
	b = m.StepsLeft
	nB = *(*int32)(unsafe.Add(a, uint32(H)+8))
	nC = *(*int32)(unsafe.Add(a, uint32(H)+60))
	m.StepsLeft = b - 1
	nD = Fn8440(m, g, nB, nC, aJ)
	a = m.M
	b = m.StepsLeft
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if nE == cP {
		goto e
	}
	fn = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if fn == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, fn)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = H - -64
	nL = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if 0 < nL {
		goto cp
	}
	nM = *(*int32)(unsafe.Add(a, uint32(c)+260))
	fq = 0
	m.StepsLeft = b - 1
	Fn8453(m, l0, nM, c+324, fq)
	a = m.M
	b = m.StepsLeft
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+328)))
	fr = nN & base.B2i32(aX != fq)
	goto aE
as:
	if aX != 0 {
		goto aA
	}
	fr = 0
	goto aE
bw:
	l = c + 260
	m.StepsLeft = b - 1
	bh = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	ac = c + 196
	bQ = m.G0
	v = bQ + -64
	m.G0 = v
	la = *(*int32)(unsafe.Add(a, uint32(ac)))
	if 0 < la {
		d = l
		goto f
	}
	ec = 0
	if h|base.B2i32(bh == ec) != 0 {
		goto cq
	}
	ed = ec
cr:
	if ed == 0 {
		goto cs
	}
	if bh < 0 {
		goto ct
	}
	w = bh
cu:
	if w <= 0 {
		d = l
		goto f
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l)))
	aY = *(*int32)(unsafe.Add(a, uint32(l)+52))
	ee = bR + aY
	if ee == h {
		goto cv
	}
	if base.B2i32(uint32(h) < uint32(bR))|base.B2i32(uint32(ee) <= uint32(h)) != 0 {
		goto aL
	}
	le = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if w < le-aY {
		goto aL
	}
	bS = 0
	*(*int32)(unsafe.Add(a, uint32(v)+60)) = bS
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(v)+16)) = uint16(bS)
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bQ + -47
	m.StepsLeft = b - 1
	lf = Fn8440(m, bQ+-56, h, w, ac)
	a = m.M
	b = m.StepsLeft
	lg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	lh = *(*int32)(unsafe.Add(a, uint32(v)+60))
	m.StepsLeft = b - 1
	bT = Fn8440(m, l, lg, lh, ac)
	a = m.M
	b = m.StepsLeft
	li = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if li == bS {
		d = bT
		goto f
	}
	eg = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if eg == 25542640 {
		d = bT
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, eg)
	a = m.M
	b = m.StepsLeft
	d = bT
f:
	m.G0 = v - -64
	lp = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ad = lp + 2
	ej = 0
	lq = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ej < lq {
		b1 = ej
		goto I
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad <= az {
		b1 = 1
		goto I
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d)+52))
	bi = bU + 1
	aA = ad + az
	if base.B2i32(aA <= ad)|base.B2i32(aA <= 0) != 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	bV = Fn1061(m, aA)
	a = m.M
	b = m.StepsLeft
	if bV == 0 {
		goto aM
	}
	if bU < 0 {
		goto aN
	}
	if bi < az {
		goto cw
	}
	bW = az
cx:
	if bW < aA {
		goto cy
	}
	bX = aA
cz:
	if bX == 0 {
		goto aN
	}
	lr = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, bV, lr, bX)
aN:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ls == 0 {
		goto aO
	}
	ek = *(*int32)(unsafe.Add(a, uint32(d)))
	if ek == 25542640 {
		goto aO
	}
	m.StepsLeft = b - 1
	Fn1062(m, ek)
	a = m.M
	b = m.StepsLeft
aO:
	el = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(el)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(d))) = bV
	b2 = el
aP:
	if b2 != 0 {
		goto cA
	}
cB:
	m.StepsLeft = b - 1
	bj = Fn1018(m, j)
	a = m.M
	b = m.StepsLeft
	ae = c + 196
	b3 = m.G0
	x = b3 + -64
	m.G0 = x
	lA = *(*int32)(unsafe.Add(a, uint32(ae)))
	if 0 < lA {
		e = d
		goto g
	}
	ep = 0
	if j|base.B2i32(bj == ep) != 0 {
		goto cC
	}
	eq = ep
cD:
	if eq == 0 {
		goto cE
	}
	if bj < 0 {
		goto cF
	}
	y = bj
cG:
	if y <= 0 {
		e = d
		goto g
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(d)))
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+52))
	er = b4 + aZ
	if er == j {
		goto cH
	}
	if base.B2i32(uint32(j) < uint32(b4))|base.B2i32(uint32(er) <= uint32(j)) != 0 {
		goto aQ
	}
	lE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if y < lE-aZ {
		goto aQ
	}
	b5 = 0
	*(*int32)(unsafe.Add(a, uint32(x)+60)) = b5
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(x)+16)) = uint16(b5)
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b3 + -47
	m.StepsLeft = b - 1
	lF = Fn8440(m, b3+-56, j, y, ae)
	a = m.M
	b = m.StepsLeft
	lG = *(*int32)(unsafe.Add(a, uint32(x)+8))
	lH = *(*int32)(unsafe.Add(a, uint32(x)+60))
	m.StepsLeft = b - 1
	b6 = Fn8440(m, d, lG, lH, ae)
	a = m.M
	b = m.StepsLeft
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if lI == b5 {
		e = b6
		goto g
	}
	et = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if et == 25542640 {
		e = b6
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, et)
	a = m.M
	b = m.StepsLeft
	e = b6
g:
	m.G0 = x - -64
	lP = *(*int32)(unsafe.Add(a, uint32(e)+52))
	af = lP + 2
	ew = 0
	lQ = *(*int32)(unsafe.Add(a, uint32(ae)))
	if ew < lQ {
		ce = ew
		goto J
	}
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if af <= aB {
		ce = 1
		goto J
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	bk = b7 + 1
	aC = af + aB
	if base.B2i32(aC <= af)|base.B2i32(aC <= 0) != 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	b8 = Fn1061(m, aC)
	a = m.M
	b = m.StepsLeft
	if b8 == 0 {
		goto aR
	}
	if b7 < 0 {
		goto aS
	}
	if bk < aB {
		goto cI
	}
	b9 = aB
cJ:
	if b9 < aC {
		goto cK
	}
	ca = aC
cL:
	if ca == 0 {
		goto aS
	}
	lR = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, b8, lR, ca)
aS:
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if lS == 0 {
		goto aT
	}
	ex = *(*int32)(unsafe.Add(a, uint32(e)))
	if ex == 25542640 {
		goto aT
	}
	m.StepsLeft = b - 1
	Fn1062(m, ex)
	a = m.M
	b = m.StepsLeft
aT:
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aC
	*(*int32)(unsafe.Add(a, uint32(e))) = b8
	cf = ey
aU:
	if cf != 0 {
		goto cM
	}
cN:
	m.StepsLeft = b - 1
	bl = Fn1018(m, i)
	a = m.M
	b = m.StepsLeft
	aD = c + 196
	cg = m.G0
	z = cg + -64
	m.G0 = z
	l3 = *(*int32)(unsafe.Add(a, uint32(aD)))
	if 0 < l3 {
		goto h
	}
	eC = 0
	if i|base.B2i32(bl == eC) != 0 {
		goto cO
	}
	eD = eC
cP:
	if eD == 0 {
		goto cQ
	}
	if bl < 0 {
		goto cR
	}
	A = bl
cS:
	if A <= 0 {
		goto h
	}
	ch = *(*int32)(unsafe.Add(a, uint32(e)))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eE = ch + a0
	if eE == i {
		goto cT
	}
	if base.B2i32(uint32(i) < uint32(ch))|base.B2i32(uint32(eE) <= uint32(i)) != 0 {
		goto aV
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if A < l7-a0 {
		goto aV
	}
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(z)+60)) = ci
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(z)+16)) = uint16(ci)
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = cg + -47
	m.StepsLeft = b - 1
	l8 = Fn8440(m, cg+-56, i, A, aD)
	a = m.M
	b = m.StepsLeft
	l9 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ma = *(*int32)(unsafe.Add(a, uint32(z)+60))
	m.StepsLeft = b - 1
	mb = Fn8440(m, e, l9, ma, aD)
	a = m.M
	b = m.StepsLeft
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if mc == ci {
		goto h
	}
	eG = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if eG == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, eG)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = z - -64
	eJ = 0
	mj = *(*int32)(unsafe.Add(a, uint32(c)+196))
	if eJ < mj {
		goto at
	}
	mk = *(*int32)(unsafe.Add(a, uint32(c)+260))
	eK = 0
	m.StepsLeft = b - 1
	Fn8453(m, l0, mk, c+324, eK)
	a = m.M
	b = m.StepsLeft
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(c)+328)))
	if ml&1 != 0 {
		goto at
	}
	av = eJ
	aw = eK
	goto u
cq:
	ed = base.B2i32(-1 <= bh)
	goto cr
cs:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 1
	d = l
	goto f
ct:
	m.StepsLeft = b - 1
	lb = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	w = lb
	goto cu
cv:
	lc = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if !(lc-aY <= w) {
		ef = w + aY
		*(*int32)(unsafe.Add(a, uint32(l)+52)) = ef
		ld = 0
		*(*uint8)(unsafe.Add(a, uint32(ef+bR))) = uint8(ld)
		d = l
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(ac))) = 5
	d = l
	goto f
aL:
	eh = 0
	m.StepsLeft = b - 1
	lj = Fn8438(m, l, w+aY+1, eh, ac)
	a = m.M
	b = m.StepsLeft
	if lj == eh {
		d = l
		goto f
	}
	if w != 0 {
		goto cU
	}
cV:
	lm = *(*int32)(unsafe.Add(a, uint32(l)+52))
	ei = lm + w
	*(*int32)(unsafe.Add(a, uint32(l)+52)) = ei
	ln = *(*int32)(unsafe.Add(a, uint32(l)))
	lo = 0
	*(*uint8)(unsafe.Add(a, uint32(ln+ei))) = uint8(lo)
	d = l
	goto f
cU:
	lk = *(*int32)(unsafe.Add(a, uint32(l)))
	ll = *(*int32)(unsafe.Add(a, uint32(l)+52))
	base.MemoryCopy(m, lk+ll, h, w)
	goto cV
I:
	b2 = b1
	goto aP
aM:
	if ad <= 0 {
		goto aW
	}
	m.StepsLeft = b - 1
	bY = Fn1061(m, ad)
	a = m.M
	b = m.StepsLeft
	if bY == 0 {
		goto aW
	}
	if bU < 0 {
		goto aX
	}
	if bi < az {
		goto cW
	}
	bZ = az
cX:
	if bZ < ad {
		goto cY
	}
	b0 = ad
cZ:
	if b0 == 0 {
		goto aX
	}
	lt = *(*int32)(unsafe.Add(a, uint32(d)))
	base.MemoryCopy(m, bY, lt, b0)
aX:
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if lu == 0 {
		goto aY
	}
	em = *(*int32)(unsafe.Add(a, uint32(d)))
	if em == 25542640 {
		goto aY
	}
	m.StepsLeft = b - 1
	Fn1062(m, em)
	a = m.M
	b = m.StepsLeft
aY:
	en = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(en)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(d))) = bY
	b2 = en
	goto aP
cw:
	bW = bi
	goto cx
cy:
	bX = bW
	goto cz
aW:
	*(*int32)(unsafe.Add(a, uint32(ac))) = 7
	b1 = 0
	goto I
cW:
	bZ = bi
	goto cX
cY:
	b0 = bZ
	goto cZ
cA:
	eo = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = eo + 1
	lv = *(*int32)(unsafe.Add(a, uint32(d)))
	lw = 95
	*(*uint8)(unsafe.Add(a, uint32(eo+lv))) = uint8(lw)
	lx = *(*int32)(unsafe.Add(a, uint32(d)))
	ly = *(*int32)(unsafe.Add(a, uint32(d)+52))
	lz = 0
	*(*uint8)(unsafe.Add(a, uint32(lx+ly))) = uint8(lz)
	goto cB
cC:
	eq = base.B2i32(-1 <= bj)
	goto cD
cE:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 1
	e = d
	goto g
cF:
	m.StepsLeft = b - 1
	lB = Fn1018(m, j)
	a = m.M
	b = m.StepsLeft
	y = lB
	goto cG
cH:
	lC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(lC-aZ <= y) {
		es = y + aZ
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = es
		lD = 0
		*(*uint8)(unsafe.Add(a, uint32(es+b4))) = uint8(lD)
		e = d
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(ae))) = 5
	e = d
	goto g
aQ:
	eu = 0
	m.StepsLeft = b - 1
	lJ = Fn8438(m, d, y+aZ+1, eu, ae)
	a = m.M
	b = m.StepsLeft
	if lJ == eu {
		e = d
		goto g
	}
	if y != 0 {
		goto c0
	}
c1:
	lM = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ev = lM + y
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = ev
	lN = *(*int32)(unsafe.Add(a, uint32(d)))
	lO = 0
	*(*uint8)(unsafe.Add(a, uint32(lN+ev))) = uint8(lO)
	e = d
	goto g
c0:
	lK = *(*int32)(unsafe.Add(a, uint32(d)))
	lL = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, lK+lL, j, y)
	goto c1
J:
	cf = ce
	goto aU
aR:
	if af <= 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	cb = Fn1061(m, af)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		goto aZ
	}
	if b7 < 0 {
		goto a0
	}
	if bk < aB {
		goto c2
	}
	cc = aB
c3:
	if cc < af {
		goto c4
	}
	cd = af
c5:
	if cd == 0 {
		goto a0
	}
	lT = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, cb, lT, cd)
a0:
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if lU == 0 {
		goto a1
	}
	ez = *(*int32)(unsafe.Add(a, uint32(e)))
	if ez == 25542640 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn1062(m, ez)
	a = m.M
	b = m.StepsLeft
a1:
	eA = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(eA)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = af
	*(*int32)(unsafe.Add(a, uint32(e))) = cb
	cf = eA
	goto aU
cI:
	b9 = bk
	goto cJ
cK:
	ca = b9
	goto cL
aZ:
	*(*int32)(unsafe.Add(a, uint32(ae))) = 7
	ce = 0
	goto J
c2:
	cc = bk
	goto c3
c4:
	cd = cc
	goto c5
cM:
	eB = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = eB + 1
	lV = *(*int32)(unsafe.Add(a, uint32(e)))
	lW = 95
	*(*uint8)(unsafe.Add(a, uint32(eB+lV))) = uint8(lW)
	lX = *(*int32)(unsafe.Add(a, uint32(e)))
	lY = *(*int32)(unsafe.Add(a, uint32(e)+52))
	lZ = 0
	*(*uint8)(unsafe.Add(a, uint32(lX+lY))) = uint8(lZ)
	goto cN
cO:
	eD = base.B2i32(-1 <= bl)
	goto cP
cQ:
	*(*int32)(unsafe.Add(a, uint32(aD))) = 1
	goto h
cR:
	m.StepsLeft = b - 1
	l4 = Fn1018(m, i)
	a = m.M
	b = m.StepsLeft
	A = l4
	goto cS
cT:
	l5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(l5-a0 <= A) {
		eF = A + a0
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = eF
		l6 = 0
		*(*uint8)(unsafe.Add(a, uint32(eF+ch))) = uint8(l6)
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(aD))) = 5
	goto h
aV:
	eH = 0
	m.StepsLeft = b - 1
	md = Fn8438(m, e, A+a0+1, eH, aD)
	a = m.M
	b = m.StepsLeft
	if md == eH {
		goto h
	}
	if A != 0 {
		goto c6
	}
c7:
	mg = *(*int32)(unsafe.Add(a, uint32(e)+52))
	eI = mg + A
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = eI
	mh = *(*int32)(unsafe.Add(a, uint32(e)))
	mi = 0
	*(*uint8)(unsafe.Add(a, uint32(mh+eI))) = uint8(mi)
	goto h
c6:
	me = *(*int32)(unsafe.Add(a, uint32(e)))
	mf = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, me+mf, i, A)
	goto c7
bx:
	eM = base.B2i32(-1 <= bm)
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 1
	f = n
	goto b
bA:
	m.StepsLeft = b - 1
	mn = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	C = mn
	goto bB
bC:
	mo = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if !(mo-a1 <= C) {
		eO = C + a1
		*(*int32)(unsafe.Add(a, uint32(n)+52)) = eO
		mp = 0
		*(*uint8)(unsafe.Add(a, uint32(eO+ck))) = uint8(mp)
		f = n
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(ag))) = 5
	f = n
	goto b
au:
	eQ = 0
	m.StepsLeft = b - 1
	mv = Fn8438(m, n, C+a1+1, eQ, ag)
	a = m.M
	b = m.StepsLeft
	if mv == eQ {
		f = n
		goto b
	}
	if C != 0 {
		goto c8
	}
c9:
	my = *(*int32)(unsafe.Add(a, uint32(n)+52))
	eR = my + C
	*(*int32)(unsafe.Add(a, uint32(n)+52)) = eR
	mz = *(*int32)(unsafe.Add(a, uint32(n)))
	mA = 0
	*(*uint8)(unsafe.Add(a, uint32(mz+eR))) = uint8(mA)
	f = n
	goto b
c8:
	mw = *(*int32)(unsafe.Add(a, uint32(n)))
	mx = *(*int32)(unsafe.Add(a, uint32(n)+52))
	base.MemoryCopy(m, mw+mx, h, C)
	goto c9
E:
	cv = cu
	goto ay
av:
	if ah <= 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	cr = Fn1061(m, ah)
	a = m.M
	b = m.StepsLeft
	if cr == 0 {
		goto a2
	}
	if cn < 0 {
		goto a3
	}
	if bn < aE {
		goto da
	}
	cs = aE
db:
	if cs < ah {
		goto dc
	}
	ct = ah
dd:
	if ct == 0 {
		goto a3
	}
	mF = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, cr, mF, ct)
a3:
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if mG == 0 {
		goto a4
	}
	eV = *(*int32)(unsafe.Add(a, uint32(f)))
	if eV == 25542640 {
		goto a4
	}
	m.StepsLeft = b - 1
	Fn1062(m, eV)
	a = m.M
	b = m.StepsLeft
a4:
	eW = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(eW)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ah
	*(*int32)(unsafe.Add(a, uint32(f))) = cr
	cv = eW
	goto ay
bD:
	cp = bn
	goto bE
bF:
	cq = cp
	goto bG
a2:
	*(*int32)(unsafe.Add(a, uint32(ag))) = 7
	cu = 0
	goto E
da:
	cs = bn
	goto db
dc:
	ct = cs
	goto dd
bH:
	eX = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = eX + 1
	mH = *(*int32)(unsafe.Add(a, uint32(f)))
	mI = 95
	*(*uint8)(unsafe.Add(a, uint32(eX+mH))) = uint8(mI)
	mJ = *(*int32)(unsafe.Add(a, uint32(f)))
	mK = *(*int32)(unsafe.Add(a, uint32(f)+52))
	mL = 0
	*(*uint8)(unsafe.Add(a, uint32(mJ+mK))) = uint8(mL)
	goto bI
bJ:
	eZ = base.B2i32(-1 <= bo)
	goto bK
bL:
	*(*int32)(unsafe.Add(a, uint32(aG))) = 1
	goto c
bM:
	m.StepsLeft = b - 1
	mN = Fn1018(m, j)
	a = m.M
	b = m.StepsLeft
	E = mN
	goto bN
bO:
	mO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(mO-a2 <= E) {
		e1 = E + a2
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = e1
		mP = 0
		*(*uint8)(unsafe.Add(a, uint32(e1+cx))) = uint8(mP)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = 5
	goto c
az:
	e3 = 0
	m.StepsLeft = b - 1
	mW = Fn8438(m, f, E+a2+1, e3, aG)
	a = m.M
	b = m.StepsLeft
	if mW == e3 {
		goto c
	}
	if E != 0 {
		goto de
	}
df:
	mZ = *(*int32)(unsafe.Add(a, uint32(f)+52))
	e4 = mZ + E
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = e4
	m0 = *(*int32)(unsafe.Add(a, uint32(f)))
	m1 = 0
	*(*uint8)(unsafe.Add(a, uint32(m0+e4))) = uint8(m1)
	goto c
de:
	mX = *(*int32)(unsafe.Add(a, uint32(f)))
	mY = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, mX+mY, j, E)
	goto df
bP:
	av = cz
	aw = bg
	goto u
b7:
	e7 = base.B2i32(-1 <= bp)
	goto b8
b9:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 1
	g = o
	goto d
ca:
	m.StepsLeft = b - 1
	m6 = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	G = m6
	goto cb
cc:
	m7 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if !(m7-a3 <= G) {
		e9 = G + a3
		*(*int32)(unsafe.Add(a, uint32(o)+52)) = e9
		m8 = 0
		*(*uint8)(unsafe.Add(a, uint32(e9+cB))) = uint8(m8)
		g = o
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 5
	g = o
	goto d
aF:
	fb = 0
	m.StepsLeft = b - 1
	ne = Fn8438(m, o, G+a3+1, fb, ai)
	a = m.M
	b = m.StepsLeft
	if ne == fb {
		g = o
		goto d
	}
	if G != 0 {
		goto dg
	}
dh:
	nh = *(*int32)(unsafe.Add(a, uint32(o)+52))
	fc = nh + G
	*(*int32)(unsafe.Add(a, uint32(o)+52)) = fc
	ni = *(*int32)(unsafe.Add(a, uint32(o)))
	nj = 0
	*(*uint8)(unsafe.Add(a, uint32(ni+fc))) = uint8(nj)
	g = o
	goto d
dg:
	nf = *(*int32)(unsafe.Add(a, uint32(o)))
	ng = *(*int32)(unsafe.Add(a, uint32(o)+52))
	base.MemoryCopy(m, nf+ng, h, G)
	goto dh
H:
	cM = cL
	goto aJ
aG:
	if aj <= 0 {
		goto a5
	}
	m.StepsLeft = b - 1
	cI = Fn1061(m, aj)
	a = m.M
	b = m.StepsLeft
	if cI == 0 {
		goto a5
	}
	if cE < 0 {
		goto a6
	}
	if bq < aH {
		goto di
	}
	cJ = aH
dj:
	if cJ < aj {
		goto dk
	}
	cK = aj
dl:
	if cK == 0 {
		goto a6
	}
	no = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, cI, no, cK)
a6:
	np = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if np == 0 {
		goto a7
	}
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	if fg == 25542640 {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn1062(m, fg)
	a = m.M
	b = m.StepsLeft
a7:
	fh = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(fh)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aj
	*(*int32)(unsafe.Add(a, uint32(g))) = cI
	cM = fh
	goto aJ
cd:
	cG = bq
	goto ce
cf:
	cH = cG
	goto cg
a5:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 7
	cL = 0
	goto H
di:
	cJ = bq
	goto dj
dk:
	cK = cJ
	goto dl
ch:
	fi = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = fi + 1
	nq = *(*int32)(unsafe.Add(a, uint32(g)))
	nr = 95
	*(*uint8)(unsafe.Add(a, uint32(fi+nq))) = uint8(nr)
	ns = *(*int32)(unsafe.Add(a, uint32(g)))
	nt = *(*int32)(unsafe.Add(a, uint32(g)+52))
	nu = 0
	*(*uint8)(unsafe.Add(a, uint32(ns+nt))) = uint8(nu)
	goto ci
cj:
	fk = base.B2i32(-1 <= br)
	goto ck
cl:
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 1
	goto e
cm:
	m.StepsLeft = b - 1
	nw = Fn1018(m, i)
	a = m.M
	b = m.StepsLeft
	I = nw
	goto cn
co:
	nx = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(nx-a4 <= I) {
		fm = I + a4
		*(*int32)(unsafe.Add(a, uint32(g)+52)) = fm
		ny = 0
		*(*uint8)(unsafe.Add(a, uint32(fm+cO))) = uint8(ny)
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aJ))) = 5
	goto e
aK:
	fo = 0
	m.StepsLeft = b - 1
	nF = Fn8438(m, g, I+a4+1, fo, aJ)
	a = m.M
	b = m.StepsLeft
	if nF == fo {
		goto e
	}
	if I != 0 {
		goto dm
	}
dn:
	nI = *(*int32)(unsafe.Add(a, uint32(g)+52))
	fp = nI + I
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = fp
	nJ = *(*int32)(unsafe.Add(a, uint32(g)))
	nK = 0
	*(*uint8)(unsafe.Add(a, uint32(nJ+fp))) = uint8(nK)
	goto e
dm:
	nG = *(*int32)(unsafe.Add(a, uint32(g)))
	nH = *(*int32)(unsafe.Add(a, uint32(g)+52))
	base.MemoryCopy(m, nG+nH, i, I)
	goto dn
cp:
	av = bP
	aw = bg
	goto u
a:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 25837860
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	if tV&4 == 0 {
		goto K
	}
	tW = *(*int32)(unsafe.Add(a, uint32(c)+212))
	kP = tW - 4
	tX = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = tX - 1
	*(*int32)(unsafe.Add(a, uint32(kP))) = kQ
	if kQ != 0 {
		goto K
	}
	tY = *(*int32)(unsafe.Add(a, uint32(c)+212))
	kR = tY - 4
	if kR == 25542640 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, kR)
	a = m.M
	b = m.StepsLeft
K:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 25837860
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+264)))
	if tZ&4 == 0 {
		goto v
	}
	t0 = *(*int32)(unsafe.Add(a, uint32(c)+276))
	kS = t0 - 4
	t1 = *(*int32)(unsafe.Add(a, uint32(kS)))
	kT = t1 - 1
	*(*int32)(unsafe.Add(a, uint32(kS))) = kT
	if kT != 0 {
		goto v
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(c)+276))
	kU = t2 - 4
	if kU == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, kU)
	a = m.M
	b = m.StepsLeft
	goto v
o:
	hs = c + 260
	qL = *(*int32)(unsafe.Add(a, uint32(c)+268))
	ht = int32(*(*int16)(unsafe.Add(a, uint32(c)+264)))
	if ht < 0 {
		goto do
	}
	hu = ht >> 5
dp:
	da = l0 + 336
	qM = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	hv = int32(*(*int16)(unsafe.Add(a, uint32(l0)+340)))
	if hv < 0 {
		goto dq
	}
	hw = hv >> 5
dr:
	db = l0 + 400
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	hx = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if hx < 0 {
		goto ds
	}
	hy = hx >> 5
dt:
	m.StepsLeft = b - 1
	Fn8777(m, hs, hu, da, hw, db, hy)
	a = m.M
	b = m.StepsLeft
	qO = *(*int32)(unsafe.Add(a, uint32(c)+268))
	hz = int32(*(*int16)(unsafe.Add(a, uint32(c)+264)))
	if hz < 0 {
		goto du
	}
	hA = hz >> 5
dv:
	dc = l0 + 464
	qP = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	hB = int32(*(*int16)(unsafe.Add(a, uint32(l0)+468)))
	if hB < 0 {
		goto dw
	}
	hC = hB >> 5
dx:
	dd = l0 + 528
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	hD = int32(*(*int16)(unsafe.Add(a, uint32(l0)+532)))
	if hD < 0 {
		goto dy
	}
	hE = hD >> 5
dz:
	m.StepsLeft = b - 1
	Fn8777(m, hs, hA, dc, hC, dd, hE)
	a = m.M
	b = m.StepsLeft
	Z = c + 192
	ar = 0
	qR = m.G0
	k = qR - 80
	m.G0 = k
	qS = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ar < qS {
		r = ar
		goto j
	}
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch qT {
	case 0:
		r = ar
		goto j
	case 1:
		goto dA
	case 2:
		goto dB
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dC:
	aN = l0 + 44
	p0 = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if p0 == 768 {
		goto dD
	}
	c8 = 0
	Y = c + 196
	qf = m.G0
	ap = qf - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = c8
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = c8
	qg = *(*int32)(unsafe.Add(a, uint32(aN)))
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+8)))
	switch qh {
	case 0:
		c9 = 8637602
		goto L
	case 1:
		goto dE
	case 2:
		goto dF
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if pR&4 == 0 {
		goto M
	}
	pS = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	gR = pS - 4
	pT = *(*int32)(unsafe.Add(a, uint32(gR)))
	gS = pT - 1
	*(*int32)(unsafe.Add(a, uint32(gR))) = gS
	if gS != 0 {
		goto M
	}
	pU = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	gT = pU - 4
	if gT == 25542640 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, gT)
	a = m.M
	b = m.StepsLeft
M:
	pV = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(pV)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(ao))) = 25837860
	pW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if pW&4 == 0 {
		goto a
	}
	pX = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	gU = pX - 4
	pY = *(*int32)(unsafe.Add(a, uint32(gU)))
	gV = pY - 1
	*(*int32)(unsafe.Add(a, uint32(gU))) = gV
	if gV != 0 {
		goto a
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	gW = pZ - 4
	if gW == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, gW)
	a = m.M
	b = m.StepsLeft
	goto a
p:
	if k8 != 0 {
		goto dC
	}
	goto o
N:
	pJ = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(pJ)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25837860
	m.StepsLeft = b - 1
	ao = Fn8750(m, c+128, c+196, 0)
	a = m.M
	b = m.StepsLeft
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if pK&1 != 0 {
		goto dG
	}
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+264)))
	if uint32(pL) <= 31 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ao
	gN = c + 260
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gN
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	m.StepsLeft = b - 1
	Fn8547(m, l0+124, c+8, 2, gN, c+72)
	a = m.M
	b = m.StepsLeft
dI:
	*(*int32)(unsafe.Add(a, uint32(ao))) = 25837860
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if pN&4 == 0 {
		goto p
	}
	pO = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	gO = pO - 4
	pP = *(*int32)(unsafe.Add(a, uint32(gO)))
	gP = pP - 1
	*(*int32)(unsafe.Add(a, uint32(gO))) = gP
	if gP != 0 {
		goto p
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	gQ = pQ - 4
	if gQ == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, gQ)
	a = m.M
	b = m.StepsLeft
	goto p
dJ:
	c4 = 0
	W = c + 196
	pu = m.G0
	an = pu - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = c4
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = c4
	pv = *(*int32)(unsafe.Add(a, uint32(aM)))
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	switch pw {
	case 0:
		c5 = 8637602
		goto O
	case 1:
		goto dK
	case 2:
		goto dL
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dM:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if pl&4 == 0 {
		goto P
	}
	pm = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	gy = pm - 4
	pn = *(*int32)(unsafe.Add(a, uint32(gy)))
	gz = pn - 1
	*(*int32)(unsafe.Add(a, uint32(gy))) = gz
	if gz != 0 {
		goto P
	}
	po = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	gA = po - 4
	if gA == 25542640 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, gA)
	a = m.M
	b = m.StepsLeft
P:
	pp = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(pp)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(T))) = 25837860
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if pq&4 == 0 {
		goto a
	}
	pr = *(*int32)(unsafe.Add(a, uint32(T)+16))
	gB = pr - 4
	ps = *(*int32)(unsafe.Add(a, uint32(gB)))
	gC = ps - 1
	*(*int32)(unsafe.Add(a, uint32(gB))) = gC
	if gC != 0 {
		goto a
	}
	pt = *(*int32)(unsafe.Add(a, uint32(T)+16))
	gD = pt - 4
	if gD == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, gD)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	if fy == 0 {
		goto p
	}
	oP = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if oP == 513 {
		goto dN
	}
dO:
	aM = l0 + 84
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if o6 != 768 {
		goto dJ
	}
	c2 = 0
	a7 = c + 196
	o7 = m.G0
	V = o7 - 80
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+76)) = c2
	*(*int32)(unsafe.Add(a, uint32(V)+72)) = c2
	o8 = *(*int32)(unsafe.Add(a, uint32(aM)))
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	switch o9 {
	case 0:
		c3 = 8637602
		goto Q
	case 1:
		goto dP
	case 2:
		goto dQ
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	oH = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(oH)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25837860
	m.StepsLeft = b - 1
	T = Fn8750(m, c+128, c+196, 0)
	a = m.M
	b = m.StepsLeft
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if f5&1 != 0 {
		goto dM
	}
	oI = *(*int32)(unsafe.Add(a, uint32(T)+8))
	bs = base.I32_extend16_s(f5)
	if bs < 0 {
		goto dR
	}
	aL = bs >> 5
dS:
	if aL != 0 {
		goto dT
	}
	f9 = bs
dU:
	*(*int32)(unsafe.Add(a, uint32(T))) = 25837860
	if f9&4 == 0 {
		goto n
	}
	oM = *(*int32)(unsafe.Add(a, uint32(T)+16))
	ga = oM - 4
	oN = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = oN - 1
	*(*int32)(unsafe.Add(a, uint32(ga))) = gb
	if gb != 0 {
		goto n
	}
	oO = *(*int32)(unsafe.Add(a, uint32(T)+16))
	gc = oO - 4
	if gc == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, gc)
	a = m.M
	b = m.StepsLeft
	goto n
b2:
	cS = l0 + 44
	cT = 0
	Q = c + 196
	nX = m.G0
	ak = nX - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = cT
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = cT
	nY = *(*int32)(unsafe.Add(a, uint32(cS)))
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+8)))
	switch nZ {
	case 0:
		cU = 8637602
		goto S
	case 1:
		goto dV
	case 2:
		goto dW
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dX:
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	if oc&1 == 0 {
		goto R
	}
	goto b3
S:
	m.StepsLeft = b - 1
	n1 = Fn8533(m, nY, cU, 8408917, cT, j, ak+8, ak+12)
	a = m.M
	b = m.StepsLeft
	n2 = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	if n2 <= 0 {
		goto dY
	}
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+4)))
	if n7&4 == 0 {
		goto T
	}
	n8 = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	fI = n8 - 4
	n9 = *(*int32)(unsafe.Add(a, uint32(fI)))
	fJ = n9 - 1
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	if fJ != 0 {
		goto T
	}
	oa = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	fK = oa - 4
	if fK == 25542640 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, fK)
	a = m.M
	b = m.StepsLeft
T:
	ob = 1
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(ob)
	*(*int64)(unsafe.Add(a, uint32(Q)+12)) = 0
dZ:
	m.G0 = ak + 16
	goto dX
dV:
	cU = l0 + 67
	goto S
dW:
	n0 = *(*int32)(unsafe.Add(a, uint32(cS)+32))
	fC = *(*int32)(unsafe.Add(a, uint32(n0)+4))
	if fC != 0 {
		goto d0
	}
	fD = 8637602
d1:
	cU = fD
	goto S
d0:
	fD = fC
	goto d1
dY:
	n3 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+4)))
	if fE&1 != 0 {
		goto d2
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	fF = base.I32_extend16_s(fE)
	if fF < 0 {
		goto d3
	}
	fG = fF >> 5
d4:
	fH = fG
d5:
	m.StepsLeft = b - 1
	n6 = Fn8759(m, Q, 0, fH, n1, 0, n3)
	a = m.M
	b = m.StepsLeft
	goto dZ
d2:
	n4 = 2
	*(*uint16)(unsafe.Add(a, uint32(Q)+4)) = uint16(n4)
	fH = 0
	goto d5
d3:
	fG = n5
	goto d4
b4:
	cV = 0
	a5 = c + 196
	oe = m.G0
	R = oe - 80
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+76)) = cV
	*(*int32)(unsafe.Add(a, uint32(R)+72)) = cV
	of = *(*int32)(unsafe.Add(a, uint32(aK)))
	og = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+8)))
	switch og {
	case 0:
		cW = 8637602
		goto U
	case 1:
		goto d6
	case 2:
		goto d7
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	goto R
U:
	m.StepsLeft = b - 1
	oi = Fn8533(m, of, cW, 8432203, cV, j, R+72, R+76)
	a = m.M
	b = m.StepsLeft
	oj = *(*int32)(unsafe.Add(a, uint32(R)+76))
	if 0 < oj {
		goto a8
	}
	fN = *(*int32)(unsafe.Add(a, uint32(R)+72))
	if fN <= 0 {
		goto a8
	}
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+4)))
	if fO&1 != 0 {
		goto d9
	}
	ol = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	fP = base.I32_extend16_s(fO)
	if fP < 0 {
		goto ea
	}
	fQ = fP >> 5
eb:
	fR = fQ
ec:
	m.StepsLeft = b - 1
	om = Fn8759(m, a5, 0, fR, oi, 0, fN)
	a = m.M
	b = m.StepsLeft
w:
	m.G0 = R + 80
	goto d8
d6:
	cW = l0 + 67
	goto U
d7:
	oh = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	fL = *(*int32)(unsafe.Add(a, uint32(oh)+4))
	if fL != 0 {
		goto ed
	}
	fM = 8637602
ee:
	cW = fM
	goto U
ed:
	fM = fL
	goto ee
a8:
	m.StepsLeft = b - 1
	a6 = Fn8756(m, R+8, j, -1)
	a = m.M
	b = m.StepsLeft
	fS = 0
	m.StepsLeft = b - 1
	on = Fn8750(m, a5, a6, fS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a6))) = 25837860
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(a6)+4)))
	if oo&4 == fS {
		goto w
	}
	op = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	fT = op - 4
	oq = *(*int32)(unsafe.Add(a, uint32(fT)))
	fU = oq - 1
	*(*int32)(unsafe.Add(a, uint32(fT))) = fU
	if fU != 0 {
		goto w
	}
	or = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	fV = or - 4
	if fV == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, fV)
	a = m.M
	b = m.StepsLeft
	goto w
d9:
	ok = 2
	*(*uint16)(unsafe.Add(a, uint32(a5)+4)) = uint16(ok)
	fR = 0
	goto ec
ea:
	fQ = ol
	goto eb
G:
	m.StepsLeft = b - 1
	ow = Fn8533(m, ot, cY, 8432203, cX, j, al+8, al+12)
	a = m.M
	b = m.StepsLeft
	ox = *(*int32)(unsafe.Add(a, uint32(al)+12))
	if ox <= 0 {
		goto ef
	}
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if oC&4 == 0 {
		goto V
	}
	oD = *(*int32)(unsafe.Add(a, uint32(S)+16))
	f2 = oD - 4
	oE = *(*int32)(unsafe.Add(a, uint32(f2)))
	f3 = oE - 1
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	if f3 != 0 {
		goto V
	}
	oF = *(*int32)(unsafe.Add(a, uint32(S)+16))
	f4 = oF - 4
	if f4 == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, f4)
	a = m.M
	b = m.StepsLeft
V:
	oG = 1
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(oG)
	*(*int64)(unsafe.Add(a, uint32(S)+12)) = 0
eg:
	m.G0 = al + 16
	goto R
b5:
	cY = l0 + 67
	goto G
b6:
	ov = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	fW = *(*int32)(unsafe.Add(a, uint32(ov)+4))
	if fW != 0 {
		goto eh
	}
	fX = 8637602
ei:
	cY = fX
	goto G
eh:
	fX = fW
	goto ei
ef:
	oy = *(*int32)(unsafe.Add(a, uint32(al)+8))
	fY = int32(*(*uint16)(unsafe.Add(a, uint32(S)+4)))
	if fY&1 != 0 {
		goto ej
	}
	oA = *(*int32)(unsafe.Add(a, uint32(S)+8))
	fZ = base.I32_extend16_s(fY)
	if fZ < 0 {
		goto ek
	}
	f0 = fZ >> 5
el:
	f1 = f0
em:
	m.StepsLeft = b - 1
	oB = Fn8759(m, S, 0, f1, ow, 0, oy)
	a = m.M
	b = m.StepsLeft
	goto eg
ej:
	oz = 2
	*(*uint16)(unsafe.Add(a, uint32(S)+4)) = uint16(oz)
	f1 = 0
	goto em
ek:
	f0 = oA
	goto el
dR:
	aL = oI
	goto dS
dT:
	oJ = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if bs&2 != 0 {
		goto en
	}
	f6 = oJ
eo:
	f7 = 0
	if f7 < aL {
		goto ep
	}
	f8 = f7
eq:
	m.StepsLeft = b - 1
	oK = Fn8749(m, c+260, f6, aL>>31&aL, f8)
	a = m.M
	b = m.StepsLeft
	oL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	f9 = oL
	goto dU
en:
	f6 = T + 6
	goto eo
ep:
	f8 = aL
	goto eq
dN:
	cZ = l0 + 84
	c0 = 0
	U = c + 196
	oQ = m.G0
	am = oQ - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = c0
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = c0
	oR = *(*int32)(unsafe.Add(a, uint32(cZ)))
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+8)))
	switch oS {
	case 0:
		c1 = 8637602
		goto W
	case 1:
		goto er
	case 2:
		goto es
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
et:
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+200)))
	if o5&1 == 0 {
		goto N
	}
	goto dO
W:
	m.StepsLeft = b - 1
	oU = Fn8533(m, oR, c1, 8408943, c0, i, am+8, am+12)
	a = m.M
	b = m.StepsLeft
	oV = *(*int32)(unsafe.Add(a, uint32(am)+12))
	if oV <= 0 {
		goto eu
	}
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if o0&4 == 0 {
		goto X
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	gj = o1 - 4
	o2 = *(*int32)(unsafe.Add(a, uint32(gj)))
	gk = o2 - 1
	*(*int32)(unsafe.Add(a, uint32(gj))) = gk
	if gk != 0 {
		goto X
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(U)+16))
	gl = o3 - 4
	if gl == 25542640 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, gl)
	a = m.M
	b = m.StepsLeft
X:
	o4 = 1
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(o4)
	*(*int64)(unsafe.Add(a, uint32(U)+12)) = 0
ev:
	m.G0 = am + 16
	goto et
er:
	c1 = l0 + 107
	goto W
es:
	oT = *(*int32)(unsafe.Add(a, uint32(cZ)+32))
	gd = *(*int32)(unsafe.Add(a, uint32(oT)+4))
	if gd != 0 {
		goto ew
	}
	ge = 8637602
ex:
	c1 = ge
	goto W
ew:
	ge = gd
	goto ex
eu:
	oW = *(*int32)(unsafe.Add(a, uint32(am)+8))
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(U)+4)))
	if gf&1 != 0 {
		goto ey
	}
	oY = *(*int32)(unsafe.Add(a, uint32(U)+8))
	gg = base.I32_extend16_s(gf)
	if gg < 0 {
		goto ez
	}
	gh = gg >> 5
eA:
	gi = gh
eB:
	m.StepsLeft = b - 1
	oZ = Fn8759(m, U, 0, gi, oU, 0, oW)
	a = m.M
	b = m.StepsLeft
	goto ev
ey:
	oX = 2
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(oX)
	gi = 0
	goto eB
ez:
	gh = oY
	goto eA
Q:
	m.StepsLeft = b - 1
	pb = Fn8533(m, o8, c3, 8446592, c2, i, V+72, V+76)
	a = m.M
	b = m.StepsLeft
	pc = *(*int32)(unsafe.Add(a, uint32(V)+76))
	if 0 < pc {
		goto a9
	}
	gp = *(*int32)(unsafe.Add(a, uint32(V)+72))
	if gp <= 0 {
		goto a9
	}
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+4)))
	if gq&1 != 0 {
		goto eC
	}
	pe = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	gr = base.I32_extend16_s(gq)
	if gr < 0 {
		goto eD
	}
	gs = gr >> 5
eE:
	gt = gs
eF:
	m.StepsLeft = b - 1
	pf = Fn8759(m, a7, 0, gt, pb, 0, gp)
	a = m.M
	b = m.StepsLeft
x:
	m.G0 = V + 80
	goto N
dP:
	c3 = l0 + 107
	goto Q
dQ:
	pa = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	gm = *(*int32)(unsafe.Add(a, uint32(pa)+4))
	if gm != 0 {
		goto eG
	}
	gn = 8637602
eH:
	c3 = gn
	goto Q
eG:
	gn = gm
	goto eH
a9:
	m.StepsLeft = b - 1
	a8 = Fn8756(m, V+8, i, -1)
	a = m.M
	b = m.StepsLeft
	gu = 0
	m.StepsLeft = b - 1
	pg = Fn8750(m, a7, a8, gu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(a8))) = 25837860
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(a8)+4)))
	if ph&4 == gu {
		goto x
	}
	pi = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	gv = pi - 4
	pj = *(*int32)(unsafe.Add(a, uint32(gv)))
	gw = pj - 1
	*(*int32)(unsafe.Add(a, uint32(gv))) = gw
	if gw != 0 {
		goto x
	}
	pk = *(*int32)(unsafe.Add(a, uint32(a8)+16))
	gx = pk - 4
	if gx == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, gx)
	a = m.M
	b = m.StepsLeft
	goto x
eC:
	pd = 2
	*(*uint16)(unsafe.Add(a, uint32(a7)+4)) = uint16(pd)
	gt = 0
	goto eF
eD:
	gs = pe
	goto eE
O:
	m.StepsLeft = b - 1
	py = Fn8533(m, pv, c5, 8446592, c4, i, an+8, an+12)
	a = m.M
	b = m.StepsLeft
	pz = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if pz <= 0 {
		goto eI
	}
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	if pE&4 == 0 {
		goto Y
	}
	pF = *(*int32)(unsafe.Add(a, uint32(W)+16))
	gK = pF - 4
	pG = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = pG - 1
	*(*int32)(unsafe.Add(a, uint32(gK))) = gL
	if gL != 0 {
		goto Y
	}
	pH = *(*int32)(unsafe.Add(a, uint32(W)+16))
	gM = pH - 4
	if gM == 25542640 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, gM)
	a = m.M
	b = m.StepsLeft
Y:
	pI = 1
	*(*uint16)(unsafe.Add(a, uint32(W)+4)) = uint16(pI)
	*(*int64)(unsafe.Add(a, uint32(W)+12)) = 0
eJ:
	m.G0 = an + 16
	goto N
dK:
	c5 = l0 + 107
	goto O
dL:
	px = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	gE = *(*int32)(unsafe.Add(a, uint32(px)+4))
	if gE != 0 {
		goto eK
	}
	gF = 8637602
eL:
	c5 = gF
	goto O
eK:
	gF = gE
	goto eL
eI:
	pA = *(*int32)(unsafe.Add(a, uint32(an)+8))
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(W)+4)))
	if gG&1 != 0 {
		goto eM
	}
	pC = *(*int32)(unsafe.Add(a, uint32(W)+8))
	gH = base.I32_extend16_s(gG)
	if gH < 0 {
		goto eN
	}
	gI = gH >> 5
eO:
	gJ = gI
eP:
	m.StepsLeft = b - 1
	pD = Fn8759(m, W, 0, gJ, py, 0, pA)
	a = m.M
	b = m.StepsLeft
	goto eJ
eM:
	pB = 2
	*(*uint16)(unsafe.Add(a, uint32(W)+4)) = uint16(pB)
	gJ = 0
	goto eP
eN:
	gI = pC
	goto eO
dH:
	m.StepsLeft = b - 1
	pM = Fn8750(m, c+260, ao, 0)
	a = m.M
	b = m.StepsLeft
	goto dI
ba:
	qu = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(qu)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25837860
	hh = 0
	m.StepsLeft = b - 1
	aq = Fn8750(m, c+128, c+196, hh)
	a = m.M
	b = m.StepsLeft
	qv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if qv&1 == hh {
		goto eQ
	}
	qC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if qC&4 == 0 {
		goto Z
	}
	qD = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	hm = qD - 4
	qE = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = qE - 1
	*(*int32)(unsafe.Add(a, uint32(hm))) = hn
	if hn != 0 {
		goto Z
	}
	qF = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ho = qF - 4
	if ho == 25542640 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1062(m, ho)
	a = m.M
	b = m.StepsLeft
Z:
	qG = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(qG)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = 25837860
	qH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if qH&4 == 0 {
		goto a
	}
	qI = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	hp = qI - 4
	qJ = *(*int32)(unsafe.Add(a, uint32(hp)))
	hq = qJ - 1
	*(*int32)(unsafe.Add(a, uint32(hp))) = hq
	if hq != 0 {
		goto a
	}
	qK = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	hr = qK - 4
	if hr == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, hr)
	a = m.M
	b = m.StepsLeft
	goto a
dD:
	c6 = 0
	a9 = c + 196
	p1 = m.G0
	X = p1 - 80
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+76)) = c6
	*(*int32)(unsafe.Add(a, uint32(X)+72)) = c6
	p2 = *(*int32)(unsafe.Add(a, uint32(aN)))
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+8)))
	switch p3 {
	case 0:
		c7 = 8637602
		goto aa
	case 1:
		goto eR
	case 2:
		goto eS
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eT:
	goto ba
aa:
	m.StepsLeft = b - 1
	p5 = Fn8533(m, p2, c7, 8433648, c6, ax, X+72, X+76)
	a = m.M
	b = m.StepsLeft
	p6 = *(*int32)(unsafe.Add(a, uint32(X)+76))
	if 0 < p6 {
		goto bb
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(X)+72))
	if gZ <= 0 {
		goto bb
	}
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(a9)+4)))
	if g0&1 != 0 {
		goto eU
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	g1 = base.I32_extend16_s(g0)
	if g1 < 0 {
		goto eV
	}
	g2 = g1 >> 5
eW:
	g3 = g2
eX:
	m.StepsLeft = b - 1
	p9 = Fn8759(m, a9, 0, g3, p5, 0, gZ)
	a = m.M
	b = m.StepsLeft
y:
	m.G0 = X + 80
	goto eT
eR:
	c7 = l0 + 67
	goto aa
eS:
	p4 = *(*int32)(unsafe.Add(a, uint32(aN)+32))
	gX = *(*int32)(unsafe.Add(a, uint32(p4)+4))
	if gX != 0 {
		goto eY
	}
	gY = 8637602
eZ:
	c7 = gY
	goto aa
eY:
	gY = gX
	goto eZ
bb:
	m.StepsLeft = b - 1
	ba = Fn8756(m, X+8, ax, -1)
	a = m.M
	b = m.StepsLeft
	g4 = 0
	m.StepsLeft = b - 1
	qa = Fn8750(m, a9, ba, g4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ba))) = 25837860
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+4)))
	if qb&4 == g4 {
		goto y
	}
	qc = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	g5 = qc - 4
	qd = *(*int32)(unsafe.Add(a, uint32(g5)))
	g6 = qd - 1
	*(*int32)(unsafe.Add(a, uint32(g5))) = g6
	if g6 != 0 {
		goto y
	}
	qe = *(*int32)(unsafe.Add(a, uint32(ba)+16))
	g7 = qe - 4
	if g7 == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, g7)
	a = m.M
	b = m.StepsLeft
	goto y
eU:
	p7 = 2
	*(*uint16)(unsafe.Add(a, uint32(a9)+4)) = uint16(p7)
	g3 = 0
	goto eX
eV:
	g2 = p8
	goto eW
L:
	m.StepsLeft = b - 1
	qj = Fn8533(m, qg, c9, 8433648, c8, ax, ap+8, ap+12)
	a = m.M
	b = m.StepsLeft
	qk = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	if qk <= 0 {
		goto e0
	}
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+4)))
	if qp&4 == 0 {
		goto ab
	}
	qq = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	he = qq - 4
	qr = *(*int32)(unsafe.Add(a, uint32(he)))
	hf = qr - 1
	*(*int32)(unsafe.Add(a, uint32(he))) = hf
	if hf != 0 {
		goto ab
	}
	qs = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	hg = qs - 4
	if hg == 25542640 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, hg)
	a = m.M
	b = m.StepsLeft
ab:
	qt = 1
	*(*uint16)(unsafe.Add(a, uint32(Y)+4)) = uint16(qt)
	*(*int64)(unsafe.Add(a, uint32(Y)+12)) = 0
e1:
	m.G0 = ap + 16
	goto ba
dE:
	c9 = l0 + 67
	goto L
dF:
	qi = *(*int32)(unsafe.Add(a, uint32(aN)+32))
	g8 = *(*int32)(unsafe.Add(a, uint32(qi)+4))
	if g8 != 0 {
		goto e2
	}
	g9 = 8637602
e3:
	c9 = g9
	goto L
e2:
	g9 = g8
	goto e3
e0:
	ql = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	if ha&1 != 0 {
		goto e4
	}
	qn = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	hb = base.I32_extend16_s(ha)
	if hb < 0 {
		goto e5
	}
	hc = hb >> 5
e6:
	hd = hc
e7:
	m.StepsLeft = b - 1
	qo = Fn8759(m, Y, 0, hd, qj, 0, ql)
	a = m.M
	b = m.StepsLeft
	goto e1
e4:
	qm = 2
	*(*uint16)(unsafe.Add(a, uint32(Y)+4)) = uint16(qm)
	hd = 0
	goto e7
e5:
	hc = qn
	goto e6
eQ:
	qw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+264)))
	if uint32(qw) <= 31 {
		goto e8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aq
	hi = c + 260
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hi
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 0
	m.StepsLeft = b - 1
	Fn8547(m, l0+124, c+8, 2, hi, c+72)
	a = m.M
	b = m.StepsLeft
e9:
	*(*int32)(unsafe.Add(a, uint32(aq))) = 25837860
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if qy&4 == 0 {
		goto o
	}
	qz = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	hj = qz - 4
	qA = *(*int32)(unsafe.Add(a, uint32(hj)))
	hk = qA - 1
	*(*int32)(unsafe.Add(a, uint32(hj))) = hk
	if hk != 0 {
		goto o
	}
	qB = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	hl = qB - 4
	if hl == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, hl)
	a = m.M
	b = m.StepsLeft
	goto o
e8:
	m.StepsLeft = b - 1
	qx = Fn8750(m, c+260, aq, 0)
	a = m.M
	b = m.StepsLeft
	goto e9
do:
	hu = qL
	goto dp
dq:
	hw = qM
	goto dr
ds:
	hy = qN
	goto dt
du:
	hA = qO
	goto dv
dw:
	hC = qP
	goto dx
dy:
	hE = qQ
	goto dz
q:
	tT = *(*int32)(unsafe.Add(a, uint32(r)))
	tU = *(*int32)(unsafe.Add(a, uint32(tT)+4))
	m.StepsLeft = b - 1
	m.T0[tU].(func(*base.Module, int32))(m, r)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	tH = int32(*(*uint16)(unsafe.Add(a, uint32(c)+264)))
	if 32 <= uint32(tH) {
		goto fa
	}
	m.StepsLeft = b - 1
	tS = Fn8750(m, l2, c+324, 0)
	a = m.M
	b = m.StepsLeft
fb:
	if r == 0 {
		goto a
	}
	goto q
fc:
	if r == 0 {
		goto k
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if 0 < q2 {
		goto k
	}
	q3 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(q3)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25837860
	q4 = *(*int32)(unsafe.Add(a, uint32(r)))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+20))
	m.StepsLeft = b - 1
	hN = m.T0[q5].(func(*base.Module, int32, int32, int32) int32)(m, r, 0, Z)
	a = m.M
	b = m.StepsLeft
	if hN != 0 {
		goto fd
	}
fe:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25837860
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if tD&4 == 0 {
		goto k
	}
	tE = *(*int32)(unsafe.Add(a, uint32(c)+144))
	kz = tE - 4
	tF = *(*int32)(unsafe.Add(a, uint32(kz)))
	kA = tF - 1
	*(*int32)(unsafe.Add(a, uint32(kz))) = kA
	if kA != 0 {
		goto k
	}
	tG = *(*int32)(unsafe.Add(a, uint32(c)+144))
	kB = tG - 4
	if kB == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, kB)
	a = m.M
	b = m.StepsLeft
	goto k
j:
	m.G0 = k + 80
	goto fc
bc:
	m.StepsLeft = b - 1
	df = Fn1013(m, de, 64)
	a = m.M
	b = m.StepsLeft
	if df == 0 {
		r = ar
		goto j
	}
	m.StepsLeft = b - 1
	qV = Fn1013(m, de, 61)
	a = m.M
	b = m.StepsLeft
	if uint32(df) < uint32(qV) {
		goto ff
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 3
	r = ar
	goto j
dB:
	qU = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	hF = *(*int32)(unsafe.Add(a, uint32(qU)+4))
	if hF != 0 {
		goto fg
	}
	hG = 8637602
fh:
	de = hG
	goto bc
dA:
	de = l1 + 19
	goto bc
fg:
	hG = hF
	goto fh
ff:
	hH = df + 1
	m.StepsLeft = b - 1
	qW = Fn1018(m, hH)
	a = m.M
	b = m.StepsLeft
	bt = 0
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = bt
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 17
	*(*uint16)(unsafe.Add(a, uint32(k)+16)) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = k + 8
	*(*int32)(unsafe.Add(a, uint32(k)+76)) = qW
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = hH
	t7 = *(*int64)(unsafe.Add(a, uint32(k)+72))
	*(*int64)(unsafe.Add(a, uint32(k))) = t7
	m.StepsLeft = b - 1
	Fn8627(m, k, k - -64, bt, Z)
	a = m.M
	b = m.StepsLeft
	qX = *(*int32)(unsafe.Add(a, uint32(Z)))
	if bt < qX {
		aO = ar
		goto ac
	}
	as = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if as == 0 {
		aO = ar
		goto ac
	}
	m.StepsLeft = b - 1
	u = Fn1061(m, 120)
	a = m.M
	b = m.StepsLeft
	if u != 0 {
		goto fi
	}
	*(*int32)(unsafe.Add(a, uint32(Z))) = 7
	aO = ar
ac:
	q1 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if q1 == 0 {
		r = aO
		goto j
	}
	hM = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if hM == 25542640 {
		r = aO
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, hM)
	a = m.M
	b = m.StepsLeft
	r = aO
	goto j
fi:
	hI = *(*int32)(unsafe.Add(a, uint32(k)+8))
	qY = 2
	*(*uint16)(unsafe.Add(a, uint32(u)+8)) = uint16(qY)
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 25837860
	hJ = 0
	*(*int32)(unsafe.Add(a, uint32(u)+116)) = hJ
	*(*int32)(unsafe.Add(a, uint32(u)+112)) = as
	*(*int64)(unsafe.Add(a, uint32(u)+104)) = 32
	*(*int32)(unsafe.Add(a, uint32(u))) = 25544196
	*(*int32)(unsafe.Add(a, uint32(u)+100)) = u + 68
	if as == hJ {
		goto z
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 0 < qZ {
		goto z
	}
	hK = 0
	if hK <= as {
		goto fj
	}
	hL = hK
fk:
	if hL == 0 {
		goto fl
	}
	m.StepsLeft = b - 1
	bb = Fn1061(m, as+1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+108)) = bb
	if bb == 0 {
		goto fm
	}
	if as != 0 {
		goto fn
	}
fo:
	*(*int32)(unsafe.Add(a, uint32(u)+116)) = bb
	q0 = 0
	*(*uint8)(unsafe.Add(a, uint32(as+bb))) = uint8(q0)
z:
	aO = u
	goto ac
fj:
	hL = hI
	goto fk
fl:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 1
	goto z
fm:
	*(*int32)(unsafe.Add(a, uint32(Z))) = 7
	goto z
fn:
	base.MemoryCopy(m, bb, hI, as)
	goto fo
fd:
	bu = l0 + 260
	dg = l0 + 124
	aP = l0 + 44
	hO = c + 134
	hP = c + 14
	s = hN
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	q6 = Fn1018(m, s)
	a = m.M
	b = m.StepsLeft
	dh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = dh
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c + 81
	*(*uint16)(unsafe.Add(a, uint32(c)+80)) = uint16(dh)
	q7 = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if dh < q7 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 25543192
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = c + 72
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch q8 {
	case 0:
		goto fq
	case 1:
		hS = l1 + 19
		goto bd
	case 2:
		goto fr
	default:
		goto bu
	}
fs:
	goto fe
i:
	tA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if tA == 0 {
		goto be
	}
	kx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if kx == 25542640 {
		goto be
	}
	m.StepsLeft = b - 1
	Fn1062(m, kx)
	a = m.M
	b = m.StepsLeft
be:
	tB = *(*int32)(unsafe.Add(a, uint32(r)))
	tC = *(*int32)(unsafe.Add(a, uint32(tB)+20))
	m.StepsLeft = b - 1
	ky = m.T0[tC].(func(*base.Module, int32, int32, int32) int32)(m, r, 0, c+192)
	a = m.M
	b = m.StepsLeft
	if ky != 0 {
		s = ky
		goto fp
	}
	goto fs
bf:
	q = c + 8
	sK = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(sK)
	*(*int32)(unsafe.Add(a, uint32(q))) = 25837860
	if s != 0 {
		goto ft
	}
ad:
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(c)+200)))
	if jS&1 != 0 {
		goto fu
	}
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	bf = base.I32_extend16_s(jX)
	if jX&1 == 0 {
		goto fv
	}
fw:
	*(*int32)(unsafe.Add(a, uint32(q))) = 25837860
	if bf&4 == 0 {
		goto s
	}
	s7 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jZ = s7 - 4
	s8 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	j0 = s8 - 1
	*(*int32)(unsafe.Add(a, uint32(jZ))) = j0
	if j0 != 0 {
		goto s
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j1 = s9 - 4
	if j1 == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, j1)
	a = m.M
	b = m.StepsLeft
s:
	kd = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(kd)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = c + 196
	ke = c + 392
	aR = c + 8
	kf = c + 192
	td = m.G0
	dL = td - 16
	m.G0 = dL
	te = *(*int32)(unsafe.Add(a, uint32(kf)))
	if 0 < te {
		goto ae
	}
	if base.B2i32(ke == 0)&1|0 != 0 {
		goto af
	}
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(bu)+8)))
	bA = base.I32_extend16_s(kg)
	kh = kg & 17
	if kh != 0 {
		dM = 0
		goto bg
	}
	if bA&2 != 0 {
		dM = l0 + 270
		goto bg
	}
	tf = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	dM = tf
bg:
	tg = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if bA < 0 {
		goto fx
	}
	bB = bA >> 5
fy:
	if bB != 0 {
		goto fz
	}
fA:
	if kh != 0 {
		bC = 0
		goto bh
	}
	if bA&2 != 0 {
		bC = l0 + 270
		goto bh
	}
	ti = *(*int32)(unsafe.Add(a, uint32(bu)+20))
	bC = ti
bh:
	if bB < 2 {
		goto ae
	}
	dN = 1
fB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = 1
	bD = dN + ki
	dO = int32(*(*uint16)(unsafe.Add(a, uint32(bC+dN<<(uint(ki)%32)))))
	if uint32(dO) <= 255 {
		goto fC
	}
	km = bC + bD<<1
	kn = dO - 256
	m.StepsLeft = b - 1
	tm = Fn8749(m, aR, km, 0, kn)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dL)+12)) = km
	bE = kn + bD
bi:
	if bE < bB {
		dN = bE
		goto fB
	}
ae:
	m.G0 = dL + 16
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(c)+264)))
	if uint32(tn) <= 31 {
		goto fD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = aR
	ko = c + 260
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = ko
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = 0
	m.StepsLeft = b - 1
	Fn8547(m, dg, c+392, 2, ko, c+388)
	a = m.M
	b = m.StepsLeft
fE:
	*(*int32)(unsafe.Add(a, uint32(aR))) = 25837860
	tp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if tp&4 == 0 {
		goto i
	}
	tq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kp = tq - 4
	tr = *(*int32)(unsafe.Add(a, uint32(kp)))
	kq = tr - 1
	*(*int32)(unsafe.Add(a, uint32(kp))) = kq
	if kq != 0 {
		goto i
	}
	ts = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kr = ts - 4
	if kr == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, kr)
	a = m.M
	b = m.StepsLeft
	goto i
r:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25837860
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+132)))
	if sG&4 == 0 {
		goto q
	}
	sH = *(*int32)(unsafe.Add(a, uint32(c)+144))
	jw = sH - 4
	sI = *(*int32)(unsafe.Add(a, uint32(jw)))
	jx = sI - 1
	*(*int32)(unsafe.Add(a, uint32(jw))) = jx
	if jx != 0 {
		goto q
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	jy = sJ - 4
	if jy == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, jy)
	a = m.M
	b = m.StepsLeft
	goto q
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q6
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	t8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c))) = t8
	m.StepsLeft = b - 1
	Fn8629(m, hS, c, c+392, c+192)
	a = m.M
	b = m.StepsLeft
	ra = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if ra <= 0 {
		goto fF
	}
	sF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if sF == 0 {
		goto r
	}
	jv = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if jv == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, jv)
	a = m.M
	b = m.StepsLeft
	goto r
fr:
	q9 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	hQ = *(*int32)(unsafe.Add(a, uint32(q9)+4))
	if hQ != 0 {
		goto fG
	}
	hR = 8637602
fH:
	hS = hR
	goto bd
fq:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 1
	goto r
fG:
	hR = hQ
	goto fH
fF:
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if rb == 768 {
		goto fI
	}
	dk = 0
	ab = c + 196
	rq = m.G0
	at = rq - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = dk
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = dk
	rr = *(*int32)(unsafe.Add(a, uint32(aP)))
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	switch rs {
	case 0:
		dl = 8637602
		goto ag
	case 1:
		goto fJ
	case 2:
		goto fK
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	id = c + 196
	rF = *(*int32)(unsafe.Add(a, uint32(c)+204))
	ie = int32(*(*int16)(unsafe.Add(a, uint32(c)+200)))
	if ie < 0 {
		goto fL
	}
	ig = ie >> 5
fM:
	rG = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	ih = int32(*(*int16)(unsafe.Add(a, uint32(l0)+340)))
	if ih < 0 {
		goto fN
	}
	ii = ih >> 5
fO:
	rH = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	ij = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if ij < 0 {
		goto fP
	}
	ik = ij >> 5
fQ:
	m.StepsLeft = b - 1
	Fn8777(m, id, ig, da, ii, db, ik)
	a = m.M
	b = m.StepsLeft
	rI = *(*int32)(unsafe.Add(a, uint32(c)+204))
	il = int32(*(*int16)(unsafe.Add(a, uint32(c)+200)))
	if il < 0 {
		goto fR
	}
	im = il >> 5
fS:
	rJ = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	in = int32(*(*int16)(unsafe.Add(a, uint32(l0)+468)))
	if in < 0 {
		goto fT
	}
	io = in >> 5
fU:
	rK = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	ip = int32(*(*int16)(unsafe.Add(a, uint32(l0)+532)))
	if ip < 0 {
		goto fV
	}
	iq = ip >> 5
fW:
	m.StepsLeft = b - 1
	Fn8777(m, id, im, dc, io, dd, iq)
	a = m.M
	b = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(c)+72))
	t = c + 128
	rL = m.G0
	au = rL - 80
	m.G0 = au
	m.StepsLeft = b - 1
	rM = Fn1015(m, s, 8397678)
	a = m.M
	b = m.StepsLeft
	if rM == 0 {
		goto fX
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if r1 == 513 {
		goto fY
	}
fZ:
	iD = l0 + 44
	r3 = *(*int32)(unsafe.Add(a, uint32(l0)+596))
	if r3 == 768 {
		goto f0
	}
	m.StepsLeft = b - 1
	Fn8446(m, iD, 8445645, s, bv, t)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = au + 80
	r4 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	iE = int32(*(*int16)(unsafe.Add(a, uint32(c)+132)))
	if iE < 0 {
		goto f1
	}
	iF = iE >> 5
f2:
	r5 = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	iG = int32(*(*int16)(unsafe.Add(a, uint32(l0)+340)))
	if iG < 0 {
		goto f3
	}
	iH = iG >> 5
f4:
	r6 = *(*int32)(unsafe.Add(a, uint32(l0)+408))
	iI = int32(*(*int16)(unsafe.Add(a, uint32(l0)+404)))
	if iI < 0 {
		goto f5
	}
	iJ = iI >> 5
f6:
	m.StepsLeft = b - 1
	Fn8777(m, t, iF, da, iH, db, iJ)
	a = m.M
	b = m.StepsLeft
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	iK = int32(*(*int16)(unsafe.Add(a, uint32(c)+132)))
	if iK < 0 {
		goto f7
	}
	iL = iK >> 5
f8:
	r8 = *(*int32)(unsafe.Add(a, uint32(l0)+472))
	iM = int32(*(*int16)(unsafe.Add(a, uint32(l0)+468)))
	if iM < 0 {
		goto f9
	}
	iN = iM >> 5
ga:
	r9 = *(*int32)(unsafe.Add(a, uint32(l0)+536))
	iO = int32(*(*int16)(unsafe.Add(a, uint32(l0)+532)))
	if iO < 0 {
		goto gb
	}
	iP = iO >> 5
gc:
	m.StepsLeft = b - 1
	Fn8777(m, t, iL, dc, iN, dd, iP)
	a = m.M
	b = m.StepsLeft
	p = c + 8
	bx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	sa = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(sa)
	*(*int32)(unsafe.Add(a, uint32(p))) = 25837860
	if bx != 0 {
		goto gd
	}
ah:
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+132)))
	if i9&1 != 0 {
		goto ge
	}
	je = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	be = base.I32_extend16_s(je)
	if je&1 == 0 {
		goto gf
	}
gg:
	*(*int32)(unsafe.Add(a, uint32(p))) = 25837860
	if be&4 == 0 {
		goto t
	}
	sx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jg = sx - 4
	sy = *(*int32)(unsafe.Add(a, uint32(jg)))
	jh = sy - 1
	*(*int32)(unsafe.Add(a, uint32(jg))) = jh
	if jh != 0 {
		goto t
	}
	sz = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ji = sz - 4
	if ji == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, ji)
	a = m.M
	b = m.StepsLeft
t:
	sD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+264)))
	if uint32(sD) <= 31 {
		goto gh
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = t
	ju = c + 260
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ju
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 0
	m.StepsLeft = b - 1
	Fn8547(m, dg, c+8, 2, ju, c+392)
	a = m.M
	b = m.StepsLeft
	goto i
fI:
	di = 0
	bc = c + 196
	rc = m.G0
	aa = rc - 80
	m.G0 = aa
	*(*int32)(unsafe.Add(a, uint32(aa)+76)) = di
	*(*int32)(unsafe.Add(a, uint32(aa)+72)) = di
	rd = *(*int32)(unsafe.Add(a, uint32(aP)))
	re = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	switch re {
	case 0:
		dj = 8637602
		goto ai
	case 1:
		goto gi
	case 2:
		goto gj
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gk:
	goto bj
ai:
	m.StepsLeft = b - 1
	rg = Fn8533(m, rd, dj, 8431051, di, s, aa+72, aa+76)
	a = m.M
	b = m.StepsLeft
	rh = *(*int32)(unsafe.Add(a, uint32(aa)+76))
	if 0 < rh {
		goto bk
	}
	hV = *(*int32)(unsafe.Add(a, uint32(aa)+72))
	if hV <= 0 {
		goto bk
	}
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(bc)+4)))
	if hW&1 != 0 {
		goto gl
	}
	rj = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	hX = base.I32_extend16_s(hW)
	if hX < 0 {
		goto gm
	}
	hY = hX >> 5
gn:
	hZ = hY
gp:
	m.StepsLeft = b - 1
	rk = Fn8759(m, bc, 0, hZ, rg, 0, hV)
	a = m.M
	b = m.StepsLeft
A:
	m.G0 = aa + 80
	goto gk
gi:
	dj = l0 + 67
	goto ai
gj:
	rf = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	hT = *(*int32)(unsafe.Add(a, uint32(rf)+4))
	if hT != 0 {
		goto gq
	}
	hU = 8637602
gr:
	dj = hU
	goto ai
gq:
	hU = hT
	goto gr
bk:
	m.StepsLeft = b - 1
	bd = Fn8756(m, aa+8, s, -1)
	a = m.M
	b = m.StepsLeft
	h0 = 0
	m.StepsLeft = b - 1
	rl = Fn8750(m, bc, bd, h0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(bd))) = 25837860
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(bd)+4)))
	if rm&4 == h0 {
		goto A
	}
	rn = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	h1 = rn - 4
	ro = *(*int32)(unsafe.Add(a, uint32(h1)))
	h2 = ro - 1
	*(*int32)(unsafe.Add(a, uint32(h1))) = h2
	if h2 != 0 {
		goto A
	}
	rp = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	h3 = rp - 4
	if h3 == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, h3)
	a = m.M
	b = m.StepsLeft
	goto A
gl:
	ri = 2
	*(*uint16)(unsafe.Add(a, uint32(bc)+4)) = uint16(ri)
	hZ = 0
	goto gp
gm:
	hY = rj
	goto gn
ag:
	m.StepsLeft = b - 1
	ru = Fn8533(m, rr, dl, 8431051, dk, s, at+8, at+12)
	a = m.M
	b = m.StepsLeft
	rv = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if rv <= 0 {
		goto gs
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if rA&4 == 0 {
		goto aj
	}
	rB = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ia = rB - 4
	rC = *(*int32)(unsafe.Add(a, uint32(ia)))
	ib = rC - 1
	*(*int32)(unsafe.Add(a, uint32(ia))) = ib
	if ib != 0 {
		goto aj
	}
	rD = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	ic = rD - 4
	if ic == 25542640 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn1062(m, ic)
	a = m.M
	b = m.StepsLeft
aj:
	rE = 1
	*(*uint16)(unsafe.Add(a, uint32(ab)+4)) = uint16(rE)
	*(*int64)(unsafe.Add(a, uint32(ab)+12)) = 0
gt:
	m.G0 = at + 16
	goto bj
fJ:
	dl = l0 + 67
	goto ag
fK:
	rt = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	h4 = *(*int32)(unsafe.Add(a, uint32(rt)+4))
	if h4 != 0 {
		goto gu
	}
	h5 = 8637602
gv:
	dl = h5
	goto ag
gu:
	h5 = h4
	goto gv
gs:
	rw = *(*int32)(unsafe.Add(a, uint32(at)+8))
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(ab)+4)))
	if h6&1 != 0 {
		goto gw
	}
	ry = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	h7 = base.I32_extend16_s(h6)
	if h7 < 0 {
		goto gx
	}
	h8 = h7 >> 5
gy:
	h9 = h8
gz:
	m.StepsLeft = b - 1
	rz = Fn8759(m, ab, 0, h9, ru, 0, rw)
	a = m.M
	b = m.StepsLeft
	goto gt
gw:
	rx = 2
	*(*uint16)(unsafe.Add(a, uint32(ab)+4)) = uint16(rx)
	h9 = 0
	goto gz
gx:
	h8 = ry
	goto gy
fL:
	ig = rF
	goto fM
fN:
	ii = rG
	goto fO
fP:
	ik = rH
	goto fQ
fR:
	im = rI
	goto fS
fT:
	io = rJ
	goto fU
fV:
	iq = rK
	goto fW
fX:
	*(*int32)(unsafe.Add(a, uint32(au)+76)) = 0
	m.StepsLeft = b - 1
	aQ = Fn8756(m, au+12, bv, -1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	rN = Fn8778(m, aQ)
	a = m.M
	b = m.StepsLeft
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	switch rO {
	case 0:
		bw = 8637602
		goto B
	case 1:
		goto gA
	case 2:
		goto gB
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	rQ = Fn8566(m, rN, bw, 1, au+8, au+76)
	a = m.M
	b = m.StepsLeft
	rR = *(*int32)(unsafe.Add(a, uint32(au)+76))
	if 0 < rR {
		goto gC
	}
	rT = *(*int32)(unsafe.Add(a, uint32(au)+8))
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(t)+4)))
	if iw&1 != 0 {
		goto gD
	}
	rV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	ix = base.I32_extend16_s(iw)
	if ix < 0 {
		goto gE
	}
	iy = ix >> 5
gF:
	iz = iy
gG:
	m.StepsLeft = b - 1
	rW = Fn8759(m, t, 0, iz, rQ, 0, rT)
	a = m.M
	b = m.StepsLeft
gH:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 25837860
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(aQ)+4)))
	if rX&4 == 0 {
		goto l
	}
	rY = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	iA = rY - 4
	rZ = *(*int32)(unsafe.Add(a, uint32(iA)))
	iB = rZ - 1
	*(*int32)(unsafe.Add(a, uint32(iA))) = iB
	if iB != 0 {
		goto l
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	iC = r0 - 4
	if iC == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, iC)
	a = m.M
	b = m.StepsLeft
	goto l
gA:
	bw = l0 + 23
	goto B
gB:
	ir = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+8))
	if is != 0 {
		bw = is
		goto B
	}
	it = 8637602
	iu = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	if iu != 0 {
		goto gI
	}
	dm = it
gJ:
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if rP == 64 {
		goto gK
	}
	iv = dm
gL:
	bw = iv
	goto B
gI:
	dm = iu
	goto gJ
gK:
	iv = it
	goto gL
gC:
	m.StepsLeft = b - 1
	rS = Fn8750(m, t, aQ, 0)
	a = m.M
	b = m.StepsLeft
	goto gH
gD:
	rU = 2
	*(*uint16)(unsafe.Add(a, uint32(t)+4)) = uint16(rU)
	iz = 0
	goto gG
gE:
	iy = rV
	goto gF
fY:
	m.StepsLeft = b - 1
	Fn8446(m, l0+44, 8408931, s, bv, t)
	a = m.M
	b = m.StepsLeft
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if r2&1 == 0 {
		goto l
	}
	goto fZ
f0:
	m.StepsLeft = b - 1
	Fn8445(m, iD, 8445645, s, bv, t)
	a = m.M
	b = m.StepsLeft
	goto l
f1:
	iF = r4
	goto f2
f3:
	iH = r5
	goto f4
f5:
	iJ = r6
	goto f6
f7:
	iL = r7
	goto f8
f9:
	iN = r8
	goto ga
gb:
	iP = r9
	goto gc
gd:
	m.StepsLeft = b - 1
	J = Fn1018(m, bx)
	a = m.M
	b = m.StepsLeft
	dn = 0
	m.StepsLeft = b - 1
	sb = Fn8754(m, p, J, J, dn, dn, dn)
	a = m.M
	b = m.StepsLeft
	do = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if sb != 0 {
		goto gM
	}
	if do&4 == 0 {
		goto ak
	}
	so = *(*int32)(unsafe.Add(a, uint32(p)+16))
	i6 = so - 4
	sp = *(*int32)(unsafe.Add(a, uint32(i6)))
	i7 = sp - 1
	*(*int32)(unsafe.Add(a, uint32(i6))) = i7
	if i7 != 0 {
		goto ak
	}
	sq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	i8 = sq - 4
	if i8 == 25542640 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1062(m, i8)
	a = m.M
	b = m.StepsLeft
ak:
	sr = 1
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(sr)
	*(*int64)(unsafe.Add(a, uint32(p)+12)) = 0
	goto ah
gM:
	if 0 < J {
		goto gN
	}
	i5 = do
gO:
	sm = i5&31 | J<<5
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(sm)
	goto ah
gP:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = J
	sn = i4 | 65504
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(sn)
	goto ah
gN:
	sc = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if do&2 != 0 {
		goto gQ
	}
	dp = sc
gR:
	iQ = J & 7
	if iQ == 0 {
		goto gS
	}
	dq = bx
	dr = dp
	iR = iQ
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	*(*uint16)(unsafe.Add(a, uint32(dr))) = uint16(sd)
	iS = dr + 2
	iT = 1
	iU = dq + iT
	iV = iR - iT
	if iV != 0 {
		dq = iU
		dr = iS
		iR = iV
		goto gT
	}
	iW = iU
	iX = iS
	iY = J & -8
gU:
	if 8 <= uint32(J) {
		goto gV
	}
gW:
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if 1023 < uint32(J) {
		goto gP
	}
	i5 = i4
	goto gO
gQ:
	dp = c + 14
	goto gR
gS:
	iW = bx
	iX = dp
	iY = J
	goto gU
gV:
	K = iW
	L = iX
	iZ = iY + 8
gX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	se = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(se)
	i0 = 2
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(K+1))))
	*(*uint16)(unsafe.Add(a, uint32(L+i0))) = uint16(sf)
	i1 = 4
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(K+i0))))
	*(*uint16)(unsafe.Add(a, uint32(L+i1))) = uint16(sg)
	i2 = 6
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(K+3))))
	*(*uint16)(unsafe.Add(a, uint32(L+i2))) = uint16(sh)
	by = 8
	si = int32(*(*uint8)(unsafe.Add(a, uint32(K+i1))))
	*(*uint16)(unsafe.Add(a, uint32(L+by))) = uint16(si)
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(K+5))))
	*(*uint16)(unsafe.Add(a, uint32(L+10))) = uint16(sj)
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(K+i2))))
	*(*uint16)(unsafe.Add(a, uint32(L+12))) = uint16(sk)
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(K+7))))
	*(*uint16)(unsafe.Add(a, uint32(L+14))) = uint16(sl)
	i3 = iZ - by
	if by < i3 {
		K = K + by
		L = L + 16
		iZ = i3
		goto gX
	}
	goto gW
ge:
	*(*int32)(unsafe.Add(a, uint32(p))) = 25837860
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if ja&4 == 0 {
		goto al
	}
	ss = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jb = ss - 4
	st = *(*int32)(unsafe.Add(a, uint32(jb)))
	jc = st - 1
	*(*int32)(unsafe.Add(a, uint32(jb))) = jc
	if jc != 0 {
		goto al
	}
	su = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jd = su - 4
	if jd == 25542640 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1062(m, jd)
	a = m.M
	b = m.StepsLeft
al:
	if ja&1 == 0 {
		goto t
	}
	goto bf
gY:
	sA = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if ds&2 != 0 {
		goto gZ
	}
	jj = sA
g0:
	jk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if be&2 != 0 {
		goto g1
	}
	jl = jk
g2:
	jm = dt << 1
	du = 0
	if jm == du {
		dy = du
		goto bl
	}
	dv = jj
	dw = jl
	jn = jm
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if jo == jp {
		goto g4
	}
	dy = jo - jp
bl:
	*(*int32)(unsafe.Add(a, uint32(p))) = 25837860
	if be&4 == 0 {
		goto am
	}
	jr = jk - 4
	sB = *(*int32)(unsafe.Add(a, uint32(jr)))
	js = sB - 1
	*(*int32)(unsafe.Add(a, uint32(jr))) = js
	if js != 0 {
		goto am
	}
	sC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jt = sC - 4
	if jt == 25542640 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1062(m, jt)
	a = m.M
	b = m.StepsLeft
am:
	if dy == 0 {
		goto bf
	}
	goto t
gf:
	sv = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ds = base.I32_extend16_s(i9)
	if ds < 0 {
		goto g5
	}
	dt = ds >> 5
g6:
	sw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if be < 0 {
		goto g7
	}
	jf = be >> 5
g8:
	if dt == jf {
		goto gY
	}
	goto gg
g5:
	dt = sv
	goto g6
g7:
	jf = sw
	goto g8
gZ:
	jj = hO
	goto g0
g1:
	jl = hP
	goto g2
g4:
	dx = 1
	jq = jn - dx
	if jq != 0 {
		dv = dv + dx
		dw = dw + dx
		jn = jq
		goto g3
	}
	dy = du
	goto bl
gh:
	m.StepsLeft = b - 1
	sE = Fn8750(m, c+260, t, 0)
	a = m.M
	b = m.StepsLeft
	goto i
ft:
	m.StepsLeft = b - 1
	N = Fn1018(m, s)
	a = m.M
	b = m.StepsLeft
	dz = 0
	m.StepsLeft = b - 1
	sL = Fn8754(m, q, N, N, dz, dz, dz)
	a = m.M
	b = m.StepsLeft
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if sL != 0 {
		goto g9
	}
	if dA&4 == 0 {
		goto an
	}
	sY = *(*int32)(unsafe.Add(a, uint32(q)+16))
	jP = sY - 4
	sZ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jQ = sZ - 1
	*(*int32)(unsafe.Add(a, uint32(jP))) = jQ
	if jQ != 0 {
		goto an
	}
	s0 = *(*int32)(unsafe.Add(a, uint32(q)+16))
	jR = s0 - 4
	if jR == 25542640 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, jR)
	a = m.M
	b = m.StepsLeft
an:
	s1 = 1
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(s1)
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = 0
	goto ad
g9:
	if 0 < N {
		goto ha
	}
	jO = dA
hb:
	sW = jO&31 | N<<5
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(sW)
	goto ad
hc:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = N
	sX = jN | 65504
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(sX)
	goto ad
ha:
	sM = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if dA&2 != 0 {
		goto hd
	}
	dB = sM
he:
	jz = N & 7
	if jz == 0 {
		goto hf
	}
	dC = s
	dD = dB
	jA = jz
hg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	*(*uint16)(unsafe.Add(a, uint32(dD))) = uint16(sN)
	jB = dD + 2
	jC = 1
	jD = dC + jC
	jE = jA - jC
	if jE != 0 {
		dC = jD
		dD = jB
		jA = jE
		goto hg
	}
	jF = jD
	jG = jB
	jH = N & -8
hh:
	if 8 <= uint32(N) {
		goto hi
	}
hj:
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if 1023 < uint32(N) {
		goto hc
	}
	jO = jN
	goto hb
hd:
	dB = c + 14
	goto he
hf:
	jF = s
	jG = dB
	jH = N
	goto hh
hi:
	O = jF
	P = jG
	jI = jH + 8
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sO = int32(*(*uint8)(unsafe.Add(a, uint32(O))))
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(sO)
	jJ = 2
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(O+1))))
	*(*uint16)(unsafe.Add(a, uint32(P+jJ))) = uint16(sP)
	jK = 4
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(O+jJ))))
	*(*uint16)(unsafe.Add(a, uint32(P+jK))) = uint16(sQ)
	jL = 6
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(O+3))))
	*(*uint16)(unsafe.Add(a, uint32(P+jL))) = uint16(sR)
	bz = 8
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(O+jK))))
	*(*uint16)(unsafe.Add(a, uint32(P+bz))) = uint16(sS)
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(O+5))))
	*(*uint16)(unsafe.Add(a, uint32(P+10))) = uint16(sT)
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(O+jL))))
	*(*uint16)(unsafe.Add(a, uint32(P+12))) = uint16(sU)
	sV = int32(*(*uint8)(unsafe.Add(a, uint32(O+7))))
	*(*uint16)(unsafe.Add(a, uint32(P+14))) = uint16(sV)
	jM = jI - bz
	if bz < jM {
		O = O + bz
		P = P + 16
		jI = jM
		goto hk
	}
	goto hj
bm:
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+264)))
	if uint32(tt) <= 31 {
		goto hl
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 196
	ks = c + 260
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ks
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = 0
	m.StepsLeft = b - 1
	Fn8547(m, dg, c+8, 2, ks, c+392)
	a = m.M
	b = m.StepsLeft
hm:
	tv = 61
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(tv)
	kt = 0
	m.StepsLeft = b - 1
	tw = Fn8749(m, c+260, c+8, kt, 1)
	a = m.M
	b = m.StepsLeft
	tx = *(*int32)(unsafe.Add(a, uint32(c)+136))
	dQ = int32(*(*int16)(unsafe.Add(a, uint32(c)+132)))
	if dQ < kt {
		goto hn
	}
	aU = dQ >> 5
ho:
	if aU == 0 {
		goto i
	}
	ty = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if dQ&2 != 0 {
		goto hp
	}
	ku = ty
hq:
	kv = 0
	if kv < aU {
		goto hr
	}
	kw = kv
hs:
	m.StepsLeft = b - 1
	tz = Fn8749(m, tw, ku, aU>>31&aU, kw)
	a = m.M
	b = m.StepsLeft
	goto i
fu:
	*(*int32)(unsafe.Add(a, uint32(q))) = 25837860
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if jT&4 == 0 {
		goto ao
	}
	s2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jU = s2 - 4
	s3 = *(*int32)(unsafe.Add(a, uint32(jU)))
	jV = s3 - 1
	*(*int32)(unsafe.Add(a, uint32(jU))) = jV
	if jV != 0 {
		goto ao
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	jW = s4 - 4
	if jW == 25542640 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1062(m, jW)
	a = m.M
	b = m.StepsLeft
ao:
	if jT&1 == 0 {
		goto s
	}
	goto bm
ht:
	ta = *(*int32)(unsafe.Add(a, uint32(c)+212))
	if dE&2 != 0 {
		goto hu
	}
	j2 = ta
hv:
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bf&2 != 0 {
		goto hw
	}
	j4 = j3
hx:
	j5 = dF << 1
	dG = 0
	if j5 == dG {
		dK = dG
		goto bn
	}
	dH = j2
	dI = j4
	j6 = j5
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if j7 == j8 {
		goto hz
	}
	dK = j7 - j8
bn:
	*(*int32)(unsafe.Add(a, uint32(q))) = 25837860
	if bf&4 == 0 {
		goto ap
	}
	ka = j3 - 4
	tb = *(*int32)(unsafe.Add(a, uint32(ka)))
	kb = tb - 1
	*(*int32)(unsafe.Add(a, uint32(ka))) = kb
	if kb != 0 {
		goto ap
	}
	tc = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kc = tc - 4
	if kc == 25542640 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1062(m, kc)
	a = m.M
	b = m.StepsLeft
ap:
	if dK == 0 {
		goto bm
	}
	goto s
fv:
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	dE = base.I32_extend16_s(jS)
	if dE < 0 {
		goto hA
	}
	dF = dE >> 5
hB:
	s6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bf < 0 {
		goto hC
	}
	jY = bf >> 5
hD:
	if dF == jY {
		goto ht
	}
	goto fw
hA:
	dF = s5
	goto hB
hC:
	jY = s6
	goto hD
hu:
	j2 = c + 202
	goto hv
hw:
	j4 = hP
	goto hx
hz:
	dJ = 1
	j9 = j6 - dJ
	if j9 != 0 {
		dH = dH + dJ
		dI = dI + dJ
		j6 = j9
		goto hy
	}
	dK = dG
	goto bn
af:
	*(*int32)(unsafe.Add(a, uint32(kf))) = 1
	goto ae
fx:
	bB = tg
	goto fy
fz:
	th = int32(*(*uint16)(unsafe.Add(a, uint32(dM))))
	if uint32(kd) < uint32(th) {
		goto af
	}
	goto fA
fC:
	aS = *(*int32)(unsafe.Add(a, uint32(ke+dO<<2)))
	if base.B2i32(aS == 0)|base.B2i32(aS == aR) != 0 {
		goto af
	}
	tj = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	dP = int32(*(*int16)(unsafe.Add(a, uint32(aS)+4)))
	if dP < 0 {
		goto hE
	}
	aT = dP >> 5
hF:
	if aT == 0 {
		bE = bD
		goto bi
	}
	tk = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if dP&2 != 0 {
		goto hG
	}
	kj = tk
hH:
	kk = 0
	if kk < aT {
		goto hI
	}
	kl = kk
hJ:
	m.StepsLeft = b - 1
	tl = Fn8749(m, aR, kj, aT>>31&aT, kl)
	a = m.M
	b = m.StepsLeft
	bE = bD
	goto bi
hE:
	aT = tj
	goto hF
hG:
	kj = aS + 6
	goto hH
hI:
	kl = aT
	goto hJ
fD:
	m.StepsLeft = b - 1
	to = Fn8750(m, c+260, aR, 0)
	a = m.M
	b = m.StepsLeft
	goto fE
hl:
	m.StepsLeft = b - 1
	tu = Fn8750(m, c+260, c+196, 0)
	a = m.M
	b = m.StepsLeft
	goto hm
hn:
	aU = tx
	goto ho
hp:
	ku = hO
	goto hq
hr:
	kw = aU
	goto hs
fa:
	kC = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if kC&1 != 0 {
		goto hK
	}
	kD = kC & 30
hL:
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(kD)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = c + 260
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = c + 324
	kE = 192
	bF = l0 + kE
	kF = c + 128
	kG = c + kE
	tI = m.G0
	dR = tI - 16
	m.G0 = dR
	tJ = *(*int32)(unsafe.Add(a, uint32(kG)))
	if 0 < tJ {
		goto aq
	}
	if base.B2i32(kF == 0)&1|0 != 0 {
		goto ar
	}
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(bF)+8)))
	bG = base.I32_extend16_s(kH)
	kI = kH & 17
	if kI != 0 {
		dS = 0
		goto bo
	}
	if bG&2 != 0 {
		dS = l0 + 202
		goto bo
	}
	tK = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	dS = tK
bo:
	tL = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	if bG < 0 {
		goto hM
	}
	bH = bG >> 5
hN:
	if bH != 0 {
		goto hO
	}
hP:
	if kI != 0 {
		bI = 0
		goto bp
	}
	if bG&2 != 0 {
		bI = l0 + 202
		goto bp
	}
	tN = *(*int32)(unsafe.Add(a, uint32(bF)+20))
	bI = tN
bp:
	if bH < 2 {
		goto aq
	}
	dT = 1
hQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kJ = 1
	bJ = dT + kJ
	dU = int32(*(*uint16)(unsafe.Add(a, uint32(bI+dT<<(uint(kJ)%32)))))
	if uint32(dU) <= 255 {
		goto hR
	}
	kN = bI + bJ<<1
	kO = dU - 256
	m.StepsLeft = b - 1
	tR = Fn8749(m, l2, kN, 0, kO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(dR)+12)) = kN
	bK = kO + bJ
bq:
	if bK < bH {
		dT = bK
		goto hQ
	}
aq:
	m.G0 = dR + 16
	goto fb
hK:
	kD = 2
	goto hL
ar:
	*(*int32)(unsafe.Add(a, uint32(kG))) = 1
	goto aq
hM:
	bH = tL
	goto hN
hO:
	tM = int32(*(*uint16)(unsafe.Add(a, uint32(dS))))
	if 2 < uint32(tM) {
		goto ar
	}
	goto hP
hR:
	aV = *(*int32)(unsafe.Add(a, uint32(kF+dU<<2)))
	if base.B2i32(aV == 0)|base.B2i32(aV == l2) != 0 {
		goto ar
	}
	tO = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	dV = int32(*(*int16)(unsafe.Add(a, uint32(aV)+4)))
	if dV < 0 {
		goto hS
	}
	aW = dV >> 5
hT:
	if aW == 0 {
		bK = bJ
		goto bq
	}
	tP = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if dV&2 != 0 {
		goto hU
	}
	kK = tP
hV:
	kL = 0
	if kL < aW {
		goto hW
	}
	kM = kL
hX:
	m.StepsLeft = b - 1
	tQ = Fn8749(m, l2, kK, aW>>31&aW, kM)
	a = m.M
	b = m.StepsLeft
	bK = bJ
	goto bq
hS:
	aW = tO
	goto hT
hU:
	kK = aV + 6
	goto hV
hW:
	kM = aW
	goto hX
}
func Fn8584(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bz, dD, h, dE, dF, dG, bA, e, d, c, bB, i, dH, bC, k, bD int32
	var ai, dI, dJ, w, dK, aj, dL, dM, l, n, bE, ak, bF, dN, bG, dO int32
	var dP, bH, al, bI, am, an, ao, x, bJ, ap, aq, dQ, dR, dS, dT, j int32
	var bK, o, bL, ar, dU, dV, y, dW, as, dX, dY, p, q, bM, at, bN int32
	var dZ, bO, d0, d1, bP, au, bQ, av, aw, ax, z, bR, ay, az, bS, d2 int32
	var d3, d4, d5, bT, bU, A, bV, aA, bW, bX, d6, bY, d7, d8, bZ, b0 int32
	var d9, ea, r, eb, ec, B, aB, b1, ed, ee, ef, s, b2, eg, eh, b3 int32
	var b4, f, b5, aC, b6, b7, ei, aD, ej, C, b8, ek, b9, ca, aE, el int32
	var em, en, cb, eo, cc, ep, cd, ce, t, u, v, aF, cf, aG, eq, aH int32
	var cg, aI, er, aJ, ch, aK, es, aL, ci, aM, et, aN, cj, aO, eu, aP int32
	var ck, aQ, ev, aR, cl, aS, ew, aT, cm, aU, ex, cn, aV, aW, ey, aX int32
	var co, aY, ez, D, cp, E, eA, aZ, eB, eC, cq, a0, cr, F, a1, cs int32
	var ct, cu, a2, G, cv, eD, cw, cx, H, cy, a3, eE, I, cz, a4, eF int32
	var cA, J, cB, eG, a5, eH, eI, cC, a6, cD, K, a7, cE, cF, cG, a8 int32
	var L, cH, eJ, cI, cJ, N, cK, a9, eK, O, cL, ba, eL, cM, P, cN int32
	var eM, bb, eN, eO, cO, bc, cP, Q, bd, cQ, cR, cS, be, R, cT, eP int32
	var cU, cV, S, cW, bf, eQ, T, cX, bg, eR, cY, U, cZ, eS, bh, eT int32
	var eU, c0, bi, c1, V, bj, c2, c3, c4, bk, W, c5, eV, c6, c7, X int32
	var c8, bl, eW, Y, c9, bm, eX, da, Z, db, eY, bn, eZ, e0, dc, bo int32
	var dd, aa, bp, de, df, dg, bq, ab, dh, e1, di, dj, ac, dk, br, e2 int32
	var ad, dl, bs, e3, dm, ae, dn, e4, bt, e5, e6, do, bu, dp, af, bv int32
	var dq, dr, ds, bw, ag, dt, e7, du, dv, ah, dw, bx, e8, e9, fa, fb int32
	var dx, fc, dy, fd, dz, dA, fe, dB, ff, fg, by, dC, g int32
	_, _, _, _, _, _, _, _, _, _, _, _, _ = ej, el, er, et, ev, ex, ez, eE, eK, eQ, eW, e2, e8
	bz = 0
	dD = m.G0
	h = dD - 144
	m.G0 = h
	dE = *(*int32)(unsafe.Add(a, uint32(l2)))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+44))
	m.StepsLeft = b - 1
	m.T0[dF].(func(*base.Module, int32, int32, int32))(m, h+116, l2, l4)
	a = m.M
	b = m.StepsLeft
	dG = *(*int32)(unsafe.Add(a, uint32(l4)))
	if bz < dG {
		g = h
		goto b
	}
	bA = *(*int32)(unsafe.Add(a, uint32(h)+132))
	if bA <= 0 {
		g = h
		goto b
	}
	e = l2
	d = l4
	c = h
	bB = bA
	i = bz
	dH = h + 18
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if bC != 0 {
		goto t
	}
	w = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dK = *(*int32)(unsafe.Add(a, uint32(c)+120))
	aj = *(*int32)(unsafe.Add(a, uint32(dK+i<<2)))
	if 0 <= aj {
		goto u
	}
	dM = *(*int32)(unsafe.Add(a, uint32(w)+12))
	l = w
	n = dM + aj&2147483647
c:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if bE != 0 {
		goto v
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+128))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+i<<2)))
	bH = dP
w:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bH
	al = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[149])))
	if base.B2i32(al == 0)|base.B2i32(al != bI) != 0 {
		ap = al
		aq = bI
		goto h
	}
	am = n + 1
	an = 8503493
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	if x == 0 {
		ap = x
		aq = ao
		goto h
	}
	bJ = 1
	if x == ao {
		am = am + bJ
		an = an + bJ
		goto x
	}
	ap = x
	aq = ao
h:
	if ap-aq != 0 {
		goto y
	}
	by = bB
z:
	dC = i + 1
	if dC < by {
		bB = by
		i = dC
		goto s
	}
	g = c
b:
	m.G0 = g + 144
	m.StepsLeft = b
	return
t:
	k = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(bC+i<<1))))
	if !(ai < bD) {
		dJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
		l = k
		n = dJ + ai - bD
		goto c
	}
	dI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	l = k
	n = dI + ai
	goto c
u:
	dL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	l = w
	n = dL + aj
	goto c
v:
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(bE+i<<1))))
	bF = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if bF <= ak {
		goto A
	}
	bG = ak
B:
	bH = bG | 1610612736
	goto w
A:
	dN = *(*int32)(unsafe.Add(a, uint32(l)+28))
	bG = dN + (ak - bF)
	goto B
y:
	dQ = *(*int32)(unsafe.Add(a, uint32(e)))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)+44))
	m.StepsLeft = b - 1
	m.T0[dR].(func(*base.Module, int32, int32, int32))(m, c+92, e, d)
	a = m.M
	b = m.StepsLeft
	dS = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < dS {
		g = c
		goto b
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if 0 < dT {
		goto C
	}
D:
	fg = *(*int32)(unsafe.Add(a, uint32(c)+132))
	by = fg
	goto z
C:
	j = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if bK != 0 {
		goto F
	}
	y = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+96))
	as = *(*int32)(unsafe.Add(a, uint32(dW+j<<2)))
	if 0 <= as {
		goto G
	}
	dY = *(*int32)(unsafe.Add(a, uint32(y)+12))
	p = y
	q = dY + as&2147483647
d:
	bM = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if bM != 0 {
		goto H
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+j<<2)))
	bP = d1
I:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bP
	au = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	bQ = int32(*(*uint8)(unsafe.Add(a, _consts[150])))
	if base.B2i32(au == 0)|base.B2i32(au != bQ) != 0 {
		ay = au
		az = bQ
		goto i
	}
	av = q + 1
	aw = 8414170
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(av))))
	if z == 0 {
		ay = z
		az = ax
		goto i
	}
	bR = 1
	if z == ax {
		av = av + bR
		aw = aw + bR
		goto J
	}
	ay = z
	az = ax
i:
	bS = ay - az
	d2 = *(*int32)(unsafe.Add(a, uint32(e)))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)+40))
	m.StepsLeft = b - 1
	m.T0[d3].(func(*base.Module, int32, int32, int32))(m, c+76, e, d)
	a = m.M
	b = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(d)))
	if 0 < d4 {
		g = c
		goto b
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if 0 < d5 {
		goto K
	}
L:
	dB = j + 1
	ff = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if dB < ff {
		j = dB
		goto E
	}
	goto D
F:
	o = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bL = *(*int32)(unsafe.Add(a, uint32(o)+20))
	ar = int32(*(*uint16)(unsafe.Add(a, uint32(bK+j<<1))))
	if !(ar < bL) {
		dV = *(*int32)(unsafe.Add(a, uint32(o)+12))
		p = o
		q = dV + ar - bL
		goto d
	}
	dU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	p = o
	q = dU + ar
	goto d
G:
	dX = *(*int32)(unsafe.Add(a, uint32(y)+4))
	p = y
	q = dX + as
	goto d
H:
	at = int32(*(*uint16)(unsafe.Add(a, uint32(bM+j<<1))))
	bN = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if bN <= at {
		goto M
	}
	bO = at
N:
	bP = bO | 1610612736
	goto I
M:
	dZ = *(*int32)(unsafe.Add(a, uint32(p)+28))
	bO = dZ + (at - bN)
	goto N
K:
	if bS != 0 {
		goto O
	}
	bT = 25955308
P:
	if bS != 0 {
		goto Q
	}
	bU = 25955312
R:
	A = 0
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bV != 0 {
		goto T
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+A<<2)))
	bZ = d8
U:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bZ
	b0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = b0
	d9 = *(*int32)(unsafe.Add(a, uint32(e)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)+16))
	m.StepsLeft = b - 1
	r = m.T0[ea].(func(*base.Module, int32, int32, int32) int32)(m, e, c+140, d)
	a = m.M
	b = m.StepsLeft
	eb = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(eb)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	if r == b0 {
		goto V
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+140))
	if -1 <= B {
		goto W
	}
X:
	ef = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ef)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r
	eg = *(*int32)(unsafe.Add(a, uint32(d)))
	if eg <= 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if em&4 == 0 {
		g = c
		goto b
	}
	en = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cb = en - 4
	eo = *(*int32)(unsafe.Add(a, uint32(cb)))
	cc = eo - 1
	*(*int32)(unsafe.Add(a, uint32(cb))) = cc
	if cc != 0 {
		g = c
		goto b
	}
	ep = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cd = ep - 4
	if cd == 25542640 {
		g = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, cd)
	a = m.M
	b = m.StepsLeft
	g = c
	goto b
O:
	bT = 25955316
	goto P
Q:
	bU = 25955320
	goto R
T:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(bV+A<<1))))
	bW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)+32))
	if bX <= aA {
		goto Z
	}
	bY = aA
aa:
	bZ = bY | 1610612736
	goto U
Z:
	d6 = *(*int32)(unsafe.Add(a, uint32(bW)+28))
	bY = d6 + (aA - bX)
	goto aa
V:
	ec = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(ec)
	goto j
k:
	if s <= 1023 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	b2 = 65512
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = r
	*(*uint16)(unsafe.Add(a, uint32(c)+16)) = uint16(b2)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s + 1
	goto j
W:
	if B == -1 {
		goto ad
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(r+B<<1))))
	if ee == 0 {
		s = B
		goto k
	}
	goto X
ad:
	aB = 0
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = aB + 2
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(aB+r))))
	if ed != 0 {
		aB = b1
		goto ae
	}
	s = (b1 - 2) >> 1
	goto k
ab:
	b2 = s<<5 | 8
	goto ac
a:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25837860
	e9 = *(*int32)(unsafe.Add(a, uint32(d)))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if fa&4 == 0 {
		goto e
	}
	fb = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dx = fb - 4
	fc = *(*int32)(unsafe.Add(a, uint32(dx)))
	dy = fc - 1
	*(*int32)(unsafe.Add(a, uint32(dx))) = dy
	if dy != 0 {
		goto e
	}
	fd = *(*int32)(unsafe.Add(a, uint32(c)+28))
	dz = fd - 4
	if dz == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, dz)
	a = m.M
	b = m.StepsLeft
e:
	if 0 < e9 {
		g = c
		goto b
	}
	dA = A + 1
	fe = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if dA < fe {
		A = dA
		goto S
	}
	goto L
f:
	if f <= 0 {
		goto g
	}
	ce = 1
	t = aC << (uint(ce) % 32)
	u = -2 - b6<<(uint(ce)%32)
	v = b7 + aD
	aF = v
	cf = t
	aG = u
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	if eq == 44 {
		goto ag
	}
	aH = 2
	cg = cf - aH
	if cg != 0 {
		aF = aF + aH
		cf = cg
		aG = aG - aH
		goto af
	}
ah:
	aJ = v
	ch = t
	aK = u
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	if es == 43 {
		goto aj
	}
	aL = 2
	ci = ch - aL
	if ci != 0 {
		aJ = aJ + aL
		ch = ci
		aK = aK - aL
		goto ai
	}
ak:
	aN = v
	cj = t
	aO = u
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = int32(*(*uint16)(unsafe.Add(a, uint32(aN))))
	if eu == 45 {
		goto am
	}
	aP = 2
	ck = cj - aP
	if ck != 0 {
		aN = aN + aP
		cj = ck
		aO = aO - aP
		goto al
	}
an:
	aR = v
	cl = t
	aS = u
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if ew != 36 {
		goto ap
	}
	if aS == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	aU = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto aq
	}
ar:
	*(*int32)(unsafe.Add(a, _consts[151])) = aU
	goto a
Y:
	eh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	b3 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+16)))
	b4 = base.I32_extend16_s(b3)
	if b4 < 0 {
		goto as
	}
	f = b4 >> 5
at:
	b5 = 0
	if b5 < f {
		goto au
	}
	aC = b5
av:
	b6 = f >> 31 & f
	b7 = b6 << 1
	ei = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if b3&2 != 0 {
		goto aw
	}
	aD = ei
ax:
	ej = base.B2i32(f <= 0)
	if f <= 0 {
		goto f
	}
	C = b7
	b8 = aC << 1
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(C+aD))))
	if ek != 46 {
		goto az
	}
	if C == -2 {
		goto f
	}
	m.StepsLeft = b - 1
	aE = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(bU))) = aE
	goto a
as:
	f = eh
	goto at
au:
	aC = f
	goto av
aw:
	aD = dH
	goto ax
az:
	b9 = 2
	ca = b8 - b9
	if ca != 0 {
		C = C + b9
		b8 = ca
		goto ay
	}
	goto f
aA:
	m.StepsLeft = b - 1
	el = Fn8729(m, aE, c+12, d)
	a = m.M
	b = m.StepsLeft
	goto aB
g:
	D = c + 12
	cp = 8377
	E = 0
	eA = m.G0
	aZ = eA - 16
	m.G0 = aZ
	eB = *(*int32)(unsafe.Add(a, uint32(D)+16))
	eC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	*(*uint16)(unsafe.Add(a, uint32(aZ)+14)) = uint16(cp)
	if cq&2 != 0 {
		goto aC
	}
	a0 = eB
aD:
	cr = base.I32_extend16_s(cq)
	if cr < 0 {
		goto aE
	}
	F = cr >> 5
aF:
	if E < F {
		goto aG
	}
	a1 = F
aH:
	cs = F - a1
	if f < cs {
		goto aI
	}
	ct = cs
aJ:
	cu = 0
	if cu <= f {
		goto aK
	}
	a2 = cu
aL:
	if a2 <= 0 {
		H = E
		goto m
	}
	G = a0 + a1<<1
	cv = a2 << 1
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	if cp == eD {
		goto aN
	}
	cw = 2
	cx = cv - cw
	if cx != 0 {
		G = G + cw
		cv = cx
		goto aM
	}
	H = E
m:
	m.G0 = aZ + 16
	if H != 0 {
		goto aO
	}
	cy = -1
aP:
	if cy != -1 {
		goto aQ
	}
	I = c + 12
	cz = 165
	a4 = 0
	eF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cA = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if cA < a4 {
		goto aR
	}
	J = cA >> 5
aS:
	cB = 0
	eG = m.G0
	a5 = eG - 16
	m.G0 = a5
	eH = *(*int32)(unsafe.Add(a, uint32(I)+16))
	eI = *(*int32)(unsafe.Add(a, uint32(I)+8))
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(I)+4)))
	*(*uint16)(unsafe.Add(a, uint32(a5)+14)) = uint16(cz)
	if cC&2 != 0 {
		goto aT
	}
	a6 = eH
aU:
	cD = base.I32_extend16_s(cC)
	if cD < 0 {
		goto aV
	}
	K = cD >> 5
aW:
	if a4 < K {
		goto aX
	}
	a7 = K
aY:
	cE = K - a7
	if J < cE {
		goto aZ
	}
	cF = cE
a0:
	cG = 0
	if cG <= J {
		goto a1
	}
	a8 = cG
a2:
	if a8 <= 0 {
		N = cB
		goto n
	}
	L = a6 + a7<<1
	cH = a8 << 1
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if cz == eJ {
		goto a4
	}
	cI = 2
	cJ = cH - cI
	if cJ != 0 {
		L = L + cI
		cH = cJ
		goto a3
	}
	N = cB
n:
	m.G0 = a5 + 16
	if N != 0 {
		goto a5
	}
	cK = -1
a6:
	if cK != -1 {
		goto a7
	}
	O = c + 12
	cL = 8361
	ba = 0
	eL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cM = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if cM < ba {
		goto a8
	}
	P = cM >> 5
a9:
	cN = 0
	eM = m.G0
	bb = eM - 16
	m.G0 = bb
	eN = *(*int32)(unsafe.Add(a, uint32(O)+16))
	eO = *(*int32)(unsafe.Add(a, uint32(O)+8))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(O)+4)))
	*(*uint16)(unsafe.Add(a, uint32(bb)+14)) = uint16(cL)
	if cO&2 != 0 {
		goto ba
	}
	bc = eN
bb:
	cP = base.I32_extend16_s(cO)
	if cP < 0 {
		goto bc
	}
	Q = cP >> 5
bd:
	if ba < Q {
		goto be
	}
	bd = Q
bf:
	cQ = Q - bd
	if P < cQ {
		goto bg
	}
	cR = cQ
bh:
	cS = 0
	if cS <= P {
		goto bi
	}
	be = cS
bj:
	if be <= 0 {
		S = cN
		goto o
	}
	R = bc + bd<<1
	cT = be << 1
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if cL == eP {
		goto bl
	}
	cU = 2
	cV = cT - cU
	if cV != 0 {
		R = R + cU
		cT = cV
		goto bk
	}
	S = cN
o:
	m.G0 = bb + 16
	if S != 0 {
		goto bm
	}
	cW = -1
bn:
	if cW != -1 {
		goto bo
	}
	T = c + 12
	cX = 37
	bg = 0
	eR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cY = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if cY < bg {
		goto bp
	}
	U = cY >> 5
bq:
	cZ = 0
	eS = m.G0
	bh = eS - 16
	m.G0 = bh
	eT = *(*int32)(unsafe.Add(a, uint32(T)+16))
	eU = *(*int32)(unsafe.Add(a, uint32(T)+8))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(T)+4)))
	*(*uint16)(unsafe.Add(a, uint32(bh)+14)) = uint16(cX)
	if c0&2 != 0 {
		goto br
	}
	bi = eT
bs:
	c1 = base.I32_extend16_s(c0)
	if c1 < 0 {
		goto bt
	}
	V = c1 >> 5
bu:
	if bg < V {
		goto bv
	}
	bj = V
bw:
	c2 = V - bj
	if U < c2 {
		goto bx
	}
	c3 = c2
by:
	c4 = 0
	if c4 <= U {
		goto bz
	}
	bk = c4
bA:
	if bk <= 0 {
		X = cZ
		goto p
	}
	W = bi + bj<<1
	c5 = bk << 1
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if cX == eV {
		goto bC
	}
	c6 = 2
	c7 = c5 - c6
	if c7 != 0 {
		W = W + c6
		c5 = c7
		goto bB
	}
	X = cZ
p:
	m.G0 = bh + 16
	if X != 0 {
		goto bD
	}
	c8 = -1
bE:
	if c8 != -1 {
		goto bF
	}
	Y = c + 12
	c9 = 8240
	bm = 0
	eX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	da = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if da < bm {
		goto bG
	}
	Z = da >> 5
bH:
	db = 0
	eY = m.G0
	bn = eY - 16
	m.G0 = bn
	eZ = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	e0 = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	dc = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	*(*uint16)(unsafe.Add(a, uint32(bn)+14)) = uint16(c9)
	if dc&2 != 0 {
		goto bI
	}
	bo = eZ
bJ:
	dd = base.I32_extend16_s(dc)
	if dd < 0 {
		goto bK
	}
	aa = dd >> 5
bL:
	if bm < aa {
		goto bM
	}
	bp = aa
bN:
	de = aa - bp
	if Z < de {
		goto bO
	}
	df = de
bP:
	dg = 0
	if dg <= Z {
		goto bQ
	}
	bq = dg
bR:
	if bq <= 0 {
		ac = db
		goto q
	}
	ab = bo + bp<<1
	dh = bq << 1
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if c9 == e1 {
		goto bT
	}
	di = 2
	dj = dh - di
	if dj != 0 {
		ab = ab + di
		dh = dj
		goto bS
	}
	ac = db
q:
	m.G0 = bn + 16
	if ac != 0 {
		goto bU
	}
	dk = -1
bV:
	if dk != -1 {
		goto bW
	}
	ad = c + 12
	dl = 8217
	bs = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	dm = int32(*(*int16)(unsafe.Add(a, uint32(c)+16)))
	if dm < bs {
		goto bX
	}
	ae = dm >> 5
bY:
	dn = 0
	e4 = m.G0
	bt = e4 - 16
	m.G0 = bt
	e5 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	e6 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	do = int32(*(*uint16)(unsafe.Add(a, uint32(ad)+4)))
	*(*uint16)(unsafe.Add(a, uint32(bt)+14)) = uint16(dl)
	if do&2 != 0 {
		goto bZ
	}
	bu = e5
b0:
	dp = base.I32_extend16_s(do)
	if dp < 0 {
		goto b1
	}
	af = dp >> 5
b2:
	if bs < af {
		goto b3
	}
	bv = af
b4:
	dq = af - bv
	if ae < dq {
		goto b5
	}
	dr = dq
b6:
	ds = 0
	if ds <= ae {
		goto b7
	}
	bw = ds
b8:
	if bw <= 0 {
		ah = dn
		goto r
	}
	ag = bu + bv<<1
	dt = bw << 1
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(ag))))
	if dl == e7 {
		goto ca
	}
	du = 2
	dv = dt - du
	if dv != 0 {
		ag = ag + du
		dt = dv
		goto b9
	}
	ah = dn
r:
	m.G0 = bt + 16
	if ah != 0 {
		goto cb
	}
	dw = -1
cc:
	if dw == -1 {
		goto a
	}
	m.StepsLeft = b - 1
	bx = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto cd
	}
ce:
	*(*int32)(unsafe.Add(a, _consts[152])) = bx
	goto a
ag:
	if aG == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	aI = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto cf
	}
cg:
	*(*int32)(unsafe.Add(a, uint32(bT))) = aI
	goto a
cf:
	m.StepsLeft = b - 1
	er = Fn8729(m, aI, c+12, d)
	a = m.M
	b = m.StepsLeft
	goto cg
aj:
	if aK == 0 {
		goto ak
	}
	m.StepsLeft = b - 1
	aM = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if aM != 0 {
		goto ch
	}
ci:
	*(*int32)(unsafe.Add(a, _consts[153])) = aM
	goto a
ch:
	m.StepsLeft = b - 1
	et = Fn8729(m, aM, c+12, d)
	a = m.M
	b = m.StepsLeft
	goto ci
am:
	if aO == 0 {
		goto an
	}
	m.StepsLeft = b - 1
	aQ = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto cj
	}
ck:
	*(*int32)(unsafe.Add(a, _consts[154])) = aQ
	goto a
cj:
	m.StepsLeft = b - 1
	ev = Fn8729(m, aQ, c+12, d)
	a = m.M
	b = m.StepsLeft
	goto ck
l:
	cn = t
	aV = v
	aW = u
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if ey != 163 {
		goto cm
	}
	if aW == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	aY = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		goto cn
	}
co:
	*(*int32)(unsafe.Add(a, _consts[155])) = aY
	goto a
ap:
	aT = 2
	cm = cl - aT
	if cm != 0 {
		aR = aR + aT
		cl = cm
		aS = aS - aT
		goto ao
	}
	goto l
aq:
	m.StepsLeft = b - 1
	ex = Fn8729(m, aU, c+12, d)
	a = m.M
	b = m.StepsLeft
	goto ar
cm:
	aX = 2
	co = cn - aX
	if co != 0 {
		cn = co
		aV = aV + aX
		aW = aW - aX
		goto cl
	}
	goto g
cn:
	m.StepsLeft = b - 1
	ez = Fn8729(m, aY, c+12, d)
	a = m.M
	b = m.StepsLeft
	goto co
aC:
	a0 = c + 18
	goto aD
aE:
	F = eC
	goto aF
aG:
	a1 = E
	goto aH
aI:
	ct = f
	goto aJ
aK:
	a2 = ct
	goto aL
aN:
	H = G
	goto m
aO:
	cy = (H - a0) >> 1
	goto aP
aQ:
	m.StepsLeft = b - 1
	a3 = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if a3 != 0 {
		goto cp
	}
cq:
	*(*int32)(unsafe.Add(a, _consts[156])) = a3
	goto a
cp:
	m.StepsLeft = b - 1
	eE = Fn8729(m, a3, D, d)
	a = m.M
	b = m.StepsLeft
	goto cq
aR:
	J = eF
	goto aS
aT:
	a6 = c + 18
	goto aU
aV:
	K = eI
	goto aW
aX:
	a7 = a4
	goto aY
aZ:
	cF = J
	goto a0
a1:
	a8 = cF
	goto a2
a4:
	N = L
	goto n
a5:
	cK = (N - a6) >> 1
	goto a6
a7:
	m.StepsLeft = b - 1
	a9 = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		goto cr
	}
cs:
	*(*int32)(unsafe.Add(a, _consts[157])) = a9
	goto a
cr:
	m.StepsLeft = b - 1
	eK = Fn8729(m, a9, I, d)
	a = m.M
	b = m.StepsLeft
	goto cs
a8:
	P = eL
	goto a9
ba:
	bc = c + 18
	goto bb
bc:
	Q = eO
	goto bd
be:
	bd = ba
	goto bf
bg:
	cR = P
	goto bh
bi:
	be = cR
	goto bj
bl:
	S = R
	goto o
bm:
	cW = (S - bc) >> 1
	goto bn
bo:
	m.StepsLeft = b - 1
	bf = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if bf != 0 {
		goto ct
	}
cu:
	*(*int32)(unsafe.Add(a, _consts[158])) = bf
	goto a
ct:
	m.StepsLeft = b - 1
	eQ = Fn8729(m, bf, O, d)
	a = m.M
	b = m.StepsLeft
	goto cu
bp:
	U = eR
	goto bq
br:
	bi = c + 18
	goto bs
bt:
	V = eU
	goto bu
bv:
	bj = bg
	goto bw
bx:
	c3 = U
	goto by
bz:
	bk = c3
	goto bA
bC:
	X = W
	goto p
bD:
	c8 = (X - bi) >> 1
	goto bE
bF:
	m.StepsLeft = b - 1
	bl = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if bl != 0 {
		goto cv
	}
cw:
	*(*int32)(unsafe.Add(a, _consts[159])) = bl
	goto a
cv:
	m.StepsLeft = b - 1
	eW = Fn8729(m, bl, T, d)
	a = m.M
	b = m.StepsLeft
	goto cw
bG:
	Z = eX
	goto bH
bI:
	bo = c + 18
	goto bJ
bK:
	aa = e0
	goto bL
bM:
	bp = bm
	goto bN
bO:
	df = Z
	goto bP
bQ:
	bq = df
	goto bR
bT:
	ac = ab
	goto q
bU:
	dk = (ac - bo) >> 1
	goto bV
bW:
	m.StepsLeft = b - 1
	br = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if br != 0 {
		goto cx
	}
cy:
	*(*int32)(unsafe.Add(a, _consts[160])) = br
	goto a
cx:
	m.StepsLeft = b - 1
	e2 = Fn8729(m, br, Y, d)
	a = m.M
	b = m.StepsLeft
	goto cy
bX:
	ae = e3
	goto bY
bZ:
	bu = c + 18
	goto b0
b1:
	af = e6
	goto b2
b3:
	bv = bs
	goto b4
b5:
	dr = ae
	goto b6
b7:
	bw = dr
	goto b8
ca:
	ah = ag
	goto r
cb:
	dw = (ah - bu) >> 1
	goto cc
cd:
	m.StepsLeft = b - 1
	e8 = Fn8729(m, bx, ad, d)
	a = m.M
	b = m.StepsLeft
	goto ce
}
func Fn10609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eF, lW, c, eG, eH, eI, eJ, eK, eL, cG, eM, r, s, eN, j, eO int32
	var lX, eP, eQ, cH, eR, at, eS, bG, lY, g, eT, lZ, bH, l3, l4, eU int32
	var eV, aW, cI, l5, au, l6, l7, ao, l8, eW, l9, eX, cJ, aX, ma, mb int32
	var mc, md, eY, aY, me, eZ, e0, cK, e1, e2, cL, e3, e4, e5, cM, e6 int32
	var ap, av, bI, e7, e8, e9, cN, fa, fb, cO, bJ, fc, cP, bK, bL, cQ int32
	var fd, fe, ff, fg, mf, fh, mg, fi, mh, cR, mi, mj, mk, fj, fk, cS int32
	var aq, l, h, ml, fl, mm, mn, fm, fn, aw, i, bM, bN, mo, fo, mp int32
	var fp, mq, fq, mr, fr, fs, ms, mt, ft, mu, fu, mv, fv, mw, mx, fw int32
	var my, fx, mz, fy, cT, fz, mA, aZ, fA, fB, mB, mC, fC, bO, mD, fD int32
	var cU, fE, bP, fF, fG, mE, mF, fH, bQ, mG, fI, cV, fJ, bR, fK, fL int32
	var mH, mI, fM, fN, cW, S, a0, a1, n, o, p, f, q, e, mJ, a2 int32
	var cX, fO, mK, fP, bS, ar, mL, a3, d, mM, fQ, D, mN, fR, ax, bT int32
	var cY, T, fS, cZ, bU, fT, fU, fV, fW, c0, mO, mP, mQ, fX, fY, fZ int32
	var c1, f0, k, f1, f2, f3, f4, c2, f5, f6, f7, f8, c3, f9, ga, gb int32
	var gc, gd, c4, ay, ge, bV, mR, mS, gf, c5, gg, a4, U, bW, gh, mT int32
	var gi, gj, a5, gk, gl, gm, as, c6, c7, c8, bX, gn, mU, gp, mV, mW int32
	var mX, bY, gq, gr, gs, E, a6, gt, mY, bZ, mZ, m0, gu, m1, m2, m3 int32
	var F, c9, b0, b1, gv, m4, m5, b2, b3, da, gw, gx, db, gy, az, gz int32
	var m6, gA, gB, gC, gD, gE, G, dc, m7, aA, m8, gF, gG, dd, gH, m9 int32
	var gI, b4, na, gJ, nb, gK, gL, nc, de, gM, gN, gO, gP, df, gQ, nd int32
	var gR, gS, ne, gT, nf, gU, ng, dg, gV, nh, dh, gW, ni, nj, gX, nk int32
	var gY, nl, gZ, g0, nm, b5, b6, b7, g1, g2, di, a7, g3, nn, g4, g5 int32
	var g6, g7, g8, H, dj, no, aB, np, g9, ha, dk, hb, nq, hc, b8, nr int32
	var hd, ns, he, hf, nt, dl, hg, hh, hi, hj, dm, hk, nu, hl, hm, nv int32
	var hn, nw, ho, nx, dn, hp, ny, do, hq, nz, nA, hr, nB, hs, nC, ht int32
	var nD, dp, nE, hu, nF, hv, nG, hw, hx, hy, hz, dq, hA, dr, hB, a8 int32
	var b9, ca, nH, hC, nI, hD, nJ, hE, nK, hF, hG, nL, nM, hH, nN, hI int32
	var nO, hJ, nP, nQ, hK, nR, hL, nS, hM, ds, hN, nT, a9, hO, hP, dt int32
	var du, nU, hQ, nV, hR, nW, hS, nX, nY, hT, nZ, hU, n0, hV, dv, hW int32
	var n1, cb, hX, cc, n2, dw, dx, n3, hY, n4, hZ, n5, h0, n6, n7, h1 int32
	var n8, h2, n9, h3, dy, h4, oa, cd, h5, dz, dA, ob, h6, oc, h7, od int32
	var h8, oe, of, h9, og, ia, oh, ib, dB, ic, oi, ce, id, dC, dD, oj int32
	var ie, ok, ig, ol, ih, om, on, ii, oo, ij, op, ik, dE, il, oq, cf int32
	var im, dF, dG, or, in, os, io, ot, ip, ou, ov, iq, ow, ir, ox, is int32
	var dH, it, oy, cg, iu, dI, dJ, oz, iv, oA, iw, oB, ix, oC, oD, iy int32
	var oE, iz, oF, iA, dK, iB, oG, ch, iC, dL, dM, oH, iD, oI, iE, oJ int32
	var iF, oK, oL, iG, oM, iH, oN, iI, dN, iJ, oO, ci, iK, aC, oP, oQ int32
	var oR, iL, dO, t, dP, iM, cj, oS, aD, iN, iO, ck, dQ, iP, iQ, iR int32
	var oT, oU, iS, iT, iU, iV, cl, iW, iX, cm, dR, dS, oV, iY, iZ, V int32
	var dT, oW, ba, aE, i0, i1, bb, oX, oY, i2, cn, i3, i4, aF, i5, i6 int32
	var bc, oZ, i7, co, i8, i9, u, o0, dU, dV, o1, dW, ja, I, jb, jc int32
	var jd, W, je, dX, o2, jf, jg, X, jh, ji, dY, o3, bd, aG, jj, jk int32
	var be, o4, o5, jl, cp, jm, jn, aH, jo, jp, bf, o6, jq, cq, jr, js int32
	var v, o7, dZ, d0, o8, d1, jt, J, ju, jv, jw, Y, d2, o9, jx, jy int32
	var Z, jz, jA, d3, pa, bg, aI, jB, jC, bh, pb, pc, jD, cr, jE, jF int32
	var aJ, jG, jH, bi, pd, jI, cs, jJ, jK, w, pe, d4, d5, pf, d6, jL int32
	var K, jM, jN, jO, aa, jP, d7, pg, jQ, jR, ab, jS, jT, d8, ph, bj int32
	var aK, jU, jV, bk, pi, pj, jW, ct, jX, jY, aL, jZ, j0, bl, pk, j1 int32
	var cu, j2, j3, x, pl, d9, ea, pm, eb, j4, L, j5, j6, j7, ac, ec int32
	var pn, j8, j9, ad, ka, kb, ed, po, bm, aM, kc, kd, bn, pp, pq, ke int32
	var cv, kf, kg, aN, kh, ki, bo, pr, kj, cw, kk, kl, y, ps, ee, ef int32
	var pt, eg, km, N, kn, ko, kp, ae, kq, eh, pu, kr, ks, af, kt, ku int32
	var ei, pv, bp, aO, kv, kw, bq, pw, px, kx, cx, ky, kz, aP, kA, kB int32
	var br, py, kC, cy, kD, kE, z, pz, ej, ek, pA, el, kF, O, kG, kH int32
	var kI, ag, em, pB, kJ, kK, ah, kL, kM, en, pC, bs, aQ, kN, kO, bt int32
	var pD, pE, kP, cz, kQ, kR, aR, kS, kT, bu, pF, kU, cA, kV, kW, A int32
	var pG, eo, ep, pH, eq, kX, P, kY, kZ, k0, ai, k1, er, pI, k2, k3 int32
	var aj, k4, k5, es, pJ, bv, aS, k6, k7, bw, pK, pL, k8, cB, k9, la int32
	var aT, lb, lc, bx, pM, ld, cC, le, lf, B, pN, et, eu, pO, ev, lg int32
	var Q, lh, li, lj, ak, ew, pP, lk, ll, al, lm, ln, ex, pQ, by, aU int32
	var lo, lp, bz, pR, pS, lq, cD, lr, ls, aV, lt, lu, bA, pT, lv, cE int32
	var lw, lx, C, pU, ey, ez, pV, eA, ly, R, lz, lA, lB, am, eB, pW int32
	var lC, lD, an, lE, lF, eC, pX, bB, bC, lG, lH, bD, pY, pZ, lI, eD int32
	var lJ, lK, bE, lL, lM, bF, p0, lN, eE, lO, lP, p1, p2, lQ, p3, lR int32
	var p4, lS, lT, p5, lU, p6, lV, p7, p8 int32
	var cF, p9, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj int64
	_, _, _, _, _, _, _, _ = mN, m4, nb, nf, ng, ns, nw, nx
	eF = 0
	lW = m.G0
	c = lW - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25872636
	m.StepsLeft = b - 1
	eG = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(eF)
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 25543456
	if eG != 0 {
		goto bb
	}
	eH = eF
bc:
	m.StepsLeft = b - 1
	Fn8478(m, l0+8, eG+eH+4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eI = Fn8492(m)
	a = m.M
	b = m.StepsLeft
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(eJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = 25543456
	if eI != 0 {
		goto bd
	}
	eK = eJ
be:
	eL = 4
	m.StepsLeft = b - 1
	Fn8478(m, l0+44, eI+eK+eL)
	a = m.M
	b = m.StepsLeft
	cG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+80)) = uint8(cG)
	*(*int32)(unsafe.Add(a, uint32(l0)+76)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25906540
	eM = l1 + eL
	m.StepsLeft = b - 1
	Fn8478(m, l0+80, eM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = cG
	r = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+748)) = uint16(r)
	s = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+744)) = s
	*(*uint16)(unsafe.Add(a, uint32(l0)+684)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+680)) = s
	*(*int32)(unsafe.Add(a, uint32(l0)+676)) = cG
	*(*uint16)(unsafe.Add(a, uint32(l0)+616)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+612)) = s
	*(*uint16)(unsafe.Add(a, uint32(l0)+512)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+508)) = s
	*(*uint16)(unsafe.Add(a, uint32(l0)+448)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+444)) = s
	*(*uint16)(unsafe.Add(a, uint32(l0)+384)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+380)) = s
	*(*uint16)(unsafe.Add(a, uint32(l0)+320)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+316)) = s
	*(*uint16)(unsafe.Add(a, uint32(l0)+256)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = s
	*(*uint16)(unsafe.Add(a, uint32(l0)+192)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = s
	*(*uint16)(unsafe.Add(a, uint32(l0)+128)) = uint16(r)
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = s
	cF = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+116)) = cF
	*(*int64)(unsafe.Add(a, uint32(l0)+824)) = cF
	*(*int64)(unsafe.Add(a, uint32(l0)+816)) = cF
	*(*int64)(unsafe.Add(a, uint32(l0)+808)) = cF
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+80)))
	switch eN {
	case 0:
		j = 8637602
		goto u
	case 1:
		goto bf
	case 2:
		goto bg
	default:
	}
bh:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	eH = 648
	goto bc
bd:
	eK = 648
	goto be
v:
	m.G0 = c + 224
	m.StepsLeft = b
	return l0
w:
	aq = 0
	m.StepsLeft = b - 1
	l = Fn8848(m, aq, 8509199, cS, aq, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn8850(m, l, 25906580, aq, l2)
	a = m.M
	b = m.StepsLeft
	ml = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ml <= aq {
		goto bi
	}
	cW = aq
	S = aq
bj:
	a0 = l0 + 744
	a1 = l0 + 680
	n = l0 + 508
	o = l0 + 444
	p = l0 + 380
	f = l0 + 316
	q = l0 + 252
	e = l0 + 188
	mJ = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(mJ)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	if cW != 0 {
		goto bk
	}
	a2 = 25906628
bl:
	cX = aq
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = cX + 2
	mK = int32(*(*uint16)(unsafe.Add(a, uint32(cX+a2))))
	if mK != 0 {
		cX = fO
		goto bm
	}
	fP = 1
	bS = (fO - 2) >> (uint(fP) % 32)
	if bS <= 1023 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bS
	ar = 65512
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = a2
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(ar)
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bS + fP
	mL = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < mL {
		dp = ar
		goto ap
	}
	if ar&1 != 0 {
		goto aq
	}
	a3 = c + 94
	if ar&2 != 0 {
		goto bp
	}
	d = a2
bq:
	mM = *(*int32)(unsafe.Add(a, uint32(c)+96))
	fQ = base.I32_extend16_s(ar)
	if fQ < 0 {
		goto br
	}
	D = fQ >> 5
bs:
	mN = 25906940
	fR = 3
	if base.B2i32(d == 0)|base.B2i32(D < -1) != 0 {
		goto a
	}
	if D&fR < 0 {
		goto bt
	}
	k = int32(*(*uint16)(unsafe.Add(a, _consts[161])))
	if base.B2i32(k&-2048 == 55296)|1 == 0 {
		goto bu
	}
	a5 = 6
	if D < 0 {
		goto bv
	}
	if D < fR {
		goto a
	}
	gr = D << 1
	if gr == 4 {
		goto a
	}
	gs = d + gr
	E = d
	a6 = d + a5
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = E + 2
	mY = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if mY != k {
		goto x
	}
	bZ = 2
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = int32(*(*uint16)(unsafe.Add(a, uint32(E+bZ))))
	m0 = int32(*(*uint16)(unsafe.Add(a, uint32(bZ)+uint32(_consts[161]))))
	if mZ != m0 {
		goto x
	}
	gu = bZ + 2
	if a5 != gu {
		bZ = gu
		goto bx
	}
	if base.B2i32(k&64512 != 56320)|base.B2i32(d == E) == 0 {
		goto by
	}
bz:
	if a6 == gs {
		F = E
		goto b
	}
	m2 = int32(*(*uint16)(unsafe.Add(a, uint32(a6-2))))
	if m2&-1024 != 55296 {
		F = E
		goto b
	}
	m3 = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if m3&64512 != 56320 {
		F = E
		goto b
	}
x:
	if gt != gs-a5+2 {
		E = gt
		a6 = a6 + 2
		goto bw
	}
a:
	F = 0
b:
	b0 = F
ar:
	if b0 == 0 {
		goto aq
	}
	b1 = (b0 - d) >> 1
	if 0 <= b1 {
		goto bA
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	dp = ar
ap:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	if dp&4 == 0 {
		goto y
	}
	nE = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hu = nE - 4
	nF = *(*int32)(unsafe.Add(a, uint32(hu)))
	hv = nF - 1
	*(*int32)(unsafe.Add(a, uint32(hu))) = hv
	if hv != 0 {
		goto y
	}
	nG = *(*int32)(unsafe.Add(a, uint32(c)+104))
	hw = nG - 4
	if hw == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, hw)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a2
	if S == 0 {
		goto as
	}
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	if hx != 59 {
		goto bB
	}
	dr = S
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = S
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = hB
	a8 = (dr - S) >> 1
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if b9&16 == hB {
		goto bD
	}
z:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = S
	hP = dr + 2
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hP
	dt = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if dt&16 == 0 {
		goto bE
	}
at:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hP
	cc = c + 160
	m.StepsLeft = b - 1
	Fn10611(m, e, q, cc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10611(m, f, p, cc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10612(m, e, o, cc)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10612(m, f, n, cc)
	a = m.M
	b = m.StepsLeft
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if n2 <= 0 {
		goto bF
	}
as:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 25906642
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if dw&16 == 0 {
		goto bG
	}
au:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25906642
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25906648
	dz = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if dz&16 == 0 {
		goto bH
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25906648
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 25906672
	dC = int32(*(*uint16)(unsafe.Add(a, uint32(q)+4)))
	if dC&16 == 0 {
		goto bI
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25906672
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25906690
	dF = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if dF&16 == 0 {
		goto bJ
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25906690
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 25906696
	dI = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if dI&16 == 0 {
		goto bK
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25906696
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 25906720
	dL = int32(*(*uint16)(unsafe.Add(a, uint32(p)+4)))
	if dL&16 == 0 {
		goto bL
	}
az:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25906720
bF:
	m.StepsLeft = b - 1
	Fn10613(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aC = Fn9915(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto bM
	}
	qf = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(l0)+604)) = qf
	qg = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(l0)+596)) = qg
	qh = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(l0)+588)) = qh
	qi = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(l0)+580)) = qi
	qj = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(l0)+572)) = qj
	goto v
bN:
	cS = l1 + 19
	goto w
u:
	m.StepsLeft = b - 1
	eO = Fn1018(m, j)
	a = m.M
	b = m.StepsLeft
	if eO == 0 {
		goto bO
	}
	aY = l0 + 112
	if eO <= 3 {
		goto bP
	}
	mf = 0
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(mf)
p:
	fh = 0
	mg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if fh < mg {
		cR = fh
		goto aA
	}
	m.StepsLeft = b - 1
	fi = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if fi != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	cR = 0
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cR
	mi = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < mi {
		goto v
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(eM))))
	switch mj {
	case 0:
		cS = 8637602
		goto w
	case 1:
		goto bN
	case 2:
		goto bR
	default:
		goto bh
	}
bf:
	j = l0 + 90
	goto u
bg:
	j = l0 + 99
	goto u
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 0
	switch eN - 1 {
	case 0:
		goto bS
	case 1:
		goto bT
	default:
		cH = 8637602
	}
aB:
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = eR
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+168)) = uint16(eR)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c + 169
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = c + 160
	at = c + 156
	m.StepsLeft = b - 1
	Fn8515(m, cH, c+88, at)
	a = m.M
	b = m.StepsLeft
	eS = *(*int32)(unsafe.Add(a, uint32(c)+160))
	bG = l0 + 112
	lY = m.G0
	g = lY - 48
	m.G0 = g
	if eS != 0 {
		aW = eS
		goto q
	}
	eT = *(*int32)(unsafe.Add(a, _consts[167]))
	if eT == 0 {
		goto bU
	}
	bH = eT
bV:
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+4)))
	switch l3 {
	case 0:
		aW = 8637602
		goto q
	case 1:
		goto bW
	case 2:
		goto bX
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bT:
	lX = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	eP = *(*int32)(unsafe.Add(a, uint32(lX)+4))
	if eP != 0 {
		goto bY
	}
	eQ = 8637602
bZ:
	cH = eQ
	goto aB
bS:
	cH = l0 + 95
	goto aB
bY:
	eQ = eP
	goto bZ
q:
	cI = 0
	l5 = *(*int32)(unsafe.Add(a, uint32(at)))
	if cI < l5 {
		aX = cI
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bG
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 25543348
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+36)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = 4
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = aW
	m.StepsLeft = b - 1
	l6 = Fn1018(m, aW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = l6
	p9 = *(*int64)(unsafe.Add(a, uint32(g)+40))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = p9
	m.StepsLeft = b - 1
	Fn8631(m, g+8, au, au, g+16, au, au, at)
	a = m.M
	b = m.StepsLeft
	l7 = *(*int32)(unsafe.Add(a, uint32(at)))
	if au < l7 {
		aX = cI
		goto r
	}
	ao = *(*int32)(unsafe.Add(a, uint32(g)+32))
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+36)))
	if l8 != 0 {
		cJ = 15
		goto aC
	}
	if ao < 0 {
		aX = ao
		goto r
	}
	if ao < 4 {
		goto b0
	}
	if ao == 4 {
		goto b1
	}
	eX = 15
b2:
	cJ = eX
aC:
	*(*int32)(unsafe.Add(a, uint32(at))) = cJ
	aX = ao
r:
	m.G0 = g + 48
	ma = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if ma <= 0 {
		goto b3
	}
	mc = 0
	*(*uint8)(unsafe.Add(a, uint32(bG))) = uint8(mc)
b4:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	if md == 0 {
		goto p
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if eY == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, eY)
	a = m.M
	b = m.StepsLeft
	goto p
bU:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	m.StepsLeft = b - 1
	lZ = Fn8475(m, g+16)
	a = m.M
	b = m.StepsLeft
	bH = lZ
	goto bV
bW:
	aW = bH + 19
	goto q
bX:
	l4 = *(*int32)(unsafe.Add(a, uint32(bH)+28))
	eU = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if eU != 0 {
		goto b5
	}
	eV = 8637602
b6:
	aW = eV
	goto q
b5:
	eV = eU
	goto b6
b0:
	eW = 0
	*(*uint8)(unsafe.Add(a, uint32(ao+bG))) = uint8(eW)
	l9 = *(*int32)(unsafe.Add(a, uint32(at)))
	if l9 == -124 {
		cJ = eW
		goto aC
	}
	aX = ao
	goto r
b1:
	eX = -124
	goto b2
b3:
	mb = 0
	*(*uint8)(unsafe.Add(a, uint32(aX+bG))) = uint8(mb)
	goto b4
bP:
	if (j^aY)&3 != 0 {
		goto b7
	}
	if j&3 == 0 {
		ap = j
		av = aY
		goto s
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(aY))) = uint8(eZ)
	if eZ == 0 {
		goto m
	}
	e0 = l0 + 113
	cK = j + 1
	if cK&3 == 0 {
		goto b8
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	*(*uint8)(unsafe.Add(a, uint32(e0))) = uint8(e1)
	if e1 == 0 {
		goto m
	}
	e2 = l0 + 114
	cL = j + 2
	if cL&3 == 0 {
		goto b9
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(cL))))
	*(*uint8)(unsafe.Add(a, uint32(e2))) = uint8(e3)
	if e3 == 0 {
		goto m
	}
	e4 = 3
	e5 = l0 + 115
	cM = j + e4
	if cM&e4 == 0 {
		goto ca
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	*(*uint8)(unsafe.Add(a, uint32(e5))) = uint8(e6)
	if e6 == 0 {
		goto m
	}
	ap = j + 4
	av = l0 + 116
s:
	bI = *(*int32)(unsafe.Add(a, uint32(ap)))
	e7 = -2139062144
	if (16843008-bI|bI)&e7 != e7 {
		cP = ap
		bK = bI
		bL = av
		goto aD
	}
	e8 = ap
	e9 = bI
	cN = av
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = e9
	fa = 4
	fb = cN + fa
	cO = e8 + fa
	bJ = *(*int32)(unsafe.Add(a, uint32(cO)))
	fc = -2139062144
	if (16843008-bJ|bJ)&fc == fc {
		e8 = cO
		e9 = bJ
		cN = fb
		goto cb
	}
	cP = cO
	bK = bJ
	bL = fb
aD:
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(bK)
	if bK&255 == 0 {
		goto m
	}
	cQ = cP + 1
	fd = bL
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = 1
	ff = fd + fe
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	*(*uint8)(unsafe.Add(a, uint32(ff))) = uint8(fg)
	if fg != 0 {
		cQ = cQ + fe
		fd = ff
		goto cc
	}
m:
	goto p
b7:
	me = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	cP = j
	bK = me
	bL = aY
	goto aD
b8:
	ap = cK
	av = e0
	goto s
b9:
	ap = cL
	av = e2
	goto s
ca:
	ap = cM
	av = e5
	goto s
bQ:
	m.StepsLeft = b - 1
	mh = Fn10661(m, fi, l1, l2)
	a = m.M
	b = m.StepsLeft
	cR = mh
	goto aA
bR:
	mk = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	fj = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	if fj != 0 {
		goto cd
	}
	fk = 8637602
ce:
	cS = fk
	goto w
cd:
	fk = fj
	goto ce
bi:
	fl = c + 160
	m.StepsLeft = b - 1
	mm = Fn8849(m, h, 25906592, fl, l2)
	a = m.M
	b = m.StepsLeft
	mn = *(*int32)(unsafe.Add(a, uint32(c)+160))
	fm = 0
	m.StepsLeft = b - 1
	fn = Fn8849(m, h, 25906602, fl, l2)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if fm < aw {
		goto cf
	}
cg:
	if fm < mn {
		goto ch
	}
	fB = 0
ci:
	m.StepsLeft = b - 1
	mB = Fn8849(m, h, 25906616, c+160, l2)
	a = m.M
	b = m.StepsLeft
	mC = *(*int32)(unsafe.Add(a, uint32(c)+160))
	if h == 0 {
		goto A
	}
	fC = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if fC != 0 {
		goto cj
	}
ck:
	cU = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fE = 0
	if base.B2i32(cU == fE)|base.B2i32(cU == 25542640) == fE {
		goto cl
	}
cm:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fF = 0
	if base.B2i32(bP == 25542640)|base.B2i32(bP == fF)|base.B2i32(bP == h+20) == fF {
		goto cn
	}
co:
	fG = 0
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = fG
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = fG
	mE = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if base.B2i32(h == 25542640)|base.B2i32(mE != 19700503) != 0 {
		goto A
	}
	mF = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if mF != 19641227 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
A:
	if l == 0 {
		goto B
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if fH != 0 {
		goto cp
	}
cq:
	cV = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fJ = 0
	if base.B2i32(cV == fJ)|base.B2i32(cV == 25542640) == fJ {
		goto cr
	}
cs:
	bR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fK = 0
	if base.B2i32(bR == 25542640)|base.B2i32(bR == fK)|base.B2i32(bR == l+20) == fK {
		goto ct
	}
cu:
	fL = 0
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = fL
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = fL
	mH = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if base.B2i32(l == 25542640)|base.B2i32(mH != 19700503) != 0 {
		goto B
	}
	mI = *(*int32)(unsafe.Add(a, uint32(l)+100))
	if mI != 19641227 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
B:
	fM = 0
	if fM < mC {
		goto cv
	}
	fN = fM
cw:
	cW = fB
	S = fN
	goto bj
cf:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = fn
	i = l0 + 612
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if bM&16 == 0 {
		goto cx
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = fn
	goto cg
cx:
	bN = *(*int32)(unsafe.Add(a, uint32(c+152)))
	if bN == 0 {
		goto cy
	}
	fr = -1
	fs = base.B2i32(aw == fr)
	if fs&0|base.B2i32(aw < fr) == 0 {
		goto cz
	}
cA:
	if bM&4 == 0 {
		goto D
	}
	mt = *(*int32)(unsafe.Add(a, uint32(i)+16))
	ft = mt - 4
	mu = *(*int32)(unsafe.Add(a, uint32(ft)))
	fu = mu - 1
	*(*int32)(unsafe.Add(a, uint32(ft))) = fu
	if fu != 0 {
		goto D
	}
	mv = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fv = mv - 4
	if fv == 25542640 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, fv)
	a = m.M
	b = m.StepsLeft
D:
	mw = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(mw)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	goto C
cy:
	if bM&4 == 0 {
		goto E
	}
	mo = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fo = mo - 4
	mp = *(*int32)(unsafe.Add(a, uint32(fo)))
	fp = mp - 1
	*(*int32)(unsafe.Add(a, uint32(fo))) = fp
	if fp != 0 {
		goto E
	}
	mq = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fq = mq - 4
	if fq == 25542640 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, fq)
	a = m.M
	b = m.StepsLeft
E:
	mr = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(mr)
	goto C
aE:
	if bM&4 == 0 {
		goto F
	}
	mx = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fw = mx - 4
	my = *(*int32)(unsafe.Add(a, uint32(fw)))
	fx = my - 1
	*(*int32)(unsafe.Add(a, uint32(fw))) = fx
	if fx != 0 {
		goto F
	}
	mz = *(*int32)(unsafe.Add(a, uint32(i)+16))
	fy = mz - 4
	if fy == 25542640 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, fy)
	a = m.M
	b = m.StepsLeft
F:
	if aw == -1 {
		goto cB
	}
	aZ = aw
cC:
	if aZ <= 1023 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aZ
	fA = 65512
cE:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bN
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(fA)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = aZ + 1
	goto C
cz:
	if fs|0 != 0 {
		goto aE
	}
	ms = int32(*(*uint16)(unsafe.Add(a, uint32(bN+aw<<1))))
	if ms == 0 {
		goto aE
	}
	goto cA
cB:
	cT = 0
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = cT + 2
	mA = int32(*(*uint16)(unsafe.Add(a, uint32(bN+cT))))
	if mA != 0 {
		cT = fz
		goto cF
	}
	aZ = (fz - 2) >> 1
	goto cC
cD:
	fA = aZ<<5 | 8
	goto cE
ch:
	fB = mm
	goto ci
cj:
	bO = fC
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mD = *(*int32)(unsafe.Add(a, uint32(bO)+64))
	*(*int32)(unsafe.Add(a, uint32(bO)+64)) = mD - 1
	fD = *(*int32)(unsafe.Add(a, uint32(bO)+8))
	if fD != 0 {
		bO = fD
		goto cG
	}
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn1062(m, cU)
	a = m.M
	b = m.StepsLeft
	goto cm
cn:
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	goto co
cp:
	bQ = fH
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mG = *(*int32)(unsafe.Add(a, uint32(bQ)+64))
	*(*int32)(unsafe.Add(a, uint32(bQ)+64)) = mG - 1
	fI = *(*int32)(unsafe.Add(a, uint32(bQ)+8))
	if fI != 0 {
		bQ = fI
		goto cH
	}
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn1062(m, cV)
	a = m.M
	b = m.StepsLeft
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn1062(m, bR)
	a = m.M
	b = m.StepsLeft
	goto cu
cv:
	fN = mB
	goto cw
bk:
	a2 = cW
	goto bl
bn:
	ar = bS<<5 | 8
	goto bo
bA:
	gv = 0
	m.StepsLeft = b - 1
	m4 = Fn8750(m, l0+124, c+88, gv)
	a = m.M
	b = m.StepsLeft
	m5 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(c)+92)))
	if b2 < gv {
		goto cI
	}
	b3 = b2 >> 5
cJ:
	da = b3 >> 31 & b3
	if b2&17 == 0 {
		goto cK
	}
cL:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25837860
	gz = a3 + da<<1
cM:
	m6 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+164)) = uint16(m6)
	gA = 0
	gC = gA
	gD = gz
	gE = gA
cN:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = gC
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = gE
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gD
	G = c + 160
	dc = 0
	m7 = m.G0
	aA = m7 - 16
	m.G0 = aA
	m8 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(G)+4)))
	gG = base.I32_extend16_s(gF)
	if gG < dc {
		goto cO
	}
	dd = gG >> 5
cP:
	if dd <= 0 {
		goto aF
	}
	gH = c + 166
	m9 = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if gF&2 != 0 {
		goto cQ
	}
	gI = m9
cR:
	b4 = dc
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	na = int32(*(*uint16)(unsafe.Add(a, uint32(b4+gI))))
	if na != 39 {
		goto cT
	}
	if 0 <= b4 {
		goto cU
	}
aF:
	m.StepsLeft = b - 1
	nb = Fn8750(m, a1, G, 0)
	a = m.M
	b = m.StepsLeft
aG:
	m.G0 = aA + 16
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25837860
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if ni&4 == 0 {
		goto G
	}
	nj = *(*int32)(unsafe.Add(a, uint32(c)+176))
	gX = nj - 4
	nk = *(*int32)(unsafe.Add(a, uint32(gX)))
	gY = nk - 1
	*(*int32)(unsafe.Add(a, uint32(gX))) = gY
	if gY != 0 {
		goto G
	}
	nl = *(*int32)(unsafe.Add(a, uint32(c)+176))
	gZ = nl - 4
	if gZ == 25542640 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, gZ)
	a = m.M
	b = m.StepsLeft
G:
	g0 = b1 + 3
	nm = *(*int32)(unsafe.Add(a, uint32(c)+96))
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(c)+92)))
	if b5 < 0 {
		goto cV
	}
	b6 = b5 >> 5
cW:
	if g0 < b6 {
		goto cX
	}
	b7 = b6
cY:
	if b5&17 == 0 {
		goto cZ
	}
c0:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25837860
	g3 = a3 + b7<<1
c1:
	nn = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+164)) = uint16(nn)
	g4 = 0
	g6 = g4
	g7 = g3
	g8 = g4
c2:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = g6
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = g8
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = g7
	H = c + 160
	dj = 0
	no = m.G0
	aB = no - 16
	m.G0 = aB
	np = *(*int32)(unsafe.Add(a, uint32(H)+8))
	g9 = int32(*(*uint16)(unsafe.Add(a, uint32(H)+4)))
	ha = base.I32_extend16_s(g9)
	if ha < dj {
		goto c3
	}
	dk = ha >> 5
c4:
	if dk <= 0 {
		goto aH
	}
	hb = c + 166
	nq = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if g9&2 != 0 {
		goto c5
	}
	hc = nq
c6:
	b8 = dj
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nr = int32(*(*uint16)(unsafe.Add(a, uint32(b8+hc))))
	if nr != 39 {
		goto c8
	}
	if 0 <= b8 {
		goto c9
	}
aH:
	m.StepsLeft = b - 1
	ns = Fn8750(m, a0, H, 0)
	a = m.M
	b = m.StepsLeft
aI:
	m.G0 = aB + 16
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25837860
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if nz&4 == 0 {
		goto H
	}
	nA = *(*int32)(unsafe.Add(a, uint32(c)+176))
	hr = nA - 4
	nB = *(*int32)(unsafe.Add(a, uint32(hr)))
	hs = nB - 1
	*(*int32)(unsafe.Add(a, uint32(hr))) = hs
	if hs != 0 {
		goto H
	}
	nC = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ht = nC - 4
	if ht == 25542640 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, ht)
	a = m.M
	b = m.StepsLeft
H:
	nD = int32(*(*uint16)(unsafe.Add(a, uint32(c)+92)))
	dp = nD
	goto ap
bp:
	d = a3
	goto bq
br:
	D = mM
	goto bs
I:
	b0 = c9
	goto ar
bt:
	ax = int32(*(*uint16)(unsafe.Add(a, _consts[161])))
	if ax == 0 {
		c9 = d
		goto I
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	cY = int32(*(*uint16)(unsafe.Add(a, _consts[168])))
	if cY|base.B2i32(ax&63488 == 55296) == 0 {
		goto da
	}
	if bT&65535 == 0 {
		goto a
	}
	T = d
	fS = bT
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = T + 2
	if fS&65535 != ax {
		goto J
	}
	if cY != 0 {
		goto dc
	}
	c0 = cZ
dd:
	if base.B2i32(ax&64512 != 56320)|base.B2i32(d == T) == 0 {
		goto de
	}
df:
	mP = int32(*(*uint16)(unsafe.Add(a, uint32(c0-2))))
	if mP&64512 != 55296 {
		F = T
		goto b
	}
	mQ = int32(*(*uint16)(unsafe.Add(a, uint32(c0))))
	if mQ&64512 != 56320 {
		F = T
		goto b
	}
J:
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(cZ))))
	if fX != 0 {
		T = cZ
		fS = fX
		goto db
	}
	goto a
dg:
	fY = d
	fZ = bT
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fZ&65535 == 0 {
		goto a
	}
	c1 = fY + 2
	f0 = int32(*(*uint16)(unsafe.Add(a, uint32(c1))))
	if f0 != ax {
		fY = c1
		fZ = f0
		goto dh
	}
	F = c1
	goto b
da:
	if bT&65535 != ax {
		goto dg
	}
	c9 = d
	goto I
dc:
	bU = 2
	fT = cY
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(T+bU))))
	if fU == 0 {
		goto a
	}
	if fU != fT&65535 {
		goto J
	}
	fV = bU + 2
	fW = int32(*(*uint16)(unsafe.Add(a, uint32(bU)+uint32(_consts[168]))))
	if fW != 0 {
		bU = fV
		fT = fW
		goto di
	}
	c0 = T + fV
	goto dd
de:
	mO = int32(*(*uint16)(unsafe.Add(a, uint32(T-2))))
	if mO&64512 == 55296 {
		goto J
	}
	goto df
bu:
	if D < 0 {
		goto dj
	}
	if D == 0 {
		goto a
	}
	bW = d
	gh = D << 1
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mT = int32(*(*uint16)(unsafe.Add(a, uint32(bW))))
	if k == mT {
		c9 = bW
		goto I
	}
	gi = 2
	gj = gh - gi
	if gj != 0 {
		bW = bW + gi
		gh = gj
		goto dk
	}
	goto a
dj:
	if k&63488 != 55296 {
		goto dl
	}
	f6 = 0
	if d == f6 {
		U = f6
		goto c
	}
	f7 = 0
	f8 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if f8 == f7 {
		U = f7
		goto c
	}
	c3 = d + 2
	if f8 == k {
		goto dm
	}
	gb = 0
	gc = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	if gc == gb {
		U = gb
		goto c
	}
	gd = gc
	c4 = k & 56320
dn:
	ay = d
	ge = gd
	bV = c3
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ge != k {
		goto aJ
	}
	if c4 == 55296 {
		goto dp
	}
	if c4 != 56320 {
		U = bV
		goto c
	}
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(ay))))
	if mR&64512 == 55296 {
		goto aJ
	}
	U = bV
c:
	b0 = U
	goto ar
n:
	U = a4
	goto c
dl:
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if f1 == k {
		a4 = d
		goto n
	}
	f2 = d
	f3 = f1
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f4 = 0
	if f3 == f4 {
		U = f4
		goto c
	}
	c2 = f2 + 2
	f5 = int32(*(*uint16)(unsafe.Add(a, uint32(c2))))
	if f5 != k {
		f2 = c2
		f3 = f5
		goto dq
	}
	a4 = c2
	goto n
dm:
	f9 = 55296
	if k&56320 != f9 {
		a4 = d
		goto n
	}
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(c3))))
	if ga&64512 == 56320 {
		gd = ga
		c4 = f9
		goto dn
	}
	a4 = d
	goto n
dr:
	U = 0
	goto c
aK:
	gg = 2
	if c5 != 0 {
		ay = ay + gg
		ge = c5
		bV = bV + gg
		goto do
	}
	goto dr
dp:
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(ay+4))))
	if gf&64512 == 56320 {
		c5 = gf
		goto aK
	}
	a4 = ay + 2
	goto n
aJ:
	mS = int32(*(*uint16)(unsafe.Add(a, uint32(ay+4))))
	c5 = mS
	goto aK
bv:
	gk = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if gk == 0 {
		goto a
	}
	gl = d + a5
	gm = gk
	as = d
	c6 = d + 2
	c7 = gl
	c8 = gl - 2
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gm&65535 != k {
		goto K
	}
	bX = 2
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(as+bX))))
	if gn == 0 {
		goto a
	}
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(bX)+uint32(_consts[161]))))
	if gn != mU {
		goto K
	}
	gp = bX + 2
	if a5 != gp {
		bX = gp
		goto dt
	}
	if base.B2i32(d == as)|base.B2i32(k&64512 != 56320) == 0 {
		goto du
	}
dv:
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(c8))))
	if mW&64512 != 55296 {
		F = as
		goto b
	}
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(c7))))
	if mX&64512 != 56320 {
		F = as
		goto b
	}
K:
	bY = 2
	gq = int32(*(*uint16)(unsafe.Add(a, uint32(c6))))
	if gq != 0 {
		gm = gq
		as = as + bY
		c6 = c6 + bY
		c7 = c7 + bY
		c8 = c8 + bY
		goto ds
	}
	goto a
du:
	mV = int32(*(*uint16)(unsafe.Add(a, uint32(as-2))))
	if mV&64512 == 55296 {
		goto K
	}
	goto dv
by:
	m1 = int32(*(*uint16)(unsafe.Add(a, uint32(E-2))))
	if m1&64512 == 55296 {
		goto x
	}
	goto bz
cI:
	b3 = m5
	goto cJ
dw:
	if uint32(az) <= 1023 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = az
	gB = 65512
dy:
	*(*uint16)(unsafe.Add(a, uint32(c)+164)) = uint16(gB)
	gC = az
	gD = db
	gE = db
	goto cN
aL:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25837860
	db = gx + da<<1
	gy = b3 - da
	if b1 < gy {
		goto dz
	}
	az = gy
dA:
	if 0 <= az {
		goto dw
	}
	gz = db
	goto cM
cK:
	if b2&2 != 0 {
		gx = a3
		goto aL
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if gw != 0 {
		gx = gw
		goto aL
	}
	goto cL
dz:
	az = b1
	goto dA
dx:
	gB = az<<5 | 8
	goto dy
cU:
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+4)))
	if gK&1 != 0 {
		goto dB
	}
	gL = gK & 30
dC:
	*(*uint16)(unsafe.Add(a, uint32(a1)+4)) = uint16(gL)
	nc = *(*int32)(unsafe.Add(a, uint32(G)+8))
	de = int32(*(*int16)(unsafe.Add(a, uint32(G)+4)))
	if de < 0 {
		goto dD
	}
	gM = de >> 5
dE:
	if gM <= 0 {
		goto aG
	}
	gN = 0
	gO = de
	gP = gN
	df = gN
	gQ = dc
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nd = *(*int32)(unsafe.Add(a, uint32(G)+16))
	if gO&2 != 0 {
		goto dG
	}
	gR = nd
dH:
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(gR+df))))
	if gS == 39 {
		goto dI
	}
	*(*uint16)(unsafe.Add(a, uint32(aA)+14)) = uint16(gS)
	gU = 0
	m.StepsLeft = b - 1
	ng = Fn8749(m, a1, aA+14, gU, 1)
	a = m.M
	b = m.StepsLeft
	dg = gU
aM:
	gV = gQ + 1
	nh = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dh = int32(*(*int16)(unsafe.Add(a, uint32(G)+4)))
	if dh < 0 {
		goto dJ
	}
	gW = dh >> 5
dK:
	if gV < gW {
		gO = dh
		gP = dg
		df = df + 2
		gQ = gV
		goto dF
	}
	goto aG
cO:
	dd = m8
	goto cP
cQ:
	gI = gH
	goto cR
cT:
	gJ = b4 + 2
	if dd<<1 != gJ {
		b4 = gJ
		goto cS
	}
	goto aF
dB:
	gL = 2
	goto dC
dD:
	gM = nc
	goto dE
dG:
	gR = gH
	goto dH
dI:
	if gP == 0 {
		dg = 1
		goto aM
	}
	ne = 39
	*(*uint16)(unsafe.Add(a, uint32(aA)+12)) = uint16(ne)
	gT = 0
	m.StepsLeft = b - 1
	nf = Fn8749(m, a1, aA+12, gT, 1)
	a = m.M
	b = m.StepsLeft
	dg = gT
	goto aM
dJ:
	gW = nh
	goto dK
cV:
	b6 = nm
	goto cW
cX:
	b7 = g0
	goto cY
aN:
	*(*uint16)(unsafe.Add(a, uint32(c)+164)) = uint16(g5)
	g6 = a7
	g7 = di
	g8 = di
	goto c2
dL:
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = a7
	g5 = 65512
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25837860
	di = g2 + b7<<1
	a7 = b6 - b7
	if a7 < 0 {
		g3 = di
		goto c1
	}
	if 1023 < uint32(a7) {
		goto dL
	}
	g5 = a7<<5 | 8
	goto aN
cZ:
	if b5&2 != 0 {
		goto dM
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if g1 != 0 {
		g2 = g1
		goto aO
	}
	goto c0
dM:
	g2 = a3
	goto aO
c9:
	he = int32(*(*uint16)(unsafe.Add(a, uint32(a0)+4)))
	if he&1 != 0 {
		goto dN
	}
	hf = he & 30
dO:
	*(*uint16)(unsafe.Add(a, uint32(a0)+4)) = uint16(hf)
	nt = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dl = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if dl < 0 {
		goto dP
	}
	hg = dl >> 5
dQ:
	if hg <= 0 {
		goto aI
	}
	hh = 0
	hi = dl
	hj = hh
	dm = hh
	hk = dj
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nu = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if hi&2 != 0 {
		goto dS
	}
	hl = nu
dT:
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(hl+dm))))
	if hm == 39 {
		goto dU
	}
	*(*uint16)(unsafe.Add(a, uint32(aB)+14)) = uint16(hm)
	ho = 0
	m.StepsLeft = b - 1
	nx = Fn8749(m, a0, aB+14, ho, 1)
	a = m.M
	b = m.StepsLeft
	dn = ho
aP:
	hp = hk + 1
	ny = *(*int32)(unsafe.Add(a, uint32(H)+8))
	do = int32(*(*int16)(unsafe.Add(a, uint32(H)+4)))
	if do < 0 {
		goto dV
	}
	hq = do >> 5
dW:
	if hp < hq {
		hi = do
		hj = dn
		dm = dm + 2
		hk = hp
		goto dR
	}
	goto aI
c3:
	dk = np
	goto c4
c5:
	hc = hb
	goto c6
c8:
	hd = b8 + 2
	if dk<<1 != hd {
		b8 = hd
		goto c7
	}
	goto aH
dN:
	hf = 2
	goto dO
dP:
	hg = nt
	goto dQ
dS:
	hl = hb
	goto dT
dU:
	if hj == 0 {
		dn = 1
		goto aP
	}
	nv = 39
	*(*uint16)(unsafe.Add(a, uint32(aB)+12)) = uint16(nv)
	hn = 0
	m.StepsLeft = b - 1
	nw = Fn8749(m, a0, aB+12, hn, 1)
	a = m.M
	b = m.StepsLeft
	dn = hn
	goto aP
dV:
	hq = ny
	goto dW
bB:
	hy = S
	hz = hx
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if hz&65535 == 0 {
		goto as
	}
	dq = hy + 2
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(dq))))
	if hA != 59 {
		hy = dq
		hz = hA
		goto dX
	}
	dr = dq
	goto bC
bD:
	ca = *(*int32)(unsafe.Add(a, uint32(c+84)))
	if ca == 0 {
		goto dY
	}
	hF = -1
	hG = base.B2i32(a8 == hF)
	if hG&1|base.B2i32(a8 < hF) == 0 {
		goto dZ
	}
d0:
	if b9&4 == 0 {
		goto L
	}
	nM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hH = nM - 4
	nN = *(*int32)(unsafe.Add(a, uint32(hH)))
	hI = nN - 1
	*(*int32)(unsafe.Add(a, uint32(hH))) = hI
	if hI != 0 {
		goto L
	}
	nO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hJ = nO - 4
	if hJ == 25542640 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, hJ)
	a = m.M
	b = m.StepsLeft
L:
	nP = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(nP)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
	goto z
dY:
	if b9&4 == 0 {
		goto M
	}
	nH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hC = nH - 4
	nI = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = nI - 1
	*(*int32)(unsafe.Add(a, uint32(hC))) = hD
	if hD != 0 {
		goto M
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hE = nJ - 4
	if hE == 25542640 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, hE)
	a = m.M
	b = m.StepsLeft
M:
	nK = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(nK)
	goto z
aQ:
	if b9&4 == 0 {
		goto N
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hK = nQ - 4
	nR = *(*int32)(unsafe.Add(a, uint32(hK)))
	hL = nR - 1
	*(*int32)(unsafe.Add(a, uint32(hK))) = hL
	if hL != 0 {
		goto N
	}
	nS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hM = nS - 4
	if hM == 25542640 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, hM)
	a = m.M
	b = m.StepsLeft
N:
	if a8 == -1 {
		goto d1
	}
	a9 = a8
d2:
	if a9 <= 1023 {
		goto d3
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a9
	hO = 65512
d4:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ca
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(hO)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a9 + 0
	goto z
dZ:
	if hG|1 != 0 {
		goto aQ
	}
	nL = int32(*(*uint16)(unsafe.Add(a, uint32(ca+a8<<1))))
	if nL == 0 {
		goto aQ
	}
	goto d0
d1:
	ds = 0
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hN = ds + 2
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(ca+ds))))
	if nT != 0 {
		ds = hN
		goto d5
	}
	a9 = (hN - 2) >> 1
	goto d2
d3:
	hO = a9<<5 | 8
	goto d4
bE:
	du = *(*int32)(unsafe.Add(a, uint32(c+80)))
	if du == 0 {
		goto d6
	}
	if dt&4 == 0 {
		goto O
	}
	nY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hT = nY - 4
	nZ = *(*int32)(unsafe.Add(a, uint32(hT)))
	hU = nZ - 1
	*(*int32)(unsafe.Add(a, uint32(hT))) = hU
	if hU != 0 {
		goto O
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hV = n0 - 4
	if hV == 25542640 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, hV)
	a = m.M
	b = m.StepsLeft
O:
	dv = 0
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hW = dv + 2
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(du+dv))))
	if n1 != 0 {
		dv = hW
		goto d7
	}
	cb = (hW - 2) >> 1
	if cb <= 1023 {
		goto d8
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cb
	hX = 65512
d9:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = du
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(hX)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = cb + 1
	goto at
d6:
	if dt&4 == 0 {
		goto P
	}
	nU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hQ = nU - 4
	nV = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = nV - 1
	*(*int32)(unsafe.Add(a, uint32(hQ))) = hR
	if hR != 0 {
		goto P
	}
	nW = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hS = nW - 4
	if hS == 25542640 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, hS)
	a = m.M
	b = m.StepsLeft
P:
	nX = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(nX)
	goto at
d8:
	hX = cb<<5 | 8
	goto d9
bG:
	dx = *(*int32)(unsafe.Add(a, uint32(c+76)))
	if dx == 0 {
		goto ea
	}
	if dw&4 == 0 {
		goto Q
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	h1 = n7 - 4
	n8 = *(*int32)(unsafe.Add(a, uint32(h1)))
	h2 = n8 - 1
	*(*int32)(unsafe.Add(a, uint32(h1))) = h2
	if h2 != 0 {
		goto Q
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	h3 = n9 - 4
	if h3 == 25542640 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, h3)
	a = m.M
	b = m.StepsLeft
Q:
	dy = 0
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h4 = dy + 2
	oa = int32(*(*uint16)(unsafe.Add(a, uint32(dx+dy))))
	if oa != 0 {
		dy = h4
		goto eb
	}
	cd = (h4 - 2) >> 1
	if cd <= 1023 {
		goto ec
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cd
	h5 = 65512
ed:
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = dx
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(h5)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = cd + 1
	goto au
ea:
	if dw&4 == 0 {
		goto R
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	hY = n3 - 4
	n4 = *(*int32)(unsafe.Add(a, uint32(hY)))
	hZ = n4 - 1
	*(*int32)(unsafe.Add(a, uint32(hY))) = hZ
	if hZ != 0 {
		goto R
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	h0 = n5 - 4
	if h0 == 25542640 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, h0)
	a = m.M
	b = m.StepsLeft
R:
	n6 = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(n6)
	goto au
ec:
	h5 = cd<<5 | 8
	goto ed
bH:
	dA = *(*int32)(unsafe.Add(a, uint32(c+72)))
	if dA == 0 {
		goto ee
	}
	if dz&4 == 0 {
		goto S
	}
	of = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h9 = of - 4
	og = *(*int32)(unsafe.Add(a, uint32(h9)))
	ia = og - 1
	*(*int32)(unsafe.Add(a, uint32(h9))) = ia
	if ia != 0 {
		goto S
	}
	oh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ib = oh - 4
	if ib == 25542640 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, ib)
	a = m.M
	b = m.StepsLeft
S:
	dB = 0
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = dB + 2
	oi = int32(*(*uint16)(unsafe.Add(a, uint32(dA+dB))))
	if oi != 0 {
		dB = ic
		goto ef
	}
	ce = (ic - 2) >> 1
	if ce <= 1023 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ce
	id = 65512
eh:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = dA
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(id)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ce + 1
	goto av
ee:
	if dz&4 == 0 {
		goto T
	}
	ob = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h6 = ob - 4
	oc = *(*int32)(unsafe.Add(a, uint32(h6)))
	h7 = oc - 1
	*(*int32)(unsafe.Add(a, uint32(h6))) = h7
	if h7 != 0 {
		goto T
	}
	od = *(*int32)(unsafe.Add(a, uint32(e)+16))
	h8 = od - 4
	if h8 == 25542640 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, h8)
	a = m.M
	b = m.StepsLeft
T:
	oe = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(oe)
	goto av
eg:
	id = ce<<5 | 8
	goto eh
bI:
	dD = *(*int32)(unsafe.Add(a, uint32(c+68)))
	if dD == 0 {
		goto ei
	}
	if dC&4 == 0 {
		goto U
	}
	on = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ii = on - 4
	oo = *(*int32)(unsafe.Add(a, uint32(ii)))
	ij = oo - 1
	*(*int32)(unsafe.Add(a, uint32(ii))) = ij
	if ij != 0 {
		goto U
	}
	op = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ik = op - 4
	if ik == 25542640 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, ik)
	a = m.M
	b = m.StepsLeft
U:
	dE = 0
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = dE + 2
	oq = int32(*(*uint16)(unsafe.Add(a, uint32(dD+dE))))
	if oq != 0 {
		dE = il
		goto ej
	}
	cf = (il - 2) >> 1
	if cf <= 1023 {
		goto ek
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cf
	im = 65512
el:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = dD
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(im)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = cf + 1
	goto aw
ei:
	if dC&4 == 0 {
		goto V
	}
	oj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ie = oj - 4
	ok = *(*int32)(unsafe.Add(a, uint32(ie)))
	ig = ok - 1
	*(*int32)(unsafe.Add(a, uint32(ie))) = ig
	if ig != 0 {
		goto V
	}
	ol = *(*int32)(unsafe.Add(a, uint32(q)+16))
	ih = ol - 4
	if ih == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, ih)
	a = m.M
	b = m.StepsLeft
V:
	om = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+4)) = uint16(om)
	goto aw
ek:
	im = cf<<5 | 8
	goto el
bJ:
	dG = *(*int32)(unsafe.Add(a, uint32(c - -64)))
	if dG == 0 {
		goto em
	}
	if dF&4 == 0 {
		goto W
	}
	ov = *(*int32)(unsafe.Add(a, uint32(n)+16))
	iq = ov - 4
	ow = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = ow - 1
	*(*int32)(unsafe.Add(a, uint32(iq))) = ir
	if ir != 0 {
		goto W
	}
	ox = *(*int32)(unsafe.Add(a, uint32(n)+16))
	is = ox - 4
	if is == 25542640 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, is)
	a = m.M
	b = m.StepsLeft
W:
	dH = 0
en:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = dH + 2
	oy = int32(*(*uint16)(unsafe.Add(a, uint32(dG+dH))))
	if oy != 0 {
		dH = it
		goto en
	}
	cg = (it - 2) >> 1
	if cg <= 1023 {
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = cg
	iu = 65512
ep:
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = dG
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(iu)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = cg + 1
	goto ax
em:
	if dF&4 == 0 {
		goto X
	}
	or = *(*int32)(unsafe.Add(a, uint32(n)+16))
	in = or - 4
	os = *(*int32)(unsafe.Add(a, uint32(in)))
	io = os - 1
	*(*int32)(unsafe.Add(a, uint32(in))) = io
	if io != 0 {
		goto X
	}
	ot = *(*int32)(unsafe.Add(a, uint32(n)+16))
	ip = ot - 4
	if ip == 25542640 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, ip)
	a = m.M
	b = m.StepsLeft
X:
	ou = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(ou)
	goto ax
eo:
	iu = cg<<5 | 8
	goto ep
bK:
	dJ = *(*int32)(unsafe.Add(a, uint32(c+60)))
	if dJ == 0 {
		goto eq
	}
	if dI&4 == 0 {
		goto Y
	}
	oD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	iy = oD - 4
	oE = *(*int32)(unsafe.Add(a, uint32(iy)))
	iz = oE - 1
	*(*int32)(unsafe.Add(a, uint32(iy))) = iz
	if iz != 0 {
		goto Y
	}
	oF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	iA = oF - 4
	if iA == 25542640 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, iA)
	a = m.M
	b = m.StepsLeft
Y:
	dK = 0
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iB = dK + 2
	oG = int32(*(*uint16)(unsafe.Add(a, uint32(dJ+dK))))
	if oG != 0 {
		dK = iB
		goto er
	}
	ch = (iB - 2) >> 1
	if ch <= 1023 {
		goto es
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ch
	iC = 65512
et:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dJ
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(iC)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ch + 1
	goto ay
eq:
	if dI&4 == 0 {
		goto Z
	}
	oz = *(*int32)(unsafe.Add(a, uint32(f)+16))
	iv = oz - 4
	oA = *(*int32)(unsafe.Add(a, uint32(iv)))
	iw = oA - 1
	*(*int32)(unsafe.Add(a, uint32(iv))) = iw
	if iw != 0 {
		goto Z
	}
	oB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	ix = oB - 4
	if ix == 25542640 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1062(m, ix)
	a = m.M
	b = m.StepsLeft
Z:
	oC = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+4)) = uint16(oC)
	goto ay
es:
	iC = ch<<5 | 8
	goto et
bL:
	dM = *(*int32)(unsafe.Add(a, uint32(c+56)))
	if dM == 0 {
		goto eu
	}
	if dL&4 == 0 {
		goto aa
	}
	oL = *(*int32)(unsafe.Add(a, uint32(p)+16))
	iG = oL - 4
	oM = *(*int32)(unsafe.Add(a, uint32(iG)))
	iH = oM - 1
	*(*int32)(unsafe.Add(a, uint32(iG))) = iH
	if iH != 0 {
		goto aa
	}
	oN = *(*int32)(unsafe.Add(a, uint32(p)+16))
	iI = oN - 4
	if iI == 25542640 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, iI)
	a = m.M
	b = m.StepsLeft
aa:
	dN = 0
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = dN + 2
	oO = int32(*(*uint16)(unsafe.Add(a, uint32(dM+dN))))
	if oO != 0 {
		dN = iJ
		goto ev
	}
	ci = (iJ - 2) >> 1
	if ci <= 1023 {
		goto ew
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ci
	iK = 65512
ex:
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = dM
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(iK)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = ci + 1
	goto az
eu:
	if dL&4 == 0 {
		goto ab
	}
	oH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	iD = oH - 4
	oI = *(*int32)(unsafe.Add(a, uint32(iD)))
	iE = oI - 1
	*(*int32)(unsafe.Add(a, uint32(iD))) = iE
	if iE != 0 {
		goto ab
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(p)+16))
	iF = oJ - 4
	if iF == 25542640 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, iF)
	a = m.M
	b = m.StepsLeft
ab:
	oK = 2
	*(*uint16)(unsafe.Add(a, uint32(p)+4)) = uint16(oK)
	goto az
ew:
	iK = ci<<5 | 8
	goto ex
bM:
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+72)))
	if oP != 0 {
		goto o
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+12))
	m.StepsLeft = b - 1
	m.T0[oR].(func(*base.Module, int32, int32))(m, c+160, aC)
	a = m.M
	b = m.StepsLeft
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+164)))
	dO = base.I32_extend16_s(iL)
	t = c + 166
	dP = *(*int32)(unsafe.Add(a, uint32(c)+176))
	iM = iL & 2
	if iM != 0 {
		goto ey
	}
	cj = dP
ez:
	if cj == 0 {
		goto ac
	}
	oS = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if dO < 0 {
		goto eA
	}
	aD = dO >> 5
eB:
	iN = aD & (aD >> 31)
	iO = aD - iN
	if iO == 0 {
		goto ac
	}
	ck = cj + iN<<1
	dQ = iO
	iP = 10
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iQ = 1
	iR = iP - iQ
	if dQ == iQ {
		goto ad
	}
	oT = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	if oT&-1024 != 55296 {
		goto ad
	}
	oU = int32(*(*uint16)(unsafe.Add(a, uint32(ck)+2)))
	if oU&64512 != 56320 {
		goto ad
	}
	iS = -2
	iT = 4
eD:
	iU = dQ + iS
	if iU != 0 {
		ck = iT + ck
		dQ = iU
		iP = iR
		goto eC
	}
	if iR != 0 {
		goto ac
	}
	iV = 65535
	if aD == 0 {
		cm = iV
		goto ae
	}
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(cj))))
	if base.B2i32(aD == 1)|base.B2i32(cl&64512 != 55296) != 0 {
		cm = cl
		goto ae
	}
	if iM != 0 {
		goto eE
	}
	iW = dP + 2
eF:
	iX = int32(*(*uint16)(unsafe.Add(a, uint32(iW))))
	if iX&64512 != 56320 {
		cm = cl
		goto ae
	}
	cm = cl<<10 + iX - 56613888
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+572)) = cm
	dR = c + 160
	dS = 0
	oV = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(dR)+4)))
	iZ = base.I32_extend16_s(iY)
	if iZ < dS {
		goto eG
	}
	V = iZ >> 5
eH:
	if dS < V {
		goto eI
	}
	dT = V
eJ:
	oW = *(*int32)(unsafe.Add(a, uint32(dR)+16))
	if iY&2 != 0 {
		goto eK
	}
	ba = oW
eL:
	if V < 0 {
		goto eM
	}
	aE = dT
	i0 = 2
eN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V <= aE {
		u = aE
		goto af
	}
	i1 = 1
	bb = aE + i1
	oX = int32(*(*uint16)(unsafe.Add(a, uint32(ba+aE<<(uint(i1)%32)))))
	if oX&64512 != 55296 {
		cn = bb
		goto aR
	}
	if bb == V {
		cn = bb
		goto aR
	}
	oY = int32(*(*uint16)(unsafe.Add(a, uint32(ba+bb<<1))))
	if oY&64512 == 56320 {
		goto eO
	}
	i2 = bb
eP:
	cn = i2
aR:
	i3 = 1
	i4 = i0 - i3
	if i3 < i4 {
		aE = cn
		i0 = i4
		goto eN
	}
	u = cn
af:
	o0 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	dU = int32(*(*int16)(unsafe.Add(a, uint32(c)+164)))
	if dU < 0 {
		goto eQ
	}
	dV = dU >> 5
eR:
	if uint32(dV) <= uint32(u) {
		W = iV
		goto d
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if dU&2 != 0 {
		goto eS
	}
	dW = o1
eT:
	ja = dW + u<<1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(ja))))
	if I&63488 != 55296 {
		W = I
		goto d
	}
	if I&1024 == 0 {
		goto eU
	}
	if u <= 0 {
		W = I
		goto d
	}
	jd = int32(*(*uint16)(unsafe.Add(a, uint32(ja-2))))
	if jd&64512 != 55296 {
		W = I
		goto d
	}
	W = I + jd<<10 - 56613888
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+576)) = W
	je = 65535
	dX = c + 160
	o2 = *(*int32)(unsafe.Add(a, uint32(dX)+8))
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(dX)+4)))
	jg = base.I32_extend16_s(jf)
	if jg < 0 {
		goto eV
	}
	X = jg >> 5
eW:
	if u < X {
		goto eX
	}
	jh = X
eY:
	ji = 0
	if ji <= u {
		goto eZ
	}
	dY = ji
e0:
	o3 = *(*int32)(unsafe.Add(a, uint32(dX)+16))
	if jf&2 != 0 {
		goto e1
	}
	bd = o3
e2:
	if X < 0 {
		goto e3
	}
	aG = dY
	jj = 2
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if X <= aG {
		v = aG
		goto ag
	}
	jk = 1
	be = aG + jk
	o4 = int32(*(*uint16)(unsafe.Add(a, uint32(bd+aG<<(uint(jk)%32)))))
	if o4&64512 != 55296 {
		cp = be
		goto aS
	}
	if be == X {
		cp = be
		goto aS
	}
	o5 = int32(*(*uint16)(unsafe.Add(a, uint32(bd+be<<1))))
	if o5&64512 == 56320 {
		goto e5
	}
	jl = be
e6:
	cp = jl
aS:
	jm = 1
	jn = jj - jm
	if jm < jn {
		aG = cp
		jj = jn
		goto e4
	}
	v = cp
ag:
	o7 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	dZ = int32(*(*int16)(unsafe.Add(a, uint32(c)+164)))
	if dZ < 0 {
		goto e7
	}
	d0 = dZ >> 5
e8:
	if uint32(d0) <= uint32(v) {
		Y = je
		goto e
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if dZ&2 != 0 {
		goto e9
	}
	d1 = o8
fa:
	jt = d1 + v<<1
	J = int32(*(*uint16)(unsafe.Add(a, uint32(jt))))
	if J&63488 != 55296 {
		Y = J
		goto e
	}
	if J&1024 == 0 {
		goto fb
	}
	if v <= 0 {
		Y = J
		goto e
	}
	jw = int32(*(*uint16)(unsafe.Add(a, uint32(jt-2))))
	if jw&64512 != 55296 {
		Y = J
		goto e
	}
	Y = J + jw<<10 - 56613888
e:
	*(*int32)(unsafe.Add(a, uint32(l0)+580)) = Y
	d2 = c + 160
	o9 = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	jx = int32(*(*uint16)(unsafe.Add(a, uint32(d2)+4)))
	jy = base.I32_extend16_s(jx)
	if jy < 0 {
		goto fc
	}
	Z = jy >> 5
fd:
	if v < Z {
		goto fe
	}
	jz = Z
ff:
	jA = 0
	if jA <= v {
		goto fg
	}
	d3 = jA
fh:
	pa = *(*int32)(unsafe.Add(a, uint32(d2)+16))
	if jx&2 != 0 {
		goto fi
	}
	bg = pa
fj:
	if Z < 0 {
		goto fk
	}
	aI = d3
	jB = 2
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z <= aI {
		w = aI
		goto ah
	}
	jC = 1
	bh = aI + jC
	pb = int32(*(*uint16)(unsafe.Add(a, uint32(bg+aI<<(uint(jC)%32)))))
	if pb&64512 != 55296 {
		cr = bh
		goto aT
	}
	if bh == Z {
		cr = bh
		goto aT
	}
	pc = int32(*(*uint16)(unsafe.Add(a, uint32(bg+bh<<1))))
	if pc&64512 == 56320 {
		goto fm
	}
	jD = bh
fn:
	cr = jD
aT:
	jE = 1
	jF = jB - jE
	if jE < jF {
		aI = cr
		jB = jF
		goto fl
	}
	w = cr
ah:
	pe = *(*int32)(unsafe.Add(a, uint32(c)+168))
	d4 = int32(*(*int16)(unsafe.Add(a, uint32(c)+164)))
	if d4 < 0 {
		goto fo
	}
	d5 = d4 >> 5
fp:
	if uint32(d5) <= uint32(w) {
		aa = je
		goto f
	}
	pf = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if d4&2 != 0 {
		goto fq
	}
	d6 = pf
fr:
	jL = d6 + w<<1
	K = int32(*(*uint16)(unsafe.Add(a, uint32(jL))))
	if K&63488 != 55296 {
		aa = K
		goto f
	}
	if K&1024 == 0 {
		goto fs
	}
	if w <= 0 {
		aa = K
		goto f
	}
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(jL-2))))
	if jO&64512 != 55296 {
		aa = K
		goto f
	}
	aa = K + jO<<10 - 56613888
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+584)) = aa
	jP = 65535
	d7 = c + 160
	pg = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(d7)+4)))
	jR = base.I32_extend16_s(jQ)
	if jR < 0 {
		goto ft
	}
	ab = jR >> 5
fu:
	if w < ab {
		goto fv
	}
	jS = ab
fw:
	jT = 0
	if jT <= w {
		goto fx
	}
	d8 = jT
fy:
	ph = *(*int32)(unsafe.Add(a, uint32(d7)+16))
	if jQ&2 != 0 {
		goto fz
	}
	bj = ph
fA:
	if ab < 0 {
		goto fB
	}
	aK = d8
	jU = 2
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab <= aK {
		x = aK
		goto ai
	}
	jV = 1
	bk = aK + jV
	pi = int32(*(*uint16)(unsafe.Add(a, uint32(bj+aK<<(uint(jV)%32)))))
	if pi&64512 != 55296 {
		ct = bk
		goto aU
	}
	if bk == ab {
		ct = bk
		goto aU
	}
	pj = int32(*(*uint16)(unsafe.Add(a, uint32(bj+bk<<1))))
	if pj&64512 == 56320 {
		goto fD
	}
	jW = bk
fE:
	ct = jW
aU:
	jX = 1
	jY = jU - jX
	if jX < jY {
		aK = ct
		jU = jY
		goto fC
	}
	x = ct
ai:
	pl = *(*int32)(unsafe.Add(a, uint32(c)+168))
	d9 = int32(*(*int16)(unsafe.Add(a, uint32(c)+164)))
	if d9 < 0 {
		goto fF
	}
	ea = d9 >> 5
fG:
	if uint32(ea) <= uint32(x) {
		ac = jP
		goto g
	}
	pm = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if d9&2 != 0 {
		goto fH
	}
	eb = pm
fI:
	j4 = eb + x<<1
	L = int32(*(*uint16)(unsafe.Add(a, uint32(j4))))
	if L&63488 != 55296 {
		ac = L
		goto g
	}
	if L&1024 == 0 {
		goto fJ
	}
	if x <= 0 {
		ac = L
		goto g
	}
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(j4-2))))
	if j7&64512 != 55296 {
		ac = L
		goto g
	}
	ac = L + j7<<10 - 56613888
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+588)) = ac
	ec = c + 160
	pn = *(*int32)(unsafe.Add(a, uint32(ec)+8))
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(ec)+4)))
	j9 = base.I32_extend16_s(j8)
	if j9 < 0 {
		goto fK
	}
	ad = j9 >> 5
fL:
	if x < ad {
		goto fM
	}
	ka = ad
fN:
	kb = 0
	if kb <= x {
		goto fO
	}
	ed = kb
fP:
	po = *(*int32)(unsafe.Add(a, uint32(ec)+16))
	if j8&2 != 0 {
		goto fQ
	}
	bm = po
fR:
	if ad < 0 {
		goto fS
	}
	aM = ed
	kc = 2
fT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad <= aM {
		y = aM
		goto aj
	}
	kd = 1
	bn = aM + kd
	pp = int32(*(*uint16)(unsafe.Add(a, uint32(bm+aM<<(uint(kd)%32)))))
	if pp&64512 != 55296 {
		cv = bn
		goto aV
	}
	if bn == ad {
		cv = bn
		goto aV
	}
	pq = int32(*(*uint16)(unsafe.Add(a, uint32(bm+bn<<1))))
	if pq&64512 == 56320 {
		goto fU
	}
	ke = bn
fV:
	cv = ke
aV:
	kf = 1
	kg = kc - kf
	if kf < kg {
		aM = cv
		kc = kg
		goto fT
	}
	y = cv
aj:
	ps = *(*int32)(unsafe.Add(a, uint32(c)+168))
	ee = int32(*(*int16)(unsafe.Add(a, uint32(c)+164)))
	if ee < 0 {
		goto fW
	}
	ef = ee >> 5
fX:
	if uint32(ef) <= uint32(y) {
		ae = jP
		goto h
	}
	pt = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if ee&2 != 0 {
		goto fY
	}
	eg = pt
fZ:
	km = eg + y<<1
	N = int32(*(*uint16)(unsafe.Add(a, uint32(km))))
	if N&63488 != 55296 {
		ae = N
		goto h
	}
	if N&1024 == 0 {
		goto f0
	}
	if y <= 0 {
		ae = N
		goto h
	}
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(km-2))))
	if kp&64512 != 55296 {
		ae = N
		goto h
	}
	ae = N + kp<<10 - 56613888
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+592)) = ae
	kq = 65535
	eh = c + 160
	pu = *(*int32)(unsafe.Add(a, uint32(eh)+8))
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(eh)+4)))
	ks = base.I32_extend16_s(kr)
	if ks < 0 {
		goto f1
	}
	af = ks >> 5
f2:
	if y < af {
		goto f3
	}
	kt = af
f4:
	ku = 0
	if ku <= y {
		goto f5
	}
	ei = ku
f6:
	pv = *(*int32)(unsafe.Add(a, uint32(eh)+16))
	if kr&2 != 0 {
		goto f7
	}
	bp = pv
f8:
	if af < 0 {
		goto f9
	}
	aO = ei
	kv = 2
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if af <= aO {
		z = aO
		goto ak
	}
	kw = 1
	bq = aO + kw
	pw = int32(*(*uint16)(unsafe.Add(a, uint32(bp+aO<<(uint(kw)%32)))))
	if pw&64512 != 55296 {
		cx = bq
		goto aW
	}
	if bq == af {
		cx = bq
		goto aW
	}
	px = int32(*(*uint16)(unsafe.Add(a, uint32(bp+bq<<1))))
	if px&64512 == 56320 {
		goto gb
	}
	kx = bq
gc:
	cx = kx
aW:
	ky = 1
	kz = kv - ky
	if ky < kz {
		aO = cx
		kv = kz
		goto ga
	}
	z = cx
ak:
	pz = *(*int32)(unsafe.Add(a, uint32(c)+168))
	ej = int32(*(*int16)(unsafe.Add(a, uint32(c)+164)))
	if ej < 0 {
		goto gd
	}
	ek = ej >> 5
ge:
	if uint32(ek) <= uint32(z) {
		ag = kq
		goto i
	}
	pA = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if ej&2 != 0 {
		goto gf
	}
	el = pA
gg:
	kF = el + z<<1
	O = int32(*(*uint16)(unsafe.Add(a, uint32(kF))))
	if O&63488 != 55296 {
		ag = O
		goto i
	}
	if O&1024 == 0 {
		goto gh
	}
	if z <= 0 {
		ag = O
		goto i
	}
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(kF-2))))
	if kI&64512 != 55296 {
		ag = O
		goto i
	}
	ag = O + kI<<10 - 56613888
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+596)) = ag
	em = c + 160
	pB = *(*int32)(unsafe.Add(a, uint32(em)+8))
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(em)+4)))
	kK = base.I32_extend16_s(kJ)
	if kK < 0 {
		goto gi
	}
	ah = kK >> 5
gj:
	if z < ah {
		goto gk
	}
	kL = ah
gl:
	kM = 0
	if kM <= z {
		goto gm
	}
	en = kM
gn:
	pC = *(*int32)(unsafe.Add(a, uint32(em)+16))
	if kJ&2 != 0 {
		goto gp
	}
	bs = pC
gq:
	if ah < 0 {
		goto gr
	}
	aQ = en
	kN = 2
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah <= aQ {
		A = aQ
		goto al
	}
	kO = 1
	bt = aQ + kO
	pD = int32(*(*uint16)(unsafe.Add(a, uint32(bs+aQ<<(uint(kO)%32)))))
	if pD&64512 != 55296 {
		cz = bt
		goto aX
	}
	if bt == ah {
		cz = bt
		goto aX
	}
	pE = int32(*(*uint16)(unsafe.Add(a, uint32(bs+bt<<1))))
	if pE&64512 == 56320 {
		goto gt
	}
	kP = bt
gu:
	cz = kP
aX:
	kQ = 1
	kR = kN - kQ
	if kQ < kR {
		aQ = cz
		kN = kR
		goto gs
	}
	A = cz
al:
	pG = *(*int32)(unsafe.Add(a, uint32(c)+168))
	eo = int32(*(*int16)(unsafe.Add(a, uint32(c)+164)))
	if eo < 0 {
		goto gv
	}
	ep = eo >> 5
gw:
	if uint32(ep) <= uint32(A) {
		ai = kq
		goto j
	}
	pH = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if eo&2 != 0 {
		goto gx
	}
	eq = pH
gy:
	kX = eq + A<<1
	P = int32(*(*uint16)(unsafe.Add(a, uint32(kX))))
	if P&63488 != 55296 {
		ai = P
		goto j
	}
	if P&1024 == 0 {
		goto gz
	}
	if A <= 0 {
		ai = P
		goto j
	}
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(kX-2))))
	if k0&64512 != 55296 {
		ai = P
		goto j
	}
	ai = P + k0<<10 - 56613888
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+600)) = ai
	k1 = 65535
	er = c + 160
	pI = *(*int32)(unsafe.Add(a, uint32(er)+8))
	k2 = int32(*(*uint16)(unsafe.Add(a, uint32(er)+4)))
	k3 = base.I32_extend16_s(k2)
	if k3 < 0 {
		goto gA
	}
	aj = k3 >> 5
gB:
	if A < aj {
		goto gC
	}
	k4 = aj
gD:
	k5 = 0
	if k5 <= A {
		goto gE
	}
	es = k5
gF:
	pJ = *(*int32)(unsafe.Add(a, uint32(er)+16))
	if k2&2 != 0 {
		goto gG
	}
	bv = pJ
gH:
	if aj < 0 {
		goto gI
	}
	aS = es
	k6 = 2
gJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aj <= aS {
		B = aS
		goto am
	}
	k7 = 1
	bw = aS + k7
	pK = int32(*(*uint16)(unsafe.Add(a, uint32(bv+aS<<(uint(k7)%32)))))
	if pK&64512 != 55296 {
		cB = bw
		goto aY
	}
	if bw == aj {
		cB = bw
		goto aY
	}
	pL = int32(*(*uint16)(unsafe.Add(a, uint32(bv+bw<<1))))
	if pL&64512 == 56320 {
		goto gK
	}
	k8 = bw
gL:
	cB = k8
aY:
	k9 = 1
	la = k6 - k9
	if k9 < la {
		aS = cB
		k6 = la
		goto gJ
	}
	B = cB
am:
	pN = *(*int32)(unsafe.Add(a, uint32(c)+168))
	et = int32(*(*int16)(unsafe.Add(a, uint32(c)+164)))
	if et < 0 {
		goto gM
	}
	eu = et >> 5
gN:
	if uint32(eu) <= uint32(B) {
		ak = k1
		goto k
	}
	pO = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if et&2 != 0 {
		goto gO
	}
	ev = pO
gP:
	lg = ev + B<<1
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(lg))))
	if Q&63488 != 55296 {
		ak = Q
		goto k
	}
	if Q&1024 == 0 {
		goto gQ
	}
	if B <= 0 {
		ak = Q
		goto k
	}
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(lg-2))))
	if lj&64512 != 55296 {
		ak = Q
		goto k
	}
	ak = Q + lj<<10 - 56613888
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+604)) = ak
	ew = c + 160
	pP = *(*int32)(unsafe.Add(a, uint32(ew)+8))
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(ew)+4)))
	ll = base.I32_extend16_s(lk)
	if ll < 0 {
		goto gR
	}
	al = ll >> 5
gS:
	if B < al {
		goto gT
	}
	lm = al
gU:
	ln = 0
	if ln <= B {
		goto gV
	}
	ex = ln
gW:
	pQ = *(*int32)(unsafe.Add(a, uint32(ew)+16))
	if lk&2 != 0 {
		goto gX
	}
	by = pQ
gY:
	if al < 0 {
		goto gZ
	}
	aU = ex
	lo = 2
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if al <= aU {
		C = aU
		goto an
	}
	lp = 1
	bz = aU + lp
	pR = int32(*(*uint16)(unsafe.Add(a, uint32(by+aU<<(uint(lp)%32)))))
	if pR&64512 != 55296 {
		cD = bz
		goto aZ
	}
	if bz == al {
		cD = bz
		goto aZ
	}
	pS = int32(*(*uint16)(unsafe.Add(a, uint32(by+bz<<1))))
	if pS&64512 == 56320 {
		goto g1
	}
	lq = bz
g2:
	cD = lq
aZ:
	lr = 1
	ls = lo - lr
	if lr < ls {
		aU = cD
		lo = ls
		goto g0
	}
	C = cD
an:
	pU = *(*int32)(unsafe.Add(a, uint32(c)+168))
	ey = int32(*(*int16)(unsafe.Add(a, uint32(c)+164)))
	if ey < 0 {
		goto g3
	}
	ez = ey >> 5
g4:
	if uint32(ez) <= uint32(C) {
		am = k1
		goto l
	}
	pV = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if ey&2 != 0 {
		goto g5
	}
	eA = pV
g6:
	ly = eA + C<<1
	R = int32(*(*uint16)(unsafe.Add(a, uint32(ly))))
	if R&63488 != 55296 {
		am = R
		goto l
	}
	if R&1024 == 0 {
		goto g7
	}
	if C <= 0 {
		am = R
		goto l
	}
	lB = int32(*(*uint16)(unsafe.Add(a, uint32(ly-2))))
	if lB&64512 != 55296 {
		am = R
		goto l
	}
	am = R + lB<<10 - 56613888
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+608)) = am
	eB = c + 160
	pW = *(*int32)(unsafe.Add(a, uint32(eB)+8))
	lC = int32(*(*uint16)(unsafe.Add(a, uint32(eB)+4)))
	lD = base.I32_extend16_s(lC)
	if lD < 0 {
		goto g8
	}
	an = lD >> 5
g9:
	if C < an {
		goto ha
	}
	lE = an
hb:
	lF = 0
	if lF <= C {
		goto hc
	}
	eC = lF
hd:
	pX = *(*int32)(unsafe.Add(a, uint32(eB)+16))
	if lC&2 != 0 {
		goto he
	}
	bB = pX
hf:
	if an < 0 {
		goto hg
	}
	bC = eC
	lG = 2
hh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if an <= bC {
		goto ao
	}
	lH = 1
	bD = bC + lH
	pY = int32(*(*uint16)(unsafe.Add(a, uint32(bB+bC<<(uint(lH)%32)))))
	if pY&64512 != 55296 {
		eD = bD
		goto a0
	}
	if bD == an {
		eD = bD
		goto a0
	}
	pZ = int32(*(*uint16)(unsafe.Add(a, uint32(bB+bD<<1))))
	if pZ&64512 == 56320 {
		goto hi
	}
	lI = bD
hj:
	eD = lI
a0:
	lJ = 1
	lK = lG - lJ
	if lJ < lK {
		bC = eD
		lG = lK
		goto hh
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25837860
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if p1&4 == 0 {
		goto t
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	lQ = p2 - 4
	p3 = *(*int32)(unsafe.Add(a, uint32(lQ)))
	lR = p3 - 1
	*(*int32)(unsafe.Add(a, uint32(lQ))) = lR
	if lR != 0 {
		goto t
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	lS = p4 - 4
	if lS == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, lS)
	a = m.M
	b = m.StepsLeft
t:
	p7 = *(*int32)(unsafe.Add(a, uint32(aC)))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+4))
	m.StepsLeft = b - 1
	m.T0[p8].(func(*base.Module, int32))(m, aC)
	a = m.M
	b = m.StepsLeft
	goto v
o:
	qa = *(*int64)(unsafe.Add(a, _consts[162]))
	*(*int64)(unsafe.Add(a, uint32(l0)+604)) = qa
	qb = *(*int64)(unsafe.Add(a, _consts[163]))
	*(*int64)(unsafe.Add(a, uint32(l0)+596)) = qb
	qc = *(*int64)(unsafe.Add(a, _consts[164]))
	*(*int64)(unsafe.Add(a, uint32(l0)+588)) = qc
	qd = *(*int64)(unsafe.Add(a, _consts[165]))
	*(*int64)(unsafe.Add(a, uint32(l0)+580)) = qd
	qe = *(*int64)(unsafe.Add(a, _consts[166]))
	*(*int64)(unsafe.Add(a, uint32(l0)+572)) = qe
	goto t
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25837860
	if dO&4 == 0 {
		goto o
	}
	lT = dP - 4
	p5 = *(*int32)(unsafe.Add(a, uint32(lT)))
	lU = p5 - 1
	*(*int32)(unsafe.Add(a, uint32(lT))) = lU
	if lU != 0 {
		goto o
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	lV = p6 - 4
	if lV == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, lV)
	a = m.M
	b = m.StepsLeft
	goto o
ey:
	cj = t
	goto ez
eA:
	aD = oS
	goto eB
ad:
	iS = -1
	iT = 2
	goto eD
eE:
	iW = c + 168
	goto eF
eG:
	V = oV
	goto eH
eI:
	dT = dS
	goto eJ
eK:
	ba = c + 166
	goto eL
eM:
	aF = dT
	i5 = 2
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i6 = int32(*(*uint16)(unsafe.Add(a, uint32(ba+aF<<1))))
	if base.B2i32(i6 == 0)&base.B2i32(V <= aF) != 0 {
		u = aF
		goto af
	}
	bc = aF + 1
	if i6&64512 != 55296 {
		co = bc
		goto a1
	}
	if bc == V {
		co = bc
		goto a1
	}
	oZ = int32(*(*uint16)(unsafe.Add(a, uint32(ba+bc<<1))))
	if oZ&64512 == 56320 {
		goto hl
	}
	i7 = bc
hm:
	co = i7
a1:
	i8 = 1
	i9 = i5 - i8
	if i8 < i9 {
		aF = co
		i5 = i9
		goto hk
	}
	u = co
	goto af
eO:
	i2 = aE + 2
	goto eP
hl:
	i7 = aF + 2
	goto hm
eQ:
	dV = o0
	goto eR
eS:
	dW = t
	goto eT
eU:
	jb = u + 1
	if dV == jb {
		W = I
		goto d
	}
	jc = int32(*(*uint16)(unsafe.Add(a, uint32(dW+jb<<1))))
	if jc&64512 != 56320 {
		W = I
		goto d
	}
	W = I<<10 + jc - 56613888
	goto d
eV:
	X = o2
	goto eW
eX:
	jh = u
	goto eY
eZ:
	dY = jh
	goto e0
e1:
	bd = c + 166
	goto e2
e3:
	aH = dY
	jo = 2
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(bd+aH<<1))))
	if base.B2i32(jp == 0)&base.B2i32(X <= aH) != 0 {
		v = aH
		goto ag
	}
	bf = aH + 1
	if jp&64512 != 55296 {
		cq = bf
		goto a2
	}
	if bf == X {
		cq = bf
		goto a2
	}
	o6 = int32(*(*uint16)(unsafe.Add(a, uint32(bd+bf<<1))))
	if o6&64512 == 56320 {
		goto ho
	}
	jq = bf
hp:
	cq = jq
a2:
	jr = 1
	js = jo - jr
	if jr < js {
		aH = cq
		jo = js
		goto hn
	}
	v = cq
	goto ag
e5:
	jl = aG + 2
	goto e6
ho:
	jq = aH + 2
	goto hp
e7:
	d0 = o7
	goto e8
e9:
	d1 = t
	goto fa
fb:
	ju = v + 1
	if d0 == ju {
		Y = J
		goto e
	}
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(d1+ju<<1))))
	if jv&64512 != 56320 {
		Y = J
		goto e
	}
	Y = J<<10 + jv - 56613888
	goto e
fc:
	Z = o9
	goto fd
fe:
	jz = v
	goto ff
fg:
	d3 = jz
	goto fh
fi:
	bg = c + 166
	goto fj
fk:
	aJ = d3
	jG = 2
hq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(bg+aJ<<1))))
	if base.B2i32(jH == 0)&base.B2i32(Z <= aJ) != 0 {
		w = aJ
		goto ah
	}
	bi = aJ + 1
	if jH&64512 != 55296 {
		cs = bi
		goto a3
	}
	if bi == Z {
		cs = bi
		goto a3
	}
	pd = int32(*(*uint16)(unsafe.Add(a, uint32(bg+bi<<1))))
	if pd&64512 == 56320 {
		goto hr
	}
	jI = bi
hs:
	cs = jI
a3:
	jJ = 1
	jK = jG - jJ
	if jJ < jK {
		aJ = cs
		jG = jK
		goto hq
	}
	w = cs
	goto ah
fm:
	jD = aI + 2
	goto fn
hr:
	jI = aJ + 2
	goto hs
fo:
	d5 = pe
	goto fp
fq:
	d6 = t
	goto fr
fs:
	jM = w + 1
	if d5 == jM {
		aa = K
		goto f
	}
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(d6+jM<<1))))
	if jN&64512 != 56320 {
		aa = K
		goto f
	}
	aa = K<<10 + jN - 56613888
	goto f
ft:
	ab = pg
	goto fu
fv:
	jS = w
	goto fw
fx:
	d8 = jS
	goto fy
fz:
	bj = c + 166
	goto fA
fB:
	aL = d8
	jZ = 2
ht:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(bj+aL<<1))))
	if base.B2i32(j0 == 0)&base.B2i32(ab <= aL) != 0 {
		x = aL
		goto ai
	}
	bl = aL + 1
	if j0&64512 != 55296 {
		cu = bl
		goto a4
	}
	if bl == ab {
		cu = bl
		goto a4
	}
	pk = int32(*(*uint16)(unsafe.Add(a, uint32(bj+bl<<1))))
	if pk&64512 == 56320 {
		goto hu
	}
	j1 = bl
hv:
	cu = j1
a4:
	j2 = 1
	j3 = jZ - j2
	if j2 < j3 {
		aL = cu
		jZ = j3
		goto ht
	}
	x = cu
	goto ai
fD:
	jW = aK + 2
	goto fE
hu:
	j1 = aL + 2
	goto hv
fF:
	ea = pl
	goto fG
fH:
	eb = t
	goto fI
fJ:
	j5 = x + 1
	if ea == j5 {
		ac = L
		goto g
	}
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(eb+j5<<1))))
	if j6&64512 != 56320 {
		ac = L
		goto g
	}
	ac = L<<10 + j6 - 56613888
	goto g
fK:
	ad = pn
	goto fL
fM:
	ka = x
	goto fN
fO:
	ed = ka
	goto fP
fQ:
	bm = c + 166
	goto fR
fS:
	aN = ed
	kh = 2
hw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(bm+aN<<1))))
	if base.B2i32(ki == 0)&base.B2i32(ad <= aN) != 0 {
		y = aN
		goto aj
	}
	bo = aN + 1
	if ki&64512 != 55296 {
		cw = bo
		goto a5
	}
	if bo == ad {
		cw = bo
		goto a5
	}
	pr = int32(*(*uint16)(unsafe.Add(a, uint32(bm+bo<<1))))
	if pr&64512 == 56320 {
		goto hx
	}
	kj = bo
hy:
	cw = kj
a5:
	kk = 1
	kl = kh - kk
	if kk < kl {
		aN = cw
		kh = kl
		goto hw
	}
	y = cw
	goto aj
fU:
	ke = aM + 2
	goto fV
hx:
	kj = aN + 2
	goto hy
fW:
	ef = ps
	goto fX
fY:
	eg = t
	goto fZ
f0:
	kn = y + 1
	if ef == kn {
		ae = N
		goto h
	}
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(eg+kn<<1))))
	if ko&64512 != 56320 {
		ae = N
		goto h
	}
	ae = N<<10 + ko - 56613888
	goto h
f1:
	af = pu
	goto f2
f3:
	kt = y
	goto f4
f5:
	ei = kt
	goto f6
f7:
	bp = c + 166
	goto f8
f9:
	aP = ei
	kA = 2
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(bp+aP<<1))))
	if base.B2i32(kB == 0)&base.B2i32(af <= aP) != 0 {
		z = aP
		goto ak
	}
	br = aP + 1
	if kB&64512 != 55296 {
		cy = br
		goto a6
	}
	if br == af {
		cy = br
		goto a6
	}
	py = int32(*(*uint16)(unsafe.Add(a, uint32(bp+br<<1))))
	if py&64512 == 56320 {
		goto hA
	}
	kC = br
hB:
	cy = kC
a6:
	kD = 1
	kE = kA - kD
	if kD < kE {
		aP = cy
		kA = kE
		goto hz
	}
	z = cy
	goto ak
gb:
	kx = aO + 2
	goto gc
hA:
	kC = aP + 2
	goto hB
gd:
	ek = pz
	goto ge
gf:
	el = t
	goto gg
gh:
	kG = z + 1
	if ek == kG {
		ag = O
		goto i
	}
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(el+kG<<1))))
	if kH&64512 != 56320 {
		ag = O
		goto i
	}
	ag = O<<10 + kH - 56613888
	goto i
gi:
	ah = pB
	goto gj
gk:
	kL = z
	goto gl
gm:
	en = kL
	goto gn
gp:
	bs = c + 166
	goto gq
gr:
	aR = en
	kS = 2
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = int32(*(*uint16)(unsafe.Add(a, uint32(bs+aR<<1))))
	if base.B2i32(kT == 0)&base.B2i32(ah <= aR) != 0 {
		A = aR
		goto al
	}
	bu = aR + 1
	if kT&64512 != 55296 {
		cA = bu
		goto a7
	}
	if bu == ah {
		cA = bu
		goto a7
	}
	pF = int32(*(*uint16)(unsafe.Add(a, uint32(bs+bu<<1))))
	if pF&64512 == 56320 {
		goto hD
	}
	kU = bu
hE:
	cA = kU
a7:
	kV = 1
	kW = kS - kV
	if kV < kW {
		aR = cA
		kS = kW
		goto hC
	}
	A = cA
	goto al
gt:
	kP = aQ + 2
	goto gu
hD:
	kU = aR + 2
	goto hE
gv:
	ep = pG
	goto gw
gx:
	eq = t
	goto gy
gz:
	kY = A + 1
	if ep == kY {
		ai = P
		goto j
	}
	kZ = int32(*(*uint16)(unsafe.Add(a, uint32(eq+kY<<1))))
	if kZ&64512 != 56320 {
		ai = P
		goto j
	}
	ai = P<<10 + kZ - 56613888
	goto j
gA:
	aj = pI
	goto gB
gC:
	k4 = A
	goto gD
gE:
	es = k4
	goto gF
gG:
	bv = c + 166
	goto gH
gI:
	aT = es
	lb = 2
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(bv+aT<<1))))
	if base.B2i32(lc == 0)&base.B2i32(aj <= aT) != 0 {
		B = aT
		goto am
	}
	bx = aT + 1
	if lc&64512 != 55296 {
		cC = bx
		goto a8
	}
	if bx == aj {
		cC = bx
		goto a8
	}
	pM = int32(*(*uint16)(unsafe.Add(a, uint32(bv+bx<<1))))
	if pM&64512 == 56320 {
		goto hG
	}
	ld = bx
hH:
	cC = ld
a8:
	le = 1
	lf = lb - le
	if le < lf {
		aT = cC
		lb = lf
		goto hF
	}
	B = cC
	goto am
gK:
	k8 = aS + 2
	goto gL
hG:
	ld = aT + 2
	goto hH
gM:
	eu = pN
	goto gN
gO:
	ev = t
	goto gP
gQ:
	lh = B + 1
	if eu == lh {
		ak = Q
		goto k
	}
	li = int32(*(*uint16)(unsafe.Add(a, uint32(ev+lh<<1))))
	if li&64512 != 56320 {
		ak = Q
		goto k
	}
	ak = Q<<10 + li - 56613888
	goto k
gR:
	al = pP
	goto gS
gT:
	lm = B
	goto gU
gV:
	ex = lm
	goto gW
gX:
	by = c + 166
	goto gY
gZ:
	aV = ex
	lt = 2
hI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(by+aV<<1))))
	if base.B2i32(lu == 0)&base.B2i32(al <= aV) != 0 {
		C = aV
		goto an
	}
	bA = aV + 1
	if lu&64512 != 55296 {
		cE = bA
		goto a9
	}
	if bA == al {
		cE = bA
		goto a9
	}
	pT = int32(*(*uint16)(unsafe.Add(a, uint32(by+bA<<1))))
	if pT&64512 == 56320 {
		goto hJ
	}
	lv = bA
hK:
	cE = lv
a9:
	lw = 1
	lx = lt - lw
	if lw < lx {
		aV = cE
		lt = lx
		goto hI
	}
	C = cE
	goto an
g1:
	lq = aU + 2
	goto g2
hJ:
	lv = aV + 2
	goto hK
g3:
	ez = pU
	goto g4
g5:
	eA = t
	goto g6
g7:
	lz = C + 1
	if lz == ez {
		am = R
		goto l
	}
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(eA+lz<<1))))
	if lA&64512 != 56320 {
		am = R
		goto l
	}
	am = R<<10 + lA - 56613888
	goto l
g8:
	an = pW
	goto g9
ha:
	lE = C
	goto hb
hc:
	eC = lE
	goto hd
he:
	bB = c + 166
	goto hf
hg:
	bE = eC
	lL = 2
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lM = int32(*(*uint16)(unsafe.Add(a, uint32(bB+bE<<1))))
	if base.B2i32(lM == 0)&base.B2i32(an <= bE) != 0 {
		goto ao
	}
	bF = bE + 1
	if lM&64512 != 55296 {
		eE = bF
		goto ba
	}
	if bF == an {
		eE = bF
		goto ba
	}
	p0 = int32(*(*uint16)(unsafe.Add(a, uint32(bB+bF<<1))))
	if p0&64512 == 56320 {
		goto hM
	}
	lN = bF
hN:
	eE = lN
ba:
	lO = 1
	lP = lL - lO
	if lO < lP {
		bE = eE
		lL = lP
		goto hL
	}
	goto ao
hi:
	lI = bC + 2
	goto hj
hM:
	lN = bE + 2
	goto hN
}
