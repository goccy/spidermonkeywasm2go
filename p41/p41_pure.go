//go:build !arm64 && !amd64

package p41

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p40"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bJ, fK, c, cR, ae, cS, fL, fM, fN, fO, fP, cT, fQ, aN, cU, cV int32
	var fR, fS, fT, fU, fV, bK, fW, cW, cX, af, aO, aP, aQ, aR, fX, d int32
	var aS, fY, fZ, f0, cY, f1, cZ, f2, f3, f4, c0, f5, c1, c2, c3, h int32
	var c4, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi, gj, gk int32
	var gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy, gz, gA, gB int32
	var gC, gD, c5, c6, N, o, i, p, e, f, j, J, ag, c7, gE, gF int32
	var gG, gH, gI, c8, gJ, aT, bL, c9, gK, gL, gM, gN, gO, bM, gP, bN int32
	var q, da, gQ, aU, db, gR, gS, gT, gU, gV, dc, gW, gX, gY, ah, bO int32
	var gZ, g0, g1, g2, g3, dd, aV, de, g4, df, g5, dg, B, O, bP, g6 int32
	var dh, aW, g7, bQ, di, dj, aX, bR, dk, bS, dl, dm, dn, bT, g8, do int32
	var dp, dq, P, dr, ai, ds, g9, ha, hb, hc, hd, dt, he, aY, bU, du int32
	var hf, hg, hh, hi, hj, bV, hk, bW, bX, aZ, dv, hl, hm, hn, ho, hp int32
	var dw, hq, hr, hs, aj, bY, ht, hu, hv, hw, hx, dx, a0, dy, hy, dz int32
	var hz, dA, C, Q, bZ, hA, dB, a1, hB, b0, dC, dD, a2, b1, dE, b2 int32
	var dF, dG, dH, b3, hC, dI, dJ, dK, hD, a3, dL, a4, dM, hE, hF, hG int32
	var hH, hI, hJ, a5, dN, hK, dO, hL, ak, dP, hM, hN, hO, hP, hQ, b4 int32
	var dQ, hR, dR, dS, dT, hS, a6, dU, a7, dV, hT, hU, hV, hW, hX, hY int32
	var dW, a8, hZ, dX, h0, h1, b5, b6, h2, b7, h3, b8, al, dY, h4, h5 int32
	var h6, h7, h8, b9, h9, ia, dZ, d0, ib, d1, d2, d3, ca, cb, cc, am int32
	var R, a9, d4, ic, id, d5, ie, d6, ba, ig, ih, ii, ij, cd, Y, ce int32
	var ik, d7, il, d8, bb, Z, aa, an, cf, d9, im, bc, in, cg, io, ea int32
	var ch, ci, cj, eb, ec, ed, ck, ee, cl, S, K, ao, ip, ef, iq, eg int32
	var T, ab, eh, ap, ei, ir, is, it, iu, iv, ej, iw, bd, cm, ek, ix int32
	var iy, iz, iA, iB, cn, iC, co, be, bf, el, iD, iE, iF, iG, iH, em int32
	var iI, aq, en, iJ, iK, iL, iM, cp, iN, bg, iO, eo, iP, ep, ac, ar int32
	var iQ, bh, iR, eq, iS, er, L, r, D, E, U, k, I, es, as, et int32
	var iT, iU, iV, iW, iX, eu, iY, bi, cq, ev, iZ, i0, i1, i2, i3, cr int32
	var i4, cs, at, bj, ew, i5, i6, i7, i8, i9, bk, ja, jb, jc, ex, bl int32
	var au, ey, bm, jd, bn, ez, je, eA, eB, eC, jf, av, eD, bo, bp, eE int32
	var aw, eF, ct, eG, eH, bq, eI, jg, cu, eJ, cv, cw, cx, cy, cz, cA int32
	var ax, eK, jh, ji, jj, jk, F, ay, eL, br, bs, eM, az, eN, cB, eO int32
	var eP, cC, cD, G, H, jl, eQ, aA, eR, jm, jn, jo, jp, jq, eS, jr int32
	var bt, eT, eU, js, jt, ju, jv, jw, cE, jx, eV, cF, bu, eW, jy, jz int32
	var jA, jB, jC, eX, jD, aB, eY, jE, jF, jG, jH, jI, V, aC, eZ, aD int32
	var e0, jJ, jK, jL, jM, jN, e1, jO, bv, e2, e3, jP, jQ, jR, jS, jT int32
	var cG, jU, e4, cH, bw, e5, jV, jW, jX, jY, jZ, e6, j0, j1, j2, e7 int32
	var bx, aE, e8, by, j3, bz, e9, bA, fa, j4, cI, fb, aF, fc, j5, j6 int32
	var j7, j8, j9, ka, kb, fd, ad, cJ, kc, fe, ff, kd, ke, kf, kg, kh int32
	var fg, cK, cL, ki, kj, s, y, t, z, u, v, w, fh, aG, W, g int32
	var x, A, kk, fi, fj, X, fk, cM, aH, fl, kl, km, kn, ko, kp, fm int32
	var kq, bB, fn, fo, kr, ks, kt, ku, kv, cN, kw, fp, fq, bC, fr, kx int32
	var ky, kz, kA, kB, fs, kC, kD, ft, kE, aI, fu, kF, kG, kH, kI, fv int32
	var kJ, fw, fx, bD, kK, cO, fy, bE, bF, bG, kL, kM, fz, fA, fB, kN int32
	var bH, kO, cP, kP, fC, cQ, bI, fD, kQ, fE, fF, kR, fG, fH, fI, kS int32
	var l, n, kT, aJ, aK, aL, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3 int32
	var k4, fJ int32
	var aM, k5, k6, k7, k8 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = g7, hB, hP, h7, id, ik, in, ip, iM, iO, iR, jk, jH, kg, kI, kO
	bJ = 0
	fK = m.G0
	c = fK - 496
	m.G0 = c
	cR = 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ae == bJ {
		aN = cR
		goto k
	}
	cS = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if cS == fL {
		goto O
	}
	fP = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = fP
P:
	if cT != -1 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aN = cR
k:
	if l1 == 0 {
		goto R
	}
	cV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	if cV == fR {
		goto S
	}
	fV = *(*int32)(unsafe.Add(a, uint32(cV)))
	bK = fV
T:
	fW = base.B2i32(bK == -1)
	if aN^fW == 0 {
		goto l
	}
	if bK == -1 {
		goto U
	}
	cW = l1
V:
	cX = cW
W:
	af = 0
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = af
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = af
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aM
	aO = c + 72
	aP = c + 56
	aQ = c + 40
	aR = c + 24
	fX = m.G0
	d = fX - 32
	m.G0 = d
	aS = *(*int32)(unsafe.Add(a, uint32(l3)))
	if l2 != 0 {
		goto X
	}
	f2 = 25946672
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = f2
	f3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[0]))))
	if f3 != -1 {
		goto Y
	}
Z:
	f4 = *(*int32)(unsafe.Add(a, _consts[1]))
	c0 = f4 - 1
	f5 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	c1 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if uint32((f5-c1)>>2) <= uint32(c0) {
		goto i
	}
	c2 = c1
	c3 = c0
aa:
	h = *(*int32)(unsafe.Add(a, uint32(c2+c3<<2)))
	if h == 0 {
		goto i
	}
	c4 = d + 12
	f6 = *(*int32)(unsafe.Add(a, uint32(h)))
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)+44))
	m.StepsLeft = b - 1
	m.T0[f7].(func(*base.Module, int32, int32))(m, c4, h)
	a = m.M
	b = m.StepsLeft
	f8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(c+92))) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(h)))
	ga = *(*int32)(unsafe.Add(a, uint32(f9)+32))
	m.StepsLeft = b - 1
	m.T0[ga].(func(*base.Module, int32, int32))(m, c4, h)
	a = m.M
	b = m.StepsLeft
	gb = int32(*(*int8)(unsafe.Add(a, uint32(aR)+11)))
	if gb < 0 {
		goto ab
	}
ac:
	gd = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aR)+8)) = gd
	k5 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(aR))) = k5
	ge = *(*int32)(unsafe.Add(a, uint32(h)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)+28))
	m.StepsLeft = b - 1
	m.T0[gf].(func(*base.Module, int32, int32))(m, d+12, h)
	a = m.M
	b = m.StepsLeft
	gg = int32(*(*int8)(unsafe.Add(a, uint32(aQ)+11)))
	if gg < 0 {
		goto ad
	}
ae:
	gi = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = gi
	k6 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = k6
	gj = *(*int32)(unsafe.Add(a, uint32(h)))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	m.StepsLeft = b - 1
	gl = m.T0[gk].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+88))) = gl
	gm = *(*int32)(unsafe.Add(a, uint32(h)))
	gn = *(*int32)(unsafe.Add(a, uint32(gm)+16))
	m.StepsLeft = b - 1
	gp = m.T0[gn].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+84))) = gp
	gq = *(*int32)(unsafe.Add(a, uint32(h)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq)+20))
	m.StepsLeft = b - 1
	m.T0[gr].(func(*base.Module, int32, int32))(m, d+12, h)
	a = m.M
	b = m.StepsLeft
	gs = int32(*(*int8)(unsafe.Add(a, uint32(aO)+11)))
	if gs < 0 {
		goto af
	}
ag:
	gu = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = gu
	k7 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(aO))) = k7
	gv = *(*int32)(unsafe.Add(a, uint32(h)))
	gw = *(*int32)(unsafe.Add(a, uint32(gv)+24))
	m.StepsLeft = b - 1
	m.T0[gw].(func(*base.Module, int32, int32))(m, d+12, h)
	a = m.M
	b = m.StepsLeft
	gx = int32(*(*int8)(unsafe.Add(a, uint32(aP)+11)))
	if gx < 0 {
		goto ah
	}
ai:
	gz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = gz
	k8 = *(*int64)(unsafe.Add(a, uint32(d)+12))
	*(*int64)(unsafe.Add(a, uint32(aP))) = k8
	gA = *(*int32)(unsafe.Add(a, uint32(h)))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+36))
	m.StepsLeft = b - 1
	gC = m.T0[gB].(func(*base.Module, int32) int32)(m, h)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c+4))) = gC
	m.G0 = d + 32
	gD = *(*int32)(unsafe.Add(a, uint32(l8)))
	*(*int32)(unsafe.Add(a, uint32(l9))) = gD
	c5 = l4 & 512
	c6 = c + 96
	N = cX
	o = c + 496
	i = c6
	p = l10
	e = c6
	f = 187
	j = bJ
	J = bJ
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ag == 0 {
		aT = 1
		goto m
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	gE = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if c7 == gE {
		goto ak
	}
	gI = *(*int32)(unsafe.Add(a, uint32(c7)))
	c8 = gI
al:
	if c8 != -1 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aT = 1
m:
	if N == 0 {
		goto an
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(N)+12))
	gK = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if c9 == gK {
		goto ao
	}
	gO = *(*int32)(unsafe.Add(a, uint32(c9)))
	bM = gO
ap:
	gP = base.B2i32(bM == -1)
	if bM == -1 {
		goto aq
	}
	bN = N
ar:
	if gP == aT {
		aG = bN
		W = i
		g = e
		x = f
		A = j
		goto d
	}
	q = bN
as:
	da = c + 92 + J
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	switch gQ {
	case 0:
		goto at
	case 1:
		goto au
	case 2:
		goto av
	case 3:
		goto aw
	case 4:
		goto ax
	default:
		s = q
		y = o
		t = i
		z = p
		u = e
		v = f
		w = j
	}
b:
	fh = J + 1
	if fh != 4 {
		N = s
		o = y
		i = t
		p = z
		e = u
		f = v
		j = w
		J = fh
		goto aj
	}
	aG = s
	W = t
	g = u
	x = v
	A = w
d:
	if A == 0 {
		goto n
	}
	kk = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fi = int32(*(*int8)(unsafe.Add(a, uint32(A)+11)))
	if fi < 0 {
		goto ay
	}
	fj = fi
az:
	if uint32(fj) < 2 {
		goto n
	}
	X = aG
	fk = 1
	cM = 4
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aH == 0 {
		bB = 1
		goto o
	}
	fl = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	kl = *(*int32)(unsafe.Add(a, uint32(aH)+16))
	if fl == kl {
		goto aB
	}
	kp = *(*int32)(unsafe.Add(a, uint32(fl)))
	fm = kp
aC:
	if fm != -1 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bB = 1
o:
	if X == 0 {
		goto aE
	}
	fo = *(*int32)(unsafe.Add(a, uint32(X)+12))
	kr = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if fo == kr {
		goto aF
	}
	kv = *(*int32)(unsafe.Add(a, uint32(fo)))
	cN = kv
aG:
	kw = base.B2i32(cN == -1)
	if bB == kw {
		l = g
		n = x
		goto a
	}
	if cN == -1 {
		goto aH
	}
	fp = X
aI:
	fq = fp
aJ:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	fr = *(*int32)(unsafe.Add(a, uint32(bC)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(bC)+16))
	if fr == kx {
		goto aK
	}
	kB = *(*int32)(unsafe.Add(a, uint32(fr)))
	fs = kB
aL:
	kC = *(*int32)(unsafe.Add(a, uint32(A)))
	kD = int32(*(*int8)(unsafe.Add(a, uint32(A)+11)))
	if kD < 0 {
		goto aM
	}
	ft = A
aN:
	kE = *(*int32)(unsafe.Add(a, uint32(ft+cM)))
	if fs != kE {
		l = g
		n = x
		goto a
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l0)))
	fu = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	kF = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if fu == kF {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(aI)+12)) = fu + 4
aP:
	fv = fk + 1
	kJ = *(*int32)(unsafe.Add(a, uint32(A)+4))
	fw = int32(*(*int8)(unsafe.Add(a, uint32(A)+11)))
	if fw < 0 {
		goto aQ
	}
	fx = fw
aR:
	if uint32(fv) < uint32(fx) {
		X = fq
		fk = fv
		cM = cM + 4
		goto aA
	}
n:
	bD = 1
	if base.B2i32(W == g)|base.B2i32(W-g < 5) != 0 {
		aJ = bD
		aK = g
		aL = x
		goto e
	}
	kK = *(*int32)(unsafe.Add(a, uint32(c)+76))
	cO = int32(*(*int8)(unsafe.Add(a, uint32(c)+83)))
	if cO < 0 {
		goto aS
	}
	fy = cO
aT:
	if fy == 0 {
		aJ = bD
		aK = g
		aL = x
		goto e
	}
	bE = W - 4
	if uint32(g) < uint32(bE) {
		goto aU
	}
	kR = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if cO < 0 {
		goto aV
	}
	fG = c + 72
aW:
	fH = fG
aX:
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	if 125 < uint32((fI-1)&255) {
		aJ = bD
		aK = g
		aL = x
		goto e
	}
	kS = *(*int32)(unsafe.Add(a, uint32(bE)))
	if uint32(kS-1) < uint32(fI) {
		aJ = bD
		aK = g
		aL = x
		goto e
	}
	l = g
	n = x
a:
	kT = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = kT | 4
	aJ = 0
	aK = l
	aL = n
e:
	kU = int32(*(*int8)(unsafe.Add(a, uint32(c)+19)))
	if kU < 0 {
		goto aY
	}
aZ:
	kW = int32(*(*int8)(unsafe.Add(a, uint32(c)+35)))
	if kW < 0 {
		goto a0
	}
a1:
	kY = int32(*(*int8)(unsafe.Add(a, uint32(c)+51)))
	if kY < 0 {
		goto a2
	}
a3:
	k0 = int32(*(*int8)(unsafe.Add(a, uint32(c)+67)))
	if k0 < 0 {
		goto a4
	}
a5:
	k2 = int32(*(*int8)(unsafe.Add(a, uint32(c)+83)))
	if k2 < 0 {
		goto a6
	}
a7:
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32))(m, aK)
	a = m.M
	b = m.StepsLeft
	fJ = aJ
a8:
	m.G0 = c + 496
	m.StepsLeft = b
	return fJ
O:
	fM = *(*int32)(unsafe.Add(a, uint32(ae)))
	fN = *(*int32)(unsafe.Add(a, uint32(fM)+36))
	m.StepsLeft = b - 1
	fO = m.T0[fN].(func(*base.Module, int32) int32)(m, ae)
	a = m.M
	b = m.StepsLeft
	cT = fO
	goto P
Q:
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = base.B2i32(fQ == 0)
	goto k
l:
	k4 = *(*int32)(unsafe.Add(a, uint32(l5)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = k4 | 4
	fJ = 0
	goto a8
R:
	cU = 0
	if aN == cU {
		cX = cU
		goto W
	}
	goto l
S:
	fS = *(*int32)(unsafe.Add(a, uint32(l1)))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+36))
	m.StepsLeft = b - 1
	fU = m.T0[fT].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	bK = fU
	goto T
U:
	cW = 0
	goto V
i:
	m.StepsLeft = b - 1
	Fn624(m, 8518371, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	fY = 25946680
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fY
	fZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	if fZ != -1 {
		goto a9
	}
ba:
	f0 = *(*int32)(unsafe.Add(a, _consts[3]))
	cY = f0 - 1
	f1 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	cZ = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if uint32((f1-cZ)>>2) <= uint32(cY) {
		goto i
	}
	c2 = cZ
	c3 = cY
	goto aa
a9:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946680, d+28, 186)
	a = m.M
	b = m.StepsLeft
	goto ba
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 12
	m.StepsLeft = b - 1
	Fn605(m, 25946672, d+28, 186)
	a = m.M
	b = m.StepsLeft
	goto Z
ab:
	gc = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.StepsLeft = b - 1
	Fn1062(m, gc)
	a = m.M
	b = m.StepsLeft
	goto ac
ad:
	gh = *(*int32)(unsafe.Add(a, uint32(aQ)))
	m.StepsLeft = b - 1
	Fn1062(m, gh)
	a = m.M
	b = m.StepsLeft
	goto ae
af:
	gt = *(*int32)(unsafe.Add(a, uint32(aO)))
	m.StepsLeft = b - 1
	Fn1062(m, gt)
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	gy = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.StepsLeft = b - 1
	Fn1062(m, gy)
	a = m.M
	b = m.StepsLeft
	goto ai
c:
	m.StepsLeft = b - 1
	Fn624(m, 8518526, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	gF = *(*int32)(unsafe.Add(a, uint32(ag)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+36))
	m.StepsLeft = b - 1
	gH = m.T0[gG].(func(*base.Module, int32) int32)(m, ag)
	a = m.M
	b = m.StepsLeft
	c8 = gH
	goto al
am:
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	aT = base.B2i32(gJ == 0)
	goto m
an:
	bL = 0
	if aT == bL {
		q = bL
		goto as
	}
	aG = bL
	W = i
	g = e
	x = f
	A = j
	goto d
ao:
	gL = *(*int32)(unsafe.Add(a, uint32(N)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+36))
	m.StepsLeft = b - 1
	gN = m.T0[gM].(func(*base.Module, int32) int32)(m, N)
	a = m.M
	b = m.StepsLeft
	bM = gN
	goto ap
aq:
	bN = 0
	goto ar
ax:
	L = q
	r = o
	D = i
	E = p
	U = 0
	k = e
	I = f
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)))
	if as == 0 {
		bi = es
		goto q
	}
	et = *(*int32)(unsafe.Add(a, uint32(as)+12))
	iT = *(*int32)(unsafe.Add(a, uint32(as)+16))
	if et == iT {
		goto bb
	}
	iX = *(*int32)(unsafe.Add(a, uint32(et)))
	eu = iX
bc:
	if eu != -1 {
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bi = es
q:
	if L == 0 {
		goto be
	}
	ev = *(*int32)(unsafe.Add(a, uint32(L)+12))
	iZ = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if ev == iZ {
		goto bf
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ev)))
	cr = i3
bg:
	i4 = base.B2i32(cr == -1)
	if cr == -1 {
		goto bh
	}
	cs = L
bi:
	if bi == i4 {
		F = cs
		goto f
	}
	at = cs
bj:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ew = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	i5 = *(*int32)(unsafe.Add(a, uint32(bj)+16))
	if ew == i5 {
		goto bk
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ew)))
	bk = i9
bl:
	ja = *(*int32)(unsafe.Add(a, uint32(l7)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)+12))
	m.StepsLeft = b - 1
	jc = m.T0[jb].(func(*base.Module, int32, int32, int32) int32)(m, l7, 64, bk)
	a = m.M
	b = m.StepsLeft
	if jc != 0 {
		goto bm
	}
	je = *(*int32)(unsafe.Add(a, uint32(c)+76))
	eA = int32(*(*int8)(unsafe.Add(a, uint32(c)+83)))
	if eA < 0 {
		goto bn
	}
	eB = eA
bo:
	eC = 0
	if base.B2i32(eB == eC)|base.B2i32(U == eC) != 0 {
		F = at
		goto f
	}
	jf = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if bk != jf {
		F = at
		goto f
	}
	if r == D {
		goto bp
	}
	eF = r
	ct = D
	eG = k
	eH = I
bq:
	*(*int32)(unsafe.Add(a, uint32(ct))) = U
	cv = eF
	cw = ct + 4
	cx = E
	cy = eG
	cz = eH
	cA = 0
br:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)))
	eK = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	jh = *(*int32)(unsafe.Add(a, uint32(ax)+16))
	if eK == jh {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = eK + 4
	L = at
	r = cv
	D = cw
	E = cx
	U = cA
	k = cy
	I = cz
	goto p
av:
	if j|base.B2i32(uint32(J) < 2) == 0 {
		goto bt
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+56))
	cb = int32(*(*int8)(unsafe.Add(a, uint32(c)+67)))
	if cb < 0 {
		goto bu
	}
	cc = c + 56
bv:
	if J == 0 {
		S = cc
		K = cb
		ao = ca
		goto g
	}
	am = cc
	R = cb
	a9 = ca
bw:
	d4 = 1
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(da-d4))))
	if uint32(d4) < uint32(ic) {
		S = am
		K = R
		ao = a9
		goto g
	}
	id = base.B2i32(R < 0)
	if R < 0 {
		goto bx
	}
	d5 = c + 56
by:
	ie = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if R < 0 {
		goto bz
	}
	d6 = R
bA:
	if d5+d6<<2 == am {
		goto bB
	}
	ba = am
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ba)))
	ih = *(*int32)(unsafe.Add(a, uint32(l7)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih)+12))
	m.StepsLeft = b - 1
	ij = m.T0[ii].(func(*base.Module, int32, int32, int32) int32)(m, l7, 1, ig)
	a = m.M
	b = m.StepsLeft
	cd = *(*int32)(unsafe.Add(a, uint32(c)+56))
	Y = int32(*(*int8)(unsafe.Add(a, uint32(c)+67)))
	if ij == 0 {
		bb = ba
		Z = Y
		aa = cd
		goto r
	}
	ce = ba + 4
	ik = base.B2i32(Y < 0)
	if Y < 0 {
		goto bD
	}
	d7 = c + 56
bE:
	il = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if Y < 0 {
		goto bF
	}
	d8 = Y
bG:
	if ce != d7+d8<<2 {
		ba = ce
		goto bC
	}
	bb = ce
	Z = Y
	aa = cd
r:
	if Z < 0 {
		goto bH
	}
	an = c + 56
bI:
	cf = bb - an
	d9 = cf >> 2
	im = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(c)+19)))
	in = base.B2i32(bc < 0)
	if bc < 0 {
		goto bJ
	}
	cg = bc
bK:
	if uint32(cg) < uint32(d9) {
		S = an
		K = Z
		ao = aa
		goto g
	}
	io = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bc < 0 {
		goto bL
	}
	ea = c + 8
bM:
	ch = 0
	if cf == ch {
		cl = ch
		goto s
	}
	ci = cg<<2 + ea - d9<<2
	cj = an
	eb = cf
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	if ec == ed {
		goto bO
	}
	cl = ec - ed
s:
	if cl != 0 {
		S = an
		K = Z
		ao = aa
		goto g
	}
	S = bb
	K = Z
	ao = aa
g:
	ip = base.B2i32(K < 0)
	if K < 0 {
		goto bP
	}
	ef = c + 56
bQ:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if K < 0 {
		goto bR
	}
	eg = K
bS:
	if S == ef+eg<<2 {
		ac = q
		ar = S
		goto h
	}
	T = q
	ab = S
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = 1
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ap == 0 {
		bd = eh
		goto t
	}
	ei = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	ir = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	if ei == ir {
		goto bU
	}
	iv = *(*int32)(unsafe.Add(a, uint32(ei)))
	ej = iv
bV:
	if ej != -1 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bd = eh
t:
	if T == 0 {
		goto bX
	}
	ek = *(*int32)(unsafe.Add(a, uint32(T)+12))
	ix = *(*int32)(unsafe.Add(a, uint32(T)+16))
	if ek == ix {
		goto bY
	}
	iB = *(*int32)(unsafe.Add(a, uint32(ek)))
	cn = iB
bZ:
	iC = base.B2i32(cn == -1)
	if cn == -1 {
		goto b0
	}
	co = T
b1:
	if bd == iC {
		ac = co
		ar = ab
		goto h
	}
	be = co
b2:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	el = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	iD = *(*int32)(unsafe.Add(a, uint32(bf)+16))
	if el == iD {
		goto b3
	}
	iH = *(*int32)(unsafe.Add(a, uint32(el)))
	em = iH
b4:
	iI = *(*int32)(unsafe.Add(a, uint32(ab)))
	if em != iI {
		ac = be
		ar = ab
		goto h
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	en = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	iJ = *(*int32)(unsafe.Add(a, uint32(aq)+16))
	if en == iJ {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = en + 4
b6:
	cp = ab + 4
	iN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bg = int32(*(*int8)(unsafe.Add(a, uint32(c)+67)))
	iO = base.B2i32(bg < 0)
	if bg < 0 {
		goto b7
	}
	eo = c + 56
b8:
	iP = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bg < 0 {
		goto b9
	}
	ep = bg
ca:
	if cp != eo+ep<<2 {
		T = be
		ab = cp
		goto bT
	}
	ac = be
	ar = cp
h:
	if c5 == 0 {
		s = ac
		y = o
		t = i
		z = p
		u = e
		v = f
		w = j
		goto b
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	bh = int32(*(*int8)(unsafe.Add(a, uint32(c)+67)))
	iR = base.B2i32(bh < 0)
	if bh < 0 {
		goto cb
	}
	eq = c + 56
cc:
	iS = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if bh < 0 {
		goto cd
	}
	er = bh
ce:
	if ar == eq+er<<2 {
		s = ac
		y = o
		t = i
		z = p
		u = e
		v = f
		w = j
		goto b
	}
	l = e
	n = f
	goto a
aw:
	hD = *(*int32)(unsafe.Add(a, uint32(c)+44))
	a3 = int32(*(*int8)(unsafe.Add(a, uint32(c)+51)))
	if a3 < 0 {
		goto cf
	}
	dL = a3
cg:
	if dL == 0 {
		dT = a3
		goto u
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dM = *(*int32)(unsafe.Add(a, uint32(a4)+12))
	hE = *(*int32)(unsafe.Add(a, uint32(a4)+16))
	if dM == hE {
		goto ch
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(dM)))
	a5 = a3
	dN = hJ
ci:
	hK = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if base.I32_extend8_s(a5) < 0 {
		goto cj
	}
	dO = c + 40
ck:
	hL = *(*int32)(unsafe.Add(a, uint32(dO)))
	if dN != hL {
		dT = a5
		goto u
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	dP = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	hM = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if dP == hM {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(ak)+12)) = dP + 4
	b4 = a5
cm:
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(dQ)
	hR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if base.I32_extend8_s(b4) < dQ {
		goto cn
	}
	dR = b4 & 255
co:
	if 1 < uint32(dR) {
		goto cp
	}
	dS = j
cq:
	s = q
	y = o
	t = i
	z = p
	u = e
	v = f
	w = dS
	goto b
v:
	P = q
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ai == 0 {
		aY = dr
		goto w
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ai)+12))
	g9 = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if ds == g9 {
		goto cs
	}
	hd = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = hd
ct:
	if dt != -1 {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	aY = dr
w:
	if P == 0 {
		goto cv
	}
	du = *(*int32)(unsafe.Add(a, uint32(P)+12))
	hf = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if du == hf {
		goto cw
	}
	hj = *(*int32)(unsafe.Add(a, uint32(du)))
	bV = hj
cx:
	hk = base.B2i32(bV == -1)
	if bV == -1 {
		goto cy
	}
	bW = P
cz:
	if hk == aY {
		s = bW
		y = o
		t = i
		z = p
		u = e
		v = f
		w = j
		goto b
	}
	bX = bW
cA:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	dv = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if dv == hl {
		goto cB
	}
	hp = *(*int32)(unsafe.Add(a, uint32(dv)))
	dw = hp
cC:
	hq = *(*int32)(unsafe.Add(a, uint32(l7)))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	m.StepsLeft = b - 1
	hs = m.T0[hr].(func(*base.Module, int32, int32, int32) int32)(m, l7, 1, dw)
	a = m.M
	b = m.StepsLeft
	if hs == 0 {
		s = bX
		y = o
		t = i
		z = p
		u = e
		v = f
		w = j
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	bY = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	ht = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if bY == ht {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(aj)+12)) = bY + 4
	hx = *(*int32)(unsafe.Add(a, uint32(bY)))
	dx = hx
cE:
	a0 = int32(*(*int8)(unsafe.Add(a, uint32(c)+19)))
	if 0 <= a0 {
		goto cF
	}
	dz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dA = hz&2147483647 - 1
	if dz != dA {
		b3 = dz
		goto x
	}
	C = dA
cG:
	Q = c + 8
	bZ = C + 1
	if uint32(bZ) < 1073741815 {
		goto cH
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	if J == 3 {
		aG = q
		W = i
		g = e
		x = f
		A = j
		goto d
	}
	goto v
au:
	if J == 3 {
		aG = q
		W = i
		g = e
		x = f
		A = j
		goto d
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)))
	db = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(aU)+16))
	if db == gR {
		goto cI
	}
	gV = *(*int32)(unsafe.Add(a, uint32(db)))
	dc = gV
cJ:
	gW = *(*int32)(unsafe.Add(a, uint32(l7)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+12))
	m.StepsLeft = b - 1
	gY = m.T0[gX].(func(*base.Module, int32, int32, int32) int32)(m, l7, 1, dc)
	a = m.M
	b = m.StepsLeft
	if gY == 0 {
		l = e
		n = f
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	bO = *(*int32)(unsafe.Add(a, uint32(ah)+12))
	gZ = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if bO == gZ {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = bO + 4
	g3 = *(*int32)(unsafe.Add(a, uint32(bO)))
	dd = g3
cL:
	aV = int32(*(*int8)(unsafe.Add(a, uint32(c)+19)))
	if 0 <= aV {
		goto cM
	}
	df = *(*int32)(unsafe.Add(a, uint32(c)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dg = g5&2147483647 - 1
	if df != dg {
		bT = df
		goto y
	}
	B = dg
cN:
	O = c + 8
	bP = B + 1
	if uint32(bP) < 1073741815 {
		goto cO
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	gS = *(*int32)(unsafe.Add(a, uint32(aU)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+36))
	m.StepsLeft = b - 1
	gU = m.T0[gT].(func(*base.Module, int32) int32)(m, aU)
	a = m.M
	b = m.StepsLeft
	dc = gU
	goto cJ
cK:
	g0 = *(*int32)(unsafe.Add(a, uint32(ah)))
	g1 = *(*int32)(unsafe.Add(a, uint32(g0)+40))
	m.StepsLeft = b - 1
	g2 = m.T0[g1].(func(*base.Module, int32) int32)(m, ah)
	a = m.M
	b = m.StepsLeft
	dd = g2
	goto cL
z:
	dq = dp + do<<2
	*(*int32)(unsafe.Add(a, uint32(dq))) = dd
	*(*int32)(unsafe.Add(a, uint32(dq)+4)) = 0
	goto v
y:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bT + 1
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	do = bT
	dp = g8
	goto z
cM:
	de = 1
	if aV == de {
		B = de
		goto cN
	}
	g4 = (aV + 1) & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(g4)
	do = aV
	dp = c + 8
	goto z
cP:
	bT = B
	goto y
cQ:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cO:
	g6 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	dh = 1
	aW = int32(*(*int8)(unsafe.Add(a, uint32(O)+11)))
	g7 = base.B2i32(aW < 0)
	if aW < 0 {
		goto cR
	}
	bQ = dh
cS:
	di = bQ << 1
	if uint32(di) < uint32(bP) {
		goto cT
	}
	dj = di
cU:
	if 536870899 < uint32(bQ) {
		goto cV
	}
	aX = dj&2147483646 + 2
cW:
	if 1073741824 <= uint32(aX) {
		goto cQ
	}
	m.StepsLeft = b - 1
	bR = Fn909(m, aX<<2)
	a = m.M
	b = m.StepsLeft
	dk = *(*int32)(unsafe.Add(a, uint32(O)))
	if aW < 0 {
		goto cX
	}
	bS = O
cY:
	if B == 0 {
		goto A
	}
	dl = B << 2
	if dl == 0 {
		goto A
	}
	base.MemoryCopy(m, bR, bS, dl)
A:
	if B == B {
		goto B
	}
	dm = (B - B) << 2
	if dm == 0 {
		goto B
	}
	dn = B << 2
	base.MemoryCopy(m, dn+bR, dn+bS, dm)
B:
	if aW < 0 {
		goto cZ
	}
c0:
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(O))) = bR
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = aX | -2147483648
	goto cP
cR:
	bQ = g6&2147483647 - dh
	goto cS
cT:
	dj = bP
	goto cU
cV:
	aX = 1073741816
	goto cW
cX:
	bS = dk
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn1062(m, dk)
	a = m.M
	b = m.StepsLeft
	goto c0
cs:
	ha = *(*int32)(unsafe.Add(a, uint32(ai)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+36))
	m.StepsLeft = b - 1
	hc = m.T0[hb].(func(*base.Module, int32) int32)(m, ai)
	a = m.M
	b = m.StepsLeft
	dt = hc
	goto ct
cu:
	he = *(*int32)(unsafe.Add(a, uint32(l0)))
	aY = base.B2i32(he == 0)
	goto w
cv:
	bU = 0
	if aY == bU {
		bX = bU
		goto cA
	}
	s = bU
	y = o
	t = i
	z = p
	u = e
	v = f
	w = j
	goto b
cw:
	hg = *(*int32)(unsafe.Add(a, uint32(P)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+36))
	m.StepsLeft = b - 1
	hi = m.T0[hh].(func(*base.Module, int32) int32)(m, P)
	a = m.M
	b = m.StepsLeft
	bV = hi
	goto cx
cy:
	bW = 0
	goto cz
cB:
	hm = *(*int32)(unsafe.Add(a, uint32(aZ)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)+36))
	m.StepsLeft = b - 1
	ho = m.T0[hn].(func(*base.Module, int32) int32)(m, aZ)
	a = m.M
	b = m.StepsLeft
	dw = ho
	goto cC
cD:
	hu = *(*int32)(unsafe.Add(a, uint32(aj)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+40))
	m.StepsLeft = b - 1
	hw = m.T0[hv].(func(*base.Module, int32) int32)(m, aj)
	a = m.M
	b = m.StepsLeft
	dx = hw
	goto cE
C:
	dK = dJ + dI<<2
	*(*int32)(unsafe.Add(a, uint32(dK))) = dx
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = 0
	P = bX
	goto cr
x:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b3 + 1
	hC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dI = b3
	dJ = hC
	goto C
cF:
	dy = 1
	if a0 == dy {
		C = dy
		goto cG
	}
	hy = (a0 + 1) & 127
	*(*uint8)(unsafe.Add(a, uint32(c)+19)) = uint8(hy)
	dI = a0
	dJ = c + 8
	goto C
c1:
	b3 = C
	goto x
c2:
	m.StepsLeft = b - 1
	Fn156(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	hA = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	dB = 1
	a1 = int32(*(*int8)(unsafe.Add(a, uint32(Q)+11)))
	hB = base.B2i32(a1 < 0)
	if a1 < 0 {
		goto c3
	}
	b0 = dB
c4:
	dC = b0 << 1
	if uint32(dC) < uint32(bZ) {
		goto c5
	}
	dD = dC
c6:
	if 536870899 < uint32(b0) {
		goto c7
	}
	a2 = dD&2147483646 + 2
c8:
	if 1073741824 <= uint32(a2) {
		goto c2
	}
	m.StepsLeft = b - 1
	b1 = Fn909(m, a2<<2)
	a = m.M
	b = m.StepsLeft
	dE = *(*int32)(unsafe.Add(a, uint32(Q)))
	if a1 < 0 {
		goto c9
	}
	b2 = Q
da:
	if C == 0 {
		goto D
	}
	dF = C << 2
	if dF == 0 {
		goto D
	}
	base.MemoryCopy(m, b1, b2, dF)
D:
	if C == C {
		goto E
	}
	dG = (C - C) << 2
	if dG == 0 {
		goto E
	}
	dH = C << 2
	base.MemoryCopy(m, dH+b1, dH+b2, dG)
E:
	if a1 < 0 {
		goto db
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(Q))) = b1
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = a2 | -2147483648
	goto c1
c3:
	b0 = hA&2147483647 - dB
	goto c4
c5:
	dD = bZ
	goto c6
c7:
	a2 = 1073741816
	goto c8
c9:
	b2 = dE
	goto da
db:
	m.StepsLeft = b - 1
	Fn1062(m, dE)
	a = m.M
	b = m.StepsLeft
	goto dc
u:
	hS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	a6 = int32(*(*int8)(unsafe.Add(a, uint32(c)+35)))
	if a6 < 0 {
		goto dd
	}
	dU = a6
de:
	if dU != 0 {
		goto df
	}
	b5 = dT
	b6 = a6
dg:
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if base.I32_extend8_s(b6) < 0 {
		goto dh
	}
	b7 = b6 & 255
di:
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if base.I32_extend8_s(b5) < 0 {
		goto dj
	}
	b8 = b5 & 255
dk:
	if b8 == 0 {
		goto dl
	}
	if b7 == 0 {
		goto F
	}
	l = e
	n = f
	goto a
cf:
	dL = hD
	goto cg
ch:
	hF = *(*int32)(unsafe.Add(a, uint32(a4)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+36))
	m.StepsLeft = b - 1
	hH = m.T0[hG].(func(*base.Module, int32) int32)(m, a4)
	a = m.M
	b = m.StepsLeft
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	a5 = hI
	dN = hH
	goto ci
cj:
	dO = hK
	goto ck
cl:
	hN = *(*int32)(unsafe.Add(a, uint32(ak)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+40))
	m.StepsLeft = b - 1
	hP = m.T0[hO].(func(*base.Module, int32) int32)(m, ak)
	a = m.M
	b = m.StepsLeft
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	b4 = hQ
	goto cm
cn:
	dR = hR
	goto co
cp:
	dS = c + 40
	goto cq
F:
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(base.B2i32(b8 != 0))
	s = q
	y = o
	t = i
	z = p
	u = e
	v = f
	w = j
	goto b
dl:
	if b7 == 0 {
		s = q
		y = o
		t = i
		z = p
		u = e
		v = f
		w = j
		goto b
	}
	goto F
dm:
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	dY = *(*int32)(unsafe.Add(a, uint32(al)+12))
	h4 = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if dY == h4 {
		goto dn
	}
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = dY + 4
	b9 = a8
do:
	h9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l6))) = uint8(h9)
	ia = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if base.I32_extend8_s(b9) < 0 {
		goto dp
	}
	dZ = b9 & 255
dq:
	if 1 < uint32(dZ) {
		goto dr
	}
	d0 = j
ds:
	s = q
	y = o
	t = i
	z = p
	u = e
	v = f
	w = d0
	goto b
dd:
	dU = hS
	goto de
df:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dV = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	hT = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if dV == hT {
		goto dt
	}
	hY = *(*int32)(unsafe.Add(a, uint32(dV)))
	dW = hY
	a8 = a6
du:
	hZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if base.I32_extend8_s(a8) < 0 {
		goto dv
	}
	dX = c + 24
dw:
	h0 = *(*int32)(unsafe.Add(a, uint32(dX)))
	if dW == h0 {
		goto dm
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	b5 = h1
	b6 = a8
	goto dg
dt:
	hU = *(*int32)(unsafe.Add(a, uint32(a7)))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+36))
	m.StepsLeft = b - 1
	hW = m.T0[hV].(func(*base.Module, int32) int32)(m, a7)
	a = m.M
	b = m.StepsLeft
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	dW = hW
	a8 = hX
	goto du
dv:
	dX = hZ
	goto dw
dh:
	b7 = h2
	goto di
dj:
	b8 = h3
	goto dk
dn:
	h5 = *(*int32)(unsafe.Add(a, uint32(al)))
	h6 = *(*int32)(unsafe.Add(a, uint32(h5)+40))
	m.StepsLeft = b - 1
	h7 = m.T0[h6].(func(*base.Module, int32) int32)(m, al)
	a = m.M
	b = m.StepsLeft
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	b9 = h8
	goto do
dp:
	dZ = ia
	goto dq
dr:
	d0 = c + 24
	goto ds
bt:
	if c5 != 0 {
		goto dx
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(c)+95)))
	if base.B2i32(J == 2)&base.B2i32(ib != 0) == 0 {
		s = q
		y = o
		t = i
		z = p
		u = e
		v = f
		w = 0
		goto b
	}
dx:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(c)+67)))
	if d2 < 0 {
		goto dy
	}
	d3 = c + 56
dz:
	am = d3
	R = d2
	a9 = d1
	goto bw
dy:
	d3 = d1
	goto dz
bu:
	cc = ca
	goto bv
bx:
	d5 = a9
	goto by
bz:
	d6 = ie
	goto bA
bB:
	bb = am
	Z = R
	aa = a9
	goto r
bD:
	d7 = cd
	goto bE
bF:
	d8 = il
	goto bG
bH:
	an = aa
	goto bI
bJ:
	cg = im
	goto bK
bL:
	ea = io
	goto bM
bO:
	ck = 1
	ee = eb - ck
	if ee != 0 {
		ci = ci + ck
		cj = cj + ck
		eb = ee
		goto bN
	}
	cl = ch
	goto s
bP:
	ef = ao
	goto bQ
bR:
	eg = iq
	goto bS
bU:
	is = *(*int32)(unsafe.Add(a, uint32(ap)))
	it = *(*int32)(unsafe.Add(a, uint32(is)+36))
	m.StepsLeft = b - 1
	iu = m.T0[it].(func(*base.Module, int32) int32)(m, ap)
	a = m.M
	b = m.StepsLeft
	ej = iu
	goto bV
bW:
	iw = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = base.B2i32(iw == 0)
	goto t
bX:
	cm = 0
	if bd == cm {
		be = cm
		goto b2
	}
	ac = cm
	ar = ab
	goto h
bY:
	iy = *(*int32)(unsafe.Add(a, uint32(T)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+36))
	m.StepsLeft = b - 1
	iA = m.T0[iz].(func(*base.Module, int32) int32)(m, T)
	a = m.M
	b = m.StepsLeft
	cn = iA
	goto bZ
b0:
	co = 0
	goto b1
b3:
	iE = *(*int32)(unsafe.Add(a, uint32(bf)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE)+36))
	m.StepsLeft = b - 1
	iG = m.T0[iF].(func(*base.Module, int32) int32)(m, bf)
	a = m.M
	b = m.StepsLeft
	em = iG
	goto b4
b5:
	iK = *(*int32)(unsafe.Add(a, uint32(aq)))
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+40))
	m.StepsLeft = b - 1
	iM = m.T0[iL].(func(*base.Module, int32) int32)(m, aq)
	a = m.M
	b = m.StepsLeft
	goto b6
b7:
	eo = iN
	goto b8
b9:
	ep = iP
	goto ca
cb:
	eq = iQ
	goto cc
cd:
	er = iS
	goto ce
dA:
	if D == k {
		goto dB
	}
	if U == 0 {
		goto dC
	}
	if r != D {
		goto dD
	}
	ay = r - k
	if r == k {
		goto dE
	}
	eL = ay << 1
dF:
	if 2147483647 <= uint32(ay) {
		goto dG
	}
	br = eL
dH:
	if I == 187 {
		goto dI
	}
	m.StepsLeft = b - 1
	eM = Fn1064(m, k, br)
	a = m.M
	b = m.StepsLeft
	if eM == 0 {
		goto c
	}
	az = eM
G:
	eN = az + br&-4
	cB = ay + az
	eO = az
	eP = 188
dJ:
	*(*int32)(unsafe.Add(a, uint32(cB))) = U
	cC = eN
	cD = cB + 4
	G = eO
	H = eP
H:
	jl = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jl <= 0 {
		cK = F
		cL = E
		goto I
	}
	eQ = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aA == 0 {
		bt = eQ
		goto J
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	jm = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if eR == jm {
		goto dK
	}
	jq = *(*int32)(unsafe.Add(a, uint32(eR)))
	eS = jq
dL:
	if eS != -1 {
		goto dM
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bt = eQ
J:
	if F == 0 {
		goto dN
	}
	eU = *(*int32)(unsafe.Add(a, uint32(F)+12))
	js = *(*int32)(unsafe.Add(a, uint32(F)+16))
	if eU == js {
		goto dO
	}
	jw = *(*int32)(unsafe.Add(a, uint32(eU)))
	cE = jw
dP:
	jx = base.B2i32(cE == -1)
	if bt == jx {
		l = G
		n = H
		goto a
	}
	if cE == -1 {
		goto dQ
	}
	eV = F
dR:
	cF = eV
dS:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)))
	eW = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	jy = *(*int32)(unsafe.Add(a, uint32(bu)+16))
	if eW == jy {
		goto dT
	}
	jC = *(*int32)(unsafe.Add(a, uint32(eW)))
	eX = jC
dU:
	jD = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if eX != jD {
		l = G
		n = H
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)))
	eY = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	jE = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if eY == jE {
		goto dV
	}
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = eY + 4
dW:
	jI = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if jI <= 0 {
		cK = cF
		cL = E
		goto I
	}
	V = cF
	aC = E
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = 1
	aD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aD == 0 {
		bv = eZ
		goto K
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	jJ = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	if e0 == jJ {
		goto dY
	}
	jN = *(*int32)(unsafe.Add(a, uint32(e0)))
	e1 = jN
dZ:
	if e1 != -1 {
		goto d0
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	bv = eZ
K:
	if V == 0 {
		goto d1
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(V)+12))
	jP = *(*int32)(unsafe.Add(a, uint32(V)+16))
	if e3 == jP {
		goto d2
	}
	jT = *(*int32)(unsafe.Add(a, uint32(e3)))
	cG = jT
d3:
	jU = base.B2i32(cG == -1)
	if bv == jU {
		l = G
		n = H
		goto a
	}
	if cG == -1 {
		goto d4
	}
	e4 = V
d5:
	cH = e4
d6:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)))
	e5 = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	jV = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	if e5 == jV {
		goto d7
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(e5)))
	e6 = jZ
d8:
	j0 = *(*int32)(unsafe.Add(a, uint32(l7)))
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+12))
	m.StepsLeft = b - 1
	j2 = m.T0[j1].(func(*base.Module, int32, int32, int32) int32)(m, l7, 64, e6)
	a = m.M
	b = m.StepsLeft
	if j2 == 0 {
		l = G
		n = H
		goto a
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(l9)))
	if aC == e7 {
		goto d9
	}
	cI = aC
	fb = e7
ea:
	aF = *(*int32)(unsafe.Add(a, uint32(l0)))
	fc = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	j5 = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	if fc == j5 {
		goto eb
	}
	kb = *(*int32)(unsafe.Add(a, uint32(fc)))
	fd = kb
	ad = aF
	cJ = fb
ec:
	*(*int32)(unsafe.Add(a, uint32(l9))) = cJ + 4
	*(*int32)(unsafe.Add(a, uint32(cJ))) = fd
	kc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fe = kc - 1
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = fe
	ff = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	kd = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if ff == kd {
		goto ed
	}
	*(*int32)(unsafe.Add(a, uint32(ad)+12)) = ff + 4
	fg = fe
ee:
	if 0 < fg {
		V = cH
		aC = cI
		goto dX
	}
	cK = cH
	cL = cI
I:
	ki = *(*int32)(unsafe.Add(a, uint32(l9)))
	kj = *(*int32)(unsafe.Add(a, uint32(l8)))
	if ki == kj {
		l = G
		n = H
		goto a
	}
	s = cK
	y = cC
	t = cD
	z = cL
	u = G
	v = H
	w = j
	goto b
bb:
	iU = *(*int32)(unsafe.Add(a, uint32(as)))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+36))
	m.StepsLeft = b - 1
	iW = m.T0[iV].(func(*base.Module, int32) int32)(m, as)
	a = m.M
	b = m.StepsLeft
	eu = iW
	goto bc
bd:
	iY = *(*int32)(unsafe.Add(a, uint32(l0)))
	bi = base.B2i32(iY == 0)
	goto q
f:
	goto dA
be:
	cq = 0
	if bi == cq {
		at = cq
		goto bj
	}
	F = cq
	goto f
bf:
	i0 = *(*int32)(unsafe.Add(a, uint32(L)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0)+36))
	m.StepsLeft = b - 1
	i2 = m.T0[i1].(func(*base.Module, int32) int32)(m, L)
	a = m.M
	b = m.StepsLeft
	cr = i2
	goto bg
bh:
	cs = 0
	goto bi
L:
	*(*int32)(unsafe.Add(a, uint32(cu))) = bk
	*(*int32)(unsafe.Add(a, uint32(l9))) = cu + 4
	cv = r
	cw = D
	cx = eJ
	cy = k
	cz = I
	cA = U + 1
	goto br
j:
	*(*int32)(unsafe.Add(a, uint32(l8))) = bq
	eI = bq + au
	*(*int32)(unsafe.Add(a, uint32(l9))) = eI
	*(*int32)(unsafe.Add(a, uint32(l8)+4)) = 188
	jg = *(*int32)(unsafe.Add(a, uint32(l8)))
	cu = eI
	eJ = jg + bm&-4
	goto L
bk:
	i6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)+36))
	m.StepsLeft = b - 1
	i8 = m.T0[i7].(func(*base.Module, int32) int32)(m, bj)
	a = m.M
	b = m.StepsLeft
	bk = i8
	goto bl
bm:
	ex = *(*int32)(unsafe.Add(a, uint32(l9)))
	if ex != E {
		cu = ex
		eJ = E
		goto L
	}
	bl = *(*int32)(unsafe.Add(a, uint32(l8)))
	au = E - bl
	if bl == E {
		goto ef
	}
	ey = au << 1
eg:
	if 2147483647 <= uint32(au) {
		goto eh
	}
	bm = ey
ei:
	jd = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	if jd == 187 {
		goto ej
	}
	m.StepsLeft = b - 1
	ez = Fn1064(m, bl, bm)
	a = m.M
	b = m.StepsLeft
	if ez != 0 {
		bq = ez
		goto j
	}
	goto c
ef:
	ey = 4
	goto eg
eh:
	bm = -1
	goto ei
ej:
	m.StepsLeft = b - 1
	bn = Fn1061(m, bm)
	a = m.M
	b = m.StepsLeft
	if bn == 0 {
		goto c
	}
	if au == 0 {
		bq = bn
		goto j
	}
	base.MemoryCopy(m, bn, bl, au)
	bq = bn
	goto j
bn:
	eB = je
	goto bo
bp:
	av = r - k
	if r == k {
		goto ek
	}
	eD = av << 1
el:
	if 2147483647 <= uint32(av) {
		goto em
	}
	bo = eD
en:
	if I == 187 {
		goto eo
	}
	m.StepsLeft = b - 1
	eE = Fn1064(m, k, bo)
	a = m.M
	b = m.StepsLeft
	if eE == 0 {
		goto c
	}
	aw = eE
M:
	eF = aw + bo&-4
	ct = av + aw
	eG = aw
	eH = 188
	goto bq
ek:
	eD = 4
	goto el
em:
	bo = -1
	goto en
eo:
	m.StepsLeft = b - 1
	bp = Fn1061(m, bo)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto c
	}
	if av == 0 {
		aw = bp
		goto M
	}
	base.MemoryCopy(m, bp, k, av)
	aw = bp
	goto M
bs:
	ji = *(*int32)(unsafe.Add(a, uint32(ax)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)+40))
	m.StepsLeft = b - 1
	jk = m.T0[jj].(func(*base.Module, int32) int32)(m, ax)
	a = m.M
	b = m.StepsLeft
	L = at
	r = cv
	D = cw
	E = cx
	U = cA
	k = cy
	I = cz
	goto p
dB:
	cC = r
	cD = D
	G = k
	H = I
	goto H
dC:
	cC = r
	cD = D
	G = k
	H = I
	goto H
dD:
	eN = r
	cB = D
	eO = k
	eP = I
	goto dJ
dE:
	eL = 4
	goto dF
dG:
	br = -1
	goto dH
dI:
	m.StepsLeft = b - 1
	bs = Fn1061(m, br)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		goto c
	}
	if ay == 0 {
		az = bs
		goto G
	}
	base.MemoryCopy(m, bs, k, ay)
	az = bs
	goto G
dK:
	jn = *(*int32)(unsafe.Add(a, uint32(aA)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)+36))
	m.StepsLeft = b - 1
	jp = m.T0[jo].(func(*base.Module, int32) int32)(m, aA)
	a = m.M
	b = m.StepsLeft
	eS = jp
	goto dL
dM:
	jr = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = base.B2i32(jr == 0)
	goto J
dN:
	eT = 0
	if bt == eT {
		cF = eT
		goto dS
	}
	l = G
	n = H
	goto a
dO:
	jt = *(*int32)(unsafe.Add(a, uint32(F)))
	ju = *(*int32)(unsafe.Add(a, uint32(jt)+36))
	m.StepsLeft = b - 1
	jv = m.T0[ju].(func(*base.Module, int32) int32)(m, F)
	a = m.M
	b = m.StepsLeft
	cE = jv
	goto dP
dQ:
	eV = 0
	goto dR
dT:
	jz = *(*int32)(unsafe.Add(a, uint32(bu)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+36))
	m.StepsLeft = b - 1
	jB = m.T0[jA].(func(*base.Module, int32) int32)(m, bu)
	a = m.M
	b = m.StepsLeft
	eX = jB
	goto dU
dV:
	jF = *(*int32)(unsafe.Add(a, uint32(aB)))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+40))
	m.StepsLeft = b - 1
	jH = m.T0[jG].(func(*base.Module, int32) int32)(m, aB)
	a = m.M
	b = m.StepsLeft
	goto dW
dY:
	jK = *(*int32)(unsafe.Add(a, uint32(aD)))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+36))
	m.StepsLeft = b - 1
	jM = m.T0[jL].(func(*base.Module, int32) int32)(m, aD)
	a = m.M
	b = m.StepsLeft
	e1 = jM
	goto dZ
d0:
	jO = *(*int32)(unsafe.Add(a, uint32(l0)))
	bv = base.B2i32(jO == 0)
	goto K
d1:
	e2 = 0
	if bv == e2 {
		cH = e2
		goto d6
	}
	l = G
	n = H
	goto a
d2:
	jQ = *(*int32)(unsafe.Add(a, uint32(V)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+36))
	m.StepsLeft = b - 1
	jS = m.T0[jR].(func(*base.Module, int32) int32)(m, V)
	a = m.M
	b = m.StepsLeft
	cG = jS
	goto d3
d4:
	e4 = 0
	goto d5
d7:
	jW = *(*int32)(unsafe.Add(a, uint32(bw)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)+36))
	m.StepsLeft = b - 1
	jY = m.T0[jX].(func(*base.Module, int32) int32)(m, bw)
	a = m.M
	b = m.StepsLeft
	e6 = jY
	goto d8
d9:
	bx = *(*int32)(unsafe.Add(a, uint32(l8)))
	aE = aC - bx
	if aC == bx {
		goto ep
	}
	e8 = aE << 1
eq:
	if 2147483647 <= uint32(aE) {
		goto er
	}
	by = e8
es:
	j3 = *(*int32)(unsafe.Add(a, uint32(l8)+4))
	if j3 == 187 {
		goto et
	}
	m.StepsLeft = b - 1
	e9 = Fn1064(m, bx, by)
	a = m.M
	b = m.StepsLeft
	if e9 == 0 {
		goto c
	}
	bA = e9
N:
	*(*int32)(unsafe.Add(a, uint32(l8))) = bA
	fa = bA + aE
	*(*int32)(unsafe.Add(a, uint32(l9))) = fa
	*(*int32)(unsafe.Add(a, uint32(l8)+4)) = 188
	j4 = *(*int32)(unsafe.Add(a, uint32(l8)))
	cI = j4 + by&-4
	fb = fa
	goto ea
ep:
	e8 = 4
	goto eq
er:
	by = -1
	goto es
et:
	m.StepsLeft = b - 1
	bz = Fn1061(m, by)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto c
	}
	if aE == 0 {
		bA = bz
		goto N
	}
	base.MemoryCopy(m, bz, bx, aE)
	bA = bz
	goto N
eb:
	j6 = *(*int32)(unsafe.Add(a, uint32(aF)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+36))
	m.StepsLeft = b - 1
	j8 = m.T0[j7].(func(*base.Module, int32) int32)(m, aF)
	a = m.M
	b = m.StepsLeft
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	ka = *(*int32)(unsafe.Add(a, uint32(l9)))
	fd = j8
	ad = j9
	cJ = ka
	goto ec
ed:
	ke = *(*int32)(unsafe.Add(a, uint32(ad)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke)+40))
	m.StepsLeft = b - 1
	kg = m.T0[kf].(func(*base.Module, int32) int32)(m, ad)
	a = m.M
	b = m.StepsLeft
	kh = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fg = kh
	goto ee
ay:
	fj = kk
	goto az
aB:
	km = *(*int32)(unsafe.Add(a, uint32(aH)))
	kn = *(*int32)(unsafe.Add(a, uint32(km)+36))
	m.StepsLeft = b - 1
	ko = m.T0[kn].(func(*base.Module, int32) int32)(m, aH)
	a = m.M
	b = m.StepsLeft
	fm = ko
	goto aC
aD:
	kq = *(*int32)(unsafe.Add(a, uint32(l0)))
	bB = base.B2i32(kq == 0)
	goto o
aE:
	fn = 0
	if bB == fn {
		fq = fn
		goto aJ
	}
	l = g
	n = x
	goto a
aF:
	ks = *(*int32)(unsafe.Add(a, uint32(X)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+36))
	m.StepsLeft = b - 1
	ku = m.T0[kt].(func(*base.Module, int32) int32)(m, X)
	a = m.M
	b = m.StepsLeft
	cN = ku
	goto aG
aH:
	fp = 0
	goto aI
aK:
	ky = *(*int32)(unsafe.Add(a, uint32(bC)))
	kz = *(*int32)(unsafe.Add(a, uint32(ky)+36))
	m.StepsLeft = b - 1
	kA = m.T0[kz].(func(*base.Module, int32) int32)(m, bC)
	a = m.M
	b = m.StepsLeft
	fs = kA
	goto aL
aM:
	ft = kC
	goto aN
aO:
	kG = *(*int32)(unsafe.Add(a, uint32(aI)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+40))
	m.StepsLeft = b - 1
	kI = m.T0[kH].(func(*base.Module, int32) int32)(m, aI)
	a = m.M
	b = m.StepsLeft
	goto aP
aQ:
	fx = kJ
	goto aR
aS:
	fy = kK
	goto aT
aU:
	bF = g
	bG = bE
eu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kL = *(*int32)(unsafe.Add(a, uint32(bF)))
	kM = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(bF))) = kM
	*(*int32)(unsafe.Add(a, uint32(bG))) = kL
	fz = 4
	fA = bF + fz
	fB = bG - fz
	if uint32(fA) < uint32(fB) {
		bF = fA
		bG = fB
		goto eu
	}
	kN = *(*int32)(unsafe.Add(a, uint32(c)+72))
	bH = int32(*(*int8)(unsafe.Add(a, uint32(c)+83)))
	kO = base.B2i32(bH < 0)
	if bH < 0 {
		goto ev
	}
	cP = c + 72
ew:
	kP = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bH < 0 {
		goto ex
	}
	fC = bH
ey:
	cQ = g
	bI = cP
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(bI))))
	if uint32((fD-1)&255) <= 125 {
		goto eA
	}
eB:
	fE = bI + base.B2i32(1 < cP+fC-bI)
	fF = cQ + 4
	if uint32(fF) < uint32(bE) {
		cQ = fF
		bI = fE
		goto ez
	}
	fH = fE
	goto aX
ev:
	cP = kN
	goto ew
ex:
	fC = kP
	goto ey
eA:
	kQ = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if kQ != fD {
		l = g
		n = x
		goto a
	}
	goto eB
aV:
	fG = kR
	goto aW
aY:
	kV = *(*int32)(unsafe.Add(a, uint32(c)+8))
	m.StepsLeft = b - 1
	Fn1062(m, kV)
	a = m.M
	b = m.StepsLeft
	goto aZ
a0:
	kX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	Fn1062(m, kX)
	a = m.M
	b = m.StepsLeft
	goto a1
a2:
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn1062(m, kZ)
	a = m.M
	b = m.StepsLeft
	goto a3
a4:
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	m.StepsLeft = b - 1
	Fn1062(m, k1)
	a = m.M
	b = m.StepsLeft
	goto a5
a6:
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	m.StepsLeft = b - 1
	Fn1062(m, k3)
	a = m.M
	b = m.StepsLeft
	goto a7
}
func Fn1057(m *base.Module, l0 int32, l1 int32, l2 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, no, c, fI, p, y, bK, np, nq, fJ, fK, fL, bL, nr, ns, bM int32
	var fM, Y, bN, bO, fN, fO, Z, bP, bQ, nt, nu, fP, fQ, fR, bR, nv int32
	var nw, bS, fS, aa, bT, bU, fT, fU, N, e, fV, bV, nx, ny, fW, fX int32
	var fY, bW, nz, nA, bX, fZ, ab, bY, bZ, f0, f1, f2, b0, nB, nC, f3 int32
	var f4, f5, b1, nD, nE, b2, f6, ac, b3, b4, f7, f8, f9, b5, nF, nG int32
	var ga, gb, gc, b6, nH, nI, b7, gd, ad, b8, b9, ge, gf, gg, gh, ca int32
	var nJ, nK, gi, gj, gk, cb, nL, nM, cc, gl, ae, cd, ce, gm, gn, gp int32
	var cf, nN, nO, gq, gr, gs, cg, nP, nQ, ch, gt, af, ci, cj, gu, gv int32
	var gw, ck, nR, nS, gx, gy, gz, cl, nT, nU, cm, gA, ag, cn, co, gB int32
	var gC, gD, cp, nV, nW, gE, gF, gG, cq, nX, nY, cr, gH, ah, cs, ct int32
	var gI, gJ, gK, ba, bb, nZ, n0, n1, n2, n3, cu, n4, n5, gL, gM, gN int32
	var cv, n6, n7, cw, gO, ai, cx, cy, gP, gQ, gR, cz, n8, n9, gS, gT int32
	var gU, cA, oa, ob, cB, gV, aj, cC, cD, gW, gX, gY, cE, oc, od, gZ int32
	var g0, g1, cF, oe, of, cG, g2, ak, cH, cI, g3, g4, g5, g6, og, D int32
	var cJ, cK, oh, oi, g7, g8, g9, cL, oj, ok, cM, ha, al, cN, cO, hb int32
	var hc, O, hd, he, hf, ol, hg, om, cP, hh, on, oo, cQ, hi, hj, hk int32
	var hl, op, oq, hm, or, os, ot, cR, hn, ho, cS, ou, ov, hp, hq, hr int32
	var cT, ow, ox, cU, hs, am, cV, cW, ht, hu, hv, cX, cY, oy, oz, hw int32
	var hx, hy, cZ, oA, oB, c0, hz, an, c1, c2, hA, hB, c3, c4, oC, oD int32
	var hC, hD, hE, c5, oE, oF, c6, hF, ao, c7, c8, hG, hH, hI, ap, c9 int32
	var oG, oH, hJ, hK, hL, da, oI, oJ, db, hM, aq, dc, dd, hN, hO, hP int32
	var de, oK, oL, hQ, hR, hS, df, oM, oN, dg, hT, ar, dh, di, hU, hV int32
	var dj, dk, oO, oP, hW, hX, hY, dl, oQ, oR, dm, hZ, as, dn, do, h0 int32
	var h1, dp, h2, bc, bd, be, r, bf, s, P, E, h3, oS, h4, h5, bg int32
	var h6, h7, h8, dq, dr, ds, dt, du, dv, dw, oT, oU, h9, ia, ib, dx int32
	var oV, oW, dy, ic, at, dz, dA, id, ie, dB, oX, dC, ig, ih, ii, ij int32
	var ik, Q, oY, dD, il, im, oZ, o0, in, io, ip, iq, dE, ir, is, it int32
	var bh, j, iu, iv, iw, ix, au, iy, o1, k, iz, iA, iB, iC, av, o2 int32
	var iD, iE, bi, dF, o3, o4, dG, iF, iG, iH, iI, dH, o5, o6, dI, iJ int32
	var aw, dJ, dK, iK, iL, iM, iN, ax, dL, o7, o8, iO, iP, iQ, dM, o9 int32
	var pa, dN, iR, ay, dO, dP, iS, iT, dQ, iU, dR, dS, pb, pc, iV, iW int32
	var iX, dT, pd, pe, dU, iY, az, dV, dW, iZ, i0, dX, dY, pf, pg, i1 int32
	var i2, i3, dZ, ph, pi, d0, i4, aA, d1, d2, i5, i6, d3, i7, F, bj int32
	var aB, aC, aD, i8, i9, bk, ja, jb, G, aE, aF, z, aG, jc, jd, pj int32
	var je, jf, d4, pk, jg, pl, aH, aI, aJ, aK, aL, d5, pm, pn, jh, ji int32
	var jj, d6, po, pp, d7, jk, aM, d8, d9, jl, jm, aN, jn, jo, ea, bl int32
	var bm, jp, bn, eb, jq, pq, jr, js, ec, ed, ee, ef, pr, eg, eh, ei int32
	var ej, ps, pt, ek, jt, ju, pu, el, jv, jw, H, em, bo, en, jx, pv int32
	var pw, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, eo, jI, jJ, jK, jL int32
	var jM, jN, ep, A, px, py, pz, jO, jP, jQ, pA, eq, jR, R, jS, pB int32
	var jT, er, es, jU, bp, et, pC, bq, eu, br, ev, jV, jW, jX, jY, jZ int32
	var bs, bt, ew, j0, ex, ey, ez, j1, j2, j3, S, j4, aO, j5, bu, eA int32
	var pD, t, j6, j7, T, j8, bv, j9, ka, eB, kb, kc, eC, kd, ke, pE int32
	var pF, kf, kg, f, kh, ki, eD, eE, kj, kk, eF, q, u, I, kl, eG int32
	var km, pG, J, eH, kn, bw, ko, bx, eI, kp, kq, kr, ks, U, aP, eJ int32
	var kt, ku, by, eK, pH, kv, kw, kx, ky, kz, pI, bz, aQ, B, V, kA int32
	var kB, kC, bA, pJ, kD, aR, kE, kF, pK, W, pL, l, kG, kH, kI, kJ int32
	var aS, n, kK, kL, kM, kN, aT, kO, eL, eM, eN, pM, h, kP, kQ, kR int32
	var kS, aU int32
	var o, kT, pN, eO, kU, kV, kW, kX, pO, eP, kY, kZ, k0, k1, pP, eQ int64
	var k2, k3, k4, k5, pQ, eR, k6, k7, k8, k9, pR, eS, la, lb, lc, ld int64
	var pS, eT, le, lf, lg, lh, pT, eU, li, lj, lk, ll, pU, eV, lm, ln int64
	var lo, lp, pV, eW, lq, lr, ls, aV, lt, pW, eX, lu, lv, lw, lx, pX int64
	var eY, ly, lz, lA, lB, pY, eZ, lC, lD, lE, pZ, lF, p0, e0, lG, lH int64
	var lI, e1, e2, p1, e3, lJ, p2, e4, lK, lL, lM, lN, p3, e5, lO, lP int64
	var lQ, lR, p4, e6, lS, lT, lU, lV, p5, e7, lW, lX, lY, lZ, p6, e8 int64
	var l3, l4, l5, l6, l7, p7, e9, l8, l9, ma, mb, bB, i, bC, fa, fb int64
	var mc, p8, fc, md, me, mf, p9, fd, mg, mh, mi, mj, mk, ml, mm, mn int64
	var mo, mp, mq, qa, fe, mr, qb, ff, ms, bD, mt, mu, fg, mv, qc, mw int64
	var qd, fh, mx, my, mz, mA, qe, fi, mB, mC, mD, mE, qf, fj, mF, mG int64
	var mH, mI, mJ, qg, fk, mK, mL, mM, mN, aW, aX, aY, bE, aZ, a0, mO int64
	var qh, fl, mP, mQ, mR, mS, a1, bF, mT, fm, qi, fn, fo, fp, qj, fq int64
	var fr, fs, ft, v, fu, qk, bG, mU, mV, fv int64
	var C, mW, w, K, mX, mY, fw, fx, fy, fz, mZ, a2, m0, m1, fA, fB float64
	var m2, m3, a3, m4, fC, fD, m5, m6, bH, m7, m8, a4, m9, X, na, nb float64
	var a5, bI, fE, nc, nd, a6, ne, fF, nf, ng, a7, nh, L, ni, nj, x float64
	var nk, nl, fG, bJ, fH, a8, nm, nn, a9, d float64
	g = 0
	o = 0
	C = float64(0)
	no = m.G0
	c = no - 512
	m.G0 = c
	switch l1 {
	case 0:
		fI = g
		p = 24
		y = -149
		goto e
	case 1, 2:
		goto ap
	default:
		d = C
	}
a:
	m.G0 = c + 512
	m.StepsLeft = b
	return d
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	np = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bK != np {
		goto aq
	}
	fJ = 0
	kT = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	pN = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eO = pN + base.I64_extend_i32_s(fK-fL)
	if base.B2i32(base.B2i32(kT == 0) == fJ)&base.B2i32(kT <= eO) == fJ {
		goto ar
	}
	bM = fK
	fM = fL
as:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bM
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = eO + base.I64_extend_i32_s(fM-bM)
	fO = -1
at:
	Z = fO
au:
	if uint32(Z-9) < 5 {
		goto e
	}
	switch Z - 32 {
	case 0:
		goto e
	default:
	case 11, 13:
		goto av
	}
	N = Z
	e = 1
t:
	fV = N & -33
	if fV == 73 {
		goto aw
	}
	if fV != 78 {
		goto ax
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if cu != n4 {
		goto ay
	}
	gL = 0
	lt = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	pW = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eX = pW + base.I64_extend_i32_s(gM-gN)
	if base.B2i32(base.B2i32(lt == 0) == gL)&base.B2i32(lt <= eX) == gL {
		goto az
	}
	cw = gM
	gO = gN
aA:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cw
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = eX + base.I64_extend_i32_s(gO-cw)
	gQ = -1
aB:
	gR = gQ
aC:
	if gR&-33 != 65 {
		goto c
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if cz != n8 {
		goto aD
	}
	gS = 0
	lx = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	pX = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eY = pX + base.I64_extend_i32_s(gT-gU)
	if base.B2i32(base.B2i32(lx == 0) == gS)&base.B2i32(lx <= eY) == gS {
		goto aE
	}
	cB = gT
	gV = gU
aF:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cB
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = eY + base.I64_extend_i32_s(gV-cB)
	gX = -1
aG:
	gY = gX
aH:
	if gY&-33 != 78 {
		goto c
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oc = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if cE != oc {
		goto aI
	}
	gZ = 0
	lB = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	pY = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eZ = pY + base.I64_extend_i32_s(g0-g1)
	if base.B2i32(base.B2i32(lB == 0) == gZ)&base.B2i32(lB <= eZ) == gZ {
		goto aJ
	}
	cG = g0
	g2 = g1
aK:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cG
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = eZ + base.I64_extend_i32_s(g2-cG)
	g4 = -1
aL:
	g5 = g4
aM:
	if g5 == 40 {
		goto aN
	}
	mW = math.Float64frombits(uint64(0x7ff8000000000000))
	pZ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if pZ < 0 {
		d = mW
		goto a
	}
	og = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = og - 1
	d = mW
	goto a
ap:
	fI = 1
	p = 53
	y = -1074
	goto e
av:
	if Z == 45 {
		goto aO
	}
	bP = 1
aP:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nt = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bQ != nt {
		goto aQ
	}
	fP = 0
	kX = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	pO = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	fQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eP = pO + base.I64_extend_i32_s(fQ-fR)
	if base.B2i32(base.B2i32(kX == 0) == fP)&base.B2i32(kX <= eP) == fP {
		goto aR
	}
	bS = fQ
	fS = fR
aS:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bS
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = eP + base.I64_extend_i32_s(fS-bS)
	fU = -1
aT:
	N = fU
	e = bP
	goto t
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bK + 1
	nq = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	Z = nq
	goto au
aU:
	kU = eO + 1
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kV = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if kV == 0 {
		bO = bN
		goto u
	}
	kW = kV - kU
	if base.I64_extend_i32_s(bN-Y) <= kW {
		bO = bN
		goto u
	}
	bO = Y + base.I32_wrap_i64(kW)
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bO
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = kU + base.I64_extend_i32_s(fN-Y)
	if uint32(Y) <= uint32(fN) {
		goto aV
	}
aW:
	fO = bL
	goto at
ar:
	m.StepsLeft = b - 1
	bL = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= bL {
		goto aU
	}
	nr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ns = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bM = nr
	fM = ns
	goto as
aV:
	*(*uint8)(unsafe.Add(a, uint32(Y-1))) = uint8(bL)
	goto aW
aO:
	bP = -1
	goto aP
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bQ + 1
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	N = nu
	e = bP
	goto t
aX:
	kY = eP + 1
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	kZ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if kZ == 0 {
		bU = bT
		goto v
	}
	k0 = kZ - kY
	if base.I64_extend_i32_s(bT-aa) <= k0 {
		bU = bT
		goto v
	}
	bU = aa + base.I32_wrap_i64(k0)
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bU
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = kY + base.I64_extend_i32_s(fT-aa)
	if uint32(aa) <= uint32(fT) {
		goto aY
	}
aZ:
	fU = bR
	goto aT
aR:
	m.StepsLeft = b - 1
	bR = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= bR {
		goto aX
	}
	nv = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bS = nv
	fS = nw
	goto aS
aY:
	*(*uint8)(unsafe.Add(a, uint32(aa-1))) = uint8(bR)
	goto aZ
ax:
	if N == 48 {
		goto a0
	}
	dG = 0 - y
	iF = dG - p
	if N == 46 {
		dQ = dG
		iU = g
		dR = iF
		goto w
	}
	F = N
	bj = dG
	aB = g
	aC = g
	aD = iF
	aW = o
m:
	*(*int32)(unsafe.Add(a, uint32(c))) = 0
	i8 = base.B2i32(F == 46)
	i9 = F - 48
	if i8|base.B2i32(uint32(i9) <= 9) != 0 {
		goto a1
	}
	ea = F
	bl = g
	bm = g
	jp = aB
	bn = g
	eb = aC
	mS = aW
	a1 = o
a2:
	if jp != 0 {
		goto a3
	}
	bF = a1
a4:
	jq = 0
	if base.B2i32(eb == jq)|base.B2i32(ea&-33 != 69) == jq {
		goto a5
	}
	jr = 0
	js = base.B2i32(eb == jr)
	if ea < jr {
		eg = js
		eh = bl
		ei = bm
		ej = bn
		fq = bF
		fr = a1
		goto x
	}
	ec = js
	ed = bl
	ee = bm
	ef = bn
	fo = bF
	fp = a1
a6:
	qj = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if qj < 0 {
		eg = ec
		eh = ed
		ei = ee
		ej = ef
		fq = fo
		fr = fp
		goto x
	}
	pr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pr - 1
	eg = ec
	eh = ed
	ei = ee
	ej = ef
	fq = fo
	fr = fp
x:
	if eg == 0 {
		H = eh
		em = ei
		bo = ej
		v = fq
		fu = fr
		goto y
	}
	ps = m.G1
	*(*int32)(unsafe.Add(a, uint32(ps+40))) = 28
	fs = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fs
	pt = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(pt - ek)
	jt = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(jt-ek) <= fs) != 0 {
		goto a7
	}
	ju = ek + base.I32_wrap_i64(fs)
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ju
	d = C
	goto a
c:
	p1 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= p1 {
		goto a9
	}
ba:
	os = m.G1
	*(*int32)(unsafe.Add(a, uint32(os+40))) = 28
	e3 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = e3
	ot = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(ot - cR)
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(hn-cR) <= e3) != 0 {
		goto bb
	}
	ho = cR + base.I32_wrap_i64(e3)
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ho
	d = C
	goto a
aw:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nx = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bV != nx {
		goto bd
	}
	fW = 0
	k1 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	pP = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eQ = pP + base.I64_extend_i32_s(fX-fY)
	if base.B2i32(base.B2i32(k1 == 0) == fW)&base.B2i32(k1 <= eQ) == fW {
		goto be
	}
	bX = fX
	fZ = fY
bf:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bX
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = eQ + base.I64_extend_i32_s(fZ-bX)
	f1 = -1
bg:
	f2 = f1
bh:
	if f2&-33 != 78 {
		goto c
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nB = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if b0 != nB {
		goto bi
	}
	f3 = 0
	k5 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	pQ = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	f4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eR = pQ + base.I64_extend_i32_s(f4-f5)
	if base.B2i32(base.B2i32(k5 == 0) == f3)&base.B2i32(k5 <= eR) == f3 {
		goto bj
	}
	b2 = f4
	f6 = f5
bk:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = b2
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = eR + base.I64_extend_i32_s(f6-b2)
	f8 = -1
bl:
	f9 = f8
bm:
	if f9&-33 != 70 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if b5 != nF {
		goto bn
	}
	ga = 0
	k9 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	pR = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eS = pR + base.I64_extend_i32_s(gb-gc)
	if base.B2i32(base.B2i32(k9 == 0) == ga)&base.B2i32(k9 <= eS) == ga {
		goto bo
	}
	b7 = gb
	gd = gc
bp:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = b7
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = eS + base.I64_extend_i32_s(gd-b7)
	gf = -1
bq:
	gg = gf
br:
	gh = gg & -33
	if gh == 73 {
		goto bs
	}
	bb = 3
bt:
	aV = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= aV {
		goto bu
	}
bv:
	if base.B2i32(l2 == 0)|base.B2i32(gh != 73) != 0 {
		goto d
	}
	if 0 <= aV {
		goto bw
	}
bx:
	if 4294967291 < uint32(bb-5) {
		goto d
	}
	if 0 <= aV {
		goto by
	}
bz:
	if 4294967291 < uint32(bb-6) {
		goto d
	}
	if 0 <= aV {
		goto bA
	}
bB:
	if base.B2i32(4294967291 < uint32(bb-7))|base.B2i32(aV < 0) != 0 {
		goto d
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n3 - 1
d:
	d = base.F64_promote_f32(base.F32_mul(base.F32_convert_i32_s(e), math.Float32frombits(uint32(0x7f800000))))
	goto a
bd:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bV + 1
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	f2 = ny
	goto bh
bC:
	k2 = eQ + 1
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k3 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if k3 == 0 {
		bZ = bY
		goto z
	}
	k4 = k3 - k2
	if base.I64_extend_i32_s(bY-ab) <= k4 {
		bZ = bY
		goto z
	}
	bZ = ab + base.I32_wrap_i64(k4)
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = bZ
	f0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = k2 + base.I64_extend_i32_s(f0-ab)
	if uint32(ab) <= uint32(f0) {
		goto bD
	}
bE:
	f1 = bW
	goto bg
be:
	m.StepsLeft = b - 1
	bW = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= bW {
		goto bC
	}
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bX = nz
	fZ = nA
	goto bf
bD:
	*(*uint8)(unsafe.Add(a, uint32(ab-1))) = uint8(bW)
	goto bE
bi:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b0 + 1
	nC = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	f9 = nC
	goto bm
bF:
	k6 = eR + 1
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k7 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if k7 == 0 {
		b4 = b3
		goto A
	}
	k8 = k7 - k6
	if base.I64_extend_i32_s(b3-ac) <= k8 {
		b4 = b3
		goto A
	}
	b4 = ac + base.I32_wrap_i64(k8)
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = b4
	f7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = k6 + base.I64_extend_i32_s(f7-ac)
	if uint32(ac) <= uint32(f7) {
		goto bG
	}
bH:
	f8 = b1
	goto bl
bj:
	m.StepsLeft = b - 1
	b1 = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= b1 {
		goto bF
	}
	nD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b2 = nD
	f6 = nE
	goto bk
bG:
	*(*uint8)(unsafe.Add(a, uint32(ac-1))) = uint8(b1)
	goto bH
bn:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b5 + 1
	nG = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	gg = nG
	goto br
bI:
	la = eS + 1
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lb = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if lb == 0 {
		b9 = b8
		goto B
	}
	lc = lb - la
	if base.I64_extend_i32_s(b8-ad) <= lc {
		b9 = b8
		goto B
	}
	b9 = ad + base.I32_wrap_i64(lc)
B:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = b9
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = la + base.I64_extend_i32_s(ge-ad)
	if uint32(ad) <= uint32(ge) {
		goto bJ
	}
bK:
	gf = b6
	goto bq
bo:
	m.StepsLeft = b - 1
	b6 = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= b6 {
		goto bI
	}
	nH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	b7 = nH
	gd = nI
	goto bp
bJ:
	*(*uint8)(unsafe.Add(a, uint32(ad-1))) = uint8(b6)
	goto bK
bs:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ca != nJ {
		goto bL
	}
	gi = 0
	ld = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	pS = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eT = pS + base.I64_extend_i32_s(gj-gk)
	if base.B2i32(base.B2i32(ld == 0) == gi)&base.B2i32(ld <= eT) == gi {
		goto bM
	}
	cc = gj
	gl = gk
bN:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cc
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = eT + base.I64_extend_i32_s(gl-cc)
	gn = -1
bO:
	gp = gn
bP:
	if gp&-33 != 78 {
		ba = 4
		goto n
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nN = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if cf != nN {
		goto bQ
	}
	gq = 0
	lh = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	pT = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eU = pT + base.I64_extend_i32_s(gr-gs)
	if base.B2i32(base.B2i32(lh == 0) == gq)&base.B2i32(lh <= eU) == gq {
		goto bR
	}
	ch = gr
	gt = gs
bS:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ch
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = eU + base.I64_extend_i32_s(gt-ch)
	gv = -1
bT:
	gw = gv
bU:
	if gw&-33 != 73 {
		ba = 5
		goto n
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if ck != nR {
		goto bV
	}
	gx = 0
	ll = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	pU = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eV = pU + base.I64_extend_i32_s(gy-gz)
	if base.B2i32(base.B2i32(ll == 0) == gx)&base.B2i32(ll <= eV) == gx {
		goto bW
	}
	cm = gy
	gA = gz
bX:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cm
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = eV + base.I64_extend_i32_s(gA-cm)
	gC = -1
bY:
	gD = gC
bZ:
	if gD&-33 != 84 {
		ba = 6
		goto n
	}
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nV = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if cp != nV {
		goto b0
	}
	gE = 0
	lp = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	pV = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	eW = pV + base.I64_extend_i32_s(gF-gG)
	if base.B2i32(base.B2i32(lp == 0) == gE)&base.B2i32(lp <= eW) == gE {
		goto b1
	}
	cr = gF
	gH = gG
b2:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cr
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = eW + base.I64_extend_i32_s(gH-cr)
	gJ = -1
b3:
	gK = gJ
b4:
	if gK&-33 == 89 {
		goto d
	}
	ba = 7
n:
	if l2 == 0 {
		goto c
	}
	bb = ba
	goto bt
bL:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ca + 1
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	gp = nK
	goto bP
b5:
	le = eT + 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lf = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if lf == 0 {
		ce = cd
		goto C
	}
	lg = lf - le
	if base.I64_extend_i32_s(cd-ae) <= lg {
		ce = cd
		goto C
	}
	ce = ae + base.I32_wrap_i64(lg)
C:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ce
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = le + base.I64_extend_i32_s(gm-ae)
	if uint32(ae) <= uint32(gm) {
		goto b6
	}
b7:
	gn = cb
	goto bO
bM:
	m.StepsLeft = b - 1
	cb = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= cb {
		goto b5
	}
	nL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cc = nL
	gl = nM
	goto bN
b6:
	*(*uint8)(unsafe.Add(a, uint32(ae-1))) = uint8(cb)
	goto b7
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cf + 1
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	gw = nO
	goto bU
b8:
	li = eU + 1
	af = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lj = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if lj == 0 {
		cj = ci
		goto D
	}
	lk = lj - li
	if base.I64_extend_i32_s(ci-af) <= lk {
		cj = ci
		goto D
	}
	cj = af + base.I32_wrap_i64(lk)
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cj
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = li + base.I64_extend_i32_s(gu-af)
	if uint32(af) <= uint32(gu) {
		goto b9
	}
ca:
	gv = cg
	goto bT
bR:
	m.StepsLeft = b - 1
	cg = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= cg {
		goto b8
	}
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ch = nP
	gt = nQ
	goto bS
b9:
	*(*uint8)(unsafe.Add(a, uint32(af-1))) = uint8(cg)
	goto ca
bV:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ck + 1
	nS = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	gD = nS
	goto bZ
cb:
	lm = eV + 1
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ln = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if ln == 0 {
		co = cn
		goto E
	}
	lo = ln - lm
	if base.I64_extend_i32_s(cn-ag) <= lo {
		co = cn
		goto E
	}
	co = ag + base.I32_wrap_i64(lo)
E:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = co
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = lm + base.I64_extend_i32_s(gB-ag)
	if uint32(ag) <= uint32(gB) {
		goto cc
	}
cd:
	gC = cl
	goto bY
bW:
	m.StepsLeft = b - 1
	cl = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= cl {
		goto cb
	}
	nT = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cm = nT
	gA = nU
	goto bX
cc:
	*(*uint8)(unsafe.Add(a, uint32(ag-1))) = uint8(cl)
	goto cd
b0:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cp + 1
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	gK = nW
	goto b4
ce:
	lq = eW + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lr = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if lr == 0 {
		ct = cs
		goto F
	}
	ls = lr - lq
	if base.I64_extend_i32_s(cs-ah) <= ls {
		ct = cs
		goto F
	}
	ct = ah + base.I32_wrap_i64(ls)
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ct
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = lq + base.I64_extend_i32_s(gI-ah)
	if uint32(ah) <= uint32(gI) {
		goto cf
	}
cg:
	gJ = cq
	goto b3
b1:
	m.StepsLeft = b - 1
	cq = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= cq {
		goto ce
	}
	nX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	nY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cr = nX
	gH = nY
	goto b2
cf:
	*(*uint8)(unsafe.Add(a, uint32(ah-1))) = uint8(cq)
	goto cg
bu:
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = nZ - 1
	goto bv
bw:
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n0 - 1
	goto bx
by:
	n1 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n1 - 1
	goto bz
bA:
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = n2 - 1
	goto bB
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cu + 1
	n5 = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	gR = n5
	goto aC
ch:
	lu = eX + 1
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lv = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if lv == 0 {
		cy = cx
		goto G
	}
	lw = lv - lu
	if base.I64_extend_i32_s(cx-ai) <= lw {
		cy = cx
		goto G
	}
	cy = ai + base.I32_wrap_i64(lw)
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cy
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = lu + base.I64_extend_i32_s(gP-ai)
	if uint32(ai) <= uint32(gP) {
		goto ci
	}
cj:
	gQ = cv
	goto aB
az:
	m.StepsLeft = b - 1
	cv = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= cv {
		goto ch
	}
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cw = n6
	gO = n7
	goto aA
ci:
	*(*uint8)(unsafe.Add(a, uint32(ai-1))) = uint8(cv)
	goto cj
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cz + 1
	n9 = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	gY = n9
	goto aH
ck:
	ly = eY + 1
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lz = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if lz == 0 {
		cD = cC
		goto H
	}
	lA = lz - ly
	if base.I64_extend_i32_s(cC-aj) <= lA {
		cD = cC
		goto H
	}
	cD = aj + base.I32_wrap_i64(lA)
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cD
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = ly + base.I64_extend_i32_s(gW-aj)
	if uint32(aj) <= uint32(gW) {
		goto cl
	}
cm:
	gX = cA
	goto aG
aE:
	m.StepsLeft = b - 1
	cA = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= cA {
		goto ck
	}
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ob = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cB = oa
	gV = ob
	goto aF
cl:
	*(*uint8)(unsafe.Add(a, uint32(aj-1))) = uint8(cA)
	goto cm
cn:
	D = g6
	cJ = g6
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oh = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if cK != oh {
		goto cp
	}
	g7 = 0
	lF = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	p0 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e0 = p0 + base.I64_extend_i32_s(g8-g9)
	if base.B2i32(base.B2i32(lF == 0) == g7)&base.B2i32(lF <= e0) == g7 {
		goto cq
	}
	cM = g8
	ha = g9
cr:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cM
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = e0 + base.I64_extend_i32_s(ha-cM)
	hc = -1
cs:
	O = hc
ct:
	hd = 26
	he = 0
	if base.B2i32(base.B2i32(uint32(O-48) < 10)|base.B2i32(uint32(O-65) < uint32(hd))|base.B2i32(O == 95) == he)&base.B2i32(uint32(hd) <= uint32(O-97)) == he {
		goto cu
	}
	if O == 41 {
		goto cv
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= e1 {
		goto cw
	}
cx:
	if l2 != 0 {
		goto cy
	}
	on = m.G1
	*(*int32)(unsafe.Add(a, uint32(on+40))) = 28
	e2 = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = e2
	oo = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(oo - cQ)
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(hi-cQ) <= e2) != 0 {
		goto cz
	}
	hj = cQ + base.I32_wrap_i64(e2)
cA:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = hj
	d = C
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cE + 1
	od = int32(*(*uint8)(unsafe.Add(a, uint32(cE))))
	g5 = od
	goto aM
cB:
	lC = eZ + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lD = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if lD == 0 {
		cI = cH
		goto I
	}
	lE = lD - lC
	if base.I64_extend_i32_s(cH-ak) <= lE {
		cI = cH
		goto I
	}
	cI = ak + base.I32_wrap_i64(lE)
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cI
	g3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = lC + base.I64_extend_i32_s(g3-ak)
	if uint32(ak) <= uint32(g3) {
		goto cC
	}
cD:
	g4 = cF
	goto aL
aJ:
	m.StepsLeft = b - 1
	cF = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= cF {
		goto cB
	}
	oe = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	of = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cG = oe
	g2 = of
	goto aK
cC:
	*(*uint8)(unsafe.Add(a, uint32(ak-1))) = uint8(cF)
	goto cD
aN:
	g6 = 1
	goto cn
cp:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cK + 1
	oi = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	O = oi
	goto ct
cE:
	lG = e0 + 1
	al = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lH = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if lH == 0 {
		cO = cN
		goto J
	}
	lI = lH - lG
	if base.I64_extend_i32_s(cN-al) <= lI {
		cO = cN
		goto J
	}
	cO = al + base.I32_wrap_i64(lI)
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cO
	hb = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = lG + base.I64_extend_i32_s(hb-al)
	if uint32(al) <= uint32(hb) {
		goto cF
	}
cG:
	hc = cL
	goto cs
cq:
	m.StepsLeft = b - 1
	cL = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= cL {
		goto cE
	}
	oj = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ok = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cM = oj
	ha = ok
	goto cr
cF:
	*(*uint8)(unsafe.Add(a, uint32(al-1))) = uint8(cL)
	goto cG
cu:
	hf = 1
	D = D + hf
	cJ = cJ + hf
	goto co
cv:
	d = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
cw:
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ol - 1
	goto cx
cH:
	hk = hh
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hl = base.B2i32(e1 < 0)
	if hl == 0 {
		goto cJ
	}
cK:
	if hl == 0 {
		goto cL
	}
cM:
	hm = hk - 4
	if hm != 0 {
		hk = hm
		goto cI
	}
	d = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
cy:
	if D == 0 {
		goto cN
	}
	if D&3 != 0 {
		goto cO
	}
	hh = D
cP:
	if 4 <= uint32(D) {
		goto cH
	}
	d = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
cN:
	d = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
cO:
	hg = 0
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 0 <= e1 {
		goto cR
	}
cS:
	cP = hg + 1
	if cJ&3 != cP {
		hg = cP
		goto cQ
	}
	hh = D - cP
	goto cP
cR:
	om = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = om - 1
	goto cS
cz:
	hj = hi
	goto cA
cJ:
	op = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = op - 3
	goto cK
cL:
	oq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = oq - 1
	goto cM
a9:
	or = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = or - 1
	goto ba
bb:
	ho = hn
	goto bc
w:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pb = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if dS != pb {
		goto cT
	}
	iV = 0
	mE = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	qf = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fj = qf + base.I64_extend_i32_s(iW-iX)
	if base.B2i32(base.B2i32(mE == 0) == iV)&base.B2i32(mE <= fj) == iV {
		goto cU
	}
	dU = iW
	iY = iX
cV:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dU
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = fj + base.I64_extend_i32_s(iY-dU)
	i0 = -1
cW:
	dX = i0
cX:
	if dX != 48 {
		goto cY
	}
	mI = o
cZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if dY != pf {
		goto c0
	}
	i1 = 0
	mJ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	qg = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fk = qg + base.I64_extend_i32_s(i2-i3)
	if base.B2i32(base.B2i32(mJ == 0) == i1)&base.B2i32(mJ <= fk) == i1 {
		goto c1
	}
	d0 = i2
	i4 = i3
c2:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d0
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = fk + base.I64_extend_i32_s(i4-d0)
	i6 = -1
c3:
	d3 = i6
c4:
	mN = mI - 1
	if d3 == 48 {
		mI = mN
		goto cZ
	}
	i7 = 1
	F = d3
	bj = dQ
	aB = i7
	aC = i7
	aD = dR
	aW = mN
	goto m
K:
	iN = dF - p
	ax = iM
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ax != 48 {
		goto c5
	}
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if dL != o7 {
		goto c6
	}
	iO = 0
	mA = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	qe = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fi = qe + base.I64_extend_i32_s(iP-iQ)
	if base.B2i32(base.B2i32(mA == 0) == iO)&base.B2i32(mA <= fi) == iO {
		goto c7
	}
	dN = iP
	iR = iQ
c8:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dN
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = fi + base.I64_extend_i32_s(iR-dN)
	iT = -1
c9:
	ax = iT
	goto L
da:
	iG = 0
	mw = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	qd = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fh = qd + base.I64_extend_i32_s(iH-iI)
	if base.B2i32(base.B2i32(mw == 0) == iG)&base.B2i32(mw <= fh) == iG {
		goto db
	}
	dI = iH
	iJ = iI
dc:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dI
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = fh + base.I64_extend_i32_s(iJ-dI)
	iL = -1
dd:
	iM = iL
	goto K
a0:
	cS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ou = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if cS != ou {
		goto de
	}
	hp = 0
	lJ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	p2 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e4 = p2 + base.I64_extend_i32_s(hq-hr)
	if base.B2i32(base.B2i32(lJ == 0) == hp)&base.B2i32(lJ <= e4) == hp {
		goto df
	}
	cU = hq
	hs = hr
dg:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cU
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = e4 + base.I64_extend_i32_s(hs-cU)
	hu = -1
dh:
	hv = hu
di:
	if hv&-33 == 88 {
		goto dj
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	qc = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= qc {
		goto dk
	}
	bi = iD
dl:
	dF = 0 - y
	o3 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if bi == o3 {
		goto da
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bi + 1
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	iM = o4
	goto K
de:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cS + 1
	ov = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	hv = ov
	goto di
dm:
	lK = e4 + 1
	am = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lL = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if lL == 0 {
		cW = cV
		goto M
	}
	lM = lL - lK
	if base.I64_extend_i32_s(cV-am) <= lM {
		cW = cV
		goto M
	}
	cW = am + base.I32_wrap_i64(lM)
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = cW
	ht = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = lK + base.I64_extend_i32_s(ht-am)
	if uint32(am) <= uint32(ht) {
		goto dn
	}
do:
	hu = cT
	goto dh
df:
	m.StepsLeft = b - 1
	cT = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= cT {
		goto dm
	}
	ow = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ox = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	cU = ow
	hs = ox
	goto dg
dn:
	*(*uint8)(unsafe.Add(a, uint32(am-1))) = uint8(cT)
	goto do
dj:
	cX = 0
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oy = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if cY != oy {
		goto dp
	}
	hw = 0
	lN = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	p3 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e5 = p3 + base.I64_extend_i32_s(hx-hy)
	if base.B2i32(base.B2i32(lN == 0) == hw)&base.B2i32(lN <= e5) == hw {
		goto dq
	}
	c0 = hx
	hz = hy
dr:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c0
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = e5 + base.I64_extend_i32_s(hz-c0)
	hB = -1
ds:
	c3 = hB
dt:
	switch c3 - 46 {
	case 0:
		hP = 0
		goto N
	default:
		bc = c3
		bd = cX
		be = cX
		bB = o
	case 2:
		goto du
	}
o:
	r = bc
	bf = bd
	s = g
	P = be
	E = g
	i = o
	bC = bB
	w = C
	K = float64(1)
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = r - 48
	if uint32(h3) < 10 {
		h5 = r
		goto P
	}
	oS = base.B2i32(r != 46)
	h4 = r | 32
	if oS&base.B2i32(5 < uint32(h4-97)) != 0 {
		goto Q
	}
	if r != 46 {
		h5 = h4
		goto P
	}
	if P != 0 {
		goto Q
	}
	ds = bf
	dt = s
	du = 1
	dv = E
	fa = i
	fb = i
	fy = w
	fz = K
dv:
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oT = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if dw != oT {
		goto dw
	}
	h9 = 0
	mc = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	p8 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ib = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fc = p8 + base.I64_extend_i32_s(ia-ib)
	if base.B2i32(base.B2i32(mc == 0) == h9)&base.B2i32(mc <= fc) == h9 {
		goto dx
	}
	dy = ia
	ic = ib
dy:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dy
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = fc + base.I64_extend_i32_s(ic-dy)
	ie = -1
dz:
	r = ie
	bf = ds
	s = dt
	P = du
	E = dv
	i = fa
	bC = fb
	w = fy
	K = fz
	goto O
b:
	d = X
	goto a
dp:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cY + 1
	oz = int32(*(*uint8)(unsafe.Add(a, uint32(cY))))
	c3 = oz
	goto dt
dA:
	lO = e5 + 1
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lP = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if lP == 0 {
		c2 = c1
		goto R
	}
	lQ = lP - lO
	if base.I64_extend_i32_s(c1-an) <= lQ {
		c2 = c1
		goto R
	}
	c2 = an + base.I32_wrap_i64(lQ)
R:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c2
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = lO + base.I64_extend_i32_s(hA-an)
	if uint32(an) <= uint32(hA) {
		goto dB
	}
dC:
	hB = cZ
	goto ds
dq:
	m.StepsLeft = b - 1
	cZ = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= cZ {
		goto dA
	}
	oA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c0 = oA
	hz = oB
	goto dr
dB:
	*(*uint8)(unsafe.Add(a, uint32(an-1))) = uint8(cZ)
	goto dC
N:
	de = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oK = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if de != oK {
		goto dD
	}
	hQ = 0
	lZ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	p6 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e8 = p6 + base.I64_extend_i32_s(hR-hS)
	if base.B2i32(base.B2i32(lZ == 0) == hQ)&base.B2i32(lZ <= e8) == hQ {
		goto dE
	}
	dg = hR
	hT = hS
dF:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dg
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = e8 + base.I64_extend_i32_s(hT-dg)
	hV = -1
dG:
	dj = hV
dH:
	if dj != 48 {
		goto dI
	}
	l6 = o
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oO = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if dk != oO {
		goto dK
	}
	hW = 0
	l7 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	p7 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	hX = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e9 = p7 + base.I64_extend_i32_s(hX-hY)
	if base.B2i32(base.B2i32(l7 == 0) == hW)&base.B2i32(l7 <= e9) == hW {
		goto dL
	}
	dm = hX
	hZ = hY
dM:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dm
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = e9 + base.I64_extend_i32_s(hZ-dm)
	h1 = -1
dN:
	dp = h1
dO:
	mb = l6 - 1
	if dp == 48 {
		l6 = mb
		goto dJ
	}
	h2 = 1
	bc = dp
	bd = h2
	be = h2
	bB = mb
	goto o
du:
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oC = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if c4 != oC {
		goto dP
	}
	hC = 0
	lR = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	p4 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e6 = p4 + base.I64_extend_i32_s(hD-hE)
	if base.B2i32(base.B2i32(lR == 0) == hC)&base.B2i32(lR <= e6) == hC {
		goto dQ
	}
	c6 = hD
	hF = hE
dR:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c6
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = e6 + base.I64_extend_i32_s(hF-c6)
	hH = -1
dS:
	hI = hH
dT:
	ap = hI
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ap != 48 {
		goto dU
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oG = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if c9 != oG {
		goto dV
	}
	hJ = 0
	lV = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	p5 = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	e7 = p5 + base.I64_extend_i32_s(hK-hL)
	if base.B2i32(base.B2i32(lV == 0) == hJ)&base.B2i32(lV <= e7) == hJ {
		goto dW
	}
	db = hK
	hM = hL
dX:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = db
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = e7 + base.I64_extend_i32_s(hM-db)
	hO = -1
dY:
	ap = hO
	goto S
dP:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c4 + 1
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	hI = oD
	goto dT
dZ:
	lS = e6 + 1
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lT = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if lT == 0 {
		c8 = c7
		goto T
	}
	lU = lT - lS
	if base.I64_extend_i32_s(c7-ao) <= lU {
		c8 = c7
		goto T
	}
	c8 = ao + base.I32_wrap_i64(lU)
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = c8
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = lS + base.I64_extend_i32_s(hG-ao)
	if uint32(ao) <= uint32(hG) {
		goto d0
	}
d1:
	hH = c5
	goto dS
dQ:
	m.StepsLeft = b - 1
	c5 = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= c5 {
		goto dZ
	}
	oE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oF = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c6 = oE
	hF = oF
	goto dR
d0:
	*(*uint8)(unsafe.Add(a, uint32(ao-1))) = uint8(c5)
	goto d1
d2:
	bc = ap
	bd = 1
	be = cX
	bB = o
	goto o
dU:
	if ap != 46 {
		goto d2
	}
	hP = 1
	goto N
dV:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c9 + 1
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(c9))))
	ap = oH
	goto S
d3:
	lW = e7 + 1
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	lX = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if lX == 0 {
		dd = dc
		goto U
	}
	lY = lX - lW
	if base.I64_extend_i32_s(dc-aq) <= lY {
		dd = dc
		goto U
	}
	dd = aq + base.I32_wrap_i64(lY)
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dd
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = lW + base.I64_extend_i32_s(hN-aq)
	if uint32(aq) <= uint32(hN) {
		goto d4
	}
d5:
	hO = da
	goto dY
dW:
	m.StepsLeft = b - 1
	da = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= da {
		goto d3
	}
	oI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oJ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	db = oI
	hM = oJ
	goto dX
d4:
	*(*uint8)(unsafe.Add(a, uint32(aq-1))) = uint8(da)
	goto d5
dD:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = de + 1
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(de))))
	dj = oL
	goto dH
d6:
	l3 = e8 + 1
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l4 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if l4 == 0 {
		di = dh
		goto V
	}
	l5 = l4 - l3
	if base.I64_extend_i32_s(dh-ar) <= l5 {
		di = dh
		goto V
	}
	di = ar + base.I32_wrap_i64(l5)
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = di
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = l3 + base.I64_extend_i32_s(hU-ar)
	if uint32(ar) <= uint32(hU) {
		goto d7
	}
d8:
	hV = df
	goto dG
dE:
	m.StepsLeft = b - 1
	df = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= df {
		goto d6
	}
	oM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oN = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dg = oM
	hT = oN
	goto dF
d7:
	*(*uint8)(unsafe.Add(a, uint32(ar-1))) = uint8(df)
	goto d8
dI:
	bc = dj
	bd = hP
	be = 1
	bB = o
	goto o
dK:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dk + 1
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	dp = oP
	goto dO
d9:
	l8 = e9 + 1
	as = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	l9 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if l9 == 0 {
		do = dn
		goto W
	}
	ma = l9 - l8
	if base.I64_extend_i32_s(dn-as) <= ma {
		do = dn
		goto W
	}
	do = as + base.I32_wrap_i64(ma)
W:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = do
	h0 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = l8 + base.I64_extend_i32_s(h0-as)
	if uint32(as) <= uint32(h0) {
		goto ea
	}
eb:
	h1 = dl
	goto dN
dL:
	m.StepsLeft = b - 1
	dl = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= dl {
		goto d9
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dm = oQ
	hZ = oR
	goto dM
ea:
	*(*uint8)(unsafe.Add(a, uint32(as-1))) = uint8(dl)
	goto eb
ec:
	if bf == 0 {
		goto ed
	}
	if 7 < i {
		Q = s
		goto X
	}
	mg = 0
	mh = (mg - i) & 7
	if mh == mg {
		goto ee
	}
	ii = s
	mi = i
	mj = mh
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mk = 1
	ml = mi + mk
	ij = ii << 4
	mm = mj - mk
	if mm != 0 {
		ii = ij
		mi = ml
		mj = mm
		goto ef
	}
	ik = ij
	mn = ml
eg:
	if uint64(i-1) < 7 {
		Q = ik
		goto X
	}
	mo = mn - 8
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mp = mo + 8
	if mp != 0 {
		mo = mp
		goto eh
	}
	Q = 0
X:
	if r&-33 == 80 {
		goto ei
	}
	mr = 0
	qb = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if qb < mr {
		ff = mr
		goto Y
	}
ej:
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = oZ - 1
ek:
	ff = 0
Y:
	if Q == 0 {
		X = base.F64_copysign(float64(0), base.F64_convert_i32_s(e))
		goto b
	}
	if P != 0 {
		goto el
	}
	ms = i
em:
	bD = ms<<2 + ff - 32
	if base.I64_extend_i32_u(0-y) < bD {
		goto en
	}
	if base.I64_extend_i32_s(y-106) <= bD {
		goto eo
	}
	o2 = m.G1
	*(*int32)(unsafe.Add(a, uint32(o2+40))) = 68
	m9 = float64(2.2250738585072014e-308)
	X = base.F64_mul(base.F64_mul(base.F64_convert_i32_s(e), m9), m9)
	goto b
Q:
	goto ec
P:
	if 57 < r {
		goto ep
	}
	bg = h3
eq:
	if i <= 7 {
		goto er
	}
	if uint64(i) <= 13 {
		goto es
	}
	h6 = 0
	h7 = base.B2i32(bg == h6) | base.B2i32(E != h6)
	if h7 != 0 {
		goto et
	}
	mY = base.F64_add(base.F64_mul(K, float64(0.5)), w)
eu:
	if h7 != 0 {
		goto ev
	}
	h8 = 1
ew:
	dq = s
	dr = h8
	fw = mY
	fx = K
Z:
	ds = 1
	dt = dq
	du = P
	dv = dr
	fa = i + 1
	fb = bC
	fy = fw
	fz = fx
	goto dv
ep:
	bg = h5 - 87
	goto eq
er:
	dq = bg + s<<4
	dr = E
	fw = w
	fx = K
	goto Z
es:
	mX = base.F64_mul(K, float64(0.0625))
	dq = s
	dr = E
	fw = base.F64_add(base.F64_mul(base.F64_convert_i32_s(bg), mX), w)
	fx = mX
	goto Z
et:
	mY = w
	goto eu
ev:
	h8 = E
	goto ew
dw:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dw + 1
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	r = oU
	bf = ds
	s = dt
	P = du
	E = dv
	i = fa
	bC = fb
	w = fy
	K = fz
	goto O
ex:
	md = fc + 1
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	me = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if me == 0 {
		dA = dz
		goto aa
	}
	mf = me - md
	if base.I64_extend_i32_s(dz-at) <= mf {
		dA = dz
		goto aa
	}
	dA = at + base.I32_wrap_i64(mf)
aa:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dA
	id = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = md + base.I64_extend_i32_s(id-at)
	if uint32(at) <= uint32(id) {
		goto ey
	}
ez:
	ie = dx
	goto dz
dx:
	m.StepsLeft = b - 1
	dx = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= dx {
		goto ex
	}
	oV = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dy = oV
	ic = oW
	goto dy
ey:
	*(*uint8)(unsafe.Add(a, uint32(at-1))) = uint8(dx)
	goto ez
ed:
	p9 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= p9 {
		goto eA
	}
	if l2 != 0 {
		goto p
	}
eB:
	fd = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fd
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(oX - dC)
	ig = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(ig-dC) <= fd) != 0 {
		goto eC
	}
	ih = dC + base.I32_wrap_i64(fd)
eD:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = ih
p:
	X = base.F64_copysign(float64(0), base.F64_convert_i32_s(e))
	goto b
eA:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dB - 1
	if l2 == 0 {
		goto eB
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dB - 2
	if P == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dB - 3
	goto p
eC:
	ih = ig
	goto eD
ee:
	ik = s
	mn = i
	goto eg
ei:
	m.StepsLeft = b - 1
	mq = Fn1058(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if mq != int64(-9223372036854775807-1) {
		ff = mq
		goto Y
	}
	if l2 != 0 {
		goto eE
	}
	fe = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = fe
	oY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dD = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(oY - dD)
	il = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(il-dD) <= fe) != 0 {
		goto eF
	}
	im = dD + base.I32_wrap_i64(fe)
eG:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = im
	X = float64(0)
	goto b
eE:
	qa = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if 0 <= qa {
		goto ej
	}
	goto ek
eF:
	im = il
	goto eG
el:
	ms = bC
	goto em
en:
	o0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(o0+40))) = 68
	mZ = float64(1.7976931348623157e+308)
	X = base.F64_mul(base.F64_mul(base.F64_convert_i32_s(e), mZ), mZ)
	goto b
eo:
	if 0 <= Q {
		goto eH
	}
	dE = Q
	fg = bD
	fA = w
eI:
	mv = fg + base.I64_extend_i32_u(32-y)
	ir = base.I32_wrap_i64(mv)
	is = 0
	if is < ir {
		goto eJ
	}
	it = is
eK:
	if mv < base.I64_extend_i32_u(p) {
		goto eL
	}
	bh = p
eM:
	if 53 <= uint32(bh) {
		goto eN
	}
	fB = float64(1)
	j = 84 - bh
	if 1024 <= j {
		goto eO
	}
	if -1023 < j {
		a3 = fB
		au = j
		goto f
	}
	m3 = base.F64_mul(fB, float64(2.004168360008973e-292))
	if 4294965304 < uint32(j) {
		goto eP
	}
	iw = -2960
	if uint32(j) <= uint32(iw) {
		goto eQ
	}
	ix = j
eR:
	a3 = base.F64_mul(m3, float64(2.004168360008973e-292))
	au = ix + 1938
f:
	m4 = base.F64_convert_i32_s(e)
	fC = m4
	fD = base.F64_copysign(base.F64_mul(a3, base.F64_reinterpret_i64(base.I64_extend_i32_u(au+1023)<<52)), m4)
eS:
	m5 = float64(0)
	iy = base.B2i32(dE&1 == 0) & (base.B2i32(uint32(bh) < 32) & base.F64_ne(fA, m5))
	if iy != 0 {
		goto eT
	}
	m6 = fA
eU:
	bH = base.F64_sub(base.F64_add(base.F64_mul(fC, m6), base.F64_add(base.F64_mul(fC, base.F64_convert_i32_u(iy|dE)), fD)), fD)
	if base.F64_eq(bH, float64(0)) != 0 {
		goto eV
	}
eW:
	k = base.I32_wrap_i64(fg)
	if 1024 <= k {
		goto eX
	}
	if -1023 < k {
		a4 = bH
		av = k
		goto g
	}
	m8 = base.F64_mul(bH, float64(2.004168360008973e-292))
	if 4294965304 < uint32(k) {
		goto eY
	}
	iB = -2960
	if uint32(k) <= uint32(iB) {
		goto eZ
	}
	iC = k
e0:
	a4 = base.F64_mul(m8, float64(2.004168360008973e-292))
	av = iC + 1938
g:
	X = base.F64_mul(a4, base.F64_reinterpret_i64(base.I64_extend_i32_u(av+1023)<<52))
	goto b
eH:
	in = Q
	mt = bD
	a2 = w
e1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = in << 1
	ip = base.F64_ge(a2, float64(0.5))
	iq = io | ip
	if ip != 0 {
		goto e2
	}
	m0 = a2
e3:
	m1 = base.F64_add(a2, m0)
	mu = mt - 1
	if 0 <= io {
		in = iq
		mt = mu
		a2 = m1
		goto e1
	}
	dE = iq
	fg = mu
	fA = m1
	goto eI
e2:
	m0 = base.F64_add(a2, float64(-1))
	goto e3
eJ:
	it = ir
	goto eK
eL:
	bh = it
	goto eM
eN:
	fC = base.F64_convert_i32_s(e)
	fD = float64(0)
	goto eS
eO:
	m2 = base.F64_mul(fB, float64(8.98846567431158e+307))
	if uint32(j) < 2047 {
		goto e4
	}
	iu = 3069
	if uint32(iu) <= uint32(j) {
		goto e5
	}
	iv = j
e6:
	a3 = base.F64_mul(m2, float64(8.98846567431158e+307))
	au = iv - 2046
	goto f
e4:
	a3 = m2
	au = j - 1023
	goto f
e5:
	iv = iu
	goto e6
eP:
	a3 = m3
	au = j + 969
	goto f
eQ:
	ix = iw
	goto eR
eT:
	m6 = m5
	goto eU
eV:
	o1 = m.G1
	*(*int32)(unsafe.Add(a, uint32(o1+40))) = 68
	goto eW
eX:
	m7 = base.F64_mul(bH, float64(8.98846567431158e+307))
	if uint32(k) < 2047 {
		goto e7
	}
	iz = 3069
	if uint32(iz) <= uint32(k) {
		goto e8
	}
	iA = k
e9:
	a4 = base.F64_mul(m7, float64(8.98846567431158e+307))
	av = iA - 2046
	goto g
e7:
	a4 = m7
	av = k - 1023
	goto g
e8:
	iA = iz
	goto e9
eY:
	a4 = m8
	av = k + 969
	goto g
eZ:
	iC = iB
	goto e0
dk:
	iE = iD - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = iE
	bi = iE
	goto dl
fa:
	mx = fh + 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	my = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if my == 0 {
		dK = dJ
		goto ab
	}
	mz = my - mx
	if base.I64_extend_i32_s(dJ-aw) <= mz {
		dK = dJ
		goto ab
	}
	dK = aw + base.I32_wrap_i64(mz)
ab:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dK
	iK = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = mx + base.I64_extend_i32_s(iK-aw)
	if uint32(aw) <= uint32(iK) {
		goto fb
	}
fc:
	iL = dH
	goto dd
db:
	m.StepsLeft = b - 1
	dH = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= dH {
		goto fa
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	o6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dI = o5
	iJ = o6
	goto dc
fb:
	*(*uint8)(unsafe.Add(a, uint32(aw-1))) = uint8(dH)
	goto fc
fd:
	F = ax
	bj = dF
	aB = g
	aC = 1
	aD = iN
	aW = o
	goto m
c5:
	if ax != 46 {
		goto fd
	}
	dQ = dF
	iU = 1
	dR = iN
	goto w
c6:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dL + 1
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	ax = o8
	goto L
fe:
	mB = fi + 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	mC = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if mC == 0 {
		dP = dO
		goto ac
	}
	mD = mC - mB
	if base.I64_extend_i32_s(dO-ay) <= mD {
		dP = dO
		goto ac
	}
	dP = ay + base.I32_wrap_i64(mD)
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dP
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = mB + base.I64_extend_i32_s(iS-ay)
	if uint32(ay) <= uint32(iS) {
		goto ff
	}
fg:
	iT = dM
	goto c9
c7:
	m.StepsLeft = b - 1
	dM = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= dM {
		goto fe
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dN = o9
	iR = pa
	goto c8
ff:
	*(*uint8)(unsafe.Add(a, uint32(ay-1))) = uint8(dM)
	goto fg
cT:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dS + 1
	pc = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	dX = pc
	goto cX
fh:
	mF = fj + 1
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	mG = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if mG == 0 {
		dW = dV
		goto ad
	}
	mH = mG - mF
	if base.I64_extend_i32_s(dV-az) <= mH {
		dW = dV
		goto ad
	}
	dW = az + base.I32_wrap_i64(mH)
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = dW
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = mF + base.I64_extend_i32_s(iZ-az)
	if uint32(az) <= uint32(iZ) {
		goto fi
	}
fj:
	i0 = dT
	goto cW
cU:
	m.StepsLeft = b - 1
	dT = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= dT {
		goto fh
	}
	pd = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pe = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	dU = pd
	iY = pe
	goto cV
fi:
	*(*uint8)(unsafe.Add(a, uint32(az-1))) = uint8(dT)
	goto fj
cY:
	F = dX
	bj = dQ
	aB = 1
	aC = iU
	aD = dR
	aW = o
	goto m
c0:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dY + 1
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(dY))))
	d3 = pg
	goto c4
fk:
	mK = fk + 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	mL = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if mL == 0 {
		d2 = d1
		goto ae
	}
	mM = mL - mK
	if base.I64_extend_i32_s(d1-aA) <= mM {
		d2 = d1
		goto ae
	}
	d2 = aA + base.I32_wrap_i64(mM)
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d2
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = mK + base.I64_extend_i32_s(i5-aA)
	if uint32(aA) <= uint32(i5) {
		goto fl
	}
fm:
	i6 = dZ
	goto c3
c1:
	m.StepsLeft = b - 1
	dZ = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= dZ {
		goto fk
	}
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d0 = ph
	i4 = pi
	goto c2
fl:
	*(*uint8)(unsafe.Add(a, uint32(aA-1))) = uint8(dZ)
	goto fm
y:
	en = *(*int32)(unsafe.Add(a, uint32(c)))
	if en == 0 {
		goto fn
	}
	jx = 0
	if base.B2i32(v != fu)|base.B2i32(9 < fu)|base.B2i32(fI|base.B2i32(int32(uint32(en)>>(uint(p)%32)) == jx) != 1) == jx {
		goto fo
	}
	if base.I64_extend_i32_u(int32(uint32(bj)>>1)) < v {
		goto fp
	}
	if v < base.I64_extend_i32_s(y-106) {
		goto fq
	}
	if H != 0 {
		goto fr
	}
	ep = bo
fs:
	A = base.I32_wrap_i64(v)
	if base.B2i32(9 <= em)|base.B2i32(17 < v)|base.B2i32(A < em) != 0 {
		goto af
	}
	if v == 9 {
		goto ft
	}
	if v <= 8 {
		goto fu
	}
	jO = p + A*-3 + 27
	jP = *(*int32)(unsafe.Add(a, uint32(c)))
	if int32(uint32(jP)>>(uint(jO)%32)) != 0 {
		goto fv
	}
	jQ = 0
fw:
	if jQ != 0 {
		goto af
	}
	pA = *(*int32)(unsafe.Add(a, uint32(A<<2)+uint32(_consts[4])))
	d = base.F64_mul(base.F64_mul(base.F64_convert_i32_s(e), base.F64_convert_i32_u(jP)), base.F64_convert_i32_s(pA))
	goto a
fx:
	ft = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ft
	pu = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	el = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = base.I64_extend_i32_s(pu - el)
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(jv-el) <= ft) != 0 {
		goto fy
	}
	jw = el + base.I32_wrap_i64(ft)
fz:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = jw
	d = C
	goto a
a1:
	bk = F
	ja = i8
	jb = i9
	G = g
	aE = g
	aF = aB
	z = g
	aG = aC
	aX = aW
	aY = o
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ja&1 != 0 {
		goto fB
	}
	bE = aY + 1
	if z <= 124 {
		goto fC
	}
	if bk == 48 {
		aH = G
		aI = aE
		aJ = aF
		aK = z
		aL = aG
		aZ = aX
		a0 = bE
		goto q
	}
	pl = *(*int32)(unsafe.Add(a, uint32(c)+496))
	*(*int32)(unsafe.Add(a, uint32(c)+496)) = pl | 1
	aH = G
	aI = 1116
	aJ = aF
	aK = z
	aL = aG
	aZ = aX
	a0 = bE
q:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	if d5 != pm {
		goto fD
	}
	jh = 0
	mO = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	qh = *(*int64)(unsafe.Add(a, uint32(l0)+104))
	ji = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	jj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fl = qh + base.I64_extend_i32_s(ji-jj)
	if base.B2i32(base.B2i32(mO == 0) == jh)&base.B2i32(mO <= fl) == jh {
		goto fE
	}
	d7 = ji
	jk = jj
fF:
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = -1
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d7
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = fl + base.I64_extend_i32_s(jk-d7)
	jm = -1
fG:
	aN = jm
fH:
	jn = base.B2i32(aN == 46)
	jo = aN - 48
	if jn|base.B2i32(uint32(jo) < 10) != 0 {
		bk = aN
		ja = jn
		jb = jo
		G = aH
		aE = aI
		aF = aJ
		z = aK
		aG = aL
		aX = aZ
		aY = a0
		goto fA
	}
	ea = aN
	bl = aH
	bm = aI
	jp = aJ
	bn = aK
	eb = aL
	mS = aZ
	a1 = a0
	goto a2
fB:
	if aF != 0 {
		ec = base.B2i32(aG == 0)
		ed = G
		ee = aE
		ef = z
		fo = aX
		fp = aY
		goto a6
	}
	aH = G
	aI = aE
	aJ = 1
	aK = z
	aL = aG
	aZ = aY
	a0 = aY
	goto q
fC:
	if bk == 48 {
		goto fI
	}
	jc = base.I32_wrap_i64(bE)
fJ:
	jd = c + z<<2
	if G != 0 {
		goto fK
	}
	je = jb
fL:
	*(*int32)(unsafe.Add(a, uint32(jd))) = je
	jf = 1
	d4 = G + jf
	pk = base.B2i32(d4 == 9)
	if d4 == 9 {
		goto fM
	}
	jg = d4
fN:
	aH = jg
	aI = jc
	aJ = aF
	aK = pk + z
	aL = jf
	aZ = aX
	a0 = bE
	goto q
fI:
	jc = aE
	goto fJ
fK:
	pj = *(*int32)(unsafe.Add(a, uint32(jd)))
	je = bk + pj*10 - 48
	goto fL
fM:
	jg = 0
	goto fN
fD:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d5 + 1
	pn = int32(*(*uint8)(unsafe.Add(a, uint32(d5))))
	aN = pn
	goto fH
fO:
	mP = fl + 1
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	mQ = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if mQ == 0 {
		d9 = d8
		goto ag
	}
	mR = mQ - mP
	if base.I64_extend_i32_s(d8-aM) <= mR {
		d9 = d8
		goto ag
	}
	d9 = aM + base.I32_wrap_i64(mR)
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+92)) = d9
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = mP + base.I64_extend_i32_s(jl-aM)
	if uint32(aM) <= uint32(jl) {
		goto fP
	}
fQ:
	jm = d6
	goto fG
fE:
	m.StepsLeft = b - 1
	d6 = Fn986(m, l0)
	a = m.M
	b = m.StepsLeft
	if 0 <= d6 {
		goto fO
	}
	po = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	pp = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	d7 = po
	jk = pp
	goto fF
fP:
	*(*uint8)(unsafe.Add(a, uint32(aM-1))) = uint8(d6)
	goto fQ
a3:
	bF = mS
	goto a4
a5:
	m.StepsLeft = b - 1
	mT = Fn1058(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	if mT != int64(-9223372036854775807-1) {
		fn = mT
		goto ah
	}
	if l2 == 0 {
		goto fx
	}
	fm = 0
	qi = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	if qi < fm {
		fn = fm
		goto ah
	}
	pq = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = pq - 1
	fn = fm
ah:
	H = bl
	em = bm
	bo = bn
	v = bF + fn
	fu = a1
	goto y
a7:
	ju = jt
	goto a8
fy:
	jw = jv
	goto fz
fn:
	d = base.F64_copysign(float64(0), base.F64_convert_i32_s(e))
	goto a
fo:
	d = base.F64_mul(base.F64_convert_i32_s(e), base.F64_convert_i32_u(en))
	goto a
fp:
	pv = m.G1
	*(*int32)(unsafe.Add(a, uint32(pv+40))) = 68
	na = float64(1.7976931348623157e+308)
	d = base.F64_mul(base.F64_mul(base.F64_convert_i32_s(e), na), na)
	goto a
fq:
	pw = m.G1
	*(*int32)(unsafe.Add(a, uint32(pw+40))) = 68
	nb = float64(2.2250738585072014e-308)
	d = base.F64_mul(base.F64_mul(base.F64_convert_i32_s(e), nb), nb)
	goto a
fr:
	if H <= 8 {
		goto fR
	}
fS:
	ep = bo + 1
	goto fs
fR:
	jy = c + bo<<2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = (1 - H) & 7
	if jA == 0 {
		goto fT
	}
	jB = jz
	jC = H
	jD = jA
fU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = 1
	jF = jC + jE
	jG = jB * 10
	jH = jD - jE
	if jH != 0 {
		jB = jG
		jC = jF
		jD = jH
		goto fU
	}
	eo = jG
	jI = jF
fV:
	if 7 <= uint32(H-2) {
		goto fW
	}
	jN = eo
fX:
	*(*int32)(unsafe.Add(a, uint32(jy))) = jN
	goto fS
fT:
	eo = jz
	jI = H
	goto fV
fW:
	jJ = eo
	jK = jI - 9
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jL = jJ * 100000000
	jM = jK + 8
	if jM != 0 {
		jJ = jL
		jK = jM
		goto fY
	}
	jN = jL
	goto fX
af:
	eq = ep<<2 + c + 4
	jR = ep + 1
fZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	R = jR - 1
	jS = eq - 4
	pB = *(*int32)(unsafe.Add(a, uint32(eq-8)))
	if pB == 0 {
		eq = jS
		jR = R
		goto fZ
	}
	jT = 0
	er = base.I32_rem_s(A, int32(9))
	if er == jT {
		goto f0
	}
	if v < 0 {
		goto f1
	}
	es = er
f2:
	if R == 0 {
		goto f3
	}
	bp = 0
	et = *(*int32)(unsafe.Add(a, uint32((bp-es)<<2)+uint32(_consts[5])))
	pC = base.I32_div_s(int32(1000000000), et)
	bq = c
	eu = bp
	br = bp
	ev = A
	jV = bp
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = *(*int32)(unsafe.Add(a, uint32(bq)))
	jX = base.I32_div_u_s(jW, et)
	jY = jV + jX
	*(*int32)(unsafe.Add(a, uint32(bq))) = jY
	jZ = base.B2i32(jY == 0) & base.B2i32(eu == br)
	if jZ != 0 {
		goto f5
	}
	bs = br
f6:
	if jZ != 0 {
		goto f7
	}
	bt = ev
f8:
	ew = (jW - jX*et) * pC
	j0 = eu + 1
	if R != j0 {
		bq = bq + 4
		eu = j0
		br = bs
		ev = bt
		jV = ew
		goto f4
	}
	if ew == 0 {
		ex = bs
		ey = R
		ez = bt
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(jS))) = ew
	ex = bs
	ey = R + 1
	ez = bt
ai:
	j1 = ex
	j2 = ey
	j3 = ez - es + 9
f9:
	S = j1
	j4 = j2
	aO = j3
	j5 = jT
ga:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bu = j4
	eA = j5
gb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(aO < 18) == 0 {
		goto gc
	}
gd:
	t = bu
	j6 = bu + 127
	j7 = 0
ge:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = j6 & 127
	j8 = c + T<<2
	qk = int64(*(*uint32)(unsafe.Add(a, uint32(j8))))
	bG = base.I64_extend_i32_u(j7) + qk<<29
	if uint64(bG) < 1000000001 {
		goto gf
	}
	mU = 1000000000
	mV = base.I64_div_u_s(bG, mU)
	fv = bG - mV*mU
	bv = base.I32_wrap_i64(mV)
gg:
	*(*uint32)(unsafe.Add(a, uint32(j8))) = uint32(fv)
	if fv == 0 {
		goto gh
	}
	j9 = t
gi:
	if S == T {
		goto gj
	}
	ka = j9
gk:
	eB = (t - 1) & 127
	if T != eB {
		goto gl
	}
	kb = ka
gm:
	if S != T {
		t = kb
		j6 = T - 1
		j7 = bv
		goto ge
	}
	kc = eA - 29
	if bv == 0 {
		bu = t
		eA = kc
		goto gb
	}
	eC = (S - 1) & 127
	if eC == t {
		goto gn
	}
	kf = t
gp:
	*(*int32)(unsafe.Add(a, uint32(c+eC<<2))) = bv
	S = eC
	j4 = kf
	aO = aO + 9
	j5 = kc
	goto ga
ft:
	px = *(*int32)(unsafe.Add(a, uint32(c)))
	d = base.F64_mul(base.F64_convert_i32_s(e), base.F64_convert_i32_u(px))
	goto a
fu:
	py = *(*int32)(unsafe.Add(a, uint32(c)))
	pz = *(*int32)(unsafe.Add(a, uint32((8-A)<<2)+uint32(_consts[6])))
	d = base.F64_div(base.F64_mul(base.F64_convert_i32_s(e), base.F64_convert_i32_u(py)), base.F64_convert_i32_s(pz))
	goto a
fv:
	jQ = base.B2i32(jO <= 30)
	goto fw
f0:
	j1 = 0
	j2 = R
	j3 = A
	goto f9
f1:
	es = er + 9
	goto f2
f3:
	jU = 0
	ex = jU
	ey = jU
	ez = A
	goto ai
f5:
	bs = (br + 1) & 127
	goto f6
f7:
	bt = ev - 9
	goto f8
gq:
	kg = S
	f = bu
	kh = aO
	ki = eA
gr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = 127
	eE = 2
	kj = 1
	kk = c + (f-kj)&eD<<(uint(eE)%32)
	eF = (f + kj) & eD
	q = kg
	u = kh
	I = ki
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = q & 127
	if f != kl {
		goto gs
	}
	if u == 18 {
		kw = q
		kx = I
		goto ak
	}
r:
	if 27 < u {
		goto gt
	}
	J = 1
gu:
	if q != f {
		goto gv
	}
	ku = base.B2i32(u == 18)
	by = I + J
gw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(uint32(f) < 128) == 0 {
		goto gx
	}
	if u == 18 {
		goto gy
	}
s:
	by = by + J
	goto gw
al:
	goto gq
gc:
	if aO != 18 {
		goto al
	}
	pD = *(*int32)(unsafe.Add(a, uint32(c+S<<2)))
	if 9007198 < uint32(pD) {
		goto al
	}
	goto gd
gf:
	fv = bG
	bv = 0
	goto gg
gh:
	j9 = T
	goto gi
gj:
	ka = t
	goto gk
gl:
	kb = t
	goto gm
gn:
	kd = 2
	ke = c + (t+126)&127<<(uint(kd)%32)
	pE = *(*int32)(unsafe.Add(a, uint32(ke)))
	pF = *(*int32)(unsafe.Add(a, uint32(c+eB<<(uint(kd)%32))))
	*(*int32)(unsafe.Add(a, uint32(ke))) = pE | pF
	kf = eB
	goto gp
am:
	kO = (B + 2) & 127
	if bA != kO {
		goto gz
	}
	fG = L
gA:
	bJ = base.F64_sub(base.F64_add(ni, fG), nj)
	if kD&2147483647 <= aD-2 {
		h = V
		a8 = bJ
		goto an
	}
	eM = base.F64_ge(base.F64_abs(bJ), float64(9.007199254740992e+15))
	if eM != 0 {
		goto gB
	}
	fH = bJ
gC:
	eN = eM + V
	if base.B2i32(pK&(eM^-1|base.B2i32(aR != W))&base.F64_ne(fG, float64(0)) == 0)&base.B2i32(eN+50 <= aD) != 0 {
		h = eN
		a8 = fH
		goto an
	}
	pM = m.G1
	*(*int32)(unsafe.Add(a, uint32(pM+40))) = 68
	h = eN
	a8 = fH
an:
	if 1024 <= h {
		goto gD
	}
	if -1023 < h {
		a9 = a8
		aU = h
		goto h
	}
	nn = base.F64_mul(a8, float64(2.004168360008973e-292))
	if 4294965304 < uint32(h) {
		goto gE
	}
	kR = -2960
	if uint32(h) <= uint32(kR) {
		goto gF
	}
	kS = h
gG:
	a9 = base.F64_mul(nn, float64(2.004168360008973e-292))
	aU = kS + 1938
h:
	d = base.F64_mul(a9, base.F64_reinterpret_i64(base.I64_extend_i32_u(aU+1023)<<52))
	goto a
gH:
	fE = float64(1)
	l = 105 - W
	if 1024 <= l {
		goto gI
	}
	if -1023 < l {
		a6 = fE
		aS = l
		goto i
	}
	nd = base.F64_mul(fE, float64(2.004168360008973e-292))
	if 4294965304 < uint32(l) {
		goto gJ
	}
	kI = -2960
	if uint32(l) <= uint32(kI) {
		goto gK
	}
	kJ = l
gL:
	a6 = base.F64_mul(nd, float64(2.004168360008973e-292))
	aS = kJ + 1938
i:
	ne = base.F64_copysign(base.F64_mul(a6, base.F64_reinterpret_i64(base.I64_extend_i32_u(aS+1023)<<52)), bI)
	fF = float64(1)
	n = 53 - W
	if 1024 <= n {
		goto gM
	}
	if -1023 < n {
		a7 = fF
		aT = n
		goto j
	}
	ng = base.F64_mul(fF, float64(2.004168360008973e-292))
	if 4294965304 < uint32(n) {
		goto gN
	}
	kM = -2960
	if uint32(n) <= uint32(kM) {
		goto gO
	}
	kN = n
gP:
	a7 = base.F64_mul(ng, float64(2.004168360008973e-292))
	aT = kN + 1938
j:
	m.StepsLeft = b - 1
	nh = Fn578(m, bI, base.F64_mul(a7, base.F64_reinterpret_i64(base.I64_extend_i32_u(aT+1023)<<52)))
	a = m.M
	b = m.StepsLeft
	L = nh
	ni = base.F64_add(ne, base.F64_sub(bI, nh))
	nj = ne
	goto am
gQ:
	if eF != U {
		goto gR
	}
	pL = *(*int32)(unsafe.Add(a, uint32(kk)))
	*(*int32)(unsafe.Add(a, uint32(kk))) = pL | 1
	q = U
	u = aP
	I = eH
	goto aj
k:
	kA = (B + 1) & 127
	if aQ == kA {
		goto gS
	}
	bA = aQ
gT:
	pJ = *(*int32)(unsafe.Add(a, uint32(c+kA<<2)))
	a5 = base.F64_convert_i32_s(e)
	bI = base.F64_mul(base.F64_add(base.F64_mul(base.F64_convert_i32_u(bz), float64(1e+09)), base.F64_convert_i32_u(pJ)), a5)
	kD = V + 53
	aR = kD - y
	kE = 0
	if kE < aR {
		goto gU
	}
	kF = kE
gV:
	pK = base.B2i32(aR < p)
	if aR < p {
		goto gW
	}
	W = p
gX:
	if uint32(W) <= 52 {
		goto gH
	}
	L = C
	ni = bI
	nj = C
	goto am
ak:
	ky = (f + 1) & 127
	kz = 2
	*(*int32)(unsafe.Add(a, uint32(c+ky<<(uint(kz)%32)-4))) = 0
	pI = *(*int32)(unsafe.Add(a, uint32(c+f<<(uint(kz)%32))))
	bz = pI
	aQ = ky
	B = kw
	V = kx
	goto k
gs:
	eG = *(*int32)(unsafe.Add(a, uint32(c+kl<<2)))
	if uint32(eG) < 9007199 {
		goto ao
	}
	if eG != 9007199 {
		goto r
	}
	km = (q + 1) & 127
	if km == f {
		goto ao
	}
	pG = *(*int32)(unsafe.Add(a, uint32(c+km<<2)))
	if base.B2i32(u != 18)|base.B2i32(254740991 < uint32(pG)) != 0 {
		goto r
	}
	bz = 9007199
	aQ = f
	B = q
	V = I
	goto k
ao:
	if u != 18 {
		goto r
	}
	bz = eG
	aQ = f
	B = q
	V = I
	goto k
gt:
	J = 9
	goto gu
gv:
	eH = I + J
	kn = -1
	bw = q
	ko = 0
	bx = q
	eI = u
gY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kp = c + bw<<2
	kq = *(*int32)(unsafe.Add(a, uint32(kp)))
	kr = ko + int32(uint32(kq)>>(uint(J)%32))
	*(*int32)(unsafe.Add(a, uint32(kp))) = kr
	ks = base.B2i32(kr == 0) & base.B2i32(bw == bx)
	if ks != 0 {
		goto gZ
	}
	U = bx
g0:
	if ks != 0 {
		goto g1
	}
	aP = eI
g2:
	eJ = kq & int32(int64(kn<<(uint(J)%32))^int64(kn)) * int32(base.Ui32(int32(1000000000))>>(uint(J)%32))
	kt = (bw + 1) & 127
	if kt != f {
		bw = kt
		ko = eJ
		bx = U
		eI = aP
		goto gY
	}
	if eJ != 0 {
		goto gQ
	}
	q = U
	u = aP
	I = eH
	goto aj
gZ:
	U = (bx + 1) & 127
	goto g0
g1:
	aP = eI - 9
	goto g2
gy:
	kw = f
	kx = by
	goto ak
gx:
	eK = *(*int32)(unsafe.Add(a, uint32(c+f&eD<<(uint(eE)%32))))
	if 9007199 <= uint32(eK) {
		goto g3
	}
	if ku == 0 {
		goto s
	}
	kv = eK
g4:
	bz = kv
	aQ = f
	B = f
	V = by
	goto k
g3:
	if eK != 9007199 {
		goto s
	}
	pH = *(*int32)(unsafe.Add(a, uint32(c+eF<<(uint(eE)%32))))
	if base.B2i32(ku == 0)|base.B2i32(254740991 < uint32(pH)) != 0 {
		goto s
	}
	kv = 9007199
	goto g4
gS:
	kB = 2
	kC = (B + kB) & 127
	*(*int32)(unsafe.Add(a, uint32(c+kC<<(uint(kB)%32)-4))) = 0
	bA = kC
	goto gT
gU:
	kF = aR
	goto gV
gW:
	W = kF
	goto gX
gR:
	*(*int32)(unsafe.Add(a, uint32(c+f<<2))) = eJ
	kg = U
	f = eF
	kh = aP
	ki = eH
	goto gr
gI:
	nc = base.F64_mul(fE, float64(8.98846567431158e+307))
	if uint32(l) < 2047 {
		goto g5
	}
	kG = 3069
	if uint32(kG) <= uint32(l) {
		goto g6
	}
	kH = l
g7:
	a6 = base.F64_mul(nc, float64(8.98846567431158e+307))
	aS = kH - 2046
	goto i
g5:
	a6 = nc
	aS = l - 1023
	goto i
g6:
	kH = kG
	goto g7
gJ:
	a6 = nd
	aS = l + 969
	goto i
gK:
	kJ = kI
	goto gL
gM:
	nf = base.F64_mul(fF, float64(8.98846567431158e+307))
	if uint32(n) < 2047 {
		goto g8
	}
	kK = 3069
	if uint32(kK) <= uint32(n) {
		goto g9
	}
	kL = n
ha:
	a7 = base.F64_mul(nf, float64(8.98846567431158e+307))
	aT = kL - 2046
	goto j
g8:
	a7 = nf
	aT = n - 1023
	goto j
g9:
	kL = kK
	goto ha
gN:
	a7 = ng
	aT = n + 969
	goto j
gO:
	kN = kM
	goto gP
gz:
	eL = *(*int32)(unsafe.Add(a, uint32(c+kO<<2)))
	if uint32(eL) <= 499999999 {
		goto hb
	}
	if eL != 500000000 {
		goto hc
	}
	if bA == (B+3)&127 {
		goto hd
	}
	x = base.F64_add(base.F64_mul(a5, float64(0.75)), L)
l:
	if base.F64_ne(base.F64_sub(x, base.F64_trunc(x)), float64(0)) != 0 {
		goto he
	}
	nk = base.F64_add(x, float64(1))
hf:
	if 51 < uint32(W) {
		goto hg
	}
	nl = nk
hh:
	fG = nl
	goto gA
hb:
	if base.B2i32(eL == 0)&base.B2i32((B+3)&127 == bA) != 0 {
		x = L
		goto l
	}
	x = base.F64_add(base.F64_mul(a5, float64(0.25)), L)
	goto l
hc:
	x = base.F64_add(base.F64_mul(a5, float64(0.75)), L)
	goto l
hd:
	x = base.F64_add(base.F64_mul(a5, float64(0.5)), L)
	goto l
he:
	nk = x
	goto hf
hg:
	nl = x
	goto hh
gB:
	fH = base.F64_mul(bJ, float64(0.5))
	goto gC
gD:
	nm = base.F64_mul(a8, float64(8.98846567431158e+307))
	if uint32(h) < 2047 {
		goto hi
	}
	kP = 3069
	if uint32(kP) <= uint32(h) {
		goto hj
	}
	kQ = h
hk:
	a9 = base.F64_mul(nm, float64(8.98846567431158e+307))
	aU = kQ - 2046
	goto h
hi:
	a9 = nm
	aU = h - 1023
	goto h
hj:
	kQ = kP
	goto hk
gE:
	a9 = nn
	aU = h + 969
	goto h
gF:
	kS = kR
	goto gG
}
func Fn1902(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, is, c, x, it, iu, iv, dU, iw, ix, iy, aa, iz, iA, iB, iC int32
	var iD, bF, dV, iE, iF, t, bG, iG, G, i, bH, iH, iI, iJ, bI, bJ int32
	var iK, dW, iL, dX, iM, iN, iO, H, I, bK, dY, A, iP, dZ, au, d0 int32
	var iQ, iR, iS, d1, iT, iU, iV, d2, bL, bM, j, f, d3, iW, av, d4 int32
	var bN, d5, d6, bO, d7, d8, bP, J, bQ, iX, iY, bR, aw, d9, iZ, ax int32
	var ea, ay, eb, az, bS, ec, i0, i1, bT, i2, i3, ed, ee, ef, eg, bU int32
	var eh, i4, i5, ei, ej, i6, y, i7, i8, ek, ab, K, aA, el, aB, bV int32
	var u, em, i9, L, bW, en, eo, ep, eq, bX, er, ja, bY, es, et, jb int32
	var jc, jd, bZ, b0, b1, je, jf, eu, jg, ev, jh, ew, ji, jj, jk, ex int32
	var ey, jl, jm, jn, jo, jp, jq, jr, js, ez, eA, jt, ju, jv, jw, jx int32
	var eB, jy, jz, jA, eC, eD, jB, jC, jD, jE, jF, jG, jH, aC, jI, eE int32
	var eF, jJ, k, jK, eG, eH, jL, eI, b2, jM, ac, aD, jN, b3, jO, jP int32
	var jQ, jR, jS, jT, jU, jV, jW, eJ, jX, eK, eL, eM, eN, jY, eO, eP int32
	var b4, jZ, N, eQ, eR, b5, j0, eS, ad, j1, j2, j3, j4, j5, j6, j7 int32
	var j8, j9, ka, b6, kb, kc, eT, aE, kd, ke, eU, kf, aF, kg, kh, eV int32
	var eW, eX, eY, eZ, e0, ki, B, e1, kj, kk, kl, e2, km, e3, kn, d int32
	var b7, ko, ae, kp, kq, aG, e4, kr, aH, e5, b8, e6, e7, b9, e8, e9 int32
	var ca, O, cb, ks, kt, cc, aI, fa, ku, aJ, fb, aK, fc, aL, cd, fd int32
	var kv, kw, ce, fe, kx, ky, cf, aM, l, aN, ff, cg, ch, kz, kA, kB int32
	var fg, kC, n, kD, fh, fi, kE, fj, ci, kF, af, aO, kG, cj, kH, kI int32
	var kJ, kK, kL, kM, kN, kO, kP, fk, kQ, fl, fm, fn, fo, kR, fp, fq int32
	var ck, kS, fr, kT, fs, kU, cl, cm, ft, fu, P, cn, kV, kW, co, aP int32
	var fv, kX, aQ, fw, aR, fx, aS, cp, fy, kY, kZ, cq, k0, fz, k1, k2 int32
	var fA, k3, v, k4, k5, fB, o, fC, fD, k6, k7, k8, k9, fE, la, lb int32
	var lc, ld, le, lf, lg, lh, fF, li, lj, lk, ll, C, lm, fG, ln, Q int32
	var aT, aU, lo, lp, lq, fH, lr, fI, fJ, cr, fK, ls, fL, fM, fN, cs int32
	var R, lt, fO, lu, lv, lw, p, lx, fP, fQ, ly, fR, ct, lz, ag, aV int32
	var lA, cu, lB, lC, lD, lE, lF, lG, lH, lI, lJ, fS, lK, fT, fU, fV int32
	var fW, lL, fX, fY, cv, lM, fZ, lN, f0, lO, f1, f2, cw, lP, cx, cy int32
	var f3, lQ, f4, f5, f6, lR, cz, cA, S, lS, f7, lT, aW, f8, cB, f9 int32
	var ga, cC, gb, gc, cD, T, cE, lU, lV, cF, aX, gd, lW, aY, ge, aZ int32
	var gf, a0, cG, gg, lX, lY, cH, gh, lZ, z, gi, ah, l3, gj, cI, gk int32
	var gl, U, a1, gm, l4, gn, gp, gq, gr, l5, a2, cJ, l6, l7, a3, a4 int32
	var gs, l8, ai, a5, gt, a6, gu, cK, gv, gw, gx, l9, gy, ma, aj, mb int32
	var cL, mc, gz, md, me, gA, gB, mf, cM, q, ak, cN, cO, a7, mg, mh int32
	var mi, gC, gD, mj, mk, ml, gE, cP, cQ, mm, mn, gF, mo, gG, cR, mp int32
	var r, mq, gH, gI, mr, gJ, cS, ms, al, a8, mt, cT, mu, mv, mw, mx int32
	var my, mz, mA, mB, mC, gK, mD, gL, gM, gN, gO, mE, gP, gQ, cU, mF int32
	var gR, mG, gS, mH, cV, cW, gT, gU, V, cX, mI, mJ, cY, a9, gV, mK int32
	var ba, gW, bb, gX, bc, cZ, gY, mL, mM, c0, mN, gZ, mO, mP, g0, mQ int32
	var mR, mS, W, am, an, bd, be, c1, mT, g1, bf, ao, g2, mU, mV, g3 int32
	var c2, c3, bg, g4, c4, c5, g5, g6, g7, g8, bh, bi, g9, ha, hb, X int32
	var mW, mX, mY, mZ, hc, c6, m0, hd, he, m1, h, m2, hf, w, D, Y int32
	var c7, hg, m3, m4, m5, hh, m6, bj, bk, c8, hi, c9, m7, bl, da, bm int32
	var db, m8, bn, hj, m9, hk, na, bo, dc, hl, dd, de, hm, hn, df, nb int32
	var bp, ho, nc, hp, nd, dg, dh, ne, di, dj, hq, hr, hs, nf, ht, dk int32
	var dl, ap, ng, hu, nh, ni, hv, E, bq, dm, nj, nk, br, bs, hw, nl int32
	var nm, nn, hx, hy, hz, dn, bt, hA, no, hB, do, hC, np, dp, dq, nq int32
	var hD, nr, hE, ns, nt, nu, nv, hF, dr, nw, s, nx, hG, hH, ny, hI int32
	var ds, nz, aq, bu, nA, dt, nB, nC, nD, nE, nF, nG, nH, nI, nJ, hJ int32
	var nK, hK, hL, hM, hN, nL, hO, hP, du, nM, hQ, nN, hR, nO, dv, dw int32
	var hS, hT, Z, dx, nP, nQ, dy, bv, hU, nR, bw, hV, bx, hW, by, dz int32
	var hX, nS, nT, dA, nU, hY, nV, nW, hZ, nX, nY, nZ, bz, n0, n1, bA int32
	var n2, ar, n3, n4, dB, dC, dD, h0, n5, n6, n7, n8, h1, dE, n9, oa int32
	var h2, e, h3, as, dF, h4, h5, at, h6, ob, oc, h7, bB, h8, h9, od int32
	var ia, dG, ib, ic, oe, of, og, oh, oi, oj, id, F, ok, ol, dH, om int32
	var on, oo, ie, op, bC, oq int32
	var dI, ig, or, os, ih, bD, ii, ij, bE, ot, ik, dJ, dK, il, ou, ov int64
	var dL, im, in, dM, dN, ow, ox, oy, io, dO, dP, oz, oA, oB, oC, ip int64
	var dQ, dR, oD, oE, oF, oG, oH, oI, oJ, iq, oK, ir, dS, dT, oL, oM int64
	var oN, oO int64
	_, _, _ = ix, iA, om
	g = 0
	is = m.G0
	c = is - 432
	m.G0 = c
	x = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = x
	if x != 0 {
		goto aq
	}
ar:
	if l1 != 0 {
		goto as
	}
	bF = 8637704
at:
	dI = *(*int64)(unsafe.Add(a, uint32(bF)))
	ig = dI & -4294967296
	if ig == -498216206336 {
		goto au
	}
	if dI&-17179869184 == -532575944704 {
		goto av
	}
	m.StepsLeft = b - 1
	iF = Fn6871(m, l0, bF)
	a = m.M
	b = m.StepsLeft
	t = iF
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = t
	bG = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = bG
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = c + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = iG
	if t == 0 {
		F = g
		goto b
	}
	i = c + 136
	bH = *(*int32)(unsafe.Add(a, uint32(t)))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+4)))
	if iH&16 == 0 {
		H = t
		I = G
		goto d
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+8)))
	if iI&4 != 0 {
		H = t
		I = G
		goto d
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(iJ)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if bJ != 0 {
		goto ax
	}
	if bI != 25380952 {
		goto r
	}
	H = t
	I = G
d:
	*(*int64)(unsafe.Add(a, uint32(c)+332)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 25358704
	bK = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = bK
	dY = c + 340
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = dY
	A = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = A
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = iP
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 180
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = H
	dZ = c + 152
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dZ
	au = 0
	*(*int32)(unsafe.Add(a, uint32(c)+216)) = au
	*(*int64)(unsafe.Add(a, uint32(c)+208)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = 27
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = bK
	d0 = 25361960
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = d0
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = 103079215104
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = c + 324
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = c + 316
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+227)) = au
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = au
	m.StepsLeft = b - 1
	iQ = Fn6680(m, dZ, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = d0
	iR = *(*int32)(unsafe.Add(a, uint32(c)+180))
	iS = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iS
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+208))
	if d1 != 0 {
		goto ay
	}
az:
	iT = *(*int32)(unsafe.Add(a, uint32(c)+152))
	iU = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iU
	if iQ == 0 {
		aE = g
		goto A
	}
	iV = *(*int32)(unsafe.Add(a, uint32(A)))
	d2 = c + 152 | 4
	*(*int32)(unsafe.Add(a, uint32(A))) = d2
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = 8
	bL = 0
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = bK
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 8637788
	bM = c + 192
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = bM
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = iV
	j = *(*int32)(unsafe.Add(a, uint32(c)+332))
	if j != 0 {
		goto aA
	}
	ei = d2
	ej = 0
aB:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = ej
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 2
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 140
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = i6
	y = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = y
	ih = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = ih
	i7 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = i7
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = y
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = ih
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = i8
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 32 | 4
	bD = 0
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25377396
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bD
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bD
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ei
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = A
	if j != 0 {
		goto aC
	}
	eR = bL
aD:
	b5 = 0
	j0 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	eS = Fn1191(m, l0, eR, j0, b5)
	a = m.M
	b = m.StepsLeft
	if eS == b5 {
		ad = b5
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(eS) | -498216206336
	ad = 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 25377396
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	j2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j2
	j3 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	j4 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(j3))) = j4
	j5 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	j6 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j6
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	j8 = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j8
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	ka = *(*int32)(unsafe.Add(a, uint32(c)+144))
	*(*int32)(unsafe.Add(a, uint32(j9))) = ka
	b6 = ad
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 8637672
	kb = *(*int32)(unsafe.Add(a, uint32(c)+156))
	kc = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(kb))) = kc
	eT = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if eT == bM {
		aE = b6
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, eT)
	a = m.M
	b = m.StepsLeft
	aE = b6
A:
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 25358724
	kd = *(*int32)(unsafe.Add(a, uint32(c)+316))
	ke = *(*int32)(unsafe.Add(a, uint32(c)+320))
	*(*int32)(unsafe.Add(a, uint32(kd))) = ke
	eU = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if eU == dY {
		F = aE
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, eU)
	a = m.M
	b = m.StepsLeft
	F = aE
b:
	ok = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ol = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(ok))) = ol
	dH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if dH != 0 {
		goto aF
	}
aG:
	m.G0 = c + 432
	m.StepsLeft = b
	return F
aq:
	it = 8429958
	iu = 8446649
	iv = c + 20
	dU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	iw = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(iw) <= uint32(dU) {
		goto aH
	}
aI:
	ix = 4
	iy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+4))))
	aa = iy + dU*40
	iz = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aa))), uint32(it))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aa)+4)), uint32(iu))
	iA = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aa)+8)), uint32(iv))
	iB = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aa)+32)), uint32(iB))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aa)+24)), uint32(iz))
	iC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(x)+8))))
	iD = iC + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(x)+8)), uint32(iD))
	goto ar
aH:
	m.StepsLeft = b - 1
	Fn5250(m, x)
	a = m.M
	b = m.StepsLeft
	goto aI
aJ:
	ie = 0
	op = m.G0
	bC = op - 16
	m.G0 = bC
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = ie
	*(*int32)(unsafe.Add(a, uint32(bC))) = ie
	m.StepsLeft = b - 1
	oq = Fn10873(m, 8584077, bC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = oq
	base.Wasm_trap_unreachable()
	for {
	}
as:
	bF = l2 + 16
	goto at
au:
	t = base.I32_wrap_i64(dI)
	goto aw
av:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if ig == -532575944704 {
		goto aK
	}
	dV = 8529440
aL:
	*(*int32)(unsafe.Add(a, uint32(c))) = dV
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 0
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = iE
	F = g
	goto b
aK:
	dV = 8480040
	goto aL
r:
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 312 | 4
	eV = 0
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = eV
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 8637788
	eW = 1
	eX = l0 | eW
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = eX
	eY = c + 352
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = eY
	eZ = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = eZ
	*(*int32)(unsafe.Add(a, uint32(c)+320)) = kh
	*(*int32)(unsafe.Add(a, uint32(c)+344)) = 8
	e0 = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e0
	il = -523986010112
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = il
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ki
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = e0
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = il
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 416
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = c + 32
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(eV)
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = eW
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l0
	B = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	e1 = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	kj = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[9])))
	if e1 == kj {
		goto aM
	}
	e2 = e1
aN:
	km = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[10])))
	e3 = km + e2<<3
	*(*int32)(unsafe.Add(a, uint32(e3))) = 669
	*(*int32)(unsafe.Add(a, uint32(e3)+4)) = c + 112
	kn = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	*(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8]))) = kn + 1
aO:
	d = c + 328
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	ko = *(*int32)(unsafe.Add(a, uint32(b7)+12))
	ae = *(*int32)(unsafe.Add(a, uint32(ko-12)))
	if ae == 0 {
		cf = b7
		aM = ae
		goto B
	}
	kp = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if uint32(ae) <= uint32(kp) {
		cf = b7
		aM = ae
		goto B
	}
	kq = *(*int32)(unsafe.Add(a, uint32(c)+336))
	aG = ae - kq
	e4 = c + 352
	if aG == 1 {
		goto aP
	}
aQ:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+8))
	e5 = 1
	if aG == e5 {
		goto aR
	}
	b9 = aG + aH
	if base.B2i32(uint32(b9) < uint32(aG))|base.B2i32(134217727 < uint32(b9)) != 0 {
		ca = 0
		goto C
	}
	e8 = 1
	e9 = 3
	ca = int32(uint32(e8<<(uint(0-base.I32_clz(b9<<(uint(e9)%32)-e8))%32)) >> (uint(e9) % 32))
C:
	O = ca
D:
	if O == 0 {
		goto aS
	}
	kt = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if kt != e4 {
		goto aT
	}
	cc = O
aU:
	m.StepsLeft = b - 1
	aI = Fn163(m, d, cc)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto aV
	}
aW:
	ce = base.B2i32(aI != 0)
E:
	if ce == 0 {
		e = g
		goto a
	}
	fe = *(*int32)(unsafe.Add(a, uint32(c)+136))
	kx = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(kx-12)))
	cf = fe
	aM = ky
B:
	l = c + 424
	aN = c + 40
	if aM != 0 {
		goto aX
	}
	v = cf
aY:
	k4 = *(*int32)(unsafe.Add(a, uint32(v)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	fB = *(*int32)(unsafe.Add(a, uint32(k5)))
	if base.B2i32(uint32(fB) < 25493792)|base.B2i32(25494656 <= uint32(fB)) != 0 {
		goto F
	}
	o = c + 152
	fC = *(*int32)(unsafe.Add(a, uint32(v+24)))
	if fC != 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	k7 = Fn5319(m, v)
	a = m.M
	b = m.StepsLeft
	if k7 != 0 {
		goto a0
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(v)+12))
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(k8-16))))
	if k9&8 == 0 {
		goto s
	}
	fE = *(*int32)(unsafe.Add(a, uint32(v+16)))
	la = *(*int32)(unsafe.Add(a, uint32(fE)))
	lb = *(*int32)(unsafe.Add(a, uint32(la)))
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	if lc != 25489056 {
		goto s
	}
	ld = *(*int32)(unsafe.Add(a, uint32(v+48)))
	if ld == 0 {
		goto s
	}
	le = *(*int32)(unsafe.Add(a, uint32(fE+16)))
	lf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(le)+8))))
	lg = *(*int32)(unsafe.Add(a, uint32(v+32)))
	m.StepsLeft = b - 1
	lh = Fn5317(m, v)
	a = m.M
	b = m.StepsLeft
	fF = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+5)) = uint16(fF)
	li = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(li)
	*(*uint8)(unsafe.Add(a, uint32(o)+7)) = uint8(fF)
	lj = base.I32_div_u_s(lf-lg, lh)
	*(*int32)(unsafe.Add(a, uint32(o))) = lj
t:
	lk = *(*int32)(unsafe.Add(a, uint32(c)+152))
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if ll != 0 {
		goto a1
	}
	C = 0
a2:
	if 268435454 <= uint32(C) {
		goto a3
	}
	Q = c + 312
	aT = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if uint32(aT) < uint32(C) {
		goto a4
	}
	fL = C
a5:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = fL
	fM = 1
a6:
	if fM == 0 {
		e = g
		goto a
	}
	if C == 0 {
		goto F
	}
	fN = 0
	cs = fN
	R = fN
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	m.StepsLeft = b - 1
	fO = Fn1778(m, l0, R, lt)
	a = m.M
	b = m.StepsLeft
	if fO == 0 {
		e = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(fO) | -489626271744
	lu = *(*int32)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	lv = Fn6154(m, lu, l0, R, l)
	a = m.M
	b = m.StepsLeft
	if lv == 0 {
		e = g
		goto a
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	m.StepsLeft = b - 1
	p = Fn1181(m, l0, 2, base.B2i32(lw == 1), 0)
	a = m.M
	b = m.StepsLeft
	if p != 0 {
		goto a8
	}
a9:
	if base.B2i32(p != 0) == 0 {
		e = g
		goto a
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if uint32(fZ) <= uint32(R) {
		goto ba
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c)+332))
	oz = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(lN+cs))) = oz
	f0 = R + 1
	if C != f0 {
		cs = cs + 8
		R = f0
		goto a7
	}
F:
	lO = *(*int32)(unsafe.Add(a, uint32(c)+344))
	f1 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)))
	cw = *(*int32)(unsafe.Add(a, uint32(f2)+16))
	if cw != 0 {
		goto bb
	}
	S = 0
bc:
	lS = *(*int32)(unsafe.Add(a, uint32(c)+336))
	if uint32(lO) < uint32(S+lS) {
		goto bd
	}
	z = f2
	gi = f1
be:
	ah = 0
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if l3&16 == ah {
		aj = ah
		goto e
	}
	gj = *(*int32)(unsafe.Add(a, uint32(z)+4))
	cI = gj & 15
	if cI == 0 {
		aj = ah
		goto e
	}
	gk = *(*int32)(unsafe.Add(a, uint32(z)+16))
	gl = 48
	if gj&gl == gl {
		goto bf
	}
	ai = gk
	a5 = cI
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gt = *(*int32)(unsafe.Add(a, uint32(ai)))
	a6 = ai + a5<<2
	gu = a5
	cK = ai + a5<<1 + 34
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if gt&8 == 0 {
		goto bi
	}
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(cK))))
	gx = 0
	if base.B2i32(gw&24 == gx)|base.B2i32(gw&2 == gx) != 0 {
		goto u
	}
bj:
	l9 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if l9&7 != 4 {
		goto G
	}
u:
	gy = gu - 1
	if gy != 0 {
		a6 = a6 - 4
		gu = gy
		cK = cK - 2
		goto bh
	}
	if gt&16 == 0 {
		aj = ah
		goto e
	}
	ma = *(*int32)(unsafe.Add(a, uint32(ai)+36))
	ai = ma
	a5 = 8
	goto bg
ax:
	if bI == 25380952 {
		H = t
		I = G
		goto d
	}
	iK = *(*int32)(unsafe.Add(a, uint32(bJ)+12))
	if iK != 0 {
		H = t
		I = G
		goto d
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if dW == 0 {
		goto r
	}
	m.StepsLeft = b - 1
	iL = m.T0[dW].(func(*base.Module, int32, int32) int32)(m, l0, i)
	a = m.M
	b = m.StepsLeft
	if iL == 0 {
		F = g
		goto b
	}
	dX = *(*int32)(unsafe.Add(a, uint32(c)+136))
	iM = *(*int32)(unsafe.Add(a, uint32(dX)))
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(iM)+8)))
	if iN&4 == 0 {
		goto r
	}
	iO = *(*int32)(unsafe.Add(a, uint32(bG)))
	H = dX
	I = iO
	goto d
ay:
	m.StepsLeft = b - 1
	Fn1062(m, d1)
	a = m.M
	b = m.StepsLeft
	goto az
bk:
	kf = m.G0
	aF = kf - 16
	m.G0 = aF
	*(*int32)(unsafe.Add(a, uint32(aF)+4)) = eE
	*(*int32)(unsafe.Add(a, uint32(aF))) = u
	m.StepsLeft = b - 1
	kg = Fn10873(m, 8584077, aF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = kg
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	if 9 <= uint32(j) {
		goto bl
	}
	ed = bM
	ee = 0
bm:
	ef = 3
	eg = ed + ee<<(uint(ef)%32)
	bU = eg
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(bU))) = -523986010112
	eh = bU + 8
	if uint32(eh) < uint32(eg+j<<(uint(ef)%32)) {
		bU = eh
		goto bn
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(A)))
	i5 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	ei = i4
	ej = i5 + j
	goto aB
bl:
	f = c + 168
	d3 = c + 192
	if j == 1 {
		goto bo
	}
bp:
	av = *(*int32)(unsafe.Add(a, uint32(f)+8))
	d4 = 1
	if j == d4 {
		goto bq
	}
	bO = j + av
	if base.B2i32(uint32(bO) < uint32(j))|base.B2i32(134217727 < uint32(bO)) != 0 {
		bP = 0
		goto H
	}
	d7 = 1
	d8 = 3
	bP = int32(uint32(d7<<(uint(0-base.I32_clz(bO<<(uint(d8)%32)-d7))%32)) >> (uint(d8) % 32))
H:
	J = bP
I:
	if J == 0 {
		goto br
	}
	iY = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if iY != d3 {
		goto bs
	}
	bR = J
bt:
	m.StepsLeft = b - 1
	aw = Fn163(m, f, bR)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto bu
	}
bv:
	bT = base.B2i32(aw != 0)
J:
	if bT == 0 {
		b6 = g
		goto aE
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	i3 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	ed = i3
	ee = i2
	goto bm
bs:
	m.StepsLeft = b - 1
	ay = Fn163(m, f, J)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto bw
	}
bx:
	bT = base.B2i32(ay != 0)
	goto J
bo:
	iW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if iW == d3 {
		bR = 16
		goto bt
	}
	goto bp
bq:
	if av == 0 {
		bP = d4
		goto H
	}
	if 134217727 < uint32(av) {
		J = 0
		goto I
	}
	bN = 1
	d5 = av << (uint(bN) % 32)
	d6 = d5 << 3
	J = base.B2i32(7 < uint32(bN<<(uint(0-base.I32_clz(d6-bN))%32)-d6)) | d5
	goto I
br:
	bQ = *(*int32)(unsafe.Add(a, uint32(f)))
	if bQ&1 != 0 {
		goto by
	}
	iX = 1
	*(*uint8)(unsafe.Add(a, uint32(bQ)+74)) = uint8(iX)
bz:
	bT = 0
	goto J
by:
	m.StepsLeft = b - 1
	Fn6732(m, bQ&-2)
	a = m.M
	b = m.StepsLeft
	goto bz
bu:
	d9 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	iZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ax = 0
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = ax + d9
	if !(uint32(ea) < uint32(d9+iZ<<3)) {
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = bR
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = aw
		goto bv
	}
	or = *(*int64)(unsafe.Add(a, uint32(ea)))
	*(*int64)(unsafe.Add(a, uint32(ax+aw))) = or
	ax = ax + 8
	goto bA
bw:
	eb = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = 0
	bS = eb
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ec = az + eb
	i0 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if !(uint32(ec) < uint32(bS+i0<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, bS)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(f)+16)) = J
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = ay
		goto bx
	}
	os = *(*int64)(unsafe.Add(a, uint32(ec)))
	*(*int64)(unsafe.Add(a, uint32(az+ay))) = os
	i1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	az = az + 8
	bS = i1
	goto bB
aC:
	ek = c + 48
	ab = c + 104
	K = c + 148
	aA = c + 424
	el = 0
	aB = el
	bV = el
	u = bL
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = *(*int32)(unsafe.Add(a, uint32(c)+332))
	if uint32(aB) < uint32(em) {
		goto bD
	}
	jH = m.G0
	aC = jH - 16
	m.G0 = aC
	*(*int32)(unsafe.Add(a, uint32(aC)+4)) = em
	*(*int32)(unsafe.Add(a, uint32(aC))) = aB
	m.StepsLeft = b - 1
	jI = Fn10873(m, 8584077, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = jI
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	eR = N
	goto aD
f:
	eQ = aB + 1
	if j != eQ {
		aB = eQ
		bV = bV + 4
		u = N
		goto bC
	}
	goto bE
c:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if uint32(eE) <= uint32(u) {
		goto bk
	}
	eF = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+172))
	m.StepsLeft = b - 1
	k = Fn1181(m, l0, 2, 0, eF)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto bF
	}
bG:
	if base.B2i32(k != 0) == 0 {
		ad = eF
		goto o
	}
	N = u + 1
	goto f
bH:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
bD:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+328))
	L = *(*int32)(unsafe.Add(a, uint32(i9+bV)))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = L
	if L&1 != 0 {
		goto bI
	}
	eo = L & 6
	if eo != 0 {
		goto bJ
	}
	ep = L
bK:
	if eo != 0 {
		goto bL
	}
	ii = -489626271744
bM:
	eq = ep
	ij = ii
bN:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = ij | base.I64_extend_i32_u(eq)
	bX = *(*int32)(unsafe.Add(a, uint32(c)+136))
	er = *(*int32)(unsafe.Add(a, uint32(bX)))
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(er)+4)))
	if ja&16 != 0 {
		goto bO
	}
	jr = *(*int32)(unsafe.Add(a, uint32(er)))
	js = *(*int32)(unsafe.Add(a, uint32(jr)))
	ez = *(*int32)(unsafe.Add(a, uint32(js)+20))
	if ez != 0 {
		goto bP
	}
bQ:
	m.StepsLeft = b - 1
	jt = Fn7007(m, l0, i, K, ek)
	a = m.M
	b = m.StepsLeft
	if jt != 0 {
		goto K
	}
g:
	ad = 0
	goto o
bI:
	bW = 0
	m.StepsLeft = b - 1
	en = Fn1778(m, l0, int32(uint32(L)>>1), bW)
	a = m.M
	b = m.StepsLeft
	if en == bW {
		ad = bW
		goto o
	}
	eq = en
	ij = -489626271744
	goto bN
bJ:
	ep = L ^ 4
	goto bK
bL:
	ii = -485331304448
	goto bM
bO:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if bY&1 == 0 {
		goto L
	}
	es = int32(uint32(bY) >> 1)
	et = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	jb = *(*int32)(unsafe.Add(a, uint32(et-12)))
	if uint32(jb) <= uint32(es) {
		goto L
	}
	bE = *(*int64)(unsafe.Add(a, uint32(et+es<<3)))
	jc = base.B2i32(bE&-4294967296 == -506806140928)
	if jc&base.B2i32(base.I32_wrap_i64(bE) != 1) != 0 {
		goto bH
	}
	if bE&-4294967296 != -506806140928 {
		*(*int64)(unsafe.Add(a, uint32(c)+104)) = bE
		goto c
	}
L:
	m.StepsLeft = b - 1
	Fn6985(m, c+24, bX, l0, bY)
	a = m.M
	b = m.StepsLeft
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if jd == 0 {
		N = u
		goto f
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bZ&2 == 0 {
		N = u
		goto f
	}
	if bZ&24 == 0 {
		goto bR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = y
	jh = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c + 416
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = jh
	ew = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = base.I64_extend_i32_u(ew) | -498216206336
	ji = *(*int32)(unsafe.Add(a, uint32(ew)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	ex = *(*int32)(unsafe.Add(a, uint32(jk)+20))
	if ex != 0 {
		goto bS
	}
bT:
	m.StepsLeft = b - 1
	jl = Fn6978(m, l0, i, aA, K, ab)
	a = m.M
	b = m.StepsLeft
	jm = *(*int32)(unsafe.Add(a, uint32(c)+416))
	jn = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(jm))) = jn
	if jl != 0 {
		goto c
	}
	goto g
bR:
	b0 = int32(uint32(bZ) >> 8)
	b1 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	je = *(*int32)(unsafe.Add(a, uint32(b1)))
	jf = *(*int32)(unsafe.Add(a, uint32(je)+4))
	eu = int32(uint32(jf)>>6) & 31
	if uint32(b0) < uint32(eu) {
		goto bU
	}
	jg = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	ev = jg + (b0-eu)<<3
bV:
	ot = *(*int64)(unsafe.Add(a, uint32(ev)))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = ot
	goto c
bU:
	ev = b1 + b0<<3 + 16
	goto bV
bW:
	m.StepsLeft = b - 1
	jo = m.T0[ey].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, aA, K, ab)
	a = m.M
	b = m.StepsLeft
	jp = *(*int32)(unsafe.Add(a, uint32(c)+416))
	jq = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(jp))) = jq
	if jo != 0 {
		goto c
	}
	goto g
bS:
	ey = *(*int32)(unsafe.Add(a, uint32(ex)+12))
	if ey != 0 {
		goto bW
	}
	goto bT
K:
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if jv == 0 {
		N = u
		goto f
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if jw&8 == 0 {
		N = u
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+416)) = y
	jx = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = c + 416
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = jx
	eB = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = base.I64_extend_i32_u(eB) | -498216206336
	jy = *(*int32)(unsafe.Add(a, uint32(eB)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)))
	eC = *(*int32)(unsafe.Add(a, uint32(jA)+20))
	if eC != 0 {
		goto bX
	}
bY:
	m.StepsLeft = b - 1
	jB = Fn6978(m, l0, i, aA, K, ab)
	a = m.M
	b = m.StepsLeft
	jC = *(*int32)(unsafe.Add(a, uint32(c)+416))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(jC))) = jD
	if jB != 0 {
		goto c
	}
	goto g
bZ:
	m.StepsLeft = b - 1
	ju = m.T0[eA].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, i, K, ek)
	a = m.M
	b = m.StepsLeft
	if ju == 0 {
		goto g
	}
	goto K
bP:
	eA = *(*int32)(unsafe.Add(a, uint32(ez)+20))
	if eA != 0 {
		goto bZ
	}
	goto bQ
b0:
	m.StepsLeft = b - 1
	jE = m.T0[eD].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, aA, K, ab)
	a = m.M
	b = m.StepsLeft
	jF = *(*int32)(unsafe.Add(a, uint32(c)+416))
	jG = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jG
	if jE != 0 {
		goto c
	}
	goto g
bX:
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+12))
	if eD != 0 {
		goto b0
	}
	goto bY
bF:
	jK = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eG = jK - 16
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	if 3 <= uint32(eH) {
		goto b1
	}
	eK = eG
b2:
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = 2
	eL = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dJ = *(*int64)(unsafe.Add(a, uint32(c+120)))
	*(*int64)(unsafe.Add(a, uint32(eL))) = dJ
	if uint64(dJ) < 18446743571198377984 {
		goto M
	}
	eM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dJ)&-1048576)))
	if eM == 0 {
		goto M
	}
	eN = 1
	jY = *(*int32)(unsafe.Add(a, uint32(eL-16)))
	m.StepsLeft = b - 1
	Fn1174(m, eM, k, eN, int32(uint32(jY)>>21), eN)
	a = m.M
	b = m.StepsLeft
M:
	eO = *(*int32)(unsafe.Add(a, uint32(k)+12))
	dK = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(eO)+8)) = dK
	if uint64(dK) < 18446743571198377984 {
		goto N
	}
	eP = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dK)&-1048576)))
	if eP == 0 {
		goto N
	}
	b4 = 1
	jZ = *(*int32)(unsafe.Add(a, uint32(eO-16)))
	m.StepsLeft = b - 1
	Fn1174(m, eP, k, b4, int32(uint32(jZ)>>21)+b4, b4)
	a = m.M
	b = m.StepsLeft
N:
	*(*int64)(unsafe.Add(a, uint32(jJ+u<<3))) = base.I64_extend_i32_u(k) | -498216206336
	goto bG
b1:
	jL = m.G1
	eI = eH - 2
	b2 = 16
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jM = *(*int32)(unsafe.Add(a, uint32(k)+12))
	ik = *(*int64)(unsafe.Add(a, uint32(jM+b2)))
	if uint64(ik) < 18446743571198377984 {
		goto h
	}
	ac = base.I32_wrap_i64(ik)
	aD = ac & -1048576
	jN = *(*int32)(unsafe.Add(a, uint32(aD)))
	if jN != 0 {
		goto h
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	jO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b3)+8))))
	if jO == 0 {
		goto h
	}
	jP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aD+int32(uint32(ac)>>6)&16380-192)))))
	if int32(uint32(jP)>>(uint(int32(uint32(ac)>>3))%32))&1 != 0 {
		goto h
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(b3)+16)))
	if jQ == 1 {
		goto b4
	}
b5:
	jU = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(ac&-4096)+4)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, jU, ac, jW)
	a = m.M
	b = m.StepsLeft
h:
	eJ = eI - 1
	if eJ != 0 {
		eI = eJ
		b2 = b2 + 8
		goto b3
	}
	jX = *(*int32)(unsafe.Add(a, uint32(k)+12))
	eK = jX - 16
	goto b2
b4:
	jR = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+68))
	jT = *(*int32)(unsafe.Add(a, uint32(jL+172)))
	if jS != jT {
		goto h
	}
	goto b5
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 0
	goto aO
aM:
	m.StepsLeft = b - 1
	kk = Fn11146(m, B+5184, 8)
	a = m.M
	b = m.StepsLeft
	if kk == 0 {
		goto b6
	}
	kl = *(*int32)(unsafe.Add(a, uint32(B)+uint32(_consts[8])))
	e2 = kl
	goto aN
a:
	h3 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if h3 == 0 {
		goto v
	}
	as = *(*int32)(unsafe.Add(a, uint32(h3)+112))
	dF = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[8])))
	if dF == 0 {
		goto v
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[10])))
	h5 = dF << 3
	at = h4
	h6 = h5
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ob = *(*int32)(unsafe.Add(a, uint32(at)))
	if ob != 669 {
		goto O
	}
	oc = *(*int32)(unsafe.Add(a, uint32(at+4)))
	if oc != c+112 {
		goto O
	}
	h7 = at + 8
	if uint32(h7) < uint32(h4+h5) {
		goto b8
	}
	dG = dF
b9:
	if dG == 0 {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[8]))) = dG - 1
v:
	oe = *(*int32)(unsafe.Add(a, uint32(c)+416))
	of = *(*int32)(unsafe.Add(a, uint32(c)+420))
	*(*int32)(unsafe.Add(a, uint32(oe))) = of
	og = *(*int32)(unsafe.Add(a, uint32(c)+32))
	oh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(og))) = oh
	*(*int32)(unsafe.Add(a, uint32(c)+312)) = 8637672
	oi = *(*int32)(unsafe.Add(a, uint32(c)+316))
	oj = *(*int32)(unsafe.Add(a, uint32(c)+320))
	*(*int32)(unsafe.Add(a, uint32(oi))) = oj
	id = *(*int32)(unsafe.Add(a, uint32(c)+332))
	if id == eY {
		F = e
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, id)
	a = m.M
	b = m.StepsLeft
	F = e
	goto b
aT:
	m.StepsLeft = b - 1
	aK = Fn163(m, d, O)
	a = m.M
	b = m.StepsLeft
	if aK != 0 {
		goto ca
	}
cb:
	ce = base.B2i32(aK != 0)
	goto E
aP:
	kr = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if kr == e4 {
		cc = 16
		goto aU
	}
	goto aQ
aR:
	if aH == 0 {
		ca = e5
		goto C
	}
	if 134217727 < uint32(aH) {
		O = 0
		goto D
	}
	b8 = 1
	e6 = aH << (uint(b8) % 32)
	e7 = e6 << 3
	O = base.B2i32(7 < uint32(b8<<(uint(0-base.I32_clz(e7-b8))%32)-e7)) | e6
	goto D
aS:
	cb = *(*int32)(unsafe.Add(a, uint32(d)))
	if cb&1 != 0 {
		goto cc
	}
	ks = 1
	*(*uint8)(unsafe.Add(a, uint32(cb)+74)) = uint8(ks)
cd:
	ce = 0
	goto E
cc:
	m.StepsLeft = b - 1
	Fn6732(m, cb&-2)
	a = m.M
	b = m.StepsLeft
	goto cd
aV:
	fa = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aJ = 0
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = aJ + fa
	if !(uint32(fb) < uint32(fa+ku<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = cc
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aI
		goto aW
	}
	ou = *(*int64)(unsafe.Add(a, uint32(fb)))
	*(*int64)(unsafe.Add(a, uint32(aJ+aI))) = ou
	aJ = aJ + 8
	goto ce
ca:
	fc = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = 0
	cd = fc
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = aL + fc
	kv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(fd) < uint32(cd+kv<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, cd)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = O
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aK
		goto cb
	}
	ov = *(*int64)(unsafe.Add(a, uint32(fd)))
	*(*int64)(unsafe.Add(a, uint32(aL+aK))) = ov
	kw = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aL = aL + 8
	cd = kw
	goto cf
i:
	dE = 0
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	oa = *(*int32)(unsafe.Add(a, uint32(c)+332))
	m.StepsLeft = b - 1
	h2 = Fn1191(m, l0, n9, oa, dE)
	a = m.M
	b = m.StepsLeft
	if h2 == dE {
		e = dE
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(h2) | -498216206336
	e = 1
	goto a
P:
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+96))
	n6 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(n5))) = n6
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 25377500
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+160))
	*(*int32)(unsafe.Add(a, uint32(n7))) = n8
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+168))
	if hc != h1 {
		goto cg
	}
ch:
	if h0 != 0 {
		goto i
	}
	e = 0
	goto a
w:
	*(*int32)(unsafe.Add(a, uint32(dB))) = dC
	h0 = dD
	goto P
j:
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+140))
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	dB = n3
	dC = n4
	dD = ar
	goto w
ci:
	ar = 0
	goto j
cj:
	n1 = m.G0
	bA = n1 - 16
	m.G0 = bA
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = hA
	*(*int32)(unsafe.Add(a, uint32(bA))) = bt
	m.StepsLeft = b - 1
	n2 = Fn10873(m, 8584077, bA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = n2
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	nZ = m.G0
	bz = nZ - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = fZ
	*(*int32)(unsafe.Add(a, uint32(bz))) = R
	m.StepsLeft = b - 1
	n0 = Fn10873(m, 8584077, bz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = n0
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	ff = 0
	cg = ff
	ch = ff
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = *(*int32)(unsafe.Add(a, uint32(c)+136))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+12))
	dL = *(*int64)(unsafe.Add(a, uint32(kA+ch)))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = dL
	im = dL & -4294967296
	if base.B2i32(base.I32_wrap_i64(dL) != 1)&base.B2i32(im == -506806140928) != 0 {
		goto ck
	}
	if im != -506806140928 {
		goto cm
	}
cn:
	fA = cg + 1
	if aM != fA {
		cg = fA
		ch = ch + 8
		goto cl
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+136))
	v = k3
	goto aY
cm:
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	m.StepsLeft = b - 1
	fg = Fn1778(m, l0, cg, kB)
	a = m.M
	b = m.StepsLeft
	if fg == 0 {
		e = g
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(fg) | -489626271744
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	m.StepsLeft = b - 1
	n = Fn1181(m, l0, 2, base.B2i32(kC == 1), 0)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto co
	}
cp:
	if base.B2i32(n != 0) == 0 {
		e = g
		goto a
	}
	fr = *(*int32)(unsafe.Add(a, uint32(c)+336))
	kT = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if fr == kT {
		goto cq
	}
	fz = fr
cr:
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+332))
	oy = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(k1+fz<<3))) = oy
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = k2 + 1
	goto cn
co:
	kD = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fh = kD - 16
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	if 3 <= uint32(fi) {
		goto cs
	}
	fl = fh
ct:
	*(*int32)(unsafe.Add(a, uint32(fl)+4)) = 2
	fm = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dM = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(fm))) = dM
	if uint64(dM) < 18446743571198377984 {
		goto Q
	}
	fn = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dM)&-1048576)))
	if fn == 0 {
		goto Q
	}
	fo = 1
	kR = *(*int32)(unsafe.Add(a, uint32(fm-16)))
	m.StepsLeft = b - 1
	Fn1174(m, fn, n, fo, int32(uint32(kR)>>21), fo)
	a = m.M
	b = m.StepsLeft
Q:
	fp = *(*int32)(unsafe.Add(a, uint32(n)+12))
	dN = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(fp)+8)) = dN
	if uint64(dN) < 18446743571198377984 {
		goto R
	}
	fq = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dN)&-1048576)))
	if fq == 0 {
		goto R
	}
	ck = 1
	kS = *(*int32)(unsafe.Add(a, uint32(fp-16)))
	m.StepsLeft = b - 1
	Fn1174(m, fq, n, ck, int32(uint32(kS)>>21)+ck, ck)
	a = m.M
	b = m.StepsLeft
R:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(n) | -498216206336
	goto cp
cs:
	kE = m.G1
	fj = fi - 2
	ci = 16
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kF = *(*int32)(unsafe.Add(a, uint32(n)+12))
	in = *(*int64)(unsafe.Add(a, uint32(kF+ci)))
	if uint64(in) < 18446743571198377984 {
		goto k
	}
	af = base.I32_wrap_i64(in)
	aO = af & -1048576
	kG = *(*int32)(unsafe.Add(a, uint32(aO)))
	if kG != 0 {
		goto k
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	kH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cj)+8))))
	if kH == 0 {
		goto k
	}
	kI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO+int32(uint32(af)>>6)&16380-192)))))
	if int32(uint32(kI)>>(uint(int32(uint32(af)>>3))%32))&1 != 0 {
		goto k
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(cj)+16)))
	if kJ == 1 {
		goto cv
	}
cw:
	kN = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(af&-4096)+4)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, kN, af, kP)
	a = m.M
	b = m.StepsLeft
k:
	fk = fj - 1
	if fk != 0 {
		fj = fk
		ci = ci + 8
		goto cu
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	fl = kQ - 16
	goto ct
cv:
	kK = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+68))
	kM = *(*int32)(unsafe.Add(a, uint32(kE+172)))
	if kL != kM {
		goto k
	}
	goto cw
cq:
	fs = c + 352
	kU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if kU == fs {
		co = 16
		goto cx
	}
	cl = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cl == 0 {
		goto cy
	}
	if 134217727 < uint32(cl) {
		P = 0
		goto S
	}
	cm = 1
	ft = cl << (uint(cm) % 32)
	fu = ft << 3
	P = base.B2i32(7 < uint32(cm<<(uint(0-base.I32_clz(fu-cm))%32)-fu)) | ft
S:
	if P == 0 {
		goto cz
	}
	kW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if kW != fs {
		goto cA
	}
	co = P
cx:
	m.StepsLeft = b - 1
	aP = Fn163(m, d, co)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		goto cB
	}
cC:
	cq = base.B2i32(aP != 0)
T:
	if cq == 0 {
		e = g
		goto a
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+336))
	fz = k0
	goto cr
cA:
	m.StepsLeft = b - 1
	aR = Fn163(m, d, P)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		goto cD
	}
cE:
	cq = base.B2i32(aR != 0)
	goto T
cy:
	P = 1
	goto S
cz:
	cn = *(*int32)(unsafe.Add(a, uint32(d)))
	if cn&1 != 0 {
		goto cF
	}
	kV = 1
	*(*uint8)(unsafe.Add(a, uint32(cn)+74)) = uint8(kV)
cG:
	cq = 0
	goto T
cF:
	m.StepsLeft = b - 1
	Fn6732(m, cn&-2)
	a = m.M
	b = m.StepsLeft
	goto cG
cB:
	fv = *(*int32)(unsafe.Add(a, uint32(d)+4))
	kX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aQ = 0
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = aQ + fv
	if !(uint32(fw) < uint32(fv+kX<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = co
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aP
		goto cC
	}
	ow = *(*int64)(unsafe.Add(a, uint32(fw)))
	*(*int64)(unsafe.Add(a, uint32(aQ+aP))) = ow
	aQ = aQ + 8
	goto cH
cD:
	fx = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = 0
	cp = fx
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = aS + fx
	kY = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(fy) < uint32(cp+kY<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, cp)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = P
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
		goto cE
	}
	ox = *(*int64)(unsafe.Add(a, uint32(fy)))
	*(*int64)(unsafe.Add(a, uint32(aS+aR))) = ox
	kZ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = aS + 8
	cp = kZ
	goto cI
aZ:
	fD = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+5)) = uint16(fD)
	k6 = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(k6)
	*(*int32)(unsafe.Add(a, uint32(o))) = fC
	*(*uint8)(unsafe.Add(a, uint32(o)+7)) = uint8(fD)
	goto t
a0:
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto t
s:
	*(*int64)(unsafe.Add(a, uint32(o))) = 4294967296
	goto t
a1:
	C = lk
	goto a2
a3:
	lm = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	fG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = lm + fG
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, 0, fG)
	a = m.M
	b = m.StepsLeft
	ln = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = ln - 1
	e = g
	goto a
a4:
	aU = C - aT
	lo = *(*int32)(unsafe.Add(a, uint32(Q)+32))
	if uint32(lo-aT) < uint32(aU) {
		goto cJ
	}
	fH = aT
cK:
	lr = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	fI = 3
	fJ = lr + fH<<(uint(fI)%32)
	cr = fJ
cL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(cr))) = -523986010112
	fK = cr + 8
	if uint32(fK) < uint32(fJ+aU<<(uint(fI)%32)) {
		cr = fK
		goto cL
	}
	ls = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	fL = ls + aU
	goto a5
cJ:
	m.StepsLeft = b - 1
	lp = Fn162(m, c+328, aU)
	a = m.M
	b = m.StepsLeft
	if lp != 0 {
		lq = *(*int32)(unsafe.Add(a, uint32(Q)+24))
		fH = lq
		goto cK
	}
	fM = 0
	goto a6
a8:
	lx = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fP = lx - 16
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+4))
	if 3 <= uint32(fQ) {
		goto cM
	}
	fT = fP
cN:
	*(*int32)(unsafe.Add(a, uint32(fT)+4)) = 2
	fU = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dO = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(fU))) = dO
	if uint64(dO) < 18446743571198377984 {
		goto U
	}
	fV = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dO)&-1048576)))
	if fV == 0 {
		goto U
	}
	fW = 1
	lL = *(*int32)(unsafe.Add(a, uint32(fU-16)))
	m.StepsLeft = b - 1
	Fn1174(m, fV, p, fW, int32(uint32(lL)>>21), fW)
	a = m.M
	b = m.StepsLeft
U:
	fX = *(*int32)(unsafe.Add(a, uint32(p)+12))
	dP = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(fX)+8)) = dP
	if uint64(dP) < 18446743571198377984 {
		goto V
	}
	fY = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dP)&-1048576)))
	if fY == 0 {
		goto V
	}
	cv = 1
	lM = *(*int32)(unsafe.Add(a, uint32(fX-16)))
	m.StepsLeft = b - 1
	Fn1174(m, fY, p, cv, int32(uint32(lM)>>21)+cv, cv)
	a = m.M
	b = m.StepsLeft
V:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(p) | -498216206336
	goto a9
cM:
	ly = m.G1
	fR = fQ - 2
	ct = 16
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = *(*int32)(unsafe.Add(a, uint32(p)+12))
	io = *(*int64)(unsafe.Add(a, uint32(lz+ct)))
	if uint64(io) < 18446743571198377984 {
		goto l
	}
	ag = base.I32_wrap_i64(io)
	aV = ag & -1048576
	lA = *(*int32)(unsafe.Add(a, uint32(aV)))
	if lA != 0 {
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(aV)+32))
	lB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cu)+8))))
	if lB == 0 {
		goto l
	}
	lC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aV+int32(uint32(ag)>>6)&16380-192)))))
	if int32(uint32(lC)>>(uint(int32(uint32(ag)>>3))%32))&1 != 0 {
		goto l
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(cu)+16)))
	if lD == 1 {
		goto cP
	}
cQ:
	lH = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(ag&-4096)+4)))
	lJ = *(*int32)(unsafe.Add(a, uint32(lI<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, lH, ag, lJ)
	a = m.M
	b = m.StepsLeft
l:
	fS = fR - 1
	if fS != 0 {
		fR = fS
		ct = ct + 8
		goto cO
	}
	lK = *(*int32)(unsafe.Add(a, uint32(p)+12))
	fT = lK - 16
	goto cN
cP:
	lE = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+68))
	lG = *(*int32)(unsafe.Add(a, uint32(ly+172)))
	if lF != lG {
		goto l
	}
	goto cQ
bb:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if lP&16 == 0 {
		goto cR
	}
	cx = 0
	cy = cw
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(cy)+40))
	if f3 != 0 {
		goto cT
	}
	f4 = 8
	f5 = cx + f4
	f6 = *(*int32)(unsafe.Add(a, uint32(cy)+36))
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(f6))))
	if lR&16 != 0 {
		cx = f5
		cy = f6
		goto cS
	}
	cz = f5
	cA = f4
W:
	S = cz + cA
	goto bc
cR:
	cz = 0
	cA = 8
	goto W
cT:
	lQ = *(*int32)(unsafe.Add(a, uint32(f3)+28))
	cz = cx
	cA = lQ
	goto W
bd:
	f7 = c + 352
	if S == 1 {
		goto cU
	}
cV:
	aW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	f8 = 1
	if S == f8 {
		goto cW
	}
	cC = S + aW
	if base.B2i32(uint32(cC) < uint32(S))|base.B2i32(134217727 < uint32(cC)) != 0 {
		cD = 0
		goto X
	}
	gb = 1
	gc = 3
	cD = int32(uint32(gb<<(uint(0-base.I32_clz(cC<<(uint(gc)%32)-gb))%32)) >> (uint(gc) % 32))
X:
	T = cD
Y:
	if T == 0 {
		goto cX
	}
	lV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if lV != f7 {
		goto cY
	}
	cF = T
cZ:
	m.StepsLeft = b - 1
	aX = Fn163(m, d, cF)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		goto c0
	}
c1:
	cH = base.B2i32(aX != 0)
Z:
	if cH == 0 {
		goto c2
	}
	gh = *(*int32)(unsafe.Add(a, uint32(c)+136))
	lZ = *(*int32)(unsafe.Add(a, uint32(gh)))
	z = lZ
	gi = gh
	goto be
cY:
	m.StepsLeft = b - 1
	aZ = Fn163(m, d, T)
	a = m.M
	b = m.StepsLeft
	if aZ != 0 {
		goto c3
	}
c4:
	cH = base.B2i32(aZ != 0)
	goto Z
cU:
	lT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if lT == f7 {
		cF = 16
		goto cZ
	}
	goto cV
cW:
	if aW == 0 {
		cD = f8
		goto X
	}
	if 134217727 < uint32(aW) {
		T = 0
		goto Y
	}
	cB = 1
	f9 = aW << (uint(cB) % 32)
	ga = f9 << 3
	T = base.B2i32(7 < uint32(cB<<(uint(0-base.I32_clz(ga-cB))%32)-ga)) | f9
	goto Y
cX:
	cE = *(*int32)(unsafe.Add(a, uint32(d)))
	if cE&1 != 0 {
		goto c5
	}
	lU = 1
	*(*uint8)(unsafe.Add(a, uint32(cE)+74)) = uint8(lU)
c6:
	cH = 0
	goto Z
c5:
	m.StepsLeft = b - 1
	Fn6732(m, cE&-2)
	a = m.M
	b = m.StepsLeft
	goto c6
c0:
	gd = *(*int32)(unsafe.Add(a, uint32(d)+4))
	lW = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aY = 0
c7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = aY + gd
	if !(uint32(ge) < uint32(gd+lW<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = cF
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aX
		goto c1
	}
	oA = *(*int64)(unsafe.Add(a, uint32(ge)))
	*(*int64)(unsafe.Add(a, uint32(aY+aX))) = oA
	aY = aY + 8
	goto c7
c3:
	gf = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = 0
	cG = gf
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gg = a0 + gf
	lX = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(gg) < uint32(cG+lX<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, cG)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = T
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = aZ
		goto c4
	}
	oB = *(*int64)(unsafe.Add(a, uint32(gg)))
	*(*int64)(unsafe.Add(a, uint32(a0+aZ))) = oB
	lY = *(*int32)(unsafe.Add(a, uint32(d)+4))
	a0 = a0 + 8
	cG = lY
	goto c8
c2:
	e = 0
	goto a
c9:
	nX = *(*int32)(unsafe.Add(a, uint32(c)+152))
	nY = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(nX))) = nY
	goto i
da:
	if aj == 0 {
		goto db
	}
	mZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 156
	*(*int64)(unsafe.Add(a, uint32(c)+172)) = 68719476736
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = eX
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 25377500
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = eZ
	hc = c + 180
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = hc
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = mZ
	c6 = *(*int32)(unsafe.Add(a, uint32(gi)))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = c6
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = m0
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = l0 + 20
	hd = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	he = hd & 15
	if he == 0 {
		goto dc
	}
	h = c + 164
	m2 = *(*int32)(unsafe.Add(a, uint32(c6)+16))
	hf = 48
	w = m2
	D = he
	Y = 0
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = D - 1
	hg = *(*int32)(unsafe.Add(a, uint32(w+D<<2)))
	if hg&7 != 4 {
		goto dd
	}
	E = Y
de:
	if base.B2i32(hd&hf != hf) == 0 {
		goto df
	}
	if D != 1 {
		D = c7
		Y = E
		goto x
	}
	nm = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if nm&16 == 0 {
		goto aa
	}
	nn = *(*int32)(unsafe.Add(a, uint32(w)+36))
	w = nn
	D = 8
	Y = E
	goto x
e:
	goto da
G:
	aj = 1
	goto e
bf:
	U = gk
	a1 = cI
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gm = a1 - 1
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	if l4&8 != 0 {
		goto dh
	}
	gp = 2
	gq = *(*int32)(unsafe.Add(a, uint32(U+gm<<(uint(gp)%32))+44))
	gr = 0
	if base.B2i32(gq&24 == gr)|base.B2i32(gq&gp == gr) != 0 {
		goto y
	}
di:
	l5 = *(*int32)(unsafe.Add(a, uint32(U+a1<<2)))
	if l5&7 != 4 {
		goto G
	}
y:
	a2 = U
	cJ = a1
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(cJ) <= 1 {
		goto dk
	}
	a3 = a2
	a4 = cJ - 1
dl:
	gs = 2
	l8 = *(*int32)(unsafe.Add(a, uint32(a4<<(uint(gs)%32)+a3)))
	if l8 == gs {
		a2 = a3
		cJ = a4
		goto dj
	}
	U = a3
	a1 = a4
	goto dg
dh:
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(U+gm<<1)+36)))
	if gn&24 == 0 {
		goto y
	}
	if gn&2 != 0 {
		goto di
	}
	goto y
dk:
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if l6&16 == 0 {
		aj = ah
		goto e
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(a2)+36))
	a3 = l7
	a4 = 8
	goto dl
bi:
	gv = *(*int32)(unsafe.Add(a, uint32(a6+40)))
	if gv&24 == 0 {
		goto u
	}
	if gv&2 != 0 {
		goto bj
	}
	goto u
db:
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if mb&16 == 0 {
		goto i
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+336))
	mc = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = gz
	md = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 152
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = md
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = l0 + 44
	me = *(*int32)(unsafe.Add(a, uint32(z)+4))
	gA = 48
	gB = base.B2i32(mc&gA == gA)
	*(*uint8)(unsafe.Add(a, uint32(c)+168)) = uint8(gB)
	mf = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(mf)
	cM = me & 15
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = cM
	if cM == 0 {
		goto c9
	}
	q = gz
	ak = cM
	cN = cL
	cO = gB
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a7 = ak - 1
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if mg&8 != 0 {
		goto dn
	}
	mi = *(*int32)(unsafe.Add(a, uint32(q+a7<<2)+44))
	gC = mi
do:
	if gC&2 == 0 {
		W = q
		am = ak
		an = cN
		bd = cO
		goto ab
	}
	gD = *(*int32)(unsafe.Add(a, uint32(q+ak<<2)))
	if gD&7 == 4 {
		W = q
		am = ak
		an = cN
		bd = cO
		goto ab
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(gD) | -489626271744
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	if mj&8 != 0 {
		goto dp
	}
	ml = *(*int32)(unsafe.Add(a, uint32(q+a7<<2)+44))
	gE = ml
dq:
	cP = int32(uint32(gE) >> 8)
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+136))
	mm = *(*int32)(unsafe.Add(a, uint32(cQ)))
	mn = *(*int32)(unsafe.Add(a, uint32(mm)+4))
	gF = int32(uint32(mn)>>6) & 31
	if uint32(cP) < uint32(gF) {
		goto dr
	}
	mo = *(*int32)(unsafe.Add(a, uint32(cQ)+8))
	gG = mo + (cP-gF)<<3
ds:
	oC = *(*int64)(unsafe.Add(a, uint32(gG)))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = oC
	cR = 0
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	m.StepsLeft = b - 1
	r = Fn1181(m, l0, 2, base.B2i32(mp == 1), cR)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto dt
	}
du:
	if base.B2i32(r != 0) == 0 {
		X = cR
		goto p
	}
	gR = *(*int32)(unsafe.Add(a, uint32(c)+336))
	mG = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if gR == mG {
		goto dv
	}
	gZ = gR
dw:
	mO = *(*int32)(unsafe.Add(a, uint32(c)+332))
	oF = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(mO+gZ<<3))) = oF
	mP = *(*int32)(unsafe.Add(a, uint32(c)+336))
	g0 = mP + 1
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = g0
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+160))
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	mS = *(*int32)(unsafe.Add(a, uint32(c)+164))
	W = mQ
	am = mS
	an = g0
	bd = mR
ab:
	if bd&1 != 0 {
		goto dx
	}
	if 2 <= uint32(am) {
		c3 = W
		bg = am - 1
		goto ac
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if mV&16 == 0 {
		goto ad
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(W)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = g3
	c3 = g3
	bg = 8
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = bg
	g4 = c3
	c4 = bg
dy:
	if c4 != 0 {
		q = g4
		ak = c4
		cN = an
		cO = bd
		goto dm
	}
	c5 = 1
	if an == cL {
		X = c5
		goto p
	}
	g5 = 3
	g6 = cL << (uint(g5) % 32)
	g7 = an<<(uint(g5)%32) - 8
	if g7 <= g6 {
		X = c5
		goto p
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+332))
	bh = g7 + g8
	bi = g6 + g8
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oG = *(*int64)(unsafe.Add(a, uint32(bi)))
	oH = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = oH
	*(*int64)(unsafe.Add(a, uint32(bh))) = oG
	g9 = 8
	ha = bi + g9
	hb = bh - g9
	if uint32(ha) < uint32(hb) {
		bh = hb
		bi = ha
		goto dz
	}
	X = c5
p:
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+172)))
	if mW != 0 {
		goto dA
	}
	if X != 0 {
		goto i
	}
	e = 0
	goto a
dn:
	mh = int32(*(*uint16)(unsafe.Add(a, uint32(q+a7<<1)+36)))
	gC = mh
	goto do
dp:
	mk = int32(*(*uint16)(unsafe.Add(a, uint32(q+a7<<1)+36)))
	gE = mk
	goto dq
dr:
	gG = cQ + cP<<3 + 16
	goto ds
dt:
	mq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gH = mq - 16
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+4))
	if 3 <= uint32(gI) {
		goto dB
	}
	gL = gH
dC:
	*(*int32)(unsafe.Add(a, uint32(gL)+4)) = 2
	gM = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dQ = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(gM))) = dQ
	if uint64(dQ) < 18446743571198377984 {
		goto ae
	}
	gN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dQ)&-1048576)))
	if gN == 0 {
		goto ae
	}
	gO = 1
	mE = *(*int32)(unsafe.Add(a, uint32(gM-16)))
	m.StepsLeft = b - 1
	Fn1174(m, gN, r, gO, int32(uint32(mE)>>21), gO)
	a = m.M
	b = m.StepsLeft
ae:
	gP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	dR = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(gP)+8)) = dR
	if uint64(dR) < 18446743571198377984 {
		goto af
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dR)&-1048576)))
	if gQ == 0 {
		goto af
	}
	cU = 1
	mF = *(*int32)(unsafe.Add(a, uint32(gP-16)))
	m.StepsLeft = b - 1
	Fn1174(m, gQ, r, cU, int32(uint32(mF)>>21)+cU, cU)
	a = m.M
	b = m.StepsLeft
af:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(r) | -498216206336
	goto du
dB:
	mr = m.G1
	gJ = gI - 2
	cS = 16
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ms = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ip = *(*int64)(unsafe.Add(a, uint32(ms+cS)))
	if uint64(ip) < 18446743571198377984 {
		goto m
	}
	al = base.I32_wrap_i64(ip)
	a8 = al & -1048576
	mt = *(*int32)(unsafe.Add(a, uint32(a8)))
	if mt != 0 {
		goto m
	}
	cT = *(*int32)(unsafe.Add(a, uint32(a8)+32))
	mu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cT)+8))))
	if mu == 0 {
		goto m
	}
	mv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8+int32(uint32(al)>>6)&16380-192)))))
	if int32(uint32(mv)>>(uint(int32(uint32(al)>>3))%32))&1 != 0 {
		goto m
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(cT)+16)))
	if mw == 1 {
		goto dE
	}
dF:
	mA = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(al&-4096)+4)))
	mC = *(*int32)(unsafe.Add(a, uint32(mB<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, mA, al, mC)
	a = m.M
	b = m.StepsLeft
m:
	gK = gJ - 1
	if gK != 0 {
		gJ = gK
		cS = cS + 8
		goto dD
	}
	mD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	gL = mD - 16
	goto dC
dE:
	mx = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	my = *(*int32)(unsafe.Add(a, uint32(mx)+68))
	mz = *(*int32)(unsafe.Add(a, uint32(mr+172)))
	if my != mz {
		goto m
	}
	goto dF
dv:
	gS = c + 352
	mH = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if mH == gS {
		cY = 16
		goto dG
	}
	cV = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if cV == 0 {
		goto dH
	}
	if 134217727 < uint32(cV) {
		V = 0
		goto ag
	}
	cW = 1
	gT = cV << (uint(cW) % 32)
	gU = gT << 3
	V = base.B2i32(7 < uint32(cW<<(uint(0-base.I32_clz(gU-cW))%32)-gU)) | gT
ag:
	if V == 0 {
		goto dI
	}
	mJ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if mJ != gS {
		goto dJ
	}
	cY = V
dG:
	m.StepsLeft = b - 1
	a9 = Fn163(m, d, cY)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		goto dK
	}
dL:
	c0 = base.B2i32(a9 != 0)
ah:
	if c0 == 0 {
		X = cR
		goto p
	}
	mN = *(*int32)(unsafe.Add(a, uint32(c)+336))
	gZ = mN
	goto dw
dJ:
	m.StepsLeft = b - 1
	bb = Fn163(m, d, V)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		goto dM
	}
dN:
	c0 = base.B2i32(bb != 0)
	goto ah
dH:
	V = 1
	goto ag
dI:
	cX = *(*int32)(unsafe.Add(a, uint32(d)))
	if cX&1 != 0 {
		goto dO
	}
	mI = 1
	*(*uint8)(unsafe.Add(a, uint32(cX)+74)) = uint8(mI)
dP:
	c0 = 0
	goto ah
dO:
	m.StepsLeft = b - 1
	Fn6732(m, cX&-2)
	a = m.M
	b = m.StepsLeft
	goto dP
dK:
	gV = *(*int32)(unsafe.Add(a, uint32(d)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(d)+8))
	ba = 0
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gW = ba + gV
	if !(uint32(gW) < uint32(gV+mK<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = cY
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = a9
		goto dL
	}
	oD = *(*int64)(unsafe.Add(a, uint32(gW)))
	*(*int64)(unsafe.Add(a, uint32(ba+a9))) = oD
	ba = ba + 8
	goto dQ
dM:
	gX = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = 0
	cZ = gX
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = bc + gX
	mL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(gY) < uint32(cZ+mL<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, cZ)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = bb
		goto dN
	}
	oE = *(*int64)(unsafe.Add(a, uint32(gY)))
	*(*int64)(unsafe.Add(a, uint32(bc+bb))) = oE
	mM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	bc = bc + 8
	cZ = mM
	goto dR
ad:
	c2 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = c2
	c3 = c2
	bg = c2
	goto ac
dx:
	be = W
	c1 = am
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(c1) <= 1 {
		goto dT
	}
	bf = be
	ao = c1 - 1
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ao
	g2 = 2
	mU = *(*int32)(unsafe.Add(a, uint32(bf+ao<<(uint(g2)%32))))
	if mU == g2 {
		be = bf
		c1 = ao
		goto dS
	}
	g4 = bf
	c4 = ao
	goto dy
dT:
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if mT&16 == 0 {
		goto ad
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(be)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = g1
	bf = g1
	ao = 8
	goto dU
dA:
	mX = *(*int32)(unsafe.Add(a, uint32(c)+152))
	mY = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(mX))) = mY
	if X != 0 {
		goto i
	}
	e = 0
	goto a
dc:
	m1 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 140
	dB = l0 + 48
	dC = m1
	dD = 1
	goto w
dV:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 2
	hx = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = hx
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 140
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = hy
	if E == 0 {
		goto dW
	}
	hz = c + 148
	dn = E<<3 - 8
	bt = E - 1
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = *(*int32)(unsafe.Add(a, uint32(c)+172))
	if uint32(hA) <= uint32(bt) {
		goto cj
	}
	no = *(*int32)(unsafe.Add(a, uint32(c)+168))
	iq = *(*int64)(unsafe.Add(a, uint32(no+dn)))
	hB = base.I32_wrap_i64(int64(uint64(iq) >> 32))
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = hB
	do = *(*int32)(unsafe.Add(a, uint32(c)+136))
	hC = *(*int32)(unsafe.Add(a, uint32(do)))
	np = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if hC != np {
		goto ai
	}
	dp = base.I32_wrap_i64(iq)
	if dp&24 != 0 {
		goto ai
	}
	if dp&2 == 0 {
		goto aj
	}
	dq = int32(uint32(dp) >> 8)
	nq = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	hD = int32(uint32(nq)>>6) & 31
	if uint32(dq) < uint32(hD) {
		goto dY
	}
	nr = *(*int32)(unsafe.Add(a, uint32(do)+8))
	hE = nr + (dq-hD)<<3
dZ:
	oK = *(*int64)(unsafe.Add(a, uint32(hE)))
	*(*int64)(unsafe.Add(a, uint32(c)+424)) = oK
	hF = hB
d0:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(hF) | -489626271744
	dr = 0
	nw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	m.StepsLeft = b - 1
	s = Fn1181(m, l0, 2, base.B2i32(nw == 1), dr)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto d1
	}
d2:
	if base.B2i32(s != 0) == 0 {
		ar = dr
		goto j
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+336))
	nN = *(*int32)(unsafe.Add(a, uint32(c)+344))
	if hQ == nN {
		goto d3
	}
	hY = hQ
d4:
	nV = *(*int32)(unsafe.Add(a, uint32(c)+332))
	oN = *(*int64)(unsafe.Add(a, uint32(c)+424))
	*(*int64)(unsafe.Add(a, uint32(nV+hY<<3))) = oN
	nW = *(*int32)(unsafe.Add(a, uint32(c)+336))
	*(*int32)(unsafe.Add(a, uint32(c)+336)) = nW + 1
aj:
	hZ = bt - 1
	if hZ != -1 {
		dn = dn - 8
		bt = hZ
		goto dX
	}
	ar = 1
	goto j
dd:
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if m3&8 != 0 {
		goto d5
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(w+c7<<2)+44))
	hh = m5
d6:
	m6 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if m6 == Y {
		goto d7
	}
	hu = Y
d8:
	nh = *(*int32)(unsafe.Add(a, uint32(c)+168))
	*(*int64)(unsafe.Add(a, uint32(nh+hu<<3))) = base.I64_extend_i32_u(hh) | base.I64_extend_i32_u(hg)<<32
	ni = *(*int32)(unsafe.Add(a, uint32(c)+172))
	hv = ni + 1
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = hv
	E = hv
	goto de
d5:
	m4 = int32(*(*uint16)(unsafe.Add(a, uint32(w+c7<<1)+36)))
	hh = m4
	goto d6
d7:
	bj = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bj == c+180 {
		goto d9
	}
	bk = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if bk == 0 {
		goto ea
	}
	if uint32(bk) <= 134217727 {
		goto eb
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(h)))
	if c9&1 != 0 {
		goto ec
	}
	m7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c9)+74)) = uint8(m7)
	ap = 0
q:
	if ap == 0 {
		goto ed
	}
	ng = *(*int32)(unsafe.Add(a, uint32(c)+172))
	hu = ng
	goto d8
z:
	da = bl << 3
	m.StepsLeft = b - 1
	bm = Fn1061(m, da)
	a = m.M
	b = m.StepsLeft
	if c+180 == bj {
		goto ee
	}
	if bm == 0 {
		goto ef
	}
	dg = bm
	dh = bj
eg:
	ne = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ne == 0 {
		goto eh
	}
	di = dh
	dj = dg
ei:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oJ = *(*int64)(unsafe.Add(a, uint32(di)))
	*(*int64)(unsafe.Add(a, uint32(dj))) = oJ
	hq = 8
	hr = di + hq
	hs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	nf = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(hr) < uint32(hs+nf<<3) {
		di = hr
		dj = dj + hq
		goto ei
	}
	ht = hs
ej:
	m.StepsLeft = b - 1
	Fn1062(m, ht)
	a = m.M
	b = m.StepsLeft
	dk = dg
ak:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bl
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dk
	dl = 1
al:
	ap = dl
	goto q
d9:
	bl = 32
	goto z
ea:
	bl = 1
	goto z
eb:
	c8 = 1
	hi = bk << 4
	bl = bk<<(uint(c8)%32) | base.B2i32(7 < uint32(c8<<(uint(0-base.I32_clz(hi-c8))%32)-hi))
	goto z
ec:
	m.StepsLeft = b - 1
	Fn6732(m, c9&-2)
	a = m.M
	b = m.StepsLeft
	ap = 0
	goto q
ee:
	if bm == 0 {
		goto ek
	}
	bo = bm
	dc = bj
el:
	hl = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hl == 0 {
		dk = bo
		goto ak
	}
	dd = dc
	de = bo
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oI = *(*int64)(unsafe.Add(a, uint32(dd)))
	*(*int64)(unsafe.Add(a, uint32(de))) = oI
	hm = 8
	hn = dd + hm
	if uint32(hn) < uint32(dc+hl<<3) {
		dd = hn
		de = de + hm
		goto em
	}
	dk = bo
	goto ak
ek:
	db = *(*int32)(unsafe.Add(a, uint32(h)))
	if db&1 == 0 {
		goto en
	}
	bn = 0
	hj = db & -2
	m9 = *(*int32)(unsafe.Add(a, uint32(hj)+112))
	m.StepsLeft = b - 1
	hk = Fn5610(m, m9, bn, da, bn, hj)
	a = m.M
	b = m.StepsLeft
	if hk == bn {
		dl = bn
		goto al
	}
	na = *(*int32)(unsafe.Add(a, uint32(h)+4))
	bo = hk
	dc = na
	goto el
en:
	m8 = 1
	*(*uint8)(unsafe.Add(a, uint32(db)+73)) = uint8(m8)
	ap = 0
	goto q
ef:
	df = *(*int32)(unsafe.Add(a, uint32(h)))
	if df&1 == 0 {
		goto eo
	}
	bp = 0
	ho = df & -2
	nc = *(*int32)(unsafe.Add(a, uint32(ho)+112))
	m.StepsLeft = b - 1
	hp = Fn5610(m, nc, bp, da, bp, ho)
	a = m.M
	b = m.StepsLeft
	if hp == bp {
		dl = bp
		goto al
	}
	nd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dg = hp
	dh = nd
	goto eg
eo:
	nb = 1
	*(*uint8)(unsafe.Add(a, uint32(df)+73)) = uint8(nb)
	ap = 0
	goto q
eh:
	ht = dh
	goto ej
ed:
	h0 = 0
	goto P
aa:
	goto dV
df:
	bq = w
	dm = D
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(dm) <= 1 {
		goto eq
	}
	br = bq
	bs = dm - 1
er:
	hw = 2
	nl = *(*int32)(unsafe.Add(a, uint32(bs<<(uint(hw)%32)+br)))
	if nl == hw {
		bq = br
		dm = bs
		goto ep
	}
	w = br
	D = bs
	Y = E
	goto x
eq:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	if nj&16 == 0 {
		goto aa
	}
	nk = *(*int32)(unsafe.Add(a, uint32(bq)+36))
	br = nk
	bs = 8
	goto er
dW:
	dB = hx
	dC = hy
	dD = 1
	goto w
ai:
	m.StepsLeft = b - 1
	ns = Fn1824(m, l0, i, hz, c+84)
	a = m.M
	b = m.StepsLeft
	if ns == 0 {
		goto ci
	}
	nt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+84)))
	if nt == 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	nu = Fn1825(m, l0, i, i, hz, l)
	a = m.M
	b = m.StepsLeft
	if nu == 0 {
		goto es
	}
	nv = *(*int32)(unsafe.Add(a, uint32(c)+148))
	hF = nv
	goto d0
dY:
	hE = do + dq<<3 + 16
	goto dZ
es:
	ar = 0
	goto j
d1:
	nx = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hG = nx - 16
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+4))
	if 3 <= uint32(hH) {
		goto et
	}
	hK = hG
eu:
	*(*int32)(unsafe.Add(a, uint32(hK)+4)) = 2
	hL = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dS = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(hL))) = dS
	if uint64(dS) < 18446743571198377984 {
		goto am
	}
	hM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dS)&-1048576)))
	if hM == 0 {
		goto am
	}
	hN = 1
	nL = *(*int32)(unsafe.Add(a, uint32(hL-16)))
	m.StepsLeft = b - 1
	Fn1174(m, hM, s, hN, int32(uint32(nL)>>21), hN)
	a = m.M
	b = m.StepsLeft
am:
	hO = *(*int32)(unsafe.Add(a, uint32(s)+12))
	dT = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(hO)+8)) = dT
	if uint64(dT) < 18446743571198377984 {
		goto an
	}
	hP = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dT)&-1048576)))
	if hP == 0 {
		goto an
	}
	du = 1
	nM = *(*int32)(unsafe.Add(a, uint32(hO-16)))
	m.StepsLeft = b - 1
	Fn1174(m, hP, s, du, int32(uint32(nM)>>21)+du, du)
	a = m.M
	b = m.StepsLeft
an:
	*(*int64)(unsafe.Add(a, uint32(l))) = base.I64_extend_i32_u(s) | -498216206336
	goto d2
et:
	ny = m.G1
	hI = hH - 2
	ds = 16
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nz = *(*int32)(unsafe.Add(a, uint32(s)+12))
	ir = *(*int64)(unsafe.Add(a, uint32(nz+ds)))
	if uint64(ir) < 18446743571198377984 {
		goto n
	}
	aq = base.I32_wrap_i64(ir)
	bu = aq & -1048576
	nA = *(*int32)(unsafe.Add(a, uint32(bu)))
	if nA != 0 {
		goto n
	}
	dt = *(*int32)(unsafe.Add(a, uint32(bu)+32))
	nB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dt)+8))))
	if nB == 0 {
		goto n
	}
	nC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu+int32(uint32(aq)>>6)&16380-192)))))
	if int32(uint32(nC)>>(uint(int32(uint32(aq)>>3))%32))&1 != 0 {
		goto n
	}
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(dt)+16)))
	if nD == 1 {
		goto ew
	}
ex:
	nH = *(*int32)(unsafe.Add(a, uint32(dt)+4))
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(aq&-4096)+4)))
	nJ = *(*int32)(unsafe.Add(a, uint32(nI<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, nH, aq, nJ)
	a = m.M
	b = m.StepsLeft
n:
	hJ = hI - 1
	if hJ != 0 {
		hI = hJ
		ds = ds + 8
		goto ev
	}
	nK = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hK = nK - 16
	goto eu
ew:
	nE = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+68))
	nG = *(*int32)(unsafe.Add(a, uint32(ny+172)))
	if nF != nG {
		goto n
	}
	goto ex
d3:
	hR = c + 352
	nO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if nO == hR {
		dy = 16
		goto ey
	}
	dv = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dv == 0 {
		goto ez
	}
	if 134217727 < uint32(dv) {
		Z = 0
		goto ao
	}
	dw = 1
	hS = dv << (uint(dw) % 32)
	hT = hS << 3
	Z = base.B2i32(7 < uint32(dw<<(uint(0-base.I32_clz(hT-dw))%32)-hT)) | hS
ao:
	if Z == 0 {
		goto eA
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if nQ != hR {
		goto eB
	}
	dy = Z
ey:
	m.StepsLeft = b - 1
	bv = Fn163(m, d, dy)
	a = m.M
	b = m.StepsLeft
	if bv != 0 {
		goto eC
	}
eD:
	dA = base.B2i32(bv != 0)
ap:
	if dA == 0 {
		ar = dr
		goto j
	}
	nU = *(*int32)(unsafe.Add(a, uint32(c)+336))
	hY = nU
	goto d4
eB:
	m.StepsLeft = b - 1
	bx = Fn163(m, d, Z)
	a = m.M
	b = m.StepsLeft
	if bx != 0 {
		goto eE
	}
eF:
	dA = base.B2i32(bx != 0)
	goto ap
ez:
	Z = 1
	goto ao
eA:
	dx = *(*int32)(unsafe.Add(a, uint32(d)))
	if dx&1 != 0 {
		goto eG
	}
	nP = 1
	*(*uint8)(unsafe.Add(a, uint32(dx)+74)) = uint8(nP)
eH:
	dA = 0
	goto ap
eG:
	m.StepsLeft = b - 1
	Fn6732(m, dx&-2)
	a = m.M
	b = m.StepsLeft
	goto eH
eC:
	hU = *(*int32)(unsafe.Add(a, uint32(d)+4))
	nR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bw = 0
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = bw + hU
	if !(uint32(hV) < uint32(hU+nR<<3)) {
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = dy
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = bv
		goto eD
	}
	oL = *(*int64)(unsafe.Add(a, uint32(hV)))
	*(*int64)(unsafe.Add(a, uint32(bw+bv))) = oL
	bw = bw + 8
	goto eI
eE:
	hW = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = 0
	dz = hW
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = by + hW
	nS = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if !(uint32(hX) < uint32(dz+nS<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, dz)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(d)+16)) = Z
		*(*int32)(unsafe.Add(a, uint32(d)+4)) = bx
		goto eF
	}
	oM = *(*int64)(unsafe.Add(a, uint32(hX)))
	*(*int64)(unsafe.Add(a, uint32(by+bx))) = oM
	nT = *(*int32)(unsafe.Add(a, uint32(d)+4))
	by = by + 8
	dz = nT
	goto eJ
cg:
	m.StepsLeft = b - 1
	Fn1062(m, h1)
	a = m.M
	b = m.StepsLeft
	goto ch
O:
	ib = 8
	ic = h6 - ib
	if ic != 0 {
		at = at + ib
		h6 = ic
		goto b7
	}
	goto v
b8:
	bB = h7
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = 8
	oO = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(bB-h8))) = oO
	h9 = bB + h8
	od = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[10])))
	ia = *(*int32)(unsafe.Add(a, uint32(as)+uint32(_consts[8])))
	if uint32(h9) < uint32(od+ia<<3) {
		bB = h9
		goto eK
	}
	dG = ia
	goto b9
aF:
	om = 8
	on = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dH)+8))))
	oo = on - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dH)+8)), uint32(oo))
	goto aG
}
func Fn2014(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ac, ip, c, d, d3, d4, n, iq, ir, d5, d6, d7, d8, bU, bV, is int32
	var it, iu, iv, d9, iw, ix, ea, bW, iy, iz, bX, bY, eb, ad, ec, iA int32
	var ed, iB, ee, iC, iD, ef, iE, iF, bZ, iG, b0, eg, iH, b1, b2, iI int32
	var iJ, iK, iL, eh, iM, iN, ei, b3, iO, b4, ej, iP, ek, el, em, en int32
	var iQ, eo, b5, b6, iR, iS, iT, iU, ep, iV, eq, e, er, v, iW, ae int32
	var af, es, et, S, eu, ev, ew, ag, ah, ai, iX, iY, g, o, iZ, F int32
	var aj, i0, ex, ak, b7, al, i1, ey, am, b8, an, i2, b9, ao, ca, ap int32
	var i3, ez, eA, y, z, T, eB, i4, aq, cb, i5, eC, eD, eE, eF, cc int32
	var eG, cd, G, H, ar, eH, i6, eI, eJ, ce, eK, I, cf, as, at, i7 int32
	var eL, i8, eM, i9, eN, ja, jb, jc, jd, eO, cg, ch, ci, cj, eP, je int32
	var ck, eQ, jf, U, eR, au, cl, jg, eS, jh, ji, eT, eU, eV, cm, cn int32
	var eW, co, J, jj, r, w, av, jk, eX, aw, cp, ax, jl, eY, ay, cq int32
	var az, jm, cr, aA, cs, aB, jn, eZ, e0, A, B, V, e1, jo, aC, ct int32
	var jp, e2, e3, e4, e5, cu, e6, cv, K, L, aD, e7, jq, e8, e9, W int32
	var jr, cw, cx, cy, cz, fa, fb, fc, cA, fd, aE, fe, ff, fg, fh, cB int32
	var fi, fj, aF, fk, aG, js, aH, cC, cD, cE, fl, jt, ju, cF, fm, fn int32
	var fo, aI, fp, aJ, jv, aK, N, aL, fq, fr, fs, cG, aM, jw, cH, cI int32
	var cJ, cK, aN, aO, ft, fu, jx, jy, cL, fv, cM, fw, jz, jA, fx, fy int32
	var aP, fz, jB, fA, fB, fC, fD, aQ, fE, fF, X, fG, fH, fI, aR, aS int32
	var aT, jC, jD, q, s, jE, jF, aU, jG, fJ, fK, cN, O, aV, aW, jH int32
	var fL, jI, fM, jJ, fN, jK, jL, jM, jN, fO, cO, cP, fP, cQ, cR, jO int32
	var cS, fQ, jP, aX, fR, cT, aY, cU, jQ, jR, jS, fS, fT, fU, fV, fW int32
	var fX, aZ, fY, fZ, f0, f1, a0, a1, a2, jT, f2, f3, f4, jU, f5, cV int32
	var cW, f6, jV, jW, f7, f8, f9, a3, cX, a4, jX, ga, gb, gc, jY, Y int32
	var cY, cZ, gd, ge, gf, gg, gh, c0, a5, jZ, c1, c2, c3, c4, a6, a7 int32
	var gi, gj, j0, j1, c5, gk, gl, c6, j2, j3, gm, a8, gn, j4, gp, gq int32
	var gr, gs, gt, gu, gv, gw, gx, gy, c7, gz, a9, c8, ba, bb, bc, j5 int32
	var j6, p, t, j7, j8, bd, j9, gA, c9, da, gB, gC, ka, be, gD, db int32
	var gE, dc, dd, gF, kb, kc, gG, kd, gH, gI, gJ, gK, de, df, gL, gM int32
	var dg, ke, kf, bf, bg, bh, kg, gN, gO, gP, kh, gQ, dh, di, dj, gR int32
	var gS, gT, dk, gU, bi, gV, bj, gW, gX, gY, gZ, bk, bl, bm, ki, g0 int32
	var g1, g2, kj, g3, g4, dl, dm, kk, kl, dn, g5, g6, bn, do, bo, km int32
	var g7, g8, g9, kn, P, dp, dq, ha, hb, hc, hd, he, dr, bp, ko, ds int32
	var dt, du, dv, bq, br, hf, hg, kp, kq, dw, hh, hi, dx, kr, ks, hj int32
	var hk, bs, hl, kt, hm, hn, ho, hp, hq, hr, hs, ht, dy, hu, hv, hw int32
	var hx, dz, bt, C, u, ku, bu, bv, hy, x, dA, hz, kv, kw, kx, ky int32
	var kz, kA, bw, bx, kB, kC, f, h, kD, by, kE, hA, bz, dB, bA, kF int32
	var hB, bB, dC, bC, kG, dD, bD, dE, bE, kH, hC, hD, D, E, Z, hE int32
	var kI, bF, dF, kJ, hF, hG, hH, hI, dG, hJ, dH, Q, R, bG, hK, kK int32
	var hL, hM, dI, dJ, dK, dL, hN, hO, kL, aa, hP, dM, dN, dO, hQ, kM int32
	var kN, kO, hR, hS, hT, hU, hV, hW, dP, hX, hY, bH, hZ, bI, kP, bJ int32
	var dQ, dR, dS, h0, kQ, kR, h1, h2, h3, h4, h5, h6, bK, h7, bL, kS int32
	var bM, ab, dT, h8, h9, ia, ib, bN, kT, ic, id, dU, dV, bO, kU, dW int32
	var dX, dY, dZ, bP, bQ, ie, ig, kV, kW, d0, ih, d1, ii, kX, kY, ij int32
	var ik, il, i, j, k, l, d2, bR, im, in, bS, bT int32
	var io int64
	_, _, _ = iZ, jE, j7
	ac = 0
	ip = m.G0
	c = ip - 336
	m.G0 = c
	d = *(*int32)(unsafe.Add(b, uint32(l2)+4))
	if d == ac {
		goto P
	}
	d3 = *(*int32)(unsafe.Add(b, uint32(l1)+4))
	if uint32(d3) < uint32(d) {
		goto Q
	}
	io = 68719476736
	*(*int64)(unsafe.Add(b, uint32(c)+8)) = io
	d4 = 16
	n = c + d4
	*(*int32)(unsafe.Add(b, uint32(c)+4)) = n
	iq = *(*int32)(unsafe.Add(b, uint32(l0)+56))
	*(*int32)(unsafe.Add(b, uint32(l0)+56)) = c + 84
	ir = *(*int32)(unsafe.Add(b, uint32(l0)+24))
	*(*int32)(unsafe.Add(b, uint32(l0)+24)) = c + 172
	*(*int64)(unsafe.Add(b, uint32(c)+100)) = io
	*(*int32)(unsafe.Add(b, uint32(c)+92)) = l0 | 1
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 25380868
	d5 = c + 108
	*(*int32)(unsafe.Add(b, uint32(c)+96)) = d5
	*(*int32)(unsafe.Add(b, uint32(c)+84)) = l0 + 56
	d6 = 0
	*(*int32)(unsafe.Add(b, uint32(c)+180)) = d6
	*(*int32)(unsafe.Add(b, uint32(c)+172)) = l0 + 24
	*(*int32)(unsafe.Add(b, uint32(c)+88)) = iq
	*(*int32)(unsafe.Add(b, uint32(c)+176)) = ir
	d7 = c + 92
	d8 = *(*int32)(unsafe.Add(b, uint32(l1)))
	if d8&d4 == d6 {
		goto R
	}
	bX = l1
	bY = d8
S:
	*(*int32)(unsafe.Add(b, uint32(c)+180)) = bX
	eb = int32(uint32(d3) >> 4)
	if eb != 0 {
		goto T
	}
	ek = bY
U:
	if ek&16 == 0 {
		goto V
	}
	em = l1
W:
	en = 0
	m.StepsLeft = a - 1
	iQ = Fn2007(m, em, l2, en)
	b = m.M
	a = m.StepsLeft
	*(*int32)(unsafe.Add(b, uint32(l3))) = iQ
	b5 = 1
	b6 = en
y:
	iR = *(*int32)(unsafe.Add(b, uint32(c)+172))
	iS = *(*int32)(unsafe.Add(b, uint32(c)+176))
	*(*int32)(unsafe.Add(b, uint32(iR))) = iS
	*(*int32)(unsafe.Add(b, uint32(c)+80)) = 25380868
	iT = *(*int32)(unsafe.Add(b, uint32(c)+84))
	iU = *(*int32)(unsafe.Add(b, uint32(c)+88))
	*(*int32)(unsafe.Add(b, uint32(iT))) = iU
	ep = *(*int32)(unsafe.Add(b, uint32(c)+96))
	if d5 != ep {
		goto X
	}
Y:
	if b6 != 0 {
		goto Z
	}
	d2 = b5
	bR = c
	im = n
aa:
	in = *(*int32)(unsafe.Add(b, uint32(bR)+4))
	if in == im {
		bS = d2
		bT = bR
		goto q
	}
	m.StepsLeft = a - 1
	Fn1062(m, in)
	b = m.M
	a = m.StepsLeft
	bS = d2
	bT = bR
q:
	m.G0 = bT + 336
	m.StepsLeft = a
	return bS & 1
P:
	*(*int32)(unsafe.Add(b, uint32(l3))) = 0
	bS = 1
	bT = c
	goto q
Q:
	*(*int32)(unsafe.Add(b, uint32(l3))) = -1
	bS = 1
	bT = c
	goto q
r:
	eo = 0
	b5 = eo
	b6 = eo
	goto y
R:
	bU = l1
	bV = ac
ab:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	is = *(*int32)(unsafe.Add(b, uint32(bU)+12))
	it = *(*int32)(unsafe.Add(b, uint32(c)+104))
	if it == bV {
		goto ac
	}
	d9 = bV
ad:
	iw = *(*int32)(unsafe.Add(b, uint32(c)+96))
	*(*int32)(unsafe.Add(b, uint32(iw+d9<<2))) = is
	ix = *(*int32)(unsafe.Add(b, uint32(c)+100))
	ea = ix + 1
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = ea
	bW = *(*int32)(unsafe.Add(b, uint32(bU)+8))
	iy = int32(*(*uint8)(unsafe.Add(b, uint32(bW))))
	if iy&16 == 0 {
		bU = bW
		bV = ea
		goto ab
	}
	iz = *(*int32)(unsafe.Add(b, uint32(l1)))
	bX = bW
	bY = iz
	goto S
ac:
	m.StepsLeft = a - 1
	iu = Fn11093(m, d7, 32)
	b = m.M
	a = m.StepsLeft
	if iu == 0 {
		goto r
	}
	iv = *(*int32)(unsafe.Add(b, uint32(c)+100))
	d9 = iv
	goto ad
T:
	ad = bX
	ec = eb
ae:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iA = *(*int32)(unsafe.Add(b, uint32(ad)))
	if (iA^bY)&1024 != 0 {
		goto s
	}
	ed = *(*int32)(unsafe.Add(b, uint32(c)+8))
	iB = *(*int32)(unsafe.Add(b, uint32(c)+12))
	if ed == iB {
		goto af
	}
	ef = ed
ag:
	iE = *(*int32)(unsafe.Add(b, uint32(c)+4))
	*(*int32)(unsafe.Add(b, uint32(iE+ef<<2))) = ad
	iF = *(*int32)(unsafe.Add(b, uint32(c)+8))
	*(*int32)(unsafe.Add(b, uint32(c)+8)) = iF + 1
	bZ = *(*int32)(unsafe.Add(b, uint32(c)+100))
	if bZ != 0 {
		goto ah
	}
	*(*int32)(unsafe.Add(b, uint32(c)+180)) = 0
	b5 = ad
	b6 = 1
	goto y
ai:
	iP = *(*int32)(unsafe.Add(b, uint32(l1)))
	ek = iP
	goto U
s:
	goto ai
af:
	ee = 3
	m.StepsLeft = a - 1
	iC = Fn11094(m, c+4, 2, ee, ee, 32, 128, 268435455)
	b = m.M
	a = m.StepsLeft
	if iC == 0 {
		goto s
	}
	iD = *(*int32)(unsafe.Add(b, uint32(c)+8))
	ef = iD
	goto ag
z:
	*(*int32)(unsafe.Add(b, uint32(c)+180)) = b4
	ej = ec - 1
	if ej != 0 {
		ad = b4
		ec = ej
		goto ae
	}
	goto s
ah:
	iG = *(*int32)(unsafe.Add(b, uint32(c)+96))
	b0 = *(*int32)(unsafe.Add(b, uint32(iG+bZ<<2-4)))
	eg = bZ - 1
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = eg
	iH = int32(*(*uint8)(unsafe.Add(b, uint32(b0))))
	if iH&16 != 0 {
		b4 = b0
		goto z
	}
	b1 = b0
	b2 = eg
aj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	iI = *(*int32)(unsafe.Add(b, uint32(b1)+12))
	iJ = *(*int32)(unsafe.Add(b, uint32(c)+104))
	if iJ == b2 {
		goto ak
	}
	eh = b2
al:
	iM = *(*int32)(unsafe.Add(b, uint32(c)+96))
	*(*int32)(unsafe.Add(b, uint32(iM+eh<<2))) = iI
	iN = *(*int32)(unsafe.Add(b, uint32(c)+100))
	ei = iN + 1
	*(*int32)(unsafe.Add(b, uint32(c)+100)) = ei
	b3 = *(*int32)(unsafe.Add(b, uint32(b1)+8))
	iO = int32(*(*uint8)(unsafe.Add(b, uint32(b3))))
	if iO&16 == 0 {
		b1 = b3
		b2 = ei
		goto aj
	}
	b4 = b3
	goto z
ak:
	m.StepsLeft = a - 1
	iK = Fn11093(m, d7, 32)
	b = m.M
	a = m.StepsLeft
	if iK == 0 {
		goto r
	}
	iL = *(*int32)(unsafe.Add(b, uint32(c)+100))
	eh = iL
	goto al
V:
	m.StepsLeft = a - 1
	el = Fn5955(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	if el == 0 {
		goto r
	}
	em = el
	goto W
X:
	m.StepsLeft = a - 1
	Fn1062(m, ep)
	b = m.M
	a = m.StepsLeft
	goto Y
Z:
	iV = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	eq = *(*int32)(unsafe.Add(b, uint32(l2)))
	if eq&64 != 0 {
		goto am
	}
	e = iV
an:
	er = eq & 1024
	v = *(*int32)(unsafe.Add(b, uint32(c)+8))
	iW = int32(*(*uint8)(unsafe.Add(b, uint32(l1)+1)))
	if iW&4 != 0 {
		goto ao
	}
	if er != 0 {
		goto ap
	}
	if v == 0 {
		goto aq
	}
	gu = 4
	gv = e + gu
	gw = 2
	gx = *(*int32)(unsafe.Add(b, uint32(c)+4))
	gy = gx + v<<(uint(gw)%32)
	c7 = 1
	gz = d << (uint(c7) % 32)
	a9 = gz - gu
	c8 = d - c7
	ba = 0
	bb = gx
ar:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bc = *(*int32)(unsafe.Add(b, uint32(bb)))
	j5 = *(*int32)(unsafe.Add(b, uint32(bc)+8))
	j6 = int32(*(*uint8)(unsafe.Add(b, uint32(bc))))
	if j6&64 != 0 {
		goto as
	}
	p = j5
at:
	t = *(*int32)(unsafe.Add(b, uint32(bc)+4))
	j7 = base.B2i32(uint32(t) < uint32(d))
	if uint32(t) < uint32(d) {
		goto b
	}
	if d == 1 {
		goto au
	}
	if base.B2i32(244 < uint32(d-11))|base.B2i32(uint32(t) < 512) != 0 {
		goto t
	}
	base.MemoryFill(m, c+80, d, int32(256))
	c9 = e
	da = c8
av:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gB = int32(*(*uint16)(unsafe.Add(b, uint32(c9))))
	if 256 <= uint32(gB) {
		goto t
	}
	*(*uint8)(unsafe.Add(b, uint32(c+80+gB))) = uint8(da)
	gC = da - 1
	if gC != 0 {
		c9 = c9 + 2
		da = gC
		goto av
	}
	ka = int32(*(*uint16)(unsafe.Add(b, uint32(e+c8<<(uint(c7)%32)))))
	be = c8
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gD = be << 1
	db = int32(*(*uint16)(unsafe.Add(b, uint32(p+gD))))
	if ka == db {
		goto ax
	}
ay:
	if uint32(db) <= 255 {
		goto az
	}
	gH = d
aA:
	gI = gH + be
	if uint32(gI) < uint32(t) {
		be = gI
		goto aw
	}
b:
	if uint32(t) < uint32(d) {
		goto aB
	}
	dp = t - d + 1
aC:
	if dp == t {
		goto u
	}
	dq = 1
	ha = t << (uint(dq) % 32)
	hb = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	hc = dp << (uint(dq) % 32)
	hd = p + hc
	if d != dq {
		goto aD
	}
	bs = hd
	hl = ha - hc
aE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kt = int32(*(*uint16)(unsafe.Add(b, uint32(bs))))
	if hb != kt {
		goto aF
	}
	ho = bs + 2
aG:
	hp = 1
	i = l3
	j = ba + (ho-p)>>(uint(hp)%32) - hp
	k = c
	l = n
a:
	*(*int32)(unsafe.Add(b, uint32(i))) = j
	d2 = 1
	bR = k
	im = l
	goto aa
am:
	e = l2 + 8
	goto an
aH:
	if v == 0 {
		goto aI
	}
	hr = 4
	hs = 2
	ht = *(*int32)(unsafe.Add(b, uint32(c)+4))
	dy = 1
	hu = d << (uint(dy) % 32)
	hv = hu - hr
	hw = d - dy
	hx = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	dz = hw
	bt = l3
	C = c
	u = d
	ku = e
	bu = ht
	bv = ac
	hy = e + hs
	x = base.I32_extend8_s(hx)
	dA = hx
	hz = ht + v<<(uint(hs)%32)
	kv = e + hr
	kw = hv
	kx = e + hv
	ky = e + hu
	kz = e + hw<<(uint(dy)%32)
	kA = base.B2i32(244 < uint32(d-11))
	bw = n
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bx = *(*int32)(unsafe.Add(b, uint32(bu)))
	kB = *(*int32)(unsafe.Add(b, uint32(bx)+8))
	kC = int32(*(*uint8)(unsafe.Add(b, uint32(bx))))
	if kC&64 != 0 {
		goto aK
	}
	f = kB
aL:
	h = *(*int32)(unsafe.Add(b, uint32(bx)+4))
	kD = base.B2i32(uint32(h) < uint32(u))
	if kD|base.B2i32(255 < uint32(dA)) != 0 {
		goto e
	}
	if u == 1 {
		goto aM
	}
	dJ = int32(*(*uint16)(unsafe.Add(b, uint32(hy))))
	if 255 < uint32(dJ) {
		goto aN
	}
	if kA|base.B2i32(uint32(h) < 512) != 0 {
		goto v
	}
	base.MemoryFill(m, C+80, u, int32(256))
	dK = ku
	dL = dz
aO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hN = int32(*(*uint16)(unsafe.Add(b, uint32(dK))))
	if 256 <= uint32(hN) {
		goto v
	}
	*(*uint8)(unsafe.Add(b, uint32(C+80+hN))) = uint8(dL)
	hO = dL - 1
	if hO != 0 {
		dK = dK + 2
		dL = hO
		goto aO
	}
	kL = int32(*(*uint16)(unsafe.Add(b, uint32(kz))))
	aa = dz
aP:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hP = int32(*(*uint8)(unsafe.Add(b, uint32(aa+f))))
	if hP == kL {
		goto aQ
	}
aR:
	kO = int32(*(*uint8)(unsafe.Add(b, uint32(C+80+hP))))
	hR = aa + kO
	if uint32(hR) < uint32(h) {
		aa = hR
		goto aP
	}
e:
	if uint32(h) < uint32(u) {
		goto aS
	}
	dT = h - u + 1
aT:
	if dT == h {
		goto j
	}
	h8 = dT + f
	h9 = f + h
	if u != 1 {
		id = h8
		dU = h9
		goto A
	}
	ia = h8
	ib = h9
aU:
	bN = ia
aV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kT = int32(*(*uint8)(unsafe.Add(b, uint32(bN))))
	if dA == kT {
		goto aW
	}
	ic = bN + 1
	if ic != ib {
		bN = ic
		goto aV
	}
j:
	ik = bu + 4
	if ik != hz {
		bu = ik
		bv = h + bv
		goto aJ
	}
	i = bt
	j = -1
	k = C
	l = bw
	goto a
ao:
	if er == 0 {
		goto aH
	}
	if v == 0 {
		goto aX
	}
	ae = 2
	af = d - ae
	es = e + ae
	et = 1
	S = d - et
	eu = S & 3
	ev = *(*int32)(unsafe.Add(b, uint32(c)+4))
	ew = ev + v<<(uint(ae)%32)
	ag = ac
	ah = ev
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = *(*int32)(unsafe.Add(b, uint32(ah)))
	iX = *(*int32)(unsafe.Add(b, uint32(ai)+8))
	iY = int32(*(*uint8)(unsafe.Add(b, uint32(ai))))
	if iY&64 != 0 {
		goto aZ
	}
	g = iX
a0:
	o = *(*int32)(unsafe.Add(b, uint32(ai)+4))
	iZ = base.B2i32(uint32(o) < uint32(d))
	if uint32(o) < uint32(d) {
		goto c
	}
	if d == 1 {
		goto a1
	}
	if base.B2i32(244 < uint32(d-11))|base.B2i32(uint32(o) < 512) == 0 {
		goto a2
	}
a3:
	eV = g + 2
	cm = o - d
	cn = cm + 1
	if base.B2i32(uint32(d) < 129) == 0 {
		goto a4
	}
	if cn == 0 {
		goto c
	}
	fe = 2
	ff = cm + fe
	fg = int32(*(*int8)(unsafe.Add(b, uint32(e)+1)))
	fh = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	if d != fe {
		goto a5
	}
	fo = g + ff - 1
	aI = g
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fp = 0
	if uint32(fo) <= uint32(aI) {
		aK = fp
		goto B
	}
	m.StepsLeft = a - 1
	aJ = Fn1010(m, aI, fh, fo-aI)
	b = m.M
	a = m.StepsLeft
	if aJ == 0 {
		aK = fp
		goto B
	}
	jv = int32(*(*uint8)(unsafe.Add(b, uint32(aJ)+1)))
	if jv != fg&255 {
		aI = aJ + 1
		goto a6
	}
	aK = aJ
B:
	if aK == 0 {
		goto c
	}
	N = aK - g
k:
	if N == -1 {
		goto c
	}
	i = l3
	j = N + ag
	k = c
	l = n
	goto a
aX:
	i = l3
	j = -1
	k = c
	l = n
	goto a
a7:
	i = l3
	j = -1
	k = c
	l = n
	goto a
aZ:
	g = ai + 8
	goto a0
c:
	if uint32(o) < uint32(d) {
		goto a8
	}
	aL = o - d + 1
a9:
	if o == aL {
		goto w
	}
	fq = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	fr = aL + g
	if d != 1 {
		goto ba
	}
	aP = fr
	fz = o - aL
bb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jB = int32(*(*uint8)(unsafe.Add(b, uint32(aP))))
	if fq != jB {
		goto bc
	}
	fC = aP + 1
bd:
	i = l3
	j = ag + (g ^ -1) + fC
	k = c
	l = n
	goto a
a1:
	F = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	aj = 0
	if base.B2i32(g&3 == aj)|base.B2i32(o == aj) == aj {
		goto be
	}
	y = g
	z = o
	T = base.B2i32(o != aj)
l:
	if T == 0 {
		goto C
	}
	eB = F & 255
	i4 = int32(*(*uint8)(unsafe.Add(b, uint32(y))))
	if base.B2i32(eB == i4)|base.B2i32(uint32(z) < 4) == 0 {
		goto bf
	}
	eG = y
	cd = z
bg:
	if cd == 0 {
		goto C
	}
	G = eG
	H = cd
f:
	ar = G
	eH = H
bh:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i6 = int32(*(*uint8)(unsafe.Add(b, uint32(ar))))
	if F&255 == i6 {
		goto bi
	}
	eI = 1
	eJ = eH - eI
	if eJ != 0 {
		ar = ar + eI
		eH = eJ
		goto bh
	}
C:
	ce = 0
bj:
	if ce == 0 {
		goto c
	}
	N = ce - g
	goto k
be:
	i0 = int32(*(*uint8)(unsafe.Add(b, uint32(g))))
	if i0 == F&255 {
		goto bk
	}
	ex = 1
	ak = o - ex
	b7 = 0
	al = g + ex
	if base.B2i32(al&3 == b7)|base.B2i32(ak == b7) != 0 {
		y = al
		z = ak
		T = base.B2i32(ak != b7)
		goto l
	}
	i1 = int32(*(*uint8)(unsafe.Add(b, uint32(al))))
	if i1 == F&255 {
		G = al
		H = ak
		goto f
	}
	ey = 2
	am = o - ey
	b8 = 0
	an = g + ey
	if base.B2i32(an&3 == b8)|base.B2i32(am == b8) != 0 {
		y = an
		z = am
		T = base.B2i32(am != b8)
		goto l
	}
	i2 = int32(*(*uint8)(unsafe.Add(b, uint32(an))))
	if i2 == F&255 {
		G = an
		H = am
		goto f
	}
	b9 = 3
	ao = o - b9
	ca = 0
	ap = g + b9
	if base.B2i32(ap&b9 == ca)|base.B2i32(ao == ca) != 0 {
		y = ap
		z = ao
		T = base.B2i32(ao != ca)
		goto l
	}
	i3 = int32(*(*uint8)(unsafe.Add(b, uint32(ap))))
	if i3 == F&255 {
		G = ap
		H = ao
		goto f
	}
	ez = 4
	eA = o - ez
	y = g + ez
	z = eA
	T = base.B2i32(eA != 0)
	goto l
bk:
	G = g
	H = o
	goto f
bf:
	aq = y
	cb = z
bl:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	i5 = *(*int32)(unsafe.Add(b, uint32(aq)))
	eC = i5 ^ eB*16843009
	eD = -2139062144
	if (16843008-eC|eC)&eD != eD {
		G = aq
		H = cb
		goto f
	}
	eE = 4
	eF = aq + eE
	cc = cb - eE
	if 3 < uint32(cc) {
		aq = eF
		cb = cc
		goto bl
	}
	eG = eF
	cd = cc
	goto bg
bi:
	ce = ar
	goto bj
a2:
	base.MemoryFill(m, c+80, d, int32(256))
	eK = 0
	if 3 <= uint32(af) {
		goto bm
	}
	ch = eK
bn:
	ci = ch + e
	cj = S - ch
	eP = eu
bo:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	je = int32(*(*uint8)(unsafe.Add(b, uint32(ci))))
	*(*uint8)(unsafe.Add(b, uint32(je+(c+80)))) = uint8(cj)
	ck = 1
	eQ = eP - ck
	if eQ != 0 {
		ci = ci + ck
		cj = cj - ck
		eP = eQ
		goto bo
	}
bp:
	jf = int32(*(*uint8)(unsafe.Add(b, uint32(e+S))))
	U = S
bq:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eR = int32(*(*uint8)(unsafe.Add(b, uint32(U+g))))
	if jf == eR {
		goto br
	}
bs:
	ji = int32(*(*uint8)(unsafe.Add(b, uint32(c+80+eR))))
	eT = U + ji
	if uint32(eT) < uint32(o) {
		U = eT
		goto bq
	}
	goto c
bm:
	I = d - 4
	cf = eK
bt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	as = c + 80
	at = cf + e
	i7 = int32(*(*uint8)(unsafe.Add(b, uint32(at))))
	eL = 3
	i8 = I + eL
	*(*uint8)(unsafe.Add(b, uint32(as+i7))) = uint8(i8)
	eM = 1
	i9 = int32(*(*uint8)(unsafe.Add(b, uint32(at+eM))))
	eN = 2
	ja = I + eN
	*(*uint8)(unsafe.Add(b, uint32(as+i9))) = uint8(ja)
	jb = int32(*(*uint8)(unsafe.Add(b, uint32(at+eN))))
	jc = I + eM
	*(*uint8)(unsafe.Add(b, uint32(as+jb))) = uint8(jc)
	jd = int32(*(*uint8)(unsafe.Add(b, uint32(at+eL))))
	*(*uint8)(unsafe.Add(b, uint32(as+jd))) = uint8(I)
	eO = 4
	cg = cf + eO
	if S&-4 != cg {
		I = I - eO
		cf = cg
		goto bt
	}
	if eu == 0 {
		goto bp
	}
	ch = cg
	goto bn
bu:
	eU = U - d + 1
	if eU != -2 {
		N = eU
		goto k
	}
	goto a3
br:
	au = d
	cl = U + (g - 1)
bv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if au == 1 {
		goto bu
	}
	jg = int32(*(*uint8)(unsafe.Add(b, uint32(cl))))
	eS = 1
	jh = int32(*(*uint8)(unsafe.Add(b, uint32(au+(e-ae)))))
	if jg == jh {
		au = au - eS
		cl = cl - eS
		goto bv
	}
	goto bs
a4:
	eW = cm + g + 1
	co = 0
bw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(cn) <= uint32(co) {
		goto c
	}
	J = int32(*(*int8)(unsafe.Add(b, uint32(e))))
	jj = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	r = co + g
bx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(eW) <= uint32(r) {
		goto c
	}
	w = eW - r
	av = 0
	if base.B2i32(r&3 == av)|base.B2i32(w == av) == av {
		goto by
	}
	A = r
	B = w
	V = base.B2i32(w != av)
m:
	if V == 0 {
		goto D
	}
	e1 = J & 255
	jo = int32(*(*uint8)(unsafe.Add(b, uint32(A))))
	if base.B2i32(e1 == jo)|base.B2i32(uint32(B) < 4) == 0 {
		goto bz
	}
	e6 = A
	cv = B
bA:
	if cv == 0 {
		goto D
	}
	K = e6
	L = cv
g:
	aD = K
	e7 = L
bB:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jq = int32(*(*uint8)(unsafe.Add(b, uint32(aD))))
	if J&255 == jq {
		goto bC
	}
	e8 = 1
	e9 = e7 - e8
	if e9 != 0 {
		aD = aD + e8
		e7 = e9
		goto bB
	}
D:
	W = 0
bD:
	if W == 0 {
		goto c
	}
	jr = int32(*(*uint8)(unsafe.Add(b, uint32(W)+1)))
	if jr != jj {
		r = W + 1
		goto bx
	}
	cw = W - g
	cx = 0
	if af == cx {
		aE = cx
		goto E
	}
	cy = es
	cz = eV + cw
	fa = af
bE:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fb = int32(*(*uint8)(unsafe.Add(b, uint32(cy))))
	fc = int32(*(*uint8)(unsafe.Add(b, uint32(cz))))
	if fb == fc {
		goto bF
	}
	aE = fb - fc
E:
	if aE != 0 {
		co = base.B2i32(aE != 0) + cw
		goto bw
	}
	N = cw
	goto k
by:
	jk = int32(*(*uint8)(unsafe.Add(b, uint32(r))))
	if jk == J&255 {
		goto bG
	}
	eX = 1
	aw = w - eX
	cp = 0
	ax = r + eX
	if base.B2i32(ax&3 == cp)|base.B2i32(aw == cp) != 0 {
		A = ax
		B = aw
		V = base.B2i32(aw != cp)
		goto m
	}
	jl = int32(*(*uint8)(unsafe.Add(b, uint32(ax))))
	if jl == J&255 {
		K = ax
		L = aw
		goto g
	}
	eY = 2
	ay = w - eY
	cq = 0
	az = r + eY
	if base.B2i32(az&3 == cq)|base.B2i32(ay == cq) != 0 {
		A = az
		B = ay
		V = base.B2i32(ay != cq)
		goto m
	}
	jm = int32(*(*uint8)(unsafe.Add(b, uint32(az))))
	if jm == J&255 {
		K = az
		L = ay
		goto g
	}
	cr = 3
	aA = w - cr
	cs = 0
	aB = r + cr
	if base.B2i32(aB&cr == cs)|base.B2i32(aA == cs) != 0 {
		A = aB
		B = aA
		V = base.B2i32(aA != cs)
		goto m
	}
	jn = int32(*(*uint8)(unsafe.Add(b, uint32(aB))))
	if jn == J&255 {
		K = aB
		L = aA
		goto g
	}
	eZ = 4
	e0 = w - eZ
	A = r + eZ
	B = e0
	V = base.B2i32(e0 != 0)
	goto m
bG:
	K = r
	L = w
	goto g
bz:
	aC = A
	ct = B
bH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jp = *(*int32)(unsafe.Add(b, uint32(aC)))
	e2 = jp ^ e1*16843009
	e3 = -2139062144
	if (16843008-e2|e2)&e3 != e3 {
		K = aC
		L = ct
		goto g
	}
	e4 = 4
	e5 = aC + e4
	cu = ct - e4
	if 3 < uint32(cu) {
		aC = e5
		ct = cu
		goto bH
	}
	e6 = e5
	cv = cu
	goto bA
bC:
	W = aD
	goto bD
bF:
	cA = 1
	fd = fa - cA
	if fd != 0 {
		cy = cy + cA
		cz = cz + cA
		fa = fd
		goto bE
	}
	aE = cx
	goto E
a5:
	cB = 0
bI:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fi = cB + g
	fj = fi + (ff - cB) - 1
	aF = fi
bJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fk = 0
	if uint32(fj) <= uint32(aF) {
		aH = fk
		goto F
	}
	m.StepsLeft = a - 1
	aG = Fn1010(m, aF, fh, fj-aF)
	b = m.M
	a = m.StepsLeft
	if aG == 0 {
		aH = fk
		goto F
	}
	js = int32(*(*uint8)(unsafe.Add(b, uint32(aG)+1)))
	if js != fg&255 {
		aF = aG + 1
		goto bJ
	}
	aH = aG
F:
	if aH == 0 {
		goto c
	}
	cC = aH - g
	cD = eV + cC
	cE = es
	fl = af
bK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jt = int32(*(*uint8)(unsafe.Add(b, uint32(cE))))
	ju = int32(*(*uint8)(unsafe.Add(b, uint32(cD))))
	if jt == ju {
		goto bL
	}
	fn = cC + 1
	if uint32(fn) < uint32(cn) {
		cB = fn
		goto bI
	}
	goto c
bL:
	cF = 1
	fm = fl - cF
	if fm != 0 {
		cD = cD + cF
		cE = cE + cF
		fl = fm
		goto bK
	}
	N = cC
	goto k
w:
	fD = ah + 4
	if fD != ew {
		ag = o + ag
		ah = fD
		goto aY
	}
	goto a7
a8:
	aL = 0
	goto a9
ba:
	fs = o + g
	cG = fr
bM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aM = cG + 1
	jw = int32(*(*uint8)(unsafe.Add(b, uint32(cG))))
	if jw != fq {
		goto G
	}
	cH = fs
	cI = aM
	cJ = ah
	cK = e + et
bN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if cH == cI {
		goto bO
	}
	fv = cH
	cM = cI
	fw = cJ
bP:
	jz = int32(*(*uint8)(unsafe.Add(b, uint32(cK))))
	jA = int32(*(*uint8)(unsafe.Add(b, uint32(cM))))
	if jz != jA {
		goto G
	}
	fx = 1
	fy = cK + fx
	if d+e != fy {
		cH = fv
		cI = cM + fx
		cJ = fw
		cK = fy
		goto bN
	}
	fC = aM
	goto bd
G:
	if fs != aM {
		cG = aM
		goto bM
	}
	goto w
bO:
	aN = cJ + 4
bQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aN == ew {
		goto bR
	}
	aO = *(*int32)(unsafe.Add(b, uint32(aN)))
	ft = aN + 4
	fu = *(*int32)(unsafe.Add(b, uint32(aO)+4))
	if fu == 0 {
		aN = ft
		goto bQ
	}
	jx = *(*int32)(unsafe.Add(b, uint32(aO)+8))
	jy = int32(*(*uint8)(unsafe.Add(b, uint32(aO))))
	if jy&64 != 0 {
		goto bS
	}
	cL = jx
bT:
	fv = cL + fu
	cM = cL
	fw = ft - 4
	goto bP
bR:
	i = l3
	j = -1
	k = c
	l = n
	goto a
bS:
	cL = aO + 8
	goto bT
bc:
	fA = 1
	fB = fz - fA
	if fB != 0 {
		aP = aP + fA
		fz = fB
		goto bb
	}
	goto w
ap:
	if v == 0 {
		goto bU
	}
	aQ = 2
	fE = d - aQ
	fF = 1
	X = d - fF
	fG = X & 3
	fH = *(*int32)(unsafe.Add(b, uint32(c)+4))
	fI = fH + v<<(uint(aQ)%32)
	aR = 0
	aS = fH
bV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aT = *(*int32)(unsafe.Add(b, uint32(aS)))
	jC = *(*int32)(unsafe.Add(b, uint32(aT)+8))
	jD = int32(*(*uint8)(unsafe.Add(b, uint32(aT))))
	if jD&64 != 0 {
		goto bW
	}
	q = jC
bX:
	s = *(*int32)(unsafe.Add(b, uint32(aT)+4))
	jE = base.B2i32(uint32(s) < uint32(d))
	if uint32(s) < uint32(d) {
		goto d
	}
	if d == 1 {
		goto bY
	}
	if base.B2i32(244 < uint32(d-11))|base.B2i32(uint32(s) < 512) == 0 {
		goto bZ
	}
b0:
	fV = s - d
	fW = fV + 1
	if fW == 0 {
		goto d
	}
	fX = 2
	aZ = q + fV<<1 + fX
	fY = int32(*(*uint8)(unsafe.Add(b, uint32(e)+1)))
	fZ = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if d == fX {
		goto b1
	}
	f0 = 0
	f1 = f0
b2:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a0 = q + f1<<1
b3:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aZ) <= uint32(a0) {
		goto d
	}
	a1 = a0 + (f0 - q)
	a2 = a0
b4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jT = int32(*(*uint16)(unsafe.Add(b, uint32(a2))))
	if fZ != jT {
		goto b5
	}
	f4 = a2 + 2
	jU = int32(*(*uint16)(unsafe.Add(b, uint32(f4))))
	if jU != fY {
		a0 = f4
		goto b3
	}
	f5 = a1 >> 1
	cV = a1 + (q + 4)
	cW = e + aQ
	f6 = fE
b6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jV = int32(*(*uint16)(unsafe.Add(b, uint32(cV))))
	jW = int32(*(*uint8)(unsafe.Add(b, uint32(cW))))
	if jV == jW {
		goto b7
	}
	f9 = f5 + 1
	if uint32(f9) < uint32(fW) {
		f1 = f9
		goto b2
	}
d:
	if uint32(s) < uint32(d) {
		goto b8
	}
	cY = s - d + 1
b9:
	if cY == s {
		goto x
	}
	cZ = 1
	gd = s << (uint(cZ) % 32)
	ge = cY << (uint(cZ) % 32)
	gf = q + ge
	gg = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	if d != cZ {
		goto ca
	}
	a8 = gf
	gn = gd - ge
cb:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j4 = int32(*(*uint16)(unsafe.Add(b, uint32(a8))))
	if gg != j4 {
		goto cc
	}
	gr = a8 + 2
cd:
	gs = 1
	i = l3
	j = aR + (gr-q)>>(uint(gs)%32) - gs
	k = c
	l = n
	goto a
bU:
	i = l3
	j = -1
	k = c
	l = n
	goto a
ce:
	i = l3
	j = -1
	k = c
	l = n
	goto a
bW:
	q = aT + 8
	goto bX
n:
	if Y == -1 {
		goto d
	}
	i = l3
	j = aR + Y
	k = c
	l = n
	goto a
b1:
	a3 = q
cf:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(aZ) <= uint32(a3) {
		goto d
	}
	cX = 0 - q + a3
	a4 = a3
cg:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jX = int32(*(*uint16)(unsafe.Add(b, uint32(a4))))
	if fZ != jX {
		goto ch
	}
	gc = a4 + 2
	jY = int32(*(*uint16)(unsafe.Add(b, uint32(gc))))
	if jY != fY {
		a3 = gc
		goto cf
	}
	Y = cX >> 1
	goto n
ci:
	Y = aU >> 1
	goto n
bY:
	jF = int32(*(*uint8)(unsafe.Add(b, uint32(e))))
	aU = 0
cj:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jG = int32(*(*uint16)(unsafe.Add(b, uint32(aU+q))))
	if jG == jF {
		goto ci
	}
	fJ = aU + 2
	if uint32(q+fJ) < uint32(q+s<<1) {
		aU = fJ
		goto cj
	}
	goto d
bZ:
	base.MemoryFill(m, c+80, d, int32(256))
	fK = 0
	if 3 <= uint32(fE) {
		goto ck
	}
	cP = fK
cl:
	fP = fG
	cQ = cP + e
	cR = X - cP
cm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	jO = int32(*(*uint8)(unsafe.Add(b, uint32(cQ))))
	*(*uint8)(unsafe.Add(b, uint32(jO+(c+80)))) = uint8(cR)
	cS = 1
	fQ = fP - cS
	if fQ != 0 {
		fP = fQ
		cQ = cQ + cS
		cR = cR - cS
		goto cm
	}
cn:
	jP = int32(*(*uint8)(unsafe.Add(b, uint32(e+X))))
	aX = X
co:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	fR = aX << 1
	cT = int32(*(*uint16)(unsafe.Add(b, uint32(q+fR))))
	if jP == cT {
		goto cp
	}
cq:
	if uint32(cT) <= 255 {
		goto cr
	}
	fS = d
cs:
	fT = fS + aX
	if uint32(fT) < uint32(s) {
		aX = fT
		goto co
	}
	goto d
ck:
	cN = fK
	O = d - 4
ct:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = c + 80
	aW = cN + e
	jH = int32(*(*uint8)(unsafe.Add(b, uint32(aW))))
	fL = 3
	jI = O + fL
	*(*uint8)(unsafe.Add(b, uint32(aV+jH))) = uint8(jI)
	fM = 1
	jJ = int32(*(*uint8)(unsafe.Add(b, uint32(aW+fM))))
	fN = 2
	jK = O + fN
	*(*uint8)(unsafe.Add(b, uint32(aV+jJ))) = uint8(jK)
	jL = int32(*(*uint8)(unsafe.Add(b, uint32(aW+fN))))
	jM = O + fM
	*(*uint8)(unsafe.Add(b, uint32(aV+jL))) = uint8(jM)
	jN = int32(*(*uint8)(unsafe.Add(b, uint32(aW+fL))))
	*(*uint8)(unsafe.Add(b, uint32(aV+jN))) = uint8(O)
	fO = 4
	cO = cN + fO
	if X&-4 != cO {
		cN = cO
		O = O - fO
		goto ct
	}
	if fG == 0 {
		goto cn
	}
	cP = cO
	goto cl
cu:
	fU = aX - d + 1
	if fU != -2 {
		Y = fU
		goto n
	}
	goto b0
cp:
	aY = d
	cU = fR + (q - 2)
cv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if aY == 1 {
		goto cu
	}
	jQ = int32(*(*uint16)(unsafe.Add(b, uint32(cU))))
	jR = int32(*(*uint8)(unsafe.Add(b, uint32(aY+(e-aQ)))))
	if jQ == jR {
		aY = aY - 1
		cU = cU - 2
		goto cv
	}
	goto cq
cr:
	jS = int32(*(*uint8)(unsafe.Add(b, uint32(c+80+cT))))
	fS = jS
	goto cs
b5:
	f2 = 2
	f3 = a2 + f2
	if uint32(f3) < uint32(aZ) {
		a1 = a1 + f2
		a2 = f3
		goto b4
	}
	goto d
b7:
	f7 = 1
	f8 = f6 - f7
	if f8 != 0 {
		cV = cV + 2
		cW = cW + f7
		f6 = f8
		goto b6
	}
	Y = f5
	goto n
ch:
	ga = 2
	gb = a4 + ga
	if uint32(gb) < uint32(aZ) {
		cX = cX + ga
		a4 = gb
		goto cg
	}
	goto d
x:
	gt = aS + 4
	if gt != fI {
		aR = aR + s
		aS = gt
		goto bV
	}
	goto ce
b8:
	cY = 0
	goto b9
ca:
	gh = gd + q
	c0 = gf
cw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a5 = c0 + 2
	jZ = int32(*(*uint16)(unsafe.Add(b, uint32(c0))))
	if jZ != gg {
		goto H
	}
	c1 = aS
	c2 = gh
	c3 = a5
	c4 = e + fF
cx:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if c2 == c3 {
		goto cy
	}
	gk = c1
	gl = c2
	c6 = c3
cz:
	j2 = int32(*(*uint16)(unsafe.Add(b, uint32(c6))))
	j3 = int32(*(*uint8)(unsafe.Add(b, uint32(c4))))
	if j2 != j3 {
		goto H
	}
	gm = c4 + 1
	if d+e != gm {
		c1 = gk
		c2 = gl
		c3 = c6 + 2
		c4 = gm
		goto cx
	}
	gr = a5
	goto cd
H:
	if gh != a5 {
		c0 = a5
		goto cw
	}
	goto x
cy:
	a6 = c1 + 4
cA:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a6 == fI {
		goto cB
	}
	a7 = *(*int32)(unsafe.Add(b, uint32(a6)))
	gi = a6 + 4
	gj = *(*int32)(unsafe.Add(b, uint32(a7)+4))
	if gj == 0 {
		a6 = gi
		goto cA
	}
	j0 = *(*int32)(unsafe.Add(b, uint32(a7)+8))
	j1 = int32(*(*uint8)(unsafe.Add(b, uint32(a7))))
	if j1&64 != 0 {
		goto cC
	}
	c5 = j0
cD:
	gk = gi - 4
	gl = c5 + gj<<1
	c6 = c5
	goto cz
cB:
	i = l3
	j = -1
	k = c
	l = n
	goto a
cC:
	c5 = a7 + 8
	goto cD
cc:
	gp = 2
	gq = gn - gp
	if gq != 0 {
		a8 = a8 + gp
		gn = gq
		goto cb
	}
	goto x
aq:
	i = l3
	j = -1
	k = c
	l = n
	goto a
cE:
	i = l3
	j = -1
	k = c
	l = n
	goto a
as:
	p = bc + 8
	goto at
h:
	if P == -1 {
		goto b
	}
	i = l3
	j = P + ba
	k = c
	l = n
	goto a
cF:
	bn = p
cG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bj) <= uint32(bn) {
		goto b
	}
	do = 0 - p + bn
	bo = bn
cH:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	km = int32(*(*uint16)(unsafe.Add(b, uint32(bo))))
	if gX != km {
		goto cI
	}
	g9 = bo + 2
	kn = int32(*(*uint16)(unsafe.Add(b, uint32(g9))))
	if kn != gW {
		bn = g9
		goto cG
	}
	P = do >> 1
	goto h
cJ:
	P = bd >> 1
	goto h
au:
	j8 = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	bd = 0
cK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	j9 = int32(*(*uint16)(unsafe.Add(b, uint32(bd+p))))
	if j9 == j8 {
		goto cJ
	}
	gA = bd + 2
	if uint32(p+gA) < uint32(p+t<<1) {
		bd = gA
		goto cK
	}
	goto b
t:
	gK = p + 4
	de = t - d
	df = de + 1
	if base.B2i32(uint32(d) < 129) == 0 {
		goto cL
	}
	if df == 0 {
		goto b
	}
	gV = 2
	bj = p + de<<1 + gV
	gW = int32(*(*uint16)(unsafe.Add(b, uint32(e)+2)))
	gX = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	if d == gV {
		goto cF
	}
	gY = 0
	gZ = gY
cM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bk = p + gZ<<1
cN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(bj) <= uint32(bk) {
		goto b
	}
	bl = gY - p + bk
	bm = bk
cO:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ki = int32(*(*uint16)(unsafe.Add(b, uint32(bm))))
	if gX != ki {
		goto cP
	}
	g2 = bm + 2
	kj = int32(*(*uint16)(unsafe.Add(b, uint32(g2))))
	if kj != gW {
		bk = g2
		goto cN
	}
	g3 = bl >> 1
	g4 = a9
	dl = gv
	dm = bl + gK
cQ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kk = int32(*(*uint16)(unsafe.Add(b, uint32(dl))))
	kl = int32(*(*uint16)(unsafe.Add(b, uint32(dm))))
	if kk == kl {
		goto cR
	}
	g6 = g3 + 1
	if uint32(g6) < uint32(df) {
		gZ = g6
		goto cM
	}
	goto b
cS:
	gJ = be - d + 1
	if gJ != -2 {
		P = gJ
		goto h
	}
	goto t
ax:
	gE = d
	dc = gD + (p - 2)
	dd = e + a9
cT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gF = gE - 1
	if gF == 0 {
		goto cS
	}
	kb = int32(*(*uint16)(unsafe.Add(b, uint32(dd))))
	kc = int32(*(*uint16)(unsafe.Add(b, uint32(dc))))
	gG = 2
	if kc == kb {
		gE = gF
		dc = dc - gG
		dd = dd - gG
		goto cT
	}
	goto ay
az:
	kd = int32(*(*uint8)(unsafe.Add(b, uint32(c+80+db))))
	gH = kd
	goto aA
cL:
	gL = 0
	gM = p + de<<1 + 2
	dg = gL
cU:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(df) <= uint32(dg) {
		goto b
	}
	ke = int32(*(*uint16)(unsafe.Add(b, uint32(e))))
	kf = int32(*(*uint16)(unsafe.Add(b, uint32(e)+2)))
	bf = p + dg<<1
cV:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if uint32(gM) <= uint32(bf) {
		goto b
	}
	bg = bf
	bh = gL - p + bf
cW:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kg = int32(*(*uint16)(unsafe.Add(b, uint32(bg))))
	if ke != kg {
		goto cX
	}
	gP = bg + 2
	kh = int32(*(*uint16)(unsafe.Add(b, uint32(gP))))
	if kh != kf {
		bf = gP
		goto cV
	}
	gQ = bh >> 1
	dh = 0
	if a9 == dh {
		bi = dh
		goto I
	}
	di = gv
	dj = bh + gK
	gR = a9
cY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	gS = int32(*(*uint8)(unsafe.Add(b, uint32(di))))
	gT = int32(*(*uint8)(unsafe.Add(b, uint32(dj))))
	if gS == gT {
		goto cZ
	}
	bi = gS - gT
I:
	if bi != 0 {
		dg = gQ + base.B2i32(bi != 0)
		goto cU
	}
	P = gQ
	goto h
cX:
	gN = 2
	gO = bg + gN
	if uint32(gO) < uint32(gM) {
		bg = gO
		bh = bh + gN
		goto cW
	}
	goto b
cZ:
	dk = 1
	gU = gR - dk
	if gU != 0 {
		di = di + dk
		dj = dj + dk
		gR = gU
		goto cY
	}
	bi = dh
	goto I
cP:
	g0 = 2
	g1 = bm + g0
	if uint32(g1) < uint32(bj) {
		bl = bl + g0
		bm = g1
		goto cO
	}
	goto b
cR:
	dn = 2
	g5 = g4 - dn
	if g5 != 0 {
		g4 = g5
		dl = dl + dn
		dm = dm + dn
		goto cQ
	}
	P = g3
	goto h
cI:
	g7 = 2
	g8 = bo + g7
	if uint32(g8) < uint32(bj) {
		do = do + g7
		bo = g8
		goto cH
	}
	goto b
u:
	hq = bb + 4
	if hq != gy {
		ba = ba + t
		bb = hq
		goto ar
	}
	goto cE
aB:
	dp = 0
	goto aC
aD:
	he = ha + p
	dr = hd
c0:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bp = dr + 2
	ko = int32(*(*uint16)(unsafe.Add(b, uint32(dr))))
	if ko != hb {
		goto J
	}
	ds = bb
	dt = he
	du = e + gw
	dv = bp
c1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if dt == dv {
		goto c2
	}
	hh = ds
	hi = dt
	dx = dv
c3:
	kr = int32(*(*uint16)(unsafe.Add(b, uint32(du))))
	ks = int32(*(*uint16)(unsafe.Add(b, uint32(dx))))
	if kr != ks {
		goto J
	}
	hj = 2
	hk = du + hj
	if e+gz != hk {
		ds = hh
		dt = hi
		du = hk
		dv = dx + hj
		goto c1
	}
	ho = bp
	goto aG
J:
	if he != bp {
		dr = bp
		goto c0
	}
	goto u
c2:
	bq = ds + 4
c4:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bq == gy {
		goto c5
	}
	br = *(*int32)(unsafe.Add(b, uint32(bq)))
	hf = bq + 4
	hg = *(*int32)(unsafe.Add(b, uint32(br)+4))
	if hg == 0 {
		bq = hf
		goto c4
	}
	kp = *(*int32)(unsafe.Add(b, uint32(br)+8))
	kq = int32(*(*uint8)(unsafe.Add(b, uint32(br))))
	if kq&64 != 0 {
		goto c6
	}
	dw = kp
c7:
	hh = hf - 4
	hi = dw + hg<<1
	dx = dw
	goto c3
c5:
	i = l3
	j = -1
	k = c
	l = n
	goto a
c6:
	dw = br + 8
	goto c7
aF:
	hm = 2
	hn = hl - hm
	if hn != 0 {
		bs = bs + hm
		hl = hn
		goto aE
	}
	goto u
aI:
	i = l3
	j = -1
	k = c
	l = n
	goto a
K:
	i = bt
	j = bv + (f ^ -1) + il
	k = C
	l = bw
	goto a
aW:
	il = bN + 1
	goto K
aK:
	f = bx + 8
	goto aL
A:
	dV = id
c8:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bO = dV + 1
	kU = int32(*(*uint8)(unsafe.Add(b, uint32(dV))))
	if dA != kU {
		goto L
	}
	dW = dU
	dX = bO
	dY = bu
	dZ = hy
c9:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if dW == dX {
		goto da
	}
	ih = dW
	d1 = dX
	ii = dY
db:
	kX = int32(*(*uint16)(unsafe.Add(b, uint32(dZ))))
	kY = int32(*(*uint8)(unsafe.Add(b, uint32(d1))))
	if kX != kY {
		goto L
	}
	ij = dZ + 2
	if ky != ij {
		dW = ih
		dX = d1 + 1
		dY = ii
		dZ = ij
		goto c9
	}
	il = bO
	goto K
o:
	if ab == -1 {
		goto e
	}
	i = bt
	j = ab + bv
	k = C
	l = bw
	goto a
dc:
	h6 = f + hW - 1
	bK = f
dd:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	h7 = 0
	if uint32(h6) <= uint32(bK) {
		bM = h7
		goto M
	}
	m.StepsLeft = a - 1
	bL = Fn1010(m, bK, x, h6-bK)
	b = m.M
	a = m.StepsLeft
	if bL == 0 {
		bM = h7
		goto M
	}
	kS = int32(*(*uint8)(unsafe.Add(b, uint32(bL)+1)))
	if kS != base.I32_extend8_s(dJ)&255 {
		bK = bL + 1
		goto dd
	}
	bM = bL
M:
	if bM == 0 {
		goto e
	}
	ab = bM - f
	goto o
aN:
	h5 = h - u + 1
	if h5 == h {
		goto j
	}
	id = h5 + f
	dU = f + h
	goto A
de:
	h4 = h - u + 1
	if h4 == h {
		goto j
	}
	ia = h4 + f
	ib = f + h
	goto aU
aM:
	by = 0
	if base.B2i32(f&3 == by)|base.B2i32(h == by) == by {
		goto df
	}
	D = f
	E = h
	Z = base.B2i32(h != by)
p:
	if Z == 0 {
		goto N
	}
	hE = x & 255
	kI = int32(*(*uint8)(unsafe.Add(b, uint32(D))))
	if base.B2i32(hE == kI)|base.B2i32(uint32(E) < 4) == 0 {
		goto dg
	}
	hJ = D
	dH = E
dh:
	if dH == 0 {
		goto N
	}
	Q = hJ
	R = dH
i:
	bG = Q
	hK = R
di:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kK = int32(*(*uint8)(unsafe.Add(b, uint32(bG))))
	if x&255 == kK {
		goto dj
	}
	hL = 1
	hM = hK - hL
	if hM != 0 {
		bG = bG + hL
		hK = hM
		goto di
	}
N:
	dI = 0
dk:
	if dI == 0 {
		goto de
	}
	ab = dI - f
	goto o
df:
	kE = int32(*(*uint8)(unsafe.Add(b, uint32(f))))
	if kE == x&255 {
		goto dl
	}
	hA = 1
	bz = h - hA
	dB = 0
	bA = f + hA
	if base.B2i32(bA&3 == dB)|base.B2i32(bz == dB) != 0 {
		D = bA
		E = bz
		Z = base.B2i32(bz != dB)
		goto p
	}
	kF = int32(*(*uint8)(unsafe.Add(b, uint32(bA))))
	if kF == x&255 {
		Q = bA
		R = bz
		goto i
	}
	hB = 2
	bB = h - hB
	dC = 0
	bC = f + hB
	if base.B2i32(bC&3 == dC)|base.B2i32(bB == dC) != 0 {
		D = bC
		E = bB
		Z = base.B2i32(bB != dC)
		goto p
	}
	kG = int32(*(*uint8)(unsafe.Add(b, uint32(bC))))
	if kG == x&255 {
		Q = bC
		R = bB
		goto i
	}
	dD = 3
	bD = h - dD
	dE = 0
	bE = f + dD
	if base.B2i32(bE&dD == dE)|base.B2i32(bD == dE) != 0 {
		D = bE
		E = bD
		Z = base.B2i32(bD != dE)
		goto p
	}
	kH = int32(*(*uint8)(unsafe.Add(b, uint32(bE))))
	if kH == x&255 {
		Q = bE
		R = bD
		goto i
	}
	hC = 4
	hD = h - hC
	D = f + hC
	E = hD
	Z = base.B2i32(hD != 0)
	goto p
dl:
	Q = f
	R = h
	goto i
dg:
	bF = D
	dF = E
dm:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kJ = *(*int32)(unsafe.Add(b, uint32(bF)))
	hF = kJ ^ hE*16843009
	hG = -2139062144
	if (16843008-hF|hF)&hG != hG {
		Q = bF
		R = dF
		goto i
	}
	hH = 4
	hI = bF + hH
	dG = dF - hH
	if 3 < uint32(dG) {
		bF = hI
		dF = dG
		goto dm
	}
	hJ = hI
	dH = dG
	goto dh
dj:
	dI = bG
	goto dk
v:
	hT = h - u
	hU = hT + 1
	if hU == 0 {
		goto e
	}
	hV = 2
	hW = hT + hV
	if u == hV {
		goto dc
	}
	dP = 0
dn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hX = dP + f
	hY = hX + (hW - dP) - 1
	bH = hX
do:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	hZ = 0
	if uint32(hY) <= uint32(bH) {
		bJ = hZ
		goto O
	}
	m.StepsLeft = a - 1
	bI = Fn1010(m, bH, x, hY-bH)
	b = m.M
	a = m.StepsLeft
	if bI == 0 {
		bJ = hZ
		goto O
	}
	kP = int32(*(*uint8)(unsafe.Add(b, uint32(bI)+1)))
	if kP != base.I32_extend8_s(dJ)&255 {
		bH = bI + 1
		goto do
	}
	bJ = bI
O:
	if bJ == 0 {
		goto e
	}
	dQ = bJ - f
	dR = f + 2 + dQ
	dS = kv
	h0 = kw
dp:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	kQ = int32(*(*uint16)(unsafe.Add(b, uint32(dS))))
	kR = int32(*(*uint8)(unsafe.Add(b, uint32(dR))))
	if kQ == kR {
		goto dq
	}
	h3 = dQ + 1
	if uint32(h3) < uint32(hU) {
		dP = h3
		goto dn
	}
	goto e
dr:
	hS = aa - u + 1
	if hS != -2 {
		ab = hS
		goto o
	}
	goto v
aQ:
	dM = dz
	dN = aa + (f - 1)
	dO = kx
ds:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if dM == 0 {
		goto dr
	}
	hQ = 1
	kM = int32(*(*uint8)(unsafe.Add(b, uint32(dN))))
	kN = int32(*(*uint16)(unsafe.Add(b, uint32(dO))))
	if kN == kM {
		dM = dM - hQ
		dN = dN - hQ
		dO = dO - 2
		goto ds
	}
	goto aR
dq:
	h1 = 2
	h2 = h0 - h1
	if h2 != 0 {
		dR = dR + 1
		dS = dS + h1
		h0 = h2
		goto dp
	}
	ab = dQ
	goto o
aS:
	dT = 0
	goto aT
L:
	if bO != dU {
		dV = bO
		goto c8
	}
	goto j
da:
	bP = dY + 4
dt:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bP == hz {
		goto du
	}
	bQ = *(*int32)(unsafe.Add(b, uint32(bP)))
	ie = bP + 4
	ig = *(*int32)(unsafe.Add(b, uint32(bQ)+4))
	if ig == 0 {
		bP = ie
		goto dt
	}
	kV = *(*int32)(unsafe.Add(b, uint32(bQ)+8))
	kW = int32(*(*uint8)(unsafe.Add(b, uint32(bQ))))
	if kW&64 != 0 {
		goto dv
	}
	d0 = kV
dw:
	ih = d0 + ig
	d1 = d0
	ii = ie - 4
	goto db
du:
	i = bt
	j = -1
	k = C
	l = bw
	goto a
dv:
	d0 = bQ + 8
	goto dw
}
func Fn2515(m *base.Module, l0 int32, l1 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	m.StepsLeft = a - 1
	Fn11110(m, l0, l1, 8411987)
	a = m.StepsLeft
	m.StepsLeft = a
	return
}
func Fn2781(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ht, c, aa, bP, hu, hv, aI, do, bQ, dp, dq, hw, hx, dr, ds, dt int32
	var du, dv, dw, dx, hy, e, dy, dz, hz, dA, dB, hA, hB, bR, S, hC int32
	var ab, hD, hE, bS, dC, hF, hG, dD, hH, dE, hI, hJ, dF, dG, dH, aJ int32
	var aK, hK, hL, aL, bT, dI, dJ, hM, hN, hO, bU, hP, ac, dK, dL, hQ int32
	var dM, dN, hR, dO, dP, dQ, y, aM, hS, hT, dR, hU, hV, dS, aN, aO int32
	var dT, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, dU, h7, h8, bV int32
	var h9, ia, bW, dV, ib, ic, dW, id, dX, ie, ig, ih, bX, ii, ij, bY int32
	var dY, ik, il, dZ, im, d0, in, io, ip, d1, iq, ir, d2, d3, d4, d5 int32
	var is, it, d6, d7, iu, d8, ad, bZ, d9, ea, iv, iw, aP, eb, b0, b1 int32
	var ec, ix, iy, iz, ed, iA, iB, iC, iD, iE, ee, b2, z, g, D, n int32
	var ae, iF, af, iG, ag, iH, aQ, iI, aR, ef, aS, b3, eg, eh, aT, b4 int32
	var iJ, b5, aU, b6, b7, ei, ej, E, F, o, ah, iK, ai, iL, aj, iM int32
	var aV, iN, aW, ek, aX, b8, el, em, aY, b9, iO, ca, aZ, cb, cc, en int32
	var iP, a0, cd, eo, ep, iQ, iR, a1, eq, ce, cf, er, iS, iT, iU, es int32
	var iV, cg, iW, iX, iY, iZ, et, ch, A, h, G, p, ak, i0, al, i1 int32
	var am, i2, a2, i3, a3, eu, a4, ci, ev, ew, a5, cj, i4, ck, a6, cl int32
	var cm, ex, ey, H, I, q, an, i5, ao, i6, ap, i7, a7, i8, a8, ez int32
	var a9, cn, eA, eB, ba, co, i9, cp, bb, cq, cr, eC, ja, eD, bc, eE int32
	var aq, cs, jb, eF, ct, jc, jd, je, jf, T, i, bd, be, eG, J, cu int32
	var bf, eH, eI, eJ, bg, eK, bh, cv, cw, eL, bi, bj, jg, eM, cx, eN int32
	var eO, eP, eQ, jh, cy, cz, cA, eR, ji, eS, cB, eT, cC, cD, jj, eU int32
	var eV, jk, bk, cE, cF, eW, jl, eX, jm, eY, jn, jo, U, eZ, e0, e1 int32
	var bl, bm, jp, jq, bn, cG, e2, e3, jr, js, jt, cH, ju, ar, e4, e5 int32
	var jv, jw, e6, e7, as, cI, jx, e8, jy, jz, jA, jB, jC, bo, jD, jE int32
	var e9, jF, jG, fa, jH, jI, fb, jJ, cJ, jK, fc, fd, fe, bp, bq, jL int32
	var jM, br, cK, ff, fg, jN, jO, jP, cL, jQ, at, fh, fi, jR, jS, fj int32
	var fk, cM, jT, jU, K, jV, w, fl, jW, jX, fm, cN, bs, fn, jY, jZ int32
	var j0, j1, j2, j3, j4, j5, j6, j7, j8, fo, j9, cO, fp, fq, fr, fs int32
	var r, au, cP, u, ft, fu, fv, fw, fx, fy, ka, fz, fA, fB, kb, kc int32
	var av, kd, fC, ke, kf, kg, kh, fD, fE, cQ, aw, bt, V, ki, fF, ax int32
	var W, fG, fH, kj, fI, cR, cS, fJ, kk, fK, fL, fM, fN, cT, kl, fO int32
	var km, fP, fQ, kn, fR, fS, ko, fT, kp, kq, fU, kr, X, ks, kt, ay int32
	var fV, fW, ku, fX, fY, kv, kw, fZ, f0, cU, f1, f2, kx, f3, f4, L int32
	var ky, kz, f5, kA, kB, kC, cV, kD, f6, f7, kE, N, Y, Z, cW, f8 int32
	var f9, ga, kF, bu, kG, gb, kH, bv, kI, kJ, bw, kK, v, gc, az, gd int32
	var ge, kL, gf, kM, kN, f, kO, kP, kQ, kR, kS, gg, kT, kU, kV, kW int32
	var kX, gh, kY, j, k, bx, by, bz, bA, gi, gj, gk, gl, gm, gn, cX int32
	var gp, gq, kZ, B, k0, k1, cY, k2, k3, k4, k5, k6, gr, k7, k8, gs int32
	var cZ, k9, C, la, lb, lc, c0, ld, le, lf, lg, gt, gu, gv, gw, lh int32
	var gx, bB, gy, c1, li, c2, gz, lj, gA, lk, ll, gB, lm, c3, gC, aA int32
	var gD, c4, ln, gE, lo, lp, gF, gG, gH, lq, lr, c5, ls, lt, c6, x int32
	var gI, gJ, lu, gK, gL, lv, gM, lw, lx, gN, ly, lz, gO, lA, gP, c7 int32
	var gQ, lB, gR, lC, bC, gS, c8, gT, lD, lE, gU, gV, gW, lF, lG, lH int32
	var lI, gX, aB, gY, c9, lJ, gZ, lK, lL, g0, lM, g1, g2, l, O, P int32
	var s, aC, lN, aD, lO, aE, lP, bD, lQ, bE, g3, bF, da, g4, g5, bG int32
	var db, lR, dc, bH, dd, de, g6, g7, Q, R, t, aF, lS, aG, lT, aH int32
	var lU, bI, lV, bJ, g8, bK, df, g9, ha, bL, dg, lW, dh, bM, di, dj int32
	var hb, lX, hc, bN, hd, he, hf, lY, hg, lZ, bO, l5, hh, dk, dl, hi int32
	var hj, hk, l6, hl, hm, l7, hn, l8, l9, ho, ma, hp, hq, mb, d, dm int32
	var mc int32
	var hr, md, me, mf, dn, mg, mh, mi, mj, mk, ml, mm, mn, mo, mp, mq int64
	var mr, ms, mt, mu, mv, mw, hs, mx, my, mz int64
	_, _, _, _, _, _, _ = iJ, iO, i4, i9, kN, lR, lW
	ht = m.G0
	c = ht - 256
	m.G0 = c
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(aa)+100))
	if bP == 0 {
		goto Z
	}
	hv = *(*int32)(unsafe.Add(a, uint32(bP)+104))
	*(*int32)(unsafe.Add(a, uint32(bP)+104)) = hv + 1
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	do = *(*int32)(unsafe.Add(a, uint32(aI)+92))
	bQ = *(*int32)(unsafe.Add(a, uint32(aa)+100))
	if bQ != 0 {
		goto aa
	}
	dp = do
	dq = aI
ab:
	dr = dp
	ds = dq
	dt = c + 40
	du = c + 36
	dv = c + 44
	dw = c + 32
ac:
	if uint32(dr) < uint32(c) {
		goto ad
	}
	dx = ds
ae:
	hy = 1
	*(*uint8)(unsafe.Add(a, uint32(dx)+72)) = uint8(hy)
	d = 0
a:
	dm = *(*int32)(unsafe.Add(a, uint32(aa)+100))
	if dm != 0 {
		goto af
	}
ag:
	m.G0 = c + 256
	m.StepsLeft = b
	return d
ad:
	e = l0 + 936
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dy != 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	hA = Fn3341(m, e, c+222, 1)
	a = m.M
	b = m.StepsLeft
	if hA == 0 {
		goto ai
	}
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+222)))
	bR = hB
aj:
	S = l0 + 628
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ab = *(*int32)(unsafe.Add(a, uint32(S+hC<<5)))
	if bR&255 == 17 {
		goto ak
	}
	bV = bR
al:
	if bV&255 == 19 {
		goto am
	}
	bX = bV
an:
	if bX&255 == 20 {
		goto ao
	}
	d2 = bX
ap:
	d3 = 0
	d4 = d2&255 - 57
	if d4 != 0 {
		goto aq
	}
	a0 = l0 + 624
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eo = a0 + cd<<5
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ep != 0 {
		goto ar
	}
	cg = 0
	m.StepsLeft = b - 1
	iW = Fn3341(m, e, c+56, cg)
	a = m.M
	b = m.StepsLeft
	if iW == cg {
		d = cg
		goto a
	}
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	iY = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	iZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	et = iX + 1
	ch = iZ
	A = iY
as:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = et
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ch - 1) & 3
	h = l0 + 88
	G = *(*int32)(unsafe.Add(a, uint32(h)+532))
	p = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(G) < uint32(p) {
		goto at
	}
	m.StepsLeft = b - 1
	Fn10874(m, G, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	hw = *(*int32)(unsafe.Add(a, uint32(bQ)+104))
	hx = *(*int32)(unsafe.Add(a, uint32(bQ)+108))
	if uint32(hx) <= uint32(hw) {
		dx = aI
		goto ae
	}
	dr = do
	ds = aI
	dt = c + 40
	du = c + 36
	dv = c + 44
	dw = c + 32
	goto ac
Z:
	hu = *(*int32)(unsafe.Add(a, uint32(aa)+92))
	dp = hu
	dq = aa
	goto ab
ah:
	dz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dy - dz
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dA = (hz + dz) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dA
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dA<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+222)) = uint8(dB)
	bR = dB
	goto aj
ai:
	d = 0
	goto a
s:
	dk = 1
	dl = hh & 255
	if dk<<(uint(dl)%32)&86063 != 0 {
		goto au
	}
	hi = 0
av:
	if hi != 0 {
		d = dk
		goto a
	}
	switch dl - 94 {
	case 0:
		d = dk
		goto a
	default:
	case 7:
		goto aw
	}
l:
	hp = 1
	hq = 0
	m.StepsLeft = b - 1
	mb = Fn2781(m, l0, l1, hp, hp, hq)
	a = m.M
	b = m.StepsLeft
	d = base.B2i32(mb != hq)
	goto a
t:
	m.StepsLeft = b - 1
	Fn11139(m, e, c+56, 312, 936)
	a = m.M
	b = m.StepsLeft
	c1 = *(*int32)(unsafe.Add(a, uint32(gy)))
	li = *(*int32)(unsafe.Add(a, uint32(c1)+68))
	if uint32(bB) < uint32(li) {
		goto ax
	}
ay:
	c3 = 0
	gC = c + 223
	aA = e - 936
	gD = *(*int32)(unsafe.Add(a, uint32(aA)+756))
	if gD != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	lp = Fn3341(m, e, gC, 1)
	a = m.M
	b = m.StepsLeft
	gF = lp
aA:
	if gF == 0 {
		d = c3
		goto a
	}
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gG - gH) & 3
	lq = *(*int32)(unsafe.Add(a, uint32(S+gG<<5)))
	lr = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lr + gH
	c5 = 0
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(c)+223)))
	if ls != 57 {
		bO = c5
		goto m
	}
	lt = m.G0
	c6 = lt - 16
	m.G0 = c6
	x = e - 936
	gI = *(*int32)(unsafe.Add(a, uint32(x)+756))
	if gI != 0 {
		goto aB
	}
	gL = c6 + 15
	m.StepsLeft = b - 1
	lv = Fn3341(m, e, gL, 1)
	a = m.M
	b = m.StepsLeft
	if lv == 0 {
		goto u
	}
	gM = gL
aC:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(gM))))
	if lw == 57 {
		goto u
	}
	lx = *(*int32)(unsafe.Add(a, uint32(x)+756))
	gN = 1
	*(*int32)(unsafe.Add(a, uint32(x)+756)) = lx + gN
	ly = *(*int32)(unsafe.Add(a, uint32(x)+752))
	*(*int32)(unsafe.Add(a, uint32(x)+752)) = (ly - gN) & 3
u:
	m.G0 = c6 + 16
	lz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gO = i + lz<<5
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if lA == 0 {
		goto v
	}
	gP = c + 224
	c7 = l0 + 88
	gQ = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	gR = 0
	lC = *(*int32)(unsafe.Add(a, uint32(c7)+528))
	bC = lB - lC
	gS = bC + 1
	c8 = *(*int32)(unsafe.Add(a, uint32(c7)+8))
	if uint32(gS) < uint32(c8) {
		goto aD
	}
	gV = gR
	gW = gR
aE:
	*(*uint8)(unsafe.Add(a, uint32(gP)+1)) = uint8(gW)
	*(*uint8)(unsafe.Add(a, uint32(gP))) = uint8(gV)
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+225)))
	if lF == 0 {
		goto aF
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+224)))
	if lG == 0 {
		goto v
	}
	lH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(i+(lH+1)&3<<5))))
	bN = lI
aG:
	hd = 255
	if base.B2i32(bN&hd == 17)|base.B2i32(uint32((bN-56)&hd) < 16) != 0 {
		bO = 1
		goto m
	}
	he = bN - 15
	if uint32(he&255) < 64 {
		goto aH
	}
aI:
	lY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lY + hg
	lZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (lZ - hg) & 3
	bO = 0
m:
	m.StepsLeft = b - 1
	l5 = Fn2807(m, l0, 11, lq, l1, l2, c5, 2, c5, bO, 0)
	a = m.M
	b = m.StepsLeft
	d = l5
	goto a
w:
	gc = c + 27
	az = e - 936
	gd = *(*int32)(unsafe.Add(a, uint32(az)+756))
	if gd != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	kN = Fn3341(m, e, gc, 1)
	a = m.M
	b = m.StepsLeft
aK:
	f = 0
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	switch kO - 110 {
	case 0:
		goto aL
	case 1:
		bx = f
		by = 1149
		bz = f
		bA = f
		goto e
	case 2:
		goto aM
	case 3:
		goto aN
	case 4:
		goto aO
	case 5:
		goto aP
	case 6:
		goto aQ
	case 7:
		goto aR
	case 8:
		goto aS
	case 9:
		goto aT
	case 10:
		goto aU
	case 11:
		goto aV
	case 12:
		goto aW
	case 13:
		goto aX
	case 14:
		goto aY
	case 15:
		goto aZ
	default:
	}
	if l4 == 0 {
		goto a0
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if kT != 1 {
		goto x
	}
	kU = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if kU == 1 {
		goto x
	}
	my = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l4)+20)) = my
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 1
x:
	kV = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if kV != 1 {
		goto n
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	if kW == 1 {
		goto n
	}
	mz = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = mz
	*(*int32)(unsafe.Add(a, uint32(l4)+4)) = 1
n:
	kX = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	gh = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kX + gh
	kY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (kY - gh) & 3
	d = v
	goto a
a1:
	kJ = m.G0
	bw = kJ - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = dJ
	*(*int32)(unsafe.Add(a, uint32(bw))) = bT
	m.StepsLeft = b - 1
	kK = Fn10873(m, 8584077, bw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = kK
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	hD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if hD != 0 {
		goto a2
	}
	bS = 0
	dC = c + 56
	m.StepsLeft = b - 1
	hF = Fn3341(m, e, dC, bS)
	a = m.M
	b = m.StepsLeft
	if hF == bS {
		d = bS
		goto a
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dD = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hG + dD
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hH - dD) & 3
	dE = dC
a3:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+hI)+785)))
	if hJ == 1 {
		goto a4
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+222)))
	bV = h8
	goto al
a2:
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dE = l0 + (hE+1)&3<<5 + 624
	goto a3
a4:
	dF = l0 + 624
	dG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dH = dG << 5
	aJ = dF + dH
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	if uint32((aK-17)&255) <= 1 {
		goto a5
	}
	dM = 255
	dN = (aK&dM - 25) & dM
	if uint32(dN) <= 81 {
		goto a6
	}
	dO = 0
a7:
	dP = aK
	dQ = dH
	y = dO
a8:
	aM = 0
	hS = *(*int32)(unsafe.Add(a, uint32(dQ+S)))
	m.StepsLeft = b - 1
	hT = Fn2679(m, l0, y, hS, l2, dP&255)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(hT == aM)|base.B2i32(y == aM) != 0 {
		d = aM
		goto a
	}
	if y == 536870925 {
		goto a9
	}
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hr = *(*int64)(unsafe.Add(a, uint32(S+hV<<5)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = y
	if y == 536870934 {
		goto ba
	}
bb:
	if y == 536871040 {
		goto bc
	}
	dS = 15
bd:
	aN = dS
y:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 0
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(aO)+20))
	hW = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(hW)+4)))
	if hX&7 != 0 {
		goto o
	}
	hY = *(*int32)(unsafe.Add(a, uint32(aO)+96))
	if dT != hY {
		goto o
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	h0 = *(*int32)(unsafe.Add(a, uint32(hZ)+460))
	h1 = *(*int32)(unsafe.Add(a, uint32(h0)+32))
	if h1 != 0 {
		goto o
	}
	d = aN
	goto a
a5:
	hK = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aL = *(*int32)(unsafe.Add(a, uint32(aJ)+16))
	if aL&-268435456 == 268435456 {
		goto be
	}
	bU = aL & -268238848
	if bU != 537001984 {
		goto bf
	}
	ac = 2
f:
	if ac != hL-hK {
		goto bg
	}
	dK = aK
bh:
	dL = dG << 5
	hQ = *(*int32)(unsafe.Add(a, uint32(dF+dL)+16))
	dP = dK
	dQ = dL
	y = hQ
	goto a8
be:
	bT = aL & 268435455
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dJ = *(*int32)(unsafe.Add(a, uint32(dI)+276))
	if uint32(dJ) <= uint32(bT) {
		goto a1
	}
	hM = *(*int32)(unsafe.Add(a, uint32(dI)+272))
	hN = *(*int32)(unsafe.Add(a, uint32(hM+bT<<2)))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+4))
	ac = hO
	goto f
bi:
	ac = 3
	goto f
bf:
	if bU == 536936448 {
		ac = 1
		goto f
	}
	if bU != 536870912 {
		goto bi
	}
	hP = *(*int32)(unsafe.Add(a, uint32(aL&65535*12)+uint32(_consts[12])))
	ac = hP
	goto f
bg:
	dK = 126
	goto bh
a6:
	hR = *(*int32)(unsafe.Add(a, uint32(dN<<2)+uint32(_consts[13])))
	dO = hR
	goto a7
a9:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hU = *(*int32)(unsafe.Add(a, uint32(dR)+168))
	*(*int32)(unsafe.Add(a, uint32(dR)+168)) = hU + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	aN = 16
	goto y
ba:
	if base.I32_wrap_i64(int64(uint64(hr)>>32)) == base.I32_wrap_i64(hr)+5 {
		aN = 19
		goto y
	}
	goto bb
bc:
	dS = 18
	goto bd
o:
	h2 = *(*int32)(unsafe.Add(a, uint32(dT)+24))
	h3 = *(*int32)(unsafe.Add(a, uint32(aO)+160))
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	h5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h6
	md = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c))) = md
	dU = 0
	m.StepsLeft = b - 1
	h7 = Fn3150(m, h5, h4, y, dU, h3, h2, c)
	a = m.M
	b = m.StepsLeft
	if h7 == dU {
		d = aM
		goto a
	}
	d = aN
	goto a
am:
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if h9 != 0 {
		goto bj
	}
	bW = 0
	dV = c + 56
	m.StepsLeft = b - 1
	ib = Fn3341(m, e, dV, bW)
	a = m.M
	b = m.StepsLeft
	if ib == bW {
		d = bW
		goto a
	}
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ic + dW
	id = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (id - dW) & 3
	dX = dV
bk:
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ie)+785)))
	if ig != 0 {
		goto bl
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(c)+222)))
	bX = ih
	goto an
bj:
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dX = l0 + (ia+1)&3<<5 + 624
	goto bk
bl:
	d = 1
	goto a
ao:
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ii != 0 {
		goto bm
	}
	bY = 0
	dY = c + 56
	m.StepsLeft = b - 1
	ik = Fn3341(m, e, dY, bY)
	a = m.M
	b = m.StepsLeft
	if ik == bY {
		d = bY
		goto a
	}
	il = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = il + dZ
	im = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (im - dZ) & 3
	d0 = dY
bn:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(d0))))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(l0+in)+785)))
	if io == 1 {
		goto bo
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(c)+222)))
	d2 = ir
	goto ap
bm:
	ij = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d0 = l0 + (ij+1)&3<<5 + 624
	goto bn
bo:
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d1 = ip << 5
	iq = *(*int32)(unsafe.Add(a, uint32(l0+d1+640)))
	me = *(*int64)(unsafe.Add(a, uint32(d1+S)))
	*(*int64)(unsafe.Add(a, uint32(l0)+924)) = me
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = iq
	d = 32
	goto a
bp:
	kH = m.G0
	bv = kH - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = b0
	*(*int32)(unsafe.Add(a, uint32(bv))) = aP
	m.StepsLeft = b - 1
	kI = Fn10873(m, 8584077, bv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = kI
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	gb = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, gb, 1)
	a = m.M
	b = m.StepsLeft
	d = gb
	goto a
br:
	kF = m.G0
	bu = kF - 16
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = ce
	*(*int32)(unsafe.Add(a, uint32(bu))) = a1
	m.StepsLeft = b - 1
	kG = Fn10873(m, 8584077, bu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = kG
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	ga = 0
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, ga, 1)
	a = m.M
	b = m.StepsLeft
	d = ga
	goto a
g:
	cs = l0 + 756
	jb = *(*int32)(unsafe.Add(a, uint32(cs)))
	eF = 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = jb + eF
	ct = l0 + 752
	jc = *(*int32)(unsafe.Add(a, uint32(ct)))
	*(*int32)(unsafe.Add(a, uint32(ct))) = (jc - eF) & 3
	dn = 0
	*(*int64)(unsafe.Add(a, uint32(c)+188)) = dn
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = dn
	*(*int64)(unsafe.Add(a, uint32(c)+124)) = dn
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+1040))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = jd
	je = int32(*(*uint8)(unsafe.Add(a, uint32(l0+764))))
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(je)
	jf = *(*int32)(unsafe.Add(a, uint32(l0+760)))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = jf
	mg = *(*int64)(unsafe.Add(a, uint32(l0+768)))
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = mg
	T = *(*int32)(unsafe.Add(a, uint32(cs)))
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = T
	i = l0 + 624
	bd = *(*int32)(unsafe.Add(a, uint32(ct)))
	be = i + bd<<5
	mh = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = mh
	mi = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = mi
	mj = *(*int64)(unsafe.Add(a, uint32(be)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = mj
	mk = *(*int64)(unsafe.Add(a, uint32(be)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = mk
	if T != 0 {
		goto bt
	}
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(jh)+68))
	cz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cz
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	cA = l0 + 12
	if aq == cz {
		fp = cy
		fq = cA
		goto z
	}
	eR = c + 224
	m.StepsLeft = b - 1
	ji = Fn3341(m, e, eR, 1)
	a = m.M
	b = m.StepsLeft
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ji == 0 {
		bk = eS
		cE = cy
		cF = cA
		goto A
	}
	cB = eS
	eT = eR
	cC = cy
	cD = cA
bu:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(eT))))
	if jj == 57 {
		bk = cB
		cE = cC
		cF = cD
		goto A
	}
	eU = 1
	eV = cB + eU
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eV
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jk - eU) & 3
	bk = eV
	cE = cC
	cF = cD
A:
	if bk != 0 {
		goto bv
	}
	eY = 0
	m.StepsLeft = b - 1
	jn = Fn3341(m, e, c+224, eY)
	a = m.M
	b = m.StepsLeft
	if jn == eY {
		goto h
	}
bw:
	jo = m.G0
	U = jo - 32
	m.G0 = U
	eZ = l0 + 624
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	e1 = e0 << 5
	bl = eZ + e1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl))))
	if uint32((bm-17)&255) <= 1 {
		goto bx
	}
	m.StepsLeft = b - 1
	jw = Fn3364(m, bm&255)
	a = m.M
	b = m.StepsLeft
	e6 = bm
	e7 = e1
	as = jw
by:
	cI = *(*int32)(unsafe.Add(a, uint32(l0+e7+628)))
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	e8 = *(*int32)(unsafe.Add(a, uint32(jx)+8))
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(e8)+5)))
	if jy&1 == 0 {
		goto bz
	}
bA:
	if as == 536871040 {
		goto bB
	}
	if as != 536870925 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(U))) = 8432773
	m.StepsLeft = b - 1
	jA = Fn2688(m, l0, cI, 171, U)
	a = m.M
	b = m.StepsLeft
	if jA == 0 {
		goto p
	}
	bo = 536870925
q:
	m.G0 = U + 32
	if bo == 0 {
		goto h
	}
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if jD != 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	jF = Fn3341(m, e, c+27, 1)
	a = m.M
	b = m.StepsLeft
	if jF == 0 {
		goto h
	}
	jG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fa = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jG + fa
	jH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jH - fa) & 3
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	fb = jI
bD:
	if fb&255 == 109 {
		bB = cE
		gy = cF
		goto t
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jJ + cJ
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jK - cJ) & 3
	fc = l0 + 624
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fe = fd << 5
	bp = fc + fe
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if uint32((bq-17)&255) <= uint32(cJ) {
		goto bE
	}
	m.StepsLeft = b - 1
	jS = Fn3364(m, bq&255)
	a = m.M
	b = m.StepsLeft
	fj = bq
	fk = fe
	cM = jS
bF:
	jT = *(*int32)(unsafe.Add(a, uint32(l0+fk+628)))
	m.StepsLeft = b - 1
	jU = Fn2679(m, l0, cM, jT, l2, fj&255)
	a = m.M
	b = m.StepsLeft
	if jU != 0 {
		goto bG
	}
	K = 0
bH:
	if K == 0 {
		goto h
	}
	jV = m.G0
	w = jV - 32
	m.G0 = w
	if K == 536870925 {
		goto bI
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hs = *(*int64)(unsafe.Add(a, uint32(l0+jX<<5+628)))
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = K
	if K == 536870934 {
		goto bJ
	}
bK:
	if K == 536871040 {
		goto bL
	}
	fm = 15
bM:
	cN = fm
C:
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = 0
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fn = *(*int32)(unsafe.Add(a, uint32(bs)+20))
	jY = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(jY)+4)))
	if jZ&7 != 0 {
		goto D
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(bs)+96))
	if fn != j0 {
		goto D
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+460))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+32))
	if j3 == 0 {
		goto bN
	}
D:
	j4 = *(*int32)(unsafe.Add(a, uint32(fn)+24))
	j5 = *(*int32)(unsafe.Add(a, uint32(bs)+160))
	j6 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j8 = *(*int32)(unsafe.Add(a, uint32(w)+24))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = j8
	mx = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(w))) = mx
	fo = 0
	m.StepsLeft = b - 1
	j9 = Fn3150(m, j7, j6, K, fo, j5, j4, w)
	a = m.M
	b = m.StepsLeft
	if j9 == fo {
		cO = 0
		goto bO
	}
bN:
	cO = cN
bO:
	m.G0 = w + 32
	if cO != 0 {
		v = cO
		goto w
	}
h:
	d = 0
	goto a
aq:
	if d4 != 14 {
		aq = d3
		goto g
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	is = *(*int32)(unsafe.Add(a, uint32(d5)+8))
	it = *(*int32)(unsafe.Add(a, uint32(is)+4))
	d6 = 32772
	if it&d6 != d6 {
		aq = d3
		goto g
	}
	d7 = l0 + 752
	iu = *(*int32)(unsafe.Add(a, uint32(d7)))
	d8 = 5
	mf = *(*int64)(unsafe.Add(a, uint32(S+iu<<(uint(d8)%32))))
	*(*uint32)(unsafe.Add(a, uint32(d5)+152)) = uint32(mf)
	ad = l0 + 624
	bZ = *(*int32)(unsafe.Add(a, uint32(d7)))
	d9 = ad + bZ<<(uint(d8)%32)
	ea = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if ea != 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	iB = Fn3341(m, e, c+56, 1)
	a = m.M
	b = m.StepsLeft
	if iB == 0 {
		goto bQ
	}
	iC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	iD = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ee = iC + 1
	b2 = iE
	z = iD
bR:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ee
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (b2 - 1) & 3
	g = l0 + 88
	D = *(*int32)(unsafe.Add(a, uint32(g)+532))
	n = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(D) < uint32(n) {
		goto bS
	}
	m.StepsLeft = b - 1
	Fn10874(m, D, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bQ:
	d = 0
	goto a
bP:
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	iw = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	aP = iv - iw
	eb = aP + 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(b0) <= uint32(eb) {
		goto bq
	}
	if uint32(b0) <= uint32(aP) {
		goto bp
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(d9)+8))
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ix = *(*int32)(unsafe.Add(a, uint32(ec+aP<<2)))
	if uint32(b1) < uint32(ix) {
		goto bT
	}
	iy = *(*int32)(unsafe.Add(a, uint32(ec+eb<<2)))
	if !(uint32(iy) <= uint32(b1)) {
		iz = int32(*(*uint8)(unsafe.Add(a, uint32(ad+(bZ+1)&3<<5))))
		hh = iz
		goto s
	}
bT:
	ed = (bZ + 1) & 3
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(ad+ed<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(iA)
	ee = ea
	b2 = ed
	z = b1
	goto bR
E:
	ej = ad + b2<<5
	E = *(*int32)(unsafe.Add(a, uint32(ej)+4))
	F = *(*int32)(unsafe.Add(a, uint32(g)+532))
	o = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uint32(F) < uint32(o) {
		goto bU
	}
	m.StepsLeft = b - 1
	Fn10874(m, F, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	m.StepsLeft = b - 1
	Fn10874(m, aT, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	m.StepsLeft = b - 1
	Fn10874(m, aQ, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.StepsLeft = b - 1
	Fn10874(m, ag, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	m.StepsLeft = b - 1
	Fn10874(m, af, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	ae = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(ae+D<<2)))
	if uint32(iF) <= uint32(z) {
		goto bZ
	}
	aR = 0
b0:
	ef = n - 2
	if uint32(ef) <= uint32(aR) {
		goto b1
	}
	aS = aR
	b3 = ef
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = 1
	eh = int32(uint32(b3-aS)>>(uint(eg)%32)) + aS
	aT = eh + eg
	if uint32(n) <= uint32(aT) {
		goto bV
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(ae+aT<<2)))
	iJ = base.B2i32(uint32(z) < uint32(b4))
	if uint32(z) < uint32(b4) {
		goto b3
	}
	b5 = b3
b4:
	if uint32(z) < uint32(b4) {
		goto b5
	}
	aU = aT
b6:
	if uint32(aU) < uint32(b5) {
		aS = aU
		b3 = b5
		goto b2
	}
	b6 = aU
b7:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = b6
	b7 = b6
F:
	ei = b7
	goto E
bZ:
	af = D + 1
	if uint32(n) <= uint32(af) {
		goto bY
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ae+af<<2)))
	if uint32(z) < uint32(iG) {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = af
	ag = D + 2
	if uint32(n) <= uint32(ag) {
		goto bX
	}
	iH = *(*int32)(unsafe.Add(a, uint32(ae+ag<<2)))
	if uint32(z) < uint32(iH) {
		b7 = af
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = ag
	aQ = D + 3
	if uint32(n) <= uint32(aQ) {
		goto bW
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ae+aQ<<2)))
	if uint32(z) < uint32(iI) {
		b7 = ag
		goto F
	}
	aR = aQ
	goto b0
b8:
	ei = D
	goto E
b1:
	b6 = aR
	goto b7
b3:
	b5 = eh
	goto b4
b5:
	aU = aS
	goto b6
G:
	if ei == en {
		goto b9
	}
	d = 1
	goto a
ca:
	m.StepsLeft = b - 1
	Fn10874(m, aY, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	m.StepsLeft = b - 1
	Fn10874(m, aV, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	m.StepsLeft = b - 1
	Fn10874(m, aj, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	m.StepsLeft = b - 1
	Fn10874(m, ai, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	ah = *(*int32)(unsafe.Add(a, uint32(g)+4))
	iK = *(*int32)(unsafe.Add(a, uint32(ah+F<<2)))
	if uint32(iK) <= uint32(E) {
		goto ce
	}
	aW = 0
cf:
	ek = o - 2
	if uint32(ek) <= uint32(aW) {
		goto cg
	}
	aX = aW
	b8 = ek
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	el = 1
	em = int32(uint32(b8-aX)>>(uint(el)%32)) + aX
	aY = em + el
	if uint32(o) <= uint32(aY) {
		goto ca
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(ah+aY<<2)))
	iO = base.B2i32(uint32(E) < uint32(b9))
	if uint32(E) < uint32(b9) {
		goto ci
	}
	ca = b8
cj:
	if uint32(E) < uint32(b9) {
		goto ck
	}
	aZ = aY
cl:
	if uint32(aZ) < uint32(ca) {
		aX = aZ
		b8 = ca
		goto ch
	}
	cb = aZ
cm:
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = cb
	cc = cb
H:
	en = cc
	goto G
ce:
	ai = F + 1
	if uint32(o) <= uint32(ai) {
		goto cd
	}
	iL = *(*int32)(unsafe.Add(a, uint32(ah+ai<<2)))
	if uint32(E) < uint32(iL) {
		goto cn
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = ai
	aj = F + 2
	if uint32(o) <= uint32(aj) {
		goto cc
	}
	iM = *(*int32)(unsafe.Add(a, uint32(ah+aj<<2)))
	if uint32(E) < uint32(iM) {
		cc = ai
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(g)+532)) = aj
	aV = F + 3
	if uint32(o) <= uint32(aV) {
		goto cb
	}
	iN = *(*int32)(unsafe.Add(a, uint32(ah+aV<<2)))
	if uint32(E) < uint32(iN) {
		cc = aj
		goto H
	}
	aW = aV
	goto cf
cn:
	en = F
	goto G
cg:
	cb = aW
	goto cm
ci:
	ca = em
	goto cj
ck:
	aZ = aX
	goto cl
b9:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(ej))))
	hh = iP
	goto s
I:
	eE = 255
	if base.B2i32(bc&eE == 17)|base.B2i32(uint32((bc-56)&eE) < 16) != 0 {
		aq = 1
		goto g
	}
	aq = base.B2i32(uint32((bc-73)&255) < 6)
	goto g
ar:
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	a1 = iQ - iR
	eq = a1 + 1
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(ce) <= uint32(eq) {
		goto bs
	}
	if uint32(ce) <= uint32(a1) {
		goto br
	}
	cf = *(*int32)(unsafe.Add(a, uint32(eo)+8))
	er = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	iS = *(*int32)(unsafe.Add(a, uint32(er+a1<<2)))
	if uint32(cf) < uint32(iS) {
		goto co
	}
	iT = *(*int32)(unsafe.Add(a, uint32(er+eq<<2)))
	if !(uint32(iT) <= uint32(cf)) {
		iU = int32(*(*uint8)(unsafe.Add(a, uint32(a0+(cd+1)&3<<5))))
		bc = iU
		goto I
	}
co:
	es = (cd + 1) & 3
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(a0+es<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(iV)
	et = ep
	ch = es
	A = cf
	goto as
J:
	ey = a0 + ch<<5
	H = *(*int32)(unsafe.Add(a, uint32(ey)+4))
	I = *(*int32)(unsafe.Add(a, uint32(h)+532))
	q = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(I) < uint32(q) {
		goto cp
	}
	m.StepsLeft = b - 1
	Fn10874(m, I, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	m.StepsLeft = b - 1
	Fn10874(m, a5, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	m.StepsLeft = b - 1
	Fn10874(m, a2, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	m.StepsLeft = b - 1
	Fn10874(m, am, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ct:
	m.StepsLeft = b - 1
	Fn10874(m, al, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	ak = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i0 = *(*int32)(unsafe.Add(a, uint32(ak+G<<2)))
	if uint32(i0) <= uint32(A) {
		goto cu
	}
	a3 = 0
cv:
	eu = p - 2
	if uint32(eu) <= uint32(a3) {
		goto cw
	}
	a4 = a3
	ci = eu
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = 1
	ew = int32(uint32(ci-a4)>>(uint(ev)%32)) + a4
	a5 = ew + ev
	if uint32(p) <= uint32(a5) {
		goto cq
	}
	cj = *(*int32)(unsafe.Add(a, uint32(ak+a5<<2)))
	i4 = base.B2i32(uint32(A) < uint32(cj))
	if uint32(A) < uint32(cj) {
		goto cy
	}
	ck = ci
cz:
	if uint32(A) < uint32(cj) {
		goto cA
	}
	a6 = a5
cB:
	if uint32(a6) < uint32(ck) {
		a4 = a6
		ci = ck
		goto cx
	}
	cl = a6
cC:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = cl
	cm = cl
K:
	ex = cm
	goto J
cu:
	al = G + 1
	if uint32(p) <= uint32(al) {
		goto ct
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(ak+al<<2)))
	if uint32(A) < uint32(i1) {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = al
	am = G + 2
	if uint32(p) <= uint32(am) {
		goto cs
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(ak+am<<2)))
	if uint32(A) < uint32(i2) {
		cm = al
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = am
	a2 = G + 3
	if uint32(p) <= uint32(a2) {
		goto cr
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(ak+a2<<2)))
	if uint32(A) < uint32(i3) {
		cm = am
		goto K
	}
	a3 = a2
	goto cv
cD:
	ex = G
	goto J
cw:
	cl = a3
	goto cC
cy:
	ck = ew
	goto cz
cA:
	a6 = a4
	goto cB
L:
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(ey))))
	if eC != ex {
		goto cE
	}
	eD = ja
cF:
	bc = eD
	goto I
cG:
	m.StepsLeft = b - 1
	Fn10874(m, ba, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	m.StepsLeft = b - 1
	Fn10874(m, a7, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	m.StepsLeft = b - 1
	Fn10874(m, ap, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cJ:
	m.StepsLeft = b - 1
	Fn10874(m, ao, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	an = *(*int32)(unsafe.Add(a, uint32(h)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(an+I<<2)))
	if uint32(i5) <= uint32(H) {
		goto cK
	}
	a8 = 0
cL:
	ez = q - 2
	if uint32(ez) <= uint32(a8) {
		goto cM
	}
	a9 = a8
	cn = ez
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = 1
	eB = int32(uint32(cn-a9)>>(uint(eA)%32)) + a9
	ba = eB + eA
	if uint32(q) <= uint32(ba) {
		goto cG
	}
	co = *(*int32)(unsafe.Add(a, uint32(an+ba<<2)))
	i9 = base.B2i32(uint32(H) < uint32(co))
	if uint32(H) < uint32(co) {
		goto cO
	}
	cp = cn
cP:
	if uint32(H) < uint32(co) {
		goto cQ
	}
	bb = ba
cR:
	if uint32(bb) < uint32(cp) {
		a9 = bb
		cn = cp
		goto cN
	}
	cq = bb
cS:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = cq
	cr = cq
M:
	eC = cr
	goto L
cK:
	ao = I + 1
	if uint32(q) <= uint32(ao) {
		goto cJ
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(an+ao<<2)))
	if uint32(H) < uint32(i6) {
		goto cT
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = ao
	ap = I + 2
	if uint32(q) <= uint32(ap) {
		goto cI
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(an+ap<<2)))
	if uint32(H) < uint32(i7) {
		cr = ao
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = ap
	a7 = I + 3
	if uint32(q) <= uint32(a7) {
		goto cH
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(an+a7<<2)))
	if uint32(H) < uint32(i8) {
		cr = ap
		goto M
	}
	a8 = a7
	goto cL
cT:
	eC = I
	goto L
cM:
	cq = a8
	goto cS
cO:
	cp = eB
	goto cP
cQ:
	bb = a9
	goto cR
cE:
	eD = 1
	goto cF
z:
	fr = c + 28
	m.StepsLeft = b - 1
	fs = Fn2823(m, l0, l2, l3, fr, 1)
	a = m.M
	b = m.StepsLeft
	if fs == 0 {
		goto r
	}
	r = 0
	au = fs
	cP = fr
	u = 2
	ft = dw
	fu = dt
	fv = du
	fw = dv
cU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fx != 0 {
		goto cV
	}
	fB = 0
	m.StepsLeft = b - 1
	kb = Fn3341(m, e, c+223, fB)
	a = m.M
	b = m.StepsLeft
	if kb == fB {
		goto r
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+223)))
	av = kc
cW:
	kd = base.B2i32(au != 20)
	if kd == 0 {
		goto cX
	}
	if av&255 == 94 {
		goto cY
	}
	if uint32((av-79)&255) <= 25 {
		fC = av
		goto N
	}
	bt = u
	V = 1164
O:
	if r <= 0 {
		goto cZ
	}
	if V == 1164 {
		goto c0
	}
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1+c+222))))
	fF = ki
	ax = bt
	W = V
c1:
	fG = *(*int32)(unsafe.Add(a, uint32(W<<2)+uint32(_consts[14])))
	fH = fF & 65535
	if fH != 1164 {
		goto c2
	}
	fI = 0
c3:
	if fI < fG {
		N = r
		Y = ax
		Z = W
		goto d
	}
	if r == 1 {
		goto c4
	}
	cR = r
	cS = c + 220 + r<<1
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(cS))))
	if fJ != 1164 {
		goto c6
	}
	fK = 0
c7:
	if fK < fG {
		goto c8
	}
	fL = 2
	fM = cR - 1
	if uint32(fL) <= uint32(fM) {
		cR = fM
		cS = cS - fL
		goto c5
	}
	N = 0
	Y = ax
	Z = W
d:
	cW = 1
	*(*uint16)(unsafe.Add(a, uint32(c+224+N<<(uint(cW)%32)))) = uint16(Z)
	f8 = 0
	m.StepsLeft = b - 1
	f9 = Fn2823(m, l0, l2, l3, f8, cW)
	a = m.M
	b = m.StepsLeft
	if f9 != 0 {
		r = N + cW
		au = f9
		cP = f8
		u = Y
		ft = 4
		fu = 12
		fv = 8
		fw = 16
		goto cU
	}
r:
	d = 0
	goto a
bt:
	eG = 0
	if T != 1 {
		goto c9
	}
	cw = eG
da:
	eL = 5
	bi = c + 120 + cw<<(uint(eL)%32)
	bj = i + (cw+bd+1)&3<<(uint(eL)%32)
	mt = *(*int64)(unsafe.Add(a, uint32(bj)+24))
	*(*int64)(unsafe.Add(a, uint32(bi)+24)) = mt
	mu = *(*int64)(unsafe.Add(a, uint32(bj)+16))
	*(*int64)(unsafe.Add(a, uint32(bi)+16)) = mu
	mv = *(*int64)(unsafe.Add(a, uint32(bj)+8))
	*(*int64)(unsafe.Add(a, uint32(bi)+8)) = mv
	mw = *(*int64)(unsafe.Add(a, uint32(bj)))
	*(*int64)(unsafe.Add(a, uint32(bi))) = mw
db:
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(jg)+68))
	cx = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	eN = l0 + 12
	if aq == cx {
		fp = eM
		fq = eN
		goto z
	}
	eO = 1
	eP = T - eO
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eP
	eQ = (bd + eO) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eQ
	cB = eP
	eT = i + eQ<<5
	cC = eM
	cD = eN
	goto bu
c9:
	J = c + 152
	cu = eG
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bf = J - 32
	eH = cu + bd
	eI = 3
	eJ = 5
	bg = i + (eH+1)&eI<<(uint(eJ)%32)
	ml = *(*int64)(unsafe.Add(a, uint32(bg)+24))
	*(*int64)(unsafe.Add(a, uint32(bf)+24)) = ml
	mm = *(*int64)(unsafe.Add(a, uint32(bg)+16))
	*(*int64)(unsafe.Add(a, uint32(bf)+16)) = mm
	mn = *(*int64)(unsafe.Add(a, uint32(bg)+8))
	*(*int64)(unsafe.Add(a, uint32(bf)+8)) = mn
	mo = *(*int64)(unsafe.Add(a, uint32(bg)))
	*(*int64)(unsafe.Add(a, uint32(bf))) = mo
	eK = 2
	bh = i + (eH+eK)&eI<<(uint(eJ)%32)
	mp = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(J))) = mp
	mq = *(*int64)(unsafe.Add(a, uint32(bh)+8))
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = mq
	mr = *(*int64)(unsafe.Add(a, uint32(bh)+16))
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(bh)+24))
	*(*int64)(unsafe.Add(a, uint32(J)+24)) = ms
	cv = cu + eK
	if T&-2 != cv {
		J = J - -64
		cu = cv
		goto dc
	}
	if T&1 == 0 {
		goto db
	}
	cw = cv
	goto da
bv:
	eW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bk - eW
	jl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eX = (jl + eW) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eX
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(i+eX<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+224)) = uint8(jm)
	goto bw
dd:
	m.StepsLeft = b - 1
	Fn10874(m, cG, e3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	jp = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	jq = *(*int32)(unsafe.Add(a, uint32(bl)+8))
	bn = *(*int32)(unsafe.Add(a, uint32(bl)+16))
	if bn&-268435456 == 268435456 {
		goto de
	}
	cH = bn & -268238848
	if cH != 537001984 {
		goto df
	}
	ar = 2
i:
	if ar != jq-jp {
		goto dg
	}
	e4 = bm
dh:
	e5 = e0 << 5
	jv = *(*int32)(unsafe.Add(a, uint32(eZ+e5)+16))
	e6 = e4
	e7 = e5
	as = jv
	goto by
de:
	cG = bn & 268435455
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	e3 = *(*int32)(unsafe.Add(a, uint32(e2)+276))
	if uint32(e3) <= uint32(cG) {
		goto dd
	}
	jr = *(*int32)(unsafe.Add(a, uint32(e2)+272))
	js = *(*int32)(unsafe.Add(a, uint32(jr+cG<<2)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+4))
	ar = jt
	goto i
di:
	ar = 3
	goto i
df:
	if cH == 536936448 {
		ar = 1
		goto i
	}
	if cH != 536870912 {
		goto di
	}
	ju = *(*int32)(unsafe.Add(a, uint32(bn&65535*12)+uint32(_consts[12])))
	ar = ju
	goto i
dg:
	e4 = 126
	goto dh
p:
	bo = 0
	goto q
bB:
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 8482065
	m.StepsLeft = b - 1
	jC = Fn2688(m, l0, cI, 171, U+16)
	a = m.M
	b = m.StepsLeft
	if jC != 0 {
		bo = 536871040
		goto q
	}
	goto p
B:
	m.StepsLeft = b - 1
	jB = Fn2679(m, l0, as, cI, l2, e6&255)
	a = m.M
	b = m.StepsLeft
	if jB == 0 {
		goto p
	}
	bo = as
	goto q
bz:
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(e8)+33)))
	if jz&64 == 0 {
		goto B
	}
	goto bA
bC:
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(i+(jE+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+27)) = uint8(e9)
	fb = e9
	goto bD
dj:
	m.StepsLeft = b - 1
	Fn10874(m, cK, fg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bE:
	jL = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	jM = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	br = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	if br&-268435456 == 268435456 {
		goto dk
	}
	cL = br & -268238848
	if cL != 537001984 {
		goto dl
	}
	at = 2
j:
	if at != jM-jL {
		goto dm
	}
	fh = bq
dn:
	fi = fd << 5
	jR = *(*int32)(unsafe.Add(a, uint32(fc+fi)+16))
	fj = fh
	fk = fi
	cM = jR
	goto bF
dk:
	cK = br & 268435455
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+276))
	if uint32(fg) <= uint32(cK) {
		goto dj
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ff)+272))
	jO = *(*int32)(unsafe.Add(a, uint32(jN+cK<<2)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)+4))
	at = jP
	goto j
do:
	at = 3
	goto j
dl:
	if cL == 536936448 {
		at = 1
		goto j
	}
	if cL != 536870912 {
		goto do
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(br&65535*12)+uint32(_consts[12])))
	at = jQ
	goto j
dm:
	fh = 126
	goto dn
bG:
	K = cM
	goto bH
bI:
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jW = *(*int32)(unsafe.Add(a, uint32(fl)+168))
	*(*int32)(unsafe.Add(a, uint32(fl)+168)) = jW + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+920)) = 536870925
	cN = 16
	goto C
bJ:
	if base.I32_wrap_i64(int64(uint64(hs)>>32)) == base.I32_wrap_i64(hs)+5 {
		cN = 19
		goto C
	}
	goto bK
bL:
	fm = 18
	goto bM
cV:
	fy = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fx - fy
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fz = (ka + fy) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fz
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(i+fz<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+223)) = uint8(fA)
	av = fA
	goto cW
P:
	cT = l0 + 756
	kl = *(*int32)(unsafe.Add(a, uint32(cT)))
	fO = 1
	*(*int32)(unsafe.Add(a, uint32(cT))) = kl + fO
	km = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (km - fO) & 3
	fP = *(*int32)(unsafe.Add(a, uint32(cT)))
	if fP != 0 {
		goto dp
	}
	fS = c + 224
	m.StepsLeft = b - 1
	ko = Fn3341(m, e, fS, 2)
	a = m.M
	b = m.StepsLeft
	if ko == 0 {
		goto dq
	}
	fT = fS
dr:
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	if kp != 4 {
		goto ds
	}
	X = 0
	m.StepsLeft = b - 1
	ks = Fn2781(m, l0, X, l2, 1, X)
	a = m.M
	b = m.StepsLeft
	if ks == X {
		d = X
		goto a
	}
	kt = m.G0
	ay = kt - 16
	m.G0 = ay
	fV = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fV != 0 {
		goto dt
	}
	m.StepsLeft = b - 1
	kv = Fn3341(m, l0+936, ay+15, 2)
	a = m.M
	b = m.StepsLeft
	if kv == 0 {
		goto du
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+15)))
	fZ = kw
dv:
	if 5 == fZ {
		goto dw
	}
	f0 = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 189, f0)
	a = m.M
	b = m.StepsLeft
	cU = f0
Q:
	m.G0 = ay + 16
	if cU == 0 {
		d = X
		goto a
	}
	f1 = 1
	f2 = 0
	m.StepsLeft = b - 1
	kx = Fn2781(m, l0, l1, l2, f1, f2)
	a = m.M
	b = m.StepsLeft
	if kx == f2 {
		d = X
		goto a
	}
	f3 = f1
dx:
	f4 = c + 27
	L = e - 936
	ky = *(*int32)(unsafe.Add(a, uint32(L)+756))
	if ky != 0 {
		goto dy
	}
	m.StepsLeft = b - 1
	kB = Fn3341(m, e, f4, 1)
	a = m.M
	b = m.StepsLeft
	if kB != 0 {
		goto dz
	}
	f6 = 0
dA:
	f7 = f6
dB:
	if f7 == 0 {
		d = 0
		goto a
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if kE != 109 {
		v = f3
		goto w
	}
	bB = fp
	gy = fq
	goto t
cZ:
	if V != 1164 {
		N = r
		Y = bt
		Z = V
		goto d
	}
	fN = au
	goto P
N:
	if cP == 0 {
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
	ke = *(*int32)(unsafe.Add(a, uint32(ft)))
	if ke != 1 {
		goto R
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cP)))
	kg = *(*int32)(unsafe.Add(a, uint32(fv)))
	kh = *(*int32)(unsafe.Add(a, uint32(fu)))
	fD = 0
	m.StepsLeft = b - 1
	Fn2623(m, kf, kg, kh, fD)
	a = m.M
	b = m.StepsLeft
	d = fD
	goto a
S:
	fC = 94
	goto N
dC:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 318, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto r
cX:
	if l1|base.B2i32(av&255 != 94) != 0 {
		goto dC
	}
	goto S
cY:
	if l1 == 0 {
		goto S
	}
	bt = u
	V = 1164
	goto O
R:
	fE = fC & 255
	switch fE - 79 {
	case 0:
		goto dD
	case 1, 2:
		goto dE
	default:
		aw = u
	case 15:
		goto dF
	case 25:
		goto dG
	}
k:
	bt = aw
	V = fE + 1043
	goto O
dF:
	if au != 20 {
		aw = u
		goto k
	}
	if r <= 0 {
		goto dH
	}
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(r<<1+c+222))))
	if base.B2i32(cQ == 1164)|base.B2i32(uint32((cQ-1122)&65535) < 10) != 0 {
		fF = cQ
		ax = u
		W = 1138
		goto c1
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 319, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
dD:
	if u != 1 {
		goto dI
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 151, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
dE:
	if u != 0 {
		goto dJ
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 151, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
dG:
	if au != 34 {
		aw = u
		goto k
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 168, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
dJ:
	aw = 1
	goto k
dI:
	aw = 0
	goto k
dH:
	N = r
	Y = u
	Z = 1138
	goto d
c0:
	fN = 1
	goto P
c2:
	kj = *(*int32)(unsafe.Add(a, uint32(fH<<2)+uint32(_consts[14])))
	fI = kj
	goto c3
c4:
	N = 0
	Y = ax
	Z = W
	goto d
c8:
	N = cR - 1
	Y = ax
	Z = W
	goto d
c6:
	kk = *(*int32)(unsafe.Add(a, uint32(fJ<<2)+uint32(_consts[14])))
	fK = kk
	goto c7
dq:
	d = 0
	goto a
dp:
	fQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fP - fQ
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fR = (kn + fQ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fR
	fT = i + fR<<5
	goto dr
ds:
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kq + fU
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (kr - fU) & 3
	f3 = fN
	goto dx
dt:
	fW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fV - fW
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fX = (ku + fW) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fX
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fX<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ay)+15)) = uint8(fY)
	fZ = fY
	goto dv
du:
	cU = 0
	goto Q
dw:
	cU = 1
	goto Q
dy:
	kz = *(*int32)(unsafe.Add(a, uint32(L)+752))
	f5 = 1
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(L+(kz+f5)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(f4))) = uint8(kA)
	f7 = f5
	goto dB
dz:
	kC = *(*int32)(unsafe.Add(a, uint32(L)+756))
	cV = 1
	*(*int32)(unsafe.Add(a, uint32(L)+756)) = kC + cV
	kD = *(*int32)(unsafe.Add(a, uint32(L)+752))
	*(*int32)(unsafe.Add(a, uint32(L)+752)) = (kD - cV) & 3
	f6 = cV
	goto dA
aJ:
	ge = 1
	*(*int32)(unsafe.Add(a, uint32(az)+756)) = gd - ge
	kL = *(*int32)(unsafe.Add(a, uint32(az)+752))
	gf = (kL + ge) & 3
	*(*int32)(unsafe.Add(a, uint32(az)+752)) = gf
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(az+gf<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(gc))) = uint8(kM)
	goto aK
T:
	gw = 0
	m.StepsLeft = b - 1
	lh = Fn2781(m, l0, l1, l2, 1, gw)
	a = m.M
	b = m.StepsLeft
	if lh == gw {
		d = gu
		goto a
	}
	if gv == 1148 {
		goto dK
	}
	gx = 1
dL:
	d = gx
	goto a
dM:
	gt = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, ab, 166, gt)
	a = m.M
	b = m.StepsLeft
	d = gt
	goto a
c:
	c0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c0
	ld = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if ld != 1 {
		gu = c0
		gv = gk
		goto T
	}
	le = *(*int32)(unsafe.Add(a, uint32(c)+28))
	lf = *(*int32)(unsafe.Add(a, uint32(c)+36))
	lg = *(*int32)(unsafe.Add(a, uint32(c)+40))
	m.StepsLeft = b - 1
	Fn2623(m, le, lf, lg, 0)
	a = m.M
	b = m.StepsLeft
	d = c0
	goto a
dN:
	if v == 27 {
		goto dO
	}
	if (v-21)&-7 == 0 {
		goto c
	}
	if v != 13 {
		goto dM
	}
	if gm|(gj|gl) == 1 {
		goto dP
	}
	cZ = 0
	k9 = m.G0
	C = k9 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = cZ
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = ab
	*(*uint8)(unsafe.Add(a, uint32(C)+8)) = uint8(cZ)
	m.StepsLeft = b - 1
	la = Fn2739(m, l0, C+4, 166, C+12)
	a = m.M
	b = m.StepsLeft
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(C)+8)))
	if 3 <= uint32(lb) {
		goto dQ
	}
	m.G0 = C + 16
	if la == 0 {
		d = cZ
		goto a
	}
	if l4 == 0 {
		goto c
	}
	lc = *(*int32)(unsafe.Add(a, uint32(l4)+16))
	if lc == 1 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = 158
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = ab
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = 1
	goto c
dR:
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cY
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	if k2 != 1 {
		goto dS
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	k5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	m.StepsLeft = b - 1
	Fn2623(m, k3, k4, k5, 0)
	a = m.M
	b = m.StepsLeft
	d = cY
	goto a
U:
	if 4 < uint32(v-15) {
		goto dN
	}
	if v == 16 {
		goto dT
	}
	gn = 0
dU:
	if v == 18 {
		goto dV
	}
	cX = gn
dW:
	if cX == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cX
	gp = 0
	gq = 16
	kZ = m.G0
	B = kZ - gq
	m.G0 = B
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = c + gq
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = ab
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(gp)
	m.StepsLeft = b - 1
	k0 = Fn2739(m, l0, B+4, 171, B+12)
	a = m.M
	b = m.StepsLeft
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if 3 <= uint32(k1) {
		goto dX
	}
	m.G0 = B + 16
	if k0 != 0 {
		goto c
	}
	d = gp
	goto a
aL:
	if v&-2 == 30 {
		goto dR
	}
	gj = f
	gk = 1148
	gl = f
	gm = f
	goto U
e:
	if v&-2 != 30 {
		gj = bx
		gk = by
		gl = bz
		gm = bA
		goto U
	}
	gi = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 157, gi, 1)
	a = m.M
	b = m.StepsLeft
	d = gi
	goto a
b:
	bx = f
	by = k
	bz = j
	bA = f
	goto e
aN:
	j = 1
	k = 1151
	goto b
aZ:
	j = f
	k = 1163
	goto b
aY:
	j = f
	k = 1162
	goto b
aX:
	j = f
	k = 1161
	goto b
aW:
	j = f
	k = 1160
	goto b
aV:
	j = f
	k = 1159
	goto b
aU:
	j = f
	k = 1158
	goto b
aT:
	j = f
	k = 1157
	goto b
aS:
	j = f
	k = 1156
	goto b
aR:
	j = f
	k = 1155
	goto b
aQ:
	j = f
	k = 1154
	goto b
aP:
	bx = f
	by = 1153
	bz = f
	bA = 1
	goto e
aO:
	bx = 1
	by = 1152
	bz = f
	bA = f
	goto e
aM:
	j = f
	k = 1150
	goto b
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	kP = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if kP != 1 {
		goto n
	}
	kQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	kS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	gg = 0
	m.StepsLeft = b - 1
	Fn2623(m, kQ, kR, kS, gg)
	a = m.M
	b = m.StepsLeft
	d = gg
	goto a
dT:
	gn = 8432773
	goto dU
dV:
	cX = 8482065
	goto dW
dX:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	gu = cY
	gv = 1148
	goto T
dO:
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gr = *(*int32)(unsafe.Add(a, uint32(k6)+8))
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(gr)+33)))
	k8 = k7 & 65023
	*(*uint16)(unsafe.Add(a, uint32(gr)+33)) = uint16(k8)
	goto c
dP:
	gs = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, ab, 166, gs)
	a = m.M
	b = m.StepsLeft
	d = gs
	goto a
dQ:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
dK:
	gx = 33
	goto dL
ax:
	c2 = bB*20 + 16
	gz = bB
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lj = *(*int32)(unsafe.Add(a, uint32(c1)+64))
	gA = lj + c2
	lk = int32(*(*uint16)(unsafe.Add(a, uint32(gA))))
	ll = lk | 32768
	*(*uint16)(unsafe.Add(a, uint32(gA))) = uint16(ll)
	gB = gz + 1
	lm = *(*int32)(unsafe.Add(a, uint32(c1)+68))
	if uint32(gB) < uint32(lm) {
		c2 = c2 + 20
		gz = gB
		goto dY
	}
	goto ay
az:
	c4 = 1
	*(*int32)(unsafe.Add(a, uint32(aA)+756)) = gD - c4
	ln = *(*int32)(unsafe.Add(a, uint32(aA)+752))
	gE = (ln + c4) & 3
	*(*int32)(unsafe.Add(a, uint32(aA)+752)) = gE
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(aA+gE<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(gC))) = uint8(lo)
	gF = c4
	goto aA
aB:
	gJ = 1
	*(*int32)(unsafe.Add(a, uint32(x)+756)) = gI - gJ
	lu = *(*int32)(unsafe.Add(a, uint32(x)+752))
	gK = (lu + gJ) & 3
	*(*int32)(unsafe.Add(a, uint32(x)+752)) = gK
	gM = x + gK<<5 + 624
	goto aC
v:
	gX = c + 224
	aB = e - 936
	gY = *(*int32)(unsafe.Add(a, uint32(aB)+756))
	if gY != 0 {
		goto dZ
	}
	m.StepsLeft = b - 1
	lL = Fn3341(m, e, gX, 0)
	a = m.M
	b = m.StepsLeft
	g0 = lL
d0:
	if g0 == 0 {
		d = c3
		goto a
	}
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	g1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = lM + g1
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (g2 - g1) & 3
	l = l0 + 88
	O = *(*int32)(unsafe.Add(a, uint32(gO)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l)+532))
	s = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(P) < uint32(s) {
		goto d1
	}
	m.StepsLeft = b - 1
	Fn10874(m, P, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d2:
	m.StepsLeft = b - 1
	Fn10874(m, bC, c8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	if uint32(c8) <= uint32(bC) {
		goto d2
	}
	gT = *(*int32)(unsafe.Add(a, uint32(c7)+4))
	lD = *(*int32)(unsafe.Add(a, uint32(gT+bC<<2)))
	if uint32(lD) <= uint32(gQ) {
		goto d3
	}
	gU = 0
d4:
	gV = gU
	gW = 1
	goto aE
d3:
	lE = *(*int32)(unsafe.Add(a, uint32(gT+gS<<2)))
	gU = base.B2i32(uint32(gQ) < uint32(lE))
	goto d4
aF:
	m.StepsLeft = b - 1
	Fn11114(m, e, 134, 0, 1)
	a = m.M
	b = m.StepsLeft
	d = c3
	goto a
dZ:
	c9 = 1
	*(*int32)(unsafe.Add(a, uint32(aB)+756)) = gY - c9
	lJ = *(*int32)(unsafe.Add(a, uint32(aB)+752))
	gZ = (lJ + c9) & 3
	*(*int32)(unsafe.Add(a, uint32(aB)+752)) = gZ
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(aB+gZ<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(gX))) = uint8(lK)
	g0 = c9
	goto d0
V:
	g7 = i + g2<<5
	Q = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	R = *(*int32)(unsafe.Add(a, uint32(l)+532))
	t = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if uint32(R) < uint32(t) {
		goto d5
	}
	m.StepsLeft = b - 1
	Fn10874(m, R, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	m.StepsLeft = b - 1
	Fn10874(m, bG, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d7:
	m.StepsLeft = b - 1
	Fn10874(m, bD, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d8:
	m.StepsLeft = b - 1
	Fn10874(m, aE, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	m.StepsLeft = b - 1
	Fn10874(m, aD, s)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d1:
	aC = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lN = *(*int32)(unsafe.Add(a, uint32(aC+P<<2)))
	if uint32(lN) <= uint32(O) {
		goto ea
	}
	bE = 0
eb:
	g3 = s - 2
	if uint32(g3) <= uint32(bE) {
		goto ec
	}
	bF = bE
	da = g3
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g4 = 1
	g5 = int32(uint32(da-bF)>>(uint(g4)%32)) + bF
	bG = g5 + g4
	if uint32(s) <= uint32(bG) {
		goto d6
	}
	db = *(*int32)(unsafe.Add(a, uint32(aC+bG<<2)))
	lR = base.B2i32(uint32(O) < uint32(db))
	if uint32(O) < uint32(db) {
		goto ee
	}
	dc = da
ef:
	if uint32(O) < uint32(db) {
		goto eg
	}
	bH = bG
eh:
	if uint32(bH) < uint32(dc) {
		bF = bH
		da = dc
		goto ed
	}
	dd = bH
ei:
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = dd
	de = dd
W:
	g6 = de
	goto V
ea:
	aD = P + 1
	if uint32(s) <= uint32(aD) {
		goto d9
	}
	lO = *(*int32)(unsafe.Add(a, uint32(aC+aD<<2)))
	if uint32(O) < uint32(lO) {
		goto ej
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aD
	aE = P + 2
	if uint32(s) <= uint32(aE) {
		goto d8
	}
	lP = *(*int32)(unsafe.Add(a, uint32(aC+aE<<2)))
	if uint32(O) < uint32(lP) {
		de = aD
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aE
	bD = P + 3
	if uint32(s) <= uint32(bD) {
		goto d7
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(aC+bD<<2)))
	if uint32(O) < uint32(lQ) {
		de = aE
		goto W
	}
	bE = bD
	goto eb
ej:
	g6 = P
	goto V
ec:
	dd = bE
	goto ei
ee:
	dc = g5
	goto ef
eg:
	bH = bF
	goto eh
X:
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(g7))))
	if g6 != hb {
		goto ek
	}
	hc = lX
el:
	bN = hc
	goto aG
em:
	m.StepsLeft = b - 1
	Fn10874(m, bL, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
en:
	m.StepsLeft = b - 1
	Fn10874(m, bI, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eo:
	m.StepsLeft = b - 1
	Fn10874(m, aH, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ep:
	m.StepsLeft = b - 1
	Fn10874(m, aG, t)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lS = *(*int32)(unsafe.Add(a, uint32(aF+R<<2)))
	if uint32(lS) <= uint32(Q) {
		goto eq
	}
	bJ = 0
er:
	g8 = t - 2
	if uint32(g8) <= uint32(bJ) {
		goto es
	}
	bK = bJ
	df = g8
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = 1
	ha = int32(uint32(df-bK)>>(uint(g9)%32)) + bK
	bL = ha + g9
	if uint32(t) <= uint32(bL) {
		goto em
	}
	dg = *(*int32)(unsafe.Add(a, uint32(aF+bL<<2)))
	lW = base.B2i32(uint32(Q) < uint32(dg))
	if uint32(Q) < uint32(dg) {
		goto eu
	}
	dh = df
ev:
	if uint32(Q) < uint32(dg) {
		goto ew
	}
	bM = bL
ex:
	if uint32(bM) < uint32(dh) {
		bK = bM
		df = dh
		goto et
	}
	di = bM
ey:
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = di
	dj = di
Y:
	hb = dj
	goto X
eq:
	aG = R + 1
	if uint32(t) <= uint32(aG) {
		goto ep
	}
	lT = *(*int32)(unsafe.Add(a, uint32(aF+aG<<2)))
	if uint32(Q) < uint32(lT) {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aG
	aH = R + 2
	if uint32(t) <= uint32(aH) {
		goto eo
	}
	lU = *(*int32)(unsafe.Add(a, uint32(aF+aH<<2)))
	if uint32(Q) < uint32(lU) {
		dj = aG
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l)+532)) = aH
	bI = R + 3
	if uint32(t) <= uint32(bI) {
		goto en
	}
	lV = *(*int32)(unsafe.Add(a, uint32(aF+bI<<2)))
	if uint32(Q) < uint32(lV) {
		dj = aH
		goto Y
	}
	bJ = bI
	goto er
ez:
	hb = R
	goto X
es:
	di = bJ
	goto ey
eu:
	dh = ha
	goto ev
ew:
	bM = bK
	goto ex
ek:
	hc = 1
	goto el
aH:
	hf = 1
	if base.I32_wrap_i64(int64(base.Ui64(int64(-288230376151711743))>>(uint(base.I64_extend_i32_u(he))%64)))&hf != 0 {
		bO = hf
		goto m
	}
	goto aI
au:
	hi = base.B2i32(uint32(dl) <= 16)
	goto av
aw:
	hj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if hj != 0 {
		goto eA
	}
	hm = c + 56
	m.StepsLeft = b - 1
	l7 = Fn3341(m, e, hm, 1)
	a = m.M
	b = m.StepsLeft
	if l7 == 0 {
		goto l
	}
	hn = hm
eB:
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(hn))))
	if l8 == 101 {
		goto l
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ho = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = l9 + ho
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (ma - ho) & 3
	goto l
eA:
	hk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hj - hk
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hl = (l6 + hk) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = hl
	hn = ad + hl<<5
	goto eB
af:
	mc = *(*int32)(unsafe.Add(a, uint32(dm)+104))
	*(*int32)(unsafe.Add(a, uint32(dm)+104)) = mc - 1
	goto ag
}
func Fn2852(m *base.Module, l0 int32, l1 int32) int32 {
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
	hc = Fn3351(m, l0+948, db, bI)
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
	hq = Fn3351(m, d, c+76, 2)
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
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619937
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
	hu = Fn3351(m, d, c+159, 1)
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
	lB = Fn3351(m, d, c+128, 2)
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
	*(*int32)(unsafe.Add(a, _consts[7])) = 8604647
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
	*(*int32)(unsafe.Add(a, _consts[7])) = ky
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
	*(*int32)(unsafe.Add(a, _consts[7])) = kw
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
	j0 = Fn3351(m, d, c+128, 1)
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
	W = Fn2838(m, l0, fY, l1, fY, c+128, f)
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
	j4 = Fn3351(m, d, f2, 1)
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
	jK = Fn3351(m, d, fK, 1)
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
	jO = Fn3351(m, d, fP, fQ)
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
	jv = Fn3351(m, d, fo, 1)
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
	jz = Fn3351(m, d, c+128, fu)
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
	jF = Fn3351(m, d, fC, 0)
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
	iQ = Fn3351(m, d, eK, 1)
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
	iZ = Fn3351(m, d, c+128, eT)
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
	hU = Fn3351(m, d, dQ, 1)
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
	h3 = Fn3351(m, d, c+128, 1)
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
	hD = Fn3351(m, d, dH, 1)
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
	hz = Fn3351(m, d, dB, 1)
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
	dE = Fn2842(m, l0, l1, 1057, c+114, c+72)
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
	il = Fn3351(m, d, ed, 1)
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
	iB = Fn3351(m, d, ep, 0)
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
	ji = Fn3351(m, d, fb, 0)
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
	jp = Fn3351(m, d, fe, 1)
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
	jJ = *(*int32)(unsafe.Add(a, uint32(fF<<2)+uint32(_consts[15])))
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
	kq = Fn2838(m, l0, cF, l1, 1, cF, cF)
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
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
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
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	cE = 0
	m.StepsLeft = b - 1
	kp = Fn2839(m, l0, cE, l1, 1, cE, cE)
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
	gj = Fn2842(m, l0, l1, bo, c+114, c+72)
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
	cY = Fn2866(m, l0, l1)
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
	k4 = Fn3351(m, d, c+128, 2)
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
	k9 = Fn3351(m, d, gs, 1)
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
	lf = Fn3351(m, l0+948, aw+15, 2)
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
	lk = Fn3351(m, d, gE, 1)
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
	lq = Fn3351(m, l0+948, ax+15, 2)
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
	gw = Fn2838(m, l0, bp, l1, 1, bp, bp)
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
	gI = Fn2838(m, l0, bq, l1, 1, bq, bq)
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
func Fn6722(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i7, c, bI, eN, eO, a4, I, i8, eP, bJ, g, v, eQ, aB, w, x int32
	var bK, i9, eR, bL, bM, eS, ja, jb, eT, eU, jc, eV, bN, bO, bP, eW int32
	var eX, eY, bQ, eZ, bR, y, bS, jd, e0, bT, bU, bV, e1, e2, e3, bW int32
	var e4, bX, je, e5, bY, bZ, e6, jf, jg, e7, e8, e9, z, b0, jh, fa int32
	var b1, b2, b3, fb, fc, fd, b4, fe, b5, ji, ff, b6, b7, fg, jj, jk int32
	var fh, fi, b8, A, b9, jl, fj, ca, cb, cc, fk, fl, fm, cd, fn, ce int32
	var jm, fo, cf, cg, fp, jn, jo, fq, fr, aC, B, a5, fs, jp, ch, jq int32
	var aD, ft, a6, a7, fu, fv, fw, aE, fx, fy, ci, a8, U, jr, cj, js int32
	var fz, ck, cl, fA, jt, ju, fB, fC, jv, fD, cm, cn, co, fE, fF, fG int32
	var cp, fH, cq, fI, fJ, fK, fL, fM, fN, cr, fO, cs, aF, fP, V, jw int32
	var ct, jx, fQ, cu, cv, fR, jy, jz, fS, fT, jA, fU, cw, cx, cy, fV int32
	var fW, fX, cz, fY, cA, fZ, f0, f1, f2, cB, f3, cC, cD, jB, aG, W int32
	var l, cE, jC, jD, jE, jF, f4, jG, jH, jI, jJ, jK, f5, jL, f6, f7 int32
	var f8, jM, jN, f9, jO, ga, gb, cF, cG, jP, r, jQ, gc, cH, gd, ge int32
	var gf, cI, jR, jS, gg, jT, jU, gh, jV, jW, jX, jY, gi, cJ, jZ, j0 int32
	var j1, gj, a9, h, j2, j3, j4, ba, n, gk, i, aH, cK, gl, gm, gn int32
	var bb, gp, gq, cL, X, j5, cM, j6, gr, cN, cO, gs, j7, j8, gt, gu int32
	var j9, gv, cP, cQ, cR, gw, gx, gy, cS, gz, cT, cU, gA, aI, Y, Z int32
	var aJ, aK, aL, ka, cV, C, aa, gB, aM, aN, J, gC, gD, ab, ac, kb int32
	var cW, gE, kc, gF, cX, cY, gG, kd, ke, gH, gI, kf, gJ, cZ, c0, c1 int32
	var gK, gL, gM, c2, gN, c3, bc, gO, c4, c5, gP, gQ, gR, bd, gS, gT int32
	var c6, ad, kg, c7, kh, gU, c8, c9, gV, ki, kj, gW, gX, kk, gY, da int32
	var db, dc, gZ, g0, g1, dd, g2, de, df, g3, aO, ae, af, aP, aQ, aR int32
	var kl, dg, D, ag, g4, aS, aT, K, g5, g6, ah, ai, km, dh, g7, kn int32
	var g8, di, dj, g9, ko, kp, ha, hb, kq, hc, dk, dl, dm, hd, he, hf int32
	var dn, hg, do, be, hh, hi, kr, dp, hj, hk, hl, bf, hm, hn, dq, aj int32
	var ks, dr, kt, ho, ds, dt, hp, ku, kv, hq, hr, kw, hs, du, dv, dw int32
	var ht, hu, hv, dx, hw, dy, dz, hx, aU, ak, al, aV, aW, aX, kx, dA int32
	var E, am, hy, aY, aZ, L, hz, hA, an, ao, ky, dB, hB, kz, hC, dC int32
	var dD, hD, kA, kB, hE, hF, kC, hG, dE, dF, dG, hH, hI, hJ, dH, hK int32
	var dI, bg, bh, dJ, kD, s, dK, kE, kF, kG, kH, bi, kI, kJ, hL, kK int32
	var kL, kM, dL, hM, kN, hN, hO, dM, dN, dO, kO, kP, hP, kQ, kR, kS int32
	var kT, kU, dP, kV, hQ, bj, kW, o, dQ, kX, kY, kZ, k0, hR, k1, k2 int32
	var k3, k4, k5, k6, hS, k7, hT, hU, hV, k8, k9, hW, la, hX, hY, dR int32
	var dS, lb, t, lc, hZ, dT, h0, h1, h2, dU, ld, le, h3, lf, lg, h4 int32
	var lh, li, lj, lk, h5, dV, ll, lm, ln, h6, lo, dW, h7, h8, lp, lq int32
	var lr, p, u, ls, h9, k, lt, ap, lu, bk, ia, lv, ib, ic, bl, aq int32
	var dX, dY, lw, id, dZ, d0, bm, d1, ie, d2, a0, lx, ar, ly, bn, ig int32
	var ih, ii, bo, as, d3, d4, ij, d5, d6, bp, d7, ik, d8, a1, il, im int32
	var in, lz, lA, io, ip, iq, lB, d, q, bq, lC, ir, is, lD, d9, it int32
	var br, iu, a2, N, bs, ea, bt, iv, eb, iw, ec, ix, iy, ed, lE, iz int32
	var iA, iB, ee, iC, ef, iD, eg, iE, lF, at, eh, ei, ej, ek, iF, iG int32
	var el, lG, iH, iI, lH, bu, lI, em, en, lJ, lK, eo, ep, eq, F, lL int32
	var iJ, lM, er, iK, bv, iL, a3, es, bw, iM, et, iN, eu, iO, iP, ev int32
	var lN, iQ, iR, iS, ew, iT, ex, iU, ey, iV, lO, au, ez, eA, eB, eC int32
	var iW, iX, eD, lP, iY, eE, eF, lQ, lR, eG, eH, eI, G, lS, iZ, lT int32
	var bx, i0, lU, j, lV, lW, lX, e, f int32
	var i1, H, by, lY, lZ, l4, l5, l6, l7, l8, l9, i2, ma, mb, mc, av int64
	var aw, md, me, O, P, mf, bz, i3, mg, mh, mi, ax, ay, mj, mk, Q int64
	var R, ml, bA, i4, mm, mn, mo, az, aA, mp, mq, S, T, mr, bB, i5 int64
	var ms, mt, mu, eJ, eK, mv, mw, bC, bD, mx, bE, i6, my, mz, mA, eL int64
	var eM, mB, mC, bF, bG, mD, bH, mE, mF, mG, mH int64
	_, _, _ = jZ, kR, ll
	i7 = m.G0
	c = i7 - 32
	m.G0 = c
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eN = *(*int32)(unsafe.Add(a, uint32(bI)+1888))
	if eN == 0 {
		goto aw
	}
	aB = eN
ax:
	by = base.I64_extend_i32_u(l1) | base.I64_extend_i32_u(l3)<<32
	w = aB + l1&2047<<6
	lY = *(*int64)(unsafe.Add(a, uint32(w)))
	if by != lY {
		goto E
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+8))
	bK = *(*int32)(unsafe.Add(a, uint32(x)))
	if bK&1024 == 0 {
		goto ay
	}
	jc = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bK&64 != 0 {
		goto az
	}
	eV = jc
aA:
	bN = 0
	if l3 == bN {
		bR = bN
		goto F
	}
	bO = eV
	bP = l2
	eW = l3
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if eX == eY {
		goto aC
	}
	bR = eX - eY
F:
	if bR == 0 {
		e = c
		f = x
		goto a
	}
E:
	lZ = *(*int64)(unsafe.Add(a, uint32(w)+16))
	if lZ != by {
		goto r
	}
	y = *(*int32)(unsafe.Add(a, uint32(w)+24))
	bS = *(*int32)(unsafe.Add(a, uint32(y)))
	if bS&1024 != 0 {
		goto aD
	}
	if l3 == 0 {
		e = c
		f = y
		goto a
	}
	je = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bS&64 != 0 {
		goto aE
	}
	e5 = je
aF:
	bY = l2
	bZ = e5
	e6 = l3
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = int32(*(*uint16)(unsafe.Add(a, uint32(bZ))))
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if jf != jg {
		goto r
	}
	e7 = 1
	e8 = e6 - e7
	if e8 != 0 {
		bY = bY + e7
		bZ = bZ + 2
		e6 = e8
		goto aG
	}
	e = c
	f = y
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return f
f:
	a5 = l1 * -1640531527
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jp = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[16])))
	ch = *(*int32)(unsafe.Add(a, uint32(jp)))
	jq = *(*int32)(unsafe.Add(a, uint32(ch)+12))
	if jq == 0 {
		goto aH
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	ft = -2
	a6 = a5 & ft
	if uint32(a5) <= 1 {
		goto aI
	}
	a7 = a6
aJ:
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	fv = int32(uint32(a7) >> (uint(fu) % 32))
	fw = fv << 2
	aE = *(*int32)(unsafe.Add(a, uint32(aD+fw)))
	if aE == 0 {
		ba = a6
		goto g
	}
	fx = 32 - fu
	if aD != 0 {
		goto aK
	}
	fy = 0
aL:
	ci = aD + fy<<2
	if aE&-2 != a7 {
		goto s
	}
	a8 = fw + ci
	U = *(*int32)(unsafe.Add(a, uint32(a8)))
	jr = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if jr != l3 {
		goto s
	}
	cj = *(*int32)(unsafe.Add(a, uint32(U)))
	if cj&1024 == 0 {
		goto aM
	}
	jv = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if cj&64 != 0 {
		goto aN
	}
	fD = jv
aO:
	cm = 0
	if l3 == cm {
		cq = cm
		goto G
	}
	cn = fD
	co = l2
	fE = l3
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(cn))))
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	if fF == fG {
		goto aQ
	}
	cq = fF - fG
G:
	if cq == 0 {
		aG = aE
		W = a8
		goto h
	}
s:
	fI = -1
	fJ = int32(int64(fI<<(uint(fx)%32)) ^ int64(fI))
	fK = fJ & (fv + 1)
	fL = fK << 2
	fM = aD + fL
	fN = *(*int32)(unsafe.Add(a, uint32(fM)))
	if fN == 0 {
		ba = a6
		goto g
	}
	cr = fM
	fO = fK
	cs = fN
	aF = fL + ci
	fP = 1
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cs&-2 != a7 {
		goto t
	}
	V = *(*int32)(unsafe.Add(a, uint32(aF)))
	jw = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if jw != l3 {
		goto t
	}
	ct = *(*int32)(unsafe.Add(a, uint32(V)))
	if ct&1024 == 0 {
		goto aS
	}
	jA = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if ct&64 != 0 {
		goto aT
	}
	fU = jA
aU:
	cw = 0
	if l3 == cw {
		cA = cw
		goto H
	}
	cx = fU
	cy = l2
	fV = l3
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(cx))))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	if fW == fX {
		goto aW
	}
	cA = fW - fX
H:
	if cA == 0 {
		cC = cr
		cD = aF
		goto I
	}
t:
	fZ = fP + 1
	f0 = (fZ + fO) & fJ
	f1 = f0 << 2
	f2 = ci + f1
	cB = f1 + aD
	f3 = *(*int32)(unsafe.Add(a, uint32(cB)))
	if f3 != 0 {
		cr = cB
		fO = f0
		cs = f3
		aF = f2
		fP = fZ
		goto aR
	}
	cC = cB
	cD = f2
I:
	jB = *(*int32)(unsafe.Add(a, uint32(cC)))
	aG = jB
	W = cD
h:
	if uint32(aG) < 2 {
		ba = a6
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(W)))
	if l == 0 {
		goto d
	}
	cE = l & -1048576
	jC = *(*int32)(unsafe.Add(a, uint32(cE)))
	if jC != 0 {
		goto d
	}
	jD = *(*int32)(unsafe.Add(a, uint32(cE)+32))
	jE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jD)+8))))
	if jE != 0 {
		goto aX
	}
	f5 = cE - -64
	jL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f5+int32(uint32(l)>>6)&16380-256)))))
	f6 = int32(uint32(l) >> 3)
	if int32(uint32(jL)>>(uint(f6)%32))&1 != 0 {
		goto d
	}
	f7 = 1
	f8 = f6&131071 + f7
	jM = 0
	jN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f5+int32(uint32(f8)>>3)&32764-256)))))
	if int32(uint32(jN)>>(uint(f8)%32))&f7 == jM {
		goto d
	}
	f9 = 7
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	ga = *(*int32)(unsafe.Add(a, uint32(jO<<2)+uint32(_consts[11])))
	if uint32(f9) <= uint32(ga) {
		goto aY
	}
	gb = ga
aZ:
	cF = l | gb
	cG = 0
	jP = m.G0
	r = jP - 16
	m.G0 = r
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(cG)
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(cG)
	jQ = m.G1
	gc = *(*int32)(unsafe.Add(a, uint32(jQ+172)))
	if gc != 0 {
		goto a0
	}
	gf = cG
a1:
	cI = cF & -1048576
	jR = *(*int32)(unsafe.Add(a, uint32(cI)))
	if jR == 0 {
		goto a2
	}
	jS = *(*int32)(unsafe.Add(a, uint32(cF&-8-8)))
	gg = jS & -4
a3:
	jT = *(*int32)(unsafe.Add(a, uint32(gg)))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)+12))
	if jU != 1 {
		goto a4
	}
	gi = gf
a5:
	if gi == 0 {
		goto J
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cJ == 0 {
		goto J
	}
	jZ = 8
	j0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cJ)+8))))
	j1 = j0 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cJ)+8)), uint32(j1))
J:
	m.G0 = r + 16
d:
	a9 = *(*int32)(unsafe.Add(a, uint32(W)))
	if B != 0 {
		e = c
		f = a9
		goto a
	}
	l6 = int64(*(*uint32)(unsafe.Add(a, uint32(a9)+4)))
	h = aC + l1&2047<<6
	j2 = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = j2
	l7 = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = l7
	l8 = *(*int64)(unsafe.Add(a, uint32(h)+16))
	l9 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = l9
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = l8
	j3 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	j4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = j4
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = j3
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(l1) | l6<<32
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a9
	e = c
	f = a9
	goto a
r:
	l4 = *(*int64)(unsafe.Add(a, uint32(w)+32))
	if l4 != by {
		goto u
	}
	z = *(*int32)(unsafe.Add(a, uint32(w)+40))
	b0 = *(*int32)(unsafe.Add(a, uint32(z)))
	if b0&1024 != 0 {
		goto a6
	}
	if l3 == 0 {
		e = c
		f = z
		goto a
	}
	ji = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if b0&64 != 0 {
		goto a7
	}
	ff = ji
a8:
	b6 = l2
	b7 = ff
	fg = l3
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(b7))))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if jj != jk {
		goto u
	}
	fh = 1
	fi = fg - fh
	if fi != 0 {
		b6 = b6 + fh
		b7 = b7 + 2
		fg = fi
		goto a9
	}
	e = c
	f = z
	goto a
ba:
	e9 = 0
	*(*int32)(unsafe.Add(a, uint32(bI)+1888)) = e9
	aC = e9
	B = eO
	goto f
aw:
	eO = 1
	i1 = base.I64_extend_i32_u(eO) * base.I64_extend_i32_u(int32(131072))
	if base.I32_wrap_i64(int64(uint64(i1)>>32)) != 0 {
		goto bb
	}
	a4 = base.I32_wrap_i64(i1)
bc:
	m.StepsLeft = b - 1
	I = Fn1061(m, a4)
	a = m.M
	b = m.StepsLeft
	if I == 0 {
		goto K
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(I-4))))
	eP = 0
	if base.B2i32(i8&3 == eP)|base.B2i32(a4 == eP) != 0 {
		goto K
	}
	base.MemoryFill(m, I, int32(0), a4)
K:
	if I == 0 {
		goto ba
	}
	bJ = -131072
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = bJ + I
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))) = v
	H = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = v
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21]))) = v
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))) = v
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))) = v
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = v
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = v
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))) = H
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = v
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = H
	eQ = bJ + 128
	if eQ != 0 {
		bJ = eQ
		goto bd
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+1888)) = I
	aB = I
	goto ax
bb:
	a4 = -1
	goto bc
ay:
	if l3 == 0 {
		e = c
		f = x
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bK&64 != 0 {
		goto be
	}
	eR = i9
bf:
	bL = l2
	bM = eR
	eS = l3
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	if ja != jb {
		goto E
	}
	eT = 1
	eU = eS - eT
	if eU != 0 {
		bL = bL + eT
		bM = bM + 2
		eS = eU
		goto bg
	}
	e = c
	f = x
	goto a
be:
	eR = x + 8
	goto bf
az:
	eV = x + 8
	goto aA
aC:
	bQ = 1
	eZ = eW - bQ
	if eZ != 0 {
		bO = bO + bQ
		bP = bP + bQ
		eW = eZ
		goto aB
	}
	bR = bN
	goto F
aD:
	jd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if bS&64 != 0 {
		goto bh
	}
	e0 = jd
bi:
	bT = 0
	if l3 == bT {
		bX = bT
		goto L
	}
	bU = e0
	bV = l2
	e1 = l3
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if e2 == e3 {
		goto bk
	}
	bX = e2 - e3
L:
	if bX != 0 {
		goto r
	}
	e = c
	f = y
	goto a
bh:
	e0 = y + 8
	goto bi
bk:
	bW = 1
	e4 = e1 - bW
	if e4 != 0 {
		bU = bU + bW
		bV = bV + bW
		e1 = e4
		goto bj
	}
	bX = bT
	goto L
aE:
	e5 = y + 8
	goto aF
u:
	b8 = 0
	l5 = *(*int64)(unsafe.Add(a, uint32(w)+48))
	if l5 != by {
		aC = aB
		B = b8
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(w)+56))
	b9 = *(*int32)(unsafe.Add(a, uint32(A)))
	if b9&1024 != 0 {
		goto bl
	}
	if l3 == 0 {
		e = c
		f = A
		goto a
	}
	jm = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if b9&64 != 0 {
		goto bm
	}
	fo = jm
bn:
	cf = l2
	cg = fo
	fp = l3
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if jn != jo {
		aC = aB
		B = b8
		goto f
	}
	fq = 1
	fr = fp - fq
	if fr != 0 {
		cf = cf + fq
		cg = cg + 2
		fp = fr
		goto bo
	}
	e = c
	f = A
	goto a
a6:
	jh = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if b0&64 != 0 {
		goto bp
	}
	fa = jh
bq:
	b1 = 0
	if l3 == b1 {
		b5 = b1
		goto M
	}
	b2 = fa
	b3 = l2
	fb = l3
br:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(b2))))
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if fc == fd {
		goto bs
	}
	b5 = fc - fd
M:
	if b5 != 0 {
		goto u
	}
	e = c
	f = z
	goto a
bp:
	fa = z + 8
	goto bq
bs:
	b4 = 1
	fe = fb - b4
	if fe != 0 {
		b2 = b2 + b4
		b3 = b3 + b4
		fb = fe
		goto br
	}
	b5 = b1
	goto M
a7:
	ff = z + 8
	goto a8
bl:
	jl = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if b9&64 != 0 {
		goto bt
	}
	fj = jl
bu:
	ca = 0
	if l3 == ca {
		ce = ca
		goto N
	}
	cb = fj
	cc = l2
	fk = l3
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if fl == fm {
		goto bw
	}
	ce = fl - fm
N:
	if ce != 0 {
		aC = aB
		B = b8
		goto f
	}
	e = c
	f = A
	goto a
bt:
	fj = A + 8
	goto bu
bw:
	cd = 1
	fn = fk - cd
	if fn != 0 {
		cb = cb + cd
		cc = cc + cd
		fk = fn
		goto bv
	}
	ce = ca
	goto N
bm:
	fo = A + 8
	goto bn
g:
	n = *(*int32)(unsafe.Add(a, uint32(fs)+uint32(_consts[33])))
	gk = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gk
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	if uint32(a5) <= 1 {
		goto bx
	}
	i = ba
by:
	aH = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if aH == 0 {
		goto bz
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if c5 == 0 {
		goto bA
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(aH)))
	gP = base.I32_wrap_i64(i3) & 255
	gQ = int32(uint32(i) >> (uint(gP) % 32))
	gR = 2
	bd = c5 + gQ<<(uint(gR)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bd
	gS = 32 - gP
	gT = bd + int32(1)<<(uint(gS)%32)<<(uint(gR)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gT
	c6 = *(*int32)(unsafe.Add(a, uint32(bd)))
	if c6 == 0 {
		goto bB
	}
	if c6&-2 != i {
		goto i
	}
	ad = *(*int32)(unsafe.Add(a, uint32(gT)))
	kg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if kg != l3 {
		goto i
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(ad)))
	if c7&1024 == 0 {
		goto bC
	}
	kk = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if c7&64 != 0 {
		goto bD
	}
	gY = kk
bE:
	da = 0
	if l3 == da {
		de = da
		goto O
	}
	db = gY
	dc = l2
	gZ = l3
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(db))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	if g0 == g1 {
		goto bG
	}
	de = g0 - g1
O:
	if de != 0 {
		goto i
	}
P:
	mh = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bA = mh
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	hh = base.I32_wrap_i64(bA)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hh
	hi = base.I32_wrap_i64(int64(uint64(bA) >> 32))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hi
	if hh == 0 {
		goto R
	}
	kr = *(*int32)(unsafe.Add(a, uint32(hi)))
	if 1 < uint32(kr) {
		goto e
	}
R:
	dp = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dp == 0 {
		goto e
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(n)))
	hj = base.I32_wrap_i64(i4) & 255
	hk = int32(uint32(i) >> (uint(hj) % 32))
	hl = 2
	bf = dp + hk<<(uint(hl)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bf
	hm = 32 - hj
	hn = bf + int32(1)<<(uint(hm)%32)<<(uint(hl)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hn
	dq = *(*int32)(unsafe.Add(a, uint32(bf)))
	if dq == 0 {
		goto bH
	}
	if dq&-2 != i {
		goto j
	}
	aj = *(*int32)(unsafe.Add(a, uint32(hn)))
	ks = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ks != l3 {
		goto j
	}
	dr = *(*int32)(unsafe.Add(a, uint32(aj)))
	if dr&1024 == 0 {
		goto bI
	}
	kw = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if dr&64 != 0 {
		goto bJ
	}
	hs = kw
bK:
	du = 0
	if l3 == du {
		dy = du
		goto S
	}
	dv = hs
	dw = l2
	ht = l3
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if hu == hv {
		goto bM
	}
	dy = hu - hv
S:
	if dy != 0 {
		goto j
	}
T:
	mn = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bB = mn
U:
	bh = base.I32_wrap_i64(bB)
	if bh == 0 {
		goto e
	}
	dJ = base.I32_wrap_i64(int64(uint64(bB) >> 32))
	kD = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if uint32(kD) < 2 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(bh)))
	dK = s & -1048576
	kE = *(*int32)(unsafe.Add(a, uint32(dK)))
	if kE != 0 {
		goto V
	}
	kF = *(*int32)(unsafe.Add(a, uint32(dK)+32))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+12))
	if kG != 4 {
		goto V
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if kH&8 == 0 {
		goto c
	}
	bi = s & -1048576
	kI = *(*int32)(unsafe.Add(a, uint32(bi)))
	if kI == 0 {
		goto bN
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(s-8)))
	hL = kJ & -4
bO:
	kK = *(*int32)(unsafe.Add(a, uint32(hL)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)+12))
	if int32(1)<<(uint(kL)%32)&28 == 0 {
		goto c
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	dL = *(*int32)(unsafe.Add(a, uint32(kM)+3752))
	if dL == 0 {
		goto c
	}
	hM = int32(uint32(s) >> 3)
	kN = *(*int32)(unsafe.Add(a, uint32(s&-4096)+16))
	hN = 5
	hO = hM&511 + kN<<(uint(hN)%32)
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	if uint32(dM<<(uint(hN)%32)) <= uint32(hO+1) {
		goto c
	}
	dN = int32(uint32(hO) >> 5)
	if uint32(dM) <= uint32(dN) {
		goto bP
	}
	dO = int32(1) << (uint(hM) % 32)
	kO = *(*int32)(unsafe.Add(a, uint32(dL)))
	kP = *(*int32)(unsafe.Add(a, uint32(kO+dN<<2)))
	if dO&kP == 0 {
		goto c
	}
	hP = bi + int32(uint32(s)>>6)&16380 - 192
	kQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hP)))))
	if kQ&dO != 0 {
		goto c
	}
	kR = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(hP))), base.Ui32(dO)))
c:
	kS = 0
	kT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dK+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(kT)>>(uint(int32(uint32(s)>>3))%32))&1 == kS {
		goto e
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dJ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bh
	hQ = dJ
	bj = bh
bQ:
	kW = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if uint32(kW) < 2 {
		goto W
	}
	o = *(*int32)(unsafe.Add(a, uint32(bj)))
	if o == 0 {
		goto k
	}
	dQ = o & -1048576
	kX = *(*int32)(unsafe.Add(a, uint32(dQ)))
	if kX != 0 {
		goto k
	}
	kY = *(*int32)(unsafe.Add(a, uint32(dQ)+32))
	kZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kY)+8))))
	if kZ != 0 {
		goto bR
	}
	hS = dQ - -64
	k7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hS+int32(uint32(o)>>6)&16380-256)))))
	hT = int32(uint32(o) >> 3)
	if int32(uint32(k7)>>(uint(hT)%32))&1 != 0 {
		goto k
	}
	hU = 1
	hV = hT&131071 + hU
	k8 = 0
	k9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hS+int32(uint32(hV)>>3)&32764-256)))))
	if int32(uint32(k9)>>(uint(hV)%32))&hU == k8 {
		goto k
	}
	hW = 7
	la = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	hX = *(*int32)(unsafe.Add(a, uint32(la<<2)+uint32(_consts[11])))
	if uint32(hW) <= uint32(hX) {
		goto bS
	}
	hY = hX
bT:
	dR = o | hY
	dS = 0
	lb = m.G0
	t = lb - 16
	m.G0 = t
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(dS)
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(dS)
	lc = m.G1
	hZ = *(*int32)(unsafe.Add(a, uint32(lc+172)))
	if hZ != 0 {
		goto bU
	}
	h2 = dS
bV:
	dU = dR & -1048576
	ld = *(*int32)(unsafe.Add(a, uint32(dU)))
	if ld == 0 {
		goto bW
	}
	le = *(*int32)(unsafe.Add(a, uint32(dR&-8-8)))
	h3 = le & -4
bX:
	lf = *(*int32)(unsafe.Add(a, uint32(h3)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)+12))
	if lg != 1 {
		goto bY
	}
	h5 = h2
bZ:
	if h5 == 0 {
		goto X
	}
	dV = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if dV == 0 {
		goto X
	}
	ll = 8
	lm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dV)+8))))
	ln = lm - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dV)+8)), uint32(ln))
X:
	m.G0 = t + 16
k:
	lo = *(*int32)(unsafe.Add(a, uint32(bj)))
	d = c
	q = lo
	bq = B
v:
	if q == 0 {
		goto b0
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if lC&128 != 0 {
		goto w
	}
	ir = -2
	is = int32(uint32(q) >> 3)
	lD = *(*int32)(unsafe.Add(a, uint32(q&-4096)+16))
	d9 = is&511 + lD<<5
	it = 1
	br = int32(uint32(d9+it) >> 15)
	iu = br * -1640531527
	if uint32(iu) <= uint32(it) {
		goto b1
	}
	a2 = iu & ir
b2:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bs = N + 1864
	ea = 0
	bt = *(*int32)(unsafe.Add(a, uint32(N)+1872))
	if bt == ea {
		eo = ea
		ep = ea
		goto x
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(bs)))
	iv = base.I32_wrap_i64(i5) & 255
	eb = int32(uint32(a2) >> (uint(iv) % 32))
	iw = 2
	ec = bt + eb<<(uint(iw)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ec
	ix = 32 - iv
	iy = bt + int32(1)<<(uint(ix)%32)<<(uint(iw)%32) + eb<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iy
	ed = *(*int32)(unsafe.Add(a, uint32(ec)))
	if ed == 0 {
		goto b3
	}
	if ed&-2 != a2 {
		goto Y
	}
	lE = *(*int32)(unsafe.Add(a, uint32(iy)))
	if lE != br {
		goto Y
	}
	mt = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bE = mt
Z:
	em = base.I32_wrap_i64(int64(uint64(bE) >> 32))
	en = base.I32_wrap_i64(bE)
	if en == 0 {
		goto b4
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(em)))
	if uint32(lJ) < 2 {
		eo = em
		ep = en
		goto x
	}
	lK = *(*int32)(unsafe.Add(a, uint32(en)+4))
	er = lK
aa:
	if er != 0 {
		goto b5
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	e = d
	f = 0
	goto a
aH:
	ba = a5 & -2
	goto g
aI:
	a7 = ft
	goto aJ
aK:
	fy = int32(1) << (uint(fx) % 32)
	goto aL
aM:
	if l3 == 0 {
		aG = aE
		W = a8
		goto h
	}
	js = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if cj&64 != 0 {
		goto b6
	}
	fz = js
b7:
	ck = l2
	cl = fz
	fA = l3
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if jt != ju {
		goto s
	}
	fB = 1
	fC = fA - fB
	if fC != 0 {
		ck = ck + fB
		cl = cl + 2
		fA = fC
		goto b8
	}
	aG = aE
	W = a8
	goto h
b6:
	fz = U + 8
	goto b7
aN:
	fD = U + 8
	goto aO
aQ:
	cp = 1
	fH = fE - cp
	if fH != 0 {
		cn = cn + cp
		co = co + cp
		fE = fH
		goto aP
	}
	cq = cm
	goto G
aS:
	if l3 == 0 {
		cC = cr
		cD = aF
		goto I
	}
	jx = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if ct&64 != 0 {
		goto b9
	}
	fQ = jx
ca:
	cu = l2
	cv = fQ
	fR = l3
cb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	if jy != jz {
		goto t
	}
	fS = 1
	fT = fR - fS
	if fT != 0 {
		cu = cu + fS
		cv = cv + 2
		fR = fT
		goto cb
	}
	aG = cs
	W = aF
	goto h
b9:
	fQ = V + 8
	goto ca
aT:
	fU = V + 8
	goto aU
aW:
	cz = 1
	fY = fV - cz
	if fY != 0 {
		cx = cx + cz
		cy = cy + cz
		fV = fY
		goto aV
	}
	cA = cw
	goto H
aX:
	jF = 0
	f4 = l & -1048576
	jG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f4|int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(jG)>>(uint(int32(uint32(l)>>3))%32))&1 == jF {
		goto cc
	}
cd:
	goto d
cc:
	jH = *(*int32)(unsafe.Add(a, uint32(f4)+32))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)+4))
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, jI, l, jK)
	a = m.M
	b = m.StepsLeft
	goto cd
aY:
	gb = f9
	goto aZ
a0:
	cH = *(*int32)(unsafe.Add(a, uint32(gc)+76))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cH
	if cH != 0 {
		goto ce
	}
cf:
	ge = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(ge)
	gf = ge
	goto a1
ce:
	gd = 0
	m.StepsLeft = b - 1
	Fn1154(m, cH, 8495374, gd, r+8, 31, gd)
	a = m.M
	b = m.StepsLeft
	goto cf
cg:
	gj = 0
	m.StepsLeft = b - 1
	Fn10874(m, gj, gj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	gg = cI + 32
	goto a3
a4:
	gh = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	jV = *(*int32)(unsafe.Add(a, uint32(gh)+3444))
	if jV == 0 {
		goto cg
	}
	jW = *(*int32)(unsafe.Add(a, uint32(gh)+3440))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	m.StepsLeft = b - 1
	Fn3524(m, jX, cF)
	a = m.M
	b = m.StepsLeft
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	gi = jY
	goto a5
bx:
	i = -2
	goto by
w:
	if bq != 0 {
		e = d
		f = q
		goto a
	}
	mE = int64(*(*uint32)(unsafe.Add(a, uint32(q)+4)))
	j = aC + l1&2047<<6
	lV = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = lV
	mF = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = mF
	mG = *(*int64)(unsafe.Add(a, uint32(j)+16))
	mH = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = mH
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = mG
	lW = *(*int32)(unsafe.Add(a, uint32(j)+24))
	lX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = lX
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = lW
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(l1) | mE<<32
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	e = d
	f = q
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eo
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ep
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = br
	eq = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = b - 1
	F = Fn1061(m, eq)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto ab
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(F-4))))
	iJ = 0
	if base.B2i32(lL&3 == iJ)|base.B2i32(eq == iJ) != 0 {
		goto ab
	}
	base.MemoryFill(m, F, int32(0), eq)
ab:
	if F != 0 {
		goto ch
	}
ci:
	er = 0
	goto aa
cj:
	iI = 0
	lH = m.G0
	bu = lH - 16
	m.G0 = bu
	*(*int32)(unsafe.Add(a, uint32(bu)+4)) = iI
	*(*int32)(unsafe.Add(a, uint32(bu))) = iI
	m.StepsLeft = b - 1
	lI = Fn10873(m, 8584077, bu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = lI
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h7 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	lp = *(*int32)(unsafe.Add(a, uint32(h8)+944))
	if lp == h7 {
		goto cj
	}
	lq = *(*int32)(unsafe.Add(a, uint32(h8)+940))
	lr = *(*int32)(unsafe.Add(a, uint32(lq)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = lr
	m.StepsLeft = b - 1
	p = Fn5983(m, l0, l2, l3, l1)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto ck
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(u-11) < 4294967286 {
		goto b
	}
	ls = *(*int32)(unsafe.Add(a, uint32(p)+8))
	h9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if h9&64 != 0 {
		goto cl
	}
	k = ls
cm:
	if h9&1024 != 0 {
		goto cn
	}
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if 9 < uint32((lx-48)&65535) {
		goto b
	}
	ar = 0
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bn = (ly - 48) & 255
	if bn != 0 {
		goto co
	}
	if u != 1 {
		a1 = ar
		goto l
	}
	d8 = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d8
	a1 = 1
l:
	if a1 == 0 {
		goto b
	}
cp:
	il = *(*int32)(unsafe.Add(a, uint32(c)+8))
	im = *(*int32)(unsafe.Add(a, uint32(p)))
	in = im | 512
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(in))
	if im&2048|base.B2i32(65535 < uint32(il)) != 0 {
		goto b
	}
	lz = il<<16 | in | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(lz))
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = dW
	if dW != 0 {
		goto cq
	}
	io = 0
cr:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = io
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	if p != 0 {
		goto cs
	}
ct:
	d = c
	q = 0
	bq = B
	goto v
ad:
	if dP == 0 {
		goto W
	}
	kV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hQ = kV
	bj = dP
	goto bQ
bz:
	cK = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cK != 0 {
		goto cu
	}
	gO = gk
	c4 = 0
cv:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gO
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c4
	dP = c4
	goto ad
cu:
	i2 = *(*int64)(unsafe.Add(a, uint32(n)))
	gl = base.I32_wrap_i64(i2) & 255
	gm = int32(uint32(i) >> (uint(gl) % 32))
	gn = 2
	bb = cK + gm<<(uint(gn)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bb
	gp = 32 - gl
	gq = bb + int32(1)<<(uint(gp)%32)<<(uint(gn)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gq
	cL = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cL == 0 {
		goto cw
	}
	if cL&-2 != i {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(gq)))
	j5 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if j5 != l3 {
		goto m
	}
	cM = *(*int32)(unsafe.Add(a, uint32(X)))
	if cM&1024 == 0 {
		goto cx
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if cM&64 != 0 {
		goto cy
	}
	gv = j9
cz:
	cP = 0
	if l3 == cP {
		cT = cP
		goto ae
	}
	cQ = gv
	cR = l2
	gw = l3
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if gx == gy {
		goto cB
	}
	cT = gx - gy
ae:
	if cT != 0 {
		goto m
	}
af:
	mb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bz = mb
ag:
	gO = base.I32_wrap_i64(int64(uint64(bz) >> 32))
	c4 = base.I32_wrap_i64(bz)
	goto cv
cw:
	ma = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bz = ma
	goto ag
m:
	cU = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cU)
	gA = -1
	mc = *(*int64)(unsafe.Add(a, uint32(c)))
	aI = bb
	Y = cK
	Z = cL
	aJ = gm
	aK = cU
	aL = cU
	av = i2
	aw = mc
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aK != 0 {
		cV = c
		C = Y
		O = av
		P = aw
		aa = 1
		goto ah
	}
	if Z == 1 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(aI))) = Z | 1
	me = *(*int64)(unsafe.Add(a, uint32(n)))
	ka = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cV = c + 8
	C = ka
	O = me
	P = aw
	aa = 0
ah:
	gB = 1
	aM = aL + gB
	aN = (aM + aJ) & int32(int64(gA<<(uint(gp)%32))^int64(gA))
	J = C + aN<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	if C != 0 {
		goto cD
	}
	gC = 0
cE:
	gD = J + gC<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gD
	ab = *(*int32)(unsafe.Add(a, uint32(J)))
	if ab == 0 {
		bc = cV
		goto y
	}
	if ab&-2 != i {
		aI = J
		Y = C
		Z = ab
		aJ = aN
		aK = aa
		aL = aM
		av = O
		aw = P
		goto n
	}
	ac = *(*int32)(unsafe.Add(a, uint32(gD)))
	kb = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if kb != l3 {
		aI = J
		Y = C
		Z = ab
		aJ = aN
		aK = aa
		aL = aM
		av = O
		aw = P
		goto n
	}
	cW = *(*int32)(unsafe.Add(a, uint32(ac)))
	if cW&1024 == 0 {
		goto cF
	}
	kf = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if cW&64 != 0 {
		goto cG
	}
	gJ = kf
cH:
	cZ = 0
	if l3 == cZ {
		c3 = cZ
		goto ai
	}
	c0 = gJ
	c1 = l2
	gK = l3
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if gL == gM {
		goto cJ
	}
	c3 = gL - gM
ai:
	if c3 != 0 {
		aI = J
		Y = C
		Z = ab
		aJ = aN
		aK = aa
		aL = aM
		av = O
		aw = P
		goto n
	}
	bc = c + 8
y:
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	mf = *(*int64)(unsafe.Add(a, uint32(bc)))
	bz = mf
	goto ag
cx:
	if l3 == 0 {
		goto af
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if cM&64 != 0 {
		goto cK
	}
	gr = j6
cL:
	cN = l2
	cO = gr
	gs = l3
cM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if j7 != j8 {
		goto m
	}
	gt = 1
	gu = gs - gt
	if gu != 0 {
		cN = cN + gt
		cO = cO + 2
		gs = gu
		goto cM
	}
	goto af
cK:
	gr = X + 8
	goto cL
cy:
	gv = X + 8
	goto cz
cB:
	cS = 1
	gz = gw - cS
	if gz != 0 {
		cQ = cQ + cS
		cR = cR + cS
		gw = gz
		goto cA
	}
	cT = cP
	goto ae
cC:
	md = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cV = c
	C = Y
	O = av
	P = md
	aa = 1
	goto ah
cD:
	gC = gB << (uint(32-base.I32_wrap_i64(O)&255) % 32)
	goto cE
cF:
	gE = c + 8
	if l3 == 0 {
		bc = gE
		goto y
	}
	kc = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if cW&64 != 0 {
		goto cN
	}
	gF = kc
cO:
	cX = l2
	cY = gF
	gG = l3
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(cY))))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(cX))))
	if kd != ke {
		aI = J
		Y = C
		Z = ab
		aJ = aN
		aK = aa
		aL = aM
		av = O
		aw = P
		goto n
	}
	gH = 1
	gI = gG - gH
	if gI != 0 {
		cX = cX + gH
		cY = cY + 2
		gG = gI
		goto cP
	}
	bc = gE
	goto y
cN:
	gF = ac + 8
	goto cO
cG:
	gJ = ac + 8
	goto cH
cJ:
	c2 = 1
	gN = gK - c2
	if gN != 0 {
		c0 = c0 + c2
		c1 = c1 + c2
		gK = gN
		goto cI
	}
	c3 = cZ
	goto ai
e:
	kU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dP = kU
	goto ad
bA:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	goto R
bB:
	mg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bA = mg
	goto Q
i:
	df = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(df)
	g3 = -1
	mi = *(*int64)(unsafe.Add(a, uint32(c)))
	aO = bd
	ae = c5
	af = c6
	aP = gQ
	aQ = df
	aR = df
	ax = i3
	ay = mi
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aQ != 0 {
		dg = c
		D = ae
		Q = ax
		R = ay
		ag = 1
		goto aj
	}
	if af == 1 {
		goto cQ
	}
	*(*int32)(unsafe.Add(a, uint32(aO))) = af | 1
	mk = *(*int64)(unsafe.Add(a, uint32(aH)))
	kl = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	dg = c + 8
	D = kl
	Q = mk
	R = ay
	ag = 0
aj:
	g4 = 1
	aS = aR + g4
	aT = (aS + aP) & int32(int64(g3<<(uint(gS)%32))^int64(g3))
	K = D + aT<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = K
	if D != 0 {
		goto cR
	}
	g5 = 0
cS:
	g6 = K + g5<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g6
	ah = *(*int32)(unsafe.Add(a, uint32(K)))
	if ah == 0 {
		be = dg
		goto z
	}
	if ah&-2 != i {
		aO = K
		ae = D
		af = ah
		aP = aT
		aQ = ag
		aR = aS
		ax = Q
		ay = R
		goto o
	}
	ai = *(*int32)(unsafe.Add(a, uint32(g6)))
	km = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if km != l3 {
		aO = K
		ae = D
		af = ah
		aP = aT
		aQ = ag
		aR = aS
		ax = Q
		ay = R
		goto o
	}
	dh = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dh&1024 == 0 {
		goto cT
	}
	kq = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if dh&64 != 0 {
		goto cU
	}
	hc = kq
cV:
	dk = 0
	if l3 == dk {
		do = dk
		goto ak
	}
	dl = hc
	dm = l2
	hd = l3
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if he == hf {
		goto cX
	}
	do = he - hf
ak:
	if do != 0 {
		aO = K
		ae = D
		af = ah
		aP = aT
		aQ = ag
		aR = aS
		ax = Q
		ay = R
		goto o
	}
	be = c + 8
z:
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	ml = *(*int64)(unsafe.Add(a, uint32(be)))
	bA = ml
	goto Q
bC:
	if l3 == 0 {
		goto P
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if c7&64 != 0 {
		goto cY
	}
	gU = kh
cZ:
	c8 = l2
	c9 = gU
	gV = l3
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	if ki != kj {
		goto i
	}
	gW = 1
	gX = gV - gW
	if gX != 0 {
		c8 = c8 + gW
		c9 = c9 + 2
		gV = gX
		goto c0
	}
	goto P
cY:
	gU = ad + 8
	goto cZ
bD:
	gY = ad + 8
	goto bE
bG:
	dd = 1
	g2 = gZ - dd
	if g2 != 0 {
		db = db + dd
		dc = dc + dd
		gZ = g2
		goto bF
	}
	de = da
	goto O
cQ:
	mj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dg = c
	D = ae
	Q = ax
	R = mj
	ag = 1
	goto aj
cR:
	g5 = g4 << (uint(32-base.I32_wrap_i64(Q)&255) % 32)
	goto cS
cT:
	g7 = c + 8
	if l3 == 0 {
		be = g7
		goto z
	}
	kn = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	if dh&64 != 0 {
		goto c1
	}
	g8 = kn
c2:
	di = l2
	dj = g8
	g9 = l3
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(dj))))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if ko != kp {
		aO = K
		ae = D
		af = ah
		aP = aT
		aQ = ag
		aR = aS
		ax = Q
		ay = R
		goto o
	}
	ha = 1
	hb = g9 - ha
	if hb != 0 {
		di = di + ha
		dj = dj + 2
		g9 = hb
		goto c3
	}
	be = g7
	goto z
c1:
	g8 = ai + 8
	goto c2
cU:
	hc = ai + 8
	goto cV
cX:
	dn = 1
	hg = hd - dn
	if hg != 0 {
		dl = dl + dn
		dm = dm + dn
		hd = hg
		goto cW
	}
	do = dk
	goto ak
bH:
	mm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bB = mm
	goto U
j:
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dz)
	hx = -1
	mo = *(*int64)(unsafe.Add(a, uint32(c)))
	aU = bf
	ak = dp
	al = dq
	aV = hk
	aW = dz
	aX = dz
	az = i4
	aA = mo
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aW != 0 {
		dA = c
		E = ak
		S = az
		T = aA
		am = 1
		goto al
	}
	if al == 1 {
		goto c4
	}
	*(*int32)(unsafe.Add(a, uint32(aU))) = al | 1
	mq = *(*int64)(unsafe.Add(a, uint32(n)))
	kx = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dA = c + 8
	E = kx
	S = mq
	T = aA
	am = 0
al:
	hy = 1
	aY = aX + hy
	aZ = (aY + aV) & int32(int64(hx<<(uint(hm)%32))^int64(hx))
	L = E + aZ<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = L
	if E != 0 {
		goto c5
	}
	hz = 0
c6:
	hA = L + hz<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hA
	an = *(*int32)(unsafe.Add(a, uint32(L)))
	if an == 0 {
		bg = dA
		goto A
	}
	if an&-2 != i {
		aU = L
		ak = E
		al = an
		aV = aZ
		aW = am
		aX = aY
		az = S
		aA = T
		goto p
	}
	ao = *(*int32)(unsafe.Add(a, uint32(hA)))
	ky = *(*int32)(unsafe.Add(a, uint32(ao)+4))
	if ky != l3 {
		aU = L
		ak = E
		al = an
		aV = aZ
		aW = am
		aX = aY
		az = S
		aA = T
		goto p
	}
	dB = *(*int32)(unsafe.Add(a, uint32(ao)))
	if dB&1024 == 0 {
		goto c7
	}
	kC = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if dB&64 != 0 {
		goto c8
	}
	hG = kC
c9:
	dE = 0
	if l3 == dE {
		dI = dE
		goto am
	}
	dF = hG
	dG = l2
	hH = l3
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(dF))))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	if hI == hJ {
		goto db
	}
	dI = hI - hJ
am:
	if dI != 0 {
		aU = L
		ak = E
		al = an
		aV = aZ
		aW = am
		aX = aY
		az = S
		aA = T
		goto p
	}
	bg = c + 8
A:
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	mr = *(*int64)(unsafe.Add(a, uint32(bg)))
	bB = mr
	goto U
bI:
	if l3 == 0 {
		goto T
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if dr&64 != 0 {
		goto dc
	}
	ho = kt
dd:
	ds = l2
	dt = ho
	hp = l3
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	if ku != kv {
		goto j
	}
	hq = 1
	hr = hp - hq
	if hr != 0 {
		ds = ds + hq
		dt = dt + 2
		hp = hr
		goto de
	}
	goto T
dc:
	ho = aj + 8
	goto dd
bJ:
	hs = aj + 8
	goto bK
bM:
	dx = 1
	hw = ht - dx
	if hw != 0 {
		dv = dv + dx
		dw = dw + dx
		ht = hw
		goto bL
	}
	dy = du
	goto S
c4:
	mp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dA = c
	E = ak
	S = az
	T = mp
	am = 1
	goto al
c5:
	hz = hy << (uint(32-base.I32_wrap_i64(S)&255) % 32)
	goto c6
c7:
	hB = c + 8
	if l3 == 0 {
		bg = hB
		goto A
	}
	kz = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	if dB&64 != 0 {
		goto df
	}
	hC = kz
dg:
	dC = l2
	dD = hC
	hD = l3
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(dC))))
	if kA != kB {
		aU = L
		ak = E
		al = an
		aV = aZ
		aW = am
		aX = aY
		az = S
		aA = T
		goto p
	}
	hE = 1
	hF = hD - hE
	if hF != 0 {
		dC = dC + hE
		dD = dD + 2
		hD = hF
		goto dh
	}
	bg = hB
	goto A
df:
	hC = ao + 8
	goto dg
c8:
	hG = ao + 8
	goto c9
db:
	dH = 1
	hK = hH - dH
	if hK != 0 {
		dF = dF + dH
		dG = dG + dH
		hH = hK
		goto da
	}
	dI = dE
	goto am
bP:
	m.StepsLeft = b - 1
	Fn10874(m, dN, dM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bN:
	hL = bi + 32
	goto bO
bR:
	k0 = 0
	hR = o & -1048576
	k1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hR|int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(k1)>>(uint(int32(uint32(o)>>3))%32))&1 == k0 {
		goto di
	}
dj:
	k6 = *(*int32)(unsafe.Add(a, uint32(bj)))
	d = c
	q = k6
	bq = B
	goto v
di:
	k2 = *(*int32)(unsafe.Add(a, uint32(hR)+32))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+4))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, k3, o, k5)
	a = m.M
	b = m.StepsLeft
	goto dj
bS:
	hY = hW
	goto bT
bU:
	dT = *(*int32)(unsafe.Add(a, uint32(hZ)+76))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dT
	if dT != 0 {
		goto dk
	}
dl:
	h1 = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(h1)
	h2 = h1
	goto bV
dk:
	h0 = 0
	m.StepsLeft = b - 1
	Fn1154(m, dT, 8495374, h0, t+8, 31, h0)
	a = m.M
	b = m.StepsLeft
	goto dl
dm:
	h6 = 0
	m.StepsLeft = b - 1
	Fn10874(m, h6, h6)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	h3 = dU + 32
	goto bX
bY:
	h4 = *(*int32)(unsafe.Add(a, uint32(dU)+4))
	lh = *(*int32)(unsafe.Add(a, uint32(h4)+3444))
	if lh == 0 {
		goto dm
	}
	li = *(*int32)(unsafe.Add(a, uint32(h4)+3440))
	lj = *(*int32)(unsafe.Add(a, uint32(li)))
	m.StepsLeft = b - 1
	Fn3524(m, lj, dR)
	a = m.M
	b = m.StepsLeft
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	h5 = lk
	goto bZ
ck:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b
cl:
	k = p + 8
	goto cm
cn:
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 9 < uint32((lt-48)&255) {
		goto b
	}
	ap = 0
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bk = (lu - 48) & 255
	if bk != 0 {
		goto dn
	}
	if u != 1 {
		a0 = ap
		goto q
	}
	d2 = 0
an:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d2
	a0 = 1
q:
	if a0 != 0 {
		goto cp
	}
	goto b
dn:
	if 2 <= uint32(u) {
		goto do
	}
	if u == 1 {
		d2 = bk
		goto an
	}
	a0 = ap
	goto q
do:
	ia = k + u
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	ib = lv - 48
	if 9 < uint32(ib&255) {
		goto dp
	}
	ic = ib
	bl = bk
	aq = k + 2
dq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dX = ic & 255
	dY = dX + bl*10
	if uint32(ia) <= uint32(aq) {
		dZ = aq
		d0 = dY
		bm = bl
		d1 = dX
		goto ao
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	id = lw - 48
	if uint32(id&255) <= 9 {
		ic = id
		bl = dY
		aq = aq + 1
		goto dq
	}
	dZ = aq
	d0 = dY
	bm = bl
	d1 = dX
ao:
	if dZ != ia {
		a0 = ap
		goto q
	}
	ie = 429496729
	if base.B2i32(bm == ie)&base.B2i32(uint32(d1) < 5)|base.B2i32(uint32(bm) < uint32(ie)) != 0 {
		d2 = d0
		goto an
	}
	a0 = ap
	goto q
dp:
	dZ = k + 1
	d0 = bk
	bm = ap
	d1 = ap
	goto ao
co:
	if 2 <= uint32(u) {
		goto dr
	}
	if u == 1 {
		d8 = bn
		goto ac
	}
	a1 = ar
	goto l
dr:
	ig = k + u<<1
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if 9 < uint32((ih-48)&65535) {
		goto ds
	}
	ii = ih
	bo = bn
	as = k + 4
dt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = ii & 15
	d4 = d3 + bo*10
	if uint32(ig) <= uint32(as) {
		d5 = as
		d6 = d4
		bp = bo
		d7 = d3
		goto ap
	}
	ij = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	if uint32((ij-48)&65535) <= 9 {
		ii = ij
		bo = d4
		as = as + 2
		goto dt
	}
	d5 = as
	d6 = d4
	bp = bo
	d7 = d3
ap:
	if d5 != ig {
		a1 = ar
		goto l
	}
	ik = 429496729
	if base.B2i32(bp == ik)&base.B2i32(uint32(d7) < 5)|base.B2i32(uint32(bp) < uint32(ik)) != 0 {
		d8 = d6
		goto ac
	}
	a1 = ar
	goto l
ds:
	d5 = k + 2
	d6 = bn
	bp = ar
	d7 = ar
	goto ap
cq:
	lA = *(*int32)(unsafe.Add(a, uint32(dW)+4))
	io = lA
	goto cr
cs:
	ip = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if ip != 0 {
		goto du
	}
	iq = n
dv:
	m.StepsLeft = b - 1
	lB = Fn6719(m, iq, c+16, c+8)
	a = m.M
	b = m.StepsLeft
	if lB != 0 {
		d = c
		q = p
		bq = B
		goto v
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto ct
du:
	iq = ip
	goto dv
b0:
	e = d
	f = 0
	goto a
b1:
	a2 = ir
	goto b2
b3:
	ms = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bE = ms
	goto Z
Y:
	iz = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(iz)
	iA = -1
	mu = *(*int64)(unsafe.Add(a, uint32(d)+8))
	iB = iz
	ee = 1
	iC = eb
	ef = bt
	iD = ec
	eg = ed
	eJ = i5
	eK = mu
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = d + 8
	if iB != 0 {
		at = ef
		eh = iE
		bC = eJ
		bD = eK
		ei = 1
		goto aq
	}
	if eg == 1 {
		goto dx
	}
	*(*int32)(unsafe.Add(a, uint32(iD))) = eg | 1
	mw = *(*int64)(unsafe.Add(a, uint32(N)+1864))
	lF = *(*int32)(unsafe.Add(a, uint32(N)+1872))
	at = lF
	eh = d + 16
	bC = mw
	bD = eK
	ei = 0
aq:
	ej = (ee + iC) & int32(int64(iA<<(uint(ix)%32))^int64(iA))
	ek = at + ej<<2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ek
	if at != 0 {
		goto dy
	}
	iF = 0
dz:
	iG = at + iF<<2 + ej<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iG
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	if el != 0 {
		goto dA
	}
	iH = eh
dB:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bD
	mx = *(*int64)(unsafe.Add(a, uint32(iH)))
	bE = mx
	goto Z
dx:
	mv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	at = ef
	eh = iE
	bC = eJ
	bD = mv
	ei = 1
	goto aq
dy:
	iF = int32(1) << (uint(32-base.I32_wrap_i64(bC)&255) % 32)
	goto dz
ar:
	iB = ei
	ee = ee + 1
	iC = ej
	ef = at
	iD = ek
	eg = el
	eJ = bC
	eK = bD
	goto dw
dA:
	if el&-2 != a2 {
		goto ar
	}
	lG = *(*int32)(unsafe.Add(a, uint32(iG)))
	if lG != br {
		goto ar
	}
	iH = d + 16
	goto dB
b4:
	eo = em
	ep = 0
	goto x
ch:
	*(*int32)(unsafe.Add(a, uint32(d))) = F
	m.StepsLeft = b - 1
	lM = Fn2607(m, bs, d+16, d+8, d)
	a = m.M
	b = m.StepsLeft
	if lM == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, F)
		a = m.M
		b = m.StepsLeft
		goto ci
	}
	base.MemoryFill(m, F, int32(0), int32(4096))
	er = F
	goto aa
B:
	if bx == 0 {
		goto w
	}
	i0 = bx + int32(uint32(d9)>>5)&1023<<2
	lU = *(*int32)(unsafe.Add(a, uint32(i0)))
	*(*int32)(unsafe.Add(a, uint32(i0))) = int32(int64(lU) | int64(int32(1)<<(uint(is)%32)))
	goto w
C:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a3
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eG
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eH
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bv
	eI = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = b - 1
	G = Fn1061(m, eI)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto as
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(G-4))))
	iZ = 0
	if base.B2i32(lS&3 == iZ)|base.B2i32(eI == iZ) != 0 {
		goto as
	}
	base.MemoryFill(m, G, int32(0), eI)
as:
	if G != 0 {
		goto dC
	}
dD:
	bx = 0
	goto B
D:
	eE = base.I32_wrap_i64(int64(uint64(bH) >> 32))
	eF = base.I32_wrap_i64(bH)
	if eF == 0 {
		goto dE
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(eE)))
	if uint32(lQ) < 2 {
		eG = eE
		eH = eF
		goto C
	}
	lR = *(*int32)(unsafe.Add(a, uint32(eF)+4))
	bx = lR
	goto B
b5:
	iK = -2
	bv = int32(uint32(d9) >> 15)
	iL = bv * -1640531527
	if uint32(iL) <= 1 {
		goto dF
	}
	a3 = iL & iK
dG:
	es = 0
	bw = *(*int32)(unsafe.Add(a, uint32(N)+1872))
	if bw == es {
		eG = es
		eH = es
		goto C
	}
	i6 = *(*int64)(unsafe.Add(a, uint32(bs)))
	iM = base.I32_wrap_i64(i6) & 255
	et = int32(uint32(a3) >> (uint(iM) % 32))
	iN = 2
	eu = bw + et<<(uint(iN)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eu
	iO = 32 - iM
	iP = bw + int32(1)<<(uint(iO)%32)<<(uint(iN)%32) + et<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iP
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	if ev == 0 {
		goto dH
	}
	if ev&-2 != a3 {
		goto at
	}
	lN = *(*int32)(unsafe.Add(a, uint32(iP)))
	if lN != bv {
		goto at
	}
	mz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bH = mz
	goto D
dF:
	a3 = iK
	goto dG
dH:
	my = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bH = my
	goto D
at:
	iQ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(iQ)
	iR = -1
	mA = *(*int64)(unsafe.Add(a, uint32(d)+8))
	iS = iQ
	ew = 1
	iT = et
	ex = bw
	iU = eu
	ey = ev
	eL = i6
	eM = mA
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = d + 8
	if iS != 0 {
		au = ex
		ez = iV
		bF = eL
		bG = eM
		eA = 1
		goto au
	}
	if ey == 1 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(iU))) = ey | 1
	mC = *(*int64)(unsafe.Add(a, uint32(N)+1864))
	lO = *(*int32)(unsafe.Add(a, uint32(N)+1872))
	au = lO
	ez = d + 16
	bF = mC
	bG = eM
	eA = 0
au:
	eB = (ew + iT) & int32(int64(iR<<(uint(iO)%32))^int64(iR))
	eC = au + eB<<2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eC
	if au != 0 {
		goto dK
	}
	iW = 0
dL:
	iX = au + iW<<2 + eB<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iX
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if eD != 0 {
		goto dM
	}
	iY = ez
dN:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bG
	mD = *(*int64)(unsafe.Add(a, uint32(iY)))
	bH = mD
	goto D
dJ:
	mB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	au = ex
	ez = iV
	bF = eL
	bG = mB
	eA = 1
	goto au
dK:
	iW = int32(1) << (uint(32-base.I32_wrap_i64(bF)&255) % 32)
	goto dL
av:
	iS = eA
	ew = ew + 1
	iT = eB
	ex = au
	iU = eC
	ey = eD
	eL = bF
	eM = bG
	goto dI
dM:
	if eD&-2 != a3 {
		goto av
	}
	lP = *(*int32)(unsafe.Add(a, uint32(iX)))
	if lP != bv {
		goto av
	}
	iY = d + 16
	goto dN
dE:
	eG = eE
	eH = 0
	goto C
dC:
	*(*int32)(unsafe.Add(a, uint32(d))) = G
	m.StepsLeft = b - 1
	lT = Fn2607(m, bs, d+16, d+8, d)
	a = m.M
	b = m.StepsLeft
	if lT == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, G)
		a = m.M
		b = m.StepsLeft
		goto dD
	}
	base.MemoryFill(m, G, int32(0), int32(4096))
	bx = G
	goto B
}
func Fn6723(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i5, c, bJ, eO, eP, aX, F, i6, eQ, bK, g, v, eR, au, w, x int32
	var R, i7, eS, bL, bM, bN, eT, i8, i9, eU, eV, bO, bP, bQ, eW, eX int32
	var eY, bR, eZ, bS, S, ja, e0, bT, bU, bV, e1, jb, jc, e2, e3, bW int32
	var bX, bY, e4, e5, e6, bZ, e7, b0, T, jd, e8, b1, b2, b3, e9, je int32
	var jf, fa, fb, b4, b5, b6, fc, fd, fe, b7, ff, b8, b9, U, jg, fg int32
	var ca, cb, cc, fh, jh, ji, fi, fj, cd, ce, cf, fk, fl, fm, cg, fn int32
	var ch, fo, av, y, aY, fp, jj, ci, jk, aw, fq, aZ, a0, fr, fs, ft int32
	var ax, fu, fv, cj, a1, a2, jl, jm, fw, ck, cl, cm, fx, jn, jo, fy int32
	var fz, fA, cn, co, cp, fB, fC, fD, cq, fE, cr, fF, fG, fH, fI, fJ int32
	var fK, fL, fM, cs, fN, ct, ay, fO, a3, jp, jq, fP, cu, cv, cw, fQ int32
	var jr, js, fR, fS, cx, cy, cz, fT, fU, fV, cA, fW, cB, fX, fY, fZ int32
	var f0, cC, f1, cD, cE, jt, az, V, l, cF, ju, jv, jw, jx, f2, jy int32
	var jz, jA, jB, jC, f3, jD, f4, f5, f6, jE, jF, f7, jG, f8, f9, cG int32
	var cH, jH, r, jI, ga, cI, gb, gc, gd, cJ, jJ, jK, ge, jL, jM, gf int32
	var jN, jO, jP, jQ, gg, cK, jR, jS, jT, gh, a4, h, jU, jV, jW, a5 int32
	var n, gi, i, aA, cL, gj, gk, gl, a6, gm, gn, cM, a7, jX, jY, gp int32
	var cN, cO, cP, gq, jZ, j0, gr, gs, gt, cQ, cR, cS, gu, gv, gw, cT int32
	var gx, cU, cV, gy, gz, aB, W, X, aC, aD, aE, j1, cW, z, Y, gA int32
	var aF, aG, G, gB, gC, Z, a8, j2, j3, gD, cX, gE, cY, cZ, gF, j4 int32
	var j5, gG, gH, c0, c1, c2, gI, gJ, gK, c3, gL, c4, a9, gM, c5, c6 int32
	var gN, gO, gP, ba, gQ, gR, c7, bb, j6, j7, gS, c8, c9, da, gT, j8 int32
	var j9, gU, gV, gW, db, dc, dd, gX, gY, gZ, de, g0, df, dg, g1, g2 int32
	var aH, aa, ab, aI, aJ, aK, ka, dh, A, ac, g3, aL, aM, H, g4, g5 int32
	var ad, bc, kb, kc, g6, di, g7, dj, dk, g8, kd, ke, g9, ha, dl, dm int32
	var dn, hb, hc, hd, do, he, dp, bd, hf, hg, kf, dq, hh, hi, hj, be int32
	var hk, hl, dr, bf, kg, kh, hm, ds, dt, du, hn, ki, kj, ho, hp, hq int32
	var dv, dw, dx, hr, hs, ht, dy, hu, dz, dA, hv, hw, aN, ae, af, aO int32
	var aP, aQ, kk, dB, B, ag, hx, aR, aS, I, hy, hz, ah, bg, kl, km int32
	var hA, dC, hB, dD, dE, hC, kn, ko, hD, hE, dF, dG, dH, hF, hG, hH int32
	var dI, hI, dJ, bh, bi, dK, kp, s, dL, kq, kr, ks, kt, bj, ku, kv int32
	var hJ, kw, kx, ky, dM, hK, kz, hL, hM, dN, dO, dP, kA, kB, hN, kC int32
	var kD, kE, kF, kG, dQ, kH, hO, bk, kI, o, dR, kJ, kK, kL, kM, hP int32
	var kN, kO, kP, kQ, kR, kS, hQ, kT, hR, hS, hT, kU, kV, hU, kW, hV int32
	var hW, dS, dT, kX, t, kY, hX, dU, hY, hZ, h0, dV, kZ, k0, h1, k1 int32
	var k2, h2, k3, k4, k5, k6, h3, dW, k7, k8, k9, h4, la, dX, h5, h6 int32
	var lb, lc, ld, p, u, le, h7, k, lf, ai, lg, bl, h8, lh, h9, ia int32
	var bm, aj, dY, dZ, li, ib, d0, d1, bn, d2, ic, d3, aT, lj, ak, lk int32
	var bo, id, ie, ig, bp, al, d4, d5, ih, d6, d7, bq, d8, ii, d9, aU int32
	var ij, ik, il, ll, lm, im, in, io, ln, d, q, br, lo, ip, iq, lp int32
	var ea, ir, bs, is, aV, J, bt, eb, bu, it, ec, iu, ed, iv, iw, ee int32
	var lq, ix, iy, iz, ef, iA, eg, iB, eh, iC, lr, am, ei, ej, ek, el int32
	var iD, iE, em, ls, iF, iG, lt, bv, lu, en, eo, lv, lw, ep, eq, er int32
	var C, lx, iH, ly, es, iI, bw, iJ, aW, et, bx, iK, eu, iL, ev, iM int32
	var iN, ew, lz, iO, iP, iQ, ex, iR, ey, iS, ez, iT, lA, an, eA, eB int32
	var eC, eD, iU, iV, eE, lB, iW, eF, eG, lC, lD, eH, eI, eJ, D, lE int32
	var iX, lF, by, iY, lG, j, lH, lI, lJ, e, f int32
	var iZ, E, bz, lK, lL, lM, lN, lO, lP, lQ, lR, i0, lS, lT, lU, ao int64
	var ap, lV, lW, K, L, lX, bA, i1, lY, lZ, l4, aq, ar, l5, l6, N int64
	var O, l7, bB, i2, l8, l9, ma, as, at, mb, mc, P, Q, md, bC, i3 int64
	var me, mf, mg, eK, eL, mh, mi, bD, bE, mj, bF, i4, mk, ml, mm, eM int64
	var eN, mn, mo, bG, bH, mp, bI, mq, mr, ms, mt int64
	_, _, _ = jR, kD, k7
	i5 = m.G0
	c = i5 - 32
	m.G0 = c
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	eO = *(*int32)(unsafe.Add(a, uint32(bJ)+1888))
	if eO == 0 {
		goto aw
	}
	au = eO
ax:
	w = l3 << 1
	bz = base.I64_extend_i32_u(l1) | base.I64_extend_i32_u(l3)<<32
	x = au + l1&2047<<6
	lK = *(*int64)(unsafe.Add(a, uint32(x)))
	if bz != lK {
		goto C
	}
	R = *(*int32)(unsafe.Add(a, uint32(x)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eS = *(*int32)(unsafe.Add(a, uint32(R)))
	if eS&64 != 0 {
		goto ay
	}
	bL = i7
az:
	if eS&1024 != 0 {
		goto aA
	}
	bO = 0
	if w == bO {
		bS = bO
		goto D
	}
	bP = bL
	bQ = l2
	eW = w
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if eX == eY {
		goto aC
	}
	bS = eX - eY
D:
	if bS == 0 {
		e = c
		f = R
		goto a
	}
C:
	lL = *(*int64)(unsafe.Add(a, uint32(x)+16))
	if lL != bz {
		goto E
	}
	S = *(*int32)(unsafe.Add(a, uint32(x)+24))
	ja = *(*int32)(unsafe.Add(a, uint32(S)+8))
	e0 = *(*int32)(unsafe.Add(a, uint32(S)))
	if e0&64 != 0 {
		goto aD
	}
	bT = ja
aE:
	if e0&1024 != 0 {
		goto aF
	}
	bW = 0
	if w == bW {
		b0 = bW
		goto F
	}
	bX = bT
	bY = l2
	e4 = w
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if e5 == e6 {
		goto aH
	}
	b0 = e5 - e6
F:
	if b0 == 0 {
		e = c
		f = S
		goto a
	}
E:
	lM = *(*int64)(unsafe.Add(a, uint32(x)+32))
	if lM != bz {
		goto G
	}
	T = *(*int32)(unsafe.Add(a, uint32(x)+40))
	jd = *(*int32)(unsafe.Add(a, uint32(T)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(T)))
	if e8&64 != 0 {
		goto aI
	}
	b1 = jd
aJ:
	if e8&1024 != 0 {
		goto aK
	}
	b4 = 0
	if w == b4 {
		b8 = b4
		goto H
	}
	b5 = b1
	b6 = l2
	fc = w
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(b6))))
	if fd == fe {
		goto aM
	}
	b8 = fd - fe
H:
	if b8 == 0 {
		e = c
		f = T
		goto a
	}
G:
	b9 = 0
	lN = *(*int64)(unsafe.Add(a, uint32(x)+48))
	if lN != bz {
		av = au
		y = b9
		goto q
	}
	U = *(*int32)(unsafe.Add(a, uint32(x)+56))
	jg = *(*int32)(unsafe.Add(a, uint32(U)+8))
	fg = *(*int32)(unsafe.Add(a, uint32(U)))
	if fg&64 != 0 {
		goto aN
	}
	ca = jg
aO:
	if fg&1024 != 0 {
		goto aP
	}
	cd = 0
	if w == cd {
		ch = cd
		goto I
	}
	ce = ca
	cf = l2
	fk = w
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	if fl == fm {
		goto aR
	}
	ch = fl - fm
I:
	if ch == 0 {
		e = c
		f = U
		goto a
	}
	av = au
	y = b9
q:
	aY = l1 * -1640531527
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jj = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[16])))
	ci = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = *(*int32)(unsafe.Add(a, uint32(ci)+12))
	if jk == 0 {
		goto aS
	}
	aw = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	fq = -2
	aZ = aY & fq
	if uint32(aY) <= 1 {
		goto aT
	}
	a0 = aZ
aU:
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(ci))))
	fs = int32(uint32(a0) >> (uint(fr) % 32))
	ft = fs << 2
	ax = *(*int32)(unsafe.Add(a, uint32(aw+ft)))
	if ax == 0 {
		a5 = aZ
		goto f
	}
	fu = 32 - fr
	if aw != 0 {
		goto aV
	}
	fv = 0
aW:
	cj = aw + fv<<2
	if ax&-2 != a0 {
		goto r
	}
	a1 = ft + cj
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	jl = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if jl != l3 {
		goto r
	}
	jm = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	fw = *(*int32)(unsafe.Add(a, uint32(a2)))
	if fw&64 != 0 {
		goto aX
	}
	ck = jm
aY:
	if fw&1024 != 0 {
		goto aZ
	}
	fA = l3 << 1
	cn = 0
	if fA == cn {
		cr = cn
		goto J
	}
	co = ck
	cp = l2
	fB = fA
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(co))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(cp))))
	if fC == fD {
		goto a1
	}
	cr = fC - fD
J:
	if cr == 0 {
		az = ax
		V = a1
		goto g
	}
r:
	fF = -1
	fG = int32(int64(fF<<(uint(fu)%32)) ^ int64(fF))
	fH = fG & (fs + 1)
	fI = fH << 2
	fJ = aw + fI
	fK = *(*int32)(unsafe.Add(a, uint32(fJ)))
	if fK == 0 {
		a5 = aZ
		goto f
	}
	fL = 1
	fM = l3 << (uint(fL) % 32)
	cs = fJ
	fN = fH
	ct = fK
	ay = fI + cj
	fO = fL
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ct&-2 != a0 {
		goto s
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(ay)))
	jp = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if jp != l3 {
		goto s
	}
	jq = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(a3)))
	if fP&64 != 0 {
		goto a3
	}
	cu = jq
a4:
	if fP&1024 != 0 {
		goto a5
	}
	cx = 0
	if fM == cx {
		cB = cx
		goto K
	}
	cy = cu
	cz = l2
	fT = fM
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	if fU == fV {
		goto a7
	}
	cB = fU - fV
K:
	if cB == 0 {
		cD = cs
		cE = ay
		goto L
	}
s:
	fX = fO + 1
	fY = (fX + fN) & fG
	fZ = fY << 2
	f0 = cj + fZ
	cC = fZ + aw
	f1 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if f1 != 0 {
		cs = cC
		fN = fY
		ct = f1
		ay = f0
		fO = fX
		goto a2
	}
	cD = cC
	cE = f0
L:
	jt = *(*int32)(unsafe.Add(a, uint32(cD)))
	az = jt
	V = cE
g:
	if uint32(az) < 2 {
		a5 = aZ
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(V)))
	if l == 0 {
		goto d
	}
	cF = l & -1048576
	ju = *(*int32)(unsafe.Add(a, uint32(cF)))
	if ju != 0 {
		goto d
	}
	jv = *(*int32)(unsafe.Add(a, uint32(cF)+32))
	jw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jv)+8))))
	if jw != 0 {
		goto a8
	}
	f3 = cF - -64
	jD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f3+int32(uint32(l)>>6)&16380-256)))))
	f4 = int32(uint32(l) >> 3)
	if int32(uint32(jD)>>(uint(f4)%32))&1 != 0 {
		goto d
	}
	f5 = 1
	f6 = f4&131071 + f5
	jE = 0
	jF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f3+int32(uint32(f6)>>3)&32764-256)))))
	if int32(uint32(jF)>>(uint(f6)%32))&f5 == jE {
		goto d
	}
	f7 = 7
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	f8 = *(*int32)(unsafe.Add(a, uint32(jG<<2)+uint32(_consts[11])))
	if uint32(f7) <= uint32(f8) {
		goto a9
	}
	f9 = f8
ba:
	cG = l | f9
	cH = 0
	jH = m.G0
	r = jH - 16
	m.G0 = r
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(cH)
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(cH)
	jI = m.G1
	ga = *(*int32)(unsafe.Add(a, uint32(jI+172)))
	if ga != 0 {
		goto bb
	}
	gd = cH
bc:
	cJ = cG & -1048576
	jJ = *(*int32)(unsafe.Add(a, uint32(cJ)))
	if jJ == 0 {
		goto bd
	}
	jK = *(*int32)(unsafe.Add(a, uint32(cG&-8-8)))
	ge = jK & -4
be:
	jL = *(*int32)(unsafe.Add(a, uint32(ge)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL)+12))
	if jM != 1 {
		goto bf
	}
	gg = gd
bg:
	if gg == 0 {
		goto M
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if cK == 0 {
		goto M
	}
	jR = 8
	jS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cK)+8))))
	jT = jS - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cK)+8)), uint32(jT))
M:
	m.G0 = r + 16
d:
	a4 = *(*int32)(unsafe.Add(a, uint32(V)))
	if y != 0 {
		e = c
		f = a4
		goto a
	}
	lO = int64(*(*uint32)(unsafe.Add(a, uint32(a4)+4)))
	h = av + l1&2047<<6
	jU = *(*int32)(unsafe.Add(a, uint32(h)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = jU
	lP = *(*int64)(unsafe.Add(a, uint32(h)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = lP
	lQ = *(*int64)(unsafe.Add(a, uint32(h)+16))
	lR = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = lR
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = lQ
	jV = *(*int32)(unsafe.Add(a, uint32(h)+24))
	jW = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = jW
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = jV
	*(*int64)(unsafe.Add(a, uint32(h))) = base.I64_extend_i32_u(l1) | lO<<32
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = a4
	e = c
	f = a4
a:
	m.G0 = e + 32
	m.StepsLeft = b
	return f
bh:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(bJ)+1888)) = fo
	av = fo
	y = eP
	goto q
aw:
	eP = 1
	iZ = base.I64_extend_i32_u(eP) * base.I64_extend_i32_u(int32(131072))
	if base.I32_wrap_i64(int64(uint64(iZ)>>32)) != 0 {
		goto bi
	}
	aX = base.I32_wrap_i64(iZ)
bj:
	m.StepsLeft = b - 1
	F = Fn1061(m, aX)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto N
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(F-4))))
	eQ = 0
	if base.B2i32(i6&3 == eQ)|base.B2i32(aX == eQ) != 0 {
		goto N
	}
	base.MemoryFill(m, F, int32(0), aX)
N:
	if F == 0 {
		goto bh
	}
	bK = -131072
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = bK + F
	v = 0
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[17]))) = v
	E = 4294967295
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[18]))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[19]))) = v
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[20]))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[21]))) = v
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[22]))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[23]))) = v
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[24]))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[25]))) = v
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[26]))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[27]))) = v
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[28]))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[29]))) = v
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[30]))) = E
	*(*int32)(unsafe.Add(a, uint32(g)+uint32(_consts[31]))) = v
	*(*int64)(unsafe.Add(a, uint32(g)+uint32(_consts[32]))) = E
	eR = bK + 128
	if eR != 0 {
		bK = eR
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(bJ)+1888)) = F
	au = F
	goto ax
bi:
	aX = -1
	goto bj
ay:
	bL = R + 8
	goto az
aA:
	if l3 == 0 {
		e = c
		f = R
		goto a
	}
	bM = l2
	bN = bL
	eT = l3
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = int32(*(*uint16)(unsafe.Add(a, uint32(bM))))
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	if i8 != i9 {
		goto C
	}
	eU = 1
	eV = eT - eU
	if eV != 0 {
		bM = bM + 2
		bN = bN + eU
		eT = eV
		goto bl
	}
	e = c
	f = R
	goto a
aC:
	bR = 1
	eZ = eW - bR
	if eZ != 0 {
		bP = bP + bR
		bQ = bQ + bR
		eW = eZ
		goto aB
	}
	bS = bO
	goto D
aD:
	bT = S + 8
	goto aE
aF:
	if l3 == 0 {
		e = c
		f = S
		goto a
	}
	bU = l2
	bV = bT
	e1 = l3
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(bV))))
	if jb != jc {
		goto E
	}
	e2 = 1
	e3 = e1 - e2
	if e3 != 0 {
		bU = bU + 2
		bV = bV + e2
		e1 = e3
		goto bm
	}
	e = c
	f = S
	goto a
aH:
	bZ = 1
	e7 = e4 - bZ
	if e7 != 0 {
		bX = bX + bZ
		bY = bY + bZ
		e4 = e7
		goto aG
	}
	b0 = bW
	goto F
aI:
	b1 = T + 8
	goto aJ
aK:
	if l3 == 0 {
		e = c
		f = T
		goto a
	}
	b2 = l2
	b3 = b1
	e9 = l3
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	if je != jf {
		goto G
	}
	fa = 1
	fb = e9 - fa
	if fb != 0 {
		b2 = b2 + 2
		b3 = b3 + fa
		e9 = fb
		goto bn
	}
	e = c
	f = T
	goto a
aM:
	b7 = 1
	ff = fc - b7
	if ff != 0 {
		b5 = b5 + b7
		b6 = b6 + b7
		fc = ff
		goto aL
	}
	b8 = b4
	goto H
aN:
	ca = U + 8
	goto aO
aP:
	if l3 == 0 {
		e = c
		f = U
		goto a
	}
	cb = l2
	cc = ca
	fh = l3
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if jh != ji {
		av = au
		y = b9
		goto q
	}
	fi = 1
	fj = fh - fi
	if fj != 0 {
		cb = cb + 2
		cc = cc + fi
		fh = fj
		goto bo
	}
	e = c
	f = U
	goto a
aR:
	cg = 1
	fn = fk - cg
	if fn != 0 {
		ce = ce + cg
		cf = cf + cg
		fk = fn
		goto aQ
	}
	ch = cd
	goto I
f:
	n = *(*int32)(unsafe.Add(a, uint32(fp)+uint32(_consts[33])))
	gi = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gi
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	if uint32(aY) <= 1 {
		goto bp
	}
	i = a5
bq:
	aA = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if aA == 0 {
		goto br
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if c6 == 0 {
		goto bs
	}
	i1 = *(*int64)(unsafe.Add(a, uint32(aA)))
	gN = base.I32_wrap_i64(i1) & 255
	gO = int32(uint32(i) >> (uint(gN) % 32))
	gP = 2
	ba = c6 + gO<<(uint(gP)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	gQ = 32 - gN
	gR = ba + int32(1)<<(uint(gQ)%32)<<(uint(gP)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gR
	c7 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if c7 == 0 {
		goto bt
	}
	if c7&-2 != i {
		goto h
	}
	bb = *(*int32)(unsafe.Add(a, uint32(gR)))
	j6 = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if j6 != l3 {
		goto h
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	gS = *(*int32)(unsafe.Add(a, uint32(bb)))
	if gS&64 != 0 {
		goto bu
	}
	c8 = j7
bv:
	if gS&1024 != 0 {
		goto bw
	}
	gW = l3 << 1
	db = 0
	if gW == db {
		df = db
		goto O
	}
	dc = c8
	dd = l2
	gX = gW
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(dc))))
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if gY == gZ {
		goto by
	}
	df = gY - gZ
O:
	if df != 0 {
		goto h
	}
P:
	lZ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bB = lZ
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	hf = base.I32_wrap_i64(bB)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hf
	hg = base.I32_wrap_i64(int64(uint64(bB) >> 32))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hg
	if hf == 0 {
		goto R
	}
	kf = *(*int32)(unsafe.Add(a, uint32(hg)))
	if 1 < uint32(kf) {
		goto e
	}
R:
	dq = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dq == 0 {
		goto e
	}
	i2 = *(*int64)(unsafe.Add(a, uint32(n)))
	hh = base.I32_wrap_i64(i2) & 255
	hi = int32(uint32(i) >> (uint(hh) % 32))
	hj = 2
	be = dq + hi<<(uint(hj)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be
	hk = 32 - hh
	hl = be + int32(1)<<(uint(hk)%32)<<(uint(hj)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hl
	dr = *(*int32)(unsafe.Add(a, uint32(be)))
	if dr == 0 {
		goto bz
	}
	if dr&-2 != i {
		goto i
	}
	bf = *(*int32)(unsafe.Add(a, uint32(hl)))
	kg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if kg != l3 {
		goto i
	}
	kh = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if hm&64 != 0 {
		goto bA
	}
	ds = kh
bB:
	if hm&1024 != 0 {
		goto bC
	}
	hq = l3 << 1
	dv = 0
	if hq == dv {
		dz = dv
		goto S
	}
	dw = ds
	dx = l2
	hr = hq
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	if hs == ht {
		goto bE
	}
	dz = hs - ht
S:
	if dz != 0 {
		goto i
	}
T:
	l9 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bC = l9
U:
	bi = base.I32_wrap_i64(bC)
	if bi == 0 {
		goto e
	}
	dK = base.I32_wrap_i64(int64(uint64(bC) >> 32))
	kp = *(*int32)(unsafe.Add(a, uint32(dK)))
	if uint32(kp) < 2 {
		goto e
	}
	s = *(*int32)(unsafe.Add(a, uint32(bi)))
	dL = s & -1048576
	kq = *(*int32)(unsafe.Add(a, uint32(dL)))
	if kq != 0 {
		goto V
	}
	kr = *(*int32)(unsafe.Add(a, uint32(dL)+32))
	ks = *(*int32)(unsafe.Add(a, uint32(kr)+12))
	if ks != 4 {
		goto V
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if kt&8 == 0 {
		goto c
	}
	bj = s & -1048576
	ku = *(*int32)(unsafe.Add(a, uint32(bj)))
	if ku == 0 {
		goto bF
	}
	kv = *(*int32)(unsafe.Add(a, uint32(s-8)))
	hJ = kv & -4
bG:
	kw = *(*int32)(unsafe.Add(a, uint32(hJ)))
	kx = *(*int32)(unsafe.Add(a, uint32(kw)+12))
	if int32(1)<<(uint(kx)%32)&28 == 0 {
		goto c
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(ky)+3752))
	if dM == 0 {
		goto c
	}
	hK = int32(uint32(s) >> 3)
	kz = *(*int32)(unsafe.Add(a, uint32(s&-4096)+16))
	hL = 5
	hM = hK&511 + kz<<(uint(hL)%32)
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+4))
	if uint32(dN<<(uint(hL)%32)) <= uint32(hM+1) {
		goto c
	}
	dO = int32(uint32(hM) >> 5)
	if uint32(dN) <= uint32(dO) {
		goto bH
	}
	dP = int32(1) << (uint(hK) % 32)
	kA = *(*int32)(unsafe.Add(a, uint32(dM)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA+dO<<2)))
	if dP&kB == 0 {
		goto c
	}
	hN = bj + int32(uint32(s)>>6)&16380 - 192
	kC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hN)))))
	if kC&dP != 0 {
		goto c
	}
	kD = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(hN))), base.Ui32(dP)))
c:
	kE = 0
	kF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dL+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(kF)>>(uint(int32(uint32(s)>>3))%32))&1 == kE {
		goto e
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dK
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bi
	hO = dK
	bk = bi
bI:
	kI = *(*int32)(unsafe.Add(a, uint32(hO)))
	if uint32(kI) < 2 {
		goto W
	}
	o = *(*int32)(unsafe.Add(a, uint32(bk)))
	if o == 0 {
		goto j
	}
	dR = o & -1048576
	kJ = *(*int32)(unsafe.Add(a, uint32(dR)))
	if kJ != 0 {
		goto j
	}
	kK = *(*int32)(unsafe.Add(a, uint32(dR)+32))
	kL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kK)+8))))
	if kL != 0 {
		goto bJ
	}
	hQ = dR - -64
	kT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hQ+int32(uint32(o)>>6)&16380-256)))))
	hR = int32(uint32(o) >> 3)
	if int32(uint32(kT)>>(uint(hR)%32))&1 != 0 {
		goto j
	}
	hS = 1
	hT = hR&131071 + hS
	kU = 0
	kV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hQ+int32(uint32(hT)>>3)&32764-256)))))
	if int32(uint32(kV)>>(uint(hT)%32))&hS == kU {
		goto j
	}
	hU = 7
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	hV = *(*int32)(unsafe.Add(a, uint32(kW<<2)+uint32(_consts[11])))
	if uint32(hU) <= uint32(hV) {
		goto bK
	}
	hW = hV
bL:
	dS = o | hW
	dT = 0
	kX = m.G0
	t = kX - 16
	m.G0 = t
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(dT)
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(dT)
	kY = m.G1
	hX = *(*int32)(unsafe.Add(a, uint32(kY+172)))
	if hX != 0 {
		goto bM
	}
	h0 = dT
bN:
	dV = dS & -1048576
	kZ = *(*int32)(unsafe.Add(a, uint32(dV)))
	if kZ == 0 {
		goto bO
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(dS&-8-8)))
	h1 = k0 & -4
bP:
	k1 = *(*int32)(unsafe.Add(a, uint32(h1)))
	k2 = *(*int32)(unsafe.Add(a, uint32(k1)+12))
	if k2 != 1 {
		goto bQ
	}
	h3 = h0
bR:
	if h3 == 0 {
		goto X
	}
	dW = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if dW == 0 {
		goto X
	}
	k7 = 8
	k8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dW)+8))))
	k9 = k8 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dW)+8)), uint32(k9))
X:
	m.G0 = t + 16
j:
	la = *(*int32)(unsafe.Add(a, uint32(bk)))
	d = c
	q = la
	br = y
t:
	if q == 0 {
		goto bS
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(q)+1)))
	if lo&128 != 0 {
		goto u
	}
	ip = -2
	iq = int32(uint32(q) >> 3)
	lp = *(*int32)(unsafe.Add(a, uint32(q&-4096)+16))
	ea = iq&511 + lp<<5
	ir = 1
	bs = int32(uint32(ea+ir) >> 15)
	is = bs * -1640531527
	if uint32(is) <= uint32(ir) {
		goto bT
	}
	aV = is & ip
bU:
	J = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bt = J + 1864
	eb = 0
	bu = *(*int32)(unsafe.Add(a, uint32(J)+1872))
	if bu == eb {
		ep = eb
		eq = eb
		goto v
	}
	i3 = *(*int64)(unsafe.Add(a, uint32(bt)))
	it = base.I32_wrap_i64(i3) & 255
	ec = int32(uint32(aV) >> (uint(it) % 32))
	iu = 2
	ed = bu + ec<<(uint(iu)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ed
	iv = 32 - it
	iw = bu + int32(1)<<(uint(iv)%32)<<(uint(iu)%32) + ec<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iw
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	if ee == 0 {
		goto bV
	}
	if ee&-2 != aV {
		goto Y
	}
	lq = *(*int32)(unsafe.Add(a, uint32(iw)))
	if lq != bs {
		goto Y
	}
	mf = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bF = mf
Z:
	en = base.I32_wrap_i64(int64(uint64(bF) >> 32))
	eo = base.I32_wrap_i64(bF)
	if eo == 0 {
		goto bW
	}
	lv = *(*int32)(unsafe.Add(a, uint32(en)))
	if uint32(lv) < 2 {
		ep = en
		eq = eo
		goto v
	}
	lw = *(*int32)(unsafe.Add(a, uint32(eo)+4))
	es = lw
aa:
	if es != 0 {
		goto bX
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	e = d
	f = 0
	goto a
aS:
	a5 = aY & -2
	goto f
aT:
	a0 = fq
	goto aU
aV:
	fv = int32(1) << (uint(fu) % 32)
	goto aW
aX:
	ck = a2 + 8
	goto aY
aZ:
	if l3 == 0 {
		az = ax
		V = a1
		goto g
	}
	cl = l2
	cm = ck
	fx = l3
bY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(cm))))
	if jn != jo {
		goto r
	}
	fy = 1
	fz = fx - fy
	if fz != 0 {
		cl = cl + 2
		cm = cm + fy
		fx = fz
		goto bY
	}
	az = ax
	V = a1
	goto g
a1:
	cq = 1
	fE = fB - cq
	if fE != 0 {
		co = co + cq
		cp = cp + cq
		fB = fE
		goto a0
	}
	cr = cn
	goto J
a3:
	cu = a3 + 8
	goto a4
a5:
	if l3 == 0 {
		cD = cs
		cE = ay
		goto L
	}
	cv = l2
	cw = cu
	fQ = l3
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(cv))))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	if jr != js {
		goto s
	}
	fR = 1
	fS = fQ - fR
	if fS != 0 {
		cv = cv + 2
		cw = cw + fR
		fQ = fS
		goto bZ
	}
	az = ct
	V = ay
	goto g
a7:
	cA = 1
	fW = fT - cA
	if fW != 0 {
		cy = cy + cA
		cz = cz + cA
		fT = fW
		goto a6
	}
	cB = cx
	goto K
a8:
	jx = 0
	f2 = l & -1048576
	jy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f2|int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(jy)>>(uint(int32(uint32(l)>>3))%32))&1 == jx {
		goto b0
	}
b1:
	goto d
b0:
	jz = *(*int32)(unsafe.Add(a, uint32(f2)+32))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+4))
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, jA, l, jC)
	a = m.M
	b = m.StepsLeft
	goto b1
a9:
	f9 = f7
	goto ba
bb:
	cI = *(*int32)(unsafe.Add(a, uint32(ga)+76))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = cI
	if cI != 0 {
		goto b2
	}
b3:
	gc = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(gc)
	gd = gc
	goto bc
b2:
	gb = 0
	m.StepsLeft = b - 1
	Fn1154(m, cI, 8495374, gb, r+8, 31, gb)
	a = m.M
	b = m.StepsLeft
	goto b3
b4:
	gh = 0
	m.StepsLeft = b - 1
	Fn10874(m, gh, gh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	ge = cJ + 32
	goto be
bf:
	gf = *(*int32)(unsafe.Add(a, uint32(cJ)+4))
	jN = *(*int32)(unsafe.Add(a, uint32(gf)+3444))
	if jN == 0 {
		goto b4
	}
	jO = *(*int32)(unsafe.Add(a, uint32(gf)+3440))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	m.StepsLeft = b - 1
	Fn3524(m, jP, cG)
	a = m.M
	b = m.StepsLeft
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	gg = jQ
	goto bg
bp:
	i = -2
	goto bq
u:
	if br != 0 {
		e = d
		f = q
		goto a
	}
	mq = int64(*(*uint32)(unsafe.Add(a, uint32(q)+4)))
	j = av + l1&2047<<6
	lH = *(*int32)(unsafe.Add(a, uint32(j)+40))
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = lH
	mr = *(*int64)(unsafe.Add(a, uint32(j)+32))
	*(*int64)(unsafe.Add(a, uint32(j)+48)) = mr
	ms = *(*int64)(unsafe.Add(a, uint32(j)+16))
	mt = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = mt
	*(*int64)(unsafe.Add(a, uint32(j)+32)) = ms
	lI = *(*int32)(unsafe.Add(a, uint32(j)+24))
	lJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = lJ
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = lI
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(l1) | mq<<32
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = q
	e = d
	f = q
	goto a
v:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ep
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eq
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bs
	er = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = b - 1
	C = Fn1061(m, er)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto ab
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(C-4))))
	iH = 0
	if base.B2i32(lx&3 == iH)|base.B2i32(er == iH) != 0 {
		goto ab
	}
	base.MemoryFill(m, C, int32(0), er)
ab:
	if C != 0 {
		goto b5
	}
b6:
	es = 0
	goto aa
b7:
	iG = 0
	lt = m.G0
	bv = lt - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = iG
	*(*int32)(unsafe.Add(a, uint32(bv))) = iG
	m.StepsLeft = b - 1
	lu = Fn10873(m, 8584077, bv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = lu
	base.Wasm_trap_unreachable()
	for {
	}
W:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	h5 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	lb = *(*int32)(unsafe.Add(a, uint32(h6)+944))
	if lb == h5 {
		goto b7
	}
	lc = *(*int32)(unsafe.Add(a, uint32(h6)+940))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = ld
	m.StepsLeft = b - 1
	p = Fn5984(m, l0, l2, l3, l1)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto b8
	}
	u = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(u-11) < 4294967286 {
		goto b
	}
	le = *(*int32)(unsafe.Add(a, uint32(p)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(p)))
	if h7&64 != 0 {
		goto b9
	}
	k = le
ca:
	if h7&1024 != 0 {
		goto cb
	}
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if 9 < uint32((lj-48)&65535) {
		goto b
	}
	ak = 0
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bo = (lk - 48) & 255
	if bo != 0 {
		goto cc
	}
	if u != 1 {
		aU = ak
		goto k
	}
	d9 = 0
ac:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d9
	aU = 1
k:
	if aU == 0 {
		goto b
	}
cd:
	ij = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(p)))
	il = ik | 512
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(il))
	if ik&2048|base.B2i32(65535 < uint32(ij)) != 0 {
		goto b
	}
	ll = ij<<16 | il | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(ll))
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = dX
	if dX != 0 {
		goto ce
	}
	im = 0
cf:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = im
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	if p != 0 {
		goto cg
	}
ch:
	d = c
	q = 0
	br = y
	goto t
ad:
	if dQ == 0 {
		goto W
	}
	kH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hO = kH
	bk = dQ
	goto bI
br:
	cL = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cL != 0 {
		goto ci
	}
	gM = 0
	c5 = gi
cj:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = gM
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c5
	dQ = c5
	goto ad
ci:
	i0 = *(*int64)(unsafe.Add(a, uint32(n)))
	gj = base.I32_wrap_i64(i0) & 255
	gk = int32(uint32(i) >> (uint(gj) % 32))
	gl = 2
	a6 = cL + gk<<(uint(gl)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6
	gm = 32 - gj
	gn = a6 + int32(1)<<(uint(gm)%32)<<(uint(gl)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gn
	cM = *(*int32)(unsafe.Add(a, uint32(a6)))
	if cM == 0 {
		goto ck
	}
	if cM&-2 != i {
		goto l
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(gn)))
	jX = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if jX != l3 {
		goto l
	}
	jY = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	gp = *(*int32)(unsafe.Add(a, uint32(a7)))
	if gp&64 != 0 {
		goto cl
	}
	cN = jY
cm:
	if gp&1024 != 0 {
		goto cn
	}
	gt = l3 << 1
	cQ = 0
	if gt == cQ {
		cU = cQ
		goto ae
	}
	cR = cN
	cS = l2
	gu = gt
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(cS))))
	if gv == gw {
		goto cp
	}
	cU = gv - gw
ae:
	if cU != 0 {
		goto l
	}
af:
	lT = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bA = lT
ag:
	gM = base.I32_wrap_i64(int64(uint64(bA) >> 32))
	c5 = base.I32_wrap_i64(bA)
	goto cj
ck:
	lS = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bA = lS
	goto ag
l:
	cV = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cV)
	gy = l3 << 1
	gz = -1
	lU = *(*int64)(unsafe.Add(a, uint32(c)))
	aB = a6
	W = cL
	X = cM
	aC = gk
	aD = cV
	aE = cV
	ao = i0
	ap = lU
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aD != 0 {
		cW = c
		z = W
		K = ao
		L = ap
		Y = 1
		goto ah
	}
	if X == 1 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, uint32(aB))) = X | 1
	lW = *(*int64)(unsafe.Add(a, uint32(n)))
	j1 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cW = c + 8
	z = j1
	K = lW
	L = ap
	Y = 0
ah:
	gA = 1
	aF = aE + gA
	aG = (aF + aC) & int32(int64(gz<<(uint(gm)%32))^int64(gz))
	G = z + aG<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = G
	if z != 0 {
		goto cr
	}
	gB = 0
cs:
	gC = G + gB<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gC
	Z = *(*int32)(unsafe.Add(a, uint32(G)))
	if Z == 0 {
		a9 = cW
		goto w
	}
	if Z&-2 != i {
		aB = G
		W = z
		X = Z
		aC = aG
		aD = Y
		aE = aF
		ao = K
		ap = L
		goto m
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(gC)))
	j2 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if j2 != l3 {
		aB = G
		W = z
		X = Z
		aC = aG
		aD = Y
		aE = aF
		ao = K
		ap = L
		goto m
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	gD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if gD&64 != 0 {
		goto ct
	}
	cX = j3
cu:
	if gD&1024 != 0 {
		goto cv
	}
	c0 = 0
	if gy == c0 {
		c4 = c0
		goto ai
	}
	c1 = cX
	c2 = l2
	gI = gy
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(c2))))
	if gJ == gK {
		goto cx
	}
	c4 = gJ - gK
ai:
	if c4 != 0 {
		aB = G
		W = z
		X = Z
		aC = aG
		aD = Y
		aE = aF
		ao = K
		ap = L
		goto m
	}
	a9 = c + 8
w:
	*(*int64)(unsafe.Add(a, uint32(c))) = L
	lX = *(*int64)(unsafe.Add(a, uint32(a9)))
	bA = lX
	goto ag
cl:
	cN = a7 + 8
	goto cm
cn:
	if l3 == 0 {
		goto af
	}
	cO = l2
	cP = cN
	gq = l3
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	if jZ != j0 {
		goto l
	}
	gr = 1
	gs = gq - gr
	if gs != 0 {
		cO = cO + 2
		cP = cP + gr
		gq = gs
		goto cy
	}
	goto af
cp:
	cT = 1
	gx = gu - cT
	if gx != 0 {
		cR = cR + cT
		cS = cS + cT
		gu = gx
		goto co
	}
	cU = cQ
	goto ae
cq:
	lV = *(*int64)(unsafe.Add(a, uint32(c)+8))
	cW = c
	z = W
	K = ao
	L = lV
	Y = 1
	goto ah
cr:
	gB = gA << (uint(32-base.I32_wrap_i64(K)&255) % 32)
	goto cs
ct:
	cX = a8 + 8
	goto cu
cv:
	gE = c + 8
	if l3 == 0 {
		a9 = gE
		goto w
	}
	cY = l2
	cZ = cX
	gF = l3
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(cY))))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(cZ))))
	if j4 != j5 {
		aB = G
		W = z
		X = Z
		aC = aG
		aD = Y
		aE = aF
		ao = K
		ap = L
		goto m
	}
	gG = 1
	gH = gF - gG
	if gH != 0 {
		cY = cY + 2
		cZ = cZ + gG
		gF = gH
		goto cz
	}
	a9 = gE
	goto w
cx:
	c3 = 1
	gL = gI - c3
	if gL != 0 {
		c1 = c1 + c3
		c2 = c2 + c3
		gI = gL
		goto cw
	}
	c4 = c0
	goto ai
e:
	kG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	dQ = kG
	goto ad
bs:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = i
	goto R
bt:
	lY = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bB = lY
	goto Q
h:
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dg)
	g1 = l3 << 1
	g2 = -1
	l4 = *(*int64)(unsafe.Add(a, uint32(c)))
	aH = ba
	aa = c6
	ab = c7
	aI = gO
	aJ = dg
	aK = dg
	aq = i1
	ar = l4
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ != 0 {
		dh = c
		A = aa
		N = aq
		O = ar
		ac = 1
		goto aj
	}
	if ab == 1 {
		goto cA
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = ab | 1
	l6 = *(*int64)(unsafe.Add(a, uint32(aA)))
	ka = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	dh = c + 8
	A = ka
	N = l6
	O = ar
	ac = 0
aj:
	g3 = 1
	aL = aK + g3
	aM = (aL + aI) & int32(int64(g2<<(uint(gQ)%32))^int64(g2))
	H = A + aM<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	if A != 0 {
		goto cB
	}
	g4 = 0
cC:
	g5 = H + g4<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g5
	ad = *(*int32)(unsafe.Add(a, uint32(H)))
	if ad == 0 {
		bd = dh
		goto x
	}
	if ad&-2 != i {
		aH = H
		aa = A
		ab = ad
		aI = aM
		aJ = ac
		aK = aL
		aq = N
		ar = O
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g5)))
	kb = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if kb != l3 {
		aH = H
		aa = A
		ab = ad
		aI = aM
		aJ = ac
		aK = aL
		aq = N
		ar = O
		goto n
	}
	kc = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if g6&64 != 0 {
		goto cD
	}
	di = kc
cE:
	if g6&1024 != 0 {
		goto cF
	}
	dl = 0
	if g1 == dl {
		dp = dl
		goto ak
	}
	dm = di
	dn = l2
	hb = g1
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	if hc == hd {
		goto cH
	}
	dp = hc - hd
ak:
	if dp != 0 {
		aH = H
		aa = A
		ab = ad
		aI = aM
		aJ = ac
		aK = aL
		aq = N
		ar = O
		goto n
	}
	bd = c + 8
x:
	*(*int64)(unsafe.Add(a, uint32(c))) = O
	l7 = *(*int64)(unsafe.Add(a, uint32(bd)))
	bB = l7
	goto Q
bu:
	c8 = bb + 8
	goto bv
bw:
	if l3 == 0 {
		goto P
	}
	c9 = l2
	da = c8
	gT = l3
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if j8 != j9 {
		goto h
	}
	gU = 1
	gV = gT - gU
	if gV != 0 {
		c9 = c9 + 2
		da = da + gU
		gT = gV
		goto cI
	}
	goto P
by:
	de = 1
	g0 = gX - de
	if g0 != 0 {
		dc = dc + de
		dd = dd + de
		gX = g0
		goto bx
	}
	df = db
	goto O
cA:
	l5 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dh = c
	A = aa
	N = aq
	O = l5
	ac = 1
	goto aj
cB:
	g4 = g3 << (uint(32-base.I32_wrap_i64(N)&255) % 32)
	goto cC
cD:
	di = bc + 8
	goto cE
cF:
	g7 = c + 8
	if l3 == 0 {
		bd = g7
		goto x
	}
	dj = l2
	dk = di
	g8 = l3
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kd = int32(*(*uint16)(unsafe.Add(a, uint32(dj))))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(dk))))
	if kd != ke {
		aH = H
		aa = A
		ab = ad
		aI = aM
		aJ = ac
		aK = aL
		aq = N
		ar = O
		goto n
	}
	g9 = 1
	ha = g8 - g9
	if ha != 0 {
		dj = dj + 2
		dk = dk + g9
		g8 = ha
		goto cJ
	}
	bd = g7
	goto x
cH:
	do = 1
	he = hb - do
	if he != 0 {
		dm = dm + do
		dn = dn + do
		hb = he
		goto cG
	}
	dp = dl
	goto ak
bz:
	l8 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bC = l8
	goto U
i:
	dA = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dA)
	hv = l3 << 1
	hw = -1
	ma = *(*int64)(unsafe.Add(a, uint32(c)))
	aN = be
	ae = dq
	af = dr
	aO = hi
	aP = dA
	aQ = dA
	as = i2
	at = ma
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP != 0 {
		dB = c
		B = ae
		P = as
		Q = at
		ag = 1
		goto al
	}
	if af == 1 {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(aN))) = af | 1
	mc = *(*int64)(unsafe.Add(a, uint32(n)))
	kk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dB = c + 8
	B = kk
	P = mc
	Q = at
	ag = 0
al:
	hx = 1
	aR = aQ + hx
	aS = (aR + aO) & int32(int64(hw<<(uint(hk)%32))^int64(hw))
	I = B + aS<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	if B != 0 {
		goto cL
	}
	hy = 0
cM:
	hz = I + hy<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hz
	ah = *(*int32)(unsafe.Add(a, uint32(I)))
	if ah == 0 {
		bh = dB
		goto y
	}
	if ah&-2 != i {
		aN = I
		ae = B
		af = ah
		aO = aS
		aP = ag
		aQ = aR
		as = P
		at = Q
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(hz)))
	kl = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if kl != l3 {
		aN = I
		ae = B
		af = ah
		aO = aS
		aP = ag
		aQ = aR
		as = P
		at = Q
		goto o
	}
	km = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	hA = *(*int32)(unsafe.Add(a, uint32(bg)))
	if hA&64 != 0 {
		goto cN
	}
	dC = km
cO:
	if hA&1024 != 0 {
		goto cP
	}
	dF = 0
	if hv == dF {
		dJ = dF
		goto am
	}
	dG = dC
	dH = l2
	hF = hv
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(dG))))
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if hG == hH {
		goto cR
	}
	dJ = hG - hH
am:
	if dJ != 0 {
		aN = I
		ae = B
		af = ah
		aO = aS
		aP = ag
		aQ = aR
		as = P
		at = Q
		goto o
	}
	bh = c + 8
y:
	*(*int64)(unsafe.Add(a, uint32(c))) = Q
	md = *(*int64)(unsafe.Add(a, uint32(bh)))
	bC = md
	goto U
bA:
	ds = bf + 8
	goto bB
bC:
	if l3 == 0 {
		goto T
	}
	dt = l2
	du = ds
	hn = l3
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if ki != kj {
		goto i
	}
	ho = 1
	hp = hn - ho
	if hp != 0 {
		dt = dt + 2
		du = du + ho
		hn = hp
		goto cS
	}
	goto T
bE:
	dy = 1
	hu = hr - dy
	if hu != 0 {
		dw = dw + dy
		dx = dx + dy
		hr = hu
		goto bD
	}
	dz = dv
	goto S
cK:
	mb = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dB = c
	B = ae
	P = as
	Q = mb
	ag = 1
	goto al
cL:
	hy = hx << (uint(32-base.I32_wrap_i64(P)&255) % 32)
	goto cM
cN:
	dC = bg + 8
	goto cO
cP:
	hB = c + 8
	if l3 == 0 {
		bh = hB
		goto y
	}
	dD = l2
	dE = dC
	hC = l3
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kn = int32(*(*uint16)(unsafe.Add(a, uint32(dD))))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(dE))))
	if kn != ko {
		aN = I
		ae = B
		af = ah
		aO = aS
		aP = ag
		aQ = aR
		as = P
		at = Q
		goto o
	}
	hD = 1
	hE = hC - hD
	if hE != 0 {
		dD = dD + 2
		dE = dE + hD
		hC = hE
		goto cT
	}
	bh = hB
	goto y
cR:
	dI = 1
	hI = hF - dI
	if hI != 0 {
		dG = dG + dI
		dH = dH + dI
		hF = hI
		goto cQ
	}
	dJ = dF
	goto am
bH:
	m.StepsLeft = b - 1
	Fn10874(m, dO, dN)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bF:
	hJ = bj + 32
	goto bG
bJ:
	kM = 0
	hP = o & -1048576
	kN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hP|int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(kN)>>(uint(int32(uint32(o)>>3))%32))&1 == kM {
		goto cU
	}
cV:
	kS = *(*int32)(unsafe.Add(a, uint32(bk)))
	d = c
	q = kS
	br = y
	goto t
cU:
	kO = *(*int32)(unsafe.Add(a, uint32(hP)+32))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+4))
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, kP, o, kR)
	a = m.M
	b = m.StepsLeft
	goto cV
bK:
	hW = hU
	goto bL
bM:
	dU = *(*int32)(unsafe.Add(a, uint32(hX)+76))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = dU
	if dU != 0 {
		goto cW
	}
cX:
	hZ = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(hZ)
	h0 = hZ
	goto bN
cW:
	hY = 0
	m.StepsLeft = b - 1
	Fn1154(m, dU, 8495374, hY, t+8, 31, hY)
	a = m.M
	b = m.StepsLeft
	goto cX
cY:
	h4 = 0
	m.StepsLeft = b - 1
	Fn10874(m, h4, h4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	h1 = dV + 32
	goto bP
bQ:
	h2 = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	k3 = *(*int32)(unsafe.Add(a, uint32(h2)+3444))
	if k3 == 0 {
		goto cY
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(h2)+3440))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)))
	m.StepsLeft = b - 1
	Fn3524(m, k5, dS)
	a = m.M
	b = m.StepsLeft
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	h3 = k6
	goto bR
b8:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto b
b9:
	k = p + 8
	goto ca
cb:
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if 9 < uint32((lf-48)&255) {
		goto b
	}
	ai = 0
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bl = (lg - 48) & 255
	if bl != 0 {
		goto cZ
	}
	if u != 1 {
		aT = ai
		goto p
	}
	d3 = 0
an:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = d3
	aT = 1
p:
	if aT != 0 {
		goto cd
	}
	goto b
cZ:
	if 2 <= uint32(u) {
		goto c0
	}
	if u == 1 {
		d3 = bl
		goto an
	}
	aT = ai
	goto p
c0:
	h8 = k + u
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	h9 = lh - 48
	if 9 < uint32(h9&255) {
		goto c1
	}
	ia = h9
	bm = bl
	aj = k + 2
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = ia & 255
	dZ = dY + bm*10
	if uint32(h8) <= uint32(aj) {
		d0 = aj
		d1 = dZ
		bn = bm
		d2 = dY
		goto ao
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ib = li - 48
	if uint32(ib&255) <= 9 {
		ia = ib
		bm = dZ
		aj = aj + 1
		goto c2
	}
	d0 = aj
	d1 = dZ
	bn = bm
	d2 = dY
ao:
	if d0 != h8 {
		aT = ai
		goto p
	}
	ic = 429496729
	if base.B2i32(bn == ic)&base.B2i32(uint32(d2) < 5)|base.B2i32(uint32(bn) < uint32(ic)) != 0 {
		d3 = d1
		goto an
	}
	aT = ai
	goto p
c1:
	d0 = k + 1
	d1 = bl
	bn = ai
	d2 = ai
	goto ao
cc:
	if 2 <= uint32(u) {
		goto c3
	}
	if u == 1 {
		d9 = bo
		goto ac
	}
	aU = ak
	goto k
c3:
	id = k + u<<1
	ie = int32(*(*uint16)(unsafe.Add(a, uint32(k)+2)))
	if 9 < uint32((ie-48)&65535) {
		goto c4
	}
	ig = ie
	bp = bo
	al = k + 4
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = ig & 15
	d5 = d4 + bp*10
	if uint32(id) <= uint32(al) {
		d6 = al
		d7 = d5
		bq = bp
		d8 = d4
		goto ap
	}
	ih = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if uint32((ih-48)&65535) <= 9 {
		ig = ih
		bp = d5
		al = al + 2
		goto c5
	}
	d6 = al
	d7 = d5
	bq = bp
	d8 = d4
ap:
	if d6 != id {
		aU = ak
		goto k
	}
	ii = 429496729
	if base.B2i32(bq == ii)&base.B2i32(uint32(d8) < 5)|base.B2i32(uint32(bq) < uint32(ii)) != 0 {
		d9 = d7
		goto ac
	}
	aU = ak
	goto k
c4:
	d6 = k + 2
	d7 = bo
	bq = ak
	d8 = ak
	goto ap
ce:
	lm = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	im = lm
	goto cf
cg:
	in = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if in != 0 {
		goto c6
	}
	io = n
c7:
	m.StepsLeft = b - 1
	ln = Fn6719(m, io, c+16, c+8)
	a = m.M
	b = m.StepsLeft
	if ln != 0 {
		d = c
		q = p
		br = y
		goto t
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto ch
c6:
	io = in
	goto c7
bS:
	e = d
	f = 0
	goto a
bT:
	aV = ip
	goto bU
bV:
	me = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bF = me
	goto Z
Y:
	ix = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(ix)
	iy = -1
	mg = *(*int64)(unsafe.Add(a, uint32(d)+8))
	iz = ix
	ef = 1
	iA = ec
	eg = bu
	iB = ed
	eh = ee
	eK = i3
	eL = mg
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = d + 8
	if iz != 0 {
		am = eg
		ei = iC
		bD = eK
		bE = eL
		ej = 1
		goto aq
	}
	if eh == 1 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(iB))) = eh | 1
	mi = *(*int64)(unsafe.Add(a, uint32(J)+1864))
	lr = *(*int32)(unsafe.Add(a, uint32(J)+1872))
	am = lr
	ei = d + 16
	bD = mi
	bE = eL
	ej = 0
aq:
	ek = (ef + iA) & int32(int64(iy<<(uint(iv)%32))^int64(iy))
	el = am + ek<<2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = el
	if am != 0 {
		goto da
	}
	iD = 0
db:
	iE = am + iD<<2 + ek<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iE
	em = *(*int32)(unsafe.Add(a, uint32(el)))
	if em != 0 {
		goto dc
	}
	iF = ei
dd:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bE
	mj = *(*int64)(unsafe.Add(a, uint32(iF)))
	bF = mj
	goto Z
c9:
	mh = *(*int64)(unsafe.Add(a, uint32(d)+16))
	am = eg
	ei = iC
	bD = eK
	bE = mh
	ej = 1
	goto aq
da:
	iD = int32(1) << (uint(32-base.I32_wrap_i64(bD)&255) % 32)
	goto db
ar:
	iz = ej
	ef = ef + 1
	iA = ek
	eg = am
	iB = el
	eh = em
	eK = bD
	eL = bE
	goto c8
dc:
	if em&-2 != aV {
		goto ar
	}
	ls = *(*int32)(unsafe.Add(a, uint32(iE)))
	if ls != bs {
		goto ar
	}
	iF = d + 16
	goto dd
bW:
	ep = en
	eq = 0
	goto v
b5:
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	m.StepsLeft = b - 1
	ly = Fn2607(m, bt, d+16, d+8, d)
	a = m.M
	b = m.StepsLeft
	if ly == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, C)
		a = m.M
		b = m.StepsLeft
		goto b6
	}
	base.MemoryFill(m, C, int32(0), int32(4096))
	es = C
	goto aa
z:
	if by == 0 {
		goto u
	}
	iY = by + int32(uint32(ea)>>5)&1023<<2
	lG = *(*int32)(unsafe.Add(a, uint32(iY)))
	*(*int32)(unsafe.Add(a, uint32(iY))) = int32(int64(lG) | int64(int32(1)<<(uint(iq)%32)))
	goto u
A:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aW
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eH
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eI
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bw
	eJ = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = b - 1
	D = Fn1061(m, eJ)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto as
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(D-4))))
	iX = 0
	if base.B2i32(lE&3 == iX)|base.B2i32(eJ == iX) != 0 {
		goto as
	}
	base.MemoryFill(m, D, int32(0), eJ)
as:
	if D != 0 {
		goto de
	}
df:
	by = 0
	goto z
B:
	eF = base.I32_wrap_i64(int64(uint64(bI) >> 32))
	eG = base.I32_wrap_i64(bI)
	if eG == 0 {
		goto dg
	}
	lC = *(*int32)(unsafe.Add(a, uint32(eF)))
	if uint32(lC) < 2 {
		eH = eF
		eI = eG
		goto A
	}
	lD = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	by = lD
	goto z
bX:
	iI = -2
	bw = int32(uint32(ea) >> 15)
	iJ = bw * -1640531527
	if uint32(iJ) <= 1 {
		goto dh
	}
	aW = iJ & iI
di:
	et = 0
	bx = *(*int32)(unsafe.Add(a, uint32(J)+1872))
	if bx == et {
		eH = et
		eI = et
		goto A
	}
	i4 = *(*int64)(unsafe.Add(a, uint32(bt)))
	iK = base.I32_wrap_i64(i4) & 255
	eu = int32(uint32(aW) >> (uint(iK) % 32))
	iL = 2
	ev = bx + eu<<(uint(iL)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ev
	iM = 32 - iK
	iN = bx + int32(1)<<(uint(iM)%32)<<(uint(iL)%32) + eu<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iN
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if ew == 0 {
		goto dj
	}
	if ew&-2 != aW {
		goto at
	}
	lz = *(*int32)(unsafe.Add(a, uint32(iN)))
	if lz != bw {
		goto at
	}
	ml = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bI = ml
	goto B
dh:
	aW = iI
	goto di
dj:
	mk = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bI = mk
	goto B
at:
	iO = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(iO)
	iP = -1
	mm = *(*int64)(unsafe.Add(a, uint32(d)+8))
	iQ = iO
	ex = 1
	iR = eu
	ey = bx
	iS = ev
	ez = ew
	eM = i4
	eN = mm
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = d + 8
	if iQ != 0 {
		an = ey
		eA = iT
		bG = eM
		bH = eN
		eB = 1
		goto au
	}
	if ez == 1 {
		goto dl
	}
	*(*int32)(unsafe.Add(a, uint32(iS))) = ez | 1
	mo = *(*int64)(unsafe.Add(a, uint32(J)+1864))
	lA = *(*int32)(unsafe.Add(a, uint32(J)+1872))
	an = lA
	eA = d + 16
	bG = mo
	bH = eN
	eB = 0
au:
	eC = (ex + iR) & int32(int64(iP<<(uint(iM)%32))^int64(iP))
	eD = an + eC<<2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eD
	if an != 0 {
		goto dm
	}
	iU = 0
dn:
	iV = an + iU<<2 + eC<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iV
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	if eE != 0 {
		goto do
	}
	iW = eA
dp:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bH
	mp = *(*int64)(unsafe.Add(a, uint32(iW)))
	bI = mp
	goto B
dl:
	mn = *(*int64)(unsafe.Add(a, uint32(d)+16))
	an = ey
	eA = iT
	bG = eM
	bH = mn
	eB = 1
	goto au
dm:
	iU = int32(1) << (uint(32-base.I32_wrap_i64(bG)&255) % 32)
	goto dn
av:
	iQ = eB
	ex = ex + 1
	iR = eC
	ey = an
	iS = eD
	ez = eE
	eM = bG
	eN = bH
	goto dk
do:
	if eE&-2 != aW {
		goto av
	}
	lB = *(*int32)(unsafe.Add(a, uint32(iV)))
	if lB != bw {
		goto av
	}
	iW = d + 16
	goto dp
dg:
	eH = eF
	eI = 0
	goto A
de:
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	m.StepsLeft = b - 1
	lF = Fn2607(m, bt, d+16, d+8, d)
	a = m.M
	b = m.StepsLeft
	if lF == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, D)
		a = m.M
		b = m.StepsLeft
		goto df
	}
	base.MemoryFill(m, D, int32(0), int32(4096))
	by = D
	goto z
}
func Fn6912(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a7, gD, c, gE, gF, Z, a8, K, gG, aB, aa, gH, gI, cR, gJ, gK int32
	var gL, cS, gM, gN, gO, gP, gQ, gR, gS, gT, a9, cT, gU, cU, cV, gV int32
	var ba, gW, gX, bb, cW, cX, cY, cZ, bc, c0, c1, gY, gZ, bd, p, c2 int32
	var c3, be, ab, g0, c4, g1, L, g2, z, g3, g4, ac, c5, c6, c7, ad int32
	var c8, c9, da, db, dc, g5, bf, dd, g6, de, g7, g8, g9, bg, ha, t int32
	var df, hb, dg, bh, dh, hc, di, bi, dj, A, dk, dl, dm, dn, N, do int32
	var dp, dq, dr, ds, dt, bj, du, B, dv, dw, bk, aC, hd, dx, he, dy int32
	var dz, dA, dB, bl, dC, hf, hg, hh, dD, dE, bm, dF, hi, bn, dG, hj int32
	var dH, dI, hk, bo, hl, hm, bp, dJ, dK, dL, dM, bq, dN, dO, O, ae int32
	var dP, hn, ho, hp, hq, dQ, hr, dR, br, dS, hs, dT, ht, bs, hu, hv int32
	var bt, dU, dV, dW, bu, dX, dY, hw, hx, bv, hy, hz, hA, hB, bw, dZ int32
	var hC, hD, d0, hE, hF, af, aD, d1, ag, d2, d3, d4, hG, hH, hI, d5 int32
	var bx, hJ, ah, d6, d7, aE, d8, aF, by, d9, ea, bz, hK, eb, ec, ed int32
	var ee, aG, bA, bB, hL, ef, eg, eh, ei, hM, ej, ai, C, D, ek, el int32
	var hN, hO, hP, hQ, hR, hS, E, em, hT, hU, hV, hW, aH, en, P, bC int32
	var hX, bD, hY, hZ, eo, h0, ep, bE, eq, h1, er, h2, h3, h4, es, F int32
	var Q, R, et, h5, eu, aI, ev, h6, bF, ew, h7, ex, ey, ez, h8, bG int32
	var eA, h9, eB, eC, ia, ib, ic, id, ie, eD, ig, eE, eF, aJ, ih, u int32
	var ii, eG, ij, ik, bH, il, S, im, in, bI, eH, io, ip, bJ, bK, iq int32
	var ir, eI, is, it, eJ, iu, v, iv, iw, ix, iy, iz, iA, eK, eL, iB int32
	var eM, iC, eN, iD, q, eO, bL, iE, eP, eQ, eR, eS, iF, bM, iG, eT int32
	var iH, aj, eU, eV, ak, iI, iJ, G, eW, e, eX, iK, eY, iL, al, iM int32
	var bN, eZ, e0, e1, iN, e2, iO, iP, am, bO, e3, e4, e5, iQ, e6, iR int32
	var iS, an, bP, e7, e8, e9, iT, fa, iU, bQ, fb, iV, l, iW, fc, d int32
	var iX, iY, iZ, fd, bR, aK, aL, fe, T, i0, bS, ff, i1, fg, n, ao int32
	var i2, U, aM, i3, i4, aN, bT, bU, bV, i5, i6, bW, i7, i8, r, ap int32
	var fh, i9, ja, jb, fi, aq, jc, jd, je, fj, fk, jf, jg, bX, jh, ji int32
	var jj, fl, bY, V, jk, bZ, fm, jl, fn, o, ar, jm, W, aO, jn, jo int32
	var aP, b0, b1, b2, jp, jq, b3, jr, js, s, as, fo, jt, ju, jv, fp int32
	var at, jw, jx, jy, fq, fr, jz, jA, b4, jB, jC, jD, h, fs, b5, jE int32
	var b6, ft, fu, fv, fw, fx, fy, jF, b7, g, fz, jG, fA, b8, fB, fC int32
	var b9, fD, fE, ca, cb, cc, aQ, fF, cd, ce, fG, fH, aR, au, jH, jI int32
	var jJ, aS, cf, cg, ch, jK, jL, ci, f, w, cj, jM, jN, fI, jO, k int32
	var fJ, aT, aU, jP, jQ, aV, ck, cl, cm, jR, jS, av, fK, jT, fL, jU int32
	var cn, fM, fN, aw, co, aW, aX, jV, jW, aY, cp, cq, cr, jX, jY, ax int32
	var fO, fP, fQ, ay, jZ, fR, cs, j0, fS, j1, aZ, j2, fT, ct, fU, x int32
	var fV, j3, fW, cu, fX, fY, j4, fZ, j5, f0, X, j6, j7, a0, cv, cw int32
	var cx, j8, j9, H, ka, f1, cy, f2, kb, kc, az, I, f3, f4, kd, f5 int32
	var cz, ke, kf, kg, kh, ki, kj, kk, a1, cA, j, f6, cB, f7, cC, a2 int32
	var kl, km, kn, ko, cD, i, f8, f9, kp, ga, cE, cF, gb, cG, gc, gd int32
	var kq, ge, gf, kr, gg, a3, gh, gi, gj, gk, a4, cH, gl, cI, cJ, gm int32
	var gn, gp, cK, gq, gr, cL, gs, cM, cN, cO, ks, gt, gu, a5, kt, gv int32
	var gw, ku, gx, Y, aA, gy, kv, kw, kx, ky, gz, y, kz, kA, kB, kC int32
	var a6, kD, kE, cP, kF, kG, gA, kH, gB, cQ, J, gC int64
	_, _, _, _, _, _, _, _, _, _, _, _ = g6, g7, g8, g9, hS, ip, iE, i2, jm, kb, kc, kn
	a7 = 0
	gD = m.G0
	c = gD - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + 8
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = c + 44
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = gE
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 32
	Z = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = gF
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 25515860
	a8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	K = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if K&3 == 2 {
		goto ai
	}
	c1 = a7
aj:
	gY = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if uint32(l5) < uint32(gY) {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	gG = *(*int32)(unsafe.Add(a, uint32(a8)+44))
	aB = K & -4
	if aB == 0 {
		goto h
	}
	aa = K & -1048576
	gH = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gH == 0 {
		goto am
	}
	gI = *(*int32)(unsafe.Add(a, uint32(aB-8)))
	cR = gI & -4
an:
	gJ = *(*int32)(unsafe.Add(a, uint32(cR)))
	gK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gJ)+8))))
	if gK == 0 {
		goto h
	}
	gL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa+int32(uint32(K)>>6)&16380-192)))))
	if int32(uint32(gL)>>(uint(int32(uint32(K)>>3))%32))&1 != 0 {
		goto h
	}
	cS = *(*int32)(unsafe.Add(a, uint32(aa)+32))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(cS)+16)))
	if gM == 1 {
		goto ao
	}
ap:
	gR = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(K&-4096)+4)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, gR, aB, gT)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = 3
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aB
	a9 = *(*int32)(unsafe.Add(a, uint32(l4)))
	cT = a9 + 48
	gU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cU = *(*int32)(unsafe.Add(a, uint32(a9)+48))
	if uint32(cU) < 6 {
		goto i
	}
	cV = *(*int32)(unsafe.Add(a, uint32(a9&-1048576)+32))
	gV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cV)+8))))
	if gV == 0 {
		goto i
	}
	ba = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	gW = *(*int32)(unsafe.Add(a, uint32(ba)))
	gX = *(*int32)(unsafe.Add(a, uint32(gW)+48))
	m.StepsLeft = b - 1
	m.T0[gX].(func(*base.Module, int32, int32, int32, int32))(m, c+72, ba, cT, 8505847)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bb == 0 {
		goto i
	}
	cW = *(*int32)(unsafe.Add(a, uint32(bb)))
	if cW == 0 {
		goto i
	}
	cX = bb + 8
	if cX != 0 {
		goto aq
	}
	cY = 4
ar:
	cZ = cW
	bc = cY
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3526(m, ba, bc)
	a = m.M
	b = m.StepsLeft
	c0 = cZ - 1
	if c0 != 0 {
		cZ = c0
		bc = bc + 4
		goto as
	}
i:
	*(*int32)(unsafe.Add(a, uint32(cT))) = gU
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = cU
	c1 = gG
	goto aj
am:
	cR = aa + 32
	goto an
ao:
	gN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	gO = *(*int32)(unsafe.Add(a, uint32(gN)+68))
	gP = m.G1
	gQ = *(*int32)(unsafe.Add(a, uint32(gP+172)))
	if gO != gQ {
		goto h
	}
	goto ap
aq:
	cY = cX
	goto ar
p:
	dv = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 25515860
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = dv
	if B != 0 {
		goto at
	}
	dD = dv
	dE = Z
au:
	*(*int32)(unsafe.Add(a, uint32(dE))) = dD
	bm = *(*int32)(unsafe.Add(a, uint32(l4)))
	dF = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if dF == 0 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+44)) = c1
	hi = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(hi)+4)) = dF | 2
	bn = *(*int32)(unsafe.Add(a, uint32(l4)))
	dG = bn + 48
	hj = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dH = *(*int32)(unsafe.Add(a, uint32(bn)+48))
	if uint32(dH) < 6 {
		goto j
	}
	dI = *(*int32)(unsafe.Add(a, uint32(bn&-1048576)+32))
	hk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dI)+8))))
	if hk == 0 {
		goto j
	}
	bo = *(*int32)(unsafe.Add(a, uint32(dI)+4))
	hl = *(*int32)(unsafe.Add(a, uint32(bo)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl)+48))
	m.StepsLeft = b - 1
	m.T0[hm].(func(*base.Module, int32, int32, int32, int32))(m, c+72, bo, dG, 8505847)
	a = m.M
	b = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if bp == 0 {
		goto j
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bp)))
	if dJ == 0 {
		goto j
	}
	dK = bp + 8
	if dK != 0 {
		goto aw
	}
	dL = 4
ax:
	dM = dJ
	bq = dL
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3526(m, bo, bq)
	a = m.M
	b = m.StepsLeft
	dN = dM - 1
	if dN != 0 {
		dM = dN
		bq = bq + 4
		goto ay
	}
j:
	*(*int32)(unsafe.Add(a, uint32(dG))) = hj
	dO = *(*int32)(unsafe.Add(a, uint32(l4)))
	O = *(*int32)(unsafe.Add(a, uint32(dO)+52))
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(dO)+52)) = ae
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dH
	if O == ae {
		y = ae
		goto a
	}
	dP = 1
	hn = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(O))), base.Ui32(dP)))
	if hn&2147483647 != dP {
		y = ae
		goto a
	}
	ho = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if ho == 0 {
		goto q
	}
	hp = 0
	hq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(O)))))
	if hq < hp {
		goto q
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if dQ == 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, dQ)
	a = m.M
	b = m.StepsLeft
q:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	y = ae
a:
	kz = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kA = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(kz))) = kA
	kB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	kC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(kB))) = kC
	m.G0 = c + 96
	m.StepsLeft = b
	return y
az:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	B = L
	goto p
ak:
	gZ = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	bd = gZ + l5*20
	p = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if uint32(p) <= 1073741823 {
		goto aA
	}
aB:
	if l0 != 0 {
		goto aC
	}
aD:
	B = 0
	goto p
aE:
	L = 0
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	z = g2 + 996
	if 1044481 <= uint32(ab) {
		goto aF
	}
	if uint32(ab) <= 4080 {
		goto aG
	}
	ac = (be + 4103) & 2093056
	c5 = 28 - base.I32_clz(ac-1)
	m.StepsLeft = b - 1
	c6 = Fn3409(m, z, ac, c5, 16, L)
	a = m.M
	b = m.StepsLeft
	if c6 == 0 {
		goto aH
	}
	ad = c6
aI:
	c8 = ad & -1048576
	c9 = c8 | int32(uint32(ad)>>15)&28
	da = 1
	db = 12
	dc = int32(uint32(ad) >> (uint(db) % 32))
	g5 = *(*int32)(unsafe.Add(a, uint32(c9)+52))
	*(*int32)(unsafe.Add(a, uint32(c9)+52)) = int32(int64(da<<(uint(dc)%32)) | int64(g5))
	bf = dc&255 + int32(uint32(ac)>>(uint(db)%32)) - da
	dd = int32(uint32(bf) >> 5)
	if uint32(bf) < 256 {
		goto aJ
	}
	m.StepsLeft = b - 1
	Fn10874(m, dd, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	c2 = 1073741824
	if uint32(c2) <= uint32(p) {
		goto aK
	}
	c3 = p
aL:
	be = c3 << 2
	ab = be + 8
	if uint32(be) <= uint32(ab) {
		goto aE
	}
	goto aB
aK:
	c3 = c2
	goto aL
aC:
	g0 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	c4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = g0 + c4
	m.StepsLeft = b - 1
	Fn1069(m, l0, 129, 0)
	a = m.M
	b = m.StepsLeft
	g1 = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = g1 - c4
	goto aD
r:
	if A == 0 {
		goto az
	}
	dk = 0
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = dk
	*(*int32)(unsafe.Add(a, uint32(A))) = p
	if p == dk {
		goto C
	}
	dl = p & 7
	dm = 8
	dn = A + dm
	if uint32(dm) <= uint32(p) {
		goto aM
	}
	ds = dn
aN:
	dt = dl
	bj = ds
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = 6
	du = dt - 1
	if du != 0 {
		dt = du
		bj = bj + 4
		goto aO
	}
C:
	B = A
	goto p
aF:
	m.StepsLeft = b - 1
	g3 = Fn3407(m, z, ab, L, 0)
	a = m.M
	b = m.StepsLeft
	A = g3
	goto r
aG:
	m.StepsLeft = b - 1
	g4 = Fn3408(m, z, ab, L, 0)
	a = m.M
	b = m.StepsLeft
	A = g4
	goto r
D:
	A = dj
	goto r
aH:
	m.StepsLeft = b - 1
	c7 = Fn3410(m, z, ac, c5, L)
	a = m.M
	b = m.StepsLeft
	if c7 == 0 {
		dj = L
		goto D
	}
	ad = c7
	goto aI
E:
	dj = ad
	goto D
aJ:
	g6 = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(c8+dd<<2)+84)), base.Ui32(int32(1)<<(uint(bf)%32))))
	de = *(*int32)(unsafe.Add(a, uint32(z)+12))
	g7 = 48
	g8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(de)+48))))
	g9 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(de)+48)), base.Ui32(ac)))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(bg)+136))
	if ha != 0 {
		goto F
	}
	t = *(*int32)(unsafe.Add(a, uint32(z)+12))
	df = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+48))))
	hb = *(*int32)(unsafe.Add(a, uint32(t)+60))
	dg = *(*int32)(unsafe.Add(a, uint32(t)+68))
	if dg == -1 {
		goto aP
	}
	bh = dg
aQ:
	if uint32(bh) <= uint32(df) {
		goto aR
	}
	dh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+72))))
	hc = *(*int32)(unsafe.Add(a, uint32(t)+84))
	di = *(*int32)(unsafe.Add(a, uint32(t)+92))
	if di == -1 {
		goto aS
	}
	bi = di
aT:
	if uint32(dh) < uint32(bi) {
		goto F
	}
	m.StepsLeft = b - 1
	Fn3485(m, bg, t, 29, dh, bi)
	a = m.M
	b = m.StepsLeft
F:
	goto E
aP:
	bh = hb
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn3485(m, bg, t, 5, df, bh)
	a = m.M
	b = m.StepsLeft
	goto E
aS:
	bi = hc
	goto aT
aM:
	N = dn
	do = p & 1073741816
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 25769803782
	*(*int64)(unsafe.Add(a, uint32(N))) = a6
	*(*int64)(unsafe.Add(a, uint32(N+24))) = a6
	*(*int64)(unsafe.Add(a, uint32(N+16))) = a6
	dp = 8
	*(*int64)(unsafe.Add(a, uint32(N+dp))) = a6
	dq = N + 32
	dr = do - dp
	if dr != 0 {
		N = dq
		do = dr
		goto aU
	}
	if dl == 0 {
		goto C
	}
	ds = dq
	goto aN
s:
	goto al
G:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
av:
	Y = *(*int32)(unsafe.Add(a, uint32(bm)+52))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(bm)+52)) = aA
	if Y == aA {
		y = aA
		goto a
	}
	gy = 1
	kv = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(Y))), base.Ui32(gy)))
	if kv&2147483647 != gy {
		y = aA
		goto a
	}
	kw = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if kw == 0 {
		goto t
	}
	kx = 0
	ky = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)))))
	if ky < kx {
		goto t
	}
	gz = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if gz == 0 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, gz)
	a = m.M
	b = m.StepsLeft
t:
	m.StepsLeft = b - 1
	Fn1062(m, Y)
	a = m.M
	b = m.StepsLeft
	y = aA
	goto a
H:
	br = *(*int32)(unsafe.Add(a, uint32(l4)))
	dS = br + 48
	hs = *(*int32)(unsafe.Add(a, uint32(br)+48))
	if uint32(hs) < 6 {
		goto k
	}
	dT = *(*int32)(unsafe.Add(a, uint32(br&-1048576)+32))
	ht = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dT)+8))))
	if ht == 0 {
		goto k
	}
	bs = *(*int32)(unsafe.Add(a, uint32(dT)+4))
	hu = *(*int32)(unsafe.Add(a, uint32(bs)))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+48))
	m.StepsLeft = b - 1
	m.T0[hv].(func(*base.Module, int32, int32, int32, int32))(m, c+88, bs, dS, 8505847)
	a = m.M
	b = m.StepsLeft
	bt = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if bt == 0 {
		goto k
	}
	dU = *(*int32)(unsafe.Add(a, uint32(bt)))
	if dU == 0 {
		goto k
	}
	dV = bt + 8
	if dV != 0 {
		goto aV
	}
	dW = 4
aW:
	bu = dW
	dX = dU
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3526(m, bs, bu)
	a = m.M
	b = m.StepsLeft
	dY = dX - 1
	if dY != 0 {
		bu = bu + 4
		dX = dY
		goto aX
	}
k:
	*(*int32)(unsafe.Add(a, uint32(dS))) = dR
	hw = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hx = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(hw))) = hx
	bv = *(*int32)(unsafe.Add(a, uint32(l4)))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(bv)+42)))
	if hy&32 != 0 {
		goto aY
	}
	af = bv
aZ:
	aD = 0
	d1 = l2 + 148
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d1)))
	d2 = 3
	d3 = ag & d2
	if d3 != d2 {
		goto a1
	}
	d1 = ag & -4
	goto a0
a2:
	hr = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dR = hr
	goto H
at:
	if p == 0 {
		dR = B
		goto H
	}
	dw = *(*int32)(unsafe.Add(a, uint32(l2)+92))
	bk = *(*int32)(unsafe.Add(a, uint32(bd)))
	if uint32(dw) < uint32(bk) {
		goto G
	}
	aC = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	hd = base.B2i32(aC == -1)
	dx = dw - bk
	if base.B2i32(hd == 0)&base.B2i32(uint32(dx) < uint32(aC)) != 0 {
		goto G
	}
	he = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = he
	dy = B + 8
	if dy != 0 {
		goto a3
	}
	dz = 4
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = dz
	if aC == -1 {
		goto a5
	}
	dA = aC
a6:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(l2)+96))
	if dB != 0 {
		goto a7
	}
	bl = 4
a8:
	if bl != 0 {
		goto a9
	}
	dC = 4
ba:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = dC
	kD = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = kD
	kE = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = kE
	m.StepsLeft = b - 1
	hf = Fn3076(m, l0, l1, l2, l3, c+16, c+8)
	a = m.M
	b = m.StepsLeft
	if hf != 0 {
		goto a2
	}
	hg = *(*int32)(unsafe.Add(a, uint32(c)+76))
	hh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	dD = hh
	dE = hg
	goto au
a3:
	dz = dy
	goto a4
a5:
	dA = dx
	goto a6
a7:
	bl = dB + bk<<2
	goto a8
a9:
	dC = bl
	goto ba
aw:
	dL = dK
	goto ax
aV:
	dW = dV
	goto aW
aY:
	hz = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if hz == 0 {
		goto bb
	}
	hC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+4))
	d0 = hD
bc:
	hE = *(*int32)(unsafe.Add(a, uint32(bv)+48))
	*(*int32)(unsafe.Add(a, uint32(hE)+4)) = d0
	hF = *(*int32)(unsafe.Add(a, uint32(l4)))
	af = hF
	goto aZ
bb:
	hA = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	if uint32(hA) <= uint32(l5) {
		goto s
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	bw = *(*int32)(unsafe.Add(a, uint32(hB+l5*36)+28))
	dZ = 2
	d0 = int32(uint32(bw)>>31) | int32(uint32(bw)>>29)&dZ | bw<<(uint(dZ)%32)
	goto bc
e:
	bC = *(*int32)(unsafe.Add(a, uint32(l4)))
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+40)))
	if hX&4 == 0 {
		goto u
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+48))
	if bD == 0 {
		goto s
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bC)+52))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(hZ)+20))
	h0 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if uint32(h0) <= uint32(eo) {
		goto s
	}
	ep = bD + 8
	if ep != 0 {
		goto bd
	}
	bE = 4
be:
	if bE != 0 {
		goto bf
	}
	eq = 4
bg:
	h1 = *(*int32)(unsafe.Add(a, uint32(eo<<2+eq)))
	er = *(*int32)(unsafe.Add(a, uint32(h1&-8)))
	h2 = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	h3 = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	h4 = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if h4 == 1 {
		goto bh
	}
	es = h2 + (l5-h3)<<2
bi:
	F = *(*int32)(unsafe.Add(a, uint32(es)))
	*(*int32)(unsafe.Add(a, uint32(er)+16)) = F
	if F == 0 {
		goto b
	}
	Q = *(*int32)(unsafe.Add(a, uint32(F&-1048576)))
	if Q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = er + 16
	R = Q + 128
	et = c + 72
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+273)))
	if h5 != 1 {
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(et)))
	aI = *(*int32)(unsafe.Add(a, uint32(Q)+256))
	ev = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if ev != 0 {
		goto bj
	}
bk:
	ez = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if ez != 0 {
		goto bl
	}
bm:
	ia = *(*int32)(unsafe.Add(a, uint32(R)+28))
	if ia != 0 {
		goto bn
	}
bo:
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = 0
	ic = *(*int32)(unsafe.Add(a, uint32(et)))
	*(*int32)(unsafe.Add(a, uint32(R)+28)) = ic
	id = *(*int32)(unsafe.Add(a, uint32(R)+12))
	ie = *(*int32)(unsafe.Add(a, uint32(R)+24))
	if uint32(id) < uint32(ie) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, Q, 20)
	a = m.M
	b = m.StepsLeft
b:
	cP = *(*int64)(unsafe.Add(a, uint32(F+16)))
	if cP&96 == 0 {
		goto I
	}
	eD = F + 32
	ig = *(*int32)(unsafe.Add(a, uint32(eD)))
	if ig != 0 {
		goto I
	}
	kF = int64(*(*uint32)(unsafe.Add(a, uint32(l4))))
	*(*int64)(unsafe.Add(a, uint32(eD))) = kF
u:
	eF = 0
	aJ = *(*int32)(unsafe.Add(a, uint32(l4)))
	ih = m.G0
	u = ih - 2064
	m.G0 = u
	ii = *(*int32)(unsafe.Add(a, uint32(l0+1312)+4))
	if ii == eF {
		goto bp
	}
	eG = 1
	ij = base.AtomicLoad32_8u(m, int32(25954180), int32(0))
	if ij&eG != 0 {
		goto v
	}
	ik = 25954180
	bH = 0
	il = m.G0
	S = il - 32
	m.G0 = S
	im = base.AtomicLoad32_8u(m, ik, bH)
	if im == bH {
		goto bq
	}
	eI = bH
br:
	m.G0 = S + 32
	if eI == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	is = Fn926(m, 8550499)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[34])) = is
	it = 25954180
	eJ = 0
	iu = m.G0
	v = iu - 48
	m.G0 = v
	iv = 1
	base.AtomicStore32_8(m, it, eJ, iv)
	m.StepsLeft = b - 1
	iw = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if iw == eJ {
		goto bs
	}
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399959, v+32)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.StepsLeft = b - 1
	Fn1062(m, P)
	a = m.M
	b = m.StepsLeft
	goto e
J:
	en = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if en == 0 {
		P = aH
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, en)
	a = m.M
	b = m.StepsLeft
	P = aH
	goto c
f:
	if C == 0 {
		goto bt
	}
	hR = 0
	hS = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(int32(1))))
	E = *(*int32)(unsafe.Add(a, uint32(af)+52))
	*(*int32)(unsafe.Add(a, uint32(af)+52)) = C
	if E == hR {
		goto e
	}
	em = 1
	hT = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(E))), base.Ui32(em)))
	if hT&2147483647 != em {
		goto e
	}
	hU = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if hU == 0 {
		P = E
		goto c
	}
	hV = 0
	hW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	if hW < hV {
		P = E
		goto c
	}
	aH = E
	goto J
g:
	C = ai
	goto f
bu:
	if l5 != 0 {
		goto bv
	}
	ej = ag
bw:
	ai = ej
	goto g
a1:
	switch d3 - 1 {
	case 0:
		goto bx
	case 1:
		goto by
	default:
	}
	goto bu
by:
	d5 = 0
	bx = ag & -4
	hJ = *(*int32)(unsafe.Add(a, uint32(bx)+12))
	if hJ == d5 {
		C = d5
		goto f
	}
	ah = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	d6 = -2
	d7 = l5 * -1640531527
	if uint32(d7) <= 1 {
		goto bz
	}
	aE = d7 & d6
bA:
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	aF = int32(uint32(aE) >> (uint(d8) % 32))
	by = *(*int32)(unsafe.Add(a, uint32(ah+aF<<2)))
	if by == 0 {
		ai = aD
		goto g
	}
	d9 = 32 - d8
	if ah != 0 {
		goto bB
	}
	ea = 0
bC:
	bz = ah + ea<<2
	if aE == by&-2 {
		goto bD
	}
bE:
	eb = -1
	ec = int32(int64(eb<<(uint(d9)%32)) ^ int64(eb))
	ed = ec & (aF + 1)
	ee = *(*int32)(unsafe.Add(a, uint32(ah+ed<<2)))
	if ee == 0 {
		ai = aD
		goto g
	}
	aG = ed
	bA = 2
	bB = ee
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aE == bB&-2 {
		goto bG
	}
bH:
	ef = (aG + bA) & ec
	eg = *(*int32)(unsafe.Add(a, uint32(ah+ef<<2)))
	if eg != 0 {
		aG = ef
		bA = bA + 1
		bB = eg
		goto bF
	}
	ai = aD
	goto g
bx:
	d4 = ag & -4
	hG = *(*int32)(unsafe.Add(a, uint32(d4)+4))
	if uint32(hG) <= uint32(l5) {
		C = 0
		goto f
	}
	hH = *(*int32)(unsafe.Add(a, uint32(d4)))
	hI = *(*int32)(unsafe.Add(a, uint32(hH+l5<<2)))
	C = hI
	goto f
bz:
	aE = d6
	goto bA
bB:
	ea = int32(1) << (uint(d9) % 32)
	goto bC
K:
	if uint32(ei) < 2 {
		ai = aD
		goto g
	}
	hM = *(*int32)(unsafe.Add(a, uint32(bz+eh<<3)+4))
	C = hM
	goto f
bD:
	hK = *(*int32)(unsafe.Add(a, uint32(bz+aF<<3)))
	if hK == l5 {
		eh = aF
		ei = by
		goto K
	}
	goto bE
bG:
	hL = *(*int32)(unsafe.Add(a, uint32(bz+aG<<3)))
	if hL == l5 {
		eh = aG
		ei = bB
		goto K
	}
	goto bH
bv:
	ej = 0
	goto bw
bt:
	D = *(*int32)(unsafe.Add(a, uint32(af)+52))
	ek = 0
	*(*int32)(unsafe.Add(a, uint32(af)+52)) = ek
	if D == ek {
		goto e
	}
	el = 1
	hN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(D))), base.Ui32(el)))
	if hN&2147483647 != el {
		goto e
	}
	hO = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if hO == 0 {
		P = D
		goto c
	}
	hP = 0
	hQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if hP <= hQ {
		aH = D
		goto J
	}
	P = D
	goto c
bd:
	bE = ep
	goto be
bf:
	eq = bE
	goto bg
bh:
	es = l3 + 12
	goto bi
bI:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	h6 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bF = h6
	ew = ev << 2
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(eu-h7) <= 1048575 {
		goto b
	}
	ex = 4
	ey = ew - ex
	if ey != 0 {
		bF = bF + ex
		ew = ey
		goto bJ
	}
	goto bk
bl:
	h8 = *(*int32)(unsafe.Add(a, uint32(aI)+80))
	bG = h8
	eA = ez << 2
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(bG)))
	if uint32(eu-h9) <= 1048575 {
		goto b
	}
	eB = 4
	eC = eA - eB
	if eC != 0 {
		bG = bG + eB
		eA = eC
		goto bK
	}
	goto bm
bn:
	m.StepsLeft = b - 1
	ib = Fn1535(m, R, Q+156)
	a = m.M
	b = m.StepsLeft
	if ib == 0 {
		goto bI
	}
	goto bo
I:
	if cP&64 == 0 {
		goto u
	}
	eE = F + 32
	*(*int64)(unsafe.Add(a, uint32(eE))) = 0
	*(*int64)(unsafe.Add(a, uint32(F+16))) = cP&4294967199 | -541165879264
	kG = int64(*(*uint32)(unsafe.Add(a, uint32(l4))))
	*(*int64)(unsafe.Add(a, uint32(eE))) = kG
	goto u
bL:
	iG = *(*int32)(unsafe.Add(a, uint32(aJ)+44))
	if bM != 0 {
		goto bM
	}
	eT = 0
bN:
	*(*int32)(unsafe.Add(a, uint32(aJ)+44)) = iG&-32769 | eT
	iH = int32(*(*uint8)(unsafe.Add(a, _consts[35])))
	if iH == 1 {
		goto bO
	}
bP:
	y = 1
	goto a
bQ:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = u + 2064
	goto bL
bp:
	bM = 0
	goto w
v:
	eK = *(*int32)(unsafe.Add(a, _consts[34]))
	if eK == 0 {
		bM = eG
		goto w
	}
	eL = 0
	base.MemoryFill(m, u+16, eL, int32(2048))
	iB = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	gA = *(*int64)(unsafe.Add(a, uint32(iB+24)))
	if gA&-4294967296 == -523986010112 {
		goto bQ
	}
	eM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(gA))+60))
	if eM != 0 {
		goto bR
	}
	eN = eL
bS:
	kH = *(*int64)(unsafe.Add(a, uint32(aJ)+32))
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = kH
	*(*int32)(unsafe.Add(a, uint32(u))) = eN
	iD = m.G0
	q = iD - 32
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = u
	*(*int32)(unsafe.Add(a, uint32(q)+28)) = 2048
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = 0
	eO = 16
	bL = u + eO
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bL
	m.StepsLeft = b - 1
	iE = Fn10906(m, q+eO, 8406462, u)
	a = m.M
	b = m.StepsLeft
	eP = 2047
	eQ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(eP) <= uint32(eQ) {
		goto bT
	}
	eR = eQ
bU:
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(bL+eR))) = uint8(eS)
	m.G0 = q + 32
	m.StepsLeft = b - 1
	iF = Fn1023(m, bL, eK)
	a = m.M
	b = m.StepsLeft
	bM = base.B2i32(iF != eS)
	goto w
bV:
	*(*int32)(unsafe.Add(a, uint32(S))) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399932, S)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bW:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 8505995
	m.StepsLeft = b - 1
	Fn897(m, 8399959, S+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bq:
	m.StepsLeft = b - 1
	in = Fn1044(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if in != 0 {
		goto bW
	}
	bI = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if bI&2 != 0 {
		goto bX
	}
	bK = bI
bY:
	if bK != 1 {
		goto bZ
	}
b0:
	m.StepsLeft = b - 1
	ir = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if ir != 0 {
		goto bV
	}
	eI = base.B2i32(bK != 1)
	goto br
bX:
	eH = bI
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = eH | 4
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(io)
	m.StepsLeft = b - 1
	ip = Fn1040(m, 25948500, 25948476)
	a = m.M
	b = m.StepsLeft
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	if bJ&2 != 0 {
		eH = bJ
		goto b1
	}
	bK = bJ
	goto bY
bZ:
	iq = 2
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(iq)
	goto b0
b2:
	*(*int32)(unsafe.Add(a, uint32(v))) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8408540, v)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = 8505338
	m.StepsLeft = b - 1
	Fn897(m, 8399932, v+16)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	ix = int32(*(*uint8)(unsafe.Add(a, _consts[36])))
	iy = 1
	*(*uint8)(unsafe.Add(a, _consts[36])) = uint8(iy)
	m.StepsLeft = b - 1
	iz = Fn1046(m, 25948476)
	a = m.M
	b = m.StepsLeft
	if iz != 0 {
		goto b3
	}
	if ix&4 != 0 {
		goto b4
	}
b5:
	m.G0 = v + 48
	goto v
b4:
	m.StepsLeft = b - 1
	iA = Fn1033(m, 25948500)
	a = m.M
	b = m.StepsLeft
	if iA != 0 {
		goto b2
	}
	goto b5
bR:
	iC = *(*int32)(unsafe.Add(a, uint32(eM)))
	eN = iC
	goto bS
bT:
	eR = eP
	goto bU
bM:
	eT = 32768
	goto bN
bO:
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	eU = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	gB = *(*int64)(unsafe.Add(a, uint32(eU+24)))
	if gB&-4294967296 != -523986010112 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if gx == 0 {
		y = eF
		goto a
	}
	goto bP
M:
	gx = 0
	goto L
d:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto M
x:
	gx = 1
	goto L
N:
	ct = 8481702
	fU = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if fU == 0 {
		az = ct
		goto l
	}
	gC = *(*int64)(unsafe.Add(a, uint32(fU+40)))
	if gC&-4294967296 == -523986010112 {
		az = ct
		goto l
	}
	x = base.I32_wrap_i64(gC)
	if x == 0 {
		az = ct
		goto l
	}
	fV = x + 8
	j3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(x)))
	if fW&64 != 0 {
		goto b7
	}
	cu = j3
b8:
	fX = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if fW&1024 != 0 {
		goto b9
	}
	fZ = 0
	m.StepsLeft = b - 1
	j5 = Fn5142(m, fZ, fZ, cu, fX)
	a = m.M
	b = m.StepsLeft
	f0 = j5
ca:
	X = f0 + 1
	j6 = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if uint32(j6) < uint32(X) {
		goto cb
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if a0 == 0 {
		goto O
	}
	cv = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cw = (0-cv)&7 + cv
	cx = cw + X
	j8 = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if base.B2i32(uint32(j8) < uint32(cx))|base.B2i32(uint32(cx) < uint32(cv)) != 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cx
	if cw != 0 {
		H = cw
		goto P
	}
O:
	m.StepsLeft = b - 1
	j9 = Fn2611(m, g, X)
	a = m.M
	b = m.StepsLeft
	H = j9
P:
	if H == 0 {
		goto d
	}
	ka = *(*int32)(unsafe.Add(a, uint32(x)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(x)))
	if f1&64 != 0 {
		goto cc
	}
	cy = ka
cd:
	f2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if f1&1024 != 0 {
		goto ce
	}
	m.StepsLeft = b - 1
	kc = Fn5142(m, H, X, cy, f2)
	a = m.M
	b = m.StepsLeft
	az = H
l:
	I = *(*int32)(unsafe.Add(a, uint32(aj&-1048576)+32))
	f3 = *(*int32)(unsafe.Add(a, uint32(I)+1320))
	if f3 == 0 {
		goto cf
	}
	i = f3
cg:
	f8 = i + 16
	f9 = *(*int32)(unsafe.Add(a, uint32(i)+32))
	kp = *(*int32)(unsafe.Add(a, uint32(i)+28))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	cE = 32 - ga
	cF = int32(1) << (uint(cE) % 32)
	gb = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if gb != 0 {
		goto ch
	}
	cG = 0
ci:
	if uint32(int32(uint32(cG*3)>>2)) <= uint32(f9+kp) {
		goto cj
	}
	gg = cE
	a3 = gb
	gh = ga
	gi = cF
ck:
	gj = -2
	gk = aj * -480352335
	if uint32(gk) <= 1 {
		goto cl
	}
	a4 = gk & gj
cm:
	cH = int32(uint32(a4) >> (uint(gh) % 32))
	gl = 2
	cI = a3 + cH<<(uint(gl)%32)
	cJ = *(*int32)(unsafe.Add(a, uint32(cI)))
	if uint32(cJ) < uint32(gl) {
		goto cn
	}
	gn = -1
	gp = cI
	cK = 1
	gq = cH
	gr = cJ
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = 1
	*(*int32)(unsafe.Add(a, uint32(gp))) = gr | cL
	gs = *(*int32)(unsafe.Add(a, uint32(i)+24))
	cM = (cK + gq) & int32(int64(gn<<(uint(gg)%32))^int64(gn))
	cN = gs + cM<<2
	cO = *(*int32)(unsafe.Add(a, uint32(cN)))
	if uint32(cL) < uint32(cO) {
		gp = cN
		cK = cK + cL
		gq = cM
		gr = cO
		goto co
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(f8))))
	gt = cN
	gu = cO
	a5 = gs + int32(1)<<(uint(32-ks)%32)<<2 + cM*12
cp:
	if gu == 1 {
		goto cq
	}
	gw = a4
cr:
	*(*int32)(unsafe.Add(a, uint32(gt))) = gw
	*(*int32)(unsafe.Add(a, uint32(a5)+8)) = az
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = fT
	*(*int32)(unsafe.Add(a, uint32(a5))) = aj
	ku = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ku + 1
	goto x
cs:
	fS = 0
	j1 = m.G0
	aZ = j1 - 16
	m.G0 = aZ
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = fS
	*(*int32)(unsafe.Add(a, uint32(aZ))) = fS
	m.StepsLeft = b - 1
	j2 = Fn10873(m, 8584077, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = j2
	base.Wasm_trap_unreachable()
	for {
	}
b6:
	eV = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(gB))+60))
	if eV == 0 {
		goto x
	}
	ak = *(*int32)(unsafe.Add(a, uint32(eV)))
	if ak == 0 {
		goto x
	}
	iI = *(*int32)(unsafe.Add(a, uint32(eU)))
	iJ = *(*int32)(unsafe.Add(a, uint32(iI)))
	G = *(*int32)(unsafe.Add(a, uint32(iJ)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(G)+844))
	if eW != 0 {
		b7 = eW
		goto Q
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, 156)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto ct
	}
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 0
	cQ = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = cQ
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = cQ
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cQ
	iK = *(*int32)(unsafe.Add(a, _consts[37]))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = iK
	eY = 4096
	iL = m.G0
	al = iL - 16
	m.G0 = al
	iM = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if iM != 0 {
		goto R
	}
cu:
	iP = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if iP != 0 {
		goto cv
	}
cw:
	iS = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if iS != 0 {
		goto cx
	}
cy:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = eY
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = eY
	bQ = 0
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = bQ
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = bQ
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bQ
	m.G0 = al + 16
	*(*int64)(unsafe.Add(a, uint32(e)+84)) = 68719476736
	fb = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = fb
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 25455852
	*(*uint8)(unsafe.Add(a, uint32(e)+56)) = uint8(fb)
	*(*int32)(unsafe.Add(a, uint32(e)+80)) = e + 92
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = e
	iV = m.G0
	l = iV - 1056
	m.G0 = l
	iW = m.G1
	fc = *(*int32)(unsafe.Add(a, uint32(iW+172)))
	d = e + 52
	iX = *(*int32)(unsafe.Add(a, uint32(e)+52))
	iY = *(*int32)(unsafe.Add(a, uint32(iX)))
	m.StepsLeft = b - 1
	m.T0[iY].(func(*base.Module, int32, int32, int32))(m, d, 8573341, 3)
	a = m.M
	b = m.StepsLeft
	iZ = *(*int32)(unsafe.Add(a, uint32(fc)+112))
	fd = *(*int32)(unsafe.Add(a, uint32(iZ)+332))
	if fd != 0 {
		goto cz
	}
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(l))) = 95
	m.StepsLeft = b - 1
	Fn5445(m, d, 8630976, l)
	a = m.M
	b = m.StepsLeft
cA:
	m.G0 = l + 1056
	h = *(*int32)(unsafe.Add(a, uint32(G)+844))
	*(*int32)(unsafe.Add(a, uint32(G)+844)) = e
	if h == 0 {
		b7 = e
		goto Q
	}
	fs = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if fs != 0 {
		goto cB
	}
cC:
	m.StepsLeft = b - 1
	Fn2610(m, h)
	a = m.M
	b = m.StepsLeft
	fw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	if fw != 0 {
		goto cD
	}
cE:
	fx = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 0
	if fx != 0 {
		goto cF
	}
cG:
	fy = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	if fy != 0 {
		goto cH
	}
cI:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	jF = *(*int32)(unsafe.Add(a, uint32(G)+844))
	b7 = jF
Q:
	g = b7
cJ:
	if g == 0 {
		goto d
	}
	fz = *(*int32)(unsafe.Add(a, uint32(g)+84))
	if fz != 0 {
		goto cK
	}
cL:
	m.StepsLeft = b - 1
	aR = Fn1018(m, ak)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	au = Fn1061(m, aR+1)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto d
	}
	if aR != 0 {
		goto cM
	}
cN:
	jH = 0
	*(*uint8)(unsafe.Add(a, uint32(au+aR))) = uint8(jH)
	jI = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if uint32(jI) <= 135 {
		goto cO
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aS == 0 {
		goto S
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	cg = (0-cf)&7 + cf
	ch = cg + 136
	jK = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if base.B2i32(uint32(jK) < uint32(ch))|base.B2i32(uint32(ch) < uint32(cf)) != 0 {
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(aS)+4)) = ch
	if cg != 0 {
		f = cg
		goto cP
	}
S:
	m.StepsLeft = b - 1
	jL = Fn2611(m, g, 136)
	a = m.M
	b = m.StepsLeft
	ci = jL
cQ:
	if ci == 0 {
		goto cR
	}
	f = ci
cP:
	w = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f))) = au
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w
	J = 0
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = g
	*(*uint8)(unsafe.Add(a, uint32(f)+64)) = uint8(w)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = J
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = g
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = w
	cj = 25455852
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = cj
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = cj
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = cj
	*(*int32)(unsafe.Add(a, uint32(f)+128)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = w
	*(*int64)(unsafe.Add(a, uint32(f)+104)) = J
	*(*int64)(unsafe.Add(a, uint32(f)+96)) = 27
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+132)))
	jN = jM & 252
	*(*uint8)(unsafe.Add(a, uint32(f)+132)) = uint8(jN)
	fI = *(*int32)(unsafe.Add(a, uint32(g)+84))
	jO = *(*int32)(unsafe.Add(a, uint32(g)+88))
	if fI == jO {
		goto cS
	}
	fR = fI
cT:
	cs = fR + 1
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = cs
	if cs == 0 {
		goto cs
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(g)+80))
	*(*int32)(unsafe.Add(a, uint32(j0+cs<<2-4))) = f
	fT = f
	goto N
ct:
	eX = 0
	*(*int32)(unsafe.Add(a, uint32(G)+844)) = eX
	g = eX
	goto cJ
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(e)))
	eZ = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(bN)))
	*(*int32)(unsafe.Add(a, uint32(bN))) = eZ
	e1 = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(e))) = e0
	if e1 != 0 {
		goto cU
	}
	e2 = e0
cV:
	if e2 == 0 {
		goto cW
	}
cX:
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, bN)
	a = m.M
	b = m.StepsLeft
	iO = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if iO != 0 {
		goto R
	}
	goto cu
cU:
	m.StepsLeft = b - 1
	Fn2133(m, e1)
	a = m.M
	b = m.StepsLeft
	iN = *(*int32)(unsafe.Add(a, uint32(e)))
	e2 = iN
	goto cV
cW:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	goto cX
cv:
	am = e + 8
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(am)))
	e3 = 0
	*(*int32)(unsafe.Add(a, uint32(am))) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(bO)))
	*(*int32)(unsafe.Add(a, uint32(bO))) = e3
	e5 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(am))) = e4
	if e5 != 0 {
		goto cZ
	}
	e6 = e4
c0:
	if e6 == 0 {
		goto c1
	}
c2:
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, bO)
	a = m.M
	b = m.StepsLeft
	iR = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if iR != 0 {
		goto cY
	}
	goto cw
cZ:
	m.StepsLeft = b - 1
	Fn2133(m, e5)
	a = m.M
	b = m.StepsLeft
	iQ = *(*int32)(unsafe.Add(a, uint32(am)))
	e6 = iQ
	goto c0
c1:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	goto c2
cx:
	an = e + 16
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(an)))
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(an))) = e7
	e8 = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = e7
	e9 = *(*int32)(unsafe.Add(a, uint32(an)))
	*(*int32)(unsafe.Add(a, uint32(an))) = e8
	if e9 != 0 {
		goto c4
	}
	fa = e8
c5:
	if fa == 0 {
		goto c6
	}
c7:
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = 0
	m.StepsLeft = b - 1
	Fn2133(m, bP)
	a = m.M
	b = m.StepsLeft
	iU = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if iU != 0 {
		goto c3
	}
	goto cy
c4:
	m.StepsLeft = b - 1
	Fn2133(m, e9)
	a = m.M
	b = m.StepsLeft
	iT = *(*int32)(unsafe.Add(a, uint32(an)))
	fa = iT
	goto c5
c6:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 0
	goto c7
T:
	bY = 8637599
	V = 1
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if jk != 0 {
		goto m
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(V) < uint32(bZ) {
		goto c8
	}
	fm = bZ
c9:
	jl = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if jl != 0 {
		goto da
	}
	fn = 0
db:
	if bZ != 0 {
		goto dc
	}
	o = 0
dd:
	ar = V - o
	jm = base.B2i32(V == o)
	if V == o {
		s = 0
		as = 0
		goto y
	}
	W = ar + (0-ar)&7 + 8
	aO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	jn = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	if uint32(jn) < uint32(W) {
		goto de
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP == 0 {
		goto U
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	b1 = (0-b0)&7 + b0
	b2 = b1 + W
	jp = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if base.B2i32(uint32(jp) < uint32(b2))|base.B2i32(uint32(b2) < uint32(b0)) != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = b2
	if b1 != 0 {
		s = b1
		as = W
		goto y
	}
U:
	m.StepsLeft = b - 1
	jq = Fn2611(m, aO, W)
	a = m.M
	b = m.StepsLeft
	b3 = jq
df:
	if b3 != 0 {
		s = b3
		as = W
		goto y
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if jr != 0 {
		goto m
	}
	js = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(js)
dg:
	goto cA
cz:
	m.StepsLeft = b - 1
	m.T0[fd].(func(*base.Module, int32, int32, int32, int32, int32))(m, fc, G, l+32, 1024, l+31)
	a = m.M
	b = m.StepsLeft
	bR = 0
dh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aK = l + 32 + bR
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if aL == 0 {
		goto T
	}
	fe = 255
	if base.B2i32(25 < uint32((aL&223-65)&fe))&base.B2i32(10 <= uint32((aL-48)&fe)) == 0 {
		goto di
	}
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = base.I32_extend8_s(aL)
	m.StepsLeft = b - 1
	Fn5445(m, d, 8467539, l+16)
	a = m.M
	b = m.StepsLeft
dj:
	fl = bR + 1
	if fl != 1024 {
		bR = fl
		goto dh
	}
	goto T
di:
	T = 1
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if i0 != 0 {
		goto n
	}
	bS = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(T) < uint32(bS) {
		goto dk
	}
	ff = bS
dl:
	i1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if i1 != 0 {
		goto dm
	}
	fg = 0
dn:
	if bS != 0 {
		goto do
	}
	n = 0
dp:
	ao = T - n
	i2 = base.B2i32(T == n)
	if T == n {
		r = 0
		ap = 0
		goto z
	}
	U = ao + (0-ao)&7 + 8
	aM = *(*int32)(unsafe.Add(a, uint32(d)+8))
	i3 = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	if uint32(i3) < uint32(U) {
		goto dq
	}
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if aN == 0 {
		goto V
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	bU = (0-bT)&7 + bT
	bV = bU + U
	i5 = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	if base.B2i32(uint32(i5) < uint32(bV))|base.B2i32(uint32(bV) < uint32(bT)) != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = bV
	if bU != 0 {
		r = bU
		ap = U
		goto z
	}
V:
	m.StepsLeft = b - 1
	i6 = Fn2611(m, aM, U)
	a = m.M
	b = m.StepsLeft
	bW = i6
dr:
	if bW != 0 {
		r = bW
		ap = U
		goto z
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if i7 != 0 {
		goto n
	}
	i8 = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(i8)
ds:
	goto dj
n:
	goto ds
dk:
	ff = T
	goto dl
dm:
	fg = ff
	goto dn
do:
	n = fg
	goto dp
z:
	if n != 0 {
		goto dt
	}
	fi = aK
du:
	if T == n {
		goto n
	}
	aq = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if aq == 0 {
		goto W
	}
	jc = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if r != aq+jc+8 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ap
	jd = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	*(*int32)(unsafe.Add(a, uint32(aq)+4)) = jd + ap
	je = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bX = je
dv:
	if ao != 0 {
		goto dw
	}
dx:
	jj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = jj - ao
	goto n
dq:
	m.StepsLeft = b - 1
	i4 = Fn2612(m, aM, U)
	a = m.M
	b = m.StepsLeft
	bW = i4
	goto dr
dt:
	if n != 0 {
		goto dy
	}
dz:
	jb = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = jb - n
	fi = aK + n
	goto du
dy:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+16))
	i9 = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	ja = *(*int32)(unsafe.Add(a, uint32(d)+20))
	base.MemoryCopy(m, fh+i9-ja+8, aK, n)
	goto dz
W:
	fj = 0
	*(*int32)(unsafe.Add(a, uint32(r))) = fj
	fk = ap - 8
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = fk
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fk
	jf = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if jf == fj {
		goto dA
	}
	jg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jg))) = r
dB:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	bX = r
	goto dv
dA:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = r
	goto dB
dw:
	jh = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(d)+20))
	base.MemoryCopy(m, bX+jh-ji+8, fi, ao)
	goto dx
m:
	goto dg
c8:
	fm = V
	goto c9
da:
	fn = fm
	goto db
dc:
	o = fn
	goto dd
y:
	if o != 0 {
		goto dC
	}
	fp = bY
dD:
	if V == o {
		goto m
	}
	at = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if at == 0 {
		goto X
	}
	jw = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if s != at+jw+8 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = as
	jx = *(*int32)(unsafe.Add(a, uint32(at)+4))
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = jx + as
	jy = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b4 = jy
dE:
	if ar != 0 {
		goto dF
	}
dG:
	jD = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = jD - ar
	goto m
de:
	m.StepsLeft = b - 1
	jo = Fn2612(m, aO, W)
	a = m.M
	b = m.StepsLeft
	b3 = jo
	goto df
dC:
	if o != 0 {
		goto dH
	}
dI:
	jv = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = jv - o
	fp = bY + o
	goto dD
dH:
	fo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	jt = *(*int32)(unsafe.Add(a, uint32(fo)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(d)+20))
	base.MemoryCopy(m, fo+jt-ju+8, bY, o)
	goto dI
X:
	fq = 0
	*(*int32)(unsafe.Add(a, uint32(s))) = fq
	fr = as - 8
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = fr
	jz = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if jz == fq {
		goto dJ
	}
	jA = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(jA))) = s
dK:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = s
	b4 = s
	goto dE
dJ:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = s
	goto dK
dF:
	jB = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	jC = *(*int32)(unsafe.Add(a, uint32(d)+20))
	base.MemoryCopy(m, b4+jB-jC+8, fp, ar)
	goto dG
cB:
	b5 = fs
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = *(*int32)(unsafe.Add(a, uint32(h)+80))
	b6 = *(*int32)(unsafe.Add(a, uint32(jE+b5<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = b5 - 1
	ft = *(*int32)(unsafe.Add(a, uint32(b6)+104))
	if ft != 0 {
		goto dM
	}
dN:
	fu = *(*int32)(unsafe.Add(a, uint32(b6)))
	*(*int32)(unsafe.Add(a, uint32(b6))) = 0
	if fu != 0 {
		goto dO
	}
dP:
	fv = *(*int32)(unsafe.Add(a, uint32(h)+84))
	if fv != 0 {
		b5 = fv
		goto dL
	}
	goto cC
dM:
	m.StepsLeft = b - 1
	Fn1062(m, ft)
	a = m.M
	b = m.StepsLeft
	goto dN
dO:
	m.StepsLeft = b - 1
	Fn1062(m, fu)
	a = m.M
	b = m.StepsLeft
	goto dP
cD:
	m.StepsLeft = b - 1
	Fn2133(m, fw)
	a = m.M
	b = m.StepsLeft
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn2133(m, fx)
	a = m.M
	b = m.StepsLeft
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn2133(m, fy)
	a = m.M
	b = m.StepsLeft
	goto cI
cK:
	jG = *(*int32)(unsafe.Add(a, uint32(g)+80))
	fA = fz << 2
	b8 = jG
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b8)))
	fC = *(*int32)(unsafe.Add(a, uint32(fB)))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if base.B2i32(b9 == 0)|base.B2i32(b9 != fD) != 0 {
		cd = b9
		ce = fD
		goto Y
	}
	fE = 1
	ca = fC + fE
	cb = ak + fE
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	if aQ == 0 {
		cd = aQ
		ce = cc
		goto Y
	}
	fF = 1
	if aQ == cc {
		ca = ca + fF
		cb = cb + fF
		goto dR
	}
	cd = aQ
	ce = cc
Y:
	if cd-ce == 0 {
		fT = fB
		goto N
	}
	fG = 4
	fH = fA - fG
	if fH != 0 {
		fA = fH
		b8 = b8 + fG
		goto dQ
	}
	goto cL
cM:
	base.MemoryCopy(m, au, ak, aR)
	goto cN
cR:
	m.StepsLeft = b - 1
	Fn1062(m, au)
	a = m.M
	b = m.StepsLeft
	goto d
cO:
	m.StepsLeft = b - 1
	jJ = Fn2612(m, g, 136)
	a = m.M
	b = m.StepsLeft
	ci = jJ
	goto cQ
cS:
	k = g + 76
	fJ = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if fJ != g+92 {
		goto dS
	}
	aU = *(*int32)(unsafe.Add(a, uint32(k)))
	jP = *(*int32)(unsafe.Add(a, uint32(aU)+32))
	if uint32(jP) <= 127 {
		goto dT
	}
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if aV == 0 {
		goto Z
	}
	ck = *(*int32)(unsafe.Add(a, uint32(aV)+4))
	cl = (0-ck)&7 + ck
	cm = cl + 128
	jR = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	if base.B2i32(uint32(jR) < uint32(cm))|base.B2i32(uint32(cm) < uint32(ck)) != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = cm
	if cl != 0 {
		av = cl
		goto aa
	}
Z:
	m.StepsLeft = b - 1
	jS = Fn2611(m, aU, 128)
	a = m.M
	b = m.StepsLeft
	av = jS
aa:
	fK = 0
	if av == fK {
		ay = fK
		goto o
	}
	jT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fL = jT << 2
	if fL != 0 {
		goto dU
	}
dV:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 32
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = av
	ay = 1
o:
	if ay == 0 {
		goto d
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(g)+84))
	fR = jZ
	goto cT
ab:
	co = *(*int32)(unsafe.Add(a, uint32(k)+12))
	aW = aw << 2
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	jV = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	if uint32(jV) < uint32(aW) {
		goto dW
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	if aY == 0 {
		goto ac
	}
	cp = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	cq = (0-cp)&7 + cp
	cr = cq + aW
	jX = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if base.B2i32(uint32(jX) < uint32(cr))|base.B2i32(uint32(cr) < uint32(cp)) != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+4)) = cr
	if cq != 0 {
		ax = cq
		goto ad
	}
ac:
	m.StepsLeft = b - 1
	jY = Fn2611(m, aX, aW)
	a = m.M
	b = m.StepsLeft
	ax = jY
ad:
	fO = 0
	if ax == fO {
		ay = fO
		goto o
	}
	if co == 0 {
		goto ae
	}
	if uint32(aw) < uint32(co) {
		goto dX
	}
	fP = co
dY:
	fQ = fP << 2
	if fQ == 0 {
		goto ae
	}
	base.MemoryCopy(m, ax, fJ, fQ)
ae:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = aw
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ax
	ay = 1
	goto o
dZ:
	cn = 1
	fM = 3
	fN = aT << (uint(fM) % 32)
	aw = aT<<(uint(cn)%32) | base.B2i32(uint32(fM) < uint32(cn<<(uint(0-base.I32_clz(fN-cn))%32)-fN))
	goto ab
dS:
	aT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if aT == 0 {
		aw = 1
		goto ab
	}
	if uint32(aT) <= 268435455 {
		goto dZ
	}
	ay = 0
	goto o
dT:
	m.StepsLeft = b - 1
	jQ = Fn2612(m, aU, 128)
	a = m.M
	b = m.StepsLeft
	av = jQ
	goto aa
dU:
	jU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	base.MemoryCopy(m, av, jU, fL)
	goto dV
dW:
	m.StepsLeft = b - 1
	jW = Fn2612(m, aX, aW)
	a = m.M
	b = m.StepsLeft
	ax = jW
	goto ad
dX:
	fP = aw
	goto dY
b7:
	cu = fV
	goto b8
b9:
	fY = 0
	m.StepsLeft = b - 1
	j4 = Fn5141(m, fY, fY, cu, fX)
	a = m.M
	b = m.StepsLeft
	f0 = j4
	goto ca
cb:
	m.StepsLeft = b - 1
	j7 = Fn2612(m, g, X)
	a = m.M
	b = m.StepsLeft
	H = j7
	goto P
cc:
	cy = fV
	goto cd
ce:
	m.StepsLeft = b - 1
	kb = Fn5141(m, H, X, cy, f2)
	a = m.M
	b = m.StepsLeft
	az = H
	goto l
cf:
	m.StepsLeft = b - 1
	f4 = Fn1061(m, 40)
	a = m.M
	b = m.StepsLeft
	if f4 != 0 {
		j = f4
		goto af
	}
	kd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	f5 = 0
	cz = 40
	ke = m.G1
	kf = *(*int32)(unsafe.Add(a, uint32(ke+172)))
	kg = *(*int32)(unsafe.Add(a, uint32(kf)+112))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+968))
	if kh != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3511(m, kd+832)
	a = m.M
	b = m.StepsLeft
	switch f5 {
	case 0:
		goto d0
	case 1:
		goto d1
	case 2:
		goto d2
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	a2 = *(*int32)(unsafe.Add(a, uint32(I)+1320))
	*(*int32)(unsafe.Add(a, uint32(I)+1320)) = cC
	if a2 != 0 {
		goto d3
	}
	cD = cC
d4:
	if cD == 0 {
		goto M
	}
	i = cD
	goto cg
af:
	f6 = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(f6)
	*(*int32)(unsafe.Add(a, uint32(j))) = 25457524
	cB = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cB
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = I + 1816
	f7 = *(*int32)(unsafe.Add(a, uint32(I)+1820))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f7
	*(*int32)(unsafe.Add(a, uint32(f7))) = cB
	*(*int32)(unsafe.Add(a, uint32(I)+1820)) = cB
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = f6
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 27
	*(*int32)(unsafe.Add(a, uint32(j))) = 25495968
	cC = j
	goto ag
d5:
	if cA != 0 {
		j = cA
		goto af
	}
	cC = 0
	goto ag
ah:
	goto d5
A:
	cA = 0
	goto ah
B:
	if a1 != 0 {
		cA = a1
		goto ah
	}
	if l0 == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto A
d0:
	m.StepsLeft = b - 1
	kk = Fn1061(m, cz)
	a = m.M
	b = m.StepsLeft
	a1 = kk
	goto B
d2:
	m.StepsLeft = b - 1
	kj = Fn1064(m, f5, cz)
	a = m.M
	b = m.StepsLeft
	a1 = kj
	goto B
d1:
	m.StepsLeft = b - 1
	ki = Fn1063(m, cz, 1)
	a = m.M
	b = m.StepsLeft
	a1 = ki
	goto B
d3:
	kl = *(*int32)(unsafe.Add(a, uint32(a2)))
	km = *(*int32)(unsafe.Add(a, uint32(kl)))
	m.StepsLeft = b - 1
	kn = m.T0[km].(func(*base.Module, int32) int32)(m, a2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	ko = *(*int32)(unsafe.Add(a, uint32(I)+1320))
	cD = ko
	goto d4
ch:
	cG = cF
	goto ci
cj:
	gc = 2
	if uint32(f9) < uint32(int32(uint32(cG)>>(uint(gc)%32))) {
		goto d6
	}
	gd = cF
d7:
	m.StepsLeft = b - 1
	kq = Fn3846(m, f8, gd)
	a = m.M
	b = m.StepsLeft
	if kq == 2 {
		goto d
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	gf = 32 - ge
	kr = *(*int32)(unsafe.Add(a, uint32(i)+24))
	gg = gf
	a3 = kr
	gh = ge
	gi = int32(1) << (uint(gf) % 32)
	goto ck
d6:
	gd = gc << (uint(cE) % 32)
	goto d7
cl:
	a4 = gj
	goto cm
cn:
	if a3 != 0 {
		goto d8
	}
	gm = 0
d9:
	gt = cI
	gu = cJ
	a5 = a3 + gm<<2 + cH*12
	goto cp
d8:
	gm = gi
	goto d9
cq:
	kt = *(*int32)(unsafe.Add(a, uint32(i)+32))
	gv = 1
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = kt - gv
	gw = a4 | gv
	goto cr
}
func Fn7013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gy, c, cI, cJ, as, gz, G, w, H, l, at, cK, gA, gB, gC, cL int32
	var gD, cM, cN, gE, cO, a5, gF, cP, I, cQ, gG, gH, a6, cR, cS, gI int32
	var gJ, af, ag, gK, d, au, gL, x, e, gM, cT, gN, cU, p, gO, gP int32
	var cV, cW, n, cX, T, gQ, gR, cY, gS, gT, gU, gV, B, cZ, av, gW int32
	var gX, c0, gY, gZ, g0, g1, g2, g3, g4, g5, g6, ah, c1, c2, c3, a7 int32
	var g7, c4, g8, ai, a8, g9, aj, c5, c6, c7, a9, c8, ha, hb, c9, da int32
	var hc, ba, db, aw, dc, dd, bb, bc, de, df, hd, dg, dh, di, dj, dk int32
	var bd, dl, be, bf, dm, dn, do, dp, he, dq, dr, ds, bg, dt, ak, al int32
	var bh, du, hf, hg, bi, dv, hh, hi, hj, bj, bk, dw, hk, bl, hl, bm int32
	var dx, bn, hm, bo, dy, dz, hn, ho, hp, hq, hr, hs, ht, hu, bp, hv int32
	var g, hw, hx, hy, hz, hA, hB, hC, hD, dA, dB, dC, dD, dE, dF, dG int32
	var y, z, ax, bq, hE, dH, hF, hG, hH, hI, br, U, hJ, bs, hK, dI int32
	var hL, ay, az, hM, hN, hO, hP, hQ, dJ, bt, hR, hS, aA, hT, hU, dK int32
	var hV, hW, hX, hY, hZ, dL, h0, dM, bu, bv, dN, h1, h2, dO, dP, aB int32
	var aC, bw, h3, dQ, h4, h5, h6, bx, by, dR, h7, h8, aD, bz, aE, bA int32
	var V, dS, dT, dU, h9, J, bB, ia, dV, K, dW, ib, ic, bC, dX, id int32
	var ie, aF, L, ig, aG, dY, dZ, ih, ii, ij, ik, il, C, bD, im, d0 int32
	var N, aH, in, d1, d2, bE, io, d3, d4, ip, d5, d6, bF, iq, d7, d8 int32
	var aI, bG, ir, d9, is, it, iu, ea, iv, iw, O, ix, iy, iz, iA, bH int32
	var q, r, eb, aJ, iB, bI, iC, iD, ec, am, W, ed, ee, ef, bJ, eg int32
	var eh, bK, bL, iE, ei, bM, bN, ej, ek, el, iF, aK, iG, aL, iH, iI int32
	var iJ, iK, bO, iL, iM, P, em, bP, bQ, iN, iO, en, bR, eo, bS, ep int32
	var eq, er, es, iP, et, X, eu, iQ, iR, iS, bT, iT, ev, iU, iV, iW int32
	var iX, iY, iZ, i0, i1, h, aM, Q, ew, bU, Y, ex, i2, i3, ey, bV int32
	var bW, bX, ez, i4, i5, i6, i7, i8, bY, i9, ja, jb, jc, eA, jd, eB int32
	var je, jf, eC, aN, eD, eE, jg, jh, ji, jj, jk, aO, jl, jm, jn, jo int32
	var eF, eG, jp, jq, eH, jr, eI, js, jt, eJ, an, aP, ju, bZ, jv, jw int32
	var jx, jy, jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, eK, Z int32
	var jL, jM, jN, aa, ao, jO, b0, ap, jP, b1, eL, jQ, eM, eN, jR, jS int32
	var jT, k, jU, jV, b2, jW, jX, b3, b4, b5, jY, eO, jZ, j0, eP, eQ int32
	var eR, j1, j2, eS, eT, b6, j3, b7, eU, j4, j5, eV, eW, j6, eX, j7 int32
	var eY, s, aQ, j8, j9, eZ, ka, e0, i, b8, e1, b9, ab, e2, kb, kc int32
	var e3, ca, cb, cc, e4, kd, ke, kf, kg, kh, ki, kj, kk, t, aR, kl int32
	var km, e5, kn, e6, j, cd, e7, ce, ac, e8, ko, kp, e9, cf, cg, ch int32
	var fa, kq, kr, ks, kt, ku, D, aq, ci, kv, u, kw, kx, ky, cj, kz int32
	var ck, fb, kA, kB, fc, fd, kC, fe, kD, kE, kF, kG, aS, ff, fg, kH int32
	var kI, kJ, kK, cl, kL, cm, fh, kM, kN, fi, fj, kO, fk, kP, kQ, kR int32
	var kS, aT, fl, fm, kT, kU, kV, kW, kX, kY, kZ, v, ad, k0, k1, fn int32
	var k2, fo, f, fp, ae, fq, k3, k4, fr, cn, co, cp, fs, k5, k6, k7 int32
	var k8, k9, la, ft, lb, lc, A, fu, ld, le, lf, lg, lh, cq, fv, li int32
	var lj, lk, cr, ll, lm, aU, fw, ln, ar, lo, fx, lp, E, cs, lq, fy int32
	var R, aV, lr, fz, fA, ct, ls, fB, fC, lt, fD, fE, cu, lu, fF, fG int32
	var aW, aX, fH, lv, lw, fI, lx, ly, cv, lz, cw, fJ, lA, lB, fK, fL int32
	var lC, fM, lD, lE, lF, lG, aY, fN, fO, lH, lI, lJ, lK, lL, lM, fP int32
	var lN, lO, lP, fQ, fR, lQ, lR, fS, lS, lT, lU, lV, lW, F, cx, lX int32
	var lY, fT, lZ, cy, l6, fU, S, aZ, l7, fV, fW, cz, l8, fX, fY, l9 int32
	var fZ, f0, cA, ma, f1, f2, a0, a1, f3, mb, mc, f4, md, me, f5, a2 int32
	var f6, f7, mf, mg, f8, f9, mh, mi, a3, a4, mj, ga, mk, ml, mm, gb int32
	var gc, gd, ge, cB, cC, mn, mo, mp, mq, mr, o, ms, mt int32
	var cD, gf, mu, cE, gg, gh, mv, gi, gj, gk, gl, gm, gn, mw, gp, mx int64
	var my, mz, gq, gr, gs, cF, gt, gu, cG, gv, gw, cH, gx int64
	_, _, _, _, _ = kI, kU, lc, ll, lI
	gy = m.G0
	c = gy - 80
	m.G0 = c
	cI = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cI
	cJ = 12
	as = l0 + cJ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = as
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gz
	G = c + cJ
	w = cI
	H = 0
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(l2)))
	if l&1 != 0 {
		goto aF
	}
	cN = *(*int32)(unsafe.Add(a, uint32(w)))
	gE = *(*int32)(unsafe.Add(a, uint32(cN)))
	cO = *(*int32)(unsafe.Add(a, uint32(gE)))
	if base.B2i32(uint32(cO) < 25493792)|base.B2i32(25494656 <= uint32(cO)) != 0 {
		d = l
		au = cN
		goto S
	}
	if l&6 != 0 {
		af = l
		ag = w
		goto o
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if a5 == 0 {
		af = l
		ag = w
		goto o
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(l)))
	if cP&64 != 0 {
		goto aG
	}
	I = gF
aH:
	cQ = cP & 1024
	if cQ != 0 {
		goto aI
	}
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	a6 = gH
aJ:
	if uint32((a6-48)&65535) < 10 {
		goto T
	}
	cR = a6 & 65535
	switch cR - 73 {
	case 0, 5:
		goto T
	case 1, 2, 3, 4:
		af = l
		ag = w
		goto o
	default:
	}
	if cR != 45 {
		af = l
		ag = w
		goto o
	}
T:
	if cQ != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = I + a5<<1
	m.StepsLeft = b - 1
	Fn6193(m, c+24, c+16)
	a = m.M
	b = m.StepsLeft
aL:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if gI != 0 {
		goto aM
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	af = gJ
	ag = cS
o:
	gK = *(*int32)(unsafe.Add(a, uint32(ag)))
	d = af
	au = gK
S:
	gL = *(*int32)(unsafe.Add(a, uint32(au)+4))
	x = gL & 15
	if x == 0 {
		goto h
	}
	e = *(*int32)(unsafe.Add(a, uint32(au)+16))
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if gM&64 == 0 {
		goto U
	}
	cT = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if cT == 0 {
		goto aN
	}
	p = cT
aO:
	gO = *(*int32)(unsafe.Add(a, uint32(p)))
	if d != gO {
		goto aP
	}
	cV = p
aQ:
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+4))
	if cW != 0 {
		bj = cW
		goto V
	}
h:
	br = 0
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	hJ = *(*int32)(unsafe.Add(a, uint32(U)))
	bs = *(*int32)(unsafe.Add(a, uint32(hJ)))
	hK = *(*int32)(unsafe.Add(a, uint32(bs)))
	dI = *(*int32)(unsafe.Add(a, uint32(hK)+8))
	if dI == br {
		aD = br
		bz = U
		aE = bs
		bA = H
		goto W
	}
	hL = *(*int32)(unsafe.Add(a, uint32(dI)+16))
	if hL == 0 {
		aD = br
		bz = U
		aE = bs
		bA = H
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+1152))
	*(*int32)(unsafe.Add(a, uint32(l0)+1152)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ay
	if ay != 0 {
		goto aR
	}
aS:
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	hR = *(*int32)(unsafe.Add(a, uint32(U)))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)))
	aA = *(*int32)(unsafe.Add(a, uint32(hS)+4))
	hT = *(*int32)(unsafe.Add(a, uint32(aA)+792))
	*(*int32)(unsafe.Add(a, uint32(aA)+792)) = hT + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aA
	hU = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = hU
	dK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(dK)
	hV = *(*int32)(unsafe.Add(a, uint32(U)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV)))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)))
	hY = *(*int32)(unsafe.Add(a, uint32(hX)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)+16))
	m.StepsLeft = b - 1
	dL = m.T0[hZ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, G, l2, c+16)
	a = m.M
	b = m.StepsLeft
	if dL == dK {
		goto X
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if h0&1 == 0 {
		goto X
	}
	dM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bu = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bu&1 == 0 {
		goto Y
	}
	bv = int32(uint32(bu) >> 1)
	dN = *(*int32)(unsafe.Add(a, uint32(dM)+12))
	h1 = *(*int32)(unsafe.Add(a, uint32(dN-12)))
	if uint32(h1) <= uint32(bv) {
		goto Y
	}
	gj = *(*int64)(unsafe.Add(a, uint32(dN+bv<<3)))
	gk = gj & -4294967296
	if base.B2i32(base.I32_wrap_i64(gj) != 1)&base.B2i32(gk == -506806140928) != 0 {
		goto aT
	}
	if gk != -506806140928 {
		aB = bv
		aC = 3
		goto Z
	}
Y:
	m.StepsLeft = b - 1
	Fn6985(m, c+68, dM, l0, bu)
	a = m.M
	b = m.StepsLeft
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if dO != 0 {
		goto aU
	}
	dP = H
aV:
	aB = dP
	aC = base.B2i32(dO != 0)
Z:
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bt
	if bt != 0 {
		goto aW
	}
	dQ = 0
aX:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dQ
	if bw != 0 {
		goto aY
	}
aZ:
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	h6 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(h5)+1152)) = h6
	if dL == 0 {
		goto a0
	}
	if aC != 0 {
		dT = aC
		dU = aB
		goto aa
	}
	bx = aB
	by = 0
ab:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(dR)))
	h8 = *(*int32)(unsafe.Add(a, uint32(h7)))
	aD = by
	bz = dR
	aE = h8
	bA = bx
W:
	if aD == 0 {
		goto a1
	}
a2:
	if aD != 2 {
		goto ac
	}
	dS = *(*int32)(unsafe.Add(a, uint32(aE)))
	if base.B2i32(uint32(dS) < 25494080)|base.B2i32(25494368 <= uint32(dS)) != 0 {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 603
p:
	o = 1
a:
	ms = *(*int32)(unsafe.Add(a, uint32(c)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ms))) = mt
	m.G0 = c + 80
	m.StepsLeft = b
	return o
c:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto p
t:
	mq = *(*int32)(unsafe.Add(a, uint32(c)+28))
	mr = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(mq))) = mr
	goto c
e:
	mo = *(*int32)(unsafe.Add(a, uint32(c)+28))
	mp = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mp
	o = 0
	goto a
b:
	md = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if md&1 == 0 {
		goto t
	}
	me = *(*int32)(unsafe.Add(a, uint32(c)+16))
	f5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(f5)))
	f6 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	f7 = 48
	if f6&f7 == f7 {
		goto a4
	}
	f8 = 1023
	f9 = int32(uint32(f6)>>11) & f8
	if f9 != f8 {
		cC = f9
		goto ad
	}
	mh = *(*int32)(unsafe.Add(a, uint32(a2)))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(mi+5))))
	a4 = *(*int32)(unsafe.Add(a, uint32(a2)+16))
	if a4 == 0 {
		cB = a3
		goto ae
	}
	mj = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	ga = mj&15 - 1
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(a4))))
	if mk&8 != 0 {
		goto a5
	}
	mm = *(*int32)(unsafe.Add(a, uint32(a4+ga<<2)+44))
	gb = mm
a6:
	gc = int32(uint32(gb) >> 8)
	if gc == 16777215 {
		cB = a3
		goto ae
	}
	gd = gc + 1
	if uint32(a3) < uint32(gd) {
		goto a7
	}
	ge = a3
a8:
	cB = ge
ae:
	cC = cB
ad:
	if me != cC-1 {
		goto t
	}
	m.StepsLeft = b - 1
	mn = Fn6993(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if mn != 0 {
		goto t
	}
	goto e
af:
	lY = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	fT = lY - 16
	lZ = *(*int32)(unsafe.Add(a, uint32(fT)+12))
	if D&1 != 0 {
		a1 = int32(uint32(D) >> 1)
		goto ag
	}
	if D&6 != 0 {
		goto b
	}
	cy = *(*int32)(unsafe.Add(a, uint32(D)))
	if cy&512 == 0 {
		goto b
	}
	if cy&2048 != 0 {
		a1 = int32(uint32(cy) >> 16)
		goto ag
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(D)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(D)))
	if fU&64 != 0 {
		goto a9
	}
	S = l6
ba:
	aZ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if fU&1024 != 0 {
		goto bb
	}
	l9 = int32(*(*uint16)(unsafe.Add(a, uint32(S))))
	fZ = (l9 + 208) & 255
	if uint32(aZ) < 2 {
		a0 = fZ
		goto u
	}
	f0 = fZ
	cA = S + 2
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ma = int32(*(*uint16)(unsafe.Add(a, uint32(cA))))
	f1 = f0*10 + (ma+208)&255
	f2 = cA + 2
	if uint32(f2) < uint32(S+aZ<<1) {
		f0 = f1
		cA = f2
		goto bc
	}
	a0 = f1
u:
	a1 = a0
ag:
	if uint32(a1) < uint32(lZ) {
		goto b
	}
	f3 = a1 + 1
	if f3 < 0 {
		goto bd
	}
	f4 = fT
be:
	*(*int32)(unsafe.Add(a, uint32(f4)+12)) = f3
	goto b
bf:
	lW = m.G0
	F = lW - 1056
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = 8579281
	cx = F + 32
	m.StepsLeft = b - 1
	Fn3720(m, cx, 8452071, F+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(F))) = cx
	lX = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	Fn973(m, lX, 8631474, F)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = cx
	base.Wasm_trap_unreachable()
	for {
	}
v:
	lU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	lV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lV
	goto e
bg:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto p
bi:
	lK = *(*int32)(unsafe.Add(a, uint32(V)))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(lK)+4)))
	if lL&16 != 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = as
	lM = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = lM
	fP = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = V
	lN = *(*int32)(unsafe.Add(a, uint32(V)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	lP = *(*int32)(unsafe.Add(a, uint32(lO)))
	fQ = *(*int32)(unsafe.Add(a, uint32(lP)+20))
	if fQ == 0 {
		goto ah
	}
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)+16))
	if fR == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	lQ = m.T0[fR].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, fP, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	fS = lQ
bk:
	lS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	lT = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lT
	o = fS
	goto a
ac:
	gp = *(*int64)(unsafe.Add(a, uint32(l4)))
	if gp&-4294967296 != -498216206336 {
		goto ai
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aF != base.I32_wrap_i64(gp) {
		goto ai
	}
	L = *(*int32)(unsafe.Add(a, uint32(aF)))
	ig = *(*int32)(unsafe.Add(a, uint32(L)))
	aG = *(*int32)(unsafe.Add(a, uint32(ig)))
	dY = *(*int32)(unsafe.Add(a, uint32(aG)+20))
	if dY == 0 {
		goto aj
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)+4))
	if dZ == 0 {
		goto aj
	}
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	mx = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	ii = 127
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(ii)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25358768
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = mx
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ih
	m.StepsLeft = b - 1
	ij = m.T0[dZ].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, l2, c+40, l5)
	a = m.M
	b = m.StepsLeft
	ik = *(*int32)(unsafe.Add(a, uint32(c)+28))
	il = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(ik))) = il
	o = ij
	goto a
a3:
	gl = *(*int64)(unsafe.Add(a, uint32(l4)))
	if base.B2i32(gl&-4294967296 != -498216206336)|base.B2i32(bz != base.I32_wrap_i64(gl)) != 0 {
		goto bh
	}
	J = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J&1 != 0 {
		goto bl
	}
	if J&6 != 0 {
		goto bm
	}
	bB = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if bB == 0 {
		goto ak
	}
	ia = *(*int32)(unsafe.Add(a, uint32(J)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(J)))
	if dV&64 != 0 {
		goto bn
	}
	K = ia
bo:
	dW = dV & 1024
	if dW != 0 {
		goto bp
	}
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	bC = ic
bq:
	if uint32((bC-48)&65535) < 10 {
		goto w
	}
	dX = bC & 65535
	switch dX - 73 {
	case 0, 5:
		goto w
	case 1, 2, 3, 4:
		goto ak
	default:
	}
	if dX == 45 {
		goto w
	}
ak:
	gn = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = gn
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gn
q:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if id == 0 {
		goto bg
	}
	mw = *(*int64)(unsafe.Add(a, uint32(c)+24))
	m.StepsLeft = b - 1
	ie = Fn6197(m, l0, G, mw, l3, l5)
	a = m.M
	b = m.StepsLeft
	o = ie
	goto a
aa:
	m.StepsLeft = b - 1
	h9 = Fn7014(m, l0, l2, l3, l4, G, dU, dT, l5)
	a = m.M
	b = m.StepsLeft
	o = h9
	goto a
al:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if hE&8 != 0 {
		goto br
	}
	hH = *(*int32)(unsafe.Add(a, uint32(ax+bq<<2)+44))
	m.StepsLeft = b - 1
	hI = Fn7014(m, l0, l2, l3, l4, G, hH, 1, l5)
	a = m.M
	b = m.StepsLeft
	o = hI
	goto a
d:
	ax = z
	bq = y
	goto al
am:
	y = 1
	z = dG
	goto d
an:
	y = 2
	z = dF
	goto d
ao:
	y = 3
	z = dE
	goto d
ap:
	y = 4
	z = dD
	goto d
aq:
	y = 5
	z = dC
	goto d
ar:
	y = 6
	z = dB
	goto d
bs:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	dT = 4
	dU = base.I32_wrap_i64(cE)
	goto aa
U:
	dz = 0
	hn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if hn == d {
		y = dz
		z = e
		goto d
	}
	if x == 1 {
		goto f
	}
	ho = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if ho == d {
		dG = e
		goto am
	}
	if uint32(x) < 3 {
		goto f
	}
	hp = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if hp == d {
		dF = e
		goto an
	}
	if x == 3 {
		goto f
	}
	hq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if hq == d {
		dE = e
		goto ao
	}
	if uint32(x) < 5 {
		goto f
	}
	hr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if hr == d {
		dD = e
		goto ap
	}
	if x == 5 {
		goto f
	}
	hs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if hs == d {
		dC = e
		goto aq
	}
	if uint32(x) < 7 {
		goto f
	}
	ht = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if ht == d {
		dB = e
		goto ar
	}
	if x == 7 {
		goto f
	}
	hu = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if hu == d {
		dA = e
		goto bu
	}
f:
	bp = e
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if hv&16 == 0 {
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(bp)+36))
	hw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if hw == d {
		y = dz
		z = g
		goto d
	}
	hx = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if hx == d {
		dG = g
		goto am
	}
	hy = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if hy == d {
		dF = g
		goto an
	}
	hz = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if hz == d {
		dE = g
		goto ao
	}
	hA = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if hA == d {
		dD = g
		goto ap
	}
	hB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if hB == d {
		dC = g
		goto aq
	}
	hC = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if hC == d {
		dB = g
		goto ar
	}
	hD = *(*int32)(unsafe.Add(a, uint32(g)+32))
	if hD != d {
		bp = g
		goto bv
	}
	dA = g
bu:
	y = 7
	z = dA
	goto d
as:
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= hk {
		goto bw
	}
bx:
	goto U
V:
	bk = bj & -8
	if bk == 0 {
		goto h
	}
	dw = bj & 7
	if base.B2i32(bk == e)&base.B2i32(uint32(x) <= uint32(dw)) != 0 {
		goto h
	}
	ax = bk
	bq = dw
	goto al
by:
	a8 = c + 24
	g9 = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if g9 == 0 {
		goto bz
	}
	aj = *(*int32)(unsafe.Add(a, uint32(p)+24))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	c6 = 32 - c5
	if aj != 0 {
		goto bA
	}
	c7 = 0
bB:
	a9 = aj + c7<<2
	c8 = d & 7
	if c8 != 0 {
		goto bC
	}
	hb = *(*int32)(unsafe.Add(a, uint32(d)))
	c9 = 192
	if hb&c9 == c9 {
		goto bD
	}
	da = 20
bE:
	hc = *(*int32)(unsafe.Add(a, uint32(d+da)))
	ba = hc
at:
	db = ba * -1640531527
	if uint32(db) <= 1 {
		goto bF
	}
	aw = db & -2
bG:
	dc = int32(uint32(aw) >> (uint(c5) % 32))
	dd = dc << 2
	bb = a9 + dd
	bc = dd + aj
	de = *(*int32)(unsafe.Add(a, uint32(bc)))
	if de == 0 {
		ak = bb
		al = bc
		goto r
	}
	if aw == de&-2 {
		goto bH
	}
bI:
	dg = -1
	dh = int32(int64(dg<<(uint(c6)%32)) ^ int64(dg))
	di = dh & (dc + 1)
	dj = di << 2
	dk = a9 + dj
	bd = dj + aj
	dl = *(*int32)(unsafe.Add(a, uint32(bd)))
	if dl == 0 {
		ak = dk
		al = bd
		goto r
	}
	be = 2
	bf = dk
	dm = dl
	dn = bd
	do = di
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aw == dm&-2 {
		goto bK
	}
bL:
	dq = (be + do) & dh
	dr = dq << 2
	ds = a9 + dr
	bg = dr + aj
	dt = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dt != 0 {
		be = be + 1
		bf = ds
		dm = dt
		dn = bg
		do = dq
		goto bJ
	}
	ak = ds
	al = bg
r:
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = al
	*(*int32)(unsafe.Add(a, uint32(a8))) = ak
bM:
	mv = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = mv
	gi = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(p))) = d
	bh = 0
	du = base.I32_wrap_i64(gi)
	if du == bh {
		bi = bh
		goto au
	}
	hf = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(gi)>>32)))))
	if uint32(hf) < 2 {
		bi = bh
		goto au
	}
	hg = *(*int32)(unsafe.Add(a, uint32(du)))
	bi = hg
au:
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = bi
	dv = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if dv == 0 {
		goto h
	}
	hh = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hi = *(*int32)(unsafe.Add(a, uint32(hh)))
	if uint32(hi) < 2 {
		goto h
	}
	hj = *(*int32)(unsafe.Add(a, uint32(dv)))
	bj = hj
	goto V
av:
	cX = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if cX != 0 {
		ai = cX
		goto s
	}
	T = 0
	gQ = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(gQ-16))))
	if gR&8 != 0 {
		B = T
		goto g
	}
	gg = *(*int64)(unsafe.Add(a, uint32(n+16)))
	if gg&-4294967296 == -515396075520 {
		B = T
		goto g
	}
	cY = base.I32_wrap_i64(gg)
	if cY == 0 {
		B = T
		goto g
	}
	gh = *(*int64)(unsafe.Add(a, uint32(cY+40)))
	if base.B2i32(gh&8 == 0) == 0 {
		goto bN
	}
	if gh&16 == 0 {
		B = T
		goto g
	}
	gS = *(*int32)(unsafe.Add(a, uint32(n+24)))
	if gS != 0 {
		B = T
		goto g
	}
	gT = *(*int32)(unsafe.Add(a, uint32(n+32)))
	if gT != 0 {
		B = T
		goto g
	}
	gU = *(*int32)(unsafe.Add(a, uint32(n+56)))
	if gU != 0 {
		B = 1
		goto g
	}
	gV = *(*int32)(unsafe.Add(a, uint32(n - -64)))
	B = base.B2i32(gV != 0)
g:
	cZ = B
bO:
	if cZ != 0 {
		bx = H
		by = 2
		goto ab
	}
	av = 0
	gW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW-16))))
	if gX&8 == av {
		ai = av
		goto s
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(n+16)))
	gY = *(*int32)(unsafe.Add(a, uint32(c0)))
	gZ = *(*int32)(unsafe.Add(a, uint32(gY)))
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ)))
	if g0 != 25489056 {
		ai = av
		goto s
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(n+48)))
	if g1 == 0 {
		ai = av
		goto s
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(c0+16)))
	g3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g2)+8))))
	g4 = *(*int32)(unsafe.Add(a, uint32(n+32)))
	g5 = *(*int32)(unsafe.Add(a, uint32(n)))
	g6 = *(*int32)(unsafe.Add(a, uint32(g5)))
	ah = *(*int32)(unsafe.Add(a, uint32(g6)))
	if base.B2i32(uint32(ah) < 25493792)|base.B2i32(25494656 <= uint32(ah)) != 0 {
		goto bP
	}
	c1 = 25494368
	if uint32(ah) < uint32(c1) {
		goto bQ
	}
	c2 = c1
bR:
	if uint32(ah) < 25494080 {
		goto bS
	}
	c3 = c2
bT:
	a7 = base.I32_div_s(ah-c3, int32(24))
	if base.B2i32(14 < uint32(a7))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a7)%32))&1 == 0) != 0 {
		goto bU
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(a7<<2)+uint32(_consts[39])))
	c4 = g7
bV:
	g8 = base.I32_div_u_s(g3-g4, c4)
	ai = g8
s:
	if uint64(cE) < uint64(base.I64_extend_i32_u(ai)) {
		goto bt
	}
	bx = H
	by = 2
	goto ab
aM:
	mu = *(*int64)(unsafe.Add(a, uint32(c)+24))
	n = cS
	cE = mu
	goto av
aF:
	at = int32(uint32(l) >> 1)
	cK = *(*int32)(unsafe.Add(a, uint32(w)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(cK-12)))
	if uint32(gA) <= uint32(at) {
		goto bW
	}
	cD = *(*int64)(unsafe.Add(a, uint32(cK+at<<3)))
	gB = base.B2i32(cD&-4294967296 == -506806140928)
	if gB&base.B2i32(base.I32_wrap_i64(cD) != 1) != 0 {
		goto bs
	}
	if cD&-4294967296 != -506806140928 {
		m.StepsLeft = b - 1
		gC = Fn7014(m, l0, l2, l3, l4, G, at, 3, l5)
		a = m.M
		b = m.StepsLeft
		o = gC
		goto a
	}
bW:
	cL = *(*int32)(unsafe.Add(a, uint32(w)))
	gD = *(*int32)(unsafe.Add(a, uint32(cL)))
	cM = *(*int32)(unsafe.Add(a, uint32(gD)))
	if base.B2i32(uint32(cM) < 25493792)|base.B2i32(25494656 <= uint32(cM)) != 0 {
		d = l
		au = cL
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1
	gf = base.I64_extend_i32_u(at)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gf
	n = w
	cE = gf
	goto av
aG:
	I = l + 8
	goto aH
aI:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	a6 = gG
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = I + a5
	m.StepsLeft = b - 1
	Fn6195(m, c+24, c+68)
	a = m.M
	b = m.StepsLeft
	goto aL
aN:
	m.StepsLeft = b - 1
	gN = Fn5470(m, e, l0)
	a = m.M
	b = m.StepsLeft
	if gN == 0 {
		goto as
	}
	cU = *(*int32)(unsafe.Add(a, uint32(e)+40))
	if cU == 0 {
		goto as
	}
	p = cU
	goto aO
aP:
	gP = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if gP != d {
		goto by
	}
	cV = p + 8
	goto aQ
bN:
	cZ = 1
	goto bO
bU:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	c4 = 1
	goto bV
bQ:
	c2 = 25494080
	goto bR
bS:
	c3 = 25493792
	goto bT
bz:
	*(*int64)(unsafe.Add(a, uint32(a8))) = 0
	goto bM
bA:
	c7 = int32(1) << (uint(c6) % 32)
	goto bB
bC:
	if c8 != 4 {
		ba = d * -1640531527
		goto at
	}
	ha = *(*int32)(unsafe.Add(a, uint32(d^4)+8))
	ba = ha
	goto at
bD:
	da = 28
	goto bE
bF:
	aw = -2
	goto bG
bH:
	df = *(*int32)(unsafe.Add(a, uint32(bb)))
	hd = *(*int32)(unsafe.Add(a, uint32(df&-8+df&7<<2)+4))
	if hd == d {
		ak = bb
		al = bc
		goto r
	}
	goto bI
bK:
	dp = *(*int32)(unsafe.Add(a, uint32(bf)))
	he = *(*int32)(unsafe.Add(a, uint32(dp&-8+dp&7<<2)+4))
	if he == d {
		ak = bf
		al = dn
		goto r
	}
	goto bL
bw:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	bl = l0 + 1104
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bl == hl {
		goto bX
	}
bY:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bn = l0 + 1128
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if bn == hm {
		goto bZ
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto bx
bX:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bm + 3936
	dx = *(*int32)(unsafe.Add(a, uint32(bm)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = dx
	*(*int32)(unsafe.Add(a, uint32(dx))) = bl
	*(*int32)(unsafe.Add(a, uint32(bm)+3940)) = bl
	goto bY
bZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bo + 3816
	dy = *(*int32)(unsafe.Add(a, uint32(bo)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dy
	*(*int32)(unsafe.Add(a, uint32(dy))) = bn
	*(*int32)(unsafe.Add(a, uint32(bo)+3820)) = bn
	goto b0
br:
	dH = 1
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(ax+bq<<(uint(dH)%32))+36)))
	m.StepsLeft = b - 1
	hG = Fn7014(m, l0, l2, l3, l4, G, hF, dH, l5)
	a = m.M
	b = m.StepsLeft
	o = hG
	goto a
X:
	aB = H
	aC = 0
	goto Z
aT:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(l0)+1152)) = ay
	goto ac
aR:
	az = ay
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hM = *(*int32)(unsafe.Add(a, uint32(az)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	if U == hN {
		goto b3
	}
b4:
	dJ = *(*int32)(unsafe.Add(a, uint32(az)+12))
	if dJ != 0 {
		az = dJ
		goto b2
	}
	goto aS
b3:
	hO = *(*int32)(unsafe.Add(a, uint32(az)+8))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)))
	hQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hP == hQ {
		goto b1
	}
	goto b4
aU:
	dP = h2
	goto aV
aW:
	h3 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dQ = h3
	goto aX
aY:
	h4 = *(*int32)(unsafe.Add(a, uint32(bw)+792))
	*(*int32)(unsafe.Add(a, uint32(bw)+792)) = h4 - 1
	goto aZ
a0:
	o = 0
	goto a
a1:
	V = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if V != 0 {
		goto bi
	}
	goto a2
bl:
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(int32(uint32(J) >> 1))
	goto q
bm:
	gm = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = gm
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = gm
	goto q
w:
	if dW != 0 {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = K + bB<<1
	m.StepsLeft = b - 1
	Fn6193(m, c+24, c+68)
	a = m.M
	b = m.StepsLeft
	goto q
bn:
	K = J + 8
	goto bo
bp:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	bC = ib
	goto bq
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = K + bB
	m.StepsLeft = b - 1
	Fn6195(m, c+24, c+68)
	a = m.M
	b = m.StepsLeft
	goto q
ai:
	m.StepsLeft = b - 1
	lJ = Fn7015(m, l0, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	o = lJ
	goto a
aj:
	if aG == 25358736 {
		goto b6
	}
	if base.B2i32(aG != 25454128)&base.B2i32(aG != 25454104) != 0 {
		O = L
		goto i
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if iu&1 == 0 {
		O = L
		goto i
	}
	ea = aF + 16
	my = *(*int64)(unsafe.Add(a, uint32(ea)))
	*(*int64)(unsafe.Add(a, uint32(ea))) = my&4294967291 | -541165879292
	iv = *(*int32)(unsafe.Add(a, uint32(l1)))
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	O = iw
i:
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(O)+8)))
	if ix&2 != 0 {
		goto b7
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if iy&1 != 0 {
		goto b8
	}
	m.StepsLeft = b - 1
	kZ = Fn5893(m, l0, l1, l2, 7, c+24)
	a = m.M
	b = m.StepsLeft
	if kZ == 0 {
		goto aw
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	k0 = *(*int32)(unsafe.Add(a, uint32(ad)))
	k1 = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	fn = int32(uint32(k1)>>6) & 31
	if uint32(v) < uint32(fn) {
		goto b9
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	fo = k2 + (v-fn)<<3
ca:
	cH = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(fo))) = cH
	if uint64(cH) < 18446743571198377984 {
		goto j
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cH)&-1048576)))
	if f == 0 {
		goto j
	}
	fp = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if fp != ad {
		goto x
	}
	ae = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(v) < uint32(ae) {
		goto cb
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	fr = k4 + ae
	if uint32(fr) < uint32(v) {
		goto x
	}
	cn = fr
	co = v + 1
cc:
	if uint32(v) < uint32(ae) {
		goto cd
	}
	cp = ae
ce:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = cp
	if uint32(co) < uint32(cn) {
		goto cf
	}
	fs = co
cg:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = fs - cp
j:
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	fw = *(*int32)(unsafe.Add(a, uint32(aU)))
	ln = *(*int32)(unsafe.Add(a, uint32(fw)))
	ar = *(*int32)(unsafe.Add(a, uint32(ln)))
	if ar == 25358736 {
		goto ch
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if lx&1 == 0 {
		aY = ar
		goto y
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+10)))
	if ly&1 != 0 {
		aY = ar
		goto y
	}
	gx = *(*int64)(unsafe.Add(a, uint32(aU+16)))
	if base.B2i32(gx&-4294967296 == -523986010112)|base.B2i32(gx&4294967295 == 0) != 0 {
		aY = ar
		goto y
	}
	m.StepsLeft = b - 1
	Fn1420(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cv = 65536
	lz = *(*int32)(unsafe.Add(a, uint32(l1)))
	cw = *(*int32)(unsafe.Add(a, uint32(lz)))
	fJ = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	if cv != fJ&cv {
		goto ci
	}
	fM = 1
cj:
	if fM == 0 {
		goto aw
	}
	lD = *(*int32)(unsafe.Add(a, uint32(l1)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	aY = lG
y:
	fN = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if fN == 0 {
		goto c
	}
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	if fO == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	lH = Fn7003(m, l0, fO, l1, l2, l3)
	a = m.M
	b = m.StepsLeft
	if lH != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	lI = Fn5900(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
aw:
	o = 0
	goto a
b6:
	C = *(*int32)(unsafe.Add(a, uint32(l2)))
	if C&1 != 0 {
		goto ck
	}
	if C&6 != 0 {
		O = L
		goto i
	}
	bD = *(*int32)(unsafe.Add(a, uint32(C)))
	if bD&512 == 0 {
		O = L
		goto i
	}
	if bD&2048 != 0 {
		bG = int32(uint32(bD) >> 16)
		goto ax
	}
	im = *(*int32)(unsafe.Add(a, uint32(C)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(C)))
	if d0&64 != 0 {
		goto cl
	}
	N = im
cm:
	aH = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if d0&1024 != 0 {
		goto cn
	}
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	d5 = (ip + 208) & 255
	if uint32(aH) < 2 {
		aI = d5
		goto z
	}
	d6 = d5
	bF = N + 2
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iq = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	d7 = d6*10 + (iq+208)&255
	d8 = bF + 2
	if uint32(d8) < uint32(N+aH<<1) {
		d6 = d7
		bF = d8
		goto co
	}
	aI = d7
z:
	bG = aI
ax:
	ir = *(*int32)(unsafe.Add(a, uint32(aF+12)))
	d9 = ir - 16
	is = int32(*(*uint8)(unsafe.Add(a, uint32(d9))))
	if is&2 == 0 {
		O = L
		goto i
	}
	it = *(*int32)(unsafe.Add(a, uint32(d9)+12))
	if uint32(bG) < uint32(it) {
		O = L
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = 66
	goto p
ck:
	bG = int32(uint32(C) >> 1)
	goto ax
cl:
	N = C + 8
	goto cm
cn:
	in = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	d1 = (in - 48) & 255
	if uint32(aH) < 2 {
		aI = d1
		goto z
	}
	d2 = d1
	bE = N + 1
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	d3 = d2*10 + (io-48)&255
	d4 = bE + 1
	if uint32(d4) < uint32(N+aH) {
		d2 = d3
		bE = d4
		goto cp
	}
	aI = d3
	goto z
b7:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 63
	goto p
b8:
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	mz = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 24 | 4
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	iA = 127
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(iA)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25358768
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = mz
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = iz
	bH = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bH&1 == 0 {
		goto ay
	}
	q = int32(uint32(bH) >> 1)
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	eb = *(*int32)(unsafe.Add(a, uint32(r)+12))
	aJ = eb - 16
	iB = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if uint32(q) < uint32(iB) {
		goto cq
	}
	am = q + 1
	W = 2
	ed = *(*int32)(unsafe.Add(a, uint32(r)))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	if ee&4 != 0 {
		P = W
		goto k
	}
	ef = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bJ = ef - 16
	eg = *(*int32)(unsafe.Add(a, uint32(bJ)+8))
	if uint32(am) < 1001 {
		goto A
	}
	if 268435453 < uint32(am) {
		P = W
		goto k
	}
	eh = int32(uint32(am) >> 3)
	if uint32(eh) <= 1 {
		goto A
	}
	bK = eh - 1
	if uint32(eg) < uint32(bK) {
		P = W
		goto k
	}
	bL = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(bJ))))
	if iE&128 != 0 {
		goto cr
	}
	if uint32(bL) < uint32(bK) {
		P = W
		goto k
	}
A:
	if base.B2i32(ee&16384 == 0)|eg != 0 {
		goto B
	}
	iF = *(*int32)(unsafe.Add(a, uint32(ed)))
	aK = *(*int32)(unsafe.Add(a, uint32(iF)+4))
	iG = *(*int32)(unsafe.Add(a, uint32(aK)+72))
	aL = *(*int32)(unsafe.Add(a, uint32(iG+56)))
	iH = *(*int32)(unsafe.Add(a, uint32(aL)+12))
	if iH != r {
		goto cs
	}
	bO = aK + 1140
az:
	iL = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if iL != 0 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn6407(m, l0, r)
	a = m.M
	b = m.StepsLeft
B:
	m.StepsLeft = b - 1
	iM = Fn6989(m, r, l0, am)
	a = m.M
	b = m.StepsLeft
	P = iM
k:
	switch P {
	case 0:
		goto C
	case 1:
		goto ct
	default:
	}
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(c)+40)))
	if jJ&384 == 0 {
		goto ay
	}
	jK = m.G0
	eK = 16
	Z = jK - eK
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = c + 48
	*(*int32)(unsafe.Add(a, uint32(Z)+12)) = c + 44
	jL = *(*int32)(unsafe.Add(a, uint32(l1)))
	jM = *(*int32)(unsafe.Add(a, uint32(jL&-1048576)))
	jN = m.G0
	aa = jN - eK
	m.G0 = aa
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+1314)))
	if uint32(base.B2i32(jM == 0)) < uint32(jO) {
		goto cu
	}
	m.StepsLeft = b - 1
	jT = Fn3396(m, l0, 31)
	a = m.M
	b = m.StepsLeft
	k = jT
D:
	if k != 0 {
		goto cv
	}
cw:
	m.G0 = aa + 16
	m.G0 = Z + 16
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0 + 40
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = k
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = jY
	if k == 0 {
		goto v
	}
	eO = *(*int32)(unsafe.Add(a, uint32(k)))
	if eO != 0 {
		goto cx
	}
	eQ = 0
cy:
	eR = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if eR != 0 {
		goto cz
	}
	eT = 0
cA:
	if eT|eQ == 1 {
		goto cB
	}
cC:
	m.StepsLeft = b - 1
	j7 = Fn5893(m, l0, l1, l2, 7, c+16)
	a = m.M
	b = m.StepsLeft
	if j7 == 0 {
		goto v
	}
	eY = *(*int32)(unsafe.Add(a, uint32(c)+76))
	s = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	j8 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+4))
	eZ = int32(uint32(j9)>>6) & 31
	if uint32(s) < uint32(eZ) {
		goto cD
	}
	ka = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	e0 = ka + (s-eZ)<<3
cE:
	*(*int64)(unsafe.Add(a, uint32(e0))) = base.I64_extend_i32_u(eY) | -502511173632
	i = *(*int32)(unsafe.Add(a, uint32(eY&-1048576)))
	if i != 0 {
		goto cF
	}
cG:
	ki = *(*int32)(unsafe.Add(a, uint32(c)+68))
	kj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kj
E:
	D = *(*int32)(unsafe.Add(a, uint32(l2)))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ci = *(*int32)(unsafe.Add(a, uint32(aq)))
	kv = *(*int32)(unsafe.Add(a, uint32(ci)))
	u = *(*int32)(unsafe.Add(a, uint32(kv)))
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if kw&80 != 0 {
		goto cH
	}
	if u == 25358736 {
		goto af
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if kJ&1 == 0 {
		aT = u
		goto F
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+10)))
	if kK&1 != 0 {
		aT = u
		goto F
	}
	gw = *(*int64)(unsafe.Add(a, uint32(aq+16)))
	if base.B2i32(gw&-4294967296 == -523986010112)|base.B2i32(gw&4294967295 == 0) != 0 {
		aT = u
		goto F
	}
	m.StepsLeft = b - 1
	Fn1420(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cl = 65536
	kL = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(kL)))
	fh = *(*int32)(unsafe.Add(a, uint32(cm)+8))
	if cl != fh&cl {
		goto cI
	}
	fk = 1
cJ:
	if fk == 0 {
		goto e
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l1)))
	kQ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kR = *(*int32)(unsafe.Add(a, uint32(kQ)))
	kS = *(*int32)(unsafe.Add(a, uint32(kR)))
	aT = kS
F:
	fl = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if fl == 0 {
		goto b
	}
	fm = *(*int32)(unsafe.Add(a, uint32(fl)))
	if fm == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	kT = Fn7003(m, l0, fm, l1, l2, 8637704)
	a = m.M
	b = m.StepsLeft
	if kT != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	kU = Fn5900(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	goto e
l:
	kX = *(*int32)(unsafe.Add(a, uint32(c)+28))
	kY = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(kX))) = kY
	goto c
cK:
	kV = *(*int32)(unsafe.Add(a, uint32(c)+68))
	kW = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kW
	goto l
ay:
	m.StepsLeft = b - 1
	kk = Fn5893(m, l0, l1, l2, 7, c+16)
	a = m.M
	b = m.StepsLeft
	if kk == 0 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aR = *(*int32)(unsafe.Add(a, uint32(l1)))
	kl = *(*int32)(unsafe.Add(a, uint32(aR)))
	km = *(*int32)(unsafe.Add(a, uint32(kl)+4))
	e5 = int32(uint32(km)>>6) & 31
	if uint32(t) < uint32(e5) {
		goto cL
	}
	kn = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	e6 = kn + (t-e5)<<3
cM:
	cG = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(e6))) = cG
	if uint64(cG) < 18446743571198377984 {
		goto E
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cG)&-1048576)))
	if j == 0 {
		goto E
	}
	cd = 1
	e7 = *(*int32)(unsafe.Add(a, uint32(j)+188))
	ce = aR | 0
	if e7 != ce {
		goto G
	}
	ac = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(t) < uint32(ac) {
		goto cN
	}
	kp = *(*int32)(unsafe.Add(a, uint32(j)+196))
	e9 = kp + ac
	if uint32(e9) < uint32(t) {
		goto G
	}
	cf = t + cd
	cg = e9
cO:
	if uint32(t) < uint32(ac) {
		goto cP
	}
	ch = ac
cQ:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = ch
	if uint32(cf) < uint32(cg) {
		goto cR
	}
	fa = cf
cS:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = fa - ch
cT:
	goto E
C:
	jH = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(jH))) = jI
	o = 0
	goto a
H:
	er = *(*int32)(unsafe.Add(a, uint32(l1)))
	es = *(*int32)(unsafe.Add(a, uint32(er)+12))
	iP = *(*int32)(unsafe.Add(a, uint32(es-16)))
	et = es + q<<3
	gs = *(*int64)(unsafe.Add(a, uint32(et)))
	if uint64(gs) < 18446743571198377984 {
		goto m
	}
	X = base.I32_wrap_i64(gs)
	eu = X & -1048576
	iQ = *(*int32)(unsafe.Add(a, uint32(eu)))
	if iQ != 0 {
		goto m
	}
	iR = *(*int32)(unsafe.Add(a, uint32(eu)+32))
	iS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(iR)+8))))
	if iS == 0 {
		goto m
	}
	bT = X & -1048576
	iT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bT|int32(uint32(X)>>6)&16380-192)))))
	if int32(uint32(iT)>>(uint(int32(uint32(X)>>3))%32))&1 != 0 {
		goto m
	}
	ev = *(*int32)(unsafe.Add(a, uint32(bT)+32))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+16)))
	if iU == 1 {
		goto cU
	}
cV:
	iZ = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(X&-4096)+4)))
	i1 = *(*int32)(unsafe.Add(a, uint32(i0<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, iZ, X, i1)
	a = m.M
	b = m.StepsLeft
m:
	cF = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(et))) = cF
	if uint64(cF) < 18446743571198377984 {
		goto I
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cF)&-1048576)))
	if h == 0 {
		goto I
	}
	aM = 1
	Q = int32(uint32(iP)>>21) + q
	ew = *(*int32)(unsafe.Add(a, uint32(h)+188))
	bU = er | aM
	if ew != bU {
		goto J
	}
	Y = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(Q) < uint32(Y) {
		goto cW
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	ey = i3 + Y
	if uint32(ey) < uint32(Q) {
		goto J
	}
	bV = Q + aM
	bW = ey
cX:
	if uint32(Q) < uint32(Y) {
		goto cY
	}
	bX = Y
cZ:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = bX
	if uint32(bV) < uint32(bW) {
		goto c0
	}
	ez = bV
c1:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = ez - bX
I:
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	i9 = *(*int32)(unsafe.Add(a, uint32(bY)))
	ja = *(*int32)(unsafe.Add(a, uint32(i9)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	if jb == 25358736 {
		goto c2
	}
	aN = 1
	eD = *(*int32)(unsafe.Add(a, uint32(l1)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)))
	jg = *(*int32)(unsafe.Add(a, uint32(eE)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(jh)+4)))
	if ji&aN == 0 {
		aO = aN
		goto K
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+10)))
	if jj&1 != 0 {
		aO = aN
		goto K
	}
	gt = *(*int64)(unsafe.Add(a, uint32(eD+16)))
	if base.B2i32(gt&-4294967296 == -523986010112)|base.B2i32(gt&4294967295 == 0) != 0 {
		aO = aN
		goto K
	}
	m.StepsLeft = b - 1
	Fn1420(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	jk = Fn5902(m, l0, l1, 65536)
	a = m.M
	b = m.StepsLeft
	aO = jk
K:
	if aO == 0 {
		goto C
	}
	jl = *(*int32)(unsafe.Add(a, uint32(l1)))
	jm = *(*int32)(unsafe.Add(a, uint32(jl)))
	jn = *(*int32)(unsafe.Add(a, uint32(jm)))
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	eF = *(*int32)(unsafe.Add(a, uint32(jo)+8))
	if eF == 0 {
		goto l
	}
	eG = *(*int32)(unsafe.Add(a, uint32(eF)))
	if eG == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bH
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0 + 48
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = jp
	m.StepsLeft = b - 1
	jq = Fn7003(m, l0, eG, l1, c+76, c+56)
	a = m.M
	b = m.StepsLeft
	if jq != 0 {
		goto cK
	}
	eH = *(*int32)(unsafe.Add(a, uint32(l1)))
	jr = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	eI = jr - 16
	js = *(*int32)(unsafe.Add(a, uint32(eI)))
	*(*int32)(unsafe.Add(a, uint32(eI))) = js | 128
	jt = *(*int32)(unsafe.Add(a, uint32(eH)+12))
	eJ = jt + q<<3
	gu = *(*int64)(unsafe.Add(a, uint32(eJ)))
	if uint64(gu) < 18446743571198377984 {
		goto n
	}
	an = base.I32_wrap_i64(gu)
	aP = an & -1048576
	ju = *(*int32)(unsafe.Add(a, uint32(aP)))
	if ju != 0 {
		goto n
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	jv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bZ)+8))))
	if jv == 0 {
		goto n
	}
	jw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP+int32(uint32(an)>>6)&16380-192)))))
	if int32(uint32(jw)>>(uint(int32(uint32(an)>>3))%32))&1 != 0 {
		goto n
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+16)))
	if jx == 1 {
		goto c3
	}
c4:
	jC = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(an&-4096)+4)))
	jE = *(*int32)(unsafe.Add(a, uint32(jD<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, jC, an, jE)
	a = m.M
	b = m.StepsLeft
n:
	*(*int64)(unsafe.Add(a, uint32(eJ))) = -506806140927
	jF = *(*int32)(unsafe.Add(a, uint32(c)+68))
	jG = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(jF))) = jG
	goto C
aA:
	bS = eo
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(bS))) = -506806140927
	ep = bS + 8
	eq = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if ep != eq+bR<<3 {
		bS = ep
		goto c5
	}
	*(*int32)(unsafe.Add(a, uint32(eq-12))) = bR
	goto H
cq:
	bI = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	if uint32(q) < uint32(bI) {
		goto H
	}
	if uint32(bI) < uint32(q) {
		goto c6
	}
	ec = eb
c7:
	bR = q + 1
	eo = ec + bI<<3
	goto aA
c6:
	iC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = iC | 128
	iD = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ec = iD
	goto c7
ct:
	em = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bP = em - 16
	bQ = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	if uint32(q) < uint32(bQ) {
		goto H
	}
	if uint32(bQ) < uint32(q) {
		goto c8
	}
	en = em
c9:
	bR = am
	eo = en + bQ<<3
	goto aA
da:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
cr:
	if bL == 0 {
		P = W
		goto k
	}
	ei = bL
	bM = ef
	bN = bK
db:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gq = *(*int64)(unsafe.Add(a, uint32(bM)))
	gr = gq & -4294967296
	if base.B2i32(base.I32_wrap_i64(gq) != 1)&base.B2i32(gr == -506806140928) != 0 {
		goto da
	}
	if gr != -506806140928 {
		goto dc
	}
	ek = bN
dd:
	el = ei - 1
	if el != 0 {
		ei = el
		bM = bM + 8
		bN = ek
		goto db
	}
	P = W
	goto k
dc:
	ej = bN - 1
	if ej == 0 {
		goto A
	}
	ek = ej
	goto dd
de:
	bO = aK + 1148
	goto az
cs:
	iI = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	if iI != 0 {
		goto df
	}
dg:
	iK = *(*int32)(unsafe.Add(a, uint32(aL)+84))
	if r != iK {
		goto B
	}
	bO = aK + 1156
	goto az
df:
	iJ = *(*int32)(unsafe.Add(a, uint32(aL)+36))
	if r == iJ {
		goto de
	}
	goto dg
c8:
	iN = *(*int32)(unsafe.Add(a, uint32(bP)))
	*(*int32)(unsafe.Add(a, uint32(bP))) = iN | 128
	iO = *(*int32)(unsafe.Add(a, uint32(r)+12))
	en = iO
	goto c9
cU:
	iV = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+68))
	iX = m.G1
	iY = *(*int32)(unsafe.Add(a, uint32(iX+172)))
	if iW != iY {
		goto m
	}
	goto cV
J:
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if i4 != 1 {
		goto L
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(bU&-1048576)))
	if i5 != 0 {
		goto L
	}
	if ew != 0 {
		goto dh
	}
di:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = aM
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = Q
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = bU
	i7 = *(*int32)(unsafe.Add(a, uint32(h)+172))
	i8 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(i7) < uint32(i8) {
		goto L
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
L:
	goto I
cW:
	ex = Q + aM
	if uint32(ex) < uint32(Y) {
		goto J
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bV = ex
	bW = i2 + Y
	goto cX
cY:
	bX = Q
	goto cZ
c0:
	ez = bW
	goto c1
dj:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dh:
	m.StepsLeft = b - 1
	i6 = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if i6 == 0 {
		goto dj
	}
	goto di
c2:
	jc = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	eA = jc - 16
	jd = *(*int32)(unsafe.Add(a, uint32(eA)+12))
	if uint32(q) < uint32(jd) {
		goto l
	}
	eB = q + 1
	if eB < 0 {
		goto dk
	}
	eC = eA
dl:
	*(*int32)(unsafe.Add(a, uint32(eC)+12)) = eB
	goto l
dk:
	je = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn6676(m, je+24248, l0)
	a = m.M
	b = m.StepsLeft
	jf = *(*int32)(unsafe.Add(a, uint32(bY)+12))
	eC = jf - 16
	goto dl
c3:
	jy = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+68))
	jA = m.G1
	jB = *(*int32)(unsafe.Add(a, uint32(jA+172)))
	if jz != jB {
		goto n
	}
	goto c4
cu:
	b0 = ao + 1472
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	jP = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	b1 = *(*int32)(unsafe.Add(a, uint32(ap)))
	eL = b1 + 24
	if !(uint32(eL) <= uint32(jP)) {
		m.StepsLeft = b - 1
		jS = Fn3395(m, l0, 3, 31, 16, b0)
		a = m.M
		b = m.StepsLeft
		k = jS
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(ap))) = eL
	*(*int32)(unsafe.Add(a, uint32(b1))) = b0 | 3
	jQ = *(*int32)(unsafe.Add(a, uint32(ao)+1488))
	eM = jQ + 1
	*(*int32)(unsafe.Add(a, uint32(ao)+1488)) = eM
	eN = b1 + 8
	if eM != 200 {
		k = eN
		goto D
	}
	jR = *(*int32)(unsafe.Add(a, uint32(ap)+156))
	*(*int32)(unsafe.Add(a, uint32(ao)+1480)) = jR
	*(*int32)(unsafe.Add(a, uint32(ap)+156)) = b0
	k = eN
	goto D
cv:
	jU = *(*int32)(unsafe.Add(a, uint32(Z+8)))
	jV = *(*int32)(unsafe.Add(a, uint32(Z+12)))
	b2 = *(*int32)(unsafe.Add(a, uint32(jV)))
	jW = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(k))), uint32(b2))
	if b2 == jW {
		goto M
	}
	jX = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if jX != 0 {
		goto M
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2&-1048576)))
	if b3 == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = k
	m.StepsLeft = b - 1
	Fn1422(m, b3, b3+128, aa+12, 20)
	a = m.M
	b = m.StepsLeft
M:
	b4 = *(*int32)(unsafe.Add(a, uint32(jU)))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = b4
	if b4 == 0 {
		goto aB
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4&-1048576)))
	if b5 == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = k + 4
	m.StepsLeft = b - 1
	Fn1422(m, b5, b5+128, aa+8, 20)
	a = m.M
	b = m.StepsLeft
aB:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	goto cw
cx:
	jZ = *(*int32)(unsafe.Add(a, uint32(eO)))
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	eP = *(*int32)(unsafe.Add(a, uint32(j0)))
	eQ = base.B2i32(eP != 25515568) & base.B2i32(eP != 25515592)
	goto cy
cz:
	j1 = *(*int32)(unsafe.Add(a, uint32(eR)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	eS = *(*int32)(unsafe.Add(a, uint32(j2)))
	eT = base.B2i32(eS != 25515568) & base.B2i32(eS != 25515592)
	goto cA
cB:
	b6 = 131072
	j3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b7 = *(*int32)(unsafe.Add(a, uint32(j3)))
	eU = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	if b6 != eU&b6 {
		goto dm
	}
	eX = 1
dn:
	if eX == 0 {
		goto v
	}
	goto cC
dm:
	j4 = *(*int32)(unsafe.Add(a, uint32(b7)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+8))
	eV = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	eW = 31
	m.StepsLeft = b - 1
	j6 = Fn5878(m, l0, l1, b6|eU, j5, int32(uint32(eV)>>6)&(eV<<27>>(uint(eW)%32))&eW)
	a = m.M
	b = m.StepsLeft
	eX = j6
	goto dn
cD:
	e0 = aQ + s<<3 + 16
	goto cE
cF:
	b8 = 1
	e1 = *(*int32)(unsafe.Add(a, uint32(i)+188))
	b9 = aQ | 0
	if e1 != b9 {
		goto N
	}
	ab = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if uint32(s) < uint32(ab) {
		goto do
	}
	kc = *(*int32)(unsafe.Add(a, uint32(i)+196))
	e3 = kc + ab
	if uint32(e3) < uint32(s) {
		goto N
	}
	ca = s + b8
	cb = e3
dp:
	if uint32(s) < uint32(ab) {
		goto dq
	}
	cc = ab
dr:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = cc
	if uint32(ca) < uint32(cb) {
		goto ds
	}
	e4 = ca
dt:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = e4 - cc
du:
	goto cG
N:
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if kd != 1 {
		goto O
	}
	ke = *(*int32)(unsafe.Add(a, uint32(b9&-1048576)))
	if ke != 0 {
		goto O
	}
	if e1 != 0 {
		goto dv
	}
dw:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = b8
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = s
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = b9
	kg = *(*int32)(unsafe.Add(a, uint32(i)+172))
	kh = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(kg) < uint32(kh) {
		goto O
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
O:
	goto du
do:
	e2 = s + b8
	if uint32(e2) < uint32(ab) {
		goto N
	}
	kb = *(*int32)(unsafe.Add(a, uint32(i)+196))
	ca = e2
	cb = kb + ab
	goto dp
dq:
	cc = s
	goto dr
ds:
	e4 = cb
	goto dt
dx:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	m.StepsLeft = b - 1
	kf = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if kf == 0 {
		goto dx
	}
	goto dw
cL:
	e6 = aR + t<<3 + 16
	goto cM
G:
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if kq != 1 {
		goto P
	}
	kr = *(*int32)(unsafe.Add(a, uint32(ce&-1048576)))
	if kr != 0 {
		goto P
	}
	if e7 != 0 {
		goto dy
	}
dz:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = cd
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = ce
	kt = *(*int32)(unsafe.Add(a, uint32(j)+172))
	ku = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(kt) < uint32(ku) {
		goto P
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
P:
	goto cT
cN:
	e8 = t + cd
	if uint32(e8) < uint32(ac) {
		goto G
	}
	ko = *(*int32)(unsafe.Add(a, uint32(j)+196))
	cf = e8
	cg = ko + ac
	goto cO
cP:
	ch = t
	goto cQ
cR:
	fa = cg
	goto cS
dA:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dy:
	m.StepsLeft = b - 1
	ks = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if ks == 0 {
		goto dA
	}
	goto dz
cH:
	if u == 25358736 {
		goto af
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if kx&1 == 0 {
		aS = u
		goto Q
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+10)))
	if ky&1 != 0 {
		aS = u
		goto Q
	}
	gv = *(*int64)(unsafe.Add(a, uint32(aq+16)))
	if base.B2i32(gv&-4294967296 == -523986010112)|base.B2i32(gv&4294967295 == 0) != 0 {
		aS = u
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1420(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cj = 65536
	kz = *(*int32)(unsafe.Add(a, uint32(l1)))
	ck = *(*int32)(unsafe.Add(a, uint32(kz)))
	fb = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if cj != fb&cj {
		goto dB
	}
	fe = 1
dC:
	if fe == 0 {
		goto e
	}
	kD = *(*int32)(unsafe.Add(a, uint32(l1)))
	kE = *(*int32)(unsafe.Add(a, uint32(kD)))
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)))
	aS = kG
Q:
	ff = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if ff == 0 {
		goto b
	}
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if fg == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	kH = Fn7003(m, l0, fg, l1, l2, c+56)
	a = m.M
	b = m.StepsLeft
	if kH != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	kI = Fn5900(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	goto e
dB:
	kA = *(*int32)(unsafe.Add(a, uint32(ck)))
	kB = *(*int32)(unsafe.Add(a, uint32(kA)+8))
	fc = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	fd = 31
	m.StepsLeft = b - 1
	kC = Fn5878(m, l0, l1, cj|fb, kB, int32(uint32(fc)>>6)&(fc<<27>>(uint(fd)%32))&fd)
	a = m.M
	b = m.StepsLeft
	fe = kC
	goto dC
cI:
	kM = *(*int32)(unsafe.Add(a, uint32(cm)))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+8))
	fi = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	fj = 31
	m.StepsLeft = b - 1
	kO = Fn5878(m, l0, l1, cl|fh, kN, int32(uint32(fi)>>6)&(fi<<27>>(uint(fj)%32))&fj)
	a = m.M
	b = m.StepsLeft
	fk = kO
	goto cJ
b9:
	fo = ad + v<<3 + 16
	goto ca
x:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if k5 != 1 {
		goto j
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(ad&-1048576)))
	if k6 != 0 {
		goto j
	}
	if fp != 0 {
		goto dD
	}
dE:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = ad
	k8 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	k9 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(k8) < uint32(k9) {
		goto j
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(f)+272)))
	if la == 0 {
		goto dF
	}
dG:
	A = *(*int32)(unsafe.Add(a, uint32(f)+256))
	fu = *(*int32)(unsafe.Add(a, uint32(A)+144))
	ld = *(*int32)(unsafe.Add(a, uint32(fu)))
	le = *(*int32)(unsafe.Add(a, uint32(ld)+968))
	if le == 3 {
		goto aC
	}
	lf = *(*int32)(unsafe.Add(a, uint32(A)+204))
	if lf != 99 {
		goto aC
	}
	lg = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(A)+208)) = lg
	lh = *(*int32)(unsafe.Add(a, uint32(A)+20))
	cq = lh - 1
	fv = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if uint32(fv) <= uint32(cq) {
		goto dH
	}
	li = *(*int32)(unsafe.Add(a, uint32(A)+8))
	lj = *(*int32)(unsafe.Add(a, uint32(li+cq<<2)))
	*(*int32)(unsafe.Add(a, uint32(A)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(A))) = lj - -1048576
	lk = *(*int32)(unsafe.Add(a, uint32(fu)))
	cr = *(*int32)(unsafe.Add(a, uint32(lk)+68))
	ll = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cr)+1260)), base.Ui32(int32(1))))
	lm = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cr)+1276)), uint32(lm))
	m.StepsLeft = b - 1
	Fn7353(m, cr)
	a = m.M
	b = m.StepsLeft
aC:
	goto j
cb:
	fq = v + 1
	if uint32(fq) < uint32(ae) {
		goto x
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	cn = k3 + ae
	co = fq
	goto cc
cd:
	cp = v
	goto ce
cf:
	fs = cn
	goto cg
dD:
	m.StepsLeft = b - 1
	k7 = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if k7 == 0 {
		goto bf
	}
	goto dE
dF:
	ft = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+272)) = uint8(ft)
	lb = *(*int32)(unsafe.Add(a, uint32(f)+252))
	lc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(lb)+2284)), base.Ui32(ft)))
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn10874(m, cq, fv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	lo = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	fx = lo - 16
	lp = *(*int32)(unsafe.Add(a, uint32(fx)+12))
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	if E&1 != 0 {
		goto dI
	}
	if E&6 != 0 {
		goto c
	}
	cs = *(*int32)(unsafe.Add(a, uint32(E)))
	if cs&512 == 0 {
		goto c
	}
	if cs&2048 != 0 {
		aX = int32(uint32(cs) >> 16)
		goto aD
	}
	lq = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fy = *(*int32)(unsafe.Add(a, uint32(E)))
	if fy&64 != 0 {
		goto dJ
	}
	R = lq
dK:
	aV = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if fy&1024 != 0 {
		goto dL
	}
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	fD = (lt + 208) & 255
	if uint32(aV) < 2 {
		aW = fD
		goto R
	}
	fE = fD
	cu = R + 2
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(cu))))
	fF = fE*10 + (lu+208)&255
	fG = cu + 2
	if uint32(fG) < uint32(R+aV<<1) {
		fE = fF
		cu = fG
		goto dM
	}
	aW = fF
R:
	aX = aW
aD:
	if uint32(aX) < uint32(lp) {
		goto c
	}
	fH = aX + 1
	if fH < 0 {
		goto dN
	}
	fI = fx
dO:
	*(*int32)(unsafe.Add(a, uint32(fI)+12)) = fH
	goto c
dI:
	aX = int32(uint32(E) >> 1)
	goto aD
dJ:
	R = E + 8
	goto dK
dL:
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	fz = (lr - 48) & 255
	if uint32(aV) < 2 {
		aW = fz
		goto R
	}
	fA = fz
	ct = R + 1
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	fB = fA*10 + (ls-48)&255
	fC = ct + 1
	if uint32(fC) < uint32(R+aV) {
		fA = fB
		ct = fC
		goto dP
	}
	aW = fB
	goto R
dN:
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn6676(m, lv+24248, l0)
	a = m.M
	b = m.StepsLeft
	lw = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	fI = lw - 16
	goto dO
ci:
	lA = *(*int32)(unsafe.Add(a, uint32(cw)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	fL = 31
	m.StepsLeft = b - 1
	lC = Fn5878(m, l0, l1, cv|fJ, lB, int32(uint32(fK)>>6)&(fK<<27>>(uint(fL)%32))&fL)
	a = m.M
	b = m.StepsLeft
	fM = lC
	goto cj
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	w = V
	H = bA
	goto aE
ah:
	m.StepsLeft = b - 1
	lR = Fn7013(m, l0, fP, l2, l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	fS = lR
	goto bk
a9:
	S = D + 8
	goto ba
bb:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	fV = (l7 - 48) & 255
	if uint32(aZ) < 2 {
		a0 = fV
		goto u
	}
	fW = fV
	cz = S + 1
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(cz))))
	fX = fW*10 + (l8-48)&255
	fY = cz + 1
	if uint32(fY) < uint32(S+aZ) {
		fW = fX
		cz = fY
		goto dQ
	}
	a0 = fX
	goto u
bd:
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn6676(m, mb+24248, l0)
	a = m.M
	b = m.StepsLeft
	mc = *(*int32)(unsafe.Add(a, uint32(aq+12)))
	f4 = mc - 16
	goto be
a4:
	mf = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	mg = *(*int32)(unsafe.Add(a, uint32(mf-12)))
	cC = mg
	goto ad
a5:
	ml = int32(*(*uint16)(unsafe.Add(a, uint32(a4+ga<<1)+36)))
	gb = ml
	goto a6
a7:
	ge = gd
	goto a8
}
func Fn7064(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var t, dT, c, dU, ar, dV, bh, o, dW, dX, as, bi, at, dY, z, au int32
	var bj, bk, dZ, av, d0, bl, S, d1, A, bm, T, aw, ax, bn, d2, bo int32
	var bp, U, bq, br, V, d3, bs, d4, d5, W, bt, bu, d6, bv, d7, ay int32
	var d8, bw, X, d9, B, ea, H, Y, bx, y, C, I, by, az, bz, bA int32
	var bB, bC, aA, bD, bE, Z, J, bF, aa, bG, bH, ab, eb, bI, ec, ed int32
	var ac, bJ, bK, ee, bL, bM, bN, ef, u, aB, eg, eh, bO, ei, i, ej int32
	var ek, bP, bQ, el, K, em, en, eo, ep, eq, er, es, aC, et, eu, bR int32
	var ev, bS, aD, bT, f, ew, ex, ey, e, ez, eA, bU, L, bV, bW, aE int32
	var bX, eB, g, N, bY, eC, eD, eE, bZ, b0, eF, eG, aF, b1, b2, b3 int32
	var b4, b5, b6, eH, D, p, b7, b8, aG, aH, b9, ca, aI, aJ, aK, aL int32
	var aM, ad, cb, cc, aN, aO, cd, O, aP, eI, ce, cf, aQ, eJ, eK, eL int32
	var E, aR, q, cg, ch, aS, aT, ci, cj, aU, aV, aW, aX, aY, ae, ck int32
	var cl, aZ, a0, cm, P, a1, eM, cn, co, eN, eO, cp, cq, cr, af, cs int32
	var ct, cu, cv, eP, eQ, eR, cw, a2, eS, cx, F, cy, cz, cA, cB, cC int32
	var cD, eT, cE, eU, eV, cF, a3, eW, cG, ag, a4, eX, eY, cH, a5, eZ int32
	var a6, e0, d, e1, cI, e2, e3, e4, e5, cJ, e6, n, cK, e7, e8, e9 int32
	var cL, fa, j, cM, fb, cN, cO, cP, cQ, cR, cS, cT, cU, fc, cV, fd int32
	var fe, ff, cW, fg, k, cX, fh, cY, cZ, c0, c1, c2, c3, c4, c5, fi int32
	var c6, fj, fk, fl, c7, fm, l, c8, fn, c9, da, db, dc, dd, de, df int32
	var dg, fo, dh, ah, fp, fq, di, dj, a7, Q, dk, fr, dl, fs, ft, dm int32
	var fu, fv, a8, fw, dn, fx, do, fy, a9, ba, bb, fz, bc, dp, ai, fA int32
	var h, R, dq, fB, fC, fD, dr, ds, fE, fF, bd, dt, du, dv, dw, dx int32
	var dy, fG, fH, fI, dz, be, dA, fJ, dB, aj, dC, dD, dE, dF, fK, ak int32
	var fL, fM, al, fN, fO, am, fP, fQ, fR, fS, fT, fU, dG, fV, an, r int32
	var fW, dH, fX, s, fY, fZ, f0, f1, dI, f2, f3, f4, f5, bf, f6, dJ int32
	var dK, dL, dM, v, dN, dO, f7, f8, w, x, dP, f9, ga, ao, G, dQ int32
	var gb, gc, gd, ge, bg, dR, gf, ap, gg int32
	var gh, gi, aq, dS, gj, gk, gl int64
	_, _, _, _, _, _, _, _ = ei, ex, ez, e2, e3, e5, fY, ge
	t = 0
	dT = m.G0
	c = dT - 4240
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+4076)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+4084)) = t
	*(*uint8)(unsafe.Add(a, uint32(c)+4080)) = uint8(t)
	dU = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+4078)) = uint8(dU)
	ar = c + 56
	dV = m.G0
	bh = 16
	o = dV - bh
	m.G0 = o
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dX = *(*int32)(unsafe.Add(a, uint32(dW)+uint32(_consts[40])))
	as = *(*int32)(unsafe.Add(a, uint32(dX)+1628))
	bi = *(*int32)(unsafe.Add(a, uint32(as)))
	if bi&bh == t {
		goto F
	}
	z = as
	au = bi
G:
	bj = z + 8
	bk = au & 64
	if au&1024 != 0 {
		goto H
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if bk != 0 {
		goto I
	}
	ay = d7
J:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ay
	d8 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ay + d8<<1
	bw = o + 12
	X = o + 4
	d9 = m.G0
	B = d9 - 16
	m.G0 = B
	ea = *(*int32)(unsafe.Add(a, uint32(X)+4))
	H = *(*int32)(unsafe.Add(a, uint32(X)))
	Y = ea - H
	if 2 <= uint32(Y) {
		goto K
	}
	aa = 0
L:
	bG = aa + 1
	m.StepsLeft = b - 1
	bH = Fn1061(m, bG)
	a = m.M
	b = m.StepsLeft
	if bH == 0 {
		goto M
	}
	ac = bH
	bJ = Y
N:
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = int32(uint32(bJ) >> 1)
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = aa
	if H != 0 {
		goto O
	}
	bK = 2
P:
	m.StepsLeft = b - 1
	Fn324(m, bK, B+12, ac, B+8)
	a = m.M
	b = m.StepsLeft
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+aa))) = uint8(ee)
	bL = ac
Q:
	*(*int32)(unsafe.Add(a, uint32(bw))) = bL
	m.G0 = B + 16
	bM = bw
R:
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	if bN != 0 {
		goto S
	}
T:
	ef = m.G0
	u = ef - 1056
	m.G0 = u
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 8526415
	aB = u + 32
	m.StepsLeft = b - 1
	Fn3720(m, aB, 8452071, u+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(u))) = aB
	eg = *(*int32)(unsafe.Add(a, _consts[38]))
	m.StepsLeft = b - 1
	Fn973(m, eg, 8631474, u)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = aB
	base.Wasm_trap_unreachable()
	for {
	}
S:
	eh = 2
	*(*uint8)(unsafe.Add(a, uint32(ar)+8)) = uint8(eh)
	bO = 0
	*(*int32)(unsafe.Add(a, uint32(ar)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(ar))) = bN
	m.G0 = o + 16
	ei = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[41]))))
	*(*int32)(unsafe.Add(a, uint32(c+32))) = bO
	*(*int32)(unsafe.Add(a, uint32(c+4088))) = 1
	i = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if i != 0 {
		goto U
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+4088))
	switch eu {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
i:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if bT != 0 {
		goto X
	}
Y:
	if i == 0 {
		bg = c
		goto p
	}
	*(*int64)(unsafe.Add(a, uint32(c)+4068)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4060)) = 2
	m.StepsLeft = b - 1
	f = Fn1061(m, 88)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto Z
	}
	ew = 0
	base.MemoryFill(m, f, ew, int32(88))
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = 16
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = 4
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 72
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 136
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 20
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 28
	ex = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(int32(1))))
	m.StepsLeft = b - 1
	ey = Fn7065(m, f, i)
	a = m.M
	b = m.StepsLeft
	if ey != 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	w = c
	x = i
d:
	dP = 1
	f9 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(f))), base.Ui32(dP)))
	if f9 != dP {
		ao = w
		G = x
		goto q
	}
	m.StepsLeft = b - 1
	ga = Fn7072(m, f)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ga)
	a = m.M
	b = m.StepsLeft
	ao = w
	G = x
q:
	dQ = 1
	gb = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(G)+4)), base.Ui32(dQ)))
	if gb != dQ {
		bg = ao
		goto p
	}
	gc = *(*int32)(unsafe.Add(a, uint32(G)))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	m.StepsLeft = b - 1
	ge = m.T0[gd].(func(*base.Module, int32) int32)(m, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	bg = ao
p:
	m.G0 = bg + 4240
	m.StepsLeft = b
	return 0
F:
	m.StepsLeft = b - 1
	at = Fn5955(m, as, l0)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto T
	}
	dY = *(*int32)(unsafe.Add(a, uint32(at)))
	z = at
	au = dY
	goto G
H:
	dZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if bk != 0 {
		goto ab
	}
	av = dZ
ac:
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = av
	d0 = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = av + d0
	bl = o + 12
	S = o + 4
	d1 = m.G0
	A = d1 - 16
	m.G0 = A
	bm = *(*int32)(unsafe.Add(a, uint32(S)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	aw = bm - T
	if aw != 0 {
		goto ad
	}
	U = 0
ae:
	bq = U + 1
	m.StepsLeft = b - 1
	br = Fn1061(m, bq)
	a = m.M
	b = m.StepsLeft
	if br == 0 {
		goto af
	}
	W = br
	bt = aw
ag:
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bt
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = U
	if T != 0 {
		goto ah
	}
	bu = 1
ai:
	m.StepsLeft = b - 1
	Fn317(m, bu, A+12, W, A+8)
	a = m.M
	b = m.StepsLeft
	d6 = 0
	*(*uint8)(unsafe.Add(a, uint32(W+U))) = uint8(d6)
	bv = W
aj:
	*(*int32)(unsafe.Add(a, uint32(bl))) = bv
	m.G0 = A + 16
	bM = bl
	goto R
ab:
	av = bj
	goto ac
ad:
	ax = T
	bn = aw
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	bo = bn + int32(uint32(d2)>>7)
	bp = ax + 1
	if uint32(bp) < uint32(bm) {
		ax = bp
		bn = bo
		goto ak
	}
	U = bo
	goto ae
af:
	V = 0
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	bs = Fn5610(m, d3, V, bq, V, l0)
	a = m.M
	b = m.StepsLeft
	if bs == V {
		bv = V
		goto aj
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	d5 = *(*int32)(unsafe.Add(a, uint32(S)))
	W = bs
	bt = d4 - d5
	goto ag
ah:
	bu = T
	goto ai
I:
	ay = bj
	goto J
K:
	bx = H + Y&-2
	y = H
	C = int32(uint32(Y) >> 1)
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint16)(unsafe.Add(a, uint32(y))))
	if uint32(I) < 128 {
		Z = y
		J = C
		goto j
	}
	if I&63488 != 55296 {
		goto am
	}
	by = 56320
	if I&by != by {
		goto an
	}
ao:
	Z = y
	J = C + 2
j:
	bF = Z + 2
	if uint32(bF) < uint32(bx) {
		y = bF
		C = J
		goto al
	}
	aa = J
	goto L
ap:
	Z = y
	J = C + 2
	goto j
r:
	aA = int32(uint32(bB) >> 11)
	bD = bA
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = bD + 1
	if aA != 0 {
		aA = int32(uint32(aA) >> 5)
		bD = bE
		goto aq
	}
	Z = bC
	J = bE
	goto j
am:
	bA = C
	bB = I
	bC = y
	goto r
ar:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if bz&64512 != 56320 {
		goto ap
	}
	bA = C - 1
	bB = I<<10 + bz - 56613888
	bC = az
	goto r
an:
	az = y + 2
	if az != bx {
		goto ar
	}
	goto ao
M:
	ab = 0
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	bI = Fn5610(m, eb, ab, bG, ab, l0)
	a = m.M
	b = m.StepsLeft
	if bI == ab {
		bL = ab
		goto Q
	}
	ec = *(*int32)(unsafe.Add(a, uint32(X)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(X)))
	ac = bI
	bJ = ec - ed
	goto N
O:
	bK = H
	goto P
U:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(i)+24)))
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(i)+25)))
	if ek != 0 {
		goto as
	}
	bP = 8509385
at:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bP
	if ej != 0 {
		goto au
	}
	bQ = 8509385
av:
	*(*int32)(unsafe.Add(a, uint32(c))) = bQ
	el = m.G0
	K = el - 16
	m.G0 = K
	em = *(*int32)(unsafe.Add(a, _consts[42]))
	if em == 0 {
		goto a
	}
	en = *(*int32)(unsafe.Add(a, _consts[43]))
	if en == 0 {
		goto a
	}
	eo = *(*int32)(unsafe.Add(a, _consts[44]))
	if eo == 0 {
		goto a
	}
	ep = *(*int32)(unsafe.Add(a, _consts[45]))
	if ep == 0 {
		goto a
	}
	eq = *(*int32)(unsafe.Add(a, _consts[46]))
	er = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eq)))))
	if er < 3 {
		goto a
	}
	es = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if es == 3 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = c
	m.StepsLeft = b - 1
	aC = Fn5133(m, 8451581, c)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(K))) = aC
	et = *(*int32)(unsafe.Add(a, _consts[45]))
	m.StepsLeft = b - 1
	Fn2034(m, 25936656, et, 3, 8452465, K)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = K + 16
	goto i
as:
	bP = 8475798
	goto at
au:
	bQ = 8509898
	goto av
V:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto i
W:
	bR = 0
	ev = m.G0
	bS = 16
	aD = ev - bS
	m.G0 = aD
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = bR
	m.StepsLeft = b - 1
	Fn6549(m, l0, 8515535, 1, bR)
	a = m.M
	b = m.StepsLeft
	m.G0 = aD + bS
	goto i
X:
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	goto Y
k:
	dR = 0
	gf = m.G0
	ap = gf - 16
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = dR
	*(*int32)(unsafe.Add(a, uint32(ap))) = dR
	m.StepsLeft = b - 1
	gg = Fn10873(m, 8584077, ap)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = gg
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	ao = c
	G = i
	goto q
e:
	dO = 1
	f7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(dO)))
	if f7 != dO {
		w = c
		x = i
		goto d
	}
	m.StepsLeft = b - 1
	f8 = Fn7071(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, f8)
	a = m.M
	b = m.StepsLeft
	w = c
	x = i
	goto d
b:
	if e == 0 {
		w = c
		x = i
		goto d
	}
	goto e
c:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	dN = *(*int32)(unsafe.Add(a, uint32(c)+4088))
	if dN != 1 {
		goto aw
	}
ax:
	if v == 1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto e
	}
	w = c
	x = i
	goto d
s:
	eY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eY != 0 {
		goto ay
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	fR = Fn7359(m, fQ)
	a = m.M
	b = m.StepsLeft
	if fR == 0 {
		goto l
	}
t:
	fS = *(*int32)(unsafe.Add(a, uint32(f)+4))
	fT = *(*int32)(unsafe.Add(a, uint32(c)+4064))
	m.StepsLeft = b - 1
	fU = Fn7339(m, fS, fT)
	a = m.M
	b = m.StepsLeft
	if fU == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4052)) = 0
	dG = *(*int32)(unsafe.Add(a, uint32(c)+4064))
	if 3 <= uint32(dG) {
		goto az
	}
	fV = *(*int32)(unsafe.Add(a, uint32(dG<<2)+uint32(_consts[47])))
	an = 0
	m.StepsLeft = b - 1
	r = Fn7137(m, c+56, e, c+4060, fV, an, c+4052, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = an
	m.StepsLeft = b - 1
	fW = Fn7140(m, r)
	a = m.M
	b = m.StepsLeft
	if fW == an {
		goto aA
	}
	dH = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if base.B2i32(3 < uint32(dH))|base.B2i32(dH == 2) == 0 {
		goto aB
	}
	fX = m.G0
	s = fX - 32
	m.G0 = s
	m.StepsLeft = b - 1
	fY = Fn914(m, 25349928, s+16)
	a = m.M
	b = m.StepsLeft
	gk = int64(*(*int32)(unsafe.Add(a, uint32(s)+24)))
	gl = *(*int64)(unsafe.Add(a, uint32(s)+16))
	*(*int64)(unsafe.Add(a, uint32(r)+40)) = gk + gl*1000000000
	fZ = *(*int32)(unsafe.Add(a, _consts[48]))
	if fZ == 0 {
		goto f
	}
	f0 = *(*int32)(unsafe.Add(a, _consts[49]))
	if f0 == 0 {
		goto f
	}
	f1 = *(*int32)(unsafe.Add(a, _consts[50]))
	if f1 == 0 {
		goto f
	}
	dI = *(*int32)(unsafe.Add(a, _consts[51]))
	if dI == 0 {
		goto f
	}
	f2 = *(*int32)(unsafe.Add(a, _consts[52]))
	f3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f2)))))
	if f3 < 3 {
		goto f
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(r)+24))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+8))
	bf = *(*int32)(unsafe.Add(a, uint32(r)+20))
	f6 = *(*int32)(unsafe.Add(a, uint32(bf)+40))
	dJ = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = dJ
	*(*int32)(unsafe.Add(a, uint32(s))) = bf & 16777215
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = f6 - dJ
	if f5 != 0 {
		goto aC
	}
	dK = 8509898
aD:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = dK
	m.StepsLeft = b - 1
	Fn2034(m, 25936688, dI, 3, 8588538, s)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	Fn7142(m, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	cu = f + 12
	cv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	eP = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if cv == eP {
		goto aE
	}
	cw = cv
aF:
	a2 = cw + 1
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = a2
	if a2 == 0 {
		goto k
	}
	eS = *(*int32)(unsafe.Add(a, uint32(cu)))
	cx = 28
	F = eS + a2*cx
	*(*int32)(unsafe.Add(a, uint32(F-20))) = cs
	*(*int32)(unsafe.Add(a, uint32(F-24))) = ct
	cy = 1
	if af == cy {
		goto aG
	}
	cz = af
aH:
	*(*int32)(unsafe.Add(a, uint32(F-cx))) = cz
	gh = *(*int64)(unsafe.Add(a, uint32(c)+4092))
	*(*int64)(unsafe.Add(a, uint32(F-12))) = gh
	cA = F - 16
	cB = *(*int32)(unsafe.Add(a, uint32(c)+4088))
	if cB == 1 {
		goto aI
	}
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+4088)) = 1
aJ:
	*(*int32)(unsafe.Add(a, uint32(F-4))) = 2
	cC = e - -64
	gi = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	cD = *(*int32)(unsafe.Add(a, uint32(e)+68))
	eT = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if cD == eT {
		goto aK
	}
	cF = cD
aL:
	a3 = cF + 1
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = a3
	if a3 == 0 {
		goto k
	}
	eW = *(*int32)(unsafe.Add(a, uint32(cC)))
	cG = 48
	ag = eW + a3*cG
	a4 = ag - 40
	aq = 0
	*(*int64)(unsafe.Add(a, uint32(a4))) = aq
	eX = 0
	*(*uint8)(unsafe.Add(a, uint32(ag-cG))) = uint8(eX)
	*(*int64)(unsafe.Add(a, uint32(a4)+8)) = aq
	*(*int64)(unsafe.Add(a, uint32(a4)+16)) = aq
	*(*int64)(unsafe.Add(a, uint32(ag-8))) = aq
	*(*int64)(unsafe.Add(a, uint32(ag-16))) = gi | 68719476736
	goto s
aa:
	e = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if e != 0 {
		goto aM
	}
aN:
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+8)))
	if eA == 0 {
		goto s
	}
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = bU
	*(*int64)(unsafe.Add(a, uint32(c)+4088)) = 1
	L = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if L == bU {
		goto aO
	}
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = b6
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 1
	eH = *(*int32)(unsafe.Add(a, uint32(L)))
	D = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if D == b6 {
		goto aP
	}
	p = c + 56
	b7 = 1
	if D != b7 {
		goto aQ
	}
	aI = *(*int32)(unsafe.Add(a, uint32(p)))
	if aI == 1 {
		aN = b7
		goto v
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aJ == 0 {
		goto aR
	}
	if 1073741823 < uint32(aJ) {
		goto aS
	}
	aK = 1
	aL = aJ << (uint(aK) % 32)
	aM = aI
	ad = aL | base.B2i32(aL != aK<<(uint(0-base.I32_clz(aL-aK))%32))
w:
	m.StepsLeft = b - 1
	cb = Fn1064(m, aM, ad)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(p))) = cb
	cc = 1
aU:
	O = cc
g:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if O == 0 {
		goto aV
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+60))
	ce = eI
	cf = aP
aW:
	if D != 0 {
		goto aX
	}
aY:
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	eJ = *(*int32)(unsafe.Add(a, uint32(c)+64))
	eK = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = 1
	eL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	E = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if E != 0 {
		goto aZ
	}
	cn = 1
	co = t
a0:
	if E != 0 {
		goto a1
	}
a2:
	eN = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = eN
	eO = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+4092)) = eO + E
	cp = 1
	cq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cq == cp {
		goto a3
	}
	cr = cq
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+4088)) = cr
	af = aQ
	cs = eJ
	ct = D + eK
	goto u
aM:
	ez = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(int32(1))))
	goto aN
aO:
	bV = 1
	bW = 8396298
	aE = c + 4088
	bX = 0
	eB = m.G0
	g = eB - 16
	m.G0 = g
	m.StepsLeft = b - 1
	N = Fn1018(m, bW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = bX
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 1
	if N != 0 {
		goto a5
	}
	bZ = bX
	b0 = 1
a6:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bZ
	if N != 0 {
		goto a7
	}
a8:
	eF = *(*int32)(unsafe.Add(a, uint32(g)+12))
	eG = *(*int32)(unsafe.Add(a, uint32(g)+8))
	aF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aF != 1 {
		goto a9
	}
ba:
	b1 = *(*int32)(unsafe.Add(a, uint32(aE)))
	if b1 != 1 {
		goto bb
	}
bc:
	*(*int32)(unsafe.Add(a, uint32(c)+uint32(_consts[53]))) = eF
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = eG
	b2 = 1
	if aF == b2 {
		goto bd
	}
	b3 = aF
be:
	*(*int32)(unsafe.Add(a, uint32(aE))) = b3
	b4 = 1
bf:
	b5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b5 != 1 {
		goto bg
	}
bh:
	m.G0 = g + 16
	if b4 == 0 {
		v = bV
		goto c
	}
	af = bV
	cs = t
	ct = t
	goto u
a5:
	bY = 0
	m.StepsLeft = b - 1
	eC = Fn2408(m, g+4, N)
	a = m.M
	b = m.StepsLeft
	if eC == bY {
		b4 = bY
		goto bf
	}
	eD = *(*int32)(unsafe.Add(a, uint32(g)+8))
	eE = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bZ = eD + N
	b0 = eE
	goto a6
a7:
	base.MemoryCopy(m, b0, bW, N)
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 1
	goto ba
bb:
	m.StepsLeft = b - 1
	Fn1062(m, b1)
	a = m.M
	b = m.StepsLeft
	goto bc
bd:
	b3 = b2
	goto be
bg:
	m.StepsLeft = b - 1
	Fn1062(m, b5)
	a = m.M
	b = m.StepsLeft
	goto bh
bi:
	if a1 == 1 {
		v = aQ
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, a1)
	a = m.M
	b = m.StepsLeft
	v = aQ
	goto c
aZ:
	q = c + 56
	cg = 1
	if E != cg {
		goto bj
	}
	aU = *(*int32)(unsafe.Add(a, uint32(q)))
	if aU == 1 {
		aZ = cg
		goto x
	}
	aV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if aV == 0 {
		goto bk
	}
	if 1073741823 < uint32(aV) {
		goto bl
	}
	aW = 1
	aX = aV << (uint(aW) % 32)
	aY = aU
	ae = aX | base.B2i32(aX != aW<<(uint(0-base.I32_clz(aX-aW))%32))
y:
	m.StepsLeft = b - 1
	ck = Fn1064(m, aY, ae)
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ae
	*(*int32)(unsafe.Add(a, uint32(q))) = ck
	cl = 1
bn:
	P = cl
h:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if P == 0 {
		goto bi
	}
	eM = *(*int32)(unsafe.Add(a, uint32(c)+60))
	cn = a1
	co = eM
	goto a0
aV:
	aR = 1
	if aP == aR {
		v = aR
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
	v = aR
	goto c
aP:
	ce = t
	cf = 1
	goto aW
v:
	m.StepsLeft = b - 1
	aO = Fn1061(m, aN)
	a = m.M
	b = m.StepsLeft
	if aO == 0 {
		goto bo
	}
	cd = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if cd != 0 {
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = aN
	*(*int32)(unsafe.Add(a, uint32(p))) = aO
	O = 1
	goto g
aQ:
	b8 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aG = b8 + D
	if base.B2i32(uint32(aG) < uint32(b8))|base.B2i32(1073741823 < uint32(aG)) != 0 {
		cc = 0
		goto aU
	}
	aH = 1
	b9 = aH << (uint(0-base.I32_clz(aG-aH)) % 32)
	ca = *(*int32)(unsafe.Add(a, uint32(p)))
	if ca != aH {
		aM = ca
		ad = b9
		goto w
	}
	aN = b9
	goto v
aR:
	aM = aI
	ad = 1
	goto w
aS:
	O = 0
	goto g
aT:
	O = 0
	goto g
bo:
	O = 0
	goto g
bp:
	base.MemoryCopy(m, aO, int32(1), cd)
	goto bq
aX:
	base.MemoryCopy(m, ce+cf, eH, D)
	goto aY
x:
	m.StepsLeft = b - 1
	a0 = Fn1061(m, aZ)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto br
	}
	cm = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if cm != 0 {
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = aZ
	*(*int32)(unsafe.Add(a, uint32(q))) = a0
	P = 1
	goto h
bj:
	ch = *(*int32)(unsafe.Add(a, uint32(q)+4))
	aS = ch + E
	if base.B2i32(uint32(aS) < uint32(ch))|base.B2i32(1073741823 < uint32(aS)) != 0 {
		cl = 0
		goto bn
	}
	aT = 1
	ci = aT << (uint(0-base.I32_clz(aS-aT)) % 32)
	cj = *(*int32)(unsafe.Add(a, uint32(q)))
	if cj != aT {
		aY = cj
		ae = ci
		goto y
	}
	aZ = ci
	goto x
bk:
	aY = aU
	ae = 1
	goto y
bl:
	P = 0
	goto h
bm:
	P = 0
	goto h
br:
	P = 0
	goto h
bs:
	base.MemoryCopy(m, a0, int32(1), cm)
	goto bt
a1:
	base.MemoryCopy(m, cn+co, eL, E)
	goto a2
a3:
	cr = cp
	goto a4
aE:
	m.StepsLeft = b - 1
	eQ = Fn7066(m, cu)
	a = m.M
	b = m.StepsLeft
	if eQ == 0 {
		v = af
		goto c
	}
	eR = *(*int32)(unsafe.Add(a, uint32(f)+16))
	cw = eR
	goto aF
aG:
	cz = cy
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(cA))) = 1
	goto aJ
aK:
	cE = 1
	m.StepsLeft = b - 1
	eU = Fn7067(m, cC, cE)
	a = m.M
	b = m.StepsLeft
	if eU == 0 {
		v = cE
		goto c
	}
	eV = *(*int32)(unsafe.Add(a, uint32(e)+68))
	cF = eV
	goto aL
bu:
	m.StepsLeft = b - 1
	Fn7138(m, r)
	a = m.M
	b = m.StepsLeft
	dL = *(*int32)(unsafe.Add(a, uint32(c)+4052))
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(c)+4052)) = dM
	if dL == dM {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, dL)
	a = m.M
	b = m.StepsLeft
	goto b
az:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto e
ay:
	cH = f + 24
	a5 = 0
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a6 = *(*int32)(unsafe.Add(a, uint32(eZ+a5<<2)))
	if 15 <= uint32(a6) {
		goto bw
	}
	e0 = *(*int32)(unsafe.Add(a, _consts[54]))
	d = *(*int32)(unsafe.Add(a, uint32(e0+a6*20)))
	if d == 0 {
		goto bx
	}
	cI = 1
	e2 = 0
	e3 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(cI)))
	*(*int32)(unsafe.Add(a, uint32(c)+4056)) = d
	e4 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	e5 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(cI)))
	cJ = e4
by:
	m.StepsLeft = b - 1
	e6 = Fn7068(m, cJ, c+4056)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(c)+4056))
	if n == 0 {
		goto z
	}
	cK = 1
	e7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(cK)))
	if e7 != cK {
		goto z
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if e8 == 1 {
		goto bz
	}
bA:
	cL = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if cL != 0 {
		goto bB
	}
bC:
	fa = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if fa != 0 {
		goto bD
	}
bE:
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
z:
	if e6 == 0 {
		goto bF
	}
	if d == 0 {
		goto A
	}
	c6 = 1
	fj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(c6)))
	if fj != c6 {
		goto A
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if fk == 1 {
		goto bG
	}
bH:
	c7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if c7 != 0 {
		goto bI
	}
bJ:
	fm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fm != 0 {
		goto bK
	}
bL:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
A:
	dh = a5 + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(dh) < uint32(ah) {
		a5 = dh
		goto bv
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	fq = Fn7359(m, fp)
	a = m.M
	b = m.StepsLeft
	if fq == 0 {
		goto l
	}
	if ah == 0 {
		goto t
	}
	di = e + 36
	dj = 0
	a7 = dj
	Q = dj
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(e)+40))
	fr = *(*int32)(unsafe.Add(a, uint32(e)+44))
	if dk == fr {
		goto bN
	}
	dm = dk
bO:
	fu = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(fu+dm<<2))) = Q & 16777215
	fv = *(*int32)(unsafe.Add(a, uint32(e)+40))
	a8 = fv + 1
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = a8
	if uint32(a8) <= uint32(Q) {
		goto bP
	}
	fw = *(*int32)(unsafe.Add(a, uint32(di)))
	dn = fw + a7
	fx = *(*int32)(unsafe.Add(a, uint32(dn)))
	*(*int32)(unsafe.Add(a, uint32(dn))) = fx | 117440512
	do = Q + 1
	if ah != do {
		a7 = a7 + 4
		Q = do
		goto bM
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	a9 = fy
	ba = 0
bQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 15 <= uint32(bb) {
		goto bR
	}
	fz = *(*int32)(unsafe.Add(a, _consts[54]))
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bc
	dS = 1
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = dS
	dp = *(*int32)(unsafe.Add(a, uint32(fz+bb*20)+4))
	ai = c + 56
	fA = m.G0
	h = fA - 16
	m.G0 = h
	m.StepsLeft = b - 1
	R = Fn1018(m, dp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = bc
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = dS
	if R != 0 {
		goto bS
	}
	dr = bc
	ds = 1
bT:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dr
	if R != 0 {
		goto bU
	}
bV:
	fE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	bd = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bd != 1 {
		goto bW
	}
bX:
	dt = *(*int32)(unsafe.Add(a, uint32(ai)))
	if dt != 1 {
		goto bY
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(ai)+8)) = fE
	*(*int32)(unsafe.Add(a, uint32(ai)+4)) = fF
	du = 1
	if bd == du {
		goto b0
	}
	dv = bd
b1:
	*(*int32)(unsafe.Add(a, uint32(ai))) = dv
	dw = 1
b2:
	dx = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if dx != 1 {
		goto b3
	}
b4:
	m.G0 = h + 16
	if dw == 0 {
		goto B
	}
	dy = *(*int32)(unsafe.Add(a, uint32(f)+28))
	fG = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if dy == fG {
		goto b5
	}
	dz = dy
b6:
	be = dz + 1
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = be
	if be != 0 {
		goto b7
	}
	goto k
bR:
	fO = m.G0
	am = fO - 16
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(am))) = bb
	m.StepsLeft = b - 1
	fP = Fn10873(m, 8584077, am)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = fP
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	fM = m.G0
	al = fM - 16
	m.G0 = al
	*(*int32)(unsafe.Add(a, uint32(al)+4)) = a8
	*(*int32)(unsafe.Add(a, uint32(al))) = Q
	m.StepsLeft = b - 1
	fN = Fn10873(m, 8584077, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = fN
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	fK = m.G0
	ak = fK - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+4)) = 15
	*(*int32)(unsafe.Add(a, uint32(ak))) = a6
	m.StepsLeft = b - 1
	fL = Fn10873(m, 8584077, ak)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = fL
	base.Wasm_trap_unreachable()
	for {
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(c)+4056)) = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(e)+32))
	cJ = e1
	goto by
bz:
	e9 = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+4)) = uint8(e9)
	m.StepsLeft = b - 1
	Fn3820(m, n)
	a = m.M
	b = m.StepsLeft
	goto bA
bB:
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = 0
	goto bC
bD:
	j = n
	cM = 0
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(j+31))))
	switch fb - 1 {
	case 0:
		goto b9
	case 1:
		goto ca
	default:
	}
m:
	cU = cM + 1
	fc = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if uint32(cU) < uint32(fc) {
		j = j + 312
		cM = cU
		goto b8
	}
	goto bE
C:
	m.StepsLeft = b - 1
	Fn1062(m, cT)
	a = m.M
	b = m.StepsLeft
	goto m
ca:
	cP = *(*int32)(unsafe.Add(a, uint32(j+84)))
	if cP != 4 {
		goto cb
	}
cc:
	cQ = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	if cQ != j+76 {
		goto cd
	}
ce:
	cR = *(*int32)(unsafe.Add(a, uint32(j+44)))
	if cR != j+56 {
		goto cf
	}
cg:
	cS = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if cS == 16 {
		goto m
	}
	cT = cS
	goto C
b9:
	cN = *(*int32)(unsafe.Add(a, uint32(j+176)))
	if cN != j+192 {
		goto ch
	}
ci:
	cO = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if cO != j+48 {
		cT = cO
		goto C
	}
	goto m
ch:
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	goto ci
cb:
	m.StepsLeft = b - 1
	Fn1062(m, cP)
	a = m.M
	b = m.StepsLeft
	goto cc
cd:
	m.StepsLeft = b - 1
	Fn1062(m, cQ)
	a = m.M
	b = m.StepsLeft
	goto ce
cf:
	m.StepsLeft = b - 1
	Fn1062(m, cR)
	a = m.M
	b = m.StepsLeft
	goto cg
bF:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto b
	}
	cV = 1
	fd = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(cV)))
	if fd != cV {
		goto b
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if fe == 1 {
		goto cj
	}
ck:
	cW = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if cW != 0 {
		goto cl
	}
cm:
	fg = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if fg != 0 {
		goto cn
	}
co:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto e
	}
	w = c
	x = i
	goto d
cj:
	ff = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(ff)
	m.StepsLeft = b - 1
	Fn3820(m, d)
	a = m.M
	b = m.StepsLeft
	goto ck
cl:
	m.StepsLeft = b - 1
	Fn1062(m, cW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto cm
cn:
	k = d + 16
	cX = 0
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(k)+15)))
	switch fh - 1 {
	case 0:
		goto cq
	case 1:
		goto cr
	default:
	}
n:
	c5 = cX + 1
	fi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(c5) < uint32(fi) {
		k = k + 312
		cX = c5
		goto cp
	}
	goto co
D:
	m.StepsLeft = b - 1
	Fn1062(m, c4)
	a = m.M
	b = m.StepsLeft
	goto n
cr:
	c0 = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if c0 != 4 {
		goto cs
	}
ct:
	c1 = *(*int32)(unsafe.Add(a, uint32(k)+48))
	if c1 != k+60 {
		goto cu
	}
cv:
	c2 = *(*int32)(unsafe.Add(a, uint32(k)+28))
	if c2 != k+40 {
		goto cw
	}
cx:
	c3 = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if c3 == 16 {
		goto n
	}
	c4 = c3
	goto D
cq:
	cY = *(*int32)(unsafe.Add(a, uint32(k)+160))
	if cY != k+176 {
		goto cy
	}
cz:
	cZ = *(*int32)(unsafe.Add(a, uint32(k)+16))
	if cZ != k+32 {
		c4 = cZ
		goto D
	}
	goto n
cy:
	m.StepsLeft = b - 1
	Fn1062(m, cY)
	a = m.M
	b = m.StepsLeft
	goto cz
cs:
	m.StepsLeft = b - 1
	Fn1062(m, c0)
	a = m.M
	b = m.StepsLeft
	goto ct
cu:
	m.StepsLeft = b - 1
	Fn1062(m, c1)
	a = m.M
	b = m.StepsLeft
	goto cv
cw:
	m.StepsLeft = b - 1
	Fn1062(m, c2)
	a = m.M
	b = m.StepsLeft
	goto cx
bG:
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+4)) = uint8(fl)
	m.StepsLeft = b - 1
	Fn3820(m, d)
	a = m.M
	b = m.StepsLeft
	goto bH
bI:
	m.StepsLeft = b - 1
	Fn1062(m, c7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 0
	goto bJ
bK:
	l = d
	c8 = 0
cA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l+31))))
	switch fn - 1 {
	case 0:
		goto cB
	case 1:
		goto cC
	default:
	}
o:
	dg = c8 + 1
	fo = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32(dg) < uint32(fo) {
		l = l + 312
		c8 = dg
		goto cA
	}
	goto bL
E:
	m.StepsLeft = b - 1
	Fn1062(m, df)
	a = m.M
	b = m.StepsLeft
	goto o
cC:
	db = *(*int32)(unsafe.Add(a, uint32(l+84)))
	if db != 4 {
		goto cD
	}
cE:
	dc = *(*int32)(unsafe.Add(a, uint32(l - -64)))
	if dc != l+76 {
		goto cF
	}
cG:
	dd = *(*int32)(unsafe.Add(a, uint32(l+44)))
	if dd != l+56 {
		goto cH
	}
cI:
	de = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if de == 16 {
		goto o
	}
	df = de
	goto E
cB:
	c9 = *(*int32)(unsafe.Add(a, uint32(l+176)))
	if c9 != l+192 {
		goto cJ
	}
cK:
	da = *(*int32)(unsafe.Add(a, uint32(l+32)))
	if da != l+48 {
		df = da
		goto E
	}
	goto o
cJ:
	m.StepsLeft = b - 1
	Fn1062(m, c9)
	a = m.M
	b = m.StepsLeft
	goto cK
cD:
	m.StepsLeft = b - 1
	Fn1062(m, db)
	a = m.M
	b = m.StepsLeft
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn1062(m, dc)
	a = m.M
	b = m.StepsLeft
	goto cG
cH:
	m.StepsLeft = b - 1
	Fn1062(m, dd)
	a = m.M
	b = m.StepsLeft
	goto cI
bN:
	dl = 3
	m.StepsLeft = b - 1
	fs = Fn11080(m, di, 1, 4, 2, dl, dl, 268435455)
	a = m.M
	b = m.StepsLeft
	if fs == 0 {
		goto l
	}
	ft = *(*int32)(unsafe.Add(a, uint32(e)+40))
	dm = ft
	goto bO
b7:
	fJ = *(*int32)(unsafe.Add(a, uint32(cH)))
	dB = 20
	aj = fJ + be*dB
	gj = *(*int64)(unsafe.Add(a, uint32(c)+60))
	*(*int64)(unsafe.Add(a, uint32(aj-16))) = gj
	*(*int32)(unsafe.Add(a, uint32(aj-4))) = ba
	*(*int32)(unsafe.Add(a, uint32(aj-8))) = 0
	dC = 1
	dD = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if dD == dC {
		goto cL
	}
	dE = dD
cM:
	*(*int32)(unsafe.Add(a, uint32(aj-dB))) = dE
	dF = ba + 1
	if ah != dF {
		a9 = a9 + 4
		ba = dF
		goto bQ
	}
	goto t
B:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	dA = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if dA == 1 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, dA)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto e
	}
	w = c
	x = i
	goto d
bS:
	dq = 0
	m.StepsLeft = b - 1
	fB = Fn2408(m, h+4, R)
	a = m.M
	b = m.StepsLeft
	if fB == dq {
		dw = dq
		goto b2
	}
	fC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	fD = *(*int32)(unsafe.Add(a, uint32(h)+4))
	dr = fC + R
	ds = fD
	goto bT
bU:
	base.MemoryCopy(m, ds, dp, R)
	goto bV
bW:
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = 1
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn1062(m, dt)
	a = m.M
	b = m.StepsLeft
	goto bZ
b0:
	dv = du
	goto b1
b3:
	m.StepsLeft = b - 1
	Fn1062(m, dx)
	a = m.M
	b = m.StepsLeft
	goto b4
b5:
	m.StepsLeft = b - 1
	fH = Fn7069(m, cH)
	a = m.M
	b = m.StepsLeft
	if fH == 0 {
		goto B
	}
	fI = *(*int32)(unsafe.Add(a, uint32(f)+28))
	dz = fI
	goto b6
cL:
	dE = dC
	goto cM
aA:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto bu
aB:
	m.StepsLeft = b - 1
	Fn7142(m, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aC:
	dK = 8492437
	goto aD
aw:
	m.StepsLeft = b - 1
	Fn1062(m, dN)
	a = m.M
	b = m.StepsLeft
	goto ax
}
func Fn10625(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var eo, ln, c, lo, gi, G, d, gj, gk, gl, lp, gm, df, lq, ep, lr int32
	var gn, gp, cw, z, K, gq, bn, gr, gs, ls, gt, gu, lt, A, lu, lv int32
	var gv, gw, gx, gy, dg, i, lw, cx, lx, gz, ly, lz, gA, lA, gB, lB int32
	var gC, bo, lC, lD, lE, lF, lG, eq, lH, lI, gD, lJ, gE, lK, gF, lL int32
	var gG, gH, lM, lN, lO, gI, gJ, lP, lQ, lR, bp, cy, lS, j, Q, lT int32
	var er, bq, lU, es, gK, gL, lV, dh, gM, br, di, et, gN, lW, gO, lX int32
	var gP, gQ, gR, eu, gS, ev, gT, lY, dj, cz, ew, lZ, ex, l6, gU, gV int32
	var ey, l7, gW, bs, bt, gX, au, dk, f, dl, R, l8, gY, gZ, H, l9 int32
	var aU, ma, g0, v, ez, g1, av, eA, eB, g2, bu, eC, eD, g3, dm, eE int32
	var eF, g4, g5, g6, eG, dn, mb, g7, g8, X, s, Y, Z, am, aa, cA int32
	var eH, aw, g9, bv, L, an, ax, ay, az, aV, ha, aW, aX, aY, aZ, hb int32
	var hc, bw, bx, by, bz, hd, cB, cC, eI, he, hf, do, dp, hg, dq, bA int32
	var bB, bC, bD, hh, eJ, dr, mc, hi, eK, md, hj, hk, hl, hm, hn, bE int32
	var me, mf, mg, ho, hp, mh, B, mi, mj, hq, hr, hs, ht, ds, k, mk int32
	var cD, ml, hu, mm, mn, hv, mo, hw, mp, hx, bF, mq, mr, ms, mt, mu int32
	var eL, mv, mw, hy, mx, hz, my, hA, mz, bG, bH, dt, mA, l, mB, S int32
	var mC, eM, bI, mD, eN, hB, hC, mE, du, hD, bJ, dv, eO, hE, mF, hF int32
	var mG, hG, hH, hI, eP, hJ, eQ, hK, mH, dw, cE, eR, mI, eS, mJ, hL int32
	var hM, eT, mK, hN, bK, bL, hO, aA, dx, g, dy, T, mL, hP, hQ, I int32
	var mM, a0, mN, hR, w, eU, hS, aB, eV, eW, hT, bM, eX, eY, hU, dz int32
	var eZ, e0, hV, hW, hX, e1, dA, mO, hY, hZ, ab, t, ac, ad, ao, ae int32
	var cF, e2, aC, h0, bN, N, ap, aD, aE, aF, a1, h1, a2, a3, a4, a5 int32
	var h2, h3, bO, bP, bQ, bR, h4, cG, cH, e3, h5, h6, dB, dC, h7, dD int32
	var bS, bT, bU, bV, h8, e4, dE, mP, h9, e5, mQ, ia, ib, ic, id, ie int32
	var mR, aG, mS, mT, mU, mV, ig, ih, mW, C, mX, mY, ii, ij, ik, il int32
	var dF, n, mZ, cI, m0, im, m1, m2, in, m3, io, m4, ip, bW, m5, m6 int32
	var m7, m8, m9, e6, na, nb, iq, nc, ir, nd, is, ne, e7, cJ, nf, ng int32
	var aH, nh, it, cK, dG, iu, e8, iv, dH, cL, iw, e9, ix, ni, iy, nj int32
	var fa, cM, nk, fb, fc, fd, fe, iz, iA, nl, iB, nm, nn, ff, no, np int32
	var nq, iC, nr, ns, nt, nu, iD, nv, nw, nx, ny, nz, nA, iE, nB, iF int32
	var nC, iG, nD, iH, fg, nE, nF, bX, nG, fh, fi, iI, iJ, dI, dJ, fj int32
	var a6, nH, iK, iL, iM, a7, bY, iN, iO, iP, fk, nI, iQ, nJ, fl, nK int32
	var nL, iR, nM, fm, nN, iS, iT, iU, iV, nO, nP, nQ, nR, nS, iW, nT int32
	var iX, nU, iY, nV, dK, iZ, i0, i1, nW, nX, nY, nZ, n0, i2, i3, cN int32
	var i4, fn, n1, i5, n2, i6, n3, dL, i7, n4, fo, n5, n6, n7, n8, fp int32
	var af, bZ, i8, fq, n9, i9, ja, oa, jb, fr, b0, ob, oc, od, b1, oe int32
	var dM, cO, dN, jc, fs, jd, dO, cP, ft, je, jf, of, jg, og, fu, cQ int32
	var oh, fv, fw, fx, jh, fy, ji, cR, fz, oi, jj, oj, jk, ok, dP, jl int32
	var ol, fA, om, on, dQ, dR, dS, oo, op, a8, b2, b3, oq, or, D, x int32
	var U, os, jm, jn, ot, E, ou, ov, jo, jp, jq, jr, dT, o, ow, cS int32
	var ox, js, oy, oz, jt, oA, ju, oB, jv, b4, oC, oD, oE, oF, oG, fB int32
	var oH, oI, jw, oJ, jx, oK, jy, oL, oM, oN, b5, b6, dU, oO, p, oP int32
	var V, oQ, fC, b7, oR, fD, jz, jA, oS, dV, jB, b8, dW, fE, jC, oT int32
	var jD, oU, jE, jF, jG, fF, jH, fG, jI, oV, dX, cT, fH, oW, fI, oX int32
	var jJ, jK, fJ, oY, jL, b9, ca, jM, aI, dY, h, dZ, W, oZ, jN, jO int32
	var J, o0, a9, o1, jP, y, fK, jQ, aJ, fL, fM, jR, cb, fN, fO, jS int32
	var d0, fP, fQ, jT, jU, jV, fR, d1, o2, jW, jX, ag, u, ah, ai, aq int32
	var aj, cU, fS, aK, jY, cc, O, ar, aL, aM, aN, ba, jZ, bb, bc, bd int32
	var be, j0, j1, cd, ce, cf, cg, j2, cV, cW, fT, j3, j4, d2, d3, j5 int32
	var d4, ch, ci, cj, ck, j6, fU, d5, o3, j7, fV, o4, j8, j9, ka, kb int32
	var kc, o5, cl, o6, fW, o7, cX, o8, o9, kd, pa, ke, pb, kf, pc, pd int32
	var aO, cm, kg, kh, pe, ki, pf, fX, pg, cY, ph, pi, kj, pj, kk, pk int32
	var kl, pl, pm, aP, cn, km, pn, kn, po, fY, pp, cZ, pq, pr, ko, ps int32
	var kp, pt, kq, pu, pv, as, bf, d6, kr, pw, px, bg, ks, d7, fZ, kt int32
	var d8, f0, ku, d9, ea, bh, f1, py, f2, pz, pA, f3, c0, c1, kv, bi int32
	var bj, pB, eb, kw, pC, pD, kx, pE, c2, ky, kz, pF, pG, pH, f4, f5 int32
	var ec, ed, ee, ef, pI, pJ, kA, kB, kC, kD, ak, bk, bl, pK, kE, kF int32
	var kG, pL, f6, eg, pM, pN, at, pO, f7, f8, kH, eh, f9, kI, bm, ga int32
	var ei, ej, pP, gb, pQ, pR, gc, c3, c4, kJ, ek, gd, kK, ge, c5, pS int32
	var el, kL, pT, pU, kM, pV, c6, kN, kO, pW, pX, kP, kQ, gf, gg, gh int32
	var pY, pZ, al, aQ, aR, kR, p0, kS, kT, p1, kU, p2, p3, kV, kW, p4 int32
	var kX, p5, p6, aS, co, cp, kY, kZ, p7, p8, k0, k1, p9, aT, cq, cr int32
	var k2, qa, qb, k3, k4, qc, cs, c7, c8, qd, k5, k6, k7, k8, qe, F int32
	var qf, qg, k9, la, lb, lc, em, q, qh, c9, qi, ld, qj, qk, le, ql int32
	var lf, qm, lg, ct, qn, qo, qp, qq, qr, qs, en, P, qt, qu, lh, qv int32
	var li, qw, lj, e, r, qx, qy, lk, qz, ll, qA, lm, cu, cv int32
	var da, qB, db, qC, dc, dd, qD, de int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = lx, lC, mb, mc, md, ml, mq, mO, mP, mQ, m0, m5, nk, nL, nQ, oh
	_, _, _, _, _, _, _, _, _, _, _, _ = ox, oC, o2, o3, o4, pB, pS, p5, p9, qc, qi, qn
	eo = 0
	ln = m.G0
	c = ln - 304
	m.G0 = c
	if l5 != 0 {
		goto bs
	}
bt:
	lo = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gi = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if gi < 0 {
		goto bu
	}
	G = gi >> 5
bv:
	d = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if base.B2i32(l1 == 2)|base.B2i32(3 < uint32(l1)) == 0 {
		goto bw
	}
	gj = -1
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = gj
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 25808856
	gk = base.B2i32(l1 == 4)
	switch l1 - 2 {
	case 0, 2:
		gl = gk
		goto au
	default:
		cw = eo
		z = gj
		K = eo
		gq = gk
		bn = 2147483647
	}
bx:
	gr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = gr
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(gr)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 32
	gs = l4 & 2
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 80
	switch l1 {
	case 0:
		fe = 1
		goto O
	case 1:
		goto by
	case 2:
		goto bz
	case 3:
		e7 = 6
		goto av
	case 4:
		goto bA
	case 5:
		goto bB
	case 6:
		goto bC
	case 7, 9, 11, 13, 15:
		goto bD
	case 8, 10, 12, 14, 16:
		goto bE
	case 17:
		goto bF
	case 18:
		goto bG
	case 19:
		goto bH
	default:
		D = cw
		x = z
		U = K
	}
c:
	if d < x {
		goto bI
	}
	oM = int32(*(*uint16)(unsafe.Add(a, uint32(l1<<1)+uint32(_consts[55]))))
	oN = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+164)) = uint16(oN)
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = c + 224
	if base.B2i32(19 < uint32(l1))|base.B2i32(G <= x) != 0 {
		aO = x
		cm = bn
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = -1
	b5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+300)) = uint8(b5)
	b6 = c + 148
	dU = c + 300
	oO = m.G0
	p = oO - 32
	m.G0 = p
	if dU != 0 {
		goto bJ
	}
bK:
	V = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	oQ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	fC = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if fC < 0 {
		goto bL
	}
	b7 = fC >> 5
bM:
	if b7 <= V {
		goto bN
	}
	if uint32(b7) <= uint32(V) {
		goto bO
	}
	oR = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if fC&2 != 0 {
		goto bP
	}
	fD = oR
bQ:
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(fD+V<<1))))
	if jz&65503 == 90 {
		goto bR
	}
	switch jz - 43 {
	case 0:
		jA = 1
		goto aw
	default:
	case 2:
		goto bS
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = V
	cl = b5
A:
	m.G0 = p + 32
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if o6 != -1 {
		aO = x
		cm = bn
		goto P
	}
	fW = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if fW == G {
		goto ax
	}
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+300)))
	if o7 != 0 {
		goto ax
	}
	if fW <= x {
		aO = x
		cm = bn
		goto P
	}
	cX = c + 160
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(cX)+4)))
	if o8&4 == 0 {
		goto Q
	}
	o9 = *(*int32)(unsafe.Add(a, uint32(cX)+16))
	kd = o9 - 4
	pa = *(*int32)(unsafe.Add(a, uint32(kd)))
	ke = pa - 1
	*(*int32)(unsafe.Add(a, uint32(kd))) = ke
	if ke != 0 {
		goto Q
	}
	pb = *(*int32)(unsafe.Add(a, uint32(cX)+16))
	kf = pb - 4
	if kf == 25542640 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, kf)
	a = m.M
	b = m.StepsLeft
Q:
	pc = 1
	*(*uint16)(unsafe.Add(a, uint32(cX)+4)) = uint16(pc)
	*(*int64)(unsafe.Add(a, uint32(cX)+12)) = 0
	pd = *(*int32)(unsafe.Add(a, uint32(c)+152))
	aO = pd
	cm = cl
P:
	kg = U | oM
	if kg&32|base.B2i32(G <= aO) != 0 {
		aP = aO
		cn = cm
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	kh = -1
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = kh
	pe = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+300)) = uint8(pe)
	m.StepsLeft = b - 1
	ki = Fn10626(m, l0, l2, c+148, c+300)
	a = m.M
	b = m.StepsLeft
	pf = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if pf != kh {
		aP = aO
		cn = cm
		goto R
	}
	fX = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if fX == G {
		goto ay
	}
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+300)))
	if pg != 0 {
		goto ay
	}
	if fX <= aO {
		aP = aO
		cn = cm
		goto R
	}
	cY = c + 160
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(cY)+4)))
	if ph&4 == 0 {
		goto S
	}
	pi = *(*int32)(unsafe.Add(a, uint32(cY)+16))
	kj = pi - 4
	pj = *(*int32)(unsafe.Add(a, uint32(kj)))
	kk = pj - 1
	*(*int32)(unsafe.Add(a, uint32(kj))) = kk
	if kk != 0 {
		goto S
	}
	pk = *(*int32)(unsafe.Add(a, uint32(cY)+16))
	kl = pk - 4
	if kl == 25542640 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, kl)
	a = m.M
	b = m.StepsLeft
S:
	pl = 1
	*(*uint16)(unsafe.Add(a, uint32(cY)+4)) = uint16(pl)
	*(*int64)(unsafe.Add(a, uint32(cY)+12)) = 0
	pm = *(*int32)(unsafe.Add(a, uint32(c)+152))
	aP = pm
	cn = ki
R:
	if kg&64|base.B2i32(G <= aP) != 0 {
		as = aP
		bf = cn
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	km = -1
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = km
	pn = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+300)) = uint8(pn)
	m.StepsLeft = b - 1
	kn = Fn10626(m, l0, l2, c+148, c+300)
	a = m.M
	b = m.StepsLeft
	po = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if po != km {
		as = aP
		bf = cn
		goto T
	}
	fY = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if fY == G {
		goto az
	}
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+300)))
	if pp != 0 {
		goto az
	}
	if fY <= aP {
		as = aP
		bf = cn
		goto T
	}
	cZ = c + 160
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(cZ)+4)))
	if pq&4 == 0 {
		goto U
	}
	pr = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	ko = pr - 4
	ps = *(*int32)(unsafe.Add(a, uint32(ko)))
	kp = ps - 1
	*(*int32)(unsafe.Add(a, uint32(ko))) = kp
	if kp != 0 {
		goto U
	}
	pt = *(*int32)(unsafe.Add(a, uint32(cZ)+16))
	kq = pt - 4
	if kq == 25542640 {
		goto U
	}
	m.StepsLeft = b - 1
	Fn1062(m, kq)
	a = m.M
	b = m.StepsLeft
U:
	pu = 1
	*(*uint16)(unsafe.Add(a, uint32(cZ)+4)) = uint16(pu)
	*(*int64)(unsafe.Add(a, uint32(cZ)+12)) = 0
	pv = *(*int32)(unsafe.Add(a, uint32(c)+152))
	as = pv
	bf = kn
T:
	d6 = 0
	if l4&1 == d6 {
		goto bT
	}
	if G <= as {
		goto bU
	}
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	pw = *(*int32)(unsafe.Add(a, uint32(kr)))
	px = *(*int32)(unsafe.Add(a, uint32(pw)+60))
	m.StepsLeft = b - 1
	bg = m.T0[px].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, kr, l2, d, 118, c+144)
	a = m.M
	b = m.StepsLeft
	ks = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if 0 < ks {
		goto bV
	}
	d7 = -1
	if bg == 0 {
		goto bW
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if fZ == 0 {
		goto bX
	}
	kt = -1
	d8 = *(*int32)(unsafe.Add(a, uint32(fZ)+4))
	if d8 <= 0 {
		bi = d7
		bj = kt
		goto V
	}
	f0 = 0
	if f0 < d8 {
		goto bY
	}
	ku = f0
bZ:
	d9 = f0
	ea = d7
	bh = kt
	f1 = d6
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if d9 < d8 {
		goto b1
	}
	if d <= bh {
		c0 = ea
		c1 = bh
		goto W
	}
	f3 = 0
aA:
	c0 = d9
	c1 = f3 + d
W:
	kv = d9 + 1
	if ku != kv {
		d9 = kv
		ea = c0
		bh = c1
		f1 = f1 + 4
		goto b0
	}
	bi = c0
	bj = c1
V:
	if bj <= as {
		f4 = D
		goto aB
	}
	m.StepsLeft = b - 1
	pB = Fn10631(m, l0, bg, bi, c+160)
	a = m.M
	b = m.StepsLeft
	eb = 0
	if bi < eb {
		c2 = eb
		goto X
	}
	kw = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	pC = *(*int32)(unsafe.Add(a, uint32(kw)+4))
	if pC <= bi {
		c2 = eb
		goto X
	}
	pD = *(*int32)(unsafe.Add(a, uint32(kw)+12))
	kx = *(*int32)(unsafe.Add(a, uint32(pD+bi<<2)))
	if kx == 0 {
		c2 = eb
		goto X
	}
	pE = *(*int32)(unsafe.Add(a, uint32(kx)))
	c2 = pE
X:
	ky = 1
	if base.I32_popcnt(c2) != ky {
		goto b2
	}
	kz = 2147483647
	switch base.I32_ctz(c2) - 1 {
	case 0, 3:
		ec = D
		ed = bj
		ee = ky
		ef = kz
		goto Y
	case 1, 4:
		goto b3
	default:
	}
b2:
	ec = D
	ed = bj
	ee = 0
	ef = 2147483647
Y:
	pI = *(*int32)(unsafe.Add(a, uint32(bg)))
	pJ = *(*int32)(unsafe.Add(a, uint32(pI)+4))
	m.StepsLeft = b - 1
	m.T0[pJ].(func(*base.Module, int32))(m, bg)
	a = m.M
	b = m.StepsLeft
	kA = ec
	kB = ed
	kC = ee
	kD = ef
b4:
	if 0 < ks {
		P = kA
		goto d
	}
	ak = kB
	bk = kC
	bl = kD
b5:
	if base.B2i32(gs == 0)|base.B2i32(l1 == 4)|base.B2i32(G <= ak) != 0 {
		al = ak
		aQ = bk
		aR = bl
		goto h
	}
	pK = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if 0 < pK {
		al = ak
		aQ = bk
		aR = bl
		goto h
	}
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+836))
	if kE == 0 {
		goto b6
	}
	f6 = kE
b7:
	eg = 0
	pM = *(*int32)(unsafe.Add(a, uint32(f6)))
	pN = *(*int32)(unsafe.Add(a, uint32(pM)+60))
	m.StepsLeft = b - 1
	at = m.T0[pN].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f6, l2, d, 118, c+144)
	a = m.M
	b = m.StepsLeft
	pO = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if pO <= eg {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	if at == 0 {
		P = eg
		goto d
	}
	pW = *(*int32)(unsafe.Add(a, uint32(at)))
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+4))
	m.StepsLeft = b - 1
	m.T0[pX].(func(*base.Module, int32))(m, at)
	a = m.M
	b = m.StepsLeft
	P = eg
d:
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25837860
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	if qt&4 == 0 {
		e = c
		r = P
		goto a
	}
	qu = *(*int32)(unsafe.Add(a, uint32(c)+176))
	lh = qu - 4
	qv = *(*int32)(unsafe.Add(a, uint32(lh)))
	li = qv - 1
	*(*int32)(unsafe.Add(a, uint32(lh))) = li
	if li != 0 {
		e = c
		r = P
		goto a
	}
	qw = *(*int32)(unsafe.Add(a, uint32(c)+176))
	lj = qw - 4
	if lj == 25542640 {
		e = c
		r = P
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, lj)
	a = m.M
	b = m.StepsLeft
	e = c
	r = P
a:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25837860
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if qx&4 == 0 {
		cu = e
		cv = r
		goto p
	}
	qy = *(*int32)(unsafe.Add(a, uint32(e)+32))
	lk = qy - 4
	qz = *(*int32)(unsafe.Add(a, uint32(lk)))
	ll = qz - 1
	*(*int32)(unsafe.Add(a, uint32(lk))) = ll
	if ll != 0 {
		cu = e
		cv = r
		goto p
	}
	qA = *(*int32)(unsafe.Add(a, uint32(e)+32))
	lm = qA - 4
	if lm == 25542640 {
		cu = e
		cv = r
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, lm)
	a = m.M
	b = m.StepsLeft
	cu = e
	cv = r
p:
	m.G0 = cu + 304
	m.StepsLeft = b
	return cv
bs:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 0
	goto bt
bu:
	G = lo
	goto bv
i:
	if aH != 0 {
		goto b9
	}
ca:
	if b3 == 0 {
		e = c
		r = a8
		goto a
	}
	D = a8
	x = b2
	U = K
	goto c
Z:
	bZ = 1
	if base.B2i32(gs == 0)|(gq^bZ) != 0 {
		a8 = fp
		b2 = af
		b3 = bZ
		goto i
	}
	i8 = 0
	fq = c + 144
	n9 = *(*int32)(unsafe.Add(a, uint32(fq)))
	if i8 < n9 {
		fr = i8
		goto aC
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+836))
	if i9 != 0 {
		fr = i9
		goto aC
	}
	m.StepsLeft = b - 1
	ja = Fn1061(m, 44)
	a = m.M
	b = m.StepsLeft
	if ja == 0 {
		goto cb
	}
	m.StepsLeft = b - 1
	jb = Fn10730(m, ja, l0+76)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = jb
	fr = jb
aC:
	b0 = fr
cc:
	ob = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if 0 < ob {
		a8 = b0
		b2 = af
		b3 = bZ
		goto i
	}
	oc = *(*int32)(unsafe.Add(a, uint32(b0)))
	od = *(*int32)(unsafe.Add(a, uint32(oc)+60))
	m.StepsLeft = b - 1
	b1 = m.T0[od].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, b0, l2, d, e7, fq)
	a = m.M
	b = m.StepsLeft
	oe = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if 0 < oe {
		goto cd
	}
	if b1 == 0 {
		goto ce
	}
	cO = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	if cO == 0 {
		dQ = b0
		dR = af
		dS = bZ
		goto aa
	}
	dN = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if dN <= 0 {
		goto cf
	}
	fs = 0
	if fs < dN {
		goto cg
	}
	jd = fs
ch:
	dO = 0
	cP = af
	ft = fs
	je = -1
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jf = 0
	if dN <= dO {
		fu = jf
		goto aD
	}
	of = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	jg = *(*int32)(unsafe.Add(a, uint32(of+ft)))
	if jg == 0 {
		fu = jf
		goto aD
	}
	og = *(*int32)(unsafe.Add(a, uint32(jg)+68))
	fu = og
aD:
	cQ = d + fu
	oh = base.B2i32(cP < cQ)
	if cP < cQ {
		goto cj
	}
	fv = cP
ck:
	if cP < cQ {
		goto cl
	}
	fw = je
cm:
	fx = dO + 1
	if jd != fx {
		dO = fx
		cP = fv
		ft = ft + 4
		je = fw
		goto ci
	}
	jh = fx
	fy = fv
	ji = cQ
	cR = fw
cn:
	if cR < 0 {
		dQ = jh
		dR = fy
		dS = bZ
		goto aa
	}
	if l5 != 0 {
		goto co
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ji
	m.StepsLeft = b - 1
	om = Fn10631(m, l0, b1, cR, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	on = Fn10582(m, om)
	a = m.M
	b = m.StepsLeft
	dQ = on
	dR = fy
	dS = 0
aa:
	oo = *(*int32)(unsafe.Add(a, uint32(b1)))
	op = *(*int32)(unsafe.Add(a, uint32(oo)+4))
	m.StepsLeft = b - 1
	m.T0[op].(func(*base.Module, int32))(m, b1)
	a = m.M
	b = m.StepsLeft
	a8 = dQ
	b2 = dR
	b3 = dS
	goto i
aE:
	if cN < 0 {
		fp = i2
		af = i3
		goto Z
	}
	if l5 != 0 {
		goto cq
	}
cr:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = i4
	m.StepsLeft = b - 1
	n5 = Fn10631(m, l0, aH, cN, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n6 = Fn10582(m, n5)
	a = m.M
	b = m.StepsLeft
	n7 = *(*int32)(unsafe.Add(a, uint32(aH)))
	n8 = *(*int32)(unsafe.Add(a, uint32(n7)+4))
	m.StepsLeft = b - 1
	m.T0[n8].(func(*base.Module, int32))(m, aH)
	a = m.M
	b = m.StepsLeft
	e = c
	r = n6
	goto a
cs:
	D = gH
	x = z
	U = K | 64
	goto c
bH:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	nz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if nz&4 == 0 {
		goto ab
	}
	nA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iE = nA - 4
	nB = *(*int32)(unsafe.Add(a, uint32(iE)))
	iF = nB - 1
	*(*int32)(unsafe.Add(a, uint32(iE))) = iF
	if iF != 0 {
		goto ab
	}
	nC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	iG = nC - 4
	if iG == 25542640 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, iG)
	a = m.M
	b = m.StepsLeft
ab:
	nD = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(nD)
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	iH = 0
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = iH
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	nE = *(*int32)(unsafe.Add(a, uint32(fg)))
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+60))
	m.StepsLeft = b - 1
	bX = m.T0[nF].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, fg, l2, d, 64, c+300)
	a = m.M
	b = m.StepsLeft
	nG = *(*int32)(unsafe.Add(a, uint32(c)+300))
	if nG <= iH {
		goto ct
	}
	i0 = fg
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = d
	i1 = i0
cv:
	if bX != 0 {
		goto cw
	}
cx:
	nY = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if nY != -1 {
		D = i1
		x = z
		U = K
		goto c
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = nZ
	m.StepsLeft = b - 1
	n0 = Fn10582(m, c+16)
	a = m.M
	b = m.StepsLeft
	e = c
	r = n0
	goto a
bG:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	iD = -1
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = iD
	m.StepsLeft = b - 1
	nv = Fn10630(m, l2, c+148, c+16)
	a = m.M
	b = m.StepsLeft
	nw = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if nw != iD {
		D = cw
		x = z
		U = K
		goto c
	}
	nx = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = nx
	m.StepsLeft = b - 1
	ny = Fn10582(m, nv)
	a = m.M
	b = m.StepsLeft
	e = c
	r = ny
	goto a
bF:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	iC = -1
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = iC
	m.StepsLeft = b - 1
	nr = Fn10629(m, l2, c+148, c+16)
	a = m.M
	b = m.StepsLeft
	ns = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if ns != iC {
		D = cw
		x = z
		U = K
		goto c
	}
	nt = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = nt
	m.StepsLeft = b - 1
	nu = Fn10582(m, nr)
	a = m.M
	b = m.StepsLeft
	e = c
	r = nu
	goto a
O:
	iz = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if iz == 0 {
		goto cy
	}
	iB = iz
cz:
	nm = *(*int32)(unsafe.Add(a, uint32(iB)+4))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)))
	m.StepsLeft = b - 1
	ff = Fn10652(m, nn, l2, d, fe, c+16, c+224, c+144)
	a = m.M
	b = m.StepsLeft
	no = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if no <= 0 {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	e = c
	r = 0
	goto a
bz:
	fe = 5
	goto O
by:
	fe = 3
	goto O
av:
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	nf = *(*int32)(unsafe.Add(a, uint32(cJ)))
	ng = *(*int32)(unsafe.Add(a, uint32(nf)+60))
	m.StepsLeft = b - 1
	aH = m.T0[ng].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, cJ, l2, d, e7, c+144)
	a = m.M
	b = m.StepsLeft
	nh = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if 0 < nh {
		goto cC
	}
	if aH == 0 {
		fp = cJ
		af = z
		goto Z
	}
	cK = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	if cK == 0 {
		fp = cJ
		af = z
		goto Z
	}
	dG = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if dG <= 0 {
		goto cD
	}
	e8 = 0
	if e8 < dG {
		goto cE
	}
	iv = e8
cF:
	dH = 0
	cL = z
	iw = -1
	e9 = e8
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ix = 0
	if dG <= dH {
		fa = ix
		goto aF
	}
	ni = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	iy = *(*int32)(unsafe.Add(a, uint32(ni+e9)))
	if iy == 0 {
		fa = ix
		goto aF
	}
	nj = *(*int32)(unsafe.Add(a, uint32(iy)+68))
	fa = nj
aF:
	cM = d + fa
	nk = base.B2i32(cL < cM)
	if cL < cM {
		goto cH
	}
	fb = cL
cI:
	if cL < cM {
		goto cJ
	}
	fc = iw
cK:
	fd = dH + 1
	if fd != iv {
		dH = fd
		cL = fb
		iw = fc
		e9 = e9 + 4
		goto cG
	}
	i2 = fd
	i3 = fb
	cN = fc
	i4 = cM
	goto aE
bA:
	e7 = 48
	goto av
bE:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = -1
	bG = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+300)) = uint8(bG)
	bH = c + 148
	dt = c + 300
	mA = m.G0
	l = mA - 32
	m.G0 = l
	if dt != 0 {
		goto cL
	}
cM:
	S = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	mC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	eM = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if eM < 0 {
		goto cN
	}
	bI = eM >> 5
cO:
	if bI <= S {
		goto cP
	}
	if uint32(bI) <= uint32(S) {
		goto cQ
	}
	mD = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if eM&2 != 0 {
		goto cR
	}
	eN = mD
cS:
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(eN+S<<1))))
	if hB&65503 == 90 {
		goto cT
	}
	switch hB - 43 {
	case 0:
		hC = 1
		goto aG
	default:
	case 2:
		goto cU
	}
cQ:
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = S
	aG = bG
B:
	m.G0 = l + 32
	mS = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if mS != -1 {
		D = aG
		x = z
		U = K
		goto c
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+300)))
	if mT == 0 {
		D = aG
		x = z
		U = K
		goto c
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = mU
	if aG == 0 {
		goto cV
	}
	m.StepsLeft = b - 1
	ne = Fn10824(m, aG)
	a = m.M
	b = m.StepsLeft
	e = c
	r = ne
	goto a
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = -1
	bp = c + 148
	cy = 0
	lS = m.G0
	j = lS - 32
	m.G0 = j
	Q = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	lT = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	er = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if er < 0 {
		goto cW
	}
	bq = er >> 5
cX:
	if bq <= Q {
		goto cY
	}
	if uint32(bq) <= uint32(Q) {
		goto cZ
	}
	lU = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if er&2 != 0 {
		goto c0
	}
	es = lU
c1:
	gK = int32(*(*uint16)(unsafe.Add(a, uint32(es+Q<<1))))
	if gK&65503 == 90 {
		goto c2
	}
	switch gK - 43 {
	case 0:
		gL = 1
		goto aH
	default:
	case 2:
		goto c3
	}
cZ:
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = Q
	bE = cy
C:
	m.G0 = j + 32
	me = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if me != -1 {
		D = cw
		x = z
		U = K
		goto c
	}
	mf = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = mf
	if bE == 0 {
		goto c4
	}
	m.StepsLeft = b - 1
	mz = Fn10824(m, bE)
	a = m.M
	b = m.StepsLeft
	e = c
	r = mz
	goto a
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	gI = -1
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = gI
	m.StepsLeft = b - 1
	gJ = Fn10626(m, l0, l2, c+148, 0)
	a = m.M
	b = m.StepsLeft
	lP = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if lP == gI {
		goto c5
	}
	D = gJ
	x = z
	U = K | 32
	goto c
bB:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	gG = -1
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = gG
	m.StepsLeft = b - 1
	gH = Fn10626(m, l0, l2, c+148, 0)
	a = m.M
	b = m.StepsLeft
	lM = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if lM != gG {
		goto cs
	}
	lN = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = lN
	m.StepsLeft = b - 1
	lO = Fn10627(m, gH)
	a = m.M
	b = m.StepsLeft
	e = c
	r = lO
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ep
	if df == 0 {
		goto c6
	}
	m.StepsLeft = b - 1
	lL = Fn10824(m, df)
	a = m.M
	b = m.StepsLeft
	cu = c
	cv = lL
	goto p
au:
	lp = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(lp)
	gm = -1
	m.StepsLeft = b - 1
	df = Fn10626(m, l0, l2, c+148, c+80)
	a = m.M
	b = m.StepsLeft
	lq = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if lq == gm {
		goto c7
	}
	gn = gm
	gp = 2147483647
c8:
	cw = df
	z = gn
	K = 96
	gq = gl
	bn = gp
	goto bx
bw:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 25808856
	gl = eo
	goto au
c7:
	ep = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if ep == G {
		goto aI
	}
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+80)))
	if lr != 0 {
		goto aI
	}
	gn = ep
	gp = df
	goto c8
c6:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 25906960
	ls = 232
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(ls)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 0
	gt = c + 224
	m.StepsLeft = b - 1
	gu = Fn10583(m, gt, c+160)
	a = m.M
	b = m.StepsLeft
	if gu != 0 {
		eq = gu
		goto aJ
	}
	lt = m.G0
	A = lt - 80
	m.G0 = A
	m.StepsLeft = b - 1
	lu = Fn10585(m, gt, A+76, A+72, A+68, A - -64)
	a = m.M
	b = m.StepsLeft
	if lu == 0 {
		goto c9
	}
	lv = 2
	*(*uint16)(unsafe.Add(a, uint32(A)+4)) = uint16(lv)
	*(*int32)(unsafe.Add(a, uint32(A))) = 25837860
	gv = *(*int32)(unsafe.Add(a, uint32(A)+72))
	gw = *(*int32)(unsafe.Add(a, uint32(A)+68))
	gx = *(*int32)(unsafe.Add(a, uint32(A)+64))
	gy = *(*int32)(unsafe.Add(a, uint32(A)+76))
	m.StepsLeft = b - 1
	dg = Fn10586(m, gv, gw, gx, int32(uint32(gy)>>31), A)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	i = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if i != 0 {
		goto da
	}
db:
	*(*int32)(unsafe.Add(a, uint32(dg))) = 25837860
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	if ly&4 == 0 {
		bo = i
		goto D
	}
	lz = *(*int32)(unsafe.Add(a, uint32(dg)+16))
	gA = lz - 4
	lA = *(*int32)(unsafe.Add(a, uint32(gA)))
	gB = lA - 1
	*(*int32)(unsafe.Add(a, uint32(gA))) = gB
	if gB != 0 {
		bo = i
		goto D
	}
	lB = *(*int32)(unsafe.Add(a, uint32(dg)+16))
	gC = lB - 4
	if gC == 25542640 {
		bo = i
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, gC)
	a = m.M
	b = m.StepsLeft
	bo = i
D:
	m.G0 = A + 80
	if bo != 0 {
		eq = bo
		goto aJ
	}
	m.StepsLeft = b - 1
	lC = Fn10578(m)
	a = m.M
	b = m.StepsLeft
	lD = 25957880
	lE = *(*int32)(unsafe.Add(a, _consts[56]))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)+48))
	m.StepsLeft = b - 1
	lG = m.T0[lF].(func(*base.Module, int32) int32)(m, lD)
	a = m.M
	b = m.StepsLeft
	eq = lG
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 25837860
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+228)))
	if lH&4 == 0 {
		goto ac
	}
	lI = *(*int32)(unsafe.Add(a, uint32(c)+240))
	gD = lI - 4
	lJ = *(*int32)(unsafe.Add(a, uint32(gD)))
	gE = lJ - 1
	*(*int32)(unsafe.Add(a, uint32(gD))) = gE
	if gE != 0 {
		goto ac
	}
	lK = *(*int32)(unsafe.Add(a, uint32(c)+240))
	gF = lK - 4
	if gF == 25542640 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, gF)
	a = m.M
	b = m.StepsLeft
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25906960
	cu = c
	cv = eq
	goto p
c9:
	bo = 0
	goto D
da:
	lw = 2
	*(*uint16)(unsafe.Add(a, uint32(i)+8)) = uint16(lw)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(i))) = 25906288
	cx = 0
	m.StepsLeft = b - 1
	lx = Fn8750(m, i+4, dg, cx)
	a = m.M
	b = m.StepsLeft
	da = 0
	*(*int64)(unsafe.Add(a, uint32(i)+88)) = da
	*(*uint8)(unsafe.Add(a, uint32(i)+70)) = uint8(cx)
	*(*uint16)(unsafe.Add(a, uint32(i)+68)) = uint16(cx)
	*(*int32)(unsafe.Add(a, uint32(i))) = 25903012
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = da
	*(*int64)(unsafe.Add(a, uint32(i)+79)) = da
	*(*int64)(unsafe.Add(a, uint32(i)+120)) = da
	*(*uint8)(unsafe.Add(a, uint32(i)+116)) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(i)+112)) = 3600000
	*(*int64)(unsafe.Add(a, uint32(i)+104)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(i)+100)) = uint8(cx)
	*(*int64)(unsafe.Add(a, uint32(i)+128)) = da
	gz = 60
	*(*int32)(unsafe.Add(a, uint32(i)+96)) = gy * ((gv*gz+gw)*gz + gx) * 1000
	goto db
c5:
	lQ = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = lQ
	m.StepsLeft = b - 1
	lR = Fn10627(m, gJ)
	a = m.M
	b = m.StepsLeft
	e = c
	r = lR
	goto a
cW:
	bq = lT
	goto cX
cY:
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = Q
	bE = cy
	goto C
aH:
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = 0
	lV = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = lV
	qB = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(j))) = qB
	dh = Q + 1
	if bq <= dh {
		goto ad
	}
	gM = 2
	br = cy
	di = Q + gM
	et = Q<<1 + es + gM
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bq) <= uint32(di-1) {
		gP = 65535
		goto aK
	}
	gN = int32(*(*uint16)(unsafe.Add(a, uint32(et))))
	if gN != 58 {
		gP = gN
		goto aK
	}
	if br == 0 {
		goto dd
	}
	gO = j + br<<2
	lX = *(*int32)(unsafe.Add(a, uint32(gO)))
	if lX != -1 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(gO))) = 0
	dj = br
aL:
	if bq <= di {
		goto E
	}
	if dj < 3 {
		br = dj
		di = di + 1
		et = et + 2
		goto dc
	}
E:
	cz = *(*int32)(unsafe.Add(a, uint32(j)))
	if cz == 0 {
		goto ad
	}
	ew = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if 24 <= ew {
		goto de
	}
	ex = ew * 3600000
	l6 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if l6 != 2 {
		bs = cz
		bt = ex
		goto q
	}
	gU = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if 59 < gU {
		bs = cz
		bt = ex
		goto q
	}
	gV = cz + 3
	ey = gU*60000 + ex
	l7 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if l7 != 2 {
		goto df
	}
	gW = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if 59 < gW {
		goto dg
	}
	bs = cz + 6
	bt = gW*1000 + ey
q:
	au = bs + dh
	dk = bt
dh:
	if au-Q <= 3 {
		goto di
	}
	hm = dk
	hn = au
dj:
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = hn
	bE = hm * gL
	goto C
c3:
	gL = -1
	goto aH
c0:
	es = l2 + 6
	goto c1
c2:
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = Q + 1
	bE = cy
	goto C
ad:
	gX = -1
	if dh == gX {
		au = gX
		dk = cy
		goto dh
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+8)) = Q
	bE = 0
	goto C
aK:
	gQ = br << 2
	gR = j + gQ
	eu = *(*int32)(unsafe.Add(a, uint32(gR)))
	if eu == -1 {
		goto E
	}
	gS = gP - 48
	if 10 <= uint32(gS&65535) {
		goto dk
	}
	ev = gS
dl:
	if ev < 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = eu + 1
	gT = j + 16 + gQ
	lY = *(*int32)(unsafe.Add(a, uint32(gT)))
	*(*int32)(unsafe.Add(a, uint32(gT))) = lY*10 + ev
	dj = br + base.B2i32(0 < eu)
	goto aL
dd:
	lW = *(*int32)(unsafe.Add(a, uint32(j)))
	if lW != 0 {
		dj = 0
		goto aL
	}
	goto ad
dk:
	ev = -1
	goto dl
de:
	lZ = base.I32_div_u_s(ew, int32(10))
	bs = 1
	bt = lZ * 3600000
	goto q
df:
	bs = gV
	bt = ey
	goto q
dg:
	bs = gV
	bt = ey
	goto q
di:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = dh
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 25808856
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = -1
	f = 0
	dl = j + 16
	R = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	l8 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	gY = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	gZ = base.I32_extend16_s(gY)
	if gZ < f {
		goto dm
	}
	H = gZ >> 5
dn:
	if base.B2i32(H <= R)|base.B2i32(uint32(H) <= uint32(R)) != 0 {
		goto aM
	}
	l9 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if gY&2 != 0 {
		goto do
	}
	aU = l9
dp:
	ma = int32(*(*uint16)(unsafe.Add(a, uint32(aU+R<<1))))
	g0 = ma - 48
	if 10 <= uint32(g0&65535) {
		goto dq
	}
	v = g0
dr:
	if v < 0 {
		goto aM
	}
	ez = R + 1
	if base.B2i32(H <= ez)|base.B2i32(uint32(H) <= uint32(ez)) != 0 {
		goto aN
	}
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(aU+ez<<1))))
	if uint32((g1-58)&65535) < 65526 {
		goto aN
	}
	av = g1 - 48
	eA = 2
	eB = R + eA
	if base.B2i32(H <= eB)|base.B2i32(uint32(H) <= uint32(eB)) != 0 {
		X = av
		s = eA
		Y = f
		Z = f
		am = f
		aa = f
		goto e
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(aU+eB<<1))))
	if uint32((g2-58)&65535) < 65526 {
		X = av
		s = eA
		Y = f
		Z = f
		am = f
		aa = f
		goto e
	}
	bu = g2 - 48
	eC = 3
	eD = R + eC
	if base.B2i32(H <= eD)|base.B2i32(uint32(H) <= uint32(eD)) != 0 {
		X = av
		s = eC
		Y = bu
		Z = f
		am = f
		aa = f
		goto e
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(aU+eD<<1))))
	if uint32((g3-58)&65535) < 65526 {
		X = av
		s = eC
		Y = bu
		Z = f
		am = f
		aa = f
		goto e
	}
	dm = g3 - 48
	eE = 4
	eF = R + eE
	if base.B2i32(H <= eF)|base.B2i32(uint32(H) <= uint32(eF)) != 0 {
		X = av
		s = eE
		Y = bu
		Z = f
		am = f
		aa = dm
		goto e
	}
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(aU+eF<<1))))
	if uint32((g4-58)&65535) < 65526 {
		X = av
		s = eE
		Y = bu
		Z = f
		am = f
		aa = dm
		goto e
	}
	g5 = g4 - 48
	g6 = 5
	eG = R + g6
	if base.B2i32(H <= eG)|base.B2i32(uint32(H) <= uint32(eG)) != 0 {
		X = av
		s = g6
		Y = bu
		Z = g5
		am = f
		aa = dm
		goto e
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(aU+eG<<1))))
	mb = base.B2i32(uint32((dn-58)&65535) < 65526)
	if uint32((dn-58)&65535) < 65526 {
		goto ds
	}
	g7 = dn - 48
dt:
	if uint32((dn-58)&65535) < 65526 {
		goto du
	}
	g8 = 6
dv:
	X = av
	s = g8
	Y = bu
	Z = g5
	am = g7
	aa = dm
e:
	cA = 10
	eH = aa*cA + Z
	aw = X*cA + Y
	g9 = Z*cA + am
	bv = Y*cA + aa
	L = v*cA + X
	an = 0
	switch s - 1 {
	case 0:
		goto dw
	case 1:
		goto dx
	case 2:
		goto dy
	case 3:
		goto dz
	case 4:
		goto dA
	case 5:
		goto dB
	default:
		ax = an
		ay = an
		az = an
	}
j:
	if base.B2i32(23 < ax)|base.B2i32(59 < ay)|base.B2i32(60 <= az) == 0 {
		goto dC
	}
	if uint32(s) < 2 {
		goto k
	}
	aV = 0
	switch s - 2 {
	case 0:
		goto dD
	case 1:
		goto dE
	case 2:
		goto dF
	case 3:
		goto dG
	case 4:
		goto dH
	case 5:
		goto dI
	default:
		aW = aV
		aX = aV
		aY = aV
	}
r:
	if base.B2i32(23 < aW)|base.B2i32(59 < aX)|base.B2i32(60 <= aY) == 0 {
		goto dJ
	}
	aZ = 0
	hb = s - 2
	switch hb {
	case 0:
		goto k
	case 1:
		goto dK
	case 2:
		goto dL
	case 3:
		goto dM
	case 4:
		goto dN
	case 5:
		goto dO
	default:
		bw = aZ
		bx = aZ
		by = aZ
	}
F:
	if base.B2i32(base.B2i32(23 < bw)|base.B2i32(59 < bx) == 0)&base.B2i32(by < 60) != 0 {
		bA = bw
		bB = bx
		bC = by
		bD = hb
		goto s
	}
	if uint32(s) < 4 {
		goto k
	}
	bz = 0
	switch s - 4 {
	case 0:
		goto dP
	case 1:
		goto dQ
	case 2:
		goto dR
	case 3:
		goto dS
	default:
		cB = bz
		cC = bz
	}
ae:
	if base.B2i32(23 < cB)|base.B2i32(59 < cC) == 0 {
		goto dT
	}
	eI = 0
	he = s - 4
	switch he {
	case 0:
		goto k
	case 1:
		goto dU
	case 2:
		goto dV
	case 3:
		goto dW
	default:
		do = eI
		dp = eI
	}
aO:
	if base.B2i32(23 < do)|base.B2i32(59 < dp) == 0 {
		bA = do
		bB = dp
		bC = bz
		bD = he
		goto s
	}
	if uint32(s) < 6 {
		goto k
	}
	hg = 0
	switch s - 6 {
	case 0:
		goto dX
	case 1:
		goto dY
	default:
		dq = hg
	}
aP:
	if 23 < dq {
		goto k
	}
	bA = dq
	bB = hg
	bC = bz
	bD = s - 5
s:
	*(*int32)(unsafe.Add(a, uint32(dl)+4)) = R + bD
	hh = 60
	eJ = ((bA*hh+bB)*hh + bC) * 1000
aQ:
	dr = *(*int32)(unsafe.Add(a, uint32(j)+20))
	mc = base.B2i32(au < dr)
	if au < dr {
		goto dZ
	}
	hi = dk
d0:
	eK = *(*int32)(unsafe.Add(a, uint32(j)+24))
	md = base.B2i32(eK == -1)
	if eK == -1 {
		goto d1
	}
	hj = dk
d2:
	if au < dr {
		goto d3
	}
	hk = au
d4:
	if eK == -1 {
		goto d5
	}
	hl = au
d6:
	hm = hj
	hn = hl
	goto dj
aN:
	X = 0
	s = 1
	Y = f
	Z = f
	am = f
	aa = f
	goto e
aM:
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = R
	eJ = 0
	goto aQ
dm:
	H = l8
	goto dn
do:
	aU = l2 + 6
	goto dp
dq:
	v = -1
	goto dr
ds:
	g7 = 0
	goto dt
du:
	g8 = 5
	goto dv
dB:
	ax = L
	ay = bv
	az = g9
	goto j
dA:
	ax = v
	ay = aw
	az = eH
	goto j
dz:
	ax = L
	ay = bv
	az = an
	goto j
dy:
	ax = v
	ay = aw
	az = an
	goto j
dx:
	ax = L
	ay = an
	az = an
	goto j
dw:
	ax = v
	ay = an
	az = an
	goto j
k:
	*(*int32)(unsafe.Add(a, uint32(dl)+8)) = R
	eJ = 0
	goto aQ
dC:
	bA = ax
	bB = ay
	bC = az
	bD = s
	goto s
aR:
	aW = ha
	aX = aV
	aY = aV
	goto r
dD:
	ha = v
	goto aR
dE:
	ha = L
	goto aR
dF:
	aW = v
	aX = aw
	aY = aV
	goto r
dG:
	aW = L
	aX = bv
	aY = aV
	goto r
dH:
	aW = v
	aX = aw
	aY = eH
	goto r
dI:
	aW = L
	aX = bv
	aY = g9
	goto r
dJ:
	bA = aW
	bB = aX
	bC = aY
	bD = s - 1
	goto s
aS:
	bw = hc
	bx = aZ
	by = aZ
	goto F
dK:
	hc = v
	goto aS
dL:
	hc = L
	goto aS
dM:
	bw = v
	bx = aw
	by = aZ
	goto F
dN:
	bw = L
	bx = bv
	by = aZ
	goto F
dO:
	bw = v
	bx = aw
	by = eH
	goto F
aT:
	cB = hd
	cC = bz
	goto ae
dP:
	hd = v
	goto aT
dQ:
	hd = L
	goto aT
dR:
	cB = v
	cC = aw
	goto ae
dS:
	cB = L
	cC = bv
	goto ae
dT:
	bA = cB
	bB = cC
	bC = bz
	bD = s - 3
	goto s
aU:
	do = hf
	dp = eI
	goto aO
dU:
	hf = v
	goto aU
dV:
	hf = L
	goto aU
dW:
	do = v
	dp = aw
	goto aO
dX:
	dq = v
	goto aP
dY:
	dq = L
	goto aP
dZ:
	hi = eJ
	goto d0
d1:
	hj = hi
	goto d2
d3:
	hk = dr
	goto d4
d5:
	hl = hk
	goto d6
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 25906960
	mg = 232
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(mg)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 0
	ho = c + 224
	m.StepsLeft = b - 1
	hp = Fn10583(m, ho, c+160)
	a = m.M
	b = m.StepsLeft
	if hp != 0 {
		eL = hp
		goto aV
	}
	mh = m.G0
	B = mh - 80
	m.G0 = B
	m.StepsLeft = b - 1
	mi = Fn10585(m, ho, B+76, B+72, B+68, B - -64)
	a = m.M
	b = m.StepsLeft
	if mi == 0 {
		goto d7
	}
	mj = 2
	*(*uint16)(unsafe.Add(a, uint32(B)+4)) = uint16(mj)
	*(*int32)(unsafe.Add(a, uint32(B))) = 25837860
	hq = *(*int32)(unsafe.Add(a, uint32(B)+72))
	hr = *(*int32)(unsafe.Add(a, uint32(B)+68))
	hs = *(*int32)(unsafe.Add(a, uint32(B)+64))
	ht = *(*int32)(unsafe.Add(a, uint32(B)+76))
	m.StepsLeft = b - 1
	ds = Fn10586(m, hq, hr, hs, int32(uint32(ht)>>31), B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	k = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto d8
	}
d9:
	*(*int32)(unsafe.Add(a, uint32(ds))) = 25837860
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if mm&4 == 0 {
		bF = k
		goto G
	}
	mn = *(*int32)(unsafe.Add(a, uint32(ds)+16))
	hv = mn - 4
	mo = *(*int32)(unsafe.Add(a, uint32(hv)))
	hw = mo - 1
	*(*int32)(unsafe.Add(a, uint32(hv))) = hw
	if hw != 0 {
		bF = k
		goto G
	}
	mp = *(*int32)(unsafe.Add(a, uint32(ds)+16))
	hx = mp - 4
	if hx == 25542640 {
		bF = k
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, hx)
	a = m.M
	b = m.StepsLeft
	bF = k
G:
	m.G0 = B + 80
	if bF != 0 {
		eL = bF
		goto aV
	}
	m.StepsLeft = b - 1
	mq = Fn10578(m)
	a = m.M
	b = m.StepsLeft
	mr = 25957880
	ms = *(*int32)(unsafe.Add(a, _consts[56]))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+48))
	m.StepsLeft = b - 1
	mu = m.T0[mt].(func(*base.Module, int32) int32)(m, mr)
	a = m.M
	b = m.StepsLeft
	eL = mu
aV:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 25837860
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+228)))
	if mv&4 == 0 {
		goto af
	}
	mw = *(*int32)(unsafe.Add(a, uint32(c)+240))
	hy = mw - 4
	mx = *(*int32)(unsafe.Add(a, uint32(hy)))
	hz = mx - 1
	*(*int32)(unsafe.Add(a, uint32(hy))) = hz
	if hz != 0 {
		goto af
	}
	my = *(*int32)(unsafe.Add(a, uint32(c)+240))
	hA = my - 4
	if hA == 25542640 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1062(m, hA)
	a = m.M
	b = m.StepsLeft
af:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25906960
	e = c
	r = eL
	goto a
d7:
	bF = 0
	goto G
d8:
	mk = 2
	*(*uint16)(unsafe.Add(a, uint32(k)+8)) = uint16(mk)
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(k))) = 25906288
	cD = 0
	m.StepsLeft = b - 1
	ml = Fn8750(m, k+4, ds, cD)
	a = m.M
	b = m.StepsLeft
	db = 0
	*(*int64)(unsafe.Add(a, uint32(k)+88)) = db
	*(*uint8)(unsafe.Add(a, uint32(k)+70)) = uint8(cD)
	*(*uint16)(unsafe.Add(a, uint32(k)+68)) = uint16(cD)
	*(*int32)(unsafe.Add(a, uint32(k))) = 25903012
	*(*int64)(unsafe.Add(a, uint32(k)+72)) = db
	*(*int64)(unsafe.Add(a, uint32(k)+79)) = db
	*(*int64)(unsafe.Add(a, uint32(k)+120)) = db
	*(*uint8)(unsafe.Add(a, uint32(k)+116)) = uint8(cD)
	*(*int32)(unsafe.Add(a, uint32(k)+112)) = 3600000
	*(*int64)(unsafe.Add(a, uint32(k)+104)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(k)+100)) = uint8(cD)
	*(*int64)(unsafe.Add(a, uint32(k)+128)) = db
	hu = 60
	*(*int32)(unsafe.Add(a, uint32(k)+96)) = ht * ((hq*hu+hr)*hu + hs) * 1000
	goto d9
cL:
	mB = 0
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(mB)
	goto cM
cN:
	bI = mC
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = S
	aG = bG
	goto B
aG:
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = 0
	mE = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = mE
	qC = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(l))) = qC
	du = S + 1
	if bI <= du {
		goto ag
	}
	hD = 2
	bJ = bG
	dv = S + hD
	eO = S<<1 + eN + hD
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bI) <= uint32(dv-1) {
		hG = 65535
		goto aW
	}
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(eO))))
	if hE != 58 {
		hG = hE
		goto aW
	}
	if bJ == 0 {
		goto eb
	}
	hF = l + bJ<<2
	mG = *(*int32)(unsafe.Add(a, uint32(hF)))
	if mG != -1 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(hF))) = 0
	dw = bJ
aX:
	if bI <= dv {
		goto H
	}
	if dw < 3 {
		bJ = dw
		dv = dv + 1
		eO = eO + 2
		goto ea
	}
H:
	cE = *(*int32)(unsafe.Add(a, uint32(l)))
	if cE == 0 {
		goto ag
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if 24 <= eR {
		goto ec
	}
	eS = eR * 3600000
	mJ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if mJ != 2 {
		bK = cE
		bL = eS
		goto t
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if 59 < hL {
		bK = cE
		bL = eS
		goto t
	}
	hM = cE + 3
	eT = hL*60000 + eS
	mK = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if mK != 2 {
		goto ed
	}
	hN = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if 59 < hN {
		goto ee
	}
	bK = cE + 6
	bL = hN*1000 + eT
t:
	aA = bK + du
	dx = bL
ef:
	if aA-S <= 3 {
		goto eg
	}
	id = dx
	ie = aA
eh:
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = ie
	if dt != 0 {
		goto ei
	}
ej:
	aG = id * hC
	goto B
cU:
	hC = -1
	goto aG
cR:
	eN = l2 + 6
	goto cS
cT:
	*(*int32)(unsafe.Add(a, uint32(bH)+4)) = S + 1
	aG = bG
	goto B
ag:
	hO = -1
	if du == hO {
		aA = hO
		dx = bG
		goto ef
	}
	*(*int32)(unsafe.Add(a, uint32(bH)+8)) = S
	aG = 0
	goto B
aW:
	hH = bJ << 2
	hI = l + hH
	eP = *(*int32)(unsafe.Add(a, uint32(hI)))
	if eP == -1 {
		goto H
	}
	hJ = hG - 48
	if 10 <= uint32(hJ&65535) {
		goto ek
	}
	eQ = hJ
el:
	if eQ < 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(hI))) = eP + 1
	hK = l + 16 + hH
	mH = *(*int32)(unsafe.Add(a, uint32(hK)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = mH*10 + eQ
	dw = bJ + base.B2i32(0 < eP)
	goto aX
eb:
	mF = *(*int32)(unsafe.Add(a, uint32(l)))
	if mF != 0 {
		dw = 0
		goto aX
	}
	goto ag
ek:
	eQ = -1
	goto el
ec:
	mI = base.I32_div_u_s(eR, int32(10))
	bK = 1
	bL = mI * 3600000
	goto t
ed:
	bK = hM
	bL = eT
	goto t
ee:
	bK = hM
	bL = eT
	goto t
eg:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = du
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 25808856
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = -1
	g = 0
	dy = l + 16
	T = *(*int32)(unsafe.Add(a, uint32(dy)+4))
	mL = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	hQ = base.I32_extend16_s(hP)
	if hQ < g {
		goto em
	}
	I = hQ >> 5
en:
	if base.B2i32(I <= T)|base.B2i32(uint32(I) <= uint32(T)) != 0 {
		goto aY
	}
	mM = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if hP&2 != 0 {
		goto eo
	}
	a0 = mM
ep:
	mN = int32(*(*uint16)(unsafe.Add(a, uint32(a0+T<<1))))
	hR = mN - 48
	if 10 <= uint32(hR&65535) {
		goto eq
	}
	w = hR
er:
	if w < 0 {
		goto aY
	}
	eU = T + 1
	if base.B2i32(I <= eU)|base.B2i32(uint32(I) <= uint32(eU)) != 0 {
		goto aZ
	}
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(a0+eU<<1))))
	if uint32((hS-58)&65535) < 65526 {
		goto aZ
	}
	aB = hS - 48
	eV = 2
	eW = T + eV
	if base.B2i32(I <= eW)|base.B2i32(uint32(I) <= uint32(eW)) != 0 {
		ab = aB
		t = eV
		ac = g
		ad = g
		ao = g
		ae = g
		goto f
	}
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(a0+eW<<1))))
	if uint32((hT-58)&65535) < 65526 {
		ab = aB
		t = eV
		ac = g
		ad = g
		ao = g
		ae = g
		goto f
	}
	bM = hT - 48
	eX = 3
	eY = T + eX
	if base.B2i32(I <= eY)|base.B2i32(uint32(I) <= uint32(eY)) != 0 {
		ab = aB
		t = eX
		ac = bM
		ad = g
		ao = g
		ae = g
		goto f
	}
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(a0+eY<<1))))
	if uint32((hU-58)&65535) < 65526 {
		ab = aB
		t = eX
		ac = bM
		ad = g
		ao = g
		ae = g
		goto f
	}
	dz = hU - 48
	eZ = 4
	e0 = T + eZ
	if base.B2i32(I <= e0)|base.B2i32(uint32(I) <= uint32(e0)) != 0 {
		ab = aB
		t = eZ
		ac = bM
		ad = g
		ao = g
		ae = dz
		goto f
	}
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(a0+e0<<1))))
	if uint32((hV-58)&65535) < 65526 {
		ab = aB
		t = eZ
		ac = bM
		ad = g
		ao = g
		ae = dz
		goto f
	}
	hW = hV - 48
	hX = 5
	e1 = T + hX
	if base.B2i32(I <= e1)|base.B2i32(uint32(I) <= uint32(e1)) != 0 {
		ab = aB
		t = hX
		ac = bM
		ad = hW
		ao = g
		ae = dz
		goto f
	}
	dA = int32(*(*uint16)(unsafe.Add(a, uint32(a0+e1<<1))))
	mO = base.B2i32(uint32((dA-58)&65535) < 65526)
	if uint32((dA-58)&65535) < 65526 {
		goto es
	}
	hY = dA - 48
et:
	if uint32((dA-58)&65535) < 65526 {
		goto eu
	}
	hZ = 6
ev:
	ab = aB
	t = hZ
	ac = bM
	ad = hW
	ao = hY
	ae = dz
f:
	cF = 10
	e2 = ae*cF + ad
	aC = ab*cF + ac
	h0 = ad*cF + ao
	bN = ac*cF + ae
	N = w*cF + ab
	ap = 0
	switch t - 1 {
	case 0:
		goto ew
	case 1:
		goto ex
	case 2:
		goto ey
	case 3:
		goto ez
	case 4:
		goto eA
	case 5:
		goto eB
	default:
		aD = ap
		aE = ap
		aF = ap
	}
l:
	if base.B2i32(23 < aD)|base.B2i32(59 < aE)|base.B2i32(60 <= aF) == 0 {
		goto eC
	}
	if uint32(t) < 2 {
		goto m
	}
	a1 = 0
	switch t - 2 {
	case 0:
		goto eD
	case 1:
		goto eE
	case 2:
		goto eF
	case 3:
		goto eG
	case 4:
		goto eH
	case 5:
		goto eI
	default:
		a2 = a1
		a3 = a1
		a4 = a1
	}
u:
	if base.B2i32(23 < a2)|base.B2i32(59 < a3)|base.B2i32(60 <= a4) == 0 {
		goto eJ
	}
	a5 = 0
	h2 = t - 2
	switch h2 {
	case 0:
		goto m
	case 1:
		goto eK
	case 2:
		goto eL
	case 3:
		goto eM
	case 4:
		goto eN
	case 5:
		goto eO
	default:
		bO = a5
		bP = a5
		bQ = a5
	}
I:
	if base.B2i32(base.B2i32(23 < bO)|base.B2i32(59 < bP) == 0)&base.B2i32(bQ < 60) != 0 {
		bS = bO
		bT = bP
		bU = bQ
		bV = h2
		goto v
	}
	if uint32(t) < 4 {
		goto m
	}
	bR = 0
	switch t - 4 {
	case 0:
		goto eP
	case 1:
		goto eQ
	case 2:
		goto eR
	case 3:
		goto eS
	default:
		cG = bR
		cH = bR
	}
ah:
	if base.B2i32(23 < cG)|base.B2i32(59 < cH) == 0 {
		goto eT
	}
	e3 = 0
	h5 = t - 4
	switch h5 {
	case 0:
		goto m
	case 1:
		goto eU
	case 2:
		goto eV
	case 3:
		goto eW
	default:
		dB = e3
		dC = e3
	}
a0:
	if base.B2i32(23 < dB)|base.B2i32(59 < dC) == 0 {
		bS = dB
		bT = dC
		bU = bR
		bV = h5
		goto v
	}
	if uint32(t) < 6 {
		goto m
	}
	h7 = 0
	switch t - 6 {
	case 0:
		goto eX
	case 1:
		goto eY
	default:
		dD = h7
	}
a1:
	if 23 < dD {
		goto m
	}
	bS = dD
	bT = h7
	bU = bR
	bV = t - 5
v:
	*(*int32)(unsafe.Add(a, uint32(dy)+4)) = T + bV
	h8 = 60
	e4 = ((bS*h8+bT)*h8 + bU) * 1000
a2:
	dE = *(*int32)(unsafe.Add(a, uint32(l)+20))
	mP = base.B2i32(aA < dE)
	if aA < dE {
		goto eZ
	}
	h9 = dx
e0:
	e5 = *(*int32)(unsafe.Add(a, uint32(l)+24))
	mQ = base.B2i32(e5 == -1)
	if e5 == -1 {
		goto e1
	}
	ia = dx
e2:
	if aA < dE {
		goto e3
	}
	ib = aA
e4:
	if e5 == -1 {
		goto e5
	}
	ic = aA
e6:
	id = ia
	ie = ic
	goto eh
aZ:
	ab = 0
	t = 1
	ac = g
	ad = g
	ao = g
	ae = g
	goto f
aY:
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = T
	e4 = 0
	goto a2
em:
	I = mL
	goto en
eo:
	a0 = l2 + 6
	goto ep
eq:
	w = -1
	goto er
es:
	hY = 0
	goto et
eu:
	hZ = 5
	goto ev
eB:
	aD = N
	aE = bN
	aF = h0
	goto l
eA:
	aD = w
	aE = aC
	aF = e2
	goto l
ez:
	aD = N
	aE = bN
	aF = ap
	goto l
ey:
	aD = w
	aE = aC
	aF = ap
	goto l
ex:
	aD = N
	aE = ap
	aF = ap
	goto l
ew:
	aD = w
	aE = ap
	aF = ap
	goto l
m:
	*(*int32)(unsafe.Add(a, uint32(dy)+8)) = T
	e4 = 0
	goto a2
eC:
	bS = aD
	bT = aE
	bU = aF
	bV = t
	goto v
a3:
	a2 = h1
	a3 = a1
	a4 = a1
	goto u
eD:
	h1 = w
	goto a3
eE:
	h1 = N
	goto a3
eF:
	a2 = w
	a3 = aC
	a4 = a1
	goto u
eG:
	a2 = N
	a3 = bN
	a4 = a1
	goto u
eH:
	a2 = w
	a3 = aC
	a4 = e2
	goto u
eI:
	a2 = N
	a3 = bN
	a4 = h0
	goto u
eJ:
	bS = a2
	bT = a3
	bU = a4
	bV = t - 1
	goto v
a4:
	bO = h3
	bP = a5
	bQ = a5
	goto I
eK:
	h3 = w
	goto a4
eL:
	h3 = N
	goto a4
eM:
	bO = w
	bP = aC
	bQ = a5
	goto I
eN:
	bO = N
	bP = bN
	bQ = a5
	goto I
eO:
	bO = w
	bP = aC
	bQ = e2
	goto I
a5:
	cG = h4
	cH = bR
	goto ah
eP:
	h4 = w
	goto a5
eQ:
	h4 = N
	goto a5
eR:
	cG = w
	cH = aC
	goto ah
eS:
	cG = N
	cH = bN
	goto ah
eT:
	bS = cG
	bT = cH
	bU = bR
	bV = t - 3
	goto v
a6:
	dB = h6
	dC = e3
	goto a0
eU:
	h6 = w
	goto a6
eV:
	h6 = N
	goto a6
eW:
	dB = w
	dC = aC
	goto a0
eX:
	dD = w
	goto a1
eY:
	dD = N
	goto a1
eZ:
	h9 = e4
	goto e0
e1:
	ia = h9
	goto e2
e3:
	ib = dE
	goto e4
e5:
	ic = ib
	goto e6
ei:
	mR = 1
	*(*uint8)(unsafe.Add(a, uint32(dt))) = uint8(mR)
	goto ej
cV:
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 25906960
	mV = 232
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(mV)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 0
	ig = c + 224
	m.StepsLeft = b - 1
	ih = Fn10583(m, ig, c+160)
	a = m.M
	b = m.StepsLeft
	if ih != 0 {
		e6 = ih
		goto a7
	}
	mW = m.G0
	C = mW - 80
	m.G0 = C
	m.StepsLeft = b - 1
	mX = Fn10585(m, ig, C+76, C+72, C+68, C - -64)
	a = m.M
	b = m.StepsLeft
	if mX == 0 {
		goto e7
	}
	mY = 2
	*(*uint16)(unsafe.Add(a, uint32(C)+4)) = uint16(mY)
	*(*int32)(unsafe.Add(a, uint32(C))) = 25837860
	ii = *(*int32)(unsafe.Add(a, uint32(C)+72))
	ij = *(*int32)(unsafe.Add(a, uint32(C)+68))
	ik = *(*int32)(unsafe.Add(a, uint32(C)+64))
	il = *(*int32)(unsafe.Add(a, uint32(C)+76))
	m.StepsLeft = b - 1
	dF = Fn10586(m, ii, ij, ik, int32(uint32(il)>>31), C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if n != 0 {
		goto e8
	}
e9:
	*(*int32)(unsafe.Add(a, uint32(dF))) = 25837860
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(C)+4)))
	if m1&4 == 0 {
		bW = n
		goto J
	}
	m2 = *(*int32)(unsafe.Add(a, uint32(dF)+16))
	in = m2 - 4
	m3 = *(*int32)(unsafe.Add(a, uint32(in)))
	io = m3 - 1
	*(*int32)(unsafe.Add(a, uint32(in))) = io
	if io != 0 {
		bW = n
		goto J
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(dF)+16))
	ip = m4 - 4
	if ip == 25542640 {
		bW = n
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, ip)
	a = m.M
	b = m.StepsLeft
	bW = n
J:
	m.G0 = C + 80
	if bW != 0 {
		e6 = bW
		goto a7
	}
	m.StepsLeft = b - 1
	m5 = Fn10578(m)
	a = m.M
	b = m.StepsLeft
	m6 = 25957880
	m7 = *(*int32)(unsafe.Add(a, _consts[56]))
	m8 = *(*int32)(unsafe.Add(a, uint32(m7)+48))
	m.StepsLeft = b - 1
	m9 = m.T0[m8].(func(*base.Module, int32) int32)(m, m6)
	a = m.M
	b = m.StepsLeft
	e6 = m9
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 25837860
	na = int32(*(*uint8)(unsafe.Add(a, uint32(c)+228)))
	if na&4 == 0 {
		goto ai
	}
	nb = *(*int32)(unsafe.Add(a, uint32(c)+240))
	iq = nb - 4
	nc = *(*int32)(unsafe.Add(a, uint32(iq)))
	ir = nc - 1
	*(*int32)(unsafe.Add(a, uint32(iq))) = ir
	if ir != 0 {
		goto ai
	}
	nd = *(*int32)(unsafe.Add(a, uint32(c)+240))
	is = nd - 4
	if is == 25542640 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1062(m, is)
	a = m.M
	b = m.StepsLeft
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25906960
	e = c
	r = e6
	goto a
e7:
	bW = 0
	goto J
e8:
	mZ = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(mZ)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(n))) = 25906288
	cI = 0
	m.StepsLeft = b - 1
	m0 = Fn8750(m, n+4, dF, cI)
	a = m.M
	b = m.StepsLeft
	dc = 0
	*(*int64)(unsafe.Add(a, uint32(n)+88)) = dc
	*(*uint8)(unsafe.Add(a, uint32(n)+70)) = uint8(cI)
	*(*uint16)(unsafe.Add(a, uint32(n)+68)) = uint16(cI)
	*(*int32)(unsafe.Add(a, uint32(n))) = 25903012
	*(*int64)(unsafe.Add(a, uint32(n)+72)) = dc
	*(*int64)(unsafe.Add(a, uint32(n)+79)) = dc
	*(*int64)(unsafe.Add(a, uint32(n)+120)) = dc
	*(*uint8)(unsafe.Add(a, uint32(n)+116)) = uint8(cI)
	*(*int32)(unsafe.Add(a, uint32(n)+112)) = 3600000
	*(*int64)(unsafe.Add(a, uint32(n)+104)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(n)+100)) = uint8(cI)
	*(*int64)(unsafe.Add(a, uint32(n)+128)) = dc
	im = 60
	*(*int32)(unsafe.Add(a, uint32(n)+96)) = il * ((ii*im+ij)*im + ik) * 1000
	goto e9
cC:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	it = 0
	a8 = it
	b2 = z
	b3 = it
	goto i
cD:
	iu = -1
	i2 = cJ
	i3 = z
	cN = iu
	i4 = iu
	goto aE
cE:
	iv = dG
	goto cF
cH:
	fb = cM
	goto cI
cJ:
	fc = dH
	goto cK
cA:
	if ff <= 0 {
		D = ff
		x = z
		U = K
		goto c
	}
	if l5 != 0 {
		goto fa
	}
fb:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = ff + d
	m.StepsLeft = b - 1
	nq = Fn10582(m, c+16)
	a = m.M
	b = m.StepsLeft
	e = c
	r = nq
	goto a
cy:
	m.StepsLeft = b - 1
	iA = Fn10655(m, l0+76, c+144)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = iA
	nl = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if 0 < nl {
		goto cB
	}
	iB = iA
	goto cz
fa:
	np = *(*int32)(unsafe.Add(a, uint32(c)+224))
	*(*int32)(unsafe.Add(a, uint32(l5))) = np
	goto fb
ct:
	if bX == 0 {
		goto b
	}
	fh = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if fh == 0 {
		goto b
	}
	fi = *(*int32)(unsafe.Add(a, uint32(fh)+4))
	if fi <= 0 {
		goto b
	}
	iI = -1
	iJ = 0
	dI = iJ
	dJ = iI
	fj = iJ
	a6 = iI
fc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dI < fi {
		goto fd
	}
	if d <= a6 {
		a7 = dJ
		bY = a6
		goto aj
	}
fe:
	iM = 0
ff:
	a7 = dI
	bY = d + iM
aj:
	iN = dI + 1
	if fi != iN {
		dI = iN
		dJ = a7
		fj = fj + 4
		a6 = bY
		goto fc
	}
	if bY <= 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = bY
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if iO&1 != 0 {
		goto fg
	}
	iP = iO & 30
fh:
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(iP)
	if a7 < 0 {
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	nI = *(*int32)(unsafe.Add(a, uint32(fk)+4))
	if nI <= a7 {
		goto b
	}
	iQ = a7 << 2
	nJ = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	fl = *(*int32)(unsafe.Add(a, uint32(iQ+nJ)))
	if fl == 0 {
		goto a8
	}
	nK = int32(*(*uint8)(unsafe.Add(a, uint32(fl)+72)))
	if nK == 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	nL = Fn8750(m, c+16, fl+4, 0)
	a = m.M
	b = m.StepsLeft
b:
	nV = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dK = int32(*(*int16)(unsafe.Add(a, uint32(c)+20)))
	if dK < 0 {
		goto fi
	}
	iZ = dK >> 5
fj:
	if iZ != 0 {
		i1 = dK
		goto cv
	}
	i0 = dK
	goto cu
fd:
	nH = *(*int32)(unsafe.Add(a, uint32(fh)+12))
	iK = *(*int32)(unsafe.Add(a, uint32(nH+fj)))
	if iK == 0 {
		goto fk
	}
	iL = *(*int32)(unsafe.Add(a, uint32(iK)+68))
	if a6 < iL+d {
		iM = iL
		goto ff
	}
	a7 = dJ
	bY = a6
	goto aj
fk:
	if a6 < d {
		goto fe
	}
	a7 = dJ
	bY = a6
	goto aj
fg:
	iP = 2
	goto fh
a8:
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = 32
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 25837860
	iR = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+164)) = uint16(iR)
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = c + 224
	nM = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	fm = *(*int32)(unsafe.Add(a, uint32(nM+iQ)))
	if fm == iR {
		goto b
	}
	nN = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+72)))
	if nN != 0 {
		goto b
	}
	iS = 4
	iT = 0
	m.StepsLeft = b - 1
	iU = Fn8750(m, c+160, fm+iS, iT)
	a = m.M
	b = m.StepsLeft
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	nO = *(*int32)(unsafe.Add(a, uint32(iV)))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+32))
	m.StepsLeft = b - 1
	nQ = m.T0[nP].(func(*base.Module, int32, int32, int32, int32) int32)(m, iV, iU, l0+112, c+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(iU))) = 25837860
	nR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+164)))
	if nR&iS == iT {
		goto b
	}
	nS = *(*int32)(unsafe.Add(a, uint32(c)+176))
	iW = nS - 4
	nT = *(*int32)(unsafe.Add(a, uint32(iW)))
	iX = nT - 1
	*(*int32)(unsafe.Add(a, uint32(iW))) = iX
	if iX != 0 {
		goto b
	}
	nU = *(*int32)(unsafe.Add(a, uint32(c)+176))
	iY = nU - 4
	if iY == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, iY)
	a = m.M
	b = m.StepsLeft
	goto b
fi:
	iZ = nV
	goto fj
cw:
	nW = *(*int32)(unsafe.Add(a, uint32(bX)))
	nX = *(*int32)(unsafe.Add(a, uint32(nW)+4))
	m.StepsLeft = b - 1
	m.T0[nX].(func(*base.Module, int32))(m, bX)
	a = m.M
	b = m.StepsLeft
	goto cx
cq:
	fn = 0
	n1 = *(*int32)(unsafe.Add(a, uint32(cK)+4))
	if n1 <= cN {
		dL = fn
		goto a9
	}
	i5 = 0
	n2 = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	i6 = *(*int32)(unsafe.Add(a, uint32(n2+cN<<2)))
	if i6 == i5 {
		dL = i5
		goto a9
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(i6)))
	dL = n3
a9:
	if base.I32_popcnt(dL) != 1 {
		fo = fn
		goto ba
	}
	i7 = base.I32_ctz(dL) - 1
	if 4 < uint32(i7) {
		fo = fn
		goto ba
	}
	n4 = *(*int32)(unsafe.Add(a, uint32(i7<<2)+uint32(_consts[59])))
	fo = n4
ba:
	*(*int32)(unsafe.Add(a, uint32(l5))) = fo
	goto cr
cb:
	*(*int32)(unsafe.Add(a, uint32(fq))) = 7
	oa = *(*int32)(unsafe.Add(a, uint32(l0)+836))
	b0 = oa
	goto cc
cd:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	dM = 0
	if b1 != 0 {
		dQ = dM
		dR = af
		dS = dM
		goto aa
	}
	a8 = dM
	b2 = af
	b3 = dM
	goto i
ce:
	a8 = 0
	b2 = af
	b3 = bZ
	goto i
cf:
	jc = -1
	jh = b0
	fy = af
	ji = jc
	cR = jc
	goto cn
cg:
	jd = dN
	goto ch
cj:
	fv = cQ
	goto ck
cl:
	fw = dO
	goto cm
co:
	fz = 0
	oi = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	if oi <= cR {
		dP = fz
		goto bb
	}
	jj = 0
	oj = *(*int32)(unsafe.Add(a, uint32(cO)+12))
	jk = *(*int32)(unsafe.Add(a, uint32(oj+cR<<2)))
	if jk == jj {
		dP = jj
		goto bb
	}
	ok = *(*int32)(unsafe.Add(a, uint32(jk)))
	dP = ok
bb:
	if base.I32_popcnt(dP) != 1 {
		fA = fz
		goto bc
	}
	jl = base.I32_ctz(dP) - 1
	if 4 < uint32(jl) {
		fA = fz
		goto bc
	}
	ol = *(*int32)(unsafe.Add(a, uint32(jl<<2)+uint32(_consts[59])))
	fA = ol
bc:
	*(*int32)(unsafe.Add(a, uint32(l5))) = fA
	goto cp
b9:
	oq = *(*int32)(unsafe.Add(a, uint32(aH)))
	or = *(*int32)(unsafe.Add(a, uint32(oq)+4))
	m.StepsLeft = b - 1
	m.T0[or].(func(*base.Module, int32))(m, aH)
	a = m.M
	b = m.StepsLeft
	goto ca
bI:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = x
	if bn != 0 {
		m.StepsLeft = b - 1
		oL = Fn10824(m, bn)
		a = m.M
		b = m.StepsLeft
		e = c
		r = oL
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = 25906960
	os = 232
	*(*uint16)(unsafe.Add(a, uint32(c)+228)) = uint16(os)
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+236)) = 8
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = 0
	jm = c + 224
	m.StepsLeft = b - 1
	jn = Fn10583(m, jm, c+160)
	a = m.M
	b = m.StepsLeft
	if jn != 0 {
		fB = jn
		goto bd
	}
	ot = m.G0
	E = ot - 80
	m.G0 = E
	m.StepsLeft = b - 1
	ou = Fn10585(m, jm, E+76, E+72, E+68, E - -64)
	a = m.M
	b = m.StepsLeft
	if ou == 0 {
		goto fl
	}
	ov = 2
	*(*uint16)(unsafe.Add(a, uint32(E)+4)) = uint16(ov)
	*(*int32)(unsafe.Add(a, uint32(E))) = 25837860
	jo = *(*int32)(unsafe.Add(a, uint32(E)+72))
	jp = *(*int32)(unsafe.Add(a, uint32(E)+68))
	jq = *(*int32)(unsafe.Add(a, uint32(E)+64))
	jr = *(*int32)(unsafe.Add(a, uint32(E)+76))
	m.StepsLeft = b - 1
	dT = Fn10586(m, jo, jp, jq, int32(uint32(jr)>>31), E)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if o != 0 {
		goto fm
	}
fn:
	*(*int32)(unsafe.Add(a, uint32(dT))) = 25837860
	oy = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	if oy&4 == 0 {
		b4 = o
		goto K
	}
	oz = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	jt = oz - 4
	oA = *(*int32)(unsafe.Add(a, uint32(jt)))
	ju = oA - 1
	*(*int32)(unsafe.Add(a, uint32(jt))) = ju
	if ju != 0 {
		b4 = o
		goto K
	}
	oB = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	jv = oB - 4
	if jv == 25542640 {
		b4 = o
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, jv)
	a = m.M
	b = m.StepsLeft
	b4 = o
K:
	m.G0 = E + 80
	if b4 != 0 {
		fB = b4
		goto bd
	}
	m.StepsLeft = b - 1
	oC = Fn10578(m)
	a = m.M
	b = m.StepsLeft
	oD = 25957880
	oE = *(*int32)(unsafe.Add(a, _consts[56]))
	oF = *(*int32)(unsafe.Add(a, uint32(oE)+48))
	m.StepsLeft = b - 1
	oG = m.T0[oF].(func(*base.Module, int32) int32)(m, oD)
	a = m.M
	b = m.StepsLeft
	fB = oG
bd:
	*(*int32)(unsafe.Add(a, uint32(c)+224)) = 25837860
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+228)))
	if oH&4 == 0 {
		goto ak
	}
	oI = *(*int32)(unsafe.Add(a, uint32(c)+240))
	jw = oI - 4
	oJ = *(*int32)(unsafe.Add(a, uint32(jw)))
	jx = oJ - 1
	*(*int32)(unsafe.Add(a, uint32(jw))) = jx
	if jx != 0 {
		goto ak
	}
	oK = *(*int32)(unsafe.Add(a, uint32(c)+240))
	jy = oK - 4
	if jy == 25542640 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1062(m, jy)
	a = m.M
	b = m.StepsLeft
ak:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25906960
	e = c
	r = fB
	goto a
fl:
	b4 = 0
	goto K
fm:
	ow = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+8)) = uint16(ow)
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(o))) = 25906288
	cS = 0
	m.StepsLeft = b - 1
	ox = Fn8750(m, o+4, dT, cS)
	a = m.M
	b = m.StepsLeft
	dd = 0
	*(*int64)(unsafe.Add(a, uint32(o)+88)) = dd
	*(*uint8)(unsafe.Add(a, uint32(o)+70)) = uint8(cS)
	*(*uint16)(unsafe.Add(a, uint32(o)+68)) = uint16(cS)
	*(*int32)(unsafe.Add(a, uint32(o))) = 25903012
	*(*int64)(unsafe.Add(a, uint32(o)+72)) = dd
	*(*int64)(unsafe.Add(a, uint32(o)+79)) = dd
	*(*int64)(unsafe.Add(a, uint32(o)+120)) = dd
	*(*uint8)(unsafe.Add(a, uint32(o)+116)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(o)+112)) = 3600000
	*(*int64)(unsafe.Add(a, uint32(o)+104)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(o)+100)) = uint8(cS)
	*(*int64)(unsafe.Add(a, uint32(o)+128)) = dd
	js = 60
	*(*int32)(unsafe.Add(a, uint32(o)+96)) = jr * ((jo*js+jp)*js + jq) * 1000
	goto fn
al:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	P = kR
	goto d
w:
	if d < cs {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	P = 0
	goto d
aB:
	f5 = 0
	if bg == f5 {
		kA = f4
		kB = as
		kC = f5
		kD = bf
		goto b4
	}
	ec = f4
	ed = as
	ee = f5
	ef = bf
	goto Y
az:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fY
	m.StepsLeft = b - 1
	pH = Fn10627(m, kn)
	a = m.M
	b = m.StepsLeft
	P = pH
	goto d
ay:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fX
	m.StepsLeft = b - 1
	pG = Fn10627(m, ki)
	a = m.M
	b = m.StepsLeft
	P = pG
	goto d
ax:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = fW
	m.StepsLeft = b - 1
	pF = Fn10627(m, cl)
	a = m.M
	b = m.StepsLeft
	P = pF
	goto d
bJ:
	oP = 0
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(oP)
	goto bK
bL:
	b7 = oQ
	goto bM
bN:
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = V
	cl = b5
	goto A
aw:
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = 0
	oS = *(*int32)(unsafe.Add(a, _consts[57]))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = oS
	qD = *(*int64)(unsafe.Add(a, _consts[58]))
	*(*int64)(unsafe.Add(a, uint32(p))) = qD
	dV = V + 1
	if b7 <= dV {
		goto am
	}
	jB = 2
	b8 = b5
	dW = V + jB
	fE = V<<1 + fD + jB
fp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(b7) <= uint32(dW-1) {
		jE = 65535
		goto be
	}
	jC = int32(*(*uint16)(unsafe.Add(a, uint32(fE))))
	if jC != 58 {
		jE = jC
		goto be
	}
	if b8 == 0 {
		goto fq
	}
	jD = p + b8<<2
	oU = *(*int32)(unsafe.Add(a, uint32(jD)))
	if oU != -1 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(jD))) = 0
	dX = b8
bf:
	if b7 <= dW {
		goto L
	}
	if dX < 3 {
		b8 = dX
		dW = dW + 1
		fE = fE + 2
		goto fp
	}
L:
	cT = *(*int32)(unsafe.Add(a, uint32(p)))
	if cT == 0 {
		goto am
	}
	fH = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if 24 <= fH {
		goto fr
	}
	fI = fH * 3600000
	oX = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if oX != 2 {
		b9 = cT
		ca = fI
		goto x
	}
	jJ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if 59 < jJ {
		b9 = cT
		ca = fI
		goto x
	}
	jK = cT + 3
	fJ = jJ*60000 + fI
	oY = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if oY != 2 {
		goto fs
	}
	jL = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if 59 < jL {
		goto ft
	}
	b9 = cT + 6
	ca = jL*1000 + fJ
x:
	aI = b9 + dV
	dY = ca
fu:
	if aI-V <= 3 {
		goto fv
	}
	kb = dY
	kc = aI
fw:
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = kc
	if dU != 0 {
		goto fx
	}
fy:
	cl = kb * jA
	goto A
bS:
	jA = -1
	goto aw
bP:
	fD = l2 + 6
	goto bQ
bR:
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = V + 1
	cl = b5
	goto A
am:
	jM = -1
	if dV == jM {
		aI = jM
		dY = b5
		goto fu
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+8)) = V
	cl = 0
	goto A
be:
	jF = b8 << 2
	jG = p + jF
	fF = *(*int32)(unsafe.Add(a, uint32(jG)))
	if fF == -1 {
		goto L
	}
	jH = jE - 48
	if 10 <= uint32(jH&65535) {
		goto fz
	}
	fG = jH
fA:
	if fG < 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(jG))) = fF + 1
	jI = p + 16 + jF
	oV = *(*int32)(unsafe.Add(a, uint32(jI)))
	*(*int32)(unsafe.Add(a, uint32(jI))) = oV*10 + fG
	dX = b8 + base.B2i32(0 < fF)
	goto bf
fq:
	oT = *(*int32)(unsafe.Add(a, uint32(p)))
	if oT != 0 {
		dX = 0
		goto bf
	}
	goto am
fz:
	fG = -1
	goto fA
fr:
	oW = base.I32_div_u_s(fH, int32(10))
	b9 = 1
	ca = oW * 3600000
	goto x
fs:
	b9 = jK
	ca = fJ
	goto x
ft:
	b9 = jK
	ca = fJ
	goto x
fv:
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = dV
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 25808856
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = -1
	h = 0
	dZ = p + 16
	W = *(*int32)(unsafe.Add(a, uint32(dZ)+4))
	oZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	jO = base.I32_extend16_s(jN)
	if jO < h {
		goto fB
	}
	J = jO >> 5
fC:
	if base.B2i32(J <= W)|base.B2i32(uint32(J) <= uint32(W)) != 0 {
		goto bg
	}
	o0 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if jN&2 != 0 {
		goto fD
	}
	a9 = o0
fE:
	o1 = int32(*(*uint16)(unsafe.Add(a, uint32(a9+W<<1))))
	jP = o1 - 48
	if 10 <= uint32(jP&65535) {
		goto fF
	}
	y = jP
fG:
	if y < 0 {
		goto bg
	}
	fK = W + 1
	if base.B2i32(J <= fK)|base.B2i32(uint32(J) <= uint32(fK)) != 0 {
		goto bh
	}
	jQ = int32(*(*uint16)(unsafe.Add(a, uint32(a9+fK<<1))))
	if uint32((jQ-58)&65535) < 65526 {
		goto bh
	}
	aJ = jQ - 48
	fL = 2
	fM = W + fL
	if base.B2i32(J <= fM)|base.B2i32(uint32(J) <= uint32(fM)) != 0 {
		ag = aJ
		u = fL
		ah = h
		ai = h
		aq = h
		aj = h
		goto g
	}
	jR = int32(*(*uint16)(unsafe.Add(a, uint32(a9+fM<<1))))
	if uint32((jR-58)&65535) < 65526 {
		ag = aJ
		u = fL
		ah = h
		ai = h
		aq = h
		aj = h
		goto g
	}
	cb = jR - 48
	fN = 3
	fO = W + fN
	if base.B2i32(J <= fO)|base.B2i32(uint32(J) <= uint32(fO)) != 0 {
		ag = aJ
		u = fN
		ah = cb
		ai = h
		aq = h
		aj = h
		goto g
	}
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(a9+fO<<1))))
	if uint32((jS-58)&65535) < 65526 {
		ag = aJ
		u = fN
		ah = cb
		ai = h
		aq = h
		aj = h
		goto g
	}
	d0 = jS - 48
	fP = 4
	fQ = W + fP
	if base.B2i32(J <= fQ)|base.B2i32(uint32(J) <= uint32(fQ)) != 0 {
		ag = aJ
		u = fP
		ah = cb
		ai = h
		aq = h
		aj = d0
		goto g
	}
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(a9+fQ<<1))))
	if uint32((jT-58)&65535) < 65526 {
		ag = aJ
		u = fP
		ah = cb
		ai = h
		aq = h
		aj = d0
		goto g
	}
	jU = jT - 48
	jV = 5
	fR = W + jV
	if base.B2i32(J <= fR)|base.B2i32(uint32(J) <= uint32(fR)) != 0 {
		ag = aJ
		u = jV
		ah = cb
		ai = jU
		aq = h
		aj = d0
		goto g
	}
	d1 = int32(*(*uint16)(unsafe.Add(a, uint32(a9+fR<<1))))
	o2 = base.B2i32(uint32((d1-58)&65535) < 65526)
	if uint32((d1-58)&65535) < 65526 {
		goto fH
	}
	jW = d1 - 48
fI:
	if uint32((d1-58)&65535) < 65526 {
		goto fJ
	}
	jX = 6
fK:
	ag = aJ
	u = jX
	ah = cb
	ai = jU
	aq = jW
	aj = d0
g:
	cU = 10
	fS = aj*cU + ai
	aK = ag*cU + ah
	jY = ai*cU + aq
	cc = ah*cU + aj
	O = y*cU + ag
	ar = 0
	switch u - 1 {
	case 0:
		goto fL
	case 1:
		goto fM
	case 2:
		goto fN
	case 3:
		goto fO
	case 4:
		goto fP
	case 5:
		goto fQ
	default:
		aL = ar
		aM = ar
		aN = ar
	}
n:
	if base.B2i32(23 < aL)|base.B2i32(59 < aM)|base.B2i32(60 <= aN) == 0 {
		goto fR
	}
	if uint32(u) < 2 {
		goto o
	}
	ba = 0
	switch u - 2 {
	case 0:
		goto fS
	case 1:
		goto fT
	case 2:
		goto fU
	case 3:
		goto fV
	case 4:
		goto fW
	case 5:
		goto fX
	default:
		bb = ba
		bc = ba
		bd = ba
	}
y:
	if base.B2i32(23 < bb)|base.B2i32(59 < bc)|base.B2i32(60 <= bd) == 0 {
		goto fY
	}
	be = 0
	j0 = u - 2
	switch j0 {
	case 0:
		goto o
	case 1:
		goto fZ
	case 2:
		goto f0
	case 3:
		goto f1
	case 4:
		goto f2
	case 5:
		goto f3
	default:
		cd = be
		ce = be
		cf = be
	}
M:
	if base.B2i32(base.B2i32(23 < cd)|base.B2i32(59 < ce) == 0)&base.B2i32(cf < 60) != 0 {
		ch = cd
		ci = ce
		cj = cf
		ck = j0
		goto z
	}
	if uint32(u) < 4 {
		goto o
	}
	cg = 0
	switch u - 4 {
	case 0:
		goto f4
	case 1:
		goto f5
	case 2:
		goto f6
	case 3:
		goto f7
	default:
		cV = cg
		cW = cg
	}
an:
	if base.B2i32(23 < cV)|base.B2i32(59 < cW) == 0 {
		goto f8
	}
	fT = 0
	j3 = u - 4
	switch j3 {
	case 0:
		goto o
	case 1:
		goto f9
	case 2:
		goto ga
	case 3:
		goto gb
	default:
		d2 = fT
		d3 = fT
	}
bi:
	if base.B2i32(23 < d2)|base.B2i32(59 < d3) == 0 {
		ch = d2
		ci = d3
		cj = cg
		ck = j3
		goto z
	}
	if uint32(u) < 6 {
		goto o
	}
	j5 = 0
	switch u - 6 {
	case 0:
		goto gc
	case 1:
		goto gd
	default:
		d4 = j5
	}
bj:
	if 23 < d4 {
		goto o
	}
	ch = d4
	ci = j5
	cj = cg
	ck = u - 5
z:
	*(*int32)(unsafe.Add(a, uint32(dZ)+4)) = W + ck
	j6 = 60
	fU = ((ch*j6+ci)*j6 + cj) * 1000
bk:
	d5 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	o3 = base.B2i32(aI < d5)
	if aI < d5 {
		goto ge
	}
	j7 = dY
gf:
	fV = *(*int32)(unsafe.Add(a, uint32(p)+24))
	o4 = base.B2i32(fV == -1)
	if fV == -1 {
		goto gg
	}
	j8 = dY
gh:
	if aI < d5 {
		goto gi
	}
	j9 = aI
gj:
	if fV == -1 {
		goto gk
	}
	ka = aI
gl:
	kb = j8
	kc = ka
	goto fw
bh:
	ag = 0
	u = 1
	ah = h
	ai = h
	aq = h
	aj = h
	goto g
bg:
	*(*int32)(unsafe.Add(a, uint32(dZ)+8)) = W
	fU = 0
	goto bk
fB:
	J = oZ
	goto fC
fD:
	a9 = l2 + 6
	goto fE
fF:
	y = -1
	goto fG
fH:
	jW = 0
	goto fI
fJ:
	jX = 5
	goto fK
fQ:
	aL = O
	aM = cc
	aN = jY
	goto n
fP:
	aL = y
	aM = aK
	aN = fS
	goto n
fO:
	aL = O
	aM = cc
	aN = ar
	goto n
fN:
	aL = y
	aM = aK
	aN = ar
	goto n
fM:
	aL = O
	aM = ar
	aN = ar
	goto n
fL:
	aL = y
	aM = ar
	aN = ar
	goto n
o:
	*(*int32)(unsafe.Add(a, uint32(dZ)+8)) = W
	fU = 0
	goto bk
fR:
	ch = aL
	ci = aM
	cj = aN
	ck = u
	goto z
bl:
	bb = jZ
	bc = ba
	bd = ba
	goto y
fS:
	jZ = y
	goto bl
fT:
	jZ = O
	goto bl
fU:
	bb = y
	bc = aK
	bd = ba
	goto y
fV:
	bb = O
	bc = cc
	bd = ba
	goto y
fW:
	bb = y
	bc = aK
	bd = fS
	goto y
fX:
	bb = O
	bc = cc
	bd = jY
	goto y
fY:
	ch = bb
	ci = bc
	cj = bd
	ck = u - 1
	goto z
bm:
	cd = j1
	ce = be
	cf = be
	goto M
fZ:
	j1 = y
	goto bm
f0:
	j1 = O
	goto bm
f1:
	cd = y
	ce = aK
	cf = be
	goto M
f2:
	cd = O
	ce = cc
	cf = be
	goto M
f3:
	cd = y
	ce = aK
	cf = fS
	goto M
bn:
	cV = j2
	cW = cg
	goto an
f4:
	j2 = y
	goto bn
f5:
	j2 = O
	goto bn
f6:
	cV = y
	cW = aK
	goto an
f7:
	cV = O
	cW = cc
	goto an
f8:
	ch = cV
	ci = cW
	cj = cg
	ck = u - 3
	goto z
bo:
	d2 = j4
	d3 = fT
	goto bi
f9:
	j4 = y
	goto bo
ga:
	j4 = O
	goto bo
gb:
	d2 = y
	d3 = aK
	goto bi
gc:
	d4 = y
	goto bj
gd:
	d4 = O
	goto bj
ge:
	j7 = fU
	goto gf
gg:
	j8 = j7
	goto gh
gi:
	j9 = d5
	goto gj
gk:
	ka = j9
	goto gl
fx:
	o5 = 1
	*(*uint8)(unsafe.Add(a, uint32(dU))) = uint8(o5)
	goto fy
bT:
	cs = as
	c7 = d6
	c8 = bf
	goto w
bU:
	ak = as
	bk = d6
	bl = bf
	goto b5
bV:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = d
	f4 = 0
	goto aB
bW:
	bi = d7
	bj = -1
	goto V
bX:
	bi = d7
	bj = -1
	goto V
bY:
	ku = d8
	goto bZ
gm:
	pz = *(*int32)(unsafe.Add(a, uint32(f2)+68))
	if pz+d <= bh {
		c0 = ea
		c1 = bh
		goto W
	}
	pA = *(*int32)(unsafe.Add(a, uint32(f2)+68))
	f3 = pA
	goto aA
b1:
	py = *(*int32)(unsafe.Add(a, uint32(fZ)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(py+f1)))
	if f2 != 0 {
		goto gm
	}
	if d <= bh {
		c0 = ea
		c1 = bh
		goto W
	}
	f3 = 0
	goto aA
b3:
	ec = D
	ed = bj
	ee = 2
	ef = kz
	goto Y
h:
	if G <= al {
		aS = al
		co = aQ
		cp = aR
		goto ao
	}
	kR = 0
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if kR < p0 {
		goto al
	}
	kS = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if kS == 0 {
		goto gn
	}
	kU = kS
gp:
	p2 = *(*int32)(unsafe.Add(a, uint32(kU)+4))
	p3 = *(*int32)(unsafe.Add(a, uint32(p2)))
	kV = c + 16
	m.StepsLeft = b - 1
	kW = Fn10652(m, p3, l2, d, 7, kV, c+300, c+144)
	a = m.M
	b = m.StepsLeft
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if 0 < p4 {
		goto al
	}
	if kW <= 0 {
		aS = al
		co = aQ
		cp = aR
		goto ao
	}
	kX = kW + d
	if kX <= al {
		aS = al
		co = aQ
		cp = aR
		goto ao
	}
	m.StepsLeft = b - 1
	p5 = Fn8750(m, c+160, kV, 0)
	a = m.M
	b = m.StepsLeft
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+300))
	aS = kX
	co = p6
	cp = 2147483647
ao:
	kY = base.B2i32(l1 == 17)
	if kY|base.B2i32(G <= aS) != 0 {
		aT = aS
		cq = co
		cr = cp
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	kZ = -1
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = kZ
	m.StepsLeft = b - 1
	p7 = Fn10629(m, l2, c+148, c+16)
	a = m.M
	b = m.StepsLeft
	p8 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if p8 != kZ {
		aT = aS
		cq = co
		cr = cp
		goto ap
	}
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if k0 <= aS {
		aT = aS
		cq = co
		cr = cp
		goto ap
	}
	k1 = 0
	m.StepsLeft = b - 1
	p9 = Fn8750(m, c+160, p7, k1)
	a = m.M
	b = m.StepsLeft
	aT = k0
	cq = k1
	cr = 2147483647
ap:
	if kY|base.B2i32(G <= aT) != 0 {
		cs = aT
		c7 = cq
		c8 = cr
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = d
	k2 = -1
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = k2
	m.StepsLeft = b - 1
	qa = Fn10630(m, l2, c+148, c+16)
	a = m.M
	b = m.StepsLeft
	qb = *(*int32)(unsafe.Add(a, uint32(c)+156))
	if qb != k2 {
		cs = aT
		c7 = cq
		c8 = cr
		goto w
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+152))
	if k3 <= aT {
		cs = aT
		c7 = cq
		c8 = cr
		goto w
	}
	k4 = 0
	m.StepsLeft = b - 1
	qc = Fn8750(m, c+160, qa, k4)
	a = m.M
	b = m.StepsLeft
	cs = k3
	c7 = k4
	c8 = 2147483647
	goto w
b6:
	m.StepsLeft = b - 1
	kF = Fn1061(m, 44)
	a = m.M
	b = m.StepsLeft
	if kF == 0 {
		goto gq
	}
	m.StepsLeft = b - 1
	kG = Fn10730(m, kF, l0+76)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+836)) = kG
	pL = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if 0 < pL {
		al = ak
		aQ = bk
		aR = bl
		goto h
	}
	f6 = kG
	goto b7
gq:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 7
	al = ak
	aQ = bk
	aR = bl
	goto h
aq:
	pY = *(*int32)(unsafe.Add(a, uint32(at)))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+4))
	m.StepsLeft = b - 1
	m.T0[pZ].(func(*base.Module, int32))(m, at)
	a = m.M
	b = m.StepsLeft
	al = gf
	aQ = gg
	aR = gh
	goto h
bp:
	gf = ge
	gg = kQ
	gh = kP
	goto aq
gr:
	kP = kO
	kQ = 2
	goto bp
b8:
	if at != 0 {
		goto gs
	}
	kK = -1
	if -2 < ak {
		al = ak
		aQ = bk
		aR = bl
		goto h
	}
	ge = kK
	c5 = kK
gt:
	m.StepsLeft = b - 1
	pS = Fn10631(m, l0, at, c5, c+160)
	a = m.M
	b = m.StepsLeft
	el = 0
	if c5 < el {
		c6 = el
		goto ar
	}
	kL = *(*int32)(unsafe.Add(a, uint32(at)+4))
	pT = *(*int32)(unsafe.Add(a, uint32(kL)+4))
	if pT <= c5 {
		c6 = el
		goto ar
	}
	pU = *(*int32)(unsafe.Add(a, uint32(kL)+12))
	kM = *(*int32)(unsafe.Add(a, uint32(pU+c5<<2)))
	if kM == 0 {
		c6 = el
		goto ar
	}
	pV = *(*int32)(unsafe.Add(a, uint32(kM)))
	c6 = pV
ar:
	kN = 1
	if base.I32_popcnt(c6) != kN {
		goto gu
	}
	kO = 2147483647
	switch base.I32_ctz(c6) - 1 {
	case 0, 3:
		gf = ge
		gg = kN
		gh = kO
		goto aq
	case 1, 4:
		goto gr
	default:
	}
gu:
	kP = 2147483647
	kQ = 0
	goto bp
gs:
	f7 = -1
	f8 = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if f8 == 0 {
		goto gv
	}
	kH = -1
	eh = *(*int32)(unsafe.Add(a, uint32(f8)+4))
	if eh <= 0 {
		ek = kH
		gd = f7
		goto bq
	}
	f9 = 0
	if f9 < eh {
		goto gw
	}
	kI = f9
gx:
	bm = kH
	ga = eg
	ei = f9
	ej = f7
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ei < eh {
		goto gz
	}
	if d <= bm {
		c3 = bm
		c4 = ej
		goto as
	}
	gc = 0
br:
	c3 = gc + d
	c4 = ei
as:
	kJ = ei + 1
	if kI != kJ {
		bm = c3
		ga = ga + 4
		ei = kJ
		ej = c4
		goto gy
	}
	ek = c3
	gd = c4
bq:
	if ak < ek {
		ge = ek
		c5 = gd
		goto gt
	}
	gf = ak
	gg = bk
	gh = bl
	goto aq
gv:
	ek = -1
	gd = f7
	goto bq
gw:
	kI = eh
	goto gx
gA:
	pQ = *(*int32)(unsafe.Add(a, uint32(gb)+68))
	if pQ+d <= bm {
		c3 = bm
		c4 = ej
		goto as
	}
	pR = *(*int32)(unsafe.Add(a, uint32(gb)+68))
	gc = pR
	goto br
gz:
	pP = *(*int32)(unsafe.Add(a, uint32(f8)+12))
	gb = *(*int32)(unsafe.Add(a, uint32(pP+ga)))
	if gb != 0 {
		goto gA
	}
	if d <= bm {
		c3 = bm
		c4 = ej
		goto as
	}
	gc = 0
	goto br
gn:
	m.StepsLeft = b - 1
	kT = Fn10655(m, l0+76, c+144)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = kT
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if 0 < p1 {
		goto al
	}
	kU = kT
	goto gp
fo:
	qd = *(*int32)(unsafe.Add(a, uint32(c)+168))
	k5 = int32(*(*int16)(unsafe.Add(a, uint32(c)+164)))
	if k5 < 0 {
		goto gB
	}
	k6 = k5 >> 5
gC:
	if 0 < k6 {
		goto gD
	}
	m.StepsLeft = b - 1
	qs = Fn10627(m, c8)
	a = m.M
	b = m.StepsLeft
	en = qs
at:
	if l5 != 0 {
		goto gE
	}
gF:
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = cs
	P = en
	goto d
gB:
	k6 = qd
	goto gC
gD:
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = 0
	k7 = c + 160
	m.StepsLeft = b - 1
	k8 = Fn10583(m, k7, c+300)
	a = m.M
	b = m.StepsLeft
	if k8 != 0 {
		en = k8
		goto at
	}
	qe = m.G0
	F = qe - 80
	m.G0 = F
	m.StepsLeft = b - 1
	qf = Fn10585(m, k7, F+76, F+72, F+68, F - -64)
	a = m.M
	b = m.StepsLeft
	if qf == 0 {
		goto gG
	}
	qg = 2
	*(*uint16)(unsafe.Add(a, uint32(F)+4)) = uint16(qg)
	*(*int32)(unsafe.Add(a, uint32(F))) = 25837860
	k9 = *(*int32)(unsafe.Add(a, uint32(F)+72))
	la = *(*int32)(unsafe.Add(a, uint32(F)+68))
	lb = *(*int32)(unsafe.Add(a, uint32(F)+64))
	lc = *(*int32)(unsafe.Add(a, uint32(F)+76))
	m.StepsLeft = b - 1
	em = Fn10586(m, k9, la, lb, int32(uint32(lc)>>31), F)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	q = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if q != 0 {
		goto gH
	}
gI:
	*(*int32)(unsafe.Add(a, uint32(em))) = 25837860
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(F)+4)))
	if qj&4 == 0 {
		ct = q
		goto N
	}
	qk = *(*int32)(unsafe.Add(a, uint32(em)+16))
	le = qk - 4
	ql = *(*int32)(unsafe.Add(a, uint32(le)))
	lf = ql - 1
	*(*int32)(unsafe.Add(a, uint32(le))) = lf
	if lf != 0 {
		ct = q
		goto N
	}
	qm = *(*int32)(unsafe.Add(a, uint32(em)+16))
	lg = qm - 4
	if lg == 25542640 {
		ct = q
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, lg)
	a = m.M
	b = m.StepsLeft
	ct = q
N:
	m.G0 = F + 80
	if ct != 0 {
		en = ct
		goto at
	}
	m.StepsLeft = b - 1
	qn = Fn10578(m)
	a = m.M
	b = m.StepsLeft
	qo = 25957880
	qp = *(*int32)(unsafe.Add(a, _consts[56]))
	qq = *(*int32)(unsafe.Add(a, uint32(qp)+48))
	m.StepsLeft = b - 1
	qr = m.T0[qq].(func(*base.Module, int32) int32)(m, qo)
	a = m.M
	b = m.StepsLeft
	en = qr
	goto at
gG:
	ct = 0
	goto N
gH:
	qh = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+8)) = uint16(qh)
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(q))) = 25906288
	c9 = 0
	m.StepsLeft = b - 1
	qi = Fn8750(m, q+4, em, c9)
	a = m.M
	b = m.StepsLeft
	de = 0
	*(*int64)(unsafe.Add(a, uint32(q)+88)) = de
	*(*uint8)(unsafe.Add(a, uint32(q)+70)) = uint8(c9)
	*(*uint16)(unsafe.Add(a, uint32(q)+68)) = uint16(c9)
	*(*int32)(unsafe.Add(a, uint32(q))) = 25903012
	*(*int64)(unsafe.Add(a, uint32(q)+72)) = de
	*(*int64)(unsafe.Add(a, uint32(q)+79)) = de
	*(*int64)(unsafe.Add(a, uint32(q)+120)) = de
	*(*uint8)(unsafe.Add(a, uint32(q)+116)) = uint8(c9)
	*(*int32)(unsafe.Add(a, uint32(q)+112)) = 3600000
	*(*int64)(unsafe.Add(a, uint32(q)+104)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(q)+100)) = uint8(c9)
	*(*int64)(unsafe.Add(a, uint32(q)+128)) = de
	ld = 60
	*(*int32)(unsafe.Add(a, uint32(q)+96)) = lc * ((k9*ld+la)*ld + lb) * 1000
	goto gI
gE:
	*(*int32)(unsafe.Add(a, uint32(l5))) = c7
	goto gF
}
