//go:build !arm64 && !amd64

package p47

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p46"
	"sync/atomic"
	"unsafe"
)

func Fn110(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aO, fd, j, b8, K, b9, fe, f, al, ff, ca, fg, cb, fh, fi, fj int32
	var fk, aP, fl, fm, fn, fo, fp, fq, cc, am, fr, an, fs, cd, ft, ao int32
	var ce, cf, fu, c, cg, ch, fv, ci, z, fw, fx, I, cj, V, ck, fy int32
	var fz, fA, cl, fB, cm, fC, fD, ap, fE, cn, co, aq, ar, aQ, cp, fF int32
	var fG, cq, fH, fI, fJ, fK, cr, fL, fM, A, fN, fO, fP, fQ, fR, aR int32
	var fS, e, fT, cs, fU, ct, aS, fV, fW, fX, fY, fZ, f0, f1, as, aT int32
	var at, aU, W, aV, cu, f2, aW, L, au, f3, aX, f4, f5, f6, f7, f8 int32
	var f9, ga, gb, gc, cv, gd, aY, ge, cw, aZ, cx, cy, gf, gg, s, a0 int32
	var cz, cA, gh, p, cB, B, C, cC, cD, cE, gi, gj, cF, a1, gk, gl int32
	var gm, cG, cH, cI, cJ, gn, cK, gp, gq, gr, av, gs, gt, gu, cL, cM int32
	var X, D, cN, gv, t, gw, gx, gy, gz, cO, cP, gA, cQ, cR, a2, u int32
	var gB, gC, a3, gD, gE, gF, cS, cT, gG, a4, gH, gI, gJ, cU, aw, gK int32
	var cV, a5, cW, a6, cX, a7, cY, gL, cZ, c0, c1, c2, q, gM, E, gN int32
	var gO, gP, gQ, gR, gS, gT, c3, gU, gV, gW, gX, gY, a8, gZ, g0, a9 int32
	var c4, g1, ba, N, ax, g2, bb, g3, g4, g5, g6, g7, g8, g9, ha, hb int32
	var c5, hc, bc, hd, he, c6, c7, c8, bd, ay, hf, c9, da, az, hg, hh int32
	var Y, be, db, hi, bf, O, aA, hj, bg, hk, hl, hm, hn, ho, hp, hq int32
	var hr, hs, dc, ht, bh, aB, dd, hu, de, hv, v, df, hw, dg, hx, dh int32
	var d, di, hy, hz, bi, dj, dk, bj, bk, P, Q, Z, hA, J, aC, hB int32
	var dl, dm, bl, hC, dn, do, hD, dp, dq, bm, hE, dr, ds, bn, aD, dt int32
	var bo, du, bp, hF, hG, aa, ab, dv, dw, hH, R, hI, hJ, hK, dx, hL int32
	var dy, dz, bq, dA, dB, dC, hM, hN, hO, hP, dD, dE, hQ, dF, hR, hS int32
	var ac, hT, hU, hV, hW, hX, hY, dG, hZ, dH, dI, r, dJ, h, dK, ad int32
	var h0, h1, dL, br, dM, bs, dN, dO, h2, h3, h4, h5, h6, h7, dP, h8 int32
	var h9, w, dQ, ia, ib, ic, id, ie, bt, dR, ig, ih, ii, bu, ij, ik int32
	var il, im, in, aE, k, dS, io, ip, iq, bv, dT, dU, ir, is, it, iu int32
	var iv, ae, iw, ix, iy, F, bw, iz, dV, iA, dW, bx, af, S, G, iB int32
	var iC, iD, dX, iE, by, ag, aF, iF, bz, iG, iH, iI, iJ, iK, iL, iM int32
	var iN, iO, iP, i, dY, T, dZ, iQ, iR, d0, bA, bB, bC, d1, iS, iT int32
	var iU, iV, iW, d2, iX, aG, d3, l, d4, aH, iY, iZ, d5, bD, d6, d7 int32
	var d8, i0, i1, i2, i3, i4, i5, i6, d9, ea, i7, i8, i9, eb, ja, jb int32
	var ec, ed, ee, ef, bE, bF, x, bG, bH, bI, bJ, bK, bL, jc, jd, bM int32
	var eg, je, bN, U, aI, jf, bO, jg, jh, ji, jj, jk, jl, jm, jn, jo int32
	var eh, jp, bP, bQ, bR, o, bS, bT, bU, n, bV, bW, jq, jr, js, jt int32
	var ju, bX, ei, jv, bY, ej, ek, jw, el, em, en, bZ, eo, ep, jx, aJ int32
	var eq, jy, b0, er, es, et, b1, eu, ev, jz, aK, ew, jA, b2, ex, ey int32
	var ez, eA, ah, b3, eB, eC, eD, ai, jB, jC, eE, aL, eF, eG, jD, eH int32
	var b4, eI, eJ, eK, eL, eM, eN, eO, eP, eQ, jE, H, aj, g, eR, b5 int32
	var eS, eT, aM, jF, aN, jG, eU, jH, eV, b6, eW, eX, eY, jI, jJ, jK int32
	var jL, jM, eZ, y, jN, jO, jP, jQ, jR, jS, e0, e1, e2, jT, jU, e3 int32
	var e4, e5, e6, jV, jW, e7, e8 int32
	var ak, e9, jX, fa, jY, fb, fc, b7, jZ int64
	_, _, _, _, _, _, _, _, _, _ = fs, gw, gx, gy, gK, gU, gZ, h9, ij, jG
	aO = 0
	fd = m.G0
	j = fd - 112
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+108)) = l0
	if l3 == 2 {
		goto L
	}
	b8 = 12
M:
	K = l2 + b8
	b9 = *(*int32)(unsafe.Add(a, uint32(K)))
	if b9 != 0 {
		goto N
	}
	f = j + 44
	al = 0
	ak = 0
	*(*int64)(unsafe.Add(a, uint32(f)+15)) = ak
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = ak
	*(*int64)(unsafe.Add(a, uint32(f))) = ak
	*(*uint16)(unsafe.Add(a, uint32(f)+27)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(f)+23)) = 16777217
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(f)+29)))
	ca = ff | 1
	*(*uint8)(unsafe.Add(a, uint32(f)+29)) = uint8(ca)
	fg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = ak
	*(*int64)(unsafe.Add(a, uint32(f)+37)) = ak
	*(*uint16)(unsafe.Add(a, uint32(f)+60)) = uint16(al)
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = al
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 4294967297
	if fg != 0 {
		goto O
	}
	cb = al
P:
	fh = ca&249 | cb
	*(*uint8)(unsafe.Add(a, uint32(f)+29)) = uint8(fh)
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	*(*uint8)(unsafe.Add(a, uint32(f)+29)) = uint8(fi)
	fj = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if fj == 1 {
		goto Q
	}
R:
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aP != 0 {
		goto S
	}
T:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	if fn&1 != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 1
	fp = *(*int32)(unsafe.Add(a, uint32(l1)))
	fq = int32(*(*int8)(unsafe.Add(a, uint32(l1)+11)))
	if fq < 0 {
		goto W
	}
	cc = l1
X:
	*(*int32)(unsafe.Add(a, uint32(f))) = cc
	am = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+40)) = uint8(am)
	fr = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	an = int32(*(*int8)(unsafe.Add(a, uint32(l2)+11)))
	fs = base.B2i32(an < am)
	if an < am {
		goto Y
	}
	cd = an
Z:
	ft = *(*int32)(unsafe.Add(a, uint32(l2)))
	if an < am {
		goto aa
	}
	ao = l2
ab:
	if ao != 0 {
		goto ac
	}
	ce = 0
ad:
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = ce
	if ao != 0 {
		goto ae
	}
	cf = 8637777
af:
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = cf
	if l3 == 2 {
		goto ag
	}
	m.StepsLeft = b - 1
	jE = Fn6954(m, l0, f, j+32)
	a = m.M
	b = m.StepsLeft
	H = l0
	aj = l1
	g = j
	eR = K
	b5 = jE
ah:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = b5
	eS = H + 12
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = eS
	eT = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = g + 20
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = eT
	if b5 == 0 {
		goto ai
	}
	aM = 0
	jF = *(*int32)(unsafe.Add(a, uint32(aj)))
	aN = int32(*(*int8)(unsafe.Add(a, uint32(aj)+11)))
	jG = base.B2i32(aN < aM)
	if aN < aM {
		goto aj
	}
	eU = aj
ak:
	jH = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if aN < aM {
		goto al
	}
	eV = aN
am:
	m.StepsLeft = b - 1
	b6 = Fn5980(m, H, eU, eV, 0)
	a = m.M
	b = m.StepsLeft
	eW = H + 24
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = eW
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = b6
	eX = *(*int32)(unsafe.Add(a, uint32(H)+24))
	*(*int32)(unsafe.Add(a, uint32(H)+24)) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = eX
	if b6 != 0 {
		goto an
	}
	e0 = aM
	e1 = eX
	e2 = eW
ao:
	*(*int32)(unsafe.Add(a, uint32(e2))) = e1
	jT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	jU = *(*int32)(unsafe.Add(a, uint32(g)+24))
	e3 = e0
	e4 = jU
	e5 = jT
ap:
	*(*int32)(unsafe.Add(a, uint32(e5))) = e4
	e6 = g + 32
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(e6)+8)))
	if jV == 1 {
		goto aq
	}
ar:
	e7 = e3
	e8 = g
as:
	m.G0 = e8 + 112
	m.StepsLeft = b
	return e7
L:
	b8 = 16
	goto M
N:
	fe = *(*int32)(unsafe.Add(a, uint32(b9)+12))
	e7 = fe
	e8 = j
	goto as
O:
	cb = 2
	goto P
Q:
	fk = 4
	*(*uint8)(unsafe.Add(a, uint32(f)+18)) = uint8(fk)
	goto R
S:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+48)))
	*(*uint8)(unsafe.Add(a, uint32(f)+14)) = uint8(fl)
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+66)))
	*(*uint8)(unsafe.Add(a, uint32(f)+21)) = uint8(fm)
	goto T
U:
	fo = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+15)) = uint8(fo)
	goto V
W:
	cc = fp
	goto X
Y:
	cd = fr
	goto Z
aa:
	ao = ft
	goto ab
ac:
	ce = cd
	goto ad
ae:
	cf = ao
	goto af
ag:
	fu = m.G0
	c = fu - 432
	m.G0 = c
	cg = 32
	ch = j + cg
	fv = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ci
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ci + fv
	m.StepsLeft = b - 1
	Fn6425(m, c+280, l0, c+cg, c+12)
	a = m.M
	b = m.StepsLeft
	z = *(*int32)(unsafe.Add(a, uint32(c)+280))
	if z != 0 {
		goto at
	}
	eL = l0
	eM = l1
	eN = c
	eO = aO
	eP = j
	eQ = K
au:
	m.G0 = eN + 432
	H = eL
	aj = eM
	g = eP
	eR = eQ
	b5 = eO
	goto ah
at:
	fw = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25362048
	I = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cj = 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cj
	V = c + 48
	ck = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	fy = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[3])))
	if ck == fy {
		goto av
	}
	cl = ck
aw:
	fB = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[4])))
	cm = fB + cl<<3
	*(*int32)(unsafe.Add(a, uint32(cm)+4)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(cm))) = 669
	fC = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	*(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2]))) = fC + 1
	fD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ap = fD
ax:
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 32 | 4
	e9 = 21474836480
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = e9
	*(*int64)(unsafe.Add(a, uint32(c)+132)) = e9
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = 42949672960
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = V
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = z + fw<<(uint(cj)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = z
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cn
	co = 1
	aq = l0 | co
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = c + 104
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = c + 140
	ar = c + 196
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ar
	aQ = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fE
	*(*uint8)(unsafe.Add(a, uint32(c)+52)) = uint8(co)
	jX = int64(*(*uint32)(unsafe.Add(a, uint32(f))))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = jX | 4294967296
	cp = 52
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 + cp
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fF
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = c + 24
	fa = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fa
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = ap + cp
	*(*int64)(unsafe.Add(a, uint32(c)+288)) = fa
	fG = *(*int32)(unsafe.Add(a, uint32(ap)+52))
	cq = c + 280
	*(*int32)(unsafe.Add(a, uint32(ap)+52)) = cq
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = fG
	m.StepsLeft = b - 1
	fH = Fn6826(m, V, cq, c+396)
	a = m.M
	b = m.StepsLeft
	fI = *(*int32)(unsafe.Add(a, uint32(c)+280))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+284))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	if fH == cn {
		bQ = l0
		bR = l1
		o = c
		bS = aO
		bT = j
		bU = z
		n = V
		bV = K
		bW = ar
		goto m
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 400
	cr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = cr
	*(*int32)(unsafe.Add(a, uint32(c)+396)) = 25516892
	*(*int64)(unsafe.Add(a, uint32(c)+408)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fM = *(*int32)(unsafe.Add(a, uint32(fL)+uint32(_consts[5])))
	A = c + 408
	m.StepsLeft = b - 1
	fN = Fn6955(m, A, 1)
	a = m.M
	b = m.StepsLeft
	if fN == cr {
		goto ay
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+408))
	fP = *(*int32)(unsafe.Add(a, uint32(c)+412))
	fQ = *(*int32)(unsafe.Add(a, uint32(fM)+316))
	*(*int32)(unsafe.Add(a, uint32(fO+fP<<2))) = fQ
	fR = *(*int32)(unsafe.Add(a, uint32(c)+412))
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = fR + 1
	aR = 0
	fS = m.G0
	e = fS - 32
	m.G0 = e
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25375644
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = fT
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aR
	m.StepsLeft = b - 1
	cs = Fn1061(m, 12)
	a = m.M
	b = m.StepsLeft
	if cs == aR {
		goto az
	}
	at = cs
aA:
	*(*int32)(unsafe.Add(a, uint32(at))) = 4
	*(*int64)(unsafe.Add(a, uint32(at)+4)) = 0
	aU = at
aB:
	W = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = aU
	if W != 0 {
		goto aC
	}
	cw = aU
aD:
	aZ = 0
	if cw == aZ {
		az = aZ
		goto n
	}
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cx
	cy = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(cy)
	*(*int64)(unsafe.Add(a, uint32(e))) = 0
	gf = 25377344
	gg = m.G0
	s = gg - 16
	m.G0 = s
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if cz == cy {
		goto aE
	}
	p = cz
aF:
	switch p {
	case 0, 9, 10, 11:
		goto aG
	case 1:
		goto aH
	case 2, 3, 4:
		B = 0
		C = p
		goto a
	case 5, 6, 7:
		goto aI
	default:
	case 13, 14, 15:
		goto aJ
	case 17, 18, 19:
		goto aK
	case 21, 22, 23:
		goto aL
	case 25, 26, 27:
		cB = p
		goto w
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 0
	ap = l0
	goto ax
av:
	m.StepsLeft = b - 1
	fz = Fn11146(m, I+5184, 8)
	a = m.M
	b = m.StepsLeft
	if fz == 0 {
		goto aM
	}
	fA = *(*int32)(unsafe.Add(a, uint32(I)+uint32(_consts[2])))
	cl = fA
	goto aw
m:
	jq = *(*int32)(unsafe.Add(a, uint32(o)+16))
	jr = *(*int32)(unsafe.Add(a, uint32(o)+20))
	*(*int32)(unsafe.Add(a, uint32(jq))) = jr
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = 25362048
	js = *(*int32)(unsafe.Add(a, uint32(o)+36))
	jt = *(*int32)(unsafe.Add(a, uint32(o)+40))
	*(*int32)(unsafe.Add(a, uint32(js))) = jt
	ju = *(*int32)(unsafe.Add(a, uint32(o)+188))
	if ju != 0 {
		goto aN
	}
aO:
	el = *(*int32)(unsafe.Add(a, uint32(o)+184))
	if bW != el {
		goto aP
	}
aQ:
	em = 0
	en = *(*int32)(unsafe.Add(a, uint32(n)+48))
	if en != 0 {
		goto aR
	}
aS:
	es = *(*int32)(unsafe.Add(a, uint32(n)+84))
	if es != 0 {
		goto aT
	}
aU:
	ey = *(*int32)(unsafe.Add(a, uint32(n)+80))
	if ey != n+92 {
		goto aV
	}
aW:
	ez = *(*int32)(unsafe.Add(a, uint32(n)+44))
	if ez != n+56 {
		goto aX
	}
aY:
	eA = *(*int32)(unsafe.Add(a, uint32(n)+28))
	if eA == 0 {
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(eA)+112))
	b3 = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	if b3 == 0 {
		goto o
	}
	eB = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	eC = b3 << 3
	eD = eC
	ai = eB
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jB = *(*int32)(unsafe.Add(a, uint32(ai)))
	if jB != 669 {
		goto x
	}
	jC = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if jC != n+28 {
		goto x
	}
	eE = ai + 8
	if uint32(eE) < uint32(eB+eC) {
		goto a0
	}
	b4 = b3
a1:
	if b4 == 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2]))) = b4 - 1
a3:
	m.StepsLeft = b - 1
	Fn1062(m, bU)
	a = m.M
	b = m.StepsLeft
	eL = bQ
	eM = bR
	eN = o
	eO = bS
	eP = bT
	eQ = bV
	goto au
y:
	*(*int32)(unsafe.Add(a, uint32(x)+396)) = 25516892
	jc = *(*int32)(unsafe.Add(a, uint32(x)+400))
	jd = *(*int32)(unsafe.Add(a, uint32(x)+404))
	*(*int32)(unsafe.Add(a, uint32(jc))) = jd
	bM = *(*int32)(unsafe.Add(a, uint32(x)+408))
	eg = *(*int32)(unsafe.Add(a, uint32(x)+412))
	if eg != 0 {
		goto a4
	}
	bP = bM
a5:
	if bP == 4 {
		bQ = bE
		bR = bF
		o = x
		bS = bG
		bT = bH
		bU = bI
		n = bJ
		bV = bK
		bW = bL
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, bP)
	a = m.M
	b = m.StepsLeft
	bQ = bE
	bR = bF
	o = x
	bS = bG
	bT = bH
	bU = bI
	n = bJ
	bV = bK
	bW = bL
	goto m
ay:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	bE = l0
	bF = l1
	x = c
	bG = aO
	bH = j
	bI = z
	bJ = V
	bK = K
	bL = ar
	goto y
az:
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ct = 0
	aS = 12
	fV = m.G1
	fW = *(*int32)(unsafe.Add(a, uint32(fV+172)))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)+112))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+968))
	if fY != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3511(m, fU+832)
	a = m.M
	b = m.StepsLeft
	switch ct {
	case 0:
		goto a6
	case 1:
		goto a7
	case 2:
		goto a8
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	if aT == 0 {
		aU = aR
		goto aB
	}
	at = aT
	goto aA
z:
	goto a9
p:
	aT = 0
	goto z
q:
	if as != 0 {
		aT = as
		goto z
	}
	if l0 == 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto p
a6:
	m.StepsLeft = b - 1
	f1 = Fn1061(m, aS)
	a = m.M
	b = m.StepsLeft
	as = f1
	goto q
a8:
	m.StepsLeft = b - 1
	f0 = Fn1064(m, ct, aS)
	a = m.M
	b = m.StepsLeft
	as = f0
	goto q
a7:
	m.StepsLeft = b - 1
	fZ = Fn1063(m, aS, 1)
	a = m.M
	b = m.StepsLeft
	as = fZ
	goto q
aC:
	aV = *(*int32)(unsafe.Add(a, uint32(W)))
	cu = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if cu != 0 {
		goto ba
	}
	aY = aV
bb:
	if aY != 4 {
		goto bc
	}
bd:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	ge = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cw = ge
	goto aD
ba:
	f2 = m.G1
	aW = aV
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = *(*int32)(unsafe.Add(a, uint32(aW)))
	if L == 0 {
		goto e
	}
	au = L & -1048576
	f3 = *(*int32)(unsafe.Add(a, uint32(au)))
	if f3 != 0 {
		goto e
	}
	aX = *(*int32)(unsafe.Add(a, uint32(au)+32))
	f4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX)+8))))
	if f4 == 0 {
		goto e
	}
	f5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au+int32(uint32(L)>>6)&16380-192)))))
	if int32(uint32(f5)>>(uint(int32(uint32(L)>>3))%32))&1 != 0 {
		goto e
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+16)))
	if f6 == 1 {
		goto bf
	}
bg:
	ga = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(L&-4096)+4)))
	gc = *(*int32)(unsafe.Add(a, uint32(gb<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, ga, L, gc)
	a = m.M
	b = m.StepsLeft
e:
	cv = aW + 4
	if uint32(cv) < uint32(aV+cu<<2) {
		aW = cv
		goto be
	}
	gd = *(*int32)(unsafe.Add(a, uint32(W)))
	aY = gd
	goto bb
bf:
	f7 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)+68))
	f9 = *(*int32)(unsafe.Add(a, uint32(f2+172)))
	if f8 != f9 {
		goto e
	}
	goto bg
bc:
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto bd
n:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25375644
	hg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hh
	Y = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	if Y != 0 {
		goto bh
	}
bi:
	m.G0 = e + 32
	aB = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+384)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = az
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 384
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = dd
	if az != 0 {
		goto bj
	}
	ed = dd
	ee = aB
	ef = 0
bk:
	*(*int32)(unsafe.Add(a, uint32(ee))) = ed
	bE = l0
	bF = l1
	x = c
	bG = ef
	bH = j
	bI = z
	bJ = V
	bK = K
	bL = ar
	goto y
bl:
	if X == 0 {
		az = aZ
		goto n
	}
	D = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	cN = X & -1048576
	gv = *(*int32)(unsafe.Add(a, uint32(cN)))
	if gv != 0 {
		goto b
	}
	t = *(*int32)(unsafe.Add(a, uint32(cN)+32))
	gw = 48
	gx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	gy = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(t)+48)), base.Ui32(int32(12))))
	gz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	cO = *(*int32)(unsafe.Add(a, uint32(t)+60))
	if uint32(gz) < uint32(cO) {
		goto b
	}
	cP = *(*int32)(unsafe.Add(a, uint32(t)))
	gA = *(*int32)(unsafe.Add(a, uint32(cP)+968))
	if gA != 0 {
		goto b
	}
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	cR = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if cR == -1 {
		goto bm
	}
	a2 = cR
bn:
	if uint32(cQ) < uint32(a2) {
		goto b
	}
	u = cP + 832
	gB = 5
	gC = m.G1
	a3 = *(*int32)(unsafe.Add(a, uint32(gC+172)))
	gD = *(*int32)(unsafe.Add(a, uint32(a3)+112))
	gE = *(*int32)(unsafe.Add(a, uint32(gD)+968))
	if gE != 0 {
		goto b
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	cS = 0
	*(*uint16)(unsafe.Add(a, uint32(u)+2349)) = uint16(cS)
	cT = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+2348)) = uint8(cT)
	*(*uint8)(unsafe.Add(a, uint32(u)+2351)) = uint8(cS)
	*(*int64)(unsafe.Add(a, uint32(u)+2340)) = base.I64_extend_i32_u(cQ) | base.I64_extend_i32_u(a2)<<32
	if gF == cT {
		goto bo
	}
	gW = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+2316)) = uint8(gW)
	gX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+3196))))
	if gX != 99 {
		goto b
	}
bp:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+3196)), uint32(gB))
	gY = *(*int32)(unsafe.Add(a, uint32(u)))
	a8 = *(*int32)(unsafe.Add(a, uint32(gY)+68))
	gZ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(a8)+1260)), base.Ui32(int32(2))))
	g0 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a8)+1276)), uint32(g0))
	m.StepsLeft = b - 1
	Fn7353(m, a8)
	a = m.M
	b = m.StepsLeft
b:
	*(*int64)(unsafe.Add(a, uint32(X+56))) = base.I64_extend_i32_u(D)
	a9 = *(*int32)(unsafe.Add(a, uint32(D)))
	c4 = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if c4 != 0 {
		goto bq
	}
	bc = a9
br:
	if bc != 4 {
		goto bs
	}
bt:
	hd = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = hd
	he = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = he
	c6 = *(*int32)(unsafe.Add(a, uint32(A)))
	if c6 == 4 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = c6
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(A))) = 4
A:
	az = X
	goto n
a:
	cC = 0
	cD = *(*int32)(unsafe.Add(a, _consts[8]))
	if cD == cC {
		a1 = cC
		goto B
	}
	cE = 0
	gi = *(*int32)(unsafe.Add(a, uint32(cD)+24))
	if gi == cE {
		a1 = cE
		goto B
	}
	gj = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if gj&128 != 0 {
		goto bv
	}
	cF = 1
bw:
	a1 = cF
B:
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gl = *(*int32)(unsafe.Add(a, _consts[10]))
	gm = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	cG = Fn5881(m, l0, gf, gk, gl, B, gm)
	a = m.M
	b = m.StepsLeft
	cH = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = cH
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = cG
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = s + 4
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cI
	if cG != 0 {
		goto bx
	}
	cL = cI
	cM = cH
	X = cx
by:
	*(*int32)(unsafe.Add(a, uint32(cM))) = cL
	m.G0 = s + 16
	goto bl
aI:
	B = 2
	C = p
	goto a
w:
	B = 16
	C = cB
	goto a
aE:
	cA = int32(*(*uint8)(unsafe.Add(a, _consts[11])))
	if 16 < uint32(cA) {
		cB = 25
		goto w
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[12]))))
	p = gh
	goto aF
aL:
	B = 12
	C = p
	goto a
aK:
	B = 8
	C = p
	goto a
aH:
	B = 7
	C = p
	goto a
aJ:
	B = 6
	C = p
	goto a
aG:
	B = 4
	C = p
	goto a
bv:
	cF = 2
	goto bw
bx:
	cJ = 1
	gn = *(*int32)(unsafe.Add(a, uint32(e)))
	if gn != 0 {
		av = cJ
		goto r
	}
	cK = *(*int32)(unsafe.Add(a, _consts[8]))
	if cK == 0 {
		goto C
	}
	gp = *(*int32)(unsafe.Add(a, uint32(cK)+24))
	if gp == 0 {
		goto C
	}
	gq = int32(*(*uint8)(unsafe.Add(a, _consts[9])))
	if gq&16 == 0 {
		av = cJ
		goto r
	}
C:
	if a0 == 0 {
		goto bz
	}
	gr = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	av = gr & 1
r:
	m.StepsLeft = b - 1
	gs = Fn1633(m, l0, (C+a1)&255, av, s+12, a0)
	a = m.M
	b = m.StepsLeft
	gt = *(*int32)(unsafe.Add(a, uint32(s)+4))
	gu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cL = gu
	cM = gt
	X = gs
	goto by
bz:
	av = 0
	goto r
bm:
	a2 = cO
	goto bn
bo:
	gG = *(*int32)(unsafe.Add(a, uint32(u)))
	a4 = *(*int32)(unsafe.Add(a, uint32(gG)+68))
	if a4 != a3 {
		goto D
	}
	gH = *(*int32)(unsafe.Add(a, uint32(a3)+112))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+968))
	if gI&-2 == 2 {
		goto D
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(a4)+112))
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(gJ)+3668)) = uint8(cU)
	aw = *(*int32)(unsafe.Add(a, uint32(a4)+112))
	gK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aw)+4020)), base.Ui32(cU)))
	cV = *(*int32)(unsafe.Add(a, uint32(aw)+944))
	if cV == 0 {
		goto E
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(aw)+940))
	cW = cV << 2
	a6 = cW - 4
	cX = 28
	if a6&cX != cX {
		goto bA
	}
	c2 = a5
bB:
	if uint32(a6) < 28 {
		goto E
	}
	q = c2
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = *(*int32)(unsafe.Add(a, uint32(q)))
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(gM)+2316)) = uint8(E)
	gN = *(*int32)(unsafe.Add(a, uint32(q+4)))
	*(*uint8)(unsafe.Add(a, uint32(gN)+2316)) = uint8(E)
	gO = *(*int32)(unsafe.Add(a, uint32(q+8)))
	*(*uint8)(unsafe.Add(a, uint32(gO)+2316)) = uint8(E)
	gP = *(*int32)(unsafe.Add(a, uint32(q+12)))
	*(*uint8)(unsafe.Add(a, uint32(gP)+2316)) = uint8(E)
	gQ = *(*int32)(unsafe.Add(a, uint32(q+16)))
	*(*uint8)(unsafe.Add(a, uint32(gQ)+2316)) = uint8(E)
	gR = *(*int32)(unsafe.Add(a, uint32(q+20)))
	*(*uint8)(unsafe.Add(a, uint32(gR)+2316)) = uint8(E)
	gS = *(*int32)(unsafe.Add(a, uint32(q+24)))
	*(*uint8)(unsafe.Add(a, uint32(gS)+2316)) = uint8(E)
	gT = *(*int32)(unsafe.Add(a, uint32(q+28)))
	*(*uint8)(unsafe.Add(a, uint32(gT)+2316)) = uint8(E)
	c3 = q + 32
	if c3 != a5+cW {
		q = c3
		goto bC
	}
E:
	gU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aw)+4020)), base.Ui32(int32(1))))
	gV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+3196))))
	if gV == 99 {
		goto bp
	}
	goto b
D:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	a7 = a5
	cY = 0 - (int32(uint32(a6)>>2)+1)&7
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = *(*int32)(unsafe.Add(a, uint32(a7)))
	cZ = 1
	*(*uint8)(unsafe.Add(a, uint32(gL)+2316)) = uint8(cZ)
	c0 = a7 + 4
	c1 = cY + cZ
	if c1 != 0 {
		a7 = c0
		cY = c1
		goto bD
	}
	c2 = c0
	goto bB
bq:
	g1 = m.G1
	ba = a9
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(ba)))
	if N == 0 {
		goto f
	}
	ax = N & -1048576
	g2 = *(*int32)(unsafe.Add(a, uint32(ax)))
	if g2 != 0 {
		goto f
	}
	bb = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	g3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)+8))))
	if g3 == 0 {
		goto f
	}
	g4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax+int32(uint32(N)>>6)&16380-192)))))
	if int32(uint32(g4)>>(uint(int32(uint32(N)>>3))%32))&1 != 0 {
		goto f
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+16)))
	if g5 == 1 {
		goto bF
	}
bG:
	g9 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(N&-4096)+4)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, g9, N, hb)
	a = m.M
	b = m.StepsLeft
f:
	c5 = ba + 4
	if uint32(c5) < uint32(a9+c4<<2) {
		ba = c5
		goto bE
	}
	hc = *(*int32)(unsafe.Add(a, uint32(D)))
	bc = hc
	goto br
bF:
	g6 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+68))
	g8 = *(*int32)(unsafe.Add(a, uint32(g1+172)))
	if g7 != g8 {
		goto f
	}
	goto bG
bs:
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
	goto bt
bu:
	*(*int32)(unsafe.Add(a, uint32(D))) = 4
	c7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if c7 == 0 {
		goto A
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(A)))
	bd = 4
	ay = c8
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hf = *(*int32)(unsafe.Add(a, uint32(ay)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = 0
	*(*int32)(unsafe.Add(a, uint32(bd))) = hf
	c9 = 4
	da = ay + c9
	if uint32(da) < uint32(c8+c7<<2) {
		bd = bd + c9
		ay = da
		goto bH
	}
	goto A
bh:
	be = *(*int32)(unsafe.Add(a, uint32(Y)))
	db = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if db != 0 {
		goto bI
	}
	bh = be
bJ:
	if bh != 4 {
		goto bK
	}
bL:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto bi
bI:
	hi = m.G1
	bf = be
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(bf)))
	if O == 0 {
		goto g
	}
	aA = O & -1048576
	hj = *(*int32)(unsafe.Add(a, uint32(aA)))
	if hj != 0 {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	hk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg)+8))))
	if hk == 0 {
		goto g
	}
	hl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA+int32(uint32(O)>>6)&16380-192)))))
	if int32(uint32(hl)>>(uint(int32(uint32(O)>>3))%32))&1 != 0 {
		goto g
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+16)))
	if hm == 1 {
		goto bN
	}
bO:
	hq = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(O&-4096)+4)))
	hs = *(*int32)(unsafe.Add(a, uint32(hr<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, hq, O, hs)
	a = m.M
	b = m.StepsLeft
g:
	dc = bf + 4
	if uint32(dc) < uint32(be+db<<2) {
		bf = dc
		goto bM
	}
	ht = *(*int32)(unsafe.Add(a, uint32(Y)))
	bh = ht
	goto bJ
bN:
	hn = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+68))
	hp = *(*int32)(unsafe.Add(a, uint32(hi+172)))
	if ho != hp {
		goto g
	}
	goto bO
bK:
	m.StepsLeft = b - 1
	Fn1062(m, bh)
	a = m.M
	b = m.StepsLeft
	goto bL
bj:
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 280 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = aQ
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 8637788
	jY = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = jY
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = 1
	de = c + 320
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = de
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = hu
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 8
	hv = m.G0
	v = hv - 16
	m.G0 = v
	df = c + 392
	hw = *(*int32)(unsafe.Add(a, uint32(df)))
	dg = *(*int32)(unsafe.Add(a, uint32(hw+56)))
	hx = m.G0
	dh = 48
	d = hx - dh
	m.G0 = d
	di = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = di
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 44
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = hy
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = di
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 258
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + dh
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = hz
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 2
	bi = d + 28
	dj = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	if dj != 0 {
		goto bP
	}
bQ:
	bq = int32(*(*uint8)(unsafe.Add(a, _consts[13])))
	if base.B2i32(27 < uint32(bq))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(bq)%32))&1 == 0) != 0 {
		goto bR
	}
	dA = *(*int32)(unsafe.Add(a, uint32(bq<<2)+uint32(_consts[14])))
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dC = *(*int32)(unsafe.Add(a, uint32(d)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if hM == 0 {
		goto bS
	}
	hO = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 36
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dD
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 25457504
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = hP
	m.StepsLeft = b - 1
	dE = Fn5879(m, l0, 25511488, dB, d+44)
	a = m.M
	b = m.StepsLeft
	if dE != 0 {
		goto bT
	}
	dF = dD
bU:
	hR = *(*int32)(unsafe.Add(a, uint32(d)+36))
	hS = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(hR))) = hS
	ac = dF
F:
	hT = *(*int32)(unsafe.Add(a, uint32(d)))
	hU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(hT))) = hU
	hV = *(*int32)(unsafe.Add(a, uint32(d)+20))
	hW = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(hV))) = hW
	m.G0 = d + 48
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = ac
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v + 4
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = hX
	if ac == 0 {
		goto bV
	}
	hY = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	dG = int32(uint32(hY)>>6) & 31
	if uint32(dG) <= 16 {
		goto bW
	}
	dH = 25
bX:
	dI = 0
	m.StepsLeft = b - 1
	r = Fn1633(m, l0, dH, 1, v+12, dI)
	a = m.M
	b = m.StepsLeft
	if r == dI {
		ae = 0
		goto G
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int64)(unsafe.Add(a, uint32(r+32))) = base.I64_extend_i32_u(dJ) | -498216206336
	h = *(*int32)(unsafe.Add(a, uint32(dJ&-1048576)))
	if h == 0 {
		goto h
	}
	dK = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if dK != r {
		goto s
	}
	ad = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if 3 <= uint32(ad) {
		goto bY
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	dL = h1 + ad
	if uint32(dL) < 2 {
		goto s
	}
	br = dL
bZ:
	dM = 2
	if uint32(dM) <= uint32(ad) {
		goto b0
	}
	bs = ad
b1:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = bs
	dN = 3
	if uint32(br) <= uint32(dN) {
		goto b2
	}
	dO = br
b3:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = dO - bs
h:
	il = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	im = *(*int32)(unsafe.Add(a, uint32(il)+72))
	in = *(*int32)(unsafe.Add(a, uint32(im+56)))
	aE = *(*int32)(unsafe.Add(a, uint32(in)+836))
	if aE != 0 {
		goto b4
	}
	fb = -532575944704
b5:
	*(*int64)(unsafe.Add(a, uint32(r+16))) = fb
	if aE == 0 {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(aE&-1048576)))
	if k == 0 {
		goto c
	}
	dS = *(*int32)(unsafe.Add(a, uint32(k)+188))
	if dS != r {
		goto b6
	}
	io = *(*int32)(unsafe.Add(a, uint32(k)+192))
	switch io {
	case 0:
		goto b7
	case 1:
		goto b8
	default:
	}
b6:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if ir != 1 {
		goto c
	}
	is = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if is != 0 {
		goto c
	}
	if dS != 0 {
		goto b9
	}
ca:
	*(*int64)(unsafe.Add(a, uint32(k)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = r
	iu = *(*int32)(unsafe.Add(a, uint32(k)+172))
	iv = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(iu) < uint32(iv) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
c:
	ae = r
G:
	iw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	ix = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(iw))) = ix
	m.G0 = v + 16
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = ae
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 420
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = dV
	if ae != 0 {
		goto cb
	}
	d9 = dV
	ea = aB
cc:
	*(*int32)(unsafe.Add(a, uint32(ea))) = d9
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = 8637672
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+392))
	i8 = *(*int32)(unsafe.Add(a, uint32(c)+284))
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+288))
	*(*int32)(unsafe.Add(a, uint32(i8))) = i9
	eb = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if de != eb {
		goto cd
	}
ce:
	ja = *(*int32)(unsafe.Add(a, uint32(c)+384))
	jb = *(*int32)(unsafe.Add(a, uint32(c)+388))
	if ae != 0 {
		goto cf
	}
	ec = 0
cg:
	ed = jb
	ee = ja
	ef = ec
	goto bk
bR:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	dk = *(*int32)(unsafe.Add(a, uint32(dg)))
	bj = d + 8
	bk = dk
	P = 5
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(bk)))
	Z = *(*int32)(unsafe.Add(a, uint32(Q)))
	if Z&512 == 0 {
		bo = Q
		goto H
	}
	if Z&2048 != 0 {
		goto ci
	}
	hA = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if Z&64 != 0 {
		goto cj
	}
	J = hA
ck:
	aC = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if Z&1024 != 0 {
		goto cl
	}
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(J))))
	dp = (hD + 208) & 255
	if uint32(aC) < 2 {
		aD = dp
		goto t
	}
	dq = dp
	bm = J + 2
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	dr = dq*10 + (hE+208)&255
	ds = bm + 2
	if uint32(ds) < uint32(J+aC<<1) {
		dq = dr
		bm = ds
		goto cm
	}
	bn = dr
cn:
	if bn < 0 {
		bo = Q
		goto H
	}
	aD = bn
t:
	dt = 1
	bo = aD<<(uint(dt)%32) | dt
H:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bo
	du = d + 16
	bp = d + 12
	hF = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if uint32(P) < uint32(hF) {
		goto co
	}
	if uint32(P) < 16777215 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8607612
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	goto bQ
ci:
	aD = int32(uint32(Z) >> 16)
	goto t
cj:
	J = Q + 8
	goto ck
cl:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	dl = (hB - 48) & 255
	if uint32(aC) < 2 {
		aD = dl
		goto t
	}
	dm = dl
	bl = J + 1
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	dn = dm*10 + (hC-48)&255
	do = bl + 1
	if uint32(do) < uint32(J+aC) {
		dm = dn
		bl = do
		goto cr
	}
	bn = dn
	goto cn
I:
	if dy == 0 {
		goto cs
	}
	dz = bk + 4
	if dz != dk+dj<<2 {
		bk = dz
		P = P + 1
		goto ch
	}
	goto cq
co:
	m.StepsLeft = b - 1
	hG = Fn5464(m, l0, bi, du, bj, 2, P, bp)
	a = m.M
	b = m.StepsLeft
	dy = hG
	goto I
cp:
	aa = *(*int32)(unsafe.Add(a, uint32(bp)))
	ab = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ab&1 == 0 {
		goto ct
	}
cu:
	R = aa | 4
l:
	hI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+uint32(_consts[5])))
	hK = *(*int32)(unsafe.Add(a, uint32(hJ)+1476))
	if ab == hK {
		goto cv
	}
	dx = R | 512
cw:
	*(*int32)(unsafe.Add(a, uint32(bp))) = dx | 8192 | 16
	m.StepsLeft = b - 1
	hL = Fn5461(m, l0, bi, du, bj, 2|P<<8)
	a = m.M
	b = m.StepsLeft
	dy = hL
	goto I
ct:
	dv = ab & 6
	if dv != 0 {
		goto cx
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+1)))
	if hH&2 == 0 {
		R = aa
		goto l
	}
	goto cu
cx:
	if dv != 4 {
		R = aa
		goto l
	}
	dw = *(*int32)(unsafe.Add(a, uint32(ab&-8)+4))
	if base.B2i32(9 < uint32(dw))|base.B2i32(int32(1)<<(uint(dw)%32)&769 == 0) != 0 {
		R = aa
		goto l
	}
	R = aa | 8
	goto l
cv:
	dx = R
	goto cw
cs:
	ac = 0
	goto F
bS:
	m.StepsLeft = b - 1
	hN = Fn5881(m, l0, 25511488, dB, 0, dA, dC)
	a = m.M
	b = m.StepsLeft
	ac = hN
	goto F
bT:
	m.StepsLeft = b - 1
	hQ = Fn5880(m, l0, dE, dA, bi, hO, dC, 0)
	a = m.M
	b = m.StepsLeft
	dF = hQ
	goto bU
cy:
	iy = m.G0
	F = iy - 1056
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 8579281
	bw = F + 32
	m.StepsLeft = b - 1
	Fn3720(m, bw, 8452071, F+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(F))) = bw
	iz = *(*int32)(unsafe.Add(a, _consts[16]))
	m.StepsLeft = b - 1
	Fn973(m, iz, 8631474, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = bw
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	ae = 0
	goto G
bW:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dG)+uint32(_consts[12]))))
	dH = hZ
	goto bX
s:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if h2 != 1 {
		goto h
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if h3 != 0 {
		goto h
	}
	if dK != 0 {
		goto cz
	}
cA:
	*(*int64)(unsafe.Add(a, uint32(h)+192)) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = r
	h5 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	h6 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(h5) < uint32(h6) {
		goto h
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+272)))
	if h7 == 0 {
		goto cB
	}
cC:
	w = *(*int32)(unsafe.Add(a, uint32(h)+256))
	dQ = *(*int32)(unsafe.Add(a, uint32(w)+144))
	ia = *(*int32)(unsafe.Add(a, uint32(dQ)))
	ib = *(*int32)(unsafe.Add(a, uint32(ia)+968))
	if ib == 3 {
		goto J
	}
	ic = *(*int32)(unsafe.Add(a, uint32(w)+204))
	if ic != 99 {
		goto J
	}
	id = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w)+208)) = id
	ie = *(*int32)(unsafe.Add(a, uint32(w)+20))
	bt = ie - 1
	dR = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if uint32(dR) <= uint32(bt) {
		goto cD
	}
	ig = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ih = *(*int32)(unsafe.Add(a, uint32(ig+bt<<2)))
	*(*int32)(unsafe.Add(a, uint32(w)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(w))) = ih - -1048576
	ii = *(*int32)(unsafe.Add(a, uint32(dQ)))
	bu = *(*int32)(unsafe.Add(a, uint32(ii)+68))
	ij = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bu)+1260)), base.Ui32(int32(1))))
	ik = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bu)+1276)), uint32(ik))
	m.StepsLeft = b - 1
	Fn7353(m, bu)
	a = m.M
	b = m.StepsLeft
J:
	goto h
bY:
	if ad != 3 {
		goto s
	}
	h0 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	br = h0 + 3
	goto bZ
b0:
	bs = dM
	goto b1
b2:
	dO = dN
	goto b3
cz:
	m.StepsLeft = b - 1
	h4 = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if h4 == 0 {
		goto cy
	}
	goto cA
cB:
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+272)) = uint8(dP)
	h8 = *(*int32)(unsafe.Add(a, uint32(h)+252))
	h9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h8)+2284)), base.Ui32(dP)))
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn10874(m, bt, dR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	fb = base.I64_extend_i32_u(aE) | -498216206336
	goto b5
cE:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = 0
	dT = 1
	if uint32(bv) <= uint32(dT) {
		goto cF
	}
	dU = bv
cG:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = dU
	goto c
b7:
	iq = *(*int32)(unsafe.Add(a, uint32(k)+196))
	bv = iq
	goto K
b8:
	ip = *(*int32)(unsafe.Add(a, uint32(k)+196))
	bv = ip + 1
	goto K
cF:
	dU = dT
	goto cG
b9:
	m.StepsLeft = b - 1
	it = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if it == 0 {
		goto cE
	}
	goto ca
cb:
	iA = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if iA != 0 {
		goto cH
	}
cI:
	aG = *(*int32)(unsafe.Add(a, uint32(c)+392))
	d3 = *(*int32)(unsafe.Add(a, uint32(c+428)))
	*(*int64)(unsafe.Add(a, uint32(aG+24))) = base.I64_extend_i32_u(d3) | -498216206336
	l = *(*int32)(unsafe.Add(a, uint32(d3&-1048576)))
	if l == 0 {
		goto i
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l)+188))
	if d4 != aG {
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if 2 <= uint32(aH) {
		goto cJ
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(l)+196))
	d5 = iZ + aH
	if d5 == 0 {
		goto u
	}
	bD = d5
cK:
	d6 = base.B2i32(aH != 0)
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = d6
	d7 = 2
	if uint32(bD) <= uint32(d7) {
		goto cL
	}
	d8 = bD
cM:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = d8 - d6
cN:
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+420))
	i6 = *(*int32)(unsafe.Add(a, uint32(c)+424))
	d9 = i6
	ea = i5
	goto cc
cH:
	dW = 0
	bx = dW
	af = dW
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+428))
	G = af + 5
	iB = *(*int32)(unsafe.Add(a, uint32(c)+300))
	iC = *(*int32)(unsafe.Add(a, uint32(S)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+4))
	dX = int32(uint32(iD)>>6) & 31
	if uint32(G) < uint32(dX) {
		goto cP
	}
	iE = *(*int32)(unsafe.Add(a, uint32(S)+8))
	by = iE + (G-dX)<<3
cQ:
	fc = *(*int64)(unsafe.Add(a, uint32(by)))
	if uint64(fc) < 18446743571198377984 {
		goto j
	}
	ag = base.I32_wrap_i64(fc)
	aF = ag & -1048576
	iF = *(*int32)(unsafe.Add(a, uint32(aF)))
	if iF != 0 {
		goto j
	}
	bz = *(*int32)(unsafe.Add(a, uint32(aF)+32))
	iG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bz)+8))))
	if iG == 0 {
		goto j
	}
	iH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aF+int32(uint32(ag)>>6)&16380-192)))))
	if int32(uint32(iH)>>(uint(int32(uint32(ag)>>3))%32))&1 != 0 {
		goto j
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+16)))
	if iI == 1 {
		goto cR
	}
cS:
	iN = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(ag&-4096)+4)))
	iP = *(*int32)(unsafe.Add(a, uint32(iO<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, iN, ag, iP)
	a = m.M
	b = m.StepsLeft
j:
	b7 = *(*int64)(unsafe.Add(a, uint32(iB+bx)))
	*(*int64)(unsafe.Add(a, uint32(by))) = b7
	if uint64(b7) < 18446743571198377984 {
		goto d
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b7)&-1048576)))
	if i == 0 {
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if dY != S {
		goto v
	}
	T = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(G) < uint32(T) {
		goto cT
	}
	iR = *(*int32)(unsafe.Add(a, uint32(i)+196))
	d0 = iR + T
	if uint32(d0) < uint32(G) {
		goto v
	}
	bA = af + 6
	bB = d0
cU:
	if uint32(G) < uint32(T) {
		goto cV
	}
	bC = T
cW:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = bC
	if uint32(bA) < uint32(bB) {
		goto cX
	}
	d1 = bA
cY:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = d1 - bC
cZ:
	d2 = af + 1
	iX = *(*int32)(unsafe.Add(a, uint32(c)+304))
	if uint32(d2) < uint32(iX) {
		bx = bx + 8
		af = d2
		goto cO
	}
	goto cI
cP:
	by = S + G<<3 + 16
	goto cQ
cR:
	iJ = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ)+68))
	iL = m.G1
	iM = *(*int32)(unsafe.Add(a, uint32(iL+172)))
	if iK != iM {
		goto j
	}
	goto cS
c0:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto cZ
v:
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if iS != 1 {
		goto d
	}
	iT = *(*int32)(unsafe.Add(a, uint32(S&-1048576)))
	if iT != 0 {
		goto d
	}
	if dY != 0 {
		goto c1
	}
c2:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = G
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = S
	iV = *(*int32)(unsafe.Add(a, uint32(i)+172))
	iW = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(iV) < uint32(iW) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto d
cT:
	dZ = af + 6
	if uint32(dZ) < uint32(T) {
		goto v
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bA = dZ
	bB = iQ + T
	goto cU
cV:
	bC = G
	goto cW
cX:
	d1 = bB
	goto cY
c1:
	m.StepsLeft = b - 1
	iU = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if iU == 0 {
		goto c0
	}
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto cN
u:
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if i0 != 1 {
		goto i
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(aG&-1048576)))
	if i1 != 0 {
		goto i
	}
	if d4 != 0 {
		goto c4
	}
c5:
	*(*int64)(unsafe.Add(a, uint32(l)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = aG
	i3 = *(*int32)(unsafe.Add(a, uint32(l)+172))
	i4 = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(i3) < uint32(i4) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, l, 21)
	a = m.M
	b = m.StepsLeft
	goto i
cJ:
	if aH != 2 {
		goto u
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l)+196))
	bD = iY + 2
	goto cK
cL:
	d8 = d7
	goto cM
c4:
	m.StepsLeft = b - 1
	i2 = Fn1126(m, l+160, l+188)
	a = m.M
	b = m.StepsLeft
	if i2 == 0 {
		goto c3
	}
	goto c5
cd:
	m.StepsLeft = b - 1
	Fn1062(m, eb)
	a = m.M
	b = m.StepsLeft
	goto ce
cf:
	ec = i7
	goto cg
a4:
	je = m.G1
	bN = bM
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = *(*int32)(unsafe.Add(a, uint32(bN)))
	if U == 0 {
		goto k
	}
	aI = U & -1048576
	jf = *(*int32)(unsafe.Add(a, uint32(aI)))
	if jf != 0 {
		goto k
	}
	bO = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	jg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bO)+8))))
	if jg == 0 {
		goto k
	}
	jh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI+int32(uint32(U)>>6)&16380-192)))))
	if int32(uint32(jh)>>(uint(int32(uint32(U)>>3))%32))&1 != 0 {
		goto k
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(bO)+16)))
	if ji == 1 {
		goto c7
	}
c8:
	jm = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(U&-4096)+4)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, jm, U, jo)
	a = m.M
	b = m.StepsLeft
k:
	eh = bN + 4
	if uint32(eh) < uint32(bM+eg<<2) {
		bN = eh
		goto c6
	}
	jp = *(*int32)(unsafe.Add(a, uint32(x)+408))
	bP = jp
	goto a5
c7:
	jj = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)+68))
	jl = *(*int32)(unsafe.Add(a, uint32(je+172)))
	if jk != jl {
		goto k
	}
	goto c8
aN:
	bX = 4
	ei = 0
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jv = *(*int32)(unsafe.Add(a, uint32(o)+184))
	bY = *(*int32)(unsafe.Add(a, uint32(jv+bX)))
	ej = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if ej != bY+24 {
		goto da
	}
db:
	m.StepsLeft = b - 1
	Fn1062(m, bY)
	a = m.M
	b = m.StepsLeft
	ek = ei + 1
	jw = *(*int32)(unsafe.Add(a, uint32(o)+188))
	if uint32(ek) < uint32(jw) {
		bX = bX + 8
		ei = ek
		goto c9
	}
	goto aO
da:
	m.StepsLeft = b - 1
	Fn1062(m, ej)
	a = m.M
	b = m.StepsLeft
	goto db
aP:
	m.StepsLeft = b - 1
	Fn1062(m, el)
	a = m.M
	b = m.StepsLeft
	goto aQ
aR:
	bZ = em
	eo = en
	ep = em
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = *(*int32)(unsafe.Add(a, uint32(n)+44))
	aJ = *(*int32)(unsafe.Add(a, uint32(jx+bZ)))
	if aJ != 0 {
		goto dd
	}
	b0 = eo
de:
	er = ep + 1
	if uint32(er) < uint32(b0) {
		bZ = bZ + 4
		eo = b0
		ep = er
		goto dc
	}
	goto aS
dd:
	eq = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if eq != aJ+24 {
		goto df
	}
dg:
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
	jy = *(*int32)(unsafe.Add(a, uint32(n)+48))
	b0 = jy
	goto de
df:
	m.StepsLeft = b - 1
	Fn1062(m, eq)
	a = m.M
	b = m.StepsLeft
	goto dg
aT:
	et = 0
	b1 = et
	eu = es
	ev = et
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jz = *(*int32)(unsafe.Add(a, uint32(n)+80))
	aK = *(*int32)(unsafe.Add(a, uint32(jz+b1)))
	if aK != 0 {
		goto di
	}
	b2 = eu
dj:
	ex = ev + 1
	if uint32(ex) < uint32(b2) {
		b1 = b1 + 4
		eu = b2
		ev = ex
		goto dh
	}
	goto aU
di:
	ew = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if ew != aK+24 {
		goto dk
	}
dl:
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
	jA = *(*int32)(unsafe.Add(a, uint32(n)+84))
	b2 = jA
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn1062(m, ew)
	a = m.M
	b = m.StepsLeft
	goto dl
aV:
	m.StepsLeft = b - 1
	Fn1062(m, ey)
	a = m.M
	b = m.StepsLeft
	goto aW
aX:
	m.StepsLeft = b - 1
	Fn1062(m, ez)
	a = m.M
	b = m.StepsLeft
	goto aY
a2:
	eK = 0
	m.StepsLeft = b - 1
	Fn10874(m, eK, eK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	goto a3
x:
	eI = 8
	eJ = eD - eI
	if eJ != 0 {
		eD = eJ
		ai = ai + eI
		goto aZ
	}
	goto o
a0:
	aL = eE
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eF = 8
	jZ = *(*int64)(unsafe.Add(a, uint32(aL)))
	*(*int64)(unsafe.Add(a, uint32(aL-eF))) = jZ
	eG = aL + eF
	jD = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[4])))
	eH = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[2])))
	if uint32(eG) < uint32(jD+eH<<3) {
		aL = eG
		goto dm
	}
	b4 = eH
	goto a1
ai:
	e3 = 0
	e4 = eT
	e5 = eS
	goto ap
aj:
	eU = jF
	goto ak
al:
	eV = jH
	goto am
an:
	eY = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int64)(unsafe.Add(a, uint32(g))) = base.I64_extend_i32_u(b6) | -489626271744
	jI = *(*int32)(unsafe.Add(a, uint32(eY+48)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)+36))
	jK = *(*int32)(unsafe.Add(a, uint32(eY)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK&-1048576)+32))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)))
	m.StepsLeft = b - 1
	Fn6891(m, jJ, jM, g)
	a = m.M
	b = m.StepsLeft
	eZ = 16
	m.StepsLeft = b - 1
	y = Fn1061(m, eZ)
	a = m.M
	b = m.StepsLeft
	if y|0 != 0 {
		jN = 0
		*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(jN)
		*(*int32)(unsafe.Add(a, uint32(y)+4)) = y
		*(*int32)(unsafe.Add(a, uint32(y))) = y
		jO = *(*int32)(unsafe.Add(a, uint32(g+20)+8))
		*(*int32)(unsafe.Add(a, uint32(y)+12)) = jO
		jP = *(*int32)(unsafe.Add(a, uint32(g+108)))
		m.StepsLeft = b - 1
		Fn3711(m, jP, 3, y)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(eR))) = y
		jQ = *(*int32)(unsafe.Add(a, uint32(g)+8))
		jR = *(*int32)(unsafe.Add(a, uint32(g)+12))
		jS = *(*int32)(unsafe.Add(a, uint32(g)+28))
		e0 = jS
		e1 = jR
		e2 = jQ
		goto ao
	}
	m.StepsLeft = b - 1
	Fn10870(m, eZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	jW = *(*int32)(unsafe.Add(a, uint32(e6)))
	m.StepsLeft = b - 1
	Fn1062(m, jW)
	a = m.M
	b = m.StepsLeft
	goto ar
}
func Fn588(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var jC, X, aN, e, aO, aP, j, aQ, aR, b, df, Y, aS, eF, eG, eH int32
	var aT, aU, aV, eI, eJ, aW, aX, eK, aY, aZ, eL, jD, eM, a0, a1, eN int32
	var eO, a2, a3, a4, eP, a5, Z, eQ, eR, a6, a7, eS, a8, aa, eT, eU int32
	var a9, ba, eV, eW, y, bb, bc, eX, eY, bd, be, eZ, bf, bg, e0, jE int32
	var e1, bh, bi, e2, bj, ab, ac, z, e3, bk, bl, e4, bm, ad, e5, e6 int32
	var dg, e7, dh, di, dj, dk, dl, dm, dn, e8, bn, e9, fa, fb, fc, fd int32
	var fe, ff, do, dp, bo, dq, dr, fg, bp, fh, fi, fj, fk, ds, k, dt int32
	var du, fl, fm, fn, jF, t, bq, fo, fp, jG, jH, fq, fr, dv, fs, dw int32
	var A, dx, ft, dy, br, fu, jI, jJ, fv, fw, fx, fy, fz, fA, fB, dz int32
	var dA, dB, fC, dC, dD, dE, fD, dF, fE, fF, fG, fH, fI, bs, ae, fJ int32
	var jK, jL, fK, dG, fL, af, dH, fM, dI, fN, dJ, fO, fP, dK, dL, fQ int32
	var jM, jN, fR, dM, fS, fT, fU, ag, fV, fW, dN, fX, dO, fY, fZ, f0 int32
	var bt, f1, jO, ah, f2, ai, jP, f3, f4, f5, l, dP, f6, bu, jQ, f7 int32
	var f8, f9, ga, gb, dQ, gc, dR, gd, dS, dT, dU, dV, dW, ge, gf, gg int32
	var gh, g, gi, bv, bw, gj, gk, bx, by, gl, jR, bz, aj, jS, gm, jT int32
	var gn, u, bA, bB, gp, gq, bC, bD, gr, jU, bE, ak, jV, gs, jW, gt int32
	var bF, bG, gu, gv, bH, bI, gw, jX, bJ, al, jY, gx, bK, jZ, gy, bL int32
	var am, n, gz, B, j0, gA, gB, dX, j1, bM, bN, gC, gD, bO, bP, gE int32
	var j2, bQ, an, j3, gF, j4, gG, gH, ao, gI, o, j5, j6, C, j7, gJ int32
	var dY, j8, v, gK, dZ, j9, bR, ka, kb, gL, d0, d1, gM, gN, ap, gO int32
	var gP, bS, gQ, d2, d3, kc, f, kd, D, ke, gR, d4, kf, p, gS, d5 int32
	var kg, aq, gT, kh, ki, bT, d6, gU, bU, bV, E, kj, kk, kl, km, F int32
	var kn, ko, kp, kq, gV, gW, kr, gX, ks, d7, gY, ar, gZ, as, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, bW, at, hb, hc, hd, G, kt int32
	var ku, kv, kw, he, hf, d8, kx, au, H, I, hg, d9, J, ky, kz, kA int32
	var kB, hh, hi, ea, kC, hj, hk, kD, hl, kE, kF, eb, kG, hm, hn, ho int32
	var av, ec, kH, kI, hp, kJ, ed, hq, hr, aw, hs, ee, kK, kL, ht, bX int32
	var bY, kM, hu, h, kN, hv, hw, hx, bZ, b0, b1, hy, hz, b2, b3, hA int32
	var b4, b5, hB, kO, hC, b6, b7, hD, hE, b8, b9, ca, hF, cb, ax, hG int32
	var hH, cc, cd, hI, ce, ay, hJ, hK, cf, cg, hL, hM, K, ch, ci, hN int32
	var hO, cj, ck, hP, cl, cm, hQ, kP, hR, cn, co, hS, cp, az, aA, L int32
	var hT, cq, cr, hU, cs, aB, hV, hW, ct, cu, aC, q, hX, N, kQ, hY int32
	var hZ, h0, h1, h2, h3, ef, aD, eg, eh, ei, ej, ek, el, h4, cv, h5 int32
	var h6, h7, h8, h9, ia, ib, ic, id, w, d, ie, ig, ih, cw, cx, cy int32
	var ii, ij, cz, cA, ik, cB, cC, il, kR, im, cD, cE, in, io, cF, cG int32
	var cH, ip, cI, aE, iq, ir, cJ, cK, is, cL, aF, it, iu, cM, cN, iv int32
	var iw, O, cO, cP, ix, iy, cQ, cR, iz, cS, cT, iA, kS, iB, cU, cV int32
	var iC, cW, aG, aH, P, iD, cX, cY, iE, cZ, aI, iF, iG, c0, c1, aJ int32
	var r, iH, Q, kT, iI, iJ, iK, iL, iM, em, aK, en, eo, ep, eq, er int32
	var es, iN, c2, iO, iP, iQ, iR, iS, iT, iU, iV, iW, R int32
	var et, eu, ev, iX, S, iY, iZ, i0, c3, i1, T, i2, i3, i4, c4, i5 int64
	var c5, c6, i6, c7, c8, x, i, i7, i8, i9, ja, c9, U, jb, ew, ex int64
	var jc, jd, ey, je, jf, jg, jh, ji, ez, s, jj, jk, jl, da, V, jm int64
	var eA, eB, jn, jo, eC, jp, jq, jr, js, jt, aL, ju, db, dc, jv, dd int64
	var de, aM, W, eD, jw, jx, jy, jz, eE, jA, jB int64
	_, _, _, _, _, _, _, _, _, _ = jP, jS, jV, jY, j0, j3, kG, kJ, kQ, kT
	jC = m.G0
	X = jC - 16
	m.G0 = X
	aN = l0
	e = l1
	aO = l2
	aP = l3
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = e - 2
	aQ = e - 6
	aR = e - 4
	b = aN
	df = aO
	Y = aP
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aS = (e - b) >> 1
	switch aS {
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
	if aS <= 23 {
		goto B
	}
	if df == 0 {
		goto C
	}
	g = b + aS&-2
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if 129 <= uint32(aS) {
		goto D
	}
	bM = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	bN = base.I32_extend16_s(gi)
	if bN < bM {
		goto E
	}
	gC = bN
F:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(gC)
	if bM < bN {
		goto G
	}
	gD = bN
H:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gD)
	bO = int32(*(*int16)(unsafe.Add(a, uint32(j))))
	bP = int32(*(*int16)(unsafe.Add(a, uint32(g))))
	if bP < bO {
		goto I
	}
	gE = bP
J:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(gE)
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	bQ = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if bO < bP {
		goto K
	}
	an = bP
L:
	j3 = base.B2i32(an < bQ)
	if an < bQ {
		goto M
	}
	gF = bQ
N:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(gF)
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if an < bQ {
		goto O
	}
	gG = an
P:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gG)
Q:
	gH = 1
	ao = df - gH
	gI = Y & gH
	if gI != 0 {
		goto j
	}
	o = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	j5 = int32(*(*int16)(unsafe.Add(a, uint32(b-2))))
	if j5 < o {
		goto j
	}
	j6 = int32(*(*int16)(unsafe.Add(a, uint32(j))))
	if j6 <= o {
		goto R
	}
	gJ = b
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dY = gJ + 2
	j8 = int32(*(*int16)(unsafe.Add(a, uint32(dY))))
	if j8 <= o {
		gJ = dY
		goto S
	}
	v = dY
k:
	if uint32(v) < uint32(e) {
		goto T
	}
	bR = e
U:
	if uint32(v) < uint32(bR) {
		goto V
	}
	d2 = v
W:
	d3 = d2 - 2
	if d3 != b {
		goto X
	}
Y:
	*(*uint16)(unsafe.Add(a, uint32(d3))) = uint16(o)
	b = d2
	df = ao
	Y = 0
	goto w
Z:
	m.G0 = X + 16
	m.StepsLeft = c
	return
a:
	goto Z
aa:
	et = 0
	f = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	kd = int32(*(*int16)(unsafe.Add(a, uint32(e-2))))
	if kd <= f {
		goto ab
	}
	gR = b
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d4 = gR + 2
	kf = int32(*(*int16)(unsafe.Add(a, uint32(d4))))
	if kf <= f {
		gR = d4
		goto ac
	}
	p = d4
l:
	if uint32(p) < uint32(e) {
		goto ad
	}
	aq = e
ae:
	gT = base.B2i32(uint32(aq) <= uint32(p))
	if gT == 0 {
		goto af
	}
	bT = p
ag:
	d6 = aq - 2
	gU = d6 - bT
	if 253 <= gU {
		goto ah
	}
	g4 = 1
	g5 = bT
	g6 = d6
	g7 = g4
	i7 = et
	g8 = gU >> (uint(g4) % 32)
ai:
	g9 = g8 + 1
	ha = base.I32_div_s(g9, int32(2))
	bW = g5
	at = ha
	hb = g6
	hc = g7
	i8 = i7
	hd = g9 - ha
aj:
	if at <= 0 {
		goto ak
	}
	i9 = base.I64_extend_i32_u(at)
	ja = i9 & 3
	c9 = 0
	if 4 <= uint32(at) {
		goto al
	}
	hf = bW
	jc = c9
	jd = c9
am:
	d8 = hf
	ey = jc
	je = jd
	jf = ja
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kx = int32(*(*int16)(unsafe.Add(a, uint32(d8))))
	jg = base.I64_extend_i32_u(base.B2i32(f <= kx))<<(uint(ey)%64) | je
	jh = 1
	ji = jf - jh
	if ji != 0 {
		d8 = d8 + 2
		ey = ey + jh
		je = jg
		jf = ji
		goto an
	}
	ez = jg
m:
	au = bW
	H = hd
	I = hb
	hg = hc
	d9 = at
	s = ez
	jj = i8
ao:
	if hg == 0 {
		aL = jj
		goto n
	}
	if H <= 0 {
		goto ap
	}
	jk = base.I64_extend_i32_u(H)
	jl = jk & 3
	da = 0
	if 4 <= uint32(H) {
		goto aq
	}
	hi = I
	jn = da
	jo = da
ar:
	ea = hi
	eC = jn
	jp = jo
	jq = jl
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kC = int32(*(*int16)(unsafe.Add(a, uint32(ea))))
	jr = base.I64_extend_i32_u(base.B2i32(kC < f))<<(uint(eC)%64) | jp
	js = 1
	jt = jq - js
	if jt != 0 {
		ea = ea - 2
		eC = eC + js
		jp = jr
		jq = jt
		goto as
	}
	aL = jr
n:
	ju = 0
	if base.B2i32(s == ju)|base.B2i32(aL == ju) != 0 {
		aM = s
		W = aL
		goto o
	}
	db = s
	dc = aL
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hj = 1
	hk = au + base.I32_wrap_i64(base.I64_ctz(db))<<(uint(hj)%32)
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(hk))))
	hl = I - base.I32_wrap_i64(base.I64_ctz(dc))<<(uint(hj)%32)
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(hl))))
	*(*uint16)(unsafe.Add(a, uint32(hk))) = uint16(kE)
	*(*uint16)(unsafe.Add(a, uint32(hl))) = uint16(kD)
	jv = 1
	dd = (db - jv) & db
	de = (dc - jv) & dc
	if de == 0 {
		aM = dd
		W = de
		goto o
	}
	if dd != 0 {
		db = dd
		dc = de
		goto at
	}
	aM = dd
	W = de
o:
	kF = base.B2i32(aM == 0)
	if aM == 0 {
		goto au
	}
	eb = 0
av:
	kG = base.B2i32(W == 0)
	if W == 0 {
		goto aw
	}
	hm = 0
ax:
	hn = I - hm<<1
	if kF == 0 {
		hq = eb
		jz = aM
		hr = hn
		goto p
	}
	ho = au + eb<<1
	if W == 0 {
		bX = ho
		goto g
	}
	av = ho
	eD = W
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jw = -1
	jx = base.I64_clz(eD)
	jy = eD & (jw<<(uint(jx^63)%64) ^ jw)
	ec = hn + base.I32_wrap_i64(jx)<<1 - 126
	if ec != av {
		goto az
	}
aA:
	hp = av + 2
	if base.B2i32(jy == 0) == 0 {
		av = hp
		eD = jy
		goto ay
	}
	bX = hp
g:
	bY = bX - 2
	if bY != b {
		goto aB
	}
aC:
	hu = X + 4
	*(*int32)(unsafe.Add(a, uint32(hu))) = bY
	*(*uint16)(unsafe.Add(a, uint32(bY))) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint32(hu)+4)) = uint8(gT)
	h = *(*int32)(unsafe.Add(a, uint32(X)+4))
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if kN != 1 {
		goto q
	}
	switch (h - b) >> 1 {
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
	ct = int32(*(*int16)(unsafe.Add(a, uint32(b)+2)))
	cu = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cu < ct {
		goto aH
	}
	aC = cu
aI:
	q = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if q < aC {
		goto aJ
	}
	hX = q
aK:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(hX)
	if ct < cu {
		goto aL
	}
	N = cu
aM:
	kQ = base.B2i32(q < N)
	if q < N {
		goto aN
	}
	hY = N
aO:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(hY)
	if aC < q {
		goto aP
	}
	hZ = q
aQ:
	if q < N {
		goto aR
	}
	h0 = hZ
aS:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(h0)
	h1 = b + 6
	if h1 == h {
		goto d
	}
	h2 = 4
	ef = b + h2
	eg = h1
	ei = h2
	ek = 0
	h3 = ef
	aD = eg
	eh = ei
	ej = ek
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	el = int32(*(*int16)(unsafe.Add(a, uint32(aD))))
	h4 = int32(*(*int16)(unsafe.Add(a, uint32(h3))))
	if h4 <= el {
		ib = ej
		goto r
	}
	cv = eh
	h5 = h4
aU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(b+cv+2))) = uint16(h5)
	if cv == 0 {
		h9 = b
		goto aV
	}
	h6 = cv - 2
	h7 = h6 + b
	h8 = int32(*(*int16)(unsafe.Add(a, uint32(h7))))
	if el < h8 {
		cv = h6
		h5 = h8
		goto aU
	}
	h9 = h7 + 2
aV:
	*(*uint16)(unsafe.Add(a, uint32(h9))) = uint16(el)
	ia = ej + 1
	if ia != 8 {
		ib = ia
		goto r
	}
	w = base.B2i32(aD+2 == h)
b:
	d = h + 2
	switch (e - d) >> 1 {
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
	c0 = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if c1 < c0 {
		goto a0
	}
	aJ = c1
a1:
	r = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	if r < aJ {
		goto a2
	}
	iH = r
a3:
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(iH)
	if c0 < c1 {
		goto a4
	}
	Q = c1
a5:
	kT = base.B2i32(r < Q)
	if r < Q {
		goto a6
	}
	iI = Q
a7:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(iI)
	if aJ < r {
		goto a8
	}
	iJ = r
a9:
	if r < Q {
		goto ba
	}
	iK = iJ
bb:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(iK)
	iL = h + 8
	if iL == e {
		goto e
	}
	em = h + 6
	en = iL
	ep = 4
	er = 0
	iM = em
	aK = en
	eo = ep
	eq = er
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	es = int32(*(*int16)(unsafe.Add(a, uint32(aK))))
	iN = int32(*(*int16)(unsafe.Add(a, uint32(iM))))
	if iN <= es {
		iU = eq
		goto s
	}
	c2 = eo
	iO = iN
bd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(d+c2+2))) = uint16(iO)
	if c2 == 0 {
		iS = d
		goto be
	}
	iP = c2 - 2
	iQ = iP + d
	iR = int32(*(*int16)(unsafe.Add(a, uint32(iQ))))
	if es < iR {
		c2 = iP
		iO = iR
		goto bd
	}
	iS = iQ + 2
be:
	*(*uint16)(unsafe.Add(a, uint32(iS))) = uint16(es)
	iT = eq + 1
	if iT != 8 {
		iU = iT
		goto s
	}
	R = base.B2i32(aK+2 == e)
c:
	if R != 0 {
		goto bf
	}
	if w == 0 {
		goto q
	}
	aN = d
	aO = ao
	aP = Y
	goto f
A:
	a9 = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	ba = int32(*(*int16)(unsafe.Add(a, uint32(b)+2)))
	if ba < a9 {
		goto bg
	}
	eV = ba
bh:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(eV)
	if a9 < ba {
		goto bi
	}
	eW = ba
bj:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(eW)
	y = e - 2
	bb = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	bc = int32(*(*int16)(unsafe.Add(a, uint32(y))))
	if bc < bb {
		goto bk
	}
	eX = bc
bl:
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(eX)
	if bb < bc {
		goto bm
	}
	eY = bc
bn:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(eY)
	bd = int32(*(*int16)(unsafe.Add(a, uint32(y))))
	be = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if be < bd {
		goto bo
	}
	eZ = be
bp:
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(eZ)
	if bd < be {
		goto bq
	}
	bf = be
br:
	bg = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	if bg < bf {
		goto bs
	}
	e0 = bg
bt:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(e0)
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if bf < bg {
		goto bu
	}
	e1 = bg
bv:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(e1)
	bh = int32(*(*int16)(unsafe.Add(a, uint32(b)+2)))
	bi = int32(*(*int16)(unsafe.Add(a, uint32(y))))
	if bi < bh {
		goto bw
	}
	e2 = bi
bx:
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(e2)
	bj = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	ab = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if ab < bj {
		goto by
	}
	ac = ab
bz:
	if bh < bi {
		goto bA
	}
	z = bi
bB:
	if z < ac {
		goto bC
	}
	e3 = z
bD:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(e3)
	bk = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if bj < ab {
		goto bE
	}
	bl = ab
bF:
	if bl < bk {
		goto bG
	}
	e4 = bk
bH:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(e4)
	if ac < z {
		goto bI
	}
	bm = z
bJ:
	if bk < bl {
		goto bK
	}
	ad = bk
bL:
	if ad < bm {
		goto bM
	}
	e5 = ad
bN:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(e5)
	if bm < ad {
		goto bO
	}
	e6 = ad
bP:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(e6)
	goto a
z:
	a0 = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	a1 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if a1 < a0 {
		goto bQ
	}
	eN = a1
bR:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eN)
	if a0 < a1 {
		goto bS
	}
	eO = a1
bT:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(eO)
	a2 = e - 2
	a3 = int32(*(*int16)(unsafe.Add(a, uint32(b)+2)))
	a4 = int32(*(*int16)(unsafe.Add(a, uint32(a2))))
	if a4 < a3 {
		goto bU
	}
	eP = a4
bV:
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(eP)
	a5 = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if a3 < a4 {
		goto bW
	}
	Z = a4
bX:
	if Z < a5 {
		goto bY
	}
	eQ = Z
bZ:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(eQ)
	if a5 < Z {
		goto b0
	}
	eR = Z
b1:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(eR)
	a6 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	a7 = int32(*(*int16)(unsafe.Add(a, uint32(a2))))
	if a7 < a6 {
		goto b2
	}
	eS = a7
b3:
	*(*uint16)(unsafe.Add(a, uint32(a2))) = uint16(eS)
	a8 = int32(*(*int16)(unsafe.Add(a, uint32(b)+2)))
	if a6 < a7 {
		goto b4
	}
	aa = a7
b5:
	if aa < a8 {
		goto b6
	}
	eT = aa
b7:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eT)
	if a8 < aa {
		goto b8
	}
	eU = aa
b9:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(eU)
	goto a
y:
	aT = e - 2
	aU = int32(*(*int16)(unsafe.Add(a, uint32(b)+2)))
	aV = int32(*(*int16)(unsafe.Add(a, uint32(aT))))
	if aV < aU {
		goto ca
	}
	eI = aV
cb:
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(eI)
	if aU < aV {
		goto cc
	}
	eJ = aV
cd:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(eJ)
	aW = int32(*(*int16)(unsafe.Add(a, uint32(aT))))
	aX = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if aX < aW {
		goto ce
	}
	eK = aX
cf:
	*(*uint16)(unsafe.Add(a, uint32(aT))) = uint16(eK)
	if aW < aX {
		goto cg
	}
	aY = aX
ch:
	aZ = int32(*(*int16)(unsafe.Add(a, uint32(b)+2)))
	if aZ < aY {
		goto ci
	}
	eL = aZ
cj:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(eL)
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if aY < aZ {
		goto ck
	}
	eM = aZ
cl:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(eM)
	goto a
x:
	eF = e - 2
	eG = int32(*(*int16)(unsafe.Add(a, uint32(eF))))
	eH = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if eH <= eG {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(eG)
	*(*uint16)(unsafe.Add(a, uint32(eF))) = uint16(eH)
	goto a
ca:
	eI = aU
	goto cb
cc:
	eJ = aU
	goto cd
ce:
	eK = aW
	goto cf
cg:
	aY = aW
	goto ch
ci:
	eL = aY
	goto cj
ck:
	eM = jD
	goto cl
bQ:
	eN = a0
	goto bR
bS:
	eO = a0
	goto bT
bU:
	eP = a3
	goto bV
bW:
	Z = a3
	goto bX
bY:
	eQ = a5
	goto bZ
b0:
	eR = a5
	goto b1
b2:
	eS = a6
	goto b3
b4:
	aa = a6
	goto b5
b6:
	eT = a8
	goto b7
b8:
	eU = a8
	goto b9
bg:
	eV = a9
	goto bh
bi:
	eW = a9
	goto bj
bk:
	eX = bb
	goto bl
bm:
	eY = bb
	goto bn
bo:
	eZ = bd
	goto bp
bq:
	bf = bd
	goto br
bs:
	e0 = bf
	goto bt
bu:
	e1 = jE
	goto bv
bw:
	e2 = bh
	goto bx
by:
	ac = bj
	goto bz
bA:
	z = bh
	goto bB
bC:
	e3 = ac
	goto bD
bE:
	bl = bj
	goto bF
bG:
	e4 = ab
	goto bH
bI:
	bm = ac
	goto bJ
bK:
	ad = bl
	goto bL
bM:
	e5 = bm
	goto bN
bO:
	e6 = z
	goto bP
B:
	dg = b + 2
	e7 = base.B2i32(b == e) | base.B2i32(dg == e)
	if Y&1 != 0 {
		goto cm
	}
	if e7 != 0 {
		goto a
	}
	dp = b
	dq = dg
	do = dp
	bo = dq
cn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dr = int32(*(*int16)(unsafe.Add(a, uint32(do)+2)))
	fg = int32(*(*int16)(unsafe.Add(a, uint32(do))))
	if dr < fg {
		goto co
	}
cp:
	fk = bo + 2
	if e != fk {
		dp = bo
		dq = fk
		do = dp
		bo = dq
		goto cn
	}
	goto a
cm:
	if e7 != 0 {
		goto a
	}
	di = 0
	dk = dg
	dm = b
	dh = di
	dj = dk
	dl = dm
cq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dn = int32(*(*int16)(unsafe.Add(a, uint32(dl)+2)))
	e8 = int32(*(*int16)(unsafe.Add(a, uint32(dl))))
	if dn < e8 {
		goto cr
	}
cs:
	fe = 2
	ff = dj + fe
	if e != ff {
		di = dh + fe
		dk = ff
		dm = dj
		dh = di
		dj = dk
		dl = dm
		goto cq
	}
	goto a
cr:
	bn = dh
	e9 = e8
ct:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(b+bn+2))) = uint16(e9)
	if bn == 0 {
		fd = b
		goto cu
	}
	fa = bn - 2
	fb = fa + b
	fc = int32(*(*int16)(unsafe.Add(a, uint32(fb))))
	if dn < fc {
		bn = fa
		e9 = fc
		goto ct
	}
	fd = fb + 2
cu:
	*(*uint16)(unsafe.Add(a, uint32(fd))) = uint16(dn)
	goto cs
co:
	bp = bo
	fh = fg
cv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(bp))) = uint16(fh)
	fi = bp - 2
	fj = int32(*(*int16)(unsafe.Add(a, uint32(bp-4))))
	if dr < fj {
		bp = fi
		fh = fj
		goto cv
	}
	*(*uint16)(unsafe.Add(a, uint32(fi))) = uint16(dr)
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
	ds = e - b
	k = ds >> 1
	if k < 2 {
		goto t
	}
	dt = 1
	du = k + int32(uint32(ds)>>(uint(dt)%32))&dt - dt
	if 0 < du {
		goto cy
	}
cz:
	fx = 2
	fy = k - fx
	fz = b + fy&-2
	fA = int32(*(*int16)(unsafe.Add(a, uint32(fz))))
	fB = e - fx
	dz = int32(*(*int16)(unsafe.Add(a, uint32(fB))))
	if dz <= fA {
		goto t
	}
	dB = int32(uint32(fy) >> 1)
	dC = fB
	dE = fz
	dF = fA
	dA = dB
	fC = dC
	dD = dE
	fD = dF
cA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(fC))) = uint16(fD)
	if dA == 0 {
		goto cB
	}
	fE = 1
	fF = dA - fE
	fG = b + fF&-2
	fH = int32(*(*int16)(unsafe.Add(a, uint32(fG))))
	if fH < dz {
		dB = int32(uint32(fF) >> (uint(fE) % 32))
		dC = dD
		dE = fG
		dF = fH
		dA = dB
		fC = dC
		dD = dE
		fD = dF
		goto cA
	}
cB:
	*(*uint16)(unsafe.Add(a, uint32(dD))) = uint16(dz)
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
	fl = 2
	fm = du - fl
	fn = int32(uint32(fm) >> 1)
	jF = base.I32_div_s(fm, fl)
	t = jF
cG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(du == 1)|base.B2i32(uint32(fn) < uint32(t)) != 0 {
		goto u
	}
	bq = 1
	fo = t << (uint(bq) % 32)
	fp = fo | bq
	jG = int32(*(*int16)(unsafe.Add(a, uint32(b+fp<<(uint(bq)%32)))))
	jH = int32(*(*int16)(unsafe.Add(a, uint32(b+t<<2+4))))
	fq = fp + base.B2i32(jG < jH)
	fr = int32(*(*int16)(unsafe.Add(a, uint32(b+fq<<(uint(bq)%32)))))
	dv = int32(*(*int16)(unsafe.Add(a, uint32(fo+b))))
	if fr < dv {
		goto u
	}
	dw = t
	dx = fq
	dy = fr
	fs = dw
	A = dx
	ft = dy
cH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(b+fs<<1))) = uint16(ft)
	if fn < A {
		goto cI
	}
	br = 1
	fu = A<<(uint(br)%32) | br
	jI = int32(*(*int16)(unsafe.Add(a, uint32(b+fu<<(uint(br)%32)))))
	jJ = int32(*(*int16)(unsafe.Add(a, uint32(b+A<<2+4))))
	fv = fu + base.B2i32(jI < jJ)
	fw = int32(*(*int16)(unsafe.Add(a, uint32(b+fv<<(uint(br)%32)))))
	if dv <= fw {
		dw = A
		dx = fv
		dy = fw
		fs = dw
		A = dx
		ft = dy
		goto cH
	}
cI:
	*(*uint16)(unsafe.Add(a, uint32(b+A<<1))) = uint16(dv)
u:
	if 0 < t {
		t = t - 1
		goto cG
	}
	goto cz
cC:
	fI = 2
	bs = e
cJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ae = int32(*(*int16)(unsafe.Add(a, uint32(bs))))
	fJ = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if fJ <= ae {
		goto h
	}
	*(*uint16)(unsafe.Add(a, uint32(bs))) = uint16(fJ)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ae)
	if k < fI {
		goto h
	}
	if base.B2i32(ds == 4) == 0 {
		goto cK
	}
	dG = 1
cL:
	fL = int32(*(*int16)(unsafe.Add(a, uint32(b+dG<<1))))
	if fL < ae {
		goto h
	}
	dH = dG
	dI = 0
	dJ = fL
	af = dH
	fM = dI
	fN = dJ
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(b+fM<<1))) = uint16(fN)
	if int32(uint32(k-fI)>>1) < af {
		goto cN
	}
	fO = 1
	fP = af << (uint(fO) % 32)
	dK = fP | fO
	dL = fP + 2
	if dL < k {
		goto cO
	}
	dM = dK
cP:
	fS = int32(*(*int16)(unsafe.Add(a, uint32(b+dM<<1))))
	if ae <= fS {
		dH = dM
		dI = af
		dJ = fS
		af = dH
		fM = dI
		fN = dJ
		goto cM
	}
cN:
	*(*uint16)(unsafe.Add(a, uint32(b+af<<1))) = uint16(ae)
h:
	fT = bs + 2
	if fT != e {
		bs = fT
		goto cJ
	}
	goto cD
cK:
	jK = int32(*(*int16)(unsafe.Add(a, uint32(b)+2)))
	jL = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if jK < jL {
		goto cQ
	}
	fK = 1
cR:
	dG = fK
	goto cL
cQ:
	fK = 2
	goto cR
cO:
	fQ = 1
	jM = int32(*(*int16)(unsafe.Add(a, uint32(b+dK<<(uint(fQ)%32)))))
	jN = int32(*(*int16)(unsafe.Add(a, uint32(b+dL<<(uint(fQ)%32)))))
	if jM < jN {
		goto cS
	}
	fR = dK
cT:
	dM = fR
	goto cP
cS:
	fR = dL
	goto cT
cE:
	fU = e
	ag = k
cU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	fW = 0
	dN = b
cV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fX = 1
	dO = fW << (uint(fX) % 32)
	fY = dO | fX
	fZ = dN + dO
	f0 = 2
	bt = fZ + f0
	f1 = dO + f0
	if ag <= f1 {
		goto cW
	}
	ah = int32(*(*int16)(unsafe.Add(a, uint32(bt))))
	f2 = fZ + 4
	ai = int32(*(*int16)(unsafe.Add(a, uint32(f2))))
	jP = base.B2i32(ah < ai)
	if ah < ai {
		goto cX
	}
	f3 = fY
cY:
	if ah < ai {
		goto cZ
	}
	f4 = bt
c0:
	if ai < ah {
		goto c1
	}
	f5 = ai
c2:
	l = f4
	dP = f3
	f6 = f5
c3:
	*(*uint16)(unsafe.Add(a, uint32(dN))) = uint16(f6)
	if dP <= int32(uint32(ag-2)>>1) {
		fW = dP
		dN = l
		goto cV
	}
	bu = fU - 2
	if bu == l {
		goto c4
	}
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(jQ)
	*(*uint16)(unsafe.Add(a, uint32(bu))) = uint16(fV)
	f7 = 2
	f8 = (l - b + f7) >> 1
	if f8 < f7 {
		goto i
	}
	f9 = f8 - 2
	ga = b + f9&-2
	gb = int32(*(*int16)(unsafe.Add(a, uint32(ga))))
	dQ = int32(*(*int16)(unsafe.Add(a, uint32(l))))
	if dQ <= gb {
		goto i
	}
	dR = l
	dS = gb
	dU = int32(uint32(f9) >> 1)
	dW = ga
	gc = dR
	gd = dS
	dT = dU
	dV = dW
c5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(gc))) = uint16(gd)
	if dT == 0 {
		goto c6
	}
	ge = 1
	gf = dT - ge
	gg = b + gf&-2
	gh = int32(*(*int16)(unsafe.Add(a, uint32(gg))))
	if gh < dQ {
		dR = dV
		dS = gh
		dU = int32(uint32(gf) >> (uint(ge) % 32))
		dW = gg
		gc = dR
		gd = dS
		dT = dU
		dV = dW
		goto c5
	}
c6:
	*(*uint16)(unsafe.Add(a, uint32(dV))) = uint16(dQ)
i:
	if 2 < ag {
		fU = bu
		ag = ag - 1
		goto cU
	}
	goto cF
cW:
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	l = bt
	dP = fY
	f6 = jO
	goto c3
cX:
	f3 = f1
	goto cY
cZ:
	f4 = f2
	goto c0
c1:
	f5 = ah
	goto c2
c4:
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(fV)
	goto i
D:
	bv = int32(*(*int16)(unsafe.Add(a, uint32(g))))
	bw = base.I32_extend16_s(gi)
	if bw < bv {
		goto c7
	}
	gj = bw
c8:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(gj)
	if bv < bw {
		goto c9
	}
	gk = bw
da:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(gk)
	bx = int32(*(*int16)(unsafe.Add(a, uint32(j))))
	by = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if by < bx {
		goto db
	}
	gl = by
dc:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(gl)
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	bz = int32(*(*int16)(unsafe.Add(a, uint32(g))))
	if bx < by {
		goto dd
	}
	aj = by
de:
	jS = base.B2i32(aj < bz)
	if aj < bz {
		goto df
	}
	gm = bz
dg:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gm)
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if aj < bz {
		goto dh
	}
	gn = aj
di:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(gn)
	u = g - 2
	bA = int32(*(*int16)(unsafe.Add(a, uint32(u))))
	bB = int32(*(*int16)(unsafe.Add(a, uint32(aR))))
	if bB < bA {
		goto dj
	}
	gp = bB
dk:
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(gp)
	if bA < bB {
		goto dl
	}
	gq = bB
dm:
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(gq)
	bC = int32(*(*int16)(unsafe.Add(a, uint32(aR))))
	bD = int32(*(*int16)(unsafe.Add(a, uint32(b)+2)))
	if bD < bC {
		goto dn
	}
	gr = bD
do:
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(gr)
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	bE = int32(*(*int16)(unsafe.Add(a, uint32(u))))
	if bC < bD {
		goto dp
	}
	ak = bD
dq:
	jV = base.B2i32(ak < bE)
	if ak < bE {
		goto dr
	}
	gs = bE
ds:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(gs)
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	if ak < bE {
		goto dt
	}
	gt = ak
du:
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(gt)
	bF = int32(*(*int16)(unsafe.Add(a, uint32(g)+2)))
	bG = int32(*(*int16)(unsafe.Add(a, uint32(aQ))))
	if bG < bF {
		goto dv
	}
	gu = bG
dw:
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(gu)
	if bF < bG {
		goto dx
	}
	gv = bG
dy:
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(gv)
	bH = int32(*(*int16)(unsafe.Add(a, uint32(aQ))))
	bI = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if bI < bH {
		goto dz
	}
	gw = bI
dA:
	*(*uint16)(unsafe.Add(a, uint32(aQ))) = uint16(gw)
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	bJ = int32(*(*int16)(unsafe.Add(a, uint32(g)+2)))
	if bH < bI {
		goto dB
	}
	al = bI
dC:
	jY = base.B2i32(al < bJ)
	if al < bJ {
		goto dD
	}
	gx = bJ
dE:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(gx)
	bK = int32(*(*int16)(unsafe.Add(a, uint32(g))))
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if al < bJ {
		goto dF
	}
	gy = al
dG:
	bL = base.I32_extend16_s(gy)
	if bL < bK {
		goto dH
	}
	am = bL
dI:
	n = int32(*(*int16)(unsafe.Add(a, uint32(u))))
	if n < am {
		goto dJ
	}
	gz = n
dK:
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(gz)
	if bK < bL {
		goto dL
	}
	B = bL
dM:
	j0 = base.B2i32(n < B)
	if n < B {
		goto dN
	}
	gA = B
dO:
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(gA)
	if am < n {
		goto dP
	}
	gB = n
dQ:
	if n < B {
		goto dR
	}
	dX = gB
dS:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dX)
	j1 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(dX)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(j1)
	goto Q
c7:
	gj = bv
	goto c8
c9:
	gk = bv
	goto da
db:
	gl = bx
	goto dc
dd:
	aj = bx
	goto de
df:
	gm = jR
	goto dg
dh:
	gn = jT
	goto di
dj:
	gp = bA
	goto dk
dl:
	gq = bA
	goto dm
dn:
	gr = bC
	goto do
dp:
	ak = bC
	goto dq
dr:
	gs = jU
	goto ds
dt:
	gt = jW
	goto du
dv:
	gu = bF
	goto dw
dx:
	gv = bF
	goto dy
dz:
	gw = bH
	goto dA
dB:
	al = bH
	goto dC
dD:
	gx = jX
	goto dE
dF:
	gy = jZ
	goto dG
dH:
	am = bK
	goto dI
dJ:
	gz = am
	goto dK
dL:
	B = bK
	goto dM
dN:
	gA = n
	goto dO
dP:
	gB = am
	goto dQ
dR:
	dX = B
	goto dS
E:
	gC = bM
	goto F
G:
	gD = bM
	goto H
I:
	gE = bO
	goto J
K:
	an = bO
	goto L
M:
	gF = j2
	goto N
O:
	gG = j4
	goto P
j:
	goto aa
R:
	C = b + 2
dT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(C) {
		v = C
		goto k
	}
	j7 = int32(*(*int16)(unsafe.Add(a, uint32(C))))
	if j7 <= o {
		C = C + 2
		goto dT
	}
	v = C
	goto k
T:
	gK = e
dU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dZ = gK - 2
	j9 = int32(*(*int16)(unsafe.Add(a, uint32(dZ))))
	if o < j9 {
		gK = dZ
		goto dU
	}
	bR = dZ
	goto U
V:
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	gL = ka
	d0 = v
	d1 = bR
	gM = kb
dV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(d0))) = uint16(gL)
	*(*uint16)(unsafe.Add(a, uint32(d1))) = uint16(gM)
	gN = d0
dW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ap = gN + 2
	gO = int32(*(*int16)(unsafe.Add(a, uint32(ap))))
	if gO <= o {
		gN = ap
		goto dW
	}
	gP = d1
dX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bS = gP - 2
	gQ = int32(*(*int16)(unsafe.Add(a, uint32(bS))))
	if o < gQ {
		gP = bS
		goto dX
	}
	if uint32(ap) < uint32(bS) {
		gL = gQ
		d0 = ap
		d1 = bS
		gM = gO
		goto dV
	}
	d2 = ap
	goto W
X:
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(d3))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(kc)
	goto Y
ab:
	D = b + 2
dY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(D) {
		p = D
		goto l
	}
	ke = int32(*(*int16)(unsafe.Add(a, uint32(D))))
	if ke <= f {
		D = D + 2
		goto dY
	}
	p = D
	goto l
ad:
	gS = e
dZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d5 = gS - 2
	kg = int32(*(*int16)(unsafe.Add(a, uint32(d5))))
	if f < kg {
		gS = d5
		goto dZ
	}
	aq = d5
	goto ae
af:
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(ki)
	*(*uint16)(unsafe.Add(a, uint32(aq))) = uint16(kh)
	bT = p + 2
	goto ag
ah:
	bU = bT
	bV = d6
	eu = et
	ev = et
d0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if eu == 0 {
		goto d1
	}
	c3 = eu
d2:
	if ev == 0 {
		goto d3
	}
	c4 = ev
d4:
	i5 = 0
	if base.B2i32(c3 == i5)|base.B2i32(c4 == i5) != 0 {
		x = c3
		i = c4
		goto v
	}
	c5 = c3
	c6 = c4
d5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gV = 1
	gW = bU + base.I32_wrap_i64(base.I64_ctz(c5))<<(uint(gV)%32)
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(gW))))
	gX = bV - base.I32_wrap_i64(base.I64_ctz(c6))<<(uint(gV)%32)
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(gX))))
	*(*uint16)(unsafe.Add(a, uint32(gW))) = uint16(ks)
	*(*uint16)(unsafe.Add(a, uint32(gX))) = uint16(kr)
	i6 = 1
	c7 = (c5 - i6) & c5
	c8 = (c6 - i6) & c6
	if c8 == 0 {
		x = c7
		i = c8
		goto v
	}
	if c7 != 0 {
		c5 = c7
		c6 = c8
		goto d5
	}
	x = c7
	i = c8
v:
	d7 = base.B2i32(i == 0)
	if i == 0 {
		goto d6
	}
	gY = 0
d7:
	ar = bV + gY
	if x == 0 {
		goto d8
	}
	gZ = 0
d9:
	as = bU + gZ
	g0 = ar - as
	if 252 < g0 {
		bU = as
		bV = ar
		eu = x
		ev = i
		goto d0
	}
	g1 = g0 >> 1
	if x|i == 0 {
		g5 = as
		g6 = ar
		g7 = d7
		i7 = i
		g8 = g1
		goto ai
	}
	g2 = g1 - 63
	g3 = 64
	if x == 0 {
		bW = as
		at = g2
		hb = ar
		hc = d7
		i8 = i
		hd = g3
		goto aj
	}
	au = as
	H = g2
	I = ar
	hg = d7
	d9 = g3
	s = x
	jj = i
	goto ao
d1:
	iX = 0
	E = bU
	S = iX
	iY = iX
ea:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kj = int32(*(*int16)(unsafe.Add(a, uint32(E))))
	kk = int32(*(*int16)(unsafe.Add(a, uint32(E+2))))
	kl = int32(*(*int16)(unsafe.Add(a, uint32(E+4))))
	km = int32(*(*int16)(unsafe.Add(a, uint32(E+6))))
	iZ = base.I64_extend_i32_u(base.B2i32(f <= kj))<<(uint(S)%64) | iY | base.I64_extend_i32_u(base.B2i32(f <= kk))<<(uint(S+1)%64) | base.I64_extend_i32_u(base.B2i32(f <= kl))<<(uint(S+2)%64) | base.I64_extend_i32_u(base.B2i32(f <= km))<<(uint(S+3)%64)
	i0 = S + 4
	if i0 != 64 {
		E = E + 8
		S = i0
		iY = iZ
		goto ea
	}
	c3 = iZ
	goto d2
d3:
	i1 = 0
	F = bV
	T = i1
	i2 = i1
eb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kn = int32(*(*int16)(unsafe.Add(a, uint32(F))))
	ko = int32(*(*int16)(unsafe.Add(a, uint32(F-2))))
	kp = int32(*(*int16)(unsafe.Add(a, uint32(F-4))))
	kq = int32(*(*int16)(unsafe.Add(a, uint32(F-6))))
	i3 = base.I64_extend_i32_u(base.B2i32(kn < f))<<(uint(T)%64) | i2 | base.I64_extend_i32_u(base.B2i32(ko < f))<<(uint(T+1)%64) | base.I64_extend_i32_u(base.B2i32(kp < f))<<(uint(T+2)%64) | base.I64_extend_i32_u(base.B2i32(kq < f))<<(uint(T+3)%64)
	i4 = T + 4
	if i4 != 64 {
		F = F - 8
		T = i4
		i2 = i3
		goto eb
	}
	c4 = i3
	goto d4
d6:
	gY = -128
	goto d7
d8:
	gZ = 128
	goto d9
ak:
	ez = 0
	goto m
al:
	G = bW
	U = c9
	jb = c9
ec:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kt = int32(*(*int16)(unsafe.Add(a, uint32(G))))
	ku = int32(*(*int16)(unsafe.Add(a, uint32(G+2))))
	kv = int32(*(*int16)(unsafe.Add(a, uint32(G+4))))
	kw = int32(*(*int16)(unsafe.Add(a, uint32(G+6))))
	ew = base.I64_extend_i32_u(base.B2i32(f <= kt))<<(uint(U)%64) | jb | base.I64_extend_i32_u(base.B2i32(f <= ku))<<(uint(U+1)%64) | base.I64_extend_i32_u(base.B2i32(f <= kv))<<(uint(U+2)%64) | base.I64_extend_i32_u(base.B2i32(f <= kw))<<(uint(U+3)%64)
	he = G + 8
	ex = U + 4
	if ex != i9&2147483644 {
		G = he
		U = ex
		jb = ew
		goto ec
	}
	if ja == 0 {
		ez = ew
		goto m
	}
	hf = he
	jc = ex
	jd = ew
	goto am
p:
	aw = hr
	eE = jz
ed:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jA = -1
	hs = base.I32_wrap_i64(base.I64_clz(eE)) ^ 63
	jB = eE & (jA<<(uint(base.I64_extend_i32_u(hs))%64) ^ jA)
	ee = au + hq<<1 + hs<<1
	if ee != aw {
		goto ee
	}
ef:
	ht = aw - 2
	if base.B2i32(jB == 0) == 0 {
		aw = ht
		eE = jB
		goto ed
	}
	bX = ht + 2
	goto g
ap:
	kJ = base.B2i32(s == 0)
	if s == 0 {
		goto eg
	}
	ed = 0
eh:
	if s == 0 {
		goto ei
	}
	hq = ed
	jz = s
	hr = I - H<<1
	goto p
aq:
	J = I
	V = da
	jm = da
ej:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ky = int32(*(*int16)(unsafe.Add(a, uint32(J))))
	kz = int32(*(*int16)(unsafe.Add(a, uint32(J-2))))
	kA = int32(*(*int16)(unsafe.Add(a, uint32(J-4))))
	kB = int32(*(*int16)(unsafe.Add(a, uint32(J-6))))
	eA = base.I64_extend_i32_u(base.B2i32(ky < f))<<(uint(V)%64) | jm | base.I64_extend_i32_u(base.B2i32(kz < f))<<(uint(V+1)%64) | base.I64_extend_i32_u(base.B2i32(kA < f))<<(uint(V+2)%64) | base.I64_extend_i32_u(base.B2i32(kB < f))<<(uint(V+3)%64)
	hh = J - 8
	eB = V + 4
	if eB != jk&2147483644 {
		J = hh
		V = eB
		jm = eA
		goto ej
	}
	if jl == 0 {
		aL = eA
		goto n
	}
	hi = hh
	jn = eB
	jo = eA
	goto ar
au:
	eb = d9
	goto av
aw:
	hm = H
	goto ax
az:
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(ec))))
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(av))))
	*(*uint16)(unsafe.Add(a, uint32(ec))) = uint16(kI)
	*(*uint16)(unsafe.Add(a, uint32(av))) = uint16(kH)
	goto aA
eg:
	ed = d9
	goto eh
ei:
	bX = au + ed<<1
	goto g
ee:
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(ee))))
	kL = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	*(*uint16)(unsafe.Add(a, uint32(ee))) = uint16(kL)
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(kK)
	goto ef
aB:
	kM = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(kM)
	goto aC
q:
	m.StepsLeft = c - 1
	Fn588(m, b, h, ao, gI)
	a = m.M
	c = m.StepsLeft
	aN = h + 2
	aO = ao
	aP = 0
	goto f
d:
	w = 1
	goto b
aG:
	cf = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	cg = int32(*(*int16)(unsafe.Add(a, uint32(b)+2)))
	if cg < cf {
		goto ek
	}
	hL = cg
el:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(hL)
	if cf < cg {
		goto em
	}
	hM = cg
en:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(hM)
	K = h - 2
	ch = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	ci = int32(*(*int16)(unsafe.Add(a, uint32(K))))
	if ci < ch {
		goto eo
	}
	hN = ci
ep:
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(hN)
	if ch < ci {
		goto eq
	}
	hO = ci
er:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(hO)
	cj = int32(*(*int16)(unsafe.Add(a, uint32(K))))
	ck = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ck < cj {
		goto es
	}
	hP = ck
et:
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(hP)
	if cj < ck {
		goto eu
	}
	cl = ck
ev:
	cm = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	if cm < cl {
		goto ew
	}
	hQ = cm
ex:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(hQ)
	kP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if cl < cm {
		goto ey
	}
	hR = cm
ez:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(hR)
	cn = int32(*(*int16)(unsafe.Add(a, uint32(b)+2)))
	co = int32(*(*int16)(unsafe.Add(a, uint32(K))))
	if co < cn {
		goto eA
	}
	hS = co
eB:
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(hS)
	cp = int32(*(*int16)(unsafe.Add(a, uint32(b)+6)))
	az = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if az < cp {
		goto eC
	}
	aA = az
eD:
	if cn < co {
		goto eE
	}
	L = co
eF:
	if L < aA {
		goto eG
	}
	hT = L
eH:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(hT)
	cq = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if cp < az {
		goto eI
	}
	cr = az
eJ:
	if cr < cq {
		goto eK
	}
	hU = cq
eL:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(hU)
	if aA < L {
		goto eM
	}
	cs = L
eN:
	if cq < cr {
		goto eO
	}
	aB = cq
eP:
	if aB < cs {
		goto eQ
	}
	hV = aB
eR:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(hV)
	if cs < aB {
		goto eS
	}
	hW = aB
eT:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(hW)
	w = 1
	goto b
aF:
	b6 = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	b7 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if b7 < b6 {
		goto eU
	}
	hD = b7
eV:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(hD)
	if b6 < b7 {
		goto eW
	}
	hE = b7
eX:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(hE)
	b8 = h - 2
	b9 = int32(*(*int16)(unsafe.Add(a, uint32(b)+2)))
	ca = int32(*(*int16)(unsafe.Add(a, uint32(b8))))
	if ca < b9 {
		goto eY
	}
	hF = ca
eZ:
	*(*uint16)(unsafe.Add(a, uint32(b8))) = uint16(hF)
	cb = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if b9 < ca {
		goto e0
	}
	ax = ca
e1:
	if ax < cb {
		goto e2
	}
	hG = ax
e3:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(hG)
	if cb < ax {
		goto e4
	}
	hH = ax
e5:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(hH)
	cc = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	cd = int32(*(*int16)(unsafe.Add(a, uint32(b8))))
	if cd < cc {
		goto e6
	}
	hI = cd
e7:
	*(*uint16)(unsafe.Add(a, uint32(b8))) = uint16(hI)
	ce = int32(*(*int16)(unsafe.Add(a, uint32(b)+2)))
	if cc < cd {
		goto e8
	}
	ay = cd
e9:
	if ay < ce {
		goto fa
	}
	hJ = ay
fb:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(hJ)
	if ce < ay {
		goto fc
	}
	hK = ay
fd:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(hK)
	w = 1
	goto b
aE:
	bZ = h - 2
	b0 = int32(*(*int16)(unsafe.Add(a, uint32(b)+2)))
	b1 = int32(*(*int16)(unsafe.Add(a, uint32(bZ))))
	if b1 < b0 {
		goto fe
	}
	hy = b1
ff:
	*(*uint16)(unsafe.Add(a, uint32(bZ))) = uint16(hy)
	if b0 < b1 {
		goto fg
	}
	hz = b1
fh:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(hz)
	b2 = int32(*(*int16)(unsafe.Add(a, uint32(bZ))))
	b3 = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if b3 < b2 {
		goto fi
	}
	hA = b3
fj:
	*(*uint16)(unsafe.Add(a, uint32(bZ))) = uint16(hA)
	if b2 < b3 {
		goto fk
	}
	b4 = b3
fl:
	b5 = int32(*(*int16)(unsafe.Add(a, uint32(b)+2)))
	if b5 < b4 {
		goto fm
	}
	hB = b5
fn:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(hB)
	kO = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if b4 < b5 {
		goto fo
	}
	hC = b5
fp:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(hC)
	w = 1
	goto b
aD:
	hv = h - 2
	hw = int32(*(*int16)(unsafe.Add(a, uint32(hv))))
	hx = int32(*(*int16)(unsafe.Add(a, uint32(b))))
	if hx <= hw {
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(hw)
	*(*uint16)(unsafe.Add(a, uint32(hv))) = uint16(hx)
	w = 1
	goto b
fe:
	hy = b0
	goto ff
fg:
	hz = b0
	goto fh
fi:
	hA = b2
	goto fj
fk:
	b4 = b2
	goto fl
fm:
	hB = b4
	goto fn
fo:
	hC = kO
	goto fp
eU:
	hD = b6
	goto eV
eW:
	hE = b6
	goto eX
eY:
	hF = b9
	goto eZ
e0:
	ax = b9
	goto e1
e2:
	hG = cb
	goto e3
e4:
	hH = cb
	goto e5
e6:
	hI = cc
	goto e7
e8:
	ay = cc
	goto e9
fa:
	hJ = ce
	goto fb
fc:
	hK = ce
	goto fd
ek:
	hL = cf
	goto el
em:
	hM = cf
	goto en
eo:
	hN = ch
	goto ep
eq:
	hO = ch
	goto er
es:
	hP = cj
	goto et
eu:
	cl = cj
	goto ev
ew:
	hQ = cl
	goto ex
ey:
	hR = kP
	goto ez
eA:
	hS = cn
	goto eB
eC:
	aA = cp
	goto eD
eE:
	L = cn
	goto eF
eG:
	hT = aA
	goto eH
eI:
	cr = cp
	goto eJ
eK:
	hU = az
	goto eL
eM:
	cs = aA
	goto eN
eO:
	aB = cr
	goto eP
eQ:
	hV = cs
	goto eR
eS:
	hW = L
	goto eT
aH:
	aC = ct
	goto aI
aJ:
	hX = aC
	goto aK
aL:
	N = ct
	goto aM
aN:
	hY = q
	goto aO
aP:
	hZ = aC
	goto aQ
aR:
	h0 = N
	goto aS
r:
	ic = 2
	id = aD + ic
	if id != h {
		ef = aD
		eg = id
		ei = eh + ic
		ek = ib
		h3 = ef
		aD = eg
		eh = ei
		ej = ek
		goto aT
	}
	goto d
e:
	R = 1
	goto c
aZ:
	cM = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	cN = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	if cN < cM {
		goto fq
	}
	iv = cN
fr:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(iv)
	if cM < cN {
		goto fs
	}
	iw = cN
ft:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(iw)
	O = e - 2
	cO = int32(*(*int16)(unsafe.Add(a, uint32(d)+6)))
	cP = int32(*(*int16)(unsafe.Add(a, uint32(O))))
	if cP < cO {
		goto fu
	}
	ix = cP
fv:
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(ix)
	if cO < cP {
		goto fw
	}
	iy = cP
fx:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(iy)
	cQ = int32(*(*int16)(unsafe.Add(a, uint32(O))))
	cR = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if cR < cQ {
		goto fy
	}
	iz = cR
fz:
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(iz)
	if cQ < cR {
		goto fA
	}
	cS = cR
fB:
	cT = int32(*(*int16)(unsafe.Add(a, uint32(d)+6)))
	if cT < cS {
		goto fC
	}
	iA = cT
fD:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(iA)
	kS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if cS < cT {
		goto fE
	}
	iB = cT
fF:
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(iB)
	cU = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	cV = int32(*(*int16)(unsafe.Add(a, uint32(O))))
	if cV < cU {
		goto fG
	}
	iC = cV
fH:
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(iC)
	cW = int32(*(*int16)(unsafe.Add(a, uint32(d)+6)))
	aG = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	if aG < cW {
		goto fI
	}
	aH = aG
fJ:
	if cU < cV {
		goto fK
	}
	P = cV
fL:
	if P < aH {
		goto fM
	}
	iD = P
fN:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(iD)
	cX = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if cW < aG {
		goto fO
	}
	cY = aG
fP:
	if cY < cX {
		goto fQ
	}
	iE = cX
fR:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(iE)
	if aH < P {
		goto fS
	}
	cZ = P
fT:
	if cX < cY {
		goto fU
	}
	aI = cX
fV:
	if aI < cZ {
		goto fW
	}
	iF = aI
fX:
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(iF)
	if cZ < aI {
		goto fY
	}
	iG = aI
fZ:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(iG)
	R = 1
	goto c
aY:
	cD = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	cE = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if cE < cD {
		goto f0
	}
	in = cE
f1:
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(in)
	if cD < cE {
		goto f2
	}
	io = cE
f3:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(io)
	cF = e - 2
	cG = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	cH = int32(*(*int16)(unsafe.Add(a, uint32(cF))))
	if cH < cG {
		goto f4
	}
	ip = cH
f5:
	*(*uint16)(unsafe.Add(a, uint32(cF))) = uint16(ip)
	cI = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	if cG < cH {
		goto f6
	}
	aE = cH
f7:
	if aE < cI {
		goto f8
	}
	iq = aE
f9:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(iq)
	if cI < aE {
		goto ga
	}
	ir = aE
gb:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ir)
	cJ = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	cK = int32(*(*int16)(unsafe.Add(a, uint32(cF))))
	if cK < cJ {
		goto gc
	}
	is = cK
gd:
	*(*uint16)(unsafe.Add(a, uint32(cF))) = uint16(is)
	cL = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	if cJ < cK {
		goto ge
	}
	aF = cK
gf:
	if aF < cL {
		goto gg
	}
	it = aF
gh:
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(it)
	if cL < aF {
		goto gi
	}
	iu = aF
gj:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(iu)
	R = 1
	goto c
aX:
	cw = e - 2
	cx = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	cy = int32(*(*int16)(unsafe.Add(a, uint32(cw))))
	if cy < cx {
		goto gk
	}
	ii = cy
gl:
	*(*uint16)(unsafe.Add(a, uint32(cw))) = uint16(ii)
	if cx < cy {
		goto gm
	}
	ij = cy
gn:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(ij)
	cz = int32(*(*int16)(unsafe.Add(a, uint32(cw))))
	cA = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	if cA < cz {
		goto gp
	}
	ik = cA
gq:
	*(*uint16)(unsafe.Add(a, uint32(cw))) = uint16(ik)
	if cz < cA {
		goto gr
	}
	cB = cA
gs:
	cC = int32(*(*int16)(unsafe.Add(a, uint32(d)+2)))
	if cC < cB {
		goto gt
	}
	il = cC
gu:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(il)
	kR = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if cB < cC {
		goto gv
	}
	im = cC
gw:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(im)
	R = 1
	goto c
aW:
	ie = e - 2
	ig = int32(*(*int16)(unsafe.Add(a, uint32(ie))))
	ih = int32(*(*int16)(unsafe.Add(a, uint32(d))))
	if ih <= ig {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ig)
	*(*uint16)(unsafe.Add(a, uint32(ie))) = uint16(ih)
	R = 1
	goto c
gk:
	ii = cx
	goto gl
gm:
	ij = cx
	goto gn
gp:
	ik = cz
	goto gq
gr:
	cB = cz
	goto gs
gt:
	il = cB
	goto gu
gv:
	im = kR
	goto gw
f0:
	in = cD
	goto f1
f2:
	io = cD
	goto f3
f4:
	ip = cG
	goto f5
f6:
	aE = cG
	goto f7
f8:
	iq = cI
	goto f9
ga:
	ir = cI
	goto gb
gc:
	is = cJ
	goto gd
ge:
	aF = cJ
	goto gf
gg:
	it = cL
	goto gh
gi:
	iu = cL
	goto gj
fq:
	iv = cM
	goto fr
fs:
	iw = cM
	goto ft
fu:
	ix = cO
	goto fv
fw:
	iy = cO
	goto fx
fy:
	iz = cQ
	goto fz
fA:
	cS = cQ
	goto fB
fC:
	iA = cS
	goto fD
fE:
	iB = kS
	goto fF
fG:
	iC = cU
	goto fH
fI:
	aH = cW
	goto fJ
fK:
	P = cU
	goto fL
fM:
	iD = aH
	goto fN
fO:
	cY = cW
	goto fP
fQ:
	iE = aG
	goto fR
fS:
	cZ = aH
	goto fT
fU:
	aI = cY
	goto fV
fW:
	iF = cZ
	goto fX
fY:
	iG = P
	goto fZ
a0:
	aJ = c0
	goto a1
a2:
	iH = aJ
	goto a3
a4:
	Q = c0
	goto a5
a6:
	iI = r
	goto a7
a8:
	iJ = aJ
	goto a9
ba:
	iK = Q
	goto bb
s:
	iV = 2
	iW = aK + iV
	if iW != e {
		em = aK
		en = iW
		ep = eo + iV
		er = iU
		iM = em
		aK = en
		eo = ep
		eq = er
		goto bc
	}
	goto e
bf:
	if w == 0 {
		aN = b
		e = h
		aO = ao
		aP = Y
		goto f
	}
	goto a
	goto a
}
func Fn591(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var jA, Y, aO, e, aP, aQ, j, aR, aS, b, de, Z, aT, eE, eF, eG int32
	var aU, aV, aW, eH, eI, aX, aY, eJ, aZ, a0, eK, jB, eL, a1, a2, eM int32
	var eN, a3, a4, a5, eO, a6, aa, eP, eQ, a7, a8, eR, a9, ab, eS, eT int32
	var ba, bb, eU, eV, z, bc, bd, eW, eX, be, bf, eY, bg, bh, eZ, jC int32
	var e0, bi, bj, e1, bk, ac, ad, A, e2, bl, bm, e3, bn, ae, e4, e5 int32
	var df, e6, dg, dh, di, dj, dk, dl, dm, e7, bo, e8, e9, fa, fb, fc int32
	var fd, fe, dn, do, bp, dp, dq, ff, bq, fg, fh, fi, fj, dr, k, ds int32
	var dt, fk, fl, fm, jD, u, br, fn, fo, jE, jF, fp, fq, du, fr, dv int32
	var B, dw, fs, dx, bs, ft, jG, jH, fu, fv, fw, fx, fy, fz, fA, dy int32
	var dz, dA, fB, dB, dC, dD, fC, dE, fD, fE, fF, fG, fH, bt, af, fI int32
	var jI, jJ, fJ, dF, fK, ag, dG, fL, dH, fM, dI, fN, fO, dJ, dK, fP int32
	var jK, jL, fQ, dL, fR, fS, fT, ah, fU, fV, dM, fW, dN, fX, fY, fZ int32
	var bu, f0, jM, ai, f1, aj, jN, f2, f3, f4, l, dO, f5, bv, jO, f6 int32
	var f7, f8, f9, ga, dP, gb, dQ, gc, dR, dS, dT, dU, dV, gd, ge, gf int32
	var gg, g, n, bw, gh, gi, bx, by, gj, jP, bz, ak, jQ, gk, jR, gl int32
	var v, bA, bB, gm, gn, bC, bD, gp, jS, bE, al, jT, gq, jU, gr, bF int32
	var bG, gs, gt, bH, bI, gu, jV, bJ, am, jW, gv, bK, jX, gw, bL, an int32
	var o, gx, C, jY, gy, gz, dW, jZ, bM, gA, gB, bN, bO, gC, j0, bP int32
	var ao, j1, gD, j2, gE, gF, ap, gG, p, j3, j4, D, j5, gH, dX, j6 int32
	var w, gI, dY, j7, bQ, j8, j9, gJ, dZ, d0, gK, gL, aq, gM, gN, bR int32
	var gO, d1, d2, ka, f, kb, E, kc, gP, d3, kd, q, gQ, d4, ke, ar int32
	var gR, kf, kg, bS, d5, gS, bT, bU, F, kh, ki, kj, kk, G, kl, km int32
	var kn, ko, gT, gU, kp, gV, kq, d6, gW, as, gX, at, gY, gZ, g0, g1 int32
	var g2, g3, g4, g5, g6, g7, g8, bV, au, g9, ha, hb, H, kr, ks, kt int32
	var ku, hc, hd, d7, kv, av, I, J, he, d8, K, kw, kx, ky, kz, hf int32
	var hg, d9, kA, hh, hi, kB, hj, kC, kD, ea, kE, hk, hl, hm, aw, eb int32
	var kF, kG, hn, kH, ec, ho, hp, ax, hq, ed, kI, kJ, hr, bW, bX, kK int32
	var hs, h, kL, ht, hu, hv, bY, bZ, b0, hw, hx, b1, b2, hy, b3, b4 int32
	var hz, kM, hA, b5, b6, hB, hC, b7, b8, b9, hD, ca, ay, hE, hF, cb int32
	var cc, hG, cd, az, hH, hI, ce, cf, hJ, hK, L, cg, ch, hL, hM, ci int32
	var cj, hN, ck, cl, hO, kN, hP, cm, cn, hQ, co, aA, aB, N, hR, cp int32
	var cq, hS, cr, aC, hT, hU, cs, ct, aD, r, hV, O, kO, hW, hX, hY int32
	var hZ, h0, h1, ee, aE, ef, eg, eh, ei, ej, ek, h2, cu, h3, h4, h5 int32
	var h6, h7, h8, h9, ia, ib, x, d, ic, id, ie, cv, cw, cx, ig, ih int32
	var cy, cz, ii, cA, cB, ij, kP, ik, cC, cD, il, im, cE, cF, cG, in int32
	var cH, aF, io, ip, cI, cJ, iq, cK, aG, ir, is, cL, cM, it, iu, P int32
	var cN, cO, iv, iw, cP, cQ, ix, cR, cS, iy, kQ, iz, cT, cU, iA, cV int32
	var aH, aI, Q, iB, cW, cX, iC, cY, aJ, iD, iE, cZ, c0, aK, s, iF int32
	var R, kR, iG, iH, iI, iJ, iK, el, aL, em, en, eo, ep, eq, er, iL int32
	var c1, iM, iN, iO, iP, iQ, iR, iS, iT, iU, S int32
	var es, et, eu, iV, T, iW, iX, iY, c2, iZ, U, i0, i1, i2, c3, i3 int64
	var c4, c5, i4, c6, c7, y, i, i5, i6, i7, i8, c8, V, i9, ev, ew int64
	var ja, jb, ex, jc, jd, je, jf, jg, ey, t, jh, ji, jj, c9, W, jk int64
	var ez, eA, jl, jm, eB, jn, jo, jp, jq, jr, aM, js, da, db, jt, dc int64
	var dd, aN, X, eC, ju, jv, jw, jx, eD, jy, jz int64
	_, _, _, _, _, _, _, _, _, _ = jN, jQ, jT, jW, jY, j1, kE, kH, kO, kR
	jA = m.G0
	Y = jA - 16
	m.G0 = Y
	aO = l0
	e = l1
	aP = l2
	aQ = l3
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = e - 2
	aR = e - 6
	aS = e - 4
	b = aO
	de = aP
	Z = aQ
w:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aT = (e - b) >> 1
	switch aT {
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
	if aT <= 23 {
		goto B
	}
	if de == 0 {
		goto C
	}
	g = b + aT&-2
	n = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if 129 <= uint32(aT) {
		goto D
	}
	bM = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(n) < uint32(bM) {
		goto E
	}
	gA = n
F:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(gA)
	if uint32(bM) < uint32(n) {
		goto G
	}
	gB = n
H:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gB)
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	bO = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(bO) < uint32(bN) {
		goto I
	}
	gC = bO
J:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(gC)
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(bN) < uint32(bO) {
		goto K
	}
	ao = bO
L:
	j1 = base.B2i32(uint32(ao) < uint32(bP))
	if uint32(ao) < uint32(bP) {
		goto M
	}
	gD = bP
N:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(gD)
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(ao) < uint32(bP) {
		goto O
	}
	gE = ao
P:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gE)
Q:
	gF = 1
	ap = de - gF
	gG = Z & gF
	if gG != 0 {
		goto j
	}
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	j3 = int32(*(*uint16)(unsafe.Add(a, uint32(b-2))))
	if uint32(j3) < uint32(p) {
		goto j
	}
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if uint32(j4) <= uint32(p) {
		goto R
	}
	gH = b
S:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dX = gH + 2
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(dX))))
	if uint32(j6) <= uint32(p) {
		gH = dX
		goto S
	}
	w = dX
k:
	if uint32(w) < uint32(e) {
		goto T
	}
	bQ = e
U:
	if uint32(w) < uint32(bQ) {
		goto V
	}
	d1 = w
W:
	d2 = d1 - 2
	if d2 != b {
		goto X
	}
Y:
	*(*uint16)(unsafe.Add(a, uint32(d2))) = uint16(p)
	b = d1
	de = ap
	Z = 0
	goto w
Z:
	m.G0 = Y + 16
	m.StepsLeft = c
	return
a:
	goto Z
aa:
	es = 0
	f = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(e-2))))
	if uint32(kb) <= uint32(f) {
		goto ab
	}
	gP = b
ac:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d3 = gP + 2
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(d3))))
	if uint32(kd) <= uint32(f) {
		gP = d3
		goto ac
	}
	q = d3
l:
	if uint32(q) < uint32(e) {
		goto ad
	}
	ar = e
ae:
	gR = base.B2i32(uint32(ar) <= uint32(q))
	if gR == 0 {
		goto af
	}
	bS = q
ag:
	d5 = ar - 2
	gS = d5 - bS
	if 253 <= gS {
		goto ah
	}
	g2 = 1
	g3 = bS
	g4 = d5
	g5 = g2
	i5 = es
	g6 = gS >> (uint(g2) % 32)
ai:
	g7 = g6 + 1
	g8 = base.I32_div_s(g7, int32(2))
	bV = g3
	au = g8
	g9 = g4
	ha = g5
	i6 = i5
	hb = g7 - g8
aj:
	if au <= 0 {
		goto ak
	}
	i7 = base.I64_extend_i32_u(au)
	i8 = i7 & 3
	c8 = 0
	if 4 <= uint32(au) {
		goto al
	}
	hd = bV
	ja = c8
	jb = c8
am:
	d7 = hd
	ex = ja
	jc = jb
	jd = i8
an:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(d7))))
	je = base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kv)))<<(uint(ex)%64) | jc
	jf = 1
	jg = jd - jf
	if jg != 0 {
		d7 = d7 + 2
		ex = ex + jf
		jc = je
		jd = jg
		goto an
	}
	ey = je
m:
	av = bV
	I = hb
	J = g9
	he = ha
	d8 = au
	t = ey
	jh = i6
ao:
	if he == 0 {
		aM = jh
		goto n
	}
	if I <= 0 {
		goto ap
	}
	ji = base.I64_extend_i32_u(I)
	jj = ji & 3
	c9 = 0
	if 4 <= uint32(I) {
		goto aq
	}
	hg = J
	jl = c9
	jm = c9
ar:
	d9 = hg
	eB = jl
	jn = jm
	jo = jj
as:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(d9))))
	jp = base.I64_extend_i32_u(base.B2i32(uint32(kA) < uint32(f)))<<(uint(eB)%64) | jn
	jq = 1
	jr = jo - jq
	if jr != 0 {
		d9 = d9 - 2
		eB = eB + jq
		jn = jp
		jo = jr
		goto as
	}
	aM = jp
n:
	js = 0
	if base.B2i32(t == js)|base.B2i32(aM == js) != 0 {
		aN = t
		X = aM
		goto o
	}
	da = t
	db = aM
at:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hh = 1
	hi = av + base.I32_wrap_i64(base.I64_ctz(da))<<(uint(hh)%32)
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(hi))))
	hj = J - base.I32_wrap_i64(base.I64_ctz(db))<<(uint(hh)%32)
	kC = int32(*(*uint16)(unsafe.Add(a, uint32(hj))))
	*(*uint16)(unsafe.Add(a, uint32(hi))) = uint16(kC)
	*(*uint16)(unsafe.Add(a, uint32(hj))) = uint16(kB)
	jt = 1
	dc = (da - jt) & da
	dd = (db - jt) & db
	if dd == 0 {
		aN = dc
		X = dd
		goto o
	}
	if dc != 0 {
		da = dc
		db = dd
		goto at
	}
	aN = dc
	X = dd
o:
	kD = base.B2i32(aN == 0)
	if aN == 0 {
		goto au
	}
	ea = 0
av:
	kE = base.B2i32(X == 0)
	if X == 0 {
		goto aw
	}
	hk = 0
ax:
	hl = J - hk<<1
	if kD == 0 {
		ho = ea
		jx = aN
		hp = hl
		goto p
	}
	hm = av + ea<<1
	if X == 0 {
		bW = hm
		goto g
	}
	aw = hm
	eC = X
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ju = -1
	jv = base.I64_clz(eC)
	jw = eC & (ju<<(uint(jv^63)%64) ^ ju)
	eb = hl + base.I32_wrap_i64(jv)<<1 - 126
	if eb != aw {
		goto az
	}
aA:
	hn = aw + 2
	if base.B2i32(jw == 0) == 0 {
		aw = hn
		eC = jw
		goto ay
	}
	bW = hn
g:
	bX = bW - 2
	if bX != b {
		goto aB
	}
aC:
	hs = Y + 4
	*(*int32)(unsafe.Add(a, uint32(hs))) = bX
	*(*uint16)(unsafe.Add(a, uint32(bX))) = uint16(f)
	*(*uint8)(unsafe.Add(a, uint32(hs)+4)) = uint8(gR)
	h = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if kL != 1 {
		goto q
	}
	switch (h - b) >> 1 {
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
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(ct) < uint32(cs) {
		goto aH
	}
	aD = ct
aI:
	r = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(r) < uint32(aD) {
		goto aJ
	}
	hV = r
aK:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(hV)
	if uint32(cs) < uint32(ct) {
		goto aL
	}
	O = ct
aM:
	kO = base.B2i32(uint32(r) < uint32(O))
	if uint32(r) < uint32(O) {
		goto aN
	}
	hW = O
aO:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(hW)
	if uint32(aD) < uint32(r) {
		goto aP
	}
	hX = r
aQ:
	if uint32(r) < uint32(O) {
		goto aR
	}
	hY = hX
aS:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(hY)
	hZ = b + 6
	if hZ == h {
		goto d
	}
	h0 = 4
	ee = b + h0
	ef = hZ
	eh = h0
	ej = 0
	h1 = ee
	aE = ef
	eg = eh
	ei = ej
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	h2 = int32(*(*uint16)(unsafe.Add(a, uint32(h1))))
	if uint32(h2) <= uint32(ek) {
		h9 = ei
		goto r
	}
	cu = eg
	h3 = h2
aU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(b+cu+2))) = uint16(h3)
	if cu == 0 {
		h7 = b
		goto aV
	}
	h4 = cu - 2
	h5 = h4 + b
	h6 = int32(*(*uint16)(unsafe.Add(a, uint32(h5))))
	if uint32(ek) < uint32(h6) {
		cu = h4
		h3 = h6
		goto aU
	}
	h7 = h5 + 2
aV:
	*(*uint16)(unsafe.Add(a, uint32(h7))) = uint16(ek)
	h8 = ei + 1
	if h8 != 8 {
		h9 = h8
		goto r
	}
	x = base.B2i32(aE+2 == h)
b:
	d = h + 2
	switch (e - d) >> 1 {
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
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uint32(c0) < uint32(cZ) {
		goto a0
	}
	aK = c0
a1:
	s = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(s) < uint32(aK) {
		goto a2
	}
	iF = s
a3:
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(iF)
	if uint32(cZ) < uint32(c0) {
		goto a4
	}
	R = c0
a5:
	kR = base.B2i32(uint32(s) < uint32(R))
	if uint32(s) < uint32(R) {
		goto a6
	}
	iG = R
a7:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(iG)
	if uint32(aK) < uint32(s) {
		goto a8
	}
	iH = s
a9:
	if uint32(s) < uint32(R) {
		goto ba
	}
	iI = iH
bb:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(iI)
	iJ = h + 8
	if iJ == e {
		goto e
	}
	el = h + 6
	em = iJ
	eo = 4
	eq = 0
	iK = el
	aL = em
	en = eo
	ep = eq
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	er = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(iK))))
	if uint32(iL) <= uint32(er) {
		iS = ep
		goto s
	}
	c1 = en
	iM = iL
bd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(d+c1+2))) = uint16(iM)
	if c1 == 0 {
		iQ = d
		goto be
	}
	iN = c1 - 2
	iO = iN + d
	iP = int32(*(*uint16)(unsafe.Add(a, uint32(iO))))
	if uint32(er) < uint32(iP) {
		c1 = iN
		iM = iP
		goto bd
	}
	iQ = iO + 2
be:
	*(*uint16)(unsafe.Add(a, uint32(iQ))) = uint16(er)
	iR = ep + 1
	if iR != 8 {
		iS = iR
		goto s
	}
	S = base.B2i32(aL+2 == e)
c:
	if S != 0 {
		goto bf
	}
	if x == 0 {
		goto q
	}
	aO = d
	aP = ap
	aQ = Z
	goto f
A:
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	bb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(bb) < uint32(ba) {
		goto bg
	}
	eU = bb
bh:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(eU)
	if uint32(ba) < uint32(bb) {
		goto bi
	}
	eV = bb
bj:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(eV)
	z = e - 2
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if uint32(bd) < uint32(bc) {
		goto bk
	}
	eW = bd
bl:
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(eW)
	if uint32(bc) < uint32(bd) {
		goto bm
	}
	eX = bd
bn:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(eX)
	be = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(bf) < uint32(be) {
		goto bo
	}
	eY = bf
bp:
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(eY)
	if uint32(be) < uint32(bf) {
		goto bq
	}
	bg = bf
br:
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if uint32(bh) < uint32(bg) {
		goto bs
	}
	eZ = bh
bt:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(eZ)
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(bg) < uint32(bh) {
		goto bu
	}
	e0 = bh
bv:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(e0)
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	bj = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if uint32(bj) < uint32(bi) {
		goto bw
	}
	e1 = bj
bx:
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(e1)
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(ac) < uint32(bk) {
		goto by
	}
	ad = ac
bz:
	if uint32(bi) < uint32(bj) {
		goto bA
	}
	A = bj
bB:
	if uint32(A) < uint32(ad) {
		goto bC
	}
	e2 = A
bD:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(e2)
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(bk) < uint32(ac) {
		goto bE
	}
	bm = ac
bF:
	if uint32(bm) < uint32(bl) {
		goto bG
	}
	e3 = bl
bH:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(e3)
	if uint32(ad) < uint32(A) {
		goto bI
	}
	bn = A
bJ:
	if uint32(bl) < uint32(bm) {
		goto bK
	}
	ae = bl
bL:
	if uint32(ae) < uint32(bn) {
		goto bM
	}
	e4 = ae
bN:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(e4)
	if uint32(bn) < uint32(ae) {
		goto bO
	}
	e5 = ae
bP:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(e5)
	goto a
z:
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(a2) < uint32(a1) {
		goto bQ
	}
	eM = a2
bR:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eM)
	if uint32(a1) < uint32(a2) {
		goto bS
	}
	eN = a2
bT:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(eN)
	a3 = e - 2
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	a5 = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if uint32(a5) < uint32(a4) {
		goto bU
	}
	eO = a5
bV:
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(eO)
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(a4) < uint32(a5) {
		goto bW
	}
	aa = a5
bX:
	if uint32(aa) < uint32(a6) {
		goto bY
	}
	eP = aa
bZ:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(eP)
	if uint32(a6) < uint32(aa) {
		goto b0
	}
	eQ = aa
b1:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(eQ)
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	if uint32(a8) < uint32(a7) {
		goto b2
	}
	eR = a8
b3:
	*(*uint16)(unsafe.Add(a, uint32(a3))) = uint16(eR)
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(a7) < uint32(a8) {
		goto b4
	}
	ab = a8
b5:
	if uint32(ab) < uint32(a9) {
		goto b6
	}
	eS = ab
b7:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(eS)
	if uint32(a9) < uint32(ab) {
		goto b8
	}
	eT = ab
b9:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(eT)
	goto a
y:
	aU = e - 2
	aV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if uint32(aW) < uint32(aV) {
		goto ca
	}
	eH = aW
cb:
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(eH)
	if uint32(aV) < uint32(aW) {
		goto cc
	}
	eI = aW
cd:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(eI)
	aX = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(aY) < uint32(aX) {
		goto ce
	}
	eJ = aY
cf:
	*(*uint16)(unsafe.Add(a, uint32(aU))) = uint16(eJ)
	if uint32(aX) < uint32(aY) {
		goto cg
	}
	aZ = aY
ch:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(a0) < uint32(aZ) {
		goto ci
	}
	eK = a0
cj:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(eK)
	jB = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(aZ) < uint32(a0) {
		goto ck
	}
	eL = a0
cl:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(eL)
	goto a
x:
	eE = e - 2
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(eE))))
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(eG) <= uint32(eF) {
		goto a
	}
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(eF)
	*(*uint16)(unsafe.Add(a, uint32(eE))) = uint16(eG)
	goto a
ca:
	eH = aV
	goto cb
cc:
	eI = aV
	goto cd
ce:
	eJ = aX
	goto cf
cg:
	aZ = aX
	goto ch
ci:
	eK = aZ
	goto cj
ck:
	eL = jB
	goto cl
bQ:
	eM = a1
	goto bR
bS:
	eN = a1
	goto bT
bU:
	eO = a4
	goto bV
bW:
	aa = a4
	goto bX
bY:
	eP = a6
	goto bZ
b0:
	eQ = a6
	goto b1
b2:
	eR = a7
	goto b3
b4:
	ab = a7
	goto b5
b6:
	eS = a9
	goto b7
b8:
	eT = a9
	goto b9
bg:
	eU = ba
	goto bh
bi:
	eV = ba
	goto bj
bk:
	eW = bc
	goto bl
bm:
	eX = bc
	goto bn
bo:
	eY = be
	goto bp
bq:
	bg = be
	goto br
bs:
	eZ = bg
	goto bt
bu:
	e0 = jC
	goto bv
bw:
	e1 = bi
	goto bx
by:
	ad = bk
	goto bz
bA:
	A = bi
	goto bB
bC:
	e2 = ad
	goto bD
bE:
	bm = bk
	goto bF
bG:
	e3 = ac
	goto bH
bI:
	bn = ad
	goto bJ
bK:
	ae = bm
	goto bL
bM:
	e4 = bn
	goto bN
bO:
	e5 = A
	goto bP
B:
	df = b + 2
	e6 = base.B2i32(b == e) | base.B2i32(df == e)
	if Z&1 != 0 {
		goto cm
	}
	if e6 != 0 {
		goto a
	}
	do = b
	dp = df
	dn = do
	bp = dp
cn:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dq = int32(*(*uint16)(unsafe.Add(a, uint32(dn)+2)))
	ff = int32(*(*uint16)(unsafe.Add(a, uint32(dn))))
	if uint32(dq) < uint32(ff) {
		goto co
	}
cp:
	fj = bp + 2
	if e != fj {
		do = bp
		dp = fj
		dn = do
		bp = dp
		goto cn
	}
	goto a
cm:
	if e6 != 0 {
		goto a
	}
	dh = 0
	dj = df
	dl = b
	dg = dh
	di = dj
	dk = dl
cq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(dk)+2)))
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(dk))))
	if uint32(dm) < uint32(e7) {
		goto cr
	}
cs:
	fd = 2
	fe = di + fd
	if e != fe {
		dh = dg + fd
		dj = fe
		dl = di
		dg = dh
		di = dj
		dk = dl
		goto cq
	}
	goto a
cr:
	bo = dg
	e8 = e7
ct:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(b+bo+2))) = uint16(e8)
	if bo == 0 {
		fc = b
		goto cu
	}
	e9 = bo - 2
	fa = e9 + b
	fb = int32(*(*uint16)(unsafe.Add(a, uint32(fa))))
	if uint32(dm) < uint32(fb) {
		bo = e9
		e8 = fb
		goto ct
	}
	fc = fa + 2
cu:
	*(*uint16)(unsafe.Add(a, uint32(fc))) = uint16(dm)
	goto cs
co:
	bq = bp
	fg = ff
cv:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(bq))) = uint16(fg)
	fh = bq - 2
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(bq-4))))
	if uint32(dq) < uint32(fi) {
		bq = fh
		fg = fi
		goto cv
	}
	*(*uint16)(unsafe.Add(a, uint32(fh))) = uint16(dq)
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
	dr = e - b
	k = dr >> 1
	if k < 2 {
		goto t
	}
	ds = 1
	dt = k + int32(uint32(dr)>>(uint(ds)%32))&ds - ds
	if 0 < dt {
		goto cy
	}
cz:
	fw = 2
	fx = k - fw
	fy = b + fx&-2
	fz = int32(*(*uint16)(unsafe.Add(a, uint32(fy))))
	fA = e - fw
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(fA))))
	if uint32(dy) <= uint32(fz) {
		goto t
	}
	dA = int32(uint32(fx) >> 1)
	dB = fA
	dD = fy
	dE = fz
	dz = dA
	fB = dB
	dC = dD
	fC = dE
cA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(fB))) = uint16(fC)
	if dz == 0 {
		goto cB
	}
	fD = 1
	fE = dz - fD
	fF = b + fE&-2
	fG = int32(*(*uint16)(unsafe.Add(a, uint32(fF))))
	if uint32(fG) < uint32(dy) {
		dA = int32(uint32(fE) >> (uint(fD) % 32))
		dB = dC
		dD = fF
		dE = fG
		dz = dA
		fB = dB
		dC = dD
		fC = dE
		goto cA
	}
cB:
	*(*uint16)(unsafe.Add(a, uint32(dC))) = uint16(dy)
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
	fl = dt - fk
	fm = int32(uint32(fl) >> 1)
	jD = base.I32_div_s(fl, fk)
	u = jD
cG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(dt == 1)|base.B2i32(uint32(fm) < uint32(u)) != 0 {
		goto u
	}
	br = 1
	fn = u << (uint(br) % 32)
	fo = fn | br
	jE = int32(*(*uint16)(unsafe.Add(a, uint32(b+fo<<(uint(br)%32)))))
	jF = int32(*(*uint16)(unsafe.Add(a, uint32(b+u<<2+4))))
	fp = fo + base.B2i32(uint32(jE) < uint32(jF))
	fq = int32(*(*uint16)(unsafe.Add(a, uint32(b+fp<<(uint(br)%32)))))
	du = int32(*(*uint16)(unsafe.Add(a, uint32(fn+b))))
	if uint32(fq) < uint32(du) {
		goto u
	}
	dv = u
	dw = fp
	dx = fq
	fr = dv
	B = dw
	fs = dx
cH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(b+fr<<1))) = uint16(fs)
	if fm < B {
		goto cI
	}
	bs = 1
	ft = B<<(uint(bs)%32) | bs
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(b+ft<<(uint(bs)%32)))))
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(b+B<<2+4))))
	fu = ft + base.B2i32(uint32(jG) < uint32(jH))
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(b+fu<<(uint(bs)%32)))))
	if uint32(du) <= uint32(fv) {
		dv = B
		dw = fu
		dx = fv
		fr = dv
		B = dw
		fs = dx
		goto cH
	}
cI:
	*(*uint16)(unsafe.Add(a, uint32(b+B<<1))) = uint16(du)
u:
	if 0 < u {
		u = u - 1
		goto cG
	}
	goto cz
cC:
	fH = 2
	bt = e
cJ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	af = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(fI) <= uint32(af) {
		goto h
	}
	*(*uint16)(unsafe.Add(a, uint32(bt))) = uint16(fI)
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(af)
	if k < fH {
		goto h
	}
	if base.B2i32(dr == 4) == 0 {
		goto cK
	}
	dF = 1
cL:
	fK = int32(*(*uint16)(unsafe.Add(a, uint32(b+dF<<1))))
	if uint32(fK) < uint32(af) {
		goto h
	}
	dG = dF
	dH = 0
	dI = fK
	ag = dG
	fL = dH
	fM = dI
cM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(b+fL<<1))) = uint16(fM)
	if int32(uint32(k-fH)>>1) < ag {
		goto cN
	}
	fN = 1
	fO = ag << (uint(fN) % 32)
	dJ = fO | fN
	dK = fO + 2
	if dK < k {
		goto cO
	}
	dL = dJ
cP:
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(b+dL<<1))))
	if uint32(af) <= uint32(fR) {
		dG = dL
		dH = ag
		dI = fR
		ag = dG
		fL = dH
		fM = dI
		goto cM
	}
cN:
	*(*uint16)(unsafe.Add(a, uint32(b+ag<<1))) = uint16(af)
h:
	fS = bt + 2
	if fS != e {
		bt = fS
		goto cJ
	}
	goto cD
cK:
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(jI) < uint32(jJ) {
		goto cQ
	}
	fJ = 1
cR:
	dF = fJ
	goto cL
cQ:
	fJ = 2
	goto cR
cO:
	fP = 1
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(b+dJ<<(uint(fP)%32)))))
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(b+dK<<(uint(fP)%32)))))
	if uint32(jK) < uint32(jL) {
		goto cS
	}
	fQ = dJ
cT:
	dL = fQ
	goto cP
cS:
	fQ = dK
	goto cT
cE:
	fT = e
	ah = k
cU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	fV = 0
	dM = b
cV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fW = 1
	dN = fV << (uint(fW) % 32)
	fX = dN | fW
	fY = dM + dN
	fZ = 2
	bu = fY + fZ
	f0 = dN + fZ
	if ah <= f0 {
		goto cW
	}
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	f1 = fY + 4
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(f1))))
	jN = base.B2i32(uint32(ai) < uint32(aj))
	if uint32(ai) < uint32(aj) {
		goto cX
	}
	f2 = fX
cY:
	if uint32(ai) < uint32(aj) {
		goto cZ
	}
	f3 = bu
c0:
	if uint32(aj) < uint32(ai) {
		goto c1
	}
	f4 = aj
c2:
	l = f3
	dO = f2
	f5 = f4
c3:
	*(*uint16)(unsafe.Add(a, uint32(dM))) = uint16(f5)
	if dO <= int32(uint32(ah-2)>>1) {
		fV = dO
		dM = l
		goto cV
	}
	bv = fT - 2
	if bv == l {
		goto c4
	}
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(jO)
	*(*uint16)(unsafe.Add(a, uint32(bv))) = uint16(fU)
	f6 = 2
	f7 = (l - b + f6) >> 1
	if f7 < f6 {
		goto i
	}
	f8 = f7 - 2
	f9 = b + f8&-2
	ga = int32(*(*uint16)(unsafe.Add(a, uint32(f9))))
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if uint32(dP) <= uint32(ga) {
		goto i
	}
	dQ = l
	dR = ga
	dT = int32(uint32(f8) >> 1)
	dV = f9
	gb = dQ
	gc = dR
	dS = dT
	dU = dV
c5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(gb))) = uint16(gc)
	if dS == 0 {
		goto c6
	}
	gd = 1
	ge = dS - gd
	gf = b + ge&-2
	gg = int32(*(*uint16)(unsafe.Add(a, uint32(gf))))
	if uint32(gg) < uint32(dP) {
		dQ = dU
		dR = gg
		dT = int32(uint32(ge) >> (uint(gd) % 32))
		dV = gf
		gb = dQ
		gc = dR
		dS = dT
		dU = dV
		goto c5
	}
c6:
	*(*uint16)(unsafe.Add(a, uint32(dU))) = uint16(dP)
i:
	if 2 < ah {
		fT = bv
		ah = ah - 1
		goto cU
	}
	goto cF
cW:
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	l = bu
	dO = fX
	f5 = jM
	goto c3
cX:
	f2 = f0
	goto cY
cZ:
	f3 = f1
	goto c0
c1:
	f4 = ai
	goto c2
c4:
	*(*uint16)(unsafe.Add(a, uint32(l))) = uint16(fU)
	goto i
D:
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(n) < uint32(bw) {
		goto c7
	}
	gh = n
c8:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(gh)
	if uint32(bw) < uint32(n) {
		goto c9
	}
	gi = n
da:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(gi)
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	by = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(by) < uint32(bx) {
		goto db
	}
	gj = by
dc:
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(gj)
	jP = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(bx) < uint32(by) {
		goto dd
	}
	ak = by
de:
	jQ = base.B2i32(uint32(ak) < uint32(bz))
	if uint32(ak) < uint32(bz) {
		goto df
	}
	gk = bz
dg:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(gk)
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(ak) < uint32(bz) {
		goto dh
	}
	gl = ak
di:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(gl)
	v = g - 2
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if uint32(bB) < uint32(bA) {
		goto dj
	}
	gm = bB
dk:
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(gm)
	if uint32(bA) < uint32(bB) {
		goto dl
	}
	gn = bB
dm:
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(gn)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(bD) < uint32(bC) {
		goto dn
	}
	gp = bD
do:
	*(*uint16)(unsafe.Add(a, uint32(aS))) = uint16(gp)
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if uint32(bC) < uint32(bD) {
		goto dp
	}
	al = bD
dq:
	jT = base.B2i32(uint32(al) < uint32(bE))
	if uint32(al) < uint32(bE) {
		goto dr
	}
	gq = bE
ds:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(gq)
	jU = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if uint32(al) < uint32(bE) {
		goto dt
	}
	gr = al
du:
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(gr)
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if uint32(bG) < uint32(bF) {
		goto dv
	}
	gs = bG
dw:
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(gs)
	if uint32(bF) < uint32(bG) {
		goto dx
	}
	gt = bG
dy:
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(gt)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(bI) < uint32(bH) {
		goto dz
	}
	gu = bI
dA:
	*(*uint16)(unsafe.Add(a, uint32(aR))) = uint16(gu)
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if uint32(bH) < uint32(bI) {
		goto dB
	}
	am = bI
dC:
	jW = base.B2i32(uint32(am) < uint32(bJ))
	if uint32(am) < uint32(bJ) {
		goto dD
	}
	gv = bJ
dE:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(gv)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if uint32(am) < uint32(bJ) {
		goto dF
	}
	gw = am
dG:
	bL = gw & 65535
	if uint32(bL) < uint32(bK) {
		goto dH
	}
	an = bL
dI:
	o = int32(*(*uint16)(unsafe.Add(a, uint32(v))))
	if uint32(o) < uint32(an) {
		goto dJ
	}
	gx = o
dK:
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(gx)
	if uint32(bK) < uint32(bL) {
		goto dL
	}
	C = bL
dM:
	jY = base.B2i32(uint32(o) < uint32(C))
	if uint32(o) < uint32(C) {
		goto dN
	}
	gy = C
dO:
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(gy)
	if uint32(an) < uint32(o) {
		goto dP
	}
	gz = o
dQ:
	if uint32(o) < uint32(C) {
		goto dR
	}
	dW = gz
dS:
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(dW)
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(dW)
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(jZ)
	goto Q
c7:
	gh = bw
	goto c8
c9:
	gi = bw
	goto da
db:
	gj = bx
	goto dc
dd:
	ak = bx
	goto de
df:
	gk = jP
	goto dg
dh:
	gl = jR
	goto di
dj:
	gm = bA
	goto dk
dl:
	gn = bA
	goto dm
dn:
	gp = bC
	goto do
dp:
	al = bC
	goto dq
dr:
	gq = jS
	goto ds
dt:
	gr = jU
	goto du
dv:
	gs = bF
	goto dw
dx:
	gt = bF
	goto dy
dz:
	gu = bH
	goto dA
dB:
	am = bH
	goto dC
dD:
	gv = jV
	goto dE
dF:
	gw = jX
	goto dG
dH:
	an = bK
	goto dI
dJ:
	gx = an
	goto dK
dL:
	C = bK
	goto dM
dN:
	gy = o
	goto dO
dP:
	gz = an
	goto dQ
dR:
	dW = C
	goto dS
E:
	gA = bM
	goto F
G:
	gB = bM
	goto H
I:
	gC = bN
	goto J
K:
	ao = bN
	goto L
M:
	gD = j0
	goto N
O:
	gE = j2
	goto P
j:
	goto aa
R:
	D = b + 2
dT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(D) {
		w = D
		goto k
	}
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if uint32(j5) <= uint32(p) {
		D = D + 2
		goto dT
	}
	w = D
	goto k
T:
	gI = e
dU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dY = gI - 2
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(dY))))
	if uint32(p) < uint32(j7) {
		gI = dY
		goto dU
	}
	bQ = dY
	goto U
V:
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(bQ))))
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	gJ = j8
	dZ = w
	d0 = bQ
	gK = j9
dV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*uint16)(unsafe.Add(a, uint32(dZ))) = uint16(gJ)
	*(*uint16)(unsafe.Add(a, uint32(d0))) = uint16(gK)
	gL = dZ
dW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aq = gL + 2
	gM = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if uint32(gM) <= uint32(p) {
		gL = aq
		goto dW
	}
	gN = d0
dX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bR = gN - 2
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(bR))))
	if uint32(p) < uint32(gO) {
		gN = bR
		goto dX
	}
	if uint32(aq) < uint32(bR) {
		gJ = gO
		dZ = aq
		d0 = bR
		gK = gM
		goto dV
	}
	d1 = aq
	goto W
X:
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(d2))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(ka)
	goto Y
ab:
	E = b + 2
dY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(E) {
		q = E
		goto l
	}
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	if uint32(kc) <= uint32(f) {
		E = E + 2
		goto dY
	}
	q = E
	goto l
ad:
	gQ = e
dZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d4 = gQ - 2
	ke = int32(*(*uint16)(unsafe.Add(a, uint32(d4))))
	if uint32(f) < uint32(ke) {
		gQ = d4
		goto dZ
	}
	ar = d4
	goto ae
af:
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(kg)
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(kf)
	bS = q + 2
	goto ag
ah:
	bT = bS
	bU = d5
	et = es
	eu = es
d0:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if et == 0 {
		goto d1
	}
	c2 = et
d2:
	if eu == 0 {
		goto d3
	}
	c3 = eu
d4:
	i3 = 0
	if base.B2i32(c2 == i3)|base.B2i32(c3 == i3) != 0 {
		y = c2
		i = c3
		goto v
	}
	c4 = c2
	c5 = c3
d5:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gT = 1
	gU = bT + base.I32_wrap_i64(base.I64_ctz(c4))<<(uint(gT)%32)
	kp = int32(*(*uint16)(unsafe.Add(a, uint32(gU))))
	gV = bU - base.I32_wrap_i64(base.I64_ctz(c5))<<(uint(gT)%32)
	kq = int32(*(*uint16)(unsafe.Add(a, uint32(gV))))
	*(*uint16)(unsafe.Add(a, uint32(gU))) = uint16(kq)
	*(*uint16)(unsafe.Add(a, uint32(gV))) = uint16(kp)
	i4 = 1
	c6 = (c4 - i4) & c4
	c7 = (c5 - i4) & c5
	if c7 == 0 {
		y = c6
		i = c7
		goto v
	}
	if c6 != 0 {
		c4 = c6
		c5 = c7
		goto d5
	}
	y = c6
	i = c7
v:
	d6 = base.B2i32(i == 0)
	if i == 0 {
		goto d6
	}
	gW = 0
d7:
	as = bU + gW
	if y == 0 {
		goto d8
	}
	gX = 0
d9:
	at = bT + gX
	gY = as - at
	if 252 < gY {
		bT = at
		bU = as
		et = y
		eu = i
		goto d0
	}
	gZ = gY >> 1
	if y|i == 0 {
		g3 = at
		g4 = as
		g5 = d6
		i5 = i
		g6 = gZ
		goto ai
	}
	g0 = gZ - 63
	g1 = 64
	if y == 0 {
		bV = at
		au = g0
		g9 = as
		ha = d6
		i6 = i
		hb = g1
		goto aj
	}
	av = at
	I = g0
	J = as
	he = d6
	d8 = g1
	t = y
	jh = i
	goto ao
d1:
	iV = 0
	F = bT
	T = iV
	iW = iV
ea:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(F+2))))
	kj = int32(*(*uint16)(unsafe.Add(a, uint32(F+4))))
	kk = int32(*(*uint16)(unsafe.Add(a, uint32(F+6))))
	iX = base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kh)))<<(uint(T)%64) | iW | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(ki)))<<(uint(T+1)%64) | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kj)))<<(uint(T+2)%64) | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kk)))<<(uint(T+3)%64)
	iY = T + 4
	if iY != 64 {
		F = F + 8
		T = iY
		iW = iX
		goto ea
	}
	c2 = iX
	goto d2
d3:
	iZ = 0
	G = bU
	U = iZ
	i0 = iZ
eb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kl = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	km = int32(*(*uint16)(unsafe.Add(a, uint32(G-2))))
	kn = int32(*(*uint16)(unsafe.Add(a, uint32(G-4))))
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(G-6))))
	i1 = base.I64_extend_i32_u(base.B2i32(uint32(kl) < uint32(f)))<<(uint(U)%64) | i0 | base.I64_extend_i32_u(base.B2i32(uint32(km) < uint32(f)))<<(uint(U+1)%64) | base.I64_extend_i32_u(base.B2i32(uint32(kn) < uint32(f)))<<(uint(U+2)%64) | base.I64_extend_i32_u(base.B2i32(uint32(ko) < uint32(f)))<<(uint(U+3)%64)
	i2 = U + 4
	if i2 != 64 {
		G = G - 8
		U = i2
		i0 = i1
		goto eb
	}
	c3 = i1
	goto d4
d6:
	gW = -128
	goto d7
d8:
	gX = 128
	goto d9
ak:
	ey = 0
	goto m
al:
	H = bV
	V = c8
	i9 = c8
ec:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kr = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(H+2))))
	kt = int32(*(*uint16)(unsafe.Add(a, uint32(H+4))))
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(H+6))))
	ev = base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kr)))<<(uint(V)%64) | i9 | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(ks)))<<(uint(V+1)%64) | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kt)))<<(uint(V+2)%64) | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(ku)))<<(uint(V+3)%64)
	hc = H + 8
	ew = V + 4
	if ew != i7&2147483644 {
		H = hc
		V = ew
		i9 = ev
		goto ec
	}
	if i8 == 0 {
		ey = ev
		goto m
	}
	hd = hc
	ja = ew
	jb = ev
	goto am
p:
	ax = hp
	eD = jx
ed:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jy = -1
	hq = base.I32_wrap_i64(base.I64_clz(eD)) ^ 63
	jz = eD & (jy<<(uint(base.I64_extend_i32_u(hq))%64) ^ jy)
	ed = av + ho<<1 + hq<<1
	if ed != ax {
		goto ee
	}
ef:
	hr = ax - 2
	if base.B2i32(jz == 0) == 0 {
		ax = hr
		eD = jz
		goto ed
	}
	bW = hr + 2
	goto g
ap:
	kH = base.B2i32(t == 0)
	if t == 0 {
		goto eg
	}
	ec = 0
eh:
	if t == 0 {
		goto ei
	}
	ho = ec
	jx = t
	hp = J - I<<1
	goto p
aq:
	K = J
	W = c9
	jk = c9
ej:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kw = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	kx = int32(*(*uint16)(unsafe.Add(a, uint32(K-2))))
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(K-4))))
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(K-6))))
	ez = base.I64_extend_i32_u(base.B2i32(uint32(kw) < uint32(f)))<<(uint(W)%64) | jk | base.I64_extend_i32_u(base.B2i32(uint32(kx) < uint32(f)))<<(uint(W+1)%64) | base.I64_extend_i32_u(base.B2i32(uint32(ky) < uint32(f)))<<(uint(W+2)%64) | base.I64_extend_i32_u(base.B2i32(uint32(kz) < uint32(f)))<<(uint(W+3)%64)
	hf = K - 8
	eA = W + 4
	if eA != ji&2147483644 {
		K = hf
		W = eA
		jk = ez
		goto ej
	}
	if jj == 0 {
		aM = ez
		goto n
	}
	hg = hf
	jl = eA
	jm = ez
	goto ar
au:
	ea = d8
	goto av
aw:
	hk = I
	goto ax
az:
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(eb))))
	kG = int32(*(*uint16)(unsafe.Add(a, uint32(aw))))
	*(*uint16)(unsafe.Add(a, uint32(eb))) = uint16(kG)
	*(*uint16)(unsafe.Add(a, uint32(aw))) = uint16(kF)
	goto aA
eg:
	ec = d8
	goto eh
ei:
	bW = av + ec<<1
	goto g
ee:
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(ed))))
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(ax))))
	*(*uint16)(unsafe.Add(a, uint32(ed))) = uint16(kJ)
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(kI)
	goto ef
aB:
	kK = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(kK)
	goto aC
q:
	m.StepsLeft = c - 1
	Fn591(m, b, h, ap, gG)
	a = m.M
	c = m.StepsLeft
	aO = h + 2
	aP = ap
	aQ = 0
	goto f
d:
	x = 1
	goto b
aG:
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(cf) < uint32(ce) {
		goto ek
	}
	hJ = cf
el:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(hJ)
	if uint32(ce) < uint32(cf) {
		goto em
	}
	hK = cf
en:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(hK)
	L = h - 2
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if uint32(ch) < uint32(cg) {
		goto eo
	}
	hL = ch
ep:
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(hL)
	if uint32(cg) < uint32(ch) {
		goto eq
	}
	hM = ch
er:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(hM)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(cj) < uint32(ci) {
		goto es
	}
	hN = cj
et:
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(hN)
	if uint32(ci) < uint32(cj) {
		goto eu
	}
	ck = cj
ev:
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	if uint32(cl) < uint32(ck) {
		goto ew
	}
	hO = cl
ex:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(hO)
	kN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(ck) < uint32(cl) {
		goto ey
	}
	hP = cl
ez:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(hP)
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if uint32(cn) < uint32(cm) {
		goto eA
	}
	hQ = cn
eB:
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(hQ)
	co = int32(*(*uint16)(unsafe.Add(a, uint32(b)+6)))
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(aA) < uint32(co) {
		goto eC
	}
	aB = aA
eD:
	if uint32(cm) < uint32(cn) {
		goto eE
	}
	N = cn
eF:
	if uint32(N) < uint32(aB) {
		goto eG
	}
	hR = N
eH:
	*(*uint16)(unsafe.Add(a, uint32(b)+6)) = uint16(hR)
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(co) < uint32(aA) {
		goto eI
	}
	cq = aA
eJ:
	if uint32(cq) < uint32(cp) {
		goto eK
	}
	hS = cp
eL:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(hS)
	if uint32(aB) < uint32(N) {
		goto eM
	}
	cr = N
eN:
	if uint32(cp) < uint32(cq) {
		goto eO
	}
	aC = cp
eP:
	if uint32(aC) < uint32(cr) {
		goto eQ
	}
	hT = aC
eR:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(hT)
	if uint32(cr) < uint32(aC) {
		goto eS
	}
	hU = aC
eT:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(hU)
	x = 1
	goto b
aF:
	b5 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if uint32(b6) < uint32(b5) {
		goto eU
	}
	hB = b6
eV:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(hB)
	if uint32(b5) < uint32(b6) {
		goto eW
	}
	hC = b6
eX:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(hC)
	b7 = h - 2
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	if uint32(b9) < uint32(b8) {
		goto eY
	}
	hD = b9
eZ:
	*(*uint16)(unsafe.Add(a, uint32(b7))) = uint16(hD)
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(b8) < uint32(b9) {
		goto e0
	}
	ay = b9
e1:
	if uint32(ay) < uint32(ca) {
		goto e2
	}
	hE = ay
e3:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(hE)
	if uint32(ca) < uint32(ay) {
		goto e4
	}
	hF = ay
e5:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(hF)
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	if uint32(cc) < uint32(cb) {
		goto e6
	}
	hG = cc
e7:
	*(*uint16)(unsafe.Add(a, uint32(b7))) = uint16(hG)
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(cb) < uint32(cc) {
		goto e8
	}
	az = cc
e9:
	if uint32(az) < uint32(cd) {
		goto fa
	}
	hH = az
fb:
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(hH)
	if uint32(cd) < uint32(az) {
		goto fc
	}
	hI = az
fd:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(hI)
	x = 1
	goto b
aE:
	bY = h - 2
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	b0 = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	if uint32(b0) < uint32(bZ) {
		goto fe
	}
	hw = b0
ff:
	*(*uint16)(unsafe.Add(a, uint32(bY))) = uint16(hw)
	if uint32(bZ) < uint32(b0) {
		goto fg
	}
	hx = b0
fh:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(hx)
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(b2) < uint32(b1) {
		goto fi
	}
	hy = b2
fj:
	*(*uint16)(unsafe.Add(a, uint32(bY))) = uint16(hy)
	if uint32(b1) < uint32(b2) {
		goto fk
	}
	b3 = b2
fl:
	b4 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+2)))
	if uint32(b4) < uint32(b3) {
		goto fm
	}
	hz = b4
fn:
	*(*uint16)(unsafe.Add(a, uint32(b)+2)) = uint16(hz)
	kM = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(b3) < uint32(b4) {
		goto fo
	}
	hA = b4
fp:
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(hA)
	x = 1
	goto b
aD:
	ht = h - 2
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(ht))))
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(b))))
	if uint32(hv) <= uint32(hu) {
		goto d
	}
	*(*uint16)(unsafe.Add(a, uint32(b))) = uint16(hu)
	*(*uint16)(unsafe.Add(a, uint32(ht))) = uint16(hv)
	x = 1
	goto b
fe:
	hw = bZ
	goto ff
fg:
	hx = bZ
	goto fh
fi:
	hy = b1
	goto fj
fk:
	b3 = b1
	goto fl
fm:
	hz = b3
	goto fn
fo:
	hA = kM
	goto fp
eU:
	hB = b5
	goto eV
eW:
	hC = b5
	goto eX
eY:
	hD = b8
	goto eZ
e0:
	ay = b8
	goto e1
e2:
	hE = ca
	goto e3
e4:
	hF = ca
	goto e5
e6:
	hG = cb
	goto e7
e8:
	az = cb
	goto e9
fa:
	hH = cd
	goto fb
fc:
	hI = cd
	goto fd
ek:
	hJ = ce
	goto el
em:
	hK = ce
	goto en
eo:
	hL = cg
	goto ep
eq:
	hM = cg
	goto er
es:
	hN = ci
	goto et
eu:
	ck = ci
	goto ev
ew:
	hO = ck
	goto ex
ey:
	hP = kN
	goto ez
eA:
	hQ = cm
	goto eB
eC:
	aB = co
	goto eD
eE:
	N = cm
	goto eF
eG:
	hR = aB
	goto eH
eI:
	cq = co
	goto eJ
eK:
	hS = aA
	goto eL
eM:
	cr = aB
	goto eN
eO:
	aC = cq
	goto eP
eQ:
	hT = cr
	goto eR
eS:
	hU = N
	goto eT
aH:
	aD = cs
	goto aI
aJ:
	hV = aD
	goto aK
aL:
	O = cs
	goto aM
aN:
	hW = r
	goto aO
aP:
	hX = aD
	goto aQ
aR:
	hY = O
	goto aS
r:
	ia = 2
	ib = aE + ia
	if ib != h {
		ee = aE
		ef = ib
		eh = eg + ia
		ej = h9
		h1 = ee
		aE = ef
		eg = eh
		ei = ej
		goto aT
	}
	goto d
e:
	S = 1
	goto c
aZ:
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(cM) < uint32(cL) {
		goto fq
	}
	it = cM
fr:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(it)
	if uint32(cL) < uint32(cM) {
		goto fs
	}
	iu = cM
ft:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(iu)
	P = e - 2
	cN = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if uint32(cO) < uint32(cN) {
		goto fu
	}
	iv = cO
fv:
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(iv)
	if uint32(cN) < uint32(cO) {
		goto fw
	}
	iw = cO
fx:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(iw)
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uint32(cQ) < uint32(cP) {
		goto fy
	}
	ix = cQ
fz:
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(ix)
	if uint32(cP) < uint32(cQ) {
		goto fA
	}
	cR = cQ
fB:
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	if uint32(cS) < uint32(cR) {
		goto fC
	}
	iy = cS
fD:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(iy)
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uint32(cR) < uint32(cS) {
		goto fE
	}
	iz = cS
fF:
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(iz)
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	if uint32(cU) < uint32(cT) {
		goto fG
	}
	iA = cU
fH:
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(iA)
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(d)+6)))
	aH = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(aH) < uint32(cV) {
		goto fI
	}
	aI = aH
fJ:
	if uint32(cT) < uint32(cU) {
		goto fK
	}
	Q = cU
fL:
	if uint32(Q) < uint32(aI) {
		goto fM
	}
	iB = Q
fN:
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(iB)
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uint32(cV) < uint32(aH) {
		goto fO
	}
	cX = aH
fP:
	if uint32(cX) < uint32(cW) {
		goto fQ
	}
	iC = cW
fR:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(iC)
	if uint32(aI) < uint32(Q) {
		goto fS
	}
	cY = Q
fT:
	if uint32(cW) < uint32(cX) {
		goto fU
	}
	aJ = cW
fV:
	if uint32(aJ) < uint32(cY) {
		goto fW
	}
	iD = aJ
fX:
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(iD)
	if uint32(cY) < uint32(aJ) {
		goto fY
	}
	iE = aJ
fZ:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(iE)
	S = 1
	goto c
aY:
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uint32(cD) < uint32(cC) {
		goto f0
	}
	il = cD
f1:
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(il)
	if uint32(cC) < uint32(cD) {
		goto f2
	}
	im = cD
f3:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(im)
	cE = e - 2
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	if uint32(cG) < uint32(cF) {
		goto f4
	}
	in = cG
f5:
	*(*uint16)(unsafe.Add(a, uint32(cE))) = uint16(in)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(cF) < uint32(cG) {
		goto f6
	}
	aF = cG
f7:
	if uint32(aF) < uint32(cH) {
		goto f8
	}
	io = aF
f9:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(io)
	if uint32(cH) < uint32(aF) {
		goto ga
	}
	ip = aF
gb:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ip)
	cI = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	if uint32(cJ) < uint32(cI) {
		goto gc
	}
	iq = cJ
gd:
	*(*uint16)(unsafe.Add(a, uint32(cE))) = uint16(iq)
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(cI) < uint32(cJ) {
		goto ge
	}
	aG = cJ
gf:
	if uint32(aG) < uint32(cK) {
		goto gg
	}
	ir = aG
gh:
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ir)
	if uint32(cK) < uint32(aG) {
		goto gi
	}
	is = aG
gj:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(is)
	S = 1
	goto c
aX:
	cv = e - 2
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	cx = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	if uint32(cx) < uint32(cw) {
		goto gk
	}
	ig = cx
gl:
	*(*uint16)(unsafe.Add(a, uint32(cv))) = uint16(ig)
	if uint32(cw) < uint32(cx) {
		goto gm
	}
	ih = cx
gn:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(ih)
	cy = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(cz) < uint32(cy) {
		goto gp
	}
	ii = cz
gq:
	*(*uint16)(unsafe.Add(a, uint32(cv))) = uint16(ii)
	if uint32(cy) < uint32(cz) {
		goto gr
	}
	cA = cz
gs:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(d)+2)))
	if uint32(cB) < uint32(cA) {
		goto gt
	}
	ij = cB
gu:
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(ij)
	kP = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(cA) < uint32(cB) {
		goto gv
	}
	ik = cB
gw:
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ik)
	S = 1
	goto c
aW:
	ic = e - 2
	id = int32(*(*uint16)(unsafe.Add(a, uint32(ic))))
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(d))))
	if uint32(ie) <= uint32(id) {
		goto e
	}
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(id)
	*(*uint16)(unsafe.Add(a, uint32(ic))) = uint16(ie)
	S = 1
	goto c
gk:
	ig = cw
	goto gl
gm:
	ih = cw
	goto gn
gp:
	ii = cy
	goto gq
gr:
	cA = cy
	goto gs
gt:
	ij = cA
	goto gu
gv:
	ik = kP
	goto gw
f0:
	il = cC
	goto f1
f2:
	im = cC
	goto f3
f4:
	in = cF
	goto f5
f6:
	aF = cF
	goto f7
f8:
	io = cH
	goto f9
ga:
	ip = cH
	goto gb
gc:
	iq = cI
	goto gd
ge:
	aG = cI
	goto gf
gg:
	ir = cK
	goto gh
gi:
	is = cK
	goto gj
fq:
	it = cL
	goto fr
fs:
	iu = cL
	goto ft
fu:
	iv = cN
	goto fv
fw:
	iw = cN
	goto fx
fy:
	ix = cP
	goto fz
fA:
	cR = cP
	goto fB
fC:
	iy = cR
	goto fD
fE:
	iz = kQ
	goto fF
fG:
	iA = cT
	goto fH
fI:
	aI = cV
	goto fJ
fK:
	Q = cT
	goto fL
fM:
	iB = aI
	goto fN
fO:
	cX = cV
	goto fP
fQ:
	iC = aH
	goto fR
fS:
	cY = aI
	goto fT
fU:
	aJ = cX
	goto fV
fW:
	iD = cY
	goto fX
fY:
	iE = Q
	goto fZ
a0:
	aK = cZ
	goto a1
a2:
	iF = aK
	goto a3
a4:
	R = cZ
	goto a5
a6:
	iG = s
	goto a7
a8:
	iH = aK
	goto a9
ba:
	iI = R
	goto bb
s:
	iT = 2
	iU = aL + iT
	if iU != e {
		el = aL
		em = iU
		eo = en + iT
		eq = iS
		iK = el
		aL = em
		en = eo
		ep = eq
		goto bc
	}
	goto e
bf:
	if x == 0 {
		aO = b
		e = h
		aP = ap
		aQ = Z
		goto f
	}
	goto a
	goto a
}
func Fn597(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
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
	if uint32(o) < uint32(bK) {
		goto E
	}
	gC = o
F:
	*(*int32)(unsafe.Add(a, uint32(j))) = gC
	if uint32(bK) < uint32(o) {
		goto G
	}
	gD = o
H:
	*(*int32)(unsafe.Add(a, uint32(b))) = gD
	bL = *(*int32)(unsafe.Add(a, uint32(j)))
	bM = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bM) < uint32(bL) {
		goto I
	}
	gE = bM
J:
	*(*int32)(unsafe.Add(a, uint32(j))) = gE
	j1 = *(*int32)(unsafe.Add(a, uint32(g)))
	bN = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(bL) < uint32(bM) {
		goto K
	}
	ap = bM
L:
	j2 = base.B2i32(uint32(ap) < uint32(bN))
	if uint32(ap) < uint32(bN) {
		goto M
	}
	gF = bN
N:
	*(*int32)(unsafe.Add(a, uint32(g))) = gF
	j3 = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(ap) < uint32(bN) {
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
	if uint32(j4) < uint32(q) {
		goto j
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(j5) <= uint32(q) {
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
	if uint32(j7) <= uint32(q) {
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
	if uint32(kc) <= uint32(f) {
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
	if uint32(ke) <= uint32(f) {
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
	jf = base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kw)))<<(uint(ev)%64) | jd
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
	jq = base.I64_extend_i32_u(base.B2i32(uint32(kB) < uint32(f)))<<(uint(ez)%64) | jo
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
	if uint32(cr) < uint32(cq) {
		goto aH
	}
	aE = cr
aI:
	s = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(s) < uint32(aE) {
		goto aJ
	}
	hW = s
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hW
	if uint32(cq) < uint32(cr) {
		goto aL
	}
	O = cr
aM:
	kP = base.B2i32(uint32(s) < uint32(O))
	if uint32(s) < uint32(O) {
		goto aN
	}
	hX = O
aO:
	*(*int32)(unsafe.Add(a, uint32(b))) = hX
	if uint32(aE) < uint32(s) {
		goto aP
	}
	hY = s
aQ:
	if uint32(s) < uint32(O) {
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
	if uint32(h3) <= uint32(ei) {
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
	if uint32(ei) < uint32(h7) {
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
	if uint32(cY) < uint32(cX) {
		goto a0
	}
	aL = cY
a1:
	t = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(t) < uint32(aL) {
		goto a2
	}
	iG = t
a3:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iG
	if uint32(cX) < uint32(cY) {
		goto a4
	}
	R = cY
a5:
	kS = base.B2i32(uint32(t) < uint32(R))
	if uint32(t) < uint32(R) {
		goto a6
	}
	iH = R
a7:
	*(*int32)(unsafe.Add(a, uint32(d))) = iH
	if uint32(aL) < uint32(t) {
		goto a8
	}
	iI = t
a9:
	if uint32(t) < uint32(R) {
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
	if uint32(iM) <= uint32(ep) {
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
	if uint32(ep) < uint32(iQ) {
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
	if uint32(bc) < uint32(bb) {
		goto bg
	}
	eS = bc
bh:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eS
	if uint32(bb) < uint32(bc) {
		goto bi
	}
	eT = bc
bj:
	*(*int32)(unsafe.Add(a, uint32(b))) = eT
	z = e - 4
	bd = *(*int32)(unsafe.Add(a, uint32(b)+12))
	be = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(be) < uint32(bd) {
		goto bk
	}
	eU = be
bl:
	*(*int32)(unsafe.Add(a, uint32(z))) = eU
	if uint32(bd) < uint32(be) {
		goto bm
	}
	eV = be
bn:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eV
	bf = *(*int32)(unsafe.Add(a, uint32(z)))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(bg) < uint32(bf) {
		goto bo
	}
	eW = bg
bp:
	*(*int32)(unsafe.Add(a, uint32(z))) = eW
	if uint32(bf) < uint32(bg) {
		goto bq
	}
	bh = bg
br:
	bi = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(bi) < uint32(bh) {
		goto bs
	}
	eX = bi
bt:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = eX
	jD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(bh) < uint32(bi) {
		goto bu
	}
	eY = bi
bv:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eY
	bj = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bk = *(*int32)(unsafe.Add(a, uint32(z)))
	if uint32(bk) < uint32(bj) {
		goto bw
	}
	eZ = bk
bx:
	*(*int32)(unsafe.Add(a, uint32(z))) = eZ
	bl = *(*int32)(unsafe.Add(a, uint32(b)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(ac) < uint32(bl) {
		goto by
	}
	ad = ac
bz:
	if uint32(bj) < uint32(bk) {
		goto bA
	}
	A = bk
bB:
	if uint32(A) < uint32(ad) {
		goto bC
	}
	e0 = A
bD:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = e0
	bm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(bl) < uint32(ac) {
		goto bE
	}
	bn = ac
bF:
	if uint32(bn) < uint32(bm) {
		goto bG
	}
	e1 = bm
bH:
	*(*int32)(unsafe.Add(a, uint32(b))) = e1
	if uint32(ad) < uint32(A) {
		goto bI
	}
	bo = A
bJ:
	if uint32(bm) < uint32(bn) {
		goto bK
	}
	ae = bm
bL:
	if uint32(ae) < uint32(bo) {
		goto bM
	}
	e2 = ae
bN:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e2
	if uint32(bo) < uint32(ae) {
		goto bO
	}
	e3 = ae
bP:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = e3
	goto a
z:
	a2 = *(*int32)(unsafe.Add(a, uint32(b)))
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(a3) < uint32(a2) {
		goto bQ
	}
	eK = a3
bR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eK
	if uint32(a2) < uint32(a3) {
		goto bS
	}
	eL = a3
bT:
	*(*int32)(unsafe.Add(a, uint32(b))) = eL
	a4 = e - 4
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(a6) < uint32(a5) {
		goto bU
	}
	eM = a6
bV:
	*(*int32)(unsafe.Add(a, uint32(a4))) = eM
	a7 = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(a5) < uint32(a6) {
		goto bW
	}
	aa = a6
bX:
	if uint32(aa) < uint32(a7) {
		goto bY
	}
	eN = aa
bZ:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eN
	if uint32(a7) < uint32(aa) {
		goto b0
	}
	eO = aa
b1:
	*(*int32)(unsafe.Add(a, uint32(b))) = eO
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a9 = *(*int32)(unsafe.Add(a, uint32(a4)))
	if uint32(a9) < uint32(a8) {
		goto b2
	}
	eP = a9
b3:
	*(*int32)(unsafe.Add(a, uint32(a4))) = eP
	ba = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(a8) < uint32(a9) {
		goto b4
	}
	ab = a9
b5:
	if uint32(ab) < uint32(ba) {
		goto b6
	}
	eQ = ab
b7:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eQ
	if uint32(ba) < uint32(ab) {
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
	if uint32(aX) < uint32(aW) {
		goto ca
	}
	eF = aX
cb:
	*(*int32)(unsafe.Add(a, uint32(aV))) = eF
	if uint32(aW) < uint32(aX) {
		goto cc
	}
	eG = aX
cd:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eG
	aY = *(*int32)(unsafe.Add(a, uint32(aV)))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(aZ) < uint32(aY) {
		goto ce
	}
	eH = aZ
cf:
	*(*int32)(unsafe.Add(a, uint32(aV))) = eH
	if uint32(aY) < uint32(aZ) {
		goto cg
	}
	a0 = aZ
ch:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(a1) < uint32(a0) {
		goto ci
	}
	eI = a1
cj:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eI
	jC = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(a0) < uint32(a1) {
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
	if uint32(eE) <= uint32(eD) {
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
	if uint32(do) < uint32(fd) {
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
	if uint32(dk) < uint32(e5) {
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
	if uint32(dk) < uint32(e9) {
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
	if uint32(do) < uint32(fg) {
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
	if uint32(dw) <= uint32(fB) {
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
	if uint32(fI) < uint32(dw) {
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
	fp = fo + base.B2i32(uint32(jF) < uint32(jG))
	fq = *(*int32)(unsafe.Add(a, uint32(b+fp<<(uint(dr)%32))))
	ds = *(*int32)(unsafe.Add(a, uint32(b+l<<(uint(dr)%32))))
	if uint32(fq) < uint32(ds) {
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
	fw = fu + base.B2i32(uint32(jH) < uint32(jI))
	fx = *(*int32)(unsafe.Add(a, uint32(b+fw<<(uint(fv)%32))))
	if uint32(ds) <= uint32(fx) {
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
	if uint32(fK) <= uint32(af) {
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
	if uint32(fM) < uint32(af) {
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
	if uint32(af) <= uint32(fT) {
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
	if uint32(jJ) < uint32(jK) {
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
	if uint32(jL) < uint32(jM) {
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
	jO = base.B2i32(uint32(ai) < uint32(aj))
	if uint32(ai) < uint32(aj) {
		goto cX
	}
	f4 = fZ
cY:
	if uint32(ai) < uint32(aj) {
		goto cZ
	}
	f5 = bt
c0:
	if uint32(aj) < uint32(ai) {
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
	if uint32(dN) <= uint32(gd) {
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
	if uint32(gj) < uint32(dN) {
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
	if uint32(o) < uint32(bv) {
		goto c7
	}
	gk = o
c8:
	*(*int32)(unsafe.Add(a, uint32(j))) = gk
	if uint32(bv) < uint32(o) {
		goto c9
	}
	gl = o
da:
	*(*int32)(unsafe.Add(a, uint32(g))) = gl
	bw = *(*int32)(unsafe.Add(a, uint32(j)))
	bx = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(bx) < uint32(bw) {
		goto db
	}
	gm = bx
dc:
	*(*int32)(unsafe.Add(a, uint32(j))) = gm
	jQ = *(*int32)(unsafe.Add(a, uint32(b)))
	by = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(bw) < uint32(bx) {
		goto dd
	}
	ak = bx
de:
	jR = base.B2i32(uint32(ak) < uint32(by))
	if uint32(ak) < uint32(by) {
		goto df
	}
	gn = by
dg:
	*(*int32)(unsafe.Add(a, uint32(b))) = gn
	jS = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(ak) < uint32(by) {
		goto dh
	}
	gp = ak
di:
	*(*int32)(unsafe.Add(a, uint32(g))) = gp
	v = g - 4
	bz = *(*int32)(unsafe.Add(a, uint32(v)))
	bA = *(*int32)(unsafe.Add(a, uint32(aT)))
	if uint32(bA) < uint32(bz) {
		goto dj
	}
	gq = bA
dk:
	*(*int32)(unsafe.Add(a, uint32(aT))) = gq
	if uint32(bz) < uint32(bA) {
		goto dl
	}
	gr = bA
dm:
	*(*int32)(unsafe.Add(a, uint32(v))) = gr
	bB = *(*int32)(unsafe.Add(a, uint32(aT)))
	bC = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(bC) < uint32(bB) {
		goto dn
	}
	gs = bC
do:
	*(*int32)(unsafe.Add(a, uint32(aT))) = gs
	jT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(bB) < uint32(bC) {
		goto dp
	}
	al = bC
dq:
	jU = base.B2i32(uint32(al) < uint32(bD))
	if uint32(al) < uint32(bD) {
		goto dr
	}
	gt = bD
ds:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gt
	jV = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(al) < uint32(bD) {
		goto dt
	}
	gu = al
du:
	*(*int32)(unsafe.Add(a, uint32(v))) = gu
	bE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(aS)))
	if uint32(bF) < uint32(bE) {
		goto dv
	}
	gv = bF
dw:
	*(*int32)(unsafe.Add(a, uint32(aS))) = gv
	if uint32(bE) < uint32(bF) {
		goto dx
	}
	gw = bF
dy:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gw
	bG = *(*int32)(unsafe.Add(a, uint32(aS)))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(bH) < uint32(bG) {
		goto dz
	}
	gx = bH
dA:
	*(*int32)(unsafe.Add(a, uint32(aS))) = gx
	jW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	bI = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(bG) < uint32(bH) {
		goto dB
	}
	am = bH
dC:
	jX = base.B2i32(uint32(am) < uint32(bI))
	if uint32(am) < uint32(bI) {
		goto dD
	}
	gy = bI
dE:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gy
	bJ = *(*int32)(unsafe.Add(a, uint32(g)))
	jY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(am) < uint32(bI) {
		goto dF
	}
	an = am
dG:
	if uint32(an) < uint32(bJ) {
		goto dH
	}
	ao = an
dI:
	p = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(p) < uint32(ao) {
		goto dJ
	}
	gz = p
dK:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = gz
	if uint32(bJ) < uint32(an) {
		goto dL
	}
	C = an
dM:
	jZ = base.B2i32(uint32(p) < uint32(C))
	if uint32(p) < uint32(C) {
		goto dN
	}
	gA = C
dO:
	*(*int32)(unsafe.Add(a, uint32(v))) = gA
	if uint32(ao) < uint32(p) {
		goto dP
	}
	gB = p
dQ:
	if uint32(p) < uint32(C) {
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
	if uint32(j6) <= uint32(q) {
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
	if uint32(q) < uint32(j8) {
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
	if uint32(gO) <= uint32(q) {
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
	if uint32(q) < uint32(gQ) {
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
	if uint32(kd) <= uint32(f) {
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
	if uint32(f) < uint32(kf) {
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
	iY = base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(ki)))<<(uint(T)%64) | iX | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kj)))<<(uint(T+1)%64) | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kk)))<<(uint(T+2)%64) | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kl)))<<(uint(T+3)%64)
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
	i2 = base.I64_extend_i32_u(base.B2i32(uint32(km) < uint32(f)))<<(uint(U)%64) | i1 | base.I64_extend_i32_u(base.B2i32(uint32(kn) < uint32(f)))<<(uint(U+1)%64) | base.I64_extend_i32_u(base.B2i32(uint32(ko) < uint32(f)))<<(uint(U+2)%64) | base.I64_extend_i32_u(base.B2i32(uint32(kp) < uint32(f)))<<(uint(U+3)%64)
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
	et = base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(ks)))<<(uint(V)%64) | ja | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kt)))<<(uint(V+1)%64) | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(ku)))<<(uint(V+2)%64) | base.I64_extend_i32_u(base.B2i32(uint32(f) <= uint32(kv)))<<(uint(V+3)%64)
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
	ex = base.I64_extend_i32_u(base.B2i32(uint32(kx) < uint32(f)))<<(uint(W)%64) | jl | base.I64_extend_i32_u(base.B2i32(uint32(ky) < uint32(f)))<<(uint(W+1)%64) | base.I64_extend_i32_u(base.B2i32(uint32(kz) < uint32(f)))<<(uint(W+2)%64) | base.I64_extend_i32_u(base.B2i32(uint32(kA) < uint32(f)))<<(uint(W+3)%64)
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
	Fn597(m, b, h, aq, gI)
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
	if uint32(cd) < uint32(cc) {
		goto ek
	}
	hK = cd
el:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hK
	if uint32(cc) < uint32(cd) {
		goto em
	}
	hL = cd
en:
	*(*int32)(unsafe.Add(a, uint32(b))) = hL
	L = h - 4
	ce = *(*int32)(unsafe.Add(a, uint32(b)+12))
	cf = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(cf) < uint32(ce) {
		goto eo
	}
	hM = cf
ep:
	*(*int32)(unsafe.Add(a, uint32(L))) = hM
	if uint32(ce) < uint32(cf) {
		goto eq
	}
	hN = cf
er:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hN
	cg = *(*int32)(unsafe.Add(a, uint32(L)))
	ch = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ch) < uint32(cg) {
		goto es
	}
	hO = ch
et:
	*(*int32)(unsafe.Add(a, uint32(L))) = hO
	if uint32(cg) < uint32(ch) {
		goto eu
	}
	ci = ch
ev:
	cj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(cj) < uint32(ci) {
		goto ew
	}
	hP = cj
ex:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hP
	kO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(ci) < uint32(cj) {
		goto ey
	}
	hQ = cj
ez:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hQ
	ck = *(*int32)(unsafe.Add(a, uint32(b)+4))
	cl = *(*int32)(unsafe.Add(a, uint32(L)))
	if uint32(cl) < uint32(ck) {
		goto eA
	}
	hR = cl
eB:
	*(*int32)(unsafe.Add(a, uint32(L))) = hR
	cm = *(*int32)(unsafe.Add(a, uint32(b)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(aB) < uint32(cm) {
		goto eC
	}
	aC = aB
eD:
	if uint32(ck) < uint32(cl) {
		goto eE
	}
	N = cl
eF:
	if uint32(N) < uint32(aC) {
		goto eG
	}
	hS = N
eH:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = hS
	cn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if uint32(cm) < uint32(aB) {
		goto eI
	}
	co = aB
eJ:
	if uint32(co) < uint32(cn) {
		goto eK
	}
	hT = cn
eL:
	*(*int32)(unsafe.Add(a, uint32(b))) = hT
	if uint32(aC) < uint32(N) {
		goto eM
	}
	cp = N
eN:
	if uint32(cn) < uint32(co) {
		goto eO
	}
	aD = cn
eP:
	if uint32(aD) < uint32(cp) {
		goto eQ
	}
	hU = aD
eR:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hU
	if uint32(cp) < uint32(aD) {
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
	if uint32(b4) < uint32(b3) {
		goto eU
	}
	hC = b4
eV:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hC
	if uint32(b3) < uint32(b4) {
		goto eW
	}
	hD = b4
eX:
	*(*int32)(unsafe.Add(a, uint32(b))) = hD
	b5 = h - 4
	b6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	b7 = *(*int32)(unsafe.Add(a, uint32(b5)))
	if uint32(b7) < uint32(b6) {
		goto eY
	}
	hE = b7
eZ:
	*(*int32)(unsafe.Add(a, uint32(b5))) = hE
	b8 = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(b6) < uint32(b7) {
		goto e0
	}
	az = b7
e1:
	if uint32(az) < uint32(b8) {
		goto e2
	}
	hF = az
e3:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hF
	if uint32(b8) < uint32(az) {
		goto e4
	}
	hG = az
e5:
	*(*int32)(unsafe.Add(a, uint32(b))) = hG
	b9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ca = *(*int32)(unsafe.Add(a, uint32(b5)))
	if uint32(ca) < uint32(b9) {
		goto e6
	}
	hH = ca
e7:
	*(*int32)(unsafe.Add(a, uint32(b5))) = hH
	cb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(b9) < uint32(ca) {
		goto e8
	}
	aA = ca
e9:
	if uint32(aA) < uint32(cb) {
		goto fa
	}
	hI = aA
fb:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hI
	if uint32(cb) < uint32(aA) {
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
	if uint32(bY) < uint32(bX) {
		goto fe
	}
	hx = bY
ff:
	*(*int32)(unsafe.Add(a, uint32(bW))) = hx
	if uint32(bX) < uint32(bY) {
		goto fg
	}
	hy = bY
fh:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hy
	bZ = *(*int32)(unsafe.Add(a, uint32(bW)))
	b0 = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(b0) < uint32(bZ) {
		goto fi
	}
	hz = b0
fj:
	*(*int32)(unsafe.Add(a, uint32(bW))) = hz
	if uint32(bZ) < uint32(b0) {
		goto fk
	}
	b1 = b0
fl:
	b2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(b2) < uint32(b1) {
		goto fm
	}
	hA = b2
fn:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hA
	kN = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(b1) < uint32(b2) {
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
	if uint32(hw) <= uint32(hv) {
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
	if uint32(cK) < uint32(cJ) {
		goto fq
	}
	iu = cK
fr:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = iu
	if uint32(cJ) < uint32(cK) {
		goto fs
	}
	iv = cK
ft:
	*(*int32)(unsafe.Add(a, uint32(d))) = iv
	P = e - 4
	cL = *(*int32)(unsafe.Add(a, uint32(d)+12))
	cM = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(cM) < uint32(cL) {
		goto fu
	}
	iw = cM
fv:
	*(*int32)(unsafe.Add(a, uint32(P))) = iw
	if uint32(cL) < uint32(cM) {
		goto fw
	}
	ix = cM
fx:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ix
	cN = *(*int32)(unsafe.Add(a, uint32(P)))
	cO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(cO) < uint32(cN) {
		goto fy
	}
	iy = cO
fz:
	*(*int32)(unsafe.Add(a, uint32(P))) = iy
	if uint32(cN) < uint32(cO) {
		goto fA
	}
	cP = cO
fB:
	cQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if uint32(cQ) < uint32(cP) {
		goto fC
	}
	iz = cQ
fD:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = iz
	kR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(cP) < uint32(cQ) {
		goto fE
	}
	iA = cQ
fF:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iA
	cR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cS = *(*int32)(unsafe.Add(a, uint32(P)))
	if uint32(cS) < uint32(cR) {
		goto fG
	}
	iB = cS
fH:
	*(*int32)(unsafe.Add(a, uint32(P))) = iB
	cT = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(aI) < uint32(cT) {
		goto fI
	}
	aJ = aI
fJ:
	if uint32(cR) < uint32(cS) {
		goto fK
	}
	Q = cS
fL:
	if uint32(Q) < uint32(aJ) {
		goto fM
	}
	iC = Q
fN:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = iC
	cU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(cT) < uint32(aI) {
		goto fO
	}
	cV = aI
fP:
	if uint32(cV) < uint32(cU) {
		goto fQ
	}
	iD = cU
fR:
	*(*int32)(unsafe.Add(a, uint32(d))) = iD
	if uint32(aJ) < uint32(Q) {
		goto fS
	}
	cW = Q
fT:
	if uint32(cU) < uint32(cV) {
		goto fU
	}
	aK = cU
fV:
	if uint32(aK) < uint32(cW) {
		goto fW
	}
	iE = aK
fX:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = iE
	if uint32(cW) < uint32(aK) {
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
	if uint32(cB) < uint32(cA) {
		goto f0
	}
	im = cB
f1:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = im
	if uint32(cA) < uint32(cB) {
		goto f2
	}
	in = cB
f3:
	*(*int32)(unsafe.Add(a, uint32(d))) = in
	cC = e - 4
	cD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	cE = *(*int32)(unsafe.Add(a, uint32(cC)))
	if uint32(cE) < uint32(cD) {
		goto f4
	}
	io = cE
f5:
	*(*int32)(unsafe.Add(a, uint32(cC))) = io
	cF = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(cD) < uint32(cE) {
		goto f6
	}
	aG = cE
f7:
	if uint32(aG) < uint32(cF) {
		goto f8
	}
	ip = aG
f9:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ip
	if uint32(cF) < uint32(aG) {
		goto ga
	}
	iq = aG
gb:
	*(*int32)(unsafe.Add(a, uint32(d))) = iq
	cG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(cC)))
	if uint32(cH) < uint32(cG) {
		goto gc
	}
	ir = cH
gd:
	*(*int32)(unsafe.Add(a, uint32(cC))) = ir
	cI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(cG) < uint32(cH) {
		goto ge
	}
	aH = cH
gf:
	if uint32(aH) < uint32(cI) {
		goto gg
	}
	is = aH
gh:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = is
	if uint32(cI) < uint32(aH) {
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
	if uint32(cv) < uint32(cu) {
		goto gk
	}
	ih = cv
gl:
	*(*int32)(unsafe.Add(a, uint32(ct))) = ih
	if uint32(cu) < uint32(cv) {
		goto gm
	}
	ii = cv
gn:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ii
	cw = *(*int32)(unsafe.Add(a, uint32(ct)))
	cx = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(cx) < uint32(cw) {
		goto gp
	}
	ij = cx
gq:
	*(*int32)(unsafe.Add(a, uint32(ct))) = ij
	if uint32(cw) < uint32(cx) {
		goto gr
	}
	cy = cx
gs:
	cz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if uint32(cz) < uint32(cy) {
		goto gt
	}
	ik = cz
gu:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ik
	kQ = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(cy) < uint32(cz) {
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
	if uint32(ig) <= uint32(ie) {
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
func Fn600(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var jt, V, aN, e, aO, aP, j, aQ, aR, b, da, W, aS, eA, aT, aU int32
	var y, db, eB, dc, dd, de, df, dg, dh, aV, eC, eD, eE, eF, eG, di int32
	var dj, aW, dk, aX, eH, eI, dl, k, eJ, dm, eK, eL, eM, ju, l, eN int32
	var eO, dn, eP, eQ, do, z, dp, eR, eS, eT, eU, eV, eW, eX, eY, dq int32
	var dr, ds, dt, du, eZ, e0, e1, e2, aY, e3, dv, e4, dw, X, dx, e5 int32
	var e6, dy, dz, e7, e8, dA, e9, fa, Y, dB, dC, fb, fc, fd, fe, aZ int32
	var ff, fg, jv, fh, fi, n, dD, a0, fj, fk, fl, dE, dF, fm, dG, dH int32
	var dI, fn, fo, fp, g, jw, u, jx, jy, jz, jA, fq, Z, fr, A, fs int32
	var dJ, v, ft, dK, a1, dL, dM, fu, aa, fv, a2, dN, dO, B, fw, dP int32
	var o, fx, dQ, ab, fy, a3, dR, fz, a4, a5, C, D, fA, fB, fC, dS int32
	var fD, ac, fE, ad, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, a6, ae int32
	var fP, fQ, fR, E, fS, fT, dT, dU, af, fU, ag, fV, fW, F, fX, fY int32
	var dV, fZ, f0, f1, jB, f2, f3, jC, f4, dW, ah, f5, dX, f6, ai, dY int32
	var f7, dZ, a7, f8, h, jD, f9, a8, a9, G, jE, ga, gb, gc, d0, aj int32
	var d1, d2, d3, d4, d5, ba, gd, ge, gf, gg, gh, gi, gj, w, d, gk int32
	var bb, bc, H, jF, gl, gm, d6, ak, d7, d8, d9, ea, eb, bd, gn, gp int32
	var gq, gr, gs, gt, gu, I int32
	var gv, gw, be, bf, gx, gy, bg, bh, gz, bi, bj, gA, jG, gB, bk, bl int64
	var gC, gD, bm, bn, gE, bo, al, gF, gG, bp, bq, gH, br, am, gI, gJ int64
	var bs, bt, gK, gL, bu, bv, gM, gN, bw, bx, gO, by, bz, gP, jH, gQ int64
	var bA, bB, gR, bC, an, ao, J, gS, bD, bE, gT, bF, ap, gU, gV, ec int64
	var gW, gX, gY, ed, gZ, g0, g1, jI, jJ, g2, ee, g3, ef, jK, jL, g4 int64
	var g5, eg, g6, eh, g7, aq, g8, jM, jN, g9, ha, ei, jO, jP, hb, hc int64
	var jQ, ar, as, hd, he, jR, hf, ej, hg, ek, hh, p, bG, hi, hj, bH int64
	var bI, hk, jS, bJ, at, hl, jT, hm, bK, bL, hn, ho, bM, bN, hp, jU int64
	var bO, au, hq, jV, hr, bP, bQ, hs, ht, bR, bS, hu, jW, bT, av, hv int64
	var bU, jX, aw, ax, q, hw, K, hx, hy, el, jY, bV, hz, hA, bW, bX int64
	var hB, jZ, bY, ay, hC, j0, hD, r, j1, j2, j3, j4, j5, j6, j7, hE int64
	var hF, hG, hH, j8, em, f, j9, ka, kb, kc, kd, ke, en, eo, hI, L int64
	var hJ, kf, kg, kh, ki, hK, hL, bZ, hM, N, hN, kj, kk, kl, km, hO int64
	var hP, b0, hQ, b1, b2, kn, ko, hR, b3, b4, x, i, hS, hT, hU, hV int64
	var b5, O, hW, kp, kq, kr, ks, ep, eq, hX, hY, er, hZ, h0, kt, h1 int64
	var h2, h3, es, b6, h4, h5, h6, b7, P, h7, ku, kv, kw, kx, et, eu int64
	var h8, h9, ev, ia, ib, ky, ic, id, ie, az, ig, b8, b9, kz, kA, ih int64
	var ca, cb, aA, Q, ew, ii, ij, kB, kC, ex, ik, il, im, kD, kE, kF int64
	var in, io, cc, cd, ip, iq, ce, cf, ir, cg, ch, is, kG, it, ci, cj int64
	var iu, iv, ck, cl, iw, cm, aB, ix, iy, cn, co, iz, cp, aC, iA, iB int64
	var cq, cr, iC, iD, cs, ct, iE, iF, cu, cv, iG, cw, cx, iH, kH, iI int64
	var cy, cz, iJ, cA, aD, aE, R, iK, cB, cC, iL, cD, aF, iM, iN, cE int64
	var cF, aG, s, iO, S, iP, iQ, iR, ey, iS, iT, iU, iV, iW, cG, cH int64
	var iX, iY, cI, cJ, iZ, cK, cL, i0, kI, i1, cM, cN, i2, i3, cO, cP int64
	var i4, cQ, aH, i5, i6, cR, cS, i7, cT, aI, i8, i9, cU, cV, ja, jb int64
	var cW, cX, jc, jd, cY, cZ, je, c0, c1, jf, kJ, jg, c2, c3, jh, c4 int64
	var aJ, aK, T, ji, c5, c6, jj, c7, aL, jk, jl, c8, c9, aM, t, jm int64
	var U, jn, jo, jp, ez, jq, jr, js int64
	_, _, _, _, _, _, _, _, _ = jv, jw, jx, jy, jz, jA, jB, jE, jF
	jt = m.G0
	V = jt - 16
	m.G0 = V
	aN = l0
	e = l1
	aO = l2
	aP = l3
f:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	j = e - 8
	aQ = e - 24
	aR = e - 16
	b = aN
	da = aO
	W = aP
v:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aS = (e - b) >> 3
	switch aS {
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
	if aS <= 23 {
		goto A
	}
	if da == 0 {
		goto B
	}
	g = b + aS<<2&-8
	p = *(*int64)(unsafe.Add(a, uint32(j)))
	if 129 <= uint32(aS) {
		goto C
	}
	bV = *(*int64)(unsafe.Add(a, uint32(b)))
	if p < bV {
		goto D
	}
	hz = p
E:
	*(*int64)(unsafe.Add(a, uint32(j))) = hz
	if bV < p {
		goto F
	}
	hA = p
G:
	*(*int64)(unsafe.Add(a, uint32(b))) = hA
	bW = *(*int64)(unsafe.Add(a, uint32(j)))
	bX = *(*int64)(unsafe.Add(a, uint32(g)))
	if bX < bW {
		goto H
	}
	hB = bX
I:
	*(*int64)(unsafe.Add(a, uint32(j))) = hB
	jZ = *(*int64)(unsafe.Add(a, uint32(g)))
	bY = *(*int64)(unsafe.Add(a, uint32(b)))
	if bW < bX {
		goto J
	}
	ay = bX
K:
	jA = base.B2i32(ay < bY)
	if ay < bY {
		goto L
	}
	hC = bY
M:
	*(*int64)(unsafe.Add(a, uint32(g))) = hC
	j0 = *(*int64)(unsafe.Add(a, uint32(b)))
	if ay < bY {
		goto N
	}
	hD = ay
O:
	*(*int64)(unsafe.Add(a, uint32(b))) = hD
P:
	fq = 1
	Z = da - fq
	fr = W & fq
	if fr != 0 {
		goto i
	}
	r = *(*int64)(unsafe.Add(a, uint32(b)))
	j1 = *(*int64)(unsafe.Add(a, uint32(b-8)))
	if j1 < r {
		goto i
	}
	j2 = *(*int64)(unsafe.Add(a, uint32(j)))
	if j2 <= r {
		goto Q
	}
	fs = b
R:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dJ = fs + 8
	j4 = *(*int64)(unsafe.Add(a, uint32(dJ)))
	if j4 <= r {
		fs = dJ
		goto R
	}
	v = dJ
j:
	if uint32(v) < uint32(e) {
		goto S
	}
	a1 = e
T:
	if uint32(v) < uint32(a1) {
		goto U
	}
	dN = v
V:
	dO = dN - 8
	if dO != b {
		goto W
	}
X:
	*(*int64)(unsafe.Add(a, uint32(dO))) = r
	b = dN
	da = Z
	W = 0
	goto v
Y:
	m.G0 = V + 16
	m.StepsLeft = c
	return
a:
	goto Y
Z:
	em = 0
	f = *(*int64)(unsafe.Add(a, uint32(b)))
	j9 = *(*int64)(unsafe.Add(a, uint32(e-8)))
	if j9 <= f {
		goto aa
	}
	fw = b
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dP = fw + 8
	kb = *(*int64)(unsafe.Add(a, uint32(dP)))
	if kb <= f {
		fw = dP
		goto ab
	}
	o = dP
k:
	if uint32(o) < uint32(e) {
		goto ac
	}
	ab = e
ad:
	fy = base.B2i32(uint32(ab) <= uint32(o))
	if fy == 0 {
		goto ae
	}
	a3 = o
af:
	dR = ab - 8
	fz = dR - a3
	if 1009 <= fz {
		goto ag
	}
	hS = em
	fJ = a3
	fK = 1
	fL = dR
	fM = fz >> 3
ah:
	fN = fM + 1
	fO = base.I32_div_s(fN, int32(2))
	hT = hS
	a6 = fJ
	ae = fO
	fP = fK
	fQ = fL
	fR = fN - fO
ai:
	if ae <= 0 {
		goto aj
	}
	hU = base.I64_extend_i32_u(ae)
	hV = hU & 3
	b5 = 0
	if 4 <= uint32(ae) {
		goto ak
	}
	hX = b5
	hY = b5
	fT = a6
al:
	er = hX
	hZ = hY
	h0 = hV
	dT = fT
am:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kt = *(*int64)(unsafe.Add(a, uint32(dT)))
	h1 = base.I64_extend_i32_u(base.B2i32(f <= kt))<<(uint(er)%64) | hZ
	h2 = 1
	h3 = h0 - h2
	if h3 != 0 {
		er = er + h2
		hZ = h1
		h0 = h3
		dT = dT + 8
		goto am
	}
	es = h1
l:
	b6 = es
	h4 = hT
	dU = a6
	af = fR
	fU = fP
	ag = fQ
	fV = ae
an:
	fW = 0
	if base.B2i32(fU == fW)|base.B2i32(af <= fW) != 0 {
		az = h4
		goto m
	}
	h5 = base.I64_extend_i32_u(af)
	h6 = h5 & 3
	b7 = 0
	if 4 <= uint32(af) {
		goto ao
	}
	h8 = b7
	h9 = b7
	fY = ag
ap:
	ev = h8
	ia = h9
	ib = h6
	dV = fY
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ky = *(*int64)(unsafe.Add(a, uint32(dV)))
	ic = base.I64_extend_i32_u(base.B2i32(ky < f))<<(uint(ev)%64) | ia
	id = 1
	ie = ib - id
	if ie != 0 {
		ev = ev + id
		ia = ic
		ib = ie
		dV = dV - 8
		goto aq
	}
	az = ic
m:
	ig = 0
	if base.B2i32(b6 == ig)|base.B2i32(az == ig) != 0 {
		aA = b6
		Q = az
		goto n
	}
	b8 = b6
	b9 = az
ar:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fZ = 3
	f0 = dU + base.I32_wrap_i64(base.I64_ctz(b8))<<(uint(fZ)%32)
	kz = *(*int64)(unsafe.Add(a, uint32(f0)))
	f1 = ag - base.I32_wrap_i64(base.I64_ctz(b9))<<(uint(fZ)%32)
	kA = *(*int64)(unsafe.Add(a, uint32(f1)))
	*(*int64)(unsafe.Add(a, uint32(f0))) = kA
	*(*int64)(unsafe.Add(a, uint32(f1))) = kz
	ih = 1
	ca = (b8 - ih) & b8
	cb = (b9 - ih) & b9
	if cb == 0 {
		aA = ca
		Q = cb
		goto n
	}
	if ca != 0 {
		b8 = ca
		b9 = cb
		goto ar
	}
	aA = ca
	Q = cb
n:
	jB = base.B2i32(Q == 0)
	if Q == 0 {
		goto as
	}
	f2 = 0
at:
	f3 = ag - f2<<3
	jC = base.B2i32(aA == 0)
	if aA == 0 {
		goto au
	}
	f4 = 0
av:
	dW = dU + f4<<3
	if jC == 0 {
		goto aw
	}
	if Q == 0 {
		dZ = dW
		goto o
	}
	ex = Q
	ai = dW
ax:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ik = -1
	il = base.I64_clz(ex)
	im = ex & (ik<<(uint(il^63)%64) ^ ik)
	dY = f3 + base.I32_wrap_i64(il)<<3 - 504
	if dY != ai {
		goto ay
	}
az:
	f7 = ai + 8
	if base.B2i32(im == 0) == 0 {
		ex = im
		ai = f7
		goto ax
	}
	dZ = f7
o:
	a7 = dZ - 8
	if a7 != b {
		goto aA
	}
aB:
	f8 = V + 4
	*(*int32)(unsafe.Add(a, uint32(f8))) = a7
	*(*int64)(unsafe.Add(a, uint32(a7))) = f
	*(*uint8)(unsafe.Add(a, uint32(f8)+4)) = uint8(fy)
	h = *(*int32)(unsafe.Add(a, uint32(V)+4))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if jD != 1 {
		goto p
	}
	switch (h - b) >> 3 {
	case 0, 1:
		goto d
	case 2:
		goto aC
	case 3:
		goto aD
	case 4:
		goto aE
	case 5:
		goto aF
	default:
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cF = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if cF < cE {
		goto aG
	}
	aG = cF
aH:
	s = *(*int64)(unsafe.Add(a, uint32(b)))
	if s < aG {
		goto aI
	}
	iO = s
aJ:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iO
	if cE < cF {
		goto aK
	}
	S = cF
aL:
	jE = base.B2i32(s < S)
	if s < S {
		goto aM
	}
	iP = S
aN:
	*(*int64)(unsafe.Add(a, uint32(b))) = iP
	if aG < s {
		goto aO
	}
	iQ = s
aP:
	if s < S {
		goto aQ
	}
	iR = iQ
aR:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iR
	ga = b + 24
	if ga == h {
		goto d
	}
	gb = 16
	d0 = b + gb
	d1 = ga
	d3 = gb
	d5 = 0
	gc = d0
	aj = d1
	d2 = d3
	d4 = d5
aS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ey = *(*int64)(unsafe.Add(a, uint32(aj)))
	iS = *(*int64)(unsafe.Add(a, uint32(gc)))
	if iS <= ey {
		gh = d4
		goto q
	}
	iT = iS
	ba = d2
aT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(b+ba+8))) = iT
	if ba == 0 {
		gf = b
		goto aU
	}
	gd = ba - 8
	ge = gd + b
	iU = *(*int64)(unsafe.Add(a, uint32(ge)))
	if ey < iU {
		iT = iU
		ba = gd
		goto aT
	}
	gf = ge + 8
aU:
	*(*int64)(unsafe.Add(a, uint32(gf))) = ey
	gg = d4 + 1
	if gg != 8 {
		gh = gg
		goto q
	}
	w = base.B2i32(aj+8 == h)
b:
	d = h + 8
	switch (e - d) >> 3 {
	case 0, 1:
		goto e
	case 2:
		goto aV
	case 3:
		goto aW
	case 4:
		goto aX
	case 5:
		goto aY
	default:
	}
	c8 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	c9 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if c9 < c8 {
		goto aZ
	}
	aM = c9
a0:
	t = *(*int64)(unsafe.Add(a, uint32(d)))
	if t < aM {
		goto a1
	}
	jm = t
a2:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = jm
	if c8 < c9 {
		goto a3
	}
	U = c9
a4:
	jF = base.B2i32(t < U)
	if t < U {
		goto a5
	}
	jn = U
a6:
	*(*int64)(unsafe.Add(a, uint32(d))) = jn
	if aM < t {
		goto a7
	}
	jo = t
a8:
	if t < U {
		goto a9
	}
	jp = jo
ba:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = jp
	gl = h + 32
	if gl == e {
		goto e
	}
	d6 = h + 24
	d7 = gl
	d9 = 16
	eb = 0
	gm = d6
	ak = d7
	d8 = d9
	ea = eb
bb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ez = *(*int64)(unsafe.Add(a, uint32(ak)))
	jq = *(*int64)(unsafe.Add(a, uint32(gm)))
	if jq <= ez {
		gs = ea
		goto r
	}
	jr = jq
	bd = d8
bc:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(d+bd+8))) = jr
	if bd == 0 {
		gq = d
		goto bd
	}
	gn = bd - 8
	gp = gn + d
	js = *(*int64)(unsafe.Add(a, uint32(gp)))
	if ez < js {
		jr = js
		bd = gn
		goto bc
	}
	gq = gp + 8
bd:
	*(*int64)(unsafe.Add(a, uint32(gq))) = ez
	gr = ea + 1
	if gr != 8 {
		gs = gr
		goto r
	}
	I = base.B2i32(ak+8 == e)
c:
	if I != 0 {
		goto be
	}
	if w == 0 {
		goto p
	}
	aN = d
	aO = Z
	aP = W
	goto f
z:
	bs = *(*int64)(unsafe.Add(a, uint32(b)))
	bt = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if bt < bs {
		goto bf
	}
	gK = bt
bg:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gK
	if bs < bt {
		goto bh
	}
	gL = bt
bi:
	*(*int64)(unsafe.Add(a, uint32(b))) = gL
	y = e - 8
	bu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	bv = *(*int64)(unsafe.Add(a, uint32(y)))
	if bv < bu {
		goto bj
	}
	gM = bv
bk:
	*(*int64)(unsafe.Add(a, uint32(y))) = gM
	if bu < bv {
		goto bl
	}
	gN = bv
bm:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gN
	bw = *(*int64)(unsafe.Add(a, uint32(y)))
	bx = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bx < bw {
		goto bn
	}
	gO = bx
bo:
	*(*int64)(unsafe.Add(a, uint32(y))) = gO
	if bw < bx {
		goto bp
	}
	by = bx
bq:
	bz = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if bz < by {
		goto br
	}
	gP = bz
bs:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gP
	jH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if by < bz {
		goto bt
	}
	gQ = bz
bu:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gQ
	bA = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bB = *(*int64)(unsafe.Add(a, uint32(y)))
	if bB < bA {
		goto bv
	}
	gR = bB
bw:
	*(*int64)(unsafe.Add(a, uint32(y))) = gR
	bC = *(*int64)(unsafe.Add(a, uint32(b)+24))
	an = *(*int64)(unsafe.Add(a, uint32(b)))
	if an < bC {
		goto bx
	}
	ao = an
by:
	if bA < bB {
		goto bz
	}
	J = bB
bA:
	if J < ao {
		goto bB
	}
	gS = J
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gS
	bD = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bC < an {
		goto bD
	}
	bE = an
bE:
	if bE < bD {
		goto bF
	}
	gT = bD
bG:
	*(*int64)(unsafe.Add(a, uint32(b))) = gT
	if ao < J {
		goto bH
	}
	bF = J
bI:
	if bD < bE {
		goto bJ
	}
	ap = bD
bK:
	if ap < bF {
		goto bL
	}
	gU = ap
bM:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gU
	if bF < ap {
		goto bN
	}
	gV = ap
bO:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gV
	goto a
y:
	bk = *(*int64)(unsafe.Add(a, uint32(b)))
	bl = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bl < bk {
		goto bP
	}
	gC = bl
bQ:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gC
	if bk < bl {
		goto bR
	}
	gD = bl
bS:
	*(*int64)(unsafe.Add(a, uint32(b))) = gD
	aU = e - 8
	bm = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bn = *(*int64)(unsafe.Add(a, uint32(aU)))
	if bn < bm {
		goto bT
	}
	gE = bn
bU:
	*(*int64)(unsafe.Add(a, uint32(aU))) = gE
	bo = *(*int64)(unsafe.Add(a, uint32(b)))
	if bm < bn {
		goto bV
	}
	al = bn
bW:
	if al < bo {
		goto bX
	}
	gF = al
bY:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gF
	if bo < al {
		goto bZ
	}
	gG = al
b0:
	*(*int64)(unsafe.Add(a, uint32(b))) = gG
	bp = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bq = *(*int64)(unsafe.Add(a, uint32(aU)))
	if bq < bp {
		goto b1
	}
	gH = bq
b2:
	*(*int64)(unsafe.Add(a, uint32(aU))) = gH
	br = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if bp < bq {
		goto b3
	}
	am = bq
b4:
	if am < br {
		goto b5
	}
	gI = am
b6:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gI
	if br < am {
		goto b7
	}
	gJ = am
b8:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gJ
	goto a
x:
	aT = e - 8
	be = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bf = *(*int64)(unsafe.Add(a, uint32(aT)))
	if bf < be {
		goto b9
	}
	gx = bf
ca:
	*(*int64)(unsafe.Add(a, uint32(aT))) = gx
	if be < bf {
		goto cb
	}
	gy = bf
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gy
	bg = *(*int64)(unsafe.Add(a, uint32(aT)))
	bh = *(*int64)(unsafe.Add(a, uint32(b)))
	if bh < bg {
		goto cd
	}
	gz = bh
ce:
	*(*int64)(unsafe.Add(a, uint32(aT))) = gz
	if bg < bh {
		goto cf
	}
	bi = bh
cg:
	bj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if bj < bi {
		goto ch
	}
	gA = bj
ci:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gA
	jG = *(*int64)(unsafe.Add(a, uint32(b)))
	if bi < bj {
		goto cj
	}
	gB = bj
ck:
	*(*int64)(unsafe.Add(a, uint32(b))) = gB
	goto a
w:
	eA = e - 8
	gv = *(*int64)(unsafe.Add(a, uint32(eA)))
	gw = *(*int64)(unsafe.Add(a, uint32(b)))
	if gw <= gv {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = gv
	*(*int64)(unsafe.Add(a, uint32(eA))) = gw
	goto a
b9:
	gx = be
	goto ca
cb:
	gy = be
	goto cc
cd:
	gz = bg
	goto ce
cf:
	bi = bg
	goto cg
ch:
	gA = bi
	goto ci
cj:
	gB = jG
	goto ck
bP:
	gC = bk
	goto bQ
bR:
	gD = bk
	goto bS
bT:
	gE = bm
	goto bU
bV:
	al = bm
	goto bW
bX:
	gF = bo
	goto bY
bZ:
	gG = bo
	goto b0
b1:
	gH = bp
	goto b2
b3:
	am = bp
	goto b4
b5:
	gI = br
	goto b6
b7:
	gJ = br
	goto b8
bf:
	gK = bs
	goto bg
bh:
	gL = bs
	goto bi
bj:
	gM = bu
	goto bk
bl:
	gN = bu
	goto bm
bn:
	gO = bw
	goto bo
bp:
	by = bw
	goto bq
br:
	gP = by
	goto bs
bt:
	gQ = jH
	goto bu
bv:
	gR = bA
	goto bw
bx:
	ao = bC
	goto by
bz:
	J = bA
	goto bA
bB:
	gS = ao
	goto bC
bD:
	bE = bC
	goto bE
bF:
	gT = an
	goto bG
bH:
	bF = ao
	goto bI
bJ:
	ap = bE
	goto bK
bL:
	gU = bF
	goto bM
bN:
	gV = J
	goto bO
A:
	db = b + 8
	eB = base.B2i32(b == e) | base.B2i32(db == e)
	if W&1 != 0 {
		goto cl
	}
	if eB != 0 {
		goto a
	}
	dj = b
	dk = db
	di = dj
	aW = dk
cm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ed = *(*int64)(unsafe.Add(a, uint32(di)+8))
	gZ = *(*int64)(unsafe.Add(a, uint32(di)))
	if ed < gZ {
		goto cn
	}
co:
	eI = aW + 8
	if e != eI {
		dj = aW
		dk = eI
		di = dj
		aW = dk
		goto cm
	}
	goto a
cl:
	if eB != 0 {
		goto a
	}
	dd = 0
	df = b
	dh = db
	dc = dd
	de = df
	dg = dh
cp:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ec = *(*int64)(unsafe.Add(a, uint32(de)+8))
	gW = *(*int64)(unsafe.Add(a, uint32(de)))
	if ec < gW {
		goto cq
	}
cr:
	eF = 8
	eG = dg + eF
	if e != eG {
		dd = dc + eF
		df = dg
		dh = eG
		dc = dd
		de = df
		dg = dh
		goto cp
	}
	goto a
cq:
	gX = gW
	aV = dc
cs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(b+aV+8))) = gX
	if aV == 0 {
		eE = b
		goto ct
	}
	eC = aV - 8
	eD = eC + b
	gY = *(*int64)(unsafe.Add(a, uint32(eD)))
	if ec < gY {
		gX = gY
		aV = eC
		goto cs
	}
	eE = eD + 8
ct:
	*(*int64)(unsafe.Add(a, uint32(eE))) = ec
	goto cr
cn:
	g0 = gZ
	aX = aW
cu:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(aX))) = g0
	eH = aX - 8
	g1 = *(*int64)(unsafe.Add(a, uint32(aX-16)))
	if ed < g1 {
		g0 = g1
		aX = eH
		goto cu
	}
	*(*int64)(unsafe.Add(a, uint32(eH))) = ed
	goto co
B:
	if b == e {
		goto a
	}
	if b != e {
		goto cv
	}
cw:
	goto a
cv:
	dl = e - b
	k = dl >> 3
	if k < 2 {
		goto s
	}
	eJ = 1
	dm = k + int32(uint32(dl)>>3)&eJ - eJ
	if 0 < dm {
		goto cx
	}
cy:
	eV = int32(uint32(k-2) >> 1)
	eW = b + eV<<3
	g5 = *(*int64)(unsafe.Add(a, uint32(eW)))
	eX = e - 8
	eg = *(*int64)(unsafe.Add(a, uint32(eX)))
	if eg <= g5 {
		goto s
	}
	dq = eX
	ds = eV
	du = eW
	eh = g5
	eY = dq
	dr = ds
	dt = du
	g6 = eh
cz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(eY))) = g6
	if dr == 0 {
		goto cA
	}
	eZ = 1
	e0 = int32(uint32(dr-eZ) >> (uint(eZ) % 32))
	e1 = b + e0<<3
	g7 = *(*int64)(unsafe.Add(a, uint32(e1)))
	if g7 < eg {
		dq = dt
		ds = e0
		du = e1
		eh = g7
		eY = dq
		dr = ds
		dt = du
		g6 = eh
		goto cz
	}
cA:
	*(*int64)(unsafe.Add(a, uint32(dt))) = eg
s:
	if e != e {
		goto cB
	}
cC:
	if 2 <= k {
		goto cD
	}
cE:
	goto cw
cx:
	eK = 2
	eL = dm - eK
	eM = int32(uint32(eL) >> 1)
	ju = base.I32_div_s(eL, eK)
	l = ju
cF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if base.B2i32(dm == 1)|base.B2i32(uint32(eM) < uint32(l)) != 0 {
		goto t
	}
	eN = 1
	eO = l<<(uint(eN)%32) | eN
	dn = 3
	jI = *(*int64)(unsafe.Add(a, uint32(b+eO<<(uint(dn)%32))))
	jJ = *(*int64)(unsafe.Add(a, uint32(b+l<<4+16)))
	eP = eO + base.B2i32(jI < jJ)
	g2 = *(*int64)(unsafe.Add(a, uint32(b+eP<<(uint(dn)%32))))
	ee = *(*int64)(unsafe.Add(a, uint32(b+l<<(uint(dn)%32))))
	if g2 < ee {
		goto t
	}
	do = l
	dp = eP
	ef = g2
	eQ = do
	z = dp
	g3 = ef
cG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(b+eQ<<3))) = g3
	if eM < z {
		goto cH
	}
	eR = 1
	eS = z<<(uint(eR)%32) | eR
	eT = 3
	jK = *(*int64)(unsafe.Add(a, uint32(b+eS<<(uint(eT)%32))))
	jL = *(*int64)(unsafe.Add(a, uint32(b+z<<4+16)))
	eU = eS + base.B2i32(jK < jL)
	g4 = *(*int64)(unsafe.Add(a, uint32(b+eU<<(uint(eT)%32))))
	if ee <= g4 {
		do = z
		dp = eU
		ef = g4
		eQ = do
		z = dp
		g3 = ef
		goto cG
	}
cH:
	*(*int64)(unsafe.Add(a, uint32(b+z<<3))) = ee
t:
	if 0 < l {
		l = l - 1
		goto cF
	}
	goto cy
cB:
	e2 = 2
	aY = e
cI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aq = *(*int64)(unsafe.Add(a, uint32(aY)))
	g8 = *(*int64)(unsafe.Add(a, uint32(b)))
	if g8 <= aq {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(aY))) = g8
	*(*int64)(unsafe.Add(a, uint32(b))) = aq
	if k < e2 {
		goto g
	}
	if base.B2i32(dl == 16) == 0 {
		goto cJ
	}
	dv = 1
cK:
	g9 = *(*int64)(unsafe.Add(a, uint32(b+dv<<3)))
	if g9 < aq {
		goto g
	}
	dw = 0
	dx = dv
	ei = g9
	e4 = dw
	X = dx
	ha = ei
cL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(b+e4<<3))) = ha
	if int32(uint32(k-e2)>>1) < X {
		goto cM
	}
	e5 = 1
	e6 = X << (uint(e5) % 32)
	dy = e6 | e5
	dz = e6 + 2
	if dz < k {
		goto cN
	}
	dA = dy
cO:
	hb = *(*int64)(unsafe.Add(a, uint32(b+dA<<3)))
	if aq <= hb {
		dw = X
		dx = dA
		ei = hb
		e4 = dw
		X = dx
		ha = ei
		goto cL
	}
cM:
	*(*int64)(unsafe.Add(a, uint32(b+X<<3))) = aq
g:
	e9 = aY + 8
	if e9 != e {
		aY = e9
		goto cI
	}
	goto cC
cJ:
	jM = *(*int64)(unsafe.Add(a, uint32(b)+8))
	jN = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if jM < jN {
		goto cP
	}
	e3 = 1
cQ:
	dv = e3
	goto cK
cP:
	e3 = 2
	goto cQ
cN:
	e7 = 3
	jO = *(*int64)(unsafe.Add(a, uint32(b+dy<<(uint(e7)%32))))
	jP = *(*int64)(unsafe.Add(a, uint32(b+dz<<(uint(e7)%32))))
	if jO < jP {
		goto cR
	}
	e8 = dy
cS:
	dA = e8
	goto cO
cR:
	e8 = dz
	goto cS
cD:
	fa = e
	Y = k
cT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hc = *(*int64)(unsafe.Add(a, uint32(b)))
	dB = b
	dC = 0
cU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fb = 1
	fc = dC << (uint(fb) % 32)
	fd = fc | fb
	fe = dB + dC<<3
	aZ = fe + 8
	ff = fc + 2
	if Y <= ff {
		goto cV
	}
	ar = *(*int64)(unsafe.Add(a, uint32(aZ)))
	fg = fe + 16
	as = *(*int64)(unsafe.Add(a, uint32(fg)))
	jv = base.B2i32(ar < as)
	if ar < as {
		goto cW
	}
	fh = fd
cX:
	if ar < as {
		goto cY
	}
	fi = aZ
cZ:
	if as < ar {
		goto c0
	}
	hd = as
c1:
	n = fi
	dD = fh
	he = hd
c2:
	*(*int64)(unsafe.Add(a, uint32(dB))) = he
	if dD <= int32(uint32(Y-2)>>1) {
		dB = n
		dC = dD
		goto cU
	}
	a0 = fa - 8
	if a0 == n {
		goto c3
	}
	jR = *(*int64)(unsafe.Add(a, uint32(a0)))
	*(*int64)(unsafe.Add(a, uint32(n))) = jR
	*(*int64)(unsafe.Add(a, uint32(a0))) = hc
	fj = (n - b + 8) >> 3
	if fj < 2 {
		goto h
	}
	fk = int32(uint32(fj-2) >> 1)
	fl = b + fk<<3
	hf = *(*int64)(unsafe.Add(a, uint32(fl)))
	ej = *(*int64)(unsafe.Add(a, uint32(n)))
	if ej <= hf {
		goto h
	}
	dF = fl
	dG = n
	dI = fk
	ek = hf
	dE = dF
	fm = dG
	dH = dI
	hg = ek
c4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(fm))) = hg
	if dH == 0 {
		goto c5
	}
	fn = 1
	fo = int32(uint32(dH-fn) >> (uint(fn) % 32))
	fp = b + fo<<3
	hh = *(*int64)(unsafe.Add(a, uint32(fp)))
	if hh < ej {
		dF = fp
		dG = dE
		dI = fo
		ek = hh
		dE = dF
		fm = dG
		dH = dI
		hg = ek
		goto c4
	}
c5:
	*(*int64)(unsafe.Add(a, uint32(dE))) = ej
h:
	if 2 < Y {
		fa = a0
		Y = Y - 1
		goto cT
	}
	goto cE
cV:
	jQ = *(*int64)(unsafe.Add(a, uint32(aZ)))
	n = aZ
	dD = fd
	he = jQ
	goto c2
cW:
	fh = ff
	goto cX
cY:
	fi = fg
	goto cZ
c0:
	hd = ar
	goto c1
c3:
	*(*int64)(unsafe.Add(a, uint32(n))) = hc
	goto h
C:
	bG = *(*int64)(unsafe.Add(a, uint32(g)))
	if p < bG {
		goto c6
	}
	hi = p
c7:
	*(*int64)(unsafe.Add(a, uint32(j))) = hi
	if bG < p {
		goto c8
	}
	hj = p
c9:
	*(*int64)(unsafe.Add(a, uint32(g))) = hj
	bH = *(*int64)(unsafe.Add(a, uint32(j)))
	bI = *(*int64)(unsafe.Add(a, uint32(b)))
	if bI < bH {
		goto da
	}
	hk = bI
db:
	*(*int64)(unsafe.Add(a, uint32(j))) = hk
	jS = *(*int64)(unsafe.Add(a, uint32(b)))
	bJ = *(*int64)(unsafe.Add(a, uint32(g)))
	if bH < bI {
		goto dc
	}
	at = bI
dd:
	jw = base.B2i32(at < bJ)
	if at < bJ {
		goto de
	}
	hl = bJ
df:
	*(*int64)(unsafe.Add(a, uint32(b))) = hl
	jT = *(*int64)(unsafe.Add(a, uint32(g)))
	if at < bJ {
		goto dg
	}
	hm = at
dh:
	*(*int64)(unsafe.Add(a, uint32(g))) = hm
	u = g - 8
	bK = *(*int64)(unsafe.Add(a, uint32(u)))
	bL = *(*int64)(unsafe.Add(a, uint32(aR)))
	if bL < bK {
		goto di
	}
	hn = bL
dj:
	*(*int64)(unsafe.Add(a, uint32(aR))) = hn
	if bK < bL {
		goto dk
	}
	ho = bL
dl:
	*(*int64)(unsafe.Add(a, uint32(u))) = ho
	bM = *(*int64)(unsafe.Add(a, uint32(aR)))
	bN = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if bN < bM {
		goto dm
	}
	hp = bN
dn:
	*(*int64)(unsafe.Add(a, uint32(aR))) = hp
	jU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bO = *(*int64)(unsafe.Add(a, uint32(u)))
	if bM < bN {
		goto do
	}
	au = bN
dp:
	jx = base.B2i32(au < bO)
	if au < bO {
		goto dq
	}
	hq = bO
dr:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = hq
	jV = *(*int64)(unsafe.Add(a, uint32(u)))
	if au < bO {
		goto ds
	}
	hr = au
dt:
	*(*int64)(unsafe.Add(a, uint32(u))) = hr
	bP = *(*int64)(unsafe.Add(a, uint32(g)+8))
	bQ = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if bQ < bP {
		goto du
	}
	hs = bQ
dv:
	*(*int64)(unsafe.Add(a, uint32(aQ))) = hs
	if bP < bQ {
		goto dw
	}
	ht = bQ
dx:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = ht
	bR = *(*int64)(unsafe.Add(a, uint32(aQ)))
	bS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if bS < bR {
		goto dy
	}
	hu = bS
dz:
	*(*int64)(unsafe.Add(a, uint32(aQ))) = hu
	jW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bT = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if bR < bS {
		goto dA
	}
	av = bS
dB:
	jy = base.B2i32(av < bT)
	if av < bT {
		goto dC
	}
	hv = bT
dD:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = hv
	bU = *(*int64)(unsafe.Add(a, uint32(g)))
	jX = *(*int64)(unsafe.Add(a, uint32(g)+8))
	if av < bT {
		goto dE
	}
	aw = av
dF:
	if aw < bU {
		goto dG
	}
	ax = aw
dH:
	q = *(*int64)(unsafe.Add(a, uint32(u)))
	if q < ax {
		goto dI
	}
	hw = q
dJ:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = hw
	if bU < aw {
		goto dK
	}
	K = aw
dL:
	jz = base.B2i32(q < K)
	if q < K {
		goto dM
	}
	hx = K
dN:
	*(*int64)(unsafe.Add(a, uint32(u))) = hx
	if ax < q {
		goto dO
	}
	hy = q
dP:
	if q < K {
		goto dQ
	}
	el = hy
dR:
	*(*int64)(unsafe.Add(a, uint32(g))) = el
	jY = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(b))) = el
	*(*int64)(unsafe.Add(a, uint32(g))) = jY
	goto P
c6:
	hi = bG
	goto c7
c8:
	hj = bG
	goto c9
da:
	hk = bH
	goto db
dc:
	at = bH
	goto dd
de:
	hl = jS
	goto df
dg:
	hm = jT
	goto dh
di:
	hn = bK
	goto dj
dk:
	ho = bK
	goto dl
dm:
	hp = bM
	goto dn
do:
	au = bM
	goto dp
dq:
	hq = jU
	goto dr
ds:
	hr = jV
	goto dt
du:
	hs = bP
	goto dv
dw:
	ht = bP
	goto dx
dy:
	hu = bR
	goto dz
dA:
	av = bR
	goto dB
dC:
	hv = jW
	goto dD
dE:
	aw = jX
	goto dF
dG:
	ax = bU
	goto dH
dI:
	hw = ax
	goto dJ
dK:
	K = bU
	goto dL
dM:
	hx = q
	goto dN
dO:
	hy = ax
	goto dP
dQ:
	el = K
	goto dR
D:
	hz = bV
	goto E
F:
	hA = bV
	goto G
H:
	hB = bW
	goto I
J:
	ay = bW
	goto K
L:
	hC = jZ
	goto M
N:
	hD = j0
	goto O
i:
	goto Z
Q:
	A = b + 8
dS:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(A) {
		v = A
		goto j
	}
	j3 = *(*int64)(unsafe.Add(a, uint32(A)))
	if j3 <= r {
		A = A + 8
		goto dS
	}
	v = A
	goto j
S:
	ft = e
dT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dK = ft - 8
	j5 = *(*int64)(unsafe.Add(a, uint32(dK)))
	if r < j5 {
		ft = dK
		goto dT
	}
	a1 = dK
	goto T
U:
	j6 = *(*int64)(unsafe.Add(a, uint32(a1)))
	j7 = *(*int64)(unsafe.Add(a, uint32(v)))
	dL = a1
	hE = j6
	hF = j7
	dM = v
dU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int64)(unsafe.Add(a, uint32(dM))) = hE
	*(*int64)(unsafe.Add(a, uint32(dL))) = hF
	fu = dM
dV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa = fu + 8
	hG = *(*int64)(unsafe.Add(a, uint32(aa)))
	if hG <= r {
		fu = aa
		goto dV
	}
	fv = dL
dW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a2 = fv - 8
	hH = *(*int64)(unsafe.Add(a, uint32(a2)))
	if r < hH {
		fv = a2
		goto dW
	}
	if uint32(aa) < uint32(a2) {
		dL = a2
		hE = hH
		hF = hG
		dM = aa
		goto dU
	}
	dN = aa
	goto V
W:
	j8 = *(*int64)(unsafe.Add(a, uint32(dO)))
	*(*int64)(unsafe.Add(a, uint32(b))) = j8
	goto X
aa:
	B = b + 8
dX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) <= uint32(B) {
		o = B
		goto k
	}
	ka = *(*int64)(unsafe.Add(a, uint32(B)))
	if ka <= f {
		B = B + 8
		goto dX
	}
	o = B
	goto k
ac:
	fx = e
dY:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dQ = fx - 8
	kc = *(*int64)(unsafe.Add(a, uint32(dQ)))
	if f < kc {
		fx = dQ
		goto dY
	}
	ab = dQ
	goto ad
ae:
	kd = *(*int64)(unsafe.Add(a, uint32(o)))
	ke = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(o))) = ke
	*(*int64)(unsafe.Add(a, uint32(ab))) = kd
	a3 = o + 8
	goto af
ag:
	en = em
	eo = em
	a4 = a3
	a5 = dR
dZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if en == 0 {
		goto d0
	}
	bZ = en
d1:
	if eo == 0 {
		goto d2
	}
	b0 = eo
d3:
	hQ = 0
	if base.B2i32(bZ == hQ)|base.B2i32(b0 == hQ) != 0 {
		x = bZ
		i = b0
		goto u
	}
	b1 = bZ
	b2 = b0
d4:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fA = 3
	fB = a4 + base.I32_wrap_i64(base.I64_ctz(b1))<<(uint(fA)%32)
	kn = *(*int64)(unsafe.Add(a, uint32(fB)))
	fC = a5 - base.I32_wrap_i64(base.I64_ctz(b2))<<(uint(fA)%32)
	ko = *(*int64)(unsafe.Add(a, uint32(fC)))
	*(*int64)(unsafe.Add(a, uint32(fB))) = ko
	*(*int64)(unsafe.Add(a, uint32(fC))) = kn
	hR = 1
	b3 = (b1 - hR) & b1
	b4 = (b2 - hR) & b2
	if b4 == 0 {
		x = b3
		i = b4
		goto u
	}
	if b3 != 0 {
		b1 = b3
		b2 = b4
		goto d4
	}
	x = b3
	i = b4
u:
	dS = base.B2i32(i == 0)
	if i == 0 {
		goto d5
	}
	fD = 0
d6:
	ac = a5 + fD
	if x == 0 {
		goto d7
	}
	fE = 0
d8:
	ad = a4 + fE
	fF = ac - ad
	if 1008 < fF {
		en = x
		eo = i
		a4 = ad
		a5 = ac
		goto dZ
	}
	fG = fF >> 3
	if x|i == 0 {
		hS = i
		fJ = ad
		fK = dS
		fL = ac
		fM = fG
		goto ah
	}
	fH = fG - 63
	fI = 64
	if x == 0 {
		hT = i
		a6 = ad
		ae = fH
		fP = dS
		fQ = ac
		fR = fI
		goto ai
	}
	b6 = x
	h4 = i
	dU = ad
	af = fH
	fU = dS
	ag = ac
	fV = fI
	goto an
d0:
	hI = 0
	L = hI
	hJ = hI
	C = a4
d9:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kf = *(*int64)(unsafe.Add(a, uint32(C)))
	kg = *(*int64)(unsafe.Add(a, uint32(C+8)))
	kh = *(*int64)(unsafe.Add(a, uint32(C+16)))
	ki = *(*int64)(unsafe.Add(a, uint32(C+24)))
	hK = base.I64_extend_i32_u(base.B2i32(f <= kf))<<(uint(L)%64) | hJ | base.I64_extend_i32_u(base.B2i32(f <= kg))<<(uint(L+1)%64) | base.I64_extend_i32_u(base.B2i32(f <= kh))<<(uint(L+2)%64) | base.I64_extend_i32_u(base.B2i32(f <= ki))<<(uint(L+3)%64)
	hL = L + 4
	if hL != 64 {
		L = hL
		hJ = hK
		C = C + 32
		goto d9
	}
	bZ = hK
	goto d1
d2:
	hM = 0
	N = hM
	hN = hM
	D = a5
ea:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kj = *(*int64)(unsafe.Add(a, uint32(D)))
	kk = *(*int64)(unsafe.Add(a, uint32(D-8)))
	kl = *(*int64)(unsafe.Add(a, uint32(D-16)))
	km = *(*int64)(unsafe.Add(a, uint32(D-24)))
	hO = base.I64_extend_i32_u(base.B2i32(kj < f))<<(uint(N)%64) | hN | base.I64_extend_i32_u(base.B2i32(kk < f))<<(uint(N+1)%64) | base.I64_extend_i32_u(base.B2i32(kl < f))<<(uint(N+2)%64) | base.I64_extend_i32_u(base.B2i32(km < f))<<(uint(N+3)%64)
	hP = N + 4
	if hP != 64 {
		N = hP
		hN = hO
		D = D - 32
		goto ea
	}
	b0 = hO
	goto d3
d5:
	fD = -512
	goto d6
d7:
	fE = 512
	goto d8
aj:
	es = 0
	goto l
ak:
	O = b5
	hW = b5
	E = a6
eb:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kp = *(*int64)(unsafe.Add(a, uint32(E)))
	kq = *(*int64)(unsafe.Add(a, uint32(E+8)))
	kr = *(*int64)(unsafe.Add(a, uint32(E+16)))
	ks = *(*int64)(unsafe.Add(a, uint32(E+24)))
	ep = base.I64_extend_i32_u(base.B2i32(f <= kp))<<(uint(O)%64) | hW | base.I64_extend_i32_u(base.B2i32(f <= kq))<<(uint(O+1)%64) | base.I64_extend_i32_u(base.B2i32(f <= kr))<<(uint(O+2)%64) | base.I64_extend_i32_u(base.B2i32(f <= ks))<<(uint(O+3)%64)
	fS = E + 32
	eq = O + 4
	if eq != hU&2147483644 {
		O = eq
		hW = ep
		E = fS
		goto eb
	}
	if hV == 0 {
		es = ep
		goto l
	}
	hX = eq
	hY = ep
	fT = fS
	goto al
ao:
	P = b7
	h7 = b7
	F = ag
ec:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ku = *(*int64)(unsafe.Add(a, uint32(F)))
	kv = *(*int64)(unsafe.Add(a, uint32(F-8)))
	kw = *(*int64)(unsafe.Add(a, uint32(F-16)))
	kx = *(*int64)(unsafe.Add(a, uint32(F-24)))
	et = base.I64_extend_i32_u(base.B2i32(ku < f))<<(uint(P)%64) | h7 | base.I64_extend_i32_u(base.B2i32(kv < f))<<(uint(P+1)%64) | base.I64_extend_i32_u(base.B2i32(kw < f))<<(uint(P+2)%64) | base.I64_extend_i32_u(base.B2i32(kx < f))<<(uint(P+3)%64)
	fX = F - 32
	eu = P + 4
	if eu != h5&2147483644 {
		P = eu
		h7 = et
		F = fX
		goto ec
	}
	if h6 == 0 {
		az = et
		goto m
	}
	h8 = eu
	h9 = et
	fY = fX
	goto ap
as:
	f2 = af
	goto at
au:
	f4 = fV
	goto av
aw:
	ew = aA
	ah = f3
ed:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ii = -1
	f5 = base.I32_wrap_i64(base.I64_clz(ew)) ^ 63
	ij = ew & (ii<<(uint(base.I64_extend_i32_u(f5))%64) ^ ii)
	dX = dW + f5<<3
	if dX != ah {
		goto ee
	}
ef:
	f6 = ah - 8
	if base.B2i32(ij == 0) == 0 {
		ew = ij
		ah = f6
		goto ed
	}
	dZ = f6 + 8
	goto o
ee:
	kB = *(*int64)(unsafe.Add(a, uint32(dX)))
	kC = *(*int64)(unsafe.Add(a, uint32(ah)))
	*(*int64)(unsafe.Add(a, uint32(dX))) = kC
	*(*int64)(unsafe.Add(a, uint32(ah))) = kB
	goto ef
ay:
	kD = *(*int64)(unsafe.Add(a, uint32(dY)))
	kE = *(*int64)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(dY))) = kE
	*(*int64)(unsafe.Add(a, uint32(ai))) = kD
	goto az
aA:
	kF = *(*int64)(unsafe.Add(a, uint32(a7)))
	*(*int64)(unsafe.Add(a, uint32(b))) = kF
	goto aB
p:
	m.StepsLeft = c - 1
	Fn600(m, b, h, Z, fr)
	a = m.M
	c = m.StepsLeft
	aN = h + 8
	aO = Z
	aP = 0
	goto f
d:
	w = 1
	goto b
aF:
	cq = *(*int64)(unsafe.Add(a, uint32(b)))
	cr = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if cr < cq {
		goto eg
	}
	iC = cr
eh:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iC
	if cq < cr {
		goto ei
	}
	iD = cr
ej:
	*(*int64)(unsafe.Add(a, uint32(b))) = iD
	G = h - 8
	cs = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ct = *(*int64)(unsafe.Add(a, uint32(G)))
	if ct < cs {
		goto ek
	}
	iE = ct
el:
	*(*int64)(unsafe.Add(a, uint32(G))) = iE
	if cs < ct {
		goto em
	}
	iF = ct
en:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iF
	cu = *(*int64)(unsafe.Add(a, uint32(G)))
	cv = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if cv < cu {
		goto eo
	}
	iG = cv
ep:
	*(*int64)(unsafe.Add(a, uint32(G))) = iG
	if cu < cv {
		goto eq
	}
	cw = cv
er:
	cx = *(*int64)(unsafe.Add(a, uint32(b)+24))
	if cx < cw {
		goto es
	}
	iH = cx
et:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iH
	kH = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if cw < cx {
		goto eu
	}
	iI = cx
ev:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iI
	cy = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cz = *(*int64)(unsafe.Add(a, uint32(G)))
	if cz < cy {
		goto ew
	}
	iJ = cz
ex:
	*(*int64)(unsafe.Add(a, uint32(G))) = iJ
	cA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	aD = *(*int64)(unsafe.Add(a, uint32(b)))
	if aD < cA {
		goto ey
	}
	aE = aD
ez:
	if cy < cz {
		goto eA
	}
	R = cz
eB:
	if R < aE {
		goto eC
	}
	iK = R
eD:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = iK
	cB = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if cA < aD {
		goto eE
	}
	cC = aD
eF:
	if cC < cB {
		goto eG
	}
	iL = cB
eH:
	*(*int64)(unsafe.Add(a, uint32(b))) = iL
	if aE < R {
		goto eI
	}
	cD = R
eJ:
	if cB < cC {
		goto eK
	}
	aF = cB
eL:
	if aF < cD {
		goto eM
	}
	iM = aF
eN:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iM
	if cD < aF {
		goto eO
	}
	iN = aF
eP:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iN
	w = 1
	goto b
aE:
	ci = *(*int64)(unsafe.Add(a, uint32(b)))
	cj = *(*int64)(unsafe.Add(a, uint32(b)+16))
	if cj < ci {
		goto eQ
	}
	iu = cj
eR:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iu
	if ci < cj {
		goto eS
	}
	iv = cj
eT:
	*(*int64)(unsafe.Add(a, uint32(b))) = iv
	a9 = h - 8
	ck = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cl = *(*int64)(unsafe.Add(a, uint32(a9)))
	if cl < ck {
		goto eU
	}
	iw = cl
eV:
	*(*int64)(unsafe.Add(a, uint32(a9))) = iw
	cm = *(*int64)(unsafe.Add(a, uint32(b)))
	if ck < cl {
		goto eW
	}
	aB = cl
eX:
	if aB < cm {
		goto eY
	}
	ix = aB
eZ:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = ix
	if cm < aB {
		goto e0
	}
	iy = aB
e1:
	*(*int64)(unsafe.Add(a, uint32(b))) = iy
	cn = *(*int64)(unsafe.Add(a, uint32(b)+16))
	co = *(*int64)(unsafe.Add(a, uint32(a9)))
	if co < cn {
		goto e2
	}
	iz = co
e3:
	*(*int64)(unsafe.Add(a, uint32(a9))) = iz
	cp = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if cn < co {
		goto e4
	}
	aC = co
e5:
	if aC < cp {
		goto e6
	}
	iA = aC
e7:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = iA
	if cp < aC {
		goto e8
	}
	iB = aC
e9:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iB
	w = 1
	goto b
aD:
	a8 = h - 8
	cc = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cd = *(*int64)(unsafe.Add(a, uint32(a8)))
	if cd < cc {
		goto fa
	}
	ip = cd
fb:
	*(*int64)(unsafe.Add(a, uint32(a8))) = ip
	if cc < cd {
		goto fc
	}
	iq = cd
fd:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = iq
	ce = *(*int64)(unsafe.Add(a, uint32(a8)))
	cf = *(*int64)(unsafe.Add(a, uint32(b)))
	if cf < ce {
		goto fe
	}
	ir = cf
ff:
	*(*int64)(unsafe.Add(a, uint32(a8))) = ir
	if ce < cf {
		goto fg
	}
	cg = cf
fh:
	ch = *(*int64)(unsafe.Add(a, uint32(b)+8))
	if ch < cg {
		goto fi
	}
	is = ch
fj:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = is
	kG = *(*int64)(unsafe.Add(a, uint32(b)))
	if cg < ch {
		goto fk
	}
	it = ch
fl:
	*(*int64)(unsafe.Add(a, uint32(b))) = it
	w = 1
	goto b
aC:
	f9 = h - 8
	in = *(*int64)(unsafe.Add(a, uint32(f9)))
	io = *(*int64)(unsafe.Add(a, uint32(b)))
	if io <= in {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(b))) = in
	*(*int64)(unsafe.Add(a, uint32(f9))) = io
	w = 1
	goto b
fa:
	ip = cc
	goto fb
fc:
	iq = cc
	goto fd
fe:
	ir = ce
	goto ff
fg:
	cg = ce
	goto fh
fi:
	is = cg
	goto fj
fk:
	it = kG
	goto fl
eQ:
	iu = ci
	goto eR
eS:
	iv = ci
	goto eT
eU:
	iw = ck
	goto eV
eW:
	aB = ck
	goto eX
eY:
	ix = cm
	goto eZ
e0:
	iy = cm
	goto e1
e2:
	iz = cn
	goto e3
e4:
	aC = cn
	goto e5
e6:
	iA = cp
	goto e7
e8:
	iB = cp
	goto e9
eg:
	iC = cq
	goto eh
ei:
	iD = cq
	goto ej
ek:
	iE = cs
	goto el
em:
	iF = cs
	goto en
eo:
	iG = cu
	goto ep
eq:
	cw = cu
	goto er
es:
	iH = cw
	goto et
eu:
	iI = kH
	goto ev
ew:
	iJ = cy
	goto ex
ey:
	aE = cA
	goto ez
eA:
	R = cy
	goto eB
eC:
	iK = aE
	goto eD
eE:
	cC = cA
	goto eF
eG:
	iL = aD
	goto eH
eI:
	cD = aE
	goto eJ
eK:
	aF = cC
	goto eL
eM:
	iM = cD
	goto eN
eO:
	iN = R
	goto eP
aG:
	aG = cE
	goto aH
aI:
	iO = aG
	goto aJ
aK:
	S = cE
	goto aL
aM:
	iP = s
	goto aN
aO:
	iQ = aG
	goto aP
aQ:
	iR = S
	goto aR
q:
	gi = 8
	gj = aj + gi
	if gj != h {
		d0 = aj
		d1 = gj
		d3 = d2 + gi
		d5 = gh
		gc = d0
		aj = d1
		d2 = d3
		d4 = d5
		goto aS
	}
	goto d
e:
	I = 1
	goto c
aY:
	cU = *(*int64)(unsafe.Add(a, uint32(d)))
	cV = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if cV < cU {
		goto fm
	}
	ja = cV
fn:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ja
	if cU < cV {
		goto fo
	}
	jb = cV
fp:
	*(*int64)(unsafe.Add(a, uint32(d))) = jb
	H = e - 8
	cW = *(*int64)(unsafe.Add(a, uint32(d)+24))
	cX = *(*int64)(unsafe.Add(a, uint32(H)))
	if cX < cW {
		goto fq
	}
	jc = cX
fr:
	*(*int64)(unsafe.Add(a, uint32(H))) = jc
	if cW < cX {
		goto fs
	}
	jd = cX
ft:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = jd
	cY = *(*int64)(unsafe.Add(a, uint32(H)))
	cZ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if cZ < cY {
		goto fu
	}
	je = cZ
fv:
	*(*int64)(unsafe.Add(a, uint32(H))) = je
	if cY < cZ {
		goto fw
	}
	c0 = cZ
fx:
	c1 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	if c1 < c0 {
		goto fy
	}
	jf = c1
fz:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = jf
	kJ = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if c0 < c1 {
		goto fA
	}
	jg = c1
fB:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = jg
	c2 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	c3 = *(*int64)(unsafe.Add(a, uint32(H)))
	if c3 < c2 {
		goto fC
	}
	jh = c3
fD:
	*(*int64)(unsafe.Add(a, uint32(H))) = jh
	c4 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	aJ = *(*int64)(unsafe.Add(a, uint32(d)))
	if aJ < c4 {
		goto fE
	}
	aK = aJ
fF:
	if c2 < c3 {
		goto fG
	}
	T = c3
fH:
	if T < aK {
		goto fI
	}
	ji = T
fJ:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ji
	c5 = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if c4 < aJ {
		goto fK
	}
	c6 = aJ
fL:
	if c6 < c5 {
		goto fM
	}
	jj = c5
fN:
	*(*int64)(unsafe.Add(a, uint32(d))) = jj
	if aK < T {
		goto fO
	}
	c7 = T
fP:
	if c5 < c6 {
		goto fQ
	}
	aL = c5
fR:
	if aL < c7 {
		goto fS
	}
	jk = aL
fT:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = jk
	if c7 < aL {
		goto fU
	}
	jl = aL
fV:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = jl
	I = 1
	goto c
aX:
	cM = *(*int64)(unsafe.Add(a, uint32(d)))
	cN = *(*int64)(unsafe.Add(a, uint32(d)+16))
	if cN < cM {
		goto fW
	}
	i2 = cN
fX:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i2
	if cM < cN {
		goto fY
	}
	i3 = cN
fZ:
	*(*int64)(unsafe.Add(a, uint32(d))) = i3
	bc = e - 8
	cO = *(*int64)(unsafe.Add(a, uint32(d)+8))
	cP = *(*int64)(unsafe.Add(a, uint32(bc)))
	if cP < cO {
		goto f0
	}
	i4 = cP
f1:
	*(*int64)(unsafe.Add(a, uint32(bc))) = i4
	cQ = *(*int64)(unsafe.Add(a, uint32(d)))
	if cO < cP {
		goto f2
	}
	aH = cP
f3:
	if aH < cQ {
		goto f4
	}
	i5 = aH
f5:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i5
	if cQ < aH {
		goto f6
	}
	i6 = aH
f7:
	*(*int64)(unsafe.Add(a, uint32(d))) = i6
	cR = *(*int64)(unsafe.Add(a, uint32(d)+16))
	cS = *(*int64)(unsafe.Add(a, uint32(bc)))
	if cS < cR {
		goto f8
	}
	i7 = cS
f9:
	*(*int64)(unsafe.Add(a, uint32(bc))) = i7
	cT = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if cR < cS {
		goto ga
	}
	aI = cS
gb:
	if aI < cT {
		goto gc
	}
	i8 = aI
gd:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = i8
	if cT < aI {
		goto ge
	}
	i9 = aI
gf:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i9
	I = 1
	goto c
aW:
	bb = e - 8
	cG = *(*int64)(unsafe.Add(a, uint32(d)+8))
	cH = *(*int64)(unsafe.Add(a, uint32(bb)))
	if cH < cG {
		goto gg
	}
	iX = cH
gh:
	*(*int64)(unsafe.Add(a, uint32(bb))) = iX
	if cG < cH {
		goto gi
	}
	iY = cH
gj:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = iY
	cI = *(*int64)(unsafe.Add(a, uint32(bb)))
	cJ = *(*int64)(unsafe.Add(a, uint32(d)))
	if cJ < cI {
		goto gk
	}
	iZ = cJ
gl:
	*(*int64)(unsafe.Add(a, uint32(bb))) = iZ
	if cI < cJ {
		goto gm
	}
	cK = cJ
gn:
	cL = *(*int64)(unsafe.Add(a, uint32(d)+8))
	if cL < cK {
		goto gp
	}
	i0 = cL
gq:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = i0
	kI = *(*int64)(unsafe.Add(a, uint32(d)))
	if cK < cL {
		goto gr
	}
	i1 = cL
gs:
	*(*int64)(unsafe.Add(a, uint32(d))) = i1
	I = 1
	goto c
aV:
	gk = e - 8
	iV = *(*int64)(unsafe.Add(a, uint32(gk)))
	iW = *(*int64)(unsafe.Add(a, uint32(d)))
	if iW <= iV {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(d))) = iV
	*(*int64)(unsafe.Add(a, uint32(gk))) = iW
	I = 1
	goto c
gg:
	iX = cG
	goto gh
gi:
	iY = cG
	goto gj
gk:
	iZ = cI
	goto gl
gm:
	cK = cI
	goto gn
gp:
	i0 = cK
	goto gq
gr:
	i1 = kI
	goto gs
fW:
	i2 = cM
	goto fX
fY:
	i3 = cM
	goto fZ
f0:
	i4 = cO
	goto f1
f2:
	aH = cO
	goto f3
f4:
	i5 = cQ
	goto f5
f6:
	i6 = cQ
	goto f7
f8:
	i7 = cR
	goto f9
ga:
	aI = cR
	goto gb
gc:
	i8 = cT
	goto gd
ge:
	i9 = cT
	goto gf
fm:
	ja = cU
	goto fn
fo:
	jb = cU
	goto fp
fq:
	jc = cW
	goto fr
fs:
	jd = cW
	goto ft
fu:
	je = cY
	goto fv
fw:
	c0 = cY
	goto fx
fy:
	jf = c0
	goto fz
fA:
	jg = kJ
	goto fB
fC:
	jh = c2
	goto fD
fE:
	aK = c4
	goto fF
fG:
	T = c2
	goto fH
fI:
	ji = aK
	goto fJ
fK:
	c6 = c4
	goto fL
fM:
	jj = aJ
	goto fN
fO:
	c7 = aK
	goto fP
fQ:
	aL = c6
	goto fR
fS:
	jk = c7
	goto fT
fU:
	jl = T
	goto fV
aZ:
	aM = c8
	goto a0
a1:
	jm = aM
	goto a2
a3:
	U = c8
	goto a4
a5:
	jn = t
	goto a6
a7:
	jo = aM
	goto a8
a9:
	jp = U
	goto ba
r:
	gt = 8
	gu = ak + gt
	if gu != e {
		d6 = ak
		d7 = gu
		d9 = d8 + gt
		eb = gs
		gm = d6
		ak = d7
		d8 = d9
		ea = eb
		goto bb
	}
	goto e
be:
	if w == 0 {
		aN = b
		e = h
		aO = Z
		aP = W
		goto f
	}
	goto a
	goto a
}
func Fn2719(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var q, f, d, N, aJ, dL, dM, U, bP, aK, dN, dO, aL, aM, bQ, dP int32
	var l, dQ, V, dR, dS, W, aN, aO, aP, dT, dU, aQ, dV, dW, c, dX int32
	var dY, dZ, d0, u, v, bR, bS, bT, bU, d1, d2, bV, bW, d3, bX, d4 int32
	var X, bY, aR, bZ, b0, b1, b2, b3, d5, b4, aS, b5, d6, b6, b7, d7 int32
	var Y, d8, b8, d9, b9, ca, cb, ea, eb, A, cc, cd, ce, cf, cg, ec int32
	var ch, ed, J, ci, cj, ck, Z, aa, ee, ef, ab, aT, cl, cm, eg, eh int32
	var ei, aU, ej, O, cn, co, ek, el, cp, cq, P, aV, em, cr, en, eo int32
	var ep, eq, er, B, es, cs, et, ac, eu, ev, ad, aW, aX, aY, ew, ex int32
	var aZ, ey, ez, n, ae, eA, eB, eC, eD, eE, eF, ct, af, eG, eH, ag int32
	var a0, a1, a2, eI, eJ, a3, eK, eL, r, eM, eN, eO, eP, eQ, eR, C int32
	var eS, cu, cv, eT, cw, cx, eU, eV, cy, w, eW, D, eX, eY, cz, a4 int32
	var eZ, a5, ah, cA, e0, cB, e1, ai, e2, e3, aj, a6, a7, a8, e4, e5 int32
	var a9, e6, e7, s, ak, e8, e9, fa, fb, fc, cC, e, cD, cE, fd, cF int32
	var cG, fe, cH, ff, fg, cI, fh, fi, al, x, fj, fk, cJ, cK, fl, fm int32
	var fn, fo, fp, am, fq, fr, an, ba, bb, bc, fs, ft, bd, fu, fv, t int32
	var fw, fx, fy, fz, cL, fA, cM, cN, fB, fC, fD, fE, fF, y, ao, fG int32
	var fH, ap, be, bf, bg, fI, fJ, bh, fK, fL, h, bi, fM, cO, fN, fO int32
	var bj, fP, cP, cQ, fQ, fR, fS, fT, K, cR, cS, cT, aq, ar, fU, fV int32
	var as, bk, cU, cV, fW, fX, fY, bl, fZ, Q, cW, cX, f0, f1, cY, cZ int32
	var R, bm, f2, c0, f3, f4, f5, f6, f7, E, f8, c1, f9, at, ga, gb int32
	var au, bn, bo, bp, gc, gd, bq, ge, gf, o, av, gg, gh, gi, gj, gk int32
	var gl, c2, aw, gm, gn, ax, br, bs, bt, gp, gq, bu, gr, gs, gt, L int32
	var c3, c4, c5, ay, az, gu, gv, aA, bv, c6, c7, gw, gx, gy, bw, gz int32
	var S, c8, c9, gA, gB, da, db, T, bx, gC, dc, gD, gE, gF, gG, gH int32
	var F, gI, dd, gJ, aB, gK, gL, aC, by, bz, bA, gM, gN, bB, gO, gP int32
	var j, aD, gQ, gR, gS, gT, gU, de, df, gV, dg, dh, di, gW, dj, gX int32
	var gY, dk, gZ, g0, dl, g1, g2, aE, z, g3, g4, dm, dn, g5, g6, g7 int32
	var g8, g9, aF, ha, hb, aG, bC, bD, bE, hc, hd, bF, he, hf, k, hg int32
	var hh, hi, aH, hj, hk, aI, bG, bH, bI, hl, hm, bJ, hn, ho, i, bK int32
	var hp, do, hq, hr, bL, hs, dp, dq, ht, hu, hv, dr, hw, ds, p, hx int32
	var hy, hz, G, H, I, hA, hB, dt, du, hC, dv, dw, hD, dx, hE, hF int32
	var dy, dz, hG, dA, bM, dB, dC, dD, dE, hH, hI, hJ, dF, hK, g, bN int32
	var hL int32
	var bO, dG, hM, hN, dH, hO, dI, hP, hQ, hR, hS, dJ, hT, hU, dK, hV int64
	var hW, hX, hY int64
	q = l1
	f = m.G0
	d = f + -64
	m.G0 = d
	N = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aJ = *(*int32)(unsafe.Add(a, uint32(N)+100))
	if aJ == 0 {
		goto ad
	}
	dM = *(*int32)(unsafe.Add(a, uint32(aJ)+104))
	*(*int32)(unsafe.Add(a, uint32(aJ)+104)) = dM + 1
	U = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(U)+92))
	aK = *(*int32)(unsafe.Add(a, uint32(N)+100))
	if aK == 0 {
		aL = U
		aM = bP
		goto s
	}
	dN = *(*int32)(unsafe.Add(a, uint32(aK)+104))
	dO = *(*int32)(unsafe.Add(a, uint32(aK)+108))
	if uint32(dO) <= uint32(dN) {
		bQ = U
		goto ae
	}
	aL = U
	aM = bP
s:
	if uint32(aM) < uint32(d) {
		goto af
	}
	bQ = aL
ae:
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ)+72)) = uint8(dP)
	g = 0
b:
	bN = *(*int32)(unsafe.Add(a, uint32(N)+100))
	if bN != 0 {
		goto ag
	}
ah:
	m.G0 = d - -64
	m.StepsLeft = b
	return g
af:
	l = l0 + 628
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bO = int64(*(*uint32)(unsafe.Add(a, uint32(l+dQ<<5))))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	dR = *(*int32)(unsafe.Add(a, uint32(V)+32))
	if uint32(dR) <= 31 {
		goto ai
	}
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if W == 0 {
		goto t
	}
	aN = *(*int32)(unsafe.Add(a, uint32(W)+4))
	aO = (0-aN)&7 + aN
	aP = aO + 32
	dT = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if base.B2i32(uint32(dT) < uint32(aP))|base.B2i32(uint32(aP) < uint32(aN)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = aP
	if aO != 0 {
		c = aO
		goto u
	}
t:
	m.StepsLeft = b - 1
	dU = Fn2611(m, V, 32)
	a = m.M
	b = m.StepsLeft
	aQ = dU
aj:
	if aQ != 0 {
		c = aQ
		goto u
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	dW = 1
	*(*uint8)(unsafe.Add(a, uint32(dV)+73)) = uint8(dW)
	g = 0
	goto b
ad:
	dL = *(*int32)(unsafe.Add(a, uint32(N)+92))
	aL = N
	aM = dL
	goto s
u:
	dX = 1027
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(dX)
	dG = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = dG
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = dG
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	dZ = dY & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(dZ)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bO<<32 | bO + 4294967296
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+55)) = uint8(d0)
	*(*uint8)(unsafe.Add(a, uint32(d)+54)) = uint8(q)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	u = l0 + 624
	v = l0 + 948
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bR != 0 {
		goto al
	}
	bU = 0
	m.StepsLeft = b - 1
	d1 = Fn3324(m, v, f+-17, bU)
	a = m.M
	b = m.StepsLeft
	if d1 == bU {
		goto a
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bV = 1
	bW = d2 + bV
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bW
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bX = (d3 - bV) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = bX
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	X = bW
	bY = d4
	aR = bX
am:
	switch bY&255 - 9 {
	case 0:
		goto an
	default:
	case 5:
		bM = X
		dB = aR
		goto v
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eR = *(*int32)(unsafe.Add(a, uint32(l+(eQ<<5+32)&96)))
	m.StepsLeft = b - 1
	C = Fn2701(m, l0, l2, 1, f+-10, c, f+-24, f+-16)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(d)+40))
	switch eS {
	case 0:
		goto ao
	case 1:
		goto ap
	case 2:
		goto aq
	default:
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	if uint32(dr) <= 125 {
		goto ar
	}
	ds = 8573029
as:
	*(*int32)(unsafe.Add(a, uint32(d))) = ds
	m.StepsLeft = b - 1
	Fn2623(m, l0, eR, 258, d)
	a = m.M
	b = m.StepsLeft
	g = 0
	goto b
ai:
	m.StepsLeft = b - 1
	dS = Fn2612(m, V, 32)
	a = m.M
	b = m.StepsLeft
	aQ = dS
	goto aj
at:
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hY = int64(*(*uint32)(unsafe.Add(a, uint32(l+hK<<5)+4)))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(hY)
	g = c
	goto b
w:
	g = 0
	goto b
x:
	if dF&255 == 14 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn11116(m, l0, 195, 192, base.I32_wrap_i64(bO), 1040)
	a = m.M
	b = m.StepsLeft
	goto w
au:
	m.StepsLeft = b - 1
	hI = Fn3324(m, v, f+-8, 2)
	a = m.M
	b = m.StepsLeft
	if hI == 0 {
		goto w
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	dF = hJ
	goto x
a:
	g = 0
	goto b
av:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 277, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
al:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(u+(bS+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(bT)
	X = bR
	bY = bT
	aR = bS
	goto am
aw:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	if hH != 9 {
		goto ak
	}
	goto av
v:
	if bM == 0 {
		goto au
	}
	dC = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bM - dC
	dD = (dB + dC) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dD
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(u+dD<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(dE)
	dF = dE
	goto x
y:
	hB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hB + 1
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dt != 0 {
		goto ax
	}
	dw = f + -8
	m.StepsLeft = b - 1
	hD = Fn3324(m, v, dw, 2)
	a = m.M
	b = m.StepsLeft
	if hD == 0 {
		goto a
	}
	dx = dw
ay:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if hE == 3 {
		goto aw
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dy = 1
	dz = hF + dy
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dz
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dA = (hG - dy) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dA
	bM = dz
	dB = dA
	goto v
an:
	if X != 0 {
		goto az
	}
	b2 = f + -8
	b3 = 0
	m.StepsLeft = b - 1
	d5 = Fn3324(m, v, b2, b3)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if d5 == b3 {
		Y = b4
		goto z
	}
	aS = b4
	b5 = b2
aA:
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	if d6 == 9 {
		Y = aS
		goto z
	}
	b6 = 1
	b7 = aS + b6
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b7
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (d7 - b6) & 3
	Y = b7
z:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hM = int64(*(*uint32)(unsafe.Add(a, uint32(l+d8<<5))))
	if Y != 0 {
		goto aB
	}
	cb = 0
	m.StepsLeft = b - 1
	ea = Fn3324(m, v, f+-24, cb)
	a = m.M
	b = m.StepsLeft
	if ea == cb {
		goto a
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	A = eb
aC:
	cc = 28
	cd = 255
	if base.B2i32(uint32((A-cc)&cd) < uint32(cc))|base.B2i32(uint32((A-73)&cd) < 6) != 0 {
		goto g
	}
	ce = 255
	cf = A & ce
	if base.B2i32(cf == 17)|base.B2i32(uint32((A-56)&ce) < 16) != 0 {
		goto g
	}
	switch cf - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto g
	default:
	}
	if uint32((A-25)&255) < 3 {
		goto g
	}
	cg = A & 255
	if uint32(cg) <= 125 {
		goto aD
	}
	ch = 8573029
aE:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ch
	m.StepsLeft = b - 1
	Fn11114(m, l0, 258, f+-32, 1)
	a = m.M
	b = m.StepsLeft
	g = 0
	goto b
az:
	bZ = 1
	b0 = X - bZ
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b0
	b1 = (aR + bZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = b1
	aS = b0
	b5 = u + b1<<5
	goto aA
aB:
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = Y - b8
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b9 = (d9 + b8) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = b9
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(u+b9<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(ca)
	A = ca
	goto aC
g:
	ed = m.G0
	J = ed - 32
	m.G0 = J
	ci = l0 + 624
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ck = cj << 5
	Z = ci + ck
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if uint32((aa-17)&255) <= 1 {
		goto aF
	}
	m.StepsLeft = b - 1
	el = Fn3364(m, aa&255)
	a = m.M
	b = m.StepsLeft
	cp = aa
	cq = ck
	P = el
aG:
	aV = *(*int32)(unsafe.Add(a, uint32(l0+cq+628)))
	em = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cr = *(*int32)(unsafe.Add(a, uint32(em)+8))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+5)))
	if en&1 == 0 {
		goto aH
	}
aI:
	if P == 536871040 {
		goto aJ
	}
	if P != 536870925 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 8432773
	m.StepsLeft = b - 1
	ep = Fn2688(m, l0, aV, 171, J)
	a = m.M
	b = m.StepsLeft
	if ep == 0 {
		goto l
	}
	B = 536870925
m:
	m.G0 = J + 32
	if B == 0 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hN = *(*int64)(unsafe.Add(a, uint32(l+es<<5)))
	if B == 536870925 {
		goto aK
	}
aL:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eu = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	if uint32(eu) <= 23 {
		goto aM
	}
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if ad == 0 {
		goto B
	}
	aW = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	aX = (0-aW)&7 + aW
	aY = aX + 24
	ew = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if base.B2i32(uint32(ew) < uint32(aY))|base.B2i32(uint32(aY) < uint32(aW)) != 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = aY
	if aX != 0 {
		n = aX
		goto C
	}
B:
	m.StepsLeft = b - 1
	ex = Fn2611(m, ac, 24)
	a = m.M
	b = m.StepsLeft
	aZ = ex
aN:
	if aZ != 0 {
		n = aZ
		goto C
	}
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ez = 1
	*(*uint8)(unsafe.Add(a, uint32(ey)+73)) = uint8(ez)
	g = 0
	goto b
aD:
	ec = *(*int32)(unsafe.Add(a, uint32(cg<<2)+uint32(_consts[17])))
	ch = ec
	goto aE
aO:
	m.StepsLeft = b - 1
	Fn10874(m, aT, cm)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aF:
	ee = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	ab = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if ab&-268435456 == 268435456 {
		goto aP
	}
	aU = ab & -268238848
	if aU != 537001984 {
		goto aQ
	}
	O = 2
h:
	if O != ef-ee {
		goto aR
	}
	cn = aa
aS:
	co = cj << 5
	ek = *(*int32)(unsafe.Add(a, uint32(ci+co)+16))
	cp = cn
	cq = co
	P = ek
	goto aG
aP:
	aT = ab & 268435455
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+276))
	if uint32(cm) <= uint32(aT) {
		goto aO
	}
	eg = *(*int32)(unsafe.Add(a, uint32(cl)+272))
	eh = *(*int32)(unsafe.Add(a, uint32(eg+aT<<2)))
	ei = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	O = ei
	goto h
aT:
	O = 3
	goto h
aQ:
	if aU == 536936448 {
		O = 1
		goto h
	}
	if aU != 536870912 {
		goto aT
	}
	ej = *(*int32)(unsafe.Add(a, uint32(ab&65535*12)+uint32(_consts[18])))
	O = ej
	goto h
aR:
	cn = 126
	goto aS
l:
	B = 0
	goto m
aJ:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 8482065
	m.StepsLeft = b - 1
	er = Fn2688(m, l0, aV, 171, J+16)
	a = m.M
	b = m.StepsLeft
	if er != 0 {
		B = 536871040
		goto m
	}
	goto l
A:
	m.StepsLeft = b - 1
	eq = Fn2679(m, l0, P, aV, l2, cp&255)
	a = m.M
	b = m.StepsLeft
	if eq == 0 {
		goto l
	}
	B = P
	goto m
aH:
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(cr)+33)))
	if eo&64 == 0 {
		goto A
	}
	goto aI
aK:
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	et = *(*int32)(unsafe.Add(a, uint32(cs)+168))
	*(*int32)(unsafe.Add(a, uint32(cs)+168)) = et + 1
	goto aL
C:
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = B
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = ae
	eA = 1030
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(eA)
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = hN
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	eC = eB & 248
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(eC)
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dH = *(*int64)(unsafe.Add(a, uint32(l+eD<<5)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = dH
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = dH
	m.StepsLeft = b - 1
	eE = Fn2682(m, l0, B, q, f+-40, ae)
	a = m.M
	b = m.StepsLeft
	if eE == ae {
		goto a
	}
	eF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eF | 2
	ct = *(*int32)(unsafe.Add(a, uint32(n)+8))
	af = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eG = *(*int32)(unsafe.Add(a, uint32(af)+32))
	if uint32(eG) <= 19 {
		goto aU
	}
	ag = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if ag == 0 {
		goto D
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	a1 = (0-a0)&7 + a0
	a2 = a1 + 20
	eI = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if base.B2i32(uint32(eI) < uint32(a2))|base.B2i32(uint32(a2) < uint32(a0)) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = a2
	if a1 != 0 {
		r = a1
		goto E
	}
D:
	m.StepsLeft = b - 1
	eJ = Fn2611(m, af, 20)
	a = m.M
	b = m.StepsLeft
	a3 = eJ
aV:
	if a3 != 0 {
		r = a3
		goto E
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(eK)+73)) = uint8(eL)
	g = 0
	goto b
aM:
	m.StepsLeft = b - 1
	ev = Fn2612(m, ac, 24)
	a = m.M
	b = m.StepsLeft
	aZ = ev
	goto aN
E:
	eM = 1097
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(eM)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = 0
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	eO = eN & 248
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(eO)
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = base.I64_extend_i32_u(ct)<<32 | hM
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ct
	eP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(eP))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = r + 12
	goto y
aU:
	m.StepsLeft = b - 1
	eH = Fn2612(m, af, 20)
	a = m.M
	b = m.StepsLeft
	a3 = eH
	goto aV
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = H
	hA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(hA))) = G
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I
	goto y
F:
	hx = 1006
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(hx)
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = o
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	hz = hy & 248
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(hz)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = base.I64_extend_i32_u(c2)<<32 | hT
	G = p
	H = c2
	I = p + 12
	goto c
aq:
	gt = m.G0
	L = gt - 32
	m.G0 = L
	c3 = l0 + 624
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	c5 = c4 << 5
	ay = c3 + c5
	az = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	if uint32((az-17)&255) <= 1 {
		goto aW
	}
	m.StepsLeft = b - 1
	gB = Fn3364(m, az&255)
	a = m.M
	b = m.StepsLeft
	da = az
	db = c5
	T = gB
aX:
	bx = *(*int32)(unsafe.Add(a, uint32(l0+db+628)))
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dc = *(*int32)(unsafe.Add(a, uint32(gC)+8))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(dc)+5)))
	if gD&1 == 0 {
		goto aY
	}
aZ:
	if T == 536871040 {
		goto a0
	}
	if T != 536870925 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 8432773
	m.StepsLeft = b - 1
	gF = Fn2688(m, l0, bx, 171, L)
	a = m.M
	b = m.StepsLeft
	if gF == 0 {
		goto n
	}
	F = 536870925
o:
	m.G0 = L + 32
	if F == 0 {
		goto a
	}
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hU = *(*int64)(unsafe.Add(a, uint32(l+gI<<5)))
	if F == 536870925 {
		goto a1
	}
a2:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	gK = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	if uint32(gK) <= 23 {
		goto a3
	}
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if aC == 0 {
		goto H
	}
	by = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bz = (0-by)&7 + by
	bA = bz + 24
	gM = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	if base.B2i32(uint32(gM) < uint32(bA))|base.B2i32(uint32(bA) < uint32(by)) != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = bA
	if bz != 0 {
		j = bz
		goto I
	}
H:
	m.StepsLeft = b - 1
	gN = Fn2611(m, aB, 24)
	a = m.M
	b = m.StepsLeft
	bB = gN
a4:
	if bB != 0 {
		j = bB
		goto I
	}
	gO = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	gP = 1
	*(*uint8)(unsafe.Add(a, uint32(gO)+73)) = uint8(gP)
	g = 0
	goto b
ap:
	fT = m.G0
	K = fT - 32
	m.G0 = K
	cR = l0 + 624
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cT = cS << 5
	aq = cR + cT
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	if uint32((ar-17)&255) <= 1 {
		goto a5
	}
	m.StepsLeft = b - 1
	f1 = Fn3364(m, ar&255)
	a = m.M
	b = m.StepsLeft
	cY = ar
	cZ = cT
	R = f1
a6:
	bm = *(*int32)(unsafe.Add(a, uint32(l0+cZ+628)))
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	c0 = *(*int32)(unsafe.Add(a, uint32(f2)+8))
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+5)))
	if f3&1 == 0 {
		goto a7
	}
a8:
	if R == 536871040 {
		goto a9
	}
	if R != 536870925 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = 8432773
	m.StepsLeft = b - 1
	f5 = Fn2688(m, l0, bm, 171, K)
	a = m.M
	b = m.StepsLeft
	if f5 == 0 {
		goto p
	}
	E = 536870925
q:
	m.G0 = K + 32
	if E == 0 {
		goto a
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hS = *(*int64)(unsafe.Add(a, uint32(l+f8<<5)))
	if E == 536870925 {
		goto ba
	}
bb:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ga = *(*int32)(unsafe.Add(a, uint32(at)+32))
	if uint32(ga) <= 23 {
		goto bc
	}
	au = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if au == 0 {
		goto K
	}
	bn = *(*int32)(unsafe.Add(a, uint32(au)+4))
	bo = (0-bn)&7 + bn
	bp = bo + 24
	gc = *(*int32)(unsafe.Add(a, uint32(au)+8))
	if base.B2i32(uint32(gc) < uint32(bp))|base.B2i32(uint32(bp) < uint32(bn)) != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(au)+4)) = bp
	if bo != 0 {
		o = bo
		goto L
	}
K:
	m.StepsLeft = b - 1
	gd = Fn2611(m, at, 24)
	a = m.M
	b = m.StepsLeft
	bq = gd
bd:
	if bq != 0 {
		o = bq
		goto L
	}
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	gf = 1
	*(*uint8)(unsafe.Add(a, uint32(ge)+73)) = uint8(gf)
	g = 0
	goto b
ao:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cu != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	eU = Fn3324(m, v, f+-17, 1)
	a = m.M
	b = m.StepsLeft
	if eU == 0 {
		goto a
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	cy = eV
bf:
	w = cy & 255
	eW = m.G0
	D = eW - 32
	m.G0 = D
	switch w - 11 {
	case 0:
		goto bg
	default:
	case 2:
		goto bh
	}
	cz = 28
	a4 = 255
	if base.B2i32(uint32((w-cz)&a4) < uint32(cz))|base.B2i32(uint32((w-73)&a4) < 6)|(base.B2i32(w == 17)|base.B2i32(uint32((w-56)&a4) < 16)) != 0 {
		goto r
	}
	switch w - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto r
	default:
	}
	if uint32((w-25)&255) < 3 {
		goto r
	}
	m.StepsLeft = b - 1
	eZ = Fn3366(m, w)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = eZ
	m.StepsLeft = b - 1
	Fn2644(m, l0, 258, D+16)
	a = m.M
	b = m.StepsLeft
	e = 0
d:
	m.G0 = D + 32
	if e == 0 {
		goto a
	}
	cD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cD != 0 {
		goto bi
	}
	cG = f + -8
	m.StepsLeft = b - 1
	fe = Fn3324(m, v, cG, 1)
	a = m.M
	b = m.StepsLeft
	if fe == 0 {
		goto a
	}
	cH = cG
bj:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if ff == 110 {
		goto bk
	}
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fz + cL
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (fA - cL) & 3
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if cM != 1099 {
		goto bl
	}
	fD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if fD != 0 {
		y = e
		goto i
	}
M:
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	fF = fE | 2
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(fF)
	y = e
i:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	fG = *(*int32)(unsafe.Add(a, uint32(ao)+32))
	if uint32(fG) <= 27 {
		goto bm
	}
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if ap == 0 {
		goto N
	}
	be = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	bf = (0-be)&7 + be
	bg = bf + 28
	fI = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if base.B2i32(uint32(fI) < uint32(bg))|base.B2i32(uint32(bg) < uint32(be)) != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = bg
	if bf != 0 {
		h = bf
		goto O
	}
N:
	m.StepsLeft = b - 1
	fJ = Fn2611(m, ao, 28)
	a = m.M
	b = m.StepsLeft
	bh = fJ
bn:
	if bh != 0 {
		h = bh
		goto O
	}
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fL = 1
	*(*uint8)(unsafe.Add(a, uint32(fK)+73)) = uint8(fL)
	g = 0
	goto b
be:
	cv = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cu - cv
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cw = (eT + cv) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cw
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(u+cw<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cx)
	cy = cx
	goto bf
bh:
	m.StepsLeft = b - 1
	eY = Fn2719(m, l0, q, l2)
	a = m.M
	b = m.StepsLeft
	e = eY
	goto d
bg:
	m.StepsLeft = b - 1
	eX = Fn2718(m, l0, q, l2)
	a = m.M
	b = m.StepsLeft
	e = eX
	goto d
r:
	a5 = 0
	m.StepsLeft = b - 1
	ah = Fn2681(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if ah == a5 {
		e = a5
		goto d
	}
	cA = l0 + 628
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hO = *(*int64)(unsafe.Add(a, uint32(cA+e0<<5)))
	if ah == 536870925 {
		goto bo
	}
bp:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	e2 = *(*int32)(unsafe.Add(a, uint32(ai)+32))
	if uint32(e2) <= 23 {
		goto bq
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aj == 0 {
		goto P
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	a7 = (0-a6)&7 + a6
	a8 = a7 + 24
	e4 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if base.B2i32(uint32(e4) < uint32(a8))|base.B2i32(uint32(a8) < uint32(a6)) != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = a8
	if a7 != 0 {
		s = a7
		goto Q
	}
P:
	m.StepsLeft = b - 1
	e5 = Fn2611(m, ai, 24)
	a = m.M
	b = m.StepsLeft
	a9 = e5
br:
	if a9 != 0 {
		s = a9
		goto Q
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	e7 = 1
	*(*uint8)(unsafe.Add(a, uint32(e6)+73)) = uint8(e7)
	e = a5
	goto d
bo:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e1 = *(*int32)(unsafe.Add(a, uint32(cB)+168))
	*(*int32)(unsafe.Add(a, uint32(cB)+168)) = e1 + 1
	goto bp
Q:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+20)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ah
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = ak
	e8 = 1030
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(e8)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = hO
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	fa = e9 & 248
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(fa)
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dI = *(*int64)(unsafe.Add(a, uint32(cA+fb<<5)))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = dI
	m.StepsLeft = b - 1
	fc = Fn2682(m, l0, ah, q, D+8, ak)
	a = m.M
	b = m.StepsLeft
	if fc != 0 {
		goto bs
	}
	cC = ak
bt:
	e = cC
	goto d
bq:
	m.StepsLeft = b - 1
	e3 = Fn2612(m, ai, 24)
	a = m.M
	b = m.StepsLeft
	a9 = e3
	goto br
bs:
	cC = s
	goto bt
bi:
	cE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cD - cE
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cF = (fd + cE) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cF
	cH = u + cF<<5
	goto bj
bk:
	if q == 1 {
		goto bu
	}
bv:
	al = 0
	m.StepsLeft = b - 1
	x = Fn2650(m, l0, al, l2, 1, al, al)
	a = m.M
	b = m.StepsLeft
	if x == al {
		goto a
	}
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if fj != 1030 {
		goto e
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if fk&1 != 0 {
		goto e
	}
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if cJ != 1099 {
		goto bw
	}
	fn = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if fn != 0 {
		goto e
	}
R:
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	fp = fo | 2
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(fp)
e:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	fq = *(*int32)(unsafe.Add(a, uint32(am)+32))
	if uint32(fq) <= 23 {
		goto bx
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if an == 0 {
		goto S
	}
	ba = *(*int32)(unsafe.Add(a, uint32(an)+4))
	bb = (0-ba)&7 + ba
	bc = bb + 24
	fs = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if base.B2i32(uint32(fs) < uint32(bc))|base.B2i32(uint32(bc) < uint32(ba)) != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bc
	if bb != 0 {
		t = bb
		goto T
	}
S:
	m.StepsLeft = b - 1
	ft = Fn2611(m, am, 24)
	a = m.M
	b = m.StepsLeft
	bd = ft
by:
	if bd != 0 {
		t = bd
		goto T
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fv = 1
	*(*uint8)(unsafe.Add(a, uint32(fu)+73)) = uint8(fv)
	g = 0
	goto b
bu:
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cI = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(cI)+88)))
	fi = fh | 8
	*(*uint16)(unsafe.Add(a, uint32(cI)+88)) = uint16(fi)
	goto bv
bw:
	if cJ != 1047 {
		goto e
	}
	cK = *(*int32)(unsafe.Add(a, uint32(x)+16))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(cK)+69)))
	if fl&24 != 0 {
		goto R
	}
	fm = *(*int32)(unsafe.Add(a, uint32(cK)+60))
	if fm == 0 {
		goto R
	}
	goto e
T:
	hP = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	hQ = int64(*(*uint32)(unsafe.Add(a, uint32(x)+8)))
	fw = 1148
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(fw)
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = x
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = 0
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	fy = fx & 248
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(fy)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = hP | hQ<<32
	y = t
	goto i
bx:
	m.StepsLeft = b - 1
	fr = Fn2612(m, am, 24)
	a = m.M
	b = m.StepsLeft
	bd = fr
	goto by
bl:
	if cM != 1047 {
		y = e
		goto i
	}
	cN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(cN)+69)))
	if fB&24 != 0 {
		goto M
	}
	fC = *(*int32)(unsafe.Add(a, uint32(cN)+60))
	if fC == 0 {
		goto M
	}
	y = e
	goto i
O:
	hR = int64(*(*uint32)(unsafe.Add(a, uint32(C)+4)))
	bi = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fM = 1005
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(fM)
	cO = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cO
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cO
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	fO = fN & 248
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(fO)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = hR | base.I64_extend_i32_u(bi)<<32
	bj = h + 12
	fP = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	cP = fP - 1023
	if 22 < uint32(cP) {
		goto U
	}
	cQ = int32(1) << (uint(cP) % 32)
	if cQ&7907328 != 0 {
		G = h
		H = bi
		I = bj
		goto c
	}
	if cQ&17 == 0 {
		goto U
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+28)))
	if fQ&2 == 0 {
		G = h
		H = bi
		I = bj
		goto c
	}
U:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fR | 2
	fS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	G = h
	H = fS
	I = bj
	goto c
bm:
	m.StepsLeft = b - 1
	fH = Fn2612(m, ao, 28)
	a = m.M
	b = m.StepsLeft
	bh = fH
	goto bn
bz:
	m.StepsLeft = b - 1
	Fn10874(m, bk, cV)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	fU = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	fV = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	as = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if as&-268435456 == 268435456 {
		goto bA
	}
	bl = as & -268238848
	if bl != 537001984 {
		goto bB
	}
	Q = 2
j:
	if Q != fV-fU {
		goto bC
	}
	cW = ar
bD:
	cX = cS << 5
	f0 = *(*int32)(unsafe.Add(a, uint32(cR+cX)+16))
	cY = cW
	cZ = cX
	R = f0
	goto a6
bA:
	bk = as & 268435455
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+276))
	if uint32(cV) <= uint32(bk) {
		goto bz
	}
	fW = *(*int32)(unsafe.Add(a, uint32(cU)+272))
	fX = *(*int32)(unsafe.Add(a, uint32(fW+bk<<2)))
	fY = *(*int32)(unsafe.Add(a, uint32(fX)+4))
	Q = fY
	goto j
bE:
	Q = 3
	goto j
bB:
	if bl == 536936448 {
		Q = 1
		goto j
	}
	if bl != 536870912 {
		goto bE
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(as&65535*12)+uint32(_consts[18])))
	Q = fZ
	goto j
bC:
	cW = 126
	goto bD
p:
	E = 0
	goto q
a9:
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = 8482065
	m.StepsLeft = b - 1
	f7 = Fn2688(m, l0, bm, 171, K+16)
	a = m.M
	b = m.StepsLeft
	if f7 != 0 {
		E = 536871040
		goto q
	}
	goto p
J:
	m.StepsLeft = b - 1
	f6 = Fn2679(m, l0, R, bm, l2, cY&255)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		goto p
	}
	E = R
	goto q
a7:
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(c0)+33)))
	if f4&64 == 0 {
		goto J
	}
	goto a8
ba:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	f9 = *(*int32)(unsafe.Add(a, uint32(c1)+168))
	*(*int32)(unsafe.Add(a, uint32(c1)+168)) = f9 + 1
	goto bb
L:
	av = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(av)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = E
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = av
	gg = 1030
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(gg)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = hS
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	gi = gh & 248
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(gi)
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dJ = *(*int64)(unsafe.Add(a, uint32(l+gj<<5)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = dJ
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = dJ
	m.StepsLeft = b - 1
	gk = Fn2682(m, l0, E, q, f+-56, av)
	a = m.M
	b = m.StepsLeft
	if gk == av {
		goto a
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gl | 2
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hT = int64(*(*uint32)(unsafe.Add(a, uint32(C)+4)))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	gm = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	if uint32(gm) <= 23 {
		goto bF
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if ax == 0 {
		goto V
	}
	br = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	bs = (0-br)&7 + br
	bt = bs + 24
	gp = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if base.B2i32(uint32(gp) < uint32(bt))|base.B2i32(uint32(bt) < uint32(br)) != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+4)) = bt
	if bs != 0 {
		p = bs
		goto F
	}
V:
	m.StepsLeft = b - 1
	gq = Fn2611(m, aw, 24)
	a = m.M
	b = m.StepsLeft
	bu = gq
bG:
	if bu != 0 {
		p = bu
		goto F
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	gs = 1
	*(*uint8)(unsafe.Add(a, uint32(gr)+73)) = uint8(gs)
	g = 0
	goto b
bc:
	m.StepsLeft = b - 1
	gb = Fn2612(m, at, 24)
	a = m.M
	b = m.StepsLeft
	bq = gb
	goto bd
bF:
	m.StepsLeft = b - 1
	gn = Fn2612(m, aw, 24)
	a = m.M
	b = m.StepsLeft
	bu = gn
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn10874(m, bv, c7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	gu = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	gv = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	if aA&-268435456 == 268435456 {
		goto bI
	}
	bw = aA & -268238848
	if bw != 537001984 {
		goto bJ
	}
	S = 2
k:
	if S != gv-gu {
		goto bK
	}
	c8 = az
bL:
	c9 = c4 << 5
	gA = *(*int32)(unsafe.Add(a, uint32(c3+c9)+16))
	da = c8
	db = c9
	T = gA
	goto aX
bI:
	bv = aA & 268435455
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)+276))
	if uint32(c7) <= uint32(bv) {
		goto bH
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c6)+272))
	gx = *(*int32)(unsafe.Add(a, uint32(gw+bv<<2)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+4))
	S = gy
	goto k
bM:
	S = 3
	goto k
bJ:
	if bw == 536936448 {
		S = 1
		goto k
	}
	if bw != 536870912 {
		goto bM
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aA&65535*12)+uint32(_consts[18])))
	S = gz
	goto k
bK:
	c8 = 126
	goto bL
n:
	F = 0
	goto o
a0:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 8482065
	m.StepsLeft = b - 1
	gH = Fn2688(m, l0, bx, 171, L+16)
	a = m.M
	b = m.StepsLeft
	if gH != 0 {
		F = 536871040
		goto o
	}
	goto n
G:
	m.StepsLeft = b - 1
	gG = Fn2679(m, l0, T, bx, l2, da&255)
	a = m.M
	b = m.StepsLeft
	if gG == 0 {
		goto n
	}
	F = T
	goto o
aY:
	gE = int32(*(*uint16)(unsafe.Add(a, uint32(dc)+33)))
	if gE&64 == 0 {
		goto G
	}
	goto aZ
a1:
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gJ = *(*int32)(unsafe.Add(a, uint32(dd)+168))
	*(*int32)(unsafe.Add(a, uint32(dd)+168)) = gJ + 1
	goto a2
I:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(aD)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aD
	gQ = 1030
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(gQ)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = hU
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	gS = gR & 248
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(gS)
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dK = *(*int64)(unsafe.Add(a, uint32(l+gT<<5)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = dK
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = dK
	m.StepsLeft = b - 1
	gU = Fn2682(m, l0, F, q, f+-48, aD)
	a = m.M
	b = m.StepsLeft
	if gU == aD {
		goto a
	}
	de = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if de != 0 {
		goto bN
	}
	dh = f + -8
	di = 0
	m.StepsLeft = b - 1
	gW = Fn3324(m, v, dh, di)
	a = m.M
	b = m.StepsLeft
	if gW == di {
		goto W
	}
	dj = dh
bO:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(dj))))
	if gX == 110 {
		goto W
	}
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gY + dk
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gZ - dk) & 3
W:
	if q == 1 {
		goto bP
	}
bQ:
	aE = 0
	m.StepsLeft = b - 1
	z = Fn2650(m, l0, aE, l2, 1, aE, aE)
	a = m.M
	b = m.StepsLeft
	if z == aE {
		goto a
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if g3 != 1030 {
		goto f
	}
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if g4&1 != 0 {
		goto f
	}
	dm = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if dm != 1099 {
		goto bR
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if g7 != 0 {
		goto f
	}
X:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+2)))
	g9 = g8 | 2
	*(*uint8)(unsafe.Add(a, uint32(z)+2)) = uint8(g9)
f:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ha = *(*int32)(unsafe.Add(a, uint32(aF)+32))
	if uint32(ha) <= 23 {
		goto bS
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG == 0 {
		goto Y
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	bD = (0-bC)&7 + bC
	bE = bD + 24
	hc = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if base.B2i32(uint32(hc) < uint32(bE))|base.B2i32(uint32(bE) < uint32(bC)) != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bE
	if bD != 0 {
		k = bD
		goto Z
	}
Y:
	m.StepsLeft = b - 1
	hd = Fn2611(m, aF, 24)
	a = m.M
	b = m.StepsLeft
	bF = hd
bT:
	if bF != 0 {
		k = bF
		goto Z
	}
	he = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hf = 1
	*(*uint8)(unsafe.Add(a, uint32(he)+73)) = uint8(hf)
	g = 0
	goto b
a3:
	m.StepsLeft = b - 1
	gL = Fn2612(m, aB, 24)
	a = m.M
	b = m.StepsLeft
	bB = gL
	goto a4
bN:
	df = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = de - df
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dg = (gV + df) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dg
	dj = u + dg<<5
	goto bO
bP:
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dl = *(*int32)(unsafe.Add(a, uint32(g0)+8))
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(dl)+88)))
	g2 = g1 | 8
	*(*uint16)(unsafe.Add(a, uint32(dl)+88)) = uint16(g2)
	goto bQ
bR:
	if dm != 1047 {
		goto f
	}
	dn = *(*int32)(unsafe.Add(a, uint32(z)+16))
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+69)))
	if g5&24 != 0 {
		goto X
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(dn)+60))
	if g6 == 0 {
		goto X
	}
	goto f
Z:
	hV = int64(*(*uint32)(unsafe.Add(a, uint32(j)+4)))
	hW = int64(*(*uint32)(unsafe.Add(a, uint32(z)+8)))
	hg = 1148
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(hg)
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	hi = hh & 248
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(hi)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = hV | hW<<32
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hj = *(*int32)(unsafe.Add(a, uint32(aH)+32))
	if uint32(hj) <= 27 {
		goto bU
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if aI == 0 {
		goto aa
	}
	bG = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	bH = (0-bG)&7 + bG
	bI = bH + 28
	hl = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if base.B2i32(uint32(hl) < uint32(bI))|base.B2i32(uint32(bI) < uint32(bG)) != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+4)) = bI
	if bH != 0 {
		i = bH
		goto ab
	}
aa:
	m.StepsLeft = b - 1
	hm = Fn2611(m, aH, 28)
	a = m.M
	b = m.StepsLeft
	bJ = hm
bV:
	if bJ != 0 {
		i = bJ
		goto ab
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	ho = 1
	*(*uint8)(unsafe.Add(a, uint32(hn)+73)) = uint8(ho)
	g = 0
	goto b
bS:
	m.StepsLeft = b - 1
	hb = Fn2612(m, aF, 24)
	a = m.M
	b = m.StepsLeft
	bF = hb
	goto bT
ab:
	hX = int64(*(*uint32)(unsafe.Add(a, uint32(C)+4)))
	bK = *(*int32)(unsafe.Add(a, uint32(k)+8))
	hp = 1005
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(hp)
	do = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = do
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = do
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	hr = hq & 248
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(hr)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = hX | base.I64_extend_i32_u(bK)<<32
	bL = i + 12
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	dp = hs - 1023
	if 22 < uint32(dp) {
		goto ac
	}
	dq = int32(1) << (uint(dp) % 32)
	if dq&7907328 != 0 {
		G = i
		H = bK
		I = bL
		goto c
	}
	if dq&17 == 0 {
		goto ac
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if ht&2 == 0 {
		G = i
		H = bK
		I = bL
		goto c
	}
ac:
	hu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hu | 2
	hv = *(*int32)(unsafe.Add(a, uint32(i)+8))
	G = i
	H = hv
	I = bL
	goto c
bU:
	m.StepsLeft = b - 1
	hk = Fn2612(m, aH, 28)
	a = m.M
	b = m.StepsLeft
	bJ = hk
	goto bV
ar:
	hw = *(*int32)(unsafe.Add(a, uint32(dr<<2)+uint32(_consts[17])))
	ds = hw
	goto as
ax:
	du = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dt - du
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dv = (hC + du) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dv
	dx = u + dv<<5
	goto ay
ag:
	hL = *(*int32)(unsafe.Add(a, uint32(bN)+104))
	*(*int32)(unsafe.Add(a, uint32(bN)+104)) = hL - 1
	goto ah
}
func Fn2884(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var r, f, d, P, aQ, eb, ec, Y, bZ, aR, ed, ee, aS, aT, b0, ef int32
	var n, eg, Z, eh, ei, aa, aU, aV, aW, ej, ek, aX, el, em, c, en int32
	var eo, ep, eq, v, w, b1, b2, b3, b4, er, es, b5, b6, et, b7, eu int32
	var ab, b8, aY, b9, ca, cb, cc, cd, ev, ce, aZ, cf, ew, cg, ch, ex int32
	var ac, ey, ci, ez, cj, ck, cl, eA, eB, B, cm, cn, co, cp, cq, eC int32
	var cr, eD, L, cs, ct, cu, ad, ae, eE, eF, af, a0, cv, cw, eG, eH int32
	var eI, a1, eJ, Q, cx, cy, eK, eL, cz, cA, R, a2, eM, cB, eN, eO int32
	var eP, eQ, eR, C, eS, cC, eT, ag, eU, eV, ah, a3, a4, a5, eW, eX int32
	var a6, eY, eZ, o, ai, e0, e1, e2, e3, e4, e5, cD, aj, e6, e7, ak int32
	var a7, a8, a9, e8, e9, ba, fa, fb, s, fc, fd, fe, ff, fg, fh, D int32
	var fi, cE, cF, fj, cG, cH, fk, fl, cI, x, fm, E, fn, fo, cJ, bb int32
	var fp, bc, al, cK, fq, cL, fr, am, fs, ft, an, bd, be, bf, fu, fv int32
	var bg, fw, fx, t, ao, fy, fz, fA, fB, fC, cM, e, cN, cO, fD, cP int32
	var cQ, fE, cR, fF, fG, cS, fH, fI, ap, y, fJ, fK, cT, cU, fL, fM int32
	var fN, fO, fP, aq, fQ, fR, ar, bh, bi, bj, fS, fT, bk, fU, fV, u int32
	var fW, fX, fY, fZ, cV, f0, cW, cX, f1, f2, f3, f4, f5, z, as, f6 int32
	var f7, at, bl, bm, bn, f8, f9, bo, ga, gb, h, bp, gc, cY, gd, ge int32
	var bq, gf, cZ, c0, gg, gh, gi, gj, N, c1, c2, c3, au, av, gk, gl int32
	var aw, br, c4, c5, gm, gn, gp, bs, gq, S, c6, c7, gr, gs, c8, c9 int32
	var T, bt, gt, da, gu, gv, gw, gx, gy, F, gz, db, gA, ax, gB, gC int32
	var ay, bu, bv, bw, gD, gE, bx, gF, gG, p, az, gH, gI, gJ, gK, gL int32
	var gM, dc, aA, gN, gO, aB, by, bz, bA, gP, gQ, bB, gR, gS, gT, O int32
	var dd, de, df, aC, aD, gU, gV, aE, bC, dg, dh, gW, gX, gY, bD, gZ int32
	var U, di, dj, g0, g1, dk, dl, V, bE, g2, dm, g3, g4, g5, g6, g7 int32
	var G, g8, dn, g9, aF, ha, hb, aG, bF, bG, bH, hc, hd, bI, he, hf int32
	var j, aH, hg, hh, hi, hj, hk, do, dp, hl, dq, dr, ds, hm, dt, hn int32
	var ho, du, hp, hq, dv, hr, hs, aI, A, ht, hu, dw, dx, hv, hw, hx int32
	var hy, hz, aJ, hA, hB, aK, bJ, bK, bL, hC, hD, bM, hE, hF, k, hG int32
	var hH, hI, aL, hJ, hK, aM, bN, bO, bP, hL, hM, bQ, hN, hO, i, bR int32
	var hP, dy, hQ, hR, bS, hS, dz, dA, hT, hU, hV, dB, hW, dC, q, hX int32
	var hY, hZ, H, I, J, h0, h1, dD, dE, h2, dF, dG, h3, dH, h4, h5 int32
	var dI, dJ, h6, dK, bT, dL, dM, dN, dO, h7, h8, h9, dP, dQ, W, K int32
	var l, ia, ib, dR, X, dS, ic, dT, id, ie, bU, dU, dV, dW, dX, dY int32
	var ig, ih, dZ, d0, aN, d1, d2, d3, ii, ij, ik, bV, d4, aO, aP, il int32
	var im, d5, in, bW, io, g, bX, ip int32
	var bY, d6, iq, ir, d7, is, d8, it, iu, iv, iw, d9, ix, iy, ea, iz int64
	var iA, iB, iC int64
	r = l1
	f = m.G0
	d = f + -64
	m.G0 = d
	P = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aQ = *(*int32)(unsafe.Add(a, uint32(P)+100))
	if aQ == 0 {
		goto af
	}
	ec = *(*int32)(unsafe.Add(a, uint32(aQ)+104))
	*(*int32)(unsafe.Add(a, uint32(aQ)+104)) = ec + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(Y)+92))
	aR = *(*int32)(unsafe.Add(a, uint32(P)+100))
	if aR == 0 {
		aS = Y
		aT = bZ
		goto s
	}
	ed = *(*int32)(unsafe.Add(a, uint32(aR)+104))
	ee = *(*int32)(unsafe.Add(a, uint32(aR)+108))
	if uint32(ee) <= uint32(ed) {
		b0 = Y
		goto ag
	}
	aS = Y
	aT = bZ
s:
	if uint32(aT) < uint32(d) {
		goto ah
	}
	b0 = aS
ag:
	ef = 1
	*(*uint8)(unsafe.Add(a, uint32(b0)+72)) = uint8(ef)
	g = 0
b:
	bX = *(*int32)(unsafe.Add(a, uint32(P)+100))
	if bX != 0 {
		goto ai
	}
aj:
	m.G0 = d - -64
	m.StepsLeft = b
	return g
ah:
	n = l0 + 628
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(n+eg<<5))))
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eh = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	if uint32(eh) <= 31 {
		goto ak
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aa == 0 {
		goto t
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	aV = (0-aU)&7 + aU
	aW = aV + 32
	ej = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if base.B2i32(uint32(ej) < uint32(aW))|base.B2i32(uint32(aW) < uint32(aU)) != 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = aW
	if aV != 0 {
		c = aV
		goto u
	}
t:
	m.StepsLeft = b - 1
	ek = Fn2611(m, Z, 32)
	a = m.M
	b = m.StepsLeft
	aX = ek
al:
	if aX != 0 {
		c = aX
		goto u
	}
	el = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	em = 1
	*(*uint8)(unsafe.Add(a, uint32(el)+73)) = uint8(em)
	g = 0
	goto b
af:
	eb = *(*int32)(unsafe.Add(a, uint32(P)+92))
	aS = P
	aT = eb
	goto s
u:
	en = 1027
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(en)
	d6 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = d6
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = d6
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	ep = eo & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(ep)
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bY<<32 | bY + 4294967296
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+55)) = uint8(eq)
	*(*uint8)(unsafe.Add(a, uint32(d)+54)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 0
	v = l0 + 624
	w = l0 + 948
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if b1 != 0 {
		goto an
	}
	b4 = 0
	m.StepsLeft = b - 1
	er = Fn3351(m, w, f+-17, b4)
	a = m.M
	b = m.StepsLeft
	if er == b4 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	b5 = 1
	b6 = es + b5
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b6
	et = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b7 = (et - b5) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = b7
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	ab = b6
	b8 = eu
	aY = b7
ao:
	switch b8&255 - 9 {
	case 0:
		goto ap
	default:
	case 5:
		bT = ab
		dL = aY
		goto v
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fh = *(*int32)(unsafe.Add(a, uint32(n+(fg<<5+32)&96)))
	m.StepsLeft = b - 1
	D = Fn2874(m, l0, l2, 1, f+-10, c, f+-24, f+-16)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto a
	}
	fi = *(*int32)(unsafe.Add(a, uint32(d)+40))
	switch fi {
	case 0:
		goto aq
	case 1:
		goto ar
	case 2:
		goto as
	default:
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	if uint32(dB) <= 125 {
		goto at
	}
	dC = 8573029
au:
	*(*int32)(unsafe.Add(a, uint32(d))) = dC
	m.StepsLeft = b - 1
	Fn2623(m, l0, fh, 258, d)
	a = m.M
	b = m.StepsLeft
	g = 0
	goto b
ak:
	m.StepsLeft = b - 1
	ei = Fn2612(m, Z, 32)
	a = m.M
	b = m.StepsLeft
	aX = ei
	goto al
av:
	io = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iC = int64(*(*uint32)(unsafe.Add(a, uint32(n+io<<5)+4)))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(iC)
	g = c
	goto b
w:
	g = 0
	goto b
x:
	if dP&255 == 14 {
		goto av
	}
	dQ = base.I32_wrap_i64(bY)
	W = m.G0
	K = W + -64
	m.G0 = K
	m.StepsLeft = b - 1
	l = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if l == 0 {
		goto aw
	}
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 1
	dR = l + 12
	*(*int32)(unsafe.Add(a, uint32(l))) = dR
	m.StepsLeft = b - 1
	X = Fn3273(m, l0+88, dQ)
	a = m.M
	b = m.StepsLeft
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(dS) <= uint32(X) {
		goto ax
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	dT = ic + X
	id = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ie = *(*int32)(unsafe.Add(a, uint32(id+X<<2)))
	bU = dQ - ie
	if X != 0 {
		goto ay
	}
	dX = 1073741823
	if uint32(bU-dX) < 3221225472 {
		aN = dX
		goto y
	}
	dY = 1073741823
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+52))
	dZ = ih + bU
	if uint32(dY) <= uint32(dZ) {
		goto az
	}
	d0 = dZ
aA:
	aN = d0
y:
	*(*int32)(unsafe.Add(a, uint32(K)+32)) = aN
	d1 = W + -11
	d2 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, d1, d2, W+-32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = dT
	d3 = W + -22
	m.StepsLeft = b - 1
	Fn2728(m, d3, d2, W+-48)
	a = m.M
	b = m.StepsLeft
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = d1
	*(*int32)(unsafe.Add(a, uint32(K))) = d3
	m.StepsLeft = b - 1
	ik = Fn1116(m, l, ij, ii, dT, aN, 192, K)
	a = m.M
	b = m.StepsLeft
	if ik != 0 {
		goto aB
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l)))
	d4 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if d4 != 0 {
		goto aC
	}
	bW = bV
aD:
	if bW != dR {
		goto aE
	}
aF:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = K - -64
	goto w
aG:
	m.StepsLeft = b - 1
	h8 = Fn3351(m, w, f+-8, 2)
	a = m.M
	b = m.StepsLeft
	if h8 == 0 {
		goto w
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+56)))
	dP = h9
	goto x
a:
	g = 0
	goto b
aH:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 277, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto a
an:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(v+(b2+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(b3)
	ab = b1
	b8 = b3
	aY = b2
	goto ao
aI:
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	if h7 != 9 {
		goto am
	}
	goto aH
v:
	if bT == 0 {
		goto aG
	}
	dM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bT - dM
	dN = (dL + dM) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dN
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(v+dN<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(dO)
	dP = dO
	goto x
A:
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h1 + 1
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dD != 0 {
		goto aJ
	}
	dG = f + -8
	m.StepsLeft = b - 1
	h3 = Fn3351(m, w, dG, 2)
	a = m.M
	b = m.StepsLeft
	if h3 == 0 {
		goto a
	}
	dH = dG
aK:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if h4 == 3 {
		goto aI
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dI = 1
	dJ = h5 + dI
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dJ
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dK = (h6 - dI) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dK
	bT = dJ
	dL = dK
	goto v
ap:
	if ab != 0 {
		goto aL
	}
	cc = f + -8
	cd = 0
	m.StepsLeft = b - 1
	ev = Fn3351(m, w, cc, cd)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ev == cd {
		ac = ce
		goto B
	}
	aZ = ce
	cf = cc
aM:
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if ew == 9 {
		ac = aZ
		goto B
	}
	cg = 1
	ch = aZ + cg
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ch
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ex - cg) & 3
	ac = ch
B:
	ey = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iq = int64(*(*uint32)(unsafe.Add(a, uint32(n+ey<<5))))
	if ac != 0 {
		goto aN
	}
	cl = 0
	m.StepsLeft = b - 1
	eA = Fn3351(m, w, f+-24, cl)
	a = m.M
	b = m.StepsLeft
	if eA == cl {
		goto a
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	B = eB
aO:
	cm = 28
	cn = 255
	if base.B2i32(uint32((B-cm)&cn) < uint32(cm))|base.B2i32(uint32((B-73)&cn) < 6) != 0 {
		goto g
	}
	co = 255
	cp = B & co
	if base.B2i32(cp == 17)|base.B2i32(uint32((B-56)&co) < 16) != 0 {
		goto g
	}
	switch cp - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto g
	default:
	}
	if uint32((B-25)&255) < 3 {
		goto g
	}
	cq = B & 255
	if uint32(cq) <= 125 {
		goto aP
	}
	cr = 8573029
aQ:
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cr
	m.StepsLeft = b - 1
	Fn11114(m, l0, 258, f+-32, 1)
	a = m.M
	b = m.StepsLeft
	g = 0
	goto b
aL:
	b9 = 1
	ca = ab - b9
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ca
	cb = (aY + b9) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cb
	aZ = ca
	cf = v + cb<<5
	goto aM
aN:
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ac - ci
	ez = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cj = (ez + ci) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cj
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(v+cj<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(ck)
	B = ck
	goto aO
g:
	eD = m.G0
	L = eD - 32
	m.G0 = L
	cs = l0 + 624
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cu = ct << 5
	ad = cs + cu
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if uint32((ae-17)&255) <= 1 {
		goto aR
	}
	m.StepsLeft = b - 1
	eL = Fn3364(m, ae&255)
	a = m.M
	b = m.StepsLeft
	cz = ae
	cA = cu
	R = eL
aS:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0+cA+628)))
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cB = *(*int32)(unsafe.Add(a, uint32(eM)+8))
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cB)+5)))
	if eN&1 == 0 {
		goto aT
	}
aU:
	if R == 536871040 {
		goto aV
	}
	if R != 536870925 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 8432773
	m.StepsLeft = b - 1
	eP = Fn2688(m, l0, a2, 171, L)
	a = m.M
	b = m.StepsLeft
	if eP == 0 {
		goto l
	}
	C = 536870925
m:
	m.G0 = L + 32
	if C == 0 {
		goto a
	}
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ir = *(*int64)(unsafe.Add(a, uint32(n+eS<<5)))
	if C == 536870925 {
		goto aW
	}
aX:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	eU = *(*int32)(unsafe.Add(a, uint32(ag)+32))
	if uint32(eU) <= 23 {
		goto aY
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if ah == 0 {
		goto D
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	a4 = (0-a3)&7 + a3
	a5 = a4 + 24
	eW = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if base.B2i32(uint32(eW) < uint32(a5))|base.B2i32(uint32(a5) < uint32(a3)) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = a5
	if a4 != 0 {
		o = a4
		goto E
	}
D:
	m.StepsLeft = b - 1
	eX = Fn2611(m, ag, 24)
	a = m.M
	b = m.StepsLeft
	a6 = eX
aZ:
	if a6 != 0 {
		o = a6
		goto E
	}
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	eZ = 1
	*(*uint8)(unsafe.Add(a, uint32(eY)+73)) = uint8(eZ)
	g = 0
	goto b
aP:
	eC = *(*int32)(unsafe.Add(a, uint32(cq<<2)+uint32(_consts[17])))
	cr = eC
	goto aQ
a0:
	m.StepsLeft = b - 1
	Fn10874(m, a0, cw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	eE = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	eF = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	af = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if af&-268435456 == 268435456 {
		goto a1
	}
	a1 = af & -268238848
	if a1 != 537001984 {
		goto a2
	}
	Q = 2
h:
	if Q != eF-eE {
		goto a3
	}
	cx = ae
a4:
	cy = ct << 5
	eK = *(*int32)(unsafe.Add(a, uint32(cs+cy)+16))
	cz = cx
	cA = cy
	R = eK
	goto aS
a1:
	a0 = af & 268435455
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)+276))
	if uint32(cw) <= uint32(a0) {
		goto a0
	}
	eG = *(*int32)(unsafe.Add(a, uint32(cv)+272))
	eH = *(*int32)(unsafe.Add(a, uint32(eG+a0<<2)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	Q = eI
	goto h
a5:
	Q = 3
	goto h
a2:
	if a1 == 536936448 {
		Q = 1
		goto h
	}
	if a1 != 536870912 {
		goto a5
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(af&65535*12)+uint32(_consts[18])))
	Q = eJ
	goto h
a3:
	cx = 126
	goto a4
l:
	C = 0
	goto m
aV:
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = 8482065
	m.StepsLeft = b - 1
	eR = Fn2688(m, l0, a2, 171, L+16)
	a = m.M
	b = m.StepsLeft
	if eR != 0 {
		C = 536871040
		goto m
	}
	goto l
C:
	m.StepsLeft = b - 1
	eQ = Fn2679(m, l0, R, a2, l2, cz&255)
	a = m.M
	b = m.StepsLeft
	if eQ == 0 {
		goto l
	}
	C = R
	goto m
aT:
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(cB)+33)))
	if eO&64 == 0 {
		goto C
	}
	goto aU
aW:
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eT = *(*int32)(unsafe.Add(a, uint32(cC)+168))
	*(*int32)(unsafe.Add(a, uint32(cC)+168)) = eT + 1
	goto aX
E:
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = C
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ai
	e0 = 1030
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(e0)
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = ir
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	e2 = e1 & 248
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(e2)
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d7 = *(*int64)(unsafe.Add(a, uint32(n+e3<<5)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = d7
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = d7
	m.StepsLeft = b - 1
	e4 = Fn2867(m, l0, C, r, f+-40, ai)
	a = m.M
	b = m.StepsLeft
	if e4 == ai {
		goto a
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = e5 | 2
	cD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	e6 = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	if uint32(e6) <= 19 {
		goto a6
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ak == 0 {
		goto F
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	a8 = (0-a7)&7 + a7
	a9 = a8 + 20
	e8 = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if base.B2i32(uint32(e8) < uint32(a9))|base.B2i32(uint32(a9) < uint32(a7)) != 0 {
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = a9
	if a8 != 0 {
		s = a8
		goto G
	}
F:
	m.StepsLeft = b - 1
	e9 = Fn2611(m, aj, 20)
	a = m.M
	b = m.StepsLeft
	ba = e9
a7:
	if ba != 0 {
		s = ba
		goto G
	}
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fb = 1
	*(*uint8)(unsafe.Add(a, uint32(fa)+73)) = uint8(fb)
	g = 0
	goto b
aY:
	m.StepsLeft = b - 1
	eV = Fn2612(m, ag, 24)
	a = m.M
	b = m.StepsLeft
	a6 = eV
	goto aZ
G:
	fc = 1097
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(fc)
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = 0
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	fe = fd & 248
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(fe)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = base.I64_extend_i32_u(cD)<<32 | iq
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cD
	ff = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(ff))) = s
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s + 12
	goto A
a6:
	m.StepsLeft = b - 1
	e7 = Fn2612(m, aj, 20)
	a = m.M
	b = m.StepsLeft
	ba = e7
	goto a7
c:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	h0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(h0))) = H
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = J
	goto A
H:
	hX = 1006
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(hX)
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	hZ = hY & 248
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(hZ)
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = base.I64_extend_i32_u(dc)<<32 | ix
	H = q
	I = dc
	J = q + 12
	goto c
as:
	gT = m.G0
	O = gT - 32
	m.G0 = O
	dd = l0 + 624
	de = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	df = de << 5
	aC = dd + df
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	if uint32((aD-17)&255) <= 1 {
		goto a8
	}
	m.StepsLeft = b - 1
	g1 = Fn3364(m, aD&255)
	a = m.M
	b = m.StepsLeft
	dk = aD
	dl = df
	V = g1
a9:
	bE = *(*int32)(unsafe.Add(a, uint32(l0+dl+628)))
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dm = *(*int32)(unsafe.Add(a, uint32(g2)+8))
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(dm)+5)))
	if g3&1 == 0 {
		goto ba
	}
bb:
	if V == 536871040 {
		goto bc
	}
	if V != 536870925 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(O))) = 8432773
	m.StepsLeft = b - 1
	g5 = Fn2688(m, l0, bE, 171, O)
	a = m.M
	b = m.StepsLeft
	if g5 == 0 {
		goto n
	}
	G = 536870925
o:
	m.G0 = O + 32
	if G == 0 {
		goto a
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iy = *(*int64)(unsafe.Add(a, uint32(n+g8<<5)))
	if G == 536870925 {
		goto bd
	}
be:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	ha = *(*int32)(unsafe.Add(a, uint32(aF)+32))
	if uint32(ha) <= 23 {
		goto bf
	}
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if aG == 0 {
		goto J
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	bG = (0-bF)&7 + bF
	bH = bG + 24
	hc = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if base.B2i32(uint32(hc) < uint32(bH))|base.B2i32(uint32(bH) < uint32(bF)) != 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = bH
	if bG != 0 {
		j = bG
		goto K
	}
J:
	m.StepsLeft = b - 1
	hd = Fn2611(m, aF, 24)
	a = m.M
	b = m.StepsLeft
	bI = hd
bg:
	if bI != 0 {
		j = bI
		goto K
	}
	he = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hf = 1
	*(*uint8)(unsafe.Add(a, uint32(he)+73)) = uint8(hf)
	g = 0
	goto b
ar:
	gj = m.G0
	N = gj - 32
	m.G0 = N
	c1 = l0 + 624
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	c3 = c2 << 5
	au = c1 + c3
	av = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if uint32((av-17)&255) <= 1 {
		goto bh
	}
	m.StepsLeft = b - 1
	gs = Fn3364(m, av&255)
	a = m.M
	b = m.StepsLeft
	c8 = av
	c9 = c3
	T = gs
bi:
	bt = *(*int32)(unsafe.Add(a, uint32(l0+c9+628)))
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	da = *(*int32)(unsafe.Add(a, uint32(gt)+8))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(da)+5)))
	if gu&1 == 0 {
		goto bj
	}
bk:
	if T == 536871040 {
		goto bl
	}
	if T != 536870925 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(N))) = 8432773
	m.StepsLeft = b - 1
	gw = Fn2688(m, l0, bt, 171, N)
	a = m.M
	b = m.StepsLeft
	if gw == 0 {
		goto p
	}
	F = 536870925
q:
	m.G0 = N + 32
	if F == 0 {
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	iw = *(*int64)(unsafe.Add(a, uint32(n+gz<<5)))
	if F == 536870925 {
		goto bm
	}
bn:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	gB = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	if uint32(gB) <= 23 {
		goto bo
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ay == 0 {
		goto M
	}
	bu = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bv = (0-bu)&7 + bu
	bw = bv + 24
	gD = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if base.B2i32(uint32(gD) < uint32(bw))|base.B2i32(uint32(bw) < uint32(bu)) != 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bw
	if bv != 0 {
		p = bv
		goto N
	}
M:
	m.StepsLeft = b - 1
	gE = Fn2611(m, ax, 24)
	a = m.M
	b = m.StepsLeft
	bx = gE
bp:
	if bx != 0 {
		p = bx
		goto N
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	gG = 1
	*(*uint8)(unsafe.Add(a, uint32(gF)+73)) = uint8(gG)
	g = 0
	goto b
aq:
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cE != 0 {
		goto bq
	}
	m.StepsLeft = b - 1
	fk = Fn3351(m, w, f+-17, 1)
	a = m.M
	b = m.StepsLeft
	if fk == 0 {
		goto a
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+47)))
	cI = fl
br:
	x = cI & 255
	fm = m.G0
	E = fm - 32
	m.G0 = E
	switch x - 11 {
	case 0:
		goto bs
	default:
	case 2:
		goto bt
	}
	cJ = 28
	bb = 255
	if base.B2i32(uint32((x-cJ)&bb) < uint32(cJ))|base.B2i32(uint32((x-73)&bb) < 6)|(base.B2i32(x == 17)|base.B2i32(uint32((x-56)&bb) < 16)) != 0 {
		goto r
	}
	switch x - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto r
	default:
	}
	if uint32((x-25)&255) < 3 {
		goto r
	}
	m.StepsLeft = b - 1
	fp = Fn3366(m, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = fp
	m.StepsLeft = b - 1
	Fn2644(m, l0, 258, E+16)
	a = m.M
	b = m.StepsLeft
	e = 0
d:
	m.G0 = E + 32
	if e == 0 {
		goto a
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cN != 0 {
		goto bu
	}
	cQ = f + -8
	m.StepsLeft = b - 1
	fE = Fn3351(m, w, cQ, 1)
	a = m.M
	b = m.StepsLeft
	if fE == 0 {
		goto a
	}
	cR = cQ
bv:
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if fF == 110 {
		goto bw
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cV = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fZ + cV
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (f0 - cV) & 3
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if cW != 1099 {
		goto bx
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f3 != 0 {
		z = e
		goto i
	}
O:
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	f5 = f4 | 2
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(f5)
	z = e
i:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	f6 = *(*int32)(unsafe.Add(a, uint32(as)+32))
	if uint32(f6) <= 27 {
		goto by
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto P
	}
	bl = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bm = (0-bl)&7 + bl
	bn = bm + 28
	f8 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if base.B2i32(uint32(f8) < uint32(bn))|base.B2i32(uint32(bn) < uint32(bl)) != 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = bn
	if bm != 0 {
		h = bm
		goto Q
	}
P:
	m.StepsLeft = b - 1
	f9 = Fn2611(m, as, 28)
	a = m.M
	b = m.StepsLeft
	bo = f9
bz:
	if bo != 0 {
		h = bo
		goto Q
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	gb = 1
	*(*uint8)(unsafe.Add(a, uint32(ga)+73)) = uint8(gb)
	g = 0
	goto b
bq:
	cF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cE - cF
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cG = (fj + cF) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cG
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(v+cG<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+47)) = uint8(cH)
	cI = cH
	goto br
bt:
	m.StepsLeft = b - 1
	fo = Fn2884(m, l0, r, l2)
	a = m.M
	b = m.StepsLeft
	e = fo
	goto d
bs:
	m.StepsLeft = b - 1
	fn = Fn2883(m, l0, r, l2)
	a = m.M
	b = m.StepsLeft
	e = fn
	goto d
r:
	bc = 0
	m.StepsLeft = b - 1
	al = Fn2681(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if al == bc {
		e = bc
		goto d
	}
	cK = l0 + 628
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	is = *(*int64)(unsafe.Add(a, uint32(cK+fq<<5)))
	if al == 536870925 {
		goto bA
	}
bB:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	fs = *(*int32)(unsafe.Add(a, uint32(am)+32))
	if uint32(fs) <= 23 {
		goto bC
	}
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if an == 0 {
		goto R
	}
	bd = *(*int32)(unsafe.Add(a, uint32(an)+4))
	be = (0-bd)&7 + bd
	bf = be + 24
	fu = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if base.B2i32(uint32(fu) < uint32(bf))|base.B2i32(uint32(bf) < uint32(bd)) != 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = bf
	if be != 0 {
		t = be
		goto S
	}
R:
	m.StepsLeft = b - 1
	fv = Fn2611(m, am, 24)
	a = m.M
	b = m.StepsLeft
	bg = fv
bD:
	if bg != 0 {
		t = bg
		goto S
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fx = 1
	*(*uint8)(unsafe.Add(a, uint32(fw)+73)) = uint8(fx)
	e = bc
	goto d
bA:
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fr = *(*int32)(unsafe.Add(a, uint32(cL)+168))
	*(*int32)(unsafe.Add(a, uint32(cL)+168)) = fr + 1
	goto bB
S:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = al
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ao
	fy = 1030
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(fy)
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = is
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	fA = fz & 248
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(fA)
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d8 = *(*int64)(unsafe.Add(a, uint32(cK+fB<<5)))
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = d8
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = d8
	m.StepsLeft = b - 1
	fC = Fn2867(m, l0, al, r, E+8, ao)
	a = m.M
	b = m.StepsLeft
	if fC != 0 {
		goto bE
	}
	cM = ao
bF:
	e = cM
	goto d
bC:
	m.StepsLeft = b - 1
	ft = Fn2612(m, am, 24)
	a = m.M
	b = m.StepsLeft
	bg = ft
	goto bD
bE:
	cM = t
	goto bF
bu:
	cO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cN - cO
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cP = (fD + cO) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cP
	cR = v + cP<<5
	goto bv
bw:
	if r == 1 {
		goto bG
	}
bH:
	ap = 0
	m.StepsLeft = b - 1
	y = Fn2839(m, l0, ap, l2, 1, ap, ap)
	a = m.M
	b = m.StepsLeft
	if y == ap {
		goto a
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if fJ != 1030 {
		goto e
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if fK&1 != 0 {
		goto e
	}
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if cT != 1099 {
		goto bI
	}
	fN = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if fN != 0 {
		goto e
	}
T:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	fP = fO | 2
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(fP)
e:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	fQ = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	if uint32(fQ) <= 23 {
		goto bJ
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if ar == 0 {
		goto U
	}
	bh = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bi = (0-bh)&7 + bh
	bj = bi + 24
	fS = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if base.B2i32(uint32(fS) < uint32(bj))|base.B2i32(uint32(bj) < uint32(bh)) != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bj
	if bi != 0 {
		u = bi
		goto V
	}
U:
	m.StepsLeft = b - 1
	fT = Fn2611(m, aq, 24)
	a = m.M
	b = m.StepsLeft
	bk = fT
bK:
	if bk != 0 {
		u = bk
		goto V
	}
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	fV = 1
	*(*uint8)(unsafe.Add(a, uint32(fU)+73)) = uint8(fV)
	g = 0
	goto b
bG:
	fG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cS = *(*int32)(unsafe.Add(a, uint32(fG)+8))
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(cS)+88)))
	fI = fH | 8
	*(*uint16)(unsafe.Add(a, uint32(cS)+88)) = uint16(fI)
	goto bH
bI:
	if cT != 1047 {
		goto e
	}
	cU = *(*int32)(unsafe.Add(a, uint32(y)+16))
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(cU)+69)))
	if fL&24 != 0 {
		goto T
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cU)+60))
	if fM == 0 {
		goto T
	}
	goto e
V:
	it = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	iu = int64(*(*uint32)(unsafe.Add(a, uint32(y)+8)))
	fW = 1148
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(fW)
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	fY = fX & 248
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(fY)
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = it | iu<<32
	z = u
	goto i
bJ:
	m.StepsLeft = b - 1
	fR = Fn2612(m, aq, 24)
	a = m.M
	b = m.StepsLeft
	bk = fR
	goto bK
bx:
	if cW != 1047 {
		z = e
		goto i
	}
	cX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+69)))
	if f1&24 != 0 {
		goto O
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(cX)+60))
	if f2 == 0 {
		goto O
	}
	z = e
	goto i
Q:
	iv = int64(*(*uint32)(unsafe.Add(a, uint32(D)+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(z)+8))
	gc = 1005
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(gc)
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = cY
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = cY
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+2)))
	ge = gd & 248
	*(*uint8)(unsafe.Add(a, uint32(h)+2)) = uint8(ge)
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = iv | base.I64_extend_i32_u(bp)<<32
	bq = h + 12
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	cZ = gf - 1023
	if 22 < uint32(cZ) {
		goto W
	}
	c0 = int32(1) << (uint(cZ) % 32)
	if c0&7907328 != 0 {
		H = h
		I = bp
		J = bq
		goto c
	}
	if c0&17 == 0 {
		goto W
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(z)+28)))
	if gg&2 == 0 {
		H = h
		I = bp
		J = bq
		goto c
	}
W:
	gh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gh | 2
	gi = *(*int32)(unsafe.Add(a, uint32(h)+8))
	H = h
	I = gi
	J = bq
	goto c
by:
	m.StepsLeft = b - 1
	f7 = Fn2612(m, as, 28)
	a = m.M
	b = m.StepsLeft
	bo = f7
	goto bz
bL:
	m.StepsLeft = b - 1
	Fn10874(m, br, c5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	gk = *(*int32)(unsafe.Add(a, uint32(au)+4))
	gl = *(*int32)(unsafe.Add(a, uint32(au)+8))
	aw = *(*int32)(unsafe.Add(a, uint32(au)+16))
	if aw&-268435456 == 268435456 {
		goto bM
	}
	bs = aw & -268238848
	if bs != 537001984 {
		goto bN
	}
	S = 2
j:
	if S != gl-gk {
		goto bO
	}
	c6 = av
bP:
	c7 = c2 << 5
	gr = *(*int32)(unsafe.Add(a, uint32(c1+c7)+16))
	c8 = c6
	c9 = c7
	T = gr
	goto bi
bM:
	br = aw & 268435455
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)+276))
	if uint32(c5) <= uint32(br) {
		goto bL
	}
	gm = *(*int32)(unsafe.Add(a, uint32(c4)+272))
	gn = *(*int32)(unsafe.Add(a, uint32(gm+br<<2)))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	S = gp
	goto j
bQ:
	S = 3
	goto j
bN:
	if bs == 536936448 {
		S = 1
		goto j
	}
	if bs != 536870912 {
		goto bQ
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aw&65535*12)+uint32(_consts[18])))
	S = gq
	goto j
bO:
	c6 = 126
	goto bP
p:
	F = 0
	goto q
bl:
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 8482065
	m.StepsLeft = b - 1
	gy = Fn2688(m, l0, bt, 171, N+16)
	a = m.M
	b = m.StepsLeft
	if gy != 0 {
		F = 536871040
		goto q
	}
	goto p
L:
	m.StepsLeft = b - 1
	gx = Fn2679(m, l0, T, bt, l2, c8&255)
	a = m.M
	b = m.StepsLeft
	if gx == 0 {
		goto p
	}
	F = T
	goto q
bj:
	gv = int32(*(*uint16)(unsafe.Add(a, uint32(da)+33)))
	if gv&64 == 0 {
		goto L
	}
	goto bk
bm:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(db)+168))
	*(*int32)(unsafe.Add(a, uint32(db)+168)) = gA + 1
	goto bn
N:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = F
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = az
	gH = 1030
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(gH)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = iw
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	gJ = gI & 248
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(gJ)
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d9 = *(*int64)(unsafe.Add(a, uint32(n+gK<<5)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = d9
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = d9
	m.StepsLeft = b - 1
	gL = Fn2867(m, l0, F, r, f+-56, az)
	a = m.M
	b = m.StepsLeft
	if gL == az {
		goto a
	}
	gM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gM | 2
	dc = *(*int32)(unsafe.Add(a, uint32(p)+8))
	ix = int64(*(*uint32)(unsafe.Add(a, uint32(D)+4)))
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	gN = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	if uint32(gN) <= 23 {
		goto bR
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB == 0 {
		goto X
	}
	by = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	bz = (0-by)&7 + by
	bA = bz + 24
	gP = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if base.B2i32(uint32(gP) < uint32(bA))|base.B2i32(uint32(bA) < uint32(by)) != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = bA
	if bz != 0 {
		q = bz
		goto H
	}
X:
	m.StepsLeft = b - 1
	gQ = Fn2611(m, aA, 24)
	a = m.M
	b = m.StepsLeft
	bB = gQ
bS:
	if bB != 0 {
		q = bB
		goto H
	}
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	gS = 1
	*(*uint8)(unsafe.Add(a, uint32(gR)+73)) = uint8(gS)
	g = 0
	goto b
bo:
	m.StepsLeft = b - 1
	gC = Fn2612(m, ax, 24)
	a = m.M
	b = m.StepsLeft
	bx = gC
	goto bp
bR:
	m.StepsLeft = b - 1
	gO = Fn2612(m, aA, 24)
	a = m.M
	b = m.StepsLeft
	bB = gO
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn10874(m, bC, dh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	gU = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	gV = *(*int32)(unsafe.Add(a, uint32(aC)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	if aE&-268435456 == 268435456 {
		goto bU
	}
	bD = aE & -268238848
	if bD != 537001984 {
		goto bV
	}
	U = 2
k:
	if U != gV-gU {
		goto bW
	}
	di = aD
bX:
	dj = de << 5
	g0 = *(*int32)(unsafe.Add(a, uint32(dd+dj)+16))
	dk = di
	dl = dj
	V = g0
	goto a9
bU:
	bC = aE & 268435455
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)+276))
	if uint32(dh) <= uint32(bC) {
		goto bT
	}
	gW = *(*int32)(unsafe.Add(a, uint32(dg)+272))
	gX = *(*int32)(unsafe.Add(a, uint32(gW+bC<<2)))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+4))
	U = gY
	goto k
bY:
	U = 3
	goto k
bV:
	if bD == 536936448 {
		U = 1
		goto k
	}
	if bD != 536870912 {
		goto bY
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(aE&65535*12)+uint32(_consts[18])))
	U = gZ
	goto k
bW:
	di = 126
	goto bX
n:
	G = 0
	goto o
bc:
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 8482065
	m.StepsLeft = b - 1
	g7 = Fn2688(m, l0, bE, 171, O+16)
	a = m.M
	b = m.StepsLeft
	if g7 != 0 {
		G = 536871040
		goto o
	}
	goto n
I:
	m.StepsLeft = b - 1
	g6 = Fn2679(m, l0, V, bE, l2, dk&255)
	a = m.M
	b = m.StepsLeft
	if g6 == 0 {
		goto n
	}
	G = V
	goto o
ba:
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(dm)+33)))
	if g4&64 == 0 {
		goto I
	}
	goto bb
bd:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g9 = *(*int32)(unsafe.Add(a, uint32(dn)+168))
	*(*int32)(unsafe.Add(a, uint32(dn)+168)) = g9 + 1
	goto be
K:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+20)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = aH
	hg = 1030
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(hg)
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = iy
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	hi = hh & 248
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(hi)
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ea = *(*int64)(unsafe.Add(a, uint32(n+hj<<5)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ea
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = ea
	m.StepsLeft = b - 1
	hk = Fn2867(m, l0, G, r, f+-48, aH)
	a = m.M
	b = m.StepsLeft
	if hk == aH {
		goto a
	}
	do = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if do != 0 {
		goto bZ
	}
	dr = f + -8
	ds = 0
	m.StepsLeft = b - 1
	hm = Fn3351(m, w, dr, ds)
	a = m.M
	b = m.StepsLeft
	if hm == ds {
		goto Y
	}
	dt = dr
b0:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(dt))))
	if hn == 110 {
		goto Y
	}
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	du = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ho + du
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hp - du) & 3
Y:
	if r == 1 {
		goto b1
	}
b2:
	aI = 0
	m.StepsLeft = b - 1
	A = Fn2839(m, l0, aI, l2, 1, aI, aI)
	a = m.M
	b = m.StepsLeft
	if A == aI {
		goto a
	}
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if ht != 1030 {
		goto f
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	if hu&1 != 0 {
		goto f
	}
	dw = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if dw != 1099 {
		goto b3
	}
	hx = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if hx != 0 {
		goto f
	}
Z:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	hz = hy | 2
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(hz)
f:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hA = *(*int32)(unsafe.Add(a, uint32(aJ)+32))
	if uint32(hA) <= 23 {
		goto b4
	}
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if aK == 0 {
		goto aa
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	bK = (0-bJ)&7 + bJ
	bL = bK + 24
	hC = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	if base.B2i32(uint32(hC) < uint32(bL))|base.B2i32(uint32(bL) < uint32(bJ)) != 0 {
		goto aa
	}
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bL
	if bK != 0 {
		k = bK
		goto ab
	}
aa:
	m.StepsLeft = b - 1
	hD = Fn2611(m, aJ, 24)
	a = m.M
	b = m.StepsLeft
	bM = hD
b5:
	if bM != 0 {
		k = bM
		goto ab
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hF = 1
	*(*uint8)(unsafe.Add(a, uint32(hE)+73)) = uint8(hF)
	g = 0
	goto b
bf:
	m.StepsLeft = b - 1
	hb = Fn2612(m, aF, 24)
	a = m.M
	b = m.StepsLeft
	bI = hb
	goto bg
bZ:
	dp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = do - dp
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dq = (hl + dp) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dq
	dt = v + dq<<5
	goto b0
b1:
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dv = *(*int32)(unsafe.Add(a, uint32(hq)+8))
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(dv)+88)))
	hs = hr | 8
	*(*uint16)(unsafe.Add(a, uint32(dv)+88)) = uint16(hs)
	goto b2
b3:
	if dw != 1047 {
		goto f
	}
	dx = *(*int32)(unsafe.Add(a, uint32(A)+16))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+69)))
	if hv&24 != 0 {
		goto Z
	}
	hw = *(*int32)(unsafe.Add(a, uint32(dx)+60))
	if hw == 0 {
		goto Z
	}
	goto f
ab:
	iz = int64(*(*uint32)(unsafe.Add(a, uint32(j)+4)))
	iA = int64(*(*uint32)(unsafe.Add(a, uint32(A)+8)))
	hG = 1148
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(hG)
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	hI = hH & 248
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(hI)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = iz | iA<<32
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hJ = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	if uint32(hJ) <= 27 {
		goto b6
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if aM == 0 {
		goto ac
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bO = (0-bN)&7 + bN
	bP = bO + 28
	hL = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if base.B2i32(uint32(hL) < uint32(bP))|base.B2i32(uint32(bP) < uint32(bN)) != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = bP
	if bO != 0 {
		i = bO
		goto ad
	}
ac:
	m.StepsLeft = b - 1
	hM = Fn2611(m, aL, 28)
	a = m.M
	b = m.StepsLeft
	bQ = hM
b7:
	if bQ != 0 {
		i = bQ
		goto ad
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hO = 1
	*(*uint8)(unsafe.Add(a, uint32(hN)+73)) = uint8(hO)
	g = 0
	goto b
b4:
	m.StepsLeft = b - 1
	hB = Fn2612(m, aJ, 24)
	a = m.M
	b = m.StepsLeft
	bM = hB
	goto b5
ad:
	iB = int64(*(*uint32)(unsafe.Add(a, uint32(D)+4)))
	bR = *(*int32)(unsafe.Add(a, uint32(k)+8))
	hP = 1005
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(hP)
	dy = 0
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = dy
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = k
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = D
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dy
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	hR = hQ & 248
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(hR)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = iB | base.I64_extend_i32_u(bR)<<32
	bS = i + 12
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	dz = hS - 1023
	if 22 < uint32(dz) {
		goto ae
	}
	dA = int32(1) << (uint(dz) % 32)
	if dA&7907328 != 0 {
		H = i
		I = bR
		J = bS
		goto c
	}
	if dA&17 == 0 {
		goto ae
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(k)+28)))
	if hT&2 == 0 {
		H = i
		I = bR
		J = bS
		goto c
	}
ae:
	hU = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = hU | 2
	hV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	H = i
	I = hV
	J = bS
	goto c
b6:
	m.StepsLeft = b - 1
	hK = Fn2612(m, aL, 28)
	a = m.M
	b = m.StepsLeft
	bQ = hK
	goto b7
at:
	hW = *(*int32)(unsafe.Add(a, uint32(dB<<2)+uint32(_consts[17])))
	dC = hW
	goto au
aJ:
	dE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dD - dE
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dF = (h2 + dE) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dF
	dH = v + dF<<5
	goto aK
ax:
	m.StepsLeft = b - 1
	Fn10874(m, X, dS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ib = 1
	*(*uint8)(unsafe.Add(a, uint32(ia)+73)) = uint8(ib)
	goto z
ay:
	dU = 1073741823
	dV = bU + 1
	if uint32(dU) <= uint32(dV) {
		goto b8
	}
	dW = dV
b9:
	aN = dW
	goto y
b8:
	dW = dU
	goto b9
az:
	d0 = dY
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn2729(m, l0, l, 195)
	a = m.M
	b = m.StepsLeft
	goto z
aC:
	aO = bV
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = 0
	if aP != 0 {
		goto cb
	}
cc:
	d5 = aO + 4
	if uint32(d5) < uint32(bV+d4<<2) {
		aO = d5
		goto ca
	}
	in = *(*int32)(unsafe.Add(a, uint32(l)))
	bW = in
	goto aD
cb:
	il = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+28)))
	if il&1 != 0 {
		goto cd
	}
ce:
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
	goto cc
cd:
	im = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.StepsLeft = b - 1
	Fn1062(m, im)
	a = m.M
	b = m.StepsLeft
	goto ce
aE:
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
	goto aF
ai:
	ip = *(*int32)(unsafe.Add(a, uint32(bX)+104))
	*(*int32)(unsafe.Add(a, uint32(bX)+104)) = ip - 1
	goto aj
}
func Fn3281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var u, fL, d, fM, h, fN, fO, ar, i, fP, cE, as, at, cF, au, av int32
	var cG, cH, cI, fQ, fR, fS, aw, cJ, cK, cL, v, ax, cM, G, cN, cO int32
	var cP, j, fT, ay, H, az, aA, cQ, cR, cS, aB, cT, cU, aC, cV, cW int32
	var aD, aE, I, cX, aF, aG, aH, cY, cZ, c0, c1, e, k, c2, aI, c3 int32
	var aJ, c4, c5, aK, fU, fV, c6, aL, aM, c7, aN, c8, c9, fW, g, aO int32
	var aP, aQ, aR, da, db, aS, fX, dc, J, aT, aU, fY, aV, w, x, dd int32
	var fZ, f0, f1, de, df, aW, aX, dg, aY, dh, di, dj, aZ, dk, dl, dm int32
	var a0, dn, a1, a2, do, f2, f3, f4, dp, dq, f5, f6, dr, ds, a3, dt int32
	var du, f7, dv, dw, a4, a5, dx, a6, dy, dz, dA, a7, dB, dC, dD, a8 int32
	var dE, a9, ba, dF, f8, l, n, f, f9, dG, dH, c, K, dI, bb, y int32
	var o, bc, bd, be, ga, dJ, dK, gb, dL, gc, gd, ge, bf, gf, bg, dM int32
	var dN, dO, dP, dQ, dR, dS, z, bh, dT, L, dU, dV, dW, p, gg, bi int32
	var N, bj, bk, dX, dY, dZ, bl, d0, d1, bm, d2, d3, bn, bo, O, d4 int32
	var bp, bq, d5, d6, d7, d8, br, bs, gh, gi, bt, gj, d9, ea, bu, P int32
	var gk, Q, eb, bv, bw, ec, ed, ee, ef, bx, by, eg, eh, R, ei, bz int32
	var gl, A, bA, ej, bB, bC, S, T, ek, bD, gm, bE, q, gn, el, gp int32
	var gq, bF, bG, gr, gs, gt, gu, gv, gw, gx, gy, U, bH, gz, bI, bJ int32
	var em, V, W, gA, gB, en, eo, bK, bL, gC, gD, gE, gF, gG, gH, gI int32
	var gJ, X, bM, gK, gL, ep, bN, bO, Y, Z, gM, gN, bP, eq, er, gO int32
	var es, et, eu, bQ, B, gP, bR, gQ, ev, bS, ew, ex, ey, ez, bT, C int32
	var bU, eA, aa, eB, eC, eD, r, gR, bV, ab, bW, bX, eE, eF, eG, bY int32
	var eH, eI, bZ, eJ, eK, b0, b1, ac, eL, b2, b3, eM, eN, eO, eP, b4 int32
	var gS, b5, gT, eQ, eR, eS, eT, eU, b6, ad, eV, eW, eX, b7, eY, eZ int32
	var e0, b8, gU, e1, D, e2, E, b9, e3, ae, e4, e5, e6, s, gV, ca int32
	var af, cb, cc, e7, e8, e9, cd, fa, fb, ce, fc, fd, cf, cg, ag, fe int32
	var ch, ci, cj, ck, ff, fg, gW, fh, gX, ah, gY, cl, gZ, fi, fj, cm int32
	var fk, g0, fl, fm, fn, fo, ai, cn, fp, g1, co, fq, cp, cq, fr, fs int32
	var ft, fu, F, cr, fv, aj, fw, fx, fy, t, g2, cs, ak, ct, cu, fz int32
	var fA, fB, cv, fC, fD, cw, fE, fF, cx, cy, al, fG, cz, cA, cB, fH int32
	var fI, am, fJ, g3, an, g4 int32
	var fK, g5, g6, g7, cC, cD, g8, g9, ao, ap, ha, aq int64
	_, _, _, _, _ = fT, gg, gR, gV, g2
	u = 0
	fL = m.G0
	d = fL - 16
	m.G0 = d
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	h = fM + l1
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if h == fN {
		goto M
	}
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = h
	i = ar
N:
	if uint32(l4) <= 127 {
		goto O
	}
	if i == 0 {
		goto P
	}
	c = i
Q:
	K = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	dI = l2 - K
	bb = *(*int32)(unsafe.Add(a, uint32(l5)))
	y = int32(uint32(l4) >> 7)
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(o) <= uint32(y) {
		goto R
	}
	bc = l4&-128 + l3
	bd = bb + (bc - K)
	if l2 != bc {
		goto S
	}
	dK = bd
T:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+4))
	dL = gb + y*5
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+4)))
	gd = *(*int32)(unsafe.Add(a, uint32(dL)))
	fn = K
	fo = base.B2i32(gc == 1)
	ai = dI
	cn = dK + (bc - bd)
	fp = gd
U:
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	co = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	fq = base.B2i32(uint32(co) <= uint32(cn)) | base.B2i32(uint32(l2) < uint32(co))
	if fq != 0 {
		goto V
	}
	cp = co
W:
	cq = cp - fn
	fr = ai - cq
	if fo != 0 {
		cB = fr
		goto o
	}
	fs = 0
	if uint32(ai) <= uint32(cq) {
		cB = fs
		goto o
	}
	ft = *(*int32)(unsafe.Add(a, uint32(l5)))
	fu = ft + ai
	F = ft + cq
	cr = fs
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = 1
	aj = F + fv
	fw = cr + fv
	fx = int32(*(*int8)(unsafe.Add(a, uint32(F))))
	if 0 <= fx {
		goto Y
	}
	fy = 0
	t = fx & 255
	g2 = base.B2i32(t&224 == 192)
	if t&224 == 192 {
		goto Z
	}
	if t&240 == 224 {
		goto aa
	}
	if t&248 != 240 {
		goto a
	}
	cs = fy
	ak = 3
	ct = 65536
	cu = 7
p:
	if fu-aj < ak {
		goto a
	}
	fz = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	if -65 < fz {
		goto a
	}
	fA = cu & t
	fB = fA << 6
	cv = fB | fz&63
	if t&224 == 192 {
		goto ab
	}
	fC = int32(*(*int8)(unsafe.Add(a, uint32(F+2))))
	if -65 < fC {
		goto a
	}
	fD = cv << 6
	cw = fD | fC&63
	if cs != 0 {
		goto ac
	}
	fE = int32(*(*int8)(unsafe.Add(a, uint32(F+3))))
	if -65 < fE {
		goto a
	}
	fF = cw << 6
	cx = fF | fE&63
	cy = cw
	al = fF
q:
	if base.B2i32(cy&32736 == 864)|base.B2i32(1114111 < uint32(al))|base.B2i32(uint32(cx) < uint32(ct)) != 0 {
		goto a
	}
	if 65535 < uint32(al) {
		goto ad
	}
	fG = fw
ae:
	cz = fG
	cA = aj + ak
af:
	if uint32(cA) < uint32(fu) {
		F = cA
		cr = cz
		goto X
	}
	cB = cz
o:
	if fq != 0 {
		goto ag
	}
	fH = g1
ah:
	fI = cB + fH
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = fI
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = fr + cp
	am = fI
e:
	m.G0 = d + 16
	m.StepsLeft = b
	return am
M:
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	i = fO
	goto N
f:
	fJ = 0
	g3 = m.G0
	an = g3 - 16
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = fJ
	*(*int32)(unsafe.Add(a, uint32(an))) = fJ
	m.StepsLeft = b - 1
	g4 = Fn10873(m, 8584077, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = g4
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
O:
	fP = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	cE = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	as = l2 - cE
	at = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	cF = base.B2i32(uint32(l2) < uint32(at)) | base.B2i32(uint32(at) <= uint32(l3))
	if cF != 0 {
		goto ai
	}
	au = at
aj:
	av = au - cE
	cG = as - av
	cH = 0
	if i == cH {
		aw = cH
		goto r
	}
	cI = 0
	fQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if fQ == cI {
		aw = cI
		goto r
	}
	fR = *(*int32)(unsafe.Add(a, uint32(i)+4))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(fR)+4)))
	aw = base.B2i32(fS == 1)
r:
	if aw != 0 {
		aH = cG
		goto s
	}
	cJ = 0
	if uint32(as) <= uint32(av) {
		aH = cJ
		goto s
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l5)))
	cL = cK + as
	v = cK + av
	ax = cJ
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = 1
	G = v + cM
	cN = ax + cM
	cO = int32(*(*int8)(unsafe.Add(a, uint32(v))))
	if 0 <= cO {
		goto al
	}
	cP = 0
	j = cO & 255
	fT = base.B2i32(j&224 == 192)
	if j&224 == 192 {
		goto am
	}
	if j&240 == 224 {
		goto an
	}
	if j&248 != 240 {
		goto a
	}
	ay = cP
	H = 3
	az = 65536
	aA = 7
t:
	if cL-G < H {
		goto a
	}
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if -65 < cQ {
		goto a
	}
	cR = aA & j
	cS = cR << 6
	aB = cS | cQ&63
	if j&224 == 192 {
		goto ao
	}
	cT = int32(*(*int8)(unsafe.Add(a, uint32(v+2))))
	if -65 < cT {
		goto a
	}
	cU = aB << 6
	aC = cU | cT&63
	if ay != 0 {
		goto ap
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(v+3))))
	if -65 < cV {
		goto a
	}
	cW = aC << 6
	aD = cW | cV&63
	aE = aC
	I = cW
u:
	if base.B2i32(aE&32736 == 864)|base.B2i32(1114111 < uint32(I))|base.B2i32(uint32(aD) < uint32(az)) != 0 {
		goto a
	}
	if 65535 < uint32(I) {
		goto aq
	}
	cX = cN
ar:
	aF = cX
	aG = G + H
as:
	if uint32(aG) < uint32(cL) {
		v = aG
		ax = aF
		goto ak
	}
	aH = aF
s:
	if cF != 0 {
		goto at
	}
	cY = fP
au:
	cZ = aH + cY
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = cZ
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = cG + au
	am = cZ
	goto e
ai:
	au = l3
	goto aj
al:
	aF = cN
	aG = G
	goto as
am:
	ay = cP
	H = 1
	az = 128
	aA = 31
	goto t
an:
	ay = 1
	H = 2
	az = 2048
	aA = 15
	goto t
ao:
	aD = aB
	aE = cR
	I = cS
	goto u
ap:
	aD = aC
	aE = aB
	I = cU
	goto u
aq:
	cX = ax + 2
	goto ar
at:
	cY = 0
	goto au
R:
	if o != 0 {
		goto av
	}
	bu = u
	P = l3
aw:
	gk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(y) < uint32(gk) {
		goto v
	}
	Q = 1
	eb = y - o + Q
	if eb != Q {
		goto ax
	}
	bx = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bx != 5 {
		goto ay
	}
	by = Q
	eg = c + 4
az:
	eh = 5
	R = by * eh
	m.StepsLeft = b - 1
	ei = Fn1061(m, R)
	a = m.M
	b = m.StepsLeft
	if ei != 0 {
		bI = ei
		bJ = eh
		goto w
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)))
	if bz&1 != 0 {
		goto aA
	}
	gl = 1
	*(*uint8)(unsafe.Add(a, uint32(bz)+73)) = uint8(gl)
	B = 0
d:
	if B != 0 {
		goto v
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)))
	bR = 0
	*(*uint8)(unsafe.Add(a, uint32(gP)+73)) = uint8(bR)
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ev = *(*int32)(unsafe.Add(a, uint32(l5)))
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	ew = base.B2i32(uint32(bS) <= uint32(P)) | base.B2i32(uint32(l2) < uint32(bS))
	if ew != 0 {
		goto aB
	}
	ex = bS
aC:
	ey = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	ez = ev + (ex - ey)
	bT = ev + (l2 - ey)
	if uint32(ez) < uint32(bT) {
		goto aD
	}
	eM = bR
aE:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l2
	if ew != 0 {
		goto aF
	}
	eN = gQ
aG:
	eO = eM + eN
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = eO
	am = eO
	goto e
g:
	ge = *(*int32)(unsafe.Add(a, uint32(l0)))
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(ge)+73)) = uint8(bf)
	gf = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	dM = base.B2i32(uint32(bg) <= uint32(l3)) | base.B2i32(uint32(l2) < uint32(bg))
	if dM != 0 {
		goto aH
	}
	dN = bg
aI:
	dO = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	dP = dN - dO
	dQ = l2 - dO
	if uint32(dP) < uint32(dQ) {
		goto aJ
	}
	d5 = bf
aK:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = l2
	if dM != 0 {
		goto aL
	}
	d6 = gf
aM:
	d7 = d5 + d6
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = d7
	am = d7
	goto e
P:
	c0 = -2
	c1 = h * -1640531527
	if uint32(c1) <= 1 {
		goto aN
	}
	e = c1 & c0
aO:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if k == 0 {
		goto aP
	}
	fK = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	c2 = base.I32_wrap_i64(fK) & 255
	aI = int32(uint32(e) >> (uint(c2) % 32))
	c3 = 2
	aJ = k + aI<<(uint(c3)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aJ
	c4 = 32 - c2
	c5 = k + int32(1)<<(uint(c4)%32)<<(uint(c3)%32) + aI*20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = c5
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK == 0 {
		goto aQ
	}
	if aK&-2 != e {
		goto x
	}
	fU = *(*int32)(unsafe.Add(a, uint32(c5)))
	if fU != h {
		goto x
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	J = k
	aq = g6
y:
	aT = base.I32_wrap_i64(int64(uint64(aq) >> 32))
	aU = base.I32_wrap_i64(aq)
	if aU == 0 {
		aV = J
		w = u
		x = aT
		goto z
	}
	fY = *(*int32)(unsafe.Add(a, uint32(aT)))
	if 2 <= uint32(fY) {
		dG = aU
		goto aR
	}
	aV = J
	w = aU
	x = aT
z:
	if e == 0 {
		goto g
	}
	dd = l0 + 16
	fZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w == 0 {
		goto aS
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(x)))
	if f3 == 1 {
		goto aT
	}
	dq = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	dr = 32 - f6
	ds = int32(1) << (uint(dr) % 32)
	if aV != 0 {
		goto aU
	}
	a3 = 0
aV:
	if uint32(dq+f5) < uint32(int32(uint32(a3*3)>>2)) {
		l = e
		n = x
		f = w
		goto c
	}
	dt = 2
	if uint32(dq) < uint32(int32(uint32(a3)>>(uint(dt)%32))) {
		goto aW
	}
	du = ds
aX:
	m.StepsLeft = b - 1
	f7 = Fn3375(m, dd, du)
	a = m.M
	b = m.StepsLeft
	if f7 == 2 {
		goto g
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	dw = 32 - dv
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a5 = int32(uint32(e) >> (uint(dv) % 32))
	dx = 2
	a6 = a4 + a5<<(uint(dx)%32)
	dy = *(*int32)(unsafe.Add(a, uint32(a6)))
	if uint32(dy) < uint32(dx) {
		goto aY
	}
	dA = -1
	a7 = 1
	dB = a5
	dC = dy
	dD = a6
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(dD))) = dC | a8
	dE = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a9 = (a7 + dB) & int32(int64(dA<<(uint(dw)%32))^int64(dA))
	ba = dE + a9<<2
	dF = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(a8) < uint32(dF) {
		a7 = a7 + a8
		dB = a9
		dC = dF
		dD = ba
		goto aZ
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = e
	n = ba
	f = dE + int32(1)<<(uint(32-f8)%32)<<2 + a9*20
c:
	*(*int32)(unsafe.Add(a, uint32(n))) = l
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = fZ
	*(*int32)(unsafe.Add(a, uint32(f))) = h
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 5
	f9 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = f9 + 1
	dG = f
aR:
	dH = dG + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = dH
	c = dH
	goto Q
aN:
	e = c0
	goto aO
aP:
	aV = 0
	w = u
	x = u
	goto z
aQ:
	g5 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	J = k
	aq = g5
	goto y
x:
	fV = 0
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(fV)
	c6 = -1
	g7 = *(*int64)(unsafe.Add(a, uint32(d)))
	aL = k
	aM = 1
	c7 = aJ
	aN = aK
	c8 = u
	c9 = aI
	cC = fK
	cD = g7
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c8 != 0 {
		g = aL
		aO = d
		ao = cC
		ap = cD
		aP = 1
		goto A
	}
	if aN == 1 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(c7))) = aN | 1
	g9 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	fW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	g = fW
	aO = d + 8
	ao = g9
	ap = cD
	aP = 0
A:
	aQ = (aM + c9) & int32(int64(c6<<(uint(c4)%32))^int64(c6))
	aR = g + aQ<<2
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aR
	if g != 0 {
		goto a2
	}
	da = 0
a3:
	db = g + da<<2 + aQ*20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = db
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	if aS != 0 {
		goto a4
	}
	dc = aO
a5:
	*(*int64)(unsafe.Add(a, uint32(d))) = ap
	ha = *(*int64)(unsafe.Add(a, uint32(dc)))
	J = g
	aq = ha
	goto y
a1:
	g8 = *(*int64)(unsafe.Add(a, uint32(d)+8))
	g = aL
	aO = d
	ao = cC
	ap = g8
	aP = 1
	goto A
a2:
	da = int32(1) << (uint(32-base.I32_wrap_i64(ao)&255) % 32)
	goto a3
B:
	aL = g
	aM = aM + 1
	c7 = aR
	aN = aS
	c8 = aP
	c9 = aQ
	cC = ao
	cD = ap
	goto a0
a4:
	if aS&-2 != e {
		goto B
	}
	fX = *(*int32)(unsafe.Add(a, uint32(db)))
	if fX != h {
		goto B
	}
	dc = d + 8
	goto a5
aS:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	m.StepsLeft = b - 1
	f1 = Fn3375(m, dd, int32(1)<<(uint(32-f0)%32))
	a = m.M
	b = m.StepsLeft
	if f1 == 2 {
		goto g
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	df = 32 - de
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aX = int32(uint32(e) >> (uint(de) % 32))
	dg = 2
	aY = aW + aX<<(uint(dg)%32)
	dh = *(*int32)(unsafe.Add(a, uint32(aY)))
	if uint32(dh) < uint32(dg) {
		goto a6
	}
	dj = -1
	aZ = 1
	dk = aX
	dl = dh
	dm = aY
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(dm))) = dl | a0
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a1 = (aZ + dk) & int32(int64(dj<<(uint(df)%32))^int64(dj))
	a2 = dn + a1<<2
	do = *(*int32)(unsafe.Add(a, uint32(a2)))
	if uint32(a0) < uint32(do) {
		aZ = aZ + a0
		dk = a1
		dl = do
		dm = a2
		goto a7
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	l = e
	n = a2
	f = dn + int32(1)<<(uint(32-f2)%32)<<2 + a1*20
	goto c
a6:
	if aW != 0 {
		goto a8
	}
	di = 0
a9:
	l = e
	n = aY
	f = aW + di<<2 + aX*20
	goto c
a8:
	di = int32(1) << (uint(df) % 32)
	goto a9
aT:
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dp = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f4 - dp
	l = e | dp
	n = x
	f = w
	goto c
aU:
	a3 = ds
	goto aV
aW:
	du = dt << (uint(dr) % 32)
	goto aX
aY:
	if a4 != 0 {
		goto ba
	}
	dz = 0
bb:
	l = e
	n = a6
	f = a4 + dz<<2 + a5*20
	goto c
ba:
	dz = int32(1) << (uint(dw) % 32)
	goto bb
S:
	be = bd
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = int32(*(*int8)(unsafe.Add(a, uint32(be))))
	dJ = be - 1
	if ga < -64 {
		be = dJ
		goto bc
	}
	dK = dJ + 1
	goto T
aH:
	dN = l3
	goto aI
aJ:
	dR = *(*int32)(unsafe.Add(a, uint32(l5)))
	dS = dQ + dR
	z = dR + dP
	bh = bf
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = 1
	L = z + dT
	dU = bh + dT
	dV = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if 0 <= dV {
		goto be
	}
	dW = 0
	p = dV & 255
	gg = base.B2i32(p&224 == 192)
	if p&224 == 192 {
		goto bf
	}
	if p&240 == 224 {
		goto bg
	}
	if p&248 != 240 {
		goto a
	}
	bi = dW
	N = 3
	bj = 65536
	bk = 7
C:
	if dS-L < N {
		goto a
	}
	dX = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	if -65 < dX {
		goto a
	}
	dY = bk & p
	dZ = dY << 6
	bl = dZ | dX&63
	if p&224 == 192 {
		goto bh
	}
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(z+2))))
	if -65 < d0 {
		goto a
	}
	d1 = bl << 6
	bm = d1 | d0&63
	if bi != 0 {
		goto bi
	}
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(z+3))))
	if -65 < d2 {
		goto a
	}
	d3 = bm << 6
	bn = d3 | d2&63
	bo = bm
	O = d3
D:
	if base.B2i32(bo&32736 == 864)|base.B2i32(1114111 < uint32(O))|base.B2i32(uint32(bn) < uint32(bj)) != 0 {
		goto a
	}
	if 65535 < uint32(O) {
		goto bj
	}
	d4 = dU
bk:
	bp = d4
	bq = N + L
bl:
	if uint32(bq) < uint32(dS) {
		z = bq
		bh = bp
		goto bd
	}
	d5 = bp
	goto aK
be:
	bp = dU
	bq = L
	goto bl
bf:
	bi = dW
	N = 1
	bj = 128
	bk = 31
	goto C
bg:
	bi = 1
	N = 2
	bj = 2048
	bk = 15
	goto C
bh:
	bn = bl
	bo = dY
	O = dZ
	goto D
bi:
	bn = bm
	bo = bl
	O = d1
	goto D
bj:
	d4 = bh + 2
	goto bk
aL:
	d6 = 0
	goto aM
av:
	d8 = o - 1
	br = d8<<7 + l3
	bs = bb + (br - K)
	gh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gi = *(*int32)(unsafe.Add(a, uint32(gh+d8*5)))
	if l2 != br {
		goto bm
	}
	ea = bs
bn:
	bu = gi
	P = ea + (br - bs)
	goto aw
bm:
	bt = bs
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gj = int32(*(*int8)(unsafe.Add(a, uint32(bt))))
	d9 = bt - 1
	if gj < -64 {
		bt = d9
		goto bo
	}
	ea = d9 + 1
	goto bn
v:
	if o == 0 {
		goto bp
	}
	eT = o
bq:
	eU = dI + bb
	b6 = P
	ad = eT
	eV = bu
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(l5)))
	eX = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	b7 = eW + (b6 - eX)
	eY = ad << 7
	if uint32(l4) < uint32(eY) {
		goto bs
	}
	eZ = eY
bt:
	e0 = eW + (eZ + l3 - eX)
	if e0 != eU {
		goto bu
	}
	D = eU
bv:
	e2 = 0
	if uint32(b7) < uint32(D) {
		goto bw
	}
	cj = e2
bx:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ff = D - b7
	if cj == ff {
		goto by
	}
	ah = ck
bz:
	gY = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	cl = gY + 1
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = cl
	if cl == 0 {
		goto f
	}
	gZ = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fi = 5
	fj = gZ + cl*fi
	cm = cj + eV
	*(*int32)(unsafe.Add(a, uint32(fj-fi))) = cm
	fk = 1
	g0 = 0
	*(*uint8)(unsafe.Add(a, uint32(fj-fk))) = uint8(g0)
	fl = ff + b6
	if uint32(ad) < uint32(y) {
		b6 = fl
		ad = ad + fk
		eV = cm
		goto br
	}
	fm = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	fn = fm
	fo = 0
	ai = l2 - fm
	cn = fl
	fp = cm
	goto U
h:
	B = bQ
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eu
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = et
	bQ = 1
	goto h
F:
	if ep == 0 {
		goto bA
	}
	Y = bN
	Z = bO
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+4)))
	*(*uint8)(unsafe.Add(a, uint32(Y)+4)) = uint8(gM)
	gN = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = gN
	bP = 5
	eq = Z + bP
	er = *(*int32)(unsafe.Add(a, uint32(c)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if uint32(eq) < uint32(er+gO*bP) {
		Y = Y + bP
		Z = eq
		goto bB
	}
	es = er
bC:
	m.StepsLeft = b - 1
	Fn1062(m, es)
	a = m.M
	b = m.StepsLeft
	et = bN
	eu = S
	goto E
bD:
	bK = 0
	bL = bD & -2
	gC = *(*int32)(unsafe.Add(a, uint32(bL)+112))
	gD = m.G1
	gE = *(*int32)(unsafe.Add(a, uint32(gD+172)))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+112))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+968))
	if gG != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3511(m, gC+832)
	a = m.M
	b = m.StepsLeft
	switch bK {
	case 0:
		goto bE
	case 1:
		goto bF
	case 2:
		goto bG
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
w:
	em = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if em != 0 {
		goto bH
	}
bI:
	et = bI
	eu = by
	goto E
aA:
	bF = 0
	bG = bz & -2
	gr = *(*int32)(unsafe.Add(a, uint32(bG)+112))
	gs = m.G1
	gt = *(*int32)(unsafe.Add(a, uint32(gs+172)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)+112))
	gv = *(*int32)(unsafe.Add(a, uint32(gu)+968))
	if gv != 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3511(m, gr+832)
	a = m.M
	b = m.StepsLeft
	switch bF {
	case 0:
		goto bJ
	case 1:
		goto bK
	case 2:
		goto bL
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
k:
	bE = *(*int32)(unsafe.Add(a, uint32(c)))
	if bE&1 != 0 {
		goto bM
	}
	gq = 1
	*(*uint8)(unsafe.Add(a, uint32(bE)+74)) = uint8(gq)
	B = 0
	goto d
l:
	T = S * 5
	m.StepsLeft = b - 1
	ek = Fn1061(m, T)
	a = m.M
	b = m.StepsLeft
	if ek != 0 {
		ep = bB
		bN = ek
		bO = bC
		goto F
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)))
	if bD&1 != 0 {
		goto bD
	}
	gm = 1
	*(*uint8)(unsafe.Add(a, uint32(bD)+73)) = uint8(gm)
	B = 0
	goto d
ay:
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if A == 0 {
		goto bN
	}
	if 214748364 < uint32(A) {
		goto k
	}
	bA = 1
	ej = A * 10
	bB = A
	bC = bx
	S = A<<(uint(bA)%32) | base.B2i32(4 < uint32(bA<<(uint(0-base.I32_clz(ej-bA))%32)-ej))
	goto l
ax:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bw = eb + bv
	if base.B2i32(uint32(bw) < uint32(bv))|base.B2i32(214748364 < uint32(bw)) != 0 {
		goto k
	}
	ec = (0 - base.I32_clz(bw*5-1)) & 31
	if uint32(ec) <= 2 {
		goto k
	}
	ed = 5
	ee = base.I32_div_u_s(int32(1)<<(uint(ec)%32), ed)
	ef = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ef != ed {
		bB = bv
		bC = ef
		S = ee
		goto l
	}
	by = ee
	eg = c + 4
	goto az
bN:
	bB = 0
	bC = bx
	S = Q
	goto l
bM:
	q = bE & -2
	if q != 0 {
		goto bO
	}
bP:
	B = 0
	goto d
bO:
	gn = *(*int32)(unsafe.Add(a, uint32(q)+160))
	el = 1
	*(*int32)(unsafe.Add(a, uint32(q)+160)) = gn + el
	m.StepsLeft = b - 1
	Fn1069(m, q, 129, 0)
	a = m.M
	b = m.StepsLeft
	gp = *(*int32)(unsafe.Add(a, uint32(q)+160))
	*(*int32)(unsafe.Add(a, uint32(q)+160)) = gp - el
	goto bP
bQ:
	if bH == 0 {
		bQ = bF
		goto h
	}
	gz = *(*int32)(unsafe.Add(a, uint32(eg)))
	bI = bH
	bJ = gz
	goto w
G:
	goto bQ
j:
	bH = 0
	goto G
m:
	if U != 0 {
		bH = U
		goto G
	}
	if bG == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn6684(m, bG)
	a = m.M
	b = m.StepsLeft
	goto j
bJ:
	m.StepsLeft = b - 1
	gy = Fn1061(m, R)
	a = m.M
	b = m.StepsLeft
	U = gy
	goto m
bL:
	m.StepsLeft = b - 1
	gx = Fn1064(m, bF, R)
	a = m.M
	b = m.StepsLeft
	U = gx
	goto m
bK:
	m.StepsLeft = b - 1
	gw = Fn1063(m, R, 1)
	a = m.M
	b = m.StepsLeft
	U = gw
	goto m
bH:
	V = bI
	W = bJ
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(W)+4)))
	*(*uint8)(unsafe.Add(a, uint32(V)+4)) = uint8(gA)
	gB = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int32)(unsafe.Add(a, uint32(V))) = gB
	en = 5
	eo = W + en
	if uint32(eo) < uint32(bJ+em*5) {
		V = V + en
		W = eo
		goto bR
	}
	goto bI
bS:
	if bM == 0 {
		bQ = bK
		goto h
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	gL = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ep = gK
	bN = bM
	bO = gL
	goto F
H:
	goto bS
i:
	bM = 0
	goto H
n:
	if X != 0 {
		bM = X
		goto H
	}
	if bL == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6684(m, bL)
	a = m.M
	b = m.StepsLeft
	goto i
bE:
	m.StepsLeft = b - 1
	gJ = Fn1061(m, T)
	a = m.M
	b = m.StepsLeft
	X = gJ
	goto n
bG:
	m.StepsLeft = b - 1
	gI = Fn1064(m, bK, T)
	a = m.M
	b = m.StepsLeft
	X = gI
	goto n
bF:
	m.StepsLeft = b - 1
	gH = Fn1063(m, T, 1)
	a = m.M
	b = m.StepsLeft
	X = gH
	goto n
bA:
	es = bO
	goto bC
b:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	ex = P
	goto aC
aD:
	C = ez
	bU = bR
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = 1
	aa = C + eA
	eB = bU + eA
	eC = int32(*(*int8)(unsafe.Add(a, uint32(C))))
	if 0 <= eC {
		goto bU
	}
	eD = 0
	r = eC & 255
	gR = base.B2i32(r&224 == 192)
	if r&224 == 192 {
		goto bV
	}
	if r&240 == 224 {
		goto bW
	}
	if r&248 != 240 {
		goto b
	}
	bV = 65536
	ab = 3
	bW = eD
	bX = 7
I:
	if bT-aa < ab {
		goto b
	}
	eE = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	if -65 < eE {
		goto b
	}
	eF = bX & r
	eG = eF << 6
	bY = eG | eE&63
	if r&224 == 192 {
		goto bX
	}
	eH = int32(*(*int8)(unsafe.Add(a, uint32(C+2))))
	if -65 < eH {
		goto b
	}
	eI = bY << 6
	bZ = eI | eH&63
	if bW != 0 {
		goto bY
	}
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(C+3))))
	if -65 < eJ {
		goto b
	}
	eK = bZ << 6
	b0 = eK | eJ&63
	b1 = bZ
	ac = eK
J:
	if base.B2i32(b1&32736 == 864)|base.B2i32(1114111 < uint32(ac))|base.B2i32(uint32(b0) < uint32(bV)) != 0 {
		goto b
	}
	if 65535 < uint32(ac) {
		goto bZ
	}
	eL = eB
b0:
	b2 = eL
	b3 = ab + aa
b1:
	if uint32(b3) < uint32(bT) {
		C = b3
		bU = b2
		goto bT
	}
	eM = b2
	goto aE
bU:
	b2 = eB
	b3 = aa
	goto b1
bV:
	bV = 128
	ab = 1
	bW = eD
	bX = 31
	goto I
bW:
	bV = 2048
	ab = 2
	bW = 1
	bX = 15
	goto I
bX:
	b0 = bY
	b1 = eF
	ac = eG
	goto J
bY:
	b0 = bZ
	b1 = bY
	ac = eI
	goto J
bZ:
	eL = bU + 2
	goto b0
aF:
	eN = bu
	goto aG
bp:
	eP = 1
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	gS = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	b5 = gS + eP
	*(*int32)(unsafe.Add(a, uint32(b4)+8)) = b5
	if b5 == 0 {
		goto f
	}
	gT = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	eQ = 5
	eR = gT + b5*eQ
	eS = 0
	*(*int32)(unsafe.Add(a, uint32(eR-eQ))) = eS
	*(*uint8)(unsafe.Add(a, uint32(eR-1))) = uint8(eS)
	eT = eP
	goto bq
bs:
	eZ = l4
	goto bt
bu:
	b8 = e0
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gU = int32(*(*int8)(unsafe.Add(a, uint32(b8))))
	e1 = b8 - 1
	if gU < -64 {
		b8 = e1
		goto b2
	}
	D = e1 + 1
	goto bv
bw:
	E = b7
	b9 = e2
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e3 = 1
	ae = E + e3
	e4 = b9 + e3
	e5 = int32(*(*int8)(unsafe.Add(a, uint32(E))))
	if 0 <= e5 {
		goto b4
	}
	e6 = 0
	s = e5 & 255
	gV = base.B2i32(s&224 == 192)
	if s&224 == 192 {
		goto b5
	}
	if s&240 == 224 {
		goto b6
	}
	if s&248 != 240 {
		goto a
	}
	ca = e6
	af = 3
	cb = 65536
	cc = 7
K:
	if D-ae < af {
		goto a
	}
	e7 = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	if -65 < e7 {
		goto a
	}
	e8 = cc & s
	e9 = e8 << 6
	cd = e9 | e7&63
	if s&224 == 192 {
		goto b7
	}
	fa = int32(*(*int8)(unsafe.Add(a, uint32(E+2))))
	if -65 < fa {
		goto a
	}
	fb = cd << 6
	ce = fb | fa&63
	if ca != 0 {
		goto b8
	}
	fc = int32(*(*int8)(unsafe.Add(a, uint32(E+3))))
	if -65 < fc {
		goto a
	}
	fd = ce << 6
	cf = fd | fc&63
	cg = ce
	ag = fd
L:
	if base.B2i32(cg&32736 == 864)|base.B2i32(1114111 < uint32(ag))|base.B2i32(uint32(cf) < uint32(cb)) != 0 {
		goto a
	}
	if 65535 < uint32(ag) {
		goto b9
	}
	fe = e4
ca:
	ch = fe
	ci = ae + af
cb:
	if uint32(ci) < uint32(D) {
		E = ci
		b9 = ch
		goto b3
	}
	cj = ch
	goto bx
b4:
	ch = e4
	ci = ae
	goto cb
b5:
	ca = e6
	af = 1
	cb = 128
	cc = 31
	goto K
b6:
	ca = 1
	af = 2
	cb = 2048
	cc = 15
	goto K
b7:
	cf = cd
	cg = e8
	ag = e9
	goto L
b8:
	cf = ce
	cg = cd
	ag = fb
	goto L
b9:
	fe = b9 + 2
	goto ca
by:
	fg = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if fg == 0 {
		goto f
	}
	gW = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	fh = 1
	*(*uint8)(unsafe.Add(a, uint32(gW+fg*5-fh))) = uint8(fh)
	gX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ah = gX
	goto bz
V:
	cp = cn
	goto W
Y:
	cz = fw
	cA = aj
	goto af
Z:
	cs = fy
	ak = 1
	ct = 128
	cu = 31
	goto p
aa:
	cs = 1
	ak = 2
	ct = 2048
	cu = 15
	goto p
ab:
	cx = cv
	cy = fA
	al = fB
	goto q
ac:
	cx = cw
	cy = cv
	al = fD
	goto q
ad:
	fG = cr + 2
	goto ae
ag:
	fH = fp
	goto ah
}
func Fn3423(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	var s uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, dY, d, z, J, b7, ao, K, b8, b9, dZ, ca, d0, ap, d1, d2 int32
	var cb, cc, cd, ce, cf, aq, ar, L, as, c, N, at, au, av, aw, ax int32
	var ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, O, e, f, cg, ch, ci int32
	var P, u, Q, aY, cj, R, aZ, a0, a1, a2, a3, d3, d4, ck, a4, a5 int32
	var cl, d5, cm, cn, co, cp, A, S, a6, cq, cr, d6, a7, d7, d8, cs int32
	var d9, ct, ea, a8, cu, eb, cv, a9, ba, cw, g, ec, cx, cy, bb, cz int32
	var cA, cB, ed, cC, bc, bd, ee, ef, cD, B, o, T, C, U, cE, eg int32
	var cF, be, bf, cG, cH, bg, cI, cJ, eh, V, ei, ej, W, ek, el, cK int32
	var D, cL, cM, bh, cN, cO, cP, em, cQ, bi, bj, en, cR, eo, ep, cS int32
	var cT, cU, eq, cV, er, cW, cX, cY, es, et, X, eu, cZ, c0, ev, ew int32
	var ex, ey, ez, eA, c1, c2, E, Y, Z, bk, bl, eB, eC, c3, c4, c5 int32
	var c6, c7, eD, eE, bm, bn, bo, aa, bp, bq, br, bs, bt, bu, bv, p int32
	var q, c8, c9, da, j, bw, bx, ab, by, bz, bA, db, ac, bB, bC, bD int32
	var h, dc, eF, dd, r, bE, de, bF, df, bG, dg, bH, dh, bI, di, bJ int32
	var dj, bK, dk, dl, eG, k, l, n, v, ad, bL, dm, dn, eH, bM, eI int32
	var eJ, do, eK, dp, eL, bN, dq, eM, eN, dr, eO, ds, F, G, H, I int32
	var ae, bO, dt, eP, du, bP, bQ, dv, dw, bR, dx, dy, bS, w, af, ag int32
	var x, bT, dz, eQ, eR, eS, ah, eT, dA, eU, dB, eV, y, eW, eX, eY int32
	var eZ, e0, e1, e2, e3, e4, dC, e5, dD, e6, e7, e8, e9, fa, dE, i int32
	var dF, ai, bU, fb, bV, aj, dG, fc, dH, dI, ak, fd, dJ, dK, dL, dM int32
	var bW, bX, bY, dN, bZ, fe, b0, al, ff, b1, b2, fg, dO, dP, fh, fi int32
	var dQ, fj, fk, dR, fl, fm, fn, fo, b3, fp, fq, dS, fr, fs, dT, dU int32
	var ft, fu, dV, fv, fw, dW, fx, fy, fz, fA, b4, fB, fC, dX, fD int32
	var b5, am, an, b6 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = d9, eb, ef, eo, ep, eq, es, ex, eD, eE, eK, eN, eO, eQ, eR, eU
	_, _, _, _, _ = ff, fp, fr, fB, fD
	t = 0
	dY = m.G0
	d = dY - 144
	m.G0 = d
	z = l1 + 200
	J = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	if J != 0 {
		goto w
	}
	b7 = -1
x:
	if J&1 != 0 {
		goto y
	}
	ao = b7
z:
	if 16 < uint32(ao) {
		goto e
	}
	K = ao
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(z+K<<2))) = 0
	if K == 16 {
		goto e
	}
	b8 = int32(-2) << (uint(K) % 32) & J
	if b8 == 0 {
		goto e
	}
	b9 = base.I32_ctz(b8)
	if uint32(b9) < 17 {
		K = b9
		goto A
	}
e:
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+272)) = uint8(dZ)
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = ca
	if l2 == ca {
		goto B
	}
C:
	d0 = 192
	ap = l1 + d0
	d1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)+192))))
	if d1&1 == 0 {
		goto D
	}
	cf = t
E:
	aq = cf
	ar = t
	L = t
	as = t
F:
	s++
	if s&511 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = aq<<14 + l1
	N = *(*int32)(unsafe.Add(a, uint32(c)+128))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	at = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = at
	au = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = au
	av = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = av
	aw = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ay
	az = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = az
	aA = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aA
	aB = *(*int32)(unsafe.Add(a, uint32(c)+164))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = aC
	aD = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = aE
	aF = *(*int32)(unsafe.Add(a, uint32(c)+180))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(c)+188))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(c)+192))
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = aI
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = aJ
	aK = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = aK
	aL = *(*int32)(unsafe.Add(a, uint32(c)+204))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(c)+208))
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(c)+216))
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = aO
	aP = *(*int32)(unsafe.Add(a, uint32(c)+220))
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = aP
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = aQ
	aR = *(*int32)(unsafe.Add(a, uint32(c)+228))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(c)+232))
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = aS
	aT = *(*int32)(unsafe.Add(a, uint32(c)+236))
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = aT
	aU = *(*int32)(unsafe.Add(a, uint32(c)+240))
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = aU
	aV = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = aV
	aW = *(*int32)(unsafe.Add(a, uint32(c)+248))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = aW
	aX = *(*int32)(unsafe.Add(a, uint32(c)+252))
	O = 0
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = O
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = aX
	if N&1 == O {
		goto G
	}
	ch = O
H:
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = c
	ci = c + 256
	P = O
	u = 528
	Q = 0
	aY = ch
I:
	s++
	if s&1023 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = 4
	R = aY << (uint(cj) % 32)
	aZ = R + c
	a0 = int32(uint32(aZ) >> (uint(cj) % 32))
	a1 = a0 & 1023
	a2 = int32(uint32(a1) >> 5)
	a3 = a2 << 2
	d3 = 0
	d4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ci+a3)))))
	ck = d4 & (int32(-1) << (uint(a0) % 32))
	if ck == d3 {
		goto J
	}
	cn = a2
	co = ck
K:
	cp = base.I32_ctz(co) | cn<<5
L:
	A = (cp-a1)<<4 + 16
	S = int32(1) << (uint(a0&31) % 32)
	a6 = int32(uint32(aZ)>>9) & 31 << 2
	cq = c + 384 + a6
	cr = 0
	d6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cq)))))
	a7 = S & d6
	d7 = base.B2i32(l2 != base.B2i32(a7 != cr))
	if l2 != base.B2i32(a7 != cr) {
		goto k
	}
	d8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c+a6)))))
	if d8&S != 0 {
		goto k
	}
	cs = int32(int64(S) ^ int64(int32(-1)))
	d9 = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(cq))), base.Ui32(cs)))
	ct = a3 + (c + 128)
	ea = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = ea & cs
	a8 = a1 + int32(uint32(A)>>4) - 1
	cu = int32(uint32(a8) >> 5)
	if 1024 <= uint32(a8) {
		goto M
	}
	eb = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(ci+cu<<2))), base.Ui32(base.I32_rotl(int32(-2), a8))))
	cv = 256
	if uint32(cv) <= uint32(A) {
		goto N
	}
	a9 = A
O:
	if a9 == 0 {
		B = P
		o = u
		T = Q
		goto l
	}
	base.MemoryFill(m, aZ, int32(75), a9)
	B = P
	o = u
	T = Q
l:
	C = aY + 1
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = C
	if C == 1024 {
		goto m
	}
	U = int32(uint32(C) >> 5)
	if 1024 <= uint32(C) {
		goto P
	}
	cE = U << 2
	eg = *(*int32)(unsafe.Add(a, uint32(cE+(d+8))))
	cF = eg & (int32(-1) << (uint(C) % 32))
	if cF == 0 {
		goto Q
	}
	bg = U
	cI = cF
R:
	cJ = base.I32_ctz(cI) | bg<<5
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = cJ
	if uint32(bg) <= 31 {
		P = B
		u = o
		Q = T
		aY = cJ
		goto I
	}
m:
	if o == 528 {
		goto n
	}
	if base.B2i32(o == 16384)|base.B2i32(uint32(o-16353) < 32) != 0 {
		goto o
	}
	el = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+uint32(_consts[19]))) = uint8(el)
	cK = c + o
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[20]))) = cK
	D = c + 16368
	*(*int64)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = 0
	cL = 7
	cM = 26 - base.I32_clz(D-cK+16|1)
	if uint32(cL) <= uint32(cM) {
		goto S
	}
	bh = cM
T:
	cN = z + bh<<2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if cO == 0 {
		goto U
	}
	em = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	cQ = -2
	bi = em & cQ
	bj = *(*int32)(unsafe.Add(a, uint32(bi)))
	*(*int32)(unsafe.Add(a, uint32(bi))) = D
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = bj
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = bi
	*(*int32)(unsafe.Add(a, uint32(bj&cQ)+4)) = bj&1 | D
V:
	en = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = int32(int64(en) | int64(int32(1)<<(uint(bh)%32)))
	if o != 528 {
		goto o
	}
n:
	cR = -2
	eo = 0
	ep = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(ap+int32(uint32(c)>>17)&4))), base.Ui32(base.I32_rotl(cR, int32(uint32(c)>>14)))))
	cS = int32(uint32(c)>>15) & 28
	cT = int32(uint32(c) >> 12)
	cU = base.I32_rotl(cR, cT)
	eq = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(l1+116+cS))), base.Ui32(cU)))
	cV = cS + (l1 + 52)
	er = *(*int32)(unsafe.Add(a, uint32(cV)))
	*(*int32)(unsafe.Add(a, uint32(cV))) = er & cU
	cW = cT & 255
	cX = cW + 3
	cY = int32(uint32(cX) >> 5)
	if uint32(cW) < 253 {
		goto W
	}
	et = m.G0
	X = et - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(X))) = cY
	m.StepsLeft = b - 1
	eu = Fn10873(m, 8584077, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = eu
	base.Wasm_trap_unreachable()
	for {
	}
w:
	b7 = base.I32_ctz(J)
	goto x
y:
	ao = t
	goto z
B:
	*(*int64)(unsafe.Add(a, uint32(l1)+276)) = 0
	goto C
f:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bo
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aa
	bp = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bp
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = bq
	br = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bt
	bu = *(*int32)(unsafe.Add(a, uint32(l1)+76))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = bv
	if aa&1 == bo {
		goto X
	}
	c9 = bo
Y:
	da = l1 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l1
	j = l1 + 84
	bw = 0
	bx = c9
	ab = 4096
	by = bw
	bz = bw
	bA = bw
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = 12
	ac = bx << (uint(db) % 32)
	bB = ac + l1
	bC = int32(uint32(bB) >> (uint(db) % 32))
	bD = bC & 255
	h = int32(uint32(bD) >> 5)
	dc = h << 2
	eF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+dc)))))
	dd = eF & (int32(-1) << (uint(bC) % 32))
	if dd != 0 {
		goto aa
	}
	r = 256
	bE = h + 1
	if bE == 8 {
		n = r
		goto b
	}
	de = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+bE<<2)))))
	if de != 0 {
		k = bE
		l = de
		goto c
	}
	bF = h + 2
	if bF == 8 {
		n = r
		goto b
	}
	df = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+bF<<2)))))
	if df != 0 {
		k = bF
		l = df
		goto c
	}
	bG = h + 3
	if bG == 8 {
		n = r
		goto b
	}
	dg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+bG<<2)))))
	if dg != 0 {
		k = bG
		l = dg
		goto c
	}
	bH = h + 4
	if bH == 8 {
		n = r
		goto b
	}
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+bH<<2)))))
	if dh != 0 {
		k = bH
		l = dh
		goto c
	}
	bI = h + 5
	if bI == 8 {
		n = r
		goto b
	}
	di = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+bI<<2)))))
	if di != 0 {
		k = bI
		l = di
		goto c
	}
	bJ = h + 6
	if bJ == 8 {
		n = r
		goto b
	}
	dj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+bJ<<2)))))
	if dj != 0 {
		k = bJ
		l = dj
		goto c
	}
	bK = h + 7
	if bK == 8 {
		n = r
		goto b
	}
	dk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+bK<<2)))))
	if dk != 0 {
		k = bK
		l = dk
		goto c
	}
	if h == 0 {
		n = r
		goto b
	}
	dl = h | 8
	eG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+dl<<2)))))
	k = dl
	l = eG
c:
	n = base.I32_ctz(l) | k<<5
b:
	v = (n-bD)<<12 + 4096
	ad = int32(1) << (uint(bC&31) % 32)
	bL = int32(uint32(bB)>>17) & 7 << 2
	dm = l1 + 116 + bL
	dn = 0
	eH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dm)))))
	bM = ad & eH
	eI = base.B2i32(l2 != base.B2i32(bM != dn))
	if l2 != base.B2i32(bM != dn) {
		goto p
	}
	eJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bL+da)))))
	if eJ&ad != 0 {
		goto p
	}
	do = int32(int64(ad) ^ int64(int32(-1)))
	eK = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(dm))), base.Ui32(do)))
	dp = l1 + 52 + dc
	eL = *(*int32)(unsafe.Add(a, uint32(dp)))
	*(*int32)(unsafe.Add(a, uint32(dp))) = eL & do
	bN = bD + int32(uint32(v)>>12) - 1
	dq = int32(uint32(bN) >> 5)
	if 256 <= uint32(bN) {
		goto ab
	}
	eM = 0
	eN = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(j+dq<<2))), base.Ui32(base.I32_rotl(int32(-2), bN))))
	if v != 0 {
		goto ac
	}
	dr = eM
ad:
	if v != 0 {
		goto ae
	}
af:
	F = ab
	G = by
	H = bz
	I = v + bA
ag:
	ae = bx + 1
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ae
	if ae == 256 {
		w = F
		af = G
		ag = H
		x = I
		goto g
	}
	bO = int32(uint32(ae) >> 5)
	dt = bO << 2
	eP = *(*int32)(unsafe.Add(a, uint32(dt+(d+8))))
	du = eP & (int32(-1) << (uint(ae) % 32))
	if du == 0 {
		goto ah
	}
	bR = bO
	dx = du
ai:
	dy = base.I32_ctz(dx) | bR<<5
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dy
	if uint32(bR) <= 7 {
		bx = dy
		ab = F
		by = G
		bz = H
		bA = I
		goto Z
	}
	w = F
	af = G
	ag = H
	x = I
g:
	bT = base.B2i32(w == 4096) & base.B2i32(l2 != 2)
	if bT|base.B2i32(w == 1048576) == 0 {
		goto aj
	}
ak:
	if l2|base.B2i32(x == 0) != 0 {
		goto al
	}
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dz)+56)), base.Ui32(x)))
	eR = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dz)+48)), base.Ui32(x)))
al:
	if bT != 0 {
		goto am
	}
	if l2 == 0 {
		goto an
	}
	if l2 == 2 {
		goto q
	}
ao:
	fa = (ag | bn) & 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+158)) = uint8(fa)
q:
	m.G0 = d + 144
	m.StepsLeft = b
	return base.B2i32(bT == 0)
D:
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	cb = d2 & -2
	if cb != 0 {
		goto ap
	}
	cc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)+196))))
	if cc == 0 {
		bm = t
		bn = t
		goto f
	}
	cd = cc
	ce = 32
aq:
	cf = ce | base.I32_ctz(cd)
	goto E
ap:
	cd = cb
	ce = 0
	goto aq
ar:
	if E == 0 {
		bm = Y
		bn = Z
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if l2 == 0 {
		goto as
	}
at:
	eE = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c7)+48)), base.Ui32(E)))
	bm = Y
	bn = Z
	goto f
h:
	goto ar
r:
	bk = aq + 1
	if bk == 64 {
		goto h
	}
	bl = int32(uint32(bk) >> 5)
	eB = 0
	eC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap+bl<<2)))))
	c3 = eC & (int32(-1) << (uint(bk) % 32))
	if c3 == eB {
		goto au
	}
	c5 = c3
	c6 = bl
av:
	aq = base.I32_ctz(c5) | c6<<5
	ar = E
	L = Y
	as = Z
	goto F
o:
	*(*uint8)(unsafe.Add(a, uint32(c)+512)) = uint8(B)
	if l2 != 0 {
		goto aw
	}
	cZ = int32(1) << (uint(int32(uint32(c)>>12)) % 32)
	c0 = l1 + 20 + int32(uint32(c)>>15)&28
	ev = 0
	ew = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c0)))))
	if cZ&ew == ev {
		goto ax
	}
ay:
	ey = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	*(*int32)(unsafe.Add(a, uint32(l1)+276)) = ey + T
	ez = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = ez + 528
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+512)))
	c1 = L + 16384
	c2 = eA
az:
	E = ar
	Y = c1
	Z = c2 | as
	goto r
G:
	if N != 0 {
		e = N
		f = 0
		goto a
	}
	if at != 0 {
		goto aA
	}
	if au != 0 {
		goto aB
	}
	if av != 0 {
		goto aC
	}
	if aw != 0 {
		goto aD
	}
	if ax != 0 {
		goto aE
	}
	if ay != 0 {
		goto aF
	}
	if az != 0 {
		goto aG
	}
	if aA != 0 {
		goto aH
	}
	if aB != 0 {
		goto aI
	}
	if aC != 0 {
		goto aJ
	}
	if aD != 0 {
		goto aK
	}
	if aE != 0 {
		goto aL
	}
	if aF != 0 {
		goto aM
	}
	if aG != 0 {
		goto aN
	}
	if aH != 0 {
		goto aO
	}
	if aI != 0 {
		goto aP
	}
	if aJ != 0 {
		goto aQ
	}
	if aK != 0 {
		goto aR
	}
	if aL != 0 {
		goto aS
	}
	if aM != 0 {
		goto aT
	}
	if aN != 0 {
		goto aU
	}
	if aO != 0 {
		goto aV
	}
	if aP != 0 {
		goto aW
	}
	if aQ != 0 {
		goto aX
	}
	if aR != 0 {
		goto aY
	}
	if aS != 0 {
		goto aZ
	}
	if aT != 0 {
		goto a0
	}
	if aU != 0 {
		goto a1
	}
	if aV != 0 {
		goto a2
	}
	if aW != 0 {
		goto a3
	}
	if aX == 0 {
		goto n
	}
	e = aX
	f = 992
a:
	cg = f | base.I32_ctz(e)
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = cg
	ch = cg
	goto H
aA:
	e = at
	f = 32
	goto a
aB:
	e = au
	f = 64
	goto a
aC:
	e = av
	f = 96
	goto a
aD:
	e = aw
	f = 128
	goto a
aE:
	e = ax
	f = 160
	goto a
aF:
	e = ay
	f = 192
	goto a
aG:
	e = az
	f = 224
	goto a
aH:
	e = aA
	f = 256
	goto a
aI:
	e = aB
	f = 288
	goto a
aJ:
	e = aC
	f = 320
	goto a
aK:
	e = aD
	f = 352
	goto a
aL:
	e = aE
	f = 384
	goto a
aM:
	e = aF
	f = 416
	goto a
aN:
	e = aG
	f = 448
	goto a
aO:
	e = aH
	f = 480
	goto a
aP:
	e = aI
	f = 512
	goto a
aQ:
	e = aJ
	f = 544
	goto a
aR:
	e = aK
	f = 576
	goto a
aS:
	e = aL
	f = 608
	goto a
aT:
	e = aM
	f = 640
	goto a
aU:
	e = aN
	f = 672
	goto a
aV:
	e = aO
	f = 704
	goto a
aW:
	e = aP
	f = 736
	goto a
aX:
	e = aQ
	f = 768
	goto a
aY:
	e = aR
	f = 800
	goto a
aZ:
	e = aS
	f = 832
	goto a
a0:
	e = aT
	f = 864
	goto a
a1:
	e = aU
	f = 896
	goto a
a2:
	e = aV
	f = 928
	goto a
a3:
	e = aW
	f = 960
	goto a
P:
	ej = m.G0
	W = ej - 16
	m.G0 = W
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(W))) = U
	m.StepsLeft = b - 1
	ek = Fn10873(m, 8584077, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = ek
	base.Wasm_trap_unreachable()
	for {
	}
M:
	eh = m.G0
	V = eh - 16
	m.G0 = V
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = 32
	*(*int32)(unsafe.Add(a, uint32(V))) = cu
	m.StepsLeft = b - 1
	ei = Fn10873(m, 8584077, V)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = ei
	base.Wasm_trap_unreachable()
	for {
	}
J:
	a4 = 0 - a2
	a5 = a3 + (c + 260)
a4:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if a4 == -31 {
		cp = 1024
		goto L
	}
	cl = a4 - 1
	d5 = 0
	cm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5)))))
	if cm == d5 {
		a4 = cl
		a5 = a5 + 4
		goto a4
	}
	cn = 0 - cl
	co = cm
	goto K
k:
	if R == u {
		goto s
	}
	ba = R - u
	if uint32(ba) < 32 {
		goto s
	}
	cw = c + u
	g = cw + ba - 16
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(ec)
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cw
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	cx = 7
	cy = 26 - base.I32_clz(ba|1)
	if uint32(cx) <= uint32(cy) {
		goto a5
	}
	bb = cy
a6:
	cz = z + bb<<2
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	if cA == 0 {
		goto a7
	}
	ed = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	cC = -2
	bc = ed & cC
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = bd
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bc
	*(*int32)(unsafe.Add(a, uint32(bd&cC)+4)) = bd&1 | g
a8:
	ee = *(*int32)(unsafe.Add(a, uint32(l1)+268))
	*(*int32)(unsafe.Add(a, uint32(l1)+268)) = int32(int64(ee) | int64(int32(1)<<(uint(bb)%32)))
s:
	if d7 == 0 {
		goto a9
	}
ba:
	if a7 != 0 {
		goto bb
	}
	cD = P
bc:
	B = cD
	o = A + R
	T = A + Q
	goto l
N:
	a9 = cv
	goto O
a5:
	bb = cx
	goto a6
a7:
	cB = g | 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = cB
	*(*int32)(unsafe.Add(a, uint32(g))) = cB
	*(*int32)(unsafe.Add(a, uint32(cz))) = g
	goto a8
a9:
	ef = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(c+a6))), base.Ui32(int32(int64(S)^int64(int32(-1))))))
	goto ba
bb:
	cD = 1
	goto bc
Q:
	be = U
	bf = cE + (d + 12)
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if be == 31 {
		goto m
	}
	cG = be + 1
	cH = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cH == 0 {
		be = cG
		bf = bf + 4
		goto bd
	}
	bg = cG
	cI = cH
	goto R
S:
	bh = cL
	goto T
U:
	cP = D | 1
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[22]))) = cP
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[21]))) = cP
	*(*int32)(unsafe.Add(a, uint32(cN))) = D
	goto V
W:
	es = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(l1+84+cY<<2))), base.Ui32(base.I32_rotl(int32(-2), cX))))
	base.MemoryFill(m, c, int32(75), int32(256))
	E = ar + 16384
	Y = L
	Z = as
	goto r
aw:
	c1 = L
	c2 = B
	goto az
ax:
	ex = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(c0))), base.Ui32(cZ)))
	goto ay
au:
	if bl == 1 {
		goto h
	}
	c4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)+196))))
	if c4 == 0 {
		goto h
	}
	c5 = c4
	c6 = 1
	goto av
as:
	eD = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(c7)+56)), base.Ui32(E)))
	goto at
ab:
	eS = m.G0
	ah = eS - 16
	m.G0 = ah
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = 8
	*(*int32)(unsafe.Add(a, uint32(ah))) = dq
	m.StepsLeft = b - 1
	eT = Fn10873(m, 8584077, ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = eT
	base.Wasm_trap_unreachable()
	for {
	}
be:
	bS = 0
	w = 4096
	af = bS
	ag = bS
	x = bS
	goto g
X:
	if aa != 0 {
		p = aa
		q = 0
		goto d
	}
	if bp != 0 {
		goto bf
	}
	if bq != 0 {
		goto bg
	}
	if br != 0 {
		goto bh
	}
	if bs != 0 {
		goto bi
	}
	if bt != 0 {
		goto bj
	}
	if bu != 0 {
		goto bk
	}
	if bv == 0 {
		goto be
	}
	p = bv
	q = 224
d:
	c8 = q | base.I32_ctz(p)
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = c8
	c9 = c8
	goto Y
bf:
	p = bp
	q = 32
	goto d
bg:
	p = bq
	q = 64
	goto d
bh:
	p = br
	q = 96
	goto d
bi:
	p = bs
	q = 128
	goto d
bj:
	p = bt
	q = 160
	goto d
bk:
	p = bu
	q = 192
	goto d
aa:
	k = h
	l = dd
	goto c
p:
	if ab != ac {
		goto bl
	}
bm:
	if eI == 0 {
		goto bn
	}
bo:
	if bM != 0 {
		goto bp
	}
	ds = bz
bq:
	F = v + ac
	G = v + by
	H = ds
	I = bA
	goto ag
ac:
	dr = 256
	goto ad
ae:
	base.MemoryFill(m, bB, int32(75), dr)
	goto af
bl:
	m.StepsLeft = b - 1
	Fn3424(m, l1, ab, ac, l3, z)
	a = m.M
	b = m.StepsLeft
	goto bm
bn:
	eO = int32(base.AtomicRmwAndU32((*uint32)(unsafe.Add(a, uint32(bL+da))), base.Ui32(int32(int64(ad)^int64(int32(-1))))))
	goto bo
bp:
	ds = 1
	goto bq
ah:
	bP = bO
	bQ = dt + (d + 12)
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bP == 7 {
		w = F
		af = G
		ag = H
		x = I
		goto g
	}
	dv = bP + 1
	dw = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if dw == 0 {
		bP = dv
		bQ = bQ + 4
		goto br
	}
	bR = dv
	dx = dw
	goto ai
aj:
	m.StepsLeft = b - 1
	Fn3424(m, l1, w, 1048576, l3, z)
	a = m.M
	b = m.StepsLeft
	goto ak
bs:
	fs = m.G1
	dT = 40
	*(*int32)(unsafe.Add(a, uint32(fs+dT))) = dF
	dU = 8530256
	ft = m.G1
	fu = *(*int32)(unsafe.Add(a, uint32(ft+dT)))
	m.StepsLeft = b - 1
	dV = Fn927(m, fu)
	a = m.M
	b = m.StepsLeft
	fv = *(*int32)(unsafe.Add(a, _consts[23]))
	if fv < 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	fw = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dW = fw
bu:
	fx = *(*int32)(unsafe.Add(a, _consts[24]))
	fy = *(*int32)(unsafe.Add(a, _consts[25]))
	fz = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if fz == 0 {
		goto bv
	}
	m.StepsLeft = b - 1
	fA = Fn1018(m, dU)
	a = m.M
	b = m.StepsLeft
	b4 = 25925896
	m.StepsLeft = b - 1
	fB = Fn985(m, dU, fA, 1, b4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, b4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, b4)
	a = m.M
	b = m.StepsLeft
bv:
	m.StepsLeft = b - 1
	fC = Fn1018(m, dV)
	a = m.M
	b = m.StepsLeft
	dX = 25925896
	m.StepsLeft = b - 1
	fD = Fn985(m, dV, fC, 1, dX)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[25])) = fy
	*(*int32)(unsafe.Add(a, _consts[24])) = fx
	if base.B2i32(dW == 0) == 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = dE
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 252
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	m.StepsLeft = b - 1
	dF = Fn1044(m, i+4472)
	a = m.M
	b = m.StepsLeft
	if dF != 0 {
		goto bs
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = -1953789045
	*(*int64)(unsafe.Add(a, uint32(l1))) = -8391460049216894069
	bU = *(*int32)(unsafe.Add(a, uint32(ai)+2936))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bU
	if bU != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(ai)+2936)) = l1
	fb = *(*int32)(unsafe.Add(a, uint32(ai)+2940))
	*(*int32)(unsafe.Add(a, uint32(ai)+2940)) = fb + 1
	bV = 0
	aj = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[27])))
	dG = aj & 128
	fc = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[28])))
	dH = aj & 15
	if dH == bV {
		bX = bV
		bY = bV
		goto i
	}
	dI = m.G1
	ak = dI + 52
	fd = *(*int32)(unsafe.Add(a, uint32(ak)+20))
	dJ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	if fd != dJ&1073741823 {
		b1 = 63
		goto j
	}
	if aj&3 != 1 {
		goto u
	}
	dK = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30])))
	if dK == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[30]))) = dK - 1
	b2 = 0
bA:
	if b2 == 0 {
		goto q
	}
	fg = m.G1
	dO = 40
	*(*int32)(unsafe.Add(a, uint32(fg+dO))) = b2
	dP = 8530192
	fh = m.G1
	fi = *(*int32)(unsafe.Add(a, uint32(fh+dO)))
	m.StepsLeft = b - 1
	dQ = Fn927(m, fi)
	a = m.M
	b = m.StepsLeft
	fj = *(*int32)(unsafe.Add(a, _consts[23]))
	if fj < 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	fk = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	dR = fk
bC:
	fl = *(*int32)(unsafe.Add(a, _consts[24]))
	fm = *(*int32)(unsafe.Add(a, _consts[25]))
	fn = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if fn == 0 {
		goto bD
	}
	m.StepsLeft = b - 1
	fo = Fn1018(m, dP)
	a = m.M
	b = m.StepsLeft
	b3 = 25925896
	m.StepsLeft = b - 1
	fp = Fn985(m, dP, fo, 1, b3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, b3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, b3)
	a = m.M
	b = m.StepsLeft
bD:
	m.StepsLeft = b - 1
	fq = Fn1018(m, dQ)
	a = m.M
	b = m.StepsLeft
	dS = 25925896
	m.StepsLeft = b - 1
	fr = Fn985(m, dQ, fq, 1, dS)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, dS)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[25])) = fm
	*(*int32)(unsafe.Add(a, _consts[24])) = fl
	if base.B2i32(dR == 0) == 0 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
v:
	an = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[32]))) = an
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[33]))) = an
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[34]))) = an
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[35]))) = an
	b6 = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[36]))) = b6
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[37]))) = b6
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[38]))) = b6
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[39]))) = 1152921504606846975
	dE = 252
	goto t
bG:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8609898
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8610313
	base.Wasm_trap_unreachable()
	for {
	}
am:
	dA = 1
	eU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(l0)+264)), base.Ui32(dA)))
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = eV
	y = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = y
	*(*uint8)(unsafe.Add(a, uint32(l1)+28)) = uint8(y)
	*(*int64)(unsafe.Add(a, uint32(l1)+12)) = 0
	eW = 65281
	*(*uint16)(unsafe.Add(a, uint32(l1)+8)) = uint16(eW)
	*(*int32)(unsafe.Add(a, uint32(l1))) = y
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+188))
	eY = *(*int32)(unsafe.Add(a, uint32(l1)+184))
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+180))
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)+176))
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)+172))
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)+168))
	e3 = *(*int32)(unsafe.Add(a, uint32(l1)+164))
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	base.MemoryFill(m, l1 - -64, y, int32(16192))
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = 252
	dC = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if base.B2i32(dC&dA == y)|(e3|e4|(e1|e2)|(eZ|e0|(eX|eY))) == y {
		goto bI
	}
	if dC&1 == 0 {
		goto v
	}
bJ:
	dD = *(*int32)(unsafe.Add(a, _consts[41]))
	e6 = base.I32_rem_u_s(l1+16384, dD)
	if e6 != 0 {
		goto bH
	}
	e7 = base.I32_rem_u_s(int32(1032192), dD)
	if e7 != 0 {
		goto bG
	}
	b5 = -1
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[33]))) = b5
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[34]))) = b5
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[35]))) = b5
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[32]))) = 1152921504606846975
	am = 0
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[36]))) = am
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[37]))) = am
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[38]))) = am
	*(*int64)(unsafe.Add(a, uint32(l1)+uint32(_consts[39]))) = am
	dE = 0
	goto t
bI:
	e5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dB)+2832))))
	if e5 == 0 {
		goto bJ
	}
	goto v
an:
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	*(*int32)(unsafe.Add(a, uint32(l1)+276)) = e8 + (af - bm)
	e9 = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = e9 + 4096
	goto ao
by:
	*(*int32)(unsafe.Add(a, uint32(bU)+16)) = l1
	goto bz
j:
	b2 = b1
	goto bA
i:
	dN = i + 4476
bK:
	s++
	if s&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[29])))
	fe = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(dN))), base.Ui32(bZ), base.Ui32(bX)))
	if bZ != fe {
		goto bK
	}
	b0 = 0
	if base.B2i32(dH == b0)|base.B2i32(dG == b0) == b0 {
		goto bL
	}
bM:
	al = 0
	if base.B2i32(fc == al)&base.B2i32(al <= bZ) != 0 {
		b1 = al
		goto j
	}
	ff = base.AtomicNotify(m, dN, int32(0), int32(1))
	b1 = al
	goto j
u:
	if dG != 0 {
		goto bN
	}
bO:
	dL = dJ << 1 & (aj << 29) >> 31 & 2147483647
	dM = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[42])))
	bW = *(*int32)(unsafe.Add(a, uint32(i)+uint32(_consts[43])))
	*(*int32)(unsafe.Add(a, uint32(dM))) = bW
	if bW == dI+124 {
		bX = dL
		bY = ak
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(bW-4))) = dM
	bX = dL
	bY = ak
	goto i
bN:
	*(*int32)(unsafe.Add(a, uint32(ak)+80)) = i + 4488
	goto bO
bL:
	*(*int32)(unsafe.Add(a, uint32(bY)+80)) = 0
	goto bM
bB:
	dR = 0
	goto bC
bE:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bF
bt:
	dW = 0
	goto bu
bw:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto bx
}
func Fn3786(m *base.Module, l0 int32, l1 int32) int32 {
	var E uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f9, e, d, F, ga, gb, cr, gc, gd, cs, ct, cu, cv, U, V, ge int32
	var h, aR, gf, G, cw, cx, W, cy, X, aS, cz, cA, aT, gg, cB, cC int32
	var cD, cE, aU, Y, aV, gh, cF, cG, cH, cI, Z, gi, gj, gk, cJ, gl int32
	var gm, gn, gp, gq, i, gr, H, gs, gt, cK, gu, gv, gw, gx, aW, gy int32
	var q, cL, j, aX, cM, cN, cO, cP, cQ, cR, cS, aY, cT, cU, gz, gA int32
	var cV, cW, aZ, cX, cY, aa, a0, cZ, c0, c1, c2, c3, c4, c5, a1, c6 int32
	var c7, gB, gC, c8, c9, a2, da, db, dc, dd, gD, de, ab, r, df, dg int32
	var gE, a3, a4, dh, ac, di, gF, gG, dj, dk, dl, dm, dn, do, dp, gH int32
	var dq, ad, s, dr, ds, gI, a5, a6, dt, ae, du, gJ, gK, dv, dw, dx int32
	var dy, dz, t, u, v, dA, gL, dB, gM, dC, dD, dE, f, a7, a8, dF int32
	var dG, dH, af, dI, dJ, a9, w, gN, gO, gP, gQ, dK, gR, gS, dL, dM int32
	var dN, dO, ba, gT, dP, bb, bc, bd, be, bf, dQ, dR, dS, bg, dT, bh int32
	var dU, bi, bj, bk, dV, dW, dX, bl, dY, bm, gU, dZ, d0, bn, bo, d1 int32
	var bp, d2, gV, bq, I, br, d3, ag, d4, d5, bs, x, ah, gW, y, gX int32
	var gY, gZ, g0, d6, g1, g2, d7, d8, d9, ea, bt, g3, eb, bu, g4, bv int32
	var bw, bx, by, ec, ed, ee, bz, ef, bA, eg, bB, bC, bD, eh, ei, ej int32
	var bE, ek, bF, bG, bH, bI, g5, el, ai, em, en, eo, aj, ep, g6, bJ int32
	var eq, g7, er, es, et, g8, bK, eu, g9, ev, ew, ha, ex, p, bL, J int32
	var ey, hb, hc, hd, ez, he, hf, hg, hh, eA, hi, hj, K, L, z, hk int32
	var hl, hm, hn, ho, eB, eC, eD, eE, eF, ak, eG, eH, eI, eJ, bM, eK int32
	var eL, bN, eM, bO, bP, eN, hp, eO, hq, hr, eP, eQ, hs, ht, eR, eS int32
	var hu, bQ, eT, eU, hv, eV, eW, eX, eY, eZ, al, e0, e1, e2, e3, bR int32
	var e4, e5, bS, e6, bT, bU, e7, hw, e8, A, B, C, hx, hy, e9, hz int32
	var c, am, fa, fb, fc, an, fd, hA, bV, fe, hB, ff, fg, fh, hC, bW int32
	var fi, hD, fj, fk, fl, hE, hF, g, fm, hG, hH, hI, fn, hJ, fo, fp int32
	var hK, fq, fr, hL, hM, hN, ao, ap, D, fs, hO, aq, hP, ar, ft, bX int32
	var hQ, N, hR, as, hS, hT, at, bY, bZ, b0, hU, hV, b1, O, au, av int32
	var b2, hW, hX, hY, aw, fu, ax, fv, hZ, fw, fx, fy, h0, h1, fz, h2 int32
	var h3, k, fA, h4, h5, h6, h7, h8, b3, fB, h9, ia, ib, b4, ic, id int32
	var b5, fC, fD, ie, ig, ih, ii, ij, b6, fE, ik, fF, ay, il, az, fG int32
	var b7, im, P, in, aA, io, ip, aB, b8, b9, ca, iq, ir, cb, Q, aC int32
	var aD, cc, is, it, iu, aE, fH, aF, fI, iv, fJ, fK, fL, iw, ix, fM int32
	var iy, iz, l, fN, iA, iB, iC, iD, iE, cd, fO, iF, iG, iH, ce, iI int32
	var iJ, cf, fP, fQ, iK, aG, iL, aH, fR, cg, iM, R, iN, aI, iO, iP int32
	var aJ, ch, ci, cj, iQ, iR, ck, S, aK, aL, cl, iS, iT, iU, aM, fS int32
	var aN, fT, iV, fU, fV, fW, iW, iX, fX, iY, iZ, n, fY, i0, i1, i2 int32
	var i3, i4, cm, fZ, i5, i6, i7, cn, i8, i9, co, f0, f1, ja, T, f2 int32
	var jb, jc, jd, f3, je, jf, f4, jg, jh, f5, ji, jj, jk, jl, o int32
	var f6, jm, jn, jo, cp, cq, jp, jq, aO, aP, jr, aQ, f7, js, jt, ju int64
	var f8, jv int64
	_, _, _, _, _, _, _ = gv, h3, ic, iz, iI, iZ, i8
	f9 = m.G0
	e = f9 - 16
	m.G0 = e
	d = *(*int32)(unsafe.Add(a, uint32(l1)))
	if d&520 == 512 {
		goto U
	}
	cs = 192
	ct = d & cs
	if ct == cs {
		goto V
	}
	cu = 37
W:
	if d&8 != 0 {
		U = cu
		goto t
	}
	if ct == 192 {
		U = 43
		goto t
	}
	if d&1008 == 272 {
		goto X
	}
	cv = 44
Y:
	U = cv
t:
	V = l1 - 8
	ge = *(*int32)(unsafe.Add(a, uint32(V)))
	h = *(*int32)(unsafe.Add(a, uint32(ge&-4)))
	if d&41008 != 8208 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gf = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[44])))
	if gf == 0 {
		goto c
	}
	G = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[45])))
	cw = -2
	cx = l1 * -480352335
	if uint32(cx) <= 1 {
		goto Z
	}
	W = cx & cw
aa:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+uint32(_consts[46]))))
	X = int32(uint32(W) >> (uint(cy) % 32))
	aS = *(*int32)(unsafe.Add(a, uint32(G+X<<2)))
	if aS == 0 {
		goto c
	}
	cz = 32 - cy
	if G != 0 {
		goto ab
	}
	cA = 0
ac:
	aT = G + cA<<2
	if W == aS&-2 {
		goto ad
	}
ae:
	cB = -1
	cC = int32(int64(cB<<(uint(cz)%32)) ^ int64(cB))
	cD = cC & (X + 1)
	cE = *(*int32)(unsafe.Add(a, uint32(G+cD<<2)))
	if cE == 0 {
		goto c
	}
	aU = 2
	Y = cD
	aV = cE
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if W == aV&-2 {
		goto ag
	}
ah:
	cF = (aU + Y) & cC
	cG = *(*int32)(unsafe.Add(a, uint32(G+cF<<2)))
	if cG != 0 {
		aU = aU + 1
		Y = cF
		aV = cG
		goto af
	}
c:
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+82)))
	if gl != 0 {
		goto u
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1308)))
	if gm != 1 {
		goto u
	}
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+152))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l1&-1048576)+9)))
	if uint32(gp) < uint32(l1&1048575|gq<<20) {
		goto n
	}
u:
	if d&32784 != 16 {
		goto n
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if 499 < uint32(i) {
		goto n
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if gr != 0 {
		goto ai
	}
n:
	m.StepsLeft = b - 1
	H = Fn3787(m, l0, l1, h, U)
	a = m.M
	b = m.StepsLeft
	gs = *(*int32)(unsafe.Add(a, uint32(H&-1048576)))
	if gs != 0 {
		c = H
		goto g
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l1)))
	cK = -40961
	gu = gt & cK
	gv = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(gu))
	gw = *(*int32)(unsafe.Add(a, uint32(H)))
	gx = gw & cK
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(H))), uint32(gx))
	c = H
g:
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	fa = am & 1016
	if base.B2i32(fa == 272)|base.B2i32(am&4208 != 16) != 0 {
		goto o
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if fb == 0 {
		goto p
	}
	fc = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	an = *(*int32)(unsafe.Add(a, uint32(fb)+256))
	fd = *(*int32)(unsafe.Add(a, uint32(an)+12))
	if fd != 0 {
		goto aj
	}
ak:
	fh = *(*int32)(unsafe.Add(a, uint32(an)+84))
	if fh == 0 {
		goto p
	}
	hC = *(*int32)(unsafe.Add(a, uint32(an)+80))
	bW = hC
	fi = fh << 2
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hD = *(*int32)(unsafe.Add(a, uint32(bW)))
	if uint32(fc-hD) <= 1048575 {
		goto o
	}
	fj = 4
	fk = fi - fj
	if fk != 0 {
		bW = bW + fj
		fi = fk
		goto al
	}
p:
	if fa == 144 {
		goto am
	}
	fl = 4
an:
	hE = *(*int32)(unsafe.Add(a, uint32(l1+fl)))
	f8 = base.I64_extend_i32_u(hE << (uint(int32(uint32(am^-1)>>10)&1) % 32))
ao:
	jv = *(*int64)(unsafe.Add(a, uint32(h)+1392))
	*(*int64)(unsafe.Add(a, uint32(h)+1392)) = f8 + jv
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if hF&32 != 0 {
		goto ap
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if f4&16 != 0 {
		goto aq
	}
	ji = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jj = c | 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(jj))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ji
ar:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if jk&16 != 0 {
		o = c
		goto b
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = jl
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = l1
	o = c
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return o
as:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
U:
	F = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if d&16 == 0 {
		gc = *(*int32)(unsafe.Add(a, uint32(F)+8))
		gd = F | 1
		atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(gd))
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = gc
		o = F
		goto b
	}
	ga = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gb = F | 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(gb))
	if d&64 != 0 {
		goto at
	}
	cr = ga
au:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cr
	o = F
	goto b
at:
	cr = l1 + 8
	goto au
V:
	cu = 36
	goto W
X:
	cv = 35
	goto Y
Z:
	W = cw
	goto aa
ab:
	cA = int32(1) << (uint(cz) % 32)
	goto ac
v:
	if uint32(cI) < 2 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(aT+cH<<3)+4))
	if Z == 0 {
		goto c
	}
	gi = *(*int32)(unsafe.Add(a, uint32(Z)))
	if (gi^d)&1024 != 0 {
		goto c
	}
	gj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	gk = Z | 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(gk))
	if d&64 != 0 {
		goto av
	}
	cJ = gj
aw:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cJ
	o = Z
	goto b
ad:
	gg = *(*int32)(unsafe.Add(a, uint32(aT+X<<3)))
	if gg == l1 {
		cH = X
		cI = aS
		goto v
	}
	goto ae
ag:
	gh = *(*int32)(unsafe.Add(a, uint32(aT+Y<<3)))
	if gh == l1 {
		cH = Y
		cI = aV
		goto v
	}
	goto ah
av:
	cJ = l1 + 8
	goto aw
ai:
	aW = d & -40961
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(aW))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if gy != 0 {
		goto ax
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
f:
	u = l0 + 48
	v = l1 & -1048576
	dA = *(*int32)(unsafe.Add(a, uint32(v)))
	if dA == 0 {
		goto ay
	}
	gL = *(*int32)(unsafe.Add(a, uint32(V)))
	dB = gL & -4
az:
	gM = *(*int32)(unsafe.Add(a, uint32(dB)))
	dC = -1640531527
	dD = 5
	dE = (base.I32_rotl((gM^base.I32_rotl(t*dC, dD))*dC, dD) ^ aW) * -480352335
	if uint32(dE) <= 1 {
		goto aA
	}
	f = dE & -2
aB:
	a7 = 0
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if a8 == a7 {
		goto aC
	}
	f6 = *(*int64)(unsafe.Add(a, uint32(u)))
	dF = base.I32_wrap_i64(f6) & 255
	dG = int32(uint32(f) >> (uint(dF) % 32))
	dH = 2
	af = a8 + dG<<(uint(dH)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = af
	dI = 32 - dF
	dJ = af + int32(1)<<(uint(dI)%32)<<(uint(dH)%32)
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = dJ
	a9 = *(*int32)(unsafe.Add(a, uint32(af)))
	if a9 == 0 {
		goto aD
	}
	if a9&-2 != f {
		goto d
	}
	w = *(*int32)(unsafe.Add(a, uint32(dJ)))
	gN = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if gN != i {
		goto d
	}
	gO = *(*int32)(unsafe.Add(a, uint32(w)))
	if gO != aW {
		goto d
	}
	gP = *(*int32)(unsafe.Add(a, uint32(w&-1048576)+32))
	if dA != 0 {
		goto aE
	}
	dK = v + 32
aF:
	gR = *(*int32)(unsafe.Add(a, uint32(dK)))
	if gP != gR {
		goto d
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	dL = 192
	dM = d & dL
	if dM == dL {
		goto aG
	}
	dN = 37
aH:
	if d&8 != 0 {
		ba = dN
		goto w
	}
	if dM == 192 {
		ba = 43
		goto w
	}
	if d&1008 == 272 {
		goto aI
	}
	dO = 44
aJ:
	ba = dO
w:
	if ba != gS {
		goto d
	}
	gT = *(*int32)(unsafe.Add(a, uint32(w)+8))
	dP = d & 64
	if dP != 0 {
		goto aK
	}
	bb = gT
aL:
	if dP != 0 {
		goto aM
	}
	bc = cL
aN:
	if d&1024 != 0 {
		goto aO
	}
	dU = i << 1
	bi = 0
	if dU == bi {
		bm = bi
		goto x
	}
	bj = bb
	bk = bc
	dV = dU
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if dW == dX {
		goto aQ
	}
	bm = dW - dX
x:
	if bm != 0 {
		goto d
	}
aR:
	jn = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aQ = jn
y:
	bH = base.I32_wrap_i64(int64(uint64(aQ) >> 32))
	bI = base.I32_wrap_i64(aQ)
	if bI == 0 {
		K = bH
		L = a7
		goto q
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(bH)))
	if uint32(g5) < 2 {
		goto aS
	}
	el = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)))
	em = ai & 1016
	if base.B2i32(em == 272)|base.B2i32(ai&4208 != 16) != 0 {
		goto r
	}
	en = *(*int32)(unsafe.Add(a, uint32(v)))
	if en == 0 {
		goto s
	}
	eo = *(*int32)(unsafe.Add(a, uint32(q)))
	aj = *(*int32)(unsafe.Add(a, uint32(en)+256))
	ep = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	if ep != 0 {
		goto aT
	}
aU:
	et = *(*int32)(unsafe.Add(a, uint32(aj)+84))
	if et == 0 {
		goto s
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(aj)+80))
	bK = g8
	eu = et << 2
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(bK)))
	if uint32(eo-g9) <= 1048575 {
		goto r
	}
	ev = 4
	ew = eu - ev
	if ew != 0 {
		bK = bK + ev
		eu = ew
		goto aV
	}
s:
	ha = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if em == 144 {
		goto aW
	}
	ex = el
aX:
	f7 = base.I64_extend_i32_u(ex << (uint(int32(uint32(ai^-1)>>10)&1) % 32))
aY:
	p = *(*int32)(unsafe.Add(a, uint32(bI)))
	js = *(*int64)(unsafe.Add(a, uint32(h)+1368))
	*(*int64)(unsafe.Add(a, uint32(h)+1368)) = js + 1
	jt = *(*int64)(unsafe.Add(a, uint32(h)+1376))
	*(*int64)(unsafe.Add(a, uint32(h)+1376)) = jt + base.I64_extend_i32_u(el)
	ju = *(*int64)(unsafe.Add(a, uint32(h)+1384))
	*(*int64)(unsafe.Add(a, uint32(h)+1384)) = ju + f7
	bL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bL&32 != 0 {
		goto aZ
	}
	if bL&16 != 0 {
		goto a0
	}
	hi = *(*int32)(unsafe.Add(a, uint32(p)+8))
	hj = p | 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(hj))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = hi
	o = p
	goto b
z:
	if uint32(i) <= uint32(s) {
		t = ad
		goto f
	}
	dr = 1
	ds = s + dr
	if (i-s)&dr != 0 {
		goto a1
	}
	a5 = ad
	a6 = s
a2:
	if ds == i {
		t = a5
		goto f
	}
	dt = a5
	ae = a6 + j
	du = i - a6
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(ae+1))))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	dv = 5
	dw = -1640531527
	dx = (gJ ^ base.I32_rotl((gK^base.I32_rotl(dt, dv))*dw, dv)) * dw
	dy = 2
	dz = du - dy
	if dz != 0 {
		dt = dx
		ae = ae + dy
		du = dz
		goto a3
	}
	t = dx
	goto f
A:
	ad = dq
	s = (aX-1)&-4 + 4
	goto z
B:
	gH = *(*int32)(unsafe.Add(a, uint32(dp+j)))
	dq = (gH ^ base.I32_rotl(do, int32(5))) * -1640531527
	goto A
a4:
	if cQ&cP == 0 {
		dq = aZ
		goto A
	}
	do = aZ
	dp = cX
	goto B
C:
	if uint32(aa) <= uint32(r) {
		t = ab
		goto f
	}
	df = 1
	dg = r + df
	if r&df != 0 {
		goto a5
	}
	a3 = ab
	a4 = r
a6:
	if dg == aa {
		t = a3
		goto f
	}
	dh = a3
	ac = a4 + j
	di = a4 - aa
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(ac+1))))
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	dj = 5
	dk = -1640531527
	dl = (gF ^ base.I32_rotl((gG^base.I32_rotl(dh, dj))*dk, dj)) * dk
	dm = 2
	dn = di + dm
	if dn != 0 {
		dh = dl
		ac = ac + dm
		di = dn
		goto a7
	}
	t = dl
	goto f
D:
	ab = de
	r = (a0-1)&-4 + 4
	goto C
E:
	gD = *(*int32)(unsafe.Add(a, uint32(dd+j)))
	de = (gD ^ base.I32_rotl(dc, int32(5))) * -1640531527
	goto D
a8:
	if c3&c2 == 0 {
		de = a2
		goto D
	}
	dc = a2
	dd = da
	goto E
ax:
	q = l1 + 8
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d&64 != 0 {
		goto a9
	}
	j = cL
ba:
	if d&1024 != 0 {
		goto bb
	}
	aa = i << 1
	a0 = aa & 1020
	if a0 == 0 {
		goto bc
	}
	c0 = int32(uint32(a0-1) >> 2)
	if c0 == 0 {
		goto bd
	}
	c2 = 1
	c3 = c0 + c2
	c4 = 0
	c5 = c4
	a1 = c4
	c6 = c3 & 2147483646
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = a1 + j
	gB = *(*int32)(unsafe.Add(a, uint32(c7+4)))
	gC = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = 5
	c9 = -1640531527
	a2 = (gB ^ base.I32_rotl((gC^base.I32_rotl(c5, c8))*c9, c8)) * c9
	da = a1 + 8
	db = c6 - 2
	if db != 0 {
		c5 = a2
		a1 = da
		c6 = db
		goto be
	}
	goto a8
a9:
	j = q
	goto ba
bb:
	aX = i & 508
	if aX == 0 {
		goto bf
	}
	cN = int32(uint32(aX-1) >> 2)
	if cN == 0 {
		goto bg
	}
	cP = 1
	cQ = cN + cP
	cR = 0
	cS = cR
	aY = cR
	cT = cQ & 2147483646
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cU = aY + j
	gz = *(*int32)(unsafe.Add(a, uint32(cU+4)))
	gA = *(*int32)(unsafe.Add(a, uint32(cU)))
	cV = 5
	cW = -1640531527
	aZ = (gz ^ base.I32_rotl((gA^base.I32_rotl(cS, cV))*cW, cV)) * cW
	cX = aY + 8
	cY = cT - 2
	if cY != 0 {
		cS = aZ
		aY = cX
		cT = cY
		goto bh
	}
	goto a4
bf:
	cM = 0
	ad = cM
	s = cM
	goto z
bg:
	cO = 0
	do = cO
	dp = cO
	goto B
bc:
	cZ = 0
	ab = cZ
	r = cZ
	goto C
bd:
	c1 = 0
	dc = c1
	dd = c1
	goto E
a5:
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(r+j))))
	a3 = (gE ^ base.I32_rotl(ab, int32(5))) * -1640531527
	a4 = dg
	goto a6
a1:
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(s+j))))
	a5 = (gI ^ base.I32_rotl(ad, int32(5))) * -1640531527
	a6 = ds
	goto a2
ay:
	dB = v + 32
	goto az
aA:
	f = -2
	goto aB
q:
	m.StepsLeft = b - 1
	z = Fn3787(m, l0, l1, h, U)
	a = m.M
	b = m.StepsLeft
	hk = *(*int32)(unsafe.Add(a, uint32(z)))
	hl = *(*int32)(unsafe.Add(a, uint32(l1)))
	if hk != hl {
		c = z
		goto g
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if hm == 0 {
		goto as
	}
	if f != 0 {
		goto bi
	}
bj:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if e9 != 0 {
		goto bk
	}
bl:
	hz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+72)) = uint8(hz)
	c = z
	goto g
aC:
	K = 0
	L = a7
	goto q
aD:
	jm = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aQ = jm
	goto y
d:
	gU = 0
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(gU)
	dZ = -1
	jo = *(*int64)(unsafe.Add(a, uint32(e)))
	d0 = af
	bn = a9
	bo = 1
	d1 = dG
	bp = a8
	d2 = 0
	cp = f6
	cq = jo
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d2 != 0 {
		bq = e
		I = bp
		aO = cp
		aP = cq
		br = 1
		goto F
	}
	if bn == 1 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(d0))) = bn | 1
	jq = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bq = e + 8
	I = gV
	aO = jq
	aP = cq
	br = 0
F:
	d3 = (bo + d1) & int32(int64(dZ<<(uint(dI)%32))^int64(dZ))
	ag = I + d3<<2
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ag
	if I != 0 {
		goto bo
	}
	d4 = 0
bp:
	d5 = ag + d4<<2
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = d5
	bs = *(*int32)(unsafe.Add(a, uint32(ag)))
	if bs == 0 {
		bG = bq
		goto G
	}
	if bs&-2 != f {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(d5)))
	ah = *(*int32)(unsafe.Add(a, uint32(x)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ah != gW {
		goto e
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	gX = *(*int32)(unsafe.Add(a, uint32(l1)))
	if y != gX {
		goto e
	}
	gY = *(*int32)(unsafe.Add(a, uint32(x&-1048576)+32))
	gZ = *(*int32)(unsafe.Add(a, uint32(v)))
	if gZ != 0 {
		goto bq
	}
	d6 = v + 32
br:
	g1 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if gY != g1 {
		goto e
	}
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(x&-4096)+4)))
	d7 = 192
	d8 = y & d7
	if d8 == d7 {
		goto bs
	}
	d9 = 37
bt:
	if y&8 != 0 {
		bt = d9
		goto H
	}
	if d8 == 192 {
		bt = 43
		goto H
	}
	if y&1008 == 272 {
		goto bu
	}
	ea = 44
bv:
	bt = ea
H:
	if bt != g2 {
		goto e
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	eb = y & 64
	if eb != 0 {
		goto bw
	}
	bu = g3
bx:
	g4 = *(*int32)(unsafe.Add(a, uint32(q)))
	if eb != 0 {
		goto by
	}
	bv = g4
bz:
	if y&1024 != 0 {
		goto bA
	}
	eg = ah << 1
	bB = 0
	if eg == bB {
		bF = bB
		goto I
	}
	bC = bu
	bD = bv
	eh = eg
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	if ei == ej {
		goto bC
	}
	bF = ei - ej
I:
	if bF != 0 {
		goto e
	}
	bG = e + 8
G:
	*(*int64)(unsafe.Add(a, uint32(e))) = aP
	jr = *(*int64)(unsafe.Add(a, uint32(bG)))
	aQ = jr
	goto y
aE:
	gQ = *(*int32)(unsafe.Add(a, uint32(V)))
	dK = gQ & -4
	goto aF
aG:
	dN = 36
	goto aH
aI:
	dO = 35
	goto aJ
aK:
	bb = w + 8
	goto aL
aM:
	bc = q
	goto aN
aO:
	bd = 0
	if i == bd {
		bh = bd
		goto J
	}
	be = bb
	bf = bc
	dQ = i
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if dR == dS {
		goto bE
	}
	bh = dR - dS
J:
	if bh == 0 {
		goto aR
	}
	goto d
bE:
	bg = 1
	dT = dQ - bg
	if dT != 0 {
		be = be + bg
		bf = bf + bg
		dQ = dT
		goto bD
	}
	bh = bd
	goto J
aQ:
	bl = 1
	dY = dV - bl
	if dY != 0 {
		bj = bj + bl
		bk = bk + bl
		dV = dY
		goto aP
	}
	bm = bi
	goto x
bn:
	jp = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bq = e
	I = bp
	aO = cp
	aP = jp
	br = 1
	goto F
bo:
	d4 = int32(1) << (uint(32-base.I32_wrap_i64(aO)&255) % 32)
	goto bp
e:
	d0 = ag
	bn = bs
	bo = bo + 1
	d1 = d3
	bp = I
	d2 = br
	cp = aO
	cq = aP
	goto bm
bq:
	g0 = *(*int32)(unsafe.Add(a, uint32(V)))
	d6 = g0 & -4
	goto br
bs:
	d9 = 36
	goto bt
bu:
	ea = 35
	goto bv
bw:
	bu = x + 8
	goto bx
by:
	bv = q
	goto bz
bA:
	bw = 0
	if ah == bw {
		bA = bw
		goto K
	}
	bx = bu
	by = bv
	ec = ah
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if ed == ee {
		goto bG
	}
	bA = ed - ee
K:
	if bA != 0 {
		goto e
	}
	bG = e + 8
	goto G
bG:
	bz = 1
	ef = ec - bz
	if ef != 0 {
		bx = bx + bz
		by = by + bz
		ec = ef
		goto bF
	}
	bA = bw
	goto K
bC:
	bE = 1
	ek = eh - bE
	if ek != 0 {
		bC = bC + bE
		bD = bD + bE
		eh = ek
		goto bB
	}
	bF = bB
	goto I
aS:
	K = bH
	L = bI
	goto q
r:
	if ai&4096 == 0 {
		f7 = 0
		goto aY
	}
	goto s
aT:
	g6 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	bJ = g6
	eq = ep << 2
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if uint32(eo-g7) <= 1048575 {
		goto r
	}
	er = 4
	es = eq - er
	if es != 0 {
		bJ = bJ + er
		eq = es
		goto bH
	}
	goto aU
aW:
	ex = ha
	goto aX
aZ:
	J = l1
bI:
	E++
	if E&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	if ey&1 != 0 {
		goto bJ
	}
	if ey&32 == 0 {
		goto L
	}
	ez = 12
bK:
	he = *(*int32)(unsafe.Add(a, uint32(ez+J)))
	J = he
	goto bI
bL:
	hf = p | 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(hf))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = J
	o = p
	goto b
L:
	goto bL
bJ:
	hb = 0
	hc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(hc&-8))))
	if hd&32 == hb {
		goto L
	}
	ez = 8
	goto bK
a0:
	hg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	hh = p | 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(hh))
	if bL&64 != 0 {
		goto bM
	}
	eA = hg
bN:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = eA
	o = p
	goto b
bM:
	eA = q
	goto bN
bi:
	if L == 0 {
		goto bO
	}
	hq = *(*int32)(unsafe.Add(a, uint32(K)))
	if hq == 1 {
		goto bP
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	hs = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	eR = 32 - ht
	eS = int32(1) << (uint(eR) % 32)
	hu = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if hu != 0 {
		goto bQ
	}
	bQ = 0
bR:
	if uint32(eQ+hs) < uint32(int32(uint32(bQ*3)>>2)) {
		A = K
		B = L
		C = f
		goto h
	}
	eT = 2
	if uint32(eQ) < uint32(int32(uint32(bQ)>>(uint(eT)%32))) {
		goto bS
	}
	eU = eS
bT:
	m.StepsLeft = b - 1
	hv = Fn1135(m, u, eU)
	a = m.M
	b = m.StepsLeft
	if hv == 2 {
		goto M
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	eW = 32 - eV
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	eY = int32(uint32(f) >> (uint(eV) % 32))
	eZ = 2
	al = eX + eY<<(uint(eZ)%32)
	e0 = *(*int32)(unsafe.Add(a, uint32(al)))
	if uint32(e0) < uint32(eZ) {
		goto bU
	}
	e2 = -1
	e3 = al
	bR = 1
	e4 = e0
	e5 = eY
bV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4 | bS
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bT = (bR + e5) & int32(int64(e2<<(uint(eW)%32))^int64(e2))
	bU = e6 + bT<<2
	e7 = *(*int32)(unsafe.Add(a, uint32(bU)))
	if uint32(bS) < uint32(e7) {
		e3 = bU
		bR = bR + bS
		e4 = e7
		e5 = bT
		goto bV
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	e8 = 2
	A = bU
	B = e6 + int32(1)<<(uint(32-hw)%32)<<(uint(e8)%32) + bT<<(uint(e8)%32)
	C = f
h:
	*(*int32)(unsafe.Add(a, uint32(A))) = C
	*(*int32)(unsafe.Add(a, uint32(B))) = z
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = hx + 1
	c = z
	goto g
M:
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if hy == 0 {
		c = z
		goto g
	}
	goto bj
bO:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	m.StepsLeft = b - 1
	ho = Fn1135(m, u, int32(1)<<(uint(32-hn)%32))
	a = m.M
	b = m.StepsLeft
	if ho == 2 {
		goto M
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	eC = 32 - eB
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	eE = int32(uint32(f) >> (uint(eB) % 32))
	eF = 2
	ak = eD + eE<<(uint(eF)%32)
	eG = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(eG) < uint32(eF) {
		goto bW
	}
	eI = -1
	eJ = ak
	bM = 1
	eK = eG
	eL = eE
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = 1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = eK | bN
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	bO = (bM + eL) & int32(int64(eI<<(uint(eC)%32))^int64(eI))
	bP = eM + bO<<2
	eN = *(*int32)(unsafe.Add(a, uint32(bP)))
	if uint32(bN) < uint32(eN) {
		eJ = bP
		bM = bM + bN
		eK = eN
		eL = bO
		goto bX
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	eO = 2
	A = bP
	B = eM + int32(1)<<(uint(32-hp)%32)<<(uint(eO)%32) + bO<<(uint(eO)%32)
	C = f
	goto h
bW:
	if eD != 0 {
		goto bY
	}
	eH = 0
bZ:
	A = ak
	B = ak + eH<<2
	C = f
	goto h
bY:
	eH = int32(1) << (uint(eC) % 32)
	goto bZ
bP:
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	eP = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = hr - eP
	A = K
	B = L
	C = f | eP
	goto h
bQ:
	bQ = eS
	goto bR
bS:
	eU = eT << (uint(eR) % 32)
	goto bT
bU:
	if eX != 0 {
		goto b0
	}
	e1 = 0
b1:
	A = al
	B = al + e1<<2
	C = f
	goto h
b0:
	e1 = int32(1) << (uint(eW) % 32)
	goto b1
bk:
	m.StepsLeft = b - 1
	Fn1062(m, e9)
	a = m.M
	b = m.StepsLeft
	goto bl
o:
	if am&4096 == 0 {
		f8 = 0
		goto ao
	}
	goto p
aj:
	hA = *(*int32)(unsafe.Add(a, uint32(an)+8))
	bV = hA
	fe = fd << 2
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hB = *(*int32)(unsafe.Add(a, uint32(bV)))
	if uint32(fc-hB) <= 1048575 {
		goto o
	}
	ff = 4
	fg = fe - ff
	if fg != 0 {
		bV = bV + ff
		fe = fg
		goto b2
	}
	goto ak
am:
	fl = 12
	goto an
ap:
	g = l1
b3:
	E++
	if E&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if fm&1 != 0 {
		goto b4
	}
	if fm&32 == 0 {
		goto b5
	}
	fn = 12
b6:
	hJ = *(*int32)(unsafe.Add(a, uint32(fn+g)))
	g = hJ
	goto b3
i:
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(ao)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = D
	fs = c & -1048576
	hO = *(*int32)(unsafe.Add(a, uint32(fs)))
	if hO != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(D&-1048576)))
	if aq == 0 {
		goto j
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aq)+240))
	if c == hP {
		goto j
	}
	ar = c & -4096
	ft = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	if ft == 25952916 {
		goto b7
	}
	fC = ft
b8:
	fD = fC + int32(uint32(c)>>6)&60
	ie = *(*int32)(unsafe.Add(a, uint32(fD)+8))
	*(*int32)(unsafe.Add(a, uint32(fD)+8)) = int32(int64(ie) | int64(int32(1)<<(uint(int32(uint32(c)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(aq)+240)) = c
j:
	if D == g {
		goto a
	}
	ig = *(*int32)(unsafe.Add(a, uint32(c)))
	ih = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ii = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ij = 0
	b6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	fE = b6 & -8
	ik = *(*int32)(unsafe.Add(a, uint32(fE)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fE
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ik + (ih - ii)
	fF = *(*int32)(unsafe.Add(a, uint32(fs)))
	if ig&1024 == ij {
		goto b9
	}
	if fF != 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b6&-1048576)))
	if aG == 0 {
		goto a
	}
	iL = *(*int32)(unsafe.Add(a, uint32(aG)+240))
	if c == iL {
		goto a
	}
	aH = c & -4096
	fR = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if fR == 25952916 {
		goto ca
	}
	f0 = fR
cb:
	f1 = f0 + int32(uint32(c)>>6)&60
	ja = *(*int32)(unsafe.Add(a, uint32(f1)+8))
	*(*int32)(unsafe.Add(a, uint32(f1)+8)) = int32(int64(ja) | int64(int32(1)<<(uint(int32(uint32(c)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(aG)+240)) = c
a:
	T = l1
cc:
	E++
	if E&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	if f2&1 != 0 {
		goto cd
	}
	if f2&32 == 0 {
		goto N
	}
	f3 = 12
ce:
	je = *(*int32)(unsafe.Add(a, uint32(f3+T)))
	T = je
	goto cc
cf:
	m.StepsLeft = b - 1
	hN = Fn3786(m, l0, g)
	a = m.M
	b = m.StepsLeft
	ao = fr
	ap = fq
	D = hN
	goto i
cg:
	hM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	ao = fp
	ap = fo
	D = hM & -8
	goto i
b5:
	fq = l0 + 83
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(g&-1048576)+8)))
	if hL == 4 {
		goto cf
	}
	ao = fr
	ap = fq
	D = g
	goto i
ch:
	fo = l0 + 83
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+83)))
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(g&-1048576)+8)))
	if hK == 4 {
		goto cg
	}
	ao = fp
	ap = fo
	D = g
	goto i
b4:
	hG = 0
	hH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(hH&-8))))
	if hI&32 == hG {
		goto ch
	}
	fn = 8
	goto b6
b7:
	bX = aq + 232
	hQ = *(*int32)(unsafe.Add(a, uint32(ar&-1048576)+32))
	N = *(*int32)(unsafe.Add(a, uint32(hQ)))
	hR = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[47])))
	if hR == 0 {
		goto ci
	}
	as = *(*int32)(unsafe.Add(a, uint32(bX)))
	hS = *(*int32)(unsafe.Add(a, uint32(as)+32))
	if uint32(hS) <= 71 {
		goto cj
	}
	at = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if at == 0 {
		goto O
	}
	bY = *(*int32)(unsafe.Add(a, uint32(at)+4))
	bZ = (0-bY)&7 + bY
	b0 = bZ + 72
	hU = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if base.B2i32(uint32(hU) < uint32(b0))|base.B2i32(uint32(b0) < uint32(bY)) != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = b0
	if bZ != 0 {
		O = bZ
		goto ck
	}
O:
	m.StepsLeft = b - 1
	hV = Fn2611(m, as, 72)
	a = m.M
	b = m.StepsLeft
	b1 = hV
cl:
	if b1 == 0 {
		goto cm
	}
	O = b1
ck:
	*(*int32)(unsafe.Add(a, uint32(O))) = ar
	base.MemoryFill(m, O+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = O
	au = *(*int32)(unsafe.Add(a, uint32(bX)))
	av = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if av != 0 {
		goto cn
	}
co:
	hX = *(*int32)(unsafe.Add(a, uint32(au)+12))
	if hX == 0 {
		goto k
	}
	hY = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = hY
P:
	fu = 0
	if aw != 0 {
		goto cp
	}
	fy = fu
cq:
	h0 = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if uint32(fy) < uint32(h0) {
		goto k
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[48]))))
	if h1 == 0 {
		goto cr
	}
cs:
	k = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[49])))
	fA = *(*int32)(unsafe.Add(a, uint32(k)+144))
	h4 = *(*int32)(unsafe.Add(a, uint32(fA)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+968))
	if h5 == 3 {
		goto k
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(k)+204))
	if h6 != 99 {
		goto k
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k)+208)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	b3 = h8 - 1
	fB = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(fB) <= uint32(b3) {
		goto ct
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	ia = *(*int32)(unsafe.Add(a, uint32(h9+b3<<2)))
	*(*int32)(unsafe.Add(a, uint32(k)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(k))) = ia - -1048576
	ib = *(*int32)(unsafe.Add(a, uint32(fA)))
	b4 = *(*int32)(unsafe.Add(a, uint32(ib)+68))
	ic = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(b4)+1260)), base.Ui32(int32(1))))
	id = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b4)+1276)), uint32(id))
	m.StepsLeft = b - 1
	Fn7353(m, b4)
	a = m.M
	b = m.StepsLeft
k:
	b5 = O
cu:
	if b5 == 0 {
		goto j
	}
	fC = b5
	goto b8
ci:
	b5 = 0
	goto cu
ct:
	m.StepsLeft = b - 1
	Fn10874(m, b3, fB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	m.StepsLeft = b - 1
	hT = Fn2612(m, as, 72)
	a = m.M
	b = m.StepsLeft
	b1 = hT
	goto cl
cn:
	b2 = *(*int32)(unsafe.Add(a, uint32(au)))
	if b2 != av {
		aw = b2
		goto P
	}
	hW = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if hW != av+16 {
		aw = b2
		goto P
	}
	goto co
cp:
	ax = aw
	fv = fu
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	fw = hZ + (fv - ax) - 16
	fx = *(*int32)(unsafe.Add(a, uint32(ax)))
	if fx != 0 {
		ax = fx
		fv = fw
		goto cv
	}
	fy = fw
	goto cq
cr:
	fz = 1
	*(*uint8)(unsafe.Add(a, uint32(N)+uint32(_consts[48]))) = uint8(fz)
	h2 = *(*int32)(unsafe.Add(a, uint32(N)+uint32(_consts[50])))
	h3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(h2)+2284)), base.Ui32(fz)))
	goto cs
b9:
	if fF != 0 {
		goto a
	}
	ay = *(*int32)(unsafe.Add(a, uint32(b6&-1048576)))
	if ay == 0 {
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(ay)+240))
	if c == il {
		goto a
	}
	az = c & -4096
	fG = *(*int32)(unsafe.Add(a, uint32(az)+16))
	if fG == 25952916 {
		goto cw
	}
	fP = fG
cx:
	fQ = fP + int32(uint32(c)>>6)&60
	iK = *(*int32)(unsafe.Add(a, uint32(fQ)+8))
	*(*int32)(unsafe.Add(a, uint32(fQ)+8)) = int32(int64(iK) | int64(int32(1)<<(uint(int32(uint32(c)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(ay)+240)) = c
	goto a
cw:
	b7 = ay + 232
	im = *(*int32)(unsafe.Add(a, uint32(az&-1048576)+32))
	P = *(*int32)(unsafe.Add(a, uint32(im)))
	in = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[47])))
	if in == 0 {
		goto cy
	}
	aA = *(*int32)(unsafe.Add(a, uint32(b7)))
	io = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	if uint32(io) <= 71 {
		goto cz
	}
	aB = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if aB == 0 {
		goto Q
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	b9 = (0-b8)&7 + b8
	ca = b9 + 72
	iq = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	if base.B2i32(uint32(iq) < uint32(ca))|base.B2i32(uint32(ca) < uint32(b8)) != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = ca
	if b9 != 0 {
		Q = b9
		goto cA
	}
Q:
	m.StepsLeft = b - 1
	ir = Fn2611(m, aA, 72)
	a = m.M
	b = m.StepsLeft
	cb = ir
cB:
	if cb == 0 {
		goto cC
	}
	Q = cb
cA:
	*(*int32)(unsafe.Add(a, uint32(Q))) = az
	base.MemoryFill(m, Q+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = Q
	aC = *(*int32)(unsafe.Add(a, uint32(b7)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if aD != 0 {
		goto cD
	}
cE:
	it = *(*int32)(unsafe.Add(a, uint32(aC)+12))
	if it == 0 {
		goto l
	}
	iu = *(*int32)(unsafe.Add(a, uint32(aC)))
	aE = iu
R:
	fH = 0
	if aE != 0 {
		goto cF
	}
	fL = fH
cG:
	iw = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if uint32(fL) < uint32(iw) {
		goto l
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[48]))))
	if ix == 0 {
		goto cH
	}
cI:
	l = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[49])))
	fN = *(*int32)(unsafe.Add(a, uint32(l)+144))
	iA = *(*int32)(unsafe.Add(a, uint32(fN)))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+968))
	if iB == 3 {
		goto l
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l)+204))
	if iC != 99 {
		goto l
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l)+208)) = iD
	iE = *(*int32)(unsafe.Add(a, uint32(l)+20))
	cd = iE - 1
	fO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(fO) <= uint32(cd) {
		goto cJ
	}
	iF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	iG = *(*int32)(unsafe.Add(a, uint32(iF+cd<<2)))
	*(*int32)(unsafe.Add(a, uint32(l)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(l))) = iG - -1048576
	iH = *(*int32)(unsafe.Add(a, uint32(fN)))
	ce = *(*int32)(unsafe.Add(a, uint32(iH)+68))
	iI = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ce)+1260)), base.Ui32(int32(1))))
	iJ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ce)+1276)), uint32(iJ))
	m.StepsLeft = b - 1
	Fn7353(m, ce)
	a = m.M
	b = m.StepsLeft
l:
	cf = Q
cK:
	if cf == 0 {
		goto a
	}
	fP = cf
	goto cx
cy:
	cf = 0
	goto cK
cJ:
	m.StepsLeft = b - 1
	Fn10874(m, cd, fO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	m.StepsLeft = b - 1
	ip = Fn2612(m, aA, 72)
	a = m.M
	b = m.StepsLeft
	cb = ip
	goto cB
cD:
	cc = *(*int32)(unsafe.Add(a, uint32(aC)))
	if cc != aD {
		aE = cc
		goto R
	}
	is = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if is != aD+16 {
		aE = cc
		goto R
	}
	goto cE
cF:
	aF = aE
	fI = fH
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iv = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	fJ = iv + (fI - aF) - 16
	fK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if fK != 0 {
		aF = fK
		fI = fJ
		goto cL
	}
	fL = fJ
	goto cG
cH:
	fM = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[48]))) = uint8(fM)
	iy = *(*int32)(unsafe.Add(a, uint32(P)+uint32(_consts[50])))
	iz = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(iy)+2284)), base.Ui32(fM)))
	goto cI
ca:
	cg = aG + 232
	iM = *(*int32)(unsafe.Add(a, uint32(aH&-1048576)+32))
	R = *(*int32)(unsafe.Add(a, uint32(iM)))
	iN = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[47])))
	if iN == 0 {
		goto cM
	}
	aI = *(*int32)(unsafe.Add(a, uint32(cg)))
	iO = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	if uint32(iO) <= 71 {
		goto cN
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	if aJ == 0 {
		goto S
	}
	ch = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ci = (0-ch)&7 + ch
	cj = ci + 72
	iQ = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if base.B2i32(uint32(iQ) < uint32(cj))|base.B2i32(uint32(cj) < uint32(ch)) != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aJ)+4)) = cj
	if ci != 0 {
		S = ci
		goto cO
	}
S:
	m.StepsLeft = b - 1
	iR = Fn2611(m, aI, 72)
	a = m.M
	b = m.StepsLeft
	ck = iR
cP:
	if ck == 0 {
		goto cQ
	}
	S = ck
cO:
	*(*int32)(unsafe.Add(a, uint32(S))) = aH
	base.MemoryFill(m, S+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = S
	aK = *(*int32)(unsafe.Add(a, uint32(cg)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	if aL != 0 {
		goto cR
	}
cS:
	iT = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	if iT == 0 {
		goto m
	}
	iU = *(*int32)(unsafe.Add(a, uint32(aK)))
	aM = iU
T:
	fS = 0
	if aM != 0 {
		goto cT
	}
	fW = fS
cU:
	iW = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if uint32(fW) < uint32(iW) {
		goto m
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[48]))))
	if iX == 0 {
		goto cV
	}
cW:
	n = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[49])))
	fY = *(*int32)(unsafe.Add(a, uint32(n)+144))
	i0 = *(*int32)(unsafe.Add(a, uint32(fY)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+968))
	if i1 == 3 {
		goto m
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(n)+204))
	if i2 != 99 {
		goto m
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n)+208)) = i3
	i4 = *(*int32)(unsafe.Add(a, uint32(n)+20))
	cm = i4 - 1
	fZ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(fZ) <= uint32(cm) {
		goto cX
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5+cm<<2)))
	*(*int32)(unsafe.Add(a, uint32(n)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(n))) = i6 - -1048576
	i7 = *(*int32)(unsafe.Add(a, uint32(fY)))
	cn = *(*int32)(unsafe.Add(a, uint32(i7)+68))
	i8 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cn)+1260)), base.Ui32(int32(1))))
	i9 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cn)+1276)), uint32(i9))
	m.StepsLeft = b - 1
	Fn7353(m, cn)
	a = m.M
	b = m.StepsLeft
m:
	co = S
cY:
	if co == 0 {
		goto a
	}
	f0 = co
	goto cb
cM:
	co = 0
	goto cY
cX:
	m.StepsLeft = b - 1
	Fn10874(m, cm, fZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cN:
	m.StepsLeft = b - 1
	iP = Fn2612(m, aI, 72)
	a = m.M
	b = m.StepsLeft
	ck = iP
	goto cP
cR:
	cl = *(*int32)(unsafe.Add(a, uint32(aK)))
	if cl != aL {
		aM = cl
		goto T
	}
	iS = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if iS != aL+16 {
		aM = cl
		goto T
	}
	goto cS
cT:
	aN = aM
	fT = fS
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	fU = iV + (fT - aN) - 16
	fV = *(*int32)(unsafe.Add(a, uint32(aN)))
	if fV != 0 {
		aN = fV
		fT = fU
		goto cZ
	}
	fW = fU
	goto cU
cV:
	fX = 1
	*(*uint8)(unsafe.Add(a, uint32(R)+uint32(_consts[48]))) = uint8(fX)
	iY = *(*int32)(unsafe.Add(a, uint32(R)+uint32(_consts[50])))
	iZ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(iY)+2284)), base.Ui32(fX)))
	goto cW
c0:
	jf = c | 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(jf))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = T
	o = c
	goto b
N:
	goto c0
cd:
	jb = 0
	jc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T)))))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(jc&-8))))
	if jd&32 == jb {
		goto N
	}
	f3 = 8
	goto ce
aq:
	jg = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	jh = c | 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l1))), uint32(jh))
	if f4&64 != 0 {
		goto c1
	}
	f5 = jg
c2:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = f5
	goto ar
c1:
	f5 = l1 + 8
	goto c2
}
func Fn6128(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aa, de, b, df, g, dg, E, dh, j, di, aO, aP, t, dj, dk, aQ int32
	var dl, dm, dn, do, C, aR, dp, dq, aS, dr, ds, dt, du, dv, dw, dx int32
	var dy, dz, R, aT, aU, aV, ar, dA, aW, dB, h, L, aX, dC, dD, as int32
	var dE, dF, aY, aZ, a0, dG, a1, dH, a2, S, a3, a4, dI, dJ, a5, a6 int32
	var s, N, dK, a7, x, a8, a9, ba, at, bb, e, bc, dL, d, bd, be int32
	var dM, T, dN, bf, bg, dO, dP, bh, dQ, dR, dS, dT, dU, dV, dW, dX int32
	var dY, dZ, ab, ac, bi, ad, au, d0, d1, bj, d2, d3, d4, d5, d6, bk int32
	var bl, bm, ae, d7, d8, d9, ea, eb, av, bn, bo, bp, ec, ed, ee, ef int32
	var eg, eh, ei, ej, ek, el, em, en, eo, o, bq, br, ep, eq, er, es int32
	var et, eu, ev, ew, ex, aw, ey, ez, bs, y, bt, eA, bu, eB, eC, eD int32
	var eE, eF, eG, k, ax, eH, bv, eI, bw, bx, eJ, eK, by, bz, eL, eM int32
	var F, u, eN, eO, bA, eP, eQ, eR, eS, eT, eU, bB, bC, U, bD, bE int32
	var bF, bG, eV, eW, z, O, bH, f, V, eX, eY, bI, eZ, bJ, bK, e0 int32
	var e1, bL, e2, e3, e4, e5, e6, e7, e8, af, ag, e9, fa, fb, bM, ah int32
	var ay, fc, fd, bN, fe, ff, fg, fh, fi, bO, bP, bQ, ai, fj, fk, fl int32
	var fm, fn, az, bR, bS, bT, fo, fp, fq, fr, fs, ft, fu, fv, fw, fx int32
	var fy, fz, fA, p, bU, bV, fB, fC, fD, fE, fF, fG, fH, fI, fJ, aA int32
	var fK, fL, bW, A, bX, fM, bY, fN, fO, fP, fQ, fR, fS, l, aB, fT int32
	var bZ, fU, b0, b1, fV, fW, b2, b3, fX, fY, G, v, fZ, f0, b4, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, f9, aC, b5, b6, b7, ga, gb, gc, gd int32
	var ge, gf, gg, gh, gi, gj, gk, gl, gm, q, gn, aj, gp, gq, gr, gs int32
	var aD, b8, b9, ca, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE int32
	var gF, r, i, gG, P, gH, gI, cb, gJ, gK, gL, gM, D, cc, gN, gO int32
	var cd, ce, gP, gQ, gR, gS, gT, gU, gV, gW, W, cf, cg, ch, ci, cj int32
	var gX, ck, cl, gY, gZ, g0, g1, g2, g3, g4, ak, cm, cn, co, aE, g5 int32
	var g6, al, cp, cq, cr, cs, ct, cu, g7, g8, H, g9, ha, hb, hc, cv int32
	var n, w, cw, cx, hd, he, hf, hg, cy, hh, hi, hj, hk, hl, hm, hn int32
	var ho, cz, hp, hq, hr, hs, ht, cA, hu, cB, cC, hv, hw, hx, hy, hz int32
	var hA, hB, am, cD, cE, cF, aF, hC, hD, an, cG, cH, cI, cJ, cK, cL int32
	var hE, hF, I, hG, hH, hI, hJ, cM, B, aG, hK, cN, hL, hM, hN, hO int32
	var hP, hQ, hR, hS, hT, hU, hV, hW, hX, aH, hY, hZ, cO, h0, h1, aI int32
	var h2, ao, h3 int32
	var cP, h4, J, ap, X, cQ, cR, cS, cT, cU, cV, h5, K, aJ, aq, Y float64
	var cW, cX, cY, cZ, c0, c1 float64
	var h6, c2, c3, c4, c5, h7, Z, aK, c6, h8, c7, aL, h9, ia, Q, aM int64
	var ib, c8, c9, aN, ic, da, db, dc, dd, id int64
	_ = gU
	aa = 0
	cP = float64(0)
	de = m.G0
	b = de - 192
	m.G0 = b
	df = *(*int32)(unsafe.Add(a, uint32(l1)))
	h6 = *(*int64)(unsafe.Add(a, uint32(df-8)))
	*(*uint32)(unsafe.Add(a, uint32(b)+52)) = uint32(h6)
	g = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = g
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = dg
	E = b + 52
	m.StepsLeft = c - 1
	dh = Fn6050(m, l0, E)
	a = m.M
	c = m.StepsLeft
	if dh != 0 {
		goto N
	}
	cO = aa
O:
	h0 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	h1 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h1
	m.G0 = b + 192
	m.StepsLeft = c
	return cO
i:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
t:
	h2 = m.G0
	ao = h2 - 16
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(ao))) = aI
	m.StepsLeft = c - 1
	h3 = Fn10873(m, 8584077, ao)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = h3
	base.Wasm_trap_unreachable()
	for {
	}
N:
	j = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c2 = *(*int64)(unsafe.Add(a, uint32(j+16)))
	di = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 32
	if c2&-4294967296 != -515396075520 {
		goto P
	}
	aO = 0
Q:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = aO
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = di
	aP = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if aP != 0 {
		h = aP
		goto m
	}
	t = 0
	dj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(dj-16))))
	if dk&8 != 0 {
		C = t
		goto e
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if c3&-4294967296 == -515396075520 {
		C = t
		goto e
	}
	aQ = base.I32_wrap_i64(c3)
	if aQ == 0 {
		C = t
		goto e
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(aQ+40)))
	if base.B2i32(c4&8 == 0) == 0 {
		goto R
	}
	if c4&16 == 0 {
		C = t
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if dl != 0 {
		C = t
		goto e
	}
	dm = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if dm != 0 {
		C = t
		goto e
	}
	dn = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if dn != 0 {
		C = 1
		goto e
	}
	do = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	C = base.B2i32(do != 0)
e:
	aR = C
S:
	if aR != 0 {
		h = t
		goto m
	}
	dp = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(dp-16))))
	if dq&8 == 0 {
		h = t
		goto m
	}
	aS = *(*int32)(unsafe.Add(a, uint32(j+16)))
	dr = *(*int32)(unsafe.Add(a, uint32(aS)))
	ds = *(*int32)(unsafe.Add(a, uint32(dr)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	if dt != 25489056 {
		h = t
		goto m
	}
	du = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if du == 0 {
		h = t
		goto m
	}
	dv = *(*int32)(unsafe.Add(a, uint32(aS+16)))
	dw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dv)+8))))
	dx = *(*int32)(unsafe.Add(a, uint32(j+32)))
	dy = *(*int32)(unsafe.Add(a, uint32(j)))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)))
	R = *(*int32)(unsafe.Add(a, uint32(dz)))
	if base.B2i32(uint32(R) < 25493792)|base.B2i32(25494656 <= uint32(R)) != 0 {
		goto T
	}
	aT = 25494368
	if uint32(R) < uint32(aT) {
		goto U
	}
	aU = aT
V:
	if uint32(R) < 25494080 {
		goto W
	}
	aV = aU
X:
	ar = base.I32_div_s(R-aV, int32(24))
	if base.B2i32(14 < uint32(ar))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ar)%32))&1 == 0) != 0 {
		goto Y
	}
	dA = *(*int32)(unsafe.Add(a, uint32(ar<<2)+uint32(_consts[51])))
	aW = dA
Z:
	dB = base.I32_div_u_s(dw-dx, aW)
	h = dB
m:
	L = *(*int32)(unsafe.Add(a, uint32(b)+52))
	aX = L + 16
	c5 = *(*int64)(unsafe.Add(a, uint32(aX)))
	if c5&-4294967296 == -498216206336 {
		goto aa
	}
	a1 = aa
ab:
	dH = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if dH == 0 {
		s = L
		N = aa
		goto p
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int64)(unsafe.Add(a, uint32(a2)))
	aK = Z & -4294967296
	if aK == -523986010112 {
		s = L
		N = aa
		goto p
	}
	if aK == -541165879296 {
		goto ac
	}
	if uint64(Z) < 18446743528248705024 {
		goto ad
	}
	if aK != -489626271744 {
		goto D
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Z))))
	if a4&2048 == 0 {
		goto D
	}
	X = base.F64_convert_i32_u(int32(uint32(a4) >> 16))
u:
	cQ = base.F64_convert_i32_u(h)
	if base.F64_lt(cQ, X) != 0 {
		goto ae
	}
	cR = X
af:
	cV = cR
ag:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+52))
	s = dJ
	N = base.I32_trunc_sat_f64_u(cV)
p:
	dK = *(*int32)(unsafe.Add(a, uint32(s)))
	a7 = *(*int32)(unsafe.Add(a, uint32(dK)))
	x = *(*int32)(unsafe.Add(a, uint32(a7)))
	a8 = 25494368
	if uint32(x) < uint32(a8) {
		goto ah
	}
	a9 = a8
ai:
	if uint32(x) < 25494080 {
		goto aj
	}
	ba = a9
ak:
	at = base.I32_div_s(x-ba, int32(24))
	bb = 0
	if base.B2i32(13 < uint32(at))|base.B2i32(int32(base.Ui32(int32(12287))>>(uint(at)%32))&1 == bb) == bb {
		goto al
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599187
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aO = base.I32_wrap_i64(c2)
	goto Q
R:
	aR = 1
	goto S
Y:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
T:
	aW = 1
	goto Z
U:
	aU = 25494080
	goto V
W:
	aV = 25493792
	goto X
aa:
	dC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC-16))))
	if dD&8 != 0 {
		goto am
	}
	as = base.I32_wrap_i64(c5)
	dE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)))))
	if dE&1 != 0 {
		goto an
	}
	aY = as
ao:
	h7 = *(*int64)(unsafe.Add(a, uint32(aY+40)))
	if h7&24 == 16 {
		goto ap
	}
	aZ = 16
aq:
	a0 = aZ
ar:
	dG = *(*int32)(unsafe.Add(a, uint32(a0+aX)))
	a1 = dG
	goto ab
am:
	a0 = 16
	goto ar
an:
	dF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)))))
	aY = dF & -8
	goto ao
ap:
	aZ = 48
	goto aq
v:
	hY = *(*int32)(unsafe.Add(a, uint32(b)+32))
	hZ = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(hY))) = hZ
	cO = aH
	goto O
q:
	aH = 0
	goto v
as:
	a5 = 0
	if uint32(a5-S) <= uint32(h) {
		goto at
	}
	a6 = a5
au:
	s = L
	N = a6
	goto p
ac:
	S = base.I32_wrap_i64(Z)
	if S < 0 {
		goto as
	}
	if uint32(h) < uint32(S) {
		goto av
	}
	a3 = S
aw:
	s = L
	N = a3
	goto p
av:
	a3 = h
	goto aw
ax:
	cS = float64(0)
	cT = base.F64_add(ap, base.F64_convert_i32_u(h))
	if base.F64_lt(cT, cS) != 0 {
		goto ay
	}
	cU = cT
az:
	cV = cU
	goto ag
ad:
	J = base.F64_reinterpret_i64(Z)
aA:
	if base.F64_eq(J, float64(0)) != 0 {
		X = cP
		goto u
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(J)&9223372036854775807) {
		goto aB
	}
	ap = base.F64_add(base.F64_trunc(J), float64(0))
aC:
	if base.F64_ge(ap, float64(0)) == 0 {
		goto ax
	}
	X = ap
	goto u
D:
	m.StepsLeft = c - 1
	dI = Fn1672(m, l0, a2, b+96)
	a = m.M
	c = m.StepsLeft
	if dI == 0 {
		goto q
	}
	h4 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	J = h4
	goto aA
aB:
	if base.F64_eq(J, J) != 0 {
		ap = J
		goto aC
	}
	X = cP
	goto u
ae:
	cR = cQ
	goto af
ay:
	cU = cS
	goto az
at:
	a6 = S + h
	goto au
j:
	if B == 0 {
		goto q
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if aG != 0 {
		goto aD
	}
	cN = 0
aE:
	hL = *(*int32)(unsafe.Add(a, uint32(B)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	if cN == hO {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = B
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = hQ
	hR = *(*int32)(unsafe.Add(a, uint32(aG)))
	m.StepsLeft = c - 1
	hS = Fn6436(m, hR, l0, b+104)
	a = m.M
	c = m.StepsLeft
	if hS != 0 {
		goto aG
	}
	hW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	hX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hX
	goto q
E:
	*(*int32)(unsafe.Add(a, uint32(g))) = cM
	B = 0
	goto j
f:
	hG = *(*int32)(unsafe.Add(a, uint32(b)+56))
	hH = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(hG))) = hH
	hI = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hJ = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(hI))) = hJ
	B = I
	goto j
F:
	w = b + 96
	cw = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if cw != 0 {
		goto aH
	}
	m.StepsLeft = c - 1
	he = Fn5319(m, n)
	a = m.M
	c = m.StepsLeft
	if he != 0 {
		goto aI
	}
	hf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(hf-16))))
	if hg&8 == 0 {
		goto w
	}
	cy = *(*int32)(unsafe.Add(a, uint32(n+16)))
	hh = *(*int32)(unsafe.Add(a, uint32(cy)))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	hj = *(*int32)(unsafe.Add(a, uint32(hi)))
	if hj != 25489056 {
		goto w
	}
	hk = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if hk == 0 {
		goto w
	}
	hl = *(*int32)(unsafe.Add(a, uint32(cy+16)))
	hm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hl)+8))))
	hn = *(*int32)(unsafe.Add(a, uint32(n+32)))
	m.StepsLeft = c - 1
	ho = Fn5317(m, n)
	a = m.M
	c = m.StepsLeft
	cz = 0
	*(*uint16)(unsafe.Add(a, uint32(w)+5)) = uint16(cz)
	hp = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(hp)
	*(*uint8)(unsafe.Add(a, uint32(w)+7)) = uint8(cz)
	hq = base.I32_div_u_s(hm-hn, ho)
	*(*int32)(unsafe.Add(a, uint32(w))) = hq
x:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if hr == 0 {
		goto aJ
	}
	hx = *(*int32)(unsafe.Add(a, uint32(b)+180))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(b)+52))
	hA = *(*int32)(unsafe.Add(a, uint32(hz)))
	hB = *(*int32)(unsafe.Add(a, uint32(hA)))
	am = *(*int32)(unsafe.Add(a, uint32(hB)))
	cD = 25494368
	if uint32(am) < uint32(cD) {
		goto aK
	}
	cE = cD
aL:
	if uint32(am) < 25494080 {
		goto aM
	}
	cF = cE
aN:
	aF = base.I32_div_s(am-cF, int32(24))
	if base.B2i32(14 < uint32(aF))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(aF)%32))&1 == 0) != 0 {
		goto i
	}
	hC = *(*int32)(unsafe.Add(a, uint32(n)))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)))
	an = *(*int32)(unsafe.Add(a, uint32(hD)))
	cG = 25494368
	if uint32(an) < uint32(cG) {
		goto aO
	}
	cH = cG
aP:
	if uint32(an) < 25494080 {
		goto aQ
	}
	cI = cH
aR:
	cJ = base.I32_div_s(an-cI, int32(24))
	if 14 < uint32(cJ) {
		goto i
	}
	cK = int32(base.Ui32(int32(1536)) >> (uint(aF) % 32))
	cL = int32(1) << (uint(cJ) % 32)
	if cL&27135 == 0 {
		goto aS
	}
	if cK&1 == 0 {
		I = n
		goto f
	}
aT:
	hE = *(*int32)(unsafe.Add(a, uint32(am)))
	hF = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = hF
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = hE
	m.StepsLeft = c - 1
	Fn11038(m, l0, 623, b+16, 1)
	a = m.M
	c = m.StepsLeft
	I = 0
	goto f
G:
	*(*int32)(unsafe.Add(a, uint32(g))) = cv
	B = 0
	goto j
g:
	g9 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	ha = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(g9))) = ha
	hb = *(*int32)(unsafe.Add(a, uint32(b)+68))
	hc = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(hb))) = hc
	B = H
	goto j
H:
	gG = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if gG != 0 {
		goto n
	}
	P = 0
	gH = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH-16))))
	if gI&8 != 0 {
		D = P
		goto h
	}
	da = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if da&-4294967296 == -515396075520 {
		D = P
		goto h
	}
	cb = base.I32_wrap_i64(da)
	if cb == 0 {
		D = P
		goto h
	}
	db = *(*int64)(unsafe.Add(a, uint32(cb+40)))
	if base.B2i32(db&8 == 0) == 0 {
		goto aU
	}
	if db&16 == 0 {
		D = P
		goto h
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(i+24)))
	if gJ != 0 {
		D = P
		goto h
	}
	gK = *(*int32)(unsafe.Add(a, uint32(i+32)))
	if gK != 0 {
		D = P
		goto h
	}
	gL = *(*int32)(unsafe.Add(a, uint32(i+56)))
	if gL != 0 {
		D = 1
		goto h
	}
	gM = *(*int32)(unsafe.Add(a, uint32(i - -64)))
	D = base.B2i32(gM != 0)
h:
	cc = D
aV:
	gN = *(*int32)(unsafe.Add(a, uint32(i)+12))
	gO = *(*int32)(unsafe.Add(a, uint32(gN-16)))
	cd = gO & 8
	if cc == 0 {
		goto aW
	}
	if cd != 0 {
		goto y
	}
	dc = *(*int64)(unsafe.Add(a, uint32(i+16)))
	if dc&-4294967296 == -515396075520 {
		goto y
	}
	cj = base.I32_wrap_i64(dc)
	if cj == 0 {
		goto y
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(cj+40))))
	if gX&8 != 0 {
		ck = 602
		goto aX
	}
y:
	ck = 605
aX:
	cl = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, ck, cl, 1)
	a = m.M
	c = m.StepsLeft
	gY = *(*int32)(unsafe.Add(a, uint32(b)+180))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(gY))) = gZ
	H = cl
	goto g
aY:
	gq = *(*int32)(unsafe.Add(a, uint32(E)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)))
	aD = *(*int32)(unsafe.Add(a, uint32(gs)))
	b8 = 25494368
	if uint32(aD) < uint32(b8) {
		goto aZ
	}
	b9 = b8
a0:
	if uint32(aD) < 25494080 {
		goto a1
	}
	ca = b9
a2:
	gt = base.I32_div_s(aD-ca, int32(24))
	switch gt {
	case 0:
		goto a3
	case 1:
		goto a4
	case 2:
		goto a5
	case 3:
		goto a6
	case 4:
		goto a7
	case 5:
		goto a8
	case 6:
		goto a9
	case 7:
		goto ba
	case 8:
		goto bb
	case 9:
		goto bc
	case 10:
		goto bd
	case 11:
		goto be
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	gn = m.G0
	aj = gn - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+4)) = 97
	*(*int32)(unsafe.Add(a, uint32(aj))) = bg
	m.StepsLeft = c - 1
	gp = Fn10873(m, 8584077, aj)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = gp
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	a9 = 25494080
	goto ai
aj:
	ba = 25493792
	goto ak
al:
	e = b + 40
	bc = 2
	dL = *(*int32)(unsafe.Add(a, uint32(at<<(uint(bc)%32))+uint32(_consts[52])))
	d = int32(int64(N<<(uint(dL)%32)) + int64(a1))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(bc) <= uint32(bd) {
		goto bg
	}
bh:
	if base.B2i32(uint32(x) < 25494368)|base.B2i32(25494656 <= uint32(x)) != 0 {
		goto I
	}
	dM = *(*int32)(unsafe.Add(a, uint32(s+48)))
	if dM == 0 {
		goto I
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dN = *(*int32)(unsafe.Add(a, uint32(T)+1072))
	if dN != 0 {
		ab = x
		ac = T
		goto z
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x+4)))
	bg = int32(uint32(bf) >> 25)
	if 3254779904 <= uint32(bf) {
		goto bf
	}
	dO = *(*int32)(unsafe.Add(a, uint32(T)+72))
	dP = *(*int32)(unsafe.Add(a, uint32(dO+56)))
	bh = *(*int32)(unsafe.Add(a, uint32(dP+bg<<3)+4))
	if bh == 0 {
		ab = x
		ac = T
		goto z
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	if dQ != bh {
		ab = x
		ac = T
		goto z
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+uint32(_consts[5])))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+236))
	m.StepsLeft = c - 1
	Fn6986(m, b+96, s, dT)
	a = m.M
	c = m.StepsLeft
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if dU == 0 {
		goto bi
	}
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)))
	dY = *(*int32)(unsafe.Add(a, uint32(dX)))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	ab = dZ
	ac = dV
z:
	bi = *(*int32)(unsafe.Add(a, uint32(ab+4)))
	ad = int32(uint32(bi) >> 25)
	if 3254779904 <= uint32(bi) {
		aI = ad
		goto t
	}
	au = ac + 72
	d0 = *(*int32)(unsafe.Add(a, uint32(au)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0+56)))
	bj = *(*int32)(unsafe.Add(a, uint32(d1+ad<<3)))
	if bj != 0 {
		goto bj
	}
	m.StepsLeft = c - 1
	d3 = Fn6632(m, l0, au, ad, 1)
	a = m.M
	c = m.StepsLeft
	if d3 == 0 {
		goto bk
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(au)))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5+56)))
	bk = *(*int32)(unsafe.Add(a, uint32(d6+ad<<3)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bk
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bl
	if bk == 0 {
		cM = bl
		goto E
	}
	bm = b + 76
bl:
	m.StepsLeft = c - 1
	ae = Fn6881(m, l0, E, bm, 3519)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ae
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d7
	if ae == 0 {
		goto bm
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if d8 == ae {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 180
	br = 56
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + br
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + br
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25358608
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -506806140923
	eq = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(eq)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 144
	h8 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = h8 | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = ep
	if d < bq {
		goto bo
	}
	c7 = base.I64_extend_i32_u(d) | -541165879296
bp:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c7
	aL = base.I64_extend_i32_u(ae) | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = aL
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aL
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aL
	er = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = er
	m.StepsLeft = c - 1
	es = Fn5158(m, l0, b+96, 0)
	a = m.M
	c = m.StepsLeft
	if es != 0 {
		goto bq
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+80))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eQ
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25358608
	eR = *(*int32)(unsafe.Add(a, uint32(b)+116))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS
br:
	eT = *(*int32)(unsafe.Add(a, uint32(b)+180))
	eU = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(eT))) = eU
	I = 0
	goto f
bi:
	f7 = *(*int32)(unsafe.Add(a, uint32(E)))
	f8 = *(*int32)(unsafe.Add(a, uint32(f7)))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	aC = *(*int32)(unsafe.Add(a, uint32(f9)))
	b5 = 25494368
	if uint32(aC) < uint32(b5) {
		goto bs
	}
	b6 = b5
bt:
	if uint32(aC) < 25494080 {
		goto bu
	}
	b7 = b6
bv:
	ga = base.I32_div_s(aC-b7, int32(24))
	switch ga {
	case 0:
		goto bw
	case 1:
		goto bx
	case 2:
		goto by
	case 3:
		goto bz
	case 4:
		goto bA
	case 5:
		goto bB
	case 6:
		goto bC
	case 7:
		goto bD
	case 8:
		goto bE
	case 9:
		goto bF
	case 10:
		goto bG
	case 11:
		goto bH
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
o:
	bH = O - N
	if uint32(bH) <= uint32(O) {
		goto bI
	}
	f = 0
bJ:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eX = *(*int32)(unsafe.Add(a, uint32(V)+1072))
	if eX != 0 {
		af = z
		ag = V
		goto A
	}
	eY = *(*int32)(unsafe.Add(a, uint32(z)))
	bI = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bJ = *(*int32)(unsafe.Add(a, uint32(eZ+4)))
	bK = int32(uint32(bJ) >> 25)
	if 3254779904 <= uint32(bJ) {
		aI = bK
		goto t
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(V)+72))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0+56)))
	bL = *(*int32)(unsafe.Add(a, uint32(e1+bK<<3)+4))
	if bL == 0 {
		af = z
		ag = V
		goto A
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if e2 != bL {
		af = z
		ag = V
		goto A
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e4 = *(*int32)(unsafe.Add(a, uint32(e3)+uint32(_consts[5])))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+236))
	m.StepsLeft = c - 1
	Fn6986(m, b+96, z, e5)
	a = m.M
	c = m.StepsLeft
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+100)))
	if e6 == 0 {
		goto aY
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	af = e8
	ag = e7
A:
	e9 = *(*int32)(unsafe.Add(a, uint32(af)))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	bM = *(*int32)(unsafe.Add(a, uint32(fb+4)))
	ah = int32(uint32(bM) >> 25)
	if 3254779904 <= uint32(bM) {
		aI = ah
		goto t
	}
	ay = ag + 72
	fc = *(*int32)(unsafe.Add(a, uint32(ay)))
	fd = *(*int32)(unsafe.Add(a, uint32(fc+56)))
	bN = *(*int32)(unsafe.Add(a, uint32(fd+ah<<3)))
	if bN != 0 {
		goto bK
	}
	m.StepsLeft = c - 1
	ff = Fn6632(m, l0, ay, ah, 1)
	a = m.M
	c = m.StepsLeft
	if ff == 0 {
		goto bL
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ay)))
	fi = *(*int32)(unsafe.Add(a, uint32(fh+56)))
	bO = *(*int32)(unsafe.Add(a, uint32(fi+ah<<3)))
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bO
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	bP = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = bP
	if bO == 0 {
		cv = bP
		goto G
	}
	bQ = b + 76
bM:
	m.StepsLeft = c - 1
	ai = Fn6881(m, l0, E, bQ, 3519)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ai
	fj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = fj
	if ai == 0 {
		goto bN
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if fk == ai {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = g
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(b)+188)) = bU
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 180
	bV = 56
	*(*int32)(unsafe.Add(a, uint32(b)+184)) = b + bV
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = l0 + bV
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25358380
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = -506806140923
	fC = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(fC)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = 3
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = b + 144
	ib = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = ib | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = fB
	if f < bU {
		goto bP
	}
	c8 = base.I64_extend_i32_u(f) | -541165879296
bQ:
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = c8
	if d < 0 {
		goto bR
	}
	c9 = base.I64_extend_i32_u(d) | -541165879296
bS:
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = l0 + 52
	aN = base.I64_extend_i32_u(ai) | -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = aN
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = aN
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = aN
	m.StepsLeft = c - 1
	fE = Fn5158(m, l0, b+96, 0)
	a = m.M
	c = m.StepsLeft
	if fE != 0 {
		goto bT
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+80))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f2
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25358380
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	f4 = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(f3))) = f4
bU:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f6
	H = 0
	goto g
J:
	aM = Q & -4294967296
	if aM == -523986010112 {
		z = s
		O = h
		goto o
	}
	if aM == -541165879296 {
		goto bV
	}
	if uint64(Q) < 18446743528248705024 {
		goto bW
	}
	if aM != -489626271744 {
		goto K
	}
	bG = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Q))))
	if bG&2048 == 0 {
		goto K
	}
	Y = base.F64_convert_i32_u(int32(uint32(bG) >> 16))
B:
	cW = base.F64_convert_i32_u(h)
	if base.F64_lt(cW, Y) != 0 {
		goto bX
	}
	cX = Y
bY:
	c1 = cX
bZ:
	eW = *(*int32)(unsafe.Add(a, uint32(b)+52))
	z = eW
	O = base.I32_trunc_sat_f64_u(c1)
	goto o
bg:
	be = *(*int32)(unsafe.Add(a, uint32(l1)))
	c6 = *(*int64)(unsafe.Add(a, uint32(be)+8))
	if c6&-4294967296 != -523986010112 {
		bC = be
		Q = c6
		goto J
	}
	goto bh
I:
	if uint32(bd) < 2 {
		z = s
		O = h
		goto o
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)))
	ia = *(*int64)(unsafe.Add(a, uint32(bB)+8))
	bC = bB
	Q = ia
	goto J
bj:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bj
	d2 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d2
	bm = b + 76
	goto bl
bk:
	d4 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 68
	cM = d4
	goto E
bm:
	I = 0
	goto f
bn:
	d9 = *(*int32)(unsafe.Add(a, uint32(E)))
	ea = *(*int32)(unsafe.Add(a, uint32(d9)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	av = *(*int32)(unsafe.Add(a, uint32(eb)))
	bn = 25494368
	if uint32(av) < uint32(bn) {
		goto b0
	}
	bo = bn
b1:
	if uint32(av) < 25494080 {
		goto b2
	}
	bp = bo
b3:
	ec = base.I32_div_s(av-bp, int32(24))
	switch ec {
	case 0:
		goto b4
	case 1:
		goto b5
	case 2:
		goto b6
	case 3:
		goto b7
	case 4:
		goto b8
	case 5:
		goto b9
	case 6:
		goto ca
	case 7:
		goto cb
	case 8:
		goto cc
	case 9:
		goto cd
	case 10:
		goto ce
	case 11:
		goto cf
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
a:
	I = o
	goto f
b4:
	m.StepsLeft = c - 1
	eo = Fn6069(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	o = eo
	goto a
cf:
	m.StepsLeft = c - 1
	en = Fn6080(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	o = en
	goto a
ce:
	m.StepsLeft = c - 1
	em = Fn6079(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	o = em
	goto a
cd:
	m.StepsLeft = c - 1
	el = Fn6078(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	o = el
	goto a
cc:
	m.StepsLeft = c - 1
	ek = Fn6077(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	o = ek
	goto a
cb:
	m.StepsLeft = c - 1
	ej = Fn6076(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	o = ej
	goto a
ca:
	m.StepsLeft = c - 1
	ei = Fn6075(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	o = ei
	goto a
b9:
	m.StepsLeft = c - 1
	eh = Fn6074(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	o = eh
	goto a
b8:
	m.StepsLeft = c - 1
	eg = Fn6073(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	o = eg
	goto a
b7:
	m.StepsLeft = c - 1
	ef = Fn6072(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	o = ef
	goto a
b6:
	m.StepsLeft = c - 1
	ee = Fn6071(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	o = ee
	goto a
b5:
	m.StepsLeft = c - 1
	ed = Fn6070(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	o = ed
	goto a
b0:
	bo = 25494080
	goto b1
b2:
	bp = 25493792
	goto b3
bo:
	c7 = base.I64_reinterpret_f64(base.F64_convert_i32_u(d))
	goto bp
bq:
	et = *(*int32)(unsafe.Add(a, uint32(b)+96))
	h9 = *(*int64)(unsafe.Add(a, uint32(et-16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+188)) = uint32(h9)
	eu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25358608
	ew = *(*int32)(unsafe.Add(a, uint32(b)+116))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ex
	aw = *(*int32)(unsafe.Add(a, uint32(b)+188))
	ey = *(*int32)(unsafe.Add(a, uint32(aw)))
	ez = *(*int32)(unsafe.Add(a, uint32(ey)))
	bs = *(*int32)(unsafe.Add(a, uint32(ez)))
	if base.B2i32(uint32(bs) < 25493792)|base.B2i32(25494656 <= uint32(bs)) == 0 {
		goto cg
	}
	y = aw
ch:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(y)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bt)+4)))
	if eA&48 != 0 {
		goto ci
	}
	bu = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eB = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if eB != 25437567 {
		goto cj
	}
	eC = *(*int32)(unsafe.Add(a, uint32(y&-1048576)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+672))
	eE = *(*int32)(unsafe.Add(a, uint32(bt)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if eD == eF {
		goto ck
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(bu)+9)))
	if eG != 0 {
		F = 0
		goto k
	}
	k = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if k == 0 {
		F = k
		goto k
	}
	ax = k & -1048576
	eH = *(*int32)(unsafe.Add(a, uint32(ax)))
	if eH != 0 {
		F = k
		goto k
	}
	bv = ax - -64
	eI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bv+int32(uint32(k)>>6)&16380-256)))))
	bw = int32(uint32(k) >> 3)
	if int32(uint32(eI)>>(uint(bw)%32))&1 != 0 {
		F = k
		goto k
	}
	bx = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	eJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bx)+8))))
	if eJ != 0 {
		goto cl
	}
	eK = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if eK == 1 {
		F = k
		goto k
	}
	by = 1
	bz = bw&131071 + by
	eL = 0
	eM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bv+int32(uint32(bz)>>3)&32764-256)))))
	if int32(uint32(eM)>>(uint(bz)%32))&by == eL {
		F = k
		goto k
	}
	m.StepsLeft = c - 1
	Fn3593(m, k)
	a = m.M
	c = m.StepsLeft
	F = k
k:
	u = F
r:
	if u != 0 {
		goto cm
	}
cn:
	if u == 0 {
		goto L
	}
	eN = *(*int32)(unsafe.Add(a, uint32(u)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	bA = *(*int32)(unsafe.Add(a, uint32(eO)))
	if uint32(bA) < 25493792 {
		goto L
	}
	if uint32(bA) < 25494656 {
		n = u
		goto F
	}
L:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 621, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto br
cg:
	n = aw
	goto F
ci:
	u = y
	goto r
cj:
	u = y
	goto r
ck:
	u = y
	goto r
cl:
	m.StepsLeft = c - 1
	Fn3537(m, k)
	a = m.M
	c = m.StepsLeft
	u = k
	goto r
cm:
	if u != y {
		y = u
		goto ch
	}
	goto cn
bV:
	U = base.I32_wrap_i64(Q)
	if 0 <= U {
		goto co
	}
	bE = 0
	if uint32(bE-U) <= uint32(h) {
		goto cp
	}
	bF = bE
cq:
	z = s
	O = bF
	goto o
co:
	if uint32(h) < uint32(U) {
		goto cr
	}
	bD = U
cs:
	z = s
	O = bD
	goto o
cr:
	bD = h
	goto cs
cp:
	bF = U + h
	goto cq
ct:
	cY = float64(0)
	cZ = base.F64_add(aq, base.F64_convert_i32_u(h))
	if base.F64_lt(cZ, cY) != 0 {
		goto cu
	}
	c0 = cZ
cv:
	c1 = c0
	goto bZ
bW:
	K = base.F64_reinterpret_i64(Q)
cw:
	aJ = float64(0)
	if base.F64_eq(K, aJ) != 0 {
		Y = aJ
		goto B
	}
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(K)&9223372036854775807) {
		goto cx
	}
	aq = base.F64_add(base.F64_trunc(K), float64(0))
cy:
	if base.F64_ge(aq, float64(0)) == 0 {
		goto ct
	}
	Y = aq
	goto B
K:
	m.StepsLeft = c - 1
	eV = Fn1672(m, l0, bC+8, b+96)
	a = m.M
	c = m.StepsLeft
	if eV == 0 {
		goto q
	}
	h5 = *(*float64)(unsafe.Add(a, uint32(b)+96))
	K = h5
	goto cw
cx:
	if base.F64_eq(K, K) != 0 {
		aq = K
		goto cy
	}
	Y = aJ
	goto B
bX:
	cX = cW
	goto bY
cu:
	c0 = cY
	goto cv
bI:
	f = bH
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bN
	fe = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fe
	bQ = b + 76
	goto bM
bL:
	fg = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = b + 68
	cv = fg
	goto G
bN:
	H = 0
	goto g
bO:
	fl = *(*int32)(unsafe.Add(a, uint32(E)))
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	az = *(*int32)(unsafe.Add(a, uint32(fn)))
	bR = 25494368
	if uint32(az) < uint32(bR) {
		goto cz
	}
	bS = bR
cA:
	if uint32(az) < 25494080 {
		goto cB
	}
	bT = bS
cC:
	fo = base.I32_div_s(az-bT, int32(24))
	switch fo {
	case 0:
		goto cD
	case 1:
		goto cE
	case 2:
		goto cF
	case 3:
		goto cG
	case 4:
		goto cH
	case 5:
		goto cI
	case 6:
		goto cJ
	case 7:
		goto cK
	case 8:
		goto cL
	case 9:
		goto cM
	case 10:
		goto cN
	case 11:
		goto cO
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599255
	base.Wasm_trap_unreachable()
	for {
	}
b:
	H = p
	goto g
cD:
	m.StepsLeft = c - 1
	fA = Fn6069(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	p = fA
	goto b
cO:
	m.StepsLeft = c - 1
	fz = Fn6080(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	p = fz
	goto b
cN:
	m.StepsLeft = c - 1
	fy = Fn6079(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	p = fy
	goto b
cM:
	m.StepsLeft = c - 1
	fx = Fn6078(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	p = fx
	goto b
cL:
	m.StepsLeft = c - 1
	fw = Fn6077(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	p = fw
	goto b
cK:
	m.StepsLeft = c - 1
	fv = Fn6076(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	p = fv
	goto b
cJ:
	m.StepsLeft = c - 1
	fu = Fn6075(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	p = fu
	goto b
cI:
	m.StepsLeft = c - 1
	ft = Fn6074(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	p = ft
	goto b
cH:
	m.StepsLeft = c - 1
	fs = Fn6073(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	p = fs
	goto b
cG:
	m.StepsLeft = c - 1
	fr = Fn6072(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	p = fr
	goto b
cF:
	m.StepsLeft = c - 1
	fq = Fn6071(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	p = fq
	goto b
cE:
	m.StepsLeft = c - 1
	fp = Fn6070(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	p = fp
	goto b
cz:
	bS = 25494080
	goto cA
cB:
	bT = 25493792
	goto cC
bP:
	c8 = base.I64_reinterpret_f64(base.F64_convert_i32_u(f))
	goto bQ
bR:
	c9 = base.I64_reinterpret_f64(base.F64_convert_i32_u(d))
	goto bS
bT:
	fF = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ic = *(*int64)(unsafe.Add(a, uint32(fF-16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+188)) = uint32(ic)
	fG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	fH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(fG))) = fH
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25358380
	fI = *(*int32)(unsafe.Add(a, uint32(b)+116))
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	aA = *(*int32)(unsafe.Add(a, uint32(b)+188))
	fK = *(*int32)(unsafe.Add(a, uint32(aA)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK)))
	bW = *(*int32)(unsafe.Add(a, uint32(fL)))
	if base.B2i32(uint32(bW) < 25493792)|base.B2i32(25494656 <= uint32(bW)) == 0 {
		goto cP
	}
	A = aA
cQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bX = *(*int32)(unsafe.Add(a, uint32(A)))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(bX)+4)))
	if fM&48 != 0 {
		goto cR
	}
	bY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fN = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if fN != 25437567 {
		goto cS
	}
	fO = *(*int32)(unsafe.Add(a, uint32(A&-1048576)+4))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+672))
	fQ = *(*int32)(unsafe.Add(a, uint32(bX)))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if fP == fR {
		goto cT
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(bY)+9)))
	if fS != 0 {
		G = 0
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(A+16)))
	if l == 0 {
		G = l
		goto l
	}
	aB = l & -1048576
	fT = *(*int32)(unsafe.Add(a, uint32(aB)))
	if fT != 0 {
		G = l
		goto l
	}
	bZ = aB - -64
	fU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bZ+int32(uint32(l)>>6)&16380-256)))))
	b0 = int32(uint32(l) >> 3)
	if int32(uint32(fU)>>(uint(b0)%32))&1 != 0 {
		G = l
		goto l
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	fV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b1)+8))))
	if fV != 0 {
		goto cU
	}
	fW = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	if fW == 1 {
		G = l
		goto l
	}
	b2 = 1
	b3 = b0&131071 + b2
	fX = 0
	fY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bZ+int32(uint32(b3)>>3)&32764-256)))))
	if int32(uint32(fY)>>(uint(b3)%32))&b2 == fX {
		G = l
		goto l
	}
	m.StepsLeft = c - 1
	Fn3593(m, l)
	a = m.M
	c = m.StepsLeft
	G = l
l:
	v = G
s:
	if v != 0 {
		goto cV
	}
cW:
	if v == 0 {
		goto M
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(v)))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	b4 = *(*int32)(unsafe.Add(a, uint32(f0)))
	if uint32(b4) < 25493792 {
		goto M
	}
	if uint32(b4) < 25494656 {
		i = v
		goto H
	}
M:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 621, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto bU
cP:
	i = aA
	goto H
cR:
	v = A
	goto s
cS:
	v = A
	goto s
cT:
	v = A
	goto s
cU:
	m.StepsLeft = c - 1
	Fn3537(m, l)
	a = m.M
	c = m.StepsLeft
	v = l
	goto s
cV:
	if v != A {
		A = v
		goto cQ
	}
	goto cW
c:
	B = q
	goto j
bw:
	m.StepsLeft = c - 1
	gm = Fn6069(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	q = gm
	goto c
bH:
	m.StepsLeft = c - 1
	gl = Fn6080(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	q = gl
	goto c
bG:
	m.StepsLeft = c - 1
	gk = Fn6079(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	q = gk
	goto c
bF:
	m.StepsLeft = c - 1
	gj = Fn6078(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	q = gj
	goto c
bE:
	m.StepsLeft = c - 1
	gi = Fn6077(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	q = gi
	goto c
bD:
	m.StepsLeft = c - 1
	gh = Fn6076(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	q = gh
	goto c
bC:
	m.StepsLeft = c - 1
	gg = Fn6075(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	q = gg
	goto c
bB:
	m.StepsLeft = c - 1
	gf = Fn6074(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	q = gf
	goto c
bA:
	m.StepsLeft = c - 1
	ge = Fn6073(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	q = ge
	goto c
bz:
	m.StepsLeft = c - 1
	gd = Fn6072(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	q = gd
	goto c
by:
	m.StepsLeft = c - 1
	gc = Fn6071(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	q = gc
	goto c
bx:
	m.StepsLeft = c - 1
	gb = Fn6070(m, l0, e, base.I64_extend_i32_u(d), -1, 8637760)
	a = m.M
	c = m.StepsLeft
	q = gb
	goto c
bs:
	b6 = 25494080
	goto bt
bu:
	b7 = 25493792
	goto bv
d:
	B = r
	goto j
a3:
	m.StepsLeft = c - 1
	gF = Fn6069(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	r = gF
	goto d
be:
	m.StepsLeft = c - 1
	gE = Fn6080(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	r = gE
	goto d
bd:
	m.StepsLeft = c - 1
	gD = Fn6079(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	r = gD
	goto d
bc:
	m.StepsLeft = c - 1
	gC = Fn6078(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	r = gC
	goto d
bb:
	m.StepsLeft = c - 1
	gB = Fn6077(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	r = gB
	goto d
ba:
	m.StepsLeft = c - 1
	gA = Fn6076(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	r = gA
	goto d
a9:
	m.StepsLeft = c - 1
	gz = Fn6075(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	r = gz
	goto d
a8:
	m.StepsLeft = c - 1
	gy = Fn6074(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	r = gy
	goto d
a7:
	m.StepsLeft = c - 1
	gx = Fn6073(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	r = gx
	goto d
a6:
	m.StepsLeft = c - 1
	gw = Fn6072(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	r = gw
	goto d
a5:
	m.StepsLeft = c - 1
	gv = Fn6071(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	r = gv
	goto d
a4:
	m.StepsLeft = c - 1
	gu = Fn6070(m, l0, e, base.I64_extend_i32_u(d), base.I64_extend_i32_u(f), 8637760)
	a = m.M
	c = m.StepsLeft
	r = gu
	goto d
aZ:
	b9 = 25494080
	goto a0
a1:
	ca = 25493792
	goto a2
n:
	g0 = *(*int32)(unsafe.Add(a, uint32(b)+180))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)))
	ak = *(*int32)(unsafe.Add(a, uint32(g4)))
	cm = 25494368
	if uint32(ak) < uint32(cm) {
		goto cX
	}
	cn = cm
cY:
	if uint32(ak) < 25494080 {
		goto cZ
	}
	co = cn
c0:
	aE = base.I32_div_s(ak-co, int32(24))
	if base.B2i32(uint32(aE) <= 14)&(int32(base.Ui32(int32(28671))>>(uint(aE)%32))&1) == 0 {
		goto i
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(i)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	al = *(*int32)(unsafe.Add(a, uint32(g6)))
	cp = 25494368
	if uint32(al) < uint32(cp) {
		goto c1
	}
	cq = cp
c2:
	if uint32(al) < 25494080 {
		goto c3
	}
	cr = cq
c4:
	cs = base.I32_div_s(al-cr, int32(24))
	if 14 < uint32(cs) {
		goto i
	}
	ct = int32(base.Ui32(int32(1536)) >> (uint(aE) % 32))
	cu = int32(1) << (uint(cs) % 32)
	if cu&27135 == 0 {
		goto c5
	}
	if ct&1 == 0 {
		H = i
		goto g
	}
c6:
	g7 = *(*int32)(unsafe.Add(a, uint32(ak)))
	g8 = *(*int32)(unsafe.Add(a, uint32(al)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = g8
	*(*int32)(unsafe.Add(a, uint32(b))) = g7
	m.StepsLeft = c - 1
	Fn11038(m, l0, 623, b, 1)
	a = m.M
	c = m.StepsLeft
	H = 0
	goto g
aU:
	cc = 1
	goto aV
aW:
	if cd == 0 {
		goto n
	}
	ce = *(*int32)(unsafe.Add(a, uint32(i+16)))
	gP = *(*int32)(unsafe.Add(a, uint32(ce)))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP)))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if gR != 25489056 {
		goto n
	}
	gS = *(*int32)(unsafe.Add(a, uint32(i+48)))
	if gS == 0 {
		goto n
	}
	gT = *(*int32)(unsafe.Add(a, uint32(ce+16)))
	gU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gT)+8))))
	gV = *(*int32)(unsafe.Add(a, uint32(i)))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	W = *(*int32)(unsafe.Add(a, uint32(gW)))
	if base.B2i32(uint32(W) < 25493792)|base.B2i32(25494656 <= uint32(W)) != 0 {
		goto c7
	}
	cf = 25494368
	if uint32(W) < uint32(cf) {
		goto c8
	}
	cg = cf
c9:
	if uint32(W) < 25494080 {
		goto da
	}
	ch = cg
db:
	ci = base.I32_div_s(W-ch, int32(24))
	if base.B2i32(14 < uint32(ci))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ci)%32))&1 == 0) != 0 {
		goto dc
	}
dd:
	goto n
dc:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	goto dd
c8:
	cg = 25494080
	goto c9
da:
	ch = 25493792
	goto db
cX:
	cn = 25494080
	goto cY
cZ:
	co = 25493792
	goto c0
c1:
	cq = 25494080
	goto c2
c3:
	cr = 25493792
	goto c4
c5:
	if cu&1536 == 0 {
		goto i
	}
	if ct&1 == 0 {
		goto c6
	}
	H = i
	goto g
aH:
	cx = 0
	*(*uint16)(unsafe.Add(a, uint32(w)+5)) = uint16(cx)
	hd = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+4)) = uint8(hd)
	*(*int32)(unsafe.Add(a, uint32(w))) = cw
	*(*uint8)(unsafe.Add(a, uint32(w)+7)) = uint8(cx)
	goto x
aI:
	*(*int64)(unsafe.Add(a, uint32(w))) = 0
	goto x
w:
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967296
	goto x
aJ:
	hs = *(*int32)(unsafe.Add(a, uint32(n)+12))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(hs-16))))
	if ht&8 != 0 {
		goto C
	}
	dd = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if dd&-4294967296 == -515396075520 {
		goto C
	}
	cA = base.I32_wrap_i64(dd)
	if cA == 0 {
		goto C
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(cA+40))))
	if hu&8 != 0 {
		cB = 602
		goto de
	}
C:
	cB = 605
de:
	cC = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, cB, cC, 1)
	a = m.M
	c = m.StepsLeft
	hv = *(*int32)(unsafe.Add(a, uint32(b)+180))
	hw = *(*int32)(unsafe.Add(a, uint32(b)+184))
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw
	I = cC
	goto f
aK:
	cE = 25494080
	goto aL
aM:
	cF = 25493792
	goto aN
aO:
	cH = 25494080
	goto aP
aQ:
	cI = 25493792
	goto aR
aS:
	if cL&1536 == 0 {
		goto i
	}
	if cK&1 == 0 {
		goto aT
	}
	I = n
	goto f
aD:
	hK = *(*int32)(unsafe.Add(a, uint32(aG)))
	cN = hK
	goto aE
aF:
	hP = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(hP-16))) = base.I64_extend_i32_u(B) | -498216206336
	aH = 1
	goto v
aG:
	hT = *(*int32)(unsafe.Add(a, uint32(l1)))
	id = int64(*(*uint32)(unsafe.Add(a, uint32(b)+104)))
	*(*int64)(unsafe.Add(a, uint32(hT-16))) = id | -498216206336
	hU = *(*int32)(unsafe.Add(a, uint32(b)+96))
	hV = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(hU))) = hV
	aH = 1
	goto v
}
func Fn6648(m *base.Module, l0 int32, l1 int32) int32 {
	var r uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, f, g, d, i, Q, R, S, T, U, w, x, V, W, X, y int32
	var Y, Z, aa, ab, z, ac, A, ad, ae, af, ag, ah, ai, aj, ak, al int32
	var am, an, j, B, C, D, k, l, s, ao, ap, aq, E, ar, as, at int32
	var au, F, av, G, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, t int32
	var H, aH, n, aI, h, e, I, J, aJ, K, aK, o, L, aL, N, aM int32
	var u, O, v, aN, p, aO, P, aP, q, aQ int32
	_, _ = ad, aw
	c = 0
	f = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if f == c {
		v = c
		goto a
	}
	if l1 != 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	k = f
	l = c
	s = D
d:
	r++
	if r&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(k) <= uint32(l) {
		goto e
	}
f:
	t = l
g:
	H = l + 1
	if H != f {
		k = t
		l = H
		s = s + 4
		goto d
	}
	h = t
	e = f
h:
	if h == e {
		v = c
		goto a
	}
	if uint32(e) <= uint32(h) {
		goto i
	}
	I = 2
	J = h << (uint(I) % 32)
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	K = J + aJ
	aK = *(*int32)(unsafe.Add(a, uint32(K)))
	if uint32(J+4) < uint32(e<<(uint(I)%32)) {
		goto j
	}
	O = e
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+128)) = O - 1
	v = aK
a:
	m.StepsLeft = b
	return v
l:
	P = 0
	aP = m.G0
	q = aP - 16
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(q))) = P
	m.StepsLeft = b - 1
	aQ = Fn10873(m, 8584077, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aQ
	base.Wasm_trap_unreachable()
	for {
	}
i:
	aN = m.G0
	p = aN - 16
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = e
	*(*int32)(unsafe.Add(a, uint32(p))) = h
	m.StepsLeft = b - 1
	aO = Fn10873(m, 8584077, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aO
	base.Wasm_trap_unreachable()
	for {
	}
m:
	aH = m.G0
	n = aH - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(n))) = d
	m.StepsLeft = b - 1
	aI = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = aI
	base.Wasm_trap_unreachable()
	for {
	}
c:
	g = f
	d = c
	i = c
n:
	r++
	if r&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	R = *(*int32)(unsafe.Add(a, uint32(Q+i)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+28))
	T = 0
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if U == T {
		j = g
		goto b
	}
	if uint32(g) <= uint32(d) {
		goto o
	}
p:
	j = d
b:
	B = d + 1
	C = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(B) < uint32(C) {
		g = j
		d = B
		i = i + 4
		goto n
	}
	h = j
	e = C
	goto h
o:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(w) <= uint32(d) {
		goto m
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	V = *(*int32)(unsafe.Add(a, uint32(x+g<<2)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+16))
	X = *(*int32)(unsafe.Add(a, uint32(W)+8))
	y = *(*int32)(unsafe.Add(a, uint32(X)+28))
	Y = *(*int32)(unsafe.Add(a, uint32(y)+4))
	Z = *(*int32)(unsafe.Add(a, uint32(x+i)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	z = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	ac = *(*int32)(unsafe.Add(a, uint32(z)+4))
	A = -4
	ad = 124
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac&A)+124))))
	af = *(*int32)(unsafe.Add(a, uint32(z)+52))
	ag = *(*int32)(unsafe.Add(a, uint32(af)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	ai = base.I32_div_u_s(ae, ah)
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y&A)+124))))
	ak = *(*int32)(unsafe.Add(a, uint32(y)+52))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	am = *(*int32)(unsafe.Add(a, uint32(al)+4))
	an = base.I32_div_u_s(aj, am)
	if uint32(ai) <= uint32(an) {
		j = g
		goto b
	}
	goto p
e:
	ao = *(*int32)(unsafe.Add(a, uint32(D+k<<2)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	E = *(*int32)(unsafe.Add(a, uint32(aq)+28))
	ar = *(*int32)(unsafe.Add(a, uint32(E)+4))
	as = *(*int32)(unsafe.Add(a, uint32(s)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+16))
	au = *(*int32)(unsafe.Add(a, uint32(at)+8))
	F = *(*int32)(unsafe.Add(a, uint32(au)+28))
	av = *(*int32)(unsafe.Add(a, uint32(F)+4))
	G = -4
	aw = 124
	ax = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av&G)+124))))
	ay = *(*int32)(unsafe.Add(a, uint32(F)+52))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	aB = base.I32_div_u_s(ax, aA)
	aC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar&G)+124))))
	aD = *(*int32)(unsafe.Add(a, uint32(E)+52))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	aG = base.I32_div_u_s(aC, aF)
	if uint32(aB) <= uint32(aG) {
		t = k
		goto g
	}
	goto f
j:
	o = K + 4
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = 4
	aL = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o-L))) = aL
	N = o + L
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	if uint32(N) < uint32(aM+u<<2) {
		o = N
		goto q
	}
	if u == 0 {
		goto l
	}
	O = u
	goto k
}
func Fn6826(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eH, kp, t, eI, u, eJ, bk, eK, au, Z, eL, kq, bl, eM, kr, cH int32
	var aa, bm, ks, eN, bn, ab, cI, x, kt, eO, eP, cJ, eQ, bo, y, ku int32
	var cK, eR, eS, kv, eT, eU, av, aw, bp, eV, cL, cM, eW, kw, c, eX int32
	var kx, ax, ac, eY, eZ, e0, e1, ky, cN, kz, e2, kA, kB, e3, kC, e4 int32
	var bq, e5, e6, kD, kE, e7, kF, q, e8, kG, br, e9, bs, cO, fa, bt int32
	var cP, bu, cQ, kH, cR, kI, bv, fb, kJ, fc, kK, bw, cS, fd, cT, cU int32
	var fe, ff, cV, kL, bx, fg, kM, fh, kN, cW, cX, kO, cY, cZ, fi, fj int32
	var fk, kP, fl, c0, c1, ay, kQ, fm, kR, kS, c2, c3, by, kT, fn, bz int32
	var V, c4, z, kU, fo, fp, c5, fq, bA, A, kV, c6, fr, fs, kW, ft int32
	var fu, az, aA, bB, fv, c7, c8, fw, kX, d, fx, kY, aB, ad, fy, fz int32
	var fA, fB, kZ, c9, k0, fC, k1, k2, fD, k3, fE, bC, fF, fG, k4, k5 int32
	var fH, da, B, k6, fI, fJ, db, fK, bD, C, k7, dc, fL, fM, k8, fN int32
	var fO, aC, aD, bE, fP, dd, de, fQ, k9, e, fR, la, aE, ae, fS, fT int32
	var fU, fV, lb, df, lc, fW, ld, le, fX, lf, fY, bF, fZ, f0, lg, lh int32
	var dg, li, lj, lk, ll, f1, f2, lm, ln, lo, f3, lp, lq, f4, f5, lr int32
	var f6, dh, D, ls, f7, f8, di, f9, bG, E, lt, dj, ga, gb, lu, gc int32
	var gd, aF, aG, bH, ge, dk, dl, gf, lv, f, gg, lw, aH, af, gh, gi int32
	var gj, gk, lx, dm, ly, gl, lz, lA, gm, lB, gn, bI, gp, gq, lC, lD int32
	var bJ, bK, lE, gr, bL, bM, gs, F, lF, bN, gt, dn, G, bO, gu, lG int32
	var do, gv, gw, lH, gx, gy, bP, aI, aJ, gz, dp, dq, gA, lI, g, gB int32
	var lJ, aK, ag, gC, gD, gE, gF, lK, dr, lL, gG, lM, lN, gH, lO, gI int32
	var bQ, gJ, gK, lP, lQ, lR, lS, gL, H, lT, bR, gM, ds, I, bS, gN int32
	var lU, dt, gO, gP, lV, gQ, gR, bT, aL, aM, gS, du, dv, gT, lW, h int32
	var gU, lX, aN, ah, gV, gW, gX, gY, lY, dw, lZ, gZ, l3, l4, g0, l5 int32
	var g1, bU, g2, g3, l6, l7, aO, dx, dy, dz, bV, w, v, g4, ai, aP int32
	var l8, W, bW, l9, g5, dA, g6, ma, g7, g8, mb, g9, dB, ha, mc, hb int32
	var hc, dC, bX, hd, bY, md, me, mf, mg, mh, he, mi, r, mj, hf, bZ int32
	var b0, dD, hg, dE, mk, b1, dF, b2, dG, ml, b3, hh, mm, hi, mn, dH int32
	var b4, hj, b5, b6, hk, hl, dI, mo, b7, hm, mp, hn, mq, dJ, dK, mr int32
	var b8, b9, ho, hp, hq, ms, hr, dL, dM, aQ, mt, hs, dN, mu, ht, dO int32
	var dP, ca, mv, hu, cb, aR, dQ, J, mw, hv, hw, dR, hx, cc, K, mx int32
	var dS, hy, hz, my, hA, hB, aS, aT, cd, hC, dT, dU, hD, mz, i, hE int32
	var mA, aU, aj, hF, hG, hH, hI, mB, dV, mC, hJ, mD, mE, hK, mF, hL int32
	var ce, hM, hN, mG, mH, mI, dW, aV, dX, mJ, hO, dY, hP, mK, dZ, hQ int32
	var mL, X, hR, hS, mM, mN, mO, hT, d0, mP, hU, mQ, cf, hV, hW, hX int32
	var d1, hY, mR, d2, mS, mT, mU, hZ, h0, mV, mW, mX, h1, mY, mZ, h2 int32
	var h3, aW, d3, m0, h4, d4, h5, m1, d5, h6, m2, Y, h7, h8, m3, m4 int32
	var m5, h9, d6, m6, ia, m7, ib, cg, ic, id, ie, d7, d8, d9, ch, m8 int32
	var ig, ci, aX, ih, L, m9, cj, ii, ea, N, ck, ij, na, eb, ik, il int32
	var nb, im, in, cl, aY, aZ, io, ec, ed, ip, nc, j, iq, nd, a0, ak int32
	var ir, is, it, iu, ne, ee, nf, iv, ng, nh, iw, ni, ix, cm, iy, iz int32
	var nj, nk, nl, nm, cn, iA, nn, co, iB, iC, cp, O, no, ef, iD, iE int32
	var np, iF, iG, a1, a2, cq, iH, eg, eh, iI, nq, k, iJ, nr, a3, al int32
	var iK, iL, iM, iN, ns, ei, nt, iO, nu, nv, iP, nw, iQ, cr, iR, iS int32
	var nx, ny, nz, iT, iU, P, nA, cs, iV, ej, Q, ct, iW, nB, ek, iX int32
	var iY, nC, iZ, i0, cu, a4, a5, i1, el, em, i2, nD, l, i3, nE, a6 int32
	var am, i4, i5, i6, i7, nF, en, nG, i8, nH, nI, i9, nJ, ja, cv, jb int32
	var jc, nK, nL, eo, jd, nM, nN, je, ep, nO, jf, jg, nP, nQ, nR, jh int32
	var nS, nT, ji, jj, a7, jk, eq, nU, jl, jm, er, jn, cw, R, nV, es int32
	var jo, jp, nW, jq, jr, a8, a9, cx, js, et, eu, jt, nX, n, ju, nY int32
	var ba, an, jv, jw, jx, jy, nZ, ev, n0, jz, n1, n2, jA, n3, jB, cy int32
	var jC, jD, n4, n5, n6, n7, ew, S, n8, jE, jF, ex, jG, cz, T, n9 int32
	var ey, jH, jI, oa, jJ, jK, bb, bc, cA, jL, ez, eA, jM, ob, o, jN int32
	var oc, bd, ao, jO, jP, jQ, jR, od, eB, oe, jS, of, og, jT, oh, jU int32
	var cB, jV, jW, oi, oj, ok, ap, aq, ol, om, on, be, oo, jX, jY, op int32
	var oq, or, jZ, os, ot, j0, j1, ar, bf, bg, ou, ov, j2, j3, as, ow int32
	var j4, eC, ox, j5, oy, cC, j6, j7, U, cD, oz, eD, j8, j9, oA, ka int32
	var kb, bh, cE, bi, kc, eE, eF, kd, oB, p, ke, oC, bj, at, kf, kg int32
	var kh, ki, oD, eG, oE, kj, oF, oG, kk, oH, kl, cF, km, kn, oI, oJ int32
	var oK, oL, s, ko, oM, cG, oN int32
	var oO, oP, oQ, oR, oS, oT, oU, oV, oW, oX, oY int64
	eH = 0
	kp = m.G0
	t = kp - 32
	m.G0 = t
	eI = l0 + 76
	u = l0 + 132
	eJ = l0 + 40
	bk = l0 + 112
	eK = 2
	au = eH
	Z = eH
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch eK {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
		ap = au
		aq = Z
	}
d:
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	ar = ol
	bf = ap
	bg = aq
f:
	if ar != 0 {
		goto ak
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	j3 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(j2) < uint32(j3) {
		goto al
	}
am:
	ox = *(*int32)(unsafe.Add(a, uint32(l2)))
	oY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(ox))) = oY
	s = 1
a:
	m.G0 = t + 32
	m.StepsLeft = b
	return s
b:
	ko = 0
	oM = m.G0
	cG = oM - 16
	m.G0 = cG
	*(*int32)(unsafe.Add(a, uint32(cG)+4)) = ko
	*(*int32)(unsafe.Add(a, uint32(cG))) = ko
	m.StepsLeft = b - 1
	oN = Fn10873(m, 8584077, cG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[6])) = oN
	base.Wasm_trap_unreachable()
	for {
	}
g:
	oL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = base.B2i32(oL == 1)
	goto a
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ab + 2
	om = *(*int32)(unsafe.Add(a, uint32(l0)))
	on = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	be = 0
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = be
	oo = 45
	*(*uint8)(unsafe.Add(a, uint32(t)+24)) = uint8(oo)
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = be
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = base.B2i32(on == 1)
	m.StepsLeft = b - 1
	jX = Fn5439(m, om, bl, t+16)
	a = m.M
	b = m.StepsLeft
	if jX == be {
		s = be
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_u(jX) | -498216206336
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	op = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if jY == op {
		goto ao
	}
	jZ = jY
ap:
	os = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(os+jZ<<2))) = bl
	ot = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ot + 1
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if j0 == 0 {
		goto b
	}
	j1 = j0 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = j1
	ar = j1
	bf = au
	bg = Z
	goto f
c:
	s = 0
	goto a
m:
	bV = dz
	w = dx
	v = dy
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch bV {
	case 0:
		goto aq
	case 1:
		goto ar
	default:
	}
	m.StepsLeft = b - 1
	mI = Fn6828(m, bk)
	a = m.M
	b = m.StepsLeft
	dW = mI
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dW != 5 {
		goto at
	}
	aV = t + 16
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if dX != 0 {
		goto au
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	hP = Fn1061(m, 184)
	a = m.M
	b = m.StepsLeft
	if hP == 0 {
		goto av
	}
	X = hP
	hR = dY
aw:
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 20
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(X))) = hR | 1
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = X + 24
	*(*int32)(unsafe.Add(a, uint32(aV))) = X
ax:
	hS = *(*int32)(unsafe.Add(a, uint32(u)+8))
	mM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if hS == mM {
		goto ay
	}
	hT = hS
az:
	d0 = hT + 1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d0
	if d0 == 0 {
		goto aA
	}
	mP = *(*int32)(unsafe.Add(a, uint32(u)+4))
	hU = mP + d0<<3
	mQ = *(*int32)(unsafe.Add(a, uint32(aV)))
	*(*int32)(unsafe.Add(a, uint32(hU-4))) = mQ
	*(*int32)(unsafe.Add(a, uint32(hU-8))) = 0
	d1 = 1
G:
	if d1 == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	hY = Fn6828(m, bk)
	a = m.M
	b = m.StepsLeft
	if hY != 6 {
		dW = hY
		goto as
	}
	mR = *(*int32)(unsafe.Add(a, uint32(l0)))
	d2 = *(*int32)(unsafe.Add(a, uint32(t)+16))
	mS = *(*int32)(unsafe.Add(a, uint32(d2)+8))
	mT = *(*int32)(unsafe.Add(a, uint32(d2)+4))
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	m.StepsLeft = b - 1
	hZ = Fn1191(m, mR, mS, mT, base.B2i32(mU == 1))
	a = m.M
	b = m.StepsLeft
	if hZ == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_u(hZ) | -498216206336
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	mV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if h0 == mV {
		goto aB
	}
	h1 = h0
aC:
	mY = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(mY+h1<<2))) = d2
	mZ = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = mZ + 1
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if h2 == 0 {
		goto b
	}
	h3 = h2 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = h3
	ar = h3
	bf = w
	bg = v
	goto f
aD:
	f6 = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if f6 != 44 {
		goto aE
	}
	bJ = ab + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bJ
	if uint32(aa) <= uint32(bJ) {
		bM = bJ
		goto H
	}
	bK = bJ
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	gr = lE - 9
	if base.B2i32(23 < uint32(gr))|base.B2i32(int32(1)<<(uint(gr)%32)&8388627 == 0) != 0 {
		bM = bK
		goto H
	}
	bL = bK + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bL
	if uint32(bL) < uint32(aa) {
		bK = bL
		goto aF
	}
	bM = bL
H:
	if uint32(aa) <= uint32(bM) {
		goto aG
	}
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	if lR == 34 {
		goto aH
	}
	gL = 12
	H = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	lT = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if lT == 1 {
		aO = gL
		goto h
	}
	bR = 1
	gM = *(*int32)(unsafe.Add(a, uint32(H)+120))
	ds = *(*int32)(unsafe.Add(a, uint32(H)+116))
	if uint32(gM) < uint32(ds) {
		goto aI
	}
	du = bR
	dv = bR
aJ:
	gT = 8511346
	lW = m.G0
	h = lW - 224
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = dv
	gU = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, h+213, gU, h+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = du
	m.StepsLeft = b - 1
	Fn2728(m, h+202, gU, h+32)
	a = m.M
	b = m.StepsLeft
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if lX == 1 {
		goto aK
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = gT
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = h + 213
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 202
	m.StepsLeft = b - 1
	Fn1069(m, l7, 87, h+16)
	a = m.M
	b = m.StepsLeft
aL:
	m.G0 = h + 224
	aO = gL
h:
	dx = au
	dy = aO
	dz = 0
	goto m
ah:
	e7 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if e7 != 0 {
		goto aM
	}
	goto b
aj:
	dx = au
	dy = Z
	dz = 2
	goto m
ai:
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if eL == 0 {
		goto b
	}
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	bl = *(*int32)(unsafe.Add(a, uint32(kq+eL<<3-4)))
	eM = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	if eM == 0 {
		goto b
	}
	kr = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	oO = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(kr+eM<<4-16))) = oO
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(aa) <= uint32(cH) {
		ab = cH
		goto I
	}
	bm = cH
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	eN = ks - 9
	if base.B2i32(23 < uint32(eN))|base.B2i32(int32(1)<<(uint(eN)%32)&8388627 == 0) != 0 {
		ab = bm
		goto I
	}
	bn = bm + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bn
	if uint32(bn) < uint32(aa) {
		bm = bn
		goto aN
	}
	ab = bn
I:
	if uint32(ab) < uint32(aa) {
		goto aD
	}
	cI = 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	kt = *(*int32)(unsafe.Add(a, uint32(x)+24))
	if kt == cI {
		goto g
	}
	eO = 1
	eP = *(*int32)(unsafe.Add(a, uint32(x)+120))
	cJ = *(*int32)(unsafe.Add(a, uint32(x)+116))
	if uint32(eP) < uint32(cJ) {
		goto aO
	}
	cL = cI
	cM = eO
aP:
	eW = 8426839
	kw = m.G0
	c = kw - 224
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cL
	eX = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, c+213, eX, c+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cM
	m.StepsLeft = b - 1
	Fn2728(m, c+202, eX, c+32)
	a = m.M
	b = m.StepsLeft
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if kx == 1 {
		goto aQ
	}
	kE = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eW
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = c + 213
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 202
	m.StepsLeft = b - 1
	Fn1069(m, kE, 87, c+16)
	a = m.M
	b = m.StepsLeft
aR:
	m.G0 = c + 224
	goto g
aO:
	eQ = cI
	bo = eO
	y = eP
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	switch ku - 10 {
	case 0:
		goto aT
	default:
	case 3:
		goto aU
	}
	av = eQ + 1
	aw = bo
	bp = y
o:
	eV = bp + 2
	if uint32(eV) < uint32(cJ) {
		eQ = av
		bo = aw
		y = eV
		goto aS
	}
	cL = av
	cM = aw
	goto aP
aT:
	eU = 1
	av = eU
	aw = bo + eU
	bp = y
	goto o
aU:
	cK = 1
	eR = bo + cK
	eS = y + 2
	if uint32(cJ) <= uint32(eS) {
		av = cK
		aw = eR
		bp = y
		goto o
	}
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(y)+2)))
	if kv == 10 {
		goto aV
	}
	eT = y
aW:
	av = cK
	aw = eR
	bp = eT
	goto o
aV:
	eT = eS
	goto aW
aQ:
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = 1
	ax = 0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ax
	ac = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = ac
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = ac
	eY = *(*int32)(unsafe.Add(a, uint32(ac)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = eY + 7456
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(c)+92)) = uint8(ax)
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(c)+164)) = uint8(ax)
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ac + 184
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = c + 88
	eZ = *(*int32)(unsafe.Add(a, uint32(ac)+88))
	if eZ != 0 {
		goto aX
	}
aY:
	cN = 1
J:
	kz = *(*int32)(unsafe.Add(a, uint32(ac+cN<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = kz
	e2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+84)) = uint8(e2)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cL
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = cM
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	kB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = eW
	if kA != 0 {
		goto aZ
	}
	e3 = 8637602
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = e3
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 202
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 213
	kC = m.G0
	e4 = 16
	bq = kC - e4
	m.G0 = bq
	*(*int32)(unsafe.Add(a, uint32(bq)+12)) = c
	m.StepsLeft = b - 1
	Fn6544(m, c+88, c+60, 0, 87, bq+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bq + e4
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if e5 != 0 {
		goto a1
	}
a2:
	e6 = *(*int32)(unsafe.Add(a, uint32(c)+192))
	if e6 != 0 {
		goto a3
	}
a4:
	m.StepsLeft = b - 1
	Fn3107(m, c+88)
	a = m.M
	b = m.StepsLeft
	goto aR
aX:
	e0 = 2
	e1 = *(*int32)(unsafe.Add(a, uint32(eY)+568))
	if e1 == 0 {
		cN = e0
		goto J
	}
	ky = *(*int32)(unsafe.Add(a, uint32(eZ)+296))
	if ky != e1 {
		cN = e0
		goto J
	}
	goto aY
aZ:
	e3 = kB
	goto a0
a1:
	m.StepsLeft = b - 1
	Fn1062(m, e5)
	a = m.M
	b = m.StepsLeft
	goto a2
a3:
	kD = *(*int32)(unsafe.Add(a, uint32(c)+196))
	m.StepsLeft = b - 1
	Fn3111(m, c+88, e6, kD)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 0
	goto a4
i:
	lr = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = base.B2i32(lr == 1)
	goto a
a5:
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if fH != 44 {
		goto a6
	}
	dx = V
	dy = Z
	dz = 1
	goto m
aM:
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	q = *(*int32)(unsafe.Add(a, uint32(kF+e7<<3-4)))
	e8 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	kG = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if e8 == kG {
		goto a7
	}
	fm = e8
a8:
	kR = *(*int32)(unsafe.Add(a, uint32(q)+4))
	oR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(kR+fm<<3))) = oR
	kS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = kS + 1
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(c3) <= uint32(c2) {
		V = c2
		goto K
	}
	by = c2
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	fn = kT - 9
	if base.B2i32(23 < uint32(fn))|base.B2i32(int32(1)<<(uint(fn)%32)&8388627 == 0) != 0 {
		V = by
		goto K
	}
	bz = by + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = bz
	if uint32(bz) < uint32(c3) {
		by = bz
		goto a9
	}
	V = bz
K:
	if uint32(V) < uint32(c3) {
		goto a5
	}
	c4 = 1
	z = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	kU = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if kU == c4 {
		goto i
	}
	fo = 1
	fp = *(*int32)(unsafe.Add(a, uint32(z)+120))
	c5 = *(*int32)(unsafe.Add(a, uint32(z)+116))
	if uint32(fp) < uint32(c5) {
		goto ba
	}
	c7 = c4
	c8 = fo
bb:
	fw = 8527196
	kX = m.G0
	d = kX - 224
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = c7
	fx = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, d+213, fx, d+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = c8
	m.StepsLeft = b - 1
	Fn2728(m, d+202, fx, d+32)
	a = m.M
	b = m.StepsLeft
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if kY == 1 {
		goto bc
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = fw
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 213
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 202
	m.StepsLeft = b - 1
	Fn1069(m, k5, 87, d+16)
	a = m.M
	b = m.StepsLeft
bd:
	m.G0 = d + 224
	goto i
a7:
	br = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e9 = q + 24
	if br == e9 {
		bt = 32
		goto L
	}
	bs = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if bs == 0 {
		bt = 1
		goto L
	}
	if 134217727 < uint32(bs) {
		goto be
	}
	cO = 1
	fa = bs << 4
	bt = bs<<(uint(cO)%32) | base.B2i32(7 < uint32(cO<<(uint(0-base.I32_clz(fa-cO))%32)-fa))
L:
	cP = bt << 3
	m.StepsLeft = b - 1
	bu = Fn1061(m, cP)
	a = m.M
	b = m.StepsLeft
	if br != e9 {
		goto bf
	}
	if bu != 0 {
		bw = bu
		cS = br
		goto M
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(q)))
	if cQ&1 != 0 {
		goto bg
	}
	kH = 1
	*(*uint8)(unsafe.Add(a, uint32(cQ)+73)) = uint8(kH)
	ay = 0
j:
	if ay == 0 {
		goto c
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	fm = kQ
	goto a8
p:
	ay = c1
	goto j
q:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = c0
	c1 = 1
	goto p
bf:
	if bu == 0 {
		goto bh
	}
	cW = bu
	cX = br
bi:
	kO = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if kO == 0 {
		goto bj
	}
	cY = cX
	cZ = cW
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oQ = *(*int64)(unsafe.Add(a, uint32(cY)))
	*(*int64)(unsafe.Add(a, uint32(cZ))) = oQ
	fi = 8
	fj = cY + fi
	fk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	kP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if uint32(fj) < uint32(fk+kP<<3) {
		cY = fj
		cZ = cZ + fi
		goto bk
	}
	fl = fk
bl:
	m.StepsLeft = b - 1
	Fn1062(m, fl)
	a = m.M
	b = m.StepsLeft
	c0 = cW
	goto q
M:
	fd = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if fd == 0 {
		c0 = bw
		goto q
	}
	cT = cS
	cU = bw
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oP = *(*int64)(unsafe.Add(a, uint32(cT)))
	*(*int64)(unsafe.Add(a, uint32(cU))) = oP
	fe = 8
	ff = cT + fe
	if uint32(ff) < uint32(cS+fd<<3) {
		cT = ff
		cU = cU + fe
		goto bm
	}
	c0 = bw
	goto q
bg:
	bv = 0
	fb = cQ & -2
	kJ = *(*int32)(unsafe.Add(a, uint32(fb)+112))
	m.StepsLeft = b - 1
	fc = Fn5610(m, kJ, bv, cP, bv, fb)
	a = m.M
	b = m.StepsLeft
	if fc == bv {
		c1 = bv
		goto p
	}
	kK = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bw = fc
	cS = kK
	goto M
be:
	cR = *(*int32)(unsafe.Add(a, uint32(q)))
	if cR&1 == 0 {
		kI = 1
		*(*uint8)(unsafe.Add(a, uint32(cR)+74)) = uint8(kI)
		ay = 0
		goto j
	}
	m.StepsLeft = b - 1
	Fn6732(m, cR&-2)
	a = m.M
	b = m.StepsLeft
	ay = 0
	goto j
bh:
	cV = *(*int32)(unsafe.Add(a, uint32(q)))
	if cV&1 == 0 {
		goto bn
	}
	bx = 0
	fg = cV & -2
	kM = *(*int32)(unsafe.Add(a, uint32(fg)+112))
	m.StepsLeft = b - 1
	fh = Fn5610(m, kM, bx, cP, bx, fg)
	a = m.M
	b = m.StepsLeft
	if fh == bx {
		c1 = bx
		goto p
	}
	kN = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cW = fh
	cX = kN
	goto bi
bn:
	kL = 1
	*(*uint8)(unsafe.Add(a, uint32(cV)+73)) = uint8(kL)
	ay = 0
	goto j
bj:
	fl = cX
	goto bl
ba:
	fq = c4
	bA = fo
	A = fp
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kV = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	switch kV - 10 {
	case 0:
		goto bp
	default:
	case 3:
		goto bq
	}
	az = fq + 1
	aA = bA
	bB = A
r:
	fv = bB + 2
	if uint32(fv) < uint32(c5) {
		fq = az
		bA = aA
		A = fv
		goto bo
	}
	c7 = az
	c8 = aA
	goto bb
bp:
	fu = 1
	az = fu
	aA = bA + fu
	bB = A
	goto r
bq:
	c6 = 1
	fr = bA + c6
	fs = A + 2
	if uint32(c5) <= uint32(fs) {
		az = c6
		aA = fr
		bB = A
		goto r
	}
	kW = int32(*(*uint16)(unsafe.Add(a, uint32(A)+2)))
	if kW == 10 {
		goto br
	}
	ft = A
bs:
	az = c6
	aA = fr
	bB = ft
	goto r
br:
	ft = fs
	goto bs
bc:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = aB
	ad = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = ad
	fy = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = fy + 7456
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(aB)
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(d)+172)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = ad + 184
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = d + 88
	fz = *(*int32)(unsafe.Add(a, uint32(ad)+88))
	if fz != 0 {
		goto bt
	}
bu:
	c9 = 1
N:
	k0 = *(*int32)(unsafe.Add(a, uint32(ad+c9<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = k0
	fC = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(fC)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = fC
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = c7
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = c8
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	k2 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = fw
	if k1 != 0 {
		goto bv
	}
	fD = 8637602
bw:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = fD
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 202
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 213
	k3 = m.G0
	fE = 16
	bC = k3 - fE
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+12)) = d
	m.StepsLeft = b - 1
	Fn6544(m, d+88, d+60, 0, 87, bC+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bC + fE
	fF = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if fF != 0 {
		goto bx
	}
by:
	fG = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if fG != 0 {
		goto bz
	}
bA:
	m.StepsLeft = b - 1
	Fn3107(m, d+88)
	a = m.M
	b = m.StepsLeft
	goto bd
bt:
	fA = 2
	fB = *(*int32)(unsafe.Add(a, uint32(fy)+568))
	if fB == 0 {
		c9 = fA
		goto N
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(fz)+296))
	if kZ != fB {
		c9 = fA
		goto N
	}
	goto bu
bv:
	fD = k2
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn1062(m, fF)
	a = m.M
	b = m.StepsLeft
	goto by
bz:
	k4 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	m.StepsLeft = b - 1
	Fn3111(m, d+88, fG, k4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	goto bA
bB:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = V + 2
	dg = 0
	li = *(*int32)(unsafe.Add(a, uint32(l0)))
	lj = *(*int32)(unsafe.Add(a, uint32(q)+8))
	lk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	m.StepsLeft = b - 1
	f1 = Fn1191(m, li, lj, lk, base.B2i32(ll == 1))
	a = m.M
	b = m.StepsLeft
	if f1 == dg {
		s = dg
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_u(f1) | -498216206336
	f2 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if f2 == lm {
		goto bC
	}
	f3 = f2
bD:
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(lp+f3<<2))) = q
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = lq + 1
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if f4 != 0 {
		goto bE
	}
	goto b
a6:
	if fH == 93 {
		goto bB
	}
	da = 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	k6 = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if k6 == da {
		goto i
	}
	fI = 1
	fJ = *(*int32)(unsafe.Add(a, uint32(B)+120))
	db = *(*int32)(unsafe.Add(a, uint32(B)+116))
	if uint32(fJ) < uint32(db) {
		goto bF
	}
	dd = da
	de = fI
bG:
	fQ = 8413318
	k9 = m.G0
	e = k9 - 224
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = dd
	fR = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, e+213, fR, e+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = de
	m.StepsLeft = b - 1
	Fn2728(m, e+202, fR, e+32)
	a = m.M
	b = m.StepsLeft
	la = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if la == 1 {
		goto bH
	}
	lh = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fQ
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 213
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 202
	m.StepsLeft = b - 1
	Fn1069(m, lh, 87, e+16)
	a = m.M
	b = m.StepsLeft
bI:
	m.G0 = e + 224
	goto i
bF:
	fK = da
	bD = fI
	C = fJ
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(C))))
	switch k7 - 10 {
	case 0:
		goto bK
	default:
	case 3:
		goto bL
	}
	aC = fK + 1
	aD = bD
	bE = C
s:
	fP = bE + 2
	if uint32(fP) < uint32(db) {
		fK = aC
		bD = aD
		C = fP
		goto bJ
	}
	dd = aC
	de = aD
	goto bG
bK:
	fO = 1
	aC = fO
	aD = bD + fO
	bE = C
	goto s
bL:
	dc = 1
	fL = bD + dc
	fM = C + 2
	if uint32(db) <= uint32(fM) {
		aC = dc
		aD = fL
		bE = C
		goto s
	}
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(C)+2)))
	if k8 == 10 {
		goto bM
	}
	fN = C
bN:
	aC = dc
	aD = fL
	bE = fN
	goto s
bM:
	fN = fM
	goto bN
bH:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = aE
	ae = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = ae
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = ae
	fS = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = fS + 7456
	*(*uint8)(unsafe.Add(a, uint32(e)+144)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(aE)
	*(*int64)(unsafe.Add(a, uint32(e)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(e)+164)) = uint8(aE)
	*(*uint8)(unsafe.Add(a, uint32(e)+172)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = ae + 184
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = e + 88
	fT = *(*int32)(unsafe.Add(a, uint32(ae)+88))
	if fT != 0 {
		goto bO
	}
bP:
	df = 1
O:
	lc = *(*int32)(unsafe.Add(a, uint32(ae+df<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = lc
	fW = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(fW)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = fW
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = dd
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = de
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	le = *(*int32)(unsafe.Add(a, uint32(B)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = fQ
	if ld != 0 {
		goto bQ
	}
	fX = 8637602
bR:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = fX
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 202
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 213
	lf = m.G0
	fY = 16
	bF = lf - fY
	m.G0 = bF
	*(*int32)(unsafe.Add(a, uint32(bF)+12)) = e
	m.StepsLeft = b - 1
	Fn6544(m, e+88, e+60, 0, 87, bF+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bF + fY
	fZ = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if fZ != 0 {
		goto bS
	}
bT:
	f0 = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if f0 != 0 {
		goto bU
	}
bV:
	m.StepsLeft = b - 1
	Fn3107(m, e+88)
	a = m.M
	b = m.StepsLeft
	goto bI
bO:
	fU = 2
	fV = *(*int32)(unsafe.Add(a, uint32(fS)+568))
	if fV == 0 {
		df = fU
		goto O
	}
	lb = *(*int32)(unsafe.Add(a, uint32(fT)+296))
	if lb != fV {
		df = fU
		goto O
	}
	goto bP
bQ:
	fX = le
	goto bR
bS:
	m.StepsLeft = b - 1
	Fn1062(m, fZ)
	a = m.M
	b = m.StepsLeft
	goto bT
bU:
	lg = *(*int32)(unsafe.Add(a, uint32(e)+196))
	m.StepsLeft = b - 1
	Fn3111(m, e+88, f0, lg)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 0
	goto bV
bC:
	m.StepsLeft = b - 1
	ln = Fn11117(m, eJ, 8, 32)
	a = m.M
	b = m.StepsLeft
	if ln == 0 {
		s = dg
		goto a
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	f3 = lo
	goto bD
bE:
	f5 = f4 - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = f5
	ar = f5
	bf = V
	bg = Z
	goto f
aE:
	if f6 == 125 {
		goto an
	}
	dh = 1
	D = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	ls = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if ls == dh {
		goto g
	}
	f7 = 1
	f8 = *(*int32)(unsafe.Add(a, uint32(D)+120))
	di = *(*int32)(unsafe.Add(a, uint32(D)+116))
	if uint32(f8) < uint32(di) {
		goto bW
	}
	dk = dh
	dl = f7
bX:
	gf = 8426882
	lv = m.G0
	f = lv - 224
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = dk
	gg = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, f+213, gg, f+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = dl
	m.StepsLeft = b - 1
	Fn2728(m, f+202, gg, f+32)
	a = m.M
	b = m.StepsLeft
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if lw == 1 {
		goto bY
	}
	lD = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = gf
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = f + 213
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 202
	m.StepsLeft = b - 1
	Fn1069(m, lD, 87, f+16)
	a = m.M
	b = m.StepsLeft
bZ:
	m.G0 = f + 224
	goto g
bW:
	f9 = dh
	bG = f7
	E = f8
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	switch lt - 10 {
	case 0:
		goto b1
	default:
	case 3:
		goto b2
	}
	aF = f9 + 1
	aG = bG
	bH = E
t:
	ge = bH + 2
	if uint32(ge) < uint32(di) {
		f9 = aF
		bG = aG
		E = ge
		goto b0
	}
	dk = aF
	dl = aG
	goto bX
b1:
	gd = 1
	aF = gd
	aG = bG + gd
	bH = E
	goto t
b2:
	dj = 1
	ga = bG + dj
	gb = E + 2
	if uint32(di) <= uint32(gb) {
		aF = dj
		aG = ga
		bH = E
		goto t
	}
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(E)+2)))
	if lu == 10 {
		goto b3
	}
	gc = E
b4:
	aF = dj
	aG = ga
	bH = gc
	goto t
b3:
	gc = gb
	goto b4
bY:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = aH
	af = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = af
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = af
	gh = *(*int32)(unsafe.Add(a, uint32(af)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = gh + 7456
	*(*uint8)(unsafe.Add(a, uint32(f)+144)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(aH)
	*(*int64)(unsafe.Add(a, uint32(f)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(aH)
	*(*uint8)(unsafe.Add(a, uint32(f)+172)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = af + 184
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = f + 88
	gi = *(*int32)(unsafe.Add(a, uint32(af)+88))
	if gi != 0 {
		goto b5
	}
b6:
	dm = 1
P:
	ly = *(*int32)(unsafe.Add(a, uint32(af+dm<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = ly
	gl = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(gl)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = gl
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = dk
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = dl
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(D)+12)))
	lA = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = gf
	if lz != 0 {
		goto b7
	}
	gm = 8637602
b8:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = gm
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 202
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 213
	lB = m.G0
	gn = 16
	bI = lB - gn
	m.G0 = bI
	*(*int32)(unsafe.Add(a, uint32(bI)+12)) = f
	m.StepsLeft = b - 1
	Fn6544(m, f+88, f+60, 0, 87, bI+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bI + gn
	gp = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if gp != 0 {
		goto b9
	}
ca:
	gq = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if gq != 0 {
		goto cb
	}
cc:
	m.StepsLeft = b - 1
	Fn3107(m, f+88)
	a = m.M
	b = m.StepsLeft
	goto bZ
b5:
	gj = 2
	gk = *(*int32)(unsafe.Add(a, uint32(gh)+568))
	if gk == 0 {
		dm = gj
		goto P
	}
	lx = *(*int32)(unsafe.Add(a, uint32(gi)+296))
	if lx != gk {
		dm = gj
		goto P
	}
	goto b6
b7:
	gm = lA
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn1062(m, gp)
	a = m.M
	b = m.StepsLeft
	goto ca
cb:
	lC = *(*int32)(unsafe.Add(a, uint32(f)+196))
	m.StepsLeft = b - 1
	Fn3111(m, f+88, gq, lC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = 0
	goto cc
aG:
	gs = 12
	F = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	lF = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if lF == 1 {
		aO = gs
		goto h
	}
	bN = 1
	gt = *(*int32)(unsafe.Add(a, uint32(F)+120))
	dn = *(*int32)(unsafe.Add(a, uint32(F)+116))
	if uint32(gt) < uint32(dn) {
		goto cd
	}
	dp = bN
	dq = bN
ce:
	gA = 8527152
	lI = m.G0
	g = lI - 224
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = dq
	gB = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, g+213, gB, g+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = dp
	m.StepsLeft = b - 1
	Fn2728(m, g+202, gB, g+32)
	a = m.M
	b = m.StepsLeft
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if lJ == 1 {
		goto cf
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = gA
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = g + 213
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 202
	m.StepsLeft = b - 1
	Fn1069(m, lQ, 87, g+16)
	a = m.M
	b = m.StepsLeft
cg:
	m.G0 = g + 224
	aO = gs
	goto h
cd:
	G = gt
	bO = bN
	gu = bN
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lG = int32(*(*uint16)(unsafe.Add(a, uint32(G))))
	switch lG - 10 {
	case 0:
		goto ci
	default:
	case 3:
		goto cj
	}
	bP = G
	aI = bO
	aJ = gu + 1
u:
	gz = bP + 2
	if uint32(gz) < uint32(dn) {
		G = gz
		bO = aI
		gu = aJ
		goto ch
	}
	dp = aI
	dq = aJ
	goto ce
ci:
	gy = 1
	bP = G
	aI = bO + gy
	aJ = gy
	goto u
cj:
	do = 1
	gv = bO + do
	gw = G + 2
	if uint32(dn) <= uint32(gw) {
		bP = G
		aI = gv
		aJ = do
		goto u
	}
	lH = int32(*(*uint16)(unsafe.Add(a, uint32(G)+2)))
	if lH == 10 {
		goto ck
	}
	gx = G
cl:
	bP = gx
	aI = gv
	aJ = do
	goto u
ck:
	gx = gw
	goto cl
cf:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = aK
	ag = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = ag
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = ag
	gC = *(*int32)(unsafe.Add(a, uint32(ag)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = gC + 7456
	*(*uint8)(unsafe.Add(a, uint32(g)+144)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(aK)
	*(*int64)(unsafe.Add(a, uint32(g)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(g)+164)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(g)+172)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = ag + 184
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = g + 88
	gD = *(*int32)(unsafe.Add(a, uint32(ag)+88))
	if gD != 0 {
		goto cm
	}
cn:
	dr = 1
Q:
	lL = *(*int32)(unsafe.Add(a, uint32(ag+dr<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = lL
	gG = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+84)) = uint8(gG)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = gG
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = dq
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = dp
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(F)+12)))
	lN = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = gA
	if lM != 0 {
		goto co
	}
	gH = 8637602
cp:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = gH
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 202
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 213
	lO = m.G0
	gI = 16
	bQ = lO - gI
	m.G0 = bQ
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = g
	m.StepsLeft = b - 1
	Fn6544(m, g+88, g+60, 0, 87, bQ+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bQ + gI
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if gJ != 0 {
		goto cq
	}
cr:
	gK = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if gK != 0 {
		goto cs
	}
ct:
	m.StepsLeft = b - 1
	Fn3107(m, g+88)
	a = m.M
	b = m.StepsLeft
	goto cg
cm:
	gE = 2
	gF = *(*int32)(unsafe.Add(a, uint32(gC)+568))
	if gF == 0 {
		dr = gE
		goto Q
	}
	lK = *(*int32)(unsafe.Add(a, uint32(gD)+296))
	if lK != gF {
		dr = gE
		goto Q
	}
	goto cn
co:
	gH = lN
	goto cp
cq:
	m.StepsLeft = b - 1
	Fn1062(m, gJ)
	a = m.M
	b = m.StepsLeft
	goto cr
cs:
	lP = *(*int32)(unsafe.Add(a, uint32(g)+196))
	m.StepsLeft = b - 1
	Fn3111(m, g+88, gK, lP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	goto ct
aH:
	m.StepsLeft = b - 1
	lS = Fn6827(m, bk)
	a = m.M
	b = m.StepsLeft
	aO = lS
	goto h
aI:
	I = gM
	bS = bR
	gN = bR
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lU = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	switch lU - 10 {
	case 0:
		goto cv
	default:
	case 3:
		goto cw
	}
	bT = I
	aL = bS
	aM = gN + 1
v:
	gS = bT + 2
	if uint32(gS) < uint32(ds) {
		I = gS
		bS = aL
		gN = aM
		goto cu
	}
	du = aL
	dv = aM
	goto aJ
cv:
	gR = 1
	bT = I
	aL = bS + gR
	aM = gR
	goto v
cw:
	dt = 1
	gO = bS + dt
	gP = I + 2
	if uint32(ds) <= uint32(gP) {
		bT = I
		aL = gO
		aM = dt
		goto v
	}
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(I)+2)))
	if lV == 10 {
		goto cx
	}
	gQ = I
cy:
	bT = gQ
	aL = gO
	aM = dt
	goto v
cx:
	gQ = gP
	goto cy
aK:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = aN
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = ah
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = ah
	gV = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = gV + 7456
	*(*uint8)(unsafe.Add(a, uint32(h)+144)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(h)+92)) = uint8(aN)
	*(*int64)(unsafe.Add(a, uint32(h)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(h)+164)) = uint8(aN)
	*(*uint8)(unsafe.Add(a, uint32(h)+172)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = ah + 184
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = h + 88
	gW = *(*int32)(unsafe.Add(a, uint32(ah)+88))
	if gW != 0 {
		goto cz
	}
cA:
	dw = 1
R:
	lZ = *(*int32)(unsafe.Add(a, uint32(ah+dw<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = lZ
	gZ = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+84)) = uint8(gZ)
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = gZ
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = dv
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = du
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+12)))
	l4 = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = gT
	if l3 != 0 {
		goto cB
	}
	g0 = 8637602
cC:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = g0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 202
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 213
	l5 = m.G0
	g1 = 16
	bU = l5 - g1
	m.G0 = bU
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = h
	m.StepsLeft = b - 1
	Fn6544(m, h+88, h+60, 0, 87, bU+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = bU + g1
	g2 = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if g2 != 0 {
		goto cD
	}
cE:
	g3 = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if g3 != 0 {
		goto cF
	}
cG:
	m.StepsLeft = b - 1
	Fn3107(m, h+88)
	a = m.M
	b = m.StepsLeft
	goto aL
cz:
	gX = 2
	gY = *(*int32)(unsafe.Add(a, uint32(gV)+568))
	if gY == 0 {
		dw = gX
		goto R
	}
	lY = *(*int32)(unsafe.Add(a, uint32(gW)+296))
	if lY != gY {
		dw = gX
		goto R
	}
	goto cA
cB:
	g0 = l4
	goto cC
cD:
	m.StepsLeft = b - 1
	Fn1062(m, g2)
	a = m.M
	b = m.StepsLeft
	goto cE
cF:
	l6 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	m.StepsLeft = b - 1
	Fn3111(m, h+88, g3, l6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = 0
	goto cG
cH:
	bV = 1
	w = aR
	goto n
k:
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = base.B2i32(ok == 1)
	goto a
cI:
	n7 = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if n7 == 58 {
		goto cH
	}
	ew = 1
	S = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	n8 = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if n8 == ew {
		goto k
	}
	jE = 1
	jF = *(*int32)(unsafe.Add(a, uint32(S)+120))
	ex = *(*int32)(unsafe.Add(a, uint32(S)+116))
	if uint32(jF) < uint32(ex) {
		goto cJ
	}
	ez = ew
	eA = jE
cK:
	jM = 8426933
	ob = m.G0
	o = ob - 224
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = ez
	jN = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, o+213, jN, o+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = eA
	m.StepsLeft = b - 1
	Fn2728(m, o+202, jN, o+32)
	a = m.M
	b = m.StepsLeft
	oc = int32(*(*uint8)(unsafe.Add(a, uint32(S)+4)))
	if oc == 1 {
		goto cL
	}
	oj = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = jM
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = o + 213
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 202
	m.StepsLeft = b - 1
	Fn1069(m, oj, 87, o+16)
	a = m.M
	b = m.StepsLeft
cM:
	m.G0 = o + 224
	goto k
w:
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = base.B2i32(n6 == 1)
	goto a
cN:
	eq = 1
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if nU == eq {
		goto w
	}
	jl = 1
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	er = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if uint32(jm) < uint32(er) {
		goto cO
	}
	et = eq
	eu = jl
cP:
	jt = 8443674
	nX = m.G0
	n = nX - 224
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = et
	ju = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, n+213, ju, n+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = eu
	m.StepsLeft = b - 1
	Fn2728(m, n+202, ju, n+32)
	a = m.M
	b = m.StepsLeft
	nY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if nY == 1 {
		goto cQ
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = jt
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = n + 213
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 202
	m.StepsLeft = b - 1
	Fn1069(m, n5, 87, n+16)
	a = m.M
	b = m.StepsLeft
cR:
	m.G0 = n + 224
	goto w
ar:
	jk = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = w + jk
	bV = jk
	goto n
aq:
	g4 = 0
	if v != 0 {
		goto cS
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aP&512 == 0 {
		bY = ai
		goto S
	}
	if aP&2048 != 0 {
		goto cT
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if aP&64 != 0 {
		goto cU
	}
	W = l8
cV:
	bW = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if aP&1024 != 0 {
		goto cW
	}
	mb = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	g9 = (mb + 208) & 255
	if uint32(bW) < 2 {
		bX = g9
		goto x
	}
	dB = W + 2
	ha = g9
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mc = int32(*(*uint16)(unsafe.Add(a, uint32(dB))))
	hb = ha*10 + (mc+208)&255
	hc = dB + 2
	if uint32(hc) < uint32(W+bW<<1) {
		dB = hc
		ha = hb
		goto cX
	}
	dC = hb
cY:
	if dC < 0 {
		bY = ai
		goto S
	}
	bX = dC
x:
	hd = 1
	bY = bX<<(uint(hd)%32) | hd
S:
	md = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if md != 1 {
		goto T
	}
	me = *(*int32)(unsafe.Add(a, uint32(l0)))
	mf = *(*int32)(unsafe.Add(a, uint32(me)+112))
	mg = *(*int32)(unsafe.Add(a, uint32(mf)+uint32(_consts[5])))
	mh = *(*int32)(unsafe.Add(a, uint32(mg)+1476))
	if bY != mh {
		goto T
	}
	s = 1
	goto a
cS:
	switch v - 11 {
	case 0:
		s = g4
		goto a
	case 1:
		goto w
	default:
		goto cN
	}
cT:
	bX = int32(uint32(aP) >> 16)
	goto x
cU:
	W = ai + 8
	goto cV
cW:
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	g5 = (l9 - 48) & 255
	if uint32(bW) < 2 {
		bX = g5
		goto x
	}
	dA = W + 1
	g6 = g5
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	g7 = g6*10 + (ma-48)&255
	g8 = dA + 1
	if uint32(g8) < uint32(W+bW) {
		dA = g8
		g6 = g7
		goto cZ
	}
	dC = g7
	goto cY
T:
	he = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if he == 0 {
		goto b
	}
	mi = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	r = *(*int32)(unsafe.Add(a, uint32(mi+he<<3-4)))
	mj = *(*int32)(unsafe.Add(a, uint32(r)+16))
	hf = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if mj == hf {
		goto c0
	}
	hs = hf
c1:
	dN = hs + 1
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = dN
	if dN != 0 {
		goto c2
	}
	goto b
c0:
	bZ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if bZ == r+24 {
		goto c3
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if b0 == 0 {
		goto c4
	}
	if uint32(b0) <= 67108863 {
		goto c5
	}
	dE = *(*int32)(unsafe.Add(a, uint32(r)))
	if dE&1 != 0 {
		goto c6
	}
	mk = 1
	*(*uint8)(unsafe.Add(a, uint32(dE)+74)) = uint8(mk)
	aQ = 0
l:
	if aQ == 0 {
		s = g4
		goto a
	}
	mt = *(*int32)(unsafe.Add(a, uint32(r)+8))
	hs = mt
	goto c1
y:
	dF = b1 << 4
	m.StepsLeft = b - 1
	b2 = Fn1061(m, dF)
	a = m.M
	b = m.StepsLeft
	if r+24 == bZ {
		goto c7
	}
	if b2 == 0 {
		goto c8
	}
	dJ = bZ
	dK = b2
c9:
	mr = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if mr == 0 {
		goto da
	}
	b8 = dK
	b9 = dJ
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oU = *(*int64)(unsafe.Add(a, uint32(b9)+8))
	*(*int64)(unsafe.Add(a, uint32(b8)+8)) = oU
	oV = *(*int64)(unsafe.Add(a, uint32(b9)))
	*(*int64)(unsafe.Add(a, uint32(b8))) = oV
	ho = 16
	hp = b9 + ho
	hq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ms = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(hp) < uint32(hq+ms<<4) {
		b8 = b8 + ho
		b9 = hp
		goto db
	}
	hr = hq
dc:
	m.StepsLeft = b - 1
	Fn1062(m, hr)
	a = m.M
	b = m.StepsLeft
	dL = dK
U:
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = b1
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = dL
	dM = 1
V:
	aQ = dM
	goto l
c3:
	b1 = 16
	goto y
c4:
	b1 = 1
	goto y
c5:
	dD = 1
	hg = b0 << 5
	b1 = b0<<(uint(dD)%32) | base.B2i32(15 < uint32(dD<<(uint(0-base.I32_clz(hg-dD))%32)-hg))
	goto y
c6:
	m.StepsLeft = b - 1
	Fn6732(m, dE&-2)
	a = m.M
	b = m.StepsLeft
	aQ = 0
	goto l
c7:
	if b2 == 0 {
		goto dd
	}
	dH = bZ
	b4 = b2
de:
	hj = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hj == 0 {
		dL = b4
		goto U
	}
	b5 = b4
	b6 = dH
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oS = *(*int64)(unsafe.Add(a, uint32(b6)+8))
	*(*int64)(unsafe.Add(a, uint32(b5)+8)) = oS
	oT = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(b5))) = oT
	hk = 16
	hl = b6 + hk
	if uint32(hl) < uint32(dH+hj<<4) {
		b5 = b5 + hk
		b6 = hl
		goto df
	}
	dL = b4
	goto U
dd:
	dG = *(*int32)(unsafe.Add(a, uint32(r)))
	if dG&1 == 0 {
		goto dg
	}
	b3 = 0
	hh = dG & -2
	mm = *(*int32)(unsafe.Add(a, uint32(hh)+112))
	m.StepsLeft = b - 1
	hi = Fn5610(m, mm, b3, dF, b3, hh)
	a = m.M
	b = m.StepsLeft
	if hi == b3 {
		dM = b3
		goto V
	}
	mn = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dH = mn
	b4 = hi
	goto de
dg:
	ml = 1
	*(*uint8)(unsafe.Add(a, uint32(dG)+73)) = uint8(ml)
	aQ = 0
	goto l
c8:
	dI = *(*int32)(unsafe.Add(a, uint32(r)))
	if dI&1 == 0 {
		goto dh
	}
	b7 = 0
	hm = dI & -2
	mp = *(*int32)(unsafe.Add(a, uint32(hm)+112))
	m.StepsLeft = b - 1
	hn = Fn5610(m, mp, b7, dF, b7, hm)
	a = m.M
	b = m.StepsLeft
	if hn == b7 {
		dM = b7
		goto V
	}
	mq = *(*int32)(unsafe.Add(a, uint32(r)+4))
	dJ = mq
	dK = hn
	goto c9
dh:
	mo = 1
	*(*uint8)(unsafe.Add(a, uint32(dI)+73)) = uint8(mo)
	aQ = 0
	goto l
da:
	hr = dJ
	goto dc
c2:
	mu = *(*int32)(unsafe.Add(a, uint32(r)+4))
	ht = mu + dN<<4
	*(*int32)(unsafe.Add(a, uint32(ht-8))) = bY
	*(*int64)(unsafe.Add(a, uint32(ht-16))) = -523986010112
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	dP = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(dP) <= uint32(dO) {
		aR = dO
		goto W
	}
	ca = dO
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mv = int32(*(*uint16)(unsafe.Add(a, uint32(ca))))
	hu = mv - 9
	if base.B2i32(23 < uint32(hu))|base.B2i32(int32(1)<<(uint(hu)%32)&8388627 == 0) != 0 {
		aR = ca
		goto W
	}
	cb = ca + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cb
	if uint32(cb) < uint32(dP) {
		ca = cb
		goto di
	}
	aR = cb
W:
	if uint32(aR) < uint32(dP) {
		goto cI
	}
	dQ = 1
	J = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	mw = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if mw == dQ {
		goto k
	}
	hv = 1
	hw = *(*int32)(unsafe.Add(a, uint32(J)+120))
	dR = *(*int32)(unsafe.Add(a, uint32(J)+116))
	if uint32(hw) < uint32(dR) {
		goto dj
	}
	dT = dQ
	dU = hv
dk:
	hD = 8527237
	mz = m.G0
	i = mz - 224
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = dT
	hE = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, i+213, hE, i+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = dU
	m.StepsLeft = b - 1
	Fn2728(m, i+202, hE, i+32)
	a = m.M
	b = m.StepsLeft
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if mA == 1 {
		goto dl
	}
	mH = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = hD
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = i + 213
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 202
	m.StepsLeft = b - 1
	Fn1069(m, mH, 87, i+16)
	a = m.M
	b = m.StepsLeft
dm:
	m.G0 = i + 224
	goto k
dj:
	hx = dQ
	cc = hv
	K = hw
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	switch mx - 10 {
	case 0:
		goto do
	default:
	case 3:
		goto dp
	}
	aS = hx + 1
	aT = cc
	cd = K
z:
	hC = cd + 2
	if uint32(hC) < uint32(dR) {
		hx = aS
		cc = aT
		K = hC
		goto dn
	}
	dT = aS
	dU = aT
	goto dk
do:
	hB = 1
	aS = hB
	aT = cc + hB
	cd = K
	goto z
dp:
	dS = 1
	hy = cc + dS
	hz = K + 2
	if uint32(dR) <= uint32(hz) {
		aS = dS
		aT = hy
		cd = K
		goto z
	}
	my = int32(*(*uint16)(unsafe.Add(a, uint32(K)+2)))
	if my == 10 {
		goto dq
	}
	hA = K
dr:
	aS = dS
	aT = hy
	cd = hA
	goto z
dq:
	hA = hz
	goto dr
dl:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	aU = 0
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = aU
	aj = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = aj
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = aj
	hF = *(*int32)(unsafe.Add(a, uint32(aj)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+176)) = hF + 7456
	*(*uint8)(unsafe.Add(a, uint32(i)+144)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(i)+92)) = uint8(aU)
	*(*int64)(unsafe.Add(a, uint32(i)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(i)+164)) = uint8(aU)
	*(*uint8)(unsafe.Add(a, uint32(i)+172)) = uint8(aU)
	*(*int32)(unsafe.Add(a, uint32(i)+168)) = aj + 184
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = i + 88
	hG = *(*int32)(unsafe.Add(a, uint32(aj)+88))
	if hG != 0 {
		goto ds
	}
dt:
	dV = 1
X:
	mC = *(*int32)(unsafe.Add(a, uint32(aj+dV<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = mC
	hJ = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+84)) = uint8(hJ)
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = hJ
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = dT
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = dU
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	mE = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = hD
	if mD != 0 {
		goto du
	}
	hK = 8637602
dv:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = hK
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 202
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 213
	mF = m.G0
	hL = 16
	ce = mF - hL
	m.G0 = ce
	*(*int32)(unsafe.Add(a, uint32(ce)+12)) = i
	m.StepsLeft = b - 1
	Fn6544(m, i+88, i+60, 0, 87, ce+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = ce + hL
	hM = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if hM != 0 {
		goto dw
	}
dx:
	hN = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if hN != 0 {
		goto dy
	}
dz:
	m.StepsLeft = b - 1
	Fn3107(m, i+88)
	a = m.M
	b = m.StepsLeft
	goto dm
ds:
	hH = 2
	hI = *(*int32)(unsafe.Add(a, uint32(hF)+568))
	if hI == 0 {
		dV = hH
		goto X
	}
	mB = *(*int32)(unsafe.Add(a, uint32(hG)+296))
	if mB != hI {
		dV = hH
		goto X
	}
	goto dt
du:
	hK = mE
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn1062(m, hM)
	a = m.M
	b = m.StepsLeft
	goto dx
dy:
	mG = *(*int32)(unsafe.Add(a, uint32(i)+196))
	m.StepsLeft = b - 1
	Fn3111(m, i+88, hN, mG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = 0
	goto dz
e:
	bV = 0
	v = a7
	goto n
dA:
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	if iT != 34 {
		goto dB
	}
	m.StepsLeft = b - 1
	eo = Fn6827(m, bk)
	a = m.M
	b = m.StepsLeft
	if eo != 8 {
		a7 = eo
		goto e
	}
	jd = eo
dC:
	nM = *(*int32)(unsafe.Add(a, uint32(l0)))
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	je = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ep = 0
	*(*int32)(unsafe.Add(a, uint32(t)+28)) = ep
	nO = 45
	*(*uint8)(unsafe.Add(a, uint32(t)+24)) = uint8(nO)
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = ep
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = base.B2i32(nN == 1)
	m.StepsLeft = b - 1
	jf = Fn5439(m, nM, je, t+16)
	a = m.M
	b = m.StepsLeft
	if jf == ep {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = base.I64_extend_i32_u(jf) | -498216206336
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if jg == nP {
		goto dD
	}
	jh = jg
dE:
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(nS+jh<<2))) = je
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = nT + 1
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if ji != 0 {
		goto dF
	}
	goto b
dG:
	nm = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	cn = nm - 2
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = cn
	iA = 1
	nn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if nn == iA {
		s = iA
		goto a
	}
	co = 1
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if uint32(iB) < uint32(cn) {
		goto dH
	}
	eg = co
	eh = co
dI:
	iI = 8459872
	nq = m.G0
	k = nq - 224
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = eg
	iJ = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, k+213, iJ, k+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = eh
	m.StepsLeft = b - 1
	Fn2728(m, k+202, iJ, k+32)
	a = m.M
	b = m.StepsLeft
	nr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if nr == 1 {
		goto dJ
	}
	ny = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = iI
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = k + 213
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 202
	m.StepsLeft = b - 1
	Fn1069(m, ny, 87, k+16)
	a = m.M
	b = m.StepsLeft
dK:
	m.G0 = k + 224
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = base.B2i32(nz == 1)
	goto a
dL:
	nl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = base.B2i32(nl == 1)
	goto a
dM:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -515396075519
	ap = w
	aq = v
	goto d
dN:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -515396075520
	ap = w
	aq = v
	goto d
dO:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = -532575944704
	ap = w
	aq = v
	goto d
dP:
	base.Wasm_trap_unreachable()
	for {
	}
dQ:
	oX = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = oX
	ap = w
	aq = v
	goto d
dR:
	aW = t + 12
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if d3 != 0 {
		goto dS
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	h5 = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if h5 == 0 {
		goto dT
	}
	Y = h5
	h7 = d4
dU:
	*(*int32)(unsafe.Add(a, uint32(Y)+16)) = 8
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(Y))) = h7 | 1
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = Y + 24
	*(*int32)(unsafe.Add(a, uint32(aW))) = Y
dV:
	h8 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m3 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if h8 == m3 {
		goto dW
	}
	h9 = h8
dX:
	d6 = h9 + 1
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = d6
	if d6 == 0 {
		goto dY
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(u)+4))
	ia = m6 + d6<<3
	m7 = *(*int32)(unsafe.Add(a, uint32(aW)))
	*(*int32)(unsafe.Add(a, uint32(ia-4))) = m7
	ib = 1
	*(*int32)(unsafe.Add(a, uint32(ia-8))) = ib
	d7 = ib
Y:
	if d7 == 0 {
		goto c
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+124))
	if uint32(d9) <= uint32(d8) {
		aX = d8
		goto Z
	}
	ch = d8
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m8 = int32(*(*uint16)(unsafe.Add(a, uint32(ch))))
	ig = m8 - 9
	if base.B2i32(23 < uint32(ig))|base.B2i32(int32(1)<<(uint(ig)%32)&8388627 == 0) != 0 {
		aX = ch
		goto Z
	}
	ci = ch + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = ci
	if uint32(ci) < uint32(d9) {
		ch = ci
		goto dZ
	}
	aX = ci
Z:
	if uint32(aX) < uint32(d9) {
		goto dA
	}
	ih = 12
	L = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	m9 = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if m9 == 1 {
		a7 = ih
		goto e
	}
	cj = 1
	ii = *(*int32)(unsafe.Add(a, uint32(L)+120))
	ea = *(*int32)(unsafe.Add(a, uint32(L)+116))
	if uint32(ii) < uint32(ea) {
		goto d0
	}
	ec = cj
	ed = cj
d1:
	ip = 8432631
	nc = m.G0
	j = nc - 224
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = ed
	iq = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, j+213, iq, j+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = ec
	m.StepsLeft = b - 1
	Fn2728(m, j+202, iq, j+32)
	a = m.M
	b = m.StepsLeft
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(L)+4)))
	if nd == 1 {
		goto d2
	}
	nk = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = ip
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = j + 213
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 202
	m.StepsLeft = b - 1
	Fn1069(m, nk, 87, j+16)
	a = m.M
	b = m.StepsLeft
d3:
	m.G0 = j + 224
	a7 = ih
	goto e
at:
	switch dW - 1 {
	case 0:
	case 1:
		goto dM
	case 2:
		goto dN
	case 3:
		goto dO
	case 4:
		goto dP
	case 5, 7, 8, 9:
		goto dG
	case 6:
		goto dR
	case 10:
		goto c
	case 11:
		goto dL
	default:
		goto dQ
	}
	oW = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = oW
	ap = w
	aq = v
	goto d
aA:
	hX = 0
	m.StepsLeft = b - 1
	Fn10874(m, hX, hX)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	hW = 0
	*(*int32)(unsafe.Add(a, uint32(aV))) = hW
	d1 = hW
	goto G
au:
	mJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	hO = *(*int32)(unsafe.Add(a, uint32(mJ+dX<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dX - 1
	*(*int32)(unsafe.Add(a, uint32(aV))) = hO
	*(*int32)(unsafe.Add(a, uint32(hO)+8)) = 0
	goto ax
av:
	mK = *(*int32)(unsafe.Add(a, uint32(dY)+112))
	dZ = 0
	m.StepsLeft = b - 1
	hQ = Fn5610(m, mK, dZ, 184, dZ, dY)
	a = m.M
	b = m.StepsLeft
	if hQ == dZ {
		goto d4
	}
	mL = *(*int32)(unsafe.Add(a, uint32(l0)))
	X = hQ
	hR = mL
	goto aw
d5:
	cf = *(*int32)(unsafe.Add(a, uint32(aV)))
	if cf != 0 {
		goto d6
	}
d7:
	d1 = 0
	goto G
ay:
	m.StepsLeft = b - 1
	mN = Fn6935(m, u)
	a = m.M
	b = m.StepsLeft
	if mN == 0 {
		goto d5
	}
	mO = *(*int32)(unsafe.Add(a, uint32(u)+8))
	hT = mO
	goto az
d6:
	hV = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if hV != cf+24 {
		goto d8
	}
d9:
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
	goto d7
d8:
	m.StepsLeft = b - 1
	Fn1062(m, hV)
	a = m.M
	b = m.StepsLeft
	goto d9
aB:
	m.StepsLeft = b - 1
	mW = Fn11117(m, eJ, 8, 32)
	a = m.M
	b = m.StepsLeft
	if mW == 0 {
		goto c
	}
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	h1 = mX
	goto aC
dY:
	ie = 0
	m.StepsLeft = b - 1
	Fn10874(m, ie, ie)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ea:
	id = 0
	*(*int32)(unsafe.Add(a, uint32(aW))) = id
	d7 = id
	goto Y
dS:
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	h4 = *(*int32)(unsafe.Add(a, uint32(m0+d3<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = d3 - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = h4
	*(*int32)(unsafe.Add(a, uint32(h4)+8)) = 0
	goto dV
dT:
	m1 = *(*int32)(unsafe.Add(a, uint32(d4)+112))
	d5 = 0
	m.StepsLeft = b - 1
	h6 = Fn5610(m, m1, d5, 152, d5, d4)
	a = m.M
	b = m.StepsLeft
	if h6 == d5 {
		goto ea
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = h6
	h7 = m2
	goto dU
eb:
	cg = *(*int32)(unsafe.Add(a, uint32(aW)))
	if cg != 0 {
		goto ec
	}
ed:
	d7 = 0
	goto Y
dW:
	m.StepsLeft = b - 1
	m4 = Fn6935(m, u)
	a = m.M
	b = m.StepsLeft
	if m4 == 0 {
		goto eb
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	h9 = m5
	goto dX
ec:
	ic = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if ic != cg+24 {
		goto ee
	}
ef:
	m.StepsLeft = b - 1
	Fn1062(m, cg)
	a = m.M
	b = m.StepsLeft
	goto ed
ee:
	m.StepsLeft = b - 1
	Fn1062(m, ic)
	a = m.M
	b = m.StepsLeft
	goto ef
d0:
	N = ii
	ck = cj
	ij = cj
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	na = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	switch na - 10 {
	case 0:
		goto eh
	default:
	case 3:
		goto ei
	}
	cl = N
	aY = ck
	aZ = ij + 1
A:
	io = cl + 2
	if uint32(io) < uint32(ea) {
		N = io
		ck = aY
		ij = aZ
		goto eg
	}
	ec = aY
	ed = aZ
	goto d1
eh:
	in = 1
	cl = N
	aY = ck + in
	aZ = in
	goto A
ei:
	eb = 1
	ik = ck + eb
	il = N + 2
	if uint32(ea) <= uint32(il) {
		cl = N
		aY = ik
		aZ = eb
		goto A
	}
	nb = int32(*(*uint16)(unsafe.Add(a, uint32(N)+2)))
	if nb == 10 {
		goto ej
	}
	im = N
ek:
	cl = im
	aY = ik
	aZ = eb
	goto A
ej:
	im = il
	goto ek
d2:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = a0
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = ak
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = ak
	ir = *(*int32)(unsafe.Add(a, uint32(ak)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+176)) = ir + 7456
	*(*uint8)(unsafe.Add(a, uint32(j)+144)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(j)+92)) = uint8(a0)
	*(*int64)(unsafe.Add(a, uint32(j)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(j)+164)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(j)+172)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = ak + 184
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = j + 88
	is = *(*int32)(unsafe.Add(a, uint32(ak)+88))
	if is != 0 {
		goto el
	}
em:
	ee = 1
aa:
	nf = *(*int32)(unsafe.Add(a, uint32(ak+ee<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = nf
	iv = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+84)) = uint8(iv)
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = iv
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = ed
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = ec
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(L)+12)))
	nh = *(*int32)(unsafe.Add(a, uint32(L)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = ip
	if ng != 0 {
		goto en
	}
	iw = 8637602
eo:
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = iw
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 202
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 213
	ni = m.G0
	ix = 16
	cm = ni - ix
	m.G0 = cm
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = j
	m.StepsLeft = b - 1
	Fn6544(m, j+88, j+60, 0, 87, cm+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cm + ix
	iy = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if iy != 0 {
		goto ep
	}
eq:
	iz = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if iz != 0 {
		goto er
	}
es:
	m.StepsLeft = b - 1
	Fn3107(m, j+88)
	a = m.M
	b = m.StepsLeft
	goto d3
el:
	it = 2
	iu = *(*int32)(unsafe.Add(a, uint32(ir)+568))
	if iu == 0 {
		ee = it
		goto aa
	}
	ne = *(*int32)(unsafe.Add(a, uint32(is)+296))
	if ne != iu {
		ee = it
		goto aa
	}
	goto em
en:
	iw = nh
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn1062(m, iy)
	a = m.M
	b = m.StepsLeft
	goto eq
er:
	nj = *(*int32)(unsafe.Add(a, uint32(j)+196))
	m.StepsLeft = b - 1
	Fn3111(m, j+88, iz, nj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = 0
	goto es
dH:
	iC = co
	cp = co
	O = iB
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	no = int32(*(*uint16)(unsafe.Add(a, uint32(O))))
	switch no - 10 {
	case 0:
		goto eu
	default:
	case 3:
		goto ev
	}
	a1 = iC + 1
	a2 = cp
	cq = O
B:
	iH = cq + 2
	if uint32(iH) < uint32(cn) {
		iC = a1
		cp = a2
		O = iH
		goto et
	}
	eg = a1
	eh = a2
	goto dI
eu:
	iG = 1
	a1 = iG
	a2 = cp + iG
	cq = O
	goto B
ev:
	ef = 1
	iD = cp + ef
	iE = O + 2
	if uint32(cn) <= uint32(iE) {
		a1 = ef
		a2 = iD
		cq = O
		goto B
	}
	np = int32(*(*uint16)(unsafe.Add(a, uint32(O)+2)))
	if np == 10 {
		goto ew
	}
	iF = O
ex:
	a1 = ef
	a2 = iD
	cq = iF
	goto B
ew:
	iF = iE
	goto ex
dJ:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	a3 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+184)) = a3
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = al
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = al
	iK = *(*int32)(unsafe.Add(a, uint32(al)+112))
	*(*int32)(unsafe.Add(a, uint32(k)+176)) = iK + 7456
	*(*uint8)(unsafe.Add(a, uint32(k)+144)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(k)+92)) = uint8(a3)
	*(*int64)(unsafe.Add(a, uint32(k)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(k)+164)) = uint8(a3)
	*(*uint8)(unsafe.Add(a, uint32(k)+172)) = uint8(a3)
	*(*int32)(unsafe.Add(a, uint32(k)+168)) = al + 184
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = k + 88
	iL = *(*int32)(unsafe.Add(a, uint32(al)+88))
	if iL != 0 {
		goto ey
	}
ez:
	ei = 1
ab:
	nt = *(*int32)(unsafe.Add(a, uint32(al+ei<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = nt
	iO = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+84)) = uint8(iO)
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = iO
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = eg
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = eh
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	nv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = iI
	if nu != 0 {
		goto eA
	}
	iP = 8637602
eB:
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = iP
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 202
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 213
	nw = m.G0
	iQ = 16
	cr = nw - iQ
	m.G0 = cr
	*(*int32)(unsafe.Add(a, uint32(cr)+12)) = k
	m.StepsLeft = b - 1
	Fn6544(m, k+88, k+60, 0, 87, cr+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cr + iQ
	iR = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if iR != 0 {
		goto eC
	}
eD:
	iS = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if iS != 0 {
		goto eE
	}
eF:
	m.StepsLeft = b - 1
	Fn3107(m, k+88)
	a = m.M
	b = m.StepsLeft
	goto dK
ey:
	iM = 2
	iN = *(*int32)(unsafe.Add(a, uint32(iK)+568))
	if iN == 0 {
		ei = iM
		goto ab
	}
	ns = *(*int32)(unsafe.Add(a, uint32(iL)+296))
	if ns != iN {
		ei = iM
		goto ab
	}
	goto ez
eA:
	iP = nv
	goto eB
eC:
	m.StepsLeft = b - 1
	Fn1062(m, iR)
	a = m.M
	b = m.StepsLeft
	goto eD
eE:
	nx = *(*int32)(unsafe.Add(a, uint32(k)+196))
	m.StepsLeft = b - 1
	Fn3111(m, k+88, iS, nx)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = 0
	goto eF
dB:
	if iT == 125 {
		goto eG
	}
	iU = 12
	P = *(*int32)(unsafe.Add(a, uint32(l0)+128))
	nA = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if nA == 1 {
		a7 = iU
		goto e
	}
	cs = 1
	iV = *(*int32)(unsafe.Add(a, uint32(P)+120))
	ej = *(*int32)(unsafe.Add(a, uint32(P)+116))
	if uint32(iV) < uint32(ej) {
		goto eH
	}
	el = cs
	em = cs
eI:
	i2 = 8624687
	nD = m.G0
	l = nD - 224
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = em
	i3 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, l+213, i3, l+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = el
	m.StepsLeft = b - 1
	Fn2728(m, l+202, i3, l+32)
	a = m.M
	b = m.StepsLeft
	nE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+4)))
	if nE == 1 {
		goto eJ
	}
	nL = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = i2
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = l + 213
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 202
	m.StepsLeft = b - 1
	Fn1069(m, nL, 87, l+16)
	a = m.M
	b = m.StepsLeft
eK:
	m.G0 = l + 224
	a7 = iU
	goto e
eG:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aX + 2
	jd = v
	goto dC
eH:
	Q = iV
	ct = cs
	iW = cs
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	switch nB - 10 {
	case 0:
		goto eM
	default:
	case 3:
		goto eN
	}
	cu = Q
	a4 = ct
	a5 = iW + 1
C:
	i1 = cu + 2
	if uint32(i1) < uint32(ej) {
		Q = i1
		ct = a4
		iW = a5
		goto eL
	}
	el = a4
	em = a5
	goto eI
eM:
	i0 = 1
	cu = Q
	a4 = ct + i0
	a5 = i0
	goto C
eN:
	ek = 1
	iX = ct + ek
	iY = Q + 2
	if uint32(ej) <= uint32(iY) {
		cu = Q
		a4 = iX
		a5 = ek
		goto C
	}
	nC = int32(*(*uint16)(unsafe.Add(a, uint32(Q)+2)))
	if nC == 10 {
		goto eO
	}
	iZ = Q
eP:
	cu = iZ
	a4 = iX
	a5 = ek
	goto C
eO:
	iZ = iY
	goto eP
eJ:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	a6 = 0
	*(*int32)(unsafe.Add(a, uint32(l)+184)) = a6
	am = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = am
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = am
	i4 = *(*int32)(unsafe.Add(a, uint32(am)+112))
	*(*int32)(unsafe.Add(a, uint32(l)+176)) = i4 + 7456
	*(*uint8)(unsafe.Add(a, uint32(l)+144)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(l)+92)) = uint8(a6)
	*(*int64)(unsafe.Add(a, uint32(l)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(l)+164)) = uint8(a6)
	*(*uint8)(unsafe.Add(a, uint32(l)+172)) = uint8(a6)
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = am + 184
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = l + 88
	i5 = *(*int32)(unsafe.Add(a, uint32(am)+88))
	if i5 != 0 {
		goto eQ
	}
eR:
	en = 1
ac:
	nG = *(*int32)(unsafe.Add(a, uint32(am+en<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = nG
	i8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+84)) = uint8(i8)
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = i8
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = em
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = el
	nH = int32(*(*uint8)(unsafe.Add(a, uint32(P)+12)))
	nI = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = i2
	if nH != 0 {
		goto eS
	}
	i9 = 8637602
eT:
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = i9
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + 202
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 213
	nJ = m.G0
	ja = 16
	cv = nJ - ja
	m.G0 = cv
	*(*int32)(unsafe.Add(a, uint32(cv)+12)) = l
	m.StepsLeft = b - 1
	Fn6544(m, l+88, l+60, 0, 87, cv+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cv + ja
	jb = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if jb != 0 {
		goto eU
	}
eV:
	jc = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if jc != 0 {
		goto eW
	}
eX:
	m.StepsLeft = b - 1
	Fn3107(m, l+88)
	a = m.M
	b = m.StepsLeft
	goto eK
eQ:
	i6 = 2
	i7 = *(*int32)(unsafe.Add(a, uint32(i4)+568))
	if i7 == 0 {
		en = i6
		goto ac
	}
	nF = *(*int32)(unsafe.Add(a, uint32(i5)+296))
	if nF != i7 {
		en = i6
		goto ac
	}
	goto eR
eS:
	i9 = nI
	goto eT
eU:
	m.StepsLeft = b - 1
	Fn1062(m, jb)
	a = m.M
	b = m.StepsLeft
	goto eV
eW:
	nK = *(*int32)(unsafe.Add(a, uint32(l)+196))
	m.StepsLeft = b - 1
	Fn3111(m, l+88, jc, nK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = 0
	goto eX
dD:
	m.StepsLeft = b - 1
	nQ = Fn11117(m, eI, 8, 32)
	a = m.M
	b = m.StepsLeft
	if nQ == 0 {
		goto c
	}
	nR = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	jh = nR
	goto dE
dF:
	jj = ji - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = jj
	ar = jj
	bf = w
	bg = jd
	goto f
cO:
	jn = eq
	cw = jl
	R = jm
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nV = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	switch nV - 10 {
	case 0:
		goto eZ
	default:
	case 3:
		goto e0
	}
	a8 = jn + 1
	a9 = cw
	cx = R
D:
	js = cx + 2
	if uint32(js) < uint32(er) {
		jn = a8
		cw = a9
		R = js
		goto eY
	}
	et = a8
	eu = a9
	goto cP
eZ:
	jr = 1
	a8 = jr
	a9 = cw + jr
	cx = R
	goto D
e0:
	es = 1
	jo = cw + es
	jp = R + 2
	if uint32(er) <= uint32(jp) {
		a8 = es
		a9 = jo
		cx = R
		goto D
	}
	nW = int32(*(*uint16)(unsafe.Add(a, uint32(R)+2)))
	if nW == 10 {
		goto e1
	}
	jq = R
e2:
	a8 = es
	a9 = jo
	cx = jq
	goto D
e1:
	jq = jp
	goto e2
cQ:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = 1
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = ba
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = an
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = an
	jv = *(*int32)(unsafe.Add(a, uint32(an)+112))
	*(*int32)(unsafe.Add(a, uint32(n)+176)) = jv + 7456
	*(*uint8)(unsafe.Add(a, uint32(n)+144)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(n)+92)) = uint8(ba)
	*(*int64)(unsafe.Add(a, uint32(n)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(n)+164)) = uint8(ba)
	*(*uint8)(unsafe.Add(a, uint32(n)+172)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(n)+168)) = an + 184
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = n + 88
	jw = *(*int32)(unsafe.Add(a, uint32(an)+88))
	if jw != 0 {
		goto e3
	}
e4:
	ev = 1
ad:
	n0 = *(*int32)(unsafe.Add(a, uint32(an+ev<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = n0
	jz = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+84)) = uint8(jz)
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = jz
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = et
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = eu
	n1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = jt
	if n1 != 0 {
		goto e5
	}
	jA = 8637602
e6:
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = jA
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 202
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 213
	n3 = m.G0
	jB = 16
	cy = n3 - jB
	m.G0 = cy
	*(*int32)(unsafe.Add(a, uint32(cy)+12)) = n
	m.StepsLeft = b - 1
	Fn6544(m, n+88, n+60, 0, 87, cy+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cy + jB
	jC = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if jC != 0 {
		goto e7
	}
e8:
	jD = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if jD != 0 {
		goto e9
	}
fa:
	m.StepsLeft = b - 1
	Fn3107(m, n+88)
	a = m.M
	b = m.StepsLeft
	goto cR
e3:
	jx = 2
	jy = *(*int32)(unsafe.Add(a, uint32(jv)+568))
	if jy == 0 {
		ev = jx
		goto ad
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(jw)+296))
	if nZ != jy {
		ev = jx
		goto ad
	}
	goto e4
e5:
	jA = n2
	goto e6
e7:
	m.StepsLeft = b - 1
	Fn1062(m, jC)
	a = m.M
	b = m.StepsLeft
	goto e8
e9:
	n4 = *(*int32)(unsafe.Add(a, uint32(n)+196))
	m.StepsLeft = b - 1
	Fn3111(m, n+88, jD, n4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = 0
	goto fa
cJ:
	jG = ew
	cz = jE
	T = jF
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	switch n9 - 10 {
	case 0:
		goto fc
	default:
	case 3:
		goto fd
	}
	bb = jG + 1
	bc = cz
	cA = T
E:
	jL = cA + 2
	if uint32(jL) < uint32(ex) {
		jG = bb
		cz = bc
		T = jL
		goto fb
	}
	ez = bb
	eA = bc
	goto cK
fc:
	jK = 1
	bb = jK
	bc = cz + jK
	cA = T
	goto E
fd:
	ey = 1
	jH = cz + ey
	jI = T + 2
	if uint32(ex) <= uint32(jI) {
		bb = ey
		bc = jH
		cA = T
		goto E
	}
	oa = int32(*(*uint16)(unsafe.Add(a, uint32(T)+2)))
	if oa == 10 {
		goto fe
	}
	jJ = T
ff:
	bb = ey
	bc = jH
	cA = jJ
	goto E
fe:
	jJ = jI
	goto ff
cL:
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = 1
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = bd
	ao = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = ao
	*(*int32)(unsafe.Add(a, uint32(o)+188)) = ao
	jO = *(*int32)(unsafe.Add(a, uint32(ao)+112))
	*(*int32)(unsafe.Add(a, uint32(o)+176)) = jO + 7456
	*(*uint8)(unsafe.Add(a, uint32(o)+144)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(o)+92)) = uint8(bd)
	*(*int64)(unsafe.Add(a, uint32(o)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(o)+164)) = uint8(bd)
	*(*uint8)(unsafe.Add(a, uint32(o)+172)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(o)+168)) = ao + 184
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = o + 88
	jP = *(*int32)(unsafe.Add(a, uint32(ao)+88))
	if jP != 0 {
		goto fg
	}
fh:
	eB = 1
ae:
	oe = *(*int32)(unsafe.Add(a, uint32(ao+eB<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = oe
	jS = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+84)) = uint8(jS)
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = jS
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = ez
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = eA
	of = int32(*(*uint8)(unsafe.Add(a, uint32(S)+12)))
	og = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = jM
	if of != 0 {
		goto fi
	}
	jT = 8637602
fj:
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = jT
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + 202
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 213
	oh = m.G0
	jU = 16
	cB = oh - jU
	m.G0 = cB
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = o
	m.StepsLeft = b - 1
	Fn6544(m, o+88, o+60, 0, 87, cB+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cB + jU
	jV = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if jV != 0 {
		goto fk
	}
fl:
	jW = *(*int32)(unsafe.Add(a, uint32(o)+192))
	if jW != 0 {
		goto fm
	}
fn:
	m.StepsLeft = b - 1
	Fn3107(m, o+88)
	a = m.M
	b = m.StepsLeft
	goto cM
fg:
	jQ = 2
	jR = *(*int32)(unsafe.Add(a, uint32(jO)+568))
	if jR == 0 {
		eB = jQ
		goto ae
	}
	od = *(*int32)(unsafe.Add(a, uint32(jP)+296))
	if od != jR {
		eB = jQ
		goto ae
	}
	goto fh
fi:
	jT = og
	goto fj
fk:
	m.StepsLeft = b - 1
	Fn1062(m, jV)
	a = m.M
	b = m.StepsLeft
	goto fl
fm:
	oi = *(*int32)(unsafe.Add(a, uint32(o)+196))
	m.StepsLeft = b - 1
	Fn3111(m, o+88, jW, oi)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = 0
	goto fn
ao:
	m.StepsLeft = b - 1
	oq = Fn11117(m, eI, 8, 32)
	a = m.M
	b = m.StepsLeft
	if oq == 0 {
		s = be
		goto a
	}
	or = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	jZ = or
	goto ap
ak:
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	ov = *(*int32)(unsafe.Add(a, uint32(ou+ar<<3-8)))
	eK = ov
	au = bf
	Z = bg
	goto ag
fo:
	j5 = 1
	oy = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if oy == j5 {
		s = j5
		goto a
	}
	cC = 1
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if uint32(j6) < uint32(as) {
		goto fp
	}
	eE = cC
	eF = cC
fq:
	kd = 8536599
	oB = m.G0
	p = oB - 224
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = eE
	ke = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, p+213, ke, p+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = eF
	m.StepsLeft = b - 1
	Fn2728(m, p+202, ke, p+32)
	a = m.M
	b = m.StepsLeft
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if oC == 1 {
		goto fr
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = kd
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = p + 213
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 202
	m.StepsLeft = b - 1
	Fn1069(m, oJ, 87, p+16)
	a = m.M
	b = m.StepsLeft
fs:
	m.G0 = p + 224
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	s = base.B2i32(oK == 1)
	goto a
al:
	as = j2
ft:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ow = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	j4 = ow - 9
	if base.B2i32(23 < uint32(j4))|base.B2i32(int32(1)<<(uint(j4)%32)&8388627 == 0) != 0 {
		goto fo
	}
	eC = as + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = eC
	if uint32(eC) < uint32(j3) {
		as = eC
		goto ft
	}
	goto am
fp:
	j7 = cC
	U = j6
	cD = cC
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oz = int32(*(*uint16)(unsafe.Add(a, uint32(U))))
	switch oz - 10 {
	case 0:
		goto fv
	default:
	case 3:
		goto fw
	}
	bh = j7 + 1
	cE = U
	bi = cD
F:
	kc = cE + 2
	if uint32(kc) < uint32(as) {
		j7 = bh
		U = kc
		cD = bi
		goto fu
	}
	eE = bh
	eF = bi
	goto fq
fv:
	kb = 1
	bh = kb
	cE = U
	bi = cD + kb
	goto F
fw:
	eD = 1
	j8 = cD + eD
	j9 = U + 2
	if uint32(as) <= uint32(j9) {
		bh = eD
		cE = U
		bi = j8
		goto F
	}
	oA = int32(*(*uint16)(unsafe.Add(a, uint32(U)+2)))
	if oA == 10 {
		goto fx
	}
	ka = U
fy:
	bh = eD
	cE = ka
	bi = j8
	goto F
fx:
	ka = j9
	goto fy
fr:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = 1
	bj = 0
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = bj
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = at
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = at
	kf = *(*int32)(unsafe.Add(a, uint32(at)+112))
	*(*int32)(unsafe.Add(a, uint32(p)+176)) = kf + 7456
	*(*uint8)(unsafe.Add(a, uint32(p)+144)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(p)+92)) = uint8(bj)
	*(*int64)(unsafe.Add(a, uint32(p)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(p)+164)) = uint8(bj)
	*(*uint8)(unsafe.Add(a, uint32(p)+172)) = uint8(bj)
	*(*int32)(unsafe.Add(a, uint32(p)+168)) = at + 184
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = p + 88
	kg = *(*int32)(unsafe.Add(a, uint32(at)+88))
	if kg != 0 {
		goto fz
	}
fA:
	eG = 1
af:
	oE = *(*int32)(unsafe.Add(a, uint32(at+eG<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = oE
	kj = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+84)) = uint8(kj)
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = kj
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = eE
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = eF
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = kd
	if oF != 0 {
		goto fB
	}
	kk = 8637602
fC:
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = kk
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p + 202
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 213
	oH = m.G0
	kl = 16
	cF = oH - kl
	m.G0 = cF
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = p
	m.StepsLeft = b - 1
	Fn6544(m, p+88, p+60, 0, 87, cF+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cF + kl
	km = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if km != 0 {
		goto fD
	}
fE:
	kn = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if kn != 0 {
		goto fF
	}
fG:
	m.StepsLeft = b - 1
	Fn3107(m, p+88)
	a = m.M
	b = m.StepsLeft
	goto fs
fz:
	kh = 2
	ki = *(*int32)(unsafe.Add(a, uint32(kf)+568))
	if ki == 0 {
		eG = kh
		goto af
	}
	oD = *(*int32)(unsafe.Add(a, uint32(kg)+296))
	if oD != ki {
		eG = kh
		goto af
	}
	goto fA
fB:
	kk = oG
	goto fC
fD:
	m.StepsLeft = b - 1
	Fn1062(m, km)
	a = m.M
	b = m.StepsLeft
	goto fE
fF:
	oI = *(*int32)(unsafe.Add(a, uint32(p)+196))
	m.StepsLeft = b - 1
	Fn3111(m, p+88, kn, oI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = 0
	goto fG
}
func Fn9854(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aB, m4, c, aY, fI, m5, m6, fJ, fK, fL, fM, m7, al, av, m8, fN int32
	var fO, m9, aZ, a0, aw, a1, ax, aC, fP, a2, a3, na, fQ, an, a4, nb int32
	var a5, fR, fS, g, a6, a7, fT, a8, nc, ap, nd, ne, h, aD, ay, fU int32
	var nf, aE, fV, ng, nh, fW, ni, fX, fY, a9, aF, nj, fZ, f0, f1, f2 int32
	var f3, aG, aH, f4, aI, nk, f5, aJ, nl, f6, ba, f7, nm, nn, f8, f9 int32
	var ga, no, np, nq, gb, nr, gc, ns, gd, bb, ge, bc, aK, nt, bd, gf int32
	var be, gg, gh, nu, gi, az, gj, gk, gl, gm, i, bf, bg, gn, bh, nv int32
	var aq, nw, nx, j, aL, aA, gp, ny, aM, gq, nz, nA, gr, nB, gs, gt int32
	var bi, aN, nC, gu, gv, gw, gx, gy, aO, aP, gz, aQ, nD, gA, aR, nE int32
	var gB, bj, gC, nF, nG, gD, gE, gF, nH, nI, nJ, gG, nK, gH, nL, gI int32
	var bk, e, d, f, bl, bm, gJ, nM, nN, bn, bo, gK, aS, gL, gM, ar int32
	var gN, bp, gO, bq, br, bs, gP, gQ, aT, gR, gS, gT, gU, nO, nP, as int32
	var aU, aV, k, bt, gV, gW, gX, gY, bu, gZ, nQ, bv, g0, nR, bw, g1 int32
	var nS, g2, g3, bx, at, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI int32
	var bJ, bK, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY int32
	var bZ, b0, b1, b2, b3, b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce int32
	var cf, cg, ch, ci, cj, ck, nT, g4, au, g5, cl, g6, g7, g8, g9, ha int32
	var nU, cm, nV, aW, cn, hb, hc, co, cp, cq, aX, hd, cr, cs, he, nW int32
	var l, ct, hf, hg, cu, hh, hi, nX, cv, hj, nY, cw, hk, nZ, hl, n int32
	var cx, hm, hn, cy, ho, hp, n0, cz, hq, n1, cA, hr, n2, hs, o, cB int32
	var ht, hu, cC, hv, hw, n3, cD, hx, n4, cE, hy, n5, hz, p, cF, hA int32
	var hB, cG, hC, hD, n6, cH, hE, n7, cI, hF, n8, hG, q, cJ, hH, hI int32
	var cK, hJ, hK, n9, cL, hL, oa, cM, hM, ob, hN, r, cN, hO, hP, cO int32
	var hQ, hR, oc, cP, hS, od, cQ, hT, oe, hU, s, cR, hV, hW, cS, hX int32
	var hY, of, cT, hZ, og, cU, h0, oh, h1, t, cV, h2, h3, cW, h4, h5 int32
	var oi, cX, h6, oj, cY, h7, ok, h8, u, cZ, h9, ia, c0, ib, ic, ol int32
	var c1, id, om, c2, ie, on, ig, v, c3, ih, ii, c4, ij, ik, oo, c5 int32
	var il, op, c6, im, oq, in, w, c7, io, ip, c8, iq, ir, or, c9, is int32
	var os, da, it, ot, iu, x, db, iv, iw, dc, ix, iy, ou, dd, iz, ov int32
	var de, iA, ow, iB, y, df, iC, iD, dg, iE, iF, ox, dh, iG, oy, di int32
	var iH, oz, iI, z, dj, iJ, iK, dk, iL, iM, oA, dl, iN, oB, dm, iO int32
	var oC, iP, A, dn, iQ, iR, do, iS, iT, oD, dp, iU, oE, dq, iV, oF int32
	var iW, B, dr, iX, iY, ds, iZ, i0, oG, dt, i1, oH, du, i2, oI, i3 int32
	var C, dv, i4, i5, dw, i6, i7, oJ, dx, i8, oK, dy, i9, oL, ja, D int32
	var dz, jb, jc, dA, jd, je, oM, dB, jf, oN, dC, jg, oO, jh, E, dD int32
	var ji, jj, dE, jk, jl, oP, dF, jm, oQ, dG, jn, oR, jo, F, dH, jp int32
	var jq, dI, jr, js, oS, dJ, jt, oT, dK, ju, oU, jv, G, dL, jw, jx int32
	var dM, jy, jz, oV, dN, jA, oW, dO, jB, oX, jC, H, dP, jD, jE, dQ int32
	var jF, jG, oY, dR, jH, oZ, dS, jI, o0, jJ, I, dT, jK, jL, dU, jM int32
	var jN, o1, dV, jO, o2, dW, jP, o3, jQ, J, dX, jR, jS, dY, jT, jU int32
	var o4, dZ, jV, o5, d0, jW, o6, jX, K, d1, jY, jZ, d2, j0, j1, o7 int32
	var d3, j2, o8, d4, j3, o9, j4, L, d5, j5, j6, d6, j7, j8, pa, d7 int32
	var j9, pb, d8, ka, pc, kb, N, d9, kc, kd, ea, ke, kf, pd, eb, kg int32
	var pe, ec, kh, pf, ki, O, ed, kj, kk, ee, kl, km, pg, ef, kn, ph int32
	var eg, ko, pi, kp, P, eh, kq, kr, ei, ks, kt, pj, ej, ku, pk, ek int32
	var kv, pl, kw, Q, el, kx, ky, em, kz, kA, pm, en, kB, pn, eo, kC int32
	var po, kD, R, ep, kE, kF, eq, kG, kH, pp, er, kI, pq, es, kJ, pr int32
	var kK, S, et, kL, kM, eu, kN, kO, ps, ev, kP, pt, ew, kQ, pu, kR int32
	var T, ex, kS, kT, ey, kU, kV, pv, ez, kW, pw, eA, kX, px, kY, U int32
	var eB, kZ, k0, eC, k1, k2, py, eD, k3, pz, eE, k4, pA, k5, V, eF int32
	var k6, k7, eG, k8, k9, pB, eH, la, pC, eI, lb, pD, lc, W, eJ, ld int32
	var le, eK, lf, lg, pE, eL, lh, pF, eM, li, pG, lj, X, eN, lk, ll int32
	var eO, lm, ln, pH, eP, lo, pI, eQ, lp, pJ, lq, Y, eR, lr, ls, eS int32
	var lt, lu, pK, eT, lv, pL, eU, lw, pM, lx, Z, eV, ly, lz, eW, lA int32
	var lB, pN, eX, lC, pO, eY, lD, pP, lE, aa, eZ, lF, lG, e0, lH, lI int32
	var pQ, e1, lJ, pR, e2, lK, pS, lL, ab, e3, lM, lN, e4, lO, lP, pT int32
	var e5, lQ, pU, e6, lR, pV, lS, ac, e7, lT, lU, e8, lV, lW, pW, e9 int32
	var lX, pX, fa, lY, pY, lZ, ad, fb, l3, l4, fc, l5, l6, pZ, fd, l7 int32
	var p0, fe, l8, p1, l9, ae, ff, ma, mb, fg, mc, md, p2, fh, me, p3 int32
	var fi, mf, p4, mg, af, fj, mh, mi, fk, mj, mk, p5, fl, ml, p6, fm int32
	var mm, p7, mn, ag, fn, mo, mp, fo, mq, mr, p8, fp, ms, p9, fq, mt int32
	var qa, mu, ah, fr, mv, mw, fs, mx, my, qb, ft, mz, qc, fu, mA, qd int32
	var mB, ai, fv, mC, mD, fw, mE, mF, qe, fx, mG, qf, fy, mH, qg, mI int32
	var aj, fz, mJ, mK, fA, mL, mM, qh, fB, mN, qi, fC, mO, qj, mP, fD int32
	var ak, fE, mQ, mR, fF, mS, mT, qk, fG, mU, ql, fH, mV, qm, mW, mX int32
	var qn, mY, mZ, ao, qo, m0, am, qp, qq, m1, qr, m2, qs, m3 int32
	_ = nW
	aB = 0
	m4 = m.G0
	c = m4 - 800
	m.G0 = c
	aY = *(*int32)(unsafe.Add(a, uint32(l0)))
	fI = int32(*(*uint16)(unsafe.Add(a, uint32(aY)+4)))
	if fI&17 != 0 {
		goto aA
	}
	if fI&2 != 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(c)+736)) = 25837860
	fK = *(*int32)(unsafe.Add(a, uint32(aY)+16))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fM = fK + fL<<1
	if fK == 0 {
		fO = fM
		goto j
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	al = m7 - fL
	av = fM
aC:
	if al < 0 {
		goto aD
	}
	if uint32(al) <= 1023 {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(c)+744)) = al
	fN = 65512
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+752)) = av
	*(*uint16)(unsafe.Add(a, uint32(c)+740)) = uint16(fN)
	*(*int32)(unsafe.Add(a, uint32(c)+748)) = al
	aZ = al
	a0 = av
	aw = av
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0
	a1 = 0
	ax = int32(*(*int16)(unsafe.Add(a, uint32(c)+740)))
	if ax < a1 {
		goto aG
	}
	aC = ax >> 5
aH:
	if aC <= 0 {
		an = a1
		goto l
	}
	if ax&2 != 0 {
		goto aI
	}
	fP = aw
aJ:
	a2 = fP
	a3 = a1
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	na = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if na == 45 {
		an = a3
		goto l
	}
	fQ = a3 + 1
	if aC != fQ {
		a2 = a2 + 2
		a3 = fQ
		goto aK
	}
aL:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65811
	am = c
b:
	*(*int32)(unsafe.Add(a, uint32(am)+736)) = 25837860
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(am)+740)))
	if qp&4 == 0 {
		goto c
	}
	qq = *(*int32)(unsafe.Add(a, uint32(am)+752))
	m1 = qq - 4
	qr = *(*int32)(unsafe.Add(a, uint32(m1)))
	m2 = qr - 1
	*(*int32)(unsafe.Add(a, uint32(m1))) = m2
	if m2 != 0 {
		goto c
	}
	qs = *(*int32)(unsafe.Add(a, uint32(am)+752))
	m3 = qs - 4
	if m3 == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, m3)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = am + 800
	m.StepsLeft = b
	return
j:
	m9 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+740)) = uint16(m9)
	aZ = l0
	a0 = fO
	aw = aB
	goto k
aA:
	*(*int32)(unsafe.Add(a, uint32(c)+736)) = 25837860
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fO = m5 << 1
	goto j
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+736)) = 25837860
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = m6 - fJ
	av = aY + fJ<<1 + 6
	goto aC
aD:
	m8 = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+740)) = uint16(m8)
	*(*int64)(unsafe.Add(a, uint32(c)+748)) = 0
	aZ = al
	a0 = av
	aw = aB
	goto k
aE:
	fN = al<<5 | 8
	goto aF
aM:
	a4 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+732)) = a4
	*(*int32)(unsafe.Add(a, uint32(c)+684)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+688)) = uint16(a4)
	*(*int32)(unsafe.Add(a, uint32(c)+680)) = c + 689
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = a4
	if ax&17 != 0 {
		goto aN
	}
	if ax&2 != 0 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	if aw != 0 {
		a5 = aw
		goto m
	}
aP:
	nb = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(nb)
	fS = 0
aQ:
	g = c + 680
	a6 = c + 16
	a7 = c + 624
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(a6)+4)))
	a8 = base.I32_extend16_s(fT)
	if fT&17 != 0 {
		ap = 0
		goto n
	}
	if a8&2 != 0 {
		ap = c + 22
		goto n
	}
	nc = *(*int32)(unsafe.Add(a, uint32(a6)+16))
	ap = nc
n:
	nd = *(*int32)(unsafe.Add(a, uint32(a7)))
	if 0 < nd {
		goto d
	}
	ne = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if a8 < 0 {
		goto aR
	}
	h = a8 >> 5
aS:
	aD = ap
	ay = h
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ay < 0 {
		goto aU
	}
	if ay == 0 {
		goto o
	}
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	aE = nf
	fV = ay - 1
aV:
	if uint32(aE&65535) <= 127 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(a7))) = 26
aY:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	np = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if np&4 == 0 {
		goto e
	}
	nq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gb = nq - 4
	nr = *(*int32)(unsafe.Add(a, uint32(gb)))
	gc = nr - 1
	*(*int32)(unsafe.Add(a, uint32(gb))) = gc
	if gc != 0 {
		goto e
	}
	ns = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gd = ns - 4
	if gd == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, gd)
	a = m.M
	b = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fS
	bb = *(*int32)(unsafe.Add(a, uint32(c)+624))
	if bb == 26 {
		mZ = 65811
		goto p
	}
	ge = 0
	if ge < bb {
		mZ = bb
		goto p
	}
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+676)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+628)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+624)) = c + 633
	*(*uint16)(unsafe.Add(a, uint32(c)+632)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(c)+620)) = bc
	aK = int32(*(*int16)(unsafe.Add(a, uint32(c)+740)))
	if aK&17 != 0 {
		bd = ge
		goto q
	}
	if aK&2 != 0 {
		goto aZ
	}
	nt = *(*int32)(unsafe.Add(a, uint32(c)+752))
	bd = nt
q:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	gf = 0
	be = 1
	gg = an + be
	gh = bd + gg<<(uint(be)%32)
	nu = *(*int32)(unsafe.Add(a, uint32(c)+744))
	if aK < gf {
		goto a0
	}
	gi = aK >> 5
a1:
	az = gi - gg
	if az < 0 {
		goto a2
	}
	if uint32(az) <= 1023 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = az
	gj = 65512
a4:
	gk = az
	gl = gh
	gm = gj
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gl
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(gm)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = gk
	i = c + 624
	bf = c + 16
	bg = c + 620
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(bf)+4)))
	bh = base.I32_extend16_s(gn)
	if gn&17 != 0 {
		aq = 0
		goto r
	}
	if bh&2 != 0 {
		aq = c + 22
		goto r
	}
	nv = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	aq = nv
r:
	nw = *(*int32)(unsafe.Add(a, uint32(bg)))
	if 0 < nw {
		goto f
	}
	nx = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if bh < 0 {
		goto a6
	}
	j = bh >> 5
a7:
	aL = aq
	aA = j
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA < 0 {
		goto a9
	}
	if aA == 0 {
		goto s
	}
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	aM = ny
	gq = aA - 1
ba:
	if uint32(aM&65535) <= 127 {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(bg))) = 26
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if nI&4 == 0 {
		goto g
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gG = nJ - 4
	nK = *(*int32)(unsafe.Add(a, uint32(gG)))
	gH = nK - 1
	*(*int32)(unsafe.Add(a, uint32(gG))) = gH
	if gH != 0 {
		goto g
	}
	nL = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gI = nL - 4
	if gI == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, gI)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = gh
	bk = *(*int32)(unsafe.Add(a, uint32(c)+620))
	if bk == 26 {
		mX = 65811
		goto t
	}
	if 0 < bk {
		mX = bk
		goto t
	}
	e = 17
	*(*uint8)(unsafe.Add(a, uint32(c)+614)) = uint8(e)
	d = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+612)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+608)) = d
	f = 25879776
	*(*int32)(unsafe.Add(a, uint32(c)+604)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+602)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+600)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+592)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+590)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+588)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+584)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+580)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+578)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+576)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+572)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+568)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+566)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+564)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+560)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+556)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+554)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+552)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+548)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+542)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+540)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+536)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+532)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+530)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+528)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+524)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+520)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+518)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+516)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+512)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+506)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+504)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+494)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+492)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+484)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+482)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+480)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+476)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+472)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+470)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+468)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+464)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+458)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+456)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+452)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+448)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+446)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+444)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+440)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+434)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+432)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+422)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+420)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+412)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+410)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+408)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+404)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+400)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+398)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+396)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+388)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+386)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+384)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+376)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+374)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+372)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+368)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+364)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+362)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+360)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+356)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+352)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+350)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+348)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+340)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+338)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+336)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+326)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+324)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+314)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+312)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+308)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+304)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+302)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+300)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+296)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+290)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+288)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+278)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+276)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+266)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+264)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+254)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+252)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+248)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+242)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+240)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+230)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+220)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+218)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+216)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+212)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+206)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+204)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+194)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+192)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+182)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+180)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+170)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+168)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+158)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+156)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+146)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+144)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+134)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+132)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+122)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+120)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+110)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+108)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+98)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+96)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+86)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+84)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+74)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+62)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+60)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+50)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+48)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+38)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = f
	*(*uint8)(unsafe.Add(a, uint32(c)+26)) = uint8(e)
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+620)) = d
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	bm = c + 16
	gJ = c + 620
	nM = *(*int32)(unsafe.Add(a, uint32(gJ)))
	if d < nM {
		bx = d
		goto h
	}
	if bl != 0 {
		goto be
	}
	bn = aB
bf:
	bo = 24
	gK = aB
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = gK
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = bo + aS
	gM = 2
	ar = base.I32_div_s(gL, gM)
	gN = *(*int32)(unsafe.Add(a, uint32(ar<<(uint(gM)%32))+uint32(_consts[53])))
	m.StepsLeft = b - 1
	bp = Fn1018(m, gN)
	a = m.M
	b = m.StepsLeft
	if bp <= 0 {
		goto bi
	}
	gO = bp
	bq = bn
	br = gN
	bs = bl
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bq == 0 {
		goto u
	}
	gP = int32(*(*int8)(unsafe.Add(a, uint32(br))))
	gQ = int32(*(*int8)(unsafe.Add(a, uint32(bs))))
	if gP < gQ {
		goto bk
	}
	if gQ < gP {
		goto u
	}
	aT = 1
	gR = gO - aT
	if gR != 0 {
		gO = gR
		bq = bq - aT
		br = br + aT
		bs = bs + aT
		goto bj
	}
	gS = bp
bl:
	if bn <= gS {
		goto bm
	}
bk:
	gT = ar + 1
	if gT < bo {
		aS = gT
		goto bh
	}
	at = 0
a:
	by = c + 604
	bz = c + 592
	bA = c + 580
	bB = c + 568
	bC = c + 556
	bD = c + 544
	bE = c + 532
	bF = c + 520
	bG = c + 508
	bH = c + 496
	bI = c + 484
	bJ = c + 472
	bK = c + 460
	bL = c + 448
	bM = c + 436
	bN = c + 424
	bO = c + 412
	bP = c + 400
	bQ = c + 388
	bR = c + 376
	bS = c + 364
	bT = c + 352
	bU = c + 340
	bV = c + 328
	bW = c + 316
	bX = c + 304
	bY = c + 292
	bZ = c + 280
	b0 = c + 268
	b1 = c + 256
	b2 = c + 244
	b3 = c + 232
	b4 = c + 220
	b5 = c + 208
	b6 = c + 196
	b7 = c + 184
	b8 = c + 172
	b9 = c + 160
	ca = c + 148
	cb = c + 136
	cc = c + 124
	cd = c + 112
	ce = c + 100
	cf = c + 88
	cg = c + 76
	ch = c - -64
	ci = c + 52
	cj = c + 40
	ck = bm | 12
	nT = *(*int32)(unsafe.Add(a, uint32(c)+620))
	if nT <= 0 {
		goto bn
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
v:
	*(*int32)(unsafe.Add(a, uint32(by))) = 25879776
	l = *(*int32)(unsafe.Add(a, uint32(by)+4))
	if l != 0 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(bz))) = 25879776
	n = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if n != 0 {
		goto bq
	}
br:
	*(*int32)(unsafe.Add(a, uint32(bA))) = 25879776
	o = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if o != 0 {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(bB))) = 25879776
	p = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if p != 0 {
		goto bu
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(bC))) = 25879776
	q = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	if q != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(bD))) = 25879776
	r = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	if r != 0 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(bE))) = 25879776
	s = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if s != 0 {
		goto bA
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(bF))) = 25879776
	t = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	if t != 0 {
		goto bC
	}
bD:
	*(*int32)(unsafe.Add(a, uint32(bG))) = 25879776
	u = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	if u != 0 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(bH))) = 25879776
	v = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if v != 0 {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(bI))) = 25879776
	w = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if w != 0 {
		goto bI
	}
bJ:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = 25879776
	x = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if x != 0 {
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(bK))) = 25879776
	y = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	if y != 0 {
		goto bM
	}
bN:
	*(*int32)(unsafe.Add(a, uint32(bL))) = 25879776
	z = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	if z != 0 {
		goto bO
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(bM))) = 25879776
	A = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if A != 0 {
		goto bQ
	}
bR:
	*(*int32)(unsafe.Add(a, uint32(bN))) = 25879776
	B = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	if B != 0 {
		goto bS
	}
bT:
	*(*int32)(unsafe.Add(a, uint32(bO))) = 25879776
	C = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if C != 0 {
		goto bU
	}
bV:
	*(*int32)(unsafe.Add(a, uint32(bP))) = 25879776
	D = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if D != 0 {
		goto bW
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 25879776
	E = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if E != 0 {
		goto bY
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(bR))) = 25879776
	F = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	if F != 0 {
		goto b0
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(bS))) = 25879776
	G = *(*int32)(unsafe.Add(a, uint32(bS)+4))
	if G != 0 {
		goto b2
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(bT))) = 25879776
	H = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if H != 0 {
		goto b4
	}
b5:
	*(*int32)(unsafe.Add(a, uint32(bU))) = 25879776
	I = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	if I != 0 {
		goto b6
	}
b7:
	*(*int32)(unsafe.Add(a, uint32(bV))) = 25879776
	J = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if J != 0 {
		goto b8
	}
b9:
	*(*int32)(unsafe.Add(a, uint32(bW))) = 25879776
	K = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	if K != 0 {
		goto ca
	}
cb:
	*(*int32)(unsafe.Add(a, uint32(bX))) = 25879776
	L = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if L != 0 {
		goto cc
	}
cd:
	*(*int32)(unsafe.Add(a, uint32(bY))) = 25879776
	N = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	if N != 0 {
		goto ce
	}
cf:
	*(*int32)(unsafe.Add(a, uint32(bZ))) = 25879776
	O = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if O != 0 {
		goto cg
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(b0))) = 25879776
	P = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if P != 0 {
		goto ci
	}
cj:
	*(*int32)(unsafe.Add(a, uint32(b1))) = 25879776
	Q = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if Q != 0 {
		goto ck
	}
cl:
	*(*int32)(unsafe.Add(a, uint32(b2))) = 25879776
	R = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if R != 0 {
		goto cm
	}
cn:
	*(*int32)(unsafe.Add(a, uint32(b3))) = 25879776
	S = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	if S != 0 {
		goto co
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(b4))) = 25879776
	T = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if T != 0 {
		goto cq
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(b5))) = 25879776
	U = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if U != 0 {
		goto cs
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(b6))) = 25879776
	V = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	if V != 0 {
		goto cu
	}
cv:
	*(*int32)(unsafe.Add(a, uint32(b7))) = 25879776
	W = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if W != 0 {
		goto cw
	}
cx:
	*(*int32)(unsafe.Add(a, uint32(b8))) = 25879776
	X = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	if X != 0 {
		goto cy
	}
cz:
	*(*int32)(unsafe.Add(a, uint32(b9))) = 25879776
	Y = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	if Y != 0 {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(ca))) = 25879776
	Z = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if Z != 0 {
		goto cC
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(cb))) = 25879776
	aa = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	if aa != 0 {
		goto cE
	}
cF:
	*(*int32)(unsafe.Add(a, uint32(cc))) = 25879776
	ab = *(*int32)(unsafe.Add(a, uint32(cc)+4))
	if ab != 0 {
		goto cG
	}
cH:
	*(*int32)(unsafe.Add(a, uint32(cd))) = 25879776
	ac = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if ac != 0 {
		goto cI
	}
cJ:
	*(*int32)(unsafe.Add(a, uint32(ce))) = 25879776
	ad = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if ad != 0 {
		goto cK
	}
cL:
	*(*int32)(unsafe.Add(a, uint32(cf))) = 25879776
	ae = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if ae != 0 {
		goto cM
	}
cN:
	*(*int32)(unsafe.Add(a, uint32(cg))) = 25879776
	af = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	if af != 0 {
		goto cO
	}
cP:
	*(*int32)(unsafe.Add(a, uint32(ch))) = 25879776
	ag = *(*int32)(unsafe.Add(a, uint32(ch)+4))
	if ag != 0 {
		goto cQ
	}
cR:
	*(*int32)(unsafe.Add(a, uint32(ci))) = 25879776
	ah = *(*int32)(unsafe.Add(a, uint32(ci)+4))
	if ah != 0 {
		goto cS
	}
cT:
	*(*int32)(unsafe.Add(a, uint32(cj))) = 25879776
	ai = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ai != 0 {
		goto cU
	}
cV:
	*(*int32)(unsafe.Add(a, uint32(ck))) = 25879776
	aj = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if aj != 0 {
		goto cW
	}
cX:
	fD = c + 16
	*(*int32)(unsafe.Add(a, uint32(fD))) = 25879776
	ak = *(*int32)(unsafe.Add(a, uint32(fD)+4))
	if ak != 0 {
		goto cY
	}
w:
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+632)))
	if qn == 0 {
		ao = c
		goto i
	}
	mY = *(*int32)(unsafe.Add(a, uint32(i)))
	if mY == 25542640 {
		ao = c
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, mY)
	a = m.M
	b = m.StepsLeft
	ao = c
i:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+688)))
	if qo == 0 {
		am = ao
		goto b
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(g)))
	if m0 == 25542640 {
		am = ao
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, m0)
	a = m.M
	b = m.StepsLeft
	am = ao
	goto b
l:
	if an != aC {
		goto aM
	}
	goto aL
aG:
	aC = aZ
	goto aH
aI:
	fP = c + 742
	goto aJ
m:
	if uint32(an) <= 1023 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = an
	fR = 65512
c0:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = a5
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(fR)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = an
	fS = a5
	goto aQ
aN:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	goto aP
aO:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	a5 = c + 742
	goto m
cZ:
	fR = an<<5 | 8
	goto c0
d:
	goto aY
aR:
	h = ne
	goto aS
o:
	nh = *(*int32)(unsafe.Add(a, uint32(g)+52))
	fW = 0
	m.StepsLeft = b - 1
	ni = Fn8438(m, g, h+nh+1, fW, a7)
	a = m.M
	b = m.StepsLeft
	if ni == fW {
		goto d
	}
	fX = *(*int32)(unsafe.Add(a, uint32(g)+52))
	fY = *(*int32)(unsafe.Add(a, uint32(g)))
	if 0 < h {
		goto c1
	}
	f8 = fY
	f9 = fX
c2:
	ga = f9 + h
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = ga
	no = 0
	*(*uint8)(unsafe.Add(a, uint32(ga+f8))) = uint8(no)
	goto d
aU:
	fU = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if fU != 0 {
		aE = fU
		fV = ay
		goto aV
	}
	goto o
aW:
	ng = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aE)>>3)&8188)+uint32(_consts[54])))
	if int32(uint32(ng)>>(uint(aE)%32))&1 != 0 {
		aD = aD + 2
		ay = fV
		goto aT
	}
	goto aX
c1:
	a9 = fX + fY
	if h&1 != 0 {
		goto c3
	}
	f1 = a9
	f2 = ap
	f3 = h
c4:
	if h != 1 {
		goto c5
	}
c6:
	nm = *(*int32)(unsafe.Add(a, uint32(g)))
	nn = *(*int32)(unsafe.Add(a, uint32(g)+52))
	f8 = nm
	f9 = nn
	goto c2
c3:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	if uint32(aF) <= 127 {
		goto c7
	}
c8:
	fZ = 0
c9:
	*(*uint8)(unsafe.Add(a, uint32(a9))) = uint8(fZ)
	f0 = 1
	f1 = a9 + f0
	f2 = ap + 2
	f3 = h - f0
	goto c4
c7:
	nj = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aF)>>3)&8188)+uint32(_consts[54])))
	if int32(uint32(nj)>>(uint(aF)%32))&1 != 0 {
		fZ = aF
		goto c9
	}
	goto c8
c5:
	aG = f1
	aH = f2
	f4 = f3 + 2
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if uint32(aI) <= 127 {
		goto db
	}
dc:
	f5 = 0
dd:
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(f5)
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(aH+2))))
	if uint32(aJ) <= 127 {
		goto de
	}
df:
	f6 = 0
dg:
	*(*uint8)(unsafe.Add(a, uint32(aG+1))) = uint8(f6)
	ba = 2
	f7 = f4 - ba
	if ba < f7 {
		aG = aG + ba
		aH = aH + 4
		f4 = f7
		goto da
	}
	goto c6
db:
	nk = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aI)>>3)&8188)+uint32(_consts[54])))
	if int32(uint32(nk)>>(uint(aI)%32))&1 != 0 {
		f5 = aI
		goto dd
	}
	goto dc
de:
	nl = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aJ)>>3)&8188)+uint32(_consts[54])))
	if int32(uint32(nl)>>(uint(aJ)%32))&1 != 0 {
		f6 = aJ
		goto dg
	}
	goto df
p:
	*(*int32)(unsafe.Add(a, uint32(l2))) = mZ
	ao = c
	goto i
aZ:
	bd = c + 742
	goto q
a0:
	gi = nu
	goto a1
a2:
	gk = 0
	gl = gf
	gm = be
	goto a5
a3:
	gj = az<<5 | 8
	goto a4
f:
	goto bd
a6:
	j = nx
	goto a7
s:
	nA = *(*int32)(unsafe.Add(a, uint32(i)+52))
	gr = 0
	m.StepsLeft = b - 1
	nB = Fn8438(m, i, j+nA+1, gr, bg)
	a = m.M
	b = m.StepsLeft
	if nB == gr {
		goto f
	}
	gs = *(*int32)(unsafe.Add(a, uint32(i)+52))
	gt = *(*int32)(unsafe.Add(a, uint32(i)))
	if 0 < j {
		goto dh
	}
	gD = gt
	gE = gs
di:
	gF = gE + j
	*(*int32)(unsafe.Add(a, uint32(i)+52)) = gF
	nH = 0
	*(*uint8)(unsafe.Add(a, uint32(gF+gD))) = uint8(nH)
	goto f
a9:
	gp = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if gp != 0 {
		aM = gp
		gq = aA
		goto ba
	}
	goto s
bb:
	nz = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aM)>>3)&8188)+uint32(_consts[54])))
	if int32(uint32(nz)>>(uint(aM)%32))&1 != 0 {
		aL = aL + 2
		aA = gq
		goto a8
	}
	goto bc
dh:
	bi = gs + gt
	if j&1 != 0 {
		goto dj
	}
	gw = bi
	gx = aq
	gy = j
dk:
	if j != 1 {
		goto dl
	}
dm:
	nF = *(*int32)(unsafe.Add(a, uint32(i)))
	nG = *(*int32)(unsafe.Add(a, uint32(i)+52))
	gD = nF
	gE = nG
	goto di
dj:
	aN = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if uint32(aN) <= 127 {
		goto dn
	}
do:
	gu = 0
dp:
	*(*uint8)(unsafe.Add(a, uint32(bi))) = uint8(gu)
	gv = 1
	gw = bi + gv
	gx = aq + 2
	gy = j - gv
	goto dk
dn:
	nC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aN)>>3)&8188)+uint32(_consts[54])))
	if int32(uint32(nC)>>(uint(aN)%32))&1 != 0 {
		gu = aN
		goto dp
	}
	goto do
dl:
	aO = gw
	aP = gx
	gz = gy + 2
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if uint32(aQ) <= 127 {
		goto dr
	}
ds:
	gA = 0
dt:
	*(*uint8)(unsafe.Add(a, uint32(aO))) = uint8(gA)
	aR = int32(*(*uint16)(unsafe.Add(a, uint32(aP+2))))
	if uint32(aR) <= 127 {
		goto du
	}
dv:
	gB = 0
dw:
	*(*uint8)(unsafe.Add(a, uint32(aO+1))) = uint8(gB)
	bj = 2
	gC = gz - bj
	if bj < gC {
		aO = aO + bj
		aP = aP + 4
		gz = gC
		goto dq
	}
	goto dm
dr:
	nD = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aQ)>>3)&8188)+uint32(_consts[54])))
	if int32(uint32(nD)>>(uint(aQ)%32))&1 != 0 {
		gA = aQ
		goto dt
	}
	goto ds
du:
	nE = *(*int32)(unsafe.Add(a, uint32(int32(uint32(aR)>>3)&8188)+uint32(_consts[54])))
	if int32(uint32(nE)>>(uint(aR)%32))&1 != 0 {
		gB = aR
		goto dw
	}
	goto dv
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = mX
	goto w
dx:
	*(*int32)(unsafe.Add(a, uint32(gJ))) = 15
	at = as
	goto a
h:
	at = bx
	goto a
be:
	m.StepsLeft = b - 1
	nN = Fn1018(m, bl)
	a = m.M
	b = m.StepsLeft
	bn = nN
	goto bf
bm:
	if uint32(gL+3) < 2 {
		at = 0
		goto a
	}
	gU = ar << 2
	nO = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[55])))
	nP = *(*int32)(unsafe.Add(a, uint32(gU)+uint32(_consts[56])))
	as = nO - nP
	if 50 < as {
		goto dx
	}
	if as <= 0 {
		bx = as
		goto h
	}
	aU = 0
dy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = bm + aU*12
	*(*uint16)(unsafe.Add(a, uint32(aV)+8)) = uint16(aU)
	*(*uint8)(unsafe.Add(a, uint32(aV)+10)) = uint8(ar)
	k = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	if k != 0 {
		goto dz
	}
dA:
	g3 = aU + 1
	if g3 != as {
		aU = g3
		goto dy
	}
	bx = as
	goto h
dB:
	at = 0
	goto a
u:
	if aS < ar {
		bo = ar
		gK = aS
		goto bg
	}
	goto dB
bi:
	gS = 0
	goto bl
dz:
	bt = *(*int32)(unsafe.Add(a, uint32(k)+52))
	gV = 0
	if base.B2i32(bt == gV)|base.B2i32(bt == 25542640) == gV {
		goto dC
	}
dD:
	gW = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if 0 < gW {
		goto dE
	}
dF:
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if nS == 0 {
		goto x
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if g2 == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, g2)
	a = m.M
	b = m.StepsLeft
x:
	if k != 25542640 {
		goto dG
	}
dH:
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = 0
	goto dA
dC:
	m.StepsLeft = b - 1
	Fn1062(m, bt)
	a = m.M
	b = m.StepsLeft
	goto dD
dE:
	gX = 0
	gY = gX
	bu = gX
	gZ = gW
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(k)+8))
	bv = *(*int32)(unsafe.Add(a, uint32(nQ+bu)))
	g0 = 0
	if base.B2i32(bv == g0)|base.B2i32(bv == 25542640) == g0 {
		goto dJ
	}
	bw = gZ
dK:
	g1 = gY + 1
	if g1 < bw {
		gY = g1
		bu = bu + 4
		gZ = bw
		goto dI
	}
	goto dF
dJ:
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
	nR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bw = nR
	goto dK
dG:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto dH
y:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 65811
	goto v
dL:
	au = bm
	g5 = at
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cl = int32(*(*int8)(unsafe.Add(a, uint32(au+10))))
	if cl == -1 {
		aW = 8637602
		goto z
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(au+4)))
	if g6 != 0 {
		goto dN
	}
	g9 = -1
	if cl < 0 {
		cm = g9
		goto A
	}
	ha = int32(*(*int16)(unsafe.Add(a, uint32(au+8))))
	if ha < 0 {
		cm = g9
		goto A
	}
	nU = *(*int32)(unsafe.Add(a, uint32(cl<<2)+uint32(_consts[56])))
	cm = nU + ha
A:
	nV = *(*int32)(unsafe.Add(a, uint32(cm<<2)+uint32(_consts[57])))
	aW = nV
z:
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(g4))))
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if base.B2i32(cn == 0)|base.B2i32(cn != hb) != 0 {
		cr = cn
		cs = hb
		goto B
	}
	hc = 1
	co = g4 + hc
	cp = aW + hc
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if aX == 0 {
		cr = aX
		cs = cq
		goto B
	}
	hd = 1
	if aX == cq {
		co = co + hd
		cp = cp + hd
		goto dO
	}
	cr = aX
	cs = cq
B:
	if cr-cs != 0 {
		goto dP
	}
	m.StepsLeft = b - 1
	nW = Fn9504(m, l1+16, au)
	a = m.M
	b = m.StepsLeft
	goto v
bn:
	if at <= 0 {
		goto y
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(i)))
	goto dL
dN:
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+52))
	if g7 != 0 {
		goto dQ
	}
	g8 = 8637602
dR:
	aW = g8
	goto z
dQ:
	g8 = g7
	goto dR
dP:
	he = g5 - 1
	if he == 0 {
		goto y
	}
	au = au + 12
	g5 = he
	goto dM
bo:
	ct = *(*int32)(unsafe.Add(a, uint32(l)+52))
	hf = 0
	if base.B2i32(ct == hf)|base.B2i32(ct == 25542640) == hf {
		goto dS
	}
dT:
	hg = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if 0 < hg {
		goto dU
	}
dV:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+16)))
	if nZ == 0 {
		goto C
	}
	hl = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if hl == 25542640 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, hl)
	a = m.M
	b = m.StepsLeft
C:
	if l != 25542640 {
		goto dW
	}
dX:
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = 0
	goto bp
dS:
	m.StepsLeft = b - 1
	Fn1062(m, ct)
	a = m.M
	b = m.StepsLeft
	goto dT
dU:
	cu = 0
	hh = hg
	hi = 0
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nX = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(nX+cu)))
	hj = 0
	if base.B2i32(cv == hj)|base.B2i32(cv == 25542640) == hj {
		goto dZ
	}
	cw = hh
d0:
	hk = hi + 1
	if hk < cw {
		cu = cu + 4
		hh = cw
		hi = hk
		goto dY
	}
	goto dV
dZ:
	m.StepsLeft = b - 1
	Fn1062(m, cv)
	a = m.M
	b = m.StepsLeft
	nY = *(*int32)(unsafe.Add(a, uint32(l)+4))
	cw = nY
	goto d0
dW:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto dX
bq:
	cx = *(*int32)(unsafe.Add(a, uint32(n)+52))
	hm = 0
	if base.B2i32(cx == hm)|base.B2i32(cx == 25542640) == hm {
		goto d1
	}
d2:
	hn = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 0 < hn {
		goto d3
	}
d4:
	n2 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if n2 == 0 {
		goto D
	}
	hs = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if hs == 25542640 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, hs)
	a = m.M
	b = m.StepsLeft
D:
	if n != 25542640 {
		goto d5
	}
d6:
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = 0
	goto br
d1:
	m.StepsLeft = b - 1
	Fn1062(m, cx)
	a = m.M
	b = m.StepsLeft
	goto d2
d3:
	cy = 0
	ho = hn
	hp = 0
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(n0+cy)))
	hq = 0
	if base.B2i32(cz == hq)|base.B2i32(cz == 25542640) == hq {
		goto d8
	}
	cA = ho
d9:
	hr = hp + 1
	if hr < cA {
		cy = cy + 4
		ho = cA
		hp = hr
		goto d7
	}
	goto d4
d8:
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
	n1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	cA = n1
	goto d9
d5:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	goto d6
bs:
	cB = *(*int32)(unsafe.Add(a, uint32(o)+52))
	ht = 0
	if base.B2i32(cB == ht)|base.B2i32(cB == 25542640) == ht {
		goto ea
	}
eb:
	hu = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if 0 < hu {
		goto ec
	}
ed:
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(o)+16)))
	if n5 == 0 {
		goto E
	}
	hz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if hz == 25542640 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn1062(m, hz)
	a = m.M
	b = m.StepsLeft
E:
	if o != 25542640 {
		goto ee
	}
ef:
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = 0
	goto bt
ea:
	m.StepsLeft = b - 1
	Fn1062(m, cB)
	a = m.M
	b = m.StepsLeft
	goto eb
ec:
	cC = 0
	hv = hu
	hw = 0
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cD = *(*int32)(unsafe.Add(a, uint32(n3+cC)))
	hx = 0
	if base.B2i32(cD == hx)|base.B2i32(cD == 25542640) == hx {
		goto eh
	}
	cE = hv
ei:
	hy = hw + 1
	if hy < cE {
		cC = cC + 4
		hv = cE
		hw = hy
		goto eg
	}
	goto ed
eh:
	m.StepsLeft = b - 1
	Fn1062(m, cD)
	a = m.M
	b = m.StepsLeft
	n4 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	cE = n4
	goto ei
ee:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto ef
bu:
	cF = *(*int32)(unsafe.Add(a, uint32(p)+52))
	hA = 0
	if base.B2i32(cF == hA)|base.B2i32(cF == 25542640) == hA {
		goto ej
	}
ek:
	hB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if 0 < hB {
		goto el
	}
em:
	n8 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if n8 == 0 {
		goto F
	}
	hG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if hG == 25542640 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, hG)
	a = m.M
	b = m.StepsLeft
F:
	if p != 25542640 {
		goto en
	}
eo:
	*(*int32)(unsafe.Add(a, uint32(bB)+4)) = 0
	goto bv
ej:
	m.StepsLeft = b - 1
	Fn1062(m, cF)
	a = m.M
	b = m.StepsLeft
	goto ek
el:
	cG = 0
	hC = hB
	hD = 0
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(n6+cG)))
	hE = 0
	if base.B2i32(cH == hE)|base.B2i32(cH == 25542640) == hE {
		goto eq
	}
	cI = hC
er:
	hF = hD + 1
	if hF < cI {
		cG = cG + 4
		hC = cI
		hD = hF
		goto ep
	}
	goto em
eq:
	m.StepsLeft = b - 1
	Fn1062(m, cH)
	a = m.M
	b = m.StepsLeft
	n7 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	cI = n7
	goto er
en:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto eo
bw:
	cJ = *(*int32)(unsafe.Add(a, uint32(q)+52))
	hH = 0
	if base.B2i32(cJ == hH)|base.B2i32(cJ == 25542640) == hH {
		goto es
	}
et:
	hI = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if 0 < hI {
		goto eu
	}
ev:
	ob = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	if ob == 0 {
		goto G
	}
	hN = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if hN == 25542640 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, hN)
	a = m.M
	b = m.StepsLeft
G:
	if q != 25542640 {
		goto ew
	}
ex:
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = 0
	goto bx
es:
	m.StepsLeft = b - 1
	Fn1062(m, cJ)
	a = m.M
	b = m.StepsLeft
	goto et
eu:
	cK = 0
	hJ = hI
	hK = 0
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(n9+cK)))
	hL = 0
	if base.B2i32(cL == hL)|base.B2i32(cL == 25542640) == hL {
		goto ez
	}
	cM = hJ
eA:
	hM = hK + 1
	if hM < cM {
		cK = cK + 4
		hJ = cM
		hK = hM
		goto ey
	}
	goto ev
ez:
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
	oa = *(*int32)(unsafe.Add(a, uint32(q)+4))
	cM = oa
	goto eA
ew:
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	goto ex
by:
	cN = *(*int32)(unsafe.Add(a, uint32(r)+52))
	hO = 0
	if base.B2i32(cN == hO)|base.B2i32(cN == 25542640) == hO {
		goto eB
	}
eC:
	hP = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if 0 < hP {
		goto eD
	}
eE:
	oe = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if oe == 0 {
		goto H
	}
	hU = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if hU == 25542640 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, hU)
	a = m.M
	b = m.StepsLeft
H:
	if r != 25542640 {
		goto eF
	}
eG:
	*(*int32)(unsafe.Add(a, uint32(bD)+4)) = 0
	goto bz
eB:
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	goto eC
eD:
	cO = 0
	hQ = hP
	hR = 0
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oc = *(*int32)(unsafe.Add(a, uint32(r)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(oc+cO)))
	hS = 0
	if base.B2i32(cP == hS)|base.B2i32(cP == 25542640) == hS {
		goto eI
	}
	cQ = hQ
eJ:
	hT = hR + 1
	if hT < cQ {
		cO = cO + 4
		hQ = cQ
		hR = hT
		goto eH
	}
	goto eE
eI:
	m.StepsLeft = b - 1
	Fn1062(m, cP)
	a = m.M
	b = m.StepsLeft
	od = *(*int32)(unsafe.Add(a, uint32(r)+4))
	cQ = od
	goto eJ
eF:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto eG
bA:
	cR = *(*int32)(unsafe.Add(a, uint32(s)+52))
	hV = 0
	if base.B2i32(cR == hV)|base.B2i32(cR == 25542640) == hV {
		goto eK
	}
eL:
	hW = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if 0 < hW {
		goto eM
	}
eN:
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if oh == 0 {
		goto I
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if h1 == 25542640 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, h1)
	a = m.M
	b = m.StepsLeft
I:
	if s != 25542640 {
		goto eO
	}
eP:
	*(*int32)(unsafe.Add(a, uint32(bE)+4)) = 0
	goto bB
eK:
	m.StepsLeft = b - 1
	Fn1062(m, cR)
	a = m.M
	b = m.StepsLeft
	goto eL
eM:
	cS = 0
	hX = hW
	hY = 0
eQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	of = *(*int32)(unsafe.Add(a, uint32(s)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(of+cS)))
	hZ = 0
	if base.B2i32(cT == hZ)|base.B2i32(cT == 25542640) == hZ {
		goto eR
	}
	cU = hX
eS:
	h0 = hY + 1
	if h0 < cU {
		cS = cS + 4
		hX = cU
		hY = h0
		goto eQ
	}
	goto eN
eR:
	m.StepsLeft = b - 1
	Fn1062(m, cT)
	a = m.M
	b = m.StepsLeft
	og = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cU = og
	goto eS
eO:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto eP
bC:
	cV = *(*int32)(unsafe.Add(a, uint32(t)+52))
	h2 = 0
	if base.B2i32(cV == h2)|base.B2i32(cV == 25542640) == h2 {
		goto eT
	}
eU:
	h3 = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if 0 < h3 {
		goto eV
	}
eW:
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if ok == 0 {
		goto J
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if h8 == 25542640 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, h8)
	a = m.M
	b = m.StepsLeft
J:
	if t != 25542640 {
		goto eX
	}
eY:
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = 0
	goto bD
eT:
	m.StepsLeft = b - 1
	Fn1062(m, cV)
	a = m.M
	b = m.StepsLeft
	goto eU
eV:
	cW = 0
	h4 = h3
	h5 = 0
eZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oi = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(oi+cW)))
	h6 = 0
	if base.B2i32(cX == h6)|base.B2i32(cX == 25542640) == h6 {
		goto e0
	}
	cY = h4
e1:
	h7 = h5 + 1
	if h7 < cY {
		cW = cW + 4
		h4 = cY
		h5 = h7
		goto eZ
	}
	goto eW
e0:
	m.StepsLeft = b - 1
	Fn1062(m, cX)
	a = m.M
	b = m.StepsLeft
	oj = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cY = oj
	goto e1
eX:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto eY
bE:
	cZ = *(*int32)(unsafe.Add(a, uint32(u)+52))
	h9 = 0
	if base.B2i32(cZ == h9)|base.B2i32(cZ == 25542640) == h9 {
		goto e2
	}
e3:
	ia = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if 0 < ia {
		goto e4
	}
e5:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(u)+16)))
	if on == 0 {
		goto K
	}
	ig = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if ig == 25542640 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, ig)
	a = m.M
	b = m.StepsLeft
K:
	if u != 25542640 {
		goto e6
	}
e7:
	*(*int32)(unsafe.Add(a, uint32(bG)+4)) = 0
	goto bF
e2:
	m.StepsLeft = b - 1
	Fn1062(m, cZ)
	a = m.M
	b = m.StepsLeft
	goto e3
e4:
	c0 = 0
	ib = ia
	ic = 0
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ol = *(*int32)(unsafe.Add(a, uint32(u)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(ol+c0)))
	id = 0
	if base.B2i32(c1 == id)|base.B2i32(c1 == 25542640) == id {
		goto e9
	}
	c2 = ib
fa:
	ie = ic + 1
	if ie < c2 {
		c0 = c0 + 4
		ib = c2
		ic = ie
		goto e8
	}
	goto e5
e9:
	m.StepsLeft = b - 1
	Fn1062(m, c1)
	a = m.M
	b = m.StepsLeft
	om = *(*int32)(unsafe.Add(a, uint32(u)+4))
	c2 = om
	goto fa
e6:
	m.StepsLeft = b - 1
	Fn1062(m, u)
	a = m.M
	b = m.StepsLeft
	goto e7
bG:
	c3 = *(*int32)(unsafe.Add(a, uint32(v)+52))
	ih = 0
	if base.B2i32(c3 == ih)|base.B2i32(c3 == 25542640) == ih {
		goto fb
	}
fc:
	ii = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if 0 < ii {
		goto fd
	}
fe:
	oq = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if oq == 0 {
		goto L
	}
	in = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if in == 25542640 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, in)
	a = m.M
	b = m.StepsLeft
L:
	if v != 25542640 {
		goto ff
	}
fg:
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = 0
	goto bH
fb:
	m.StepsLeft = b - 1
	Fn1062(m, c3)
	a = m.M
	b = m.StepsLeft
	goto fc
fd:
	c4 = 0
	ij = ii
	ik = 0
fh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oo = *(*int32)(unsafe.Add(a, uint32(v)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(oo+c4)))
	il = 0
	if base.B2i32(c5 == il)|base.B2i32(c5 == 25542640) == il {
		goto fi
	}
	c6 = ij
fj:
	im = ik + 1
	if im < c6 {
		c4 = c4 + 4
		ij = c6
		ik = im
		goto fh
	}
	goto fe
fi:
	m.StepsLeft = b - 1
	Fn1062(m, c5)
	a = m.M
	b = m.StepsLeft
	op = *(*int32)(unsafe.Add(a, uint32(v)+4))
	c6 = op
	goto fj
ff:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	goto fg
bI:
	c7 = *(*int32)(unsafe.Add(a, uint32(w)+52))
	io = 0
	if base.B2i32(c7 == io)|base.B2i32(c7 == 25542640) == io {
		goto fk
	}
fl:
	ip = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if 0 < ip {
		goto fm
	}
fn:
	ot = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if ot == 0 {
		goto M
	}
	iu = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if iu == 25542640 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, iu)
	a = m.M
	b = m.StepsLeft
M:
	if w != 25542640 {
		goto fo
	}
fp:
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = 0
	goto bJ
fk:
	m.StepsLeft = b - 1
	Fn1062(m, c7)
	a = m.M
	b = m.StepsLeft
	goto fl
fm:
	c8 = 0
	iq = ip
	ir = 0
fq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	or = *(*int32)(unsafe.Add(a, uint32(w)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(or+c8)))
	is = 0
	if base.B2i32(c9 == is)|base.B2i32(c9 == 25542640) == is {
		goto fr
	}
	da = iq
fs:
	it = ir + 1
	if it < da {
		c8 = c8 + 4
		iq = da
		ir = it
		goto fq
	}
	goto fn
fr:
	m.StepsLeft = b - 1
	Fn1062(m, c9)
	a = m.M
	b = m.StepsLeft
	os = *(*int32)(unsafe.Add(a, uint32(w)+4))
	da = os
	goto fs
fo:
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
	goto fp
bK:
	db = *(*int32)(unsafe.Add(a, uint32(x)+52))
	iv = 0
	if base.B2i32(db == iv)|base.B2i32(db == 25542640) == iv {
		goto ft
	}
fu:
	iw = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if 0 < iw {
		goto fv
	}
fw:
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(x)+16)))
	if ow == 0 {
		goto N
	}
	iB = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if iB == 25542640 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, iB)
	a = m.M
	b = m.StepsLeft
N:
	if x != 25542640 {
		goto fx
	}
fy:
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = 0
	goto bL
ft:
	m.StepsLeft = b - 1
	Fn1062(m, db)
	a = m.M
	b = m.StepsLeft
	goto fu
fv:
	dc = 0
	ix = iw
	iy = 0
fz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ou = *(*int32)(unsafe.Add(a, uint32(x)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(ou+dc)))
	iz = 0
	if base.B2i32(dd == iz)|base.B2i32(dd == 25542640) == iz {
		goto fA
	}
	de = ix
fB:
	iA = iy + 1
	if iA < de {
		dc = dc + 4
		ix = de
		iy = iA
		goto fz
	}
	goto fw
fA:
	m.StepsLeft = b - 1
	Fn1062(m, dd)
	a = m.M
	b = m.StepsLeft
	ov = *(*int32)(unsafe.Add(a, uint32(x)+4))
	de = ov
	goto fB
fx:
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
	goto fy
bM:
	df = *(*int32)(unsafe.Add(a, uint32(y)+52))
	iC = 0
	if base.B2i32(df == iC)|base.B2i32(df == 25542640) == iC {
		goto fC
	}
fD:
	iD = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if 0 < iD {
		goto fE
	}
fF:
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	if oz == 0 {
		goto O
	}
	iI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if iI == 25542640 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, iI)
	a = m.M
	b = m.StepsLeft
O:
	if y != 25542640 {
		goto fG
	}
fH:
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = 0
	goto bN
fC:
	m.StepsLeft = b - 1
	Fn1062(m, df)
	a = m.M
	b = m.StepsLeft
	goto fD
fE:
	dg = 0
	iE = iD
	iF = 0
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ox = *(*int32)(unsafe.Add(a, uint32(y)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(ox+dg)))
	iG = 0
	if base.B2i32(dh == iG)|base.B2i32(dh == 25542640) == iG {
		goto fJ
	}
	di = iE
fK:
	iH = iF + 1
	if iH < di {
		dg = dg + 4
		iE = di
		iF = iH
		goto fI
	}
	goto fF
fJ:
	m.StepsLeft = b - 1
	Fn1062(m, dh)
	a = m.M
	b = m.StepsLeft
	oy = *(*int32)(unsafe.Add(a, uint32(y)+4))
	di = oy
	goto fK
fG:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto fH
bO:
	dj = *(*int32)(unsafe.Add(a, uint32(z)+52))
	iJ = 0
	if base.B2i32(dj == iJ)|base.B2i32(dj == 25542640) == iJ {
		goto fL
	}
fM:
	iK = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if 0 < iK {
		goto fN
	}
fO:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(z)+16)))
	if oC == 0 {
		goto P
	}
	iP = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if iP == 25542640 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, iP)
	a = m.M
	b = m.StepsLeft
P:
	if z != 25542640 {
		goto fP
	}
fQ:
	*(*int32)(unsafe.Add(a, uint32(bL)+4)) = 0
	goto bP
fL:
	m.StepsLeft = b - 1
	Fn1062(m, dj)
	a = m.M
	b = m.StepsLeft
	goto fM
fN:
	dk = 0
	iL = iK
	iM = 0
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oA = *(*int32)(unsafe.Add(a, uint32(z)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(oA+dk)))
	iN = 0
	if base.B2i32(dl == iN)|base.B2i32(dl == 25542640) == iN {
		goto fS
	}
	dm = iL
fT:
	iO = iM + 1
	if iO < dm {
		dk = dk + 4
		iL = dm
		iM = iO
		goto fR
	}
	goto fO
fS:
	m.StepsLeft = b - 1
	Fn1062(m, dl)
	a = m.M
	b = m.StepsLeft
	oB = *(*int32)(unsafe.Add(a, uint32(z)+4))
	dm = oB
	goto fT
fP:
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	goto fQ
bQ:
	dn = *(*int32)(unsafe.Add(a, uint32(A)+52))
	iQ = 0
	if base.B2i32(dn == iQ)|base.B2i32(dn == 25542640) == iQ {
		goto fU
	}
fV:
	iR = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if 0 < iR {
		goto fW
	}
fX:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if oF == 0 {
		goto Q
	}
	iW = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if iW == 25542640 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, iW)
	a = m.M
	b = m.StepsLeft
Q:
	if A != 25542640 {
		goto fY
	}
fZ:
	*(*int32)(unsafe.Add(a, uint32(bM)+4)) = 0
	goto bR
fU:
	m.StepsLeft = b - 1
	Fn1062(m, dn)
	a = m.M
	b = m.StepsLeft
	goto fV
fW:
	do = 0
	iS = iR
	iT = 0
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oD = *(*int32)(unsafe.Add(a, uint32(A)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(oD+do)))
	iU = 0
	if base.B2i32(dp == iU)|base.B2i32(dp == 25542640) == iU {
		goto f1
	}
	dq = iS
f2:
	iV = iT + 1
	if iV < dq {
		do = do + 4
		iS = dq
		iT = iV
		goto f0
	}
	goto fX
f1:
	m.StepsLeft = b - 1
	Fn1062(m, dp)
	a = m.M
	b = m.StepsLeft
	oE = *(*int32)(unsafe.Add(a, uint32(A)+4))
	dq = oE
	goto f2
fY:
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
	goto fZ
bS:
	dr = *(*int32)(unsafe.Add(a, uint32(B)+52))
	iX = 0
	if base.B2i32(dr == iX)|base.B2i32(dr == 25542640) == iX {
		goto f3
	}
f4:
	iY = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if 0 < iY {
		goto f5
	}
f6:
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(B)+16)))
	if oI == 0 {
		goto R
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if i3 == 25542640 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, i3)
	a = m.M
	b = m.StepsLeft
R:
	if B != 25542640 {
		goto f7
	}
f8:
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = 0
	goto bT
f3:
	m.StepsLeft = b - 1
	Fn1062(m, dr)
	a = m.M
	b = m.StepsLeft
	goto f4
f5:
	ds = 0
	iZ = iY
	i0 = 0
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oG = *(*int32)(unsafe.Add(a, uint32(B)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(oG+ds)))
	i1 = 0
	if base.B2i32(dt == i1)|base.B2i32(dt == 25542640) == i1 {
		goto ga
	}
	du = iZ
gb:
	i2 = i0 + 1
	if i2 < du {
		ds = ds + 4
		iZ = du
		i0 = i2
		goto f9
	}
	goto f6
ga:
	m.StepsLeft = b - 1
	Fn1062(m, dt)
	a = m.M
	b = m.StepsLeft
	oH = *(*int32)(unsafe.Add(a, uint32(B)+4))
	du = oH
	goto gb
f7:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	goto f8
bU:
	dv = *(*int32)(unsafe.Add(a, uint32(C)+52))
	i4 = 0
	if base.B2i32(dv == i4)|base.B2i32(dv == 25542640) == i4 {
		goto gc
	}
gd:
	i5 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if 0 < i5 {
		goto ge
	}
gf:
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if oL == 0 {
		goto S
	}
	ja = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if ja == 25542640 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, ja)
	a = m.M
	b = m.StepsLeft
S:
	if C != 25542640 {
		goto gg
	}
gh:
	*(*int32)(unsafe.Add(a, uint32(bO)+4)) = 0
	goto bV
gc:
	m.StepsLeft = b - 1
	Fn1062(m, dv)
	a = m.M
	b = m.StepsLeft
	goto gd
ge:
	dw = 0
	i6 = i5
	i7 = 0
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(oJ+dw)))
	i8 = 0
	if base.B2i32(dx == i8)|base.B2i32(dx == 25542640) == i8 {
		goto gj
	}
	dy = i6
gk:
	i9 = i7 + 1
	if i9 < dy {
		dw = dw + 4
		i6 = dy
		i7 = i9
		goto gi
	}
	goto gf
gj:
	m.StepsLeft = b - 1
	Fn1062(m, dx)
	a = m.M
	b = m.StepsLeft
	oK = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dy = oK
	goto gk
gg:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto gh
bW:
	dz = *(*int32)(unsafe.Add(a, uint32(D)+52))
	jb = 0
	if base.B2i32(dz == jb)|base.B2i32(dz == 25542640) == jb {
		goto gl
	}
gm:
	jc = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if 0 < jc {
		goto gn
	}
gp:
	oO = int32(*(*uint8)(unsafe.Add(a, uint32(D)+16)))
	if oO == 0 {
		goto T
	}
	jh = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if jh == 25542640 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, jh)
	a = m.M
	b = m.StepsLeft
T:
	if D != 25542640 {
		goto gq
	}
gr:
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = 0
	goto bX
gl:
	m.StepsLeft = b - 1
	Fn1062(m, dz)
	a = m.M
	b = m.StepsLeft
	goto gm
gn:
	dA = 0
	jd = jc
	je = 0
gs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oM = *(*int32)(unsafe.Add(a, uint32(D)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(oM+dA)))
	jf = 0
	if base.B2i32(dB == jf)|base.B2i32(dB == 25542640) == jf {
		goto gt
	}
	dC = jd
gu:
	jg = je + 1
	if jg < dC {
		dA = dA + 4
		jd = dC
		je = jg
		goto gs
	}
	goto gp
gt:
	m.StepsLeft = b - 1
	Fn1062(m, dB)
	a = m.M
	b = m.StepsLeft
	oN = *(*int32)(unsafe.Add(a, uint32(D)+4))
	dC = oN
	goto gu
gq:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto gr
bY:
	dD = *(*int32)(unsafe.Add(a, uint32(E)+52))
	ji = 0
	if base.B2i32(dD == ji)|base.B2i32(dD == 25542640) == ji {
		goto gv
	}
gw:
	jj = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if 0 < jj {
		goto gx
	}
gy:
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if oR == 0 {
		goto U
	}
	jo = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if jo == 25542640 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, jo)
	a = m.M
	b = m.StepsLeft
U:
	if E != 25542640 {
		goto gz
	}
gA:
	*(*int32)(unsafe.Add(a, uint32(bQ)+4)) = 0
	goto bZ
gv:
	m.StepsLeft = b - 1
	Fn1062(m, dD)
	a = m.M
	b = m.StepsLeft
	goto gw
gx:
	dE = 0
	jk = jj
	jl = 0
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oP = *(*int32)(unsafe.Add(a, uint32(E)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(oP+dE)))
	jm = 0
	if base.B2i32(dF == jm)|base.B2i32(dF == 25542640) == jm {
		goto gC
	}
	dG = jk
gD:
	jn = jl + 1
	if jn < dG {
		dE = dE + 4
		jk = dG
		jl = jn
		goto gB
	}
	goto gy
gC:
	m.StepsLeft = b - 1
	Fn1062(m, dF)
	a = m.M
	b = m.StepsLeft
	oQ = *(*int32)(unsafe.Add(a, uint32(E)+4))
	dG = oQ
	goto gD
gz:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	goto gA
b0:
	dH = *(*int32)(unsafe.Add(a, uint32(F)+52))
	jp = 0
	if base.B2i32(dH == jp)|base.B2i32(dH == 25542640) == jp {
		goto gE
	}
gF:
	jq = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if 0 < jq {
		goto gG
	}
gH:
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if oU == 0 {
		goto V
	}
	jv = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if jv == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, jv)
	a = m.M
	b = m.StepsLeft
V:
	if F != 25542640 {
		goto gI
	}
gJ:
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = 0
	goto b1
gE:
	m.StepsLeft = b - 1
	Fn1062(m, dH)
	a = m.M
	b = m.StepsLeft
	goto gF
gG:
	dI = 0
	jr = jq
	js = 0
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oS = *(*int32)(unsafe.Add(a, uint32(F)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(oS+dI)))
	jt = 0
	if base.B2i32(dJ == jt)|base.B2i32(dJ == 25542640) == jt {
		goto gL
	}
	dK = jr
gM:
	ju = js + 1
	if ju < dK {
		dI = dI + 4
		jr = dK
		js = ju
		goto gK
	}
	goto gH
gL:
	m.StepsLeft = b - 1
	Fn1062(m, dJ)
	a = m.M
	b = m.StepsLeft
	oT = *(*int32)(unsafe.Add(a, uint32(F)+4))
	dK = oT
	goto gM
gI:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto gJ
b2:
	dL = *(*int32)(unsafe.Add(a, uint32(G)+52))
	jw = 0
	if base.B2i32(dL == jw)|base.B2i32(dL == 25542640) == jw {
		goto gN
	}
gO:
	jx = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if 0 < jx {
		goto gP
	}
gQ:
	oX = int32(*(*uint8)(unsafe.Add(a, uint32(G)+16)))
	if oX == 0 {
		goto W
	}
	jC = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if jC == 25542640 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, jC)
	a = m.M
	b = m.StepsLeft
W:
	if G != 25542640 {
		goto gR
	}
gS:
	*(*int32)(unsafe.Add(a, uint32(bS)+4)) = 0
	goto b3
gN:
	m.StepsLeft = b - 1
	Fn1062(m, dL)
	a = m.M
	b = m.StepsLeft
	goto gO
gP:
	dM = 0
	jy = jx
	jz = 0
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oV = *(*int32)(unsafe.Add(a, uint32(G)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(oV+dM)))
	jA = 0
	if base.B2i32(dN == jA)|base.B2i32(dN == 25542640) == jA {
		goto gU
	}
	dO = jy
gV:
	jB = jz + 1
	if jB < dO {
		dM = dM + 4
		jy = dO
		jz = jB
		goto gT
	}
	goto gQ
gU:
	m.StepsLeft = b - 1
	Fn1062(m, dN)
	a = m.M
	b = m.StepsLeft
	oW = *(*int32)(unsafe.Add(a, uint32(G)+4))
	dO = oW
	goto gV
gR:
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto gS
b4:
	dP = *(*int32)(unsafe.Add(a, uint32(H)+52))
	jD = 0
	if base.B2i32(dP == jD)|base.B2i32(dP == 25542640) == jD {
		goto gW
	}
gX:
	jE = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if 0 < jE {
		goto gY
	}
gZ:
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if o0 == 0 {
		goto X
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if jJ == 25542640 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, jJ)
	a = m.M
	b = m.StepsLeft
X:
	if H != 25542640 {
		goto g0
	}
g1:
	*(*int32)(unsafe.Add(a, uint32(bT)+4)) = 0
	goto b5
gW:
	m.StepsLeft = b - 1
	Fn1062(m, dP)
	a = m.M
	b = m.StepsLeft
	goto gX
gY:
	dQ = 0
	jF = jE
	jG = 0
g2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oY = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(oY+dQ)))
	jH = 0
	if base.B2i32(dR == jH)|base.B2i32(dR == 25542640) == jH {
		goto g3
	}
	dS = jF
g4:
	jI = jG + 1
	if jI < dS {
		dQ = dQ + 4
		jF = dS
		jG = jI
		goto g2
	}
	goto gZ
g3:
	m.StepsLeft = b - 1
	Fn1062(m, dR)
	a = m.M
	b = m.StepsLeft
	oZ = *(*int32)(unsafe.Add(a, uint32(H)+4))
	dS = oZ
	goto g4
g0:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	goto g1
b6:
	dT = *(*int32)(unsafe.Add(a, uint32(I)+52))
	jK = 0
	if base.B2i32(dT == jK)|base.B2i32(dT == 25542640) == jK {
		goto g5
	}
g6:
	jL = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if 0 < jL {
		goto g7
	}
g8:
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if o3 == 0 {
		goto Y
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if jQ == 25542640 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, jQ)
	a = m.M
	b = m.StepsLeft
Y:
	if I != 25542640 {
		goto g9
	}
ha:
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = 0
	goto b7
g5:
	m.StepsLeft = b - 1
	Fn1062(m, dT)
	a = m.M
	b = m.StepsLeft
	goto g6
g7:
	dU = 0
	jM = jL
	jN = 0
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(o1+dU)))
	jO = 0
	if base.B2i32(dV == jO)|base.B2i32(dV == 25542640) == jO {
		goto hc
	}
	dW = jM
hd:
	jP = jN + 1
	if jP < dW {
		dU = dU + 4
		jM = dW
		jN = jP
		goto hb
	}
	goto g8
hc:
	m.StepsLeft = b - 1
	Fn1062(m, dV)
	a = m.M
	b = m.StepsLeft
	o2 = *(*int32)(unsafe.Add(a, uint32(I)+4))
	dW = o2
	goto hd
g9:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto ha
b8:
	dX = *(*int32)(unsafe.Add(a, uint32(J)+52))
	jR = 0
	if base.B2i32(dX == jR)|base.B2i32(dX == 25542640) == jR {
		goto he
	}
hf:
	jS = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if 0 < jS {
		goto hg
	}
hh:
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+16)))
	if o6 == 0 {
		goto Z
	}
	jX = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if jX == 25542640 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1062(m, jX)
	a = m.M
	b = m.StepsLeft
Z:
	if J != 25542640 {
		goto hi
	}
hj:
	*(*int32)(unsafe.Add(a, uint32(bV)+4)) = 0
	goto b9
he:
	m.StepsLeft = b - 1
	Fn1062(m, dX)
	a = m.M
	b = m.StepsLeft
	goto hf
hg:
	dY = 0
	jT = jS
	jU = 0
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(o4+dY)))
	jV = 0
	if base.B2i32(dZ == jV)|base.B2i32(dZ == 25542640) == jV {
		goto hl
	}
	d0 = jT
hm:
	jW = jU + 1
	if jW < d0 {
		dY = dY + 4
		jT = d0
		jU = jW
		goto hk
	}
	goto hh
hl:
	m.StepsLeft = b - 1
	Fn1062(m, dZ)
	a = m.M
	b = m.StepsLeft
	o5 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	d0 = o5
	goto hm
hi:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto hj
ca:
	d1 = *(*int32)(unsafe.Add(a, uint32(K)+52))
	jY = 0
	if base.B2i32(d1 == jY)|base.B2i32(d1 == 25542640) == jY {
		goto hn
	}
ho:
	jZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if 0 < jZ {
		goto hp
	}
hq:
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+16)))
	if o9 == 0 {
		goto aa
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if j4 == 25542640 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, j4)
	a = m.M
	b = m.StepsLeft
aa:
	if K != 25542640 {
		goto hr
	}
hs:
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = 0
	goto cb
hn:
	m.StepsLeft = b - 1
	Fn1062(m, d1)
	a = m.M
	b = m.StepsLeft
	goto ho
hp:
	d2 = 0
	j0 = jZ
	j1 = 0
ht:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(K)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(o7+d2)))
	j2 = 0
	if base.B2i32(d3 == j2)|base.B2i32(d3 == 25542640) == j2 {
		goto hu
	}
	d4 = j0
hv:
	j3 = j1 + 1
	if j3 < d4 {
		d2 = d2 + 4
		j0 = d4
		j1 = j3
		goto ht
	}
	goto hq
hu:
	m.StepsLeft = b - 1
	Fn1062(m, d3)
	a = m.M
	b = m.StepsLeft
	o8 = *(*int32)(unsafe.Add(a, uint32(K)+4))
	d4 = o8
	goto hv
hr:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto hs
cc:
	d5 = *(*int32)(unsafe.Add(a, uint32(L)+52))
	j5 = 0
	if base.B2i32(d5 == j5)|base.B2i32(d5 == 25542640) == j5 {
		goto hw
	}
hx:
	j6 = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if 0 < j6 {
		goto hy
	}
hz:
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(L)+16)))
	if pc == 0 {
		goto ab
	}
	kb = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if kb == 25542640 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, kb)
	a = m.M
	b = m.StepsLeft
ab:
	if L != 25542640 {
		goto hA
	}
hB:
	*(*int32)(unsafe.Add(a, uint32(bX)+4)) = 0
	goto cd
hw:
	m.StepsLeft = b - 1
	Fn1062(m, d5)
	a = m.M
	b = m.StepsLeft
	goto hx
hy:
	d6 = 0
	j7 = j6
	j8 = 0
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pa = *(*int32)(unsafe.Add(a, uint32(L)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(pa+d6)))
	j9 = 0
	if base.B2i32(d7 == j9)|base.B2i32(d7 == 25542640) == j9 {
		goto hD
	}
	d8 = j7
hE:
	ka = j8 + 1
	if ka < d8 {
		d6 = d6 + 4
		j7 = d8
		j8 = ka
		goto hC
	}
	goto hz
hD:
	m.StepsLeft = b - 1
	Fn1062(m, d7)
	a = m.M
	b = m.StepsLeft
	pb = *(*int32)(unsafe.Add(a, uint32(L)+4))
	d8 = pb
	goto hE
hA:
	m.StepsLeft = b - 1
	Fn1062(m, L)
	a = m.M
	b = m.StepsLeft
	goto hB
ce:
	d9 = *(*int32)(unsafe.Add(a, uint32(N)+52))
	kc = 0
	if base.B2i32(d9 == kc)|base.B2i32(d9 == 25542640) == kc {
		goto hF
	}
hG:
	kd = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if 0 < kd {
		goto hH
	}
hI:
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(N)+16)))
	if pf == 0 {
		goto ac
	}
	ki = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if ki == 25542640 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, ki)
	a = m.M
	b = m.StepsLeft
ac:
	if N != 25542640 {
		goto hJ
	}
hK:
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = 0
	goto cf
hF:
	m.StepsLeft = b - 1
	Fn1062(m, d9)
	a = m.M
	b = m.StepsLeft
	goto hG
hH:
	ea = 0
	ke = kd
	kf = 0
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pd = *(*int32)(unsafe.Add(a, uint32(N)+8))
	eb = *(*int32)(unsafe.Add(a, uint32(pd+ea)))
	kg = 0
	if base.B2i32(eb == kg)|base.B2i32(eb == 25542640) == kg {
		goto hM
	}
	ec = ke
hN:
	kh = kf + 1
	if kh < ec {
		ea = ea + 4
		ke = ec
		kf = kh
		goto hL
	}
	goto hI
hM:
	m.StepsLeft = b - 1
	Fn1062(m, eb)
	a = m.M
	b = m.StepsLeft
	pe = *(*int32)(unsafe.Add(a, uint32(N)+4))
	ec = pe
	goto hN
hJ:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto hK
cg:
	ed = *(*int32)(unsafe.Add(a, uint32(O)+52))
	kj = 0
	if base.B2i32(ed == kj)|base.B2i32(ed == 25542640) == kj {
		goto hO
	}
hP:
	kk = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if 0 < kk {
		goto hQ
	}
hR:
	pi = int32(*(*uint8)(unsafe.Add(a, uint32(O)+16)))
	if pi == 0 {
		goto ad
	}
	kp = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if kp == 25542640 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn1062(m, kp)
	a = m.M
	b = m.StepsLeft
ad:
	if O != 25542640 {
		goto hS
	}
hT:
	*(*int32)(unsafe.Add(a, uint32(bZ)+4)) = 0
	goto ch
hO:
	m.StepsLeft = b - 1
	Fn1062(m, ed)
	a = m.M
	b = m.StepsLeft
	goto hP
hQ:
	ee = 0
	kl = kk
	km = 0
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pg = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(pg+ee)))
	kn = 0
	if base.B2i32(ef == kn)|base.B2i32(ef == 25542640) == kn {
		goto hV
	}
	eg = kl
hW:
	ko = km + 1
	if ko < eg {
		ee = ee + 4
		kl = eg
		km = ko
		goto hU
	}
	goto hR
hV:
	m.StepsLeft = b - 1
	Fn1062(m, ef)
	a = m.M
	b = m.StepsLeft
	ph = *(*int32)(unsafe.Add(a, uint32(O)+4))
	eg = ph
	goto hW
hS:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto hT
ci:
	eh = *(*int32)(unsafe.Add(a, uint32(P)+52))
	kq = 0
	if base.B2i32(eh == kq)|base.B2i32(eh == 25542640) == kq {
		goto hX
	}
hY:
	kr = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if 0 < kr {
		goto hZ
	}
h0:
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(P)+16)))
	if pl == 0 {
		goto ae
	}
	kw = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if kw == 25542640 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn1062(m, kw)
	a = m.M
	b = m.StepsLeft
ae:
	if P != 25542640 {
		goto h1
	}
h2:
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = 0
	goto cj
hX:
	m.StepsLeft = b - 1
	Fn1062(m, eh)
	a = m.M
	b = m.StepsLeft
	goto hY
hZ:
	ei = 0
	ks = kr
	kt = 0
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pj = *(*int32)(unsafe.Add(a, uint32(P)+8))
	ej = *(*int32)(unsafe.Add(a, uint32(pj+ei)))
	ku = 0
	if base.B2i32(ej == ku)|base.B2i32(ej == 25542640) == ku {
		goto h4
	}
	ek = ks
h5:
	kv = kt + 1
	if kv < ek {
		ei = ei + 4
		ks = ek
		kt = kv
		goto h3
	}
	goto h0
h4:
	m.StepsLeft = b - 1
	Fn1062(m, ej)
	a = m.M
	b = m.StepsLeft
	pk = *(*int32)(unsafe.Add(a, uint32(P)+4))
	ek = pk
	goto h5
h1:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto h2
ck:
	el = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	kx = 0
	if base.B2i32(el == kx)|base.B2i32(el == 25542640) == kx {
		goto h6
	}
h7:
	ky = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if 0 < ky {
		goto h8
	}
h9:
	po = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+16)))
	if po == 0 {
		goto af
	}
	kD = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if kD == 25542640 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1062(m, kD)
	a = m.M
	b = m.StepsLeft
af:
	if Q != 25542640 {
		goto ia
	}
ib:
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = 0
	goto cl
h6:
	m.StepsLeft = b - 1
	Fn1062(m, el)
	a = m.M
	b = m.StepsLeft
	goto h7
h8:
	em = 0
	kz = ky
	kA = 0
ic:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pm = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	en = *(*int32)(unsafe.Add(a, uint32(pm+em)))
	kB = 0
	if base.B2i32(en == kB)|base.B2i32(en == 25542640) == kB {
		goto id
	}
	eo = kz
ie:
	kC = kA + 1
	if kC < eo {
		em = em + 4
		kz = eo
		kA = kC
		goto ic
	}
	goto h9
id:
	m.StepsLeft = b - 1
	Fn1062(m, en)
	a = m.M
	b = m.StepsLeft
	pn = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	eo = pn
	goto ie
ia:
	m.StepsLeft = b - 1
	Fn1062(m, Q)
	a = m.M
	b = m.StepsLeft
	goto ib
cm:
	ep = *(*int32)(unsafe.Add(a, uint32(R)+52))
	kE = 0
	if base.B2i32(ep == kE)|base.B2i32(ep == 25542640) == kE {
		goto ig
	}
ih:
	kF = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if 0 < kF {
		goto ii
	}
ij:
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(R)+16)))
	if pr == 0 {
		goto ag
	}
	kK = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if kK == 25542640 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn1062(m, kK)
	a = m.M
	b = m.StepsLeft
ag:
	if R != 25542640 {
		goto ik
	}
il:
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = 0
	goto cn
ig:
	m.StepsLeft = b - 1
	Fn1062(m, ep)
	a = m.M
	b = m.StepsLeft
	goto ih
ii:
	eq = 0
	kG = kF
	kH = 0
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pp = *(*int32)(unsafe.Add(a, uint32(R)+8))
	er = *(*int32)(unsafe.Add(a, uint32(pp+eq)))
	kI = 0
	if base.B2i32(er == kI)|base.B2i32(er == 25542640) == kI {
		goto in
	}
	es = kG
io:
	kJ = kH + 1
	if kJ < es {
		eq = eq + 4
		kG = es
		kH = kJ
		goto im
	}
	goto ij
in:
	m.StepsLeft = b - 1
	Fn1062(m, er)
	a = m.M
	b = m.StepsLeft
	pq = *(*int32)(unsafe.Add(a, uint32(R)+4))
	es = pq
	goto io
ik:
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
	goto il
co:
	et = *(*int32)(unsafe.Add(a, uint32(S)+52))
	kL = 0
	if base.B2i32(et == kL)|base.B2i32(et == 25542640) == kL {
		goto ip
	}
iq:
	kM = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if 0 < kM {
		goto ir
	}
is:
	pu = int32(*(*uint8)(unsafe.Add(a, uint32(S)+16)))
	if pu == 0 {
		goto ah
	}
	kR = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if kR == 25542640 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, kR)
	a = m.M
	b = m.StepsLeft
ah:
	if S != 25542640 {
		goto it
	}
iu:
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = 0
	goto cp
ip:
	m.StepsLeft = b - 1
	Fn1062(m, et)
	a = m.M
	b = m.StepsLeft
	goto iq
ir:
	eu = 0
	kN = kM
	kO = 0
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ps = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(ps+eu)))
	kP = 0
	if base.B2i32(ev == kP)|base.B2i32(ev == 25542640) == kP {
		goto iw
	}
	ew = kN
ix:
	kQ = kO + 1
	if kQ < ew {
		eu = eu + 4
		kN = ew
		kO = kQ
		goto iv
	}
	goto is
iw:
	m.StepsLeft = b - 1
	Fn1062(m, ev)
	a = m.M
	b = m.StepsLeft
	pt = *(*int32)(unsafe.Add(a, uint32(S)+4))
	ew = pt
	goto ix
it:
	m.StepsLeft = b - 1
	Fn1062(m, S)
	a = m.M
	b = m.StepsLeft
	goto iu
cq:
	ex = *(*int32)(unsafe.Add(a, uint32(T)+52))
	kS = 0
	if base.B2i32(ex == kS)|base.B2i32(ex == 25542640) == kS {
		goto iy
	}
iz:
	kT = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if 0 < kT {
		goto iA
	}
iB:
	px = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if px == 0 {
		goto ai
	}
	kY = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if kY == 25542640 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1062(m, kY)
	a = m.M
	b = m.StepsLeft
ai:
	if T != 25542640 {
		goto iC
	}
iD:
	*(*int32)(unsafe.Add(a, uint32(b4)+4)) = 0
	goto cr
iy:
	m.StepsLeft = b - 1
	Fn1062(m, ex)
	a = m.M
	b = m.StepsLeft
	goto iz
iA:
	ey = 0
	kU = kT
	kV = 0
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pv = *(*int32)(unsafe.Add(a, uint32(T)+8))
	ez = *(*int32)(unsafe.Add(a, uint32(pv+ey)))
	kW = 0
	if base.B2i32(ez == kW)|base.B2i32(ez == 25542640) == kW {
		goto iF
	}
	eA = kU
iG:
	kX = kV + 1
	if kX < eA {
		ey = ey + 4
		kU = eA
		kV = kX
		goto iE
	}
	goto iB
iF:
	m.StepsLeft = b - 1
	Fn1062(m, ez)
	a = m.M
	b = m.StepsLeft
	pw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	eA = pw
	goto iG
iC:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto iD
cs:
	eB = *(*int32)(unsafe.Add(a, uint32(U)+52))
	kZ = 0
	if base.B2i32(eB == kZ)|base.B2i32(eB == 25542640) == kZ {
		goto iH
	}
iI:
	k0 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if 0 < k0 {
		goto iJ
	}
iK:
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if pA == 0 {
		goto aj
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if k5 == 25542640 {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn1062(m, k5)
	a = m.M
	b = m.StepsLeft
aj:
	if U != 25542640 {
		goto iL
	}
iM:
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = 0
	goto ct
iH:
	m.StepsLeft = b - 1
	Fn1062(m, eB)
	a = m.M
	b = m.StepsLeft
	goto iI
iJ:
	eC = 0
	k1 = k0
	k2 = 0
iN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	py = *(*int32)(unsafe.Add(a, uint32(U)+8))
	eD = *(*int32)(unsafe.Add(a, uint32(py+eC)))
	k3 = 0
	if base.B2i32(eD == k3)|base.B2i32(eD == 25542640) == k3 {
		goto iO
	}
	eE = k1
iP:
	k4 = k2 + 1
	if k4 < eE {
		eC = eC + 4
		k1 = eE
		k2 = k4
		goto iN
	}
	goto iK
iO:
	m.StepsLeft = b - 1
	Fn1062(m, eD)
	a = m.M
	b = m.StepsLeft
	pz = *(*int32)(unsafe.Add(a, uint32(U)+4))
	eE = pz
	goto iP
iL:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto iM
cu:
	eF = *(*int32)(unsafe.Add(a, uint32(V)+52))
	k6 = 0
	if base.B2i32(eF == k6)|base.B2i32(eF == 25542640) == k6 {
		goto iQ
	}
iR:
	k7 = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if 0 < k7 {
		goto iS
	}
iT:
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if pD == 0 {
		goto ak
	}
	lc = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if lc == 25542640 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1062(m, lc)
	a = m.M
	b = m.StepsLeft
ak:
	if V != 25542640 {
		goto iU
	}
iV:
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = 0
	goto cv
iQ:
	m.StepsLeft = b - 1
	Fn1062(m, eF)
	a = m.M
	b = m.StepsLeft
	goto iR
iS:
	eG = 0
	k8 = k7
	k9 = 0
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pB = *(*int32)(unsafe.Add(a, uint32(V)+8))
	eH = *(*int32)(unsafe.Add(a, uint32(pB+eG)))
	la = 0
	if base.B2i32(eH == la)|base.B2i32(eH == 25542640) == la {
		goto iX
	}
	eI = k8
iY:
	lb = k9 + 1
	if lb < eI {
		eG = eG + 4
		k8 = eI
		k9 = lb
		goto iW
	}
	goto iT
iX:
	m.StepsLeft = b - 1
	Fn1062(m, eH)
	a = m.M
	b = m.StepsLeft
	pC = *(*int32)(unsafe.Add(a, uint32(V)+4))
	eI = pC
	goto iY
iU:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto iV
cw:
	eJ = *(*int32)(unsafe.Add(a, uint32(W)+52))
	ld = 0
	if base.B2i32(eJ == ld)|base.B2i32(eJ == 25542640) == ld {
		goto iZ
	}
i0:
	le = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if 0 < le {
		goto i1
	}
i2:
	pG = int32(*(*uint8)(unsafe.Add(a, uint32(W)+16)))
	if pG == 0 {
		goto al
	}
	lj = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if lj == 25542640 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1062(m, lj)
	a = m.M
	b = m.StepsLeft
al:
	if W != 25542640 {
		goto i3
	}
i4:
	*(*int32)(unsafe.Add(a, uint32(b7)+4)) = 0
	goto cx
iZ:
	m.StepsLeft = b - 1
	Fn1062(m, eJ)
	a = m.M
	b = m.StepsLeft
	goto i0
i1:
	eK = 0
	lf = le
	lg = 0
i5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pE = *(*int32)(unsafe.Add(a, uint32(W)+8))
	eL = *(*int32)(unsafe.Add(a, uint32(pE+eK)))
	lh = 0
	if base.B2i32(eL == lh)|base.B2i32(eL == 25542640) == lh {
		goto i6
	}
	eM = lf
i7:
	li = lg + 1
	if li < eM {
		eK = eK + 4
		lf = eM
		lg = li
		goto i5
	}
	goto i2
i6:
	m.StepsLeft = b - 1
	Fn1062(m, eL)
	a = m.M
	b = m.StepsLeft
	pF = *(*int32)(unsafe.Add(a, uint32(W)+4))
	eM = pF
	goto i7
i3:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto i4
cy:
	eN = *(*int32)(unsafe.Add(a, uint32(X)+52))
	lk = 0
	if base.B2i32(eN == lk)|base.B2i32(eN == 25542640) == lk {
		goto i8
	}
i9:
	ll = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if 0 < ll {
		goto ja
	}
jb:
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(X)+16)))
	if pJ == 0 {
		goto am
	}
	lq = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if lq == 25542640 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1062(m, lq)
	a = m.M
	b = m.StepsLeft
am:
	if X != 25542640 {
		goto jc
	}
jd:
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = 0
	goto cz
i8:
	m.StepsLeft = b - 1
	Fn1062(m, eN)
	a = m.M
	b = m.StepsLeft
	goto i9
ja:
	eO = 0
	lm = ll
	ln = 0
je:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pH = *(*int32)(unsafe.Add(a, uint32(X)+8))
	eP = *(*int32)(unsafe.Add(a, uint32(pH+eO)))
	lo = 0
	if base.B2i32(eP == lo)|base.B2i32(eP == 25542640) == lo {
		goto jf
	}
	eQ = lm
jg:
	lp = ln + 1
	if lp < eQ {
		eO = eO + 4
		lm = eQ
		ln = lp
		goto je
	}
	goto jb
jf:
	m.StepsLeft = b - 1
	Fn1062(m, eP)
	a = m.M
	b = m.StepsLeft
	pI = *(*int32)(unsafe.Add(a, uint32(X)+4))
	eQ = pI
	goto jg
jc:
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
	goto jd
cA:
	eR = *(*int32)(unsafe.Add(a, uint32(Y)+52))
	lr = 0
	if base.B2i32(eR == lr)|base.B2i32(eR == 25542640) == lr {
		goto jh
	}
ji:
	ls = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if 0 < ls {
		goto jj
	}
jk:
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if pM == 0 {
		goto an
	}
	lx = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if lx == 25542640 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, lx)
	a = m.M
	b = m.StepsLeft
an:
	if Y != 25542640 {
		goto jl
	}
jm:
	*(*int32)(unsafe.Add(a, uint32(b9)+4)) = 0
	goto cB
jh:
	m.StepsLeft = b - 1
	Fn1062(m, eR)
	a = m.M
	b = m.StepsLeft
	goto ji
jj:
	eS = 0
	lt = ls
	lu = 0
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pK = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	eT = *(*int32)(unsafe.Add(a, uint32(pK+eS)))
	lv = 0
	if base.B2i32(eT == lv)|base.B2i32(eT == 25542640) == lv {
		goto jo
	}
	eU = lt
jp:
	lw = lu + 1
	if lw < eU {
		eS = eS + 4
		lt = eU
		lu = lw
		goto jn
	}
	goto jk
jo:
	m.StepsLeft = b - 1
	Fn1062(m, eT)
	a = m.M
	b = m.StepsLeft
	pL = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eU = pL
	goto jp
jl:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	goto jm
cC:
	eV = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	ly = 0
	if base.B2i32(eV == ly)|base.B2i32(eV == 25542640) == ly {
		goto jq
	}
jr:
	lz = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if 0 < lz {
		goto js
	}
jt:
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+16)))
	if pP == 0 {
		goto ao
	}
	lE = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if lE == 25542640 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1062(m, lE)
	a = m.M
	b = m.StepsLeft
ao:
	if Z != 25542640 {
		goto ju
	}
jv:
	*(*int32)(unsafe.Add(a, uint32(ca)+4)) = 0
	goto cD
jq:
	m.StepsLeft = b - 1
	Fn1062(m, eV)
	a = m.M
	b = m.StepsLeft
	goto jr
js:
	eW = 0
	lA = lz
	lB = 0
jw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pN = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(pN+eW)))
	lC = 0
	if base.B2i32(eX == lC)|base.B2i32(eX == 25542640) == lC {
		goto jx
	}
	eY = lA
jy:
	lD = lB + 1
	if lD < eY {
		eW = eW + 4
		lA = eY
		lB = lD
		goto jw
	}
	goto jt
jx:
	m.StepsLeft = b - 1
	Fn1062(m, eX)
	a = m.M
	b = m.StepsLeft
	pO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	eY = pO
	goto jy
ju:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto jv
cE:
	eZ = *(*int32)(unsafe.Add(a, uint32(aa)+52))
	lF = 0
	if base.B2i32(eZ == lF)|base.B2i32(eZ == 25542640) == lF {
		goto jz
	}
jA:
	lG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if 0 < lG {
		goto jB
	}
jC:
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if pS == 0 {
		goto ap
	}
	lL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if lL == 25542640 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1062(m, lL)
	a = m.M
	b = m.StepsLeft
ap:
	if aa != 25542640 {
		goto jD
	}
jE:
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = 0
	goto cF
jz:
	m.StepsLeft = b - 1
	Fn1062(m, eZ)
	a = m.M
	b = m.StepsLeft
	goto jA
jB:
	e0 = 0
	lH = lG
	lI = 0
jF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	e1 = *(*int32)(unsafe.Add(a, uint32(pQ+e0)))
	lJ = 0
	if base.B2i32(e1 == lJ)|base.B2i32(e1 == 25542640) == lJ {
		goto jG
	}
	e2 = lH
jH:
	lK = lI + 1
	if lK < e2 {
		e0 = e0 + 4
		lH = e2
		lI = lK
		goto jF
	}
	goto jC
jG:
	m.StepsLeft = b - 1
	Fn1062(m, e1)
	a = m.M
	b = m.StepsLeft
	pR = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	e2 = pR
	goto jH
jD:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	goto jE
cG:
	e3 = *(*int32)(unsafe.Add(a, uint32(ab)+52))
	lM = 0
	if base.B2i32(e3 == lM)|base.B2i32(e3 == 25542640) == lM {
		goto jI
	}
jJ:
	lN = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if 0 < lN {
		goto jK
	}
jL:
	pV = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+16)))
	if pV == 0 {
		goto aq
	}
	lS = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if lS == 25542640 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1062(m, lS)
	a = m.M
	b = m.StepsLeft
aq:
	if ab != 25542640 {
		goto jM
	}
jN:
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = 0
	goto cH
jI:
	m.StepsLeft = b - 1
	Fn1062(m, e3)
	a = m.M
	b = m.StepsLeft
	goto jJ
jK:
	e4 = 0
	lO = lN
	lP = 0
jO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pT = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	e5 = *(*int32)(unsafe.Add(a, uint32(pT+e4)))
	lQ = 0
	if base.B2i32(e5 == lQ)|base.B2i32(e5 == 25542640) == lQ {
		goto jP
	}
	e6 = lO
jQ:
	lR = lP + 1
	if lR < e6 {
		e4 = e4 + 4
		lO = e6
		lP = lR
		goto jO
	}
	goto jL
jP:
	m.StepsLeft = b - 1
	Fn1062(m, e5)
	a = m.M
	b = m.StepsLeft
	pU = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	e6 = pU
	goto jQ
jM:
	m.StepsLeft = b - 1
	Fn1062(m, ab)
	a = m.M
	b = m.StepsLeft
	goto jN
cI:
	e7 = *(*int32)(unsafe.Add(a, uint32(ac)+52))
	lT = 0
	if base.B2i32(e7 == lT)|base.B2i32(e7 == 25542640) == lT {
		goto jR
	}
jS:
	lU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if 0 < lU {
		goto jT
	}
jU:
	pY = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+16)))
	if pY == 0 {
		goto ar
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if lZ == 25542640 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn1062(m, lZ)
	a = m.M
	b = m.StepsLeft
ar:
	if ac != 25542640 {
		goto jV
	}
jW:
	*(*int32)(unsafe.Add(a, uint32(cd)+4)) = 0
	goto cJ
jR:
	m.StepsLeft = b - 1
	Fn1062(m, e7)
	a = m.M
	b = m.StepsLeft
	goto jS
jT:
	e8 = 0
	lV = lU
	lW = 0
jX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pW = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	e9 = *(*int32)(unsafe.Add(a, uint32(pW+e8)))
	lX = 0
	if base.B2i32(e9 == lX)|base.B2i32(e9 == 25542640) == lX {
		goto jY
	}
	fa = lV
jZ:
	lY = lW + 1
	if lY < fa {
		e8 = e8 + 4
		lV = fa
		lW = lY
		goto jX
	}
	goto jU
jY:
	m.StepsLeft = b - 1
	Fn1062(m, e9)
	a = m.M
	b = m.StepsLeft
	pX = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	fa = pX
	goto jZ
jV:
	m.StepsLeft = b - 1
	Fn1062(m, ac)
	a = m.M
	b = m.StepsLeft
	goto jW
cK:
	fb = *(*int32)(unsafe.Add(a, uint32(ad)+52))
	l3 = 0
	if base.B2i32(fb == l3)|base.B2i32(fb == 25542640) == l3 {
		goto j0
	}
j1:
	l4 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if 0 < l4 {
		goto j2
	}
j3:
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(ad)+16)))
	if p1 == 0 {
		goto as
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if l9 == 25542640 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn1062(m, l9)
	a = m.M
	b = m.StepsLeft
as:
	if ad != 25542640 {
		goto j4
	}
j5:
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = 0
	goto cL
j0:
	m.StepsLeft = b - 1
	Fn1062(m, fb)
	a = m.M
	b = m.StepsLeft
	goto j1
j2:
	fc = 0
	l5 = l4
	l6 = 0
j6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fd = *(*int32)(unsafe.Add(a, uint32(pZ+fc)))
	l7 = 0
	if base.B2i32(fd == l7)|base.B2i32(fd == 25542640) == l7 {
		goto j7
	}
	fe = l5
j8:
	l8 = l6 + 1
	if l8 < fe {
		fc = fc + 4
		l5 = fe
		l6 = l8
		goto j6
	}
	goto j3
j7:
	m.StepsLeft = b - 1
	Fn1062(m, fd)
	a = m.M
	b = m.StepsLeft
	p0 = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	fe = p0
	goto j8
j4:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto j5
cM:
	ff = *(*int32)(unsafe.Add(a, uint32(ae)+52))
	ma = 0
	if base.B2i32(ff == ma)|base.B2i32(ff == 25542640) == ma {
		goto j9
	}
ka:
	mb = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if 0 < mb {
		goto kb
	}
kc:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if p4 == 0 {
		goto at
	}
	mg = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if mg == 25542640 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn1062(m, mg)
	a = m.M
	b = m.StepsLeft
at:
	if ae != 25542640 {
		goto kd
	}
ke:
	*(*int32)(unsafe.Add(a, uint32(cf)+4)) = 0
	goto cN
j9:
	m.StepsLeft = b - 1
	Fn1062(m, ff)
	a = m.M
	b = m.StepsLeft
	goto ka
kb:
	fg = 0
	mc = mb
	md = 0
kf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	fh = *(*int32)(unsafe.Add(a, uint32(p2+fg)))
	me = 0
	if base.B2i32(fh == me)|base.B2i32(fh == 25542640) == me {
		goto kg
	}
	fi = mc
kh:
	mf = md + 1
	if mf < fi {
		fg = fg + 4
		mc = fi
		md = mf
		goto kf
	}
	goto kc
kg:
	m.StepsLeft = b - 1
	Fn1062(m, fh)
	a = m.M
	b = m.StepsLeft
	p3 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	fi = p3
	goto kh
kd:
	m.StepsLeft = b - 1
	Fn1062(m, ae)
	a = m.M
	b = m.StepsLeft
	goto ke
cO:
	fj = *(*int32)(unsafe.Add(a, uint32(af)+52))
	mh = 0
	if base.B2i32(fj == mh)|base.B2i32(fj == 25542640) == mh {
		goto ki
	}
kj:
	mi = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if 0 < mi {
		goto kk
	}
kl:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	if p7 == 0 {
		goto au
	}
	mn = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if mn == 25542640 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn1062(m, mn)
	a = m.M
	b = m.StepsLeft
au:
	if af != 25542640 {
		goto km
	}
kn:
	*(*int32)(unsafe.Add(a, uint32(cg)+4)) = 0
	goto cP
ki:
	m.StepsLeft = b - 1
	Fn1062(m, fj)
	a = m.M
	b = m.StepsLeft
	goto kj
kk:
	fk = 0
	mj = mi
	mk = 0
ko:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(af)+8))
	fl = *(*int32)(unsafe.Add(a, uint32(p5+fk)))
	ml = 0
	if base.B2i32(fl == ml)|base.B2i32(fl == 25542640) == ml {
		goto kp
	}
	fm = mj
kq:
	mm = mk + 1
	if mm < fm {
		fk = fk + 4
		mj = fm
		mk = mm
		goto ko
	}
	goto kl
kp:
	m.StepsLeft = b - 1
	Fn1062(m, fl)
	a = m.M
	b = m.StepsLeft
	p6 = *(*int32)(unsafe.Add(a, uint32(af)+4))
	fm = p6
	goto kq
km:
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	goto kn
cQ:
	fn = *(*int32)(unsafe.Add(a, uint32(ag)+52))
	mo = 0
	if base.B2i32(fn == mo)|base.B2i32(fn == 25542640) == mo {
		goto kr
	}
ks:
	mp = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if 0 < mp {
		goto kt
	}
ku:
	qa = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	if qa == 0 {
		goto av
	}
	mu = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	if mu == 25542640 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn1062(m, mu)
	a = m.M
	b = m.StepsLeft
av:
	if ag != 25542640 {
		goto kv
	}
kw:
	*(*int32)(unsafe.Add(a, uint32(ch)+4)) = 0
	goto cR
kr:
	m.StepsLeft = b - 1
	Fn1062(m, fn)
	a = m.M
	b = m.StepsLeft
	goto ks
kt:
	fo = 0
	mq = mp
	mr = 0
kx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	fp = *(*int32)(unsafe.Add(a, uint32(p8+fo)))
	ms = 0
	if base.B2i32(fp == ms)|base.B2i32(fp == 25542640) == ms {
		goto ky
	}
	fq = mq
kz:
	mt = mr + 1
	if mt < fq {
		fo = fo + 4
		mq = fq
		mr = mt
		goto kx
	}
	goto ku
ky:
	m.StepsLeft = b - 1
	Fn1062(m, fp)
	a = m.M
	b = m.StepsLeft
	p9 = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	fq = p9
	goto kz
kv:
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	goto kw
cS:
	fr = *(*int32)(unsafe.Add(a, uint32(ah)+52))
	mv = 0
	if base.B2i32(fr == mv)|base.B2i32(fr == 25542640) == mv {
		goto kA
	}
kB:
	mw = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if 0 < mw {
		goto kC
	}
kD:
	qd = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if qd == 0 {
		goto aw
	}
	mB = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if mB == 25542640 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn1062(m, mB)
	a = m.M
	b = m.StepsLeft
aw:
	if ah != 25542640 {
		goto kE
	}
kF:
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = 0
	goto cT
kA:
	m.StepsLeft = b - 1
	Fn1062(m, fr)
	a = m.M
	b = m.StepsLeft
	goto kB
kC:
	fs = 0
	mx = mw
	my = 0
kG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qb = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	ft = *(*int32)(unsafe.Add(a, uint32(qb+fs)))
	mz = 0
	if base.B2i32(ft == mz)|base.B2i32(ft == 25542640) == mz {
		goto kH
	}
	fu = mx
kI:
	mA = my + 1
	if mA < fu {
		fs = fs + 4
		mx = fu
		my = mA
		goto kG
	}
	goto kD
kH:
	m.StepsLeft = b - 1
	Fn1062(m, ft)
	a = m.M
	b = m.StepsLeft
	qc = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	fu = qc
	goto kI
kE:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	goto kF
cU:
	fv = *(*int32)(unsafe.Add(a, uint32(ai)+52))
	mC = 0
	if base.B2i32(fv == mC)|base.B2i32(fv == 25542640) == mC {
		goto kJ
	}
kK:
	mD = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if 0 < mD {
		goto kL
	}
kM:
	qg = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if qg == 0 {
		goto ax
	}
	mI = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if mI == 25542640 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn1062(m, mI)
	a = m.M
	b = m.StepsLeft
ax:
	if ai != 25542640 {
		goto kN
	}
kO:
	*(*int32)(unsafe.Add(a, uint32(cj)+4)) = 0
	goto cV
kJ:
	m.StepsLeft = b - 1
	Fn1062(m, fv)
	a = m.M
	b = m.StepsLeft
	goto kK
kL:
	fw = 0
	mE = mD
	mF = 0
kP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qe = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	fx = *(*int32)(unsafe.Add(a, uint32(qe+fw)))
	mG = 0
	if base.B2i32(fx == mG)|base.B2i32(fx == 25542640) == mG {
		goto kQ
	}
	fy = mE
kR:
	mH = mF + 1
	if mH < fy {
		fw = fw + 4
		mE = fy
		mF = mH
		goto kP
	}
	goto kM
kQ:
	m.StepsLeft = b - 1
	Fn1062(m, fx)
	a = m.M
	b = m.StepsLeft
	qf = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	fy = qf
	goto kR
kN:
	m.StepsLeft = b - 1
	Fn1062(m, ai)
	a = m.M
	b = m.StepsLeft
	goto kO
cW:
	fz = *(*int32)(unsafe.Add(a, uint32(aj)+52))
	mJ = 0
	if base.B2i32(fz == mJ)|base.B2i32(fz == 25542640) == mJ {
		goto kS
	}
kT:
	mK = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if 0 < mK {
		goto kU
	}
kV:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+16)))
	if qj == 0 {
		goto ay
	}
	mP = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if mP == 25542640 {
		goto ay
	}
	m.StepsLeft = b - 1
	Fn1062(m, mP)
	a = m.M
	b = m.StepsLeft
ay:
	if aj != 25542640 {
		goto kW
	}
kX:
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = 0
	goto cX
kS:
	m.StepsLeft = b - 1
	Fn1062(m, fz)
	a = m.M
	b = m.StepsLeft
	goto kT
kU:
	fA = 0
	mL = mK
	mM = 0
kY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qh = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	fB = *(*int32)(unsafe.Add(a, uint32(qh+fA)))
	mN = 0
	if base.B2i32(fB == mN)|base.B2i32(fB == 25542640) == mN {
		goto kZ
	}
	fC = mL
k0:
	mO = mM + 1
	if mO < fC {
		fA = fA + 4
		mL = fC
		mM = mO
		goto kY
	}
	goto kV
kZ:
	m.StepsLeft = b - 1
	Fn1062(m, fB)
	a = m.M
	b = m.StepsLeft
	qi = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	fC = qi
	goto k0
kW:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto kX
cY:
	fE = *(*int32)(unsafe.Add(a, uint32(ak)+52))
	mQ = 0
	if base.B2i32(fE == mQ)|base.B2i32(fE == 25542640) == mQ {
		goto k1
	}
k2:
	mR = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if 0 < mR {
		goto k3
	}
k4:
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+16)))
	if qm == 0 {
		goto az
	}
	mW = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if mW == 25542640 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn1062(m, mW)
	a = m.M
	b = m.StepsLeft
az:
	if ak != 25542640 {
		goto k5
	}
k6:
	*(*int32)(unsafe.Add(a, uint32(fD)+4)) = 0
	goto w
k1:
	m.StepsLeft = b - 1
	Fn1062(m, fE)
	a = m.M
	b = m.StepsLeft
	goto k2
k3:
	fF = 0
	mS = mR
	mT = 0
k7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qk = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	fG = *(*int32)(unsafe.Add(a, uint32(qk+fF)))
	mU = 0
	if base.B2i32(fG == mU)|base.B2i32(fG == 25542640) == mU {
		goto k8
	}
	fH = mS
k9:
	mV = mT + 1
	if mV < fH {
		fF = fF + 4
		mS = fH
		mT = mV
		goto k7
	}
	goto k4
k8:
	m.StepsLeft = b - 1
	Fn1062(m, fG)
	a = m.M
	b = m.StepsLeft
	ql = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	fH = ql
	goto k9
k5:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto k6
}
func Fn10418(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var au, cL, c, cM, cN, cO, cP, cQ, a1, a2, ac, a3, j, D, a4, N int32
	var a5, av, cR, cS, ad, cT, aw, cU, cV, O, A, a6, ax, a7, cW, a8 int32
	var cX, cY, a9, i, cZ, o, ay, c0, az, c1, aA, ba, aB, aC, bb, c2 int32
	var bc, bd, be, bf, bg, bh, bi, p, q, bj, c3, bk, c4, bl, c5, bm int32
	var c6, ae, c7, c8, c9, da, bn, bo, bp, db, dc, dd, bq, de, br, df int32
	var bs, dg, bt, dh, aD, af, bu, aE, bv, bw, bx, di, aF, by, bz, bA int32
	var ag, dj, dk, bB, dl, dm, dn, E, do, F, bC, bD, aG, bE, bF, dp int32
	var dq, bG, dr, d, bH, ds, bI, dt, aH, ah, B, bJ, du, bK, dv, dw int32
	var G, dx, dy, dz, dA, aI, dB, dC, P, dD, l, dE, dF, ai, aJ, bL int32
	var dG, dH, dI, dJ, bM, dK, aK, bN, dL, dM, aL, H, dN, bO, bP, bQ int32
	var dO, e, bR, dP, aM, aj, bS, ak, dQ, dR, bT, al, bU, am, dS, dT int32
	var bV, dU, r, k, bW, aN, dV, bX, g, f, aO, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, d6, d7, d8, d9, bY, bZ, b0, an, ea, eb, b1 int32
	var b2, s, aP, t, ec, b3, x, ed, ee, ef, eg, eh, ei, ej, b4, aQ int32
	var aR, aS, ao, ek, b5, b6, b7, b8, b9, ap, el, em, ca, cb, en, Q int32
	var eo, ep, eq, er, es, cc, cd, et, R, eu, ev, aq, ce, ew, S, ex int32
	var ey, T, ez, eA, eB, U, eC, cf, aT, eD, eE, eF, cg, eG, aU, eH int32
	var eI, eJ, ch, eK, eL, ci, cj, eM, V, eN, eO, ar, ck, eP, W, eQ int32
	var eR, X, eS, eT, eU, eV, eW, eX, u, cl, cm, aV, I, cn, as, co int32
	var eY, cp, cq, cr, h, y, z, cs, aW, eZ, C, e0, e1, e2, e3, v int32
	var e4, J, e5, e6, e7, w, e8, K, e9, fa, fb, aX, aY, ct, aZ, a0 int32
	var fc, cu, fd, cv, fe, cw, ff, cx, cy, fg, fh, fi, fj, cz, cA, fk int32
	var fl, at, cB, fm, fn, Y, fo, fp, Z, fq, fr, aa, fs, ab, cC, ft int32
	var L, fu, fv, fw, fx, fy, cD, fz, cE, fA, cF, n, fB, fC, cG, fD int32
	var cH, fE, cI, cJ, fF int32
	var cK int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dy, dO, dQ, eo, eu, ex, ez, eN, eQ, eS, e2, e6, fa, fo, fq, fs
	_ = fv
	au = 0
	cL = m.G0
	c = cL - 160
	m.G0 = c
	cM = *(*int32)(unsafe.Add(a, uint32(l3)))
	if au < cM {
		goto g
	}
	cN = *(*int32)(unsafe.Add(a, uint32(l2)))
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+44))
	m.StepsLeft = b - 1
	m.T0[cO].(func(*base.Module, int32, int32, int32))(m, c+128, l2, l3)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cP {
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if cQ <= 0 {
		goto g
	}
	a1 = l0 + 220
	a2 = l0 + 4
	ac = l1 + 6
	a3 = c + 70
	j = au
	D = au
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+128))
	if a4 != 0 {
		goto J
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+132))
	aw = *(*int32)(unsafe.Add(a, uint32(cT+D<<2)))
	if 0 <= aw {
		goto K
	}
	cV = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	O = ad
	A = cV + aw&2147483647
l:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	if a6 != 0 {
		goto L
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+140))
	cY = *(*int32)(unsafe.Add(a, uint32(cX+D<<2)))
	a9 = cY
M:
	*(*int32)(unsafe.Add(a, uint32(l2)+12)) = a9
	i = c - -64
	cZ = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(cZ)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	if A != 0 {
		goto N
	}
m:
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(c)+68)))
	if bt&1 != 0 {
		goto n
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aD = base.I32_extend16_s(bt)
	if aD < 0 {
		goto O
	}
	af = aD >> 5
P:
	bu = 8
	if af <= bu {
		goto Q
	}
	aE = af
R:
	bv = 8
	bw = aE - bv
	bx = af - bw
	if bx < bv {
		goto n
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aD&2 != 0 {
		goto S
	}
	aF = di
T:
	by = aF + bw<<1
	if by != 25902352 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25902352
	n = j
b:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if fB&4 == 0 {
		goto o
	}
	fC = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cG = fC - 4
	fD = *(*int32)(unsafe.Add(a, uint32(cG)))
	cH = fD - 1
	*(*int32)(unsafe.Add(a, uint32(cG))) = cH
	if cH != 0 {
		goto o
	}
	fE = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cI = fE - 4
	if cI == 25542640 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, cI)
	a = m.M
	b = m.StepsLeft
o:
	cJ = D + 1
	fF = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if cJ < fF {
		j = n
		D = cJ
		goto I
	}
g:
	m.G0 = c + 160
	m.StepsLeft = b
	return
J:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(N)+20))
	av = int32(*(*uint16)(unsafe.Add(a, uint32(a4+D<<1))))
	if !(av < a5) {
		cS = *(*int32)(unsafe.Add(a, uint32(N)+12))
		O = N
		A = cS + av - a5
		goto l
	}
	cR = *(*int32)(unsafe.Add(a, uint32(N)+4))
	O = N
	A = cR + av
	goto l
K:
	cU = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	O = ad
	A = cU + aw
	goto l
L:
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(a6+D<<1))))
	a7 = *(*int32)(unsafe.Add(a, uint32(O)+32))
	if a7 <= ax {
		goto W
	}
	a8 = ax
X:
	a9 = a8 | 1610612736
	goto M
W:
	cW = *(*int32)(unsafe.Add(a, uint32(O)+28))
	a8 = cW + (ax - a7)
	goto X
N:
	m.StepsLeft = b - 1
	o = Fn1018(m, A)
	a = m.M
	b = m.StepsLeft
	ay = 0
	m.StepsLeft = b - 1
	c0 = Fn8754(m, i, o, o, ay, ay, ay)
	a = m.M
	b = m.StepsLeft
	az = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if c0 != 0 {
		goto Y
	}
	if az&4 == 0 {
		goto p
	}
	dd = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bq = dd - 4
	de = *(*int32)(unsafe.Add(a, uint32(bq)))
	br = de - 1
	*(*int32)(unsafe.Add(a, uint32(bq))) = br
	if br != 0 {
		goto p
	}
	df = *(*int32)(unsafe.Add(a, uint32(i)+16))
	bs = df - 4
	if bs == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
p:
	dg = 1
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(dg)
	*(*int64)(unsafe.Add(a, uint32(i)+12)) = 0
	goto m
Y:
	if 0 < o {
		goto Z
	}
	bp = az
aa:
	db = bp&31 | o<<5
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(db)
	goto m
ab:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	dc = bo | 65504
	*(*uint16)(unsafe.Add(a, uint32(i)+4)) = uint16(dc)
	goto m
Z:
	c1 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if az&2 != 0 {
		goto ac
	}
	aA = c1
ad:
	ba = o & 7
	if ba == 0 {
		goto ae
	}
	aB = A
	aC = aA
	bb = ba
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	*(*uint16)(unsafe.Add(a, uint32(aC))) = uint16(c2)
	bc = aC + 2
	bd = 1
	be = aB + bd
	bf = bb - bd
	if bf != 0 {
		aB = be
		aC = bc
		bb = bf
		goto af
	}
	bg = be
	bh = bc
	bi = o & -8
ag:
	if 8 <= uint32(o) {
		goto ah
	}
ai:
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(i)+4)))
	if 1023 < uint32(o) {
		goto ab
	}
	bp = bo
	goto aa
ac:
	aA = i + 6
	goto ad
ae:
	bg = A
	bh = aA
	bi = o
	goto ag
ah:
	p = bg
	q = bh
	bj = bi + 8
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(c3)
	bk = 2
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(p+1))))
	*(*uint16)(unsafe.Add(a, uint32(q+bk))) = uint16(c4)
	bl = 4
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(p+bk))))
	*(*uint16)(unsafe.Add(a, uint32(q+bl))) = uint16(c5)
	bm = 6
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(p+3))))
	*(*uint16)(unsafe.Add(a, uint32(q+bm))) = uint16(c6)
	ae = 8
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(p+bl))))
	*(*uint16)(unsafe.Add(a, uint32(q+ae))) = uint16(c7)
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	*(*uint16)(unsafe.Add(a, uint32(q+10))) = uint16(c8)
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(p+bm))))
	*(*uint16)(unsafe.Add(a, uint32(q+12))) = uint16(c9)
	da = int32(*(*uint8)(unsafe.Add(a, uint32(p+7))))
	*(*uint16)(unsafe.Add(a, uint32(q+14))) = uint16(da)
	bn = bj - ae
	if ae < bn {
		p = p + ae
		q = q + 16
		bj = bn
		goto aj
	}
	goto ai
n:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25902352
	dl = *(*int32)(unsafe.Add(a, uint32(l2)))
	dm = *(*int32)(unsafe.Add(a, uint32(dl)+12))
	m.StepsLeft = b - 1
	dn = m.T0[dm].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if dn == 0 {
		goto ak
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bM = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	dK = 47
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(dK)
	aK = 0
	bN = 5
	m.StepsLeft = b - 1
	dL = Fn8749(m, l1, c+44, aK, 1)
	a = m.M
	b = m.StepsLeft
	dM = *(*int32)(unsafe.Add(a, uint32(c)+72))
	aL = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if aL < aK {
		goto al
	}
	H = aL >> (uint(bN) % 32)
am:
	if H != 0 {
		goto an
	}
ao:
	if bM < aK {
		goto ap
	}
	e = bM >> (uint(bN) % 32)
aq:
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if bR&1 != 0 {
		goto q
	}
	dP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = base.I32_extend16_s(bR)
	if aM < 0 {
		goto ar
	}
	aj = aM >> 5
as:
	bS = aj & (aj >> 31)
	ak = aj - bS
	dQ = base.B2i32(ak < 14)
	if ak < 14 {
		goto q
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if aM&2 != 0 {
		goto at
	}
	bT = dR
au:
	al = bS<<1 + bT
	if al != 25902368 {
		goto av
	}
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25902368
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	r = int32(*(*int16)(unsafe.Add(a, uint32(l1)+4)))
	if r < 0 {
		goto ax
	}
	k = r >> 5
ay:
	if k == 14 {
		s = 14
		goto j
	}
	if r&1 != 0 {
		goto r
	}
	bW = 14
	if bW <= k {
		goto az
	}
	aN = k
aA:
	dV = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r&2 != 0 {
		goto aB
	}
	bX = dV
aC:
	g = aN<<1 + bX
	f = k - aN
	aO = base.B2i32(f <= 0)
	if aO|base.B2i32(g == 25902400) != 0 {
		goto e
	}
	dW = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if dW != 47 {
		goto c
	}
	if uint32(f) < 2 {
		goto e
	}
	dX = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if dX != 122 {
		goto c
	}
	if f == 2 {
		goto e
	}
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if dY != 111 {
		goto c
	}
	if uint32(f) < 4 {
		goto e
	}
	dZ = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if dZ != 100 {
		goto c
	}
	if f == 4 {
		goto e
	}
	d0 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if d0 != 105 {
		goto c
	}
	if uint32(f) < 6 {
		goto e
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if d1 != 97 {
		goto c
	}
	if f == 6 {
		goto e
	}
	d2 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+12)))
	if d2 != 99 {
		goto c
	}
	if uint32(f) < 8 {
		goto e
	}
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+14)))
	if base.B2i32(d3 != 115)|base.B2i32(f <= 7) != 0 {
		goto c
	}
	s = 22
j:
	if s == k {
		goto aD
	}
	if r&1 != 0 {
		goto r
	}
	if s < k {
		goto aE
	}
	aP = k
aF:
	t = k - aP
	if t <= 0 {
		goto f
	}
	ec = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r&2 != 0 {
		goto aG
	}
	b3 = ec
aH:
	x = aP<<1 + b3
	if x == 25902450 {
		goto f
	}
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if ed != 47 {
		goto a
	}
	if uint32(t) < 2 {
		goto f
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(x)+2)))
	if ee != 102 {
		goto a
	}
	if t == 2 {
		goto f
	}
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(x)+4)))
	if ef != 111 {
		goto a
	}
	if uint32(t) < 4 {
		goto f
	}
	eg = int32(*(*uint16)(unsafe.Add(a, uint32(x)+6)))
	if eg != 114 {
		goto a
	}
	if t == 4 {
		goto f
	}
	eh = int32(*(*uint16)(unsafe.Add(a, uint32(x)+8)))
	if eh != 109 {
		goto a
	}
	if uint32(t) < 6 {
		goto f
	}
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(x)+10)))
	if ei != 97 {
		goto a
	}
	if t == 6 {
		goto f
	}
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(x)+12)))
	if base.B2i32(ej != 116)|base.B2i32(t <= 6) != 0 {
		goto a
	}
	aQ = 7
x:
	aR = aQ + s
	if aR == k {
		goto s
	}
	if r&1 != 0 {
		goto r
	}
	if aR < k {
		goto aI
	}
	aS = k
aJ:
	ao = k - aS
	if ao <= 0 {
		goto y
	}
	ek = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if r&2 != 0 {
		goto aK
	}
	b5 = ek
aL:
	b6 = aS<<1 + b5
	if b6 == 25902464 {
		goto y
	}
	b7 = 12
	if uint32(b7) <= uint32(ao) {
		goto aM
	}
	b8 = ao
aN:
	b9 = b8 + 1
	ap = 0
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = int32(*(*uint16)(unsafe.Add(a, uint32(b6+ap))))
	em = int32(*(*uint16)(unsafe.Add(a, uint32(ap)+uint32(_consts[58]))))
	if el != em {
		goto a
	}
	ca = 1
	cb = b9 - ca
	if ca < cb {
		b9 = cb
		ap = ap + 2
		goto aO
	}
y:
	if 11 < ao {
		goto s
	}
a:
	if uint32(e) < uint32(k) {
		goto aP
	}
aQ:
	aa = 0
	m.StepsLeft = b - 1
	fs = Fn8759(m, l1, aa, aa, aa, aa, aa)
	a = m.M
	b = m.StepsLeft
	n = j
	goto b
O:
	af = dh
	goto P
Q:
	aE = bu
	goto R
S:
	aF = a3
	goto T
U:
	bz = 1
	bA = aF + aE<<(uint(bz)%32)
	ag = -16
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = int32(*(*uint16)(unsafe.Add(a, uint32(ag+bA))))
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(ag)+uint32(_consts[59]))))
	if dj != dk {
		goto n
	}
	bB = ag + 2
	if uint32(bA+bB) < uint32(by+bx<<(uint(bz)%32)) {
		ag = bB
		goto aR
	}
	goto V
d:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25837860
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if fx&4 == 0 {
		goto g
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cD = fy - 4
	fz = *(*int32)(unsafe.Add(a, uint32(cD)))
	cE = fz - 1
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	if cE != 0 {
		goto g
	}
	fA = *(*int32)(unsafe.Add(a, uint32(c)+80))
	cF = fA - 4
	if cF == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, cF)
	a = m.M
	b = m.StepsLeft
	goto g
z:
	ft = *(*int32)(unsafe.Add(a, uint32(aI)))
	m.StepsLeft = b - 1
	L = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if L != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = l
	m.StepsLeft = b - 1
	Fn8594(m, c+44, ft, c+16, c+12, 3, l3)
	a = m.M
	b = m.StepsLeft
	fw = *(*int32)(unsafe.Add(a, uint32(l3)))
	if fw <= 0 {
		n = aI
		goto b
	}
	goto d
t:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = P
	goto z
A:
	if ab <= 1023 {
		goto aU
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ab
	cC = 65512
aV:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = P
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(cC)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ab + 1
	goto t
ak:
	if j == 0 {
		goto aW
	}
	aI = j
aX:
	dB = *(*int32)(unsafe.Add(a, uint32(l2)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+16))
	m.StepsLeft = b - 1
	P = m.T0[dC].(func(*base.Module, int32, int32, int32) int32)(m, l2, c+60, l3)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dD {
		goto d
	}
	m.StepsLeft = b - 1
	l = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto z
aW:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	do = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if E == do {
		goto aZ
	}
a0:
	m.StepsLeft = b - 1
	d = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto a1
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = bJ + 1
	du = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(du+bJ<<2))) = d
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto d
u:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = bK + 1
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	*(*int32)(unsafe.Add(a, uint32(dv+bK<<2))) = d
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = b - 1
	G = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	m.StepsLeft = b - 1
	Fn8594(m, c+44, dw, c+28, c+24, 3, l3)
	a = m.M
	b = m.StepsLeft
	dz = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < dz {
		goto d
	}
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(dA)+20)) = 4771
	aI = d
	goto aX
a4:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	goto u
aZ:
	if E == 8 {
		goto a5
	}
	F = E << 1
a6:
	if F <= 0 {
		goto B
	}
	bC = F << 2
	if bC == 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	bD = Fn1061(m, bC)
	a = m.M
	b = m.StepsLeft
	if bD == 0 {
		goto B
	}
	aG = bD
a8:
	if E <= 0 {
		goto C
	}
	if uint32(E) < uint32(F) {
		goto a9
	}
	bE = F
ba:
	bF = bE << 2
	if bF == 0 {
		goto C
	}
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	base.MemoryCopy(m, aG, dp, bF)
C:
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if dq == 0 {
		goto D
	}
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+176))
	if bG == 25542640 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, bG)
	a = m.M
	b = m.StepsLeft
D:
	dr = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+184)) = uint8(dr)
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = F
	*(*int32)(unsafe.Add(a, uint32(l0)+176)) = aG
	goto a0
a5:
	F = 32
	goto a6
a7:
	aG = 25542640
	goto a8
a9:
	bE = E
	goto ba
a1:
	bH = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = bH
	ds = *(*int32)(unsafe.Add(a, uint32(l3)))
	if bH < ds {
		goto u
	}
	bI = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bI
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4770
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 4776
	dt = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+52)) = uint16(dt)
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 1056964608
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 127
	m.StepsLeft = b - 1
	aH = Fn1061(m, 1524)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aH
	if aH == bI {
		goto a4
	}
	ah = 0
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = aH + ah
	cK = 2147483649
	*(*int64)(unsafe.Add(a, uint32(B))) = cK
	*(*int64)(unsafe.Add(a, uint32(B+8))) = -9223372032559808512
	*(*int64)(unsafe.Add(a, uint32(B+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(B+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(B+24))) = cK
	if !(uint32(ah) <= 1487) {
		*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
		*(*int64)(unsafe.Add(a, uint32(d)+36)) = 63
		*(*int32)(unsafe.Add(a, uint32(d)+20)) = 4771
		*(*int32)(unsafe.Add(a, uint32(d))) = d + 4
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(B+44))) = 0
	*(*int64)(unsafe.Add(a, uint32(B+36))) = 2147483649
	ah = ah + 48
	goto bb
a2:
	dx = 2
	*(*uint16)(unsafe.Add(a, uint32(G)+4)) = uint16(dx)
	*(*int32)(unsafe.Add(a, uint32(G))) = 25837860
	m.StepsLeft = b - 1
	dy = Fn8750(m, G, l1, 0)
	a = m.M
	b = m.StepsLeft
	goto a3
aY:
	dE = 8
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(dE)
	*(*int32)(unsafe.Add(a, uint32(l))) = 25837860
	if P == 0 {
		goto bc
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if -1 <= ai {
		goto bd
	}
be:
	dI = 1
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(dI)
	*(*int64)(unsafe.Add(a, uint32(l)+12)) = 0
	goto t
bc:
	dF = 2
	*(*uint16)(unsafe.Add(a, uint32(l)+4)) = uint16(dF)
	goto t
bd:
	if ai == -1 {
		goto bf
	}
	dH = int32(*(*uint16)(unsafe.Add(a, uint32(P+ai<<1))))
	if dH == 0 {
		ab = ai
		goto A
	}
	goto be
bf:
	aJ = 0
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = aJ + 2
	dG = int32(*(*uint16)(unsafe.Add(a, uint32(aJ+P))))
	if dG != 0 {
		aJ = bL
		goto bg
	}
	ab = (bL - 2) >> 1
	goto A
al:
	H = dM
	goto am
an:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if aL&2 != 0 {
		goto bh
	}
	bO = dN
bi:
	bP = 0
	if bP < H {
		goto bj
	}
	bQ = bP
bk:
	m.StepsLeft = b - 1
	dO = Fn8749(m, dL, bO, H>>31&H, bQ)
	a = m.M
	b = m.StepsLeft
	goto ao
bh:
	bO = a3
	goto bi
bj:
	bQ = H
	goto bk
ap:
	e = dJ
	goto aq
s:
	ep = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.StepsLeft = b - 1
	eq = Fn8593(m, ep, l1)
	a = m.M
	b = m.StepsLeft
	if eq == 0 {
		goto bl
	}
bm:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	cd = 0
	if e|base.B2i32(cc&1 == cd) == cd {
		goto bn
	}
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aq = base.I32_extend16_s(cc)
	if aq < 0 {
		goto bo
	}
	ce = aq >> 5
bp:
	if uint32(e) < uint32(ce) {
		goto bq
	}
br:
	T = 0
	m.StepsLeft = b - 1
	ez = Fn8759(m, l1, T, T, T, T, T)
	a = m.M
	b = m.StepsLeft
	n = j
	goto b
q:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25902368
	goto s
ar:
	aj = dP
	goto as
at:
	bT = ac
	goto au
av:
	if ak < 14 {
		goto bs
	}
	bU = 14
bt:
	am = 0
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = int32(*(*uint16)(unsafe.Add(a, uint32(am+al))))
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(am)+uint32(_consts[59]))))
	if dS != dT {
		goto q
	}
	bV = am + 2
	if uint32(al+bV) < uint32(al+bU<<1) {
		am = bV
		goto bu
	}
	goto aw
bs:
	bU = ak
	goto bt
r:
	if e != 0 {
		goto a
	}
	en = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(en)
	Q = 0
	m.StepsLeft = b - 1
	eo = Fn8759(m, l1, Q, Q, Q, Q, Q)
	a = m.M
	b = m.StepsLeft
	n = j
	goto b
ax:
	k = dU
	goto ay
az:
	aN = bW
	goto aA
aB:
	bX = ac
	goto aC
c:
	if aO|base.B2i32(g == 25902416) != 0 {
		goto i
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if d4 != 47 {
		goto h
	}
	if uint32(f) < 2 {
		goto i
	}
	d5 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+2)))
	if d5 != 121 {
		goto h
	}
	if f == 2 {
		goto i
	}
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+4)))
	if d6 != 101 {
		goto h
	}
	if uint32(f) < 4 {
		goto i
	}
	d7 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+6)))
	if d7 != 97 {
		goto h
	}
	if f == 4 {
		goto i
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+8)))
	if d8 != 114 {
		goto h
	}
	if uint32(f) < 6 {
		goto i
	}
	d9 = int32(*(*uint16)(unsafe.Add(a, uint32(g)+10)))
	if base.B2i32(d9 != 115)|base.B2i32(f <= 5) != 0 {
		goto h
	}
	s = 20
	goto j
e:
	if f <= 7 {
		goto c
	}
	s = 22
	goto j
h:
	if aO|base.B2i32(g == 25902432) == 0 {
		goto bv
	}
bw:
	if f < 9 {
		goto a
	}
	s = 23
	goto j
i:
	if f <= 5 {
		goto h
	}
	s = 20
	goto j
bv:
	bY = 9
	if uint32(bY) <= uint32(f) {
		goto bx
	}
	bZ = f
by:
	b0 = bZ + 1
	an = 0
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = int32(*(*uint16)(unsafe.Add(a, uint32(g+an))))
	eb = int32(*(*uint16)(unsafe.Add(a, uint32(an)+uint32(_consts[60]))))
	if ea != eb {
		goto a
	}
	b1 = 1
	b2 = b0 - b1
	if b1 < b2 {
		b0 = b2
		an = an + 2
		goto bz
	}
	goto bw
bx:
	bZ = bY
	goto by
aD:
	aQ = 0
	goto x
f:
	b4 = 7
	if t < b4 {
		goto a
	}
	aQ = b4
	goto x
aE:
	aP = s
	goto aF
aG:
	b3 = ac
	goto aH
aI:
	aS = aR
	goto aJ
aK:
	b5 = ac
	goto aL
aM:
	b8 = b7
	goto aN
bA:
	m.StepsLeft = b - 1
	eA = Fn10417(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	eB = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < eB {
		goto d
	}
	if eA != 3 {
		goto bB
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l2)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	m.StepsLeft = b - 1
	eV = m.T0[eU].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if eV == 8 {
		goto bC
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l2)))
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+12))
	m.StepsLeft = b - 1
	fi = m.T0[fh].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if fi != 2 {
		goto E
	}
	m.StepsLeft = b - 1
	Fn10418(m, l0, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	fj = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < fj {
		goto d
	}
E:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	cA = 0
	if e|base.B2i32(cz&1 == cA) == cA {
		goto bD
	}
	fl = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	at = base.I32_extend16_s(cz)
	if at < 0 {
		goto bE
	}
	cB = at >> 5
bF:
	if uint32(cB) <= uint32(e) {
		goto v
	}
	if e <= 1023 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
	fn = at | 65504
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fn)
v:
	Y = 0
	m.StepsLeft = b - 1
	fo = Fn8759(m, l1, Y, Y, Y, Y, Y)
	a = m.M
	b = m.StepsLeft
	n = j
	goto b
bl:
	er = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = b - 1
	es = Fn8593(m, er, l1)
	a = m.M
	b = m.StepsLeft
	if es == 0 {
		goto bA
	}
	goto bm
bn:
	et = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(et)
	R = 0
	m.StepsLeft = b - 1
	eu = Fn8759(m, l1, R, R, R, R, R)
	a = m.M
	b = m.StepsLeft
	n = j
	goto b
bo:
	ce = ev
	goto bp
bq:
	if !(e <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
		ey = aq | 65504
		*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(ey)
		goto br
	}
	ew = aq&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(ew)
	S = 0
	m.StepsLeft = b - 1
	ex = Fn8759(m, l1, S, S, S, S, S)
	a = m.M
	b = m.StepsLeft
	n = j
	goto b
bB:
	m.StepsLeft = b - 1
	U = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto bH
	}
bI:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	aU = 0
F:
	m.StepsLeft = b - 1
	Fn8933(m, a1, aU, l3)
	a = m.M
	b = m.StepsLeft
	eH = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < eH {
		goto d
	}
	eI = *(*int32)(unsafe.Add(a, uint32(l1)))
	eJ = *(*int32)(unsafe.Add(a, uint32(eI)+28))
	m.StepsLeft = b - 1
	ch = m.T0[eJ].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	if ch != 0 {
		goto G
	}
	eK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < eK {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
G:
	m.StepsLeft = b - 1
	Fn8933(m, a1, ch, l3)
	a = m.M
	b = m.StepsLeft
	eL = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < eL {
		goto d
	}
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	cj = 0
	if e|base.B2i32(ci&1 == cj) == cj {
		goto bJ
	}
	eO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	ar = base.I32_extend16_s(ci)
	if ar < 0 {
		goto bK
	}
	ck = ar >> 5
bL:
	if uint32(e) < uint32(ck) {
		goto bM
	}
bN:
	X = 0
	m.StepsLeft = b - 1
	eS = Fn8759(m, l1, X, X, X, X, X)
	a = m.M
	b = m.StepsLeft
	n = j
	goto b
bH:
	eC = 2
	*(*uint16)(unsafe.Add(a, uint32(U)+4)) = uint16(eC)
	*(*int32)(unsafe.Add(a, uint32(U))) = 25837860
	cf = 0
	m.StepsLeft = b - 1
	aT = Fn8750(m, U, l0+376, cf)
	a = m.M
	b = m.StepsLeft
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(U)+4)))
	if eD&1 == cf {
		aU = aT
		goto F
	}
	eE = *(*int32)(unsafe.Add(a, uint32(aT)))
	eF = *(*int32)(unsafe.Add(a, uint32(eE)+4))
	m.StepsLeft = b - 1
	m.T0[eF].(func(*base.Module, int32))(m, aT)
	a = m.M
	b = m.StepsLeft
	cg = 0
	eG = *(*int32)(unsafe.Add(a, uint32(l3)))
	if cg < eG {
		aU = cg
		goto F
	}
	goto bI
bJ:
	eM = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(eM)
	V = 0
	m.StepsLeft = b - 1
	eN = Fn8759(m, l1, V, V, V, V, V)
	a = m.M
	b = m.StepsLeft
	n = j
	goto b
bK:
	ck = eO
	goto bL
bM:
	if !(e <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
		eR = ar | 65504
		*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(eR)
		goto bN
	}
	eP = ar&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(eP)
	W = 0
	m.StepsLeft = b - 1
	eQ = Fn8759(m, l1, W, W, W, W, W)
	a = m.M
	b = m.StepsLeft
	n = j
	goto b
bC:
	eW = *(*int32)(unsafe.Add(a, uint32(l2)))
	eX = *(*int32)(unsafe.Add(a, uint32(eW)+40))
	m.StepsLeft = b - 1
	m.T0[eX].(func(*base.Module, int32, int32, int32))(m, c+44, l2, l3)
	a = m.M
	b = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cl = u << 6
	if 67108863 < uint32(u) {
		goto bO
	}
	cm = cl | 4
bP:
	m.StepsLeft = b - 1
	aV = Fn1061(m, cm)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto bQ
	}
	aW = 0
	eZ = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aW < eZ {
		C = aW
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	C = aW
k:
	e0 = *(*int32)(unsafe.Add(a, uint32(l2)))
	e1 = *(*int32)(unsafe.Add(a, uint32(e0)+52))
	m.StepsLeft = b - 1
	e2 = m.T0[e1].(func(*base.Module, int32, int32, int32, int32) int32)(m, l2, C, u, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = 0
	e3 = m.G0
	v = e3 - 32
	m.G0 = v
	e4 = *(*int32)(unsafe.Add(a, uint32(a2)))
	m.StepsLeft = b - 1
	J = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		goto bR
	}
bS:
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = C
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = C
	m.StepsLeft = b - 1
	Fn8594(m, v+28, e4, v+16, v+12, 3, l3)
	a = m.M
	b = m.StepsLeft
	m.G0 = v + 32
	e7 = m.G0
	w = e7 - 32
	m.G0 = w
	e8 = *(*int32)(unsafe.Add(a, uint32(l0+60)))
	m.StepsLeft = b - 1
	K = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		goto bT
	}
bU:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = K
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = u
	m.StepsLeft = b - 1
	Fn8594(m, w+28, e8, w+16, w+12, 1, l3)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + 32
	fb = *(*int32)(unsafe.Add(a, uint32(l3)))
	aX = *(*int32)(unsafe.Add(a, uint32(c+156)))
	if aX == 0 {
		goto H
	}
	aY = aX - 4
	ct = *(*int32)(unsafe.Add(a, uint32(aY)))
	if ct != 0 {
		goto bV
	}
bW:
	if aY == 25542640 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
H:
	if fb <= 0 {
		goto E
	}
	goto d
bO:
	cm = -1
	goto bP
bQ:
	*(*int32)(unsafe.Add(a, uint32(aV))) = u
	I = aV + 4
	if u == 0 {
		C = I
		goto k
	}
	cn = u & 7
	if cn != 0 {
		goto bX
	}
	cr = I
bY:
	if uint32((u-1)&67108863) < 7 {
		C = I
		goto k
	}
	h = cr
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = 25837860
	*(*int32)(unsafe.Add(a, uint32(h))) = y
	z = 2
	*(*uint16)(unsafe.Add(a, uint32(h+452))) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(h+448))) = y
	*(*uint16)(unsafe.Add(a, uint32(h+388))) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(h+384))) = y
	*(*uint16)(unsafe.Add(a, uint32(h+324))) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(h+320))) = y
	*(*uint16)(unsafe.Add(a, uint32(h+260))) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(h+256))) = y
	*(*uint16)(unsafe.Add(a, uint32(h+196))) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(h+192))) = y
	*(*uint16)(unsafe.Add(a, uint32(h+132))) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(h+128))) = y
	*(*uint16)(unsafe.Add(a, uint32(h+68))) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(h - -64))) = y
	*(*uint16)(unsafe.Add(a, uint32(h+4))) = uint16(z)
	cs = h + 512
	if cs != I+cl {
		h = cs
		goto bZ
	}
	C = I
	goto k
bX:
	as = I
	co = cn
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(as))) = 25837860
	eY = 2
	*(*uint16)(unsafe.Add(a, uint32(as+4))) = uint16(eY)
	cp = as - -64
	cq = co - 1
	if cq != 0 {
		as = cp
		co = cq
		goto b0
	}
	cr = cp
	goto bY
bR:
	e5 = 2
	*(*uint16)(unsafe.Add(a, uint32(J)+4)) = uint16(e5)
	*(*int32)(unsafe.Add(a, uint32(J))) = 25837860
	m.StepsLeft = b - 1
	e6 = Fn8750(m, J, l1, 0)
	a = m.M
	b = m.StepsLeft
	goto bS
bT:
	e9 = 2
	*(*uint16)(unsafe.Add(a, uint32(K)+4)) = uint16(e9)
	*(*int32)(unsafe.Add(a, uint32(K))) = 25837860
	m.StepsLeft = b - 1
	fa = Fn8750(m, K, l1, 0)
	a = m.M
	b = m.StepsLeft
	goto bU
bV:
	aZ = ct << 6
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = aZ + aX
	*(*int32)(unsafe.Add(a, uint32(a0+-64))) = 25837860
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(a0-60))))
	if fc&4 == 0 {
		goto w
	}
	cu = a0 - 48
	fd = *(*int32)(unsafe.Add(a, uint32(cu)))
	cv = fd - 4
	fe = *(*int32)(unsafe.Add(a, uint32(cv)))
	cw = fe - 1
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	if cw != 0 {
		goto w
	}
	ff = *(*int32)(unsafe.Add(a, uint32(cu)))
	cx = ff - 4
	if cx == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, cx)
	a = m.M
	b = m.StepsLeft
w:
	cy = aZ + -64
	if cy != 0 {
		aZ = cy
		goto b1
	}
	goto bW
bD:
	fk = 2
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fk)
	goto v
bE:
	cB = fl
	goto bF
bG:
	fm = at&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fm)
	goto v
aP:
	if !(e <= 1023) {
		*(*int32)(unsafe.Add(a, uint32(l1)+8)) = e
		fr = r | 65504
		*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fr)
		goto aQ
	}
	fp = r&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(l1)+4)) = uint16(fp)
	Z = 0
	m.StepsLeft = b - 1
	fq = Fn8759(m, l1, Z, Z, Z, Z, Z)
	a = m.M
	b = m.StepsLeft
	n = j
	goto b
aU:
	cC = ab<<5 | 8
	goto aV
aS:
	fu = 2
	*(*uint16)(unsafe.Add(a, uint32(L)+4)) = uint16(fu)
	*(*int32)(unsafe.Add(a, uint32(L))) = 25837860
	m.StepsLeft = b - 1
	fv = Fn8750(m, L, i, 0)
	a = m.M
	b = m.StepsLeft
	goto aT
}
func Fn10920(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var cq, ga, bc, U, n, gb, b, cr, gc, al, cs, ct, cu, cv, gd, bd int32
	var ge, gf, k, gg, am, gh, gi, gj, cw, gk, gl, gm, gn, gp, gq, be int32
	var cx, bf, gr, gs, gt, bg, gu, gv, az, gw, gx, cy, gy, V, cz, cA int32
	var gz, cB, bh, gA, gB, gC, aA, cC, gD, cD, cE, cF, gE, gF, bi, aB int32
	var gG, bj, gH, gI, gJ, gK, bk, gL, gM, gN, gO, gP, I, cG, gQ, gR int32
	var cH, cI, cJ, cK, gS, bl, bm, p, gT, gU, cL, W, gV, gW, gX, gY int32
	var cM, gZ, cN, g0, g1, g2, g3, g4, g5, cO, cP, cQ, cR, X, g6, g7 int32
	var g8, g9, ha, hb, aC, q, hc, cS, Y, hd, he, hf, hg, cT, hh, hi int32
	var hj, hk, hl, cU, cV, cW, cX, A, hm, hn, ho, hp, hq, hr, hs, ht int32
	var aD, B, cY, aE, hu, hv, hw, cZ, hx, hy, hz, hA, c0, hB, hC, hD int32
	var r, hE, c1, Z, hF, hG, hH, hI, c2, hJ, c3, hK, hL, hM, hN, hO int32
	var c4, c5, c6, c7, s, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ int32
	var aF, c8, c9, h0, da, d, e, h1, db, dc, h2, J, dd, bn, de, df int32
	var h3, aG, aH, bo, dg, dh, bp, h4, aa, K, di, dj, bq, h5, aI, dk int32
	var h6, dl, h7, br, dm, h8, dn, do, dp, bs, h9, dq, ia, dr, ds, dt int32
	var du, ab, ib, ic, aJ, dv, id, aK, dw, bt, dx, dy, bu, dz, dA, bv int32
	var ac, bw, ie, ig, bx, aL, dB, ih, aM, dC, aN, dD, aO, by, dE, ii int32
	var ij, bz, ik, il, dF, dG, an, ad, im, in, dH, io, dI, ip, bA, bB int32
	var dJ, dK, ae, bC, iq, ir, bD, aP, dL, is, aQ, dM, aR, dN, aS, bE int32
	var dO, it, iu, bF, iv, dP, iw, ix, iy, iz, dQ, iA, iB, dR, iC, iD int32
	var iE, dS, iF, iG, dT, iH, f, iI, iJ, iK, iL, iM, iN, iO, iP, dU int32
	var iQ, dV, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, v, aT int32
	var dW, dX, i3, ao, aU, bG, dY, dZ, bH, i4, ap, d0, d1, bI, i5, aV int32
	var d2, i6, d3, i7, bJ, d4, i8, d5, d6, d7, bK, i9, d8, ja, d9, ea int32
	var eb, ec, af, jb, jc, ed, ee, jd, je, bL, jf, jg, ef, w, i, bM int32
	var jh, eg, ji, jj, eh, aq, jk, jl, ei, jm, ej, jn, jo, jp, ek, aW int32
	var L, t, jq, jr, js, el, bN, aX, em, en, eo, bO, bP, jt, ep, ju int32
	var jv, jw, eq, er, jx, jy, C, jz, es, aY, jA, jB, jC, et, jD, jE int32
	var jF, jG, eu, jH, jI, jJ, ev, jK, jL, ew, ex, ey, aZ, jM, jN, jO int32
	var ez, jP, jQ, jR, jS, eA, jT, jU, eB, bQ, N, eC, jV, jW, jX, jY int32
	var jZ, eD, j0, j1, j2, j3, j4, eE, eF, eG, eH, eI, j5, j6, O, D int32
	var eJ, eK, eL, j7, eM, eN, j8, j9, eO, ka, kb, kc, eP, kd, g, ke int32
	var kf, kg, kh, ki, kj, kk, kl, eQ, km, eR, kn, ko, kp, kq, kr, ks int32
	var kt, ku, kv, kw, kx, ky, x, a0, a1, kz, kA, eS, y, j, bR, kB int32
	var eT, kC, kD, eU, ar, kE, kF, eV, kG, eW, kH, kI, kJ, eX, a2, P int32
	var u, kK, kL, kM, eY, bS, a3, eZ, e0, e1, bT, bU, kN, e2, kO, kP int32
	var kQ, e3, e4, kR, kS, E, h, e5, Q, e6, ag, kT, kU, kV, kW, e7 int32
	var kX, kY, kZ, k0, k1, e8, e9, fa, fb, bV, bW, k2, fc, bX, fd, fe int32
	var k3, k4, k5, k6, as, k7, ff, fg, k8, fh, k9, la, lb, R, fi, bY int32
	var fj, lc, ld, fk, le, a4, lf, lg, lh, li, bZ, b0, ah, fl, lj, lk int32
	var a5, fm, ll, fn, fo, fp, fq, a6, fr, fs, ft, lm, at, ln, fu, lo int32
	var lp, lq, fv, lr, a7, au, ls, z, b1, fw, lt, b2, lu, lv, a8, lw int32
	var lx, fx, ly, lz, o, b3, lA, lB, lC, a9, lD, lE, fy, lF, lG, fz int32
	var b4, fA, lH, lI, fB, lJ, lK, fC, lL, b5, lM, lN, lO, lP, b6, b7 int32
	var b8, b9, lQ, fD, lR, fE, lS, lT, lU, lV, ba, ca, lW, fF, lX, cb int32
	var cc, lY, lZ, l5, fG, l6, av, l7, l8, l9, ma, aw, l, fH, ai, fI int32
	var mb, mc, fJ, cd, ce, cf, fK, md, me, mf, mg, mh, mi, fL, fM, mj int32
	var fN, mk, fO, ml, fP, mm, mn, mo, cg, mp, mq, ax, mr, fQ, fR, ch int32
	var ms, ci, mt, mu, fS, mv, mw, mx, my, cj, mz, mA, mB, mC, ck, mD int32
	var fT, mE, mF, mG, mH, cl, mI, mJ, fU, fV, fW, aj, mK, mL, mM, mN int32
	var ak, mO, mP, fX, mQ, mR, fY, F, mS, fZ, f0, f1, mT, mU int32
	var mV, f2, cm, mW, mX, mY, mZ, m0, m1, m2, f3, f4, cn, m3, G, S int64
	var ay, m4, bb, co, m5, H, T, f5, f6, f7, f8, f9, cp, m6 int64
	_, _, _, _ = gH, gU, hc, hE
	cq = 0
	ga = m.G0
	bc = 16
	U = ga - bc
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = l1
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = l2 + bc
	mV = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(U)+12)) = uint8(base.B2i32(mV == -506806140923))
	n = U + 4
	gb = m.G0
	b = gb - 592
	m.G0 = b
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = cq
	cr = l0 + bc
	*(*int32)(unsafe.Add(a, uint32(b)+564)) = cr
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 564
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = gc
	al = b + 572
	cs = b + 560
	ct = b + 556
	cu = b + 548
	cv = b + 555
	gd = m.G0
	bd = gd - 400
	m.G0 = bd
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+296))
	m.StepsLeft = c - 1
	k = Fn6592(m, bd+8, l0, gf)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn6603(m, k)
	a = m.M
	c = m.StepsLeft
	gg = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if gg == cq {
		goto ak
	}
	m.StepsLeft = c - 1
	gh = Fn6597(m, k)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(cs))) = gh
	m.StepsLeft = c - 1
	gi = Fn6598(m, k, 0)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ct))) = gi
	m.StepsLeft = c - 1
	gj = Fn6599(m, k)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(gj)
	cw = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if cw == 2 {
		goto al
	}
am:
	if cw == 1 {
		goto an
	}
	gn = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if gn == 0 {
		goto ao
	}
	gq = *(*int32)(unsafe.Add(a, uint32(k)+44))
	be = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	cx = be & 3
	if 2 <= uint32(cx) {
		goto ap
	}
	bg = be & -4
	gu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg)))))
	if gu&1 != 0 {
		goto aq
	}
	az = bg
ar:
	gw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az)))))
	if gw&1 != 0 {
		goto as
	}
	cy = az
at:
	gy = *(*int32)(unsafe.Add(a, uint32(cy+32)))
	V = gy
l:
	*(*int32)(unsafe.Add(a, uint32(al))) = V
	cz = *(*int32)(unsafe.Add(a, uint32(k)+16))
	cA = *(*int32)(unsafe.Add(a, uint32(V)+52))
	if cA == 0 {
		bh = cz
		goto C
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cA)+8))
	bh = cz - (gz + 33)
C:
	*(*int32)(unsafe.Add(a, uint32(cu))) = bh
au:
	*(*int32)(unsafe.Add(a, uint32(k)+120)) = 25432296
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(k)+388)))
	if 3 <= uint32(gA) {
		goto av
	}
	gB = *(*int32)(unsafe.Add(a, uint32(k)+128))
	gC = *(*int32)(unsafe.Add(a, uint32(k)+124))
	*(*int32)(unsafe.Add(a, uint32(gB))) = gC
	m.G0 = bd + 400
	aA = *(*int32)(unsafe.Add(a, uint32(b)+560))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+572))
	if cC == 0 {
		aB = aA
		goto q
	}
	gD = *(*int32)(unsafe.Add(a, uint32(cC)+12))
	f2 = *(*int64)(unsafe.Add(a, uint32(gD+24)))
	if f2&-4294967296 == -523986010112 {
		goto aw
	}
	cD = base.I32_wrap_i64(f2)
	cE = *(*int32)(unsafe.Add(a, uint32(cD)+68))
	if cE == 0 {
		goto ax
	}
	gF = *(*int32)(unsafe.Add(a, uint32(cE)))
	bi = gF
ay:
	if bi == 0 {
		aB = aA
		goto q
	}
	aB = bi
q:
	cm = 0
	*(*int64)(unsafe.Add(a, uint32(b)+495)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+488)) = cm
	*(*int64)(unsafe.Add(a, uint32(b)+480)) = cm
	gG = 255
	*(*uint8)(unsafe.Add(a, uint32(b)+509)) = uint8(gG)
	bj = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+507)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(b)+503)) = 16777217
	gH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	*(*uint16)(unsafe.Add(a, uint32(b)+540)) = uint16(bj)
	*(*int32)(unsafe.Add(a, uint32(b)+536)) = bj
	*(*int64)(unsafe.Add(a, uint32(b)+528)) = 4294967297
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+118)))
	*(*uint8)(unsafe.Add(a, uint32(b)+509)) = uint8(gI)
	gJ = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if gJ == 1 {
		goto az
	}
aA:
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if bk != 0 {
		goto aB
	}
aC:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+117)))
	if gN&1 != 0 {
		goto aD
	}
aE:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+555)))
	*(*uint8)(unsafe.Add(a, uint32(b)+492)) = uint8(gP)
	I = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+541)) = uint8(I)
	cG = 1
	*(*int32)(unsafe.Add(a, uint32(b)+528)) = cG
	*(*int32)(unsafe.Add(a, uint32(b)+480)) = aA
	*(*uint8)(unsafe.Add(a, uint32(b)+524)) = uint8(cG)
	gQ = *(*int32)(unsafe.Add(a, uint32(b)+548))
	*(*int32)(unsafe.Add(a, uint32(b)+520)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(b)+556))
	*(*int32)(unsafe.Add(a, uint32(b)+516)) = gR
	if l4 != 0 {
		goto aF
	}
	cH = 8471538
aG:
	if l4 != 0 {
		goto aH
	}
	cI = 8471581
aI:
	if l3 != 0 {
		goto aJ
	}
	cJ = cI
aK:
	*(*int32)(unsafe.Add(a, uint32(b)+512)) = cJ
	*(*int32)(unsafe.Add(a, uint32(b)+484)) = aB
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+497)) = uint8(cK)
	*(*int64)(unsafe.Add(a, uint32(b)+468)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+372)) = 25954168
	gS = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+476)) = uint8(gS)
	bl = b + 388
	*(*int32)(unsafe.Add(a, uint32(b)+376)) = bl
	*(*int64)(unsafe.Add(a, uint32(b)+388)) = 0
	*(*int64)(unsafe.Add(a, uint32(b)+380)) = 343597383688
	*(*int32)(unsafe.Add(a, uint32(b)+364)) = l0
	bm = l0 | cK
	*(*int32)(unsafe.Add(a, uint32(b)+368)) = bm
	p = b + 364
	m.StepsLeft = c - 1
	gT = Fn5134(m, p)
	a = m.M
	c = m.StepsLeft
	if gT == 0 {
		F = I
		goto a
	}
	if l3 != 0 {
		goto aL
	}
aM:
	q = b + 364
	hc = 8471142
	cS = b + 368
	Y = *(*int32)(unsafe.Add(a, uint32(q)+16))
	hd = *(*int32)(unsafe.Add(a, uint32(q)+104))
	if hd == 1 {
		goto aN
	}
	hj = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(hj-Y) <= 7 {
		goto aO
	}
	cU = Y
aP:
	cV = cU + 8
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = cV
	if uint32(Y) <= uint32(cV) {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.G0 = U + 16
	m.StepsLeft = c
	return F
av:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	*(*int32)(unsafe.Add(a, uint32(cs))) = am
	*(*int32)(unsafe.Add(a, uint32(ct))) = am
	*(*int32)(unsafe.Add(a, uint32(cu))) = am
	*(*uint8)(unsafe.Add(a, uint32(cv))) = uint8(am)
	goto au
aT:
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(al))) = cB
	bh = cB
	goto C
al:
	gk = *(*int32)(unsafe.Add(a, uint32(k)+108))
	if gk == 2 {
		goto aT
	}
	goto am
an:
	gl = *(*int32)(unsafe.Add(a, uint32(k)+24))
	gm = *(*int32)(unsafe.Add(a, uint32(gl)+8))
	V = gm
	goto l
ao:
	gp = *(*int32)(unsafe.Add(a, uint32(k)+360))
	V = gp
	goto l
ap:
	if cx == 3 {
		goto aS
	}
	bf = be & -4
	gr = 0
	gs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)))))
	if gs&1 == gr {
		V = bf
		goto l
	}
	gt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bf)))))
	V = gt & -8
	goto l
aq:
	gv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bg)))))
	az = gv & -8
	goto ar
as:
	gx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(az)))))
	cy = gx & -8
	goto at
r:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
a:
	mS = *(*int32)(unsafe.Add(a, uint32(b)+468))
	switch mS - 1 {
	case 0:
		goto aU
	case 1:
		goto aV
	default:
	}
m:
	mT = *(*int32)(unsafe.Add(a, uint32(b)+564))
	mU = *(*int32)(unsafe.Add(a, uint32(b)+568))
	*(*int32)(unsafe.Add(a, uint32(mT))) = mU
	m.G0 = b + 592
	goto aR
i:
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 8637672
	mO = *(*int32)(unsafe.Add(a, uint32(b)+204))
	mP = *(*int32)(unsafe.Add(a, uint32(b)+208))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mP
	fX = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if da != fX {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 25362068
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+308))
	mR = *(*int32)(unsafe.Add(a, uint32(b)+312))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mR
	fY = *(*int32)(unsafe.Add(a, uint32(b)+320))
	if fY == c8 {
		F = ak
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, fY)
	a = m.M
	c = m.StepsLeft
	F = ak
	goto a
s:
	ak = 0
	goto i
g:
	mK = *(*int32)(unsafe.Add(a, uint32(b)+164))
	mL = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mL
	mM = *(*int32)(unsafe.Add(a, uint32(b)+176))
	mN = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mN
	ak = aj
	goto i
D:
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	aj = fU
	goto g
t:
	mI = *(*int32)(unsafe.Add(a, uint32(b)+152))
	mJ = *(*int32)(unsafe.Add(a, uint32(b)+156))
	fU = cl
	fV = mI
	fW = mJ
	goto D
aY:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 120, 0, 1)
	a = m.M
	c = m.StepsLeft
	cl = a4
	goto t
aZ:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
b:
	mG = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mH = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mH
	ak = 0
	goto i
aw:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cF = *(*int32)(unsafe.Add(a, uint32(cD)+60))
	if cF == 0 {
		aB = aA
		goto q
	}
	gE = *(*int32)(unsafe.Add(a, uint32(cF)))
	bi = gE
	goto ay
az:
	gK = 4
	*(*uint8)(unsafe.Add(a, uint32(b)+498)) = uint8(gK)
	goto aA
aB:
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+48)))
	*(*uint8)(unsafe.Add(a, uint32(b)+494)) = uint8(gL)
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+66)))
	*(*uint8)(unsafe.Add(a, uint32(b)+501)) = uint8(gM)
	goto aC
aD:
	gO = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+495)) = uint8(gO)
	goto aE
aF:
	cH = 8455479
	goto aG
aH:
	cI = 8471219
	goto aI
aJ:
	cJ = cH
	goto aK
aL:
	gU = 8628700
	cL = b + 368
	W = *(*int32)(unsafe.Add(a, uint32(p)+16))
	gV = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if gV == 1 {
		goto a0
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(g3-W) <= 5 {
		goto a1
	}
	cO = W
a2:
	cP = cO + 6
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cP
	if uint32(W) <= uint32(cP) {
		goto a3
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
n:
	if aC == 0 {
		F = I
		goto a
	}
	goto aM
a0:
	gW = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(gW) < uint32(W+6) {
		goto a4
	}
	cM = W
a5:
	gZ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	cN = cM + gZ
	g0 = int32(*(*uint16)(unsafe.Add(a, _consts[61])))
	*(*uint16)(unsafe.Add(a, uint32(cN)+4)) = uint16(g0)
	g1 = *(*int32)(unsafe.Add(a, _consts[62]))
	*(*int32)(unsafe.Add(a, uint32(cN))) = g1
	g2 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = g2 + 6
	aC = 1
	goto n
a4:
	m.StepsLeft = c - 1
	gX = Fn1105(m, cL, 6)
	a = m.M
	c = m.StepsLeft
	if gX != 0 {
		gY = *(*int32)(unsafe.Add(a, uint32(p)+16))
		cM = gY
		goto a5
	}
	aC = 0
	goto n
a1:
	m.StepsLeft = c - 1
	g4 = Fn1106(m, cL, 6)
	a = m.M
	c = m.StepsLeft
	if g4 != 0 {
		g5 = *(*int32)(unsafe.Add(a, uint32(p)+16))
		cO = g5
		goto a2
	}
	aC = 0
	goto n
a3:
	cQ = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if cQ != 0 {
		goto a6
	}
	cR = 2
a7:
	X = W<<1 + cR
	g6 = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(g6)
	g7 = int32(*(*uint8)(unsafe.Add(a, _consts[63])))
	*(*uint16)(unsafe.Add(a, uint32(X)+2)) = uint16(g7)
	g8 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	*(*uint16)(unsafe.Add(a, uint32(X)+4)) = uint16(g8)
	g9 = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	*(*uint16)(unsafe.Add(a, uint32(X)+6)) = uint16(g9)
	ha = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	*(*uint16)(unsafe.Add(a, uint32(X)+8)) = uint16(ha)
	hb = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	*(*uint16)(unsafe.Add(a, uint32(X)+10)) = uint16(hb)
	aC = 1
	goto n
a6:
	cR = cQ
	goto a7
o:
	if aD == 0 {
		F = I
		goto a
	}
	B = b + 368
	if l4 != 0 {
		goto a8
	}
a9:
	r = b + 364
	hE = 8623504
	c1 = b + 368
	Z = *(*int32)(unsafe.Add(a, uint32(r)+16))
	hF = *(*int32)(unsafe.Add(a, uint32(r)+104))
	if hF == 1 {
		goto ba
	}
	hM = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(hM-Z) <= 10 {
		goto bb
	}
	c4 = Z
bc:
	c5 = c4 + 11
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = c5
	if uint32(Z) <= uint32(c5) {
		goto bd
	}
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	he = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(he) < uint32(Y+8) {
		goto be
	}
	cT = Y
bf:
	hh = *(*int32)(unsafe.Add(a, uint32(q)+12))
	mW = *(*int64)(unsafe.Add(a, _consts[67]))
	*(*int64)(unsafe.Add(a, uint32(cT+hh))) = mW
	hi = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = hi + 8
	aD = 1
	goto o
be:
	m.StepsLeft = c - 1
	hf = Fn1105(m, cS, 8)
	a = m.M
	c = m.StepsLeft
	if hf != 0 {
		hg = *(*int32)(unsafe.Add(a, uint32(q)+16))
		cT = hg
		goto bf
	}
	aD = 0
	goto o
aO:
	m.StepsLeft = c - 1
	hk = Fn1106(m, cS, 8)
	a = m.M
	c = m.StepsLeft
	if hk != 0 {
		hl = *(*int32)(unsafe.Add(a, uint32(q)+16))
		cU = hl
		goto aP
	}
	aD = 0
	goto o
aQ:
	cW = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if cW != 0 {
		goto bg
	}
	cX = 2
bh:
	A = Y<<1 + cX
	hm = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(hm)
	hn = int32(*(*uint8)(unsafe.Add(a, _consts[68])))
	*(*uint16)(unsafe.Add(a, uint32(A)+2)) = uint16(hn)
	ho = int32(*(*uint8)(unsafe.Add(a, _consts[69])))
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(ho)
	hp = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*uint16)(unsafe.Add(a, uint32(A)+6)) = uint16(hp)
	hq = int32(*(*uint8)(unsafe.Add(a, _consts[71])))
	*(*uint16)(unsafe.Add(a, uint32(A)+8)) = uint16(hq)
	hr = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	*(*uint16)(unsafe.Add(a, uint32(A)+10)) = uint16(hr)
	hs = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	*(*uint16)(unsafe.Add(a, uint32(A)+12)) = uint16(hs)
	ht = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	*(*uint16)(unsafe.Add(a, uint32(A)+14)) = uint16(ht)
	aD = 1
	goto o
bg:
	cX = cW
	goto bh
a8:
	cY = *(*int32)(unsafe.Add(a, uint32(b)+384))
	aE = *(*int32)(unsafe.Add(a, uint32(b)+380))
	hu = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if hu == 1 {
		goto bi
	}
	if aE == cY {
		goto bj
	}
	c0 = aE
bk:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+376))
	hC = 42
	*(*uint16)(unsafe.Add(a, uint32(hB+c0<<1))) = uint16(hC)
bl:
	hD = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = hD + 1
	goto a9
bi:
	if aE == cY {
		goto bm
	}
	cZ = aE
bn:
	hx = *(*int32)(unsafe.Add(a, uint32(b)+376))
	hy = 42
	*(*uint8)(unsafe.Add(a, uint32(cZ+hx))) = uint8(hy)
	goto bl
bm:
	m.StepsLeft = c - 1
	hv = Fn1105(m, B, 1)
	a = m.M
	c = m.StepsLeft
	if hv == 0 {
		F = I
		goto a
	}
	hw = *(*int32)(unsafe.Add(a, uint32(b)+380))
	cZ = hw
	goto bn
bj:
	m.StepsLeft = c - 1
	hz = Fn1106(m, B, 1)
	a = m.M
	c = m.StepsLeft
	if hz == 0 {
		F = I
		goto a
	}
	hA = *(*int32)(unsafe.Add(a, uint32(b)+380))
	c0 = hA
	goto bk
p:
	if aF == 0 {
		F = I
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(b)+324)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(b)+316)) = bm
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = 25362108
	c8 = b + 332
	*(*int32)(unsafe.Add(a, uint32(b)+320)) = c8
	c9 = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+308)) = c9
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+312)) = h0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 200 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+232)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = bm
	da = b + 240
	*(*int32)(unsafe.Add(a, uint32(b)+220)) = da
	*(*int32)(unsafe.Add(a, uint32(b)+208)) = b + 308
	*(*int32)(unsafe.Add(a, uint32(b)+204)) = c9
	*(*int32)(unsafe.Add(a, uint32(b)+200)) = 8637788
	d = b + 216
	e = b + 316
	h1 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 2 <= uint32(h1) {
		goto bo
	}
bp:
	ey = *(*int32)(unsafe.Add(a, uint32(b)+384))
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+380))
	jM = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if jM == 1 {
		goto bq
	}
	if ey == aZ {
		goto br
	}
	eA = aZ
bs:
	jT = *(*int32)(unsafe.Add(a, uint32(b)+376))
	jU = 10
	*(*uint16)(unsafe.Add(a, uint32(jT+eA<<1))) = uint16(jU)
bt:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+380))
	bQ = 1
	N = eB + bQ
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = N
	eC = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+197)) = uint16(eC)
	*(*uint8)(unsafe.Add(a, uint32(b)+196)) = uint8(bQ)
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+476)))
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = N - jV
	*(*uint8)(unsafe.Add(a, uint32(b)+199)) = uint8(eC)
	jW = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if jW == bQ {
		goto bu
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if uint32(j2-N) <= 3 {
		goto bv
	}
	eE = N
bw:
	eF = eE + 4
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = eF
	if uint32(eF) < uint32(N) {
		goto aZ
	}
	eG = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if eG != 0 {
		goto bx
	}
	eH = 2
by:
	*(*int64)(unsafe.Add(a, uint32(N<<1+eH))) = 2815278050181161
bz:
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = -523986010112
	eI = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = eI
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = j5
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 164
	O = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = O
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = j6
	eJ = b + 172
	eK = b + 184
	eL = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if eL == D {
		goto E
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(n)))
	ay = *(*int64)(unsafe.Add(a, uint32(j7+eL<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(b)+184)) = ay
	if ay&-4294967296 != -498216206336 {
		bb = ay
		goto F
	}
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 80
	*(*uint32)(unsafe.Add(a, uint32(b)+88)) = uint32(ay)
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = eM
	eN = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = eN
	j8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+340))
	eO = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	if eO == 0 {
		goto bA
	}
	m.StepsLeft = c - 1
	ka = m.T0[eO].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+88, eJ)
	a = m.M
	c = m.StepsLeft
	kb = *(*int32)(unsafe.Add(a, uint32(b)+80))
	kc = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kc
	if ka == 0 {
		aj = D
		goto g
	}
	eP = *(*int32)(unsafe.Add(a, uint32(b)+172))
	if eP != 0 {
		a1 = eP
		goto G
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(b)+184))
	bb = m4
F:
	if bb&-4294967296 == -489626271744 {
		goto bB
	}
	kd = m.G0
	g = kd - 16
	m.G0 = g
	co = *(*int64)(unsafe.Add(a, uint32(eK)))
	if co&-4294967296 == -498216206336 {
		goto bC
	}
	H = co
bD:
	T = H & -4294967296
	if T != -541165879296 {
		goto bE
	}
	m.StepsLeft = c - 1
	ki = Fn1778(m, l0, base.I32_wrap_i64(H), 0)
	a = m.M
	c = m.StepsLeft
	x = ki
c:
	m.G0 = g + 16
	a0 = x
bF:
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = a0
	if a0 != 0 {
		a1 = a0
		goto G
	}
	aj = D
	goto g
ba:
	hG = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(hG) < uint32(Z+11) {
		goto bG
	}
	c2 = Z
bH:
	hJ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	c3 = c2 + hJ
	hK = *(*int32)(unsafe.Add(a, _consts[75]))
	*(*int32)(unsafe.Add(a, uint32(c3)+7)) = hK
	mX = *(*int64)(unsafe.Add(a, _consts[76]))
	*(*int64)(unsafe.Add(a, uint32(c3))) = mX
	hL = *(*int32)(unsafe.Add(a, uint32(r)+16))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = hL + 11
	aF = 1
	goto p
bG:
	m.StepsLeft = c - 1
	hH = Fn1105(m, c1, 11)
	a = m.M
	c = m.StepsLeft
	if hH != 0 {
		hI = *(*int32)(unsafe.Add(a, uint32(r)+16))
		c2 = hI
		goto bH
	}
	aF = 0
	goto p
bb:
	m.StepsLeft = c - 1
	hN = Fn1106(m, c1, 11)
	a = m.M
	c = m.StepsLeft
	if hN != 0 {
		hO = *(*int32)(unsafe.Add(a, uint32(r)+16))
		c4 = hO
		goto bc
	}
	aF = 0
	goto p
bd:
	c6 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if c6 != 0 {
		goto bI
	}
	c7 = 2
bJ:
	s = Z<<1 + c7
	hP = int32(*(*uint8)(unsafe.Add(a, _consts[76])))
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(hP)
	hQ = int32(*(*uint8)(unsafe.Add(a, _consts[77])))
	*(*uint16)(unsafe.Add(a, uint32(s)+2)) = uint16(hQ)
	hR = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	*(*uint16)(unsafe.Add(a, uint32(s)+4)) = uint16(hR)
	hS = int32(*(*uint8)(unsafe.Add(a, _consts[79])))
	*(*uint16)(unsafe.Add(a, uint32(s)+6)) = uint16(hS)
	hT = int32(*(*uint8)(unsafe.Add(a, _consts[80])))
	*(*uint16)(unsafe.Add(a, uint32(s)+8)) = uint16(hT)
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[81])))
	*(*uint16)(unsafe.Add(a, uint32(s)+10)) = uint16(hU)
	hV = int32(*(*uint8)(unsafe.Add(a, _consts[82])))
	*(*uint16)(unsafe.Add(a, uint32(s)+12)) = uint16(hV)
	hW = int32(*(*uint8)(unsafe.Add(a, _consts[75])))
	*(*uint16)(unsafe.Add(a, uint32(s)+14)) = uint16(hW)
	hX = int32(*(*uint8)(unsafe.Add(a, _consts[83])))
	*(*uint16)(unsafe.Add(a, uint32(s)+16)) = uint16(hX)
	hY = int32(*(*uint8)(unsafe.Add(a, _consts[84])))
	*(*uint16)(unsafe.Add(a, uint32(s)+18)) = uint16(hY)
	hZ = int32(*(*uint8)(unsafe.Add(a, _consts[85])))
	*(*uint16)(unsafe.Add(a, uint32(s)+20)) = uint16(hZ)
	aF = 1
	goto p
bI:
	c7 = c6
	goto bJ
bo:
	db = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 80
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	dc = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = dc
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = db
	h2 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	J = h2 - 1
	if 9 <= uint32(J) {
		goto bK
	}
	if J == 0 {
		ew = dc
		ex = db
		goto bL
	}
H:
	dF = l0 + 12
	dG = 0
	an = dG
	ad = dG
bM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	im = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(im) <= uint32(ad) {
		goto r
	}
	in = *(*int32)(unsafe.Add(a, uint32(n)))
	dH = *(*int32)(unsafe.Add(a, uint32(b)+224))
	io = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if dH == io {
		goto bN
	}
	dP = dH
bO:
	iw = *(*int32)(unsafe.Add(a, uint32(b)+220))
	m2 = *(*int64)(unsafe.Add(a, uint32(an+in)))
	*(*int64)(unsafe.Add(a, uint32(iw+dP<<3))) = m2
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	ix = *(*int32)(unsafe.Add(a, uint32(b)+224))
	*(*int32)(unsafe.Add(a, uint32(b)+224)) = ix + 1
	iy = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(iy) <= uint32(ad) {
		goto r
	}
	iz = *(*int32)(unsafe.Add(a, uint32(n)))
	f3 = *(*int64)(unsafe.Add(a, uint32(iz+an)))
	if f3&-4294967296 != -498216206336 {
		goto I
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 176
	*(*uint32)(unsafe.Add(a, uint32(b)+184)) = uint32(f3)
	*(*int32)(unsafe.Add(a, uint32(b)+180)) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+176)) = dF
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iB = *(*int32)(unsafe.Add(a, uint32(iA)+340))
	dR = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	if dR == 0 {
		goto bP
	}
	m.StepsLeft = c - 1
	iC = m.T0[dR].(func(*base.Module, int32, int32, int32) int32)(m, l0, b+184, b+88)
	a = m.M
	c = m.StepsLeft
	iD = *(*int32)(unsafe.Add(a, uint32(b)+176))
	iE = *(*int32)(unsafe.Add(a, uint32(b)+180))
	*(*int32)(unsafe.Add(a, uint32(iD))) = iE
	if iC == 0 {
		goto b
	}
	dS = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dS != 0 {
		dW = dS
		goto bQ
	}
I:
	iF = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(iF) <= uint32(ad) {
		goto r
	}
	iG = *(*int32)(unsafe.Add(a, uint32(n)))
	dT = iG + an
	f4 = *(*int64)(unsafe.Add(a, uint32(dT)))
	if f4&-4294967296 == -489626271744 {
		goto bR
	}
	iH = m.G0
	f = iH - 16
	m.G0 = f
	cn = *(*int64)(unsafe.Add(a, uint32(dT)))
	if cn&-4294967296 == -498216206336 {
		goto bS
	}
	G = cn
bT:
	S = G & -4294967296
	if S != -541165879296 {
		goto bU
	}
	m.StepsLeft = c - 1
	iM = Fn1778(m, l0, base.I32_wrap_i64(G), 0)
	a = m.M
	c = m.StepsLeft
	v = iM
d:
	m.G0 = f + 16
	aT = v
bV:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = aT
	if aT == 0 {
		goto b
	}
	dW = aT
bQ:
	dX = *(*int32)(unsafe.Add(a, uint32(b)+324))
	i3 = *(*int32)(unsafe.Add(a, uint32(b)+328))
	if dX == i3 {
		goto bW
	}
	ed = dW
	ee = dX
bX:
	jd = *(*int32)(unsafe.Add(a, uint32(b)+320))
	*(*int32)(unsafe.Add(a, uint32(jd+ee<<2))) = ed
	je = *(*int32)(unsafe.Add(a, uint32(b)+324))
	*(*int32)(unsafe.Add(a, uint32(b)+324)) = je + 1
	bL = *(*int32)(unsafe.Add(a, uint32(b)+88))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if jf&16 == 0 {
		goto bY
	}
	w = bL
bZ:
	i = b + 364
	bM = b + 368
	jh = *(*int32)(unsafe.Add(a, uint32(i)+104))
	if jh != 1 {
		goto J
	}
	eg = *(*int32)(unsafe.Add(a, uint32(w)))
	if eg&1024 != 0 {
		goto b0
	}
	m.StepsLeft = c - 1
	jo = Fn5134(m, i)
	a = m.M
	c = m.StepsLeft
	if jo != 0 {
		goto J
	}
	C = 0
e:
	if C == 0 {
		goto b
	}
	jz = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if uint32(ad) < uint32(jz-2) {
		goto b1
	}
b2:
	ev = ad + 1
	if J != ev {
		an = an + 8
		ad = ev
		goto bM
	}
	jK = *(*int32)(unsafe.Add(a, uint32(b)+80))
	jL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	ew = jK
	ex = jL
bL:
	*(*int32)(unsafe.Add(a, uint32(ew))) = ex
	goto bp
bK:
	if J != 1 {
		goto b3
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aG == b+332 {
		aa = 16
		K = aG
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aH == 0 {
		goto b4
	}
	if 268435455 < uint32(aH) {
		goto v
	}
	bo = 1
	dg = 3
	dh = aH << (uint(dg) % 32)
	aa = aH<<(uint(bo)%32) | base.B2i32(uint32(dg) < uint32(bo<<(uint(0-base.I32_clz(dh-bo))%32)-dh))
	K = aG
u:
	if b+332 == K {
		goto b5
	}
	do = aa << 2
	m.StepsLeft = c - 1
	dp = Fn1064(m, K, do)
	a = m.M
	c = m.StepsLeft
	if dp != 0 {
		ds = dp
		goto K
	}
	bs = *(*int32)(unsafe.Add(a, uint32(e)))
	if bs&1 == 0 {
		goto b6
	}
	dq = bs & -2
	ia = *(*int32)(unsafe.Add(a, uint32(dq)+112))
	m.StepsLeft = c - 1
	dr = Fn5610(m, ia, 2, do, K, dq)
	a = m.M
	c = m.StepsLeft
	if dr != 0 {
		ds = dr
		goto K
	}
	ab = 0
j:
	if ab != 0 {
		goto b7
	}
b8:
	ik = *(*int32)(unsafe.Add(a, uint32(b)+80))
	il = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(ik))) = il
	goto s
v:
	bp = *(*int32)(unsafe.Add(a, uint32(e)))
	if bp&1 != 0 {
		goto b9
	}
	h4 = 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+74)) = uint8(h4)
	ab = 0
	goto j
b3:
	dd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bn = dd + J
	if base.B2i32(uint32(bn) < uint32(dd))|base.B2i32(268435455 < uint32(bn)) != 0 {
		goto v
	}
	de = 2
	df = (0 - base.I32_clz(bn<<(uint(de)%32)-1)) & 31
	if uint32(df) < uint32(de) {
		goto v
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aa = int32(uint32(int32(1)<<(uint(df)%32)) >> 2)
	K = h3
	goto u
b4:
	aa = 1
	K = aG
	goto u
b9:
	m.StepsLeft = c - 1
	Fn6732(m, bp&-2)
	a = m.M
	c = m.StepsLeft
	ab = 0
	goto j
L:
	ab = du
	goto j
M:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aa
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dt
	du = 1
	goto L
b5:
	di = aa << 2
	m.StepsLeft = c - 1
	dj = Fn1061(m, di)
	a = m.M
	c = m.StepsLeft
	if dj == 0 {
		goto ca
	}
	br = dj
	dm = K
cb:
	h8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	dn = h8 << 2
	if dn != 0 {
		goto cc
	}
cd:
	dt = br
	goto M
ca:
	bq = *(*int32)(unsafe.Add(a, uint32(e)))
	if bq&1 == 0 {
		goto ce
	}
	aI = 0
	dk = bq & -2
	h6 = *(*int32)(unsafe.Add(a, uint32(dk)+112))
	m.StepsLeft = c - 1
	dl = Fn5610(m, h6, aI, di, aI, dk)
	a = m.M
	c = m.StepsLeft
	if dl == aI {
		du = aI
		goto L
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	br = dl
	dm = h7
	goto cb
ce:
	h5 = 1
	*(*uint8)(unsafe.Add(a, uint32(bq)+73)) = uint8(h5)
	ab = 0
	goto j
cc:
	base.MemoryCopy(m, br, dm, dn)
	goto cd
K:
	dt = ds
	goto M
b6:
	h9 = 1
	*(*uint8)(unsafe.Add(a, uint32(bs)+73)) = uint8(h9)
	ab = 0
	goto j
b7:
	ib = *(*int32)(unsafe.Add(a, uint32(b)+232))
	if uint32(J) <= uint32(ib) {
		goto H
	}
	ic = *(*int32)(unsafe.Add(a, uint32(b)+224))
	aJ = J - ic
	dv = b + 240
	if aJ == 1 {
		goto cf
	}
cg:
	aK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	dw = 1
	if aJ == dw {
		goto ch
	}
	bu = aJ + aK
	if base.B2i32(uint32(bu) < uint32(aJ))|base.B2i32(134217727 < uint32(bu)) != 0 {
		bv = 0
		goto N
	}
	dz = 1
	dA = 3
	bv = int32(uint32(dz<<(uint(0-base.I32_clz(bu<<(uint(dA)%32)-dz))%32)) >> (uint(dA) % 32))
N:
	ac = bv
O:
	if ac == 0 {
		goto ci
	}
	ig = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ig != dv {
		goto cj
	}
	bx = ac
ck:
	m.StepsLeft = c - 1
	aL = Fn163(m, d, bx)
	a = m.M
	c = m.StepsLeft
	if aL != 0 {
		goto cl
	}
cm:
	bz = base.B2i32(aL != 0)
P:
	if bz != 0 {
		goto H
	}
	goto b8
cj:
	m.StepsLeft = c - 1
	aN = Fn163(m, d, ac)
	a = m.M
	c = m.StepsLeft
	if aN != 0 {
		goto cn
	}
co:
	bz = base.B2i32(aN != 0)
	goto P
cf:
	id = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if id == dv {
		bx = 16
		goto ck
	}
	goto cg
ch:
	if aK == 0 {
		bv = dw
		goto N
	}
	if 134217727 < uint32(aK) {
		ac = 0
		goto O
	}
	bt = 1
	dx = aK << (uint(bt) % 32)
	dy = dx << 3
	ac = base.B2i32(7 < uint32(bt<<(uint(0-base.I32_clz(dy-bt))%32)-dy)) | dx
	goto O
ci:
	bw = *(*int32)(unsafe.Add(a, uint32(d)))
	if bw&1 != 0 {
		goto cp
	}
	ie = 1
	*(*uint8)(unsafe.Add(a, uint32(bw)+74)) = uint8(ie)
cq:
	bz = 0
	goto P
cp:
	m.StepsLeft = c - 1
	Fn6732(m, bw&-2)
	a = m.M
	c = m.StepsLeft
	goto cq
cl:
	dB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ih = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aM = 0
cr:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dC = aM + dB
	if !(uint32(dC) < uint32(dB+ih<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = bx
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aL
		goto cm
	}
	mY = *(*int64)(unsafe.Add(a, uint32(dC)))
	*(*int64)(unsafe.Add(a, uint32(aM+aL))) = mY
	aM = aM + 8
	goto cr
cn:
	dD = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = 0
	by = dD
cs:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dE = aO + dD
	ii = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(dE) < uint32(by+ii<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, by)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = ac
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aN
		goto co
	}
	mZ = *(*int64)(unsafe.Add(a, uint32(dE)))
	*(*int64)(unsafe.Add(a, uint32(aO+aN))) = mZ
	ij = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aO = aO + 8
	by = ij
	goto cs
bN:
	dI = b + 240
	ip = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ip == dI {
		bD = 16
		goto ct
	}
	bA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bA == 0 {
		goto cu
	}
	if 134217727 < uint32(bA) {
		ae = 0
		goto Q
	}
	bB = 1
	dJ = bA << (uint(bB) % 32)
	dK = dJ << 3
	ae = base.B2i32(7 < uint32(bB<<(uint(0-base.I32_clz(dK-bB))%32)-dK)) | dJ
Q:
	if ae == 0 {
		goto cv
	}
	ir = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ir != dI {
		goto cw
	}
	bD = ae
ct:
	m.StepsLeft = c - 1
	aP = Fn163(m, d, bD)
	a = m.M
	c = m.StepsLeft
	if aP != 0 {
		goto cx
	}
cy:
	bF = base.B2i32(aP != 0)
R:
	if bF == 0 {
		goto b
	}
	iv = *(*int32)(unsafe.Add(a, uint32(b)+224))
	dP = iv
	goto bO
cw:
	m.StepsLeft = c - 1
	aR = Fn163(m, d, ae)
	a = m.M
	c = m.StepsLeft
	if aR != 0 {
		goto cz
	}
cA:
	bF = base.B2i32(aR != 0)
	goto R
cu:
	ae = 1
	goto Q
cv:
	bC = *(*int32)(unsafe.Add(a, uint32(d)))
	if bC&1 != 0 {
		goto cB
	}
	iq = 1
	*(*uint8)(unsafe.Add(a, uint32(bC)+74)) = uint8(iq)
cC:
	bF = 0
	goto R
cB:
	m.StepsLeft = c - 1
	Fn6732(m, bC&-2)
	a = m.M
	c = m.StepsLeft
	goto cC
cx:
	dL = *(*int32)(unsafe.Add(a, uint32(d)+4))
	is = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = 0
cD:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dM = aQ + dL
	if !(uint32(dM) < uint32(dL+is<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = bD
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP
		goto cy
	}
	m0 = *(*int64)(unsafe.Add(a, uint32(dM)))
	*(*int64)(unsafe.Add(a, uint32(aQ+aP))) = m0
	aQ = aQ + 8
	goto cD
cz:
	dN = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = 0
	bE = dN
cE:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dO = aS + dN
	it = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(dO) < uint32(bE+it<<3)) {
		m.StepsLeft = c - 1
		Fn1062(m, bE)
		a = m.M
		c = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = ae
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
		goto cA
	}
	m1 = *(*int64)(unsafe.Add(a, uint32(dO)))
	*(*int64)(unsafe.Add(a, uint32(aS+aR))) = m1
	iu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = aS + 8
	bE = iu
	goto cE
bP:
	*(*int32)(unsafe.Add(a, uint32(dF))) = dQ
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = 0
	goto I
bR:
	aT = base.I32_wrap_i64(f4)
	goto bV
cF:
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+uint32(_consts[5])))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+1300))
	v = i2
	goto d
cG:
	iY = *(*int32)(unsafe.Add(a, uint32(f)))
	iZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(iY))) = iZ
	v = 0
	goto d
bS:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = cn
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 52
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = iI
	m.StepsLeft = c - 1
	iJ = Fn6869(m, l0, 3, f+8)
	a = m.M
	c = m.StepsLeft
	if iJ == 0 {
		goto cG
	}
	m3 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	iK = *(*int32)(unsafe.Add(a, uint32(f)))
	iL = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(iK))) = iL
	G = m3
	goto bT
cH:
	if uint64(G) <= 18446743528248705023 {
		goto cI
	}
	if S <= -493921239041 {
		goto cJ
	}
	if S != -493921239040 {
		goto cK
	}
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(G)
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 32
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = iR
	m.StepsLeft = c - 1
	iS = Fn5390(m, l0, f+8, 10)
	a = m.M
	c = m.StepsLeft
	iT = *(*int32)(unsafe.Add(a, uint32(f)))
	iU = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iU
	v = iS
	goto d
bU:
	if S != -489626271744 {
		goto cH
	}
	v = base.I32_wrap_i64(G)
	goto d
cI:
	m.StepsLeft = c - 1
	iN = Fn1790(m, l0, base.F64_reinterpret_i64(G), 10)
	a = m.M
	c = m.StepsLeft
	v = iN
	goto d
S:
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+uint32(_consts[5])))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)+2112))
	v = iX
	goto d
cJ:
	if S == -532575944704 {
		goto cF
	}
	if S != -515396075520 {
		goto S
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iP = *(*int32)(unsafe.Add(a, uint32(iO)+uint32(_consts[5])))
	if base.I32_wrap_i64(G) != 0 {
		goto cL
	}
	dU = 544
cM:
	iQ = *(*int32)(unsafe.Add(a, uint32(iP+dU)))
	v = iQ
	goto d
cL:
	dU = 1876
	goto cM
cK:
	if S != -485331304448 {
		goto S
	}
	dV = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, dV)
	a = m.M
	c = m.StepsLeft
	v = dV
	goto d
bW:
	ao = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ao == b+332 {
		ap = 16
		goto T
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if aU == 0 {
		goto cN
	}
	if 268435455 < uint32(aU) {
		goto cO
	}
	bG = 1
	dY = 3
	dZ = aU << (uint(dY) % 32)
	ap = aU<<(uint(bG)%32) | base.B2i32(uint32(dY) < uint32(bG<<(uint(0-base.I32_clz(dZ-bG))%32)-dZ))
T:
	if b+332 == ao {
		goto cP
	}
	d6 = ap << 2
	m.StepsLeft = c - 1
	d7 = Fn1064(m, ao, d6)
	a = m.M
	c = m.StepsLeft
	if d7 != 0 {
		ea = d7
		goto U
	}
	bK = *(*int32)(unsafe.Add(a, uint32(e)))
	if bK&1 == 0 {
		goto cQ
	}
	d8 = bK & -2
	ja = *(*int32)(unsafe.Add(a, uint32(d8)+112))
	m.StepsLeft = c - 1
	d9 = Fn5610(m, ja, 2, d6, ao, d8)
	a = m.M
	c = m.StepsLeft
	if d9 != 0 {
		ea = d9
		goto U
	}
	af = 0
k:
	if af == 0 {
		goto b
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)+324))
	jc = *(*int32)(unsafe.Add(a, uint32(b)+88))
	ed = jc
	ee = jb
	goto bX
cO:
	bH = *(*int32)(unsafe.Add(a, uint32(e)))
	if bH&1 != 0 {
		goto cR
	}
	i4 = 1
	*(*uint8)(unsafe.Add(a, uint32(bH)+74)) = uint8(i4)
	af = 0
	goto k
cN:
	ap = 1
	goto T
cR:
	m.StepsLeft = c - 1
	Fn6732(m, bH&-2)
	a = m.M
	c = m.StepsLeft
	af = 0
	goto k
V:
	af = ec
	goto k
W:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = ap
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = eb
	ec = 1
	goto V
cP:
	d0 = ap << 2
	m.StepsLeft = c - 1
	d1 = Fn1061(m, d0)
	a = m.M
	c = m.StepsLeft
	if d1 == 0 {
		goto cS
	}
	bJ = d1
	d4 = ao
cT:
	i8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	d5 = i8 << 2
	if d5 != 0 {
		goto cU
	}
cV:
	eb = bJ
	goto W
cS:
	bI = *(*int32)(unsafe.Add(a, uint32(e)))
	if bI&1 == 0 {
		goto cW
	}
	aV = 0
	d2 = bI & -2
	i6 = *(*int32)(unsafe.Add(a, uint32(d2)+112))
	m.StepsLeft = c - 1
	d3 = Fn5610(m, i6, aV, d0, aV, d2)
	a = m.M
	c = m.StepsLeft
	if d3 == aV {
		ec = aV
		goto V
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bJ = d3
	d4 = i7
	goto cT
cW:
	i5 = 1
	*(*uint8)(unsafe.Add(a, uint32(bI)+73)) = uint8(i5)
	af = 0
	goto k
cU:
	base.MemoryCopy(m, bJ, d4, d5)
	goto cV
U:
	eb = ea
	goto W
cQ:
	i9 = 1
	*(*uint8)(unsafe.Add(a, uint32(bK)+73)) = uint8(i9)
	af = 0
	goto k
bY:
	jg = *(*int32)(unsafe.Add(a, uint32(b)+364))
	m.StepsLeft = c - 1
	ef = Fn5955(m, bL, jg)
	a = m.M
	c = m.StepsLeft
	if ef == 0 {
		goto b
	}
	w = ef
	goto bZ
J:
	jp = *(*int32)(unsafe.Add(a, uint32(w)+8))
	ek = *(*int32)(unsafe.Add(a, uint32(w)))
	if ek&64 != 0 {
		goto cX
	}
	aW = jp
cY:
	L = *(*int32)(unsafe.Add(a, uint32(i)+16))
	t = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if ek&1024 != 0 {
		goto cZ
	}
	ju = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(ju) < uint32(t+L) {
		goto c0
	}
	eq = L
c1:
	er = t << 1
	if er != 0 {
		goto c2
	}
c3:
	jy = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = jy + t
c4:
	C = 1
	goto e
b0:
	ji = *(*int32)(unsafe.Add(a, uint32(w)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(i)+20))
	eh = *(*int32)(unsafe.Add(a, uint32(i)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if uint32(jj) < uint32(eh+aq) {
		goto c5
	}
	ei = eh
c6:
	if aq != 0 {
		goto c7
	}
c8:
	jn = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = jn + aq
	C = 1
	goto e
c5:
	m.StepsLeft = c - 1
	jk = Fn1105(m, bM, aq)
	a = m.M
	c = m.StepsLeft
	if jk != 0 {
		jl = *(*int32)(unsafe.Add(a, uint32(i)+16))
		ei = jl
		goto c6
	}
	C = 0
	goto e
c7:
	jm = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if eg&64 != 0 {
		goto c9
	}
	ej = ji
da:
	base.MemoryCopy(m, jm+ei, ej, aq)
	goto c8
c9:
	ej = w + 8
	goto da
cX:
	aW = w + 8
	goto cY
db:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
cZ:
	jq = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if uint32(jq-L) < uint32(t) {
		goto dc
	}
	el = L
dd:
	bN = el + t
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = bN
	if uint32(bN) < uint32(L) {
		goto db
	}
	if aW != 0 {
		goto de
	}
	aX = 1
df:
	em = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if em != 0 {
		goto dg
	}
	en = 2
dh:
	eo = L<<1 + en
	if uint32(t) <= 15 {
		goto di
	}
	m.StepsLeft = c - 1
	Fn315(m, aX, t, eo, bN-L)
	a = m.M
	c = m.StepsLeft
	C = 1
	goto e
dc:
	m.StepsLeft = c - 1
	jr = Fn1106(m, bM, t)
	a = m.M
	c = m.StepsLeft
	if jr != 0 {
		js = *(*int32)(unsafe.Add(a, uint32(i)+16))
		el = js
		goto dd
	}
	C = 0
	goto e
de:
	aX = aW
	goto df
dg:
	en = em
	goto dh
di:
	if t == 0 {
		goto dj
	}
	bO = eo
	bP = aX
dk:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	*(*uint16)(unsafe.Add(a, uint32(bO))) = uint16(jt)
	ep = bP + 1
	if uint32(ep) < uint32(aX+t) {
		bO = bO + 2
		bP = ep
		goto dk
	}
	goto c4
dj:
	C = 1
	goto e
c0:
	m.StepsLeft = c - 1
	jv = Fn1106(m, bM, t)
	a = m.M
	c = m.StepsLeft
	if jv != 0 {
		jw = *(*int32)(unsafe.Add(a, uint32(i)+16))
		eq = jw
		goto c1
	}
	C = 0
	goto e
c2:
	jx = *(*int32)(unsafe.Add(a, uint32(i)+12))
	base.MemoryCopy(m, jx+eq<<1, aW, er)
	goto c3
b1:
	es = *(*int32)(unsafe.Add(a, uint32(b)+384))
	aY = *(*int32)(unsafe.Add(a, uint32(b)+380))
	jA = *(*int32)(unsafe.Add(a, uint32(b)+468))
	if jA == 1 {
		goto dl
	}
	if aY == es {
		goto dm
	}
	eu = aY
dn:
	jH = *(*int32)(unsafe.Add(a, uint32(b)+376))
	jI = 44
	*(*uint16)(unsafe.Add(a, uint32(jH+eu<<1))) = uint16(jI)
do:
	jJ = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = jJ + 1
	goto b2
dl:
	if aY == es {
		goto dp
	}
	et = aY
dq:
	jD = *(*int32)(unsafe.Add(a, uint32(b)+376))
	jE = 44
	*(*uint8)(unsafe.Add(a, uint32(et+jD))) = uint8(jE)
	goto do
dp:
	m.StepsLeft = c - 1
	jB = Fn1105(m, B, 1)
	a = m.M
	c = m.StepsLeft
	if jB == 0 {
		goto b
	}
	jC = *(*int32)(unsafe.Add(a, uint32(b)+380))
	et = jC
	goto dq
dm:
	m.StepsLeft = c - 1
	jF = Fn1106(m, B, 1)
	a = m.M
	c = m.StepsLeft
	if jF == 0 {
		goto b
	}
	jG = *(*int32)(unsafe.Add(a, uint32(b)+380))
	eu = jG
	goto dn
bq:
	if ey == aZ {
		goto dr
	}
	ez = aZ
ds:
	jP = *(*int32)(unsafe.Add(a, uint32(b)+376))
	jQ = 10
	*(*uint8)(unsafe.Add(a, uint32(ez+jP))) = uint8(jQ)
	goto bt
dr:
	m.StepsLeft = c - 1
	jN = Fn1105(m, B, 1)
	a = m.M
	c = m.StepsLeft
	if jN == 0 {
		goto s
	}
	jO = *(*int32)(unsafe.Add(a, uint32(b)+380))
	ez = jO
	goto ds
br:
	m.StepsLeft = c - 1
	jR = Fn1106(m, B, 1)
	a = m.M
	c = m.StepsLeft
	if jR == 0 {
		goto s
	}
	jS = *(*int32)(unsafe.Add(a, uint32(b)+380))
	eA = jS
	goto bs
bu:
	jX = *(*int32)(unsafe.Add(a, uint32(b)+384))
	if uint32(jX) < uint32(eB+5) {
		goto dt
	}
	eD = N
du:
	j0 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	*(*int32)(unsafe.Add(a, uint32(eD+j0))) = 175841321
	j1 = *(*int32)(unsafe.Add(a, uint32(b)+380))
	*(*int32)(unsafe.Add(a, uint32(b)+380)) = j1 + 4
	goto bz
dt:
	m.StepsLeft = c - 1
	jY = Fn1105(m, B, 4)
	a = m.M
	c = m.StepsLeft
	if jY != 0 {
		jZ = *(*int32)(unsafe.Add(a, uint32(b)+380))
		eD = jZ
		goto du
	}
	ak = 0
	goto i
bv:
	m.StepsLeft = c - 1
	j3 = Fn1106(m, B, 4)
	a = m.M
	c = m.StepsLeft
	if j3 != 0 {
		j4 = *(*int32)(unsafe.Add(a, uint32(b)+380))
		eE = j4
		goto bw
	}
	ak = 0
	goto i
bx:
	eH = eG
	goto by
E:
	h = b + 364
	e5 = 8393934
	Q = 2
	e6 = b + 368
	ag = *(*int32)(unsafe.Add(a, uint32(h)+16))
	kT = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if kT == 1 {
		goto dv
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(kZ-ag) < uint32(Q) {
		goto dw
	}
	e8 = ag
dx:
	e9 = e8 + Q
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = e9
	if uint32(e9) < uint32(ag) {
		goto dy
	}
	fa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if fa != 0 {
		goto dz
	}
	fb = 2
dA:
	bV = ag<<1 + fb
	bW = e5
dB:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	*(*uint16)(unsafe.Add(a, uint32(bV))) = uint16(k2)
	fc = bW + 1
	if uint32(fc) < 8393936 {
		bV = bV + 2
		bW = fc
		goto dB
	}
dC:
	bX = 1
X:
	if bX == 0 {
		aj = D
		goto g
	}
	fd = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(h)+112)))
	if fd == fe {
		goto dD
	}
	if 1073741823 <= uint32(fd-fe) {
		goto dE
	}
	fh = *(*int32)(unsafe.Add(a, uint32(h)))
	k9 = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if k9 == 1 {
		goto dF
	}
	m.StepsLeft = c - 1
	lb = Fn5138(m, h, fh, 0)
	a = m.M
	c = m.StepsLeft
	R = lb
w:
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = R
	fi = *(*int32)(unsafe.Add(a, uint32(O)))
	bY = b + 152
	*(*int32)(unsafe.Add(a, uint32(O))) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = fi
	if R == 0 {
		fU = D
		fV = O
		fW = fi
		goto D
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1360)))
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(fj)
	if fj != 0 {
		bZ = bY
		b0 = R
		goto Y
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+340))
	fk = *(*int32)(unsafe.Add(a, uint32(ld)))
	if fk == 0 {
		goto dG
	}
	a4 = 0
	m.StepsLeft = c - 1
	lf = m.T0[fk].(func(*base.Module, int32, int32, int32, int32, int32, int32, int32, int32, int32) int32)(m, l0, a4, b+160, 2, e, eJ, d, eK, b+151)
	a = m.M
	c = m.StepsLeft
	if lf == a4 {
		cl = a4
		goto t
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+151)))
	if lg != 1 {
		goto aY
	}
	lh = *(*int32)(unsafe.Add(a, uint32(O)))
	li = *(*int32)(unsafe.Add(a, uint32(b)+160))
	bZ = lh
	b0 = li
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = bZ
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = O
	ah = 0
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ah
	fl = b + 80
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = fl
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = ah
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(b)+100)) = uint8(ah)
	m.StepsLeft = c - 1
	lj = Fn5971(m, fl, l0, b0)
	a = m.M
	c = m.StepsLeft
	if lj == ah {
		ck = ah
		goto Z
	}
	lk = *(*int32)(unsafe.Add(a, uint32(b)+96))
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fm = 0
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if ll == fm {
		a6 = fm
		goto x
	}
	fn = *(*int32)(unsafe.Add(a, uint32(b)+104))
	fo = b + 116
	if fn == fo {
		a6 = 0
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(b)+108)) = 103079215104
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = fo
	fp = 0
	if fn == fp {
		a6 = fp
		goto x
	}
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+140)) = uint8(fq)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = fq
	a6 = 1
x:
	if a5 != 0 {
		goto dH
	}
	fr = 0
dI:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = fr
	if a5 != 0 {
		goto dJ
	}
	fs = 25395944
dK:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = fs
	ft = 0
	lm = base.B2i32(a5 != ft) & a6
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(lm)
	at = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ft
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ln
	if l3 != 0 {
		goto dL
	}
	if l4 != 0 {
		goto dM
	}
	fv = 0
	m.StepsLeft = c - 1
	lr = Fn2979(m, l0, b+480, b+68, b+192, fv, fv)
	a = m.M
	c = m.StepsLeft
	a7 = 2
	au = lr
y:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = au
	if au == 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = eI
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ls
	z = b - -64
	b1 = *(*int32)(unsafe.Add(a, uint32(z)))
	f5 = *(*int64)(unsafe.Add(a, uint32(b1+16)))
	if f5&96 == 0 {
		cc = 0
		goto dO
	}
	if base.B2i32(f5&32 == 0) == 0 {
		goto dP
	}
dQ:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	lu = *(*int32)(unsafe.Add(a, uint32(b1)))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)))
	a8 = *(*int32)(unsafe.Add(a, uint32(lv)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(a8)+792))
	*(*int32)(unsafe.Add(a, uint32(a8)+792)) = lw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = a8
	lx = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = lx
	fx = *(*int32)(unsafe.Add(a, uint32(z)))
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(fx+16))))
	if ly&64 != 0 {
		goto dR
	}
	fE = *(*int32)(unsafe.Add(a, uint32(fx+32)))
	lS = *(*int32)(unsafe.Add(a, uint32(fE)+52))
	if lS != 0 {
		ba = fE
		goto dS
	}
	m.StepsLeft = c - 1
	lT = Fn6760(m, l0, z)
	a = m.M
	c = m.StepsLeft
	if lT == 0 {
		goto z
	}
dT:
	lU = *(*int32)(unsafe.Add(a, uint32(z)))
	lV = *(*int32)(unsafe.Add(a, uint32(lU+32)))
	ba = lV
dS:
	if ba == 0 {
		goto z
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = b2
	if b2 != 0 {
		goto dU
	}
	fF = 0
dV:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fF
	if ca == 0 {
		cb = ba
		goto aa
	}
	lX = *(*int32)(unsafe.Add(a, uint32(ca)+792))
	*(*int32)(unsafe.Add(a, uint32(ca)+792)) = lX - 1
	cb = ba
aa:
	cc = cb
dO:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cr
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = cc
	lY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = lY
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+495)))
	*(*uint8)(unsafe.Add(a, uint32(b)+23)) = uint8(lZ)
	l5 = *(*int32)(unsafe.Add(a, uint32(b)+496))
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l5
	if cc != 0 {
		goto dW
	}
dX:
	av = *(*int32)(unsafe.Add(a, uint32(b)+64))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(av+16))))
	if l7&96 != 0 {
		goto dY
	}
dZ:
	mi = *(*int32)(unsafe.Add(a, uint32(at)))
	fL = b + 8
	*(*int32)(unsafe.Add(a, uint32(at))) = fL
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	fM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = fM
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = mi
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if mj&1 == fM {
		goto A
	}
	fN = *(*int32)(unsafe.Add(a, uint32(n)))
	mk = *(*int32)(unsafe.Add(a, uint32(n)+4))
	fO = *(*int32)(unsafe.Add(a, uint32(fN+mk<<3)))
	ml = *(*int32)(unsafe.Add(a, uint32(fN-16)))
	if fO == ml {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = at
	*(*int32)(unsafe.Add(a, uint32(b)+584)) = fO
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 576
	*(*int32)(unsafe.Add(a, uint32(b)+580)) = fL
	fP = b + 16
	m.StepsLeft = c - 1
	mm = Fn6852(m, l0, b+584, a7, fP)
	a = m.M
	c = m.StepsLeft
	mn = *(*int32)(unsafe.Add(a, uint32(b)+576))
	mo = *(*int32)(unsafe.Add(a, uint32(b)+580))
	*(*int32)(unsafe.Add(a, uint32(mn))) = mo
	cg = 0
	if mm == cg {
		ci = cg
		goto ab
	}
	mp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if mp == 0 {
		goto A
	}
	mq = m.G0
	ax = mq - 16
	m.G0 = ax
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = -1
	m.StepsLeft = c - 1
	mr = Fn6863(m, l0, z, fP, ax+12)
	a = m.M
	c = m.StepsLeft
	if mr == 0 {
		goto d0
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	if fQ == 0 {
		goto d1
	}
	fR = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, fQ, fR)
	a = m.M
	c = m.StepsLeft
	ch = fR
ac:
	m.G0 = ax + 16
	if ch == 0 {
		ci = cg
		goto ab
	}
A:
	ms = *(*int32)(unsafe.Add(a, uint32(n)))
	m6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+64)))
	*(*int64)(unsafe.Add(a, uint32(ms-16))) = m6 | -498216206336
	ci = 1
ab:
	mt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mu = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(mt))) = mu
	fS = ci
d2:
	mv = *(*int32)(unsafe.Add(a, uint32(b)+28))
	mw = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(mv))) = mw
	mx = *(*int32)(unsafe.Add(a, uint32(b)+40))
	my = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(mx))) = my
	cj = fS
d3:
	mz = *(*int32)(unsafe.Add(a, uint32(b)+56))
	mA = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(mz))) = mA
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if mB != 1 {
		ck = cj
		goto Z
	}
	mC = *(*int32)(unsafe.Add(a, uint32(b)+68))
	m.StepsLeft = c - 1
	Fn1062(m, mC)
	a = m.M
	c = m.StepsLeft
	ck = cj
Z:
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+140)))
	if mD == 0 {
		goto ad
	}
	fT = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if fT == b+116 {
		goto ad
	}
	m.StepsLeft = c - 1
	Fn1062(m, fT)
	a = m.M
	c = m.StepsLeft
ad:
	mE = *(*int32)(unsafe.Add(a, uint32(b)+80))
	mF = *(*int32)(unsafe.Add(a, uint32(b)+84))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mF
	cl = ck
	goto t
G:
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	if kz&16 != 0 {
		y = a1
		goto ae
	}
	kA = *(*int32)(unsafe.Add(a, uint32(b)+364))
	m.StepsLeft = c - 1
	eS = Fn5955(m, a1, kA)
	a = m.M
	c = m.StepsLeft
	if eS != 0 {
		y = eS
		goto ae
	}
	aj = D
	goto g
bA:
	*(*int32)(unsafe.Add(a, uint32(eN))) = eM
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = 0
	bb = ay
	goto F
bB:
	a0 = base.I32_wrap_i64(bb)
	goto bF
d4:
	kw = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+uint32(_consts[5])))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+1300))
	x = ky
	goto c
d5:
	ku = *(*int32)(unsafe.Add(a, uint32(g)))
	kv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kv
	x = 0
	goto c
bC:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = co
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 52
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ke
	m.StepsLeft = c - 1
	kf = Fn6869(m, l0, 3, g+8)
	a = m.M
	c = m.StepsLeft
	if kf == 0 {
		goto d5
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(g)+8))
	kg = *(*int32)(unsafe.Add(a, uint32(g)))
	kh = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(kg))) = kh
	H = m5
	goto bD
d6:
	if uint64(H) <= 18446743528248705023 {
		goto d7
	}
	if T <= -493921239041 {
		goto d8
	}
	if T != -493921239040 {
		goto d9
	}
	*(*uint32)(unsafe.Add(a, uint32(g)+8)) = uint32(H)
	*(*int32)(unsafe.Add(a, uint32(g))) = l0 + 32
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = kn
	m.StepsLeft = c - 1
	ko = Fn5390(m, l0, g+8, 10)
	a = m.M
	c = m.StepsLeft
	kp = *(*int32)(unsafe.Add(a, uint32(g)))
	kq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kq
	x = ko
	goto c
bE:
	if T != -489626271744 {
		goto d6
	}
	x = base.I32_wrap_i64(H)
	goto c
d7:
	m.StepsLeft = c - 1
	kj = Fn1790(m, l0, base.F64_reinterpret_i64(H), 10)
	a = m.M
	c = m.StepsLeft
	x = kj
	goto c
af:
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+uint32(_consts[5])))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+2112))
	x = kt
	goto c
d8:
	if T == -532575944704 {
		goto d4
	}
	if T != -515396075520 {
		goto af
	}
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	kl = *(*int32)(unsafe.Add(a, uint32(kk)+uint32(_consts[5])))
	if base.I32_wrap_i64(H) != 0 {
		goto ea
	}
	eQ = 544
eb:
	km = *(*int32)(unsafe.Add(a, uint32(kl+eQ)))
	x = km
	goto c
ea:
	eQ = 1876
	goto eb
d9:
	if T != -485331304448 {
		goto af
	}
	eR = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, eR)
	a = m.M
	c = m.StepsLeft
	x = eR
	goto c
ae:
	j = b + 364
	bR = b + 368
	kB = *(*int32)(unsafe.Add(a, uint32(j)+104))
	if kB != 1 {
		goto ag
	}
	eT = *(*int32)(unsafe.Add(a, uint32(y)))
	if eT&1024 != 0 {
		goto ec
	}
	m.StepsLeft = c - 1
	kI = Fn5134(m, j)
	a = m.M
	c = m.StepsLeft
	if kI != 0 {
		goto ag
	}
	E = 0
f:
	if E != 0 {
		goto E
	}
	aj = D
	goto g
ag:
	kJ = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eX = *(*int32)(unsafe.Add(a, uint32(y)))
	if eX&64 != 0 {
		goto ed
	}
	a2 = kJ
ee:
	P = *(*int32)(unsafe.Add(a, uint32(j)+16))
	u = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if eX&1024 != 0 {
		goto ef
	}
	kO = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(kO) < uint32(u+P) {
		goto eg
	}
	e3 = P
eh:
	e4 = u << 1
	if e4 != 0 {
		goto ei
	}
ej:
	kS = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = kS + u
ek:
	E = 1
	goto f
ec:
	kC = *(*int32)(unsafe.Add(a, uint32(y)+8))
	kD = *(*int32)(unsafe.Add(a, uint32(j)+20))
	eU = *(*int32)(unsafe.Add(a, uint32(j)+16))
	ar = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if uint32(kD) < uint32(eU+ar) {
		goto el
	}
	eV = eU
em:
	if ar != 0 {
		goto en
	}
eo:
	kH = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = kH + ar
	E = 1
	goto f
el:
	m.StepsLeft = c - 1
	kE = Fn1105(m, bR, ar)
	a = m.M
	c = m.StepsLeft
	if kE != 0 {
		kF = *(*int32)(unsafe.Add(a, uint32(j)+16))
		eV = kF
		goto em
	}
	E = 0
	goto f
en:
	kG = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eT&64 != 0 {
		goto ep
	}
	eW = kC
eq:
	base.MemoryCopy(m, kG+eV, eW, ar)
	goto eo
ep:
	eW = y + 8
	goto eq
ed:
	a2 = y + 8
	goto ee
er:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ef:
	kK = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(kK-P) < uint32(u) {
		goto es
	}
	eY = P
et:
	bS = eY + u
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bS
	if uint32(bS) < uint32(P) {
		goto er
	}
	if a2 != 0 {
		goto eu
	}
	a3 = 1
ev:
	eZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eZ != 0 {
		goto ew
	}
	e0 = 2
ex:
	e1 = P<<1 + e0
	if uint32(u) <= 15 {
		goto ey
	}
	m.StepsLeft = c - 1
	Fn315(m, a3, u, e1, bS-P)
	a = m.M
	c = m.StepsLeft
	E = 1
	goto f
es:
	m.StepsLeft = c - 1
	kL = Fn1106(m, bR, u)
	a = m.M
	c = m.StepsLeft
	if kL != 0 {
		kM = *(*int32)(unsafe.Add(a, uint32(j)+16))
		eY = kM
		goto et
	}
	E = 0
	goto f
eu:
	a3 = a2
	goto ev
ew:
	e0 = eZ
	goto ex
ey:
	if u == 0 {
		goto ez
	}
	bT = e1
	bU = a3
eA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	*(*uint16)(unsafe.Add(a, uint32(bT))) = uint16(kN)
	e2 = bU + 1
	if uint32(e2) < uint32(a3+u) {
		bT = bT + 2
		bU = e2
		goto eA
	}
	goto ek
ez:
	E = 1
	goto f
eg:
	m.StepsLeft = c - 1
	kP = Fn1106(m, bR, u)
	a = m.M
	c = m.StepsLeft
	if kP != 0 {
		kQ = *(*int32)(unsafe.Add(a, uint32(j)+16))
		e3 = kQ
		goto eh
	}
	E = 0
	goto f
ei:
	kR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	base.MemoryCopy(m, kR+e3<<1, a2, e4)
	goto ej
dy:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	kU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(kU) < uint32(Q+ag) {
		goto eB
	}
	e7 = ag
eC:
	kX = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryCopy(m, kX+e7, e5, Q)
	kY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = kY + Q
	goto dC
eB:
	m.StepsLeft = c - 1
	kV = Fn1105(m, e6, Q)
	a = m.M
	c = m.StepsLeft
	if kV != 0 {
		kW = *(*int32)(unsafe.Add(a, uint32(h)+16))
		e7 = kW
		goto eC
	}
	bX = 0
	goto X
dw:
	m.StepsLeft = c - 1
	k0 = Fn1106(m, e6, Q)
	a = m.M
	c = m.StepsLeft
	if k0 != 0 {
		k1 = *(*int32)(unsafe.Add(a, uint32(h)+16))
		e8 = k1
		goto dx
	}
	bX = 0
	goto X
dz:
	fb = fa
	goto dA
dD:
	k3 = *(*int32)(unsafe.Add(a, uint32(h)))
	k4 = *(*int32)(unsafe.Add(a, uint32(k3)+112))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[5])))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)+448))
	R = k6
	goto w
dE:
	as = *(*int32)(unsafe.Add(a, uint32(h)))
	k7 = *(*int32)(unsafe.Add(a, uint32(as)+160))
	ff = 1
	*(*int32)(unsafe.Add(a, uint32(as)+160)) = k7 + ff
	fg = 0
	m.StepsLeft = c - 1
	Fn1069(m, as, 129, fg)
	a = m.M
	c = m.StepsLeft
	k8 = *(*int32)(unsafe.Add(a, uint32(as)+160))
	*(*int32)(unsafe.Add(a, uint32(as)+160)) = k8 - ff
	R = fg
	goto w
dF:
	m.StepsLeft = c - 1
	la = Fn5137(m, h, fh, 0)
	a = m.M
	c = m.StepsLeft
	R = la
	goto w
dG:
	le = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+151)) = uint8(le)
	bZ = bY
	b0 = R
	goto Y
dH:
	fr = lk
	goto dI
dJ:
	fs = a5
	goto dK
dL:
	if l4 == 0 {
		m.StepsLeft = c - 1
		lp = Fn2979(m, l0, b+480, b+68, b+192, 0, 1)
		a = m.M
		c = m.StepsLeft
		a7 = 65
		au = lp
		goto y
	}
	fu = 1
	m.StepsLeft = c - 1
	lo = Fn2979(m, l0, b+480, b+68, b+192, fu, fu)
	a = m.M
	c = m.StepsLeft
	a7 = 67
	au = lo
	goto y
dM:
	m.StepsLeft = c - 1
	lq = Fn2979(m, l0, b+480, b+68, b+192, 1, 0)
	a = m.M
	c = m.StepsLeft
	a7 = 66
	au = lq
	goto y
dN:
	cj = 0
	goto d3
z:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
dP:
	fw = *(*int32)(unsafe.Add(a, uint32(b1+32)))
	lt = *(*int32)(unsafe.Add(a, uint32(fw)+52))
	if lt != 0 {
		cb = fw
		goto aa
	}
	goto dQ
dR:
	lz = m.G0
	o = lz - 48
	m.G0 = o
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	lA = *(*int32)(unsafe.Add(a, uint32(z)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)))
	a9 = *(*int32)(unsafe.Add(a, uint32(lC)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(a9)+792))
	*(*int32)(unsafe.Add(a, uint32(a9)+792)) = lD + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = a9
	lE = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = lE
	fy = *(*int32)(unsafe.Add(a, uint32(z)))
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(fy+16))))
	if lF&8 != 0 {
		goto eD
	}
eE:
	lG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o + 12
	b6 = lG
	b7 = l0 + 24
	b8 = 0
ah:
	*(*int32)(unsafe.Add(a, uint32(b7))) = b6
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = b3
	if b3 != 0 {
		goto eF
	}
	fD = 0
eG:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = fD
	if b9 != 0 {
		goto eH
	}
eI:
	m.G0 = o + 48
	if b8 != 0 {
		goto dT
	}
	goto z
eJ:
	*(*int32)(unsafe.Add(a, _consts[6])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	fz = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = fz
	b4 = base.I32_wrap_i64(f6)
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = b4
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = o + 12
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = fA
	if b4 == 0 {
		goto eL
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = c - 1
	Fn5688(m, o+32, lH, b4)
	a = m.M
	c = m.StepsLeft
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(o)+40)))
	if lI == 0 {
		goto eJ
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = f7
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	lJ = *(*int32)(unsafe.Add(a, uint32(fB)+376))
	lK = *(*int32)(unsafe.Add(a, uint32(fB)+372))
	*(*int64)(unsafe.Add(a, uint32(o))) = f7
	m.StepsLeft = c - 1
	fC = Fn3242(m, lJ, l0, lK+8, o, z)
	a = m.M
	c = m.StepsLeft
	if fC == 0 {
		goto ai
	}
	lL = *(*int32)(unsafe.Add(a, uint32(z)))
	b5 = *(*int32)(unsafe.Add(a, uint32(lL+32)))
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+41)))
	if lM&236 != 0 {
		goto ai
	}
	lN = *(*int32)(unsafe.Add(a, uint32(b5)+44))
	*(*int32)(unsafe.Add(a, uint32(b5)+44)) = lN | 16384
ai:
	lO = *(*int32)(unsafe.Add(a, uint32(o)+12))
	lP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	b6 = lP
	b7 = lO
	b8 = fC
	goto ah
eD:
	f6 = *(*int64)(unsafe.Add(a, uint32(fy+48)))
	if f6&-4294967296 == -489626271744 {
		goto eK
	}
	goto eE
eL:
	b6 = fA
	b7 = fz
	b8 = 0
	goto ah
eF:
	lQ = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	fD = lQ
	goto eG
eH:
	lR = *(*int32)(unsafe.Add(a, uint32(b9)+792))
	*(*int32)(unsafe.Add(a, uint32(b9)+792)) = lR - 1
	goto eI
dU:
	lW = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	fF = lW
	goto dV
dW:
	fG = 0
	m.StepsLeft = c - 1
	l6 = Fn6450(m, l0, b+36, b+23, b+48, al, al)
	a = m.M
	c = m.StepsLeft
	if l6 == fG {
		fS = fG
		goto d2
	}
	goto dX
dY:
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+72))
	ma = *(*int32)(unsafe.Add(a, uint32(l9+56)))
	f8 = int64(*(*uint32)(unsafe.Add(a, uint32(ma)+836)))
	if f8 == 0 {
		goto eM
	}
	f9 = f8 | -498216206336
eN:
	*(*int64)(unsafe.Add(a, uint32(b)+576)) = f9
	aw = 1
	cp = *(*int64)(unsafe.Add(a, uint32(b+576)))
	*(*int64)(unsafe.Add(a, uint32(av+24))) = cp
	if uint64(cp) < 18446743571198377984 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cp)&-1048576)))
	if l == 0 {
		goto h
	}
	fH = *(*int32)(unsafe.Add(a, uint32(l)+188))
	if fH != av {
		goto B
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if uint32(aw) < uint32(ai) {
		goto eO
	}
	mc = *(*int32)(unsafe.Add(a, uint32(l)+196))
	fJ = mc + ai
	if uint32(fJ) < uint32(aw) {
		goto B
	}
	cd = 2
	ce = fJ
eP:
	if uint32(aw) < uint32(ai) {
		goto eQ
	}
	cf = ai
eR:
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = cf
	if uint32(cd) < uint32(ce) {
		goto eS
	}
	fK = cd
eT:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = fK - cf
eU:
	goto dZ
eM:
	f9 = -532575944704
	goto eN
eV:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto eU
B:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if md != 1 {
		goto h
	}
	me = *(*int32)(unsafe.Add(a, uint32(av&-1048576)))
	if me != 0 {
		goto h
	}
	if fH != 0 {
		goto eW
	}
eX:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = aw
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = av
	mg = *(*int32)(unsafe.Add(a, uint32(l)+172))
	mh = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(mg) < uint32(mh) {
		goto h
	}
	m.StepsLeft = c - 1
	Fn3388(m, l, 21)
	a = m.M
	c = m.StepsLeft
	goto h
eO:
	fI = 2
	if uint32(fI) < uint32(ai) {
		goto B
	}
	mb = *(*int32)(unsafe.Add(a, uint32(l)+196))
	cd = fI
	ce = mb + ai
	goto eP
eQ:
	cf = aw
	goto eR
eS:
	fK = ce
	goto eT
eW:
	m.StepsLeft = c - 1
	mf = Fn1126(m, l+160, l+188)
	a = m.M
	c = m.StepsLeft
	if mf == 0 {
		goto eV
	}
	goto eX
d0:
	ch = 0
	goto ac
d1:
	ch = 1
	goto ac
aW:
	m.StepsLeft = c - 1
	Fn1062(m, fX)
	a = m.M
	c = m.StepsLeft
	goto aX
aj:
	m.StepsLeft = c - 1
	Fn1062(m, f1)
	a = m.M
	c = m.StepsLeft
	goto m
aV:
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if f0 == bl {
		goto m
	}
	f1 = f0
	goto aj
aU:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+376))
	if fZ != bl {
		f1 = fZ
		goto aj
	}
	goto m
	goto m
}
