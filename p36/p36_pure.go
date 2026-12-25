//go:build !arm64 && !amd64

package p36

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p35"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn40(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	c := m.M
	var b, e, f, g, d, h int32
	m.StepsLeft = a - 1
	b = Fn1018(m, l1)
	c = m.M
	a = m.StepsLeft
	if uint32(b) < 2147483639 {
		if uint32(b) <= 10 {
			*(*uint8)(unsafe.Add(c, uint32(l0)+11)) = uint8(b)
			d = l0
		} else {
			e = 2147483640
			f = b & e
			m.StepsLeft = a - 1
			g = Fn909(m, f+8)
			c = m.M
			a = m.StepsLeft
			*(*int32)(unsafe.Add(c, uint32(l0)+8)) = f - e
			*(*int32)(unsafe.Add(c, uint32(l0)+4)) = b
			*(*int32)(unsafe.Add(c, uint32(l0))) = g
			d = g
		}
		if b != 0 {
			base.MemoryCopy(m, d, l1, b)
		} else {
		}
		h = 0
		*(*uint8)(unsafe.Add(c, uint32(d+b))) = uint8(h)
		m.StepsLeft = a
		return l0
	}
	m.StepsLeft = a - 1
	Fn608(m)
	c = m.M
	a = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn1061(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aQ, fh, ae, fi, fj, fk, aR, fl, fm, fn, fo, b3, fp, fq, fr, fs int32
	var aS, ft, fu, fv, fw, b4, fx, fy, aT, fz, fA, fB, b5, b6, b7, b8 int32
	var fC, b9, ca, aU, l, cb, cc, cd, ce, cf, fD, Q, o, cg, ay, az int32
	var ch, ci, af, cj, aA, aV, ck, fE, D, cl, cm, ag, cn, ah, aW, co int32
	var aX, aY, cp, aZ, cq, aB, cr, fF, a0, a1, a2, fG, a3, g, u, cs int32
	var ct, aC, fH, aD, fI, cu, cv, ai, aE, cw, cx, cy, cz, cA, E, aj int32
	var a4, ak, cB, cC, cD, p, F, cE, cF, cG, al, cH, cI, cJ, G, a5 int32
	var a6, a7, cK, fJ, a8, a9, ba, bb, bc, cL, bd, be, bf, bg, bh, cM int32
	var cN, fK, bi, bj, cO, cP, cQ, am, an, cR, fL, aF, fM, bk, bl, cS int32
	var fN, bm, k, h, fO, ao, aG, cT, cU, cV, cW, cX, H, ap, bn, aq int32
	var cY, cZ, e, ar, R, aH, c0, c1, fP, c2, c3, c4, c5, fQ, bo, c6 int32
	var c7, fR, fS, fT, bp, fU, fV, fW, fX, c8, fY, c9, bq, A, fZ, da int32
	var db, dc, dd, f0, f1, de, br, as, df, f2, dg, at, f3, f4, bs, f5 int32
	var f6, f7, S, dh, di, x, dj, dk, dl, dm, dn, do, dp, dq, f8, aI int32
	var bt, dr, f9, B, ds, dt, du, dv, ga, T, gb, gc, dw, U, I, dx int32
	var V, dy, dz, dA, dB, gd, bu, dC, aJ, dD, dE, dF, ge, gf, C, gg int32
	var gh, W, X, gi, aK, dG, gj, gk, bv, gl, gm, gn, dH, dI, dJ, dK int32
	var gp, Y, bw, gq, dL, dM, j, y, gr, gs, bx, gt, d, Z, dN, dO int32
	var dP, dQ, dR, gu, n, dS, dT, dU, dV, dW, dX, dY, dZ, d0, d1, gv int32
	var gw, d2, d3, gx, gy, d4, d5, gz, gA, J, by, d6, gB, aL, d7, gC int32
	var aM, gD, d8, d9, ea, eb, ec, ed, ee, v, gE, gF, gG, bz, ef, gH int32
	var z, bA, eg, eh, ei, gI, bB, ej, ek, aa, bC, el, em, en, gJ, bD int32
	var K, gK, eo, ep, eq, er, bE, bF, bG, bH, es, gL, bI, et, eu, gM int32
	var ev, ew, bJ, i, c, aN, gN, gO, gP, ex, gQ, gR, gS, aO, au, ey int32
	var L, bK, gT, gU, av, ez, eA, eB, eC, eD, bL, aw, N, ax, eE, eF int32
	var q, eG, eH, gV, gW, gX, gY, bM, bN, eI, gZ, eJ, eK, r, bO, eL int32
	var eM, eN, g0, bP, eO, eP, ab, bQ, eQ, eR, eS, g1, O, bR, g2, eT int32
	var eU, eV, g3, s, eW, eX, g4, eY, g5, bS, bT, ac, eZ, e0, g6, f int32
	var bU, e1, e2, e3, g7, bV, e4, e5, ad, bW, e6, e7, g8, P, bX, g9 int32
	var e8, e9, fa, t, fb, fc, ha, hb, bY, bZ, fd, fe, hc, b0, b1, ff int32
	var aP, fg, hd, b2, w, he, hf int32
	var hg, hh int64
	_, _, _, _, _, _, _, _, _, _, _, _, _ = fI, fM, fQ, gg, gr, gx, gF, gG, gL, gO, gR, gT, gW
	aQ = 0
	fh = m.G0
	ae = fh - 16
	m.G0 = ae
	fi = *(*int32)(unsafe.Add(a, _consts[0]))
	if fi == aQ {
		goto K
	}
L:
	fq = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if fq&2 == 0 {
		goto k
	}
	fr = 0
	fs = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[2])), base.Ui32(int32(1))))
	if fs == fr {
		goto k
	}
	aS = 1
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = *(*int32)(unsafe.Add(a, _consts[2]))
	if ft == 0 {
		goto N
	}
O:
	if aS&63 == 0 {
		goto P
	}
Q:
	aS = aS + 1
	goto M
K:
	fj = 0
	fk = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(int32(1))))
	if fk == fj {
		goto t
	}
	aR = 1
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = *(*int32)(unsafe.Add(a, _consts[3]))
	if fl == 0 {
		goto S
	}
T:
	if aR&63 == 0 {
		goto U
	}
V:
	aR = aR + 1
	goto R
t:
	fo = *(*int32)(unsafe.Add(a, _consts[0]))
	if fo == 0 {
		goto W
	}
X:
	fp = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, _consts[3])), uint32(fp))
	goto L
S:
	fm = 0
	fn = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(int32(1))))
	if fn == fm {
		goto t
	}
	goto T
U:
	m.StepsLeft = b - 1
	Fn912(m)
	a = m.M
	b = m.StepsLeft
	goto V
W:
	b3 = 65536
	*(*int32)(unsafe.Add(a, _consts[4])) = b3
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int64)(unsafe.Add(a, _consts[6])) = -1
	*(*int32)(unsafe.Add(a, _consts[7])) = b3
	*(*int64)(unsafe.Add(a, _consts[1])) = 2
	*(*int32)(unsafe.Add(a, _consts[0])) = (ae+4)&-16 ^ 1431655768
	goto X
k:
	fw = *(*int32)(unsafe.Add(a, _consts[8]))
	if fw == 0 {
		goto Y
	}
Z:
	if uint32(l0) <= 236 {
		goto aa
	}
	if 4294967231 < uint32(l0) {
		e = -1
		goto c
	}
	cD = l0 + 19
	p = cD & -16
	F = *(*int32)(unsafe.Add(a, _consts[9]))
	if F == 0 {
		e = p
		goto c
	}
	cE = 0 - p
	if uint32(l0) <= 16777196 {
		goto ab
	}
	al = 31
ac:
	cH = *(*int32)(unsafe.Add(a, uint32(al<<2)+uint32(_consts[10])))
	if cH == 0 {
		goto ad
	}
	cI = 0
	if al != 31 {
		goto ae
	}
	cJ = cI
af:
	G = cH
	a5 = cI
	a6 = p << (uint(cJ) % 32)
	a7 = cE
	cK = aQ
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	a8 = fJ&-8 - p
	if uint32(a7) <= uint32(a8) {
		a9 = a7
		ba = cK
		goto u
	}
	if a8 != 0 {
		a9 = a8
		ba = G
		goto u
	}
	cO = G
	cP = 0
	cQ = G
ah:
	am = cO
	an = cP
	cR = cQ
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*int32)(unsafe.Add(a, uint32(am)+4))
	aF = fL&-8 - p
	fM = base.B2i32(uint32(aF) < uint32(an))
	if uint32(aF) < uint32(an) {
		goto aj
	}
	bk = an
ak:
	if uint32(aF) < uint32(an) {
		goto al
	}
	bl = cR
am:
	cS = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if cS != 0 {
		goto an
	}
	fN = *(*int32)(unsafe.Add(a, uint32(am)+20))
	bm = fN
ao:
	if bm != 0 {
		am = bm
		an = bk
		cR = bl
		goto ai
	}
	k = bk
	h = bl
ap:
	if h == 0 {
		e = p
		goto c
	}
	fO = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(fO-p) <= uint32(k) {
		e = p
		goto c
	}
	ao = *(*int32)(unsafe.Add(a, uint32(h)+24))
	aG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if h != aG {
		goto aq
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cU != 0 {
		goto ar
	}
	cV = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if cV == 0 {
		goto as
	}
	cW = cV
	cX = h + 16
at:
	ap = cW
	aq = cX
	H = ap
	bn = aq
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = *(*int32)(unsafe.Add(a, uint32(H)+20))
	if cY != 0 {
		ap = cY
		aq = H + 20
		H = ap
		bn = aq
		goto v
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(H)+16))
	if cZ != 0 {
		ap = cZ
		aq = H + 16
		H = ap
		bn = aq
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bn))) = 0
	s = H
w:
	if ao == 0 {
		ac = F
		goto g
	}
	eW = *(*int32)(unsafe.Add(a, uint32(h)+28))
	eX = eW << 2
	g4 = *(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[10])))
	if g4 == h {
		goto au
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	if h == g5 {
		goto av
	}
	*(*int32)(unsafe.Add(a, uint32(ao)+20)) = s
aw:
	if s == 0 {
		ac = F
		goto g
	}
ax:
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = ao
	bS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bS != 0 {
		goto ay
	}
az:
	bT = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if bT == 0 {
		ac = F
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bT
	*(*int32)(unsafe.Add(a, uint32(bT)+24)) = s
	ac = F
g:
	if uint32(k) <= 15 {
		goto aA
	}
	f = h + p
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k | 1
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = p | 3
	*(*int32)(unsafe.Add(a, uint32(k+f))) = k
	if uint32(k) <= 255 {
		goto aB
	}
	if uint32(k) <= 16777215 {
		goto aC
	}
	ad = 31
aD:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ad
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	bW = ad << 2
	e6 = int32(1) << (uint(ad) % 32)
	if ac&e6 == 0 {
		goto aE
	}
	if ad != 31 {
		goto aF
	}
	e7 = 0
aG:
	g8 = *(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[10])))
	P = g8
	bX = k << (uint(e7) % 32)
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if g9&-8 == k {
		goto aI
	}
	e8 = P + int32(uint32(bX)>>29)&4
	e9 = *(*int32)(unsafe.Add(a, uint32(e8)+16))
	if e9 != 0 {
		P = e9
		bX = bX << 1
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(e8+16))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
h:
	w = h + 8
a:
	he = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if he&2 != 0 {
		goto aJ
	}
aK:
	m.G0 = ae + 16
	m.StepsLeft = b
	return w
N:
	fu = 0
	fv = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[2])), base.Ui32(int32(1))))
	if fv == fu {
		goto k
	}
	goto O
P:
	m.StepsLeft = b - 1
	Fn912(m)
	a = m.M
	b = m.StepsLeft
	goto Q
Y:
	b4 = *(*int32)(unsafe.Add(a, _consts[0]))
	if b4 == 0 {
		goto aL
	}
	b9 = b4
aM:
	ca = 25959712
	*(*int32)(unsafe.Add(a, _consts[12])) = ca
	*(*int32)(unsafe.Add(a, _consts[13])) = ca
	*(*int32)(unsafe.Add(a, _consts[14])) = b9
	*(*int32)(unsafe.Add(a, _consts[15])) = -1
	aU = 58080
	*(*int32)(unsafe.Add(a, _consts[16])) = aU
	*(*int32)(unsafe.Add(a, _consts[17])) = aU
	*(*int32)(unsafe.Add(a, _consts[18])) = aU
	l = -256
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = l + 25952704
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[19]))) = cb
	cc = l + 25952696
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[10]))) = cc
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[20]))) = cc
	cd = l + 25952712
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[21]))) = cd
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[22]))) = cb
	ce = l + 25952720
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[23]))) = ce
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[24]))) = cd
	*(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[25]))) = ce
	cf = l + 32
	if cf != 0 {
		l = cf
		goto aN
	}
	*(*int32)(unsafe.Add(a, _consts[26])) = 56
	fD = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[28])) = fD
	*(*int32)(unsafe.Add(a, _consts[8])) = 25959720
	*(*int32)(unsafe.Add(a, _consts[29])) = 58016
	*(*int32)(unsafe.Add(a, _consts[30])) = 58017
	goto Z
aL:
	fx = 0
	fy = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(int32(1))))
	if fy == fx {
		goto x
	}
	aT = 1
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = *(*int32)(unsafe.Add(a, _consts[3]))
	if fz == 0 {
		goto aP
	}
aQ:
	if aT&63 == 0 {
		goto aR
	}
aS:
	aT = aT + 1
	goto aO
x:
	b5 = *(*int32)(unsafe.Add(a, _consts[0]))
	if b5 == 0 {
		goto aT
	}
	b8 = b5
aU:
	fC = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, _consts[3])), uint32(fC))
	b9 = b8
	goto aM
aP:
	fA = 0
	fB = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(int32(1))))
	if fB == fA {
		goto x
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn912(m)
	a = m.M
	b = m.StepsLeft
	goto aS
aT:
	b6 = 65536
	*(*int32)(unsafe.Add(a, _consts[4])) = b6
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int64)(unsafe.Add(a, _consts[6])) = -1
	*(*int32)(unsafe.Add(a, _consts[7])) = b6
	*(*int64)(unsafe.Add(a, _consts[1])) = 2
	b7 = (ae+8)&-16 ^ 1431655768
	*(*int32)(unsafe.Add(a, _consts[0])) = b7
	b8 = b7
	goto aU
l:
	if ai == 0 {
		goto i
	}
	fb = *(*int32)(unsafe.Add(a, uint32(g)+28))
	fc = fb << 2
	ha = *(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[10])))
	if ha == g {
		goto aV
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if g == hb {
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(ai)+20)) = t
aX:
	if t == 0 {
		goto i
	}
aY:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = ai
	bY = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if bY != 0 {
		goto aZ
	}
a0:
	bZ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if bZ == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(bZ)+24)) = t
i:
	if uint32(u) <= 15 {
		goto a1
	}
	b0 = g + o
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = u | 1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = o | 3
	*(*int32)(unsafe.Add(a, uint32(u+b0))) = u
	if D != 0 {
		goto a2
	}
a3:
	*(*int32)(unsafe.Add(a, _consts[31])) = b0
	*(*int32)(unsafe.Add(a, _consts[11])) = u
a4:
	w = g + 8
	goto a
y:
	if base.B2i32(aK != -1)|base.B2i32(2147483646 < uint32(A)) == 0 {
		goto a5
	}
	if aK == -1 {
		goto j
	}
	j = aK
	y = dG
a6:
	gr = 25952832
	gs = *(*int32)(unsafe.Add(a, _consts[18]))
	bx = gs + y
	*(*int32)(unsafe.Add(a, _consts[18])) = bx
	gt = *(*int32)(unsafe.Add(a, _consts[17]))
	if uint32(gt) < uint32(bx) {
		goto a7
	}
a8:
	d = *(*int32)(unsafe.Add(a, _consts[8]))
	if d != 0 {
		goto a9
	}
	dQ = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(dQ) <= uint32(j) {
		goto ba
	}
	dR = 0
bb:
	if dR == 0 {
		goto bc
	}
bd:
	*(*int32)(unsafe.Add(a, _consts[16])) = y
	*(*int32)(unsafe.Add(a, _consts[12])) = j
	*(*int32)(unsafe.Add(a, _consts[15])) = -1
	gu = *(*int32)(unsafe.Add(a, _consts[0]))
	*(*int32)(unsafe.Add(a, _consts[14])) = gu
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	n = -256
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = n + 25952704
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[19]))) = dS
	dT = n + 25952696
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[10]))) = dT
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[20]))) = dT
	dU = n + 25952712
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[21]))) = dU
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[22]))) = dS
	dV = n + 25952720
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[23]))) = dV
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[24]))) = dU
	*(*int32)(unsafe.Add(a, uint32(n)+uint32(_consts[25]))) = dV
	dW = n + 32
	if dW != 0 {
		n = dW
		goto be
	}
	dX = (-8 - j) & 15
	dY = j + dX
	dZ = 56
	d0 = y - dZ
	d1 = d0 - dX
	*(*int32)(unsafe.Add(a, uint32(dY)+4)) = d1 | 1
	gv = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[28])) = gv
	*(*int32)(unsafe.Add(a, _consts[29])) = d1
	*(*int32)(unsafe.Add(a, _consts[8])) = dY
	*(*int32)(unsafe.Add(a, uint32(j+d0)+4)) = dZ
m:
	es = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(es) <= uint32(e) {
		goto j
	}
	gL = 25952424
	bI = *(*int32)(unsafe.Add(a, _consts[8]))
	et = bI + e
	eu = es - e
	*(*int32)(unsafe.Add(a, uint32(et)+4)) = eu | 1
	*(*int32)(unsafe.Add(a, _consts[29])) = eu
	*(*int32)(unsafe.Add(a, _consts[8])) = et
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = e | 3
	w = bI + 8
	goto a
d:
	gi = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, _consts[3])), uint32(gi))
	aK = W
	dG = X
	goto y
b:
	gg = 25952844
	gh = *(*int32)(unsafe.Add(a, _consts[1]))
	*(*int32)(unsafe.Add(a, _consts[1])) = gh | 4
	W = -1
	X = C
	goto d
bf:
	if T != -1 {
		W = T
		X = B
		goto d
	}
	C = B
	goto b
as:
	s = 0
	goto w
bg:
	t = 0
	goto l
c:
	ar = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(e) <= uint32(ar) {
		goto bh
	}
	c5 = *(*int32)(unsafe.Add(a, _consts[29]))
	if uint32(e) < uint32(c5) {
		goto bi
	}
	fR = *(*int32)(unsafe.Add(a, _consts[0]))
	if fR == 0 {
		goto bj
	}
bk:
	c9 = *(*int32)(unsafe.Add(a, _consts[4]))
	bq = e + 71
	A = (c9 + bq) & (0 - c9)
	if uint32(A) <= uint32(e) {
		goto bl
	}
	da = 0
	db = *(*int32)(unsafe.Add(a, _consts[33]))
	if db == da {
		goto z
	}
	dc = *(*int32)(unsafe.Add(a, _consts[18]))
	dd = dc + A
	if base.B2i32(uint32(dc) < uint32(dd))&base.B2i32(uint32(dd) <= uint32(db)) != 0 {
		goto z
	}
	f0 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f0+40))) = 48
	w = 0
	goto a
aa:
	Q = *(*int32)(unsafe.Add(a, _consts[34]))
	if uint32(l0) < 11 {
		goto bm
	}
	o = (l0 + 19) & 496
bn:
	cg = 3
	ay = int32(uint32(o) >> (uint(cg) % 32))
	az = int32(uint32(Q) >> (uint(ay) % 32))
	if az&cg != 0 {
		goto bo
	}
	D = *(*int32)(unsafe.Add(a, _consts[11]))
	if uint32(o) <= uint32(D) {
		e = o
		goto c
	}
	if az != 0 {
		goto bp
	}
	a1 = *(*int32)(unsafe.Add(a, _consts[9]))
	if a1 == 0 {
		e = o
		goto c
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(a1)<<2)+uint32(_consts[10])))
	fG = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = a2
	g = a2
	u = fG&-8 - o
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cs = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if cs == 0 {
		goto br
	}
	aC = cs
bs:
	fH = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aD = fH&-8 - o
	fI = base.B2i32(uint32(aD) < uint32(u))
	if uint32(aD) < uint32(u) {
		goto bt
	}
	cu = u
bu:
	if uint32(aD) < uint32(u) {
		goto bv
	}
	cv = g
bw:
	a3 = aC
	g = cv
	u = cu
	goto bq
bm:
	o = 16
	goto bn
bo:
	ch = 1
	ci = az&ch | ay ^ ch
	af = ci << 3
	cj = af + 25952440
	aA = *(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[35])))
	aV = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	if cj == aV {
		goto bx
	}
	*(*int32)(unsafe.Add(a, uint32(af)+uint32(_consts[35]))) = aV
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = cj
by:
	*(*int32)(unsafe.Add(a, uint32(aA)+4)) = af | 3
	ck = af + aA
	fE = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = fE | 1
	w = aA + 8
	goto a
bx:
	*(*int32)(unsafe.Add(a, _consts[34])) = Q & base.I32_rotl(int32(-2), ci)
	goto by
bp:
	cl = int32(2) << (uint(ay) % 32)
	cm = base.I32_ctz(int32(int64(cl)|int64(0-cl)) & (az << (uint(ay) % 32)))
	ag = cm << 3
	cn = ag + 25952440
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[35])))
	aW = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if cn == aW {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[35]))) = aW
	*(*int32)(unsafe.Add(a, uint32(aW)+12)) = cn
	aX = Q
bA:
	*(*int32)(unsafe.Add(a, uint32(ah)+4)) = o | 3
	aY = ag - o
	*(*int32)(unsafe.Add(a, uint32(ah+ag))) = aY
	cp = ah + o
	*(*int32)(unsafe.Add(a, uint32(cp)+4)) = aY | 1
	if D != 0 {
		goto bB
	}
bC:
	*(*int32)(unsafe.Add(a, _consts[31])) = cp
	*(*int32)(unsafe.Add(a, _consts[11])) = aY
	w = ah + 8
	goto a
bz:
	co = Q & base.I32_rotl(int32(-2), cm)
	*(*int32)(unsafe.Add(a, _consts[34])) = co
	aX = co
	goto bA
bB:
	aZ = D & -8
	cq = aZ + 25952440
	aB = *(*int32)(unsafe.Add(a, _consts[31]))
	cr = int32(1) << (uint(int32(uint32(D)>>3)) % 32)
	if aX&cr == 0 {
		goto bD
	}
	fF = *(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[35])))
	a0 = fF
bE:
	*(*int32)(unsafe.Add(a, uint32(a0)+12)) = aB
	*(*int32)(unsafe.Add(a, uint32(aZ)+uint32(_consts[35]))) = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+12)) = cq
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = a0
	goto bC
bD:
	*(*int32)(unsafe.Add(a, _consts[34])) = int32(int64(aX) | int64(cr))
	a0 = cq
	goto bE
bF:
	ai = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aE = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if g != aE {
		goto bG
	}
	cx = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if cx != 0 {
		goto bH
	}
	cy = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if cy == 0 {
		goto bg
	}
	cz = cy
	cA = g + 16
bI:
	aj = cz
	ak = cA
	E = aj
	a4 = ak
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = *(*int32)(unsafe.Add(a, uint32(E)+20))
	if cB != 0 {
		aj = cB
		ak = E + 20
		E = aj
		a4 = ak
		goto A
	}
	cC = *(*int32)(unsafe.Add(a, uint32(E)+16))
	if cC != 0 {
		aj = cC
		ak = E + 16
		E = aj
		a4 = ak
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	t = E
	goto l
br:
	ct = *(*int32)(unsafe.Add(a, uint32(a3)+20))
	if ct == 0 {
		goto bF
	}
	aC = ct
	goto bs
bt:
	cu = aD
	goto bu
bv:
	cv = aC
	goto bw
bG:
	cw = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(cw)+12)) = aE
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = cw
	t = aE
	goto l
bH:
	cz = cx
	cA = g + 20
	goto bI
ab:
	cF = base.I32_clz(int32(uint32(cD) >> 8))
	cG = 1
	al = int32(uint32(p)>>(uint(38-cF)%32))&cG - cF<<(uint(cG)%32) + 62
	goto ac
B:
	if be|bg == 0 {
		goto bJ
	}
	bi = be
	bj = bg
bK:
	if bi == 0 {
		k = bf
		h = bj
		goto ap
	}
	cO = bi
	cP = bf
	cQ = bj
	goto ah
ad:
	be = 0
	bf = cE
	bg = aQ
	goto B
ae:
	cJ = 25 - int32(uint32(al)>>1)
	goto af
bL:
	be = bd
	bf = a9
	bg = ba
	goto B
u:
	bb = *(*int32)(unsafe.Add(a, uint32(G)+20))
	bc = *(*int32)(unsafe.Add(a, uint32(G+int32(uint32(a6)>>29)&4)+16))
	if bb == bc {
		goto bM
	}
	cL = bb
bN:
	if bb != 0 {
		goto bO
	}
	bd = a5
bP:
	if bc != 0 {
		G = bc
		a5 = bd
		a6 = a6 << 1
		a7 = a9
		cK = ba
		goto ag
	}
	goto bL
bM:
	cL = a5
	goto bN
bO:
	bd = cL
	goto bP
bJ:
	bh = 0
	cM = int32(2) << (uint(al) % 32)
	cN = int32(int64(cM)|int64(bh-cM)) & F
	if cN == bh {
		e = p
		goto c
	}
	fK = *(*int32)(unsafe.Add(a, uint32(base.I32_ctz(cN)<<2)+uint32(_consts[10])))
	bi = fK
	bj = bh
	goto bK
aj:
	bk = aF
	goto ak
al:
	bl = am
	goto am
an:
	bm = cS
	goto ao
aq:
	cT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = aG
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = cT
	s = aG
	goto w
ar:
	cW = cU
	cX = h + 20
	goto at
bh:
	R = *(*int32)(unsafe.Add(a, _consts[31]))
	aH = ar - e
	if 16 <= uint32(aH) {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = ar | 3
	c1 = R + ar
	fP = *(*int32)(unsafe.Add(a, uint32(c1)+4))
	*(*int32)(unsafe.Add(a, uint32(c1)+4)) = fP | 1
	c2 = 0
	c3 = c2
	c4 = c2
bR:
	*(*int32)(unsafe.Add(a, _consts[11])) = c3
	*(*int32)(unsafe.Add(a, _consts[31])) = c4
	w = R + 8
	goto a
bQ:
	c0 = R + e
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = aH | 1
	*(*int32)(unsafe.Add(a, uint32(R+ar))) = aH
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = e | 3
	c3 = aH
	c4 = c0
	goto bR
bi:
	fQ = 25952424
	bo = *(*int32)(unsafe.Add(a, _consts[8]))
	c6 = bo + e
	c7 = c5 - e
	*(*int32)(unsafe.Add(a, uint32(c6)+4)) = c7 | 1
	*(*int32)(unsafe.Add(a, _consts[29])) = c7
	*(*int32)(unsafe.Add(a, _consts[8])) = c6
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = e | 3
	w = bo + 8
	goto a
bj:
	fS = 0
	fT = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(int32(1))))
	if fT == fS {
		goto C
	}
	bp = 1
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = *(*int32)(unsafe.Add(a, _consts[3]))
	if fU == 0 {
		goto bT
	}
bU:
	if bp&63 == 0 {
		goto bV
	}
bW:
	bp = bp + 1
	goto bS
C:
	fX = *(*int32)(unsafe.Add(a, _consts[0]))
	if fX == 0 {
		goto bX
	}
bY:
	fY = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, _consts[3])), uint32(fY))
	goto bk
bT:
	fV = 0
	fW = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(int32(1))))
	if fW == fV {
		goto C
	}
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn912(m)
	a = m.M
	b = m.StepsLeft
	goto bW
bX:
	c8 = 65536
	*(*int32)(unsafe.Add(a, _consts[4])) = c8
	*(*int32)(unsafe.Add(a, _consts[5])) = 2
	*(*int64)(unsafe.Add(a, _consts[6])) = -1
	*(*int32)(unsafe.Add(a, _consts[7])) = c8
	*(*int64)(unsafe.Add(a, _consts[1])) = 2
	*(*int32)(unsafe.Add(a, _consts[0])) = (ae+12)&-16 ^ 1431655768
	goto bY
bl:
	fZ = m.G1
	*(*int32)(unsafe.Add(a, uint32(fZ+40))) = 48
	w = 0
	goto a
z:
	f1 = int32(*(*uint8)(unsafe.Add(a, _consts[1])))
	if f1&4 != 0 {
		aK = -1
		dG = da
		goto y
	}
	de = 0
	br = *(*int32)(unsafe.Add(a, _consts[8]))
	if br == de {
		at = de
		goto D
	}
	as = 25952852
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(df) <= uint32(br) {
		goto b0
	}
b1:
	dg = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if dg != 0 {
		as = dg
		goto bZ
	}
	at = 0
D:
	f3 = 0
	f4 = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(int32(1))))
	if f4 == f3 {
		goto E
	}
	bs = 1
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f5 = *(*int32)(unsafe.Add(a, _consts[3]))
	if f5 == 0 {
		goto b3
	}
b4:
	if bs&63 == 0 {
		goto b5
	}
b6:
	bs = bs + 1
	goto b2
b0:
	f2 = *(*int32)(unsafe.Add(a, uint32(as)+4))
	if uint32(br) < uint32(df+f2) {
		at = as
		goto D
	}
	goto b1
E:
	if at == 0 {
		goto b7
	}
	bt = 0
	dr = *(*int32)(unsafe.Add(a, _consts[4]))
	f9 = *(*int32)(unsafe.Add(a, _consts[29]))
	B = (dr + (bq - f9)) & (bt - dr)
	if 2147483646 < uint32(B) {
		C = bt
		goto b
	}
	if B == 0 {
		goto b8
	}
	ds = 16
	dt = int32(uint32(B) >> (uint(ds) % 32))
	du = 0
	if B-dt<<(uint(ds)%32)|base.B2i32(B < du) == du {
		goto b9
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b3:
	f6 = 0
	f7 = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(int32(1))))
	if f7 == f6 {
		goto E
	}
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn912(m)
	a = m.M
	b = m.StepsLeft
	goto b6
F:
	if base.B2i32(U == -1)|base.B2i32(uint32(e+72) <= uint32(I)) == 0 {
		goto ca
	}
	if U != -1 {
		W = U
		X = I
		goto d
	}
	C = dw
	goto b
b7:
	S = base.MemorySize(m) << 16
	if S == -1 {
		C = 0
		goto b
	}
	dh = *(*int32)(unsafe.Add(a, _consts[7]))
	di = dh - 1
	if di&S != 0 {
		goto cb
	}
	x = A
cc:
	if uint32(x) <= uint32(e) {
		goto cd
	}
	if 2147483646 < uint32(x) {
		goto ce
	}
	dj = 0
	dk = *(*int32)(unsafe.Add(a, _consts[33]))
	if dk != 0 {
		goto cf
	}
cg:
	if x == 0 {
		goto ch
	}
	dn = 16
	do = int32(uint32(x) >> (uint(dn) % 32))
	dp = 0
	if x-do<<(uint(dn)%32)|base.B2i32(x < dp) == dp {
		goto ci
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	x = A - S + (S+di)&(0-dh)
	goto cc
cd:
	C = 0
	goto b
ce:
	C = 0
	goto b
cf:
	dl = *(*int32)(unsafe.Add(a, _consts[18]))
	dm = dl + x
	if base.B2i32(uint32(dm) <= uint32(dl))|base.B2i32(uint32(dk) < uint32(dm)) != 0 {
		C = dj
		goto b
	}
	goto cg
n:
	if aI != S {
		dw = dj
		U = aI
		I = x
		goto F
	}
	W = S
	X = x
	goto d
ch:
	aI = base.MemorySize(m) << 16
	goto n
ci:
	dq = base.MemoryGrow(m, do)
	a = m.M
	if dq != -1 {
		aI = dq << 16
		goto n
	}
	f8 = m.G1
	*(*int32)(unsafe.Add(a, uint32(f8+40))) = 48
	aI = -1
	goto n
o:
	gb = *(*int32)(unsafe.Add(a, uint32(at)))
	gc = *(*int32)(unsafe.Add(a, uint32(at)+4))
	if T == gb+gc {
		goto bf
	}
	dw = bt
	U = T
	I = B
	goto F
b8:
	T = base.MemorySize(m) << 16
	goto o
b9:
	dv = base.MemoryGrow(m, dt)
	a = m.M
	if dv != -1 {
		T = dv << 16
		goto o
	}
	ga = m.G1
	*(*int32)(unsafe.Add(a, uint32(ga+40))) = 48
	T = -1
	goto o
ca:
	dx = *(*int32)(unsafe.Add(a, _consts[4]))
	V = (dx + (bq - I)) & (0 - dx)
	if 2147483646 < uint32(V) {
		goto cj
	}
	if V == 0 {
		goto ck
	}
	dy = 16
	dz = int32(uint32(V) >> (uint(dy) % 32))
	dA = 0
	if V-dz<<(uint(dy)%32)|base.B2i32(V < dA) == dA {
		goto cl
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	W = U
	X = I
	goto d
p:
	if bu != -1 {
		goto cm
	}
	dC = 0
	aJ = dC - I
	if aJ == dC {
		goto q
	}
	dD = 16
	dE = int32(uint32(aJ) >> (uint(dD) % 32))
	dF = 0
	if aJ-dE<<(uint(dD)%32)|base.B2i32(aJ < dF) == dF {
		goto cn
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	bu = base.MemorySize(m) << 16
	goto p
cl:
	dB = base.MemoryGrow(m, dz)
	a = m.M
	if dB != -1 {
		bu = dB << 16
		goto p
	}
	gd = m.G1
	*(*int32)(unsafe.Add(a, uint32(gd+40))) = 48
	bu = -1
	goto p
cm:
	W = U
	X = V + I
	goto d
q:
	C = 0
	goto b
cn:
	ge = base.MemoryGrow(m, dE)
	a = m.M
	if ge != -1 {
		goto q
	}
	gf = m.G1
	*(*int32)(unsafe.Add(a, uint32(gf+40))) = 48
	goto q
j:
	g3 = m.G1
	*(*int32)(unsafe.Add(a, uint32(g3+40))) = 48
	w = 0
	goto a
a5:
	gj = 0
	gk = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(int32(1))))
	if gk == gj {
		goto G
	}
	bv = 1
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = *(*int32)(unsafe.Add(a, _consts[3]))
	if gl == 0 {
		goto cp
	}
cq:
	if bv&63 == 0 {
		goto cr
	}
cs:
	bv = bv + 1
	goto co
G:
	if A == 0 {
		goto ct
	}
	dH = 16
	dI = int32(uint32(A) >> (uint(dH) % 32))
	dJ = 0
	if A-dI<<(uint(dH)%32)|base.B2i32(A < dJ) == dJ {
		goto cu
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cp:
	gm = 0
	gn = int32(base.AtomicRmwXchgU32((*uint32)(unsafe.Add(a, _consts[3])), base.Ui32(int32(1))))
	if gn == gm {
		goto G
	}
	goto cq
cr:
	m.StepsLeft = b - 1
	Fn912(m)
	a = m.M
	b = m.StepsLeft
	goto cs
r:
	bw = base.MemorySize(m) << 16
	gq = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, _consts[3])), uint32(gq))
	dL = -1
	if base.B2i32(Y == dL)|base.B2i32(bw == dL)|base.B2i32(uint32(bw) <= uint32(Y)) != 0 {
		goto j
	}
	dM = bw - Y
	if uint32(e+56) < uint32(dM) {
		j = Y
		y = dM
		goto a6
	}
	goto j
ct:
	Y = base.MemorySize(m) << 16
	goto r
cu:
	dK = base.MemoryGrow(m, dI)
	a = m.M
	if dK != -1 {
		Y = dK << 16
		goto r
	}
	gp = m.G1
	*(*int32)(unsafe.Add(a, uint32(gp+40))) = 48
	Y = -1
	goto r
a7:
	*(*int32)(unsafe.Add(a, _consts[17])) = bx
	goto a8
cv:
	*(*int32)(unsafe.Add(a, uint32(J))) = j
	gM = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = gM + y
	ev = -8
	ew = 15
	bJ = j + (ev-j)&ew
	*(*int32)(unsafe.Add(a, uint32(bJ)+4)) = e | 3
	i = by + (ev-by)&ew
	c = e + bJ
	aN = i - c
	gN = *(*int32)(unsafe.Add(a, _consts[8]))
	if gN == i {
		goto cw
	}
	gQ = *(*int32)(unsafe.Add(a, _consts[31]))
	if gQ == i {
		goto cx
	}
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if au&3 == 1 {
		goto cy
	}
	eJ = au
	eK = i
	r = aN
cz:
	*(*int32)(unsafe.Add(a, uint32(eK)+4)) = eJ & -2
	*(*int32)(unsafe.Add(a, uint32(c+r))) = r
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = r | 1
	if uint32(r) <= 255 {
		goto cA
	}
	if uint32(r) <= 16777215 {
		goto cB
	}
	ab = 31
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ab
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	bQ = ab << 2
	eQ = *(*int32)(unsafe.Add(a, _consts[9]))
	eR = int32(1) << (uint(ab) % 32)
	if eQ&eR == 0 {
		goto cD
	}
	if ab != 31 {
		goto cE
	}
	eS = 0
cF:
	g1 = *(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[10])))
	O = g1
	bR = r << (uint(eS) % 32)
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if g2&-8 == r {
		goto cH
	}
	eT = O + int32(uint32(bR)>>29)&4
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+16))
	if eU != 0 {
		O = eU
		bR = bR << 1
		goto cG
	}
	*(*int32)(unsafe.Add(a, uint32(eT+16))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
f:
	w = bJ + 8
	goto a
s:
	gA = *(*int32)(unsafe.Add(a, _consts[13]))
	if uint32(j) < uint32(gA) {
		goto cI
	}
cJ:
	J = 25952852
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(J)))
	if j+y != by {
		goto cL
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(J)+12)))
	if gB&8 == 0 {
		goto cv
	}
cM:
	aL = 25952852
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(aL)))
	if uint32(d7) <= uint32(d) {
		goto cO
	}
cP:
	gD = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	aL = gD
	goto cN
cQ:
	if base.B2i32(uint32(j) <= uint32(d))|base.B2i32(uint32(d) < uint32(dN)) != 0 {
		goto s
	}
	gw = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if gw&8 != 0 {
		goto s
	}
	d2 = (-8 - d) & 15
	d3 = d + d2
	gx = 25952412
	gy = *(*int32)(unsafe.Add(a, _consts[29]))
	d4 = gy + y
	d5 = d4 - d2
	*(*int32)(unsafe.Add(a, uint32(d3)+4)) = d5 | 1
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = y + dO
	gz = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[28])) = gz
	*(*int32)(unsafe.Add(a, _consts[29])) = d5
	*(*int32)(unsafe.Add(a, _consts[8])) = d3
	*(*int32)(unsafe.Add(a, uint32(d+d4)+4)) = 56
	goto m
a9:
	Z = 25952852
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(Z)))
	dO = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if j == dN+dO {
		goto cQ
	}
	dP = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if dP != 0 {
		Z = dP
		goto cR
	}
	goto s
ba:
	dR = dQ
	goto bb
bc:
	*(*int32)(unsafe.Add(a, _consts[13])) = j
	goto bd
cI:
	*(*int32)(unsafe.Add(a, _consts[13])) = j
	goto cJ
cL:
	d6 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if d6 != 0 {
		J = d6
		goto cK
	}
	goto cM
cS:
	d8 = 15
	d9 = (-8 - j) & d8
	ea = j + d9
	eb = 56
	ec = y - eb
	ed = ec - d9
	*(*int32)(unsafe.Add(a, uint32(ea)+4)) = ed | 1
	*(*int32)(unsafe.Add(a, uint32(j+ec)+4)) = eb
	ee = aM + (55-aM)&d8 - 63
	if uint32(ee) < uint32(d+16) {
		goto cT
	}
	v = ee
cU:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 35
	gE = *(*int32)(unsafe.Add(a, _consts[27]))
	*(*int32)(unsafe.Add(a, _consts[28])) = gE
	*(*int32)(unsafe.Add(a, _consts[29])) = ed
	*(*int32)(unsafe.Add(a, _consts[8])) = ea
	gF = 25952860
	hg = *(*int64)(unsafe.Add(a, _consts[36]))
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = hg
	gG = 25952852
	hh = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = hh
	*(*int32)(unsafe.Add(a, _consts[36])) = v + 8
	*(*int32)(unsafe.Add(a, _consts[16])) = y
	*(*int32)(unsafe.Add(a, _consts[12])) = j
	*(*int32)(unsafe.Add(a, _consts[32])) = 0
	bz = v + 36
cV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bz))) = 7
	ef = bz + 4
	if uint32(ef) < uint32(aM) {
		bz = ef
		goto cV
	}
	if v == d {
		goto m
	}
	gH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = gH & -2
	z = v - d
	*(*int32)(unsafe.Add(a, uint32(v))) = z
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = z | 1
	if uint32(z) <= 255 {
		goto cW
	}
	if uint32(z) <= 16777215 {
		goto cX
	}
	aa = 31
cY:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aa
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	bC = aa << 2
	el = *(*int32)(unsafe.Add(a, _consts[9]))
	em = int32(1) << (uint(aa) % 32)
	if el&em == 0 {
		goto cZ
	}
	if aa != 31 {
		goto c0
	}
	en = 0
c1:
	gJ = *(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[10])))
	bD = z << (uint(en) % 32)
	K = gJ
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gK = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if gK&-8 == z {
		goto c3
	}
	eo = K + int32(uint32(bD)>>29)&4
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+16))
	if ep != 0 {
		bD = bD << 1
		K = ep
		goto c2
	}
	*(*int32)(unsafe.Add(a, uint32(eo+16))) = d
	eq = K
c4:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = eq
	bE = d
	bF = d
	bG = 8
	bH = 12
H:
	*(*int32)(unsafe.Add(a, uint32(bH+d))) = bE
	*(*int32)(unsafe.Add(a, uint32(bG+d))) = bF
	goto m
cO:
	gC = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = d7 + gC
	if uint32(d) < uint32(aM) {
		goto cS
	}
	goto cP
cT:
	v = d
	goto cU
cW:
	bA = z & 248
	eg = bA + 25952440
	eh = *(*int32)(unsafe.Add(a, _consts[34]))
	ei = int32(1) << (uint(int32(uint32(z)>>3)) % 32)
	if eh&ei == 0 {
		goto c5
	}
	gI = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[35])))
	bB = gI
c6:
	*(*int32)(unsafe.Add(a, uint32(bB)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[35]))) = d
	bE = bB
	bF = eg
	bG = 12
	bH = 8
	goto H
c5:
	*(*int32)(unsafe.Add(a, _consts[34])) = int32(int64(eh) | int64(ei))
	bB = eg
	goto c6
cX:
	ej = base.I32_clz(int32(uint32(z) >> 8))
	ek = 1
	aa = int32(uint32(z)>>(uint(38-ej)%32))&ek | ej<<(uint(ek)%32) ^ 62
	goto cY
c3:
	er = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = d
	*(*int32)(unsafe.Add(a, uint32(er)+12)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = er
	bE = K
	bF = 0
	bG = 24
	bH = 12
	goto H
cZ:
	*(*int32)(unsafe.Add(a, uint32(bC)+uint32(_consts[10]))) = d
	*(*int32)(unsafe.Add(a, _consts[9])) = int32(int64(em) | int64(el))
	eq = bC + 25952704
	goto c4
c0:
	en = 25 - int32(uint32(aa)>>1)
	goto c1
cw:
	*(*int32)(unsafe.Add(a, _consts[8])) = c
	gO = 25952412
	gP = *(*int32)(unsafe.Add(a, _consts[29]))
	ex = gP + aN
	*(*int32)(unsafe.Add(a, _consts[29])) = ex
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ex | 1
	goto f
cx:
	*(*int32)(unsafe.Add(a, _consts[31])) = c
	gR = 25952408
	gS = *(*int32)(unsafe.Add(a, _consts[11]))
	aO = gS + aN
	*(*int32)(unsafe.Add(a, _consts[11])) = aO
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aO | 1
	*(*int32)(unsafe.Add(a, uint32(aO+c))) = aO
	goto f
cy:
	ey = au & -8
	L = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if uint32(au) <= 255 {
		goto c7
	}
	av = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if L != i {
		goto c8
	}
	eA = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if eA != 0 {
		goto c9
	}
	eB = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if eB == 0 {
		goto da
	}
	eC = eB
	eD = i + 16
db:
	aw = eD
	ax = eC
	bL = aw
	N = ax
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = *(*int32)(unsafe.Add(a, uint32(N)+20))
	if eE != 0 {
		aw = N + 20
		ax = eE
		bL = aw
		N = ax
		goto I
	}
	eF = *(*int32)(unsafe.Add(a, uint32(N)+16))
	if eF != 0 {
		aw = N + 16
		ax = eF
		bL = aw
		N = ax
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(bL))) = 0
	q = N
J:
	if av == 0 {
		goto e
	}
	eG = *(*int32)(unsafe.Add(a, uint32(i)+28))
	eH = eG << 2
	gV = *(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[10])))
	if gV == i {
		goto dc
	}
	gY = *(*int32)(unsafe.Add(a, uint32(av)+16))
	if i == gY {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = q
de:
	if q == 0 {
		goto e
	}
df:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = av
	bM = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bM != 0 {
		goto dg
	}
dh:
	bN = *(*int32)(unsafe.Add(a, uint32(i)+20))
	if bN == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = bN
	*(*int32)(unsafe.Add(a, uint32(bN)+24)) = q
e:
	eI = i + ey
	gZ = *(*int32)(unsafe.Add(a, uint32(eI)+4))
	eJ = gZ
	eK = eI
	r = aN + ey
	goto cz
c7:
	bK = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if bK != L {
		*(*int32)(unsafe.Add(a, uint32(L)+8)) = bK
		*(*int32)(unsafe.Add(a, uint32(bK)+12)) = L
		goto e
	}
	gT = 25952400
	gU = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, _consts[34])) = gU & base.I32_rotl(int32(-2), int32(uint32(au)>>3))
	goto e
c8:
	ez = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(ez)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = ez
	q = L
	goto J
da:
	q = 0
	goto J
c9:
	eC = eA
	eD = i + 20
	goto db
dc:
	*(*int32)(unsafe.Add(a, uint32(eH)+uint32(_consts[10]))) = q
	if q != 0 {
		goto df
	}
	gW = 25952404
	gX = *(*int32)(unsafe.Add(a, _consts[9]))
	*(*int32)(unsafe.Add(a, _consts[9])) = gX & base.I32_rotl(int32(-2), eG)
	goto e
dd:
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = q
	goto de
dg:
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = bM
	*(*int32)(unsafe.Add(a, uint32(bM)+24)) = q
	goto dh
cA:
	bO = r & 248
	eL = bO + 25952440
	eM = *(*int32)(unsafe.Add(a, _consts[34]))
	eN = int32(1) << (uint(int32(uint32(r)>>3)) % 32)
	if eM&eN == 0 {
		goto di
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[35])))
	bP = g0
dj:
	*(*int32)(unsafe.Add(a, uint32(bP)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(bO)+uint32(_consts[35]))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eL
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bP
	goto f
di:
	*(*int32)(unsafe.Add(a, _consts[34])) = int32(int64(eM) | int64(eN))
	bP = eL
	goto dj
cB:
	eO = base.I32_clz(int32(uint32(r) >> 8))
	eP = 1
	ab = int32(uint32(r)>>(uint(38-eO)%32))&eP | eO<<(uint(eP)%32) ^ 62
	goto cC
cD:
	*(*int32)(unsafe.Add(a, uint32(bQ)+uint32(_consts[10]))) = c
	*(*int32)(unsafe.Add(a, _consts[9])) = int32(int64(eQ) | int64(eR))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bQ + 25952704
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c
	goto f
cE:
	eS = 25 - int32(uint32(ab)>>1)
	goto cF
cH:
	eV = *(*int32)(unsafe.Add(a, uint32(O)+8))
	*(*int32)(unsafe.Add(a, uint32(eV)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eV
	goto f
au:
	*(*int32)(unsafe.Add(a, uint32(eX)+uint32(_consts[10]))) = s
	if s != 0 {
		goto ax
	}
	eY = F & base.I32_rotl(int32(-2), eW)
	*(*int32)(unsafe.Add(a, _consts[9])) = eY
	ac = eY
	goto g
av:
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = s
	goto aw
ay:
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = bS
	*(*int32)(unsafe.Add(a, uint32(bS)+24)) = s
	goto az
aA:
	eZ = k | p
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = eZ | 3
	e0 = eZ + h
	g6 = *(*int32)(unsafe.Add(a, uint32(e0)+4))
	*(*int32)(unsafe.Add(a, uint32(e0)+4)) = g6 | 1
	goto h
aB:
	bU = k & 248
	e1 = bU + 25952440
	e2 = *(*int32)(unsafe.Add(a, _consts[34]))
	e3 = int32(1) << (uint(int32(uint32(k)>>3)) % 32)
	if e2&e3 == 0 {
		goto dk
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[35])))
	bV = g7
dl:
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(bU)+uint32(_consts[35]))) = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = e1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = bV
	goto h
dk:
	*(*int32)(unsafe.Add(a, _consts[34])) = int32(int64(e2) | int64(e3))
	bV = e1
	goto dl
aC:
	e4 = base.I32_clz(int32(uint32(k) >> 8))
	e5 = 1
	ad = int32(uint32(k)>>(uint(38-e4)%32))&e5 | e4<<(uint(e5)%32) ^ 62
	goto aD
aE:
	*(*int32)(unsafe.Add(a, uint32(bW)+uint32(_consts[10]))) = f
	*(*int32)(unsafe.Add(a, _consts[9])) = int32(int64(e6) | int64(ac))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = bW + 25952704
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f
	goto h
aF:
	e7 = 25 - int32(uint32(ad)>>1)
	goto aG
aI:
	fa = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(fa)+12)) = f
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = P
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fa
	goto h
aV:
	*(*int32)(unsafe.Add(a, uint32(fc)+uint32(_consts[10]))) = t
	if t != 0 {
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[9])) = a1 & base.I32_rotl(int32(-2), fb)
	goto i
aW:
	*(*int32)(unsafe.Add(a, uint32(ai)+16)) = t
	goto aX
aZ:
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = bY
	*(*int32)(unsafe.Add(a, uint32(bY)+24)) = t
	goto a0
a1:
	fd = u | o
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = fd | 3
	fe = fd + g
	hc = *(*int32)(unsafe.Add(a, uint32(fe)+4))
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = hc | 1
	goto a4
a2:
	b1 = D & -8
	ff = b1 + 25952440
	aP = *(*int32)(unsafe.Add(a, _consts[31]))
	fg = int32(1) << (uint(int32(uint32(D)>>3)) % 32)
	if fg&Q == 0 {
		goto dm
	}
	hd = *(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[35])))
	b2 = hd
dn:
	*(*int32)(unsafe.Add(a, uint32(b2)+12)) = aP
	*(*int32)(unsafe.Add(a, uint32(b1)+uint32(_consts[35]))) = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = ff
	*(*int32)(unsafe.Add(a, uint32(aP)+8)) = b2
	goto a3
dm:
	*(*int32)(unsafe.Add(a, _consts[34])) = int32(int64(Q) | int64(fg))
	b2 = ff
	goto dn
aJ:
	hf = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, _consts[2])), uint32(hf))
	goto aK
}
func Fn1419(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var mL, c, ch, mM, mN, mO, p, mP, ci, fh, mQ, mR, fi, cj, fj, fk int32
	var mS, fl, as, mT, fm, at, mU, ab, mV, mW, mX, fn, mY, mZ, m0, m1 int32
	var m2, m3, ck, m4, m5, m6, cl, m7, fo, fp, fq, fr, fs, ft, fu, m8 int32
	var bm, m9, E, cm, fv, fw, na, z, fx, K, L, fy, fz, fA, nb, nc int32
	var fB, cn, nd, ne, nf, fC, fD, fE, fF, ng, fG, nh, ni, nj, bn, nk int32
	var nl, nm, fH, fI, n, fJ, f, fK, au, nn, no, fL, co, fM, cp, fN int32
	var fO, np, nq, nr, ns, nt, nu, fP, nv, nw, F, fQ, nx, ny, nz, nA int32
	var nB, cq, fR, nC, nD, nE, cr, nF, nG, g, fS, av, nH, nI, fT, cs int32
	var fU, ct, fV, fW, nJ, nK, nL, nM, nN, nO, fX, nP, nQ, G, fY, nR int32
	var nS, nT, nU, nV, cu, fZ, nW, nX, nY, cv, nZ, n0, n1, f0, aw, ax int32
	var f1, n2, n3, f2, n4, n5, n6, f3, cw, f4, f5, ac, ad, f6, n7, f7 int32
	var bo, f8, n8, cx, f9, n9, ga, gb, gc, oa, cy, gd, ob, ge, gf, oc int32
	var od, oe, of, og, oh, cz, oi, gg, oj, ok, cA, gh, o, V, e, ae int32
	var cB, gi, cC, gj, cD, gk, gl, gm, gn, q, cE, gp, ay, gq, gr, ol int32
	var om, on, gs, oo, op, oq, or, gt, cF, os, az, gu, gv, bp, gw, bq int32
	var cG, gx, gy, cH, ot, gz, gA, gB, gC, br, cI, cJ, ou, gD, gE, gF int32
	var gG, aA, cK, ov, ow, N, cL, ox, oy, O, cM, oz, oA, gH, oB, gI int32
	var oC, oD, gJ, gK, cN, gL, cO, gM, gN, cP, cQ, cR, cS, cT, oE, gO int32
	var gP, gQ, gR, gS, r, gT, cU, gU, aB, gV, gW, oF, oG, oH, gX, oI int32
	var oJ, oK, oL, gY, cV, oM, aC, gZ, g0, bs, g1, bt, cW, g2, g3, cX int32
	var oN, g4, g5, g6, g7, bu, cY, cZ, oO, g8, g9, ha, hb, aD, c0, oP int32
	var bv, c1, c2, oQ, aE, W, oR, aF, hc, oS, oT, hd, he, c3, c4, hf int32
	var c5, hg, hh, hi, hj, hk, c6, hl, c7, hm, c8, c9, hn, oU, oV, oW int32
	var ho, hp, oX, oY, hq, hr, oZ, da, hs, ht, o0, hu, hv, db, dc, hw int32
	var dd, hx, hy, hz, hA, hB, de, hC, df, hD, dg, dh, hE, o1, af, A int32
	var ag, w, hF, o2, hG, bw, hH, o3, di, hI, o4, hJ, hK, hL, o5, dj int32
	var hM, o6, hN, hO, o7, o8, o9, pa, pb, aG, H, pc, ah, pd, pe, pf int32
	var hP, hQ, hR, hS, hT, ai, aH, dk, hU, aI, pg, ph, dl, hV, hW, hX int32
	var pi, aJ, aK, aL, dm, hY, pj, aj, ak, al, hZ, dn, pk, pl, pm, pn int32
	var po, pp, pq, pr, ps, h0, do, h1, aM, pt, pu, B, pv, aN, h2, dp int32
	var h3, bx, h4, h5, h6, h7, dq, h8, h9, ia, pw, ib, ic, id, ie, ig int32
	var dr, ds, dt, ih, px, ii, ij, ik, du, dv, il, py, pz, im, in, pA int32
	var pB, by, pC, io, pD, bz, ip, pE, iq, ir, pF, pG, pH, pI, pJ, P int32
	var is, pK, pL, pM, it, pN, iu, dw, am, an, iv, pO, iw, bA, ix, pP int32
	var dx, iy, pQ, iz, iA, iB, pR, dy, iC, pS, iD, iE, pT, pU, pV, pW int32
	var pX, pY, pZ, p0, dz, aO, iF, iG, p1, p2, iH, ao, iI, i, dA, X int32
	var p3, d, dB, p4, iJ, p5, p6, dC, iK, ap, dD, iL, dE, iM, dF, iN int32
	var iO, iP, iQ, s, dG, iR, aP, iS, iT, p7, p8, p9, iU, qa, qb, qc int32
	var qd, iV, dH, qe, aQ, iW, iX, bB, iY, bC, dI, iZ, i0, dJ, qf, i1 int32
	var i2, i3, i4, bD, dK, dL, qg, i5, i6, i7, i8, aR, dM, qh, i9, qi int32
	var Q, dN, qj, qk, ja, jb, jc, dO, dP, jd, je, jf, dQ, dR, dS, dT int32
	var dU, ql, jg, jh, ji, jj, jk, t, jl, dV, jm, aS, jn, jo, qm, qn int32
	var qo, jp, qp, qq, qr, qs, jq, dW, qt, aT, jr, js, bE, jt, bF, dX int32
	var ju, jv, dY, qu, jw, jx, jy, jz, bG, dZ, d0, qv, jA, jB, jC, jD int32
	var aU, d1, qw, qx, R, d2, qy, bH, jE, qz, jF, qA, qB, bI, I, jG int32
	var aV, bJ, qC, d3, qD, qE, qF, qG, qH, qI, qJ, qK, qL, qM, j, jH int32
	var qN, qO, qP, d4, jI, jJ, qQ, qR, qS, qT, qU, aq, jK, aW, bK, qV int32
	var d5, qW, qX, qY, qZ, q0, q1, q2, q3, q4, q5, k, jL, bL, q6, q7 int32
	var jM, d6, jN, jO, jP, q8, q9, ra, rb, rc, jQ, jR, aX, bM, rd, d7 int32
	var re, rf, rg, rh, ri, rj, rk, rl, rm, rn, l, jS, bN, ro, rp, jT int32
	var d8, jU, jV, jW, rq, rr, rs, rt, ru, jX, jY, rv, h, jZ, j0, d9 int32
	var j1, ea, eb, j2, rw, rx, j3, bO, S, bP, j4, ec, ry, rz, rA, rB int32
	var rC, rD, rE, rF, rG, rH, j5, ed, j6, aY, rI, rJ, C, rK, aZ, j7 int32
	var ee, j8, bQ, j9, ka, kb, kc, ef, kd, ke, kf, rL, kg, kh, ki, kj int32
	var kk, eg, eh, ei, kl, rM, km, kn, ko, ej, ek, kp, rN, rO, kq, kr int32
	var rP, rQ, bR, rR, ks, rS, x, rT, kt, a0, ku, kv, rU, rV, rW, kw int32
	var rX, rY, rZ, r0, kx, el, r1, a1, ky, kz, bS, kA, bT, em, kB, kC int32
	var en, r2, kD, kE, kF, kG, bU, eo, ep, r3, kH, kI, kJ, kK, a2, eq int32
	var r4, er, Y, es, kL, kM, bV, kN, et, bW, kO, kP, bX, kQ, kR, u int32
	var eu, kS, a3, kT, kU, r5, r6, r7, kV, r8, r9, sa, sb, kW, ev, sc int32
	var a4, kX, kY, bY, kZ, bZ, ew, k0, k1, ex, sd, k2, k3, k4, k5, b0 int32
	var ey, ez, se, k6, k7, k8, k9, a5, eA, sf, la, lb, sg, lc, ld, eB int32
	var le, lf, lg, lh, li, eC, a6, b1, lj, lk, v, eD, ll, a7, lm, ln int32
	var sh, si, sj, lo, sk, sl, sm, sn, lp, eE, so, a8, lq, lr, b2, ls int32
	var b3, eF, lt, lu, eG, sp, lv, lw, lx, ly, b4, eH, eI, sq, lz, lA int32
	var lB, lC, a9, eJ, sr, eK, ss, lD, lE, eL, lF, lG, lH, st, b5, su int32
	var y, J, sv, eM, lI, sw, sx, eN, b6, T, b7, lJ, eO, sy, sz, sA int32
	var sB, sC, sD, sE, sF, sG, sH, lK, eP, lL, ba, sI, sJ, D, sK, bb int32
	var lM, eQ, lN, b8, lO, lP, lQ, lR, eR, lS, lT, lU, sL, lV, lW, lX int32
	var lY, lZ, eS, eT, eU, l3, sM, l4, l5, l6, eV, eW, l7, sN, sO, l8 int32
	var l9, sP, sQ, b9, sR, sS, ma, sT, ca, bc, sU, mb, sV, sW, sX, sY int32
	var mc, md, sZ, s0, cb, s1, me, s2, cc, s3, eX, Z, s4, s5, s6, s7 int32
	var eY, bd, s8, s9, eZ, aa, ta, tb, tc, td, mf, mg, te, U, e0, tf int32
	var mh, ar, e1, tg, e2, e3, mi, e4, mj, mk, ml, mm, th, e5, be, mn int64
	var ti, mo, tj, tk, tl, tm, e6, tn, cd, e7, bf, mp, to, mq, tp, tq int64
	var tr, ce, e8, ts, e9, fa, mr, tt, fb, bg, ms, tu, mt, tv, tw, tx int64
	var ty, fc, tz, cf, fd, bh, mu, tA, mv, tB, tC, tD, bi, mw, cg, bj int64
	var mx, my, fe, mz, mA, mB, mC, mD, mE, tE, mF, ff, bk, mG, tF, mH int64
	var tG, tH, fg, bl, mI, tI, mJ, tJ, tK, mK int64
	_, _, _, _, _, _, _, _, _, _, _, _ = nw, nF, nQ, nZ, pC, pI, pJ, rR, sR, sV, sX, s1
	mL = m.G0
	c = mL - 144
	m.G0 = c
	mh = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if mh&-4294967296 == -498216206336 {
		goto a4
	}
a5:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8480632
	m.StepsLeft = b - 1
	Fn11038(m, l0, 700, c+16, 1)
	a = m.M
	b = m.StepsLeft
	mf = 0
	mg = c
a6:
	m.G0 = mg + 144
	m.StepsLeft = b
	return mf
I:
	te = m.G0
	U = te - 1056
	m.G0 = U
	*(*int32)(unsafe.Add(a, uint32(U)+16)) = 8524949
	e0 = U + 32
	m.StepsLeft = b - 1
	Fn3720(m, e0, 8452071, U+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(U))) = e0
	tf = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	Fn973(m, tf, 8631474, U)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[38])) = e0
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = ch
	p = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = p
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = mP
	ci = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ci
	if l1 != 0 {
		goto a8
	}
	fh = 8637704
a9:
	ar = *(*int64)(unsafe.Add(a, uint32(fh)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = ar
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = mQ
	e1 = ar & -4294967296
	if e1 == -498216206336 {
		goto X
	}
	if e1 == -485331304448 {
		goto ba
	}
bb:
	fi = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 701, fi, 1)
	a = m.M
	b = m.StepsLeft
	eZ = fi
	aa = c
Y:
	ta = *(*int32)(unsafe.Add(a, uint32(aa)+64))
	tb = *(*int32)(unsafe.Add(a, uint32(aa)+68))
	*(*int32)(unsafe.Add(a, uint32(ta))) = tb
	tc = *(*int32)(unsafe.Add(a, uint32(aa)+84))
	td = *(*int32)(unsafe.Add(a, uint32(aa)+88))
	*(*int32)(unsafe.Add(a, uint32(tc))) = td
	mf = eZ
	mg = aa
	goto a6
a4:
	ch = base.I32_wrap_i64(mh)
	mM = *(*int32)(unsafe.Add(a, uint32(ch)))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	mO = *(*int32)(unsafe.Add(a, uint32(mN)))
	if mO == 25361904 {
		goto a7
	}
	goto a5
a8:
	fh = l2 + 16
	goto a9
X:
	if uint32(l1) <= 1 {
		goto bc
	}
	cj = l2 + 24
bd:
	tg = *(*int64)(unsafe.Add(a, uint32(cj)))
	if ar == tg {
		goto be
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ci
	if uint32(l1) <= 2 {
		goto bf
	}
	fk = l2 + 32
bg:
	e2 = *(*int64)(unsafe.Add(a, uint32(fk)))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = e2
	*(*int32)(unsafe.Add(a, uint32(ci))) = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = c - -64
	e3 = e2 & -4294967296
	if base.B2i32(e3 == -523986010112)|base.B2i32(e3 == -498216206336) != 0 {
		goto Z
	}
	if e3 == -485331304448 {
		goto bh
	}
bi:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8458523
	m.StepsLeft = b - 1
	Fn11038(m, l0, 703, c, 1)
	a = m.M
	b = m.StepsLeft
	eY = 0
	bd = c
aa:
	s8 = *(*int32)(unsafe.Add(a, uint32(bd)+48))
	s9 = *(*int32)(unsafe.Add(a, uint32(bd)+52))
	*(*int32)(unsafe.Add(a, uint32(s8))) = s9
	eZ = eY
	aa = bd
	goto Y
ba:
	mR = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ar))+4))
	if mR != -2 {
		goto X
	}
	goto bb
bc:
	cj = 8637704
	goto bd
be:
	fj = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 702, fj, 1)
	a = m.M
	b = m.StepsLeft
	eZ = fj
	aa = c
	goto Y
bf:
	fk = 8637704
	goto bg
Z:
	if e1 == -498216206336 {
		goto bj
	}
	ck = base.I32_wrap_i64(ar)
	m4 = *(*int32)(unsafe.Add(a, uint32(ck&-1048576)+32))
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(m4)+16)))
	if m5 != 1 {
		goto bk
	}
	cl = ck
bl:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(cl) | -485331304448
	m7 = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	fo = ch
	fp = base.B2i32(uint32(m7) < 15)
	fq = c + 84
bm:
	mi = *(*int64)(unsafe.Add(a, uint32(fo+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = fq
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	fr = 0
	if mi&-4294967296 != -523986010112 {
		goto bn
	}
	fs = fr
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = fs
	ft = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = ft
	fu = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+104)) = uint8(fu)
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = 0
	m8 = 25361856
	bm = c + 96
	m9 = m.G0
	E = m9 - 16
	m.G0 = E
	cm = *(*int32)(unsafe.Add(a, uint32(bm)+12))
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+8)))
	if fv == fu {
		goto bp
	}
	z = fv
bq:
	switch z {
	case 0, 9, 10, 11:
		goto br
	case 1:
		goto bs
	case 2, 3, 4:
		K = 0
		L = z
		goto c
	case 5, 6, 7:
		goto bt
	default:
	case 13, 14, 15:
		goto bu
	case 17, 18, 19:
		goto bv
	case 21, 22, 23:
		goto bw
	case 25, 26, 27:
		fx = z
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	mS = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e2))+4))
	if mS != -2 {
		goto Z
	}
	goto bi
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = p
	*(*uint32)(unsafe.Add(a, uint32(c)+104)) = uint32(ar)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 96
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c + 84
	fl = c + 104
	m.StepsLeft = b - 1
	as = Fn5121(m, fl, l0)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		ab = as
		goto L
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if mT == as {
		ab = as
		goto L
	}
	fm = as
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = fm
	m.StepsLeft = b - 1
	at = Fn5121(m, fl, l0)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		ab = at
		goto L
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if mU != at {
		fm = at
		goto bx
	}
	ab = at
L:
	mV = *(*int32)(unsafe.Add(a, uint32(c)+96))
	mW = *(*int32)(unsafe.Add(a, uint32(c)+100))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mW
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = p
	mX = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = mX
	if ab != 0 {
		*(*int64)(unsafe.Add(a, uint32(c)+72)) = base.I64_extend_i32_u(ab) | -498216206336
		m.StepsLeft = b - 1
		Fn1420(m, l0, c+44)
		a = m.M
		b = m.StepsLeft
		m0 = *(*int32)(unsafe.Add(a, uint32(c)+36))
		m1 = *(*int32)(unsafe.Add(a, uint32(c)+40))
		*(*int32)(unsafe.Add(a, uint32(m0))) = m1
		m2 = *(*int32)(unsafe.Add(a, uint32(c)+92))
		m3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		fo = m2
		fp = 0
		fq = m3
		goto bm
	}
	fn = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, fn, 1)
	a = m.M
	b = m.StepsLeft
	mY = *(*int32)(unsafe.Add(a, uint32(c)+36))
	mZ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(mY))) = mZ
	eY = fn
	bd = c
	goto aa
bk:
	m6 = *(*int32)(unsafe.Add(a, uint32(ck)))
	cl = m6
	goto bl
bn:
	fs = base.I32_wrap_i64(mi)
	goto bo
M:
	s4 = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	s5 = *(*int32)(unsafe.Add(a, uint32(Z)+28))
	*(*int32)(unsafe.Add(a, uint32(s4))) = s5
	s6 = *(*int32)(unsafe.Add(a, uint32(Z)+36))
	s7 = *(*int32)(unsafe.Add(a, uint32(Z)+40))
	*(*int32)(unsafe.Add(a, uint32(s6))) = s7
	eY = eX
	bd = Z
	goto aa
ac:
	eX = 0
	Z = c
	goto M
N:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto ac
O:
	if fp == 0 {
		goto by
	}
bz:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	eX = 1
	Z = c
	goto M
ad:
	is = *(*int32)(unsafe.Add(a, uint32(P)+16))
	pK = *(*int32)(unsafe.Add(a, uint32(P)+20))
	if is == pK {
		goto bA
	}
	it = is
bB:
	pN = *(*int32)(unsafe.Add(a, uint32(P)+12))
	iu = pN + it<<2
	dw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(iu))) = dw
	if dw == 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(dw&-1048576)))
	if am == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = iu
	an = am + 128
	iv = c + 96
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(am)+273)))
	if pO != 1 {
		goto d
	}
	iw = *(*int32)(unsafe.Add(a, uint32(iv)))
	bA = *(*int32)(unsafe.Add(a, uint32(am)+256))
	ix = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if ix != 0 {
		goto bC
	}
bD:
	iB = *(*int32)(unsafe.Add(a, uint32(bA)+84))
	if iB != 0 {
		goto bE
	}
bF:
	pT = *(*int32)(unsafe.Add(a, uint32(an)+28))
	if pT != 0 {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = 0
	pV = *(*int32)(unsafe.Add(a, uint32(iv)))
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = pV
	pW = *(*int32)(unsafe.Add(a, uint32(an)+12))
	pX = *(*int32)(unsafe.Add(a, uint32(an)+24))
	if uint32(pW) < uint32(pX) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, am, 20)
	a = m.M
	b = m.StepsLeft
d:
	pY = *(*int32)(unsafe.Add(a, uint32(P)+16))
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = pY + 1
	ts = int64(*(*uint32)(unsafe.Add(a, uint32(c)+60)))
	if ts<<32 != -485331304448 {
		goto O
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	p0 = 1
	*(*uint8)(unsafe.Add(a, uint32(pZ)+2322)) = uint8(p0)
	goto O
q:
	dm = *(*int32)(unsafe.Add(a, uint32(c)+100))
	hY = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if hY != 0 {
		goto bI
	}
	bz = dm
bJ:
	ip = 0
	if base.B2i32(bz == ip)|base.B2i32(bz == aL) == ip {
		goto bK
	}
bL:
	if aJ == 0 {
		goto N
	}
	P = aK
	goto ad
P:
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4294967296
	oR = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = oR
	aF = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aF
	if o == 0 {
		aJ = V
		aK = W
		aL = aF
		goto q
	}
	if W == 0 {
		goto bM
	}
	oV = *(*int32)(unsafe.Add(a, uint32(aE)))
	if oV == 1 {
		goto bN
	}
	hp = *(*int32)(unsafe.Add(a, uint32(e)+24))
	oX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	hq = 32 - oY
	hr = int32(1) << (uint(hq) % 32)
	oZ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if oZ != 0 {
		goto bO
	}
	da = 0
bP:
	if uint32(hp+oX) < uint32(int32(uint32(da*3)>>2)) {
		af = aE
		A = W
		ag = o
		goto r
	}
	hs = 2
	if uint32(hp) < uint32(int32(uint32(da)>>(uint(hs)%32))) {
		goto bQ
	}
	ht = hr
bR:
	m.StepsLeft = b - 1
	o0 = Fn1425(m, e, ht, 1)
	a = m.M
	b = m.StepsLeft
	if o0 == 2 {
		aJ = V
		aK = W
		aL = aF
		goto q
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	hv = 32 - hu
	db = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dc = int32(uint32(o) >> (uint(hu) % 32))
	hw = 2
	dd = db + dc<<(uint(hw)%32)
	hx = *(*int32)(unsafe.Add(a, uint32(dd)))
	if uint32(hx) < uint32(hw) {
		goto bS
	}
	hz = -1
	hA = dd
	hB = hx
	de = 1
	hC = dc
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = 1
	*(*int32)(unsafe.Add(a, uint32(hA))) = hB | df
	hD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	dg = (de + hC) & int32(int64(hz<<(uint(hv)%32))^int64(hz))
	dh = hD + dg<<2
	hE = *(*int32)(unsafe.Add(a, uint32(dh)))
	if uint32(df) < uint32(hE) {
		hA = dh
		hB = hE
		de = de + df
		hC = dg
		goto bT
	}
	o1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	af = dh
	A = hD + int32(1)<<(uint(32-o1)%32)<<2 + dg<<5
	ag = o
r:
	*(*int32)(unsafe.Add(a, uint32(af))) = ag
	e8 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(A))) = e8
	if uint64(e8) < 18446743571198377984 {
		goto e
	}
	w = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e8)&-1048576)))
	if w == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = A
	hF = c + 136
	o2 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+273)))
	if o2 != 1 {
		goto e
	}
	hG = *(*int32)(unsafe.Add(a, uint32(hF)))
	bw = *(*int32)(unsafe.Add(a, uint32(w)+256))
	hH = *(*int32)(unsafe.Add(a, uint32(bw)+12))
	if hH != 0 {
		goto bU
	}
bV:
	hL = *(*int32)(unsafe.Add(a, uint32(bw)+84))
	if hL != 0 {
		goto bW
	}
bX:
	o7 = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if o7 != 0 {
		goto bY
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = 0
	o9 = *(*int32)(unsafe.Add(a, uint32(hF)))
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = o9
	pa = *(*int32)(unsafe.Add(a, uint32(w)+12))
	pb = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if uint32(pa) < uint32(pb) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, w, 19)
	a = m.M
	b = m.StepsLeft
e:
	aG = A + 8
	H = c + 96
	pc = m.G0
	ah = pc - 16
	m.G0 = ah
	pd = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(aG))) = pd
	*(*int32)(unsafe.Add(a, uint32(H))) = 0
	pe = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = pe
	pf = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(aG)+12)) = pf
	hP = *(*int32)(unsafe.Add(a, uint32(H)+4))
	hQ = c + 112
	if hP == hQ {
		goto b0
	}
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = hP
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = hQ
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = 4294967296
ae:
	m.G0 = ah + 16
	hX = 1
	pi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = pi + hX
	aJ = hX
	aK = A
	aL = aF
	goto q
Q:
	c1 = base.I32_wrap_i64(int64(uint64(ce) >> 32))
	c2 = base.I32_wrap_i64(ce)
	if c2 == 0 {
		goto b1
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(c1)))
	if 1 < uint32(oQ) {
		P = c2
		goto ad
	}
	aE = c1
	W = c2
	goto P
f:
	oC = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	oD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(oD)
	gJ = -1
	tm = *(*int64)(unsafe.Add(a, uint32(c)+120))
	gK = cC
	cN = cD
	gL = V
	cO = 1
	e6 = tm
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gM = c + 120
	if gL != 0 {
		cP = gM
		cd = e6
		cQ = 1
		goto af
	}
	gN = *(*int32)(unsafe.Add(a, uint32(cN)))
	if gN == 1 {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(cN))) = gN | 1
	cP = c + 128
	cd = e6
	cQ = 0
af:
	cR = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	cS = (gK + cO) & int32(int64(gJ<<(uint(32-oC)%32))^int64(gJ))
	cT = cR + cS<<2
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = cT
	oE = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	if cR != 0 {
		goto b4
	}
	gO = 0
b5:
	gP = cR + gO<<2 + cS<<5
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = gP
	gQ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if gQ == 0 {
		bv = cP
		goto J
	}
	if gQ&-2 != o {
		goto s
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(gP)))
	if 18446743528248705024 <= uint64(e7) {
		goto b6
	}
	gR = 0
b7:
	bf = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if 18446743528248705024 <= uint64(bf) {
		goto b8
	}
	gS = 0
b9:
	if gR != gS {
		goto s
	}
	r = base.I32_wrap_i64(e7)
	if bf&-4294967296 == -485331304448 {
		goto ca
	}
	gT = c + 128
	cU = base.I32_wrap_i64(bf)
	if r == cU {
		bv = gT
		goto J
	}
	gU = 0
	if base.B2i32(r == gU)|base.B2i32(cU == gU) != 0 {
		goto s
	}
	aB = 0
	gV = r & -1048576
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	if gW == aB {
		goto cb
	}
	oH = *(*int32)(unsafe.Add(a, uint32(r-8)))
	gX = oH & 3
cc:
	if gX != 0 {
		goto ag
	}
	oI = *(*int32)(unsafe.Add(a, uint32(r)))
	oJ = int32(*(*uint8)(unsafe.Add(a, uint32(oI)+4)))
	if oJ&16 == 0 {
		goto ag
	}
	oK = *(*int32)(unsafe.Add(a, uint32(r)+8))
	mp = *(*int64)(unsafe.Add(a, uint32(oK-8)))
	if 1 < uint64(mp) {
		mq = mp
		goto ah
	}
	c0 = 0
ai:
	if c0 == 0 {
		goto s
	}
	tp = *(*int64)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	oP = Fn1423(m, cU, c+96)
	a = m.M
	b = m.StepsLeft
	if oP == 0 {
		goto I
	}
	tq = *(*int64)(unsafe.Add(a, uint32(c)+96))
	if tp == tq {
		bv = gT
		goto J
	}
s:
	gK = cS
	cN = cT
	gL = cQ
	cO = cO + 1
	e6 = cd
	goto b2
cd:
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4294967296
	gH = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gH
	oB = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = oB
	gI = 0
	aJ = gI
	aK = gI
	aL = gH
	goto q
ce:
	if n != 0 {
		goto cf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	oA = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = oA
	eX = fr
	Z = c
	goto M
c:
	fy = 0
	fz = *(*int32)(unsafe.Add(a, _consts[39]))
	if fz == fy {
		cn = fy
		goto aj
	}
	fA = 0
	nb = *(*int32)(unsafe.Add(a, uint32(fz)+24))
	if nb == fA {
		cn = fA
		goto aj
	}
	nc = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if nc&128 != 0 {
		goto cg
	}
	fB = 1
ch:
	cn = fB
aj:
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ne = *(*int32)(unsafe.Add(a, _consts[41]))
	nf = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	m.StepsLeft = b - 1
	fC = Fn5881(m, l0, m8, nd, ne, K, nf)
	a = m.M
	b = m.StepsLeft
	fD = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = fD
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = fC
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E + 4
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = fE
	if fC != 0 {
		goto ci
	}
	fH = fE
	fI = fD
	n = ft
cj:
	*(*int32)(unsafe.Add(a, uint32(fI))) = fH
	m.G0 = E + 16
	goto ce
bt:
	K = 2
	L = z
	goto c
ab:
	K = 16
	L = fx
	goto c
bp:
	fw = int32(*(*uint8)(unsafe.Add(a, _consts[42])))
	if 16 < uint32(fw) {
		fx = 25
		goto ab
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(fw)+uint32(_consts[43]))))
	z = na
	goto bq
bw:
	K = 12
	L = z
	goto c
bv:
	K = 8
	L = z
	goto c
bs:
	K = 7
	L = z
	goto c
bu:
	K = 6
	L = z
	goto c
br:
	K = 4
	L = z
	goto c
cg:
	fB = 2
	goto ch
ci:
	fF = 1
	ng = *(*int32)(unsafe.Add(a, uint32(bm)))
	if ng != 0 {
		bn = fF
		goto R
	}
	fG = *(*int32)(unsafe.Add(a, _consts[39]))
	if fG == 0 {
		goto ak
	}
	nh = *(*int32)(unsafe.Add(a, uint32(fG)+24))
	if nh == 0 {
		goto ak
	}
	ni = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if ni&16 == 0 {
		bn = fF
		goto R
	}
ak:
	if cm == 0 {
		goto ck
	}
	nj = *(*int32)(unsafe.Add(a, uint32(cm)+4))
	bn = nj & 1
R:
	m.StepsLeft = b - 1
	nk = Fn1633(m, l0, (L+cn)&255, bn, E+12, cm)
	a = m.M
	b = m.StepsLeft
	nl = *(*int32)(unsafe.Add(a, uint32(E)+4))
	nm = *(*int32)(unsafe.Add(a, uint32(E)+8))
	fH = nm
	fI = nl
	n = nk
	goto cj
ck:
	bn = 0
	goto R
cf:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(n+32))) = base.I64_extend_i32_u(fJ) | -498216206336
	f = *(*int32)(unsafe.Add(a, uint32(fJ&-1048576)))
	if f == 0 {
		goto t
	}
	fK = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if fK != n {
		goto S
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if 3 <= uint32(au) {
		goto cl
	}
	no = *(*int32)(unsafe.Add(a, uint32(f)+196))
	fL = no + au
	if uint32(fL) < 2 {
		goto S
	}
	co = fL
cm:
	fM = 2
	if uint32(fM) <= uint32(au) {
		goto cn
	}
	cp = au
co:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = cp
	fN = 3
	if uint32(co) <= uint32(fN) {
		goto cp
	}
	fO = co
cq:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = fO - cp
t:
	e4 = *(*int64)(unsafe.Add(a, uint32(cj)))
	*(*int64)(unsafe.Add(a, uint32(n+40))) = e4
	if uint64(e4) < 18446743571198377984 {
		goto g
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e4)&-1048576)))
	if g == 0 {
		goto g
	}
	fS = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if fS != n {
		goto T
	}
	av = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if 4 <= uint32(av) {
		goto cr
	}
	nI = *(*int32)(unsafe.Add(a, uint32(g)+196))
	fT = nI + av
	if uint32(fT) < 3 {
		goto T
	}
	cs = fT
cs:
	fU = 3
	if uint32(fU) <= uint32(av) {
		goto ct
	}
	ct = av
cu:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = ct
	fV = 4
	if uint32(cs) <= uint32(fV) {
		goto cv
	}
	fW = cs
cw:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = fW - ct
g:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = n
	n1 = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n1
	f0 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	mj = *(*int64)(unsafe.Add(a, uint32(c)+56))
	mk = mj & -4294967296
	if mk == -523986010112 {
		goto cx
	}
	mm = *(*int64)(unsafe.Add(a, uint32(f0+24)))
	cz = base.I32_wrap_i64(mj)
	if mk == -485331304448 {
		goto cy
	}
	gg = 0
	if cz == gg {
		cA = gg
		goto al
	}
	m.StepsLeft = b - 1
	oj = Fn1423(m, cz, c+96)
	a = m.M
	b = m.StepsLeft
	if oj == 0 {
		goto cd
	}
	ok = *(*int32)(unsafe.Add(a, uint32(c)+96))
	cA = ok
al:
	gh = cA * -1640531527
	if uint32(gh) <= 1 {
		goto cz
	}
	o = gh & -2
cA:
	V = 0
	e = base.I32_wrap_i64(mm)
	if mm&-4294967296 != -523986010112 {
		goto cB
	}
	ae = V
cC:
	cB = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if cB == 0 {
		aE = V
		W = V
		goto P
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+8)))
	cC = int32(uint32(o) >> (uint(gi) % 32))
	gj = 2
	cD = cB + cC<<(uint(gj)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = cD
	gk = cB + int32(1)<<(uint(32-gi)%32)<<(uint(gj)%32) + cC<<5
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = gk
	gl = *(*int32)(unsafe.Add(a, uint32(cD)))
	if gl == 0 {
		goto cD
	}
	if gl&-2 != o {
		goto f
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(gk)))
	if 18446743528248705024 <= uint64(e5) {
		goto cE
	}
	gm = 0
cF:
	be = *(*int64)(unsafe.Add(a, uint32(c)+56))
	if 18446743528248705024 <= uint64(be) {
		goto cG
	}
	gn = 0
cH:
	if gm != gn {
		goto f
	}
	q = base.I32_wrap_i64(e5)
	if be&-4294967296 == -485331304448 {
		goto cI
	}
	cE = base.I32_wrap_i64(be)
	if q == cE {
		goto am
	}
	gp = 0
	if base.B2i32(q == gp)|base.B2i32(cE == gp) != 0 {
		goto f
	}
	ay = 0
	gq = q & -1048576
	gr = *(*int32)(unsafe.Add(a, uint32(gq)))
	if gr == ay {
		goto cJ
	}
	on = *(*int32)(unsafe.Add(a, uint32(q-8)))
	gs = on & 3
cK:
	if gs != 0 {
		goto an
	}
	oo = *(*int32)(unsafe.Add(a, uint32(q)))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(oo)+4)))
	if op&16 == 0 {
		goto an
	}
	oq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	mn = *(*int64)(unsafe.Add(a, uint32(oq-8)))
	if 1 < uint64(mn) {
		mo = mn
		goto ao
	}
	cK = 0
ap:
	if cK == 0 {
		goto f
	}
	tj = *(*int64)(unsafe.Add(a, uint32(c)+136))
	m.StepsLeft = b - 1
	ov = Fn1423(m, cE, c+96)
	a = m.M
	b = m.StepsLeft
	if ov == 0 {
		goto I
	}
	tk = *(*int64)(unsafe.Add(a, uint32(c)+96))
	if tj != tk {
		goto f
	}
am:
	tl = *(*int64)(unsafe.Add(a, uint32(c)+128))
	ce = tl
	goto Q
cL:
	oy = m.G0
	O = oy - 1056
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+16)) = 8579281
	cM = O + 32
	m.StepsLeft = b - 1
	Fn3720(m, cM, 8452071, O+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(O)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(O))) = cM
	oz = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	Fn973(m, oz, 8631474, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[38])) = cM
	base.Wasm_trap_unreachable()
	for {
	}
cM:
	ow = m.G0
	N = ow - 1056
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+16)) = 8579281
	cL = N + 32
	m.StepsLeft = b - 1
	Fn3720(m, cL, 8452071, N+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(N)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(N))) = cL
	ox = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	Fn973(m, ox, 8631474, N)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[38])) = cL
	base.Wasm_trap_unreachable()
	for {
	}
S:
	np = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if np != 1 {
		goto t
	}
	nq = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if nq != 0 {
		goto t
	}
	if fK != 0 {
		goto cN
	}
cO:
	*(*int64)(unsafe.Add(a, uint32(f)+192)) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = n
	ns = *(*int32)(unsafe.Add(a, uint32(f)+172))
	nt = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(ns) < uint32(nt) {
		goto t
	}
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+272)))
	if nu == 0 {
		goto cP
	}
cQ:
	F = *(*int32)(unsafe.Add(a, uint32(f)+256))
	fQ = *(*int32)(unsafe.Add(a, uint32(F)+144))
	nx = *(*int32)(unsafe.Add(a, uint32(fQ)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)+968))
	if ny == 3 {
		goto aq
	}
	nz = *(*int32)(unsafe.Add(a, uint32(F)+204))
	if nz != 99 {
		goto aq
	}
	nA = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(F)+208)) = nA
	nB = *(*int32)(unsafe.Add(a, uint32(F)+20))
	cq = nB - 1
	fR = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if uint32(fR) <= uint32(cq) {
		goto cR
	}
	nC = *(*int32)(unsafe.Add(a, uint32(F)+8))
	nD = *(*int32)(unsafe.Add(a, uint32(nC+cq<<2)))
	*(*int32)(unsafe.Add(a, uint32(F)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(F))) = nD - -1048576
	nE = *(*int32)(unsafe.Add(a, uint32(fQ)))
	cr = *(*int32)(unsafe.Add(a, uint32(nE)+68))
	nF = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cr)+1260)), base.Ui32(int32(1))))
	nG = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cr)+1276)), uint32(nG))
	m.StepsLeft = b - 1
	Fn7353(m, cr)
	a = m.M
	b = m.StepsLeft
aq:
	goto t
cl:
	if au != 3 {
		goto S
	}
	nn = *(*int32)(unsafe.Add(a, uint32(f)+196))
	co = nn + 3
	goto cm
cn:
	cp = fM
	goto co
cp:
	fO = fN
	goto cq
cN:
	m.StepsLeft = b - 1
	nr = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if nr == 0 {
		goto cM
	}
	goto cO
cP:
	fP = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+272)) = uint8(fP)
	nv = *(*int32)(unsafe.Add(a, uint32(f)+252))
	nw = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(nv)+2284)), base.Ui32(fP)))
	goto cQ
cR:
	m.StepsLeft = b - 1
	Fn10874(m, cq, fR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
T:
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if nJ != 1 {
		goto g
	}
	nK = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if nK != 0 {
		goto g
	}
	if fS != 0 {
		goto cS
	}
cT:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967299
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = n
	nM = *(*int32)(unsafe.Add(a, uint32(g)+172))
	nN = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(nM) < uint32(nN) {
		goto g
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+272)))
	if nO == 0 {
		goto cU
	}
cV:
	G = *(*int32)(unsafe.Add(a, uint32(g)+256))
	fY = *(*int32)(unsafe.Add(a, uint32(G)+144))
	nR = *(*int32)(unsafe.Add(a, uint32(fY)))
	nS = *(*int32)(unsafe.Add(a, uint32(nR)+968))
	if nS == 3 {
		goto ar
	}
	nT = *(*int32)(unsafe.Add(a, uint32(G)+204))
	if nT != 99 {
		goto ar
	}
	nU = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*int32)(unsafe.Add(a, uint32(G)+208)) = nU
	nV = *(*int32)(unsafe.Add(a, uint32(G)+20))
	cu = nV - 1
	fZ = *(*int32)(unsafe.Add(a, uint32(G)+12))
	if uint32(fZ) <= uint32(cu) {
		goto cW
	}
	nW = *(*int32)(unsafe.Add(a, uint32(G)+8))
	nX = *(*int32)(unsafe.Add(a, uint32(nW+cu<<2)))
	*(*int32)(unsafe.Add(a, uint32(G)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(G))) = nX - -1048576
	nY = *(*int32)(unsafe.Add(a, uint32(fY)))
	cv = *(*int32)(unsafe.Add(a, uint32(nY)+68))
	nZ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(cv)+1260)), base.Ui32(int32(1))))
	n0 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cv)+1276)), uint32(n0))
	m.StepsLeft = b - 1
	Fn7353(m, cv)
	a = m.M
	b = m.StepsLeft
ar:
	goto g
cr:
	if av != 4 {
		goto T
	}
	nH = *(*int32)(unsafe.Add(a, uint32(g)+196))
	cs = nH + 4
	goto cs
ct:
	ct = fU
	goto cu
cv:
	fW = fV
	goto cw
cS:
	m.StepsLeft = b - 1
	nL = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if nL == 0 {
		goto cL
	}
	goto cT
cU:
	fX = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+272)) = uint8(fX)
	nP = *(*int32)(unsafe.Add(a, uint32(g)+252))
	nQ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(nP)+2284)), base.Ui32(fX)))
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn10874(m, cu, fZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cx:
	ml = *(*int64)(unsafe.Add(a, uint32(f0+32)))
	aw = base.I32_wrap_i64(ml)
	if ml&-4294967296 != -523986010112 {
		goto cX
	}
	ax = 0
cY:
	f1 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	n2 = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if f1 != n2 {
		goto cZ
	}
	m.StepsLeft = b - 1
	n4 = Fn1421(m, aw, 1)
	a = m.M
	b = m.StepsLeft
	if n4 == 0 {
		goto N
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	n6 = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	f3 = n5 + n6<<2
	cw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(f3))) = cw
	if cw == 0 {
		goto h
	}
	f4 = f3
	f5 = cw
c0:
	ac = *(*int32)(unsafe.Add(a, uint32(f5&-1048576)))
	if ac == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = f4
	ad = ac + 128
	f6 = c + 96
	n7 = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+273)))
	if n7 != 1 {
		goto h
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	bo = *(*int32)(unsafe.Add(a, uint32(ac)+256))
	f8 = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if f8 != 0 {
		goto c1
	}
c2:
	gc = *(*int32)(unsafe.Add(a, uint32(bo)+84))
	if gc != 0 {
		goto c3
	}
c4:
	oc = *(*int32)(unsafe.Add(a, uint32(ad)+28))
	if oc != 0 {
		goto c5
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = 0
	oe = *(*int32)(unsafe.Add(a, uint32(f6)))
	*(*int32)(unsafe.Add(a, uint32(ad)+28)) = oe
	of = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	og = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if uint32(of) < uint32(og) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3388(m, ac, 20)
	a = m.M
	b = m.StepsLeft
h:
	oh = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = oh + 1
	goto O
cX:
	ax = aw
	goto cY
cZ:
	n3 = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	f2 = n3 + f1<<2
	*(*int32)(unsafe.Add(a, uint32(f2))) = n
	f4 = f2
	f5 = n
	goto c0
c7:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	n8 = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	cx = n8
	f9 = f8 << 2
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(cx)))
	if uint32(f7-n9) <= 1048575 {
		goto h
	}
	ga = 4
	gb = f9 - ga
	if gb != 0 {
		cx = cx + ga
		f9 = gb
		goto c8
	}
	goto c2
c3:
	oa = *(*int32)(unsafe.Add(a, uint32(bo)+80))
	cy = oa
	gd = gc << 2
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ob = *(*int32)(unsafe.Add(a, uint32(cy)))
	if uint32(f7-ob) <= 1048575 {
		goto h
	}
	ge = 4
	gf = gd - ge
	if gf != 0 {
		cy = cy + ge
		gd = gf
		goto c9
	}
	goto c4
c5:
	m.StepsLeft = b - 1
	od = Fn1535(m, ad, ac+156)
	a = m.M
	b = m.StepsLeft
	if od == 0 {
		goto c7
	}
	goto c6
cy:
	oi = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	cA = oi
	goto al
cz:
	o = -2
	goto cA
cB:
	ae = e
	goto cC
cD:
	th = *(*int64)(unsafe.Add(a, uint32(c)+128))
	ce = th
	goto Q
cE:
	gm = base.I32_wrap_i64(int64(uint64(e5)>>32)) & 15
	goto cF
cG:
	gn = base.I32_wrap_i64(int64(uint64(be)>>32)) & 15
	goto cH
cI:
	if q == base.I32_wrap_i64(be) {
		goto am
	}
	goto f
u:
	cK = aA
	goto ap
ao:
	*(*int64)(unsafe.Add(a, uint32(c+136))) = mo
	aA = 1
	goto u
an:
	if gr != 0 {
		goto da
	}
	gt = gq + 32
db:
	cF = *(*int32)(unsafe.Add(a, uint32(gt)))
	os = *(*int32)(unsafe.Add(a, uint32(cF)+1724))
	if os == 0 {
		goto dc
	}
	az = *(*int32)(unsafe.Add(a, uint32(cF)+1720))
	gu = -2
	gv = q * -480352335
	if uint32(gv) <= 1 {
		goto dd
	}
	bp = gv & gu
de:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(cF)+1712)))
	bq = int32(uint32(bp) >> (uint(gw) % 32))
	cG = *(*int32)(unsafe.Add(a, uint32(az+bq<<2)))
	if cG == 0 {
		aA = ay
		goto u
	}
	gx = 32 - gw
	if az != 0 {
		goto df
	}
	gy = 0
dg:
	cH = az + gy<<2
	if bp == cG&-2 {
		goto dh
	}
di:
	gz = -1
	gA = int32(int64(gz<<(uint(gx)%32)) ^ int64(gz))
	gB = gA & (bq + 1)
	gC = *(*int32)(unsafe.Add(a, uint32(az+gB<<2)))
	if gC == 0 {
		aA = ay
		goto u
	}
	br = gB
	cI = gC
	cJ = 2
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bp == cI&-2 {
		goto dk
	}
dl:
	gD = (br + cJ) & gA
	gE = *(*int32)(unsafe.Add(a, uint32(az+gD<<2)))
	if gE != 0 {
		br = gD
		cI = gE
		cJ = cJ + 1
		goto dj
	}
	aA = ay
	goto u
cJ:
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	om = *(*int32)(unsafe.Add(a, uint32(ol<<2)+uint32(_consts[44])))
	gs = om
	goto cK
da:
	or = *(*int32)(unsafe.Add(a, uint32(q-8)))
	gt = or & -4
	goto db
dc:
	cK = 0
	goto ap
dd:
	bp = gu
	goto de
df:
	gy = int32(1) << (uint(gx) % 32)
	goto dg
as:
	if uint32(gG) < 2 {
		aA = ay
		goto u
	}
	ti = *(*int64)(unsafe.Add(a, uint32(cH+gF<<4)+8))
	mo = ti
	goto ao
dh:
	ot = *(*int32)(unsafe.Add(a, uint32(cH+bq<<4)))
	if ot == q {
		gF = bq
		gG = cG
		goto as
	}
	goto di
dk:
	ou = *(*int32)(unsafe.Add(a, uint32(cH+br<<4)))
	if ou == q {
		gF = br
		gG = cI
		goto as
	}
	goto dl
J:
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = cd
	tr = *(*int64)(unsafe.Add(a, uint32(bv)))
	ce = tr
	goto Q
b3:
	tn = *(*int64)(unsafe.Add(a, uint32(c)+128))
	cP = gM
	cd = tn
	cQ = 1
	goto af
b4:
	gO = int32(1) << (uint(32-oE) % 32)
	goto b5
b6:
	gR = base.I32_wrap_i64(int64(uint64(e7)>>32)) & 15
	goto b7
b8:
	gS = base.I32_wrap_i64(int64(uint64(bf)>>32)) & 15
	goto b9
ca:
	if r != base.I32_wrap_i64(bf) {
		goto s
	}
	bv = c + 128
	goto J
v:
	c0 = aD
	goto ai
ah:
	*(*int64)(unsafe.Add(a, uint32(c+136))) = mq
	aD = 1
	goto v
ag:
	if gW != 0 {
		goto dm
	}
	gY = gV + 32
dn:
	cV = *(*int32)(unsafe.Add(a, uint32(gY)))
	oM = *(*int32)(unsafe.Add(a, uint32(cV)+1724))
	if oM == 0 {
		goto do
	}
	aC = *(*int32)(unsafe.Add(a, uint32(cV)+1720))
	gZ = -2
	g0 = r * -480352335
	if uint32(g0) <= 1 {
		goto dp
	}
	bs = g0 & gZ
dq:
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+1712)))
	bt = int32(uint32(bs) >> (uint(g1) % 32))
	cW = *(*int32)(unsafe.Add(a, uint32(aC+bt<<2)))
	if cW == 0 {
		aD = aB
		goto v
	}
	g2 = 32 - g1
	if aC != 0 {
		goto dr
	}
	g3 = 0
ds:
	cX = aC + g3<<2
	if bs == cW&-2 {
		goto dt
	}
du:
	g4 = -1
	g5 = int32(int64(g4<<(uint(g2)%32)) ^ int64(g4))
	g6 = g5 & (bt + 1)
	g7 = *(*int32)(unsafe.Add(a, uint32(aC+g6<<2)))
	if g7 == 0 {
		aD = aB
		goto v
	}
	bu = g6
	cY = g7
	cZ = 2
dv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bs == cY&-2 {
		goto dw
	}
dx:
	g8 = (bu + cZ) & g5
	g9 = *(*int32)(unsafe.Add(a, uint32(aC+g8<<2)))
	if g9 != 0 {
		bu = g8
		cY = g9
		cZ = cZ + 1
		goto dv
	}
	aD = aB
	goto v
cb:
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	oG = *(*int32)(unsafe.Add(a, uint32(oF<<2)+uint32(_consts[44])))
	gX = oG
	goto cc
dm:
	oL = *(*int32)(unsafe.Add(a, uint32(r-8)))
	gY = oL & -4
	goto dn
do:
	c0 = 0
	goto ai
dp:
	bs = gZ
	goto dq
dr:
	g3 = int32(1) << (uint(g2) % 32)
	goto ds
at:
	if uint32(hb) < 2 {
		aD = aB
		goto v
	}
	to = *(*int64)(unsafe.Add(a, uint32(cX+ha<<4)+8))
	mq = to
	goto ah
dt:
	oN = *(*int32)(unsafe.Add(a, uint32(cX+bt<<4)))
	if oN == r {
		ha = bt
		hb = cW
		goto at
	}
	goto du
dw:
	oO = *(*int32)(unsafe.Add(a, uint32(cX+bu<<4)))
	if oO == r {
		ha = bu
		hb = cY
		goto at
	}
	goto dx
b1:
	aE = c1
	W = 0
	goto P
bM:
	hc = 1
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	m.StepsLeft = b - 1
	oT = Fn1425(m, e, hc<<(uint(32-oS)%32), hc)
	a = m.M
	b = m.StepsLeft
	if oT == 2 {
		aJ = V
		aK = 0
		aL = aF
		goto q
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	he = 32 - hd
	c3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c4 = int32(uint32(o) >> (uint(hd) % 32))
	hf = 2
	c5 = c3 + c4<<(uint(hf)%32)
	hg = *(*int32)(unsafe.Add(a, uint32(c5)))
	if uint32(hg) < uint32(hf) {
		goto dy
	}
	hi = -1
	hj = c5
	hk = hg
	c6 = 1
	hl = c4
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = 1
	*(*int32)(unsafe.Add(a, uint32(hj))) = hk | c7
	hm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	c8 = (c6 + hl) & int32(int64(hi<<(uint(he)%32))^int64(hi))
	c9 = hm + c8<<2
	hn = *(*int32)(unsafe.Add(a, uint32(c9)))
	if uint32(c7) < uint32(hn) {
		hj = c9
		hk = hn
		c6 = c6 + c7
		hl = c8
		goto dz
	}
	oU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	af = c9
	A = hm + int32(1)<<(uint(32-oU)%32)<<2 + c8<<5
	ag = o
	goto r
dy:
	if c3 != 0 {
		goto dA
	}
	hh = 0
dB:
	af = c5
	A = c3 + hh<<2 + c4<<5
	ag = o
	goto r
dA:
	hh = int32(1) << (uint(he) % 32)
	goto dB
bN:
	oW = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ho = 1
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = oW - ho
	af = aE
	A = W
	ag = o | ho
	goto r
bO:
	da = hr
	goto bP
bQ:
	ht = hs << (uint(hq) % 32)
	goto bR
bS:
	if db != 0 {
		goto dC
	}
	hy = 0
dD:
	af = dd
	A = db + hy<<2 + dc<<5
	ag = o
	goto r
dC:
	hy = int32(1) << (uint(hv) % 32)
	goto dD
dE:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	o3 = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	di = o3
	hI = hH << 2
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(di)))
	if uint32(hG-o4) <= 1048575 {
		goto e
	}
	hJ = 4
	hK = hI - hJ
	if hK != 0 {
		di = di + hJ
		hI = hK
		goto dF
	}
	goto bV
bW:
	o5 = *(*int32)(unsafe.Add(a, uint32(bw)+80))
	dj = o5
	hM = hL << 2
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(dj)))
	if uint32(hG-o6) <= 1048575 {
		goto e
	}
	hN = 4
	hO = hM - hN
	if hO != 0 {
		dj = dj + hN
		hM = hO
		goto dG
	}
	goto bX
bY:
	m.StepsLeft = b - 1
	o8 = Fn1535(m, w, w+28)
	a = m.M
	b = m.StepsLeft
	if o8 == 0 {
		goto dE
	}
	goto bZ
b0:
	hR = A + 24
	*(*int32)(unsafe.Add(a, uint32(aG)+4)) = hR
	hS = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if hS == 0 {
		goto ae
	}
	hT = *(*int32)(unsafe.Add(a, uint32(H)+4))
	ai = hT
	aH = hR
dH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
	if dk != 0 {
		goto dI
	}
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
au:
	hV = 4
	hW = ai + hV
	if uint32(hW) < uint32(hT+hS<<2) {
		ai = hW
		aH = aH + hV
		goto dH
	}
	goto ae
dI:
	hU = dk & -1048576
	aI = *(*int32)(unsafe.Add(a, uint32(hU)))
	if aI == 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = ai
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+273)))
	if pg != 1 {
		goto U
	}
	ph = *(*int32)(unsafe.Add(a, uint32(aI)+156))
	if ph == ai {
		goto dJ
	}
	m.StepsLeft = b - 1
	Fn1413(m, aI+128, ah+8)
	a = m.M
	b = m.StepsLeft
U:
	*(*int32)(unsafe.Add(a, uint32(aH))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(hU)))
	if dl == 0 {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = aH
	m.StepsLeft = b - 1
	Fn1422(m, dl, dl+128, ah+12, 20)
	a = m.M
	b = m.StepsLeft
	goto au
dJ:
	*(*int32)(unsafe.Add(a, uint32(aI)+156)) = 0
	goto U
bI:
	pj = m.G1
	aj = dm
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == 0 {
		goto a
	}
	al = ak & -1048576
	hZ = *(*int32)(unsafe.Add(a, uint32(al)))
	if hZ == 0 {
		goto dL
	}
	aM = hZ
dM:
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = aj
	pt = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+273)))
	if pt != 1 {
		goto a
	}
	pu = *(*int32)(unsafe.Add(a, uint32(aM)+156))
	if pu == aj {
		goto dN
	}
	B = aM + 128
	pv = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if pv == 0 {
		goto a
	}
	aN = *(*int32)(unsafe.Add(a, uint32(B)+8))
	h2 = -2
	dp = *(*int32)(unsafe.Add(a, uint32(c+136)))
	h3 = dp * -480352335
	if uint32(h3) <= 1 {
		goto dO
	}
	bx = h3 & h2
dP:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	h5 = int32(uint32(bx) >> (uint(h4) % 32))
	h6 = h5 << 2
	h7 = aN + h6
	dq = *(*int32)(unsafe.Add(a, uint32(h7)))
	if dq == 0 {
		goto a
	}
	h8 = 32 - h4
	if aN != 0 {
		goto dQ
	}
	h9 = 0
dR:
	ia = aN + h9<<2
	if bx == dq&-2 {
		goto dS
	}
dT:
	ib = -1
	ic = int32(int64(ib<<(uint(h8)%32)) ^ int64(ib))
	id = ic & (h5 + 1)
	ie = aN + id<<2
	ig = *(*int32)(unsafe.Add(a, uint32(ie)))
	if ig == 0 {
		goto a
	}
	dr = 2
	ds = ig
	dt = id
	ih = ie
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bx == ds&-2 {
		goto dV
	}
dW:
	ii = (dr + dt) & ic
	ij = aN + ii<<2
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	if ik != 0 {
		dr = dr + 1
		ds = ik
		dt = ii
		ih = ij
		goto dU
	}
a:
	io = aj + 4
	if uint32(io) < uint32(dm+hY<<2) {
		aj = io
		goto dK
	}
	pD = *(*int32)(unsafe.Add(a, uint32(c)+100))
	bz = pD
	goto bJ
dL:
	dn = *(*int32)(unsafe.Add(a, uint32(al)+32))
	pk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dn)+8))))
	if pk == 0 {
		goto a
	}
	pl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al+int32(uint32(ak)>>6)&16380-192)))))
	if int32(uint32(pl)>>(uint(int32(uint32(ak)>>3))%32))&1 != 0 {
		do = al
		goto av
	}
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+16)))
	if pm == 1 {
		goto dX
	}
dY:
	pq = *(*int32)(unsafe.Add(a, uint32(dn)+4))
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(ak&-4096)+4)))
	ps = *(*int32)(unsafe.Add(a, uint32(pr<<2)+uint32(_consts[45])))
	m.StepsLeft = b - 1
	Fn3508(m, pq, ak, ps)
	a = m.M
	b = m.StepsLeft
	h0 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if h0 == 0 {
		goto a
	}
	do = h0 & -1048576
av:
	h1 = *(*int32)(unsafe.Add(a, uint32(do)))
	if h1 == 0 {
		goto a
	}
	aM = h1
	goto dM
dX:
	pn = *(*int32)(unsafe.Add(a, uint32(al)+4))
	po = *(*int32)(unsafe.Add(a, uint32(pn)+68))
	pp = *(*int32)(unsafe.Add(a, uint32(pj+172)))
	if po != pp {
		do = al
		goto av
	}
	goto dY
dN:
	*(*int32)(unsafe.Add(a, uint32(aM)+156)) = 0
	goto a
dO:
	bx = h2
	goto dP
dQ:
	h9 = int32(1) << (uint(h8) % 32)
	goto dR
aw:
	if uint32(du) < 2 {
		goto a
	}
	if du&1 != 0 {
		goto dZ
	}
	*(*int32)(unsafe.Add(a, uint32(dv))) = 0
d0:
	pz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	im = 1
	in = pz - im
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = in
	pA = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	pB = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if pB != 0 {
		goto d1
	}
	by = 0
d2:
	if base.B2i32(uint32(by) < 5)|base.B2i32(uint32(int32(uint32(by)>>2)) < uint32(in)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	pC = Fn1135(m, B, int32(uint32(by)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
dS:
	pw = *(*int32)(unsafe.Add(a, uint32(h6+ia)))
	if pw == dp {
		du = dq
		dv = h7
		goto aw
	}
	goto dT
dV:
	px = *(*int32)(unsafe.Add(a, uint32(ia+dt<<2)))
	if px == dp {
		du = ds
		dv = ih
		goto aw
	}
	goto dW
dZ:
	il = 1
	*(*int32)(unsafe.Add(a, uint32(dv))) = il
	py = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = py + il
	goto d0
d1:
	by = im << (uint(32-pA) % 32)
	goto d2
bK:
	pE = *(*int32)(unsafe.Add(a, uint32(c)+108))
	iq = pE << 2
	ir = *(*int32)(unsafe.Add(a, uint32(c)+96))
	pF = m.G1
	pG = *(*int32)(unsafe.Add(a, uint32(pF+160)))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)+16))
	if pH == 5 {
		goto d3
	}
d4:
	pJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ir)+48)), base.Ui32(iq)))
	m.StepsLeft = b - 1
	Fn1062(m, bz)
	a = m.M
	b = m.StepsLeft
	goto bL
d3:
	pI = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ir)+56)), base.Ui32(iq)))
	goto d4
bA:
	m.StepsLeft = b - 1
	pL = Fn1421(m, P+8, 1)
	a = m.M
	b = m.StepsLeft
	if pL == 0 {
		goto N
	}
	pM = *(*int32)(unsafe.Add(a, uint32(P)+16))
	it = pM
	goto bB
d5:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	pP = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	dx = pP
	iy = ix << 2
d6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(dx)))
	if uint32(iw-pQ) <= 1048575 {
		goto d
	}
	iz = 4
	iA = iy - iz
	if iA != 0 {
		dx = dx + iz
		iy = iA
		goto d6
	}
	goto bD
bE:
	pR = *(*int32)(unsafe.Add(a, uint32(bA)+80))
	dy = pR
	iC = iB << 2
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pS = *(*int32)(unsafe.Add(a, uint32(dy)))
	if uint32(iw-pS) <= 1048575 {
		goto d
	}
	iD = 4
	iE = iC - iD
	if iE != 0 {
		dy = dy + iD
		iC = iE
		goto d7
	}
	goto bF
bG:
	m.StepsLeft = b - 1
	pU = Fn1535(m, an, am+156)
	a = m.M
	b = m.StepsLeft
	if pU == 0 {
		goto d5
	}
	goto bH
d8:
	rv = m.G0
	h = rv - 16
	m.G0 = h
	jZ = c + 92
	j0 = *(*int32)(unsafe.Add(a, uint32(jZ)))
	d9 = c + 56
	mA = *(*int64)(unsafe.Add(a, uint32(d9)))
	mB = mA & -4294967296
	if mB == -523986010112 {
		goto d9
	}
	mD = *(*int64)(unsafe.Add(a, uint32(j0+24)))
	ks = base.I32_wrap_i64(mD)
	rS = *(*int32)(unsafe.Add(a, uint32(ks)+20))
	if rS == 0 {
		goto w
	}
	x = base.I32_wrap_i64(mA)
	if mB == -485331304448 {
		goto ea
	}
	kt = 0
	if x == kt {
		er = kt
		goto ax
	}
	a0 = 0
	ku = x & -1048576
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	if kv == a0 {
		goto eb
	}
	rW = *(*int32)(unsafe.Add(a, uint32(x-8)))
	kw = rW & 3
ec:
	if kw != 0 {
		goto ay
	}
	rX = *(*int32)(unsafe.Add(a, uint32(x)))
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(rX)+4)))
	if rY&16 == 0 {
		goto ay
	}
	rZ = *(*int32)(unsafe.Add(a, uint32(x)+8))
	mE = *(*int64)(unsafe.Add(a, uint32(rZ-8)))
	if 1 < uint64(mE) {
		mF = mE
		goto az
	}
	eq = 0
aA:
	if eq == 0 {
		goto w
	}
	r4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	er = r4
ax:
	if mD&-4294967296 != -523986010112 {
		goto ed
	}
	Y = 0
ee:
	es = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	kL = -2
	kM = er * -1640531527
	if uint32(kM) <= 1 {
		goto ef
	}
	bV = kM & kL
eg:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	et = int32(uint32(bV) >> (uint(kN) % 32))
	bW = es + et<<2
	kO = *(*int32)(unsafe.Add(a, uint32(bW)))
	if kO == 0 {
		goto w
	}
	if kO&-2 != bV {
		goto x
	}
	if es != 0 {
		goto eh
	}
	kP = 0
ei:
	bX = es + kP<<2 + et<<5
	ff = *(*int64)(unsafe.Add(a, uint32(bX)))
	if 18446743528248705024 <= uint64(ff) {
		goto ej
	}
	kQ = 0
ek:
	bk = *(*int64)(unsafe.Add(a, uint32(d9)))
	if 18446743528248705024 <= uint64(bk) {
		goto el
	}
	kR = 0
em:
	if kQ != kR {
		goto x
	}
	u = base.I32_wrap_i64(ff)
	if bk&-4294967296 == -485331304448 {
		goto en
	}
	eu = base.I32_wrap_i64(bk)
	if u == eu {
		y = bX
		J = bW
		goto i
	}
	kS = 0
	if base.B2i32(u == kS)|base.B2i32(eu == kS) != 0 {
		goto x
	}
	a3 = 0
	kT = u & -1048576
	kU = *(*int32)(unsafe.Add(a, uint32(kT)))
	if kU == a3 {
		goto eo
	}
	r7 = *(*int32)(unsafe.Add(a, uint32(u-8)))
	kV = r7 & 3
ep:
	if kV != 0 {
		goto aB
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(u)))
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(r8)+4)))
	if r9&16 == 0 {
		goto aB
	}
	sa = *(*int32)(unsafe.Add(a, uint32(u)+8))
	mG = *(*int64)(unsafe.Add(a, uint32(sa-8)))
	if 1 < uint64(mG) {
		mH = mG
		goto aC
	}
	eA = 0
aD:
	if eA == 0 {
		goto x
	}
	tG = *(*int64)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	sf = Fn1423(m, eu, h+8)
	a = m.M
	b = m.StepsLeft
	if sf == 0 {
		goto I
	}
	tH = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if tG == tH {
		y = bX
		J = bW
		goto i
	}
x:
	la = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	lb = -1
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	lc = 32 - sg
	ld = int32(int64(lb<<(uint(lc)%32)) ^ int64(lb))
	eB = ld & (et + 1)
	le = la + eB<<2
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	if lf == 0 {
		goto w
	}
	lg = 2
	lh = eB
	li = lf
	eC = lg
	a6 = la + int32(1)<<(uint(lc)%32)<<(uint(lg)%32) + eB<<5
	b1 = le
eq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if li&-2 != bV {
		goto y
	}
	fg = *(*int64)(unsafe.Add(a, uint32(a6)))
	if 18446743528248705024 <= uint64(fg) {
		goto er
	}
	lj = 0
es:
	bl = *(*int64)(unsafe.Add(a, uint32(d9)))
	if 18446743528248705024 <= uint64(bl) {
		goto et
	}
	lk = 0
eu:
	if lj != lk {
		goto y
	}
	v = base.I32_wrap_i64(fg)
	if bl&-4294967296 == -485331304448 {
		goto ev
	}
	eD = base.I32_wrap_i64(bl)
	if v == eD {
		y = a6
		J = b1
		goto i
	}
	ll = 0
	if base.B2i32(v == ll)|base.B2i32(eD == ll) != 0 {
		goto y
	}
	a7 = 0
	lm = v & -1048576
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	if ln == a7 {
		goto ew
	}
	sj = *(*int32)(unsafe.Add(a, uint32(v-8)))
	lo = sj & 3
ex:
	if lo != 0 {
		goto aE
	}
	sk = *(*int32)(unsafe.Add(a, uint32(v)))
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(sk)+4)))
	if sl&16 == 0 {
		goto aE
	}
	sm = *(*int32)(unsafe.Add(a, uint32(v)+8))
	mI = *(*int64)(unsafe.Add(a, uint32(sm-8)))
	if 1 < uint64(mI) {
		mJ = mI
		goto aF
	}
	eJ = 0
aG:
	if eJ == 0 {
		goto y
	}
	tJ = *(*int64)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	sr = Fn1423(m, eD, h+8)
	a = m.M
	b = m.StepsLeft
	if sr == 0 {
		goto I
	}
	tK = *(*int64)(unsafe.Add(a, uint32(h)+8))
	if tJ == tK {
		y = a6
		J = b1
		goto i
	}
y:
	eK = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	ss = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if eK != 0 {
		goto ey
	}
	lD = 0
ez:
	lE = 2
	eL = (lh + eC) & ld
	lF = eK + eL<<(uint(lE)%32)
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	if lG != 0 {
		lh = eL
		li = lG
		eC = eC + 1
		a6 = eK + lD<<(uint(lE)%32) + eL<<5
		b1 = lF
		goto eq
	}
w:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8620232
	base.Wasm_trap_unreachable()
	for {
	}
by:
	dz = c + 32
	aO = c + 72
	iF = *(*int32)(unsafe.Add(a, uint32(aO)))
	iG = iF & -1048576
	p1 = *(*int32)(unsafe.Add(a, uint32(iG)))
	if p1 == 0 {
		goto eA
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(iF-8)))
	iH = p2 & -4
eB:
	ao = *(*int32)(unsafe.Add(a, uint32(iH)))
	iI = *(*int32)(unsafe.Add(a, uint32(ao)+2304))
	if iI == 0 {
		goto eC
	}
	X = iI
eD:
	p3 = m.G0
	d = p3 - 48
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = aO
	mr = *(*int64)(unsafe.Add(a, uint32(aO)))
	dB = base.I32_wrap_i64(mr)
	if mr&-4294967296 == -485331304448 {
		goto eE
	}
	iJ = 0
	if dB == iJ {
		dC = iJ
		goto aH
	}
	m.StepsLeft = b - 1
	p5 = Fn1423(m, dB, d)
	a = m.M
	b = m.StepsLeft
	if p5 == 0 {
		i9 = 0
		goto aI
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(d)))
	dC = p6
aH:
	iK = dC * -1640531527
	if uint32(iK) <= 1 {
		goto eF
	}
	ap = iK & -2
eG:
	dD = *(*int32)(unsafe.Add(a, uint32(X)+48))
	if dD == 0 {
		i9 = ap
		goto aI
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(X)+40)))
	dE = int32(uint32(ap) >> (uint(iL) % 32))
	iM = 2
	dF = dD + dE<<(uint(iM)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dF
	iN = dD + int32(1)<<(uint(32-iL)%32)<<(uint(iM)%32) + dE*24
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = iN
	iO = *(*int32)(unsafe.Add(a, uint32(dF)))
	if iO == 0 {
		goto eH
	}
	if iO&-2 != ap {
		goto j
	}
	fb = *(*int64)(unsafe.Add(a, uint32(iN)))
	if 18446743528248705024 <= uint64(fb) {
		goto eI
	}
	iP = 0
eJ:
	bg = *(*int64)(unsafe.Add(a, uint32(aO)))
	if 18446743528248705024 <= uint64(bg) {
		goto eK
	}
	iQ = 0
eL:
	if iP != iQ {
		goto j
	}
	s = base.I32_wrap_i64(fb)
	if bg&-4294967296 == -485331304448 {
		goto eM
	}
	dG = base.I32_wrap_i64(bg)
	if s == dG {
		goto aJ
	}
	iR = 0
	if base.B2i32(s == iR)|base.B2i32(dG == iR) != 0 {
		goto j
	}
	aP = 0
	iS = s & -1048576
	iT = *(*int32)(unsafe.Add(a, uint32(iS)))
	if iT == aP {
		goto eN
	}
	p9 = *(*int32)(unsafe.Add(a, uint32(s-8)))
	iU = p9 & 3
eO:
	if iU != 0 {
		goto aK
	}
	qa = *(*int32)(unsafe.Add(a, uint32(s)))
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(qa)+4)))
	if qb&16 == 0 {
		goto aK
	}
	qc = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ms = *(*int64)(unsafe.Add(a, uint32(qc-8)))
	if 1 < uint64(ms) {
		mt = ms
		goto aL
	}
	dM = 0
aM:
	if dM == 0 {
		goto j
	}
	tv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	qh = Fn1423(m, dG, d)
	a = m.M
	b = m.StepsLeft
	if qh == 0 {
		goto eP
	}
	tw = *(*int64)(unsafe.Add(a, uint32(d)))
	if tv != tw {
		goto j
	}
aJ:
	tx = *(*int64)(unsafe.Add(a, uint32(d)+40))
	bi = tx
aN:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = ap
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = bi
	jE = base.I32_wrap_i64(bi)
	if jE == 0 {
		goto aO
	}
	qz = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bi)>>32)))))
	if 1 < uint32(qz) {
		bI = jE
		goto eQ
	}
aO:
	mw = base.I64_extend_i32_u(d | 1)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = mw
	*(*int64)(unsafe.Add(a, uint32(d))) = mw
	jF = 0
	m.StepsLeft = b - 1
	qA = Fn3455(m, X+32, d+16, d+28, d)
	a = m.M
	b = m.StepsLeft
	if qA == jF {
		jX = jF
		goto eR
	}
	qB = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bI = qB
eQ:
	cg = *(*int64)(unsafe.Add(a, uint32(bI)+8))
	I = *(*int32)(unsafe.Add(a, uint32(dz)))
	bj = base.I64_extend_i32_u(I)
	*(*int64)(unsafe.Add(a, uint32(bI)+8)) = bj
	jG = I + 16
	mx = *(*int64)(unsafe.Add(a, uint32(jG)))
	if uint64(mx) < 18446743571198377984 {
		goto z
	}
	aV = base.I32_wrap_i64(mx)
	bJ = aV & -1048576
	qC = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if qC != 0 {
		goto z
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(bJ)+32))
	qD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d3)+8))))
	if qD == 0 {
		goto z
	}
	qE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bJ+int32(uint32(aV)>>6)&16380-192)))))
	if int32(uint32(qE)>>(uint(int32(uint32(aV)>>3))%32))&1 != 0 {
		goto z
	}
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(d3)+16)))
	if qF == 1 {
		goto eS
	}
eT:
	qK = *(*int32)(unsafe.Add(a, uint32(d3)+4))
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(aV&-4096)+4)))
	qM = *(*int32)(unsafe.Add(a, uint32(qL<<2)+uint32(_consts[45])))
	m.StepsLeft = b - 1
	Fn3508(m, qK, aV, qM)
	a = m.M
	b = m.StepsLeft
z:
	*(*int64)(unsafe.Add(a, uint32(jG))) = cg
	if uint64(cg) < 18446743571198377984 {
		goto k
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cg)&-1048576)))
	if j == 0 {
		goto k
	}
	jH = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if jH != I {
		goto eU
	}
	qN = *(*int32)(unsafe.Add(a, uint32(j)+192))
	switch qN {
	case 0:
		goto eV
	case 1:
		goto eW
	default:
	}
eU:
	qQ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if qQ != 1 {
		goto k
	}
	qR = *(*int32)(unsafe.Add(a, uint32(I&-1048576)))
	if qR != 0 {
		goto k
	}
	if jH != 0 {
		goto eX
	}
eY:
	*(*int64)(unsafe.Add(a, uint32(j)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = I
	qT = *(*int32)(unsafe.Add(a, uint32(j)+172))
	qU = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(qT) < uint32(qU) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
k:
	aq = base.I32_wrap_i64(cg)
	if aq&1 == 0 {
		goto eZ
	}
	*(*int64)(unsafe.Add(a, uint32(aq&-2)+8)) = bj
e0:
	jQ = 1
	fe = base.I64_extend_i32_u(bI + 8 | jQ)
	jR = I + 24
	mz = *(*int64)(unsafe.Add(a, uint32(jR)))
	if uint64(mz) < 18446743571198377984 {
		goto A
	}
	aX = base.I32_wrap_i64(mz)
	bM = aX & -1048576
	rd = *(*int32)(unsafe.Add(a, uint32(bM)))
	if rd != 0 {
		goto A
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(bM)+32))
	re = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d7)+8))))
	if re == 0 {
		goto A
	}
	rf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bM+int32(uint32(aX)>>6)&16380-192)))))
	if int32(uint32(rf)>>(uint(int32(uint32(aX)>>3))%32))&1 != 0 {
		goto A
	}
	rg = int32(*(*uint8)(unsafe.Add(a, uint32(d7)+16)))
	if rg == 1 {
		goto e1
	}
e2:
	rl = *(*int32)(unsafe.Add(a, uint32(d7)+4))
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(aX&-4096)+4)))
	rn = *(*int32)(unsafe.Add(a, uint32(rm<<2)+uint32(_consts[45])))
	m.StepsLeft = b - 1
	Fn3508(m, rl, aX, rn)
	a = m.M
	b = m.StepsLeft
A:
	*(*int64)(unsafe.Add(a, uint32(jR))) = fe
	if uint64(fe) < 18446743571198377984 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(fe)&-1048576)))
	if l == 0 {
		goto l
	}
	jS = *(*int32)(unsafe.Add(a, uint32(l)+188))
	if jS != I {
		goto V
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if 2 <= uint32(bN) {
		goto e3
	}
	rp = *(*int32)(unsafe.Add(a, uint32(l)+196))
	jT = rp + bN
	if jT == 0 {
		goto V
	}
	d8 = jT
e4:
	jU = base.B2i32(bN != 0)
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = jU
	jV = 2
	if uint32(d8) <= uint32(jV) {
		goto e5
	}
	jW = d8
e6:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = jW - jU
e7:
	jX = jQ
eR:
	m.G0 = d + 48
	if jX != 0 {
		jY = 1
		goto e8
	}
e9:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	jY = 0
e8:
	if jY == 0 {
		goto d8
	}
	goto bz
fa:
	*(*int32)(unsafe.Add(a, uint32(ao)+2304)) = 0
	goto e9
eA:
	iH = iG + 32
	goto eB
eC:
	m.StepsLeft = b - 1
	i = Fn1061(m, 96)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto fa
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = dA
	e9 = 0
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = e9
	fa = 27
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = fa
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = dA
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = e9
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = fa
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = dA
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = e9
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = fa
	*(*int32)(unsafe.Add(a, uint32(i))) = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+2304)) = i
	X = i
	goto eD
j:
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(X)+40)))
	ja = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(ja)
	jb = -1
	ty = *(*int64)(unsafe.Add(a, uint32(d)+32))
	jc = dE
	dO = dF
	dP = 1
	jd = ja
	fc = ty
fb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	je = d + 32
	if jd != 0 {
		dQ = je
		cf = fc
		dR = 1
		goto aP
	}
	jf = *(*int32)(unsafe.Add(a, uint32(dO)))
	if jf == 1 {
		goto fc
	}
	*(*int32)(unsafe.Add(a, uint32(dO))) = jf | 1
	dQ = d + 40
	cf = fc
	dR = 0
aP:
	dS = *(*int32)(unsafe.Add(a, uint32(X)+48))
	dT = (jc + dP) & int32(int64(jb<<(uint(32-qk)%32))^int64(jb))
	dU = dS + dT<<2
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = dU
	ql = int32(*(*uint8)(unsafe.Add(a, uint32(X)+40)))
	if dS != 0 {
		goto fd
	}
	jg = 0
fe:
	jh = dS + jg<<2 + dT*24
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = jh
	ji = *(*int32)(unsafe.Add(a, uint32(dU)))
	if ji == 0 {
		bH = dQ
		goto K
	}
	if ji&-2 != ap {
		goto B
	}
	fd = *(*int64)(unsafe.Add(a, uint32(jh)))
	if 18446743528248705024 <= uint64(fd) {
		goto ff
	}
	jj = 0
fg:
	bh = *(*int64)(unsafe.Add(a, uint32(aO)))
	if 18446743528248705024 <= uint64(bh) {
		goto fh
	}
	jk = 0
fi:
	if jj != jk {
		goto B
	}
	t = base.I32_wrap_i64(fd)
	if bh&-4294967296 == -485331304448 {
		goto fj
	}
	jl = d + 40
	dV = base.I32_wrap_i64(bh)
	if t == dV {
		bH = jl
		goto K
	}
	jm = 0
	if base.B2i32(t == jm)|base.B2i32(dV == jm) != 0 {
		goto B
	}
	aS = 0
	jn = t & -1048576
	jo = *(*int32)(unsafe.Add(a, uint32(jn)))
	if jo == aS {
		goto fk
	}
	qo = *(*int32)(unsafe.Add(a, uint32(t-8)))
	jp = qo & 3
fl:
	if jp != 0 {
		goto aQ
	}
	qp = *(*int32)(unsafe.Add(a, uint32(t)))
	qq = int32(*(*uint8)(unsafe.Add(a, uint32(qp)+4)))
	if qq&16 == 0 {
		goto aQ
	}
	qr = *(*int32)(unsafe.Add(a, uint32(t)+8))
	mu = *(*int64)(unsafe.Add(a, uint32(qr-8)))
	if 1 < uint64(mu) {
		mv = mu
		goto aR
	}
	d1 = 0
aS:
	if d1 == 0 {
		goto B
	}
	tB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	qw = Fn1423(m, dV, d)
	a = m.M
	b = m.StepsLeft
	if qw == 0 {
		goto fm
	}
	tC = *(*int64)(unsafe.Add(a, uint32(d)))
	if tB == tC {
		bH = jl
		goto K
	}
B:
	jc = dT
	dO = dU
	dP = dP + 1
	jd = dR
	fc = cf
	goto fb
eP:
	qi = m.G0
	Q = qi - 1056
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = 8524949
	dN = Q + 32
	m.StepsLeft = b - 1
	Fn3720(m, dN, 8452071, Q+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(Q)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(Q))) = dN
	qj = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	Fn973(m, qj, 8631474, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[38])) = dN
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = i9
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	goto aO
eE:
	p4 = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	dC = p4
	goto aH
eF:
	ap = -2
	goto eG
eH:
	tt = *(*int64)(unsafe.Add(a, uint32(d)+40))
	bi = tt
	goto aN
eI:
	iP = base.I32_wrap_i64(int64(uint64(fb)>>32)) & 15
	goto eJ
eK:
	iQ = base.I32_wrap_i64(int64(uint64(bg)>>32)) & 15
	goto eL
eM:
	if s == base.I32_wrap_i64(bg) {
		goto aJ
	}
	goto j
C:
	dM = aR
	goto aM
aL:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = mt
	aR = 1
	goto C
aK:
	if iT != 0 {
		goto fn
	}
	iV = iS + 32
fo:
	dH = *(*int32)(unsafe.Add(a, uint32(iV)))
	qe = *(*int32)(unsafe.Add(a, uint32(dH)+1724))
	if qe == 0 {
		goto fp
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(dH)+1720))
	iW = -2
	iX = s * -480352335
	if uint32(iX) <= 1 {
		goto fq
	}
	bB = iX & iW
fr:
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(dH)+1712)))
	bC = int32(uint32(bB) >> (uint(iY) % 32))
	dI = *(*int32)(unsafe.Add(a, uint32(aQ+bC<<2)))
	if dI == 0 {
		aR = aP
		goto C
	}
	iZ = 32 - iY
	if aQ != 0 {
		goto fs
	}
	i0 = 0
ft:
	dJ = aQ + i0<<2
	if bB == dI&-2 {
		goto fu
	}
fv:
	i1 = -1
	i2 = int32(int64(i1<<(uint(iZ)%32)) ^ int64(i1))
	i3 = i2 & (bC + 1)
	i4 = *(*int32)(unsafe.Add(a, uint32(aQ+i3<<2)))
	if i4 == 0 {
		aR = aP
		goto C
	}
	bD = i3
	dK = i4
	dL = 2
fw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bB == dK&-2 {
		goto fx
	}
fy:
	i5 = (bD + dL) & i2
	i6 = *(*int32)(unsafe.Add(a, uint32(aQ+i5<<2)))
	if i6 != 0 {
		bD = i5
		dK = i6
		dL = dL + 1
		goto fw
	}
	aR = aP
	goto C
eN:
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7<<2)+uint32(_consts[44])))
	iU = p8
	goto eO
fn:
	qd = *(*int32)(unsafe.Add(a, uint32(s-8)))
	iV = qd & -4
	goto fo
fp:
	dM = 0
	goto aM
fq:
	bB = iW
	goto fr
fs:
	i0 = int32(1) << (uint(iZ) % 32)
	goto ft
aT:
	if uint32(i8) < 2 {
		aR = aP
		goto C
	}
	tu = *(*int64)(unsafe.Add(a, uint32(dJ+i7<<4)+8))
	mt = tu
	goto aL
fu:
	qf = *(*int32)(unsafe.Add(a, uint32(dJ+bC<<4)))
	if qf == s {
		i7 = bC
		i8 = dI
		goto aT
	}
	goto fv
fx:
	qg = *(*int32)(unsafe.Add(a, uint32(dJ+bD<<4)))
	if qg == s {
		i7 = bD
		i8 = dK
		goto aT
	}
	goto fy
K:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = cf
	tD = *(*int64)(unsafe.Add(a, uint32(bH)))
	bi = tD
	goto aN
fm:
	qx = m.G0
	R = qx - 1056
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+16)) = 8524949
	d2 = R + 32
	m.StepsLeft = b - 1
	Fn3720(m, d2, 8452071, R+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(R))) = d2
	qy = *(*int32)(unsafe.Add(a, _consts[37]))
	m.StepsLeft = b - 1
	Fn973(m, qy, 8631474, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[38])) = d2
	base.Wasm_trap_unreachable()
	for {
	}
fc:
	tz = *(*int64)(unsafe.Add(a, uint32(d)+40))
	dQ = je
	cf = tz
	dR = 1
	goto aP
fd:
	jg = int32(1) << (uint(32-ql) % 32)
	goto fe
ff:
	jj = base.I32_wrap_i64(int64(uint64(fd)>>32)) & 15
	goto fg
fh:
	jk = base.I32_wrap_i64(int64(uint64(bh)>>32)) & 15
	goto fi
fj:
	if t != base.I32_wrap_i64(bh) {
		goto B
	}
	bH = d + 40
	goto K
D:
	d1 = aU
	goto aS
aR:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = mv
	aU = 1
	goto D
aQ:
	if jo != 0 {
		goto fz
	}
	jq = jn + 32
fA:
	dW = *(*int32)(unsafe.Add(a, uint32(jq)))
	qt = *(*int32)(unsafe.Add(a, uint32(dW)+1724))
	if qt == 0 {
		goto fB
	}
	aT = *(*int32)(unsafe.Add(a, uint32(dW)+1720))
	jr = -2
	js = t * -480352335
	if uint32(js) <= 1 {
		goto fC
	}
	bE = js & jr
fD:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+1712)))
	bF = int32(uint32(bE) >> (uint(jt) % 32))
	dX = *(*int32)(unsafe.Add(a, uint32(aT+bF<<2)))
	if dX == 0 {
		aU = aS
		goto D
	}
	ju = 32 - jt
	if aT != 0 {
		goto fE
	}
	jv = 0
fF:
	dY = aT + jv<<2
	if bE == dX&-2 {
		goto fG
	}
fH:
	jw = -1
	jx = int32(int64(jw<<(uint(ju)%32)) ^ int64(jw))
	jy = jx & (bF + 1)
	jz = *(*int32)(unsafe.Add(a, uint32(aT+jy<<2)))
	if jz == 0 {
		aU = aS
		goto D
	}
	bG = jy
	dZ = jz
	d0 = 2
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bE == dZ&-2 {
		goto fJ
	}
fK:
	jA = (bG + d0) & jx
	jB = *(*int32)(unsafe.Add(a, uint32(aT+jA<<2)))
	if jB != 0 {
		bG = jA
		dZ = jB
		d0 = d0 + 1
		goto fI
	}
	aU = aS
	goto D
fk:
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	qn = *(*int32)(unsafe.Add(a, uint32(qm<<2)+uint32(_consts[44])))
	jp = qn
	goto fl
fz:
	qs = *(*int32)(unsafe.Add(a, uint32(t-8)))
	jq = qs & -4
	goto fA
fB:
	d1 = 0
	goto aS
fC:
	bE = jr
	goto fD
fE:
	jv = int32(1) << (uint(ju) % 32)
	goto fF
aU:
	if uint32(jD) < 2 {
		aU = aS
		goto D
	}
	tA = *(*int64)(unsafe.Add(a, uint32(dY+jC<<4)+8))
	mv = tA
	goto aR
fG:
	qu = *(*int32)(unsafe.Add(a, uint32(dY+bF<<4)))
	if qu == t {
		jC = bF
		jD = dX
		goto aU
	}
	goto fH
fJ:
	qv = *(*int32)(unsafe.Add(a, uint32(dY+bG<<4)))
	if qv == t {
		jC = bG
		jD = dZ
		goto aU
	}
	goto fK
eS:
	qG = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	qH = *(*int32)(unsafe.Add(a, uint32(qG)+68))
	qI = m.G1
	qJ = *(*int32)(unsafe.Add(a, uint32(qI+172)))
	if qH != qJ {
		goto z
	}
	goto eT
fL:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = 0
	jI = 1
	if uint32(d4) <= uint32(jI) {
		goto fM
	}
	jJ = d4
fN:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = jJ
	goto k
eV:
	qP = *(*int32)(unsafe.Add(a, uint32(j)+196))
	d4 = qP
	goto aV
eW:
	qO = *(*int32)(unsafe.Add(a, uint32(j)+196))
	d4 = qO + 1
	goto aV
fM:
	jJ = jI
	goto fN
eX:
	m.StepsLeft = b - 1
	qS = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if qS == 0 {
		goto fL
	}
	goto eY
eZ:
	jK = aq + 24
	my = *(*int64)(unsafe.Add(a, uint32(jK)))
	if uint64(my) < 18446743571198377984 {
		goto E
	}
	aW = base.I32_wrap_i64(my)
	bK = aW & -1048576
	qV = *(*int32)(unsafe.Add(a, uint32(bK)))
	if qV != 0 {
		goto E
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(bK)+32))
	qW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d5)+8))))
	if qW == 0 {
		goto E
	}
	qX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK+int32(uint32(aW)>>6)&16380-192)))))
	if int32(uint32(qX)>>(uint(int32(uint32(aW)>>3))%32))&1 != 0 {
		goto E
	}
	qY = int32(*(*uint8)(unsafe.Add(a, uint32(d5)+16)))
	if qY == 1 {
		goto fO
	}
fP:
	q3 = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	q4 = int32(*(*uint8)(unsafe.Add(a, uint32(aW&-4096)+4)))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4<<2)+uint32(_consts[45])))
	m.StepsLeft = b - 1
	Fn3508(m, q3, aW, q5)
	a = m.M
	b = m.StepsLeft
E:
	*(*int64)(unsafe.Add(a, uint32(jK))) = bj
	if uint64(bj) < 18446743571198377984 {
		goto m
	}
	k = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bj)&-1048576)))
	if k == 0 {
		goto m
	}
	jL = *(*int32)(unsafe.Add(a, uint32(k)+188))
	if jL != aq {
		goto W
	}
	bL = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if 2 <= uint32(bL) {
		goto fQ
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(k)+196))
	jM = q7 + bL
	if jM == 0 {
		goto W
	}
	d6 = jM
fR:
	jN = base.B2i32(bL != 0)
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = jN
	jO = 2
	if uint32(d6) <= uint32(jO) {
		goto fS
	}
	jP = d6
fT:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = jP - jN
fU:
	goto e0
fO:
	qZ = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+68))
	q1 = m.G1
	q2 = *(*int32)(unsafe.Add(a, uint32(q1+172)))
	if q0 != q2 {
		goto E
	}
	goto fP
fV:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
m:
	goto fU
W:
	q8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if q8 != 1 {
		goto m
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(aq&-1048576)))
	if q9 != 0 {
		goto m
	}
	if jL != 0 {
		goto fW
	}
fX:
	*(*int64)(unsafe.Add(a, uint32(k)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = aq
	rb = *(*int32)(unsafe.Add(a, uint32(k)+172))
	rc = *(*int32)(unsafe.Add(a, uint32(k)+184))
	if uint32(rb) < uint32(rc) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 21)
	a = m.M
	b = m.StepsLeft
	goto m
fQ:
	if bL != 2 {
		goto W
	}
	q6 = *(*int32)(unsafe.Add(a, uint32(k)+196))
	d6 = q6 + 2
	goto fR
fS:
	jP = jO
	goto fT
fW:
	m.StepsLeft = b - 1
	ra = Fn1126(m, k+160, k+188)
	a = m.M
	b = m.StepsLeft
	if ra == 0 {
		goto fV
	}
	goto fX
e1:
	rh = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	ri = *(*int32)(unsafe.Add(a, uint32(rh)+68))
	rj = m.G1
	rk = *(*int32)(unsafe.Add(a, uint32(rj+172)))
	if ri != rk {
		goto A
	}
	goto e2
fY:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
l:
	goto e7
V:
	rq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+273)))
	if rq != 1 {
		goto l
	}
	rr = *(*int32)(unsafe.Add(a, uint32(I&-1048576)))
	if rr != 0 {
		goto l
	}
	if jS != 0 {
		goto fZ
	}
f0:
	*(*int64)(unsafe.Add(a, uint32(l)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = I
	rt = *(*int32)(unsafe.Add(a, uint32(l)+172))
	ru = *(*int32)(unsafe.Add(a, uint32(l)+184))
	if uint32(rt) < uint32(ru) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3388(m, l, 21)
	a = m.M
	b = m.StepsLeft
	goto l
e3:
	if bN != 2 {
		goto V
	}
	ro = *(*int32)(unsafe.Add(a, uint32(l)+196))
	d8 = ro + 2
	goto e4
e5:
	jW = jV
	goto e6
fZ:
	m.StepsLeft = b - 1
	rs = Fn1126(m, l+160, l+188)
	a = m.M
	b = m.StepsLeft
	if rs == 0 {
		goto fY
	}
	goto f0
f1:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8603695
	base.Wasm_trap_unreachable()
	for {
	}
f2:
	me = 0
	s2 = m.G0
	cc = s2 - 16
	m.G0 = cc
	*(*int32)(unsafe.Add(a, uint32(cc)+4)) = me
	*(*int32)(unsafe.Add(a, uint32(cc))) = me
	m.StepsLeft = b - 1
	s3 = Fn10873(m, 8584077, cc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[38])) = s3
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = h + 16
	goto ac
aW:
	if ma != 0 {
		goto b
	}
	sT = *(*int32)(unsafe.Add(a, uint32(jZ)))
	mK = *(*int64)(unsafe.Add(a, uint32(sT+24)))
	ca = base.I32_wrap_i64(mK)
	if mK&-4294967296 != -523986010112 {
		goto f3
	}
	bc = 0
f4:
	sU = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if sU&1 != 0 {
		goto f5
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 0
	m.StepsLeft = b - 1
	sX = Fn1414(m, y)
	a = m.M
	b = m.StepsLeft
f6:
	sY = *(*int32)(unsafe.Add(a, uint32(bc)+20))
	mc = 1
	md = sY - mc
	*(*int32)(unsafe.Add(a, uint32(bc)+20)) = md
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+8)))
	s0 = *(*int32)(unsafe.Add(a, uint32(ca)+16))
	if s0 != 0 {
		goto f7
	}
	cb = 0
f8:
	if base.B2i32(uint32(cb) < 5)|base.B2i32(uint32(int32(uint32(cb)>>2)) < uint32(md)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	s1 = Fn1425(m, ca, int32(uint32(cb)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto b
n:
	sS = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ma = sS
	goto aW
f9:
	D = ba + 128
	sK = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if sK == 0 {
		goto o
	}
	bb = *(*int32)(unsafe.Add(a, uint32(D)+8))
	lM = -2
	eQ = *(*int32)(unsafe.Add(a, uint32(h+8)))
	lN = eQ * -480352335
	if uint32(lN) <= 1 {
		goto ga
	}
	b8 = lN & lM
gb:
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	lP = int32(uint32(b8) >> (uint(lO) % 32))
	lQ = lP << 2
	lR = bb + lQ
	eR = *(*int32)(unsafe.Add(a, uint32(lR)))
	if eR == 0 {
		goto o
	}
	lS = 32 - lO
	if bb != 0 {
		goto gc
	}
	lT = 0
gd:
	lU = bb + lT<<2
	if b8 == eR&-2 {
		goto ge
	}
gf:
	lV = -1
	lW = int32(int64(lV<<(uint(lS)%32)) ^ int64(lV))
	lX = lW & (lP + 1)
	lY = bb + lX<<2
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	if lZ == 0 {
		goto o
	}
	eS = 2
	eT = lZ
	eU = lX
	l3 = lY
gg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b8 == eT&-2 {
		goto gh
	}
gi:
	l4 = (eS + eU) & lW
	l5 = bb + l4<<2
	l6 = *(*int32)(unsafe.Add(a, uint32(l5)))
	if l6 != 0 {
		eS = eS + 1
		eT = l6
		eU = l4
		l3 = l5
		goto gg
	}
o:
	goto n
i:
	sv = *(*int32)(unsafe.Add(a, uint32(J)))
	if uint32(sv) <= 1 {
		goto w
	}
	eM = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if eM == 0 {
		goto f2
	}
	lI = *(*int32)(unsafe.Add(a, uint32(y)+12))
	sw = *(*int32)(unsafe.Add(a, uint32(lI+eM<<2-4)))
	sx = *(*int32)(unsafe.Add(a, uint32(dz)))
	if sw != sx {
		goto f1
	}
	eN = eM - 1
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = eN
	b6 = lI + eN<<2
	T = *(*int32)(unsafe.Add(a, uint32(b6)))
	if T == 0 {
		ma = eN
		goto aW
	}
	b7 = T & -1048576
	lJ = *(*int32)(unsafe.Add(a, uint32(b7)))
	if lJ == 0 {
		goto gj
	}
	ba = lJ
gk:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = b6
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+273)))
	if sI != 1 {
		goto n
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(ba)+156))
	if sJ != b6 {
		goto f9
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+156)) = 0
	goto n
gl:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8603625
	base.Wasm_trap_unreachable()
	for {
	}
gm:
	lH = 0
	st = m.G0
	b5 = st - 16
	m.G0 = b5
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = lH
	*(*int32)(unsafe.Add(a, uint32(b5))) = lH
	m.StepsLeft = b - 1
	su = Fn10873(m, 8584077, b5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[38])) = su
	base.Wasm_trap_unreachable()
	for {
	}
d9:
	mC = *(*int64)(unsafe.Add(a, uint32(j0+32)))
	j1 = base.I32_wrap_i64(mC)
	if mC&-4294967296 != -523986010112 {
		goto gn
	}
	ea = 0
gp:
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+8))
	if eb == 0 {
		goto gm
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)+4))
	rw = *(*int32)(unsafe.Add(a, uint32(j2+eb<<2-4)))
	rx = *(*int32)(unsafe.Add(a, uint32(dz)))
	if rw != rx {
		goto gl
	}
	j3 = eb - 1
	*(*int32)(unsafe.Add(a, uint32(ea)+8)) = j3
	bO = j2 + j3<<2
	S = *(*int32)(unsafe.Add(a, uint32(bO)))
	if S == 0 {
		goto b
	}
	bP = S & -1048576
	j4 = *(*int32)(unsafe.Add(a, uint32(bP)))
	if j4 == 0 {
		goto gq
	}
	aY = j4
gr:
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = bO
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(aY)+273)))
	if rI != 1 {
		goto b
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(aY)+156))
	if bO == rJ {
		goto gs
	}
	C = aY + 128
	rK = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if rK == 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	j7 = -2
	ee = *(*int32)(unsafe.Add(a, uint32(h+8)))
	j8 = ee * -480352335
	if uint32(j8) <= 1 {
		goto gt
	}
	bQ = j8 & j7
gu:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ka = int32(uint32(bQ) >> (uint(j9) % 32))
	kb = ka << 2
	kc = aZ + kb
	ef = *(*int32)(unsafe.Add(a, uint32(kc)))
	if ef == 0 {
		goto p
	}
	kd = 32 - j9
	if aZ != 0 {
		goto gv
	}
	ke = 0
gw:
	kf = aZ + ke<<2
	if bQ == ef&-2 {
		goto gx
	}
gy:
	kg = -1
	kh = int32(int64(kg<<(uint(kd)%32)) ^ int64(kg))
	ki = kh & (ka + 1)
	kj = aZ + ki<<2
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	if kk == 0 {
		goto p
	}
	eg = 2
	eh = kk
	ei = ki
	kl = kj
gz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bQ == eh&-2 {
		goto gA
	}
gB:
	km = (eg + ei) & kh
	kn = aZ + km<<2
	ko = *(*int32)(unsafe.Add(a, uint32(kn)))
	if ko != 0 {
		eg = eg + 1
		eh = ko
		ei = km
		kl = kn
		goto gz
	}
p:
	goto b
gn:
	ea = j1
	goto gp
gq:
	ec = *(*int32)(unsafe.Add(a, uint32(bP)+32))
	ry = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ec)+8))))
	if ry == 0 {
		goto b
	}
	rz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bP+int32(uint32(S)>>6)&16380-192)))))
	if int32(uint32(rz)>>(uint(int32(uint32(S)>>3))%32))&1 != 0 {
		ed = S
		goto aX
	}
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(ec)+16)))
	if rA == 1 {
		goto gC
	}
gD:
	rF = *(*int32)(unsafe.Add(a, uint32(ec)+4))
	rG = int32(*(*uint8)(unsafe.Add(a, uint32(S&-4096)+4)))
	rH = *(*int32)(unsafe.Add(a, uint32(rG<<2)+uint32(_consts[45])))
	m.StepsLeft = b - 1
	Fn3508(m, rF, S, rH)
	a = m.M
	b = m.StepsLeft
	j5 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if j5 == 0 {
		goto b
	}
	ed = j5
aX:
	j6 = *(*int32)(unsafe.Add(a, uint32(ed&-1048576)))
	if j6 == 0 {
		goto b
	}
	aY = j6
	goto gr
gC:
	rB = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+68))
	rD = m.G1
	rE = *(*int32)(unsafe.Add(a, uint32(rD+172)))
	if rC != rE {
		ed = S
		goto aX
	}
	goto gD
gs:
	*(*int32)(unsafe.Add(a, uint32(aY)+156)) = 0
	goto b
gt:
	bQ = j7
	goto gu
gv:
	ke = int32(1) << (uint(kd) % 32)
	goto gw
aY:
	if uint32(ej) < 2 {
		goto p
	}
	if ej&1 != 0 {
		goto gE
	}
	*(*int32)(unsafe.Add(a, uint32(ek))) = 0
gF:
	rO = *(*int32)(unsafe.Add(a, uint32(C)+12))
	kq = 1
	kr = rO - kq
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = kr
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	rQ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if rQ != 0 {
		goto gG
	}
	bR = 0
gH:
	if base.B2i32(uint32(bR) < 5)|base.B2i32(uint32(int32(uint32(bR)>>2)) < uint32(kr)) != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	rR = Fn1135(m, C, int32(uint32(bR)>>1))
	a = m.M
	b = m.StepsLeft
	goto p
gx:
	rL = *(*int32)(unsafe.Add(a, uint32(kb+kf)))
	if rL == ee {
		ej = ef
		ek = kc
		goto aY
	}
	goto gy
gA:
	rM = *(*int32)(unsafe.Add(a, uint32(kf+ei<<2)))
	if rM == ee {
		ej = eh
		ek = kl
		goto aY
	}
	goto gB
gE:
	kp = 1
	*(*int32)(unsafe.Add(a, uint32(ek))) = kp
	rN = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = rN + kp
	goto gF
gG:
	bR = kq << (uint(32-rP) % 32)
	goto gH
ea:
	rT = *(*int32)(unsafe.Add(a, uint32(x)+8))
	er = rT
	goto ax
F:
	eq = a2
	goto aA
az:
	*(*int64)(unsafe.Add(a, uint32(h+8))) = mF
	a2 = 1
	goto F
ay:
	if kv != 0 {
		goto gI
	}
	kx = ku + 32
gJ:
	el = *(*int32)(unsafe.Add(a, uint32(kx)))
	r1 = *(*int32)(unsafe.Add(a, uint32(el)+1724))
	if r1 == 0 {
		goto gK
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(el)+1720))
	ky = -2
	kz = x * -480352335
	if uint32(kz) <= 1 {
		goto gL
	}
	bS = kz & ky
gM:
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(el)+1712)))
	bT = int32(uint32(bS) >> (uint(kA) % 32))
	em = *(*int32)(unsafe.Add(a, uint32(a1+bT<<2)))
	if em == 0 {
		a2 = a0
		goto F
	}
	kB = 32 - kA
	if a1 != 0 {
		goto gN
	}
	kC = 0
gO:
	en = a1 + kC<<2
	if bS == em&-2 {
		goto gP
	}
gQ:
	kD = -1
	kE = int32(int64(kD<<(uint(kB)%32)) ^ int64(kD))
	kF = kE & (bT + 1)
	kG = *(*int32)(unsafe.Add(a, uint32(a1+kF<<2)))
	if kG == 0 {
		a2 = a0
		goto F
	}
	bU = kF
	eo = kG
	ep = 2
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS == eo&-2 {
		goto gS
	}
gT:
	kH = (bU + ep) & kE
	kI = *(*int32)(unsafe.Add(a, uint32(a1+kH<<2)))
	if kI != 0 {
		bU = kH
		eo = kI
		ep = ep + 1
		goto gR
	}
	a2 = a0
	goto F
eb:
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(x&-4096)+4)))
	rV = *(*int32)(unsafe.Add(a, uint32(rU<<2)+uint32(_consts[44])))
	kw = rV
	goto ec
gI:
	r0 = *(*int32)(unsafe.Add(a, uint32(x-8)))
	kx = r0 & -4
	goto gJ
gK:
	eq = 0
	goto aA
gL:
	bS = ky
	goto gM
gN:
	kC = int32(1) << (uint(kB) % 32)
	goto gO
aZ:
	if uint32(kK) < 2 {
		a2 = a0
		goto F
	}
	tE = *(*int64)(unsafe.Add(a, uint32(en+kJ<<4)+8))
	mF = tE
	goto az
gP:
	r2 = *(*int32)(unsafe.Add(a, uint32(en+bT<<4)))
	if r2 == x {
		kJ = bT
		kK = em
		goto aZ
	}
	goto gQ
gS:
	r3 = *(*int32)(unsafe.Add(a, uint32(en+bU<<4)))
	if r3 == x {
		kJ = bU
		kK = eo
		goto aZ
	}
	goto gT
ed:
	Y = ks
	goto ee
ef:
	bV = kL
	goto eg
eh:
	kP = int32(1) << (uint(32-kN) % 32)
	goto ei
ej:
	kQ = base.I32_wrap_i64(int64(uint64(ff)>>32)) & 15
	goto ek
el:
	kR = base.I32_wrap_i64(int64(uint64(bk)>>32)) & 15
	goto em
en:
	if u != base.I32_wrap_i64(bk) {
		goto x
	}
	y = bX
	J = bW
	goto i
G:
	eA = a5
	goto aD
aC:
	*(*int64)(unsafe.Add(a, uint32(h))) = mH
	a5 = 1
	goto G
aB:
	if kU != 0 {
		goto gU
	}
	kW = kT + 32
gV:
	ev = *(*int32)(unsafe.Add(a, uint32(kW)))
	sc = *(*int32)(unsafe.Add(a, uint32(ev)+1724))
	if sc == 0 {
		goto gW
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ev)+1720))
	kX = -2
	kY = u * -480352335
	if uint32(kY) <= 1 {
		goto gX
	}
	bY = kY & kX
gY:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+1712)))
	bZ = int32(uint32(bY) >> (uint(kZ) % 32))
	ew = *(*int32)(unsafe.Add(a, uint32(a4+bZ<<2)))
	if ew == 0 {
		a5 = a3
		goto G
	}
	k0 = 32 - kZ
	if a4 != 0 {
		goto gZ
	}
	k1 = 0
g0:
	ex = a4 + k1<<2
	if bY == ew&-2 {
		goto g1
	}
g2:
	k2 = -1
	k3 = int32(int64(k2<<(uint(k0)%32)) ^ int64(k2))
	k4 = k3 & (bZ + 1)
	k5 = *(*int32)(unsafe.Add(a, uint32(a4+k4<<2)))
	if k5 == 0 {
		a5 = a3
		goto G
	}
	b0 = k4
	ey = k5
	ez = 2
g3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bY == ey&-2 {
		goto g4
	}
g5:
	k6 = (b0 + ez) & k3
	k7 = *(*int32)(unsafe.Add(a, uint32(a4+k6<<2)))
	if k7 != 0 {
		b0 = k6
		ey = k7
		ez = ez + 1
		goto g3
	}
	a5 = a3
	goto G
eo:
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	r6 = *(*int32)(unsafe.Add(a, uint32(r5<<2)+uint32(_consts[44])))
	kV = r6
	goto ep
gU:
	sb = *(*int32)(unsafe.Add(a, uint32(u-8)))
	kW = sb & -4
	goto gV
gW:
	eA = 0
	goto aD
gX:
	bY = kX
	goto gY
gZ:
	k1 = int32(1) << (uint(k0) % 32)
	goto g0
a0:
	if uint32(k9) < 2 {
		a5 = a3
		goto G
	}
	tF = *(*int64)(unsafe.Add(a, uint32(ex+k8<<4)+8))
	mH = tF
	goto aC
g1:
	sd = *(*int32)(unsafe.Add(a, uint32(ex+bZ<<4)))
	if sd == u {
		k8 = bZ
		k9 = ew
		goto a0
	}
	goto g2
g4:
	se = *(*int32)(unsafe.Add(a, uint32(ex+b0<<4)))
	if se == u {
		k8 = b0
		k9 = ey
		goto a0
	}
	goto g5
er:
	lj = base.I32_wrap_i64(int64(uint64(fg)>>32)) & 15
	goto es
et:
	lk = base.I32_wrap_i64(int64(uint64(bl)>>32)) & 15
	goto eu
ev:
	if v == base.I32_wrap_i64(bl) {
		y = a6
		J = b1
		goto i
	}
	goto y
H:
	eJ = a9
	goto aG
aF:
	*(*int64)(unsafe.Add(a, uint32(h))) = mJ
	a9 = 1
	goto H
aE:
	if ln != 0 {
		goto g6
	}
	lp = lm + 32
g7:
	eE = *(*int32)(unsafe.Add(a, uint32(lp)))
	so = *(*int32)(unsafe.Add(a, uint32(eE)+1724))
	if so == 0 {
		goto g8
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(eE)+1720))
	lq = -2
	lr = v * -480352335
	if uint32(lr) <= 1 {
		goto g9
	}
	b2 = lr & lq
ha:
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(eE)+1712)))
	b3 = int32(uint32(b2) >> (uint(ls) % 32))
	eF = *(*int32)(unsafe.Add(a, uint32(a8+b3<<2)))
	if eF == 0 {
		a9 = a7
		goto H
	}
	lt = 32 - ls
	if a8 != 0 {
		goto hb
	}
	lu = 0
hc:
	eG = a8 + lu<<2
	if b2 == eF&-2 {
		goto hd
	}
he:
	lv = -1
	lw = int32(int64(lv<<(uint(lt)%32)) ^ int64(lv))
	lx = lw & (b3 + 1)
	ly = *(*int32)(unsafe.Add(a, uint32(a8+lx<<2)))
	if ly == 0 {
		a9 = a7
		goto H
	}
	b4 = lx
	eH = ly
	eI = 2
hf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b2 == eH&-2 {
		goto hg
	}
hh:
	lz = (b4 + eI) & lw
	lA = *(*int32)(unsafe.Add(a, uint32(a8+lz<<2)))
	if lA != 0 {
		b4 = lz
		eH = lA
		eI = eI + 1
		goto hf
	}
	a9 = a7
	goto H
ew:
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	si = *(*int32)(unsafe.Add(a, uint32(sh<<2)+uint32(_consts[44])))
	lo = si
	goto ex
g6:
	sn = *(*int32)(unsafe.Add(a, uint32(v-8)))
	lp = sn & -4
	goto g7
g8:
	eJ = 0
	goto aG
g9:
	b2 = lq
	goto ha
hb:
	lu = int32(1) << (uint(lt) % 32)
	goto hc
a1:
	if uint32(lC) < 2 {
		a9 = a7
		goto H
	}
	tI = *(*int64)(unsafe.Add(a, uint32(eG+lB<<4)+8))
	mJ = tI
	goto aF
hd:
	sp = *(*int32)(unsafe.Add(a, uint32(eG+b3<<4)))
	if sp == v {
		lB = b3
		lC = eF
		goto a1
	}
	goto he
hg:
	sq = *(*int32)(unsafe.Add(a, uint32(eG+b4<<4)))
	if sq == v {
		lB = b4
		lC = eH
		goto a1
	}
	goto hh
ey:
	lD = int32(1) << (uint(32-ss) % 32)
	goto ez
gj:
	eO = *(*int32)(unsafe.Add(a, uint32(b7)+32))
	sy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eO)+8))))
	if sy == 0 {
		goto n
	}
	sz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b7+int32(uint32(T)>>6)&16380-192)))))
	if int32(uint32(sz)>>(uint(int32(uint32(T)>>3))%32))&1 != 0 {
		eP = T
		goto a2
	}
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(eO)+16)))
	if sA == 1 {
		goto hi
	}
hj:
	sF = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(T&-4096)+4)))
	sH = *(*int32)(unsafe.Add(a, uint32(sG<<2)+uint32(_consts[45])))
	m.StepsLeft = b - 1
	Fn3508(m, sF, T, sH)
	a = m.M
	b = m.StepsLeft
	lK = *(*int32)(unsafe.Add(a, uint32(b6)))
	if lK == 0 {
		goto n
	}
	eP = lK
a2:
	lL = *(*int32)(unsafe.Add(a, uint32(eP&-1048576)))
	if lL == 0 {
		goto n
	}
	ba = lL
	goto gk
hi:
	sB = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	sC = *(*int32)(unsafe.Add(a, uint32(sB)+68))
	sD = m.G1
	sE = *(*int32)(unsafe.Add(a, uint32(sD+172)))
	if sC != sE {
		eP = T
		goto a2
	}
	goto hj
ga:
	b8 = lM
	goto gb
gc:
	lT = int32(1) << (uint(lS) % 32)
	goto gd
a3:
	if uint32(eV) < 2 {
		goto o
	}
	if eV&1 != 0 {
		goto hk
	}
	*(*int32)(unsafe.Add(a, uint32(eW))) = 0
hl:
	sO = *(*int32)(unsafe.Add(a, uint32(D)+12))
	l8 = 1
	l9 = sO - l8
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = l9
	sP = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	sQ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if sQ != 0 {
		goto hm
	}
	b9 = 0
hn:
	if base.B2i32(uint32(b9) < 5)|base.B2i32(uint32(int32(uint32(b9)>>2)) < uint32(l9)) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	sR = Fn1135(m, D, int32(uint32(b9)>>1))
	a = m.M
	b = m.StepsLeft
	goto o
ge:
	sL = *(*int32)(unsafe.Add(a, uint32(lQ+lU)))
	if sL == eQ {
		eV = eR
		eW = lR
		goto a3
	}
	goto gf
gh:
	sM = *(*int32)(unsafe.Add(a, uint32(lU+eU<<2)))
	if sM == eQ {
		eV = eT
		eW = l3
		goto a3
	}
	goto gi
hk:
	l7 = 1
	*(*int32)(unsafe.Add(a, uint32(eW))) = l7
	sN = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(D)+16)) = sN + l7
	goto hl
hm:
	b9 = l8 << (uint(32-sP) % 32)
	goto hn
f3:
	bc = ca
	goto f4
f5:
	mb = 1
	*(*int32)(unsafe.Add(a, uint32(J))) = mb
	m.StepsLeft = b - 1
	sV = Fn1414(m, y)
	a = m.M
	b = m.StepsLeft
	sW = *(*int32)(unsafe.Add(a, uint32(bc)+24))
	*(*int32)(unsafe.Add(a, uint32(bc)+24)) = sW + mb
	goto f6
f7:
	cb = mc << (uint(32-sZ) % 32)
	goto f8
}
func Fn3063(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cX, k2, d, k3, fe, ff, bi, aA, k4, k5, fg, k6, fh, fi, aD, k7 int32
	var fj, k8, cY, fk, fl, cZ, k9, la, lb, lc, ld, le, lf, fm, fn, c0 int32
	var bj, fo, bk, a0, fp, lg, lh, li, bl, fq, fr, c1, lj, c2, fs, a1 int32
	var ft, lk, ll, lm, bm, fu, ln, lo, lp, aE, lq, lr, bn, ls, a2, fv int32
	var lt, lu, lv, lw, lx, ly, c3, lz, a3, lA, lB, lC, lD, c4, fw, lE int32
	var lF, lG, lH, lI, fx, lJ, lK, fy, fz, lL, ap, c5, fA, lM, an, lN int32
	var fB, bo, lO, lP, lQ, lR, lS, lT, fC, fD, lU, lV, lW, lX, ah, lY int32
	var lZ, l3, l4, ai, l5, l6, fE, l7, l8, l9, fF, bp, fG, fH, fI, ma int32
	var c6, bq, mb, mc, l, fJ, fK, md, me, mf, mg, fL, mh, mi, fM, mj int32
	var mk, ml, mm, aF, fN, mn, mo, mp, mq, mr, ms, fO, mt, mu, fP, mv int32
	var mw, mx, fQ, fR, fS, a4, a5, my, mz, fT, mA, mB, mC, c7, fU, aG int32
	var Q, c8, fV, mD, mE, mF, mG, fW, mH, mI, mJ, c9, mK, U, da, fX int32
	var mL, mM, mN, fY, mO, mP, mQ, db, mR, mS, aj, mT, t, mU, mV, V int32
	var dc, fZ, mW, mX, mY, mZ, m0, f0, m1, m2, m3, dd, m4, m5, W, de int32
	var f1, m6, m7, m8, m9, na, f2, nb, nc, nd, df, ne, nf, aB, ng, f3 int32
	var br, nh, ni, nj, nk, nl, f4, f5, nm, nn, bs, no, np, f6, u, nq int32
	var nr, bt, f7, ns, nt, nu, nv, nw, f8, nx, ny, nz, nA, f9, ga, nB int32
	var nC, gb, nD, nE, dg, nF, dh, nG, di, j, gc, nH, bu, dj, dk, gd int32
	var dl, nI, nJ, nK, ge, nL, nM, nN, dm, nO, bv, bw, gf, nP, nQ, nR int32
	var gg, nS, nT, gh, nU, nV, gi, nW, gj, dn, gk, nX, nY, nZ, gl, n0 int32
	var n1, n2, do, n3, n4, n5, aH, n6, n7, X, dp, gm, n8, n9, oa, ob int32
	var oc, gn, od, oe, of, dq, og, v, R, oh, gp, oi, oj, ok, ol, om int32
	var gq, dr, on, oo, op, ds, gr, oq, or, os, ot, ou, gs, ov, ow, gt int32
	var ox, a6, gu, z, oy, bx, gv, oz, oA, oB, oC, oD, gw, oE, oF, oG int32
	var oH, gx, oI, oJ, gy, oK, oL, dt, oM, du, oN, oO, oP, w, gz, oQ int32
	var aI, dv, gA, gB, oR, oS, oT, oU, gC, oV, oW, gD, oX, oY, gE, oZ int32
	var o0, dw, dx, o1, o2, o3, o4, o5, o6, A, o7, o8, a7, o9, x, pa int32
	var pb, pc, gF, pd, dy, aJ, gG, pe, pf, pg, dz, gH, gI, dA, gJ, gK int32
	var gL, gM, gN, ph, gO, pi, S, by, gP, pj, pk, pl, pm, pn, gQ, po int32
	var pp, gR, pq, bz, pr, ps, r, dB, pt, pu, dC, pv, pw, aq, px, a8 int32
	var py, e, ak, i, pz, aK, pA, pB, dD, gS, dE, pC, pD, pE, gT, pF int32
	var pG, gU, pH, dF, gV, pI, pJ, pK, gW, pL, pM, pN, dG, pO, pP, ar int32
	var P, pQ, pR, dH, gX, pS, pT, pU, gY, pV, pW, pX, dI, pY, pZ, p0 int32
	var p1, Y, dJ, gZ, p2, p3, p4, g0, p5, p6, g1, p7, p8, g2, p9, qa int32
	var qb, Z, dK, g3, qc, qd, qe, qf, qg, g4, qh, qi, qj, dL, dM, qk int32
	var bA, g5, ql, qm, g6, dN, g7, qn, qo, qp, g8, qq, qr, qs, dO, qt int32
	var qu, bB, g9, qv, qw, qx, qy, qz, ha, qA, qB, qC, qD, hb, qE, qF int32
	var hc, qG, qH, dP, qI, dQ, qJ, qK, a9, dR, hd, qL, qM, qN, he, qO int32
	var qP, qQ, dS, qR, dT, hf, qS, qT, qU, hg, qV, qW, qX, dU, qY, qZ int32
	var hh, bC, hi, q0, q1, q2, hj, q3, q4, q5, dV, q6, q7, hk, hl, dW int32
	var q8, q9, as, ra, rb, rc, dX, hm, rd, re, rf, hn, rg, rh, ri, dY int32
	var rj, rk, rl, rm, aL, ho, rn, ro, rp, aa, rq, rr, hp, rs, q, bD int32
	var hq, hr, dZ, bE, hs, bF, ht, rt, ru, rv, rw, rx, ry, hu, rz, rA int32
	var hv, rB, rC, bG, bH, hw, hx, rD, bI, hy, hz, d0, bJ, hA, hB, rE int32
	var hC, rF, ab, d1, hD, rG, rH, rI, rJ, rK, hE, rL, rM, rN, d2, rO int32
	var rP, rQ, rR, hF, rS, rT, rU, rV, c, rW, g, rX, rY, rZ, hG, at int32
	var hH, r0, r1, r2, r3, r4, hI, r5, r6, r7, r8, d3, hJ, hK, r9, hL int32
	var sa, sb, hM, sc, sd, d4, se, d5, d6, hN, hO, ba, au, aM, bK, hP int32
	var hQ, d7, bL, hR, bM, hS, sf, sg, sh, si, sj, sk, hT, sl, sm, hU int32
	var sn, so, bN, bO, hV, hW, sp, hX, bP, hY, d8, bQ, hZ, h0, d9, h1 int32
	var sq, sr, bR, ss, st, su, h2, sv, sw, sx, ea, sy, eb, h3, sz, sA int32
	var sB, sC, sD, h4, sE, sF, h5, sG, ec, h6, sH, sI, sJ, sK, sL, h7 int32
	var sM, sN, sO, ed, sP, h8, sQ, sR, aN, B, sS, sT, h9, ac, ee, ia int32
	var sU, sV, sW, ib, sX, sY, sZ, ef, s0, ad, eg, ic, s1, s2, s3, id int32
	var s4, s5, s6, eh, s7, ae, ei, ie, s8, s9, ta, ig, aO, tb, tc, ej int32
	var td, te, tf, tg, th, ti, tj, tk, C, tl, bS, ih, tm, tn, to, tp int32
	var tq, ii, tr, ts, tt, tu, ij, tv, tw, ik, tx, ty, ek, tz, el, il int32
	var tA, av, tB, tC, bT, aP, im, tD, tE, tF, s, tG, tH, bb, tI, y int32
	var tJ, tK, tL, in, tM, em, aQ, io, tN, tO, tP, en, ip, iq, eo, ir int32
	var is, it, iu, iv, tQ, iw, tR, T, bU, ix, tS, tT, tU, tV, tW, iy int32
	var tX, tY, iz, tZ, bV, aR, ep, t0, t1, bc, eq, iA, t2, t3, t4, t5 int32
	var t6, iB, t7, t8, t9, er, ua, aS, ub, uc, ud, k, ue, f, o, uf int32
	var ug, uh, ui, iC, uj, p, uk, es, ul, um, iD, bW, un, uo, up, uq int32
	var ur, us, iE, iF, ut, uu, bd, uv, iG, uw, ux, uy, uz, uA, uB, bX int32
	var af, et, iH, uC, uD, uE, uF, uG, iI, uH, uI, uJ, eu, uK, ag, ev int32
	var iJ, uL, uM, uN, uO, uP, iK, uQ, uR, uS, ew, uT, al, ex, iL, uU int32
	var uV, uW, uX, uY, iM, uZ, u0, iN, u1, h, iO, u2, be, u3, u4, iP int32
	var bY, u5, u6, u7, u8, u9, va, vb, vc, ey, bZ, vd, b0, iQ, iR, ve int32
	var b1, iS, iT, ez, b2, iU, iV, vf, iW, vg, iX, vh, vi, b3, vj, vk int32
	var vl, vm, b4, vn, vo, D, vp, b5, iY, vq, vr, vs, vt, vu, iZ, vv int32
	var vw, vx, vy, i0, vz, vA, i1, vB, vC, eA, vD, eB, E, vE, b6, i2 int32
	var vF, vG, vH, vI, vJ, i3, vK, vL, vM, vN, i4, vO, vP, i5, vQ, vR int32
	var eC, vS, eD, F, vT, b7, i6, vU, vV, vW, vX, vY, i7, vZ, v0, v1 int32
	var v2, i8, v3, v4, i9, v5, v6, eE, v7, eF, G, v8, b8, ja, v9, wa int32
	var wb, wc, wd, jb, we, wf, wg, wh, jc, wi, wj, jd, wk, wl, eG, wm int32
	var eH, wn, aw, wo, wp, je, b9, wq, wr, ws, wt, wu, wv, ca, jf, ww int32
	var cb, jg, jh, wx, cc, ji, jj, eI, cd, jk, jl, ce, jm, eJ, cf, jn int32
	var jo, wy, cg, jp, jq, eK, ch, jr, js, ci, wz, wA, H, wB, cj, jt int32
	var wC, wD, wE, wF, wG, ju, wH, wI, wJ, wK, jv, wL, wM, jw, wN, wO int32
	var eL, wP, eM, jx, wQ, wR, eN, wS, wT, jy, ck, wU, wV, wW, wX, wY int32
	var wZ, jz, jA, w0, w1, bf, w2, jB, w3, w4, w5, w6, w7, w8, cl, I int32
	var w9, cm, jC, xa, xb, xc, xd, xe, jD, xf, xg, xh, xi, jE, xj, xk int32
	var jF, xl, xm, eO, xn, eP, J, xo, cn, jG, xp, xq, xr, xs, xt, jH int32
	var xu, xv, xw, xx, jI, xy, xz, jJ, xA, xB, eQ, xC, eR, jK, xD, bg int32
	var xE, xF, jL, co, xG, xH, xI, xJ, xK, xL, xM, xN, eS, cp, xO, cq int32
	var jM, jN, xP, cr, jO, jP, eT, cs, jQ, jR, xQ, jS, xR, jT, xS, xT int32
	var ct, xU, xV, xW, xX, cu, K, xY, cv, jU, xZ, x0, x1, x2, x3, jV int32
	var x4, x5, x6, x7, jW, x8, x9, jX, ya, yb, eU, yc, eV, L, yd, cw int32
	var jY, ye, yf, yg, yh, yi, jZ, yj, yk, yl, ym, j0, yn, yo, j1, yp int32
	var yq, eW, yr, eX, ys, ax, yt, yu, j2, cx, yv, yw, yx, yy, yz, yA int32
	var cy, j3, yB, cz, j4, j5, yC, cA, j6, j7, eY, cB, j8, j9, cC, ka int32
	var eZ, cD, kb, kc, yD, cE, kd, ke, e0, cF, kf, kg, cG, ay, yE, kh int32
	var cH, yF, yG, yH, yI, yJ, n, yK, ki, cI, yL, yM, yN, yO, yP, cJ int32
	var e1, kj, yQ, yR, yS, yT, yU, kk, yV, yW, yX, e2, e3, yY, ao, yZ int32
	var cK, aT, kl, y0, y1, cL, km, aU, kn, y2, y3, bh, y4, y5, ko, az int32
	var kp, y6, y7, y8, y9, za, kq, zb, zc, zd, ze, e4, kr, ks, zf, kt int32
	var zg, zh, ku, zi, zj, e5, zk, e6, zl, zm, zn, zo, zp, zq, zr, e7 int32
	var e8, zs, e9, fa, kv, zt, kw, zu, zv, kx, fb, zw, ky, zx, zy, kz int32
	var cM, kA, kB, fc, cN, kC, cO, kD, zz, zA, zB, zC, zD, zE, kE, zF int32
	var zG, kF, zH, zI, aV, cP, kG, kH, zJ, kI, cQ, kJ, fd, cR, kK, kL int32
	var N, kM, zK, kN, zL, cS, kO, aW, kP, zM, zN, zO, aX, kQ, kR, zP int32
	var zQ, kS, cT, zR, zS, zT, zU, zV, zW, zX, zY, am, aC, zZ, kT, cU int32
	var z0, z1, z2, z3, z4, z5, O, kU, z6, cV, kV, aY, kW, z7, z8, z9 int32
	var aZ, kX, kY, Aa, Ab, kZ, cW, Ac, Ad, Ae, Af, Ag, Ah, Ai int32
	var Aj, k0, Ak, k1 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nx, oE, qA, r9, tr, vv, vK, vZ, we, wH, xf, xu, x4, yj, zf
	cX = 0
	k2 = m.G0
	d = k2 - 208
	m.G0 = d
	k3 = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	fe = 1
	ff = int32(uint32(k3)>>7) & fe
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(bi)+24))
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if k4 != fe {
		aD = cX
		goto B
	}
	k5 = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	if k5 != 1028 {
		aD = 0
		goto B
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	k6 = int32(*(*uint16)(unsafe.Add(a, uint32(fg))))
	if k6 != 1030 {
		aD = 0
		goto B
	}
	fh = *(*int32)(unsafe.Add(a, uint32(fg)+16))
	if uint32(fh-536870917) < 3 {
		goto aT
	}
	fi = 0
aU:
	aD = fi
B:
	k7 = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	fj = int32(*(*uint16)(unsafe.Add(a, uint32(k7))))
	k8 = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = d + 184
	cY = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+200)) = uint8(cY)
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = l2
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(cY)
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = l0 + 424
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = k8
	if fj == 1060 {
		goto aV
	}
	fk = cY
aW:
	if fj == 1059 {
		goto aX
	}
	fl = fk
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = fl
	cZ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(cZ)
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ff
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aD
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	la = *(*int32)(unsafe.Add(a, uint32(k9)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = la
	lb = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+200)) = uint8(lb)
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = cZ
	*(*int32)(unsafe.Add(a, uint32(d))) = l0
	lc = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	m.StepsLeft = b - 1
	ld = Fn2985(m, l0, lc)
	a = m.M
	b = m.StepsLeft
	if ld == cZ {
		goto aZ
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if le == 0 {
		goto C
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+432)))
	if lf&1 != 0 {
		goto C
	}
	fm = 0
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bj = c0 - fn
	if base.B2i32(fm < fn) == base.B2i32(bj < c0) {
		goto a0
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aT:
	fi = fh - 536870916
	goto aU
aV:
	fk = 2
	goto aW
aX:
	fl = 1
	goto aY
D:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
E:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
g:
	zZ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	if zZ != 0 {
		goto a1
	}
a2:
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	if z5 != 0 {
		goto a3
	}
a4:
	m.G0 = d + 208
	m.StepsLeft = b
	return aC
aZ:
	aC = 0
	goto g
C:
	bn = 0
	m.StepsLeft = b - 1
	ls = Fn3021(m, l0, aA, bn, bn)
	a = m.M
	b = m.StepsLeft
	if ls == bn {
		ap = bn
		goto h
	}
	if uint32(aD) < 2 {
		ap = 1
		goto h
	}
	if aD != 3 {
		goto a5
	}
	a3 = 0
	lA = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	lB = *(*int32)(unsafe.Add(a, uint32(lA)+16))
	lC = *(*int32)(unsafe.Add(a, uint32(lB)+12))
	m.StepsLeft = b - 1
	lD = Fn3021(m, l0, lC, a3, a3)
	a = m.M
	b = m.StepsLeft
	if lD == a3 {
		ap = a3
		goto h
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fw = c4 + 1
	if fw < 0 {
		goto a6
	}
	lG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if c4 == lG {
		goto a7
	}
	fx = fw
a8:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fx
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lK = 231
	*(*uint8)(unsafe.Add(a, uint32(lJ+c4))) = uint8(lK)
	fy = 1
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	lL = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(fz) <= uint32(lL) {
		ap = fy
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = fz
	ap = fy
h:
	c5 = ap
V:
	if c5 == 0 {
		goto a9
	}
	fA = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	lM = m.G0
	an = lM - 16
	m.G0 = an
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(d)+200)))
	if lN != 0 {
		goto ba
	}
bb:
	fC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fD = *(*int32)(unsafe.Add(a, uint32(d)))
	lU = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if lU == 1 {
		goto bc
	}
	m.StepsLeft = b - 1
	lW = Fn3056(m, fD, fC)
	a = m.M
	b = m.StepsLeft
	if lW != 0 {
		goto W
	}
	r = 0
b:
	m.G0 = an + 16
	if r == 0 {
		goto bd
	}
	dB = 0
	m.StepsLeft = b - 1
	pt = Fn3066(m, l0, bi)
	a = m.M
	b = m.StepsLeft
	if pt == dB {
		aC = dB
		goto g
	}
	pu = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	dC = 0
	m.StepsLeft = b - 1
	pv = Fn3021(m, l0, pu, dC, dC)
	a = m.M
	b = m.StepsLeft
	if pv == dC {
		aC = dB
		goto g
	}
	pw = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	aq = 0
	px = m.G0
	a8 = px - 16
	m.G0 = a8
	py = int32(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	if py != 0 {
		goto be
	}
bf:
	goto p
l:
	if aE == 0 {
		aC = fm
		goto g
	}
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+284)) = lq
	lr = *(*int32)(unsafe.Add(a, uint32(l0)+280))
	*(*int32)(unsafe.Add(a, uint32(l0)+288)) = lr
	Aj = *(*int64)(unsafe.Add(a, uint32(l0)+272))
	*(*int64)(unsafe.Add(a, uint32(l0)+292)) = Aj
	goto C
X:
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lp = 1
	*(*uint8)(unsafe.Add(a, uint32(lo)+74)) = uint8(lp)
	aE = 0
	goto l
bg:
	m.StepsLeft = b - 1
	Fn10874(m, a1, bm)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	Fn10874(m, a0, bl)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	fo = l0 + 92
	*(*int32)(unsafe.Add(a, uint32(l0)+172)) = c0
	if 16 <= bj {
		goto bi
	}
	fs = bj
bj:
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	ft = a1 + 1
	if ft < 0 {
		goto X
	}
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if a1 == lk {
		goto bk
	}
	bm = ft
bl:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bm
	if uint32(bm) <= uint32(a1) {
		goto bg
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if fu == 0 {
		goto bm
	}
	ln = fs&15 | 96
	*(*uint8)(unsafe.Add(a, uint32(fu+a1))) = uint8(ln)
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = -1
	aE = 1
	goto l
bi:
	bk = bj
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	fp = a0 + 1
	if fp < 0 {
		goto X
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if a0 == lg {
		goto bo
	}
	bl = fp
bp:
	*(*int32)(unsafe.Add(a, uint32(l0)+100)) = bl
	if uint32(bl) <= uint32(a0) {
		goto bh
	}
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if fq == 0 {
		goto bq
	}
	fr = 127
	if uint32(fr) <= uint32(bk) {
		goto br
	}
	c1 = bk
bs:
	lj = c1 | 128
	*(*uint8)(unsafe.Add(a, uint32(fq+a0))) = uint8(lj)
	c2 = bk - c1
	if 15 < c2 {
		bk = c2
		goto bn
	}
	fs = c2
	goto bj
bo:
	m.StepsLeft = b - 1
	lh = Fn3002(m, fo, 1)
	a = m.M
	b = m.StepsLeft
	if lh != 0 {
		li = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		bl = li + 1
		goto bp
	}
	aE = 0
	goto l
bq:
	aE = 0
	goto l
br:
	c1 = fr
	goto bs
bk:
	m.StepsLeft = b - 1
	ll = Fn3002(m, fo, 1)
	a = m.M
	b = m.StepsLeft
	if ll != 0 {
		lm = *(*int32)(unsafe.Add(a, uint32(l0)+100))
		bm = lm + 1
		goto bl
	}
	aE = 0
	goto l
bm:
	aE = 0
	goto l
a5:
	a2 = 0
	fv = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	lt = *(*int32)(unsafe.Add(a, uint32(fv)+16))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+12))
	m.StepsLeft = b - 1
	lv = Fn3021(m, l0, lu, a2, a2)
	a = m.M
	b = m.StepsLeft
	if lv == a2 {
		ap = a2
		goto h
	}
	if ff != 0 {
		goto bt
	}
bu:
	c5 = 1
	goto V
bt:
	lw = *(*int32)(unsafe.Add(a, uint32(fv)+16))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)+12))
	ly = *(*int32)(unsafe.Add(a, uint32(lx)+12))
	c3 = 0
	m.StepsLeft = b - 1
	lz = Fn3021(m, l0, ly, c3, c3)
	a = m.M
	b = m.StepsLeft
	if lz == c3 {
		ap = a2
		goto h
	}
	goto bu
a6:
	lE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	lF = 1
	*(*uint8)(unsafe.Add(a, uint32(lE)+74)) = uint8(lF)
	c5 = 0
	goto V
a7:
	m.StepsLeft = b - 1
	lH = Fn2959(m, l0+12, 1)
	a = m.M
	b = m.StepsLeft
	if lH == 0 {
		ap = a3
		goto h
	}
	lI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fx = lI + 1
	goto a8
a9:
	aC = 0
	goto g
ba:
	fB = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if fB != 0 {
		goto bv
	}
bw:
	lR = *(*int32)(unsafe.Add(a, uint32(d)+184))
	lS = *(*int32)(unsafe.Add(a, uint32(d)+188))
	*(*int32)(unsafe.Add(a, uint32(lR))) = lS
	lT = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+200)) = uint8(lT)
	goto bb
bv:
	bo = *(*int32)(unsafe.Add(a, uint32(d)+192))
	lO = *(*int32)(unsafe.Add(a, uint32(bo)+140))
	lP = *(*int32)(unsafe.Add(a, uint32(bo)+144))
	*(*int32)(unsafe.Add(a, uint32(lO+lP<<2))) = fB
	lQ = *(*int32)(unsafe.Add(a, uint32(bo)+144))
	*(*int32)(unsafe.Add(a, uint32(bo)+144)) = lQ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 0
	goto bw
q:
	goto p
W:
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	if lX != 0 {
		goto E
	}
	ah = *(*int32)(unsafe.Add(a, uint32(d)))
	lY = *(*int32)(unsafe.Add(a, uint32(ah)+184))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ah + 416
	lZ = *(*int32)(unsafe.Add(a, uint32(ah)+416))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = lZ
	l3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	l4 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ai = d + 12
	*(*int32)(unsafe.Add(a, uint32(ah)+416)) = ai
	l5 = 11
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(l5)
	l6 = *(*int32)(unsafe.Add(a, uint32(ah)+420))
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ah + 424
	k0 = -4294967296
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = k0
	fE = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(fE)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l6
	l7 = *(*int32)(unsafe.Add(a, uint32(ah)+424))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l7
	*(*int32)(unsafe.Add(a, uint32(ah)+424)) = d + 40
	l8 = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	l9 = *(*int32)(unsafe.Add(a, uint32(l8)+80))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = k0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = l9
	fF = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if fF == fE {
		c6 = 1
		goto Y
	}
	bp = fF
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+8)))
	if int32(1)<<(uint(fG)%32)&212480 != 0 {
		goto by
	}
	fH = 0
bz:
	if fH != 0 {
		goto bA
	}
	fI = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if fI != 0 {
		bp = fI
		goto bx
	}
	c6 = 1
Y:
	bq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+132)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(d)+120)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = l4
	*(*uint8)(unsafe.Add(a, uint32(d)+108)) = uint8(bq)
	*(*uint8)(unsafe.Add(a, uint32(d)+72)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = lY
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = c6
	mb = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(d)+136)) = mb
	mc = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(mc)
	*(*int32)(unsafe.Add(a, uint32(d)+140)) = d + 152
	l = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = 0
	fJ = an + 8
	fK = l + 12
	md = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if md != 0 {
		goto Z
	}
	me = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if me != 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	mf = Fn2959(m, fK, 1)
	a = m.M
	b = m.StepsLeft
	if mf == 0 {
		goto bC
	}
	mg = *(*int32)(unsafe.Add(a, uint32(l)+20))
	fL = mg + 1
bD:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = fL
	mh = *(*int32)(unsafe.Add(a, uint32(l)+16))
	mi = 234
	*(*uint8)(unsafe.Add(a, uint32(mh))) = uint8(mi)
	fM = *(*int32)(unsafe.Add(a, uint32(l)+184))
	mj = *(*int32)(unsafe.Add(a, uint32(l)+180))
	if uint32(fM) <= uint32(mj) {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = fM
Z:
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+4)))
	if mk == 0 {
		goto aa
	}
	ml = *(*int32)(unsafe.Add(a, uint32(fJ)))
	m.StepsLeft = b - 1
	mm = Fn2985(m, l, ml)
	a = m.M
	b = m.StepsLeft
	if mm != 0 {
		goto aa
	}
	a4 = 0
r:
	if a4 == 0 {
		goto bE
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if a5 == 0 {
		goto ab
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+28)))
	if my == 1 {
		goto bF
	}
	di = a5
bG:
	j = *(*int32)(unsafe.Add(a, uint32(d)))
	gc = *(*int32)(unsafe.Add(a, uint32(di)+4))
	if gc != 0 {
		goto bH
	}
	bu = 0
bI:
	dj = *(*int32)(unsafe.Add(a, uint32(di)+52))
	if bu == dj {
		goto bJ
	}
	dk = *(*int32)(unsafe.Add(a, uint32(j)+20))
	gd = dk + 1
	if gd < 0 {
		goto F
	}
	dl = j + 12
	nI = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if dk == nI {
		goto bK
	}
	ge = gd
bL:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = ge
	nL = *(*int32)(unsafe.Add(a, uint32(j)+16))
	nM = 177
	*(*uint8)(unsafe.Add(a, uint32(nL+dk))) = uint8(nM)
	nN = *(*int32)(unsafe.Add(a, uint32(j)+184))
	dm = nN + 1
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = dm
	nO = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(nO) < uint32(dm) {
		goto bM
	}
bN:
	if uint32(bu) < uint32(dj) {
		goto bO
	}
bP:
	dn = *(*int32)(unsafe.Add(a, uint32(j)+20))
	gk = dn + 1
	if gk < 0 {
		goto F
	}
	nX = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if dn == nX {
		goto bQ
	}
	gl = gk
bR:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = gl
	n0 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	n1 = 226
	*(*uint8)(unsafe.Add(a, uint32(n0+dn))) = uint8(n1)
	n2 = *(*int32)(unsafe.Add(a, uint32(j)+184))
	do = n2 - 1
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = do
	n3 = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(n3) < uint32(do) {
		goto bS
	}
bT:
	aH = 1
n:
	if aH != 0 {
		goto ab
	}
	r = 0
	goto b
bc:
	m.StepsLeft = b - 1
	lV = Fn3065(m, fD, fC)
	a = m.M
	b = m.StepsLeft
	if lV != 0 {
		goto W
	}
	r = 0
	goto b
bA:
	ma = *(*int32)(unsafe.Add(a, uint32(bp)+48))
	c6 = ma + 1
	goto Y
by:
	fH = base.B2i32(uint32(fG) <= 17)
	goto bz
bB:
	fL = 1
	goto bD
bC:
	a4 = 0
	goto r
aa:
	aF = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(ai)+44)) = aF
	fN = aF + 6
	if fN < 0 {
		goto bU
	}
	mp = *(*int32)(unsafe.Add(a, uint32(l)+300))
	mq = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(mq-aF) <= 5 {
		goto bV
	}
	fO = fN
bW:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = fO
	mt = *(*int32)(unsafe.Add(a, uint32(l)+16))
	mu = 152
	*(*uint8)(unsafe.Add(a, uint32(mt+aF))) = uint8(mu)
	fP = *(*int32)(unsafe.Add(a, uint32(l)+184))
	mv = *(*int32)(unsafe.Add(a, uint32(l)+180))
	if uint32(mv) < uint32(fP) {
		goto bX
	}
bY:
	mw = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(mw+aF)+1)) = mp
	mx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	fQ = 255
	fR = *(*int32)(unsafe.Add(a, uint32(ai)+48))
	if uint32(fQ) <= uint32(fR) {
		goto bZ
	}
	fS = fR
b0:
	*(*uint8)(unsafe.Add(a, uint32(mx+aF)+5)) = uint8(fS)
	a4 = 1
	goto r
bU:
	mn = *(*int32)(unsafe.Add(a, uint32(l)+4))
	mo = 1
	*(*uint8)(unsafe.Add(a, uint32(mn)+74)) = uint8(mo)
	a4 = 0
	goto r
bV:
	m.StepsLeft = b - 1
	mr = Fn2959(m, fK, 6)
	a = m.M
	b = m.StepsLeft
	if mr != 0 {
		ms = *(*int32)(unsafe.Add(a, uint32(l)+20))
		fO = ms + 6
		goto bW
	}
	a4 = 0
	goto r
bX:
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = fP
	goto bY
bZ:
	fS = fQ
	goto b0
bE:
	r = 0
	goto b
ab:
	n6 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	n7 = Fn2985(m, n6, fA)
	a = m.M
	b = m.StepsLeft
	if n7 == 0 {
		goto b1
	}
	X = *(*int32)(unsafe.Add(a, uint32(d)))
	dp = *(*int32)(unsafe.Add(a, uint32(X)+20))
	gm = dp + 1
	if gm < 0 {
		goto b2
	}
	oa = *(*int32)(unsafe.Add(a, uint32(X)+24))
	if dp == oa {
		goto b3
	}
	gn = gm
b4:
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = gn
	od = *(*int32)(unsafe.Add(a, uint32(X)+16))
	oe = 229
	*(*uint8)(unsafe.Add(a, uint32(od+dp))) = uint8(oe)
	of = *(*int32)(unsafe.Add(a, uint32(X)+184))
	dq = of + 2
	*(*int32)(unsafe.Add(a, uint32(X)+184)) = dq
	og = *(*int32)(unsafe.Add(a, uint32(X)+180))
	if uint32(og) < uint32(dq) {
		goto b5
	}
b6:
	v = *(*int32)(unsafe.Add(a, uint32(d)))
	R = 0
	*(*uint16)(unsafe.Add(a, uint32(an)+13)) = uint16(R)
	oh = 1
	*(*uint8)(unsafe.Add(a, uint32(an)+12)) = uint8(oh)
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = fA
	*(*uint8)(unsafe.Add(a, uint32(an)+15)) = uint8(R)
	gp = an + 8
	oi = *(*int32)(unsafe.Add(a, uint32(d)+8))
	oj = *(*int32)(unsafe.Add(a, uint32(v)+436))
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(gp)+4)))
	if ok != 0 {
		goto b7
	}
b8:
	if oj == 1 {
		goto b9
	}
	gq = 117
ca:
	dr = 0
	m.StepsLeft = b - 1
	on = Fn3005(m, v, gq, dr, dr)
	a = m.M
	b = m.StepsLeft
	if on == dr {
		a6 = R
		goto s
	}
	if oi == 1 {
		goto cb
	}
cc:
	ds = *(*int32)(unsafe.Add(a, uint32(v)+20))
	gr = ds + 2
	if gr < 0 {
		goto cd
	}
	os = *(*int32)(unsafe.Add(a, uint32(v)+24))
	if uint32(os-ds) <= 1 {
		goto ce
	}
	gs = gr
cf:
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = gs
	ov = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ow = 102
	*(*uint16)(unsafe.Add(a, uint32(ov+ds))) = uint16(ow)
	gt = *(*int32)(unsafe.Add(a, uint32(v)+184))
	ox = *(*int32)(unsafe.Add(a, uint32(v)+180))
	if uint32(ox) < uint32(gt) {
		goto cg
	}
ch:
	a6 = 1
s:
	gu = a6
ci:
	if gu == 0 {
		r = R
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(d)))
	oy = 228
	bx = *(*int32)(unsafe.Add(a, uint32(z)+20))
	gv = bx + 1
	if gv < 0 {
		goto cj
	}
	oB = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if bx == oB {
		goto ck
	}
	gw = gv
cl:
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = gw
	oE = 25498784
	oF = int32(*(*uint8)(unsafe.Add(a, _consts[46])))
	if oF&1 != 0 {
		goto cm
	}
cn:
	oH = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*uint8)(unsafe.Add(a, uint32(oH+bx))) = uint8(oy)
	gx = int32(*(*int8)(unsafe.Add(a, _consts[47])))
	if 0 <= gx {
		gy = gx
		goto co
	}
	oI = *(*int32)(unsafe.Add(a, uint32(z)+16))
	oJ = int32(*(*uint16)(unsafe.Add(a, uint32(oI+bx)+1)))
	gy = oJ + 2
co:
	oK = int32(*(*int8)(unsafe.Add(a, _consts[48])))
	oL = *(*int32)(unsafe.Add(a, uint32(z)+184))
	dt = oK + (oL - gy)
	*(*int32)(unsafe.Add(a, uint32(z)+184)) = dt
	oM = *(*int32)(unsafe.Add(a, uint32(z)+180))
	if uint32(oM) < uint32(dt) {
		goto cp
	}
cq:
	du = 1
ac:
	if du == 0 {
		r = R
		goto b
	}
	oN = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	oO = Fn3011(m, oN, 76, 536871011)
	a = m.M
	b = m.StepsLeft
	if oO == 0 {
		r = R
		goto b
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	if oP == 0 {
		goto q
	}
	w = *(*int32)(unsafe.Add(a, uint32(d)))
	gz = 0
	m.StepsLeft = b - 1
	oQ = Fn2990(m, w, 155, d+36)
	a = m.M
	b = m.StepsLeft
	if oQ == gz {
		dw = gz
		goto G
	}
	aI = *(*int32)(unsafe.Add(a, uint32(w)+20))
	dv = *(*int32)(unsafe.Add(a, uint32(w)+176))
	if dv != -1 {
		goto cr
	}
cs:
	*(*int32)(unsafe.Add(a, uint32(w)+176)) = aI
	gB = aI + 5
	if gB < 0 {
		goto ct
	}
	oT = *(*int32)(unsafe.Add(a, uint32(w)+300))
	oU = *(*int32)(unsafe.Add(a, uint32(w)+24))
	if uint32(oU-aI) <= 4 {
		goto cu
	}
	gD = gB
cv:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = gD
	oX = *(*int32)(unsafe.Add(a, uint32(w)+16))
	oY = 151
	*(*uint8)(unsafe.Add(a, uint32(oX+aI))) = uint8(oY)
	gE = *(*int32)(unsafe.Add(a, uint32(w)+184))
	oZ = *(*int32)(unsafe.Add(a, uint32(w)+180))
	if uint32(oZ) < uint32(gE) {
		goto cw
	}
cx:
	o0 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	*(*int32)(unsafe.Add(a, uint32(o0+aI)+1)) = oT
	dx = 1
ad:
	if dx == 0 {
		r = R
		goto b
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	o2 = Fn3011(m, o1, 76, 536871406)
	a = m.M
	b = m.StepsLeft
	if o2 == 0 {
		r = R
		goto b
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	if o3 == 0 {
		goto q
	}
	o4 = *(*int32)(unsafe.Add(a, uint32(d)))
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+96)))
	if o5 != 0 {
		goto E
	}
	o6 = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+96)) = uint8(o6)
	*(*int64)(unsafe.Add(a, uint32(ai)+88)) = -1
	*(*int64)(unsafe.Add(a, uint32(ai)+80)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(ai)+72)) = 0
	*(*int64)(unsafe.Add(a, uint32(ai)+64)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(ai)+60)) = o4
	A = d + 72
	o7 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if o7&-3 == 0 {
		goto cy
	}
	dA = *(*int32)(unsafe.Add(a, uint32(A)))
	gJ = *(*int32)(unsafe.Add(a, uint32(dA)+184))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = gJ
	gK = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if gK == 0 {
		S = dA
		goto ae
	}
	gL = dA
	gM = gK
	gN = gJ
cz:
	ph = *(*int32)(unsafe.Add(a, uint32(A)+4))
	gO = 1
	if uint32(gO) < uint32(ph-gO) {
		S = gL
		goto ae
	}
	*(*int64)(unsafe.Add(a, uint32(gM)+16)) = base.I64_extend_i32_u(gN) | 4294967296
	pi = *(*int32)(unsafe.Add(a, uint32(A)))
	S = pi
ae:
	by = *(*int32)(unsafe.Add(a, uint32(S)+20))
	*(*int32)(unsafe.Add(a, uint32(A)+20)) = by
	gP = by + 1
	if gP < 0 {
		goto cA
	}
	pl = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if by == pl {
		goto cB
	}
	gQ = gP
cC:
	*(*int32)(unsafe.Add(a, uint32(S)+20)) = gQ
	po = *(*int32)(unsafe.Add(a, uint32(S)+16))
	pp = 172
	*(*uint8)(unsafe.Add(a, uint32(po+by))) = uint8(pp)
	gR = *(*int32)(unsafe.Add(a, uint32(S)+184))
	pq = *(*int32)(unsafe.Add(a, uint32(S)+180))
	if uint32(pq) < uint32(gR) {
		goto cD
	}
cE:
	bz = 1
H:
	if bz == 0 {
		r = R
		goto b
	}
	pr = int32(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	if pr == 0 {
		goto q
	}
	ps = *(*int32)(unsafe.Add(a, uint32(d)))
	Ak = int64(*(*uint32)(unsafe.Add(a, uint32(ps)+184)))
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = Ak | 4294967296
	r = 1
	goto b
bF:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	if mz == 0 {
		goto q
	}
	fT = *(*int32)(unsafe.Add(a, uint32(d)))
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+44)))
	if mA != 0 {
		goto cF
	}
	f6 = a5
	u = fT
cG:
	nq = 212
	nr = *(*int32)(unsafe.Add(a, uint32(f6)+56))
	bt = *(*int32)(unsafe.Add(a, uint32(u)+20))
	f7 = bt + 5
	if f7 < 0 {
		goto cH
	}
	nu = *(*int32)(unsafe.Add(a, uint32(u)+24))
	if uint32(nu-bt) <= 4 {
		goto cI
	}
	f8 = f7
cJ:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = f8
	nx = 25498656
	ny = int32(*(*uint8)(unsafe.Add(a, _consts[49])))
	if ny&1 != 0 {
		goto cK
	}
cL:
	nA = *(*int32)(unsafe.Add(a, uint32(u)+16))
	f9 = nA + bt
	*(*int32)(unsafe.Add(a, uint32(f9)+1)) = nr
	*(*uint8)(unsafe.Add(a, uint32(f9))) = uint8(nq)
	ga = int32(*(*int8)(unsafe.Add(a, _consts[50])))
	if 0 <= ga {
		gb = ga
		goto cM
	}
	nB = *(*int32)(unsafe.Add(a, uint32(u)+16))
	nC = int32(*(*uint16)(unsafe.Add(a, uint32(nB+bt)+1)))
	gb = nC + 2
cM:
	nD = int32(*(*int8)(unsafe.Add(a, _consts[51])))
	nE = *(*int32)(unsafe.Add(a, uint32(u)+184))
	dg = nD + (nE - gb)
	*(*int32)(unsafe.Add(a, uint32(u)+184)) = dg
	nF = *(*int32)(unsafe.Add(a, uint32(u)+180))
	if uint32(nF) < uint32(dg) {
		goto cN
	}
cO:
	dh = 1
af:
	if dh == 0 {
		goto cP
	}
	nG = *(*int32)(unsafe.Add(a, uint32(d)+180))
	di = nG
	goto bG
cF:
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(d)+132)))
	if mB != 0 {
		goto E
	}
	mC = *(*int32)(unsafe.Add(a, uint32(d)+204))
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = fT
	c7 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = c7
	fU = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+132)) = uint8(fU)
	*(*uint8)(unsafe.Add(a, uint32(d)+124)) = uint8(base.B2i32(mC == 2))
	aG = d + 120
	Q = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	c8 = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	fV = c8 + fU
	if fV < c7 {
		f5 = Q
		goto ag
	}
	mD = *(*int32)(unsafe.Add(a, uint32(Q)+420))
	mE = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if c8 == mE {
		goto cQ
	}
	fW = fV
cR:
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = fW
	mH = *(*int32)(unsafe.Add(a, uint32(Q)+16))
	mI = 2
	*(*uint8)(unsafe.Add(a, uint32(mH+c8))) = uint8(mI)
	mJ = *(*int32)(unsafe.Add(a, uint32(Q)+184))
	c9 = mJ + 1
	*(*int32)(unsafe.Add(a, uint32(Q)+184)) = c9
	mK = *(*int32)(unsafe.Add(a, uint32(Q)+180))
	if uint32(mK) < uint32(c9) {
		goto cS
	}
cT:
	U = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	da = *(*int32)(unsafe.Add(a, uint32(U)+20))
	fX = da + 1
	if fX < 0 {
		f5 = U
		goto ag
	}
	mL = *(*int32)(unsafe.Add(a, uint32(U)+24))
	if da == mL {
		goto cU
	}
	fY = fX
cV:
	*(*int32)(unsafe.Add(a, uint32(U)+20)) = fY
	mO = *(*int32)(unsafe.Add(a, uint32(U)+16))
	mP = 0
	*(*uint8)(unsafe.Add(a, uint32(mO+da))) = uint8(mP)
	mQ = *(*int32)(unsafe.Add(a, uint32(U)+184))
	db = mQ + 1
	*(*int32)(unsafe.Add(a, uint32(U)+184)) = db
	mR = *(*int32)(unsafe.Add(a, uint32(U)+180))
	if uint32(mR) < uint32(db) {
		goto cW
	}
cX:
	m.StepsLeft = b - 1
	mS = Fn3380(m, aG, mD)
	a = m.M
	b = m.StepsLeft
	if mS != 0 {
		goto cY
	}
	f4 = 0
cZ:
	bs = f4
I:
	if bs == 0 {
		r = c7
		goto b
	}
	no = *(*int32)(unsafe.Add(a, uint32(d)))
	np = *(*int32)(unsafe.Add(a, uint32(d)+180))
	f6 = np
	u = no
	goto cG
ag:
	nm = *(*int32)(unsafe.Add(a, uint32(f5)+4))
	nn = 1
	*(*uint8)(unsafe.Add(a, uint32(nm)+74)) = uint8(nn)
	bs = 0
	goto I
cQ:
	m.StepsLeft = b - 1
	mF = Fn11124(m, Q+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if mF == 0 {
		bs = 0
		goto I
	}
	mG = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	fW = mG + 1
	goto cR
cS:
	*(*int32)(unsafe.Add(a, uint32(Q)+180)) = c9
	goto cT
cU:
	m.StepsLeft = b - 1
	mM = Fn11124(m, U+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if mM == 0 {
		bs = 0
		goto I
	}
	mN = *(*int32)(unsafe.Add(a, uint32(U)+20))
	fY = mN + 1
	goto cV
cW:
	*(*int32)(unsafe.Add(a, uint32(U)+180)) = db
	goto cX
cY:
	aj = 0
	mT = m.G0
	t = mT - 48
	m.G0 = t
	*(*uint8)(unsafe.Add(a, uint32(t)+44)) = uint8(aj)
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(aj)
	*(*int64)(unsafe.Add(a, uint32(t)+20)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(t)+12)) = -1
	mU = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = mU
	m.StepsLeft = b - 1
	mV = Fn3129(m, t+8, aj)
	a = m.M
	b = m.StepsLeft
	if mV == aj {
		aB = aj
		goto m
	}
	V = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	dc = *(*int32)(unsafe.Add(a, uint32(V)+20))
	fZ = dc + 1
	if fZ < 0 {
		goto c0
	}
	mY = *(*int32)(unsafe.Add(a, uint32(V)+24))
	if dc == mY {
		goto c1
	}
	f0 = fZ
c2:
	*(*int32)(unsafe.Add(a, uint32(V)+20)) = f0
	m1 = *(*int32)(unsafe.Add(a, uint32(V)+16))
	m2 = 167
	*(*uint8)(unsafe.Add(a, uint32(m1+dc))) = uint8(m2)
	m3 = *(*int32)(unsafe.Add(a, uint32(V)+184))
	dd = m3 - 1
	*(*int32)(unsafe.Add(a, uint32(V)+184)) = dd
	m4 = *(*int32)(unsafe.Add(a, uint32(V)+180))
	if uint32(m4) < uint32(dd) {
		goto c3
	}
c4:
	m.StepsLeft = b - 1
	m5 = Fn3130(m, t+8)
	a = m.M
	b = m.StepsLeft
	if m5 == 0 {
		aB = aj
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	de = *(*int32)(unsafe.Add(a, uint32(W)+20))
	f1 = de + 1
	if f1 < 0 {
		goto c5
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(W)+24))
	if de == m8 {
		goto c6
	}
	f2 = f1
c7:
	*(*int32)(unsafe.Add(a, uint32(W)+20)) = f2
	nb = *(*int32)(unsafe.Add(a, uint32(W)+16))
	nc = 226
	*(*uint8)(unsafe.Add(a, uint32(nb+de))) = uint8(nc)
	nd = *(*int32)(unsafe.Add(a, uint32(W)+184))
	df = nd - 1
	*(*int32)(unsafe.Add(a, uint32(W)+184)) = df
	ne = *(*int32)(unsafe.Add(a, uint32(W)+180))
	if uint32(ne) < uint32(df) {
		goto c8
	}
c9:
	m.StepsLeft = b - 1
	nf = Fn3128(m, t+8)
	a = m.M
	b = m.StepsLeft
	aB = nf
m:
	ng = int32(*(*uint8)(unsafe.Add(a, uint32(t)+44)))
	if ng != 0 {
		goto da
	}
db:
	m.G0 = t + 48
	f4 = aB
	goto cZ
c0:
	mW = *(*int32)(unsafe.Add(a, uint32(V)+4))
	mX = 1
	*(*uint8)(unsafe.Add(a, uint32(mW)+74)) = uint8(mX)
	aB = aj
	goto m
c1:
	m.StepsLeft = b - 1
	mZ = Fn2959(m, V+12, 1)
	a = m.M
	b = m.StepsLeft
	if mZ == 0 {
		aB = aj
		goto m
	}
	m0 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	f0 = m0 + 1
	goto c2
c3:
	*(*int32)(unsafe.Add(a, uint32(V)+180)) = dd
	goto c4
c5:
	m6 = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m7 = 1
	*(*uint8)(unsafe.Add(a, uint32(m6)+74)) = uint8(m7)
	aB = aj
	goto m
c6:
	m.StepsLeft = b - 1
	m9 = Fn2959(m, W+12, 1)
	a = m.M
	b = m.StepsLeft
	if m9 == 0 {
		aB = aj
		goto m
	}
	na = *(*int32)(unsafe.Add(a, uint32(W)+20))
	f2 = na + 1
	goto c7
c8:
	*(*int32)(unsafe.Add(a, uint32(W)+180)) = df
	goto c9
da:
	f3 = *(*int32)(unsafe.Add(a, uint32(t)+40))
	if f3 != 0 {
		goto dc
	}
dd:
	nk = *(*int32)(unsafe.Add(a, uint32(t)+28))
	nl = *(*int32)(unsafe.Add(a, uint32(t)+32))
	*(*int32)(unsafe.Add(a, uint32(nk))) = nl
	goto db
dc:
	br = *(*int32)(unsafe.Add(a, uint32(t)+36))
	nh = *(*int32)(unsafe.Add(a, uint32(br)+140))
	ni = *(*int32)(unsafe.Add(a, uint32(br)+144))
	*(*int32)(unsafe.Add(a, uint32(nh+ni<<2))) = f3
	nj = *(*int32)(unsafe.Add(a, uint32(br)+144))
	*(*int32)(unsafe.Add(a, uint32(br)+144)) = nj + 1
	goto dd
cH:
	ns = *(*int32)(unsafe.Add(a, uint32(u)+4))
	nt = 1
	*(*uint8)(unsafe.Add(a, uint32(ns)+74)) = uint8(nt)
	dh = 0
	goto af
cI:
	m.StepsLeft = b - 1
	nv = Fn2959(m, u+12, 5)
	a = m.M
	b = m.StepsLeft
	if nv != 0 {
		nw = *(*int32)(unsafe.Add(a, uint32(u)+20))
		f8 = nw + 5
		goto cJ
	}
	dh = 0
	goto af
cK:
	nz = *(*int32)(unsafe.Add(a, uint32(u)+300))
	*(*int32)(unsafe.Add(a, uint32(u)+300)) = nz + 1
	goto cL
cN:
	*(*int32)(unsafe.Add(a, uint32(u)+180)) = dg
	goto cO
cP:
	r = 0
	goto b
bH:
	nH = *(*int32)(unsafe.Add(a, uint32(gc)+52))
	bu = nH
	goto bI
bJ:
	aH = 1
	goto n
F:
	n4 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	n5 = 1
	*(*uint8)(unsafe.Add(a, uint32(n4)+74)) = uint8(n5)
	aH = 0
	goto n
bK:
	m.StepsLeft = b - 1
	nJ = Fn2959(m, dl, 1)
	a = m.M
	b = m.StepsLeft
	if nJ != 0 {
		nK = *(*int32)(unsafe.Add(a, uint32(j)+20))
		ge = nK + 1
		goto bL
	}
	aH = 0
	goto n
bM:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = dm
	goto bN
bO:
	bv = bu
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bw = *(*int32)(unsafe.Add(a, uint32(j)+20))
	gf = bw + 4
	if gf < 0 {
		goto F
	}
	nP = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(nP-bw) <= 3 {
		goto df
	}
	gg = gf
dg:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = gg
	nS = *(*int32)(unsafe.Add(a, uint32(j)+16))
	nT = 178
	*(*uint8)(unsafe.Add(a, uint32(nS+bw))) = uint8(nT)
	gh = *(*int32)(unsafe.Add(a, uint32(j)+184))
	nU = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(nU) < uint32(gh) {
		goto dh
	}
di:
	nV = *(*int32)(unsafe.Add(a, uint32(j)+16))
	gi = nV + bw
	*(*uint16)(unsafe.Add(a, uint32(gi)+1)) = uint16(bv)
	nW = int32(uint32(bv) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(gi+3))) = uint8(nW)
	gj = bv + 1
	if dj != gj {
		bv = gj
		goto de
	}
	goto bP
df:
	m.StepsLeft = b - 1
	nQ = Fn2959(m, dl, 4)
	a = m.M
	b = m.StepsLeft
	if nQ != 0 {
		nR = *(*int32)(unsafe.Add(a, uint32(j)+20))
		gg = nR + 4
		goto dg
	}
	aH = 0
	goto n
dh:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = gh
	goto di
bQ:
	m.StepsLeft = b - 1
	nY = Fn2959(m, dl, 1)
	a = m.M
	b = m.StepsLeft
	if nY != 0 {
		nZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
		gl = nZ + 1
		goto bR
	}
	aH = 0
	goto n
bS:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = do
	goto bT
b1:
	r = 0
	goto b
b2:
	n8 = *(*int32)(unsafe.Add(a, uint32(X)+4))
	n9 = 1
	*(*uint8)(unsafe.Add(a, uint32(n8)+74)) = uint8(n9)
	r = 0
	goto b
b3:
	m.StepsLeft = b - 1
	ob = Fn11124(m, X+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if ob == 0 {
		r = 0
		goto b
	}
	oc = *(*int32)(unsafe.Add(a, uint32(X)+20))
	gn = oc + 1
	goto b4
b5:
	*(*int32)(unsafe.Add(a, uint32(X)+180)) = dq
	goto b6
b7:
	ol = *(*int32)(unsafe.Add(a, uint32(gp)))
	m.StepsLeft = b - 1
	om = Fn2985(m, v, ol)
	a = m.M
	b = m.StepsLeft
	if om == 0 {
		a6 = R
		goto s
	}
	goto b8
b9:
	gq = 118
	goto ca
cb:
	oo = *(*int32)(unsafe.Add(a, uint32(v)+420))
	m.StepsLeft = b - 1
	op = Fn3050(m, v, oo)
	a = m.M
	b = m.StepsLeft
	if op == 0 {
		a6 = R
		goto s
	}
	goto cc
cd:
	oq = *(*int32)(unsafe.Add(a, uint32(v)+4))
	or = 1
	*(*uint8)(unsafe.Add(a, uint32(oq)+74)) = uint8(or)
	gu = 0
	goto ci
ce:
	m.StepsLeft = b - 1
	ot = Fn2959(m, v+12, 2)
	a = m.M
	b = m.StepsLeft
	if ot == 0 {
		a6 = R
		goto s
	}
	ou = *(*int32)(unsafe.Add(a, uint32(v)+20))
	gs = ou + 2
	goto cf
cg:
	*(*int32)(unsafe.Add(a, uint32(v)+180)) = gt
	goto ch
cj:
	oz = *(*int32)(unsafe.Add(a, uint32(z)+4))
	oA = 1
	*(*uint8)(unsafe.Add(a, uint32(oz)+74)) = uint8(oA)
	du = 0
	goto ac
ck:
	m.StepsLeft = b - 1
	oC = Fn2959(m, z+12, 1)
	a = m.M
	b = m.StepsLeft
	if oC != 0 {
		oD = *(*int32)(unsafe.Add(a, uint32(z)+20))
		gw = oD + 1
		goto cl
	}
	du = 0
	goto ac
cm:
	oG = *(*int32)(unsafe.Add(a, uint32(z)+300))
	*(*int32)(unsafe.Add(a, uint32(z)+300)) = oG + 1
	goto cn
cp:
	*(*int32)(unsafe.Add(a, uint32(z)+180)) = dt
	goto cq
dj:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
G:
	dx = dw
	goto ad
cr:
	gA = dv + 5
	if gA < dv {
		goto dj
	}
	if aI == gA {
		dw = 1
		goto G
	}
	goto cs
ct:
	oR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	oS = 1
	*(*uint8)(unsafe.Add(a, uint32(oR)+74)) = uint8(oS)
	dx = 0
	goto ad
cu:
	gC = 0
	m.StepsLeft = b - 1
	oV = Fn2959(m, w+12, 5)
	a = m.M
	b = m.StepsLeft
	if oV == gC {
		dw = gC
		goto G
	}
	oW = *(*int32)(unsafe.Add(a, uint32(w)+20))
	gD = oW + 5
	goto cv
cw:
	*(*int32)(unsafe.Add(a, uint32(w)+180)) = gE
	goto cx
cy:
	o8 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	a7 = *(*int32)(unsafe.Add(a, uint32(A)))
	o9 = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	m.StepsLeft = b - 1
	x = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if x == 0 {
		goto dk
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = a7 + 416
	pc = *(*int32)(unsafe.Add(a, uint32(a7)+416))
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = pc
	*(*int32)(unsafe.Add(a, uint32(a7)+416)) = x
	if uint32(o8-1) < 2 {
		goto dl
	}
	gF = 6
dm:
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(gF)
	pd = *(*int32)(unsafe.Add(a, uint32(a7)+420))
	*(*int64)(unsafe.Add(a, uint32(x)+36)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(x)+28)) = -1
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+24)) = uint8(dy)
	*(*int32)(unsafe.Add(a, uint32(x)+20)) = dy
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(dy)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = pd
	*(*int32)(unsafe.Add(a, uint32(x)+32)) = x + 44
dn:
	aJ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = x
	if aJ != 0 {
		goto do
	}
	dz = x
dp:
	if dz == 0 {
		goto dq
	}
	gH = *(*int32)(unsafe.Add(a, uint32(A)))
	gI = *(*int32)(unsafe.Add(a, uint32(gH)+184))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = gI
	gL = gH
	gM = dz
	gN = gI
	goto cz
dk:
	pa = *(*int32)(unsafe.Add(a, uint32(o9)))
	pb = 1
	*(*uint8)(unsafe.Add(a, uint32(pa)+73)) = uint8(pb)
	goto dn
dl:
	gF = 7
	goto dm
do:
	gG = *(*int32)(unsafe.Add(a, uint32(aJ)+32))
	if gG != aJ+44 {
		goto dr
	}
ds:
	pe = *(*int32)(unsafe.Add(a, uint32(aJ)))
	pf = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	*(*int32)(unsafe.Add(a, uint32(pe))) = pf
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
	pg = *(*int32)(unsafe.Add(a, uint32(A)+12))
	dz = pg
	goto dp
dr:
	m.StepsLeft = b - 1
	Fn1062(m, gG)
	a = m.M
	b = m.StepsLeft
	goto ds
dq:
	bz = 0
	goto H
cA:
	pj = *(*int32)(unsafe.Add(a, uint32(S)+4))
	pk = 1
	*(*uint8)(unsafe.Add(a, uint32(pj)+74)) = uint8(pk)
	bz = 0
	goto H
cB:
	m.StepsLeft = b - 1
	pm = Fn2959(m, S+12, 1)
	a = m.M
	b = m.StepsLeft
	if pm != 0 {
		pn = *(*int32)(unsafe.Add(a, uint32(S)+20))
		gQ = pn + 1
		goto cC
	}
	bz = 0
	goto H
cD:
	*(*int32)(unsafe.Add(a, uint32(S)+180)) = gR
	goto cE
bd:
	aC = 0
	goto g
dt:
	aC = am
	goto g
be:
	e = *(*int32)(unsafe.Add(a, uint32(d)))
	ak = 0
	i = d + 12
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	if pz != 0 {
		goto du
	}
dv:
	goto p
J:
	goto bf
d:
	m.G0 = a8 + 16
	goto dt
ah:
	if hp == 0 {
		am = aq
		goto d
	}
	rs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	if rs == 0 {
		goto J
	}
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	bD = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bD != -1 {
		goto dw
	}
	hC = q
dx:
	m.StepsLeft = b - 1
	rF = Fn2985(m, hC, pw)
	a = m.M
	b = m.StepsLeft
	if rF == 0 {
		am = aq
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	d1 = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	hD = d1 + 1
	if hD < 0 {
		goto dy
	}
	rI = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if d1 == rI {
		goto dz
	}
	hE = hD
dA:
	*(*int32)(unsafe.Add(a, uint32(ab)+20)) = hE
	rL = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	rM = 226
	*(*uint8)(unsafe.Add(a, uint32(rL+d1))) = uint8(rM)
	rN = *(*int32)(unsafe.Add(a, uint32(ab)+184))
	d2 = rN - 1
	*(*int32)(unsafe.Add(a, uint32(ab)+184)) = d2
	rO = *(*int32)(unsafe.Add(a, uint32(ab)+180))
	if uint32(rO) < uint32(d2) {
		goto dB
	}
dC:
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	if rP == 0 {
		goto J
	}
	rQ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	rR = Fn2989(m, i, rQ, 153, 4)
	a = m.M
	b = m.StepsLeft
	if rR == 0 {
		am = aq
		goto d
	}
	hF = *(*int32)(unsafe.Add(a, uint32(d)))
	rS = *(*int32)(unsafe.Add(a, uint32(hF)+184))
	*(*int32)(unsafe.Add(a, uint32(hF)+184)) = rS + 1
	rT = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	rU = Fn2994(m, rT, 3)
	a = m.M
	b = m.StepsLeft
	if rU == 0 {
		am = aq
		goto d
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	if rV == 0 {
		goto J
	}
	c = *(*int32)(unsafe.Add(a, uint32(d)))
	rW = m.G0
	g = rW - 32
	m.G0 = g
	rX = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if rX == 0 {
		goto ai
	}
	rY = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = -1
	rZ = 153
	hG = g + 28
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hH = at + 5
	if hH < 0 {
		goto dD
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(r2-at) <= 4 {
		goto dE
	}
	hI = hH
dF:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hI
	r5 = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if r5&1 != 0 {
		goto dG
	}
dH:
	r7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(r7+at))) = uint8(rZ)
	r8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d3 = *(*int32)(unsafe.Add(a, uint32(hG)))
	if d3 != -1 {
		goto dI
	}
	hK = 0
dJ:
	*(*int32)(unsafe.Add(a, uint32(at+r8)+1)) = hK
	*(*int32)(unsafe.Add(a, uint32(hG))) = at
	r9 = 25498184
	hL = int32(*(*int8)(unsafe.Add(a, _consts[53])))
	if 0 <= hL {
		hM = hL
		goto dK
	}
	sa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sb = int32(*(*uint16)(unsafe.Add(a, uint32(sa+at)+1)))
	hM = sb + 2
dK:
	sc = int32(*(*int8)(unsafe.Add(a, _consts[54])))
	sd = *(*int32)(unsafe.Add(a, uint32(c)+184))
	d4 = sc + (sd - hM)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = d4
	se = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(se) < uint32(d4) {
		goto dL
	}
dM:
	d5 = 1
aj:
	if d5 == 0 {
		N = cX
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if d6 == 0 {
		goto ak
	}
	hN = *(*int32)(unsafe.Add(a, uint32(i)+128))
	hO = 12
	ba = c + hO
	au = cX
	aM = hN
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = *(*int64)(unsafe.Add(a, uint32(i)+16))
	if k1&1095216660480 == 0 {
		goto p
	}
	*(*uint32)(unsafe.Add(a, uint32(c)+184)) = uint32(k1)
	bK = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if bK == -1 {
		goto al
	}
	hP = -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = hP
	hQ = g + 4
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bL = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if bL == hP {
		goto am
	}
	hR = bL + 5
	if hR < bL {
		goto dO
	}
	if d7 != hR {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(hQ))) = bL
	bN = 1
K:
	if bN == 0 {
		N = au
		goto c
	}
	bO = *(*int32)(unsafe.Add(a, uint32(g)+4))
	hV = bO - bK
	hW = 0
	if base.B2i32(hV < bO)^base.B2i32(hW < bK) == hW {
		goto dP
	}
t:
	goto D
u:
	rq = *(*int32)(unsafe.Add(a, uint32(e)+4))
	rr = 1
	*(*uint8)(unsafe.Add(a, uint32(rq)+74)) = uint8(rr)
	hp = 0
	goto ah
du:
	aK = d + 72
	m.StepsLeft = b - 1
	pA = Fn3368(m, aK, 1)
	a = m.M
	b = m.StepsLeft
	if pA == 0 {
		aa = ak
		goto e
	}
	pB = int32(*(*uint8)(unsafe.Add(a, uint32(i)+120)))
	if pB != 0 {
		goto dQ
	}
dR:
	qJ = *(*int32)(unsafe.Add(a, uint32(e)+184))
	qK = *(*int32)(unsafe.Add(a, uint32(i)+56))
	a9 = qJ - qK
	if a9|0 == 0 {
		goto dS
	}
	if base.B2i32(a9 != 1)|1 == 0 {
		goto dT
	}
	if 16777215 < uint32(a9) {
		goto dU
	}
	qZ = int32(uint32(a9) >> 16)
	hh = 1
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hi = bC + 4
	if hi < 0 {
		goto L
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if uint32(q0-bC) <= 3 {
		goto dW
	}
	hj = hi
dX:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = hj
	q3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	q4 = 230
	*(*uint8)(unsafe.Add(a, uint32(q3+bC))) = uint8(q4)
	q5 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	dV = q5 + 1
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = dV
	q6 = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(q6) < uint32(dV) {
		goto dY
	}
dZ:
	q7 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	hk = q7 + bC
	*(*uint16)(unsafe.Add(a, uint32(hk)+1)) = uint16(a9)
	*(*uint8)(unsafe.Add(a, uint32(hk+3))) = uint8(qZ)
	hl = hh - 1
	if hl != 0 {
		hh = hl
		goto dV
	}
an:
	as = 1
i:
	if as == 0 {
		aa = ak
		goto e
	}
	ra = *(*int32)(unsafe.Add(a, uint32(e)+420))
	rb = *(*int32)(unsafe.Add(a, uint32(i)+104))
	m.StepsLeft = b - 1
	rc = Fn3051(m, e, ra, rb, 2)
	a = m.M
	b = m.StepsLeft
	if rc == 0 {
		aa = ak
		goto e
	}
	dX = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hm = dX + 1
	if hm < 0 {
		goto u
	}
	rd = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dX == rd {
		goto d0
	}
	hn = hm
d1:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = hn
	rg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	rh = 168
	*(*uint8)(unsafe.Add(a, uint32(rg+dX))) = uint8(rh)
	ri = *(*int32)(unsafe.Add(a, uint32(e)+184))
	dY = ri - 2
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = dY
	rj = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(rj) < uint32(dY) {
		goto d2
	}
d3:
	rk = int32(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	if rk == 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	rl = Fn3370(m, aK)
	a = m.M
	b = m.StepsLeft
	if rl == 0 {
		aa = ak
		goto e
	}
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+36)))
	if rm != 0 {
		goto d4
	}
d5:
	aa = 1
e:
	hp = aa
	goto ah
ao:
	goto dv
dQ:
	dD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gS = dD + 1
	if gS < 0 {
		goto u
	}
	dE = e + 12
	pC = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dD == pC {
		goto d6
	}
	gT = gS
d7:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = gT
	pF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	pG = 231
	*(*uint8)(unsafe.Add(a, uint32(pF+dD))) = uint8(pG)
	gU = *(*int32)(unsafe.Add(a, uint32(e)+184))
	pH = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(pH) < uint32(gU) {
		goto d8
	}
d9:
	dF = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gV = dF + 1
	if gV < 0 {
		goto u
	}
	pI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dF == pI {
		goto ea
	}
	gW = gV
eb:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = gW
	pL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	pM = 3
	*(*uint8)(unsafe.Add(a, uint32(pL+dF))) = uint8(pM)
	pN = *(*int32)(unsafe.Add(a, uint32(e)+184))
	dG = pN + 1
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = dG
	pO = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(pO) < uint32(dG) {
		goto ec
	}
ed:
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(i)+120)))
	if pP == 0 {
		goto ao
	}
	ar = d + 120
	P = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	pQ = *(*int32)(unsafe.Add(a, uint32(P)+420))
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if pR == 1 {
		goto ee
	}
	Y = P
ef:
	dJ = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	gZ = dJ + 1
	if gZ < 0 {
		g5 = Y
		goto ap
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(Y)+24))
	if dJ == p2 {
		goto eg
	}
	g0 = gZ
eh:
	*(*int32)(unsafe.Add(a, uint32(Y)+20)) = g0
	p5 = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	p6 = 231
	*(*uint8)(unsafe.Add(a, uint32(p5+dJ))) = uint8(p6)
	g1 = *(*int32)(unsafe.Add(a, uint32(Y)+184))
	p7 = *(*int32)(unsafe.Add(a, uint32(Y)+180))
	if uint32(p7) < uint32(g1) {
		goto ei
	}
ej:
	m.StepsLeft = b - 1
	p8 = Fn3380(m, ar, pQ)
	a = m.M
	b = m.StepsLeft
	if p8 == 0 {
		goto j
	}
	g2 = 1
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if p9 != g2 {
		bA = g2
		goto M
	}
	qa = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	m.StepsLeft = b - 1
	qb = Fn11126(m, qa, 2, 232)
	a = m.M
	b = m.StepsLeft
	if qb == 0 {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	dK = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	g3 = dK + 1
	if g3 < 0 {
		goto ek
	}
	qe = *(*int32)(unsafe.Add(a, uint32(Z)+24))
	if dK == qe {
		goto el
	}
	g4 = g3
em:
	*(*int32)(unsafe.Add(a, uint32(Z)+20)) = g4
	qh = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	qi = 164
	*(*uint8)(unsafe.Add(a, uint32(qh+dK))) = uint8(qi)
	qj = *(*int32)(unsafe.Add(a, uint32(Z)+184))
	dL = 1
	dM = qj - dL
	*(*int32)(unsafe.Add(a, uint32(Z)+184)) = dM
	qk = *(*int32)(unsafe.Add(a, uint32(Z)+180))
	if uint32(dM) <= uint32(qk) {
		bA = dL
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+180)) = dM
	bA = dL
M:
	g6 = bA
en:
	if g6 == 0 {
		aa = ak
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g7 = dN + 1
	if g7 < 0 {
		goto u
	}
	qn = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dN == qn {
		goto eo
	}
	g8 = g7
ep:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = g8
	qq = *(*int32)(unsafe.Add(a, uint32(e)+16))
	qr = 226
	*(*uint8)(unsafe.Add(a, uint32(qq+dN))) = uint8(qr)
	qs = *(*int32)(unsafe.Add(a, uint32(e)+184))
	dO = qs - 1
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = dO
	qt = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(qt) < uint32(dO) {
		goto eq
	}
er:
	qu = 231
	bB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g9 = bB + 1
	if g9 < 0 {
		goto es
	}
	qx = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bB == qx {
		goto et
	}
	ha = g9
eu:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ha
	qA = 25498808
	qB = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if qB&1 != 0 {
		goto ev
	}
ew:
	qD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*uint8)(unsafe.Add(a, uint32(qD+bB))) = uint8(qu)
	hb = int32(*(*int8)(unsafe.Add(a, _consts[56])))
	if 0 <= hb {
		hc = hb
		goto ex
	}
	qE = *(*int32)(unsafe.Add(a, uint32(e)+16))
	qF = int32(*(*uint16)(unsafe.Add(a, uint32(qE+bB)+1)))
	hc = qF + 2
ex:
	qG = int32(*(*int8)(unsafe.Add(a, _consts[57])))
	qH = *(*int32)(unsafe.Add(a, uint32(e)+184))
	dP = qG + (qH - hc)
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = dP
	qI = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(qI) < uint32(dP) {
		goto ey
	}
ez:
	dQ = 1
aq:
	if dQ == 0 {
		aa = ak
		goto e
	}
	goto dR
d6:
	m.StepsLeft = b - 1
	pD = Fn11124(m, dE, 1, 128)
	a = m.M
	b = m.StepsLeft
	if pD == 0 {
		aa = ak
		goto e
	}
	pE = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gT = pE + 1
	goto d7
d8:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = gU
	goto d9
ea:
	m.StepsLeft = b - 1
	pJ = Fn11124(m, dE, 1, 128)
	a = m.M
	b = m.StepsLeft
	if pJ == 0 {
		aa = ak
		goto e
	}
	pK = *(*int32)(unsafe.Add(a, uint32(e)+20))
	gW = pK + 1
	goto eb
ec:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = dG
	goto ed
j:
	g6 = 0
	goto en
ap:
	ql = *(*int32)(unsafe.Add(a, uint32(g5)+4))
	qm = 1
	*(*uint8)(unsafe.Add(a, uint32(ql)+74)) = uint8(qm)
	goto j
ee:
	dH = *(*int32)(unsafe.Add(a, uint32(P)+20))
	gX = dH + 1
	if gX < 0 {
		g5 = P
		goto ap
	}
	pS = *(*int32)(unsafe.Add(a, uint32(P)+24))
	if dH == pS {
		goto eA
	}
	gY = gX
eB:
	*(*int32)(unsafe.Add(a, uint32(P)+20)) = gY
	pV = *(*int32)(unsafe.Add(a, uint32(P)+16))
	pW = 163
	*(*uint8)(unsafe.Add(a, uint32(pV+dH))) = uint8(pW)
	pX = *(*int32)(unsafe.Add(a, uint32(P)+184))
	dI = pX + 1
	*(*int32)(unsafe.Add(a, uint32(P)+184)) = dI
	pY = *(*int32)(unsafe.Add(a, uint32(P)+180))
	if uint32(pY) < uint32(dI) {
		goto eC
	}
eD:
	pZ = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	m.StepsLeft = b - 1
	p0 = Fn11126(m, pZ, 2, 233)
	a = m.M
	b = m.StepsLeft
	if p0 == 0 {
		goto j
	}
	p1 = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	Y = p1
	goto ef
eA:
	m.StepsLeft = b - 1
	pT = Fn11124(m, P+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if pT == 0 {
		goto j
	}
	pU = *(*int32)(unsafe.Add(a, uint32(P)+20))
	gY = pU + 1
	goto eB
eC:
	*(*int32)(unsafe.Add(a, uint32(P)+180)) = dI
	goto eD
eg:
	m.StepsLeft = b - 1
	p3 = Fn11124(m, Y+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if p3 == 0 {
		goto j
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(Y)+20))
	g0 = p4 + 1
	goto eh
ei:
	*(*int32)(unsafe.Add(a, uint32(Y)+180)) = g1
	goto ej
ek:
	qc = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	qd = 1
	*(*uint8)(unsafe.Add(a, uint32(qc)+74)) = uint8(qd)
	goto j
el:
	m.StepsLeft = b - 1
	qf = Fn11124(m, Z+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if qf == 0 {
		bA = 0
		goto M
	}
	qg = *(*int32)(unsafe.Add(a, uint32(Z)+20))
	g4 = qg + 1
	goto em
eo:
	m.StepsLeft = b - 1
	qo = Fn11124(m, dE, 1, 128)
	a = m.M
	b = m.StepsLeft
	if qo == 0 {
		aa = ak
		goto e
	}
	qp = *(*int32)(unsafe.Add(a, uint32(e)+20))
	g8 = qp + 1
	goto ep
eq:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = dO
	goto er
es:
	qv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	qw = 1
	*(*uint8)(unsafe.Add(a, uint32(qv)+74)) = uint8(qw)
	dQ = 0
	goto aq
et:
	m.StepsLeft = b - 1
	qy = Fn2959(m, e+12, 1)
	a = m.M
	b = m.StepsLeft
	if qy != 0 {
		qz = *(*int32)(unsafe.Add(a, uint32(e)+20))
		ha = qz + 1
		goto eu
	}
	dQ = 0
	goto aq
ev:
	qC = *(*int32)(unsafe.Add(a, uint32(e)+300))
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = qC + 1
	goto ew
ey:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = dP
	goto ez
L:
	q8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	q9 = 1
	*(*uint8)(unsafe.Add(a, uint32(q8)+74)) = uint8(q9)
	as = 0
	goto i
dU:
	dW = 0
	m.StepsLeft = b - 1
	Fn2962(m, e, dW, 293, dW)
	a = m.M
	b = m.StepsLeft
	as = dW
	goto i
dS:
	dR = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hd = dR + 1
	if hd < 0 {
		goto L
	}
	qL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dR == qL {
		goto eE
	}
	he = hd
eF:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = he
	qO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	qP = 228
	*(*uint8)(unsafe.Add(a, uint32(qO+dR))) = uint8(qP)
	qQ = *(*int32)(unsafe.Add(a, uint32(e)+184))
	dS = qQ + 1
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = dS
	qR = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(dS) <= uint32(qR) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = dS
	as = 1
	goto i
eE:
	m.StepsLeft = b - 1
	qM = Fn2959(m, e+12, 1)
	a = m.M
	b = m.StepsLeft
	if qM != 0 {
		qN = *(*int32)(unsafe.Add(a, uint32(e)+20))
		he = qN + 1
		goto eF
	}
	as = 0
	goto i
dT:
	dT = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hf = dT + 1
	if hf < 0 {
		goto L
	}
	qS = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if dT == qS {
		goto eG
	}
	hg = hf
eH:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = hg
	qV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	qW = 229
	*(*uint8)(unsafe.Add(a, uint32(qV+dT))) = uint8(qW)
	qX = *(*int32)(unsafe.Add(a, uint32(e)+184))
	dU = qX + 2
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = dU
	qY = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(dU) <= uint32(qY) {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = dU
	as = 1
	goto i
eG:
	m.StepsLeft = b - 1
	qT = Fn2959(m, e+12, 1)
	a = m.M
	b = m.StepsLeft
	if qT != 0 {
		qU = *(*int32)(unsafe.Add(a, uint32(e)+20))
		hg = qU + 1
		goto eH
	}
	as = 0
	goto i
dW:
	m.StepsLeft = b - 1
	q1 = Fn2959(m, e+12, 4)
	a = m.M
	b = m.StepsLeft
	if q1 != 0 {
		q2 = *(*int32)(unsafe.Add(a, uint32(e)+20))
		hj = q2 + 4
		goto dX
	}
	as = 0
	goto i
dY:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = dV
	goto dZ
d0:
	m.StepsLeft = b - 1
	re = Fn11124(m, e+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if re == 0 {
		aa = ak
		goto e
	}
	rf = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hn = rf + 1
	goto d1
d2:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = dY
	goto d3
d4:
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = 0
	if aL != 0 {
		goto eI
	}
eJ:
	rp = 0
	*(*uint8)(unsafe.Add(a, uint32(aK)+36)) = uint8(rp)
	goto d5
eI:
	ho = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	if ho != aL+44 {
		goto eK
	}
eL:
	rn = *(*int32)(unsafe.Add(a, uint32(aL)))
	ro = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(rn))) = ro
	m.StepsLeft = b - 1
	Fn1062(m, aL)
	a = m.M
	b = m.StepsLeft
	goto eJ
eK:
	m.StepsLeft = b - 1
	Fn1062(m, ho)
	a = m.M
	b = m.StepsLeft
	goto eL
dw:
	hq = -1
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = hq
	hr = a8 + 12
	dZ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	bE = *(*int32)(unsafe.Add(a, uint32(q)+176))
	if bE == hq {
		goto ar
	}
	hs = bE + 5
	if hs < bE {
		goto eM
	}
	if dZ != hs {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(hr))) = bE
	bG = 1
N:
	if bG == 0 {
		am = aq
		goto d
	}
	bH = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	hw = bH - bD
	hx = 0
	if base.B2i32(hw < bH)^base.B2i32(hx < bD) == hx {
		goto eN
	}
eO:
	goto D
eM:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	*(*int32)(unsafe.Add(a, uint32(hr))) = dZ
	*(*int32)(unsafe.Add(a, uint32(q)+176)) = dZ
	bF = *(*int32)(unsafe.Add(a, uint32(q)+20))
	ht = bF + 5
	if ht < 0 {
		goto eP
	}
	rv = *(*int32)(unsafe.Add(a, uint32(q)+300))
	rw = *(*int32)(unsafe.Add(a, uint32(q)+24))
	if uint32(rw-bF) <= 4 {
		goto eQ
	}
	hu = ht
eR:
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = hu
	rz = *(*int32)(unsafe.Add(a, uint32(q)+16))
	rA = 151
	*(*uint8)(unsafe.Add(a, uint32(rz+bF))) = uint8(rA)
	hv = *(*int32)(unsafe.Add(a, uint32(q)+184))
	rB = *(*int32)(unsafe.Add(a, uint32(q)+180))
	if uint32(rB) < uint32(hv) {
		goto eS
	}
eT:
	rC = *(*int32)(unsafe.Add(a, uint32(q)+16))
	*(*int32)(unsafe.Add(a, uint32(rC+bF)+1)) = rv
	bG = 1
	goto N
eP:
	rt = *(*int32)(unsafe.Add(a, uint32(q)+4))
	ru = 1
	*(*uint8)(unsafe.Add(a, uint32(rt)+74)) = uint8(ru)
	bG = 0
	goto N
eQ:
	m.StepsLeft = b - 1
	rx = Fn2959(m, q+12, 5)
	a = m.M
	b = m.StepsLeft
	if rx != 0 {
		ry = *(*int32)(unsafe.Add(a, uint32(q)+20))
		hu = ry + 5
		goto eR
	}
	bG = 0
	goto N
eS:
	*(*int32)(unsafe.Add(a, uint32(q)+180)) = hv
	goto eT
eU:
	rE = *(*int32)(unsafe.Add(a, uint32(d)))
	hC = rE
	goto dx
eN:
	rD = *(*int32)(unsafe.Add(a, uint32(q)+16))
	bI = bD
	hy = hw
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hz = bI + (rD + 1)
	d0 = *(*int32)(unsafe.Add(a, uint32(hz)))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hy
	if d0 == 0 {
		goto eU
	}
	bJ = bI + d0
	if base.B2i32(d0 < 0) != base.B2i32(bJ < bI) {
		goto D
	}
	hA = bH - bJ
	hB = 0
	if base.B2i32(hA < bH)^base.B2i32(hB < bJ) == hB {
		bI = bJ
		hy = hA
		goto eV
	}
	goto eO
dy:
	rG = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	rH = 1
	*(*uint8)(unsafe.Add(a, uint32(rG)+74)) = uint8(rH)
	am = aq
	goto d
dz:
	m.StepsLeft = b - 1
	rJ = Fn11124(m, ab+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if rJ == 0 {
		am = aq
		goto d
	}
	rK = *(*int32)(unsafe.Add(a, uint32(ab)+20))
	hE = rK + 1
	goto dA
dB:
	*(*int32)(unsafe.Add(a, uint32(ab)+180)) = d2
	goto dC
eW:
	if N == 0 {
		am = aq
		goto d
	}
	kM = 1
	zK = int32(*(*uint8)(unsafe.Add(a, uint32(d)+176)))
	if zK == 0 {
		am = kM
		goto d
	}
	kN = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if kN != d+152 {
		goto eX
	}
eY:
	zL = int32(*(*uint8)(unsafe.Add(a, uint32(i)+120)))
	if zL == 0 {
		goto as
	}
	cS = *(*int32)(unsafe.Add(a, uint32(i)+108))
	kO = 0
	*(*int32)(unsafe.Add(a, uint32(i)+108)) = kO
	if cS == kO {
		goto as
	}
	aW = *(*int32)(unsafe.Add(a, uint32(cS)+12))
	*(*int32)(unsafe.Add(a, uint32(cS)+12)) = 0
	if aW != 0 {
		goto eZ
	}
e0:
	m.StepsLeft = b - 1
	Fn1062(m, cS)
	a = m.M
	b = m.StepsLeft
as:
	zO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+96)))
	if zO == 0 {
		goto at
	}
	aX = *(*int32)(unsafe.Add(a, uint32(i)+72))
	kQ = 0
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = kQ
	if aX == kQ {
		goto at
	}
	kR = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	if kR != aX+44 {
		goto e1
	}
e2:
	zP = *(*int32)(unsafe.Add(a, uint32(aX)))
	zQ = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	*(*int32)(unsafe.Add(a, uint32(zP))) = zQ
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
at:
	kS = *(*int32)(unsafe.Add(a, uint32(i)+40))
	if kS != 0 {
		goto e3
	}
e4:
	zU = *(*int32)(unsafe.Add(a, uint32(i)+28))
	zV = *(*int32)(unsafe.Add(a, uint32(i)+32))
	*(*int32)(unsafe.Add(a, uint32(zU))) = zV
	zW = *(*int32)(unsafe.Add(a, uint32(i)))
	zX = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(zW))) = zX
	zY = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+176)) = uint8(zY)
	am = kM
	goto d
c:
	m.G0 = g + 32
	goto eW
ai:
	N = 1
	goto c
dD:
	r0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	r1 = 1
	*(*uint8)(unsafe.Add(a, uint32(r0)+74)) = uint8(r1)
	d5 = 0
	goto aj
dE:
	m.StepsLeft = b - 1
	r3 = Fn2959(m, c+12, 5)
	a = m.M
	b = m.StepsLeft
	if r3 != 0 {
		r4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
		hI = r4 + 5
		goto dF
	}
	d5 = 0
	goto aj
dG:
	r6 = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = r6 + 1
	goto dH
e5:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
dI:
	hJ = d3 - at
	if base.B2i32(hJ < d3) != base.B2i32(0 < at) {
		goto e5
	}
	hK = hJ
	goto dJ
dL:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = d4
	goto dM
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = rY
	cM = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if cM == -1 {
		goto ai
	}
	kA = -1
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = kA
	kB = g + 4
	fc = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cN = *(*int32)(unsafe.Add(a, uint32(c)+176))
	if cN == kA {
		goto au
	}
	kC = cN + 5
	if kC < cN {
		goto e6
	}
	if fc != kC {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(kB))) = cN
	aV = 1
O:
	if aV == 0 {
		N = aV
		goto c
	}
	cP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	kG = cP - cM
	kH = 0
	if base.B2i32(kG < cP)^base.B2i32(kH < cM) == kH {
		goto e7
	}
e8:
	goto t
e9:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8588664
	base.Wasm_trap_unreachable()
	for {
	}
al:
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h1 = d9 + 1
	if h1 < 0 {
		goto fa
	}
	bR = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ss = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if d9 == ss {
		goto fb
	}
	h2 = h1
fc:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h2
	sv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sw = 226
	*(*uint8)(unsafe.Add(a, uint32(sv+d9))) = uint8(sw)
	sx = *(*int32)(unsafe.Add(a, uint32(c)+184))
	ea = sx - 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ea
	sy = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(sy) < uint32(ea) {
		goto fd
	}
fe:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h3 = eb + 1
	if h3 < 0 {
		goto ff
	}
	sB = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if eb == sB {
		goto fg
	}
	h4 = h3
fh:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h4
	sE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sF = 231
	*(*uint8)(unsafe.Add(a, uint32(sE+eb))) = uint8(sF)
	h5 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	sG = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(sG) < uint32(h5) {
		goto fi
	}
fj:
	ec = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h6 = ec + 1
	if h6 < 0 {
		goto fk
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ec == sJ {
		goto fl
	}
	h7 = h6
fm:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h7
	sM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sN = 226
	*(*uint8)(unsafe.Add(a, uint32(sM+ec))) = uint8(sN)
	sO = *(*int32)(unsafe.Add(a, uint32(c)+184))
	ed = sO - 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = ed
	sP = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(sP) < uint32(ed) {
		goto fn
	}
fo:
	h8 = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(h8)
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(h8)
	sQ = int32(*(*uint8)(unsafe.Add(a, uint32(i)+120)))
	if sQ != 0 {
		goto fp
	}
fq:
	eq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iA = eq + 1
	if iA < 0 {
		goto fr
	}
	t4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if eq == t4 {
		goto fs
	}
	iB = iA
ft:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iB
	t7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t8 = 228
	*(*uint8)(unsafe.Add(a, uint32(t7+eq))) = uint8(t8)
	t9 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	er = t9 + 1
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = er
	ua = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(ua) < uint32(er) {
		goto fu
	}
fv:
	aS = 0
	ub = *(*int32)(unsafe.Add(a, uint32(i)+104))
	m.StepsLeft = b - 1
	uc = Fn3051(m, c, bR, ub, aS)
	a = m.M
	b = m.StepsLeft
	if uc == aS {
		ao = aS
		goto f
	}
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if ud != 0 {
		goto fw
	}
fx:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kj = e1 + 1
	if kj < 0 {
		goto fy
	}
	yS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e1 == yS {
		goto fz
	}
	kk = kj
fA:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kk
	yV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	yW = 226
	*(*uint8)(unsafe.Add(a, uint32(yV+e1))) = uint8(yW)
	yX = *(*int32)(unsafe.Add(a, uint32(c)+184))
	e2 = 1
	e3 = yX - e2
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = e3
	yY = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(e3) <= uint32(yY) {
		ao = e2
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = e3
	ao = e2
f:
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+20)))
	if yZ == 0 {
		goto av
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	if cK != 0 {
		goto fB
	}
fC:
	cL = *(*int32)(unsafe.Add(a, uint32(g)+4))
	km = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = km
	if cL == km {
		goto av
	}
	aU = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	*(*int32)(unsafe.Add(a, uint32(cL)+12)) = 0
	if aU != 0 {
		goto fD
	}
fE:
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
av:
	bh = 0
	if ao == bh {
		N = bh
		goto c
	}
	y4 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if i == y4 {
		goto fF
	}
	zl = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = -1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = zl
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = c
	zm = *(*int32)(unsafe.Add(a, uint32(c)+212))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = zm
	zn = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = zn
	zo = *(*int32)(unsafe.Add(a, uint32(c)+420))
	zp = *(*int32)(unsafe.Add(a, uint32(zo)+60))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = zp
	zq = *(*int32)(unsafe.Add(a, uint32(aM)))
	m.StepsLeft = b - 1
	zr = Fn2995(m, g+4, zq, i)
	a = m.M
	b = m.StepsLeft
	e7 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	e8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	zs = *(*int32)(unsafe.Add(a, uint32(e8)+212))
	if uint32(e7) < uint32(zs) {
		goto fG
	}
	ky = e8
fH:
	zx = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(ky)+184)) = zx
	if zr == 0 {
		N = bh
		goto c
	}
fI:
	zy = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if d6 == zy {
		goto fJ
	}
	goto e9
dO:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, uint32(hQ))) = d7
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = d7
	bM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hS = bM + 5
	if hS < 0 {
		goto fK
	}
	sh = *(*int32)(unsafe.Add(a, uint32(c)+300))
	si = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(si-bM) <= 4 {
		goto fL
	}
	hT = hS
fM:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hT
	sl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sm = 151
	*(*uint8)(unsafe.Add(a, uint32(sl+bM))) = uint8(sm)
	hU = *(*int32)(unsafe.Add(a, uint32(c)+184))
	sn = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(sn) < uint32(hU) {
		goto fN
	}
fO:
	so = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(so+bM)+1)) = sh
	bN = 1
	goto K
fK:
	sf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sg = 1
	*(*uint8)(unsafe.Add(a, uint32(sf)+74)) = uint8(sg)
	bN = 0
	goto K
fL:
	m.StepsLeft = b - 1
	sj = Fn2959(m, c+12, 5)
	a = m.M
	b = m.StepsLeft
	if sj != 0 {
		sk = *(*int32)(unsafe.Add(a, uint32(c)+20))
		hT = sk + 5
		goto fM
	}
	bN = 0
	goto K
fN:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = hU
	goto fO
dP:
	sp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hX = hV
	bP = bK
fP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = bP + (sp + 1)
	d8 = *(*int32)(unsafe.Add(a, uint32(hY)))
	*(*int32)(unsafe.Add(a, uint32(hY))) = hX
	if d8 == 0 {
		goto al
	}
	bQ = d8 + bP
	if base.B2i32(d8 < 0) != base.B2i32(bQ < bP) {
		goto t
	}
	hZ = bO - bQ
	h0 = 0
	if base.B2i32(hZ < bO)^base.B2i32(h0 < bQ) == h0 {
		hX = hZ
		bP = bQ
		goto fP
	}
	goto t
fa:
	sq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sr = 1
	*(*uint8)(unsafe.Add(a, uint32(sq)+74)) = uint8(sr)
	N = au
	goto c
fb:
	m.StepsLeft = b - 1
	st = Fn11124(m, ba, 1, 128)
	a = m.M
	b = m.StepsLeft
	if st == 0 {
		N = au
		goto c
	}
	su = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h2 = su + 1
	goto fc
fd:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ea
	goto fe
ff:
	sz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sA = 1
	*(*uint8)(unsafe.Add(a, uint32(sz)+74)) = uint8(sA)
	N = au
	goto c
fg:
	m.StepsLeft = b - 1
	sC = Fn11124(m, ba, 1, 128)
	a = m.M
	b = m.StepsLeft
	if sC == 0 {
		N = au
		goto c
	}
	sD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h4 = sD + 1
	goto fh
fi:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = h5
	goto fj
fk:
	sH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	sI = 1
	*(*uint8)(unsafe.Add(a, uint32(sH)+74)) = uint8(sI)
	N = au
	goto c
fl:
	m.StepsLeft = b - 1
	sK = Fn11124(m, ba, 1, 128)
	a = m.M
	b = m.StepsLeft
	if sK == 0 {
		N = au
		goto c
	}
	sL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h7 = sL + 1
	goto fm
fn:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ed
	goto fo
fp:
	sR = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(sR)
	aN = 0
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = aN
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aN)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aN
	B = g + 4
	sS = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+36)))
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+44)))
	h9 = sS & base.B2i32(sT != aN)
	*(*uint8)(unsafe.Add(a, uint32(B)+4)) = uint8(h9)
	if h9 == aN {
		goto aw
	}
	ac = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ee = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	ia = ee + 1
	if ia < 0 {
		ep = ac
		goto P
	}
	sU = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	if ee == sU {
		goto fQ
	}
	ib = ia
fR:
	*(*int32)(unsafe.Add(a, uint32(ac)+20)) = ib
	sX = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	sY = 163
	*(*uint8)(unsafe.Add(a, uint32(sX+ee))) = uint8(sY)
	sZ = *(*int32)(unsafe.Add(a, uint32(ac)+184))
	ef = sZ + 1
	*(*int32)(unsafe.Add(a, uint32(ac)+184)) = ef
	s0 = *(*int32)(unsafe.Add(a, uint32(ac)+180))
	if uint32(ef) <= uint32(s0) {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(ac)+180)) = ef
aw:
	ad = *(*int32)(unsafe.Add(a, uint32(B)+8))
	eg = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	ic = eg + 1
	if ic < 0 {
		ep = ad
		goto P
	}
	s1 = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	if eg == s1 {
		goto fS
	}
	id = ic
fT:
	*(*int32)(unsafe.Add(a, uint32(ad)+20)) = id
	s4 = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	s5 = 2
	*(*uint8)(unsafe.Add(a, uint32(s4+eg))) = uint8(s5)
	s6 = *(*int32)(unsafe.Add(a, uint32(ad)+184))
	eh = s6 + 1
	*(*int32)(unsafe.Add(a, uint32(ad)+184)) = eh
	s7 = *(*int32)(unsafe.Add(a, uint32(ad)+180))
	if uint32(s7) < uint32(eh) {
		goto fU
	}
fV:
	ae = *(*int32)(unsafe.Add(a, uint32(B)+8))
	ei = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ie = ei + 1
	if ie < 0 {
		ep = ae
		goto P
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if ei == s8 {
		goto fW
	}
	ig = ie
fX:
	*(*int32)(unsafe.Add(a, uint32(ae)+20)) = ig
	aO = 0
	tb = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	*(*uint8)(unsafe.Add(a, uint32(tb+ei))) = uint8(aO)
	tc = *(*int32)(unsafe.Add(a, uint32(ae)+184))
	ej = tc + 1
	*(*int32)(unsafe.Add(a, uint32(ae)+184)) = ej
	td = *(*int32)(unsafe.Add(a, uint32(ae)+180))
	if uint32(td) < uint32(ej) {
		goto fY
	}
fZ:
	m.StepsLeft = b - 1
	te = Fn3380(m, B, bR)
	a = m.M
	b = m.StepsLeft
	if te == 0 {
		aR = aO
		goto o
	}
	tf = *(*int32)(unsafe.Add(a, uint32(B)+8))
	tg = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	m.StepsLeft = b - 1
	th = Fn11126(m, tf, tg|2, 232)
	a = m.M
	b = m.StepsLeft
	if th == 0 {
		aR = aO
		goto o
	}
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	if ti == 1 {
		goto f0
	}
f1:
	il = *(*int32)(unsafe.Add(a, uint32(B)+8))
	tA = *(*int32)(unsafe.Add(a, uint32(il)+4))
	m.StepsLeft = b - 1
	av = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		goto f2
	}
	*(*int64)(unsafe.Add(a, uint32(av)+28)) = -1
	*(*int64)(unsafe.Add(a, uint32(av)+20)) = -4294967296
	*(*int64)(unsafe.Add(a, uint32(av)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(av)+4)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(av))) = il
f3:
	bT = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = av
	if bT != 0 {
		goto f4
	}
	s = av
f5:
	if s == 0 {
		aR = aO
		goto o
	}
	tG = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if tG&-3 == 0 {
		goto f6
	}
	eo = *(*int32)(unsafe.Add(a, uint32(s)))
	ir = *(*int32)(unsafe.Add(a, uint32(eo)+184))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = ir
	is = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if is == 0 {
		T = eo
		goto ax
	}
	it = eo
	iu = is
	iv = ir
f7:
	tQ = *(*int32)(unsafe.Add(a, uint32(s)+4))
	iw = 1
	if uint32(iw) < uint32(tQ-iw) {
		T = it
		goto ax
	}
	*(*int64)(unsafe.Add(a, uint32(iu)+16)) = base.I64_extend_i32_u(iv) | 4294967296
	tR = *(*int32)(unsafe.Add(a, uint32(s)))
	T = tR
ax:
	bU = *(*int32)(unsafe.Add(a, uint32(T)+20))
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = bU
	ix = bU + 1
	if ix < 0 {
		goto f8
	}
	tU = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if bU == tU {
		goto f9
	}
	iy = ix
ga:
	*(*int32)(unsafe.Add(a, uint32(T)+20)) = iy
	tX = *(*int32)(unsafe.Add(a, uint32(T)+16))
	tY = 172
	*(*uint8)(unsafe.Add(a, uint32(tX+bU))) = uint8(tY)
	iz = *(*int32)(unsafe.Add(a, uint32(T)+184))
	tZ = *(*int32)(unsafe.Add(a, uint32(T)+180))
	if uint32(tZ) < uint32(iz) {
		goto gb
	}
gc:
	bV = 1
Q:
	aR = bV
o:
	bc = aR
v:
	if bc == 0 {
		ao = aN
		goto f
	}
	goto fq
P:
	t0 = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	t1 = 1
	*(*uint8)(unsafe.Add(a, uint32(t0)+74)) = uint8(t1)
	bc = 0
	goto v
fQ:
	m.StepsLeft = b - 1
	sV = Fn11124(m, ac+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if sV == 0 {
		bc = 0
		goto v
	}
	sW = *(*int32)(unsafe.Add(a, uint32(ac)+20))
	ib = sW + 1
	goto fR
fS:
	m.StepsLeft = b - 1
	s2 = Fn11124(m, ad+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if s2 == 0 {
		bc = 0
		goto v
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	id = s3 + 1
	goto fT
fU:
	*(*int32)(unsafe.Add(a, uint32(ad)+180)) = eh
	goto fV
fW:
	m.StepsLeft = b - 1
	s9 = Fn11124(m, ae+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if s9 == 0 {
		bc = 0
		goto v
	}
	ta = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	ig = ta + 1
	goto fX
fY:
	*(*int32)(unsafe.Add(a, uint32(ae)+180)) = ej
	goto fZ
f0:
	tj = *(*int32)(unsafe.Add(a, uint32(B)+8))
	m.StepsLeft = b - 1
	tk = Fn11126(m, tj, 3, 232)
	a = m.M
	b = m.StepsLeft
	if tk == 0 {
		aR = aO
		goto o
	}
	C = *(*int32)(unsafe.Add(a, uint32(B)+8))
	tl = 164
	bS = *(*int32)(unsafe.Add(a, uint32(C)+20))
	ih = bS + 1
	if ih < 0 {
		goto gd
	}
	to = *(*int32)(unsafe.Add(a, uint32(C)+24))
	if bS == to {
		goto ge
	}
	ii = ih
gf:
	*(*int32)(unsafe.Add(a, uint32(C)+20)) = ii
	tr = 25498272
	ts = int32(*(*uint8)(unsafe.Add(a, _consts[58])))
	if ts&1 != 0 {
		goto gg
	}
gh:
	tu = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*uint8)(unsafe.Add(a, uint32(tu+bS))) = uint8(tl)
	ij = int32(*(*int8)(unsafe.Add(a, _consts[59])))
	if 0 <= ij {
		ik = ij
		goto gi
	}
	tv = *(*int32)(unsafe.Add(a, uint32(C)+16))
	tw = int32(*(*uint16)(unsafe.Add(a, uint32(tv+bS)+1)))
	ik = tw + 2
gi:
	tx = int32(*(*int8)(unsafe.Add(a, _consts[60])))
	ty = *(*int32)(unsafe.Add(a, uint32(C)+184))
	ek = tx + (ty - ik)
	*(*int32)(unsafe.Add(a, uint32(C)+184)) = ek
	tz = *(*int32)(unsafe.Add(a, uint32(C)+180))
	if uint32(tz) < uint32(ek) {
		goto gj
	}
gk:
	el = 1
ay:
	if el == 0 {
		aR = aO
		goto o
	}
	goto f1
gd:
	tm = *(*int32)(unsafe.Add(a, uint32(C)+4))
	tn = 1
	*(*uint8)(unsafe.Add(a, uint32(tm)+74)) = uint8(tn)
	el = 0
	goto ay
ge:
	m.StepsLeft = b - 1
	tp = Fn2959(m, C+12, 1)
	a = m.M
	b = m.StepsLeft
	if tp != 0 {
		tq = *(*int32)(unsafe.Add(a, uint32(C)+20))
		ii = tq + 1
		goto gf
	}
	el = 0
	goto ay
gg:
	tt = *(*int32)(unsafe.Add(a, uint32(C)+300))
	*(*int32)(unsafe.Add(a, uint32(C)+300)) = tt + 1
	goto gh
gj:
	*(*int32)(unsafe.Add(a, uint32(C)+180)) = ek
	goto gk
f2:
	tB = *(*int32)(unsafe.Add(a, uint32(tA)))
	tC = 1
	*(*uint8)(unsafe.Add(a, uint32(tB)+73)) = uint8(tC)
	goto f3
f4:
	aP = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = 0
	if aP != 0 {
		goto gl
	}
gm:
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	tF = *(*int32)(unsafe.Add(a, uint32(B)+12))
	s = tF
	goto f5
gl:
	im = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	if im != aP+44 {
		goto gn
	}
gp:
	tD = *(*int32)(unsafe.Add(a, uint32(aP)))
	tE = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	*(*int32)(unsafe.Add(a, uint32(tD))) = tE
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
	goto gm
gn:
	m.StepsLeft = b - 1
	Fn1062(m, im)
	a = m.M
	b = m.StepsLeft
	goto gp
f6:
	tH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(s)))
	tI = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	m.StepsLeft = b - 1
	y = Fn1061(m, 76)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		goto gq
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = bb + 416
	tL = *(*int32)(unsafe.Add(a, uint32(bb)+416))
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = tL
	*(*int32)(unsafe.Add(a, uint32(bb)+416)) = y
	if uint32(tH-1) < 2 {
		goto gr
	}
	in = 6
gs:
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(in)
	tM = *(*int32)(unsafe.Add(a, uint32(bb)+420))
	*(*int64)(unsafe.Add(a, uint32(y)+36)) = 17179869184
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = -1
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(y)+24)) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(y)+20)) = em
	*(*uint8)(unsafe.Add(a, uint32(y)+16)) = uint8(em)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = tM
	*(*int32)(unsafe.Add(a, uint32(y)+32)) = y + 44
gt:
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = y
	if aQ != 0 {
		goto gu
	}
	en = y
gv:
	if en == 0 {
		goto gw
	}
	ip = *(*int32)(unsafe.Add(a, uint32(s)))
	iq = *(*int32)(unsafe.Add(a, uint32(ip)+184))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = iq
	it = ip
	iu = en
	iv = iq
	goto f7
gq:
	tJ = *(*int32)(unsafe.Add(a, uint32(tI)))
	tK = 1
	*(*uint8)(unsafe.Add(a, uint32(tJ)+73)) = uint8(tK)
	goto gt
gr:
	in = 7
	goto gs
gu:
	io = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	if io != aQ+44 {
		goto gx
	}
gy:
	tN = *(*int32)(unsafe.Add(a, uint32(aQ)))
	tO = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	*(*int32)(unsafe.Add(a, uint32(tN))) = tO
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
	tP = *(*int32)(unsafe.Add(a, uint32(s)+12))
	en = tP
	goto gv
gx:
	m.StepsLeft = b - 1
	Fn1062(m, io)
	a = m.M
	b = m.StepsLeft
	goto gy
gw:
	bV = 0
	goto Q
f8:
	tS = *(*int32)(unsafe.Add(a, uint32(T)+4))
	tT = 1
	*(*uint8)(unsafe.Add(a, uint32(tS)+74)) = uint8(tT)
	bV = 0
	goto Q
f9:
	m.StepsLeft = b - 1
	tV = Fn2959(m, T+12, 1)
	a = m.M
	b = m.StepsLeft
	if tV != 0 {
		tW = *(*int32)(unsafe.Add(a, uint32(T)+20))
		iy = tW + 1
		goto ga
	}
	bV = 0
	goto Q
gb:
	*(*int32)(unsafe.Add(a, uint32(T)+180)) = iz
	goto gc
fr:
	t2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	t3 = 1
	*(*uint8)(unsafe.Add(a, uint32(t2)+74)) = uint8(t3)
	ao = 0
	goto f
fs:
	m.StepsLeft = b - 1
	t5 = Fn11124(m, ba, 1, 128)
	a = m.M
	b = m.StepsLeft
	if t5 != 0 {
		t6 = *(*int32)(unsafe.Add(a, uint32(c)+20))
		iB = t6 + 1
		goto ft
	}
	ao = 0
	goto f
fu:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = er
	goto fv
fw:
	k = 0
	ue = m.G0
	f = ue - 80
	m.G0 = f
	o = g + 4
	uf = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	ug = Fn3368(m, uf, k)
	a = m.M
	b = m.StepsLeft
	if ug == k {
		cJ = k
		goto w
	}
	uh = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	ui = Fn11126(m, uh, 2, 232)
	a = m.M
	b = m.StepsLeft
	if ui == 0 {
		cJ = k
		goto w
	}
	iC = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+76)) = uint8(iC)
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(iC)
	*(*int64)(unsafe.Add(a, uint32(f)+52)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(f)+44)) = -1
	uj = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = uj
	p = f + 40
	uk = m.G0
	es = uk - 16
	m.G0 = es
	ul = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if ul != 0 {
		goto az
	}
	um = int32(*(*uint8)(unsafe.Add(a, uint32(p)+36)))
	if um == 0 {
		goto az
	}
	iD = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if iD != 0 {
		goto gz
	}
gA:
	uq = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ur = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(uq))) = ur
	us = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+36)) = uint8(us)
az:
	iE = 0
	iF = *(*int32)(unsafe.Add(a, uint32(p)))
	m.StepsLeft = b - 1
	ut = Fn2990(m, iF, 154, f+44)
	a = m.M
	b = m.StepsLeft
	if ut == 0 {
		bX = iE
		goto R
	}
	m.StepsLeft = b - 1
	uu = Fn2991(m, iF, es+12)
	a = m.M
	b = m.StepsLeft
	if uu == 0 {
		bX = iE
		goto R
	}
	bd = *(*int32)(unsafe.Add(a, uint32(p)))
	uv = *(*int32)(unsafe.Add(a, uint32(bd)+184))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = uv
	iG = 1
	uw = *(*int32)(unsafe.Add(a, uint32(p)+16))
	if uw != 0 {
		bX = iG
		goto R
	}
	ux = int32(*(*uint8)(unsafe.Add(a, uint32(p)+36)))
	if ux != 0 {
		goto gB
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = bd + 424
	uy = *(*int32)(unsafe.Add(a, uint32(bd)+424))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = uy
	*(*int32)(unsafe.Add(a, uint32(bd)+424)) = f + 60
	uz = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	uA = *(*int32)(unsafe.Add(a, uint32(uz)+80))
	uB = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+36)) = uint8(uB)
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = uA
	bX = iG
R:
	m.G0 = es + 16
	if bX == 0 {
		n = k
		goto a
	}
	af = *(*int32)(unsafe.Add(a, uint32(o)+8))
	et = *(*int32)(unsafe.Add(a, uint32(af)+20))
	iH = et + 1
	if iH < 0 {
		goto gC
	}
	uE = *(*int32)(unsafe.Add(a, uint32(af)+24))
	if et == uE {
		goto gD
	}
	iI = iH
gE:
	*(*int32)(unsafe.Add(a, uint32(af)+20)) = iI
	uH = *(*int32)(unsafe.Add(a, uint32(af)+16))
	uI = 226
	*(*uint8)(unsafe.Add(a, uint32(uH+et))) = uint8(uI)
	uJ = *(*int32)(unsafe.Add(a, uint32(af)+184))
	eu = uJ - 1
	*(*int32)(unsafe.Add(a, uint32(af)+184)) = eu
	uK = *(*int32)(unsafe.Add(a, uint32(af)+180))
	if uint32(uK) < uint32(eu) {
		goto gF
	}
gG:
	ag = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ev = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	iJ = ev + 1
	if iJ < 0 {
		goto gH
	}
	uN = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if ev == uN {
		goto gI
	}
	iK = iJ
gJ:
	*(*int32)(unsafe.Add(a, uint32(ag)+20)) = iK
	uQ = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	uR = 3
	*(*uint8)(unsafe.Add(a, uint32(uQ+ev))) = uint8(uR)
	uS = *(*int32)(unsafe.Add(a, uint32(ag)+184))
	ew = uS + 1
	*(*int32)(unsafe.Add(a, uint32(ag)+184)) = ew
	uT = *(*int32)(unsafe.Add(a, uint32(ag)+180))
	if uint32(uT) < uint32(ew) {
		goto gK
	}
gL:
	al = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(al)+20))
	iL = ex + 1
	if iL < 0 {
		goto gM
	}
	uW = *(*int32)(unsafe.Add(a, uint32(al)+24))
	if ex == uW {
		goto gN
	}
	iM = iL
gO:
	*(*int32)(unsafe.Add(a, uint32(al)+20)) = iM
	uZ = *(*int32)(unsafe.Add(a, uint32(al)+16))
	u0 = 231
	*(*uint8)(unsafe.Add(a, uint32(uZ+ex))) = uint8(u0)
	iN = *(*int32)(unsafe.Add(a, uint32(al)+184))
	u1 = *(*int32)(unsafe.Add(a, uint32(al)+180))
	if uint32(u1) < uint32(iN) {
		goto gP
	}
gQ:
	h = f + 40
	iO = 0
	u2 = m.G0
	be = u2 - 16
	m.G0 = be
	u3 = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if u3 != 0 {
		goto aA
	}
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+36)))
	if u4 == 0 {
		goto aA
	}
	iP = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if iP != 0 {
		goto gR
	}
gS:
	u8 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	u9 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(u8))) = u9
	va = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(va)
aA:
	vb = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	vc = Fn2990(m, vb, 153, f+48)
	a = m.M
	b = m.StepsLeft
	if vc == 0 {
		b4 = iO
		goto S
	}
	ey = *(*int32)(unsafe.Add(a, uint32(h)))
	bZ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if bZ != -1 {
		goto gT
	}
	iW = ey
gU:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = -1
	vg = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(iW)+184)) = vg
	iX = 1
	vh = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if vh != 0 {
		b4 = iX
		goto S
	}
	vi = int32(*(*uint8)(unsafe.Add(a, uint32(h)+36)))
	if vi != 0 {
		goto gV
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = b3 + 424
	vj = *(*int32)(unsafe.Add(a, uint32(b3)+424))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = vj
	*(*int32)(unsafe.Add(a, uint32(b3)+424)) = f + 60
	vk = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	vl = *(*int32)(unsafe.Add(a, uint32(vk)+80))
	vm = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(vm)
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = vl
	b4 = iX
S:
	m.G0 = be + 16
	if b4 == 0 {
		n = k
		goto a
	}
	vn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	m.StepsLeft = b - 1
	vo = Fn11126(m, vn, 2, 232)
	a = m.M
	b = m.StepsLeft
	if vo == 0 {
		n = k
		goto a
	}
	D = *(*int32)(unsafe.Add(a, uint32(o)+8))
	vp = 226
	b5 = *(*int32)(unsafe.Add(a, uint32(D)+20))
	iY = b5 + 1
	if iY < 0 {
		goto gW
	}
	vs = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if b5 == vs {
		goto gX
	}
	iZ = iY
gY:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = iZ
	vv = 25498768
	vw = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if vw&1 != 0 {
		goto gZ
	}
g0:
	vy = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*uint8)(unsafe.Add(a, uint32(vy+b5))) = uint8(vp)
	i0 = int32(*(*int8)(unsafe.Add(a, _consts[62])))
	if 0 <= i0 {
		i1 = i0
		goto g1
	}
	vz = *(*int32)(unsafe.Add(a, uint32(D)+16))
	vA = int32(*(*uint16)(unsafe.Add(a, uint32(vz+b5)+1)))
	i1 = vA + 2
g1:
	vB = int32(*(*int8)(unsafe.Add(a, _consts[63])))
	vC = *(*int32)(unsafe.Add(a, uint32(D)+184))
	eA = vB + (vC - i1)
	*(*int32)(unsafe.Add(a, uint32(D)+184)) = eA
	vD = *(*int32)(unsafe.Add(a, uint32(D)+180))
	if uint32(vD) < uint32(eA) {
		goto g2
	}
g3:
	eB = 1
aB:
	if eB == 0 {
		n = k
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(o)+8))
	vE = 231
	b6 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	i2 = b6 + 1
	if i2 < 0 {
		goto g4
	}
	vH = *(*int32)(unsafe.Add(a, uint32(E)+24))
	if b6 == vH {
		goto g5
	}
	i3 = i2
g6:
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = i3
	vK = 25498808
	vL = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if vL&1 != 0 {
		goto g7
	}
g8:
	vN = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*uint8)(unsafe.Add(a, uint32(vN+b6))) = uint8(vE)
	i4 = int32(*(*int8)(unsafe.Add(a, _consts[56])))
	if 0 <= i4 {
		i5 = i4
		goto g9
	}
	vO = *(*int32)(unsafe.Add(a, uint32(E)+16))
	vP = int32(*(*uint16)(unsafe.Add(a, uint32(vO+b6)+1)))
	i5 = vP + 2
g9:
	vQ = int32(*(*int8)(unsafe.Add(a, _consts[57])))
	vR = *(*int32)(unsafe.Add(a, uint32(E)+184))
	eC = vQ + (vR - i5)
	*(*int32)(unsafe.Add(a, uint32(E)+184)) = eC
	vS = *(*int32)(unsafe.Add(a, uint32(E)+180))
	if uint32(vS) < uint32(eC) {
		goto ha
	}
hb:
	eD = 1
aC:
	if eD == 0 {
		n = k
		goto a
	}
	F = *(*int32)(unsafe.Add(a, uint32(o)+8))
	vT = 3
	b7 = *(*int32)(unsafe.Add(a, uint32(F)+20))
	i6 = b7 + 1
	if i6 < 0 {
		goto hc
	}
	vW = *(*int32)(unsafe.Add(a, uint32(F)+24))
	if b7 == vW {
		goto hd
	}
	i7 = i6
he:
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = i7
	vZ = 25496984
	v0 = int32(*(*uint8)(unsafe.Add(a, _consts[64])))
	if v0&1 != 0 {
		goto hf
	}
hg:
	v2 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*uint8)(unsafe.Add(a, uint32(v2+b7))) = uint8(vT)
	i8 = int32(*(*int8)(unsafe.Add(a, _consts[65])))
	if 0 <= i8 {
		i9 = i8
		goto hh
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(F)+16))
	v4 = int32(*(*uint16)(unsafe.Add(a, uint32(v3+b7)+1)))
	i9 = v4 + 2
hh:
	v5 = int32(*(*int8)(unsafe.Add(a, _consts[66])))
	v6 = *(*int32)(unsafe.Add(a, uint32(F)+184))
	eE = v5 + (v6 - i9)
	*(*int32)(unsafe.Add(a, uint32(F)+184)) = eE
	v7 = *(*int32)(unsafe.Add(a, uint32(F)+180))
	if uint32(v7) < uint32(eE) {
		goto hi
	}
hj:
	eF = 1
aD:
	if eF == 0 {
		n = k
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(o)+8))
	v8 = 231
	b8 = *(*int32)(unsafe.Add(a, uint32(G)+20))
	ja = b8 + 1
	if ja < 0 {
		goto hk
	}
	wb = *(*int32)(unsafe.Add(a, uint32(G)+24))
	if b8 == wb {
		goto hl
	}
	jb = ja
hm:
	*(*int32)(unsafe.Add(a, uint32(G)+20)) = jb
	we = 25498808
	wf = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if wf&1 != 0 {
		goto hn
	}
ho:
	wh = *(*int32)(unsafe.Add(a, uint32(G)+16))
	*(*uint8)(unsafe.Add(a, uint32(wh+b8))) = uint8(v8)
	jc = int32(*(*int8)(unsafe.Add(a, _consts[56])))
	if 0 <= jc {
		jd = jc
		goto hp
	}
	wi = *(*int32)(unsafe.Add(a, uint32(G)+16))
	wj = int32(*(*uint16)(unsafe.Add(a, uint32(wi+b8)+1)))
	jd = wj + 2
hp:
	wk = int32(*(*int8)(unsafe.Add(a, _consts[57])))
	wl = *(*int32)(unsafe.Add(a, uint32(G)+184))
	eG = wk + (wl - jd)
	*(*int32)(unsafe.Add(a, uint32(G)+184)) = eG
	wm = *(*int32)(unsafe.Add(a, uint32(G)+180))
	if uint32(wm) < uint32(eG) {
		goto hq
	}
hr:
	eH = 1
aE:
	if eH == 0 {
		n = k
		goto a
	}
	wn = m.G0
	aw = wn - 16
	m.G0 = aw
	wo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if wo != 0 {
		goto aF
	}
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+36)))
	if wp == 0 {
		goto aF
	}
	je = *(*int32)(unsafe.Add(a, uint32(h)+32))
	if je != 0 {
		goto hs
	}
ht:
	wt = *(*int32)(unsafe.Add(a, uint32(h)+20))
	wu = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(wt))) = wu
	wv = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+36)) = uint8(wv)
aF:
	ca = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ca == -1 {
		goto aG
	}
	jf = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = -1
	m.StepsLeft = b - 1
	ww = Fn2991(m, jf, aw+8)
	a = m.M
	b = m.StepsLeft
	if ww == 0 {
		goto hu
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	jg = cb - ca
	jh = 0
	if base.B2i32(jg < cb)^base.B2i32(jh < ca) == jh {
		goto hv
	}
x:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
w:
	m.G0 = f + 80
	if cJ == 0 {
		ao = aS
		goto f
	}
	goto fx
a:
	yK = int32(*(*uint8)(unsafe.Add(a, uint32(f)+76)))
	if yK == 0 {
		cJ = n
		goto w
	}
	ki = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if ki != 0 {
		goto hw
	}
hx:
	yO = *(*int32)(unsafe.Add(a, uint32(f)+60))
	yP = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(yO))) = yP
	cJ = n
	goto w
gz:
	bW = *(*int32)(unsafe.Add(a, uint32(p)+28))
	un = *(*int32)(unsafe.Add(a, uint32(bW)+140))
	uo = *(*int32)(unsafe.Add(a, uint32(bW)+144))
	*(*int32)(unsafe.Add(a, uint32(un+uo<<2))) = iD
	up = *(*int32)(unsafe.Add(a, uint32(bW)+144))
	*(*int32)(unsafe.Add(a, uint32(bW)+144)) = up + 1
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = 0
	goto gA
gB:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
gC:
	uC = *(*int32)(unsafe.Add(a, uint32(af)+4))
	uD = 1
	*(*uint8)(unsafe.Add(a, uint32(uC)+74)) = uint8(uD)
	n = k
	goto a
gD:
	m.StepsLeft = b - 1
	uF = Fn11124(m, af+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if uF == 0 {
		n = k
		goto a
	}
	uG = *(*int32)(unsafe.Add(a, uint32(af)+20))
	iI = uG + 1
	goto gE
gF:
	*(*int32)(unsafe.Add(a, uint32(af)+180)) = eu
	goto gG
gH:
	uL = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	uM = 1
	*(*uint8)(unsafe.Add(a, uint32(uL)+74)) = uint8(uM)
	n = k
	goto a
gI:
	m.StepsLeft = b - 1
	uO = Fn11124(m, ag+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if uO == 0 {
		n = k
		goto a
	}
	uP = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	iK = uP + 1
	goto gJ
gK:
	*(*int32)(unsafe.Add(a, uint32(ag)+180)) = ew
	goto gL
gM:
	uU = *(*int32)(unsafe.Add(a, uint32(al)+4))
	uV = 1
	*(*uint8)(unsafe.Add(a, uint32(uU)+74)) = uint8(uV)
	n = k
	goto a
gN:
	m.StepsLeft = b - 1
	uX = Fn11124(m, al+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if uX == 0 {
		n = k
		goto a
	}
	uY = *(*int32)(unsafe.Add(a, uint32(al)+20))
	iM = uY + 1
	goto gO
gP:
	*(*int32)(unsafe.Add(a, uint32(al)+180)) = iN
	goto gQ
gR:
	bY = *(*int32)(unsafe.Add(a, uint32(h)+28))
	u5 = *(*int32)(unsafe.Add(a, uint32(bY)+140))
	u6 = *(*int32)(unsafe.Add(a, uint32(bY)+144))
	*(*int32)(unsafe.Add(a, uint32(u5+u6<<2))) = iP
	u7 = *(*int32)(unsafe.Add(a, uint32(bY)+144))
	*(*int32)(unsafe.Add(a, uint32(bY)+144)) = u7 + 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	goto gS
gV:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
hy:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
gT:
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = -1
	m.StepsLeft = b - 1
	vd = Fn2991(m, ey, be+12)
	a = m.M
	b = m.StepsLeft
	if vd == 0 {
		b4 = iO
		goto S
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(be)+12))
	iQ = b0 - bZ
	iR = 0
	if base.B2i32(iQ < b0)^base.B2i32(iR < bZ) == iR {
		goto hz
	}
hA:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
hB:
	vf = *(*int32)(unsafe.Add(a, uint32(h)))
	iW = vf
	goto gU
hz:
	ve = *(*int32)(unsafe.Add(a, uint32(ey)+16))
	b1 = bZ
	iS = iQ
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = b1 + (ve + 1)
	ez = *(*int32)(unsafe.Add(a, uint32(iT)))
	*(*int32)(unsafe.Add(a, uint32(iT))) = iS
	if ez == 0 {
		goto hB
	}
	b2 = b1 + ez
	if base.B2i32(ez < 0) != base.B2i32(b2 < b1) {
		goto hy
	}
	iU = b0 - b2
	iV = 0
	if base.B2i32(iU < b0)^base.B2i32(iV < b2) == iV {
		b1 = b2
		iS = iU
		goto hC
	}
	goto hA
gW:
	vq = *(*int32)(unsafe.Add(a, uint32(D)+4))
	vr = 1
	*(*uint8)(unsafe.Add(a, uint32(vq)+74)) = uint8(vr)
	eB = 0
	goto aB
gX:
	m.StepsLeft = b - 1
	vt = Fn2959(m, D+12, 1)
	a = m.M
	b = m.StepsLeft
	if vt != 0 {
		vu = *(*int32)(unsafe.Add(a, uint32(D)+20))
		iZ = vu + 1
		goto gY
	}
	eB = 0
	goto aB
gZ:
	vx = *(*int32)(unsafe.Add(a, uint32(D)+300))
	*(*int32)(unsafe.Add(a, uint32(D)+300)) = vx + 1
	goto g0
g2:
	*(*int32)(unsafe.Add(a, uint32(D)+180)) = eA
	goto g3
g4:
	vF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	vG = 1
	*(*uint8)(unsafe.Add(a, uint32(vF)+74)) = uint8(vG)
	eD = 0
	goto aC
g5:
	m.StepsLeft = b - 1
	vI = Fn2959(m, E+12, 1)
	a = m.M
	b = m.StepsLeft
	if vI != 0 {
		vJ = *(*int32)(unsafe.Add(a, uint32(E)+20))
		i3 = vJ + 1
		goto g6
	}
	eD = 0
	goto aC
g7:
	vM = *(*int32)(unsafe.Add(a, uint32(E)+300))
	*(*int32)(unsafe.Add(a, uint32(E)+300)) = vM + 1
	goto g8
ha:
	*(*int32)(unsafe.Add(a, uint32(E)+180)) = eC
	goto hb
hc:
	vU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	vV = 1
	*(*uint8)(unsafe.Add(a, uint32(vU)+74)) = uint8(vV)
	eF = 0
	goto aD
hd:
	m.StepsLeft = b - 1
	vX = Fn2959(m, F+12, 1)
	a = m.M
	b = m.StepsLeft
	if vX != 0 {
		vY = *(*int32)(unsafe.Add(a, uint32(F)+20))
		i7 = vY + 1
		goto he
	}
	eF = 0
	goto aD
hf:
	v1 = *(*int32)(unsafe.Add(a, uint32(F)+300))
	*(*int32)(unsafe.Add(a, uint32(F)+300)) = v1 + 1
	goto hg
hi:
	*(*int32)(unsafe.Add(a, uint32(F)+180)) = eE
	goto hj
hk:
	v9 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	wa = 1
	*(*uint8)(unsafe.Add(a, uint32(v9)+74)) = uint8(wa)
	eH = 0
	goto aE
hl:
	m.StepsLeft = b - 1
	wc = Fn2959(m, G+12, 1)
	a = m.M
	b = m.StepsLeft
	if wc != 0 {
		wd = *(*int32)(unsafe.Add(a, uint32(G)+20))
		jb = wd + 1
		goto hm
	}
	eH = 0
	goto aE
hn:
	wg = *(*int32)(unsafe.Add(a, uint32(G)+300))
	*(*int32)(unsafe.Add(a, uint32(G)+300)) = wg + 1
	goto ho
hq:
	*(*int32)(unsafe.Add(a, uint32(G)+180)) = eG
	goto hr
hD:
	if ci == 0 {
		n = k
		goto a
	}
	wz = *(*int32)(unsafe.Add(a, uint32(o)+12))
	m.StepsLeft = b - 1
	wA = Fn3370(m, wz)
	a = m.M
	b = m.StepsLeft
	if wA == 0 {
		n = k
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(o)+8))
	wB = 231
	cj = *(*int32)(unsafe.Add(a, uint32(H)+20))
	jt = cj + 1
	if jt < 0 {
		goto hE
	}
	wE = *(*int32)(unsafe.Add(a, uint32(H)+24))
	if cj == wE {
		goto hF
	}
	ju = jt
hG:
	*(*int32)(unsafe.Add(a, uint32(H)+20)) = ju
	wH = 25498808
	wI = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if wI&1 != 0 {
		goto hH
	}
hI:
	wK = *(*int32)(unsafe.Add(a, uint32(H)+16))
	*(*uint8)(unsafe.Add(a, uint32(wK+cj))) = uint8(wB)
	jv = int32(*(*int8)(unsafe.Add(a, _consts[56])))
	if 0 <= jv {
		jw = jv
		goto hJ
	}
	wL = *(*int32)(unsafe.Add(a, uint32(H)+16))
	wM = int32(*(*uint16)(unsafe.Add(a, uint32(wL+cj)+1)))
	jw = wM + 2
hJ:
	wN = int32(*(*int8)(unsafe.Add(a, _consts[57])))
	wO = *(*int32)(unsafe.Add(a, uint32(H)+184))
	eL = wN + (wO - jw)
	*(*int32)(unsafe.Add(a, uint32(H)+184)) = eL
	wP = *(*int32)(unsafe.Add(a, uint32(H)+180))
	if uint32(wP) < uint32(eL) {
		goto hK
	}
hL:
	eM = 1
aH:
	if eM == 0 {
		n = k
		goto a
	}
	jx = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(jx)
	*(*uint8)(unsafe.Add(a, uint32(f)+20)) = uint8(jx)
	*(*int64)(unsafe.Add(a, uint32(f)+12)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = -1
	wQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = wQ
	wR = m.G0
	eN = wR - 16
	m.G0 = eN
	wS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if wS != 0 {
		goto aI
	}
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if wT == 0 {
		goto aI
	}
	jy = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if jy != 0 {
		goto hM
	}
hN:
	wX = *(*int32)(unsafe.Add(a, uint32(f)+20))
	wY = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(wX))) = wY
	wZ = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(wZ)
aI:
	jz = 0
	jA = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	w0 = Fn2990(m, jA, 154, f+4)
	a = m.M
	b = m.StepsLeft
	if w0 == 0 {
		cl = jz
		goto T
	}
	m.StepsLeft = b - 1
	w1 = Fn2991(m, jA, eN+12)
	a = m.M
	b = m.StepsLeft
	if w1 == 0 {
		cl = jz
		goto T
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)))
	w2 = *(*int32)(unsafe.Add(a, uint32(bf)+184))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = w2
	jB = 1
	w3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if w3 != 0 {
		cl = jB
		goto T
	}
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if w4 != 0 {
		goto hO
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bf + 424
	w5 = *(*int32)(unsafe.Add(a, uint32(bf)+424))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = w5
	*(*int32)(unsafe.Add(a, uint32(bf)+424)) = f + 20
	w6 = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	w7 = *(*int32)(unsafe.Add(a, uint32(w6)+80))
	w8 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(w8)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = w7
	cl = jB
T:
	m.G0 = eN + 16
	if cl == 0 {
		ay = k
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(o)+8))
	w9 = 231
	cm = *(*int32)(unsafe.Add(a, uint32(I)+20))
	jC = cm + 1
	if jC < 0 {
		goto hP
	}
	xc = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if cm == xc {
		goto hQ
	}
	jD = jC
hR:
	*(*int32)(unsafe.Add(a, uint32(I)+20)) = jD
	xf = 25498808
	xg = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if xg&1 != 0 {
		goto hS
	}
hT:
	xi = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*uint8)(unsafe.Add(a, uint32(xi+cm))) = uint8(w9)
	jE = int32(*(*int8)(unsafe.Add(a, _consts[56])))
	if 0 <= jE {
		jF = jE
		goto hU
	}
	xj = *(*int32)(unsafe.Add(a, uint32(I)+16))
	xk = int32(*(*uint16)(unsafe.Add(a, uint32(xj+cm)+1)))
	jF = xk + 2
hU:
	xl = int32(*(*int8)(unsafe.Add(a, _consts[57])))
	xm = *(*int32)(unsafe.Add(a, uint32(I)+184))
	eO = xl + (xm - jF)
	*(*int32)(unsafe.Add(a, uint32(I)+184)) = eO
	xn = *(*int32)(unsafe.Add(a, uint32(I)+180))
	if uint32(xn) < uint32(eO) {
		goto hV
	}
hW:
	eP = 1
aJ:
	if eP == 0 {
		ay = k
		goto k
	}
	J = *(*int32)(unsafe.Add(a, uint32(o)+8))
	xo = 167
	cn = *(*int32)(unsafe.Add(a, uint32(J)+20))
	jG = cn + 1
	if jG < 0 {
		goto hX
	}
	xr = *(*int32)(unsafe.Add(a, uint32(J)+24))
	if cn == xr {
		goto hY
	}
	jH = jG
hZ:
	*(*int32)(unsafe.Add(a, uint32(J)+20)) = jH
	xu = 25498296
	xv = int32(*(*uint8)(unsafe.Add(a, _consts[67])))
	if xv&1 != 0 {
		goto h0
	}
h1:
	xx = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*uint8)(unsafe.Add(a, uint32(xx+cn))) = uint8(xo)
	jI = int32(*(*int8)(unsafe.Add(a, _consts[68])))
	if 0 <= jI {
		jJ = jI
		goto h2
	}
	xy = *(*int32)(unsafe.Add(a, uint32(J)+16))
	xz = int32(*(*uint16)(unsafe.Add(a, uint32(xy+cn)+1)))
	jJ = xz + 2
h2:
	xA = int32(*(*int8)(unsafe.Add(a, _consts[69])))
	xB = *(*int32)(unsafe.Add(a, uint32(J)+184))
	eQ = xA + (xB - jJ)
	*(*int32)(unsafe.Add(a, uint32(J)+184)) = eQ
	xC = *(*int32)(unsafe.Add(a, uint32(J)+180))
	if uint32(xC) < uint32(eQ) {
		goto h3
	}
h4:
	eR = 1
aK:
	if eR == 0 {
		ay = k
		goto k
	}
	jK = 0
	xD = m.G0
	bg = xD - 16
	m.G0 = bg
	xE = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if xE != 0 {
		goto aL
	}
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if xF == 0 {
		goto aL
	}
	jL = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if jL != 0 {
		goto h5
	}
h6:
	xJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	xK = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(xJ))) = xK
	xL = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(xL)
aL:
	xM = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	xN = Fn2990(m, xM, 153, f+8)
	a = m.M
	b = m.StepsLeft
	if xN == 0 {
		cu = jK
		goto U
	}
	eS = *(*int32)(unsafe.Add(a, uint32(f)))
	cp = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cp != -1 {
		goto h7
	}
	jS = eS
h8:
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = -1
	xR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(jS)+184)) = xR
	jT = 1
	xS = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if xS != 0 {
		cu = jT
		goto U
	}
	xT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if xT != 0 {
		goto h9
	}
	ct = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ct + 424
	xU = *(*int32)(unsafe.Add(a, uint32(ct)+424))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = xU
	*(*int32)(unsafe.Add(a, uint32(ct)+424)) = f + 20
	xV = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	xW = *(*int32)(unsafe.Add(a, uint32(xV)+80))
	xX = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(xX)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = xW
	cu = jT
U:
	m.G0 = bg + 16
	if cu == 0 {
		ay = k
		goto k
	}
	K = *(*int32)(unsafe.Add(a, uint32(o)+8))
	xY = 231
	cv = *(*int32)(unsafe.Add(a, uint32(K)+20))
	jU = cv + 1
	if jU < 0 {
		goto ia
	}
	x1 = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if cv == x1 {
		goto ib
	}
	jV = jU
ic:
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = jV
	x4 = 25498808
	x5 = int32(*(*uint8)(unsafe.Add(a, _consts[55])))
	if x5&1 != 0 {
		goto id
	}
ie:
	x7 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*uint8)(unsafe.Add(a, uint32(x7+cv))) = uint8(xY)
	jW = int32(*(*int8)(unsafe.Add(a, _consts[56])))
	if 0 <= jW {
		jX = jW
		goto ig
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(K)+16))
	x9 = int32(*(*uint16)(unsafe.Add(a, uint32(x8+cv)+1)))
	jX = x9 + 2
ig:
	ya = int32(*(*int8)(unsafe.Add(a, _consts[57])))
	yb = *(*int32)(unsafe.Add(a, uint32(K)+184))
	eU = ya + (yb - jX)
	*(*int32)(unsafe.Add(a, uint32(K)+184)) = eU
	yc = *(*int32)(unsafe.Add(a, uint32(K)+180))
	if uint32(yc) < uint32(eU) {
		goto ih
	}
ii:
	eV = 1
aM:
	if eV == 0 {
		ay = k
		goto k
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+8))
	yd = 226
	cw = *(*int32)(unsafe.Add(a, uint32(L)+20))
	jY = cw + 1
	if jY < 0 {
		goto ij
	}
	yg = *(*int32)(unsafe.Add(a, uint32(L)+24))
	if cw == yg {
		goto ik
	}
	jZ = jY
il:
	*(*int32)(unsafe.Add(a, uint32(L)+20)) = jZ
	yj = 25498768
	yk = int32(*(*uint8)(unsafe.Add(a, _consts[61])))
	if yk&1 != 0 {
		goto im
	}
in:
	ym = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*uint8)(unsafe.Add(a, uint32(ym+cw))) = uint8(yd)
	j0 = int32(*(*int8)(unsafe.Add(a, _consts[62])))
	if 0 <= j0 {
		j1 = j0
		goto io
	}
	yn = *(*int32)(unsafe.Add(a, uint32(L)+16))
	yo = int32(*(*uint16)(unsafe.Add(a, uint32(yn+cw)+1)))
	j1 = yo + 2
io:
	yp = int32(*(*int8)(unsafe.Add(a, _consts[63])))
	yq = *(*int32)(unsafe.Add(a, uint32(L)+184))
	eW = yp + (yq - j1)
	*(*int32)(unsafe.Add(a, uint32(L)+184)) = eW
	yr = *(*int32)(unsafe.Add(a, uint32(L)+180))
	if uint32(yr) < uint32(eW) {
		goto ip
	}
iq:
	eX = 1
aN:
	if eX == 0 {
		ay = k
		goto k
	}
	ys = m.G0
	ax = ys - 16
	m.G0 = ax
	yt = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if yt != 0 {
		goto aO
	}
	yu = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if yu == 0 {
		goto aO
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if j2 != 0 {
		goto ir
	}
is:
	yy = *(*int32)(unsafe.Add(a, uint32(f)+20))
	yz = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(yy))) = yz
	yA = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+36)) = uint8(yA)
aO:
	cy = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if cy == -1 {
		goto aP
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(ax)+8)) = -1
	m.StepsLeft = b - 1
	yB = Fn2991(m, j3, ax+8)
	a = m.M
	b = m.StepsLeft
	if yB == 0 {
		goto it
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	j4 = cz - cy
	j5 = 0
	if base.B2i32(j4 < cz)^base.B2i32(j5 < cy) == j5 {
		goto iu
	}
y:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
hs:
	b9 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	wq = *(*int32)(unsafe.Add(a, uint32(b9)+140))
	wr = *(*int32)(unsafe.Add(a, uint32(b9)+144))
	*(*int32)(unsafe.Add(a, uint32(wq+wr<<2))) = je
	ws = *(*int32)(unsafe.Add(a, uint32(b9)+144))
	*(*int32)(unsafe.Add(a, uint32(b9)+144)) = ws + 1
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = 0
	goto ht
z:
	m.G0 = aw + 16
	goto hD
aG:
	ce = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if ce == -1 {
		goto iv
	}
	jm = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = -1
	m.StepsLeft = b - 1
	eJ = Fn2991(m, jm, aw+12)
	a = m.M
	b = m.StepsLeft
	if eJ == 0 {
		ci = eJ
		goto z
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	jn = cf - ce
	jo = 0
	if base.B2i32(jn < cf)^base.B2i32(jo < ce) == jo {
		goto iw
	}
ix:
	goto x
hu:
	ci = 0
	goto z
hv:
	wx = *(*int32)(unsafe.Add(a, uint32(jf)+16))
	cc = ca
	ji = jg
iy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = cc + (wx + 1)
	eI = *(*int32)(unsafe.Add(a, uint32(jj)))
	*(*int32)(unsafe.Add(a, uint32(jj))) = ji
	if eI == 0 {
		goto aG
	}
	cd = cc + eI
	if base.B2i32(eI < 0) != base.B2i32(cd < cc) {
		goto x
	}
	jk = cb - cd
	jl = 0
	if base.B2i32(jk < cb)^base.B2i32(jl < cd) == jl {
		cc = cd
		ji = jk
		goto iy
	}
	goto x
iv:
	ci = 1
	goto z
iw:
	wy = *(*int32)(unsafe.Add(a, uint32(jm)+16))
	cg = ce
	jp = jn
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jq = cg + (wy + 1)
	eK = *(*int32)(unsafe.Add(a, uint32(jq)))
	*(*int32)(unsafe.Add(a, uint32(jq))) = jp
	if eK == 0 {
		ci = eJ
		goto z
	}
	ch = cg + eK
	if base.B2i32(eK < 0) != base.B2i32(ch < cg) {
		goto x
	}
	jr = cf - ch
	js = 0
	if base.B2i32(jr < cf)^base.B2i32(js < ch) == js {
		cg = ch
		jp = jr
		goto iz
	}
	goto ix
hE:
	wC = *(*int32)(unsafe.Add(a, uint32(H)+4))
	wD = 1
	*(*uint8)(unsafe.Add(a, uint32(wC)+74)) = uint8(wD)
	eM = 0
	goto aH
hF:
	m.StepsLeft = b - 1
	wF = Fn2959(m, H+12, 1)
	a = m.M
	b = m.StepsLeft
	if wF != 0 {
		wG = *(*int32)(unsafe.Add(a, uint32(H)+20))
		ju = wG + 1
		goto hG
	}
	eM = 0
	goto aH
hH:
	wJ = *(*int32)(unsafe.Add(a, uint32(H)+300))
	*(*int32)(unsafe.Add(a, uint32(H)+300)) = wJ + 1
	goto hI
hK:
	*(*int32)(unsafe.Add(a, uint32(H)+180)) = eL
	goto hL
k:
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+36)))
	if yE == 0 {
		n = ay
		goto a
	}
	kh = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if kh != 0 {
		goto iA
	}
iB:
	yI = *(*int32)(unsafe.Add(a, uint32(f)+20))
	yJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	*(*int32)(unsafe.Add(a, uint32(yI))) = yJ
	n = ay
	goto a
hM:
	ck = *(*int32)(unsafe.Add(a, uint32(f)+28))
	wU = *(*int32)(unsafe.Add(a, uint32(ck)+140))
	wV = *(*int32)(unsafe.Add(a, uint32(ck)+144))
	*(*int32)(unsafe.Add(a, uint32(wU+wV<<2))) = jy
	wW = *(*int32)(unsafe.Add(a, uint32(ck)+144))
	*(*int32)(unsafe.Add(a, uint32(ck)+144)) = wW + 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	goto hN
hO:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
hP:
	xa = *(*int32)(unsafe.Add(a, uint32(I)+4))
	xb = 1
	*(*uint8)(unsafe.Add(a, uint32(xa)+74)) = uint8(xb)
	eP = 0
	goto aJ
hQ:
	m.StepsLeft = b - 1
	xd = Fn2959(m, I+12, 1)
	a = m.M
	b = m.StepsLeft
	if xd != 0 {
		xe = *(*int32)(unsafe.Add(a, uint32(I)+20))
		jD = xe + 1
		goto hR
	}
	eP = 0
	goto aJ
hS:
	xh = *(*int32)(unsafe.Add(a, uint32(I)+300))
	*(*int32)(unsafe.Add(a, uint32(I)+300)) = xh + 1
	goto hT
hV:
	*(*int32)(unsafe.Add(a, uint32(I)+180)) = eO
	goto hW
hX:
	xp = *(*int32)(unsafe.Add(a, uint32(J)+4))
	xq = 1
	*(*uint8)(unsafe.Add(a, uint32(xp)+74)) = uint8(xq)
	eR = 0
	goto aK
hY:
	m.StepsLeft = b - 1
	xs = Fn2959(m, J+12, 1)
	a = m.M
	b = m.StepsLeft
	if xs != 0 {
		xt = *(*int32)(unsafe.Add(a, uint32(J)+20))
		jH = xt + 1
		goto hZ
	}
	eR = 0
	goto aK
h0:
	xw = *(*int32)(unsafe.Add(a, uint32(J)+300))
	*(*int32)(unsafe.Add(a, uint32(J)+300)) = xw + 1
	goto h1
h3:
	*(*int32)(unsafe.Add(a, uint32(J)+180)) = eQ
	goto h4
h5:
	co = *(*int32)(unsafe.Add(a, uint32(f)+28))
	xG = *(*int32)(unsafe.Add(a, uint32(co)+140))
	xH = *(*int32)(unsafe.Add(a, uint32(co)+144))
	*(*int32)(unsafe.Add(a, uint32(xG+xH<<2))) = jL
	xI = *(*int32)(unsafe.Add(a, uint32(co)+144))
	*(*int32)(unsafe.Add(a, uint32(co)+144)) = xI + 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	goto h6
h9:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
iC:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h7:
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = -1
	m.StepsLeft = b - 1
	xO = Fn2991(m, eS, bg+12)
	a = m.M
	b = m.StepsLeft
	if xO == 0 {
		cu = jK
		goto U
	}
	cq = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	jM = cq - cp
	jN = 0
	if base.B2i32(jM < cq)^base.B2i32(jN < cp) == jN {
		goto iD
	}
iE:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
iF:
	xQ = *(*int32)(unsafe.Add(a, uint32(f)))
	jS = xQ
	goto h8
iD:
	xP = *(*int32)(unsafe.Add(a, uint32(eS)+16))
	cr = cp
	jO = jM
iG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jP = cr + (xP + 1)
	eT = *(*int32)(unsafe.Add(a, uint32(jP)))
	*(*int32)(unsafe.Add(a, uint32(jP))) = jO
	if eT == 0 {
		goto iF
	}
	cs = cr + eT
	if base.B2i32(eT < 0) != base.B2i32(cs < cr) {
		goto iC
	}
	jQ = cq - cs
	jR = 0
	if base.B2i32(jQ < cq)^base.B2i32(jR < cs) == jR {
		cr = cs
		jO = jQ
		goto iG
	}
	goto iE
ia:
	xZ = *(*int32)(unsafe.Add(a, uint32(K)+4))
	x0 = 1
	*(*uint8)(unsafe.Add(a, uint32(xZ)+74)) = uint8(x0)
	eV = 0
	goto aM
ib:
	m.StepsLeft = b - 1
	x2 = Fn2959(m, K+12, 1)
	a = m.M
	b = m.StepsLeft
	if x2 != 0 {
		x3 = *(*int32)(unsafe.Add(a, uint32(K)+20))
		jV = x3 + 1
		goto ic
	}
	eV = 0
	goto aM
id:
	x6 = *(*int32)(unsafe.Add(a, uint32(K)+300))
	*(*int32)(unsafe.Add(a, uint32(K)+300)) = x6 + 1
	goto ie
ih:
	*(*int32)(unsafe.Add(a, uint32(K)+180)) = eU
	goto ii
ij:
	ye = *(*int32)(unsafe.Add(a, uint32(L)+4))
	yf = 1
	*(*uint8)(unsafe.Add(a, uint32(ye)+74)) = uint8(yf)
	eX = 0
	goto aN
ik:
	m.StepsLeft = b - 1
	yh = Fn2959(m, L+12, 1)
	a = m.M
	b = m.StepsLeft
	if yh != 0 {
		yi = *(*int32)(unsafe.Add(a, uint32(L)+20))
		jZ = yi + 1
		goto il
	}
	eX = 0
	goto aN
im:
	yl = *(*int32)(unsafe.Add(a, uint32(L)+300))
	*(*int32)(unsafe.Add(a, uint32(L)+300)) = yl + 1
	goto in
ip:
	*(*int32)(unsafe.Add(a, uint32(L)+180)) = eW
	goto iq
iH:
	ay = cG
	goto k
ir:
	cx = *(*int32)(unsafe.Add(a, uint32(f)+28))
	yv = *(*int32)(unsafe.Add(a, uint32(cx)+140))
	yw = *(*int32)(unsafe.Add(a, uint32(cx)+144))
	*(*int32)(unsafe.Add(a, uint32(yv+yw<<2))) = j2
	yx = *(*int32)(unsafe.Add(a, uint32(cx)+144))
	*(*int32)(unsafe.Add(a, uint32(cx)+144)) = yx + 1
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	goto is
A:
	m.G0 = ax + 16
	goto iH
aP:
	cC = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cC == -1 {
		goto iI
	}
	ka = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(ax)+12)) = -1
	m.StepsLeft = b - 1
	eZ = Fn2991(m, ka, ax+12)
	a = m.M
	b = m.StepsLeft
	if eZ == 0 {
		cG = eZ
		goto A
	}
	cD = *(*int32)(unsafe.Add(a, uint32(ax)+12))
	kb = cD - cC
	kc = 0
	if base.B2i32(kb < cD)^base.B2i32(kc < cC) == kc {
		goto iJ
	}
iK:
	goto y
it:
	cG = 0
	goto A
iu:
	yC = *(*int32)(unsafe.Add(a, uint32(j3)+16))
	cA = cy
	j6 = j4
iL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j7 = cA + (yC + 1)
	eY = *(*int32)(unsafe.Add(a, uint32(j7)))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j6
	if eY == 0 {
		goto aP
	}
	cB = cA + eY
	if base.B2i32(eY < 0) != base.B2i32(cB < cA) {
		goto y
	}
	j8 = cz - cB
	j9 = 0
	if base.B2i32(j8 < cz)^base.B2i32(j9 < cB) == j9 {
		cA = cB
		j6 = j8
		goto iL
	}
	goto y
iI:
	cG = 1
	goto A
iJ:
	yD = *(*int32)(unsafe.Add(a, uint32(ka)+16))
	cE = cC
	kd = kb
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = cE + (yD + 1)
	e0 = *(*int32)(unsafe.Add(a, uint32(ke)))
	*(*int32)(unsafe.Add(a, uint32(ke))) = kd
	if e0 == 0 {
		cG = eZ
		goto A
	}
	cF = cE + e0
	if base.B2i32(e0 < 0) != base.B2i32(cF < cE) {
		goto y
	}
	kf = cD - cF
	kg = 0
	if base.B2i32(kf < cD)^base.B2i32(kg < cF) == kg {
		cE = cF
		kd = kf
		goto iM
	}
	goto iK
iA:
	cH = *(*int32)(unsafe.Add(a, uint32(f)+28))
	yF = *(*int32)(unsafe.Add(a, uint32(cH)+140))
	yG = *(*int32)(unsafe.Add(a, uint32(cH)+144))
	*(*int32)(unsafe.Add(a, uint32(yF+yG<<2))) = kh
	yH = *(*int32)(unsafe.Add(a, uint32(cH)+144))
	*(*int32)(unsafe.Add(a, uint32(cH)+144)) = yH + 1
	goto iB
hw:
	cI = *(*int32)(unsafe.Add(a, uint32(f)+68))
	yL = *(*int32)(unsafe.Add(a, uint32(cI)+140))
	yM = *(*int32)(unsafe.Add(a, uint32(cI)+144))
	*(*int32)(unsafe.Add(a, uint32(yL+yM<<2))) = ki
	yN = *(*int32)(unsafe.Add(a, uint32(cI)+144))
	*(*int32)(unsafe.Add(a, uint32(cI)+144)) = yN + 1
	goto hx
fy:
	yQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	yR = 1
	*(*uint8)(unsafe.Add(a, uint32(yQ)+74)) = uint8(yR)
	ao = aS
	goto f
fz:
	m.StepsLeft = b - 1
	yT = Fn11124(m, ba, 1, 128)
	a = m.M
	b = m.StepsLeft
	if yT == 0 {
		ao = aS
		goto f
	}
	yU = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kk = yU + 1
	goto fA
fB:
	aT = *(*int32)(unsafe.Add(a, uint32(cK)+12))
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = 0
	if aT != 0 {
		goto iN
	}
iO:
	m.StepsLeft = b - 1
	Fn1062(m, cK)
	a = m.M
	b = m.StepsLeft
	goto fC
iN:
	kl = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	if kl != aT+44 {
		goto iP
	}
iQ:
	y0 = *(*int32)(unsafe.Add(a, uint32(aT)))
	y1 = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(y0))) = y1
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
	goto iO
iP:
	m.StepsLeft = b - 1
	Fn1062(m, kl)
	a = m.M
	b = m.StepsLeft
	goto iQ
fD:
	kn = *(*int32)(unsafe.Add(a, uint32(aU)+32))
	if kn != aU+44 {
		goto iR
	}
iS:
	y2 = *(*int32)(unsafe.Add(a, uint32(aU)))
	y3 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	*(*int32)(unsafe.Add(a, uint32(y2))) = y3
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	goto fE
iR:
	m.StepsLeft = b - 1
	Fn1062(m, kn)
	a = m.M
	b = m.StepsLeft
	goto iS
fF:
	y5 = 153
	ko = g + 28
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kp = az + 5
	if kp < 0 {
		goto iT
	}
	y8 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(y8-az) <= 4 {
		goto iU
	}
	kq = kp
iV:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kq
	zb = int32(*(*uint8)(unsafe.Add(a, _consts[52])))
	if zb&1 != 0 {
		goto iW
	}
iX:
	zd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*uint8)(unsafe.Add(a, uint32(zd+az))) = uint8(y5)
	ze = *(*int32)(unsafe.Add(a, uint32(c)+16))
	e4 = *(*int32)(unsafe.Add(a, uint32(ko)))
	if e4 != -1 {
		goto iY
	}
	ks = 0
iZ:
	*(*int32)(unsafe.Add(a, uint32(az+ze)+1)) = ks
	*(*int32)(unsafe.Add(a, uint32(ko))) = az
	zf = 25498184
	kt = int32(*(*int8)(unsafe.Add(a, _consts[53])))
	if 0 <= kt {
		ku = kt
		goto i0
	}
	zg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	zh = int32(*(*uint16)(unsafe.Add(a, uint32(zg+az)+1)))
	ku = zh + 2
i0:
	zi = int32(*(*int8)(unsafe.Add(a, _consts[54])))
	zj = *(*int32)(unsafe.Add(a, uint32(c)+184))
	e5 = zi + (zj - ku)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = e5
	zk = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(zk) < uint32(e5) {
		goto i1
	}
i2:
	e6 = 1
aQ:
	if e6 == 0 {
		N = bh
		goto c
	}
	goto fI
iT:
	y6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	y7 = 1
	*(*uint8)(unsafe.Add(a, uint32(y6)+74)) = uint8(y7)
	e6 = 0
	goto aQ
iU:
	m.StepsLeft = b - 1
	y9 = Fn2959(m, c+12, 5)
	a = m.M
	b = m.StepsLeft
	if y9 != 0 {
		za = *(*int32)(unsafe.Add(a, uint32(c)+20))
		kq = za + 5
		goto iV
	}
	e6 = 0
	goto aQ
iW:
	zc = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = zc + 1
	goto iX
i3:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
iY:
	kr = e4 - az
	if base.B2i32(kr < e4) != base.B2i32(0 < az) {
		goto i3
	}
	ks = kr
	goto iZ
i1:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = e5
	goto i2
fG:
	e9 = e7<<4 | 8
	fa = e8
	kv = e7
i4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	zt = *(*int32)(unsafe.Add(a, uint32(fa)+208))
	kw = zt + e9
	zu = *(*int32)(unsafe.Add(a, uint32(fa)+20))
	zv = *(*int32)(unsafe.Add(a, uint32(kw-4)))
	*(*int32)(unsafe.Add(a, uint32(kw))) = zu - zv
	kx = kv + 1
	fb = *(*int32)(unsafe.Add(a, uint32(g)+4))
	zw = *(*int32)(unsafe.Add(a, uint32(fb)+212))
	if uint32(kx) < uint32(zw) {
		e9 = e9 + 16
		fa = fb
		kv = kx
		goto i4
	}
	ky = fb
	goto fH
fJ:
	kz = aM + 12
	if kz == hN+d6*hO {
		goto ak
	}
	au = bh
	aM = kz
	goto dN
e6:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
au:
	*(*int32)(unsafe.Add(a, uint32(kB))) = fc
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = fc
	cO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kD = cO + 5
	if kD < 0 {
		goto i5
	}
	zB = *(*int32)(unsafe.Add(a, uint32(c)+300))
	zC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(zC-cO) <= 4 {
		goto i6
	}
	kE = kD
i7:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kE
	zF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	zG = 151
	*(*uint8)(unsafe.Add(a, uint32(zF+cO))) = uint8(zG)
	kF = *(*int32)(unsafe.Add(a, uint32(c)+184))
	zH = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(zH) < uint32(kF) {
		goto i8
	}
i9:
	zI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(zI+cO)+1)) = zB
	aV = 1
	goto O
i5:
	zz = *(*int32)(unsafe.Add(a, uint32(c)+4))
	zA = 1
	*(*uint8)(unsafe.Add(a, uint32(zz)+74)) = uint8(zA)
	aV = 0
	goto O
i6:
	m.StepsLeft = b - 1
	zD = Fn2959(m, c+12, 5)
	a = m.M
	b = m.StepsLeft
	if zD != 0 {
		zE = *(*int32)(unsafe.Add(a, uint32(c)+20))
		kE = zE + 5
		goto i7
	}
	aV = 0
	goto O
i8:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = kF
	goto i9
e7:
	zJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kI = kG
	cQ = cM
ja:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kJ = cQ + (zJ + 1)
	fd = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(kJ))) = kI
	if fd == 0 {
		N = aV
		goto c
	}
	cR = fd + cQ
	if base.B2i32(fd < 0) != base.B2i32(cR < cQ) {
		goto t
	}
	kK = cP - cR
	kL = 0
	if base.B2i32(kK < cP)^base.B2i32(kL < cR) == kL {
		kI = kK
		cQ = cR
		goto ja
	}
	goto e8
eX:
	m.StepsLeft = b - 1
	Fn1062(m, kN)
	a = m.M
	b = m.StepsLeft
	goto eY
eZ:
	kP = *(*int32)(unsafe.Add(a, uint32(aW)+32))
	if kP != aW+44 {
		goto jb
	}
jc:
	zM = *(*int32)(unsafe.Add(a, uint32(aW)))
	zN = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	*(*int32)(unsafe.Add(a, uint32(zM))) = zN
	m.StepsLeft = b - 1
	Fn1062(m, aW)
	a = m.M
	b = m.StepsLeft
	goto e0
jb:
	m.StepsLeft = b - 1
	Fn1062(m, kP)
	a = m.M
	b = m.StepsLeft
	goto jc
e1:
	m.StepsLeft = b - 1
	Fn1062(m, kR)
	a = m.M
	b = m.StepsLeft
	goto e2
e3:
	cT = *(*int32)(unsafe.Add(a, uint32(i)+36))
	zR = *(*int32)(unsafe.Add(a, uint32(cT)+140))
	zS = *(*int32)(unsafe.Add(a, uint32(cT)+144))
	*(*int32)(unsafe.Add(a, uint32(zR+zS<<2))) = kS
	zT = *(*int32)(unsafe.Add(a, uint32(cT)+144))
	*(*int32)(unsafe.Add(a, uint32(cT)+144)) = zT + 1
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = 0
	goto e4
a1:
	kT = *(*int32)(unsafe.Add(a, uint32(d)+196))
	if kT != 0 {
		goto jd
	}
je:
	z3 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	z4 = *(*int32)(unsafe.Add(a, uint32(d)+188))
	*(*int32)(unsafe.Add(a, uint32(z3))) = z4
	goto a2
jd:
	cU = *(*int32)(unsafe.Add(a, uint32(d)+192))
	z0 = *(*int32)(unsafe.Add(a, uint32(cU)+140))
	z1 = *(*int32)(unsafe.Add(a, uint32(cU)+144))
	*(*int32)(unsafe.Add(a, uint32(z0+z1<<2))) = kT
	z2 = *(*int32)(unsafe.Add(a, uint32(cU)+144))
	*(*int32)(unsafe.Add(a, uint32(cU)+144)) = z2 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 0
	goto je
a3:
	O = d + 12
	kU = *(*int32)(unsafe.Add(a, uint32(O)+128))
	if kU != d+152 {
		goto jf
	}
jg:
	z6 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+120)))
	if z6 == 0 {
		goto aR
	}
	cV = *(*int32)(unsafe.Add(a, uint32(O)+108))
	kV = 0
	*(*int32)(unsafe.Add(a, uint32(O)+108)) = kV
	if cV == kV {
		goto aR
	}
	aY = *(*int32)(unsafe.Add(a, uint32(cV)+12))
	*(*int32)(unsafe.Add(a, uint32(cV)+12)) = 0
	if aY != 0 {
		goto jh
	}
ji:
	m.StepsLeft = b - 1
	Fn1062(m, cV)
	a = m.M
	b = m.StepsLeft
aR:
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(O)+96)))
	if z9 == 0 {
		goto aS
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(O)+72))
	kX = 0
	*(*int32)(unsafe.Add(a, uint32(O)+72)) = kX
	if aZ == kX {
		goto aS
	}
	kY = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	if kY != aZ+44 {
		goto jj
	}
jk:
	Aa = *(*int32)(unsafe.Add(a, uint32(aZ)))
	Ab = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	*(*int32)(unsafe.Add(a, uint32(Aa))) = Ab
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
aS:
	kZ = *(*int32)(unsafe.Add(a, uint32(O)+40))
	if kZ != 0 {
		goto jl
	}
jm:
	Af = *(*int32)(unsafe.Add(a, uint32(O)+28))
	Ag = *(*int32)(unsafe.Add(a, uint32(O)+32))
	*(*int32)(unsafe.Add(a, uint32(Af))) = Ag
	Ah = *(*int32)(unsafe.Add(a, uint32(O)))
	Ai = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(Ah))) = Ai
	goto a4
jf:
	m.StepsLeft = b - 1
	Fn1062(m, kU)
	a = m.M
	b = m.StepsLeft
	goto jg
jh:
	kW = *(*int32)(unsafe.Add(a, uint32(aY)+32))
	if kW != aY+44 {
		goto jn
	}
jo:
	z7 = *(*int32)(unsafe.Add(a, uint32(aY)))
	z8 = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	*(*int32)(unsafe.Add(a, uint32(z7))) = z8
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
	goto ji
jn:
	m.StepsLeft = b - 1
	Fn1062(m, kW)
	a = m.M
	b = m.StepsLeft
	goto jo
jj:
	m.StepsLeft = b - 1
	Fn1062(m, kY)
	a = m.M
	b = m.StepsLeft
	goto jk
jl:
	cW = *(*int32)(unsafe.Add(a, uint32(O)+36))
	Ac = *(*int32)(unsafe.Add(a, uint32(cW)+140))
	Ad = *(*int32)(unsafe.Add(a, uint32(cW)+144))
	*(*int32)(unsafe.Add(a, uint32(Ac+Ad<<2))) = kZ
	Ae = *(*int32)(unsafe.Add(a, uint32(cW)+144))
	*(*int32)(unsafe.Add(a, uint32(cW)+144)) = Ae + 1
	*(*int32)(unsafe.Add(a, uint32(O)+40)) = 0
	goto jm
}
func Fn4265(m *base.Module, l0 int32, l1 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var dJ, b, l, d, dK, at, dL, dM, bf, bg, bh, bi, bj, bk, au, n int32
	var o, dN, dO, bl, bm, p, q, J, f, K, bn, bo, dP, dQ, dR, bp int32
	var av, L, bq, N, br, O, P, aw, r, dS, dT, ax, dU, dV, bs, ay int32
	var Q, bt, R, bu, az, aA, dW, dX, dY, bv, S, dZ, bw, bx, v, e int32
	var g, d0, d1, d2, d3, d4, by, w, T, d5, aB, d6, d7, bz, aC, U int32
	var bA, V, bB, x, aD, bC, d8, d9, ea, eb, bD, ec, ed, bE, ee, ef int32
	var aE, eg, eh, bF, bG, bH, ei, bI, ej, y, aF, z, aG, aH, ek, bJ int32
	var bK, bL, el, bM, bN, em, en, eo, ep, A, W, eq, er, bO, bP, bQ int32
	var bR, es, et, bS, aI, X, bT, Y, bU, aJ, aK, eu, ev, ew, ex, bV int32
	var B, Z, ey, bW, ez, aL, eA, bX, aM, aN, bY, aO, eB, eC, eD, bZ int32
	var eE, aa, eF, eG, eH, b0, b1, b2, h, s, aP, aQ, b3, eI, eJ, b4 int32
	var b5, aR, b6, eK, b7, b8, b9, eL, eM, eN, eO, ca, ab, cb, ac, cc int32
	var aS, aT, eP, eQ, eR, eS, eT, eU, eV, cd, ce, cf, cg, ch, ci, cj int32
	var eW, eX, eY, C, ad, eZ, e0, ck, e1, cl, cm, cn, co, e2, e3, cp int32
	var aU, ae, cq, af, cr, aV, aW, e4, cs, e5, ag, aX, e6, ct, e7, aY int32
	var e8, cu, aZ, a0, e9, a1, fa, fb, ah, ai, fc, fd, fe, cv, cw, cx int32
	var i, j, a2, aj, cy, ff, fg, cz, cA, a3, cB, fh, cC, cD, cE, fi int32
	var fj, fk, fl, cF, ak, cG, D, al, fm, cH, cI, fn, fo, fp, fq, fr int32
	var fs, ft, fu, cJ, fv, fw, fx, fy, cK, cL, cM, cN, cO, cP, cQ, fz int32
	var fA, cR, fB, fC, fD, fE, fF, E, am, fG, fH, cS, fI, cT, cU, cV int32
	var cW, fJ, fK, cX, a4, an, cY, ao, cZ, a5, a6, fL, c0, fM, fN, a7 int32
	var fO, c1, fP, F, c2, c3, fQ, fR, t, k, fS, fT, a8, c4, a9, G int32
	var c5, u, fU, c6, fV, fW, ba, c7, ap, H, fX, fY, fZ, c8, c9, da int32
	var f0, f1, f2, f3, f4, f5, f6, db, f7, f8, dc, dd, de, f9, ga, gb int32
	var gc, df, gd, ge, dg, dh, di, dj, dk, gf, dl, dm, dn, gg, gh, bb int32
	var gi, gj, do, dp, dq, gk, I, aq, gl, gm, dr, gn, ds, dt, du, dv int32
	var gp, gq, dw, bc, ar, dx, as, dy, bd, be, gr, gs, gt, gu, dz, gv int32
	var gw, dA, dB, dC, gx, dD, gy, dE, dF, dG, dH, gz, dI, gA, gB, gC int32
	_ = fm
	dJ = m.G0
	b = dJ - 32
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	d = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l < d {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	bn = d + 1
L:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bn
	v = 2097152
	e = l1 + 36
	g = bo
b:
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(l1)+40)))
	if 0 <= d0 {
		goto M
	}
	m.StepsLeft = c - 1
	Fn4267(m, b+10, l1, b+16, b+12)
	a = m.M
	c = m.StepsLeft
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if ew == 1 {
		goto N
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)))
	switch bV - 38 {
	case 0:
		goto O
	default:
	case 7:
		goto P
	}
c:
	fN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	fO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fO
	switch a7 {
	case 0, 4:
		c1 = 0
		goto n
	case 1, 2, 3:
		goto Q
	default:
	}
d:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = b + 32
	m.StepsLeft = c
	return
R:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(dZ)
	bw = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bw
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = d + bx
	v = bw
	e = K
	g = bx
	goto b
S:
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(dY)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = d
	bv = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bv
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = S
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(S)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f - S
	v = bv
	e = K
	g = S
	goto b
o:
	if aw != 93 {
		v = aw
		e = K
		g = base.B2i32(J == 94)
		goto b
	}
	if r < d {
		goto T
	}
	dW = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(dW)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = d + 1
g:
	dX = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(dX)
	goto a
U:
	if d <= f {
		goto R
	}
	if at == 0 {
		goto V
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	bp = 0
	av = 1
	L = f + av
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	N = int32(*(*uint16)(unsafe.Add(a, uint32(bq+f<<(uint(av)%32)))))
	if base.B2i32((dQ|base.B2i32(dR&144 != bp))&av == bp)|base.B2i32(d <= L)|base.B2i32(N&64512 != 55296) != 0 {
		O = N
		P = L
		goto p
	}
	br = int32(*(*uint16)(unsafe.Add(a, uint32(bq+L<<1))))
	if br&64512 != 56320 {
		O = N
		P = L
		goto p
	}
	O = N<<10 + br - 56613888
	P = f + 2
p:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = O
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = P
	aw = O
	r = P
	goto o
K:
	dK = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	at = base.B2i32(uint32(dK) <= uint32(b))
	if at == 0 {
		goto W
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	au = 1
	n = int32(*(*uint16)(unsafe.Add(a, uint32(bk+l<<(uint(au)%32)))))
	o = l + au
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	bl = 0
	if (dN|base.B2i32(dO&144 != bl))&au == bl {
		p = n
		q = o
		goto e
	}
	if d <= o {
		p = n
		q = o
		goto e
	}
	if n&64512 != 55296 {
		p = n
		q = o
		goto e
	}
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(bk+o<<1))))
	if bm&64512 != 56320 {
		p = n
		q = o
		goto e
	}
	p = n<<10 + bm - 56613888
	q = l + 2
e:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = p
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = q
	J = p
	f = q
X:
	K = l1 + 36
	if J == 94 {
		goto U
	}
	aw = J
	r = f
	goto o
W:
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if dL == 1 {
		goto Y
	}
	bf = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bf
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	bh = -1
	if 65535 < uint32(bg) {
		goto Z
	}
	bi = bh
aa:
	if bg == 2097152 {
		goto ab
	}
	bj = bi
ac:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bj + l
	bn = d
	goto L
Y:
	dM = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	J = dM
	f = l
	goto X
Z:
	bi = -2
	goto aa
ab:
	bj = bh
	goto ac
V:
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if dP == 0 {
		goto S
	}
	v = 94
	e = K
	g = 1
	goto b
T:
	if at == 0 {
		goto ad
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	bs = 0
	ay = 1
	Q = r + ay
	bt = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	R = int32(*(*uint16)(unsafe.Add(a, uint32(bt+r<<(uint(ay)%32)))))
	if base.B2i32((dU|base.B2i32(dV&144 != bs))&ay == bs)|base.B2i32(d <= Q)|base.B2i32(R&64512 != 55296) != 0 {
		az = Q
		aA = R
		goto q
	}
	bu = int32(*(*uint16)(unsafe.Add(a, uint32(bt+Q<<1))))
	if bu&64512 != 56320 {
		az = Q
		aA = R
		goto q
	}
	az = r + 2
	aA = R<<10 + bu - 56613888
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = aA
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = az
	goto g
ad:
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if dS != 0 {
		goto g
	}
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(dT)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	ax = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ax
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ax)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = r - ax
	goto g
f:
	gC = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(gC)
	goto a
M:
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if d1 == 0 {
		goto ae
	}
af:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = c - 1
	Fn4266(m, l1, d3, b+28, b+16)
	a = m.M
	c = m.StepsLeft
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if d4 != 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(e)))
	if by != 45 {
		y = by
		goto h
	}
	w = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	T = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if T <= w {
		goto ag
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(b) < uint32(d5) {
		goto ah
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	bz = 0
	aC = 1
	U = w + aC
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	V = int32(*(*uint16)(unsafe.Add(a, uint32(bA+w<<(uint(aC)%32)))))
	if base.B2i32((d6|base.B2i32(d7&144 != bz))&aC == bz)|base.B2i32(T <= U)|base.B2i32(V&64512 != 55296) != 0 {
		x = V
		aD = U
		goto r
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA+U<<1))))
	if bB&64512 != 56320 {
		x = V
		aD = U
		goto r
	}
	x = V<<10 + bB - 56613888
	aD = w + 2
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = x
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aD
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if base.B2i32(x == 93)|base.B2i32(bC != 1) != 0 {
		z = x
		aG = bC
		goto i
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = c - 1
	Fn4266(m, l1, d8, b+20, b+12)
	a = m.M
	c = m.StepsLeft
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if d9 != 0 {
		goto f
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+16)))
	if ea == 0 {
		goto ai
	}
aj:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if ec&144 == 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 27
	aE = bD
am:
	eg = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(eg)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	eh = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	bF = -1
	if 65535 < uint32(aE) {
		goto an
	}
	bG = bF
ao:
	if aE == 2097152 {
		goto ap
	}
	bH = bG
aq:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = eh + bH
	ei = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	bI = ei
ar:
	ej = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(ej)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = bI
	goto f
as:
	A = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	W = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if A < W {
		goto at
	}
	eu = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(eu)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = W + 1
s:
	ev = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ev)
	goto a
t:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	em = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(em)
	en = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(en)
	eo = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ep = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ep
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = eo + bN
	goto a
ag:
	el = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(el)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = T + bM
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bM)
	bN = -1
	goto t
u:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	ek = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ek)
	bJ = -1
	if 65535 < uint32(aH) {
		goto au
	}
	bK = bJ
av:
	if aH == 2097152 {
		goto aw
	}
	bL = bK
ax:
	bN = bL
	goto t
ae:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if d2 == 0 {
		aH = v
		goto u
	}
	goto f
ay:
	if aG != 0 {
		goto as
	}
	aH = z
	goto u
i:
	goto ay
h:
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if aF != 1 {
		z = y
		aG = aF
		goto i
	}
	if y != 93 {
		goto af
	}
	z = y
	aG = aF
	goto i
ah:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	aB = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aB
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = w - aB
	bI = T
	goto ar
az:
	bE = *(*int32)(unsafe.Add(a, uint32(e)))
	ee = *(*int32)(unsafe.Add(a, uint32(b)+28))
	ef = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(ee) <= uint32(ef) {
		y = bE
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 29
	aE = bE
	goto am
ai:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+12)))
	if eb&1 == 0 {
		goto az
	}
	goto aj
ak:
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	if ed&1 == 0 {
		y = bD
		goto h
	}
	goto al
an:
	bG = -2
	goto ao
ap:
	bH = bF
	goto aq
au:
	bK = -2
	goto av
aw:
	bL = bJ
	goto ax
at:
	eq = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(b) < uint32(eq) {
		goto aA
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	bS = 0
	aI = 1
	X = A + aI
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(bT+A<<(uint(aI)%32)))))
	if base.B2i32((es|base.B2i32(et&144 != bS))&aI == bS)|base.B2i32(W <= X)|base.B2i32(Y&64512 != 55296) != 0 {
		aJ = X
		aK = Y
		goto v
	}
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(bT+X<<1))))
	if bU&64512 != 56320 {
		aJ = X
		aK = Y
		goto v
	}
	aJ = A + 2
	aK = Y<<10 + bU - 56613888
v:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = aK
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aJ
	goto s
aA:
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(er)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = W
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	bO = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bO
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bO)
	bP = -1
	if 65535 < uint32(z) {
		goto aB
	}
	bQ = bP
aC:
	if z == 2097152 {
		goto aD
	}
	bR = bQ
aE:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bR + A
	goto s
aB:
	bQ = -2
	goto aC
aD:
	bR = bP
	goto aE
N:
	ex = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(ex)
	goto a
O:
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aX <= ag {
		goto c
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	ct = 0
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	aY = 1
	e8 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(e8+ag<<(uint(aY)%32)))))
	if base.B2i32(base.B2i32(e6&144 == ct)&(e7^aY)|base.B2i32(aX <= ag+aY)|base.B2i32(cu&64512 != 55296) == ct)|base.B2i32(cu != 38) != 0 {
		goto c
	}
	aZ = 0
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if a0 == aZ {
		a1 = aZ
		goto w
	}
	if 3 <= uint32(a0-1) {
		goto aF
	}
	e9 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	a1 = e9
w:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if fa == 0 {
		goto aG
	}
	ah = a1
aH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ai = *(*int32)(unsafe.Add(a, uint32(e)))
	if ai != 38 {
		goto aI
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if j <= i {
		goto x
	}
	a2 = 1
	aj = i + a2
	cy = base.B2i32(j <= aj)
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	cz = 0
	cA = ff | base.B2i32(fg&144 != cz) ^ -1
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(a3+i<<(uint(a2)%32)))))
	if (cy|cA|base.B2i32(cB&64512 != 55296))&a2 == cz {
		goto x
	}
	if cB == 38 {
		goto aJ
	}
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 30
	fh = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(fh)
	cC = i
	cD = j
	cE = -1
aK:
	fi = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fi)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cD
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	fj = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(fj)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cE + cC
	goto a
P:
	B = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	Z = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if Z <= B {
		goto c
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	bW = 0
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	aL = 1
	eA = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(eA+B<<(uint(aL)%32)))))
	if base.B2i32(base.B2i32(ey&144 == bW)&(ez^aL)|base.B2i32(Z <= B+aL)|base.B2i32(bX&64512 != 55296) == bW)|base.B2i32(bX != 45) != 0 {
		goto c
	}
	aM = 0
	aN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if aN == aM {
		aO = aM
		goto y
	}
	if 3 <= uint32(aN-1) {
		goto aL
	}
	bY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+10)))
	if g&bY != 0 {
		goto aM
	}
	aO = bY
y:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if eB != 0 {
		goto z
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	eC = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(eC)
	ch = B
	ci = Z
	cj = -1
aN:
	eW = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(eW)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ci
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	eX = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(eX)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cj + ch
	goto a
aO:
	eY = m.G0
	C = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if C < ad {
		goto aP
	}
	e4 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(e4)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ad + 1
j:
	cs = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(cs)
	e5 = aO & cs
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(e5)
	goto a
z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)))
	if aa != 45 {
		goto aQ
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	s = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if s <= h {
		goto A
	}
	aP = 1
	aQ = h + aP
	b3 = base.B2i32(s <= aQ)
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	b4 = 0
	b5 = eI | base.B2i32(eJ&144 != b4) ^ -1
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	b6 = int32(*(*uint16)(unsafe.Add(a, uint32(aR+h<<(uint(aP)%32)))))
	if (b3|b5|base.B2i32(b6&64512 != 55296))&aP == b4 {
		goto A
	}
	if b6 == 45 {
		goto aR
	}
A:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 30
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(eK)
	b7 = h
	b8 = s
	b9 = -1
aS:
	eL = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(eL)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = b8
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	eM = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(eM)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b9 + b7
	goto a
aM:
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(eD)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 32
	bZ = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bZ)
	eE = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(eE)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = B - bZ
	goto a
aL:
	if aN == 4 {
		aO = aM
		goto y
	}
	goto d
aT:
	eT = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(eT)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	eU = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	eV = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cd = -1
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 65535 < uint32(ce) {
		goto aU
	}
	cf = cd
aV:
	if ce == 2097152 {
		goto aW
	}
	cg = cf
aX:
	ch = eV
	ci = eU
	cj = cg
	goto aN
aY:
	eS = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(eS)
	goto a
aR:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aQ
	if b3 == 0 {
		goto aZ
	}
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(eP)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = s + 1
B:
	m.StepsLeft = c - 1
	Fn4267(m, b+26, l1, b+20, b+28)
	a = m.M
	c = m.StepsLeft
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if eQ != 1 {
		goto a0
	}
	goto aY
aQ:
	if aa == 93 {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 30
	eF = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(eF)
	eG = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	eH = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	b0 = -1
	if 65535 < uint32(aa) {
		goto a1
	}
	b1 = b0
a2:
	if aa == 2097152 {
		goto a3
	}
	b2 = b1
a4:
	b7 = eH
	b8 = eG
	b9 = b2
	goto aS
a1:
	b1 = -2
	goto a2
a3:
	b2 = b0
	goto a4
aZ:
	eN = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(b) < uint32(eN) {
		goto a5
	}
	ab = h + 2
	cb = 1
	ac = int32(*(*uint16)(unsafe.Add(a, uint32(aR+aQ<<(uint(cb)%32)))))
	if (base.B2i32(s <= ab)|b5)&cb|base.B2i32(ac&64512 != 55296) != 0 {
		aS = ab
		aT = ac
		goto C
	}
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(aR+ab<<1))))
	if cc&64512 != 56320 {
		aS = ab
		aT = ac
		goto C
	}
	aS = h + 3
	aT = ac<<10 + cc - 56613888
C:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = aT
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aS
	goto B
a5:
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(eO)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = h
	ca = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ca
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ca)
	goto B
a0:
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if eR != 1 {
		goto aT
	}
	goto z
aU:
	cf = -2
	goto aV
aW:
	cg = cd
	goto aX
aP:
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(eY) < uint32(eZ) {
		goto a6
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	cp = 0
	aU = 1
	ae = C + aU
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	af = int32(*(*uint16)(unsafe.Add(a, uint32(cq+C<<(uint(aU)%32)))))
	if base.B2i32((e2|base.B2i32(e3&144 != cp))&aU == cp)|base.B2i32(ad <= ae)|base.B2i32(af&64512 != 55296) != 0 {
		aV = af
		aW = ae
		goto D
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(cq+ae<<1))))
	if cr&64512 != 56320 {
		aV = af
		aW = ae
		goto D
	}
	aV = af<<10 + cr - 56613888
	aW = C + 2
D:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = aV
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aW
	goto j
a6:
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if e0 != 0 {
		goto j
	}
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ck
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ck)
	e1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(e1)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ad
	cl = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	cm = -1
	if 65535 < uint32(cl) {
		goto a7
	}
	cn = cm
a8:
	if cl == 2097152 {
		goto a9
	}
	co = cn
ba:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = co + C
	goto j
a7:
	cn = -2
	goto a8
a9:
	co = cm
	goto ba
aF:
	if a0 == 4 {
		a1 = aZ
		goto w
	}
	goto d
bb:
	if ah&g == 1 {
		goto bc
	}
	fF = m.G0
	E = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	am = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if E < am {
		goto bd
	}
	fL = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fL)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = am + 1
k:
	c0 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(c0)
	fM = ah & c0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(fM)
	goto a
E:
	fz = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fz)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cP
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	fA = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(fA)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cQ + cO
	goto a
aG:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	fb = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(fb)
	cO = ag
	cP = aX
	cQ = -1
	goto E
be:
	fw = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(fw)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	fx = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	fy = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cK = -1
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if 65535 < uint32(cL) {
		goto bf
	}
	cM = cK
bg:
	if cL == 2097152 {
		goto bh
	}
	cN = cM
bi:
	cO = fy
	cP = fx
	cQ = cN
	goto E
aJ:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aj
	if cy == 0 {
		goto bj
	}
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fq)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = j + 1
l:
	m.StepsLeft = c - 1
	Fn4267(m, b+26, l1, b+20, b+28)
	a = m.M
	c = m.StepsLeft
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if fr == 1 {
		goto bk
	}
	ft = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch ft {
	case 0, 4:
		cJ = 0
		goto F
	case 1, 2, 3:
		goto bl
	default:
		goto d
	}
aI:
	if ai == 93 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 30
	fc = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(fc)
	fd = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	fe = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	cv = -1
	if 65535 < uint32(ai) {
		goto bm
	}
	cw = cv
bn:
	if ai == 2097152 {
		goto bo
	}
	cx = cw
bp:
	cC = fe
	cD = fd
	cE = cx
	goto aK
bm:
	cw = -2
	goto bn
bo:
	cx = cv
	goto bp
bj:
	fk = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(b) < uint32(fk) {
		goto bq
	}
	ak = i + 2
	cG = 1
	D = int32(*(*uint16)(unsafe.Add(a, uint32(a3+aj<<(uint(cG)%32)))))
	if (cA|base.B2i32(j <= ak))&cG|base.B2i32(D&64512 != 55296) == 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = D
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ak
	if D != 38 {
		goto l
	}
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aj
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 31
	fo = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(fo)
	fp = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(fp)
	goto a
bq:
	fl = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fl)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = j
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = i
	cF = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cF
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(cF)
	goto l
br:
	al = int32(*(*uint16)(unsafe.Add(a, uint32(a3+ak<<1))))
	fm = base.B2i32(al&64512 == 56320)
	if al&64512 == 56320 {
		goto bs
	}
	cH = D
bt:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = cH
	if al&64512 == 56320 {
		goto bu
	}
	cI = ak
bv:
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = cI
	goto l
bs:
	cH = al + D<<10 - 56613888
	goto bt
bu:
	cI = i + 3
	goto bv
bk:
	fs = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(fs)
	goto a
F:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if fv != 0 {
		ah = cJ & ah
		goto aH
	}
	goto be
bl:
	fu = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	cJ = fu
	goto F
bf:
	cM = -2
	goto bg
bh:
	cN = cK
	goto bi
bc:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 32
	cR = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(cR)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	fB = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fB)
	fC = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(fC)
	fD = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = fE
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = fD - cR
	goto a
bd:
	fG = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(fF) < uint32(fG) {
		goto bw
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	cX = 0
	a4 = 1
	an = E + a4
	cY = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ao = int32(*(*uint16)(unsafe.Add(a, uint32(cY+E<<(uint(a4)%32)))))
	if base.B2i32((fJ|base.B2i32(fK&144 != cX))&a4 == cX)|base.B2i32(am <= an)|base.B2i32(ao&64512 != 55296) != 0 {
		a5 = ao
		a6 = an
		goto G
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(cY+an<<1))))
	if cZ&64512 != 56320 {
		a5 = ao
		a6 = an
		goto G
	}
	a5 = ao<<10 + cZ - 56613888
	a6 = E + 2
G:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = a5
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = a6
	goto k
bw:
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if fH != 0 {
		goto k
	}
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cS
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(cS)
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fI)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = am
	cT = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	cU = -1
	if 65535 < uint32(cT) {
		goto bx
	}
	cV = cU
by:
	if cT == 2097152 {
		goto bz
	}
	cW = cV
bA:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = cW + E
	goto k
bx:
	cV = -2
	goto by
bz:
	cW = cU
	goto bA
n:
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = a7
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if fP == 1 {
		goto bB
	}
	bb = bV
bC:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(gi)
	gj = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	do = -1
	if 65535 < uint32(bb) {
		goto bD
	}
	dp = do
bE:
	if bb == 2097152 {
		goto bF
	}
	dq = dp
bG:
	dG = gj
	dH = dq
bH:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dH + dG
	gz = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	dI = gz
bI:
	gA = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gA)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = dI
	gB = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(gB)
	goto a
Q:
	c1 = fN
	goto n
bJ:
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(dE)
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 28
	dF = k + dE
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = dF
	dG = dF
	dH = -1
	goto bH
bK:
	gk = m.G0
	I = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if I < aq {
		goto bL
	}
	gr = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gr)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aq + 1
m:
	if F&g == 1 {
		goto bM
	}
	dD = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(dD)
	gy = F & dD
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(gy)
	goto a
bB:
	F = c1
	c2 = a7
bN:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(e)))
	if c3 != 45 {
		goto bO
	}
	t = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if k <= t {
		goto bJ
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	a8 = 0
	c4 = fS | base.B2i32(fT&144 != a8)
	a9 = 1
	G = t + a9
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c5+t<<(uint(a9)%32)))))
	if base.B2i32((c4^-1|base.B2i32(k <= G)|base.B2i32(u&64512 != 55296))&a9 == a8)|base.B2i32(u != 45) == a8 {
		goto bP
	}
	fW = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(b) < uint32(fW) {
		goto bQ
	}
	if base.B2i32(c4&base.B2i32(G < k) == 0)|base.B2i32(u&64512 != 55296) != 0 {
		ap = G
		H = u
		goto H
	}
	c7 = int32(*(*uint16)(unsafe.Add(a, uint32(c5+G<<1))))
	if c7&64512 != 56320 {
		ap = G
		H = u
		goto H
	}
	ap = t + 2
	H = u<<10 + c7 - 56613888
H:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = H
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ap
	if c2 != 0 {
		goto bR
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	m.StepsLeft = c - 1
	Fn4267(m, b+26, l1, b+20, b+28)
	a = m.M
	c = m.StepsLeft
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if f1 == 1 {
		goto bS
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if f3 != 0 {
		goto bT
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if uint32(f9) < uint32(f0) {
		goto bU
	}
	dj = 4
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dj
	dm = F
	dn = dj
bV:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if gg != 0 {
		F = dm
		c2 = dn
		goto bN
	}
	gh = *(*int32)(unsafe.Add(a, uint32(e)))
	bb = gh
	goto bC
bW:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+20))
	switch dk {
	case 0, 4:
		dl = 0
		goto I
	case 1, 2, 3:
		goto bX
	default:
		goto d
	}
bO:
	if c3 == 93 {
		goto bK
	}
	m.StepsLeft = c - 1
	Fn4267(m, b+26, l1, b+20, b+28)
	a = m.M
	c = m.StepsLeft
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if fQ != 1 {
		goto bW
	}
	fR = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(fR)
	goto a
bP:
	fU = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fU)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 30
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(c6)
	fV = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(fV)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = t - c6
	goto a
bQ:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	ba = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ba
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ba)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = t - ba
	dI = k
	goto bI
bR:
	fX = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(fX)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = k
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 27
	fY = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(fY)
	fZ = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(fZ)
	c8 = -1
	if 65535 < uint32(H) {
		goto bY
	}
	c9 = c8
bZ:
	if H == 2097152 {
		goto b0
	}
	da = c9
b1:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = da + ap
	goto a
bY:
	c9 = -2
	goto bZ
b0:
	da = c8
	goto b1
bS:
	f2 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(f2)
	goto a
bT:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 27
	f4 = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(f4)
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(f5)
	f6 = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(f6)
	db = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	f8 = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = f8
	dc = -1
	if 65535 < uint32(db) {
		goto b2
	}
	dd = dc
b3:
	if db == 2097152 {
		goto b4
	}
	de = dd
b5:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = f7 + de
	goto a
b2:
	dd = -2
	goto b3
b4:
	de = dc
	goto b5
bU:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 29
	ga = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(ga)
	gb = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gb)
	gc = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(gc)
	df = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	gd = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	ge = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = ge
	dg = -1
	if 65535 < uint32(df) {
		goto b6
	}
	dh = dg
b7:
	if df == 2097152 {
		goto b8
	}
	di = dh
b9:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = gd + di
	goto a
b6:
	dh = -2
	goto b7
b8:
	di = dg
	goto b9
I:
	dm = F | dl
	dn = dk
	goto bV
bX:
	gf = int32(*(*uint16)(unsafe.Add(a, uint32(b)+26)))
	dl = gf
	goto I
bD:
	dp = -2
	goto bE
bF:
	dq = do
	goto bG
bL:
	gl = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(gk) < uint32(gl) {
		goto ca
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	dw = 0
	bc = 1
	ar = I + bc
	dx = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	as = int32(*(*uint16)(unsafe.Add(a, uint32(dx+I<<(uint(bc)%32)))))
	if base.B2i32((gp|base.B2i32(gq&144 != dw))&bc == dw)|base.B2i32(aq <= ar)|base.B2i32(as&64512 != 55296) != 0 {
		bd = as
		be = ar
		goto J
	}
	dy = int32(*(*uint16)(unsafe.Add(a, uint32(dx+ar<<1))))
	if dy&64512 != 56320 {
		bd = as
		be = ar
		goto J
	}
	bd = as<<10 + dy - 56613888
	be = I + 2
J:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = bd
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = be
	goto m
ca:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if gm != 0 {
		goto m
	}
	dr = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = dr
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(dr)
	gn = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gn)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = aq
	ds = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	dt = -1
	if 65535 < uint32(ds) {
		goto cb
	}
	du = dt
cc:
	if ds == 2097152 {
		goto cd
	}
	dv = du
ce:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = dv + I
	goto m
cb:
	du = -2
	goto cc
cd:
	dv = dt
	goto ce
bM:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if gs == 0 {
		goto cf
	}
cg:
	gx = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(gx)
	goto a
cf:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 32
	gt = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(gt)
	gu = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(gu)
	dz = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	gv = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	gw = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = gw
	dA = -1
	if 65535 < uint32(dz) {
		goto ch
	}
	dB = dA
ci:
	if dz == 2097152 {
		goto cj
	}
	dC = dB
ck:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = gv + dC
	goto cg
ch:
	dB = -2
	goto ci
cj:
	dC = dA
	goto ck
}
func Fn4267(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, d, by, R, aA, aB, aC, o, bz, bA, aD, aE, aF, aG, S, p int32
	var f, aH, bB, bC, bD, aI, aJ, aK, aL, aM, aN, q, r, bE, bF, aO int32
	var aP, s, t, T, j, bG, bH, U, V, bI, W, aQ, bJ, bK, bL, aR int32
	var aS, aT, bM, bN, bO, aU, X, B, aV, C, aW, Y, Z, bP, aX, D int32
	var bQ, bR, E, aa, ab, ac, bS, bT, ad, k, bU, ae, af, bV, aY, bW int32
	var bX, aZ, bY, u, e, bZ, b0, a0, F, b1, b2, G, ag, ah, ai, b3 int32
	var b4, aj, g, b5, ak, al, b6, a1, H, v, I, b7, b8, a2, b9, a3 int32
	var a4, a5, a6, ca, cb, a7, am, J, a8, K, a9, an, ao, cc, c, cd int32
	var ce, cf, ba, cg, ch, ci, w, x, bb, bc, h, L, bd, be, bf, cj int32
	var bg, ck, cl, ap, bh, bi, bj, cm, bk, cn, co, y, z, aq, ar, bl int32
	var cp, cq, bm, bn, as, at, bo, cr, cs, au, l, n, ct, av, aw, cu int32
	var A, N, cv, cw, bp, cx, bq, br, bs, bt, cy, cz, bu, ax, O, bv int32
	var P, bw, ay, az, cA, bx, cB, Q, cC, cD, cE, cF, cG, cH, cI, cJ int32
	var cK int32
	i = m.G0
	d = i + -64
	m.G0 = d
	by = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	switch by - 91 {
	case 0:
		goto r
	case 1:
		goto s
	default:
	}
t:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	m.StepsLeft = b - 1
	cH = Fn4271(m, l1)
	a = m.M
	b = m.StepsLeft
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cI == 1 {
		goto u
	}
	cK = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cK)
	*(*int32)(unsafe.Add(a, uint32(l3))) = cH
a:
	m.G0 = d - -64
	m.StepsLeft = b
	return
d:
	cC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	Fn4260(m, i+-52, l1, Q, 0, cC)
	a = m.M
	b = m.StepsLeft
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cD == 1 {
		goto v
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	if cF != 1 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 3
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cG)
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 2
	m.StepsLeft = b - 1
	Fn4265(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto a
s:
	R = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if aA <= R {
		Q = 2097152
		goto d
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	aC = 1
	o = int32(*(*uint16)(unsafe.Add(a, uint32(aB+R<<(uint(aC)%32)))))
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	aD = 0
	if (bz|base.B2i32(bA&144 != aD))&aC == aD {
		goto j
	}
	aE = R + 1
	if base.B2i32(o&64512 != 55296)|base.B2i32(aA <= aE) != 0 {
		goto j
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(aB+aE<<1))))
	if aF&64512 != 56320 {
		Q = o
		goto d
	}
	Q = o<<10 + aF - 56613888
	goto d
j:
	if o != 113 {
		Q = o
		goto d
	}
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(l2))) = aG
	S = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	p = S + aG
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = p
	f = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if p < f {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	V = f + 1
x:
	bI = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bI)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = V
	W = 2097152
	aQ = V
y:
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bJ == 0 {
		goto z
	}
A:
	bM = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(bM)
	goto a
e:
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = aX
	D = *(*int32)(unsafe.Add(a, uint32(aX)))
	bQ = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if uint32(bQ) <= 11 {
		goto B
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E == 0 {
		goto k
	}
	aa = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ab = (0-aa)&7 + aa
	ac = ab + 12
	bS = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if base.B2i32(uint32(bS) < uint32(ac))|base.B2i32(uint32(ac) < uint32(aa)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = ac
	if ab != 0 {
		k = ab
		goto C
	}
k:
	m.StepsLeft = b - 1
	bT = Fn2611(m, D, 12)
	a = m.M
	b = m.StepsLeft
	ad = bT
D:
	if ad == 0 {
		goto E
	}
	k = ad
C:
	bU = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	ae = *(*int32)(unsafe.Add(a, uint32(i+-52)))
	af = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = af
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(k))) = af
	if af < ae {
		goto F
	}
	aY = 0
G:
	*(*int32)(unsafe.Add(a, uint32(k))) = aY
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int64)(unsafe.Add(a, uint32(d)+20)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bX
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i + -36
	aZ = 0
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if bY != 1 {
		av = aZ
		aw = k
		goto l
	}
	u = aZ
	e = k
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	switch bZ - 124 {
	case 0:
		goto I
	case 1:
		av = u
		aw = e
		goto l
	default:
	}
	m.StepsLeft = b - 1
	c = Fn4271(m, l1)
	a = m.M
	b = m.StepsLeft
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cd != 0 {
		bx = 0
		goto J
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if ce&1 != 0 {
		goto K
	}
	aq = c
L:
	ar = *(*int32)(unsafe.Add(a, uint32(e)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if ar < bl {
		goto M
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bm = 1
	bn = bl<<(uint(bm)%32) | bm
	m.StepsLeft = b - 1
	as = Fn11164(m, cq, bn, 2, 1073741823)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if 0 < at {
		goto N
	}
	au = at
O:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bn
	*(*int32)(unsafe.Add(a, uint32(e))) = as
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = au + 1
	*(*int32)(unsafe.Add(a, uint32(as+au<<2))) = aq
	l = u
	n = e
b:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+64)))
	if ct != 0 {
		u = l
		e = n
		goto H
	}
	av = l
	aw = n
l:
	cu = *(*int32)(unsafe.Add(a, uint32(aw+8)))
	A = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	N = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if A < N {
		goto P
	}
	cA = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(cA)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = N + 1
h:
	bx = (av | base.B2i32(cu != 1)) & 1
J:
	cB = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+1)) = uint8(cB)
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(bx)
	goto a
Q:
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = f + 1
	goto e
R:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	aU = 0
	X = 1
	B = j + X
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(aV+j<<(uint(X)%32)))))
	if base.B2i32((bN|base.B2i32(bO&144 != aU))&X == aU)|base.B2i32(f <= B)|base.B2i32(C&64512 != 55296) != 0 {
		Y = B
		Z = C
		goto m
	}
	aW = int32(*(*uint16)(unsafe.Add(a, uint32(aV+B<<1))))
	if aW&64512 != 56320 {
		Y = B
		Z = C
		goto m
	}
	Y = j + 2
	Z = C<<10 + aW - 56613888
m:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = Z
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = Y
	goto e
w:
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	bB = base.B2i32(uint32(aH) <= uint32(d))
	if bB == 0 {
		goto S
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	q = int32(*(*uint16)(unsafe.Add(a, uint32(aN+p<<1))))
	r = S + 2
	if f <= r {
		s = q
		t = r
		goto i
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	aO = 0
	if base.B2i32((bE|base.B2i32(bF&144 != aO))&1 == aO)|base.B2i32(q&64512 != 55296) != 0 {
		s = q
		t = r
		goto i
	}
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(aN+r<<1))))
	if aP&64512 != 56320 {
		s = q
		t = r
		goto i
	}
	s = q<<10 + aP - 56613888
	t = S + 3
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = t
	T = s
	j = t
T:
	if T != 123 {
		W = T
		aQ = j
		goto y
	}
	if f <= j {
		goto Q
	}
	if uint32(aH) <= uint32(d) {
		goto R
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bG != 0 {
		goto e
	}
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bH)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	U = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = U
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(U)
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = j - U
	goto e
S:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if bC == 1 {
		goto U
	}
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aI
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	aK = -1
	if 65535 < uint32(aJ) {
		goto V
	}
	aL = aK
W:
	if aJ == 2097152 {
		goto X
	}
	aM = aL
Y:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aM + p
	V = f
	goto x
U:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	T = bD
	j = p
	goto T
V:
	aL = -2
	goto W
X:
	aM = aK
	goto Y
z:
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(bK)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = f
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = 8
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bL)
	aR = -1
	if 65535 < uint32(W) {
		goto Z
	}
	aS = aR
aa:
	if W == 2097152 {
		goto ab
	}
	aT = aS
ac:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = aT + aQ
	goto A
Z:
	aS = -2
	goto aa
ab:
	aT = aR
	goto ac
E:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	m.StepsLeft = b - 1
	bR = Fn2612(m, D, 12)
	a = m.M
	b = m.StepsLeft
	ad = bR
	goto D
F:
	m.StepsLeft = b - 1
	bV = Fn3989(m, bU, ae)
	a = m.M
	b = m.StepsLeft
	aY = bV
	goto G
I:
	b0 = *(*int32)(unsafe.Add(a, uint32(e+8)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = a0
	F = *(*int32)(unsafe.Add(a, uint32(a0)))
	b1 = *(*int32)(unsafe.Add(a, uint32(F)+32))
	if uint32(b1) <= 11 {
		goto ad
	}
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if G == 0 {
		goto n
	}
	ag = *(*int32)(unsafe.Add(a, uint32(G)+4))
	ah = (0-ag)&7 + ag
	ai = ah + 12
	b3 = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if base.B2i32(uint32(b3) < uint32(ai))|base.B2i32(uint32(ai) < uint32(ag)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ai
	if ah != 0 {
		g = ah
		goto ae
	}
n:
	m.StepsLeft = b - 1
	b4 = Fn2611(m, F, 12)
	a = m.M
	b = m.StepsLeft
	aj = b4
af:
	if aj == 0 {
		goto ag
	}
	g = aj
ae:
	b5 = *(*int32)(unsafe.Add(a, uint32(i+-56)))
	ak = *(*int32)(unsafe.Add(a, uint32(i+-4)))
	al = 0
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(g))) = al
	if al < ak {
		goto ah
	}
	a1 = 0
ai:
	*(*int32)(unsafe.Add(a, uint32(g))) = a1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	H = u | base.B2i32(b0 != 1)
	v = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	I = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if v < I {
		goto aj
	}
	cc = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(cc)
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = I + 1
	l = H
	n = g
	goto b
ag:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	b2 = Fn2612(m, F, 12)
	a = m.M
	b = m.StepsLeft
	aj = b2
	goto af
ah:
	m.StepsLeft = b - 1
	b6 = Fn3989(m, b5, ak)
	a = m.M
	b = m.StepsLeft
	a1 = b6
	goto ai
aj:
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(d) < uint32(b7) {
		goto ak
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	a7 = 0
	am = 1
	J = v + am
	a8 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	K = int32(*(*uint16)(unsafe.Add(a, uint32(a8+v<<(uint(am)%32)))))
	if base.B2i32((ca|base.B2i32(cb&144 != a7))&am == a7)|base.B2i32(I <= J)|base.B2i32(K&64512 != 55296) != 0 {
		an = J
		ao = K
		goto o
	}
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(a8+J<<1))))
	if a9&64512 != 56320 {
		an = J
		ao = K
		goto o
	}
	an = v + 2
	ao = K<<10 + a9 - 56613888
o:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = an
	l = H
	n = g
	goto b
ak:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if b8 != 0 {
		l = H
		n = g
		goto b
	}
	a2 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a2
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(a2)
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(b9)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = I
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	a4 = -1
	if 65535 < uint32(a3) {
		goto al
	}
	a5 = a4
am:
	if a3 == 2097152 {
		goto an
	}
	a6 = a5
ao:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = a6 + v
	l = H
	n = g
	goto b
al:
	a5 = -2
	goto am
an:
	a6 = a4
	goto ao
K:
	if uint32(c) <= 55295 {
		goto ap
	}
	if uint32(c) <= 65535 {
		goto aq
	}
	if 1114111 < uint32(c) {
		w = 3596
		goto f
	}
	if 919551 < uint32(c) {
		w = 13540
		goto f
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>10)&4194302)+uint32(_consts[70]))))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&126+ch<<1)+uint32(_consts[71]))))
	w = c&31 + ci<<2
f:
	x = int32(*(*uint16)(unsafe.Add(a, uint32(w<<1)+uint32(_consts[71]))))
	if x&8 == 0 {
		goto ar
	}
	bb = int32(uint32(x)>>3) & 8190
	bc = int32(*(*int16)(unsafe.Add(a, uint32(bb)+uint32(_consts[72]))))
	if 0 <= bc {
		goto as
	}
	if c == 73 {
		goto at
	}
	if c == 304 {
		y = c
		goto c
	}
as:
	h = bc & 65535
	if h&512 != 0 {
		y = c
		goto c
	}
	L = bb + 25593970
	if h&16 != 0 {
		goto au
	}
	bd = 0
av:
	if bd == 0 {
		goto aw
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(h&15)+uint32(_consts[73]))))
	bf = 0
	if h&256 == bf {
		goto ax
	}
	bg = L + be<<2
	ck = int32(*(*uint16)(unsafe.Add(a, uint32(bg))))
	cl = int32(*(*uint16)(unsafe.Add(a, uint32(bg)+2)))
	ap = ck<<16 | cl
ay:
	if h&1024 != 0 {
		goto az
	}
	bh = ap
aA:
	z = c + bh
g:
	aq = z
	goto L
c:
	z = y
	goto g
ap:
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454)+uint32(_consts[71]))))
	w = c&31 + cf<<2
	goto f
aq:
	if uint32(c) < 56320 {
		goto aB
	}
	ba = 0
aC:
	cg = int32(*(*uint16)(unsafe.Add(a, uint32(int32(uint32(c)>>4)&268435454+ba)+uint32(_consts[71]))))
	w = c&31 + cg<<2
	goto f
aB:
	ba = 640
	goto aC
ar:
	if x&2 == 0 {
		y = c
		goto c
	}
	z = c + base.I32_extend16_s(x)>>7
	goto g
at:
	z = 105
	goto g
p:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(int32(int64(int32(-1)<<(uint(bi)%32))^int64(int32(-1)))&h)+uint32(_consts[73]))))
	if h&256 == 0 {
		goto aD
	}
	bk = L + bj<<2
	cn = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	co = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+2)))
	y = cn<<16 | co
	goto c
aE:
	if h&1 == 0 {
		y = c
		goto c
	}
	bi = 0
	goto p
au:
	bd = x & 2
	goto av
aw:
	if h&2 == 0 {
		goto aE
	}
	bi = 1
	goto p
ax:
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(L+be<<1))))
	ap = cj
	goto ay
az:
	bh = bf - ap
	goto aA
aD:
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(L+bj<<1))))
	z = cm
	goto g
M:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ar + 1
	cp = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(cp+ar<<2))) = aq
	l = u
	n = e
	goto b
N:
	bo = at << 2
	if bo != 0 {
		goto aF
	}
aG:
	cs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	au = cs
	goto O
aF:
	cr = *(*int32)(unsafe.Add(a, uint32(e)))
	base.MemoryCopy(m, as, cr, bo)
	goto aG
P:
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+72))
	if uint32(d) < uint32(cv) {
		goto aH
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	bu = 0
	ax = 1
	O = A + ax
	bv = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	P = int32(*(*uint16)(unsafe.Add(a, uint32(bv+A<<(uint(ax)%32)))))
	if base.B2i32((cy|base.B2i32(cz&144 != bu))&ax == bu)|base.B2i32(N <= O)|base.B2i32(P&64512 != 55296) != 0 {
		ay = P
		az = O
		goto q
	}
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(bv+O<<1))))
	if bw&64512 != 56320 {
		ay = P
		az = O
		goto q
	}
	ay = P<<10 + bw - 56613888
	az = A + 2
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = ay
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = az
	goto h
aH:
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+69)))
	if cw != 0 {
		goto h
	}
	bp = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bp
	*(*uint8)(unsafe.Add(a, uint32(l1)+69)) = uint8(bp)
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+64)) = uint8(cx)
	*(*int32)(unsafe.Add(a, uint32(l1)+44)) = N
	bq = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = 2097152
	br = -1
	if 65535 < uint32(bq) {
		goto aI
	}
	bs = br
aJ:
	if bq == 2097152 {
		goto aK
	}
	bt = bs
aL:
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = bt + A
	goto h
aI:
	bs = -2
	goto aJ
aK:
	bt = br
	goto aL
v:
	cE = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cE)
	goto a
u:
	cJ = 256
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(cJ)
	goto a
}
func Fn4344(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, d, iO, c, iP, dZ, iQ, d0, iR, iS, iT, d1, iU, d2, iV, iW int32
	var i, iX, B, d3, bF, d4, d5, d6, d7, bG, d8, d9, iY, iZ, ea, eb int32
	var bH, ec, ed, ee, ef, i0, eg, aY, ai, h, eh, ei, i1, bI, bJ, ej int32
	var aZ, ek, i2, i3, el, em, en, eo, ep, bK, eq, er, P, i4, aj, es int32
	var et, a0, eu, bL, bM, ev, ew, ex, ey, ay, i5, i6, i7, bN, bO, bP int32
	var ez, eA, eB, bQ, eC, bR, eD, eE, eF, eG, eH, eI, bS, bT, bU, eJ int32
	var az, i8, i9, ja, bV, bW, bX, eK, eL, eM, bY, eN, bZ, eO, eP, eQ int32
	var eR, b0, s, aA, jb, jc, eS, jd, je, jf, jg, jh, ji, jj, eT, jk int32
	var eU, eV, eW, jl, jm, eX, jn, eY, eZ, b1, b2, jo, x, jp, e0, b3 int32
	var e1, e2, e3, b4, jq, jr, e4, js, jt, e5, ju, jv, jw, jx, e6, b5 int32
	var jy, jz, jA, e7, jB, Q, C, jC, e8, ak, D, t, e9, jD, fa, fb int32
	var al, b6, a1, jE, jF, jG, jH, b7, b8, fc, b9, ca, fd, jI, fe, ff int32
	var fg, jJ, jK, fh, fi, k, a2, fj, cb, fk, cc, fl, fm, cd, a3, jL int32
	var jM, jN, ce, cf, cg, fn, fo, fp, ch, fq, ci, jO, fr, cj, fs, ck int32
	var cl, ft, fu, fv, jP, am, cm, cn, co, cp, fw, fx, cq, a4, jQ, jR int32
	var jS, cr, cs, ct, fy, fz, fA, cu, fB, cv, fC, aB, an, jT, cw, jU int32
	var cx, jV, jW, jX, p, f, fD, R, fE, a5, a6, jY, jZ, fF, j0, fG int32
	var fH, cy, cz, fI, cA, fJ, fK, fL, cB, fM, fN, fO, cC, fP, cD, cE int32
	var fQ, j1, fR, j2, cF, fS, fT, fU, j3, fV, fW, cG, cH, fX, cI, fY int32
	var fZ, f0, cJ, f1, f2, f3, cK, f4, cL, cM, f5, j4, E, S, T, j5 int32
	var U, j6, j7, F, f6, f7, j8, a7, f8, j9, a8, aC, f9, ka, kb, ga int32
	var gb, gc, kc, gd, kd, ge, gf, ke, a9, ba, e, kf, kg, cN, ao, kh int32
	var ki, aD, kj, gg, kk, kl, gh, gi, gj, gk, km, gl, V, bb, gm, j int32
	var q, u, aE, W, aF, X, aG, aH, gn, Y, Z, G, aa, kn, ko, gp int32
	var kp, kq, bc, H, kr, ap, cO, cP, cQ, cR, gq, gr, ks, gs, gt, aI int32
	var kt, cS, ku, kv, kw, kx, ky, gu, kz, kA, gv, kB, kC, bd, I, kD int32
	var aq, cT, cU, cV, cW, gw, gx, kE, gy, gz, aJ, kF, cX, kG, kH, kI int32
	var kJ, kK, kL, kM, kN, be, gA, gB, gC, ar, kO, as, cY, cZ, c0, c1 int32
	var gD, gE, kP, gF, gG, aK, c2, kQ, kR, kS, bf, gH, gI, gJ, at, kT int32
	var au, c3, c4, c5, c6, gK, gL, kU, gM, gN, aL, kV, kW, gO, kX, bg int32
	var c7, c8, gP, kY, kZ, c9, gQ, ab, ac, J, ad, y, K, ae, af, gR int32
	var gS, aM, da, aN, gT, k0, gU, gV, k1, k2, db, gW, gX, gY, bh, gZ int32
	var bi, g0, g1, g2, g3, k3, dc, g4, g5, k4, g6, k5, k6, k7, g7, g8 int32
	var g9, ha, k8, hb, k9, hc, hd, aO, la, lb, lc, ld, le, lf, he, lg int32
	var lh, li, dd, lj, de, hf, df, lk, dg, hg, ll, hh, hi, lm, ln, lo int32
	var dh, lp, di, hj, dj, lq, dk, hk, g, lr, ls, lt, lu, lv, lw, dl int32
	var bj, lx, bk, ly, lz, lA, hl, lB, hm, hn, lC, dm, r, dn, lD, lE int32
	var ho, lF, lG, lH, hp, lI, lJ, lK, lL, lM, hq, lN, hr, hs, ht, lO int32
	var lP, hu, lQ, hv, hw, do, dp, lR, z, lS, hx, dq, hy, hz, hA, dr int32
	var lT, lU, hB, lV, lW, hC, lX, lY, lZ, l8, hD, ds, l9, ma, mb, hE int32
	var mc, md, me, dt, v, aP, mf, mg, hF, mh, mi, mj, mk, ml, mm, mn int32
	var mo, hG, mp, hH, hI, hJ, mq, mr, hK, ms, hL, hM, du, dv, mt, A int32
	var mu, hN, dw, hO, hP, hQ, dx, mv, mw, hR, mx, my, hS, mz, mA, mB int32
	var mC, hT, dy, mD, mE, mF, hU, mG, bl, mH, hV, mI, hW, dz, mJ, mK int32
	var mL, dA, dB, mM, mN, bm, hX, mO, dC, hY, mP, hZ, mQ, mR, h0, mS int32
	var h1, h2, h3, dD, h4, h5, h6, h7, h8, mT, mU, mV, dE, h9, bn, mW int32
	var mX, bo, dF, ia, ib, dG, dH, mY, mZ, n, m0, ic, dI, m1, id, m2 int32
	var m3, bp, o, ie, dJ, w, m4, L, dK, dL, dM, m5, av, dN, dO, ig int32
	var ih, ii, m6, m7, m8, ij, ik, aQ, m9, na, nb, nc, nd, ne, il, nf int32
	var ng, dP, im, nh, in, dQ, ni, bq, nj, nk, nl, nm, nn, io, ip, aR int32
	var no, np, nq, nr, ns, nt, iq, nu, nv, ir, aS, aw, aT, is, br, dR int32
	var it, nw, iu, ax, iv, bs, bt, nx, dS, iw, ny, nz, bu, bv, aU, ix int32
	var nA, nB, nC, dT, nD, nE, nF, nG, iy, dU, nH, l, iz, nI, bw, nJ int32
	var bx, nK, by, nL int32
	var bz, nM, nN, nO, dV, dW, nP, nQ, bA, aV, nR, iA, bB, bC, dX, nS int64
	var bD, bE, iB, iC, nT, iD, nU, dY, aW, aX, iE, iF, iG, iH, nV, iI int64
	var nW, iJ, N, ag, iK, nX, iL, nY, iM, nZ, iN, n0, O, n1 int64
	_, _, _, _, _, _, _ = jy, kr, kD, kO, kT, l9, mD
	ah = l2
	d = 0
	iO = m.G0
	c = iO - 2864
	m.G0 = c
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+272)))
	if iP == 1 {
		goto aa
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+60)))
	if iT == 0 {
		goto ab
	}
	i = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if i != 0 {
		goto ac
	}
B:
	iz = 0
	nI = m.G0
	bw = nI - 16
	m.G0 = bw
	*(*int32)(unsafe.Add(a, uint32(bw)+4)) = iz
	*(*int32)(unsafe.Add(a, uint32(bw))) = iz
	m.StepsLeft = b - 1
	nJ = Fn10873(m, 8584077, bw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[38])) = nJ
	base.Wasm_trap_unreachable()
	for {
	}
k:
	nK = m.G0
	by = nK - 16
	m.G0 = by
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(by))) = bx
	m.StepsLeft = b - 1
	nL = Fn10873(m, 8584077, by)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[38])) = nL
	base.Wasm_trap_unreachable()
	for {
	}
r:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 2864
	m.StepsLeft = b
	return l
aa:
	dZ = 2
	iQ = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d0 = *(*int32)(unsafe.Add(a, uint32(iQ)+84))
	if d0 == 0 {
		l = dZ
		goto b
	}
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+72))
	m.StepsLeft = b - 1
	m.T0[d0].(func(*base.Module, int32, int32))(m, iS, 5)
	a = m.M
	b = m.StepsLeft
	l = dZ
	goto b
ab:
	d1 = 3
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	d2 = *(*int32)(unsafe.Add(a, uint32(iU)+84))
	if d2 == 0 {
		l = d1
		goto b
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iW = *(*int32)(unsafe.Add(a, uint32(iV)+72))
	m.StepsLeft = b - 1
	m.T0[d2].(func(*base.Module, int32, int32))(m, iW, 6)
	a = m.M
	b = m.StepsLeft
	l = d1
	goto b
C:
	h = *(*int32)(unsafe.Add(a, uint32(iX)+2308))
	if uint32(i) <= uint32(ai) {
		bK = aY
		goto D
	}
	eh = 1
	ei = ai + eh
	if (i-ai)&eh != 0 {
		goto ad
	}
	bI = aY
	bJ = ai
ae:
	if ei == i {
		bK = bI
		goto D
	}
	ej = bI
	aZ = bJ + B
	ek = i - bJ
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+1))))
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	el = 5
	em = -1640531527
	en = (i2 ^ base.I32_rotl((i3^base.I32_rotl(ej, el))*em, el)) * em
	eo = 2
	ep = ek - eo
	if ep != 0 {
		ej = en
		aZ = aZ + eo
		ek = ep
		goto af
	}
	bK = en
D:
	eq = 5
	er = base.I32_rotl((base.I32_rotl(bK, eq)^ah)*-1640531527, eq)
	P = 0
	i4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if i4 == P {
		Q = P
		C = P
		goto f
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+8))
	es = -2
	et = er * -480352335
	if uint32(et) <= 1 {
		goto ag
	}
	a0 = et & es
ah:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	bL = int32(uint32(a0) >> (uint(eu) % 32))
	bM = *(*int32)(unsafe.Add(a, uint32(aj+bL<<2)))
	if bM == 0 {
		Q = P
		C = 0
		goto f
	}
	ev = 32 - eu
	ew = int32(1) << (uint(ev) % 32)
	if bM&-2 != a0 {
		goto l
	}
	if aj != 0 {
		goto ai
	}
	ex = 0
aj:
	ey = aj + ex<<2 + bL<<3
	ay = *(*int32)(unsafe.Add(a, uint32(ey)))
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+4)))
	if i5 != ah {
		goto l
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+5)))
	if i6 != 0 {
		goto l
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(ay)))
	if i7 != i {
		goto l
	}
	bN = 0
	if i == bN {
		bR = bN
		goto E
	}
	bO = ay + 8
	bP = B
	ez = i
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(bP))))
	if eA == eB {
		goto al
	}
	bR = eA - eB
E:
	if bR == 0 {
		eQ = ay
		eR = bM
		b0 = ey
		goto F
	}
l:
	eD = 0
	eE = -1
	eF = int32(int64(eE<<(uint(ev)%32)) ^ int64(eE))
	eG = eF & (bL + 1)
	eH = *(*int32)(unsafe.Add(a, uint32(aj+eG<<2)))
	if eH == eD {
		Q = P
		C = eD
		goto f
	}
	eI = 2
	bS = eI
	bT = eG
	bU = eH
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bU&-2 != a0 {
		goto m
	}
	eJ = aj + ew<<(uint(eI)%32) + bT<<3
	az = *(*int32)(unsafe.Add(a, uint32(eJ)))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if i8 != ah {
		goto m
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(az)+5)))
	if i9 != 0 {
		goto m
	}
	ja = *(*int32)(unsafe.Add(a, uint32(az)))
	if ja != i {
		goto m
	}
	bV = 0
	if i == bV {
		bZ = bV
		goto G
	}
	bW = az + 8
	bX = B
	eK = i
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bX))))
	if eL == eM {
		goto ao
	}
	bZ = eL - eM
G:
	if bZ == 0 {
		eQ = az
		eR = bU
		b0 = eJ
		goto F
	}
m:
	eO = (bS + bT) & eF
	eP = *(*int32)(unsafe.Add(a, uint32(aj+eO<<2)))
	if eP != 0 {
		bS = bS + 1
		bT = eO
		bU = eP
		goto am
	}
	Q = P
	C = 0
f:
	if C == 0 {
		goto ap
	}
aq:
	if Q != 0 {
		U = Q
		goto H
	}
	e8 = 3
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	D = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	m.StepsLeft = b - 1
	t = Fn1061(m, ak+D+9)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		l = e8
		goto b
	}
	if D != 0 {
		goto ar
	}
	goto B
I:
	aY = eg
	ai = (bF-1)&-4 + 4
	goto C
J:
	i0 = *(*int32)(unsafe.Add(a, uint32(ef+B)))
	eg = (i0 ^ base.I32_rotl(ee, int32(5))) * -1640531527
	goto I
as:
	if d6&d5 == 0 {
		eg = bH
		goto I
	}
	ee = bH
	ef = ec
	goto J
ac:
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	B = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	d3 = 0
	bF = i & -4
	if bF == d3 {
		aY = d
		ai = d3
		goto C
	}
	d4 = int32(uint32(bF-1) >> 2)
	if d4 == 0 {
		ee = d
		ef = d
		goto J
	}
	d5 = 1
	d6 = d4 + d5
	d7 = d
	bG = d
	d8 = d6 & 2147483646
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d9 = bG + B
	iY = *(*int32)(unsafe.Add(a, uint32(d9+4)))
	iZ = *(*int32)(unsafe.Add(a, uint32(d9)))
	ea = 5
	eb = -1640531527
	bH = (iY ^ base.I32_rotl((iZ^base.I32_rotl(d7, ea))*eb, ea)) * eb
	ec = bG + 8
	ed = d8 - 2
	if ed != 0 {
		d7 = bH
		bG = ec
		d8 = ed
		goto at
	}
	goto as
ad:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(ai+B))))
	bI = (i1 ^ base.I32_rotl(aY, int32(5))) * -1640531527
	bJ = ei
	goto ae
au:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
n:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	l = e8
	goto b
H:
	j6 = *(*int32)(unsafe.Add(a, uint32(l4)+84))
	j7 = base.I32_div_s(l5-(j6+l4), int32(5))
	F = l4 + j7 + 108
	if l6 != 1 {
		goto s
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(F)))
	if l5 != f6 {
		goto av
	}
aw:
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+16)))
	if ke&64 == 0 {
		goto s
	}
	a9 = 0
	ba = m.G0
	e = ba + -64
	m.G0 = e
	kf = *(*int32)(unsafe.Add(a, uint32(l4)+84))
	kg = base.I32_div_s(l5-(kf+l4), int32(5))
	cN = l4 + kg + 108
	ao = *(*int32)(unsafe.Add(a, uint32(cN)))
	if ao == l5 {
		dl = d
		goto t
	}
	kh = *(*int32)(unsafe.Add(a, uint32(ao)+12))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(kh)+9)))
	if ki != 1 {
		dl = d
		goto t
	}
	aD = *(*int32)(unsafe.Add(a, uint32(ao)+16))
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+6)))
	gg = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = gg
	dY = -523986010112
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = dY
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = kk
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = gg
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = dY
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ba + -32
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ba + -16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ba + -44
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = kl
	gh = *(*int32)(unsafe.Add(a, uint32(l1)+20))
	if gh != 0 {
		goto ax
	}
	goto B
d:
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(E))) = t
	j5 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = j5 + 1
	U = t
	goto H
ay:
	fR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	j2 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	cF = 32 - base.I32_wrap_i64(bE)&255
	if uint32(fR+j2) < uint32(int32(uint32(int32(3)<<(uint(cF)%32))>>2)) {
		E = a5
		S = a6
		T = k
		goto d
	}
	fS = 2
	fT = int32(1) << (uint(cF) % 32)
	if uint32(fR) < uint32(int32(uint32(fT)>>(uint(fS)%32))) {
		goto az
	}
	fU = fT
aA:
	m.StepsLeft = b - 1
	j3 = Fn4345(m, h, fU)
	a = m.M
	b = m.StepsLeft
	switch j3 - 1 {
	case 0:
		goto aB
	case 1:
		goto n
	default:
		E = a5
		S = a6
		T = k
		goto d
	}
K:
	m.StepsLeft = b - 1
	j0 = Fn4345(m, h, int32(1)<<(uint(32-base.I32_wrap_i64(iB)&255)%32))
	a = m.M
	b = m.StepsLeft
	if j0 == 2 {
		goto n
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	fH = 32 - fG
	cy = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cz = int32(uint32(k) >> (uint(fG) % 32))
	fI = 2
	cA = cy + cz<<(uint(fI)%32)
	fJ = *(*int32)(unsafe.Add(a, uint32(cA)))
	if uint32(fJ) < uint32(fI) {
		goto aC
	}
	fL = -1
	cB = 1
	fM = fJ
	fN = cA
	fO = cz
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = 1
	*(*int32)(unsafe.Add(a, uint32(fN))) = fM | cC
	fP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cD = (cB + fO) & int32(int64(fL<<(uint(fH)%32))^int64(fL))
	cE = fP + cD<<2
	fQ = *(*int32)(unsafe.Add(a, uint32(cE)))
	if uint32(cC) < uint32(fQ) {
		cB = cB + cC
		fM = fQ
		fN = cE
		fO = cD
		goto aD
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	E = fP + int32(1)<<(uint(32-j1)%32)<<2 + cD<<3
	S = cE
	T = k
	goto d
u:
	if k == 0 {
		goto n
	}
	a5 = base.I32_wrap_i64(bD)
	if a5 == 0 {
		iB = bE
		goto K
	}
	a6 = base.I32_wrap_i64(int64(uint64(bD) >> 32))
	jY = *(*int32)(unsafe.Add(a, uint32(a6)))
	if jY != 1 {
		goto ay
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(h)+16))
	fF = 1
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = jZ - fF
	E = a5
	S = a6
	T = k | fF
	goto d
aE:
	if k == 0 {
		goto n
	}
	nS = *(*int64)(unsafe.Add(a, uint32(h)))
	iB = nS
	goto K
aF:
	aB = l0 + 1044
	*(*int32)(unsafe.Add(a, uint32(c)+2840)) = aB
	an = c + 2844
	iA = 0
	*(*int64)(unsafe.Add(a, uint32(an))) = iA
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = iA
	jT = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	*(*int32)(unsafe.Add(a, uint32(aB)+24)) = jT + 1
	cw = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if cw != 0 {
		goto aG
	}
aH:
	cx = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	if cx != 0 {
		goto aI
	}
aJ:
	jW = m.G1
	*(*int32)(unsafe.Add(a, uint32(jW+164))) = c + 2832
	*(*int32)(unsafe.Add(a, uint32(c)+2832)) = l0
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+2836)) = jX
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = l0
	p = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+64)) = uint8(p)
	f = c + 80
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = p
	*(*int64)(unsafe.Add(a, uint32(f))) = 28
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = p
	fD = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(fD)
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = p
	bB = 4
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = bB
	bC = 0
	*(*int64)(unsafe.Add(a, uint32(f)+84)) = bC
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+64)) = bC
	*(*int64)(unsafe.Add(a, uint32(f)+56)) = 27
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = bB
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 4
	m.StepsLeft = b - 1
	Fn4371(m, c+176)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+776)) = p
	dX = 8
	*(*int64)(unsafe.Add(a, uint32(f)+768)) = dX
	*(*int32)(unsafe.Add(a, uint32(f)+788)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+800)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+780)) = 16
	*(*int32)(unsafe.Add(a, uint32(f)+812)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+792)) = dX
	*(*int32)(unsafe.Add(a, uint32(f)+824)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+804)) = bB
	*(*int32)(unsafe.Add(a, uint32(f)+836)) = p
	*(*int64)(unsafe.Add(a, uint32(f)+816)) = bB
	*(*uint16)(unsafe.Add(a, uint32(f)+840)) = uint16(fD)
	*(*int64)(unsafe.Add(a, uint32(f)+828)) = dX
	R = c + 924
	*(*int64)(unsafe.Add(a, uint32(R)+460)) = bC
	*(*int64)(unsafe.Add(a, uint32(R)+4)) = 68719476736
	*(*int64)(unsafe.Add(a, uint32(R)+468)) = bC
	*(*int32)(unsafe.Add(a, uint32(R))) = c + 936
	fE = c + 1404
	*(*int32)(unsafe.Add(a, uint32(R)+484)) = fE
	*(*int32)(unsafe.Add(a, uint32(R)+480)) = fE
	*(*int32)(unsafe.Add(a, uint32(R)+476)) = c + 1396
	*(*int32)(unsafe.Add(a, _consts[38])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	a0 = es
	goto ah
F:
	if uint32(eR) < 2 {
		Q = P
		C = 0
		goto f
	}
	s = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if s == 0 {
		goto g
	}
	aA = s & -1048576
	jb = *(*int32)(unsafe.Add(a, uint32(aA)))
	if jb == 0 {
		goto aK
	}
	jc = *(*int32)(unsafe.Add(a, uint32(s-8)))
	eS = jc & -4
aL:
	jd = *(*int32)(unsafe.Add(a, uint32(eS)))
	je = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(jd)+8))))
	if je != 0 {
		goto aM
	}
	eT = aA - -64
	jk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eT+int32(uint32(s)>>6)&16380-256)))))
	eU = int32(uint32(s) >> 3)
	if int32(uint32(jk)>>(uint(eU)%32))&1 != 0 {
		goto g
	}
	eV = 1
	eW = eU&131071 + eV
	jl = 0
	jm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eT+int32(uint32(eW)>>3)&32764-256)))))
	if int32(uint32(jm)>>(uint(eW)%32))&eV == jl {
		goto g
	}
	eX = 7
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	eY = *(*int32)(unsafe.Add(a, uint32(jn<<2)+uint32(_consts[45])))
	if uint32(eX) <= uint32(eY) {
		goto aN
	}
	eZ = eY
aO:
	b1 = s | eZ
	b2 = 0
	jo = m.G0
	x = jo - 16
	m.G0 = x
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(b2)
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(b2)
	jp = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(jp+172)))
	if e0 != 0 {
		goto aP
	}
	e3 = b2
aQ:
	b4 = b1 & -1048576
	jq = *(*int32)(unsafe.Add(a, uint32(b4)))
	if jq == 0 {
		goto aR
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b1&-8-8)))
	e4 = jr & -4
aS:
	js = *(*int32)(unsafe.Add(a, uint32(e4)))
	jt = *(*int32)(unsafe.Add(a, uint32(js)+12))
	if jt != 1 {
		goto aT
	}
	e6 = e3
aU:
	if e6 == 0 {
		goto L
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if b5 == 0 {
		goto L
	}
	jy = 8
	jz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b5)+8))))
	jA = jz - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b5)+8)), uint32(jA))
L:
	m.G0 = x + 16
g:
	jB = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	Q = eQ
	C = jB
	goto f
ai:
	ex = ew
	goto aj
al:
	bQ = 1
	eC = ez - bQ
	if eC != 0 {
		bO = bO + bQ
		bP = bP + bQ
		ez = eC
		goto ak
	}
	bR = bN
	goto E
ao:
	bY = 1
	eN = eK - bY
	if eN != 0 {
		bW = bW + bY
		bX = bX + bY
		eK = eN
		goto an
	}
	bZ = bV
	goto G
aK:
	eS = aA + 32
	goto aL
aM:
	jf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aA+int32(uint32(s)>>6)&16380-192)))))
	if int32(uint32(jf)>>(uint(int32(uint32(s)>>3))%32))&1 != 0 {
		goto g
	}
	jg = *(*int32)(unsafe.Add(a, uint32(aA)+32))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+4))
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(s&-4096)+4)))
	jj = *(*int32)(unsafe.Add(a, uint32(ji<<2)+uint32(_consts[45])))
	m.StepsLeft = b - 1
	Fn3508(m, jh, s, jj)
	a = m.M
	b = m.StepsLeft
	goto g
aN:
	eZ = eX
	goto aO
aP:
	b3 = *(*int32)(unsafe.Add(a, uint32(e0)+76))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = b3
	if b3 != 0 {
		goto aV
	}
aW:
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(e2)
	e3 = e2
	goto aQ
aV:
	e1 = 0
	m.StepsLeft = b - 1
	Fn1154(m, b3, 8495374, e1, x+8, 31, e1)
	a = m.M
	b = m.StepsLeft
	goto aW
aX:
	e7 = 0
	m.StepsLeft = b - 1
	Fn10874(m, e7, e7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	e4 = b4 + 32
	goto aS
aT:
	e5 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	ju = *(*int32)(unsafe.Add(a, uint32(e5)+3444))
	if ju == 0 {
		goto aX
	}
	jv = *(*int32)(unsafe.Add(a, uint32(e5)+3440))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)))
	m.StepsLeft = b - 1
	Fn3524(m, jw, b1)
	a = m.M
	b = m.StepsLeft
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	e6 = jx
	goto aU
ap:
	jC = int32(*(*uint8)(unsafe.Add(a, _consts[74])))
	if jC&1 == 0 {
		goto aF
	}
	goto aq
ar:
	e9 = t + 8
	if D != 0 {
		goto aY
	}
aZ:
	if ak == 0 {
		goto M
	}
	fa = ak & 3
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	if 4 <= uint32(ak) {
		goto a0
	}
	b8 = d
a1:
	fc = 8
	b9 = b8<<4 + fb + fc
	ca = b8 + D + t + fc
	fd = fa
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	*(*uint8)(unsafe.Add(a, uint32(ca))) = uint8(jI)
	fe = 1
	ff = fd - fe
	if ff != 0 {
		b9 = b9 + 16
		ca = ca + fe
		fd = ff
		goto a2
	}
M:
	fg = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+7)) = uint8(fg)
	jJ = 6144
	*(*uint16)(unsafe.Add(a, uint32(t)+5)) = uint16(jJ)
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(ah)
	*(*int32)(unsafe.Add(a, uint32(t))) = D
	jK = 17
	*(*uint8)(unsafe.Add(a, uint32(e9+D+ak))) = uint8(jK)
	fh = -2
	fi = er * -480352335
	if uint32(fi) <= uint32(fg) {
		goto a3
	}
	k = fi & fh
a4:
	a2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if a2 == 0 {
		goto aE
	}
	bz = *(*int64)(unsafe.Add(a, uint32(h)))
	fj = base.I32_wrap_i64(bz) & 255
	cb = int32(uint32(k) >> (uint(fj) % 32))
	fk = 2
	cc = a2 + cb<<(uint(fk)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cc
	fl = 32 - fj
	fm = a2 + int32(1)<<(uint(fl)%32)<<(uint(fk)%32) + cb<<3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fm
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cd == 0 {
		goto a5
	}
	if cd&-2 != k {
		goto h
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(fm)))
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+4)))
	if jL != ah {
		goto h
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+5)))
	if jM != 0 {
		goto h
	}
	jN = *(*int32)(unsafe.Add(a, uint32(a3)))
	if jN != i {
		goto h
	}
	ce = 0
	if i == ce {
		ci = ce
		goto N
	}
	cf = a3 + 8
	cg = B
	fn = i
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(cf))))
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if fo == fp {
		goto a7
	}
	ci = fo - fp
N:
	if ci != 0 {
		goto h
	}
	nN = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bD = nN
	bE = bz
	goto u
aY:
	jD = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	base.MemoryCopy(m, e9, jD, D)
	goto aZ
a0:
	al = fb + 56
	b6 = d
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = t + D + b6
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(al-48))))
	*(*uint8)(unsafe.Add(a, uint32(a1+8))) = uint8(jE)
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(al-32))))
	*(*uint8)(unsafe.Add(a, uint32(a1+9))) = uint8(jF)
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(al-16))))
	*(*uint8)(unsafe.Add(a, uint32(a1+10))) = uint8(jG)
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(a1+11))) = uint8(jH)
	b7 = b6 + 4
	if ak&-4 != b7 {
		al = al - -64
		b6 = b7
		goto a8
	}
	if fa == 0 {
		goto M
	}
	b8 = b7
	goto a1
a3:
	k = fh
	goto a4
a5:
	nM = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bD = nM
	bE = bz
	goto u
h:
	jO = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+2840)) = uint8(jO)
	fr = -1
	nO = *(*int64)(unsafe.Add(a, uint32(c)+2840))
	cj = a2
	fs = cb
	ck = 1
	cl = cd
	ft = cc
	fu = d
	dV = nO
	dW = bz
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = c + 2840
	if fu != 0 {
		am = cj
		cm = fv
		bA = dV
		aV = dW
		cn = 1
		goto O
	}
	if cl == 1 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(ft))) = cl | 1
	nQ = *(*int64)(unsafe.Add(a, uint32(h)))
	jP = *(*int32)(unsafe.Add(a, uint32(h)+8))
	am = jP
	cm = c - -64
	bA = dV
	aV = nQ
	cn = 0
O:
	co = (fs + ck) & int32(int64(fr<<(uint(fl)%32))^int64(fr))
	cp = am + co<<2
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = cp
	if am != 0 {
		goto bb
	}
	fw = 0
bc:
	fx = am + fw<<2 + co<<3
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = fx
	cq = *(*int32)(unsafe.Add(a, uint32(cp)))
	if cq != 0 {
		goto bd
	}
	fC = cm
be:
	*(*int64)(unsafe.Add(a, uint32(c)+2840)) = bA
	nR = *(*int64)(unsafe.Add(a, uint32(fC)))
	bD = nR
	bE = aV
	goto u
a7:
	ch = 1
	fq = fn - ch
	if fq != 0 {
		cf = cf + ch
		cg = cg + ch
		fn = fq
		goto a6
	}
	ci = ce
	goto N
ba:
	nP = *(*int64)(unsafe.Add(a, uint32(c)+64))
	am = cj
	cm = fv
	bA = nP
	aV = dW
	cn = 1
	goto O
bb:
	fw = int32(1) << (uint(32-base.I32_wrap_i64(aV)&255) % 32)
	goto bc
i:
	cj = am
	fs = co
	ck = ck + 1
	cl = cq
	ft = cp
	fu = cn
	dV = bA
	dW = aV
	goto a9
bd:
	if cq&-2 != k {
		goto i
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(fx)))
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+4)))
	if jQ != ah {
		goto i
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+5)))
	if jR != 0 {
		goto i
	}
	jS = *(*int32)(unsafe.Add(a, uint32(a4)))
	if jS != i {
		goto i
	}
	cr = 0
	if i == cr {
		cv = cr
		goto P
	}
	cs = a4 + 8
	ct = B
	fy = i
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if fz == fA {
		goto bg
	}
	cv = fz - fA
P:
	if cv != 0 {
		goto i
	}
	fC = c - -64
	goto be
bg:
	cu = 1
	fB = fy - cu
	if fB != 0 {
		cs = cs + cu
		ct = ct + cu
		fy = fB
		goto bf
	}
	cv = cr
	goto P
aG:
	*(*int32)(unsafe.Add(a, uint32(an))) = cw
	jU = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = jU
	goto aH
aI:
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = cx
	jV = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = jV
	goto aJ
aC:
	if cy != 0 {
		goto bh
	}
	fK = 0
bi:
	E = cy + fK<<2 + cz<<3
	S = cA
	T = k
	goto d
bh:
	fK = int32(1) << (uint(fH) % 32)
	goto bi
aB:
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	fW = 32 - fV
	cG = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cH = int32(uint32(k) >> (uint(fV) % 32))
	fX = 2
	cI = cG + cH<<(uint(fX)%32)
	fY = *(*int32)(unsafe.Add(a, uint32(cI)))
	if uint32(fY) < uint32(fX) {
		goto bj
	}
	f0 = -1
	cJ = 1
	f1 = fY
	f2 = cI
	f3 = cH
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = 1
	*(*int32)(unsafe.Add(a, uint32(f2))) = f1 | cK
	f4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cL = (cJ + f3) & int32(int64(f0<<(uint(fW)%32))^int64(f0))
	cM = f4 + cL<<2
	f5 = *(*int32)(unsafe.Add(a, uint32(cM)))
	if uint32(cK) < uint32(f5) {
		cJ = cJ + cK
		f1 = f5
		f2 = cM
		f3 = cL
		goto bk
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	E = f4 + int32(1)<<(uint(32-j4)%32)<<2 + cL<<3
	S = cM
	T = k
	goto d
az:
	fU = fS << (uint(cF) % 32)
	goto aA
bj:
	if cG != 0 {
		goto bl
	}
	fZ = 0
bm:
	E = cG + fZ<<2 + cH<<3
	S = cI
	T = k
	goto d
bl:
	fZ = int32(1) << (uint(fW) % 32)
	goto bm
s:
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(U)+6)))
	h0 = 0
	mS = *(*int32)(unsafe.Add(a, uint32(U)))
	h1 = U + mS
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(h1)+8)))
	if h2 != 17 {
		goto bn
	}
	h8 = h0
bo:
	mT = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	mU = *(*int32)(unsafe.Add(a, uint32(mT)))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)))
	dE = *(*int32)(unsafe.Add(a, uint32(mV)+4))
	h9 = dE + 564
	bn = mR + h8
	mW = *(*int32)(unsafe.Add(a, uint32(dE)+596))
	if uint32(mW) < uint32(bn) {
		goto bp
	}
	bo = *(*int32)(unsafe.Add(a, uint32(dE)+568))
	if bo == 0 {
		goto Q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	ia = dF & 7
	if ia != 0 {
		goto bq
	}
	ib = 0
br:
	dG = ib + dF
	dH = dG + bn
	mY = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if base.B2i32(uint32(mY) < uint32(dH))|base.B2i32(uint32(dH) < uint32(dF)) != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(bo)+4)) = dH
	if dG != 0 {
		n = dG
		goto R
	}
Q:
	m.StepsLeft = b - 1
	mZ = Fn2611(m, h9, bn)
	a = m.M
	b = m.StepsLeft
	n = mZ
R:
	if n == 0 {
		goto bs
	}
	if C != 0 {
		goto bt
	}
	ic = 0
bu:
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = dI
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = dI
	m1 = 32
	*(*uint16)(unsafe.Add(a, uint32(n)+8)) = uint16(m1)
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = dI
	*(*int32)(unsafe.Add(a, uint32(n))) = ic
	id = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if id != 0 {
		goto bv
	}
bw:
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+76)))
	*(*int32)(unsafe.Add(a, uint32(n))) = 2329
	*(*uint8)(unsafe.Add(a, uint32(n)+8)) = uint8(m6)
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+1)))
	if m7 == 0 {
		goto bx
	}
by:
	if l6 == 0 {
		goto bz
	}
bA:
	dP = *(*int32)(unsafe.Add(a, uint32(F)))
	im = 0
	*(*int32)(unsafe.Add(a, uint32(dP)+4)) = im
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(dP)+9)))
	if nh == im {
		goto bB
	}
bC:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+16)))
	switch int32(uint32(bq)>>2) & 7 {
	case 0, 1:
		goto bD
	case 2:
		goto bE
	case 3:
		goto bF
	default:
	}
v:
	nA = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = nA
	*(*int32)(unsafe.Add(a, uint32(F))) = n
	nB = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+17)))
	nC = nB + 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+17)) = uint8(nC)
	dT = 0
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+18)))
	*(*uint8)(unsafe.Add(a, uint32(l5)+18)) = uint8(base.B2i32(nD != dT))
	nE = *(*int32)(unsafe.Add(a, uint32(l4)+92))
	if nE != 0 {
		goto bG
	}
	iy = l3
bH:
	dU = *(*int32)(unsafe.Add(a, uint32(iy)+4))
	if dU&3 != 0 {
		l = dT
		goto b
	}
	nH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dU)+124))))
	*(*int32)(unsafe.Add(a, uint32(dU)+44)) = nH
	l = dT
	goto b
av:
	f7 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	j8 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	a7 = f6
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f8 = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if f8 != U {
		goto w
	}
	if f7 != 0 {
		goto bJ
	}
bK:
	kc = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	iD = *(*int64)(unsafe.Add(a, uint32(kc+24)))
	if iD&-4294967296 == -523986010112 {
		goto r
	}
	gd = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(iD))+60))
	if gd != 0 {
		goto bL
	}
	ge = 0
bM:
	nU = *(*int64)(unsafe.Add(a, uint32(l3)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = nU
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = ge
	m.StepsLeft = b - 1
	Fn4977(m, 33, 8584571, c+48)
	a = m.M
	b = m.StepsLeft
	l = 1
	goto b
w:
	gf = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	if gf != l5 {
		a7 = gf
		goto bI
	}
	goto aw
bJ:
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(f8)+6)))
	a8 = j8
	aC = a7 + j9
	f9 = f7 << 4
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iC = *(*int64)(unsafe.Add(a, uint32(a8)))
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(a8+8))))
	if uint32(ka) <= 12 {
		goto bO
	}
	nT = *(*int64)(unsafe.Add(a, uint32(aC)))
	if iC != nT {
		goto w
	}
	ga = aC + 8
bP:
	gb = 16
	gc = f9 - gb
	if gc != 0 {
		a8 = a8 + gb
		aC = ga
		f9 = gc
		goto bN
	}
	goto bK
bO:
	kb = *(*int32)(unsafe.Add(a, uint32(aC)))
	if kb != base.I32_wrap_i64(iC) {
		goto w
	}
	ga = aC + 4
	goto bP
bL:
	kd = *(*int32)(unsafe.Add(a, uint32(gd)))
	ge = kd
	goto bM
bQ:
	if dl == 0 {
		goto s
	}
	lz = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	iM = *(*int64)(unsafe.Add(a, uint32(lz+24)))
	if iM&-4294967296 == -523986010112 {
		goto r
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	hl = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(iM))+60))
	if hl != 0 {
		goto bR
	}
	hm = 0
bS:
	nZ = *(*int64)(unsafe.Add(a, uint32(l3)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = hm
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = nZ
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = lA
	m.StepsLeft = b - 1
	Fn4977(m, 25, 8584646, c+16)
	a = m.M
	b = m.StepsLeft
	hn = 0
	*(*int32)(unsafe.Add(a, uint32(l5)+4)) = hn
	lC = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dm = *(*int32)(unsafe.Add(a, uint32(lC)+2308))
	r = *(*int32)(unsafe.Add(a, uint32(dm)+116))
	if r == hn {
		goto x
	}
	dn = r & -1048576
	lD = *(*int32)(unsafe.Add(a, uint32(dn)))
	if lD == 0 {
		goto bT
	}
	lE = *(*int32)(unsafe.Add(a, uint32(r-8)))
	ho = lE & -4
bU:
	lF = *(*int32)(unsafe.Add(a, uint32(ho)))
	lG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lF)+8))))
	if lG != 0 {
		goto bV
	}
	hq = dn - -64
	lN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hq+int32(uint32(r)>>6)&16380-256)))))
	hr = int32(uint32(r) >> 3)
	if int32(uint32(lN)>>(uint(hr)%32))&1 != 0 {
		goto y
	}
	hs = 1
	ht = hr&131071 + hs
	lO = 0
	lP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hq+int32(uint32(ht)>>3)&32764-256)))))
	if int32(uint32(lP)>>(uint(ht)%32))&hs == lO {
		goto y
	}
	hu = 7
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	hv = *(*int32)(unsafe.Add(a, uint32(lQ<<2)+uint32(_consts[45])))
	if uint32(hu) <= uint32(hv) {
		goto bW
	}
	hw = hv
bX:
	do = r | hw
	dp = 0
	lR = m.G0
	z = lR - 16
	m.G0 = z
	*(*uint8)(unsafe.Add(a, uint32(z)+12)) = uint8(dp)
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(dp)
	lS = m.G1
	hx = *(*int32)(unsafe.Add(a, uint32(lS+172)))
	if hx != 0 {
		goto bY
	}
	hA = dp
bZ:
	dr = do & -1048576
	lT = *(*int32)(unsafe.Add(a, uint32(dr)))
	if lT == 0 {
		goto b0
	}
	lU = *(*int32)(unsafe.Add(a, uint32(do&-8-8)))
	hB = lU & -4
b1:
	lV = *(*int32)(unsafe.Add(a, uint32(hB)))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+12))
	if lW != 1 {
		goto b2
	}
	hD = hA
b3:
	if hD == 0 {
		goto S
	}
	ds = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if ds == 0 {
		goto S
	}
	l9 = 8
	ma = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ds)+8))))
	mb = ma - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ds)+8)), uint32(mb))
S:
	m.G0 = z + 16
y:
	mc = *(*int32)(unsafe.Add(a, uint32(dm)+116))
	if mc != l3 {
		goto x
	}
	md = *(*int32)(unsafe.Add(a, uint32(dm)+120))
	if md == 0 {
		goto x
	}
	me = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dt = *(*int32)(unsafe.Add(a, uint32(me)+2308))
	v = *(*int32)(unsafe.Add(a, uint32(dt)+120))
	if v == 0 {
		goto o
	}
	aP = v & -1048576
	mf = *(*int32)(unsafe.Add(a, uint32(aP)))
	if mf == 0 {
		goto b4
	}
	mg = *(*int32)(unsafe.Add(a, uint32(v-8)))
	hF = mg & -4
b5:
	mh = *(*int32)(unsafe.Add(a, uint32(hF)))
	mi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(mh)+8))))
	if mi != 0 {
		goto b6
	}
	hG = aP - -64
	mp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hG+int32(uint32(v)>>6)&16380-256)))))
	hH = int32(uint32(v) >> 3)
	if int32(uint32(mp)>>(uint(hH)%32))&1 != 0 {
		goto o
	}
	hI = 1
	hJ = hH&131071 + hI
	mq = 0
	mr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hG+int32(uint32(hJ)>>3)&32764-256)))))
	if int32(uint32(mr)>>(uint(hJ)%32))&hI == mq {
		goto o
	}
	hK = 7
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	hL = *(*int32)(unsafe.Add(a, uint32(ms<<2)+uint32(_consts[45])))
	if uint32(hK) <= uint32(hL) {
		goto b7
	}
	hM = hL
b8:
	du = v | hM
	dv = 0
	mt = m.G0
	A = mt - 16
	m.G0 = A
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(dv)
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(dv)
	mu = m.G1
	hN = *(*int32)(unsafe.Add(a, uint32(mu+172)))
	if hN != 0 {
		goto b9
	}
	hQ = dv
ca:
	dx = du & -1048576
	mv = *(*int32)(unsafe.Add(a, uint32(dx)))
	if mv == 0 {
		goto cb
	}
	mw = *(*int32)(unsafe.Add(a, uint32(du&-8-8)))
	hR = mw & -4
cc:
	mx = *(*int32)(unsafe.Add(a, uint32(hR)))
	my = *(*int32)(unsafe.Add(a, uint32(mx)+12))
	if my != 1 {
		goto cd
	}
	hT = hQ
ce:
	if hT == 0 {
		goto T
	}
	dy = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if dy == 0 {
		goto T
	}
	mD = 8
	mE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dy)+8))))
	mF = mE - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dy)+8)), uint32(mF))
T:
	m.G0 = A + 16
o:
	mG = *(*int32)(unsafe.Add(a, uint32(dt)+120))
	bl = mG
cf:
	mH = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	iN = *(*int64)(unsafe.Add(a, uint32(mH+24)))
	if iN&-4294967296 == -523986010112 {
		goto r
	}
	hV = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(iN))+60))
	if hV != 0 {
		goto cg
	}
	hW = 0
ch:
	n0 = *(*int64)(unsafe.Add(a, uint32(bl)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = n0
	*(*int32)(unsafe.Add(a, uint32(c))) = hW
	m.StepsLeft = b - 1
	Fn4977(m, 25, 8406428, c)
	a = m.M
	b = m.StepsLeft
	dA = bl
	dB = 1
U:
	mM = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)+2308))
	*(*int64)(unsafe.Add(a, uint32(mN)+116)) = 0
	bm = *(*int32)(unsafe.Add(a, uint32(dA)+4))
	hX = bm & 3
	if dB == 0 {
		goto V
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+16)))
	if mO&32 == 0 {
		goto V
	}
	dC = 0
	if hX != 0 {
		l = dC
		goto b
	}
	hY = *(*int32)(unsafe.Add(a, uint32(bm)+28))
	if hY == 0 {
		l = dC
		goto b
	}
	mP = 0
	*(*uint16)(unsafe.Add(a, uint32(hY)+64)) = uint16(mP)
	l = dC
	goto b
p:
	lx = m.G0
	bk = lx - 16
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(bk))) = bj
	m.StepsLeft = b - 1
	ly = Fn10873(m, 8584077, bk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[38])) = ly
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = e - -64
	goto bQ
a:
	lr = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ls = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(lr))) = ls
	lt = *(*int32)(unsafe.Add(a, uint32(e)+32))
	lu = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(lt))) = lu
	lv = *(*int32)(unsafe.Add(a, uint32(e)+48))
	lw = *(*int32)(unsafe.Add(a, uint32(e)+52))
	*(*int32)(unsafe.Add(a, uint32(lv))) = lw
	dl = g
	goto t
z:
	k4 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	g6 = *(*int32)(unsafe.Add(a, uint32(k4-12)))
	if K != 0 {
		goto ci
	}
	if g6 != 16 {
		goto cj
	}
ck:
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+18)))
	k7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l5)+18)) = uint8(k7)
	g7 = 2
	g8 = 1
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+16)))
	if g9&3 == g8 {
		goto cl
	}
	ha = g8
cm:
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+17)))
	if uint32(k8*40|5) <= uint32(k6) {
		goto cn
	}
	hb = ha
co:
	k9 = hb | g9&252
	*(*uint8)(unsafe.Add(a, uint32(l5)+16)) = uint8(k9)
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	hd = *(*int32)(unsafe.Add(a, uint32(cN)))
	if l5 != hd {
		goto cp
	}
cq:
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+16)))
	lh = lg & 191
	*(*uint8)(unsafe.Add(a, uint32(l5)+16)) = uint8(lh)
	g = d
	goto a
cr:
	bh = 0
	gZ = gR
	bi = V
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = 8
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(bi+g0))))
	if uint32(g1) < 13 {
		goto ct
	}
	g2 = g0
cu:
	if bh == J {
		dc = g2
		goto W
	}
	g3 = bh + gi
	iL = *(*int64)(unsafe.Add(a, uint32(bi)))
	if 13 <= uint32(g1) {
		goto cv
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(g3)))
	if k3 != base.I32_wrap_i64(iL) {
		g = d
		goto a
	}
	dc = 4
W:
	g4 = 16
	g5 = gZ - g4
	if g5 != 0 {
		bh = bh + dc
		gZ = g5
		bi = bi + g4
		goto cs
	}
	goto z
ax:
	gi = kj + ao
	gj = 8
	gk = aD + gj
	km = *(*int32)(unsafe.Add(a, uint32(aD)))
	gl = gk + km
	V = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bb = V + gj
	gm = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	j = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	q = gm
	u = gk
	aE = a9
	W = a9
	aF = a9
	X = a9
	aG = d
	aH = d
	aW = -523986010112
	aX = dY
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(gl) <= uint32(u) {
		g = d
		goto a
	}
	gn = 2
	Y = u + gn
	Z = q + gn
	G = int32(*(*uint16)(unsafe.Add(a, uint32(q))))
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	switch aa - 88 {
	case 0, 4:
		goto cx
	case 1, 2:
		goto cy
	case 3:
		goto cz
	default:
	}
	switch aa - 21 {
	case 0:
		goto cA
	case 1:
		goto cB
	default:
	}
cz:
	if aa != G {
		g = d
		goto a
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(G)+uint32(_consts[75]))))
	bg = kX & 127
	if bg == 0 {
		goto cC
	}
	c7 = Y
	c8 = Z
	gP = bg
cD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(c7))))
	if kY != kZ {
		g = d
		goto a
	}
	c9 = 1
	gQ = gP - c9
	if gQ != 0 {
		c7 = c7 + c9
		c8 = c8 + c9
		gP = gQ
		goto cD
	}
	ab = Z + bg
	ac = Y + bg
	J = aE
	ad = W
	y = aF
	K = X
	ae = aG
	af = aH
	N = aW
	ag = aX
j:
	if uint32(ab) < uint32(gm+gh) {
		q = ab
		u = ac
		aE = J
		W = ad
		aF = y
		X = K
		aG = ae
		aH = af
		aW = N
		aX = ag
		goto cw
	}
	if base.B2i32(ad == 0)|base.B2i32(uint32(ac) < uint32(gl)) != 0 {
		g = d
		goto a
	}
	if j == 0 {
		goto z
	}
	gR = j << 4
	if K == 0 {
		goto cr
	}
	gS = af&255 | ae<<8
	aM = 0
	da = gR
	aN = V
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aM == J {
		goto cF
	}
	if aM == gS {
		goto cG
	}
	gV = aM + gi
	iK = *(*int64)(unsafe.Add(a, uint32(aN)))
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+8))))
	if uint32(k1) <= 12 {
		goto cH
	}
	nX = *(*int64)(unsafe.Add(a, uint32(gV)))
	if nX != iK {
		g = d
		goto a
	}
	db = 8
X:
	gW = db + aM
cI:
	gX = 16
	gY = da - gX
	if gY != 0 {
		aM = gW
		da = gY
		aN = aN + gX
		goto cE
	}
	goto z
cy:
	if base.B2i32(aa == 89)&base.B2i32(G != 125)|base.B2i32(aa == 90)&base.B2i32(G != 126) != 0 {
		g = d
		goto a
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if kQ != kR {
		g = d
		goto a
	}
	if X != 0 {
		goto q
	}
	kS = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	bf = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	gI = int32(uint32(gH) >> 6)
	gJ = gH << 2
	at = gI<<8 | gJ&252
	kT = base.B2i32(uint32(bf) < uint32(at))
	if uint32(bf) < uint32(at) {
		goto cJ
	}
	au = 0
cK:
	if uint32(bf) < uint32(at) {
		goto cL
	}
	c3 = 0
cM:
	if at != c3 {
		goto cN
	}
	aL = au
cO:
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = aL
	*(*int32)(unsafe.Add(a, uint32(l1)+276)) = at
	if uint32(j) <= uint32(aL) {
		bj = aL
		goto p
	}
	nW = int64(*(*uint32)(unsafe.Add(a, uint32(V+aL<<4))))
	iJ = nW | -541165879296
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = iJ
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(q)+4)))
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if kV != kW {
		g = d
		goto a
	}
	gO = 5
	ab = q + gO
	ac = u + gO
	J = aE
	ad = W
	y = aF
	K = 1
	ae = gI
	af = gJ
	N = aW
	ag = iJ
	goto j
cx:
	if base.B2i32(aa == 88)&base.B2i32(G != 260)|base.B2i32(aa == 92)&base.B2i32(G != 263) != 0 {
		g = d
		goto a
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if kL != kM {
		g = d
		goto a
	}
	if X != 0 {
		goto q
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	be = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	gB = int32(uint32(gA) >> 6)
	gC = gA << 2
	ar = gB<<8 | gC&252
	kO = base.B2i32(uint32(be) < uint32(ar))
	if uint32(be) < uint32(ar) {
		goto cP
	}
	as = 0
cQ:
	if uint32(be) < uint32(ar) {
		goto cR
	}
	cY = 0
cS:
	if ar != cY {
		goto cT
	}
	aK = as
cU:
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = aK
	*(*int32)(unsafe.Add(a, uint32(l1)+276)) = ar
	if uint32(j) <= uint32(aK) {
		bj = aK
		goto p
	}
	c2 = 4
	nV = int64(*(*uint32)(unsafe.Add(a, uint32(V+aK<<(uint(c2)%32)))))
	iI = nV | -541165879296
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = iI
	ab = q + c2
	ac = u + c2
	J = aE
	ad = W
	y = aF
	K = 1
	ae = gB
	af = gC
	N = aW
	ag = iI
	goto j
cB:
	if G != 20 {
		g = d
		goto a
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if kz != kA {
		g = d
		goto a
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	if gv != kB {
		g = d
		goto a
	}
	if W != 0 {
		goto q
	}
	kC = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	bd = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	I = gv << 2
	kD = base.B2i32(uint32(bd) < uint32(I))
	if uint32(bd) < uint32(I) {
		goto cV
	}
	aq = 0
cW:
	if uint32(bd) < uint32(I) {
		goto cX
	}
	cT = 0
cY:
	if I != cT {
		goto cZ
	}
	aJ = aq
c0:
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = aJ
	*(*int32)(unsafe.Add(a, uint32(l1)+276)) = I
	if uint32(j) <= uint32(aJ) {
		bj = aJ
		goto p
	}
	iG = *(*int64)(unsafe.Add(a, uint32(V+aJ<<4)))
	iH = iG & 4294967295
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = iH
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+6)))
	cX = *(*int32)(unsafe.Add(a, uint32(ao+kF+I)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cX
	kG = *(*int32)(unsafe.Add(a, uint32(cX)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)))
	kI = *(*int32)(unsafe.Add(a, uint32(kH)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(iG))))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)+4))
	if kI != kK {
		g = d
		goto a
	}
	ab = q + 4
	ac = u + 5
	J = I
	ad = 1
	y = cX
	K = X
	ae = aG
	af = aH
	N = iH
	ag = aX
	goto j
cA:
	if G != 20 {
		g = d
		goto a
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	if kn != ko {
		g = d
		goto a
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(q)+3)))
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	if gp != kp {
		g = d
		goto a
	}
	if W != 0 {
		goto q
	}
	kq = *(*int32)(unsafe.Add(a, uint32(l1)+280))
	bc = *(*int32)(unsafe.Add(a, uint32(l1)+276))
	H = gp << 2
	kr = base.B2i32(uint32(bc) < uint32(H))
	if uint32(bc) < uint32(H) {
		goto c1
	}
	ap = 0
c2:
	if uint32(bc) < uint32(H) {
		goto c3
	}
	cO = 0
c4:
	if H != cO {
		goto c5
	}
	aI = ap
c6:
	*(*int32)(unsafe.Add(a, uint32(l1)+280)) = aI
	*(*int32)(unsafe.Add(a, uint32(l1)+276)) = H
	if uint32(j) <= uint32(aI) {
		bj = aI
		goto p
	}
	iE = *(*int64)(unsafe.Add(a, uint32(V+aI<<4)))
	iF = iE & 4294967295
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = iF
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+6)))
	cS = *(*int32)(unsafe.Add(a, uint32(ao+kt+H)))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cS
	ku = *(*int32)(unsafe.Add(a, uint32(cS)))
	kv = *(*int32)(unsafe.Add(a, uint32(ku)))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)+4))
	kx = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(iE))))
	ky = *(*int32)(unsafe.Add(a, uint32(kx)+4))
	if kw != ky {
		g = d
		goto a
	}
	gu = 4
	ab = q + gu
	ac = u + gu
	J = H
	ad = 1
	y = cS
	K = X
	ae = aG
	af = aH
	N = iF
	ag = aX
	goto j
c1:
	ap = kq
	goto c2
c3:
	cO = bc
	goto c4
c5:
	if uint32(j) < uint32(ap) {
		goto c7
	}
	cP = j
c8:
	cQ = ap
	cR = bb + ap<<4
	gq = cO
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cQ == cP {
		bx = cP
		goto k
	}
	gr = cQ + 1
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(cR))))
	if uint32(ks) < 13 {
		goto da
	}
	gs = 8
db:
	gt = gs + gq
	if gt != H {
		cQ = gr
		cR = cR + 16
		gq = gt
		goto c9
	}
	aI = gr
	goto c6
c7:
	cP = ap
	goto c8
da:
	gs = 4
	goto db
cV:
	aq = kC
	goto cW
cX:
	cT = bd
	goto cY
cZ:
	if uint32(j) < uint32(aq) {
		goto dc
	}
	cU = j
dd:
	cV = aq
	cW = bb + aq<<4
	gw = cT
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cV == cU {
		bx = cU
		goto k
	}
	gx = cV + 1
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(cW))))
	if uint32(kE) < 13 {
		goto df
	}
	gy = 8
dg:
	gz = gy + gw
	if gz != I {
		cV = gx
		cW = cW + 16
		gw = gz
		goto de
	}
	aJ = gx
	goto c0
dc:
	cU = aq
	goto dd
df:
	gy = 4
	goto dg
cP:
	as = kN
	goto cQ
cR:
	cY = be
	goto cS
cT:
	if uint32(j) < uint32(as) {
		goto dh
	}
	cZ = j
di:
	c0 = as
	c1 = bb + as<<4
	gD = cY
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c0 == cZ {
		bx = cZ
		goto k
	}
	gE = c0 + 1
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if uint32(kP) < 13 {
		goto dk
	}
	gF = 8
dl:
	gG = gF + gD
	if gG != ar {
		c0 = gE
		c1 = c1 + 16
		gD = gG
		goto dj
	}
	aK = gE
	goto cU
dh:
	cZ = as
	goto di
dk:
	gF = 4
	goto dl
cJ:
	au = kS
	goto cK
cL:
	c3 = bf
	goto cM
cN:
	if uint32(j) < uint32(au) {
		goto dm
	}
	c4 = j
dn:
	c5 = au
	c6 = bb + au<<4
	gK = c3
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c5 == c4 {
		bx = c4
		goto k
	}
	gL = c5 + 1
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if uint32(kU) < 13 {
		goto dp
	}
	gM = 8
dq:
	gN = gM + gK
	if gN != at {
		c5 = gL
		c6 = c6 + 16
		gK = gN
		goto do
	}
	aL = gL
	goto cO
dm:
	c4 = au
	goto dn
dp:
	gM = 4
	goto dq
cC:
	ab = Z
	ac = Y
	J = aE
	ad = W
	y = aF
	K = X
	ae = aG
	af = aH
	N = aW
	ag = aX
	goto j
cF:
	gT = 8
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(aN+gT))))
	if uint32(k0) < 13 {
		goto dr
	}
	gU = gT
ds:
	db = gU
	goto X
dr:
	gU = 4
	goto ds
cG:
	if da == 16 {
		gW = gS
		goto cI
	}
	*(*int32)(unsafe.Add(a, _consts[38])) = 8617750
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	k2 = *(*int32)(unsafe.Add(a, uint32(gV)))
	if k2 == base.I32_wrap_i64(iK) {
		db = 4
		goto X
	}
	g = d
	goto a
ct:
	g2 = 4
	goto cu
cv:
	nY = *(*int64)(unsafe.Add(a, uint32(g3)))
	if nY == iL {
		dc = 8
		goto W
	}
	g = d
	goto a
dt:
	lo = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= lo {
		goto du
	}
dv:
	g = d
	goto a
Y:
	hi = *(*int32)(unsafe.Add(a, uint32(e)+28))
	lm = *(*int32)(unsafe.Add(a, uint32(hi)+12))
	ln = *(*int32)(unsafe.Add(a, uint32(lm-12)))
	*(*int32)(unsafe.Add(a, uint32(e))) = hh
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = hi
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ln
	m.StepsLeft = b - 1
	Fn4977(m, 25, 8406657, e)
	a = m.M
	b = m.StepsLeft
	g = 1
	goto a
cj:
	m.StepsLeft = b - 1
	ll = Fn1734(m, y, l0, N)
	a = m.M
	b = m.StepsLeft
	if ll == 0 {
		goto dt
	}
	hh = 8637602
	goto Y
dw:
	li = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= li {
		goto dx
	}
dy:
	g = d
	goto a
ci:
	if g6&-2 == 32 {
		goto ck
	}
	m.StepsLeft = b - 1
	k5 = Fn4700(m, y, l0, N, ag)
	a = m.M
	b = m.StepsLeft
	if k5 == 0 {
		goto dw
	}
	hh = 8423889
	goto Y
cl:
	ha = g7
	goto cm
cn:
	hb = g7
	goto co
cp:
	aO = hd
dz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	la = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hc)+8))))
	if la != 0 {
		goto dA
	}
dB:
	ld = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	*(*int32)(unsafe.Add(a, uint32(cN))) = ld
	le = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+17)))
	lf = le - 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+17)) = uint8(lf)
	he = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if he != l5 {
		aO = he
		goto dz
	}
	goto cq
dA:
	lb = *(*int32)(unsafe.Add(a, uint32(hc)+4))
	lc = *(*int32)(unsafe.Add(a, uint32(aO)+16))
	m.StepsLeft = b - 1
	Fn4907(m, lb, aO, lc)
	a = m.M
	b = m.StepsLeft
	goto dB
dx:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	dd = l0 + 1104
	lj = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if dd == lj {
		goto dC
	}
dD:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	df = l0 + 1128
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if df == lk {
		goto dE
	}
dF:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto dy
dC:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	de = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = de + 3936
	hf = *(*int32)(unsafe.Add(a, uint32(de)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = hf
	*(*int32)(unsafe.Add(a, uint32(hf))) = dd
	*(*int32)(unsafe.Add(a, uint32(de)+3940)) = dd
	goto dD
dE:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = dg + 3816
	hg = *(*int32)(unsafe.Add(a, uint32(dg)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = hg
	*(*int32)(unsafe.Add(a, uint32(hg))) = df
	*(*int32)(unsafe.Add(a, uint32(dg)+3820)) = df
	goto dF
du:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	dh = l0 + 1104
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if dh == lp {
		goto dG
	}
dH:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	dj = l0 + 1128
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if dj == lq {
		goto dI
	}
dJ:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto dv
dG:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	di = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = di + 3936
	hj = *(*int32)(unsafe.Add(a, uint32(di)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = hj
	*(*int32)(unsafe.Add(a, uint32(hj))) = dh
	*(*int32)(unsafe.Add(a, uint32(di)+3940)) = dh
	goto dH
dI:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = dk + 3816
	hk = *(*int32)(unsafe.Add(a, uint32(dk)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = hk
	*(*int32)(unsafe.Add(a, uint32(hk))) = dj
	*(*int32)(unsafe.Add(a, uint32(dk)+3820)) = dj
	goto dJ
bR:
	lB = *(*int32)(unsafe.Add(a, uint32(hl)))
	hm = lB
	goto bS
x:
	dz = 0
	mJ = *(*int32)(unsafe.Add(a, uint32(l4)+92))
	if mJ == dz {
		dA = l3
		dB = dz
		goto U
	}
	mK = *(*int32)(unsafe.Add(a, uint32(l4)))
	mL = *(*int32)(unsafe.Add(a, uint32(mK)))
	dA = mL
	dB = dz
	goto U
bT:
	ho = dn + 32
	goto bU
bV:
	lH = 0
	hp = r & -1048576
	lI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hp|int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(lI)>>(uint(int32(uint32(r)>>3))%32))&1 == lH {
		goto dK
	}
dL:
	goto y
dK:
	lJ = *(*int32)(unsafe.Add(a, uint32(hp)+32))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+4))
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL<<2)+uint32(_consts[45])))
	m.StepsLeft = b - 1
	Fn3508(m, lK, r, lM)
	a = m.M
	b = m.StepsLeft
	goto dL
bW:
	hw = hu
	goto bX
bY:
	dq = *(*int32)(unsafe.Add(a, uint32(hx)+76))
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = dq
	if dq != 0 {
		goto dM
	}
dN:
	hz = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+12)) = uint8(hz)
	hA = hz
	goto bZ
dM:
	hy = 0
	m.StepsLeft = b - 1
	Fn1154(m, dq, 8495374, hy, z+8, 31, hy)
	a = m.M
	b = m.StepsLeft
	goto dN
dO:
	hE = 0
	m.StepsLeft = b - 1
	Fn10874(m, hE, hE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b0:
	hB = dr + 32
	goto b1
b2:
	hC = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	lX = *(*int32)(unsafe.Add(a, uint32(hC)+3444))
	if lX == 0 {
		goto dO
	}
	lY = *(*int32)(unsafe.Add(a, uint32(hC)+3440))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)))
	m.StepsLeft = b - 1
	Fn3524(m, lZ, do)
	a = m.M
	b = m.StepsLeft
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(z)+12)))
	hD = l8
	goto b3
b4:
	hF = aP + 32
	goto b5
b6:
	mj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aP+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(mj)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto o
	}
	mk = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	ml = *(*int32)(unsafe.Add(a, uint32(mk)+4))
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	mn = *(*int32)(unsafe.Add(a, uint32(mm<<2)+uint32(_consts[45])))
	m.StepsLeft = b - 1
	Fn3508(m, ml, v, mn)
	a = m.M
	b = m.StepsLeft
	mo = *(*int32)(unsafe.Add(a, uint32(dt)+120))
	bl = mo
	goto cf
b7:
	hM = hK
	goto b8
b9:
	dw = *(*int32)(unsafe.Add(a, uint32(hN)+76))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = dw
	if dw != 0 {
		goto dP
	}
dQ:
	hP = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+12)) = uint8(hP)
	hQ = hP
	goto ca
dP:
	hO = 0
	m.StepsLeft = b - 1
	Fn1154(m, dw, 8495374, hO, A+8, 31, hO)
	a = m.M
	b = m.StepsLeft
	goto dQ
dR:
	hU = 0
	m.StepsLeft = b - 1
	Fn10874(m, hU, hU)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cb:
	hR = dx + 32
	goto cc
cd:
	hS = *(*int32)(unsafe.Add(a, uint32(dx)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(hS)+3444))
	if mz == 0 {
		goto dR
	}
	mA = *(*int32)(unsafe.Add(a, uint32(hS)+3440))
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	m.StepsLeft = b - 1
	Fn3524(m, mB, du)
	a = m.M
	b = m.StepsLeft
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	hT = mC
	goto ce
cg:
	mI = *(*int32)(unsafe.Add(a, uint32(hV)))
	hW = mI
	goto ch
V:
	hZ = 0
	if hX != 0 {
		l = hZ
		goto b
	}
	mQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bm)+124))))
	*(*int32)(unsafe.Add(a, uint32(bm)+44)) = mQ
	l = hZ
	goto b
bn:
	h3 = h2
	dD = h1 + 9
	h4 = h0
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(h3&255) < 13 {
		goto dT
	}
	h5 = 8
dU:
	h6 = h5 + h4
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dD))))
	if h7 != 17 {
		h3 = h7
		dD = dD + 1
		h4 = h6
		goto dS
	}
	h8 = h6
	goto bo
dT:
	h5 = 4
	goto dU
bp:
	m.StepsLeft = b - 1
	mX = Fn2612(m, h9, bn)
	a = m.M
	b = m.StepsLeft
	n = mX
	goto R
bq:
	ib = 8 - ia
	goto br
bs:
	l = 3
	goto b
bt:
	m0 = *(*int32)(unsafe.Add(a, uint32(C)))
	ic = m0
	goto bu
bv:
	m2 = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(U)+6)))
	bp = m2
	o = n + m3
	ie = id << 4
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int64)(unsafe.Add(a, uint32(bp)))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(bp+8))))
	if uint32(dJ) <= 12 {
		goto dW
	}
	m5 = m.G0
	av = m5 - 16
	m.G0 = av
	switch dJ {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 17:
		goto dX
	case 13, 16:
		goto dY
	case 14:
		goto dZ
	case 15:
		goto d0
	default:
	}
e:
	m.G0 = av + 16
	ig = 8
d1:
	ih = 16
	ii = ie - ih
	if ii != 0 {
		bp = bp + ih
		o = ig + o
		ie = ii
		goto dV
	}
	goto bw
dW:
	w = base.I32_wrap_i64(O)
	m4 = m.G0
	L = m4 - 16
	m.G0 = L
	switch dJ {
	case 0, 1, 2, 3, 4, 7, 9, 10, 11, 12:
		goto d2
	case 5:
		goto d3
	case 6:
		goto d4
	case 8:
		goto d5
	case 13, 14, 15, 16, 17:
		goto d6
	default:
	}
c:
	m.G0 = L + 16
	ig = 4
	goto d1
d2:
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	goto c
d6:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8599835
	base.Wasm_trap_unreachable()
	for {
	}
d5:
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	if w == 0 {
		goto c
	}
	dM = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if dM == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = o
	m.StepsLeft = b - 1
	Fn1422(m, dM, dM+32, L+12, 28)
	a = m.M
	b = m.StepsLeft
	goto c
d4:
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	if w == 0 {
		goto c
	}
	dL = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if dL == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = o
	m.StepsLeft = b - 1
	Fn1422(m, dL, dL+128, L+8, 20)
	a = m.M
	b = m.StepsLeft
	goto c
d3:
	*(*int32)(unsafe.Add(a, uint32(o))) = w
	if w == 0 {
		goto c
	}
	dK = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if dK == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = o
	m.StepsLeft = b - 1
	Fn1422(m, dK, dK+128, L+4, 20)
	a = m.M
	b = m.StepsLeft
	goto c
dY:
	*(*int64)(unsafe.Add(a, uint32(o))) = O
	goto e
dX:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8599835
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	*(*int64)(unsafe.Add(a, uint32(o))) = O
	if uint64(O) < 18446743571198377984 {
		goto e
	}
	dO = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(O)&-1048576)))
	if dO == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = o
	m.StepsLeft = b - 1
	Fn1422(m, dO, dO, av+12, 19)
	a = m.M
	b = m.StepsLeft
	goto e
dZ:
	*(*int64)(unsafe.Add(a, uint32(o))) = O
	if uint64(O) < 18446743571198377984 {
		goto e
	}
	dN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(O)&-1048576)))
	if dN == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = o
	m.StepsLeft = b - 1
	Fn1422(m, dN, dN, av+8, 19)
	a = m.M
	b = m.StepsLeft
	goto e
bx:
	m8 = 1
	*(*uint8)(unsafe.Add(a, uint32(l7)+1)) = uint8(m8)
	goto by
bz:
	ij = *(*int32)(unsafe.Add(a, uint32(F)))
	if l5 != ij {
		goto d7
	}
d8:
	nf = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+16)))
	ng = nf & 191
	*(*uint8)(unsafe.Add(a, uint32(l5)+16)) = uint8(ng)
	goto bA
d7:
	ik = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aQ = ij
d9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ik)+8))))
	if m9 != 0 {
		goto ea
	}
eb:
	nc = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	*(*int32)(unsafe.Add(a, uint32(F))) = nc
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+17)))
	ne = nd - 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+17)) = uint8(ne)
	il = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if il != l5 {
		aQ = il
		goto d9
	}
	goto d8
ea:
	na = *(*int32)(unsafe.Add(a, uint32(ik)+4))
	nb = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	m.StepsLeft = b - 1
	Fn4907(m, na, aQ, nb)
	a = m.M
	b = m.StepsLeft
	goto eb
bB:
	in = dP
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(in)+12))
	*(*int32)(unsafe.Add(a, uint32(dQ)+4)) = 0
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+9)))
	if ni != 1 {
		in = dQ
		goto ec
	}
	goto bC
bE:
	nm = bq&227 | 16
	*(*uint8)(unsafe.Add(a, uint32(l5)+16)) = uint8(nm)
	nn = int32(*(*uint8)(unsafe.Add(a, uint32(l7)+1)))
	if nn == 0 {
		goto au
	}
	io = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	ip = *(*int32)(unsafe.Add(a, uint32(F)))
	if l5 != ip {
		goto ed
	}
ee:
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+16)))
	nv = nu & 191
	*(*uint8)(unsafe.Add(a, uint32(l5)+16)) = uint8(nv)
	ir = *(*int32)(unsafe.Add(a, uint32(l5)+12))
	aS = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	is = aT << 3
	br = aw + is
	if aT == 0 {
		ax = aw
		goto Z
	}
	dR = 0
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	it = aw + dR
	nw = *(*int32)(unsafe.Add(a, uint32(it+4)))
	if nw == ir {
		ax = it
		goto Z
	}
	iu = dR + 8
	if is != iu {
		dR = iu
		goto ef
	}
	bu = br
	bv = aw
	aU = aT
A:
	ix = 3
	*(*int32)(unsafe.Add(a, uint32(aS)+8)) = aU - (bv+aU<<(uint(ix)%32)-bu)>>(uint(ix)%32)
	goto v
bF:
	nl = bq&227 | 16
	*(*uint8)(unsafe.Add(a, uint32(l5)+16)) = uint8(nl)
	goto v
bD:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+273)))
	nk = nj<<2&28 | bq&227
	*(*uint8)(unsafe.Add(a, uint32(l5)+16)) = uint8(nk)
	goto v
ed:
	aR = ip
eg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	no = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(io)+8))))
	if no != 0 {
		goto eh
	}
ei:
	nr = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	*(*int32)(unsafe.Add(a, uint32(F))) = nr
	ns = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+17)))
	nt = ns - 1
	*(*uint8)(unsafe.Add(a, uint32(l5)+17)) = uint8(nt)
	iq = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if iq != l5 {
		aR = iq
		goto eg
	}
	goto ee
eh:
	np = *(*int32)(unsafe.Add(a, uint32(io)+4))
	nq = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	m.StepsLeft = b - 1
	Fn4907(m, np, aR, nq)
	a = m.M
	b = m.StepsLeft
	goto ei
Z:
	if ax == br {
		bu = ax
		bv = aw
		aU = aT
		goto A
	}
	iv = ax + 8
	if iv == br {
		bu = ax
		bv = aw
		aU = aT
		goto A
	}
	bs = ax
	bt = iv
ej:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nx = *(*int32)(unsafe.Add(a, uint32(bt+4)))
	if ir != nx {
		goto ek
	}
	dS = bs
el:
	iw = bt + 8
	if iw != br {
		bs = dS
		bt = iw
		goto ej
	}
	ny = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	nz = *(*int32)(unsafe.Add(a, uint32(aS)+4))
	bu = dS
	bv = nz
	aU = ny
	goto A
ek:
	n1 = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(bs))) = n1
	dS = bs + 8
	goto el
bG:
	nF = *(*int32)(unsafe.Add(a, uint32(l4)))
	nG = *(*int32)(unsafe.Add(a, uint32(nF)))
	iy = nG
	goto bH
}
func Fn6721(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, jt, c, ju, bN, eX, eY, eZ, e0, e1, e2, e3, e4, e5, bO, e6 int32
	var jv, e7, jw, bP, e8, bQ, e9, bR, fa, jx, fb, fc, a0, bS, bT, az int32
	var V, bU, fd, fe, jy, ff, bV, bW, fg, fh, jz, fi, fj, jA, fk, fl int32
	var e, t, aA, fm, bX, a1, G, jB, fn, bY, h, y, fo, fp, fq, W int32
	var z, X, jC, fr, bZ, b0, b1, fs, jD, jE, ft, fu, b2, b3, b4, fv int32
	var fw, fx, b5, fy, b6, Y, jF, fz, b7, b8, b9, fA, jG, jH, fB, fC int32
	var ca, cb, cc, fD, fE, fF, cd, fG, ce, Z, jI, fH, cf, cg, ch, fI int32
	var jJ, jK, fJ, fK, ci, cj, ck, fL, fM, fN, cl, fO, cm, cn, aa, jL int32
	var fP, co, cp, cq, fQ, jM, jN, fR, fS, cr, cs, ct, fT, fU, fV, cu int32
	var fW, cv, fX, ab, v, a2, fY, jO, cw, jP, aB, fZ, a3, a4, f0, f1 int32
	var f2, aC, f3, f4, cx, a5, a6, jQ, jR, f5, cy, cz, cA, f6, jS, jT int32
	var f7, f8, cB, cC, cD, f9, ga, gb, cE, gc, cF, gd, ge, gf, gg, gh int32
	var gi, cG, gj, cH, gk, aD, a7, jU, jV, gl, cI, cJ, cK, gm, jW, jX int32
	var gn, gp, cL, cM, cN, gq, gr, gs, cO, gt, cP, gu, gv, gw, gx, cQ int32
	var gy, cR, cS, jY, aE, ac, l, cT, jZ, j0, j1, j2, gz, j3, j4, j5 int32
	var j6, j7, gA, j8, gB, gC, gD, j9, ka, gE, kb, gF, gG, cU, cV, kc int32
	var w, kd, gH, cW, gI, gJ, gK, cX, ke, kf, gL, kg, kh, gM, ki, kj int32
	var kk, kl, gN, cY, km, kn, ko, gO, a8, i, kp, kq, kr, a9, n, gP int32
	var j, aF, cZ, gQ, gR, gS, ba, gT, gU, c0, bb, ks, kt, gV, c1, c2 int32
	var c3, gW, ku, kv, gX, gY, c4, c5, c6, gZ, g0, g1, c7, g2, c8, c9 int32
	var g3, aG, ad, ae, aH, aI, aJ, kw, da, A, af, g4, aK, aL, H, g5 int32
	var g6, ag, bc, kx, ky, g7, db, g8, dc, dd, g9, kz, kA, ha, hb, de int32
	var df, dg, hc, hd, he, dh, hf, di, bd, hg, dj, dk, hh, hi, hj, be int32
	var hk, hl, dl, bf, kB, kC, hm, dm, dn, do, hn, kD, kE, ho, hp, dp int32
	var dq, dr, hq, hr, hs, ds, ht, dt, du, hu, aM, ah, ai, aN, aO, aP int32
	var kF, dv, B, aj, hv, aQ, aR, I, hw, hx, ak, bg, kG, kH, hy, dw int32
	var hz, dx, dy, hA, kI, kJ, hB, hC, dz, dA, dB, hD, hE, hF, dC, hG int32
	var dD, bh, hH, hI, kK, dE, hJ, hK, hL, bi, hM, hN, dF, bj, kL, kM int32
	var hO, dG, dH, dI, hP, kN, kO, hQ, hR, dJ, dK, dL, hS, hT, hU, dM int32
	var hV, dN, dO, hW, aS, al, am, aT, aU, aV, kP, dP, C, an, hX, aW int32
	var aX, J, hY, hZ, ao, bk, kQ, kR, h0, dQ, h1, dR, dS, h2, kS, kT int32
	var h3, h4, dT, dU, dV, h5, h6, h7, dW, h8, dX, bl, bm, dY, kU, bn int32
	var h9, dZ, kV, kW, kX, kY, kZ, d0, k0, d1, k1, ia, bo, k2, o, d2 int32
	var k3, k4, k5, k6, ib, k7, k8, k9, la, lb, lc, ic, ld, id, ie, ig int32
	var le, lf, ih, lg, ii, ij, d3, d4, lh, x, li, ik, d5, il, im, in int32
	var d6, lj, lk, io, ll, lm, ip, ln, lo, lp, lq, iq, d7, lr, ls, lt int32
	var ir, lu, d8, is, it, lv, lw, lx, p, q, K, ly, iu, r, lz, iv int32
	var iw, d9, ix, lA, iy, bp, ap, iz, ea, eb, lB, iA, ec, ed, bq, ee int32
	var iB, lC, iC, br, iD, iE, bs, aq, iF, ef, eg, iG, bt, eh, bu, ei int32
	var L, u, iH, iI, iJ, lD, lE, iK, iL, iM, lF, d, s, bv, lG, iN int32
	var iO, lH, ej, iP, bw, iQ, aY, N, bx, ek, by, iR, el, iS, em, iT int32
	var iU, en, lI, iV, iW, iX, iY, eo, ep, iZ, eq, i0, lJ, ar, er, es int32
	var et, eu, i1, i2, ev, lK, i3, i4, lL, bz, lM, ew, ex, lN, lO, ey int32
	var ez, eA, D, lP, i5, lQ, eB, i6, bA, i7, aZ, eC, bB, i8, eD, i9 int32
	var eE, ja, jb, eF, lR, jc, jd, je, jf, eG, eH, jg, eI, jh, lS, as int32
	var eJ, eK, eL, eM, ji, jj, eN, lT, jk, eO, eP, lU, lV, eQ, eR, eS int32
	var E, lW, jl, lX, bC, jm, lY, k, lZ, l3, l4, f, g int32
	var jn, F, bD, l5, l6, l7, l8, l9, ma, mb, mc, jo, md, me, mf, at int64
	var au, mg, mh, O, P, mi, bE, jp, mj, mk, ml, av, aw, mm, mn, Q int64
	var R, mo, bF, jq, mp, mq, mr, ax, ay, ms, mt, S, T, mu, bG, jr int64
	var mv, mw, mx, eT, eU, my, mz, bH, bI, mA, bJ, js, mB, mC, mD, eV int64
	var eW, mE, mF, bK, bL, mG, bM, mH, mI, mJ, mK int64
	_, _ = km, lr
	U = 0
	jt = m.G0
	c = jt - 32
	m.G0 = c
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bN = *(*int32)(unsafe.Add(a, uint32(ju)+uint32(_consts[76])))
	switch l2 - 1 {
	case 0:
		goto aB
	case 1:
		goto aC
	case 2:
		goto aD
	default:
	}
	if uint32(l2) < 1073741823 {
		goto F
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	e7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jv + e7
	m.StepsLeft = b - 1
	Fn11038(m, l0, 129, 0, e7)
	a = m.M
	b = m.StepsLeft
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	*(*int32)(unsafe.Add(a, uint32(l0)+160)) = jw - 1
	f = c
	g = U
a:
	m.G0 = f + 32
	m.StepsLeft = b
	return g
q:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	fm = *(*int32)(unsafe.Add(a, uint32(aA)+1888))
	if fm != 0 {
		W = fm
		goto r
	}
	bX = 1
	jn = base.I64_extend_i32_u(bX) * base.I64_extend_i32_u(int32(131072))
	if base.I32_wrap_i64(int64(uint64(jn)>>32)) != 0 {
		goto aE
	}
	a1 = base.I32_wrap_i64(jn)
aF:
	m.StepsLeft = b - 1
	G = Fn1061(m, a1)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto G
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(G-4))))
	fn = 0
	if base.B2i32(jB&3 == fn)|base.B2i32(a1 == fn) != 0 {
		goto G
	}
	base.MemoryFill(m, G, int32(0), a1)
G:
	if G == 0 {
		goto aG
	}
	bY = -131072
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = bY + G
	y = 0
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[77]))) = y
	F = 4294967295
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[78]))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[79]))) = y
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[80]))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[81]))) = y
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[82]))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[83]))) = y
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[84]))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[85]))) = y
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[86]))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[87]))) = y
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[88]))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[89]))) = y
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[90]))) = F
	*(*int32)(unsafe.Add(a, uint32(h)+uint32(_consts[91]))) = y
	*(*int64)(unsafe.Add(a, uint32(h)+uint32(_consts[92]))) = F
	fo = bY + 128
	if fo != 0 {
		bY = fo
		goto aH
	}
	fp = *(*int32)(unsafe.Add(a, uint32(aA)+1888))
	*(*int32)(unsafe.Add(a, uint32(aA)+1888)) = G
	if fp == 0 {
		W = G
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, fp)
	a = m.M
	b = m.StepsLeft
	fq = *(*int32)(unsafe.Add(a, uint32(aA)+1888))
	if fq != 0 {
		W = fq
		goto r
	}
	ab = 0
	v = bX
g:
	a2 = t * -1640531527
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jO = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[93])))
	cw = *(*int32)(unsafe.Add(a, uint32(jO)))
	jP = *(*int32)(unsafe.Add(a, uint32(cw)+12))
	if jP == 0 {
		goto aI
	}
	aB = *(*int32)(unsafe.Add(a, uint32(cw)+8))
	fZ = -2
	a3 = a2 & fZ
	if uint32(a2) <= 1 {
		goto aJ
	}
	a4 = a3
aK:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(cw))))
	f1 = int32(uint32(a4) >> (uint(f0) % 32))
	f2 = f1 << 2
	aC = *(*int32)(unsafe.Add(a, uint32(aB+f2)))
	if aC == 0 {
		a9 = a3
		goto h
	}
	f3 = 32 - f0
	if aB != 0 {
		goto aL
	}
	f4 = 0
aM:
	cx = aB + f4<<2
	if aC&-2 != a4 {
		goto s
	}
	a5 = f2 + cx
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	jQ = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	if jQ != l2 {
		goto s
	}
	jR = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	f5 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if f5&64 != 0 {
		goto aN
	}
	cy = jR
aO:
	if f5&1024 != 0 {
		goto aP
	}
	cB = 0
	if e == cB {
		cF = cB
		goto H
	}
	cC = cy
	cD = l1
	f9 = e
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(cD))))
	if ga == gb {
		goto aR
	}
	cF = ga - gb
H:
	if cF == 0 {
		aE = aC
		ac = a5
		goto i
	}
s:
	gd = -1
	ge = int32(int64(gd<<(uint(f3)%32)) ^ int64(gd))
	gf = ge & (f1 + 1)
	gg = gf << 2
	gh = aB + gg
	gi = *(*int32)(unsafe.Add(a, uint32(gh)))
	if gi == 0 {
		a9 = a3
		goto h
	}
	cG = gh
	gj = gf
	cH = gi
	gk = 1
	aD = gg + cx
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cH&-2 != a4 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(aD)))
	jU = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	if jU != l2 {
		goto t
	}
	jV = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	gl = *(*int32)(unsafe.Add(a, uint32(a7)))
	if gl&64 != 0 {
		goto aT
	}
	cI = jV
aU:
	if gl&1024 != 0 {
		goto aV
	}
	cL = 0
	if e == cL {
		cP = cL
		goto I
	}
	cM = cI
	cN = l1
	gq = e
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(cM))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	if gr == gs {
		goto aX
	}
	cP = gr - gs
I:
	if cP == 0 {
		cR = cG
		cS = aD
		goto J
	}
t:
	gu = gk + 1
	gv = (gu + gj) & ge
	gw = gv << 2
	gx = cx + gw
	cQ = gw + aB
	gy = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if gy != 0 {
		cG = cQ
		gj = gv
		cH = gy
		gk = gu
		aD = gx
		goto aS
	}
	cR = cQ
	cS = gx
J:
	jY = *(*int32)(unsafe.Add(a, uint32(cR)))
	aE = jY
	ac = cS
i:
	if uint32(aE) < 2 {
		a9 = a3
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(ac)))
	if l == 0 {
		goto e
	}
	cT = l & -1048576
	jZ = *(*int32)(unsafe.Add(a, uint32(cT)))
	if jZ != 0 {
		goto e
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(cT)+32))
	j1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j0)+8))))
	if j1 != 0 {
		goto aY
	}
	gA = cT - -64
	j8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gA+int32(uint32(l)>>6)&16380-256)))))
	gB = int32(uint32(l) >> 3)
	if int32(uint32(j8)>>(uint(gB)%32))&1 != 0 {
		goto e
	}
	gC = 1
	gD = gB&131071 + gC
	j9 = 0
	ka = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gA+int32(uint32(gD)>>3)&32764-256)))))
	if int32(uint32(ka)>>(uint(gD)%32))&gC == j9 {
		goto e
	}
	gE = 7
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	gF = *(*int32)(unsafe.Add(a, uint32(kb<<2)+uint32(_consts[45])))
	if uint32(gE) <= uint32(gF) {
		goto aZ
	}
	gG = gF
a0:
	cU = l | gG
	cV = 0
	kc = m.G0
	w = kc - 16
	m.G0 = w
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(cV)
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(cV)
	kd = m.G1
	gH = *(*int32)(unsafe.Add(a, uint32(kd+172)))
	if gH != 0 {
		goto a1
	}
	gK = cV
a2:
	cX = cU & -1048576
	ke = *(*int32)(unsafe.Add(a, uint32(cX)))
	if ke == 0 {
		goto a3
	}
	kf = *(*int32)(unsafe.Add(a, uint32(cU&-8-8)))
	gL = kf & -4
a4:
	kg = *(*int32)(unsafe.Add(a, uint32(gL)))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+12))
	if kh != 1 {
		goto a5
	}
	gN = gK
a6:
	if gN == 0 {
		goto K
	}
	cY = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cY == 0 {
		goto K
	}
	km = 8
	kn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cY)+8))))
	ko = kn - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cY)+8)), uint32(ko))
K:
	m.G0 = w + 16
e:
	a8 = *(*int32)(unsafe.Add(a, uint32(ac)))
	if v != 0 {
		f = c
		g = a8
		goto a
	}
	l9 = int64(*(*uint32)(unsafe.Add(a, uint32(a8)+4)))
	i = ab + t&2047<<6
	kp = *(*int32)(unsafe.Add(a, uint32(i)+40))
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = kp
	ma = *(*int64)(unsafe.Add(a, uint32(i)+32))
	*(*int64)(unsafe.Add(a, uint32(i)+48)) = ma
	mb = *(*int64)(unsafe.Add(a, uint32(i)+16))
	mc = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = mc
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = mb
	kq = *(*int32)(unsafe.Add(a, uint32(i)+24))
	kr = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = kr
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = kq
	*(*int64)(unsafe.Add(a, uint32(i))) = base.I64_extend_i32_u(t) | l9<<32
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = a8
	f = c
	g = a8
	goto a
L:
	fd = 1
	fe = az + fd
	if (V-az)&fd != 0 {
		goto a7
	}
	ff = az
	bV = bU
a8:
	if fe == V {
		e = V
		t = bV
		goto q
	}
	bW = ff
	fg = bV
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = l1 + bW
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(fh))))
	fi = 5
	fj = -1640531527
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(fh+1))))
	fk = (base.I32_rotl((jz^base.I32_rotl(fg, fi))*fj, fi) ^ jA) * fj
	fl = bW + 2
	if V != fl {
		bW = fl
		fg = fk
		goto a9
	}
	e = V
	t = fk
	goto q
M:
	if uint32(a0) <= uint32(bT) {
		e = a0
		t = bS
		goto q
	}
	az = bT
	V = a0
	bU = bS
	goto L
N:
	bR = U
	fa = U
ba:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l1+bR)))
	fb = (jx ^ base.I32_rotl(fa, int32(5))) * -1640531527
	fc = bR + 4
	if uint32(fc) < uint32(bQ) {
		bR = fc
		fa = fb
		goto ba
	}
	a0 = e9
	bS = fb
	bT = (bQ-1)&-4 + 4
	goto M
F:
	bP = l2 << 1
	e8 = bP & 2147483644
	if e8 != 0 {
		bQ = e8
		e9 = bP
		goto N
	}
	a0 = bP
	bS = U
	bT = 0
	goto M
c:
	bQ = 4
	e9 = l2 << 1
	goto N
u:
	e6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if e6 != 0 {
		f = c
		g = e6
		goto a
	}
	goto F
aD:
	e2 = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if 1 < uint32((e2-49)&65535) {
		goto c
	}
	e3 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if 9 < uint32((e3-48)&65535) {
		goto c
	}
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if 9 < uint32((e4-48)&65535) {
		goto c
	}
	e5 = e3*10 + e2*100 + e4
	if 5583 < uint32(e5&65535) {
		goto c
	}
	bO = bN + e5&65535<<2 - 3904
	goto u
aC:
	eY = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if 127 < uint32(eY) {
		goto c
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(eY)+uint32(_consts[94]))))
	if eZ == 255 {
		goto c
	}
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	if 127 < uint32(e0) {
		goto c
	}
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+uint32(_consts[94]))))
	if e1 == 255 {
		goto c
	}
	bO = bN + eZ<<8 + e1<<2
	goto u
aB:
	eX = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	if !(255 < uint32(eX)) {
		bO = bN + eX<<2 + 16384
		goto u
	}
	az = U
	V = 2
	bU = U
	goto L
a7:
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(l1+az))))
	ff = fe
	bV = (jy ^ base.I32_rotl(bU, int32(5))) * -1640531527
	goto a8
aG:
	fX = 0
	*(*int32)(unsafe.Add(a, uint32(aA)+1888)) = fX
	ab = fX
	v = bX
	goto g
r:
	bD = base.I64_extend_i32_u(t) | base.I64_extend_i32_u(l2)<<32
	z = W + t&2047<<6
	l5 = *(*int64)(unsafe.Add(a, uint32(z)))
	if bD != l5 {
		goto O
	}
	X = *(*int32)(unsafe.Add(a, uint32(z)+8))
	jC = *(*int32)(unsafe.Add(a, uint32(X)+8))
	fr = *(*int32)(unsafe.Add(a, uint32(X)))
	if fr&64 != 0 {
		goto bb
	}
	bZ = jC
bc:
	if fr&1024 != 0 {
		goto bd
	}
	b2 = 0
	if e == b2 {
		b6 = b2
		goto P
	}
	b3 = bZ
	b4 = l1
	fv = e
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(b3))))
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if fw == fx {
		goto bf
	}
	b6 = fw - fx
P:
	if b6 == 0 {
		f = c
		g = X
		goto a
	}
O:
	l6 = *(*int64)(unsafe.Add(a, uint32(z)+16))
	if l6 != bD {
		goto Q
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)+24))
	jF = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fz = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fz&64 != 0 {
		goto bg
	}
	b7 = jF
bh:
	if fz&1024 != 0 {
		goto bi
	}
	ca = 0
	if e == ca {
		ce = ca
		goto R
	}
	cb = b7
	cc = l1
	fD = e
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(cb))))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(cc))))
	if fE == fF {
		goto bk
	}
	ce = fE - fF
R:
	if ce == 0 {
		f = c
		g = Y
		goto a
	}
Q:
	l7 = *(*int64)(unsafe.Add(a, uint32(z)+32))
	if l7 != bD {
		goto S
	}
	Z = *(*int32)(unsafe.Add(a, uint32(z)+40))
	jI = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	fH = *(*int32)(unsafe.Add(a, uint32(Z)))
	if fH&64 != 0 {
		goto bl
	}
	cf = jI
bm:
	if fH&1024 != 0 {
		goto bn
	}
	ci = 0
	if e == ci {
		cm = ci
		goto T
	}
	cj = cf
	ck = l1
	fL = e
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	if fM == fN {
		goto bp
	}
	cm = fM - fN
T:
	if cm == 0 {
		f = c
		g = Z
		goto a
	}
S:
	cn = 0
	l8 = *(*int64)(unsafe.Add(a, uint32(z)+48))
	if l8 != bD {
		ab = W
		v = cn
		goto g
	}
	aa = *(*int32)(unsafe.Add(a, uint32(z)+56))
	jL = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(aa)))
	if fP&64 != 0 {
		goto bq
	}
	co = jL
br:
	if fP&1024 != 0 {
		goto bs
	}
	cr = 0
	if e == cr {
		cv = cr
		goto U
	}
	cs = co
	ct = l1
	fT = e
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if fU == fV {
		goto bu
	}
	cv = fU - fV
U:
	if cv == 0 {
		f = c
		g = aa
		goto a
	}
	ab = W
	v = cn
	goto g
aE:
	a1 = -1
	goto aF
bb:
	bZ = X + 8
	goto bc
bd:
	if l2 == 0 {
		f = c
		g = X
		goto a
	}
	b0 = l1
	b1 = bZ
	fs = l2
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	if jD != jE {
		goto O
	}
	ft = 1
	fu = fs - ft
	if fu != 0 {
		b0 = b0 + 2
		b1 = b1 + ft
		fs = fu
		goto bv
	}
	f = c
	g = X
	goto a
bf:
	b5 = 1
	fy = fv - b5
	if fy != 0 {
		b3 = b3 + b5
		b4 = b4 + b5
		fv = fy
		goto be
	}
	b6 = b2
	goto P
bg:
	b7 = Y + 8
	goto bh
bi:
	if l2 == 0 {
		f = c
		g = Y
		goto a
	}
	b8 = l1
	b9 = b7
	fA = l2
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if jG != jH {
		goto Q
	}
	fB = 1
	fC = fA - fB
	if fC != 0 {
		b8 = b8 + 2
		b9 = b9 + fB
		fA = fC
		goto bw
	}
	f = c
	g = Y
	goto a
bk:
	cd = 1
	fG = fD - cd
	if fG != 0 {
		cb = cb + cd
		cc = cc + cd
		fD = fG
		goto bj
	}
	ce = ca
	goto R
bl:
	cf = Z + 8
	goto bm
bn:
	if l2 == 0 {
		f = c
		g = Z
		goto a
	}
	cg = l1
	ch = cf
	fI = l2
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(ch))))
	if jJ != jK {
		goto S
	}
	fJ = 1
	fK = fI - fJ
	if fK != 0 {
		cg = cg + 2
		ch = ch + fJ
		fI = fK
		goto bx
	}
	f = c
	g = Z
	goto a
bp:
	cl = 1
	fO = fL - cl
	if fO != 0 {
		cj = cj + cl
		ck = ck + cl
		fL = fO
		goto bo
	}
	cm = ci
	goto T
bq:
	co = aa + 8
	goto br
bs:
	if l2 == 0 {
		f = c
		g = aa
		goto a
	}
	cp = l1
	cq = co
	fQ = l2
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if jM != jN {
		ab = W
		v = cn
		goto g
	}
	fR = 1
	fS = fQ - fR
	if fS != 0 {
		cp = cp + 2
		cq = cq + fR
		fQ = fS
		goto by
	}
	f = c
	g = aa
	goto a
bu:
	cu = 1
	fW = fT - cu
	if fW != 0 {
		cs = cs + cu
		ct = ct + cu
		fT = fW
		goto bt
	}
	cv = cr
	goto U
h:
	n = *(*int32)(unsafe.Add(a, uint32(fY)+uint32(_consts[95])))
	gP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gP
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 0
	if uint32(a2) <= 1 {
		goto bz
	}
	j = a9
bA:
	aF = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if aF == 0 {
		goto bB
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	if dk == 0 {
		goto bC
	}
	jp = *(*int64)(unsafe.Add(a, uint32(aF)))
	hh = base.I32_wrap_i64(jp) & 255
	hi = int32(uint32(j) >> (uint(hh) % 32))
	hj = 2
	be = dk + hi<<(uint(hj)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = be
	hk = 32 - hh
	hl = be + int32(1)<<(uint(hk)%32)<<(uint(hj)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hl
	dl = *(*int32)(unsafe.Add(a, uint32(be)))
	if dl == 0 {
		goto bD
	}
	if dl&-2 != j {
		goto j
	}
	bf = *(*int32)(unsafe.Add(a, uint32(hl)))
	kB = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if kB != l2 {
		goto j
	}
	kC = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	hm = *(*int32)(unsafe.Add(a, uint32(bf)))
	if hm&64 != 0 {
		goto bE
	}
	dm = kC
bF:
	if hm&1024 != 0 {
		goto bG
	}
	dp = 0
	if e == dp {
		dt = dp
		goto V
	}
	dq = dm
	dr = l1
	hq = e
bH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(dq))))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dr))))
	if hr == hs {
		goto bI
	}
	dt = hr - hs
V:
	if dt != 0 {
		goto j
	}
W:
	mk = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bF = mk
X:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	hH = base.I32_wrap_i64(bF)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hH
	hI = base.I32_wrap_i64(int64(uint64(bF) >> 32))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hI
	if hH == 0 {
		goto Y
	}
	kK = *(*int32)(unsafe.Add(a, uint32(hI)))
	if 1 < uint32(kK) {
		goto f
	}
Y:
	dE = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if dE == 0 {
		goto f
	}
	jq = *(*int64)(unsafe.Add(a, uint32(n)))
	hJ = base.I32_wrap_i64(jq) & 255
	hK = int32(uint32(j) >> (uint(hJ) % 32))
	hL = 2
	bi = dE + hK<<(uint(hL)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi
	hM = 32 - hJ
	hN = bi + int32(1)<<(uint(hM)%32)<<(uint(hL)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hN
	dF = *(*int32)(unsafe.Add(a, uint32(bi)))
	if dF == 0 {
		goto bJ
	}
	if dF&-2 != j {
		goto k
	}
	bj = *(*int32)(unsafe.Add(a, uint32(hN)))
	kL = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if kL != l2 {
		goto k
	}
	kM = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	hO = *(*int32)(unsafe.Add(a, uint32(bj)))
	if hO&64 != 0 {
		goto bK
	}
	dG = kM
bL:
	if hO&1024 != 0 {
		goto bM
	}
	dJ = 0
	if e == dJ {
		dN = dJ
		goto Z
	}
	dK = dG
	dL = l1
	hS = e
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(dK))))
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(dL))))
	if hT == hU {
		goto bO
	}
	dN = hT - hU
Z:
	if dN != 0 {
		goto k
	}
aa:
	mq = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bG = mq
ab:
	bm = base.I32_wrap_i64(bG)
	if bm == 0 {
		goto f
	}
	dY = base.I32_wrap_i64(int64(uint64(bG) >> 32))
	kU = *(*int32)(unsafe.Add(a, uint32(dY)))
	if uint32(kU) < 2 {
		goto f
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm)))
	h9 = 0
	dZ = bn & -1048576
	kV = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if kV != 0 {
		d0 = h9
		goto ac
	}
	kW = *(*int32)(unsafe.Add(a, uint32(dZ)+32))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+12))
	if kX != 4 {
		d0 = h9
		goto ac
	}
	m.StepsLeft = b - 1
	Fn3567(m, bn)
	a = m.M
	b = m.StepsLeft
	kY = 0
	kZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dZ+int32(uint32(bn)>>6)&16380-192)))))
	d0 = base.B2i32(int32(uint32(kZ)>>(uint(int32(uint32(bn)>>3))%32))&1 == kY)
ac:
	if d0 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dY
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bm
	ia = dY
	bo = bm
bP:
	k2 = *(*int32)(unsafe.Add(a, uint32(ia)))
	if uint32(k2) < 2 {
		goto ad
	}
	o = *(*int32)(unsafe.Add(a, uint32(bo)))
	if o == 0 {
		goto l
	}
	d2 = o & -1048576
	k3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if k3 != 0 {
		goto l
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(d2)+32))
	k5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k4)+8))))
	if k5 != 0 {
		goto bQ
	}
	ic = d2 - -64
	ld = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ic+int32(uint32(o)>>6)&16380-256)))))
	id = int32(uint32(o) >> 3)
	if int32(uint32(ld)>>(uint(id)%32))&1 != 0 {
		goto l
	}
	ie = 1
	ig = id&131071 + ie
	le = 0
	lf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ic+int32(uint32(ig)>>3)&32764-256)))))
	if int32(uint32(lf)>>(uint(ig)%32))&ie == le {
		goto l
	}
	ih = 7
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	ii = *(*int32)(unsafe.Add(a, uint32(lg<<2)+uint32(_consts[45])))
	if uint32(ih) <= uint32(ii) {
		goto bR
	}
	ij = ii
bS:
	d3 = o | ij
	d4 = 0
	lh = m.G0
	x = lh - 16
	m.G0 = x
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(d4)
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(d4)
	li = m.G1
	ik = *(*int32)(unsafe.Add(a, uint32(li+172)))
	if ik != 0 {
		goto bT
	}
	in = d4
bU:
	d6 = d3 & -1048576
	lj = *(*int32)(unsafe.Add(a, uint32(d6)))
	if lj == 0 {
		goto bV
	}
	lk = *(*int32)(unsafe.Add(a, uint32(d3&-8-8)))
	io = lk & -4
bW:
	ll = *(*int32)(unsafe.Add(a, uint32(io)))
	lm = *(*int32)(unsafe.Add(a, uint32(ll)+12))
	if lm != 1 {
		goto bX
	}
	iq = in
bY:
	if iq == 0 {
		goto ae
	}
	d7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if d7 == 0 {
		goto ae
	}
	lr = 8
	ls = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d7)+8))))
	lt = ls - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d7)+8)), uint32(lt))
ae:
	m.G0 = x + 16
l:
	lu = *(*int32)(unsafe.Add(a, uint32(bo)))
	d = c
	s = lu
	bv = v
v:
	if s == 0 {
		goto bZ
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(s)+1)))
	if lG&128 != 0 {
		goto w
	}
	iN = -2
	iO = int32(uint32(s) >> 3)
	lH = *(*int32)(unsafe.Add(a, uint32(s&-4096)+16))
	ej = iO&511 + lH<<5
	iP = 1
	bw = int32(uint32(ej+iP) >> 15)
	iQ = bw * -1640531527
	if uint32(iQ) <= uint32(iP) {
		goto b0
	}
	aY = iQ & iN
b1:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bx = N + 1864
	ek = 0
	by = *(*int32)(unsafe.Add(a, uint32(N)+1872))
	if by == ek {
		ey = ek
		ez = ek
		goto x
	}
	jr = *(*int64)(unsafe.Add(a, uint32(bx)))
	iR = base.I32_wrap_i64(jr) & 255
	el = int32(uint32(aY) >> (uint(iR) % 32))
	iS = 2
	em = by + el<<(uint(iS)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = em
	iT = 32 - iR
	iU = by + int32(1)<<(uint(iT)%32)<<(uint(iS)%32) + el<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = iU
	en = *(*int32)(unsafe.Add(a, uint32(em)))
	if en == 0 {
		goto b2
	}
	if en&-2 != aY {
		goto af
	}
	lI = *(*int32)(unsafe.Add(a, uint32(iU)))
	if lI != bw {
		goto af
	}
	mw = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bJ = mw
ag:
	ew = base.I32_wrap_i64(int64(uint64(bJ) >> 32))
	ex = base.I32_wrap_i64(bJ)
	if ex == 0 {
		goto b3
	}
	lN = *(*int32)(unsafe.Add(a, uint32(ew)))
	if uint32(lN) < 2 {
		ey = ex
		ez = ew
		goto x
	}
	lO = *(*int32)(unsafe.Add(a, uint32(ex)+4))
	eB = lO
ah:
	if eB != 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	f = d
	g = 0
	goto a
aI:
	a9 = a2 & -2
	goto h
aJ:
	a4 = fZ
	goto aK
aL:
	f4 = int32(1) << (uint(f3) % 32)
	goto aM
aN:
	cy = a6 + 8
	goto aO
aP:
	if l2 == 0 {
		aE = aC
		ac = a5
		goto i
	}
	cz = l1
	cA = cy
	f6 = l2
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(cz))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(cA))))
	if jS != jT {
		goto s
	}
	f7 = 1
	f8 = f6 - f7
	if f8 != 0 {
		cz = cz + 2
		cA = cA + f7
		f6 = f8
		goto b5
	}
	aE = aC
	ac = a5
	goto i
aR:
	cE = 1
	gc = f9 - cE
	if gc != 0 {
		cC = cC + cE
		cD = cD + cE
		f9 = gc
		goto aQ
	}
	cF = cB
	goto H
aT:
	cI = a7 + 8
	goto aU
aV:
	if l2 == 0 {
		cR = cG
		cS = aD
		goto J
	}
	cJ = l1
	cK = cI
	gm = l2
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(cJ))))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(cK))))
	if jW != jX {
		goto t
	}
	gn = 1
	gp = gm - gn
	if gp != 0 {
		cJ = cJ + 2
		cK = cK + gn
		gm = gp
		goto b6
	}
	aE = cH
	ac = aD
	goto i
aX:
	cO = 1
	gt = gq - cO
	if gt != 0 {
		cM = cM + cO
		cN = cN + cO
		gq = gt
		goto aW
	}
	cP = cL
	goto I
aY:
	j2 = 0
	gz = l & -1048576
	j3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gz|int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(j3)>>(uint(int32(uint32(l)>>3))%32))&1 == j2 {
		goto b7
	}
b8:
	goto e
b7:
	j4 = *(*int32)(unsafe.Add(a, uint32(gz)+32))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+4))
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6<<2)+uint32(_consts[45])))
	m.StepsLeft = b - 1
	Fn3508(m, j5, l, j7)
	a = m.M
	b = m.StepsLeft
	goto b8
aZ:
	gG = gE
	goto a0
a1:
	cW = *(*int32)(unsafe.Add(a, uint32(gH)+76))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cW
	if cW != 0 {
		goto b9
	}
ca:
	gJ = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(gJ)
	gK = gJ
	goto a2
b9:
	gI = 0
	m.StepsLeft = b - 1
	Fn1154(m, cW, 8495374, gI, w+8, 31, gI)
	a = m.M
	b = m.StepsLeft
	goto ca
cb:
	gO = 0
	m.StepsLeft = b - 1
	Fn10874(m, gO, gO)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	gL = cX + 32
	goto a4
a5:
	gM = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	ki = *(*int32)(unsafe.Add(a, uint32(gM)+3444))
	if ki == 0 {
		goto cb
	}
	kj = *(*int32)(unsafe.Add(a, uint32(gM)+3440))
	kk = *(*int32)(unsafe.Add(a, uint32(kj)))
	m.StepsLeft = b - 1
	Fn3524(m, kk, cU)
	a = m.M
	b = m.StepsLeft
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	gN = kl
	goto a6
bz:
	j = -2
	goto bA
w:
	if bv != 0 {
		f = d
		g = s
		goto a
	}
	mH = int64(*(*uint32)(unsafe.Add(a, uint32(s)+4)))
	k = ab + t&2047<<6
	lZ = *(*int32)(unsafe.Add(a, uint32(k)+40))
	*(*int32)(unsafe.Add(a, uint32(k)+56)) = lZ
	mI = *(*int64)(unsafe.Add(a, uint32(k)+32))
	*(*int64)(unsafe.Add(a, uint32(k)+48)) = mI
	mJ = *(*int64)(unsafe.Add(a, uint32(k)+16))
	mK = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = mK
	*(*int64)(unsafe.Add(a, uint32(k)+32)) = mJ
	l3 = *(*int32)(unsafe.Add(a, uint32(k)+24))
	l4 = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = l4
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = l3
	*(*int64)(unsafe.Add(a, uint32(k))) = base.I64_extend_i32_u(t) | mH<<32
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	f = d
	g = s
	goto a
x:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aY
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ez
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ey
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bw
	eA = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = b - 1
	D = Fn1061(m, eA)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto ai
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(D-4))))
	i5 = 0
	if base.B2i32(lP&3 == i5)|base.B2i32(eA == i5) != 0 {
		goto ai
	}
	base.MemoryFill(m, D, int32(0), eA)
ai:
	if D != 0 {
		goto cc
	}
cd:
	eB = 0
	goto ah
ce:
	i4 = 0
	lL = m.G0
	bz = lL - 16
	m.G0 = bz
	*(*int32)(unsafe.Add(a, uint32(bz)+4)) = i4
	*(*int32)(unsafe.Add(a, uint32(bz))) = i4
	m.StepsLeft = b - 1
	lM = Fn10873(m, 8584077, bz)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[38])) = lM
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	is = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = is
	it = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	lv = *(*int32)(unsafe.Add(a, uint32(it)+944))
	if lv == is {
		goto ce
	}
	lw = *(*int32)(unsafe.Add(a, uint32(it)+940))
	lx = *(*int32)(unsafe.Add(a, uint32(lw)))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = lx
	m.StepsLeft = b - 1
	p = Fn5984(m, l0, l1, l2, t)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto cf
	}
	q = 0
	K = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(K-11) < 4294967286 {
		u = q
		goto b
	}
	ly = *(*int32)(unsafe.Add(a, uint32(p)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(p)))
	if iu&64 != 0 {
		goto cg
	}
	r = ly
ch:
	if iu&1024 != 0 {
		goto ci
	}
	lC = int32(*(*uint16)(unsafe.Add(a, uint32(r))))
	iC = lC - 48
	if 9 < uint32(iC&65535) {
		u = q
		goto b
	}
	br = iC & 255
	if br == 0 {
		goto cj
	}
	if uint32(K) < 2 {
		L = br
		goto d
	}
	iD = r + K<<1
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(r)+2)))
	if 9 < uint32((iE-48)&65535) {
		goto ck
	}
	bs = br
	aq = r + 4
	iF = iE
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = iF & 15
	eg = ef + bs*10
	if uint32(iD) <= uint32(aq) {
		bt = eg
		eh = aq
		bu = bs
		ei = ef
		goto aj
	}
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if uint32((iG-48)&65535) <= 9 {
		bs = eg
		aq = aq + 2
		iF = iG
		goto cl
	}
	bt = eg
	eh = aq
	bu = bs
	ei = ef
aj:
	if eh != iD {
		u = q
		goto b
	}
	if uint32(bu) < 429496729 {
		L = bt
		goto d
	}
	if base.B2i32(bu == 429496729)&base.B2i32(uint32(ei) < 5) == 0 {
		u = q
		goto b
	}
	L = bt
d:
	*(*int32)(unsafe.Add(a, uint32(c+8))) = L
	u = 1
b:
	if u == 0 {
		goto y
	}
	iH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	iI = *(*int32)(unsafe.Add(a, uint32(p)))
	iJ = iI | 512
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(iJ))
	if iI&2048|base.B2i32(65535 < uint32(iH)) != 0 {
		goto y
	}
	lD = iH<<16 | iJ | 2048
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p))), uint32(lD))
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = d8
	if d8 != 0 {
		goto cm
	}
	iK = 0
cn:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = iK
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	if p != 0 {
		goto co
	}
cp:
	d = c
	s = 0
	bv = v
	goto v
ak:
	if d1 == 0 {
		goto ad
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ia = k1
	bo = d1
	goto bP
bB:
	cZ = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if cZ != 0 {
		goto cq
	}
	hg = 0
	dj = gP
cr:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = hg
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = dj
	d1 = dj
	goto ak
cq:
	jo = *(*int64)(unsafe.Add(a, uint32(n)))
	gQ = base.I32_wrap_i64(jo) & 255
	gR = int32(uint32(j) >> (uint(gQ) % 32))
	gS = 2
	ba = cZ + gR<<(uint(gS)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ba
	gT = 32 - gQ
	gU = ba + int32(1)<<(uint(gT)%32)<<(uint(gS)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = gU
	c0 = *(*int32)(unsafe.Add(a, uint32(ba)))
	if c0 == 0 {
		goto cs
	}
	if c0&-2 != j {
		goto m
	}
	bb = *(*int32)(unsafe.Add(a, uint32(gU)))
	ks = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if ks != l2 {
		goto m
	}
	kt = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	gV = *(*int32)(unsafe.Add(a, uint32(bb)))
	if gV&64 != 0 {
		goto ct
	}
	c1 = kt
cu:
	if gV&1024 != 0 {
		goto cv
	}
	c4 = 0
	if e == c4 {
		c8 = c4
		goto al
	}
	c5 = c1
	c6 = l1
	gZ = e
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	if g0 == g1 {
		goto cx
	}
	c8 = g0 - g1
al:
	if c8 != 0 {
		goto m
	}
am:
	me = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bE = me
an:
	hg = base.I32_wrap_i64(int64(uint64(bE) >> 32))
	dj = base.I32_wrap_i64(bE)
	goto cr
cs:
	md = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bE = md
	goto an
m:
	c9 = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(c9)
	g3 = -1
	mf = *(*int64)(unsafe.Add(a, uint32(c)))
	aG = ba
	ad = c0
	ae = cZ
	aH = gR
	aI = c9
	aJ = c9
	at = jo
	au = mf
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ != 0 {
		da = c
		A = ae
		O = at
		P = au
		af = 1
		goto ao
	}
	if ad == 1 {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(aG))) = ad | 1
	mh = *(*int64)(unsafe.Add(a, uint32(n)))
	kw = *(*int32)(unsafe.Add(a, uint32(n)+8))
	da = c + 8
	A = kw
	O = mh
	P = au
	af = 0
ao:
	g4 = 1
	aK = aI + g4
	aL = (aK + aH) & int32(int64(g3<<(uint(gT)%32))^int64(g3))
	H = A + aL<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = H
	if A != 0 {
		goto cz
	}
	g5 = 0
cA:
	g6 = H + g5<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g6
	ag = *(*int32)(unsafe.Add(a, uint32(H)))
	if ag == 0 {
		bd = da
		goto z
	}
	if ag&-2 != j {
		aG = H
		ad = ag
		ae = A
		aH = aL
		aI = aK
		aJ = af
		at = O
		au = P
		goto n
	}
	bc = *(*int32)(unsafe.Add(a, uint32(g6)))
	kx = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	if kx != l2 {
		aG = H
		ad = ag
		ae = A
		aH = aL
		aI = aK
		aJ = af
		at = O
		au = P
		goto n
	}
	ky = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	g7 = *(*int32)(unsafe.Add(a, uint32(bc)))
	if g7&64 != 0 {
		goto cB
	}
	db = ky
cC:
	if g7&1024 != 0 {
		goto cD
	}
	de = 0
	if e == de {
		di = de
		goto ap
	}
	df = db
	dg = l1
	hc = e
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	he = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if hd == he {
		goto cF
	}
	di = hd - he
ap:
	if di != 0 {
		aG = H
		ad = ag
		ae = A
		aH = aL
		aI = aK
		aJ = af
		at = O
		au = P
		goto n
	}
	bd = c + 8
z:
	*(*int64)(unsafe.Add(a, uint32(c))) = P
	mi = *(*int64)(unsafe.Add(a, uint32(bd)))
	bE = mi
	goto an
ct:
	c1 = bb + 8
	goto cu
cv:
	if l2 == 0 {
		goto am
	}
	c2 = l1
	c3 = c1
	gW = l2
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ku = int32(*(*uint16)(unsafe.Add(a, uint32(c2))))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(c3))))
	if ku != kv {
		goto m
	}
	gX = 1
	gY = gW - gX
	if gY != 0 {
		c2 = c2 + 2
		c3 = c3 + gX
		gW = gY
		goto cG
	}
	goto am
cx:
	c7 = 1
	g2 = gZ - c7
	if g2 != 0 {
		c5 = c5 + c7
		c6 = c6 + c7
		gZ = g2
		goto cw
	}
	c8 = c4
	goto al
cy:
	mg = *(*int64)(unsafe.Add(a, uint32(c)+8))
	da = c
	A = ae
	O = at
	P = mg
	af = 1
	goto ao
cz:
	g5 = g4 << (uint(32-base.I32_wrap_i64(O)&255) % 32)
	goto cA
cB:
	db = bc + 8
	goto cC
cD:
	g8 = c + 8
	if l2 == 0 {
		bd = g8
		goto z
	}
	dc = l1
	dd = db
	g9 = l2
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(dc))))
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(dd))))
	if kz != kA {
		aG = H
		ad = ag
		ae = A
		aH = aL
		aI = aK
		aJ = af
		at = O
		au = P
		goto n
	}
	ha = 1
	hb = g9 - ha
	if hb != 0 {
		dc = dc + 2
		dd = dd + ha
		g9 = hb
		goto cH
	}
	bd = g8
	goto z
cF:
	dh = 1
	hf = hc - dh
	if hf != 0 {
		df = df + dh
		dg = dg + dh
		hc = hf
		goto cE
	}
	di = de
	goto ap
f:
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	d1 = k0
	goto ak
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	goto Y
bD:
	mj = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bF = mj
	goto X
j:
	du = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(du)
	hu = -1
	ml = *(*int64)(unsafe.Add(a, uint32(c)))
	aM = be
	ah = dl
	ai = dk
	aN = hi
	aO = du
	aP = du
	av = jp
	aw = ml
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP != 0 {
		dv = c
		B = ai
		Q = av
		R = aw
		aj = 1
		goto aq
	}
	if ah == 1 {
		goto cI
	}
	*(*int32)(unsafe.Add(a, uint32(aM))) = ah | 1
	mn = *(*int64)(unsafe.Add(a, uint32(aF)))
	kF = *(*int32)(unsafe.Add(a, uint32(aF)+8))
	dv = c + 8
	B = kF
	Q = mn
	R = aw
	aj = 0
aq:
	hv = 1
	aQ = aO + hv
	aR = (aQ + aN) & int32(int64(hu<<(uint(hk)%32))^int64(hu))
	I = B + aR<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	if B != 0 {
		goto cJ
	}
	hw = 0
cK:
	hx = I + hw<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hx
	ak = *(*int32)(unsafe.Add(a, uint32(I)))
	if ak == 0 {
		bh = dv
		goto A
	}
	if ak&-2 != j {
		aM = I
		ah = ak
		ai = B
		aN = aR
		aO = aQ
		aP = aj
		av = Q
		aw = R
		goto o
	}
	bg = *(*int32)(unsafe.Add(a, uint32(hx)))
	kG = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if kG != l2 {
		aM = I
		ah = ak
		ai = B
		aN = aR
		aO = aQ
		aP = aj
		av = Q
		aw = R
		goto o
	}
	kH = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(bg)))
	if hy&64 != 0 {
		goto cL
	}
	dw = kH
cM:
	if hy&1024 != 0 {
		goto cN
	}
	dz = 0
	if e == dz {
		dD = dz
		goto ar
	}
	dA = dw
	dB = l1
	hD = e
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(dA))))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	if hE == hF {
		goto cP
	}
	dD = hE - hF
ar:
	if dD != 0 {
		aM = I
		ah = ak
		ai = B
		aN = aR
		aO = aQ
		aP = aj
		av = Q
		aw = R
		goto o
	}
	bh = c + 8
A:
	*(*int64)(unsafe.Add(a, uint32(c))) = R
	mo = *(*int64)(unsafe.Add(a, uint32(bh)))
	bF = mo
	goto X
bE:
	dm = bf + 8
	goto bF
bG:
	if l2 == 0 {
		goto W
	}
	dn = l1
	do = dm
	hn = l2
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = int32(*(*uint16)(unsafe.Add(a, uint32(dn))))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(do))))
	if kD != kE {
		goto j
	}
	ho = 1
	hp = hn - ho
	if hp != 0 {
		dn = dn + 2
		do = do + ho
		hn = hp
		goto cQ
	}
	goto W
bI:
	ds = 1
	ht = hq - ds
	if ht != 0 {
		dq = dq + ds
		dr = dr + ds
		hq = ht
		goto bH
	}
	dt = dp
	goto V
cI:
	mm = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dv = c
	B = ai
	Q = av
	R = mm
	aj = 1
	goto aq
cJ:
	hw = hv << (uint(32-base.I32_wrap_i64(Q)&255) % 32)
	goto cK
cL:
	dw = bg + 8
	goto cM
cN:
	hz = c + 8
	if l2 == 0 {
		bh = hz
		goto A
	}
	dx = l1
	dy = dw
	hA = l2
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kI = int32(*(*uint16)(unsafe.Add(a, uint32(dx))))
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(dy))))
	if kI != kJ {
		aM = I
		ah = ak
		ai = B
		aN = aR
		aO = aQ
		aP = aj
		av = Q
		aw = R
		goto o
	}
	hB = 1
	hC = hA - hB
	if hC != 0 {
		dx = dx + 2
		dy = dy + hB
		hA = hC
		goto cR
	}
	bh = hz
	goto A
cP:
	dC = 1
	hG = hD - dC
	if hG != 0 {
		dA = dA + dC
		dB = dB + dC
		hD = hG
		goto cO
	}
	dD = dz
	goto ar
bJ:
	mp = *(*int64)(unsafe.Add(a, uint32(c)+8))
	bG = mp
	goto ab
k:
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(dO)
	hW = -1
	mr = *(*int64)(unsafe.Add(a, uint32(c)))
	aS = bi
	al = dF
	am = dE
	aT = hK
	aU = dO
	aV = dO
	ax = jq
	ay = mr
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV != 0 {
		dP = c
		C = am
		S = ax
		T = ay
		an = 1
		goto as
	}
	if al == 1 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(aS))) = al | 1
	mt = *(*int64)(unsafe.Add(a, uint32(n)))
	kP = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dP = c + 8
	C = kP
	S = mt
	T = ay
	an = 0
as:
	hX = 1
	aW = aU + hX
	aX = (aW + aT) & int32(int64(hW<<(uint(hM)%32))^int64(hW))
	J = C + aX<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = J
	if C != 0 {
		goto cT
	}
	hY = 0
cU:
	hZ = J + hY<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = hZ
	ao = *(*int32)(unsafe.Add(a, uint32(J)))
	if ao == 0 {
		bl = dP
		goto B
	}
	if ao&-2 != j {
		aS = J
		al = ao
		am = C
		aT = aX
		aU = aW
		aV = an
		ax = S
		ay = T
		goto p
	}
	bk = *(*int32)(unsafe.Add(a, uint32(hZ)))
	kQ = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	if kQ != l2 {
		aS = J
		al = ao
		am = C
		aT = aX
		aU = aW
		aV = an
		ax = S
		ay = T
		goto p
	}
	kR = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	h0 = *(*int32)(unsafe.Add(a, uint32(bk)))
	if h0&64 != 0 {
		goto cV
	}
	dQ = kR
cW:
	if h0&1024 != 0 {
		goto cX
	}
	dT = 0
	if e == dT {
		dX = dT
		goto at
	}
	dU = dQ
	dV = l1
	h5 = e
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	if h6 == h7 {
		goto cZ
	}
	dX = h6 - h7
at:
	if dX != 0 {
		aS = J
		al = ao
		am = C
		aT = aX
		aU = aW
		aV = an
		ax = S
		ay = T
		goto p
	}
	bl = c + 8
B:
	*(*int64)(unsafe.Add(a, uint32(c))) = T
	mu = *(*int64)(unsafe.Add(a, uint32(bl)))
	bG = mu
	goto ab
bK:
	dG = bj + 8
	goto bL
bM:
	if l2 == 0 {
		goto aa
	}
	dH = l1
	dI = dG
	hP = l2
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kN = int32(*(*uint16)(unsafe.Add(a, uint32(dH))))
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if kN != kO {
		goto k
	}
	hQ = 1
	hR = hP - hQ
	if hR != 0 {
		dH = dH + 2
		dI = dI + hQ
		hP = hR
		goto c0
	}
	goto aa
bO:
	dM = 1
	hV = hS - dM
	if hV != 0 {
		dK = dK + dM
		dL = dL + dM
		hS = hV
		goto bN
	}
	dN = dJ
	goto Z
cS:
	ms = *(*int64)(unsafe.Add(a, uint32(c)+8))
	dP = c
	C = am
	S = ax
	T = ms
	an = 1
	goto as
cT:
	hY = hX << (uint(32-base.I32_wrap_i64(S)&255) % 32)
	goto cU
cV:
	dQ = bk + 8
	goto cW
cX:
	h1 = c + 8
	if l2 == 0 {
		bl = h1
		goto B
	}
	dR = l1
	dS = dQ
	h2 = l2
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if kS != kT {
		aS = J
		al = ao
		am = C
		aT = aX
		aU = aW
		aV = an
		ax = S
		ay = T
		goto p
	}
	h3 = 1
	h4 = h2 - h3
	if h4 != 0 {
		dR = dR + 2
		dS = dS + h3
		h2 = h4
		goto c1
	}
	bl = h1
	goto B
cZ:
	dW = 1
	h8 = h5 - dW
	if h8 != 0 {
		dU = dU + dW
		dV = dV + dW
		h5 = h8
		goto cY
	}
	dX = dT
	goto at
bQ:
	k6 = 0
	ib = o & -1048576
	k7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ib|int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(k7)>>(uint(int32(uint32(o)>>3))%32))&1 == k6 {
		goto c2
	}
c3:
	lc = *(*int32)(unsafe.Add(a, uint32(bo)))
	d = c
	s = lc
	bv = v
	goto v
c2:
	k8 = *(*int32)(unsafe.Add(a, uint32(ib)+32))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+4))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	lb = *(*int32)(unsafe.Add(a, uint32(la<<2)+uint32(_consts[45])))
	m.StepsLeft = b - 1
	Fn3508(m, k9, o, lb)
	a = m.M
	b = m.StepsLeft
	goto c3
bR:
	ij = ih
	goto bS
bT:
	d5 = *(*int32)(unsafe.Add(a, uint32(ik)+76))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = d5
	if d5 != 0 {
		goto c4
	}
c5:
	im = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(im)
	in = im
	goto bU
c4:
	il = 0
	m.StepsLeft = b - 1
	Fn1154(m, d5, 8495374, il, x+8, 31, il)
	a = m.M
	b = m.StepsLeft
	goto c5
c6:
	ir = 0
	m.StepsLeft = b - 1
	Fn10874(m, ir, ir)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	io = d6 + 32
	goto bW
bX:
	ip = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	ln = *(*int32)(unsafe.Add(a, uint32(ip)+3444))
	if ln == 0 {
		goto c6
	}
	lo = *(*int32)(unsafe.Add(a, uint32(ip)+3440))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	m.StepsLeft = b - 1
	Fn3524(m, lp, d3)
	a = m.M
	b = m.StepsLeft
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	iq = lq
	goto bY
cf:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto y
cg:
	r = p + 8
	goto ch
cj:
	if K != 1 {
		u = q
		goto b
	}
	L = 0
	goto d
c7:
	if K == 1 {
		L = 0
		goto d
	}
	u = q
	goto b
ci:
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	iv = lz - 48
	iw = iv & 255
	if 9 < uint32(iw) {
		u = q
		goto b
	}
	if iw == 0 {
		goto c7
	}
	d9 = iv & 255
	if uint32(K) < 2 {
		L = d9
		goto d
	}
	ix = r + K
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(r)+1)))
	iy = lA - 48
	if 9 < uint32(iy&255) {
		goto c8
	}
	bp = d9
	ap = r + 2
	iz = iy
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = iz & 255
	eb = ea + bp*10
	if uint32(ix) <= uint32(ap) {
		ec = eb
		ed = ap
		bq = bp
		ee = ea
		goto au
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	iA = lB - 48
	if uint32(iA&255) <= 9 {
		bp = eb
		ap = ap + 1
		iz = iA
		goto c9
	}
	ec = eb
	ed = ap
	bq = bp
	ee = ea
au:
	if ed != ix {
		u = q
		goto b
	}
	iB = 429496729
	if base.B2i32(bq == iB)&base.B2i32(uint32(ee) < 5)|base.B2i32(uint32(bq) < uint32(iB)) != 0 {
		L = ec
		goto d
	}
	u = q
	goto b
c8:
	ec = d9
	ed = r + 1
	bq = 0
	ee = q
	goto au
ck:
	bt = br
	eh = r + 2
	bu = 0
	ei = q
	goto aj
cm:
	lE = *(*int32)(unsafe.Add(a, uint32(d8)+4))
	iK = lE
	goto cn
co:
	iL = *(*int32)(unsafe.Add(a, uint32(n)+24))
	if iL != 0 {
		goto da
	}
	iM = n
db:
	m.StepsLeft = b - 1
	lF = Fn6719(m, iM, c+16, c+8)
	a = m.M
	b = m.StepsLeft
	if lF != 0 {
		d = c
		s = p
		bv = v
		goto v
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	goto cp
da:
	iM = iL
	goto db
bZ:
	f = d
	g = 0
	goto a
b0:
	aY = iN
	goto b1
b2:
	mv = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bJ = mv
	goto ag
af:
	iV = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(iV)
	iW = -1
	mx = *(*int64)(unsafe.Add(a, uint32(d)+8))
	iX = el
	iY = em
	eo = 1
	ep = by
	iZ = iV
	eq = en
	eT = jr
	eU = mx
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = d + 8
	if iZ != 0 {
		ar = ep
		er = i0
		bH = eT
		bI = eU
		es = 1
		goto av
	}
	if eq == 1 {
		goto dd
	}
	*(*int32)(unsafe.Add(a, uint32(iY))) = eq | 1
	mz = *(*int64)(unsafe.Add(a, uint32(N)+1864))
	lJ = *(*int32)(unsafe.Add(a, uint32(N)+1872))
	ar = lJ
	er = d + 16
	bH = mz
	bI = eU
	es = 0
av:
	et = (iX + eo) & int32(int64(iW<<(uint(iT)%32))^int64(iW))
	eu = ar + et<<2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eu
	if ar != 0 {
		goto de
	}
	i1 = 0
df:
	i2 = ar + i1<<2 + et<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = i2
	ev = *(*int32)(unsafe.Add(a, uint32(eu)))
	if ev != 0 {
		goto dg
	}
	i3 = er
dh:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bI
	mA = *(*int64)(unsafe.Add(a, uint32(i3)))
	bJ = mA
	goto ag
dd:
	my = *(*int64)(unsafe.Add(a, uint32(d)+16))
	ar = ep
	er = i0
	bH = eT
	bI = my
	es = 1
	goto av
de:
	i1 = int32(1) << (uint(32-base.I32_wrap_i64(bH)&255) % 32)
	goto df
aw:
	iX = et
	iY = eu
	eo = eo + 1
	ep = ar
	iZ = es
	eq = ev
	eT = bH
	eU = bI
	goto dc
dg:
	if ev&-2 != aY {
		goto aw
	}
	lK = *(*int32)(unsafe.Add(a, uint32(i2)))
	if lK != bw {
		goto aw
	}
	i3 = d + 16
	goto dh
b3:
	ey = 0
	ez = ew
	goto x
cc:
	*(*int32)(unsafe.Add(a, uint32(d))) = D
	m.StepsLeft = b - 1
	lQ = Fn2607(m, bx, d+16, d+8, d)
	a = m.M
	b = m.StepsLeft
	if lQ == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, D)
		a = m.M
		b = m.StepsLeft
		goto cd
	}
	base.MemoryFill(m, D, int32(0), int32(4096))
	eB = D
	goto ah
C:
	if bC == 0 {
		goto w
	}
	jm = bC + int32(uint32(ej)>>5)&1023<<2
	lY = *(*int32)(unsafe.Add(a, uint32(jm)))
	*(*int32)(unsafe.Add(a, uint32(jm))) = int32(int64(lY) | int64(int32(1)<<(uint(iO)%32)))
	goto w
D:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aZ
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eR
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = eQ
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bA
	eS = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(4096)))
	m.StepsLeft = b - 1
	E = Fn1061(m, eS)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		goto ax
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(E-4))))
	jl = 0
	if base.B2i32(lW&3 == jl)|base.B2i32(eS == jl) != 0 {
		goto ax
	}
	base.MemoryFill(m, E, int32(0), eS)
ax:
	if E != 0 {
		goto di
	}
dj:
	bC = 0
	goto C
E:
	eO = base.I32_wrap_i64(int64(uint64(bM) >> 32))
	eP = base.I32_wrap_i64(bM)
	if eP == 0 {
		goto dk
	}
	lU = *(*int32)(unsafe.Add(a, uint32(eO)))
	if uint32(lU) < 2 {
		eQ = eP
		eR = eO
		goto D
	}
	lV = *(*int32)(unsafe.Add(a, uint32(eP)+4))
	bC = lV
	goto C
b4:
	i6 = -2
	bA = int32(uint32(ej) >> 15)
	i7 = bA * -1640531527
	if uint32(i7) <= 1 {
		goto dl
	}
	aZ = i7 & i6
dm:
	eC = 0
	bB = *(*int32)(unsafe.Add(a, uint32(N)+1872))
	if bB == eC {
		eQ = eC
		eR = eC
		goto D
	}
	js = *(*int64)(unsafe.Add(a, uint32(bx)))
	i8 = base.I32_wrap_i64(js) & 255
	eD = int32(uint32(aZ) >> (uint(i8) % 32))
	i9 = 2
	eE = bB + eD<<(uint(i9)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eE
	ja = 32 - i8
	jb = bB + int32(1)<<(uint(ja)%32)<<(uint(i9)%32) + eD<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jb
	eF = *(*int32)(unsafe.Add(a, uint32(eE)))
	if eF == 0 {
		goto dn
	}
	if eF&-2 != aZ {
		goto ay
	}
	lR = *(*int32)(unsafe.Add(a, uint32(jb)))
	if lR != bA {
		goto ay
	}
	mC = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bM = mC
	goto E
dl:
	aZ = i6
	goto dm
dn:
	mB = *(*int64)(unsafe.Add(a, uint32(d)+16))
	bM = mB
	goto E
ay:
	jc = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(jc)
	jd = -1
	mD = *(*int64)(unsafe.Add(a, uint32(d)+8))
	je = eD
	jf = eE
	eG = 1
	eH = bB
	jg = jc
	eI = eF
	eV = js
	eW = mD
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = d + 8
	if jg != 0 {
		as = eH
		eJ = jh
		bK = eV
		bL = eW
		eK = 1
		goto az
	}
	if eI == 1 {
		goto dp
	}
	*(*int32)(unsafe.Add(a, uint32(jf))) = eI | 1
	mF = *(*int64)(unsafe.Add(a, uint32(N)+1864))
	lS = *(*int32)(unsafe.Add(a, uint32(N)+1872))
	as = lS
	eJ = d + 16
	bK = mF
	bL = eW
	eK = 0
az:
	eL = (je + eG) & int32(int64(jd<<(uint(ja)%32))^int64(jd))
	eM = as + eL<<2
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = eM
	if as != 0 {
		goto dq
	}
	ji = 0
dr:
	jj = as + ji<<2 + eL<<3
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jj
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	if eN != 0 {
		goto ds
	}
	jk = eJ
dt:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bL
	mG = *(*int64)(unsafe.Add(a, uint32(jk)))
	bM = mG
	goto E
dp:
	mE = *(*int64)(unsafe.Add(a, uint32(d)+16))
	as = eH
	eJ = jh
	bK = eV
	bL = mE
	eK = 1
	goto az
dq:
	ji = int32(1) << (uint(32-base.I32_wrap_i64(bK)&255) % 32)
	goto dr
aA:
	je = eL
	jf = eM
	eG = eG + 1
	eH = as
	jg = eK
	eI = eN
	eV = bK
	eW = bL
	goto do
ds:
	if eN&-2 != aZ {
		goto aA
	}
	lT = *(*int32)(unsafe.Add(a, uint32(jj)))
	if lT != bA {
		goto aA
	}
	jk = d + 16
	goto dt
dk:
	eQ = 0
	eR = eO
	goto D
di:
	*(*int32)(unsafe.Add(a, uint32(d))) = E
	m.StepsLeft = b - 1
	lX = Fn2607(m, bx, d+16, d+8, d)
	a = m.M
	b = m.StepsLeft
	if lX == 0 {
		m.StepsLeft = b - 1
		Fn1062(m, E)
		a = m.M
		b = m.StepsLeft
		goto dj
	}
	base.MemoryFill(m, E, int32(0), int32(4096))
	bC = E
	goto C
}
func Fn6832(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ed, oC, c, ee, w, cj, oD, gu, ck, ef, aM, u, eg, gv, ab, oE int32
	var gw, gx, eh, cl, ac, gy, oF, cm, gz, gA, oG, gB, gC, bd, cn, be int32
	var gD, ei, ej, gE, oH, d, gF, oI, bf, aV, gG, gH, gI, gJ, oJ, ek int32
	var oK, gK, oL, oM, gL, oN, gM, co, gN, gO, oO, oP, oQ, ad, gP, ae int32
	var oR, cp, gQ, el, cq, af, gR, oS, cr, gS, gT, oT, gU, gV, bg, cs int32
	var bh, gW, em, en, gX, oU, e, gY, oV, bi, aW, gZ, g0, g1, g2, oW int32
	var eo, oX, g3, oY, oZ, g4, o0, g5, ct, g6, g7, o1, o2, ep, g8, ag int32
	var o3, g9, ha, eq, cu, ah, hb, o4, cv, hc, hd, o5, he, hf, bj, cw int32
	var bk, hg, er, es, hh, o6, f, hi, o7, bl, aX, hj, hk, hl, hm, o8 int32
	var et, o9, hn, pa, pb, ho, pc, hp, cx, hq, hr, pd, pe, pf, pg, ph int32
	var eu, hs, ai, pi, ht, hu, ev, cy, aj, hv, pj, cz, hw, hx, pk, hy int32
	var hz, bm, cA, bn, hA, ew, ex, hB, pl, g, hC, pm, bo, aY, hD, hE int32
	var hF, hG, pn, ey, po, hH, pp, pq, hI, pr, hJ, cB, hK, hL, ps, pt int32
	var hM, U, pu, D, N, ez, bp, hN, hO, eA, hP, hQ, hR, hS, hT, pv int32
	var hU, hV, pw, hW, px, eB, eC, py, pz, hX, hY, pA, pB, pC, hZ, pD int32
	var h0, pE, cC, pF, pG, h1, pH, pI, pJ, pK, eD, h2, ak, pL, h3, h4 int32
	var eE, cD, al, h5, pM, cE, h6, h7, pN, h8, h9, bq, cF, br, ia, eF int32
	var eG, ib, pO, h, ic, pP, bs, aZ, id, ie, ig, ih, pQ, eH, pR, ii int32
	var pS, pT, ij, pU, ik, cG, il, im, pV, pW, in, V, a0, pX, E, cH int32
	var io, pY, pZ, ip, iq, p0, p1, p2, ir, p3, is, p4, cI, p5, p6, it int32
	var p7, p8, p9, eI, iu, am, qa, iv, iw, eJ, cJ, an, ix, qb, cK, iy int32
	var iz, qc, iA, iB, bt, cL, bu, iC, eK, eL, iD, qd, i, iE, qe, bv int32
	var a1, iF, iG, iH, iI, qf, eM, qg, iJ, qh, qi, iK, qj, iL, cM, iM int32
	var iN, qk, ql, iO, W, bw, qm, F, cN, iP, qn, qo, iQ, iR, qp, qq int32
	var qr, iS, qs, iT, qt, cO, qu, qv, iU, bx, cP, qw, x, iV, eN, iW int32
	var ao, qx, iX, iY, eO, cQ, ap, iZ, qy, cR, i0, i1, qz, i2, i3, by int32
	var cS, bz, i4, eP, eQ, i5, qA, j, i6, qB, bA, a2, i7, i8, i9, ja int32
	var qC, eR, qD, jb, qE, qF, jc, qG, jd, cT, je, jf, qH, qI, cU, qJ int32
	var cV, qK, eS, z, eT, eU, qL, jg, qM, X, eV, jh, qN, G, ji, cW int32
	var jj, jk, qO, eW, qP, jl, jm, qQ, qR, qS, jn, qT, jo, qU, cX, qV int32
	var qW, jp, jq, bB, bC, eX, eY, qX, eZ, jr, js, e0, e1, bD, qY, v int32
	var cY, e2, qZ, jt, ju, jv, q0, q1, jw, e3, a3, jx, jy, q2, e4, jz int32
	var jA, q3, e5, e6, jB, e7, e8, q4, q5, q6, Y, e9, jC, q7, H, jD int32
	var cZ, jE, jF, q8, fa, q9, jG, jH, ra, rb, rc, jI, rd, jJ, re, c0 int32
	var rf, rg, fb, jK, aq, rh, c1, jL, fc, c2, ar, jM, ri, c3, jN, jO int32
	var rj, jP, jQ, bE, c4, bF, jR, fd, fe, jS, rk, k, jT, rl, bG, a4 int32
	var jU, jV, jW, jX, rm, ff, rn, jY, ro, rp, jZ, rq, j0, c5, j1, j2 int32
	var rr, rs, rt, aN, ru, Z, rv, c6, j3, as, rw, c7, j4, fg, c8, at int32
	var j5, rx, c9, j6, j7, ry, j8, j9, bH, da, bI, ka, fh, fi, kb, rz int32
	var l, kc, rA, bJ, a5, kd, ke, kf, kg, rB, fj, rC, kh, rD, rE, ki int32
	var rF, kj, db, kk, kl, rG, rH, fk, dc, rI, km, kn, fl, au, ko, dd int32
	var rJ, de, kp, kq, rK, kr, ks, df, bK, bL, kt, ku, kv, kw, dg, rL int32
	var kx, ky, aO, rM, av, rN, I, bM, fm, rO, kz, aw, fn, kA, kB, kC int32
	var fo, dh, rP, rQ, aa, fp, kD, rR, J, kE, di, kF, kG, rS, fq, rT int32
	var kH, kI, rU, rV, rW, kJ, rX, kK, rY, dj, rZ, r0, fr, dk, r1, kL int32
	var kM, fs, ax, kN, dl, r2, dm, kO, kP, r3, kQ, kR, dn, bN, bO, kS int32
	var kT, kU, ft, do, r4, kV, kW, fu, ay, kX, dp, r5, dq, kY, kZ, r6 int32
	var k0, k1, dr, bP, bQ, k2, k3, k4, k5, az, r7, ds, k6, fv, dt, aA int32
	var k7, r8, du, k8, k9, r9, la, lb, bR, dv, bS, lc, fw, fx, ld, sa int32
	var n, le, sb, bT, a6, lf, lg, lh, li, sc, fy, sd, lj, se, sf, lk int32
	var sg, ll, dw, lm, ln, sh, si, lo, aP, lp, fz, fA, fB, dx, fC, dy int32
	var lq, lr, ls, O, lt, bU, aQ, aR, lu, fD, B, aS, sj, lv, lw, fE int32
	var lx, ly, lz, lA, lB, sk, lC, lD, sl, lE, sm, fF, fG, P, lF, lG int32
	var fH, lH, lI, lJ, lK, lL, sn, lM, lN, so, lO, sp, fI, fJ, sq, fK int32
	var sr, lP, lQ, ss, st, su, lR, sv, sw, dz, sx, sy, fL, lS, aB, sz int32
	var lT, lU, fM, dA, aC, lV, sA, dB, lW, lX, sB, lY, lZ, bV, dC, bW int32
	var l1, fN, fO, l2, sC, o, l3, sD, bX, a7, l4, l5, l6, l7, sE, fP int32
	var sF, l8, sG, sH, l9, sI, ma, dD, mb, mc, sJ, sK, dE, md, me, fQ int32
	var sL, mf, sM, fR, mg, bY, mh, aT, K, mi, aU, sN, sO, sP, sQ, mj int32
	var sR, sS, sT, sU, sV, mk, fS, dF, ml, mm, mn, fT, fU, sW, mo, fV int32
	var sX, sY, A, aD, dG, mp, fW, C, mq, mr, sZ, s0, s1, s2, bZ, s3 int32
	var ms, s4, mt, mu, s5, s6, s7, dH, Q, dI, b0, mv, mw, fX, mx, my int32
	var mz, mA, mB, s8, mC, mD, s9, mE, ta, fY, fZ, tb, f0, tc, mF, mG int32
	var td, te, tf, mH, tg, th, dJ, ti, tj, f1, mI, aE, tk, mJ, mK, f2 int32
	var dK, aF, mL, tl, dL, mM, mN, tm, mO, mP, b1, dM, b2, mQ, f3, f4 int32
	var mR, tn, p, mS, to, b3, a8, mT, mU, mV, mW, tp, f5, tq, mX, tr int32
	var ts, mY, tt, mZ, dN, m0, m1, tu, tv, b4, m2, tw, b5, dO, tx, b6 int32
	var dP, ty, b7, dQ, tz, b8, dR, tA, m3, dS, m4, dT, m5, dU, m6, a9 int32
	var f6, m7, aG, tB, m8, m9, f7, dV, aH, na, tC, dW, nb, nc, tD, nd int32
	var ne, b9, dX, ca, nf, f8, f9, ng, tE, q, nh, tF, cb, ba, ni, nj int32
	var nk, nl, tG, ga, tH, nm, tI, tJ, nn, tK, no, dY, np, nq, tL, tM int32
	var gb, nr, aI, tN, ns, nt, gc, dZ, aJ, nu, tO, d0, nv, nw, tP, nx int32
	var ny, cc, d1, cd, nz, gd, ge, nA, tQ, r, nB, tR, ce, bb, nC, nD int32
	var nE, nF, tS, gf, tT, nG, tU, tV, nH, tW, nI, d2, nJ, nK, tX, tY int32
	var gg, gh, gi, gj, L, tZ, nL, t0, t1, t2, nM, t3, t4, nN, t5, t6 int32
	var t7, nO, t8, t9, d3, cf, d4, gk, gl, d5, gm, nP, aK, ua, nQ, nR int32
	var gn, d6, aL, nS, ub, d7, nT, nU, uc, nV, nW, cg, d8, ch, nX, gp int32
	var gq, nY, ud, s, nZ, ue, ci, bc, n0, n1, n2, n3, uf, gr, ug, n4 int32
	var uh, ui, n5, uj, n6, d9, n7, n8, uk, ul, y, um, n9, oa, ob, t int32
	var oc, od, oe, of, og, oh, oi, oj, ok, gs, gt, ol, om, on, oo, op int64
	var un, oq, or, os, ot int64
	var ou, R, ov, ow, ea, ox, eb, uo, up, oy, S, oz, uq, oA, ec, T float64
	var oB float64
	_, _, _, _ = tx, ty, tz, tA
	ed = 0
	oC = m.G0
	c = oC - 128
	m.G0 = c
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(w) <= uint32(ee) {
		ef = ee
		goto X
	}
	cj = ee
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oD = int32(*(*uint8)(unsafe.Add(a, uint32(cj))))
	gu = oD - 9
	if base.B2i32(23 < uint32(gu))|base.B2i32(int32(1)<<(uint(gu)%32)&8388627 == 0) != 0 {
		ef = cj
		goto X
	}
	ck = cj + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ck
	if ck != w {
		cj = ck
		goto aM
	}
	aM = ck
	u = w
aN:
	if uint32(w) <= uint32(u) {
		goto aO
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = u
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	switch oQ - 34 {
	case 0:
		goto aP
	default:
	case 10:
		goto aQ
	case 11, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		goto aR
	case 24:
		goto aS
	case 57:
		goto aT
	case 59:
		goto aU
	case 68:
		goto aV
	case 76:
		goto aW
	case 82:
		goto aX
	case 89:
		goto aY
	case 91:
		goto aZ
	}
	ep = 1
	g8 = 12
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o3 = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	if o3 == ep {
		t = g8
		goto a
	}
	g9 = 1
	ha = *(*int32)(unsafe.Add(a, uint32(ag)+176))
	eq = *(*int32)(unsafe.Add(a, uint32(ag)+172))
	if uint32(ha) < uint32(eq) {
		goto a0
	}
	er = g9
	es = ep
a1:
	hh = 8459872
	o6 = m.G0
	f = o6 - 224
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = es
	hi = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, f+213, hi, f+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = er
	m.StepsLeft = b - 1
	Fn2728(m, f+202, hi, f+32)
	a = m.M
	b = m.StepsLeft
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+4)))
	if o7 == 1 {
		goto a2
	}
	pe = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = hh
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = f + 213
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = f + 202
	m.StepsLeft = b - 1
	Fn1069(m, pe, 87, f+16)
	a = m.M
	b = m.StepsLeft
a3:
	m.G0 = f + 224
	t = g8
a:
	m.G0 = c + 128
	m.StepsLeft = b
	return t
X:
	aM = ef
	u = ef
	goto aN
aO:
	eg = 1
	gv = 12
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oE = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	if oE == eg {
		t = gv
		goto a
	}
	gw = 1
	gx = *(*int32)(unsafe.Add(a, uint32(ab)+176))
	eh = *(*int32)(unsafe.Add(a, uint32(ab)+172))
	if uint32(gx) < uint32(eh) {
		goto a4
	}
	ei = gw
	ej = eg
a5:
	gE = 8536476
	oH = m.G0
	d = oH - 224
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ej
	gF = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, d+213, gF, d+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ei
	m.StepsLeft = b - 1
	Fn2728(m, d+202, gF, d+32)
	a = m.M
	b = m.StepsLeft
	oI = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if oI == 1 {
		goto a6
	}
	oP = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = gE
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 213
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 202
	m.StepsLeft = b - 1
	Fn1069(m, oP, 87, d+16)
	a = m.M
	b = m.StepsLeft
a7:
	m.G0 = d + 224
	t = gv
	goto a
a4:
	cl = gw
	ac = gx
	gy = eg
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oF = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	switch oF - 10 {
	case 0:
		goto a9
	default:
	case 3:
		goto ba
	}
	bd = cl
	cn = ac
	be = gy + 1
n:
	gD = cn + 1
	if uint32(gD) < uint32(eh) {
		cl = bd
		ac = gD
		gy = be
		goto a8
	}
	ei = bd
	ej = be
	goto a5
a9:
	gC = 1
	bd = cl + gC
	cn = ac
	be = gC
	goto n
ba:
	cm = 1
	gz = cl + cm
	gA = ac + cm
	if uint32(eh) <= uint32(gA) {
		bd = gz
		cn = ac
		be = cm
		goto n
	}
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+1)))
	if oG == 10 {
		goto bb
	}
	gB = ac
bc:
	bd = gz
	cn = gB
	be = cm
	goto n
bb:
	gB = gA
	goto bc
a6:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	bf = 0
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = bf
	aV = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = aV
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = aV
	gG = *(*int32)(unsafe.Add(a, uint32(aV)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = gG + 7456
	*(*uint8)(unsafe.Add(a, uint32(d)+144)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(d)+92)) = uint8(bf)
	*(*int64)(unsafe.Add(a, uint32(d)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(d)+164)) = uint8(bf)
	*(*uint8)(unsafe.Add(a, uint32(d)+172)) = uint8(bf)
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = aV + 184
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = d + 88
	gH = *(*int32)(unsafe.Add(a, uint32(aV)+88))
	if gH != 0 {
		goto bd
	}
be:
	ek = 1
Y:
	oK = *(*int32)(unsafe.Add(a, uint32(aV+ek<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = oK
	gK = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+84)) = uint8(gK)
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = gK
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = ej
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = ei
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+12)))
	oM = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(d))) = gE
	if oL != 0 {
		goto bf
	}
	gL = 8637602
bg:
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = gL
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 202
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 213
	oN = m.G0
	gM = 16
	co = oN - gM
	m.G0 = co
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = d
	m.StepsLeft = b - 1
	Fn6544(m, d+88, d+60, 0, 87, co+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = co + gM
	gN = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if gN != 0 {
		goto bh
	}
bi:
	gO = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if gO != 0 {
		goto bj
	}
bk:
	m.StepsLeft = b - 1
	Fn3107(m, d+88)
	a = m.M
	b = m.StepsLeft
	goto a7
bd:
	gI = 2
	gJ = *(*int32)(unsafe.Add(a, uint32(gG)+568))
	if gJ == 0 {
		ek = gI
		goto Y
	}
	oJ = *(*int32)(unsafe.Add(a, uint32(gH)+296))
	if oJ != gJ {
		ek = gI
		goto Y
	}
	goto be
bf:
	gL = oM
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn1062(m, gN)
	a = m.M
	b = m.StepsLeft
	goto bi
bj:
	oO = *(*int32)(unsafe.Add(a, uint32(d)+196))
	m.StepsLeft = b - 1
	Fn3111(m, d+88, gO, oO)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	goto bk
bl:
	lo = w - ad
	if uint32(lo) < 4 {
		O = ad
		goto Z
	}
	aP = aM + 4
	lp = lo
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aP))))
	if uint32(fz) < 32 {
		goto i
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(aP-1))))
	if uint32(fA) < 32 {
		goto i
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(aP-2))))
	if uint32(fB) < 32 {
		goto i
	}
	dx = 34
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(aP-3))))
	dy = 92
	if base.B2i32(fz == dx)|base.B2i32(uint32(fC) < 32)|(base.B2i32(fA == dx)|base.B2i32(fB == dx))|(base.B2i32(fC == dx)|base.B2i32(fC == dy)|(base.B2i32(fB == dy)|base.B2i32(fA == dy)))|base.B2i32(fz == dy) != 0 {
		goto i
	}
	lq = 4
	lr = aP + lq
	ls = lp - lq
	if 3 < uint32(ls) {
		aP = lr
		lp = ls
		goto bm
	}
	O = lr - 3
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = O
	if uint32(w) <= uint32(O) {
		fQ = O
		goto aa
	}
	lt = w - O
	bU = O
	aQ = aM ^ -1 + O
	aR = O - u + 1
	lu = lt
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	if fD == 92 {
		fQ = bU
		goto aa
	}
	if fD == 34 {
		goto bo
	}
	if uint32(fD) <= 31 {
		goto bp
	}
	dE = 1
	md = bU + dE
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = md
	me = lu - dE
	if me != 0 {
		bU = md
		aQ = aQ + dE
		aR = aR + dE
		lu = me
		goto bn
	}
	fQ = O + lt
aa:
	sL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mf = *(*int32)(unsafe.Add(a, uint32(sL)))
	*(*int32)(unsafe.Add(a, uint32(c))) = mf
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25954168
	sM = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(sM)
	fR = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = fR
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 343597383688
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = mf | 1
	mg = c + 4
	bY = fQ
	mh = w
	aT = ad
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(aT) < uint32(bY) {
		goto br
	}
	A = bY
	aD = mh
bs:
	if uint32(aD) <= uint32(A) {
		goto o
	}
	dG = A + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dG
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if mp != 92 {
		goto bt
	}
	if uint32(aD) <= uint32(dG) {
		goto o
	}
	b4 = A + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = b4
	m2 = 34
	tw = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	switch tw - m2 {
	case 0:
		L = m2
		goto c
	default:
	case 13:
		goto bu
	case 58:
		goto bv
	case 64:
		goto bw
	case 68:
		goto bx
	case 76:
		goto by
	case 80:
		goto bz
	case 82:
		goto bA
	case 83:
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dG
	gb = 1
	nr = 12
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tN = *(*int32)(unsafe.Add(a, uint32(aI)+24))
	if tN == gb {
		y = nr
		goto b
	}
	ns = 1
	nt = *(*int32)(unsafe.Add(a, uint32(aI)+176))
	gc = *(*int32)(unsafe.Add(a, uint32(aI)+172))
	if uint32(nt) < uint32(gc) {
		goto bC
	}
	gd = ns
	ge = gb
bD:
	nA = 8459893
	tQ = m.G0
	r = tQ - 224
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+48)) = ge
	nB = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, r+213, nB, r+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+32)) = gd
	m.StepsLeft = b - 1
	Fn2728(m, r+202, nB, r+32)
	a = m.M
	b = m.StepsLeft
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+4)))
	if tR == 1 {
		goto bE
	}
	tY = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = nA
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = r + 213
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = r + 202
	m.StepsLeft = b - 1
	Fn1069(m, tY, 87, r+16)
	a = m.M
	b = m.StepsLeft
bF:
	m.G0 = r + 224
	y = nr
b:
	um = *(*int32)(unsafe.Add(a, uint32(c)+104))
	switch um - 1 {
	case 0:
		goto bG
	case 1:
		goto bH
	default:
		t = y
		goto a
	}
aR:
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if bx != 45 {
		goto bI
	}
	cP = aM + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cP
	if cP == w {
		goto bJ
	}
	qw = int32(*(*uint8)(unsafe.Add(a, uint32(cP))))
	x = cP
	iV = qw
bK:
	if 10 <= uint32((iV-48)&255) {
		goto bL
	}
	cU = x + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cU
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if base.B2i32(qJ == 48)|base.B2i32(uint32(w) <= uint32(cU)) != 0 {
		z = cU
		goto ab
	}
	cV = cU
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if 9 < uint32((qK-48)&255) {
		z = cV
		goto ab
	}
	eS = cV + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = eS
	if eS != w {
		cV = eS
		goto bM
	}
	z = w
ab:
	if z != w {
		goto bN
	}
bO:
	if uint32(z-x) <= 15 {
		goto bP
	}
	jp = 10
	jq = c + 116
	ow = float64(0)
	if uint32(z) <= uint32(x) {
		goto bQ
	}
	bB = x
	ea = ow
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	eX = bC - 48
	eY = 255
	qX = base.B2i32(uint32(eX&eY) < 10)
	if qX|base.B2i32(uint32((bC&-33-65)&eY) < 26) == 0 {
		goto bS
	}
	if uint32(eX&eY) < 10 {
		eZ = eX
		goto ac
	}
	if uint32((bC-65)&255) <= 25 {
		goto bT
	}
	eZ = bC - 87
ac:
	jr = eZ & 255
	if jp <= jr {
		e0 = bB
		eb = ea
		goto ad
	}
	ox = base.F64_add(base.F64_mul(ea, base.F64_convert_i32_u(jp)), base.F64_convert_i32_u(jr))
	js = bB + 1
	if js != z {
		bB = js
		ea = ox
		goto bR
	}
	e0 = z
	eb = ox
ad:
	*(*int32)(unsafe.Add(a, uint32(jq))) = e0
	*(*float64)(unsafe.Add(a, uint32(c))) = eb
	if base.F64_lt(eb, float64(9.007199254740992e+15)) != 0 {
		e1 = 1
		goto ae
	}
	e1 = 0
ae:
	if e1 != 0 {
		goto af
	}
	bD = *(*int32)(unsafe.Add(a, uint32(c)+116))
	qY = m.G0
	v = qY - 96
	m.G0 = v
	cY = bD - x
	if x == bD {
		goto ag
	}
	e2 = x
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(e2))))
	if qZ != 95 {
		goto bV
	}
	*(*int64)(unsafe.Add(a, uint32(v)+12)) = 137438953472
	ju = v + 20
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = ju
	jv = 0
	if 33 <= uint32(cY) {
		goto bW
	}
	jw = 0
bX:
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = jw + cY
	if uint32(x) < uint32(bD) {
		goto bY
	}
	jA = jv
bZ:
	q3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	gs = 0
	*(*int64)(unsafe.Add(a, uint32(v)+64)) = gs
	e5 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = e5
	*(*int64)(unsafe.Add(a, uint32(v)+72)) = gs
	*(*int64)(unsafe.Add(a, uint32(v)+80)) = gs
	*(*uint16)(unsafe.Add(a, uint32(v)+88)) = uint16(e5)
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = e5
	m.StepsLeft = b - 1
	uo = Fn10893(m, v+56, q3, jA, v+52)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(c))) = uo
	e6 = 1
b0:
	jB = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if jB == ju {
		e8 = e6
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, jB)
	a = m.M
	b = m.StepsLeft
	e8 = e6
ah:
	m.G0 = v + 96
	if e8 != 0 {
		goto af
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)))
	m.StepsLeft = b - 1
	Fn6684(m, q5)
	a = m.M
	b = m.StepsLeft
	t = 11
	goto a
aX:
	if uint32(w-u) < 4 {
		goto p
	}
	p7 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if p7 != 114 {
		goto p
	}
	p8 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if p8 != 117 {
		goto p
	}
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	if p9 == 101 {
		goto b1
	}
p:
	eI = 1
	iu = 12
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qa = *(*int32)(unsafe.Add(a, uint32(am)+24))
	if qa == eI {
		t = iu
		goto a
	}
	iv = 1
	iw = *(*int32)(unsafe.Add(a, uint32(am)+176))
	eJ = *(*int32)(unsafe.Add(a, uint32(am)+172))
	if uint32(iw) < uint32(eJ) {
		goto b2
	}
	eK = iv
	eL = eI
b3:
	iD = 8521471
	qd = m.G0
	i = qd - 224
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+48)) = eL
	iE = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, i+213, iE, i+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = eK
	m.StepsLeft = b - 1
	Fn2728(m, i+202, iE, i+32)
	a = m.M
	b = m.StepsLeft
	qe = int32(*(*uint8)(unsafe.Add(a, uint32(am)+4)))
	if qe == 1 {
		goto b4
	}
	ql = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = iD
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = i + 213
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = i + 202
	m.StepsLeft = b - 1
	Fn1069(m, ql, 87, i+16)
	a = m.M
	b = m.StepsLeft
b5:
	m.G0 = i + 224
	t = iu
	goto a
aV:
	if uint32(w-u) < 5 {
		goto j
	}
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if pH != 97 {
		goto j
	}
	pI = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if pI != 108 {
		goto j
	}
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	if pJ != 115 {
		goto j
	}
	pK = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if pK == 101 {
		goto b6
	}
j:
	eD = 1
	h2 = 12
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pL = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	if pL == eD {
		t = h2
		goto a
	}
	h3 = 1
	h4 = *(*int32)(unsafe.Add(a, uint32(ak)+176))
	eE = *(*int32)(unsafe.Add(a, uint32(ak)+172))
	if uint32(h4) < uint32(eE) {
		goto b7
	}
	eF = h3
	eG = eD
b8:
	ib = 8521471
	pO = m.G0
	h = pO - 224
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = eG
	ic = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, h+213, ic, h+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = eF
	m.StepsLeft = b - 1
	Fn2728(m, h+202, ic, h+32)
	a = m.M
	b = m.StepsLeft
	pP = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+4)))
	if pP == 1 {
		goto b9
	}
	pW = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ib
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = h + 213
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = h + 202
	m.StepsLeft = b - 1
	Fn1069(m, pW, 87, h+16)
	a = m.M
	b = m.StepsLeft
ca:
	m.G0 = h + 224
	t = h2
	goto a
aW:
	if uint32(w-u) < 4 {
		goto q
	}
	pf = int32(*(*uint8)(unsafe.Add(a, uint32(u)+1)))
	if pf != 117 {
		goto q
	}
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	if pg != 108 {
		goto q
	}
	ph = int32(*(*uint8)(unsafe.Add(a, uint32(u)+3)))
	if ph == 108 {
		goto cb
	}
q:
	eu = 1
	hs = 12
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	pi = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	if pi == eu {
		t = hs
		goto a
	}
	ht = 1
	hu = *(*int32)(unsafe.Add(a, uint32(ai)+176))
	ev = *(*int32)(unsafe.Add(a, uint32(ai)+172))
	if uint32(hu) < uint32(ev) {
		goto cc
	}
	ew = ht
	ex = eu
cd:
	hB = 8521471
	pl = m.G0
	g = pl - 224
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+48)) = ex
	hC = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, g+213, hC, g+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = ew
	m.StepsLeft = b - 1
	Fn2728(m, g+202, hC, g+32)
	a = m.M
	b = m.StepsLeft
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+4)))
	if pm == 1 {
		goto ce
	}
	pt = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = hB
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = g + 213
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = g + 202
	m.StepsLeft = b - 1
	Fn1069(m, pt, 87, g+16)
	a = m.M
	b = m.StepsLeft
cf:
	m.G0 = g + 224
	t = hs
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 1
	t = 5
	goto a
aU:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 1
	t = 6
	goto a
aY:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 1
	t = 7
	goto a
aZ:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 1
	t = 8
	goto a
aQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 1
	t = 10
	goto a
aS:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + 1
	t = 9
	goto a
aP:
	ad = aM + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad
	if w != ad {
		goto bl
	}
	gP = 12
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	oR = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if oR == 1 {
		t = gP
		goto a
	}
	cp = 1
	gQ = *(*int32)(unsafe.Add(a, uint32(ae)+176))
	el = *(*int32)(unsafe.Add(a, uint32(ae)+172))
	if uint32(gQ) < uint32(el) {
		goto cg
	}
	em = cp
	en = cp
ch:
	gX = 8482690
	oU = m.G0
	e = oU - 224
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = en
	gY = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, e+213, gY, e+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = em
	m.StepsLeft = b - 1
	Fn2728(m, e+202, gY, e+32)
	a = m.M
	b = m.StepsLeft
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+4)))
	if oV == 1 {
		goto ci
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = gX
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = e + 213
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 202
	m.StepsLeft = b - 1
	Fn1069(m, o2, 87, e+16)
	a = m.M
	b = m.StepsLeft
cj:
	m.G0 = e + 224
	t = gP
	goto a
cg:
	cq = cp
	af = gQ
	gR = cp
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	switch oS - 10 {
	case 0:
		goto cl
	default:
	case 3:
		goto cm
	}
	bg = cq
	cs = af
	bh = gR + 1
r:
	gW = cs + 1
	if uint32(gW) < uint32(el) {
		cq = bg
		af = gW
		gR = bh
		goto ck
	}
	em = bg
	en = bh
	goto ch
cl:
	gV = 1
	bg = cq + gV
	cs = af
	bh = gV
	goto r
cm:
	cr = 1
	gS = cq + cr
	gT = af + cr
	if uint32(el) <= uint32(gT) {
		bg = gS
		cs = af
		bh = cr
		goto r
	}
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(af)+1)))
	if oT == 10 {
		goto cn
	}
	gU = af
co:
	bg = gS
	cs = gU
	bh = cr
	goto r
cn:
	gU = gT
	goto co
ci:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	bi = 0
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = bi
	aW = *(*int32)(unsafe.Add(a, uint32(ae)))
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = aW
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = aW
	gZ = *(*int32)(unsafe.Add(a, uint32(aW)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+176)) = gZ + 7456
	*(*uint8)(unsafe.Add(a, uint32(e)+144)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(bi)
	*(*int64)(unsafe.Add(a, uint32(e)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(e)+164)) = uint8(bi)
	*(*uint8)(unsafe.Add(a, uint32(e)+172)) = uint8(bi)
	*(*int32)(unsafe.Add(a, uint32(e)+168)) = aW + 184
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = e + 88
	g0 = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	if g0 != 0 {
		goto cp
	}
cq:
	eo = 1
ai:
	oX = *(*int32)(unsafe.Add(a, uint32(aW+eo<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = oX
	g3 = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+84)) = uint8(g3)
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = g3
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = en
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = em
	oY = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+12)))
	oZ = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = gX
	if oY != 0 {
		goto cr
	}
	g4 = 8637602
cs:
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = g4
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 202
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e + 213
	o0 = m.G0
	g5 = 16
	ct = o0 - g5
	m.G0 = ct
	*(*int32)(unsafe.Add(a, uint32(ct)+12)) = e
	m.StepsLeft = b - 1
	Fn6544(m, e+88, e+60, 0, 87, ct+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = ct + g5
	g6 = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if g6 != 0 {
		goto ct
	}
cu:
	g7 = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if g7 != 0 {
		goto cv
	}
cw:
	m.StepsLeft = b - 1
	Fn3107(m, e+88)
	a = m.M
	b = m.StepsLeft
	goto cj
cp:
	g1 = 2
	g2 = *(*int32)(unsafe.Add(a, uint32(gZ)+568))
	if g2 == 0 {
		eo = g1
		goto ai
	}
	oW = *(*int32)(unsafe.Add(a, uint32(g0)+296))
	if oW != g2 {
		eo = g1
		goto ai
	}
	goto cq
cr:
	g4 = oZ
	goto cs
ct:
	m.StepsLeft = b - 1
	Fn1062(m, g6)
	a = m.M
	b = m.StepsLeft
	goto cu
cv:
	o1 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	m.StepsLeft = b - 1
	Fn3111(m, e+88, g7, o1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = 0
	goto cw
a0:
	cu = g9
	ah = ha
	hb = ep
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(ah))))
	switch o4 - 10 {
	case 0:
		goto cy
	default:
	case 3:
		goto cz
	}
	bj = cu
	cw = ah
	bk = hb + 1
s:
	hg = cw + 1
	if uint32(hg) < uint32(eq) {
		cu = bj
		ah = hg
		hb = bk
		goto cx
	}
	er = bj
	es = bk
	goto a1
cy:
	hf = 1
	bj = cu + hf
	cw = ah
	bk = hf
	goto s
cz:
	cv = 1
	hc = cu + cv
	hd = ah + cv
	if uint32(eq) <= uint32(hd) {
		bj = hc
		cw = ah
		bk = cv
		goto s
	}
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+1)))
	if o5 == 10 {
		goto cA
	}
	he = ah
cB:
	bj = hc
	cw = he
	bk = cv
	goto s
cA:
	he = hd
	goto cB
a2:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = bl
	aX = *(*int32)(unsafe.Add(a, uint32(ag)))
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = aX
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = aX
	hj = *(*int32)(unsafe.Add(a, uint32(aX)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+176)) = hj + 7456
	*(*uint8)(unsafe.Add(a, uint32(f)+144)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(f)+92)) = uint8(bl)
	*(*int64)(unsafe.Add(a, uint32(f)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(f)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(f)+164)) = uint8(bl)
	*(*uint8)(unsafe.Add(a, uint32(f)+172)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(f)+168)) = aX + 184
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = f + 88
	hk = *(*int32)(unsafe.Add(a, uint32(aX)+88))
	if hk != 0 {
		goto cC
	}
cD:
	et = 1
aj:
	o9 = *(*int32)(unsafe.Add(a, uint32(aX+et<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = o9
	hn = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+84)) = uint8(hn)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = hn
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = es
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = er
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+12)))
	pb = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	*(*int32)(unsafe.Add(a, uint32(f))) = hh
	if pa != 0 {
		goto cE
	}
	ho = 8637602
cF:
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = ho
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = f + 202
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f + 213
	pc = m.G0
	hp = 16
	cx = pc - hp
	m.G0 = cx
	*(*int32)(unsafe.Add(a, uint32(cx)+12)) = f
	m.StepsLeft = b - 1
	Fn6544(m, f+88, f+60, 0, 87, cx+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cx + hp
	hq = *(*int32)(unsafe.Add(a, uint32(f)+72))
	if hq != 0 {
		goto cG
	}
cH:
	hr = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if hr != 0 {
		goto cI
	}
cJ:
	m.StepsLeft = b - 1
	Fn3107(m, f+88)
	a = m.M
	b = m.StepsLeft
	goto a3
cC:
	hl = 2
	hm = *(*int32)(unsafe.Add(a, uint32(hj)+568))
	if hm == 0 {
		et = hl
		goto aj
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(hk)+296))
	if o8 != hm {
		et = hl
		goto aj
	}
	goto cD
cE:
	ho = pb
	goto cF
cG:
	m.StepsLeft = b - 1
	Fn1062(m, hq)
	a = m.M
	b = m.StepsLeft
	goto cH
cI:
	pd = *(*int32)(unsafe.Add(a, uint32(f)+196))
	m.StepsLeft = b - 1
	Fn3111(m, f+88, hr, pd)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = 0
	goto cJ
cb:
	hM = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + hM
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = hM
	pu = m.G0
	D = pu - 32
	m.G0 = D
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = -532575944704
	N = *(*int32)(unsafe.Add(a, uint32(U)))
	oc = *(*int64)(unsafe.Add(a, uint32(c)))
	ez = base.I32_wrap_i64(int64(uint64(oc) >> 32))
	bp = base.I32_wrap_i64(oc)
	if uint32(bp) <= 2 {
		goto cK
	}
	if uint32(bp) < 1073741823 {
		goto d
	}
	pv = *(*int32)(unsafe.Add(a, uint32(N)+160))
	hU = 1
	*(*int32)(unsafe.Add(a, uint32(N)+160)) = pv + hU
	hV = 0
	m.StepsLeft = b - 1
	Fn1069(m, N, 129, hV)
	a = m.M
	b = m.StepsLeft
	pw = *(*int32)(unsafe.Add(a, uint32(N)+160))
	*(*int32)(unsafe.Add(a, uint32(N)+160)) = pw - hU
	eC = hV
cL:
	*(*int32)(unsafe.Add(a, uint32(D)+20)) = N + 24
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = eC
	py = *(*int32)(unsafe.Add(a, uint32(N)+24))
	*(*int32)(unsafe.Add(a, uint32(N)+24)) = D + 20
	*(*int32)(unsafe.Add(a, uint32(D)+24)) = py
	if eC == 0 {
		cC = ed
		goto t
	}
	pz = *(*int32)(unsafe.Add(a, uint32(U)))
	m.StepsLeft = b - 1
	hX = Fn1835(m, pz, D+28, D+8)
	a = m.M
	b = m.StepsLeft
	if hX == 0 {
		cC = ed
		goto t
	}
	hY = *(*int32)(unsafe.Add(a, uint32(U)+120))
	pA = *(*int32)(unsafe.Add(a, uint32(U)+124))
	if hY == pA {
		goto cM
	}
	hZ = hY
cN:
	pD = *(*int32)(unsafe.Add(a, uint32(U)+116))
	*(*int32)(unsafe.Add(a, uint32(pD+hZ<<2))) = hX
	h0 = 1
	pE = *(*int32)(unsafe.Add(a, uint32(U)+120))
	*(*int32)(unsafe.Add(a, uint32(U)+120)) = pE + h0
	cC = h0
t:
	pF = *(*int32)(unsafe.Add(a, uint32(D)+20))
	pG = *(*int32)(unsafe.Add(a, uint32(D)+24))
	*(*int32)(unsafe.Add(a, uint32(pF))) = pG
	m.G0 = D + 32
	if cC != 0 {
		goto cO
	}
	h1 = 11
cP:
	t = h1
	goto a
cc:
	cy = ht
	aj = hu
	hv = eu
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pj = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	switch pj - 10 {
	case 0:
		goto cR
	default:
	case 3:
		goto cS
	}
	bm = cy
	cA = aj
	bn = hv + 1
u:
	hA = cA + 1
	if uint32(hA) < uint32(ev) {
		cy = bm
		aj = hA
		hv = bn
		goto cQ
	}
	ew = bm
	ex = bn
	goto cd
cR:
	hz = 1
	bm = cy + hz
	cA = aj
	bn = hz
	goto u
cS:
	cz = 1
	hw = cy + cz
	hx = aj + cz
	if uint32(ev) <= uint32(hx) {
		bm = hw
		cA = aj
		bn = cz
		goto u
	}
	pk = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1)))
	if pk == 10 {
		goto cT
	}
	hy = aj
cU:
	bm = hw
	cA = hy
	bn = cz
	goto u
cT:
	hy = hx
	goto cU
ce:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = bo
	aY = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = aY
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = aY
	hD = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = hD + 7456
	*(*uint8)(unsafe.Add(a, uint32(g)+144)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(g)+92)) = uint8(bo)
	*(*int64)(unsafe.Add(a, uint32(g)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(g)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(g)+164)) = uint8(bo)
	*(*uint8)(unsafe.Add(a, uint32(g)+172)) = uint8(bo)
	*(*int32)(unsafe.Add(a, uint32(g)+168)) = aY + 184
	*(*int32)(unsafe.Add(a, uint32(g)+88)) = g + 88
	hE = *(*int32)(unsafe.Add(a, uint32(aY)+88))
	if hE != 0 {
		goto cV
	}
cW:
	ey = 1
ak:
	po = *(*int32)(unsafe.Add(a, uint32(aY+ey<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = po
	hH = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+84)) = uint8(hH)
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = hH
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = ex
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = ew
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+12)))
	pq = *(*int32)(unsafe.Add(a, uint32(ai)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = hB
	if pp != 0 {
		goto cX
	}
	hI = 8637602
cY:
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = hI
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = g + 202
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = g + 213
	pr = m.G0
	hJ = 16
	cB = pr - hJ
	m.G0 = cB
	*(*int32)(unsafe.Add(a, uint32(cB)+12)) = g
	m.StepsLeft = b - 1
	Fn6544(m, g+88, g+60, 0, 87, cB+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cB + hJ
	hK = *(*int32)(unsafe.Add(a, uint32(g)+72))
	if hK != 0 {
		goto cZ
	}
c0:
	hL = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if hL != 0 {
		goto c1
	}
c2:
	m.StepsLeft = b - 1
	Fn3107(m, g+88)
	a = m.M
	b = m.StepsLeft
	goto cf
cV:
	hF = 2
	hG = *(*int32)(unsafe.Add(a, uint32(hD)+568))
	if hG == 0 {
		ey = hF
		goto ak
	}
	pn = *(*int32)(unsafe.Add(a, uint32(hE)+296))
	if pn != hG {
		ey = hF
		goto ak
	}
	goto cW
cX:
	hI = pq
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn1062(m, hK)
	a = m.M
	b = m.StepsLeft
	goto c0
c1:
	ps = *(*int32)(unsafe.Add(a, uint32(g)+196))
	m.StepsLeft = b - 1
	Fn3111(m, g+88, hL, ps)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	goto c2
v:
	eC = eB
	goto cL
d:
	m.StepsLeft = b - 1
	px = Fn5977(m, N, ez, bp, 0)
	a = m.M
	b = m.StepsLeft
	eB = px
	goto v
c3:
	hW = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[96])))
	if hW != 0 {
		eB = hW
		goto v
	}
	goto d
cK:
	hN = *(*int32)(unsafe.Add(a, uint32(N)+112))
	if bp == 0 {
		goto c3
	}
	hO = *(*int32)(unsafe.Add(a, uint32(hN)+uint32(_consts[76])))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(ez))))
	if bp == 1 {
		goto c4
	}
	if base.I32_extend8_s(eA) < 0 {
		goto d
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(eA)+uint32(_consts[94]))))
	if hP == 255 {
		goto d
	}
	hQ = int32(*(*int8)(unsafe.Add(a, uint32(ez)+1)))
	if hQ < 0 {
		goto d
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(hQ)+uint32(_consts[94]))))
	if hR == 255 {
		goto d
	}
	hS = hO + hP<<8 + hR<<2
c5:
	hT = *(*int32)(unsafe.Add(a, uint32(hS)))
	if hT == 0 {
		goto d
	}
	eB = hT
	goto v
c4:
	hS = hO + eA<<2 + 16384
	goto c5
cM:
	m.StepsLeft = b - 1
	pB = Fn11117(m, U+112, 16, 64)
	a = m.M
	b = m.StepsLeft
	if pB == 0 {
		cC = ed
		goto t
	}
	pC = *(*int32)(unsafe.Add(a, uint32(U)+120))
	hZ = pC
	goto cN
cO:
	h1 = 4
	goto cP
b6:
	in = 5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + in
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = in
	a0 = 0
	pX = m.G0
	E = pX - 32
	m.G0 = E
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = base.I64_extend_i32_u(a0) | -515396075520
	cH = *(*int32)(unsafe.Add(a, uint32(V)))
	od = *(*int64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	io = Fn5980(m, cH, base.I32_wrap_i64(int64(uint64(od)>>32)), base.I32_wrap_i64(od), a0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = cH + 24
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = io
	pY = *(*int32)(unsafe.Add(a, uint32(cH)+24))
	*(*int32)(unsafe.Add(a, uint32(cH)+24)) = E + 20
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = pY
	if io == a0 {
		cI = a0
		goto w
	}
	pZ = *(*int32)(unsafe.Add(a, uint32(V)))
	m.StepsLeft = b - 1
	ip = Fn1835(m, pZ, E+28, E+8)
	a = m.M
	b = m.StepsLeft
	if ip == 0 {
		cI = a0
		goto w
	}
	iq = *(*int32)(unsafe.Add(a, uint32(V)+120))
	p0 = *(*int32)(unsafe.Add(a, uint32(V)+124))
	if iq == p0 {
		goto c6
	}
	ir = iq
c7:
	p3 = *(*int32)(unsafe.Add(a, uint32(V)+116))
	*(*int32)(unsafe.Add(a, uint32(p3+ir<<2))) = ip
	is = 1
	p4 = *(*int32)(unsafe.Add(a, uint32(V)+120))
	*(*int32)(unsafe.Add(a, uint32(V)+120)) = p4 + is
	cI = is
w:
	p5 = *(*int32)(unsafe.Add(a, uint32(E)+20))
	p6 = *(*int32)(unsafe.Add(a, uint32(E)+24))
	*(*int32)(unsafe.Add(a, uint32(p5))) = p6
	m.G0 = E + 32
	if cI != 0 {
		goto c8
	}
	it = 11
c9:
	t = it
	goto a
b7:
	cD = h3
	al = h4
	h5 = eD
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	switch pM - 10 {
	case 0:
		goto db
	default:
	case 3:
		goto dc
	}
	bq = cD
	cF = al
	br = h5 + 1
x:
	ia = cF + 1
	if uint32(ia) < uint32(eE) {
		cD = bq
		al = ia
		h5 = br
		goto da
	}
	eF = bq
	eG = br
	goto b8
db:
	h9 = 1
	bq = cD + h9
	cF = al
	br = h9
	goto x
dc:
	cE = 1
	h6 = cD + cE
	h7 = al + cE
	if uint32(eE) <= uint32(h7) {
		bq = h6
		cF = al
		br = cE
		goto x
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(al)+1)))
	if pN == 10 {
		goto dd
	}
	h8 = al
de:
	bq = h6
	cF = h8
	br = cE
	goto x
dd:
	h8 = h7
	goto de
b9:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	bs = 0
	*(*int32)(unsafe.Add(a, uint32(h)+184)) = bs
	aZ = *(*int32)(unsafe.Add(a, uint32(ak)))
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aZ
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = aZ
	id = *(*int32)(unsafe.Add(a, uint32(aZ)+112))
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = id + 7456
	*(*uint8)(unsafe.Add(a, uint32(h)+144)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(h)+92)) = uint8(bs)
	*(*int64)(unsafe.Add(a, uint32(h)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(h)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(h)+164)) = uint8(bs)
	*(*uint8)(unsafe.Add(a, uint32(h)+172)) = uint8(bs)
	*(*int32)(unsafe.Add(a, uint32(h)+168)) = aZ + 184
	*(*int32)(unsafe.Add(a, uint32(h)+88)) = h + 88
	ie = *(*int32)(unsafe.Add(a, uint32(aZ)+88))
	if ie != 0 {
		goto df
	}
dg:
	eH = 1
al:
	pR = *(*int32)(unsafe.Add(a, uint32(aZ+eH<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = pR
	ii = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+84)) = uint8(ii)
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = ii
	*(*int32)(unsafe.Add(a, uint32(h)+68)) = eG
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = eF
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+12)))
	pT = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	*(*int32)(unsafe.Add(a, uint32(h))) = ib
	if pS != 0 {
		goto dh
	}
	ij = 8637602
di:
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = ij
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = h + 202
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h + 213
	pU = m.G0
	ik = 16
	cG = pU - ik
	m.G0 = cG
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = h
	m.StepsLeft = b - 1
	Fn6544(m, h+88, h+60, 0, 87, cG+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cG + ik
	il = *(*int32)(unsafe.Add(a, uint32(h)+72))
	if il != 0 {
		goto dj
	}
dk:
	im = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if im != 0 {
		goto dl
	}
dm:
	m.StepsLeft = b - 1
	Fn3107(m, h+88)
	a = m.M
	b = m.StepsLeft
	goto ca
df:
	ig = 2
	ih = *(*int32)(unsafe.Add(a, uint32(id)+568))
	if ih == 0 {
		eH = ig
		goto al
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(ie)+296))
	if pQ != ih {
		eH = ig
		goto al
	}
	goto dg
dh:
	ij = pT
	goto di
dj:
	m.StepsLeft = b - 1
	Fn1062(m, il)
	a = m.M
	b = m.StepsLeft
	goto dk
dl:
	pV = *(*int32)(unsafe.Add(a, uint32(h)+196))
	m.StepsLeft = b - 1
	Fn3111(m, h+88, im, pV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = 0
	goto dm
c6:
	m.StepsLeft = b - 1
	p1 = Fn5473(m, V+112)
	a = m.M
	b = m.StepsLeft
	if p1 == 0 {
		cI = a0
		goto w
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(V)+120))
	ir = p2
	goto c7
c8:
	it = 3
	goto c9
b1:
	iO = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u + iO
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(c))) = iO
	bw = 0
	qm = m.G0
	F = qm - 32
	m.G0 = F
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = base.I64_extend_i32_u(int32(1)) | -515396075520
	cN = *(*int32)(unsafe.Add(a, uint32(W)))
	oe = *(*int64)(unsafe.Add(a, uint32(c)))
	m.StepsLeft = b - 1
	iP = Fn5980(m, cN, base.I32_wrap_i64(int64(uint64(oe)>>32)), base.I32_wrap_i64(oe), bw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+20)) = cN + 24
	*(*int32)(unsafe.Add(a, uint32(F)+28)) = iP
	qn = *(*int32)(unsafe.Add(a, uint32(cN)+24))
	*(*int32)(unsafe.Add(a, uint32(cN)+24)) = F + 20
	*(*int32)(unsafe.Add(a, uint32(F)+24)) = qn
	if iP == bw {
		cO = bw
		goto y
	}
	qo = *(*int32)(unsafe.Add(a, uint32(W)))
	m.StepsLeft = b - 1
	iQ = Fn1835(m, qo, F+28, F+8)
	a = m.M
	b = m.StepsLeft
	if iQ == 0 {
		cO = bw
		goto y
	}
	iR = *(*int32)(unsafe.Add(a, uint32(W)+120))
	qp = *(*int32)(unsafe.Add(a, uint32(W)+124))
	if iR == qp {
		goto dn
	}
	iS = iR
do:
	qs = *(*int32)(unsafe.Add(a, uint32(W)+116))
	*(*int32)(unsafe.Add(a, uint32(qs+iS<<2))) = iQ
	iT = 1
	qt = *(*int32)(unsafe.Add(a, uint32(W)+120))
	*(*int32)(unsafe.Add(a, uint32(W)+120)) = qt + iT
	cO = iT
y:
	qu = *(*int32)(unsafe.Add(a, uint32(F)+20))
	qv = *(*int32)(unsafe.Add(a, uint32(F)+24))
	*(*int32)(unsafe.Add(a, uint32(qu))) = qv
	m.G0 = F + 32
	if cO != 0 {
		goto dp
	}
	iU = 11
dq:
	t = iU
	goto a
b2:
	cJ = iv
	an = iw
	ix = eI
dr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	switch qb - 10 {
	case 0:
		goto ds
	default:
	case 3:
		goto dt
	}
	bt = cJ
	cL = an
	bu = ix + 1
z:
	iC = cL + 1
	if uint32(iC) < uint32(eJ) {
		cJ = bt
		an = iC
		ix = bu
		goto dr
	}
	eK = bt
	eL = bu
	goto b3
ds:
	iB = 1
	bt = cJ + iB
	cL = an
	bu = iB
	goto z
dt:
	cK = 1
	iy = cJ + cK
	iz = an + cK
	if uint32(eJ) <= uint32(iz) {
		bt = iy
		cL = an
		bu = cK
		goto z
	}
	qc = int32(*(*uint8)(unsafe.Add(a, uint32(an)+1)))
	if qc == 10 {
		goto du
	}
	iA = an
dv:
	bt = iy
	cL = iA
	bu = cK
	goto z
du:
	iA = iz
	goto dv
b4:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = 1
	bv = 0
	*(*int32)(unsafe.Add(a, uint32(i)+184)) = bv
	a1 = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = a1
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = a1
	iF = *(*int32)(unsafe.Add(a, uint32(a1)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+176)) = iF + 7456
	*(*uint8)(unsafe.Add(a, uint32(i)+144)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(i)+92)) = uint8(bv)
	*(*int64)(unsafe.Add(a, uint32(i)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(i)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(i)+164)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(i)+172)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(i)+168)) = a1 + 184
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = i + 88
	iG = *(*int32)(unsafe.Add(a, uint32(a1)+88))
	if iG != 0 {
		goto dw
	}
dx:
	eM = 1
am:
	qg = *(*int32)(unsafe.Add(a, uint32(a1+eM<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = qg
	iJ = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+84)) = uint8(iJ)
	*(*int32)(unsafe.Add(a, uint32(i)+72)) = iJ
	*(*int32)(unsafe.Add(a, uint32(i)+68)) = eL
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = eK
	qh = int32(*(*uint8)(unsafe.Add(a, uint32(am)+12)))
	qi = *(*int32)(unsafe.Add(a, uint32(am)+8))
	*(*int32)(unsafe.Add(a, uint32(i))) = iD
	if qh != 0 {
		goto dy
	}
	iK = 8637602
dz:
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = iK
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = i + 202
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = i + 213
	qj = m.G0
	iL = 16
	cM = qj - iL
	m.G0 = cM
	*(*int32)(unsafe.Add(a, uint32(cM)+12)) = i
	m.StepsLeft = b - 1
	Fn6544(m, i+88, i+60, 0, 87, cM+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cM + iL
	iM = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if iM != 0 {
		goto dA
	}
dB:
	iN = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if iN != 0 {
		goto dC
	}
dD:
	m.StepsLeft = b - 1
	Fn3107(m, i+88)
	a = m.M
	b = m.StepsLeft
	goto b5
dw:
	iH = 2
	iI = *(*int32)(unsafe.Add(a, uint32(iF)+568))
	if iI == 0 {
		eM = iH
		goto am
	}
	qf = *(*int32)(unsafe.Add(a, uint32(iG)+296))
	if qf != iI {
		eM = iH
		goto am
	}
	goto dx
dy:
	iK = qi
	goto dz
dA:
	m.StepsLeft = b - 1
	Fn1062(m, iM)
	a = m.M
	b = m.StepsLeft
	goto dB
dC:
	qk = *(*int32)(unsafe.Add(a, uint32(i)+196))
	m.StepsLeft = b - 1
	Fn3111(m, i+88, iN, qk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = 0
	goto dD
dn:
	m.StepsLeft = b - 1
	qq = Fn5473(m, W+112)
	a = m.M
	b = m.StepsLeft
	if qq == 0 {
		cO = bw
		goto y
	}
	qr = *(*int32)(unsafe.Add(a, uint32(W)+120))
	iS = qr
	goto do
dp:
	iU = 2
	goto dq
bJ:
	k5 = 12
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r7 = *(*int32)(unsafe.Add(a, uint32(az)+24))
	if r7 == 1 {
		t = k5
		goto a
	}
	ds = 1
	k6 = *(*int32)(unsafe.Add(a, uint32(az)+176))
	fv = *(*int32)(unsafe.Add(a, uint32(az)+172))
	if uint32(k6) < uint32(fv) {
		goto dE
	}
	fw = ds
	fx = ds
dF:
	ld = 8476654
	sa = m.G0
	n = sa - 224
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+48)) = fx
	le = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, n+213, le, n+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+32)) = fw
	m.StepsLeft = b - 1
	Fn2728(m, n+202, le, n+32)
	a = m.M
	b = m.StepsLeft
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(az)+4)))
	if sb == 1 {
		goto dG
	}
	si = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = ld
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = n + 213
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = n + 202
	m.StepsLeft = b - 1
	Fn1069(m, si, 87, n+16)
	a = m.M
	b = m.StepsLeft
dH:
	m.G0 = n + 224
	t = k5
	goto a
bI:
	x = aM
	iV = bx
	goto bK
bL:
	eN = 1
	iW = 12
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qx = *(*int32)(unsafe.Add(a, uint32(ao)+24))
	if qx == eN {
		t = iW
		goto a
	}
	iX = 1
	iY = *(*int32)(unsafe.Add(a, uint32(ao)+176))
	eO = *(*int32)(unsafe.Add(a, uint32(ao)+172))
	if uint32(iY) < uint32(eO) {
		goto dI
	}
	eP = iX
	eQ = eN
dJ:
	i5 = 8422631
	qA = m.G0
	j = qA - 224
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = eQ
	i6 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, j+213, i6, j+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = eP
	m.StepsLeft = b - 1
	Fn2728(m, j+202, i6, j+32)
	a = m.M
	b = m.StepsLeft
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+4)))
	if qB == 1 {
		goto dK
	}
	qI = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = i5
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = j + 213
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 202
	m.StepsLeft = b - 1
	Fn1069(m, qI, 87, j+16)
	a = m.M
	b = m.StepsLeft
dL:
	m.G0 = j + 224
	t = iW
	goto a
dI:
	cQ = iX
	ap = iY
	iZ = eN
dM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qy = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	switch qy - 10 {
	case 0:
		goto dN
	default:
	case 3:
		goto dO
	}
	by = cQ
	cS = ap
	bz = iZ + 1
A:
	i4 = cS + 1
	if uint32(i4) < uint32(eO) {
		cQ = by
		ap = i4
		iZ = bz
		goto dM
	}
	eP = by
	eQ = bz
	goto dJ
dN:
	i3 = 1
	by = cQ + i3
	cS = ap
	bz = i3
	goto A
dO:
	cR = 1
	i0 = cQ + cR
	i1 = ap + cR
	if uint32(eO) <= uint32(i1) {
		by = i0
		cS = ap
		bz = cR
		goto A
	}
	qz = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+1)))
	if qz == 10 {
		goto dP
	}
	i2 = ap
dQ:
	by = i0
	cS = i2
	bz = cR
	goto A
dP:
	i2 = i1
	goto dQ
dK:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	bA = 0
	*(*int32)(unsafe.Add(a, uint32(j)+184)) = bA
	a2 = *(*int32)(unsafe.Add(a, uint32(ao)))
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = a2
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = a2
	i7 = *(*int32)(unsafe.Add(a, uint32(a2)+112))
	*(*int32)(unsafe.Add(a, uint32(j)+176)) = i7 + 7456
	*(*uint8)(unsafe.Add(a, uint32(j)+144)) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(j)+92)) = uint8(bA)
	*(*int64)(unsafe.Add(a, uint32(j)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(j)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(j)+164)) = uint8(bA)
	*(*uint8)(unsafe.Add(a, uint32(j)+172)) = uint8(bA)
	*(*int32)(unsafe.Add(a, uint32(j)+168)) = a2 + 184
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = j + 88
	i8 = *(*int32)(unsafe.Add(a, uint32(a2)+88))
	if i8 != 0 {
		goto dR
	}
dS:
	eR = 1
an:
	qD = *(*int32)(unsafe.Add(a, uint32(a2+eR<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = qD
	jb = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+84)) = uint8(jb)
	*(*int32)(unsafe.Add(a, uint32(j)+72)) = jb
	*(*int32)(unsafe.Add(a, uint32(j)+68)) = eQ
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = eP
	qE = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+12)))
	qF = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = i5
	if qE != 0 {
		goto dT
	}
	jc = 8637602
dU:
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = jc
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = j + 202
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = j + 213
	qG = m.G0
	jd = 16
	cT = qG - jd
	m.G0 = cT
	*(*int32)(unsafe.Add(a, uint32(cT)+12)) = j
	m.StepsLeft = b - 1
	Fn6544(m, j+88, j+60, 0, 87, cT+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = cT + jd
	je = *(*int32)(unsafe.Add(a, uint32(j)+72))
	if je != 0 {
		goto dV
	}
dW:
	jf = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if jf != 0 {
		goto dX
	}
dY:
	m.StepsLeft = b - 1
	Fn3107(m, j+88)
	a = m.M
	b = m.StepsLeft
	goto dL
dR:
	i9 = 2
	ja = *(*int32)(unsafe.Add(a, uint32(i7)+568))
	if ja == 0 {
		eR = i9
		goto an
	}
	qC = *(*int32)(unsafe.Add(a, uint32(i8)+296))
	if qC != ja {
		eR = i9
		goto an
	}
	goto dS
dT:
	jc = qF
	goto dU
dV:
	m.StepsLeft = b - 1
	Fn1062(m, je)
	a = m.M
	b = m.StepsLeft
	goto dW
dX:
	qH = *(*int32)(unsafe.Add(a, uint32(j)+196))
	m.StepsLeft = b - 1
	Fn3111(m, j+88, jf, qH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = 0
	goto dY
dZ:
	ft = 1
	do = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r4 = *(*int32)(unsafe.Add(a, uint32(do)+24))
	if r4 != ft {
		goto d0
	}
d1:
	t = 12
	goto a
d2:
	fr = 1
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	r1 = *(*int32)(unsafe.Add(a, uint32(dk)+24))
	if r1 != fr {
		goto d3
	}
d4:
	t = 12
	goto a
k:
	rN = m.G0
	I = rN - 48
	m.G0 = I
	if uint32(av) <= uint32(x) {
		aw = x
		goto B
	}
	bM = x
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = int32(*(*int8)(unsafe.Add(a, uint32(bM))))
	if 0 <= fm {
		goto d6
	}
	if fm != -96 {
		aw = bM
		goto B
	}
d7:
	kz = bM + 1
	if kz != av {
		bM = kz
		goto d5
	}
	aw = av
B:
	fn = 0
	*(*uint16)(unsafe.Add(a, uint32(I)+40)) = uint16(fn)
	op = 0
	*(*int64)(unsafe.Add(a, uint32(I)+32)) = op
	*(*int64)(unsafe.Add(a, uint32(I)+24)) = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(I)+16)) = op
	kA = 4
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = kA
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = fn
	kB = av - aw
	m.StepsLeft = b - 1
	uq = Fn10893(m, I+8, aw, kB, I+kA)
	a = m.M
	b = m.StepsLeft
	kC = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if fn < kC {
		goto d8
	}
	if uint32(kB) < 8 {
		goto C
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	dh = aw + (base.B2i32(fo == 45) | base.B2i32(fo == 43))
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if base.B2i32(rP != 73)|base.B2i32(uint32(av-dh) < 8) != 0 {
		goto C
	}
	un = *(*int64)(unsafe.Add(a, uint32(dh)))
	if un != 8751735898823355977 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = dh + 8
	if fo == 45 {
		goto d9
	}
	oA = math.Float64frombits(uint64(0x7ff0000000000000))
ea:
	ec = oA
ao:
	m.G0 = I + 48
	if bx == 45 {
		goto eb
	}
	T = ec
ec:
	rQ = m.G0
	aa = rQ - 16
	m.G0 = aa
	fp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fp != 0 {
		goto ed
	}
	kD = 1
ee:
	rR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	J = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_ne(T, T) != 0 {
		goto ef
	}
	oB = T
eg:
	kE = 0
	oq = base.I64_reinterpret_f64(T)
	or = oq & 9223372036854775807
	os = 9218868437227405312
	if base.B2i32(base.F64_ge(T, float64(-2.147483648e+09)) == kE)|(base.B2i32(oq == int64(-9223372036854775807-1))|base.B2i32(or == os)|base.B2i32(uint64(os) < uint64(or)))|(base.B2i32(base.F64_le(T, float64(2.147483647e+09)) == kE)|base.F64_ne(T, base.F64_trunc(T))) != 0 {
		goto eh
	}
	ot = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(T)) | -541165879296
ei:
	*(*int64)(unsafe.Add(a, uint32(J)+16)) = ot
	di = *(*int32)(unsafe.Add(a, uint32(J)))
	kF = 0
	m.StepsLeft = b - 1
	kG = Fn5980(m, di, kD, rR-fp, kF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(aa)+4)) = di + 24
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = kG
	rS = *(*int32)(unsafe.Add(a, uint32(di)+24))
	*(*int32)(unsafe.Add(a, uint32(di)+24)) = aa + 4
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = rS
	fq = 11
	if kG == kF {
		dj = fq
		goto D
	}
	rT = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = b - 1
	kH = Fn1835(m, rT, aa+12, J+16)
	a = m.M
	b = m.StepsLeft
	if kH == 0 {
		dj = fq
		goto D
	}
	kI = *(*int32)(unsafe.Add(a, uint32(J)+120))
	rU = *(*int32)(unsafe.Add(a, uint32(J)+124))
	if kI == rU {
		goto ej
	}
	kJ = kI
ek:
	rX = *(*int32)(unsafe.Add(a, uint32(J)+116))
	*(*int32)(unsafe.Add(a, uint32(rX+kJ<<2))) = kH
	kK = 1
	rY = *(*int32)(unsafe.Add(a, uint32(J)+120))
	*(*int32)(unsafe.Add(a, uint32(J)+120)) = rY + kK
	dj = kK
D:
	rZ = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	r0 = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	*(*int32)(unsafe.Add(a, uint32(rZ))) = r0
	m.G0 = aa + 16
	t = dj
	goto a
el:
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(c6))))
	switch kw - 43 {
	case 0, 2:
		goto em
	default:
		kx = c6
		ky = kw
	}
en:
	if 9 < uint32((ky-48)&255) {
		goto dZ
	}
	aO = kx + 1
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aO
	if uint32(w) <= uint32(aO) {
		av = aO
		goto k
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	if uint32((rM-48)&255) < 10 {
		aO = aO + 1
		goto eo
	}
	av = aO
	goto k
ep:
	fk = 1
	dc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rI = *(*int32)(unsafe.Add(a, uint32(dc)+24))
	if rI != fk {
		goto eq
	}
er:
	t = 12
	goto a
l:
	if uint32(w) <= uint32(Z) {
		av = Z
		goto k
	}
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	if rv|32 != 101 {
		av = Z
		goto k
	}
	c6 = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = c6
	if w != c6 {
		goto el
	}
	j3 = 12
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rw = *(*int32)(unsafe.Add(a, uint32(as)+24))
	if rw == 1 {
		t = j3
		goto a
	}
	c7 = 1
	j4 = *(*int32)(unsafe.Add(a, uint32(as)+176))
	fg = *(*int32)(unsafe.Add(a, uint32(as)+172))
	if uint32(j4) < uint32(fg) {
		goto es
	}
	fh = c7
	fi = c7
et:
	kb = 8455634
	rz = m.G0
	l = rz - 224
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+48)) = fi
	kc = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, l+213, kc, l+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = fh
	m.StepsLeft = b - 1
	Fn2728(m, l+202, kc, l+32)
	a = m.M
	b = m.StepsLeft
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(as)+4)))
	if rA == 1 {
		goto eu
	}
	rH = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = kb
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = l + 213
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = l + 202
	m.StepsLeft = b - 1
	Fn1069(m, rH, 87, l+16)
	a = m.M
	b = m.StepsLeft
ev:
	m.G0 = l + 224
	t = j3
	goto a
ew:
	if uint32(w) <= uint32(z) {
		Z = z
		goto l
	}
	fb = z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = fb
	if w == fb {
		goto ex
	}
	rt = int32(*(*uint8)(unsafe.Add(a, uint32(fb))))
	if 9 < uint32((rt-48)&255) {
		goto ep
	}
	aN = z + 2
ey:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = aN
	if uint32(w) <= uint32(aN) {
		Z = aN
		goto l
	}
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if uint32((ru-48)&255) < 10 {
		aN = aN + 1
		goto ey
	}
	Z = aN
	goto l
bN:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if eT == 46 {
		goto ew
	}
	if base.B2i32(eT == 69)|base.B2i32(eT == 101) != 0 {
		Z = z
		goto l
	}
	goto bO
bP:
	eU = x
	of = 0
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(eU))))
	og = of*10 + base.I64_extend_i32_u(qL-48)&255
	jg = eU + 1
	if uint32(jg) < uint32(z) {
		eU = jg
		of = og
		goto ez
	}
	ou = base.F64_convert_i64_u(og)
	if bx == 45 {
		goto eA
	}
	R = ou
eB:
	qM = m.G0
	X = qM - 16
	m.G0 = X
	eV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if eV != 0 {
		goto eC
	}
	jh = 1
eD:
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_ne(R, R) != 0 {
		goto eE
	}
	ov = R
eF:
	ji = 0
	oh = base.I64_reinterpret_f64(R)
	oi = oh & 9223372036854775807
	oj = 9218868437227405312
	if base.B2i32(base.F64_ge(R, float64(-2.147483648e+09)) == ji)|(base.B2i32(oh == int64(-9223372036854775807-1))|base.B2i32(oi == oj)|base.B2i32(uint64(oj) < uint64(oi)))|(base.B2i32(base.F64_le(R, float64(2.147483647e+09)) == ji)|base.F64_ne(R, base.F64_trunc(R))) != 0 {
		goto eG
	}
	ok = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(R)) | -541165879296
eH:
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = ok
	cW = *(*int32)(unsafe.Add(a, uint32(G)))
	jj = 0
	m.StepsLeft = b - 1
	jk = Fn5980(m, cW, jh, qN-eV, jj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = cW + 24
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = jk
	qO = *(*int32)(unsafe.Add(a, uint32(cW)+24))
	*(*int32)(unsafe.Add(a, uint32(cW)+24)) = X + 4
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = qO
	eW = 11
	if jk == jj {
		cX = eW
		goto E
	}
	qP = *(*int32)(unsafe.Add(a, uint32(G)))
	m.StepsLeft = b - 1
	jl = Fn1835(m, qP, X+12, G+16)
	a = m.M
	b = m.StepsLeft
	if jl == 0 {
		cX = eW
		goto E
	}
	jm = *(*int32)(unsafe.Add(a, uint32(G)+120))
	qQ = *(*int32)(unsafe.Add(a, uint32(G)+124))
	if jm == qQ {
		goto eI
	}
	jn = jm
eJ:
	qT = *(*int32)(unsafe.Add(a, uint32(G)+116))
	*(*int32)(unsafe.Add(a, uint32(qT+jn<<2))) = jl
	jo = 1
	qU = *(*int32)(unsafe.Add(a, uint32(G)+120))
	*(*int32)(unsafe.Add(a, uint32(G)+120)) = qU + jo
	cX = jo
E:
	qV = *(*int32)(unsafe.Add(a, uint32(X)+4))
	qW = *(*int32)(unsafe.Add(a, uint32(X)+8))
	*(*int32)(unsafe.Add(a, uint32(qV))) = qW
	m.G0 = X + 16
	t = cX
	goto a
eA:
	R = base.F64_neg(ou)
	goto eB
eC:
	jh = eV
	goto eD
eE:
	ov = math.Float64frombits(uint64(0x7ff8000000000000))
	goto eF
eG:
	ok = base.I64_reinterpret_f64(ov)
	goto eH
eI:
	m.StepsLeft = b - 1
	qR = Fn5473(m, G+112)
	a = m.M
	b = m.StepsLeft
	if qR == 0 {
		cX = eW
		goto E
	}
	qS = *(*int32)(unsafe.Add(a, uint32(G)+120))
	jn = qS
	goto eJ
af:
	oy = *(*float64)(unsafe.Add(a, uint32(c)))
	if bx == 45 {
		goto eK
	}
	S = oy
eL:
	q6 = m.G0
	Y = q6 - 16
	m.G0 = Y
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if e9 != 0 {
		goto eM
	}
	jC = 1
eN:
	q7 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if base.F64_ne(S, S) != 0 {
		goto eO
	}
	oz = S
eP:
	jD = 0
	ol = base.I64_reinterpret_f64(S)
	om = ol & 9223372036854775807
	on = 9218868437227405312
	if base.B2i32(base.F64_ge(S, float64(-2.147483648e+09)) == jD)|(base.B2i32(ol == int64(-9223372036854775807-1))|base.B2i32(om == on)|base.B2i32(uint64(on) < uint64(om)))|(base.B2i32(base.F64_le(S, float64(2.147483647e+09)) == jD)|base.F64_ne(S, base.F64_trunc(S))) != 0 {
		goto eQ
	}
	oo = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(S)) | -541165879296
eR:
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = oo
	cZ = *(*int32)(unsafe.Add(a, uint32(H)))
	jE = 0
	m.StepsLeft = b - 1
	jF = Fn5980(m, cZ, jC, q7-e9, jE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = cZ + 24
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = jF
	q8 = *(*int32)(unsafe.Add(a, uint32(cZ)+24))
	*(*int32)(unsafe.Add(a, uint32(cZ)+24)) = Y + 4
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = q8
	fa = 11
	if jF == jE {
		c0 = fa
		goto F
	}
	q9 = *(*int32)(unsafe.Add(a, uint32(H)))
	m.StepsLeft = b - 1
	jG = Fn1835(m, q9, Y+12, H+16)
	a = m.M
	b = m.StepsLeft
	if jG == 0 {
		c0 = fa
		goto F
	}
	jH = *(*int32)(unsafe.Add(a, uint32(H)+120))
	ra = *(*int32)(unsafe.Add(a, uint32(H)+124))
	if jH == ra {
		goto eS
	}
	jI = jH
eT:
	rd = *(*int32)(unsafe.Add(a, uint32(H)+116))
	*(*int32)(unsafe.Add(a, uint32(rd+jI<<2))) = jG
	jJ = 1
	re = *(*int32)(unsafe.Add(a, uint32(H)+120))
	*(*int32)(unsafe.Add(a, uint32(H)+120)) = re + jJ
	c0 = jJ
F:
	rf = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	rg = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	*(*int32)(unsafe.Add(a, uint32(rf))) = rg
	m.G0 = Y + 16
	t = c0
	goto a
eU:
	*(*float64)(unsafe.Add(a, uint32(c))) = ow
	e1 = 1
	goto ae
bQ:
	*(*int32)(unsafe.Add(a, uint32(jq))) = x
	goto eU
bS:
	e0 = bB
	eb = ea
	goto ad
bT:
	eZ = bC - 55
	goto ac
eV:
	m.StepsLeft = b - 1
	Fn10874(m, a3, jy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	gt = 0
	*(*int64)(unsafe.Add(a, uint32(v)+16)) = gt
	e7 = 0
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e7
	*(*int64)(unsafe.Add(a, uint32(v)+24)) = gt
	*(*int64)(unsafe.Add(a, uint32(v)+32)) = gt
	*(*uint16)(unsafe.Add(a, uint32(v)+40)) = uint16(e7)
	*(*int32)(unsafe.Add(a, uint32(v)+56)) = e7
	m.StepsLeft = b - 1
	up = Fn10893(m, v+8, x, cY, v+56)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(c))) = up
	e8 = 1
	goto ah
bV:
	jt = e2 + 1
	if bD != jt {
		e2 = jt
		goto bU
	}
	goto ag
bW:
	m.StepsLeft = b - 1
	q0 = Fn1773(m, v+8, cY)
	a = m.M
	b = m.StepsLeft
	if q0 != 0 {
		q1 = *(*int32)(unsafe.Add(a, uint32(v)+12))
		jw = q1
		goto bX
	}
	e6 = 0
	goto b0
bY:
	e3 = x
	a3 = jv
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(e3))))
	if jx != 95 {
		goto eX
	}
	e4 = a3
eY:
	jz = e3 + 1
	if jz != bD {
		e3 = jz
		a3 = e4
		goto eW
	}
	jA = e4
	goto bZ
eX:
	jy = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if uint32(jy) <= uint32(a3) {
		goto eV
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*uint8)(unsafe.Add(a, uint32(q2+a3))) = uint8(jx)
	e4 = a3 + 1
	goto eY
eK:
	S = base.F64_neg(oy)
	goto eL
eM:
	jC = e9
	goto eN
eO:
	oz = math.Float64frombits(uint64(0x7ff8000000000000))
	goto eP
eQ:
	oo = base.I64_reinterpret_f64(oz)
	goto eR
eS:
	m.StepsLeft = b - 1
	rb = Fn5473(m, H+112)
	a = m.M
	b = m.StepsLeft
	if rb == 0 {
		c0 = fa
		goto F
	}
	rc = *(*int32)(unsafe.Add(a, uint32(H)+120))
	jI = rc
	goto eT
ex:
	jK = 12
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rh = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if rh == 1 {
		t = jK
		goto a
	}
	c1 = 1
	jL = *(*int32)(unsafe.Add(a, uint32(aq)+176))
	fc = *(*int32)(unsafe.Add(a, uint32(aq)+172))
	if uint32(jL) < uint32(fc) {
		goto eZ
	}
	fd = c1
	fe = c1
e0:
	jS = 8411268
	rk = m.G0
	k = rk - 224
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+48)) = fe
	jT = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, k+213, jT, k+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = fd
	m.StepsLeft = b - 1
	Fn2728(m, k+202, jT, k+32)
	a = m.M
	b = m.StepsLeft
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if rl == 1 {
		goto e1
	}
	rs = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = jS
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = k + 213
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = k + 202
	m.StepsLeft = b - 1
	Fn1069(m, rs, 87, k+16)
	a = m.M
	b = m.StepsLeft
e2:
	m.G0 = k + 224
	t = jK
	goto a
eZ:
	c2 = c1
	ar = jL
	jM = c1
e3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ri = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	switch ri - 10 {
	case 0:
		goto e4
	default:
	case 3:
		goto e5
	}
	bE = c2
	c4 = ar
	bF = jM + 1
G:
	jR = c4 + 1
	if uint32(jR) < uint32(fc) {
		c2 = bE
		ar = jR
		jM = bF
		goto e3
	}
	fd = bE
	fe = bF
	goto e0
e4:
	jQ = 1
	bE = c2 + jQ
	c4 = ar
	bF = jQ
	goto G
e5:
	c3 = 1
	jN = c2 + c3
	jO = ar + c3
	if uint32(fc) <= uint32(jO) {
		bE = jN
		c4 = ar
		bF = c3
		goto G
	}
	rj = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+1)))
	if rj == 10 {
		goto e6
	}
	jP = ar
e7:
	bE = jN
	c4 = jP
	bF = c3
	goto G
e6:
	jP = jO
	goto e7
e1:
	*(*int32)(unsafe.Add(a, uint32(k)+196)) = 1
	bG = 0
	*(*int32)(unsafe.Add(a, uint32(k)+184)) = bG
	a4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = a4
	*(*int32)(unsafe.Add(a, uint32(k)+188)) = a4
	jU = *(*int32)(unsafe.Add(a, uint32(a4)+112))
	*(*int32)(unsafe.Add(a, uint32(k)+176)) = jU + 7456
	*(*uint8)(unsafe.Add(a, uint32(k)+144)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(k)+92)) = uint8(bG)
	*(*int64)(unsafe.Add(a, uint32(k)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(k)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(k)+164)) = uint8(bG)
	*(*uint8)(unsafe.Add(a, uint32(k)+172)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(k)+168)) = a4 + 184
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = k + 88
	jV = *(*int32)(unsafe.Add(a, uint32(a4)+88))
	if jV != 0 {
		goto e8
	}
e9:
	ff = 1
ap:
	rn = *(*int32)(unsafe.Add(a, uint32(a4+ff<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(k)+180)) = rn
	jY = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+84)) = uint8(jY)
	*(*int32)(unsafe.Add(a, uint32(k)+72)) = jY
	*(*int32)(unsafe.Add(a, uint32(k)+68)) = fe
	*(*int32)(unsafe.Add(a, uint32(k)+64)) = fd
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+12)))
	rp = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	*(*int32)(unsafe.Add(a, uint32(k))) = jS
	if ro != 0 {
		goto fa
	}
	jZ = 8637602
fb:
	*(*int32)(unsafe.Add(a, uint32(k)+60)) = jZ
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = k + 202
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = k + 213
	rq = m.G0
	j0 = 16
	c5 = rq - j0
	m.G0 = c5
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = k
	m.StepsLeft = b - 1
	Fn6544(m, k+88, k+60, 0, 87, c5+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = c5 + j0
	j1 = *(*int32)(unsafe.Add(a, uint32(k)+72))
	if j1 != 0 {
		goto fc
	}
fd:
	j2 = *(*int32)(unsafe.Add(a, uint32(k)+192))
	if j2 != 0 {
		goto fe
	}
ff:
	m.StepsLeft = b - 1
	Fn3107(m, k+88)
	a = m.M
	b = m.StepsLeft
	goto e2
e8:
	jW = 2
	jX = *(*int32)(unsafe.Add(a, uint32(jU)+568))
	if jX == 0 {
		ff = jW
		goto ap
	}
	rm = *(*int32)(unsafe.Add(a, uint32(jV)+296))
	if rm != jX {
		ff = jW
		goto ap
	}
	goto e9
fa:
	jZ = rp
	goto fb
fc:
	m.StepsLeft = b - 1
	Fn1062(m, j1)
	a = m.M
	b = m.StepsLeft
	goto fd
fe:
	rr = *(*int32)(unsafe.Add(a, uint32(k)+196))
	m.StepsLeft = b - 1
	Fn3111(m, k+88, j2, rr)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+192)) = 0
	goto ff
es:
	c8 = c7
	at = j4
	j5 = c7
fg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rx = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	switch rx - 10 {
	case 0:
		goto fh
	default:
	case 3:
		goto fi
	}
	bH = c8
	da = at
	bI = j5 + 1
H:
	ka = da + 1
	if uint32(ka) < uint32(fg) {
		c8 = bH
		at = ka
		j5 = bI
		goto fg
	}
	fh = bH
	fi = bI
	goto et
fh:
	j9 = 1
	bH = c8 + j9
	da = at
	bI = j9
	goto H
fi:
	c9 = 1
	j6 = c8 + c9
	j7 = at + c9
	if uint32(fg) <= uint32(j7) {
		bH = j6
		da = at
		bI = c9
		goto H
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(at)+1)))
	if ry == 10 {
		goto fj
	}
	j8 = at
fk:
	bH = j6
	da = j8
	bI = c9
	goto H
fj:
	j8 = j7
	goto fk
eu:
	*(*int32)(unsafe.Add(a, uint32(l)+196)) = 1
	bJ = 0
	*(*int32)(unsafe.Add(a, uint32(l)+184)) = bJ
	a5 = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = a5
	*(*int32)(unsafe.Add(a, uint32(l)+188)) = a5
	kd = *(*int32)(unsafe.Add(a, uint32(a5)+112))
	*(*int32)(unsafe.Add(a, uint32(l)+176)) = kd + 7456
	*(*uint8)(unsafe.Add(a, uint32(l)+144)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(l)+92)) = uint8(bJ)
	*(*int64)(unsafe.Add(a, uint32(l)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(l)+164)) = uint8(bJ)
	*(*uint8)(unsafe.Add(a, uint32(l)+172)) = uint8(bJ)
	*(*int32)(unsafe.Add(a, uint32(l)+168)) = a5 + 184
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = l + 88
	ke = *(*int32)(unsafe.Add(a, uint32(a5)+88))
	if ke != 0 {
		goto fl
	}
fm:
	fj = 1
aq:
	rC = *(*int32)(unsafe.Add(a, uint32(a5+fj<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(l)+180)) = rC
	kh = 0
	*(*uint8)(unsafe.Add(a, uint32(l)+84)) = uint8(kh)
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = kh
	*(*int32)(unsafe.Add(a, uint32(l)+68)) = fi
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = fh
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(as)+12)))
	rE = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(l))) = kb
	if rD != 0 {
		goto fn
	}
	ki = 8637602
fo:
	*(*int32)(unsafe.Add(a, uint32(l)+60)) = ki
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = l + 202
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l + 213
	rF = m.G0
	kj = 16
	db = rF - kj
	m.G0 = db
	*(*int32)(unsafe.Add(a, uint32(db)+12)) = l
	m.StepsLeft = b - 1
	Fn6544(m, l+88, l+60, 0, 87, db+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = db + kj
	kk = *(*int32)(unsafe.Add(a, uint32(l)+72))
	if kk != 0 {
		goto fp
	}
fq:
	kl = *(*int32)(unsafe.Add(a, uint32(l)+192))
	if kl != 0 {
		goto fr
	}
fs:
	m.StepsLeft = b - 1
	Fn3107(m, l+88)
	a = m.M
	b = m.StepsLeft
	goto ev
fl:
	kf = 2
	kg = *(*int32)(unsafe.Add(a, uint32(kd)+568))
	if kg == 0 {
		fj = kf
		goto aq
	}
	rB = *(*int32)(unsafe.Add(a, uint32(ke)+296))
	if rB != kg {
		fj = kf
		goto aq
	}
	goto fm
fn:
	ki = rE
	goto fo
fp:
	m.StepsLeft = b - 1
	Fn1062(m, kk)
	a = m.M
	b = m.StepsLeft
	goto fq
fr:
	rG = *(*int32)(unsafe.Add(a, uint32(l)+196))
	m.StepsLeft = b - 1
	Fn3111(m, l+88, kl, rG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+192)) = 0
	goto fs
eq:
	km = 1
	kn = *(*int32)(unsafe.Add(a, uint32(dc)+176))
	fl = *(*int32)(unsafe.Add(a, uint32(dc)+172))
	if uint32(kn) < uint32(fl) {
		goto ft
	}
	ku = fk
	kv = km
fu:
	m.StepsLeft = b - 1
	Fn6818(m, dc, 8463657, kv, ku)
	a = m.M
	b = m.StepsLeft
	goto er
ft:
	au = kn
	ko = fk
	dd = km
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	switch rJ - 10 {
	case 0:
		goto fw
	default:
	case 3:
		goto fx
	}
	df = au
	bK = ko + 1
	bL = dd
I:
	kt = df + 1
	if uint32(kt) < uint32(fl) {
		au = kt
		ko = bK
		dd = bL
		goto fv
	}
	ku = bK
	kv = bL
	goto fu
fw:
	ks = 1
	df = au
	bK = ks
	bL = dd + ks
	goto I
fx:
	de = 1
	kp = dd + de
	kq = au + de
	if uint32(fl) <= uint32(kq) {
		df = au
		bK = de
		bL = kp
		goto I
	}
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(au)+1)))
	if rK == 10 {
		goto fy
	}
	kr = au
fz:
	df = kr
	bK = de
	bL = kp
	goto I
fy:
	kr = kq
	goto fz
em:
	dg = Z + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = dg
	if w == dg {
		goto d2
	}
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	kx = dg
	ky = rL
	goto en
d6:
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(fm)+uint32(_consts[97]))))
	if rO != 0 {
		goto d7
	}
	aw = bM
	goto B
d8:
	*(*int32)(unsafe.Add(a, uint32(c))) = aw + kC
	ec = uq
	goto ao
C:
	*(*int32)(unsafe.Add(a, uint32(c))) = x
	ec = float64(0)
	goto ao
d9:
	oA = math.Float64frombits(uint64(0xfff0000000000000))
	goto ea
eb:
	T = base.F64_neg(ec)
	goto ec
ed:
	kD = fp
	goto ee
ef:
	oB = math.Float64frombits(uint64(0x7ff8000000000000))
	goto eg
eh:
	ot = base.I64_reinterpret_f64(oB)
	goto ei
ej:
	m.StepsLeft = b - 1
	rV = Fn5473(m, J+112)
	a = m.M
	b = m.StepsLeft
	if rV == 0 {
		dj = fq
		goto D
	}
	rW = *(*int32)(unsafe.Add(a, uint32(J)+120))
	kJ = rW
	goto ek
d3:
	kL = 1
	kM = *(*int32)(unsafe.Add(a, uint32(dk)+176))
	fs = *(*int32)(unsafe.Add(a, uint32(dk)+172))
	if uint32(kM) < uint32(fs) {
		goto fA
	}
	kT = fr
	kU = kL
fB:
	m.StepsLeft = b - 1
	Fn6818(m, dk, 8476619, kU, kT)
	a = m.M
	b = m.StepsLeft
	goto d4
fA:
	ax = kM
	kN = fr
	dl = kL
fC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	switch r2 - 10 {
	case 0:
		goto fD
	default:
	case 3:
		goto fE
	}
	dn = ax
	bN = kN + 1
	bO = dl
J:
	kS = dn + 1
	if uint32(kS) < uint32(fs) {
		ax = kS
		kN = bN
		dl = bO
		goto fC
	}
	kT = bN
	kU = bO
	goto fB
fD:
	kR = 1
	dn = ax
	bN = kR
	bO = dl + kR
	goto J
fE:
	dm = 1
	kO = dl + dm
	kP = ax + dm
	if uint32(fs) <= uint32(kP) {
		dn = ax
		bN = dm
		bO = kO
		goto J
	}
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+1)))
	if r3 == 10 {
		goto fF
	}
	kQ = ax
fG:
	dn = kQ
	bN = dm
	bO = kO
	goto J
fF:
	kQ = kP
	goto fG
d0:
	kV = 1
	kW = *(*int32)(unsafe.Add(a, uint32(do)+176))
	fu = *(*int32)(unsafe.Add(a, uint32(do)+172))
	if uint32(kW) < uint32(fu) {
		goto fH
	}
	k3 = ft
	k4 = kV
fI:
	m.StepsLeft = b - 1
	Fn6818(m, do, 8463906, k4, k3)
	a = m.M
	b = m.StepsLeft
	goto d1
fH:
	ay = kW
	kX = ft
	dp = kV
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(ay))))
	switch r5 - 10 {
	case 0:
		goto fK
	default:
	case 3:
		goto fL
	}
	dr = ay
	bP = kX + 1
	bQ = dp
K:
	k2 = dr + 1
	if uint32(k2) < uint32(fu) {
		ay = k2
		kX = bP
		dp = bQ
		goto fJ
	}
	k3 = bP
	k4 = bQ
	goto fI
fK:
	k1 = 1
	dr = ay
	bP = k1
	bQ = dp + k1
	goto K
fL:
	dq = 1
	kY = dp + dq
	kZ = ay + dq
	if uint32(fu) <= uint32(kZ) {
		dr = ay
		bP = dq
		bQ = kY
		goto K
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(ay)+1)))
	if r6 == 10 {
		goto fM
	}
	k0 = ay
fN:
	dr = k0
	bP = dq
	bQ = kY
	goto K
fM:
	k0 = kZ
	goto fN
dE:
	dt = ds
	aA = k6
	k7 = ds
fO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	switch r8 - 10 {
	case 0:
		goto fP
	default:
	case 3:
		goto fQ
	}
	bR = dt
	dv = aA
	bS = k7 + 1
L:
	lc = dv + 1
	if uint32(lc) < uint32(fv) {
		dt = bR
		aA = lc
		k7 = bS
		goto fO
	}
	fw = bR
	fx = bS
	goto dF
fP:
	lb = 1
	bR = dt + lb
	dv = aA
	bS = lb
	goto L
fQ:
	du = 1
	k8 = dt + du
	k9 = aA + du
	if uint32(fv) <= uint32(k9) {
		bR = k8
		dv = aA
		bS = du
		goto L
	}
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(aA)+1)))
	if r9 == 10 {
		goto fR
	}
	la = aA
fS:
	bR = k8
	dv = la
	bS = du
	goto L
fR:
	la = k9
	goto fS
dG:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = 1
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(n)+184)) = bT
	a6 = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = a6
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = a6
	lf = *(*int32)(unsafe.Add(a, uint32(a6)+112))
	*(*int32)(unsafe.Add(a, uint32(n)+176)) = lf + 7456
	*(*uint8)(unsafe.Add(a, uint32(n)+144)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(n)+92)) = uint8(bT)
	*(*int64)(unsafe.Add(a, uint32(n)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(n)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(n)+164)) = uint8(bT)
	*(*uint8)(unsafe.Add(a, uint32(n)+172)) = uint8(bT)
	*(*int32)(unsafe.Add(a, uint32(n)+168)) = a6 + 184
	*(*int32)(unsafe.Add(a, uint32(n)+88)) = n + 88
	lg = *(*int32)(unsafe.Add(a, uint32(a6)+88))
	if lg != 0 {
		goto fT
	}
fU:
	fy = 1
ar:
	sd = *(*int32)(unsafe.Add(a, uint32(a6+fy<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(n)+180)) = sd
	lj = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+84)) = uint8(lj)
	*(*int32)(unsafe.Add(a, uint32(n)+72)) = lj
	*(*int32)(unsafe.Add(a, uint32(n)+68)) = fx
	*(*int32)(unsafe.Add(a, uint32(n)+64)) = fw
	se = int32(*(*uint8)(unsafe.Add(a, uint32(az)+12)))
	sf = *(*int32)(unsafe.Add(a, uint32(az)+8))
	*(*int32)(unsafe.Add(a, uint32(n))) = ld
	if se != 0 {
		goto fV
	}
	lk = 8637602
fW:
	*(*int32)(unsafe.Add(a, uint32(n)+60)) = lk
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = n + 202
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = n + 213
	sg = m.G0
	ll = 16
	dw = sg - ll
	m.G0 = dw
	*(*int32)(unsafe.Add(a, uint32(dw)+12)) = n
	m.StepsLeft = b - 1
	Fn6544(m, n+88, n+60, 0, 87, dw+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = dw + ll
	lm = *(*int32)(unsafe.Add(a, uint32(n)+72))
	if lm != 0 {
		goto fX
	}
fY:
	ln = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if ln != 0 {
		goto fZ
	}
f0:
	m.StepsLeft = b - 1
	Fn3107(m, n+88)
	a = m.M
	b = m.StepsLeft
	goto dH
fT:
	lh = 2
	li = *(*int32)(unsafe.Add(a, uint32(lf)+568))
	if li == 0 {
		fy = lh
		goto ar
	}
	sc = *(*int32)(unsafe.Add(a, uint32(lg)+296))
	if sc != li {
		fy = lh
		goto ar
	}
	goto fU
fV:
	lk = sf
	goto fW
fX:
	m.StepsLeft = b - 1
	Fn1062(m, lm)
	a = m.M
	b = m.StepsLeft
	goto fY
fZ:
	sh = *(*int32)(unsafe.Add(a, uint32(n)+196))
	m.StepsLeft = b - 1
	Fn3111(m, n+88, ln, sh)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = 0
	goto f0
i:
	O = aP - 3
	goto Z
bo:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bU + 1
	B = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aS = *(*int32)(unsafe.Add(a, uint32(B)))
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(B)+36)))
	if uint32(aQ) <= 2 {
		goto f1
	}
	if uint32(aQ) < 1073741823 {
		goto e
	}
	sk = *(*int32)(unsafe.Add(a, uint32(aS)+160))
	lC = 1
	*(*int32)(unsafe.Add(a, uint32(aS)+160)) = sk + lC
	lD = 0
	m.StepsLeft = b - 1
	Fn1069(m, aS, 129, lD)
	a = m.M
	b = m.StepsLeft
	sl = *(*int32)(unsafe.Add(a, uint32(aS)+160))
	*(*int32)(unsafe.Add(a, uint32(aS)+160)) = sl - lC
	fG = lD
f2:
	if fG == 0 {
		goto f3
	}
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = base.I64_extend_i32_u(fG) | -489626271744
	P = *(*int32)(unsafe.Add(a, uint32(B)))
	if uint32(aR) <= 2 {
		goto f4
	}
	if uint32(aR) < 1073741823 {
		goto f
	}
	sn = *(*int32)(unsafe.Add(a, uint32(P)+160))
	lM = 1
	*(*int32)(unsafe.Add(a, uint32(P)+160)) = sn + lM
	lN = 0
	m.StepsLeft = b - 1
	Fn1069(m, P, 129, lN)
	a = m.M
	b = m.StepsLeft
	so = *(*int32)(unsafe.Add(a, uint32(P)+160))
	*(*int32)(unsafe.Add(a, uint32(P)+160)) = so - lM
	fJ = lN
f5:
	*(*int32)(unsafe.Add(a, uint32(c))) = P + 24
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = fJ
	sq = *(*int32)(unsafe.Add(a, uint32(P)+24))
	*(*int32)(unsafe.Add(a, uint32(P)+24)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = sq
	fK = 11
	if fJ == 0 {
		dz = fK
		goto M
	}
	sr = *(*int32)(unsafe.Add(a, uint32(B)))
	m.StepsLeft = b - 1
	lP = Fn1835(m, sr, c+8, B+16)
	a = m.M
	b = m.StepsLeft
	if lP == 0 {
		dz = fK
		goto M
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(B)+120))
	ss = *(*int32)(unsafe.Add(a, uint32(B)+124))
	if lQ == ss {
		goto f6
	}
	lR = lQ
f7:
	sv = *(*int32)(unsafe.Add(a, uint32(B)+116))
	*(*int32)(unsafe.Add(a, uint32(sv+lR<<2))) = lP
	sw = *(*int32)(unsafe.Add(a, uint32(B)+120))
	*(*int32)(unsafe.Add(a, uint32(B)+120)) = sw + 1
	dz = 0
M:
	sx = *(*int32)(unsafe.Add(a, uint32(c)))
	sy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(sx))) = sy
	t = dz
	goto a
N:
	fG = fF
	goto f2
e:
	m.StepsLeft = b - 1
	sm = Fn5977(m, aS, ad, aQ, sj)
	a = m.M
	b = m.StepsLeft
	fF = sm
	goto N
f8:
	lE = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[96])))
	if lE != 0 {
		fF = lE
		goto N
	}
	goto e
f1:
	lv = *(*int32)(unsafe.Add(a, uint32(aS)+112))
	if aQ == 0 {
		goto f8
	}
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[76])))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if aQ == 1 {
		goto f9
	}
	if base.I32_extend8_s(fE) < 0 {
		goto e
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(fE)+uint32(_consts[94]))))
	if lx == 255 {
		goto e
	}
	ly = int32(*(*int8)(unsafe.Add(a, uint32(ad)+1)))
	if ly < 0 {
		goto e
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(ly)+uint32(_consts[94]))))
	if lz == 255 {
		goto e
	}
	lA = lw + lx<<8 + lz<<2
ga:
	lB = *(*int32)(unsafe.Add(a, uint32(lA)))
	if lB == 0 {
		goto e
	}
	fF = lB
	goto N
f9:
	lA = lw + fE<<2 + 16384
	goto ga
f3:
	t = 11
	goto a
O:
	fJ = fI
	goto f5
f:
	m.StepsLeft = b - 1
	sp = Fn5977(m, P, u, aR, 0)
	a = m.M
	b = m.StepsLeft
	fI = sp
	goto O
gb:
	lO = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[96])))
	if lO != 0 {
		fI = lO
		goto O
	}
	goto f
f4:
	lF = *(*int32)(unsafe.Add(a, uint32(P)+112))
	if aR == 0 {
		goto gb
	}
	lG = *(*int32)(unsafe.Add(a, uint32(lF)+uint32(_consts[76])))
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if aR == 1 {
		goto gc
	}
	if base.I32_extend8_s(fH) < 0 {
		goto f
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(fH)+uint32(_consts[94]))))
	if lH == 255 {
		goto f
	}
	lI = int32(*(*int8)(unsafe.Add(a, uint32(u)+1)))
	if lI < 0 {
		goto f
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(lI)+uint32(_consts[94]))))
	if lJ == 255 {
		goto f
	}
	lK = lG + lH<<8 + lJ<<2
gd:
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	if lL == 0 {
		goto f
	}
	fI = lL
	goto O
gc:
	lK = lG + fH<<2 + 16384
	goto gd
f6:
	m.StepsLeft = b - 1
	st = Fn11117(m, B+112, 16, 64)
	a = m.M
	b = m.StepsLeft
	if st == 0 {
		dz = fK
		goto M
	}
	su = *(*int32)(unsafe.Add(a, uint32(B)+120))
	lR = su
	goto f7
bp:
	fL = 1
	lS = 12
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sz = *(*int32)(unsafe.Add(a, uint32(aB)+24))
	if sz == fL {
		t = lS
		goto a
	}
	lT = 1
	lU = *(*int32)(unsafe.Add(a, uint32(aB)+176))
	fM = *(*int32)(unsafe.Add(a, uint32(aB)+172))
	if uint32(lU) < uint32(fM) {
		goto ge
	}
	fN = lT
	fO = fL
gf:
	l2 = 8482594
	sC = m.G0
	o = sC - 224
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+48)) = fO
	l3 = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, o+213, l3, o+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+32)) = fN
	m.StepsLeft = b - 1
	Fn2728(m, o+202, l3, o+32)
	a = m.M
	b = m.StepsLeft
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+4)))
	if sD == 1 {
		goto gg
	}
	sK = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = l2
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = o + 213
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = o + 202
	m.StepsLeft = b - 1
	Fn1069(m, sK, 87, o+16)
	a = m.M
	b = m.StepsLeft
gh:
	m.G0 = o + 224
	t = lS
	goto a
ge:
	dA = lT
	aC = lU
	lV = fL
gi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sA = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	switch sA - 10 {
	case 0:
		goto gj
	default:
	case 3:
		goto gk
	}
	bV = dA
	dC = aC
	bW = lV + 1
P:
	l1 = dC + 1
	if uint32(l1) < uint32(fM) {
		dA = bV
		aC = l1
		lV = bW
		goto gi
	}
	fN = bV
	fO = bW
	goto gf
gj:
	lZ = 1
	bV = dA + lZ
	dC = aC
	bW = lZ
	goto P
gk:
	dB = 1
	lW = dA + dB
	lX = aC + dB
	if uint32(fM) <= uint32(lX) {
		bV = lW
		dC = aC
		bW = dB
		goto P
	}
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1)))
	if sB == 10 {
		goto gl
	}
	lY = aC
gm:
	bV = lW
	dC = lY
	bW = dB
	goto P
gl:
	lY = lX
	goto gm
gg:
	*(*int32)(unsafe.Add(a, uint32(o)+196)) = 1
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(o)+184)) = bX
	a7 = *(*int32)(unsafe.Add(a, uint32(aB)))
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = a7
	*(*int32)(unsafe.Add(a, uint32(o)+188)) = a7
	l4 = *(*int32)(unsafe.Add(a, uint32(a7)+112))
	*(*int32)(unsafe.Add(a, uint32(o)+176)) = l4 + 7456
	*(*uint8)(unsafe.Add(a, uint32(o)+144)) = uint8(bX)
	*(*uint8)(unsafe.Add(a, uint32(o)+92)) = uint8(bX)
	*(*int64)(unsafe.Add(a, uint32(o)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(o)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(o)+164)) = uint8(bX)
	*(*uint8)(unsafe.Add(a, uint32(o)+172)) = uint8(bX)
	*(*int32)(unsafe.Add(a, uint32(o)+168)) = a7 + 184
	*(*int32)(unsafe.Add(a, uint32(o)+88)) = o + 88
	l5 = *(*int32)(unsafe.Add(a, uint32(a7)+88))
	if l5 != 0 {
		goto gn
	}
gp:
	fP = 1
as:
	sF = *(*int32)(unsafe.Add(a, uint32(a7+fP<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(o)+180)) = sF
	l8 = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+84)) = uint8(l8)
	*(*int32)(unsafe.Add(a, uint32(o)+72)) = l8
	*(*int32)(unsafe.Add(a, uint32(o)+68)) = fO
	*(*int32)(unsafe.Add(a, uint32(o)+64)) = fN
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+12)))
	sH = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	*(*int32)(unsafe.Add(a, uint32(o))) = l2
	if sG != 0 {
		goto gq
	}
	l9 = 8637602
gr:
	*(*int32)(unsafe.Add(a, uint32(o)+60)) = l9
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = o + 202
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = o + 213
	sI = m.G0
	ma = 16
	dD = sI - ma
	m.G0 = dD
	*(*int32)(unsafe.Add(a, uint32(dD)+12)) = o
	m.StepsLeft = b - 1
	Fn6544(m, o+88, o+60, 0, 87, dD+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = dD + ma
	mb = *(*int32)(unsafe.Add(a, uint32(o)+72))
	if mb != 0 {
		goto gs
	}
gt:
	mc = *(*int32)(unsafe.Add(a, uint32(o)+192))
	if mc != 0 {
		goto gu
	}
gv:
	m.StepsLeft = b - 1
	Fn3107(m, o+88)
	a = m.M
	b = m.StepsLeft
	goto gh
gn:
	l6 = 2
	l7 = *(*int32)(unsafe.Add(a, uint32(l4)+568))
	if l7 == 0 {
		fP = l6
		goto as
	}
	sE = *(*int32)(unsafe.Add(a, uint32(l5)+296))
	if sE != l7 {
		fP = l6
		goto as
	}
	goto gp
gq:
	l9 = sH
	goto gr
gs:
	m.StepsLeft = b - 1
	Fn1062(m, mb)
	a = m.M
	b = m.StepsLeft
	goto gt
gu:
	sJ = *(*int32)(unsafe.Add(a, uint32(o)+196))
	m.StepsLeft = b - 1
	Fn3111(m, o+88, mc, sJ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+192)) = 0
	goto gv
gw:
	gm = 1
	nP = 12
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ua = *(*int32)(unsafe.Add(a, uint32(aK)+24))
	if ua == gm {
		y = nP
		goto b
	}
	nQ = 1
	nR = *(*int32)(unsafe.Add(a, uint32(aK)+176))
	gn = *(*int32)(unsafe.Add(a, uint32(aK)+172))
	if uint32(nR) < uint32(gn) {
		goto gx
	}
	gp = nQ
	gq = gm
gy:
	nY = 8493761
	ud = m.G0
	s = ud - 224
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = gq
	nZ = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, s+213, nZ, s+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = gp
	m.StepsLeft = b - 1
	Fn2728(m, s+202, nZ, s+32)
	a = m.M
	b = m.StepsLeft
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+4)))
	if ue == 1 {
		goto gz
	}
	ul = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = nY
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = s + 213
	*(*int32)(unsafe.Add(a, uint32(s)+20)) = s + 202
	m.StepsLeft = b - 1
	Fn1069(m, ul, 87, s+16)
	a = m.M
	b = m.StepsLeft
gA:
	m.G0 = s + 224
	y = nP
	goto b
o:
	goto gw
br:
	K = bY - aT
	mi = c + 4
	aU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if sN == 1 {
		goto gB
	}
	sT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(sT-aU) < uint32(K) {
		goto gC
	}
	mk = aU
gD:
	fS = mk + K
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fS
	if uint32(fS) < uint32(aU) {
		goto gE
	}
	if aT != 0 {
		goto gF
	}
	dF = 1
gG:
	ml = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ml != 0 {
		goto gH
	}
	mm = 2
gI:
	mn = aU<<1 + mm
	if uint32(K) <= 15 {
		goto gJ
	}
	m.StepsLeft = b - 1
	Fn315(m, dF, K, mn, fS-aU)
	a = m.M
	b = m.StepsLeft
Q:
	fV = 1
at:
	if fV == 0 {
		goto gK
	}
	sX = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	sY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = sY
	aD = sX
	goto bs
gE:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
gB:
	sO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(sO) < uint32(K+aU) {
		goto gL
	}
	mj = aU
gM:
	if K != 0 {
		goto gN
	}
gO:
	sS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = sS + K
	goto Q
gL:
	m.StepsLeft = b - 1
	sP = Fn1105(m, mi, K)
	a = m.M
	b = m.StepsLeft
	if sP != 0 {
		sQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
		mj = sQ
		goto gM
	}
	fV = 0
	goto at
gN:
	sR = *(*int32)(unsafe.Add(a, uint32(c)+12))
	base.MemoryCopy(m, sR+mj, aT, K)
	goto gO
gC:
	m.StepsLeft = b - 1
	sU = Fn1106(m, mi, K)
	a = m.M
	b = m.StepsLeft
	if sU != 0 {
		sV = *(*int32)(unsafe.Add(a, uint32(c)+16))
		mk = sV
		goto gD
	}
	fV = 0
	goto at
gF:
	dF = aT
	goto gG
gH:
	mm = ml
	goto gI
gJ:
	if aT == bY {
		goto Q
	}
	fT = mn
	fU = dF
gP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(fU))))
	*(*uint16)(unsafe.Add(a, uint32(fT))) = uint16(sW)
	mo = fU + 1
	if uint32(mo) < uint32(K+dF) {
		fT = fT + 2
		fU = mo
		goto gP
	}
	goto Q
gK:
	y = 11
	goto b
bt:
	if mp == 34 {
		goto gQ
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A
	f1 = 1
	mI = 12
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tk = *(*int32)(unsafe.Add(a, uint32(aE)+24))
	if tk == f1 {
		y = mI
		goto b
	}
	mJ = 1
	mK = *(*int32)(unsafe.Add(a, uint32(aE)+176))
	f2 = *(*int32)(unsafe.Add(a, uint32(aE)+172))
	if uint32(mK) < uint32(f2) {
		goto gR
	}
	f3 = mJ
	f4 = f1
gS:
	mR = 8482634
	tn = m.G0
	p = tn - 224
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+48)) = f4
	mS = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, p+213, mS, p+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+32)) = f3
	m.StepsLeft = b - 1
	Fn2728(m, p+202, mS, p+32)
	a = m.M
	b = m.StepsLeft
	to = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+4)))
	if to == 1 {
		goto gT
	}
	tv = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = mR
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = p + 213
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = p + 202
	m.StepsLeft = b - 1
	Fn1069(m, tv, 87, p+16)
	a = m.M
	b = m.StepsLeft
gU:
	m.G0 = p + 224
	y = mI
	goto b
gQ:
	fW = *(*int32)(unsafe.Add(a, uint32(l0)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+112)))
	if mq == mr {
		goto gV
	}
	if 1073741823 <= uint32(mq-mr) {
		goto gW
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(C)+36)))
	mu = *(*int32)(unsafe.Add(a, uint32(c)))
	s5 = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if s5 == 1 {
		goto gX
	}
	m.StepsLeft = b - 1
	s7 = Fn5138(m, c, mu, mt)
	a = m.M
	b = m.StepsLeft
	dH = s7
au:
	if dH == 0 {
		goto gY
	}
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = base.I64_extend_i32_u(dH) | -489626271744
	Q = *(*int32)(unsafe.Add(a, uint32(C)))
	if fW != 0 {
		goto gZ
	}
	dI = 1
g0:
	b0 = dG - fW
	if uint32(b0) <= 2 {
		goto g1
	}
	if uint32(b0) < 1073741823 {
		goto g
	}
	s8 = *(*int32)(unsafe.Add(a, uint32(Q)+160))
	mC = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+160)) = s8 + mC
	mD = 0
	m.StepsLeft = b - 1
	Fn1069(m, Q, 129, mD)
	a = m.M
	b = m.StepsLeft
	s9 = *(*int32)(unsafe.Add(a, uint32(Q)+160))
	*(*int32)(unsafe.Add(a, uint32(Q)+160)) = s9 - mC
	fZ = mD
g2:
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = Q + 24
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = fZ
	tb = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = tb
	f0 = 11
	if fZ == 0 {
		dJ = f0
		goto R
	}
	tc = *(*int32)(unsafe.Add(a, uint32(C)))
	m.StepsLeft = b - 1
	mF = Fn1835(m, tc, c+124, C+16)
	a = m.M
	b = m.StepsLeft
	if mF == 0 {
		dJ = f0
		goto R
	}
	mG = *(*int32)(unsafe.Add(a, uint32(C)+120))
	td = *(*int32)(unsafe.Add(a, uint32(C)+124))
	if mG == td {
		goto g3
	}
	mH = mG
g4:
	tg = *(*int32)(unsafe.Add(a, uint32(C)+116))
	*(*int32)(unsafe.Add(a, uint32(tg+mH<<2))) = mF
	th = *(*int32)(unsafe.Add(a, uint32(C)+120))
	*(*int32)(unsafe.Add(a, uint32(C)+120)) = th + 1
	dJ = 0
R:
	ti = *(*int32)(unsafe.Add(a, uint32(c)+116))
	tj = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(ti))) = tj
	y = dJ
	goto b
gV:
	sZ = *(*int32)(unsafe.Add(a, uint32(c)))
	s0 = *(*int32)(unsafe.Add(a, uint32(sZ)+112))
	s1 = *(*int32)(unsafe.Add(a, uint32(s0)+uint32(_consts[98])))
	s2 = *(*int32)(unsafe.Add(a, uint32(s1)+448))
	dH = s2
	goto au
gW:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	s3 = *(*int32)(unsafe.Add(a, uint32(bZ)+160))
	ms = 1
	*(*int32)(unsafe.Add(a, uint32(bZ)+160)) = s3 + ms
	m.StepsLeft = b - 1
	Fn11038(m, bZ, 129, 0, ms)
	a = m.M
	b = m.StepsLeft
	s4 = *(*int32)(unsafe.Add(a, uint32(bZ)+160))
	*(*int32)(unsafe.Add(a, uint32(bZ)+160)) = s4 - 1
	y = 11
	goto b
gX:
	m.StepsLeft = b - 1
	s6 = Fn5137(m, c, mu, mt)
	a = m.M
	b = m.StepsLeft
	dH = s6
	goto au
gY:
	y = 11
	goto b
gZ:
	dI = fW
	goto g0
S:
	fZ = fY
	goto g2
g:
	m.StepsLeft = b - 1
	ta = Fn5977(m, Q, dI, b0, 0)
	a = m.M
	b = m.StepsLeft
	fY = ta
	goto S
g5:
	mE = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[96])))
	if mE != 0 {
		fY = mE
		goto S
	}
	goto g
g1:
	mv = *(*int32)(unsafe.Add(a, uint32(Q)+112))
	if b0 == 0 {
		goto g5
	}
	mw = *(*int32)(unsafe.Add(a, uint32(mv)+uint32(_consts[76])))
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	if b0 == 1 {
		goto g6
	}
	if base.I32_extend8_s(fX) < 0 {
		goto g
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(fX)+uint32(_consts[94]))))
	if mx == 255 {
		goto g
	}
	my = int32(*(*int8)(unsafe.Add(a, uint32(dI)+1)))
	if my < 0 {
		goto g
	}
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(my)+uint32(_consts[94]))))
	if mz == 255 {
		goto g
	}
	mA = mw + mx<<8 + mz<<2
g7:
	mB = *(*int32)(unsafe.Add(a, uint32(mA)))
	if mB == 0 {
		goto g
	}
	fY = mB
	goto S
g6:
	mA = mw + fX<<2 + 16384
	goto g7
g3:
	m.StepsLeft = b - 1
	te = Fn11117(m, C+112, 16, 64)
	a = m.M
	b = m.StepsLeft
	if te == 0 {
		dJ = f0
		goto R
	}
	tf = *(*int32)(unsafe.Add(a, uint32(C)+120))
	mH = tf
	goto g4
gR:
	dK = mJ
	aF = mK
	mL = f1
g8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tl = int32(*(*uint8)(unsafe.Add(a, uint32(aF))))
	switch tl - 10 {
	case 0:
		goto g9
	default:
	case 3:
		goto ha
	}
	b1 = dK
	dM = aF
	b2 = mL + 1
T:
	mQ = dM + 1
	if uint32(mQ) < uint32(f2) {
		dK = b1
		aF = mQ
		mL = b2
		goto g8
	}
	f3 = b1
	f4 = b2
	goto gS
g9:
	mP = 1
	b1 = dK + mP
	dM = aF
	b2 = mP
	goto T
ha:
	dL = 1
	mM = dK + dL
	mN = aF + dL
	if uint32(f2) <= uint32(mN) {
		b1 = mM
		dM = aF
		b2 = dL
		goto T
	}
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(aF)+1)))
	if tm == 10 {
		goto hb
	}
	mO = aF
hc:
	b1 = mM
	dM = mO
	b2 = dL
	goto T
hb:
	mO = mN
	goto hc
gT:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = 1
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(p)+184)) = b3
	a8 = *(*int32)(unsafe.Add(a, uint32(aE)))
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = a8
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = a8
	mT = *(*int32)(unsafe.Add(a, uint32(a8)+112))
	*(*int32)(unsafe.Add(a, uint32(p)+176)) = mT + 7456
	*(*uint8)(unsafe.Add(a, uint32(p)+144)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint32(p)+92)) = uint8(b3)
	*(*int64)(unsafe.Add(a, uint32(p)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(p)+164)) = uint8(b3)
	*(*uint8)(unsafe.Add(a, uint32(p)+172)) = uint8(b3)
	*(*int32)(unsafe.Add(a, uint32(p)+168)) = a8 + 184
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = p + 88
	mU = *(*int32)(unsafe.Add(a, uint32(a8)+88))
	if mU != 0 {
		goto hd
	}
he:
	f5 = 1
av:
	tq = *(*int32)(unsafe.Add(a, uint32(a8+f5<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(p)+180)) = tq
	mX = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+84)) = uint8(mX)
	*(*int32)(unsafe.Add(a, uint32(p)+72)) = mX
	*(*int32)(unsafe.Add(a, uint32(p)+68)) = f4
	*(*int32)(unsafe.Add(a, uint32(p)+64)) = f3
	tr = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+12)))
	ts = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	*(*int32)(unsafe.Add(a, uint32(p))) = mR
	if tr != 0 {
		goto hf
	}
	mY = 8637602
hg:
	*(*int32)(unsafe.Add(a, uint32(p)+60)) = mY
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = p + 202
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = p + 213
	tt = m.G0
	mZ = 16
	dN = tt - mZ
	m.G0 = dN
	*(*int32)(unsafe.Add(a, uint32(dN)+12)) = p
	m.StepsLeft = b - 1
	Fn6544(m, p+88, p+60, 0, 87, dN+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = dN + mZ
	m0 = *(*int32)(unsafe.Add(a, uint32(p)+72))
	if m0 != 0 {
		goto hh
	}
hi:
	m1 = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if m1 != 0 {
		goto hj
	}
hk:
	m.StepsLeft = b - 1
	Fn3107(m, p+88)
	a = m.M
	b = m.StepsLeft
	goto gU
hd:
	mV = 2
	mW = *(*int32)(unsafe.Add(a, uint32(mT)+568))
	if mW == 0 {
		f5 = mV
		goto av
	}
	tp = *(*int32)(unsafe.Add(a, uint32(mU)+296))
	if tp != mW {
		f5 = mV
		goto av
	}
	goto he
hf:
	mY = ts
	goto hg
hh:
	m.StepsLeft = b - 1
	Fn1062(m, m0)
	a = m.M
	b = m.StepsLeft
	goto hi
hj:
	tu = *(*int32)(unsafe.Add(a, uint32(p)+196))
	m.StepsLeft = b - 1
	Fn3111(m, p+88, m1, tu)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = 0
	goto hk
c:
	tZ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if tZ != 1 {
		goto aw
	}
	if uint32(L&65535) <= 255 {
		goto hl
	}
	m.StepsLeft = b - 1
	t4 = Fn5134(m, c)
	a = m.M
	b = m.StepsLeft
	if t4 != 0 {
		goto aw
	}
	y = 11
	goto b
ax:
	if uint32(dO&255) < 10 {
		gg = dO
		goto ay
	}
	if uint32((b5-65)&255) <= 25 {
		goto hm
	}
	gg = b5 - 87
ay:
	if uint32(dP&255) < 10 {
		gh = dP
		goto az
	}
	if uint32((b6-65)&255) <= 25 {
		goto hn
	}
	gh = b6 - 87
az:
	if uint32(dQ&255) < 10 {
		gi = dQ
		goto aA
	}
	if uint32((b7-65)&255) <= 25 {
		goto ho
	}
	gi = b7 - 87
aA:
	if uint32(dR&255) < 10 {
		gj = dR
		goto aB
	}
	if uint32((b8-65)&255) <= 25 {
		goto hp
	}
	gj = b8 - 87
aB:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = A + 6
	L = gh<<8 | gg<<12 | gi&255<<4 | gj&255
	goto c
bu:
	L = 47
	goto c
bB:
	if uint32(aD-b4) < 4 {
		goto m
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	dO = b5 - 48
	tx = base.B2i32(uint32(dO&255) < 10)
	if uint32(dO&255) < 10 {
		goto aC
	}
	switch b5 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aC
	default:
	}
m:
	if aD == b4 {
		goto aD
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	if uint32((m3-48)&255) < 10 {
		goto aE
	}
	switch m3 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aE
	default:
	}
aD:
	f6 = 1
	m7 = 12
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tB = *(*int32)(unsafe.Add(a, uint32(aG)+24))
	if tB == f6 {
		y = m7
		goto b
	}
	m8 = 1
	m9 = *(*int32)(unsafe.Add(a, uint32(aG)+176))
	f7 = *(*int32)(unsafe.Add(a, uint32(aG)+172))
	if uint32(m9) < uint32(f7) {
		goto hq
	}
	f8 = m8
	f9 = f6
hr:
	ng = 8509093
	tE = m.G0
	q = tE - 224
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+48)) = f9
	nh = 8406691
	m.StepsLeft = b - 1
	Fn2728(m, q+213, nh, q+48)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+32)) = f8
	m.StepsLeft = b - 1
	Fn2728(m, q+202, nh, q+32)
	a = m.M
	b = m.StepsLeft
	tF = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+4)))
	if tF == 1 {
		goto hs
	}
	tM = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = ng
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = q + 213
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 202
	m.StepsLeft = b - 1
	Fn1069(m, tM, 87, q+16)
	a = m.M
	b = m.StepsLeft
ht:
	m.G0 = q + 224
	y = m7
	goto b
bA:
	L = 9
	goto c
bz:
	L = 13
	goto c
by:
	L = 10
	goto c
bx:
	L = 12
	goto c
bw:
	L = 8
	goto c
bv:
	L = 92
	goto c
aC:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	dP = b6 - 48
	ty = base.B2i32(uint32(dP&255) < 10)
	if uint32(dP&255) < 10 {
		goto hu
	}
	switch b6 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto m
	}
hu:
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	dQ = b7 - 48
	tz = base.B2i32(uint32(dQ&255) < 10)
	if uint32(dQ&255) < 10 {
		goto hv
	}
	switch b7 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		goto m
	}
hv:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+5)))
	dR = b8 - 48
	tA = base.B2i32(uint32(dR&255) < 10)
	if uint32(dR&255) < 10 {
		goto ax
	}
	switch b8 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto ax
	default:
		goto m
	}
aE:
	dS = A + 3
	if dS == aD {
		a9 = dS
		goto h
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(dS))))
	if uint32((m4-48)&255) < 10 {
		goto aF
	}
	switch m4 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aF
	default:
		a9 = dS
	}
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = a9
	goto aD
aF:
	dT = A + 4
	if dT == aD {
		a9 = dT
		goto h
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(dT))))
	if uint32((m5-48)&255) < 10 {
		goto hw
	}
	switch m5 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		a9 = dT
		goto h
	}
hw:
	dU = A + 5
	if dU == aD {
		a9 = dU
		goto h
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(dU))))
	if uint32((m6-48)&255) < 10 {
		goto hx
	}
	switch m6 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		a9 = dU
		goto h
	}
hx:
	*(*int32)(unsafe.Add(a, _consts[38])) = 8591173
	base.Wasm_trap_unreachable()
	for {
	}
hq:
	dV = m8
	aH = m9
	na = f6
hy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	switch tC - 10 {
	case 0:
		goto hz
	default:
	case 3:
		goto hA
	}
	b9 = dV
	dX = aH
	ca = na + 1
U:
	nf = dX + 1
	if uint32(nf) < uint32(f7) {
		dV = b9
		aH = nf
		na = ca
		goto hy
	}
	f8 = b9
	f9 = ca
	goto hr
hz:
	ne = 1
	b9 = dV + ne
	dX = aH
	ca = ne
	goto U
hA:
	dW = 1
	nb = dV + dW
	nc = aH + dW
	if uint32(f7) <= uint32(nc) {
		b9 = nb
		dX = aH
		ca = dW
		goto U
	}
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+1)))
	if tD == 10 {
		goto hB
	}
	nd = aH
hC:
	b9 = nb
	dX = nd
	ca = dW
	goto U
hB:
	nd = nc
	goto hC
hs:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = 1
	cb = 0
	*(*int32)(unsafe.Add(a, uint32(q)+184)) = cb
	ba = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = ba
	*(*int32)(unsafe.Add(a, uint32(q)+188)) = ba
	ni = *(*int32)(unsafe.Add(a, uint32(ba)+112))
	*(*int32)(unsafe.Add(a, uint32(q)+176)) = ni + 7456
	*(*uint8)(unsafe.Add(a, uint32(q)+144)) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(q)+92)) = uint8(cb)
	*(*int64)(unsafe.Add(a, uint32(q)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(q)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(q)+164)) = uint8(cb)
	*(*uint8)(unsafe.Add(a, uint32(q)+172)) = uint8(cb)
	*(*int32)(unsafe.Add(a, uint32(q)+168)) = ba + 184
	*(*int32)(unsafe.Add(a, uint32(q)+88)) = q + 88
	nj = *(*int32)(unsafe.Add(a, uint32(ba)+88))
	if nj != 0 {
		goto hD
	}
hE:
	ga = 1
aG:
	tH = *(*int32)(unsafe.Add(a, uint32(ba+ga<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(q)+180)) = tH
	nm = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+84)) = uint8(nm)
	*(*int32)(unsafe.Add(a, uint32(q)+72)) = nm
	*(*int32)(unsafe.Add(a, uint32(q)+68)) = f9
	*(*int32)(unsafe.Add(a, uint32(q)+64)) = f8
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(aG)+12)))
	tJ = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(q))) = ng
	if tI != 0 {
		goto hF
	}
	nn = 8637602
hG:
	*(*int32)(unsafe.Add(a, uint32(q)+60)) = nn
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = q + 202
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = q + 213
	tK = m.G0
	no = 16
	dY = tK - no
	m.G0 = dY
	*(*int32)(unsafe.Add(a, uint32(dY)+12)) = q
	m.StepsLeft = b - 1
	Fn6544(m, q+88, q+60, 0, 87, dY+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = dY + no
	np = *(*int32)(unsafe.Add(a, uint32(q)+72))
	if np != 0 {
		goto hH
	}
hI:
	nq = *(*int32)(unsafe.Add(a, uint32(q)+192))
	if nq != 0 {
		goto hJ
	}
hK:
	m.StepsLeft = b - 1
	Fn3107(m, q+88)
	a = m.M
	b = m.StepsLeft
	goto ht
hD:
	nk = 2
	nl = *(*int32)(unsafe.Add(a, uint32(ni)+568))
	if nl == 0 {
		ga = nk
		goto aG
	}
	tG = *(*int32)(unsafe.Add(a, uint32(nj)+296))
	if tG != nl {
		ga = nk
		goto aG
	}
	goto hE
hF:
	nn = tJ
	goto hG
hH:
	m.StepsLeft = b - 1
	Fn1062(m, np)
	a = m.M
	b = m.StepsLeft
	goto hI
hJ:
	tL = *(*int32)(unsafe.Add(a, uint32(q)+196))
	m.StepsLeft = b - 1
	Fn3111(m, q+88, nq, tL)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = 0
	goto hK
bC:
	dZ = ns
	aJ = nt
	nu = gb
hL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	switch tO - 10 {
	case 0:
		goto hM
	default:
	case 3:
		goto hN
	}
	cc = dZ
	d1 = aJ
	cd = nu + 1
V:
	nz = d1 + 1
	if uint32(nz) < uint32(gc) {
		dZ = cc
		aJ = nz
		nu = cd
		goto hL
	}
	gd = cc
	ge = cd
	goto bD
hM:
	ny = 1
	cc = dZ + ny
	d1 = aJ
	cd = ny
	goto V
hN:
	d0 = 1
	nv = dZ + d0
	nw = aJ + d0
	if uint32(gc) <= uint32(nw) {
		cc = nv
		d1 = aJ
		cd = d0
		goto V
	}
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(aJ)+1)))
	if tP == 10 {
		goto hO
	}
	nx = aJ
hP:
	cc = nv
	d1 = nx
	cd = d0
	goto V
hO:
	nx = nw
	goto hP
bE:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = 1
	ce = 0
	*(*int32)(unsafe.Add(a, uint32(r)+184)) = ce
	bb = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = bb
	*(*int32)(unsafe.Add(a, uint32(r)+188)) = bb
	nC = *(*int32)(unsafe.Add(a, uint32(bb)+112))
	*(*int32)(unsafe.Add(a, uint32(r)+176)) = nC + 7456
	*(*uint8)(unsafe.Add(a, uint32(r)+144)) = uint8(ce)
	*(*uint8)(unsafe.Add(a, uint32(r)+92)) = uint8(ce)
	*(*int64)(unsafe.Add(a, uint32(r)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(r)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(r)+164)) = uint8(ce)
	*(*uint8)(unsafe.Add(a, uint32(r)+172)) = uint8(ce)
	*(*int32)(unsafe.Add(a, uint32(r)+168)) = bb + 184
	*(*int32)(unsafe.Add(a, uint32(r)+88)) = r + 88
	nD = *(*int32)(unsafe.Add(a, uint32(bb)+88))
	if nD != 0 {
		goto hQ
	}
hR:
	gf = 1
aH:
	tT = *(*int32)(unsafe.Add(a, uint32(bb+gf<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(r)+180)) = tT
	nG = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+84)) = uint8(nG)
	*(*int32)(unsafe.Add(a, uint32(r)+72)) = nG
	*(*int32)(unsafe.Add(a, uint32(r)+68)) = ge
	*(*int32)(unsafe.Add(a, uint32(r)+64)) = gd
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+12)))
	tV = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	*(*int32)(unsafe.Add(a, uint32(r))) = nA
	if tU != 0 {
		goto hS
	}
	nH = 8637602
hT:
	*(*int32)(unsafe.Add(a, uint32(r)+60)) = nH
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = r + 202
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = r + 213
	tW = m.G0
	nI = 16
	d2 = tW - nI
	m.G0 = d2
	*(*int32)(unsafe.Add(a, uint32(d2)+12)) = r
	m.StepsLeft = b - 1
	Fn6544(m, r+88, r+60, 0, 87, d2+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = d2 + nI
	nJ = *(*int32)(unsafe.Add(a, uint32(r)+72))
	if nJ != 0 {
		goto hU
	}
hV:
	nK = *(*int32)(unsafe.Add(a, uint32(r)+192))
	if nK != 0 {
		goto hW
	}
hX:
	m.StepsLeft = b - 1
	Fn3107(m, r+88)
	a = m.M
	b = m.StepsLeft
	goto bF
hQ:
	nE = 2
	nF = *(*int32)(unsafe.Add(a, uint32(nC)+568))
	if nF == 0 {
		gf = nE
		goto aH
	}
	tS = *(*int32)(unsafe.Add(a, uint32(nD)+296))
	if tS != nF {
		gf = nE
		goto aH
	}
	goto hR
hS:
	nH = tV
	goto hT
hU:
	m.StepsLeft = b - 1
	Fn1062(m, nJ)
	a = m.M
	b = m.StepsLeft
	goto hV
hW:
	tX = *(*int32)(unsafe.Add(a, uint32(r)+196))
	m.StepsLeft = b - 1
	Fn3111(m, r+88, nK, tX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = 0
	goto hX
hm:
	gg = b5 - 55
	goto ay
hn:
	gh = b6 - 55
	goto az
ho:
	gi = b7 - 55
	goto aA
hp:
	gj = b8 - 55
	goto aB
aI:
	t9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t9 + 1
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if uint32(cf) <= uint32(d3) {
		d5 = d3
		goto aJ
	}
	d4 = d3
hY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if base.B2i32(gk == 34)|base.B2i32(gk == 92)|base.B2i32(uint32(gk) < 32) != 0 {
		d5 = d4
		goto aJ
	}
	gl = d4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = gl
	if gl != cf {
		d4 = gl
		goto hY
	}
	d5 = cf
aJ:
	if uint32(d5) < uint32(cf) {
		bY = d5
		mh = cf
		aT = d3
		goto bq
	}
	goto o
aw:
	nN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if nN == t5 {
		goto hZ
	}
	nO = nN
h0:
	t8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint16)(unsafe.Add(a, uint32(t8+nO<<1))) = uint16(L)
	goto aI
hl:
	nL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t0 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if nL == t0 {
		goto h1
	}
	nM = nL
h2:
	t3 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*uint8)(unsafe.Add(a, uint32(nM+t3))) = uint8(L)
	goto aI
h1:
	m.StepsLeft = b - 1
	t1 = Fn1105(m, mg, 1)
	a = m.M
	b = m.StepsLeft
	if t1 != 0 {
		t2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
		nM = t2
		goto h2
	}
	y = 11
	goto b
hZ:
	m.StepsLeft = b - 1
	t6 = Fn1106(m, mg, 1)
	a = m.M
	b = m.StepsLeft
	if t6 != 0 {
		t7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
		nO = t7
		goto h0
	}
	y = 11
	goto b
gx:
	d6 = nQ
	aL = nR
	nS = gm
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ub = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	switch ub - 10 {
	case 0:
		goto h4
	default:
	case 3:
		goto h5
	}
	cg = d6
	d8 = aL
	ch = nS + 1
W:
	nX = d8 + 1
	if uint32(nX) < uint32(gn) {
		d6 = cg
		aL = nX
		nS = ch
		goto h3
	}
	gp = cg
	gq = ch
	goto gy
h4:
	nW = 1
	cg = d6 + nW
	d8 = aL
	ch = nW
	goto W
h5:
	d7 = 1
	nT = d6 + d7
	nU = aL + d7
	if uint32(gn) <= uint32(nU) {
		cg = nT
		d8 = aL
		ch = d7
		goto W
	}
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+1)))
	if uc == 10 {
		goto h6
	}
	nV = aL
h7:
	cg = nT
	d8 = nV
	ch = d7
	goto W
h6:
	nV = nU
	goto h7
gz:
	*(*int32)(unsafe.Add(a, uint32(s)+196)) = 1
	ci = 0
	*(*int32)(unsafe.Add(a, uint32(s)+184)) = ci
	bc = *(*int32)(unsafe.Add(a, uint32(aK)))
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = bc
	*(*int32)(unsafe.Add(a, uint32(s)+188)) = bc
	n0 = *(*int32)(unsafe.Add(a, uint32(bc)+112))
	*(*int32)(unsafe.Add(a, uint32(s)+176)) = n0 + 7456
	*(*uint8)(unsafe.Add(a, uint32(s)+144)) = uint8(ci)
	*(*uint8)(unsafe.Add(a, uint32(s)+92)) = uint8(ci)
	*(*int64)(unsafe.Add(a, uint32(s)+156)) = 0
	*(*int64)(unsafe.Add(a, uint32(s)+148)) = 52
	*(*uint8)(unsafe.Add(a, uint32(s)+164)) = uint8(ci)
	*(*uint8)(unsafe.Add(a, uint32(s)+172)) = uint8(ci)
	*(*int32)(unsafe.Add(a, uint32(s)+168)) = bc + 184
	*(*int32)(unsafe.Add(a, uint32(s)+88)) = s + 88
	n1 = *(*int32)(unsafe.Add(a, uint32(bc)+88))
	if n1 != 0 {
		goto h8
	}
h9:
	gr = 1
aK:
	ug = *(*int32)(unsafe.Add(a, uint32(bc+gr<<2)+92))
	*(*int32)(unsafe.Add(a, uint32(s)+180)) = ug
	n4 = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+84)) = uint8(n4)
	*(*int32)(unsafe.Add(a, uint32(s)+72)) = n4
	*(*int32)(unsafe.Add(a, uint32(s)+68)) = gq
	*(*int32)(unsafe.Add(a, uint32(s)+64)) = gp
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+12)))
	ui = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	*(*int32)(unsafe.Add(a, uint32(s))) = nY
	if uh != 0 {
		goto ia
	}
	n5 = 8637602
ib:
	*(*int32)(unsafe.Add(a, uint32(s)+60)) = n5
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = s + 202
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = s + 213
	uj = m.G0
	n6 = 16
	d9 = uj - n6
	m.G0 = d9
	*(*int32)(unsafe.Add(a, uint32(d9)+12)) = s
	m.StepsLeft = b - 1
	Fn6544(m, s+88, s+60, 0, 87, d9+12)
	a = m.M
	b = m.StepsLeft
	m.G0 = d9 + n6
	n7 = *(*int32)(unsafe.Add(a, uint32(s)+72))
	if n7 != 0 {
		goto ic
	}
id:
	n8 = *(*int32)(unsafe.Add(a, uint32(s)+192))
	if n8 != 0 {
		goto ie
	}
ig:
	m.StepsLeft = b - 1
	Fn3107(m, s+88)
	a = m.M
	b = m.StepsLeft
	goto gA
h8:
	n2 = 2
	n3 = *(*int32)(unsafe.Add(a, uint32(n0)+568))
	if n3 == 0 {
		gr = n2
		goto aK
	}
	uf = *(*int32)(unsafe.Add(a, uint32(n1)+296))
	if uf != n3 {
		gr = n2
		goto aK
	}
	goto h9
ia:
	n5 = ui
	goto ib
ic:
	m.StepsLeft = b - 1
	Fn1062(m, n7)
	a = m.M
	b = m.StepsLeft
	goto id
ie:
	uk = *(*int32)(unsafe.Add(a, uint32(s)+196))
	m.StepsLeft = b - 1
	Fn3111(m, s+88, n8, uk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = 0
	goto ig
aL:
	m.StepsLeft = b - 1
	Fn1062(m, ob)
	a = m.M
	b = m.StepsLeft
	t = y
	goto a
bH:
	oa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if oa == fR {
		t = y
		goto a
	}
	ob = oa
	goto aL
bG:
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if n9 != fR {
		ob = n9
		goto aL
	}
	t = y
	goto a
}
func Fn9307(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gg, oL, c, oM, gh, aH, bE, cI, oN, oO, oP, oQ, oR, oS, cJ, cK int32
	var gi, gj, gk, bF, gl, gm, ad, gn, oT, oU, gp, gq, gr, gs, oV, oW int32
	var gt, aI, cL, oX, oY, cM, cN, oZ, cO, gu, ae, gv, gw, gx, v, gy int32
	var o0, o1, gz, gA, gB, gC, o2, o3, gD, cP, cQ, o4, bG, o5, cR, cS int32
	var o6, cT, gE, af, gF, gG, gH, w, gI, o7, o8, gJ, gK, gL, gM, o9 int32
	var pa, gN, cU, cV, pb, bH, pc, cW, cX, pd, cY, gO, ag, gP, gQ, gR int32
	var x, gS, pe, pf, gT, gU, gV, gW, pg, ph, gX, cZ, c0, pi, bI, pj int32
	var c1, c2, pk, c3, gY, ah, gZ, g0, g1, y, g2, pl, pm, g3, g4, g5 int32
	var g6, pn, po, g7, c4, c5, pp, bJ, pq, c6, c7, pr, c8, g8, ai, g9 int32
	var ha, hb, z, hc, ps, pt, hd, he, hf, hg, pu, pv, hh, c9, da, pw int32
	var bK, px, db, dc, py, dd, hi, aj, hj, hk, hl, A, hm, pz, pA, hn int32
	var ho, hp, hq, pB, pC, hr, de, df, pD, bL, pE, dg, dh, pF, di, hs int32
	var ak, ht, hu, hv, B, hw, pG, pH, hx, hy, hz, hA, pI, pJ, hB, dj int32
	var dk, pK, bM, pL, dl, dm, pM, dn, hC, al, hD, hE, hF, C, hG, pN int32
	var pO, hH, hI, hJ, hK, pP, pQ, hL, do, dp, pR, dq, pS, dr, ds, pT int32
	var dt, hM, am, hN, hO, hP, D, hQ, pU, pV, hR, hS, hT, pW, pX, du int32
	var pY, pZ, p0, hU, p1, hV, p2, hW, h, bN, p3, hX, hY, dv, hZ, h0 int32
	var dw, h1, h2, h3, dx, h4, ax, aJ, bO, h5, h6, h7, dy, h8, h9, dz int32
	var bP, ia, dA, bQ, bR, dB, ib, ic, id, ie, p4, p5, ig, ih, a9, ba int32
	var l, n, p6, dC, ab, p7, p8, ii, dD, t, bb, aK, p9, bc, dE, ij int32
	var dF, ik, qa, qb, qc, qd, qe, qf, qg, qh, qi, qj, bd, dG, il, dH int32
	var im, qk, ql, qm, dI, ac, dJ, u, be, aL, qn, bf, dK, in, dL, io int32
	var qo, qp, qq, qr, qs, qt, qu, qv, qw, qx, bg, dM, ip, dN, iq, dO int32
	var ir, dP, dQ, dR, bS, is, dS, dT, dU, it, j, bh, aM, dV, E, qy int32
	var dW, bi, iu, qz, iv, qA, qB, dX, qC, qD, qE, dY, qF, iw, ix, qG int32
	var qH, qI, qJ, iy, qK, qL, f, qM, an, iz, qN, aN, dZ, bT, aO, d0 int32
	var d1, d2, qO, qP, iA, iB, d3, d4, d5, qQ, qR, iC, iD, d6, d7, iE int32
	var qS, qT, qU, qV, qW, bU, d8, F, qX, iF, iG, qY, G, d9, bj, iH int32
	var qZ, iI, q0, q1, ea, q2, q3, q4, eb, q5, iJ, iK, q6, q7, q8, q9 int32
	var iL, ra, rb, g, rc, ao, iM, rd, aP, ec, bV, aQ, ed, ee, ef, re int32
	var rf, iN, iO, eg, eh, ei, rg, rh, iP, iQ, ej, ek, iR, ri, rj, rk int32
	var rl, rm, bk, aR, el, H, rn, em, bl, iS, ro, iT, rp, rq, en, rr int32
	var rs, rt, ru, rv, iU, iV, rw, rx, ry, rz, iW, rA, rB, eo, rC, o int32
	var rD, iX, rE, rF, rG, iY, iZ, bW, rH, i0, ep, i1, bX, i2, rI, rJ int32
	var i3, rK, i4, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, i5, rV, rW int32
	var rX, rY, rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, sa, sb, sc int32
	var sd, se, p, sf, i6, sg, sh, si, i7, i8, bY, sj, i9, eq, ja, bZ int32
	var jb, sk, sl, sm, sn, jc, so, sp, sq, sr, ss, jd, st, je, bm, su int32
	var jf, aS, jg, jh, ji, er, jj, b0, sv, sw, jk, jl, jm, jn, es, b1 int32
	var jo, r, sx, jp, et, sy, jq, b2, jr, js, jt, eu, ju, b3, sz, sA int32
	var jv, jw, jx, jy, k, ev, jz, sB, ew, ex, sC, ey, ay, jA, bn, jB int32
	var aT, ap, jC, sD, jD, ez, sE, jE, b4, eA, jF, bo, eB, jG, b5, jH int32
	var jI, jJ, jK, sF, jL, eC, jM, b6, eD, jN, sG, sH, jO, jP, jQ, jR int32
	var aU, jS, sI, eE, eF, sJ, eG, az, jT, bp, jU, aV, aq, jV, sK, jW int32
	var eH, sL, jX, b7, eI, jY, bq, eJ, jZ, b8, j0, j1, j2, j3, sM, j4 int32
	var eK, j5, b9, eL, j6, sN, sO, j7, j8, j9, ka, aW, kb, sP, eM, eN int32
	var sQ, eO, aA, kc, br, kd, aX, ar, ke, sR, kf, eP, sS, kg, ca, eQ int32
	var kh, bs, eR, ki, cb, kj, kk, kl, km, sT, kn, eS, ko, cc, eT, kp int32
	var sU, sV, kq, kr, ks, kt, aY, ku, sW, eU, eV, sX, eW, aB, kv, bt int32
	var kw, aZ, as, kx, sY, ky, eX, sZ, kz, cd, eY, kA, bu, eZ, kB, ce int32
	var kC, kD, kE, kF, s0, kG, e0, kH, cf, e1, kI, s1, s2, kJ, kK, kL int32
	var kM, a0, kN, s3, e2, e3, s4, e4, aC, kO, bv, kP, a1, at, kQ, s5 int32
	var kR, e5, s6, kS, cg, e6, kT, bw, e7, kU, ch, kV, kW, kX, kY, s7 int32
	var kZ, e8, k0, ci, e9, k1, s8, s9, k2, k3, k4, k5, a2, k6, ta, fa int32
	var fb, tb, fc, aD, k7, bx, k8, a3, au, k9, tc, la, fd, td, lb, cj int32
	var fe, lc, by, ff, ld, ck, le, lf, lg, lh, te, li, fg, lj, cl, fh int32
	var lk, tf, tg, ll, lm, ln, lo, a4, lp, th, fi, fj, ti, fk, aE, lq int32
	var bz, lr, a5, av, ls, tj, lt, fl, tk, lu, cm, fm, lv, bA, fn, lw int32
	var cn, lx, ly, lz, lA, tl, lB, fo, lC, co, fp, lD, tm, tn, lE, lF int32
	var lG, lH, a6, lI, to, fq, fr, tp, fs, aF, lJ, bB, lK, a7, aw, lL int32
	var tq, lM, ft, tr, lN, cp, fu, lO, bC, fv, lP, cq, lQ, lR, lS, lT int32
	var ts, lU, fw, lV, cr, fx, lW, tt, tu, lX, lY, lZ, l5, a8, l6, tv int32
	var fy, fz, tw, fA, aG, l7, bD, l8, l9, i, fB, ma, tx, ty, cs, s int32
	var tz, tA, q, tB, mb, tC, tD, tE, mc, md, ct, tF, me, fC, mf, cu int32
	var mg, tG, tH, tI, tJ, tK, d, fD, tL, I, fE, tM, fF, tN, fG, mh int32
	var fH, fI, mi, tO, mj, mk, ml, mm, mn, mo, mp, J, K, mq, tP, mr int32
	var tQ, ms, tR, mt, tS, cv, tT, tU, tV, tW, mu, mv, mw, tX, tY, tZ int32
	var mx, t0, my, t1, mz, t2, mA, t3, t4, t5, mB, t6, mC, t7, mD, t8 int32
	var fJ, t9, L, fK, ua, fL, ub, fM, mE, fN, fO, mF, uc, mG, mH, mI int32
	var mJ, mK, mL, mM, N, O, mN, ud, mO, ue, mP, uf, mQ, ug, cw, uh int32
	var ui, uj, uk, mR, mS, mT, ul, um, un, mU, uo, mV, up, mW, uq, mX int32
	var ur, us, ut, mY, uu, mZ, uv, m0, uw, fP, ux, P, fQ, uy, fR, uz int32
	var fS, m1, fT, fU, m2, uA, m3, m4, m5, m6, m7, m8, m9, Q, R, na int32
	var uB, nb, uC, nc, uD, nd, uE, cx, uF, uG, uH, uI, ne, nf, ng, uJ int32
	var uK, uL, nh, uM, ni, uN, nj, uO, nk, uP, uQ, uR, nl, uS, nm, uT int32
	var nn, uU, e, fV, uV, S, fW, uW, fX, uX, fY, no, fZ, f0, np, uY int32
	var nq, nr, ns, nt, nu, nv, nw, T, U, nx, uZ, ny, u0, nz, u1, nA int32
	var u2, cy, u3, u4, u5, u6, nB, nC, nD, u7, u8, u9, nE, va, nF, vb int32
	var nG, vc, nH, vd, ve, vf, nI, vg, nJ, vh, nK, vi, f1, vj, V, f2 int32
	var vk, f3, vl, f4, nL, f5, f6, nM, vm, nN, nO, nP, nQ, nR, nS, nT int32
	var W, X, nU, vn, nV, vo, nW, vp, nX, vq, cz, vr, vs, vt, vu, nY int32
	var nZ, n0, vv, vw, vx, n1, vy, n2, vz, n3, vA, n4, vB, vC, vD, n5 int32
	var vE, n6, vF, n7, vG, f7, vH, Y, f8, vI, f9, vJ, ga, n8, gb, gc int32
	var n9, vK, oa, ob, oc, od, oe, of, og, Z, aa, oh, vL, oi, vM, oj int32
	var vN, ok, vO, cA, vP, vQ, vR, vS, ol, om, on, vT, vU, vV, oo, vW int32
	var op, vX, oq, vY, or, vZ, v0, v1, os, v2, ot, v3, ou, ov, cB, v4 int32
	var ow, gd, ox, cC, oy, oz, v5, v6, v7, oA, oB, cD, v8, oC, ge, oD int32
	var cE, oE, oF, v9, wa, oG, cF, wb, oH, gf, oI, cG, oJ, oK, wc, wd int32
	var we, wf int32
	var wg, wh, wi, wj, wk, wl, wm, wn, wo, wp, cH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = oX, o4, pb, pi, pp, pw, pD, pK, pR, pY, qC, q2, rr, ru, sp, ss
	_, _, _, _, _, _ = t3, ur, uP, vd, vB, vZ
	gg = 0
	oL = m.G0
	c = oL - 128
	m.G0 = c
	oM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if gg < oM {
		goto K
	}
	m.StepsLeft = b - 1
	Fn9308(m, l0)
	a = m.M
	b = m.StepsLeft
	if l4 == 0 {
		goto ba
	}
	aH = l4
	bE = gg
bb:
	cI = 25871492
	oN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < oN {
		h = cI
		goto L
	}
	oO = *(*int32)(unsafe.Add(a, uint32(aH)+68))
	if oO != 10 {
		h = cI
		goto L
	}
	oP = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+72)))
	if oP != 0 {
		h = cI
		goto L
	}
	oQ = *(*int32)(unsafe.Add(a, uint32(aH)))
	oR = *(*int32)(unsafe.Add(a, uint32(oQ)+12))
	m.StepsLeft = b - 1
	m.T0[oR].(func(*base.Module, int32, int32))(m, c - -64, aH)
	a = m.M
	b = m.StepsLeft
	oS = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cJ = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if cJ < 0 {
		goto bc
	}
	cK = cJ >> 5
bd:
	if cK == 0 {
		goto be
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+80))
	gj = cJ & 2
	if gj != 0 {
		goto bf
	}
	gk = gi
bg:
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(gk))))
	if base.B2i32(cK == 1)|base.B2i32(bF&64512 != 55296) != 0 {
		ad = bF
		goto M
	}
	if gj != 0 {
		goto bh
	}
	gl = gi + 2
bi:
	gm = int32(*(*uint16)(unsafe.Add(a, uint32(gl))))
	if gm&64512 != 56320 {
		ad = bF
		goto M
	}
	ad = bF<<10 + gm - 56613888
M:
	gn = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+264)))
	if gn&1 != 0 {
		goto bj
	}
	oU = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	gp = base.I32_extend16_s(gn)
	if gp < 0 {
		goto bk
	}
	gq = gp >> 5
bl:
	gr = gq
bm:
	if uint32(ad) <= 65535 {
		goto bn
	}
	if 1114111 < uint32(ad) {
		goto bo
	}
	oV = ad&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(oV)
	oW = int32(uint32(ad)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(oW)
	gt = 2
	aI = gt
	cL = gt
ax:
	m.StepsLeft = b - 1
	oX = Fn8759(m, l0+260, 0, gr, c+24, 0, cL)
	a = m.M
	b = m.StepsLeft
	oY = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cM = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if cM < 0 {
		goto bp
	}
	cN = cM >> 5
bq:
	if uint32(cN) <= uint32(aI) {
		v = 65535
		goto g
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if cM&2 != 0 {
		goto br
	}
	cO = oZ
bs:
	gu = cO + aI<<1
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(gu))))
	if ae&63488 != 55296 {
		v = ae
		goto g
	}
	if ae&1024 == 0 {
		goto bt
	}
	gx = int32(*(*uint16)(unsafe.Add(a, uint32(gu-2))))
	if gx&64512 != 55296 {
		v = ae
		goto g
	}
	v = ae + gx<<10 - 56613888
g:
	gy = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1160)))
	if gy&1 != 0 {
		goto bu
	}
	o1 = *(*int32)(unsafe.Add(a, uint32(l0)+1164))
	gz = base.I32_extend16_s(gy)
	if gz < 0 {
		goto bv
	}
	gA = gz >> 5
bw:
	gB = gA
bx:
	if uint32(v) <= 65535 {
		goto by
	}
	if 1114111 < uint32(v) {
		goto bz
	}
	o2 = v&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(o2)
	o3 = int32(uint32(v)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(o3)
	gD = 2
	cP = gD
	cQ = gD
ay:
	m.StepsLeft = b - 1
	o4 = Fn8759(m, l0+1156, 0, gB, c+24, 0, cQ)
	a = m.M
	b = m.StepsLeft
	bG = cP + aI
	o5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cR = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if cR < 0 {
		goto bA
	}
	cS = cR >> 5
bB:
	if uint32(cS) <= uint32(bG) {
		w = 65535
		goto h
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if cR&2 != 0 {
		goto bC
	}
	cT = o6
bD:
	gE = cT + bG<<1
	af = int32(*(*uint16)(unsafe.Add(a, uint32(gE))))
	if af&63488 != 55296 {
		w = af
		goto h
	}
	if af&1024 == 0 {
		goto bE
	}
	gH = int32(*(*uint16)(unsafe.Add(a, uint32(gE-2))))
	if gH&64512 != 55296 {
		w = af
		goto h
	}
	w = af + gH<<10 - 56613888
h:
	gI = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1224)))
	if gI&1 != 0 {
		goto bF
	}
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+1228))
	gJ = base.I32_extend16_s(gI)
	if gJ < 0 {
		goto bG
	}
	gK = gJ >> 5
bH:
	gL = gK
bI:
	if uint32(w) <= 65535 {
		goto bJ
	}
	if 1114111 < uint32(w) {
		goto bK
	}
	o9 = w&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(o9)
	pa = int32(uint32(w)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(pa)
	gN = 2
	cU = gN
	cV = gN
az:
	m.StepsLeft = b - 1
	pb = Fn8759(m, l0+1220, 0, gL, c+24, 0, cV)
	a = m.M
	b = m.StepsLeft
	bH = cU + bG
	pc = *(*int32)(unsafe.Add(a, uint32(c)+72))
	cW = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if cW < 0 {
		goto bL
	}
	cX = cW >> 5
bM:
	if uint32(cX) <= uint32(bH) {
		x = 65535
		goto i
	}
	pd = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if cW&2 != 0 {
		goto bN
	}
	cY = pd
bO:
	gO = cY + bH<<1
	ag = int32(*(*uint16)(unsafe.Add(a, uint32(gO))))
	if ag&63488 != 55296 {
		x = ag
		goto i
	}
	if ag&1024 == 0 {
		goto bP
	}
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(gO-2))))
	if gR&64512 != 55296 {
		x = ag
		goto i
	}
	x = ag + gR<<10 - 56613888
i:
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1288)))
	if gS&1 != 0 {
		goto bQ
	}
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+1292))
	gT = base.I32_extend16_s(gS)
	if gT < 0 {
		goto bR
	}
	gU = gT >> 5
bS:
	gV = gU
bT:
	if uint32(x) <= 65535 {
		goto bU
	}
	if 1114111 < uint32(x) {
		goto bV
	}
	pg = x&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(pg)
	ph = int32(uint32(x)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(ph)
	gX = 2
	cZ = gX
	c0 = gX
aA:
	m.StepsLeft = b - 1
	pi = Fn8759(m, l0+1284, 0, gV, c+24, 0, c0)
	a = m.M
	b = m.StepsLeft
	bI = cZ + bH
	pj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	c1 = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if c1 < 0 {
		goto bW
	}
	c2 = c1 >> 5
bX:
	if uint32(c2) <= uint32(bI) {
		y = 65535
		goto j
	}
	pk = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if c1&2 != 0 {
		goto bY
	}
	c3 = pk
bZ:
	gY = c3 + bI<<1
	ah = int32(*(*uint16)(unsafe.Add(a, uint32(gY))))
	if ah&63488 != 55296 {
		y = ah
		goto j
	}
	if ah&1024 == 0 {
		goto b0
	}
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(gY-2))))
	if g1&64512 != 55296 {
		y = ah
		goto j
	}
	y = ah + g1<<10 - 56613888
j:
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1352)))
	if g2&1 != 0 {
		goto b1
	}
	pm = *(*int32)(unsafe.Add(a, uint32(l0)+1356))
	g3 = base.I32_extend16_s(g2)
	if g3 < 0 {
		goto b2
	}
	g4 = g3 >> 5
b3:
	g5 = g4
b4:
	if uint32(y) <= 65535 {
		goto b5
	}
	if 1114111 < uint32(y) {
		goto b6
	}
	pn = y&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(pn)
	po = int32(uint32(y)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(po)
	g7 = 2
	c4 = g7
	c5 = g7
aB:
	m.StepsLeft = b - 1
	pp = Fn8759(m, l0+1348, 0, g5, c+24, 0, c5)
	a = m.M
	b = m.StepsLeft
	bJ = c4 + bI
	pq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	c6 = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if c6 < 0 {
		goto b7
	}
	c7 = c6 >> 5
b8:
	if uint32(c7) <= uint32(bJ) {
		z = 65535
		goto k
	}
	pr = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if c6&2 != 0 {
		goto b9
	}
	c8 = pr
ca:
	g8 = c8 + bJ<<1
	ai = int32(*(*uint16)(unsafe.Add(a, uint32(g8))))
	if ai&63488 != 55296 {
		z = ai
		goto k
	}
	if ai&1024 == 0 {
		goto cb
	}
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(g8-2))))
	if hb&64512 != 55296 {
		z = ai
		goto k
	}
	z = ai + hb<<10 - 56613888
k:
	hc = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1416)))
	if hc&1 != 0 {
		goto cc
	}
	pt = *(*int32)(unsafe.Add(a, uint32(l0)+1420))
	hd = base.I32_extend16_s(hc)
	if hd < 0 {
		goto cd
	}
	he = hd >> 5
ce:
	hf = he
cf:
	if uint32(z) <= 65535 {
		goto cg
	}
	if 1114111 < uint32(z) {
		goto ch
	}
	pu = z&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(pu)
	pv = int32(uint32(z)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(pv)
	hh = 2
	c9 = hh
	da = hh
aC:
	m.StepsLeft = b - 1
	pw = Fn8759(m, l0+1412, 0, hf, c+24, 0, da)
	a = m.M
	b = m.StepsLeft
	bK = c9 + bJ
	px = *(*int32)(unsafe.Add(a, uint32(c)+72))
	db = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if db < 0 {
		goto ci
	}
	dc = db >> 5
cj:
	if uint32(dc) <= uint32(bK) {
		A = 65535
		goto l
	}
	py = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if db&2 != 0 {
		goto ck
	}
	dd = py
cl:
	hi = dd + bK<<1
	aj = int32(*(*uint16)(unsafe.Add(a, uint32(hi))))
	if aj&63488 != 55296 {
		A = aj
		goto l
	}
	if aj&1024 == 0 {
		goto cm
	}
	hl = int32(*(*uint16)(unsafe.Add(a, uint32(hi-2))))
	if hl&64512 != 55296 {
		A = aj
		goto l
	}
	A = aj + hl<<10 - 56613888
l:
	hm = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1480)))
	if hm&1 != 0 {
		goto cn
	}
	pA = *(*int32)(unsafe.Add(a, uint32(l0)+1484))
	hn = base.I32_extend16_s(hm)
	if hn < 0 {
		goto co
	}
	ho = hn >> 5
cp:
	hp = ho
cq:
	if uint32(A) <= 65535 {
		goto cr
	}
	if 1114111 < uint32(A) {
		goto cs
	}
	pB = A&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(pB)
	pC = int32(uint32(A)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(pC)
	hr = 2
	de = hr
	df = hr
aD:
	m.StepsLeft = b - 1
	pD = Fn8759(m, l0+1476, 0, hp, c+24, 0, df)
	a = m.M
	b = m.StepsLeft
	bL = de + bK
	pE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dg = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if dg < 0 {
		goto ct
	}
	dh = dg >> 5
cu:
	if uint32(dh) <= uint32(bL) {
		B = 65535
		goto m
	}
	pF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if dg&2 != 0 {
		goto cv
	}
	di = pF
cw:
	hs = di + bL<<1
	ak = int32(*(*uint16)(unsafe.Add(a, uint32(hs))))
	if ak&63488 != 55296 {
		B = ak
		goto m
	}
	if ak&1024 == 0 {
		goto cx
	}
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(hs-2))))
	if hv&64512 != 55296 {
		B = ak
		goto m
	}
	B = ak + hv<<10 - 56613888
m:
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1544)))
	if hw&1 != 0 {
		goto cy
	}
	pH = *(*int32)(unsafe.Add(a, uint32(l0)+1548))
	hx = base.I32_extend16_s(hw)
	if hx < 0 {
		goto cz
	}
	hy = hx >> 5
cA:
	hz = hy
cB:
	if uint32(B) <= 65535 {
		goto cC
	}
	if 1114111 < uint32(B) {
		goto cD
	}
	pI = B&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(pI)
	pJ = int32(uint32(B)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(pJ)
	hB = 2
	dj = hB
	dk = hB
aE:
	m.StepsLeft = b - 1
	pK = Fn8759(m, l0+1540, 0, hz, c+24, 0, dk)
	a = m.M
	b = m.StepsLeft
	bM = dj + bL
	pL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dl = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if dl < 0 {
		goto cE
	}
	dm = dl >> 5
cF:
	if uint32(dm) <= uint32(bM) {
		C = 65535
		goto n
	}
	pM = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if dl&2 != 0 {
		goto cG
	}
	dn = pM
cH:
	hC = dn + bM<<1
	al = int32(*(*uint16)(unsafe.Add(a, uint32(hC))))
	if al&63488 != 55296 {
		C = al
		goto n
	}
	if al&1024 == 0 {
		goto cI
	}
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(hC-2))))
	if hF&64512 != 55296 {
		C = al
		goto n
	}
	C = al + hF<<10 - 56613888
n:
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1608)))
	if hG&1 != 0 {
		goto cJ
	}
	pO = *(*int32)(unsafe.Add(a, uint32(l0)+1612))
	hH = base.I32_extend16_s(hG)
	if hH < 0 {
		goto cK
	}
	hI = hH >> 5
cL:
	hJ = hI
cM:
	if uint32(C) <= 65535 {
		goto cN
	}
	if 1114111 < uint32(C) {
		goto cO
	}
	pP = C&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(pP)
	pQ = int32(uint32(C)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(pQ)
	hL = 2
	do = hL
	dp = hL
aF:
	m.StepsLeft = b - 1
	pR = Fn8759(m, l0+1604, 0, hJ, c+24, 0, dp)
	a = m.M
	b = m.StepsLeft
	dq = do + bM
	pS = *(*int32)(unsafe.Add(a, uint32(c)+72))
	dr = int32(*(*int16)(unsafe.Add(a, uint32(c)+68)))
	if dr < 0 {
		goto cP
	}
	ds = dr >> 5
cQ:
	if uint32(ds) <= uint32(dq) {
		D = 65535
		goto o
	}
	pT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if dr&2 != 0 {
		goto cR
	}
	dt = pT
cS:
	hM = dt + dq<<1
	am = int32(*(*uint16)(unsafe.Add(a, uint32(hM))))
	if am&63488 != 55296 {
		D = am
		goto o
	}
	if am&1024 == 0 {
		goto cT
	}
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(hM-2))))
	if hP&64512 != 55296 {
		D = am
		goto o
	}
	D = am + hP<<10 - 56613888
o:
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1672)))
	if hQ&1 != 0 {
		goto cU
	}
	pV = *(*int32)(unsafe.Add(a, uint32(l0)+1676))
	hR = base.I32_extend16_s(hQ)
	if hR < 0 {
		goto cV
	}
	hS = hR >> 5
cW:
	hT = hS
cX:
	if uint32(D) <= 65535 {
		goto cY
	}
	if 1114111 < uint32(D) {
		du = 0
		goto aG
	}
	pW = D&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(c)+26)) = uint16(pW)
	pX = int32(uint32(D)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(pX)
	du = 2
aG:
	m.StepsLeft = b - 1
	pY = Fn8759(m, l0+1668, 0, hT, c+24, 0, du)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25837860
	pZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+68)))
	if pZ&4 == 0 {
		goto N
	}
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	hU = p0 - 4
	p1 = *(*int32)(unsafe.Add(a, uint32(hU)))
	hV = p1 - 1
	*(*int32)(unsafe.Add(a, uint32(hU))) = hV
	if hV != 0 {
		goto N
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	hW = p2 - 4
	if hW == 25542640 {
		goto N
	}
	m.StepsLeft = b - 1
	Fn1062(m, hW)
	a = m.M
	b = m.StepsLeft
N:
	h = aH + 73
L:
	bN = l0 + 2426
	if (h^bN)&3 != 0 {
		goto cZ
	}
	if h&3 == 0 {
		ax = h
		aJ = bN
		goto y
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	*(*uint8)(unsafe.Add(a, uint32(bN))) = uint8(hX)
	if hX == 0 {
		goto p
	}
	hY = l0 + 2427
	dv = h + 1
	if dv&3 == 0 {
		goto c0
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	*(*uint8)(unsafe.Add(a, uint32(hY))) = uint8(hZ)
	if hZ == 0 {
		goto p
	}
	h0 = l0 + 2428
	dw = h + 2
	if dw&3 == 0 {
		goto c1
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	*(*uint8)(unsafe.Add(a, uint32(h0))) = uint8(h1)
	if h1 == 0 {
		goto p
	}
	h2 = 3
	h3 = l0 + 2429
	dx = h + h2
	if dx&h2 == 0 {
		goto c2
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(dx))))
	*(*uint8)(unsafe.Add(a, uint32(h3))) = uint8(h4)
	if h4 == 0 {
		goto p
	}
	ax = h + 4
	aJ = l0 + 2430
y:
	bO = *(*int32)(unsafe.Add(a, uint32(ax)))
	h5 = -2139062144
	if (16843008-bO|bO)&h5 != h5 {
		dA = ax
		bQ = bO
		bR = aJ
		goto aH
	}
	h6 = ax
	h7 = bO
	dy = aJ
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(dy))) = h7
	h8 = 4
	h9 = dy + h8
	dz = h6 + h8
	bP = *(*int32)(unsafe.Add(a, uint32(dz)))
	ia = -2139062144
	if (16843008-bP|bP)&ia == ia {
		h6 = dz
		h7 = bP
		dy = h9
		goto c3
	}
	dA = dz
	bQ = bP
	bR = h9
aH:
	*(*uint8)(unsafe.Add(a, uint32(bR))) = uint8(bQ)
	if bQ&255 == 0 {
		goto p
	}
	dB = dA + 1
	ib = bR
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ic = 1
	id = ib + ic
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(dB))))
	*(*uint8)(unsafe.Add(a, uint32(id))) = uint8(ie)
	if ie != 0 {
		dB = dB + ic
		ib = id
		goto c4
	}
p:
	p4 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch p4 {
	case 0:
		a9 = 8637602
		goto O
	case 1:
		goto c5
	case 2:
		goto c6
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.G0 = c + 128
	m.StepsLeft = b
	return
ba:
	m.StepsLeft = b - 1
	gh = Fn9915(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	aH = gh
	bE = gh
	goto bb
bc:
	cK = oS
	goto bd
be:
	ad = 65535
	goto M
bf:
	gk = c + 70
	goto bg
bh:
	gl = c + 72
	goto bi
bj:
	oT = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+264)) = uint16(oT)
	gr = 0
	goto bm
bk:
	gq = oU
	goto bl
bn:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(ad)
	gs = 1
	aI = gs
	cL = gs
	goto ax
bo:
	aI = 2
	cL = 0
	goto ax
bp:
	cN = oY
	goto bq
br:
	cO = c + 70
	goto bs
bt:
	gv = aI + 1
	if cN == gv {
		v = ae
		goto g
	}
	gw = int32(*(*uint16)(unsafe.Add(a, uint32(cO+gv<<1))))
	if gw&64512 != 56320 {
		v = ae
		goto g
	}
	v = ae<<10 + gw - 56613888
	goto g
bu:
	o0 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+1160)) = uint16(o0)
	gB = 0
	goto bx
bv:
	gA = o1
	goto bw
by:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(v)
	gC = 1
	cP = gC
	cQ = gC
	goto ay
bz:
	cP = 2
	cQ = 0
	goto ay
bA:
	cS = o5
	goto bB
bC:
	cT = c + 70
	goto bD
bE:
	gF = bG + 1
	if cS == gF {
		w = af
		goto h
	}
	gG = int32(*(*uint16)(unsafe.Add(a, uint32(cT+gF<<1))))
	if gG&64512 != 56320 {
		w = af
		goto h
	}
	w = af<<10 + gG - 56613888
	goto h
bF:
	o7 = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+1224)) = uint16(o7)
	gL = 0
	goto bI
bG:
	gK = o8
	goto bH
bJ:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(w)
	gM = 1
	cU = gM
	cV = gM
	goto az
bK:
	cU = 2
	cV = 0
	goto az
bL:
	cX = pc
	goto bM
bN:
	cY = c + 70
	goto bO
bP:
	gP = bH + 1
	if cX == gP {
		x = ag
		goto i
	}
	gQ = int32(*(*uint16)(unsafe.Add(a, uint32(cY+gP<<1))))
	if gQ&64512 != 56320 {
		x = ag
		goto i
	}
	x = ag<<10 + gQ - 56613888
	goto i
bQ:
	pe = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+1288)) = uint16(pe)
	gV = 0
	goto bT
bR:
	gU = pf
	goto bS
bU:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(x)
	gW = 1
	cZ = gW
	c0 = gW
	goto aA
bV:
	cZ = 2
	c0 = 0
	goto aA
bW:
	c2 = pj
	goto bX
bY:
	c3 = c + 70
	goto bZ
b0:
	gZ = bI + 1
	if c2 == gZ {
		y = ah
		goto j
	}
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(c3+gZ<<1))))
	if g0&64512 != 56320 {
		y = ah
		goto j
	}
	y = ah<<10 + g0 - 56613888
	goto j
b1:
	pl = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+1352)) = uint16(pl)
	g5 = 0
	goto b4
b2:
	g4 = pm
	goto b3
b5:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(y)
	g6 = 1
	c4 = g6
	c5 = g6
	goto aB
b6:
	c4 = 2
	c5 = 0
	goto aB
b7:
	c7 = pq
	goto b8
b9:
	c8 = c + 70
	goto ca
cb:
	g9 = bJ + 1
	if c7 == g9 {
		z = ai
		goto k
	}
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(c8+g9<<1))))
	if ha&64512 != 56320 {
		z = ai
		goto k
	}
	z = ai<<10 + ha - 56613888
	goto k
cc:
	ps = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+1416)) = uint16(ps)
	hf = 0
	goto cf
cd:
	he = pt
	goto ce
cg:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(z)
	hg = 1
	c9 = hg
	da = hg
	goto aC
ch:
	c9 = 2
	da = 0
	goto aC
ci:
	dc = px
	goto cj
ck:
	dd = c + 70
	goto cl
cm:
	hj = bK + 1
	if dc == hj {
		A = aj
		goto l
	}
	hk = int32(*(*uint16)(unsafe.Add(a, uint32(dd+hj<<1))))
	if hk&64512 != 56320 {
		A = aj
		goto l
	}
	A = aj<<10 + hk - 56613888
	goto l
cn:
	pz = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+1480)) = uint16(pz)
	hp = 0
	goto cq
co:
	ho = pA
	goto cp
cr:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(A)
	hq = 1
	de = hq
	df = hq
	goto aD
cs:
	de = 2
	df = 0
	goto aD
ct:
	dh = pE
	goto cu
cv:
	di = c + 70
	goto cw
cx:
	ht = bL + 1
	if dh == ht {
		B = ak
		goto m
	}
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(di+ht<<1))))
	if hu&64512 != 56320 {
		B = ak
		goto m
	}
	B = ak<<10 + hu - 56613888
	goto m
cy:
	pG = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+1544)) = uint16(pG)
	hz = 0
	goto cB
cz:
	hy = pH
	goto cA
cC:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(B)
	hA = 1
	dj = hA
	dk = hA
	goto aE
cD:
	dj = 2
	dk = 0
	goto aE
cE:
	dm = pL
	goto cF
cG:
	dn = c + 70
	goto cH
cI:
	hD = bM + 1
	if dm == hD {
		C = al
		goto n
	}
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(dn+hD<<1))))
	if hE&64512 != 56320 {
		C = al
		goto n
	}
	C = al<<10 + hE - 56613888
	goto n
cJ:
	pN = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+1608)) = uint16(pN)
	hJ = 0
	goto cM
cK:
	hI = pO
	goto cL
cN:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(C)
	hK = 1
	do = hK
	dp = hK
	goto aF
cO:
	do = 2
	dp = 0
	goto aF
cP:
	ds = pS
	goto cQ
cR:
	dt = c + 70
	goto cS
cT:
	hN = dq + 1
	if hN == ds {
		D = am
		goto o
	}
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(dt+hN<<1))))
	if hO&64512 != 56320 {
		D = am
		goto o
	}
	D = am<<10 + hO - 56613888
	goto o
cU:
	pU = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+1672)) = uint16(pU)
	hT = 0
	goto cX
cV:
	hS = pV
	goto cW
cY:
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(D)
	du = 1
	goto aG
cZ:
	p3 = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	dA = h
	bQ = p3
	bR = bN
	goto aH
c0:
	ax = dv
	aJ = hY
	goto y
c1:
	ax = dw
	aJ = h0
	goto y
c2:
	ax = dx
	aJ = h3
	goto y
O:
	ba = 0
	m.StepsLeft = b - 1
	l = Fn8848(m, ba, ba, a9, ba, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	n = Fn8850(m, l, 25871497, ba, l2)
	a = m.M
	b = m.StepsLeft
	p6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ba < p6 {
		goto c7
	}
	dC = 0
	ab = l0 + 1964
	if n == dC {
		goto c8
	}
	p7 = *(*int32)(unsafe.Add(a, uint32(n)+4))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)))
	ii = p8
c9:
	dD = 0
	m.StepsLeft = b - 1
	t = Fn8485(m, c - -64, ii, dD, dD, dD)
	a = m.M
	b = m.StepsLeft
	if ab == t {
		goto P
	}
	bb = t + 4
	aK = l0 + 1968
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(aK))))
	if p9 != 2 {
		goto Q
	}
	bc = *(*int32)(unsafe.Add(a, uint32(ab)+28))
	if bc == 0 {
		goto Q
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	ij = 0
	if base.B2i32(dE == ij)|base.B2i32(dE == 25542640) == ij {
		goto da
	}
db:
	dF = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	ik = 0
	if base.B2i32(dF == ik)|base.B2i32(dF == 25542640) == ik {
		goto dc
	}
dd:
	if bc == 25542640 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, bc)
	a = m.M
	b = m.StepsLeft
Q:
	qa = 0
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(qa)
	qb = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	switch qb {
	case 0:
		goto P
	case 1:
		goto de
	case 2:
		goto df
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c5:
	a9 = l1 + 19
	goto O
c6:
	p5 = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	ig = *(*int32)(unsafe.Add(a, uint32(p5)+4))
	if ig != 0 {
		goto dg
	}
	ih = 8637602
dh:
	a9 = ih
	goto O
dg:
	ih = ig
	goto dh
c:
	if n == 0 {
		goto R
	}
	oB = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if oB != 0 {
		goto di
	}
dj:
	ge = *(*int32)(unsafe.Add(a, uint32(n)+8))
	oD = 0
	if base.B2i32(ge == oD)|base.B2i32(ge == 25542640) == oD {
		goto dk
	}
dl:
	cE = *(*int32)(unsafe.Add(a, uint32(n)+16))
	oE = 0
	if base.B2i32(cE == 25542640)|base.B2i32(cE == oE)|base.B2i32(cE == n+20) == oE {
		goto dm
	}
dn:
	oF = 0
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = oF
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = oF
	v9 = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if base.B2i32(n == 25542640)|base.B2i32(v9 != 19700503) != 0 {
		goto R
	}
	wa = *(*int32)(unsafe.Add(a, uint32(n)+100))
	if wa != 19641227 {
		goto R
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
R:
	if l == 0 {
		goto S
	}
	oG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if oG != 0 {
		goto do
	}
dp:
	gf = *(*int32)(unsafe.Add(a, uint32(l)+8))
	oI = 0
	if base.B2i32(gf == oI)|base.B2i32(gf == 25542640) == oI {
		goto dq
	}
dr:
	cG = *(*int32)(unsafe.Add(a, uint32(l)+16))
	oJ = 0
	if base.B2i32(cG == 25542640)|base.B2i32(cG == oJ)|base.B2i32(cG == l+20) == oJ {
		goto ds
	}
dt:
	oK = 0
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = oK
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = oK
	wc = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if base.B2i32(l == 25542640)|base.B2i32(wc != 19700503) != 0 {
		goto S
	}
	wd = *(*int32)(unsafe.Add(a, uint32(l)+100))
	if wd != 19641227 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
S:
	if bE == 0 {
		goto K
	}
	we = *(*int32)(unsafe.Add(a, uint32(bE)))
	wf = *(*int32)(unsafe.Add(a, uint32(we)+4))
	m.StepsLeft = b - 1
	m.T0[wf].(func(*base.Module, int32))(m, bE)
	a = m.M
	b = m.StepsLeft
	goto K
c7:
	if l3 == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = -127
	m.StepsLeft = b - 1
	Fn9308(m, l0)
	a = m.M
	b = m.StepsLeft
	goto c
c8:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	ii = 0
	goto c9
aI:
	*(*int32)(unsafe.Add(a, uint32(t))) = 25543456
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if qj != 2 {
		goto T
	}
	bd = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if bd == 0 {
		goto T
	}
	dG = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	il = 0
	if base.B2i32(dG == il)|base.B2i32(dG == 25542640) == il {
		goto du
	}
dv:
	dH = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	im = 0
	if base.B2i32(dH == im)|base.B2i32(dH == 25542640) == im {
		goto dw
	}
dx:
	if bd == 25542640 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
T:
	qk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < qk {
		dI = dC
		goto aJ
	}
	if n == 0 {
		goto dy
	}
	ql = *(*int32)(unsafe.Add(a, uint32(n)+12))
	qm = *(*int32)(unsafe.Add(a, uint32(ql)))
	dI = qm
aJ:
	ac = l0 + 2000
	dJ = 0
	m.StepsLeft = b - 1
	u = Fn8485(m, c - -64, dI, dJ, dJ, dJ)
	a = m.M
	b = m.StepsLeft
	if ac == u {
		goto U
	}
	be = u + 4
	aL = l0 + 2004
	qn = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if qn != 2 {
		goto V
	}
	bf = *(*int32)(unsafe.Add(a, uint32(ac)+28))
	if bf == 0 {
		goto V
	}
	dK = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	in = 0
	if base.B2i32(dK == in)|base.B2i32(dK == 25542640) == in {
		goto dz
	}
dA:
	dL = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	io = 0
	if base.B2i32(dL == io)|base.B2i32(dL == 25542640) == io {
		goto dB
	}
dC:
	if bf == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
V:
	qo = 0
	*(*uint8)(unsafe.Add(a, uint32(aL))) = uint8(qo)
	qp = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	switch qp {
	case 0:
		goto U
	case 1:
		goto dD
	case 2:
		goto dE
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	goto aI
da:
	m.StepsLeft = b - 1
	Fn1062(m, dE)
	a = m.M
	b = m.StepsLeft
	goto db
dc:
	m.StepsLeft = b - 1
	Fn1062(m, dF)
	a = m.M
	b = m.StepsLeft
	goto dd
de:
	wh = *(*int64)(unsafe.Add(a, uint32(bb)+24))
	*(*int64)(unsafe.Add(a, uint32(aK)+24)) = wh
	wi = *(*int64)(unsafe.Add(a, uint32(bb)+16))
	*(*int64)(unsafe.Add(a, uint32(aK)+16)) = wi
	wj = *(*int64)(unsafe.Add(a, uint32(bb)+8))
	*(*int64)(unsafe.Add(a, uint32(aK)+8)) = wj
	wk = *(*int64)(unsafe.Add(a, uint32(bb)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = wk
	goto P
df:
	qc = *(*int32)(unsafe.Add(a, uint32(t)+28))
	qd = 2
	*(*uint8)(unsafe.Add(a, uint32(ab)+4)) = uint8(qd)
	*(*int32)(unsafe.Add(a, uint32(ab)+28)) = qc
	qe = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+4)) = uint8(qe)
	qf = *(*int32)(unsafe.Add(a, uint32(t)+13))
	*(*int32)(unsafe.Add(a, uint32(ab)+13)) = qf
	wg = *(*int64)(unsafe.Add(a, uint32(t)+5))
	*(*int64)(unsafe.Add(a, uint32(ab)+5)) = wg
	qg = *(*int32)(unsafe.Add(a, uint32(t)+17))
	*(*int32)(unsafe.Add(a, uint32(ab)+17)) = qg
	qh = int32(*(*uint16)(unsafe.Add(a, uint32(t)+21)))
	*(*uint16)(unsafe.Add(a, uint32(ab)+21)) = uint16(qh)
	qi = *(*int32)(unsafe.Add(a, uint32(t)+23))
	*(*int32)(unsafe.Add(a, uint32(ab)+23)) = qi
	goto aI
du:
	m.StepsLeft = b - 1
	Fn1062(m, dG)
	a = m.M
	b = m.StepsLeft
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn1062(m, dH)
	a = m.M
	b = m.StepsLeft
	goto dx
dy:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	dI = dC
	goto aJ
aK:
	*(*int32)(unsafe.Add(a, uint32(u))) = 25543456
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if qx != 2 {
		goto W
	}
	bg = *(*int32)(unsafe.Add(a, uint32(u)+28))
	if bg == 0 {
		goto W
	}
	dM = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	ip = 0
	if base.B2i32(dM == ip)|base.B2i32(dM == 25542640) == ip {
		goto dF
	}
dG:
	dN = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	iq = 0
	if base.B2i32(dN == iq)|base.B2i32(dN == 25542640) == iq {
		goto dH
	}
dI:
	if bg == 25542640 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
W:
	cH = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = cH
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = l0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 25871628
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = cH
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cH
	*(*int64)(unsafe.Add(a, uint32(c)+53)) = cH
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	ir = int32(*(*uint8)(unsafe.Add(a, _consts[99])))
	if base.B2i32(dO == 0)|base.B2i32(dO != ir) != 0 {
		dS = dO
		dT = ir
		goto aL
	}
	dP = h + 1
	dQ = 25871493
dJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(dP))))
	if bS == 0 {
		dS = bS
		dT = dR
		goto aL
	}
	is = 1
	if bS == dR {
		dP = dP + is
		dQ = dQ + is
		goto dJ
	}
	dS = bS
	dT = dR
aL:
	if dS-dT == 0 {
		goto a
	}
	dU = 0
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = dU
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+72)) = uint16(dU)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = c + 73
	it = -64
	j = c - it
	bh = 25871497
	aM = 14
	dV = m.G0
	E = dV + it
	m.G0 = E
	qy = *(*int32)(unsafe.Add(a, uint32(l2)))
	if dU < qy {
		f = j
		goto e
	}
	dW = *(*int32)(unsafe.Add(a, uint32(j)))
	bi = *(*int32)(unsafe.Add(a, uint32(j)+52))
	iu = dW + bi
	if iu == bh {
		goto dK
	}
	if base.B2i32(uint32(bh) < uint32(dW))|base.B2i32(uint32(iu) <= uint32(bh)) != 0 {
		goto aM
	}
	qB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aM < qB-bi {
		goto aM
	}
	dX = 0
	*(*int32)(unsafe.Add(a, uint32(E)+60)) = dX
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(E)+16)) = uint16(dX)
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = dV + -47
	m.StepsLeft = b - 1
	qC = Fn8440(m, dV+-56, bh, aM, l2)
	a = m.M
	b = m.StepsLeft
	qD = *(*int32)(unsafe.Add(a, uint32(E)+8))
	qE = *(*int32)(unsafe.Add(a, uint32(E)+60))
	m.StepsLeft = b - 1
	dY = Fn8440(m, j, qD, qE, l2)
	a = m.M
	b = m.StepsLeft
	qF = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if qF == dX {
		f = dY
		goto e
	}
	iw = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if iw == 25542640 {
		f = dY
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, iw)
	a = m.M
	b = m.StepsLeft
	f = dY
e:
	m.G0 = E - -64
	qM = *(*int32)(unsafe.Add(a, uint32(f)+52))
	an = qM + 2
	iz = 0
	qN = *(*int32)(unsafe.Add(a, uint32(l2)))
	if iz < qN {
		d6 = iz
		goto X
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if an <= aN {
		d6 = 1
		goto X
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(f)+52))
	bT = dZ + 1
	aO = an + aN
	if base.B2i32(aO <= an)|base.B2i32(aO <= 0) != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	d0 = Fn1061(m, aO)
	a = m.M
	b = m.StepsLeft
	if d0 == 0 {
		goto aN
	}
	if dZ < 0 {
		goto aO
	}
	if bT < aN {
		goto dL
	}
	d1 = aN
dM:
	if d1 < aO {
		goto dN
	}
	d2 = aO
dO:
	if d2 == 0 {
		goto aO
	}
	qO = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, d0, qO, d2)
aO:
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if qP == 0 {
		goto aP
	}
	iA = *(*int32)(unsafe.Add(a, uint32(f)))
	if iA == 25542640 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn1062(m, iA)
	a = m.M
	b = m.StepsLeft
aP:
	iB = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(iB)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(f))) = d0
	d7 = iB
aQ:
	if d7 != 0 {
		goto dP
	}
dQ:
	m.StepsLeft = b - 1
	bU = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	d8 = m.G0
	F = d8 + -64
	m.G0 = F
	qX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < qX {
		g = f
		goto d
	}
	iF = 0
	if h|base.B2i32(bU == iF) != 0 {
		goto dR
	}
	iG = iF
dS:
	if iG == 0 {
		goto dT
	}
	if bU < 0 {
		goto dU
	}
	G = bU
dV:
	if G <= 0 {
		g = f
		goto d
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(f)))
	bj = *(*int32)(unsafe.Add(a, uint32(f)+52))
	iH = d9 + bj
	if iH == h {
		goto dW
	}
	if base.B2i32(uint32(h) < uint32(d9))|base.B2i32(uint32(iH) <= uint32(h)) != 0 {
		goto aR
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if G < q1-bj {
		goto aR
	}
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(F)+60)) = ea
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(F)+16)) = uint16(ea)
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = d8 + -47
	m.StepsLeft = b - 1
	q2 = Fn8440(m, d8+-56, h, G, l2)
	a = m.M
	b = m.StepsLeft
	q3 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	q4 = *(*int32)(unsafe.Add(a, uint32(F)+60))
	m.StepsLeft = b - 1
	eb = Fn8440(m, f, q3, q4, l2)
	a = m.M
	b = m.StepsLeft
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if q5 == ea {
		g = eb
		goto d
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if iJ == 25542640 {
		g = eb
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, iJ)
	a = m.M
	b = m.StepsLeft
	g = eb
d:
	m.G0 = F - -64
	rc = *(*int32)(unsafe.Add(a, uint32(g)+52))
	ao = rc + 2
	iM = 0
	rd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if iM < rd {
		ej = iM
		goto Y
	}
	aP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ao <= aP {
		ej = 1
		goto Y
	}
	ec = *(*int32)(unsafe.Add(a, uint32(g)+52))
	bV = ec + 1
	aQ = ao + aP
	if base.B2i32(aQ <= ao)|base.B2i32(aQ <= 0) != 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	ed = Fn1061(m, aQ)
	a = m.M
	b = m.StepsLeft
	if ed == 0 {
		goto aS
	}
	if ec < 0 {
		goto aT
	}
	if bV < aP {
		goto dX
	}
	ee = aP
dY:
	if ee < aQ {
		goto dZ
	}
	ef = aQ
d0:
	if ef == 0 {
		goto aT
	}
	re = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, ed, re, ef)
aT:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if rf == 0 {
		goto aU
	}
	iN = *(*int32)(unsafe.Add(a, uint32(g)))
	if iN == 25542640 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn1062(m, iN)
	a = m.M
	b = m.StepsLeft
aU:
	iO = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(iO)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(g))) = ed
	ek = iO
aV:
	if ek != 0 {
		goto d1
	}
d2:
	bk = 25871512
	aR = 7
	el = m.G0
	H = el + -64
	m.G0 = H
	rn = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < rn {
		goto f
	}
	em = *(*int32)(unsafe.Add(a, uint32(g)))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+52))
	iS = em + bl
	if iS == bk {
		goto d3
	}
	if base.B2i32(uint32(bk) < uint32(em))|base.B2i32(uint32(iS) <= uint32(bk)) != 0 {
		goto aW
	}
	rq = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if aR < rq-bl {
		goto aW
	}
	en = 0
	*(*int32)(unsafe.Add(a, uint32(H)+60)) = en
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(H)+16)) = uint16(en)
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = el + -47
	m.StepsLeft = b - 1
	rr = Fn8440(m, el+-56, bk, aR, l2)
	a = m.M
	b = m.StepsLeft
	rs = *(*int32)(unsafe.Add(a, uint32(H)+8))
	rt = *(*int32)(unsafe.Add(a, uint32(H)+60))
	m.StepsLeft = b - 1
	ru = Fn8440(m, g, rs, rt, l2)
	a = m.M
	b = m.StepsLeft
	rv = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if rv == en {
		goto f
	}
	iU = *(*int32)(unsafe.Add(a, uint32(H)+8))
	if iU == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, iU)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = H - -64
	eo = *(*int32)(unsafe.Add(a, uint32(c)+64))
	rC = m.G0
	o = rC - 144
	m.G0 = o
	rD = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < rD {
		goto z
	}
	if eo == 0 {
		goto d4
	}
	iX = o + 32
	base.MemoryFill(m, iX, int32(0), int32(112))
	rE = int32(*(*uint8)(unsafe.Add(a, uint32(eo))))
	if rE != 0 {
		goto d5
	}
	iY = l
d6:
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, iY, o+12, c+24, l2)
	a = m.M
	b = m.StepsLeft
d7:
	iZ = *(*int32)(unsafe.Add(a, uint32(o)+36))
	if iZ != 0 {
		goto d8
	}
d9:
	ep = *(*int32)(unsafe.Add(a, uint32(o)+40))
	i1 = 0
	if base.B2i32(ep == i1)|base.B2i32(ep == 25542640) == i1 {
		goto ea
	}
eb:
	bX = *(*int32)(unsafe.Add(a, uint32(o)+48))
	i2 = 0
	if base.B2i32(bX == 25542640)|base.B2i32(bX == i2)|base.B2i32(bX == o+52) == i2 {
		goto ec
	}
ed:
	rI = *(*int32)(unsafe.Add(a, uint32(o)+128))
	if rI != 19700503 {
		goto z
	}
	rJ = *(*int32)(unsafe.Add(a, uint32(o)+132))
	if rJ != 19641227 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, o+32)
	a = m.M
	b = m.StepsLeft
z:
	m.G0 = o + 144
	i3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if i3 == 2 {
		goto ee
	}
	if 0 < i3 {
		goto ef
	}
eg:
	rK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if rK == 0 {
		goto aX
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if i4 == 25542640 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn1062(m, i4)
	a = m.M
	b = m.StepsLeft
aX:
	rL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	if rL == 0 {
		goto a
	}
	rM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+33)))
	if rM == 0 {
		goto a
	}
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+34)))
	if rN == 0 {
		goto a
	}
	rO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+35)))
	if rO == 0 {
		goto a
	}
	rP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+36)))
	if rP == 0 {
		goto a
	}
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+37)))
	if rQ == 0 {
		goto a
	}
	rR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+38)))
	if rR == 0 {
		goto a
	}
	rS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+39)))
	if rS == 0 {
		goto a
	}
	rT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if rT == 0 {
		goto a
	}
	rU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+41)))
	if rU == 0 {
		goto a
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	if i5 == 0 {
		goto a
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+43)))
	if rV == 0 {
		goto a
	}
	rW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if rW == 0 {
		goto a
	}
	rX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+45)))
	if rX == 0 {
		goto a
	}
	rY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+46)))
	if rY == 0 {
		goto a
	}
	rZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+47)))
	if rZ == 0 {
		goto a
	}
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if r0 == 0 {
		goto a
	}
	r1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if r1 == 0 {
		goto a
	}
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+50)))
	if r2 == 0 {
		goto a
	}
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+51)))
	if r3 == 0 {
		goto a
	}
	r4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+52)))
	if r4 == 0 {
		goto a
	}
	r5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+53)))
	if r5 == 0 {
		goto a
	}
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+54)))
	if r6 == 0 {
		goto a
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+55)))
	if r7 == 0 {
		goto a
	}
	r8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if r8 == 0 {
		goto a
	}
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+57)))
	if r9 == 0 {
		goto a
	}
	sa = int32(*(*uint8)(unsafe.Add(a, uint32(c)+58)))
	if sa == 0 {
		goto a
	}
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+59)))
	if sb == 0 {
		goto a
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if sc != 0 {
		jc = i5
		goto eh
	}
a:
	sd = 25871520
	se = m.G0
	p = se - 144
	m.G0 = p
	sf = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < sf {
		goto Z
	}
	i6 = p + 32
	base.MemoryFill(m, i6, int32(0), int32(112))
	sg = int32(*(*uint8)(unsafe.Add(a, _consts[100])))
	if sg != 0 {
		goto ei
	}
	i7 = l
ej:
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(p)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, i7, p+12, c+24, l2)
	a = m.M
	b = m.StepsLeft
ek:
	i8 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	if i8 != 0 {
		goto el
	}
em:
	eq = *(*int32)(unsafe.Add(a, uint32(p)+40))
	ja = 0
	if base.B2i32(eq == ja)|base.B2i32(eq == 25542640) == ja {
		goto en
	}
eo:
	bZ = *(*int32)(unsafe.Add(a, uint32(p)+48))
	jb = 0
	if base.B2i32(bZ == 25542640)|base.B2i32(bZ == jb)|base.B2i32(bZ == p+52) == jb {
		goto ep
	}
eq:
	sk = *(*int32)(unsafe.Add(a, uint32(p)+128))
	if sk != 19700503 {
		goto Z
	}
	sl = *(*int32)(unsafe.Add(a, uint32(p)+132))
	if sl != 19641227 {
		goto Z
	}
	m.StepsLeft = b - 1
	Fn1062(m, p+32)
	a = m.M
	b = m.StepsLeft
Z:
	m.G0 = p + 144
	sm = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < sm {
		goto c
	}
	sn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+42)))
	jc = sn
eh:
	if jc&255 == 0 {
		goto er
	}
es:
	sq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+49)))
	if sq == 0 {
		goto et
	}
eu:
	jd = -1
	st = *(*int32)(unsafe.Add(a, uint32(l0)+276))
	je = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+264)))
	if je&2 != 0 {
		goto ev
	}
	bm = st
ew:
	if bm == 0 {
		i = jd
		goto b
	}
	su = *(*int32)(unsafe.Add(a, uint32(l0)+268))
	jf = base.I32_extend16_s(je)
	if jf < 0 {
		goto ex
	}
	aS = jf >> 5
ey:
	jg = aS & (aS >> 31)
	jh = aS - jg
	if jh == 0 {
		i = jd
		goto b
	}
	ji = 1
	er = jh
	jj = ji
	b0 = bm + jg<<(uint(ji)%32)
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if er == 1 {
		goto aa
	}
	sv = int32(*(*uint16)(unsafe.Add(a, uint32(b0))))
	if sv&-1024 != 55296 {
		goto aa
	}
	sw = int32(*(*uint16)(unsafe.Add(a, uint32(b0)+2)))
	if sw&64512 != 56320 {
		goto aa
	}
	jk = 4
	jl = -2
eA:
	jm = jj - 1
	jn = er + jl
	if jn != 0 {
		er = jn
		jj = jm
		b0 = b0 + jk
		goto ez
	}
	es = -1
	if jm != 0 {
		i = es
		goto b
	}
	if aS == 0 {
		goto eB
	}
	b1 = int32(*(*uint16)(unsafe.Add(a, uint32(bm))))
	if base.B2i32(aS == 1)|base.B2i32(b1&64512 != 55296) != 0 {
		r = b1
		goto ab
	}
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(bm)+2)))
	if jo&64512 != 56320 {
		r = b1
		goto ab
	}
	r = b1<<10 + jo - 56613888
ab:
	sx = *(*int32)(unsafe.Add(a, uint32(l0)+1172))
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+1160)))
	if jp&2 != 0 {
		goto eC
	}
	et = sx
eD:
	if et == 0 {
		i = es
		goto b
	}
	sy = *(*int32)(unsafe.Add(a, uint32(l0)+1164))
	jq = base.I32_extend16_s(jp)
	if jq < 0 {
		goto eE
	}
	b2 = jq >> 5
eF:
	jr = b2 & (b2 >> 31)
	js = b2 - jr
	if js == 0 {
		i = es
		goto b
	}
	jt = 1
	eu = js
	ju = jt
	b3 = et + jr<<(uint(jt)%32)
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eu == 1 {
		goto ac
	}
	sz = int32(*(*uint16)(unsafe.Add(a, uint32(b3))))
	if sz&-1024 != 55296 {
		goto ac
	}
	sA = int32(*(*uint16)(unsafe.Add(a, uint32(b3)+2)))
	if sA&64512 != 56320 {
		goto ac
	}
	jv = 4
	jw = -2
eH:
	jx = ju - 1
	jy = eu + jw
	if jy != 0 {
		eu = jy
		ju = jx
		b3 = b3 + jv
		goto eG
	}
	k = -1
	if jx != 0 {
		i = k
		goto b
	}
	ev = l0 + 1156
	jz = 0
	sB = *(*int32)(unsafe.Add(a, uint32(ev)+8))
	ew = int32(*(*int16)(unsafe.Add(a, uint32(ev)+4)))
	if ew < jz {
		goto eI
	}
	ex = ew >> 5
eJ:
	if uint32(ex) <= uint32(jz) {
		bn = 65535
		goto A
	}
	sC = *(*int32)(unsafe.Add(a, uint32(ev)+16))
	if ew&2 != 0 {
		goto eK
	}
	ey = sC
eL:
	ay = int32(*(*uint16)(unsafe.Add(a, uint32(ey+0))))
	if ay&63488 != 55296 {
		bn = ay
		goto A
	}
	if ay&1024 == 0 {
		goto eM
	}
	bn = ay
A:
	jB = bn
eN:
	if jB != r+1 {
		i = k
		goto b
	}
	aT = l0 + 1220
	ap = 0
	jC = 2147483647
	sD = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	jD = int32(*(*uint16)(unsafe.Add(a, uint32(aT)+4)))
	if jD&2 != 0 {
		goto eO
	}
	ez = sD
eP:
	if ez == 0 {
		aU = ap
		goto q
	}
	sE = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	jE = base.I32_extend16_s(jD)
	if jE < 0 {
		goto eQ
	}
	b4 = jE >> 5
eR:
	if ap < b4 {
		goto eS
	}
	eA = b4
eT:
	jF = b4 - eA
	if jC < jF {
		goto eU
	}
	bo = jF
eV:
	if bo < -1 {
		aU = ap
		goto q
	}
	eB = ez + eA<<1
	if bo < 0 {
		goto eW
	}
	if bo == 0 {
		aU = ap
		goto q
	}
	b6 = eB
	eD = bo
	jN = ap
eX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eD == 1 {
		goto ad
	}
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(b6))))
	if sG&-1024 != 55296 {
		goto ad
	}
	sH = int32(*(*uint16)(unsafe.Add(a, uint32(b6)+2)))
	if sH&64512 != 56320 {
		goto ad
	}
	jO = 4
	jP = -2
eY:
	jQ = jN + 1
	jR = eD + jP
	if jR != 0 {
		b6 = b6 + jO
		eD = jR
		jN = jQ
		goto eX
	}
	aU = jQ
q:
	if aU != 1 {
		i = k
		goto b
	}
	jS = 0
	sI = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	eE = int32(*(*int16)(unsafe.Add(a, uint32(aT)+4)))
	if eE < jS {
		goto eZ
	}
	eF = eE >> 5
e0:
	if uint32(eF) <= uint32(jS) {
		bp = 65535
		goto B
	}
	sJ = *(*int32)(unsafe.Add(a, uint32(aT)+16))
	if eE&2 != 0 {
		goto e1
	}
	eG = sJ
e2:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(eG+0))))
	if az&63488 != 55296 {
		bp = az
		goto B
	}
	if az&1024 == 0 {
		goto e3
	}
	bp = az
B:
	jU = bp
e4:
	if jU != r+2 {
		i = k
		goto b
	}
	aV = l0 + 1284
	aq = 0
	jV = 2147483647
	sK = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(aV)+4)))
	if jW&2 != 0 {
		goto e5
	}
	eH = sK
e6:
	if eH == 0 {
		aW = aq
		goto r
	}
	sL = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	jX = base.I32_extend16_s(jW)
	if jX < 0 {
		goto e7
	}
	b7 = jX >> 5
e8:
	if aq < b7 {
		goto e9
	}
	eI = b7
fa:
	jY = b7 - eI
	if jV < jY {
		goto fb
	}
	bq = jY
fc:
	if bq < -1 {
		aW = aq
		goto r
	}
	eJ = eH + eI<<1
	if bq < 0 {
		goto fd
	}
	if bq == 0 {
		aW = aq
		goto r
	}
	b9 = eJ
	eL = bq
	j6 = aq
fe:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eL == 1 {
		goto ae
	}
	sN = int32(*(*uint16)(unsafe.Add(a, uint32(b9))))
	if sN&-1024 != 55296 {
		goto ae
	}
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(b9)+2)))
	if sO&64512 != 56320 {
		goto ae
	}
	j7 = 4
	j8 = -2
ff:
	j9 = j6 + 1
	ka = eL + j8
	if ka != 0 {
		b9 = b9 + j7
		eL = ka
		j6 = j9
		goto fe
	}
	aW = j9
r:
	if aW != 1 {
		i = k
		goto b
	}
	kb = 0
	sP = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	eM = int32(*(*int16)(unsafe.Add(a, uint32(aV)+4)))
	if eM < kb {
		goto fg
	}
	eN = eM >> 5
fh:
	if uint32(eN) <= uint32(kb) {
		br = 65535
		goto C
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(aV)+16))
	if eM&2 != 0 {
		goto fi
	}
	eO = sQ
fj:
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(eO+0))))
	if aA&63488 != 55296 {
		br = aA
		goto C
	}
	if aA&1024 == 0 {
		goto fk
	}
	br = aA
C:
	kd = br
fl:
	if kd != r+3 {
		i = k
		goto b
	}
	aX = l0 + 1348
	ar = 0
	ke = 2147483647
	sR = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(aX)+4)))
	if kf&2 != 0 {
		goto fm
	}
	eP = sR
fn:
	if eP == 0 {
		aY = ar
		goto s
	}
	sS = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	kg = base.I32_extend16_s(kf)
	if kg < 0 {
		goto fo
	}
	ca = kg >> 5
fp:
	if ar < ca {
		goto fq
	}
	eQ = ca
fr:
	kh = ca - eQ
	if ke < kh {
		goto fs
	}
	bs = kh
ft:
	if bs < -1 {
		aY = ar
		goto s
	}
	eR = eP + eQ<<1
	if bs < 0 {
		goto fu
	}
	if bs == 0 {
		aY = ar
		goto s
	}
	cc = eR
	eT = bs
	kp = ar
fv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if eT == 1 {
		goto af
	}
	sU = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	if sU&-1024 != 55296 {
		goto af
	}
	sV = int32(*(*uint16)(unsafe.Add(a, uint32(cc)+2)))
	if sV&64512 != 56320 {
		goto af
	}
	kq = 4
	kr = -2
fw:
	ks = kp + 1
	kt = eT + kr
	if kt != 0 {
		cc = cc + kq
		eT = kt
		kp = ks
		goto fv
	}
	aY = ks
s:
	if aY != 1 {
		i = k
		goto b
	}
	ku = 0
	sW = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	eU = int32(*(*int16)(unsafe.Add(a, uint32(aX)+4)))
	if eU < ku {
		goto fx
	}
	eV = eU >> 5
fy:
	if uint32(eV) <= uint32(ku) {
		bt = 65535
		goto D
	}
	sX = *(*int32)(unsafe.Add(a, uint32(aX)+16))
	if eU&2 != 0 {
		goto fz
	}
	eW = sX
fA:
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(eW+0))))
	if aB&63488 != 55296 {
		bt = aB
		goto D
	}
	if aB&1024 == 0 {
		goto fB
	}
	bt = aB
D:
	kw = bt
fC:
	if kw != r+4 {
		i = k
		goto b
	}
	aZ = l0 + 1412
	as = 0
	kx = 2147483647
	sY = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(aZ)+4)))
	if ky&2 != 0 {
		goto fD
	}
	eX = sY
fE:
	if eX == 0 {
		a0 = as
		goto t
	}
	sZ = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	kz = base.I32_extend16_s(ky)
	if kz < 0 {
		goto fF
	}
	cd = kz >> 5
fG:
	if as < cd {
		goto fH
	}
	eY = cd
fI:
	kA = cd - eY
	if kx < kA {
		goto fJ
	}
	bu = kA
fK:
	if bu < -1 {
		a0 = as
		goto t
	}
	eZ = eX + eY<<1
	if bu < 0 {
		goto fL
	}
	if bu == 0 {
		a0 = as
		goto t
	}
	cf = eZ
	e1 = bu
	kI = as
fM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e1 == 1 {
		goto ag
	}
	s1 = int32(*(*uint16)(unsafe.Add(a, uint32(cf))))
	if s1&-1024 != 55296 {
		goto ag
	}
	s2 = int32(*(*uint16)(unsafe.Add(a, uint32(cf)+2)))
	if s2&64512 != 56320 {
		goto ag
	}
	kJ = 4
	kK = -2
fN:
	kL = kI + 1
	kM = e1 + kK
	if kM != 0 {
		cf = cf + kJ
		e1 = kM
		kI = kL
		goto fM
	}
	a0 = kL
t:
	if a0 != 1 {
		i = k
		goto b
	}
	kN = 0
	s3 = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	e2 = int32(*(*int16)(unsafe.Add(a, uint32(aZ)+4)))
	if e2 < kN {
		goto fO
	}
	e3 = e2 >> 5
fP:
	if uint32(e3) <= uint32(kN) {
		bv = 65535
		goto E
	}
	s4 = *(*int32)(unsafe.Add(a, uint32(aZ)+16))
	if e2&2 != 0 {
		goto fQ
	}
	e4 = s4
fR:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e4+0))))
	if aC&63488 != 55296 {
		bv = aC
		goto E
	}
	if aC&1024 == 0 {
		goto fS
	}
	bv = aC
E:
	kP = bv
fT:
	if kP != r+5 {
		i = k
		goto b
	}
	a1 = l0 + 1476
	at = 0
	kQ = 2147483647
	s5 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	kR = int32(*(*uint16)(unsafe.Add(a, uint32(a1)+4)))
	if kR&2 != 0 {
		goto fU
	}
	e5 = s5
fV:
	if e5 == 0 {
		a2 = at
		goto u
	}
	s6 = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	kS = base.I32_extend16_s(kR)
	if kS < 0 {
		goto fW
	}
	cg = kS >> 5
fX:
	if at < cg {
		goto fY
	}
	e6 = cg
fZ:
	kT = cg - e6
	if kQ < kT {
		goto f0
	}
	bw = kT
f1:
	if bw < -1 {
		a2 = at
		goto u
	}
	e7 = e5 + e6<<1
	if bw < 0 {
		goto f2
	}
	if bw == 0 {
		a2 = at
		goto u
	}
	ci = e7
	e9 = bw
	k1 = at
f3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e9 == 1 {
		goto ah
	}
	s8 = int32(*(*uint16)(unsafe.Add(a, uint32(ci))))
	if s8&-1024 != 55296 {
		goto ah
	}
	s9 = int32(*(*uint16)(unsafe.Add(a, uint32(ci)+2)))
	if s9&64512 != 56320 {
		goto ah
	}
	k2 = 4
	k3 = -2
f4:
	k4 = k1 + 1
	k5 = e9 + k3
	if k5 != 0 {
		ci = ci + k2
		e9 = k5
		k1 = k4
		goto f3
	}
	a2 = k4
u:
	if a2 != 1 {
		i = k
		goto b
	}
	k6 = 0
	ta = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	fa = int32(*(*int16)(unsafe.Add(a, uint32(a1)+4)))
	if fa < k6 {
		goto f5
	}
	fb = fa >> 5
f6:
	if uint32(fb) <= uint32(k6) {
		bx = 65535
		goto F
	}
	tb = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	if fa&2 != 0 {
		goto f7
	}
	fc = tb
f8:
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(fc+0))))
	if aD&63488 != 55296 {
		bx = aD
		goto F
	}
	if aD&1024 == 0 {
		goto f9
	}
	bx = aD
F:
	k8 = bx
ga:
	if k8 != r+6 {
		i = k
		goto b
	}
	a3 = l0 + 1540
	au = 0
	k9 = 2147483647
	tc = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	la = int32(*(*uint16)(unsafe.Add(a, uint32(a3)+4)))
	if la&2 != 0 {
		goto gb
	}
	fd = tc
gc:
	if fd == 0 {
		a4 = au
		goto v
	}
	td = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	lb = base.I32_extend16_s(la)
	if lb < 0 {
		goto gd
	}
	cj = lb >> 5
ge:
	if au < cj {
		goto gf
	}
	fe = cj
gg:
	lc = cj - fe
	if k9 < lc {
		goto gh
	}
	by = lc
gi:
	if by < -1 {
		a4 = au
		goto v
	}
	ff = fd + fe<<1
	if by < 0 {
		goto gj
	}
	if by == 0 {
		a4 = au
		goto v
	}
	cl = ff
	fh = by
	lk = au
gk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fh == 1 {
		goto ai
	}
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	if tf&-1024 != 55296 {
		goto ai
	}
	tg = int32(*(*uint16)(unsafe.Add(a, uint32(cl)+2)))
	if tg&64512 != 56320 {
		goto ai
	}
	ll = 4
	lm = -2
gl:
	ln = lk + 1
	lo = fh + lm
	if lo != 0 {
		cl = cl + ll
		fh = lo
		lk = ln
		goto gk
	}
	a4 = ln
v:
	if a4 != 1 {
		i = k
		goto b
	}
	lp = 0
	th = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	fi = int32(*(*int16)(unsafe.Add(a, uint32(a3)+4)))
	if fi < lp {
		goto gm
	}
	fj = fi >> 5
gn:
	if uint32(fj) <= uint32(lp) {
		bz = 65535
		goto G
	}
	ti = *(*int32)(unsafe.Add(a, uint32(a3)+16))
	if fi&2 != 0 {
		goto gp
	}
	fk = ti
gq:
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(fk+0))))
	if aE&63488 != 55296 {
		bz = aE
		goto G
	}
	if aE&1024 == 0 {
		goto gr
	}
	bz = aE
G:
	lr = bz
gs:
	if lr != r+7 {
		i = k
		goto b
	}
	a5 = l0 + 1604
	av = 0
	ls = 2147483647
	tj = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(a5)+4)))
	if lt&2 != 0 {
		goto gt
	}
	fl = tj
gu:
	if fl == 0 {
		a6 = av
		goto w
	}
	tk = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	lu = base.I32_extend16_s(lt)
	if lu < 0 {
		goto gv
	}
	cm = lu >> 5
gw:
	if av < cm {
		goto gx
	}
	fm = cm
gy:
	lv = cm - fm
	if ls < lv {
		goto gz
	}
	bA = lv
gA:
	if bA < -1 {
		a6 = av
		goto w
	}
	fn = fl + fm<<1
	if bA < 0 {
		goto gB
	}
	if bA == 0 {
		a6 = av
		goto w
	}
	co = fn
	fp = bA
	lD = av
gC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fp == 1 {
		goto aj
	}
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(co))))
	if tm&-1024 != 55296 {
		goto aj
	}
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(co)+2)))
	if tn&64512 != 56320 {
		goto aj
	}
	lE = 4
	lF = -2
gD:
	lG = lD + 1
	lH = fp + lF
	if lH != 0 {
		co = co + lE
		fp = lH
		lD = lG
		goto gC
	}
	a6 = lG
w:
	if a6 != 1 {
		i = k
		goto b
	}
	lI = 0
	to = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	fq = int32(*(*int16)(unsafe.Add(a, uint32(a5)+4)))
	if fq < lI {
		goto gE
	}
	fr = fq >> 5
gF:
	if uint32(fr) <= uint32(lI) {
		bB = 65535
		goto H
	}
	tp = *(*int32)(unsafe.Add(a, uint32(a5)+16))
	if fq&2 != 0 {
		goto gG
	}
	fs = tp
gH:
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(fs+0))))
	if aF&63488 != 55296 {
		bB = aF
		goto H
	}
	if aF&1024 == 0 {
		goto gI
	}
	bB = aF
H:
	lK = bB
gJ:
	if lK != r+8 {
		i = k
		goto b
	}
	a7 = l0 + 1668
	aw = 0
	lL = 2147483647
	tq = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	lM = int32(*(*uint16)(unsafe.Add(a, uint32(a7)+4)))
	if lM&2 != 0 {
		goto gK
	}
	ft = tq
gL:
	if ft == 0 {
		a8 = aw
		goto x
	}
	tr = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	lN = base.I32_extend16_s(lM)
	if lN < 0 {
		goto gM
	}
	cp = lN >> 5
gN:
	if aw < cp {
		goto gO
	}
	fu = cp
gP:
	lO = cp - fu
	if lL < lO {
		goto gQ
	}
	bC = lO
gR:
	if bC < -1 {
		a8 = aw
		goto x
	}
	fv = ft + fu<<1
	if bC < 0 {
		goto gS
	}
	if bC == 0 {
		a8 = aw
		goto x
	}
	cr = fv
	fx = bC
	lW = aw
gT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if fx == 1 {
		goto ak
	}
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	if tt&-1024 != 55296 {
		goto ak
	}
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(cr)+2)))
	if tu&64512 != 56320 {
		goto ak
	}
	lX = 4
	lY = -2
gU:
	lZ = lW + 1
	l5 = fx + lY
	if l5 != 0 {
		cr = cr + lX
		fx = l5
		lW = lZ
		goto gT
	}
	a8 = lZ
x:
	if a8 != 1 {
		i = k
		goto b
	}
	l6 = 0
	tv = *(*int32)(unsafe.Add(a, uint32(a7)+8))
	fy = int32(*(*int16)(unsafe.Add(a, uint32(a7)+4)))
	if fy < l6 {
		goto gV
	}
	fz = fy >> 5
gW:
	if uint32(fz) <= uint32(l6) {
		bD = 65535
		goto I
	}
	tw = *(*int32)(unsafe.Add(a, uint32(a7)+16))
	if fy&2 != 0 {
		goto gX
	}
	fA = tw
gY:
	aG = int32(*(*uint16)(unsafe.Add(a, uint32(fA+0))))
	if aG&63488 != 55296 {
		bD = aG
		goto I
	}
	if aG&1024 == 0 {
		goto gZ
	}
	bD = aG
I:
	l8 = bD
g0:
	if l8 != r+9 {
		goto g1
	}
	l9 = r
g2:
	i = l9
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+1924)) = i
	fB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = fB
	ma = c + 12
	m.StepsLeft = b - 1
	tx = Fn8564(m, a9, ma, 4, c+20)
	a = m.M
	b = m.StepsLeft
	ty = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if base.B2i32(tx != 3)|base.B2i32(fB < ty) == fB {
		goto g3
	}
g4:
	cs = 0
	m.StepsLeft = b - 1
	s = Fn8848(m, cs, 8453086, a9, cs, l2)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cs)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	*(*int32)(unsafe.Add(a, uint32(c))) = 25871836
	tz = 25871552
	tA = m.G0
	q = tA - 144
	m.G0 = q
	tB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cs < tB {
		goto al
	}
	mb = q + 32
	base.MemoryFill(m, mb, int32(0), int32(112))
	tC = int32(*(*uint8)(unsafe.Add(a, _consts[101])))
	if tC != 0 {
		goto g5
	}
	mc = s
g6:
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(q)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, mc, q+12, c, l2)
	a = m.M
	b = m.StepsLeft
g7:
	md = *(*int32)(unsafe.Add(a, uint32(q)+36))
	if md != 0 {
		goto g8
	}
g9:
	fC = *(*int32)(unsafe.Add(a, uint32(q)+40))
	mf = 0
	if base.B2i32(fC == mf)|base.B2i32(fC == 25542640) == mf {
		goto ha
	}
hb:
	cu = *(*int32)(unsafe.Add(a, uint32(q)+48))
	mg = 0
	if base.B2i32(cu == 25542640)|base.B2i32(cu == mg)|base.B2i32(cu == q+52) == mg {
		goto hc
	}
hd:
	tG = *(*int32)(unsafe.Add(a, uint32(q)+128))
	if tG != 19700503 {
		goto al
	}
	tH = *(*int32)(unsafe.Add(a, uint32(q)+132))
	if tH != 19641227 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1062(m, q+32)
	a = m.M
	b = m.StepsLeft
al:
	m.G0 = q + 144
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if tI != 0 {
		goto he
	}
hf:
	tK = *(*int32)(unsafe.Add(a, uint32(c)+4))
	d = c - -64
	fD = 8539766
	tL = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(tL)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	m.StepsLeft = b - 1
	I = Fn1018(m, fD)
	a = m.M
	b = m.StepsLeft
	fE = 0
	m.StepsLeft = b - 1
	tM = Fn8754(m, d, I, I, fE, fE, fE)
	a = m.M
	b = m.StepsLeft
	fF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if tM != 0 {
		goto hg
	}
	if fF&4 == 0 {
		goto am
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mx = tZ - 4
	t0 = *(*int32)(unsafe.Add(a, uint32(mx)))
	my = t0 - 1
	*(*int32)(unsafe.Add(a, uint32(mx))) = my
	if my != 0 {
		goto am
	}
	t1 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mz = t1 - 4
	if mz == 25542640 {
		goto am
	}
	m.StepsLeft = b - 1
	Fn1062(m, mz)
	a = m.M
	b = m.StepsLeft
am:
	t2 = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(t2)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
aY:
	mA = 0
	m.StepsLeft = b - 1
	t3 = Fn8750(m, tK+2232, d, mA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	t4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if t4&4 == mA {
		goto an
	}
	t5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mB = t5 - 4
	t6 = *(*int32)(unsafe.Add(a, uint32(mB)))
	mC = t6 - 1
	*(*int32)(unsafe.Add(a, uint32(mB))) = mC
	if mC != 0 {
		goto an
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mD = t7 - 4
	if mD == 25542640 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, mD)
	a = m.M
	b = m.StepsLeft
an:
	t8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fJ = 8539756
	t9 = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(t9)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	m.StepsLeft = b - 1
	L = Fn1018(m, fJ)
	a = m.M
	b = m.StepsLeft
	fK = 0
	m.StepsLeft = b - 1
	ua = Fn8754(m, d, L, L, fK, fK, fK)
	a = m.M
	b = m.StepsLeft
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if ua != 0 {
		goto hh
	}
	if fL&4 == 0 {
		goto ao
	}
	un = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mU = un - 4
	uo = *(*int32)(unsafe.Add(a, uint32(mU)))
	mV = uo - 1
	*(*int32)(unsafe.Add(a, uint32(mU))) = mV
	if mV != 0 {
		goto ao
	}
	up = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mW = up - 4
	if mW == 25542640 {
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1062(m, mW)
	a = m.M
	b = m.StepsLeft
ao:
	uq = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(uq)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
aZ:
	mX = 0
	m.StepsLeft = b - 1
	ur = Fn8750(m, t8+2296, d, mX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	us = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if us&4 == mX {
		goto ap
	}
	ut = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mY = ut - 4
	uu = *(*int32)(unsafe.Add(a, uint32(mY)))
	mZ = uu - 1
	*(*int32)(unsafe.Add(a, uint32(mY))) = mZ
	if mZ != 0 {
		goto ap
	}
	uv = *(*int32)(unsafe.Add(a, uint32(d)+16))
	m0 = uv - 4
	if m0 == 25542640 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1062(m, m0)
	a = m.M
	b = m.StepsLeft
ap:
	uw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	fP = 8629913
	ux = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ux)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	m.StepsLeft = b - 1
	P = Fn1018(m, fP)
	a = m.M
	b = m.StepsLeft
	fQ = 0
	m.StepsLeft = b - 1
	uy = Fn8754(m, d, P, P, fQ, fQ, fQ)
	a = m.M
	b = m.StepsLeft
	fR = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if uy != 0 {
		goto hi
	}
	if fR&4 == 0 {
		goto aq
	}
	uL = *(*int32)(unsafe.Add(a, uint32(d)+16))
	nh = uL - 4
	uM = *(*int32)(unsafe.Add(a, uint32(nh)))
	ni = uM - 1
	*(*int32)(unsafe.Add(a, uint32(nh))) = ni
	if ni != 0 {
		goto aq
	}
	uN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	nj = uN - 4
	if nj == 25542640 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1062(m, nj)
	a = m.M
	b = m.StepsLeft
aq:
	uO = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(uO)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
a0:
	nk = 0
	m.StepsLeft = b - 1
	uP = Fn8750(m, uw+2360, d, nk)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	uQ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if uQ&4 == nk {
		goto ar
	}
	uR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	nl = uR - 4
	uS = *(*int32)(unsafe.Add(a, uint32(nl)))
	nm = uS - 1
	*(*int32)(unsafe.Add(a, uint32(nl))) = nm
	if nm != 0 {
		goto ar
	}
	uT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	nn = uT - 4
	if nn == 25542640 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn1062(m, nn)
	a = m.M
	b = m.StepsLeft
ar:
	uU = *(*int32)(unsafe.Add(a, uint32(c)+4))
	e = c - -64
	fV = 8539766
	uV = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(uV)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	m.StepsLeft = b - 1
	S = Fn1018(m, fV)
	a = m.M
	b = m.StepsLeft
	fW = 0
	m.StepsLeft = b - 1
	uW = Fn8754(m, e, S, S, fW, fW, fW)
	a = m.M
	b = m.StepsLeft
	fX = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if uW != 0 {
		goto hj
	}
	if fX&4 == 0 {
		goto as
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	nE = u9 - 4
	va = *(*int32)(unsafe.Add(a, uint32(nE)))
	nF = va - 1
	*(*int32)(unsafe.Add(a, uint32(nE))) = nF
	if nF != 0 {
		goto as
	}
	vb = *(*int32)(unsafe.Add(a, uint32(e)+16))
	nG = vb - 4
	if nG == 25542640 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn1062(m, nG)
	a = m.M
	b = m.StepsLeft
as:
	vc = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(vc)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
a1:
	nH = 0
	m.StepsLeft = b - 1
	vd = Fn8750(m, uU+2040, e, nH)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	ve = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if ve&4 == nH {
		goto at
	}
	vf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	nI = vf - 4
	vg = *(*int32)(unsafe.Add(a, uint32(nI)))
	nJ = vg - 1
	*(*int32)(unsafe.Add(a, uint32(nI))) = nJ
	if nJ != 0 {
		goto at
	}
	vh = *(*int32)(unsafe.Add(a, uint32(e)+16))
	nK = vh - 4
	if nK == 25542640 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn1062(m, nK)
	a = m.M
	b = m.StepsLeft
at:
	vi = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f1 = 8539756
	vj = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(vj)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	m.StepsLeft = b - 1
	V = Fn1018(m, f1)
	a = m.M
	b = m.StepsLeft
	f2 = 0
	m.StepsLeft = b - 1
	vk = Fn8754(m, e, V, V, f2, f2, f2)
	a = m.M
	b = m.StepsLeft
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if vk != 0 {
		goto hk
	}
	if f3&4 == 0 {
		goto au
	}
	vx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n1 = vx - 4
	vy = *(*int32)(unsafe.Add(a, uint32(n1)))
	n2 = vy - 1
	*(*int32)(unsafe.Add(a, uint32(n1))) = n2
	if n2 != 0 {
		goto au
	}
	vz = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n3 = vz - 4
	if n3 == 25542640 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn1062(m, n3)
	a = m.M
	b = m.StepsLeft
au:
	vA = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(vA)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
a2:
	n4 = 0
	m.StepsLeft = b - 1
	vB = Fn8750(m, vi+2104, e, n4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if vC&4 == n4 {
		goto av
	}
	vD = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n5 = vD - 4
	vE = *(*int32)(unsafe.Add(a, uint32(n5)))
	n6 = vE - 1
	*(*int32)(unsafe.Add(a, uint32(n5))) = n6
	if n6 != 0 {
		goto av
	}
	vF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	n7 = vF - 4
	if n7 == 25542640 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn1062(m, n7)
	a = m.M
	b = m.StepsLeft
av:
	vG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	f7 = 8629913
	vH = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(vH)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	m.StepsLeft = b - 1
	Y = Fn1018(m, f7)
	a = m.M
	b = m.StepsLeft
	f8 = 0
	m.StepsLeft = b - 1
	vI = Fn8754(m, e, Y, Y, f8, f8, f8)
	a = m.M
	b = m.StepsLeft
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if vI != 0 {
		goto hl
	}
	if f9&4 == 0 {
		goto aw
	}
	vV = *(*int32)(unsafe.Add(a, uint32(e)+16))
	oo = vV - 4
	vW = *(*int32)(unsafe.Add(a, uint32(oo)))
	op = vW - 1
	*(*int32)(unsafe.Add(a, uint32(oo))) = op
	if op != 0 {
		goto aw
	}
	vX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	oq = vX - 4
	if oq == 25542640 {
		goto aw
	}
	m.StepsLeft = b - 1
	Fn1062(m, oq)
	a = m.M
	b = m.StepsLeft
aw:
	vY = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(vY)
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = 0
a3:
	or = 0
	m.StepsLeft = b - 1
	vZ = Fn8750(m, vG+2168, e, or)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	v0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if v0&4 == or {
		goto J
	}
	v1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	os = v1 - 4
	v2 = *(*int32)(unsafe.Add(a, uint32(os)))
	ot = v2 - 1
	*(*int32)(unsafe.Add(a, uint32(os))) = ot
	if ot != 0 {
		goto J
	}
	v3 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ou = v3 - 4
	if ou == 25542640 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, ou)
	a = m.M
	b = m.StepsLeft
J:
	if s == 0 {
		goto c
	}
	ov = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if ov != 0 {
		goto hm
	}
hn:
	gd = *(*int32)(unsafe.Add(a, uint32(s)+8))
	ox = 0
	if base.B2i32(gd == ox)|base.B2i32(gd == 25542640) == ox {
		goto ho
	}
hp:
	cC = *(*int32)(unsafe.Add(a, uint32(s)+16))
	oy = 0
	if base.B2i32(cC == 25542640)|base.B2i32(cC == oy)|base.B2i32(cC == s+20) == oy {
		goto hq
	}
hr:
	oz = 0
	*(*int32)(unsafe.Add(a, uint32(s)+84)) = oz
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = oz
	v5 = *(*int32)(unsafe.Add(a, uint32(s)+96))
	if base.B2i32(s == 25542640)|base.B2i32(v5 != 19700503) != 0 {
		goto c
	}
	v6 = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if v6 != 19641227 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto c
U:
	goto aK
dz:
	m.StepsLeft = b - 1
	Fn1062(m, dK)
	a = m.M
	b = m.StepsLeft
	goto dA
dB:
	m.StepsLeft = b - 1
	Fn1062(m, dL)
	a = m.M
	b = m.StepsLeft
	goto dC
dD:
	wm = *(*int64)(unsafe.Add(a, uint32(be)+24))
	*(*int64)(unsafe.Add(a, uint32(aL)+24)) = wm
	wn = *(*int64)(unsafe.Add(a, uint32(be)+16))
	*(*int64)(unsafe.Add(a, uint32(aL)+16)) = wn
	wo = *(*int64)(unsafe.Add(a, uint32(be)+8))
	*(*int64)(unsafe.Add(a, uint32(aL)+8)) = wo
	wp = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(aL))) = wp
	goto U
dE:
	qq = *(*int32)(unsafe.Add(a, uint32(u)+28))
	qr = 2
	*(*uint8)(unsafe.Add(a, uint32(ac)+4)) = uint8(qr)
	*(*int32)(unsafe.Add(a, uint32(ac)+28)) = qq
	qs = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+4)) = uint8(qs)
	qt = *(*int32)(unsafe.Add(a, uint32(u)+13))
	*(*int32)(unsafe.Add(a, uint32(ac)+13)) = qt
	wl = *(*int64)(unsafe.Add(a, uint32(u)+5))
	*(*int64)(unsafe.Add(a, uint32(ac)+5)) = wl
	qu = *(*int32)(unsafe.Add(a, uint32(u)+17))
	*(*int32)(unsafe.Add(a, uint32(ac)+17)) = qu
	qv = int32(*(*uint16)(unsafe.Add(a, uint32(u)+21)))
	*(*uint16)(unsafe.Add(a, uint32(ac)+21)) = uint16(qv)
	qw = *(*int32)(unsafe.Add(a, uint32(u)+23))
	*(*int32)(unsafe.Add(a, uint32(ac)+23)) = qw
	goto aK
dF:
	m.StepsLeft = b - 1
	Fn1062(m, dM)
	a = m.M
	b = m.StepsLeft
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn1062(m, dN)
	a = m.M
	b = m.StepsLeft
	goto dI
ef:
	v7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+72)))
	if v7 == 0 {
		goto c
	}
	oA = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if oA == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, oA)
	a = m.M
	b = m.StepsLeft
	goto c
dK:
	qz = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if !(qz-bi <= aM) {
		iv = aM + bi
		*(*int32)(unsafe.Add(a, uint32(j)+52)) = iv
		qA = 0
		*(*uint8)(unsafe.Add(a, uint32(iv+dW))) = uint8(qA)
		f = j
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	f = j
	goto e
aM:
	ix = 0
	m.StepsLeft = b - 1
	qG = Fn8438(m, j, bi+15, ix, l2)
	a = m.M
	b = m.StepsLeft
	if qG == ix {
		f = j
		goto e
	}
	qH = *(*int32)(unsafe.Add(a, uint32(j)))
	qI = *(*int32)(unsafe.Add(a, uint32(j)+52))
	base.MemoryCopy(m, qH+qI, bh, aM)
	qJ = *(*int32)(unsafe.Add(a, uint32(j)+52))
	iy = qJ + aM
	*(*int32)(unsafe.Add(a, uint32(j)+52)) = iy
	qK = *(*int32)(unsafe.Add(a, uint32(j)))
	qL = 0
	*(*uint8)(unsafe.Add(a, uint32(qK+iy))) = uint8(qL)
	f = j
	goto e
X:
	d7 = d6
	goto aQ
aN:
	if an <= 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	d3 = Fn1061(m, an)
	a = m.M
	b = m.StepsLeft
	if d3 == 0 {
		goto a4
	}
	if dZ < 0 {
		goto a5
	}
	if bT < aN {
		goto hs
	}
	d4 = aN
ht:
	if d4 < an {
		goto hu
	}
	d5 = an
hv:
	if d5 == 0 {
		goto a5
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(f)))
	base.MemoryCopy(m, d3, qQ, d5)
a5:
	qR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	if qR == 0 {
		goto a6
	}
	iC = *(*int32)(unsafe.Add(a, uint32(f)))
	if iC == 25542640 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn1062(m, iC)
	a = m.M
	b = m.StepsLeft
a6:
	iD = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(iD)
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(f))) = d3
	d7 = iD
	goto aQ
dL:
	d1 = bT
	goto dM
dN:
	d2 = d1
	goto dO
a4:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	d6 = 0
	goto X
hs:
	d4 = bT
	goto ht
hu:
	d5 = d4
	goto hv
dP:
	iE = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = iE + 1
	qS = *(*int32)(unsafe.Add(a, uint32(f)))
	qT = 47
	*(*uint8)(unsafe.Add(a, uint32(iE+qS))) = uint8(qT)
	qU = *(*int32)(unsafe.Add(a, uint32(f)))
	qV = *(*int32)(unsafe.Add(a, uint32(f)+52))
	qW = 0
	*(*uint8)(unsafe.Add(a, uint32(qU+qV))) = uint8(qW)
	goto dQ
dR:
	iG = base.B2i32(-1 <= bU)
	goto dS
dT:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	g = f
	goto d
dU:
	m.StepsLeft = b - 1
	qY = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	G = qY
	goto dV
dW:
	qZ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(qZ-bj <= G) {
		iI = G + bj
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = iI
		q0 = 0
		*(*uint8)(unsafe.Add(a, uint32(iI+d9))) = uint8(q0)
		g = f
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	g = f
	goto d
aR:
	iK = 0
	m.StepsLeft = b - 1
	q6 = Fn8438(m, f, G+bj+1, iK, l2)
	a = m.M
	b = m.StepsLeft
	if q6 == iK {
		g = f
		goto d
	}
	if G != 0 {
		goto hw
	}
hx:
	q9 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	iL = q9 + G
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = iL
	ra = *(*int32)(unsafe.Add(a, uint32(f)))
	rb = 0
	*(*uint8)(unsafe.Add(a, uint32(ra+iL))) = uint8(rb)
	g = f
	goto d
hw:
	q7 = *(*int32)(unsafe.Add(a, uint32(f)))
	q8 = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, q7+q8, h, G)
	goto hx
Y:
	ek = ej
	goto aV
aS:
	if ao <= 0 {
		goto a7
	}
	m.StepsLeft = b - 1
	eg = Fn1061(m, ao)
	a = m.M
	b = m.StepsLeft
	if eg == 0 {
		goto a7
	}
	if ec < 0 {
		goto a8
	}
	if bV < aP {
		goto hy
	}
	eh = aP
hz:
	if eh < ao {
		goto hA
	}
	ei = ao
hB:
	if ei == 0 {
		goto a8
	}
	rg = *(*int32)(unsafe.Add(a, uint32(g)))
	base.MemoryCopy(m, eg, rg, ei)
a8:
	rh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if rh == 0 {
		goto a9
	}
	iP = *(*int32)(unsafe.Add(a, uint32(g)))
	if iP == 25542640 {
		goto a9
	}
	m.StepsLeft = b - 1
	Fn1062(m, iP)
	a = m.M
	b = m.StepsLeft
a9:
	iQ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(iQ)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(g))) = eg
	ek = iQ
	goto aV
dX:
	ee = bV
	goto dY
dZ:
	ef = ee
	goto d0
a7:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	ej = 0
	goto Y
hy:
	eh = bV
	goto hz
hA:
	ei = eh
	goto hB
d1:
	iR = *(*int32)(unsafe.Add(a, uint32(g)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = iR + 1
	ri = *(*int32)(unsafe.Add(a, uint32(g)))
	rj = 47
	*(*uint8)(unsafe.Add(a, uint32(iR+ri))) = uint8(rj)
	rk = *(*int32)(unsafe.Add(a, uint32(g)))
	rl = *(*int32)(unsafe.Add(a, uint32(g)+52))
	rm = 0
	*(*uint8)(unsafe.Add(a, uint32(rk+rl))) = uint8(rm)
	goto d2
d3:
	ro = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(ro-bl <= aR) {
		iT = aR + bl
		*(*int32)(unsafe.Add(a, uint32(g)+52)) = iT
		rp = 0
		*(*uint8)(unsafe.Add(a, uint32(iT+em))) = uint8(rp)
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 5
	goto f
aW:
	iV = 0
	m.StepsLeft = b - 1
	rw = Fn8438(m, g, bl+8, iV, l2)
	a = m.M
	b = m.StepsLeft
	if rw == iV {
		goto f
	}
	rx = *(*int32)(unsafe.Add(a, uint32(g)))
	ry = *(*int32)(unsafe.Add(a, uint32(g)+52))
	base.MemoryCopy(m, rx+ry, bk, aR)
	rz = *(*int32)(unsafe.Add(a, uint32(g)+52))
	iW = rz + aR
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = iW
	rA = *(*int32)(unsafe.Add(a, uint32(g)))
	rB = 0
	*(*uint8)(unsafe.Add(a, uint32(rA+iW))) = uint8(rB)
	goto f
d4:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto z
d5:
	m.StepsLeft = b - 1
	rF = Fn8850(m, l, eo, iX, l2)
	a = m.M
	b = m.StepsLeft
	rG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < rG {
		goto d7
	}
	iY = rF
	goto d6
d8:
	bW = iZ
hC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rH = *(*int32)(unsafe.Add(a, uint32(bW)+64))
	*(*int32)(unsafe.Add(a, uint32(bW)+64)) = rH - 1
	i0 = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if i0 != 0 {
		bW = i0
		goto hC
	}
	goto d9
ea:
	m.StepsLeft = b - 1
	Fn1062(m, ep)
	a = m.M
	b = m.StepsLeft
	goto eb
ec:
	m.StepsLeft = b - 1
	Fn1062(m, bX)
	a = m.M
	b = m.StepsLeft
	goto ed
ee:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	goto eg
ei:
	m.StepsLeft = b - 1
	sh = Fn8850(m, l, sd, i6, l2)
	a = m.M
	b = m.StepsLeft
	si = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < si {
		goto ek
	}
	i7 = sh
	goto ej
el:
	bY = i8
hD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sj = *(*int32)(unsafe.Add(a, uint32(bY)+64))
	*(*int32)(unsafe.Add(a, uint32(bY)+64)) = sj - 1
	i9 = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if i9 != 0 {
		bY = i9
		goto hD
	}
	goto em
en:
	m.StepsLeft = b - 1
	Fn1062(m, eq)
	a = m.M
	b = m.StepsLeft
	goto eo
ep:
	m.StepsLeft = b - 1
	Fn1062(m, bZ)
	a = m.M
	b = m.StepsLeft
	goto eq
er:
	so = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	sp = Fn8750(m, so+644, l0+4, 0)
	a = m.M
	b = m.StepsLeft
	goto es
et:
	sr = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	ss = Fn8750(m, sr+1092, l0+68, 0)
	a = m.M
	b = m.StepsLeft
	goto eu
ev:
	bm = l0 + 266
	goto ew
ex:
	aS = su
	goto ey
aa:
	jk = 2
	jl = -1
	goto eA
eB:
	r = 65535
	goto ab
eC:
	et = l0 + 1162
	goto eD
eE:
	b2 = sy
	goto eF
ac:
	jv = 2
	jw = -1
	goto eH
eI:
	ex = sB
	goto eJ
eK:
	ey = l0 + 1162
	goto eL
eM:
	if 1 == ex {
		bn = ay
		goto A
	}
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(ey+2))))
	if jA&64512 != 56320 {
		bn = ay
		goto A
	}
	jB = ay<<10 + jA - 56613888
	goto eN
eO:
	ez = l0 + 1226
	goto eP
eQ:
	b4 = sE
	goto eR
eS:
	eA = ap
	goto eT
eU:
	bo = jC
	goto eV
eW:
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(eB))))
	if jG == 0 {
		aU = ap
		goto q
	}
	b5 = eB
	jH = jG
	jI = ap
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jJ = b5 + 2
	jK = jI + 1
	if jH&64512 != 55296 {
		goto hF
	}
	sF = int32(*(*uint16)(unsafe.Add(a, uint32(b5)+2)))
	if sF&64512 == 56320 {
		goto hG
	}
	jL = jJ
hH:
	eC = jL
hI:
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(eC))))
	if jM != 0 {
		b5 = eC
		jH = jM
		jI = jK
		goto hE
	}
	aU = jK
	goto q
hF:
	eC = jJ
	goto hI
hG:
	jL = b5 + 4
	goto hH
ad:
	jO = 2
	jP = -1
	goto eY
eZ:
	eF = sI
	goto e0
e1:
	eG = l0 + 1226
	goto e2
e3:
	if 1 == eF {
		bp = az
		goto B
	}
	jT = int32(*(*uint16)(unsafe.Add(a, uint32(eG+2))))
	if jT&64512 != 56320 {
		bp = az
		goto B
	}
	jU = az<<10 + jT - 56613888
	goto e4
e5:
	eH = l0 + 1290
	goto e6
e7:
	b7 = sL
	goto e8
e9:
	eI = aq
	goto fa
fb:
	bq = jV
	goto fc
fd:
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(eJ))))
	if jZ == 0 {
		aW = aq
		goto r
	}
	b8 = eJ
	j0 = jZ
	j1 = aq
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j2 = b8 + 2
	j3 = j1 + 1
	if j0&64512 != 55296 {
		goto hK
	}
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+2)))
	if sM&64512 == 56320 {
		goto hL
	}
	j4 = j2
hM:
	eK = j4
hN:
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(eK))))
	if j5 != 0 {
		b8 = eK
		j0 = j5
		j1 = j3
		goto hJ
	}
	aW = j3
	goto r
hK:
	eK = j2
	goto hN
hL:
	j4 = b8 + 4
	goto hM
ae:
	j7 = 2
	j8 = -1
	goto ff
fg:
	eN = sP
	goto fh
fi:
	eO = l0 + 1290
	goto fj
fk:
	if 1 == eN {
		br = aA
		goto C
	}
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(eO+2))))
	if kc&64512 != 56320 {
		br = aA
		goto C
	}
	kd = aA<<10 + kc - 56613888
	goto fl
fm:
	eP = l0 + 1354
	goto fn
fo:
	ca = sS
	goto fp
fq:
	eQ = ar
	goto fr
fs:
	bs = ke
	goto ft
fu:
	ki = int32(*(*uint16)(unsafe.Add(a, uint32(eR))))
	if ki == 0 {
		aY = ar
		goto s
	}
	cb = eR
	kj = ki
	kk = ar
hO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kl = cb + 2
	km = kk + 1
	if kj&64512 != 55296 {
		goto hP
	}
	sT = int32(*(*uint16)(unsafe.Add(a, uint32(cb)+2)))
	if sT&64512 == 56320 {
		goto hQ
	}
	kn = kl
hR:
	eS = kn
hS:
	ko = int32(*(*uint16)(unsafe.Add(a, uint32(eS))))
	if ko != 0 {
		cb = eS
		kj = ko
		kk = km
		goto hO
	}
	aY = km
	goto s
hP:
	eS = kl
	goto hS
hQ:
	kn = cb + 4
	goto hR
af:
	kq = 2
	kr = -1
	goto fw
fx:
	eV = sW
	goto fy
fz:
	eW = l0 + 1354
	goto fA
fB:
	if 1 == eV {
		bt = aB
		goto D
	}
	kv = int32(*(*uint16)(unsafe.Add(a, uint32(eW+2))))
	if kv&64512 != 56320 {
		bt = aB
		goto D
	}
	kw = aB<<10 + kv - 56613888
	goto fC
fD:
	eX = l0 + 1418
	goto fE
fF:
	cd = sZ
	goto fG
fH:
	eY = as
	goto fI
fJ:
	bu = kx
	goto fK
fL:
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(eZ))))
	if kB == 0 {
		a0 = as
		goto t
	}
	ce = eZ
	kC = kB
	kD = as
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kE = ce + 2
	kF = kD + 1
	if kC&64512 != 55296 {
		goto hU
	}
	s0 = int32(*(*uint16)(unsafe.Add(a, uint32(ce)+2)))
	if s0&64512 == 56320 {
		goto hV
	}
	kG = kE
hW:
	e0 = kG
hX:
	kH = int32(*(*uint16)(unsafe.Add(a, uint32(e0))))
	if kH != 0 {
		ce = e0
		kC = kH
		kD = kF
		goto hT
	}
	a0 = kF
	goto t
hU:
	e0 = kE
	goto hX
hV:
	kG = ce + 4
	goto hW
ag:
	kJ = 2
	kK = -1
	goto fN
fO:
	e3 = s3
	goto fP
fQ:
	e4 = l0 + 1418
	goto fR
fS:
	if 1 == e3 {
		bv = aC
		goto E
	}
	kO = int32(*(*uint16)(unsafe.Add(a, uint32(e4+2))))
	if kO&64512 != 56320 {
		bv = aC
		goto E
	}
	kP = aC<<10 + kO - 56613888
	goto fT
fU:
	e5 = l0 + 1482
	goto fV
fW:
	cg = s6
	goto fX
fY:
	e6 = at
	goto fZ
f0:
	bw = kQ
	goto f1
f2:
	kU = int32(*(*uint16)(unsafe.Add(a, uint32(e7))))
	if kU == 0 {
		a2 = at
		goto u
	}
	ch = e7
	kV = kU
	kW = at
hY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kX = ch + 2
	kY = kW + 1
	if kV&64512 != 55296 {
		goto hZ
	}
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(ch)+2)))
	if s7&64512 == 56320 {
		goto h0
	}
	kZ = kX
h1:
	e8 = kZ
h2:
	k0 = int32(*(*uint16)(unsafe.Add(a, uint32(e8))))
	if k0 != 0 {
		ch = e8
		kV = k0
		kW = kY
		goto hY
	}
	a2 = kY
	goto u
hZ:
	e8 = kX
	goto h2
h0:
	kZ = ch + 4
	goto h1
ah:
	k2 = 2
	k3 = -1
	goto f4
f5:
	fb = ta
	goto f6
f7:
	fc = l0 + 1482
	goto f8
f9:
	if 1 == fb {
		bx = aD
		goto F
	}
	k7 = int32(*(*uint16)(unsafe.Add(a, uint32(fc+2))))
	if k7&64512 != 56320 {
		bx = aD
		goto F
	}
	k8 = aD<<10 + k7 - 56613888
	goto ga
gb:
	fd = l0 + 1546
	goto gc
gd:
	cj = td
	goto ge
gf:
	fe = au
	goto gg
gh:
	by = k9
	goto gi
gj:
	ld = int32(*(*uint16)(unsafe.Add(a, uint32(ff))))
	if ld == 0 {
		a4 = au
		goto v
	}
	ck = ff
	le = ld
	lf = au
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lg = ck + 2
	lh = lf + 1
	if le&64512 != 55296 {
		goto h4
	}
	te = int32(*(*uint16)(unsafe.Add(a, uint32(ck)+2)))
	if te&64512 == 56320 {
		goto h5
	}
	li = lg
h6:
	fg = li
h7:
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(fg))))
	if lj != 0 {
		ck = fg
		le = lj
		lf = lh
		goto h3
	}
	a4 = lh
	goto v
h4:
	fg = lg
	goto h7
h5:
	li = ck + 4
	goto h6
ai:
	ll = 2
	lm = -1
	goto gl
gm:
	fj = th
	goto gn
gp:
	fk = l0 + 1546
	goto gq
gr:
	if 1 == fj {
		bz = aE
		goto G
	}
	lq = int32(*(*uint16)(unsafe.Add(a, uint32(fk+2))))
	if lq&64512 != 56320 {
		bz = aE
		goto G
	}
	lr = aE<<10 + lq - 56613888
	goto gs
gt:
	fl = l0 + 1610
	goto gu
gv:
	cm = tk
	goto gw
gx:
	fm = av
	goto gy
gz:
	bA = ls
	goto gA
gB:
	lw = int32(*(*uint16)(unsafe.Add(a, uint32(fn))))
	if lw == 0 {
		a6 = av
		goto w
	}
	cn = fn
	lx = lw
	ly = av
h8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = cn + 2
	lA = ly + 1
	if lx&64512 != 55296 {
		goto h9
	}
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+2)))
	if tl&64512 == 56320 {
		goto ia
	}
	lB = lz
ib:
	fo = lB
ic:
	lC = int32(*(*uint16)(unsafe.Add(a, uint32(fo))))
	if lC != 0 {
		cn = fo
		lx = lC
		ly = lA
		goto h8
	}
	a6 = lA
	goto w
h9:
	fo = lz
	goto ic
ia:
	lB = cn + 4
	goto ib
aj:
	lE = 2
	lF = -1
	goto gD
gE:
	fr = to
	goto gF
gG:
	fs = l0 + 1610
	goto gH
gI:
	if 1 == fr {
		bB = aF
		goto H
	}
	lJ = int32(*(*uint16)(unsafe.Add(a, uint32(fs+2))))
	if lJ&64512 != 56320 {
		bB = aF
		goto H
	}
	lK = aF<<10 + lJ - 56613888
	goto gJ
gK:
	ft = l0 + 1674
	goto gL
gM:
	cp = tr
	goto gN
gO:
	fu = aw
	goto gP
gQ:
	bC = lL
	goto gR
gS:
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(fv))))
	if lP == 0 {
		a8 = aw
		goto x
	}
	cq = fv
	lQ = lP
	lR = aw
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lS = cq + 2
	lT = lR + 1
	if lQ&64512 != 55296 {
		goto ie
	}
	ts = int32(*(*uint16)(unsafe.Add(a, uint32(cq)+2)))
	if ts&64512 == 56320 {
		goto ig
	}
	lU = lS
ih:
	fw = lU
ii:
	lV = int32(*(*uint16)(unsafe.Add(a, uint32(fw))))
	if lV != 0 {
		cq = fw
		lQ = lV
		lR = lT
		goto id
	}
	a8 = lT
	goto x
ie:
	fw = lS
	goto ii
ig:
	lU = cq + 4
	goto ih
ak:
	lX = 2
	lY = -1
	goto gU
gV:
	fz = tv
	goto gW
gX:
	fA = l0 + 1674
	goto gY
gZ:
	if 1 == fz {
		bD = aG
		goto I
	}
	l7 = int32(*(*uint16)(unsafe.Add(a, uint32(fA+2))))
	if l7&64512 != 56320 {
		bD = aG
		goto I
	}
	l8 = aG<<10 + l7 - 56613888
	goto g0
g1:
	l9 = -1
	goto g2
g3:
	m.StepsLeft = b - 1
	Fn9309(m, l0, ma, l2)
	a = m.M
	b = m.StepsLeft
	goto g4
g5:
	m.StepsLeft = b - 1
	tD = Fn8850(m, s, tz, mb, l2)
	a = m.M
	b = m.StepsLeft
	tE = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < tE {
		goto g7
	}
	mc = tD
	goto g6
g8:
	ct = md
ij:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tF = *(*int32)(unsafe.Add(a, uint32(ct)+64))
	*(*int32)(unsafe.Add(a, uint32(ct)+64)) = tF - 1
	me = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	if me != 0 {
		ct = me
		goto ij
	}
	goto g9
ha:
	m.StepsLeft = b - 1
	Fn1062(m, fC)
	a = m.M
	b = m.StepsLeft
	goto hb
hc:
	m.StepsLeft = b - 1
	Fn1062(m, cu)
	a = m.M
	b = m.StepsLeft
	goto hd
he:
	tJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	if tJ != 0 {
		goto J
	}
	goto hf
hg:
	if 0 < I {
		goto ik
	}
	mw = fF
il:
	tX = mw&31 | I<<5
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(tX)
	goto aY
im:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	tY = mv | 65504
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(tY)
	goto aY
ik:
	tN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if fF&2 != 0 {
		goto in
	}
	fG = tN
io:
	mh = I & 7
	if mh == 0 {
		goto ip
	}
	fH = fD
	fI = fG
	mi = mh
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tO = int32(*(*uint8)(unsafe.Add(a, uint32(fH))))
	*(*uint16)(unsafe.Add(a, uint32(fI))) = uint16(tO)
	mj = fI + 2
	mk = 1
	ml = fH + mk
	mm = mi - mk
	if mm != 0 {
		fH = ml
		fI = mj
		mi = mm
		goto iq
	}
	mn = ml
	mo = mj
	mp = I & -8
ir:
	if 8 <= uint32(I) {
		goto is
	}
it:
	mv = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if 1023 < uint32(I) {
		goto im
	}
	mw = mv
	goto il
in:
	fG = d + 6
	goto io
ip:
	mn = fD
	mo = fG
	mp = I
	goto ir
is:
	J = mn
	K = mo
	mq = mp + 8
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(tP)
	mr = 2
	tQ = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	*(*uint16)(unsafe.Add(a, uint32(K+mr))) = uint16(tQ)
	ms = 4
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(J+mr))))
	*(*uint16)(unsafe.Add(a, uint32(K+ms))) = uint16(tR)
	mt = 6
	tS = int32(*(*uint8)(unsafe.Add(a, uint32(J+3))))
	*(*uint16)(unsafe.Add(a, uint32(K+mt))) = uint16(tS)
	cv = 8
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(J+ms))))
	*(*uint16)(unsafe.Add(a, uint32(K+cv))) = uint16(tT)
	tU = int32(*(*uint8)(unsafe.Add(a, uint32(J+5))))
	*(*uint16)(unsafe.Add(a, uint32(K+10))) = uint16(tU)
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(J+mt))))
	*(*uint16)(unsafe.Add(a, uint32(K+12))) = uint16(tV)
	tW = int32(*(*uint8)(unsafe.Add(a, uint32(J+7))))
	*(*uint16)(unsafe.Add(a, uint32(K+14))) = uint16(tW)
	mu = mq - cv
	if cv < mu {
		J = J + cv
		K = K + 16
		mq = mu
		goto iu
	}
	goto it
hh:
	if 0 < L {
		goto iv
	}
	mT = fL
iw:
	ul = mT&31 | L<<5
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ul)
	goto aZ
ix:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = L
	um = mS | 65504
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(um)
	goto aZ
iv:
	ub = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if fL&2 != 0 {
		goto iy
	}
	fM = ub
iz:
	mE = L & 7
	if mE == 0 {
		goto iA
	}
	fN = fJ
	fO = fM
	mF = mE
iB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uc = int32(*(*uint8)(unsafe.Add(a, uint32(fN))))
	*(*uint16)(unsafe.Add(a, uint32(fO))) = uint16(uc)
	mG = fO + 2
	mH = 1
	mI = fN + mH
	mJ = mF - mH
	if mJ != 0 {
		fN = mI
		fO = mG
		mF = mJ
		goto iB
	}
	mK = mI
	mL = mG
	mM = L & -8
iC:
	if 8 <= uint32(L) {
		goto iD
	}
iE:
	mS = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if 1023 < uint32(L) {
		goto ix
	}
	mT = mS
	goto iw
iy:
	fM = d + 6
	goto iz
iA:
	mK = fJ
	mL = fM
	mM = L
	goto iC
iD:
	N = mK
	O = mL
	mN = mM + 8
iF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ud = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(ud)
	mO = 2
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(N+1))))
	*(*uint16)(unsafe.Add(a, uint32(O+mO))) = uint16(ue)
	mP = 4
	uf = int32(*(*uint8)(unsafe.Add(a, uint32(N+mO))))
	*(*uint16)(unsafe.Add(a, uint32(O+mP))) = uint16(uf)
	mQ = 6
	ug = int32(*(*uint8)(unsafe.Add(a, uint32(N+3))))
	*(*uint16)(unsafe.Add(a, uint32(O+mQ))) = uint16(ug)
	cw = 8
	uh = int32(*(*uint8)(unsafe.Add(a, uint32(N+mP))))
	*(*uint16)(unsafe.Add(a, uint32(O+cw))) = uint16(uh)
	ui = int32(*(*uint8)(unsafe.Add(a, uint32(N+5))))
	*(*uint16)(unsafe.Add(a, uint32(O+10))) = uint16(ui)
	uj = int32(*(*uint8)(unsafe.Add(a, uint32(N+mQ))))
	*(*uint16)(unsafe.Add(a, uint32(O+12))) = uint16(uj)
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(N+7))))
	*(*uint16)(unsafe.Add(a, uint32(O+14))) = uint16(uk)
	mR = mN - cw
	if cw < mR {
		N = N + cw
		O = O + 16
		mN = mR
		goto iF
	}
	goto iE
hi:
	if 0 < P {
		goto iG
	}
	ng = fR
iH:
	uJ = ng&31 | P<<5
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(uJ)
	goto a0
iI:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = P
	uK = nf | 65504
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(uK)
	goto a0
iG:
	uz = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if fR&2 != 0 {
		goto iJ
	}
	fS = uz
iK:
	m1 = P & 7
	if m1 == 0 {
		goto iL
	}
	fT = fP
	fU = fS
	m2 = m1
iM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uA = int32(*(*uint8)(unsafe.Add(a, uint32(fT))))
	*(*uint16)(unsafe.Add(a, uint32(fU))) = uint16(uA)
	m3 = fU + 2
	m4 = 1
	m5 = fT + m4
	m6 = m2 - m4
	if m6 != 0 {
		fT = m5
		fU = m3
		m2 = m6
		goto iM
	}
	m7 = m5
	m8 = m3
	m9 = P & -8
iN:
	if 8 <= uint32(P) {
		goto iO
	}
iP:
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if 1023 < uint32(P) {
		goto iI
	}
	ng = nf
	goto iH
iJ:
	fS = d + 6
	goto iK
iL:
	m7 = fP
	m8 = fS
	m9 = P
	goto iN
iO:
	Q = m7
	R = m8
	na = m9 + 8
iQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(uB)
	nb = 2
	uC = int32(*(*uint8)(unsafe.Add(a, uint32(Q+1))))
	*(*uint16)(unsafe.Add(a, uint32(R+nb))) = uint16(uC)
	nc = 4
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(Q+nb))))
	*(*uint16)(unsafe.Add(a, uint32(R+nc))) = uint16(uD)
	nd = 6
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(Q+3))))
	*(*uint16)(unsafe.Add(a, uint32(R+nd))) = uint16(uE)
	cx = 8
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(Q+nc))))
	*(*uint16)(unsafe.Add(a, uint32(R+cx))) = uint16(uF)
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(Q+5))))
	*(*uint16)(unsafe.Add(a, uint32(R+10))) = uint16(uG)
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(Q+nd))))
	*(*uint16)(unsafe.Add(a, uint32(R+12))) = uint16(uH)
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(Q+7))))
	*(*uint16)(unsafe.Add(a, uint32(R+14))) = uint16(uI)
	ne = na - cx
	if cx < ne {
		Q = Q + cx
		R = R + 16
		na = ne
		goto iQ
	}
	goto iP
hj:
	if 0 < S {
		goto iR
	}
	nD = fX
iS:
	u7 = nD&31 | S<<5
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(u7)
	goto a1
iT:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = S
	u8 = nC | 65504
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(u8)
	goto a1
iR:
	uX = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if fX&2 != 0 {
		goto iU
	}
	fY = uX
iV:
	no = S & 7
	if no == 0 {
		goto iW
	}
	fZ = fV
	f0 = fY
	np = no
iX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(fZ))))
	*(*uint16)(unsafe.Add(a, uint32(f0))) = uint16(uY)
	nq = f0 + 2
	nr = 1
	ns = fZ + nr
	nt = np - nr
	if nt != 0 {
		fZ = ns
		f0 = nq
		np = nt
		goto iX
	}
	nu = ns
	nv = nq
	nw = S & -8
iY:
	if 8 <= uint32(S) {
		goto iZ
	}
i0:
	nC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if 1023 < uint32(S) {
		goto iT
	}
	nD = nC
	goto iS
iU:
	fY = e + 6
	goto iV
iW:
	nu = fV
	nv = fY
	nw = S
	goto iY
iZ:
	T = nu
	U = nv
	nx = nw + 8
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uZ = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint16)(unsafe.Add(a, uint32(U))) = uint16(uZ)
	ny = 2
	u0 = int32(*(*uint8)(unsafe.Add(a, uint32(T+1))))
	*(*uint16)(unsafe.Add(a, uint32(U+ny))) = uint16(u0)
	nz = 4
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(T+ny))))
	*(*uint16)(unsafe.Add(a, uint32(U+nz))) = uint16(u1)
	nA = 6
	u2 = int32(*(*uint8)(unsafe.Add(a, uint32(T+3))))
	*(*uint16)(unsafe.Add(a, uint32(U+nA))) = uint16(u2)
	cy = 8
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(T+nz))))
	*(*uint16)(unsafe.Add(a, uint32(U+cy))) = uint16(u3)
	u4 = int32(*(*uint8)(unsafe.Add(a, uint32(T+5))))
	*(*uint16)(unsafe.Add(a, uint32(U+10))) = uint16(u4)
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(T+nA))))
	*(*uint16)(unsafe.Add(a, uint32(U+12))) = uint16(u5)
	u6 = int32(*(*uint8)(unsafe.Add(a, uint32(T+7))))
	*(*uint16)(unsafe.Add(a, uint32(U+14))) = uint16(u6)
	nB = nx - cy
	if cy < nB {
		T = T + cy
		U = U + 16
		nx = nB
		goto i1
	}
	goto i0
hk:
	if 0 < V {
		goto i2
	}
	n0 = f3
i3:
	vv = n0&31 | V<<5
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(vv)
	goto a2
i4:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = V
	vw = nZ | 65504
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(vw)
	goto a2
i2:
	vl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f3&2 != 0 {
		goto i5
	}
	f4 = vl
i6:
	nL = V & 7
	if nL == 0 {
		goto i7
	}
	f5 = f1
	f6 = f4
	nM = nL
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vm = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	*(*uint16)(unsafe.Add(a, uint32(f6))) = uint16(vm)
	nN = f6 + 2
	nO = 1
	nP = f5 + nO
	nQ = nM - nO
	if nQ != 0 {
		f5 = nP
		f6 = nN
		nM = nQ
		goto i8
	}
	nR = nP
	nS = nN
	nT = V & -8
i9:
	if 8 <= uint32(V) {
		goto ja
	}
jb:
	nZ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if 1023 < uint32(V) {
		goto i4
	}
	n0 = nZ
	goto i3
i5:
	f4 = e + 6
	goto i6
i7:
	nR = f1
	nS = f4
	nT = V
	goto i9
ja:
	W = nR
	X = nS
	nU = nT + 8
jc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vn = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	*(*uint16)(unsafe.Add(a, uint32(X))) = uint16(vn)
	nV = 2
	vo = int32(*(*uint8)(unsafe.Add(a, uint32(W+1))))
	*(*uint16)(unsafe.Add(a, uint32(X+nV))) = uint16(vo)
	nW = 4
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(W+nV))))
	*(*uint16)(unsafe.Add(a, uint32(X+nW))) = uint16(vp)
	nX = 6
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(W+3))))
	*(*uint16)(unsafe.Add(a, uint32(X+nX))) = uint16(vq)
	cz = 8
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(W+nW))))
	*(*uint16)(unsafe.Add(a, uint32(X+cz))) = uint16(vr)
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(W+5))))
	*(*uint16)(unsafe.Add(a, uint32(X+10))) = uint16(vs)
	vt = int32(*(*uint8)(unsafe.Add(a, uint32(W+nX))))
	*(*uint16)(unsafe.Add(a, uint32(X+12))) = uint16(vt)
	vu = int32(*(*uint8)(unsafe.Add(a, uint32(W+7))))
	*(*uint16)(unsafe.Add(a, uint32(X+14))) = uint16(vu)
	nY = nU - cz
	if cz < nY {
		W = W + cz
		X = X + 16
		nU = nY
		goto jc
	}
	goto jb
hl:
	if 0 < Y {
		goto jd
	}
	on = f9
je:
	vT = on&31 | Y<<5
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(vT)
	goto a3
jf:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = Y
	vU = om | 65504
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(vU)
	goto a3
jd:
	vJ = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if f9&2 != 0 {
		goto jg
	}
	ga = vJ
jh:
	n8 = Y & 7
	if n8 == 0 {
		goto ji
	}
	gb = f7
	gc = ga
	n9 = n8
jj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(gb))))
	*(*uint16)(unsafe.Add(a, uint32(gc))) = uint16(vK)
	oa = gc + 2
	ob = 1
	oc = gb + ob
	od = n9 - ob
	if od != 0 {
		gb = oc
		gc = oa
		n9 = od
		goto jj
	}
	oe = oc
	of = oa
	og = Y & -8
jk:
	if 8 <= uint32(Y) {
		goto jl
	}
jm:
	om = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if 1023 < uint32(Y) {
		goto jf
	}
	on = om
	goto je
jg:
	ga = e + 6
	goto jh
ji:
	oe = f7
	of = ga
	og = Y
	goto jk
jl:
	Z = oe
	aa = of
	oh = og + 8
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vL = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(vL)
	oi = 2
	vM = int32(*(*uint8)(unsafe.Add(a, uint32(Z+1))))
	*(*uint16)(unsafe.Add(a, uint32(aa+oi))) = uint16(vM)
	oj = 4
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(Z+oi))))
	*(*uint16)(unsafe.Add(a, uint32(aa+oj))) = uint16(vN)
	ok = 6
	vO = int32(*(*uint8)(unsafe.Add(a, uint32(Z+3))))
	*(*uint16)(unsafe.Add(a, uint32(aa+ok))) = uint16(vO)
	cA = 8
	vP = int32(*(*uint8)(unsafe.Add(a, uint32(Z+oj))))
	*(*uint16)(unsafe.Add(a, uint32(aa+cA))) = uint16(vP)
	vQ = int32(*(*uint8)(unsafe.Add(a, uint32(Z+5))))
	*(*uint16)(unsafe.Add(a, uint32(aa+10))) = uint16(vQ)
	vR = int32(*(*uint8)(unsafe.Add(a, uint32(Z+ok))))
	*(*uint16)(unsafe.Add(a, uint32(aa+12))) = uint16(vR)
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(Z+7))))
	*(*uint16)(unsafe.Add(a, uint32(aa+14))) = uint16(vS)
	ol = oh - cA
	if cA < ol {
		Z = Z + cA
		aa = aa + 16
		oh = ol
		goto jn
	}
	goto jm
hm:
	cB = ov
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v4 = *(*int32)(unsafe.Add(a, uint32(cB)+64))
	*(*int32)(unsafe.Add(a, uint32(cB)+64)) = v4 - 1
	ow = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if ow != 0 {
		cB = ow
		goto jo
	}
	goto hn
ho:
	m.StepsLeft = b - 1
	Fn1062(m, gd)
	a = m.M
	b = m.StepsLeft
	goto hp
hq:
	m.StepsLeft = b - 1
	Fn1062(m, cC)
	a = m.M
	b = m.StepsLeft
	goto hr
di:
	cD = oB
jp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(cD)+64))
	*(*int32)(unsafe.Add(a, uint32(cD)+64)) = v8 - 1
	oC = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if oC != 0 {
		cD = oC
		goto jp
	}
	goto dj
dk:
	m.StepsLeft = b - 1
	Fn1062(m, ge)
	a = m.M
	b = m.StepsLeft
	goto dl
dm:
	m.StepsLeft = b - 1
	Fn1062(m, cE)
	a = m.M
	b = m.StepsLeft
	goto dn
do:
	cF = oG
jq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wb = *(*int32)(unsafe.Add(a, uint32(cF)+64))
	*(*int32)(unsafe.Add(a, uint32(cF)+64)) = wb - 1
	oH = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if oH != 0 {
		cF = oH
		goto jq
	}
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn1062(m, gf)
	a = m.M
	b = m.StepsLeft
	goto dr
ds:
	m.StepsLeft = b - 1
	Fn1062(m, cG)
	a = m.M
	b = m.StepsLeft
	goto dt
}
func Fn10175(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d0, rx, f, ry, rz, hq, d1, rA, rB, rC, rD, rE, rF, hr, o, hs int32
	var d2, d3, rG, ht, N, b3, aW, hu, hv, i, rH, hw, hx, bm, rI, b4 int32
	var hy, aX, d4, bn, rJ, hz, p, rK, b5, bo, hA, hB, hC, d5, b6, hD int32
	var hE, hF, d6, hG, bp, hH, rL, hI, hJ, hK, hL, d7, d8, hM, hN, hO int32
	var hP, rM, hQ, d9, hR, hS, ea, eb, hT, hU, hV, hW, rN, rO, rP, hX int32
	var ec, ed, ee, ef, hY, hZ, h0, r, rQ, rR, h1, rS, h2, rT, h3, h4 int32
	var an, rU, c, rV, B, eg, h5, h6, t, rW, aY, b7, eh, ao, h7, ei int32
	var b8, h8, h9, ia, ib, ej, rX, rY, rZ, ic, id, ie, ek, ig, el, ih int32
	var r0, b9, u, ii, ij, ik, il, em, im, in, io, ip, en, iq, ir, is int32
	var it, iu, eo, aZ, iv, ca, r1, r2, iw, ep, ix, bq, ap, cb, iy, r3 int32
	var iz, iA, aq, eq, iB, cc, iC, iD, aK, er, es, et, cd, iE, r4, iF int32
	var r5, r6, r7, ce, iG, iH, iI, iJ, iK, ar, r8, r9, iL, sa, eu, iM int32
	var iN, Q, ev, ew, sb, cf, sc, sd, iO, cg, se, sf, sg, O, br, a0 int32
	var iP, P, sh, iQ, a1, ch, ex, as, iR, ey, ci, iS, iT, iU, iV, ez int32
	var si, sj, sk, iW, iX, iY, eA, iZ, C, i0, i1, i2, i3, eB, i4, i5 int32
	var i6, i7, eC, i8, i9, ja, jb, jc, eD, a2, jd, cj, sl, sm, je, eE int32
	var jf, bs, at, ck, jg, sn, jh, ji, bt, jj, jk, jl, aL, eF, eG, eH int32
	var cl, jm, so, jn, sp, sq, sr, cm, jo, jp, jq, R, bu, jr, ss, cn int32
	var st, su, js, sv, sw, sx, S, eI, co, jt, sy, T, sz, ju, jv, eJ int32
	var jw, eK, jx, bv, sA, eL, sB, cp, jy, jz, eM, k, jA, eN, jB, jC int32
	var jD, U, sC, jE, a3, cq, eO, au, jF, eP, cr, jG, jH, jI, jJ, eQ int32
	var sD, sE, sF, jK, jL, jM, eR, jN, D, jO, jP, jQ, jR, eS, jS, jT int32
	var jU, jV, eT, jW, jX, jY, jZ, j0, eU, a4, j1, cs, sG, sH, j2, eV int32
	var j3, bw, av, ct, j4, sI, j5, j6, bx, j7, j8, j9, aM, eW, eX, eY int32
	var cu, ka, sJ, kb, sK, sL, sM, cv, kc, kd, ke, V, by, kf, sN, cw int32
	var sO, sP, kg, sQ, sR, sS, W, eZ, cx, kh, ki, e0, e1, cy, cz, e2 int32
	var bz, cA, sT, kj, aw, bA, sU, kk, kl, km, e3, e4, kn, ko, kp, kq int32
	var sV, kr, ks, e5, e6, sW, sX, X, kt, sY, h, sZ, ku, v, s0, kv int32
	var a5, cB, e7, ax, kw, e8, cC, kx, ky, kz, kA, e9, s1, s2, s3, kB int32
	var kC, kD, fa, kE, E, kF, kG, kH, kI, fb, kJ, kK, kL, kM, fc, kN int32
	var kO, kP, kQ, kR, fd, a6, kS, cD, s4, s5, kT, fe, kU, bB, ay, cE int32
	var kV, s6, kW, kX, bC, kY, kZ, k0, aN, ff, fg, fh, cF, k1, s7, k2 int32
	var s8, s9, ta, cG, k3, k4, k5, Y, bD, k6, tb, cH, tc, td, k7, te int32
	var tf, tg, Z, fi, cI, k8, k9, la, fj, lb, lc, cJ, ld, le, cK, fk int32
	var fl, lf, bE, l, lg, lh, li, aa, th, lj, a7, cL, fm, az, lk, fn int32
	var cM, ll, lm, ln, lo, fo, ti, tj, tk, lp, lq, lr, fp, ls, F, lt int32
	var lu, lv, lw, fq, lx, ly, lz, lA, fr, lB, lC, lD, lE, lF, fs, a8 int32
	var lG, cN, tl, tm, lH, ft, lI, bF, aA, cO, lJ, tn, lK, lL, bG, lM int32
	var lN, lO, aO, fu, fv, fw, cP, lP, to, lQ, tp, tq, tr, cQ, lR, lS int32
	var lT, ab, bH, lU, ts, cR, tt, tu, lV, tv, tw, tx, ac, fx, cS, lW int32
	var lX, lY, lZ, l5, l6, l7, l8, l9, a9, ma, fy, mb, ty, mc, fz, ba int32
	var md, me, fA, aP, mf, cT, mg, tz, mh, mi, mj, s, aB, aC, mk, bI int32
	var ad, ml, mm, fB, mn, j, fC, ae, tA, mo, bb, cU, fD, aD, mp, fE int32
	var cV, mq, mr, ms, mt, fF, tB, tC, tD, mu, mv, mw, fG, mx, G, my int32
	var mz, mA, mB, fH, mC, mD, mE, mF, fI, mG, mH, mI, mJ, mK, fJ, bc int32
	var mL, cW, tE, tF, mM, fK, mN, bJ, aE, cX, mO, tG, mP, mQ, bK, mR int32
	var mS, mT, aQ, fL, fM, fN, cY, mU, tH, mV, tI, tJ, tK, cZ, mW, mX int32
	var mY, af, bL, mZ, tL, c0, tM, tN, m0, tO, tP, tQ, ag, fO, c1, m1 int32
	var m2, m3, c2, c3, bM, m4, m5, fP, m6, fQ, m7, bN, fR, tR, fS, m8 int32
	var m9, tS, tT, tU, tV, tW, na, nb, fT, nc, nd, ne, nf, ng, c4, nh int32
	var ni, fU, nj, nk, nl, nm, tX, fV, tY, tZ, t0, t1, t2, aR, fW, t3 int32
	var nn, fX, no, c5, bO, np, fY, bP, nq, nr, fZ, n, f0, ns, nt, nu int32
	var ah, t4, nv, bd, c6, f1, aF, nw, f2, c7, nx, ny, nz, nA, f3, t5 int32
	var t6, t7, nB, nC, nD, f4, nE, H, nF, nG, nH, nI, f5, nJ, nK, nL int32
	var nM, f6, nN, nO, nP, nQ, nR, f7, be, nS, c8, t8, t9, nT, f8, nU int32
	var bQ, aG, c9, nV, ua, nW, nX, bR, nY, nZ, n0, aS, f9, ga, gb, da int32
	var n1, ub, n2, uc, ud, ue, db, n3, n4, n5, ai, bS, n6, uf, dc, ug int32
	var uh, n7, ui, uj, uk, aj, gc, dd, n8, ul, de, aT, bf, df, dg, dh int32
	var di, n9, gd, oa, um, un, ob, oc, od, uo, oe, of, up, og, dj, oh int32
	var oi, ge, oj, ok, ol, om, uq, gf, ur, on, us, ut, uu, uv, oo, uw int32
	var gg, ux, dk, op, y, oq, or, uy, aH, gh, uz, os, uA, bg, uB, ot int32
	var uC, bT, uD, ou, uE, dl, gi, ov, gj, ow, uF, dm, ox, uG, dn, uH int32
	var gk, gl, gm, oy, uI, K, uJ, do, oz, uK, z, uL, g, dp, uM, oA int32
	var dq, gn, gp, oB, uN, gq, uO, bU, uP, uQ, dr, gr, oC, A, gs, ds int32
	var uR, uS, uT, oD, dt, uU, uV, gt, uW, uX, oE, uY, uZ, oF, u0, oG int32
	var u1, oH, oI, u2, bV, u3, gu, ak, u4, gv, oJ, bh, gw, oK, oL, bW int32
	var oM, u5, oN, oO, bX, gx, gy, oP, u6, u7, oQ, oR, oS, oT, oU, oV int32
	var u8, oW, oX, u9, bY, oY, va, q, vb, d, vc, oZ, gz, vd, ve, o0 int32
	var e, vf, o1, o2, al, vg, du, o3, o4, dv, o5, vh, o6, o7, L, o8 int32
	var dw, vi, o9, pa, gA, aI, pb, pc, vj, bZ, pd, pe, vk, gB, vl, vm int32
	var pf, gC, pg, dx, gD, ph, pi, pj, gE, dy, pk, vn, pl, pm, dz, bi int32
	var dA, gF, gG, pn, gH, gI, J, po, pp, b0, pq, vo, vp, vq, vr, pr int32
	var vs, ps, vt, pt, vu, aJ, pu, vv, vw, vx, pv, pw, vy, px, py, vz int32
	var pz, dB, gJ, pA, pB, pC, pD, vA, gK, dC, vB, pE, pF, vC, pG, dD int32
	var pH, pI, gL, pJ, pK, pL, pM, vD, dE, vE, pN, gM, dF, vF, pO, pP int32
	var vG, pQ, dG, pR, pS, gN, pT, pU, pV, pW, vH, vI, aU, bj, gO, pX int32
	var vJ, vK, pY, pZ, p0, vL, p1, p2, vM, p3, dH, gP, p4, p5, p6, p7 int32
	var vN, gQ, p8, dI, vO, p9, qa, vP, qb, dJ, qc, qd, gR, qe, qf, qg int32
	var qh, vQ, dK, vR, qi, gS, dL, vS, qj, qk, vT, ql, dM, qm, qn, gT int32
	var qo, qp, qq, qr, vU, vV, qs, vW, qt, dN, gU, gV, qu, vX, gW, vY int32
	var b1, qv, dO, vZ, v0, qw, v1, qx, v2, qy, qz, v3, qA, dP, gX, gY int32
	var qB, v4, gZ, v5, b2, qC, dQ, v6, v7, qD, v8, qE, v9, qF, g0, dR int32
	var wa, wb, wc, qG, dS, wd, we, g1, wf, wg, qH, wh, wi, qI, wj, qJ int32
	var wk, qK, wl, qL, g2, wm, am, g3, g4, g5, qM, g6, g7, wn, wo, g8 int32
	var wp, wq, wr, ws, wt, wu, wv, qN, ww, wx, qO, wy, qP, wz, qQ, wA int32
	var qR, wB, w, qS, wC, wD, wE, dT, wF, wG, dU, wH, g9, qT, wI, qU int32
	var dV, qV, wJ, wK, ha, qW, wL, hb, qX, hc, qY, wM, qZ, q0, bk, hd int32
	var q1, wN, he, q2, wO, q3, hf, hg, hh, q4, q5, q6, hi, q7, hj, q8 int32
	var dW, wP, wQ, q9, wR, ra, wS, rb, dX, wT, wU, rc, wV, rd, wW, re int32
	var rf, wX, wY, wZ, w0, x, I, w1, w2, rg, w3, rh, w4, ri, bl int32
	var w5, w6, w7, w8, w9, xa, xb, xc, xd, xe, xf, xg, rj, rk, rl, hk int64
	var rm, hl, rn, ro, rp, dY, hm, xh, rq, dZ, xi, xj, xk, aV, hn, ho int64
	var rr, hp, rs, rt, ru, rv, rw int64
	var xl float64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = rM, rN, rW, sh, sB, sC, sV, sW, s0, th, tA, tX, t4, uq, uz, u8
	_, _, _, _, _, _, _ = vA, vD, vH, vN, vQ, vU, w0
	d0 = 0
	rx = m.G0
	f = rx - 144
	m.G0 = f
	base.MemoryFill(m, l3, d0, int32(72))
	ry = *(*int32)(unsafe.Add(a, uint32(l4)))
	if d0 < ry {
		bl = f
		goto z
	}
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+168))
	if rz != 0 {
		goto S
	}
	m.StepsLeft = b - 1
	hq = Fn1061(m, 2436)
	a = m.M
	b = m.StepsLeft
	if hq == 0 {
		goto bu
	}
	m.StepsLeft = b - 1
	d1 = Fn9310(m, hq, l0+128, l4)
	a = m.M
	b = m.StepsLeft
	rA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if rA <= 0 {
		goto bv
	}
	rB = *(*int32)(unsafe.Add(a, uint32(d1)))
	rC = *(*int32)(unsafe.Add(a, uint32(rB)+4))
	m.StepsLeft = b - 1
	m.T0[rC].(func(*base.Module, int32))(m, d1)
	a = m.M
	b = m.StepsLeft
S:
	m.StepsLeft = b - 1
	Fn10176(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn10177(m, l0, l4)
	a = m.M
	b = m.StepsLeft
	rD = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < rD {
		bl = f
		goto z
	}
	if l2 != 0 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = l2
	rF = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(rF)
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25837860
	hr = 0
	m.StepsLeft = b - 1
	o = Fn8750(m, f+16, l1, hr)
	a = m.M
	b = m.StepsLeft
	hs = *(*int32)(unsafe.Add(a, uint32(o)+8))
	d2 = int32(*(*int16)(unsafe.Add(a, uint32(f)+20)))
	if d2 < hr {
		goto by
	}
	d3 = d2 >> 5
bz:
	if d3 == 0 {
		goto bA
	}
	rG = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+84)) = uint16(rG)
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 25837860
	if d3 <= 0 {
		goto T
	}
	ht = o + 6
	N = 0
	b3 = hs
	aW = d2
bB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = base.I32_extend16_s(aW)
	hv = hu >> 5
	if hu < 0 {
		goto bC
	}
	i = hv
bD:
	if i <= N {
		goto bE
	}
	if uint32(i) <= uint32(N) {
		goto bF
	}
	rH = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aW&2 != 0 {
		goto bG
	}
	hw = rH
bH:
	hx = N<<1 + hw
	bm = int32(*(*uint16)(unsafe.Add(a, uint32(hx))))
	if 256 <= uint32(bm) {
		goto bI
	}
	if bm == 59 {
		goto U
	}
	rI = int32(*(*uint8)(unsafe.Add(a, uint32(bm)+uint32(_consts[102]))))
	if rI&4 != 0 {
		goto U
	}
	p = N
h:
	rK = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if aW&2 != 0 {
		goto bJ
	}
	b5 = rK
bK:
	if p < 0 {
		goto bL
	}
	if p < i {
		goto bM
	}
	bo = i
bN:
	if bo < i {
		goto bO
	}
	hA = i
bP:
	hB = 0
	if hB <= bo {
		goto bQ
	}
	hC = hB
bR:
	d5 = hC
	b6 = i - bo
bS:
	hD = i - d5
	if b6 < hD {
		goto bT
	}
	hE = hD
bU:
	hF = 0
	if hF <= b6 {
		goto bV
	}
	d6 = hF
bW:
	if d6 <= 0 {
		goto aN
	}
	hG = 1
	bp = d5 << (uint(hG) % 32)
	hH = d6 << (uint(hG) % 32)
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rL = int32(*(*uint16)(unsafe.Add(a, uint32(bp+b5))))
	if rL != 59 {
		goto bY
	}
	if bp != -2 {
		goto bZ
	}
aN:
	if p == i {
		goto T
	}
	if p < i {
		goto b0
	}
	hK = i
b1:
	hL = 0
	if hL <= p {
		goto b2
	}
	d7 = hL
b3:
	d8 = i - p
	hM = i - d7
	if d8 < hM {
		goto b4
	}
	hN = hM
b5:
	hO = 0
	if hO <= d8 {
		goto b6
	}
	hP = hO
b7:
	m.StepsLeft = b - 1
	rM = Fn8749(m, f+80, b5, d7, hP)
	a = m.M
	b = m.StepsLeft
T:
	h0 = 0
	m.StepsLeft = b - 1
	r = Fn8750(m, o, f+80, h0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+80)) = 25837860
	rQ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+84)))
	if rQ&4 == h0 {
		goto V
	}
	rR = *(*int32)(unsafe.Add(a, uint32(f)+96))
	h1 = rR - 4
	rS = *(*int32)(unsafe.Add(a, uint32(h1)))
	h2 = rS - 1
	*(*int32)(unsafe.Add(a, uint32(h1))) = h2
	if h2 != 0 {
		goto V
	}
	rT = *(*int32)(unsafe.Add(a, uint32(f)+96))
	h3 = rT - 4
	if h3 == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, h3)
	a = m.M
	b = m.StepsLeft
V:
	h4 = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	an = base.I32_extend16_s(h4)
	if h4&1 != 0 {
		X = an
		goto q
	}
	rU = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if an&2 != 0 {
		goto b8
	}
	c = rU
b9:
	rV = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if an < 0 {
		goto ca
	}
	B = an >> 5
cb:
	eg = B & (B>>31 ^ -1)
	if eg < B {
		goto cc
	}
	h5 = B
cd:
	h6 = 0
	if h6 <= eg {
		goto ce
	}
	t = h6
cf:
	rW = 25896448
	if base.B2i32(c == 0)|base.B2i32(t < -1) != 0 {
		goto a
	}
	if t&-1 < 0 {
		goto cg
	}
	el = 0
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ih = el + 2
	r0 = int32(*(*uint16)(unsafe.Add(a, uint32(el)+uint32(_consts[103]))))
	if r0 != 0 {
		el = ih
		goto ch
	}
	b9 = (ih - 2) >> 1
	if b9 == 0 {
		br = c
		goto A
	}
	u = int32(*(*uint16)(unsafe.Add(a, _consts[103])))
	if base.B2i32(u&-2048 == 55296)|base.B2i32(b9 != 1) == 0 {
		goto ci
	}
	aq = b9 << 1
	if t < 0 {
		goto cj
	}
	if t < b9 {
		goto a
	}
	iM = t << 1
	if iM == aq-2 {
		goto a
	}
	iN = c + iM
	Q = c
	ev = c + aq
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ew = Q + 2
	sb = int32(*(*uint16)(unsafe.Add(a, uint32(Q))))
	if sb != u {
		goto W
	}
	if aq != 2 {
		goto cl
	}
	cg = ew
cm:
	if base.B2i32(u&64512 != 56320)|base.B2i32(c == Q) == 0 {
		goto cn
	}
co:
	if cg == iN {
		O = Q
		goto j
	}
	sf = int32(*(*uint16)(unsafe.Add(a, uint32(cg-2))))
	if sf&-1024 != 55296 {
		O = Q
		goto j
	}
	sg = int32(*(*uint16)(unsafe.Add(a, uint32(cg))))
	if sg&64512 != 56320 {
		O = Q
		goto j
	}
W:
	if ew != iN-aq+2 {
		Q = ew
		ev = ev + 2
		goto ck
	}
a:
	O = 0
j:
	a0 = O
I:
	if a0 == 0 {
		X = an
		goto q
	}
	iP = 1
	P = (a0 - c) >> (uint(iP) % 32)
	switch P + iP {
	case 0:
		X = an
		goto q
	case 1:
		goto cp
	default:
	}
	jt = P - 1
	if uint32(B) <= uint32(jt) {
		X = an
		goto q
	}
	sy = int32(*(*uint16)(unsafe.Add(a, uint32(c+jt<<1))))
	if sy != 59 {
		X = an
		goto q
	}
	T = int32(*(*int16)(unsafe.Add(a, uint32(r)+4)))
	if P < 0 {
		goto cq
	}
	ju = *(*int32)(unsafe.Add(a, uint32(r)+8))
	jv = T >> 5
	if T < 0 {
		goto cr
	}
	eJ = jv
cs:
	if P < eJ {
		goto ct
	}
	jw = eJ
cu:
	eK = ju
	jx = jv
	bv = jw
cv:
	if T&1 != 0 {
		goto cw
	}
	sA = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if T&2 != 0 {
		goto cx
	}
	eL = sA
cy:
	sB = base.B2i32(T < 0)
	if T < 0 {
		goto cz
	}
	cp = T >> 5
cA:
	if bv < cp {
		goto cB
	}
	jy = cp
cC:
	jz = 0
	if jz <= bv {
		goto cD
	}
	eM = jz
cE:
	k = eL + eM<<1
	if T < 0 {
		goto cF
	}
	jA = jx
cG:
	eN = jA - bv
	jB = cp - eM
	if eN < jB {
		goto cH
	}
	jC = jB
cI:
	jD = 0
	if jD <= eN {
		goto cJ
	}
	U = jD
cK:
	sC = 25896482
	jE = 2
	if base.B2i32(k == 0)|base.B2i32(U < -1) != 0 {
		goto b
	}
	if U&jE < 0 {
		goto cL
	}
	D = int32(*(*uint16)(unsafe.Add(a, _consts[104])))
	if base.B2i32(D&-2048 == 55296)|1 == 0 {
		goto cM
	}
	bx = 4
	if U < 0 {
		goto cN
	}
	if U < jE {
		goto b
	}
	kd = U << 1
	if kd == 2 {
		goto b
	}
	ke = k + kd
	V = k
	by = k + bx
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = V + 2
	sN = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	if sN != D {
		goto X
	}
	cw = 2
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sO = int32(*(*uint16)(unsafe.Add(a, uint32(V+cw))))
	sP = int32(*(*uint16)(unsafe.Add(a, uint32(cw)+uint32(_consts[104]))))
	if sO != sP {
		goto X
	}
	kg = cw + 2
	if bx != kg {
		cw = kg
		goto cP
	}
	if base.B2i32(D&64512 != 56320)|base.B2i32(k == V) == 0 {
		goto cQ
	}
cR:
	if by == ke {
		W = V
		goto k
	}
	sR = int32(*(*uint16)(unsafe.Add(a, uint32(by-2))))
	if sR&-1024 != 55296 {
		W = V
		goto k
	}
	sS = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	if sS&64512 != 56320 {
		W = V
		goto k
	}
X:
	if kf != ke-bx+2 {
		V = kf
		by = by + 2
		goto cO
	}
b:
	W = 0
k:
	cx = W
aO:
	if cx != 0 {
		goto cS
	}
	kh = -1
cT:
	ki = kh
cU:
	e0 = ki
cV:
	if e0 != -1 {
		e1 = e0
		goto cW
	}
cX:
	e1 = B - 1
cW:
	cy = P + 16
	if uint32(cy) < uint32(B) {
		goto cY
	}
	cz = cy
cZ:
	if uint32(B) <= uint32(cy) {
		aw = cz
		goto J
	}
	e2 = P<<1 + c + 32
	bz = cy
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(e2))))
	if uint32(cA) <= 255 {
		goto c1
	}
	if uint32((cA-8234)&65535) < 65508 {
		goto c2
	}
	if 24 <= uint32((cA-8208)&65535) {
		goto aP
	}
	aw = bz
J:
	m.StepsLeft = b - 1
	bA = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if bA != 0 {
		goto c3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	x = f
	I = o
i:
	*(*int32)(unsafe.Add(a, uint32(I))) = 25837860
	w1 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+20)))
	if w1&4 == 0 {
		bl = x
		goto z
	}
	w2 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	rg = w2 - 4
	w3 = *(*int32)(unsafe.Add(a, uint32(rg)))
	rh = w3 - 1
	*(*int32)(unsafe.Add(a, uint32(rg))) = rh
	if rh != 0 {
		bl = x
		goto z
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(I)+16))
	ri = w4 - 4
	if ri == 25542640 {
		bl = x
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, ri)
	a = m.M
	b = m.StepsLeft
	bl = x
z:
	m.G0 = bl + 144
	m.StepsLeft = b
	return
bu:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	goto S
bv:
	*(*int32)(unsafe.Add(a, uint32(l0)+168)) = d1
	goto S
bw:
	rE = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = rE + 1
	goto bx
by:
	d3 = hs
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	x = f
	I = o
	goto i
bC:
	i = b3
	goto bD
bE:
	p = N
	goto h
bF:
	p = N
	goto h
U:
	b4 = N + 1
	if i <= b4 {
		p = i
		goto h
	}
	if uint32(b4) < uint32(i) {
		goto c4
	}
	hy = b4
c5:
	aX = b4
	d4 = hx + 2
c6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(i) <= uint32(aX) {
		p = hy
		goto h
	}
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(d4))))
	if uint32(bn) <= 255 {
		goto c7
	}
	if 27 < uint32((bn-8206)&65535) {
		goto c8
	}
	if uint32((bn-8232)&65535) <= 65511 {
		goto Y
	}
	p = aX
	goto h
bG:
	hw = ht
	goto bH
bI:
	if 27 < uint32((bm-8206)&65535) {
		goto c9
	}
	if uint32((bm-8232)&65535) < 65512 {
		goto U
	}
	p = N
	goto h
c9:
	p = N
	goto h
c4:
	hy = i
	goto c5
da:
	p = i
	goto h
Y:
	hz = aX + 1
	if i != hz {
		aX = hz
		d4 = d4 + 2
		goto c6
	}
	goto da
c7:
	if bn == 59 {
		goto Y
	}
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+uint32(_consts[102]))))
	if rJ&4 != 0 {
		goto Y
	}
	p = aX
	goto h
c8:
	p = aX
	goto h
bJ:
	b5 = ht
	goto bK
bZ:
	hQ = bp >> 1
	if i <= hQ {
		goto db
	}
	d9 = hQ + 1
	if p != d9 {
		goto dc
	}
	hX = b3
	ec = aW
dd:
	ed = d9
	ee = hX
	ef = ec
	hY = base.I32_extend16_s(ec) >> 5
de:
	if base.I32_extend16_s(ef) < 0 {
		goto df
	}
	hZ = hY
dg:
	if ed < hZ {
		N = ed
		b3 = ee
		aW = ef
		goto bB
	}
	goto T
bL:
	d5 = i >> 31 & i
	b6 = i
	goto bS
bM:
	bo = p
	goto bN
bO:
	hA = bo
	goto bP
bQ:
	hC = hA
	goto bR
bT:
	hE = b6
	goto bU
bV:
	d6 = hE
	goto bW
bY:
	hI = 2
	hJ = hH - hI
	if hJ != 0 {
		bp = bp + hI
		hH = hJ
		goto bX
	}
	goto aN
b0:
	hK = p
	goto b1
b2:
	d7 = hK
	goto b3
b4:
	hN = d8
	goto b5
b6:
	hP = hN
	goto b7
db:
	ed = p
	ee = b3
	ef = aW
	hY = hv
	goto de
dc:
	if p < i {
		goto dh
	}
	hR = i
di:
	hS = 0
	if hS <= p {
		goto dj
	}
	ea = hS
dk:
	eb = d9 - p
	hT = i - ea
	if eb < hT {
		goto dl
	}
	hU = hT
dm:
	hV = 0
	if hV <= eb {
		goto dn
	}
	hW = hV
do:
	m.StepsLeft = b - 1
	rN = Fn8749(m, f+80, b5, ea, hW)
	a = m.M
	b = m.StepsLeft
	rO = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	rP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hX = rP
	ec = rO
	goto dd
dh:
	hR = p
	goto di
dj:
	ea = hR
	goto dk
dl:
	hU = eb
	goto dm
dn:
	hW = hU
	goto do
df:
	hZ = ee
	goto dg
q:
	kt = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = kt
	if X&1 != 0 {
		goto Z
	}
	sY = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if X&2 != 0 {
		goto dp
	}
	h = sY
dq:
	sZ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ku = base.I32_extend16_s(X)
	if ku < 0 {
		goto dr
	}
	v = ku >> 5
ds:
	s0 = 25896482
	kv = 2
	if base.B2i32(h == 0)|base.B2i32(v < -1) != 0 {
		goto c
	}
	if v&kv < 0 {
		goto dt
	}
	E = int32(*(*uint16)(unsafe.Add(a, _consts[104])))
	if base.B2i32(E&-2048 == 55296)|1 == 0 {
		goto du
	}
	bC = 4
	if v < 0 {
		goto dv
	}
	if v < kv {
		goto c
	}
	k4 = v << 1
	if k4 == 2 {
		goto c
	}
	k5 = h + k4
	Y = h
	bD = h + bC
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k6 = Y + 2
	tb = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	if tb != E {
		goto aa
	}
	cH = 2
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tc = int32(*(*uint16)(unsafe.Add(a, uint32(Y+cH))))
	td = int32(*(*uint16)(unsafe.Add(a, uint32(cH)+uint32(_consts[104]))))
	if tc != td {
		goto aa
	}
	k7 = cH + 2
	if bC != k7 {
		cH = k7
		goto dx
	}
	if base.B2i32(E&64512 != 56320)|base.B2i32(h == Y) == 0 {
		goto dy
	}
dz:
	if bD == k5 {
		Z = Y
		goto l
	}
	tf = int32(*(*uint16)(unsafe.Add(a, uint32(bD-2))))
	if tf&-1024 != 55296 {
		Z = Y
		goto l
	}
	tg = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if tg&64512 != 56320 {
		Z = Y
		goto l
	}
aa:
	if k6 != k5-bC+2 {
		Y = k6
		bD = bD + 2
		goto dw
	}
c:
	Z = 0
l:
	cI = Z
aQ:
	if cI == 0 {
		goto Z
	}
	k8 = cI - h
	if k8 == -2 {
		goto Z
	}
	k9 = 8
	la = k8
	fj = 1
dA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = fj
	lb = la >> 1
	if -1 <= lb {
		goto dB
	}
	cK = v
	fk = v >> 31 & v
dC:
	fl = k9 + 4
	lf = 1
	bE = fj + lf
	l = h + fk<<(uint(lf)%32)
	lg = v - fk
	if cK < lg {
		goto dD
	}
	lh = lg
dE:
	li = 0
	if li <= cK {
		goto dF
	}
	aa = li
dG:
	th = 25896482
	lj = 2
	if base.B2i32(l == 0)|base.B2i32(aa < -1) != 0 {
		goto d
	}
	if aa&lj < 0 {
		goto dH
	}
	F = int32(*(*uint16)(unsafe.Add(a, _consts[104])))
	if base.B2i32(F&-2048 == 55296)|1 == 0 {
		goto dI
	}
	bG = 4
	if aa < 0 {
		goto dJ
	}
	if aa < lj {
		goto d
	}
	lS = aa << 1
	if lS == 2 {
		goto d
	}
	lT = l + lS
	ab = l
	bH = l + bG
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lU = ab + 2
	ts = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	if ts != F {
		goto ab
	}
	cR = 2
dL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tt = int32(*(*uint16)(unsafe.Add(a, uint32(ab+cR))))
	tu = int32(*(*uint16)(unsafe.Add(a, uint32(cR)+uint32(_consts[104]))))
	if tt != tu {
		goto ab
	}
	lV = cR + 2
	if bG != lV {
		cR = lV
		goto dL
	}
	if base.B2i32(F&64512 != 56320)|base.B2i32(l == ab) == 0 {
		goto dM
	}
dN:
	if bH == lT {
		ac = ab
		goto m
	}
	tw = int32(*(*uint16)(unsafe.Add(a, uint32(bH-2))))
	if tw&-1024 != 55296 {
		ac = ab
		goto m
	}
	tx = int32(*(*uint16)(unsafe.Add(a, uint32(bH))))
	if tx&64512 != 56320 {
		ac = ab
		goto m
	}
ab:
	if lU != lT-bG+2 {
		ab = lU
		bH = bH + 2
		goto dK
	}
d:
	ac = 0
m:
	cS = ac
aR:
	if cS == 0 {
		goto dO
	}
	lW = cS - h
	if lW != -2 {
		k9 = fl
		la = lW
		fj = bE
		goto dA
	}
dO:
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = bE
	lY = bE - 1
	if fl != 0 {
		lZ = fl
		l5 = lY
		l6 = bE
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = 25542640
	l8 = lY
	l9 = bE
	a9 = l0 + 112
dP:
	ma = -1
	if l8 < ma {
		ba = l9
		goto aT
	}
	fy = 0
	mb = ma
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ty = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(ty+fy))) = 0
	mc = mb + 1
	fz = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if mc < fz {
		fy = fy + 4
		mb = mc
		goto dQ
	}
	if fz != 0 {
		ba = fz
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	x = f
	I = o
	goto i
b8:
	c = r + 6
	goto b9
ca:
	B = rV
	goto cb
cc:
	h5 = eg
	goto cd
ce:
	t = h5
	goto cf
A:
	a0 = br
	goto I
cg:
	aY = int32(*(*uint16)(unsafe.Add(a, _consts[103])))
	if aY == 0 {
		br = c
		goto A
	}
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	eh = int32(*(*uint16)(unsafe.Add(a, _consts[105])))
	if eh|base.B2i32(aY&63488 == 55296) == 0 {
		goto dR
	}
	if b7&65535 == 0 {
		goto a
	}
	ao = c
	h7 = b7
dS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ei = ao + 2
	if h7&65535 != aY {
		goto ac
	}
	if eh != 0 {
		goto dT
	}
	ej = ei
dU:
	if base.B2i32(aY&64512 != 56320)|base.B2i32(c == ao) == 0 {
		goto dV
	}
dW:
	rY = int32(*(*uint16)(unsafe.Add(a, uint32(ej-2))))
	if rY&64512 != 55296 {
		O = ao
		goto j
	}
	rZ = int32(*(*uint16)(unsafe.Add(a, uint32(ej))))
	if rZ&64512 != 56320 {
		O = ao
		goto j
	}
ac:
	ic = int32(*(*uint16)(unsafe.Add(a, uint32(ei))))
	if ic != 0 {
		ao = ei
		h7 = ic
		goto dS
	}
	goto a
dX:
	id = c
	ie = b7
dY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ie&65535 == 0 {
		goto a
	}
	ek = id + 2
	ig = int32(*(*uint16)(unsafe.Add(a, uint32(ek))))
	if ig != aY {
		id = ek
		ie = ig
		goto dY
	}
	O = ek
	goto j
dR:
	if b7&65535 != aY {
		goto dX
	}
	br = c
	goto A
dT:
	b8 = 2
	h8 = eh
dZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h9 = int32(*(*uint16)(unsafe.Add(a, uint32(ao+b8))))
	if h9 == 0 {
		goto a
	}
	if h9 != h8&65535 {
		goto ac
	}
	ia = b8 + 2
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+uint32(_consts[105]))))
	if ib != 0 {
		b8 = ia
		h8 = ib
		goto dZ
	}
	ej = ao + ia
	goto dU
dV:
	rX = int32(*(*uint16)(unsafe.Add(a, uint32(ao-2))))
	if rX&64512 == 55296 {
		goto ac
	}
	goto dW
ci:
	if t < 0 {
		goto d0
	}
	if t == 0 {
		goto a
	}
	cb = c
	iy = t << 1
d1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r3 = int32(*(*uint16)(unsafe.Add(a, uint32(cb))))
	if u == r3 {
		br = cb
		goto A
	}
	iz = 2
	iA = iy - iz
	if iA != 0 {
		cb = cb + iz
		iy = iA
		goto d1
	}
	goto a
d0:
	if u&63488 != 55296 {
		goto d2
	}
	in = 0
	if c == in {
		ap = in
		goto r
	}
	io = 0
	ip = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ip == io {
		ap = io
		goto r
	}
	en = c + 2
	if ip == u {
		goto d3
	}
	is = 0
	it = int32(*(*uint16)(unsafe.Add(a, uint32(en))))
	if it == is {
		ap = is
		goto r
	}
	iu = it
	eo = u & 56320
d4:
	aZ = c
	iv = iu
	ca = en
d5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iv != u {
		goto aU
	}
	if eo == 55296 {
		goto d6
	}
	if eo != 56320 {
		ap = ca
		goto r
	}
	r1 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ))))
	if r1&64512 == 55296 {
		goto aU
	}
	ap = ca
r:
	a0 = ap
	goto I
B:
	ap = bq
	goto r
d2:
	ii = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if ii == u {
		bq = c
		goto B
	}
	ij = c
	ik = ii
d7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	il = 0
	if ik == il {
		ap = il
		goto r
	}
	em = ij + 2
	im = int32(*(*uint16)(unsafe.Add(a, uint32(em))))
	if im != u {
		ij = em
		ik = im
		goto d7
	}
	bq = em
	goto B
d3:
	iq = 55296
	if u&56320 != iq {
		bq = c
		goto B
	}
	ir = int32(*(*uint16)(unsafe.Add(a, uint32(en))))
	if ir&64512 == 56320 {
		iu = ir
		eo = iq
		goto d4
	}
	bq = c
	goto B
d8:
	ap = 0
	goto r
aV:
	ix = 2
	if ep != 0 {
		aZ = aZ + ix
		iv = ep
		ca = ca + ix
		goto d5
	}
	goto d8
d6:
	iw = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+4))))
	if iw&64512 == 56320 {
		ep = iw
		goto aV
	}
	bq = aZ + 2
	goto B
aU:
	r2 = int32(*(*uint16)(unsafe.Add(a, uint32(aZ+4))))
	ep = r2
	goto aV
cj:
	eq = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if eq == 0 {
		goto a
	}
	iB = 2
	cc = c + iB
	if aq != iB {
		goto d9
	}
	if eq == u {
		goto ea
	}
	iH = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	if iH != 0 {
		iJ = iH
		goto aW
	}
	goto a
d9:
	iC = c + aq
	iD = eq
	aK = c
	er = cc
	es = iC
	et = iC - 2
eb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iD&65535 != u {
		goto ad
	}
	cd = 2
ec:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iE = int32(*(*uint16)(unsafe.Add(a, uint32(aK+cd))))
	if iE == 0 {
		goto a
	}
	r4 = int32(*(*uint16)(unsafe.Add(a, uint32(cd)+uint32(_consts[103]))))
	if iE != r4 {
		goto ad
	}
	iF = cd + 2
	if aq != iF {
		cd = iF
		goto ec
	}
	if base.B2i32(c == aK)|base.B2i32(u&64512 != 56320) == 0 {
		goto ed
	}
ee:
	r6 = int32(*(*uint16)(unsafe.Add(a, uint32(et))))
	if r6&64512 != 55296 {
		O = aK
		goto j
	}
	r7 = int32(*(*uint16)(unsafe.Add(a, uint32(es))))
	if r7&64512 != 56320 {
		O = aK
		goto j
	}
ad:
	ce = 2
	iG = int32(*(*uint16)(unsafe.Add(a, uint32(er))))
	if iG != 0 {
		iD = iG
		aK = aK + ce
		er = er + ce
		es = es + ce
		et = et + ce
		goto eb
	}
	goto a
ed:
	r5 = int32(*(*uint16)(unsafe.Add(a, uint32(aK-2))))
	if r5&64512 == 55296 {
		goto ad
	}
	goto ee
aW:
	iK = iJ
	ar = cc
ef:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iK&65535 != u {
		goto aX
	}
	if base.B2i32(u&64512 != 56320) == 0 {
		goto eg
	}
eh:
	r9 = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if r9&64512 != 55296 {
		goto ei
	}
	iL = int32(*(*uint16)(unsafe.Add(a, uint32(ar+2))))
	if iL&64512 == 56320 {
		eu = iL
		goto aY
	}
	a0 = ar
	goto I
ej:
	iI = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	if iI&64512 != 56320 {
		O = c
		goto j
	}
	iJ = iI
	goto aW
ea:
	if u&64512 == 55296 {
		goto ej
	}
	br = c
	goto A
aY:
	if eu&65535 != 0 {
		iK = eu
		ar = ar + 2
		goto ef
	}
	goto a
aX:
	sa = int32(*(*uint16)(unsafe.Add(a, uint32(ar+2))))
	eu = sa
	goto aY
eg:
	r8 = int32(*(*uint16)(unsafe.Add(a, uint32(ar-2))))
	if r8&64512 == 55296 {
		goto aX
	}
	goto eh
ei:
	a0 = ar
	goto I
cl:
	cf = 2
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sc = int32(*(*uint16)(unsafe.Add(a, uint32(Q+cf))))
	sd = int32(*(*uint16)(unsafe.Add(a, uint32(cf)+uint32(_consts[103]))))
	if sc != sd {
		goto W
	}
	iO = cf + 2
	if aq != iO {
		cf = iO
		goto ek
	}
	cg = ev
	goto cm
cn:
	se = int32(*(*uint16)(unsafe.Add(a, uint32(Q-2))))
	if se&64512 == 55296 {
		goto W
	}
	goto co
cp:
	sh = 25896482
	iQ = 2
	if base.B2i32(c == 0)|base.B2i32(t < -1) != 0 {
		goto e
	}
	if t&iQ < 0 {
		goto el
	}
	C = int32(*(*uint16)(unsafe.Add(a, _consts[104])))
	if base.B2i32(C&-2048 == 55296)|1 == 0 {
		goto em
	}
	bt = 4
	if t < 0 {
		goto en
	}
	if t < iQ {
		goto e
	}
	jp = t << 1
	if jp == 2 {
		goto e
	}
	jq = c + jp
	R = c
	bu = c + bt
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = R + 2
	ss = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	if ss != C {
		goto ae
	}
	cn = 2
ep:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	st = int32(*(*uint16)(unsafe.Add(a, uint32(R+cn))))
	su = int32(*(*uint16)(unsafe.Add(a, uint32(cn)+uint32(_consts[104]))))
	if st != su {
		goto ae
	}
	js = cn + 2
	if bt != js {
		cn = js
		goto ep
	}
	if base.B2i32(C&64512 != 56320)|base.B2i32(c == R) == 0 {
		goto eq
	}
er:
	if bu == jq {
		S = R
		goto n
	}
	sw = int32(*(*uint16)(unsafe.Add(a, uint32(bu-2))))
	if sw&-1024 != 55296 {
		S = R
		goto n
	}
	sx = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if sx&64512 != 56320 {
		S = R
		goto n
	}
ae:
	if jr != jq-bt+2 {
		R = jr
		bu = bu + 2
		goto eo
	}
e:
	S = 0
n:
	co = S
aZ:
	if co == 0 {
		goto cX
	}
	e0 = (co - c) >> 1
	goto cV
af:
	co = eI
	goto aZ
el:
	a1 = int32(*(*uint16)(unsafe.Add(a, _consts[104])))
	if a1 == 0 {
		eI = c
		goto af
	}
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	ex = int32(*(*uint16)(unsafe.Add(a, _consts[106])))
	if ex|base.B2i32(a1&63488 == 55296) == 0 {
		goto es
	}
	if ch&65535 == 0 {
		goto e
	}
	as = c
	iR = ch
et:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ey = as + 2
	if iR&65535 != a1 {
		goto ag
	}
	if ex != 0 {
		goto eu
	}
	ez = ey
ev:
	if base.B2i32(a1&64512 != 56320)|base.B2i32(c == as) == 0 {
		goto ew
	}
ex:
	sj = int32(*(*uint16)(unsafe.Add(a, uint32(ez-2))))
	if sj&64512 != 55296 {
		S = as
		goto n
	}
	sk = int32(*(*uint16)(unsafe.Add(a, uint32(ez))))
	if sk&64512 != 56320 {
		S = as
		goto n
	}
ag:
	iW = int32(*(*uint16)(unsafe.Add(a, uint32(ey))))
	if iW != 0 {
		as = ey
		iR = iW
		goto et
	}
	goto e
ey:
	iX = c
	iY = ch
ez:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if iY&65535 == 0 {
		goto e
	}
	eA = iX + 2
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(eA))))
	if iZ != a1 {
		iX = eA
		iY = iZ
		goto ez
	}
	S = eA
	goto n
es:
	if ch&65535 != a1 {
		goto ey
	}
	eI = c
	goto af
eu:
	ci = 2
	iS = ex
eA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = int32(*(*uint16)(unsafe.Add(a, uint32(as+ci))))
	if iT == 0 {
		goto e
	}
	if iT != iS&65535 {
		goto ag
	}
	iU = ci + 2
	iV = int32(*(*uint16)(unsafe.Add(a, uint32(ci)+uint32(_consts[106]))))
	if iV != 0 {
		ci = iU
		iS = iV
		goto eA
	}
	ez = as + iU
	goto ev
ew:
	si = int32(*(*uint16)(unsafe.Add(a, uint32(as-2))))
	if si&64512 == 55296 {
		goto ag
	}
	goto ex
em:
	if t < 0 {
		goto eB
	}
	if t == 0 {
		goto e
	}
	ck = c
	jg = t << 1
eC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sn = int32(*(*uint16)(unsafe.Add(a, uint32(ck))))
	if C == sn {
		eI = ck
		goto af
	}
	jh = 2
	ji = jg - jh
	if ji != 0 {
		ck = ck + jh
		jg = ji
		goto eC
	}
	goto e
eB:
	if C&63488 != 55296 {
		goto eD
	}
	i5 = 0
	if c == i5 {
		at = i5
		goto s
	}
	i6 = 0
	i7 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if i7 == i6 {
		at = i6
		goto s
	}
	eC = c + 2
	if i7 == C {
		goto eE
	}
	ja = 0
	jb = int32(*(*uint16)(unsafe.Add(a, uint32(eC))))
	if jb == ja {
		at = ja
		goto s
	}
	jc = jb
	eD = C & 56320
eF:
	a2 = c
	jd = jc
	cj = eC
eG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jd != C {
		goto a0
	}
	if eD == 55296 {
		goto eH
	}
	if eD != 56320 {
		at = cj
		goto s
	}
	sl = int32(*(*uint16)(unsafe.Add(a, uint32(a2))))
	if sl&64512 == 55296 {
		goto a0
	}
	at = cj
s:
	co = at
	goto aZ
C:
	at = bs
	goto s
eD:
	i0 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if i0 == C {
		bs = c
		goto C
	}
	i1 = c
	i2 = i0
eI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = 0
	if i2 == i3 {
		at = i3
		goto s
	}
	eB = i1 + 2
	i4 = int32(*(*uint16)(unsafe.Add(a, uint32(eB))))
	if i4 != C {
		i1 = eB
		i2 = i4
		goto eI
	}
	bs = eB
	goto C
eE:
	i8 = 55296
	if C&56320 != i8 {
		bs = c
		goto C
	}
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(eC))))
	if i9&64512 == 56320 {
		jc = i9
		eD = i8
		goto eF
	}
	bs = c
	goto C
eJ:
	at = 0
	goto s
a1:
	jf = 2
	if eE != 0 {
		a2 = a2 + jf
		jd = eE
		cj = cj + jf
		goto eG
	}
	goto eJ
eH:
	je = int32(*(*uint16)(unsafe.Add(a, uint32(a2+4))))
	if je&64512 == 56320 {
		eE = je
		goto a1
	}
	bs = a2 + 2
	goto C
a0:
	sm = int32(*(*uint16)(unsafe.Add(a, uint32(a2+4))))
	eE = sm
	goto a1
en:
	jj = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if jj == 0 {
		goto e
	}
	jk = c + bt
	jl = jj
	aL = c
	eF = c + 2
	eG = jk
	eH = jk - 2
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jl&65535 != C {
		goto ah
	}
	cl = 2
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = int32(*(*uint16)(unsafe.Add(a, uint32(aL+cl))))
	if jm == 0 {
		goto e
	}
	so = int32(*(*uint16)(unsafe.Add(a, uint32(cl)+uint32(_consts[104]))))
	if jm != so {
		goto ah
	}
	jn = cl + 2
	if bt != jn {
		cl = jn
		goto eL
	}
	if base.B2i32(c == aL)|base.B2i32(C&64512 != 56320) == 0 {
		goto eM
	}
eN:
	sq = int32(*(*uint16)(unsafe.Add(a, uint32(eH))))
	if sq&64512 != 55296 {
		S = aL
		goto n
	}
	sr = int32(*(*uint16)(unsafe.Add(a, uint32(eG))))
	if sr&64512 != 56320 {
		S = aL
		goto n
	}
ah:
	cm = 2
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(eF))))
	if jo != 0 {
		jl = jo
		aL = aL + cm
		eF = eF + cm
		eG = eG + cm
		eH = eH + cm
		goto eK
	}
	goto e
eM:
	sp = int32(*(*uint16)(unsafe.Add(a, uint32(aL-2))))
	if sp&64512 == 55296 {
		goto ah
	}
	goto eN
eq:
	sv = int32(*(*uint16)(unsafe.Add(a, uint32(R-2))))
	if sv&64512 == 55296 {
		goto ae
	}
	goto er
cq:
	sz = *(*int32)(unsafe.Add(a, uint32(r)+8))
	eK = sz
	jx = T >> 5
	bv = 0
	goto cv
cr:
	eJ = ju
	goto cs
ct:
	jw = P
	goto cu
cw:
	ki = -1
	goto cU
cx:
	eL = r + 6
	goto cy
cz:
	cp = eK
	goto cA
cB:
	jy = bv
	goto cC
cD:
	eM = jy
	goto cE
cF:
	jA = eK
	goto cG
cH:
	jC = eN
	goto cI
cJ:
	U = jC
	goto cK
ai:
	cx = eZ
	goto aO
cL:
	a3 = int32(*(*uint16)(unsafe.Add(a, _consts[104])))
	if a3 == 0 {
		eZ = k
		goto ai
	}
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	eO = int32(*(*uint16)(unsafe.Add(a, _consts[106])))
	if eO|base.B2i32(a3&63488 == 55296) == 0 {
		goto eO
	}
	if cq&65535 == 0 {
		goto b
	}
	au = k
	jF = cq
eP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eP = au + 2
	if jF&65535 != a3 {
		goto aj
	}
	if eO != 0 {
		goto eQ
	}
	eQ = eP
eR:
	if base.B2i32(a3&64512 != 56320)|base.B2i32(k == au) == 0 {
		goto eS
	}
eT:
	sE = int32(*(*uint16)(unsafe.Add(a, uint32(eQ-2))))
	if sE&64512 != 55296 {
		W = au
		goto k
	}
	sF = int32(*(*uint16)(unsafe.Add(a, uint32(eQ))))
	if sF&64512 != 56320 {
		W = au
		goto k
	}
aj:
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(eP))))
	if jK != 0 {
		au = eP
		jF = jK
		goto eP
	}
	goto b
eU:
	jL = k
	jM = cq
eV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if jM&65535 == 0 {
		goto b
	}
	eR = jL + 2
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(eR))))
	if jN != a3 {
		jL = eR
		jM = jN
		goto eV
	}
	W = eR
	goto k
eO:
	if cq&65535 != a3 {
		goto eU
	}
	eZ = k
	goto ai
eQ:
	cr = 2
	jG = eO
eW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(au+cr))))
	if jH == 0 {
		goto b
	}
	if jH != jG&65535 {
		goto aj
	}
	jI = cr + 2
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32(cr)+uint32(_consts[106]))))
	if jJ != 0 {
		cr = jI
		jG = jJ
		goto eW
	}
	eQ = au + jI
	goto eR
eS:
	sD = int32(*(*uint16)(unsafe.Add(a, uint32(au-2))))
	if sD&64512 == 55296 {
		goto aj
	}
	goto eT
cM:
	if U < 0 {
		goto eX
	}
	if U == 0 {
		goto b
	}
	ct = k
	j4 = U << 1
eY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sI = int32(*(*uint16)(unsafe.Add(a, uint32(ct))))
	if D == sI {
		eZ = ct
		goto ai
	}
	j5 = 2
	j6 = j4 - j5
	if j6 != 0 {
		ct = ct + j5
		j4 = j6
		goto eY
	}
	goto b
eX:
	if D&63488 != 55296 {
		goto eZ
	}
	jT = 0
	if k == jT {
		av = jT
		goto t
	}
	jU = 0
	jV = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if jV == jU {
		av = jU
		goto t
	}
	eT = k + 2
	if jV == D {
		goto e0
	}
	jY = 0
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(eT))))
	if jZ == jY {
		av = jY
		goto t
	}
	j0 = jZ
	eU = D & 56320
e1:
	a4 = k
	j1 = j0
	cs = eT
e2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j1 != D {
		goto a2
	}
	if eU == 55296 {
		goto e3
	}
	if eU != 56320 {
		av = cs
		goto t
	}
	sG = int32(*(*uint16)(unsafe.Add(a, uint32(a4))))
	if sG&64512 == 55296 {
		goto a2
	}
	av = cs
t:
	cx = av
	goto aO
D:
	av = bw
	goto t
eZ:
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if jO == D {
		bw = k
		goto D
	}
	jP = k
	jQ = jO
e4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = 0
	if jQ == jR {
		av = jR
		goto t
	}
	eS = jP + 2
	jS = int32(*(*uint16)(unsafe.Add(a, uint32(eS))))
	if jS != D {
		jP = eS
		jQ = jS
		goto e4
	}
	bw = eS
	goto D
e0:
	jW = 55296
	if D&56320 != jW {
		bw = k
		goto D
	}
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(eT))))
	if jX&64512 == 56320 {
		j0 = jX
		eU = jW
		goto e1
	}
	bw = k
	goto D
e5:
	av = 0
	goto t
a3:
	j3 = 2
	if eV != 0 {
		a4 = a4 + j3
		j1 = eV
		cs = cs + j3
		goto e2
	}
	goto e5
e3:
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(a4+4))))
	if j2&64512 == 56320 {
		eV = j2
		goto a3
	}
	bw = a4 + 2
	goto D
a2:
	sH = int32(*(*uint16)(unsafe.Add(a, uint32(a4+4))))
	eV = sH
	goto a3
cN:
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if j7 == 0 {
		goto b
	}
	j8 = k + bx
	j9 = j7
	aM = k
	eW = k + 2
	eX = j8
	eY = j8 - 2
e6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j9&65535 != D {
		goto ak
	}
	cu = 2
e7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(aM+cu))))
	if ka == 0 {
		goto b
	}
	sJ = int32(*(*uint16)(unsafe.Add(a, uint32(cu)+uint32(_consts[104]))))
	if ka != sJ {
		goto ak
	}
	kb = cu + 2
	if bx != kb {
		cu = kb
		goto e7
	}
	if base.B2i32(k == aM)|base.B2i32(D&64512 != 56320) == 0 {
		goto e8
	}
e9:
	sL = int32(*(*uint16)(unsafe.Add(a, uint32(eY))))
	if sL&64512 != 55296 {
		W = aM
		goto k
	}
	sM = int32(*(*uint16)(unsafe.Add(a, uint32(eX))))
	if sM&64512 != 56320 {
		W = aM
		goto k
	}
ak:
	cv = 2
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(eW))))
	if kc != 0 {
		j9 = kc
		aM = aM + cv
		eW = eW + cv
		eX = eX + cv
		eY = eY + cv
		goto e6
	}
	goto b
e8:
	sK = int32(*(*uint16)(unsafe.Add(a, uint32(aM-2))))
	if sK&64512 == 55296 {
		goto ak
	}
	goto e9
cQ:
	sQ = int32(*(*uint16)(unsafe.Add(a, uint32(V-2))))
	if sQ&64512 == 55296 {
		goto X
	}
	goto cR
cS:
	kh = (cx - eL) >> 1
	goto cT
cY:
	cz = B
	goto cZ
fa:
	aw = cz
	goto J
aP:
	kj = bz + 1
	if cz != kj {
		e2 = e2 + 2
		bz = kj
		goto c0
	}
	goto fa
c1:
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+uint32(_consts[102]))))
	if sT&4 != 0 {
		goto aP
	}
	aw = bz
	goto J
c2:
	aw = bz
	goto J
fb:
	e6 = 0
	m.StepsLeft = b - 1
	sW = Fn8759(m, r, P, kr, e6, e6, e6)
	a = m.M
	b = m.StepsLeft
	sX = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	X = sX
	goto q
c3:
	sU = 2
	*(*uint16)(unsafe.Add(a, uint32(bA)+4)) = uint16(sU)
	*(*int32)(unsafe.Add(a, uint32(bA))) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = bA
	kk = 0
	if aw < B {
		goto fc
	}
	kl = B
fd:
	km = 0
	if km <= aw {
		goto fe
	}
	e3 = km
ff:
	e4 = e1 - aw
	kn = B - e3
	if e4 < kn {
		goto fg
	}
	ko = kn
fh:
	kp = 0
	if kp <= e4 {
		goto fi
	}
	kq = kp
fj:
	m.StepsLeft = b - 1
	sV = Fn8759(m, bA, kk, kk, c, e3, kq)
	a = m.M
	b = m.StepsLeft
	kr = e1 - P + 1
	if base.B2i32(kr != 2147483647)|base.B2i32(0 < P) != 0 {
		goto fb
	}
	ks = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	if ks&1 != 0 {
		goto fk
	}
	e5 = ks & 30
fl:
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(e5)
	X = e5
	goto q
fc:
	kl = aw
	goto fd
fe:
	e3 = kl
	goto ff
fg:
	ko = e4
	goto fh
fi:
	kq = ko
	goto fj
fk:
	e5 = 2
	goto fl
aT:
	md = ba << 6
	if 67108863 < uint32(ba) {
		goto fm
	}
	me = md | 4
fn:
	m.StepsLeft = b - 1
	fA = Fn1061(m, me)
	a = m.M
	b = m.StepsLeft
	if fA != 0 {
		goto fo
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = 0
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	x = f
	I = o
	goto i
fp:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	x = f
	I = o
	goto i
aS:
	m.StepsLeft = b - 1
	l7 = Fn1061(m, lZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = l7
	if l7 == 0 {
		goto fp
	}
	l8 = l5
	l9 = l6
	a9 = l0 + 112
	goto dP
Z:
	lX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+120)) = lX
	lZ = 8
	l5 = kt
	l6 = lX
	goto aS
dp:
	h = r + 6
	goto dq
dr:
	v = sZ
	goto ds
al:
	cI = fi
	goto aQ
dt:
	a5 = int32(*(*uint16)(unsafe.Add(a, _consts[104])))
	if a5 == 0 {
		fi = h
		goto al
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	e7 = int32(*(*uint16)(unsafe.Add(a, _consts[106])))
	if e7|base.B2i32(a5&63488 == 55296) == 0 {
		goto fq
	}
	if cB&65535 == 0 {
		goto c
	}
	ax = h
	kw = cB
fr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = ax + 2
	if kw&65535 != a5 {
		goto am
	}
	if e7 != 0 {
		goto fs
	}
	e9 = e8
ft:
	if base.B2i32(a5&64512 != 56320)|base.B2i32(h == ax) == 0 {
		goto fu
	}
fv:
	s2 = int32(*(*uint16)(unsafe.Add(a, uint32(e9-2))))
	if s2&64512 != 55296 {
		Z = ax
		goto l
	}
	s3 = int32(*(*uint16)(unsafe.Add(a, uint32(e9))))
	if s3&64512 != 56320 {
		Z = ax
		goto l
	}
am:
	kB = int32(*(*uint16)(unsafe.Add(a, uint32(e8))))
	if kB != 0 {
		ax = e8
		kw = kB
		goto fr
	}
	goto c
fw:
	kC = h
	kD = cB
fx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kD&65535 == 0 {
		goto c
	}
	fa = kC + 2
	kE = int32(*(*uint16)(unsafe.Add(a, uint32(fa))))
	if kE != a5 {
		kC = fa
		kD = kE
		goto fx
	}
	Z = fa
	goto l
fq:
	if cB&65535 != a5 {
		goto fw
	}
	fi = h
	goto al
fs:
	cC = 2
	kx = e7
fy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = int32(*(*uint16)(unsafe.Add(a, uint32(ax+cC))))
	if ky == 0 {
		goto c
	}
	if ky != kx&65535 {
		goto am
	}
	kz = cC + 2
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(cC)+uint32(_consts[106]))))
	if kA != 0 {
		cC = kz
		kx = kA
		goto fy
	}
	e9 = ax + kz
	goto ft
fu:
	s1 = int32(*(*uint16)(unsafe.Add(a, uint32(ax-2))))
	if s1&64512 == 55296 {
		goto am
	}
	goto fv
du:
	if v < 0 {
		goto fz
	}
	if v == 0 {
		goto c
	}
	cE = h
	kV = v << 1
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s6 = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	if E == s6 {
		fi = cE
		goto al
	}
	kW = 2
	kX = kV - kW
	if kX != 0 {
		cE = cE + kW
		kV = kX
		goto fA
	}
	goto c
fz:
	if E&63488 != 55296 {
		goto fB
	}
	kK = 0
	if h == kK {
		ay = kK
		goto u
	}
	kL = 0
	kM = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if kM == kL {
		ay = kL
		goto u
	}
	fc = h + 2
	if kM == E {
		goto fC
	}
	kP = 0
	kQ = int32(*(*uint16)(unsafe.Add(a, uint32(fc))))
	if kQ == kP {
		ay = kP
		goto u
	}
	kR = kQ
	fd = E & 56320
fD:
	a6 = h
	kS = kR
	cD = fc
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if kS != E {
		goto a4
	}
	if fd == 55296 {
		goto fF
	}
	if fd != 56320 {
		ay = cD
		goto u
	}
	s4 = int32(*(*uint16)(unsafe.Add(a, uint32(a6))))
	if s4&64512 == 55296 {
		goto a4
	}
	ay = cD
u:
	cI = ay
	goto aQ
E:
	ay = bB
	goto u
fB:
	kF = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if kF == E {
		bB = h
		goto E
	}
	kG = h
	kH = kF
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kI = 0
	if kH == kI {
		ay = kI
		goto u
	}
	fb = kG + 2
	kJ = int32(*(*uint16)(unsafe.Add(a, uint32(fb))))
	if kJ != E {
		kG = fb
		kH = kJ
		goto fG
	}
	bB = fb
	goto E
fC:
	kN = 55296
	if E&56320 != kN {
		bB = h
		goto E
	}
	kO = int32(*(*uint16)(unsafe.Add(a, uint32(fc))))
	if kO&64512 == 56320 {
		kR = kO
		fd = kN
		goto fD
	}
	bB = h
	goto E
fH:
	ay = 0
	goto u
a5:
	kU = 2
	if fe != 0 {
		a6 = a6 + kU
		kS = fe
		cD = cD + kU
		goto fE
	}
	goto fH
fF:
	kT = int32(*(*uint16)(unsafe.Add(a, uint32(a6+4))))
	if kT&64512 == 56320 {
		fe = kT
		goto a5
	}
	bB = a6 + 2
	goto E
a4:
	s5 = int32(*(*uint16)(unsafe.Add(a, uint32(a6+4))))
	fe = s5
	goto a5
dv:
	kY = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if kY == 0 {
		goto c
	}
	kZ = h + bC
	k0 = kY
	aN = h
	ff = h + 2
	fg = kZ
	fh = kZ - 2
fI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k0&65535 != E {
		goto an
	}
	cF = 2
fJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k1 = int32(*(*uint16)(unsafe.Add(a, uint32(aN+cF))))
	if k1 == 0 {
		goto c
	}
	s7 = int32(*(*uint16)(unsafe.Add(a, uint32(cF)+uint32(_consts[104]))))
	if k1 != s7 {
		goto an
	}
	k2 = cF + 2
	if bC != k2 {
		cF = k2
		goto fJ
	}
	if base.B2i32(h == aN)|base.B2i32(E&64512 != 56320) == 0 {
		goto fK
	}
fL:
	s9 = int32(*(*uint16)(unsafe.Add(a, uint32(fh))))
	if s9&64512 != 55296 {
		Z = aN
		goto l
	}
	ta = int32(*(*uint16)(unsafe.Add(a, uint32(fg))))
	if ta&64512 != 56320 {
		Z = aN
		goto l
	}
an:
	cG = 2
	k3 = int32(*(*uint16)(unsafe.Add(a, uint32(ff))))
	if k3 != 0 {
		k0 = k3
		aN = aN + cG
		ff = ff + cG
		fg = fg + cG
		fh = fh + cG
		goto fI
	}
	goto c
fK:
	s8 = int32(*(*uint16)(unsafe.Add(a, uint32(aN-2))))
	if s8&64512 == 55296 {
		goto an
	}
	goto fL
dy:
	te = int32(*(*uint16)(unsafe.Add(a, uint32(Y-2))))
	if te&64512 == 55296 {
		goto aa
	}
	goto dz
dB:
	lc = lb + 1
	if lc < v {
		goto fM
	}
	cJ = v
fN:
	ld = 0
	if ld < cJ {
		goto fO
	}
	le = ld
fP:
	cK = v - cJ
	fk = le
	goto dC
fM:
	cJ = lc
	goto fN
fO:
	le = cJ
	goto fP
dD:
	lh = cK
	goto dE
dF:
	aa = lh
	goto dG
ao:
	cS = fx
	goto aR
dH:
	a7 = int32(*(*uint16)(unsafe.Add(a, _consts[104])))
	if a7 == 0 {
		fx = l
		goto ao
	}
	cL = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	fm = int32(*(*uint16)(unsafe.Add(a, _consts[106])))
	if fm|base.B2i32(a7&63488 == 55296) == 0 {
		goto fQ
	}
	if cL&65535 == 0 {
		goto d
	}
	az = l
	lk = cL
fR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fn = az + 2
	if lk&65535 != a7 {
		goto ap
	}
	if fm != 0 {
		goto fS
	}
	fo = fn
fT:
	if base.B2i32(a7&64512 != 56320)|base.B2i32(l == az) == 0 {
		goto fU
	}
fV:
	tj = int32(*(*uint16)(unsafe.Add(a, uint32(fo-2))))
	if tj&64512 != 55296 {
		ac = az
		goto m
	}
	tk = int32(*(*uint16)(unsafe.Add(a, uint32(fo))))
	if tk&64512 != 56320 {
		ac = az
		goto m
	}
ap:
	lp = int32(*(*uint16)(unsafe.Add(a, uint32(fn))))
	if lp != 0 {
		az = fn
		lk = lp
		goto fR
	}
	goto d
fW:
	lq = l
	lr = cL
fX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lr&65535 == 0 {
		goto d
	}
	fp = lq + 2
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(fp))))
	if ls != a7 {
		lq = fp
		lr = ls
		goto fX
	}
	ac = fp
	goto m
fQ:
	if cL&65535 != a7 {
		goto fW
	}
	fx = l
	goto ao
fS:
	cM = 2
	ll = fm
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lm = int32(*(*uint16)(unsafe.Add(a, uint32(az+cM))))
	if lm == 0 {
		goto d
	}
	if lm != ll&65535 {
		goto ap
	}
	ln = cM + 2
	lo = int32(*(*uint16)(unsafe.Add(a, uint32(cM)+uint32(_consts[106]))))
	if lo != 0 {
		cM = ln
		ll = lo
		goto fY
	}
	fo = az + ln
	goto fT
fU:
	ti = int32(*(*uint16)(unsafe.Add(a, uint32(az-2))))
	if ti&64512 == 55296 {
		goto ap
	}
	goto fV
dI:
	if aa < 0 {
		goto fZ
	}
	if aa == 0 {
		goto d
	}
	cO = l
	lJ = aa << 1
f0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tn = int32(*(*uint16)(unsafe.Add(a, uint32(cO))))
	if F == tn {
		fx = cO
		goto ao
	}
	lK = 2
	lL = lJ - lK
	if lL != 0 {
		cO = cO + lK
		lJ = lL
		goto f0
	}
	goto d
fZ:
	if F&63488 != 55296 {
		goto f1
	}
	ly = 0
	if l == ly {
		aA = ly
		goto v
	}
	lz = 0
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if lA == lz {
		aA = lz
		goto v
	}
	fr = l + 2
	if lA == F {
		goto f2
	}
	lD = 0
	lE = int32(*(*uint16)(unsafe.Add(a, uint32(fr))))
	if lE == lD {
		aA = lD
		goto v
	}
	lF = lE
	fs = F & 56320
f3:
	a8 = l
	lG = lF
	cN = fr
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lG != F {
		goto a6
	}
	if fs == 55296 {
		goto f5
	}
	if fs != 56320 {
		aA = cN
		goto v
	}
	tl = int32(*(*uint16)(unsafe.Add(a, uint32(a8))))
	if tl&64512 == 55296 {
		goto a6
	}
	aA = cN
v:
	cS = aA
	goto aR
F:
	aA = bF
	goto v
f1:
	lt = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if lt == F {
		bF = l
		goto F
	}
	lu = l
	lv = lt
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lw = 0
	if lv == lw {
		aA = lw
		goto v
	}
	fq = lu + 2
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(fq))))
	if lx != F {
		lu = fq
		lv = lx
		goto f6
	}
	bF = fq
	goto F
f2:
	lB = 55296
	if F&56320 != lB {
		bF = l
		goto F
	}
	lC = int32(*(*uint16)(unsafe.Add(a, uint32(fr))))
	if lC&64512 == 56320 {
		lF = lC
		fs = lB
		goto f3
	}
	bF = l
	goto F
f7:
	aA = 0
	goto v
a7:
	lI = 2
	if ft != 0 {
		a8 = a8 + lI
		lG = ft
		cN = cN + lI
		goto f4
	}
	goto f7
f5:
	lH = int32(*(*uint16)(unsafe.Add(a, uint32(a8+4))))
	if lH&64512 == 56320 {
		ft = lH
		goto a7
	}
	bF = a8 + 2
	goto F
a6:
	tm = int32(*(*uint16)(unsafe.Add(a, uint32(a8+4))))
	ft = tm
	goto a7
dJ:
	lM = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if lM == 0 {
		goto d
	}
	lN = l + bG
	lO = lM
	aO = l
	fu = l + 2
	fv = lN
	fw = lN - 2
f8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if lO&65535 != F {
		goto aq
	}
	cP = 2
f9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lP = int32(*(*uint16)(unsafe.Add(a, uint32(aO+cP))))
	if lP == 0 {
		goto d
	}
	to = int32(*(*uint16)(unsafe.Add(a, uint32(cP)+uint32(_consts[104]))))
	if lP != to {
		goto aq
	}
	lQ = cP + 2
	if bG != lQ {
		cP = lQ
		goto f9
	}
	if base.B2i32(l == aO)|base.B2i32(F&64512 != 56320) == 0 {
		goto ga
	}
gb:
	tq = int32(*(*uint16)(unsafe.Add(a, uint32(fw))))
	if tq&64512 != 55296 {
		ac = aO
		goto m
	}
	tr = int32(*(*uint16)(unsafe.Add(a, uint32(fv))))
	if tr&64512 != 56320 {
		ac = aO
		goto m
	}
aq:
	cQ = 2
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(fu))))
	if lR != 0 {
		lO = lR
		aO = aO + cQ
		fu = fu + cQ
		fv = fv + cQ
		fw = fw + cQ
		goto f8
	}
	goto d
ga:
	tp = int32(*(*uint16)(unsafe.Add(a, uint32(aO-2))))
	if tp&64512 == 55296 {
		goto aq
	}
	goto gb
dM:
	tv = int32(*(*uint16)(unsafe.Add(a, uint32(ab-2))))
	if tv&64512 == 55296 {
		goto ab
	}
	goto dN
fm:
	me = -1
	goto fn
fo:
	*(*int32)(unsafe.Add(a, uint32(fA))) = ba
	aP = fA + 4
	mf = ba & 7
	if mf != 0 {
		goto gc
	}
	mj = aP
gd:
	if 7 <= uint32((ba-1)&67108863) {
		goto ge
	}
gf:
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = aP
	bI = *(*int32)(unsafe.Add(a, uint32(o)+8))
	ad = int32(*(*int16)(unsafe.Add(a, uint32(f)+20)))
	if ad&1 != 0 {
		goto gg
	}
	mm = 0
	fB = r + 6
	mn = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if ad&2 != 0 {
		goto gh
	}
	j = mn
gi:
	fC = ad >> 5
	if ad < 0 {
		goto gj
	}
	ae = fC
gk:
	tA = 25896482
	mo = 2
	if base.B2i32(j == 0)|base.B2i32(ae < -1) != 0 {
		goto f
	}
	if ae&mo < 0 {
		goto gl
	}
	G = int32(*(*uint16)(unsafe.Add(a, _consts[104])))
	if base.B2i32(G&-2048 == 55296)|1 == 0 {
		goto gm
	}
	bK = 4
	if ae < 0 {
		goto gn
	}
	if ae < mo {
		goto f
	}
	mX = ae << 1
	if mX == 2 {
		goto f
	}
	mY = j + mX
	af = j
	bL = j + bK
gp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mZ = af + 2
	tL = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if tL != G {
		goto ar
	}
	c0 = 2
gq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tM = int32(*(*uint16)(unsafe.Add(a, uint32(af+c0))))
	tN = int32(*(*uint16)(unsafe.Add(a, uint32(c0)+uint32(_consts[104]))))
	if tM != tN {
		goto ar
	}
	m0 = c0 + 2
	if bK != m0 {
		c0 = m0
		goto gq
	}
	if base.B2i32(G&64512 != 56320)|base.B2i32(j == af) == 0 {
		goto gr
	}
gs:
	if bL == mY {
		ag = af
		goto o
	}
	tP = int32(*(*uint16)(unsafe.Add(a, uint32(bL-2))))
	if tP&-1024 != 55296 {
		ag = af
		goto o
	}
	tQ = int32(*(*uint16)(unsafe.Add(a, uint32(bL))))
	if tQ&64512 != 56320 {
		ag = af
		goto o
	}
ar:
	if mZ != mY-bK+2 {
		af = mZ
		bL = bL + 2
		goto gp
	}
f:
	ag = 0
o:
	c1 = ag
a8:
	if c1 == 0 {
		goto gt
	}
	m1 = c1 - j
	if m1 == -2 {
		goto gu
	}
	m2 = 0
	m3 = ad
	c2 = 1
	c3 = m2
	bM = m2
	m4 = m1
	m5 = bI
	fP = d0
	m6 = mn
gv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fQ = 1
	m7 = m4 >> (uint(fQ) % 32)
	bN = m7 + fQ
	fR = bN - bM
	tR = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	fS = tR + fP
	m8 = fS + 4
	m9 = int32(*(*uint16)(unsafe.Add(a, uint32(m8))))
	if m9&fQ != 0 {
		goto gw
	}
	tW = *(*int32)(unsafe.Add(a, uint32(fS+8)))
	na = base.I32_extend16_s(m9)
	if na < 0 {
		goto gx
	}
	nb = na >> 5
gy:
	fT = m3
	nc = m5
	nd = m6
	ne = nb
gz:
	if fT&2 != 0 {
		goto gA
	}
	nf = nd
gB:
	ng = base.I32_extend16_s(fT)
	if ng < 0 {
		goto gC
	}
	c4 = ng >> 5
gD:
	if bM < c4 {
		goto gE
	}
	nh = c4
gF:
	ni = 0
	if ni <= bM {
		goto gG
	}
	fU = ni
gH:
	nj = c4 - fU
	if fR < nj {
		goto gI
	}
	nk = nj
gJ:
	nl = 0
	if nl <= fR {
		goto gK
	}
	nm = nl
gL:
	m.StepsLeft = b - 1
	tX = Fn8759(m, fS, 0, ne, nf, fU, nm)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	fV = Fn1061(m, 124)
	a = m.M
	b = m.StepsLeft
	if fV != 0 {
		goto gM
	}
gN:
	tZ = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(tZ+c3))) = fV
	t0 = *(*int32)(unsafe.Add(a, uint32(a9)))
	t1 = *(*int32)(unsafe.Add(a, uint32(t0+c3)))
	if t1 == 0 {
		goto gO
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < t2 {
		x = f
		I = o
		goto i
	}
	aR = int32(*(*int16)(unsafe.Add(a, uint32(f)+20)))
	fW = aR >> 5
	if m7 <= -2 {
		goto gP
	}
	nn = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if aR < 0 {
		goto gQ
	}
	fX = fW
gR:
	if bN < fX {
		goto gS
	}
	no = fX
gT:
	c5 = nn
	bO = no
gU:
	if aR&1 != 0 {
		goto a9
	}
	np = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aR&2 != 0 {
		goto gV
	}
	fY = np
gW:
	if aR < 0 {
		goto gX
	}
	bP = fW
gY:
	if bO < bP {
		goto gZ
	}
	nq = bP
g0:
	nr = 0
	if nr <= bO {
		goto g1
	}
	fZ = nr
g2:
	n = fY + fZ<<1
	f0 = bP - bO
	ns = bP - fZ
	if f0 < ns {
		goto g3
	}
	nt = ns
g4:
	nu = 0
	if nu <= f0 {
		goto g5
	}
	ah = nu
g6:
	t4 = 25896482
	nv = 2
	if base.B2i32(n == 0)|base.B2i32(ah < -1) != 0 {
		goto g
	}
	if ah&nv < 0 {
		goto g7
	}
	H = int32(*(*uint16)(unsafe.Add(a, _consts[104])))
	if base.B2i32(H&-2048 == 55296)|1 == 0 {
		goto g8
	}
	bR = 4
	if ah < 0 {
		goto g9
	}
	if ah < nv {
		goto g
	}
	n4 = ah << 1
	if n4 == 2 {
		goto g
	}
	n5 = n + n4
	ai = n
	bS = n + bR
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n6 = ai + 2
	uf = int32(*(*uint16)(unsafe.Add(a, uint32(ai))))
	if uf != H {
		goto as
	}
	dc = 2
hb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ug = int32(*(*uint16)(unsafe.Add(a, uint32(ai+dc))))
	uh = int32(*(*uint16)(unsafe.Add(a, uint32(dc)+uint32(_consts[104]))))
	if ug != uh {
		goto as
	}
	n7 = dc + 2
	if bR != n7 {
		dc = n7
		goto hb
	}
	if base.B2i32(H&64512 != 56320)|base.B2i32(n == ai) == 0 {
		goto hc
	}
hd:
	if bS == n5 {
		aj = ai
		goto p
	}
	uj = int32(*(*uint16)(unsafe.Add(a, uint32(bS-2))))
	if uj&-1024 != 55296 {
		aj = ai
		goto p
	}
	uk = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	if uk&64512 != 56320 {
		aj = ai
		goto p
	}
as:
	if n6 != n5-bR+2 {
		ai = n6
		bS = bS + 2
		goto ha
	}
g:
	aj = 0
p:
	dd = aj
ba:
	if dd == 0 {
		goto a9
	}
	n8 = dd - fY
	if n8 != -2 {
		m3 = aR
		c2 = c2 + 1
		c3 = c3 + 4
		bM = bN
		m4 = n8
		m5 = c5
		fP = fP - -64
		m6 = np
		goto gv
	}
a9:
	ul = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	de = aR
	aT = bN
	bf = c2
	df = ul
	dg = fW
	dh = c5
at:
	di = df + bf<<6
	if de < 0 {
		goto he
	}
	n9 = dg
hf:
	gd = n9 - aT
	oa = int32(*(*uint16)(unsafe.Add(a, uint32(di)+4)))
	if oa&1 != 0 {
		goto hg
	}
	un = *(*int32)(unsafe.Add(a, uint32(di)+8))
	ob = base.I32_extend16_s(oa)
	if ob < 0 {
		goto hh
	}
	oc = ob >> 5
hi:
	od = oc
hj:
	uo = *(*int32)(unsafe.Add(a, uint32(r)+16))
	oe = int32(*(*uint16)(unsafe.Add(a, uint32(r)+4)))
	if oe&2 != 0 {
		goto hk
	}
	of = uo
hl:
	up = *(*int32)(unsafe.Add(a, uint32(r)+8))
	og = base.I32_extend16_s(oe)
	if og < 0 {
		goto hm
	}
	dj = og >> 5
hn:
	if aT < dj {
		goto ho
	}
	oh = dj
hp:
	oi = 0
	if oi <= aT {
		goto hq
	}
	ge = oi
hr:
	oj = dj - ge
	if gd < oj {
		goto hs
	}
	ok = oj
ht:
	ol = 0
	if ol <= gd {
		goto hu
	}
	om = ol
hv:
	m.StepsLeft = b - 1
	uq = Fn8759(m, di, 0, od, of, ge, om)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	gf = Fn1061(m, 124)
	a = m.M
	b = m.StepsLeft
	if gf != 0 {
		goto hw
	}
hx:
	on = bf << 2
	us = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(on+us))) = gf
	ut = *(*int32)(unsafe.Add(a, uint32(a9)))
	uu = *(*int32)(unsafe.Add(a, uint32(ut+on)))
	if uu == 0 {
		goto hy
	}
	uv = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < uv {
		x = f
		I = o
		goto i
	}
	oo = 0
	uw = m.G0
	gg = uw - 16
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = oo
	ux = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if ux == oo {
		goto au
	}
	*(*int32)(unsafe.Add(a, uint32(gg)+12)) = 25896346
	*(*int32)(unsafe.Add(a, uint32(gg)+8)) = 25896386
	*(*int32)(unsafe.Add(a, uint32(gg)+4)) = 25896418
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	op = *(*int32)(unsafe.Add(a, uint32(dk)))
	if op != 0 {
		goto hz
	}
	gj = dk
hA:
	ow = *(*int32)(unsafe.Add(a, uint32(gj-4)))
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = ow
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(ow)+121)))
	if uF != 0 {
		goto au
	}
	dm = gj - 8
hB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dm+4 == dk {
		goto au
	}
	ox = *(*int32)(unsafe.Add(a, uint32(dm)))
	uG = int32(*(*uint8)(unsafe.Add(a, uint32(ox)+121)))
	if uG == 0 {
		dm = dm - 4
		goto hB
	}
	dn = ox
av:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = dn
au:
	uH = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if 0 < uH {
		goto hC
	}
	w = f
	qS = o
hD:
	if l2 == 0 {
		goto y
	}
	wC = *(*int32)(unsafe.Add(a, uint32(l2)))
	wD = *(*int32)(unsafe.Add(a, uint32(wC)+12))
	m.StepsLeft = b - 1
	wE = m.T0[wD].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if wE <= 0 {
		goto y
	}
	dT = 0
hE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wF = *(*int32)(unsafe.Add(a, uint32(l2)))
	wG = *(*int32)(unsafe.Add(a, uint32(wF)+16))
	m.StepsLeft = b - 1
	dU = m.T0[wG].(func(*base.Module, int32, int32) int32)(m, l2, dT)
	a = m.M
	b = m.StepsLeft
	wH = 8
	*(*uint16)(unsafe.Add(a, uint32(w)+84)) = uint16(wH)
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = 25837860
	if dU != 0 {
		goto hF
	}
	wJ = 2
	*(*uint16)(unsafe.Add(a, uint32(w)+84)) = uint16(wJ)
hG:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = dU
	wK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < wK {
		goto bb
	}
	ha = *(*int32)(unsafe.Add(a, uint32(a9)))
	if ha == 0 {
		goto bb
	}
	qW = *(*int32)(unsafe.Add(a, uint32(ha)))
	if qW != 0 {
		goto hH
	}
hI:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
bb:
	dW = w + 80
	*(*int32)(unsafe.Add(a, uint32(dW))) = 25837860
	wP = int32(*(*uint8)(unsafe.Add(a, uint32(dW)+4)))
	if wP&4 == 0 {
		goto y
	}
	wQ = *(*int32)(unsafe.Add(a, uint32(dW)+16))
	q9 = wQ - 4
	wR = *(*int32)(unsafe.Add(a, uint32(q9)))
	ra = wR - 1
	*(*int32)(unsafe.Add(a, uint32(q9))) = ra
	if ra != 0 {
		goto y
	}
	wS = *(*int32)(unsafe.Add(a, uint32(dW)+16))
	rb = wS - 4
	if rb == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, rb)
	a = m.M
	b = m.StepsLeft
y:
	m.StepsLeft = b - 1
	w0 = Fn8750(m, l0+196, l1, 0)
	a = m.M
	b = m.StepsLeft
	x = w
	I = qS
	goto i
gc:
	cT = aP
	mg = mf
hJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(cT))) = 25837860
	tz = 2
	*(*uint16)(unsafe.Add(a, uint32(cT+4))) = uint16(tz)
	mh = cT - -64
	mi = mg - 1
	if mi != 0 {
		cT = mh
		mg = mi
		goto hJ
	}
	mj = mh
	goto gd
ge:
	s = mj
hK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aB = 25837860
	*(*int32)(unsafe.Add(a, uint32(s))) = aB
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(s+452))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(s+448))) = aB
	*(*uint16)(unsafe.Add(a, uint32(s+388))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(s+384))) = aB
	*(*uint16)(unsafe.Add(a, uint32(s+324))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(s+320))) = aB
	*(*uint16)(unsafe.Add(a, uint32(s+260))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(s+256))) = aB
	*(*uint16)(unsafe.Add(a, uint32(s+196))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(s+192))) = aB
	*(*uint16)(unsafe.Add(a, uint32(s+132))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(s+128))) = aB
	*(*uint16)(unsafe.Add(a, uint32(s+68))) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(s - -64))) = aB
	*(*uint16)(unsafe.Add(a, uint32(s+4))) = uint16(aC)
	mk = s + 512
	if mk != md+aP {
		s = mk
		goto hK
	}
	goto gf
gg:
	ml = 0
	de = ad
	aT = ml
	bf = ml
	df = aP
	dg = ad >> 5
	dh = bI
	goto at
gh:
	j = fB
	goto gi
gj:
	ae = bI
	goto gk
aw:
	c1 = fO
	goto a8
gl:
	bb = int32(*(*uint16)(unsafe.Add(a, _consts[104])))
	if bb == 0 {
		fO = j
		goto aw
	}
	cU = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	fD = int32(*(*uint16)(unsafe.Add(a, _consts[106])))
	if fD|base.B2i32(bb&63488 == 55296) == 0 {
		goto hL
	}
	if cU&65535 == 0 {
		goto f
	}
	aD = j
	mp = cU
hM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fE = aD + 2
	if mp&65535 != bb {
		goto ax
	}
	if fD != 0 {
		goto hN
	}
	fF = fE
hO:
	if base.B2i32(bb&64512 != 56320)|base.B2i32(j == aD) == 0 {
		goto hP
	}
hQ:
	tC = int32(*(*uint16)(unsafe.Add(a, uint32(fF-2))))
	if tC&64512 != 55296 {
		ag = aD
		goto o
	}
	tD = int32(*(*uint16)(unsafe.Add(a, uint32(fF))))
	if tD&64512 != 56320 {
		ag = aD
		goto o
	}
ax:
	mu = int32(*(*uint16)(unsafe.Add(a, uint32(fE))))
	if mu != 0 {
		aD = fE
		mp = mu
		goto hM
	}
	goto f
hR:
	mv = j
	mw = cU
hS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mw&65535 == 0 {
		goto f
	}
	fG = mv + 2
	mx = int32(*(*uint16)(unsafe.Add(a, uint32(fG))))
	if mx != bb {
		mv = fG
		mw = mx
		goto hS
	}
	ag = fG
	goto o
hL:
	if cU&65535 != bb {
		goto hR
	}
	fO = j
	goto aw
hN:
	cV = 2
	mq = fD
hT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mr = int32(*(*uint16)(unsafe.Add(a, uint32(aD+cV))))
	if mr == 0 {
		goto f
	}
	if mr != mq&65535 {
		goto ax
	}
	ms = cV + 2
	mt = int32(*(*uint16)(unsafe.Add(a, uint32(cV)+uint32(_consts[106]))))
	if mt != 0 {
		cV = ms
		mq = mt
		goto hT
	}
	fF = aD + ms
	goto hO
hP:
	tB = int32(*(*uint16)(unsafe.Add(a, uint32(aD-2))))
	if tB&64512 == 55296 {
		goto ax
	}
	goto hQ
gm:
	if ae < 0 {
		goto hU
	}
	if ae == 0 {
		goto f
	}
	cX = j
	mO = ae << 1
hV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tG = int32(*(*uint16)(unsafe.Add(a, uint32(cX))))
	if G == tG {
		fO = cX
		goto aw
	}
	mP = 2
	mQ = mO - mP
	if mQ != 0 {
		cX = cX + mP
		mO = mQ
		goto hV
	}
	goto f
hU:
	if G&63488 != 55296 {
		goto hW
	}
	mD = 0
	if j == mD {
		aE = mD
		goto w
	}
	mE = 0
	mF = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if mF == mE {
		aE = mE
		goto w
	}
	fI = j + 2
	if mF == G {
		goto hX
	}
	mI = 0
	mJ = int32(*(*uint16)(unsafe.Add(a, uint32(fI))))
	if mJ == mI {
		aE = mI
		goto w
	}
	mK = mJ
	fJ = G & 56320
hY:
	bc = j
	mL = mK
	cW = fI
hZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mL != G {
		goto bc
	}
	if fJ == 55296 {
		goto h0
	}
	if fJ != 56320 {
		aE = cW
		goto w
	}
	tE = int32(*(*uint16)(unsafe.Add(a, uint32(bc))))
	if tE&64512 == 55296 {
		goto bc
	}
	aE = cW
w:
	c1 = aE
	goto a8
G:
	aE = bJ
	goto w
hW:
	my = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if my == G {
		bJ = j
		goto G
	}
	mz = j
	mA = my
h1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mB = 0
	if mA == mB {
		aE = mB
		goto w
	}
	fH = mz + 2
	mC = int32(*(*uint16)(unsafe.Add(a, uint32(fH))))
	if mC != G {
		mz = fH
		mA = mC
		goto h1
	}
	bJ = fH
	goto G
hX:
	mG = 55296
	if G&56320 != mG {
		bJ = j
		goto G
	}
	mH = int32(*(*uint16)(unsafe.Add(a, uint32(fI))))
	if mH&64512 == 56320 {
		mK = mH
		fJ = mG
		goto hY
	}
	bJ = j
	goto G
h2:
	aE = 0
	goto w
bd:
	mN = 2
	if fK != 0 {
		bc = bc + mN
		mL = fK
		cW = cW + mN
		goto hZ
	}
	goto h2
h0:
	mM = int32(*(*uint16)(unsafe.Add(a, uint32(bc+4))))
	if mM&64512 == 56320 {
		fK = mM
		goto bd
	}
	bJ = bc + 2
	goto G
bc:
	tF = int32(*(*uint16)(unsafe.Add(a, uint32(bc+4))))
	fK = tF
	goto bd
gn:
	mR = int32(*(*uint16)(unsafe.Add(a, uint32(j))))
	if mR == 0 {
		goto f
	}
	mS = j + bK
	mT = mR
	aQ = j
	fL = j + 2
	fM = mS
	fN = mS - 2
h3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if mT&65535 != G {
		goto ay
	}
	cY = 2
h4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mU = int32(*(*uint16)(unsafe.Add(a, uint32(aQ+cY))))
	if mU == 0 {
		goto f
	}
	tH = int32(*(*uint16)(unsafe.Add(a, uint32(cY)+uint32(_consts[104]))))
	if mU != tH {
		goto ay
	}
	mV = cY + 2
	if bK != mV {
		cY = mV
		goto h4
	}
	if base.B2i32(j == aQ)|base.B2i32(G&64512 != 56320) == 0 {
		goto h5
	}
h6:
	tJ = int32(*(*uint16)(unsafe.Add(a, uint32(fN))))
	if tJ&64512 != 55296 {
		ag = aQ
		goto o
	}
	tK = int32(*(*uint16)(unsafe.Add(a, uint32(fM))))
	if tK&64512 != 56320 {
		ag = aQ
		goto o
	}
ay:
	cZ = 2
	mW = int32(*(*uint16)(unsafe.Add(a, uint32(fL))))
	if mW != 0 {
		mT = mW
		aQ = aQ + cZ
		fL = fL + cZ
		fM = fM + cZ
		fN = fN + cZ
		goto h3
	}
	goto f
h5:
	tI = int32(*(*uint16)(unsafe.Add(a, uint32(aQ-2))))
	if tI&64512 == 55296 {
		goto ay
	}
	goto h6
gr:
	tO = int32(*(*uint16)(unsafe.Add(a, uint32(af-2))))
	if tO&64512 == 55296 {
		goto ar
	}
	goto gs
gt:
	de = ad
	aT = 0
	bf = mm
	df = aP
	dg = fC
	dh = bI
	goto at
gu:
	de = ad
	aT = 0
	bf = mm
	df = aP
	dg = fC
	dh = bI
	goto at
gw:
	tS = 2
	*(*uint16)(unsafe.Add(a, uint32(m8))) = uint16(tS)
	tT = *(*int32)(unsafe.Add(a, uint32(r)+16))
	tU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	tV = int32(*(*uint16)(unsafe.Add(a, uint32(f)+20)))
	fT = tV
	nc = tU
	nd = tT
	ne = 0
	goto gz
gx:
	nb = tW
	goto gy
gA:
	nf = fB
	goto gB
gC:
	c4 = nc
	goto gD
gE:
	nh = bM
	goto gF
gG:
	fU = nh
	goto gH
gI:
	nk = fR
	goto gJ
gK:
	nm = nk
	goto gL
gM:
	tY = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = b - 1
	Fn10208(m, fV, l0, tY, c2-1, l4)
	a = m.M
	b = m.StepsLeft
	goto gN
gO:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	x = f
	I = o
	goto i
gP:
	t3 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	c5 = t3
	bO = 0
	goto gU
gQ:
	fX = nn
	goto gR
gS:
	no = bN
	goto gT
gV:
	fY = fB
	goto gW
gX:
	bP = c5
	goto gY
gZ:
	nq = bO
	goto g0
g1:
	fZ = nq
	goto g2
g3:
	nt = f0
	goto g4
g5:
	ah = nt
	goto g6
az:
	dd = gc
	goto ba
g7:
	bd = int32(*(*uint16)(unsafe.Add(a, _consts[104])))
	if bd == 0 {
		gc = n
		goto az
	}
	c6 = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	f1 = int32(*(*uint16)(unsafe.Add(a, _consts[106])))
	if f1|base.B2i32(bd&63488 == 55296) == 0 {
		goto h7
	}
	if c6&65535 == 0 {
		goto g
	}
	aF = n
	nw = c6
h8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f2 = aF + 2
	if nw&65535 != bd {
		goto aA
	}
	if f1 != 0 {
		goto h9
	}
	f3 = f2
ia:
	if base.B2i32(bd&64512 != 56320)|base.B2i32(n == aF) == 0 {
		goto ib
	}
ic:
	t6 = int32(*(*uint16)(unsafe.Add(a, uint32(f3-2))))
	if t6&64512 != 55296 {
		aj = aF
		goto p
	}
	t7 = int32(*(*uint16)(unsafe.Add(a, uint32(f3))))
	if t7&64512 != 56320 {
		aj = aF
		goto p
	}
aA:
	nB = int32(*(*uint16)(unsafe.Add(a, uint32(f2))))
	if nB != 0 {
		aF = f2
		nw = nB
		goto h8
	}
	goto g
id:
	nC = n
	nD = c6
ie:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nD&65535 == 0 {
		goto g
	}
	f4 = nC + 2
	nE = int32(*(*uint16)(unsafe.Add(a, uint32(f4))))
	if nE != bd {
		nC = f4
		nD = nE
		goto ie
	}
	aj = f4
	goto p
h7:
	if c6&65535 != bd {
		goto id
	}
	gc = n
	goto az
h9:
	c7 = 2
	nx = f1
ig:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ny = int32(*(*uint16)(unsafe.Add(a, uint32(aF+c7))))
	if ny == 0 {
		goto g
	}
	if ny != nx&65535 {
		goto aA
	}
	nz = c7 + 2
	nA = int32(*(*uint16)(unsafe.Add(a, uint32(c7)+uint32(_consts[106]))))
	if nA != 0 {
		c7 = nz
		nx = nA
		goto ig
	}
	f3 = aF + nz
	goto ia
ib:
	t5 = int32(*(*uint16)(unsafe.Add(a, uint32(aF-2))))
	if t5&64512 == 55296 {
		goto aA
	}
	goto ic
g8:
	if ah < 0 {
		goto ih
	}
	if ah == 0 {
		goto g
	}
	c9 = n
	nV = ah << 1
ii:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ua = int32(*(*uint16)(unsafe.Add(a, uint32(c9))))
	if H == ua {
		gc = c9
		goto az
	}
	nW = 2
	nX = nV - nW
	if nX != 0 {
		c9 = c9 + nW
		nV = nX
		goto ii
	}
	goto g
ih:
	if H&63488 != 55296 {
		goto ij
	}
	nK = 0
	if n == nK {
		aG = nK
		goto x
	}
	nL = 0
	nM = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if nM == nL {
		aG = nL
		goto x
	}
	f6 = n + 2
	if nM == H {
		goto ik
	}
	nP = 0
	nQ = int32(*(*uint16)(unsafe.Add(a, uint32(f6))))
	if nQ == nP {
		aG = nP
		goto x
	}
	nR = nQ
	f7 = H & 56320
il:
	be = n
	nS = nR
	c8 = f6
im:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if nS != H {
		goto be
	}
	if f7 == 55296 {
		goto in
	}
	if f7 != 56320 {
		aG = c8
		goto x
	}
	t8 = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if t8&64512 == 55296 {
		goto be
	}
	aG = c8
x:
	dd = aG
	goto ba
H:
	aG = bQ
	goto x
ij:
	nF = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if nF == H {
		bQ = n
		goto H
	}
	nG = n
	nH = nF
io:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nI = 0
	if nH == nI {
		aG = nI
		goto x
	}
	f5 = nG + 2
	nJ = int32(*(*uint16)(unsafe.Add(a, uint32(f5))))
	if nJ != H {
		nG = f5
		nH = nJ
		goto io
	}
	bQ = f5
	goto H
ik:
	nN = 55296
	if H&56320 != nN {
		bQ = n
		goto H
	}
	nO = int32(*(*uint16)(unsafe.Add(a, uint32(f6))))
	if nO&64512 == 56320 {
		nR = nO
		f7 = nN
		goto il
	}
	bQ = n
	goto H
ip:
	aG = 0
	goto x
bf:
	nU = 2
	if f8 != 0 {
		be = be + nU
		nS = f8
		c8 = c8 + nU
		goto im
	}
	goto ip
in:
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(be+4))))
	if nT&64512 == 56320 {
		f8 = nT
		goto bf
	}
	bQ = be + 2
	goto H
be:
	t9 = int32(*(*uint16)(unsafe.Add(a, uint32(be+4))))
	f8 = t9
	goto bf
g9:
	nY = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if nY == 0 {
		goto g
	}
	nZ = n + bR
	n0 = nY
	aS = n
	f9 = n + 2
	ga = nZ
	gb = nZ - 2
iq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n0&65535 != H {
		goto aB
	}
	da = 2
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n1 = int32(*(*uint16)(unsafe.Add(a, uint32(aS+da))))
	if n1 == 0 {
		goto g
	}
	ub = int32(*(*uint16)(unsafe.Add(a, uint32(da)+uint32(_consts[104]))))
	if n1 != ub {
		goto aB
	}
	n2 = da + 2
	if bR != n2 {
		da = n2
		goto ir
	}
	if base.B2i32(n == aS)|base.B2i32(H&64512 != 56320) == 0 {
		goto is
	}
it:
	ud = int32(*(*uint16)(unsafe.Add(a, uint32(gb))))
	if ud&64512 != 55296 {
		aj = aS
		goto p
	}
	ue = int32(*(*uint16)(unsafe.Add(a, uint32(ga))))
	if ue&64512 != 56320 {
		aj = aS
		goto p
	}
aB:
	db = 2
	n3 = int32(*(*uint16)(unsafe.Add(a, uint32(f9))))
	if n3 != 0 {
		n0 = n3
		aS = aS + db
		f9 = f9 + db
		ga = ga + db
		gb = gb + db
		goto iq
	}
	goto g
is:
	uc = int32(*(*uint16)(unsafe.Add(a, uint32(aS-2))))
	if uc&64512 == 55296 {
		goto aB
	}
	goto it
hc:
	ui = int32(*(*uint16)(unsafe.Add(a, uint32(ai-2))))
	if ui&64512 == 55296 {
		goto as
	}
	goto hd
he:
	n9 = dh
	goto hf
hg:
	um = 2
	*(*uint16)(unsafe.Add(a, uint32(di)+4)) = uint16(um)
	od = 0
	goto hj
hh:
	oc = un
	goto hi
hk:
	of = r + 6
	goto hl
hm:
	dj = up
	goto hn
ho:
	oh = aT
	goto hp
hq:
	ge = oh
	goto hr
hs:
	ok = gd
	goto ht
hu:
	om = ok
	goto hv
hw:
	ur = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	m.StepsLeft = b - 1
	Fn10208(m, gf, l0, ur, bf, l4)
	a = m.M
	b = m.StepsLeft
	goto hx
hy:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
	x = f
	I = o
	goto i
hz:
	y = op
	oq = dk
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	or = int32(*(*uint16)(unsafe.Add(a, uint32(y)+8)))
	if or&1 != 0 {
		goto bg
	}
	uy = *(*int32)(unsafe.Add(a, uint32(y)+12))
	aH = base.I32_extend16_s(or)
	gh = aH >> 5
	uz = base.B2i32(aH < 0)
	if aH < 0 {
		goto iv
	}
	os = gh
iw:
	if os == 19 {
		goto ix
	}
iy:
	uB = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aH < 0 {
		goto iz
	}
	ot = gh
iA:
	if ot == 15 {
		goto iB
	}
iC:
	uD = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aH < 0 {
		goto iD
	}
	ou = gh
iE:
	if ou != 9 {
		goto bg
	}
	uE = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if aH&2 != 0 {
		goto iF
	}
	dl = uE
iG:
	xe = *(*int64)(unsafe.Add(a, uint32(dl)))
	xf = *(*int64)(unsafe.Add(a, uint32(dl+8)))
	xg = int64(*(*uint16)(unsafe.Add(a, uint32(dl+16))))
	if xe^32088649862742053|(xf^31244173394051169)|(xg^110) == 0 {
		dn = y
		goto av
	}
bg:
	gi = oq + 4
	ov = *(*int32)(unsafe.Add(a, uint32(gi)))
	if ov != 0 {
		y = ov
		oq = gi
		goto iu
	}
	gj = gi
	goto hA
iv:
	os = uy
	goto iw
ix:
	uA = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if aH&2 != 0 {
		goto iH
	}
	bg = uA
iI:
	w5 = *(*int64)(unsafe.Add(a, uint32(bg)))
	w6 = *(*int64)(unsafe.Add(a, uint32(bg+8)))
	w7 = *(*int64)(unsafe.Add(a, uint32(bg+16)))
	w8 = *(*int64)(unsafe.Add(a, uint32(bg+24)))
	w9 = *(*int64)(unsafe.Add(a, uint32(bg+30)))
	if w5^28429453691650085|(w6^32933049023594604)|(w7^32933044724498548|(w8^32088581143134317))|(w9^28992395054481522) == 0 {
		dn = y
		goto av
	}
	goto iy
iH:
	bg = y + 10
	goto iI
iz:
	ot = uB
	goto iA
iB:
	uC = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if aH&2 != 0 {
		goto iJ
	}
	bT = uC
iK:
	xa = *(*int64)(unsafe.Add(a, uint32(bT)))
	xb = *(*int64)(unsafe.Add(a, uint32(bT+8)))
	xc = *(*int64)(unsafe.Add(a, uint32(bT+16)))
	xd = *(*int64)(unsafe.Add(a, uint32(bT+22)))
	if xa^28992373579317285|(xb^12666867880820841)|(xc^29555302058819695|(xd^30399714103787625)) == 0 {
		dn = y
		goto av
	}
	goto iC
iJ:
	bT = y + 10
	goto iK
iD:
	ou = uD
	goto iE
iF:
	dl = y + 10
	goto iG
hC:
	gk = 0
	gl = gk
	gm = gk
	oy = gk
iL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	K = *(*int32)(unsafe.Add(a, uint32(uI+gl)))
	uJ = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	do = uJ + gm
	oz = 0
	uK = m.G0
	z = uK + -64
	m.G0 = z
	uL = *(*int32)(unsafe.Add(a, uint32(l4)))
	if oz < uL {
		goto K
	}
	g = K + 68
	dp = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dp <= 0 {
		goto bh
	}
	uM = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if uM == dp {
		goto iM
	}
	uO = *(*int32)(unsafe.Add(a, uint32(g)))
	bU = uO
aC:
	if bU != 0 {
		goto iN
	}
	dr = 0
iO:
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	gr = dr
	oC = dp
iP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(gr)))
	if A == 0 {
		goto bi
	}
	gs = *(*int32)(unsafe.Add(a, uint32(A)+80))
	ds = *(*int32)(unsafe.Add(a, uint32(A)+84))
	if gs != ds {
		goto iQ
	}
	dt = gs
iR:
	if dt != 0 {
		goto iS
	}
iT:
	*(*int32)(unsafe.Add(a, uint32(A)+80)) = 0
	gt = *(*int32)(unsafe.Add(a, uint32(A)+92))
	if gt != 0 {
		goto iU
	}
iV:
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = 25837860
	oE = 0
	*(*int32)(unsafe.Add(a, uint32(A)+92)) = oE
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(A)+20)))
	if uY&4 == oE {
		goto aD
	}
	uZ = *(*int32)(unsafe.Add(a, uint32(A)+32))
	oF = uZ - 4
	u0 = *(*int32)(unsafe.Add(a, uint32(oF)))
	oG = u0 - 1
	*(*int32)(unsafe.Add(a, uint32(oF))) = oG
	if oG != 0 {
		goto aD
	}
	u1 = *(*int32)(unsafe.Add(a, uint32(A)+32))
	oH = u1 - 4
	if oH == 25542640 {
		goto aD
	}
	m.StepsLeft = b - 1
	Fn1062(m, oH)
	a = m.M
	b = m.StepsLeft
aD:
	if A == 25542640 {
		goto bi
	}
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
bi:
	oI = oC - 1
	if oI != 0 {
		gr = gr + 4
		oC = oI
		goto iP
	}
	if dr == 25542640 {
		goto bh
	}
	m.StepsLeft = b - 1
	Fn1062(m, dr)
	a = m.M
	b = m.StepsLeft
bh:
	u2 = 2
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(u2)
	*(*int32)(unsafe.Add(a, uint32(z))) = 25837860
	bV = oz
iW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(do)+8))
	gu = int32(*(*int16)(unsafe.Add(a, uint32(do)+4)))
	if gu < 0 {
		goto iX
	}
	ak = gu >> 5
iY:
	if bV < ak {
		goto iZ
	}
	qL = *(*int32)(unsafe.Add(a, uint32(K)+72))
	if qL <= 0 {
		goto L
	}
	g2 = 0
	aV = 0
i0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	wm = *(*int32)(unsafe.Add(a, uint32(g)))
	am = *(*int32)(unsafe.Add(a, uint32(wm+g2<<2)))
	hn = *(*int64)(unsafe.Add(a, uint32(am)))
	if hn == 0 {
		goto i1
	}
	if aV <= hn {
		rw = hn
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 9
L:
	*(*int32)(unsafe.Add(a, uint32(z))) = 25837860
	ww = int32(*(*uint8)(unsafe.Add(a, uint32(z)+4)))
	if ww&4 == 0 {
		goto K
	}
	wx = *(*int32)(unsafe.Add(a, uint32(z)+16))
	qO = wx - 4
	wy = *(*int32)(unsafe.Add(a, uint32(qO)))
	qP = wy - 1
	*(*int32)(unsafe.Add(a, uint32(qO))) = qP
	if qP != 0 {
		goto K
	}
	wz = *(*int32)(unsafe.Add(a, uint32(z)+16))
	qQ = wz - 4
	if qQ == 25542640 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, qQ)
	a = m.M
	b = m.StepsLeft
K:
	m.G0 = z - -64
	wA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < wA {
		x = f
		I = o
		goto i
	}
	qR = oy + 1
	wB = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	if qR < wB {
		gl = gl + 4
		gm = gm - -64
		oy = qR
		goto iL
	}
	w = f
	qS = o
	goto hD
iM:
	oA = dp + 10
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = oA
	dq = oA << 2
	gn = 25542640
	gp = *(*int32)(unsafe.Add(a, uint32(g)))
	if gp == gn {
		goto i2
	}
	if dq == 0 {
		goto i3
	}
	m.StepsLeft = b - 1
	uN = Fn1064(m, gp, dq)
	a = m.M
	b = m.StepsLeft
	gq = uN
i4:
	*(*int32)(unsafe.Add(a, uint32(g))) = gq
	bU = gq
	goto aC
i2:
	if dq == 0 {
		gq = gn
		goto i4
	}
	m.StepsLeft = b - 1
	oB = Fn1061(m, dq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = oB
	bU = oB
	goto aC
i3:
	m.StepsLeft = b - 1
	Fn1062(m, gp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = 25542640
	bU = gn
	goto aC
iN:
	uP = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(bU+uP<<2))) = 0
	uQ = *(*int32)(unsafe.Add(a, uint32(g)))
	dr = uQ
	goto iO
iQ:
	if ds != 0 {
		goto i5
	}
	oD = gs
i6:
	*(*int32)(unsafe.Add(a, uint32(A)+84)) = 0
	dt = oD
	goto iR
i5:
	uR = *(*int32)(unsafe.Add(a, uint32(ds)))
	uS = *(*int32)(unsafe.Add(a, uint32(uR)+4))
	m.StepsLeft = b - 1
	m.T0[uS].(func(*base.Module, int32))(m, ds)
	a = m.M
	b = m.StepsLeft
	uT = *(*int32)(unsafe.Add(a, uint32(A)+80))
	oD = uT
	goto i6
iS:
	uU = *(*int32)(unsafe.Add(a, uint32(dt)))
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+4))
	m.StepsLeft = b - 1
	m.T0[uV].(func(*base.Module, int32))(m, dt)
	a = m.M
	b = m.StepsLeft
	goto iT
iU:
	uW = *(*int32)(unsafe.Add(a, uint32(gt)))
	uX = *(*int32)(unsafe.Add(a, uint32(uW)+4))
	m.StepsLeft = b - 1
	m.T0[uX].(func(*base.Module, int32))(m, gt)
	a = m.M
	b = m.StepsLeft
	goto iV
iX:
	ak = u3
	goto iY
iZ:
	u4 = *(*int32)(unsafe.Add(a, uint32(do)+16))
	if gu&2 != 0 {
		goto i7
	}
	gv = u4
i8:
	oJ = 0
	if oJ < bV {
		goto i9
	}
	bh = oJ
ja:
	gw = ak - bh
	if gw <= 0 {
		bX = ak
		goto aE
	}
	oK = 1
	if bh < ak {
		goto jb
	}
	oL = ak
jc:
	bW = oL << 1
	oM = ak<<(uint(oK)%32) - bh<<(uint(oK)%32)
jd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u5 = int32(*(*uint16)(unsafe.Add(a, uint32(bW+gv))))
	if u5 != 59 {
		goto je
	}
	if bW == -2 {
		bX = ak
		goto aE
	}
	bX = bW >> 1
aE:
	gx = bX - bV
	gy = 0
	oP = int32(*(*uint16)(unsafe.Add(a, uint32(z)+4)))
	if oP&1 != 0 {
		goto jf
	}
	u7 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	oQ = base.I32_extend16_s(oP)
	if oQ < 0 {
		goto jg
	}
	oR = oQ >> 5
jh:
	oS = oR
ji:
	if gx < gw {
		goto jj
	}
	oT = gw
jk:
	oU = 0
	if oU <= gx {
		goto jl
	}
	oV = oU
jm:
	m.StepsLeft = b - 1
	u8 = Fn8759(m, z, gy, oS, gv, bh, oV)
	a = m.M
	b = m.StepsLeft
	oW = *(*int32)(unsafe.Add(a, uint32(K)+72))
	if oW == 0 {
		bY = gy
		goto bk
	}
	oX = *(*int32)(unsafe.Add(a, uint32(g)))
	if oX == 0 {
		bY = gy
		goto bk
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(oX+oW<<2-4)))
	bY = u9
bk:
	oY = *(*int32)(unsafe.Add(a, uint32(K)+104))
	va = m.G0
	q = va - 144
	m.G0 = q
	vb = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < vb {
		goto M
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 96)
	a = m.M
	b = m.StepsLeft
	if d != 0 {
		goto jn
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 7
M:
	m.G0 = q + 144
	wl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if wl <= 0 {
		bV = bX + 1
		goto iW
	}
	goto L
i7:
	gv = do + 6
	goto i8
i9:
	bh = bV
	goto ja
jb:
	oL = bh
	goto jc
je:
	oN = 2
	oO = oM - oN
	if oO != 0 {
		bW = bW + oN
		oM = oO
		goto jd
	}
	bX = ak
	goto aE
jf:
	u6 = 2
	*(*uint16)(unsafe.Add(a, uint32(z)+4)) = uint16(u6)
	oS = 0
	goto ji
jg:
	oR = u7
	goto jh
jj:
	oT = gx
	goto jk
jl:
	oV = oT
	goto jm
aF:
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+80))
	dR = *(*int32)(unsafe.Add(a, uint32(d)+84))
	if g0 != dR {
		goto jo
	}
	dS = g0
jp:
	if dS != 0 {
		goto jq
	}
jr:
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = 0
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if g1 != 0 {
		goto js
	}
jt:
	*(*int32)(unsafe.Add(a, uint32(gz))) = 25837860
	qH = 0
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = qH
	wh = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if wh&4 == qH {
		goto aG
	}
	wi = *(*int32)(unsafe.Add(a, uint32(d)+32))
	qI = wi - 4
	wj = *(*int32)(unsafe.Add(a, uint32(qI)))
	qJ = wj - 1
	*(*int32)(unsafe.Add(a, uint32(qI))) = qJ
	if qJ != 0 {
		goto aG
	}
	wk = *(*int32)(unsafe.Add(a, uint32(d)+32))
	qK = wk - 4
	if qK == 25542640 {
		goto aG
	}
	m.StepsLeft = b - 1
	Fn1062(m, qK)
	a = m.M
	b = m.StepsLeft
aG:
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
	goto M
N:
	dQ = q + 76
	*(*int32)(unsafe.Add(a, uint32(dQ))) = 25837860
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(dQ)+4)))
	if v6&4 == 0 {
		goto aH
	}
	v7 = *(*int32)(unsafe.Add(a, uint32(dQ)+16))
	qD = v7 - 4
	v8 = *(*int32)(unsafe.Add(a, uint32(qD)))
	qE = v8 - 1
	*(*int32)(unsafe.Add(a, uint32(qD))) = qE
	if qE != 0 {
		goto aH
	}
	v9 = *(*int32)(unsafe.Add(a, uint32(dQ)+16))
	qF = v9 - 4
	if qF == 25542640 {
		goto aH
	}
	m.StepsLeft = b - 1
	Fn1062(m, qF)
	a = m.M
	b = m.StepsLeft
aH:
	m.StepsLeft = b - 1
	Fn10219(m, q+140)
	a = m.M
	b = m.StepsLeft
	goto aF
bl:
	xk = *(*int64)(unsafe.Add(a, uint32(d)))
	if 0 <= xk {
		goto ju
	}
	m.StepsLeft = b - 1
	Fn10209(m, K, d)
	a = m.M
	b = m.StepsLeft
	goto M
O:
	bj = q + 76
	gO = 0
	pX = int32(*(*uint16)(unsafe.Add(a, uint32(bj)+4)))
	if pX&1 != 0 {
		goto jv
	}
	vK = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	pY = base.I32_extend16_s(pX)
	if pY < 0 {
		goto jw
	}
	pZ = pY >> 5
jx:
	p0 = pZ
jy:
	vL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p1 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if p1&2 != 0 {
		goto jz
	}
	p2 = vL
jA:
	vM = *(*int32)(unsafe.Add(a, uint32(e)+8))
	p3 = base.I32_extend16_s(p1)
	if p3 < 0 {
		goto jB
	}
	dH = p3 >> 5
jC:
	if gO < dH {
		goto jD
	}
	gP = dH
jE:
	p4 = dH - gP
	if L < p4 {
		goto jF
	}
	p5 = p4
jG:
	p6 = 0
	if p6 <= L {
		goto jH
	}
	p7 = p6
jI:
	m.StepsLeft = b - 1
	vN = Fn8759(m, bj, gO, p0, p2, gP, p7)
	a = m.M
	b = m.StepsLeft
	gQ = L + 1
	if bi < 0 {
		goto jJ
	}
	p8 = bi
jK:
	dI = L ^ -1 + p8
	if dI != 0 {
		goto jL
	}
jM:
	dK = aI + 1
	vR = *(*int32)(unsafe.Add(a, uint32(e)+8))
	qi = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if qi < 0 {
		goto jN
	}
	gS = qi >> 5
jO:
	if dK < gS {
		goto jP
	}
jQ:
	m.StepsLeft = b - 1
	Fn10216(m, d, K, q+76, bY, l4)
	a = m.M
	b = m.StepsLeft
	vV = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < vV {
		goto N
	}
	if aU == 0 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(q)+140)) = 0
	xj = *(*int64)(unsafe.Add(a, uint32(aU)))
	if 0 <= xj {
		goto jR
	}
	m.StepsLeft = b - 1
	Fn10209(m, K, aU)
	a = m.M
	b = m.StepsLeft
bm:
	dO = q + 76
	*(*int32)(unsafe.Add(a, uint32(dO))) = 25837860
	vZ = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+4)))
	if vZ&4 == 0 {
		goto aI
	}
	v0 = *(*int32)(unsafe.Add(a, uint32(dO)+16))
	qw = v0 - 4
	v1 = *(*int32)(unsafe.Add(a, uint32(qw)))
	qx = v1 - 1
	*(*int32)(unsafe.Add(a, uint32(qw))) = qx
	if qx != 0 {
		goto aI
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(dO)+16))
	qy = v2 - 4
	if qy == 25542640 {
		goto aI
	}
	m.StepsLeft = b - 1
	Fn1062(m, qy)
	a = m.M
	b = m.StepsLeft
aI:
	m.StepsLeft = b - 1
	Fn10219(m, q+140)
	a = m.M
	b = m.StepsLeft
	goto bl
jS:
	dZ = *(*int64)(unsafe.Add(a, uint32(d)))
	if 0 <= dZ {
		goto jT
	}
	switch base.I32_wrap_i64(dZ) + 4 {
	case 0:
		goto jU
	default:
	case 2:
		goto jV
	}
P:
	vw = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = vw
	vx = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	*(*uint16)(unsafe.Add(a, uint32(aJ)+12)) = uint16(vx)
	pv = q + 76
	pw = 0
	if L != 0 {
		goto jW
	}
jX:
	if 0 <= bi {
		goto jY
	}
jZ:
	dE = aI + 1
	vE = *(*int32)(unsafe.Add(a, uint32(e)+8))
	pN = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if pN < 0 {
		goto j0
	}
	gM = pN >> 5
j1:
	if dE < gM {
		goto j2
	}
j3:
	m.StepsLeft = b - 1
	Fn10216(m, aJ, K, q+76, bY, l4)
	a = m.M
	b = m.StepsLeft
	vI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < vI {
		goto N
	}
	aU = aJ
	goto O
bn:
	*(*int32)(unsafe.Add(a, uint32(l4))) = pu
	goto N
bo:
	m.StepsLeft = b - 1
	J = Fn1061(m, 96)
	a = m.M
	b = m.StepsLeft
	if J == 0 {
		goto j4
	}
	po = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+16)) = uint16(po)
	pp = 25837860
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = pp
	*(*uint16)(unsafe.Add(a, uint32(J)+20)) = uint16(po)
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = pp
	*(*int64)(unsafe.Add(a, uint32(J)+8)) = 10
	rq = 0
	*(*int64)(unsafe.Add(a, uint32(J))) = rq
	b0 = q + 12
	pq = 0
	m.StepsLeft = b - 1
	vo = Fn8750(m, J+16, b0, pq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(J)+92)) = pq
	*(*int32)(unsafe.Add(a, uint32(J)+88)) = oY
	*(*int64)(unsafe.Add(a, uint32(J)+80)) = rq
	vp = int32(*(*uint16)(unsafe.Add(a, uint32(J)+20)))
	if 32 <= uint32(vp) {
		goto j5
	}
j6:
	m.StepsLeft = b - 1
	Fn10217(m, q+140, J)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b0))) = 25837860
	vq = int32(*(*uint8)(unsafe.Add(a, uint32(b0)+4)))
	if vq&4 == 0 {
		goto Q
	}
	vr = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	pr = vr - 4
	vs = *(*int32)(unsafe.Add(a, uint32(pr)))
	ps = vs - 1
	*(*int32)(unsafe.Add(a, uint32(pr))) = ps
	if ps != 0 {
		goto Q
	}
	vt = *(*int32)(unsafe.Add(a, uint32(b0)+16))
	pt = vt - 4
	if pt == 25542640 {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn1062(m, pt)
	a = m.M
	b = m.StepsLeft
Q:
	vu = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < vu {
		goto N
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+140))
	if aJ != 0 {
		goto jS
	}
	pu = 7
	goto bn
j7:
	switch base.I32_wrap_i64(hm) + 4 {
	case 0, 2:
		goto bo
	default:
		aU = 0
		goto O
	}
jn:
	vc = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+20)) = uint16(vc)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25837860
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 10
	rj = 0
	*(*int64)(unsafe.Add(a, uint32(d))) = rj
	oZ = 0
	m.StepsLeft = b - 1
	gz = Fn8750(m, d+16, z, oZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = oZ
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = oY
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = rj
	vd = int32(*(*uint16)(unsafe.Add(a, uint32(d)+20)))
	if 32 <= uint32(vd) {
		goto j8
	}
j9:
	ve = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ve {
		goto aF
	}
	o0 = 0
	m.StepsLeft = b - 1
	e = Fn8750(m, z, gz, o0)
	a = m.M
	b = m.StepsLeft
	vf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	o1 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	o2 = base.I32_extend16_s(o1)
	if o2 < o0 {
		goto ka
	}
	al = o2 >> 5
kb:
	if al <= 0 {
		goto R
	}
	vg = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if o1&2 != 0 {
		goto kc
	}
	du = vg
kd:
	o3 = 1
	o4 = al >> 31 & al << (uint(o3) % 32)
	dv = o4
	o5 = al << (uint(o3) % 32)
ke:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vh = int32(*(*uint16)(unsafe.Add(a, uint32(dv+du))))
	if vh != 91 {
		goto kf
	}
	L = dv >> 1
	if L < 0 {
		goto R
	}
	o8 = al << 1
	dw = du + o4
kg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vi = int32(*(*uint16)(unsafe.Add(a, uint32(dw))))
	if vi == 93 {
		gA = dw
		goto kh
	}
	o9 = 2
	pa = o8 - o9
	if pa != 0 {
		o8 = pa
		dw = dw + o9
		goto kg
	}
	gA = 0
kh:
	if gA != 0 {
		goto ki
	}
	aI = -1
kj:
	if aI < L {
		goto R
	}
	rk = *(*int64)(unsafe.Add(a, uint32(d)))
	if 0 < rk {
		goto kk
	}
	pb = base.I32_wrap_i64(rk)
kl:
	pc = pb + 6
	if base.B2i32(5 < uint32(pc))|base.B2i32(int32(1)<<(uint(pc)%32)&43 == 0) != 0 {
		goto km
	}
R:
	m.StepsLeft = b - 1
	Fn10216(m, d, K, e, bY, l4)
	a = m.M
	b = m.StepsLeft
	vj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < vj {
		goto aF
	}
	goto bl
j8:
	m.StepsLeft = b - 1
	Fn10215(m, d, gz, l4)
	a = m.M
	b = m.StepsLeft
	goto j9
km:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(q)+140)) = bZ
	pd = 2
	*(*uint16)(unsafe.Add(a, uint32(q)+80)) = uint16(pd)
	*(*int32)(unsafe.Add(a, uint32(q)+76)) = 25837860
	pe = 124
	vk = m.G0
	gB = vk - 16
	m.G0 = gB
	vl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	vm = *(*int32)(unsafe.Add(a, uint32(e)+8))
	pf = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	*(*uint16)(unsafe.Add(a, uint32(gB)+14)) = uint16(pe)
	if pf&pd != 0 {
		goto kn
	}
	gC = vl
ko:
	pg = base.I32_extend16_s(pf)
	if pg < 0 {
		goto kp
	}
	dx = pg >> 5
kq:
	if bZ < dx {
		goto kr
	}
	gD = dx
ks:
	ph = dx - gD
	if al < ph {
		goto kt
	}
	pi = ph
ku:
	pj = 0
	if pj <= al {
		goto kv
	}
	gE = pj
kw:
	if gE <= 0 {
		dz = bZ
		goto bp
	}
	dy = gC + gD<<1
	pk = gE << 1
kx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vn = int32(*(*uint16)(unsafe.Add(a, uint32(dy))))
	if pe == vn {
		goto ky
	}
	pl = 2
	pm = pk - pl
	if pm != 0 {
		dy = dy + pl
		pk = pm
		goto kx
	}
	dz = bZ
bp:
	m.G0 = gB + 16
	if dz != 0 {
		goto kz
	}
	bi = -1
kA:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if dA == 0 {
		goto kB
	}
	rl = base.I64_extend_i32_u(dA)
	gF = int32(*(*uint16)(unsafe.Add(a, uint32(d)+12)))
	if gF&1 != 0 {
		goto kC
	}
	hk = 1
kD:
	if uint32(gF) < 2 {
		dY = hk
		goto bq
	}
	gG = gF
	rm = hk
	hl = rl
kE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rn = hl * hl
	if gG&2 != 0 {
		goto kF
	}
	ro = 1
kG:
	rp = ro * rm
	pn = gG & 65535
	if 3 < uint32(pn) {
		gG = int32(uint32(pn) >> 1)
		rm = rp
		hl = rn
		goto kE
	}
	dY = rp
bq:
	hm = *(*int64)(unsafe.Add(a, uint32(d)))
	if hm <= 0 {
		goto j7
	}
	gH = 0
	if base.B2i32(dA == gH)|base.B2i32(base.B2i32(dY == 0) == gH) == gH {
		pu = 65810
		goto bn
	}
	gI = 0
	if dA == gI {
		aU = gI
		goto O
	}
	xh = base.I64_rem_u_s(hm, dY)
	if base.B2i32(xh == 0) == 0 {
		aU = gI
		goto O
	}
	goto bo
ka:
	al = vf
	goto kb
kc:
	du = e + 6
	goto kd
kf:
	o6 = 2
	o7 = o5 - o6
	if o7 != 0 {
		dv = dv + o6
		o5 = o7
		goto ke
	}
	goto R
ki:
	aI = (gA - du) >> 1
	goto kj
kk:
	pb = -7
	goto kl
kn:
	gC = e + 6
	goto ko
kp:
	dx = vm
	goto kq
kr:
	gD = bZ
	goto ks
kt:
	pi = al
	goto ku
kv:
	gE = pi
	goto kw
ky:
	dz = dy
	goto bp
kz:
	bi = (dz - gC) >> 1
	goto kA
kB:
	dY = 0
	goto bq
kC:
	hk = rl
	goto kD
kF:
	ro = rn
	goto kG
j4:
	m.StepsLeft = b - 1
	Fn10217(m, q+140, 0)
	a = m.M
	b = m.StepsLeft
	goto Q
j5:
	m.StepsLeft = b - 1
	Fn10215(m, J, vo, l4)
	a = m.M
	b = m.StepsLeft
	goto j6
jT:
	*(*int64)(unsafe.Add(a, uint32(aJ))) = dZ
	vv = int32(*(*uint8)(unsafe.Add(a, uint32(K)+120)))
	if vv != 0 {
		goto P
	}
	xi = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(d))) = xi + 1
	goto P
jU:
	*(*int64)(unsafe.Add(a, uint32(aJ))) = dZ
	*(*int64)(unsafe.Add(a, uint32(d))) = -2
	goto P
jV:
	*(*int64)(unsafe.Add(a, uint32(aJ))) = -3
	goto P
jW:
	vy = *(*int32)(unsafe.Add(a, uint32(e)+16))
	px = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if px&2 != 0 {
		goto kH
	}
	py = vy
kI:
	vz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	pz = base.I32_extend16_s(px)
	if pz < 0 {
		goto kJ
	}
	dB = pz >> 5
kK:
	if pw < dB {
		goto kL
	}
	gJ = dB
kM:
	pA = dB - gJ
	if L < pA {
		goto kN
	}
	pB = pA
kO:
	pC = 0
	if pC <= L {
		goto kP
	}
	pD = pC
kQ:
	m.StepsLeft = b - 1
	vA = Fn8749(m, pv, py, gJ, pD)
	a = m.M
	b = m.StepsLeft
	goto jX
kH:
	py = e + 6
	goto kI
kJ:
	dB = vz
	goto kK
kL:
	gJ = pw
	goto kM
kN:
	pB = L
	goto kO
kP:
	pD = pB
	goto kQ
jY:
	gK = bi + 1
	dC = aI + (bi ^ -1)
	if dC != 0 {
		goto kR
	}
kS:
	goto jZ
kR:
	vB = *(*int32)(unsafe.Add(a, uint32(e)+16))
	pE = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if pE&2 != 0 {
		goto kT
	}
	pF = vB
kU:
	vC = *(*int32)(unsafe.Add(a, uint32(e)+8))
	pG = base.I32_extend16_s(pE)
	if pG < 0 {
		goto kV
	}
	dD = pG >> 5
kW:
	if gK < dD {
		goto kX
	}
	pH = dD
kY:
	pI = 0
	if pI <= gK {
		goto kZ
	}
	gL = pI
k0:
	pJ = dD - gL
	if dC < pJ {
		goto k1
	}
	pK = pJ
k2:
	pL = 0
	if pL <= dC {
		goto k3
	}
	pM = pL
k4:
	m.StepsLeft = b - 1
	vD = Fn8749(m, pv, pF, gL, pM)
	a = m.M
	b = m.StepsLeft
	goto kS
kT:
	pF = e + 6
	goto kU
kV:
	dD = vC
	goto kW
kX:
	pH = gK
	goto kY
kZ:
	gL = pH
	goto k0
k1:
	pK = dC
	goto k2
k3:
	pM = pK
	goto k4
j0:
	gM = vE
	goto j1
j2:
	dF = gM + (aI ^ -1)
	if dF != 0 {
		goto k5
	}
k6:
	goto j3
k5:
	vF = *(*int32)(unsafe.Add(a, uint32(e)+16))
	pO = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if pO&2 != 0 {
		goto k7
	}
	pP = vF
k8:
	vG = *(*int32)(unsafe.Add(a, uint32(e)+8))
	pQ = base.I32_extend16_s(pO)
	if pQ < 0 {
		goto k9
	}
	dG = pQ >> 5
la:
	if dE < dG {
		goto lb
	}
	pR = dG
lc:
	pS = 0
	if pS <= dE {
		goto ld
	}
	gN = pS
le:
	pT = dG - gN
	if dF < pT {
		goto lf
	}
	pU = pT
lg:
	pV = 0
	if pV <= dF {
		goto lh
	}
	pW = pV
li:
	m.StepsLeft = b - 1
	vH = Fn8749(m, q+76, pP, gN, pW)
	a = m.M
	b = m.StepsLeft
	goto k6
k7:
	pP = e + 6
	goto k8
k9:
	dG = vG
	goto la
lb:
	pR = dE
	goto lc
ld:
	gN = pR
	goto le
lf:
	pU = dF
	goto lg
lh:
	pW = pU
	goto li
jv:
	vJ = 2
	*(*uint16)(unsafe.Add(a, uint32(bj)+4)) = uint16(vJ)
	p0 = 0
	goto jy
jw:
	pZ = vK
	goto jx
jz:
	p2 = e + 6
	goto jA
jB:
	dH = vM
	goto jC
jD:
	gP = gO
	goto jE
jF:
	p5 = L
	goto jG
jH:
	p7 = p5
	goto jI
jJ:
	p8 = aI
	goto jK
jL:
	vO = *(*int32)(unsafe.Add(a, uint32(e)+16))
	p9 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if p9&2 != 0 {
		goto lj
	}
	qa = vO
lk:
	vP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	qb = base.I32_extend16_s(p9)
	if qb < 0 {
		goto ll
	}
	dJ = qb >> 5
lm:
	if gQ < dJ {
		goto ln
	}
	qc = dJ
lo:
	qd = 0
	if qd <= gQ {
		goto lp
	}
	gR = qd
lq:
	qe = dJ - gR
	if dI < qe {
		goto lr
	}
	qf = qe
ls:
	qg = 0
	if qg <= dI {
		goto lt
	}
	qh = qg
lu:
	m.StepsLeft = b - 1
	vQ = Fn8749(m, bj, qa, gR, qh)
	a = m.M
	b = m.StepsLeft
	goto jM
lj:
	qa = e + 6
	goto lk
ll:
	dJ = vP
	goto lm
ln:
	qc = gQ
	goto lo
lp:
	gR = qc
	goto lq
lr:
	qf = dI
	goto ls
lt:
	qh = qf
	goto lu
jN:
	gS = vR
	goto jO
jP:
	dL = gS + (aI ^ -1)
	if dL != 0 {
		goto lv
	}
lw:
	goto jQ
lv:
	vS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	qj = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if qj&2 != 0 {
		goto lx
	}
	qk = vS
ly:
	vT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	ql = base.I32_extend16_s(qj)
	if ql < 0 {
		goto lz
	}
	dM = ql >> 5
lA:
	if dK < dM {
		goto lB
	}
	qm = dM
lC:
	qn = 0
	if qn <= dK {
		goto lD
	}
	gT = qn
lE:
	qo = dM - gT
	if dL < qo {
		goto lF
	}
	qp = qo
lG:
	qq = 0
	if qq <= dL {
		goto lH
	}
	qr = qq
lI:
	m.StepsLeft = b - 1
	vU = Fn8749(m, bj, qk, gT, qr)
	a = m.M
	b = m.StepsLeft
	goto lw
lx:
	qk = e + 6
	goto ly
lz:
	dM = vT
	goto lA
lB:
	qm = dK
	goto lC
lD:
	gT = qm
	goto lE
lF:
	qp = dL
	goto lG
lH:
	qr = qp
	goto lI
jR:
	qs = *(*int32)(unsafe.Add(a, uint32(g)+4))
	vW = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if qs == vW {
		goto lJ
	}
	vY = *(*int32)(unsafe.Add(a, uint32(g)))
	b1 = vY
aJ:
	if b1 != 0 {
		goto lK
	}
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 0
lL:
	goto bm
lJ:
	qt = qs + 10
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = qt
	dN = qt << 2
	gU = 25542640
	gV = *(*int32)(unsafe.Add(a, uint32(g)))
	if gV == gU {
		goto lM
	}
	if dN == 0 {
		goto lN
	}
	m.StepsLeft = b - 1
	vX = Fn1064(m, gV, dN)
	a = m.M
	b = m.StepsLeft
	gW = vX
lO:
	*(*int32)(unsafe.Add(a, uint32(g))) = gW
	b1 = gW
	goto aJ
lM:
	if dN == 0 {
		gW = gU
		goto lO
	}
	m.StepsLeft = b - 1
	qu = Fn1061(m, dN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = qu
	b1 = qu
	goto aJ
lN:
	m.StepsLeft = b - 1
	Fn1062(m, gV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = 25542640
	b1 = gU
	goto aJ
lK:
	qv = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = qv + 1
	*(*int32)(unsafe.Add(a, uint32(b1+qv<<2))) = aU
	goto lL
ju:
	qz = *(*int32)(unsafe.Add(a, uint32(g)+4))
	v3 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if qz == v3 {
		goto lP
	}
	v5 = *(*int32)(unsafe.Add(a, uint32(g)))
	b2 = v5
aK:
	if b2 != 0 {
		goto lQ
	}
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = 0
lR:
	goto M
lP:
	qA = qz + 10
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = qA
	dP = qA << 2
	gX = 25542640
	gY = *(*int32)(unsafe.Add(a, uint32(g)))
	if gY == gX {
		goto lS
	}
	if dP == 0 {
		goto lT
	}
	m.StepsLeft = b - 1
	v4 = Fn1064(m, gY, dP)
	a = m.M
	b = m.StepsLeft
	gZ = v4
lU:
	*(*int32)(unsafe.Add(a, uint32(g))) = gZ
	b2 = gZ
	goto aK
lS:
	if dP == 0 {
		gZ = gX
		goto lU
	}
	m.StepsLeft = b - 1
	qB = Fn1061(m, dP)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = qB
	b2 = qB
	goto aK
lT:
	m.StepsLeft = b - 1
	Fn1062(m, gY)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = 25542640
	b2 = gX
	goto aK
lQ:
	qC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = qC + 1
	*(*int32)(unsafe.Add(a, uint32(b2+qC<<2))) = d
	goto lR
jo:
	if dR != 0 {
		goto lV
	}
	qG = g0
lW:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = 0
	dS = qG
	goto jp
lV:
	wa = *(*int32)(unsafe.Add(a, uint32(dR)))
	wb = *(*int32)(unsafe.Add(a, uint32(wa)+4))
	m.StepsLeft = b - 1
	m.T0[wb].(func(*base.Module, int32))(m, dR)
	a = m.M
	b = m.StepsLeft
	wc = *(*int32)(unsafe.Add(a, uint32(d)+80))
	qG = wc
	goto lW
jq:
	wd = *(*int32)(unsafe.Add(a, uint32(dS)))
	we = *(*int32)(unsafe.Add(a, uint32(wd)+4))
	m.StepsLeft = b - 1
	m.T0[we].(func(*base.Module, int32))(m, dS)
	a = m.M
	b = m.StepsLeft
	goto jr
js:
	wf = *(*int32)(unsafe.Add(a, uint32(g1)))
	wg = *(*int32)(unsafe.Add(a, uint32(wf)+4))
	m.StepsLeft = b - 1
	m.T0[wg].(func(*base.Module, int32))(m, g1)
	a = m.M
	b = m.StepsLeft
	goto jt
bj:
	wv = int32(*(*uint8)(unsafe.Add(a, uint32(K)+120)))
	qN = g2 + 1
	if qN != qL {
		g2 = qN
		aV = rw + base.I64_extend_i32_u(base.B2i32(wv == 0))
		goto i0
	}
	goto L
i1:
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = 10
	*(*int64)(unsafe.Add(a, uint32(am))) = aV
	if 0 < aV {
		goto lX
	}
	wt = 0
	*(*uint16)(unsafe.Add(a, uint32(am)+12)) = uint16(wt)
br:
	wu = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < wu {
		goto L
	}
	rw = aV
	goto bj
lX:
	m.StepsLeft = b - 1
	xl = Fn5608(m, base.F64_convert_i64_u(aV))
	a = m.M
	b = m.StepsLeft
	g3 = base.I32_trunc_sat_f64_s(base.F64_div(xl, float64(2.302585092994046)))
	if g3&1 != 0 {
		goto lY
	}
	ho = 10
lZ:
	g4 = g3 + 1
	if 2 <= uint32(g4&65535) {
		goto l0
	}
	rv = ho
l1:
	if aV < rv {
		goto l2
	}
	g6 = g4
l3:
	*(*uint16)(unsafe.Add(a, uint32(am)+12)) = uint16(g6)
	g7 = *(*int32)(unsafe.Add(a, uint32(am)+80))
	if g7 != 0 {
		goto l4
	}
l5:
	g8 = *(*int32)(unsafe.Add(a, uint32(am)+84))
	if g8 == 0 {
		goto br
	}
	wp = *(*int32)(unsafe.Add(a, uint32(am)+8))
	wq = int32(*(*int16)(unsafe.Add(a, uint32(am)+12)))
	wr = *(*int32)(unsafe.Add(a, uint32(g8)))
	ws = *(*int32)(unsafe.Add(a, uint32(wr)+16))
	m.StepsLeft = b - 1
	m.T0[ws].(func(*base.Module, int32, int32, int32, int32))(m, g8, wp, wq, l4)
	a = m.M
	b = m.StepsLeft
	goto br
lY:
	ho = 1
	goto lZ
l0:
	g5 = g4
	rr = ho
	hp = 10
l6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rs = hp * hp
	if g5&2 != 0 {
		goto l7
	}
	rt = 1
l8:
	ru = rt * rr
	qM = g5 & 65535
	if 3 < uint32(qM) {
		g5 = int32(uint32(qM) >> 1)
		rr = ru
		hp = rs
		goto l6
	}
	rv = ru
	goto l1
l7:
	rt = rs
	goto l8
l2:
	g6 = g3
	goto l3
l4:
	wn = *(*int32)(unsafe.Add(a, uint32(g7)))
	wo = *(*int32)(unsafe.Add(a, uint32(wn)+16))
	m.StepsLeft = b - 1
	m.T0[wo].(func(*base.Module, int32, int32, int32, int32))(m, g7, 10, base.I32_extend16_s(g6), l4)
	a = m.M
	b = m.StepsLeft
	goto l5
hF:
	g9 = 0
l9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qT = g9 + 2
	wI = int32(*(*uint16)(unsafe.Add(a, uint32(g9+dU))))
	if wI != 0 {
		g9 = qT
		goto l9
	}
	qU = 1
	dV = (qT - 2) >> (uint(qU) % 32)
	if dV <= 1023 {
		goto ma
	}
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = dV
	qV = 65512
mb:
	*(*int32)(unsafe.Add(a, uint32(w)+96)) = dU
	*(*uint16)(unsafe.Add(a, uint32(w)+84)) = uint16(qV)
	*(*int32)(unsafe.Add(a, uint32(w)+92)) = dV + qU
	goto hG
ma:
	qV = dV<<5 | 8
	goto mb
bs:
	if dT == 0 {
		goto mc
	}
md:
	dX = w + 80
	*(*int32)(unsafe.Add(a, uint32(dX))) = 25837860
	wT = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+4)))
	if wT&4 == 0 {
		goto aL
	}
	wU = *(*int32)(unsafe.Add(a, uint32(dX)+16))
	rc = wU - 4
	wV = *(*int32)(unsafe.Add(a, uint32(rc)))
	rd = wV - 1
	*(*int32)(unsafe.Add(a, uint32(rc))) = rd
	if rd != 0 {
		goto aL
	}
	wW = *(*int32)(unsafe.Add(a, uint32(dX)+16))
	re = wW - 4
	if re == 25542640 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn1062(m, re)
	a = m.M
	b = m.StepsLeft
aL:
	rf = dT + 1
	wX = *(*int32)(unsafe.Add(a, uint32(l2)))
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+12))
	m.StepsLeft = b - 1
	wZ = m.T0[wY].(func(*base.Module, int32) int32)(m, l2)
	a = m.M
	b = m.StepsLeft
	if rf < wZ {
		dT = rf
		goto hE
	}
	goto y
hH:
	wL = *(*int32)(unsafe.Add(a, uint32(w)+88))
	hb = int32(*(*uint16)(unsafe.Add(a, uint32(w)+84)))
	qX = base.I32_extend16_s(hb)
	if qX < 0 {
		goto me
	}
	hc = qX >> 5
mf:
	qY = hc << 1
	wM = *(*int32)(unsafe.Add(a, uint32(w)+96))
	if hb&2 != 0 {
		goto mg
	}
	qZ = wM
mh:
	q0 = hb & 1
	bk = qW
	hd = ha + 4
mi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q1 = int32(*(*uint16)(unsafe.Add(a, uint32(bk)+8)))
	if q1&1 != 0 {
		goto mj
	}
	if q0 != 0 {
		goto aM
	}
	wN = *(*int32)(unsafe.Add(a, uint32(bk)+12))
	he = base.I32_extend16_s(q1)
	if he < 0 {
		goto mk
	}
	q2 = he >> 5
ml:
	if q2 != hc {
		goto aM
	}
	wO = *(*int32)(unsafe.Add(a, uint32(bk)+20))
	if he&2 != 0 {
		goto mm
	}
	q3 = wO
mn:
	hf = 0
	if qY == hf {
		hj = hf
		goto bt
	}
	hg = q3
	hh = qZ
	q4 = qY
mo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q5 = int32(*(*uint8)(unsafe.Add(a, uint32(hg))))
	q6 = int32(*(*uint8)(unsafe.Add(a, uint32(hh))))
	if q5 == q6 {
		goto mp
	}
	hj = q5 - q6
bt:
	if hj == 0 {
		goto bs
	}
aM:
	q8 = *(*int32)(unsafe.Add(a, uint32(hd)))
	if q8 != 0 {
		bk = q8
		hd = hd + 4
		goto mi
	}
	goto hI
me:
	hc = wL
	goto mf
mg:
	qZ = w + 86
	goto mh
mj:
	if q0 == 0 {
		goto aM
	}
	goto bs
mk:
	q2 = wN
	goto ml
mm:
	q3 = bk + 10
	goto mn
mp:
	hi = 1
	q7 = q4 - hi
	if q7 != 0 {
		hg = hg + hi
		hh = hh + hi
		q4 = q7
		goto mo
	}
	hj = hf
	goto bt
mc:
	*(*int32)(unsafe.Add(a, uint32(l0)+124)) = bk
	goto md
}
func Fn10900(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var P, gN, d, dP, G, bg, cr, q, bh, W, dQ, gO, cs, ct, c, dR int32
	var bi, bj, bk, u, bl, X, dS, dT, gP, cu, Y, r, dU, j, dV, gQ int32
	var dW, gR, gS, cv, dX, gT, dY, gU, gV, aM, at, gW, gX, bm, cw, v int32
	var bn, Z, dZ, d0, gY, gZ, bo, cx, w, bp, aa, d1, d2, ab, g, g0 int32
	var bq, d3, d4, l, aN, cy, cz, au, cA, d5, br, d6, cB, d7, aO, bs int32
	var g1, d8, d9, ea, eb, aP, cC, ec, av, n, bt, ed, aQ, bu, g2, ee int32
	var cD, ef, cE, cF, bv, aR, cG, bw, Q, eg, eh, ei, ej, aw, ek, el int32
	var bx, cH, em, en, eo, ep, eq, er, es, aS, cI, g3, et, aT, s, ax int32
	var eu, ev, ew, aU, by, g4, ex, R, ay, bz, ey, ez, eA, eB, eC, g5 int32
	var eD, eE, eF, eG, aV, g6, eH, bA, x, bB, ac, cJ, i, cK, eI, eJ int32
	var eK, ad, S, aW, g7, g8, eL, bC, g9, h, bD, eM, cL, az, bE, eN int32
	var eO, bF, ha, cM, cN, aX, eP, eQ, cO, cP, y, t, T, z, hb, aY int32
	var cQ, A, bG, ae, cR, hc, o, cS, eR, cT, eS, eT, eU, aZ, eV, eW int32
	var a0, eX, cU, a1, cV, bH, eY, af, bI, hd, eZ, bJ, H, e0, e1, cW int32
	var e2, he, cX, a2, cY, e3, e4, e5, cZ, B, e6, bK, hf, hg, hh, e7 int32
	var bL, c0, c1, a3, bM, bN, hi, aA, c2, C, bO, ag, c3, e8, e9, U int32
	var fa, fb, c4, fc, c5, hj, fd, fe, ff, fg, c6, aB, fh, c7, fi, c8 int32
	var c9, fj, da, fk, hk, hl, db, bP, D, bQ, ah, fl, dc, bR, bS, dd int32
	var de, bT, hm, fm, fn, bU, df, bV, hn, fo, aC, ho, dg, dh, bW, fp int32
	var fq, fr, bX, aD, fs, di, bY, dj, dk, ft, dl, ai, aj, a4, hp, a5 int32
	var dm, I, hq, dn, fu, fv, do, hr, hs, fw, fx, fy, ak, dp, al, bZ int32
	var fz, J, am, fA, a6, b0, aE, fB, b1, aF, b2, fC, ht, dq, fD, fE int32
	var b3, dr, hu, hv, a7, fF, fG, fH, ds, b4, b5, fI, hw, dt, fJ, fK int32
	var b6, du, hx, hy, a8, fL, hz, fM, fN, fO, dv, dw, dx, b7, a9, b8 int32
	var b9, dy, dz, fP, dA, ca, ba, cb, dB, K, hA, dC, hB, hC, fQ, dD int32
	var fR, an, fS, fT, dE, fU, fV, fW, fX, L, ao, p, aG, hD, fY, cc int32
	var fZ, f0, f1, dF, f2, cd, f3, f4, aH, ce, f5, f6, cf, f7, f8, bb int32
	var dG, f9, dH, E, cg, ap, ch, ci, ga, cj, F, ck, aq, dI, dJ, bc int32
	var cl, bd, gb, dK, aI, ar, hE, gc, as, N, gd, cm, ge, hF, dL, hG int32
	var aJ, aK, gf, hH, gg, e int32
	var hI, hJ, hK, hL, hM, hN, hO, gh, hP, hQ, gi, hR, cn, gj, gk, be float64
	var gl, bf, hS, gm, gn, hT, hU, gp, hV, hW, hX, hY, hZ, h0, h1, gq float64
	var gr, h2, h3, h4, f float64
	var dM, O, dN, k, co, dO, cp, cq, gs, V, gt, aL, gu, gv, gw, gx int64
	var gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, h5 int64
	_ = hm
	P = 0
	gN = m.G0
	d = gN - 848
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(l3))) = P
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = l1
	if l2 == P {
		goto aD
	}
	dP = l2 << 1
	G = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G&24 != 0 {
		goto aE
	}
	gO = int32(*(*uint16)(unsafe.Add(a, uint32(l1))))
	cs = gO
	ct = l1
aF:
	c = l1 + dP
	dR = cs & 65535
	switch dR - 43 {
	case 0, 2:
		goto aG
	default:
		cu = cs
		Y = ct
		r = P
	}
aH:
	dU = G & 64
	j = G & 4
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dV != 0 {
		goto aI
	}
	cv = cu
aJ:
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	if dX != 0 {
		goto aK
	}
	aM = cv
aL:
	at = G & 16
	if aM&65535 == 48 {
		goto aM
	}
	dg = Y
	dh = 0
	bW = aM
aN:
	if uint32((bW-48)&65535) <= 9 {
		goto aO
	}
	fp = 0
	al = fp
	bZ = dg
	fz = dh
	J = fp
	am = P
	fA = bW
	a6 = P
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = bZ
	b0 = 0
	aE = base.B2i32(al != b0) & fz
	if fA&65535 == 46 {
		goto aQ
	}
	fX = al
	L = bZ
	ao = b0
	p = am
	aG = a6
aR:
	if fX|(base.B2i32(aM&65535 == 48)|ao) == 0 {
		goto aS
	}
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(L))))
	if hD|32 == 101 {
		goto aT
	}
	bb = L
	dG = ao
aU:
	if G&20|base.B2i32(bb == c) != 0 {
		goto aV
	}
	hZ = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = hZ
a:
	m.G0 = e + 848
	m.StepsLeft = b
	return f
aD:
	hI = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	e = d
	f = hI
	goto a
aE:
	bg = P
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = l1 + bg
	q = int32(*(*uint16)(unsafe.Add(a, uint32(cr))))
	if 128 <= q {
		goto aX
	}
	if 33 <= uint32(q) {
		W = 0
		goto f
	}
	W = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(q)) % 64)))
f:
	if W&1 == 0 {
		goto aY
	}
	dQ = bg + 2
	if dP != dQ {
		bg = dQ
		goto aW
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2
	hJ = *(*float64)(unsafe.Add(a, uint32(l0)+8))
	e = d
	f = hJ
	goto a
aY:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = cr
	if G&8|base.B2i32(bg == 0) != 0 {
		cs = q
		ct = cr
		goto aF
	}
	hK = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = hK
	goto a
aX:
	bh = 1
	if q <= 8191 {
		goto aZ
	}
	switch q + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		W = bh
		goto f
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto M
	default:
	}
	if base.B2i32(q == 12288)|base.B2i32(q == 65279) != 0 {
		W = bh
		goto f
	}
M:
	W = 0
	goto f
aZ:
	if base.B2i32(q == 160)|base.B2i32(q == 5760) != 0 {
		W = bh
		goto f
	}
	if q != 6158 {
		goto M
	}
	W = bh
	goto f
aG:
	bi = ct + 2
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = bi
	if c != bi {
		goto a0
	}
a1:
	hL = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = hL
	goto a
a2:
	dT = 0
	if G&32|base.B2i32(bj == dT) == dT {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = bk
	gP = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	cu = gP
	Y = bk
	r = base.B2i32(dR == 45)
	goto aH
a0:
	bj = 0
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = bj + bi
	u = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if 128 <= u {
		goto a5
	}
	if 33 <= uint32(u) {
		X = 0
		goto g
	}
	X = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(u)) % 64)))
g:
	if X&1 == 0 {
		goto a2
	}
	dS = bj + 2
	if bi+dS != c {
		bj = dS
		goto a4
	}
	goto a1
a5:
	bl = 1
	if u <= 8191 {
		goto a6
	}
	switch u + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		X = bl
		goto g
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto N
	default:
	}
	if base.B2i32(u == 12288)|base.B2i32(u == 65279) != 0 {
		X = bl
		goto g
	}
N:
	X = 0
	goto g
a6:
	if base.B2i32(u == 160)|base.B2i32(u == 5760) != 0 {
		X = bl
		goto g
	}
	if u != 6158 {
		goto N
	}
	X = bl
	goto g
a3:
	hM = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = hM
	goto a
a7:
	h4 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = h4
	goto a
h:
	gf = d + 48
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = gf
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	gg = 0
	h2 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	h3 = Fn10898(m, d+40, gf+aK, r, hH, base.B2i32(j != gg), base.B2i32(at != gg), h2, d+47)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l3))) = (aJ - l1) >> 1
	e = d
	f = h3
	goto a
d:
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(d+48+N))) = uint8(gd)
	cm = N
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cm <= 0 {
		dL = gd
		goto a9
	}
	ge = cm - 1
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(cm+(d+47)))))
	if hF == 48 {
		cm = ge
		goto a8
	}
	dL = ge + 1
a9:
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = dL
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 48
	h5 = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = h5
	m.StepsLeft = b - 1
	gq = Fn10899(m, d+8, N-dL+as)
	a = m.M
	b = m.StepsLeft
	hG = *(*int32)(unsafe.Add(a, uint32(d)+844))
	*(*int32)(unsafe.Add(a, uint32(l3))) = (hG - l1) >> 1
	if r != 0 {
		goto ba
	}
	gr = gq
bb:
	e = d
	f = gr
	goto a
i:
	hE = 49
	*(*uint8)(unsafe.Add(a, uint32(d+48+ar))) = uint8(hE)
	gc = 1
	as = aI - gc
	N = ar + gc
	goto d
bc:
	gb = 1073741823
	if gb <= J {
		goto bd
	}
	dK = J
be:
	if a6&1 == 0 {
		as = dK
		N = am
		goto d
	}
	aI = dK
	ar = am
	goto i
bf:
	h1 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = h1
	goto a
z:
	if cl&1 == 0 {
		as = bd
		N = bc
		goto d
	}
	aI = bd
	ar = bc
	goto i
aO:
	fq = 0
	fr = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	bX = fq
	aD = dg
	fs = dh
	di = fq
	bY = P
	dj = bW
	dk = P
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bX <= 771 {
		goto bh
	}
	dl = bX
	ai = di + 1
	aj = bY
	a4 = base.B2i32(dj&65535 != 48) | dk
bi:
	if fs&1 != 0 {
		goto bj
	}
	a5 = 0
bk:
	if fr == 0 {
		goto bl
	}
	I = aD + 2
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	if uint32((hq-48)&65535) < 10 {
		goto bm
	}
	if I != c {
		ak = I
		goto v
	}
	dn = I
bn:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = dn
	if a5 != 0 {
		aJ = dn
		aK = aj
		goto h
	}
	fu = 1073741823
	if fu <= ai {
		goto bo
	}
	fv = ai
bp:
	bc = aj
	cl = a4
	bd = fv
	goto z
O:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2
	if r != 0 {
		goto bq
	}
	gn = float64(0)
br:
	e = d
	f = gn
	goto a
A:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = aC
	ho = int32(*(*uint16)(unsafe.Add(a, uint32(aC))))
	dg = aC
	dh = int32(uint32(cy&2) >> 1)
	bW = ho
	goto aN
bs:
	bV = l + 2
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bV == c {
		goto O
	}
	hn = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	fo = bV + 2
	if hn == 48 {
		bV = fo
		goto bt
	}
	aC = fo - 2
	goto A
P:
	*(*int32)(unsafe.Add(a, uint32(l3))) = l2
	if r != 0 {
		goto bu
	}
	gm = float64(0)
bv:
	e = d
	f = gm
	goto a
Q:
	hS = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = hS
	goto a
aM:
	ab = Y + 2
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = ab
	g = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	if g == 0 {
		goto bw
	}
	if ab == c {
		goto P
	}
	bq = Y + 4
	d3 = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+2)))
	if base.B2i32(bq == c)|base.B2i32(d3 != g) != 0 {
		l = ab
		aN = d3
		goto G
	}
	d4 = int32(*(*uint16)(unsafe.Add(a, uint32(bq))))
	if 9 < uint32((d4-48)&65535) {
		l = ab
		aN = g
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = bq
	l = bq
	aN = d4
G:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cy&129 != 0 {
		goto bx
	}
	if aN&65535 != 48 {
		aC = l
		goto A
	}
by:
	if g == 0 {
		goto bs
	}
	bR = l
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = bR + 2
	if bS == c {
		goto O
	}
	dd = int32(*(*uint16)(unsafe.Add(a, uint32(bR)+2)))
	de = bR + 4
	if c == de {
		goto bA
	}
	if g != dd&65535 {
		goto bB
	}
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(de))))
	hm = base.B2i32(uint32((bT-48)&65535) < 10)
	if uint32((bT-48)&65535) < 10 {
		goto bC
	}
	fm = bS
bD:
	if uint32((bT-48)&65535) < 10 {
		goto bE
	}
	fn = g
bF:
	bU = fm
	df = fn
R:
	if df&65535 == 48 {
		bR = bU
		goto bz
	}
	aC = bU
	goto A
bG:
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	m.StepsLeft = b - 1
	gZ = Fn10902(m, d+844, c, gY, dY)
	a = m.M
	b = m.StepsLeft
	if gZ == 0 {
		goto bH
	}
	bo = *(*int32)(unsafe.Add(a, uint32(d)+844))
	if G&20|base.B2i32(c == bo) == 0 {
		goto bI
	}
	if j|base.B2i32(bo == c) != 0 {
		goto bJ
	}
	cx = bo
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(*(*uint16)(unsafe.Add(a, uint32(cx))))
	if 128 <= w {
		goto bL
	}
	if 33 <= uint32(w) {
		aa = 0
		goto j
	}
	aa = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(w)) % 64)))
j:
	if aa&1 == 0 {
		goto Q
	}
	d1 = cx + 2
	if d1 != c {
		cx = d1
		goto bK
	}
	d2 = c
bM:
	*(*int32)(unsafe.Add(a, uint32(l3))) = (d2 - l1) >> 1
	if r != 0 {
		goto bN
	}
	gi = math.Float64frombits(uint64(0x7ff8000000000000))
bO:
	e = d
	f = gi
	goto a
bP:
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	m.StepsLeft = b - 1
	gX = Fn10902(m, d+844, c, gW, dW)
	a = m.M
	b = m.StepsLeft
	if gX == 0 {
		goto bQ
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+844))
	if G&20|base.B2i32(c == bm) == 0 {
		goto bR
	}
	if j|base.B2i32(bm == c) != 0 {
		goto bS
	}
	cw = bm
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(cw))))
	if 128 <= v {
		goto bU
	}
	if 33 <= uint32(v) {
		Z = 0
		goto k
	}
	Z = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(v)) % 64)))
k:
	if Z&1 == 0 {
		goto Q
	}
	dZ = cw + 2
	if dZ != c {
		cw = dZ
		goto bT
	}
	d0 = c
bV:
	*(*int32)(unsafe.Add(a, uint32(l3))) = (d0 - l1) >> 1
	if r != 0 {
		goto bW
	}
	gh = math.Float64frombits(uint64(0x7ff0000000000000))
bX:
	e = d
	f = gh
	goto a
aI:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	dW = base.B2i32(dU != 0)
	m.StepsLeft = b - 1
	gR = Fn10901(m, cu&65535, gQ, dW)
	a = m.M
	b = m.StepsLeft
	if gR != 0 {
		goto bP
	}
	gS = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	cv = gS
	goto aJ
aK:
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(dX))))
	dY = base.B2i32(dU != 0)
	m.StepsLeft = b - 1
	gU = Fn10901(m, cv&65535, gT, dY)
	a = m.M
	b = m.StepsLeft
	if gU != 0 {
		goto bG
	}
	gV = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	aM = gV
	goto aL
bQ:
	hN = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = hN
	goto a
bR:
	hO = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = hO
	goto a
bS:
	d0 = bm
	goto bV
bU:
	bn = 1
	if v <= 8191 {
		goto bY
	}
	switch v + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		Z = bn
		goto k
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto S
	default:
	}
	if base.B2i32(v == 12288)|base.B2i32(v == 65279) != 0 {
		Z = bn
		goto k
	}
S:
	Z = 0
	goto k
bY:
	if base.B2i32(v == 160)|base.B2i32(v == 5760) != 0 {
		Z = bn
		goto k
	}
	if v != 6158 {
		goto S
	}
	Z = bn
	goto k
bW:
	gh = math.Float64frombits(uint64(0xfff0000000000000))
	goto bX
bH:
	hP = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = hP
	goto a
bI:
	hQ = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = hQ
	goto a
bJ:
	d2 = bo
	goto bM
bL:
	bp = 1
	if w <= 8191 {
		goto bZ
	}
	switch w + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aa = bp
		goto j
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto T
	default:
	}
	if base.B2i32(w == 12288)|base.B2i32(w == 65279) != 0 {
		aa = bp
		goto j
	}
T:
	aa = 0
	goto j
bZ:
	if base.B2i32(w == 160)|base.B2i32(w == 5760) != 0 {
		aa = bp
		goto j
	}
	if w != 6158 {
		goto T
	}
	aa = bp
	goto j
bN:
	gi = math.Float64frombits(uint64(0xfff8000000000000))
	goto bO
bw:
	if ab == c {
		goto P
	}
	g0 = int32(*(*uint16)(unsafe.Add(a, uint32(ab))))
	l = ab
	aN = g0
	goto G
bx:
	cz = aN & 65535
	if cz == 48 {
		goto by
	}
	if base.B2i32(cz != 120)&base.B2i32(cz != 88) != 0 {
		aC = l
		goto A
	}
	au = l + 2
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = au
	if c == au {
		goto b0
	}
	if cy&128 != 0 {
		goto b1
	}
b2:
	eI = 0
	eJ = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	if uint32((eJ-48)&65535) < 10 {
		ad = eI
		S = d
		goto U
	}
	eK = eJ - 65
	if base.B2i32(38 <= uint32(eK&65535))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(270582939711))>>(uint(base.I64_extend_i32_u(eK))%64)))&1 == 0) != 0 {
		goto a7
	}
	ad = eI
	S = d
U:
	aW = 0
	g7 = base.B2i32(j != aW)
	g8 = base.B2i32(at != aW)
	cn = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	eL = 48
	bC = S + eL
	g9 = 1
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(g9)
	h = S + 844
	bD = *(*int32)(unsafe.Add(a, uint32(h)))
	eM = int32(*(*uint16)(unsafe.Add(a, uint32(bD))))
	if eM != eL {
		cO = bD
		cP = eM
		goto V
	}
	if g != 0 {
		goto b3
	}
	aX = bD + 2
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = aX
	if aX == c {
		goto W
	}
	eP = int32(*(*uint16)(unsafe.Add(a, uint32(aX))))
	eQ = aX + 2
	if eP == 48 {
		aX = eQ
		goto b4
	}
	cO = eQ - 2
	cP = eP
V:
	if ad|1 != 0 {
		goto b5
	}
	dM = 24
b6:
	y = cO
	t = cP
	T = 0
	z = aW
	O = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = base.B2i32(uint32((t-48)&65535) < 10)
	if uint32((t-48)&65535) < 10 {
		goto b7
	}
	aY = t & 65535
	if 97 <= uint32(aY) {
		goto b8
	}
	if 6 <= uint32((t-65)&65535) {
		goto X
	}
	dN = 4294967241
Y:
	if T != 0 {
		goto b9
	}
	o = z
ca:
	k = (dN+base.I64_extend_i32_u(t)&65535)&4294967295 + O<<4
	cS = base.I32_wrap_i64(k >> (uint(dM) % 64))
	if cS != 0 {
		goto cb
	}
	if g == 0 {
		goto cc
	}
	B = y + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = B
	e6 = 65535
	if base.B2i32(base.B2i32(96 < uint32(t&e6))|hb == 0)&base.B2i32(5 < uint32((t-65)&e6)) != 0 {
		goto cd
	}
	if B == c {
		U = o
		V = k
		goto e
	}
	bK = y + 4
	if c == bK {
		goto ce
	}
	hg = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	if g != hg {
		goto cf
	}
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(bK))))
	if uint32((e7-48)&65535) < 10 {
		bL = bK
		c0 = T
		c1 = o
		dO = k
		goto I
	}
	switch e7 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		bL = bK
		c0 = T
		c1 = o
		dO = k
		goto I
	default:
		a3 = B
		bM = T
		bN = o
		cp = k
	}
J:
	hi = int32(*(*uint16)(unsafe.Add(a, uint32(a3))))
	y = a3
	t = hi
	T = bM
	z = bN
	O = cp
	goto H
b0:
	hR = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = hR
	goto a
b1:
	cA = 0
	d5 = base.B2i32(j != cA)
	br = int32(*(*uint16)(unsafe.Add(a, uint32(au))))
	d6 = br - 48
	if g != 0 {
		goto cg
	}
	if uint32(d6&65535) < 10 {
		goto Z
	}
	d9 = 0
	switch br - 46 {
	case 0:
		cE = au
		cF = d9
		goto aa
	default:
		i = d9
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto Z
	}
b:
	cK = i
ab:
	if cK != 0 {
		ad = 1
		S = d
		goto U
	}
	goto b2
c:
	cK = 0
	goto ab
l:
	bz = 0
	if ay|32 != 112 {
		i = bz
		goto b
	}
	ey = 2
	ez = R + ey
	if ez == c {
		i = bz
		goto b
	}
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(ez))))
	switch eA - 43 {
	case 0, 2:
		goto ch
	default:
		eD = eA
		eE = ey
	}
ci:
	if 9 < uint32((eD-48)&65535) {
		i = bz
		goto b
	}
	eF = 1
	eG = R + eE + 2
	if eG == c {
		i = eF
		goto b
	}
	aV = eG
cj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g6 = int32(*(*uint16)(unsafe.Add(a, uint32(aV))))
	if uint32((g6-48)&65535) <= 9 {
		goto ck
	}
	if j != cA {
		cK = d5
		goto ab
	}
	if base.B2i32(at != cA) == 0 {
		i = d5
		goto b
	}
	if aV == c {
		i = 1
		goto b
	}
	bA = aV + 2
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(bA-2))))
	if 128 <= x {
		goto cm
	}
	if 33 <= uint32(x) {
		ac = 0
		goto m
	}
	ac = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(x)) % 64)))
m:
	cJ = ac & 1
	if cJ == 0 {
		i = cJ
		goto b
	}
	if bA != c {
		bA = bA + 2
		goto cl
	}
	i = cJ
	goto b
w:
	s = aT
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	eu = 65535
	ev = base.B2i32(uint32((ax-48)&eu) < 10)
	if ev|base.B2i32(uint32((ax-97)&eu) < 6) == 0 {
		goto cn
	}
	if base.B2i32(96 < uint32(ax))|ev|base.B2i32(uint32((ax-65)&65535) < 6) != 0 {
		goto ac
	}
	ew = s + 2
	if ew != c {
		s = ew
		goto n
	}
	goto c
ad:
	aS = aR + 4
	if c == aS {
		goto c
	}
	cI = aR + 6
	if cI == c {
		aT = aS
		goto w
	}
	g3 = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	if g3 != g {
		aT = aS
		goto w
	}
	et = int32(*(*uint16)(unsafe.Add(a, uint32(cI))))
	if uint32((et-48)&65535) < 10 {
		goto ae
	}
	switch et - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto ae
	default:
		aT = aS
		goto w
	}
af:
	if er != 0 {
		R = eq
		ay = es
		goto l
	}
	goto c
ag:
	if eo != 0 {
		R = en
		ay = ep
		goto l
	}
	goto c
co:
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(bv))))
	ek = 65535
	if base.B2i32(uint32((aw-48)&ek) < 10)|base.B2i32(uint32((aw-97)&ek) < 6) == 0 {
		goto cp
	}
cq:
	el = cE + 4
	if c == el {
		goto c
	}
	bx = el
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(bx))))
	if uint32((cH-48)&65535) < 10 {
		goto ah
	}
	switch cH - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto ah
	default:
		R = bx
		ay = cH
		goto l
	}
ai:
	bw = aR + 2
	if c == bw {
		goto c
	}
	Q = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	eg = Q - 48
	eh = 65535
	if base.B2i32(uint32(eg&eh) < 10)|base.B2i32(uint32((Q-97)&eh) < 6) == 0 {
		goto cs
	}
	ei = 65535
	if base.B2i32(uint32(eg&ei) < 10)|base.B2i32(96 < uint32(Q))|base.B2i32(uint32((Q-65)&ei) < 6) != 0 {
		goto ad
	}
	ej = aR + 4
	if ej != c {
		aT = ej
		goto w
	}
	goto c
aa:
	bv = cE + 2
	if bv != c {
		goto co
	}
	goto c
aj:
	ef = 1
	if g != 0 {
		aR = cD
		cG = ef
		goto ai
	}
	cE = cD
	cF = ef
	goto aa
o:
	n = av
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	if uint32((bt-48)&65535) < 10 {
		goto ak
	}
	switch bt - 46 {
	case 0:
		goto ct
	default:
		R = n
		ay = bt
		goto l
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto cu
	}
cg:
	if uint32(d6&65535) < 10 {
		goto al
	}
	cB = 0
	switch br - 46 {
	case 0:
		aR = au
		cG = cB
		goto ai
	default:
		i = cB
		goto b
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto cv
	}
al:
	aO = l + 4
	if c == aO {
		goto c
	}
	bs = l + 6
	if bs == c {
		av = aO
		goto o
	}
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(aO))))
	if g1 != g {
		av = aO
		goto o
	}
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(bs))))
	if uint32((d8-48)&65535) < 10 {
		goto cw
	}
	switch d8 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto cx
	default:
		av = aO
		goto o
	}
cv:
	if uint32((br-97)&65535) < 65510 {
		goto al
	}
	d7 = l + 4
	if d7 == c {
		i = cB
		goto b
	}
	av = d7
	goto o
cw:
	av = bs
	goto o
cx:
	av = bs
	goto o
Z:
	ea = 0
	eb = l + 4
	if eb == c {
		i = ea
		goto b
	}
	aP = eb
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	if uint32((cC-48)&65535) < 10 {
		goto am
	}
	switch cC - 46 {
	case 0:
		cD = aP
		goto aj
	default:
	case 19, 20, 21, 22, 23, 24, 51, 52, 53, 54, 55, 56:
		goto am
	}
	R = aP
	ay = cC
	goto l
am:
	ec = aP + 2
	if ec != c {
		aP = ec
		goto cy
	}
	i = ea
	goto b
ct:
	cD = n
	goto aj
ak:
	aQ = n + 2
	if c == aQ {
		goto c
	}
	bu = n + 4
	if bu == c {
		n = aQ
		goto p
	}
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(aQ))))
	if g2 != g {
		n = aQ
		goto p
	}
	ee = int32(*(*uint16)(unsafe.Add(a, uint32(bu))))
	if uint32((ee-48)&65535) < 10 {
		n = bu
		goto p
	}
	switch ee - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto cz
	default:
		n = aQ
		goto p
	}
cu:
	if uint32((bt-97)&65535) < 65510 {
		goto ak
	}
	ed = n + 2
	if ed != c {
		n = ed
		goto p
	}
	goto c
cz:
	n = bu
	goto p
cs:
	if uint32(Q) < 65 {
		en = bw
		eo = cG
		ep = Q
		goto ag
	}
	if 71 <= uint32(Q) {
		eq = bw
		er = cG
		es = Q
		goto af
	}
	goto ad
cp:
	if uint32(aw) < 65 {
		en = bv
		eo = cF
		ep = aw
		goto ag
	}
	if 70 < uint32(aw) {
		eq = bv
		er = cF
		es = aw
		goto af
	}
	goto cq
ah:
	em = bx + 2
	if em != c {
		bx = em
		goto cr
	}
	goto c
ae:
	aT = cI
	goto w
ac:
	aU = s + 2
	if c == aU {
		goto c
	}
	by = s + 4
	if by == c {
		s = aU
		goto n
	}
	g4 = int32(*(*uint16)(unsafe.Add(a, uint32(aU))))
	if g4 != g {
		s = aU
		goto n
	}
	ex = int32(*(*uint16)(unsafe.Add(a, uint32(by))))
	if uint32((ex-48)&65535) < 10 {
		s = by
		goto n
	}
	switch ex - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto cA
	default:
		s = aU
		goto n
	}
cn:
	if 6 <= uint32((ax-65)&65535) {
		R = s
		ay = ax
		goto l
	}
	goto ac
cA:
	s = by
	goto n
ch:
	eB = 4
	eC = R + eB
	if eC == c {
		i = bz
		goto b
	}
	g5 = int32(*(*uint16)(unsafe.Add(a, uint32(eC))))
	eD = g5
	eE = eB
	goto ci
ck:
	eH = aV + 2
	if eH != c {
		aV = eH
		goto cj
	}
	i = eF
	goto b
cm:
	bB = 1
	if x <= 8191 {
		goto cB
	}
	switch x + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ac = bB
		goto m
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto an
	default:
	}
	if base.B2i32(x == 12288)|base.B2i32(x == 65279) != 0 {
		ac = bB
		goto m
	}
an:
	ac = 0
	goto m
cB:
	if base.B2i32(x == 160)|base.B2i32(x == 5760) != 0 {
		ac = bB
		goto m
	}
	if x != 6158 {
		goto an
	}
	ac = bB
	goto m
B:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(S)+48)))
	if hl != 0 {
		e = S
		f = bf
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(S)+844))
	if base.B2i32(at == 0)|base.B2i32(c == db) != 0 {
		dc = db
		goto ao
	}
	bP = db
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = int32(*(*uint16)(unsafe.Add(a, uint32(bP))))
	if 128 <= D {
		goto cD
	}
	if 33 <= uint32(D) {
		ah = 0
		goto q
	}
	ah = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(D)) % 64)))
q:
	if ah&1 == 0 {
		dc = bP
		goto ao
	}
	fl = bP + 2
	if fl != c {
		bP = fl
		goto cC
	}
	dc = c
ao:
	*(*int32)(unsafe.Add(a, uint32(l3))) = (dc - l1) >> 1
	e = S
	f = bf
	goto a
W:
	hk = 0
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(hk)
	if r != 0 {
		goto cE
	}
	gl = float64(0)
cF:
	bf = gl
	goto B
b3:
	cL = bD
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	az = cL + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = az
	if az == c {
		goto W
	}
	bE = cL + 4
	if c == bE {
		goto cH
	}
	eN = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if g != eN {
		goto cI
	}
	eO = int32(*(*uint16)(unsafe.Add(a, uint32(bE))))
	if uint32((eO-48)&65535) < 10 {
		goto ap
	}
	switch eO - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto ap
	default:
		bF = az
	}
aq:
	ha = int32(*(*uint16)(unsafe.Add(a, uint32(bF))))
	cM = bF
	cN = ha
cJ:
	if cN&65535 == 48 {
		cL = cM
		goto cG
	}
	cO = cM
	cP = cN
	goto V
cH:
	bF = az
	goto aq
cI:
	cM = az
	cN = eN
	goto cJ
ap:
	*(*int32)(unsafe.Add(a, uint32(h))) = bE
	bF = bE
	goto aq
b5:
	dM = 53
	goto b6
x:
	bf = be
	goto B
ar:
	if aL != 0 {
		goto cK
	}
	fk = 0
cL:
	if fk == 0 {
		goto cM
	}
	m.StepsLeft = b - 1
	gj = Fn957(m, base.F64_convert_i64_s(aL), da)
	a = m.M
	b = m.StepsLeft
	if r != 0 {
		goto cN
	}
	gk = gj
cO:
	be = gk
	goto x
as:
	c4 = *(*int32)(unsafe.Add(a, uint32(h)))
	fc = c4 + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = fc
	c5 = 0
	hj = int32(*(*uint16)(unsafe.Add(a, uint32(c4)+2)))
	switch hj - 43 {
	case 0:
		fd = c5
		goto at
	default:
		ff = fc
		fg = c5
	case 2:
		goto cP
	}
cQ:
	c6 = ff
	aB = c5
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fh = int32(*(*uint16)(unsafe.Add(a, uint32(c6))))
	if uint32((fh-48)&65535) <= 9 {
		goto cS
	}
	c9 = aB
cT:
	if fg != 0 {
		goto cU
	}
	fj = c9
cV:
	da = fj + fb
	aL = gt
	goto ar
e:
	fa = 0
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(fa)
	if ad == fa {
		da = U
		aL = V
		goto ar
	}
	fb = U
	gt = V
	goto as
cW:
	if ad|g7 != 0 {
		goto K
	}
	if at != aW {
		goto cX
	}
	if aA != c {
		be = cn
		goto x
	}
K:
	e8 = 1
	e9 = e8 << (uint(aZ-e8) % 32)
	if e9 < eW {
		goto cY
	}
	if e9 != eW {
		cq = co
		goto au
	}
	cq = co + base.I64_extend_i32_u(base.I32_wrap_i64(co)|(cV^-1))&1
au:
	gs = int64(uint64(cq) >> (uint(dM) % 64))
	U = a1 + base.I32_wrap_i64(gs)&1
	V = cq >> (uint(gs&1) % 64)
	goto e
C:
	goto cW
cd:
	if B == c {
		U = o
		V = k
		goto e
	}
	a3 = B
	bM = T
	bN = o
	cp = k
	goto J
I:
	*(*int32)(unsafe.Add(a, uint32(h))) = bL
	a3 = bL
	bM = c0
	bN = c1
	cp = dO
	goto J
b7:
	dN = 4294967248
	goto Y
X:
	if ad != 0 {
		goto cZ
	}
c0:
	if j != aW {
		U = z
		V = O
		goto e
	}
	if g8 == 0 {
		be = cn
		goto x
	}
	if y == c {
		U = z
		V = O
		goto e
	}
	cQ = y
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = int32(*(*uint16)(unsafe.Add(a, uint32(cQ))))
	if 128 <= A {
		goto c2
	}
	if 33 <= uint32(A) {
		ae = 0
		goto r
	}
	ae = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(A)) % 64)))
r:
	if ae&1 == 0 {
		be = cn
		goto x
	}
	cR = cQ + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = cR
	if cR != c {
		cQ = cR
		goto c1
	}
	U = z
	V = O
	goto e
b8:
	if 103 <= uint32(aY) {
		goto X
	}
	dN = 4294967209
	goto Y
c3:
	hc = 0
	*(*uint8)(unsafe.Add(a, uint32(bC))) = uint8(hc)
	fb = z
	gt = O
	goto as
c4:
	bL = y + 2
	c0 = 1
	c1 = z
	dO = O
	goto I
cZ:
	if aY == 46 {
		goto c4
	}
	if base.B2i32(aY == 80)|base.B2i32(aY == 112) != 0 {
		goto c3
	}
	goto c0
c2:
	bG = 1
	if A <= 8191 {
		goto c5
	}
	switch A + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ae = bG
		goto r
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto av
	default:
	}
	if base.B2i32(A == 12288)|base.B2i32(A == 65279) != 0 {
		ae = bG
		goto r
	}
av:
	ae = 0
	goto r
c5:
	if base.B2i32(A == 160)|base.B2i32(A == 5760) != 0 {
		ae = bG
		goto r
	}
	if A != 6158 {
		goto av
	}
	ae = bG
	goto r
b9:
	o = z - 4
	goto ca
cb:
	eR = 1
	if 2 <= cS {
		goto c6
	}
	aZ = eR
c7:
	co = k >> (uint(base.I64_extend_i32_u(aZ)) % 64)
	eV = -1
	eW = base.I32_wrap_i64(k) & int32(int64(eV<<(uint(aZ)%32))^int64(eV))
	a0 = y
	eX = t
	cU = T
	a1 = aZ + o
	cV = 1
c8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g == 0 {
		goto c9
	}
	eY = eX & 65535
	if uint32(eY) < 58 {
		goto aw
	}
	switch eY - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto aw
	default:
	}
	bJ = a0 + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = bJ
	if bJ == c {
		aA = bJ
		goto C
	}
	H = bJ
y:
	if ad != 0 {
		goto da
	}
	cW = H
	e2 = cU
db:
	he = int32(*(*uint16)(unsafe.Add(a, uint32(cW))))
	cX = cW
	a2 = he
	cY = e2
dc:
	if uint32((a2-48)&65535) < 10 {
		goto ax
	}
	switch a2&65535 - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
		goto ax
	default:
		aA = cX
		goto C
	}
c6:
	cT = cS
	eS = eR
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = 1
	eU = eS + eT
	if 3 < uint32(cT) {
		cT = int32(uint32(cT) >> (uint(eT) % 32))
		eS = eU
		goto dd
	}
	aZ = eU
	goto c7
c9:
	bH = a0 + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = bH
	if bH != c {
		H = bH
		goto y
	}
	aA = bH
	goto C
aw:
	af = a0 + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = af
	if af == c {
		aA = af
		goto C
	}
	bI = a0 + 4
	if bI == c {
		H = af
		goto y
	}
	hd = int32(*(*uint16)(unsafe.Add(a, uint32(af))))
	if hd != g {
		H = af
		goto y
	}
	eZ = int32(*(*uint16)(unsafe.Add(a, uint32(bI))))
	if uint32((eZ-48)&65535) < 10 {
		goto de
	}
	switch eZ - 65 {
	case 0, 1, 2, 3, 4, 5, 32, 33, 34, 35, 36, 37:
	default:
		H = af
		goto y
	}
de:
	*(*int32)(unsafe.Add(a, uint32(h))) = bI
	H = bI
	goto y
da:
	e0 = int32(*(*uint16)(unsafe.Add(a, uint32(H))))
	if e0 != 46 {
		cX = H
		a2 = e0
		cY = cU
		goto dc
	}
	e1 = H + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = e1
	cW = e1
	e2 = 1
	goto db
ax:
	e3 = 2147483643
	if e3 <= a1 {
		goto df
	}
	e4 = a1
dg:
	if cY != 0 {
		goto dh
	}
	e5 = e4 + 4
di:
	a0 = cX
	eX = a2
	cU = cY
	a1 = e5
	cV = cV & base.B2i32(a2&65535 == 48)
	goto c8
df:
	e4 = e3
	goto dg
dh:
	e5 = a1
	goto di
cc:
	cZ = y + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = cZ
	if cZ != c {
		a3 = cZ
		bM = T
		bN = o
		cp = k
		goto J
	}
	U = o
	V = k
	goto e
ce:
	hf = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	y = B
	t = hf
	z = o
	O = k
	goto H
cf:
	hh = int32(*(*uint16)(unsafe.Add(a, uint32(B))))
	y = B
	t = hh
	z = o
	O = k
	goto H
cX:
	if aA == c {
		goto K
	}
	c2 = aA
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = int32(*(*uint16)(unsafe.Add(a, uint32(c2))))
	if 128 <= C {
		goto dk
	}
	if 33 <= uint32(C) {
		ag = 0
		goto s
	}
	ag = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(C)) % 64)))
s:
	if ag&1 == 0 {
		be = cn
		goto x
	}
	c3 = c2 + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = c3
	if c3 != c {
		c2 = c3
		goto dj
	}
	goto K
dk:
	bO = 1
	if C <= 8191 {
		goto dl
	}
	switch C + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ag = bO
		goto s
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto ay
	default:
	}
	if base.B2i32(C == 12288)|base.B2i32(C == 65279) != 0 {
		ag = bO
		goto s
	}
ay:
	ag = 0
	goto s
dl:
	if base.B2i32(C == 160)|base.B2i32(C == 5760) != 0 {
		ag = bO
		goto s
	}
	if C != 6158 {
		goto ay
	}
	ag = bO
	goto s
cY:
	cq = co + 1
	goto au
at:
	fe = c4 + 4
	*(*int32)(unsafe.Add(a, uint32(h))) = fe
	ff = fe
	fg = fd
	goto cQ
cP:
	fd = 1
	goto at
cS:
	c7 = c6 + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = c7
	fi = aB >> 31
	if uint32(aB^fi-fi) < 97201 {
		goto dm
	}
	c8 = aB
dn:
	if c7 != c {
		c6 = c7
		aB = c8
		goto cR
	}
	c9 = c8
	goto cT
dm:
	c8 = aB*10 + fh - 48
	goto dn
cU:
	fj = 0 - c9
	goto cV
cK:
	fk = da
	goto cL
cM:
	if r != 0 {
		goto do
	}
	gu = aL
dp:
	bf = base.F64_convert_i64_s(gu)
	goto B
do:
	if aL == 0 {
		bf = math.Float64frombits(uint64(0x8000000000000000))
		goto B
	}
	gu = 0 - aL
	goto dp
cN:
	gk = base.F64_neg(gj)
	goto cO
cE:
	gl = math.Float64frombits(uint64(0x8000000000000000))
	goto cF
cD:
	bQ = 1
	if D <= 8191 {
		goto dq
	}
	switch D + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ah = bQ
		goto q
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto az
	default:
	}
	if base.B2i32(D == 12288)|base.B2i32(D == 65279) != 0 {
		ah = bQ
		goto q
	}
az:
	ah = 0
	goto q
dq:
	if base.B2i32(D == 160)|base.B2i32(D == 5760) != 0 {
		ah = bQ
		goto q
	}
	if D != 6158 {
		goto az
	}
	ah = bQ
	goto q
bA:
	bU = bS
	df = dd
	goto R
bB:
	bU = bS
	df = dd
	goto R
bC:
	fm = de
	goto bD
bE:
	fn = bT
	goto bF
bu:
	gm = math.Float64frombits(uint64(0x8000000000000000))
	goto bv
bq:
	gn = math.Float64frombits(uint64(0x8000000000000000))
	goto br
dr:
	al = dl
	bZ = ak
	fz = a5
	J = ai
	am = aj
	fA = dp
	a6 = a4
	goto aP
bh:
	*(*uint8)(unsafe.Add(a, uint32(d+48+bY))) = uint8(dj)
	ft = 1
	dl = bX + ft
	ai = di
	aj = bY + ft
	a4 = dk
	goto bi
bj:
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(aD))))
	a5 = base.B2i32(uint32(hp) < 56)
	goto bk
v:
	dp = int32(*(*uint16)(unsafe.Add(a, uint32(ak))))
	if uint32((dp-48)&65535) < 10 {
		bX = dl
		aD = ak
		fs = a5
		di = ai
		bY = aj
		dj = dp
		dk = a4
		goto bg
	}
	goto dr
bm:
	if c == I {
		goto ds
	}
	do = aD + 4
	if c == do {
		goto dt
	}
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(I))))
	if fr != hr {
		goto du
	}
	hs = int32(*(*uint16)(unsafe.Add(a, uint32(do))))
	if uint32((hs-48)&65535) < 10 {
		goto dv
	}
	fw = I
dw:
	ak = fw
	goto v
bl:
	dm = aD + 2
	if dm == c {
		dn = dm
		goto bn
	}
	ak = dm
	goto v
bo:
	fv = fu
	goto bp
dx:
	fx = 1073741823
	if fx <= ai {
		goto dy
	}
	fy = ai
dz:
	bc = aj
	cl = a4
	bd = fy
	goto z
ds:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = I
	if a5 == 0 {
		goto dx
	}
	aJ = c
	aK = aj
	goto h
dt:
	ak = I
	goto v
du:
	ak = I
	goto v
dv:
	fw = do
	goto dw
dy:
	fy = fx
	goto dz
aQ:
	fB = 0
	if base.B2i32(aE == fB)|j == fB {
		goto dA
	}
	if aE != 0 {
		aJ = bZ
		aK = am
		goto h
	}
	b1 = d + 844
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+32)))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	if aF == 0 {
		goto dB
	}
	ht = int32(*(*uint16)(unsafe.Add(a, uint32(b2))))
	dq = b2 + 2
	*(*int32)(unsafe.Add(a, uint32(b1))) = dq
	fD = base.B2i32(c == dq)
	fE = (ht - 58) & 65535
	if base.B2i32(uint32(fE) < 65526)|fD != 0 {
		a7 = fD | base.B2i32(65525 < uint32(fE))
		goto D
	}
	b3 = 0
	dr = b2 + 4
	if c == dr {
		a7 = b3
		goto D
	}
	hu = int32(*(*uint16)(unsafe.Add(a, uint32(dq))))
	if hu != aF {
		a7 = b3
		goto D
	}
	hv = int32(*(*uint16)(unsafe.Add(a, uint32(dr))))
	if 9 < uint32((hv-48)&65535) {
		a7 = b3
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = dr
	a7 = b3
D:
	fF = a7
dC:
	if fF != 0 {
		goto dD
	}
	fG = *(*int32)(unsafe.Add(a, uint32(d)+844))
	fH = int32(*(*uint16)(unsafe.Add(a, uint32(fG))))
	if al|base.B2i32(fH != 48) == 0 {
		goto dE
	}
	dv = fG
	dw = b0
	dx = fH
dF:
	if uint32((dx-48)&65535) <= 9 {
		goto dG
	}
	fT = al
	dE = dv
	fU = dw
	fV = am
	fW = a6
dH:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = dE
	fX = fT
	L = dE
	ao = fU
	p = fV
	aG = fW
	goto aR
dA:
	hT = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = hT
	goto a
dB:
	fC = b2 + 2
	*(*int32)(unsafe.Add(a, uint32(b1))) = fC
	fF = base.B2i32(fC == c)
	goto dC
dD:
	if base.B2i32(aM&65535 == 48)|al != 0 {
		goto bc
	}
	hU = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = hU
	goto a
dE:
	ds = b0
dI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = d + 844
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)))
	if aF == 0 {
		goto dJ
	}
	hw = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	dt = b5 + 2
	*(*int32)(unsafe.Add(a, uint32(b4))) = dt
	fJ = base.B2i32(c == dt)
	fK = (hw - 58) & 65535
	if base.B2i32(uint32(fK) < 65526)|fJ != 0 {
		a8 = fJ | base.B2i32(65525 < uint32(fK))
		goto E
	}
	b6 = 0
	du = b5 + 4
	if c == du {
		a8 = b6
		goto E
	}
	hx = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	if hx != aF {
		a8 = b6
		goto E
	}
	hy = int32(*(*uint16)(unsafe.Add(a, uint32(du))))
	if 9 < uint32((hy-48)&65535) {
		a8 = b6
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = du
	a8 = b6
E:
	fL = a8
dK:
	if fL != 0 {
		goto dL
	}
	fM = ds - base.B2i32(-536870911 < ds)
	fN = *(*int32)(unsafe.Add(a, uint32(d)+844))
	fO = int32(*(*uint16)(unsafe.Add(a, uint32(fN))))
	if fO == 48 {
		ds = fM
		goto dI
	}
	dv = fN
	dw = fM
	dx = fO
	goto dF
dJ:
	fI = b5 + 2
	*(*int32)(unsafe.Add(a, uint32(b4))) = fI
	fL = base.B2i32(fI == c)
	goto dK
dL:
	hz = *(*int32)(unsafe.Add(a, uint32(d)+844))
	*(*int32)(unsafe.Add(a, uint32(l3))) = (hz - l1) >> 1
	if r != 0 {
		goto dM
	}
	gp = float64(0)
dN:
	e = d
	f = gp
	goto a
dM:
	gp = math.Float64frombits(uint64(0x8000000000000000))
	goto dN
dG:
	b7 = al
	a9 = dv
	b8 = dw
	b9 = am
	dy = dx
	dz = a6
dO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if b7 <= 771 {
		goto dP
	}
	dA = b7
	ca = b8
	ba = b9
	cb = base.B2i32(dy&65535 != 48) | dz
dQ:
	if aF == 0 {
		goto dR
	}
	K = a9 + 2
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(a9))))
	if 10 <= uint32((hA-48)&65535) {
		goto dS
	}
	if c == K {
		goto dT
	}
	dC = a9 + 4
	if c == dC {
		goto dU
	}
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if aF != hB {
		goto dV
	}
	hC = int32(*(*uint16)(unsafe.Add(a, uint32(dC))))
	if uint32((hC-48)&65535) < 10 {
		goto dW
	}
	fQ = K
dX:
	an = fQ
F:
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	if uint32((fS-48)&65535) < 10 {
		b7 = dA
		a9 = an
		b8 = ca
		b9 = ba
		dy = fS
		dz = cb
		goto dO
	}
	fT = dA
	dE = an
	fU = ca
	fV = ba
	fW = cb
	goto dH
dP:
	*(*uint8)(unsafe.Add(a, uint32(d+48+b9))) = uint8(dy)
	fP = 1
	dA = b7 + fP
	ca = b8 - base.B2i32(-536870911 < b8)
	ba = b9 + fP
	cb = dz
	goto dQ
L:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = dD
	gv = 1073741823
	gw = base.I64_extend_i32_s(ca) + base.I64_extend_i32_s(J)
	if gv <= gw {
		goto dY
	}
	gx = gw
dZ:
	fR = base.I32_wrap_i64(gx)
	if cb&1 != 0 {
		aI = fR
		ar = ba
		goto i
	}
	as = fR
	N = ba
	goto d
dR:
	dB = a9 + 2
	if dB == c {
		dD = dB
		goto L
	}
	an = dB
	goto F
dS:
	if K != c {
		an = K
		goto F
	}
	dD = K
	goto L
dT:
	dD = K
	goto L
dU:
	an = K
	goto F
dV:
	an = K
	goto F
dW:
	fQ = dC
	goto dX
dY:
	gx = gv
	goto dZ
aS:
	hV = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = hV
	goto a
aV:
	if j|base.B2i32(bb == c) == 0 {
		goto d0
	}
	ci = bb
d1:
	ga = 0
	if base.B2i32(at == ga)|base.B2i32(ci == c) == ga {
		goto d2
	}
	if aE != 0 {
		aJ = ci
		aK = p
		goto h
	}
	gK = 1073741823
	gL = base.I64_extend_i32_s(dG) + base.I64_extend_i32_s(J)
	if gK <= gL {
		goto d3
	}
	gM = gL
d4:
	bc = p
	cl = aG
	bd = base.I32_wrap_i64(gM)
	goto z
aA:
	if j != 0 {
		goto d5
	}
	h0 = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = h0
	goto a
aT:
	fY = 0
	if base.B2i32(aE == fY)|j == fY {
		goto d6
	}
	if aE != 0 {
		aJ = L
		aK = p
		goto h
	}
	cc = L + 2
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = cc
	if c == cc {
		goto d7
	}
	f0 = 43
	f1 = int32(*(*uint16)(unsafe.Add(a, uint32(cc))))
	switch f1 - f0 {
	case 0, 2:
		goto d8
	default:
		cd = cc
		f3 = f0
	}
d9:
	if c == cd {
		goto aA
	}
	f4 = int32(*(*uint16)(unsafe.Add(a, uint32(cd))))
	if uint32((f4-58)&65535) < 65526 {
		goto aA
	}
	aH = cd + 2
	ce = 0
	f5 = f4
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f6 = f5 & 65535
	if 107374182 <= ce {
		goto eb
	}
ec:
	cf = f6 + ce*10 - 48
ed:
	if aH != c {
		goto ee
	}
ef:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = aH
	if f3&255 == 45 {
		goto eg
	}
	f8 = cf
eh:
	bb = aH
	dG = f8 + ao
	goto aU
d6:
	hW = *(*float64)(unsafe.Add(a, uint32(l0)+16))
	e = d
	f = hW
	goto a
d7:
	if j == 0 {
		hX = *(*float64)(unsafe.Add(a, uint32(l0)+16))
		e = d
		f = hX
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = L
	gy = 1073741823
	gz = base.I64_extend_i32_s(ao) + base.I64_extend_i32_s(J)
	if gy <= gz {
		goto ei
	}
	gA = gz
ej:
	fZ = base.I32_wrap_i64(gA)
	if aG&1 != 0 {
		aI = fZ
		ar = p
		goto i
	}
	as = fZ
	N = p
	goto d
ei:
	gA = gy
	goto ej
d8:
	dF = L + 4
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = dF
	if c != dF {
		cd = dF
		f3 = f1
		goto d9
	}
	if j == 0 {
		hY = *(*float64)(unsafe.Add(a, uint32(l0)+16))
		e = d
		f = hY
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = L
	gB = 1073741823
	gC = base.I64_extend_i32_s(ao) + base.I64_extend_i32_s(J)
	if gB <= gC {
		goto ek
	}
	gD = gC
el:
	f2 = base.I32_wrap_i64(gD)
	if aG&1 != 0 {
		aI = f2
		ar = p
		goto i
	}
	as = f2
	N = p
	goto d
ek:
	gD = gB
	goto el
eb:
	if base.B2i32(ce != 107374182)|base.B2i32(51 < uint32(f6)) != 0 {
		cf = 1073741823
		goto ed
	}
	goto ec
ee:
	f7 = int32(*(*uint16)(unsafe.Add(a, uint32(aH))))
	if uint32((f7-48)&65535) < 10 {
		aH = aH + 2
		ce = cf
		f5 = f7
		goto ea
	}
	goto ef
eg:
	f8 = 0 - cf
	goto eh
d5:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = L
	gE = 1073741823
	gF = base.I64_extend_i32_s(ao) + base.I64_extend_i32_s(J)
	if gE <= gF {
		goto em
	}
	gG = gF
en:
	f9 = base.I32_wrap_i64(gG)
	if aG&1 != 0 {
		aI = f9
		ar = p
		goto i
	}
	as = f9
	N = p
	goto d
em:
	gG = gE
	goto en
d0:
	dH = bb
eo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = int32(*(*uint16)(unsafe.Add(a, uint32(dH))))
	if 128 <= E {
		goto ep
	}
	if 33 <= uint32(E) {
		ap = 0
		goto t
	}
	ap = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(E)) % 64)))
t:
	if ap&1 == 0 {
		goto bf
	}
	ch = dH + 2
	if ch != c {
		dH = ch
		goto eo
	}
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = ch
	ci = ch
	goto d1
ep:
	cg = 1
	if E <= 8191 {
		goto eq
	}
	switch E + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		ap = cg
		goto t
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aB
	default:
	}
	if base.B2i32(E == 12288)|base.B2i32(E == 65279) != 0 {
		ap = cg
		goto t
	}
aB:
	ap = 0
	goto t
eq:
	if base.B2i32(E == 160)|base.B2i32(E == 5760) != 0 {
		ap = cg
		goto t
	}
	if E != 6158 {
		goto aB
	}
	ap = cg
	goto t
d2:
	cj = ci
er:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	F = int32(*(*uint16)(unsafe.Add(a, uint32(cj))))
	if 128 <= F {
		goto es
	}
	if 33 <= uint32(F) {
		aq = 0
		goto u
	}
	aq = base.I32_wrap_i64(int64(base.Ui64(int64(4294983168)) >> (uint(base.I64_extend_i32_u(F)) % 64)))
u:
	if aq&1 != 0 {
		goto et
	}
	dJ = cj
eu:
	*(*int32)(unsafe.Add(a, uint32(d)+844)) = dJ
	if aE != 0 {
		aJ = dJ
		aK = p
		goto h
	}
	gH = 1073741823
	gI = base.I64_extend_i32_s(dG) + base.I64_extend_i32_s(J)
	if gH <= gI {
		goto ev
	}
	gJ = gI
ew:
	bc = p
	cl = aG
	bd = base.I32_wrap_i64(gJ)
	goto z
es:
	ck = 1
	if F <= 8191 {
		goto ex
	}
	switch F + -8192 {
	case 0, 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 40, 41, 47, 95:
		aq = ck
		goto u
	case 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 42, 43, 44, 45, 46, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94:
		goto aC
	default:
	}
	if base.B2i32(F == 12288)|base.B2i32(F == 65279) != 0 {
		aq = ck
		goto u
	}
aC:
	aq = 0
	goto u
ex:
	if base.B2i32(F == 160)|base.B2i32(F == 5760) != 0 {
		aq = ck
		goto u
	}
	if F != 6158 {
		goto aC
	}
	aq = ck
	goto u
et:
	dI = cj + 2
	if dI != c {
		cj = dI
		goto er
	}
	dJ = dI
	goto eu
ev:
	gJ = gH
	goto ew
d3:
	gM = gK
	goto d4
bd:
	dK = gb
	goto be
ba:
	gr = base.F64_neg(gq)
	goto bb
}
