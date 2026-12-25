//go:build !arm64 && !amd64

package p83

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p82"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn227(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var Q, R, S, T, U, V, x, y, W, X, Y, Z, aa, ab, ac, ad int32
	var ae, af, ag, ah, ai, aj, ak, al, i, j, k, u, z, am, an, ao int32
	var ap, A, B, aq, ar, as, at, au, av, aw, ax, ay, az, aA, aB, aC int32
	var aD, aE, aF, aG, aH, aI, aJ, l, n, aK, aL, aM, aN, aO, aP, aQ int32
	var C, D, E, b, c, d, aR, g, aS, aT, aU, aV, aW, F, G, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, o int32
	var p, h, bd, be, bf, bg, bh, bi, H, I, J, bj, bk, bl, bm, bn int32
	var bo, bp, bq, br, bs, bt, bu, bv, bw, bx, by, bz, bA, bB, q, r int32
	var K, bC, bD, bE, bF, bG, e, f, v, w, bH, bI, bJ, bK, bL, bM int32
	var L, N, bN, bO, bP, bQ, bR, bS, bT, bU, bV, bW, bX, bY, bZ, b0 int32
	var b1, b2, s, t, O, P, b3, b4, b5, b6 int32
	var b7, b8, b9, ca int64
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if Q != R {
		x = R
		y = Q
		goto h
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if S != T {
		x = T
		y = S
		goto h
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if U == V {
		goto r
	}
	x = V
	y = U
h:
	k = base.B2i32(uint32(y) < uint32(x))
i:
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+33)))
	if u != z {
		A = z
		B = u
		goto j
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+34)))
	if am != an {
		A = an
		B = am
		goto j
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+35)))
	if ao == ap {
		goto s
	}
	A = ap
	B = ao
j:
	aq = 11
	ar = l0 + k*aq
	as = l0 + (k^1)*aq
	if uint32(A) <= uint32(B) {
		C = ar
		D = as
		goto f
	}
	aN = z
	aO = ar
	aP = as
	aQ = 2
t:
	E = aN
	b = aO
	c = aP
	d = l0 + 33
	aR = aQ
u:
	g = l0 + aR*11
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aS != E {
		F = E
		G = aS
		goto k
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	if aT != aU {
		F = aU
		G = aT
		goto k
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(d)+2)))
	if aV == aW {
		goto v
	}
	F = aW
	G = aV
k:
	h = base.B2i32(uint32(G) < uint32(F))
l:
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	be = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bd != be {
		H = bd
		I = be
		goto m
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if bf != bg {
		H = bf
		I = bg
		goto m
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if bh == bi {
		goto w
	}
	H = bh
	I = bi
m:
	if h != 0 {
		goto x
	}
	J = b
y:
	if uint32(H) < uint32(I) {
		bC = J
		goto n
	}
	bE = J
z:
	if h != 0 {
		goto A
	}
	bF = d
B:
	if h != 0 {
		goto C
	}
	bG = c
D:
	e = bF
	f = bG
	v = g
	w = bE
o:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if bH != bI {
		L = bH
		N = bI
		goto p
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+1)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if bJ != bK {
		L = bJ
		N = bK
		goto p
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if bL == bM {
		goto E
	}
	L = bL
	N = bM
p:
	if uint32(L) < uint32(N) {
		goto g
	}
q:
	O = e
	P = f
F:
	b3 = *(*int32)(unsafe.Add(a, uint32(w)+7))
	*(*int32)(unsafe.Add(a, uint32(l1)+7)) = b3
	b7 = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(l1))) = b7
	b4 = *(*int32)(unsafe.Add(a, uint32(P)+7))
	*(*int32)(unsafe.Add(a, uint32(l1)+18)) = b4
	b8 = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(l1)+11)) = b8
	b9 = *(*int64)(unsafe.Add(a, uint32(O)))
	*(*int64)(unsafe.Add(a, uint32(l1)+22)) = b9
	b5 = *(*int32)(unsafe.Add(a, uint32(O)+7))
	*(*int32)(unsafe.Add(a, uint32(l1)+29)) = b5
	ca = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(l1)+33)) = ca
	b6 = *(*int32)(unsafe.Add(a, uint32(v)+7))
	*(*int32)(unsafe.Add(a, uint32(l1)+40)) = b6
	return
r:
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if W != X {
		i = W
		j = X
		goto c
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if Y != Z {
		i = Y
		j = Z
		goto c
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aa != ab {
		i = aa
		j = ab
		goto c
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if ac != ad {
		i = ac
		j = ad
		goto c
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if ae != af {
		i = ae
		j = af
		goto c
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if ag != ah {
		i = ag
		j = ah
		goto c
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if ai != aj {
		i = ai
		j = aj
		goto c
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if ak == al {
		k = 0
		goto i
	}
	i = ak
	j = al
c:
	k = base.B2i32(uint32(i) < uint32(j))
	goto i
f:
	E = u
	b = C
	c = D
	d = l0 + 22
	aR = 3
	goto u
s:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+36)))
	if at != au {
		l = au
		n = at
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+37)))
	if av != aw {
		l = aw
		n = av
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+38)))
	if ax != ay {
		l = ay
		n = ax
		goto a
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+39)))
	if az != aA {
		l = aA
		n = az
		goto a
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if aB != aC {
		l = aC
		n = aB
		goto a
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+30)))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if aD != aE {
		l = aE
		n = aD
		goto a
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+31)))
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+42)))
	if aF != aG {
		l = aG
		n = aF
		goto a
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+43)))
	if aH != aI {
		l = aI
		n = aH
		goto a
	}
	aJ = 11
	C = l0 + k*aJ
	D = l0 + (k^1)*aJ
	goto f
a:
	aK = 11
	aL = l0 + k*aK
	aM = l0 + (k^1)*aK
	if uint32(l) <= uint32(n) {
		C = aL
		D = aM
		goto f
	}
	aN = u
	aO = aL
	aP = aM
	aQ = 2
	goto t
v:
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+3)))
	if aX != aY {
		o = aX
		p = aY
		goto d
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if aZ != a0 {
		o = aZ
		p = a0
		goto d
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+5)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+5)))
	if a1 != a2 {
		o = a1
		p = a2
		goto d
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+6)))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+6)))
	if a3 != a4 {
		o = a3
		p = a4
		goto d
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+7)))
	if a5 != a6 {
		o = a5
		p = a6
		goto d
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+8)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if a7 != a8 {
		o = a7
		p = a8
		goto d
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+9)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	if a9 != ba {
		o = a9
		p = ba
		goto d
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+10)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+10)))
	if bb == bc {
		h = 0
		goto l
	}
	o = bb
	p = bc
d:
	h = base.B2i32(uint32(o) < uint32(p))
	goto l
n:
	if h != 0 {
		goto G
	}
	bD = d
H:
	e = g
	f = bD
	v = c
	w = bC
	goto o
w:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	if bj != bk {
		q = bj
		r = bk
		goto b
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if bl != bm {
		q = bl
		r = bm
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+5)))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	if bn != bo {
		q = bn
		r = bo
		goto b
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	if bp != bq {
		q = bp
		r = bq
		goto b
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	if br != bs {
		q = br
		r = bs
		goto b
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if bt != bu {
		q = bt
		r = bu
		goto b
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+9)))
	if bv != bw {
		q = bv
		r = bw
		goto b
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+10)))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g)+10)))
	if bx != by {
		q = bx
		r = by
		goto b
	}
	if h != 0 {
		goto I
	}
	bz = d
J:
	if h != 0 {
		goto K
	}
	bA = c
L:
	if h != 0 {
		goto M
	}
	bB = b
N:
	e = bz
	f = bA
	v = g
	w = bB
	goto o
x:
	J = d
	goto y
b:
	if h != 0 {
		goto O
	}
	K = b
P:
	if uint32(r) <= uint32(q) {
		bE = K
		goto z
	}
	bC = K
	goto n
I:
	bz = c
	goto J
K:
	bA = b
	goto L
M:
	bB = d
	goto N
O:
	K = d
	goto P
G:
	bD = b
	goto H
A:
	bF = c
	goto B
C:
	bG = b
	goto D
g:
	O = f
	P = e
	goto F
E:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(f)+3)))
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if bN != bO {
		s = bN
		t = bO
		goto e
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if bP != bQ {
		s = bP
		t = bQ
		goto e
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(f)+5)))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if bR != bS {
		s = bR
		t = bS
		goto e
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(f)+6)))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+6)))
	if bT != bU {
		s = bT
		t = bU
		goto e
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(f)+7)))
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+7)))
	if bV != bW {
		s = bV
		t = bW
		goto e
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+8)))
	if bX != bY {
		s = bX
		t = bY
		goto e
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+9)))
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	if bZ != b0 {
		s = bZ
		t = b0
		goto e
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+10)))
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+10)))
	if b1 == b2 {
		goto q
	}
	s = b1
	t = b2
e:
	if uint32(t) <= uint32(s) {
		goto q
	}
	goto g
	goto g
}
func Fn289(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var fN, c, e, fO, fP, fQ, fR, fS, cO, fT, g, cP, E, cQ, cR, cS int32
	var fU, ae, af, cT, cU, cV, fV, ag, fW, fX, ah, ai, cW, fY, aj, cX int32
	var fZ, f0, ak, al, cY, f1, am, cZ, f2, an, F, f3, f4, f5, f6, f7 int32
	var c0, W, f8, h, c1, G, c2, c3, c4, f9, ao, ap, c5, c6, c7, ga int32
	var aq, gb, gc, ar, as, c8, gd, at, c9, ge, gf, au, av, da, gg, aw int32
	var db, gh, ax, gi, gj, gk, gl, f, D, gm, gn, dc, X, gp, i, dd int32
	var H, de, df, dg, gq, ay, az, dh, di, dj, gr, aA, gs, gt, aB, aC int32
	var dk, gu, aD, dl, gv, gw, aE, aF, dm, gx, aG, dn, gy, aH, gz, gA int32
	var gB, gC, gD, gE, gF, gG, gH, j, do, I, dp, dq, dr, gI, aI, aJ int32
	var ds, dt, du, gJ, aK, gK, gL, aL, aM, dv, gM, aN, dw, gN, gO, aO int32
	var aP, dx, gP, aQ, dy, gQ, aR, x, gR, gS, dz, Y, gT, k, dA, J int32
	var dB, dC, dD, gU, aS, aT, dE, dF, dG, gV, aU, gW, gX, aV, aW, dH int32
	var gY, aX, dI, gZ, g0, aY, aZ, dJ, g1, a0, dK, g2, a1, g3, g4, g5 int32
	var g6, g7, g8, g9, ha, hb, l, dL, K, dM, dN, dO, hc, a2, a3, dP int32
	var dQ, dR, hd, a4, he, hf, a5, a6, dS, hg, a7, dT, hh, hi, a8, a9 int32
	var dU, hj, ba, dV, hk, bb, y, hl, hm, dW, Z, hn, n, dX, L, dY int32
	var dZ, d0, ho, bc, bd, d1, d2, d3, hp, be, hq, hr, bf, bg, d4, hs int32
	var bh, d5, ht, hu, bi, bj, d6, hv, bk, d7, hw, bl, hx, hy, hz, hA int32
	var hB, hC, hD, hE, hF, o, d8, N, d9, ea, eb, hG, bm, bn, ec, ed int32
	var ee, hH, bo, hI, hJ, bp, bq, ef, hK, br, eg, hL, hM, bs, bt, eh int32
	var hN, bu, ei, hO, bv, z, hP, hQ, ej, aa, hR, p, ek, O, el, em int32
	var en, hS, bw, bx, eo, ep, eq, hT, by, hU, hV, bz, bA, er, hW, bB int32
	var es, hX, hY, bC, bD, et, hZ, bE, eu, h0, bF, h1, h2, h3, h4, h5 int32
	var h6, h7, h8, h9, q, ev, P, ew, ex, ey, ia, bG, bH, ez, eA, eB int32
	var ib, bI, ic, id, bJ, bK, eC, ie, bL, eD, ig, ih, bM, bN, eE, ii int32
	var bO, eF, ij, bP, A, ik, il, eG, ab, im, r, eH, Q, eI, eJ, eK int32
	var in, bQ, bR, eL, eM, eN, io, bS, ip, iq, bT, bU, eO, ir, bV, eP int32
	var is, it, bW, bX, eQ, iu, bY, eR, iv, bZ, iw, ix, iy, iz, iA, iB int32
	var iC, iD, iE, s, eS, R, eT, eU, eV, iF, b0, b1, eW, eX, eY, iG int32
	var b2, iH, iI, b3, b4, eZ, iJ, b5, e0, iK, iL, b6, b7, e1, iM, b8 int32
	var e2, iN, b9, B, iO, iP, e3, ac, iQ, t, e4, S, e5, e6, e7, iR int32
	var ca, cb, e8, e9, fa, iS, cc, iT, iU, cd, ce, fb, iV, cf, fc, iW int32
	var iX, cg, ch, fd, iY, ci, fe, iZ, cj, i0, i1, i2, i3, i4, i5, i6 int32
	var i7, i8, u, ff, T, fg, fh, fi, i9, ck, cl, fj, fk, fl, ja, cm int32
	var jb, jc, cn, co, fm, jd, cp, fn, je, jf, cq, cr, fo, jg, cs, fp int32
	var jh, ct, C, ji, jj, fq, ad, jk, v, fr, U, fs, ft, fu, jl, cu int32
	var cv, fv, fw, fx, jm, cw, jn, jo, cx, cy, fy, jp, cz, fz, jq, jr int32
	var cA, cB, fA, js, cC, fB, jt, cD, ju, jv, jw, jx, jy, jz, jA, jB int32
	var jC, w, fC, V, fD, fE, fF, jD, cE, cF, fG, fH, fI, jE, cG, jF int32
	var jG, cH, cI, fJ, jH, cJ, fK, jI, jJ, cK, cL, fL, jK, cM, fM, jL int32
	var cN, jM, jN, jO, jP, d int32
	var jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4, j5 int64
	fN = m.G0
	c = fN - 32
	m.G0 = c
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	fO = *(*int32)(unsafe.Add(a, uint32(l1)))
	fP = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	fQ = *(*int32)(unsafe.Add(a, uint32(fP)+12))
	m.StepsLeft = b - 1
	fR = m.T0[fQ].(func(*base.Module, int32, int32, int32) int32)(m, fO, 21520176, 1)
	a = m.M
	b = m.StepsLeft
	if fR != 0 {
		goto b
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if fS&128 == 0 {
		goto t
	}
	F = 1
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)))
	f4 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	m.StepsLeft = b - 1
	f6 = m.T0[f5].(func(*base.Module, int32, int32, int32) int32)(m, f3, 21519898, F)
	a = m.M
	b = m.StepsLeft
	if f6 != 0 {
		d = F
		goto a
	}
	f7 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(f7)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21519904
	jQ = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = jQ
	jR = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = jR
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	c0 = 16
	W = c + c0
	f8 = m.G0
	h = f8 - c0
	m.G0 = h
	c1 = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if c1&33554432 == 0 {
		goto u
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ar = 3
	as = gc
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c8 = 15
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(as&c8)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(ar+h+7))) = uint8(gd)
	at = ar - 1
	c9 = int32(uint32(as)>>4) & c8
	if c9 != 0 {
		ar = at
		as = c9
		goto v
	}
	m.StepsLeft = b - 1
	ge = Fn255(m, W, 25338920, 2, at+h+8, 3-at)
	a = m.M
	b = m.StepsLeft
	ax = ge
c:
	m.G0 = h + 16
	if ax != 0 {
		d = F
		goto a
	}
	gi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gk = *(*int32)(unsafe.Add(a, uint32(gj)+12))
	m.StepsLeft = b - 1
	gl = m.T0[gk].(func(*base.Module, int32, int32, int32) int32)(m, gi, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if gl != 0 {
		d = F
		goto a
	}
	f = F
w:
	D = e + 1
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if gm&128 != 0 {
		goto x
	}
	gD = *(*int32)(unsafe.Add(a, uint32(l1)))
	gE = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	gF = *(*int32)(unsafe.Add(a, uint32(gE)+12))
	m.StepsLeft = b - 1
	gG = m.T0[gF].(func(*base.Module, int32, int32, int32) int32)(m, gD, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if gG != 0 {
		goto b
	}
	gH = m.G0
	j = gH - 16
	m.G0 = j
	do = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if do&33554432 == 0 {
		goto y
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aL = 3
	aM = gL
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = 15
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(aM&dv)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(aL+j+7))) = uint8(gM)
	aN = aL - 1
	dw = int32(uint32(aM)>>4) & dv
	if dw != 0 {
		aL = aN
		aM = dw
		goto z
	}
	m.StepsLeft = b - 1
	gN = Fn255(m, l1, 25338920, 2, aN+j+8, 3-aN)
	a = m.M
	b = m.StepsLeft
	aR = gN
d:
	m.G0 = j + 16
	if aR != 0 {
		goto b
	}
	x = e + 2
A:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if gR&128 != 0 {
		goto B
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	g8 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	g9 = *(*int32)(unsafe.Add(a, uint32(g8)+12))
	m.StepsLeft = b - 1
	ha = m.T0[g9].(func(*base.Module, int32, int32, int32) int32)(m, g7, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if ha != 0 {
		goto b
	}
	hb = m.G0
	l = hb - 16
	m.G0 = l
	dL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if dL&33554432 == 0 {
		goto C
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	a5 = 3
	a6 = hf
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = 15
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(a6&dS)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(a5+l+7))) = uint8(hg)
	a7 = a5 - 1
	dT = int32(uint32(a6)>>4) & dS
	if dT != 0 {
		a5 = a7
		a6 = dT
		goto D
	}
	m.StepsLeft = b - 1
	hh = Fn255(m, l1, 25338920, 2, a7+l+8, 3-a7)
	a = m.M
	b = m.StepsLeft
	bb = hh
e:
	m.G0 = l + 16
	if bb != 0 {
		goto b
	}
	y = e + 3
E:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if hl&128 != 0 {
		goto F
	}
	hB = *(*int32)(unsafe.Add(a, uint32(l1)))
	hC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(hC)+12))
	m.StepsLeft = b - 1
	hE = m.T0[hD].(func(*base.Module, int32, int32, int32) int32)(m, hB, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if hE != 0 {
		goto b
	}
	hF = m.G0
	o = hF - 16
	m.G0 = o
	d8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if d8&33554432 == 0 {
		goto G
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bp = 3
	bq = hJ
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ef = 15
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(bq&ef)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(bp+o+7))) = uint8(hK)
	br = bp - 1
	eg = int32(uint32(bq)>>4) & ef
	if eg != 0 {
		bp = br
		bq = eg
		goto H
	}
	m.StepsLeft = b - 1
	hL = Fn255(m, l1, 25338920, 2, br+o+8, 3-br)
	a = m.M
	b = m.StepsLeft
	bv = hL
f:
	m.G0 = o + 16
	if bv != 0 {
		goto b
	}
	z = e + 4
I:
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if hP&128 != 0 {
		goto J
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	h6 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+12))
	m.StepsLeft = b - 1
	h8 = m.T0[h7].(func(*base.Module, int32, int32, int32) int32)(m, h5, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if h8 != 0 {
		goto b
	}
	h9 = m.G0
	q = h9 - 16
	m.G0 = q
	ev = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ev&33554432 == 0 {
		goto K
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bJ = 3
	bK = id
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eC = 15
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(bK&eC)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(bJ+q+7))) = uint8(ie)
	bL = bJ - 1
	eD = int32(uint32(bK)>>4) & eC
	if eD != 0 {
		bJ = bL
		bK = eD
		goto L
	}
	m.StepsLeft = b - 1
	ig = Fn255(m, l1, 25338920, 2, bL+q+8, 3-bL)
	a = m.M
	b = m.StepsLeft
	bP = ig
g:
	m.G0 = q + 16
	if bP != 0 {
		goto b
	}
	A = e + 5
M:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ik&128 != 0 {
		goto N
	}
	iA = *(*int32)(unsafe.Add(a, uint32(l1)))
	iB = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+12))
	m.StepsLeft = b - 1
	iD = m.T0[iC].(func(*base.Module, int32, int32, int32) int32)(m, iA, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if iD != 0 {
		goto b
	}
	iE = m.G0
	s = iE - 16
	m.G0 = s
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if eS&33554432 == 0 {
		goto O
	}
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	b3 = 3
	b4 = iI
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eZ = 15
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(b4&eZ)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(b3+s+7))) = uint8(iJ)
	b5 = b3 - 1
	e0 = int32(uint32(b4)>>4) & eZ
	if e0 != 0 {
		b3 = b5
		b4 = e0
		goto P
	}
	m.StepsLeft = b - 1
	iK = Fn255(m, l1, 25338920, 2, b5+s+8, 3-b5)
	a = m.M
	b = m.StepsLeft
	b9 = iK
h:
	m.G0 = s + 16
	if b9 != 0 {
		goto b
	}
	B = e + 6
Q:
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if iO&128 != 0 {
		goto R
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	i5 = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+12))
	m.StepsLeft = b - 1
	i7 = m.T0[i6].(func(*base.Module, int32, int32, int32) int32)(m, i4, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if i7 != 0 {
		goto b
	}
	i8 = m.G0
	u = i8 - 16
	m.G0 = u
	ff = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if ff&33554432 == 0 {
		goto S
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	cn = 3
	co = jc
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fm = 15
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(co&fm)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(cn+u+7))) = uint8(jd)
	cp = cn - 1
	fn = int32(uint32(co)>>4) & fm
	if fn != 0 {
		cn = cp
		co = fn
		goto T
	}
	m.StepsLeft = b - 1
	je = Fn255(m, l1, 25338920, 2, cp+u+8, 3-cp)
	a = m.M
	b = m.StepsLeft
	ct = je
i:
	m.G0 = u + 16
	if ct != 0 {
		goto b
	}
	C = e + 7
U:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+10)))
	if ji&128 != 0 {
		goto V
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l1)))
	jz = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(jz)+12))
	m.StepsLeft = b - 1
	jB = m.T0[jA].(func(*base.Module, int32, int32, int32) int32)(m, jy, 21519886, 2)
	a = m.M
	b = m.StepsLeft
	if jB == 0 {
		goto W
	}
b:
	d = 1
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
j:
	jM = *(*int32)(unsafe.Add(a, uint32(l1)))
	jN = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	jO = *(*int32)(unsafe.Add(a, uint32(jN)+12))
	m.StepsLeft = b - 1
	jP = m.T0[jO].(func(*base.Module, int32, int32, int32) int32)(m, jM, 21519901, 1)
	a = m.M
	b = m.StepsLeft
	d = jP
	goto a
W:
	jC = m.G0
	w = jC - 16
	m.G0 = w
	fC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if fC&33554432 == 0 {
		goto X
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cH = 3
	cI = jG
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = 15
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(cI&fJ)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(cH+w+7))) = uint8(jH)
	cJ = cH - 1
	fK = int32(uint32(cI)>>4) & fJ
	if fK != 0 {
		cH = cJ
		cI = fK
		goto Y
	}
	m.StepsLeft = b - 1
	jI = Fn255(m, l1, 25338920, 2, cJ+w+8, 3-cJ)
	a = m.M
	b = m.StepsLeft
	cN = jI
k:
	m.G0 = w + 16
	if cN != 0 {
		d = f
		goto a
	}
	goto j
t:
	cO = 1
	fT = m.G0
	g = fT - 16
	m.G0 = g
	cP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if cP&33554432 == 0 {
		goto Z
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ah = 3
	ai = fX
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = 15
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(ai&cW)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(ah+g+7))) = uint8(fY)
	aj = ah - 1
	cX = int32(uint32(ai)>>4) & cW
	if cX != 0 {
		ah = aj
		ai = cX
		goto aa
	}
	m.StepsLeft = b - 1
	fZ = Fn255(m, l1, 25338920, 2, aj+g+8, 3-aj)
	a = m.M
	b = m.StepsLeft
	an = fZ
l:
	m.G0 = g + 16
	if an == 0 {
		f = cO
		goto w
	}
	d = cO
	goto a
ab:
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ak = 3
	al = f0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cY = 15
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(al&cY)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(ak+g+12))) = uint8(f1)
	am = ak - 1
	cZ = int32(uint32(al)>>4) & cY
	if cZ != 0 {
		ak = am
		al = cZ
		goto ac
	}
	m.StepsLeft = b - 1
	f2 = Fn255(m, l1, 25338920, 2, am+g+13, 3-am)
	a = m.M
	b = m.StepsLeft
	an = f2
	goto l
Z:
	if cP&67108864 != 0 {
		goto ab
	}
	E = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 10 <= uint32(E) {
		goto ad
	}
	ae = 3
	af = E
ae:
	if af != 0 {
		goto af
	}
	cT = E
ag:
	if cT == 0 {
		goto ah
	}
	ag = ae
ai:
	m.StepsLeft = b - 1
	fW = Fn255(m, l1, 1, 0, g+11+ag, 3-ag)
	a = m.M
	b = m.StepsLeft
	an = fW
	goto l
ad:
	cQ = 100
	cR = base.I32_div_u_s(E, cQ)
	cS = 1
	fU = int32(*(*uint16)(unsafe.Add(a, uint32((E-cR*cQ)&255<<(uint(cS)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+12)) = uint16(fU)
	ae = cS
	af = cR
	goto ae
af:
	cT = 0
	goto ag
ah:
	cU = 1
	cV = ae - cU
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(af<<(uint(cU)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(cV+(g+11)))) = uint8(fV)
	ag = cV
	goto ai
aj:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	au = 3
	av = gf
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	da = 15
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(av&da)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(au+h+12))) = uint8(gg)
	aw = au - 1
	db = int32(uint32(av)>>4) & da
	if db != 0 {
		au = aw
		av = db
		goto ak
	}
	m.StepsLeft = b - 1
	gh = Fn255(m, W, 25338920, 2, aw+h+13, 3-aw)
	a = m.M
	b = m.StepsLeft
	ax = gh
	goto c
u:
	if c1&67108864 != 0 {
		goto aj
	}
	G = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if 10 <= uint32(G) {
		goto al
	}
	ao = 3
	ap = G
am:
	if ap != 0 {
		goto an
	}
	c5 = G
ao:
	if c5 == 0 {
		goto ap
	}
	aq = ao
aq:
	m.StepsLeft = b - 1
	gb = Fn255(m, W, 1, 0, h+11+aq, 3-aq)
	a = m.M
	b = m.StepsLeft
	ax = gb
	goto c
al:
	c2 = 100
	c3 = base.I32_div_u_s(G, c2)
	c4 = 1
	f9 = int32(*(*uint16)(unsafe.Add(a, uint32((G-c3*c2)&255<<(uint(c4)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(h)+12)) = uint16(f9)
	ao = c4
	ap = c3
	goto am
an:
	c5 = 0
	goto ao
ap:
	c6 = 1
	c7 = ao - c6
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(ap<<(uint(c6)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(c7+(h+11)))) = uint8(ga)
	aq = c7
	goto aq
x:
	jS = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	jT = *(*int64)(unsafe.Add(a, uint32(l1)))
	gn = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(gn)
	*(*int64)(unsafe.Add(a, uint32(c))) = jT
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = jS
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21519904
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	dc = 16
	X = c + dc
	gp = m.G0
	i = gp - dc
	m.G0 = i
	dd = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if dd&33554432 == 0 {
		goto ar
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aB = 3
	aC = gt
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dk = 15
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(aC&dk)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(aB+i+7))) = uint8(gu)
	aD = aB - 1
	dl = int32(uint32(aC)>>4) & dk
	if dl != 0 {
		aB = aD
		aC = dl
		goto as
	}
	m.StepsLeft = b - 1
	gv = Fn255(m, X, 25338920, 2, aD+i+8, 3-aD)
	a = m.M
	b = m.StepsLeft
	aH = gv
m:
	m.G0 = i + 16
	if aH != 0 {
		d = f
		goto a
	}
	gz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	gA = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gB = *(*int32)(unsafe.Add(a, uint32(gA)+12))
	m.StepsLeft = b - 1
	gC = m.T0[gB].(func(*base.Module, int32, int32, int32) int32)(m, gz, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if gC != 0 {
		d = f
		goto a
	}
	x = e + 2
	goto A
at:
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aE = 3
	aF = gw
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dm = 15
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(aF&dm)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(aE+i+12))) = uint8(gx)
	aG = aE - 1
	dn = int32(uint32(aF)>>4) & dm
	if dn != 0 {
		aE = aG
		aF = dn
		goto au
	}
	m.StepsLeft = b - 1
	gy = Fn255(m, X, 25338920, 2, aG+i+13, 3-aG)
	a = m.M
	b = m.StepsLeft
	aH = gy
	goto m
ar:
	if dd&67108864 != 0 {
		goto at
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if 10 <= uint32(H) {
		goto av
	}
	ay = 3
	az = H
aw:
	if az != 0 {
		goto ax
	}
	dh = H
ay:
	if dh == 0 {
		goto az
	}
	aA = ay
aA:
	m.StepsLeft = b - 1
	gs = Fn255(m, X, 1, 0, i+11+aA, 3-aA)
	a = m.M
	b = m.StepsLeft
	aH = gs
	goto m
av:
	de = 100
	df = base.I32_div_u_s(H, de)
	dg = 1
	gq = int32(*(*uint16)(unsafe.Add(a, uint32((H-df*de)&255<<(uint(dg)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(i)+12)) = uint16(gq)
	ay = dg
	az = df
	goto aw
ax:
	dh = 0
	goto ay
az:
	di = 1
	dj = ay - di
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(az<<(uint(di)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(dj+(i+11)))) = uint8(gr)
	aA = dj
	goto aA
aB:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	aO = 3
	aP = gO
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = 15
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(aP&dx)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(aO+j+12))) = uint8(gP)
	aQ = aO - 1
	dy = int32(uint32(aP)>>4) & dx
	if dy != 0 {
		aO = aQ
		aP = dy
		goto aC
	}
	m.StepsLeft = b - 1
	gQ = Fn255(m, l1, 25338920, 2, aQ+j+13, 3-aQ)
	a = m.M
	b = m.StepsLeft
	aR = gQ
	goto d
y:
	if do&67108864 != 0 {
		goto aB
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if 10 <= uint32(I) {
		goto aD
	}
	aI = 3
	aJ = I
aE:
	if aJ != 0 {
		goto aF
	}
	ds = I
aG:
	if ds == 0 {
		goto aH
	}
	aK = aI
aI:
	m.StepsLeft = b - 1
	gK = Fn255(m, l1, 1, 0, j+11+aK, 3-aK)
	a = m.M
	b = m.StepsLeft
	aR = gK
	goto d
aD:
	dp = 100
	dq = base.I32_div_u_s(I, dp)
	dr = 1
	gI = int32(*(*uint16)(unsafe.Add(a, uint32((I-dq*dp)&255<<(uint(dr)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(j)+12)) = uint16(gI)
	aI = dr
	aJ = dq
	goto aE
aF:
	ds = 0
	goto aG
aH:
	dt = 1
	du = aI - dt
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(aJ<<(uint(dt)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(du+(j+11)))) = uint8(gJ)
	aK = du
	goto aI
B:
	jU = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	jV = *(*int64)(unsafe.Add(a, uint32(l1)))
	gS = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(gS)
	*(*int64)(unsafe.Add(a, uint32(c))) = jV
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = jU
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21519904
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	dz = 16
	Y = c + dz
	gT = m.G0
	k = gT - dz
	m.G0 = k
	dA = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if dA&33554432 == 0 {
		goto aJ
	}
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aV = 3
	aW = gX
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dH = 15
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(aW&dH)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(aV+k+7))) = uint8(gY)
	aX = aV - 1
	dI = int32(uint32(aW)>>4) & dH
	if dI != 0 {
		aV = aX
		aW = dI
		goto aK
	}
	m.StepsLeft = b - 1
	gZ = Fn255(m, Y, 25338920, 2, aX+k+8, 3-aX)
	a = m.M
	b = m.StepsLeft
	a1 = gZ
n:
	m.G0 = k + 16
	if a1 != 0 {
		d = f
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	g4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g5 = *(*int32)(unsafe.Add(a, uint32(g4)+12))
	m.StepsLeft = b - 1
	g6 = m.T0[g5].(func(*base.Module, int32, int32, int32) int32)(m, g3, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if g6 != 0 {
		d = f
		goto a
	}
	y = e + 3
	goto E
aL:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	aY = 3
	aZ = g0
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = 15
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ&dJ)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(aY+k+12))) = uint8(g1)
	a0 = aY - 1
	dK = int32(uint32(aZ)>>4) & dJ
	if dK != 0 {
		aY = a0
		aZ = dK
		goto aM
	}
	m.StepsLeft = b - 1
	g2 = Fn255(m, Y, 25338920, 2, a0+k+13, 3-a0)
	a = m.M
	b = m.StepsLeft
	a1 = g2
	goto n
aJ:
	if dA&67108864 != 0 {
		goto aL
	}
	J = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 10 <= uint32(J) {
		goto aN
	}
	aS = 3
	aT = J
aO:
	if aT != 0 {
		goto aP
	}
	dE = J
aQ:
	if dE == 0 {
		goto aR
	}
	aU = aS
aS:
	m.StepsLeft = b - 1
	gW = Fn255(m, Y, 1, 0, k+11+aU, 3-aU)
	a = m.M
	b = m.StepsLeft
	a1 = gW
	goto n
aN:
	dB = 100
	dC = base.I32_div_u_s(J, dB)
	dD = 1
	gU = int32(*(*uint16)(unsafe.Add(a, uint32((J-dC*dB)&255<<(uint(dD)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(k)+12)) = uint16(gU)
	aS = dD
	aT = dC
	goto aO
aP:
	dE = 0
	goto aQ
aR:
	dF = 1
	dG = aS - dF
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(aT<<(uint(dF)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(dG+(k+11)))) = uint8(gV)
	aU = dG
	goto aS
aT:
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	a8 = 3
	a9 = hi
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = 15
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(a9&dU)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(a8+l+12))) = uint8(hj)
	ba = a8 - 1
	dV = int32(uint32(a9)>>4) & dU
	if dV != 0 {
		a8 = ba
		a9 = dV
		goto aU
	}
	m.StepsLeft = b - 1
	hk = Fn255(m, l1, 25338920, 2, ba+l+13, 3-ba)
	a = m.M
	b = m.StepsLeft
	bb = hk
	goto e
C:
	if dL&67108864 != 0 {
		goto aT
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if 10 <= uint32(K) {
		goto aV
	}
	a2 = 3
	a3 = K
aW:
	if a3 != 0 {
		goto aX
	}
	dP = K
aY:
	if dP == 0 {
		goto aZ
	}
	a4 = a2
a0:
	m.StepsLeft = b - 1
	he = Fn255(m, l1, 1, 0, l+11+a4, 3-a4)
	a = m.M
	b = m.StepsLeft
	bb = he
	goto e
aV:
	dM = 100
	dN = base.I32_div_u_s(K, dM)
	dO = 1
	hc = int32(*(*uint16)(unsafe.Add(a, uint32((K-dN*dM)&255<<(uint(dO)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(l)+12)) = uint16(hc)
	a2 = dO
	a3 = dN
	goto aW
aX:
	dP = 0
	goto aY
aZ:
	dQ = 1
	dR = a2 - dQ
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(a3<<(uint(dQ)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(dR+(l+11)))) = uint8(hd)
	a4 = dR
	goto a0
F:
	jW = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	jX = *(*int64)(unsafe.Add(a, uint32(l1)))
	hm = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(hm)
	*(*int64)(unsafe.Add(a, uint32(c))) = jX
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = jW
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21519904
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	dW = 16
	Z = c + dW
	hn = m.G0
	n = hn - dW
	m.G0 = n
	dX = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if dX&33554432 == 0 {
		goto a1
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bf = 3
	bg = hr
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d4 = 15
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(bg&d4)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(bf+n+7))) = uint8(hs)
	bh = bf - 1
	d5 = int32(uint32(bg)>>4) & d4
	if d5 != 0 {
		bf = bh
		bg = d5
		goto a2
	}
	m.StepsLeft = b - 1
	ht = Fn255(m, Z, 25338920, 2, bh+n+8, 3-bh)
	a = m.M
	b = m.StepsLeft
	bl = ht
o:
	m.G0 = n + 16
	if bl != 0 {
		d = f
		goto a
	}
	hx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	hy = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+12))
	m.StepsLeft = b - 1
	hA = m.T0[hz].(func(*base.Module, int32, int32, int32) int32)(m, hx, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if hA != 0 {
		d = f
		goto a
	}
	z = e + 4
	goto I
a3:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bi = 3
	bj = hu
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = 15
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(bj&d6)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(bi+n+12))) = uint8(hv)
	bk = bi - 1
	d7 = int32(uint32(bj)>>4) & d6
	if d7 != 0 {
		bi = bk
		bj = d7
		goto a4
	}
	m.StepsLeft = b - 1
	hw = Fn255(m, Z, 25338920, 2, bk+n+13, 3-bk)
	a = m.M
	b = m.StepsLeft
	bl = hw
	goto o
a1:
	if dX&67108864 != 0 {
		goto a3
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if 10 <= uint32(L) {
		goto a5
	}
	bc = 3
	bd = L
a6:
	if bd != 0 {
		goto a7
	}
	d1 = L
a8:
	if d1 == 0 {
		goto a9
	}
	be = bc
ba:
	m.StepsLeft = b - 1
	hq = Fn255(m, Z, 1, 0, n+11+be, 3-be)
	a = m.M
	b = m.StepsLeft
	bl = hq
	goto o
a5:
	dY = 100
	dZ = base.I32_div_u_s(L, dY)
	d0 = 1
	ho = int32(*(*uint16)(unsafe.Add(a, uint32((L-dZ*dY)&255<<(uint(d0)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(n)+12)) = uint16(ho)
	bc = d0
	bd = dZ
	goto a6
a7:
	d1 = 0
	goto a8
a9:
	d2 = 1
	d3 = bc - d2
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(bd<<(uint(d2)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(d3+(n+11)))) = uint8(hp)
	be = d3
	goto ba
bb:
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	bs = 3
	bt = hM
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = 15
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(bt&eh)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(bs+o+12))) = uint8(hN)
	bu = bs - 1
	ei = int32(uint32(bt)>>4) & eh
	if ei != 0 {
		bs = bu
		bt = ei
		goto bc
	}
	m.StepsLeft = b - 1
	hO = Fn255(m, l1, 25338920, 2, bu+o+13, 3-bu)
	a = m.M
	b = m.StepsLeft
	bv = hO
	goto f
G:
	if d8&67108864 != 0 {
		goto bb
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if 10 <= uint32(N) {
		goto bd
	}
	bm = 3
	bn = N
be:
	if bn != 0 {
		goto bf
	}
	ec = N
bg:
	if ec == 0 {
		goto bh
	}
	bo = bm
bi:
	m.StepsLeft = b - 1
	hI = Fn255(m, l1, 1, 0, o+11+bo, 3-bo)
	a = m.M
	b = m.StepsLeft
	bv = hI
	goto f
bd:
	d9 = 100
	ea = base.I32_div_u_s(N, d9)
	eb = 1
	hG = int32(*(*uint16)(unsafe.Add(a, uint32((N-ea*d9)&255<<(uint(eb)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(o)+12)) = uint16(hG)
	bm = eb
	bn = ea
	goto be
bf:
	ec = 0
	goto bg
bh:
	ed = 1
	ee = bm - ed
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(bn<<(uint(ed)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(ee+(o+11)))) = uint8(hH)
	bo = ee
	goto bi
J:
	jY = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	jZ = *(*int64)(unsafe.Add(a, uint32(l1)))
	hQ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(hQ)
	*(*int64)(unsafe.Add(a, uint32(c))) = jZ
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = jY
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21519904
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	ej = 16
	aa = c + ej
	hR = m.G0
	p = hR - ej
	m.G0 = p
	ek = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if ek&33554432 == 0 {
		goto bj
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bz = 3
	bA = hV
bk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = 15
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(bA&er)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(bz+p+7))) = uint8(hW)
	bB = bz - 1
	es = int32(uint32(bA)>>4) & er
	if es != 0 {
		bz = bB
		bA = es
		goto bk
	}
	m.StepsLeft = b - 1
	hX = Fn255(m, aa, 25338920, 2, bB+p+8, 3-bB)
	a = m.M
	b = m.StepsLeft
	bF = hX
p:
	m.G0 = p + 16
	if bF != 0 {
		d = f
		goto a
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	h2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2)+12))
	m.StepsLeft = b - 1
	h4 = m.T0[h3].(func(*base.Module, int32, int32, int32) int32)(m, h1, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if h4 != 0 {
		d = f
		goto a
	}
	A = e + 5
	goto M
bl:
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bC = 3
	bD = hY
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = 15
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(bD&et)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(bC+p+12))) = uint8(hZ)
	bE = bC - 1
	eu = int32(uint32(bD)>>4) & et
	if eu != 0 {
		bC = bE
		bD = eu
		goto bm
	}
	m.StepsLeft = b - 1
	h0 = Fn255(m, aa, 25338920, 2, bE+p+13, 3-bE)
	a = m.M
	b = m.StepsLeft
	bF = h0
	goto p
bj:
	if ek&67108864 != 0 {
		goto bl
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if 10 <= uint32(O) {
		goto bn
	}
	bw = 3
	bx = O
bo:
	if bx != 0 {
		goto bp
	}
	eo = O
bq:
	if eo == 0 {
		goto br
	}
	by = bw
bs:
	m.StepsLeft = b - 1
	hU = Fn255(m, aa, 1, 0, p+11+by, 3-by)
	a = m.M
	b = m.StepsLeft
	bF = hU
	goto p
bn:
	el = 100
	em = base.I32_div_u_s(O, el)
	en = 1
	hS = int32(*(*uint16)(unsafe.Add(a, uint32((O-em*el)&255<<(uint(en)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(p)+12)) = uint16(hS)
	bw = en
	bx = em
	goto bo
bp:
	eo = 0
	goto bq
br:
	ep = 1
	eq = bw - ep
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(bx<<(uint(ep)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(eq+(p+11)))) = uint8(hT)
	by = eq
	goto bs
bt:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	bM = 3
	bN = ih
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eE = 15
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bN&eE)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(bM+q+12))) = uint8(ii)
	bO = bM - 1
	eF = int32(uint32(bN)>>4) & eE
	if eF != 0 {
		bM = bO
		bN = eF
		goto bu
	}
	m.StepsLeft = b - 1
	ij = Fn255(m, l1, 25338920, 2, bO+q+13, 3-bO)
	a = m.M
	b = m.StepsLeft
	bP = ij
	goto g
K:
	if ev&67108864 != 0 {
		goto bt
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if 10 <= uint32(P) {
		goto bv
	}
	bG = 3
	bH = P
bw:
	if bH != 0 {
		goto bx
	}
	ez = P
by:
	if ez == 0 {
		goto bz
	}
	bI = bG
bA:
	m.StepsLeft = b - 1
	ic = Fn255(m, l1, 1, 0, q+11+bI, 3-bI)
	a = m.M
	b = m.StepsLeft
	bP = ic
	goto g
bv:
	ew = 100
	ex = base.I32_div_u_s(P, ew)
	ey = 1
	ia = int32(*(*uint16)(unsafe.Add(a, uint32((P-ex*ew)&255<<(uint(ey)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(q)+12)) = uint16(ia)
	bG = ey
	bH = ex
	goto bw
bx:
	ez = 0
	goto by
bz:
	eA = 1
	eB = bG - eA
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(bH<<(uint(eA)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(eB+(q+11)))) = uint8(ib)
	bI = eB
	goto bA
N:
	j0 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j1 = *(*int64)(unsafe.Add(a, uint32(l1)))
	il = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(il)
	*(*int64)(unsafe.Add(a, uint32(c))) = j1
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21519904
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	eG = 16
	ab = c + eG
	im = m.G0
	r = im - eG
	m.G0 = r
	eH = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	if eH&33554432 == 0 {
		goto bB
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bT = 3
	bU = iq
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = 15
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(bU&eO)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(bT+r+7))) = uint8(ir)
	bV = bT - 1
	eP = int32(uint32(bU)>>4) & eO
	if eP != 0 {
		bT = bV
		bU = eP
		goto bC
	}
	m.StepsLeft = b - 1
	is = Fn255(m, ab, 25338920, 2, bV+r+8, 3-bV)
	a = m.M
	b = m.StepsLeft
	bZ = is
q:
	m.G0 = r + 16
	if bZ != 0 {
		d = f
		goto a
	}
	iw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ix = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iy = *(*int32)(unsafe.Add(a, uint32(ix)+12))
	m.StepsLeft = b - 1
	iz = m.T0[iy].(func(*base.Module, int32, int32, int32) int32)(m, iw, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if iz != 0 {
		d = f
		goto a
	}
	B = e + 6
	goto Q
bD:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	bW = 3
	bX = it
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eQ = 15
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(bX&eQ)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(bW+r+12))) = uint8(iu)
	bY = bW - 1
	eR = int32(uint32(bX)>>4) & eQ
	if eR != 0 {
		bW = bY
		bX = eR
		goto bE
	}
	m.StepsLeft = b - 1
	iv = Fn255(m, ab, 25338920, 2, bY+r+13, 3-bY)
	a = m.M
	b = m.StepsLeft
	bZ = iv
	goto q
bB:
	if eH&67108864 != 0 {
		goto bD
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if 10 <= uint32(Q) {
		goto bF
	}
	bQ = 3
	bR = Q
bG:
	if bR != 0 {
		goto bH
	}
	eL = Q
bI:
	if eL == 0 {
		goto bJ
	}
	bS = bQ
bK:
	m.StepsLeft = b - 1
	ip = Fn255(m, ab, 1, 0, r+11+bS, 3-bS)
	a = m.M
	b = m.StepsLeft
	bZ = ip
	goto q
bF:
	eI = 100
	eJ = base.I32_div_u_s(Q, eI)
	eK = 1
	in = int32(*(*uint16)(unsafe.Add(a, uint32((Q-eJ*eI)&255<<(uint(eK)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(r)+12)) = uint16(in)
	bQ = eK
	bR = eJ
	goto bG
bH:
	eL = 0
	goto bI
bJ:
	eM = 1
	eN = bQ - eM
	io = int32(*(*uint8)(unsafe.Add(a, uint32(bR<<(uint(eM)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(eN+(r+11)))) = uint8(io)
	bS = eN
	goto bK
bL:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	b6 = 3
	b7 = iL
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e1 = 15
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(b7&e1)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(b6+s+12))) = uint8(iM)
	b8 = b6 - 1
	e2 = int32(uint32(b7)>>4) & e1
	if e2 != 0 {
		b6 = b8
		b7 = e2
		goto bM
	}
	m.StepsLeft = b - 1
	iN = Fn255(m, l1, 25338920, 2, b8+s+13, 3-b8)
	a = m.M
	b = m.StepsLeft
	b9 = iN
	goto h
O:
	if eS&67108864 != 0 {
		goto bL
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if 10 <= uint32(R) {
		goto bN
	}
	b0 = 3
	b1 = R
bO:
	if b1 != 0 {
		goto bP
	}
	eW = R
bQ:
	if eW == 0 {
		goto bR
	}
	b2 = b0
bS:
	m.StepsLeft = b - 1
	iH = Fn255(m, l1, 1, 0, s+11+b2, 3-b2)
	a = m.M
	b = m.StepsLeft
	b9 = iH
	goto h
bN:
	eT = 100
	eU = base.I32_div_u_s(R, eT)
	eV = 1
	iF = int32(*(*uint16)(unsafe.Add(a, uint32((R-eU*eT)&255<<(uint(eV)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(s)+12)) = uint16(iF)
	b0 = eV
	b1 = eU
	goto bO
bP:
	eW = 0
	goto bQ
bR:
	eX = 1
	eY = b0 - eX
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(b1<<(uint(eX)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(eY+(s+11)))) = uint8(iG)
	b2 = eY
	goto bS
R:
	j2 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	iP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(iP)
	*(*int64)(unsafe.Add(a, uint32(c))) = j3
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21519904
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	e3 = 16
	ac = c + e3
	iQ = m.G0
	t = iQ - e3
	m.G0 = t
	e4 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if e4&33554432 == 0 {
		goto bT
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	cd = 3
	ce = iU
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fb = 15
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(ce&fb)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(cd+t+7))) = uint8(iV)
	cf = cd - 1
	fc = int32(uint32(ce)>>4) & fb
	if fc != 0 {
		cd = cf
		ce = fc
		goto bU
	}
	m.StepsLeft = b - 1
	iW = Fn255(m, ac, 25338920, 2, cf+t+8, 3-cf)
	a = m.M
	b = m.StepsLeft
	cj = iW
r:
	m.G0 = t + 16
	if cj != 0 {
		d = f
		goto a
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	i2 = *(*int32)(unsafe.Add(a, uint32(i1)+12))
	m.StepsLeft = b - 1
	i3 = m.T0[i2].(func(*base.Module, int32, int32, int32) int32)(m, i0, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if i3 != 0 {
		d = f
		goto a
	}
	C = e + 7
	goto U
bV:
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	cg = 3
	ch = iX
bW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = 15
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(ch&fd)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(cg+t+12))) = uint8(iY)
	ci = cg - 1
	fe = int32(uint32(ch)>>4) & fd
	if fe != 0 {
		cg = ci
		ch = fe
		goto bW
	}
	m.StepsLeft = b - 1
	iZ = Fn255(m, ac, 25338920, 2, ci+t+13, 3-ci)
	a = m.M
	b = m.StepsLeft
	cj = iZ
	goto r
bT:
	if e4&67108864 != 0 {
		goto bV
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if 10 <= uint32(S) {
		goto bX
	}
	ca = 3
	cb = S
bY:
	if cb != 0 {
		goto bZ
	}
	e8 = S
b0:
	if e8 == 0 {
		goto b1
	}
	cc = ca
b2:
	m.StepsLeft = b - 1
	iT = Fn255(m, ac, 1, 0, t+11+cc, 3-cc)
	a = m.M
	b = m.StepsLeft
	cj = iT
	goto r
bX:
	e5 = 100
	e6 = base.I32_div_u_s(S, e5)
	e7 = 1
	iR = int32(*(*uint16)(unsafe.Add(a, uint32((S-e6*e5)&255<<(uint(e7)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(t)+12)) = uint16(iR)
	ca = e7
	cb = e6
	goto bY
bZ:
	e8 = 0
	goto b0
b1:
	e9 = 1
	fa = ca - e9
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(cb<<(uint(e9)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(fa+(t+11)))) = uint8(iS)
	cc = fa
	goto b2
b3:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	cq = 3
	cr = jf
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fo = 15
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(cr&fo)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(cq+u+12))) = uint8(jg)
	cs = cq - 1
	fp = int32(uint32(cr)>>4) & fo
	if fp != 0 {
		cq = cs
		cr = fp
		goto b4
	}
	m.StepsLeft = b - 1
	jh = Fn255(m, l1, 25338920, 2, cs+u+13, 3-cs)
	a = m.M
	b = m.StepsLeft
	ct = jh
	goto i
S:
	if ff&67108864 != 0 {
		goto b3
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if 10 <= uint32(T) {
		goto b5
	}
	ck = 3
	cl = T
b6:
	if cl != 0 {
		goto b7
	}
	fj = T
b8:
	if fj == 0 {
		goto b9
	}
	cm = ck
ca:
	m.StepsLeft = b - 1
	jb = Fn255(m, l1, 1, 0, u+11+cm, 3-cm)
	a = m.M
	b = m.StepsLeft
	ct = jb
	goto i
b5:
	fg = 100
	fh = base.I32_div_u_s(T, fg)
	fi = 1
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32((T-fh*fg)&255<<(uint(fi)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(u)+12)) = uint16(i9)
	ck = fi
	cl = fh
	goto b6
b7:
	fj = 0
	goto b8
b9:
	fk = 1
	fl = ck - fk
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(cl<<(uint(fk)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(fl+(u+11)))) = uint8(ja)
	cm = fl
	goto ca
V:
	j4 = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	j5 = *(*int64)(unsafe.Add(a, uint32(l1)))
	jj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+15)) = uint8(jj)
	*(*int64)(unsafe.Add(a, uint32(c))) = j5
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = j4
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 21519904
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c + 15
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = c
	fq = 16
	ad = c + fq
	jk = m.G0
	v = jk - fq
	m.G0 = v
	fr = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if fr&33554432 == 0 {
		goto cb
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cx = 3
	cy = jo
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fy = 15
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(cy&fy)+uint32(_consts[3]))))
	*(*uint8)(unsafe.Add(a, uint32(cx+v+7))) = uint8(jp)
	cz = cx - 1
	fz = int32(uint32(cy)>>4) & fy
	if fz != 0 {
		cx = cz
		cy = fz
		goto cc
	}
	m.StepsLeft = b - 1
	jq = Fn255(m, ad, 25338920, 2, cz+v+8, 3-cz)
	a = m.M
	b = m.StepsLeft
	cD = jq
s:
	m.G0 = v + 16
	if cD != 0 {
		d = f
		goto a
	}
	ju = *(*int32)(unsafe.Add(a, uint32(c)+16))
	jv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jw = *(*int32)(unsafe.Add(a, uint32(jv)+12))
	m.StepsLeft = b - 1
	jx = m.T0[jw].(func(*base.Module, int32, int32, int32) int32)(m, ju, 21519893, 2)
	a = m.M
	b = m.StepsLeft
	if jx != 0 {
		d = f
		goto a
	}
	goto j
cd:
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cA = 3
	cB = jr
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fA = 15
	js = int32(*(*uint8)(unsafe.Add(a, uint32(cB&fA)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(cA+v+12))) = uint8(js)
	cC = cA - 1
	fB = int32(uint32(cB)>>4) & fA
	if fB != 0 {
		cA = cC
		cB = fB
		goto ce
	}
	m.StepsLeft = b - 1
	jt = Fn255(m, ad, 25338920, 2, cC+v+13, 3-cC)
	a = m.M
	b = m.StepsLeft
	cD = jt
	goto s
cb:
	if fr&67108864 != 0 {
		goto cd
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if 10 <= uint32(U) {
		goto cf
	}
	cu = 3
	cv = U
cg:
	if cv != 0 {
		goto ch
	}
	fv = U
ci:
	if fv == 0 {
		goto cj
	}
	cw = cu
ck:
	m.StepsLeft = b - 1
	jn = Fn255(m, ad, 1, 0, v+11+cw, 3-cw)
	a = m.M
	b = m.StepsLeft
	cD = jn
	goto s
cf:
	fs = 100
	ft = base.I32_div_u_s(U, fs)
	fu = 1
	jl = int32(*(*uint16)(unsafe.Add(a, uint32((U-ft*fs)&255<<(uint(fu)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(v)+12)) = uint16(jl)
	cu = fu
	cv = ft
	goto cg
ch:
	fv = 0
	goto ci
cj:
	fw = 1
	fx = cu - fw
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(cv<<(uint(fw)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(fx+(v+11)))) = uint8(jm)
	cw = fx
	goto ck
cl:
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	cK = 3
	cL = jJ
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = 15
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(cL&fL)+uint32(_consts[0]))))
	*(*uint8)(unsafe.Add(a, uint32(cK+w+12))) = uint8(jK)
	cM = cK - 1
	fM = int32(uint32(cL)>>4) & fL
	if fM != 0 {
		cK = cM
		cL = fM
		goto cm
	}
	m.StepsLeft = b - 1
	jL = Fn255(m, l1, 25338920, 2, cM+w+13, 3-cM)
	a = m.M
	b = m.StepsLeft
	cN = jL
	goto k
X:
	if fC&67108864 != 0 {
		goto cl
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if 10 <= uint32(V) {
		goto cn
	}
	cE = 3
	cF = V
co:
	if cF != 0 {
		goto cp
	}
	fG = V
cq:
	if fG == 0 {
		goto cr
	}
	cG = cE
cs:
	m.StepsLeft = b - 1
	jF = Fn255(m, l1, 1, 0, w+11+cG, 3-cG)
	a = m.M
	b = m.StepsLeft
	cN = jF
	goto k
cn:
	fD = 100
	fE = base.I32_div_u_s(V, fD)
	fF = 1
	jD = int32(*(*uint16)(unsafe.Add(a, uint32((V-fE*fD)&255<<(uint(fF)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(w)+12)) = uint16(jD)
	cE = fF
	cF = fE
	goto co
cp:
	fG = 0
	goto cq
cr:
	fH = 1
	fI = cE - fH
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(cF<<(uint(fH)%32))+uint32(_consts[2]))))
	*(*uint8)(unsafe.Add(a, uint32(fI+(w+11)))) = uint8(jE)
	cG = fI
	goto cs
}
func Fn1145(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var g, b, l, X, G, by, bz, H, t, bA, bB, bC, Y, Z, bD, bE int32
	var bF, bG, bH, I, bI, bJ, o, u, v, aa, ab, bK, bL, ac, bM, f int32
	var bN, bO, p, ad, ae, af, w, bP, J, ag, ah, bQ, x, q, y, ai int32
	var aj, bR, bS, ak, al, bT, bU, z, A, bV, am, bW, bX, bY, an, ao int32
	var ap, aq, K, L, bZ, b0, ar, b1, B, as, at, h, b2, b3, au, b4 int32
	var b5, b6, b7, k, av, b8, b9, aw, ca, cb, cc, cd, ce, cf, cg, ch int32
	var ci, r, ax, ay, az, N, cj, aA, ck, n, cl, cm, cn, co, aB, aC int32
	var aD, aE, cp, cq, cr, cs, O, P, aF, aG, C, e, Q, ct, cu, c int32
	var cv, cw, aH, R, cx, cy, cz, aI, cA, cB, S, cC, aJ, aK, aL, aM int32
	var cD, cE, T, cF, aN, aO, aP, aQ, cG, cH, U, cI, aR, aS, aT, V int32
	var cJ, aU, aV, aW, aX, cK, cL, D, cM, aY, aZ, a0, cN, a1, a2, a3 int32
	var a4, cO, cP, W, cQ, a5, a6, a7, E, cR, a8, a9, ba, cS, bb, bc int32
	var bd, be, cT, cU, s, cV, bf, bg, bh, cW, bi, bj, bk, cX, bl, bm int32
	var bn, bo, cY, cZ, i, bp, c0, c1, c2, c3, bq, br, c4, c5, c6, c7 int32
	var c8, c9, da, db, dc, dd, bs, bt, de, df, dg, dh, di, j int32
	var F, bu, bv, dj, bw, bx, dk int64
	g = m.G0
	b = g + -64
	m.G0 = b
	l = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(l)))
	G = *(*int32)(unsafe.Add(a, uint32(X)))
	by = *(*int32)(unsafe.Add(a, uint32(G)))
	if by != 25358736 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l)+12))
	H = bz - 16
	t = *(*int32)(unsafe.Add(a, uint32(H)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if base.B2i32(t != bA)|base.B2i32(l2 != t) != 0 {
		goto h
	}
	bB = *(*int32)(unsafe.Add(a, uint32(H)))
	if bB&128 != 0 {
		goto h
	}
	o = l2
	u = l
f:
	if uint32(l2-1) < uint32(o) {
		goto o
	}
p:
	if uint32(l2) <= uint32(o) {
		goto q
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l1)))
	f = bM
r:
	bN = *(*int32)(unsafe.Add(a, uint32(f)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	p = *(*int32)(unsafe.Add(a, uint32(bO)))
	if base.B2i32(p != 25454128)&base.B2i32(p != 25454104) != 0 {
		goto i
	}
	bu = *(*int64)(unsafe.Add(a, uint32(f+16)))
	ad = base.I32_wrap_i64(bu)
	if ad&1|base.B2i32(bu&4 != 0)|base.B2i32(uint32(int32(uint32(ad)>>5)) < uint32(l2)) != 0 {
		goto i
	}
	ae = 1
	if l2 == 0 {
		j = ae
		goto a
	}
	af = l2
	w = 16
s:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f+24)))
	J = bP + w
	bv = *(*int64)(unsafe.Add(a, uint32(J)))
	if bv&-4294967296 != -506806140928 {
		B = J
		goto g
	}
	ag = base.I32_wrap_i64(bv)
	if uint32(ag) < 15 {
		B = J
		goto g
	}
	ah = 16
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(f+ah))))
	if bQ&ah == 0 {
		goto t
	}
	x = ag - 14
	q = *(*int32)(unsafe.Add(a, uint32(f+32)))
	y = *(*int32)(unsafe.Add(a, uint32(q)))
	ai = *(*int32)(unsafe.Add(a, uint32(y)+4))
	aj = 48
	if ai&aj == aj {
		goto u
	}
	ak = 1023
	al = int32(uint32(ai)>>11) & ak
	if al != ak {
		L = al
		goto j
	}
	bT = *(*int32)(unsafe.Add(a, uint32(y)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(bU+5))))
	A = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if A == 0 {
		K = z
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(y)+4))
	am = bV&15 - 1
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if bW&8 != 0 {
		goto v
	}
	bY = *(*int32)(unsafe.Add(a, uint32(A+am<<2)+44))
	an = bY
w:
	ao = int32(uint32(an) >> 8)
	if ao == 16777215 {
		K = z
		goto k
	}
	ap = ao + 1
	if uint32(z) < uint32(ap) {
		goto x
	}
	aq = z
y:
	K = aq
k:
	L = K
j:
	if uint32(L) <= uint32(x) {
		goto z
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(q)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	ar = int32(uint32(b0)>>6) & 31
	if uint32(x) < uint32(ar) {
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(q)+8))
	B = b1 + (x-ar)<<3
g:
	dj = *(*int64)(unsafe.Add(a, uint32(B)))
	*(*int64)(unsafe.Add(a, uint32(l3+w-16))) = dj
	as = af - 1
	if as != 0 {
		af = as
		w = w + 8
		goto s
	}
	j = ae
a:
	m.G0 = b - -64
	m.StepsLeft = d
	return j
B:
	df = *(*int32)(unsafe.Add(a, uint32(b)+28))
	dg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(b)))
	di = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	j = 0
	goto a
C:
	m.StepsLeft = d - 1
	de = Fn6146(m, l0, l1, l2, l3)
	a = m.M
	d = m.StepsLeft
	j = de
	goto a
z:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8617159
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620856
	base.Wasm_trap_unreachable()
	for {
	}
D:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
i:
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) != 0 {
		goto E
	}
	at = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if at != 0 {
		n = at
		goto d
	}
	h = 0
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(b2-16))))
	if b3&8 != 0 {
		k = h
		goto c
	}
	bw = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if bw&-4294967296 == -515396075520 {
		k = h
		goto c
	}
	au = base.I32_wrap_i64(bw)
	if au == 0 {
		k = h
		goto c
	}
	bx = *(*int64)(unsafe.Add(a, uint32(au+40)))
	if base.B2i32(bx&8 == 0) == 0 {
		goto F
	}
	if bx&16 == 0 {
		k = h
		goto c
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if b4 != 0 {
		k = h
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if b5 != 0 {
		k = h
		goto c
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if b6 != 0 {
		k = 1
		goto c
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	k = base.B2i32(b7 != 0)
c:
	av = k
G:
	if av != 0 {
		n = h
		goto d
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(b8-16))))
	if b9&8 == 0 {
		n = h
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ca = *(*int32)(unsafe.Add(a, uint32(aw)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	cc = *(*int32)(unsafe.Add(a, uint32(cb)))
	if cc != 25489056 {
		n = h
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if cd == 0 {
		n = h
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(aw+16)))
	cf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ce)+8))))
	cg = *(*int32)(unsafe.Add(a, uint32(f+32)))
	ch = *(*int32)(unsafe.Add(a, uint32(f)))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)))
	r = *(*int32)(unsafe.Add(a, uint32(ci)))
	if base.B2i32(uint32(r) < 25493792)|base.B2i32(25494656 <= uint32(r)) != 0 {
		goto H
	}
	ax = 25494368
	if uint32(r) < uint32(ax) {
		goto I
	}
	ay = ax
J:
	if uint32(r) < 25494080 {
		goto K
	}
	az = ay
L:
	N = base.I32_div_s(r-az, int32(24))
	if base.B2i32(14 < uint32(N))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(N)%32))&1 == 0) != 0 {
		goto M
	}
	cj = *(*int32)(unsafe.Add(a, uint32(N<<2)+uint32(_consts[5])))
	aA = cj
N:
	ck = base.I32_div_u_s(cf-cg, aA)
	n = ck
d:
	if l2 == n {
		goto C
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l1)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)))
	co = *(*int32)(unsafe.Add(a, uint32(cn)))
	aB = co
O:
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+20))
	if aC == 0 {
		goto l
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+28))
	if aD == 0 {
		goto l
	}
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aE
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l3
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 12
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = cp
	m.StepsLeft = d - 1
	cq = m.T0[aD].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, aE, l2, b)
	a = m.M
	d = m.StepsLeft
	cr = *(*int32)(unsafe.Add(a, uint32(b)))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	j = cq
	goto a
e:
	m.StepsLeft = d - 1
	bH = Fn1136(m, l)
	a = m.M
	d = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bH != 0 {
		f = I
		goto r
	}
	bI = *(*int32)(unsafe.Add(a, uint32(I)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI-12)))
	o = bJ
	u = I
	goto f
h:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(X)+8)))
	if bC&4 != 0 {
		goto e
	}
	Y = *(*int32)(unsafe.Add(a, uint32(G)+8))
	if Y == 0 {
		o = t
		u = l
		goto f
	}
	Z = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(Z)+72))
	bE = *(*int32)(unsafe.Add(a, uint32(bD+56)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+36))
	if Y != bF {
		goto e
	}
	bG = *(*int32)(unsafe.Add(a, uint32(Z)+1152))
	if bG == 0 {
		o = t
		u = l
		goto f
	}
	goto e
o:
	v = 0
	aa = l2
P:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ab = l3 + v
	bK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	F = *(*int64)(unsafe.Add(a, uint32(bK+v)))
	*(*int64)(unsafe.Add(a, uint32(ab))) = F
	bL = base.B2i32(F&-4294967296 == -506806140928)
	if bL&base.B2i32(base.I32_wrap_i64(F) != 1) != 0 {
		goto D
	}
	if F&-4294967296 == -506806140928 {
		goto Q
	}
R:
	ac = aa - 1
	if ac != 0 {
		v = v + 8
		aa = ac
		goto P
	}
	goto p
Q:
	*(*int64)(unsafe.Add(a, uint32(ab))) = -523986010112
	goto R
q:
	j = 1
	goto a
u:
	bR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	bS = *(*int32)(unsafe.Add(a, uint32(bR-12)))
	L = bS
	goto j
v:
	bX = int32(*(*uint16)(unsafe.Add(a, uint32(A+am<<1)+36)))
	an = bX
	goto w
x:
	aq = ap
	goto y
A:
	B = q + x<<3 + 16
	goto g
l:
	if l2 == 0 {
		goto S
	}
	O = l0 + 48
	P = l0 + 52
	aF = g + -28
	aG = g + -56
	C = l3
	e = 0
	Q = 1
T:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	*(*int32)(unsafe.Add(a, uint32(b))) = P
	dk = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	ct = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ct
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dk | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 2
	cu = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = g + -36
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = cu
	if 0 <= e {
		goto U
	}
	c = g + -10
	if uint32(e) <= 999999 {
		goto V
	}
	if uint32(e) <= 99999999 {
		goto W
	}
	W = base.I32_div_u_s(e, int32(100000000))
	if uint32(e) <= 999999999 {
		goto X
	}
	s = 1
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(W<<(uint(s)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cV)
	bf = e - W*100000000
	bg = 1000000
	bh = base.I32_div_u_s(bf, bg)
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(bh<<(uint(s)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cW)
	bi = bf - bh*bg
	bj = 10000
	bk = base.I32_div_u_s(bi, bj)
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(bk<<(uint(s)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cX)
	bl = bi - bk*bj
	bm = 65535
	bn = 100
	bo = base.I32_div_u_s(bl&bm, bn)
	cY = int32(*(*uint16)(unsafe.Add(a, uint32(bo<<(uint(s)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cY)
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32((bl-bo*bn)&bm<<(uint(s)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cZ)
	i = g + 0
b:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
	m.StepsLeft = d - 1
	bp = Fn6707(m, l0, c, i-c, g+-24)
	a = m.M
	d = m.StepsLeft
	if bp == 0 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = bp
Y:
	c0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	bq = *(*int32)(unsafe.Add(a, uint32(c3)+20))
	if bq != 0 {
		goto Z
	}
m:
	m.StepsLeft = d - 1
	c4 = Fn6978(m, l0, l1, aG, aF, C)
	a = m.M
	d = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(c5))) = c6
	c7 = *(*int32)(unsafe.Add(a, uint32(b)))
	c8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(c7))) = c8
	if c4 != 0 {
		goto n
	}
	j = 0
	goto a
E:
	aB = p
	goto O
F:
	av = 1
	goto G
M:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aA = 1
	goto N
I:
	ay = 25494080
	goto J
K:
	az = 25493792
	goto L
S:
	j = 1
	goto a
aa:
	j = bs
	goto a
U:
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = Q
	goto Y
V:
	if uint32(e) <= 9999 {
		goto ab
	}
	S = base.I32_div_u_s(e, int32(10000))
	if uint32(e) <= 99999 {
		goto ac
	}
	T = 1
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(T)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cF)
	aN = e - S*10000
	aO = 65535
	aP = 100
	aQ = base.I32_div_u_s(aN&aO, aP)
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(aQ<<(uint(T)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cG)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32((aN-aQ*aP)&aO<<(uint(T)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cH)
	i = g + -4
	goto b
ab:
	if uint32(e) <= 99 {
		goto ad
	}
	aH = e & 65535
	R = base.I32_div_u_s(aH, int32(100))
	if uint32(e) <= 999 {
		goto ae
	}
	aI = 1
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(R<<(uint(aI)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cA)
	cB = int32(*(*uint16)(unsafe.Add(a, uint32((e-R*100)&65535<<(uint(aI)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cB)
	i = g + -6
	goto b
ad:
	if !(uint32(e) <= 9) {
		cw = int32(*(*uint16)(unsafe.Add(a, uint32(e<<1)+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cw)
		i = g + -8
		goto b
	}
	cv = e | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cv)
	i = g + -9
	goto b
ae:
	cx = R | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cx)
	cy = base.I32_rem_u_s(aH, int32(100))
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(cy<<1)+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cz)
	i = g + -7
	goto b
ac:
	cC = S | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cC)
	aJ = base.I32_rem_u_s(e, int32(10000))
	aK = 100
	aL = base.I32_div_u_s(aJ, aK)
	aM = 1
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(aL<<(uint(aM)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cD)
	cE = int32(*(*uint16)(unsafe.Add(a, uint32((aJ-aL*aK)&65535<<(uint(aM)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cE)
	i = g + -5
	goto b
W:
	U = base.I32_div_u_s(e, int32(1000000))
	if !(uint32(e) <= 9999999) {
		D = 1
		cM = int32(*(*uint16)(unsafe.Add(a, uint32(U<<(uint(D)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cM)
		aY = e - U*1000000
		aZ = 10000
		a0 = base.I32_div_u_s(aY, aZ)
		cN = int32(*(*uint16)(unsafe.Add(a, uint32(a0<<(uint(D)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cN)
		a1 = aY - a0*aZ
		a2 = 65535
		a3 = 100
		a4 = base.I32_div_u_s(a1&a2, a3)
		cO = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<(uint(D)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cO)
		cP = int32(*(*uint16)(unsafe.Add(a, uint32((a1-a4*a3)&a2<<(uint(D)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cP)
		i = g + -2
		goto b
	}
	cI = U + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cI)
	aR = base.I32_rem_u_s(e, int32(1000000))
	aS = 10000
	aT = base.I32_div_u_s(aR, aS)
	V = 1
	cJ = int32(*(*uint16)(unsafe.Add(a, uint32(aT<<(uint(V)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cJ)
	aU = aR - aT*aS
	aV = 65535
	aW = 100
	aX = base.I32_div_u_s(aU&aV, aW)
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<(uint(V)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cK)
	cL = int32(*(*uint16)(unsafe.Add(a, uint32((aU-aX*aW)&aV<<(uint(V)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cL)
	i = g + -3
	goto b
X:
	cQ = W | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cQ)
	a5 = base.I32_rem_u_s(e, int32(100000000))
	a6 = 1000000
	a7 = base.I32_div_u_s(a5, a6)
	E = 1
	cR = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<(uint(E)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cR)
	a8 = a5 - a7*a6
	a9 = 10000
	ba = base.I32_div_u_s(a8, a9)
	cS = int32(*(*uint16)(unsafe.Add(a, uint32(ba<<(uint(E)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cS)
	bb = a8 - ba*a9
	bc = 65535
	bd = 100
	be = base.I32_div_u_s(bb&bc, bd)
	cT = int32(*(*uint16)(unsafe.Add(a, uint32(be<<(uint(E)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cT)
	cU = int32(*(*uint16)(unsafe.Add(a, uint32((bb-be*bd)&bc<<(uint(E)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(cU)
	i = g + -1
	goto b
n:
	bs = 1
	bt = e + bs
	if l2 != bt {
		C = C + 8
		e = bt
		Q = Q + 2
		goto T
	}
	goto aa
af:
	m.StepsLeft = d - 1
	c9 = m.T0[br].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l1, aG, aF, C)
	a = m.M
	d = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(b)+28))
	db = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(b)))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	if c9 != 0 {
		goto n
	}
	j = 0
	goto a
Z:
	br = *(*int32)(unsafe.Add(a, uint32(bq)+12))
	if br != 0 {
		goto af
	}
	goto m
	goto m
}
func Fn1337(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aR, b, e, aS, aT, aU, P, aV, aW, aX, l, aY, aZ, a0, a1, a2 int32
	var Q, a3, a4, n, t, R, S, a5, a6, a7, a8, T, a9, x, U, V int32
	var ba, W, X, y, z, Y, A, bb, bc, B, Z, bd, be, bf, aa, ab int32
	var bg, bh, bi, bj, bk, u, o, bl, ac, ad, ae, af, bm, ag, p, v int32
	var bn, C, bo, bp, bq, br, bs, bt, bu, bv, bw, bx, ah, ai, aj, D int32
	var ak, by, al, am, an, E, ao, F, bz, bA, bB, bC, bD, f, bE, ap int32
	var bF, g, q, bG, aq, ar, as, bH, at, au, av, bI, aw, ax, ay, az int32
	var bJ, bK, aA, aB, G, bL, bM, bN, bO, bP, bQ, aC, r, bR, bS, bT int32
	var bU, aD, aE, aF, h, bV, bW, H, I, J, K, bX, bY, bZ int32
	var L, aG, b0, s, aH, k, aI, N, d, b1, aJ, aK, O, aL, aM, aN int64
	var b2, i, aO, j, aP, aQ, w float64
	_, _, _ = aW, aZ, bX
	aR = m.G0
	b = aR - 96
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = e
	if e != 0 {
		goto m
	}
n:
	L = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aG = L & -4294967296
	if aG == -498216206336 {
		goto o
	}
	if L&-17179869184 == -532575944704 {
		goto p
	}
	m.StepsLeft = c - 1
	a4 = Fn6871(m, l0, l2+8)
	a = m.M
	c = m.StepsLeft
	n = a4
q:
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = n
	t = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = t
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = R
	if n == 0 {
		goto r
	}
	S = b + 76
	a5 = *(*int32)(unsafe.Add(a, uint32(n)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	if a7 == 25358736 {
		goto s
	}
	T = 0
	m.StepsLeft = c - 1
	a9 = Fn1138(m, l0, S, b+56)
	a = m.M
	c = m.StepsLeft
	if a9 == T {
		h = T
		goto a
	}
t:
	if l1 != 0 {
		goto u
	}
	x = 8637704
v:
	s = *(*int64)(unsafe.Add(a, uint32(x)))
	aH = s & -4294967296
	if aH == -541165879296 {
		goto w
	}
	if uint64(s) < 18446743528248705024 {
		goto x
	}
	if aH != -489626271744 {
		goto g
	}
	U = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s))))
	if U&2048 == 0 {
		goto g
	}
	j = base.F64_convert_i32_u(int32(uint32(U) >> 16))
c:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = j
	k = *(*int64)(unsafe.Add(a, uint32(b)+56))
	aP = base.F64_convert_i64_u(k)
	if base.F64_lt(j, float64(0)) != 0 {
		goto y
	}
	aQ = math.Float64frombits(uint64(0x8000000000000000))
z:
	w = base.F64_add(j, aQ)
	if base.F64_lt(w, float64(0))|base.F64_ge(w, aP) != 0 {
		goto A
	}
	if 4294967296 <= uint64(k) {
		goto B
	}
	y = base.I32_wrap_i64(k)
	z = *(*int32)(unsafe.Add(a, uint32(b)+76))
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	A = *(*int32)(unsafe.Add(a, uint32(Y)))
	bb = *(*int32)(unsafe.Add(a, uint32(A)))
	if bb != 25358736 {
		goto e
	}
	bc = *(*int32)(unsafe.Add(a, uint32(z)+12))
	B = bc - 16
	Z = *(*int32)(unsafe.Add(a, uint32(B)+4))
	bd = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if Z != bd {
		goto h
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if be&128 != 0 {
		goto h
	}
	if uint64(k) <= uint64(base.I64_extend_i32_u(Z)) {
		goto f
	}
h:
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+8)))
	if bf&4 != 0 {
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if aa == 0 {
		goto f
	}
	ab = *(*int32)(unsafe.Add(a, uint32(A)+4))
	bg = *(*int32)(unsafe.Add(a, uint32(ab)+72))
	bh = *(*int32)(unsafe.Add(a, uint32(bg+56)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+36))
	if aa != bi {
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ab)+1152))
	if bj == 0 {
		goto f
	}
e:
	m.StepsLeft = c - 1
	bk = Fn1136(m, z)
	a = m.M
	c = m.StepsLeft
	if bk != 0 {
		goto C
	}
f:
	u = 0
	m.StepsLeft = c - 1
	o = Fn1181(m, l0, y, u, u)
	a = m.M
	c = m.StepsLeft
	if o == u {
		h = u
		goto a
	}
	bl = *(*int32)(unsafe.Add(a, uint32(b)+76))
	m.StepsLeft = c - 1
	Fn1336(m, o, bl, y)
	a = m.M
	c = m.StepsLeft
	ac = 1
	ad = base.I32_trunc_sat_f64_u(w)
	if uint32(l1) <= uint32(ac) {
		goto D
	}
	ae = l2 + 24
E:
	af = *(*int32)(unsafe.Add(a, uint32(o)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(af-16)))
	ag = af + ad<<3
	aI = *(*int64)(unsafe.Add(a, uint32(ag)))
	if uint64(aI) < 18446743571198377984 {
		goto b
	}
	p = base.I32_wrap_i64(aI)
	v = p & -1048576
	bn = *(*int32)(unsafe.Add(a, uint32(v)))
	if bn != 0 {
		goto b
	}
	C = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bo = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(C)+8))))
	if bo == 0 {
		goto b
	}
	bp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(bp)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto b
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(C)+16)))
	if bq == 1 {
		goto F
	}
G:
	bv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, bv, p, bx)
	a = m.M
	c = m.StepsLeft
b:
	N = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(ag))) = N
	if uint64(N) < 18446743571198377984 {
		goto i
	}
	ah = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(N)&-1048576)))
	if ah == 0 {
		goto i
	}
	ai = 1
	m.StepsLeft = c - 1
	Fn1174(m, ah, o, ai, int32(uint32(bm)>>21)+ad, ai)
	a = m.M
	c = m.StepsLeft
i:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(o) | -498216206336
	h = ac
a:
	bV = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bW = *(*int32)(unsafe.Add(a, uint32(b)+72))
	H = h
	I = bW
	J = bV
j:
	*(*int32)(unsafe.Add(a, uint32(J))) = I
	K = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if K != 0 {
		goto H
	}
I:
	m.G0 = b + 96
	m.StepsLeft = c
	return H
m:
	aS = 8506399
	aT = 8488466
	aU = b + 80
	P = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	aV = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aV) <= uint32(P) {
		goto J
	}
K:
	aW = 4
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+4))))
	l = aX + P*40
	aY = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l))), uint32(aS))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+4)), uint32(aT))
	aZ = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+8)), uint32(aU))
	a0 = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+32)), uint32(a0))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+24)), uint32(aY))
	a1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	a2 = a1 + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(a2))
	goto n
J:
	m.StepsLeft = c - 1
	Fn5250(m, e)
	a = m.M
	c = m.StepsLeft
	goto K
o:
	n = base.I32_wrap_i64(L)
	goto q
p:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if aG == -532575944704 {
		goto L
	}
	Q = 8529440
M:
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = 0
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 68
	H = 0
	I = a3
	J = l0 + 12
	goto j
L:
	Q = 8480040
	goto M
r:
	H = 0
	I = R
	J = t
	goto j
s:
	a8 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	b0 = int64(*(*uint32)(unsafe.Add(a, uint32(a8-4))))
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = b0
	goto t
u:
	x = l2 + 16
	goto v
w:
	j = base.F64_convert_i32_s(base.I32_wrap_i64(s))
	goto c
x:
	i = base.F64_reinterpret_i64(s)
N:
	if base.F64_eq(i, float64(0)) != 0 {
		j = float64(0)
		goto c
	}
	if base.F64_eq(i, i) != 0 {
		goto O
	}
	aO = float64(0)
P:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(i)&9223372036854775807) {
		j = aO
		goto c
	}
	j = base.F64_add(base.F64_trunc(i), float64(0))
	goto c
g:
	V = 0
	m.StepsLeft = c - 1
	ba = Fn1672(m, l0, x, b+48)
	a = m.M
	c = m.StepsLeft
	if ba == V {
		h = V
		goto a
	}
	b2 = *(*float64)(unsafe.Add(a, uint32(b)+48))
	i = b2
	goto N
O:
	aO = i
	goto P
y:
	aQ = aP
	goto z
A:
	W = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 596, W, 1)
	a = m.M
	c = m.StepsLeft
	h = W
	goto a
B:
	X = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 33, X, 1)
	a = m.M
	c = m.StepsLeft
	h = X
	goto a
C:
	aj = 0
	m.StepsLeft = c - 1
	D = Fn1183(m, l0, y, aj)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = D
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 36
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ak
	if D != 0 {
		goto Q
	}
	aD = aj
	aE = ak
	aF = t
R:
	*(*int32)(unsafe.Add(a, uint32(aF))) = aE
	h = aD
	goto a
D:
	ae = 8637704
	goto E
F:
	br = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+68))
	bt = m.G1
	bu = *(*int32)(unsafe.Add(a, uint32(bt+172)))
	if bs != bu {
		goto b
	}
	goto G
Q:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = l0 + 52
	by = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = by
	if k == 0 {
		goto S
	}
	al = 24
	am = b + al
	if uint32(l1) <= 1 {
		goto T
	}
	an = l2 + al
U:
	E = l0 + 48
	ao = b + 92
	F = 1
	d = 0
V:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if bz == 0 {
		goto k
	}
	m.StepsLeft = c - 1
	bA = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if bA != 0 {
		goto k
	}
	r = 0
d:
	bR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(b)+40))
	bU = *(*int32)(unsafe.Add(a, uint32(b)+36))
	aD = r
	aE = bT
	aF = bU
	goto R
S:
	aC = D
W:
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(aC) | -498216206336
	r = 1
	goto d
T:
	an = 8637704
	goto U
X:
	bQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aC = bQ
	goto W
Y:
	r = 0
	goto d
k:
	if d == base.I64_extend_i32_u(base.I32_trunc_sat_f64_u(w)) {
		goto Z
	}
	m.StepsLeft = c - 1
	bB = Fn1160(m, l0, S, d, am)
	a = m.M
	c = m.StepsLeft
	if bB == 0 {
		r = 0
		goto d
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = 2
	bC = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(E))) = b + 84
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = bC
	if d&2147483648 == 0 {
		goto ab
	}
	bD = m.G0
	f = bD - 48
	m.G0 = f
	if uint64(d) <= 4294967295 {
		goto ac
	}
	ap = f + 16
	if 10000000000 <= uint64(d) {
		goto ad
	}
	O = d
	g = ap
ae:
	aL = 100000000
	aM = base.I64_div_u_s(O, aL)
	q = 1
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(aM)<<(uint(q)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bG)
	aq = base.I32_wrap_i64(O - aM*aL)
	ar = 1000000
	as = base.I32_div_u_s(aq, ar)
	bH = int32(*(*uint16)(unsafe.Add(a, uint32(as<<(uint(q)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+2)) = uint16(bH)
	at = aq - as*ar
	au = 10000
	av = base.I32_div_u_s(at, au)
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(av<<(uint(q)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+4)) = uint16(bI)
	aw = at - av*au
	ax = 65535
	ay = 100
	az = base.I32_div_u_s(aw&ax, ay)
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(az<<(uint(q)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+6)) = uint16(bJ)
	bK = int32(*(*uint16)(unsafe.Add(a, uint32((aw-az*ay)&ax<<(uint(q)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(g)+8)) = uint16(bK)
	aA = g + 10
af:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = 0
	aB = f + 16
	m.StepsLeft = c - 1
	G = Fn6707(m, l0, aB, aA-aB, f+8)
	a = m.M
	c = m.StepsLeft
	if G != 0 {
		goto ag
	}
ah:
	m.G0 = f + 48
	if G != 0 {
		goto l
	}
	bL = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bM = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	r = 0
	goto d
Z:
	b1 = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = b1
	goto aa
l:
	m.StepsLeft = c - 1
	bN = Fn6838(m, l0, b+44, ao, am, 1)
	a = m.M
	c = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bP = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(bO))) = bP
	if bN != 0 {
		goto ai
	}
	goto Y
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = F
	goto l
ac:
	m.StepsLeft = c - 1
	bE = Fn622(m, f+16, base.I32_wrap_i64(d))
	a = m.M
	c = m.StepsLeft
	aA = bE
	goto af
ad:
	aJ = 10000000000
	aK = base.I64_div_u_s(d, aJ)
	m.StepsLeft = c - 1
	bF = Fn622(m, ap, base.I32_wrap_i64(aK))
	a = m.M
	c = m.StepsLeft
	O = d - aK*aJ
	g = bF
	goto ae
ag:
	*(*int32)(unsafe.Add(a, uint32(ao))) = G
	goto ah
ai:
	aN = d + 1
	if k == aN {
		goto X
	}
	F = F + 2
	d = aN
	goto V
H:
	bX = 8
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(K)+8))))
	bZ = bY - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(K)+8)), uint32(bZ))
	goto I
}
func Fn1467(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var d, b, e, ag, ah, ai, F, aj, ak, al, j, am, an, ao, ap, aq int32
	var t, G, ar, H, as, I, at, J, au, K, av, L, aw, ax, f, u int32
	var ay, az, aA int32
	var k, l, n, o, p, q, r int64
	var N, O, P, Q, R, S, T, v, g, U, h, V, W, X, aB, aC float64
	var Y, Z, w, x, y, z, A, aa, B, ab, C, ac, D, ad, i, ae float64
	var s, af, E float64
	_, _, _ = ak, an, ay
	d = m.G0
	b = d + -64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = e
	if e != 0 {
		goto g
	}
h:
	if l1 != 0 {
		goto i
	}
	t = 8637704
j:
	k = *(*int64)(unsafe.Add(a, uint32(t)))
	if uint64(k) <= 18446743536838639615 {
		goto k
	}
	G = 0
	m.StepsLeft = c - 1
	ar = Fn1672(m, l0, t, d+-16)
	a = m.M
	c = m.StepsLeft
	if ar == G {
		f = G
		goto a
	}
l:
	if 2 <= uint32(l1) {
		goto m
	}
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = 0
n:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = 4607182418800017408
o:
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = 0
p:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = 0
q:
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = 0
	v = float64(0)
c:
	*(*float64)(unsafe.Add(a, uint32(b))) = v
r:
	g = *(*float64)(unsafe.Add(a, uint32(b)+48))
	if base.F64_eq(g, g) != 0 {
		goto s
	}
	X = g
t:
	aB = *(*float64)(unsafe.Add(a, uint32(b)+40))
	aC = *(*float64)(unsafe.Add(a, uint32(b)+32))
	m.StepsLeft = c - 1
	Y = Fn1377(m, X, aB, aC)
	a = m.M
	c = m.StepsLeft
	Z = math.Float64frombits(uint64(0x7ff8000000000000))
	w = *(*float64)(unsafe.Add(a, uint32(b)+24))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(w)&9223372036854775807) {
		i = Z
		goto b
	}
	x = *(*float64)(unsafe.Add(a, uint32(b)+16))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(x)&9223372036854775807) {
		i = math.Float64frombits(uint64(0x7ff8000000000000))
		goto b
	}
	y = *(*float64)(unsafe.Add(a, uint32(b)+8))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(y)&9223372036854775807) {
		i = math.Float64frombits(uint64(0x7ff8000000000000))
		goto b
	}
	z = *(*float64)(unsafe.Add(a, uint32(b)))
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(z)&9223372036854775807) {
		i = math.Float64frombits(uint64(0x7ff8000000000000))
		goto b
	}
	A = float64(0)
	if base.F64_eq(z, A) != 0 {
		goto u
	}
	aa = base.F64_add(base.F64_trunc(z), A)
v:
	B = float64(0)
	if base.F64_eq(w, B) != 0 {
		goto w
	}
	ab = base.F64_mul(base.F64_add(base.F64_trunc(w), B), float64(3.6e+06))
x:
	C = float64(0)
	if base.F64_eq(x, C) != 0 {
		goto y
	}
	ac = base.F64_mul(base.F64_add(base.F64_trunc(x), C), float64(60000))
z:
	D = float64(0)
	if base.F64_eq(y, D) != 0 {
		goto A
	}
	ad = base.F64_mul(base.F64_add(base.F64_trunc(y), D), float64(1000))
B:
	i = base.F64_add(aa, base.F64_add(base.F64_add(ab, ac), ad))
b:
	if uint64(base.I64_reinterpret_f64(i)&9223372036854775807) < 9218868437227405312 {
		goto C
	}
	ae = math.Float64frombits(uint64(0x7ff8000000000000))
D:
	if uint64(base.I64_reinterpret_f64(Y)&9223372036854775807) < 9218868437227405312 {
		goto E
	}
	s = math.Float64frombits(uint64(0x7ff8000000000000))
F:
	if base.F64_le(base.F64_abs(s), float64(8.64e+15)) == 0 {
		E = Z
		goto d
	}
	af = float64(0)
	if base.F64_eq(s, af) != 0 {
		E = af
		goto d
	}
	E = base.F64_add(base.F64_trunc(s), float64(0))
d:
	*(*float64)(unsafe.Add(a, uint32(l2))) = E
	f = 1
a:
	u = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if u != 0 {
		goto G
	}
H:
	m.G0 = b - -64
	m.StepsLeft = c
	return f
g:
	ag = 8503635
	ah = 8571565
	ai = d + -4
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	aj = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(aj) <= uint32(F) {
		goto I
	}
J:
	ak = 4
	al = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+4))))
	j = al + F*40
	am = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j))), uint32(ag))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+4)), uint32(ah))
	an = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(ai))
	ao = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+32)), uint32(ao))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+24)), uint32(am))
	ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	aq = ap + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(aq))
	goto h
I:
	m.StepsLeft = c - 1
	Fn5250(m, e)
	a = m.M
	c = m.StepsLeft
	goto J
i:
	t = l2 + 16
	goto j
k:
	if uint64(k) < 18446743528248705024 {
		goto K
	}
	N = base.F64_convert_i32_s(base.I32_wrap_i64(k))
L:
	*(*float64)(unsafe.Add(a, uint32(b)+48)) = N
	goto l
K:
	N = base.F64_reinterpret_i64(k)
	goto L
e:
	if uint32(l1) < 4 {
		goto o
	}
	o = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	if uint64(o) <= 18446743536838639615 {
		goto M
	}
	J = 0
	m.StepsLeft = c - 1
	au = Fn1672(m, l0, l2+40, d+-40)
	a = m.M
	c = m.StepsLeft
	if au == J {
		f = J
		goto a
	}
N:
	if l1 == 4 {
		goto p
	}
	p = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	if uint64(p) <= 18446743536838639615 {
		goto O
	}
	K = 0
	m.StepsLeft = c - 1
	av = Fn1672(m, l0, l2+48, d+-48)
	a = m.M
	c = m.StepsLeft
	if av == K {
		f = K
		goto a
	}
P:
	if uint32(l1) < 6 {
		goto q
	}
	q = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	if uint64(q) <= 18446743536838639615 {
		goto Q
	}
	L = 0
	m.StepsLeft = c - 1
	aw = Fn1672(m, l0, l2+56, d+-56)
	a = m.M
	c = m.StepsLeft
	if aw == L {
		f = L
		goto a
	}
R:
	if l1 == 6 {
		v = float64(0)
		goto c
	}
	r = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	if uint64(r) <= 18446743536838639615 {
		goto S
	}
	m.StepsLeft = c - 1
	ax = Fn1672(m, l0, l2 - -64, b)
	a = m.M
	c = m.StepsLeft
	if ax != 0 {
		goto r
	}
	f = 0
	goto a
T:
	I = 0
	m.StepsLeft = c - 1
	at = Fn1672(m, l0, l2+32, d+-32)
	a = m.M
	c = m.StepsLeft
	if at == I {
		f = I
		goto a
	}
	goto e
m:
	l = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if uint64(l) <= 18446743536838639615 {
		goto U
	}
	H = 0
	m.StepsLeft = c - 1
	as = Fn1672(m, l0, l2+24, d+-24)
	a = m.M
	c = m.StepsLeft
	if as == H {
		f = H
		goto a
	}
V:
	if l1 == 2 {
		goto n
	}
	n = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if 18446743536838639615 < uint64(n) {
		goto T
	}
	if uint64(n) < 18446743528248705024 {
		goto W
	}
	P = base.F64_convert_i32_s(base.I32_wrap_i64(n))
X:
	*(*float64)(unsafe.Add(a, uint32(b)+32)) = P
	goto e
U:
	if uint64(l) < 18446743528248705024 {
		goto Y
	}
	O = base.F64_convert_i32_s(base.I32_wrap_i64(l))
Z:
	*(*float64)(unsafe.Add(a, uint32(b)+40)) = O
	goto V
Y:
	O = base.F64_reinterpret_i64(l)
	goto Z
W:
	P = base.F64_reinterpret_i64(n)
	goto X
M:
	if uint64(o) < 18446743528248705024 {
		goto aa
	}
	Q = base.F64_convert_i32_s(base.I32_wrap_i64(o))
ab:
	*(*float64)(unsafe.Add(a, uint32(b)+24)) = Q
	goto N
aa:
	Q = base.F64_reinterpret_i64(o)
	goto ab
O:
	if uint64(p) < 18446743528248705024 {
		goto ac
	}
	R = base.F64_convert_i32_s(base.I32_wrap_i64(p))
ad:
	*(*float64)(unsafe.Add(a, uint32(b)+16)) = R
	goto P
ac:
	R = base.F64_reinterpret_i64(p)
	goto ad
Q:
	if uint64(q) < 18446743528248705024 {
		goto ae
	}
	S = base.F64_convert_i32_s(base.I32_wrap_i64(q))
af:
	*(*float64)(unsafe.Add(a, uint32(b)+8)) = S
	goto R
ae:
	S = base.F64_reinterpret_i64(q)
	goto af
S:
	if uint64(r) < 18446743528248705024 {
		goto ag
	}
	T = base.F64_convert_i32_s(base.I32_wrap_i64(r))
ah:
	v = T
	goto c
ag:
	T = base.F64_reinterpret_i64(r)
	goto ah
s:
	U = float64(0)
	if base.F64_eq(g, U) != 0 {
		h = U
		goto f
	}
	if 9218868437227405311 < uint64(base.I64_reinterpret_f64(g)&9223372036854775807) {
		h = g
		goto f
	}
	h = base.F64_add(base.F64_trunc(g), float64(0))
f:
	if base.F64_le(h, float64(99)) != 0 {
		goto ai
	}
	V = h
aj:
	if base.F64_ge(h, float64(0)) != 0 {
		goto ak
	}
	W = h
al:
	X = W
	goto t
ai:
	V = base.F64_add(h, float64(1900))
	goto aj
ak:
	W = V
	goto al
u:
	aa = A
	goto v
w:
	ab = B
	goto x
y:
	ac = C
	goto z
A:
	ad = D
	goto B
C:
	ae = base.F64_add(base.F64_mul(Y, float64(8.64e+07)), i)
	goto D
E:
	s = ae
	goto F
G:
	ay = 8
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	aA = az - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(u)+8)), uint32(aA))
	goto H
}
func Fn2008(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, j, aD, aE, aF, aa, aG, aH, aI, s, aJ, aK, aL, aM, aN int32
	var z, aO, aP, aQ, aR, aS, aT, ab, t, J, aU, aV, K, aW, L, aX int32
	var ac, aY, aZ, a0, a1, a2, N, ad, ae, a3, a4, a5, a6, a7, A, B int32
	var a8, k, a9, ba, C, u, bb, bc, O, bd, be, af, bf, ag, D, P int32
	var bg, bh, ah, bi, bj, bk, ai, bl, bm, d, bn, bo, bp, bq, br, bs int32
	var bt, bu, aj, bv, ak, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG int32
	var bH, g, E, h, bI, F, G, bJ, bK, bL, bM, bN, bO, e, bP, bQ int32
	var bR, bS, bT, bU, bV, bW, al, bX, am, bY, bZ, b0, b1, b2, b3, b4 int32
	var b5, b6, b7, b8, b9, i, v, an, ca, cb, cc, cd, ce, Q, ao, ap int32
	var cf, R, aq, ar, S, as, at, cg, H, T, ch, au, av, ci, cj, w int32
	var ck, cl, x, cm, cn, U, co, cp, cq int32
	var I, V, aw, cr, cs, ax, W, ct, l, o, ay, cu, X, Y, cv, n int64
	var p, y, Z int64
	var cw, q, az, r, aA, aB, aC float64
	_, _, _ = aH, aK, co
	f = m.G0
	c = f + -64
	m.G0 = c
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = j
	if j != 0 {
		goto s
	}
t:
	I = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	V = I & -4294967296
	if V != -498216206336 {
		goto u
	}
	z = base.I32_wrap_i64(I)
	aO = *(*int32)(unsafe.Add(a, uint32(z)))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if aQ != 25380952 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+uint32(_consts[8])))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)+32))
	ab = aT | 4
	t = z
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if aU&16 == 0 {
		goto d
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(J)+8)))
	if aV&8 != 0 {
		goto d
	}
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	aW = *(*int32)(unsafe.Add(a, uint32(K)))
	L = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	if L == 0 {
		N = K
		goto j
	}
	aX = *(*int32)(unsafe.Add(a, uint32(L)+16))
	if aX == 0 {
		N = K
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(L)+20))
	if ac == 0 {
		goto d
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	a0 = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, aZ, ab, t)
	a = m.M
	b = m.StepsLeft
	if a0 != 0 {
		goto d
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(t)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	N = a2
j:
	ad = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if ad != 0 {
		t = ad
		goto v
	}
w:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+uint32(_consts[9])))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+1836))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	A = f + -24
	B = 0
	a8 = m.G0
	k = a8 - 16
	m.G0 = k
	*(*uint16)(unsafe.Add(a, uint32(k)+4)) = uint16(B)
	m.StepsLeft = b - 1
	a9 = Fn6859(m, l0, z, a7, k+12, k)
	a = m.M
	b = m.StepsLeft
	if a9 == B {
		D = B
		goto g
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if ba == 0 {
		goto x
	}
	aw = *(*int64)(unsafe.Add(a, uint32(k)))
	C = base.I32_wrap_i64(aw)
	u = *(*int32)(unsafe.Add(a, uint32(k)+12))
	switch base.I32_wrap_i64(int64(uint64(aw)>>32))&255 - 3 {
	case 0:
		goto y
	case 1:
		goto z
	default:
	}
	if C&24 != 0 {
		D = B
		goto g
	}
	O = int32(uint32(C) >> 8)
	bd = *(*int32)(unsafe.Add(a, uint32(u)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	af = int32(uint32(be)>>6) & 31
	if uint32(O) < uint32(af) {
		goto A
	}
	bf = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ag = bf + (O-af)<<3
B:
	cs = *(*int64)(unsafe.Add(a, uint32(ag)))
	*(*int64)(unsafe.Add(a, uint32(A))) = cs
k:
	D = 1
g:
	m.G0 = k + 16
	if D == 0 {
		goto a
	}
	ax = *(*int64)(unsafe.Add(a, uint32(c)+40))
	if ax&-4294967296 != -498216206336 {
		goto a
	}
	P = base.I32_wrap_i64(ax)
	bg = *(*int32)(unsafe.Add(a, uint32(P)))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)))
	ah = *(*int32)(unsafe.Add(a, uint32(bh)))
	if base.B2i32(ah != 25515568)&base.B2i32(ah != 25515592) != 0 {
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(P+16))))
	if bi&96 != 0 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(P+24)))
	if bj != 1021 {
		goto a
	}
	bk = *(*int32)(unsafe.Add(a, uint32(z+16)))
	E = bk
l:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = E
	h = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = h
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + -24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bI
	F = 0
	if E == F {
		x = F
		goto e
	}
	if l1 != 0 {
		goto C
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)+uint32(_consts[9])))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+2112))
	Q = bN
	ao = f + -24
D:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ao
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = Q
	*(*int32)(unsafe.Add(a, uint32(h))) = f + -36
	if Q != 0 {
		goto m
	}
	w = 0
f:
	ck = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cl = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(ck))) = cl
	x = w
e:
	cm = *(*int32)(unsafe.Add(a, uint32(c)+40))
	cn = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(cm))) = cn
	U = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if U != 0 {
		goto E
	}
F:
	m.G0 = c - -64
	m.StepsLeft = b
	return x
s:
	aD = 8506935
	aE = 8447864
	aF = f + -12
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	aG = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(aG) <= uint32(aa) {
		goto G
	}
H:
	aH = 4
	aI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+4))))
	s = aI + aa*40
	aJ = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s))), uint32(aD))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+4)), uint32(aE))
	aK = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+8)), uint32(aF))
	aL = 1376401
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+32)), uint32(aL))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(s)+24)), uint32(aJ))
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	aN = aM + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(aN))
	goto t
G:
	m.StepsLeft = b - 1
	Fn5250(m, j)
	a = m.M
	b = m.StepsLeft
	goto H
a:
	bm = m.G0
	d = bm - 16
	m.G0 = d
	W = *(*int64)(unsafe.Add(a, uint32(l2+8)))
	if W&-4294967296 == -498216206336 {
		goto I
	}
	l = W
J:
	o = l & -4294967296
	if o != -541165879296 {
		goto K
	}
	m.StepsLeft = b - 1
	br = Fn1778(m, l0, base.I32_wrap_i64(l), 0)
	a = m.M
	b = m.StepsLeft
	g = br
b:
	m.G0 = d + 16
	E = g
	goto l
L:
	if I&-17179869184 != -532575944704 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8447864
	*(*int32)(unsafe.Add(a, uint32(c))) = 8494651
	if V == -532575944704 {
		goto M
	}
	ai = 8529440
N:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, c, 1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 0
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = f + -24
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bl
	x = 0
	goto e
u:
	if V != -489626271744 {
		goto L
	}
	E = base.I32_wrap_i64(I)
	goto l
O:
	ae = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(ae)
	m.StepsLeft = b - 1
	a3 = Fn6859(m, l0, t, ab, f+-36, f+-24)
	a = m.M
	b = m.StepsLeft
	if a3 == ae {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if a4 != 0 {
		goto a
	}
	goto w
d:
	goto O
x:
	*(*int64)(unsafe.Add(a, uint32(A))) = -523986010112
	goto k
z:
	m.StepsLeft = b - 1
	bc = Fn6155(m, u, C, A)
	a = m.M
	b = m.StepsLeft
	D = bc
	goto g
y:
	bb = *(*int32)(unsafe.Add(a, uint32(u)+12))
	cr = *(*int64)(unsafe.Add(a, uint32(bb+C<<3)))
	*(*int64)(unsafe.Add(a, uint32(A))) = cr
	goto k
A:
	ag = u + O<<3 + 16
	goto B
M:
	ai = 8480040
	goto N
P:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)+uint32(_consts[9])))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+1300))
	g = bH
	goto b
Q:
	bD = *(*int32)(unsafe.Add(a, uint32(d)))
	bE = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE
	g = 0
	goto b
I:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bn
	m.StepsLeft = b - 1
	bo = Fn6869(m, l0, 3, d+8)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		goto Q
	}
	ct = *(*int64)(unsafe.Add(a, uint32(d)+8))
	bp = *(*int32)(unsafe.Add(a, uint32(d)))
	bq = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(bp))) = bq
	l = ct
	goto J
R:
	if uint64(l) <= 18446743528248705023 {
		goto S
	}
	if o <= -493921239041 {
		goto T
	}
	if o != -493921239040 {
		goto U
	}
	*(*uint32)(unsafe.Add(a, uint32(d)+8)) = uint32(l)
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 32
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bw
	m.StepsLeft = b - 1
	bx = Fn5390(m, l0, d+8, 10)
	a = m.M
	b = m.StepsLeft
	by = *(*int32)(unsafe.Add(a, uint32(d)))
	bz = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	g = bx
	goto b
K:
	if o != -489626271744 {
		goto R
	}
	g = base.I32_wrap_i64(l)
	goto b
S:
	m.StepsLeft = b - 1
	bs = Fn1790(m, l0, base.F64_reinterpret_i64(l), 10)
	a = m.M
	b = m.StepsLeft
	g = bs
	goto b
n:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+uint32(_consts[9])))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+2112))
	g = bC
	goto b
T:
	if o == -532575944704 {
		goto P
	}
	if o != -515396075520 {
		goto n
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+uint32(_consts[9])))
	if base.I32_wrap_i64(l) != 0 {
		goto V
	}
	aj = 544
W:
	bv = *(*int32)(unsafe.Add(a, uint32(bu+aj)))
	g = bv
	goto b
V:
	aj = 1876
	goto W
U:
	if o != -485331304448 {
		goto n
	}
	ak = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, ak)
	a = m.M
	b = m.StepsLeft
	g = ak
	goto b
m:
	ap = 0
	if uint32(l1) < 2 {
		H = ap
		goto h
	}
	y = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	Z = y & -4294967296
	if Z == -523986010112 {
		H = ap
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+48))
	R = *(*int32)(unsafe.Add(a, uint32(cf)+4))
	if Z == -541165879296 {
		goto X
	}
	if uint64(y) < 18446743528248705024 {
		goto Y
	}
	if Z != -489626271744 {
		goto o
	}
	at = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y))))
	if at&2048 == 0 {
		goto o
	}
	r = base.F64_convert_i32_u(int32(uint32(at) >> 16))
i:
	aA = base.F64_convert_i32_u(R)
	if base.F64_gt(r, aA) != 0 {
		goto Z
	}
	aB = r
aa:
	if base.F64_lt(r, float64(0)) != 0 {
		goto ab
	}
	aC = aB
ac:
	H = base.I32_trunc_sat_f64_u(aC)
h:
	T = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if ch&16 != 0 {
		av = T
		goto p
	}
	m.StepsLeft = b - 1
	au = Fn5955(m, T, l0)
	a = m.M
	b = m.StepsLeft
	if au != 0 {
		av = au
		goto p
	}
	w = 0
	goto f
q:
	if X&-4294967296 == -489626271744 {
		goto ad
	}
	bO = m.G0
	e = bO - 16
	m.G0 = e
	Y = *(*int64)(unsafe.Add(a, uint32(G)))
	if Y&-4294967296 == -498216206336 {
		goto ae
	}
	n = Y
af:
	p = n & -4294967296
	if p != -541165879296 {
		goto ag
	}
	m.StepsLeft = b - 1
	bT = Fn1778(m, l0, base.I32_wrap_i64(n), 0)
	a = m.M
	b = m.StepsLeft
	i = bT
c:
	m.G0 = e + 16
	v = i
ah:
	if v == 0 {
		goto ai
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if cb&16 != 0 {
		goto aj
	}
	m.StepsLeft = b - 1
	cd = Fn5955(m, v, l0)
	a = m.M
	b = m.StepsLeft
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	Q = cd
	ao = ce
	goto D
ak:
	cu = *(*int64)(unsafe.Add(a, uint32(G)))
	X = cu
	goto q
C:
	G = l2 + 16
	ay = *(*int64)(unsafe.Add(a, uint32(G)))
	if ay&-4294967296 != -498216206336 {
		X = ay
		goto q
	}
	m.StepsLeft = b - 1
	bJ = Fn2282(m, l0, G, f+-36)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		x = F
		goto e
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if bK != 1 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = 8475314
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8407693
	m.StepsLeft = b - 1
	Fn11038(m, l0, 77, f+-48, 1)
	a = m.M
	b = m.StepsLeft
	x = F
	goto e
ad:
	v = base.I32_wrap_i64(X)
	goto ah
al:
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[9])))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+1300))
	i = b9
	goto c
am:
	b5 = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b5))) = b6
	i = 0
	goto c
ae:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bP
	m.StepsLeft = b - 1
	bQ = Fn6869(m, l0, 3, e+8)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		goto am
	}
	cv = *(*int64)(unsafe.Add(a, uint32(e)+8))
	bR = *(*int32)(unsafe.Add(a, uint32(e)))
	bS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bS
	n = cv
	goto af
an:
	if uint64(n) <= 18446743528248705023 {
		goto ao
	}
	if p <= -493921239041 {
		goto ap
	}
	if p != -493921239040 {
		goto aq
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(n)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = bY
	m.StepsLeft = b - 1
	bZ = Fn5390(m, l0, e+8, 10)
	a = m.M
	b = m.StepsLeft
	b0 = *(*int32)(unsafe.Add(a, uint32(e)))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(b0))) = b1
	i = bZ
	goto c
ag:
	if p != -489626271744 {
		goto an
	}
	i = base.I32_wrap_i64(n)
	goto c
ao:
	m.StepsLeft = b - 1
	bU = Fn1790(m, l0, base.F64_reinterpret_i64(n), 10)
	a = m.M
	b = m.StepsLeft
	i = bU
	goto c
r:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+uint32(_consts[9])))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)+2112))
	i = b4
	goto c
ap:
	if p == -532575944704 {
		goto al
	}
	if p != -515396075520 {
		goto r
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+uint32(_consts[9])))
	if base.I32_wrap_i64(n) != 0 {
		goto ar
	}
	al = 544
as:
	bX = *(*int32)(unsafe.Add(a, uint32(bW+al)))
	i = bX
	goto c
ar:
	al = 1876
	goto as
aq:
	if p != -485331304448 {
		goto r
	}
	am = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, am)
	a = m.M
	b = m.StepsLeft
	i = am
	goto c
ai:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	an = 0
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = an
	ca = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f + -36
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ca
	w = an
	goto f
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	cc = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = f + -36
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cc
	goto m
at:
	w = 0
	goto f
X:
	aq = base.I32_wrap_i64(y)
	ar = 0
	if ar < aq {
		goto au
	}
	S = ar
av:
	if uint32(R) < uint32(S) {
		goto aw
	}
	as = S
ax:
	H = as
	goto h
au:
	S = aq
	goto av
aw:
	as = R
	goto ax
Y:
	q = base.F64_reinterpret_i64(y)
ay:
	if base.F64_eq(q, float64(0)) != 0 {
		r = float64(0)
		goto i
	}
	if base.F64_eq(q, q) != 0 {
		goto az
	}
	az = float64(0)
aA:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(q)&9223372036854775807) {
		r = az
		goto i
	}
	r = base.F64_add(base.F64_trunc(q), float64(0))
	goto i
o:
	m.StepsLeft = b - 1
	cg = Fn1672(m, l0, l2+24, f+-8)
	a = m.M
	b = m.StepsLeft
	if cg == 0 {
		goto at
	}
	cw = *(*float64)(unsafe.Add(a, uint32(c)+56))
	q = cw
	goto ay
az:
	az = q
	goto aA
Z:
	aB = aA
	goto aa
ab:
	aC = float64(0)
	goto ac
p:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	cj = Fn2007(m, av, ci, H)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(base.B2i32(cj != -1)) | -515396075520
	w = 1
	goto f
E:
	co = 8
	cp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U)+8))))
	cq = cp - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(U)+8)), uint32(cq))
	goto F
}
func Fn2111(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aW, b, R, h, S, i, p, v, T, q, r, aX, w, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, e, U, l, V, a8, a9, W, x, y int32
	var z, X, ba, bb, bc, bd, be, Y, A, bf, B, Z, bg, g, aa, s int32
	var j, bh, bi, bj, ab, bk, ac, ad, ae, af, bl, ag, bm, bn, bo, C int32
	var ah, ai, aj, ak, bp, bq, br, bs, al, bt, am, an, D, bu, bv, bw int32
	var bx, by, bz, bA, ao, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, E, bN, ap, bO, aq, n, ar, bP, bQ, bR, F, bS, as, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, f, t, k, at, G, o, au, b1, b2, av int32
	var H, I, J, aw, b3, b4, b5, b6, b7, b8, ax, b9, ay, ca, K, az int32
	var aA, aB, L, aC, cb, aD, aE, aF, cc, d, aG, cd, ce, aH, aI, cf int32
	var cg, ch, ci, cj, aJ, aK, aL, ck, u, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, aM, cv, cw, cx, cy, cz, cA, N, cB, cC, O, cD, cE int32
	var cF, cG, aN, aO, aP int32
	var aQ, cH, aR, aS, P, cI, cJ, aT, Q, cK, cL, cM, aU, cN, aV int64
	aW = m.G0
	b = aW - 112
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(S+48)))
	if aQ&-4294967296 == -498216206336 {
		goto m
	}
	i = S
n:
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(i+52))))
	if cH<<32 == -541165879296 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622642
	base.Wasm_trap_unreachable()
	for {
	}
m:
	i = base.I32_wrap_i64(aQ)
	goto n
o:
	aR = *(*int64)(unsafe.Add(a, uint32(i+56)))
	if aR&-4294967296 == -523986010112 {
		goto p
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+68)) = uint32(aR)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	p = 5
	v = b + 72
	T = i + 56
	aS = *(*int64)(unsafe.Add(a, uint32(T)))
	if uint64(aS) < 18446743571198377984 {
		goto c
	}
	q = base.I32_wrap_i64(aS)
	r = q & -1048576
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if aX != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if aY == 0 {
		goto c
	}
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(aZ)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if a0 == 1 {
		goto q
	}
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, a5, q, a7)
	a = m.M
	c = m.StepsLeft
c:
	P = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(T))) = P
	if uint64(P) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(P)&-1048576)))
	if e == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if U != i {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(p) < uint32(l) {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	W = a9 + l
	if uint32(W) < uint32(p) {
		goto e
	}
	x = 6
	y = W
t:
	if uint32(p) < uint32(l) {
		goto u
	}
	z = l
v:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = z
	if uint32(x) < uint32(y) {
		goto w
	}
	X = x
x:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = X - z
y:
	Y = *(*int32)(unsafe.Add(a, uint32(i+48)))
	A = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bf
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	Z = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bg = m.G0
	g = bg - 16
	m.G0 = g
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if aa == Z {
		goto z
	}
	s = aa
A:
	switch s - 2 {
	case 0:
		j = B
		goto a
	default:
	case 3:
		goto B
	case 7:
		goto C
	case 11:
		goto D
	case 15:
		goto E
	case 19:
		goto F
	case 23:
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	m.G0 = b + 112
	m.StepsLeft = c
	return aN
p:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	aN = 1
	aO = h
	aP = R
	goto j
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+68))
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+172)))
	if a2 != a4 {
		goto c
	}
	goto r
H:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto y
e:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if ba != 1 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if bb != 0 {
		goto b
	}
	if U != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = i
	bd = *(*int32)(unsafe.Add(a, uint32(e)+172))
	be = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bd) < uint32(be) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto b
s:
	V = 6
	if uint32(V) < uint32(l) {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	x = V
	y = a8 + l
	goto t
u:
	z = p
	goto v
w:
	X = y
	goto x
I:
	m.StepsLeft = c - 1
	bc = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if bc == 0 {
		goto H
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	if C == 0 {
		goto L
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9])))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(bp)+644)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI | -489626271744
	br = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9])))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+1724))
	al = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	am = b + 100
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	an = b + 96
	D = b + 108
	m.StepsLeft = c - 1
	bu = Fn6838(m, l0, an, D, b+80, 1)
	a = m.M
	c = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bu != 0 {
		goto M
	}
N:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	O = 0
k:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = O
	aO = cF
	aP = cG
	goto j
a:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+56)))
	ab = *(*int32)(unsafe.Add(a, uint32(bj+j<<2)+876))
	if ab != 0 {
		goto O
	}
	m.StepsLeft = c - 1
	ac = Fn5434(m, l0, s)
	a = m.M
	c = m.StepsLeft
	ad = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ae
	if ac == 0 {
		goto P
	}
	af = g + 12
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	ag = 0
	m.StepsLeft = c - 1
	bm = Fn1633(m, l0, s, base.B2i32(bl != ag), af, ag)
	a = m.M
	c = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = bm
	ah = bo
	ai = bn
R:
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	m.G0 = g + 16
	goto K
B:
	j = 1
	goto a
G:
	j = 6
	goto a
F:
	j = 5
	goto a
E:
	j = 4
	goto a
D:
	j = 3
	goto a
C:
	j = 2
	goto a
z:
	s = 2
	goto A
P:
	C = 0
	ah = ae
	ai = ad
	goto R
O:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + 20
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bk
	af = g + 12
	goto Q
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	O = B
	goto k
S:
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cJ | -498216206336
	bI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	E = *(*int32)(unsafe.Add(a, uint32(bM+32)))
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	ap = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(ap-16)))
	aq = ap + Y<<3
	aT = *(*int64)(unsafe.Add(a, uint32(aq)))
	if uint64(aT) < 18446743571198377984 {
		goto d
	}
	n = base.I32_wrap_i64(aT)
	ar = n & -1048576
	bP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bP != 0 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bQ)+8))))
	if bR == 0 {
		goto d
	}
	F = n & -1048576
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F|int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(bS)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)+32))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	if bT == 1 {
		goto T
	}
U:
	bY = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, bY, n, b0)
	a = m.M
	c = m.StepsLeft
d:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(aq))) = Q
	if uint64(Q) < 18446743571198377984 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Q)&-1048576)))
	if f == 0 {
		goto f
	}
	t = 1
	k = int32(uint32(bO)>>21) + Y
	at = *(*int32)(unsafe.Add(a, uint32(f)+188))
	G = E | t
	if at != G {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(k) < uint32(o) {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	av = b2 + o
	if uint32(av) < uint32(k) {
		goto g
	}
	H = k + t
	I = av
W:
	if uint32(k) < uint32(o) {
		goto X
	}
	J = o
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = J
	if uint32(H) < uint32(I) {
		goto Z
	}
	aw = H
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aw - J
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ax = b8 + 24
	b9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = b9 - 1
	*(*int64)(unsafe.Add(a, uint32(ax))) = base.I64_extend_i32_u(ay) | -541165879296
	if ay == 0 {
		goto ab
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	N = 1
l:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	O = N
	goto k
M:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[9])))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+1976))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if l1 != 0 {
		goto ad
	}
	ao = 8637704
ae:
	m.StepsLeft = c - 1
	bB = Fn6838(m, l0, an, D, ao, 1)
	a = m.M
	c = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	if bB != 0 {
		goto S
	}
	goto N
ad:
	ao = l2 + 16
	goto ae
T:
	bU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+68))
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW+172)))
	if bV != bX {
		goto d
	}
	goto U
g:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if b3 != 1 {
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G&-1048576)))
	if b4 != 0 {
		goto h
	}
	if at != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = G
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(b6) < uint32(b7) {
		goto h
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
h:
	goto f
V:
	au = k + t
	if uint32(au) < uint32(o) {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	H = au
	I = b1 + o
	goto W
X:
	J = k
	goto Y
Z:
	aw = I
	goto aa
ah:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = c - 1
	b5 = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if b5 == 0 {
		goto ah
	}
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	cv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	N = 0
	goto l
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cK = *(*int64)(unsafe.Add(a, uint32(K+48)))
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(cK)
	az = b + 88
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	cL = *(*int64)(unsafe.Add(a, uint32(K+40)))
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(cL)
	aA = b + 28
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	aB = 16
	cM = *(*int64)(unsafe.Add(a, uint32(K+aB)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(cM)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + aB
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	m.StepsLeft = c - 1
	L = Fn2110(m, l0, b+96, D)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if L == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(L) | -498216206336
	aD = 80
	aE = b + aD
	aF = b + 24
	cc = m.G0
	d = cc - aD
	m.G0 = d
	aG = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aG != 0 {
		goto aj
	}
	aJ = 1
	aK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aK == 0 {
		u = aJ
		goto i
	}
	aL = aK + 16
	aV = *(*int64)(unsafe.Add(a, uint32(aL)))
	if aV&25 != 8 {
		u = aJ
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(aL))) = aV&4294967278 | -541165879280
	m.StepsLeft = c - 1
	ck = Fn1951(m, l0, aF, aE)
	a = m.M
	c = m.StepsLeft
	u = ck
i:
	m.G0 = d + 80
	cl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	aM = 0
	if u == aM {
		N = aM
		goto l
	}
	goto ac
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cd
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(aG) | -498216206336
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 44
	aU = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aU
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l0 + 56
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 72
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ce
	cN = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cN
	aI = d + 16
	m.StepsLeft = c - 1
	cf = Fn5157(m, l0, aI, 8637704, d+24, aI, aH)
	a = m.M
	c = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	u = cf
	goto i
}
func Fn2112(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aW, b, R, h, S, i, p, v, T, q, r, aX, w, aY, aZ, a0 int32
	var a1, a2, a3, a4, a5, a6, a7, e, U, l, V, a8, a9, W, x, y int32
	var z, X, ba, bb, bc, bd, be, Y, A, bf, B, Z, bg, g, aa, s int32
	var j, bh, bi, bj, ab, bk, ac, ad, ae, af, bl, ag, bm, bn, bo, C int32
	var ah, ai, aj, ak, bp, bq, br, bs, al, bt, am, an, D, bu, bv, bw int32
	var bx, by, bz, bA, ao, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL int32
	var bM, E, bN, ap, bO, aq, n, ar, bP, bQ, bR, F, bS, as, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, f, t, k, at, G, o, au, b1, b2, av int32
	var H, I, J, aw, b3, b4, b5, b6, b7, b8, ax, b9, ay, ca, K, az int32
	var aA, aB, L, aC, cb, aD, aE, aF, cc, d, aG, cd, ce, aH, aI, cf int32
	var cg, ch, ci, cj, aJ, aK, aL, ck, u, cl, cm, cn, co, cp, cq, cr int32
	var cs, ct, cu, aM, cv, cw, cx, cy, cz, cA, N, cB, cC, O, cD, cE int32
	var cF, cG, aN, aO, aP int32
	var aQ, cH, aR, aS, P, cI, cJ, aT, Q, cK, cL, cM, aU, cN, aV int64
	aW = m.G0
	b = aW - 112
	m.G0 = b
	R = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 0
	h = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	S = *(*int32)(unsafe.Add(a, uint32(l2)))
	aQ = *(*int64)(unsafe.Add(a, uint32(S+48)))
	if aQ&-4294967296 == -498216206336 {
		goto m
	}
	i = S
n:
	cH = int64(*(*uint32)(unsafe.Add(a, uint32(i+52))))
	if cH<<32 == -541165879296 {
		goto o
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622642
	base.Wasm_trap_unreachable()
	for {
	}
m:
	i = base.I32_wrap_i64(aQ)
	goto n
o:
	aR = *(*int64)(unsafe.Add(a, uint32(i+56)))
	if aR&-4294967296 == -523986010112 {
		goto p
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+68)) = uint32(aR)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = -523986010112
	p = 5
	v = b + 72
	T = i + 56
	aS = *(*int64)(unsafe.Add(a, uint32(T)))
	if uint64(aS) < 18446743571198377984 {
		goto c
	}
	q = base.I32_wrap_i64(aS)
	r = q & -1048576
	aX = *(*int32)(unsafe.Add(a, uint32(r)))
	if aX != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(r)+32))
	aY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if aY == 0 {
		goto c
	}
	aZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(aZ)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto c
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	if a0 == 1 {
		goto q
	}
r:
	a5 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, a5, q, a7)
	a = m.M
	c = m.StepsLeft
c:
	P = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(T))) = P
	if uint64(P) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(P)&-1048576)))
	if e == 0 {
		goto b
	}
	U = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if U != i {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(p) < uint32(l) {
		goto s
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	W = a9 + l
	if uint32(W) < uint32(p) {
		goto e
	}
	x = 6
	y = W
t:
	if uint32(p) < uint32(l) {
		goto u
	}
	z = l
v:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = z
	if uint32(x) < uint32(y) {
		goto w
	}
	X = x
x:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = X - z
y:
	Y = *(*int32)(unsafe.Add(a, uint32(i+48)))
	A = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = bf
	B = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = B
	Z = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(Z)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 0
	bg = m.G0
	g = bg - 16
	m.G0 = g
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if aa == Z {
		goto z
	}
	s = aa
A:
	switch s - 2 {
	case 0:
		j = B
		goto a
	default:
	case 3:
		goto B
	case 7:
		goto C
	case 11:
		goto D
	case 15:
		goto E
	case 19:
		goto F
	case 23:
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	m.G0 = b + 112
	m.StepsLeft = c
	return aN
p:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	aN = 1
	aO = h
	aP = R
	goto j
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+68))
	a3 = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(a3+172)))
	if a2 != a4 {
		goto c
	}
	goto r
H:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto y
e:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if ba != 1 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(i&-1048576)))
	if bb != 0 {
		goto b
	}
	if U != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = i
	bd = *(*int32)(unsafe.Add(a, uint32(e)+172))
	be = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(bd) < uint32(be) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto b
s:
	V = 6
	if uint32(V) < uint32(l) {
		goto e
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	x = V
	y = a8 + l
	goto t
u:
	z = p
	goto v
w:
	X = y
	goto x
I:
	m.StepsLeft = c - 1
	bc = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if bc == 0 {
		goto H
	}
	goto J
K:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = C
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = aj
	if C == 0 {
		goto L
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bp = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9])))
	cI = int64(*(*uint32)(unsafe.Add(a, uint32(bp)+1552)))
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = bq
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cI | -489626271744
	br = *(*int32)(unsafe.Add(a, uint32(ak)+uint32(_consts[9])))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+1724))
	al = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	am = b + 100
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bt
	an = b + 96
	D = b + 108
	m.StepsLeft = c - 1
	bu = Fn6838(m, l0, an, D, b+80, 1)
	a = m.M
	c = m.StepsLeft
	bv = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bw = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bv))) = bw
	if bu != 0 {
		goto M
	}
N:
	bE = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bF = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	O = 0
k:
	cD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+64))
	aN = O
	aO = cF
	aP = cG
	goto j
a:
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+72))
	bj = *(*int32)(unsafe.Add(a, uint32(bi+56)))
	ab = *(*int32)(unsafe.Add(a, uint32(bj+j<<2)+876))
	if ab != 0 {
		goto O
	}
	m.StepsLeft = c - 1
	ac = Fn5434(m, l0, s)
	a = m.M
	c = m.StepsLeft
	ad = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ae
	if ac == 0 {
		goto P
	}
	af = g + 12
Q:
	bl = *(*int32)(unsafe.Add(a, uint32(v)))
	ag = 0
	m.StepsLeft = c - 1
	bm = Fn1633(m, l0, s, base.B2i32(bl != ag), af, ag)
	a = m.M
	c = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bo = *(*int32)(unsafe.Add(a, uint32(g)+8))
	C = bm
	ah = bo
	ai = bn
R:
	*(*int32)(unsafe.Add(a, uint32(ai))) = ah
	m.G0 = g + 16
	goto K
B:
	j = 1
	goto a
G:
	j = 6
	goto a
F:
	j = 5
	goto a
E:
	j = 4
	goto a
D:
	j = 3
	goto a
C:
	j = 2
	goto a
z:
	s = 2
	goto A
P:
	C = 0
	ah = ae
	ai = ad
	goto R
O:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + 20
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bk
	af = g + 12
	goto Q
L:
	*(*int32)(unsafe.Add(a, uint32(h))) = aj
	O = B
	goto k
S:
	cJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+96)))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cJ | -498216206336
	bI = *(*int32)(unsafe.Add(a, uint32(b)+72))
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(bI))) = bJ
	bK = *(*int32)(unsafe.Add(a, uint32(b)+88))
	bL = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(bK))) = bL
	bM = *(*int32)(unsafe.Add(a, uint32(b)+68))
	E = *(*int32)(unsafe.Add(a, uint32(bM+32)))
	bN = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = b + 100
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bN
	ap = *(*int32)(unsafe.Add(a, uint32(E)+12))
	bO = *(*int32)(unsafe.Add(a, uint32(ap-16)))
	aq = ap + Y<<3
	aT = *(*int64)(unsafe.Add(a, uint32(aq)))
	if uint64(aT) < 18446743571198377984 {
		goto d
	}
	n = base.I32_wrap_i64(aT)
	ar = n & -1048576
	bP = *(*int32)(unsafe.Add(a, uint32(ar)))
	if bP != 0 {
		goto d
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bQ)+8))))
	if bR == 0 {
		goto d
	}
	F = n & -1048576
	bS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F|int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(bS)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(F)+32))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	if bT == 1 {
		goto T
	}
U:
	bY = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, bY, n, b0)
	a = m.M
	c = m.StepsLeft
d:
	Q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(aq))) = Q
	if uint64(Q) < 18446743571198377984 {
		goto f
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(Q)&-1048576)))
	if f == 0 {
		goto f
	}
	t = 1
	k = int32(uint32(bO)>>21) + Y
	at = *(*int32)(unsafe.Add(a, uint32(f)+188))
	G = E | t
	if at != G {
		goto g
	}
	o = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(k) < uint32(o) {
		goto V
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	av = b2 + o
	if uint32(av) < uint32(k) {
		goto g
	}
	H = k + t
	I = av
W:
	if uint32(k) < uint32(o) {
		goto X
	}
	J = o
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = J
	if uint32(H) < uint32(I) {
		goto Z
	}
	aw = H
aa:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aw - J
f:
	b8 = *(*int32)(unsafe.Add(a, uint32(b)+68))
	ax = b8 + 24
	b9 = *(*int32)(unsafe.Add(a, uint32(ax)))
	ay = b9 - 1
	*(*int64)(unsafe.Add(a, uint32(ax))) = base.I64_extend_i32_u(ay) | -541165879296
	if ay == 0 {
		goto ab
	}
ac:
	*(*int64)(unsafe.Add(a, uint32(l2))) = -523986010112
	N = 1
l:
	cB = *(*int32)(unsafe.Add(a, uint32(b)+100))
	cC = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(cB))) = cC
	O = N
	goto k
M:
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+uint32(_consts[9])))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+1512))
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = al
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = am
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = bA
	if l1 != 0 {
		goto ad
	}
	ao = 8637704
ae:
	m.StepsLeft = c - 1
	bB = Fn6838(m, l0, an, D, ao, 1)
	a = m.M
	c = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(b)+100))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	if bB != 0 {
		goto S
	}
	goto N
ad:
	ao = l2 + 16
	goto ae
T:
	bU = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)+68))
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW+172)))
	if bV != bX {
		goto d
	}
	goto U
g:
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if b3 != 1 {
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(G&-1048576)))
	if b4 != 0 {
		goto h
	}
	if at != 0 {
		goto af
	}
ag:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = t
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = k
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = G
	b6 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(b6) < uint32(b7) {
		goto h
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
h:
	goto f
V:
	au = k + t
	if uint32(au) < uint32(o) {
		goto g
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	H = au
	I = b1 + o
	goto W
X:
	J = k
	goto Y
Z:
	aw = I
	goto aa
ah:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = c - 1
	b5 = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if b5 == 0 {
		goto ah
	}
	goto ag
ai:
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	cv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	cx = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cy = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	cz = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cA = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(cz))) = cA
	N = 0
	goto l
ab:
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = h
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ca
	K = *(*int32)(unsafe.Add(a, uint32(b)+68))
	cK = *(*int64)(unsafe.Add(a, uint32(K+48)))
	*(*uint32)(unsafe.Add(a, uint32(b)+96)) = uint32(cK)
	az = b + 88
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = az
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = h
	cL = *(*int64)(unsafe.Add(a, uint32(K+40)))
	*(*uint32)(unsafe.Add(a, uint32(b)+36)) = uint32(cL)
	aA = b + 28
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = aA
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = az
	aB = 16
	cM = *(*int64)(unsafe.Add(a, uint32(K+aB)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = h
	*(*uint32)(unsafe.Add(a, uint32(b)+24)) = uint32(cM)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + aB
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = aA
	m.StepsLeft = c - 1
	L = Fn2110(m, l0, b+96, D)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = L
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = aC
	if L == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = A
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 72
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cb
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = base.I64_extend_i32_u(L) | -498216206336
	aD = 80
	aE = b + aD
	aF = b + 24
	cc = m.G0
	d = cc - aD
	m.G0 = d
	aG = *(*int32)(unsafe.Add(a, uint32(b+36)))
	if aG != 0 {
		goto aj
	}
	aJ = 1
	aK = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aK == 0 {
		u = aJ
		goto i
	}
	aL = aK + 16
	aV = *(*int64)(unsafe.Add(a, uint32(aL)))
	if aV&25 != 8 {
		u = aJ
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(aL))) = aV&4294967278 | -541165879280
	m.StepsLeft = c - 1
	ck = Fn1951(m, l0, aF, aE)
	a = m.M
	c = m.StepsLeft
	u = ck
i:
	m.G0 = d + 80
	cl = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cm = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	cn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	co = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	cp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	cq = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(cp))) = cq
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	cs = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(b)+88))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	aM = 0
	if u == aM {
		N = aM
		goto l
	}
	goto ac
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 52
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = cd
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = base.I64_extend_i32_u(aG) | -498216206336
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 44
	aU = -523986010112
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aU
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = aU
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = l0 + 56
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = d + 72
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ce
	cN = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = cN
	aI = d + 16
	m.StepsLeft = c - 1
	cf = Fn5157(m, l0, aI, 8637704, d+24, aI, aH)
	a = m.M
	c = m.StepsLeft
	cg = *(*int32)(unsafe.Add(a, uint32(d)+44))
	ch = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(cg))) = ch
	ci = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	u = cf
	goto i
}
func Fn2224(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, c, h, G, j, ch, i, C, ad, ae, bv, ci, af, k, bw, ag int32
	var d6, cj, d7, ck, l, ah, ai, aj, ak, n, o, cl, cm, d8, d9, bx int32
	var ea, eb, cn, ec, ed, co, ee, ef, al, cp, cq, cr, cs, H, am, an int32
	var ct, ao, cu, ap, aq, eg, eh, cv, cw, I, J, ei, ej, by, cx, ar int32
	var as, at, bz, au, D, p, av, aw, bA, cy, ax, bB, ay, ek, cz, el int32
	var cA, q, az, aA, aB, aC, r, s, cB, cC, em, en, bC, eo, ep, cD int32
	var eq, er, cE, es, et, aD, cF, cG, cH, cI, K, aE, aF, cJ, aG, cK int32
	var aH, aI, eu, ev, cL, cM, L, N, ew, ex, O, cN, cO, cP, cQ, cR int32
	var cS, P, Q, aJ, cT, bD, bE, aK, aL, bF, cU, aM, bG, aN, ey, cV int32
	var ez, cW, t, aO, aP, aQ, aR, u, v, cX, cY, eA, eB, bH, eC, eD int32
	var cZ, eE, eF, c0, eG, eH, aS, c1, c2, c3, c4, R, aT, aU, c5, aV int32
	var c6, aW, aX, eI, eJ, c7, c8, S, T, eK, eL, U, c9, da, bI, bJ int32
	var db, dc, dd, de, bK, bL, bM, bN, bO, aY, aZ, bP, a0, bQ, a1, eM int32
	var df, eN, dg, w, a2, a3, a4, a5, x, y, dh, di, eO, eP, bR, eQ int32
	var eR, dj, eS, eT, dk, eU, eV, a6, dl, dm, dn, do, V, a7, a8, dp int32
	var a9, dq, ba, bb, eW, eX, dr, ds, W, X, eY, eZ, bc, bS, bT, bU int32
	var dt, du, dv, dw, bd, be, bV, bW, bX, bY, bZ, bf, b0, bg, e0, dx int32
	var e1, dy, z, bh, bi, bj, bk, A, B, dz, dA, e2, e3, b1, e4, e5 int32
	var dB, e6, e7, dC, e8, e9, bl, dD, dE, dF, dG, Y, bm, bn, dH, bo int32
	var dI, bp, bq, fa, fb, dJ, dK, Z, aa, fc, fd, br, b2, b3, b4, e int32
	var d, ab, ac, dL, b5, dM, b6, b7, dN, dO, b8, dP, bs, dQ, dR, bt int32
	var b9, ca, dS, bu, cb, dT, cc, dU, dV, E, F, cd, dW, ce, dX, dY int32
	var cf, g, dZ, d0, d1, d2, d3, d4, cg, d5 int32
	var fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq int64
	if l5 == 0 {
		goto a
	}
	f = l0
	c = l1
	h = l2
	G = l4
	j = l5
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(G <= l7)|base.B2i32(j <= l7) == 0 {
		goto C
	}
	if G <= j {
		goto D
	}
	if c == h {
		goto a
	}
	at = 0
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ff = *(*int64)(unsafe.Add(a, uint32(c+at)))
	*(*int64)(unsafe.Add(a, uint32(l6+at))) = ff
	bz = at + 8
	if c+bz != h {
		at = bz
		goto E
	}
	P = c
	Q = l6 + bz
	aJ = h - 8
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if f != P {
		goto G
	}
	bJ = 0
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = bJ - 8
	dc = Q + db
	fi = *(*int64)(unsafe.Add(a, uint32(dc)))
	*(*int64)(unsafe.Add(a, uint32(bJ+aJ))) = fi
	if dc != l6 {
		bJ = db
		goto H
	}
a:
	m.StepsLeft = b
	return
I:
	dd = 0 - C
	if dd < j {
		goto J
	}
	if C == -1 {
		goto K
	}
	du = base.I32_div_s(dd, int32(2))
	dv = f + du<<3
	dw = dv + i
	if c == h {
		goto L
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	be = *(*int32)(unsafe.Add(a, uint32(l3)))
	bV = (h - c) >> 3
	bW = c
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bX = int32(uint32(bV) >> 1)
	bY = bW + bX<<3
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	bf = *(*int32)(unsafe.Add(a, uint32(bY+4)))
	b0 = *(*int32)(unsafe.Add(a, uint32(dw)))
	bg = *(*int32)(unsafe.Add(a, uint32(dv+i+4)))
	if uint32(be) < uint32(bZ) {
		goto m
	}
	e0 = base.B2i32(bf == -1)
	dx = be - bZ
	if base.B2i32(e0 == 0)&base.B2i32(uint32(dx) < uint32(bf)) != 0 {
		goto m
	}
	if uint32(be) < uint32(b0) {
		goto n
	}
	e1 = base.B2i32(bg == -1)
	dy = be - b0
	if base.B2i32(e1 == 0)&base.B2i32(uint32(dy) < uint32(bg)) != 0 {
		goto n
	}
	if bd != 0 {
		goto N
	}
	z = 1
O:
	if bd != 0 {
		goto P
	}
	bh = 1
Q:
	if bg == -1 {
		goto R
	}
	bi = bg
S:
	if bf == -1 {
		goto T
	}
	bj = bf
U:
	if bi < bj {
		goto V
	}
	bk = bj
W:
	if uint32(bk) < 4 {
		goto X
	}
	A = bh
	B = z
	dz = z
	dA = bk
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if e2 != e3 {
		goto Z
	}
	b1 = 1
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(B+b1))))
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(A+b1))))
	if e4 != e5 {
		Y = b1
		goto c
	}
	dB = 2
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(B+dB))))
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(A+dB))))
	if e6 != e7 {
		goto aa
	}
	dC = 3
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(B+dC))))
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(A+dC))))
	if e8 != e9 {
		goto ab
	}
	bl = 4
	dD = A + bl
	dE = B + bl
	dF = dz + bl
	dG = dA - bl
	if 3 < uint32(dG) {
		A = dD
		B = dE
		dz = dF
		dA = dG
		goto Y
	}
	bm = dD
	bn = dE
	dH = dF
ac:
	bo = bk + z
	if bo == bn {
		Z = bm
		aa = bo
		goto h
	}
	dI = bo - dH
	bp = bm
	bq = bn
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(bq))))
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	if fa != fb {
		goto ae
	}
	dJ = 1
	dK = bq + dJ
	if dK != bo {
		bp = bp + dJ
		bq = dK
		goto ad
	}
	Z = bm + dI
	aa = bn + dI
h:
	if Z == bh+bi {
		goto af
	}
	if bj+z == aa {
		goto ag
	}
	fc = int32(*(*int8)(unsafe.Add(a, uint32(aa))))
	fd = int32(*(*int8)(unsafe.Add(a, uint32(Z))))
	br = base.B2i32(fc < fd)
o:
	if br != 0 {
		goto ah
	}
	b2 = bW
ai:
	if br != 0 {
		goto aj
	}
	b3 = bX
ak:
	if b3 != 0 {
		bV = b3
		bW = b2
		goto M
	}
	b4 = b2
al:
	e = b4
	d = dw
	ab = du
	ac = (b4 - c) >> 3
am:
	if c == d {
		g = e
		goto b
	}
	if c == e {
		g = d
		goto b
	}
	dL = d + 8
	if c == dL {
		goto an
	}
	if e == c+8 {
		goto ao
	}
	b8 = c - d
	dP = 3
	bs = b8 >> (uint(dP) % 32)
	dQ = e - c
	dR = dQ >> (uint(dP) % 32)
	if dR == bs {
		goto ap
	}
	cb = dR
	cc = bs
	bu = cb
	dT = cc
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dU = base.I32_rem_s(dT, bu)
	if dU != 0 {
		cb = dU
		cc = bu
		bu = cb
		dT = cc
		goto aq
	}
	dV = d + bu<<3
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = dV - 8
	fp = *(*int64)(unsafe.Add(a, uint32(E)))
	cd = E + b8
	ce = E
	F = cd
	dW = ce
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(dW))) = fq
	dX = 3
	dY = (e - F) >> (uint(dX) % 32)
	if bs < dY {
		goto at
	}
	cf = d + (bs-dY)<<(uint(dX)%32)
au:
	if cf != E {
		cd = cf
		ce = F
		F = cd
		dW = ce
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(F))) = fp
	if E != d {
		dV = E
		goto ar
	}
	g = d + dQ
b:
	dZ = j - ac
	d0 = 0 - (ab + C)
	d1 = ab + ac
	if d1 < j-d1-C {
		goto av
	}
	m.StepsLeft = b - 1
	Fn2224(m, g, e, h, l3, d0, dZ, l6, l7)
	a = m.M
	b = m.StepsLeft
	d2 = d
	d3 = g
	d4 = ab
	cg = ac
	d5 = k
aw:
	if cg != 0 {
		f = d5
		c = d2
		h = d3
		G = d4
		j = cg
		goto B
	}
	goto a
C:
	if G == 0 {
		goto a
	}
	ch = 0
	i = ch
	C = ch - G
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l3)))
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	ci = 4
	af = *(*int32)(unsafe.Add(a, uint32(c+ci)))
	k = f + i
	bw = *(*int32)(unsafe.Add(a, uint32(k)))
	ag = *(*int32)(unsafe.Add(a, uint32(k+ci)))
	if uint32(ad) < uint32(bv) {
		goto p
	}
	d6 = base.B2i32(af == -1)
	cj = ad - bv
	if base.B2i32(d6 == 0)&base.B2i32(uint32(cj) < uint32(af)) != 0 {
		goto p
	}
	if uint32(ad) < uint32(bw) {
		goto q
	}
	d7 = base.B2i32(ag == -1)
	ck = ad - bw
	if base.B2i32(d7 == 0)&base.B2i32(uint32(ck) < uint32(ag)) != 0 {
		goto q
	}
	if ae != 0 {
		goto ay
	}
	l = 1
az:
	if ae != 0 {
		goto aA
	}
	ah = 1
aB:
	if ag == -1 {
		goto aC
	}
	ai = ag
aD:
	if af == -1 {
		goto aE
	}
	aj = af
aF:
	if ai < aj {
		goto aG
	}
	ak = aj
aH:
	if uint32(ak) < 4 {
		goto aI
	}
	n = ah
	o = l
	cl = l
	cm = ak
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if d8 != d9 {
		goto aK
	}
	bx = 1
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(o+bx))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(n+bx))))
	if ea != eb {
		H = bx
		goto d
	}
	cn = 2
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(o+cn))))
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(n+cn))))
	if ec != ed {
		goto aL
	}
	co = 3
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(o+co))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(n+co))))
	if ee != ef {
		goto aM
	}
	al = 4
	cp = n + al
	cq = o + al
	cr = cl + al
	cs = cm - al
	if 3 < uint32(cs) {
		n = cp
		o = cq
		cl = cr
		cm = cs
		goto aJ
	}
	am = cp
	an = cq
	ct = cr
aN:
	ao = ak + l
	if ao == an {
		I = am
		J = ao
		goto i
	}
	cu = ao - ct
	ap = am
	aq = an
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(ap))))
	if eg != eh {
		goto aP
	}
	cv = 1
	cw = aq + cv
	if cw != ao {
		ap = ap + cv
		aq = cw
		goto aO
	}
	I = am + cu
	J = an + cu
i:
	if I == ah+ai {
		goto aQ
	}
	if aj+l == J {
		goto aR
	}
	ei = int32(*(*int8)(unsafe.Add(a, uint32(J))))
	ej = int32(*(*int8)(unsafe.Add(a, uint32(I))))
	by = base.B2i32(ei < ej)
r:
	if by != 0 {
		goto I
	}
	cx = C + 1
	if cx != 0 {
		i = i + 8
		C = cx
		goto ax
	}
	goto a
d:
	I = n + H
	J = o + H
	goto i
q:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
p:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
ay:
	l = ae + bv
	goto az
aA:
	ah = ae + bw
	goto aB
aC:
	ai = ck
	goto aD
aE:
	aj = cj
	goto aF
aG:
	ak = ai
	goto aH
aI:
	am = ah
	an = l
	ct = l
	goto aN
aK:
	H = 0
	goto d
aL:
	H = 2
	goto d
aM:
	H = 3
	goto d
aP:
	I = ap
	J = aq
	goto i
aQ:
	by = 0
	goto r
aR:
	by = 1
	goto r
aS:
	au = f
	D = c
	p = l6
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if D != h {
		goto aU
	}
	cS = l6 - p + as
	if cS == 0 {
		goto a
	}
	base.MemoryCopy(m, au, p, cS)
	m.StepsLeft = b
	return
D:
	if f == c {
		goto a
	}
	ar = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = *(*int64)(unsafe.Add(a, uint32(f+ar)))
	*(*int64)(unsafe.Add(a, uint32(l6+ar))) = fe
	as = ar + 8
	if f+as != c {
		ar = as
		goto aV
	}
	goto aS
aU:
	av = *(*int32)(unsafe.Add(a, uint32(l3)))
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bA = *(*int32)(unsafe.Add(a, uint32(D)))
	cy = 4
	ax = *(*int32)(unsafe.Add(a, uint32(D+cy)))
	bB = *(*int32)(unsafe.Add(a, uint32(p)))
	ay = *(*int32)(unsafe.Add(a, uint32(p+cy)))
	if uint32(av) < uint32(bA) {
		goto s
	}
	ek = base.B2i32(ax == -1)
	cz = av - bA
	if base.B2i32(ek == 0)&base.B2i32(uint32(cz) < uint32(ax)) != 0 {
		goto s
	}
	if uint32(av) < uint32(bB) {
		goto t
	}
	el = base.B2i32(ay == -1)
	cA = av - bB
	if base.B2i32(el == 0)&base.B2i32(uint32(cA) < uint32(ay)) != 0 {
		goto t
	}
	if aw != 0 {
		goto aW
	}
	q = 1
aX:
	if aw != 0 {
		goto aY
	}
	az = 1
aZ:
	if ay == -1 {
		goto a0
	}
	aA = ay
a1:
	if ax == -1 {
		goto a2
	}
	aB = ax
a3:
	if aA < aB {
		goto a4
	}
	aC = aB
a5:
	if uint32(aC) < 4 {
		goto a6
	}
	r = az
	s = q
	cB = q
	cC = aC
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if em != en {
		goto a8
	}
	bC = 1
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(s+bC))))
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(r+bC))))
	if eo != ep {
		K = bC
		goto e
	}
	cD = 2
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(s+cD))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(r+cD))))
	if eq != er {
		goto a9
	}
	cE = 3
	es = int32(*(*uint8)(unsafe.Add(a, uint32(s+cE))))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(r+cE))))
	if es != et {
		goto ba
	}
	aD = 4
	cF = r + aD
	cG = s + aD
	cH = cB + aD
	cI = cC - aD
	if 3 < uint32(cI) {
		r = cF
		s = cG
		cB = cH
		cC = cI
		goto a7
	}
	aE = cF
	aF = cG
	cJ = cH
bb:
	aG = aC + q
	if aG == aF {
		L = aE
		N = aG
		goto j
	}
	cK = aG - cJ
	aH = aE
	aI = aF
bc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if eu != ev {
		goto bd
	}
	cL = 1
	cM = aI + cL
	if cM != aG {
		aH = aH + cL
		aI = cM
		goto bc
	}
	L = aE + cK
	N = aF + cK
j:
	if L == az+aA {
		goto be
	}
	if aB+q == N {
		goto bf
	}
	ew = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	ex = int32(*(*int8)(unsafe.Add(a, uint32(L))))
	O = base.B2i32(ew < ex)
u:
	if O != 0 {
		goto bg
	}
	cN = p
bh:
	fg = *(*int64)(unsafe.Add(a, uint32(cN)))
	*(*int64)(unsafe.Add(a, uint32(au))) = fg
	if O != 0 {
		goto bi
	}
	cO = 0
bj:
	cP = 8
	if O != 0 {
		goto bk
	}
	cQ = cP
bl:
	cR = p + cQ
	if cR != l6+as {
		au = au + cP
		D = D + cO
		p = cR
		goto aT
	}
	goto a
e:
	L = r + K
	N = s + K
	goto j
t:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
s:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aW:
	q = aw + bA
	goto aX
aY:
	az = aw + bB
	goto aZ
a0:
	aA = cA
	goto a1
a2:
	aB = cz
	goto a3
a4:
	aC = aA
	goto a5
a6:
	aE = az
	aF = q
	cJ = q
	goto bb
a8:
	K = 0
	goto e
a9:
	K = 2
	goto e
ba:
	K = 3
	goto e
bd:
	L = aH
	N = aI
	goto j
be:
	O = 0
	goto u
bf:
	O = 1
	goto u
bg:
	cN = D
	goto bh
bi:
	cO = 8
	goto bj
bk:
	cQ = 0
	goto bl
G:
	cT = 8
	bD = P - cT
	bE = Q - cT
	aK = *(*int32)(unsafe.Add(a, uint32(l3)))
	aL = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	cU = 4
	aM = *(*int32)(unsafe.Add(a, uint32(Q-cU)))
	bG = *(*int32)(unsafe.Add(a, uint32(bD)))
	aN = *(*int32)(unsafe.Add(a, uint32(P-cU)))
	if uint32(aK) < uint32(bF) {
		goto v
	}
	ey = base.B2i32(aM == -1)
	cV = aK - bF
	if base.B2i32(ey == 0)&base.B2i32(uint32(cV) < uint32(aM)) != 0 {
		goto v
	}
	if uint32(aK) < uint32(bG) {
		goto w
	}
	ez = base.B2i32(aN == -1)
	cW = aK - bG
	if base.B2i32(ez == 0)&base.B2i32(uint32(cW) < uint32(aN)) != 0 {
		goto w
	}
	if aL != 0 {
		goto bm
	}
	t = 1
bn:
	if aL != 0 {
		goto bo
	}
	aO = 1
bp:
	if aN == -1 {
		goto bq
	}
	aP = aN
br:
	if aM == -1 {
		goto bs
	}
	aQ = aM
bt:
	if aP < aQ {
		goto bu
	}
	aR = aQ
bv:
	if uint32(aR) < 4 {
		goto bw
	}
	u = aO
	v = t
	cX = t
	cY = aR
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if eA != eB {
		goto by
	}
	bH = 1
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(v+bH))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(u+bH))))
	if eC != eD {
		R = bH
		goto f
	}
	cZ = 2
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(v+cZ))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(u+cZ))))
	if eE != eF {
		goto bz
	}
	c0 = 3
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(v+c0))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(u+c0))))
	if eG != eH {
		goto bA
	}
	aS = 4
	c1 = u + aS
	c2 = v + aS
	c3 = cX + aS
	c4 = cY - aS
	if 3 < uint32(c4) {
		u = c1
		v = c2
		cX = c3
		cY = c4
		goto bx
	}
	aT = c1
	aU = c2
	c5 = c3
bB:
	aV = aR + t
	if aV == aU {
		S = aT
		T = aV
		goto k
	}
	c6 = aV - c5
	aW = aT
	aX = aU
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(aX))))
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if eI != eJ {
		goto bD
	}
	c7 = 1
	c8 = aX + c7
	if c8 != aV {
		aW = aW + c7
		aX = c8
		goto bC
	}
	S = aT + c6
	T = aU + c6
k:
	if S == aO+aP {
		goto bE
	}
	if aQ+t == T {
		goto bF
	}
	eK = int32(*(*int8)(unsafe.Add(a, uint32(T))))
	eL = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	U = base.B2i32(eK < eL)
x:
	if U != 0 {
		goto bG
	}
	c9 = bE
bH:
	fh = *(*int64)(unsafe.Add(a, uint32(c9)))
	*(*int64)(unsafe.Add(a, uint32(aJ))) = fh
	if U != 0 {
		goto bI
	}
	da = P
bJ:
	if U != 0 {
		goto bK
	}
	bI = bE
bL:
	if l6 != bI {
		P = da
		Q = bI
		aJ = aJ - 8
		goto F
	}
	goto a
f:
	S = u + R
	T = v + R
	goto k
w:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bm:
	t = aL + bF
	goto bn
bo:
	aO = aL + bG
	goto bp
bq:
	aP = cW
	goto br
bs:
	aQ = cV
	goto bt
bu:
	aR = aP
	goto bv
bw:
	aT = aO
	aU = t
	c5 = t
	goto bB
by:
	R = 0
	goto f
bz:
	R = 2
	goto f
bA:
	R = 3
	goto f
bD:
	S = aW
	T = aX
	goto k
bE:
	U = 0
	goto x
bF:
	U = 1
	goto x
bG:
	c9 = bD
	goto bH
bI:
	da = bD
	goto bJ
bK:
	bI = Q
	goto bL
J:
	de = base.I32_div_s(j, int32(2))
	bK = c + de<<3
	if k != c {
		goto bM
	}
	bU = k
bN:
	e = bK
	d = bU
	ab = (bU - f - i) >> 3
	ac = de
	goto am
bM:
	bL = (c - f - i) >> 3
	bM = k
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(uint32(bL) >> 1)
	bO = bM + bN<<3
	aY = *(*int32)(unsafe.Add(a, uint32(l3)))
	aZ = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bP = *(*int32)(unsafe.Add(a, uint32(bK)))
	a0 = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	bQ = *(*int32)(unsafe.Add(a, uint32(bO)))
	a1 = *(*int32)(unsafe.Add(a, uint32(bO+4)))
	if uint32(aY) < uint32(bP) {
		goto y
	}
	eM = base.B2i32(a0 == -1)
	df = aY - bP
	if base.B2i32(eM == 0)&base.B2i32(uint32(df) < uint32(a0)) != 0 {
		goto y
	}
	if uint32(aY) < uint32(bQ) {
		goto z
	}
	eN = base.B2i32(a1 == -1)
	dg = aY - bQ
	if base.B2i32(eN == 0)&base.B2i32(uint32(dg) < uint32(a1)) != 0 {
		goto z
	}
	if aZ != 0 {
		goto bP
	}
	w = 1
bQ:
	if aZ != 0 {
		goto bR
	}
	a2 = 1
bS:
	if a1 == -1 {
		goto bT
	}
	a3 = a1
bU:
	if a0 == -1 {
		goto bV
	}
	a4 = a0
bW:
	if a3 < a4 {
		goto bX
	}
	a5 = a4
bY:
	if uint32(a5) < 4 {
		goto bZ
	}
	x = a2
	y = w
	dh = w
	di = a5
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if eO != eP {
		goto b1
	}
	bR = 1
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(y+bR))))
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(x+bR))))
	if eQ != eR {
		V = bR
		goto g
	}
	dj = 2
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(y+dj))))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(x+dj))))
	if eS != eT {
		goto b2
	}
	dk = 3
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(y+dk))))
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(x+dk))))
	if eU != eV {
		goto b3
	}
	a6 = 4
	dl = x + a6
	dm = y + a6
	dn = dh + a6
	do = di - a6
	if 3 < uint32(do) {
		x = dl
		y = dm
		dh = dn
		di = do
		goto b0
	}
	a7 = dl
	a8 = dm
	dp = dn
b4:
	a9 = a5 + w
	if a9 == a8 {
		W = a7
		X = a9
		goto l
	}
	dq = a9 - dp
	ba = a7
	bb = a8
b5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if eW != eX {
		goto b6
	}
	dr = 1
	ds = bb + dr
	if ds != a9 {
		ba = ba + dr
		bb = ds
		goto b5
	}
	W = a7 + dq
	X = a8 + dq
l:
	if W == a2+a3 {
		goto b7
	}
	if a4+w == X {
		goto b8
	}
	eY = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	bc = base.B2i32(eY < eZ)
A:
	if bc != 0 {
		goto b9
	}
	bS = bO + 8
ca:
	if bc != 0 {
		goto cb
	}
	bT = bL + (bN ^ -1)
cc:
	if bT != 0 {
		bL = bT
		bM = bS
		goto bO
	}
	bU = bS
	goto bN
g:
	W = x + V
	X = y + V
	goto l
z:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
y:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	w = aZ + bP
	goto bQ
bR:
	a2 = aZ + bQ
	goto bS
bT:
	a3 = dg
	goto bU
bV:
	a4 = df
	goto bW
bX:
	a5 = a3
	goto bY
bZ:
	a7 = a2
	a8 = w
	dp = w
	goto b4
b1:
	V = 0
	goto g
b2:
	V = 2
	goto g
b3:
	V = 3
	goto g
b6:
	W = ba
	X = bb
	goto l
b7:
	bc = 0
	goto A
b8:
	bc = 1
	goto A
b9:
	bS = bM
	goto ca
cb:
	bT = bN
	goto cc
K:
	dt = f + i
	fj = *(*int64)(unsafe.Add(a, uint32(dt)))
	fk = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(dt))) = fk
	*(*int64)(unsafe.Add(a, uint32(c))) = fj
	m.StepsLeft = b
	return
L:
	b4 = c
	goto al
c:
	Z = A + Y
	aa = B + Y
	goto h
n:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
m:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
N:
	z = bd + bZ
	goto O
P:
	bh = bd + b0
	goto Q
R:
	bi = dy
	goto S
T:
	bj = dx
	goto U
V:
	bk = bi
	goto W
X:
	bm = bh
	bn = z
	dH = z
	goto ac
Z:
	Y = 0
	goto c
aa:
	Y = 2
	goto c
ab:
	Y = 3
	goto c
ae:
	Z = bp
	aa = bq
	goto h
af:
	br = 0
	goto o
ag:
	br = 1
	goto o
ah:
	b2 = bY + 8
	goto ai
aj:
	b3 = bV + (bX ^ -1)
	goto ak
an:
	fl = *(*int64)(unsafe.Add(a, uint32(d)))
	b5 = e - c
	if b5 != 0 {
		goto cd
	}
ce:
	dM = b5 + d
	*(*int64)(unsafe.Add(a, uint32(dM))) = fl
	g = dM
	goto b
cd:
	base.MemoryCopy(m, d, dL, b5)
	goto ce
ao:
	b6 = e - 8
	b7 = b6 - d
	dN = e - b7
	fm = *(*int64)(unsafe.Add(a, uint32(b6)))
	dO = 0
	if base.B2i32(b7 == dO)|base.B2i32(b6 == d) == dO {
		goto cf
	}
cg:
	*(*int64)(unsafe.Add(a, uint32(d))) = fm
	g = dN
	goto b
cf:
	base.MemoryCopy(m, dN, d, b7)
	goto cg
ap:
	bt = 0
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = bt + d
	fn = *(*int64)(unsafe.Add(a, uint32(b9)))
	ca = c + bt
	fo = *(*int64)(unsafe.Add(a, uint32(ca)))
	*(*int64)(unsafe.Add(a, uint32(b9))) = fo
	*(*int64)(unsafe.Add(a, uint32(ca))) = fn
	if c == b9+8 {
		goto ci
	}
	dS = 8
	if ca+dS != e {
		bt = bt + dS
		goto ch
	}
	g = c
	goto b
ci:
	g = c
	goto b
at:
	cf = F + b8
	goto au
av:
	m.StepsLeft = b - 1
	Fn2224(m, k, d, g, l3, ab, ac, l6, l7)
	a = m.M
	b = m.StepsLeft
	d2 = e
	d3 = h
	d4 = d0
	cg = dZ
	d5 = g
	goto aw
}
func Fn2296(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bx, c, an, by, ao, bz, l, ap, bA, aq, bB, bC, bD, bE, bF, bG int32
	var h, P, bH, ar, bI, as, at, bJ, bK, au, av, bL, bM, p, k, bN int32
	var aw, bO, bP, bQ, ax, bR, bS, Q, ay, bT, bU, bV, bW, R, bX, bY int32
	var bZ, S, b0, A, az, b1, aA, T, b2, b3, b4, b5, b6, aB, aC, b7 int32
	var aD, b8, B, b9, ca, cb, cc, j, aE, aF, cd, ce, cf, cg, ch, U int32
	var C, s, aG, t, D, ci, V, cj, ck, cl, cm, cn, co, cp, cq, cr int32
	var cs, e, aH, q, aI, ct, cu, aJ, W, X, Y, aK, cv, cw, cx, cy int32
	var cz, cA, cB, aL, cC, E, Z, n, cD, cE, F, u, aM, v, G, cF int32
	var aa, cG, cH, cI, cJ, cK, cL, cM, cN, cO, cP, f, aN, r, aO, cQ int32
	var cR, aP, ab, ac, ad, aQ, cS, cT, cU, cV, cW, aR, w, H, cX, ae int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, g, aS, I, c8, c9, aT int32
	var af, aU, aV, aW, da, db, dc, dd, de, aX, df, dg, dh, di, dj, dk int32
	var dl, dm, dn, do, dp, aY, dq, i, dr, aZ, a0, ds, dt, a1, ag, a2 int32
	var du, a3, dv, dw, dx, dy, o, a4, a5, a6, a7, a8, a9, ba, bb, bc int32
	var x, dz, d, dA, y, dB, dC, dD, bd, dE, dF, J, be, dG, dH, dI int32
	var dJ, bf, bg, ah, dK, bh, dL, z, dM, dN, dO, dP, dQ, dR, ai, dS int32
	var K, dT, dU, dV, dW, L int32
	var N, dX, aj, O, dY, dZ, bi, d0, bj, bk, ak, bl, al, bm, bn, bo int64
	var bp, bq, am, br, d1, d2, bs, bt, d3, bu, bv, bw, d4 int64
	bx = m.G0
	c = bx - 96
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	an = l2 + 16
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = an
	N = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(base.B2i32(N == -506806140923))
	by = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if base.B2i32(by != 1)|base.B2i32(N&-4294967296 != -498216206336) == 0 {
		goto x
	}
	aj = N
y:
	if aj&-4294967296 != -498216206336 {
		goto s
	}
	R = base.I32_wrap_i64(aj)
	bX = *(*int32)(unsafe.Add(a, uint32(R)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)))
	if bZ == 25457472 {
		goto z
	}
	dn = *(*int32)(unsafe.Add(a, uint32(R)))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+4)))
	if do&48 != 0 {
		goto s
	}
	m.StepsLeft = b - 1
	dp = Fn5044(m, l0, 1255, 1256, c+12)
	a = m.M
	b = m.StepsLeft
	L = dp
l:
	m.G0 = c + 96
	m.StepsLeft = b
	return L
x:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = l0 + 12
	ao = base.I32_wrap_i64(N)
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ao
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bz
	l = ao
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	if bA&48 != 0 {
		goto B
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	if bB != 25437567 {
		goto C
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+672))
	bE = *(*int32)(unsafe.Add(a, uint32(ap)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if bD == bF {
		goto D
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+9)))
	if bG != 0 {
		p = 0
		goto b
	}
	h = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if h == 0 {
		p = h
		goto b
	}
	P = h & -1048576
	bH = *(*int32)(unsafe.Add(a, uint32(P)))
	if bH != 0 {
		p = h
		goto b
	}
	ar = P - -64
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar+int32(uint32(h)>>6)&16380-256)))))
	as = int32(uint32(h) >> 3)
	if int32(uint32(bI)>>(uint(as)%32))&1 != 0 {
		p = h
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(P)+32))
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(at)+8))))
	if bJ != 0 {
		goto E
	}
	bK = *(*int32)(unsafe.Add(a, uint32(at)+12))
	if bK == 1 {
		p = h
		goto b
	}
	au = 1
	av = as&131071 + au
	bL = 0
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar+int32(uint32(av)>>3)&32764-256)))))
	if int32(uint32(bM)>>(uint(av)%32))&au == bL {
		p = h
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, h)
	a = m.M
	b = m.StepsLeft
	p = h
b:
	k = p
i:
	if k != 0 {
		goto F
	}
G:
	if k == 0 {
		goto m
	}
	bN = *(*int32)(unsafe.Add(a, uint32(k)))
	aw = *(*int32)(unsafe.Add(a, uint32(bN)))
	bO = *(*int32)(unsafe.Add(a, uint32(aw)))
	if bO != 25457472 {
		goto m
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bQ = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	if bP != bQ {
		Q = 592
		goto t
	}
	ax = 593
	bR = int32(*(*uint8)(unsafe.Add(a, _consts[10])))
	if bR != 1 {
		Q = ax
		goto t
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(k+33))))
	if bS&1 != 0 {
		goto m
	}
	Q = ax
t:
	ay = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, Q, ay, 1)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(bT))) = bU
	L = ay
	goto l
B:
	k = l
	goto i
C:
	k = l
	goto i
D:
	k = l
	goto i
E:
	m.StepsLeft = b - 1
	Fn3537(m, h)
	a = m.M
	b = m.StepsLeft
	k = h
	goto i
F:
	if l != k {
		l = k
		goto A
	}
	goto G
m:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bW = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(bV))) = bW
	dX = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	aj = dX
	goto y
j:
	dT = *(*int32)(unsafe.Add(a, uint32(c)+64))
	dU = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(dT))) = dU
	dV = *(*int32)(unsafe.Add(a, uint32(c)+84))
	dW = *(*int32)(unsafe.Add(a, uint32(c)+88))
	*(*int32)(unsafe.Add(a, uint32(dV))) = dW
	L = K
	goto l
n:
	K = 0
	goto j
u:
	ai = 0
	m.StepsLeft = b - 1
	dS = Fn2299(m, l0, T, ai)
	a = m.M
	b = m.StepsLeft
	if dS == ai {
		K = ai
		goto j
	}
	d4 = int64(*(*uint32)(unsafe.Add(a, uint32(c)+92)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = d4 | -498216206336
	K = 1
	goto j
v:
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a6
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = A
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = br
	a7 = c + 40
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a7
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	if uint32(l1) <= 1 {
		goto H
	}
	a8 = l2 + 24
I:
	d1 = *(*int64)(unsafe.Add(a, uint32(a8)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = d1
	a9 = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + a9
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = a7
	ba = c + 48
	bb = 32
	bc = c + bb
	x = 0
	dz = m.G0
	d = dz - bb
	m.G0 = d
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = x
	y = l0 + a9
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = dA
	d2 = int64(*(*uint32)(unsafe.Add(a, uint32(ba)+4)))
	if d2<<32 == -523986010112 {
		goto J
	}
	m.StepsLeft = b - 1
	bd = Fn6726(m, l0, ba)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bd
	if bd == 0 {
		z = x
		goto k
	}
K:
	dE = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(dE)
	bs = *(*int64)(unsafe.Add(a, uint32(bc)))
	bt = bs & -4294967296
	if bt != -523986010112 {
		goto L
	}
	bf = 0
M:
	m.StepsLeft = b - 1
	bg = Fn2281(m, l0, d+28, bf)
	a = m.M
	b = m.StepsLeft
	if bg == 0 {
		z = x
		goto k
	}
	ah = *(*int32)(unsafe.Add(a, uint32(T)))
	d3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	dK = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d))) = -523986010112
	m.StepsLeft = b - 1
	Fn1121(m, ah, 3, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn5546(m, ah, dK)
	a = m.M
	b = m.StepsLeft
	bh = ah + 32
	bu = -541165879296
	bv = *(*int64)(unsafe.Add(a, uint32(bh)))
	if bv&-4294967296 != bu {
		goto N
	}
	bw = bv & 4294967040
O:
	*(*int64)(unsafe.Add(a, uint32(bh))) = d3 | bw | -541165879296
	dL = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(bg) | -502511173632
	m.StepsLeft = b - 1
	Fn1121(m, dL, 3, d)
	a = m.M
	b = m.StepsLeft
	z = 1
k:
	dM = *(*int32)(unsafe.Add(a, uint32(d)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	m.G0 = d + 32
	dO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dO))) = dP
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	if z == 0 {
		goto n
	}
	goto u
s:
	aY = c + 12
	dq = m.G0
	i = dq - 32
	m.G0 = i
	dr = *(*int32)(unsafe.Add(a, uint32(aY)))
	aZ = dr - 16
	bq = *(*int64)(unsafe.Add(a, uint32(aZ)))
	if bq&-4294967296 == -498216206336 {
		goto P
	}
Q:
	m.StepsLeft = b - 1
	ag = Fn6416(m, l0, 1, aZ, 25355324)
	a = m.M
	b = m.StepsLeft
	if ag == 0 {
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(i)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ag
	m.StepsLeft = b - 1
	Fn1071(m, l0, 12, i+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = i + 32
	L = 0
	goto l
z:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = R
	S = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = S
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 84
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = b0
	A = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = A
	if l1 != 0 {
		goto R
	}
	az = 8637704
S:
	O = *(*int64)(unsafe.Add(a, uint32(az)))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = O
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aA = c - -64
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aA
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = b1
	T = c + 92
	if O&-4294967296 != -498216206336 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = S
	*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(O)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = c + 84
	m.StepsLeft = b - 1
	b2 = Fn1120(m, l0, c+48, c+60)
	a = m.M
	b = m.StepsLeft
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(b3))) = b4
	if b2 == 0 {
		goto n
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if b5 != 5 {
		goto U
	}
	if uint32(l1) < 2 {
		goto w
	}
	dZ = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	if dZ<<32 == -523986010112 {
		goto w
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 567, aB, 1)
	a = m.M
	b = m.StepsLeft
	K = aB
	goto j
R:
	az = an
	goto S
T:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 18
	a6 = aA
	br = O
	goto v
U:
	b6 = *(*int32)(unsafe.Add(a, uint32(A)))
	dY = *(*int64)(unsafe.Add(a, uint32(c)+72))
	a6 = b6
	br = dY
	goto v
w:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = S
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = b7
	aD = 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + aD
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + aD
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b8
	B = c + 48
	b9 = *(*int32)(unsafe.Add(a, uint32(aC)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	if cb == 25457472 {
		goto V
	}
	m.StepsLeft = b - 1
	cC = Fn5067(m, l0, B)
	a = m.M
	b = m.StepsLeft
	E = cC
W:
	if E != 0 {
		goto X
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dk = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(dj))) = dk
	dl = *(*int32)(unsafe.Add(a, uint32(c)+40))
	dm = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(dl))) = dm
	goto n
V:
	cc = m.G0
	j = cc - 32
	m.G0 = j
	aE = *(*int32)(unsafe.Add(a, uint32(B)))
	bi = *(*int64)(unsafe.Add(a, uint32(aE+40)))
	if bi&-4294967296 != -523986010112 {
		goto Y
	}
	aF = 24
	d0 = *(*int64)(unsafe.Add(a, uint32(aE+aF)))
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = j + 12
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = l0 + aF
	*(*uint32)(unsafe.Add(a, uint32(j)+20)) = uint32(d0)
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = cd
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cf = *(*int32)(unsafe.Add(a, uint32(ce)+1856))
	cg = *(*int32)(unsafe.Add(a, uint32(B)))
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg+32))))
	m.StepsLeft = b - 1
	U = Fn5545(m, cf, l0, j+20, ch)
	a = m.M
	b = m.StepsLeft
	if U != 0 {
		goto Z
	}
aa:
	cA = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cB = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	aL = U
ab:
	m.G0 = j + 32
	E = aL
	goto W
Y:
	aL = base.I32_wrap_i64(bi)
	goto ab
Z:
	C = *(*int32)(unsafe.Add(a, uint32(B)))
	bj = -502511173632
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = base.I64_extend_i32_u(U) | bj
	s = 3
	aG = C + 40
	bk = *(*int64)(unsafe.Add(a, uint32(aG)))
	if uint64(bk) < uint64(bj) {
		goto e
	}
	t = base.I32_wrap_i64(bk)
	D = t & -1048576
	ci = *(*int32)(unsafe.Add(a, uint32(D)))
	if ci != 0 {
		goto e
	}
	V = *(*int32)(unsafe.Add(a, uint32(D)+32))
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	if cj == 0 {
		goto e
	}
	ck = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D+int32(uint32(t)>>6)&16380-192)))))
	if int32(uint32(ck)>>(uint(int32(uint32(t)>>3))%32))&1 != 0 {
		goto e
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if cl == 1 {
		goto ac
	}
ad:
	cq = *(*int32)(unsafe.Add(a, uint32(V)+4))
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(t&-4096)+4)))
	cs = *(*int32)(unsafe.Add(a, uint32(cr<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, cq, t, cs)
	a = m.M
	b = m.StepsLeft
e:
	ak = *(*int64)(unsafe.Add(a, uint32(j+24)))
	*(*int64)(unsafe.Add(a, uint32(aG))) = ak
	if uint64(ak) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ak)&-1048576)))
	if e == 0 {
		goto c
	}
	aH = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aH != C {
		goto p
	}
	q = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(s) < uint32(q) {
		goto ae
	}
	cu = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aJ = cu + q
	if uint32(aJ) < uint32(s) {
		goto p
	}
	W = 4
	X = aJ
af:
	if uint32(s) < uint32(q) {
		goto ag
	}
	Y = q
ah:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = Y
	if uint32(W) < uint32(X) {
		goto ai
	}
	aK = W
aj:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aK - Y
ak:
	goto aa
ac:
	cm = *(*int32)(unsafe.Add(a, uint32(D)+4))
	cn = *(*int32)(unsafe.Add(a, uint32(cm)+68))
	co = m.G1
	cp = *(*int32)(unsafe.Add(a, uint32(co+172)))
	if cn != cp {
		goto e
	}
	goto ad
al:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto ak
p:
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if cv != 1 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(C&-1048576)))
	if cw != 0 {
		goto c
	}
	if aH != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = s
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = C
	cy = *(*int32)(unsafe.Add(a, uint32(e)+172))
	cz = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(cy) < uint32(cz) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto c
ae:
	aI = 4
	if uint32(aI) < uint32(q) {
		goto p
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)+196))
	W = aI
	X = ct + q
	goto af
ag:
	Y = s
	goto ah
ai:
	aK = X
	goto aj
am:
	m.StepsLeft = b - 1
	cx = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if cx == 0 {
		goto al
	}
	goto an
X:
	Z = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = Z
	n = *(*int32)(unsafe.Add(a, uint32(c)+92))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(E)+28)))
	cE = m.G0
	F = cE - 16
	m.G0 = F
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = -523986010112
	u = 3
	aM = n + 40
	bl = *(*int64)(unsafe.Add(a, uint32(aM)))
	if uint64(bl) < 18446743571198377984 {
		goto f
	}
	v = base.I32_wrap_i64(bl)
	G = v & -1048576
	cF = *(*int32)(unsafe.Add(a, uint32(G)))
	if cF != 0 {
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, uint32(G)+32))
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)+8))))
	if cG == 0 {
		goto f
	}
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(v)>>6)&16380-192)))))
	if int32(uint32(cH)>>(uint(int32(uint32(v)>>3))%32))&1 != 0 {
		goto f
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if cI == 1 {
		goto ao
	}
ap:
	cN = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(v&-4096)+4)))
	cP = *(*int32)(unsafe.Add(a, uint32(cO<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, cN, v, cP)
	a = m.M
	b = m.StepsLeft
f:
	al = *(*int64)(unsafe.Add(a, uint32(F+8)))
	*(*int64)(unsafe.Add(a, uint32(aM))) = al
	if uint64(al) < 18446743571198377984 {
		goto d
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(al)&-1048576)))
	if f == 0 {
		goto d
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aN != n {
		goto q
	}
	r = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(u) < uint32(r) {
		goto aq
	}
	cR = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aP = cR + r
	if uint32(aP) < uint32(u) {
		goto q
	}
	ab = 4
	ac = aP
ar:
	if uint32(u) < uint32(r) {
		goto as
	}
	ad = r
at:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ad
	if uint32(ab) < uint32(ac) {
		goto au
	}
	aQ = ab
av:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aQ - ad
aw:
	aR = n + 24
	bm = *(*int64)(unsafe.Add(a, uint32(aR)))
	if uint64(bm) < 18446743571198377984 {
		goto g
	}
	w = base.I32_wrap_i64(bm)
	H = w & -1048576
	cX = *(*int32)(unsafe.Add(a, uint32(H)))
	if cX != 0 {
		goto g
	}
	ae = *(*int32)(unsafe.Add(a, uint32(H)+32))
	cY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	if cY == 0 {
		goto g
	}
	cZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(cZ)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto g
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if c0 == 1 {
		goto ax
	}
ay:
	c5 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	c7 = *(*int32)(unsafe.Add(a, uint32(c6<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, c5, w, c7)
	a = m.M
	b = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(aR))) = base.I64_extend_i32_u(Z) | -489626271744
	g = *(*int32)(unsafe.Add(a, uint32(Z&-1048576)))
	if g == 0 {
		goto h
	}
	aS = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if aS != n {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if 2 <= uint32(I) {
		goto az
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aT = c9 + I
	if aT == 0 {
		goto r
	}
	af = aT
aA:
	aU = base.B2i32(I != 0)
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = aU
	aV = 2
	if uint32(af) <= uint32(aV) {
		goto aB
	}
	aW = af
aC:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = aW - aU
aD:
	aX = n + 32
	bn = -541165879296
	bo = *(*int64)(unsafe.Add(a, uint32(aX)))
	if bo&-4294967296 != bn {
		goto aE
	}
	bp = bo & 4294967040
aF:
	*(*int64)(unsafe.Add(a, uint32(aX))) = base.I64_extend_i32_u(cD)&255 | bp | -541165879296
	m.G0 = F + 16
	df = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	dh = *(*int32)(unsafe.Add(a, uint32(c)+40))
	di = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(dh))) = di
	goto u
ao:
	cJ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+68))
	cL = m.G1
	cM = *(*int32)(unsafe.Add(a, uint32(cL+172)))
	if cK != cM {
		goto f
	}
	goto ap
aG:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aw
q:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if cS != 1 {
		goto d
	}
	cT = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if cT != 0 {
		goto d
	}
	if aN != 0 {
		goto aH
	}
aI:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = u
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = n
	cV = *(*int32)(unsafe.Add(a, uint32(f)+172))
	cW = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(cV) < uint32(cW) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto d
aq:
	aO = 4
	if uint32(aO) < uint32(r) {
		goto q
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ab = aO
	ac = cQ + r
	goto ar
as:
	ad = u
	goto at
au:
	aQ = ac
	goto av
aH:
	m.StepsLeft = b - 1
	cU = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if cU == 0 {
		goto aG
	}
	goto aI
ax:
	c1 = *(*int32)(unsafe.Add(a, uint32(H)+4))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)+68))
	c3 = m.G1
	c4 = *(*int32)(unsafe.Add(a, uint32(c3+172)))
	if c2 != c4 {
		goto g
	}
	goto ay
aJ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	goto aD
r:
	da = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if da != 1 {
		goto h
	}
	db = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if db != 0 {
		goto h
	}
	if aS != 0 {
		goto aK
	}
aL:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = n
	dd = *(*int32)(unsafe.Add(a, uint32(g)+172))
	de = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(dd) < uint32(de) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	goto h
az:
	if I != 2 {
		goto r
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	af = c8 + 2
	goto aA
aB:
	aW = aV
	goto aC
aK:
	m.StepsLeft = b - 1
	dc = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if dc == 0 {
		goto aJ
	}
	goto aL
aE:
	bp = bn
	goto aF
aM:
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = 0
	m.StepsLeft = b - 1
	a2 = Fn5683(m, l0, a0, i+28)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto aN
	}
aO:
	a4 = *(*int32)(unsafe.Add(a, uint32(i)+28))
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = a5
	if a4 == a5 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	goto o
P:
	a0 = base.I32_wrap_i64(bq)
	ds = *(*int32)(unsafe.Add(a, uint32(a0)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	a1 = *(*int32)(unsafe.Add(a, uint32(dt)))
	if base.B2i32(a1 == 25515568)|base.B2i32(a1 == 25515592) != 0 {
		goto aM
	}
	goto Q
aN:
	du = *(*int32)(unsafe.Add(a, uint32(aY)))
	am = *(*int64)(unsafe.Add(a, uint32(du-8)))
	if 18446743528248705024 <= uint64(am) {
		goto aP
	}
	a3 = 0
aQ:
	switch a3 {
	case 0, 2:
		o = 8463970
		goto a
	default:
	case 4:
		goto aR
	case 6:
		goto aS
	case 8:
		goto aT
	case 10:
		goto aU
	case 12:
		goto aV
	case 13:
		goto aW
	case 14:
		goto aX
	case 15:
		goto aY
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = o
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8522104
	*(*int32)(unsafe.Add(a, uint32(i))) = a2
	m.StepsLeft = b - 1
	Fn1071(m, l0, 46, i)
	a = m.M
	b = m.StepsLeft
	goto aO
aT:
	o = 8477382
	goto a
aU:
	o = 8534366
	goto a
aV:
	dv = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(am))))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)))
	o = dy
	goto a
aW:
	o = 8411591
	goto a
aY:
	o = 8479425
	goto a
aX:
	o = 8493787
	goto a
aR:
	o = 8480040
	goto a
aS:
	o = 8529440
	goto a
aP:
	a3 = base.I32_wrap_i64(int64(uint64(am)>>32)) & 15
	goto aQ
H:
	a8 = 8637704
	goto I
J:
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+uint32(_consts[9])))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+448))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = dD
	goto K
aZ:
	*(*int32)(unsafe.Add(a, uint32(y))) = be
	z = x
	goto k
L:
	if bt == -489626271744 {
		goto a0
	}
	m.StepsLeft = b - 1
	dF = Fn5996(m, l0, bc)
	a = m.M
	b = m.StepsLeft
	J = dF
a1:
	*(*int32)(unsafe.Add(a, uint32(d))) = y
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	be = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = be
	if J == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	dG = Fn5556(m, l0, J, d+19)
	a = m.M
	b = m.StepsLeft
	dH = *(*int32)(unsafe.Add(a, uint32(d)))
	dI = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(dH))) = dI
	if dG == 0 {
		z = x
		goto k
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	bf = dJ
	goto M
a0:
	J = base.I32_wrap_i64(bs)
	goto a1
N:
	bw = bu
	goto O
}
func Fn2466(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cW, o, C, cX, K, aQ, D, k, cY, cZ, c0, c1, aR, aS, c2, aT int32
	var aU, V, l, c3, c4, W, c5, c6, c7, aV, aW, c8, X, c9, da, db int32
	var aX, L, dc, aY, Y, aZ, Z, a0, aa, a1, dd, a2, a3, a4, a5, d int32
	var de, p, df, dg, dh, di, dj, dk, dl, a6, dm, dn, do, dp, dq, ab int32
	var dr, ds, u, E, e, dt, du, dv, dw, a7, a8, dx, a9, ba, ac, n int32
	var dy, dz, ad, dA, dB, dC, bb, bc, dD, ae, dE, dF, dG, bd, N, dH int32
	var be, af, bf, ag, bg, ah, bh, dI, bi, bj, bk, bl, f, dJ, q, dK int32
	var dL, dM, dN, dO, dP, dQ, bm, dR, dS, dT, dU, dV, ai, dW, dX, O int32
	var dY, bn, bo, dZ, d0, d1, d2, d3, d4, aj, P, r, d5, d6, d7, d8 int32
	var bp, bq, d9, br, bs, ak, c, bt, bu, g, h, bv, s, al, bw, bx int32
	var by, bz, bA, bB, bC, bD, am, an, bE, bF, bG, ea, bH, bI, F, v int32
	var bJ, bK, bL, bM, ao, bN, ap, bO, aq, bP, bQ, bR, ar, bS, bT, bU int32
	var as, bV, at, au, bW, eb, bX, av, ec, aw, bY, w, ax, bZ, G, ed int32
	var ee, i, ef, H, b0, ay, b1, Q, b2, b3, b4, b5, az, b6, b7, b8 int32
	var eg, b9, ca, cb, cc, cd, aA, aB, aC, ce, eh, cf, cg, ch, aD, aE int32
	var ci, ei, ej, cj, ck, ek, el, R, em, x, y, cl, en, cm, S, cn int32
	var eo, aF, co, ep, cp, cq, cr, eq, aG, cs, er, ct, cu, es, et, eu int32
	var ev, ew, ex, z, A, cv, aH, ey, ez, eA, eB, eC, eD, eE, eF, eG int32
	var cw, aI, cx, I, eH, eI, j, eJ, J, cy, aJ, cz, T, cA, cB, cC int32
	var cD, aK, cE, cF, cG, eK, cH, cI, cJ, cK, cL, aL, aM, aN, cM, eL int32
	var cN, cO, cP, aO, aP, cQ, eM, eN, cR, cS, eO, eP, U, eQ, cT, eR int32
	var eS, B int32
	var cU, cV, t, eT int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cY, cZ, c0, dc, dm, dr, dt, du, dv, dH, dR, dW, d5, d6, d7, em
	_, _ = eQ, eS
	cW = m.G0
	o = cW - 16
	m.G0 = o
	C = 2
	if 1073741824 < uint32(l1) {
		B = C
		goto d
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto t
	}
	cV = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(cV)>>32)) != 0 {
		B = C
		goto d
	}
	u = base.I32_wrap_i64(cV)
	m.StepsLeft = b - 1
	E = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	if E != 0 {
		goto u
	}
	O = 0
	dY = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(dY+172)))
	bo = *(*int32)(unsafe.Add(a, uint32(e)))
	dZ = *(*int32)(unsafe.Add(a, uint32(bo)+68))
	if bn != dZ {
		aj = O
		goto f
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bn)+112))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+968))
	if d1 != 0 {
		aj = O
		goto f
	}
	m.StepsLeft = b - 1
	Fn3511(m, bo+832)
	a = m.M
	b = m.StepsLeft
	switch O {
	case 0:
		goto v
	case 1:
		goto w
	case 2:
		goto x
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = o + 16
	m.StepsLeft = b
	return B
b:
	if l1 == 0 {
		goto k
	}
	bt = l1 & 7
	bu = c + l1<<2
	if uint32(l1) < 8 {
		goto y
	}
	g = bu
	h = c
	bv = l1 & 2147483640
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = s
	t = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = t
	*(*int32)(unsafe.Add(a, uint32(h+4))) = s
	al = 8
	*(*int64)(unsafe.Add(a, uint32(g+al))) = t
	*(*int32)(unsafe.Add(a, uint32(h+al))) = s
	bw = 16
	*(*int64)(unsafe.Add(a, uint32(g+bw))) = t
	*(*int32)(unsafe.Add(a, uint32(h+12))) = s
	bx = 24
	*(*int64)(unsafe.Add(a, uint32(g+bx))) = t
	*(*int32)(unsafe.Add(a, uint32(h+bw))) = s
	by = 32
	*(*int64)(unsafe.Add(a, uint32(g+by))) = t
	*(*int32)(unsafe.Add(a, uint32(h+20))) = s
	*(*int64)(unsafe.Add(a, uint32(g+40))) = t
	*(*int32)(unsafe.Add(a, uint32(h+bx))) = s
	*(*int64)(unsafe.Add(a, uint32(g+48))) = t
	*(*int32)(unsafe.Add(a, uint32(h+28))) = s
	*(*int64)(unsafe.Add(a, uint32(g+56))) = t
	bz = h + by
	bA = g - -64
	bB = bv - al
	if bB != 0 {
		g = bA
		h = bz
		bv = bB
		goto z
	}
	if bt == 0 {
		goto k
	}
	bC = bA
	bD = bz
A:
	am = bC
	an = bD
	bE = bt
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(an))) = 0
	*(*int64)(unsafe.Add(a, uint32(am))) = 0
	bF = bE - 1
	if bF != 0 {
		am = am + 8
		an = an + 4
		bE = bF
		goto B
	}
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c
	if uint32(l1) < 2 {
		goto C
	}
	bG = base.I32_clz(l1 - 1)
D:
	eT = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(bG) | eT&-256 + 256
	if K != 0 {
		goto E
	}
F:
	B = 1
	goto d
t:
	cU = base.I64_extend_i32_u(l1) * 12
	if base.I32_wrap_i64(int64(uint64(cU)>>32)) != 0 {
		B = C
		goto d
	}
	aQ = base.I32_wrap_i64(cU)
	m.StepsLeft = b - 1
	D = Fn1061(m, aQ)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		B = C
		goto d
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)))
	cY = 48
	cZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	c0 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(k)+48)), base.Ui32(aQ)))
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	aR = *(*int32)(unsafe.Add(a, uint32(k)+60))
	if uint32(c1) < uint32(aR) {
		c = D
		goto b
	}
	aS = *(*int32)(unsafe.Add(a, uint32(k)))
	c2 = *(*int32)(unsafe.Add(a, uint32(aS)+968))
	if c2 != 0 {
		c = D
		goto b
	}
	aT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k)+48))))
	aU = *(*int32)(unsafe.Add(a, uint32(k)+68))
	if aU == -1 {
		goto G
	}
	V = aU
H:
	if uint32(aT) < uint32(V) {
		c = D
		goto b
	}
	l = aS + 832
	c3 = 5
	c4 = m.G1
	W = *(*int32)(unsafe.Add(a, uint32(c4+172)))
	c5 = *(*int32)(unsafe.Add(a, uint32(W)+112))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5)+968))
	if c6 != 0 {
		goto g
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	aV = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+2349)) = uint16(aV)
	aW = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+2348)) = uint8(aW)
	*(*uint8)(unsafe.Add(a, uint32(l)+2351)) = uint8(aV)
	*(*int64)(unsafe.Add(a, uint32(l)+2340)) = base.I64_extend_i32_u(aT) | base.I64_extend_i32_u(V)<<32
	if c7 == aW {
		goto I
	}
	do = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+2316)) = uint8(do)
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if dp != 99 {
		goto g
	}
J:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(l)+3196)), uint32(c3))
	dq = *(*int32)(unsafe.Add(a, uint32(l)))
	ab = *(*int32)(unsafe.Add(a, uint32(dq)+68))
	dr = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ab)+1260)), base.Ui32(int32(2))))
	ds = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ab)+1276)), uint32(ds))
	m.StepsLeft = b - 1
	Fn7353(m, ab)
	a = m.M
	b = m.StepsLeft
g:
	c = D
	goto b
G:
	V = aR
	goto H
I:
	c8 = *(*int32)(unsafe.Add(a, uint32(l)))
	X = *(*int32)(unsafe.Add(a, uint32(c8)+68))
	if X != W {
		goto l
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(W)+112))
	da = *(*int32)(unsafe.Add(a, uint32(c9)+968))
	if da&-2 == 2 {
		goto l
	}
	db = *(*int32)(unsafe.Add(a, uint32(X)+112))
	aX = 1
	*(*uint8)(unsafe.Add(a, uint32(db)+3668)) = uint8(aX)
	L = *(*int32)(unsafe.Add(a, uint32(X)+112))
	dc = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(L)+4020)), base.Ui32(aX)))
	aY = *(*int32)(unsafe.Add(a, uint32(L)+944))
	if aY == 0 {
		goto m
	}
	Y = *(*int32)(unsafe.Add(a, uint32(L)+940))
	aZ = aY << 2
	Z = aZ - 4
	a0 = 28
	if Z&a0 != a0 {
		goto K
	}
	a5 = Y
L:
	if uint32(Z) < 28 {
		goto m
	}
	d = a5
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(d)))
	p = 1
	*(*uint8)(unsafe.Add(a, uint32(de)+2316)) = uint8(p)
	df = *(*int32)(unsafe.Add(a, uint32(d+4)))
	*(*uint8)(unsafe.Add(a, uint32(df)+2316)) = uint8(p)
	dg = *(*int32)(unsafe.Add(a, uint32(d+8)))
	*(*uint8)(unsafe.Add(a, uint32(dg)+2316)) = uint8(p)
	dh = *(*int32)(unsafe.Add(a, uint32(d+12)))
	*(*uint8)(unsafe.Add(a, uint32(dh)+2316)) = uint8(p)
	di = *(*int32)(unsafe.Add(a, uint32(d+16)))
	*(*uint8)(unsafe.Add(a, uint32(di)+2316)) = uint8(p)
	dj = *(*int32)(unsafe.Add(a, uint32(d+20)))
	*(*uint8)(unsafe.Add(a, uint32(dj)+2316)) = uint8(p)
	dk = *(*int32)(unsafe.Add(a, uint32(d+24)))
	*(*uint8)(unsafe.Add(a, uint32(dk)+2316)) = uint8(p)
	dl = *(*int32)(unsafe.Add(a, uint32(d+28)))
	*(*uint8)(unsafe.Add(a, uint32(dl)+2316)) = uint8(p)
	a6 = d + 32
	if a6 != Y+aZ {
		d = a6
		goto M
	}
m:
	dm = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(L)+4020)), base.Ui32(int32(1))))
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l)+3196))))
	if dn == 99 {
		goto J
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
K:
	aa = Y
	a1 = 0 - (int32(uint32(Z)>>2)+1)&7
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(aa)))
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(dd)+2316)) = uint8(a2)
	a3 = aa + 4
	a4 = a1 + a2
	if a4 != 0 {
		aa = a3
		a1 = a4
		goto N
	}
	a5 = a3
	goto L
u:
	dt = 48
	du = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	dv = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e)+48)), base.Ui32(u)))
	dw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	a7 = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if uint32(dw) < uint32(a7) {
		c = E
		goto b
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(e)))
	dx = *(*int32)(unsafe.Add(a, uint32(a8)+968))
	if dx != 0 {
		c = E
		goto b
	}
	a9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	ba = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if ba == -1 {
		goto O
	}
	ac = ba
P:
	if uint32(a9) < uint32(ac) {
		c = E
		goto b
	}
	n = a8 + 832
	dy = 5
	dz = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(dz+172)))
	dA = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)+968))
	if dB != 0 {
		goto h
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	bb = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+2349)) = uint16(bb)
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2348)) = uint8(bc)
	*(*uint8)(unsafe.Add(a, uint32(n)+2351)) = uint8(bb)
	*(*int64)(unsafe.Add(a, uint32(n)+2340)) = base.I64_extend_i32_u(a9) | base.I64_extend_i32_u(ac)<<32
	if dC == bc {
		goto Q
	}
	dT = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2316)) = uint8(dT)
	dU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if dU != 99 {
		goto h
	}
R:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(n)+3196)), uint32(dy))
	dV = *(*int32)(unsafe.Add(a, uint32(n)))
	ai = *(*int32)(unsafe.Add(a, uint32(dV)+68))
	dW = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ai)+1260)), base.Ui32(int32(2))))
	dX = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ai)+1276)), uint32(dX))
	m.StepsLeft = b - 1
	Fn7353(m, ai)
	a = m.M
	b = m.StepsLeft
h:
	c = E
	goto b
O:
	ac = a7
	goto P
Q:
	dD = *(*int32)(unsafe.Add(a, uint32(n)))
	ae = *(*int32)(unsafe.Add(a, uint32(dD)+68))
	if ae != ad {
		goto n
	}
	dE = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	dF = *(*int32)(unsafe.Add(a, uint32(dE)+968))
	if dF&-2 == 2 {
		goto n
	}
	dG = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	bd = 1
	*(*uint8)(unsafe.Add(a, uint32(dG)+3668)) = uint8(bd)
	N = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	dH = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(N)+4020)), base.Ui32(bd)))
	be = *(*int32)(unsafe.Add(a, uint32(N)+944))
	if be == 0 {
		goto o
	}
	af = *(*int32)(unsafe.Add(a, uint32(N)+940))
	bf = be << 2
	ag = bf - 4
	bg = 28
	if ag&bg != bg {
		goto S
	}
	bl = af
T:
	if uint32(ag) < 28 {
		goto o
	}
	f = bl
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(f)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(dJ)+2316)) = uint8(q)
	dK = *(*int32)(unsafe.Add(a, uint32(f+4)))
	*(*uint8)(unsafe.Add(a, uint32(dK)+2316)) = uint8(q)
	dL = *(*int32)(unsafe.Add(a, uint32(f+8)))
	*(*uint8)(unsafe.Add(a, uint32(dL)+2316)) = uint8(q)
	dM = *(*int32)(unsafe.Add(a, uint32(f+12)))
	*(*uint8)(unsafe.Add(a, uint32(dM)+2316)) = uint8(q)
	dN = *(*int32)(unsafe.Add(a, uint32(f+16)))
	*(*uint8)(unsafe.Add(a, uint32(dN)+2316)) = uint8(q)
	dO = *(*int32)(unsafe.Add(a, uint32(f+20)))
	*(*uint8)(unsafe.Add(a, uint32(dO)+2316)) = uint8(q)
	dP = *(*int32)(unsafe.Add(a, uint32(f+24)))
	*(*uint8)(unsafe.Add(a, uint32(dP)+2316)) = uint8(q)
	dQ = *(*int32)(unsafe.Add(a, uint32(f+28)))
	*(*uint8)(unsafe.Add(a, uint32(dQ)+2316)) = uint8(q)
	bm = f + 32
	if bm != af+bf {
		f = bm
		goto U
	}
o:
	dR = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(N)+4020)), base.Ui32(int32(1))))
	dS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+3196))))
	if dS == 99 {
		goto R
	}
	goto h
n:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
S:
	ah = af
	bh = 0 - (int32(uint32(ag)>>2)+1)&7
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dI = *(*int32)(unsafe.Add(a, uint32(ah)))
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(dI)+2316)) = uint8(bi)
	bj = ah + 4
	bk = bh + bi
	if bk != 0 {
		ah = bj
		bh = bk
		goto V
	}
	bl = bj
	goto T
i:
	if P == 0 {
		B = C
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(l0)))
	d5 = 48
	d6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+48))))
	d7 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(r)+48)), base.Ui32(u)))
	d8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+48))))
	bp = *(*int32)(unsafe.Add(a, uint32(r)+60))
	if uint32(d8) < uint32(bp) {
		goto j
	}
	bq = *(*int32)(unsafe.Add(a, uint32(r)))
	d9 = *(*int32)(unsafe.Add(a, uint32(bq)+968))
	if d9 != 0 {
		goto j
	}
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)+48))))
	bs = *(*int32)(unsafe.Add(a, uint32(r)+68))
	if bs == -1 {
		goto W
	}
	ak = bs
X:
	if uint32(br) < uint32(ak) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3485(m, bq+832, r, 5, br, ak)
	a = m.M
	b = m.StepsLeft
j:
	c = P
	goto b
f:
	P = aj
	goto i
v:
	m.StepsLeft = b - 1
	d4 = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	aj = d4
	goto f
x:
	m.StepsLeft = b - 1
	d3 = Fn1064(m, O, u)
	a = m.M
	b = m.StepsLeft
	P = d3
	goto i
w:
	m.StepsLeft = b - 1
	d2 = Fn1063(m, u, 1)
	a = m.M
	b = m.StepsLeft
	P = d2
	goto i
W:
	ak = bp
	goto X
y:
	bC = bu
	bD = c
	goto A
C:
	bG = 32
	goto D
E:
	ea = m.G1
	bH = 32 - cX
	bI = int32(1) << (uint(bH) % 32)
	F = K
	v = K + bI<<2
	bJ = 0
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(bK) < 2 {
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bM = 32 - bL
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bN = bK & -2
	ap = int32(uint32(bN) >> (uint(bL) % 32))
	bO = 2
	aq = ao + ap<<(uint(bO)%32)
	bP = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(bP) < uint32(bO) {
		goto Z
	}
	bR = -1
	ar = 1
	bS = aq
	bT = ap
	bU = bP
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = 1
	*(*int32)(unsafe.Add(a, uint32(bS))) = bU | as
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = (ar + bT) & int32(int64(bR<<(uint(bM)%32))^int64(bR))
	au = bV + at<<2
	bW = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(as) < uint32(bW) {
		ar = ar + as
		bS = au
		bT = at
		bU = bW
		goto aa
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bX = au
	av = bV + int32(1)<<(uint(32-eb)%32)<<2 + at<<3
ab:
	*(*int32)(unsafe.Add(a, uint32(bX))) = bN
	ec = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(av))) = ec
	aw = *(*int32)(unsafe.Add(a, uint32(v)+4))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = 0
	bY = 4
	w = v + bY
	ax = av + bY
	if aw != 0 {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(ax))) = 0
p:
	ex = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(ex) < 2 {
		goto a
	}
	z = *(*int32)(unsafe.Add(a, uint32(w)))
	if z == 0 {
		goto a
	}
	A = z & -1048576
	cv = *(*int32)(unsafe.Add(a, uint32(A)))
	if cv == 0 {
		goto ad
	}
	I = cv
ae:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = w
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(I)+273)))
	if eH != 1 {
		goto a
	}
	eI = *(*int32)(unsafe.Add(a, uint32(I)+156))
	if w == eI {
		goto af
	}
	j = I + 128
	eJ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if eJ == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(j)+8))
	cy = -2
	aJ = *(*int32)(unsafe.Add(a, uint32(o+12)))
	cz = aJ * -480352335
	if uint32(cz) <= 1 {
		goto ag
	}
	T = cz & cy
ah:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	cB = int32(uint32(T) >> (uint(cA) % 32))
	cC = cB << 2
	cD = J + cC
	aK = *(*int32)(unsafe.Add(a, uint32(cD)))
	if aK == 0 {
		goto a
	}
	cE = 32 - cA
	if J != 0 {
		goto ai
	}
	cF = 0
aj:
	cG = J + cF<<2
	if T == aK&-2 {
		goto ak
	}
al:
	cH = -1
	cI = int32(int64(cH<<(uint(cE)%32)) ^ int64(cH))
	cJ = cI & (cB + 1)
	cK = J + cJ<<2
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	if cL == 0 {
		goto a
	}
	aL = 2
	aM = cL
	aN = cJ
	cM = cK
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == aM&-2 {
		goto an
	}
ao:
	cN = (aL + aN) & cI
	cO = J + cN<<2
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP != 0 {
		aL = aL + 1
		aM = cP
		aN = cN
		cM = cO
		goto am
	}
a:
	*(*int32)(unsafe.Add(a, uint32(F))) = 0
	cT = bJ + 1
	if cT != bI {
		F = F + 4
		v = v + 8
		bJ = cT
		goto Y
	}
	eR = *(*int32)(unsafe.Add(a, uint32(l0)))
	eS = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(eR)+48)), base.Ui32(int32(12)<<(uint(bH)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto F
Z:
	if ao != 0 {
		goto ap
	}
	bQ = 0
aq:
	bX = aq
	av = ao + bQ<<2 + ap<<3
	goto ab
ap:
	bQ = int32(1) << (uint(bM) % 32)
	goto aq
ac:
	bZ = aw & -1048576
	G = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if G == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(G)+273)))
	if ed != 1 {
		goto c
	}
	ee = *(*int32)(unsafe.Add(a, uint32(G)+156))
	if w == ee {
		goto ar
	}
	i = G + 128
	ef = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if ef == 0 {
		goto c
	}
	H = *(*int32)(unsafe.Add(a, uint32(i)+8))
	b0 = -2
	ay = *(*int32)(unsafe.Add(a, uint32(o+4)))
	b1 = ay * -480352335
	if uint32(b1) <= 1 {
		goto as
	}
	Q = b1 & b0
at:
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	b3 = int32(uint32(Q) >> (uint(b2) % 32))
	b4 = b3 << 2
	b5 = H + b4
	az = *(*int32)(unsafe.Add(a, uint32(b5)))
	if az == 0 {
		goto c
	}
	b6 = 32 - b2
	if H != 0 {
		goto au
	}
	b7 = 0
av:
	b8 = H + b7<<2
	if Q == az&-2 {
		goto aw
	}
ax:
	b9 = -1
	ca = int32(int64(b9<<(uint(b6)%32)) ^ int64(b9))
	cb = ca & (b3 + 1)
	cc = H + cb<<2
	cd = *(*int32)(unsafe.Add(a, uint32(cc)))
	if cd == 0 {
		goto c
	}
	aA = 2
	aB = cd
	aC = cb
	ce = cc
ay:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Q == aB&-2 {
		goto az
	}
aA:
	cf = (aA + aC) & ca
	cg = H + cf<<2
	ch = *(*int32)(unsafe.Add(a, uint32(cg)))
	if ch != 0 {
		aA = aA + 1
		aB = ch
		aC = cf
		ce = cg
		goto ay
	}
c:
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	x = *(*int32)(unsafe.Add(a, uint32(bZ)))
	if x == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = ax
	y = x + 128
	cl = o + 8
	en = int32(*(*uint8)(unsafe.Add(a, uint32(x)+273)))
	if en != 1 {
		goto e
	}
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	S = *(*int32)(unsafe.Add(a, uint32(x)+256))
	cn = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if cn != 0 {
		goto aB
	}
aC:
	cr = *(*int32)(unsafe.Add(a, uint32(S)+84))
	if cr != 0 {
		goto aD
	}
aE:
	es = *(*int32)(unsafe.Add(a, uint32(y)+28))
	if es != 0 {
		goto aF
	}
aG:
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = 0
	eu = *(*int32)(unsafe.Add(a, uint32(cl)))
	*(*int32)(unsafe.Add(a, uint32(y)+28)) = eu
	ev = *(*int32)(unsafe.Add(a, uint32(y)+12))
	ew = *(*int32)(unsafe.Add(a, uint32(y)+24))
	if uint32(ev) < uint32(ew) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, x, 20)
	a = m.M
	b = m.StepsLeft
e:
	goto p
ar:
	*(*int32)(unsafe.Add(a, uint32(G)+156)) = 0
	goto c
as:
	Q = b0
	goto at
au:
	b7 = int32(1) << (uint(b6) % 32)
	goto av
q:
	if uint32(aD) < 2 {
		goto c
	}
	if aD&1 != 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(aE))) = 0
aI:
	ej = *(*int32)(unsafe.Add(a, uint32(i)+12))
	cj = 1
	ck = ej - cj
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ck
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	el = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if el != 0 {
		goto aJ
	}
	R = 0
aK:
	if base.B2i32(uint32(R) < 5)|base.B2i32(uint32(int32(uint32(R)>>2)) < uint32(ck)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	em = Fn1135(m, i, int32(uint32(R)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
aw:
	eg = *(*int32)(unsafe.Add(a, uint32(b4+b8)))
	if eg == ay {
		aD = az
		aE = b5
		goto q
	}
	goto ax
az:
	eh = *(*int32)(unsafe.Add(a, uint32(b8+aC<<2)))
	if eh == ay {
		aD = aB
		aE = ce
		goto q
	}
	goto aA
aH:
	ci = 1
	*(*int32)(unsafe.Add(a, uint32(aE))) = ci
	ei = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = ei + ci
	goto aI
aJ:
	R = cj << (uint(32-ek) % 32)
	goto aK
aL:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	eo = *(*int32)(unsafe.Add(a, uint32(S)+8))
	aF = eo
	co = cn << 2
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ep = *(*int32)(unsafe.Add(a, uint32(aF)))
	if uint32(cm-ep) <= 1048575 {
		goto e
	}
	cp = 4
	cq = co - cp
	if cq != 0 {
		aF = aF + cp
		co = cq
		goto aM
	}
	goto aC
aD:
	eq = *(*int32)(unsafe.Add(a, uint32(S)+80))
	aG = eq
	cs = cr << 2
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = *(*int32)(unsafe.Add(a, uint32(aG)))
	if uint32(cm-er) <= 1048575 {
		goto e
	}
	ct = 4
	cu = cs - ct
	if cu != 0 {
		aG = aG + ct
		cs = cu
		goto aN
	}
	goto aE
aF:
	m.StepsLeft = b - 1
	et = Fn1535(m, y, x+156)
	a = m.M
	b = m.StepsLeft
	if et == 0 {
		goto aL
	}
	goto aG
ad:
	aH = *(*int32)(unsafe.Add(a, uint32(A)+32))
	ey = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aH)+8))))
	if ey == 0 {
		goto a
	}
	ez = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(z)>>6)&16380-192)))))
	if int32(uint32(ez)>>(uint(int32(uint32(z)>>3))%32))&1 != 0 {
		aI = A
		goto r
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+16)))
	if eA == 1 {
		goto aO
	}
aP:
	eE = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(z&-4096)+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(eF<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, eE, z, eG)
	a = m.M
	b = m.StepsLeft
	cw = *(*int32)(unsafe.Add(a, uint32(w)))
	if cw == 0 {
		goto a
	}
	aI = cw & -1048576
r:
	cx = *(*int32)(unsafe.Add(a, uint32(aI)))
	if cx == 0 {
		goto a
	}
	I = cx
	goto ae
aO:
	eB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+68))
	eD = *(*int32)(unsafe.Add(a, uint32(ea+172)))
	if eC != eD {
		aI = A
		goto r
	}
	goto aP
af:
	*(*int32)(unsafe.Add(a, uint32(I)+156)) = 0
	goto a
ag:
	T = cy
	goto ah
ai:
	cF = int32(1) << (uint(cE) % 32)
	goto aj
s:
	if uint32(aO) < 2 {
		goto a
	}
	if aO&1 != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = 0
aR:
	eN = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cR = 1
	cS = eN - cR
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = cS
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	eP = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eP != 0 {
		goto aS
	}
	U = 0
aT:
	if base.B2i32(uint32(U) < 5)|base.B2i32(uint32(int32(uint32(U)>>2)) < uint32(cS)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	eQ = Fn1135(m, j, int32(uint32(U)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
ak:
	eK = *(*int32)(unsafe.Add(a, uint32(cC+cG)))
	if eK == aJ {
		aO = aK
		aP = cD
		goto s
	}
	goto al
an:
	eL = *(*int32)(unsafe.Add(a, uint32(cG+aN<<2)))
	if eL == aJ {
		aO = aM
		aP = cM
		goto s
	}
	goto ao
aQ:
	cQ = 1
	*(*int32)(unsafe.Add(a, uint32(aP))) = cQ
	eM = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = eM + cQ
	goto aR
aS:
	U = cR << (uint(32-eO) % 32)
	goto aT
}
func Fn2641(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, aW, d, k, A, aX, aY, r, ab, B, aZ, a0, C, D, ac, a1 int32
	var a2, s, a3, a4, t, E, F, G, a5, a6, H, a7, a8, c, a9, ba int32
	var bb, I, ad, bc, bd, be, bf, bg, g, bh, l, n, u, bi, J, bj int32
	var K, L, ae, af, ag, ah, bk, bl, ai, bm, N, O, aj, ak, P, al int32
	var am, v, an, bn, bo, ao, ap, bp, bq, aq, ar, br, as, bs, Q, bt int32
	var bu, bv, at, R, S, au, bw, bx, av, by, aw, ax, bz, bA, ay, bB int32
	var az, aA, bC, T, h, U, bD, bE, bF, aB, V, W, w, aC, X, bG int32
	var i, bH, bI, o, p, j, aD, bJ, x, bK, bL, aE, q, aF, bM, y int32
	var aG, Y, aH, aI, bN, bO, bP, Z, aJ, bQ, bR, aK, aL, aM, aN, aO int32
	var e, bS, bT, bU, aP, aQ, aR, aS, aT, bV, f, aa, bW int32
	var bX, aU, bY, aV int64
	z = 0
	aW = m.G0
	d = aW - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	A = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if A == z {
		goto l
	}
	aY = *(*int32)(unsafe.Add(a, uint32(A)+104))
	*(*int32)(unsafe.Add(a, uint32(A)+104)) = aY + 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(r)+92))
	B = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if B == 0 {
		C = ab
		D = r
		goto g
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(B)+104))
	a0 = *(*int32)(unsafe.Add(a, uint32(B)+108))
	if uint32(a0) <= uint32(aZ) {
		ac = r
		goto m
	}
	C = ab
	D = r
g:
	if uint32(C) < uint32(d) {
		goto n
	}
	ac = D
m:
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(ac)+72)) = uint8(a1)
d:
	f = 0
b:
	aa = *(*int32)(unsafe.Add(a, uint32(k)+100))
	if aa != 0 {
		goto o
	}
p:
	m.G0 = d + 16
	m.StepsLeft = b
	return f
n:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	bX = *(*int64)(unsafe.Add(a, uint32(l0+a2<<5+628)))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+32))
	if uint32(a3) <= 31 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if t == 0 {
		goto h
	}
	E = *(*int32)(unsafe.Add(a, uint32(t)+4))
	F = (0-E)&7 + E
	G = F + 32
	a5 = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if base.B2i32(uint32(a5) < uint32(G))|base.B2i32(uint32(G) < uint32(E)) != 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = G
	if F != 0 {
		c = F
		goto i
	}
h:
	m.StepsLeft = b - 1
	a6 = Fn2611(m, s, 32)
	a = m.M
	b = m.StepsLeft
	H = a6
r:
	if H != 0 {
		c = H
		goto i
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	a8 = 1
	*(*uint8)(unsafe.Add(a, uint32(a7)+73)) = uint8(a8)
	goto d
l:
	aX = *(*int32)(unsafe.Add(a, uint32(k)+92))
	C = aX
	D = k
	goto g
i:
	a9 = 1025
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(a9)
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = aU
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = aU
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c + 16
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	bb = ba & 248
	*(*uint8)(unsafe.Add(a, uint32(c)+2)) = uint8(bb)
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ad = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if ad != 0 {
		goto f
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	bd = bc & 231
	*(*uint8)(unsafe.Add(a, uint32(l0)+764)) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(I)+16))
	if be != 0 {
		goto f
	}
	bf = *(*int32)(unsafe.Add(a, uint32(I)+8))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(bf)+4)))
	if bg&4 != 0 {
		goto f
	}
	g = l0 + 952
	bh = m.G0
	l = bh - 16
	m.G0 = l
	n = *(*int32)(unsafe.Add(a, uint32(g)+100))
	u = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if uint32(u) <= uint32(n) {
		goto c
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if bi != 35 {
		goto c
	}
	J = n + 1
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = J
	if uint32(J) < uint32(u) {
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = n
c:
	m.G0 = l + 16
f:
	aj = 0
	ak = l0 + 628
	P = l0 + 948
	al = aj
	am = base.B2i32(ad == aj)
	v = z
	an = z
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bn = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(bn)
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if bo != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	bp = Fn3324(m, P, d+13, 1)
	a = m.M
	b = m.StepsLeft
	if bp != 0 {
		goto w
	}
	Q = 0
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if bt&1 == Q {
		f = Q
		goto b
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	bv = bu | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(bv)
	f = Q
	goto b
q:
	m.StepsLeft = b - 1
	a4 = Fn2612(m, s, 32)
	a = m.M
	b = m.StepsLeft
	H = a4
	goto r
x:
	K = n + 2
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = K
	if uint32(u) <= uint32(K) {
		goto c
	}
	L = K
	ae = u
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	switch af - 10 {
	case 0, 3:
		goto c
	default:
	}
	if 0 <= base.I32_extend8_s(af) {
		goto z
	}
	m.StepsLeft = b - 1
	Fn3287(m, l+8, l0+1040)
	a = m.M
	b = m.StepsLeft
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l)+12)))
	if ah == 0 {
		goto c
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if bk&-2 == 8232 {
		goto c
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g)+100))
	ai = bl + ah
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = ai
	bm = *(*int32)(unsafe.Add(a, uint32(g)+96))
	N = ai
	O = bm
A:
	if uint32(N) < uint32(O) {
		L = N
		ae = O
		goto y
	}
	goto c
s:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if bj == 33 {
		goto x
	}
	goto t
z:
	ag = L + 1
	*(*int32)(unsafe.Add(a, uint32(g)+100)) = ag
	N = ag
	O = ae
	goto A
j:
	au = at & 255
	if base.B2i32(au == 0)|base.B2i32(au == 14) != 0 {
		goto B
	}
	if v != 0 {
		goto C
	}
	T = an
D:
	m.StepsLeft = b - 1
	h = Fn2642(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto E
	}
	aB = 1
	if al&aB != 0 {
		o = aB
		p = v
		goto e
	}
	V = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if v != 0 {
		goto F
	}
	o = 0
	p = base.B2i32(V == 1062)
e:
	j = 0
	if am == j {
		e = j
		goto a
	}
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if aD != 1002 {
		e = j
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[11]))))
	if bJ != 1 {
		e = j
		goto a
	}
	x = *(*int32)(unsafe.Add(a, uint32(h)+16))
	bK = int32(*(*uint16)(unsafe.Add(a, uint32(x))))
	if bK != 1036 {
		e = j
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	if bL&1 != 0 {
		e = j
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if aE == 0 {
		e = j
		goto a
	}
	q = 1
	if aE != 536871402 {
		e = q
		goto a
	}
	aV = *(*int64)(unsafe.Add(a, uint32(x)+4))
	aF = base.I32_wrap_i64(aV)
	if aF+12 != base.I32_wrap_i64(int64(uint64(aV)>>32)) {
		e = q
		goto a
	}
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	y = *(*int32)(unsafe.Add(a, uint32(bM)+8))
	aG = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aG&4 == 0 {
		goto k
	}
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(y)+88)))
	if aG&4194304|Y&24 == 0 {
		goto k
	}
	if Y&8 != 0 {
		goto G
	}
	aH = 8408434
H:
	if Y&16 != 0 {
		goto I
	}
	aI = aH
J:
	*(*int32)(unsafe.Add(a, uint32(d))) = aI
	m.StepsLeft = b - 1
	Fn2623(m, l0, aF, 287, d)
	a = m.M
	b = m.StepsLeft
	goto d
v:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0+624+(ao+1)&3<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+13)) = uint8(ap)
	at = ap
	R = ao
	S = 0
	goto j
w:
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	aq = 1
	ar = bq + aq
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ar
	br = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	as = (br - aq) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = as
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d)+13)))
	at = bs
	R = as
	S = base.B2i32(ar == 0)
	goto j
B:
	if S != 0 {
		goto K
	}
	ax = R
L:
	bY = int64(*(*uint32)(unsafe.Add(a, uint32(ak+(ax<<5+32)&96)+4)))
	*(*uint32)(unsafe.Add(a, uint32(c)+8)) = uint32(bY)
	f = c
	goto b
K:
	m.StepsLeft = b - 1
	bw = Fn3324(m, P, d+14, 1)
	a = m.M
	b = m.StepsLeft
	if bw == 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	av = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bx + av
	by = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aw = (by - av) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aw
	ax = aw
	goto L
C:
	if S != 0 {
		goto M
	}
	aA = R
N:
	bC = *(*int32)(unsafe.Add(a, uint32(ak+(aA<<5+32)&96)))
	T = bC
	goto D
M:
	m.StepsLeft = b - 1
	bz = Fn3324(m, P, d+15, 1)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto d
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ay = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = bA + ay
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	az = (bB - ay) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = az
	aA = az
	goto N
E:
	U = 0
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	if bD&1 == U {
		f = U
		goto b
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+916)))
	bF = bE | 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+916)) = uint8(bF)
	f = U
	goto b
O:
	if V == 1001 {
		o = W
		p = w
		goto e
	}
	X = 0
	bG = m.G0
	i = bG - 16
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = X
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = T
	*(*uint8)(unsafe.Add(a, uint32(i)+8)) = uint8(X)
	m.StepsLeft = b - 1
	bH = Fn2743(m, l0, i+4, 285, i+12)
	a = m.M
	b = m.StepsLeft
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	if 3 <= uint32(bI) {
		goto P
	}
	m.G0 = i + 16
	if bH == 0 {
		f = X
		goto b
	}
	o = 1
	p = w
	goto e
F:
	W = 0
	w = 1
	aC = V - 1047
	if base.B2i32(24 < uint32(aC))|base.B2i32(w<<(uint(aC)%32)&16778497 == W) != 0 {
		goto O
	}
	o = W
	p = w
	goto e
P:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a:
	bS = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bS
	bT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bT))) = h
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h + 12
	bU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bU + 1
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if aP == 1026 {
		goto Q
	}
	aT = aP
R:
	if aT == 1047 {
		goto S
	}
T:
	al = o
	am = e
	v = p
	an = T
	goto u
k:
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(y)+33)))
	bO = bN | 128
	*(*uint16)(unsafe.Add(a, uint32(y)+33)) = uint16(bO)
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Z = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	aJ = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if aJ&256 != 0 {
		e = q
		goto a
	}
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(Z)+33)))
	if bQ&64 != 0 {
		e = q
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+764)))
	aK = 3
	aL = int32(uint32(bR)>>(uint(aK)%32)) & aK
	if aL != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = aJ | 256
	e = q
	goto a
G:
	aH = 8421925
	goto H
I:
	aI = 8493252
	goto J
U:
	switch aL - 2 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
	aM = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 208, aM, 1)
	a = m.M
	b = m.StepsLeft
	f = aM
	goto b
W:
	aO = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 210, aO, 1)
	a = m.M
	b = m.StepsLeft
	f = aO
	goto b
V:
	aN = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 209, aN, 1)
	a = m.M
	b = m.StepsLeft
	f = aN
	goto b
Q:
	aQ = h
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+24))
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	if aS == 1026 {
		aQ = aR
		goto X
	}
	aT = aS
	goto R
S:
	bV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bV | 1
	goto T
o:
	bW = *(*int32)(unsafe.Add(a, uint32(aa)+104))
	*(*int32)(unsafe.Add(a, uint32(aa)+104)) = bW - 1
	goto p
}
func Fn2697(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, a4, d, s, B, a5, a6, t, ae, C, a7, a8, D, E, af, a9 int32
	var ba, F, u, ag, bb, ah, G, bc, bd, ai, aj, be, bf, ak, al, H int32
	var I, e, am, bg, an, ao, J, bh, bi, K, ap, aq, bj, ar, as, L int32
	var bk, bl, q, at, au, av, N, aw, ax, i, bm, l, ay, az, aA, bn int32
	var aB, aC, bo, bp, aD, bq, aE, br, bs, bt, bu, v, bv, bw, w, O int32
	var P, Q, bx, by, R, bz, bA, f, bB, bC, bD, n, aF, aG, aH, aI int32
	var bE, aJ, aK, S, bF, bG, r, aL, aM, aN, T, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, h, bH, o, aW, aX, aY, bI, aZ, a0, bJ, bK, a1, bL int32
	var a2, bM, bN, bO, bP, x, bQ, bR, y, U, V, W, bS, bT, X, bU int32
	var bV, g, bW, bX, bY, p, j, bZ, b0, a3, b1, z, b2, b3, A, Y int32
	var Z, aa, b4, b5, ab, b6, b7, k, b8, b9, ca, c, ac, cb int32
	var cc, cd, ce, cf, cg, ch int64
	ad = l3
	a4 = m.G0
	d = a4 - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ad)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if B == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+104))
	*(*int32)(unsafe.Add(a, uint32(B)+104)) = a6 + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(t)+92))
	C = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if C == 0 {
		D = ae
		E = t
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+104))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+108))
	if uint32(a8) <= uint32(a7) {
		af = t
		goto p
	}
	D = ae
	E = t
g:
	if uint32(D) < uint32(d) {
		goto q
	}
	af = E
p:
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+72)) = uint8(a9)
	c = 0
a:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if ac != 0 {
		goto r
	}
s:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
q:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(l0+ba<<5+628))))
	m.StepsLeft = b - 1
	F = Fn2754(m, l0, l1, l2, ad, 1, l4, l5)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto t
	}
	u = l0 + 948
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ag != 0 {
		goto u
	}
	G = 0
	m.StepsLeft = b - 1
	bc = Fn3324(m, u, d+15, G)
	a = m.M
	b = m.StepsLeft
	if bc == G {
		c = G
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ai = 1
	aj = bd + ai
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aj
	be = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (be - ai) & 3
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	ak = aj
	al = bf
v:
	if al&255 != 10 {
		goto w
	}
	H = l0 + 624
	I = ak
	e = F
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto y
	}
	J = 0
	m.StepsLeft = b - 1
	bh = Fn3324(m, u, d+15, J)
	a = m.M
	b = m.StepsLeft
	if bh == J {
		c = J
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	K = bi
z:
	switch K & 255 {
	case 0:
		goto h
	default:
	case 8:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 15:
		goto D
	}
	if K&254 != 22 {
		goto h
	}
	aV = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 316, aV, 1)
	a = m.M
	b = m.StepsLeft
	c = aV
	goto a
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	D = a5
	E = s
	goto g
t:
	c = 0
	goto a
u:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(bb+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ah)
	ak = ag
	al = ah
	goto v
w:
	c = F
	goto a
E:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b0 + a3
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (b1 - a3) & 3
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if uint32(b2) <= 19 {
		goto F
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Z = (0-Y)&7 + Y
	aa = Z + 20
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if base.B2i32(uint32(b4) < uint32(aa))|base.B2i32(uint32(aa) < uint32(Y)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aa
	if Z != 0 {
		k = Z
		goto j
	}
i:
	m.StepsLeft = b - 1
	b5 = Fn2611(m, z, 20)
	a = m.M
	b = m.StepsLeft
	ab = b5
G:
	if ab != 0 {
		k = ab
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b6)+73)) = uint8(b7)
	c = 0
	goto a
y:
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = I - am
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	an = (bg + am) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H+an<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ao)
	K = ao
	goto z
h:
	goto E
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	I = bZ
	e = j
	goto x
C:
	h = 0
	bH = m.G0
	o = bH - 16
	m.G0 = o
	m.StepsLeft = b - 1
	aW = Fn2649(m, l0, h, l1, 1, h, h)
	a = m.M
	b = m.StepsLeft
	if aW == h {
		p = h
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aX != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	bJ = Fn3324(m, l0+948, o+15, 2)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		p = h
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+15)))
	a1 = bK
I:
	if a1&255 != 12 {
		goto J
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bL == 1109 {
		goto K
	}
L:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cf = *(*int64)(unsafe.Add(a, uint32(l0+bP<<5+628)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if uint32(bQ) <= 23 {
		goto M
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+4))
	V = (0-U)&7 + U
	W = V + 24
	bS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if base.B2i32(uint32(bS) < uint32(W))|base.B2i32(uint32(W) < uint32(U)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = W
	if V != 0 {
		g = V
		goto l
	}
k:
	m.StepsLeft = b - 1
	bT = Fn2611(m, x, 24)
	a = m.M
	b = m.StepsLeft
	X = bT
N:
	if X != 0 {
		g = X
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(bU)+73)) = uint8(bV)
	g = 0
l:
	if g == 0 {
		p = h
		goto c
	}
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	bW = 1016
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bY = bX & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bY)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = cg | cf&-4294967296
	p = g
c:
	m.G0 = o + 16
	if p == 0 {
		c = h
		goto a
	}
	j = p
	goto b
D:
	aT = 0
	m.StepsLeft = b - 1
	aU = Fn2758(m, l0, 15, e, l1, l4, aT)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		j = aU
		goto b
	}
	c = aT
	goto a
A:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aH != 0 {
		goto O
	}
	S = 0
	m.StepsLeft = b - 1
	bF = Fn3324(m, u, d+15, S)
	a = m.M
	b = m.StepsLeft
	if bF == S {
		c = S
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	r = bG
P:
	aL = 28
	aM = 255
	if base.B2i32(uint32((r-aL)&aM) < uint32(aL))|base.B2i32(uint32((r-73)&aM) < 6) != 0 {
		goto e
	}
	aN = 255
	T = r & aN
	if base.B2i32(T == 17)|base.B2i32(uint32((r-56)&aN) < 16) != 0 {
		goto e
	}
	switch T - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto e
	default:
	}
	if 2 < uint32((r-25)&255) {
		goto Q
	}
e:
	aO = 0
	m.StepsLeft = b - 1
	aP = Fn2755(m, l0, e, aO)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		j = aP
		goto b
	}
	c = aO
	goto a
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ap != 0 {
		goto R
	}
	L = 0
	m.StepsLeft = b - 1
	bk = Fn3324(m, u, d+15, L)
	a = m.M
	b = m.StepsLeft
	if bk == L {
		c = L
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	q = bl
S:
	at = 28
	au = 255
	if base.B2i32(uint32((q-at)&au) < uint32(at))|base.B2i32(uint32((q-73)&au) < 6) != 0 {
		goto f
	}
	av = 255
	N = q & av
	if base.B2i32(N == 17)|base.B2i32(uint32((q-56)&av) < 16) != 0 {
		goto f
	}
	switch N - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto f
	default:
	}
	if 2 < uint32((q-25)&255) {
		goto T
	}
f:
	m.StepsLeft = b - 1
	aw = Fn2755(m, l0, e, 1)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		j = aw
		goto b
	}
	c = 0
	goto a
R:
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ap - aq
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ar = (bj + aq) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(H+ar<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(as)
	q = as
	goto S
T:
	switch N - 11 {
	case 0:
		goto U
	default:
	case 4:
		goto V
	case 7:
		goto W
	}
	aG = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 253, aG, 1)
	a = m.M
	b = m.StepsLeft
	c = aG
	goto a
V:
	m.StepsLeft = b - 1
	aF = Fn2758(m, l0, 15, e, l1, l4, 1)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		j = aF
		goto b
	}
	c = 0
	goto a
U:
	i = 0
	bm = m.G0
	l = bm - 16
	m.G0 = l
	m.StepsLeft = b - 1
	ay = Fn2649(m, l0, i, l1, 1, i, i)
	a = m.M
	b = m.StepsLeft
	if ay == i {
		n = i
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if az != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bo = Fn3324(m, l0+948, l+15, 2)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		n = i
		goto d
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	aD = bp
Y:
	if aD&255 != 12 {
		goto Z
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bq == 1109 {
		goto aa
	}
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cd = *(*int64)(unsafe.Add(a, uint32(l0+bu<<5+628)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if uint32(bv) <= 23 {
		goto ac
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)+4))
	P = (0-O)&7 + O
	Q = P + 24
	bx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if base.B2i32(uint32(bx) < uint32(Q))|base.B2i32(uint32(Q) < uint32(O)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Q
	if P != 0 {
		f = P
		goto n
	}
m:
	m.StepsLeft = b - 1
	by = Fn2611(m, v, 24)
	a = m.M
	b = m.StepsLeft
	R = by
ad:
	if R != 0 {
		f = R
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(bz)+73)) = uint8(bA)
	f = 0
n:
	if f == 0 {
		n = i
		goto d
	}
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	bB = 1020
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bD = bC & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bD)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = ce | cd&-4294967296
	n = f
d:
	m.G0 = l + 16
	if n != 0 {
		j = n
		goto b
	}
	c = 0
	goto a
W:
	m.StepsLeft = b - 1
	ax = Fn2756(m, l0, e, 1)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		j = ax
		goto b
	}
	c = 0
	goto a
X:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = az - aA
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aB = (bn + aA) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aB<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(aC)
	aD = aC
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 181, 0)
	a = m.M
	b = m.StepsLeft
	n = i
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(l))) = 8464383
	m.StepsLeft = b - 1
	Fn2644(m, l0, 176, l)
	a = m.M
	b = m.StepsLeft
	n = i
	goto d
aa:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	br = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+33)))
	if bs&2 == 0 {
		goto ae
	}
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+164)) = uint8(bt)
	goto ab
ac:
	m.StepsLeft = b - 1
	bw = Fn2612(m, v, 24)
	a = m.M
	b = m.StepsLeft
	R = bw
	goto ad
O:
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aH - aI
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aJ = (bE + aI) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(H+aJ<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aK)
	r = aK
	goto P
Q:
	if T != 18 {
		aS = 0
		m.StepsLeft = b - 1
		Fn11114(m, l0, 253, aS, 1)
		a = m.M
		b = m.StepsLeft
		c = aS
		goto a
	}
	aQ = 0
	m.StepsLeft = b - 1
	aR = Fn2756(m, l0, e, aQ)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		j = aR
		goto b
	}
	c = aQ
	goto a
H:
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aX - aY
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aZ = (bI + aY) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aZ<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(a0)
	a1 = a0
	goto I
J:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 181, 0)
	a = m.M
	b = m.StepsLeft
	p = h
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(o))) = 8464383
	m.StepsLeft = b - 1
	Fn2644(m, l0, 176, o)
	a = m.M
	b = m.StepsLeft
	p = h
	goto c
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+33)))
	if bN&2 == 0 {
		goto af
	}
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(a2)+164)) = uint8(bO)
	goto L
M:
	m.StepsLeft = b - 1
	bR = Fn2612(m, x, 24)
	a = m.M
	b = m.StepsLeft
	X = bR
	goto N
j:
	b8 = 1019
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(b8)
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	ca = b9 & 248
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(ca)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = ch<<32 | cc
	c = k
	goto a
F:
	m.StepsLeft = b - 1
	b3 = Fn2612(m, z, 20)
	a = m.M
	b = m.StepsLeft
	ab = b3
	goto G
r:
	cb = *(*int32)(unsafe.Add(a, uint32(ac)+104))
	*(*int32)(unsafe.Add(a, uint32(ac)+104)) = cb - 1
	goto s
}
func Fn2873(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, a4, d, s, B, a5, a6, t, ae, C, a7, a8, D, E, af, a9 int32
	var ba, F, u, ag, bb, ah, G, bc, bd, ai, aj, be, bf, ak, al, H int32
	var I, e, am, bg, an, ao, J, bh, bi, K, ap, aq, bj, ar, as, L int32
	var bk, bl, q, at, au, av, N, aw, ax, i, bm, l, ay, az, aA, bn int32
	var aB, aC, bo, bp, aD, bq, aE, br, bs, bt, bu, v, bv, bw, w, O int32
	var P, Q, bx, by, R, bz, bA, f, bB, bC, bD, n, aF, aG, aH, aI int32
	var bE, aJ, aK, S, bF, bG, r, aL, aM, aN, T, aO, aP, aQ, aR, aS int32
	var aT, aU, aV, h, bH, o, aW, aX, aY, bI, aZ, a0, bJ, bK, a1, bL int32
	var a2, bM, bN, bO, bP, x, bQ, bR, y, U, V, W, bS, bT, X, bU int32
	var bV, g, bW, bX, bY, p, j, bZ, b0, a3, b1, z, b2, b3, A, Y int32
	var Z, aa, b4, b5, ab, b6, b7, k, b8, b9, ca, c, ac, cb int32
	var cc, cd, ce, cf, cg, ch int64
	ad = l3
	a4 = m.G0
	d = a4 - 16
	m.G0 = d
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ad)
	s = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	B = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if B == 0 {
		goto o
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(B)+104))
	*(*int32)(unsafe.Add(a, uint32(B)+104)) = a6 + 1
	t = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(t)+92))
	C = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if C == 0 {
		D = ae
		E = t
		goto g
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(C)+104))
	a8 = *(*int32)(unsafe.Add(a, uint32(C)+108))
	if uint32(a8) <= uint32(a7) {
		af = t
		goto p
	}
	D = ae
	E = t
g:
	if uint32(D) < uint32(d) {
		goto q
	}
	af = E
p:
	a9 = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+72)) = uint8(a9)
	c = 0
a:
	ac = *(*int32)(unsafe.Add(a, uint32(s)+100))
	if ac != 0 {
		goto r
	}
s:
	m.G0 = d + 16
	m.StepsLeft = b
	return c
q:
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cc = int64(*(*uint32)(unsafe.Add(a, uint32(l0+ba<<5+628))))
	m.StepsLeft = b - 1
	F = Fn2895(m, l0, l1, l2, ad, 1, l4, l5)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto t
	}
	u = l0 + 948
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ag != 0 {
		goto u
	}
	G = 0
	m.StepsLeft = b - 1
	bc = Fn3351(m, u, d+15, G)
	a = m.M
	b = m.StepsLeft
	if bc == G {
		c = G
		goto a
	}
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ai = 1
	aj = bd + ai
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aj
	be = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (be - ai) & 3
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	ak = aj
	al = bf
v:
	if al&255 != 10 {
		goto w
	}
	H = l0 + 624
	I = ak
	e = F
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if I != 0 {
		goto y
	}
	J = 0
	m.StepsLeft = b - 1
	bh = Fn3351(m, u, d+15, J)
	a = m.M
	b = m.StepsLeft
	if bh == J {
		c = J
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	K = bi
z:
	switch K & 255 {
	case 0:
		goto h
	default:
	case 8:
		goto A
	case 10:
		goto B
	case 11:
		goto C
	case 15:
		goto D
	}
	if K&254 != 22 {
		goto h
	}
	aV = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 316, aV, 1)
	a = m.M
	b = m.StepsLeft
	c = aV
	goto a
o:
	a5 = *(*int32)(unsafe.Add(a, uint32(s)+92))
	D = a5
	E = s
	goto g
t:
	c = 0
	goto a
u:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(bb+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ah)
	ak = ag
	al = ah
	goto v
w:
	c = F
	goto a
E:
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = b0 + a3
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (b1 - a3) & 3
	ch = int64(*(*uint32)(unsafe.Add(a, uint32(e)+8)))
	z = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	b2 = *(*int32)(unsafe.Add(a, uint32(z)+32))
	if uint32(b2) <= 19 {
		goto F
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if A == 0 {
		goto i
	}
	Y = *(*int32)(unsafe.Add(a, uint32(A)+4))
	Z = (0-Y)&7 + Y
	aa = Z + 20
	b4 = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if base.B2i32(uint32(b4) < uint32(aa))|base.B2i32(uint32(aa) < uint32(Y)) != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aa
	if Z != 0 {
		k = Z
		goto j
	}
i:
	m.StepsLeft = b - 1
	b5 = Fn2611(m, z, 20)
	a = m.M
	b = m.StepsLeft
	ab = b5
G:
	if ab != 0 {
		k = ab
		goto j
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	b7 = 1
	*(*uint8)(unsafe.Add(a, uint32(b6)+73)) = uint8(b7)
	c = 0
	goto a
y:
	am = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = I - am
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	an = (bg + am) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = an
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(H+an<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(ao)
	K = ao
	goto z
h:
	goto E
b:
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	I = bZ
	e = j
	goto x
C:
	h = 0
	bH = m.G0
	o = bH - 16
	m.G0 = o
	m.StepsLeft = b - 1
	aW = Fn2838(m, l0, h, l1, 1, h, h)
	a = m.M
	b = m.StepsLeft
	if aW == h {
		p = h
		goto c
	}
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aX != 0 {
		goto H
	}
	m.StepsLeft = b - 1
	bJ = Fn3351(m, l0+948, o+15, 2)
	a = m.M
	b = m.StepsLeft
	if bJ == 0 {
		p = h
		goto c
	}
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(o)+15)))
	a1 = bK
I:
	if a1&255 != 12 {
		goto J
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bL == 1109 {
		goto K
	}
L:
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cf = *(*int64)(unsafe.Add(a, uint32(l0+bP<<5+628)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+32))
	if uint32(bQ) <= 23 {
		goto M
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if y == 0 {
		goto k
	}
	U = *(*int32)(unsafe.Add(a, uint32(y)+4))
	V = (0-U)&7 + U
	W = V + 24
	bS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if base.B2i32(uint32(bS) < uint32(W))|base.B2i32(uint32(W) < uint32(U)) != 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = W
	if V != 0 {
		g = V
		goto l
	}
k:
	m.StepsLeft = b - 1
	bT = Fn2611(m, x, 24)
	a = m.M
	b = m.StepsLeft
	X = bT
N:
	if X != 0 {
		g = X
		goto l
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bV = 1
	*(*uint8)(unsafe.Add(a, uint32(bU)+73)) = uint8(bV)
	g = 0
l:
	if g == 0 {
		p = h
		goto c
	}
	cg = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	bW = 1016
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(bW)
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = 0
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	bY = bX & 248
	*(*uint8)(unsafe.Add(a, uint32(g)+2)) = uint8(bY)
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = cg | cf&-4294967296
	p = g
c:
	m.G0 = o + 16
	if p == 0 {
		c = h
		goto a
	}
	j = p
	goto b
D:
	aT = 0
	m.StepsLeft = b - 1
	aU = Fn2897(m, l0, 15, e, l1, l4, aT)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		j = aU
		goto b
	}
	c = aT
	goto a
A:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if aH != 0 {
		goto O
	}
	S = 0
	m.StepsLeft = b - 1
	bF = Fn3351(m, u, d+15, S)
	a = m.M
	b = m.StepsLeft
	if bF == S {
		c = S
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	r = bG
P:
	aL = 28
	aM = 255
	if base.B2i32(uint32((r-aL)&aM) < uint32(aL))|base.B2i32(uint32((r-73)&aM) < 6) != 0 {
		goto e
	}
	aN = 255
	T = r & aN
	if base.B2i32(T == 17)|base.B2i32(uint32((r-56)&aN) < 16) != 0 {
		goto e
	}
	switch T - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto e
	default:
	}
	if 2 < uint32((r-25)&255) {
		goto Q
	}
e:
	aO = 0
	m.StepsLeft = b - 1
	aP = Fn2755(m, l0, e, aO)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		j = aP
		goto b
	}
	c = aO
	goto a
B:
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ap != 0 {
		goto R
	}
	L = 0
	m.StepsLeft = b - 1
	bk = Fn3351(m, u, d+15, L)
	a = m.M
	b = m.StepsLeft
	if bk == L {
		c = L
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d)+15)))
	q = bl
S:
	at = 28
	au = 255
	if base.B2i32(uint32((q-at)&au) < uint32(at))|base.B2i32(uint32((q-73)&au) < 6) != 0 {
		goto f
	}
	av = 255
	N = q & av
	if base.B2i32(N == 17)|base.B2i32(uint32((q-56)&av) < 16) != 0 {
		goto f
	}
	switch N - 72 {
	case 0, 21, 22, 23, 33, 34:
		goto f
	default:
	}
	if 2 < uint32((q-25)&255) {
		goto T
	}
f:
	m.StepsLeft = b - 1
	aw = Fn2755(m, l0, e, 1)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		j = aw
		goto b
	}
	c = 0
	goto a
R:
	aq = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ap - aq
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ar = (bj + aq) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ar
	as = int32(*(*uint8)(unsafe.Add(a, uint32(H+ar<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(as)
	q = as
	goto S
T:
	switch N - 11 {
	case 0:
		goto U
	default:
	case 4:
		goto V
	case 7:
		goto W
	}
	aG = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 253, aG, 1)
	a = m.M
	b = m.StepsLeft
	c = aG
	goto a
V:
	m.StepsLeft = b - 1
	aF = Fn2897(m, l0, 15, e, l1, l4, 1)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		j = aF
		goto b
	}
	c = 0
	goto a
U:
	i = 0
	bm = m.G0
	l = bm - 16
	m.G0 = l
	m.StepsLeft = b - 1
	ay = Fn2838(m, l0, i, l1, 1, i, i)
	a = m.M
	b = m.StepsLeft
	if ay == i {
		n = i
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if az != 0 {
		goto X
	}
	m.StepsLeft = b - 1
	bo = Fn3351(m, l0+948, l+15, 2)
	a = m.M
	b = m.StepsLeft
	if bo == 0 {
		n = i
		goto d
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l)+15)))
	aD = bp
Y:
	if aD&255 != 12 {
		goto Z
	}
	bq = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if bq == 1109 {
		goto aa
	}
ab:
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cd = *(*int64)(unsafe.Add(a, uint32(l0+bu<<5+628)))
	v = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	bv = *(*int32)(unsafe.Add(a, uint32(v)+32))
	if uint32(bv) <= 23 {
		goto ac
	}
	w = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if w == 0 {
		goto m
	}
	O = *(*int32)(unsafe.Add(a, uint32(w)+4))
	P = (0-O)&7 + O
	Q = P + 24
	bx = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if base.B2i32(uint32(bx) < uint32(Q))|base.B2i32(uint32(Q) < uint32(O)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = Q
	if P != 0 {
		f = P
		goto n
	}
m:
	m.StepsLeft = b - 1
	by = Fn2611(m, v, 24)
	a = m.M
	b = m.StepsLeft
	R = by
ad:
	if R != 0 {
		f = R
		goto n
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	bA = 1
	*(*uint8)(unsafe.Add(a, uint32(bz)+73)) = uint8(bA)
	f = 0
n:
	if f == 0 {
		n = i
		goto d
	}
	ce = int64(*(*uint32)(unsafe.Add(a, uint32(e)+4)))
	bB = 1020
	*(*uint16)(unsafe.Add(a, uint32(f))) = uint16(bB)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ay
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(f)+2)))
	bD = bC & 248
	*(*uint8)(unsafe.Add(a, uint32(f)+2)) = uint8(bD)
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = ce | cd&-4294967296
	n = f
d:
	m.G0 = l + 16
	if n != 0 {
		j = n
		goto b
	}
	c = 0
	goto a
W:
	m.StepsLeft = b - 1
	ax = Fn2756(m, l0, e, 1)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		j = ax
		goto b
	}
	c = 0
	goto a
X:
	aA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = az - aA
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aB = (bn + aA) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aB
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aB<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(l)+15)) = uint8(aC)
	aD = aC
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 181, 0)
	a = m.M
	b = m.StepsLeft
	n = i
	goto d
ae:
	*(*int32)(unsafe.Add(a, uint32(l))) = 8464383
	m.StepsLeft = b - 1
	Fn2644(m, l0, 176, l)
	a = m.M
	b = m.StepsLeft
	n = i
	goto d
aa:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	br = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+33)))
	if bs&2 == 0 {
		goto ae
	}
	bt = 1
	*(*uint8)(unsafe.Add(a, uint32(aE)+164)) = uint8(bt)
	goto ab
ac:
	m.StepsLeft = b - 1
	bw = Fn2612(m, v, 24)
	a = m.M
	b = m.StepsLeft
	R = bw
	goto ad
O:
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aH - aI
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aJ = (bE + aI) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aJ
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(H+aJ<<5))))
	*(*uint8)(unsafe.Add(a, uint32(d)+15)) = uint8(aK)
	r = aK
	goto P
Q:
	if T != 18 {
		aS = 0
		m.StepsLeft = b - 1
		Fn11114(m, l0, 253, aS, 1)
		a = m.M
		b = m.StepsLeft
		c = aS
		goto a
	}
	aQ = 0
	m.StepsLeft = b - 1
	aR = Fn2756(m, l0, e, aQ)
	a = m.M
	b = m.StepsLeft
	if aR != 0 {
		j = aR
		goto b
	}
	c = aQ
	goto a
H:
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = aX - aY
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	aZ = (bI + aY) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = aZ
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+aZ<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(o)+15)) = uint8(a0)
	a1 = a0
	goto I
J:
	m.StepsLeft = b - 1
	Fn2644(m, l0, 181, 0)
	a = m.M
	b = m.StepsLeft
	p = h
	goto c
af:
	*(*int32)(unsafe.Add(a, uint32(o))) = 8464383
	m.StepsLeft = b - 1
	Fn2644(m, l0, 176, o)
	a = m.M
	b = m.StepsLeft
	p = h
	goto c
K:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+33)))
	if bN&2 == 0 {
		goto af
	}
	bO = 1
	*(*uint8)(unsafe.Add(a, uint32(a2)+164)) = uint8(bO)
	goto L
M:
	m.StepsLeft = b - 1
	bR = Fn2612(m, x, 24)
	a = m.M
	b = m.StepsLeft
	X = bR
	goto N
j:
	b8 = 1019
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(b8)
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	ca = b9 & 248
	*(*uint8)(unsafe.Add(a, uint32(k)+2)) = uint8(ca)
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = ch<<32 | cc
	c = k
	goto a
F:
	m.StepsLeft = b - 1
	b3 = Fn2612(m, z, 20)
	a = m.M
	b = m.StepsLeft
	ab = b3
	goto G
r:
	cb = *(*int32)(unsafe.Add(a, uint32(ac)+104))
	*(*int32)(unsafe.Add(a, uint32(ac)+104)) = cb - 1
	goto s
}
func Fn3068(m *base.Module, l0 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bJ, b, ab, ax, bK, bL, r, ay, bM, bN, bO, az, bP, bQ, bR, ac int32
	var bS, f, d, bT, ad, bU, bV, aA, B, bW, bX, bY, bZ, b0, b1, aB int32
	var aC, b2, b3, s, b4, aD, b5, b6, b7, b8, b9, ca, C, ae, aE, cb int32
	var cc, cd, ce, cf, aF, cg, ch, ci, af, cj, ag, aG, ck, cl, cm, cn int32
	var co, aH, cp, aI, cq, cr, cs, ah, ct, aJ, e, cu, ai, cv, cw, aK int32
	var D, cx, cy, cz, cA, cB, cC, aL, aM, cD, cE, t, cF, aN, cG, cH int32
	var cI, cJ, cK, cL, E, aj, aO, cM, cN, cO, cP, cQ, aP, cR, cS, cT int32
	var aQ, cU, cV, cW, aR, F, cX, cY, cZ, c0, c1, c2, u, g, n, G int32
	var aS, aT, c3, c4, c5, c6, c7, c8, aU, c9, da, aV, db, dc, v, aW int32
	var aX, dd, H, aY, aZ, ak, I, a0, a1, al, h, J, o, K, a2, a3 int32
	var de, df, dg, dh, di, dj, a4, dk, dl, a5, dm, dn, w, a6, a7, do int32
	var L, a8, a9, am, N, ba, bb, an, ao, bc, dp, dq, dr, ds, dt, bd int32
	var du, dv, dw, O, dx, dy, dz, dA, be, dB, ap, x, dC, bf, aq, dD int32
	var bg, dE, dF, bh, dG, dH, dI, dJ, bi, P, dK, dL, dM, dN, dO, dP int32
	var y, i, p, Q, bj, bk, dQ, dR, dS, dT, dU, dV, bl, dW, dX, bm int32
	var dY, dZ, z, bn, bo, d0, R, bp, bq, ar, S, br, bs, as, j, T int32
	var q, U, bt, bu, d1, d2, d3, d4, d5, d6, bv, d7, d8, bw, d9, ea int32
	var A, bx, by, eb, V, bz, bA, at, W, bB, bC, au, ec, X, bD, ed int32
	var ee, ef, eg, eh, bE, ei, ej, ek, el, bF, em, en, bG, eo, ep, av int32
	var eq, aw, k, er, bH, Y, es, et, eu, ev, ew, l, ex, bI, Z, ey int32
	var ez, eA, eB, eC, aa int32
	_ = ei
	bJ = m.G0
	b = bJ - 112
	m.G0 = b
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ax = ab + 1
	if ax < 0 {
		goto w
	}
	r = l0 + 12
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ab == bM {
		goto x
	}
	az = ax
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = az
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bQ = 228
	*(*uint8)(unsafe.Add(a, uint32(bP+ab))) = uint8(bQ)
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ac = bR + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ac
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(bS) < uint32(ac) {
		goto z
	}
A:
	f = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(f)
	*(*uint8)(unsafe.Add(a, uint32(b)+92)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l0
	d = b + 72
	bT = m.G0
	ad = bT - 16
	m.G0 = ad
	bU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if bU != 0 {
		goto n
	}
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if bV == 0 {
		goto n
	}
	aA = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if aA != 0 {
		goto B
	}
C:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(b1)
n:
	aB = 0
	aC = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = c - 1
	b2 = Fn2990(m, aC, 154, b+76)
	a = m.M
	c = m.StepsLeft
	if b2 == 0 {
		C = aB
		goto d
	}
	m.StepsLeft = c - 1
	b3 = Fn2991(m, aC, ad+12)
	a = m.M
	c = m.StepsLeft
	if b3 == 0 {
		C = aB
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = *(*int32)(unsafe.Add(a, uint32(s)+184))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b4
	aD = 1
	b5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if b5 != 0 {
		C = aD
		goto d
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+36)))
	if b6 != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = s + 424
	b7 = *(*int32)(unsafe.Add(a, uint32(s)+424))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = b7
	*(*int32)(unsafe.Add(a, uint32(s)+424)) = b + 92
	b8 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+80))
	ca = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+36)) = uint8(ca)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = b9
	C = aD
d:
	m.G0 = ad + 16
	if C == 0 {
		l = f
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aE = ae + 2
	if aE < 0 {
		goto E
	}
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(cd-ae) <= 1 {
		goto F
	}
	aF = aE
G:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aF
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ch = 405
	*(*uint16)(unsafe.Add(a, uint32(cg+ae))) = uint16(ch)
	ci = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	af = ci + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = af
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(cj) < uint32(af) {
		goto H
	}
I:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aG = ag + 1
	if aG < 0 {
		goto J
	}
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ag == cm {
		goto K
	}
	aH = aG
L:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aH
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = cp + aI
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cr = 27
	*(*uint8)(unsafe.Add(a, uint32(cq+ag))) = uint8(cr)
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	ah = cs - aI
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ah
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(ct) < uint32(ah) {
		goto M
	}
N:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(b)+52)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(b)+44)) = 4294967296
	*(*int64)(unsafe.Add(a, uint32(b)+36)) = -1
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = l0
	e = b + 32
	cu = m.G0
	ai = cu - 16
	m.G0 = ai
	cv = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cv != 0 {
		goto o
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if cw == 0 {
		goto o
	}
	aK = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if aK != 0 {
		goto O
	}
P:
	cA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	cB = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	cC = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(cC)
o:
	aL = 0
	aM = *(*int32)(unsafe.Add(a, uint32(e)))
	m.StepsLeft = c - 1
	cD = Fn2990(m, aM, 154, b+36)
	a = m.M
	c = m.StepsLeft
	if cD == 0 {
		E = aL
		goto e
	}
	m.StepsLeft = c - 1
	cE = Fn2991(m, aM, ai+12)
	a = m.M
	c = m.StepsLeft
	if cE == 0 {
		E = aL
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)))
	cF = *(*int32)(unsafe.Add(a, uint32(t)+184))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = cF
	aN = 1
	cG = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if cG != 0 {
		E = aN
		goto e
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+36)))
	if cH != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = t + 424
	cI = *(*int32)(unsafe.Add(a, uint32(t)+424))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = cI
	*(*int32)(unsafe.Add(a, uint32(t)+424)) = b + 52
	cJ = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+80))
	cL = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+36)) = uint8(cL)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = cK
	E = aN
e:
	m.G0 = ai + 16
	if E == 0 {
		k = f
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aO = aj + 1
	if aO < 0 {
		goto R
	}
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aj == cO {
		goto S
	}
	aP = aO
T:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aP
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cS = 167
	*(*uint8)(unsafe.Add(a, uint32(cR+aj))) = uint8(cS)
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	aQ = cT - 1
	cU = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(cU) < uint32(aQ) {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ay - 1
	cV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if cV != 0 {
		goto p
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if cW == 0 {
		goto p
	}
	aR = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if aR != 0 {
		goto W
	}
X:
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+52))
	c1 = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+68)) = uint8(c2)
p:
	u = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if u != -1 {
		goto Y
	}
Z:
	h = *(*int32)(unsafe.Add(a, uint32(b)+32))
	J = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if J == -1 {
		goto aa
	}
	o = *(*int32)(unsafe.Add(a, uint32(h)+20))
	K = *(*int32)(unsafe.Add(a, uint32(h)+176))
	if K != -1 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(h)+176)) = o
	a3 = o + 5
	if a3 < 0 {
		goto ad
	}
	dg = *(*int32)(unsafe.Add(a, uint32(h)+300))
	dh = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(dh-o) <= 4 {
		goto ae
	}
	a4 = a3
af:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = a4
	dk = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dl = 151
	*(*uint8)(unsafe.Add(a, uint32(dk+o))) = uint8(dl)
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+184))
	dm = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(dm) < uint32(a5) {
		goto ag
	}
ah:
	dn = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(dn+o)+1)) = dg
	w = o
ai:
	a6 = w - J
	a7 = 0
	if base.B2i32(a6 < w)^base.B2i32(a7 < J) == a7 {
		goto aj
	}
f:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = b + 112
	m.StepsLeft = c
	return aa
w:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bL = 1
	*(*uint8)(unsafe.Add(a, uint32(bK)+74)) = uint8(bL)
	aa = 0
	goto c
x:
	m.StepsLeft = c - 1
	bN = Fn11124(m, r, 1, 128)
	a = m.M
	c = m.StepsLeft
	if bN != 0 {
		bO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		az = bO + 1
		goto y
	}
	aa = 0
	goto c
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ac
	goto A
b:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if ex == 0 {
		aa = l
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bI != 0 {
		goto ak
	}
al:
	eB = *(*int32)(unsafe.Add(a, uint32(b)+92))
	eC = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(eB))) = eC
	aa = l
	goto c
B:
	B = *(*int32)(unsafe.Add(a, uint32(d)+28))
	bW = *(*int32)(unsafe.Add(a, uint32(B)+140))
	bX = *(*int32)(unsafe.Add(a, uint32(B)+144))
	*(*int32)(unsafe.Add(a, uint32(bW+bX<<2))) = aA
	bY = *(*int32)(unsafe.Add(a, uint32(B)+144))
	*(*int32)(unsafe.Add(a, uint32(B)+144)) = bY + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	goto C
D:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
E:
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cc = 1
	*(*uint8)(unsafe.Add(a, uint32(cb)+74)) = uint8(cc)
	l = f
	goto b
F:
	m.StepsLeft = c - 1
	ce = Fn11124(m, r, 2, 128)
	a = m.M
	c = m.StepsLeft
	if ce == 0 {
		l = f
		goto b
	}
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aF = cf + 2
	goto G
H:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = af
	goto I
J:
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cl = 1
	*(*uint8)(unsafe.Add(a, uint32(ck)+74)) = uint8(cl)
	l = f
	goto b
K:
	m.StepsLeft = c - 1
	cn = Fn11124(m, r, 1, 128)
	a = m.M
	c = m.StepsLeft
	if cn == 0 {
		l = f
		goto b
	}
	co = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aH = co + 1
	goto L
M:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = ah
	goto N
a:
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b)+68)))
	if er == 0 {
		l = k
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(b)+64))
	if bH != 0 {
		goto am
	}
an:
	ev = *(*int32)(unsafe.Add(a, uint32(b)+52))
	ew = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(ev))) = ew
	l = k
	goto b
O:
	D = *(*int32)(unsafe.Add(a, uint32(e)+28))
	cx = *(*int32)(unsafe.Add(a, uint32(D)+140))
	cy = *(*int32)(unsafe.Add(a, uint32(D)+144))
	*(*int32)(unsafe.Add(a, uint32(cx+cy<<2))) = aK
	cz = *(*int32)(unsafe.Add(a, uint32(D)+144))
	*(*int32)(unsafe.Add(a, uint32(D)+144)) = cz + 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	goto P
Q:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cN = 1
	*(*uint8)(unsafe.Add(a, uint32(cM)+74)) = uint8(cN)
	k = f
	goto a
S:
	m.StepsLeft = c - 1
	cP = Fn11124(m, r, 1, 128)
	a = m.M
	c = m.StepsLeft
	if cP == 0 {
		k = f
		goto a
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aP = cQ + 1
	goto T
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = aQ
	goto V
W:
	F = *(*int32)(unsafe.Add(a, uint32(b)+60))
	cX = *(*int32)(unsafe.Add(a, uint32(F)+140))
	cY = *(*int32)(unsafe.Add(a, uint32(F)+144))
	*(*int32)(unsafe.Add(a, uint32(cX+cY<<2))) = aR
	cZ = *(*int32)(unsafe.Add(a, uint32(F)+144))
	*(*int32)(unsafe.Add(a, uint32(F)+144)) = cZ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 0
	goto X
Y:
	g = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if u == -1 {
		goto ao
	}
	n = *(*int32)(unsafe.Add(a, uint32(g)+20))
	G = *(*int32)(unsafe.Add(a, uint32(g)+176))
	if G != -1 {
		goto ap
	}
aq:
	*(*int32)(unsafe.Add(a, uint32(g)+176)) = n
	aT = n + 5
	if aT < 0 {
		goto ar
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g)+300))
	c6 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if uint32(c6-n) <= 4 {
		goto as
	}
	aU = aT
at:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = aU
	c9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	da = 151
	*(*uint8)(unsafe.Add(a, uint32(c9+n))) = uint8(da)
	aV = *(*int32)(unsafe.Add(a, uint32(g)+184))
	db = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(db) < uint32(aV) {
		goto au
	}
av:
	dc = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(dc+n)+1)) = c5
	v = n
aw:
	aW = v - u
	aX = 0
	if base.B2i32(aW < v)^base.B2i32(aX < u) == aX {
		goto ax
	}
g:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if al == 0 {
		k = f
		goto a
	}
	goto Z
ao:
	al = 1
	goto h
q:
	al = 0
	goto h
ap:
	aS = G + 5
	if aS < G {
		goto g
	}
	if n == aS {
		v = G
		goto aw
	}
	goto aq
ar:
	c3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	c4 = 1
	*(*uint8)(unsafe.Add(a, uint32(c3)+74)) = uint8(c4)
	goto q
as:
	m.StepsLeft = c - 1
	c7 = Fn2959(m, g+12, 5)
	a = m.M
	c = m.StepsLeft
	if c7 == 0 {
		goto q
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aU = c8 + 5
	goto at
au:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = aV
	goto av
ax:
	dd = *(*int32)(unsafe.Add(a, uint32(g)+16))
	H = u
	aY = aW
ay:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aZ = H + (dd + 1)
	ak = *(*int32)(unsafe.Add(a, uint32(aZ)))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = aY
	if ak == 0 {
		goto az
	}
	I = H + ak
	if base.B2i32(ak < 0) != base.B2i32(I < H) {
		goto g
	}
	a0 = v - I
	a1 = 0
	if base.B2i32(a0 < v)^base.B2i32(a1 < I) == a1 {
		H = I
		aY = a0
		goto ay
	}
	goto g
az:
	al = 1
	goto h
i:
	if an == 0 {
		k = f
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bc = ao + 1
	if bc < 0 {
		goto aA
	}
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ao == dr {
		goto aB
	}
	bd = bc
aC:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bd
	du = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dv = 164
	*(*uint8)(unsafe.Add(a, uint32(du+ao))) = uint8(dv)
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	O = dw - 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = O
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(dx) < uint32(O) {
		goto aD
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = -4294967294
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = dy
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+60))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dA
	be = 0
	m.StepsLeft = c - 1
	dB = Fn2995(m, b+8, be, be)
	a = m.M
	c = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(b)+12))
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dC = *(*int32)(unsafe.Add(a, uint32(x)+212))
	if uint32(ap) < uint32(dC) {
		goto aF
	}
aG:
	dH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+184)) = dH
	if dB == 0 {
		k = f
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = ay
	dI = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if dI != 0 {
		goto r
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+108)))
	if dJ == 0 {
		goto r
	}
	bi = *(*int32)(unsafe.Add(a, uint32(b)+104))
	if bi != 0 {
		goto aH
	}
aI:
	dN = *(*int32)(unsafe.Add(a, uint32(b)+92))
	dO = *(*int32)(unsafe.Add(a, uint32(b)+96))
	*(*int32)(unsafe.Add(a, uint32(dN))) = dO
	dP = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+108)) = uint8(dP)
r:
	y = *(*int32)(unsafe.Add(a, uint32(b)+76))
	if y != -1 {
		goto aJ
	}
aK:
	j = *(*int32)(unsafe.Add(a, uint32(b)+72))
	T = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if T == -1 {
		goto aL
	}
	q = *(*int32)(unsafe.Add(a, uint32(j)+20))
	U = *(*int32)(unsafe.Add(a, uint32(j)+176))
	if U != -1 {
		goto aM
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(j)+176)) = q
	bu = q + 5
	if bu < 0 {
		goto aO
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(j)+300))
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(d4-q) <= 4 {
		goto aP
	}
	bv = bu
aQ:
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bv
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d8 = 151
	*(*uint8)(unsafe.Add(a, uint32(d7+q))) = uint8(d8)
	bw = *(*int32)(unsafe.Add(a, uint32(j)+184))
	d9 = *(*int32)(unsafe.Add(a, uint32(j)+180))
	if uint32(d9) < uint32(bw) {
		goto aR
	}
aS:
	ea = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(ea+q)+1)) = d3
	A = q
aT:
	bx = A - T
	by = 0
	if base.B2i32(bx < A)^base.B2i32(by < T) == by {
		goto aU
	}
j:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	an = 1
	goto i
s:
	an = 0
	goto i
ab:
	a2 = K + 5
	if a2 < K {
		goto f
	}
	if o == a2 {
		w = K
		goto ai
	}
	goto ac
ad:
	de = *(*int32)(unsafe.Add(a, uint32(h)+4))
	df = 1
	*(*uint8)(unsafe.Add(a, uint32(de)+74)) = uint8(df)
	goto s
ae:
	m.StepsLeft = c - 1
	di = Fn2959(m, h+12, 5)
	a = m.M
	c = m.StepsLeft
	if di == 0 {
		goto s
	}
	dj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	a4 = dj + 5
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = a5
	goto ah
aj:
	do = *(*int32)(unsafe.Add(a, uint32(h)+16))
	L = J
	a8 = a6
aV:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a9 = L + (do + 1)
	am = *(*int32)(unsafe.Add(a, uint32(a9)))
	*(*int32)(unsafe.Add(a, uint32(a9))) = a8
	if am == 0 {
		goto aW
	}
	N = L + am
	if base.B2i32(am < 0) != base.B2i32(N < L) {
		goto f
	}
	ba = w - N
	bb = 0
	if base.B2i32(ba < w)^base.B2i32(bb < N) == bb {
		L = N
		a8 = ba
		goto aV
	}
	goto f
aW:
	an = 1
	goto i
aA:
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dq = 1
	*(*uint8)(unsafe.Add(a, uint32(dp)+74)) = uint8(dq)
	k = f
	goto a
aB:
	m.StepsLeft = c - 1
	ds = Fn11124(m, r, 1, 128)
	a = m.M
	c = m.StepsLeft
	if ds == 0 {
		k = f
		goto a
	}
	dt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bd = dt + 1
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = O
	goto aE
aF:
	bf = ap
	aq = ap<<4 | 8
aX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dD = *(*int32)(unsafe.Add(a, uint32(x)+208))
	bg = dD + aq
	dE = *(*int32)(unsafe.Add(a, uint32(x)+20))
	dF = *(*int32)(unsafe.Add(a, uint32(bg-4)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = dE - dF
	bh = bf + 1
	dG = *(*int32)(unsafe.Add(a, uint32(x)+212))
	if uint32(bh) < uint32(dG) {
		bf = bh
		aq = aq + 16
		goto aX
	}
	goto aG
aH:
	P = *(*int32)(unsafe.Add(a, uint32(b)+100))
	dK = *(*int32)(unsafe.Add(a, uint32(P)+140))
	dL = *(*int32)(unsafe.Add(a, uint32(P)+144))
	*(*int32)(unsafe.Add(a, uint32(dK+dL<<2))) = bi
	dM = *(*int32)(unsafe.Add(a, uint32(P)+144))
	*(*int32)(unsafe.Add(a, uint32(P)+144)) = dM + 1
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	goto aI
aJ:
	i = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if y == -1 {
		goto aY
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+20))
	Q = *(*int32)(unsafe.Add(a, uint32(i)+176))
	if Q != -1 {
		goto aZ
	}
a0:
	*(*int32)(unsafe.Add(a, uint32(i)+176)) = p
	bk = p + 5
	if bk < 0 {
		goto a1
	}
	dS = *(*int32)(unsafe.Add(a, uint32(i)+300))
	dT = *(*int32)(unsafe.Add(a, uint32(i)+24))
	if uint32(dT-p) <= 4 {
		goto a2
	}
	bl = bk
a3:
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = bl
	dW = *(*int32)(unsafe.Add(a, uint32(i)+16))
	dX = 151
	*(*uint8)(unsafe.Add(a, uint32(dW+p))) = uint8(dX)
	bm = *(*int32)(unsafe.Add(a, uint32(i)+184))
	dY = *(*int32)(unsafe.Add(a, uint32(i)+180))
	if uint32(dY) < uint32(bm) {
		goto a4
	}
a5:
	dZ = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(dZ+p)+1)) = dS
	z = p
a6:
	bn = z - y
	bo = 0
	if base.B2i32(bn < z)^base.B2i32(bo < y) == bo {
		goto a7
	}
k:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
l:
	if as == 0 {
		k = f
		goto a
	}
	goto aK
aY:
	as = 1
	goto l
t:
	as = 0
	goto l
aZ:
	bj = Q + 5
	if bj < Q {
		goto k
	}
	if p == bj {
		z = Q
		goto a6
	}
	goto a0
a1:
	dQ = *(*int32)(unsafe.Add(a, uint32(i)+4))
	dR = 1
	*(*uint8)(unsafe.Add(a, uint32(dQ)+74)) = uint8(dR)
	goto t
a2:
	m.StepsLeft = c - 1
	dU = Fn2959(m, i+12, 5)
	a = m.M
	c = m.StepsLeft
	if dU == 0 {
		goto t
	}
	dV = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bl = dV + 5
	goto a3
a4:
	*(*int32)(unsafe.Add(a, uint32(i)+180)) = bm
	goto a5
a7:
	d0 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	R = y
	bp = bn
a8:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bq = R + (d0 + 1)
	ar = *(*int32)(unsafe.Add(a, uint32(bq)))
	*(*int32)(unsafe.Add(a, uint32(bq))) = bp
	if ar == 0 {
		goto a9
	}
	S = R + ar
	if base.B2i32(ar < 0) != base.B2i32(S < R) {
		goto k
	}
	br = z - S
	bs = 0
	if base.B2i32(br < z)^base.B2i32(bs < S) == bs {
		R = S
		bp = br
		goto a8
	}
	goto k
a9:
	as = 1
	goto l
m:
	if au == 0 {
		k = f
		goto a
	}
	ec = 226
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bD = X + 1
	if bD < 0 {
		goto ba
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if X == ef {
		goto bb
	}
	bE = bD
bc:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bE
	ei = 25498768
	ej = int32(*(*uint8)(unsafe.Add(a, _consts[12])))
	if ej&1 != 0 {
		goto bd
	}
be:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(el+X))) = uint8(ec)
	bF = int32(*(*int8)(unsafe.Add(a, _consts[13])))
	if 0 <= bF {
		bG = bF
		goto bf
	}
	em = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	en = int32(*(*uint16)(unsafe.Add(a, uint32(em+X)+1)))
	bG = en + 2
bf:
	eo = int32(*(*int8)(unsafe.Add(a, _consts[14])))
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	av = eo + (ep - bG)
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = av
	eq = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(eq) < uint32(av) {
		goto bg
	}
bh:
	aw = 1
u:
	k = aw
	goto a
aL:
	au = 1
	goto m
v:
	au = 0
	goto m
aM:
	bt = U + 5
	if bt < U {
		goto j
	}
	if q == bt {
		A = U
		goto aT
	}
	goto aN
aO:
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	d2 = 1
	*(*uint8)(unsafe.Add(a, uint32(d1)+74)) = uint8(d2)
	goto v
aP:
	m.StepsLeft = c - 1
	d5 = Fn2959(m, j+12, 5)
	a = m.M
	c = m.StepsLeft
	if d5 == 0 {
		goto v
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	bv = d6 + 5
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(j)+180)) = bw
	goto aS
aU:
	eb = *(*int32)(unsafe.Add(a, uint32(j)+16))
	V = T
	bz = bx
bi:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bA = V + (eb + 1)
	at = *(*int32)(unsafe.Add(a, uint32(bA)))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bz
	if at == 0 {
		goto bj
	}
	W = V + at
	if base.B2i32(at < 0) != base.B2i32(W < V) {
		goto j
	}
	bB = A - W
	bC = 0
	if base.B2i32(bB < A)^base.B2i32(bC < W) == bC {
		V = W
		bz = bB
		goto bi
	}
	goto j
bj:
	au = 1
	goto m
ba:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ee = 1
	*(*uint8)(unsafe.Add(a, uint32(ed)+74)) = uint8(ee)
	aw = 0
	goto u
bb:
	m.StepsLeft = c - 1
	eg = Fn2959(m, l0+12, 1)
	a = m.M
	c = m.StepsLeft
	if eg != 0 {
		eh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		bE = eh + 1
		goto bc
	}
	aw = 0
	goto u
bd:
	ek = *(*int32)(unsafe.Add(a, uint32(l0)+300))
	*(*int32)(unsafe.Add(a, uint32(l0)+300)) = ek + 1
	goto be
bg:
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = av
	goto bh
am:
	Y = *(*int32)(unsafe.Add(a, uint32(b)+60))
	es = *(*int32)(unsafe.Add(a, uint32(Y)+140))
	et = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	*(*int32)(unsafe.Add(a, uint32(es+et<<2))) = bH
	eu = *(*int32)(unsafe.Add(a, uint32(Y)+144))
	*(*int32)(unsafe.Add(a, uint32(Y)+144)) = eu + 1
	goto an
ak:
	Z = *(*int32)(unsafe.Add(a, uint32(b)+100))
	ey = *(*int32)(unsafe.Add(a, uint32(Z)+140))
	ez = *(*int32)(unsafe.Add(a, uint32(Z)+144))
	*(*int32)(unsafe.Add(a, uint32(ey+ez<<2))) = bI
	eA = *(*int32)(unsafe.Add(a, uint32(Z)+144))
	*(*int32)(unsafe.Add(a, uint32(Z)+144)) = eA + 1
	goto al
}
func Fn3264(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cr, c, B, C, j, g, ba, cs, ct, bb, bc, bd, be, s, cu, bf int32
	var U, cv, k, V, d, bg, bh, q, bi, cw, W, X, Y, D, bj, bk int32
	var bl, Z, bm, bn, aa, bo, bp, E, ab, ac, bq, F, e, cx, br, t int32
	var ad, ae, u, af, v, cy, f, G, bs, ag, H, ah, cz, I, bt, cA int32
	var cB, cC, bu, cD, bv, cE, cF, cG, cH, bw, bx, by, ai, cI, y, J int32
	var K, bz, aj, cJ, w, bA, bB, ak, cK, bC, cL, al, bD, cM, bE, am int32
	var cN, bF, bG, bH, bI, an, cO, bJ, cP, bK, bL, bM, r, cQ, bN, cR int32
	var bO, cS, cT, ao, L, bP, bQ, bR, z, bS, ap, cU, aq, ar, cV, cW int32
	var cX, cY, cZ, c0, c1, c2, N, as, c3, c4, at, bT, au, x, bU, c5 int32
	var bV, bW, bX, bY, av, aw, bZ, b0, ax, l, h, b1, ay, b2, O, az int32
	var aA, aB, c6, n, aC, b3, b4, b5, aD, aE, b6, b7, aF, aG, b8, aH int32
	var aI, b9, P, aJ, aK, aL, ca, c7, c8, c9, da, cb, db, dc, aM, aN int32
	var Q, aO, R, aP, aQ, cc, cd, aR, o, i, ce, aS, cf, S, aT, aU int32
	var aV, dd, p, aW, cg, ch, ci, aX, aY, cj, ck, aZ, a0, cl, a1, a2 int32
	var cm, T, a3, a4, a5, cn, de, df, dg, dh, co, di, dj, a6, a7, a8 int32
	var cp, A, cq, a9 int32
	_ = cw
	cr = m.G0
	c = cr - 96
	m.G0 = c
	B = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	j = B + (l2 - C)
	if l2 == C {
		k = j
		goto c
	}
	g = j
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 59 < uint32(j-g) {
		k = g
		goto c
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(g-1))))
	switch ba - 10 {
	case 0, 3:
		k = g
		goto c
	default:
	}
	if ba&254 != 168 {
		goto o
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(g-2))))
	if cs != 128 {
		goto o
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(g-3))))
	if ct == 226 {
		k = g
		goto c
	}
o:
	bb = g
	bc = l2 + B - C - g
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = 1
	be = bc + bd
	s = bb - bd
	cu = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if cu < -64 {
		bb = s
		bc = be
		goto A
	}
	if 61 <= uint32(be) {
		goto B
	}
	if uint32(B) < uint32(s) {
		g = s
		goto z
	}
	k = s
c:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(V) <= uint32(j) {
		e = j
		goto a
	}
	d = j
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = d - j
	if 59 < uint32(bg) {
		e = d
		goto a
	}
	bh = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	q = bh & 255
	if 0 <= bh {
		goto D
	}
	bi = 0
	cw = base.B2i32(q&224 == 192)
	if q&224 == 192 {
		goto E
	}
	if q&240 == 224 {
		goto F
	}
	if q&248 != 240 {
		e = d
		goto a
	}
	W = 7
	X = 65536
	Y = bi
	D = 3
p:
	if V-(d+1) < D {
		e = d
		goto a
	}
	bj = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	if -65 < bj {
		e = d
		goto a
	}
	bk = q & W
	bl = bk << 6
	Z = bl | bj&63
	if q&224 == 192 {
		goto G
	}
	bm = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	if -65 < bm {
		e = d
		goto a
	}
	bn = Z << 6
	aa = bn | bm&63
	if Y != 0 {
		goto H
	}
	bo = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	if -65 < bo {
		e = d
		goto a
	}
	bp = aa << 6
	E = bp | bo&63
	ab = aa
	ac = bp
q:
	if base.B2i32(ab&32736 == 864)|base.B2i32(1114111 < uint32(ac))|(base.B2i32(E&2097150 == 8232)|base.B2i32(uint32(E) < uint32(X))) != 0 {
		e = d
		goto a
	}
	bq = D + 1
	if 60 < uint32(bq+bg) {
		e = d
		goto a
	}
	F = bq + d
I:
	if uint32(F) < uint32(V) {
		d = F
		goto C
	}
	e = F
a:
	if k == e {
		a9 = 1
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(c))) = cx
	br = 16
	t = c + br
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	ad = 0
	ae = l2 - j + k
	u = B + (ae - C)
	af = e - k
	v = u + af
	cy = m.G0
	f = cy - br
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = v
	if uint32(u) < uint32(v) {
		goto J
	}
K:
	by = 1
L:
	m.G0 = f + 16
	if by == 0 {
		A = ad
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cI == ai {
		goto M
	}
	bN = ai
N:
	cR = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bO = 1
	cS = 0
	*(*uint16)(unsafe.Add(a, uint32(cR+bN<<(uint(bO)%32)))) = uint16(cS)
	cT = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = cT + bO
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ao
	L = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if t != L {
		goto O
	}
	bP = 0
	if ao < bP {
		x = bP
		goto d
	}
	bQ = L
	bR = ao
P:
	z = bR << 1
	m.StepsLeft = b - 1
	bS = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto Q
	}
	at = bS
	bT = bQ
	au = z
R:
	if au != 0 {
		goto S
	}
T:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	x = at
d:
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = x
	if bU != 0 {
		goto U
	}
	bV = x
V:
	if bV == 0 {
		goto W
	}
	bW = l2 - ae
	if af == ai {
		goto X
	}
	bX = u + bW
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bX
	bY = 0
	if l2 != ae {
		goto Y
	}
	aO = u
	R = bY
Z:
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = R
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = v
	if uint32(aO) < uint32(v) {
		goto aa
	}
	cp = R
ab:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = cp
ac:
	A = 1
g:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if cq == t {
		a9 = A
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, cq)
	a = m.M
	b = m.StepsLeft
	a9 = A
r:
	m.G0 = c + 96
	m.StepsLeft = b
	return a9
B:
	bf = s
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	U = bf + 1
	cv = int32(*(*int8)(unsafe.Add(a, uint32(U))))
	if cv < -64 {
		bf = U
		goto ad
	}
	k = U
	goto c
D:
	switch q - 10 {
	case 0, 3:
		e = d
		goto a
	default:
	}
	F = d + 1
	goto I
E:
	W = 31
	X = 128
	Y = bi
	D = 1
	goto p
F:
	W = 15
	X = 2048
	Y = 1
	D = 2
	goto p
G:
	E = Z
	ab = bk
	ac = bl
	goto q
H:
	E = aa
	ab = Z
	ac = bn
	goto q
ae:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
J:
	G = u
	bs = v
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = G + 1
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ag
	H = int32(*(*int8)(unsafe.Add(a, uint32(G))))
	if 0 <= H {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn3266(m, f, H, f+12, f+8)
	a = m.M
	b = m.StepsLeft
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if cF == 0 {
		goto ai
	}
	cG = *(*int32)(unsafe.Add(a, uint32(f)))
	m.StepsLeft = b - 1
	cH = Fn3267(m, c, cG)
	a = m.M
	b = m.StepsLeft
	if cH != 0 {
		goto s
	}
aj:
	by = 0
	goto L
s:
	bw = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(bw) < uint32(bx) {
		G = bw
		bs = bx
		goto ag
	}
	goto K
ai:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	if H != 13 {
		I = H
		goto h
	}
	ah = 10
	if uint32(bs) <= uint32(ag) {
		I = ah
		goto h
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if cz != 10 {
		I = ah
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = G + 2
	I = ah
h:
	bt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cA = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bt == cA {
		goto ak
	}
	bu = bt
al:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bv = 1
	*(*uint16)(unsafe.Add(a, uint32(cD+bu<<(uint(bv)%32)))) = uint16(I)
	cE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cE + bv
	goto s
ak:
	m.StepsLeft = b - 1
	cB = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		goto aj
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bu = cC
	goto al
M:
	y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if y == c+16 {
		goto am
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if J == 0 {
		goto an
	}
	if 536870911 < uint32(J) {
		goto ao
	}
	K = 1
	bz = J << 2
	w = J<<(uint(K)%32) | base.B2i32(uint32(K) < uint32(K<<(uint(0-base.I32_clz(bz-K))%32)-bz))
t:
	if c+16 == y {
		goto ap
	}
	bG = 1
	bH = w << (uint(bG) % 32)
	m.StepsLeft = b - 1
	bI = Fn1064(m, y, bH)
	a = m.M
	b = m.StepsLeft
	if bI != 0 {
		bL = bI
		goto u
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)))
	if an&1 == 0 {
		goto aq
	}
	bJ = an & -2
	cP = *(*int32)(unsafe.Add(a, uint32(bJ)+112))
	m.StepsLeft = b - 1
	bK = Fn5610(m, cP, 2, bH, y, bJ)
	a = m.M
	b = m.StepsLeft
	if bK != 0 {
		bL = bK
		goto u
	}
	r = 0
b:
	if r == 0 {
		A = ad
		goto g
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bN = cQ
	goto N
ao:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if aj&1 != 0 {
		goto ar
	}
	cJ = 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+74)) = uint8(cJ)
	r = 0
	goto b
am:
	w = 64
	goto t
an:
	w = 1
	goto t
ar:
	m.StepsLeft = b - 1
	Fn6732(m, aj&-2)
	a = m.M
	b = m.StepsLeft
	r = 0
	goto b
v:
	r = bM
	goto b
ap:
	bA = w << 1
	m.StepsLeft = b - 1
	bB = Fn1061(m, bA)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		goto as
	}
	bE = y
	am = bB
at:
	cN = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bF = cN << 1
	if bF != 0 {
		goto au
	}
av:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	r = 1
	goto b
as:
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	if ak&1 == 0 {
		goto aw
	}
	bC = ak & -2
	cL = *(*int32)(unsafe.Add(a, uint32(bC)+112))
	al = 0
	m.StepsLeft = b - 1
	bD = Fn5610(m, cL, al, bA, al, bC)
	a = m.M
	b = m.StepsLeft
	if bD == al {
		bM = 0
		goto v
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bE = cM
	am = bD
	goto at
aw:
	cK = 1
	*(*uint8)(unsafe.Add(a, uint32(ak)+73)) = uint8(cK)
	r = 0
	goto b
au:
	base.MemoryCopy(m, am, bE, bF)
	goto av
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bL
	bM = bG
	goto v
aq:
	cO = 1
	*(*uint8)(unsafe.Add(a, uint32(an)+73)) = uint8(cO)
	r = 0
	goto b
O:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = 137438953472
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	if L == 0 {
		bQ = t
		bR = ad
		goto P
	}
	x = L
	goto d
Q:
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	if ap&1 == 0 {
		goto ax
	}
	aq = 0
	ar = ap & -2
	cV = *(*int32)(unsafe.Add(a, uint32(ar)+112))
	cW = m.G1
	cX = *(*int32)(unsafe.Add(a, uint32(cW+172)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)+112))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+968))
	if cZ != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3511(m, cV+832)
	a = m.M
	b = m.StepsLeft
	switch aq {
	case 0:
		goto ay
	case 1:
		goto az
	case 2:
		goto aA
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cU = 1
	*(*uint8)(unsafe.Add(a, uint32(ap)+73)) = uint8(cU)
	x = 0
	goto d
aB:
	if as == 0 {
		x = aq
		goto d
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	at = as
	bT = c4
	au = c3 << 1
	goto R
w:
	goto aB
i:
	as = 0
	goto w
j:
	if N != 0 {
		as = N
		goto w
	}
	if ar == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6684(m, ar)
	a = m.M
	b = m.StepsLeft
	goto i
ay:
	m.StepsLeft = b - 1
	c2 = Fn1061(m, z)
	a = m.M
	b = m.StepsLeft
	N = c2
	goto j
aA:
	m.StepsLeft = b - 1
	c1 = Fn1064(m, aq, z)
	a = m.M
	b = m.StepsLeft
	N = c1
	goto j
az:
	m.StepsLeft = b - 1
	c0 = Fn1063(m, z, 1)
	a = m.M
	b = m.StepsLeft
	N = c0
	goto j
S:
	base.MemoryCopy(m, at, bT, au)
	goto T
U:
	m.StepsLeft = b - 1
	Fn1062(m, bU)
	a = m.M
	b = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	bV = c5
	goto V
W:
	A = 0
	goto g
X:
	*(*int32)(unsafe.Add(a, uint32(l1)+16)) = af
	*(*int32)(unsafe.Add(a, uint32(l1)+20)) = bW
	goto ac
Y:
	av = u
	aw = bY
	bZ = bX
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = av + 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = b0
	ax = int32(*(*int8)(unsafe.Add(a, uint32(av))))
	if 0 <= ax {
		goto aD
	}
	l = c + 84
	h = c + 80
	b1 = 0
	ay = ax & 255
	b2 = ax & 224
	if b2 == 192 {
		goto aE
	}
	if ay&240 == 224 {
		goto aF
	}
	if ay&248 != 240 {
		goto aG
	}
	O = 3
	az = 65536
	aA = b1
	aB = 7
x:
	c6 = *(*int32)(unsafe.Add(a, uint32(c+92)))
	n = *(*int32)(unsafe.Add(a, uint32(h)))
	if O <= c6-n {
		goto aH
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = n - 1
e:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if c9 == 0 {
		goto af
	}
	da = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(da-65536) < 1048576 {
		goto aI
	}
	cb = 1
aJ:
	db = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dc = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aM = cb + aw
	aN = db
	Q = dc
aK:
	if uint32(Q) < uint32(aN) {
		av = Q
		aw = aM
		bZ = aN
		goto aC
	}
	aO = Q
	R = aM
	goto Z
aD:
	aM = aw + 1
	aN = bZ
	Q = b0
	goto aK
aL:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = aL + (O ^ -1)
	goto e
aG:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	c8 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = c8 - 1
	goto e
aE:
	O = 1
	az = 128
	aA = b1
	aB = 31
	goto x
aF:
	O = 2
	az = 2048
	aA = 1
	aB = 15
	goto x
k:
	if base.B2i32(base.B2i32(aK&32736 != 864)&base.B2i32(uint32(aJ) <= 1114111) == 0)|base.B2i32(uint32(P) < uint32(az)) != 0 {
		goto aL
	}
	ca = 0
	*(*uint16)(unsafe.Add(a, uint32(l)+5)) = uint16(ca)
	c7 = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+4)) = uint8(c7)
	*(*int32)(unsafe.Add(a, uint32(l))) = P
	*(*uint8)(unsafe.Add(a, uint32(l)+7)) = uint8(ca)
	goto e
aM:
	b9 = aF << 6
	P = b9 | b8&63
	aJ = b9
	aK = aF
	aL = aG
	goto k
l:
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	*(*int32)(unsafe.Add(a, uint32(h))) = aI + aH
	goto e
aN:
	b4 = ay & aB
	b5 = b4 << 6
	aD = b5 | b3&63
	if b2 == 192 {
		goto aO
	}
	aE = n + 2
	*(*int32)(unsafe.Add(a, uint32(h))) = aE
	b6 = int32(*(*int8)(unsafe.Add(a, uint32(n)+1)))
	if -65 < b6 {
		aH = aE
		aI = -3
		goto l
	}
	b7 = aD << 6
	aF = b7 | b6&63
	if aA != 0 {
		goto aP
	}
	aG = n + 3
	*(*int32)(unsafe.Add(a, uint32(h))) = aG
	b8 = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	if b8 <= -65 {
		goto aM
	}
	aH = aG
	aI = -4
	goto l
aH:
	aC = n + 1
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	b3 = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	if b3 < -64 {
		goto aN
	}
	aH = aC
	aI = -2
	goto l
aO:
	P = aD
	aJ = b5
	aK = b4
	aL = aC
	goto k
aP:
	P = aF
	aJ = b7
	aK = aD
	aL = aE
	goto k
aI:
	cb = 2
	goto aJ
aa:
	aP = aO
	aQ = R
	cc = v
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = aP + 1
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cd
	aR = int32(*(*int8)(unsafe.Add(a, uint32(aP))))
	if 0 <= aR {
		goto aR
	}
	o = c + 84
	i = c + 80
	ce = 0
	aS = aR & 255
	cf = aR & 224
	if cf == 192 {
		goto aS
	}
	if aS&240 == 224 {
		goto aT
	}
	if aS&248 != 240 {
		goto aU
	}
	S = 3
	aT = 65536
	aU = ce
	aV = 7
y:
	dd = *(*int32)(unsafe.Add(a, uint32(c+92)))
	p = *(*int32)(unsafe.Add(a, uint32(i)))
	if S <= dd-p {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = p - 1
f:
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+88)))
	if dg == 0 {
		goto ae
	}
	dh = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if uint32(dh-65536) < 1048576 {
		goto aW
	}
	co = 1
aX:
	di = *(*int32)(unsafe.Add(a, uint32(c)+92))
	dj = *(*int32)(unsafe.Add(a, uint32(c)+80))
	a6 = co + aQ
	a7 = di
	a8 = dj
aY:
	if uint32(a8) < uint32(a7) {
		aP = a8
		aQ = a6
		cc = a7
		goto aQ
	}
	cp = a6
	goto ab
aR:
	a6 = aQ + 1
	a7 = cc
	a8 = cd
	goto aY
aZ:
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = a5 + (S ^ -1)
	goto f
aU:
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	df = *(*int32)(unsafe.Add(a, uint32(i)))
	*(*int32)(unsafe.Add(a, uint32(i))) = df - 1
	goto f
aS:
	S = 1
	aT = 128
	aU = ce
	aV = 31
	goto y
aT:
	S = 2
	aT = 2048
	aU = 1
	aV = 15
	goto y
m:
	if base.B2i32(base.B2i32(a4&32736 != 864)&base.B2i32(uint32(a3) <= 1114111) == 0)|base.B2i32(uint32(T) < uint32(aT)) != 0 {
		goto aZ
	}
	cn = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+5)) = uint16(cn)
	de = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(de)
	*(*int32)(unsafe.Add(a, uint32(o))) = T
	*(*uint8)(unsafe.Add(a, uint32(o)+7)) = uint8(cn)
	goto f
a0:
	cm = aZ << 6
	T = cm | cl&63
	a3 = cm
	a4 = aZ
	a5 = a0
	goto m
n:
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = a2 + a1
	goto f
a1:
	ch = aS & aV
	ci = ch << 6
	aX = ci | cg&63
	if cf == 192 {
		goto a2
	}
	aY = p + 2
	*(*int32)(unsafe.Add(a, uint32(i))) = aY
	cj = int32(*(*int8)(unsafe.Add(a, uint32(p)+1)))
	if -65 < cj {
		a1 = aY
		a2 = -3
		goto n
	}
	ck = aX << 6
	aZ = ck | cj&63
	if aU != 0 {
		goto a3
	}
	a0 = p + 3
	*(*int32)(unsafe.Add(a, uint32(i))) = a0
	cl = int32(*(*int8)(unsafe.Add(a, uint32(p)+2)))
	if cl <= -65 {
		goto a0
	}
	a1 = a0
	a2 = -4
	goto n
aV:
	aW = p + 1
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	cg = int32(*(*int8)(unsafe.Add(a, uint32(p))))
	if cg < -64 {
		goto a1
	}
	a1 = aW
	a2 = -2
	goto n
a2:
	T = aX
	a3 = ci
	a4 = ch
	a5 = aW
	goto m
a3:
	T = aZ
	a3 = ck
	a4 = aX
	a5 = aY
	goto m
aW:
	co = 2
	goto aX
}
func Fn3458(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cg, H, z, ch, I, aE, A, n, ci, cj, ck, cl, aF, aG, cm, aH int32
	var aI, R, o, cn, co, S, cp, cq, cr, aJ, aK, cs, T, ct, cu, cv int32
	var aL, J, cw, aM, U, aN, V, aO, W, aP, cx, aQ, aR, aS, aT, h int32
	var cy, q, cz, cA, cB, cC, cD, cE, cF, aU, cG, cH, cI, cJ, cK, X int32
	var cL, cM, u, B, i, cN, cO, cP, cQ, aV, aW, cR, aX, aY, Y, p int32
	var cS, cT, Z, cU, cV, cW, aZ, a0, cX, aa, cY, cZ, c0, a1, K, c1 int32
	var a2, ab, a3, ac, a4, ad, a5, c2, a6, a7, a8, a9, j, c3, r, c4 int32
	var c5, c6, c7, c8, c9, da, ba, db, dc, dd, de, df, ae, dg, dh, L int32
	var di, bb, bc, dj, dk, dl, dm, dn, do, af, N, s, dp, dq, dr, ds int32
	var bd, be, dt, bf, bg, ag, g, bh, bi, c, k, bj, t, bk, bl, bm int32
	var bn, bo, bp, bq, br, C, ah, bs, bt, bu, du, bv, bw, D, e, bx int32
	var by, bz, bA, ai, bB, aj, bC, ak, bD, bE, bF, al, bG, bH, bI, am int32
	var bJ, an, ao, bK, dv, bL, l, dw, v, bM, E, dx, dy, ap, bN, aq int32
	var ar, dz, F, w, bO, as, dA, dB, dC, dD, dE, dF, dG, dH, dI, at int32
	var bP, f, dJ, dK, dL, G, bQ, au, bR, O, bS, bT, bU, bV, av, bW int32
	var bX, bY, dM, bZ, b0, b1, b2, b3, aw, ax, ay, b4, dN, b5, b6, b7 int32
	var az, aA, b8, dO, dP, b9, ca, dQ, dR, P, dS, cb, dT, dU, x int32
	var cc, cd, d, aB, dV, Q, y, aC, aD, dW, ce, cf int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ci, cj, ck, cw, cG, cL, cN, cO, cP, c1, db, dg, dp, dq, dr, dS
	_ = dU
	cg = m.G0
	H = cg - 16
	m.G0 = H
	z = 2
	if 1073741824 < uint32(l1) {
		x = z
		goto c
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if l2 == 0 {
		goto r
	}
	cd = base.I64_extend_i32_u(l1) * 28
	if base.I32_wrap_i64(int64(uint64(cd)>>32)) != 0 {
		x = z
		goto c
	}
	u = base.I32_wrap_i64(cd)
	m.StepsLeft = b - 1
	B = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	if B != 0 {
		goto s
	}
	L = 0
	di = m.G1
	bb = *(*int32)(unsafe.Add(a, uint32(di+172)))
	bc = *(*int32)(unsafe.Add(a, uint32(i)))
	dj = *(*int32)(unsafe.Add(a, uint32(bc)+68))
	if bb != dj {
		af = L
		goto d
	}
	dk = *(*int32)(unsafe.Add(a, uint32(bb)+112))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+968))
	if dl != 0 {
		af = L
		goto d
	}
	m.StepsLeft = b - 1
	Fn3511(m, bc+832)
	a = m.M
	b = m.StepsLeft
	switch L {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = H + 16
	m.StepsLeft = b
	return x
b:
	if l1 == 0 {
		goto j
	}
	bh = l1 & 7
	bi = g + l1<<2
	if uint32(l1) < 8 {
		goto w
	}
	c = bi
	k = g
	bj = l1 & 2147483640
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = t
	d = 0
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = d
	*(*int64)(unsafe.Add(a, uint32(c))) = d
	*(*int32)(unsafe.Add(a, uint32(k+4))) = t
	*(*int64)(unsafe.Add(a, uint32(c+40))) = d
	bk = 32
	*(*int64)(unsafe.Add(a, uint32(c+bk))) = d
	bl = 24
	*(*int64)(unsafe.Add(a, uint32(c+bl))) = d
	bm = 8
	*(*int32)(unsafe.Add(a, uint32(k+bm))) = t
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = d
	*(*int64)(unsafe.Add(a, uint32(c+56))) = d
	*(*int64)(unsafe.Add(a, uint32(c+48))) = d
	*(*int32)(unsafe.Add(a, uint32(k+12))) = t
	*(*int64)(unsafe.Add(a, uint32(c+88))) = d
	*(*int64)(unsafe.Add(a, uint32(c+80))) = d
	*(*int64)(unsafe.Add(a, uint32(c+72))) = d
	*(*int32)(unsafe.Add(a, uint32(k+16))) = t
	*(*int64)(unsafe.Add(a, uint32(c+112))) = d
	*(*int64)(unsafe.Add(a, uint32(c+104))) = d
	*(*int64)(unsafe.Add(a, uint32(c+96))) = d
	*(*int32)(unsafe.Add(a, uint32(k+20))) = t
	*(*int64)(unsafe.Add(a, uint32(c+136))) = d
	*(*int64)(unsafe.Add(a, uint32(c+128))) = d
	*(*int64)(unsafe.Add(a, uint32(c+120))) = d
	*(*int32)(unsafe.Add(a, uint32(k+bl))) = t
	*(*int64)(unsafe.Add(a, uint32(c+160))) = d
	*(*int64)(unsafe.Add(a, uint32(c+152))) = d
	*(*int64)(unsafe.Add(a, uint32(c+144))) = d
	*(*int32)(unsafe.Add(a, uint32(k+28))) = t
	*(*int64)(unsafe.Add(a, uint32(c+184))) = d
	*(*int64)(unsafe.Add(a, uint32(c+176))) = d
	*(*int64)(unsafe.Add(a, uint32(c+168))) = d
	bn = k + bk
	bo = c + 192
	bp = bj - bm
	if bp != 0 {
		c = bo
		k = bn
		bj = bp
		goto x
	}
	if bh == 0 {
		goto j
	}
	bq = bo
	br = bn
y:
	C = bq
	ah = br
	bs = bh
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ah))) = 0
	aB = 0
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = aB
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = aB
	*(*int64)(unsafe.Add(a, uint32(C))) = aB
	bt = bs - 1
	if bt != 0 {
		C = C + 24
		ah = ah + 4
		bs = bt
		goto z
	}
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = g
	if uint32(l1) < 2 {
		goto A
	}
	bu = base.I32_clz(l1 - 1)
B:
	dV = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_extend_i32_u(bu) | dV&-256 + 256
	if I != 0 {
		goto C
	}
D:
	x = 1
	goto c
r:
	cc = base.I64_extend_i32_u(l1) * 28
	if base.I32_wrap_i64(int64(uint64(cc)>>32)) != 0 {
		x = z
		goto c
	}
	aE = base.I32_wrap_i64(cc)
	m.StepsLeft = b - 1
	A = Fn1061(m, aE)
	a = m.M
	b = m.StepsLeft
	if A == 0 {
		x = z
		goto c
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)))
	ci = 48
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	ck = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(n)+48)), base.Ui32(aE)))
	cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	aF = *(*int32)(unsafe.Add(a, uint32(n)+60))
	if uint32(cl) < uint32(aF) {
		g = A
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(n)))
	cm = *(*int32)(unsafe.Add(a, uint32(aG)+968))
	if cm != 0 {
		g = A
		goto b
	}
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+48))))
	aI = *(*int32)(unsafe.Add(a, uint32(n)+68))
	if aI == -1 {
		goto E
	}
	R = aI
F:
	if uint32(aH) < uint32(R) {
		g = A
		goto b
	}
	o = aG + 832
	cn = 5
	co = m.G1
	S = *(*int32)(unsafe.Add(a, uint32(co+172)))
	cp = *(*int32)(unsafe.Add(a, uint32(S)+112))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+968))
	if cq != 0 {
		goto e
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	aJ = 0
	*(*uint16)(unsafe.Add(a, uint32(o)+2349)) = uint16(aJ)
	aK = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+2348)) = uint8(aK)
	*(*uint8)(unsafe.Add(a, uint32(o)+2351)) = uint8(aJ)
	*(*int64)(unsafe.Add(a, uint32(o)+2340)) = base.I64_extend_i32_u(aH) | base.I64_extend_i32_u(R)<<32
	if cr == aK {
		goto G
	}
	cI = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+2316)) = uint8(cI)
	cJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+3196))))
	if cJ != 99 {
		goto e
	}
H:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(o)+3196)), uint32(cn))
	cK = *(*int32)(unsafe.Add(a, uint32(o)))
	X = *(*int32)(unsafe.Add(a, uint32(cK)+68))
	cL = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(X)+1260)), base.Ui32(int32(2))))
	cM = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(X)+1276)), uint32(cM))
	m.StepsLeft = b - 1
	Fn7353(m, X)
	a = m.M
	b = m.StepsLeft
e:
	g = A
	goto b
E:
	R = aF
	goto F
G:
	cs = *(*int32)(unsafe.Add(a, uint32(o)))
	T = *(*int32)(unsafe.Add(a, uint32(cs)+68))
	if T != S {
		goto k
	}
	ct = *(*int32)(unsafe.Add(a, uint32(S)+112))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+968))
	if cu&-2 == 2 {
		goto k
	}
	cv = *(*int32)(unsafe.Add(a, uint32(T)+112))
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(cv)+3668)) = uint8(aL)
	J = *(*int32)(unsafe.Add(a, uint32(T)+112))
	cw = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(J)+4020)), base.Ui32(aL)))
	aM = *(*int32)(unsafe.Add(a, uint32(J)+944))
	if aM == 0 {
		goto l
	}
	U = *(*int32)(unsafe.Add(a, uint32(J)+940))
	aN = aM << 2
	V = aN - 4
	aO = 28
	if V&aO != aO {
		goto I
	}
	aT = U
J:
	if uint32(V) < 28 {
		goto l
	}
	h = aT
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(h)))
	q = 1
	*(*uint8)(unsafe.Add(a, uint32(cy)+2316)) = uint8(q)
	cz = *(*int32)(unsafe.Add(a, uint32(h+4)))
	*(*uint8)(unsafe.Add(a, uint32(cz)+2316)) = uint8(q)
	cA = *(*int32)(unsafe.Add(a, uint32(h+8)))
	*(*uint8)(unsafe.Add(a, uint32(cA)+2316)) = uint8(q)
	cB = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*uint8)(unsafe.Add(a, uint32(cB)+2316)) = uint8(q)
	cC = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*uint8)(unsafe.Add(a, uint32(cC)+2316)) = uint8(q)
	cD = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*uint8)(unsafe.Add(a, uint32(cD)+2316)) = uint8(q)
	cE = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*uint8)(unsafe.Add(a, uint32(cE)+2316)) = uint8(q)
	cF = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*uint8)(unsafe.Add(a, uint32(cF)+2316)) = uint8(q)
	aU = h + 32
	if aU != U+aN {
		h = aU
		goto K
	}
l:
	cG = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(J)+4020)), base.Ui32(int32(1))))
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+3196))))
	if cH == 99 {
		goto H
	}
	goto e
k:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
I:
	W = U
	aP = 0 - (int32(uint32(V)>>2)+1)&7
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cx = *(*int32)(unsafe.Add(a, uint32(W)))
	aQ = 1
	*(*uint8)(unsafe.Add(a, uint32(cx)+2316)) = uint8(aQ)
	aR = W + 4
	aS = aP + aQ
	if aS != 0 {
		W = aR
		aP = aS
		goto L
	}
	aT = aR
	goto J
s:
	cN = 48
	cO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	cP = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(i)+48)), base.Ui32(u)))
	cQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	aV = *(*int32)(unsafe.Add(a, uint32(i)+60))
	if uint32(cQ) < uint32(aV) {
		g = B
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)))
	cR = *(*int32)(unsafe.Add(a, uint32(aW)+968))
	if cR != 0 {
		g = B
		goto b
	}
	aX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i)+48))))
	aY = *(*int32)(unsafe.Add(a, uint32(i)+68))
	if aY == -1 {
		goto M
	}
	Y = aY
N:
	if uint32(aX) < uint32(Y) {
		g = B
		goto b
	}
	p = aW + 832
	cS = 5
	cT = m.G1
	Z = *(*int32)(unsafe.Add(a, uint32(cT+172)))
	cU = *(*int32)(unsafe.Add(a, uint32(Z)+112))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+968))
	if cV != 0 {
		goto f
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	aZ = 0
	*(*uint16)(unsafe.Add(a, uint32(p)+2349)) = uint16(aZ)
	a0 = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+2348)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(p)+2351)) = uint8(aZ)
	*(*int64)(unsafe.Add(a, uint32(p)+2340)) = base.I64_extend_i32_u(aX) | base.I64_extend_i32_u(Y)<<32
	if cW == a0 {
		goto O
	}
	dd = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+2316)) = uint8(dd)
	de = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+3196))))
	if de != 99 {
		goto f
	}
P:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(p)+3196)), uint32(cS))
	df = *(*int32)(unsafe.Add(a, uint32(p)))
	ae = *(*int32)(unsafe.Add(a, uint32(df)+68))
	dg = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ae)+1260)), base.Ui32(int32(2))))
	dh = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ae)+1276)), uint32(dh))
	m.StepsLeft = b - 1
	Fn7353(m, ae)
	a = m.M
	b = m.StepsLeft
f:
	g = B
	goto b
M:
	Y = aV
	goto N
O:
	cX = *(*int32)(unsafe.Add(a, uint32(p)))
	aa = *(*int32)(unsafe.Add(a, uint32(cX)+68))
	if aa != Z {
		goto m
	}
	cY = *(*int32)(unsafe.Add(a, uint32(Z)+112))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)+968))
	if cZ&-2 == 2 {
		goto m
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c0)+3668)) = uint8(a1)
	K = *(*int32)(unsafe.Add(a, uint32(aa)+112))
	c1 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(K)+4020)), base.Ui32(a1)))
	a2 = *(*int32)(unsafe.Add(a, uint32(K)+944))
	if a2 == 0 {
		goto n
	}
	ab = *(*int32)(unsafe.Add(a, uint32(K)+940))
	a3 = a2 << 2
	ac = a3 - 4
	a4 = 28
	if ac&a4 != a4 {
		goto Q
	}
	a9 = ab
R:
	if uint32(ac) < 28 {
		goto n
	}
	j = a9
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(j)))
	r = 1
	*(*uint8)(unsafe.Add(a, uint32(c3)+2316)) = uint8(r)
	c4 = *(*int32)(unsafe.Add(a, uint32(j+4)))
	*(*uint8)(unsafe.Add(a, uint32(c4)+2316)) = uint8(r)
	c5 = *(*int32)(unsafe.Add(a, uint32(j+8)))
	*(*uint8)(unsafe.Add(a, uint32(c5)+2316)) = uint8(r)
	c6 = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*uint8)(unsafe.Add(a, uint32(c6)+2316)) = uint8(r)
	c7 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*uint8)(unsafe.Add(a, uint32(c7)+2316)) = uint8(r)
	c8 = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint8)(unsafe.Add(a, uint32(c8)+2316)) = uint8(r)
	c9 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint8)(unsafe.Add(a, uint32(c9)+2316)) = uint8(r)
	da = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint8)(unsafe.Add(a, uint32(da)+2316)) = uint8(r)
	ba = j + 32
	if ba != ab+a3 {
		j = ba
		goto S
	}
n:
	db = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(K)+4020)), base.Ui32(int32(1))))
	dc = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(p)+3196))))
	if dc == 99 {
		goto P
	}
	goto f
m:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613173
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	ad = ab
	a5 = 0 - (int32(uint32(ac)>>2)+1)&7
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(ad)))
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(c2)+2316)) = uint8(a6)
	a7 = ad + 4
	a8 = a5 + a6
	if a8 != 0 {
		ad = a7
		a5 = a8
		goto T
	}
	a9 = a7
	goto R
g:
	if N == 0 {
		x = z
		goto c
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	dp = 48
	dq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	dr = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(s)+48)), base.Ui32(u)))
	ds = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	bd = *(*int32)(unsafe.Add(a, uint32(s)+60))
	if uint32(ds) < uint32(bd) {
		goto h
	}
	be = *(*int32)(unsafe.Add(a, uint32(s)))
	dt = *(*int32)(unsafe.Add(a, uint32(be)+968))
	if dt != 0 {
		goto h
	}
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s)+48))))
	bg = *(*int32)(unsafe.Add(a, uint32(s)+68))
	if bg == -1 {
		goto U
	}
	ag = bg
V:
	if uint32(bf) < uint32(ag) {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3485(m, be+832, s, 5, bf, ag)
	a = m.M
	b = m.StepsLeft
h:
	g = N
	goto b
d:
	N = af
	goto g
t:
	m.StepsLeft = b - 1
	do = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	af = do
	goto d
v:
	m.StepsLeft = b - 1
	dn = Fn1064(m, L, u)
	a = m.M
	b = m.StepsLeft
	N = dn
	goto g
u:
	m.StepsLeft = b - 1
	dm = Fn1063(m, u, 1)
	a = m.M
	b = m.StepsLeft
	N = dm
	goto g
U:
	ag = bd
	goto V
w:
	bq = bi
	br = g
	goto y
A:
	bu = 32
	goto B
C:
	du = m.G1
	bv = 32 - ch
	bw = int32(1) << (uint(bv) % 32)
	D = I
	e = I + bw<<2
	bx = 0
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(by) < 2 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bA = 32 - bz
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bB = by & -2
	aj = int32(uint32(bB) >> (uint(bz) % 32))
	bC = 2
	ak = ai + aj<<(uint(bC)%32)
	bD = *(*int32)(unsafe.Add(a, uint32(ak)))
	if uint32(bD) < uint32(bC) {
		goto X
	}
	bF = -1
	al = 1
	bG = ak
	bH = aj
	bI = bD
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = 1
	*(*int32)(unsafe.Add(a, uint32(bG))) = bI | am
	bJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = (al + bH) & int32(int64(bF<<(uint(bA)%32))^int64(bF))
	ao = bJ + an<<2
	bK = *(*int32)(unsafe.Add(a, uint32(ao)))
	if uint32(am) < uint32(bK) {
		al = al + am
		bG = ao
		bH = an
		bI = bK
		goto Y
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	bL = ao
	l = bJ + int32(1)<<(uint(32-dv)%32)<<2 + an*24
Z:
	*(*int32)(unsafe.Add(a, uint32(bL))) = bB
	dw = m.G0
	v = dw - 16
	m.G0 = v
	Q = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(e))) = -523986010112
	if 18446743571198377984 <= uint64(Q) {
		goto aa
	}
	*(*int64)(unsafe.Add(a, uint32(l))) = Q
o:
	bN = 9
	y = base.I64_extend_i32_u(l + bN)
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = y
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = y
	aC = *(*int64)(unsafe.Add(a, uint32(e)+8))
	aD = base.I64_extend_i32_u(e + bN)
	if aC != aD {
		goto ab
	}
ac:
	m.G0 = v + 16
	dz = *(*int32)(unsafe.Add(a, uint32(D)))
	if uint32(dz) < 2 {
		goto a
	}
	ce = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(ce) < 18446743571198377984 {
		goto a
	}
	F = base.I32_wrap_i64(ce)
	w = F & -1048576
	bO = *(*int32)(unsafe.Add(a, uint32(w)))
	if bO == 0 {
		goto ad
	}
	f = bO
ae:
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = e
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if dJ != 1 {
		goto a
	}
	dK = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if e == dK {
		goto af
	}
	dL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if dL == 0 {
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	bQ = -2
	au = *(*int32)(unsafe.Add(a, uint32(H+12)))
	bR = au * -480352335
	if uint32(bR) <= 1 {
		goto ag
	}
	O = bR & bQ
ah:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	bT = int32(uint32(O) >> (uint(bS) % 32))
	bU = bT << 2
	bV = G + bU
	av = *(*int32)(unsafe.Add(a, uint32(bV)))
	if av == 0 {
		goto a
	}
	bW = 32 - bS
	if G != 0 {
		goto ai
	}
	bX = 0
aj:
	bY = G + bX<<2
	if O == av&-2 {
		goto ak
	}
al:
	bZ = -1
	b0 = int32(int64(bZ<<(uint(bW)%32)) ^ int64(bZ))
	b1 = b0 & (bT + 1)
	b2 = G + b1<<2
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if b3 == 0 {
		goto a
	}
	aw = 2
	ax = b3
	ay = b1
	b4 = b2
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if O == ax&-2 {
		goto an
	}
ao:
	b5 = (aw + ay) & b0
	b6 = G + b5<<2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 != 0 {
		aw = aw + 1
		ax = b7
		ay = b5
		b4 = b6
		goto am
	}
a:
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
	cb = bx + 1
	if cb != bw {
		D = D + 4
		e = e + 24
		bx = cb
		goto W
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)))
	dU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(dT)+48)), base.Ui32(int32(28)<<(uint(bv)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	goto D
X:
	if ai != 0 {
		goto ap
	}
	bE = 0
aq:
	bL = ak
	l = ai + bE<<2 + aj*24
	goto Z
ap:
	bE = int32(1) << (uint(bA) % 32)
	goto aq
aa:
	bM = base.I32_wrap_i64(Q) & -1048576
	E = *(*int32)(unsafe.Add(a, uint32(bM)))
	if E == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = e
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(E)+273)))
	if dx != 1 {
		goto i
	}
	dy = *(*int32)(unsafe.Add(a, uint32(E)+28))
	if e == dy {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn1413(m, E, v+8)
	a = m.M
	b = m.StepsLeft
i:
	*(*int64)(unsafe.Add(a, uint32(l))) = Q
	ap = *(*int32)(unsafe.Add(a, uint32(bM)))
	if ap == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = l
	m.StepsLeft = b - 1
	Fn1422(m, ap, ap, v+12, 19)
	a = m.M
	b = m.StepsLeft
	goto o
ar:
	*(*int32)(unsafe.Add(a, uint32(E)+28)) = 0
	goto i
ab:
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = aC
	dW = *(*int64)(unsafe.Add(a, uint32(e)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = dW
	aq = base.I32_wrap_i64(aC)
	if aq&1 == 0 {
		goto as
	}
	*(*int64)(unsafe.Add(a, uint32(aq&-2)+8)) = y
at:
	ar = *(*int32)(unsafe.Add(a, uint32(l)+16))
	if ar&1 == 0 {
		goto au
	}
	*(*int64)(unsafe.Add(a, uint32(ar&-2))) = y
av:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aD
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aD
	goto ac
as:
	m.StepsLeft = b - 1
	Fn3449(m, aq, y)
	a = m.M
	b = m.StepsLeft
	goto at
au:
	m.StepsLeft = b - 1
	Fn3448(m, ar, y)
	a = m.M
	b = m.StepsLeft
	goto av
ad:
	as = *(*int32)(unsafe.Add(a, uint32(w)+32))
	dA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)+8))))
	if dA == 0 {
		goto a
	}
	dB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(F)>>6)&16380-192)))))
	if int32(uint32(dB)>>(uint(int32(uint32(F)>>3))%32))&1 != 0 {
		at = w
		goto p
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	if dC == 1 {
		goto aw
	}
ax:
	dG = *(*int32)(unsafe.Add(a, uint32(as)+4))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(F&-4096)+4)))
	dI = *(*int32)(unsafe.Add(a, uint32(dH<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, dG, F, dI)
	a = m.M
	b = m.StepsLeft
	cf = *(*int64)(unsafe.Add(a, uint32(e)))
	if uint64(cf) < 18446743571198377984 {
		goto a
	}
	at = base.I32_wrap_i64(cf) & -1048576
p:
	bP = *(*int32)(unsafe.Add(a, uint32(at)))
	if bP == 0 {
		goto a
	}
	f = bP
	goto ae
aw:
	dD = *(*int32)(unsafe.Add(a, uint32(w)+4))
	dE = *(*int32)(unsafe.Add(a, uint32(dD)+68))
	dF = *(*int32)(unsafe.Add(a, uint32(du+172)))
	if dE != dF {
		at = w
		goto p
	}
	goto ax
af:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	goto a
ag:
	O = bQ
	goto ah
ai:
	bX = int32(1) << (uint(bW) % 32)
	goto aj
q:
	if uint32(az) < 2 {
		goto a
	}
	if az&1 != 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(aA))) = 0
az:
	dP = *(*int32)(unsafe.Add(a, uint32(f)+12))
	b9 = 1
	ca = dP - b9
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = ca
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	dR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if dR != 0 {
		goto aA
	}
	P = 0
aB:
	if base.B2i32(uint32(P) < 5)|base.B2i32(uint32(int32(uint32(P)>>2)) < uint32(ca)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	dS = Fn1135(m, f, int32(uint32(P)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
ak:
	dM = *(*int32)(unsafe.Add(a, uint32(bU+bY)))
	if dM == au {
		az = av
		aA = bV
		goto q
	}
	goto al
an:
	dN = *(*int32)(unsafe.Add(a, uint32(bY+ay<<2)))
	if dN == au {
		az = ax
		aA = b4
		goto q
	}
	goto ao
ay:
	b8 = 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = b8
	dO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = dO + b8
	goto az
aA:
	P = b9 << (uint(32-dQ) % 32)
	goto aB
}
func Fn3497(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, aR, c, V, aS, aT, n, y, aU, W, z, X, Y, aV, Z, aa int32
	var ab, o, A, p, B, q, aW, C, r, aX, s, ac, ad, aY, aZ, f int32
	var a0, a1, a2, ae, a3, a4, a5, a6, a7, d, a8, a9, af, ag, D, k int32
	var ba, bb, ah, bc, bd, be, ai, bf, bg, bh, bi, bj, bk, bl, bm, g int32
	var aj, bn, bo, ak, bp, bq, E, br, al, bs, bt, bu, bv, bw, bx, by int32
	var bz, bA, t, am, F, bB, an, G, ao, bC, bD, ap, bE, bF, bG, bH int32
	var aq, ar, h, as, bI, H, bJ, bK, I, at, au, av, J, aw, ax, ay int32
	var bL, az, bM, j, aA, aB, bN, bO, bP, bQ, aC, bR, e, bS, aD, bT int32
	var K, aE, bU, aF, aG, bV, bW, aH, aI, L, N, aJ, bX, bY, aK, aL int32
	var u, O, P, Q, bZ, R, b0, S, aM, aN, v, b1, T, U int32
	var aO, aP, aQ, w, b2, i, b3, x int64
	l = 0
	aR = m.G0
	c = aR - 592
	m.G0 = c
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*uint16)(unsafe.Add(a, uint32(c)+588)) = uint16(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+584)) = uint8(l)
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(l)
	m.StepsLeft = b - 1
	Fn2508(m, c+8, l0, l1)
	a = m.M
	b = m.StepsLeft
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if aS != 0 {
		goto i
	}
p:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c + 592
	m.StepsLeft = b
	return
d:
	U = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if U == 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = T
	*(*int32)(unsafe.Add(a, uint32(X))) = U
	goto c
j:
	aN = aM << 2
	v = *(*int32)(unsafe.Add(a, uint32(aN+(c+12))))
	if v == 0 {
		goto q
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = S
	*(*int32)(unsafe.Add(a, uint32(aN+X))) = v
	T = b1
	goto d
r:
	if ab&aa == 0 {
		goto s
	}
	S = s
	aM = B + 3
	goto j
t:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+580)))
	if aT == 0 {
		goto u
	}
	aY = int32(*(*uint16)(unsafe.Add(a, uint32(c)+576)))
	aZ = *(*int32)(unsafe.Add(a, uint32(c)+568))
	f = aY + aZ
	aO = *(*int64)(unsafe.Add(a, uint32(f+16)))
	aP = 0
	if base.B2i32(aO&96 == aP)|base.B2i32(aO&32 == aP) != 0 {
		goto e
	}
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(f+32))))
	if aQ == 0 {
		goto e
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aQ))+52))
	if a0 == 0 {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	ae = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(V)+316)))
	if a3 == 0 {
		goto v
	}
w:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+832)))
	if a6&1 != 0 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	if a7&1 != 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(f+32)))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+45)))
	if a8&64 == 0 {
		goto a
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+4)))
	if a9&3 == 0 {
		goto a
	}
	af = 16
	w = *(*int64)(unsafe.Add(a, uint32(f+af)))
	ag = base.I32_wrap_i64(w)
	D = 0
	if base.B2i32(ag&af == D)|base.B2i32(ag&96 == D) == D {
		goto x
	}
	bA = m.G0
	t = bA - 16
	m.G0 = t
	am = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if am&3 == 2 {
		goto y
	}
	F = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if F == 0 {
		goto k
	}
	bB = *(*int32)(unsafe.Add(a, uint32(F)))
	if bB == 0 {
		goto k
	}
	an = F + 8
	if an != 0 {
		goto z
	}
	G = 4
A:
	if G != 0 {
		goto B
	}
	ao = 4
C:
	bC = *(*int32)(unsafe.Add(a, uint32(ao)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC&-8)+12))
	ap = bD
D:
	bE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	m.StepsLeft = b - 1
	Fn4318(m, bH+304, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6889(m, d)
	a = m.M
	b = m.StepsLeft
	aq = d + 48
	ar = d & -1048576
	h = *(*int32)(unsafe.Add(a, uint32(d)+48))
	if uint32(h) < 6 {
		goto b
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)+8))))
	if bI == 0 {
		goto b
	}
	H = *(*int32)(unsafe.Add(a, uint32(as)+4))
	bJ = *(*int32)(unsafe.Add(a, uint32(H)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+48))
	m.StepsLeft = b - 1
	m.T0[bK].(func(*base.Module, int32, int32, int32, int32))(m, t+8, H, aq, 8505847)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if I == 0 {
		goto b
	}
	at = *(*int32)(unsafe.Add(a, uint32(I)))
	if at == 0 {
		goto b
	}
	au = I + 8
	if au != 0 {
		goto E
	}
	av = 4
F:
	J = av
	aw = at
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn3526(m, H, J)
	a = m.M
	b = m.StepsLeft
	ax = aw - 1
	if ax != 0 {
		J = J + 4
		aw = ax
		goto G
	}
b:
	ay = 0
	*(*int32)(unsafe.Add(a, uint32(aq))) = ay
	bL = *(*int32)(unsafe.Add(a, uint32(ar)+32))
	az = bL + 996
	if h&1048575 == ay {
		goto H
	}
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h&-1048576|int32(uint32(h)>>17)&4)+192))))
	if int32(uint32(bM)>>(uint(int32(uint32(h)>>14))%32))&1 != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3417(m, az, h)
	a = m.M
	b = m.StepsLeft
l:
	j = *(*int32)(unsafe.Add(a, uint32(d)+52))
	aA = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = aA
	if j == aA {
		goto m
	}
	aB = 1
	bN = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(aB)))
	if bN&2147483647 != aB {
		goto m
	}
	bO = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if bO == 0 {
		goto f
	}
	bP = 0
	bQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	if bQ < bP {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aC == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
f:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ap | 2
	m.G0 = t + 16
a:
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if bR == 0 {
		goto t
	}
e:
	e = c + 8
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(e)+572)))
	if bS != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
J:
	goto p
u:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if n == 0 {
		goto c
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+528))
	if y == 0 {
		goto K
	}
	aU = *(*int32)(unsafe.Add(a, uint32(y)+8))
	W = 0
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+528)) = W
	z = aU
L:
	X = n + 4
	Y = 1
	aV = *(*int32)(unsafe.Add(a, uint32(n)))
	Z = int32(uint32(aV) >> (uint(Y) % 32))
	if Z == 0 {
		S = z
		aM = Y
		goto j
	}
	aa = 1
	ab = Z + aa
	o = c + 20
	A = z
	p = n + 8
	B = l
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, uint32(o-4)))
	if q == 0 {
		goto N
	}
	aW = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(p))) = q
	C = aW
O:
	r = *(*int32)(unsafe.Add(a, uint32(o)))
	if r == 0 {
		goto P
	}
	aX = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = C
	*(*int32)(unsafe.Add(a, uint32(p+4))) = r
	s = aX
Q:
	ac = 8
	ad = B + 2
	if ad != ab&-2 {
		o = o + ac
		A = s
		p = p + ac
		B = ad
		goto M
	}
	goto r
K:
	z = 0
	goto L
N:
	C = A
	goto O
P:
	s = C
	goto Q
v:
	a4 = *(*int32)(unsafe.Add(a, uint32(ae)))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(a4)+87)))
	if a5 != 0 {
		goto a
	}
	goto w
x:
	k = d & -1048576
	ba = *(*int32)(unsafe.Add(a, uint32(k)))
	if ba == 0 {
		goto R
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d-8)))
	ah = bb & -4
S:
	bc = *(*int32)(unsafe.Add(a, uint32(ah)))
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)+8))))
	if bd == 0 {
		i = w
		goto g
	}
	be = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(k+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(be)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		i = w
		goto g
	}
	ai = *(*int32)(unsafe.Add(a, uint32(k)+32))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if bf == 1 {
		goto T
	}
U:
	bk = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bk, d, bm)
	a = m.M
	b = m.StepsLeft
	b2 = *(*int64)(unsafe.Add(a, uint32(f+16)))
	i = b2
g:
	if i&32 == 0 {
		x = i
		goto h
	}
	g = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if g == 0 {
		x = i
		goto h
	}
	aj = g & -1048576
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bn == 0 {
		goto V
	}
	bo = *(*int32)(unsafe.Add(a, uint32(g-8)))
	ak = bo & -4
W:
	bp = *(*int32)(unsafe.Add(a, uint32(ak)))
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bp)+8))))
	if bq == 0 {
		x = i
		goto h
	}
	E = g & -1048576
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E|int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(br)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(E)+32))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	if bs == 1 {
		goto X
	}
Y:
	bx = *(*int32)(unsafe.Add(a, uint32(al)+4))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	bz = *(*int32)(unsafe.Add(a, uint32(by<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bx, g, bz)
	a = m.M
	b = m.StepsLeft
n:
	b3 = *(*int64)(unsafe.Add(a, uint32(f+16)))
	x = b3
h:
	*(*int64)(unsafe.Add(a, uint32(f+32))) = base.I64_extend_i32_u(V + 364)
	*(*int64)(unsafe.Add(a, uint32(f+16))) = x&4294967199 | -541165879232
	goto a
R:
	ah = k + 32
	goto S
T:
	bg = *(*int32)(unsafe.Add(a, uint32(k)+4))
	bh = *(*int32)(unsafe.Add(a, uint32(bg)+68))
	bi = m.G1
	bj = *(*int32)(unsafe.Add(a, uint32(bi+172)))
	if bh != bj {
		i = w
		goto g
	}
	goto U
V:
	ak = aj + 32
	goto W
X:
	bt = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+68))
	bv = m.G1
	bw = *(*int32)(unsafe.Add(a, uint32(bv+172)))
	if bu != bw {
		goto n
	}
	goto Y
k:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ap = am & -4
	goto D
z:
	G = an
	goto A
B:
	ao = G
	goto C
E:
	av = au
	goto F
H:
	m.StepsLeft = b - 1
	Fn3416(m, az, h)
	a = m.M
	b = m.StepsLeft
	goto l
Z:
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+584)))
	if b0 != 0 {
		goto i
	}
	goto J
aa:
	m.StepsLeft = b - 1
	Fn10874(m, O, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	m.StepsLeft = b - 1
	Fn10874(m, L, 3)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+556))
	bT = int32(*(*uint16)(unsafe.Add(a, uint32(e)+568)))
	K = aD + bT
	*(*uint16)(unsafe.Add(a, uint32(e)+568)) = uint16(K)
	aE = K & 65535
	if uint32(aE) <= 4095 {
		goto ac
	}
	aH = K
ad:
	if aH&65535 != 4096 {
		goto o
	}
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+572)) = uint8(aI)
	L = *(*int32)(unsafe.Add(a, uint32(e)+548))
	if 3 <= uint32(L) {
		goto ab
	}
	N = c + 532 + L<<3
	aJ = *(*int32)(unsafe.Add(a, uint32(N)))
	bX = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if aJ != bX {
		goto ae
	}
	aK = aI
af:
	*(*int32)(unsafe.Add(a, uint32(N))) = aK
	aL = 3
	u = *(*int32)(unsafe.Add(a, uint32(e)+548))
	if uint32(u) <= uint32(aL) {
		goto ag
	}
	O = u
ah:
	P = u
	Q = u<<3 + e + 524
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P == O {
		goto aa
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if bZ == 0 {
		goto aj
	}
ak:
	m.StepsLeft = b - 1
	Fn2511(m, e)
	a = m.M
	b = m.StepsLeft
o:
	goto Z
ac:
	bU = int32(*(*uint16)(unsafe.Add(a, uint32(e)+564)))
	if aE != bU {
		goto o
	}
	aF = int32(*(*uint16)(unsafe.Add(a, uint32(e)+566)))
	aG = aD + aF
	*(*uint16)(unsafe.Add(a, uint32(e)+568)) = uint16(aG)
	bV = *(*int32)(unsafe.Add(a, uint32(e)+560))
	bW = *(*int32)(unsafe.Add(a, uint32(aF+bV)))
	*(*int32)(unsafe.Add(a, uint32(e)+564)) = bW
	aH = aG
	goto ad
ae:
	bY = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	aK = bY
	goto af
ag:
	O = aL
	goto ah
aj:
	R = P + 1
	*(*int32)(unsafe.Add(a, uint32(e)+548)) = R
	if R != 3 {
		P = R
		Q = Q + 8
		goto ai
	}
	goto ak
s:
	T = s
	goto d
q:
	T = S
	goto d
}
func Fn3753(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var da, l, c, ar, db, dc, a8, dd, de, df, a9, i, dg, dh, w, di int32
	var ba, dj, bb, bc, bd, dk, be, bf, bg, bh, bi, dl, dm, dn, do, dp int32
	var x, bj, dq, dr, bk, ds, y, bl, dt, bm, du, bn, bo, dv, z, dw int32
	var as, dx, dy, n, dz, g, bp, dA, dB, dC, dD, dE, bq, A, dF, at int32
	var dG, T, dH, dI, br, bs, B, dJ, au, dK, dL, dM, dN, d, U, dO int32
	var bt, bu, dP, dQ, av, dR, dS, bv, dT, dU, dV, bw, j, dW, dX, C int32
	var dY, bx, dZ, by, bz, bA, d0, bB, bC, bD, bE, bF, d1, d2, d3, d4 int32
	var d5, D, bG, d6, d7, bH, d8, E, bI, d9, bJ, ea, bK, bL, eb, F int32
	var ec, aw, ed, ee, o, ef, h, bM, eg, eh, ei, ej, ek, bN, G, el int32
	var ax, em, V, en, eo, bO, H, I, ep, ay, bP, eq, W, er, az, es int32
	var et, eu, bQ, ev, X, ew, aA, ex, ey, ez, p, J, K, bR, bS, q int32
	var bT, bU, eA, bV, bW, bX, eB, eC, eD, eE, aB, eF, eG, eH, eI, r int32
	var eJ, s, L, Y, eK, aC, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU int32
	var aD, eV, N, eW, eX, bY, bZ, eY, Z, eZ, e0, b0, aE, b1, e1, O int32
	var aF, e2, e3, aG, e4, aa, e5, aH, e6, aI, e7, k, e8, b2, e9, fa int32
	var b3, t, fb, P, fc, b4, fd, b5, b6, b7, fe, b8, b9, ca, cb, ff int32
	var cc, fg, fh, fi, e, cd, aJ, aK, fj, aL, fk, ce, fl, fm, fn, fo int32
	var fp, Q, fq, aM, fr, ab, fs, ft, fu, cf, cg, ch, fv, ci, cj, ck int32
	var cl, cm, fw, cn, fx, fy, co, u, fz, R, fA, cp, fB, cq, cr, cs int32
	var fC, ct, cu, cv, cw, fD, cx, fE, fF, fG, f, cy, aN, aO, fH, aP int32
	var fI, cz, fJ, fK, fL, fM, fN, S, fO, aQ, fP, ac, fQ, fR, fS, cA int32
	var cB, cC int32
	var fT, fU, cD, aR, ad, fV, aS, cE, ae, cF, cG, aT, fW, fX, fY, fZ int64
	var f0, f1, aU, cH, af, f2, f3, f4, f5, cI, aV, ag, f6, aW, cJ, ah int64
	var cK, cL, aX, f7, f8, f9, ga, gb, gc, aY, cM, ai, gd, cN, v, aZ int64
	var ge, gf, cO, a0, aj, gg, a1, cP, ak, cQ, cR, a2, gh, gi, cS, gj int64
	var cT, gk, gl, cU, al, cV, cW, cX, gm, gn, gp, gq, a3, cY, am, gr int64
	var gs, gt, gu, cZ, a4, an, gv, a5, c0, ao, c1, c2, a6, gw, gx, c3 int64
	var gy, c4, gz, gA, c5, ap, c6, c7, c8, gB, gC, gD, gE, a7, c9, aq int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = di, dA, dE, dY, eg, ek, eu, ez, eI, e8, fc, fk, fl, fp, fA, fI
	_, _ = fJ, fN
	da = m.G0
	l = da - 16
	m.G0 = l
	c = l0 + 144
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if ar == 0 {
		goto g
	}
	db = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(db+ar-1))))
	if dc != 0 {
		goto g
	}
	a8 = ar
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	de = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	df = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	a9 = 1
	i = int32(*(*uint8)(unsafe.Add(a, uint32(df+a8-a9))))
	*(*uint8)(unsafe.Add(a, uint32(dd+de))) = uint8(i)
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = dg + a9
	dh = m.G0
	w = dh - 16
	m.G0 = w
	m.StepsLeft = b - 1
	di = Fn914(m, 25349928, w)
	a = m.M
	b = m.StepsLeft
	if uint32(i) < 127 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn10874(m, i, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	dp = m.G0
	x = dp - 16
	m.G0 = x
	switch int32(-36) {
	case 0:
		goto G
	case 1:
		n = 128
		goto h
	default:
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bj != 0 {
		goto H
	}
	bk = 127
I:
	ds = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	y = ds
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(y) {
		goto K
	}
	bl = y << 4
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[17]))))
	if dt == bk {
		n = y
		goto h
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(bl)+uint32(_consts[18]))))
	if bm != 127 {
		y = bm
		goto J
	}
	m.StepsLeft = b - 1
	du = Fn3719(m, 30)
	a = m.M
	b = m.StepsLeft
	bn = 66
	bo = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bo == 0 {
		as = bn
		goto p
	}
	dv = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(dv+bo-1))))
	if base.B2i32(z == 0)|base.B2i32(z == 127) != 0 {
		as = bn
		goto p
	}
	if 127 <= uint32(z) {
		goto L
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(z<<4)+uint32(_consts[19]))))
	as = dw
p:
	m.StepsLeft = b - 1
	dx = Fn3719(m, as)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = dx
	*(*int32)(unsafe.Add(a, uint32(x))) = du
	m.StepsLeft = b - 1
	dy = Fn10873(m, 8451942, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = dy
	base.Wasm_trap_unreachable()
	for {
	}
M:
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	dn = 128
	*(*uint8)(unsafe.Add(a, uint32(dl+dm))) = uint8(dn)
	do = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = do + 1
	goto g
N:
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if bi != 0 {
		a8 = bi
		goto E
	}
	goto M
O:
	bh = 0
	m.StepsLeft = b - 1
	Fn10874(m, bh, bh)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	bg = 0
	m.StepsLeft = b - 1
	Fn10874(m, bg, bg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
F:
	fT = int64(*(*int32)(unsafe.Add(a, uint32(w)+8)))
	fU = *(*int64)(unsafe.Add(a, uint32(w)))
	cD = fT + fU*1000000000
	ba = c - -64 + i<<3
	aR = *(*int64)(unsafe.Add(a, uint32(ba)))
	if uint64(cD) < uint64(aR) {
		goto Q
	}
	ad = cD
R:
	if i != 0 {
		goto S
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = ad
	bc = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bc == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bc - 1
	fV = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aS = fV
T:
	cE = 9223372036854775807
	ae = ad - aS
	if uint64(cE) <= uint64(ae) {
		goto U
	}
	cF = ae
V:
	if 0 < ae {
		goto W
	}
	cG = ae
X:
	if uint64(aS) < uint64(ad) {
		goto Y
	}
	aT = cG
Z:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bd != 0 {
		goto aa
	}
ab:
	*(*int64)(unsafe.Add(a, uint32(ba))) = 0
	bf = c + i<<3
	fX = *(*int64)(unsafe.Add(a, uint32(bf)+1104))
	*(*int64)(unsafe.Add(a, uint32(bf)+1104)) = fX + aT
	m.G0 = w + 16
	goto N
Q:
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(dj)
	ad = aR
	goto R
S:
	bb = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bb == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bb - 1
	aS = aR
	goto T
U:
	cF = cE
	goto V
W:
	cG = int64(-9223372036854775807 - 1)
	goto X
Y:
	aT = cF
	goto Z
aa:
	dk = *(*int32)(unsafe.Add(a, uint32(c)+48))
	be = dk + bd*2176 + i<<3 - 2072
	fW = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(be))) = fW + aT
	goto ab
ac:
	dz = m.G0
	g = dz - 16
	m.G0 = g
	bp = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bp == 0 {
		goto ad
	}
	dC = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+bp-1))))
	m.StepsLeft = b - 1
	dE = Fn914(m, 25349928, g)
	a = m.M
	b = m.StepsLeft
	f0 = int64(*(*int32)(unsafe.Add(a, uint32(g)+8)))
	f1 = *(*int64)(unsafe.Add(a, uint32(g)))
	aU = f0 + f1*1000000000
	bq = 127
	A = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if dD == bq {
		goto ae
	}
	if A == 0 {
		br = bq
		goto q
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(dF+A-1))))
	if 127 <= uint32(at) {
		br = at
		goto q
	}
	cH = *(*int64)(unsafe.Add(a, uint32(c - -64 + at<<3)))
	if uint64(cH) <= uint64(aU) {
		goto af
	}
	dG = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(dG)
	T = A
	af = cH
i:
	dH = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(dH+T))) = uint8(n)
	dI = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = dI + 1
	if 127 <= uint32(n) {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(c+n<<3)+64)) = af
	m.G0 = g + 16
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+3552))
	if bs == 0 {
		goto r
	}
	B = bs
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = 3
	dJ = 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(B)+8)), uint32(dJ))
	au = *(*int32)(unsafe.Add(a, uint32(B)+192))
	if au == 0 {
		goto r
	}
	dK = *(*int32)(unsafe.Add(a, uint32(B)+196))
	dL = *(*int32)(unsafe.Add(a, uint32(au)+196))
	if dK == dL {
		B = au
		goto ah
	}
r:
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if dM != 0 {
		goto ai
	}
	bQ = 0
	ev = m.G0
	X = ev - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = bQ
	*(*int32)(unsafe.Add(a, uint32(X))) = bQ
	m.StepsLeft = b - 1
	ew = Fn10873(m, 8584077, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = ew
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn10874(m, y, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	m.G0 = x + 16
	goto ac
G:
	n = 127
	goto h
H:
	dq = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(dq+bj-1))))
	bk = dr
	goto I
L:
	m.StepsLeft = b - 1
	Fn10874(m, z, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	m.StepsLeft = b - 1
	Fn10874(m, n, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	Fn10874(m, br, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.StepsLeft = b - 1
	dA = Fn914(m, 25349928, g)
	a = m.M
	b = m.StepsLeft
	fY = int64(*(*int32)(unsafe.Add(a, uint32(g)+8)))
	fZ = *(*int64)(unsafe.Add(a, uint32(g)))
	dB = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	T = dB
	af = fY + fZ*1000000000
	goto i
ae:
	T = A
	af = aU
	goto i
af:
	T = A
	af = aU
	goto i
a:
	e8 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(int32(1))))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if b2 != 0 {
		goto aj
	}
	b3 = 127
ak:
	t = b3 & 255
	fb = m.G0
	P = fb - 16
	m.G0 = P
	m.StepsLeft = b - 1
	fc = Fn914(m, 25349928, P)
	a = m.M
	b = m.StepsLeft
	if uint32(t) < 127 {
		goto al
	}
	m.StepsLeft = b - 1
	Fn10874(m, t, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ex = *(*int32)(unsafe.Add(a, uint32(aA)+1752))
	ey = 4020
	ez = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(H)+4020)), base.Ui32(int32(1))))
	p = H + ey
	J = aA
	K = ex
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bR = *(*int32)(unsafe.Add(a, uint32(K)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)+76))
	if bS != 0 {
		goto am
	}
	b0 = bR
an:
	*(*int32)(unsafe.Add(a, uint32(b0)+76)) = 0
	aE = K + 4
	b1 = *(*int32)(unsafe.Add(a, uint32(J)+1752))
	if uint32(b1) <= uint32(aE) {
		goto ao
	}
ap:
	O = *(*int32)(unsafe.Add(a, uint32(J)+192))
	if O == 0 {
		k = p
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(O)+196))
	e2 = *(*int32)(unsafe.Add(a, uint32(J)+196))
	if aF != e2 {
		k = p
		goto a
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(O)+1756))
	if e3 != 0 {
		goto aq
	}
	aG = *(*int32)(unsafe.Add(a, uint32(O)+192))
	if aG == 0 {
		k = p
		goto a
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(aG)+196))
	if e4 != aF {
		k = p
		goto a
	}
	aa = aG
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(aa)+1756))
	if e5 != 0 {
		aI = aa
		goto u
	}
	aH = *(*int32)(unsafe.Add(a, uint32(aa)+192))
	if aH == 0 {
		k = p
		goto a
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(aH)+196))
	if aF == e6 {
		aa = aH
		goto ar
	}
	k = p
	goto a
ai:
	dN = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	d = *(*int32)(unsafe.Add(a, uint32(dN)))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if U == 1 {
		goto v
	}
	dO = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(dO)
	bt = *(*int32)(unsafe.Add(a, uint32(d)+48))
	bu = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if bt|bu == 0 {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = bt
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = bu
	f2 = *(*int64)(unsafe.Add(a, uint32(d)+36))
	f3 = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = f3
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = f2
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	dQ = dP ^ 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(dQ)
v:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if av == 0 {
		goto j
	}
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR+av-1))))
	if dS != 0 {
		goto j
	}
	bv = av
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	dU = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	bw = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(dV+bv-bw))))
	*(*uint8)(unsafe.Add(a, uint32(dT+dU))) = uint8(j)
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = dW + bw
	dX = m.G0
	C = dX - 16
	m.G0 = C
	m.StepsLeft = b - 1
	dY = Fn914(m, 25349928, C)
	a = m.M
	b = m.StepsLeft
	if uint32(j) < 127 {
		goto at
	}
	m.StepsLeft = b - 1
	Fn10874(m, j, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	d5 = m.G0
	D = d5 - 16
	m.G0 = D
	switch int32(-42) {
	case 0:
		goto au
	case 1:
		o = 128
		goto k
	default:
	}
	bG = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bG != 0 {
		goto av
	}
	bH = 127
aw:
	d8 = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	E = d8
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(E) {
		goto ay
	}
	bI = E << 4
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[17]))))
	if d9 == bH {
		o = E
		goto k
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+uint32(_consts[18]))))
	if bJ != 127 {
		E = bJ
		goto ax
	}
	m.StepsLeft = b - 1
	ea = Fn3719(m, 24)
	a = m.M
	b = m.StepsLeft
	bK = 66
	bL = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bL == 0 {
		aw = bK
		goto w
	}
	eb = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(eb+bL-1))))
	if base.B2i32(F == 0)|base.B2i32(F == 127) != 0 {
		aw = bK
		goto w
	}
	if 127 <= uint32(F) {
		goto az
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(F<<4)+uint32(_consts[19]))))
	aw = ec
w:
	m.StepsLeft = b - 1
	ed = Fn3719(m, aw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = ed
	*(*int32)(unsafe.Add(a, uint32(D))) = ea
	m.StepsLeft = b - 1
	ee = Fn10873(m, 8451942, D)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = ee
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	d1 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	d3 = 128
	*(*uint8)(unsafe.Add(a, uint32(d1+d2))) = uint8(d3)
	d4 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = d4 + 1
	goto j
aB:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if bF != 0 {
		bv = bF
		goto as
	}
	goto aA
aC:
	bE = 0
	m.StepsLeft = b - 1
	Fn10874(m, bE, bE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	bD = 0
	m.StepsLeft = b - 1
	Fn10874(m, bD, bD)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
at:
	f4 = int64(*(*int32)(unsafe.Add(a, uint32(C)+8)))
	f5 = *(*int64)(unsafe.Add(a, uint32(C)))
	cI = f4 + f5*1000000000
	bx = c - -64 + j<<3
	aV = *(*int64)(unsafe.Add(a, uint32(bx)))
	if uint64(cI) < uint64(aV) {
		goto aE
	}
	ag = cI
aF:
	if j != 0 {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = ag
	bz = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bz == 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bz - 1
	f6 = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aW = f6
aH:
	cJ = 9223372036854775807
	ah = ag - aW
	if uint64(cJ) <= uint64(ah) {
		goto aI
	}
	cK = ah
aJ:
	if 0 < ah {
		goto aK
	}
	cL = ah
aL:
	if uint64(aW) < uint64(ag) {
		goto aM
	}
	aX = cL
aN:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bA != 0 {
		goto aO
	}
aP:
	*(*int64)(unsafe.Add(a, uint32(bx))) = 0
	bC = c + j<<3
	f8 = *(*int64)(unsafe.Add(a, uint32(bC)+1104))
	*(*int64)(unsafe.Add(a, uint32(bC)+1104)) = f8 + aX
	m.G0 = C + 16
	goto aB
aE:
	dZ = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(dZ)
	ag = aV
	goto aF
aG:
	by = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if by == 0 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = by - 1
	aW = aV
	goto aH
aI:
	cK = cJ
	goto aJ
aK:
	cL = int64(-9223372036854775807 - 1)
	goto aL
aM:
	aX = cK
	goto aN
aO:
	d0 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bB = d0 + bA*2176 + j<<3 - 2072
	f7 = *(*int64)(unsafe.Add(a, uint32(bB)))
	*(*int64)(unsafe.Add(a, uint32(bB))) = f7 + aX
	goto aP
aQ:
	ef = m.G0
	h = ef - 16
	m.G0 = h
	bM = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bM == 0 {
		goto aR
	}
	ei = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(ei+bM-1))))
	m.StepsLeft = b - 1
	ek = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	gb = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	gc = *(*int64)(unsafe.Add(a, uint32(h)))
	aY = gb + gc*1000000000
	bN = 127
	G = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ej == bN {
		goto aS
	}
	if G == 0 {
		bO = bN
		goto x
	}
	el = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(el+G-1))))
	if 127 <= uint32(ax) {
		bO = ax
		goto x
	}
	cM = *(*int64)(unsafe.Add(a, uint32(c - -64 + ax<<3)))
	if uint64(cM) <= uint64(aY) {
		goto aT
	}
	em = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(em)
	V = G
	ai = cM
l:
	en = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(en+V))) = uint8(o)
	eo = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = eo + 1
	if 127 <= uint32(o) {
		goto aU
	}
	*(*int64)(unsafe.Add(a, uint32(c+o<<3)+64)) = ai
	m.G0 = h + 16
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = *(*int32)(unsafe.Add(a, uint32(H)+uint32(_consts[21])))
	if I == 0 {
		goto d
	}
	ep = *(*int32)(unsafe.Add(a, uint32(I)+1756))
	if ep != 0 {
		aA = I
		goto s
	}
	ay = *(*int32)(unsafe.Add(a, uint32(I)+192))
	if ay == 0 {
		goto d
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ay)+196))
	eq = *(*int32)(unsafe.Add(a, uint32(I)+196))
	if bP != eq {
		goto d
	}
	W = ay
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	er = *(*int32)(unsafe.Add(a, uint32(W)+1756))
	if er != 0 {
		goto aW
	}
	az = *(*int32)(unsafe.Add(a, uint32(W)+192))
	if az == 0 {
		goto d
	}
	es = *(*int32)(unsafe.Add(a, uint32(az)+196))
	if es == bP {
		W = az
		goto aV
	}
d:
	et = 4020
	eu = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(H)+4020)), base.Ui32(int32(1))))
	k = H + et
	goto a
ay:
	m.StepsLeft = b - 1
	Fn10874(m, E, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = D + 16
	goto aQ
au:
	o = 127
	goto k
av:
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(d6+bG-1))))
	bH = d7
	goto aw
az:
	m.StepsLeft = b - 1
	Fn10874(m, F, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	m.StepsLeft = b - 1
	Fn10874(m, o, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	m.StepsLeft = b - 1
	Fn10874(m, bO, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	m.StepsLeft = b - 1
	eg = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	f9 = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	ga = *(*int64)(unsafe.Add(a, uint32(h)))
	eh = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	V = eh
	ai = f9 + ga*1000000000
	goto l
aS:
	V = G
	ai = aY
	goto l
aT:
	V = G
	ai = aY
	goto l
aW:
	aA = W
	goto s
am:
	q = bS
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = q + 16
	gd = *(*int64)(unsafe.Add(a, uint32(bT)))
	*(*uint32)(unsafe.Add(a, uint32(l)+4)) = uint32(gd)
	bU = q&-1048576 | 64
	eA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bU+int32(uint32(q)>>6)&16380-256)))))
	bV = int32(uint32(q) >> 3)
	if int32(uint32(eA)>>(uint(bV)%32))&1 != 0 {
		goto y
	}
	bW = 1
	bX = bV&131071 + bW
	eB = 0
	eC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bU+int32(uint32(bX)>>3)&32764-256)))))
	if int32(uint32(eC)>>(uint(bX)%32))&bW == eB {
		goto y
	}
	eD = *(*int32)(unsafe.Add(a, uint32(l0)+2612))
	if eD == 0 {
		goto aY
	}
	eE = *(*int32)(unsafe.Add(a, uint32(l0)+2608))
	aB = *(*int32)(unsafe.Add(a, uint32(eE)))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aB)+28)))
	if 5 <= uint32(eF) {
		goto aZ
	}
	eG = *(*int32)(unsafe.Add(a, uint32(aB)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)+12))
	m.StepsLeft = b - 1
	eI = m.T0[eH].(func(*base.Module, int32, int32, int32) int32)(m, aB, l+4, 8458765)
	a = m.M
	b = m.StepsLeft
y:
	cN = *(*int64)(unsafe.Add(a, uint32(bT)+16))
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = -523986010112
	r = q + 32
	if 18446743571198377984 <= uint64(cN) {
		goto a0
	}
	*(*int64)(unsafe.Add(a, uint32(r))) = -523986010112
a1:
	bY = base.I32_wrap_i64(cN)
	if bY != 0 {
		q = bY
		goto aX
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(K)))
	b0 = e0
	goto an
aZ:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	bZ = 0
	eY = m.G0
	Z = eY - 16
	m.G0 = Z
	*(*int32)(unsafe.Add(a, uint32(Z)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(Z))) = bZ
	m.StepsLeft = b - 1
	eZ = Fn10873(m, 8584077, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = eZ
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	goto a2
a0:
	eJ = m.G0
	s = eJ - 16
	m.G0 = s
	v = *(*int64)(unsafe.Add(a, uint32(r)))
	if uint64(v) < 18446743571198377984 {
		goto c
	}
	L = base.I32_wrap_i64(v)
	Y = L & -1048576
	eK = *(*int32)(unsafe.Add(a, uint32(Y)))
	if eK != 0 {
		goto c
	}
	aC = *(*int32)(unsafe.Add(a, uint32(Y)+32))
	eL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aC)+8))))
	if eL == 0 {
		goto c
	}
	eM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y+int32(uint32(L)>>6)&16380-192)))))
	if int32(uint32(eM)>>(uint(int32(uint32(L)>>3))%32))&1 != 0 {
		goto c
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+16)))
	if eN == 1 {
		goto a3
	}
a4:
	eS = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(L&-4096)+4)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, eS, L, eU)
	a = m.M
	b = m.StepsLeft
c:
	aZ = *(*int64)(unsafe.Add(a, uint32(l+8)))
	*(*int64)(unsafe.Add(a, uint32(r))) = aZ
	if uint64(aZ) < 18446743571198377984 {
		goto z
	}
	aD = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aZ)&-1048576)))
	if aD == 0 {
		goto z
	}
	if 18446743571198377984 <= uint64(v) {
		goto a5
	}
a6:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = r
	m.StepsLeft = b - 1
	Fn1422(m, aD, aD, s+8, 19)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = s + 16
	goto a1
a3:
	eO = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+68))
	eQ = m.G1
	eR = *(*int32)(unsafe.Add(a, uint32(eQ+172)))
	if eP != eR {
		goto c
	}
	goto a4
z:
	if uint64(v) < 18446743571198377984 {
		goto b
	}
	N = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&-1048576)))
	if N == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = r
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(N)+273)))
	if eW != 1 {
		goto b
	}
	eX = *(*int32)(unsafe.Add(a, uint32(N)+28))
	if r == eX {
		goto a7
	}
	m.StepsLeft = b - 1
	Fn1413(m, N, s+12)
	a = m.M
	b = m.StepsLeft
	goto b
a5:
	eV = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(v)&-1048576)))
	if eV != 0 {
		goto b
	}
	goto a6
a7:
	*(*int32)(unsafe.Add(a, uint32(N)+28)) = 0
	goto b
ao:
	e1 = *(*int32)(unsafe.Add(a, uint32(J)+1756))
	if uint32(aE) < uint32(b1+e1<<2) {
		K = aE
		goto t
	}
	goto ap
u:
	e7 = *(*int32)(unsafe.Add(a, uint32(aI)+1752))
	J = aI
	K = e7
	goto t
aq:
	aI = O
	goto u
aj:
	e9 = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(e9+b2-1))))
	b3 = fa
	goto ak
a8:
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if ff != 0 {
		goto e
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if cc == 0 {
		goto e
	}
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(fg+cc-1))))
	if fh != 128 {
		goto e
	}
	fi = m.G0
	e = fi - 16
	m.G0 = e
	cd = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if cd != 0 {
		goto a9
	}
	cg = 0
	m.StepsLeft = b - 1
	Fn10874(m, cg, cg)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	cb = 0
	m.StepsLeft = b - 1
	Fn10874(m, cb, cb)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	ca = 0
	m.StepsLeft = b - 1
	Fn10874(m, ca, ca)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
al:
	ge = int64(*(*int32)(unsafe.Add(a, uint32(P)+8)))
	gf = *(*int64)(unsafe.Add(a, uint32(P)))
	cO = ge + gf*1000000000
	b4 = c - -64 + t<<3
	a0 = *(*int64)(unsafe.Add(a, uint32(b4)))
	if uint64(cO) < uint64(a0) {
		goto bc
	}
	aj = cO
bd:
	if t != 0 {
		goto be
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = aj
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if b6 == 0 {
		goto ba
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = b6 - 1
	gg = *(*int64)(unsafe.Add(a, uint32(c)+64))
	a1 = gg
bf:
	cP = 9223372036854775807
	ak = aj - a1
	if uint64(cP) <= uint64(ak) {
		goto bg
	}
	cQ = ak
bh:
	if 0 < ak {
		goto bi
	}
	cR = ak
bj:
	if uint64(a1) < uint64(aj) {
		goto bk
	}
	a2 = cR
bl:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if b7 != 0 {
		goto bm
	}
bn:
	*(*int64)(unsafe.Add(a, uint32(b4))) = 0
	b9 = c + t<<3
	gi = *(*int64)(unsafe.Add(a, uint32(b9)+1104))
	*(*int64)(unsafe.Add(a, uint32(b9)+1104)) = gi + a2
	m.G0 = P + 16
	goto a8
bc:
	fd = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(fd)
	aj = a0
	goto bd
be:
	b5 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if b5 == 0 {
		goto bb
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = b5 - 1
	a1 = a0
	goto bf
bg:
	cQ = cP
	goto bh
bi:
	cR = int64(-9223372036854775807 - 1)
	goto bj
bk:
	a2 = cQ
	goto bl
bm:
	fe = *(*int32)(unsafe.Add(a, uint32(c)+48))
	b8 = fe + b7*2176 + t<<3 - 2072
	gh = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(b8))) = gh + a2
	goto bn
e:
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+69)))
	if fv == U {
		goto m
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+69)) = uint8(U)
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(d)+68)))
	cj = *(*int32)(unsafe.Add(a, uint32(d)+48))
	ck = *(*int32)(unsafe.Add(a, uint32(d)+64))
	if cj|ck != 0 {
		goto bo
	}
	if U != 2 {
		goto m
	}
	cl = 0
	if ci&1 == cl {
		goto m
	}
	cm = cl
bp:
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cj
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ck
	gr = *(*int64)(unsafe.Add(a, uint32(d)+36))
	gs = *(*int64)(unsafe.Add(a, uint32(d)+52))
	*(*int64)(unsafe.Add(a, uint32(d)+36)) = gs
	*(*int64)(unsafe.Add(a, uint32(d)+52)) = gr
	fw = cm & 1
	*(*uint8)(unsafe.Add(a, uint32(d)+68)) = uint8(fw)
m:
	cn = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if cn != 0 {
		goto bq
	}
	co = 127
br:
	u = co & 255
	fz = m.G0
	R = fz - 16
	m.G0 = R
	m.StepsLeft = b - 1
	fA = Fn914(m, 25349928, R)
	a = m.M
	b = m.StepsLeft
	if uint32(u) < 127 {
		goto bs
	}
	m.StepsLeft = b - 1
	Fn10874(m, u, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	goto e
A:
	m.StepsLeft = b - 1
	Fn10874(m, ch, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	aJ = cd - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = aJ
	if aJ == 0 {
		goto B
	}
	aK = aJ
bu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(fj+aK-1))))
	if uint32((aL-127)&255) < 2 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = aK - 1
	if aL != 0 {
		goto bv
	}
	cS = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	fk = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	gj = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	cT = 9223372036854775807
	gk = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	gl = *(*int64)(unsafe.Add(a, uint32(e)))
	cU = gk + gl*1000000000
	al = cU - cS
	if uint64(cT) <= uint64(al) {
		goto bw
	}
	cV = al
bx:
	if 0 < al {
		goto by
	}
	cW = al
bz:
	if uint64(cS) < uint64(cU) {
		goto bA
	}
	cX = cW
bB:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = gj + cX
	ce = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ce == 0 {
		goto bC
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(fn+ce-1))))
	m.StepsLeft = b - 1
	fp = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	gp = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	gq = *(*int64)(unsafe.Add(a, uint32(e)))
	a3 = gp + gq*1000000000
	Q = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if fo == 127 {
		goto bD
	}
	if Q == 0 {
		goto bE
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(fq+Q-1))))
	if 127 <= uint32(aM) {
		ch = aM
		goto A
	}
	cY = *(*int64)(unsafe.Add(a, uint32(c - -64 + aM<<3)))
	if uint64(cY) <= uint64(a3) {
		goto bF
	}
	fr = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(fr)
	ab = Q
	am = cY
n:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	ft = 0
	*(*uint8)(unsafe.Add(a, uint32(fs+ab))) = uint8(ft)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = am
	fu = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = fu + 1
bG:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if cf != 0 {
		aK = cf
		goto bu
	}
B:
	m.G0 = e + 16
	goto bt
bv:
	m.StepsLeft = b - 1
	Fn3730(m, c, aL)
	a = m.M
	b = m.StepsLeft
	goto bG
bw:
	cV = cT
	goto bx
by:
	cW = int64(-9223372036854775807 - 1)
	goto bz
bA:
	cX = cV
	goto bB
bC:
	m.StepsLeft = b - 1
	fl = Fn914(m, 25349928, e)
	a = m.M
	b = m.StepsLeft
	gm = int64(*(*int32)(unsafe.Add(a, uint32(e)+8)))
	gn = *(*int64)(unsafe.Add(a, uint32(e)))
	fm = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	ab = fm
	am = gm + gn*1000000000
	goto n
bD:
	ab = Q
	am = a3
	goto n
bE:
	ch = 127
	goto A
bF:
	ab = Q
	am = a3
	goto n
bo:
	cm = ci ^ 1
	goto bp
bq:
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(fx+cn-1))))
	co = fy
	goto br
bH:
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if fD != 0 {
		goto f
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if cx == 0 {
		goto f
	}
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(fE+cx-1))))
	if fF != 128 {
		goto f
	}
	fG = m.G0
	f = fG - 16
	m.G0 = f
	cy = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if cy != 0 {
		goto bI
	}
	cB = 0
	m.StepsLeft = b - 1
	Fn10874(m, cB, cB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	cw = 0
	m.StepsLeft = b - 1
	Fn10874(m, cw, cw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	cv = 0
	m.StepsLeft = b - 1
	Fn10874(m, cv, cv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bs:
	gt = int64(*(*int32)(unsafe.Add(a, uint32(R)+8)))
	gu = *(*int64)(unsafe.Add(a, uint32(R)))
	cZ = gt + gu*1000000000
	cp = c - -64 + u<<3
	a4 = *(*int64)(unsafe.Add(a, uint32(cp)))
	if uint64(cZ) < uint64(a4) {
		goto bL
	}
	an = cZ
bM:
	if u != 0 {
		goto bN
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = an
	cr = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cr == 0 {
		goto bJ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = cr - 1
	gv = *(*int64)(unsafe.Add(a, uint32(c)+64))
	a5 = gv
bO:
	c0 = 9223372036854775807
	ao = an - a5
	if uint64(c0) <= uint64(ao) {
		goto bP
	}
	c1 = ao
bQ:
	if 0 < ao {
		goto bR
	}
	c2 = ao
bS:
	if uint64(a5) < uint64(an) {
		goto bT
	}
	a6 = c2
bU:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cs != 0 {
		goto bV
	}
bW:
	*(*int64)(unsafe.Add(a, uint32(cp))) = 0
	cu = c + u<<3
	gx = *(*int64)(unsafe.Add(a, uint32(cu)+1104))
	*(*int64)(unsafe.Add(a, uint32(cu)+1104)) = gx + a6
	m.G0 = R + 16
	goto bH
bL:
	fB = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(fB)
	an = a4
	goto bM
bN:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cq == 0 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = cq - 1
	a5 = a4
	goto bO
bP:
	c1 = c0
	goto bQ
bR:
	c2 = int64(-9223372036854775807 - 1)
	goto bS
bT:
	a6 = c1
	goto bU
bV:
	fC = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ct = fC + cs*2176 + u<<3 - 2072
	gw = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int64)(unsafe.Add(a, uint32(ct))) = gw + a6
	goto bW
f:
	m.G0 = l + 16
	m.StepsLeft = b
	return 1
C:
	m.StepsLeft = b - 1
	Fn10874(m, cC, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	aN = cy - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = aN
	if aN == 0 {
		goto D
	}
	aO = aN
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fH = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(fH+aO-1))))
	if uint32((aP-127)&255) < 2 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = aO - 1
	if aP != 0 {
		goto bY
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	fI = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	gy = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	c4 = 9223372036854775807
	gz = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	gA = *(*int64)(unsafe.Add(a, uint32(f)))
	c5 = gz + gA*1000000000
	ap = c5 - c3
	if uint64(c4) <= uint64(ap) {
		goto bZ
	}
	c6 = ap
b0:
	if 0 < ap {
		goto b1
	}
	c7 = ap
b2:
	if uint64(c3) < uint64(c5) {
		goto b3
	}
	c8 = c7
b4:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = gy + c8
	cz = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cz == 0 {
		goto b5
	}
	fL = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(fL+cz-1))))
	m.StepsLeft = b - 1
	fN = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	gD = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	gE = *(*int64)(unsafe.Add(a, uint32(f)))
	a7 = gD + gE*1000000000
	S = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if fM == 127 {
		goto b6
	}
	if S == 0 {
		goto b7
	}
	fO = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(fO+S-1))))
	if 127 <= uint32(aQ) {
		cC = aQ
		goto C
	}
	c9 = *(*int64)(unsafe.Add(a, uint32(c - -64 + aQ<<3)))
	if uint64(c9) <= uint64(a7) {
		goto b8
	}
	fP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(fP)
	ac = S
	aq = c9
o:
	fQ = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	fR = 0
	*(*uint8)(unsafe.Add(a, uint32(fQ+ac))) = uint8(fR)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = aq
	fS = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = fS + 1
b9:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if cA != 0 {
		aO = cA
		goto bX
	}
D:
	m.G0 = f + 16
	goto f
bY:
	m.StepsLeft = b - 1
	Fn3730(m, c, aP)
	a = m.M
	b = m.StepsLeft
	goto b9
bZ:
	c6 = c4
	goto b0
b1:
	c7 = int64(-9223372036854775807 - 1)
	goto b2
b3:
	c8 = c6
	goto b4
b5:
	m.StepsLeft = b - 1
	fJ = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	gB = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	gC = *(*int64)(unsafe.Add(a, uint32(f)))
	fK = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	ac = fK
	aq = gB + gC*1000000000
	goto o
b6:
	ac = S
	aq = a7
	goto o
b7:
	cC = 127
	goto C
b8:
	ac = S
	aq = a7
	goto o
}
func Fn3775(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cs, ct, cu, cv, c, Z, cw, cx, aK, cy, cz, cA, aL, j, cB, cC int32
	var q, cD, aM, cE, aN, aO, aP, cF, aQ, aR, aS, aT, aU, cG, cH, cI int32
	var cJ, cK, r, aV, cL, cM, aW, cN, s, aX, cO, aY, cP, aZ, a0, cQ int32
	var t, cR, aa, cS, cT, n, cU, h, a1, cV, cW, cX, cY, cZ, a2, u int32
	var c0, ab, c1, C, c2, c3, a3, c4, c5, d, c6, k, e, c7, c8, c9 int32
	var ac, a4, a5, da, db, dc, dd, de, D, df, a6, dg, dh, di, g, ad int32
	var dj, dk, dl, dm, E, dn, do, a7, dp, dq, dr, ae, a8, ds, a9, ba int32
	var af, ag, ah, dt, du, bb, dv, dw, dx, F, ai, dy, bc, dz, dA, bd int32
	var dB, be, dC, bf, v, G, bg, dD, aj, H, l, dE, bh, ak, al, I int32
	var dF, o, am, dG, J, w, dH, bi, bj, K, bk, dI, bl, bm, dJ, bn int32
	var bo, an, ao, bp, ap, bq, br, dK, bs, bt, dL, aq, bu, bv, bw, bx int32
	var by, L, bz, bA, N, ar, bB, bC, as, bD, bE, bF, at, bG, bH, bI int32
	var au, av, dM, bJ, bK, bL, dN, bM, bN, dO, dP, bO, bP, x, O, bQ int32
	var dQ, dR, i, aw, dS, dT, ax, P, dU, dV, y, bR, dW, dX, bS, p int32
	var dY, z, dZ, bT, d0, bU, bV, bW, d1, bX, bY, bZ, b0, d2, b1, d3 int32
	var d4, d5, f, b2, ay, az, d6, aA, d7, b3, d8, d9, ea, eb, ec, A int32
	var ed, aB, ee, Q, ef, eg, eh, b4, b5, b6, B, b7, ei, R, ej int32
	var ek, el, b8, aC, S, em, aD, b9, T, ca, cb, aE, en, eo, ep, eq int64
	var er, es, aF, cc, U, et, cd, ce, cf, cg, eu, ev, ew, ex, ey, ez int64
	var ch, aG, V, eA, aH, ci, W, cj, ck, aI, eB, eC, cl, eD, cm, eE int64
	var eF, cn, X, co, cp, cq, eG, eH, eI, eJ, aJ, cr, Y int64
	_, _, _, _, _, _, _, _ = cD, cV, cZ, dw, dZ, d7, d8, ec
	cs = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	if cs != 0 {
		goto r
	}
	b7 = 0
	ei = m.G0
	R = ei - 16
	m.G0 = R
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = b7
	*(*int32)(unsafe.Add(a, uint32(R))) = b7
	m.StepsLeft = b - 1
	ej = Fn10873(m, 8584077, R)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = ej
	base.Wasm_trap_unreachable()
	for {
	}
r:
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if cv != 4 {
		B = 1
		goto b
	}
	c = l0 + 144
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if Z == 0 {
		goto c
	}
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(cw+Z-1))))
	if cx != 0 {
		goto c
	}
	aK = Z
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	aL = 1
	j = int32(*(*uint8)(unsafe.Add(a, uint32(cA+aK-aL))))
	*(*uint8)(unsafe.Add(a, uint32(cy+cz))) = uint8(j)
	cB = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = cB + aL
	cC = m.G0
	q = cC - 16
	m.G0 = q
	m.StepsLeft = b - 1
	cD = Fn914(m, 25349928, q)
	a = m.M
	b = m.StepsLeft
	if uint32(j) < 127 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn10874(m, j, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return B
c:
	cK = m.G0
	r = cK - 16
	m.G0 = r
	switch int32(-31) {
	case 0:
		goto u
	case 1:
		n = 128
		goto d
	default:
	}
	aV = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aV != 0 {
		goto v
	}
	aW = 127
w:
	cN = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	s = cN
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(s) {
		goto y
	}
	aX = s << 4
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[17]))))
	if cO == aW {
		n = s
		goto d
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(aX)+uint32(_consts[18]))))
	if aY != 127 {
		s = aY
		goto x
	}
	m.StepsLeft = b - 1
	cP = Fn3719(m, 35)
	a = m.M
	b = m.StepsLeft
	aZ = 66
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if a0 == 0 {
		aa = aZ
		goto j
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	t = int32(*(*uint8)(unsafe.Add(a, uint32(cQ+a0-1))))
	if base.B2i32(t == 0)|base.B2i32(t == 127) != 0 {
		aa = aZ
		goto j
	}
	if 127 <= uint32(t) {
		goto z
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(t<<4)+uint32(_consts[19]))))
	aa = cR
j:
	m.StepsLeft = b - 1
	cS = Fn3719(m, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = cS
	*(*int32)(unsafe.Add(a, uint32(r))) = cP
	m.StepsLeft = b - 1
	cT = Fn10873(m, 8451942, r)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = cT
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	cI = 128
	*(*uint8)(unsafe.Add(a, uint32(cG+cH))) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	*(*int32)(unsafe.Add(a, uint32(l0)+2404)) = cJ + 1
	goto c
B:
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if aU != 0 {
		aK = aU
		goto s
	}
	goto A
C:
	aT = 0
	m.StepsLeft = b - 1
	Fn10874(m, aT, aT)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
D:
	aS = 0
	m.StepsLeft = b - 1
	Fn10874(m, aS, aS)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	ek = int64(*(*int32)(unsafe.Add(a, uint32(q)+8)))
	el = *(*int64)(unsafe.Add(a, uint32(q)))
	b8 = ek + el*1000000000
	aM = c - -64 + j<<3
	aC = *(*int64)(unsafe.Add(a, uint32(aM)))
	if uint64(b8) < uint64(aC) {
		goto E
	}
	S = b8
F:
	if j != 0 {
		goto G
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = S
	aO = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aO == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aO - 1
	em = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aD = em
H:
	b9 = 9223372036854775807
	T = S - aD
	if uint64(b9) <= uint64(T) {
		goto I
	}
	ca = T
J:
	if 0 < T {
		goto K
	}
	cb = T
L:
	if uint64(aD) < uint64(S) {
		goto M
	}
	aE = cb
N:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if aP != 0 {
		goto O
	}
P:
	*(*int64)(unsafe.Add(a, uint32(aM))) = 0
	aR = c + j<<3
	eo = *(*int64)(unsafe.Add(a, uint32(aR)+1104))
	*(*int64)(unsafe.Add(a, uint32(aR)+1104)) = eo + aE
	m.G0 = q + 16
	goto B
E:
	cE = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(cE)
	S = aC
	goto F
G:
	aN = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if aN == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = aN - 1
	aD = aC
	goto H
I:
	ca = b9
	goto J
K:
	cb = int64(-9223372036854775807 - 1)
	goto L
M:
	aE = ca
	goto N
O:
	cF = *(*int32)(unsafe.Add(a, uint32(c)+48))
	aQ = cF + aP*2176 + j<<3 - 2072
	en = *(*int64)(unsafe.Add(a, uint32(aQ)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = en + aE
	goto P
Q:
	cU = m.G0
	h = cU - 16
	m.G0 = h
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if a1 == 0 {
		goto R
	}
	cX = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(cX+a1-1))))
	m.StepsLeft = b - 1
	cZ = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	er = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	es = *(*int64)(unsafe.Add(a, uint32(h)))
	aF = er + es*1000000000
	a2 = 127
	u = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cY == a2 {
		goto S
	}
	if u == 0 {
		a3 = a2
		goto k
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(c0+u-1))))
	if 127 <= uint32(ab) {
		a3 = ab
		goto k
	}
	cc = *(*int64)(unsafe.Add(a, uint32(c - -64 + ab<<3)))
	if uint64(cc) <= uint64(aF) {
		goto T
	}
	c1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(c1)
	C = u
	U = cc
e:
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(c2+C))) = uint8(n)
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = c3 + 1
	if 127 <= uint32(n) {
		goto U
	}
	*(*int64)(unsafe.Add(a, uint32(c+n<<3)+64)) = U
	m.G0 = h + 16
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3592)))
	if c4 == 0 {
		goto l
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	d = *(*int32)(unsafe.Add(a, uint32(c5)+uint32(_consts[23])))
	c6 = m.G0
	k = c6 - 16
	m.G0 = k
	e = l0 + 3568
	c7 = *(*int32)(unsafe.Add(a, uint32(e)))
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if c7 != c8 {
		goto m
	}
V:
	aj = 0
	H = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = aj
	l = *(*int32)(unsafe.Add(a, uint32(H)+8))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	if l != 0 {
		goto W
	}
	bh = aj
X:
	ak = bh << 2
	al = l + ak
	I = al + ak
	if l == 0 {
		J = aj
		w = al
		goto f
	}
	dF = *(*int32)(unsafe.Add(a, uint32(l)))
	if 1 < uint32(dF) {
		J = l
		w = al
		goto f
	}
	o = l + 4
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = o + ak
	if uint32(I) <= uint32(am) {
		J = o
		w = am
		goto f
	}
	dG = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(dG) < 2 {
		o = o + 4
		goto Y
	}
	J = o
	w = am
f:
	if w != I {
		goto Z
	}
	ax = l
aa:
	if ax != 0 {
		goto ab
	}
ac:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	P = 1
g:
	m.G0 = k + 16
	if P == 0 {
		y = 0
		goto ad
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3592)))
	if dU == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3776(m, e)
	a = m.M
	b = m.StepsLeft
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+3592)) = uint8(dV)
l:
	y = 1
ad:
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if bR != 0 {
		goto ae
	}
	bS = 127
af:
	p = bS & 255
	dY = m.G0
	z = dY - 16
	m.G0 = z
	m.StepsLeft = b - 1
	dZ = Fn914(m, 25349928, z)
	a = m.M
	b = m.StepsLeft
	if uint32(p) < 127 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn10874(m, p, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
y:
	m.StepsLeft = b - 1
	Fn10874(m, s, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.G0 = r + 16
	goto Q
u:
	n = 127
	goto d
v:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(cL+aV-1))))
	aW = cM
	goto w
z:
	m.StepsLeft = b - 1
	Fn10874(m, t, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
U:
	m.StepsLeft = b - 1
	Fn10874(m, n, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.StepsLeft = b - 1
	Fn10874(m, a3, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	m.StepsLeft = b - 1
	cV = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	ep = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	eq = *(*int64)(unsafe.Add(a, uint32(h)))
	cW = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	C = cW
	U = ep + eq*1000000000
	goto e
S:
	C = u
	U = aF
	goto e
T:
	C = u
	U = aF
	goto e
ah:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	et = *(*int64)(unsafe.Add(a, uint32(l2)))
	cd = et - 1
	*(*int64)(unsafe.Add(a, uint32(l2))) = cd
	if 0 < cd {
		goto n
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+43)))
	if c9&1 != 0 {
		goto n
	}
	ac = 0
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	if a4 == 1 {
		P = ac
		goto g
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if a5 == 0 {
		goto o
	}
	da = 0
	db = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5)))))
	if db == da {
		goto o
	}
	dc = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+40)) = uint8(dc)
o:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+40)))
	if dd != 0 {
		P = ac
		goto g
	}
	if a4 == 0 {
		goto ai
	}
aj:
	*(*int64)(unsafe.Add(a, uint32(l2))) = 1000
n:
	di = *(*int32)(unsafe.Add(a, uint32(e)))
	g = *(*int32)(unsafe.Add(a, uint32(di)))
	ad = g & -1048576
	dj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if dj != 0 {
		goto h
	}
	dk = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	if dl != 4 {
		goto h
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if dm&8 == 0 {
		goto a
	}
	E = g & -1048576
	dn = *(*int32)(unsafe.Add(a, uint32(E)))
	if dn == 0 {
		goto ak
	}
	do = *(*int32)(unsafe.Add(a, uint32(g-8)))
	a7 = do & -4
al:
	dp = *(*int32)(unsafe.Add(a, uint32(a7)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+12))
	if int32(1)<<(uint(dq)%32)&28 == 0 {
		goto a
	}
	dr = *(*int32)(unsafe.Add(a, uint32(E)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(dr)+3752))
	if ae == 0 {
		goto a
	}
	a8 = int32(uint32(g) >> 3)
	ds = *(*int32)(unsafe.Add(a, uint32(g&-4096)+16))
	a9 = 5
	ba = a8&511 + ds<<(uint(a9)%32)
	af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if uint32(af<<(uint(a9)%32)) <= uint32(ba+1) {
		goto a
	}
	ag = int32(uint32(ba) >> 5)
	if uint32(af) <= uint32(ag) {
		goto am
	}
	ah = int32(1) << (uint(a8) % 32)
	dt = *(*int32)(unsafe.Add(a, uint32(ae)))
	du = *(*int32)(unsafe.Add(a, uint32(dt+ag<<2)))
	if ah&du == 0 {
		goto a
	}
	bb = E + int32(uint32(g)>>6)&16380 - 192
	dv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)))))
	if dv&ah != 0 {
		goto a
	}
	dw = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bb))), base.Ui32(ah)))
a:
	dx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ad+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(dx)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ai = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(ai))))
	if dy&1 != 0 {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(ai))) = 0
ao:
	dA = *(*int32)(unsafe.Add(a, uint32(F)+12))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = dA - bd
	*(*uint8)(unsafe.Add(a, uint32(e)+21)) = uint8(bd)
h:
	dB = *(*int32)(unsafe.Add(a, uint32(e)))
	be = 4
	dC = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bf = *(*int32)(unsafe.Add(a, uint32(e)+8))
	v = dB + be
	G = dC + be
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e))) = v
	if uint32(bf) <= uint32(v) {
		goto aq
	}
	bg = 4
	dD = *(*int32)(unsafe.Add(a, uint32(G)))
	if uint32(dD) < 2 {
		v = v + bg
		G = G + bg
		goto ap
	}
aq:
	if v != bf {
		goto m
	}
	goto V
ai:
	de = m.G0
	D = de - 16
	m.G0 = D
	df = *(*int32)(unsafe.Add(a, _consts[24]))
	m.StepsLeft = b - 1
	a6 = Fn918(m, df, 1, D+8)
	a = m.M
	b = m.StepsLeft
	if a6 != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 0
	ce = *(*int64)(unsafe.Add(a, uint32(D)+8))
	cf = 1000000000
	cg = base.I64_div_u_s(ce, cf)
	*(*int64)(unsafe.Add(a, uint32(k))) = cg
	eu = ce - cg*cf
	*(*uint32)(unsafe.Add(a, uint32(k)+8)) = uint32(eu)
as:
	m.G0 = D + 16
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	if dh != 0 {
		goto ah
	}
	ev = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	ew = int64(*(*int32)(unsafe.Add(a, uint32(k)+8)))
	ex = *(*int64)(unsafe.Add(a, uint32(k)))
	if uint64(ev) <= uint64(ew+ex*1000000000) {
		P = ac
		goto g
	}
	goto aj
ar:
	dg = m.G1
	*(*int32)(unsafe.Add(a, uint32(dg+40))) = a6
	goto as
am:
	m.StepsLeft = b - 1
	Fn10874(m, ag, af)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	a7 = E + 32
	goto al
an:
	bc = 1
	*(*int32)(unsafe.Add(a, uint32(ai))) = bc
	dz = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = dz + bc
	goto ao
W:
	bh = int32(1) << (uint(32-dE) % 32)
	goto X
Z:
	dH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bi = J
	bj = dH
	K = w
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = *(*int32)(unsafe.Add(a, uint32(K)))
	dI = *(*int32)(unsafe.Add(a, uint32(bk)))
	bl = 192
	if dI&bl == bl {
		goto au
	}
	bm = 20
av:
	dJ = *(*int32)(unsafe.Add(a, uint32(bk+bm)))
	bn = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	an = 32 - bo
	ao = int32(1) << (uint(an) % 32)
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp != 0 {
		goto aw
	}
	ap = 0
ax:
	if uint32(int32(uint32(ap*3)>>2)) <= uint32(bj+bn) {
		goto ay
	}
	aq = bp
	bu = bo
	bv = an
	bw = ao
az:
	bx = -2
	by = dJ * -1640531527
	if uint32(by) <= 1 {
		goto aA
	}
	L = by & bx
aB:
	bz = int32(uint32(L) >> (uint(bu) % 32))
	bA = 2
	N = aq + bz<<(uint(bA)%32)
	ar = *(*int32)(unsafe.Add(a, uint32(N)))
	if uint32(ar) < uint32(bA) {
		goto aC
	}
	bC = -1
	as = 1
	bD = N
	bE = ar
	bF = bz
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	at = 1
	*(*int32)(unsafe.Add(a, uint32(bD))) = bE | at
	bG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bH = (as + bF) & int32(int64(bC<<(uint(bv)%32))^int64(bC))
	bI = bH << 2
	au = bG + bI
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(at) < uint32(av) {
		as = as + at
		bD = au
		bE = av
		bF = bH
		goto aD
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bJ = au
	bK = av
	bL = bG + int32(1)<<(uint(32-dM)%32)<<2 + bI
aE:
	if bK == 1 {
		goto aF
	}
	bN = L
aG:
	*(*int32)(unsafe.Add(a, uint32(bJ))) = bN
	dO = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = dO
	dP = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bO = dP + 1
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = bO
	bP = 4
	x = K + bP
	O = bi + bP
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(I) <= uint32(x) {
		goto aI
	}
	bQ = 4
	dQ = *(*int32)(unsafe.Add(a, uint32(O)))
	if uint32(dQ) < 2 {
		x = x + bQ
		O = O + bQ
		goto aH
	}
aI:
	if x != I {
		bi = O
		bj = bO
		K = x
		goto at
	}
	dT = *(*int32)(unsafe.Add(a, uint32(H)+8))
	ax = dT
	goto aa
aJ:
	dR = m.G0
	i = dR - 1056
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8466896
	aw = i + 32
	m.StepsLeft = b - 1
	Fn3720(m, aw, 8452071, i+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(i))) = aw
	dS = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Fn973(m, dS, 8631474, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aw
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	goto aJ
au:
	bm = 28
	goto av
aw:
	ap = ao
	goto ax
ay:
	bq = 2
	if uint32(bn) < uint32(int32(uint32(ap)>>(uint(bq)%32))) {
		goto aL
	}
	br = ao
aM:
	m.StepsLeft = b - 1
	dK = Fn3768(m, d, br)
	a = m.M
	b = m.StepsLeft
	if dK == 2 {
		goto aK
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bt = 32 - bs
	dL = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = dL
	bu = bs
	bv = bt
	bw = int32(1) << (uint(bt) % 32)
	goto az
aL:
	br = bq << (uint(an) % 32)
	goto aM
aA:
	L = bx
	goto aB
aC:
	if aq != 0 {
		goto aN
	}
	bB = 0
aO:
	bJ = N
	bK = ar
	bL = N + bB<<2
	goto aE
aN:
	bB = bw
	goto aO
aF:
	dN = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bM = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = dN - bM
	bN = L | bM
	goto aG
ab:
	m.StepsLeft = b - 1
	Fn1062(m, ax)
	a = m.M
	b = m.StepsLeft
	goto ac
ae:
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+2384))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW+bR-1))))
	bS = dX
	goto af
aP:
	d2 = *(*int32)(unsafe.Add(a, uint32(l0)+2388))
	if d2 != 0 {
		B = y
		goto b
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l0)+2404))
	if b1 == 0 {
		B = y
		goto b
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+2400))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3+b1-1))))
	if d4 != 128 {
		B = y
		goto b
	}
	d5 = m.G0
	f = d5 - 16
	m.G0 = f
	b2 = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if b2 != 0 {
		goto aQ
	}
	b5 = 0
	m.StepsLeft = b - 1
	Fn10874(m, b5, b5)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	b0 = 0
	m.StepsLeft = b - 1
	Fn10874(m, b0, b0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aS:
	bZ = 0
	m.StepsLeft = b - 1
	Fn10874(m, bZ, bZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	ey = int64(*(*int32)(unsafe.Add(a, uint32(z)+8)))
	ez = *(*int64)(unsafe.Add(a, uint32(z)))
	ch = ey + ez*1000000000
	bT = c - -64 + p<<3
	aG = *(*int64)(unsafe.Add(a, uint32(bT)))
	if uint64(ch) < uint64(aG) {
		goto aT
	}
	V = ch
aU:
	if p != 0 {
		goto aV
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = V
	bV = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bV == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bV - 1
	eA = *(*int64)(unsafe.Add(a, uint32(c)+64))
	aH = eA
aW:
	ci = 9223372036854775807
	W = V - aH
	if uint64(ci) <= uint64(W) {
		goto aX
	}
	cj = W
aY:
	if 0 < W {
		goto aZ
	}
	ck = W
a0:
	if uint64(aH) < uint64(V) {
		goto a1
	}
	aI = ck
a2:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if bW != 0 {
		goto a3
	}
a4:
	*(*int64)(unsafe.Add(a, uint32(bT))) = 0
	bY = c + p<<3
	eC = *(*int64)(unsafe.Add(a, uint32(bY)+1104))
	*(*int64)(unsafe.Add(a, uint32(bY)+1104)) = eC + aI
	m.G0 = z + 16
	goto aP
aT:
	d0 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(d0)
	V = aG
	goto aU
aV:
	bU = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if bU == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = bU - 1
	aH = aG
	goto aW
aX:
	cj = ci
	goto aY
aZ:
	ck = int64(-9223372036854775807 - 1)
	goto a0
a1:
	aI = cj
	goto a2
a3:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+48))
	bX = d1 + bW*2176 + p<<3 - 2072
	eB = *(*int64)(unsafe.Add(a, uint32(bX)))
	*(*int64)(unsafe.Add(a, uint32(bX))) = eB + aI
	goto a4
a5:
	B = y
	goto b
p:
	m.StepsLeft = b - 1
	Fn10874(m, b6, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aQ:
	ay = b2 - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = ay
	if ay == 0 {
		goto q
	}
	az = ay
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(d6+az-1))))
	if uint32((aA-127)&255) < 2 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = az - 1
	if aA != 0 {
		goto a7
	}
	cl = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	d7 = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	eD = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	cm = 9223372036854775807
	eE = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	eF = *(*int64)(unsafe.Add(a, uint32(f)))
	cn = eE + eF*1000000000
	X = cn - cl
	if uint64(cm) <= uint64(X) {
		goto a8
	}
	co = X
a9:
	if 0 < X {
		goto ba
	}
	cp = X
bb:
	if uint64(cl) < uint64(cn) {
		goto bc
	}
	cq = cp
bd:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = eD + cq
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if b3 == 0 {
		goto be
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(ea+b3-1))))
	m.StepsLeft = b - 1
	ec = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	eI = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	eJ = *(*int64)(unsafe.Add(a, uint32(f)))
	aJ = eI + eJ*1000000000
	A = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if eb == 127 {
		goto bf
	}
	if A == 0 {
		goto bg
	}
	ed = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(ed+A-1))))
	if 127 <= uint32(aB) {
		b6 = aB
		goto p
	}
	cr = *(*int64)(unsafe.Add(a, uint32(c - -64 + aB<<3)))
	if uint64(cr) <= uint64(aJ) {
		goto bh
	}
	ee = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(ee)
	Q = A
	Y = cr
i:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	eg = 0
	*(*uint8)(unsafe.Add(a, uint32(ef+Q))) = uint8(eg)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = Y
	eh = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = eh + 1
bi:
	b4 = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if b4 != 0 {
		az = b4
		goto a6
	}
q:
	m.G0 = f + 16
	goto a5
a7:
	m.StepsLeft = b - 1
	Fn3730(m, c, aA)
	a = m.M
	b = m.StepsLeft
	goto bi
a8:
	co = cm
	goto a9
ba:
	cp = int64(-9223372036854775807 - 1)
	goto bb
bc:
	cq = co
	goto bd
be:
	m.StepsLeft = b - 1
	d8 = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	eG = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	eH = *(*int64)(unsafe.Add(a, uint32(f)))
	d9 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	Q = d9
	Y = eG + eH*1000000000
	goto i
bf:
	Q = A
	Y = aJ
	goto i
bg:
	b6 = 127
	goto p
bh:
	Q = A
	Y = aJ
	goto i
}
func Fn4021(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c8, d, c9, C, aY, da, db, f, aZ, i, a0, W, X, dc, a1, j int32
	var dd, a2, Y, de, n, a3, D, Z, h, a4, aa, df, t, dg, a5, ab int32
	var a6, a7, dh, di, dj, dk, ac, a8, a9, ba, bb, p, q, bc, ad, dl int32
	var bd, dm, be, dn, do, E, ae, bf, bg, af, bh, bi, dp, dq, dr, bj int32
	var bk, bl, ag, ah, bm, bn, ds, ai, bo, bp, F, u, bq, dt, G, H int32
	var aj, ak, br, bs, bt, I, du, dv, J, al, am, an, dw, dx, ao, o int32
	var dy, ap, aq, dz, bu, dA, dB, dC, dD, c, v, K, bv, dE, bw, ar int32
	var w, bx, g, as, x, y, z, e, A, k, at, by, bz, bA, r, au int32
	var av, bB, aw, dF, bC, bD, bE, ax, bF, bG, s, dG, bH, bI, bJ, dH int32
	var bK, bL, dI, bM, bN, dJ, bO, bP, bQ, dK, bR, bS, ay, az, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, B, b1, b2, b3, b4, aA, b5, b6, b7, L int32
	var N, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, O, P, cj, ck int32
	var cl, cm, aB, cn, aC, co, cp, dL, Q, cq, dM, R, cr, S, aD, aE int32
	var aF, dN, cs, ct, cu, dO, cv, aG, cw, cx, dP, dQ, cy, aH, aI, cz int32
	var aJ, cA, cB, cC, cD, aK, cE, cF, aL, cG, aM, aN, aO, T, cH, aP int32
	var cI, cJ, cK, cL, cM, cN, cO, cP, cQ, aQ, aR, aS, cR, aT, cS, cT int32
	var cU, cV, U, V, cW, cX, dR, cY, aU, aV, aW, cZ, dS, c0, c1, c2 int32
	var dT, dU, l int32
	var c3, aX, c4, dV, dW, dX, dY, dZ, c5, d0, d1, d2, d3, d4, d5, c6 int64
	var c7 int64
	c8 = m.G0
	d = c8 - 32
	m.G0 = d
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+48)))
	if c9 != 0 {
		l = d
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	da = *(*int32)(unsafe.Add(a, uint32(aY)+8))
	if da <= 0 {
		goto o
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	if db != 0 {
		goto p
	}
	f = 65535
q:
	aZ = l1 + 4
	i = l3
	a0 = aY
	W = C
	X = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dc = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = dc + X*12
	j = *(*int32)(unsafe.Add(a, uint32(a1)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	if dd == 0 {
		goto s
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(d))) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if bt == 0 {
		goto t
	}
	c = bt
u:
	v = aZ + i*12
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if K < 2 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)))
	dE = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	bw = dE
	ar = bv + 8
	w = 1
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c3 = *(*int64)(unsafe.Add(a, uint32(ar)))
	if uint32(bw+1) < uint32(base.I32_wrap_i64(c3)) {
		goto w
	}
	if w == K {
		goto d
	}
	g = w
	as = w
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)))
	aX = *(*int64)(unsafe.Add(a, uint32(x+as<<3)))
	y = base.I32_wrap_i64(int64(uint64(aX) >> 32))
	z = base.I32_wrap_i64(aX)
	e = g
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = e << 3
	k = e
	at = x - 8 + A
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	by = 0
	if k <= by {
		r = by
		goto A
	}
	c4 = *(*int64)(unsafe.Add(a, uint32(at)))
	if uint32(y+1) < uint32(base.I32_wrap_i64(c4)) {
		goto B
	}
	bz = 1
	bA = k - bz
	if uint32(z) <= uint32(base.I32_wrap_i64(int64(uint64(c4)>>32))+bz) {
		k = bA
		at = at - 8
		goto z
	}
	r = bA + 1
A:
	if e == r {
		goto C
	}
	bS = r << 3
	ay = x + bS
	az = r + 1
	if e == az {
		goto D
	}
	bX = *(*int32)(unsafe.Add(a, uint32(A+x-4)))
	if uint32(y) < uint32(bX) {
		goto E
	}
	bY = y
F:
	bZ = *(*int32)(unsafe.Add(a, uint32(ay)))
	if uint32(z) < uint32(bZ) {
		goto G
	}
	b0 = bZ
H:
	if g <= e {
		goto b
	}
	B = g - e
	if e <= r {
		goto I
	}
	cf = 0
	if e+1 != g {
		goto J
	}
	cn = cf
K:
	aC = 3
	co = cn << (uint(aC) % 32)
	cp = *(*int32)(unsafe.Add(a, uint32(c)))
	d5 = *(*int64)(unsafe.Add(a, uint32(cp+e<<(uint(aC)%32)+co)))
	*(*int64)(unsafe.Add(a, uint32(co+(cp+az<<(uint(aC)%32))))) = d5
b:
	dL = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(dL+bS))) = base.I64_extend_i32_u(b0) | base.I64_extend_i32_u(bY)<<32
	Q = g - e + r + 1
f:
	cq = as + 1
	if cq < K {
		g = Q
		as = cq
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
d:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	if dM&1 != 0 {
		goto g
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R == 0 {
		goto g
	}
	cr = *(*int32)(unsafe.Add(a, uint32(c)))
	S = cr
	aD = cr + 8
	aE = R - 1
	aF = 0
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(dN) <= uint32(f) {
		goto M
	}
	cs = 8
	ct = 1
	cu = aF + ct
	if R != cu {
		S = S + cs
		aD = aD + cs
		aE = aE - ct
		aF = cu
		goto L
	}
	dO = *(*int32)(unsafe.Add(a, uint32(l1)))
	if i < dO {
		goto N
	}
O:
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(dQ)
	l = d
a:
	m.G0 = l + 32
	m.StepsLeft = b
	return
h:
	if 0 < aU {
		goto P
	}
i:
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	c2 = 1
	dT = *(*int32)(unsafe.Add(a, uint32(c1)))
	dU = *(*int32)(unsafe.Add(a, uint32(dT)+16))
	m.StepsLeft = b - 1
	m.T0[dU].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, c1, l1, l2, cY, c2, l5-c2)
	a = m.M
	b = m.StepsLeft
	l = aV
	goto a
o:
	cY = l3
	aU = C
	aV = d
	goto h
p:
	f = 255
	goto q
Q:
	cY = U
	aU = V
	aV = d
	goto h
e:
	cW = X + 1
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	dR = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if cW < dR {
		i = U
		a0 = cX
		W = V
		X = cW
		goto r
	}
	goto Q
s:
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if C < a2 {
		goto R
	}
	Y = a2
S:
	if Y <= 0 {
		U = i
		V = W
		goto e
	}
	de = *(*int32)(unsafe.Add(a, uint32(j)+4))
	n = i
	a3 = W
	D = l1 + 13 + i*12
	Z = 0
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = aZ + n*12
	a4 = 1
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(de+Z<<(uint(a4)%32)))))
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if df&a4 != 0 {
		goto U
	}
	if uint32(f) < uint32(aa) {
		goto V
	}
	dr = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(dr)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = aa
	*(*int32)(unsafe.Add(a, uint32(h))) = f
j:
	aj = n + 1
	ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aj == ak {
		l = d
		goto a
	}
	br = Z + 1
	if Y != br {
		n = aj
		a3 = ak
		D = D + 12
		Z = br
		goto T
	}
	U = aj
	V = ak
	goto e
R:
	Y = C
	goto S
c:
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(h))) = H
	goto j
k:
	if t != 2 {
		G = F
		H = u
		goto c
	}
	bq = f & (u ^ -1)
	if bq&(bq-1) != 0 {
		G = F
		H = u
		goto c
	}
	dt = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(dt)
	G = F
	H = u
	goto c
l:
	ag = d + bj<<2
	ah = bk
	bm = bl
	bn = bb
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ds = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = bm&(ds^-1) ^ ah
	bo = ai & ah
	bp = bn - 1
	if bp != 0 {
		ag = ag + 4
		ah = bo
		bm = ai
		bn = bp
		goto W
	}
	F = bo
	u = ai
	goto k
X:
	if bb == 0 {
		F = ae
		u = E
		goto k
	}
	bj = ad + 5
	bk = ae
	bl = E
	goto l
U:
	m.StepsLeft = b - 1
	t = Fn4015(m, l0, l2, aa, d)
	a = m.M
	b = m.StepsLeft
	switch t {
	case 0:
		goto Y
	case 1:
		goto Z
	default:
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	if t < 2 {
		goto aa
	}
	a8 = 1
	a9 = t - a8
	ba = 3
	bb = a9 & ba
	if uint32(t-2) < uint32(ba) {
		goto ab
	}
	p = d + 16
	q = ac
	bc = f
	ad = 0
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = *(*int32)(unsafe.Add(a, uint32(p-12)))
	bd = -1
	dm = *(*int32)(unsafe.Add(a, uint32(p-8)))
	be = 4
	dn = *(*int32)(unsafe.Add(a, uint32(p-be)))
	do = *(*int32)(unsafe.Add(a, uint32(p)))
	E = (bc&(dl^bd) ^ q) & (dm ^ q | (dn ^ q) | (do ^ q) ^ bd)
	ae = E & q
	bf = ad + be
	if a9&-4 != bf {
		p = p + 16
		q = ae
		bc = E
		ad = bf
		goto ac
	}
	goto X
Z:
	*(*int32)(unsafe.Add(a, uint32(h))) = f
	dj = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(dj)
	dk = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = dk
	goto j
Y:
	dg = *(*int32)(unsafe.Add(a, uint32(l1)))
	if n < dg {
		goto ad
	}
ae:
	di = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(di)
	l = d
	goto a
ad:
	a5 = n
	ab = D
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(a6)
	a7 = a5 + a6
	dh = *(*int32)(unsafe.Add(a, uint32(l1)))
	if a7 < dh {
		a5 = a7
		ab = ab + 12
		goto af
	}
	goto ae
aa:
	G = ac
	H = f
	goto c
ab:
	bj = a8
	bk = ac
	bl = f
	goto l
V:
	if n < a3 {
		goto ag
	}
ah:
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(dq)
	l = d
	goto a
ag:
	bg = n
	af = D
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bh = 1
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(bh)
	bi = bg + bh
	dp = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bi < dp {
		bg = bi
		af = af + 12
		goto ai
	}
	goto ah
m:
	cU = i + 1
	cV = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cU == cV {
		l = d
		goto a
	}
	U = cU
	V = cV
	goto e
g:
	*(*int64)(unsafe.Add(a, uint32(v))) = 0
	goto m
aj:
	m.StepsLeft = b - 1
	Fn624(m, 8518415, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 2
	I = *(*int32)(unsafe.Add(a, uint32(bs)))
	du = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if uint32(du) <= 11 {
		goto ak
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J == 0 {
		goto n
	}
	al = *(*int32)(unsafe.Add(a, uint32(J)+4))
	am = (0-al)&7 + al
	an = am + 12
	dw = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if base.B2i32(uint32(dw) < uint32(an))|base.B2i32(uint32(an) < uint32(al)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = an
	if am != 0 {
		o = am
		goto al
	}
n:
	m.StepsLeft = b - 1
	dx = Fn2611(m, I, 12)
	a = m.M
	b = m.StepsLeft
	ao = dx
am:
	if ao == 0 {
		goto an
	}
	o = ao
al:
	dy = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int32)(unsafe.Add(a, uint32(d+28)))
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = aq
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = ap
	*(*int32)(unsafe.Add(a, uint32(o))) = aq
	if aq < ap {
		goto ao
	}
	bu = 0
ap:
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(j)+9)))
	if dA == 0 {
		goto aj
	}
	dB = int32(*(*int8)(unsafe.Add(a, uint32(j)+8)))
	dC = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4079(m, dB, o, 0, dC)
	a = m.M
	b = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c = dD
	goto u
an:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	m.StepsLeft = b - 1
	dv = Fn2612(m, I, 12)
	a = m.M
	b = m.StepsLeft
	ao = dv
	goto am
ao:
	m.StepsLeft = b - 1
	dz = Fn4037(m, dy, ap)
	a = m.M
	b = m.StepsLeft
	bu = dz
	goto ap
w:
	bx = w + 1
	if K != bx {
		bw = base.I32_wrap_i64(int64(uint64(c3) >> 32))
		ar = ar + 8
		w = bx
		goto v
	}
	goto d
B:
	e = k - 1
	goto y
C:
	if e < g {
		goto aq
	}
	bR = x
ar:
	*(*int64)(unsafe.Add(a, uint32(bR+e<<3))) = aX
	Q = g + 1
	goto f
aq:
	au = g - e
	av = au & 3
	if av != 0 {
		goto as
	}
	ax = au
at:
	if uint32(e-g) <= 4294967292 {
		goto au
	}
av:
	dK = *(*int32)(unsafe.Add(a, uint32(c)))
	bR = dK
	goto ar
as:
	bB = av
	aw = g << 3
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dF = *(*int32)(unsafe.Add(a, uint32(c)))
	bC = dF + aw
	bD = 8
	dV = *(*int64)(unsafe.Add(a, uint32(bC-bD)))
	*(*int64)(unsafe.Add(a, uint32(bC))) = dV
	bE = bB - 1
	if bE != 0 {
		bB = bE
		aw = aw - bD
		goto aw
	}
	ax = au - av
	goto at
au:
	bF = 3
	bG = ax + 4
	s = ax<<(uint(bF)%32) + e<<(uint(bF)%32) - 32
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = *(*int32)(unsafe.Add(a, uint32(c)))
	bH = dG + s
	bI = 32
	bJ = 24
	dW = *(*int64)(unsafe.Add(a, uint32(bH+bJ)))
	*(*int64)(unsafe.Add(a, uint32(bH+bI))) = dW
	dH = *(*int32)(unsafe.Add(a, uint32(c)))
	bK = dH + s
	bL = 16
	dX = *(*int64)(unsafe.Add(a, uint32(bK+bL)))
	*(*int64)(unsafe.Add(a, uint32(bK+bJ))) = dX
	dI = *(*int32)(unsafe.Add(a, uint32(c)))
	bM = dI + s
	bN = 8
	dY = *(*int64)(unsafe.Add(a, uint32(bM+bN)))
	*(*int64)(unsafe.Add(a, uint32(bM+bL))) = dY
	dJ = *(*int32)(unsafe.Add(a, uint32(c)))
	bO = dJ + s
	dZ = *(*int64)(unsafe.Add(a, uint32(bO)))
	*(*int64)(unsafe.Add(a, uint32(bO+bN))) = dZ
	bP = 4
	bQ = bG - bP
	if bP < bQ {
		bG = bQ
		s = s - bI
		goto ax
	}
	goto av
D:
	c5 = *(*int64)(unsafe.Add(a, uint32(ay)))
	bT = base.I32_wrap_i64(int64(uint64(c5) >> 32))
	if uint32(bT) < uint32(y) {
		goto ay
	}
	bU = bT
az:
	bV = base.I32_wrap_i64(c5)
	if uint32(z) < uint32(bV) {
		goto aA
	}
	bW = bV
aB:
	*(*int64)(unsafe.Add(a, uint32(ay))) = base.I64_extend_i32_u(bU)<<32 | base.I64_extend_i32_u(bW)
	Q = g
	goto f
ay:
	bU = y
	goto az
aA:
	bW = z
	goto aB
E:
	bY = bX
	goto F
G:
	b0 = z
	goto H
I:
	if B&1 != 0 {
		goto aC
	}
	aA = B
aD:
	if g == e+1 {
		goto b
	}
	b5 = aA << 3
	b6 = 0
	if b6 < k {
		goto aE
	}
	b7 = b6
aF:
	L = b5 + b7<<3
	N = b5 + A - 8
	b8 = aA + 2
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(c)))
	d1 = *(*int64)(unsafe.Add(a, uint32(N+b9)))
	*(*int64)(unsafe.Add(a, uint32(b9+L))) = d1
	ca = *(*int32)(unsafe.Add(a, uint32(c)))
	cb = 8
	d2 = *(*int64)(unsafe.Add(a, uint32(N+ca-cb)))
	*(*int64)(unsafe.Add(a, uint32(ca+L-cb))) = d2
	cc = 16
	cd = 2
	ce = b8 - cd
	if cd < ce {
		L = L - cc
		N = N - cc
		b8 = ce
		goto aG
	}
	goto b
aC:
	b1 = B - 1
	b2 = 3
	b3 = b1 << (uint(b2) % 32)
	b4 = *(*int32)(unsafe.Add(a, uint32(c)))
	d0 = *(*int64)(unsafe.Add(a, uint32(b4+A+b3)))
	*(*int64)(unsafe.Add(a, uint32(b3+(b4+az<<(uint(b2)%32))))) = d0
	aA = b1
	goto aD
aE:
	b7 = k
	goto aF
J:
	cg = 0
	if cg < k {
		goto aH
	}
	ch = cg
aI:
	ci = cf
	O = ch<<3 + 16
	P = A
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	ck = 8
	d3 = *(*int64)(unsafe.Add(a, uint32(cj+P)))
	*(*int64)(unsafe.Add(a, uint32(cj+O-ck))) = d3
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	d4 = *(*int64)(unsafe.Add(a, uint32(cl+P+ck)))
	*(*int64)(unsafe.Add(a, uint32(cl+O))) = d4
	cm = 16
	aB = ci + 2
	if B&-2 != aB {
		ci = aB
		O = O + cm
		P = P + cm
		goto aJ
	}
	if B&1 == 0 {
		goto b
	}
	cn = aB
	goto K
aH:
	ch = k
	goto aI
M:
	c6 = *(*int64)(unsafe.Add(a, uint32(S)))
	cy = base.I32_wrap_i64(int64(uint64(c6) >> 32))
	if uint32(f) < uint32(cy) {
		goto aK
	}
	aH = cy
aL:
	aI = base.I32_wrap_i64(c6)
	cz = aH ^ aI
	aJ = 1
	cA = int32(uint32(cz)>>(uint(aJ)%32)) | cz
	cB = int32(uint32(cA)>>2) | cA
	cC = int32(uint32(cB)>>4) | cB
	cD = int32(uint32(cC)>>8) | cC
	aK = int32(uint32(cD)>>16) | cD ^ -1
	cE = aK & aI
	cF = aH - aI + aJ
	if aF+aJ < R {
		goto aM
	}
	aT = aK
	cS = cF
	cT = cE
aN:
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = cT
	*(*int32)(unsafe.Add(a, uint32(v))) = aT
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(base.B2i32(cS == int32(1)<<(uint(base.I32_popcnt(f&(aT^-1)))%32)))
	goto m
N:
	cv = i
	aG = l1 + i*12 + 13
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = 1
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(cw)
	cx = cv + cw
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if cx < dP {
		cv = cx
		aG = aG + 12
		goto aO
	}
	goto O
aK:
	aH = f
	goto aL
aM:
	aL = aD
	cG = aE
	aM = aK
	aN = cF
	aO = cE
aP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = *(*int64)(unsafe.Add(a, uint32(aL)))
	T = base.I32_wrap_i64(c7)
	if uint32(T) <= uint32(f) {
		goto aQ
	}
	aQ = aM
	aR = aN
	aS = aO
aR:
	cR = cG - 1
	if cR != 0 {
		aL = aL + 8
		cG = cR
		aM = aQ
		aN = aR
		aO = aS
		goto aP
	}
	aT = aQ
	cS = aR
	cT = aS
	goto aN
aQ:
	cH = base.I32_wrap_i64(int64(uint64(c7) >> 32))
	if uint32(f) < uint32(cH) {
		goto aS
	}
	aP = cH
aT:
	cI = aP ^ T
	cJ = 1
	cK = int32(uint32(cI)>>(uint(cJ)%32)) | cI
	cL = int32(uint32(cK)>>2) | cK
	cM = int32(uint32(cL)>>4) | cL
	cN = int32(uint32(cM)>>8) | cM ^ -1
	cO = aO & cN
	cP = aM & cN
	cQ = cO ^ cP&T ^ cP
	aQ = cQ
	aR = aN - T + aP + cJ
	aS = cQ & cO
	goto aR
aS:
	aP = f
	goto aT
P:
	aW = l1 + 13
	cZ = aU
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if dS != 0 {
		l = aV
		goto a
	}
	c0 = cZ - 1
	if c0 != 0 {
		aW = aW + 12
		cZ = c0
		goto aU
	}
	goto i
	goto i
}
func Fn4031(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ae, c, af, v, w, l, x, ag, ah, ai, aj, d, g, ak, al, am int32
	var an, ao, ap, aq, ar, as, at, au, av, y, aw, ax, ay, z, h, i int32
	var az, aA, n, aB, aC, aD, A, aE, aF, B, C, aG, aH, aI, aJ, aK int32
	var aL, aM, aN, aO, aP, D, E, F, G, H, o, aQ, I, j, aR, aS int32
	var k, p, q, r, aT, aU, s, J, K, L, N, aV, aW, O, aX, aY int32
	var aZ, P, a0, a1, a2, Q, R, S, a3, a4, T, a5, a6, a7, a8, a9 int32
	var ba, bb, U, bc, bd, be, bf, f, t, bg, u, V, W, bh, X, bi int32
	var Y, Z, bj, bk, aa, ab, bl, bm, bn, bo, bp, ac, bq, br, bs, bt int32
	var bu, bv, bw, e int32
	var bx, by, bz, bA, bB, bC, bD, bE, bF, bG, bH, bI, bJ, bK, bL, bM int64
	var ad int64
	_, _ = ai, aj
	ae = m.G0
	c = ae - 128
	m.G0 = c
	af = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if af == 1 {
		goto h
	}
i:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch g {
	case 0:
		goto j
	case 1:
		goto k
	case 2, 3:
		goto l
	case 4:
		goto m
	default:
	}
b:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	bc = *(*int32)(unsafe.Add(a, uint32(U)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	m.StepsLeft = b - 1
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, U, l1, l2)
	a = m.M
	b = m.StepsLeft
	e = be
a:
	m.G0 = c + 128
	m.StepsLeft = b
	return e
h:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	w = *(*int32)(unsafe.Add(a, uint32(v)+8))
	l = *(*int32)(unsafe.Add(a, uint32(v)+20))
	x = 13
	m.StepsLeft = b - 1
	ag = Fn3887(m, l, 8628560, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ah = Fn3887(m, ag, 8519385, x)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ai = Fn3887(m, ah, 8629114, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4071(m, w, l0)
	a = m.M
	b = m.StepsLeft
	if l2 != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	Fn3986(m, l)
	a = m.M
	b = m.StepsLeft
	goto i
n:
	m.StepsLeft = b - 1
	aj = Fn3887(m, l, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4072(m, w, l2)
	a = m.M
	b = m.StepsLeft
	goto o
c:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1
	ad = -2
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = ad
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = ad
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if bi != 1 {
		goto p
	}
q:
	aa = base.B2i32(X != 2)
	ab = c + 116
	bl = *(*int32)(unsafe.Add(a, uint32(d)))
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+176))
	m.StepsLeft = b - 1
	m.T0[bm].(func(*base.Module, int32, int32, int32))(m, d, 87, ab)
	a = m.M
	b = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(d)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn)+28))
	m.StepsLeft = b - 1
	m.T0[bo].(func(*base.Module, int32, int32))(m, d, c+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = l1
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = -2
	m.StepsLeft = b - 1
	bp = Fn4028(m, l0, l1, l2, aa)
	a = m.M
	b = m.StepsLeft
	if bp == 1 {
		goto d
	}
	ac = c + 104
	bq = *(*int32)(unsafe.Add(a, uint32(d)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+188))
	m.StepsLeft = b - 1
	m.T0[br].(func(*base.Module, int32, int32))(m, d, ac)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(d)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+28))
	m.StepsLeft = b - 1
	m.T0[bt].(func(*base.Module, int32, int32))(m, d, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bu = Fn4028(m, l0, l1, l2, base.B2i32(aa == 0))
	a = m.M
	b = m.StepsLeft
	if bu == 1 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(d)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv)+28))
	m.StepsLeft = b - 1
	m.T0[bw].(func(*base.Module, int32, int32))(m, d, ac)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
e:
	e = 0
	goto a
f:
	if V != 2 {
		X = u
		goto c
	}
	W = 1
	m.StepsLeft = b - 1
	bh = Fn4028(m, l0, l1, l2, base.B2i32(u != 2))
	a = m.M
	b = m.StepsLeft
	if bh == W {
		e = W
		goto a
	}
	goto e
r:
	bf = m.G0
	f = bf - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8402548
	t = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, t, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = t
	bg = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Fn973(m, bg, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = t
	base.Wasm_trap_unreachable()
	for {
	}
j:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -2
	a4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	T = c + 8
	a5 = *(*int32)(unsafe.Add(a, uint32(d)))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+172))
	m.StepsLeft = b - 1
	m.T0[a6].(func(*base.Module, int32, int32, int32))(m, d, a4, T)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+188))
	m.StepsLeft = b - 1
	m.T0[a9].(func(*base.Module, int32, int32))(m, d, a7)
	a = m.M
	b = m.StepsLeft
	ba = *(*int32)(unsafe.Add(a, uint32(d)))
	bb = *(*int32)(unsafe.Add(a, uint32(ba)+28))
	m.StepsLeft = b - 1
	m.T0[bb].(func(*base.Module, int32, int32))(m, d, T)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	aP = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = aP & 3
	E = 0
	F = base.B2i32(D == E)
	G = *(*int32)(unsafe.Add(a, uint32(l0+F<<2)+28))
	if G == E {
		goto s
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(G)+12))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	Q = *(*int32)(unsafe.Add(a, uint32(a2)+20))
	if Q != 1 {
		u = g
		V = Q
		goto f
	}
	R = g
t:
	S = 1
	m.StepsLeft = b - 1
	a3 = Fn4028(m, l0, l1, l2, base.B2i32(R == 2))
	a = m.M
	b = m.StepsLeft
	if a3 != S {
		goto e
	}
	e = S
	goto a
m:
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	h = 0
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = h
	i = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	az = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(az)
	aA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aA
	n = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = n
	aB = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aB
	aC = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = aC
	bG = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bG
	bH = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bI
	bJ = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bJ
	bK = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bK
	bL = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bM
	aD = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = h
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = -2
	A = base.B2i32(h < i)
	if A == h {
		goto u
	}
v:
	B = 1
	C = i - B
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+204))
	m.StepsLeft = b - 1
	m.T0[aH].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, d, C, n, A, B, C)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)+176))
	m.StepsLeft = b - 1
	m.T0[aJ].(func(*base.Module, int32, int32, int32))(m, d, 110, n)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+28))
	m.StepsLeft = b - 1
	m.T0[aL].(func(*base.Module, int32, int32))(m, d, c+116)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(z)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	m.StepsLeft = b - 1
	aO = m.T0[aN].(func(*base.Module, int32, int32, int32) int32)(m, z, l1, c+8)
	a = m.M
	b = m.StepsLeft
	e = aO
	goto a
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	switch ak & 3 {
	case 0:
		goto w
	default:
		goto b
	case 2:
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aq = *(*int32)(unsafe.Add(a, uint32(d)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+56))
	m.StepsLeft = b - 1
	m.T0[ar].(func(*base.Module, int32, int32, int32))(m, d, ao, ap)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
	as = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = as
	at = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(at)
	bx = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = bx
	by = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = by
	bz = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bz
	bA = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = bA
	bB = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = bB
	bC = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = bC
	bD = *(*int64)(unsafe.Add(a, uint32(l2)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = bD
	bE = *(*int64)(unsafe.Add(a, uint32(l2)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = bE
	bF = *(*int64)(unsafe.Add(a, uint32(l2)+80))
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = bF
	au = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = au
	av = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = av&-4 | 1
	y = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aw = *(*int32)(unsafe.Add(a, uint32(y)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	m.StepsLeft = b - 1
	ay = m.T0[ax].(func(*base.Module, int32, int32, int32) int32)(m, y, l1, c+8)
	a = m.M
	b = m.StepsLeft
	e = ay
	goto a
w:
	al = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	am = *(*int32)(unsafe.Add(a, uint32(d)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+188))
	m.StepsLeft = b - 1
	m.T0[an].(func(*base.Module, int32, int32))(m, d, al)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
u:
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+52))
	m.StepsLeft = b - 1
	m.T0[aF].(func(*base.Module, int32, int32, int32))(m, d, i, c+116)
	a = m.M
	b = m.StepsLeft
	goto v
s:
	if D != 0 {
		goto x
	}
	H = 20
y:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l0+H))))
	if o == 0 {
		X = g
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	I = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	j = *(*int32)(unsafe.Add(a, uint32(I)))
	aR = *(*int32)(unsafe.Add(a, uint32(j)+32))
	if uint32(aR) <= 19 {
		goto z
	}
	k = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k == 0 {
		goto g
	}
	p = *(*int32)(unsafe.Add(a, uint32(k)+4))
	q = (0-p)&7 + p
	r = q + 20
	aT = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if base.B2i32(uint32(aT) < uint32(r))|base.B2i32(uint32(r) < uint32(p)) != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = r
	if q != 0 {
		J = q
		goto A
	}
g:
	m.StepsLeft = b - 1
	aU = Fn2611(m, j, 20)
	a = m.M
	b = m.StepsLeft
	s = aU
B:
	if s == 0 {
		goto r
	}
	J = s
A:
	K = 8
	if uint32(K) <= uint32(o) {
		goto C
	}
	L = o
D:
	m.StepsLeft = b - 1
	N = Fn3994(m, J, L, l1, I)
	a = m.M
	b = m.StepsLeft
	aV = *(*int32)(unsafe.Add(a, uint32(l0)))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+28))
	m.StepsLeft = b - 1
	m.T0[aW].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l0, aQ, 0, 200, N, F)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	aX = *(*int32)(unsafe.Add(a, uint32(N)+12))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)))
	P = *(*int32)(unsafe.Add(a, uint32(aZ)+20))
	if P == 1 {
		R = O
		goto t
	}
	u = O
	V = P
	goto f
x:
	H = 19
	goto y
z:
	m.StepsLeft = b - 1
	aS = Fn2612(m, j, 20)
	a = m.M
	b = m.StepsLeft
	s = aS
	goto B
C:
	L = K
	goto D
p:
	Y = *(*int32)(unsafe.Add(a, uint32(l2)))
	Z = 1
	bj = *(*int32)(unsafe.Add(a, uint32(d)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+204))
	m.StepsLeft = b - 1
	m.T0[bk].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, d, Y, c+8, Z, Z, Y)
	a = m.M
	b = m.StepsLeft
	goto q
d:
	e = 1
	goto a
}
func Fn4164(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ah, d, c, ai, aR, f, aS, aj, P, u, w, aT, ak, aU, al, v int32
	var am, aV, an, j, g, Q, aW, ao, ap, aq, ar, r, aX, aY, k, l int32
	var aZ, x, a0, as, at, R, y, e, S, au, av, aw, ax, s, ay, a1 int32
	var z, a2, a3, az, a4, T, aA, U, aB, a5, aC, t, aD, A, V, a6 int32
	var W, a7, aE, B, n, C, X, a8, D, Y, a9, aF, ba, bb, bc, bd int32
	var be, bf, bg, E, Z, aG, aH, bh, h, bi, F, G, bj, bk, i, bl int32
	var H, I, bm, bn, aI, aJ, J, o, K, bo, aa, ab, bp, aK, bq, br int32
	var bs, bt, bu, bv, bw, L, ac, aL, p, aM, bx, q, N, by, aN, ad int32
	var ae, O, aO, bz, af, bA, bB, bC, ag int32
	var aP, aQ, bD float32
	var bE, bF, bG, bH, bI, bJ, bK, bL, bM, bN, bO, bP int64
	ah = 0
	d = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if c == ah {
		j = ah
		goto b
	}
	ai = base.I32_popcnt(c)
	if uint32(ai) <= 1 {
		goto l
	}
	if uint32(d) < uint32(c) {
		f = d
		goto e
	}
	aR = base.I32_rem_u_s(d, c&255)
	f = aR
e:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)))
	aj = *(*int32)(unsafe.Add(a, uint32(aS+f<<2)))
	if aj == 0 {
		j = f
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(aj)))
	if P == 0 {
		j = f
		goto b
	}
	if 2 <= uint32(ai) {
		goto m
	}
	v = P
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = *(*int32)(unsafe.Add(a, uint32(v+4)))
	if d != am {
		goto o
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if aV == d {
		ag = v
		goto d
	}
p:
	an = *(*int32)(unsafe.Add(a, uint32(v)))
	if an != 0 {
		v = an
		goto n
	}
	j = f
b:
	m.StepsLeft = b - 1
	g = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto q
	}
	bh = m.G0
	h = bh + -64
	m.G0 = h
	bi = int32(*(*uint16)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(h)+48)) = uint16(bi)
	bE = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = bE
	bF = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = bF
	bG = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = bG
	bH = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = bH
	bI = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = bI
	bJ = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(h))) = bJ
	F = 16
	G = 32
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(F&15)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(h+G))) = uint8(bj)
	if uint32(F) < 16 {
		goto s
	}
	if 17 < uint32(G) {
		F = int32(uint32(F) >> 4)
		G = G - 1
		goto r
	}
s:
	m.StepsLeft = b - 1
	Fn10871(m, h)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	m.StepsLeft = b
	return ag + 12
l:
	f = (c - 1) & d
	goto e
m:
	u = P
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(u+4)))
	if d != w {
		goto u
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if aU == d {
		ag = u
		goto d
	}
v:
	al = *(*int32)(unsafe.Add(a, uint32(u)))
	if al != 0 {
		u = al
		goto t
	}
	j = f
	goto b
u:
	if uint32(c) <= uint32(w) {
		goto w
	}
	ak = w
x:
	if ak == f {
		goto v
	}
	j = f
	goto b
w:
	aT = base.I32_rem_u_s(w, c)
	ak = aT
	goto x
o:
	if (c-1)&am == f {
		goto p
	}
	j = f
	goto b
c:
	by = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = by + N<<2
	ad = *(*int32)(unsafe.Add(a, uint32(aN)))
	if ad == 0 {
		goto y
	}
	bB = *(*int32)(unsafe.Add(a, uint32(ad)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bB
	*(*int32)(unsafe.Add(a, uint32(ad))) = g
f:
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bC + 1
	ag = g
	goto d
a:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aM = p - 1
	if p&aM == 0 {
		goto z
	}
	if uint32(d) < uint32(p) {
		goto A
	}
	bx = base.I32_rem_u_s(d, p)
	q = p
	N = bx
	goto c
B:
	bn = *(*int32)(unsafe.Add(a, uint32(l0)))
	aI = A & V
	*(*int32)(unsafe.Add(a, uint32(bn+aI<<2))) = aD
	aJ = *(*int32)(unsafe.Add(a, uint32(t)))
	if aJ == 0 {
		goto a
	}
	J = t
	o = aJ
	K = aI
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = *(*int32)(unsafe.Add(a, uint32(o+4)))
	aa = bo & V
	if K == aa {
		goto D
	}
	ab = aa << 2
	bp = *(*int32)(unsafe.Add(a, uint32(l0)))
	aK = ab + bp
	bq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if bq != 0 {
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(aK))) = J
	L = o
	ac = aa
g:
	aL = *(*int32)(unsafe.Add(a, uint32(L)))
	if aL != 0 {
		J = L
		o = aL
		K = ac
		goto C
	}
	goto a
F:
	bk = m.G0
	i = bk + -64
	m.G0 = i
	bl = int32(*(*uint16)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(i)+48)) = uint16(bl)
	bK = *(*int64)(unsafe.Add(a, _consts[28]))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[29]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bL
	bM = *(*int64)(unsafe.Add(a, _consts[30]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bM
	bN = *(*int64)(unsafe.Add(a, _consts[31]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bN
	bO = *(*int64)(unsafe.Add(a, _consts[32]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bO
	bP = *(*int64)(unsafe.Add(a, _consts[33]))
	*(*int64)(unsafe.Add(a, uint32(i))) = bP
	if S == 0 {
		goto h
	}
	H = S
	I = 32
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(H&15)+uint32(_consts[34]))))
	*(*uint8)(unsafe.Add(a, uint32(i+I))) = uint8(bm)
	if uint32(H) < 16 {
		goto h
	}
	if 17 < uint32(I) {
		H = int32(uint32(H) >> 4)
		I = I - 1
		goto G
	}
h:
	m.StepsLeft = b - 1
	Fn10871(m, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
H:
	m.StepsLeft = b - 1
	Fn624(m, 8518470, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = Q
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = d
	*(*int32)(unsafe.Add(a, uint32(g))) = Q
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aP = base.F32_convert_i32_u(aW + 1)
	aQ = *(*float32)(unsafe.Add(a, uint32(l0)+16))
	if base.F32_gt(aP, base.F32_mul(aQ, base.F32_convert_i32_u(c))) != 0 {
		goto I
	}
	ao = c
J:
	if ao != 0 {
		q = c
		N = j
		goto c
	}
	ap = 1
	aq = base.B2i32(c&(c-ap) != 0) | base.B2i32(uint32(c) < 3) | c<<(uint(ap)%32)
	ar = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(aP, aQ)))
	if uint32(ar) < uint32(aq) {
		goto K
	}
	r = ar
L:
	if r == 1 {
		k = c
		l = 2
		goto i
	}
	if r&(r-1) == 0 {
		goto M
	}
	m.StepsLeft = b - 1
	aX = Fn606(m, r)
	a = m.M
	b = m.StepsLeft
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	k = aY
	l = aX
i:
	if uint32(l) <= uint32(k) {
		goto N
	}
	e = l
O:
	if 1073741824 <= uint32(e) {
		goto H
	}
	S = e << 2
	m.StepsLeft = b - 1
	au = Fn1061(m, S)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto F
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = au
	if av != 0 {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = e
	aw = e & 3
	ax = 0
	if 4 <= uint32(e) {
		goto R
	}
	aA = ax
S:
	U = aA << 2
	aB = aw
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a5+U))) = 0
	aC = aB - 1
	if aC != 0 {
		U = U + 4
		aB = aC
		goto T
	}
U:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if t == 0 {
		goto a
	}
	aD = l0 + 8
	A = *(*int32)(unsafe.Add(a, uint32(t+4)))
	V = e - 1
	if e&V == 0 {
		goto B
	}
	if uint32(e) <= uint32(A) {
		goto V
	}
	W = A
W:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a7+W<<2))) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if aE == 0 {
		goto a
	}
	B = t
	n = aE
	C = W
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(n+4)))
	if uint32(e) <= uint32(X) {
		goto Y
	}
	D = X
Z:
	if D == C {
		goto aa
	}
	Y = D << 2
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = Y + a9
	ba = *(*int32)(unsafe.Add(a, uint32(aF)))
	if ba == 0 {
		goto ab
	}
	bb = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc+Y)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	*(*int32)(unsafe.Add(a, uint32(n))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(l0)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf+Y)))
	*(*int32)(unsafe.Add(a, uint32(bg))) = n
	E = B
	Z = C
j:
	aG = *(*int32)(unsafe.Add(a, uint32(E)))
	if aG != 0 {
		B = E
		n = aG
		C = Z
		goto X
	}
	goto a
I:
	ao = Q
	goto J
K:
	r = aq
	goto L
M:
	k = c
	l = r
	goto i
ac:
	aH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if aH != 0 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	goto a
N:
	if uint32(k) <= uint32(l) {
		goto a
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bD = *(*float32)(unsafe.Add(a, uint32(l0)+16))
	x = base.I32_trunc_sat_f32_u(base.F32_ceil(base.F32_div(base.F32_convert_i32_u(aZ), bD)))
	if base.B2i32(uint32(k) < 3)|base.B2i32(1 < uint32(base.I32_popcnt(k))) != 0 {
		goto af
	}
	as = 1
	if uint32(x) < 2 {
		goto ag
	}
	at = as << (uint(32-base.I32_clz(x-as)) % 32)
ah:
	R = at
ai:
	if uint32(R) < uint32(l) {
		goto aj
	}
	y = R
ak:
	if uint32(k) <= uint32(y) {
		goto a
	}
	if y == 0 {
		goto ac
	}
	e = y
	goto O
af:
	m.StepsLeft = b - 1
	a0 = Fn606(m, x)
	a = m.M
	b = m.StepsLeft
	R = a0
	goto ai
ag:
	at = x
	goto ah
aj:
	y = l
	goto ak
P:
	m.StepsLeft = b - 1
	Fn1062(m, av)
	a = m.M
	b = m.StepsLeft
	goto Q
R:
	s = 12
	ay = ax
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = 0
	*(*int32)(unsafe.Add(a, uint32(a1+s-12))) = z
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a2+s-8))) = z
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	az = 4
	*(*int32)(unsafe.Add(a, uint32(a3+s-az))) = z
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a4+s))) = z
	T = ay + az
	if e&1073741820 != T {
		s = s + 16
		ay = T
		goto al
	}
	if aw == 0 {
		goto U
	}
	aA = T
	goto S
V:
	a6 = base.I32_rem_u_s(A, e)
	W = a6
	goto W
Y:
	a8 = base.I32_rem_u_s(X, e)
	D = a8
	goto Z
aa:
	E = n
	Z = C
	goto j
ab:
	*(*int32)(unsafe.Add(a, uint32(aF))) = B
	E = n
	Z = D
	goto j
ad:
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
	goto ae
D:
	L = o
	ac = K
	goto g
E:
	br = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(J))) = br
	bs = *(*int32)(unsafe.Add(a, uint32(l0)))
	bt = *(*int32)(unsafe.Add(a, uint32(bs+ab)))
	bu = *(*int32)(unsafe.Add(a, uint32(bt)))
	*(*int32)(unsafe.Add(a, uint32(o))) = bu
	bv = *(*int32)(unsafe.Add(a, uint32(l0)))
	bw = *(*int32)(unsafe.Add(a, uint32(bv+ab)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = o
	L = J
	ac = K
	goto g
z:
	q = p
	N = aM & d
	goto c
A:
	q = p
	N = d
	goto c
y:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(g))) = ae
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(aN))) = l0 + 8
	if ae == 0 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	aO = q - 1
	if q&aO == 0 {
		goto am
	}
	if uint32(O) < uint32(q) {
		af = O
		goto k
	}
	bz = base.I32_rem_u_s(O, q)
	af = bz
k:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bA+af<<2))) = g
	goto f
am:
	af = O & aO
	goto k
}
func Fn4732(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, p, ad, ae, af, q, ag, ah, ai, r, aj, ak, g, al, am, an int32
	var s, ao, ap, aq, ar, as, t, at, au, av, u, aw, ax, ay, v, az int32
	var aA, h, aB, aC, aD, w, aE, aF, aG, aH, aI, aJ, x, f, y, aK int32
	var aL, aM, z, aN, aO, aP, A, aQ, aR, i, aS, aT, aU, B, aV, aW int32
	var aX, aY, aZ, C, a0, a1, a2, D, a3, a4, a5, E, a6, a7, j, a8 int32
	var a9, ba, F, bb, bc, bd, be, bf, G, H, bg, bh, bi, I, bj, bk int32
	var bl, J, bm, bn, K, L, N, bo, bp, bq, O, br, bs, bt, P, bu int32
	var bv, Q, R, bw, k, S, bx, by, bz, T, bA, bB, bC, U, bD, bE int32
	var l, bF, bG, bH, V, bI, bJ, bK, bL, bM, W, X, bN, bO, bP, Y int32
	var bQ, bR, bS, Z, bT, bU, n, bV, bW, bX, aa, bY, bZ, b0, b1, b2 int32
	var ab, o, b3, b4, b5, ac, b6, b7, b8, b9, ca int32
	var d, cb int64
	var c float64
	_ = aJ
	if l3&7 == 4 {
		goto c
	}
	d = *(*int64)(unsafe.Add(a, uint32(l2)))
	aJ = base.B2i32(uint64(d) < 18446743528248705024)
	if uint64(d) < 18446743528248705024 {
		goto d
	}
	x = base.I32_wrap_i64(int64(uint64(d)>>32)) & 15
e:
	switch x {
	case 0, 2:
		goto f
	default:
	case 4:
		goto g
	case 6:
		goto h
	case 8:
		goto a
	case 14:
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8603740
	base.Wasm_trap_unreachable()
	for {
	}
c:
	e = l0 + 16
	p = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if p == ad {
		goto j
	}
	q = p
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ah = 8
	*(*uint8)(unsafe.Add(a, uint32(q+ag))) = uint8(ah)
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	r = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = r
	g = r
l:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if al == g {
		goto m
	}
	s = g
n:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(s+ao))) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aq + 1
o:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = as + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if t == at {
		goto p
	}
	u = t
q:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ax = 61
	*(*uint8)(unsafe.Add(a, uint32(u+aw))) = uint8(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	v = ay + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = v
	h = v
r:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aB == h {
		goto s
	}
	w = h
t:
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aF = 0
	*(*uint8)(unsafe.Add(a, uint32(w+aE))) = uint8(aF)
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aG + 1
u:
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aI + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l3&-8), 7)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
v:
	aj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aj)
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g = ak
	goto l
j:
	m.StepsLeft = b - 1
	ae = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto v
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q = af
	goto k
w:
	ar = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ar)
	goto o
m:
	m.StepsLeft = b - 1
	am = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if am == 0 {
		goto w
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s = an
	goto n
x:
	az = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(az)
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	h = aA
	goto r
p:
	m.StepsLeft = b - 1
	au = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto x
	}
	av = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	u = av
	goto q
y:
	aH = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aH)
	goto u
s:
	m.StepsLeft = b - 1
	aC = Fn11088(m, e, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto y
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	w = aD
	goto t
b:
	b3 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if b3 == o {
		goto z
	}
	ac = o
A:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(ac+b6))) = uint8(b7)
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b8 + 1
B:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ca + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
a:
	W = l0 + 16
	X = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if X == bN {
		goto C
	}
	Y = X
D:
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bR = 63
	*(*uint8)(unsafe.Add(a, uint32(Y+bQ))) = uint8(bR)
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Z = bS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = Z
	n = Z
E:
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bV == n {
		goto F
	}
	aa = n
G:
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bZ = 0
	*(*uint8)(unsafe.Add(a, uint32(aa+bY))) = uint8(bZ)
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b0 + 1
H:
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = b2 + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	cb = *(*int64)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	Fn4707(m, l0, cb, 14)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
f:
	if uint64(d) < 18446743528248705024 {
		goto I
	}
	c = base.F64_convert_i32_s(base.I32_wrap_i64(d))
J:
	R = 0
	if base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(c)&9223372036854775807))|base.B2i32(base.F64_ge(c, float64(-2.147483648e+09)) == R)|(base.B2i32(base.F64_le(c, float64(2.147483647e+09)) == R)|base.F64_ne(c, base.F64_trunc(c))) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bw = Fn11177(m, l0, l1, 0, 14)
	a = m.M
	b = m.StepsLeft
	k = l0 + 16
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if S == bx {
		goto K
	}
	T = S
L:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bB = 62
	*(*uint8)(unsafe.Add(a, uint32(T+bA))) = uint8(bB)
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = bC + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = U
	l = U
M:
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if bF == l {
		goto N
	}
	V = l
O:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bJ = 0
	*(*uint8)(unsafe.Add(a, uint32(V+bI))) = uint8(bJ)
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bK + 1
P:
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bM + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, bw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4709(m, k, base.I32_trunc_sat_f64_s(c))
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
h:
	L = l0 + 16
	N = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if N == bo {
		goto Q
	}
	O = N
R:
	br = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bs = 3
	*(*uint8)(unsafe.Add(a, uint32(O+br))) = uint8(bs)
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	P = bt + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = P
	Q = P
S:
	ab = L
	o = Q
	goto b
g:
	G = l0 + 16
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if H == bg {
		goto T
	}
	I = H
U:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bk = 2
	*(*uint8)(unsafe.Add(a, uint32(I+bj))) = uint8(bk)
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	J = bl + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = J
	K = J
V:
	ab = G
	o = K
	goto b
i:
	f = l0 + 16
	y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if y == aK {
		goto W
	}
	z = y
X:
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aO = 7
	*(*uint8)(unsafe.Add(a, uint32(z+aN))) = uint8(aO)
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	A = aP + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = A
	i = A
Y:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aS == i {
		goto Z
	}
	B = i
aa:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(B+aV))) = uint8(aW)
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aX + 1
ab:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = aZ + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	C = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if C == a0 {
		goto ac
	}
	D = C
ad:
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	a4 = 60
	*(*uint8)(unsafe.Add(a, uint32(D+a3))) = uint8(a4)
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	E = a5 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = E
	j = E
ae:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a8 == j {
		goto af
	}
	F = j
ag:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bc = 0
	*(*uint8)(unsafe.Add(a, uint32(F+bb))) = uint8(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bd + 1
ah:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = bf + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(l3), 8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return
d:
	x = 0
	goto e
ai:
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aQ)
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i = aR
	goto Y
W:
	m.StepsLeft = b - 1
	aL = Fn11088(m, f, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		goto ai
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	z = aM
	goto X
aj:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(aY)
	goto ab
Z:
	m.StepsLeft = b - 1
	aT = Fn11088(m, f, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto aj
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	B = aU
	goto aa
ak:
	a6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(a6)
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j = a7
	goto ae
ac:
	m.StepsLeft = b - 1
	a1 = Fn11088(m, f, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a1 == 0 {
		goto ak
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	D = a2
	goto ad
al:
	be = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(be)
	goto ah
af:
	m.StepsLeft = b - 1
	a9 = Fn11088(m, f, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a9 == 0 {
		goto al
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	F = ba
	goto ag
am:
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bm)
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = bn
	goto V
T:
	m.StepsLeft = b - 1
	bh = Fn11088(m, G, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bh == 0 {
		goto am
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	I = bi
	goto U
an:
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Q = bv
	goto S
Q:
	m.StepsLeft = b - 1
	bp = Fn11088(m, L, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto an
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	O = bq
	goto R
I:
	c = base.F64_reinterpret_i64(d)
	goto J
ao:
	bD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	l = bE
	goto M
K:
	m.StepsLeft = b - 1
	by = Fn1773(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if by == 0 {
		goto ao
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = bz
	goto L
ap:
	bL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bL)
	goto P
N:
	m.StepsLeft = b - 1
	bG = Fn1773(m, k, 1)
	a = m.M
	b = m.StepsLeft
	if bG == 0 {
		goto ap
	}
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = bH
	goto O
aq:
	bT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(bT)
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n = bU
	goto E
C:
	m.StepsLeft = b - 1
	bO = Fn11088(m, W, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bO == 0 {
		goto aq
	}
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	Y = bP
	goto D
ar:
	b1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(b1)
	goto H
F:
	m.StepsLeft = b - 1
	bW = Fn11088(m, W, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bW == 0 {
		goto ar
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aa = bX
	goto G
as:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(b9)
	goto B
z:
	m.StepsLeft = b - 1
	b4 = Fn11088(m, ab, 1, 64)
	a = m.M
	b = m.StepsLeft
	if b4 == 0 {
		goto as
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ac = b5
	goto A
}
func Fn4790(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, ad, ae, af, ag, ah, ai, aj, ak, al, am, v, an, ao, n, ap int32
	var aq, ar, as, at, l, au, w, av, aw, h, c, x, y, ax, ay, az int32
	var z, aA, aB, aC, A, aD, aE, o, aF, aG, aH, B, aI, aJ, aK, aL int32
	var aM, C, p, aN, aO, aP, aQ, d, D, E, aR, aS, aT, F, aU, aV int32
	var aW, G, aX, aY, q, aZ, a0, a1, H, a2, I, a3, a4, r, a5, i int32
	var a6, a7, a8, a9, ba, e, J, K, bb, bc, bd, L, be, bf, bg, N int32
	var bh, bi, s, bj, bk, bl, O, bm, P, bn, bo, bp, bq, br, f, Q int32
	var R, bs, bt, bu, S, bv, bw, bx, T, by, bz, t, bA, bB, bC, U int32
	var bD, V, bE, bF, bG, bH, bI, g, W, X, bJ, bK, bL, Y, bM, bN int32
	var bO, Z, bP, bQ, u, bR, bS, bT, aa, bU, ab, bV, bW, bX, bY, j int32
	var ac int64
	k = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ac = *(*int64)(unsafe.Add(a, uint32(ad)))
	if ac&-4294967296 != -498216206336 {
		j = k
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ac))))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	if ag != 25361976 {
		j = k
		goto a
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if ah == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al-4)))
	v = am
d:
	if v != 0 {
		j = k
		goto a
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+88))
	n = *(*int32)(unsafe.Add(a, uint32(ao)+60))
	if n != 0 {
		goto e
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+296))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(as<<3)+uint32(_consts[35]))))
	if at&16 != 0 {
		goto f
	}
g:
	m.StepsLeft = b - 1
	aw = Fn4823(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	h = Fn4832(m, l0, aw)
	a = m.M
	b = m.StepsLeft
	c = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	x = c + 16
	y = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ax = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if y == ax {
		goto h
	}
	z = y
i:
	aA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(z+aA))) = uint8(aB)
	aC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	A = aC + 1
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = A
	o = A
j:
	aF = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aF == o {
		goto k
	}
	B = o
l:
	aI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(B+aI))) = uint8(aJ)
	aK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aK + 1
m:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+68))
	C = 1
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = aM + C
	m.StepsLeft = b - 1
	Fn4706(m, c, h)
	a = m.M
	b = m.StepsLeft
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(p)+306)))
	if aN == C {
		goto n
	}
	m.StepsLeft = b - 1
	Fn11171(m, p, h, 17, 25)
	a = m.M
	b = m.StepsLeft
o:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	D = d + 16
	E = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if E == aR {
		goto p
	}
	F = E
q:
	aU = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aV = 189
	*(*uint8)(unsafe.Add(a, uint32(F+aU))) = uint8(aV)
	aW = *(*int32)(unsafe.Add(a, uint32(d)+20))
	G = aW + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = G
	q = G
r:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aZ == q {
		goto s
	}
	H = q
t:
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = 1
	*(*uint8)(unsafe.Add(a, uint32(H+a2))) = uint8(I)
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a3 + I
u:
	r = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = a5 + r
	m.StepsLeft = b - 1
	Fn4706(m, d, h)
	a = m.M
	b = m.StepsLeft
	i = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	switch l1 - r {
	case 0:
		goto v
	case 1:
		goto w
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
	m.StepsLeft = b - 1
	Fn11169(m, i, h, 40, 0, 1, 4)
	a = m.M
	b = m.StepsLeft
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a6)+308)) = 8464831
b:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b
	return j
c:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	v = ai
	goto d
e:
	ap = *(*int32)(unsafe.Add(a, uint32(n)))
	if ap != 0 {
		j = k
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
f:
	l = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	au = *(*int32)(unsafe.Add(a, uint32(l)+64))
	w = 1
	*(*int32)(unsafe.Add(a, uint32(l)+64)) = au + w
	av = *(*int32)(unsafe.Add(a, uint32(l)+72))
	*(*int32)(unsafe.Add(a, uint32(l)+72)) = av + w
	goto g
B:
	aD = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aD)
	aE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	o = aE
	goto j
h:
	m.StepsLeft = b - 1
	ay = Fn11088(m, x, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto B
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+20))
	z = az
	goto i
C:
	aL = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+60)) = uint8(aL)
	goto m
k:
	m.StepsLeft = b - 1
	aG = Fn11088(m, x, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		goto C
	}
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	B = aH
	goto l
n:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	m.StepsLeft = b - 1
	Fn11169(m, p, h, aQ, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	goto o
D:
	aX = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(d)+20))
	q = aY
	goto r
p:
	m.StepsLeft = b - 1
	aS = Fn11088(m, D, 1, 64)
	a = m.M
	b = m.StepsLeft
	if aS == 0 {
		goto D
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+20))
	F = aT
	goto q
E:
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(a4)
	goto u
s:
	m.StepsLeft = b - 1
	a0 = Fn11088(m, D, 1, 64)
	a = m.M
	b = m.StepsLeft
	if a0 == 0 {
		goto E
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	H = a1
	goto t
A:
	m.StepsLeft = b - 1
	bI = Fn11175(m, i, h, 72, 87)
	a = m.M
	b = m.StepsLeft
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = g + 16
	X = *(*int32)(unsafe.Add(a, uint32(g)+20))
	bJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if X == bJ {
		goto F
	}
	Y = X
G:
	bM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	bN = 192
	*(*uint8)(unsafe.Add(a, uint32(Y+bM))) = uint8(bN)
	bO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Z = bO + 1
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = Z
	u = Z
H:
	bR = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if bR == u {
		goto I
	}
	aa = u
J:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+16))
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(aa+bU))) = uint8(ab)
	bV = *(*int32)(unsafe.Add(a, uint32(g)+20))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bV + ab
K:
	bX = *(*int32)(unsafe.Add(a, uint32(g)+68))
	*(*int32)(unsafe.Add(a, uint32(g)+68)) = bX + 1
	m.StepsLeft = b - 1
	Fn4706(m, g, bI)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bY)+308)) = 8448967
	j = r
	goto a
z:
	m.StepsLeft = b - 1
	br = Fn11175(m, i, h, 72, 87)
	a = m.M
	b = m.StepsLeft
	f = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = f + 16
	R = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if R == bs {
		goto L
	}
	S = R
M:
	bv = *(*int32)(unsafe.Add(a, uint32(f)+16))
	bw = 191
	*(*uint8)(unsafe.Add(a, uint32(S+bv))) = uint8(bw)
	bx = *(*int32)(unsafe.Add(a, uint32(f)+20))
	T = bx + 1
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = T
	t = T
N:
	bA = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bA == t {
		goto O
	}
	U = t
P:
	bD = *(*int32)(unsafe.Add(a, uint32(f)+16))
	V = 1
	*(*uint8)(unsafe.Add(a, uint32(U+bD))) = uint8(V)
	bE = *(*int32)(unsafe.Add(a, uint32(f)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = bE + V
Q:
	bG = *(*int32)(unsafe.Add(a, uint32(f)+68))
	*(*int32)(unsafe.Add(a, uint32(f)+68)) = bG + 1
	m.StepsLeft = b - 1
	Fn4706(m, f, br)
	a = m.M
	b = m.StepsLeft
	bH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bH)+308)) = 8444951
	goto b
y:
	m.StepsLeft = b - 1
	ba = Fn11175(m, i, h, 72, 87)
	a = m.M
	b = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	J = e + 16
	K = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if K == bb {
		goto R
	}
	L = K
S:
	be = *(*int32)(unsafe.Add(a, uint32(e)+16))
	bf = 190
	*(*uint8)(unsafe.Add(a, uint32(L+be))) = uint8(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	N = bg + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = N
	s = N
T:
	bj = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if bj == s {
		goto U
	}
	O = s
V:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	P = 1
	*(*uint8)(unsafe.Add(a, uint32(O+bm))) = uint8(P)
	bn = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = bn + P
W:
	bp = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bp + 1
	m.StepsLeft = b - 1
	Fn4706(m, e, ba)
	a = m.M
	b = m.StepsLeft
	bq = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bq)+308)) = 8435082
	goto b
x:
	m.StepsLeft = b - 1
	Fn11169(m, i, h, 64, 0, 1, 4)
	a = m.M
	b = m.StepsLeft
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a9)+308)) = 8399330
	goto b
w:
	m.StepsLeft = b - 1
	Fn11169(m, i, h, 56, 0, 1, 4)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a8)+308)) = 8503562
	goto b
v:
	m.StepsLeft = b - 1
	Fn11169(m, i, h, 48, 0, 1, 4)
	a = m.M
	b = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(a7)+308)) = 8488358
	goto b
X:
	bh = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bh)
	bi = *(*int32)(unsafe.Add(a, uint32(e)+20))
	s = bi
	goto T
R:
	m.StepsLeft = b - 1
	bc = Fn11088(m, J, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bc == 0 {
		goto X
	}
	bd = *(*int32)(unsafe.Add(a, uint32(e)+20))
	L = bd
	goto S
Y:
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(bo)
	goto W
U:
	m.StepsLeft = b - 1
	bk = Fn11088(m, J, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		goto Y
	}
	bl = *(*int32)(unsafe.Add(a, uint32(e)+20))
	O = bl
	goto V
Z:
	by = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(by)
	bz = *(*int32)(unsafe.Add(a, uint32(f)+20))
	t = bz
	goto N
L:
	m.StepsLeft = b - 1
	bt = Fn11088(m, Q, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		goto Z
	}
	bu = *(*int32)(unsafe.Add(a, uint32(f)+20))
	S = bu
	goto M
aa:
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+60)) = uint8(bF)
	goto Q
O:
	m.StepsLeft = b - 1
	bB = Fn11088(m, Q, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		goto aa
	}
	bC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	U = bC
	goto P
ab:
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(bP)
	bQ = *(*int32)(unsafe.Add(a, uint32(g)+20))
	u = bQ
	goto H
F:
	m.StepsLeft = b - 1
	bK = Fn11088(m, W, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bK == 0 {
		goto ab
	}
	bL = *(*int32)(unsafe.Add(a, uint32(g)+20))
	Y = bL
	goto G
ac:
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+60)) = uint8(bW)
	goto K
I:
	m.StepsLeft = b - 1
	bS = Fn11088(m, W, 1, 64)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto ac
	}
	bT = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aa = bT
	goto J
}
func Fn4802(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ba, c, bb, bc, bd, be, Y, Z, n, bf, p, aa, bg, x, bh int32
	var bi, ab, ac, ad, bj, bk, q, r, bl, ae, bm, bn, bo, af, ag, ah int32
	var ai, y, aj, l, ak, al, bp, bq, i, z, am, an, br, h, ao, j int32
	var k, ap, aq, ar, bs, bt, as, A, bu, bv, bw, at, au, av, aw, bx int32
	var ax, by, bz, bA, s, bB, bC, bD, ay, az, B, C, bE, d, bF, D int32
	var bG, E, aA, F, bH, G, aB, bI, aC, H, aD, aE, aF, bJ, bK, I int32
	var aG, aH, aI, aJ, bL, bM, bN, bO, e, bP, J, bQ, K, aK, L, bR int32
	var N, aL, bS, bT, t, O, bU, u, P, bV, aM, v, o, aN, bW, bX int32
	var aO, Q, R, w, aP, S, bY, bZ, aQ, aR, aS, b0, b1, aT, aU, b2 int32
	var b3, b4, aV, b5, b6, b7, aW, b8, b9, T, ca, cb, cc, aX, cd, ce int32
	var cf, cg, ch, aY, ci, aZ, a0, cj, ck, cl, a1, cm, cn, co, a2, cp int32
	var cq, U, cr, cs, ct, a3, cu, cv, cw, cx, cy, a4, V, cz, cA, cB int32
	var a5, a6, cC, cD, cE, a7, cF, cG, cH, a8, cI, cJ, W, cK, cL, cM int32
	var a9, cN, cO, cP, cQ, cR, X, cS, cT, g int32
	var cU int64
	_ = ci
	f = 0
	ba = m.G0
	c = ba - 32
	m.G0 = c
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if bb != 11 {
		g = f
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if bc != 1 {
		g = f
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+307)))
	if bd != 0 {
		g = f
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	cU = int64(*(*uint32)(unsafe.Add(a, uint32(be)+4)))
	if cU<<32 != -489626271744 {
		g = f
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+12))
	if base.B2i32(Z != 25516576)&base.B2i32(Z != 25516600) != 0 {
		g = f
		goto a
	}
	n = *(*int32)(unsafe.Add(a, uint32(Y)))
	bf = *(*int32)(unsafe.Add(a, uint32(n)))
	p = *(*int32)(unsafe.Add(a, uint32(bf)))
	aa = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if aa != 0 {
		goto l
	}
m:
	x = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if x != 0 {
		goto n
	}
o:
	if base.B2i32(uint32(p) < 25494656)&base.B2i32(25493792 <= uint32(p)) != 0 {
		g = f
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ab&48 != 16 {
		g = f
		goto a
	}
	ac = 1023
	ad = int32(uint32(ab)>>11) & ac
	if ad == ac {
		goto p
	}
	aj = ad
q:
	if 5 < uint32(aj) {
		g = f
		goto a
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ak
	al = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(al)
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	bp = 25516024
	bq = m.G0
	i = bq - 16
	m.G0 = i
	z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if am == al {
		goto r
	}
	h = am
s:
	switch h {
	case 0, 9, 10, 11:
		goto t
	case 1:
		goto u
	case 2, 3, 4:
		j = 0
		k = h
		goto b
	case 5, 6, 7:
		goto v
	default:
	case 13, 14, 15:
		goto w
	case 17, 18, 19:
		goto x
	case 21, 22, 23:
		goto y
	case 25, 26, 27:
		ao = h
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return g
l:
	bg = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if bg != 0 {
		g = f
		goto a
	}
	goto m
n:
	bh = *(*int32)(unsafe.Add(a, uint32(x)))
	if bh != 0 {
		g = f
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if bi != 0 {
		g = f
		goto a
	}
	goto o
p:
	bj = *(*int32)(unsafe.Add(a, uint32(n)))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(bk+5))))
	r = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if r == 0 {
		y = q
		goto f
	}
	bl = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ae = bl&15 - 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if bm&8 != 0 {
		goto z
	}
	bo = *(*int32)(unsafe.Add(a, uint32(r+ae<<2)+44))
	af = bo
A:
	ag = int32(uint32(af) >> 8)
	if ag == 16777215 {
		y = q
		goto f
	}
	ah = ag + 1
	if uint32(q) < uint32(ah) {
		goto B
	}
	ai = q
C:
	y = ai
f:
	aj = y
	goto q
z:
	bn = int32(*(*uint16)(unsafe.Add(a, uint32(r+ae<<1)+36)))
	af = bn
	goto A
B:
	ai = ah
	goto C
D:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	C = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	bE = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = C + 12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bE
	if B == 0 {
		goto E
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(bI)))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	aD = *(*int32)(unsafe.Add(a, uint32(H)+44))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(aC)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aE
	*(*int32)(unsafe.Add(a, uint32(H)+44)) = c
	aF = H + 44
	*(*int32)(unsafe.Add(a, uint32(c))) = aF
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	bK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(bK)
	I = bJ & 15
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = I
	if I != 0 {
		goto F
	}
	aQ = aD
	aR = aF
G:
	*(*int32)(unsafe.Add(a, uint32(aR))) = aQ
	aS = 1
	b0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, aS, b1, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	aT = l0 + 16
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if aU == b2 {
		goto H
	}
	aV = aU
I:
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	b6 = 64
	*(*uint8)(unsafe.Add(a, uint32(aV+b5))) = uint8(b6)
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aW = b7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aW
	T = aW
J:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ca == T {
		goto K
	}
	aX = T
L:
	cd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ce = 0
	*(*uint8)(unsafe.Add(a, uint32(aX+cd))) = uint8(ce)
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cf + 1
M:
	ch = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = ch + aY
	m.StepsLeft = b - 1
	Fn4706(m, l0, aY)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ci = Fn11174(m, l0, 0, 7)
	a = m.M
	b = m.StepsLeft
	aZ = l0 + 16
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a0 == cj {
		goto N
	}
	a1 = a0
O:
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cn = 68
	*(*uint8)(unsafe.Add(a, uint32(a1+cm))) = uint8(cn)
	co = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a2 = co + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a2
	U = a2
P:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cr == U {
		goto Q
	}
	a3 = U
R:
	cu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cv = 0
	*(*uint8)(unsafe.Add(a, uint32(a3+cu))) = uint8(cv)
	cw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cw + 1
S:
	cy = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	a4 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cy + a4
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = V + a4
	m.StepsLeft = b - 1
	Fn4706(m, l0, V)
	a = m.M
	b = m.StepsLeft
	cz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	a5 = l0 + 16
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if a6 == cC {
		goto T
	}
	a7 = a6
U:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cG = 118
	*(*uint8)(unsafe.Add(a, uint32(a7+cF))) = uint8(cG)
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a8 = cH + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = a8
	W = a8
V:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cK == W {
		goto W
	}
	a9 = W
X:
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cO = 0
	*(*uint8)(unsafe.Add(a, uint32(a9+cN))) = uint8(cO)
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cP + 1
Y:
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = cR + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(cz), 5)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(cB), 3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8397445
	X = aS
g:
	cS = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cT = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	g = X
	goto a
b:
	ap = 0
	aq = *(*int32)(unsafe.Add(a, _consts[36]))
	if aq == ap {
		A = ap
		goto h
	}
	ar = 0
	bs = *(*int32)(unsafe.Add(a, uint32(aq)+24))
	if bs == ar {
		A = ar
		goto h
	}
	bt = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if bt&128 != 0 {
		goto Z
	}
	as = 1
aa:
	A = as
h:
	bu = *(*int32)(unsafe.Add(a, uint32(l)+88))
	bv = *(*int32)(unsafe.Add(a, _consts[38]))
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	at = Fn5881(m, l, bp, bu, bv, j, bw)
	a = m.M
	b = m.StepsLeft
	au = l + 20
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = au
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = at
	av = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = i + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = av
	if at != 0 {
		goto ab
	}
	ay = av
	az = au
	B = ak
ac:
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	m.G0 = i + 16
	goto D
v:
	j = 2
	k = h
	goto b
e:
	j = 16
	k = ao
	goto b
r:
	an = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if 16 < uint32(an) {
		ao = 25
		goto e
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(an)+uint32(_consts[40]))))
	h = br
	goto s
y:
	j = 12
	k = h
	goto b
x:
	j = 8
	k = h
	goto b
u:
	j = 7
	k = h
	goto b
w:
	j = 6
	k = h
	goto b
t:
	j = 4
	k = h
	goto b
Z:
	as = 2
	goto aa
ab:
	aw = 1
	bx = *(*int32)(unsafe.Add(a, uint32(c)))
	if bx != 0 {
		s = aw
		goto c
	}
	ax = *(*int32)(unsafe.Add(a, _consts[36]))
	if ax == 0 {
		goto i
	}
	by = *(*int32)(unsafe.Add(a, uint32(ax)+24))
	if by == 0 {
		goto i
	}
	bz = int32(*(*uint8)(unsafe.Add(a, _consts[37])))
	if bz&16 == 0 {
		s = aw
		goto c
	}
i:
	if z == 0 {
		goto ad
	}
	bA = *(*int32)(unsafe.Add(a, uint32(z)+4))
	s = bA & 1
c:
	m.StepsLeft = b - 1
	bB = Fn1633(m, l, (k+A)&255, s, i+12, z)
	a = m.M
	b = m.StepsLeft
	bC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	ay = bD
	az = bC
	B = bB
	goto ac
ad:
	s = 0
	goto c
E:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	bF = *(*int32)(unsafe.Add(a, uint32(d)+1100))
	if 2 <= bF {
		goto ae
	}
af:
	X = f
	goto g
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+1100)) = 0
	D = d + 1104
	bG = *(*int32)(unsafe.Add(a, uint32(d)+1104))
	if D == bG {
		goto ag
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	F = d + 1128
	bH = *(*int32)(unsafe.Add(a, uint32(d)+1128))
	if F == bH {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	goto af
ag:
	*(*int64)(unsafe.Add(a, uint32(d)+1120)) = -523986010112
	E = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1104)) = E + 3936
	aA = *(*int32)(unsafe.Add(a, uint32(E)+3940))
	*(*int32)(unsafe.Add(a, uint32(d)+1108)) = aA
	*(*int32)(unsafe.Add(a, uint32(aA))) = D
	*(*int32)(unsafe.Add(a, uint32(E)+3940)) = D
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+1140)) = 0
	G = *(*int32)(unsafe.Add(a, uint32(d)+112))
	*(*int32)(unsafe.Add(a, uint32(d)+1128)) = G + 3816
	aB = *(*int32)(unsafe.Add(a, uint32(G)+3820))
	*(*int32)(unsafe.Add(a, uint32(d)+1132)) = aB
	*(*int32)(unsafe.Add(a, uint32(aB))) = F
	*(*int32)(unsafe.Add(a, uint32(G)+3820)) = F
	goto aj
F:
	aG = aE
	aH = I
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(aG+aH<<2)))
	if aI&7 != 0 {
		goto d
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bL = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	bM = *(*int32)(unsafe.Add(a, uint32(bL-12)))
	if bM == 5 {
		goto d
	}
	bN = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	m.StepsLeft = b - 1
	bO = Fn1734(m, aJ, bN, base.I64_extend_i32_u(aI)|-489626271744)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		goto al
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	bP = *(*int32)(unsafe.Add(a, uint32(e)+1100))
	if 2 <= bP {
		goto am
	}
d:
	bS = *(*int32)(unsafe.Add(a, uint32(c)))
	bT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(bS))) = bT
	X = 0
	goto g
an:
	bY = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bZ = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = bY
	aR = bZ
	goto G
al:
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	O = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
	if bU&1 != 0 {
		goto ao
	}
	if 2 <= uint32(O) {
		R = t
		w = O - 1
		goto j
	}
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if bX&16 == 0 {
		goto k
	}
	aO = *(*int32)(unsafe.Add(a, uint32(t)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aO
	R = aO
	w = 8
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = w
	aP = R
	S = w
ap:
	if S != 0 {
		aG = aP
		aH = S
		goto ak
	}
	goto an
am:
	*(*int32)(unsafe.Add(a, uint32(e)+1100)) = 0
	J = e + 1104
	bQ = *(*int32)(unsafe.Add(a, uint32(e)+1104))
	if J == bQ {
		goto aq
	}
ar:
	*(*int64)(unsafe.Add(a, uint32(e)+1120)) = -523986010112
	L = e + 1128
	bR = *(*int32)(unsafe.Add(a, uint32(e)+1128))
	if L == bR {
		goto as
	}
at:
	*(*int32)(unsafe.Add(a, uint32(e)+1140)) = 0
	goto d
aq:
	*(*int64)(unsafe.Add(a, uint32(e)+1120)) = -523986010112
	K = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+1104)) = K + 3936
	aK = *(*int32)(unsafe.Add(a, uint32(K)+3940))
	*(*int32)(unsafe.Add(a, uint32(e)+1108)) = aK
	*(*int32)(unsafe.Add(a, uint32(aK))) = J
	*(*int32)(unsafe.Add(a, uint32(K)+3940)) = J
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(e)+1140)) = 0
	N = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+1128)) = N + 3816
	aL = *(*int32)(unsafe.Add(a, uint32(N)+3820))
	*(*int32)(unsafe.Add(a, uint32(e)+1132)) = aL
	*(*int32)(unsafe.Add(a, uint32(aL))) = L
	*(*int32)(unsafe.Add(a, uint32(N)+3820)) = L
	goto at
k:
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Q
	R = Q
	w = Q
	goto j
ao:
	u = t
	P = O
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P) <= 1 {
		goto av
	}
	v = u
	o = P - 1
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = o
	aN = 2
	bW = *(*int32)(unsafe.Add(a, uint32(v+o<<(uint(aN)%32))))
	if bW == aN {
		u = v
		P = o
		goto au
	}
	aP = v
	S = o
	goto ap
av:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if bV&16 == 0 {
		goto k
	}
	aM = *(*int32)(unsafe.Add(a, uint32(u)+36))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aM
	v = aM
	o = 8
	goto aw
ax:
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(b8)
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	T = b9
	goto J
H:
	m.StepsLeft = b - 1
	b3 = Fn11088(m, aT, 1, 64)
	a = m.M
	b = m.StepsLeft
	if b3 == 0 {
		goto ax
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aV = b4
	goto I
ay:
	cg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cg)
	goto M
K:
	m.StepsLeft = b - 1
	cb = Fn11088(m, aT, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cb == 0 {
		goto ay
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aX = cc
	goto L
az:
	cp = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cp)
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	U = cq
	goto P
N:
	m.StepsLeft = b - 1
	ck = Fn11088(m, aZ, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ck == 0 {
		goto az
	}
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a1 = cl
	goto O
aA:
	cx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cx)
	goto S
Q:
	m.StepsLeft = b - 1
	cs = Fn11088(m, aZ, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cs == 0 {
		goto aA
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a3 = ct
	goto R
aB:
	cI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cI)
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	W = cJ
	goto V
T:
	m.StepsLeft = b - 1
	cD = Fn11088(m, a5, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cD == 0 {
		goto aB
	}
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a7 = cE
	goto U
aC:
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(cQ)
	goto Y
W:
	m.StepsLeft = b - 1
	cL = Fn11088(m, a5, 1, 64)
	a = m.M
	b = m.StepsLeft
	if cL == 0 {
		goto aC
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a9 = cM
	goto X
}
func Fn4941(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.M
	var e, c, f, d, g, C, h, D, i, E, F, G, j, k, H, I int32
	var l, n, J, o, K, L, p, N, q, O, P, Q, r, R, S, T int32
	var s, U, V, W, t, X, u, Y, Z, aa, v, w, ab, ac, x, y int32
	var ad, z, ae, af, A, ag, ah, ai, b, B, aj, ak int32
	e = 0
	c = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c|(l2|base.B2i32(f&128 == e)) == e {
		b = e
		goto a
	}
	d = 1
	switch f & 383 {
	case 0, 1, 2, 5, 9, 12, 14, 15, 32, 48, 52:
		b = d
		goto a
	case 3, 4:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 10:
		goto n
	case 11:
		goto o
	case 13:
		goto p
	case 16:
		goto q
	default:
	case 49:
		goto r
	case 50:
		goto s
	case 51:
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8602516
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(B)+4)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	return int32(uint32(aj)>>(uint(ak)%32)) & 1
b:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
a:
	return b
u:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	b = int32(uint32(ah)>>(uint(ai)%32)) & 1
	goto a
t:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	switch ag - 1 {
	case 0:
		b = d
		goto a
	case 1:
		goto v
	default:
		goto b
	}
s:
	y = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(y)+16)))
	switch ad - 1 {
	case 0:
		goto d
	case 1:
		goto w
	default:
		goto b
	}
r:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	switch X - 1 {
	case 0:
		goto e
	case 1:
		goto x
	default:
		goto b
	}
p:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	U = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	switch U - 1 {
	case 0:
		b = d
		goto a
	case 1:
		goto y
	default:
		goto b
	}
o:
	if l2 != 0 {
		goto z
	}
	r = 0
	if c == r {
		b = r
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	S = *(*int32)(unsafe.Add(a, uint32(c)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if uint32(R) < uint32(T) {
		b = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8618205
	base.Wasm_trap_unreachable()
	for {
	}
n:
	q = 0
	if c == q {
		b = q
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	P = *(*int32)(unsafe.Add(a, uint32(c)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if uint32(O) < uint32(Q) {
		b = 1
		goto a
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8618205
	base.Wasm_trap_unreachable()
	for {
	}
m:
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	N = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	switch N - 1 {
	case 0:
		b = d
		goto a
	case 1:
		goto A
	default:
		goto b
	}
l:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	switch J - 1 {
	case 0:
		goto f
	case 1:
		goto B
	default:
		goto b
	}
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(h)+16)))
	switch D - 1 {
	case 0:
		goto g
	case 1:
		goto C
	default:
		goto b
	}
q:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	switch C - 1 {
	case 0:
		b = d
		goto a
	case 1:
		goto u
	default:
	}
	goto b
j:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
g:
	G = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	j = 1
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	H = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	switch H - j {
	case 0:
		l = j
		goto h
	case 1:
		goto D
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
C:
	i = 0
	E = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	F = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if int32(uint32(E)>>(uint(F)%32))&1 == i {
		b = i
		goto a
	}
	goto g
E:
	return l
h:
	goto E
D:
	I = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	l = int32(uint32(I)>>(uint(G)%32)) & 1
	goto h
f:
	return 1
B:
	o = 0
	K = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if int32(uint32(K)>>(uint(L)%32))&1 == o {
		b = o
		goto a
	}
	goto f
A:
	B = p
	goto c
z:
	return 1
y:
	V = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	return int32(uint32(V)>>(uint(W)%32)) & 1
e:
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = 1
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(w)+16)))
	switch ab - v {
	case 0:
		x = v
		goto i
	case 1:
		goto F
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
x:
	u = 0
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if int32(uint32(Y)>>(uint(Z)%32))&1 == u {
		b = u
		goto a
	}
	goto e
G:
	return x
i:
	goto G
F:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	x = int32(uint32(ac)>>(uint(aa)%32)) & 1
	goto i
d:
	return 1
w:
	z = 0
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(y)+4)))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	if int32(uint32(ae)>>(uint(af)%32))&1 == z {
		b = z
		goto a
	}
	goto d
v:
	B = A
	goto c
}
func Fn4943(m *base.Module, l0 int32, l1 int32, l2 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var U, w, i, V, x, W, X, j, k, y, Y, Z, c, aa, ab, ac int32
	var ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, l, n, z int32
	var aq, A, ar, o, p, B, as, at, au, av, q, r, C, aw, ax, ay int32
	var az, D, aA, aB, E, s, F, G, aC, H, I, J, aD, aE, K, t int32
	var aF, L, aG, d, aH, aI, e, aJ, N, O, P, f, aK, g, aL int32
	var u float32
	var v, Q float64
	var aM, aN, aO, aP, aQ, aR, R, aS, aT, aU, aV, aW, aX, S, T, h int64
	var aY int64
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	switch U & 383 {
	case 0:
		goto h
	case 1:
		h = -523986010112
		goto b
	case 2:
		goto i
	case 3, 4:
		goto a
	case 5:
		goto j
	case 6:
		goto k
	case 7:
		goto l
	case 8:
		goto m
	case 9:
		goto n
	case 10:
		goto o
	case 11:
		goto p
	case 12, 13, 14, 15:
		goto q
	case 16:
		goto r
	default:
	case 32:
		goto s
	case 48, 49, 50, 51, 52:
		goto t
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8608734
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8613398
	base.Wasm_trap_unreachable()
	for {
	}
d:
	aK = m.G0
	g = aK - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = f
	m.StepsLeft = b - 1
	aL = Fn10873(m, 8584077, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aL
	base.Wasm_trap_unreachable()
	for {
	}
f:
	aY = *(*int64)(unsafe.Add(a, uint32(N+P+O<<3)))
	m.StepsLeft = b
	return aY
e:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598365
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
v:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8618205
	base.Wasm_trap_unreachable()
	for {
	}
w:
	aI = m.G0
	e = aI - 16
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = G
	*(*int32)(unsafe.Add(a, uint32(e))) = s
	m.StepsLeft = b - 1
	aJ = Fn10873(m, 8584077, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aJ
	base.Wasm_trap_unreachable()
	for {
	}
x:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8593289
	base.Wasm_trap_unreachable()
	for {
	}
y:
	aG = m.G0
	d = aG - 16
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = A
	m.StepsLeft = b - 1
	aH = Fn10873(m, 8584077, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = aH
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8616440
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return h
i:
	h = -532575944704
	goto b
t:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598083
	base.Wasm_trap_unreachable()
	for {
	}
q:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598045
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if l2 != 0 {
		goto g
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if H == 0 {
		goto g
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	J = *(*int32)(unsafe.Add(a, uint32(H)))
	aD = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if uint32(aD) <= uint32(I) {
		goto v
	}
	aE = *(*int32)(unsafe.Add(a, uint32(J)))
	T = *(*int64)(unsafe.Add(a, uint32(aE+I<<3)))
	if T&-4294967296 != -506806140928 {
		h = T
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8621032
	base.Wasm_trap_unreachable()
	for {
	}
o:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if E == 0 {
		goto x
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if uint32(G) <= uint32(s) {
		goto w
	}
	aC = *(*int32)(unsafe.Add(a, uint32(F)))
	S = *(*int64)(unsafe.Add(a, uint32(aC+s<<3)))
	if S&-4294967296 != -506806140928 {
		h = S
		goto b
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8621032
	base.Wasm_trap_unreachable()
	for {
	}
n:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aW = int64(*(*uint32)(unsafe.Add(a, uint32(D-aA))))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aX = int64(*(*uint32)(unsafe.Add(a, uint32(D-aB))))
	m.StepsLeft = b
	return aW<<32 | aX
m:
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	r = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	C = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if C != 1 {
		goto A
	}
	if q == 0 {
		goto B
	}
	f = q
	goto d
l:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	B = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if B != 1 {
		goto C
	}
	if o == 0 {
		goto D
	}
	f = o
	goto d
k:
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if z != 1 {
		goto E
	}
	if l == 0 {
		goto F
	}
	f = l
	goto d
s:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch ab {
	case 0:
		goto G
	default:
	case 2:
		goto H
	case 8:
		goto I
	case 12:
		goto J
	case 13:
		goto K
	case 14:
		goto L
	case 15:
		goto M
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599886
	base.Wasm_trap_unreachable()
	for {
	}
r:
	j = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+16)))
	if y != 1 {
		goto N
	}
	if j == 0 {
		goto O
	}
	f = j
	goto d
j:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	X = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	u = *(*float32)(unsafe.Add(a, uint32(W-X)))
	if base.F32_eq(u, u) != 0 {
		goto P
	}
	m.StepsLeft = b
	return 9221120237041090560
h:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	x = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(int32(uint32(V-x)>>3)) <= uint32(w) {
		goto z
	}
	N = i
	O = w
	P = x
	goto f
P:
	m.StepsLeft = b
	return base.I64_reinterpret_f64(base.F64_promote_f32(u))
O:
	Z = *(*int32)(unsafe.Add(a, uint32(k)+4))
	c = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+4)))
	switch aa - 2 {
	case 0:
		goto Q
	default:
	case 6:
		goto R
	case 10:
		goto S
	case 11:
		goto T
	case 12:
		goto U
	case 13:
		goto V
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8606375
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(k)+4)))
	if int32(uint32(Y)>>(uint(j)%32))&1 == 0 {
		goto c
	}
	goto a
N:
	if y == 2 {
		goto W
	}
	goto e
S:
	m.StepsLeft = b
	return base.I64_extend_i32_u(c) | -498216206336
T:
	m.StepsLeft = b
	return base.I64_extend_i32_u(c) | -493921239040
V:
	m.StepsLeft = b
	return base.I64_extend_i32_u(c) | -485331304448
U:
	m.StepsLeft = b
	return base.I64_extend_i32_u(c) | -489626271744
R:
	m.StepsLeft = b
	return base.I64_extend_i32_u(base.B2i32(c != 0)) | -515396075520
Q:
	m.StepsLeft = b
	return base.I64_extend_i32_u(c) | -541165879296
J:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aR = int64(*(*uint32)(unsafe.Add(a, uint32(ao-ap))))
	m.StepsLeft = b
	return aR | -498216206336
K:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aQ = int64(*(*uint32)(unsafe.Add(a, uint32(am-an))))
	m.StepsLeft = b
	return aQ | -493921239040
M:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	al = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = int64(*(*uint32)(unsafe.Add(a, uint32(ak-al))))
	m.StepsLeft = b
	return aP | -485331304448
L:
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aO = int64(*(*uint32)(unsafe.Add(a, uint32(ai-aj))))
	m.StepsLeft = b
	return aO | -489626271744
I:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aN = int64(*(*uint8)(unsafe.Add(a, uint32(ag-ah))))
	m.StepsLeft = b
	return aN | -515396075520
H:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aM = int64(*(*uint32)(unsafe.Add(a, uint32(ae-af))))
	m.StepsLeft = b
	return aM | -541165879296
G:
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	v = *(*float64)(unsafe.Add(a, uint32(ac-ad)))
	if base.F64_ne(v, v) != 0 {
		goto X
	}
	Q = v
Y:
	m.StepsLeft = b
	return base.I64_reinterpret_f64(Q)
X:
	Q = math.Float64frombits(uint64(0x7ff8000000000000))
	goto Y
F:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	if A != 0 {
		goto y
	}
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = int64(*(*uint32)(unsafe.Add(a, uint32(ar))))
	m.StepsLeft = b
	return R<<32 | R
Z:
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if int32(uint32(aq)>>(uint(l)%32))&1 == 0 {
		goto c
	}
	goto a
E:
	if z == 2 {
		goto Z
	}
	goto e
D:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(at-au))))
	av = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aT = int64(*(*uint32)(unsafe.Add(a, uint32(av))))
	m.StepsLeft = b
	return aS | aT<<32
aa:
	as = int32(*(*uint8)(unsafe.Add(a, uint32(p)+4)))
	if int32(uint32(as)>>(uint(o)%32))&1 == 0 {
		goto c
	}
	goto a
C:
	if B == 2 {
		goto aa
	}
	goto e
B:
	ax = *(*int32)(unsafe.Add(a, uint32(r)+4))
	aU = int64(*(*uint32)(unsafe.Add(a, uint32(ax))))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aV = int64(*(*uint32)(unsafe.Add(a, uint32(ay-az))))
	m.StepsLeft = b
	return aU | aV<<32
ab:
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if int32(uint32(aw)>>(uint(q)%32))&1 == 0 {
		goto c
	}
	goto a
A:
	if C == 2 {
		goto ab
	}
	goto e
g:
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	L = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(int32(uint32(aF-L)>>3)) <= uint32(K) {
		goto u
	}
	N = t
	O = K
	P = L
	goto f
}
func Fn5006(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var x, ad, b, ae, d, af, ag, j, ah, ai, aj, k, y, ak, al, l int32
	var am, an, ao, z, A, ap, aq, ar, as, at, n, au, av, o, p, aw int32
	var B, ax, C, h, ay, az, aA, D, E, aB, aC, aD, F, aE, aF, aG int32
	var aH, q, aI, aJ, aK, aL, G, H, aM, aN, I, aO, aP, e, aQ, aR int32
	var aS, aT, J, K, r, L, aU, N, O, aV, aW, P, Q, f, aX, aY int32
	var s, aZ, a0, a1, a2, t, a3, a4, R, S, a5, a6, a7, T, U, u int32
	var a8, a9, ba, bb, bc, bd, be, bf, bg, V, W, X, g, bh, bi int32
	var bj, bk, bl, Y, i, bm, Z, v, bn, bo, w, aa, ab, ac, bp int64
	x = 0
	ad = m.G0
	b = ad - 176
	m.G0 = b
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 80 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(x)
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25358768
	d = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = ae
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l5)+24)))
	if af == x {
		goto i
	}
	o = b + 96
	bj = *(*int64)(unsafe.Add(a, uint32(l5)+16))
	*(*int64)(unsafe.Add(a, uint32(o)+16)) = bj
	bk = *(*int64)(unsafe.Add(a, uint32(l5)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(o))) = bl
j:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(b)+96)))
	if p&80 != 0 {
		goto k
	}
	J = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = J
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = K
	if p&256 != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 41
	V = J
	W = K
	X = 1
n:
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	g = X
b:
	bh = *(*int32)(unsafe.Add(a, uint32(b)+84))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int32)(unsafe.Add(a, uint32(bh))) = bi
	m.G0 = b + 176
	m.StepsLeft = c
	return g
i:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = l0 + 12
	j = b + 128
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	k = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if k != 1 {
		goto o
	}
	y = 0
	m.StepsLeft = c - 1
	ak = Fn5002(m, l0, l1, j)
	a = m.M
	c = m.StepsLeft
	if ak == y {
		n = y
		goto d
	}
	al = *(*int32)(unsafe.Add(a, uint32(b)+128))
	l = al
p:
	if l != 0 {
		goto q
	}
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = 0
	aq = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+96)) = uint16(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(b)+120))
	as = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	goto j
d:
	au = *(*int32)(unsafe.Add(a, uint32(b)+120))
	av = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	g = n
	goto b
o:
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = k
	l = k
	goto p
f:
	m.StepsLeft = c - 1
	at = Fn7013(m, l0, j, l2, l3, l4, l6)
	a = m.M
	c = m.StepsLeft
	n = at
	goto d
q:
	am = *(*int32)(unsafe.Add(a, uint32(l)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	z = *(*int32)(unsafe.Add(a, uint32(ao)+20))
	if z == 0 {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if A == 0 {
		goto f
	}
	m.StepsLeft = c - 1
	ap = m.T0[A].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l0, j, l2, l3, l4, l6)
	a = m.M
	c = m.StepsLeft
	n = ap
	goto d
k:
	if p&32 == 0 {
		goto r
	}
	Y = *(*int64)(unsafe.Add(a, uint32(l4)))
	if Y&-4294967296 != -498216206336 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0 + 12
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aw
	B = base.I32_wrap_i64(Y)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = B
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 120 | 4
	i = 0
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = i
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = i
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = 25377396
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = ax
	C = b + 136
	h = b + 16
	ay = *(*int32)(unsafe.Add(a, uint32(B)))
	az = *(*int32)(unsafe.Add(a, uint32(ay)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	D = *(*int32)(unsafe.Add(a, uint32(aA)+20))
	if D != 0 {
		goto t
	}
u:
	m.StepsLeft = c - 1
	aB = Fn7007(m, l0, h, l2, C)
	a = m.M
	c = m.StepsLeft
	if aB != 0 {
		goto g
	}
	e = 0
c:
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+124))
	aR = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	aS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aS))) = aT
	g = e
	goto b
r:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 9
	g = 1
	goto b
s:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 60
	g = 1
	goto b
g:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(b)+160)))
	if aD != 0 {
		goto v
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 40 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358768
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	aH = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(aH)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aG
	q = b + 56
w:
	bm = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bm
	aI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	G = *(*int32)(unsafe.Add(a, uint32(aL)+20))
	if G == 0 {
		goto h
	}
	H = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if H == 0 {
		goto h
	}
	m.StepsLeft = c - 1
	aM = m.T0[H].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, h, l2, q, l6)
	a = m.M
	c = m.StepsLeft
	I = aM
x:
	aO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	aP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(aO))) = aP
	e = I
	goto c
y:
	m.StepsLeft = c - 1
	aC = m.T0[E].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, h, l2, C)
	a = m.M
	c = m.StepsLeft
	if aC != 0 {
		goto g
	}
	e = 0
	goto c
t:
	E = *(*int32)(unsafe.Add(a, uint32(D)+20))
	if E != 0 {
		goto y
	}
	goto u
v:
	F = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	if F&384 != 0 {
		goto z
	}
	if F&32 == 0 {
		goto A
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 40 | 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = d
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358768
	*(*int64)(unsafe.Add(a, uint32(b)+60)) = 0
	aF = 64
	*(*uint16)(unsafe.Add(a, uint32(b)+56)) = uint16(aF)
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aE
	q = b + 56
	goto w
z:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 43
	e = 1
	goto c
A:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 9
	e = 1
	goto c
h:
	m.StepsLeft = c - 1
	aN = Fn7000(m, l0, h, l2, q, l6)
	a = m.M
	c = m.StepsLeft
	I = aN
	goto x
B:
	L = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = L
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	N = 8
	O = b + N
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = O
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = aU
	Z = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = base.I64_extend_i32_u(r) | Z
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 140
	v = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+160)) = v
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = d
	aW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+128)) = uint8(aW)
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 168
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = aV
	bn = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(b)+168)) = bn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = L
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = v
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = O
	P = 16
	Q = b + P
	f = b + 120
	aX = *(*int32)(unsafe.Add(a, uint32(f)))
	bo = *(*int64)(unsafe.Add(a, uint32(Q)))
	*(*int64)(unsafe.Add(a, uint32(aX-P))) = bo
	aY = *(*int32)(unsafe.Add(a, uint32(f)))
	w = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(aY-N))) = w
	if w&-4294967296 != Z {
		goto e
	}
	s = base.I32_wrap_i64(w)
	aZ = *(*int32)(unsafe.Add(a, uint32(s)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)))
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+6)))
	if a2&2 == 0 {
		goto e
	}
	aa = *(*int64)(unsafe.Add(a, uint32(Q)))
	if aa&-4294967296 != -498216206336 {
		goto a
	}
	t = base.I32_wrap_i64(aa)
	a3 = *(*int32)(unsafe.Add(a, uint32(t)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)))
	R = *(*int32)(unsafe.Add(a, uint32(a4)))
	if base.B2i32(R != 25515568)&base.B2i32(R != 25515592) != 0 {
		goto a
	}
	ab = *(*int64)(unsafe.Add(a, uint32(t+16)))
	if ab&96 != 0 {
		goto a
	}
	S = base.I32_wrap_i64(ab)
	if S&128|base.B2i32(S&7 == 6) != 0 {
		goto a
	}
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(t+32))))
	if ac == 0 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(ac))+8)))
	if a5&14 == 0 {
		goto e
	}
a:
	a6 = *(*int32)(unsafe.Add(a, uint32(f)))
	a7 = *(*int32)(unsafe.Add(a, uint32(s+56)))
	T = *(*int32)(unsafe.Add(a, uint32(a7)+840))
	if T != 0 {
		goto C
	}
	U = s
D:
	*(*int64)(unsafe.Add(a, uint32(a6-8))) = base.I64_extend_i32_u(U) | -498216206336
e:
	m.StepsLeft = c - 1
	u = Fn5155(m, l0, f, 0, 4)
	a = m.M
	c = m.StepsLeft
	if u != 0 {
		goto E
	}
F:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ba = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(a9))) = ba
	bb = *(*int32)(unsafe.Add(a, uint32(b)+140))
	bc = *(*int32)(unsafe.Add(a, uint32(b)+144))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	if u != 0 {
		goto G
	}
H:
	bd = *(*int32)(unsafe.Add(a, uint32(b)+8))
	be = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	bf = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bg = *(*int32)(unsafe.Add(a, uint32(b)+32))
	V = bf
	W = bg
	X = u
	goto n
l:
	r = *(*int32)(unsafe.Add(a, uint32(b)+104))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = r
	if r != 0 {
		goto B
	}
	goto m
C:
	U = T
	goto D
E:
	a8 = *(*int32)(unsafe.Add(a, uint32(f)))
	bp = *(*int64)(unsafe.Add(a, uint32(a8-16)))
	*(*int64)(unsafe.Add(a, uint32(b+48))) = bp
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
	goto H
}
func Fn5055(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bp, f, B, bq, am, br, bs, bt, bu, bv, an, bw, ao, ap, aq, bx int32
	var by, ar, bz, as, at, H, I, bA, g, bB, au, J, av, aw, ax, K int32
	var bC, bD, ay, bE, bF, az, bG, bH, bI, bJ, aA, L, bK, bL, bM, aB int32
	var bN, aC, p, bO, c, bP, aD, bQ, aE, bR, bS, bT, h, bU, aF, t int32
	var u, N, aG, bV, bW, O, aH, bX, bY, P, aI, bZ, b0, Q, aJ, b1 int32
	var b2, aK, R, S, b3, aL, b4, aM, b5, b6, T, q, b7, aN, aO, C int32
	var aP, aQ, b8, b9, ca, cb, aR, aS, v, cc, d, w, cd, aT, U, D int32
	var aU, ce, aV, cf, V, cg, x, aW, aX, W, aY, ch, ci, aZ, cj, ck int32
	var cl, cm, k, cn, a0, X, a1, co, a2, cp, a3, Y, a4, cq, cr, a5 int32
	var a6, cs, E, Z, a7, ct, aa, cu, e, a8, cv, cw, a9, cx, cy, cz int32
	var l, F, ab, ba, bb, i, bc, bd, be, ac, bf, ad, bg, bh, cA, r int32
	var y, G, cB, ae, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, af, cM int32
	var z, cN, cO, ag, cP, cQ, cR, cS, ah, bi, cT, j, cU, bj, bk, A int32
	var cV, ai, o, aj, cW, cX, bl, bm, cY, cZ, c0, c1, c2, c3, ak, c4 int32
	var c5 int32
	var bn, bo, n, s, al int64
	_ = bK
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	f = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	if f == 0 {
		goto a
	}
	B = f & -1048576
	bq = *(*int32)(unsafe.Add(a, uint32(B)))
	if bq != 0 {
		goto a
	}
	am = *(*int32)(unsafe.Add(a, uint32(B)+32))
	br = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)+8))))
	if br != 0 {
		goto w
	}
	an = B - -64
	bw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an+int32(uint32(f)>>6)&16380-256)))))
	ao = int32(uint32(f) >> 3)
	if int32(uint32(bw)>>(uint(ao)%32))&1 != 0 {
		goto a
	}
	ap = 1
	aq = ao&131071 + ap
	bx = 0
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an+int32(uint32(aq)>>3)&32764-256)))))
	if int32(uint32(by)>>(uint(aq)%32))&ap == bx {
		goto a
	}
	ar = 7
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	as = *(*int32)(unsafe.Add(a, uint32(bz<<2)+uint32(_consts[7])))
	if uint32(ar) <= uint32(as) {
		goto x
	}
	at = as
y:
	H = f | at
	I = 0
	bA = m.G0
	g = bA - 16
	m.G0 = g
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(I)
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(I)
	bB = m.G1
	au = *(*int32)(unsafe.Add(a, uint32(bB+172)))
	if au != 0 {
		goto z
	}
	ax = I
A:
	K = H & -1048576
	bC = *(*int32)(unsafe.Add(a, uint32(K)))
	if bC == 0 {
		goto B
	}
	bD = *(*int32)(unsafe.Add(a, uint32(H&-8-8)))
	ay = bD & -4
C:
	bE = *(*int32)(unsafe.Add(a, uint32(ay)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+12))
	if bF != 1 {
		goto D
	}
	aA = ax
E:
	if aA == 0 {
		goto i
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if L == 0 {
		goto i
	}
	bK = 8
	bL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(L)+8))))
	bM = bL - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(L)+8)), uint32(bM))
i:
	m.G0 = g + 16
a:
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l4))))
	if bN != 0 {
		goto F
	}
	aC = l3
G:
	p = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	bO = m.G0
	c = bO - 32
	m.G0 = c
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aC
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25457504
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bP
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(p+5))))
	if uint32(aD) <= 15 {
		goto H
	}
	aE = 25
I:
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	m.StepsLeft = b - 1
	bT = m.T0[bS].(func(*base.Module, int32, int32) int32)(m, l1, l2)
	a = m.M
	b = m.StepsLeft
	h = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 20
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bU
	t = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u = *(*int32)(unsafe.Add(a, uint32(h)+896))
	if u == aF {
		goto g
	}
	N = *(*int32)(unsafe.Add(a, uint32(u)))
	if N == 0 {
		goto j
	}
	aG = *(*int32)(unsafe.Add(a, uint32(N)))
	bV = *(*int32)(unsafe.Add(a, uint32(aG)))
	if p != bV {
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	if bW == t {
		C = N
		goto d
	}
j:
	O = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if O == 0 {
		goto k
	}
	aH = *(*int32)(unsafe.Add(a, uint32(O)))
	bX = *(*int32)(unsafe.Add(a, uint32(aH)))
	if p != bX {
		goto k
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	if bY == t {
		C = O
		goto d
	}
k:
	P = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if P == 0 {
		goto l
	}
	aI = *(*int32)(unsafe.Add(a, uint32(P)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aI)))
	if p != bZ {
		goto l
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	if b0 == t {
		C = P
		goto d
	}
l:
	Q = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if Q == 0 {
		goto g
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(Q)))
	b1 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if p != b1 {
		goto g
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(aJ)+8))
	if b2 == t {
		C = Q
		goto d
	}
g:
	aK = 0
	m.StepsLeft = b - 1
	R = Fn5882(m, l0, p, h, t, aK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = R
	if R == aK {
		ag = 0
		goto m
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+896))
	if S != 0 {
		goto J
	}
	T = base.I32_wrap_i64(base.I64_extend_i32_u(int32(16)) * base.I64_extend_i32_u(int32(1)))
	m.StepsLeft = b - 1
	q = Fn1061(m, T)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto n
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(q-4))))
	aN = 0
	if base.B2i32(b7&3 == aN)|base.B2i32(T == aN) != 0 {
		goto n
	}
	base.MemoryFill(m, q, int32(0), T)
n:
	*(*int32)(unsafe.Add(a, uint32(h)+896)) = q
	if q == 0 {
		goto o
	}
	aO = q
K:
	*(*int32)(unsafe.Add(a, uint32(aO))) = R
o:
	if bT != 0 {
		goto L
	}
	aP = 1
M:
	aQ = aP + aE
	bn = *(*int64)(unsafe.Add(a, uint32(l2)))
	if uint64(bn) < 18446743571198377984 {
		goto p
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(bn)&-1048576)))
	if b8 != 0 {
		goto p
	}
	aR = 1
N:
	aS = aQ & 255
	v = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(v)+1311)))
	if uint32(aR) < uint32(cc) {
		goto O
	}
	m.StepsLeft = b - 1
	cu = Fn3396(m, l0, aS)
	a = m.M
	b = m.StepsLeft
	e = cu
h:
	if e == 0 {
		goto P
	}
	bo = 0
	*(*int64)(unsafe.Add(a, uint32(e))) = bo
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bo
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e))), uint32(a8))
	cv = *(*int32)(unsafe.Add(a, uint32(h)+796))
	if cv != 0 {
		goto Q
	}
	a9 = a8
R:
	cx = *(*int32)(unsafe.Add(a, uint32(a9)))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy+4)))
	l = e + 16
	*(*int64)(unsafe.Add(a, uint32(l))) = -523986010112
	F = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = l1
	ab = int32(uint32(cz) >> 8)
	ba = ab & 255
	if ba == F {
		goto q
	}
	bb = ab & 7
	if 8 <= uint32(ba) {
		goto S
	}
	bf = F
T:
	ad = bf<<3 + l + 8
	bg = bb
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(ad))) = -523986010112
	bh = bg - 1
	if bh != 0 {
		ad = ad + 8
		bg = bh
		goto U
	}
q:
	cA = m.G0
	r = cA - 16
	m.G0 = r
	s = *(*int64)(unsafe.Add(a, uint32(l)))
	if uint64(s) < 18446743571198377984 {
		goto c
	}
	y = base.I32_wrap_i64(s)
	G = y & -1048576
	cB = *(*int32)(unsafe.Add(a, uint32(G)))
	if cB != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G)+32))
	cC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	if cC == 0 {
		goto c
	}
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(cD)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto c
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if cE == 1 {
		goto V
	}
W:
	cJ = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, cJ, y, cL)
	a = m.M
	b = m.StepsLeft
c:
	al = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(l))) = al
	if uint64(al) < 18446743571198377984 {
		goto r
	}
	af = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(al)&-1048576)))
	if af == 0 {
		goto r
	}
	if 18446743571198377984 <= uint64(s) {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = l
	m.StepsLeft = b - 1
	Fn1422(m, af, af, r+8, 19)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = r + 16
	ag = e
m:
	cP = *(*int32)(unsafe.Add(a, uint32(c)))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	cR = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+796))
	if cS != 0 {
		goto Z
	}
s:
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c4))) = c5
	m.G0 = c + 32
	m.StepsLeft = b
	return ag
w:
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(bs)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto a
	}
	bt = *(*int32)(unsafe.Add(a, uint32(am)+4))
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	bv = *(*int32)(unsafe.Add(a, uint32(bu<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, bt, f, bv)
	a = m.M
	b = m.StepsLeft
	goto a
x:
	at = ar
	goto y
z:
	J = *(*int32)(unsafe.Add(a, uint32(au)+76))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = J
	if J != 0 {
		goto aa
	}
ab:
	aw = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+12)) = uint8(aw)
	ax = aw
	goto A
aa:
	av = 0
	m.StepsLeft = b - 1
	Fn1154(m, J, 8495374, av, g+8, 31, av)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	aB = 0
	m.StepsLeft = b - 1
	Fn10874(m, aB, aB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	ay = K + 32
	goto C
D:
	az = *(*int32)(unsafe.Add(a, uint32(K)+4))
	bG = *(*int32)(unsafe.Add(a, uint32(az)+3444))
	if bG == 0 {
		goto ac
	}
	bH = *(*int32)(unsafe.Add(a, uint32(az)+3440))
	bI = *(*int32)(unsafe.Add(a, uint32(bH)))
	m.StepsLeft = b - 1
	Fn3524(m, bI, H)
	a = m.M
	b = m.StepsLeft
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(g)+12)))
	aA = bJ
	goto E
F:
	aC = 1
	goto G
H:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(aD)+uint32(_consts[41]))))
	aE = bQ
	goto I
d:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = C
	goto o
J:
	b3 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	*(*int32)(unsafe.Add(a, uint32(S)+12)) = b3
	aL = *(*int32)(unsafe.Add(a, uint32(h)+896))
	b4 = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = b4
	aM = *(*int32)(unsafe.Add(a, uint32(h)+896))
	b5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(h)+896))
	aO = b6
	goto K
L:
	aP = 2
	goto M
p:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+4))
	m.StepsLeft = b - 1
	cb = m.T0[ca].(func(*base.Module, int32) int32)(m, l1)
	a = m.M
	b = m.StepsLeft
	aR = cb ^ 1
	goto N
O:
	d = v + 1400
	w = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	aT = *(*int32)(unsafe.Add(a, uint32(w)))
	U = aT + 8
	D = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+uint32(_consts[42]))))
	aU = U + D
	if uint32(aU) <= uint32(cd) {
		goto ad
	}
	V = 0
	cg = *(*int32)(unsafe.Add(a, uint32(d)))
	x = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	aW = Fn3680(m, x)
	a = m.M
	b = m.StepsLeft
	if aW == 99 {
		goto ae
	}
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if cj != 0 {
		goto e
	}
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, ck+832, aW)
	a = m.M
	b = m.StepsLeft
	cl = *(*int32)(unsafe.Add(a, _consts[43]))
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(cg+cl))))
	if cm != 1 {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	cn = *(*int32)(unsafe.Add(a, uint32(k)+4))
	a0 = *(*int32)(unsafe.Add(a, uint32(k)))
	X = a0 + 8
	a1 = X + D
	if uint32(a1) <= uint32(cn) {
		goto af
	}
	m.StepsLeft = b - 1
	cp = Fn3680(m, k)
	a = m.M
	b = m.StepsLeft
	if cp != 99 {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(k)))
	Y = a3 + 8
	a4 = D + Y
	cq = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if uint32(cq) < uint32(a4) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = a4
	*(*int32)(unsafe.Add(a, uint32(a3))) = V | d
	cr = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a5 = cr + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a5
	if a5 != 200 {
		E = Y
		goto f
	}
	a6 = Y
ag:
	Z = k
	a7 = a6
ah:
	ct = *(*int32)(unsafe.Add(a, uint32(Z)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ct
	*(*int32)(unsafe.Add(a, uint32(Z)+156)) = d
	aa = a7
t:
	e = aa
	goto h
ad:
	*(*int32)(unsafe.Add(a, uint32(w))) = aU
	*(*int32)(unsafe.Add(a, uint32(aT))) = d
	ce = *(*int32)(unsafe.Add(a, uint32(v)+1416))
	aV = ce + 1
	*(*int32)(unsafe.Add(a, uint32(v)+1416)) = aV
	if aV != 200 {
		e = U
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(w)+156))
	*(*int32)(unsafe.Add(a, uint32(v)+1408)) = cf
	*(*int32)(unsafe.Add(a, uint32(w)+156)) = d
	e = U
	goto h
f:
	aa = E
	goto t
ae:
	aX = *(*int32)(unsafe.Add(a, uint32(x)))
	W = aX + 8
	aY = W + D
	ch = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if uint32(ch) < uint32(aY) {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(x))) = aY
	*(*int32)(unsafe.Add(a, uint32(aX))) = V | d
	ci = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aZ = ci + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aZ
	if aZ != 200 {
		E = W
		goto f
	}
	Z = x
	a7 = W
	goto ah
ai:
	aa = 0
	goto t
e:
	m.StepsLeft = b - 1
	cs = Fn3396(m, l0, aQ&255)
	a = m.M
	b = m.StepsLeft
	E = cs
	goto f
af:
	*(*int32)(unsafe.Add(a, uint32(k))) = a1
	*(*int32)(unsafe.Add(a, uint32(a0))) = V | d
	co = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a2 = co + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a2
	if a2 == 200 {
		a6 = X
		goto ag
	}
	E = X
	goto f
P:
	ag = 0
	goto m
Q:
	*(*int32)(unsafe.Add(a, uint32(h)+248)) = e
	cw = *(*int32)(unsafe.Add(a, uint32(e)))
	a9 = cw
	goto R
S:
	i = l
	bc = F
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bd = i - -64
	n = -523986010112
	*(*int64)(unsafe.Add(a, uint32(bd))) = n
	*(*int64)(unsafe.Add(a, uint32(i+56))) = n
	*(*int64)(unsafe.Add(a, uint32(i+48))) = n
	*(*int64)(unsafe.Add(a, uint32(i+40))) = n
	*(*int64)(unsafe.Add(a, uint32(i+32))) = n
	*(*int64)(unsafe.Add(a, uint32(i+24))) = n
	*(*int64)(unsafe.Add(a, uint32(i+16))) = n
	be = 8
	*(*int64)(unsafe.Add(a, uint32(i+be))) = n
	ac = bc + be
	if ab&248 != ac {
		i = bd
		bc = ac
		goto aj
	}
	if bb == 0 {
		goto q
	}
	bf = ac
	goto T
V:
	cF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+68))
	cH = m.G1
	cI = *(*int32)(unsafe.Add(a, uint32(cH+172)))
	if cG != cI {
		goto c
	}
	goto W
r:
	if uint64(s) < 18446743571198377984 {
		goto b
	}
	z = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)&-1048576)))
	if z == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = l
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(z)+273)))
	if cN != 1 {
		goto b
	}
	cO = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if l == cO {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1413(m, z, r+12)
	a = m.M
	b = m.StepsLeft
	goto b
X:
	cM = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(s)&-1048576)))
	if cM != 0 {
		goto b
	}
	goto Y
ak:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	goto b
Z:
	ah = c + 12
	bi = 0
	cT = m.G0
	j = cT - 16
	m.G0 = j
	cU = *(*int32)(unsafe.Add(a, uint32(ah)))
	bj = *(*int32)(unsafe.Add(a, uint32(cU)+88))
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+248))
	*(*int32)(unsafe.Add(a, uint32(bj)+248)) = bi
	if bk == bi {
		goto u
	}
	A = *(*int32)(unsafe.Add(a, uint32(ah)))
	cV = *(*int32)(unsafe.Add(a, uint32(A)+1100))
	if 1 < cV {
		goto u
	}
	ai = *(*int32)(unsafe.Add(a, uint32(A)+160))
	*(*int32)(unsafe.Add(a, uint32(A)+160)) = ai + 1
	o = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(o)+84))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+1304)))
	if cW != 0 {
		ak = ai
		goto v
	}
	cX = *(*int32)(unsafe.Add(a, uint32(o)+1100))
	if cX == 4 {
		ak = ai
		goto v
	}
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(aj)+1304)) = uint8(bl)
	bm = 12
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = o + bm
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = bk
	cY = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = j + 4
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cY
	cZ = *(*int32)(unsafe.Add(a, uint32(o)+88))
	m.StepsLeft = b - 1
	Fn5501(m, cZ, o, j+bm)
	a = m.M
	b = m.StepsLeft
	c0 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(c0))) = c1
	c2 = 0
	*(*uint8)(unsafe.Add(a, uint32(aj)+1304)) = uint8(c2)
	c3 = *(*int32)(unsafe.Add(a, uint32(A)+160))
	ak = c3 - bl
v:
	*(*int32)(unsafe.Add(a, uint32(A)+160)) = ak
u:
	m.G0 = j + 16
	goto s
	goto s
}
func Fn5100(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var aw, b, K, ax, ay, L, N, az, aA, d, O, aB, aC, p, aD, i int32
	var aE, aF, aG, aH, P, Q, aI, aJ, aK, g, q, R, aL, S, T, U int32
	var V, W, aM, j, r, X, Y, h, Z, aN, aO, s, aP, aQ, aR, aS int32
	var t, aT, aU, aa, ab, aV, aW, aX, ac, ad, ae, aY, aZ, a0, a1, a2 int32
	var u, v, a3, a4, a5, a6, a7, w, a8, a9, ba, bb, af, bc, ag, bd int32
	var be, bf, bg, ah, ai, bh, bi, bj, x, aj, ak, y, bk, bl, z, bm int32
	var bn, k, A, bo, bp, B, bq, br, l, C, e, bs, bt, D, bu, bv int32
	var al, bw, bx, n, by, bz, bA, bB, am, bC, bD int32
	var bE, bF, an, ao, ap, E, bG, F, bH, bI, bJ, bK, G, aq, ar, as int64
	var bL, f, H, I, J, o, bM, at, bN int64
	var au, av float64
	aw = m.G0
	b = aw - 176
	m.G0 = b
	K = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = K
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	L = *(*int32)(unsafe.Add(a, uint32(ay+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+172)) = L
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 164
	if L == 0 {
		goto l
	}
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	bE = *(*int64)(unsafe.Add(a, uint32(az+16)))
	*(*uint32)(unsafe.Add(a, uint32(b)+160)) = uint32(bE)
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = K
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = b + 152
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 164
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 136
	d = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aA
	O = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)+uint32(_consts[9])))
	p = b + 144
	m.StepsLeft = c - 1
	aD = Fn5083(m, l1, b+172, aC+1636, p)
	a = m.M
	c = m.StepsLeft
	if aD == O {
		n = O
		goto e
	}
	i = b + 160
	bF = int64(*(*uint32)(unsafe.Add(a, uint32(b)+148)))
	if bF<<32 == -523986010112 {
		goto m
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = b + 120
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = d
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = aK
	g = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g&1 != 0 {
		goto n
	}
	S = g & 6
	if S != 0 {
		goto o
	}
	T = g
p:
	if S != 0 {
		goto q
	}
	an = -489626271744
r:
	U = T
	ao = an
	V = b + 120
s:
	ap = ao | base.I64_extend_i32_u(U)
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = ap
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = V
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = d
	E = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = E
	W = b + 104
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = W
	aM = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 44
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358380
	j = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = j
	r = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+32)) = uint8(r)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = b + 72
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ap
	bG = int64(*(*uint32)(unsafe.Add(a, uint32(b)+160)))
	F = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = bG | F
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aM
	bH = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = bH
	bI = *(*int64)(unsafe.Add(a, uint32(l5)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = d
	X = 8
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + X
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+172)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bJ | F
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = W
	Y = 16
	h = b + 24
	Z = b + 112
	aN = *(*int32)(unsafe.Add(a, uint32(h)))
	bK = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(aN-Y))) = bK
	aO = *(*int32)(unsafe.Add(a, uint32(h)))
	G = *(*int64)(unsafe.Add(a, uint32(b+Y)))
	*(*int64)(unsafe.Add(a, uint32(aO-X))) = G
	if G&-4294967296 != F {
		goto f
	}
	s = base.I32_wrap_i64(G)
	aP = *(*int32)(unsafe.Add(a, uint32(s)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(aR)+6)))
	if aS&2 == 0 {
		goto f
	}
	aq = *(*int64)(unsafe.Add(a, uint32(p)))
	if aq&-4294967296 != -498216206336 {
		goto a
	}
	t = base.I32_wrap_i64(aq)
	aT = *(*int32)(unsafe.Add(a, uint32(t)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aa = *(*int32)(unsafe.Add(a, uint32(aU)))
	if base.B2i32(aa != 25515568)&base.B2i32(aa != 25515592) != 0 {
		goto a
	}
	ar = *(*int64)(unsafe.Add(a, uint32(t+16)))
	if ar&96 != 0 {
		goto a
	}
	ab = base.I32_wrap_i64(ar)
	if ab&128|base.B2i32(ab&7 == 6) != 0 {
		goto a
	}
	as = int64(*(*uint32)(unsafe.Add(a, uint32(t+32))))
	if as == 0 {
		goto a
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(as))+8)))
	if aV&14 == 0 {
		goto f
	}
a:
	aW = *(*int32)(unsafe.Add(a, uint32(h)))
	aX = *(*int32)(unsafe.Add(a, uint32(s+56)))
	ac = *(*int32)(unsafe.Add(a, uint32(aX)+840))
	if ac != 0 {
		goto t
	}
	ad = s
u:
	*(*int64)(unsafe.Add(a, uint32(aW-8))) = base.I64_extend_i32_u(ad) | -498216206336
f:
	m.StepsLeft = c - 1
	ae = Fn5155(m, l1, h, 0, r)
	a = m.M
	c = m.StepsLeft
	if ae != 0 {
		goto v
	}
w:
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25358380
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+44))
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	if ae == 0 {
		D = r
		goto h
	}
	f = *(*int64)(unsafe.Add(a, uint32(b)+112))
	H = f & -4294967296
	if H != -541165879296 {
		goto x
	}
	if base.I32_wrap_i64(f) == 0 {
		goto b
	}
d:
	bc = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*int32)(unsafe.Add(a, uint32(j))) = b + 24 | 4
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25377396
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = bc
	ag = b + 40
	bd = *(*int32)(unsafe.Add(a, uint32(b)+160))
	be = *(*int32)(unsafe.Add(a, uint32(bd)))
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	ah = *(*int32)(unsafe.Add(a, uint32(bg)+20))
	if ah != 0 {
		goto y
	}
z:
	m.StepsLeft = c - 1
	bh = Fn7007(m, l1, i, l3, ag)
	a = m.M
	c = m.StepsLeft
	if bh != 0 {
		goto i
	}
	e = 0
c:
	bs = *(*int32)(unsafe.Add(a, uint32(b)+28))
	bt = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(bs))) = bt
	D = e
h:
	bu = *(*int32)(unsafe.Add(a, uint32(b)+104))
	bv = *(*int32)(unsafe.Add(a, uint32(b)+108))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	al = D
A:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+124))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	n = al
e:
	by = *(*int32)(unsafe.Add(a, uint32(b)+136))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+140))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(b)+152))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+156))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	am = n
B:
	bC = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bD = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(bC))) = bD
	m.G0 = b + 176
	m.StepsLeft = c
	return am
l:
	N = 0
	m.StepsLeft = c - 1
	Fn11038(m, l1, 469, N, 1)
	a = m.M
	c = m.StepsLeft
	am = N
	goto B
m:
	aE = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)))
	P = *(*int32)(unsafe.Add(a, uint32(aH)+20))
	if P == 0 {
		goto C
	}
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	if Q != 0 {
		m.StepsLeft = c - 1
		aI = m.T0[Q].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, i, l3, l4, l5, l6)
		a = m.M
		c = m.StepsLeft
		n = aI
		goto e
	}
C:
	m.StepsLeft = c - 1
	aJ = Fn7013(m, l1, i, l3, l4, l5, l6)
	a = m.M
	c = m.StepsLeft
	n = aJ
	goto e
n:
	q = 0
	m.StepsLeft = c - 1
	R = Fn1778(m, l1, int32(uint32(g)>>1), q)
	a = m.M
	c = m.StepsLeft
	if R == q {
		al = q
		goto A
	}
	aL = *(*int32)(unsafe.Add(a, uint32(d)))
	U = R
	ao = -489626271744
	V = aL
	goto s
o:
	T = g ^ 4
	goto p
q:
	an = -485331304448
	goto r
t:
	ad = ac
	goto u
v:
	aY = *(*int32)(unsafe.Add(a, uint32(h)))
	bL = *(*int64)(unsafe.Add(a, uint32(aY-16)))
	*(*int64)(unsafe.Add(a, uint32(Z))) = bL
	goto w
b:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 449
	D = 1
	goto h
x:
	if H == -515396075520 {
		goto D
	}
	if f&-17179869184 == -532575944704 {
		goto b
	}
	if uint64(f) <= 18446743528248705023 {
		goto E
	}
	if H == -485331304448 {
		goto d
	}
	I = *(*int64)(unsafe.Add(a, uint32(Z)))
	J = I & -4294967296
	if J != -493921239040 {
		goto F
	}
G:
	bb = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(I))+4))
	af = base.B2i32(bb != 0)
H:
	if af != 0 {
		goto d
	}
	goto b
D:
	if base.I32_wrap_i64(f) == 0 {
		goto b
	}
	goto d
E:
	au = base.F64_reinterpret_i64(f)
	av = float64(0)
	if base.F64_gt(au, av)|base.F64_lt(au, av) == 0 {
		goto b
	}
	goto d
I:
	u = base.I32_wrap_i64(I)
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if a3&48 != 0 {
		w = v
		goto j
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if a5 != 25437567 {
		w = v
		goto j
	}
	m.StepsLeft = c - 1
	a6 = Fn5119(m, u)
	a = m.M
	c = m.StepsLeft
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)))
	w = a7
j:
	a8 = *(*int32)(unsafe.Add(a, uint32(w)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(a9)+4)))
	af = base.B2i32(ba&64 == 0)
	goto H
F:
	if J == -489626271744 {
		goto G
	}
	if J == -498216206336 {
		goto I
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
J:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if bj == 0 {
		goto g
	}
	x = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	aj = 0
	if base.B2i32(x&80 == aj)|x&34 == aj {
		goto K
	}
	B = x
L:
	if base.B2i32(B&384 == 0)|B&2 != 0 {
		goto g
	}
	bq = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if bq != 0 {
		goto g
	}
	br = m.G0
	l = br - 32
	m.G0 = l
	m.StepsLeft = c - 1
	C = Fn5995(m, l1, l3, 1)
	a = m.M
	c = m.StepsLeft
	if C != 0 {
		goto M
	}
N:
	m.G0 = l + 32
	e = 0
	goto c
O:
	m.StepsLeft = c - 1
	bi = m.T0[ai].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, i, l3, ag)
	a = m.M
	c = m.StepsLeft
	if bi != 0 {
		goto i
	}
	e = 0
	goto c
y:
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+20))
	if ai != 0 {
		goto O
	}
	goto z
g:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 0
	e = 1
	goto c
K:
	bM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bM
	ak = b + 8
	y = b + 7
	at = *(*int64)(unsafe.Add(a, uint32(ak)))
	bN = *(*int64)(unsafe.Add(a, uint32(l4)))
	if bN == int64(-9223372036854775807-1) {
		goto P
	}
	if at == int64(-9223372036854775807-1) {
		goto Q
	}
	m.StepsLeft = c - 1
	bl = Fn6525(m, l1, l4, ak, y)
	a = m.M
	c = m.StepsLeft
	z = bl
k:
	if z == 0 {
		e = 0
		goto c
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+7)))
	if bm == 0 {
		goto R
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(b)+64)))
	if bo == 0 {
		goto J
	}
	bp = int32(*(*uint16)(unsafe.Add(a, uint32(b)+40)))
	B = bp
	goto L
P:
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(base.B2i32(at == int64(-9223372036854775807-1)))
	z = 1
	goto k
Q:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(y))) = uint8(bk)
	z = 1
	goto k
R:
	bn = m.G0
	k = bn - 32
	m.G0 = k
	m.StepsLeft = c - 1
	A = Fn5995(m, l1, l3, 1)
	a = m.M
	c = m.StepsLeft
	if A != 0 {
		goto S
	}
T:
	m.G0 = k + 32
	e = 0
	goto c
S:
	*(*int32)(unsafe.Add(a, uint32(k))) = A
	m.StepsLeft = c - 1
	Fn1071(m, l1, 459, k)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, A)
	a = m.M
	c = m.StepsLeft
	goto T
M:
	*(*int32)(unsafe.Add(a, uint32(l))) = C
	m.StepsLeft = c - 1
	Fn1071(m, l1, 460, l)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, C)
	a = m.M
	c = m.StepsLeft
	goto N
}
func Fn5164(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bg, c, bh, ar, as, at, au, s, av, bi, aw, i, ax, ay, az, t int32
	var v, A, bj, bk, bl, aA, B, bm, C, Q, w, r, D, bn, bo, R int32
	var S, bp, bq, E, br, F, bs, G, T, u, H, bt, U, V, aB, aC int32
	var W, aD, aE, I, bu, bv, bw, bx, by, bz, bA, J, bB, bC, aF, K int32
	var bD, j, bE, aG, X, bF, bG, aH, bH, aI, L, d, N, bI, bJ, bK int32
	var bL, bM, aJ, aK, Y, O, h, aL, bN, bO, bP, Z, aM, aN, bQ, bR int32
	var bS, bT, bU, aO, e, aP, P, bV, bW, aQ, aa, aR, aS, aT, bX, bY int32
	var bZ, b0, b1, b2, aU, b3, b4, k, aV, b5, b6, b7, b8, b9, ab, aW int32
	var ca, cb, cc, ac, cd, ce, f, aX, x, cf, cg, aY, ad, aZ, ae, a0 int32
	var a1, ch, ci, cj, ck, cl, cm, a2, cn, co, l, a3, cp, cq, cr, cs int32
	var ct, af, a4, cu, cv, cw, ag, cx, cy, ah, g, a5, y, cz, cA, a6 int32
	var ai, a7, aj, a8, a9, cB, cC, cD, cE, cF, cG, ba, cH, cI, n, bb int32
	var cJ, cK, cL, cM, cN, ak, bc, cO, cP, cQ, al, cR, cS, z, cT, cU int32
	var cV, o, am, cW, cX, p, an, cY, cZ, q, ao, c0, bd, c1, c2, ap int32
	var c3, c4 int32
	var aq, be, bf int64
	_, _, _, _, _, _, _, _, _, _ = bl, bp, bq, bt, b4, cd, co, cx, cI, cR
	bg = m.G0
	c = bg - 32
	m.G0 = c
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	ar = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bh
	aq = *(*int64)(unsafe.Add(a, uint32(l2)))
	be = aq & -4294967296
	if be == -498216206336 {
		goto r
	}
	if aq&-17179869184 == -532575944704 {
		goto s
	}
	m.StepsLeft = b - 1
	at = Fn6871(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = at
	if at != 0 {
		goto k
	}
	ap = 0
l:
	c3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(c3))) = c4
	m.G0 = c + 32
	m.StepsLeft = b
	return ap
k:
	au = c + 28
	s = l1 & -4
	switch l1&3 - 1 {
	case 0:
		goto t
	case 1:
		goto u
	case 2:
		goto v
	default:
	}
	J = s + 12
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ar
	bB = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bC
	aF = 16
	K = 0
	bD = m.G0
	j = bD - aF
	m.G0 = j
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aG = 4
	m.StepsLeft = b - 1
	X = Fn5881(m, l0, 25511648, bE, K, aG, K)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = X
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = j + aG
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = bF
	if X == K {
		z = K
		goto m
	}
	bG = *(*int32)(unsafe.Add(a, uint32(X)+4))
	aH = int32(uint32(bG)>>6) & 31
	if uint32(aH) <= 16 {
		goto w
	}
	aI = 25
x:
	L = 0
	m.StepsLeft = b - 1
	d = Fn1633(m, l0, aI, L, j+12, L)
	a = m.M
	b = m.StepsLeft
	if d == L {
		z = L
		goto m
	}
	N = *(*int32)(unsafe.Add(a, uint32(au)))
	bI = *(*int32)(unsafe.Add(a, uint32(N)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+6)))
	if bL&2 != 0 {
		goto y
	}
	Y = N
z:
	O = *(*int32)(unsafe.Add(a, uint32(c+aF)))
	if O != 0 {
		goto A
	}
	bf = -532575944704
B:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = bf
	if O == 0 {
		goto a
	}
	h = *(*int32)(unsafe.Add(a, uint32(O&-1048576)))
	if h == 0 {
		goto a
	}
	aL = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if aL != d {
		goto C
	}
	bN = *(*int32)(unsafe.Add(a, uint32(h)+192))
	switch bN {
	case 0:
		goto D
	case 1:
		goto E
	default:
	}
C:
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if bQ != 1 {
		goto a
	}
	bR = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if bR != 0 {
		goto a
	}
	if aL != 0 {
		goto F
	}
G:
	*(*int64)(unsafe.Add(a, uint32(h)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = d
	bT = *(*int32)(unsafe.Add(a, uint32(h)+172))
	bU = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(bT) < uint32(bU) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
a:
	aO = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*int64)(unsafe.Add(a, uint32(d+24))) = base.I64_extend_i32_u(aO) | -498216206336
	e = *(*int32)(unsafe.Add(a, uint32(aO&-1048576)))
	if e == 0 {
		goto c
	}
	aP = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aP != d {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if 2 <= uint32(P) {
		goto H
	}
	bW = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aQ = bW + P
	if aQ == 0 {
		goto g
	}
	aa = aQ
I:
	aR = base.B2i32(P != 0)
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = aR
	aS = 2
	if uint32(aa) <= uint32(aS) {
		goto J
	}
	aT = aa
K:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aT - aR
c:
	*(*int64)(unsafe.Add(a, uint32(d+32))) = base.I64_extend_i32_u(Y) | -498216206336
	f = *(*int32)(unsafe.Add(a, uint32(Y&-1048576)))
	if f == 0 {
		goto d
	}
	aX = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aX != d {
		goto h
	}
	x = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if 3 <= uint32(x) {
		goto L
	}
	cg = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aY = cg + x
	if uint32(aY) < 2 {
		goto h
	}
	ad = aY
M:
	aZ = 2
	if uint32(aZ) <= uint32(x) {
		goto N
	}
	ae = x
O:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ae
	a0 = 3
	if uint32(ad) <= uint32(a0) {
		goto P
	}
	a1 = ad
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = a1 - ae
d:
	ah = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ah != 0 {
		goto R
	}
	*(*int64)(unsafe.Add(a, uint32(d+40))) = -515396075519
b:
	z = d
m:
	cT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	cU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	m.G0 = j + 16
	if z != 0 {
		goto S
	}
T:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c2
	ap = base.B2i32(z != 0)
	goto l
r:
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(aq)
	goto k
s:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8428180
	if be == -532575944704 {
		goto U
	}
	as = 8529440
V:
	*(*int32)(unsafe.Add(a, uint32(c))) = as
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c, 1)
	a = m.M
	b = m.StepsLeft
	ap = 0
	goto l
U:
	as = 8480040
	goto V
u:
	J = s + 28
	goto f
v:
	av = 0
	bi = m.G0
	aw = 32
	i = bi - aw
	m.G0 = i
	ax = *(*int32)(unsafe.Add(a, uint32(s)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = av
	ay = s + aw
	m.StepsLeft = b - 1
	az = Fn7352(m, ax, i+8)
	a = m.M
	b = m.StepsLeft
	if az == av {
		I = ay
		goto i
	}
	t = ax
	v = az
	A = ay
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = *(*int32)(unsafe.Add(a, uint32(i)+8))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+24)))
	if uint32((bk-1)&255) < 2 {
		I = A
		goto i
	}
	bl = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(v)+280)), base.Ui32(int32(1))))
	aA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+276))))
	B = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	if B != 0 {
		goto X
	}
Y:
	bp = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v)+280)), base.Ui32(int32(1))))
e:
	W = *(*int32)(unsafe.Add(a, uint32(A)))
	aD = *(*int32)(unsafe.Add(a, uint32(W)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 0
	m.StepsLeft = b - 1
	aE = Fn7352(m, aD, i+8)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		t = aD
		v = aE
		A = W
		goto W
	}
	I = W
i:
	bu = *(*int32)(unsafe.Add(a, uint32(I+8)))
	m.StepsLeft = b - 1
	bv = Fn7170(m, bu)
	a = m.M
	b = m.StepsLeft
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	bz = *(*int32)(unsafe.Add(a, uint32(by)+72))
	m.G0 = i + 32
	bA = *(*int32)(unsafe.Add(a, uint32(bz+56)))
	J = bA + 836
	goto f
t:
	J = s + 12
	goto f
Z:
	m.StepsLeft = b - 1
	Fn10874(m, u, E)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aa:
	m.StepsLeft = b - 1
	Fn10874(m, w, B)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	bq = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(v)+280)), base.Ui32(int32(1))))
	E = *(*int32)(unsafe.Add(a, uint32(r)+132))
	if E == 0 {
		goto e
	}
	br = *(*int32)(unsafe.Add(a, uint32(r)+16))
	F = t - br
	bs = *(*int32)(unsafe.Add(a, uint32(r)+128))
	G = 0
	T = E
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = int32(uint32(T-G)>>1) + G
	if uint32(E) <= uint32(u) {
		goto Z
	}
	H = *(*int32)(unsafe.Add(a, uint32(bs+u<<2)))
	if H != F {
		goto ad
	}
	aB = 12
	m.StepsLeft = b - 1
	Fn7090(m, i+aB, r+104, u, r+84)
	a = m.M
	b = m.StepsLeft
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(i)+20)))
	if uint32(aB) < uint32(aC) {
		goto e
	}
	if int32(1)<<(uint(aC)%32)&4246 != 0 {
		I = A
		goto i
	}
	goto e
X:
	bm = *(*int32)(unsafe.Add(a, uint32(aA)))
	C = 0
	Q = B
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = int32(uint32(Q-C)>>1) + C
	if uint32(B) <= uint32(w) {
		goto aa
	}
	r = *(*int32)(unsafe.Add(a, uint32(bm+w<<2)))
	D = *(*int32)(unsafe.Add(a, uint32(r)+16))
	bn = base.B2i32(uint32(t) < uint32(D))
	if bn == 0 {
		goto af
	}
ag:
	if uint32(t) < uint32(D) {
		goto ah
	}
	R = Q
ai:
	if uint32(t) < uint32(D) {
		goto aj
	}
	S = w + 1
ak:
	if R != S {
		C = S
		Q = R
		goto ae
	}
	goto Y
af:
	bo = *(*int32)(unsafe.Add(a, uint32(r)+20))
	if uint32(t) < uint32(D+bo) {
		goto ab
	}
	goto ag
ah:
	R = w
	goto ai
aj:
	S = C
	goto ak
ad:
	bt = base.B2i32(uint32(F) < uint32(H))
	if uint32(F) < uint32(H) {
		goto al
	}
	U = T
am:
	if uint32(F) < uint32(H) {
		goto an
	}
	V = u + 1
ao:
	if U != V {
		G = V
		T = U
		goto ac
	}
	goto e
al:
	U = u
	goto am
an:
	V = G
	goto ao
ap:
	cZ = m.G0
	q = cZ - 1056
	m.G0 = q
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = 8579281
	ao = q + 32
	m.StepsLeft = b - 1
	Fn3720(m, ao, 8452071, q+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(q))) = ao
	c0 = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Fn973(m, c0, 8631474, q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = ao
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	cX = m.G0
	p = cX - 1056
	m.G0 = p
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = 8579281
	an = p + 32
	m.StepsLeft = b - 1
	Fn3720(m, an, 8452071, p+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(p))) = an
	cY = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Fn973(m, cY, 8631474, p)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = an
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	cV = m.G0
	o = cV - 1056
	m.G0 = o
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = 8579281
	am = o + 32
	m.StepsLeft = b - 1
	Fn3720(m, am, 8452071, o+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(o))) = am
	cW = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Fn973(m, cW, 8631474, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = am
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(aH)+uint32(_consts[40]))))
	aI = bH
	goto x
y:
	bM = *(*int32)(unsafe.Add(a, uint32(N+56)))
	aJ = *(*int32)(unsafe.Add(a, uint32(bM)+840))
	if aJ != 0 {
		goto as
	}
	aK = N
at:
	Y = aK
	goto z
as:
	aK = aJ
	goto at
A:
	bf = base.I64_extend_i32_u(O) | -498216206336
	goto B
au:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = 0
	aM = 1
	if uint32(Z) <= uint32(aM) {
		goto av
	}
	aN = Z
aw:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = aN
	goto a
D:
	bP = *(*int32)(unsafe.Add(a, uint32(h)+196))
	Z = bP
	goto n
E:
	bO = *(*int32)(unsafe.Add(a, uint32(h)+196))
	Z = bO + 1
	goto n
av:
	aN = aM
	goto aw
F:
	m.StepsLeft = b - 1
	bS = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto au
	}
	goto G
g:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if bX != 1 {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if bY != 0 {
		goto c
	}
	if aP != 0 {
		goto ax
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(e)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = d
	b0 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(b0) < uint32(b1) {
		goto c
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+272)))
	if b2 == 0 {
		goto az
	}
aA:
	k = *(*int32)(unsafe.Add(a, uint32(e)+256))
	aV = *(*int32)(unsafe.Add(a, uint32(k)+144))
	b5 = *(*int32)(unsafe.Add(a, uint32(aV)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+968))
	if b6 == 3 {
		goto o
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(k)+204))
	if b7 != 99 {
		goto o
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k)+208)) = b8
	b9 = *(*int32)(unsafe.Add(a, uint32(k)+20))
	ab = b9 - 1
	aW = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if uint32(aW) <= uint32(ab) {
		goto aB
	}
	ca = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cb = *(*int32)(unsafe.Add(a, uint32(ca+ab<<2)))
	*(*int32)(unsafe.Add(a, uint32(k)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(k))) = cb - -1048576
	cc = *(*int32)(unsafe.Add(a, uint32(aV)))
	ac = *(*int32)(unsafe.Add(a, uint32(cc)+68))
	cd = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ac)+1260)), base.Ui32(int32(1))))
	ce = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ac)+1276)), uint32(ce))
	m.StepsLeft = b - 1
	Fn7353(m, ac)
	a = m.M
	b = m.StepsLeft
o:
	goto c
H:
	if P != 2 {
		goto g
	}
	bV = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aa = bV + 2
	goto I
J:
	aT = aS
	goto K
ax:
	m.StepsLeft = b - 1
	bZ = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if bZ == 0 {
		goto ar
	}
	goto ay
az:
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+272)) = uint8(aU)
	b3 = *(*int32)(unsafe.Add(a, uint32(e)+252))
	b4 = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(b3)+2284)), base.Ui32(aU)))
	goto aA
aB:
	m.StepsLeft = b - 1
	Fn10874(m, ab, aW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if ch != 1 {
		goto d
	}
	ci = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if ci != 0 {
		goto d
	}
	if aX != 0 {
		goto aC
	}
aD:
	*(*int64)(unsafe.Add(a, uint32(f)+192)) = 4294967298
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = d
	ck = *(*int32)(unsafe.Add(a, uint32(f)+172))
	cl = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(ck) < uint32(cl) {
		goto d
	}
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(f)+272)))
	if cm == 0 {
		goto aE
	}
aF:
	l = *(*int32)(unsafe.Add(a, uint32(f)+256))
	a3 = *(*int32)(unsafe.Add(a, uint32(l)+144))
	cp = *(*int32)(unsafe.Add(a, uint32(a3)))
	cq = *(*int32)(unsafe.Add(a, uint32(cp)+968))
	if cq == 3 {
		goto p
	}
	cr = *(*int32)(unsafe.Add(a, uint32(l)+204))
	if cr != 99 {
		goto p
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l)+208)) = cs
	ct = *(*int32)(unsafe.Add(a, uint32(l)+20))
	af = ct - 1
	a4 = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if uint32(a4) <= uint32(af) {
		goto aG
	}
	cu = *(*int32)(unsafe.Add(a, uint32(l)+8))
	cv = *(*int32)(unsafe.Add(a, uint32(cu+af<<2)))
	*(*int32)(unsafe.Add(a, uint32(l)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(l))) = cv - -1048576
	cw = *(*int32)(unsafe.Add(a, uint32(a3)))
	ag = *(*int32)(unsafe.Add(a, uint32(cw)+68))
	cx = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ag)+1260)), base.Ui32(int32(1))))
	cy = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ag)+1276)), uint32(cy))
	m.StepsLeft = b - 1
	Fn7353(m, ag)
	a = m.M
	b = m.StepsLeft
p:
	goto d
L:
	if x != 3 {
		goto h
	}
	cf = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ad = cf + 3
	goto M
N:
	ae = aZ
	goto O
P:
	a1 = a0
	goto Q
aC:
	m.StepsLeft = b - 1
	cj = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if cj == 0 {
		goto aq
	}
	goto aD
aE:
	a2 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+272)) = uint8(a2)
	cn = *(*int32)(unsafe.Add(a, uint32(f)+252))
	co = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cn)+2284)), base.Ui32(a2)))
	goto aF
aG:
	m.StepsLeft = b - 1
	Fn10874(m, af, a4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
R:
	*(*int64)(unsafe.Add(a, uint32(d+40))) = base.I64_extend_i32_u(ah) | -502511173632
	g = *(*int32)(unsafe.Add(a, uint32(ah&-1048576)))
	if g == 0 {
		goto b
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if a5 != d {
		goto j
	}
	y = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if 4 <= uint32(y) {
		goto aH
	}
	cA = *(*int32)(unsafe.Add(a, uint32(g)+196))
	a6 = cA + y
	if uint32(a6) < 3 {
		goto j
	}
	ai = a6
aI:
	a7 = 3
	if uint32(a7) <= uint32(y) {
		goto aJ
	}
	aj = y
aK:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = aj
	a8 = 4
	if uint32(ai) <= uint32(a8) {
		goto aL
	}
	a9 = ai
aM:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = a9 - aj
	goto b
j:
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if cB != 1 {
		goto b
	}
	cC = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if cC != 0 {
		goto b
	}
	if a5 != 0 {
		goto aN
	}
aO:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967299
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = d
	cE = *(*int32)(unsafe.Add(a, uint32(g)+172))
	cF = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(cE) < uint32(cF) {
		goto b
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(g)+272)))
	if cG == 0 {
		goto aP
	}
aQ:
	n = *(*int32)(unsafe.Add(a, uint32(g)+256))
	bb = *(*int32)(unsafe.Add(a, uint32(n)+144))
	cJ = *(*int32)(unsafe.Add(a, uint32(bb)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)+968))
	if cK == 3 {
		goto q
	}
	cL = *(*int32)(unsafe.Add(a, uint32(n)+204))
	if cL != 99 {
		goto q
	}
	cM = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(n)+208)) = cM
	cN = *(*int32)(unsafe.Add(a, uint32(n)+20))
	ak = cN - 1
	bc = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if uint32(bc) <= uint32(ak) {
		goto aR
	}
	cO = *(*int32)(unsafe.Add(a, uint32(n)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(cO+ak<<2)))
	*(*int32)(unsafe.Add(a, uint32(n)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(n))) = cP - -1048576
	cQ = *(*int32)(unsafe.Add(a, uint32(bb)))
	al = *(*int32)(unsafe.Add(a, uint32(cQ)+68))
	cR = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(al)+1260)), base.Ui32(int32(1))))
	cS = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(al)+1276)), uint32(cS))
	m.StepsLeft = b - 1
	Fn7353(m, al)
	a = m.M
	b = m.StepsLeft
q:
	goto b
aH:
	if y != 4 {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ai = cz + 4
	goto aI
aJ:
	aj = a7
	goto aK
aL:
	a9 = a8
	goto aM
aN:
	m.StepsLeft = b - 1
	cD = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if cD == 0 {
		goto ap
	}
	goto aO
aP:
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+272)) = uint8(ba)
	cH = *(*int32)(unsafe.Add(a, uint32(g)+252))
	cI = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(cH)+2284)), base.Ui32(ba)))
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn10874(m, ak, bc)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	if l1&2 != 0 {
		goto aS
	}
	bd = 12
aT:
	*(*int32)(unsafe.Add(a, uint32(s+bd))) = z
	goto T
aS:
	bd = 28
	goto aT
}
func Fn5339(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bw, b, S, bx, by, bz, l, au, bA, av, bB, bC, bD, bE, bF, bG int32
	var f, T, bH, aw, bI, ax, ay, bJ, bK, az, aA, bL, bM, s, n, bN int32
	var bO, bP, aB, U, bQ, d, bR, A, bS, aC, aD, aE, bT, bU, bV, V int32
	var bW, bX, bY, bZ, b0, aF, B, aG, W, b1, b2, b3, b4, X, Y, C int32
	var aH, aI, aJ, b5, aK, b6, Z, aa, b7, b8, aL, aM, aN, b9, g, ca int32
	var aO, cb, cc, D, cd, aP, ce, cf, ab, cg, ch, aQ, ci, aR, aS, cj int32
	var ck, aT, cl, cm, cn, co, cp, ac, cq, cr, cs, ct, v, cu, cv, cw int32
	var aU, cx, t, aV, cy, cz, cA, cB, cC, cD, i, ad, cE, aW, cF, aX int32
	var ae, cG, cH, aY, aZ, cI, cJ, a0, cK, a1, a2, cL, cM, a3, cN, E int32
	var F, G, cO, a4, a5, cP, cQ, cR, u, af, a6, H, p, cS, I, cT int32
	var a7, cU, cV, cW, cX, cY, cZ, q, w, a8, ag, c0, e, c1, J, c2 int32
	var a9, ba, bb, c3, c4, c5, ah, c6, c7, c8, c9, da, bc, K, bd, ai int32
	var db, dc, dd, de, aj, ak, L, df, r, be, bf, bg, dg, dh, di, dj int32
	var dk, al, bh, dl, dm, dn, do, x, bi, dp, h, bj, am, dq, y, N int32
	var O, bk, an, dr, j, bl, bm, ds, dt, du, P, dv, ao, dw, dx, dy int32
	var dz, z, dA, dB, dC, dD, bn, dE, ap, dF, bo, dG, dH, dI, dJ, o int32
	var k, dK, dL, dM, dN, aq, Q, ar, dO, bp, dP, as, dQ, dR, at int32
	var bq, R, dS, dT, dU, br, bs, bt, dV, dW, bu, dX, bv, dY, dZ, d0 int64
	var d1 int64
	_ = cT
	bw = m.G0
	b = bw - 112
	m.G0 = b
	bq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if bq&-4294967296 != -498216206336 {
		goto k
	}
	S = base.I32_wrap_i64(bq)
	bx = *(*int32)(unsafe.Add(a, uint32(S)))
	by = *(*int32)(unsafe.Add(a, uint32(bx)))
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	if bz == 25455592 {
		F = S
		goto f
	}
	l = S
t:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	au = *(*int32)(unsafe.Add(a, uint32(l)))
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(au)+4)))
	if bA&48 != 0 {
		goto u
	}
	av = *(*int32)(unsafe.Add(a, uint32(l)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if bB != 25437567 {
		goto v
	}
	bC = *(*int32)(unsafe.Add(a, uint32(l&-1048576)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+672))
	bE = *(*int32)(unsafe.Add(a, uint32(au)))
	bF = *(*int32)(unsafe.Add(a, uint32(bE)))
	if bD == bF {
		goto w
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(av)+9)))
	if bG != 0 {
		s = 0
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(l+16)))
	if f == 0 {
		s = f
		goto b
	}
	T = f & -1048576
	bH = *(*int32)(unsafe.Add(a, uint32(T)))
	if bH != 0 {
		s = f
		goto b
	}
	aw = T - -64
	bI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw+int32(uint32(f)>>6)&16380-256)))))
	ax = int32(uint32(f) >> 3)
	if int32(uint32(bI)>>(uint(ax)%32))&1 != 0 {
		s = f
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(T)+32))
	bJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)+8))))
	if bJ != 0 {
		goto x
	}
	bK = *(*int32)(unsafe.Add(a, uint32(ay)+12))
	if bK == 1 {
		s = f
		goto b
	}
	az = 1
	aA = ax&131071 + az
	bL = 0
	bM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw+int32(uint32(aA)>>3)&32764-256)))))
	if int32(uint32(bM)>>(uint(aA)%32))&az == bL {
		s = f
		goto b
	}
	m.StepsLeft = c - 1
	Fn3593(m, f)
	a = m.M
	c = m.StepsLeft
	s = f
b:
	n = s
d:
	if n != 0 {
		goto y
	}
z:
	if n == 0 {
		goto k
	}
	bN = *(*int32)(unsafe.Add(a, uint32(n)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bP == 25455592 {
		goto A
	}
k:
	aB = 32
	U = 0
	bQ = m.G0
	d = bQ - aB
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = U
	bR = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(bR)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	m.StepsLeft = c - 1
	A = Fn6851(m, l0, 25380976, 8637760, d+16)
	a = m.M
	c = m.StepsLeft
	if A == U {
		goto B
	}
	aC = A + 16
	*(*int64)(unsafe.Add(a, uint32(aC))) = -541165879296
	aD = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if aD&512 != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 12
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bV
	W = aC
E:
	b1 = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(W))) = base.I64_extend_i32_u(aB|b1) | -541165879288
	b2 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	X = b3
	Y = b2
	C = b4
l:
	*(*int32)(unsafe.Add(a, uint32(Y))) = X
	m.G0 = d + 32
	aH = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = aH
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = C
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = aI
	if C == 0 {
		goto F
	}
	R = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = R
	aJ = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = aJ
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aK = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + aK
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b5
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 76
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = R
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25362028
	Z = 56
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = l0 + Z
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = -541165878612
	aa = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+64)) = uint8(aa)
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = b + 104
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = b6
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+uint32(_consts[9])))
	aL = b8 + 724
	aM = 32
	aN = b + aM
	b9 = m.G0
	g = b9 - aM
	m.G0 = g
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g + 8
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ca
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	cb = *(*int32)(unsafe.Add(a, uint32(aO)+72))
	cc = *(*int32)(unsafe.Add(a, uint32(cb+Z)))
	D = *(*int32)(unsafe.Add(a, uint32(cc)+844))
	cd = *(*int32)(unsafe.Add(a, uint32(aL)))
	m.StepsLeft = c - 1
	Fn6985(m, g+aK, D, l0, cd)
	a = m.M
	c = m.StepsLeft
	aP = g + 16
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(g)+28)))
	if ce != 0 {
		goto G
	}
	aS = 0
	m.StepsLeft = c - 1
	cj = Fn6640(m, l0, aO+72, aL, aP)
	a = m.M
	c = m.StepsLeft
	if cj == aS {
		aT = aS
		goto H
	}
I:
	m.StepsLeft = c - 1
	ck = Fn5157(m, l0, aP, 25355312, b+Z, aN, 0)
	a = m.M
	c = m.StepsLeft
	aT = ck
H:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+8))
	cm = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(cl))) = cm
	m.G0 = g + 32
	cn = *(*int32)(unsafe.Add(a, uint32(b)+76))
	co = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	if aT == 0 {
		ac = aa
		goto m
	}
	m.StepsLeft = c - 1
	cp = Fn1950(m, l0, b+52, aN, 2, 25355320)
	a = m.M
	c = m.StepsLeft
	if cp == 0 {
		ac = aa
		goto m
	}
	dT = int64(*(*uint32)(unsafe.Add(a, uint32(b)+52)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = dT | -498216206336
	ac = 1
m:
	cq = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	cs = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ct = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	at = ac
n:
	m.G0 = b + 112
	m.StepsLeft = c
	return at
f:
	G = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = G
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = F
	a4 = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = a4
	if l1 != 0 {
		goto J
	}
	a5 = 8637704
K:
	dU = *(*int64)(unsafe.Add(a, uint32(a5)))
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = dU
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(F)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	u = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	af = *(*int32)(unsafe.Add(a, uint32(u)))
	a6 = 0
	H = b - -64
	p = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if p != 0 {
		goto L
	}
	I = 0
M:
	cT = base.B2i32(I == af)
	if I == af {
		q = a6
		w = a6
		goto o
	}
	a7 = 1
	cU = *(*int32)(unsafe.Add(a, uint32(u)+792))
	*(*int32)(unsafe.Add(a, uint32(u)+792)) = cU + a7
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = u
	cV = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cV
	cW = *(*int32)(unsafe.Add(a, uint32(u)))
	m.StepsLeft = c - 1
	cX = Fn1079(m, cW, l0, H)
	a = m.M
	c = m.StepsLeft
	if cX != 0 {
		q = a7
		w = l0
		goto o
	}
	cY = *(*int32)(unsafe.Add(a, uint32(b)+56))
	cZ = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	aq = 0
	Q = l0
N:
	ar = *(*int32)(unsafe.Add(a, uint32(Q)+88))
	*(*int32)(unsafe.Add(a, uint32(Q)+88)) = p
	if p != 0 {
		goto O
	}
	bp = 0
P:
	*(*int32)(unsafe.Add(a, uint32(Q)+84)) = bp
	if ar == 0 {
		as = aq
		goto p
	}
	dP = *(*int32)(unsafe.Add(a, uint32(ar)+792))
	*(*int32)(unsafe.Add(a, uint32(ar)+792)) = dP - 1
	as = aq
p:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	at = as
	goto n
A:
	v = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	cu = *(*int32)(unsafe.Add(a, uint32(v)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	cw = *(*int32)(unsafe.Add(a, uint32(cv)))
	if cw == 25455592 {
		F = v
		goto f
	}
	aU = *(*int32)(unsafe.Add(a, uint32(v)))
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(aU)+4)))
	if cx&48 != 0 {
		E = v
		goto g
	}
	t = v
	aV = aU
Q:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cy = *(*int32)(unsafe.Add(a, uint32(t)+8))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz != 25437567 {
		E = t
		goto g
	}
	cA = *(*int32)(unsafe.Add(a, uint32(t&-1048576)+4))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+672))
	cC = *(*int32)(unsafe.Add(a, uint32(aV)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	if cB == cD {
		E = t
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(t+16)))
	if i == 0 {
		goto c
	}
	ad = i & -1048576
	cE = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cE != 0 {
		goto c
	}
	aW = ad - -64
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW+int32(uint32(i)>>6)&16380-256)))))
	aX = int32(uint32(i) >> 3)
	if int32(uint32(cF)>>(uint(aX)%32))&1 != 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+32))
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	if cG != 0 {
		goto R
	}
	cK = *(*int32)(unsafe.Add(a, uint32(ae)+12))
	if cK == 1 {
		goto c
	}
	a1 = 1
	a2 = aX&131071 + a1
	cL = 0
	cM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW+int32(uint32(a2)>>3)&32764-256)))))
	if int32(uint32(cM)>>(uint(a2)%32))&a1 == cL {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, i)
	a = m.M
	c = m.StepsLeft
c:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(a3)+4)))
	if cN&48 == 0 {
		t = i
		aV = a3
		goto Q
	}
	E = i
g:
	F = E
	goto f
u:
	n = l
	goto d
v:
	n = l
	goto d
w:
	n = l
	goto d
x:
	m.StepsLeft = c - 1
	Fn3537(m, f)
	a = m.M
	c = m.StepsLeft
	n = f
	goto d
y:
	if l != n {
		l = n
		goto t
	}
	goto z
B:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	X = bS
	Y = l0 + 12
	C = U
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = A
	V = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = V
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bW
	m.StepsLeft = c - 1
	bX = Fn1962(m, l0, d+24)
	a = m.M
	c = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	aF = 0
	if bX != 0 {
		goto S
	}
	B = aF
T:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = V
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aG
	if B == 0 {
		X = aG
		Y = V
		C = aF
		goto l
	}
	W = B + 16
	goto E
C:
	if aD&1024 == 0 {
		goto h
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+832)))
	if bT&1 != 0 {
		goto h
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+961)))
	if bU != 0 {
		goto h
	}
	goto D
S:
	B = bY
	goto T
F:
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	at = 0
	goto n
G:
	cf = *(*int32)(unsafe.Add(a, uint32(g)+24))
	ab = int32(uint32(cf) >> 8)
	cg = *(*int32)(unsafe.Add(a, uint32(D)))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	aQ = int32(uint32(ch)>>6) & 31
	if uint32(ab) < uint32(aQ) {
		goto U
	}
	ci = *(*int32)(unsafe.Add(a, uint32(D)+8))
	aR = ci + (ab-aQ)<<3
V:
	dS = *(*int64)(unsafe.Add(a, uint32(aR)))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = dS
	goto I
U:
	aR = D + ab<<3 + 16
	goto V
R:
	cH = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	aY = 7
	aZ = i & aY
	if aZ == aY {
		goto W
	}
	a0 = aZ
X:
	m.StepsLeft = c - 1
	Fn3508(m, cH, i&-8, a0)
	a = m.M
	c = m.StepsLeft
	goto c
W:
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	cJ = *(*int32)(unsafe.Add(a, uint32(cI<<2)+uint32(_consts[7])))
	a0 = cJ
	goto X
J:
	a5 = l2 + 16
	goto K
o:
	a8 = 32
	ag = 0
	c0 = m.G0
	e = c0 - a8
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ag
	c1 = 45
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(c1)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	m.StepsLeft = c - 1
	J = Fn6851(m, l0, 25380976, 8637760, e+16)
	a = m.M
	c = m.StepsLeft
	if J == ag {
		goto Y
	}
	a9 = J + 16
	*(*int64)(unsafe.Add(a, uint32(a9))) = -541165879296
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+116)))
	if ba&512 != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = J
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = l0 + 12
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = c5
	ai = a9
ab:
	db = *(*int32)(unsafe.Add(a, uint32(ai)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = base.I64_extend_i32_u(a8|db) | -541165879288
	dc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	dd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	de = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aj = dd
	ak = dc
	L = de
q:
	*(*int32)(unsafe.Add(a, uint32(ak))) = aj
	m.G0 = e + 32
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = L
	df = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 12
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = df
	r = 0
	if L == r {
		o = q
		k = r
		goto a
	}
	be = *(*int32)(unsafe.Add(a, uint32(b)+52))
	br = *(*int64)(unsafe.Add(a, uint32(be+56)))
	bf = base.I32_wrap_i64(br)
	if base.B2i32(6 < uint32(bf))|base.B2i32(int32(1)<<(uint(bf)%32)&67 == 0) != 0 {
		goto i
	}
	bs = *(*int64)(unsafe.Add(a, uint32(be - -64)))
	if bs&-4294967296 == -532575944704 {
		goto i
	}
	bg = base.I32_wrap_i64(bs)
	dg = *(*int32)(unsafe.Add(a, uint32(bg)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)))
	if di != 25454256 {
		goto ac
	}
ad:
	m.StepsLeft = c - 1
	Fn11038(m, l0, 686, 0, 1)
	a = m.M
	c = m.StepsLeft
	o = q
	k = r
a:
	dK = *(*int32)(unsafe.Add(a, uint32(b)+12))
	dL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(dK))) = dL
	dM = *(*int32)(unsafe.Add(a, uint32(b)+56))
	dN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN
	if o == 0 {
		as = k
		goto p
	}
	aq = k
	Q = w
	goto N
L:
	cS = *(*int32)(unsafe.Add(a, uint32(p)))
	I = cS
	goto M
Y:
	c2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	aj = c2
	ak = l0 + 12
	L = ag
	goto q
j:
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = J
	ah = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = ah
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 16
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = c6
	m.StepsLeft = c - 1
	c7 = Fn1962(m, l0, e+24)
	a = m.M
	c = m.StepsLeft
	c8 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	da = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(c9))) = da
	bc = 0
	if c7 != 0 {
		goto ae
	}
	K = bc
af:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ah
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = bd
	if K == 0 {
		aj = bd
		ak = ah
		L = bc
		goto q
	}
	ai = K + 16
	goto ab
Z:
	if ba&1024 == 0 {
		goto j
	}
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+832)))
	if c3&1 != 0 {
		goto j
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+961)))
	if c4 != 0 {
		goto j
	}
	goto aa
ae:
	K = c8
	goto af
i:
	al = b + 20
	if br&4294967295 == 6 {
		goto ag
	}
	x = b + 52
	bi = 0
	dp = m.G0
	h = dp - 16
	m.G0 = h
	bj = *(*int32)(unsafe.Add(a, uint32(x)))
	bt = *(*int64)(unsafe.Add(a, uint32(bj+72)))
	if bt&-4294967296 != -498216206336 {
		goto ah
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = -532575944704
	m.StepsLeft = c - 1
	Fn1121(m, bj, 7, h)
	a = m.M
	c = m.StepsLeft
	dW = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	N = base.I32_wrap_i64(bt)
	*(*int64)(unsafe.Add(a, uint32(N+16))) = base.I64_extend_i32_u(bi) | -541165879296
	m.StepsLeft = c - 1
	Fn1121(m, N, 1, H)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(h))) = dW | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, N, 2, h)
	a = m.M
	c = m.StepsLeft
	O = N
r:
	m.G0 = h + 16
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = O
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bk
	if O == 0 {
		goto ai
	}
	an = b + 32
	dr = m.G0
	j = dr - 16
	m.G0 = j
	bl = *(*int32)(unsafe.Add(a, uint32(x)))
	bu = *(*int64)(unsafe.Add(a, uint32(bl - -64)))
	if bu&-4294967296 != -532575944704 {
		goto aj
	}
	d0 = int64(*(*uint32)(unsafe.Add(a, uint32(an))))
	*(*int64)(unsafe.Add(a, uint32(j))) = d0 | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, bl, 6, j)
	a = m.M
	c = m.StepsLeft
	z = 1
e:
	m.G0 = j + 16
	dA = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dB = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dA))) = dB
	if z == 0 {
		o = q
		k = r
		goto a
	}
	dC = *(*int32)(unsafe.Add(a, uint32(b)+52))
	dD = *(*int32)(unsafe.Add(a, uint32(dC+56)))
	if dD&-2 != 0 {
		goto s
	}
	bn = 0
	m.StepsLeft = c - 1
	dE = Fn5340(m, l0, x, bn, H)
	a = m.M
	c = m.StepsLeft
	if dE == bn {
		o = q
		k = r
		goto a
	}
s:
	d1 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = d1 | -498216206336
	if I == af {
		goto ak
	}
	ap = *(*int32)(unsafe.Add(a, uint32(w)+88))
	*(*int32)(unsafe.Add(a, uint32(w)+88)) = p
	if p != 0 {
		goto al
	}
	bo = 0
am:
	*(*int32)(unsafe.Add(a, uint32(w)+84)) = bo
	if ap != 0 {
		goto an
	}
ao:
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dI = *(*int32)(unsafe.Add(a, uint32(dH)))
	m.StepsLeft = c - 1
	dJ = Fn1079(m, dI, l0, l2)
	a = m.M
	c = m.StepsLeft
	o = 0
	k = dJ
	goto a
ac:
	dj = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	dk = *(*int32)(unsafe.Add(a, uint32(dj-12)))
	if dk == 0 {
		goto i
	}
	goto ad
ag:
	m.StepsLeft = c - 1
	bh = Fn6690(m, l0, 8637704, 1)
	a = m.M
	c = m.StepsLeft
	if bh == 0 {
		o = q
		k = r
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = a4
	dl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = dl
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = base.I64_extend_i32_u(bh) | -498216206336
	m.StepsLeft = c - 1
	dm = Fn1951(m, l0, al, b+32)
	a = m.M
	c = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(b)+24))
	do = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	if dm != 0 {
		goto s
	}
	o = q
	k = r
	goto a
ah:
	am = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = am
	dq = 45
	*(*uint8)(unsafe.Add(a, uint32(h)+8)) = uint8(dq)
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	m.StepsLeft = c - 1
	y = Fn6850(m, l0, 25454256, 8637760, h)
	a = m.M
	c = m.StepsLeft
	if y == am {
		O = am
		goto r
	}
	dV = int64(*(*uint32)(unsafe.Add(a, uint32(al))))
	*(*int64)(unsafe.Add(a, uint32(y+16))) = base.I64_extend_i32_u(bi) | -541165879296
	m.StepsLeft = c - 1
	Fn1121(m, y, 1, H)
	a = m.M
	c = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(h))) = dV | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, y, 2, h)
	a = m.M
	c = m.StepsLeft
	O = y
	goto r
ai:
	*(*int32)(unsafe.Add(a, uint32(G))) = bk
	o = q
	k = r
	goto a
aj:
	bm = base.I32_wrap_i64(bu)
	ds = *(*int32)(unsafe.Add(a, uint32(bm)))
	dt = *(*int32)(unsafe.Add(a, uint32(ds)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)))
	if du != 25454256 {
		dZ = int64(*(*uint32)(unsafe.Add(a, uint32(an))))
		m.StepsLeft = c - 1
		dz = Fn1734(m, bm, l0, dZ|-498216206336)
		a = m.M
		c = m.StepsLeft
		z = dz
		goto e
	}
	P = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = P
	dv = 45
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(dv)
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	m.StepsLeft = c - 1
	ao = Fn6850(m, l0, 25516024, 8637760, j)
	a = m.M
	c = m.StepsLeft
	if ao == P {
		z = P
		goto e
	}
	dw = *(*int32)(unsafe.Add(a, uint32(x)))
	dX = int64(*(*uint32)(unsafe.Add(a, uint32(dw - -64))))
	bv = -498216206336
	dY = int64(*(*uint32)(unsafe.Add(a, uint32(an))))
	m.StepsLeft = c - 1
	dx = Fn4700(m, ao, l0, dX|bv, dY|bv)
	a = m.M
	c = m.StepsLeft
	if dx == 0 {
		z = P
		goto e
	}
	dy = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(j))) = base.I64_extend_i32_u(ao) | -498216206336
	m.StepsLeft = c - 1
	Fn1121(m, dy, 6, j)
	a = m.M
	c = m.StepsLeft
	z = 1
	goto e
ak:
	o = 0
	k = 1
	goto a
al:
	dF = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bo = dF
	goto am
an:
	dG = *(*int32)(unsafe.Add(a, uint32(ap)+792))
	*(*int32)(unsafe.Add(a, uint32(ap)+792)) = dG - 1
	goto ao
O:
	dO = *(*int32)(unsafe.Add(a, uint32(p)+4))
	bp = dO
	goto P
}
func Fn5989(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var az, c, aA, K, L, aB, N, aC, aD, v, f, aE, O, P, aF, Q int32
	var R, aG, S, T, U, l, V, aH, W, aI, aJ, aK, aL, aM, aN, aO int32
	var n, w, x, h, aP, aQ, X, o, e, aR, aS, aT, y, Y, aU, aV int32
	var Z, z, p, aa, aW, aX, aY, aZ, a0, a1, a2, a3, q, A, ab, a4 int32
	var a5, a6, B, ac, a7, a8, ad, ae, a9, r, C, D, af, ba, bb, ag int32
	var ah, bc, bd, be, bf, E, ai, bg, bh, aj, bi, bj, bk, F, g, bl int32
	var ak, al, bm, am, an, bn, ao, ap, aq, s, ar, bo, as, bp, bq, br int32
	var bs, bt, bu, bv, t, G, H, i, bw, bx, at, j, u, au, by, bz int32
	var bA, bB, I, av, bC, bD, aw, k, bE, bF, bG, bH, bI, J, ax, bJ int32
	var bK, ay, d int32
	var bL, bM, bN, bO int64
	_, _, _, _, _, _ = aV, a8, bb, bh, bD, bK
	az = m.G0
	c = az - 32
	m.G0 = c
	if uint32(l3) < 13 {
		d = 1
		goto a
	}
	if 1073741823 <= uint32(l3) {
		goto B
	}
	N = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch N {
	case 0:
		goto C
	default:
	case 2:
		goto D
	case 3:
		goto E
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	bO = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 8589934592
	bi = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25380908
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = N
	*(*int64)(unsafe.Add(a, uint32(c)+20)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bi
	bj = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(bj)+1308)))
	if bk != 1 {
		goto b
	}
	F = (l3<<1 + 7) & -8
	if 1024 < uint32(F) {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	bl = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(g)))
	al = ak + F
	if uint32(bl) < uint32(al) {
		goto F
	}
	ao = ak
	ap = al
G:
	*(*int32)(unsafe.Add(a, uint32(g))) = ap
	j = ao
	u = 1
d:
	au = l2 << 1
	if au != 0 {
		goto H
	}
I:
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch bz - 2 {
	case 0:
		goto J
	case 1:
		goto K
	default:
	}
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = j
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	k = 1
o:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25380908
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(bE))) = bF
	bG = *(*int32)(unsafe.Add(a, uint32(c)+28))
	switch bG - 2 {
	case 0:
		goto L
	case 1:
		goto M
	default:
		d = k
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
B:
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = aA + K
	L = 0
	m.StepsLeft = b - 1
	Fn11038(m, l1, 129, L, K)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+160))
	*(*int32)(unsafe.Add(a, uint32(l1)+160)) = aB - 1
	d = L
	goto a
e:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = l3
	d = 1
	goto a
E:
	ae = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ae
	a9 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 8589934592
	r = a9 - 8
	C = l3 << 1
	m.StepsLeft = b - 1
	D = Fn1064(m, r, C+10)
	a = m.M
	b = m.StepsLeft
	if D == ae {
		goto N
	}
	ag = 2
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = C + ag
	ah = D + 8
	bc = 0
	*(*uint16)(unsafe.Add(a, uint32(ah+C))) = uint16(bc)
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch bd - ag {
	case 0:
		goto O
	case 1:
		goto P
	default:
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ah
	goto f
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	z = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 8589934592
	p = l3 << 1
	m.StepsLeft = b - 1
	aa = Fn1064(m, z, p)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		ab = aa
		goto q
	}
	aW = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX+172)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+112))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+968))
	if a0 != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3511(m, aW+832)
	a = m.M
	b = m.StepsLeft
	switch int32(2) {
	case 0:
		goto Q
	case 1:
		goto R
	case 2:
		goto S
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
C:
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(aC)+1308)))
	if aD != 1 {
		goto c
	}
	v = (l3<<1 + 7) & -8
	if 1024 < uint32(v) {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	aE = *(*int32)(unsafe.Add(a, uint32(f)+4))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	P = O + v
	if uint32(aE) < uint32(P) {
		goto T
	}
	S = O
	T = P
U:
	*(*int32)(unsafe.Add(a, uint32(f))) = T
	o = 1
	e = S
h:
	bL = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = bL
	bM = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = bM
	bN = *(*int64)(unsafe.Add(a, uint32(l0)))
	*(*int64)(unsafe.Add(a, uint32(e))) = bN
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch aR - 2 {
	case 0:
		goto V
	case 1:
		goto W
	default:
	}
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = e
	goto f
c:
	if uint32(l3) <= 256 {
		goto X
	}
	x = l3 << 1
	m.StepsLeft = b - 1
	h = Fn1061(m, x+10)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto e
	}
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	aP = 1
	aQ = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(aP))
	X = h + 8
	*(*uint16)(unsafe.Add(a, uint32(X+x))) = uint16(aQ)
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = x + 2
	o = 3
	e = X
	goto h
T:
	m.StepsLeft = b - 1
	aF = Fn3680(m, f)
	a = m.M
	b = m.StepsLeft
	if aF != 99 {
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(f)))
	R = Q + v
	aG = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if uint32(aG) < uint32(R) {
		goto c
	}
	S = Q
	T = R
	goto U
X:
	U = 2
	l = l3 << 1
	m.StepsLeft = b - 1
	V = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		o = U
		e = V
		goto h
	}
	aH = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	W = 0
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+172)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+112))
	aL = *(*int32)(unsafe.Add(a, uint32(aK)+968))
	if aL != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3511(m, aH+832)
	a = m.M
	b = m.StepsLeft
	switch W {
	case 0:
		goto Y
	case 1:
		goto Z
	case 2:
		goto aa
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	if w != 0 {
		o = U
		e = w
		goto h
	}
	d = 0
	goto a
s:
	goto ab
i:
	w = 0
	goto s
j:
	if n != 0 {
		w = n
		goto s
	}
	if l1 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto i
Y:
	m.StepsLeft = b - 1
	aO = Fn1061(m, l)
	a = m.M
	b = m.StepsLeft
	n = aO
	goto j
aa:
	m.StepsLeft = b - 1
	aN = Fn1064(m, W, l)
	a = m.M
	b = m.StepsLeft
	n = aN
	goto j
Z:
	m.StepsLeft = b - 1
	aM = Fn1063(m, l, 1)
	a = m.M
	b = m.StepsLeft
	n = aM
	goto j
t:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto r
W:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	y = aT - 8
	Y = 1
	aU = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(y))), base.Ui32(Y)))
	if aU != Y {
		goto r
	}
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	Z = y
	goto t
V:
	aS = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	Z = aS
	goto t
q:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	switch a4 - 2 {
	case 0:
		goto ac
	case 1:
		goto ad
	default:
	}
u:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = ab
	goto f
ae:
	if A != 0 {
		ab = A
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
v:
	goto ae
g:
	A = 0
	goto v
k:
	if q != 0 {
		A = q
		goto v
	}
	if l1 == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto g
Q:
	m.StepsLeft = b - 1
	a3 = Fn1061(m, p)
	a = m.M
	b = m.StepsLeft
	q = a3
	goto k
S:
	m.StepsLeft = b - 1
	a2 = Fn1064(m, z, p)
	a = m.M
	b = m.StepsLeft
	q = a2
	goto k
R:
	m.StepsLeft = b - 1
	a1 = Fn1063(m, p, 1)
	a = m.M
	b = m.StepsLeft
	q = a1
	goto k
w:
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
	goto u
ad:
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	B = a6 - 8
	ac = 1
	a7 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(B))), base.Ui32(ac)))
	if a7 != ac {
		goto u
	}
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(B)))))
	ad = B
	goto w
ac:
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	ad = a5
	goto w
N:
	af = 1
	ba = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(r))), base.Ui32(af)))
	if ba != af {
		goto e
	}
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(r)))))
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto e
x:
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	goto p
P:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	E = bf - 8
	ai = 1
	bg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(E))), base.Ui32(ai)))
	if bg != ai {
		goto p
	}
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)))))
	aj = E
	goto x
O:
	be = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aj = be
	goto x
b:
	if uint32(l3) <= 256 {
		goto af
	}
	H = l3 << 1
	m.StepsLeft = b - 1
	i = Fn1061(m, H+10)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto ag
	}
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	bw = 1
	bx = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(bw))
	at = i + 8
	*(*uint16)(unsafe.Add(a, uint32(at+H))) = uint16(bx)
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = H + 2
	j = at
	u = 3
	goto d
F:
	m.StepsLeft = b - 1
	bm = Fn3680(m, g)
	a = m.M
	b = m.StepsLeft
	if bm != 99 {
		goto b
	}
	am = *(*int32)(unsafe.Add(a, uint32(g)))
	an = am + F
	bn = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(bn) < uint32(an) {
		goto b
	}
	ao = am
	ap = an
	goto G
af:
	aq = 2
	s = l3 << 1
	m.StepsLeft = b - 1
	ar = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		j = ar
		u = aq
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	as = 0
	bp = m.G1
	bq = *(*int32)(unsafe.Add(a, uint32(bp+172)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+112))
	bs = *(*int32)(unsafe.Add(a, uint32(br)+968))
	if bs != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3511(m, bo+832)
	a = m.M
	b = m.StepsLeft
	switch as {
	case 0:
		goto ah
	case 1:
		goto ai
	case 2:
		goto aj
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	if G != 0 {
		j = G
		u = aq
		goto d
	}
	k = 0
	goto o
y:
	goto ak
l:
	G = 0
	goto y
m:
	if t != 0 {
		G = t
		goto y
	}
	if l1 == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto l
ah:
	m.StepsLeft = b - 1
	bv = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	t = bv
	goto m
aj:
	m.StepsLeft = b - 1
	bu = Fn1064(m, as, s)
	a = m.M
	b = m.StepsLeft
	t = bu
	goto m
ai:
	m.StepsLeft = b - 1
	bt = Fn1063(m, s, 1)
	a = m.M
	b = m.StepsLeft
	t = bt
	goto m
ag:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	k = 0
	goto o
H:
	by = *(*int32)(unsafe.Add(a, uint32(c)+24))
	base.MemoryCopy(m, j, by, au)
	goto I
z:
	m.StepsLeft = b - 1
	Fn1062(m, aw)
	a = m.M
	b = m.StepsLeft
	goto n
K:
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	I = bB - 8
	av = 1
	bC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(I))), base.Ui32(av)))
	if bC != av {
		goto n
	}
	bD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)))))
	aw = I
	goto z
J:
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	aw = bA
	goto z
A:
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	d = k
	goto a
M:
	bI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	J = bI - 8
	ax = 1
	bJ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(J))), base.Ui32(ax)))
	if bJ != ax {
		d = k
		goto a
	}
	bK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J)))))
	ay = J
	goto A
L:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+24))
	ay = bH
	goto A
}
func Fn6212(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var v, bA, b, bB, bC, bD, f, ad, h, bE, bF, ae, bG, bH, bI, bJ int32
	var j, af, bK, bL, ag, bM, bN, bO, bP, bQ, bR, bS, bT, bU, w, ah int32
	var ai, aj, L, bV, ak, bW, l, bX, al, am, D, bY, bZ, an, x, N int32
	var E, F, y, ao, ap, G, q, H, b0, O, aq, P, ar, as, at, d int32
	var Q, R, b1, b2, c, b3, b4, au, S, b5, b6, b7, av, b8, b9, T int32
	var ca, aw, ax, ay, az, cb, cc, U, cd, aA, aB, aC, aD, ce, cf, V int32
	var cg, aE, aF, aG, W, ch, aH, aI, aJ, aK, ci, cj, I, ck, aL, aM int32
	var aN, cl, aO, aP, aQ, aR, cm, cn, X, co, aS, aT, aU, J, cp, aV int32
	var aW, aX, cq, aY, aZ, a0, a1, cr, cs, z, ct, a2, a3, a4, cu, a5 int32
	var a6, a7, cv, a8, a9, ba, bb, cw, cx, i, bc, cy, cz, cA, cB, bd int32
	var be, cC, cD, cE, cF, cG, cH, cI, cJ, cK, cL, Y, bf, Z, cM, K int32
	var A, cN, aa, bg, bh, cO, g, bi, r, cP, cQ, bj, cR, cS, cT, cU int32
	var k, bk, cV, cW, bl, cX, cY, cZ, c0, c1, c2, c3, c4, c5, B, bm int32
	var bn, bo, ab, c6, bp, c7, bq, c8, c9, br, bs, da, db, dc, dd, s int32
	var de, df, bt int32
	var bu, bv, t, u, dg, n, o, bw, bx int64
	var by, C, dh, di, ac, bz, dj, p float64
	v = 0
	bA = m.G0
	b = bA - 80
	m.G0 = b
	bB = *(*int32)(unsafe.Add(a, uint32(l2)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+4)))
	if bD&16 == v {
		q = v
		goto i
	}
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	ad = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if ad != 0 {
		l = ad
		goto e
	}
	h = 0
	bE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE-16))))
	if bF&8 != 0 {
		j = h
		goto b
	}
	bu = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if bu&-4294967296 == -515396075520 {
		j = h
		goto b
	}
	ae = base.I32_wrap_i64(bu)
	if ae == 0 {
		j = h
		goto b
	}
	bv = *(*int64)(unsafe.Add(a, uint32(ae+40)))
	if base.B2i32(bv&8 == 0) == 0 {
		goto q
	}
	if bv&16 == 0 {
		j = h
		goto b
	}
	bG = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if bG != 0 {
		j = h
		goto b
	}
	bH = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if bH != 0 {
		j = h
		goto b
	}
	bI = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if bI != 0 {
		j = 1
		goto b
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	j = base.B2i32(bJ != 0)
b:
	af = j
r:
	if af != 0 {
		l = h
		goto e
	}
	bK = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bK-16))))
	if bL&8 == 0 {
		l = h
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bM = *(*int32)(unsafe.Add(a, uint32(ag)))
	bN = *(*int32)(unsafe.Add(a, uint32(bM)))
	bO = *(*int32)(unsafe.Add(a, uint32(bN)))
	if bO != 25489056 {
		l = h
		goto e
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if bP == 0 {
		l = h
		goto e
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(ag+16)))
	bR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bQ)+8))))
	bS = *(*int32)(unsafe.Add(a, uint32(f+32)))
	bT = *(*int32)(unsafe.Add(a, uint32(f)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	w = *(*int32)(unsafe.Add(a, uint32(bU)))
	if base.B2i32(uint32(w) < 25493792)|base.B2i32(25494656 <= uint32(w)) != 0 {
		goto s
	}
	ah = 25494368
	if uint32(w) < uint32(ah) {
		goto t
	}
	ai = ah
u:
	if uint32(w) < 25494080 {
		goto v
	}
	aj = ai
w:
	L = base.I32_div_s(w-aj, int32(24))
	if base.B2i32(14 < uint32(L))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(L)%32))&1 == 0) != 0 {
		goto x
	}
	bV = *(*int32)(unsafe.Add(a, uint32(L<<2)+uint32(_consts[5])))
	ak = bV
y:
	bW = base.I32_div_u_s(bR-bS, ak)
	l = bW
e:
	if base.B2i32(uint32(l-l4) < uint32(l3))|base.B2i32(uint32(l) < uint32(l4)) != 0 {
		q = v
		goto i
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	al = *(*int32)(unsafe.Add(a, uint32(bX)+12))
	am = *(*int32)(unsafe.Add(a, uint32(al-12)))
	if uint32(l3) < uint32(am) {
		goto z
	}
	D = am
A:
	if D == 0 {
		G = v
		goto j
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l1)))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY+40)))
	an = bZ + l4<<3
	x = an
	N = al
	E = v
B:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	t = *(*int64)(unsafe.Add(a, uint32(N)))
	u = t & -4294967296
	if 18446743536838639616 <= uint64(t) {
		goto C
	}
	if u == -541165879296 {
		goto D
	}
	if 18446743528248705024 <= uint64(t) {
		F = x
		goto k
	}
	y = x
	C = base.F64_reinterpret_i64(t)
h:
	*(*float64)(unsafe.Add(a, uint32(y))) = C
	ao = 8
	ap = E + 1
	if D != ap {
		x = x + ao
		N = N + ao
		E = ap
		goto B
	}
	G = D
j:
	if l3 == G {
		bt = 1
		goto E
	}
	q = G
i:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	H = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = H
	b0 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b0
	if uint32(l3) <= uint32(q) {
		goto F
	}
	O = b + 16
	aq = 3
	P = l0 + 48
	ar = 1
	as = b + 52
	at = b + 32
	d = q
	Q = q<<(uint(ar)%32) | ar
	R = q<<(uint(aq)%32) + l4<<(uint(aq)%32)
G:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = H
	dg = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	b1 = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(H))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = b1
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dg | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = P
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	b2 = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*int32)(unsafe.Add(a, uint32(P))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = b2
	if 0 <= d {
		goto H
	}
	c = b + 70
	if uint32(d) <= 999999 {
		goto I
	}
	if uint32(d) <= 99999999 {
		goto J
	}
	X = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto K
	}
	z = 1
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(X<<(uint(z)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ct)
	a2 = d - X*100000000
	a3 = 1000000
	a4 = base.I32_div_u_s(a2, a3)
	cu = int32(*(*uint16)(unsafe.Add(a, uint32(a4<<(uint(z)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cu)
	a5 = a2 - a4*a3
	a6 = 10000
	a7 = base.I32_div_u_s(a5, a6)
	cv = int32(*(*uint16)(unsafe.Add(a, uint32(a7<<(uint(z)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cv)
	a8 = a5 - a7*a6
	a9 = 65535
	ba = 100
	bb = base.I32_div_u_s(a8&a9, ba)
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<(uint(z)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cw)
	cx = int32(*(*uint16)(unsafe.Add(a, uint32((a8-bb*ba)&a9<<(uint(z)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cx)
	i = b + 80
a:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	m.StepsLeft = e - 1
	bc = Fn6707(m, l0, c, i-c, b+56)
	a = m.M
	e = m.StepsLeft
	if bc == 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bc
M:
	cy = *(*int32)(unsafe.Add(a, uint32(l2)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)))
	cA = *(*int32)(unsafe.Add(a, uint32(cz)))
	cB = *(*int32)(unsafe.Add(a, uint32(cA)))
	bd = *(*int32)(unsafe.Add(a, uint32(cB)+20))
	if bd != 0 {
		goto N
	}
O:
	m.StepsLeft = e - 1
	cC = Fn6978(m, l0, l2, at, as, O)
	a = m.M
	e = m.StepsLeft
	cD = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cD))) = cE
	cF = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cF))) = cG
	if cC != 0 {
		goto l
	}
	s = 0
f:
	de = *(*int32)(unsafe.Add(a, uint32(b)+8))
	df = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	bt = s
E:
	m.G0 = b + 80
	m.StepsLeft = e
	return bt
q:
	af = 1
	goto r
x:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
s:
	ak = 1
	goto y
t:
	ai = 25494080
	goto u
v:
	aj = 25493792
	goto w
z:
	D = l3
	goto A
k:
	if u == -532575944704 {
		y = F
		C = float64(0)
		goto h
	}
	if base.I32_wrap_i64(t) != 0 {
		goto P
	}
	by = float64(0)
Q:
	if u == -515396075520 {
		y = F
		C = by
		goto h
	}
	y = F
	C = math.Float64frombits(uint64(0x7ff8000000000000))
	goto h
C:
	if base.B2i32(base.B2i32(u == -532575944704)|base.B2i32(u == -515396075520) == 0)&base.B2i32(u != -523986010112) != 0 {
		G = E
		goto j
	}
	F = an + E<<3
	goto k
D:
	y = x
	C = base.F64_convert_i32_s(base.I32_wrap_i64(t))
	goto h
P:
	by = float64(1)
	goto Q
F:
	s = 1
	goto f
m:
	s = 0
	goto f
L:
	da = *(*int32)(unsafe.Add(a, uint32(b)+44))
	db = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(da))) = db
	dc = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dd = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	s = 0
	goto f
H:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = Q
	goto M
I:
	if uint32(d) <= 9999 {
		goto R
	}
	T = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto S
	}
	U = 1
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(U)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cd)
	aA = d - T*10000
	aB = 65535
	aC = 100
	aD = base.I32_div_u_s(aA&aB, aC)
	ce = int32(*(*uint16)(unsafe.Add(a, uint32(aD<<(uint(U)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(ce)
	cf = int32(*(*uint16)(unsafe.Add(a, uint32((aA-aD*aC)&aB<<(uint(U)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cf)
	i = b + 76
	goto a
R:
	if uint32(d) <= 99 {
		goto T
	}
	au = d & 65535
	S = base.I32_div_u_s(au, int32(100))
	if uint32(d) <= 999 {
		goto U
	}
	av = 1
	b8 = int32(*(*uint16)(unsafe.Add(a, uint32(S<<(uint(av)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(b8)
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32((d-S*100)&65535<<(uint(av)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(b9)
	i = b + 74
	goto a
T:
	if !(uint32(d) <= 9) {
		b4 = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(b4)
		i = b + 72
		goto a
	}
	b3 = d | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b3)
	i = b + 71
	goto a
U:
	b5 = S | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(b5)
	b6 = base.I32_rem_u_s(au, int32(100))
	b7 = int32(*(*uint16)(unsafe.Add(a, uint32(b6<<1)+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(b7)
	i = b + 73
	goto a
S:
	ca = T | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ca)
	aw = base.I32_rem_u_s(d, int32(10000))
	ax = 100
	ay = base.I32_div_u_s(aw, ax)
	az = 1
	cb = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<(uint(az)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cb)
	cc = int32(*(*uint16)(unsafe.Add(a, uint32((aw-ay*ax)&65535<<(uint(az)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cc)
	i = b + 75
	goto a
J:
	V = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		I = 1
		ck = int32(*(*uint16)(unsafe.Add(a, uint32(V<<(uint(I)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(ck)
		aL = d - V*1000000
		aM = 10000
		aN = base.I32_div_u_s(aL, aM)
		cl = int32(*(*uint16)(unsafe.Add(a, uint32(aN<<(uint(I)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cl)
		aO = aL - aN*aM
		aP = 65535
		aQ = 100
		aR = base.I32_div_u_s(aO&aP, aQ)
		cm = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<(uint(I)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cm)
		cn = int32(*(*uint16)(unsafe.Add(a, uint32((aO-aR*aQ)&aP<<(uint(I)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cn)
		i = b + 78
		goto a
	}
	cg = V + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cg)
	aE = base.I32_rem_u_s(d, int32(1000000))
	aF = 10000
	aG = base.I32_div_u_s(aE, aF)
	W = 1
	ch = int32(*(*uint16)(unsafe.Add(a, uint32(aG<<(uint(W)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(ch)
	aH = aE - aG*aF
	aI = 65535
	aJ = 100
	aK = base.I32_div_u_s(aH&aI, aJ)
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<(uint(W)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(ci)
	cj = int32(*(*uint16)(unsafe.Add(a, uint32((aH-aK*aJ)&aI<<(uint(W)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cj)
	i = b + 77
	goto a
K:
	co = X | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(co)
	aS = base.I32_rem_u_s(d, int32(100000000))
	aT = 1000000
	aU = base.I32_div_u_s(aS, aT)
	J = 1
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(aU<<(uint(J)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cp)
	aV = aS - aU*aT
	aW = 10000
	aX = base.I32_div_u_s(aV, aW)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32(aX<<(uint(J)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cq)
	aY = aV - aX*aW
	aZ = 65535
	a0 = 100
	a1 = base.I32_div_u_s(aY&aZ, a0)
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<(uint(J)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cr)
	cs = int32(*(*uint16)(unsafe.Add(a, uint32((aY-a1*a0)&aZ<<(uint(J)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(cs)
	i = b + 79
	goto a
l:
	n = *(*int64)(unsafe.Add(a, uint32(b)+16))
	o = n & -4294967296
	if 18446743536838639616 <= uint64(n) {
		goto V
	}
	if o == -541165879296 {
		p = base.F64_convert_i32_s(base.I32_wrap_i64(n))
		goto d
	}
	if uint64(n) < 18446743528248705024 {
		p = base.F64_reinterpret_i64(n)
		goto d
	}
	if o == -532575944704 {
		p = float64(0)
		goto d
	}
	if o != -515396075520 {
		goto n
	}
W:
	if base.I32_wrap_i64(n) != 0 {
		goto X
	}
	bz = float64(0)
Y:
	p = bz
d:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bi = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if bi != 0 {
		goto Z
	}
	r = 0
	cP = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(cP-16))))
	if cQ&8 != 0 {
		k = r
		goto c
	}
	bw = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if bw&-4294967296 == -515396075520 {
		k = r
		goto c
	}
	bj = base.I32_wrap_i64(bw)
	if bj == 0 {
		k = r
		goto c
	}
	bx = *(*int64)(unsafe.Add(a, uint32(bj+40)))
	if base.B2i32(bx&8 == 0) == 0 {
		goto aa
	}
	if bx&16 == 0 {
		k = r
		goto c
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if cR != 0 {
		k = r
		goto c
	}
	cS = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if cS != 0 {
		k = r
		goto c
	}
	cT = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if cT != 0 {
		k = 1
		goto c
	}
	cU = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	k = base.B2i32(cU != 0)
c:
	bk = k
ab:
	if bk != 0 {
		goto g
	}
	cV = *(*int32)(unsafe.Add(a, uint32(g)+12))
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV-16))))
	if cW&8 == 0 {
		goto g
	}
	bl = *(*int32)(unsafe.Add(a, uint32(g+16)))
	cX = *(*int32)(unsafe.Add(a, uint32(bl)))
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	cZ = *(*int32)(unsafe.Add(a, uint32(cY)))
	if cZ != 25489056 {
		goto g
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if c0 == 0 {
		goto g
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(bl+16)))
	c2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c1)+8))))
	c3 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	c4 = *(*int32)(unsafe.Add(a, uint32(g)))
	c5 = *(*int32)(unsafe.Add(a, uint32(c4)))
	B = *(*int32)(unsafe.Add(a, uint32(c5)))
	if base.B2i32(uint32(B) < 25493792)|base.B2i32(25494656 <= uint32(B)) != 0 {
		goto ac
	}
	bm = 25494368
	if uint32(B) < uint32(bm) {
		goto ad
	}
	bn = bm
ae:
	if uint32(B) < 25494080 {
		goto af
	}
	bo = bn
ag:
	ab = base.I32_div_s(B-bo, int32(24))
	if base.B2i32(14 < uint32(ab))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(ab)%32))&1 == 0) != 0 {
		goto ah
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[5])))
	bp = c6
ai:
	c7 = base.I32_div_u_s(c2-c3, bp)
	bq = c7
aj:
	if uint32(bq) <= uint32(l4+d) {
		goto g
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(l1)))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8+40)))
	*(*float64)(unsafe.Add(a, uint32(c9+R))) = p
g:
	br = 1
	bs = d + br
	if l3 != bs {
		d = bs
		Q = Q + 2
		R = R + 8
		goto G
	}
	s = br
	goto f
ak:
	m.StepsLeft = e - 1
	cH = m.T0[be].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, at, as, O)
	a = m.M
	e = m.StepsLeft
	cI = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cI))) = cJ
	cK = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cL = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cK))) = cL
	if cH != 0 {
		goto l
	}
	s = 0
	goto f
N:
	be = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	if be != 0 {
		goto ak
	}
	goto O
o:
	dj = *(*float64)(unsafe.Add(a, uint32(b)+24))
	p = dj
	goto d
al:
	m.StepsLeft = e - 1
	cO = Fn1672(m, l0, O, b+24)
	a = m.M
	e = m.StepsLeft
	if cO == 0 {
		goto m
	}
	goto o
n:
	p = math.Float64frombits(uint64(0x7ff8000000000000))
	goto d
V:
	if o == -532575944704 {
		p = float64(0)
		goto d
	}
	if o == -523986010112 {
		goto n
	}
	if o == -515396075520 {
		goto W
	}
	if o != -489626271744 {
		goto al
	}
	Y = base.I32_wrap_i64(n)
	bf = *(*int32)(unsafe.Add(a, uint32(Y)))
	if bf&16 == 0 {
		goto am
	}
	K = Y
	A = bf
an:
	if A&2048 != 0 {
		ac = base.F64_convert_i32_u(int32(uint32(A) >> 16))
		goto p
	}
	cN = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if A&64 != 0 {
		goto ao
	}
	aa = cN
ap:
	bg = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if A&1024 != 0 {
		goto aq
	}
	m.StepsLeft = e - 1
	di = Fn1803(m, aa, bg)
	a = m.M
	e = m.StepsLeft
	ac = di
p:
	*(*float64)(unsafe.Add(a, uint32(b+24))) = ac
	bh = 1
ar:
	if bh != 0 {
		goto o
	}
	goto m
am:
	m.StepsLeft = e - 1
	Z = Fn5955(m, Y, l0)
	a = m.M
	e = m.StepsLeft
	if Z != 0 {
		cM = *(*int32)(unsafe.Add(a, uint32(Z)))
		K = Z
		A = cM
		goto an
	}
	bh = 0
	goto ar
ao:
	aa = K + 8
	goto ap
aq:
	m.StepsLeft = e - 1
	dh = Fn1801(m, aa, bg)
	a = m.M
	e = m.StepsLeft
	ac = dh
	goto p
X:
	bz = float64(1)
	goto Y
Z:
	bq = bi
	goto aj
aa:
	bk = 1
	goto ab
ah:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	bp = 1
	goto ai
ad:
	bn = 25494080
	goto ae
af:
	bo = 25493792
	goto ag
}
func Fn6304(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	e := m.StepsLeft
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	a := m.M
	var bF, b, f, bG, bH, bI, bJ, bK, ah, h, bL, bM, ai, bN, bO, bP int32
	var bQ, j, aj, bR, bS, ak, bT, bU, bV, bW, bX, bY, bZ, b0, b1, p int32
	var al, am, an, C, b2, ao, b3, l, b4, ap, D, E, b5, b6, F, G int32
	var H, u, I, b7, J, b8, aq, ar, v, as, b9, ca, at, cb, w, x int32
	var y, au, K, av, aw, ax, d, L, N, cc, cd, c, ce, cf, ay, O int32
	var cg, ch, ci, az, cj, ck, P, cl, aA, aB, aC, aD, cm, cn, Q, co int32
	var aE, aF, aG, aH, cp, cq, R, cr, aI, aJ, aK, S, cs, aL, aM, aN int32
	var aO, ct, cu, z, cv, aP, aQ, aR, cw, aS, aT, aU, aV, cx, cy, T int32
	var cz, aW, aX, aY, A, cA, aZ, a0, a1, cB, a2, a3, a4, a5, cC, cD int32
	var q, cE, a6, a7, a8, cF, a9, ba, bb, cG, bc, bd, be, bf, cH, cI int32
	var i, bg, cJ, cK, cL, cM, bh, bi, cN, cO, cP, cQ, cR, cS, cT, cU int32
	var cV, cW, B, U, cX, V, cY, r, W, cZ, X, c0, g, bj, n, c1 int32
	var c2, bk, c3, c4, c5, c6, k, bl, c7, c8, bm, c9, da, db, dc, dd int32
	var de, df, dg, dh, s, bn, bo, bp, Y, di, bq, dj, br, dk, dl, bs int32
	var bt, dm, dn, do, dp, o, dq, dr, Z int32
	var bu, bv, aa, ab, bw, ds, ac, bx, ad, dt, ae, by, bz, du, af, bA int64
	var bB, dv, ag, bC, t, bD, bE int64
	bF = m.G0
	b = bF - 80
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	bG = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(bG-16))))
	if bH&8 != 0 {
		goto m
	}
	m.StepsLeft = e - 1
	ca = Fn6216(m, l0, l1, l2, l3, l4)
	a = m.M
	e = m.StepsLeft
	Z = ca
i:
	m.G0 = b + 80
	m.StepsLeft = e
	return Z
d:
	dq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	Z = o
	goto i
j:
	au = 3
	K = l0 + 48
	av = 1
	aw = b + 52
	ax = b + 32
	d = w
	L = w<<(uint(au)%32) + l4<<(uint(au)%32)
	N = w<<(uint(av)%32) | av
n:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = x
	dt = int64(*(*uint32)(unsafe.Add(a, uint32(l2))))
	cc = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(x))) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cc
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = dt | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = K
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 2
	cd = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*int32)(unsafe.Add(a, uint32(K))) = b + 44
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cd
	if 0 <= d {
		goto o
	}
	c = b + 70
	if uint32(d) <= 999999 {
		goto p
	}
	if uint32(d) <= 99999999 {
		goto q
	}
	T = base.I32_div_u_s(d, int32(100000000))
	if uint32(d) <= 999999999 {
		goto r
	}
	q = 1
	cE = int32(*(*uint16)(unsafe.Add(a, uint32(T<<(uint(q)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cE)
	a6 = d - T*100000000
	a7 = 1000000
	a8 = base.I32_div_u_s(a6, a7)
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(a8<<(uint(q)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cF)
	a9 = a6 - a8*a7
	ba = 10000
	bb = base.I32_div_u_s(a9, ba)
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(bb<<(uint(q)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cG)
	bc = a9 - bb*ba
	bd = 65535
	be = 100
	bf = base.I32_div_u_s(bc&bd, be)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(bf<<(uint(q)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cH)
	cI = int32(*(*uint16)(unsafe.Add(a, uint32((bc-bf*be)&bd<<(uint(q)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cI)
	i = b + 80
a:
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = 0
	m.StepsLeft = e - 1
	bg = Fn6707(m, l0, c, i-c, b+56)
	a = m.M
	e = m.StepsLeft
	if bg == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = bg
t:
	cJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	cK = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cL = *(*int32)(unsafe.Add(a, uint32(cK)))
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	bh = *(*int32)(unsafe.Add(a, uint32(cM)+20))
	if bh != 0 {
		goto u
	}
v:
	m.StepsLeft = e - 1
	cN = Fn6978(m, l0, l2, ax, aw, y)
	a = m.M
	e = m.StepsLeft
	cO = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cP = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cO))) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cR = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cQ))) = cR
	if cN != 0 {
		goto k
	}
	o = 0
	goto d
h:
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	at = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = at
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cb
	w = 0
	x = at
	y = b + 16
	goto j
m:
	bI = *(*int32)(unsafe.Add(a, uint32(l2)))
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(bJ)+4)))
	if bK&16 == 0 {
		goto h
	}
	ah = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if ah != 0 {
		l = ah
		goto e
	}
	h = 0
	bL = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(bL-16))))
	if bM&8 != 0 {
		j = h
		goto b
	}
	bu = *(*int64)(unsafe.Add(a, uint32(f+16)))
	if bu&-4294967296 == -515396075520 {
		j = h
		goto b
	}
	ai = base.I32_wrap_i64(bu)
	if ai == 0 {
		j = h
		goto b
	}
	bv = *(*int64)(unsafe.Add(a, uint32(ai+40)))
	if base.B2i32(bv&8 == 0) == 0 {
		goto w
	}
	if bv&16 == 0 {
		j = h
		goto b
	}
	bN = *(*int32)(unsafe.Add(a, uint32(f+24)))
	if bN != 0 {
		j = h
		goto b
	}
	bO = *(*int32)(unsafe.Add(a, uint32(f+32)))
	if bO != 0 {
		j = h
		goto b
	}
	bP = *(*int32)(unsafe.Add(a, uint32(f+56)))
	if bP != 0 {
		j = 1
		goto b
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(f - -64)))
	j = base.B2i32(bQ != 0)
b:
	aj = j
x:
	if aj != 0 {
		l = h
		goto e
	}
	bR = *(*int32)(unsafe.Add(a, uint32(f)+12))
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(bR-16))))
	if bS&8 == 0 {
		l = h
		goto e
	}
	ak = *(*int32)(unsafe.Add(a, uint32(f+16)))
	bT = *(*int32)(unsafe.Add(a, uint32(ak)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	bV = *(*int32)(unsafe.Add(a, uint32(bU)))
	if bV != 25489056 {
		l = h
		goto e
	}
	bW = *(*int32)(unsafe.Add(a, uint32(f+48)))
	if bW == 0 {
		l = h
		goto e
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	bY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bX)+8))))
	bZ = *(*int32)(unsafe.Add(a, uint32(f+32)))
	b0 = *(*int32)(unsafe.Add(a, uint32(f)))
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)))
	p = *(*int32)(unsafe.Add(a, uint32(b1)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) != 0 {
		goto y
	}
	al = 25494368
	if uint32(p) < uint32(al) {
		goto z
	}
	am = al
A:
	if uint32(p) < 25494080 {
		goto B
	}
	an = am
C:
	C = base.I32_div_s(p-an, int32(24))
	if base.B2i32(14 < uint32(C))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(C)%32))&1 == 0) != 0 {
		goto D
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(C<<2)+uint32(_consts[5])))
	ao = b2
E:
	b3 = base.I32_div_u_s(bY-bZ, ao)
	l = b3
e:
	if base.B2i32(uint32(l-l4) < uint32(l3))|base.B2i32(uint32(l) < uint32(l4)) != 0 {
		goto h
	}
	b4 = *(*int32)(unsafe.Add(a, uint32(l2)))
	ap = *(*int32)(unsafe.Add(a, uint32(b4)+12))
	D = *(*int32)(unsafe.Add(a, uint32(ap-12)))
	if D == 0 {
		goto h
	}
	if uint32(l3) < uint32(D) {
		goto F
	}
	E = D
G:
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	b6 = *(*int32)(unsafe.Add(a, uint32(b5+40)))
	F = 0
	G = ap
	H = b6 + l4<<3
H:
	e--
	if e < 0 {
		e = base.StepsOut(m, e)
	}
	aa = *(*int64)(unsafe.Add(a, uint32(G)))
	ab = aa & -4294967296
	if base.B2i32(ab != -493921239040)&base.B2i32(ab != -515396075520) != 0 {
		v = F
		goto I
	}
	if ab == -493921239040 {
		goto J
	}
	ad = base.I64_extend_i32_u(base.B2i32(base.I32_wrap_i64(aa) != 0))
l:
	*(*int64)(unsafe.Add(a, uint32(H))) = ad
	aq = 8
	ar = F + 1
	if E != ar {
		F = ar
		G = G + aq
		H = H + aq
		goto H
	}
	v = E
I:
	if l3 == v {
		Z = 1
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = -523986010112
	as = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = as
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b9
	if uint32(l3) <= uint32(v) {
		goto K
	}
	w = v
	x = as
	y = b + 16
	goto j
w:
	aj = 1
	goto x
D:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
y:
	ao = 1
	goto E
z:
	am = 25494080
	goto A
B:
	an = 25493792
	goto C
F:
	E = l3
	goto G
J:
	u = base.I32_wrap_i64(aa)
	I = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if I == 0 {
		ad = 0
		goto l
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if uint32(I) < 3 {
		goto L
	}
	J = b7
M:
	bw = int64(*(*uint32)(unsafe.Add(a, uint32(J))))
	if I != 1 {
		goto N
	}
	ac = bw
O:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	if b8&8 != 0 {
		goto P
	}
	bx = ac
Q:
	ad = bx
	goto l
L:
	J = u + 8
	goto M
N:
	ds = int64(*(*uint32)(unsafe.Add(a, uint32(J)+4)))
	ac = ds<<32 | bw
	goto O
P:
	bx = 0 - ac
	goto Q
K:
	o = 1
	goto d
s:
	dm = *(*int32)(unsafe.Add(a, uint32(b)+44))
	dn = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(dm))) = dn
	do = *(*int32)(unsafe.Add(a, uint32(b)+24))
	dp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(do))) = dp
	o = 0
	goto d
o:
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = N
	goto t
p:
	if uint32(d) <= 9999 {
		goto R
	}
	P = base.I32_div_u_s(d, int32(10000))
	if uint32(d) <= 99999 {
		goto S
	}
	Q = 1
	co = int32(*(*uint16)(unsafe.Add(a, uint32(P<<(uint(Q)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(co)
	aE = d - P*10000
	aF = 65535
	aG = 100
	aH = base.I32_div_u_s(aE&aF, aG)
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(aH<<(uint(Q)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cp)
	cq = int32(*(*uint16)(unsafe.Add(a, uint32((aE-aH*aG)&aF<<(uint(Q)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cq)
	i = b + 76
	goto a
R:
	if uint32(d) <= 99 {
		goto T
	}
	ay = d & 65535
	O = base.I32_div_u_s(ay, int32(100))
	if uint32(d) <= 999 {
		goto U
	}
	az = 1
	cj = int32(*(*uint16)(unsafe.Add(a, uint32(O<<(uint(az)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cj)
	ck = int32(*(*uint16)(unsafe.Add(a, uint32((d-O*100)&65535<<(uint(az)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(ck)
	i = b + 74
	goto a
T:
	if !(uint32(d) <= 9) {
		cf = int32(*(*uint16)(unsafe.Add(a, uint32(d<<1)+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cf)
		i = b + 72
		goto a
	}
	ce = d | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ce)
	i = b + 71
	goto a
U:
	cg = O | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cg)
	ch = base.I32_rem_u_s(ay, int32(100))
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(ch<<1)+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(ci)
	i = b + 73
	goto a
S:
	cl = P | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cl)
	aA = base.I32_rem_u_s(d, int32(10000))
	aB = 100
	aC = base.I32_div_u_s(aA, aB)
	aD = 1
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(aC<<(uint(aD)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cm)
	cn = int32(*(*uint16)(unsafe.Add(a, uint32((aA-aC*aB)&65535<<(uint(aD)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cn)
	i = b + 75
	goto a
q:
	R = base.I32_div_u_s(d, int32(1000000))
	if !(uint32(d) <= 9999999) {
		z = 1
		cv = int32(*(*uint16)(unsafe.Add(a, uint32(R<<(uint(z)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c))) = uint16(cv)
		aP = d - R*1000000
		aQ = 10000
		aR = base.I32_div_u_s(aP, aQ)
		cw = int32(*(*uint16)(unsafe.Add(a, uint32(aR<<(uint(z)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+2)) = uint16(cw)
		aS = aP - aR*aQ
		aT = 65535
		aU = 100
		aV = base.I32_div_u_s(aS&aT, aU)
		cx = int32(*(*uint16)(unsafe.Add(a, uint32(aV<<(uint(z)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cx)
		cy = int32(*(*uint16)(unsafe.Add(a, uint32((aS-aV*aU)&aT<<(uint(z)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(c)+6)) = uint16(cy)
		i = b + 78
		goto a
	}
	cr = R + 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cr)
	aI = base.I32_rem_u_s(d, int32(1000000))
	aJ = 10000
	aK = base.I32_div_u_s(aI, aJ)
	S = 1
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(aK<<(uint(S)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cs)
	aL = aI - aK*aJ
	aM = 65535
	aN = 100
	aO = base.I32_div_u_s(aL&aM, aN)
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(aO<<(uint(S)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(ct)
	cu = int32(*(*uint16)(unsafe.Add(a, uint32((aL-aO*aN)&aM<<(uint(S)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cu)
	i = b + 77
	goto a
r:
	cz = T | 48
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(cz)
	aW = base.I32_rem_u_s(d, int32(100000000))
	aX = 1000000
	aY = base.I32_div_u_s(aW, aX)
	A = 1
	cA = int32(*(*uint16)(unsafe.Add(a, uint32(aY<<(uint(A)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+1)) = uint16(cA)
	aZ = aW - aY*aX
	a0 = 10000
	a1 = base.I32_div_u_s(aZ, a0)
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(a1<<(uint(A)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+3)) = uint16(cB)
	a2 = aZ - a1*a0
	a3 = 65535
	a4 = 100
	a5 = base.I32_div_u_s(a2&a3, a4)
	cC = int32(*(*uint16)(unsafe.Add(a, uint32(a5<<(uint(A)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+5)) = uint16(cC)
	cD = int32(*(*uint16)(unsafe.Add(a, uint32((a2-a5*a4)&a3<<(uint(A)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(c)+7)) = uint16(cD)
	i = b + 79
	goto a
k:
	ae = *(*int64)(unsafe.Add(a, uint32(b)+16))
	by = ae & -4294967296
	if by != -515396075520 {
		goto V
	}
	t = base.I64_extend_i32_u(base.B2i32(base.I32_wrap_i64(ae) != 0))
g:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	bj = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if bj != 0 {
		goto W
	}
	n = 0
	c1 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c1-16))))
	if c2&8 != 0 {
		k = n
		goto c
	}
	bD = *(*int64)(unsafe.Add(a, uint32(g+16)))
	if bD&-4294967296 == -515396075520 {
		k = n
		goto c
	}
	bk = base.I32_wrap_i64(bD)
	if bk == 0 {
		k = n
		goto c
	}
	bE = *(*int64)(unsafe.Add(a, uint32(bk+40)))
	if base.B2i32(bE&8 == 0) == 0 {
		goto X
	}
	if bE&16 == 0 {
		k = n
		goto c
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(g+24)))
	if c3 != 0 {
		k = n
		goto c
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(g+32)))
	if c4 != 0 {
		k = n
		goto c
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(g+56)))
	if c5 != 0 {
		k = 1
		goto c
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(g - -64)))
	k = base.B2i32(c6 != 0)
c:
	bl = k
Y:
	if bl != 0 {
		goto f
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(c7-16))))
	if c8&8 == 0 {
		goto f
	}
	bm = *(*int32)(unsafe.Add(a, uint32(g+16)))
	c9 = *(*int32)(unsafe.Add(a, uint32(bm)))
	da = *(*int32)(unsafe.Add(a, uint32(c9)))
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if db != 25489056 {
		goto f
	}
	dc = *(*int32)(unsafe.Add(a, uint32(g+48)))
	if dc == 0 {
		goto f
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bm+16)))
	de = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dd)+8))))
	df = *(*int32)(unsafe.Add(a, uint32(g+32)))
	dg = *(*int32)(unsafe.Add(a, uint32(g)))
	dh = *(*int32)(unsafe.Add(a, uint32(dg)))
	s = *(*int32)(unsafe.Add(a, uint32(dh)))
	if base.B2i32(uint32(s) < 25493792)|base.B2i32(25494656 <= uint32(s)) != 0 {
		goto Z
	}
	bn = 25494368
	if uint32(s) < uint32(bn) {
		goto aa
	}
	bo = bn
ab:
	if uint32(s) < 25494080 {
		goto ac
	}
	bp = bo
ad:
	Y = base.I32_div_s(s-bp, int32(24))
	if base.B2i32(14 < uint32(Y))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(Y)%32))&1 == 0) != 0 {
		goto ae
	}
	di = *(*int32)(unsafe.Add(a, uint32(Y<<2)+uint32(_consts[5])))
	bq = di
af:
	dj = base.I32_div_u_s(de-df, bq)
	br = dj
ag:
	if uint32(br) <= uint32(l4+d) {
		goto f
	}
	dk = *(*int32)(unsafe.Add(a, uint32(l1)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk+40)))
	*(*int64)(unsafe.Add(a, uint32(dl+L))) = t
f:
	bs = 1
	bt = d + bs
	if l3 != bt {
		d = bt
		L = L + 8
		N = N + 2
		goto n
	}
	o = bs
	goto d
ah:
	m.StepsLeft = e - 1
	cS = m.T0[bi].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, l2, ax, aw, y)
	a = m.M
	e = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(b)+44))
	cU = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	cV = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cW = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	if cS != 0 {
		goto k
	}
	o = 0
	goto d
u:
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	if bi != 0 {
		goto ah
	}
	goto v
ai:
	m.StepsLeft = e - 1
	r = Fn5385(m, l0, y)
	a = m.M
	e = m.StepsLeft
	if r == 0 {
		goto aj
	}
	W = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if W == 0 {
		t = 0
		goto g
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(W) < 3 {
		goto ak
	}
	X = cZ
al:
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(X))))
	if W != 1 {
		goto am
	}
	ag = bB
an:
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if c0&8 != 0 {
		goto ao
	}
	bC = ag
ap:
	t = bC
	goto g
V:
	if by != -493921239040 {
		goto ai
	}
	B = base.I32_wrap_i64(ae)
	U = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if U == 0 {
		t = 0
		goto g
	}
	cX = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if uint32(U) < 3 {
		goto aq
	}
	V = cX
ar:
	bz = int64(*(*uint32)(unsafe.Add(a, uint32(V))))
	if U != 1 {
		goto as
	}
	af = bz
at:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if cY&8 != 0 {
		goto au
	}
	bA = af
av:
	t = bA
	goto g
aq:
	V = B + 8
	goto ar
as:
	du = int64(*(*uint32)(unsafe.Add(a, uint32(V)+4)))
	af = du<<32 | bz
	goto at
au:
	bA = 0 - af
	goto av
aj:
	o = 0
	goto d
ak:
	X = r + 8
	goto al
am:
	dv = int64(*(*uint32)(unsafe.Add(a, uint32(X)+4)))
	ag = dv<<32 | bB
	goto an
ao:
	bC = 0 - ag
	goto ap
W:
	br = bj
	goto ag
X:
	bl = 1
	goto Y
ae:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	bq = 1
	goto af
aa:
	bo = 25494080
	goto ab
ac:
	bp = 25493792
	goto ad
}
func Fn6512(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bL, c, bM, e, bN, as, d, D, at, t, bO, bP, bQ, bR, E, bS int32
	var F, bT, bU, g, bV, u, au, av, bW, bX, h, bY, bZ, aw, b0, ax int32
	var b1, b2, b3, i, b4, ay, az, G, b5, aA, b6, b7, b8, b9, aB, ca int32
	var aC, aD, cb, o, aE, H, I, J, K, aF, v, aG, L, aH, N, aI int32
	var aJ, aK, w, cc, cd, aL, aM, aN, aO, aP, O, P, aQ, Q, x, ce int32
	var cf, aR, aS, aT, y, aU, aV, p, f, z, cg, aW, ch, ci, cj, ck int32
	var cl, aX, cm, aY, aZ, a0, cn, co, a1, cp, a2, a3, R, S, cq, j int32
	var cr, a4, T, a5, a6, a7, U, cs, ct, a8, cu, cv, a9, cw, cx, cy int32
	var cz, ba, V, cA, cB, cC, bb, cD, bc, cE, n, W, cF, bd, be, q int32
	var bf, cG, cH, cI, bg, bh, bi, r, bj, cJ, cK, cL, cM, cN, A, cO int32
	var cP, cQ, cR, k, X, cS, bk, cT, cU, bl, Y, cV, Z, cW, s, bm int32
	var bn, bo, aa, bp, ab, bq, B, ac, ad, ae, af, cX, br, bs, ag, bt int32
	var ah, bu, bv, ai, aj, ak, bw, cY, al, bx, am, by, an, ao, ap, bz int32
	var bA, l, aq, cZ, bB, c0, bC, ar, c1, c2, bD, bE, c3, c4, bF, c5 int32
	var bG, bH, c6, c7, bI, c8, c9, bJ, da, db, dc, dd, de, df int32
	var bK, dg, C, dh, di, dj int64
	_, _ = cA, cP
	bL = m.G0
	c = bL - 48
	m.G0 = c
	bM = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	e = *(*int32)(unsafe.Add(a, uint32(bM)+656))
	if e != 0 {
		goto s
	}
t:
	m.G0 = c + 48
	m.StepsLeft = b
	return
s:
	bK = 0
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bK
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bK
	bN = m.G0
	as = 32
	d = bN - as
	m.G0 = d
	D = c + as
	at = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(D))) = at
	t = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = t
	if at != 0 {
		goto u
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 4
	bP = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	bQ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = 25412632
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = bQ
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = bP
	bR = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bR
	if t == 0 {
		goto g
	}
	E = t
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(E)+4)))
	switch bS - 9 {
	case 0, 3:
		goto l
	default:
	case 4:
		goto w
	}
	bV = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if bV != 0 {
		goto l
	}
x:
	u = *(*int32)(unsafe.Add(a, uint32(d)+12))
	au = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	switch au - 9 {
	case 0, 3:
		goto y
	default:
	case 4:
		goto z
	}
	bY = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if bY == 0 {
		ax = au
		goto A
	}
y:
	bZ = *(*int32)(unsafe.Add(a, uint32(d)+24))
	aw = bZ
B:
	dg = *(*int64)(unsafe.Add(a, uint32(aw+16)))
	*(*uint32)(unsafe.Add(a, uint32(d)+24)) = uint32(dg)
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	ax = b0
A:
	if ax&254 != 12 {
		goto C
	}
D:
	b1 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	b2 = *(*int32)(unsafe.Add(a, uint32(b1)))
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	i = *(*int32)(unsafe.Add(a, uint32(b3)))
	if base.B2i32(i == 25511560)|base.B2i32(i == 25511672)|(base.B2i32(i == 25511648)|base.B2i32(i == 25511608))|(base.B2i32(i == 25511536)|base.B2i32(i == 25511512)|(base.B2i32(i == 25511488)|base.B2i32(i == 25511584)))|base.B2i32(i == 25511464) != 0 {
		goto E
	}
C:
	b4 = *(*int32)(unsafe.Add(a, uint32(u)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b4
E:
	m.StepsLeft = b - 1
	Fn6496(m, d)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if ay != 0 {
		E = ay
		goto v
	}
g:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	aA = 0
F:
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	b7 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(b6))) = b7
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b9 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(b8))) = b9
	aB = aA
G:
	m.G0 = d + 32
	if aB != 0 {
		goto H
	}
	cR = m.G0
	k = cR - 1056
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = 8534017
	X = k + 32
	m.StepsLeft = b - 1
	Fn3720(m, X, 8452071, k+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(k))) = X
	cS = *(*int32)(unsafe.Add(a, _consts[25]))
	m.StepsLeft = b - 1
	Fn973(m, cS, 8631474, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = X
	base.Wasm_trap_unreachable()
	for {
	}
u:
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = 0
	aB = 1
	goto G
h:
	m.StepsLeft = b - 1
	b5 = Fn1423(m, G, c+40)
	a = m.M
	b = m.StepsLeft
	if b5 != 0 {
		aA = 1
		goto F
	}
	goto g
I:
	az = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if az == 0 {
		goto g
	}
	G = az
	goto h
l:
	goto I
w:
	F = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bT = *(*int32)(unsafe.Add(a, uint32(F)))
	bU = *(*int32)(unsafe.Add(a, uint32(bT)))
	g = *(*int32)(unsafe.Add(a, uint32(bU)))
	if base.B2i32(g == 25511560)|base.B2i32(g == 25511672)|(base.B2i32(g == 25511648)|base.B2i32(g == 25511608))|(base.B2i32(g == 25511536)|base.B2i32(g == 25511512)|(base.B2i32(g == 25511488)|base.B2i32(g == 25511584))) != 0 {
		G = F
		goto h
	}
	if g != 25511464 {
		goto x
	}
	G = F
	goto h
z:
	av = *(*int32)(unsafe.Add(a, uint32(d)+24))
	bW = *(*int32)(unsafe.Add(a, uint32(av)))
	bX = *(*int32)(unsafe.Add(a, uint32(bW)))
	h = *(*int32)(unsafe.Add(a, uint32(bX)))
	if base.B2i32(h == 25511560)|base.B2i32(h == 25511672)|(base.B2i32(h == 25511648)|base.B2i32(h == 25511608))|(base.B2i32(h == 25511536)|base.B2i32(h == 25511512)|(base.B2i32(h == 25511488)|base.B2i32(h == 25511584)))|base.B2i32(h == 25511464) != 0 {
		aw = av
		goto B
	}
	goto D
a:
	de = *(*int32)(unsafe.Add(a, uint32(c)+20))
	df = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	goto t
m:
	if Y == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = Y
	m.StepsLeft = b - 1
	Fn6504(m, e+120, c)
	a = m.M
	b = m.StepsLeft
	cV = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cV
	Z = e + 8
	cW = *(*int32)(unsafe.Add(a, uint32(Z)+52))
	if cW == 0 {
		goto J
	}
	s = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+40)))
	bn = 32 - bm
	if s != 0 {
		goto K
	}
	bo = 0
L:
	aa = s + bo<<2
	bp = -2
	ab = *(*int32)(unsafe.Add(a, uint32(c+16)))
	bq = ab * -480352335
	if uint32(bq) <= 1 {
		goto M
	}
	B = bq & bp
N:
	ac = int32(uint32(B) >> (uint(bm) % 32))
	ad = aa + ac<<3
	ae = s + ac<<2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 0 {
		an = ad
		ao = ae
		goto n
	}
	if B == af&-2 {
		goto O
	}
P:
	br = -1
	bs = int32(int64(br<<(uint(bn)%32)) ^ int64(br))
	ag = bs & (ac + 1)
	bt = aa + ag<<3
	ah = s + ag<<2
	bu = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bu == 0 {
		an = bt
		ao = ah
		goto n
	}
	bv = ag
	ai = 2
	aj = bt
	ak = bu
	bw = ah
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if B == ak&-2 {
		goto R
	}
S:
	al = (bv + ai) & bs
	bx = aa + al<<3
	am = s + al<<2
	by = *(*int32)(unsafe.Add(a, uint32(am)))
	if by != 0 {
		bv = al
		ai = ai + 1
		aj = bx
		ak = by
		bw = am
		goto Q
	}
	an = bx
	ao = am
n:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(c))) = an
i:
	bI = *(*int32)(unsafe.Add(a, uint32(c)))
	if bI == 0 {
		goto a
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)))
	if uint32(c9) <= 1 {
		goto a
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	if bJ == 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c))) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bJ
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = da
	db = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	m.StepsLeft = b - 1
	Fn6509(m, l0, c+8, db)
	a = m.M
	b = m.StepsLeft
	dc = *(*int32)(unsafe.Add(a, uint32(c)))
	dd = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(dc))) = dd
	goto a
c:
	bk = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+4)))
	switch cT - 9 {
	case 0, 3:
		goto T
	default:
	case 4:
		goto a
	}
	cU = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if cU == 0 {
		goto a
	}
T:
	bl = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bl
	Y = bl
	goto m
H:
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	aC = 0
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aC
	aD = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if cb == aC {
		goto c
	}
	o = *(*int32)(unsafe.Add(a, uint32(e)+104))
	aE = -2
	H = *(*int32)(unsafe.Add(a, uint32(c)+36))
	C = *(*int64)(unsafe.Add(a, uint32(c)+40))
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	J = -1640531527
	K = 5
	aF = (H ^ base.I32_rotl((base.I32_rotl((base.I32_wrap_i64(C)^base.I32_rotl(I*J, K))*J, K)^base.I32_wrap_i64(int64(uint64(C)>>32)))*J, K)) * -480352335
	if uint32(aF) <= 1 {
		goto U
	}
	v = aF & aE
V:
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	L = int32(uint32(v) >> (uint(aG) % 32))
	aH = o + L<<2
	N = *(*int32)(unsafe.Add(a, uint32(aH)))
	if N == 0 {
		goto c
	}
	aI = 32 - aG
	if o != 0 {
		goto W
	}
	aJ = 0
X:
	aK = o + aJ<<2
	if N&-2 != v {
		goto j
	}
	w = aK + L*24
	cc = *(*int32)(unsafe.Add(a, uint32(w)))
	if cc != I {
		goto j
	}
	dh = *(*int64)(unsafe.Add(a, uint32(w)+8))
	if dh != C {
		goto j
	}
	cd = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if cd == H {
		y = w
		aU = N
		aV = aH
		goto o
	}
j:
	aL = -1
	aM = int32(int64(aL<<(uint(aI)%32)) ^ int64(aL))
	aN = aM & (L + 1)
	aO = o + aN<<2
	aP = *(*int32)(unsafe.Add(a, uint32(aO)))
	if aP == 0 {
		goto c
	}
	O = 2
	P = aP
	aQ = aO
	Q = aN
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if P&-2 != v {
		goto k
	}
	x = aK + Q*24
	ce = *(*int32)(unsafe.Add(a, uint32(x)))
	if ce != I {
		goto k
	}
	di = *(*int64)(unsafe.Add(a, uint32(x)+8))
	if di != C {
		goto k
	}
	cf = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if cf == H {
		y = x
		aU = P
		aV = aQ
		goto o
	}
k:
	aR = (O + Q) & aM
	aS = o + aR<<2
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT != 0 {
		O = O + 1
		P = aT
		aQ = aS
		Q = aR
		goto Y
	}
	goto c
U:
	v = aE
	goto V
W:
	aJ = int32(1) << (uint(aI) % 32)
	goto X
o:
	if uint32(aU) < 2 {
		goto c
	}
	p = e + 88
	f = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if f == 0 {
		goto b
	}
	z = f & -1048576
	cg = *(*int32)(unsafe.Add(a, uint32(z)))
	if cg != 0 {
		goto b
	}
	aW = *(*int32)(unsafe.Add(a, uint32(z)+32))
	ch = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aW)+8))))
	if ch != 0 {
		goto Z
	}
	aX = z - -64
	cm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX+int32(uint32(f)>>6)&16380-256)))))
	aY = int32(uint32(f) >> 3)
	if int32(uint32(cm)>>(uint(aY)%32))&1 != 0 {
		goto b
	}
	aZ = 1
	a0 = aY&131071 + aZ
	cn = 0
	co = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aX+int32(uint32(a0)>>3)&32764-256)))))
	if int32(uint32(co)>>(uint(a0)%32))&aZ == cn {
		goto b
	}
	a1 = 7
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	a2 = *(*int32)(unsafe.Add(a, uint32(cp<<2)+uint32(_consts[7])))
	if uint32(a1) <= uint32(a2) {
		goto aa
	}
	a3 = a2
ab:
	R = f | a3
	S = 0
	cq = m.G0
	j = cq - 16
	m.G0 = j
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(S)
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(S)
	cr = m.G1
	a4 = *(*int32)(unsafe.Add(a, uint32(cr+172)))
	if a4 != 0 {
		goto ac
	}
	a7 = S
ad:
	U = R & -1048576
	cs = *(*int32)(unsafe.Add(a, uint32(U)))
	if cs == 0 {
		goto ae
	}
	ct = *(*int32)(unsafe.Add(a, uint32(R&-8-8)))
	a8 = ct & -4
af:
	cu = *(*int32)(unsafe.Add(a, uint32(a8)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)+12))
	if cv != 1 {
		goto ag
	}
	ba = a7
ah:
	if ba == 0 {
		goto p
	}
	V = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if V == 0 {
		goto p
	}
	cA = 8
	cB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)+8))))
	cC = cB - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(V)+8)), uint32(cC))
p:
	m.G0 = j + 16
b:
	cD = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bc = 16
	dj = *(*int64)(unsafe.Add(a, uint32(cD+bc)))
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(dj)
	*(*int64)(unsafe.Add(a, uint32(c))) = base.I64_extend_i32_u(y) | base.I64_extend_i32_u(aV)<<32
	cE = m.G0
	n = cE - bc
	m.G0 = n
	W = *(*int32)(unsafe.Add(a, uint32(c)+4))
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if cF&1 != 0 {
		goto ai
	}
	bg = 0
	*(*int32)(unsafe.Add(a, uint32(W))) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(c)))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	if bi == bg {
		goto d
	}
	r = *(*int32)(unsafe.Add(a, uint32(bi&-1048576)))
	if r == 0 {
		goto d
	}
	bj = bh + 16
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bj
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if cJ != 1 {
		goto d
	}
	cK = *(*int32)(unsafe.Add(a, uint32(r)+156))
	if bj == cK {
		goto aj
	}
	m.StepsLeft = b - 1
	Fn1413(m, r+128, n+12)
	a = m.M
	b = m.StepsLeft
d:
	cL = *(*int32)(unsafe.Add(a, uint32(p)+20))
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cL - 1
	m.G0 = n + 16
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(e)+96)))
	cN = *(*int32)(unsafe.Add(a, uint32(e)+104))
	if cN != 0 {
		goto ak
	}
	A = 0
al:
	if uint32(A) < 5 {
		goto q
	}
	cO = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if uint32(int32(uint32(A)>>2)) < uint32(cO) {
		goto q
	}
	m.StepsLeft = b - 1
	cP = Fn6506(m, p, int32(uint32(A)>>1))
	a = m.M
	b = m.StepsLeft
q:
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	Y = cQ
	goto m
Z:
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(ci)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto b
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, cj, f, cl)
	a = m.M
	b = m.StepsLeft
	goto b
aa:
	a3 = a1
	goto ab
ac:
	T = *(*int32)(unsafe.Add(a, uint32(a4)+76))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = T
	if T != 0 {
		goto am
	}
an:
	a6 = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+12)) = uint8(a6)
	a7 = a6
	goto ad
am:
	a5 = 0
	m.StepsLeft = b - 1
	Fn1154(m, T, 8495374, a5, j+8, 31, a5)
	a = m.M
	b = m.StepsLeft
	goto an
ao:
	bb = 0
	m.StepsLeft = b - 1
	Fn10874(m, bb, bb)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	a8 = U + 32
	goto af
ag:
	a9 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cw = *(*int32)(unsafe.Add(a, uint32(a9)+3444))
	if cw == 0 {
		goto ao
	}
	cx = *(*int32)(unsafe.Add(a, uint32(a9)+3440))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)))
	m.StepsLeft = b - 1
	Fn3524(m, cy, R)
	a = m.M
	b = m.StepsLeft
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(j)+12)))
	ba = cz
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(W))) = 1
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if be == 0 {
		goto f
	}
	q = *(*int32)(unsafe.Add(a, uint32(be&-1048576)))
	if q == 0 {
		goto f
	}
	bf = bd + 16
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = bf
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if cG != 1 {
		goto f
	}
	cH = *(*int32)(unsafe.Add(a, uint32(q)+156))
	if bf == cH {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1413(m, q+128, n+8)
	a = m.M
	b = m.StepsLeft
f:
	cI = *(*int32)(unsafe.Add(a, uint32(p)+24))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = cI + 1
	goto d
ap:
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = 0
	goto f
aj:
	*(*int32)(unsafe.Add(a, uint32(r)+156)) = 0
	goto d
ak:
	A = int32(1) << (uint(32-cM) % 32)
	goto al
J:
	*(*int64)(unsafe.Add(a, uint32(c))) = 0
	goto i
K:
	bo = int32(1) << (uint(bn) % 32)
	goto L
M:
	B = bp
	goto N
r:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bA
	*(*int32)(unsafe.Add(a, uint32(c))) = ap
	if uint32(bz) < 2 {
		goto e
	}
	l = *(*int32)(unsafe.Add(a, uint32(ap)+4))
	aq = l & -1048576
	cZ = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cZ != 0 {
		goto e
	}
	bB = aq - -64
	c0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB+int32(uint32(l)>>6)&16380-256)))))
	bC = int32(uint32(l) >> 3)
	if int32(uint32(c0)>>(uint(bC)%32))&1 != 0 {
		goto e
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+32))
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ar)+8))))
	if c1 != 0 {
		goto aq
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(ar)+12))
	if c5 == 1 {
		goto e
	}
	bG = 1
	bH = bC&131071 + bG
	c6 = 0
	c7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB+int32(uint32(bH)>>3)&32764-256)))))
	if int32(uint32(c7)>>(uint(bH)%32))&bG == c6 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3593(m, l)
	a = m.M
	b = m.StepsLeft
e:
	goto i
O:
	cX = *(*int32)(unsafe.Add(a, uint32(ad)))
	if cX == ab {
		ap = ad
		bz = af
		bA = ae
		goto r
	}
	goto P
R:
	cY = *(*int32)(unsafe.Add(a, uint32(aj)))
	if cY == ab {
		ap = aj
		bz = ak
		bA = bw
		goto r
	}
	goto S
aq:
	c2 = *(*int32)(unsafe.Add(a, uint32(ar)+4))
	bD = 7
	bE = l & bD
	if bE == bD {
		goto ar
	}
	bF = bE
as:
	m.StepsLeft = b - 1
	Fn3508(m, c2, l&-8, bF)
	a = m.M
	b = m.StepsLeft
	goto i
ar:
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	c4 = *(*int32)(unsafe.Add(a, uint32(c3<<2)+uint32(_consts[7])))
	bF = c4
	goto as
}
func Fn6859(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bl, d, ah, bm, ai, aj, bn, ak, u, e, n, v, al, bo, bp, C int32
	var bq, am, l, an, br, bs, D, ao, bt, ap, o, bu, bv, aq, bw, bx int32
	var by, bz, k, ar, w, bA, bB, as, bC, bD, bE, bF, bG, bH, bI, bJ int32
	var bK, p, at, au, av, E, bL, aw, bM, q, bN, bO, bP, x, bQ, h int32
	var c, bR, ax, bS, ay, g, bT, bU, az, aA, bV, r, aB, aC, aD, F int32
	var aE, bW, bX, aF, aG, bY, G, aH, y, aI, aJ, H, I, aK, aL, bZ int32
	var aM, aN, aO, aP, aQ, J, aR, K, L, aS, aT, aU, aV, b0, aW, aX int32
	var aY, N, aZ, s, t, O, a0, b1, b2, P, a1, b3, b4, b5, Q, R int32
	var a2, b6, S, b7, T, a3, U, b8, V, a4, a5, b9, ca, cb, cc, cd int32
	var ce, cf, cg, W, ch, f, ci, cj, ck, cl, cm, cn, co, cp, a6, a7 int32
	var a8, a9, ba, bb, bc, i, j, z, X, cq, bd, cr, cs, Y, Z, ct int32
	var cu, cv, aa, cw, ab, be, cx, cy, cz, cA, bf, cB, cC, cD, A, ac int32
	var cE, ad, bg, cF, ae, B int32
	var bh, af, cG, ag, bi, bj, cH, bk int64
	bl = m.G0
	d = bl - 32
	m.G0 = d
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	bm = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = *(*int32)(unsafe.Add(a, uint32(bm)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	if aj != 0 {
		goto B
	}
C:
	ak = 1
	u = int32(uint32(l2) >> (uint(ak) % 32))
	bh = base.I64_extend_i32_u(u)
	e = l1
	n = ai
	v = ah
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l2&ak != 0 {
		goto D
	}
	if base.B2i32(uint32(n) < 25493792)|base.B2i32(25494656 <= uint32(n)) != 0 {
		x = v
		goto i
	}
	if l2&6 != 0 {
		goto e
	}
	C = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	if C == 0 {
		goto e
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	am = *(*int32)(unsafe.Add(a, uint32(l2)))
	if am&64 != 0 {
		goto E
	}
	l = bq
F:
	an = am & 1024
	if an != 0 {
		goto G
	}
	bs = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	D = bs
H:
	if uint32((D-48)&65535) < 10 {
		goto n
	}
	ao = D & 65535
	switch ao - 73 {
	case 0, 5:
		goto n
	case 1, 2, 3, 4:
		goto e
	default:
	}
	if ao != 45 {
		goto e
	}
n:
	if an != 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l + C<<1
	m.StepsLeft = b - 1
	Fn6193(m, d, d+16)
	a = m.M
	b = m.StepsLeft
J:
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if bt == 0 {
		goto e
	}
	cG = *(*int64)(unsafe.Add(a, uint32(d)))
	ag = cG
K:
	ap = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if ap != 0 {
		q = ap
		goto f
	}
	o = 0
	bu = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu-16))))
	if bv&8 != 0 {
		k = o
		goto b
	}
	bi = *(*int64)(unsafe.Add(a, uint32(e+16)))
	if bi&-4294967296 == -515396075520 {
		k = o
		goto b
	}
	aq = base.I32_wrap_i64(bi)
	if aq == 0 {
		k = o
		goto b
	}
	bj = *(*int64)(unsafe.Add(a, uint32(aq+40)))
	if base.B2i32(bj&8 == 0) == 0 {
		goto L
	}
	if bj&16 == 0 {
		k = o
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(e+24)))
	if bw != 0 {
		k = o
		goto b
	}
	bx = *(*int32)(unsafe.Add(a, uint32(e+32)))
	if bx != 0 {
		k = o
		goto b
	}
	by = *(*int32)(unsafe.Add(a, uint32(e+56)))
	if by != 0 {
		k = 1
		goto b
	}
	bz = *(*int32)(unsafe.Add(a, uint32(e - -64)))
	k = base.B2i32(bz != 0)
b:
	ar = k
M:
	if ar != 0 {
		goto o
	}
	w = 0
	bA = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(bA-16))))
	if bB&8 == w {
		q = w
		goto f
	}
	as = *(*int32)(unsafe.Add(a, uint32(e+16)))
	bC = *(*int32)(unsafe.Add(a, uint32(as)))
	bD = *(*int32)(unsafe.Add(a, uint32(bC)))
	bE = *(*int32)(unsafe.Add(a, uint32(bD)))
	if bE != 25489056 {
		q = w
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(e+48)))
	if bF == 0 {
		q = w
		goto f
	}
	bG = *(*int32)(unsafe.Add(a, uint32(as+16)))
	bH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bG)+8))))
	bI = *(*int32)(unsafe.Add(a, uint32(e+32)))
	bJ = *(*int32)(unsafe.Add(a, uint32(e)))
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)))
	p = *(*int32)(unsafe.Add(a, uint32(bK)))
	if base.B2i32(uint32(p) < 25493792)|base.B2i32(25494656 <= uint32(p)) != 0 {
		goto N
	}
	at = 25494368
	if uint32(p) < uint32(at) {
		goto O
	}
	au = at
P:
	if uint32(p) < 25494080 {
		goto Q
	}
	av = au
R:
	E = base.I32_div_s(p-av, int32(24))
	if base.B2i32(14 < uint32(E))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(E)%32))&1 == 0) != 0 {
		goto S
	}
	bL = *(*int32)(unsafe.Add(a, uint32(E<<2)+uint32(_consts[5])))
	aw = bL
T:
	bM = base.I32_div_u_s(bH-bI, aw)
	q = bM
f:
	if uint64(base.I64_extend_i32_u(q)) <= uint64(ag) {
		goto o
	}
	*(*uint32)(unsafe.Add(a, uint32(l4))) = uint32(ag)
	bN = 4
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(bN)
g:
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+4)))
	if cA != 0 {
		goto p
	}
	bf = 0
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l4)+5)))
	if cB != 0 {
		ae = bf
		goto j
	}
	cC = *(*int32)(unsafe.Add(a, uint32(e)))
	cD = *(*int32)(unsafe.Add(a, uint32(cC)))
	A = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	if A == 0 {
		ae = bf
		goto j
	}
	ac = *(*int32)(unsafe.Add(a, uint32(A)))
	cE = *(*int32)(unsafe.Add(a, uint32(ac)))
	ad = *(*int32)(unsafe.Add(a, uint32(cE)))
	bg = *(*int32)(unsafe.Add(a, uint32(ad)+20))
	if bg == 0 {
		e = A
		n = ad
		v = ac
		goto m
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bg)))
	if cF == 0 {
		e = A
		n = ad
		v = ac
		goto m
	}
U:
	B = 0
k:
	m.G0 = d + 32
	m.StepsLeft = b
	return B
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = ae
	B = 1
	goto k
p:
	ae = e
	goto j
B:
	bn = *(*int32)(unsafe.Add(a, uint32(aj)))
	if bn != 0 {
		goto U
	}
	goto C
c:
	ct = *(*int32)(unsafe.Add(a, uint32(e)))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)))
	cv = *(*int32)(unsafe.Add(a, uint32(cu)))
	aa = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	if aa == 0 {
		goto g
	}
	cw = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if cw == 0 {
		goto g
	}
	ab = 0
	be = *(*int32)(unsafe.Add(a, uint32(aa)+20))
	if be == ab {
		B = ab
		goto k
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+uint32(_consts[9])))
	m.StepsLeft = b - 1
	cz = m.T0[be].(func(*base.Module, int32, int32, int32) int32)(m, cy, l2, e)
	a = m.M
	b = m.StepsLeft
	if cz != 0 {
		B = ab
		goto k
	}
	goto g
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = Y
	*(*uint8)(unsafe.Add(a, uint32(l4)+4)) = uint8(Z)
	goto p
q:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if cq&8 != 0 {
		goto V
	}
	cs = *(*int32)(unsafe.Add(a, uint32(z+X<<2)+44))
	Y = cs
	Z = 1
	goto l
a:
	z = i
	X = j
	goto q
r:
	i = bc
	j = 1
	goto a
s:
	i = bb
	j = 2
	goto a
t:
	i = ba
	j = 3
	goto a
u:
	i = a9
	j = 4
	goto a
v:
	i = a8
	j = 5
	goto a
w:
	i = a7
	j = 6
	goto a
W:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
i:
	bQ = *(*int32)(unsafe.Add(a, uint32(x)+4))
	h = bQ & 15
	if h == 0 {
		goto c
	}
	c = *(*int32)(unsafe.Add(a, uint32(x)+16))
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if bR&64 != 0 {
		goto X
	}
Y:
	a5 = 0
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if b9 == l2 {
		i = c
		j = a5
		goto a
	}
	if h == 1 {
		goto d
	}
	ca = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ca == l2 {
		bc = c
		goto r
	}
	if uint32(h) < 3 {
		goto d
	}
	cb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if cb == l2 {
		bb = c
		goto s
	}
	if h == 3 {
		goto d
	}
	cc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cc == l2 {
		ba = c
		goto t
	}
	if uint32(h) < 5 {
		goto d
	}
	cd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if cd == l2 {
		a9 = c
		goto u
	}
	if h == 5 {
		goto d
	}
	ce = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if ce == l2 {
		a8 = c
		goto v
	}
	if uint32(h) < 7 {
		goto d
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if cf == l2 {
		a7 = c
		goto w
	}
	if h == 7 {
		goto d
	}
	cg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if cg == l2 {
		a6 = c
		goto Z
	}
d:
	W = c
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(W))))
	if ch&16 == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(W)+36))
	ci = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if ci == l2 {
		i = f
		j = a5
		goto a
	}
	cj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if cj == l2 {
		bc = f
		goto r
	}
	ck = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if ck == l2 {
		bb = f
		goto s
	}
	cl = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if cl == l2 {
		ba = f
		goto t
	}
	cm = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if cm == l2 {
		a9 = f
		goto u
	}
	cn = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if cn == l2 {
		a8 = f
		goto v
	}
	co = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if co == l2 {
		a7 = f
		goto w
	}
	cp = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if cp != l2 {
		W = f
		goto aa
	}
	a6 = f
Z:
	i = a6
	j = 7
	goto a
e:
	bP = *(*int32)(unsafe.Add(a, uint32(e)))
	x = bP
	goto i
D:
	al = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bo = *(*int32)(unsafe.Add(a, uint32(al-12)))
	if uint32(bo) <= uint32(u) {
		goto ab
	}
	af = *(*int64)(unsafe.Add(a, uint32(al+u<<3)))
	bp = base.B2i32(af&-4294967296 == -506806140928)
	if bp&base.B2i32(base.I32_wrap_i64(af) != 1) != 0 {
		goto W
	}
	if af&-4294967296 != -506806140928 {
		Y = u
		Z = 3
		goto l
	}
ab:
	if base.B2i32(uint32(n) < 25493792)|base.B2i32(25494656 <= uint32(n)) != 0 {
		x = v
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	*(*int64)(unsafe.Add(a, uint32(d))) = bh
	ag = bh
	goto K
E:
	l = l2 + 8
	goto F
G:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	D = br
	goto H
I:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = l + C
	m.StepsLeft = b - 1
	Fn6195(m, d, d+24)
	a = m.M
	b = m.StepsLeft
	goto J
o:
	bO = 512
	*(*uint16)(unsafe.Add(a, uint32(l4)+4)) = uint16(bO)
	goto g
L:
	ar = 1
	goto M
S:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
N:
	aw = 1
	goto T
O:
	au = 25494080
	goto P
Q:
	av = 25493792
	goto R
X:
	ax = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ax == 0 {
		goto ac
	}
	g = ax
ad:
	bT = *(*int32)(unsafe.Add(a, uint32(g)))
	if l2 != bT {
		goto ae
	}
	az = g
af:
	aA = *(*int32)(unsafe.Add(a, uint32(az)+4))
	if aA != 0 {
		Q = aA
		goto x
	}
	goto c
y:
	b6 = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if 2 <= b6 {
		goto ag
	}
ah:
	goto Y
ac:
	m.StepsLeft = b - 1
	bS = Fn5470(m, c, l0)
	a = m.M
	b = m.StepsLeft
	if bS == 0 {
		goto y
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ay == 0 {
		goto y
	}
	g = ay
	goto ad
x:
	R = Q & -8
	if R == 0 {
		goto c
	}
	a2 = Q & 7
	if base.B2i32(c == R)&base.B2i32(uint32(h) <= uint32(a2)) != 0 {
		goto c
	}
	z = R
	X = a2
	goto q
ai:
	bV = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if bV == 0 {
		goto aj
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	aC = 32 - aB
	if r != 0 {
		goto ak
	}
	aD = 0
al:
	F = r + aD<<2
	aE = l2 & 7
	if aE != 0 {
		goto am
	}
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	aF = 192
	if bX&aF == aF {
		goto an
	}
	aG = 20
ao:
	bY = *(*int32)(unsafe.Add(a, uint32(l2+aG)))
	G = bY
z:
	aH = G * -1640531527
	if uint32(aH) <= 1 {
		goto ap
	}
	y = aH & -2
aq:
	aI = int32(uint32(y) >> (uint(aB) % 32))
	aJ = aI << 2
	H = F + aJ
	I = aJ + r
	aK = *(*int32)(unsafe.Add(a, uint32(I)))
	if aK == 0 {
		s = H
		t = I
		goto h
	}
	if y == aK&-2 {
		goto ar
	}
as:
	aM = -1
	aN = int32(int64(aM<<(uint(aC)%32)) ^ int64(aM))
	aO = aN & (aI + 1)
	aP = aO << 2
	aQ = F + aP
	J = aP + r
	aR = *(*int32)(unsafe.Add(a, uint32(J)))
	if aR == 0 {
		s = aQ
		t = J
		goto h
	}
	K = 2
	L = aQ
	aS = aR
	aT = J
	aU = aO
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if y == aS&-2 {
		goto au
	}
av:
	aW = (K + aU) & aN
	aX = aW << 2
	aY = F + aX
	N = aX + r
	aZ = *(*int32)(unsafe.Add(a, uint32(N)))
	if aZ != 0 {
		K = K + 1
		L = aY
		aS = aZ
		aT = N
		aU = aW
		goto at
	}
	s = aY
	t = N
h:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(d))) = s
aw:
	cH = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = cH
	bk = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(g))) = l2
	O = 0
	a0 = base.I32_wrap_i64(bk)
	if a0 == O {
		P = O
		goto A
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bk)>>32)))))
	if uint32(b1) < 2 {
		P = O
		goto A
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(a0)))
	P = b2
A:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = P
	a1 = *(*int32)(unsafe.Add(a, uint32(d)))
	if a1 == 0 {
		goto c
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(d)+4))
	b4 = *(*int32)(unsafe.Add(a, uint32(b3)))
	if uint32(b4) < 2 {
		goto c
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(a1)))
	Q = b5
	goto x
ae:
	bU = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if bU != l2 {
		goto ai
	}
	az = g + 8
	goto af
aj:
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	goto aw
ak:
	aD = int32(1) << (uint(aC) % 32)
	goto al
am:
	if aE != 4 {
		G = l2 * -1640531527
		goto z
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2^4)+8))
	G = bW
	goto z
an:
	aG = 28
	goto ao
ap:
	y = -2
	goto aq
ar:
	aL = *(*int32)(unsafe.Add(a, uint32(H)))
	bZ = *(*int32)(unsafe.Add(a, uint32(aL&-8+aL&7<<2)+4))
	if bZ == l2 {
		s = H
		t = I
		goto h
	}
	goto as
au:
	aV = *(*int32)(unsafe.Add(a, uint32(L)))
	b0 = *(*int32)(unsafe.Add(a, uint32(aV&-8+aV&7<<2)+4))
	if b0 == l2 {
		s = L
		t = aT
		goto h
	}
	goto av
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	S = l0 + 1104
	b7 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if S == b7 {
		goto ax
	}
ay:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	U = l0 + 1128
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if U == b8 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	goto ah
ax:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	T = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = T + 3936
	a3 = *(*int32)(unsafe.Add(a, uint32(T)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = a3
	*(*int32)(unsafe.Add(a, uint32(a3))) = S
	*(*int32)(unsafe.Add(a, uint32(T)+3940)) = S
	goto ay
az:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	V = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = V + 3816
	a4 = *(*int32)(unsafe.Add(a, uint32(V)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = a4
	*(*int32)(unsafe.Add(a, uint32(a4))) = U
	*(*int32)(unsafe.Add(a, uint32(V)+3820)) = U
	goto aA
V:
	bd = 1
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(z+X<<(uint(bd)%32))+36)))
	Y = cr
	Z = bd
	goto l
}
func Fn7180(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var R, h, e, aE, x, ck, n, g, i, aF, cl, cm, cn, co, cp, aG int32
	var cq, aH, aI, cr, cs, ct, aJ, aK, o, S, cu, cv, c, aL, T, cw int32
	var cx, cy, cz, cA, cB, U, aM, V, cC, cD, cE, W, cF, cG, y, cH int32
	var cI, aN, cJ, p, cK, cL, aO, aP, cM, cN, cO, X, aQ, cP, cQ, cR int32
	var cS, cT, cU, cV, cW, cX, cY, Y, aR, Z, cZ, c0, c1, aa, c2, c3 int32
	var z, c4, c5, aS, c6, q, c7, aT, c8, ab, ac, aU, c9, da, db, dc int32
	var dd, de, df, dg, dh, di, ad, aV, ae, dj, dk, dl, af, dm, dn, A int32
	var do, dp, aW, dq, r, dr, aX, ds, ag, ah, B, C, dt, aY, du, aZ int32
	var a0, dv, a1, a2, dw, dx, dy, dz, dA, ai, a3, aj, dB, dC, dD, ak int32
	var dE, dF, D, dG, dH, a4, dI, s, dJ, E, dK, a5, dL, al, dM, a6 int32
	var F, G, dN, t, am, dO, dP, dQ, a7, dR, dS, dT, dU, dV, an, a8 int32
	var ao, dW, dX, dY, ap, dZ, d0, H, d1, d2, a9, d3, l, ba, d4, d5 int32
	var d6, I, bb, bc, bd, be, d7, d8, bf, d9, aq, ea, ar, J, eb, ec int32
	var ed, as, bg, f, d, ee, ef, bh, at, eg, eh, ei, bi, ej, ek, au int32
	var el, bj, bk, bl, bm, em, en, av, eo, bn, bo, bp, bq, ep, eq, aw int32
	var er, br, bs, bt, ax, es, bu, bv, bw, bx, et, eu, K, ev, by, bz int32
	var bA, ew, bB, bC, bD, bE, ex, ey, ay, ez, bF, bG, bH, L, eA, bI int32
	var bJ, bK, eB, bL, bM, bN, bO, eC, eD, u, eE, bP, bQ, bR, eF, bS int32
	var bT, bU, eG, bV, bW, bX, bY, eH, eI, k, eJ, N, O, P, v, az int32
	var eK, eL, bZ, aA, eM, eN, b0, eO, b1, eP, b2, aB, j, b3, eQ, eR int32
	var eS, eT, eU, b4, eV, b5, b6, eW, eX, eY, b7, b8, eZ, b9, ca, e0 int32
	var e1, Q, e2, e3, cb, cc, e4, w, e5, e6, e7, e8, e9, fa, fb, aC int32
	var fc, fd, cd, fe, ce, aD, cf int32
	var cg, ch, ci, cj int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = cm, cn, co, cp, cq, cr, cL, dK, eR, eS, eT, eU, eV, eW, e1
	R = 0
	cg = 0
	h = m.G0
	e = h + -64
	m.G0 = e
	*(*uint8)(unsafe.Add(a, uint32(e)+24)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = cg
	*(*uint8)(unsafe.Add(a, uint32(e)+40)) = uint8(R)
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = cg
	aE = 1
	x = h + -48 | 4
	ck = m.G0
	n = ck - 400
	m.G0 = n
	g = h + -32
	if g == R {
		goto k
	}
	i = *(*int32)(unsafe.Add(a, uint32(g)))
	if i != 0 {
		goto u
	}
v:
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if ct == 0 {
		goto w
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	aK = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = aK
	if aJ == aK {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
k:
	if x != 0 {
		goto x
	}
y:
	o = 0
	S = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if S == o {
		as = o
		goto l
	}
	cu = *(*int32)(unsafe.Add(a, uint32(S)))
	if cu == 0 {
		as = o
		goto l
	}
	cv = *(*int32)(unsafe.Add(a, uint32(S)+296))
	m.StepsLeft = b - 1
	c = Fn6592(m, n+8, l1, cv)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aL == 0 {
		goto m
	}
	T = aL
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if T == 2 {
		goto A
	}
B:
	if T == 1 {
		goto C
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cz == 0 {
		goto D
	}
	cB = *(*int32)(unsafe.Add(a, uint32(c)+44))
	U = *(*int32)(unsafe.Add(a, uint32(cB)+12))
	aM = U & 3
	if 2 <= uint32(aM) {
		goto E
	}
	W = U & -4
	cF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	if cF&1 != 0 {
		goto F
	}
	y = W
G:
	cH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	if cH&1 != 0 {
		goto H
	}
	aN = y
I:
	cJ = *(*int32)(unsafe.Add(a, uint32(aN+32)))
	p = cJ
d:
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(p)+40)))
	if cK&8 == 0 {
		goto m
	}
	m.StepsLeft = b - 1
	cL = Fn6593(m, c)
	a = m.M
	b = m.StepsLeft
	aO = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aO != 0 {
		T = aO
		goto z
	}
m:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aP == 0 {
		J = o
		goto e
	}
	cM = *(*int32)(unsafe.Add(a, uint32(c)+36))
	cN = *(*int32)(unsafe.Add(a, uint32(cM)+16))
	if cN != 0 {
		J = o
		goto e
	}
	if g == 0 {
		goto c
	}
	if aP != 2 {
		goto q
	}
	cO = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if cO != 2 {
		goto q
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aQ = 1
	if uint32(X-aQ) <= uint32(aQ) {
		goto J
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
n:
	j = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if j != 0 {
		goto K
	}
L:
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if eY == 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	b8 = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = b8
	if b7 == b8 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, b7)
	a = m.M
	b = m.StepsLeft
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if eZ == 0 {
		goto f
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = ca
	if b9 == ca {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, b9)
	a = m.M
	b = m.StepsLeft
f:
	if aB == 0 {
		goto M
	}
	e0 = 0
	e1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[44]))))
	*(*int32)(unsafe.Add(a, uint32(h+-32))) = e0
	*(*int32)(unsafe.Add(a, uint32(h+-16))) = 1
	Q = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if Q != 0 {
		goto N
	}
	fd = *(*int32)(unsafe.Add(a, uint32(e)+48))
	if fd == 1 {
		cd = 0
		fe = m.G0
		ce = 16
		aD = fe - ce
		m.G0 = aD
		*(*int32)(unsafe.Add(a, uint32(aD)+12)) = cd
		m.StepsLeft = b - 1
		Fn6549(m, l1, 8515535, 1, cd)
		a = m.M
		b = m.StepsLeft
		m.G0 = aD + ce
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l0))) = Q
P:
	cf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	if cf != 0 {
		goto Q
	}
R:
	m.G0 = e - -64
	m.StepsLeft = b
	return
S:
	if as == 0 {
		aB = aE
		goto n
	}
	bg = *(*int32)(unsafe.Add(a, uint32(e)+36))
	f = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = 0
	d = h + -16
	if uint32(f) <= 999999 {
		goto T
	}
	if uint32(f) <= 99999999 {
		goto U
	}
	ay = base.I32_div_u_s(f, int32(100000000))
	if uint32(f) <= 999999999 {
		goto V
	}
	u = 1
	eE = int32(*(*uint16)(unsafe.Add(a, uint32(ay<<(uint(u)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(eE)
	bP = f - ay*100000000
	bQ = 1000000
	bR = base.I32_div_u_s(bP, bQ)
	eF = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<(uint(u)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(eF)
	bS = bP - bR*bQ
	bT = 10000
	bU = base.I32_div_u_s(bS, bT)
	eG = int32(*(*uint16)(unsafe.Add(a, uint32(bU<<(uint(u)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(eG)
	bV = bS - bU*bT
	bW = 65535
	bX = 100
	bY = base.I32_div_u_s(bV&bW, bX)
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(bY<<(uint(u)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(eH)
	eI = int32(*(*uint16)(unsafe.Add(a, uint32((bV-bY*bX)&bW<<(uint(u)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(eI)
	k = h + -6
a:
	eJ = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(eJ)
	m.StepsLeft = b - 1
	N = Fn1018(m, bg)
	a = m.M
	b = m.StepsLeft
	O = k - d
	m.StepsLeft = b - 1
	P = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	v = Fn1061(m, N+O+P+10)
	a = m.M
	b = m.StepsLeft
	if v != 0 {
		goto W
	}
X:
	b1 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = v
	if b1 != 0 {
		goto Y
	}
	b2 = v
Z:
	if b2 != 0 {
		aB = aE
		goto n
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	aB = 0
	goto n
u:
	aF = 1
	cl = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(i))), base.Ui32(aF)))
	if cl == aF {
		goto aa
	}
ab:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto v
aa:
	m.StepsLeft = b - 1
	cm = Fn5928(m, i+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cn = Fn5928(m, i+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	co = Fn5928(m, i+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cp = Fn5928(m, i+60)
	a = m.M
	b = m.StepsLeft
	aG = *(*int32)(unsafe.Add(a, uint32(i)+56))
	if aG != 0 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	aH = Fn932(m, i+20)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		goto ae
	}
	cs = m.G1
	*(*int32)(unsafe.Add(a, uint32(cs+40))) = aH
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto ab
ac:
	if uint32(aG) <= 2 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 0
	goto ad
ag:
	m.StepsLeft = b - 1
	cq = Fn5928(m, i+48)
	a = m.M
	b = m.StepsLeft
	goto ah
ae:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+16)))
	if 8 <= uint32(aI) {
		goto ai
	}
	m.StepsLeft = b - 1
	cr = Fn5928(m, i+8)
	a = m.M
	b = m.StepsLeft
aj:
	goto af
ai:
	if uint32(aI) < 11 {
		goto aj
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
w:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto k
x:
	*(*int32)(unsafe.Add(a, uint32(x))) = 0
	goto y
ak:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
al:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
am:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
l:
	m.G0 = n + 400
	goto S
an:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
A:
	cw = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if cw == 2 {
		goto m
	}
	goto B
C:
	cx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cy = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	p = cy
	goto d
D:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+360))
	p = cA
	goto d
E:
	if aM == 3 {
		goto an
	}
	V = U & -4
	cC = 0
	cD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	if cD&1 == cC {
		p = V
		goto d
	}
	cE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V)))))
	p = cE & -8
	goto d
F:
	cG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(W)))))
	y = cG & -8
	goto G
H:
	cI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)))))
	aN = cI & -8
	goto I
e:
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25432296
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c)+388)))
	if 3 <= uint32(eb) {
		goto ak
	}
	ec = *(*int32)(unsafe.Add(a, uint32(c)+128))
	ed = *(*int32)(unsafe.Add(a, uint32(c)+124))
	*(*int32)(unsafe.Add(a, uint32(ec))) = ed
	as = J
	goto l
c:
	if x != 0 {
		goto ao
	}
	J = 1
	goto e
q:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	a2 = 1
	if uint32(a1-a2) <= uint32(a2) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
o:
	if ab != 0 {
		goto aq
	}
	ah = 8637602
ar:
	m.StepsLeft = b - 1
	B = Fn1018(m, ah)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	C = Fn1061(m, B+1)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto as
	}
	if B != 0 {
		goto at
	}
au:
	aY = 0
	*(*uint8)(unsafe.Add(a, uint32(B+C))) = uint8(aY)
	du = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if du == aY {
		goto r
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(g)+4))
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a0
	if aZ == a0 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, aZ)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = C
	dv = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(dv)
	goto c
av:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	c8 = *(*int32)(unsafe.Add(a, uint32(aT)))
	ab = c8
	goto o
J:
	if X != 2 {
		goto ay
	}
	cP = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if cP == 2 {
		cQ = *(*int32)(unsafe.Add(a, uint32(c)+60))
		cR = *(*int32)(unsafe.Add(a, uint32(cQ)+288))
		cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
		cT = *(*int32)(unsafe.Add(a, uint32(cS)+8))
		ab = cT
		goto o
	}
ay:
	if X == 1 {
		goto az
	}
	cW = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if cW == 0 {
		goto aA
	}
	cY = *(*int32)(unsafe.Add(a, uint32(c)+44))
	Y = *(*int32)(unsafe.Add(a, uint32(cY)+12))
	aR = Y & 3
	if 2 <= uint32(aR) {
		goto aB
	}
	aa = Y & -4
	c2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	if c2&1 != 0 {
		goto aC
	}
	z = aa
aD:
	c4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	if c4&1 != 0 {
		goto aE
	}
	aS = z
aF:
	c6 = *(*int32)(unsafe.Add(a, uint32(aS+32)))
	q = c6
g:
	c7 = *(*int32)(unsafe.Add(a, uint32(q)+12))
	ch = *(*int64)(unsafe.Add(a, uint32(c7+24)))
	if ch&-4294967296 == -523986010112 {
		goto av
	}
	aT = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ch))+60))
	if aT != 0 {
		goto ax
	}
	ab = 0
	goto o
az:
	cU = *(*int32)(unsafe.Add(a, uint32(c)+24))
	cV = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	q = cV
	goto g
aA:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+360))
	q = cX
	goto g
aB:
	if aR == 3 {
		goto aw
	}
	Z = Y & -4
	cZ = 0
	c0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	if c0&1 == cZ {
		q = Z
		goto g
	}
	c1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z)))))
	q = c1 & -8
	goto g
aC:
	c3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aa)))))
	z = c3 & -8
	goto aD
aE:
	c5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z)))))
	aS = c5 & -8
	goto aF
aq:
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aU = 1
	if uint32(ac-aU) <= uint32(aU) {
		goto aG
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
p:
	ah = ag
	goto ar
aH:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	ds = *(*int32)(unsafe.Add(a, uint32(aX)))
	ag = ds
	goto p
aG:
	if ac != 2 {
		goto aK
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if c9 == 2 {
		da = *(*int32)(unsafe.Add(a, uint32(c)+60))
		db = *(*int32)(unsafe.Add(a, uint32(da)+288))
		dc = *(*int32)(unsafe.Add(a, uint32(db)+4))
		dd = *(*int32)(unsafe.Add(a, uint32(dc)+8))
		ag = dd
		goto p
	}
aK:
	if ac == 1 {
		goto aL
	}
	dg = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if dg == 0 {
		goto aM
	}
	di = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ad = *(*int32)(unsafe.Add(a, uint32(di)+12))
	aV = ad & 3
	if 2 <= uint32(aV) {
		goto aN
	}
	af = ad & -4
	dm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)))))
	if dm&1 != 0 {
		goto aO
	}
	A = af
aP:
	do = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	if do&1 != 0 {
		goto aQ
	}
	aW = A
aR:
	dq = *(*int32)(unsafe.Add(a, uint32(aW+32)))
	r = dq
h:
	dr = *(*int32)(unsafe.Add(a, uint32(r)+12))
	ci = *(*int64)(unsafe.Add(a, uint32(dr+24)))
	if ci&-4294967296 == -523986010112 {
		goto aH
	}
	aX = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ci))+60))
	if aX != 0 {
		goto aJ
	}
	ag = 0
	goto p
aL:
	de = *(*int32)(unsafe.Add(a, uint32(c)+24))
	df = *(*int32)(unsafe.Add(a, uint32(de)+8))
	r = df
	goto h
aM:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+360))
	r = dh
	goto h
aN:
	if aV == 3 {
		goto aI
	}
	ae = ad & -4
	dj = 0
	dk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	if dk&1 == dj {
		r = ae
		goto h
	}
	dl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)))))
	r = dl & -8
	goto h
aO:
	dn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)))))
	A = dn & -8
	goto aP
aQ:
	dp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)))))
	aW = dp & -8
	goto aR
as:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if dt != 0 {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8396162
	goto c
at:
	base.MemoryCopy(m, C, ah, B)
	goto au
aS:
	*(*int32)(unsafe.Add(a, uint32(g))) = E
	if E == 0 {
		goto c
	}
	dK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(E))), base.Ui32(int32(1))))
	a5 = *(*int32)(unsafe.Add(a, uint32(E)+60))
	if a5 != 0 {
		goto aT
	}
	al = 0
aU:
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if dM != 0 {
		goto al
	}
	if al != 0 {
		goto aV
	}
	a6 = 8637602
aW:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = a6
	goto c
aX:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	if a1 == 1 {
		goto aZ
	}
	dy = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if dy == 0 {
		goto a0
	}
	dA = *(*int32)(unsafe.Add(a, uint32(c)+44))
	ai = *(*int32)(unsafe.Add(a, uint32(dA)+12))
	a3 = ai & 3
	if 2 <= uint32(a3) {
		goto a1
	}
	ak = ai & -4
	dE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)))))
	if dE&1 != 0 {
		goto a2
	}
	D = ak
a3:
	dG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	if dG&1 != 0 {
		goto a4
	}
	a4 = D
a5:
	dI = *(*int32)(unsafe.Add(a, uint32(a4+32)))
	s = dI
i:
	dJ = *(*int32)(unsafe.Add(a, uint32(s)+12))
	cj = *(*int64)(unsafe.Add(a, uint32(dJ+24)))
	if cj&-4294967296 == -523986010112 {
		goto aX
	}
	E = base.I32_wrap_i64(cj)
	goto aS
aZ:
	dw = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dx = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	s = dx
	goto i
a0:
	dz = *(*int32)(unsafe.Add(a, uint32(c)+360))
	s = dz
	goto i
a1:
	if a3 == 3 {
		goto aY
	}
	aj = ai & -4
	dB = 0
	dC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	if dC&1 == dB {
		s = aj
		goto i
	}
	dD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aj)))))
	s = dD & -8
	goto i
a2:
	dF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ak)))))
	D = dF & -8
	goto a3
a4:
	dH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)))))
	a4 = dH & -8
	goto a5
aT:
	dL = *(*int32)(unsafe.Add(a, uint32(a5)))
	al = dL
	goto aU
aV:
	a6 = al
	goto aW
ao:
	F = 1
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = F
	G = n + 4
	dN = m.G0
	t = dN - 16
	m.G0 = t
	am = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(am-F) <= uint32(F) {
		goto a6
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(x))) = ar
	J = F
	goto e
a6:
	if am != 2 {
		goto s
	}
	dO = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if dO != 2 {
		goto s
	}
	if G != 0 {
		goto a8
	}
a9:
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+68))
	ar = dQ
t:
	m.G0 = t + 16
	goto a7
ba:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
s:
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = a7
	if am == a7 {
		goto bb
	}
	dT = *(*int32)(unsafe.Add(a, uint32(c)+48))
	if dT == 0 {
		goto bc
	}
	dV = *(*int32)(unsafe.Add(a, uint32(c)+44))
	an = *(*int32)(unsafe.Add(a, uint32(dV)+12))
	a8 = an & 3
	if 2 <= uint32(a8) {
		goto bd
	}
	ap = an & -4
	dZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	if dZ&1 != 0 {
		goto be
	}
	H = ap
bf:
	d1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	if d1&1 != 0 {
		goto bg
	}
	a9 = H
bh:
	d3 = *(*int32)(unsafe.Add(a, uint32(a9+32)))
	l = d3
j:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ba != 0 {
		goto bi
	}
	aq = 0
bj:
	if G == 0 {
		ar = aq
		goto t
	}
	ea = *(*int32)(unsafe.Add(a, uint32(t)+12))
	*(*int32)(unsafe.Add(a, uint32(G))) = ea
	ar = aq
	goto t
a8:
	dP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(G))) = dP | -2147483648
	goto a9
bb:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	dS = *(*int32)(unsafe.Add(a, uint32(dR)+8))
	l = dS
	goto j
bc:
	dU = *(*int32)(unsafe.Add(a, uint32(c)+360))
	l = dU
	goto j
bd:
	if a8 == 3 {
		goto ba
	}
	ao = an & -4
	dW = 0
	dX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	if dX&1 == dW {
		l = ao
		goto j
	}
	dY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	l = dY & -8
	goto j
be:
	d0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	H = d0 & -8
	goto bf
bg:
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(H)))))
	a9 = d2 & -8
	goto bh
bi:
	d4 = *(*int32)(unsafe.Add(a, uint32(l)+32))
	d5 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	d6 = *(*int32)(unsafe.Add(a, uint32(l)+52))
	I = *(*int32)(unsafe.Add(a, uint32(d6)+8))
	bb = 33
	bc = I + bb
	bd = *(*int32)(unsafe.Add(a, uint32(I)+4))
	be = bc + bd
	d7 = *(*int32)(unsafe.Add(a, uint32(I)))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(I+32))))
	bf = 12
	m.StepsLeft = b - 1
	d9 = Fn6877(m, d4, d5, be, be+(d7-(bd+int32(uint32(d8)>>2)&bf))-bb, bc, ba, t+bf)
	a = m.M
	b = m.StepsLeft
	aq = d9
	goto bj
T:
	if uint32(f) <= 9999 {
		goto bk
	}
	au = base.I32_div_u_s(f, int32(10000))
	if uint32(f) <= 99999 {
		goto bl
	}
	av = 1
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(au<<(uint(av)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(eo)
	bn = f - au*10000
	bo = 65535
	bp = 100
	bq = base.I32_div_u_s(bn&bo, bp)
	ep = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<(uint(av)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(ep)
	eq = int32(*(*uint16)(unsafe.Add(a, uint32((bn-bq*bp)&bo<<(uint(av)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(eq)
	k = h + -10
	goto a
bk:
	if uint32(f) <= 99 {
		goto bm
	}
	bh = f & 65535
	at = base.I32_div_u_s(bh, int32(100))
	if uint32(f) <= 999 {
		goto bn
	}
	bi = 1
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(at<<(uint(bi)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ej)
	ek = int32(*(*uint16)(unsafe.Add(a, uint32((f-at*100)&65535<<(uint(bi)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(ek)
	k = h + -12
	goto a
bm:
	if !(uint32(f) <= 9) {
		ef = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ef)
		k = h + -14
		goto a
	}
	ee = f | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ee)
	k = h + -15
	goto a
bn:
	eg = at | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(eg)
	eh = base.I32_rem_u_s(bh, int32(100))
	ei = int32(*(*uint16)(unsafe.Add(a, uint32(eh<<1)+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(ei)
	k = h + -13
	goto a
bl:
	el = au | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(el)
	bj = base.I32_rem_u_s(f, int32(10000))
	bk = 100
	bl = base.I32_div_u_s(bj, bk)
	bm = 1
	em = int32(*(*uint16)(unsafe.Add(a, uint32(bl<<(uint(bm)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(em)
	en = int32(*(*uint16)(unsafe.Add(a, uint32((bj-bl*bk)&65535<<(uint(bm)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(en)
	k = h + -11
	goto a
U:
	aw = base.I32_div_u_s(f, int32(1000000))
	if !(uint32(f) <= 9999999) {
		K = 1
		ev = int32(*(*uint16)(unsafe.Add(a, uint32(aw<<(uint(K)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ev)
		by = f - aw*1000000
		bz = 10000
		bA = base.I32_div_u_s(by, bz)
		ew = int32(*(*uint16)(unsafe.Add(a, uint32(bA<<(uint(K)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(ew)
		bB = by - bA*bz
		bC = 65535
		bD = 100
		bE = base.I32_div_u_s(bB&bC, bD)
		ex = int32(*(*uint16)(unsafe.Add(a, uint32(bE<<(uint(K)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(ex)
		ey = int32(*(*uint16)(unsafe.Add(a, uint32((bB-bE*bD)&bC<<(uint(K)%32))+uint32(_consts[6]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(ey)
		k = h + -8
		goto a
	}
	er = aw + 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(er)
	br = base.I32_rem_u_s(f, int32(1000000))
	bs = 10000
	bt = base.I32_div_u_s(br, bs)
	ax = 1
	es = int32(*(*uint16)(unsafe.Add(a, uint32(bt<<(uint(ax)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(es)
	bu = br - bt*bs
	bv = 65535
	bw = 100
	bx = base.I32_div_u_s(bu&bv, bw)
	et = int32(*(*uint16)(unsafe.Add(a, uint32(bx<<(uint(ax)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(et)
	eu = int32(*(*uint16)(unsafe.Add(a, uint32((bu-bx*bw)&bv<<(uint(ax)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(eu)
	k = h + -9
	goto a
V:
	ez = ay | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(ez)
	bF = base.I32_rem_u_s(f, int32(100000000))
	bG = 1000000
	bH = base.I32_div_u_s(bF, bG)
	L = 1
	eA = int32(*(*uint16)(unsafe.Add(a, uint32(bH<<(uint(L)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(eA)
	bI = bF - bH*bG
	bJ = 10000
	bK = base.I32_div_u_s(bI, bJ)
	eB = int32(*(*uint16)(unsafe.Add(a, uint32(bK<<(uint(L)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(eB)
	bL = bI - bK*bJ
	bM = 65535
	bN = 100
	bO = base.I32_div_u_s(bL&bM, bN)
	eC = int32(*(*uint16)(unsafe.Add(a, uint32(bO<<(uint(L)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(eC)
	eD = int32(*(*uint16)(unsafe.Add(a, uint32((bL-bO*bN)&bM<<(uint(L)%32))+uint32(_consts[6]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+7)) = uint16(eD)
	k = h + -7
	goto a
W:
	if N != 0 {
		goto bo
	}
bp:
	az = N + v
	eK = int32(*(*uint16)(unsafe.Add(a, _consts[45])))
	*(*uint16)(unsafe.Add(a, uint32(az)+4)) = uint16(eK)
	eL = *(*int32)(unsafe.Add(a, _consts[46]))
	*(*int32)(unsafe.Add(a, uint32(az))) = eL
	bZ = az + 6
	if O != 0 {
		goto bq
	}
br:
	aA = bZ + O
	eM = int32(*(*uint8)(unsafe.Add(a, _consts[47])))
	*(*uint8)(unsafe.Add(a, uint32(aA)+2)) = uint8(eM)
	eN = int32(*(*uint16)(unsafe.Add(a, _consts[48])))
	*(*uint16)(unsafe.Add(a, uint32(aA))) = uint16(eN)
	b0 = aA + 3
	if P != 0 {
		goto bs
	}
bt:
	eO = 0
	*(*uint8)(unsafe.Add(a, uint32(b0+P))) = uint8(eO)
	goto X
bo:
	base.MemoryCopy(m, v, bg, N)
	goto bp
bq:
	base.MemoryCopy(m, bZ, h+-16, O)
	goto br
bs:
	base.MemoryCopy(m, b0, l2, P)
	goto bt
Y:
	m.StepsLeft = b - 1
	Fn1062(m, b1)
	a = m.M
	b = m.StepsLeft
	eP = *(*int32)(unsafe.Add(a, uint32(e)+16))
	b2 = eP
	goto Z
K:
	b3 = 1
	eQ = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(j))), base.Ui32(b3)))
	if eQ == b3 {
		goto bu
	}
bv:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = 0
	goto L
bu:
	m.StepsLeft = b - 1
	eR = Fn5928(m, j+76)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eS = Fn5928(m, j+72)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eT = Fn5928(m, j+68)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	eU = Fn5928(m, j+60)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(j)+56))
	if b4 != 0 {
		goto bw
	}
bx:
	m.StepsLeft = b - 1
	b5 = Fn932(m, j+20)
	a = m.M
	b = m.StepsLeft
	if b5 == 0 {
		goto by
	}
	eX = m.G1
	*(*int32)(unsafe.Add(a, uint32(eX+40))) = b5
	m.StepsLeft = b - 1
	Fn990(m, 8529987)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[4])) = 8605839
	base.Wasm_trap_unreachable()
	for {
	}
bz:
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	goto bv
bw:
	if uint32(b4) <= 2 {
		goto bA
	}
bB:
	*(*int32)(unsafe.Add(a, uint32(j)+56)) = 0
	goto bx
bA:
	m.StepsLeft = b - 1
	eV = Fn5928(m, j+48)
	a = m.M
	b = m.StepsLeft
	goto bB
by:
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if 8 <= uint32(b6) {
		goto bC
	}
	m.StepsLeft = b - 1
	eW = Fn5928(m, j+8)
	a = m.M
	b = m.StepsLeft
bD:
	goto bz
bC:
	if uint32(b6) < 11 {
		goto bD
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
M:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto P
N:
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+24)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+25)))
	if e3 != 0 {
		goto bE
	}
	cb = 8509385
bF:
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = cb
	if e2 != 0 {
		goto bG
	}
	cc = 8509385
bH:
	*(*int32)(unsafe.Add(a, uint32(e))) = cc
	e4 = m.G0
	w = e4 - 16
	m.G0 = w
	e5 = *(*int32)(unsafe.Add(a, _consts[49]))
	if e5 == 0 {
		goto b
	}
	e6 = *(*int32)(unsafe.Add(a, _consts[50]))
	if e6 == 0 {
		goto b
	}
	e7 = *(*int32)(unsafe.Add(a, _consts[51]))
	if e7 == 0 {
		goto b
	}
	e8 = *(*int32)(unsafe.Add(a, _consts[52]))
	if e8 == 0 {
		goto b
	}
	e9 = *(*int32)(unsafe.Add(a, _consts[53]))
	fa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e9)))))
	if fa < 3 {
		goto b
	}
	fb = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if fb == 3 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = e
	m.StepsLeft = b - 1
	aC = Fn5133(m, 8451581, e)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(w))) = aC
	fc = *(*int32)(unsafe.Add(a, _consts[52]))
	m.StepsLeft = b - 1
	Fn2034(m, 25936656, fc, 3, 8452465, w)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = w + 16
	goto O
bE:
	cb = 8475798
	goto bF
bG:
	cc = 8509898
	goto bH
Q:
	m.StepsLeft = b - 1
	Fn1062(m, cf)
	a = m.M
	b = m.StepsLeft
	goto R
}
func Fn7366(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bT, aB, c, N, aC, aD, aE, aF, t, bU, aG, aH, aI, u, aJ, aK int32
	var aL, aM, O, P, aN, bV, aO, Q, bW, bX, bY, bZ, b0, b1, b2, v int32
	var R, d, aP, S, i, j, aQ, b3, aR, w, aS, b4, T, aT, b5, aU int32
	var aV, aW, b6, U, aX, b7, aY, aZ, b8, b9, ca, cb, cc, V, W, X int32
	var a0, cd, ce, a1, cf, cg, ch, p, a2, Y, Z, a3, a4, a5, a6, a7 int32
	var aa, x, y, a8, a9, z, ab, A, ac, ad, ae, ci, ba, bb, af, bc int32
	var bd, ag, cj, be, ck, ah, ai, aj, bf, bg, ak, al, cl, bh, bi, bj int32
	var bk, am, cm, bl, an, B, cn, co, bm, C, bn, bo, bp, bq, cp, br int32
	var bs, cq, bt, ao, cr, cs, ct, cu, cv, cw, cx, D, ap, e, bu, aq int32
	var k, l, bv, cy, bw, E, bx, cz, ar, by, cA, bz, bA, bB, cB, as int32
	var bC, cC, bD, bE, cD, cE, cF, cG, cH, at, F, au, bF, av, cI, bG int32
	var bH, g, cJ, G, n, bI, bJ, bK, q, cK, cL, h, cM, cN, cO, cP int32
	var cQ, bL, cR, bM, cS, cT, cU, aw, bN, o, cV, H, f, bO, I, J int32
	var cW, ax, cX, cY, cZ, c0, c1, c2, c3, c4, c5, c6, bP, r, K, L int32
	var s, c7, c8, bQ, c9, ay, bR int32
	var bS, az, da, db, dc, aA, dd, de, df int64
	_, _, _, _, _, _ = cg, ch, ci, cl, cT, cU
	bT = m.G0
	aB = 16
	c = bT - aB
	m.G0 = c
	bS = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	N = int32(uint32(base.I32_wrap_i64(bS))>>1)&255 - 100
	if uint32(aB) < uint32(N) {
		goto o
	}
	aC = int32(1) << (uint(N) % 32)
	if aC&94176 != 0 {
		goto p
	}
	if aC&36864 != 0 {
		goto q
	}
	if N != 0 {
		goto o
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(bS)>>9)))+15)))
	aE = 2
	if uint32(aD-aE) < uint32(aE) {
		goto p
	}
	switch aD {
	case 0:
		goto C
	case 1:
		goto q
	default:
	}
o:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8597371
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = c + 16
	m.StepsLeft = b
	return
f:
	bR = *(*int32)(unsafe.Add(a, uint32(c)))
	if bR == 8 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, bR)
	a = m.M
	b = m.StepsLeft
	goto e
g:
	aw = *(*int32)(unsafe.Add(a, uint32(c)))
	bN = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bN != 0 {
		goto D
	}
	ay = aw
E:
	if ay == 4 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, ay)
	a = m.M
	b = m.StepsLeft
	goto e
F:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto g
G:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
p:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 4
	p = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if p != 0 {
		goto H
	}
	br = 0
I:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = br
	m.StepsLeft = b - 1
	bs = Fn1061(m, 120)
	a = m.M
	b = m.StepsLeft
	if bs != 0 {
		e = bs
		goto r
	}
	cq = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	bt = 0
	ao = 120
	cr = m.G1
	cs = *(*int32)(unsafe.Add(a, uint32(cr+172)))
	ct = *(*int32)(unsafe.Add(a, uint32(cs)+112))
	cu = *(*int32)(unsafe.Add(a, uint32(ct)+968))
	if cu != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn3511(m, cq+832)
	a = m.M
	b = m.StepsLeft
	switch bt {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
q:
	aF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aF
	*(*int64)(unsafe.Add(a, uint32(c))) = 8
	t = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	if t == aF {
		goto M
	}
	m.StepsLeft = b - 1
	bU = Fn11080(m, c, t, 8, 3, 7, 4, 134217727)
	a = m.M
	b = m.StepsLeft
	if bU == 0 {
		goto G
	}
	aG = *(*int32)(unsafe.Add(a, uint32(c)))
	aH = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aI = 3
	u = aG + aH<<(uint(aI)%32)
	aJ = u + t<<(uint(aI)%32)
	aK = u + 8
	if uint32(aK) < uint32(aJ) {
		goto N
	}
	aL = aK
O:
	aM = (aL+(u^-1))&-8 + 8
	if aM != 0 {
		goto P
	}
Q:
	O = aG
	P = t + aH
R:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = P
	m.StepsLeft = b - 1
	aN = Fn1061(m, 120)
	a = m.M
	b = m.StepsLeft
	if aN != 0 {
		d = aN
		goto s
	}
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	aO = 0
	Q = 120
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW+172)))
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+112))
	bZ = *(*int32)(unsafe.Add(a, uint32(bY)+968))
	if bZ != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3511(m, bV+832)
	a = m.M
	b = m.StepsLeft
	switch aO {
	case 0:
		goto S
	case 1:
		goto T
	case 2:
		goto U
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
M:
	O = 8
	P = 0
	goto R
N:
	aL = aJ
	goto O
P:
	base.MemoryFill(m, u, int32(0), aM)
	goto Q
s:
	aP = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = aP
	S = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = S
	if S == aP {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(S&-1048576)))
	if i == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 4
	j = i + 128
	aQ = c + 12
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if b3 != 1 {
		goto a
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)))
	w = *(*int32)(unsafe.Add(a, uint32(i)+256))
	aS = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if aS != 0 {
		goto V
	}
W:
	aW = *(*int32)(unsafe.Add(a, uint32(w)+84))
	if aW != 0 {
		goto X
	}
Y:
	b8 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if b8 != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
	ca = *(*int32)(unsafe.Add(a, uint32(aQ)))
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = ca
	cb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(j)+24))
	if uint32(cb) < uint32(cc) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 20)
	a = m.M
	b = m.StepsLeft
a:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(W)
	X = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25457524
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = V + 1816
	a0 = *(*int32)(unsafe.Add(a, uint32(V)+1820))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a0
	*(*int32)(unsafe.Add(a, uint32(a0))) = X
	*(*int32)(unsafe.Add(a, uint32(V)+1820)) = X
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = W
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = W
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 27
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25522388
	cd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = cd
	if O == 8 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 8
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+68)) = 4
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(d)+80)) = uint8(ce)
	az = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = az
	da = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint32)(unsafe.Add(a, uint32(d)+96)) = uint32(da)
	db = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = db
	dc = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = dc
	if az&510 == 200 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(l0))) = d
	ch = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d))), base.Ui32(int32(1))))
	goto f
af:
	if R != 0 {
		d = R
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto f
t:
	goto af
i:
	R = 0
	goto t
j:
	if v != 0 {
		R = v
		goto t
	}
	if l1 == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto i
S:
	m.StepsLeft = b - 1
	b2 = Fn1061(m, Q)
	a = m.M
	b = m.StepsLeft
	v = b2
	goto j
U:
	m.StepsLeft = b - 1
	b1 = Fn1064(m, aO, Q)
	a = m.M
	b = m.StepsLeft
	v = b1
	goto j
T:
	m.StepsLeft = b - 1
	b0 = Fn1063(m, Q, 1)
	a = m.M
	b = m.StepsLeft
	v = b0
	goto j
ag:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	b4 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	T = b4
	aT = aS << 2
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(T)))
	if uint32(aR-b5) <= 1048575 {
		goto a
	}
	aU = 4
	aV = aT - aU
	if aV != 0 {
		T = T + aU
		aT = aV
		goto ah
	}
	goto W
X:
	b6 = *(*int32)(unsafe.Add(a, uint32(w)+80))
	U = b6
	aX = aW << 2
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(U)))
	if uint32(aR-b7) <= 1048575 {
		goto a
	}
	aY = 4
	aZ = aX - aY
	if aZ != 0 {
		U = U + aY
		aX = aZ
		goto ai
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	b9 = Fn1535(m, j, i+156)
	a = m.M
	b = m.StepsLeft
	if b9 == 0 {
		goto ag
	}
	goto aa
ab:
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = 8
	goto ac
ad:
	a1 = base.I32_wrap_i64(int64(uint64(az) >> 9))
	cf = *(*int32)(unsafe.Add(a, uint32(a1)))
	cg = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(a1-cf))), base.Ui32(int32(1))))
	goto ae
H:
	a2 = 1
	if p != a2 {
		goto aj
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	if aa == 4 {
		ai = a2
		goto u
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if x == 0 {
		z = aa
		ab = 0
		A = 1
		goto v
	}
	if 268435455 < uint32(x) {
		goto ak
	}
	y = 1
	a8 = 3
	a9 = x << (uint(a8) % 32)
	z = aa
	ab = y
	A = x<<(uint(y)%32) | base.B2i32(uint32(a8) < uint32(y<<(uint(0-base.I32_clz(a9-y))%32)-a9))
v:
	m.StepsLeft = b - 1
	ac = Fn1061(m, A<<2)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto al
	}
	if ab == 0 {
		ah = z
		goto w
	}
	ad = ac
	ae = z
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	ci = Fn7325(m, ad, ae)
	a = m.M
	b = m.StepsLeft
	ba = 4
	bb = ae + ba
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bd = af + bc<<2
	if uint32(bb) < uint32(bd) {
		ad = ad + ba
		ae = bb
		goto am
	}
	if bc == 0 {
		goto an
	}
	ag = af
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cj = Fn7172(m, ag)
	a = m.M
	b = m.StepsLeft
	be = 4
	if uint32(cj+be) < uint32(bd) {
		ag = ag + be
		goto ao
	}
	ck = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = ck
w:
	m.StepsLeft = b - 1
	Fn1062(m, ah)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = A
	*(*int32)(unsafe.Add(a, uint32(c))) = ac
ap:
	an = 1
x:
	B = an
k:
	if B == 0 {
		goto F
	}
	cn = *(*int32)(unsafe.Add(a, uint32(c)))
	co = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bm = 2
	C = cn + co<<(uint(bm)%32)
	bn = C + p<<(uint(bm)%32)
	bo = C + 4
	if uint32(bo) < uint32(bn) {
		goto aq
	}
	bp = bo
ar:
	bq = (bp+(C^-1))&-4 + 4
	if bq != 0 {
		goto as
	}
at:
	cp = *(*int32)(unsafe.Add(a, uint32(c)+4))
	br = cp + p
	goto I
u:
	m.StepsLeft = b - 1
	aj = Fn1061(m, ai<<2)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto au
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bf == 0 {
		goto y
	}
	bg = 4
	ak = bg
	al = aj
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cl = Fn7325(m, al, ak)
	a = m.M
	b = m.StepsLeft
	bh = 4
	bi = ak + bh
	if uint32(bi) < uint32(bf<<2+bg) {
		ak = bi
		al = al + bh
		goto av
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if bj == 0 {
		goto y
	}
	bk = *(*int32)(unsafe.Add(a, uint32(c)))
	am = bk
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	cm = Fn7172(m, am)
	a = m.M
	b = m.StepsLeft
	bl = 4
	if uint32(cm+bl) < uint32(bk+bj<<2) {
		am = am + bl
		goto aw
	}
y:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	*(*int32)(unsafe.Add(a, uint32(c))) = aj
	goto ap
aj:
	Y = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = Y + p
	if base.B2i32(uint32(Z) < uint32(Y))|base.B2i32(268435455 < uint32(Z)) != 0 {
		an = 0
		goto x
	}
	a3 = 0
	a4 = 2
	a5 = (a3 - base.I32_clz(Z<<(uint(a4)%32)-1)) & 31
	if uint32(a5) < uint32(a4) {
		an = a3
		goto x
	}
	a6 = int32(uint32(int32(1)<<(uint(a5)%32)) >> 2)
	a7 = *(*int32)(unsafe.Add(a, uint32(c)))
	if a7 != 4 {
		z = a7
		ab = Y
		A = a6
		goto v
	}
	ai = a6
	goto u
ak:
	B = 0
	goto k
al:
	B = 0
	goto k
an:
	ah = af
	goto w
au:
	B = 0
	goto k
aq:
	bp = bn
	goto ar
as:
	base.MemoryFill(m, C, int32(0), bq)
	goto at
r:
	bu = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = bu
	aq = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = aq
	if aq == bu {
		goto b
	}
	k = *(*int32)(unsafe.Add(a, uint32(aq&-1048576)))
	if k == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e + 4
	l = k + 128
	bv = c + 12
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if cy != 1 {
		goto b
	}
	bw = *(*int32)(unsafe.Add(a, uint32(bv)))
	E = *(*int32)(unsafe.Add(a, uint32(k)+256))
	bx = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if bx != 0 {
		goto ax
	}
ay:
	bB = *(*int32)(unsafe.Add(a, uint32(E)+84))
	if bB != 0 {
		goto az
	}
aA:
	cD = *(*int32)(unsafe.Add(a, uint32(l)+28))
	if cD != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	cF = *(*int32)(unsafe.Add(a, uint32(bv)))
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(l)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(l)+24))
	if uint32(cG) < uint32(cH) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, k, 20)
	a = m.M
	b = m.StepsLeft
b:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	F = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+20)) = uint8(F)
	au = e + 12
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25457524
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = at + 1816
	bF = *(*int32)(unsafe.Add(a, uint32(at)+1820))
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(bF))) = au
	*(*int32)(unsafe.Add(a, uint32(at)+1820)) = au
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 25522388
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = F
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = F
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 27
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = 8
	av = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = av
	cI = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = cI
	bG = *(*int32)(unsafe.Add(a, uint32(c)))
	if bG == 4 {
		goto aD
	}
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(c))) = 4
z:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(e)+80)) = uint8(cR)
	aA = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+88)) = aA
	dd = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	*(*uint32)(unsafe.Add(a, uint32(e)+96)) = uint32(dd)
	de = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+112)) = de
	df = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = df
	if aA&510 == 200 {
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = e
	cU = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(e))), base.Ui32(int32(1))))
	goto g
aG:
	if ap != 0 {
		e = ap
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	goto g
A:
	goto aG
h:
	ap = 0
	goto A
l:
	if D != 0 {
		ap = D
		goto A
	}
	if l1 == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	goto h
J:
	m.StepsLeft = b - 1
	cx = Fn1061(m, ao)
	a = m.M
	b = m.StepsLeft
	D = cx
	goto l
L:
	m.StepsLeft = b - 1
	cw = Fn1064(m, bt, ao)
	a = m.M
	b = m.StepsLeft
	D = cw
	goto l
K:
	m.StepsLeft = b - 1
	cv = Fn1063(m, ao, 1)
	a = m.M
	b = m.StepsLeft
	D = cv
	goto l
aH:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ax:
	cz = *(*int32)(unsafe.Add(a, uint32(E)+8))
	ar = cz
	by = bx << 2
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cA = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(bw-cA) <= 1048575 {
		goto b
	}
	bz = 4
	bA = by - bz
	if bA != 0 {
		ar = ar + bz
		by = bA
		goto aI
	}
	goto ay
az:
	cB = *(*int32)(unsafe.Add(a, uint32(E)+80))
	as = cB
	bC = bB << 2
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cC = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(bw-cC) <= 1048575 {
		goto b
	}
	bD = 4
	bE = bC - bD
	if bE != 0 {
		as = as + bD
		bC = bE
		goto aJ
	}
	goto aA
aB:
	m.StepsLeft = b - 1
	cE = Fn1535(m, l, k+156)
	a = m.M
	b = m.StepsLeft
	if cE == 0 {
		goto aH
	}
	goto aC
aD:
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = 4
	if av == 0 {
		goto z
	}
	bH = 4
	g = bH
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cJ = m.G0
	G = cJ - 16
	m.G0 = G
	n = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if n != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
c:
	m.G0 = G + 16
	bL = g + 4
	if uint32(bL) < uint32(av<<2+bH) {
		g = bL
		goto aK
	}
	goto z
aM:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aL:
	bI = 1
	bJ = n & (n<<(uint(bI)%32) ^ -1) & 3
	switch bJ - bI {
	case 0:
		goto aN
	default:
	case 2:
		goto aO
	}
	bK = n & -1048576
	q = *(*int32)(unsafe.Add(a, uint32(bK)))
	if q == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = g
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if cK != 1 {
		goto m
	}
	cL = *(*int32)(unsafe.Add(a, uint32(q)+228))
	if g == cL {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn1413(m, q+200, G+12)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	if bJ == 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(bK)))
	if h == 0 {
		goto c
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if cM != 1 {
		goto c
	}
	cN = *(*int32)(unsafe.Add(a, uint32(h)+228))
	if cN != 0 {
		goto aQ
	}
aR:
	*(*int32)(unsafe.Add(a, uint32(h)+228)) = g
	cP = *(*int32)(unsafe.Add(a, uint32(h)+212))
	cQ = *(*int32)(unsafe.Add(a, uint32(h)+224))
	if uint32(cP) < uint32(cQ) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 27)
	a = m.M
	b = m.StepsLeft
	goto c
aO:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
aN:
	*(*int32)(unsafe.Add(a, uint32(g))) = n
	goto c
aP:
	*(*int32)(unsafe.Add(a, uint32(q)+228)) = 0
	goto m
aQ:
	m.StepsLeft = b - 1
	cO = Fn1535(m, h+200, h+228)
	a = m.M
	b = m.StepsLeft
	if cO == 0 {
		goto aM
	}
	goto aR
aE:
	bM = base.I32_wrap_i64(int64(uint64(aA) >> 9))
	cS = *(*int32)(unsafe.Add(a, uint32(bM)))
	cT = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(bM-cS))), base.Ui32(int32(1))))
	goto aF
D:
	o = aw
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = m.G0
	H = cV - 16
	m.G0 = H
	f = *(*int32)(unsafe.Add(a, uint32(o)))
	if f == 0 {
		goto d
	}
	bO = 1
	I = f & (f<<(uint(bO)%32) ^ -1) & 3
	switch I - bO {
	case 0:
		K = f
		L = I
		goto n
	default:
	case 2:
		goto aT
	}
	J = f & -1048576
	cW = *(*int32)(unsafe.Add(a, uint32(J)))
	if cW != 0 {
		K = f
		L = I
		goto n
	}
	ax = *(*int32)(unsafe.Add(a, uint32(J)+32))
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ax)+8))))
	if cX == 0 {
		K = f
		L = I
		goto n
	}
	cY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(J+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(cY)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		r = f
		goto B
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(ax)+16)))
	if cZ == 1 {
		goto aU
	}
aV:
	c4 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, c4, f&-4, c6)
	a = m.M
	b = m.StepsLeft
	bP = *(*int32)(unsafe.Add(a, uint32(o)))
	if bP == 0 {
		goto d
	}
	r = bP
B:
	K = r
	L = r & (r<<1 ^ -1) & 3
n:
	switch L - 1 {
	case 0:
		goto d
	default:
	case 2:
		goto aW
	}
	s = *(*int32)(unsafe.Add(a, uint32(K&-1048576)))
	if s == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = o
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if c7 != 1 {
		goto d
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+228))
	if o == c8 {
		goto aX
	}
	m.StepsLeft = b - 1
	Fn1413(m, s+200, H+12)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = H + 16
	bQ = o + 4
	if uint32(bQ) < uint32(aw+bN<<2) {
		o = bQ
		goto aS
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(c)))
	ay = c9
	goto E
aT:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	c0 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+68))
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+172)))
	if c1 != c3 {
		r = f
		goto B
	}
	goto aV
aW:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8596835
	base.Wasm_trap_unreachable()
	for {
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(s)+228)) = 0
	goto d
}
func Fn7421(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ck, c, ap, K, cl, cm, L, cn, aq, N, ar, as, at, B, au, av int32
	var aw, ax, co, z, O, cp, cq, cr, ay, az, aA, C, cs, ct, P, aB int32
	var cu, Q, aC, aD, aE, aF, aG, aH, k, g, aI, aJ, aK, aL, aM, aN int32
	var aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX, aY, l, n, d, R, aZ int32
	var S, a0, T, a1, U, a2, V, a3, W, a4, X, a5, Y, a6, Z, a7 int32
	var r, h, a8, cv, x, cw, cx, aa, a9, cy, ba, ab, bb, bc, bd, D int32
	var E, F, be, bf, cz, o, i, bg, bh, bi, bj, bk, bl, bm, bn, bo int32
	var bp, bq, br, bs, bt, bu, bv, bw, bx, p, q, e, ac, by, ad, bz int32
	var ae, bA, af, bB, ag, bC, ah, bD, ai, bE, aj, bF, ak, bG, s, j int32
	var bH, cA, y, cB, cC, al, bI, cD, bJ, am, bK, bL, bM, G, H, I int32
	var bN, bO, bP, cE, A, an, cF, cG, cH, bQ, bR, bS, cI, bT, ao, f int32
	var bU, bV, bW, bX, bY, bZ, b0, b1, b2, b3, t, u, b4, cJ, b5, b6 int64
	var b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, v, w, ch, cK, ci, J int64
	var cj int64
	ck = m.G0
	c = ck - 128
	m.G0 = c
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap == K {
		goto p
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	au = K + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = au
	if l1 != 0 {
		goto q
	}
	av = 248
r:
	aw = B & av
	if aw != 0 {
		goto s
	}
	C = 0
	if l1 == C {
		goto t
	}
	aG = C
u:
	*(*int32)(unsafe.Add(a, uint32(l2)+32)) = aG
	aH = int32(uint32(B)>>2) & 1
	*(*uint8)(unsafe.Add(a, uint32(l2))) = uint8(aH)
	if aH == 0 {
		goto v
	}
	l = 0
	bU = 0
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if n == d {
		goto w
	}
	R = int32(*(*int8)(unsafe.Add(a, uint32(d))))
	aZ = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aZ
	if 0 <= R {
		r = R
		t = bU
		u = bU
		goto d
	}
	if n == aZ {
		h = l
		goto b
	}
	bV = base.I64_extend_i32_u(R) & 127
	S = int32(*(*int8)(unsafe.Add(a, uint32(d)+1)))
	a0 = d + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	if 0 <= S {
		goto x
	}
	if a0 == n {
		h = l
		goto b
	}
	bW = base.I64_extend_i32_u(S)&127<<7 | bV
	T = int32(*(*int8)(unsafe.Add(a, uint32(d)+2)))
	a1 = d + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a1
	if 0 <= T {
		goto y
	}
	if a1 == n {
		h = l
		goto b
	}
	bX = base.I64_extend_i32_u(T)&127<<14 | bW
	U = int32(*(*int8)(unsafe.Add(a, uint32(d)+3)))
	a2 = d + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a2
	if 0 <= U {
		goto z
	}
	if a2 == n {
		h = l
		goto b
	}
	bY = base.I64_extend_i32_u(U)&127<<21 | bX
	V = int32(*(*int8)(unsafe.Add(a, uint32(d)+4)))
	a3 = d + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a3
	if 0 <= V {
		goto A
	}
	if a3 == n {
		h = l
		goto b
	}
	bZ = base.I64_extend_i32_u(V)&127<<28 | bY
	W = int32(*(*int8)(unsafe.Add(a, uint32(d)+5)))
	a4 = d + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a4
	if 0 <= W {
		goto B
	}
	if a4 == n {
		h = l
		goto b
	}
	b0 = base.I64_extend_i32_u(W)&127<<35 | bZ
	X = int32(*(*int8)(unsafe.Add(a, uint32(d)+6)))
	a5 = d + 7
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a5
	if 0 <= X {
		goto C
	}
	if a5 == n {
		h = l
		goto b
	}
	b1 = base.I64_extend_i32_u(X)&127<<42 | b0
	Y = int32(*(*int8)(unsafe.Add(a, uint32(d)+7)))
	a6 = d + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a6
	if 0 <= Y {
		goto D
	}
	if a6 == n {
		h = l
		goto b
	}
	b2 = base.I64_extend_i32_u(Y)&127<<49 | b1
	Z = int32(*(*int8)(unsafe.Add(a, uint32(d)+8)))
	a7 = d + 9
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a7
	if 0 <= Z {
		goto E
	}
	if a7 == n {
		h = l
		goto b
	}
	b3 = int64(*(*uint8)(unsafe.Add(a, uint32(d)+9)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = d + 10
	if 1 < uint64(b3) {
		h = l
		goto b
	}
	b4 = b3<<63 | base.I64_extend_i32_u(Z)&127<<56 | b2
F:
	*(*int64)(unsafe.Add(a, uint32(c+120))) = b4
	h = 1
b:
	a8 = h
G:
	if a8 != 0 {
		goto H
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	x = cv
f:
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	cx = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 8488796
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cx + x - cw
	aa = 0
	a9 = c + 32
	cy = m.G0
	ba = 16
	ab = cy - ba
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+12)) = a9
	m.StepsLeft = b - 1
	bb = Fn5133(m, 8452102, a9)
	a = m.M
	b = m.StepsLeft
	m.G0 = ab + ba
	if bb == 0 {
		f = aa
		goto a
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bb
	if bd == 0 {
		f = aa
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	f = aa
a:
	m.G0 = c + 128
	m.StepsLeft = b
	return f
I:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
p:
	cl = *(*int32)(unsafe.Add(a, uint32(l0)))
	cm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 8444020
	*(*int32)(unsafe.Add(a, uint32(c))) = cm + ap - cl
	L = 0
	cn = m.G0
	aq = 16
	N = cn - aq
	m.G0 = N
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = c
	m.StepsLeft = b - 1
	ar = Fn5133(m, 8452102, c)
	a = m.M
	b = m.StepsLeft
	m.G0 = N + aq
	if ar == 0 {
		f = L
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(as))) = ar
	if at == 0 {
		f = L
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	f = L
	goto a
q:
	av = 250
	goto r
s:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = aw
	ax = c + 96
	co = m.G0
	z = co - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = ax
	m.StepsLeft = b - 1
	O = Fn5133(m, 8406624, ax)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto J
	}
K:
	m.G0 = z + 16
	f = 0
	goto a
J:
	cp = *(*int32)(unsafe.Add(a, uint32(l0)))
	cq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(z))) = cq + cr - cp
	m.StepsLeft = b - 1
	ay = Fn5132(m, 8452102, z)
	a = m.M
	b = m.StepsLeft
	if ay == 0 {
		goto j
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aA = *(*int32)(unsafe.Add(a, uint32(az)))
	*(*int32)(unsafe.Add(a, uint32(az))) = ay
	if aA == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
j:
	m.StepsLeft = b - 1
	Fn1062(m, O)
	a = m.M
	b = m.StepsLeft
	goto K
t:
	if B&3 != 2 {
		aF = 1
		aG = int32(uint32(B)>>(uint(aF)%32)) & aF
		goto u
	}
	cs = *(*int32)(unsafe.Add(a, uint32(l0)))
	ct = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 8396209
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ct + au - cs
	P = 16
	aB = c + P
	cu = m.G0
	Q = cu - P
	m.G0 = Q
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = aB
	m.StepsLeft = b - 1
	aC = Fn5133(m, 8452102, aB)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + P
	if aC == 0 {
		f = C
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	if aE == 0 {
		f = C
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	f = C
	goto a
k:
	*(*int64)(unsafe.Add(a, uint32(l2)+8)) = b6
	bf = 1
	if B&bf != 0 {
		goto L
	}
	ao = bf
M:
	if l1 != 0 {
		f = ao
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2)+36)) = 16
	f = ao
	goto a
l:
	b5 = base.I64_extend_i32_u(be)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = b5
	b6 = b5
	goto k
h:
	be = int32(int64(E<<(uint(D)%32)) | int64(F))
	goto l
H:
	cJ = *(*int64)(unsafe.Add(a, uint32(c)+120))
	b6 = cJ
	goto k
v:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if k == g {
		x = k
		goto f
	}
	aI = int32(*(*int8)(unsafe.Add(a, uint32(g))))
	aJ = g + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aJ
	aK = aI & 255
	if 0 <= aI {
		goto N
	}
	if k == aJ {
		x = k
		goto f
	}
	aL = aK & 127
	aM = int32(*(*int8)(unsafe.Add(a, uint32(g)+1)))
	aN = g + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aN
	aO = aM & 255
	if 0 <= aM {
		goto O
	}
	if k == aN {
		x = k
		goto f
	}
	aP = aO<<7&16256 | aL
	aQ = int32(*(*int8)(unsafe.Add(a, uint32(g)+2)))
	aR = g + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	aS = aQ & 255
	if 0 <= aQ {
		goto P
	}
	if k == aR {
		x = k
		goto f
	}
	aT = aS<<14&2080768 | aP
	aU = int32(*(*int8)(unsafe.Add(a, uint32(g)+3)))
	aV = g + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aV
	aW = aU & 255
	if 0 <= aU {
		goto Q
	}
	if k == aV {
		x = k
		goto f
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	aY = g + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aY
	if 15 < uint32(aX) {
		x = aY
		goto f
	}
	be = aW<<21&266338304 | aX<<28 | aT
	goto l
N:
	D = 0
	E = aK
	F = 0
	goto h
O:
	D = 7
	E = aO
	F = aL
	goto h
P:
	D = 14
	E = aS
	F = aP
	goto h
Q:
	D = 21
	E = aW
	F = aT
	goto h
w:
	a8 = 0
	goto G
d:
	b4 = base.I64_extend_i32_s(r)<<(uint(u)%64) | t
	goto F
x:
	r = S
	t = bV
	u = 7
	goto d
y:
	r = T
	t = bW
	u = 14
	goto d
z:
	r = U
	t = bX
	u = 21
	goto d
A:
	r = V
	t = bY
	u = 28
	goto d
B:
	r = W
	t = bZ
	u = 35
	goto d
C:
	r = X
	t = b0
	u = 42
	goto d
D:
	r = Y
	t = b1
	u = 49
	goto d
E:
	r = Z
	t = b2
	u = 56
	goto d
L:
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if cz != 1 {
		goto R
	}
	p = 0
	b7 = 0
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if q == e {
		goto S
	}
	ac = int32(*(*int8)(unsafe.Add(a, uint32(e))))
	by = e + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = by
	if 0 <= ac {
		s = ac
		v = b7
		w = b7
		goto e
	}
	if q == by {
		j = p
		goto c
	}
	b8 = base.I64_extend_i32_u(ac) & 127
	ad = int32(*(*int8)(unsafe.Add(a, uint32(e)+1)))
	bz = e + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bz
	if 0 <= ad {
		goto T
	}
	if bz == q {
		j = p
		goto c
	}
	b9 = base.I64_extend_i32_u(ad)&127<<7 | b8
	ae = int32(*(*int8)(unsafe.Add(a, uint32(e)+2)))
	bA = e + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bA
	if 0 <= ae {
		goto U
	}
	if bA == q {
		j = p
		goto c
	}
	ca = base.I64_extend_i32_u(ae)&127<<14 | b9
	af = int32(*(*int8)(unsafe.Add(a, uint32(e)+3)))
	bB = e + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bB
	if 0 <= af {
		goto V
	}
	if bB == q {
		j = p
		goto c
	}
	cb = base.I64_extend_i32_u(af)&127<<21 | ca
	ag = int32(*(*int8)(unsafe.Add(a, uint32(e)+4)))
	bC = e + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bC
	if 0 <= ag {
		goto W
	}
	if bC == q {
		j = p
		goto c
	}
	cc = base.I64_extend_i32_u(ag)&127<<28 | cb
	ah = int32(*(*int8)(unsafe.Add(a, uint32(e)+5)))
	bD = e + 6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bD
	if 0 <= ah {
		goto X
	}
	if bD == q {
		j = p
		goto c
	}
	cd = base.I64_extend_i32_u(ah)&127<<35 | cc
	ai = int32(*(*int8)(unsafe.Add(a, uint32(e)+6)))
	bE = e + 7
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bE
	if 0 <= ai {
		goto Y
	}
	if bE == q {
		j = p
		goto c
	}
	ce = base.I64_extend_i32_u(ai)&127<<42 | cd
	aj = int32(*(*int8)(unsafe.Add(a, uint32(e)+7)))
	bF = e + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bF
	if 0 <= aj {
		goto Z
	}
	if bF == q {
		j = p
		goto c
	}
	cf = base.I64_extend_i32_u(aj)&127<<49 | ce
	ak = int32(*(*int8)(unsafe.Add(a, uint32(e)+8)))
	bG = e + 9
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bG
	if 0 <= ak {
		goto aa
	}
	if bG == q {
		j = p
		goto c
	}
	cg = int64(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = e + 10
	if 1 < uint64(cg) {
		j = p
		goto c
	}
	ch = cg<<63 | base.I64_extend_i32_u(ak)&127<<56 | cf
ab:
	*(*int64)(unsafe.Add(a, uint32(c+112))) = ch
	j = 1
c:
	bH = j
ac:
	if bH != 0 {
		goto ad
	}
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	y = cA
g:
	cB = *(*int32)(unsafe.Add(a, uint32(l0)))
	cC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = 8488772
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = cC + y - cB
	al = 0
	bI = c + 80
	cD = m.G0
	bJ = 16
	am = cD - bJ
	m.G0 = am
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = bI
	m.StepsLeft = b - 1
	bK = Fn5133(m, 8452102, bI)
	a = m.M
	b = m.StepsLeft
	m.G0 = am + bJ
	if bK == 0 {
		f = al
		goto a
	}
	bL = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bM = *(*int32)(unsafe.Add(a, uint32(bL)))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bK
	if bM == 0 {
		f = al
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bM)
	a = m.M
	b = m.StepsLeft
	f = al
	goto a
m:
	cj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if uint64(J) < uint64(cj) {
		goto ae
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+24)))
	if cI != 0 {
		goto I
	}
	bT = 1
	*(*uint8)(unsafe.Add(a, uint32(l2)+24)) = uint8(bT)
	*(*int64)(unsafe.Add(a, uint32(l2)+16)) = J
	ao = bT
	goto M
n:
	ci = base.I64_extend_i32_u(bN)
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = ci
	J = ci
	goto m
i:
	bN = int32(int64(I<<(uint(G)%32)) | int64(H))
	goto n
R:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if o == i {
		y = o
		goto g
	}
	bg = int32(*(*int8)(unsafe.Add(a, uint32(i))))
	bh = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bh
	bi = bg & 255
	bj = 0
	if bj <= bg {
		goto af
	}
	if o == bh {
		y = o
		goto g
	}
	bk = bi & 127
	bl = int32(*(*int8)(unsafe.Add(a, uint32(i)+1)))
	bm = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bm
	bn = bl & 255
	if 0 <= bl {
		goto ag
	}
	if o == bm {
		y = o
		goto g
	}
	bo = bn<<7&16256 | bk
	bp = int32(*(*int8)(unsafe.Add(a, uint32(i)+2)))
	bq = i + 3
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bq
	br = bp & 255
	if 0 <= bp {
		goto ah
	}
	if o == bq {
		y = o
		goto g
	}
	bs = br<<14&2080768 | bo
	bt = int32(*(*int8)(unsafe.Add(a, uint32(i)+3)))
	bu = i + 4
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bu
	bv = bt & 255
	if 0 <= bt {
		goto ai
	}
	if o == bu {
		y = o
		goto g
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	bx = i + 5
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bx
	if 15 < uint32(bw) {
		y = bx
		goto g
	}
	bN = bv<<21&266338304 | bw<<28 | bs
	goto n
af:
	G = 0
	H = bj
	I = bi
	goto i
ag:
	G = 7
	H = bk
	I = bn
	goto i
ah:
	G = 14
	H = bo
	I = br
	goto i
ai:
	G = 21
	H = bs
	I = bv
	goto i
S:
	bH = 0
	goto ac
e:
	ch = base.I64_extend_i32_s(s)<<(uint(w)%64) | v
	goto ab
T:
	s = ad
	v = b8
	w = 7
	goto e
U:
	s = ae
	v = b9
	w = 14
	goto e
V:
	s = af
	v = ca
	w = 21
	goto e
W:
	s = ag
	v = cb
	w = 28
	goto e
X:
	s = ah
	v = cc
	w = 35
	goto e
Y:
	s = ai
	v = cd
	w = 42
	goto e
Z:
	s = aj
	v = ce
	w = 49
	goto e
aa:
	s = ak
	v = cf
	w = 56
	goto e
ad:
	cK = *(*int64)(unsafe.Add(a, uint32(c)+112))
	J = cK
	goto m
ae:
	*(*int64)(unsafe.Add(a, uint32(c - -64))) = cj
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = J
	if l1 != 0 {
		goto aj
	}
	bO = 8396298
ak:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bO
	bP = c + 48
	cE = m.G0
	A = cE - 16
	m.G0 = A
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = bP
	m.StepsLeft = b - 1
	an = Fn5133(m, 8403662, bP)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		goto al
	}
am:
	m.G0 = A + 16
	f = 0
	goto a
aj:
	bO = 8514814
	goto ak
al:
	cF = *(*int32)(unsafe.Add(a, uint32(l0)))
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = an
	*(*int32)(unsafe.Add(a, uint32(A))) = cG + cH - cF
	m.StepsLeft = b - 1
	bQ = Fn5132(m, 8452102, A)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		goto o
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	bS = *(*int32)(unsafe.Add(a, uint32(bR)))
	*(*int32)(unsafe.Add(a, uint32(bR))) = bQ
	if bS == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
o:
	m.StepsLeft = b - 1
	Fn1062(m, an)
	a = m.M
	b = m.StepsLeft
	goto am
}
func Fn7823(m *base.Module, l0 int32, l1 float64, l2 float64, l3 float64, l4 float64, l5 float64, l6 float64) {
	a := m.M
	var t, h, u, af, ag, i, ah, ai, v, aj, w, ak, x, al, c, y int64
	var z, am, an, j, ao, ap, A, aq, ar, as, bu, B, at, d, C, D int64
	var au, av, k, aw, ax, E, ay, az, F, aA, bv, G, H, aB, aC, I int64
	var J, K, L, aD, aE, aF, aG, aH, bw, N, bx, by, aI, aJ, l, aK int64
	var aL, aM, aN, aO, O, n, e, P, aP, aQ, Q, R, S, aR, aS, aT int64
	var aU, aV, bz, T, bA, bB, aW, aX, o, aY, aZ, a0, a1, a2, U, p int64
	var f, V, a3, a4, a5 int64
	var g, b, a6, bC, a7, a8, a9, ba, bb, W, X, bc, bd, Y, be, bf int32
	var bD, bE, bg, bh, bi, bj, Z, bk, q, aa, bF, ab, ac, bl, bm, ad int32
	var bn, bo, bG, bH, bp, bq, br, bs, r, s, ae, bI, bt int32
	t = 0
	g = m.G0
	b = g + -64
	m.G0 = b
	h = base.I64_trunc_sat_f64_s(l1)
	u = 60
	af = h & 4294967295
	ag = u * af
	i = 32
	ah = af * t
	ai = int64(uint64(h) >> (uint(i) % 64))
	v = ah + u*ai
	aj = ag + v<<(uint(i)%64)
	*(*int64)(unsafe.Add(a, uint32(b))) = aj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(aj) < uint64(ag))) + (t*ai + (base.I64_extend_i32_u(base.B2i32(uint64(v) < uint64(ah)))<<(uint(i)%64) | int64(uint64(v)>>(uint(i)%64)))) + (h*t + h>>63*u)
	a6 = g + -48
	w = *(*int64)(unsafe.Add(a, uint32(b)))
	ak = *(*int64)(unsafe.Add(a, uint32(b)+8))
	bC = base.B2i32(ak != w>>63)
	if ak != w>>63 {
		goto f
	}
	x = w
g:
	al = base.I64_trunc_sat_f64_s(l2)
	c = x + al
	y = 60
	z = 0
	am = c & 4294967295
	an = y * am
	j = 32
	ao = am * z
	ap = int64(uint64(c) >> (uint(j) % 64))
	A = ao + y*ap
	aq = an + A<<(uint(j)%64)
	*(*int64)(unsafe.Add(a, uint32(a6))) = aq
	*(*int64)(unsafe.Add(a, uint32(a6)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(aq) < uint64(an))) + (z*ap + (base.I64_extend_i32_u(base.B2i32(uint64(A) < uint64(ao)))<<(uint(j)%64) | int64(uint64(A)>>(uint(j)%64)))) + (c*z + c>>63*y)
	a7 = g + -32
	ar = 0
	as = *(*int64)(unsafe.Add(a, uint32(b)+16))
	bu = *(*int64)(unsafe.Add(a, uint32(b)+24))
	a8 = base.B2i32(al < ar) ^ base.B2i32(c < x) | base.B2i32(bu != as>>63)
	if a8 != 0 {
		goto h
	}
	B = as
i:
	at = base.I64_trunc_sat_f64_s(l3)
	d = B + at
	C = 1000
	D = 0
	au = d & 4294967295
	av = C * au
	k = 32
	aw = au * D
	ax = int64(uint64(d) >> (uint(k) % 64))
	E = aw + C*ax
	ay = av + E<<(uint(k)%64)
	*(*int64)(unsafe.Add(a, uint32(a7))) = ay
	*(*int64)(unsafe.Add(a, uint32(a7)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(ay) < uint64(av))) + (D*ax + (base.I64_extend_i32_u(base.B2i32(uint64(E) < uint64(aw)))<<(uint(k)%64) | int64(uint64(E)>>(uint(k)%64)))) + (d*D + d>>63*C)
	az = base.I64_trunc_sat_f64_s(l4)
	F = 0
	aA = *(*int64)(unsafe.Add(a, uint32(b)+32))
	bv = *(*int64)(unsafe.Add(a, uint32(b)+40))
	a9 = base.B2i32(at < F) ^ base.B2i32(d < B) | base.B2i32(bv != aA>>63)
	if a9 != 0 {
		goto j
	}
	G = aA
k:
	H = az + G
	if base.B2i32(az < F)^base.B2i32(H < G)|a9|(bC|a8) == 0 {
		goto l
	}
a:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
f:
	x = 0
	goto g
h:
	B = ar
	goto i
m:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[4])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
j:
	G = F
	goto k
l:
	aB = 1000
	aC = base.I64_div_s(H, aB)
	I = H - aC*aB
	J = I>>63 + aC
	*(*int64)(unsafe.Add(a, uint32(l0))) = J
	ba = base.I32_wrap_i64(I)
	if I < 0 {
		goto o
	}
	bb = ba
p:
	W = bb * 1000000
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = W
	X = 0
	K = base.I64_reinterpret_f64(l5)
	if base.B2i32(base.F64_ge(l5, float64(-9.223372036854776e+18)) == X)|base.B2i32(9218868437227405311 < uint64(K&9223372036854775807))|(base.B2i32(base.F64_le(l5, float64(9.223372036854775e+18)) == X)|base.F64_ne(l5, base.F64_trunc(l5))) == X {
		goto q
	}
	if base.F64_ge(base.F64_abs(l5), float64(7.922816251426434e+28)) != 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aG
	bc = base.I32_wrap_i64(int64(uint64(K)>>52))&2047 - 1023
	bd = base.I32_div_s(bc, int32(32))
	Y = g + -16 + base.I32_extend16_s(bd)<<2
	aH = K&4503599627370495 | 4503599627370496
	be = base.I32_extend16_s(bc - bd<<5)
	bw = int64(uint64(aH) >> (uint(base.I64_extend_i32_u(52-be)) % 64))
	*(*uint32)(unsafe.Add(a, uint32(Y))) = uint32(bw)
	N = aH << (uint(base.I64_extend_i32_u(be+12)) % 64)
	if N == aG {
		goto b
	}
	bx = int64(uint64(N) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(Y-4))) = uint32(bx)
	bf = base.I32_wrap_i64(N)
	if bf == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(Y-8))) = bf
b:
	bD = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bE = *(*int32)(unsafe.Add(a, uint32(b)+48))
	by = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	bg = bE
	bh = bD
	bi = base.F64_lt(l5, float64(0))
	aI = by << 32
r:
	aJ = aI | base.I64_extend_i32_u(bh)
	l = 1000000
	aK = base.I64_div_u_s(aJ, l)
	aL = 32
	aM = base.I64_extend_i32_u(bg) | (aJ-aK*l)<<(uint(aL)%64)
	aN = base.I64_div_u_s(aM, l)
	aO = aM - aN*l
	bj = base.I32_wrap_i64(aO)
	O = aN + aK<<(uint(aL)%64)
	if bi == 0 {
		Z = bj
		n = O
		goto c
	}
	if aO == 0 {
		goto s
	}
	Z = 1000000 - bj
	n = O ^ -1
c:
	bk = Z * 1000
	q = bk + W
	if base.B2i32(bk < 0) != base.B2i32(q < W) {
		goto a
	}
	e = n + J
	aa = base.B2i32(n < 0) ^ base.B2i32(e < J)
	if 1000000000 <= q {
		goto t
	}
	if aa != 0 {
		goto a
	}
	Q = e
	ab = q
u:
	ac = 0
	R = base.I64_reinterpret_f64(l6)
	if base.B2i32(base.F64_ge(l6, float64(-9.223372036854776e+18)) == ac)|base.B2i32(9218868437227405311 < uint64(R&9223372036854775807))|(base.B2i32(base.F64_le(l6, float64(9.223372036854775e+18)) == ac)|base.F64_ne(l6, base.F64_trunc(l6))) == ac {
		goto v
	}
	if base.F64_ge(base.F64_abs(l6), float64(7.922816251426434e+28)) != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 0
	aU = 0
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aU
	bl = base.I32_wrap_i64(int64(uint64(R)>>52))&2047 - 1023
	bm = base.I32_div_s(bl, int32(32))
	ad = g + -16 + base.I32_extend16_s(bm)<<2
	aV = R&4503599627370495 | 4503599627370496
	bn = base.I32_extend16_s(bl - bm<<5)
	bz = int64(uint64(aV) >> (uint(base.I64_extend_i32_u(52-bn)) % 64))
	*(*uint32)(unsafe.Add(a, uint32(ad))) = uint32(bz)
	T = aV << (uint(base.I64_extend_i32_u(bn+12)) % 64)
	if T == aU {
		goto d
	}
	bA = int64(uint64(T) >> 32)
	*(*uint32)(unsafe.Add(a, uint32(ad-4))) = uint32(bA)
	bo = base.I32_wrap_i64(T)
	if bo == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(ad-8))) = bo
d:
	bG = *(*int32)(unsafe.Add(a, uint32(b)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(b)+48))
	bB = int64(*(*uint32)(unsafe.Add(a, uint32(b)+56)))
	bp = bH
	bq = bG
	br = base.F64_lt(l6, float64(0))
	aW = bB << 32
w:
	aX = aW | base.I64_extend_i32_u(bq)
	o = 1000000000
	aY = base.I64_div_u_s(aX, o)
	aZ = 32
	a0 = base.I64_extend_i32_u(bp) | (aX-aY*o)<<(uint(aZ)%64)
	a1 = base.I64_div_u_s(a0, o)
	a2 = a0 - a1*o
	bs = base.I32_wrap_i64(a2)
	U = a1 + aY<<(uint(aZ)%64)
	if br == 0 {
		r = bs
		p = U
		goto e
	}
	if a2 == 0 {
		goto x
	}
	r = 1000000000 - bs
	p = U ^ -1
e:
	s = ab + r
	if base.B2i32(r < 0) != base.B2i32(s < ab) {
		goto a
	}
	f = Q + p
	ae = base.B2i32(p < 0) ^ base.B2i32(f < Q)
	if 1000000000 <= s {
		goto y
	}
	if ae != 0 {
		goto a
	}
	a5 = f
	bt = s
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*int64)(unsafe.Add(a, uint32(l0))) = a5
	m.G0 = b - -64
	return
o:
	bb = ba + 1000
	goto p
q:
	L = base.I64_trunc_sat_f64_s(l5)
	aD = 63
	aE = L >> (uint(aD) % 64)
	aF = L ^ aE - aE
	bg = base.I32_wrap_i64(aF)
	bh = base.I32_wrap_i64(int64(uint64(aF) >> 32))
	bi = base.I32_wrap_i64(int64(uint64(L) >> (uint(aD) % 64)))
	aI = 0
	goto r
s:
	Z = 0
	n = 0 - O
	goto c
t:
	P = e + 1
	bF = base.B2i32(P < e)
	if aa|bF != 0 {
		goto a
	}
	if P < e {
		goto A
	}
	aP = P
B:
	if aa != 0 {
		goto C
	}
	aQ = aP
D:
	Q = aQ
	ab = q - 1000000000
	goto u
A:
	aP = 0
	goto B
C:
	aQ = 1
	goto D
v:
	S = base.I64_trunc_sat_f64_s(l6)
	aR = 63
	aS = S >> (uint(aR) % 64)
	aT = S ^ aS - aS
	bp = base.I32_wrap_i64(aT)
	bq = base.I32_wrap_i64(int64(uint64(aT) >> 32))
	br = base.I32_wrap_i64(int64(uint64(S) >> (uint(aR) % 64)))
	aW = 0
	goto w
x:
	r = 0
	p = 0 - U
	goto e
y:
	V = f + 1
	bI = base.B2i32(V < f)
	if ae|bI != 0 {
		goto a
	}
	if V < f {
		goto E
	}
	a3 = V
F:
	if ae != 0 {
		goto G
	}
	a4 = a3
H:
	a5 = a4
	bt = s - 1000000000
	goto z
E:
	a3 = 0
	goto F
G:
	a4 = 1
	goto H
}
func Fn8039(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, V, b, y, W, X, Y, Z, aa, ab, ac, ad, G, H, I, J int32
	var ae, af, ag, ah, K, ai, z, aj, ak, al, am, e int32
	var d, L, an, A, n, N, ao, B, o, O, ap, C, p, P, aq, D float64
	var q, Q, ar, E, x, R, as, F, g, h, i, j, k, l, S float64
	var at, r, s, t, u, v, w, T, U int64
	f = 0
	d = float64(0)
	V = m.G0
	b = V - 144
	m.G0 = b
	at = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if at != -506806140923 {
		goto d
	}
	y = l2 + 16
	if l1 == 0 {
		g = d
		h = d
		i = d
		j = d
		k = d
		l = d
		goto b
	}
	r = *(*int64)(unsafe.Add(a, uint32(y)))
	if r&-4294967296 != -523986010112 {
		goto e
	}
	n = d
f:
	if l1 == 1 {
		g = n
		h = d
		i = d
		j = d
		k = d
		l = d
		goto b
	}
	s = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if s&-4294967296 != -523986010112 {
		goto g
	}
	o = d
h:
	if uint32(l1) < 3 {
		g = n
		h = o
		i = d
		j = d
		k = d
		l = d
		goto b
	}
	t = *(*int64)(unsafe.Add(a, uint32(l2)+32))
	if t&-4294967296 != -523986010112 {
		goto i
	}
	p = d
j:
	if l1 == 3 {
		g = n
		h = o
		i = p
		j = d
		k = d
		l = d
		goto b
	}
	u = *(*int64)(unsafe.Add(a, uint32(l2)+40))
	if u&-4294967296 != -523986010112 {
		goto k
	}
	q = d
l:
	if uint32(l1) < 5 {
		g = n
		h = o
		i = p
		j = q
		k = d
		l = d
		goto b
	}
	v = *(*int64)(unsafe.Add(a, uint32(l2)+48))
	if v&-4294967296 != -523986010112 {
		goto m
	}
	x = d
n:
	if l1 == 5 {
		g = n
		h = o
		i = p
		j = q
		k = x
		l = d
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(l2)+56))
	if w&-4294967296 == -523986010112 {
		g = n
		h = o
		i = p
		j = q
		k = x
		l = d
		goto b
	}
	if uint64(w) <= 18446743536838639615 {
		goto o
	}
	m.StepsLeft = c - 1
	ab = Fn1672(m, l0, l2+56, b+112)
	a = m.M
	c = m.StepsLeft
	if ab == 0 {
		e = f
		goto a
	}
	as = *(*float64)(unsafe.Add(a, uint32(b)+112))
	F = as
p:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(F)&9223372036854775807) {
		goto q
	}
	g = n
	h = o
	i = p
	j = q
	k = x
	l = base.F64_add(base.F64_trunc(F), float64(0))
b:
	m.StepsLeft = c - 1
	ac = Fn8025(m, l0, g, h, i, j, k, l)
	a = m.M
	c = m.StepsLeft
	if ac == 0 {
		e = f
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	G = b + 132
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = G
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	H = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ad
	I = b + 140
	J = *(*int32)(unsafe.Add(a, uint32(y+l1<<3)))
	ae = *(*int32)(unsafe.Add(a, uint32(l2)))
	if J != ae {
		goto r
	}
s:
	K = 0
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = K
	ai = 45
	*(*uint8)(unsafe.Add(a, uint32(b)+120)) = uint8(ai)
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = 0
	m.StepsLeft = c - 1
	z = Fn6851(m, l0, 25540560, I, b+112)
	a = m.M
	c = m.StepsLeft
	if z == K {
		goto c
	}
	T = base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(l)) | (base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(i))<<30 | base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(k))<<10 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(g))<<42 | base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(h))<<36 | base.I64_extend_i32_s(base.I32_trunc_sat_f64_s(j))<<20)
	S = base.F64_reinterpret_i64(T)
	if base.F64_ne(S, S) != 0 {
		goto t
	}
	U = T
u:
	*(*int64)(unsafe.Add(a, uint32(z+16))) = U
	aj = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(z) | -498216206336
	e = 1
a:
	m.G0 = b + 144
	m.StepsLeft = c
	return e
d:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 8510860
	m.StepsLeft = c - 1
	Fn11038(m, l0, 50, b+96, 1)
	a = m.M
	c = m.StepsLeft
	e = f
	goto a
e:
	if uint64(r) <= 18446743536838639615 {
		goto v
	}
	m.StepsLeft = c - 1
	W = Fn1672(m, l0, y, b+112)
	a = m.M
	c = m.StepsLeft
	if W == 0 {
		e = f
		goto a
	}
	an = *(*float64)(unsafe.Add(a, uint32(b)+112))
	A = an
w:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(A)&9223372036854775807) {
		goto x
	}
	n = base.F64_add(base.F64_trunc(A), float64(0))
	goto f
v:
	if uint64(r) < 18446743528248705024 {
		goto y
	}
	L = base.F64_convert_i32_s(base.I32_wrap_i64(r))
z:
	A = L
	goto w
y:
	L = base.F64_reinterpret_i64(r)
	goto z
x:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 8452592
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+80, 1)
	a = m.M
	c = m.StepsLeft
	e = f
	goto a
g:
	if uint64(s) <= 18446743536838639615 {
		goto A
	}
	m.StepsLeft = c - 1
	X = Fn1672(m, l0, l2+24, b+112)
	a = m.M
	c = m.StepsLeft
	if X == 0 {
		e = f
		goto a
	}
	ao = *(*float64)(unsafe.Add(a, uint32(b)+112))
	B = ao
B:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(B)&9223372036854775807) {
		goto C
	}
	o = base.F64_add(base.F64_trunc(B), float64(0))
	goto h
A:
	if uint64(s) < 18446743528248705024 {
		goto D
	}
	N = base.F64_convert_i32_s(base.I32_wrap_i64(s))
E:
	B = N
	goto B
D:
	N = base.F64_reinterpret_i64(s)
	goto E
C:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 8502130
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b - -64, 1)
	a = m.M
	c = m.StepsLeft
	e = f
	goto a
i:
	if uint64(t) <= 18446743536838639615 {
		goto F
	}
	m.StepsLeft = c - 1
	Y = Fn1672(m, l0, l2+32, b+112)
	a = m.M
	c = m.StepsLeft
	if Y == 0 {
		e = f
		goto a
	}
	ap = *(*float64)(unsafe.Add(a, uint32(b)+112))
	C = ap
G:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(C)&9223372036854775807) {
		goto H
	}
	p = base.F64_add(base.F64_trunc(C), float64(0))
	goto j
F:
	if uint64(t) < 18446743528248705024 {
		goto I
	}
	O = base.F64_convert_i32_s(base.I32_wrap_i64(t))
J:
	C = O
	goto G
I:
	O = base.F64_reinterpret_i64(t)
	goto J
H:
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = 8522771
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+48, 1)
	a = m.M
	c = m.StepsLeft
	e = f
	goto a
k:
	if uint64(u) <= 18446743536838639615 {
		goto K
	}
	m.StepsLeft = c - 1
	Z = Fn1672(m, l0, l2+40, b+112)
	a = m.M
	c = m.StepsLeft
	if Z == 0 {
		e = f
		goto a
	}
	aq = *(*float64)(unsafe.Add(a, uint32(b)+112))
	D = aq
L:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(D)&9223372036854775807) {
		goto M
	}
	q = base.F64_add(base.F64_trunc(D), float64(0))
	goto l
K:
	if uint64(u) < 18446743528248705024 {
		goto N
	}
	P = base.F64_convert_i32_s(base.I32_wrap_i64(u))
O:
	D = P
	goto L
N:
	P = base.F64_reinterpret_i64(u)
	goto O
M:
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = 8522593
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+32, 1)
	a = m.M
	c = m.StepsLeft
	e = f
	goto a
m:
	if uint64(v) <= 18446743536838639615 {
		goto P
	}
	m.StepsLeft = c - 1
	aa = Fn1672(m, l0, l2+48, b+112)
	a = m.M
	c = m.StepsLeft
	if aa == 0 {
		e = f
		goto a
	}
	ar = *(*float64)(unsafe.Add(a, uint32(b)+112))
	E = ar
Q:
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(E)&9223372036854775807) {
		goto R
	}
	x = base.F64_add(base.F64_trunc(E), float64(0))
	goto n
P:
	if uint64(v) < 18446743528248705024 {
		goto S
	}
	Q = base.F64_convert_i32_s(base.I32_wrap_i64(v))
T:
	E = Q
	goto Q
S:
	Q = base.F64_reinterpret_i64(v)
	goto T
R:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8522480
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b+16, 1)
	a = m.M
	c = m.StepsLeft
	e = f
	goto a
o:
	if uint64(w) < 18446743528248705024 {
		goto U
	}
	R = base.F64_convert_i32_s(base.I32_wrap_i64(w))
V:
	F = R
	goto p
U:
	R = base.F64_reinterpret_i64(w)
	goto V
q:
	*(*int32)(unsafe.Add(a, uint32(b))) = 8522538
	m.StepsLeft = c - 1
	Fn11038(m, l0, 725, b, 1)
	a = m.M
	c = m.StepsLeft
	e = f
	goto a
c:
	al = *(*int32)(unsafe.Add(a, uint32(b)+132))
	am = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(al))) = am
	e = 0
	goto a
r:
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = H
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = J
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = G
	m.StepsLeft = c - 1
	af = Fn6852(m, l0, b+120, 94, I)
	a = m.M
	c = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(b)+112))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	if af == 0 {
		goto c
	}
	goto s
t:
	U = 9221120237041090560
	goto u
}
func Fn8475(m *base.Module, l0 int32) int32 {
	var bW uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bX, c, aH, bY, aI, aJ, aK, bZ, q, b0, b1, i, aL, b2, aM, E int32
	var aN, F, G, H, r, aO, I, J, aP, aQ, aR, h, aS, b3, aT, K int32
	var aU, L, N, O, s, aV, P, Q, R, f, aW, b4, aX, aY, d, b5 int32
	var aZ, a0, a1, S, a2, a3, a4, T, a5, U, a6, V, a7, a8, j, k int32
	var t, a9, ba, bb, W, bc, bd, X, u, be, Y, v, w, Z, bf, bg int32
	var bh, bi, bj, bk, b6, aa, b7, bl, bm, b8, ab, b9, bn, ca, bo, ac int32
	var bp, ad, ae, af, x, bq, ag, ah, cb, cc, ai, br, bs, bt, cd, y int32
	var bu, aj, bv, ak, al, am, z, bw, an, ao, l, bx, by, ce, bz, cf int32
	var ap, cg, ch, ci, bA, bB, cj, aq, ck, ar, cl, bC, as, A, bD, bE int32
	var at, bF, bG, au, bH, cm, cn, co, bI, av, cp, aw, cq, cr, cs, bJ int32
	var bK, ct, cu, e, ax, ay, bL, az, aA, B, bM, aB, cv, cw, n, cx int32
	var cy, bN, cz, bO, g, cA, bP, C, aC, bQ, cB, aD, cC, o, aE, bR int32
	var aF, bS, cD, cE, cF, cG, cH, cI, bT, bU, D, cJ, cK, aG, p, cL int32
	var bV int32
	var cM, cN, cO int64
	_, _, _ = b1, cn, cF
	bX = m.G0
	c = bX - 112
	m.G0 = c
	aH = *(*int32)(unsafe.Add(a, _consts[54]))
	if aH == 0 {
		goto w
	}
	f = aH
x:
	aW = *(*int32)(unsafe.Add(a, _consts[55]))
	if aW == 0 {
		goto y
	}
	bI = aW
z:
	av = bI
A:
	m.StepsLeft = b - 1
	cp = Fn1018(m, av)
	a = m.M
	b = m.StepsLeft
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 45
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(aw)
	cq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cq <= aw {
		goto B
	}
C:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < cr {
		goto D
	}
	bJ = *(*int32)(unsafe.Add(a, _consts[56]))
	if bJ == 0 {
		goto E
	}
	bN = bJ
F:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	bO = Fn8593(m, bN, cz)
	a = m.M
	b = m.StepsLeft
	if bO != 0 {
		aG = bO
		goto g
	}
	m.StepsLeft = b - 1
	g = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto G
	}
	bP = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+4)) = uint8(bP)
	*(*int32)(unsafe.Add(a, uint32(g))) = 25543456
	C = g + 4
	aC = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if aC == bP {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = aC
	m.StepsLeft = b - 1
	cE = Fn1018(m, aC)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cE
	cO = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = cO
	m.StepsLeft = b - 1
	cF = Fn8479(m, g, c+8, 0)
	a = m.M
	b = m.StepsLeft
h:
	cG = *(*int32)(unsafe.Add(a, _consts[56]))
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	switch cH {
	case 0:
		D = 8637602
		goto d
	case 1:
		goto I
	case 2:
		goto J
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
w:
	bY = m.G0
	aI = bY - 32
	m.G0 = aI
	aJ = 25950048
	m.StepsLeft = b - 1
	Fn1029(m, aJ)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, _consts[57]))
	bZ = *(*int32)(unsafe.Add(a, _consts[58]))
	if 0 <= bZ {
		goto i
	}
K:
	bW++
	if bW&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, _consts[58]))
	b0 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[58])), base.Ui32(q), base.Ui32(q+2147483647)))
	if q != b0 {
		goto K
	}
	if q == -2147483647 {
		goto i
	}
	b1 = base.AtomicNotify(m, aJ, int32(0), int32(1))
i:
	m.G0 = aI + 32
	if aK != 0 {
		goto L
	}
	i = 8572277
M:
	if i == 0 {
		goto j
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aL != 67 {
		goto N
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1)))
	aM = 0 - b2
O:
	if aM == 0 {
		goto j
	}
	E = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if base.B2i32(E == 0)|base.B2i32(E != aN) != 0 {
		I = E
		J = aN
		goto k
	}
	F = 8541597
	G = i + 1
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	r = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if r == 0 {
		I = r
		J = H
		goto k
	}
	aO = 1
	if r == H {
		F = F + aO
		G = G + aO
		goto P
	}
	I = r
	J = H
k:
	if I-J != 0 {
		h = i
		goto e
	}
j:
	m.StepsLeft = b - 1
	aP = Fn926(m, 8556778)
	a = m.M
	b = m.StepsLeft
	if aP != 0 {
		h = aP
		goto e
	}
	m.StepsLeft = b - 1
	aQ = Fn926(m, 8548303)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		h = aQ
		goto e
	}
	m.StepsLeft = b - 1
	aR = Fn926(m, 8560576)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		goto l
	}
	h = aR
e:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aS != 67 {
		goto Q
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	aT = 0 - b3
R:
	if aT == 0 {
		goto l
	}
	K = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if base.B2i32(K == 0)|base.B2i32(K != aU) != 0 {
		P = K
		Q = aU
		goto m
	}
	L = 8541597
	N = h + 1
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	s = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	if s == 0 {
		P = s
		Q = O
		goto m
	}
	aV = 1
	if s == O {
		L = L + aV
		N = N + aV
		goto S
	}
	P = s
	Q = O
m:
	if P-Q != 0 {
		R = h
		goto T
	}
l:
	R = 8541590
T:
	*(*int32)(unsafe.Add(a, _consts[54])) = R
	f = R
	goto x
L:
	i = aK + 8
	goto M
N:
	aM = 67 - aL
	goto O
Q:
	aT = 67 - aS
	goto R
y:
	m.StepsLeft = b - 1
	b4 = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	aX = b4 + 11
	if aX == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	aY = Fn1061(m, aX)
	a = m.M
	b = m.StepsLeft
	if aY != 0 {
		d = aY
		goto n
	}
	av = 0
	goto A
n:
	if (f^d)&3 != 0 {
		goto V
	}
	if f&3 == 0 {
		j = f
		k = d
		goto c
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(aZ)
	if aZ == 0 {
		goto a
	}
	a0 = 1
	a1 = d + a0
	S = f + a0
	if S&3 == 0 {
		goto W
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(a2)
	if a2 == 0 {
		goto a
	}
	a3 = 2
	a4 = d + a3
	T = f + a3
	if T&3 == 0 {
		goto X
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	*(*uint8)(unsafe.Add(a, uint32(a4))) = uint8(a5)
	if a5 == 0 {
		goto a
	}
	U = 3
	a6 = d + U
	V = f + U
	if V&U == 0 {
		goto Y
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	*(*uint8)(unsafe.Add(a, uint32(a6))) = uint8(a7)
	if a7 == 0 {
		goto a
	}
	a8 = 4
	j = f + a8
	k = d + a8
c:
	t = *(*int32)(unsafe.Add(a, uint32(j)))
	a9 = -2139062144
	if (16843008-t|t)&a9 != a9 {
		Y = j
		v = t
		w = k
		goto o
	}
	ba = j
	bb = t
	W = k
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(W))) = bb
	bc = 4
	bd = W + bc
	X = ba + bc
	u = *(*int32)(unsafe.Add(a, uint32(X)))
	be = -2139062144
	if (16843008-u|u)&be == be {
		ba = X
		bb = u
		W = bd
		goto Z
	}
	Y = X
	v = u
	w = bd
o:
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(v)
	if v&255 == 0 {
		goto a
	}
	Z = Y + 1
	bf = w
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = 1
	bh = bf + bg
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(bi)
	if bi != 0 {
		Z = Z + bg
		bf = bh
		goto aa
	}
a:
	bj = 46
	m.StepsLeft = b - 1
	bk = Fn1014(m, d, bj)
	a = m.M
	b = m.StepsLeft
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if b6 == bj {
		goto ab
	}
	aa = 0
ac:
	if aa != 0 {
		goto ad
	}
ae:
	bl = 64
	m.StepsLeft = b - 1
	bm = Fn1014(m, d, bl)
	a = m.M
	b = m.StepsLeft
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	if b8 == bl {
		goto af
	}
	ab = 0
ag:
	if ab != 0 {
		goto ah
	}
ai:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bn != 67 {
		goto aj
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	bo = ca
ak:
	if bo != 0 {
		goto al
	}
am:
	cb = *(*int32)(unsafe.Add(a, _consts[60]))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = cb
	cM = *(*int64)(unsafe.Add(a, _consts[61]))
	*(*int64)(unsafe.Add(a, uint32(d))) = cM
an:
	m.StepsLeft = b - 1
	cc = Fn1018(m, f)
	a = m.M
	b = m.StepsLeft
	ai = cc + 1
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	br = 0
	if ai == br {
		y = br
		goto ap
	}
	bs = ai - 1
	bt = bs + f
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if cd != 64 {
		ai = bs
		goto ao
	}
	y = bt
ap:
	if y == 0 {
		goto p
	}
	bu = y + 1
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	bv = int32(*(*uint8)(unsafe.Add(a, _consts[62])))
	if base.B2i32(aj == 0)|base.B2i32(aj != bv) != 0 {
		an = aj
		ao = bv
		goto q
	}
	ak = y + 2
	al = 8483742
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	z = int32(*(*uint8)(unsafe.Add(a, uint32(ak))))
	if z == 0 {
		an = z
		ao = am
		goto q
	}
	bw = 1
	if z == am {
		ak = ak + bw
		al = al + bw
		goto aq
	}
	an = z
	ao = am
q:
	if an-ao != 0 {
		goto ar
	}
	l = 8540663
as:
	bx = 95
	m.StepsLeft = b - 1
	by = Fn1014(m, d, bx)
	a = m.M
	b = m.StepsLeft
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	if ce == bx {
		goto at
	}
	bz = 0
au:
	m.StepsLeft = b - 1
	cf = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	ap = cf + d
	if bz == 0 {
		goto av
	}
	ci = 95
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(ci)
aw:
	bA = 46
	m.StepsLeft = b - 1
	bB = Fn1014(m, l, bA)
	a = m.M
	b = m.StepsLeft
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(bB))))
	if cj == bA {
		goto ax
	}
	aq = 0
ay:
	if aq != 0 {
		goto az
	}
	m.StepsLeft = b - 1
	cm = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	cn = Fn1016(m, cm+d, l)
	a = m.M
	b = m.StepsLeft
p:
	co = 1
	*(*uint8)(unsafe.Add(a, _consts[63])) = uint8(co)
	*(*int32)(unsafe.Add(a, _consts[55])) = d
	*(*int32)(unsafe.Add(a, _consts[64])) = 3712
	bI = d
	goto z
U:
	d = 25542640
	goto n
V:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	Y = f
	v = b5
	w = d
	goto o
W:
	j = S
	k = a1
	goto c
X:
	j = T
	k = a4
	goto c
Y:
	j = V
	k = a6
	goto c
ab:
	aa = bk
	goto ac
ad:
	b7 = 0
	*(*uint8)(unsafe.Add(a, uint32(aa))) = uint8(b7)
	goto ae
af:
	ab = bm
	goto ag
ah:
	b9 = 0
	*(*uint8)(unsafe.Add(a, uint32(ab))) = uint8(b9)
	goto ai
aj:
	bo = 67 - bn
	goto ak
al:
	ac = int32(*(*uint8)(unsafe.Add(a, _consts[59])))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if base.B2i32(ac == 0)|base.B2i32(ac != bp) != 0 {
		ag = ac
		ah = bp
		goto r
	}
	ad = 8541597
	ae = d + 1
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	x = int32(*(*uint8)(unsafe.Add(a, uint32(ad))))
	if x == 0 {
		ag = x
		ah = af
		goto r
	}
	bq = 1
	if x == af {
		ad = ad + bq
		ae = ae + bq
		goto aA
	}
	ag = x
	ah = af
r:
	if ag-ah != 0 {
		goto an
	}
	goto am
ar:
	l = bu
	goto as
at:
	bz = by
	goto au
av:
	cg = int32(*(*uint8)(unsafe.Add(a, _consts[65])))
	*(*uint8)(unsafe.Add(a, uint32(ap)+2)) = uint8(cg)
	ch = int32(*(*uint16)(unsafe.Add(a, _consts[66])))
	*(*uint16)(unsafe.Add(a, uint32(ap))) = uint16(ch)
	goto aw
ax:
	aq = bB
	goto ay
az:
	m.StepsLeft = b - 1
	ck = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	ar = aq - l
	m.StepsLeft = b - 1
	cl = Fn1018(m, d)
	a = m.M
	b = m.StepsLeft
	bC = cl + d
	if ar == 0 {
		au = bC
		goto s
	}
	as = l
	A = bC
	bD = ar
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	if bE == 0 {
		au = A
		goto s
	}
	*(*uint8)(unsafe.Add(a, uint32(A))) = uint8(bE)
	at = 1
	bF = A + at
	bG = bD - at
	if bG != 0 {
		as = as + at
		A = bF
		bD = bG
		goto aB
	}
	au = bF
s:
	bH = 0
	*(*uint8)(unsafe.Add(a, uint32(au))) = uint8(bH)
	*(*uint8)(unsafe.Add(a, uint32(ck+d+ar))) = uint8(bH)
	goto p
B:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = av
	cN = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = cN
	m.StepsLeft = b - 1
	Fn8640(m, c+16, c+92, 1, l0)
	a = m.M
	b = m.StepsLeft
	goto C
b:
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if cL == 0 {
		goto t
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if bV == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
t:
	m.G0 = c + 112
	m.StepsLeft = b
	return p
D:
	cs = *(*int32)(unsafe.Add(a, _consts[67]))
	p = cs
	goto b
E:
	bK = 0
	ct = 4
	cu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cu <= bK {
		goto aC
	}
aD:
	n = 0
u:
	*(*int32)(unsafe.Add(a, _consts[56])) = n
	cx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < cx {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = 4739
	*(*int32)(unsafe.Add(a, _consts[68])) = 4740
	bN = n
	goto F
aC:
	m.StepsLeft = b - 1
	e = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = bK
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 4738
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(e)+48)) = uint8(ct)
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = 1056964608
	ax = *(*int32)(unsafe.Add(a, _consts[69]))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ax
	ay = ax * 12
	if ay == 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	az = Fn1061(m, ay)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = az
	if az == 0 {
		goto aH
	}
	aA = az
aI:
	B = aA
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(B))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(B+8))) = 0
	bM = B + 12
	if uint32(bM) < uint32(ay+aA) {
		B = bM
		goto aJ
	}
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = aB
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = aB
	cv = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+49)) = uint8(cv)
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(ax), float32(0.5)))
	cw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aB < cw {
		goto v
	}
	n = e
	goto u
aF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	n = 0
	goto u
v:
	m.StepsLeft = b - 1
	Fn1062(m, e)
	a = m.M
	b = m.StepsLeft
	goto aD
aH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto v
aG:
	bL = 25542640
	*(*int32)(unsafe.Add(a, uint32(e))) = bL
	aA = bL
	goto aI
aE:
	cy = *(*int32)(unsafe.Add(a, _consts[67]))
	p = cy
	goto b
g:
	*(*int32)(unsafe.Add(a, _consts[67])) = aG
	p = aG
	goto b
G:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	cA = *(*int32)(unsafe.Add(a, _consts[67]))
	p = cA
	goto b
H:
	bQ = *(*int32)(unsafe.Add(a, _consts[67]))
	if bQ == 0 {
		goto aK
	}
	aD = bQ
aL:
	if g == aD {
		goto h
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if cC != 2 {
		goto f
	}
	o = *(*int32)(unsafe.Add(a, uint32(g)+28))
	if o == 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bR = 0
	if base.B2i32(aE == bR)|base.B2i32(aE == 25542640) == bR {
		goto aM
	}
aN:
	aF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	bS = 0
	if base.B2i32(aF == bS)|base.B2i32(aF == 25542640) == bS {
		goto aO
	}
aP:
	if o == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
f:
	cD = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(cD)
	m.StepsLeft = b - 1
	Fn8478(m, C, aD+4)
	a = m.M
	b = m.StepsLeft
	goto h
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	m.StepsLeft = b - 1
	cB = Fn8475(m, c+100)
	a = m.M
	b = m.StepsLeft
	aD = cB
	goto aL
aM:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto aN
aO:
	m.StepsLeft = b - 1
	Fn1062(m, aF)
	a = m.M
	b = m.StepsLeft
	goto aP
d:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = D
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	*(*int32)(unsafe.Add(a, uint32(c))) = g
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = g
	m.StepsLeft = b - 1
	Fn8594(m, c+100, cG, c+4, c, 3, l0)
	a = m.M
	b = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cJ <= 0 {
		aG = g
		goto g
	}
	cK = *(*int32)(unsafe.Add(a, _consts[67]))
	p = cK
	goto b
I:
	D = g + 19
	goto d
J:
	cI = *(*int32)(unsafe.Add(a, uint32(g)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if bT != 0 {
		goto aQ
	}
	bU = 8637602
aR:
	D = bU
	goto d
aQ:
	bU = bT
	goto aR
}
func Fn8629(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, cH, c, cI, bb, ar, as, e, cJ, at, d, cK, bc, bd, J, au int32
	var be, B, bf, cL, cM, bg, cN, bh, cO, cP, cQ, bi, bj, bk, bl, bm int32
	var av, cR, bn, cS, bo, cT, bp, cU, f, K, cV, bq, L, aw, N, cW int32
	var br, O, ax, P, cX, ay, Q, az, R, cY, bs, bt, k, l, C, cZ int32
	var S, aA, c0, bu, bv, bw, bx, aB, by, aC, q, r, T, bz, c1, bA int32
	var bB, aD, aE, bC, D, s, aF, bD, bE, bF, bG, bH, bI, bJ, E, t int32
	var bK, bL, bM, bN, bO, bP, U, aG, bQ, aH, F, V, bR, bS, bT, bU int32
	var aI, W, X, c2, bV, aJ, bW, aK, c3, c4, c5, bX, c6, c7, c8, bY int32
	var g, i, Y, c9, bZ, Z, aL, aa, da, b0, ab, aM, ac, db, aN, ad int32
	var aO, ae, dc, b1, b2, n, o, G, dd, af, aP, de, b3, b4, b5, b6 int32
	var aQ, b7, aR, u, v, ag, b8, df, b9, ca, aS, cb, cc, ah, cd, ce int32
	var dg, H, cf, w, dh, ai, aT, di, cg, aj, I, ch, dj, j, ci, dk int32
	var x, aU, ak, y, aV, aW, aX, dl, dm, cj, ck, aY, aZ, a0, dn, do int32
	var cl, cm, a1, a2, cn, dp, co, dq, dr, ds, a3, cp, cq, al, dt, cr int32
	var cs, du, h, am, dv, dw, dx, a4, a5, a6, ct, cu, cv, a7, cw, a8 int32
	var cx, p, dy, dz, cy, an, a9, dA, ao, ap, cz, cA, cB, cC, dB, dC int32
	var cD, ba, z, A, dD, cE, dE, cF, dF, cG int32
	aq = 0
	cH = m.G0
	c = cH - 176
	m.G0 = c
	cI = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aq < cI {
		goto e
	}
	if l0 != 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
e:
	m.G0 = c + 176
	m.StepsLeft = b
	return
H:
	ar = 0
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ar
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+120)) = uint16(ar)
	as = c + 121
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = as
	e = c + 56
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = m.G0
	d = at + -64
	m.G0 = d
	cK = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ar < cK {
		goto I
	}
	bd = 0
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bd
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(d)+16)) = uint16(bd)
	J = at + -47
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
	au = cJ
	be = bb
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	bf = 255
	if base.B2i32(10 <= uint32((B-48)&bf))&base.B2i32(25 < uint32((B&-33-65)&bf)) != 0 {
		goto K
	}
	cL = *(*int32)(unsafe.Add(a, uint32(d)+60))
	m.StepsLeft = b - 1
	cM = Fn8438(m, at+-56, cL+2, 0, l3)
	a = m.M
	b = m.StepsLeft
	if cM != 0 {
		goto L
	}
M:
	bi = 1
	bj = be - bi
	if bj != 0 {
		au = au + bi
		be = bj
		goto J
	}
	bk = *(*int32)(unsafe.Add(a, uint32(d)+60))
	if bk == 0 {
		goto N
	}
	bm = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(e))) = bm
	av = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = av
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(cR)
	if bm == J {
		goto O
	}
	cS = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(cS)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 40
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = J
l:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bk
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 0
m:
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	if cT == 0 {
		goto h
	}
	bp = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if bp == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = d - -64
	cU = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < cU {
		goto a
	}
	m.StepsLeft = b - 1
	f = Fn1018(m, l0)
	a = m.M
	b = m.StepsLeft
	K = 0
	if base.B2i32(l0&3 == K)|base.B2i32(f == K) == K {
		goto P
	}
	k = l0
	l = f
	C = base.B2i32(f != K)
f:
	if C == 0 {
		goto n
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(64 == cZ)|base.B2i32(uint32(l) < 4) == 0 {
		goto Q
	}
	by = k
	aC = l
R:
	if aC == 0 {
		goto n
	}
	q = by
	r = aC
b:
	T = q
	bz = r
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	if 64 == c1 {
		goto T
	}
	bA = 1
	bB = bz - bA
	if bB != 0 {
		T = T + bA
		bz = bB
		goto S
	}
n:
	aD = 0
U:
	aE = 0
	if base.B2i32(base.B2i32(aD == aE)|base.B2i32(aD-l0 == -1) == aE)|base.B2i32(f <= aE) != 0 {
		g = l0
		goto i
	}
	if f == 1 {
		goto V
	}
	bC = 1
	D = f
	s = 0
	aF = aq
	bD = bC
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = l0 + aF
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(bE))))
	if base.B2i32(bF == 45)|base.B2i32(bF == 95) == 0 {
		goto X
	}
	if s < D {
		goto Y
	}
	bI = D
Z:
	if s != 0 {
		goto aa
	}
	bJ = D
ab:
	E = bJ
	t = s
	bK = 1
ac:
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(bE+1))))
	if base.B2i32(bL != 95)&base.B2i32(bL != 45) == 0 {
		goto ad
	}
	bO = 1
	if bK != 0 {
		goto ae
	}
	bP = t + bO
af:
	U = E
	aG = bP
	bQ = 0
ag:
	aH = aF + 2
	if f&2147483646 != aH {
		D = U
		s = aG
		aF = aH
		bD = bQ
		goto W
	}
	if f&bC == 0 {
		aI = U
		goto o
	}
	F = U
	V = aG
	bR = aH
ah:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0+bR))))
	if base.B2i32(bS != 95)&base.B2i32(bS != 45) != 0 {
		aI = F
		goto o
	}
	if V < F {
		goto ai
	}
	bT = F
aj:
	if V != 0 {
		goto ak
	}
	bU = F
al:
	aI = bU
o:
	if aI != 1 {
		g = l0
		goto i
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = W
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(W)
	X = c + 9
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = c
	m.StepsLeft = b - 1
	Fn8663(m, l0, -1, c+168, W, l3)
	a = m.M
	b = m.StepsLeft
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if c2 == W {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if bV == 25542640 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, bV)
	a = m.M
	b = m.StepsLeft
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = aJ
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	*(*uint8)(unsafe.Add(a, uint32(c)+120)) = uint8(bW)
	aK = *(*int32)(unsafe.Add(a, uint32(c)))
	if X != aK {
		goto am
	}
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = as
	if aJ != 0 {
		goto an
	}
ao:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = c5
	bX = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bX
	if bW == bX {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
q:
	c6 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < c6 {
		g = l0
		goto i
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(c)+112))
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+164))
	if c8 != 0 {
		goto ap
	}
	bY = l0
aq:
	g = bY
i:
	m.StepsLeft = b - 1
	i = Fn1018(m, g)
	a = m.M
	b = m.StepsLeft
	Y = 0
	if base.B2i32(g&3 == Y)|base.B2i32(i == Y) == Y {
		goto ar
	}
	n = g
	o = i
	G = base.B2i32(i != Y)
g:
	if G == 0 {
		goto r
	}
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if base.B2i32(64 == dd)|base.B2i32(uint32(o) < 4) == 0 {
		goto as
	}
	b7 = n
	aR = o
at:
	if aR == 0 {
		goto r
	}
	u = b7
	v = aR
c:
	ag = u
	b8 = v
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if 64 == df {
		goto av
	}
	b9 = 1
	ca = b8 - b9
	if ca != 0 {
		ag = ag + b9
		b8 = ca
		goto au
	}
r:
	aS = 0
aw:
	if aS == 0 {
		goto a
	}
	cb = aS - g
	if cb == -1 {
		goto a
	}
	cc = c + 9
	ah = g + cb
ax:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == 0 {
		goto a
	}
	cd = 61
	m.StepsLeft = b - 1
	ce = Fn1014(m, ah+1, cd)
	a = m.M
	b = m.StepsLeft
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(ce))))
	if dg == cd {
		goto ay
	}
	H = 0
az:
	if H == 0 {
		goto s
	}
	cf = ah
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = cf + 1
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
	if dh == 32 {
		cf = w
		goto aA
	}
	ai = H
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ai) <= uint32(w) {
		goto aC
	}
	aT = ai - 1
	di = int32(*(*uint8)(unsafe.Add(a, uint32(aT))))
	if di == 32 {
		ai = aT
		goto aB
	}
	cg = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cg
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cg)
	aj = w
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	ch = 255
	if base.B2i32(10 <= uint32((I-48)&ch))&base.B2i32(25 < uint32((I&-33-65)&ch)) != 0 {
		ba = aj
		goto j
	}
	dj = *(*int32)(unsafe.Add(a, uint32(c)+52))
	j = dj + 2
	ci = 0
	dk = *(*int32)(unsafe.Add(a, uint32(l3)))
	if ci < dk {
		a1 = ci
		goto k
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if j <= x {
		a1 = 1
		goto k
	}
	aU = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ak = aU + 1
	y = j + x
	if base.B2i32(y <= j)|base.B2i32(y <= 0) != 0 {
		goto t
	}
	m.StepsLeft = b - 1
	aV = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		goto t
	}
	if aU < 0 {
		goto u
	}
	if ak < x {
		goto aE
	}
	aW = x
aF:
	if aW < y {
		goto aG
	}
	aX = y
aH:
	if aX == 0 {
		goto u
	}
	dl = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, aV, dl, aX)
u:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dm == 0 {
		goto v
	}
	cj = *(*int32)(unsafe.Add(a, uint32(c)))
	if cj == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
v:
	ck = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(ck)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = y
	*(*int32)(unsafe.Add(a, uint32(c))) = aV
	a2 = ck
w:
	if a2 != 0 {
		goto aI
	}
aJ:
	a3 = aj + 1
	if uint32(a3) < uint32(aT+1) {
		aj = a3
		goto aD
	}
	cq = a3
aK:
	al = 0
	dt = *(*int32)(unsafe.Add(a, uint32(l3)))
	if al < dt {
		z = cq
		A = al
		goto d
	}
	cr = 59
	m.StepsLeft = b - 1
	cs = Fn1014(m, H, cr)
	a = m.M
	b = m.StepsLeft
	du = int32(*(*uint8)(unsafe.Add(a, uint32(cs))))
	if du == cr {
		goto aL
	}
	h = 0
aM:
	am = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if am != dv {
		goto aN
	}
	if am == 0 {
		goto x
	}
	dw = *(*int32)(unsafe.Add(a, uint32(c)+56))
	dx = *(*int32)(unsafe.Add(a, uint32(c)))
	a4 = 0
	if am == a4 {
		a8 = a4
		goto y
	}
	a5 = dw
	a6 = dx
	ct = am
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if cu == cv {
		goto aP
	}
	a8 = cu - cv
y:
	if a8 == 0 {
		goto x
	}
	z = h
	A = 1
d:
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if dD == 0 {
		goto z
	}
	cE = *(*int32)(unsafe.Add(a, uint32(c)))
	if cE == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, cE)
	a = m.M
	b = m.StepsLeft
z:
	if A != 0 {
		ah = z
		goto ax
	}
a:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+64)))
	if dE == 0 {
		goto A
	}
	cF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if cF == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, cF)
	a = m.M
	b = m.StepsLeft
A:
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+120)))
	if dF == 0 {
		goto e
	}
	cG = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if cG == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, cG)
	a = m.M
	b = m.StepsLeft
	goto e
F:
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if bb != 0 {
		goto H
	}
	goto G
I:
	bc = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bc
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(bc)
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 65
	goto h
K:
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bo
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(bo)
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 65
	goto m
L:
	bg = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bg + 1
	cN = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if uint32((B-65)&255) < 26 {
		goto aQ
	}
	bh = B
aR:
	*(*uint8)(unsafe.Add(a, uint32(bg+cN))) = uint8(bh)
	cO = *(*int32)(unsafe.Add(a, uint32(d)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(d)+60))
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(cO+cP))) = uint8(cQ)
	goto M
aQ:
	bh = B | 32
	goto aR
N:
	bl = 0
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = bl
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(bl)
	*(*int32)(unsafe.Add(a, uint32(e))) = c + 65
	goto m
O:
	bn = c + 65
	*(*int32)(unsafe.Add(a, uint32(e))) = bn
	if av == 0 {
		goto l
	}
	base.MemoryCopy(m, bn, J, av)
	goto l
P:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cV == 64 {
		goto aS
	}
	bq = 1
	L = f - bq
	aw = 0
	N = l0 + bq
	if base.B2i32(N&3 == aw)|base.B2i32(L == aw) != 0 {
		k = N
		l = L
		C = base.B2i32(L != aw)
		goto f
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	if cW == 64 {
		q = N
		r = L
		goto b
	}
	br = 2
	O = f - br
	ax = 0
	P = l0 + br
	if base.B2i32(P&3 == ax)|base.B2i32(O == ax) != 0 {
		k = P
		l = O
		C = base.B2i32(O != ax)
		goto f
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if cX == 64 {
		q = P
		r = O
		goto b
	}
	ay = 3
	Q = f - ay
	az = 0
	R = l0 + ay
	if base.B2i32(R&ay == az)|base.B2i32(Q == az) != 0 {
		k = R
		l = Q
		C = base.B2i32(Q != az)
		goto f
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if cY == 64 {
		q = R
		r = Q
		goto b
	}
	bs = 4
	bt = f - bs
	k = l0 + bs
	l = bt
	C = base.B2i32(bt != 0)
	goto f
aS:
	q = l0
	r = f
	goto b
Q:
	S = k
	aA = l
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(S)))
	bu = c0 ^ 1077952576
	bv = -2139062144
	if (16843008-bu|bu)&bv != bv {
		q = S
		r = aA
		goto b
	}
	bw = 4
	bx = S + bw
	aB = aA - bw
	if 3 < uint32(aB) {
		S = bx
		aA = aB
		goto aT
	}
	by = bx
	aC = aB
	goto R
T:
	aD = T
	goto U
V:
	F = f
	V = 0
	bR = aq
	goto ah
X:
	bG = 1
	if bD != 0 {
		goto aU
	}
	bH = s + bG
aV:
	E = D
	t = bH
	bK = 0
	goto ac
aU:
	bH = bG
	goto aV
Y:
	bI = s
	goto Z
aa:
	bJ = bI
	goto ab
ad:
	if t < E {
		goto aW
	}
	bM = E
aX:
	if t != 0 {
		goto aY
	}
	bN = E
aZ:
	U = bN
	aG = t
	bQ = 1
	goto ag
aW:
	bM = t
	goto aX
aY:
	bN = bM
	goto aZ
ae:
	bP = bO
	goto af
ai:
	bT = V
	goto aj
ak:
	bU = bT
	goto al
am:
	c3 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(c3)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = X
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = aK
	c4 = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = c4
	goto q
an:
	base.MemoryCopy(m, as, X, aJ)
	goto ao
ap:
	bY = c7
	goto aq
ar:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if c9 == 64 {
		goto a0
	}
	bZ = 1
	Z = i - bZ
	aL = 0
	aa = g + bZ
	if base.B2i32(aa&3 == aL)|base.B2i32(Z == aL) != 0 {
		n = aa
		o = Z
		G = base.B2i32(Z != aL)
		goto g
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(aa))))
	if da == 64 {
		u = aa
		v = Z
		goto c
	}
	b0 = 2
	ab = i - b0
	aM = 0
	ac = g + b0
	if base.B2i32(ac&3 == aM)|base.B2i32(ab == aM) != 0 {
		n = ac
		o = ab
		G = base.B2i32(ab != aM)
		goto g
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(ac))))
	if db == 64 {
		u = ac
		v = ab
		goto c
	}
	aN = 3
	ad = i - aN
	aO = 0
	ae = g + aN
	if base.B2i32(ae&aN == aO)|base.B2i32(ad == aO) != 0 {
		n = ae
		o = ad
		G = base.B2i32(ad != aO)
		goto g
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(ae))))
	if dc == 64 {
		u = ae
		v = ad
		goto c
	}
	b1 = 4
	b2 = i - b1
	n = g + b1
	o = b2
	G = base.B2i32(b2 != 0)
	goto g
a0:
	u = g
	v = i
	goto c
as:
	af = n
	aP = o
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = *(*int32)(unsafe.Add(a, uint32(af)))
	b3 = de ^ 1077952576
	b4 = -2139062144
	if (16843008-b3|b3)&b4 != b4 {
		u = af
		v = aP
		goto c
	}
	b5 = 4
	b6 = af + b5
	aQ = aP - b5
	if 3 < uint32(aQ) {
		af = b6
		aP = aQ
		goto a1
	}
	b7 = b6
	aR = aQ
	goto at
av:
	aS = ag
	goto aw
s:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	goto a
ay:
	H = ce
	goto az
j:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	z = ba
	A = 0
	goto d
aC:
	if w == ai {
		goto s
	}
	cp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 40
	*(*int32)(unsafe.Add(a, uint32(c))) = cc
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(cp)
	cq = w
	goto aK
k:
	a2 = a1
	goto w
t:
	if j <= 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aY = Fn1061(m, j)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		goto B
	}
	if aU < 0 {
		goto C
	}
	if ak < x {
		goto a2
	}
	aZ = x
a3:
	if aZ < j {
		goto a4
	}
	a0 = j
a5:
	if a0 == 0 {
		goto C
	}
	dn = *(*int32)(unsafe.Add(a, uint32(c)))
	base.MemoryCopy(m, aY, dn, a0)
C:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if do == 0 {
		goto D
	}
	cl = *(*int32)(unsafe.Add(a, uint32(c)))
	if cl == 25542640 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
D:
	cm = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = j
	*(*int32)(unsafe.Add(a, uint32(c))) = aY
	a2 = cm
	goto w
aE:
	aW = ak
	goto aF
aG:
	aX = aW
	goto aH
B:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	a1 = 0
	goto k
a2:
	aZ = ak
	goto a3
a4:
	a0 = aZ
	goto a5
aI:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = cn + 1
	dp = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32((I-65)&255) < 26 {
		goto a6
	}
	co = I
a7:
	*(*uint8)(unsafe.Add(a, uint32(cn+dp))) = uint8(co)
	dq = *(*int32)(unsafe.Add(a, uint32(c)))
	dr = *(*int32)(unsafe.Add(a, uint32(c)+52))
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(dq+dr))) = uint8(ds)
	goto aJ
a6:
	co = I | 32
	goto a7
aL:
	h = cs
	goto aM
aN:
	z = h
	A = 1
	goto d
x:
	cx = H
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = cx + 1
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if dy == 32 {
		cx = p
		goto a8
	}
	if h == 0 {
		goto a9
	}
	cy = h
ba:
	an = cy
bb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(an) <= uint32(p) {
		goto bc
	}
	a9 = an - 1
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if dA == 32 {
		an = a9
		goto bb
	}
	ao = p
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	cz = 255
	if base.B2i32(uint32((ap-48)&cz) < 10)|base.B2i32(uint32((ap&223-65)&cz) < 26) != 0 {
		goto E
	}
	cA = ap - 43
	if int32(1)<<(uint(cA)%32)&21 != 0 {
		goto be
	}
	cB = 0
bf:
	if cB != 0 {
		goto E
	}
	if ap != 95 {
		ba = h
		goto j
	}
E:
	cC = 1
	dB = *(*int32)(unsafe.Add(a, uint32(l2)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+8))
	m.StepsLeft = b - 1
	m.T0[dC].(func(*base.Module, int32, int32, int32))(m, l2, ao, cC)
	a = m.M
	b = m.StepsLeft
	cD = ao + cC
	if uint32(cD) < uint32(a9+1) {
		ao = cD
		goto bd
	}
	z = h
	A = al
	goto d
aP:
	a7 = 1
	cw = ct - a7
	if cw != 0 {
		a5 = a5 + a7
		a6 = a6 + a7
		ct = cw
		goto aO
	}
	a8 = a4
	goto y
a9:
	m.StepsLeft = b - 1
	dz = Fn1018(m, p)
	a = m.M
	b = m.StepsLeft
	cy = dz + p
	goto ba
bc:
	if p != an {
		z = h
		A = al
		goto d
	}
	ba = h
	goto j
be:
	cB = base.B2i32(uint32(cA) <= 4)
	goto bf
}
func Fn8670(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ao, i, ap, aq, ar, as, r, g, at, L, s, N, O, au, P, av int32
	var aw, t, Q, ax, ay, az, R, S, aA, aB, j, e, aC, aD, aE, T int32
	var u, U, V, W, v, aF, X, Y, l, aG, f, Z, aa, aH, ab, n int32
	var aI, aJ, ac, ad, aK, w, aL, h, c, x, k, ae, af, aM, y, aN int32
	var aO, aP, ag, d, z, aQ, aR, aS, A, B, C, ah, o, ai, D, E int32
	var aj, ak, aT, F, al, p, G, am, an, H, I, J, aU int32
	var q, K int64
	ao = m.G0
	i = ao - 16
	m.G0 = i
	if l0 == l1 {
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if ap|aq != 0 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+20)))
	if ar&1 != 0 {
		goto k
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	m.StepsLeft = b - 1
	az = Fn8667(m, l0, ay)
	a = m.M
	b = m.StepsLeft
	if az == 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = R
	S = R << 2
	if S != 0 {
		goto l
	}
m:
	if l2 != 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	if j == 0 {
		goto d
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, 856)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(e))) = 25808344
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(j)+260)))
	*(*uint8)(unsafe.Add(a, uint32(e)+260)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+848)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(e)+852)) = aE
	T = 4
	u = 256
	base.MemoryCopy(m, e+T, j+T, u)
	U = 264
	base.MemoryCopy(m, e+U, j+U, u)
	V = 520
	base.MemoryCopy(m, e+V, j+V, u)
	W = 776
	base.MemoryCopy(m, e+W, j+W, int32(72))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = e
d:
	v = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	if v == 0 {
		goto e
	}
	aF = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if aF == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if X != 0 {
		goto o
	}
	Y = 0
	l = i + 12
	aG = *(*int32)(unsafe.Add(a, uint32(l)))
	if Y < aG {
		n = Y
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = 4770
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 4771
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(f))) = 25857440
	m.StepsLeft = b - 1
	aa = Fn1061(m, 4)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aa
	if aa == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1
r:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = f
	aH = *(*int32)(unsafe.Add(a, uint32(l)))
	if aH <= 0 {
		n = 1
		goto c
	}
	m.StepsLeft = b - 1
	Fn8930(m, f)
	a = m.M
	b = m.StepsLeft
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ab
	n = ab
c:
	if n == 0 {
		goto s
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	ac = aI
	ad = aJ
t:
	m.StepsLeft = b - 1
	Fn8931(m, ad, ac, i+12)
	a = m.M
	b = m.StepsLeft
	aK = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if aK <= 0 {
		goto b
	}
s:
	m.StepsLeft = b - 1
	Fn8673(m, l0)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = i + 16
	m.StepsLeft = b
	return l0
k:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(as))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 1
	r = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if r != 0 {
		goto u
	}
v:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if g != 0 {
		goto w
	}
x:
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+20)) = uint8(ax)
	goto a
u:
	if r != 25542640 {
		goto y
	}
z:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto v
y:
	m.StepsLeft = b - 1
	Fn1062(m, r)
	a = m.M
	b = m.StepsLeft
	goto z
w:
	at = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if at == 0 {
		goto f
	}
	L = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if L <= 0 {
		goto f
	}
	s = 0
	N = L
	O = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(g)+12))
	P = *(*int32)(unsafe.Add(a, uint32(au+s)))
	if P != 0 {
		goto B
	}
	t = N
C:
	Q = O + 1
	if Q < t {
		s = s + 4
		N = t
		O = Q
		goto A
	}
f:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 0
	goto x
B:
	av = *(*int32)(unsafe.Add(a, uint32(g)+16))
	m.StepsLeft = b - 1
	m.T0[av].(func(*base.Module, int32))(m, P)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(g)+4))
	t = aw
	goto C
l:
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, aA, aB, S)
	goto m
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = 0
	m.StepsLeft = b - 1
	Fn8673(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	m.StepsLeft = b - 1
	Fn8673(m, l0)
	a = m.M
	b = m.StepsLeft
	goto a
b:
	if l2 != 0 {
		goto g
	}
	h = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	if h == 0 {
		goto g
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 320)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto D
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	k = 0
	q = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = q
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(k)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25808064
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = c + 56
	ae = 4
	af = h + ae
	m.StepsLeft = b - 1
	aM = Fn8670(m, c+ae, af, k)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = k
	*(*int64)(unsafe.Add(a, uint32(c)+164)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = k
	y = *(*int32)(unsafe.Add(a, uint32(h)+176))
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = y
	aN = *(*int32)(unsafe.Add(a, uint32(h)+180))
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = aN
	aO = *(*int32)(unsafe.Add(a, uint32(h)+184))
	aP = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+188)) = uint8(aP)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aO
	ag = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if af == ag {
		goto E
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 152)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		A = k
		B = x
		C = y
		goto h
	}
	K = 0
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = K
	z = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(z)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 4294967321
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25808120
	*(*int32)(unsafe.Add(a, uint32(d))) = 25808064
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = K
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = K
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = d + 52
	m.StepsLeft = b - 1
	aQ = Fn8670(m, d, ag, z)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(c)+176))
	aS = *(*int32)(unsafe.Add(a, uint32(c)+160))
	A = aQ
	B = aS
	C = aR
h:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = A
	ah = *(*int32)(unsafe.Add(a, uint32(B)+4))
	o = ah<<3 + C
	if o <= 128 {
		goto F
	}
	m.StepsLeft = b - 1
	D = Fn1061(m, o)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = D
	if D != 0 {
		E = D
		goto i
	}
	*(*int64)(unsafe.Add(a, uint32(c)+180)) = 0
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
g:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if F != 0 {
		goto G
	}
H:
	al = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if al == 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	G = p << 1
	am = G + 2
	if am == 0 {
		goto I
	}
	m.StepsLeft = b - 1
	H = Fn1061(m, am)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = H
	if H == 0 {
		goto a
	}
	I = H
J:
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = p
	J = 0
	if base.B2i32(G == J)|base.B2i32(p <= J) == J {
		goto K
	}
L:
	aU = 0
	*(*uint16)(unsafe.Add(a, uint32(I+p<<1))) = uint16(aU)
	goto a
e:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	if w == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aL == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn8929(m, w)
	a = m.M
	b = m.StepsLeft
	goto b
o:
	ac = v
	ad = X
	goto t
p:
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = Z
	*(*int32)(unsafe.Add(a, uint32(l))) = 7
	n = Z
	goto c
q:
	*(*int32)(unsafe.Add(a, uint32(l))) = 7
	goto r
E:
	A = aM
	B = x
	C = y
	goto h
i:
	aj = ah << 2
	ak = E + aj
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = aj + ak
	if o == 0 {
		goto j
	}
	aT = *(*int32)(unsafe.Add(a, uint32(h)+164))
	base.MemoryCopy(m, E, aT, o)
	goto j
F:
	ai = c + 192
	*(*int32)(unsafe.Add(a, uint32(c)+164)) = ai
	E = ai
	goto i
G:
	if F != 25542640 {
		goto M
	}
N:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
	goto H
M:
	m.StepsLeft = b - 1
	Fn1062(m, F)
	a = m.M
	b = m.StepsLeft
	goto N
I:
	an = 25542640
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = an
	I = an
	goto J
K:
	base.MemoryCopy(m, I, al, G)
	goto L
}
func Fn8846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e4, d, e5, e6, ab, b1, ac, e7, b2, aM, b3, N, b4, aN, c, e8 int32
	var b5, ad, e9, b6, fa, aO, fb, b7, b8, b9, y, ca, aP, O, l, e int32
	var fc, cb, cc, aQ, cd, ce, aR, cf, cg, ch, aS, ci, n, z, ae, cj int32
	var ck, cl, aT, cm, cn, aU, af, co, aV, ag, ah, aW, cp, cq, cr, cs int32
	var ct, fd, fe, cu, P, aX, i, ff, cv, cw, cx, aY, cy, cz, cA, aZ int32
	var cB, a0, cC, a1, cD, cE, o, A, ai, cF, cG, cH, a2, cI, cJ, a3 int32
	var aj, cK, a4, ak, al, a5, cL, cM, cN, cO, fg, cP, cQ, cR, cS, B int32
	var cT, a6, Q, p, f, fh, cU, cV, a7, cW, cX, a8, cY, cZ, c0, a9 int32
	var c1, q, C, am, c2, c3, c4, ba, c5, c6, bb, an, c7, bc, ao, ap int32
	var bd, c8, c9, da, db, dc, fi, fj, dd, R, be, j, fk, de, df, dg int32
	var bf, dh, di, dj, bg, dk, bh, dl, bi, dm, dn, r, D, aq, do, dp int32
	var dq, bj, dr, ds, bk, ar, dt, bl, as, at, bm, du, dv, dw, dx, E int32
	var S, fl, T, s, g, fm, dy, dz, bn, dA, dB, bo, dC, dD, dE, bp int32
	var dF, t, F, au, dG, dH, dI, bq, dJ, dK, br, av, dL, bs, aw, ax int32
	var bt, dM, dN, dO, dP, dQ, fn, fo, dR, U, bu, fp, dS, fq, ay, bv int32
	var dT, dU, fr, bw, V, G, fs, dV, dW, bx, dX, dY, by, dZ, d0, d1 int32
	var bz, d2, u, H, az, d3, d4, d5, bA, d6, d7, bB, aA, d8, bC, aB int32
	var aC, bD, d9, ea, eb, ec, ed, ee, ef, eg, I, eh, bE, W, v, h int32
	var ft, ei, ej, bF, ek, el, bG, em, en, eo, bH, ep, w, J, aD, eq int32
	var er, es, bI, et, eu, bJ, aE, ev, bK, aF, aG, bL, ew, ex, ey, ez int32
	var eA, fu, fv, eB, X, bM, k, fw, eC, eD, eE, bN, eF, eG, eH, bO int32
	var eI, bP, eJ, bQ, eK, eL, x, K, aH, eM, eN, eO, bR, eP, eQ, bS int32
	var aI, eR, bT, aJ, aK, bU, eS, eT, eU, eV, fx, fy, fz, eW, eX, eY int32
	var eZ, Y, bV, e0, bW, e1, bX, fA, fB, fC, aL, bY, fD, e2, fE, fF int32
	var bZ, e3, Z, b0, fG, fH, fI, fJ, fK, fL, aa, L int32
	_ = fD
	e4 = m.G0
	d = e4 - 288
	m.G0 = d
	e5 = *(*int32)(unsafe.Add(a, uint32(l8)))
	if 0 < e5 {
		L = l7
		goto e
	}
	if l4 == 0 {
		goto L
	}
	if l1&-268435456 == 805306368 {
		goto M
	}
	if l7 == 0 {
		goto N
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(l7)+4))
	if b1 != 0 {
		goto O
	}
P:
	aM = *(*int32)(unsafe.Add(a, uint32(l7)+8))
	b3 = 0
	if base.B2i32(aM == b3)|base.B2i32(aM == 25542640) == b3 {
		goto Q
	}
R:
	N = *(*int32)(unsafe.Add(a, uint32(l7)+16))
	if l5 == N {
		c = l7
		goto S
	}
	b4 = 0
	if base.B2i32(N == b4)|base.B2i32(N == 25542640)|base.B2i32(N == l7+20) == b4 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l7)+16)) = 0
	aN = l7
V:
	*(*int32)(unsafe.Add(a, uint32(aN)+84)) = 0
	c = aN
S:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = e8 + 1
	b5 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if b5 != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = -1
	fa = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(fa)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l4
	*(*int32)(unsafe.Add(a, uint32(c))) = l2
	aO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if l5 == aO {
		goto a
	}
	m.StepsLeft = b - 1
	fb = Fn1018(m, l5)
	a = m.M
	b = m.StepsLeft
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aO != 0 {
		goto Y
	}
	b8 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(b8)
	b9 = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b9
	y = b9
	ca = b8
Z:
	aP = ca + fb
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aP
	if aP < 63 {
		aX = y
		goto t
	}
	O = aP + 1
	l = c + 20
	if l == y {
		goto aa
	}
	ct = 25542640
	if y == ct {
		goto ab
	}
	if O == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	fe = Fn1064(m, y, O)
	a = m.M
	b = m.StepsLeft
	cu = fe
ad:
	P = cu
u:
	if P == 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = P
	aX = P
t:
	i = b7 + aX
	if (l5^i)&3 != 0 {
		goto af
	}
	if l5&3 == 0 {
		o = l5
		A = i
		goto k
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(cv)
	if cv == 0 {
		goto a
	}
	cw = 1
	cx = i + cw
	aY = l5 + cw
	if aY&3 == 0 {
		goto ag
	}
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	*(*uint8)(unsafe.Add(a, uint32(cx))) = uint8(cy)
	if cy == 0 {
		goto a
	}
	cz = 2
	cA = i + cz
	aZ = l5 + cz
	if aZ&3 == 0 {
		goto ah
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	*(*uint8)(unsafe.Add(a, uint32(cA))) = uint8(cB)
	if cB == 0 {
		goto a
	}
	a0 = 3
	cC = i + a0
	a1 = l5 + a0
	if a1&a0 == 0 {
		goto ai
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	*(*uint8)(unsafe.Add(a, uint32(cC))) = uint8(cD)
	if cD == 0 {
		goto a
	}
	cE = 4
	o = l5 + cE
	A = i + cE
k:
	ai = *(*int32)(unsafe.Add(a, uint32(o)))
	cF = -2139062144
	if (16843008-ai|ai)&cF != cF {
		a4 = o
		ak = ai
		al = A
		goto v
	}
	cG = o
	cH = ai
	a2 = A
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a2))) = cH
	cI = 4
	cJ = a2 + cI
	a3 = cG + cI
	aj = *(*int32)(unsafe.Add(a, uint32(a3)))
	cK = -2139062144
	if (16843008-aj|aj)&cK == cK {
		cG = a3
		cH = aj
		a2 = cJ
		goto aj
	}
	a4 = a3
	ak = aj
	al = cJ
v:
	*(*uint8)(unsafe.Add(a, uint32(al))) = uint8(ak)
	if ak&255 == 0 {
		goto a
	}
	a5 = a4 + 1
	cL = al
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = 1
	cN = cL + cM
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	*(*uint8)(unsafe.Add(a, uint32(cN))) = uint8(cO)
	if cO != 0 {
		a5 = a5 + cM
		cL = cN
		goto ak
	}
a:
	if l2 != 0 {
		goto al
	}
	dS = 0
	if l3 < dS {
		goto b
	}
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+285)) = uint8(fq)
	ay = l3
	bv = dS
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = 10
	dU = base.I32_div_u_s(ay, dT)
	fr = ay - dU*dT | 48
	*(*uint8)(unsafe.Add(a, uint32(bv+d+284))) = uint8(fr)
	bw = bv - 1
	if 9 < uint32(ay) {
		ay = dU
		bv = bw
		goto am
	}
	V = bw + d
	G = V + 285
	if (G^d)&3 != 0 {
		goto an
	}
	if G&3 == 0 {
		u = G
		H = d
		goto l
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(dV)
	if dV == 0 {
		goto f
	}
	dW = d + 1
	bx = V + 286
	if bx&3 == 0 {
		goto ao
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	*(*uint8)(unsafe.Add(a, uint32(dW))) = uint8(dX)
	if dX == 0 {
		goto f
	}
	dY = d + 2
	by = V + 287
	if by&3 == 0 {
		goto ap
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(by))))
	*(*uint8)(unsafe.Add(a, uint32(dY))) = uint8(dZ)
	if dZ == 0 {
		goto f
	}
	d0 = 3
	d1 = d + d0
	bz = V + 288
	if bz&d0 == 0 {
		goto aq
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(bz))))
	*(*uint8)(unsafe.Add(a, uint32(d1))) = uint8(d2)
	if d2 == 0 {
		goto f
	}
	u = V + 289
	H = d + 4
l:
	az = *(*int32)(unsafe.Add(a, uint32(u)))
	d3 = -2139062144
	if (16843008-az|az)&d3 != d3 {
		bC = u
		aB = az
		aC = H
		goto w
	}
	d4 = u
	d5 = az
	bA = H
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bA))) = d5
	d6 = 4
	d7 = bA + d6
	bB = d4 + d6
	aA = *(*int32)(unsafe.Add(a, uint32(bB)))
	d8 = -2139062144
	if (16843008-aA|aA)&d8 == d8 {
		d4 = bB
		d5 = aA
		bA = d7
		goto ar
	}
	bC = bB
	aB = aA
	aC = d7
w:
	*(*uint8)(unsafe.Add(a, uint32(aC))) = uint8(aB)
	if aB&255 == 0 {
		goto f
	}
	bD = bC + 1
	d9 = aC
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = 1
	eb = d9 + ea
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	*(*uint8)(unsafe.Add(a, uint32(eb))) = uint8(ec)
	if ec != 0 {
		bD = bD + ea
		d9 = eb
		goto as
	}
f:
	ed = *(*int32)(unsafe.Add(a, uint32(c)+84))
	ee = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ee != 0 {
		goto at
	}
	ef = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(ef)
	eg = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eg
	I = eg
	eh = ef
au:
	bE = eh - bw
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bE
	if bE < 63 {
		bM = I
		goto x
	}
	W = bE + 1
	v = c + 20
	if v == I {
		goto av
	}
	eA = 25542640
	if I == eA {
		goto aw
	}
	if W == 0 {
		goto ax
	}
	m.StepsLeft = b - 1
	fv = Fn1064(m, I, W)
	a = m.M
	b = m.StepsLeft
	eB = fv
ay:
	X = eB
y:
	if X == 0 {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = X
	bM = X
x:
	k = bM + ed
	if (d^k)&3 != 0 {
		goto aA
	}
	if d&3 == 0 {
		x = d
		K = k
		goto m
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(eC)
	if eC == 0 {
		goto c
	}
	eD = 1
	eE = k + eD
	bN = d + eD
	if bN&3 == 0 {
		goto aB
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(bN))))
	*(*uint8)(unsafe.Add(a, uint32(eE))) = uint8(eF)
	if eF == 0 {
		goto c
	}
	eG = 2
	eH = k + eG
	bO = d + eG
	if bO&3 == 0 {
		goto aC
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	*(*uint8)(unsafe.Add(a, uint32(eH))) = uint8(eI)
	if eI == 0 {
		goto c
	}
	bP = 3
	eJ = k + bP
	bQ = d + bP
	if bQ&bP == 0 {
		goto aD
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	*(*uint8)(unsafe.Add(a, uint32(eJ))) = uint8(eK)
	if eK == 0 {
		goto c
	}
	eL = 4
	x = d + eL
	K = k + eL
m:
	aH = *(*int32)(unsafe.Add(a, uint32(x)))
	eM = -2139062144
	if (16843008-aH|aH)&eM != eM {
		bT = x
		aJ = aH
		aK = K
		goto z
	}
	eN = x
	eO = aH
	bR = K
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bR))) = eO
	eP = 4
	eQ = bR + eP
	bS = eN + eP
	aI = *(*int32)(unsafe.Add(a, uint32(bS)))
	eR = -2139062144
	if (16843008-aI|aI)&eR == eR {
		eN = bS
		eO = aI
		bR = eQ
		goto aE
	}
	bT = bS
	aJ = aI
	aK = eQ
z:
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(aJ)
	if aJ&255 == 0 {
		goto c
	}
	bU = bT + 1
	eS = aK
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = 1
	eU = eS + eT
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	*(*uint8)(unsafe.Add(a, uint32(eU))) = uint8(eV)
	if eV != 0 {
		bU = bU + eT
		eS = eU
		goto aF
	}
c:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	fy = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(fx+fy-1))))
	if fz == 47 {
		goto b
	}
	eW = *(*int32)(unsafe.Add(a, uint32(c)+84))
	eX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if eX != 0 {
		goto aG
	}
	eY = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(eY)
	eZ = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = eZ
	Y = eZ
	bV = eY
aH:
	e0 = bV + 1
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = e0
	if e0 < 63 {
		bY = Y
		goto A
	}
	bW = bV + 2
	e1 = c + 20
	if e1 == Y {
		goto aI
	}
	if Y == 25542640 {
		goto aJ
	}
	m.StepsLeft = b - 1
	fC = Fn1064(m, Y, bW)
	a = m.M
	b = m.StepsLeft
	aL = fC
aK:
	if aL == 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aL
	bY = aL
A:
	m.StepsLeft = b - 1
	fD = Fn1016(m, bY+eW, 8579116)
	a = m.M
	b = m.StepsLeft
b:
	e2 = c + 20
	fE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if e2 == fE {
		goto aM
	}
	bZ = 0
aN:
	e3 = 64 - bZ
	if e3 != 0 {
		goto aO
	}
aP:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l1
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	Z = l1 & 268435455
	b0 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	switch int32(uint32(l1) >> 28) {
	case 0, 1, 3, 6, 7, 14:
		aa = 1
		goto n
	case 2:
		goto aQ
	case 4, 8:
		goto aR
	case 5, 9:
		goto aS
	default:
	}
B:
	aa = 0
n:
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aa
	L = c
e:
	m.G0 = d + 288
	m.StepsLeft = b
	return L
L:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 1
	L = 0
	goto e
M:
	if !(256 <= l6) {
		m.StepsLeft = b - 1
		e6 = Fn8867(m, l0+20, l1, l2, l3, l4, l5, l6, l7, l8)
		a = m.M
		b = m.StepsLeft
		L = e6
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 24
	L = l7
	goto e
N:
	m.StepsLeft = b - 1
	ab = Fn1061(m, 112)
	a = m.M
	b = m.StepsLeft
	if ab != 0 {
		*(*int32)(unsafe.Add(a, uint32(ab)+16)) = 0
		*(*int64)(unsafe.Add(a, uint32(ab)+96)) = 84358427638012695
		aN = ab
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	L = 0
	goto e
O:
	ac = b1
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(ac)+64))
	*(*int32)(unsafe.Add(a, uint32(ac)+64)) = e7 - 1
	b2 = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	if b2 != 0 {
		ac = b2
		goto aT
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto R
T:
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	goto U
W:
	ad = b5
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(ad)+64))
	*(*int32)(unsafe.Add(a, uint32(ad)+64)) = e9 + 1
	b6 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	if b6 != 0 {
		ad = b6
		goto aU
	}
	goto X
Y:
	y = aO
	ca = b7
	goto Z
aa:
	m.StepsLeft = b - 1
	e = Fn1061(m, O)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	if e == 0 {
		goto aV
	}
	if (l^e)&3 != 0 {
		goto aW
	}
	if l&3 == 0 {
		n = l
		z = e
		goto o
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(cb)
	if cb == 0 {
		goto g
	}
	cc = e + 1
	aQ = c + 21
	if aQ&3 == 0 {
		goto aX
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint8)(unsafe.Add(a, uint32(cc))) = uint8(cd)
	if cd == 0 {
		goto g
	}
	ce = e + 2
	aR = c + 22
	if aR&3 == 0 {
		goto aY
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	*(*uint8)(unsafe.Add(a, uint32(ce))) = uint8(cf)
	if cf == 0 {
		goto g
	}
	cg = 3
	ch = e + cg
	aS = c + 23
	if aS&cg == 0 {
		goto aZ
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	*(*uint8)(unsafe.Add(a, uint32(ch))) = uint8(ci)
	if ci == 0 {
		goto g
	}
	n = c + 24
	z = e + 4
o:
	ae = *(*int32)(unsafe.Add(a, uint32(n)))
	cj = -2139062144
	if (16843008-ae|ae)&cj != cj {
		aV = n
		ag = ae
		ah = z
		goto C
	}
	ck = n
	cl = ae
	aT = z
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aT))) = cl
	cm = 4
	cn = aT + cm
	aU = ck + cm
	af = *(*int32)(unsafe.Add(a, uint32(aU)))
	co = -2139062144
	if (16843008-af|af)&co == co {
		ck = aU
		cl = af
		aT = cn
		goto a0
	}
	aV = aU
	ag = af
	ah = cn
C:
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(ag)
	if ag&255 == 0 {
		goto g
	}
	aW = aV + 1
	cp = ah
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = 1
	cr = cp + cq
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	*(*uint8)(unsafe.Add(a, uint32(cr))) = uint8(cs)
	if cs != 0 {
		aW = aW + cq
		cp = cr
		goto a1
	}
g:
	aX = e
	goto t
aV:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto a
aW:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	aV = l
	ag = fc
	ah = e
	goto C
aX:
	n = aQ
	z = cc
	goto o
aY:
	n = aR
	z = ce
	goto o
aZ:
	n = aS
	z = ch
	goto o
ab:
	if O == 0 {
		cu = ct
		goto ad
	}
	m.StepsLeft = b - 1
	fd = Fn1061(m, O)
	a = m.M
	b = m.StepsLeft
	P = fd
	goto u
ac:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	P = 25542640
	goto u
ae:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto a
af:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l5))))
	a4 = l5
	ak = ff
	al = i
	goto v
ag:
	o = aY
	A = cx
	goto k
ah:
	o = aZ
	A = cA
	goto k
ai:
	o = a1
	A = cC
	goto k
al:
	m.StepsLeft = b - 1
	fg = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	cP = *(*int32)(unsafe.Add(a, uint32(c)+84))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if cQ != 0 {
		goto a2
	}
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(cR)
	cS = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = cS
	B = cS
	cT = cR
a3:
	a6 = cT + fg
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = a6
	if a6 < 63 {
		be = B
		goto D
	}
	Q = a6 + 1
	p = c + 20
	if p == B {
		goto a4
	}
	dc = 25542640
	if B == dc {
		goto a5
	}
	if Q == 0 {
		goto a6
	}
	m.StepsLeft = b - 1
	fj = Fn1064(m, B, Q)
	a = m.M
	b = m.StepsLeft
	dd = fj
a7:
	R = dd
E:
	if R == 0 {
		goto a8
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = R
	be = R
D:
	j = cP + be
	if (l2^j)&3 != 0 {
		goto a9
	}
	if l2&3 == 0 {
		r = l2
		D = j
		goto p
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(de)
	if de == 0 {
		goto d
	}
	df = 1
	dg = j + df
	bf = l2 + df
	if bf&3 == 0 {
		goto ba
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	*(*uint8)(unsafe.Add(a, uint32(dg))) = uint8(dh)
	if dh == 0 {
		goto d
	}
	di = 2
	dj = j + di
	bg = l2 + di
	if bg&3 == 0 {
		goto bb
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	*(*uint8)(unsafe.Add(a, uint32(dj))) = uint8(dk)
	if dk == 0 {
		goto d
	}
	bh = 3
	dl = j + bh
	bi = l2 + bh
	if bi&bh == 0 {
		goto bc
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*uint8)(unsafe.Add(a, uint32(dl))) = uint8(dm)
	if dm == 0 {
		goto d
	}
	dn = 4
	r = l2 + dn
	D = j + dn
p:
	aq = *(*int32)(unsafe.Add(a, uint32(r)))
	do = -2139062144
	if (16843008-aq|aq)&do != do {
		bl = r
		as = aq
		at = D
		goto F
	}
	dp = r
	dq = aq
	bj = D
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bj))) = dq
	dr = 4
	ds = bj + dr
	bk = dp + dr
	ar = *(*int32)(unsafe.Add(a, uint32(bk)))
	dt = -2139062144
	if (16843008-ar|ar)&dt == dt {
		dp = bk
		dq = ar
		bj = ds
		goto bd
	}
	bl = bk
	as = ar
	at = ds
F:
	*(*uint8)(unsafe.Add(a, uint32(at))) = uint8(as)
	if as&255 == 0 {
		goto d
	}
	bm = bl + 1
	du = at
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dv = 1
	dw = du + dv
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(bm))))
	*(*uint8)(unsafe.Add(a, uint32(dw))) = uint8(dx)
	if dx != 0 {
		bm = bm + dv
		du = dw
		goto be
	}
d:
	E = *(*int32)(unsafe.Add(a, uint32(c)+16))
	S = *(*int32)(unsafe.Add(a, uint32(c)+84))
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(E+S-1))))
	if fl == 47 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = S + 1
	if S < 62 {
		bu = E
		goto G
	}
	T = S + 2
	s = c + 20
	if s == E {
		goto bf
	}
	dQ = 25542640
	if E == dQ {
		goto bg
	}
	if T == 0 {
		goto bh
	}
	m.StepsLeft = b - 1
	fo = Fn1064(m, E, T)
	a = m.M
	b = m.StepsLeft
	dR = fo
bi:
	U = dR
H:
	if U == 0 {
		goto bj
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	bu = U
G:
	fp = 47
	*(*uint16)(unsafe.Add(a, uint32(S+bu))) = uint16(fp)
	goto b
a2:
	B = cQ
	cT = cP
	goto a3
a4:
	m.StepsLeft = b - 1
	f = Fn1061(m, Q)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = f
	if f == 0 {
		goto bk
	}
	if (p^f)&3 != 0 {
		goto bl
	}
	if p&3 == 0 {
		q = p
		C = f
		goto q
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(cU)
	if cU == 0 {
		goto h
	}
	cV = f + 1
	a7 = c + 21
	if a7&3 == 0 {
		goto bm
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	*(*uint8)(unsafe.Add(a, uint32(cV))) = uint8(cW)
	if cW == 0 {
		goto h
	}
	cX = f + 2
	a8 = c + 22
	if a8&3 == 0 {
		goto bn
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	*(*uint8)(unsafe.Add(a, uint32(cX))) = uint8(cY)
	if cY == 0 {
		goto h
	}
	cZ = 3
	c0 = f + cZ
	a9 = c + 23
	if a9&cZ == 0 {
		goto bo
	}
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	*(*uint8)(unsafe.Add(a, uint32(c0))) = uint8(c1)
	if c1 == 0 {
		goto h
	}
	q = c + 24
	C = f + 4
q:
	am = *(*int32)(unsafe.Add(a, uint32(q)))
	c2 = -2139062144
	if (16843008-am|am)&c2 != c2 {
		bc = q
		ao = am
		ap = C
		goto I
	}
	c3 = q
	c4 = am
	ba = C
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ba))) = c4
	c5 = 4
	c6 = ba + c5
	bb = c3 + c5
	an = *(*int32)(unsafe.Add(a, uint32(bb)))
	c7 = -2139062144
	if (16843008-an|an)&c7 == c7 {
		c3 = bb
		c4 = an
		ba = c6
		goto bp
	}
	bc = bb
	ao = an
	ap = c6
I:
	*(*uint8)(unsafe.Add(a, uint32(ap))) = uint8(ao)
	if ao&255 == 0 {
		goto h
	}
	bd = bc + 1
	c8 = ap
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c9 = 1
	da = c8 + c9
	db = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	*(*uint8)(unsafe.Add(a, uint32(da))) = uint8(db)
	if db != 0 {
		bd = bd + c9
		c8 = da
		goto bq
	}
h:
	be = f
	goto D
bk:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto d
bl:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	bc = p
	ao = fh
	ap = f
	goto I
bm:
	q = a7
	C = cV
	goto q
bn:
	q = a8
	C = cX
	goto q
bo:
	q = a9
	C = c0
	goto q
a5:
	if Q == 0 {
		dd = dc
		goto a7
	}
	m.StepsLeft = b - 1
	fi = Fn1061(m, Q)
	a = m.M
	b = m.StepsLeft
	R = fi
	goto E
a6:
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
	R = 25542640
	goto E
a8:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto d
a9:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	bl = l2
	as = fk
	at = j
	goto F
ba:
	r = bf
	D = dg
	goto p
bb:
	r = bg
	D = dj
	goto p
bc:
	r = bi
	D = dl
	goto p
bf:
	m.StepsLeft = b - 1
	g = Fn1061(m, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = g
	if g == 0 {
		goto br
	}
	if (s^g)&3 != 0 {
		goto bs
	}
	if s&3 == 0 {
		t = s
		F = g
		goto r
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(dy)
	if dy == 0 {
		goto i
	}
	dz = g + 1
	bn = c + 21
	if bn&3 == 0 {
		goto bt
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(dA)
	if dA == 0 {
		goto i
	}
	dB = g + 2
	bo = c + 22
	if bo&3 == 0 {
		goto bu
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(bo))))
	*(*uint8)(unsafe.Add(a, uint32(dB))) = uint8(dC)
	if dC == 0 {
		goto i
	}
	dD = 3
	dE = g + dD
	bp = c + 23
	if bp&dD == 0 {
		goto bv
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bp))))
	*(*uint8)(unsafe.Add(a, uint32(dE))) = uint8(dF)
	if dF == 0 {
		goto i
	}
	t = c + 24
	F = g + 4
r:
	au = *(*int32)(unsafe.Add(a, uint32(t)))
	dG = -2139062144
	if (16843008-au|au)&dG != dG {
		bs = t
		aw = au
		ax = F
		goto J
	}
	dH = t
	dI = au
	bq = F
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bq))) = dI
	dJ = 4
	dK = bq + dJ
	br = dH + dJ
	av = *(*int32)(unsafe.Add(a, uint32(br)))
	dL = -2139062144
	if (16843008-av|av)&dL == dL {
		dH = br
		dI = av
		bq = dK
		goto bw
	}
	bs = br
	aw = av
	ax = dK
J:
	*(*uint8)(unsafe.Add(a, uint32(ax))) = uint8(aw)
	if aw&255 == 0 {
		goto i
	}
	bt = bs + 1
	dM = ax
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dN = 1
	dO = dM + dN
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	*(*uint8)(unsafe.Add(a, uint32(dO))) = uint8(dP)
	if dP != 0 {
		bt = bt + dN
		dM = dO
		goto bx
	}
i:
	bu = g
	goto G
br:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto b
bs:
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	bs = s
	aw = fm
	ax = g
	goto J
bt:
	t = bn
	F = dz
	goto r
bu:
	t = bo
	F = dB
	goto r
bv:
	t = bp
	F = dE
	goto r
bg:
	if T == 0 {
		dR = dQ
		goto bi
	}
	m.StepsLeft = b - 1
	fn = Fn1061(m, T)
	a = m.M
	b = m.StepsLeft
	U = fn
	goto H
bh:
	m.StepsLeft = b - 1
	Fn1062(m, E)
	a = m.M
	b = m.StepsLeft
	U = 25542640
	goto H
bj:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto b
an:
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	bC = G
	aB = fs
	aC = d
	goto w
ao:
	u = bx
	H = dW
	goto l
ap:
	u = by
	H = dY
	goto l
aq:
	u = bz
	H = d1
	goto l
at:
	I = ee
	eh = ed
	goto au
av:
	m.StepsLeft = b - 1
	h = Fn1061(m, W)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = h
	if h == 0 {
		goto by
	}
	if (v^h)&3 != 0 {
		goto bz
	}
	if v&3 == 0 {
		w = v
		J = h
		goto s
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(ei)
	if ei == 0 {
		goto j
	}
	ej = h + 1
	bF = c + 21
	if bF&3 == 0 {
		goto bA
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(bF))))
	*(*uint8)(unsafe.Add(a, uint32(ej))) = uint8(ek)
	if ek == 0 {
		goto j
	}
	el = h + 2
	bG = c + 22
	if bG&3 == 0 {
		goto bB
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(bG))))
	*(*uint8)(unsafe.Add(a, uint32(el))) = uint8(em)
	if em == 0 {
		goto j
	}
	en = 3
	eo = h + en
	bH = c + 23
	if bH&en == 0 {
		goto bC
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bH))))
	*(*uint8)(unsafe.Add(a, uint32(eo))) = uint8(ep)
	if ep == 0 {
		goto j
	}
	w = c + 24
	J = h + 4
s:
	aD = *(*int32)(unsafe.Add(a, uint32(w)))
	eq = -2139062144
	if (16843008-aD|aD)&eq != eq {
		bK = w
		aF = aD
		aG = J
		goto K
	}
	er = w
	es = aD
	bI = J
bD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bI))) = es
	et = 4
	eu = bI + et
	bJ = er + et
	aE = *(*int32)(unsafe.Add(a, uint32(bJ)))
	ev = -2139062144
	if (16843008-aE|aE)&ev == ev {
		er = bJ
		es = aE
		bI = eu
		goto bD
	}
	bK = bJ
	aF = aE
	aG = eu
K:
	*(*uint8)(unsafe.Add(a, uint32(aG))) = uint8(aF)
	if aF&255 == 0 {
		goto j
	}
	bL = bK + 1
	ew = aG
bE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ex = 1
	ey = ew + ex
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(bL))))
	*(*uint8)(unsafe.Add(a, uint32(ey))) = uint8(ez)
	if ez != 0 {
		bL = bL + ex
		ew = ey
		goto bE
	}
j:
	bM = h
	goto x
by:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto c
bz:
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	bK = v
	aF = ft
	aG = h
	goto K
bA:
	w = bF
	J = ej
	goto s
bB:
	w = bG
	J = el
	goto s
bC:
	w = bH
	J = eo
	goto s
aw:
	if W == 0 {
		eB = eA
		goto ay
	}
	m.StepsLeft = b - 1
	fu = Fn1061(m, W)
	a = m.M
	b = m.StepsLeft
	X = fu
	goto y
ax:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	X = 25542640
	goto y
az:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto c
aA:
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	bT = d
	aJ = fw
	aK = k
	goto z
aB:
	x = bN
	K = eE
	goto m
aC:
	x = bO
	K = eH
	goto m
aD:
	x = bQ
	K = eJ
	goto m
aG:
	Y = eX
	bV = eW
	goto aH
aI:
	m.StepsLeft = b - 1
	bX = Fn1061(m, bW)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bX
	if bX != 0 {
		m.StepsLeft = b - 1
		fA = Fn1016(m, bX, e1)
		a = m.M
		b = m.StepsLeft
		bY = fA
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto b
aJ:
	m.StepsLeft = b - 1
	fB = Fn1061(m, bW)
	a = m.M
	b = m.StepsLeft
	aL = fB
	goto aK
aL:
	*(*int32)(unsafe.Add(a, uint32(l8))) = 7
	goto b
aM:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+84))
	bZ = fF
	goto aN
aO:
	base.MemoryFill(m, e2+bZ, int32(0), e3)
	goto aP
aS:
	fK = *(*int32)(unsafe.Add(a, uint32(b0)+28))
	fL = int32(*(*uint16)(unsafe.Add(a, uint32(fK+Z<<1))))
	aa = fL
	goto n
aQ:
	if Z == 0 {
		goto B
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b0)+24))
	fJ = int32(*(*uint16)(unsafe.Add(a, uint32(fI+Z<<2))))
	aa = fJ
	goto n
aR:
	if Z == 0 {
		goto B
	}
	fG = *(*int32)(unsafe.Add(a, uint32(b0)+24))
	fH = *(*int32)(unsafe.Add(a, uint32(fG+Z<<2)))
	aa = fH
	goto n
}
func Fn9215(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var a2, b, a3, p, q, r, K, Y, a4, L, s, Z, t, a5, a6, aa int32
	var u, ab, v, a7, a8, ac, ad, a9, N, w, ae, x, ba, bb, af, y int32
	var ag, z, bc, bd, ah, ai, aj, O, ak, be, al, am, bf, an, k, P int32
	var Q, ao, ap, aq, ar, bg, as, A, R, S, T, i, U, at, au, bh int32
	var d, V, e, B, C, j, bi, l, av, aw, ax, ay, az, bj, bk, n int32
	var D, bl, bm, aA, E, F, f, o, G, bn, aB, H, I, aC, aD, aE int32
	var aF, aG, g, aH, aI, aJ, aK, bo, bp, W, J, aL, bq, aM, aN, X int32
	var aO, aP, aQ, br, bs, aR, aS, bt, bu, bv, aT, bw, aU, bx, aV, by int32
	var bz, aW, bA, aX, bB, aY, bC, bD, aZ, bE, a0, bF, a1 int32
	var h int64
	_, _, _, _, _, _ = a5, ba, bg, bo, br, bt
	a2 = m.G0
	b = a2 - 208
	m.G0 = b
	a3 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+148)) = uint16(a3)
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 25837860
	p = l2 + 16
	q = l2 + 6
	r = l2 + 8
	K = l2 + 4
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if Y&1 != 0 {
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	L = base.I32_extend16_s(Y)
	if L < 0 {
		goto h
	}
	s = L >> 5
i:
	Z = s & (s >> 31)
	t = s - Z
	a5 = base.B2i32(t < 12)
	if t < 12 {
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(p)))
	if L&2 != 0 {
		goto j
	}
	aa = a6
k:
	u = Z<<1 + aa
	if u != 25867568 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25867568
	ai = 1
	aj = -12
	O = 12
n:
	ak = 0
	be = *(*int32)(unsafe.Add(a, uint32(p)))
	al = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if al&2 != 0 {
		goto o
	}
	am = be
p:
	bf = *(*int32)(unsafe.Add(a, uint32(r)))
	an = base.I32_extend16_s(al)
	if an < 0 {
		goto q
	}
	k = an >> 5
r:
	if O < k {
		goto s
	}
	P = k
t:
	Q = k + aj
	ao = k - P
	if Q < ao {
		goto u
	}
	ap = ao
v:
	aq = 0
	if aq <= Q {
		goto w
	}
	ar = aq
x:
	m.StepsLeft = c - 1
	bg = Fn8759(m, b+144, ak, ak, am, P, ar)
	a = m.M
	c = m.StepsLeft
	as = ai
	A = b + 150
	R = b + 160
	S = b + 152
	T = b + 148
y:
	i = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(i)
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = h
	U = int32(*(*int16)(unsafe.Add(a, uint32(T))))
	at = U & 2
	au = *(*int32)(unsafe.Add(a, uint32(R)))
	bh = *(*int32)(unsafe.Add(a, uint32(S)))
	if U < i {
		goto z
	}
	d = U >> 5
A:
	if d <= 0 {
		H = i
		I = i
		goto b
	}
	if at != 0 {
		goto B
	}
	V = au
C:
	e = i
	B = 0
	C = i
	j = 0
D:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(e) < uint32(d) {
		goto E
	}
	l = 65535
F:
	av = 65535
	aw = l & av
	ax = j & av
	ay = 0
	if base.B2i32(aw == ax)|base.B2i32(C <= ay) == ay {
		goto G
	}
	n = C
H:
	if aw == 39 {
		goto I
	}
	if B != 0 {
		E = e
		F = 1
		f = n
		o = j
		goto c
	}
	bm = base.B2i32(uint32((l&65503-65)&65535) < 26)
	if uint32((l&65503-65)&65535) < 26 {
		goto J
	}
	aA = j
K:
	E = e
	F = 0
	f = bm + n
	o = aA
c:
	G = E + 1
	if G < d {
		e = G
		B = F
		C = f
		j = o
		goto D
	}
	if f <= 0 {
		H = G
		I = f
		goto b
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(o&65535+b+15))))
	if bn != 0 {
		goto L
	}
	aB = 0
M:
	H = G
	I = aB
b:
	aC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(aC)
	aD = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = aD
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(aC)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aD
	aE = 0
	if at != 0 {
		goto N
	}
	aF = au
O:
	aG = d >> 31 & d
	g = H - I
	aH = d - aG
	if g < aH {
		goto P
	}
	aI = aH
Q:
	aJ = 0
	if aJ <= g {
		goto R
	}
	aK = aJ
S:
	m.StepsLeft = c - 1
	bo = Fn8759(m, b+80, aE, aE, aF, aG, aK)
	a = m.M
	c = m.StepsLeft
	bp = *(*int32)(unsafe.Add(a, uint32(S)))
	W = int32(*(*int16)(unsafe.Add(a, uint32(T))))
	if W < 0 {
		goto T
	}
	J = W >> 5
U:
	if g < J {
		goto V
	}
W:
	if int32(base.Ui32(int32(7847))>>(uint(l1)%32))&1 != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if bu&4 == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aT = bv - 4
	bw = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = bw - 1
	*(*int32)(unsafe.Add(a, uint32(aT))) = aU
	if aU != 0 {
		goto d
	}
	bx = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aV = bx - 4
	if aV == 25542640 {
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, aV)
	a = m.M
	c = m.StepsLeft
d:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	by = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if by&4 == 0 {
		goto e
	}
	bz = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aW = bz - 4
	bA = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = bA - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	if aX != 0 {
		goto e
	}
	bB = *(*int32)(unsafe.Add(a, uint32(b)+96))
	aY = bB - 4
	if aY == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, aY)
	a = m.M
	c = m.StepsLeft
e:
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 25837860
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(b)+148)))
	if bC&4 == 0 {
		goto f
	}
	bD = *(*int32)(unsafe.Add(a, uint32(b)+160))
	aZ = bD - 4
	bE = *(*int32)(unsafe.Add(a, uint32(aZ)))
	a0 = bE - 1
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	if a0 != 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(b)+160))
	a1 = bF - 4
	if a1 == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, a1)
	a = m.M
	c = m.StepsLeft
f:
	m.G0 = b + 208
	m.StepsLeft = c
	return
g:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25867600
	as = l3
	A = q
	R = p
	S = r
	T = K
	goto y
a:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = 25867568
	ad = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if ad&1 != 0 {
		goto g
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(r)))
	N = base.I32_extend16_s(ad)
	if N < 0 {
		goto Z
	}
	w = N >> 5
aa:
	ae = w & (w >> 31)
	x = w - ae
	ba = base.B2i32(x < 14)
	if x < 14 {
		goto g
	}
	bb = *(*int32)(unsafe.Add(a, uint32(p)))
	if N&2 != 0 {
		goto ab
	}
	af = bb
ac:
	y = ae<<1 + af
	if y != 25867600 {
		goto ad
	}
ae:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 25867600
	ai = 0
	aj = -14
	O = 14
	goto n
h:
	s = a4
	goto i
j:
	aa = q
	goto k
l:
	if t < 12 {
		goto af
	}
	ab = 12
ag:
	v = 0
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(v+u))))
	a8 = int32(*(*uint16)(unsafe.Add(a, uint32(v)+uint32(_consts[70]))))
	if a7 != a8 {
		goto a
	}
	ac = v + 2
	if uint32(u+ac) < uint32(u+ab<<1) {
		v = ac
		goto ah
	}
	goto m
af:
	ab = t
	goto ag
Z:
	w = a9
	goto aa
ab:
	af = q
	goto ac
ad:
	if x < 14 {
		goto ai
	}
	ag = 14
aj:
	z = 0
ak:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bc = int32(*(*uint16)(unsafe.Add(a, uint32(z+y))))
	bd = int32(*(*uint16)(unsafe.Add(a, uint32(z)+uint32(_consts[71]))))
	if bc != bd {
		goto g
	}
	ah = z + 2
	if uint32(y+ah) < uint32(y+ag<<1) {
		z = ah
		goto ak
	}
	goto ae
ai:
	ag = x
	goto aj
o:
	am = q
	goto p
q:
	k = bf
	goto r
s:
	P = O
	goto t
u:
	ap = Q
	goto v
w:
	ar = ap
	goto x
z:
	d = bh
	goto A
B:
	V = A
	goto C
E:
	bi = int32(*(*uint16)(unsafe.Add(a, uint32(V+e<<1))))
	l = bi
	goto F
G:
	az = b + ax + 15
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(az))))
	if bj != 0 {
		H = e
		I = C
		goto b
	}
	bk = 1
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(bk)
	n = 0
	goto H
I:
	D = e + 1
	if base.B2i32(d <= D)|base.B2i32(uint32(d) <= uint32(D)) != 0 {
		goto al
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(V+D<<1))))
	if bl == 39 {
		E = D
		F = B
		f = n
		o = j
		goto c
	}
al:
	E = e
	F = base.B2i32(B == 0)
	f = n
	o = j
	goto c
J:
	aA = l
	goto K
L:
	aB = f
	goto M
N:
	aF = A
	goto O
P:
	aI = g
	goto Q
R:
	aK = aI
	goto S
T:
	J = bp
	goto U
V:
	aL = 0
	bq = *(*int32)(unsafe.Add(a, uint32(R)))
	if W&2 != 0 {
		goto am
	}
	aM = bq
an:
	aN = 0
	if aN < g {
		goto ao
	}
	X = aN
ap:
	aO = J - g
	aP = J - X
	if aO < aP {
		goto aq
	}
	aQ = aP
ar:
	m.StepsLeft = c - 1
	br = Fn8759(m, b+16, aL, aL, aM, X, aQ)
	a = m.M
	c = m.StepsLeft
	goto W
am:
	aM = A
	goto an
ao:
	X = g
	goto ap
aq:
	aQ = aO
	goto ar
X:
	bs = *(*int32)(unsafe.Add(a, uint32(l1<<2)+uint32(_consts[72])))
	aR = 0
	m.StepsLeft = c - 1
	aS = Fn8750(m, l0+bs*132+192, b+80, aR)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	bt = Fn8750(m, aS - -64, b+16, aR)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(aS)+128)) = uint8(as)
	goto Y
}
