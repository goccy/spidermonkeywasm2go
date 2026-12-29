//go:build !arm64 && !amd64

package p107

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p106"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn213(m *base.Module, l0 float64) float64 {
	b := m.StepsLeft
	var x, y, L int64
	var j, M, e, N, q, O, z, P, Q, R, S, T, r, A, U, V int32
	var k, W, s, X, Y, Z, aa, ab, B, ac, f, C, D, l, ad, g int32
	var aD, E, ae, af, ag, ah, ai, t, aj, n, u, h, o, F, G, v int32
	var ak, al, am, an, H, ao, i, ap, I, aq, ar, as, J, w, at int32
	var au, a, av, aw, ax, d, ay, p, az, c, aA, K, aB, aC float64
	_ = aD
	x = base.I64_reinterpret_f64(l0)
	j = base.I32_wrap_i64(int64(uint64(x)>>32)) & 2147483647
	if uint32(j) <= 1072693247 {
		goto f
	}
	if base.I32_wrap_i64(x)|(j-1072693248) != 0 {
		goto g
	}
	m.StepsLeft = b
	return base.F64_add(base.F64_mul(l0, float64(1.5707963267948966)), float64(7.52316384526264e-37))
f:
	if 1071644672 <= uint32(j) {
		goto h
	}
	if uint32(j+-1048576) < 1044381696 {
		aC = l0
		goto a
	}
	c = base.F64_mul(l0, l0)
	m.StepsLeft = b
	return base.F64_add(l0, base.F64_mul(l0, base.F64_div(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, base.F64_add(base.F64_mul(c, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))))
a:
	m.StepsLeft = b
	return aC
b:
	if x < 0 {
		goto i
	}
	aB = K
j:
	aC = aB
	goto a
k:
	aA = base.F64_add(d, base.F64_mul(av, d))
	K = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(aA, aA), float64(-6.123233995736766e-17)))
	goto b
h:
	au = float64(1)
	a = base.F64_mul(base.F64_sub(au, base.F64_abs(l0)), float64(0.5))
	av = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), au))
	M = 0
	y = base.I64_reinterpret_f64(a)
	L = int64(uint64(y) >> 32)
	e = base.I32_wrap_i64(L)
	N = 2146435072
	if e&N == N {
		goto l
	}
	q = base.I32_wrap_i64(y)
	if e <= 0 {
		goto m
	}
n:
	O = e >> 20
	if O == 0 {
		goto o
	}
	W = e
	s = q
	X = O
p:
	Y = W&1048575 | 1048576
	Z = X - 1023
	if Z&1 != 0 {
		goto q
	}
	ab = Y
	B = s
r:
	ac = 1
	f = ab<<(uint(ac)%32) | int32(uint32(B)>>31)
	C = B << (uint(ac) % 32)
	D = 0
	l = 2097152
	ad = M
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = D + l
	aD = base.B2i32(f < g)
	if f < g {
		goto t
	}
	E = g + l
u:
	if f < g {
		goto v
	}
	ae = g
w:
	af = 1
	ag = (f-ae)<<(uint(af)%32) | int32(uint32(C)>>31)
	ah = C << (uint(af) % 32)
	if f < g {
		goto x
	}
	ai = l
y:
	t = ai + ad
	aj = int32(uint32(l) >> 1)
	if aj != 0 {
		f = ag
		C = ah
		D = E
		l = aj
		ad = t
		goto s
	}
	n = ag
	u = ah
	h = E
	o = -2147483648
	F = 0
	G = M
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	v = o + G
	ak = base.B2i32(uint32(u) < uint32(v))
	if (ak|base.B2i32(n != h))&base.B2i32(n <= h) == 0 {
		goto A
	}
	an = n
	H = u
	ao = h
	i = F
	ap = G
B:
	I = 1
	aq = an<<(uint(I)%32) | int32(uint32(H)>>31)
	ar = H << (uint(I) % 32)
	as = int32(uint32(o) >> (uint(I) % 32))
	if as != 0 {
		n = aq
		u = ar
		h = ao
		o = as
		F = i
		G = ap
		goto z
	}
	if aq|ar == 0 {
		J = i
		w = t
		goto c
	}
	if i == -1 {
		goto C
	}
	J = i&1 + i
	w = t
c:
	at = 1
	d = base.F64_reinterpret_i64(base.I64_extend_i32_u(w<<31|int32(uint32(J)>>(uint(at)%32))) | base.I64_extend_i32_u(Z<<19&-1048576+w>>(uint(at)%32)+1071644672)<<32)
d:
	if 1072640818 < uint32(j) {
		goto k
	}
	ay = float64(0.7853981633974483)
	p = base.F64_reinterpret_i64(base.I64_reinterpret_f64(d) & -4294967296)
	az = base.F64_div(base.F64_sub(a, base.F64_mul(p, p)), base.F64_add(d, p))
	K = base.F64_add(base.F64_add(base.F64_sub(ay, base.F64_add(p, p)), base.F64_sub(base.F64_sub(float64(6.123233995736766e-17), base.F64_add(az, az)), base.F64_mul(av, base.F64_add(d, d)))), ay)
	goto b
l:
	d = base.F64_add(a, base.F64_mul(a, a))
	goto d
e:
	d = ax
	goto d
D:
	aw = base.F64_sub(a, a)
	ax = base.F64_div(aw, aw)
	goto e
m:
	if e&2147483647|q == 0 {
		ax = a
		goto e
	}
	if y < 0 {
		goto D
	}
	goto n
o:
	if L == 0 {
		goto E
	}
	r = e
	A = q
	U = 1
F:
	V = 0
	if uint32(r) < 1048576 {
		goto G
	}
	k = V
H:
	W = int32(int64(int32(uint32(A)>>(uint(V-k)%32))) | int64(r<<(uint(k)%32)))
	s = A << (uint(k) % 32)
	X = U - k
	goto p
E:
	z = q
	P = 21
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = 21
	R = P - Q
	S = z << (uint(Q) % 32)
	T = int32(uint32(z) >> 11)
	if T == 0 {
		z = S
		P = R
		goto I
	}
	r = T
	A = S
	U = R - 20
	goto F
G:
	k = 20 - (base.I32_clz(r) ^ 31)
	goto H
q:
	aa = 1
	ab = Y<<(uint(aa)%32) | int32(uint32(s)>>31)
	B = s << (uint(aa) % 32)
	goto r
t:
	E = D
	goto u
v:
	ae = 0
	goto w
x:
	ai = 0
	goto y
A:
	al = 0
	am = o + v
	an = n - h - ak
	H = u - v
	ao = h + base.B2i32(v < al)&base.B2i32(al <= am)
	i = o + F
	ap = am
	goto B
C:
	J = 0
	w = t + 1
	goto c
i:
	aB = base.F64_neg(K)
	goto j
g:
	m.StepsLeft = b
	return base.F64_div(float64(0), base.F64_sub(l0, l0))
}
func Fn231(m *base.Module, l0 int64, l1 int64, l2 int32) int64 {
	d := m.StepsLeft
	a := m.M
	var ch, hj, e, ci, b, c, g, hk, S, T, U, h, V, I, cj, W int32
	var ck, a7, a8, X, cl, i, Y, hl, j, cm, hm, Z, aa, ab, k, ac int32
	var J, cn, ad, co, a9, ba, ae, cp, l, af, hn, n, cq, ho, ag, ah int32
	var ai, o, aj, K, cr, ak, cs, bb, bc, al, ct, p, am, hp, q, cu int32
	var hq, an, ao, ap, r, aq, L, cv, ar, cw, bd, be, as, cx, s, at int32
	var hr, t, cy, hs, au, av, aw, u, ax, N, cz, ay, cA, bf, bg, az int32
	var cB, v, aA, ht, w, cC, hu, aB, aC, aD, x, aE, O, cD, aF, cE int32
	var bh, bi, aG, cF, y, aH, hv, z, cG, hw, aI, aJ, aK, A, aL, P int32
	var cH, aM, cI, bj, bk, aN, cJ, B, aO, hx, C, cK, hy, aP, aQ, aR int32
	var D, aS, Q, cL, aT, cM, bl, bm, aU, cN, E, aV, hz, F, cO, hA int32
	var aW, aX, aY, G, aZ, R, cP, a0, cQ, bn, bo, a1, cR, H, a2 int32
	var cS, hB, bp, hC, bq, hD, hE, cT, br, hF, cU, hG, cV, cW, hH, cX int64
	var cY, cZ, c0, c1, c2, hI, hJ, hK, hL, bs, c3, c4, c5, c6, c7, c8 int64
	var c9, da, db, dc, dd, de, df, dg, dh, di, hM, bt, hN, bu, hO, dj int64
	var hP, bv, hQ, bw, hR, hS, dk, bx, hT, dl, hU, dm, dn, hV, do, dp int64
	var dq, dr, ds, dt, hW, hX, hY, hZ, by, du, dv, dw, dx, dy, dz, dA int64
	var dB, dC, dD, dE, dF, dG, dH, dI, dJ, h0, bz, h1, bA, h2, dK, h3 int64
	var bB, h4, bC, h5, h6, dL, bD, h7, dM, h8, dN, dO, h9, dP, dQ, dR int64
	var dS, dT, dU, ia, ib, ic, id, bE, dV, dW, dX, dY, dZ, d0, d1, d2 int64
	var d3, d4, d5, d6, d7, d8, d9, ea, ie, bF, ig, bG, ih, eb, ii, bH int64
	var ij, bI, ik, il, ec, bJ, im, ed, in, ee, ef, io, eg, eh, ei, ej int64
	var ek, el, ip, iq, ir, is, bK, em, en, eo, ep, eq, er, es, et, eu int64
	var ev, ew, ex, ey, ez, eA, eB, it, bL, iu, bM, iv, eC, iw, bN, ix int64
	var bO, iy, iz, eD, bP, iA, eE, iB, eF, eG, iC, eH, eI, eJ, eK, eL int64
	var eM, iD, iE, iF, iG, bQ, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW int64
	var eX, eY, eZ, e0, e1, e2, iH, bR, iI, bS, iJ, e3, iK, bT, iL, bU int64
	var iM, iN, e4, bV, iO, e5, iP, e6, e7, iQ, e8, e9, fa, fb, fc, fd int64
	var iR, iS, iT, iU, bW, fe, ff, fg, fh, fi, fj, fk, fl, fm, fn, fo int64
	var fp, fq, fr, fs, ft, iV, bX, iW, bY, iX, fu, iY, bZ, iZ, b0, i0 int64
	var i1, fv, b1, i2, fw, i3, fx, fy, i4, fz, fA, fB, fC, fD, fE, i5 int64
	var i6, i7, i8, b2, fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ int64
	var fR, fS, fT, fU, i9, b3, ja, b4, jb, fV, jc, b5, jd, b6, je, jf int64
	var fW, b7, jg, fX, jh, fY, fZ, ji, f0, f1, f2, f3, f4, f5, jj, jk int64
	var jl, jm, b8, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh, gi int64
	var gj, gk, gl, jn, b9, jo, ca, jp, gm, jq, cb, jr, cc, js, jt, gn int64
	var cd, ju, gp, jv, gq, gr, jw, gs, gt, gu, gv, gw, gx, jx, jy, jz int64
	var jA, ce, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL int64
	var gM, gN, jB, cf, jC, cg, jD, gO, jE, gP, jF, jG, jH, jI, gQ, gR int64
	var a3, gS, gT, a4, gU, f, gV, gW, a5, gX, gY, gZ, g0, a6, g1, g2 int64
	var g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, hd, he, hf, hg, hh, hi int64
	ch = 0
	cS = 0
	hj = m.G0
	e = hj - 80
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(e)+56)) = cS
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = cS
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = l1
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = l1 ^ 8387220255154660723
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = l1 ^ 7237128888997146477
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = l0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = l0 ^ 7816392313619706465
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = l0 ^ 8317987319222330741
	ci = 8
	*(*int32)(unsafe.Add(a, uint32(e)+76)) = ci
	b = e + ci
	c = e + 76
	g = 4
	hk = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hk + g
	S = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if S == ch {
		I = ch
		goto a
	}
	T = 8 - S
	if uint32(T) < uint32(g) {
		goto j
	}
	U = g
k:
	if uint32(U) < 4 {
		goto l
	}
	hB = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	h = 4
	bp = hB
m:
	if uint32(h|1) < uint32(U) {
		goto n
	}
	bq = bp
	V = h
o:
	hD = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(V) < uint32(U) {
		goto p
	}
	cT = bq
q:
	br = hD | cT<<(uint(base.I64_extend_i32_u(S<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = br
	if uint32(T) <= uint32(g) {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = g + S
s:
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(hl)
	j = 1
	cm = 0
	hm = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hm + j
	Z = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if Z == cm {
		J = cm
		goto b
	}
	aa = 8 - Z
	if uint32(aa) < uint32(j) {
		goto t
	}
	ab = j
u:
	if uint32(ab) < 4 {
		goto v
	}
	hP = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	k = 4
	bv = hP
w:
	if uint32(k|1) < uint32(ab) {
		goto x
	}
	bw = bv
	ac = k
y:
	hR = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(ac) < uint32(ab) {
		goto z
	}
	dk = bw
A:
	bx = hR | dk<<(uint(base.I64_extend_i32_u(Z<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bx
	if uint32(aa) <= uint32(j) {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = j + Z
C:
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+1)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(hn)
	n = 1
	cq = 0
	ho = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = ho + n
	ag = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if ag == cq {
		K = cq
		goto c
	}
	ah = 8 - ag
	if uint32(ah) < uint32(n) {
		goto D
	}
	ai = n
E:
	if uint32(ai) < 4 {
		goto F
	}
	h3 = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	o = 4
	bB = h3
G:
	if uint32(o|1) < uint32(ai) {
		goto H
	}
	bC = bB
	aj = o
I:
	h5 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(aj) < uint32(ai) {
		goto J
	}
	dL = bC
K:
	bD = h5 | dL<<(uint(base.I64_extend_i32_u(ag<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bD
	if uint32(ah) <= uint32(n) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = n + ag
M:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+2)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(hp)
	q = 1
	cu = 0
	hq = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hq + q
	an = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if an == cu {
		L = cu
		goto d
	}
	ao = 8 - an
	if uint32(ao) < uint32(q) {
		goto N
	}
	ap = q
O:
	if uint32(ap) < 4 {
		goto P
	}
	ii = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	r = 4
	bH = ii
Q:
	if uint32(r|1) < uint32(ap) {
		goto R
	}
	bI = bH
	aq = r
S:
	ik = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(aq) < uint32(ap) {
		goto T
	}
	ec = bI
U:
	bJ = ik | ec<<(uint(base.I64_extend_i32_u(an<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bJ
	if uint32(ao) <= uint32(q) {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = q + an
W:
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+3)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(hr)
	t = 1
	cy = 0
	hs = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hs + t
	au = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if au == cy {
		N = cy
		goto e
	}
	av = 8 - au
	if uint32(av) < uint32(t) {
		goto X
	}
	aw = t
Y:
	if uint32(aw) < 4 {
		goto Z
	}
	iw = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	u = 4
	bN = iw
aa:
	if uint32(u|1) < uint32(aw) {
		goto ab
	}
	bO = bN
	ax = u
ac:
	iy = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(ax) < uint32(aw) {
		goto ad
	}
	eD = bO
ae:
	bP = iy | eD<<(uint(base.I64_extend_i32_u(au<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bP
	if uint32(av) <= uint32(t) {
		goto af
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = t + au
ag:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(ht)
	w = 1
	cC = 0
	hu = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hu + w
	aB = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aB == cC {
		O = cC
		goto f
	}
	aC = 8 - aB
	if uint32(aC) < uint32(w) {
		goto ah
	}
	aD = w
ai:
	if uint32(aD) < 4 {
		goto aj
	}
	iK = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	x = 4
	bT = iK
ak:
	if uint32(x|1) < uint32(aD) {
		goto al
	}
	bU = bT
	aE = x
am:
	iM = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(aE) < uint32(aD) {
		goto an
	}
	e4 = bU
ao:
	bV = iM | e4<<(uint(base.I64_extend_i32_u(aB<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = bV
	if uint32(aC) <= uint32(w) {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = w + aB
aq:
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+5)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(hv)
	z = 1
	cG = 0
	hw = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hw + z
	aI = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aI == cG {
		P = cG
		goto g
	}
	aJ = 8 - aI
	if uint32(aJ) < uint32(z) {
		goto ar
	}
	aK = z
as:
	if uint32(aK) < 4 {
		goto at
	}
	iY = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	A = 4
	bZ = iY
au:
	if uint32(A|1) < uint32(aK) {
		goto av
	}
	b0 = bZ
	aL = A
aw:
	i0 = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(aL) < uint32(aK) {
		goto ax
	}
	fv = b0
ay:
	b1 = i0 | fv<<(uint(base.I64_extend_i32_u(aI<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b1
	if uint32(aJ) <= uint32(z) {
		goto az
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = z + aI
aA:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+6)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(hx)
	C = 1
	cK = 0
	hy = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hy + C
	aP = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aP == cK {
		Q = cK
		goto h
	}
	aQ = 8 - aP
	if uint32(aQ) < uint32(C) {
		goto aB
	}
	aR = C
aC:
	if uint32(aR) < 4 {
		goto aD
	}
	jc = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	D = 4
	b5 = jc
aE:
	if uint32(D|1) < uint32(aR) {
		goto aF
	}
	b6 = b5
	aS = D
aG:
	je = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(aS) < uint32(aR) {
		goto aH
	}
	fW = b6
aI:
	b7 = je | fW<<(uint(base.I64_extend_i32_u(aP<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = b7
	if uint32(aQ) <= uint32(C) {
		goto aJ
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = C + aP
aK:
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+7)))
	*(*uint8)(unsafe.Add(a, uint32(e)+76)) = uint8(hz)
	F = 1
	cO = 0
	hA = *(*int32)(unsafe.Add(a, uint32(b)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = hA + F
	aW = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if aW == cO {
		R = cO
		goto i
	}
	aX = 8 - aW
	if uint32(aX) < uint32(F) {
		goto aL
	}
	aY = F
aM:
	if uint32(aY) < 4 {
		goto aN
	}
	jq = int64(*(*uint32)(unsafe.Add(a, uint32(c))))
	G = 4
	cb = jq
aO:
	if uint32(G|1) < uint32(aY) {
		goto aP
	}
	cc = cb
	aZ = G
aQ:
	js = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if uint32(aZ) < uint32(aY) {
		goto aR
	}
	gn = cc
aS:
	cd = js | gn<<(uint(base.I64_extend_i32_u(aW<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cd
	if uint32(aX) <= uint32(F) {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = F + aW
aU:
	jE = *(*int64)(unsafe.Add(a, uint32(e)+8))
	gP = *(*int64)(unsafe.Add(a, uint32(e)+24))
	jF = int64(*(*uint32)(unsafe.Add(a, uint32(e)+64)))
	jG = *(*int64)(unsafe.Add(a, uint32(e)+56))
	jH = *(*int64)(unsafe.Add(a, uint32(e)+32))
	jI = *(*int64)(unsafe.Add(a, uint32(e)+16))
	m.G0 = e + 80
	gQ = jG | jF<<56
	gR = jH ^ gQ
	a3 = 16
	gS = gR + jI
	gT = base.I64_rotl(gR, a3) ^ gS
	a4 = 21
	gU = gP + jE
	f = 32
	gV = gT + base.I64_rotl(gU, f)
	gW = base.I64_rotl(gT, a4) ^ gV
	a5 = 13
	gX = base.I64_rotl(gP, a5) ^ gU
	gY = gS + gX
	gZ = gW + (base.I64_rotl(gY, f) ^ 255)
	g0 = base.I64_rotl(gW, a3) ^ gZ
	a6 = 17
	g1 = gY ^ base.I64_rotl(gX, a6)
	g2 = g1 + (gV ^ gQ)
	g3 = g0 + base.I64_rotl(g2, f)
	g4 = base.I64_rotl(g0, a4) ^ g3
	g5 = g2 ^ base.I64_rotl(g1, a5)
	g6 = g5 + gZ
	g7 = g4 + base.I64_rotl(g6, f)
	g8 = base.I64_rotl(g4, a3) ^ g7
	g9 = g6 ^ base.I64_rotl(g5, a6)
	ha = g9 + g3
	hb = g8 + base.I64_rotl(ha, f)
	hc = base.I64_rotl(g8, a4) ^ hb
	hd = base.I64_rotl(g9, a5) ^ ha
	he = hd + g7
	hf = hc + base.I64_rotl(he, f)
	hg = base.I64_rotl(hd, a6) ^ he
	hh = base.I64_rotl(hg, a5) ^ (hg + hb)
	hi = hh + hf
	m.StepsLeft = d
	return base.I64_rotl(base.I64_rotl(hc, a3)^hf, a4) ^ base.I64_rotl(hh, a6) ^ base.I64_rotl(hi, f) ^ hi
a:
	cj = g - I
	W = cj & 7
	ck = cj & -8
	if uint32(I) < uint32(ck) {
		goto aV
	}
	X = I
aW:
	cl = 4
	if uint32(W) < uint32(cl) {
		goto aX
	}
	hM = int64(*(*uint32)(unsafe.Add(a, uint32(c+X))))
	i = cl
	bt = hM
aY:
	if uint32(i|1) < uint32(W) {
		goto aZ
	}
	Y = i
	bu = bt
a0:
	if uint32(Y) < uint32(W) {
		goto a1
	}
	dj = bu
a2:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dj
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = W
	goto s
j:
	U = T
	goto k
l:
	h = 0
	bp = 0
	goto m
n:
	hC = int64(*(*uint16)(unsafe.Add(a, uint32(c+h))))
	bq = hC<<(uint(base.I64_extend_i32_u(h<<3))%64) | bp
	V = h | 2
	goto o
p:
	hE = int64(*(*uint8)(unsafe.Add(a, uint32(c+V))))
	cT = hE<<(uint(base.I64_extend_i32_u(V<<3))%64) | bq
	goto q
r:
	hF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	cU = hF ^ br
	hG = *(*int64)(unsafe.Add(a, uint32(b)+8))
	cV = cU + hG
	cW = *(*int64)(unsafe.Add(a, uint32(b)+16))
	hH = *(*int64)(unsafe.Add(a, uint32(b)))
	cX = cW + hH
	cY = base.I64_rotl(cW, int64(13)) ^ cX
	cZ = cV + cY
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = cZ ^ base.I64_rotl(cY, int64(17))
	c0 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(cZ, c0)
	c1 = cV ^ base.I64_rotl(cU, int64(16))
	c2 = c1 + base.I64_rotl(cX, c0)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(c1, int64(21)) ^ c2
	*(*int64)(unsafe.Add(a, uint32(b))) = br ^ c2
	I = T
	goto a
aV:
	hI = *(*int64)(unsafe.Add(a, uint32(b)+8))
	hJ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	hK = *(*int64)(unsafe.Add(a, uint32(b)+24))
	hL = *(*int64)(unsafe.Add(a, uint32(b)))
	bs = hJ
	c3 = hI
	c4 = hL
	c5 = hK
	a7 = I
a3:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(c+a7)))
	c7 = c6 ^ c5
	c8 = c3 + c7
	c9 = bs + c4
	da = c9 ^ base.I64_rotl(bs, int64(13))
	db = c8 + da
	dc = db ^ base.I64_rotl(da, int64(17))
	dd = c8 ^ base.I64_rotl(c7, int64(16))
	de = 32
	df = dd + base.I64_rotl(c9, de)
	dg = base.I64_rotl(dd, int64(21)) ^ df
	dh = base.I64_rotl(db, de)
	di = df ^ c6
	a8 = a7 + 8
	if uint32(a8) < uint32(ck) {
		bs = dc
		c3 = dh
		c4 = di
		c5 = dg
		a7 = a8
		goto a3
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dc
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dg
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dh
	*(*int64)(unsafe.Add(a, uint32(b))) = di
	X = a8
	goto aW
aX:
	i = 0
	bt = 0
	goto aY
aZ:
	hN = int64(*(*uint16)(unsafe.Add(a, uint32(c+X+i))))
	Y = i | 2
	bu = hN<<(uint(base.I64_extend_i32_u(i<<3))%64) | bt
	goto a0
a1:
	hO = int64(*(*uint8)(unsafe.Add(a, uint32(c+(Y+X)))))
	dj = hO<<(uint(base.I64_extend_i32_u(Y<<3))%64) | bu
	goto a2
b:
	cn = j - J
	ad = cn & 7
	co = cn & -8
	if uint32(J) < uint32(co) {
		goto a4
	}
	ae = J
a5:
	cp = 4
	if uint32(ad) < uint32(cp) {
		goto a6
	}
	h0 = int64(*(*uint32)(unsafe.Add(a, uint32(c+ae))))
	l = cp
	bz = h0
a7:
	if uint32(l|1) < uint32(ad) {
		goto a8
	}
	af = l
	bA = bz
a9:
	if uint32(af) < uint32(ad) {
		goto ba
	}
	dK = bA
bb:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = dK
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ad
	goto C
t:
	ab = aa
	goto u
v:
	k = 0
	bv = 0
	goto w
x:
	hQ = int64(*(*uint16)(unsafe.Add(a, uint32(c+k))))
	bw = hQ<<(uint(base.I64_extend_i32_u(k<<3))%64) | bv
	ac = k | 2
	goto y
z:
	hS = int64(*(*uint8)(unsafe.Add(a, uint32(c+ac))))
	dk = hS<<(uint(base.I64_extend_i32_u(ac<<3))%64) | bw
	goto A
B:
	hT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dl = hT ^ bx
	hU = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dm = dl + hU
	dn = *(*int64)(unsafe.Add(a, uint32(b)+16))
	hV = *(*int64)(unsafe.Add(a, uint32(b)))
	do = dn + hV
	dp = base.I64_rotl(dn, int64(13)) ^ do
	dq = dm + dp
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dq ^ base.I64_rotl(dp, int64(17))
	dr = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(dq, dr)
	ds = dm ^ base.I64_rotl(dl, int64(16))
	dt = ds + base.I64_rotl(do, dr)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ds, int64(21)) ^ dt
	*(*int64)(unsafe.Add(a, uint32(b))) = bx ^ dt
	J = aa
	goto b
a4:
	hW = *(*int64)(unsafe.Add(a, uint32(b)+8))
	hX = *(*int64)(unsafe.Add(a, uint32(b)+16))
	hY = *(*int64)(unsafe.Add(a, uint32(b)+24))
	hZ = *(*int64)(unsafe.Add(a, uint32(b)))
	by = hX
	du = hW
	dv = hZ
	dw = hY
	a9 = J
bc:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dx = *(*int64)(unsafe.Add(a, uint32(c+a9)))
	dy = dx ^ dw
	dz = du + dy
	dA = by + dv
	dB = dA ^ base.I64_rotl(by, int64(13))
	dC = dz + dB
	dD = dC ^ base.I64_rotl(dB, int64(17))
	dE = dz ^ base.I64_rotl(dy, int64(16))
	dF = 32
	dG = dE + base.I64_rotl(dA, dF)
	dH = base.I64_rotl(dE, int64(21)) ^ dG
	dI = base.I64_rotl(dC, dF)
	dJ = dG ^ dx
	ba = a9 + 8
	if uint32(ba) < uint32(co) {
		by = dD
		du = dI
		dv = dJ
		dw = dH
		a9 = ba
		goto bc
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dD
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = dH
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = dI
	*(*int64)(unsafe.Add(a, uint32(b))) = dJ
	ae = ba
	goto a5
a6:
	l = 0
	bz = 0
	goto a7
a8:
	h1 = int64(*(*uint16)(unsafe.Add(a, uint32(c+ae+l))))
	af = l | 2
	bA = h1<<(uint(base.I64_extend_i32_u(l<<3))%64) | bz
	goto a9
ba:
	h2 = int64(*(*uint8)(unsafe.Add(a, uint32(c+(af+ae)))))
	dK = h2<<(uint(base.I64_extend_i32_u(af<<3))%64) | bA
	goto bb
c:
	cr = n - K
	ak = cr & 7
	cs = cr & -8
	if uint32(K) < uint32(cs) {
		goto bd
	}
	al = K
be:
	ct = 4
	if uint32(ak) < uint32(ct) {
		goto bf
	}
	ie = int64(*(*uint32)(unsafe.Add(a, uint32(c+al))))
	p = ct
	bF = ie
bg:
	if uint32(p|1) < uint32(ak) {
		goto bh
	}
	am = p
	bG = bF
bi:
	if uint32(am) < uint32(ak) {
		goto bj
	}
	eb = bG
bk:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eb
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ak
	goto M
D:
	ai = ah
	goto E
F:
	o = 0
	bB = 0
	goto G
H:
	h4 = int64(*(*uint16)(unsafe.Add(a, uint32(c+o))))
	bC = h4<<(uint(base.I64_extend_i32_u(o<<3))%64) | bB
	aj = o | 2
	goto I
J:
	h6 = int64(*(*uint8)(unsafe.Add(a, uint32(c+aj))))
	dL = h6<<(uint(base.I64_extend_i32_u(aj<<3))%64) | bC
	goto K
L:
	h7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	dM = h7 ^ bD
	h8 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	dN = dM + h8
	dO = *(*int64)(unsafe.Add(a, uint32(b)+16))
	h9 = *(*int64)(unsafe.Add(a, uint32(b)))
	dP = dO + h9
	dQ = base.I64_rotl(dO, int64(13)) ^ dP
	dR = dN + dQ
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = dR ^ base.I64_rotl(dQ, int64(17))
	dS = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(dR, dS)
	dT = dN ^ base.I64_rotl(dM, int64(16))
	dU = dT + base.I64_rotl(dP, dS)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(dT, int64(21)) ^ dU
	*(*int64)(unsafe.Add(a, uint32(b))) = bD ^ dU
	K = ah
	goto c
bd:
	ia = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ib = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ic = *(*int64)(unsafe.Add(a, uint32(b)+24))
	id = *(*int64)(unsafe.Add(a, uint32(b)))
	bE = ib
	dV = ia
	dW = id
	dX = ic
	bb = K
bl:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dY = *(*int64)(unsafe.Add(a, uint32(c+bb)))
	dZ = dY ^ dX
	d0 = dV + dZ
	d1 = bE + dW
	d2 = d1 ^ base.I64_rotl(bE, int64(13))
	d3 = d0 + d2
	d4 = d3 ^ base.I64_rotl(d2, int64(17))
	d5 = d0 ^ base.I64_rotl(dZ, int64(16))
	d6 = 32
	d7 = d5 + base.I64_rotl(d1, d6)
	d8 = base.I64_rotl(d5, int64(21)) ^ d7
	d9 = base.I64_rotl(d3, d6)
	ea = d7 ^ dY
	bc = bb + 8
	if uint32(bc) < uint32(cs) {
		bE = d4
		dV = d9
		dW = ea
		dX = d8
		bb = bc
		goto bl
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = d4
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = d8
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = d9
	*(*int64)(unsafe.Add(a, uint32(b))) = ea
	al = bc
	goto be
bf:
	p = 0
	bF = 0
	goto bg
bh:
	ig = int64(*(*uint16)(unsafe.Add(a, uint32(c+al+p))))
	am = p | 2
	bG = ig<<(uint(base.I64_extend_i32_u(p<<3))%64) | bF
	goto bi
bj:
	ih = int64(*(*uint8)(unsafe.Add(a, uint32(c+(am+al)))))
	eb = ih<<(uint(base.I64_extend_i32_u(am<<3))%64) | bG
	goto bk
d:
	cv = q - L
	ar = cv & 7
	cw = cv & -8
	if uint32(L) < uint32(cw) {
		goto bm
	}
	as = L
bn:
	cx = 4
	if uint32(ar) < uint32(cx) {
		goto bo
	}
	it = int64(*(*uint32)(unsafe.Add(a, uint32(c+as))))
	s = cx
	bL = it
bp:
	if uint32(s|1) < uint32(ar) {
		goto bq
	}
	at = s
	bM = bL
br:
	if uint32(at) < uint32(ar) {
		goto bs
	}
	eC = bM
bt:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = eC
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ar
	goto W
N:
	ap = ao
	goto O
P:
	r = 0
	bH = 0
	goto Q
R:
	ij = int64(*(*uint16)(unsafe.Add(a, uint32(c+r))))
	bI = ij<<(uint(base.I64_extend_i32_u(r<<3))%64) | bH
	aq = r | 2
	goto S
T:
	il = int64(*(*uint8)(unsafe.Add(a, uint32(c+aq))))
	ec = il<<(uint(base.I64_extend_i32_u(aq<<3))%64) | bI
	goto U
V:
	im = *(*int64)(unsafe.Add(a, uint32(b)+24))
	ed = im ^ bJ
	in = *(*int64)(unsafe.Add(a, uint32(b)+8))
	ee = ed + in
	ef = *(*int64)(unsafe.Add(a, uint32(b)+16))
	io = *(*int64)(unsafe.Add(a, uint32(b)))
	eg = ef + io
	eh = base.I64_rotl(ef, int64(13)) ^ eg
	ei = ee + eh
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ei ^ base.I64_rotl(eh, int64(17))
	ej = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(ei, ej)
	ek = ee ^ base.I64_rotl(ed, int64(16))
	el = ek + base.I64_rotl(eg, ej)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(ek, int64(21)) ^ el
	*(*int64)(unsafe.Add(a, uint32(b))) = bJ ^ el
	L = ao
	goto d
bm:
	ip = *(*int64)(unsafe.Add(a, uint32(b)+8))
	iq = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ir = *(*int64)(unsafe.Add(a, uint32(b)+24))
	is = *(*int64)(unsafe.Add(a, uint32(b)))
	bK = iq
	em = ip
	en = is
	eo = ir
	bd = L
bu:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ep = *(*int64)(unsafe.Add(a, uint32(c+bd)))
	eq = ep ^ eo
	er = em + eq
	es = bK + en
	et = es ^ base.I64_rotl(bK, int64(13))
	eu = er + et
	ev = eu ^ base.I64_rotl(et, int64(17))
	ew = er ^ base.I64_rotl(eq, int64(16))
	ex = 32
	ey = ew + base.I64_rotl(es, ex)
	ez = base.I64_rotl(ew, int64(21)) ^ ey
	eA = base.I64_rotl(eu, ex)
	eB = ey ^ ep
	be = bd + 8
	if uint32(be) < uint32(cw) {
		bK = ev
		em = eA
		en = eB
		eo = ez
		bd = be
		goto bu
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = ev
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = ez
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = eA
	*(*int64)(unsafe.Add(a, uint32(b))) = eB
	as = be
	goto bn
bo:
	s = 0
	bL = 0
	goto bp
bq:
	iu = int64(*(*uint16)(unsafe.Add(a, uint32(c+as+s))))
	at = s | 2
	bM = iu<<(uint(base.I64_extend_i32_u(s<<3))%64) | bL
	goto br
bs:
	iv = int64(*(*uint8)(unsafe.Add(a, uint32(c+(at+as)))))
	eC = iv<<(uint(base.I64_extend_i32_u(at<<3))%64) | bM
	goto bt
e:
	cz = t - N
	ay = cz & 7
	cA = cz & -8
	if uint32(N) < uint32(cA) {
		goto bv
	}
	az = N
bw:
	cB = 4
	if uint32(ay) < uint32(cB) {
		goto bx
	}
	iH = int64(*(*uint32)(unsafe.Add(a, uint32(c+az))))
	v = cB
	bR = iH
by:
	if uint32(v|1) < uint32(ay) {
		goto bz
	}
	aA = v
	bS = bR
bA:
	if uint32(aA) < uint32(ay) {
		goto bB
	}
	e3 = bS
bC:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = e3
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = ay
	goto ag
X:
	aw = av
	goto Y
Z:
	u = 0
	bN = 0
	goto aa
ab:
	ix = int64(*(*uint16)(unsafe.Add(a, uint32(c+u))))
	bO = ix<<(uint(base.I64_extend_i32_u(u<<3))%64) | bN
	ax = u | 2
	goto ac
ad:
	iz = int64(*(*uint8)(unsafe.Add(a, uint32(c+ax))))
	eD = iz<<(uint(base.I64_extend_i32_u(ax<<3))%64) | bO
	goto ae
af:
	iA = *(*int64)(unsafe.Add(a, uint32(b)+24))
	eE = iA ^ bP
	iB = *(*int64)(unsafe.Add(a, uint32(b)+8))
	eF = eE + iB
	eG = *(*int64)(unsafe.Add(a, uint32(b)+16))
	iC = *(*int64)(unsafe.Add(a, uint32(b)))
	eH = eG + iC
	eI = base.I64_rotl(eG, int64(13)) ^ eH
	eJ = eF + eI
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eJ ^ base.I64_rotl(eI, int64(17))
	eK = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(eJ, eK)
	eL = eF ^ base.I64_rotl(eE, int64(16))
	eM = eL + base.I64_rotl(eH, eK)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(eL, int64(21)) ^ eM
	*(*int64)(unsafe.Add(a, uint32(b))) = bP ^ eM
	N = av
	goto e
bv:
	iD = *(*int64)(unsafe.Add(a, uint32(b)+8))
	iE = *(*int64)(unsafe.Add(a, uint32(b)+16))
	iF = *(*int64)(unsafe.Add(a, uint32(b)+24))
	iG = *(*int64)(unsafe.Add(a, uint32(b)))
	bQ = iE
	eN = iD
	eO = iG
	eP = iF
	bf = N
bD:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	eQ = *(*int64)(unsafe.Add(a, uint32(c+bf)))
	eR = eQ ^ eP
	eS = eN + eR
	eT = bQ + eO
	eU = eT ^ base.I64_rotl(bQ, int64(13))
	eV = eS + eU
	eW = eV ^ base.I64_rotl(eU, int64(17))
	eX = eS ^ base.I64_rotl(eR, int64(16))
	eY = 32
	eZ = eX + base.I64_rotl(eT, eY)
	e0 = base.I64_rotl(eX, int64(21)) ^ eZ
	e1 = base.I64_rotl(eV, eY)
	e2 = eZ ^ eQ
	bg = bf + 8
	if uint32(bg) < uint32(cA) {
		bQ = eW
		eN = e1
		eO = e2
		eP = e0
		bf = bg
		goto bD
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = eW
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = e0
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = e1
	*(*int64)(unsafe.Add(a, uint32(b))) = e2
	az = bg
	goto bw
bx:
	v = 0
	bR = 0
	goto by
bz:
	iI = int64(*(*uint16)(unsafe.Add(a, uint32(c+az+v))))
	aA = v | 2
	bS = iI<<(uint(base.I64_extend_i32_u(v<<3))%64) | bR
	goto bA
bB:
	iJ = int64(*(*uint8)(unsafe.Add(a, uint32(c+(aA+az)))))
	e3 = iJ<<(uint(base.I64_extend_i32_u(aA<<3))%64) | bS
	goto bC
f:
	cD = w - O
	aF = cD & 7
	cE = cD & -8
	if uint32(O) < uint32(cE) {
		goto bE
	}
	aG = O
bF:
	cF = 4
	if uint32(aF) < uint32(cF) {
		goto bG
	}
	iV = int64(*(*uint32)(unsafe.Add(a, uint32(c+aG))))
	y = cF
	bX = iV
bH:
	if uint32(y|1) < uint32(aF) {
		goto bI
	}
	aH = y
	bY = bX
bJ:
	if uint32(aH) < uint32(aF) {
		goto bK
	}
	fu = bY
bL:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fu
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aF
	goto aq
ah:
	aD = aC
	goto ai
aj:
	x = 0
	bT = 0
	goto ak
al:
	iL = int64(*(*uint16)(unsafe.Add(a, uint32(c+x))))
	bU = iL<<(uint(base.I64_extend_i32_u(x<<3))%64) | bT
	aE = x | 2
	goto am
an:
	iN = int64(*(*uint8)(unsafe.Add(a, uint32(c+aE))))
	e4 = iN<<(uint(base.I64_extend_i32_u(aE<<3))%64) | bU
	goto ao
ap:
	iO = *(*int64)(unsafe.Add(a, uint32(b)+24))
	e5 = iO ^ bV
	iP = *(*int64)(unsafe.Add(a, uint32(b)+8))
	e6 = e5 + iP
	e7 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	iQ = *(*int64)(unsafe.Add(a, uint32(b)))
	e8 = e7 + iQ
	e9 = base.I64_rotl(e7, int64(13)) ^ e8
	fa = e6 + e9
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fa ^ base.I64_rotl(e9, int64(17))
	fb = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(fa, fb)
	fc = e6 ^ base.I64_rotl(e5, int64(16))
	fd = fc + base.I64_rotl(e8, fb)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(fc, int64(21)) ^ fd
	*(*int64)(unsafe.Add(a, uint32(b))) = bV ^ fd
	O = aC
	goto f
bE:
	iR = *(*int64)(unsafe.Add(a, uint32(b)+8))
	iS = *(*int64)(unsafe.Add(a, uint32(b)+16))
	iT = *(*int64)(unsafe.Add(a, uint32(b)+24))
	iU = *(*int64)(unsafe.Add(a, uint32(b)))
	bW = iS
	fe = iR
	ff = iU
	fg = iT
	bh = O
bM:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fh = *(*int64)(unsafe.Add(a, uint32(c+bh)))
	fi = fh ^ fg
	fj = fe + fi
	fk = bW + ff
	fl = fk ^ base.I64_rotl(bW, int64(13))
	fm = fj + fl
	fn = fm ^ base.I64_rotl(fl, int64(17))
	fo = fj ^ base.I64_rotl(fi, int64(16))
	fp = 32
	fq = fo + base.I64_rotl(fk, fp)
	fr = base.I64_rotl(fo, int64(21)) ^ fq
	fs = base.I64_rotl(fm, fp)
	ft = fq ^ fh
	bi = bh + 8
	if uint32(bi) < uint32(cE) {
		bW = fn
		fe = fs
		ff = ft
		fg = fr
		bh = bi
		goto bM
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fn
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fr
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fs
	*(*int64)(unsafe.Add(a, uint32(b))) = ft
	aG = bi
	goto bF
bG:
	y = 0
	bX = 0
	goto bH
bI:
	iW = int64(*(*uint16)(unsafe.Add(a, uint32(c+aG+y))))
	aH = y | 2
	bY = iW<<(uint(base.I64_extend_i32_u(y<<3))%64) | bX
	goto bJ
bK:
	iX = int64(*(*uint8)(unsafe.Add(a, uint32(c+(aH+aG)))))
	fu = iX<<(uint(base.I64_extend_i32_u(aH<<3))%64) | bY
	goto bL
g:
	cH = z - P
	aM = cH & 7
	cI = cH & -8
	if uint32(P) < uint32(cI) {
		goto bN
	}
	aN = P
bO:
	cJ = 4
	if uint32(aM) < uint32(cJ) {
		goto bP
	}
	i9 = int64(*(*uint32)(unsafe.Add(a, uint32(c+aN))))
	B = cJ
	b3 = i9
bQ:
	if uint32(B|1) < uint32(aM) {
		goto bR
	}
	aO = B
	b4 = b3
bS:
	if uint32(aO) < uint32(aM) {
		goto bT
	}
	fV = b4
bU:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = fV
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aM
	goto aA
ar:
	aK = aJ
	goto as
at:
	A = 0
	bZ = 0
	goto au
av:
	iZ = int64(*(*uint16)(unsafe.Add(a, uint32(c+A))))
	b0 = iZ<<(uint(base.I64_extend_i32_u(A<<3))%64) | bZ
	aL = A | 2
	goto aw
ax:
	i1 = int64(*(*uint8)(unsafe.Add(a, uint32(c+aL))))
	fv = i1<<(uint(base.I64_extend_i32_u(aL<<3))%64) | b0
	goto ay
az:
	i2 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fw = i2 ^ b1
	i3 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fx = fw + i3
	fy = *(*int64)(unsafe.Add(a, uint32(b)+16))
	i4 = *(*int64)(unsafe.Add(a, uint32(b)))
	fz = fy + i4
	fA = base.I64_rotl(fy, int64(13)) ^ fz
	fB = fx + fA
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fB ^ base.I64_rotl(fA, int64(17))
	fC = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(fB, fC)
	fD = fx ^ base.I64_rotl(fw, int64(16))
	fE = fD + base.I64_rotl(fz, fC)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(fD, int64(21)) ^ fE
	*(*int64)(unsafe.Add(a, uint32(b))) = b1 ^ fE
	P = aJ
	goto g
bN:
	i5 = *(*int64)(unsafe.Add(a, uint32(b)+8))
	i6 = *(*int64)(unsafe.Add(a, uint32(b)+16))
	i7 = *(*int64)(unsafe.Add(a, uint32(b)+24))
	i8 = *(*int64)(unsafe.Add(a, uint32(b)))
	b2 = i6
	fF = i5
	fG = i8
	fH = i7
	bj = P
bV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fI = *(*int64)(unsafe.Add(a, uint32(c+bj)))
	fJ = fI ^ fH
	fK = fF + fJ
	fL = b2 + fG
	fM = fL ^ base.I64_rotl(b2, int64(13))
	fN = fK + fM
	fO = fN ^ base.I64_rotl(fM, int64(17))
	fP = fK ^ base.I64_rotl(fJ, int64(16))
	fQ = 32
	fR = fP + base.I64_rotl(fL, fQ)
	fS = base.I64_rotl(fP, int64(21)) ^ fR
	fT = base.I64_rotl(fN, fQ)
	fU = fR ^ fI
	bk = bj + 8
	if uint32(bk) < uint32(cI) {
		b2 = fO
		fF = fT
		fG = fU
		fH = fS
		bj = bk
		goto bV
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = fO
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = fS
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = fT
	*(*int64)(unsafe.Add(a, uint32(b))) = fU
	aN = bk
	goto bO
bP:
	B = 0
	b3 = 0
	goto bQ
bR:
	ja = int64(*(*uint16)(unsafe.Add(a, uint32(c+aN+B))))
	aO = B | 2
	b4 = ja<<(uint(base.I64_extend_i32_u(B<<3))%64) | b3
	goto bS
bT:
	jb = int64(*(*uint8)(unsafe.Add(a, uint32(c+(aO+aN)))))
	fV = jb<<(uint(base.I64_extend_i32_u(aO<<3))%64) | b4
	goto bU
h:
	cL = C - Q
	aT = cL & 7
	cM = cL & -8
	if uint32(Q) < uint32(cM) {
		goto bW
	}
	aU = Q
bX:
	cN = 4
	if uint32(aT) < uint32(cN) {
		goto bY
	}
	jn = int64(*(*uint32)(unsafe.Add(a, uint32(c+aU))))
	E = cN
	b9 = jn
bZ:
	if uint32(E|1) < uint32(aT) {
		goto b0
	}
	aV = E
	ca = b9
b1:
	if uint32(aV) < uint32(aT) {
		goto b2
	}
	gm = ca
b3:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gm
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = aT
	goto aK
aB:
	aR = aQ
	goto aC
aD:
	D = 0
	b5 = 0
	goto aE
aF:
	jd = int64(*(*uint16)(unsafe.Add(a, uint32(c+D))))
	b6 = jd<<(uint(base.I64_extend_i32_u(D<<3))%64) | b5
	aS = D | 2
	goto aG
aH:
	jf = int64(*(*uint8)(unsafe.Add(a, uint32(c+aS))))
	fW = jf<<(uint(base.I64_extend_i32_u(aS<<3))%64) | b6
	goto aI
aJ:
	jg = *(*int64)(unsafe.Add(a, uint32(b)+24))
	fX = jg ^ b7
	jh = *(*int64)(unsafe.Add(a, uint32(b)+8))
	fY = fX + jh
	fZ = *(*int64)(unsafe.Add(a, uint32(b)+16))
	ji = *(*int64)(unsafe.Add(a, uint32(b)))
	f0 = fZ + ji
	f1 = base.I64_rotl(fZ, int64(13)) ^ f0
	f2 = fY + f1
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f2 ^ base.I64_rotl(f1, int64(17))
	f3 = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(f2, f3)
	f4 = fY ^ base.I64_rotl(fX, int64(16))
	f5 = f4 + base.I64_rotl(f0, f3)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(f4, int64(21)) ^ f5
	*(*int64)(unsafe.Add(a, uint32(b))) = b7 ^ f5
	Q = aQ
	goto h
bW:
	jj = *(*int64)(unsafe.Add(a, uint32(b)+8))
	jk = *(*int64)(unsafe.Add(a, uint32(b)+16))
	jl = *(*int64)(unsafe.Add(a, uint32(b)+24))
	jm = *(*int64)(unsafe.Add(a, uint32(b)))
	b8 = jk
	f6 = jj
	f7 = jm
	f8 = jl
	bl = Q
b4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	f9 = *(*int64)(unsafe.Add(a, uint32(c+bl)))
	ga = f9 ^ f8
	gb = f6 + ga
	gc = b8 + f7
	gd = gc ^ base.I64_rotl(b8, int64(13))
	ge = gb + gd
	gf = ge ^ base.I64_rotl(gd, int64(17))
	gg = gb ^ base.I64_rotl(ga, int64(16))
	gh = 32
	gi = gg + base.I64_rotl(gc, gh)
	gj = base.I64_rotl(gg, int64(21)) ^ gi
	gk = base.I64_rotl(ge, gh)
	gl = gi ^ f9
	bm = bl + 8
	if uint32(bm) < uint32(cM) {
		b8 = gf
		f6 = gk
		f7 = gl
		f8 = gj
		bl = bm
		goto b4
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gf
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gj
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gk
	*(*int64)(unsafe.Add(a, uint32(b))) = gl
	aU = bm
	goto bX
bY:
	E = 0
	b9 = 0
	goto bZ
b0:
	jo = int64(*(*uint16)(unsafe.Add(a, uint32(c+aU+E))))
	aV = E | 2
	ca = jo<<(uint(base.I64_extend_i32_u(E<<3))%64) | b9
	goto b1
b2:
	jp = int64(*(*uint8)(unsafe.Add(a, uint32(c+(aV+aU)))))
	gm = jp<<(uint(base.I64_extend_i32_u(aV<<3))%64) | ca
	goto b3
i:
	cP = F - R
	a0 = cP & 7
	cQ = cP & -8
	if uint32(R) < uint32(cQ) {
		goto b5
	}
	a1 = R
b6:
	cR = 4
	if uint32(a0) < uint32(cR) {
		goto b7
	}
	jB = int64(*(*uint32)(unsafe.Add(a, uint32(c+a1))))
	H = cR
	cf = jB
b8:
	if uint32(H|1) < uint32(a0) {
		goto b9
	}
	a2 = H
	cg = cf
ca:
	if uint32(a2) < uint32(a0) {
		goto cb
	}
	gO = cg
cc:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = gO
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = a0
	goto aU
aL:
	aY = aX
	goto aM
aN:
	G = 0
	cb = 0
	goto aO
aP:
	jr = int64(*(*uint16)(unsafe.Add(a, uint32(c+G))))
	cc = jr<<(uint(base.I64_extend_i32_u(G<<3))%64) | cb
	aZ = G | 2
	goto aQ
aR:
	jt = int64(*(*uint8)(unsafe.Add(a, uint32(c+aZ))))
	gn = jt<<(uint(base.I64_extend_i32_u(aZ<<3))%64) | cc
	goto aS
aT:
	ju = *(*int64)(unsafe.Add(a, uint32(b)+24))
	gp = ju ^ cd
	jv = *(*int64)(unsafe.Add(a, uint32(b)+8))
	gq = gp + jv
	gr = *(*int64)(unsafe.Add(a, uint32(b)+16))
	jw = *(*int64)(unsafe.Add(a, uint32(b)))
	gs = gr + jw
	gt = base.I64_rotl(gr, int64(13)) ^ gs
	gu = gq + gt
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gu ^ base.I64_rotl(gt, int64(17))
	gv = 32
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_rotl(gu, gv)
	gw = gq ^ base.I64_rotl(gp, int64(16))
	gx = gw + base.I64_rotl(gs, gv)
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = base.I64_rotl(gw, int64(21)) ^ gx
	*(*int64)(unsafe.Add(a, uint32(b))) = cd ^ gx
	R = aX
	goto i
b5:
	jx = *(*int64)(unsafe.Add(a, uint32(b)+8))
	jy = *(*int64)(unsafe.Add(a, uint32(b)+16))
	jz = *(*int64)(unsafe.Add(a, uint32(b)+24))
	jA = *(*int64)(unsafe.Add(a, uint32(b)))
	ce = jy
	gy = jx
	gz = jA
	gA = jz
	bn = R
cd:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	gB = *(*int64)(unsafe.Add(a, uint32(c+bn)))
	gC = gB ^ gA
	gD = gy + gC
	gE = ce + gz
	gF = gE ^ base.I64_rotl(ce, int64(13))
	gG = gD + gF
	gH = gG ^ base.I64_rotl(gF, int64(17))
	gI = gD ^ base.I64_rotl(gC, int64(16))
	gJ = 32
	gK = gI + base.I64_rotl(gE, gJ)
	gL = base.I64_rotl(gI, int64(21)) ^ gK
	gM = base.I64_rotl(gG, gJ)
	gN = gK ^ gB
	bo = bn + 8
	if uint32(bo) < uint32(cQ) {
		ce = gH
		gy = gM
		gz = gN
		gA = gL
		bn = bo
		goto cd
	}
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = gH
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = gL
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = gM
	*(*int64)(unsafe.Add(a, uint32(b))) = gN
	a1 = bo
	goto b6
b7:
	H = 0
	cf = 0
	goto b8
b9:
	jC = int64(*(*uint16)(unsafe.Add(a, uint32(c+a1+H))))
	a2 = H | 2
	cg = jC<<(uint(base.I64_extend_i32_u(H<<3))%64) | cf
	goto ca
cb:
	jD = int64(*(*uint8)(unsafe.Add(a, uint32(c+(a2+a1)))))
	gO = jD<<(uint(base.I64_extend_i32_u(a2<<3))%64) | cg
	goto cc
}
func Fn232(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	a := m.M
	var v, ab, f, g, h, b, i, e, w, j, x, n, o, k, y, c int32
	var l int32
	var ac, p, ad, q, ae, af, z, r, ag, A, ah, B, C, ai, D, E int64
	var F, G, H, I, aj, ak, al, am, s, J, K, L, N, O, P, Q int64
	var R, S, T, U, V, W, X, Y, Z, an, t, ao, u, ap, aa int64
	v = 0
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = ab + l2
	f = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if f == v {
		e = v
		goto a
	}
	g = 8 - f
	if uint32(g) < uint32(l2) {
		goto b
	}
	h = l2
c:
	if uint32(h) < 4 {
		goto d
	}
	ac = int64(*(*uint32)(unsafe.Add(a, uint32(l1))))
	b = 4
	p = ac
e:
	if uint32(b|1) < uint32(h) {
		goto f
	}
	q = p
	i = b
g:
	ae = *(*int64)(unsafe.Add(a, uint32(l0)+48))
	if uint32(i) < uint32(h) {
		goto h
	}
	z = q
i:
	r = ae | z<<(uint(base.I64_extend_i32_u(f<<3))%64)
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = r
	if uint32(g) <= uint32(l2) {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = l2 + f
	m.StepsLeft = d
	return
a:
	w = l2 - e
	j = w & 7
	x = w & -8
	if uint32(e) < uint32(x) {
		goto k
	}
	k = e
l:
	y = 4
	if uint32(j) < uint32(y) {
		goto m
	}
	an = int64(*(*uint32)(unsafe.Add(a, uint32(l1+k))))
	c = y
	t = an
n:
	if uint32(c|1) < uint32(j) {
		goto o
	}
	l = c
	u = t
p:
	if uint32(l) < uint32(j) {
		goto q
	}
	aa = u
r:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = aa
	*(*int32)(unsafe.Add(a, uint32(l0)+60)) = j
	m.StepsLeft = d
	return
b:
	h = g
	goto c
d:
	b = 0
	p = 0
	goto e
f:
	ad = int64(*(*uint16)(unsafe.Add(a, uint32(l1+b))))
	q = ad<<(uint(base.I64_extend_i32_u(b<<3))%64) | p
	i = b | 2
	goto g
h:
	af = int64(*(*uint8)(unsafe.Add(a, uint32(l1+i))))
	z = af<<(uint(base.I64_extend_i32_u(i<<3))%64) | q
	goto i
j:
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	A = ag ^ r
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	B = A + ah
	C = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	ai = *(*int64)(unsafe.Add(a, uint32(l0)))
	D = C + ai
	E = base.I64_rotl(C, int64(13)) ^ D
	F = B + E
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = F ^ base.I64_rotl(E, int64(17))
	G = 32
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = base.I64_rotl(F, G)
	H = B ^ base.I64_rotl(A, int64(16))
	I = H + base.I64_rotl(D, G)
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = base.I64_rotl(H, int64(21)) ^ I
	*(*int64)(unsafe.Add(a, uint32(l0))) = r ^ I
	e = g
	goto a
k:
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+8))
	ak = *(*int64)(unsafe.Add(a, uint32(l0)+16))
	al = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	am = *(*int64)(unsafe.Add(a, uint32(l0)))
	s = ak
	J = aj
	K = am
	L = al
	n = e
s:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	N = *(*int64)(unsafe.Add(a, uint32(l1+n)))
	O = N ^ L
	P = J + O
	Q = s + K
	R = Q ^ base.I64_rotl(s, int64(13))
	S = P + R
	T = S ^ base.I64_rotl(R, int64(17))
	U = P ^ base.I64_rotl(O, int64(16))
	V = 32
	W = U + base.I64_rotl(Q, V)
	X = base.I64_rotl(U, int64(21)) ^ W
	Y = base.I64_rotl(S, V)
	Z = W ^ N
	o = n + 8
	if uint32(o) < uint32(x) {
		s = T
		J = Y
		K = Z
		L = X
		n = o
		goto s
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = T
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = X
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(l0))) = Z
	k = o
	goto l
m:
	c = 0
	t = 0
	goto n
o:
	ao = int64(*(*uint16)(unsafe.Add(a, uint32(l1+k+c))))
	l = c | 2
	u = ao<<(uint(base.I64_extend_i32_u(c<<3))%64) | t
	goto p
q:
	ap = int64(*(*uint8)(unsafe.Add(a, uint32(l1+(l+k)))))
	aa = ap<<(uint(base.I64_extend_i32_u(l<<3))%64) | u
	goto r
}
func Fn846(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32) int32 {
	h := m.StepsLeft
	a := m.M
	var D, f, o, r, E, b, i, d, g, e, s, t, j, u, v, w int32
	var p, k, x, y, z, A, l, n, q, B, c, C, F, G int32
	D = m.G0
	f = D - 16
	m.G0 = f
	o = f + 8
	*(*int32)(unsafe.Add(a, uint32(o))) = l5
	r = f + 12
	*(*int32)(unsafe.Add(a, uint32(r))) = l2
	if uint32(l2) < uint32(l3) {
		goto f
	}
g:
	c = 0
b:
	C = c
h:
	F = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l4))) = F
	G = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(l7))) = G
	m.G0 = f + 16
	m.StepsLeft = h
	return C
a:
	C = 2
	goto h
f:
	E = *(*int32)(unsafe.Add(a, uint32(o)))
	b = l2
	i = E
i:
	h--
	if h < 0 {
		h = base.StepsOut(m, h)
	}
	d = 1
	if uint32(l6) <= uint32(i) {
		c = d
		goto b
	}
	g = int32(*(*int8)(unsafe.Add(a, uint32(b))))
	e = g & 255
	if 0 <= g {
		goto j
	}
	if uint32(g) < 4294967234 {
		goto a
	}
	if uint32(g) <= 4294967263 {
		goto k
	}
	if uint32(g) <= 4294967279 {
		goto l
	}
	if 4294967284 < uint32(g) {
		goto a
	}
	p = l3 - b
	if p < 2 {
		c = d
		goto b
	}
	k = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	switch e - 240 {
	case 0:
		goto m
	default:
	case 4:
		goto n
	}
	if k <= -65 {
		goto d
	}
	goto a
c:
	*(*int32)(unsafe.Add(a, uint32(i))) = l
	q = b + n
	*(*int32)(unsafe.Add(a, uint32(r))) = q
	B = i + 4
	*(*int32)(unsafe.Add(a, uint32(o))) = B
	if uint32(q) < uint32(l3) {
		b = q
		i = B
		goto i
	}
	goto g
j:
	if uint32(e) <= 1114111 {
		l = e
		n = 1
		goto c
	}
	goto a
k:
	if l3-b < 2 {
		c = d
		goto b
	}
	s = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1)))
	if s&192 != 128 {
		c = 2
		goto b
	}
	l = s&63 | e<<6&1984
	n = 2
	goto c
l:
	t = l3 - b
	if t < 2 {
		c = d
		goto b
	}
	j = int32(*(*int8)(unsafe.Add(a, uint32(b)+1)))
	u = e - 224
	if u != 0 {
		goto o
	}
	if j&-32 != -96 {
		goto a
	}
e:
	if t == 2 {
		c = d
		goto b
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if v&192 != 128 {
		goto a
	}
	w = 63
	l = v&w | (e<<12&61440 | j&w<<6)
	n = 3
	goto c
p:
	if j <= -65 {
		goto e
	}
	goto a
q:
	if j < -96 {
		goto e
	}
	goto a
o:
	if u == 13 {
		goto q
	}
	goto p
d:
	if p == 2 {
		c = d
		goto b
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2)))
	if x&192 != 128 {
		goto a
	}
	if p == 3 {
		c = d
		goto b
	}
	y = int32(*(*uint8)(unsafe.Add(a, uint32(b)+3)))
	if y&192 != 128 {
		goto a
	}
	z = 63
	A = y&z | (x<<6&4032 | (e<<18&1835008 | k&z<<12))
	if 1114111 < uint32(A) {
		c = 2
		goto b
	}
	l = A
	n = 4
	goto c
n:
	if k < -112 {
		goto d
	}
	goto a
m:
	if uint32((k+112)&255) < 48 {
		goto d
	}
	goto a
	goto a
}
func Fn929(m *base.Module, l0 int32) {
	var ay uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var x, az, p, y, z, A, B, C, D, aA, aB, aC, aD, q, aE, aF int32
	var aG, r, E, aH, F, G, s, H, c, aI, aJ, t, aK, k, I, aL int32
	var J, K, L, g, N, aM, O, aN, P, aO, aP, Q, aQ, aR, R, S int32
	var aS, T, d, aT, aU, u, aV, l, U, aW, V, W, X, h, Y, aX int32
	var Z, aY, aa, aZ, a0, ab, a1, a2, ac, ad, a3, e, a4, a5, v, a6 int32
	var n, ae, a7, af, ag, ah, i, ai, a8, aj, a9, ak, ba, bb, al, bc int32
	var bd, am, an, be, f, bf, bg, w, bh, o, ao, bi, ap, aq, ar, j int32
	var as, bj, at, bk, au, bl, bm, av, bn, bo, aw, ax, bp int32
	var bq, br, bs, bt int64
	_, _, _, _, _, _, _, _, _, _ = aF, aG, aR, a2, bd, bo, bq, br, bs, bt
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, _consts[0]))
	if x != 0 {
		goto i
	}
j:
	m.StepsLeft = b - 1
	Fn1029(m, 25950272)
	a = m.M
	b = m.StepsLeft
	H = *(*int32)(unsafe.Add(a, _consts[3]))
	if H != 0 {
		goto k
	}
l:
	d = *(*int32)(unsafe.Add(a, _consts[4]))
	if d == 0 {
		goto e
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if 0 <= aT {
		goto m
	}
n:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if aZ != a0 {
		goto o
	}
p:
	ac = *(*int32)(unsafe.Add(a, uint32(d)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if ac == ad {
		goto e
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	m.StepsLeft = b - 1
	br = m.T0[a3].(func(*base.Module, int32, int64, int32) int64)(m, d, base.I64_extend_i32_s(ac-ad), 1)
	a = m.M
	b = m.StepsLeft
e:
	e = *(*int32)(unsafe.Add(a, _consts[5]))
	if e == 0 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if 0 <= a4 {
		goto q
	}
r:
	ba = *(*int32)(unsafe.Add(a, uint32(e)+20))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if ba != bb {
		goto s
	}
t:
	am = *(*int32)(unsafe.Add(a, uint32(e)+4))
	an = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if am == an {
		goto f
	}
	be = *(*int32)(unsafe.Add(a, uint32(e)+36))
	m.StepsLeft = b - 1
	bs = m.T0[be].(func(*base.Module, int32, int64, int32) int64)(m, e, base.I64_extend_i32_s(am-an), 1)
	a = m.M
	b = m.StepsLeft
f:
	f = *(*int32)(unsafe.Add(a, _consts[6]))
	if f == 0 {
		goto g
	}
	bf = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if 0 <= bf {
		goto u
	}
v:
	bl = *(*int32)(unsafe.Add(a, uint32(f)+20))
	bm = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if bl != bm {
		goto w
	}
x:
	aw = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aw == ax {
		goto g
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+36))
	m.StepsLeft = b - 1
	bt = m.T0[bp].(func(*base.Module, int32, int64, int32) int64)(m, f, base.I64_extend_i32_s(aw-ax), 1)
	a = m.M
	b = m.StepsLeft
g:
	m.StepsLeft = b - 1
	Fn923(m, l0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	az = *(*int32)(unsafe.Add(a, _consts[1]))
	p = az
	y = x
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = p - 1
	*(*int32)(unsafe.Add(a, _consts[1])) = z
	if 0 < p {
		goto z
	}
	F = y
A:
	G = 32
	*(*int32)(unsafe.Add(a, _consts[1])) = G
	s = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*int32)(unsafe.Add(a, _consts[0])) = s
	if s != 0 {
		p = G
		y = s
		goto y
	}
	goto j
z:
	A = p
	B = z
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, _consts[0]))
	D = 2
	aA = *(*int32)(unsafe.Add(a, uint32(C+A<<(uint(D)%32))))
	aB = *(*int32)(unsafe.Add(a, uint32(C+B<<(uint(D)%32)+132)))
	aC = 25948584
	aD = *(*int32)(unsafe.Add(a, _consts[2]))
	if 0 <= aD {
		goto h
	}
C:
	ay++
	if ay&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = *(*int32)(unsafe.Add(a, _consts[2]))
	aE = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[2])), base.Ui32(q), base.Ui32(q+2147483647)))
	if q != aE {
		goto C
	}
	if q == -2147483647 {
		goto h
	}
	aF = base.AtomicNotify(m, aC, int32(0), int32(1))
h:
	m.StepsLeft = b - 1
	m.T0[aA].(func(*base.Module, int32))(m, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1029(m, 25948584)
	a = m.M
	b = m.StepsLeft
	aG = 25948592
	r = *(*int32)(unsafe.Add(a, _consts[1]))
	E = r - 1
	*(*int32)(unsafe.Add(a, _consts[1])) = E
	if 0 < r {
		A = r
		B = E
		goto B
	}
	aH = *(*int32)(unsafe.Add(a, _consts[0]))
	F = aH
	goto A
k:
	c = H
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if 0 <= aI {
		goto E
	}
F:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aO != aP {
		goto G
	}
H:
	R = *(*int32)(unsafe.Add(a, uint32(c)+4))
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if R != S {
		goto I
	}
J:
	T = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if T != 0 {
		c = T
		goto D
	}
	goto l
E:
	aJ = m.G1
	t = *(*int32)(unsafe.Add(a, uint32(aJ+52)+20))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if t == aK&-1073741825 {
		goto a
	}
	k = c + 68
	I = 0
	aL = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(I), base.Ui32(t)))
	if aL == I {
		goto a
	}
	J = 0
	K = t | 1073741824
	L = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(J), base.Ui32(K)))
	if L == J {
		goto a
	}
	g = L
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if g&1073741824 == 0 {
		goto L
	}
	O = g
M:
	m.StepsLeft = b - 1
	Fn1032(m, k, 0, O)
	a = m.M
	b = m.StepsLeft
N:
	aN = 0
	P = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(aN), base.Ui32(K)))
	if P != 0 {
		g = P
		goto K
	}
a:
	goto F
L:
	N = g | 1073741824
	aM = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(k))), base.Ui32(g), base.Ui32(N)))
	if g != aM {
		goto N
	}
	O = N
	goto M
G:
	Q = 0
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	m.StepsLeft = b - 1
	aR = m.T0[aQ].(func(*base.Module, int32, int32, int32) int32)(m, c, Q, Q)
	a = m.M
	b = m.StepsLeft
	goto H
I:
	aS = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	bq = m.T0[aS].(func(*base.Module, int32, int64, int32) int64)(m, c, base.I64_extend_i32_s(R-S), 1)
	a = m.M
	b = m.StepsLeft
	goto J
m:
	aU = m.G1
	u = *(*int32)(unsafe.Add(a, uint32(aU+52)+20))
	aV = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if u == aV&-1073741825 {
		goto b
	}
	l = d + 68
	U = 0
	aW = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(U), base.Ui32(u)))
	if aW == U {
		goto b
	}
	V = 0
	W = u | 1073741824
	X = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(V), base.Ui32(W)))
	if X == V {
		goto b
	}
	h = X
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h&1073741824 == 0 {
		goto P
	}
	Z = h
Q:
	m.StepsLeft = b - 1
	Fn1032(m, l, 0, Z)
	a = m.M
	b = m.StepsLeft
R:
	aY = 0
	aa = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(aY), base.Ui32(W)))
	if aa != 0 {
		h = aa
		goto O
	}
b:
	goto n
P:
	Y = h | 1073741824
	aX = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(l))), base.Ui32(h), base.Ui32(Y)))
	if h != aX {
		goto R
	}
	Z = Y
	goto Q
o:
	ab = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	m.StepsLeft = b - 1
	a2 = m.T0[a1].(func(*base.Module, int32, int32, int32) int32)(m, d, ab, ab)
	a = m.M
	b = m.StepsLeft
	goto p
q:
	a5 = m.G1
	v = *(*int32)(unsafe.Add(a, uint32(a5+52)+20))
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if v == a6&-1073741825 {
		goto c
	}
	n = e + 68
	ae = 0
	a7 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(ae), base.Ui32(v)))
	if a7 == ae {
		goto c
	}
	af = 0
	ag = v | 1073741824
	ah = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(af), base.Ui32(ag)))
	if ah == af {
		goto c
	}
	i = ah
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i&1073741824 == 0 {
		goto T
	}
	aj = i
U:
	m.StepsLeft = b - 1
	Fn1032(m, n, 0, aj)
	a = m.M
	b = m.StepsLeft
V:
	a9 = 0
	ak = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(a9), base.Ui32(ag)))
	if ak != 0 {
		i = ak
		goto S
	}
c:
	goto r
T:
	ai = i | 1073741824
	a8 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(n))), base.Ui32(i), base.Ui32(ai)))
	if i != a8 {
		goto V
	}
	aj = ai
	goto U
s:
	al = 0
	bc = *(*int32)(unsafe.Add(a, uint32(e)+32))
	m.StepsLeft = b - 1
	bd = m.T0[bc].(func(*base.Module, int32, int32, int32) int32)(m, e, al, al)
	a = m.M
	b = m.StepsLeft
	goto t
u:
	bg = m.G1
	w = *(*int32)(unsafe.Add(a, uint32(bg+52)+20))
	bh = *(*int32)(unsafe.Add(a, uint32(f)+68))
	if w == bh&-1073741825 {
		goto d
	}
	o = f + 68
	ao = 0
	bi = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(ao), base.Ui32(w)))
	if bi == ao {
		goto d
	}
	ap = 0
	aq = w | 1073741824
	ar = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(ap), base.Ui32(aq)))
	if ar == ap {
		goto d
	}
	j = ar
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if j&1073741824 == 0 {
		goto X
	}
	at = j
Y:
	m.StepsLeft = b - 1
	Fn1032(m, o, 0, at)
	a = m.M
	b = m.StepsLeft
Z:
	bk = 0
	au = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(bk), base.Ui32(aq)))
	if au != 0 {
		j = au
		goto W
	}
d:
	goto v
X:
	as = j | 1073741824
	bj = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(o))), base.Ui32(j), base.Ui32(as)))
	if j != bj {
		goto Z
	}
	at = as
	goto Y
w:
	av = 0
	bn = *(*int32)(unsafe.Add(a, uint32(f)+32))
	m.StepsLeft = b - 1
	bo = m.T0[bn].(func(*base.Module, int32, int32, int32) int32)(m, f, av, av)
	a = m.M
	b = m.StepsLeft
	goto x
}
func Fn1128(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aq, c, G, H, ar, I, J, w, as, at, au, av, x, y, j, aw int32
	var d, ax, ay, K, f, L, az, aA, N, O, aB, z, P, Q, aC, aD int32
	var n, aE, R, S, aF, A, aG, aH, aI, aJ, T, e, aK, o, B, U int32
	var aL, p, q, aM, V, W, k, aN, X, g, Y, aO, aP, Z, aa, aQ int32
	var C, ab, ac, aR, aS, r, aT, ad, ae, aU, D, aV, aW, aX, aY, aZ int32
	var a0, a1, s, t, a2, a3, af, ag, a4, ah, u, h, a5, a6, l, a7 int32
	var ai, i, aj, a8, a9, ak, al, ba, E, am, an, bb, bc, v, bd, ao int32
	var ap, be, F, bf, bg, bh, bi int32
	var bj, bk, bl, bm, bn int64
	_, _, _ = aI, aX, bh
	aq = m.G0
	c = aq - 32
	m.G0 = c
	G = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if G == 0 {
		goto a
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if H != ar {
		goto k
	}
l:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if a6 == 0 {
		goto a
	}
	l = l0 + 20
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if a7 != 1 {
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bn = *(*int64)(unsafe.Add(a, uint32(ai)+8))
	*(*int64)(unsafe.Add(a, uint32(ai)+8)) = bn + 256
	i = *(*int32)(unsafe.Add(a, uint32(l)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(i)+24))
	a8 = *(*int32)(unsafe.Add(a, uint32(i)+20))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	ak = 32 - a9
	al = int32(1) << (uint(ak) % 32)
	ba = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if ba != 0 {
		goto m
	}
	E = 0
n:
	if uint32(aj+a8) < uint32(int32(uint32(E*3)>>2)) {
		goto b
	}
	am = 2
	if uint32(aj) < uint32(int32(uint32(E)>>(uint(am)%32))) {
		goto o
	}
	an = al
p:
	m.StepsLeft = b - 1
	bb = Fn1130(m, i, an, 0)
	a = m.M
	b = m.StepsLeft
	if bb != 2 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1131(m, i)
	a = m.M
	b = m.StepsLeft
b:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l)+21)))
	if bc != 1 {
		goto c
	}
	v = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(v)+20))
	ao = bd << 2
	if 12 <= uint32(ao) {
		goto q
	}
	F = 4
r:
	bf = *(*int32)(unsafe.Add(a, uint32(v)+16))
	if bf == 0 {
		goto c
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(v)+8)))
	if int32(uint32(F)>>(uint(32-bg)%32)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	bh = Fn1130(m, v, F, 0)
	a = m.M
	b = m.StepsLeft
c:
	bi = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(bi)
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
k:
	I = H
	J = G
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if w != 0 {
		goto t
	}
	y = J
u:
	if y == 0 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if aw == 0 {
		af = j
		ag = y
		goto i
	}
	d = l0 + 20
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if ax != 0 {
		goto v
	}
w:
	T = j + 8
	e = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(j)+16)))
	if e != 0 {
		goto x
	}
	o = 0
y:
	B = e + o<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = B
	U = B + o<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = U
	if e == 0 {
		goto j
	}
	aL = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(aL) {
		goto j
	}
	p = o<<2 + e + 8
	q = e + 4
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(U) <= uint32(p) {
		goto A
	}
	aM = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aM) < 2 {
		p = p + 8
		q = q + 4
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
j:
	bk = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(d))) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = bl
	V = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+40)) = uint16(V)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = T
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(W)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = T
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(V)
	k = c + 8
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	if aN != W {
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(k)+16))
	bm = *(*int64)(unsafe.Add(a, uint32(X)+8))
	*(*int64)(unsafe.Add(a, uint32(X)+8)) = bm + 256
	g = *(*int32)(unsafe.Add(a, uint32(k)+16))
	Y = *(*int32)(unsafe.Add(a, uint32(g)+24))
	aO = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	Z = 32 - aP
	aa = int32(1) << (uint(Z) % 32)
	aQ = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if aQ != 0 {
		goto B
	}
	C = 0
C:
	if uint32(Y+aO) < uint32(int32(uint32(C*3)>>2)) {
		goto e
	}
	ab = 2
	if uint32(Y) < uint32(int32(uint32(C)>>(uint(ab)%32))) {
		goto D
	}
	ac = aa
E:
	m.StepsLeft = b - 1
	aR = Fn1130(m, g, ac, 0)
	a = m.M
	b = m.StepsLeft
	if aR != 2 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1131(m, g)
	a = m.M
	b = m.StepsLeft
e:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(k)+21)))
	if aS != 1 {
		goto f
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(r)+20))
	ad = aT << 2
	if 12 <= uint32(ad) {
		goto F
	}
	D = 4
G:
	aV = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if aV == 0 {
		goto f
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if int32(uint32(D)>>(uint(32-aW)%32)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	aX = Fn1130(m, r, D, 0)
	a = m.M
	b = m.StepsLeft
f:
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aY == 0 {
		goto d
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = aZ + 56
	t = a0 + 4
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = t
	*(*int32)(unsafe.Add(a, uint32(l0))) = s
	if uint32(a1) <= uint32(s) {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(a2) <= 1 {
		s = s + 56
		t = t + 4
		goto H
	}
	goto a
i:
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = a4 + 4
	h = af + 56
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = u
	*(*int32)(unsafe.Add(a, uint32(l0))) = h
	if uint32(ah) <= uint32(h) {
		goto J
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(u)))
	if uint32(a5) < 2 {
		u = u + 4
		h = h + 56
		goto I
	}
J:
	if h != ah {
		I = h
		J = ag
		goto s
	}
	goto l
K:
	if x == 0 {
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	af = a3
	ag = x
	goto i
t:
	as = *(*int32)(unsafe.Add(a, uint32(I)))
	at = *(*int32)(unsafe.Add(a, uint32(w)))
	au = *(*int32)(unsafe.Add(a, uint32(at)))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32, int32) int32)(m, w, as)
	a = m.M
	b = m.StepsLeft
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if av == 0 {
		goto K
	}
	y = x
	goto u
v:
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(d)+20)))
	if ay != 1 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bj = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(K)+8)) = bj + 256
	f = *(*int32)(unsafe.Add(a, uint32(d)+16))
	L = *(*int32)(unsafe.Add(a, uint32(f)+24))
	az = *(*int32)(unsafe.Add(a, uint32(f)+20))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	N = 32 - aA
	O = int32(1) << (uint(N) % 32)
	aB = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aB != 0 {
		goto L
	}
	z = 0
M:
	if uint32(L+az) < uint32(int32(uint32(z*3)>>2)) {
		goto g
	}
	P = 2
	if uint32(L) < uint32(int32(uint32(z)>>(uint(P)%32))) {
		goto N
	}
	Q = O
O:
	m.StepsLeft = b - 1
	aC = Fn1130(m, f, Q, 0)
	a = m.M
	b = m.StepsLeft
	if aC != 2 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1131(m, f)
	a = m.M
	b = m.StepsLeft
g:
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(d)+21)))
	if aD != 1 {
		goto h
	}
	n = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aE = *(*int32)(unsafe.Add(a, uint32(n)+20))
	R = aE << 2
	if 12 <= uint32(R) {
		goto P
	}
	A = 4
Q:
	aG = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if aG == 0 {
		goto h
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if int32(uint32(A)>>(uint(32-aH)%32)) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aI = Fn1130(m, n, A, 0)
	a = m.M
	b = m.StepsLeft
h:
	aJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+44)) = uint8(aJ)
	goto w
L:
	z = O
	goto M
N:
	Q = P << (uint(N) % 32)
	goto O
P:
	S = 1
	aF = base.I32_div_u_s(R|2, int32(3))
	A = S << (uint(0-base.I32_clz(aF-S)) % 32)
	goto Q
x:
	o = int32(1) << (uint(32-aK) % 32)
	goto y
B:
	C = aa
	goto C
D:
	ac = ab << (uint(Z) % 32)
	goto E
F:
	ae = 1
	aU = base.I32_div_u_s(ad|2, int32(3))
	D = ae << (uint(0-base.I32_clz(aU-ae)) % 32)
	goto G
m:
	E = al
	goto n
o:
	an = am << (uint(ak) % 32)
	goto p
q:
	ap = 1
	be = base.I32_div_u_s(ao|2, int32(3))
	F = ap << (uint(0-base.I32_clz(be-ap)) % 32)
	goto r
}
func Fn1205(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ay, c, az, L, aA, n, N, O, aB, aC, w, aD, P, aE, aF, aG int32
	var aH, d, aI, Q, aJ, aK, aL, R, aM, aN, aO, aP, x, S, i, T int32
	var j, aQ, aR, U, o, aS, aT, y, e, V, k, W, aU, aV, X, z int32
	var A, B, Y, aW, aX, aY, aZ, a0, t, p, f, Z, l, aa, a1, a2 int32
	var ab, C, D, E, ac, a3, a4, a5, a6, a7, ad, a8, h, u, ae, q int32
	var v, a9, F, ba, bb, bc, bd, be, bf, bg, bh, bi, bj, g, af, bk int32
	var bl, bm, G, ag, ah, bn, bo, bp, bq, br, r, s, ai, aj, bs, ak int32
	var bt, bu, bv, bw, bx, by, al, bz, H, bA, bB, bC, bD, am, an, ao int32
	var bE, bF, ap, aq, ar, I, bG, bH int32
	var bI, as, at, au, av, J, K, aw, ax, bJ, bK int64
	_ = aE
	ay = m.G0
	c = ay - 80
	m.G0 = c
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(az-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = L
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 52
	n = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aA
	bI = int64(*(*uint8)(unsafe.Add(a, uint32(L+24))))
	if bI == 1 {
		goto m
	}
	O = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	aC = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(aC) <= 1 {
		goto n
	}
	w = aB + 8
o:
	m.StepsLeft = b - 1
	aD = Fn1394(m, l0, w)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		I = O
		goto h
	}
	P = 0
	aE = 8637760
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	aG = *(*int32)(unsafe.Add(a, uint32(aF)+uint32(_consts[8])))
	aH = m.G0
	d = aH - 32
	m.G0 = d
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aI
	Q = *(*int32)(unsafe.Add(a, _consts[9]))
	if Q == P {
		goto p
	}
	aN = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aO = *(*int32)(unsafe.Add(a, _consts[10]))
	m.StepsLeft = b - 1
	aP = Fn5881(m, l0, 25515592, aN, Q, aO, 0)
	a = m.M
	b = m.StepsLeft
	x = aP
q:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x
	if x != 0 {
		goto i
	}
	j = 0
j:
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aR = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(aQ))) = aR
	m.G0 = d + 32
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = j
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U
	if j != 0 {
		goto r
	}
	ap = O
	aq = U
	ar = n
s:
	*(*int32)(unsafe.Add(a, uint32(ar))) = aq
	I = ap
h:
	bG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bG))) = bH
	m.G0 = c + 80
	m.StepsLeft = b
	return I
m:
	N = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 808, N, 1)
	a = m.M
	b = m.StepsLeft
	I = N
	goto h
n:
	w = 8637704
	goto o
i:
	S = 0
	m.StepsLeft = b - 1
	i = Fn3237(m, l0, 1, 0, d+20)
	a = m.M
	b = m.StepsLeft
	if i == S {
		j = S
		goto j
	}
	as = base.I64_extend_i32_u(int32(8))
	*(*int64)(unsafe.Add(a, uint32(i+16))) = as | -541165879296
	if base.B2i32(as&96 == 0) == 0 {
		goto t
	}
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(int32(489))
	m.StepsLeft = b - 1
	Fn1206(m, i, 1, d+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(i+32))) = 0
u:
	T = *(*int32)(unsafe.Add(a, uint32(aG+448)))
	if T != 0 {
		goto v
	}
w:
	j = i
	goto j
p:
	aJ = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)+72))
	aL = *(*int32)(unsafe.Add(a, uint32(aK+56)))
	R = *(*int32)(unsafe.Add(a, uint32(aL+908)))
	if R == 0 {
		m.StepsLeft = b - 1
		aM = Fn6768(m, l0, 1)
		a = m.M
		b = m.StepsLeft
		x = aM
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = R
	goto i
t:
	at = 0
	*(*int64)(unsafe.Add(a, uint32(i+32))) = at
	au = int64(*(*uint32)(unsafe.Add(a, _consts[9])))
	if au == at {
		goto x
	}
	av = au | -498216206336
y:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = av
	m.StepsLeft = b - 1
	Fn1206(m, i, 1, d+24)
	a = m.M
	b = m.StepsLeft
	goto u
x:
	av = -532575944704
	goto y
v:
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(T) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, i, 3, d+24)
	a = m.M
	b = m.StepsLeft
	goto w
r:
	o = 4
	aS = *(*int32)(unsafe.Add(a, uint32(l1)))
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aT != 0 {
		goto z
	}
	y = 8637704
A:
	J = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(j+48))) = J
	if uint64(J) < 18446743571198377984 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(J)&-1048576)))
	if e == 0 {
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if V != j {
		goto e
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(o) < uint32(k) {
		goto B
	}
	aV = *(*int32)(unsafe.Add(a, uint32(e)+196))
	X = aV + k
	if uint32(X) < uint32(o) {
		goto e
	}
	z = 5
	A = X
C:
	if uint32(o) < uint32(k) {
		goto D
	}
	B = k
E:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = B
	if uint32(z) < uint32(A) {
		goto F
	}
	Y = z
G:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = Y - B
H:
	t = *(*int32)(unsafe.Add(a, uint32(c)+48))
	p = 5
	K = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(t+56))) = K
	if uint64(K) < 18446743571198377984 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(K)&-1048576)))
	if f == 0 {
		goto b
	}
	Z = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if Z != t {
		goto f
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(p) < uint32(l) {
		goto I
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	ab = a2 + l
	if uint32(ab) < uint32(p) {
		goto f
	}
	C = 6
	D = ab
J:
	if uint32(p) < uint32(l) {
		goto K
	}
	E = l
L:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = E
	if uint32(C) < uint32(D) {
		goto M
	}
	ac = C
N:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = ac - E
O:
	ad = c + 60
	a8 = *(*int32)(unsafe.Add(a, uint32(ad)))
	aw = *(*int64)(unsafe.Add(a, uint32(a8+16)))
	if aw&-4294967296 == -523986010112 {
		goto P
	}
	r = base.I32_wrap_i64(aw)
d:
	s = r
g:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ai
	if s == 0 {
		goto Q
	}
	bJ = int64(*(*uint32)(unsafe.Add(a, uint32(c)+48)))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = bJ | -498216206336
	aj = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bs
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aj
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c - -64
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = c + 8
	ak = c + 72
	m.StepsLeft = b - 1
	bt = Fn1395(m, l0, 1, c+16, ak)
	a = m.M
	b = m.StepsLeft
	if bt == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	bw = Fn1173(m, l0, c+36, ak)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(c)+64))
	by = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(bx))) = by
	al = 0
	if bw == al {
		H = al
		goto k
	}
	bz = *(*int32)(unsafe.Add(a, uint32(l1)))
	bK = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(bz-16))) = bK
	H = 1
k:
	bA = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	am = H
	an = bD
	ao = bC
S:
	*(*int32)(unsafe.Add(a, uint32(ao))) = an
	bE = *(*int32)(unsafe.Add(a, uint32(c)+44))
	bF = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ap = am
	aq = bE
	ar = bF
	goto s
z:
	y = aS
	goto A
T:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto H
e:
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aW != 1 {
		goto a
	}
	aX = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if aX != 0 {
		goto a
	}
	if V != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = j
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+172))
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(aZ) < uint32(a0) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto a
B:
	W = 5
	if uint32(W) < uint32(k) {
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(e)+196))
	z = W
	A = aU + k
	goto C
D:
	B = o
	goto E
F:
	Y = A
	goto G
U:
	m.StepsLeft = b - 1
	aY = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if aY == 0 {
		goto T
	}
	goto V
W:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto O
f:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if a3 != 1 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(t&-1048576)))
	if a4 != 0 {
		goto b
	}
	if Z != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = p
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = t
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+172))
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(a6) < uint32(a7) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto b
I:
	aa = 6
	if uint32(aa) < uint32(l) {
		goto f
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	C = aa
	D = a1 + l
	goto J
K:
	E = p
	goto L
M:
	ac = D
	goto N
X:
	m.StepsLeft = b - 1
	a5 = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		goto W
	}
	goto Y
Z:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	m.StepsLeft = b - 1
	h = Fn1190(m, l0)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto aa
	}
	u = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = u + 16
	ax = *(*int64)(unsafe.Add(a, uint32(ae)))
	if uint64(ax) < 18446743571198377984 {
		goto c
	}
	q = base.I32_wrap_i64(ax)
	v = q & -1048576
	a9 = *(*int32)(unsafe.Add(a, uint32(v)))
	if a9 != 0 {
		goto c
	}
	F = *(*int32)(unsafe.Add(a, uint32(v)+32))
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F)+8))))
	if ba == 0 {
		goto c
	}
	bb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(bb)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto c
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	if bc == 1 {
		goto ab
	}
ac:
	bh = *(*int32)(unsafe.Add(a, uint32(F)+4))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	bj = *(*int32)(unsafe.Add(a, uint32(bi<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, bh, q, bj)
	a = m.M
	b = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(ae))) = base.I64_extend_i32_u(h) | -498216206336
	g = *(*int32)(unsafe.Add(a, uint32(h&-1048576)))
	if g == 0 {
		r = h
		goto d
	}
	af = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if af != u {
		goto ad
	}
	bk = *(*int32)(unsafe.Add(a, uint32(g)+192))
	switch bk {
	case 0:
		goto ae
	case 1:
		goto af
	default:
	}
ad:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if bn != 1 {
		r = h
		goto d
	}
	bo = *(*int32)(unsafe.Add(a, uint32(u&-1048576)))
	if bo != 0 {
		r = h
		goto d
	}
	if af != 0 {
		goto ag
	}
ah:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = u
	bq = *(*int32)(unsafe.Add(a, uint32(g)+172))
	br = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(bq) < uint32(br) {
		r = h
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
	s = h
	goto g
aa:
	s = 0
	goto g
ab:
	bd = *(*int32)(unsafe.Add(a, uint32(v)+4))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+68))
	bf = m.G1
	bg = *(*int32)(unsafe.Add(a, uint32(bf+172)))
	if be != bg {
		goto c
	}
	goto ac
l:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	ag = 1
	if uint32(G) <= uint32(ag) {
		goto ai
	}
	ah = G
aj:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = ah
	s = h
	goto g
ae:
	bm = *(*int32)(unsafe.Add(a, uint32(g)+196))
	G = bm
	goto l
af:
	bl = *(*int32)(unsafe.Add(a, uint32(g)+196))
	G = bl + 1
	goto l
ai:
	ah = ag
	goto aj
ag:
	m.StepsLeft = b - 1
	bp = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if bp == 0 {
		goto Z
	}
	goto ah
Q:
	am = 0
	an = ai
	ao = n
	goto S
R:
	bu = *(*int32)(unsafe.Add(a, uint32(c)+64))
	bv = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(bu))) = bv
	H = 0
	goto k
}
func Fn1414(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aP, f, u, O, aQ, g, e, l, P, v, aR, aS, aT, aU, aV, aW int32
	var aX, aY, aZ, Q, w, R, h, a0, a1, d, a2, i, S, x, T, n int32
	var U, V, W, X, y, Y, Z, aa, a3, ab, ac, ad, ae, af, z, A int32
	var B, ag, a4, ah, ai, aj, C, D, ak, a5, a6, al, am, a7, a8, o int32
	var a9, an, ba, p, ao, bb, ap, aq, bc, bd, be, bf, bg, j, q, ar int32
	var E, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, as, c, br, bs, bt int32
	var k, at, F, au, r, av, aw, ax, ay, G, az, aA, aB, bu, aC, aD int32
	var aE, aF, aG, H, I, J, aH, bv, aI, aJ, aK, K, L, aL, bw, bx int32
	var aM, aN, by, bz, s, bA int32
	var t, aO, N int64
	_, _, _, _ = a9, bf, bg, bA
	aP = m.G0
	f = aP - 16
	m.G0 = f
	u = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if O != 0 {
		goto g
	}
	p = u
h:
	ao = 0
	if base.B2i32(p == ao)|base.B2i32(p == l0+24) == ao {
		goto i
	}
j:
	t = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(t) < 18446743571198377984 {
		goto a
	}
	j = base.I32_wrap_i64(t)
	q = j & -1048576
	ar = *(*int32)(unsafe.Add(a, uint32(q)))
	if ar == 0 {
		goto k
	}
	c = ar
l:
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = l0
	br = int32(*(*uint8)(unsafe.Add(a, uint32(c)+273)))
	if br != 1 {
		goto a
	}
	bs = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if l0 == bs {
		goto m
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bt == 0 {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	at = -2
	F = *(*int32)(unsafe.Add(a, uint32(f+12)))
	au = F * -480352335
	if uint32(au) <= 1 {
		goto n
	}
	r = au & at
o:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	aw = int32(uint32(r) >> (uint(av) % 32))
	ax = aw << 2
	ay = k + ax
	G = *(*int32)(unsafe.Add(a, uint32(ay)))
	if G == 0 {
		goto a
	}
	az = 32 - av
	if k != 0 {
		goto p
	}
	aA = 0
q:
	aB = k + aA<<2
	if r == G&-2 {
		goto r
	}
s:
	aC = -1
	aD = int32(int64(aC<<(uint(az)%32)) ^ int64(aC))
	aE = aD & (aw + 1)
	aF = k + aE<<2
	aG = *(*int32)(unsafe.Add(a, uint32(aF)))
	if aG == 0 {
		goto a
	}
	H = 2
	I = aG
	J = aE
	aH = aF
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == I&-2 {
		goto u
	}
v:
	aI = (H + J) & aD
	aJ = k + aI<<2
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK != 0 {
		H = H + 1
		I = aK
		J = aI
		aH = aJ
		goto t
	}
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return l0
g:
	aQ = m.G1
	g = u
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e = *(*int32)(unsafe.Add(a, uint32(g)))
	if e == 0 {
		goto b
	}
	l = e & -1048576
	P = *(*int32)(unsafe.Add(a, uint32(l)))
	if P == 0 {
		goto x
	}
	h = P
y:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = g
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if a0 != 1 {
		goto b
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(h)+156))
	if a1 == g {
		goto z
	}
	d = h + 128
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if a2 == 0 {
		goto b
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+8))
	S = -2
	x = *(*int32)(unsafe.Add(a, uint32(f+8)))
	T = x * -480352335
	if uint32(T) <= 1 {
		goto A
	}
	n = T & S
B:
	U = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	V = int32(uint32(n) >> (uint(U) % 32))
	W = V << 2
	X = i + W
	y = *(*int32)(unsafe.Add(a, uint32(X)))
	if y == 0 {
		goto b
	}
	Y = 32 - U
	if i != 0 {
		goto C
	}
	Z = 0
D:
	aa = i + Z<<2
	if n == y&-2 {
		goto E
	}
F:
	ab = -1
	ac = int32(int64(ab<<(uint(Y)%32)) ^ int64(ab))
	ad = ac & (V + 1)
	ae = i + ad<<2
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 0 {
		goto b
	}
	z = 2
	A = af
	B = ad
	ag = ae
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if n == A&-2 {
		goto H
	}
I:
	ah = (z + B) & ac
	ai = i + ah<<2
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	if aj != 0 {
		z = z + 1
		A = aj
		B = ah
		ag = ai
		goto G
	}
b:
	an = g + 4
	if uint32(an) < uint32(u+O<<2) {
		g = an
		goto w
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	p = ba
	goto h
x:
	v = *(*int32)(unsafe.Add(a, uint32(l)+32))
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v)+8))))
	if aR == 0 {
		goto b
	}
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l+int32(uint32(e)>>6)&16380-192)))))
	if int32(uint32(aS)>>(uint(int32(uint32(e)>>3))%32))&1 != 0 {
		w = e
		goto c
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(v)+16)))
	if aT == 1 {
		goto J
	}
K:
	aX = *(*int32)(unsafe.Add(a, uint32(v)+4))
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, aX, e, aZ)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(g)))
	if Q == 0 {
		goto b
	}
	w = Q
c:
	R = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if R == 0 {
		goto b
	}
	h = R
	goto y
J:
	aU = *(*int32)(unsafe.Add(a, uint32(l)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+68))
	aW = *(*int32)(unsafe.Add(a, uint32(aQ+172)))
	if aV != aW {
		w = e
		goto c
	}
	goto K
z:
	*(*int32)(unsafe.Add(a, uint32(h)+156)) = 0
	goto b
A:
	n = S
	goto B
C:
	Z = int32(1) << (uint(Y) % 32)
	goto D
d:
	if uint32(C) < 2 {
		goto b
	}
	if C&1 != 0 {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(D))) = 0
M:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	al = 1
	am = a6 - al
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	a8 = *(*int32)(unsafe.Add(a, uint32(d)+8))
	if a8 != 0 {
		goto N
	}
	o = 0
O:
	if base.B2i32(uint32(o) < 5)|base.B2i32(uint32(int32(uint32(o)>>2)) < uint32(am)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	a9 = Fn1135(m, d, int32(uint32(o)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
E:
	a3 = *(*int32)(unsafe.Add(a, uint32(W+aa)))
	if a3 == x {
		C = y
		D = X
		goto d
	}
	goto F
H:
	a4 = *(*int32)(unsafe.Add(a, uint32(aa+B<<2)))
	if a4 == x {
		C = A
		D = ag
		goto d
	}
	goto I
L:
	ak = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = ak
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = a5 + ak
	goto M
N:
	o = al << (uint(32-a7) % 32)
	goto O
i:
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ap = bb << 2
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bc = m.G1
	bd = *(*int32)(unsafe.Add(a, uint32(bc+160)))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+16))
	if be == 5 {
		goto P
	}
Q:
	bg = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aq)+48)), base.Ui32(ap)))
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto j
P:
	bf = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(aq)+56)), base.Ui32(ap)))
	goto Q
k:
	E = *(*int32)(unsafe.Add(a, uint32(q)+32))
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if bh == 0 {
		goto a
	}
	bi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(bi)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		N = t
		goto e
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if bj == 1 {
		goto R
	}
S:
	bo = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	bq = *(*int32)(unsafe.Add(a, uint32(bp<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, bo, j, bq)
	a = m.M
	b = m.StepsLeft
	aO = *(*int64)(unsafe.Add(a, uint32(l0)))
	if uint64(aO) < 18446743571198377984 {
		goto a
	}
	N = aO
e:
	as = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(N)&-1048576)))
	if as == 0 {
		goto a
	}
	c = as
	goto l
R:
	bk = *(*int32)(unsafe.Add(a, uint32(q)+4))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)+68))
	bm = m.G1
	bn = *(*int32)(unsafe.Add(a, uint32(bm+172)))
	if bl != bn {
		N = t
		goto e
	}
	goto S
m:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto a
n:
	r = at
	goto o
p:
	aA = int32(1) << (uint(az) % 32)
	goto q
f:
	if uint32(K) < 2 {
		goto a
	}
	if K&1 != 0 {
		goto T
	}
	*(*int32)(unsafe.Add(a, uint32(L))) = 0
U:
	bx = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aM = 1
	aN = bx - aM
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aN
	by = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	bz = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if bz != 0 {
		goto V
	}
	s = 0
W:
	if base.B2i32(uint32(s) < 5)|base.B2i32(uint32(int32(uint32(s)>>2)) < uint32(aN)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	bA = Fn1135(m, c, int32(uint32(s)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
r:
	bu = *(*int32)(unsafe.Add(a, uint32(ax+aB)))
	if bu == F {
		K = G
		L = ay
		goto f
	}
	goto s
u:
	bv = *(*int32)(unsafe.Add(a, uint32(aB+J<<2)))
	if bv == F {
		K = I
		L = aH
		goto f
	}
	goto v
T:
	aL = 1
	*(*int32)(unsafe.Add(a, uint32(L))) = aL
	bw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bw + aL
	goto U
V:
	s = aM << (uint(32-by) % 32)
	goto W
}
func Fn1471(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, i, l, r, I, J, K, L, N, e, s, O, t, P, Q, R int32
	var S, T, U, c, o, V, u, W, v, w, X, Y, x, y, Z, aa int32
	var h, d, z, ab, ac, ad, A, B, ae, af, ag, ah, f, n, p, q int32
	var k, ai, j, C, D, E, F int64
	var aj, ak, g, G float64
	H = m.G0
	i = H - 16
	m.G0 = i
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k&-4294967296 != -498216206336 {
		j = k
		goto d
	}
	l = base.I32_wrap_i64(k)
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	I = *(*int32)(unsafe.Add(a, uint32(r)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 25361976 {
		goto g
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if K&48 != 0 {
		j = k
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l)+8))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if N != 25437567 {
		j = k
		goto d
	}
	e = l
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if O&48 != 0 {
		goto i
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+8))
	P = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if P != 25437567 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e&-1048576)+4))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+672))
	S = *(*int32)(unsafe.Add(a, uint32(s)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	if R == T {
		goto k
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if U != 0 {
		h = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(e+16)))
	if c == 0 {
		h = c
		goto b
	}
	o = c & -1048576
	V = *(*int32)(unsafe.Add(a, uint32(o)))
	if V != 0 {
		h = c
		goto b
	}
	u = o - -64
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(c)>>6)&16380-256)))))
	v = int32(uint32(c) >> 3)
	if int32(uint32(W)>>(uint(v)%32))&1 != 0 {
		h = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+32))
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if X != 0 {
		goto l
	}
	Y = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if Y == 1 {
		h = c
		goto b
	}
	x = 1
	y = v&131071 + x
	Z = 0
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(y)>>3)&32764-256)))))
	if int32(uint32(aa)>>(uint(y)%32))&x == Z {
		h = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	h = c
b:
	d = h
c:
	if d != 0 {
		goto m
	}
n:
	if d == 0 {
		goto o
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	if ad == 25361976 {
		n = d
		goto f
	}
	ai = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	j = ai
d:
	A = 0
	if 18446743528248705024 <= uint64(j) {
		goto p
	}
	B = A
q:
	switch B {
	case 0, 2:
		f = 8463970
		goto a
	default:
	case 4:
		goto r
	case 6:
		goto s
	case 8:
		goto t
	case 10:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
e:
	m.G0 = i + 16
	m.StepsLeft = b
	return q
f:
	m.StepsLeft = b - 1
	Fn1383(m, n)
	a = m.M
	b = m.StepsLeft
	aj = *(*float64)(unsafe.Add(a, uint32(n+16)))
	ak = *(*float64)(unsafe.Add(a, uint32(n+32)))
	g = base.F64_div(base.F64_sub(aj, ak), float64(60000))
	C = base.I64_reinterpret_f64(g)
	D = C & 9223372036854775807
	E = 9218868437227405312
	p = 0
	if base.B2i32(C == int64(-9223372036854775807-1))|base.B2i32(D == E)|base.B2i32(uint64(E) < uint64(D))|base.B2i32(base.F64_ge(g, float64(-2.147483648e+09)) == p)|(base.B2i32(base.F64_le(g, float64(2.147483647e+09)) == p)|base.F64_ne(g, base.F64_trunc(g))) == p {
		goto z
	}
	if base.F64_ne(g, g) != 0 {
		goto A
	}
	G = g
B:
	F = base.I64_reinterpret_f64(G)
C:
	*(*int64)(unsafe.Add(a, uint32(l2))) = F
	q = 1
	goto e
g:
	n = l
	goto f
i:
	d = e
	goto c
j:
	d = e
	goto c
k:
	d = e
	goto c
l:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	d = c
	goto c
m:
	if d != e {
		e = d
		goto h
	}
	goto n
o:
	z = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, z, 1)
	a = m.M
	b = m.StepsLeft
	q = z
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = f
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8424034
	*(*int32)(unsafe.Add(a, uint32(i))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, i, 2)
	a = m.M
	b = m.StepsLeft
	q = A
	goto e
t:
	f = 8477382
	goto a
u:
	f = 8534366
	goto a
v:
	ae = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(j))))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	f = ah
	goto a
w:
	f = 8411591
	goto a
y:
	f = 8479425
	goto a
x:
	f = 8493787
	goto a
r:
	f = 8480040
	goto a
s:
	f = 8529440
	goto a
p:
	B = base.I32_wrap_i64(int64(uint64(j)>>32)) & 15
	goto q
z:
	F = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(g)) | -541165879296
	goto C
A:
	G = math.Float64frombits(uint64(0x7ff8000000000000))
	goto B
}
func Fn1507(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, d, l, t, K, L, N, O, P, f, u, Q, v, R, S, T int32
	var U, V, W, c, p, X, w, Y, x, y, Z, aa, z, A, ab, ac int32
	var h, e, B, ad, ae, af, C, D, ag, ah, ai, aj, g, E, F, q int32
	var ak, n, j int32
	var k, al, i, G, r, H, o, I int64
	var s float64
	J = m.G0
	d = J - 32
	m.G0 = d
	k = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if k&-4294967296 != -498216206336 {
		i = k
		goto e
	}
	l = base.I32_wrap_i64(k)
	t = *(*int32)(unsafe.Add(a, uint32(l)))
	K = *(*int32)(unsafe.Add(a, uint32(t)))
	L = *(*int32)(unsafe.Add(a, uint32(K)))
	if L == 25361976 {
		goto g
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if N&48 != 0 {
		i = k
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l)+8))
	P = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if P != 25437567 {
		i = k
		goto e
	}
	f = l
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)))
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(u)+4)))
	if Q&48 != 0 {
		goto i
	}
	v = *(*int32)(unsafe.Add(a, uint32(f)+8))
	R = *(*int32)(unsafe.Add(a, uint32(v)+4))
	if R != 25437567 {
		goto j
	}
	S = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	T = *(*int32)(unsafe.Add(a, uint32(S)+672))
	U = *(*int32)(unsafe.Add(a, uint32(u)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	if T == V {
		goto k
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(v)+9)))
	if W != 0 {
		h = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if c == 0 {
		h = c
		goto b
	}
	p = c & -1048576
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if X != 0 {
		h = c
		goto b
	}
	w = p - -64
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(c)>>6)&16380-256)))))
	x = int32(uint32(c) >> 3)
	if int32(uint32(Y)>>(uint(x)%32))&1 != 0 {
		h = c
		goto b
	}
	y = *(*int32)(unsafe.Add(a, uint32(p)+32))
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(y)+8))))
	if Z != 0 {
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if aa == 1 {
		h = c
		goto b
	}
	z = 1
	A = x&131071 + z
	ab = 0
	ac = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w+int32(uint32(A)>>3)&32764-256)))))
	if int32(uint32(ac)>>(uint(A)%32))&z == ab {
		h = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	h = c
b:
	e = h
d:
	if e != 0 {
		goto m
	}
n:
	if e == 0 {
		goto o
	}
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = *(*int32)(unsafe.Add(a, uint32(ae)))
	if af == 25361976 {
		E = e
		goto f
	}
	al = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	i = al
e:
	C = 0
	if 18446743528248705024 <= uint64(i) {
		goto p
	}
	D = C
q:
	switch D {
	case 0, 2:
		g = 8463970
		goto a
	default:
	case 4:
		goto r
	case 6:
		goto s
	case 8:
		goto t
	case 10:
		goto u
	case 12:
		goto v
	case 13:
		goto w
	case 14:
		goto x
	case 15:
		goto y
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = d + 32
	m.StepsLeft = b
	return j
f:
	s = *(*float64)(unsafe.Add(a, uint32(E+16)))
	if base.F64_ne(s, s) != 0 {
		goto z
	}
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = q
	ak = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	m.StepsLeft = b - 1
	n = Fn6851(m, l0, 25536296, 8637760, d+16)
	a = m.M
	b = m.StepsLeft
	if n == q {
		j = q
		goto c
	}
	G = base.I64_trunc_sat_f64_s(s)
	r = 1000
	H = base.I64_div_s(G, r)
	o = G - H*r
	*(*float64)(unsafe.Add(a, uint32(n+16))) = base.F64_convert_i64_s(o>>63 + H)
	if o < 0 {
		goto A
	}
	I = o
B:
	*(*int64)(unsafe.Add(a, uint32(n+24))) = I*1000000&4294967232 | -541165879296
	*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(n) | -498216206336
	j = 1
	goto c
g:
	E = l
	goto f
i:
	e = f
	goto d
j:
	e = f
	goto d
k:
	e = f
	goto d
l:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	e = c
	goto d
m:
	if e != f {
		f = e
		goto h
	}
	goto n
o:
	B = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, B, 1)
	a = m.M
	b = m.StepsLeft
	j = B
	goto c
a:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 8414587
	*(*int32)(unsafe.Add(a, uint32(d))) = 8503635
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, d, 2)
	a = m.M
	b = m.StepsLeft
	j = C
	goto c
t:
	g = 8477382
	goto a
u:
	g = 8534366
	goto a
v:
	ag = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)))
	g = aj
	goto a
w:
	g = 8411591
	goto a
y:
	g = 8479425
	goto a
x:
	g = 8493787
	goto a
r:
	g = 8480040
	goto a
s:
	g = 8529440
	goto a
p:
	D = base.I32_wrap_i64(int64(uint64(i)>>32)) & 15
	goto q
z:
	F = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 103, F, 1)
	a = m.M
	b = m.StepsLeft
	j = F
	goto c
A:
	I = o + r
	goto B
}
func Fn1553(m *base.Module, l0 int32, l1 int32, l2 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var c, b, e, n, o, p, q, g, h, r, s, t, u, i, f, v int32
	var w, x, y, z, A, B, C, D, E, F, G, H, I, J, K, L int32
	var N, j, O, P, k, Q, R, l, S int64
	_, _, _ = z, H, L
	c = m.G0
	b = c + -64
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	switch e & 7 {
	case 0:
		goto f
	default:
	case 4:
		goto g
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	N = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = N
	v = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(v)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	w = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if w == 0 {
		goto b
	}
	j = *(*int64)(unsafe.Add(a, uint32(b)+24))
	O = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if j == O {
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = j
b:
	x = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int32)(unsafe.Add(a, uint32(x)+12))
	m.StepsLeft = d - 1
	z = m.T0[y].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+32, l2)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = l2
	P = *(*int64)(unsafe.Add(a, uint32(l0)+40))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = P
	A = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	B = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if B == 0 {
		goto c
	}
	k = *(*int64)(unsafe.Add(a, uint32(b)+24))
	Q = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if k == Q {
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = k
c:
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 8500568
	R = *(*int64)(unsafe.Add(a, uint32(l0)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = R
	C = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+47)) = uint8(C)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = c + -17
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = c + -8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = c + -4
	m.StepsLeft = d - 1
	Fn3522(m, c+-40, c+-16, c+-52)
	a = m.M
	d = m.StepsLeft
	D = int32(*(*uint8)(unsafe.Add(a, uint32(b)+32)))
	if D == 0 {
		goto d
	}
	l = *(*int64)(unsafe.Add(a, uint32(b)+24))
	S = *(*int64)(unsafe.Add(a, uint32(b)+48))
	if l == S {
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = l
d:
	E = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if E != 0 {
		goto h
	}
i:
	I = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	if I != 0 {
		goto j
	}
k:
	m.G0 = b - -64
	m.StepsLeft = d
	return
e:
	if f == e {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = f
	goto a
g:
	h = 4
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e ^ h
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	s = *(*int32)(unsafe.Add(a, uint32(r)+28))
	m.StepsLeft = d - 1
	t = m.T0[s].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+-40, l2)
	a = m.M
	d = m.StepsLeft
	u = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if t != 0 {
		goto l
	}
	i = 2
m:
	f = i
	goto e
f:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	o = *(*int32)(unsafe.Add(a, uint32(n)+24))
	m.StepsLeft = d - 1
	p = m.T0[o].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+-40, l2)
	a = m.M
	d = m.StepsLeft
	q = *(*int32)(unsafe.Add(a, uint32(b)+24))
	if p != 0 {
		goto n
	}
	g = 2
o:
	f = g
	goto e
n:
	g = q
	goto o
l:
	i = u | h
	goto m
h:
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+12))
	m.StepsLeft = d - 1
	H = m.T0[G].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+52, 8457654)
	a = m.M
	d = m.StepsLeft
	goto i
j:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+12))
	m.StepsLeft = d - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l1, l0+56, 8457199)
	a = m.M
	d = m.StepsLeft
	goto k
}
func Fn1781(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, j, l, r, J, K, L, N, O, f, s, P, t, Q, R, S int32
	var T, U, V, c, o, W, u, X, v, w, Y, Z, x, y, aa, ab int32
	var h, d, z, ac, ad, ae, A, B, af, ag, ah, ai, g, C, p, q int32
	var i, aj, k, ak, n, D, E, F, G int64
	var e, H float64
	I = m.G0
	j = I - 16
	m.G0 = j
	i = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if 18446743536838639616 <= uint64(i) {
		goto g
	}
	n = i
h:
	if uint64(n) < 18446743528248705024 {
		goto i
	}
	e = base.F64_convert_i32_s(base.I32_wrap_i64(n))
j:
	D = base.I64_reinterpret_f64(e)
	E = D & 9223372036854775807
	F = 9218868437227405312
	p = 0
	if base.B2i32(D == int64(-9223372036854775807-1))|base.B2i32(E == F)|base.B2i32(uint64(F) < uint64(E))|base.B2i32(base.F64_ge(e, float64(-2.147483648e+09)) == p)|(base.B2i32(base.F64_le(e, float64(2.147483647e+09)) == p)|base.F64_ne(e, base.F64_trunc(e))) == p {
		goto k
	}
	if base.F64_ne(e, e) != 0 {
		goto l
	}
	H = e
m:
	G = base.I64_reinterpret_f64(H)
n:
	*(*int64)(unsafe.Add(a, uint32(l2))) = G
	q = 1
e:
	m.G0 = j + 16
	m.StepsLeft = b
	return q
g:
	if i&-4294967296 != -498216206336 {
		k = i
		goto d
	}
	l = base.I32_wrap_i64(i)
	r = *(*int32)(unsafe.Add(a, uint32(l)))
	J = *(*int32)(unsafe.Add(a, uint32(r)))
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K == 25377272 {
		goto o
	}
	L = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if L&48 != 0 {
		k = i
		goto d
	}
	N = *(*int32)(unsafe.Add(a, uint32(l)+8))
	O = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if O != 25437567 {
		k = i
		goto d
	}
	f = l
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	s = *(*int32)(unsafe.Add(a, uint32(f)))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(s)+4)))
	if P&48 != 0 {
		goto q
	}
	t = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if Q != 25437567 {
		goto r
	}
	R = *(*int32)(unsafe.Add(a, uint32(f&-1048576)+4))
	S = *(*int32)(unsafe.Add(a, uint32(R)+672))
	T = *(*int32)(unsafe.Add(a, uint32(s)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if S == U {
		goto s
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(t)+9)))
	if V != 0 {
		h = 0
		goto b
	}
	c = *(*int32)(unsafe.Add(a, uint32(f+16)))
	if c == 0 {
		h = c
		goto b
	}
	o = c & -1048576
	W = *(*int32)(unsafe.Add(a, uint32(o)))
	if W != 0 {
		h = c
		goto b
	}
	u = o - -64
	X = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(c)>>6)&16380-256)))))
	v = int32(uint32(c) >> 3)
	if int32(uint32(X)>>(uint(v)%32))&1 != 0 {
		h = c
		goto b
	}
	w = *(*int32)(unsafe.Add(a, uint32(o)+32))
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(w)+8))))
	if Y != 0 {
		goto t
	}
	Z = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if Z == 1 {
		h = c
		goto b
	}
	x = 1
	y = v&131071 + x
	aa = 0
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(y)>>3)&32764-256)))))
	if int32(uint32(ab)>>(uint(y)%32))&x == aa {
		h = c
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, c)
	a = m.M
	b = m.StepsLeft
	h = c
b:
	d = h
c:
	if d != 0 {
		goto u
	}
v:
	if d == 0 {
		goto w
	}
	ac = *(*int32)(unsafe.Add(a, uint32(d)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)))
	if ae == 25377272 {
		C = d
		goto f
	}
	aj = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	k = aj
d:
	A = 0
	if 18446743528248705024 <= uint64(k) {
		goto x
	}
	B = A
y:
	switch B {
	case 0, 2:
		g = 8463970
		goto a
	default:
	case 4:
		goto z
	case 6:
		goto A
	case 8:
		goto B
	case 10:
		goto C
	case 12:
		goto D
	case 13:
		goto E
	case 14:
		goto F
	case 15:
		goto G
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
f:
	ak = *(*int64)(unsafe.Add(a, uint32(C+16)))
	n = ak
	goto h
o:
	C = l
	goto f
q:
	d = f
	goto c
r:
	d = f
	goto c
s:
	d = f
	goto c
t:
	m.StepsLeft = b - 1
	Fn3537(m, c)
	a = m.M
	b = m.StepsLeft
	d = c
	goto c
u:
	if f != d {
		f = d
		goto p
	}
	goto v
w:
	z = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 124, z, 1)
	a = m.M
	b = m.StepsLeft
	q = z
	goto e
a:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = g
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8498308
	*(*int32)(unsafe.Add(a, uint32(j))) = 8464366
	m.StepsLeft = b - 1
	Fn11038(m, l0, 3, j, 2)
	a = m.M
	b = m.StepsLeft
	q = A
	goto e
B:
	g = 8477382
	goto a
C:
	g = 8534366
	goto a
D:
	af = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(k))))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)))
	g = ai
	goto a
E:
	g = 8411591
	goto a
G:
	g = 8479425
	goto a
F:
	g = 8493787
	goto a
z:
	g = 8480040
	goto a
A:
	g = 8529440
	goto a
x:
	B = base.I32_wrap_i64(int64(uint64(k)>>32)) & 15
	goto y
i:
	e = base.F64_reinterpret_i64(n)
	goto j
k:
	G = base.I64_extend_i32_u(base.I32_trunc_sat_f64_s(e)) | -541165879296
	goto n
l:
	H = math.Float64frombits(uint64(0x7ff8000000000000))
	goto m
}
func Fn1801(m *base.Module, l0 int32, l1 int32) float64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bf, o, B, as, bg, c, q, at, Q, bh, au, av, d, bi, bj, j int32
	var bk, f, r, aw, s, t, R, S, bl, T, ax, ay, g, C, az, k int32
	var U, V, aA, bm, u, aB, aC, W, X, D, Y, aD, aE, aF, aG, l int32
	var aH, aI, Z, aJ, bn, v, aK, aL, aa, h, E, F, aM, aN, aO, aP int32
	var aQ, bo, w, aR, aS, ab, ac, aT, ad, aU, ae, af, n, aV, bp, x int32
	var aW, aX, ag, ah, aY, ai, aZ, G, y, aj, bq, a0, H, a1, ak, br int32
	var e, z, al, bs, a2, i, am, a3, a4, a5, an, I, bt, ao, A, ap int32
	var bu, a6, J int32
	var a7, K, a8, L, N, a9, aq, O, P, bv, ba, bb, bw, bx, bc, ar float64
	var bd, p float64
	var be, by int64
	bf = m.G0
	o = bf - 16
	m.G0 = o
	if l1 == 1 {
		goto s
	}
	c = l0 + l1
	if l1 == 0 {
		d = l0
		goto d
	}
	q = l0
	at = l1
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*int8)(unsafe.Add(a, uint32(q))))
	if 0 <= Q {
		goto u
	}
	if Q != -96 {
		d = q
		goto d
	}
v:
	au = 1
	av = at - au
	if av != 0 {
		q = q + au
		at = av
		goto t
	}
	d = c
d:
	if c-d < 2 {
		goto e
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if bi != 48 {
		goto e
	}
	bj = m.G0
	j = bj - 16
	m.G0 = j
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(d)+1)))
	switch bk - 66 {
	case 0, 32:
		f = 2
		goto f
	default:
		a1 = 0
	case 13, 45:
		goto w
	case 22, 54:
		goto x
	}
y:
	m.G0 = j + 16
	if a1 == 0 {
		goto e
	}
	bw = *(*float64)(unsafe.Add(a, uint32(o)+8))
	p = bw
a:
	m.G0 = o + 16
	m.StepsLeft = b
	return p
s:
	B = int32(*(*int8)(unsafe.Add(a, uint32(l0))))
	as = B - 48
	if uint32(as&255) <= 9 {
		goto z
	}
	if 0 <= B {
		goto A
	}
	if B != -96 {
		goto k
	}
	p = float64(0)
	goto a
z:
	p = base.F64_convert_i32_u(as)
	goto a
k:
	p = math.Float64frombits(uint64(0x7ff8000000000000))
	goto a
A:
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[12]))))
	if bg == 0 {
		goto k
	}
	p = float64(0)
	goto a
u:
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[12]))))
	if bh != 0 {
		goto v
	}
	d = q
	goto d
e:
	ak = o + 4
	br = m.G0
	e = br - 48
	m.G0 = e
	if uint32(c) <= uint32(d) {
		i = d
		goto g
	}
	z = d
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	al = int32(*(*int8)(unsafe.Add(a, uint32(z))))
	if 0 <= al {
		goto C
	}
	if al != -96 {
		i = z
		goto g
	}
D:
	a2 = z + 1
	if a2 != c {
		z = a2
		goto B
	}
	i = c
g:
	am = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+40)) = uint16(am)
	be = 0
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = be
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 9221120237041090560
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = be
	a3 = 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a3
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = am
	a4 = c - i
	m.StepsLeft = b - 1
	bx = Fn10893(m, e+8, i, a4, e+a3)
	a = m.M
	b = m.StepsLeft
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if am < a5 {
		goto E
	}
	if uint32(a4) < 8 {
		goto h
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	I = i + (base.B2i32(an == 45) | base.B2i32(an == 43))
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	if base.B2i32(bt != 73)|base.B2i32(uint32(c-I) < 8) != 0 {
		goto h
	}
	by = *(*int64)(unsafe.Add(a, uint32(I)))
	if by != 8751735898823355977 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(ak))) = I + 8
	if an == 45 {
		goto F
	}
	bc = math.Float64frombits(uint64(0x7ff0000000000000))
G:
	ar = bc
l:
	m.G0 = e + 48
	ao = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if uint32(c) <= uint32(ao) {
		J = ao
		goto i
	}
	A = ao
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = int32(*(*int8)(unsafe.Add(a, uint32(A))))
	if 0 <= ap {
		goto I
	}
	if ap != -96 {
		J = A
		goto i
	}
J:
	a6 = A + 1
	if a6 != c {
		A = a6
		goto H
	}
	J = c
i:
	if J == c {
		goto K
	}
	bd = math.Float64frombits(uint64(0x7ff8000000000000))
L:
	p = bd
	goto a
f:
	r = d + 2
	aw = j + 12
	a7 = float64(0)
	if uint32(c) <= uint32(r) {
		goto M
	}
	s = r
	K = a7
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	R = t - 48
	S = 255
	bl = base.B2i32(uint32(R&S) < 10)
	if bl|base.B2i32(uint32((t&-33-65)&S) < 26) == 0 {
		goto O
	}
	if uint32(R&S) < 10 {
		T = R
		goto m
	}
	if uint32((t-65)&255) <= 25 {
		goto P
	}
	T = t - 87
m:
	ax = T & 255
	if f <= ax {
		g = s
		L = K
		goto n
	}
	a8 = base.F64_add(base.F64_mul(K, base.F64_convert_i32_u(f)), base.F64_convert_i32_u(ax))
	ay = s + 1
	if ay != c {
		s = ay
		K = a8
		goto N
	}
	g = c
	L = a8
n:
	*(*int32)(unsafe.Add(a, uint32(aw))) = g
	*(*float64)(unsafe.Add(a, uint32(j))) = L
	if base.F64_lt(L, float64(9.007199254740992e+15)) != 0 {
		goto b
	}
	if f == 10 {
		goto b
	}
	if f&(f-1) != 0 {
		goto b
	}
	C = f >> 1
	az = 0
	k = r
	U = az
	V = az
Q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if V != 0 {
		goto R
	}
	if k == g {
		goto S
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if aA != 95 {
		goto T
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	u = bm
	aB = k + 2
U:
	aC = u - 48
	if uint32(aC&255) < 10 {
		W = aC
		goto o
	}
	if uint32((u-65)&255) <= 25 {
		goto V
	}
	W = u - 87
o:
	X = aB
	D = W & 255
	Y = C
W:
	aD = Y >> 1
	if Y&D == 0 {
		k = X
		U = D
		V = aD
		goto Q
	}
	aE = X
	aF = D
	aG = aD
X:
	l = aE
	aH = aF
	aI = 53
	Z = aG
	N = float64(1)
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Z != 0 {
		goto Z
	}
	if l == g {
		P = N
		goto c
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if aJ != 95 {
		goto aa
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1)))
	v = bn
	aK = l + 2
ab:
	aL = v - 48
	if uint32(aL&255) < 10 {
		aa = aL
		goto p
	}
	if uint32((v-65)&255) <= 25 {
		goto ac
	}
	aa = v - 87
p:
	h = aK
	E = aa & 255
	F = C
ad:
	aM = F >> 1
	aN = F & E
	if aN != 0 {
		goto ae
	}
	a9 = float64(0)
af:
	aq = base.F64_add(base.F64_add(N, N), a9)
	aO = 1
	aP = aI - aO
	if uint32(aO) < uint32(aP) {
		l = h
		aH = E
		aI = aP
		Z = aM
		N = aq
		goto Y
	}
	if 1 < uint32(F) {
		goto ag
	}
	if h == g {
		P = aq
		goto c
	}
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if aQ != 95 {
		goto ah
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1)))
	w = bo
	aR = h + 2
ai:
	aS = w - 48
	if uint32(aS&255) < 10 {
		ab = aS
		goto q
	}
	if uint32((w-65)&255) <= 25 {
		goto aj
	}
	ab = w - 87
q:
	ac = ab & 255
	aT = aR
	ad = C
ak:
	aU = ac
	ae = 0
	af = ad
	n = aT
	O = float64(2)
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 2 <= uint32(af) {
		goto am
	}
	if n == g {
		goto an
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if aV != 95 {
		goto ao
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	x = bp
	aW = n + 2
ap:
	aX = x - 48
	if uint32(aX&255) < 10 {
		ag = aX
		goto r
	}
	if uint32((x-65)&255) <= 25 {
		goto aq
	}
	ag = x - 87
r:
	ah = ag & 255
	aY = aW
	ai = C
ar:
	aU = ah
	ae = ae | base.B2i32(ah&ai != 0)
	af = ai
	n = aY
	O = base.F64_add(O, O)
	goto al
x:
	f = 16
	goto f
w:
	f = 8
	goto f
as:
	G = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if r == G {
		goto at
	}
	if uint32(c) <= uint32(G) {
		H = G
		goto j
	}
	y = G
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aj = int32(*(*int8)(unsafe.Add(a, uint32(y))))
	if 0 <= aj {
		goto av
	}
	if aj != -96 {
		H = y
		goto j
	}
aw:
	a0 = y + 1
	if a0 != c {
		y = a0
		goto au
	}
	H = c
j:
	bv = *(*float64)(unsafe.Add(a, uint32(j)))
	if H == c {
		goto ax
	}
	ba = math.Float64frombits(uint64(0x7ff8000000000000))
ay:
	bb = ba
az:
	*(*float64)(unsafe.Add(a, uint32(o+8))) = bb
	a1 = 1
	goto y
b:
	goto as
c:
	*(*float64)(unsafe.Add(a, uint32(j))) = P
	goto b
M:
	*(*int32)(unsafe.Add(a, uint32(aw))) = r
	P = a7
	goto c
O:
	g = s
	L = K
	goto n
P:
	T = t - 55
	goto m
R:
	X = k
	D = U
	Y = V
	goto W
S:
	aE = g
	aF = U
	aG = 0
	goto X
T:
	u = aA
	aB = k + 1
	goto U
V:
	W = u - 55
	goto o
Z:
	h = l
	E = aH
	F = Z
	goto ad
aa:
	v = aJ
	aK = l + 1
	goto ab
ac:
	aa = v - 55
	goto p
ae:
	a9 = float64(1)
	goto af
ag:
	ac = E
	aT = h
	ad = aM
	goto ak
ah:
	w = aQ
	aR = h + 1
	goto ai
aj:
	ab = w - 55
	goto q
an:
	aZ = 0
	P = base.F64_mul(O, base.F64_add(aq, base.F64_convert_i32_u((base.B2i32(aN != aZ)|ae)&base.B2i32(ac&ad != aZ))))
	goto c
am:
	ah = aU
	aY = n
	ai = af >> 1
	goto ar
ao:
	x = aV
	aW = n + 1
	goto ap
aq:
	ag = x - 55
	goto r
at:
	bb = math.Float64frombits(uint64(0x7ff8000000000000))
	goto az
av:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(aj)+uint32(_consts[12]))))
	if bq != 0 {
		goto aw
	}
	H = y
	goto j
ax:
	ba = bv
	goto ay
C:
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(al)+uint32(_consts[12]))))
	if bs != 0 {
		goto D
	}
	i = z
	goto g
E:
	*(*int32)(unsafe.Add(a, uint32(ak))) = i + a5
	ar = bx
	goto l
h:
	*(*int32)(unsafe.Add(a, uint32(ak))) = d
	ar = float64(0)
	goto l
F:
	bc = math.Float64frombits(uint64(0xfff0000000000000))
	goto G
I:
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+uint32(_consts[12]))))
	if bu != 0 {
		goto J
	}
	J = A
	goto i
K:
	bd = ar
	goto L
}
func Fn1899(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, b, t, d, j, k, l, n, o, u, v, w, x, e, p, y int32
	var q, z, r, s, A, B, C, D, g int32
	var h, i, E, F int64
	f = m.G0
	b = f + -64
	m.G0 = b
	if uint32(l1) <= 1 {
		goto d
	}
	h = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if h&-17179869184 == -532575944704 {
		goto e
	}
	i = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	if i&-38654705664 != -532575944704 {
		goto f
	}
	if h&-4294967296 != -498216206336 {
		goto g
	}
	*(*uint32)(unsafe.Add(a, uint32(b)+56)) = uint32(h)
	p = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = p
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	q = f + -16
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = y
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = p
	E = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	*(*uint32)(unsafe.Add(a, uint32(b)+44)) = uint32(E)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + -28
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = -1
	m.StepsLeft = c - 1
	z = Fn6863(m, l0, f+-8, f+-20, f+-4)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		goto h
	}
c:
	s = 0
i:
	A = *(*int32)(unsafe.Add(a, uint32(b)+36))
	B = *(*int32)(unsafe.Add(a, uint32(b)+40))
	*(*int32)(unsafe.Add(a, uint32(A))) = B
	C = *(*int32)(unsafe.Add(a, uint32(b)+48))
	D = *(*int32)(unsafe.Add(a, uint32(b)+52))
	*(*int32)(unsafe.Add(a, uint32(C))) = D
	g = s
b:
	m.G0 = b - -64
	m.StepsLeft = c
	return g
d:
	t = m.G0
	d = t - 144
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 2
	j = d + 96
	m.StepsLeft = c - 1
	Fn1068(m, j, d+32)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l1
	k = d + 48
	m.StepsLeft = c - 1
	Fn1068(m, k, d+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8452466
	*(*int32)(unsafe.Add(a, uint32(d))) = 8498361
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = j
	m.StepsLeft = c - 1
	Fn1069(m, l0, 2, d)
	a = m.M
	c = m.StepsLeft
	m.G0 = d + 144
	g = 0
	goto b
e:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8428180
	if h&-519691042816 == -532575944704 {
		goto j
	}
	l = 8529440
k:
	*(*int32)(unsafe.Add(a, uint32(b))) = l
	m.StepsLeft = c - 1
	Fn11038(m, l0, 16, b, 1)
	a = m.M
	c = m.StepsLeft
	g = 0
	goto b
j:
	l = 8480040
	goto k
f:
	n = 0
	if 18446743528248705024 <= uint64(i) {
		goto l
	}
	o = n
m:
	switch o {
	case 0, 2:
		e = 8463970
		goto a
	default:
	case 4:
		goto n
	case 6:
		goto o
	case 8:
		goto p
	case 10:
		goto q
	case 12:
		goto r
	case 13:
		goto s
	case 14:
		goto t
	case 15:
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599859
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8479874
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 8498361
	m.StepsLeft = c - 1
	Fn11038(m, l0, 69, f+-48, 1)
	a = m.M
	c = m.StepsLeft
	g = n
	goto b
p:
	e = 8477382
	goto a
q:
	e = 8534366
	goto a
r:
	u = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(i))))
	v = *(*int32)(unsafe.Add(a, uint32(u)))
	w = *(*int32)(unsafe.Add(a, uint32(v)))
	x = *(*int32)(unsafe.Add(a, uint32(w)))
	e = x
	goto a
s:
	e = 8411591
	goto a
u:
	e = 8479425
	goto a
t:
	e = 8493787
	goto a
n:
	e = 8480040
	goto a
o:
	e = 8529440
	goto a
l:
	o = base.I32_wrap_i64(int64(uint64(i)>>32)) & 15
	goto m
g:
	*(*int64)(unsafe.Add(a, uint32(l2))) = h
	g = 1
	goto b
v:
	F = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l2))) = F
	s = 1
	goto i
h:
	r = *(*int32)(unsafe.Add(a, uint32(b)+60))
	if r == 0 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn11038(m, l0, r, 0, 1)
	a = m.M
	c = m.StepsLeft
	goto c
	goto c
}
func Fn2043(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, H, l, W, h, n, I, J, o, i, K, p, X, q int32
	var g, Y, L, Z, aa, r, s, ab, t, ac, ad, ae, af, ag, ah, ai int32
	var j, u, aj, v, w, N, c, d, O, P, x, y, ak, al, am, an int32
	var ao, ap, aq, ar, k, z, as, at, Q, A, B, e, f, C, R, S int32
	var au, T, U, V, D int32
	var av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH, aI int64
	E = 1
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F == 56 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h == 0 {
		goto l
	}
	if 19173961 < uint32(h) {
		goto m
	}
	n = 1
	I = h * 112
	J = h
	o = h<<(uint(n)%32) | base.B2i32(55 < uint32(n<<(uint(0-base.I32_clz(I-n))%32)-I))
n:
	i = o * 56
	m.StepsLeft = b - 1
	K = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if K != 0 {
		Q = J
		A = F
		B = K
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p&1 != 0 {
		goto o
	}
	X = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(X)
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return D
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = V
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = U
	D = 1
	goto a
f:
	if Q == 0 {
		goto p
	}
	e = B
	f = A
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aC = *(*int64)(unsafe.Add(a, uint32(f)+48))
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = aC
	aD = *(*int64)(unsafe.Add(a, uint32(f)+40))
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aD
	aE = *(*int64)(unsafe.Add(a, uint32(f)+32))
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aE
	aF = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aF
	aG = *(*int64)(unsafe.Add(a, uint32(f)+16))
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aG
	aH = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aH
	aI = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(e))) = aI
	C = 56
	R = f + C
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(R) < uint32(S+au*C) {
		e = e + C
		f = R
		goto q
	}
	T = S
r:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	U = B
	V = o
	goto g
o:
	x = 0
	y = p & -2
	ak = *(*int32)(unsafe.Add(a, uint32(y)+112))
	al = m.G1
	am = *(*int32)(unsafe.Add(a, uint32(al+172)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+112))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+968))
	if ao != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, ak+832)
	a = m.M
	b = m.StepsLeft
	switch x {
	case 0:
		goto s
	case 1:
		goto t
	case 2:
		goto u
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
h:
	N = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if N != 0 {
		goto v
	}
w:
	U = w
	V = E
	goto g
x:
	r = 0
	s = l & -2
	ab = *(*int32)(unsafe.Add(a, uint32(s)+112))
	t = 56
	ac = m.G1
	ad = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+112))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+968))
	if af != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, ab+832)
	a = m.M
	b = m.StepsLeft
	switch r {
	case 0:
		goto y
	case 1:
		goto z
	case 2:
		goto A
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
k:
	G = 56
	m.StepsLeft = b - 1
	H = Fn1061(m, G)
	a = m.M
	b = m.StepsLeft
	if H != 0 {
		v = G
		w = H
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&1 != 0 {
		goto x
	}
	W = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+73)) = uint8(W)
	m.StepsLeft = b
	return 0
m:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q&1 != 0 {
		goto B
	}
	aa = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+74)) = uint8(aa)
	m.StepsLeft = b
	return 0
l:
	J = 0
	o = E
	goto n
B:
	g = q & -2
	if g != 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return 0
C:
	Y = *(*int32)(unsafe.Add(a, uint32(g)+160))
	L = 1
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = Y + L
	m.StepsLeft = b - 1
	Fn1069(m, g, 129, 0)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(g)+160))
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = Z - L
	goto D
E:
	if u == 0 {
		D = r
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+4)))
	v = aj
	w = u
	goto h
i:
	goto E
c:
	u = 0
	goto i
d:
	if j != 0 {
		u = j
		goto i
	}
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, s)
	a = m.M
	b = m.StepsLeft
	goto c
y:
	m.StepsLeft = b - 1
	ai = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	j = ai
	goto d
A:
	m.StepsLeft = b - 1
	ah = Fn1064(m, r, t)
	a = m.M
	b = m.StepsLeft
	j = ah
	goto d
z:
	m.StepsLeft = b - 1
	ag = Fn1063(m, t, 1)
	a = m.M
	b = m.StepsLeft
	j = ag
	goto d
v:
	c = w
	d = v
F:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	av = *(*int64)(unsafe.Add(a, uint32(d)+48))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(d)+40))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aw
	ax = *(*int64)(unsafe.Add(a, uint32(d)+32))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(d)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = ay
	az = *(*int64)(unsafe.Add(a, uint32(d)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = az
	aA = *(*int64)(unsafe.Add(a, uint32(d)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = aA
	aB = *(*int64)(unsafe.Add(a, uint32(d)))
	*(*int64)(unsafe.Add(a, uint32(c))) = aB
	O = 56
	P = d + O
	if uint32(P) < uint32(v+N*56) {
		c = c + O
		d = P
		goto F
	}
	goto w
G:
	if z == 0 {
		D = x
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = as
	A = at
	B = z
	goto f
j:
	goto G
b:
	z = 0
	goto j
e:
	if k != 0 {
		z = k
		goto j
	}
	if y == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, y)
	a = m.M
	b = m.StepsLeft
	goto b
s:
	m.StepsLeft = b - 1
	ar = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	k = ar
	goto e
u:
	m.StepsLeft = b - 1
	aq = Fn1064(m, x, i)
	a = m.M
	b = m.StepsLeft
	k = aq
	goto e
t:
	m.StepsLeft = b - 1
	ap = Fn1063(m, i, 1)
	a = m.M
	b = m.StepsLeft
	k = ap
	goto e
p:
	T = A
	goto r
}
func Fn2194(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aM, g, J, K, i, L, r, s, ae, j, k, d, N, t, af, h int32
	var u, aN, v, aO, O, aP, aQ, P, aR, aS, ag, aT, aU, ah, w, ai int32
	var x, aj, y, z, ak, A, B, aV, aW, al, am, l, n, o, Q, R int32
	var aX, an, ao, C, D, p, S, aY, ap, aZ, T, U, V, aq, ar, as int32
	var W, at, X, au, av, aw, c, E, F, Y, e, f, a0, a1, a2, a3 int32
	var ax, ay, G, a4, a5, a6, az, aA, a7, a8, a9, ba, bb, aB, aC, aD int32
	var bc, aE, aF, aG, aH, Z, q, aa, H, bd, I, aI, be, bf, ab, bg int32
	var aJ, bh, bi, aK, ac, aL int32
	var ad, bj, bk, bl, bm int64
	_ = aX
	aM = m.G0
	g = aM - 16
	m.G0 = g
	J = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	K = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if K != 0 {
		goto g
	}
	p = J
h:
	if p == J+K*9 {
		goto c
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	aY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if S != aY {
		goto c
	}
	ap = 1
	aZ = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	T = 0
	if S == T {
		X = T
		goto d
	}
	U = p + ap
	V = aZ
	aq = S
i:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(U))))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(V))))
	if ar == as {
		goto j
	}
	X = ar - as
d:
	if X == 0 {
		aL = ap
		goto k
	}
c:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	ad = *(*int64)(unsafe.Add(a, uint32(l1)))
	au = base.I32_wrap_i64(ad)
	av = 0
	aw = base.B2i32(au == av)
	if aw|aw == av {
		goto l
	}
m:
	*(*uint8)(unsafe.Add(a, uint32(g)+7)) = uint8(ad)
	c = l0 + 20
	E = g + 7
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	Y = p - F
	e = base.I32_div_s(Y, int32(9))
	f = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if e == f {
		goto n
	}
	if f == 0 {
		goto o
	}
	az = 9
	aA = F + f*az
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(aA-az))))
	bk = *(*int64)(unsafe.Add(a, uint32(aA-8)))
	a8 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a8 == f {
		goto p
	}
	aB = F
	aC = f
q:
	aD = aC*9 + aB
	*(*uint8)(unsafe.Add(a, uint32(aD))) = uint8(a7)
	*(*int64)(unsafe.Add(a, uint32(aD)+1)) = bk
	bc = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = 1
	aF = bc + aE
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aF
	aG = f - aE
	if uint32(e) < uint32(aG) {
		goto r
	}
	ab = aF
s:
	if uint32(ab) <= uint32(e) {
		goto t
	}
	bg = *(*int32)(unsafe.Add(a, uint32(c)))
	aJ = bg + Y
	bm = *(*int64)(unsafe.Add(a, uint32(E)+1))
	*(*int64)(unsafe.Add(a, uint32(aJ)+1)) = bm
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(aJ))) = uint8(bh)
u:
	bi = *(*int32)(unsafe.Add(a, uint32(c)))
	ac = bi + Y
e:
	aL = base.B2i32(ac != 0)
k:
	m.G0 = g + 16
	m.StepsLeft = b
	return aL
g:
	i = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	L = *(*int32)(unsafe.Add(a, uint32(l1)))
	r = J
	s = K
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ae = 1
	j = int32(uint32(s) >> (uint(ae) % 32))
	k = r + j*9
	d = k + ae
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if L < N {
		goto w
	}
	t = N
x:
	if uint32(t) < 4 {
		goto y
	}
	af = t
	h = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	u = h + d
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	v = h + i
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aN != aO {
		l = 0
		goto a
	}
	O = 1
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(u+O))))
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(v+O))))
	if aP != aQ {
		l = O
		goto a
	}
	P = 2
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(u+P))))
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(v+P))))
	if aR != aS {
		l = P
		goto a
	}
	ag = 3
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(u+ag))))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(v+ag))))
	if aT != aU {
		goto A
	}
	ah = 4
	w = h + ah
	ai = af - ah
	if 3 < uint32(ai) {
		af = ai
		h = w
		goto z
	}
	x = w + i
	aj = w + k + 1
	y = w + d
B:
	z = t + d
	if z == y {
		n = x
		o = z
		goto b
	}
	ak = z - aj
	A = x
	B = y
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if aV != aW {
		goto D
	}
	al = 1
	am = B + al
	if am != z {
		A = A + al
		B = am
		goto C
	}
	n = x + ak
	o = y + ak
b:
	if n == i+L {
		C = r
		D = j
		goto f
	}
	if d+N == o {
		goto E
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	aX = base.B2i32(base.I32_extend8_s(Q) < base.I32_extend8_s(R))
	if base.I32_extend8_s(Q) < base.I32_extend8_s(R) {
		goto F
	}
	an = r
G:
	if base.I32_extend8_s(Q) < base.I32_extend8_s(R) {
		goto H
	}
	ao = j
I:
	C = an
	D = ao
f:
	if D != 0 {
		r = C
		s = D
		goto v
	}
	p = C
	goto h
a:
	n = l + i + h
	o = l + d + h
	goto b
A:
	l = 3
	goto a
w:
	t = L
	goto x
y:
	x = i
	aj = d
	y = d
	goto B
D:
	n = A
	o = B
	goto b
E:
	C = k + 9
	D = s + (j ^ -1)
	goto f
F:
	an = k + 9
	goto G
H:
	ao = s + (j ^ -1)
	goto I
j:
	W = 1
	at = aq - W
	if at != 0 {
		U = U + W
		V = V + W
		aq = at
		goto i
	}
	X = T
	goto d
l:
	base.MemoryCopy(m, g+8, base.I32_wrap_i64(int64(uint64(ad)>>32)), au)
	goto m
J:
	m.StepsLeft = b - 1
	Fn10874(m, q, H)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	m.StepsLeft = b - 1
	Fn10874(m, q-1, H)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.StepsLeft = b - 1
	Fn10874(m, e, ab)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	aK = 0
	m.StepsLeft = b - 1
	Fn10874(m, aK, aK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	a0 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if a0 == e {
		goto L
	}
	ax = F
	ay = e
M:
	G = ax + ay*9
	*(*int64)(unsafe.Add(a, uint32(G)+1)) = 0
	a4 = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a4)
	bj = *(*int64)(unsafe.Add(a, uint32(E)+1))
	*(*int64)(unsafe.Add(a, uint32(G)+1)) = bj
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = a6 + 1
	goto u
L:
	m.StepsLeft = b - 1
	a1 = Fn2206(m, c)
	a = m.M
	b = m.StepsLeft
	if a1 != 0 {
		a2 = *(*int32)(unsafe.Add(a, uint32(c)+4))
		a3 = *(*int32)(unsafe.Add(a, uint32(c)))
		ax = a3
		ay = a2
		goto M
	}
	ac = 0
	goto e
p:
	m.StepsLeft = b - 1
	a9 = Fn2206(m, c)
	a = m.M
	b = m.StepsLeft
	if a9 != 0 {
		ba = *(*int32)(unsafe.Add(a, uint32(c)))
		bb = *(*int32)(unsafe.Add(a, uint32(c)+4))
		aB = ba
		aC = bb
		goto q
	}
	ac = 0
	goto e
r:
	aH = 9
	Z = f*aH - aH
	q = aG
N:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aa = q - 1
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if uint32(H) <= uint32(aa) {
		goto K
	}
	if uint32(H) <= uint32(q) {
		goto J
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)))
	I = bd + Z
	bl = *(*int64)(unsafe.Add(a, uint32(I-8)))
	*(*int64)(unsafe.Add(a, uint32(I+1))) = bl
	aI = 9
	be = int32(*(*uint8)(unsafe.Add(a, uint32(I-aI))))
	*(*uint8)(unsafe.Add(a, uint32(I))) = uint8(be)
	if uint32(e) < uint32(aa) {
		Z = Z - aI
		q = aa
		goto N
	}
	bf = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = bf
	goto s
}
func Fn2279(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var S, d, T, g, U, l, n, V, W, e, i, X, Y, Z, aa, ab int32
	var o, f, p, ac, ad, q, r, s, ae, t, af, ag, ah, u, v, w int32
	var x, ai, aj, ak, al, b, am, j, y, an, z, A, B, C, ao, ap int32
	var D, E, aq, F, ar, as, h, G, H, at, I, au, J, K, av, aw int32
	var ax, L, N, O, ay, az, aA, aB, P, aC, Q, R, aD, aE, aF, k int32
	S = m.G0
	d = S - 16
	m.G0 = d
	T = *(*int32)(unsafe.Add(a, uint32(l1)))
	g = *(*int32)(unsafe.Add(a, uint32(T)))
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	l = 48
	if U&l == l {
		goto c
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aj = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if ai != ak {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aA
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = g
	aB = *(*int32)(unsafe.Add(a, uint32(g)+4))
	P = int32(uint32(aB)>>6) & 31
	if uint32(P) <= 16 {
		goto e
	}
	Q = 25
f:
	R = 0
	m.StepsLeft = c - 1
	aD = Fn1633(m, l0, Q&255, R, d+8, R)
	a = m.M
	c = m.StepsLeft
	aE = *(*int32)(unsafe.Add(a, uint32(d)))
	aF = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aE))) = aF
	k = aD
a:
	m.G0 = d + 16
	m.StepsLeft = c
	return k
c:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = n
	V = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(V)
	*(*int64)(unsafe.Add(a, uint32(d))) = 0
	W = m.G0
	e = W - 16
	m.G0 = e
	i = *(*int32)(unsafe.Add(a, _consts[9]))
	if i == n {
		goto b
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+56)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+12))
	if i != aa {
		goto b
	}
	m.StepsLeft = c - 1
	ab = Fn5435(m, l0, d)
	a = m.M
	c = m.StepsLeft
	x = ab
g:
	m.G0 = e + 16
	k = x
	goto a
h:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
b:
	o = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if o == 45 {
		goto i
	}
	f = o
j:
	if base.B2i32(28 <= uint32(f))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(f)%32))&1 == 0) != 0 {
		goto h
	}
	p = 0
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ad = *(*int32)(unsafe.Add(a, uint32(f<<2)+uint32(_consts[13])))
	m.StepsLeft = c - 1
	q = Fn5881(m, l0, 25377512, ac, i, ad, p)
	a = m.M
	c = m.StepsLeft
	r = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = r
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = q
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = e + 4
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = s
	if q != 0 {
		goto k
	}
	u = p
	v = s
	w = r
l:
	*(*int32)(unsafe.Add(a, uint32(w))) = v
	x = u
	goto g
i:
	f = 2
	goto j
k:
	ae = *(*int32)(unsafe.Add(a, uint32(d)))
	t = 0
	m.StepsLeft = c - 1
	af = Fn1633(m, l0, f, base.B2i32(ae != t), e+12, t)
	a = m.M
	c = m.StepsLeft
	ag = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ah = *(*int32)(unsafe.Add(a, uint32(e)+8))
	u = af
	v = ah
	w = ag
	goto l
d:
	al = m.G0
	b = al - 32
	m.G0 = b
	am = *(*int32)(unsafe.Add(a, uint32(l1)))
	j = *(*int32)(unsafe.Add(a, uint32(am)))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l0 + 44
	y = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = y
	an = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b + 4
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = an
	z = *(*int32)(unsafe.Add(a, uint32(j)+4))
	A = int32(uint32(z)>>6) & 31
	B = *(*int32)(unsafe.Add(a, uint32(j)+8))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if y == 0 {
		goto m
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 20
	D = 0
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25457504
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ap
	m.StepsLeft = c - 1
	E = Fn5879(m, l0, 25377512, C, b+28)
	a = m.M
	c = m.StepsLeft
	if E != 0 {
		goto n
	}
	F = D
o:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+20))
	as = *(*int32)(unsafe.Add(a, uint32(b)+24))
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	h = F
p:
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	G = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = H
	if h == 0 {
		goto q
	}
	at = *(*int32)(unsafe.Add(a, uint32(h)+4))
	I = int32(uint32(at)>>6) & 31
	if uint32(I) <= 16 {
		goto r
	}
	J = 25
s:
	K = 0
	m.StepsLeft = c - 1
	av = Fn1633(m, l0, J&255, K, b+24, K)
	a = m.M
	c = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ax = *(*int32)(unsafe.Add(a, uint32(b)+20))
	L = av
	N = ax
	O = aw
t:
	*(*int32)(unsafe.Add(a, uint32(O))) = N
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	az = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	m.G0 = b + 32
	k = L
	goto a
m:
	m.StepsLeft = c - 1
	ao = Fn5881(m, l0, 25377512, C, 0, A, B)
	a = m.M
	c = m.StepsLeft
	h = ao
	goto p
n:
	m.StepsLeft = c - 1
	aq = Fn5880(m, l0, E, A, b+12, z&15, B, 0)
	a = m.M
	c = m.StepsLeft
	F = aq
	goto o
q:
	L = 0
	N = H
	O = G
	goto t
r:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(I)+uint32(_consts[14]))))
	J = au
	goto s
e:
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(P)+uint32(_consts[14]))))
	Q = aC
	goto f
}
func Fn2326(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32, l7 int32, l8 int32, l9 int32, l10 int32, l11 int32, l12 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, y, u, e, l, f, R, z, n, S, A, B, v, o, w, C int32
	var T, D, U, E, F, p, q, V, G, r, W, H, x, I, X, J int32
	var Y, K, L, Z, N, aa, O, g, h, i, j, k, d, ab, s, ac int32
	var ad, t, ae int32
	var P, Q int64
	_ = S
	c = 0
	y = l8 + 1
	if uint32(l9) <= uint32(y) {
		d = c
		goto a
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	e = (u - 48) & 255
	if uint32(e) <= 9 {
		goto e
	}
	p = 8
	q = 4
	switch u - 36 {
	case 0:
		goto f
	case 1, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23:
		d = c
		goto a
	case 2:
		goto g
	case 3:
		goto h
	case 24:
		goto i
	default:
	}
	if u == 96 {
		g = l1
		h = l2
		i = q
		j = p
		k = c
		goto b
	}
	d = c
a:
	m.StepsLeft = b
	return d
j:
	ad = m.G0
	t = ad - 16
	m.G0 = t
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(t))) = x
	m.StepsLeft = b - 1
	ae = Fn10873(m, 8584077, t)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = ae
	base.Wasm_trap_unreachable()
	for {
	}
k:
	ab = m.G0
	s = ab - 16
	m.G0 = s
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(s))) = w
	m.StepsLeft = b - 1
	ac = Fn10873(m, 8584077, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = ac
	base.Wasm_trap_unreachable()
	for {
	}
c:
	d = 1
	goto a
e:
	l = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(l) < uint32(e) {
		d = c
		goto a
	}
	f = l8 + 2
	if uint32(l9) <= uint32(f) {
		v = f
		o = e
		goto d
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	z = (R - 48) & 255
	if 9 < uint32(z) {
		v = f
		o = e
		goto d
	}
	n = e*10 + z
	S = base.B2i32(uint32(l) < uint32(n))
	if uint32(l) < uint32(n) {
		goto l
	}
	A = n
m:
	if uint32(l) < uint32(n) {
		goto n
	}
	B = l8 + 3
o:
	v = B
	o = A
d:
	if o == 0 {
		d = c
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l11))) = v - l8
	w = o - 1
	C = *(*int32)(unsafe.Add(a, uint32(l4)+8))
	if uint32(C) <= uint32(w) {
		goto k
	}
	T = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	P = *(*int64)(unsafe.Add(a, uint32(T+w<<3)))
	if P&-4294967296 != -523986010112 {
		goto p
	}
	E = l0
	F = 0
q:
	*(*int32)(unsafe.Add(a, uint32(l10)+8)) = F
	*(*int32)(unsafe.Add(a, uint32(l10))) = E
	*(*int32)(unsafe.Add(a, uint32(l10)+4)) = 0
	goto c
l:
	A = e
	goto m
n:
	B = f
	goto o
p:
	D = base.I32_wrap_i64(P)
	U = *(*int32)(unsafe.Add(a, uint32(D)+4))
	E = D
	F = U
	goto q
b:
	*(*int32)(unsafe.Add(a, uint32(l10))) = g
	*(*int32)(unsafe.Add(a, uint32(i+l10))) = k
	*(*int32)(unsafe.Add(a, uint32(l10+j))) = h
	*(*int32)(unsafe.Add(a, uint32(l11))) = 2
	goto c
h:
	O = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if uint32(O) <= uint32(l3) {
		goto r
	}
	g = l1
	h = O - l3
	i = q
	j = p
	k = l3
	goto b
g:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	g = l0
	h = aa
	i = q
	j = p
	k = c
	goto b
f:
	g = l6
	h = 1
	i = q
	j = p
	k = l8 - l7
	goto b
i:
	V = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if V == 0 {
		d = c
		goto a
	}
	G = 2
	if uint32(l9) <= uint32(l8+G) {
		d = c
		goto a
	}
	r = G
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l8+r))))
	if W != 62 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(l11))) = r + 1
	x = *(*int32)(unsafe.Add(a, uint32(l12)))
	I = *(*int32)(unsafe.Add(a, uint32(l5)+8))
	if uint32(I) <= uint32(x) {
		goto j
	}
	X = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	Q = *(*int64)(unsafe.Add(a, uint32(X+x<<3)))
	if Q&-4294967296 != -523986010112 {
		goto u
	}
	K = l0
	L = 0
v:
	*(*int32)(unsafe.Add(a, uint32(l10)+8)) = L
	*(*int32)(unsafe.Add(a, uint32(l10))) = K
	*(*int32)(unsafe.Add(a, uint32(l10)+4)) = 0
	Z = *(*int32)(unsafe.Add(a, uint32(l12)))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(l12))) = Z + N
	m.StepsLeft = b
	return N
t:
	H = r + 1
	if l8+H != l9 {
		r = H
		goto s
	}
	d = c
	goto a
u:
	J = base.I32_wrap_i64(Q)
	Y = *(*int32)(unsafe.Add(a, uint32(J)+4))
	K = J
	L = Y
	goto v
r:
	g = l0
	h = 0
	i = 8
	j = 4
	k = c
	goto b
}
func Fn2443(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, af, ag, ah, ai, x, y, f, aj, g, z, h, A, B, C, D int32
	var i, E, F, j, G, k, l, H, ak, n, I, J, al, am, K, an int32
	var ao, L, ap, aq, N, O, ar, o, P, Q, as, R, S, p, at, q int32
	var T, r, U, V, W, X, s, Y, Z, t, aa, u, v, ab, au, w int32
	var ac, c, av, ad, ae, aw, d int32
	var ax, ay int64
	e = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(af) < 2 {
		d = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al == 1 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	N = 32 - aq
	O = int32(1) << (uint(N) % 32)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if ar != 0 {
		goto e
	}
	o = 0
f:
	if uint32(L+ap) < uint32(int32(uint32(o*3)>>2)) {
		c = J
		goto b
	}
	P = 2
	if uint32(L) < uint32(int32(uint32(o)>>(uint(P)%32))) {
		goto g
	}
	Q = O
h:
	m.StepsLeft = b - 1
	as = Fn2367(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	if as == 2 {
		d = e
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	S = 32 - R
	p = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(uint32(at) >> (uint(R) % 32))
	T = 2
	r = p + q<<(uint(T)%32)
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(U) < uint32(T) {
		goto i
	}
	W = -1
	X = r
	s = 1
	Y = q
	Z = U
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Z | t
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	u = (s + Y) & int32(int64(W<<(uint(S)%32))^int64(W))
	v = aa + u<<2
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(t) < uint32(ab) {
		X = v
		s = s + t
		Y = u
		Z = ab
		goto j
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	w = v
	ac = aa + int32(1)<<(uint(32-au)%32)<<2 + u<<4
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	c = w
b:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	ax = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = ax
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = ay
	ae = 1
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aw + ae
	d = ae
a:
	m.StepsLeft = b
	return d
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	m.StepsLeft = b - 1
	ai = Fn2367(m, l0, int32(1)<<(uint(32-ah)%32))
	a = m.M
	b = m.StepsLeft
	if ai == 2 {
		d = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	y = 32 - x
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = int32(uint32(aj) >> (uint(x) % 32))
	z = 2
	h = f + g<<(uint(z)%32)
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(A) < uint32(z) {
		goto l
	}
	C = -1
	D = h
	i = 1
	E = g
	F = A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = F | j
	G = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	k = (i + E) & int32(int64(C<<(uint(y)%32))^int64(C))
	l = G + k<<2
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(j) < uint32(H) {
		D = l
		i = i + j
		E = k
		F = H
		goto m
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	n = l
	I = G + int32(1)<<(uint(32-ak)%32)<<2 + k<<4
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	c = n
	goto b
l:
	if f != 0 {
		goto o
	}
	B = 0
p:
	n = h
	I = f + B<<2 + g<<4
	goto n
o:
	B = int32(1) << (uint(y) % 32)
	goto p
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = am - K
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = an | K
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = ao
	goto b
e:
	o = O
	goto f
g:
	Q = P << (uint(N) % 32)
	goto h
i:
	if p != 0 {
		goto q
	}
	V = 0
r:
	w = r
	ac = p + V<<2 + q<<4
	goto k
q:
	V = int32(1) << (uint(S) % 32)
	goto r
}
func Fn2455(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aN, g, o, H, aO, I, aP, J, K, L, aQ, aR, N, d, O, P int32
	var Q, p, R, S, h, q, r, T, aS, U, V, s, W, X, t, u int32
	var Y, Z, aT, v, aa, ab, e, aU, w, i, aV, ac, ad, ae, x, aW int32
	var j, aX, aY, aZ, a0, a1, af, ag, ah, ai, aj, y, ak, a2, z, a3 int32
	var a4, a5, al, am, a6, a7, an, a8, ao, ap, aq, a9, ba, A, bb, bc int32
	var c, bd, k, be, f, ar, B, as, l, at, C, au, D, av, aw, ax int32
	var ay, bf, az, aA, aB, aC, aD, E, F, G, aE, aF, bg, aG, aH, aI int32
	var aJ, aK, aL, bh, bi, n, bj, bk, bl int32
	var aM int64
	_ = bk
	aN = m.G0
	g = aN - 16
	m.G0 = g
	o = l0 & -1048576
	H = *(*int32)(unsafe.Add(a, uint32(o)+32))
	aO = *(*int32)(unsafe.Add(a, uint32(H)+12))
	if aO != 4 {
		goto d
	}
	I = o - -64
	aP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(l0)>>6)&16380-256)))))
	J = int32(uint32(l0) >> 3)
	if int32(uint32(aP)>>(uint(J)%32))&1 != 0 {
		goto d
	}
	K = 1
	L = J&131071 + K
	aQ = 0
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I+int32(uint32(L)>>3)&32764-256)))))
	if int32(uint32(aR)>>(uint(L)%32))&K == aQ {
		goto b
	}
d:
	N = *(*int32)(unsafe.Add(a, uint32(H)+1324))
	d = *(*int32)(unsafe.Add(a, uint32(N)+48))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(N)+40)))
	P = 32 - O
	if d != 0 {
		goto h
	}
	Q = 0
i:
	p = d + Q<<2
	R = -2
	S = l0 * -480352335
	if uint32(S) <= 1 {
		goto j
	}
	h = S & R
k:
	q = int32(uint32(h) >> (uint(O) % 32))
	r = p + q<<3
	T = *(*int32)(unsafe.Add(a, uint32(d+q<<2)))
	if T == 0 {
		e = r
		goto c
	}
	if h == T&-2 {
		goto l
	}
m:
	U = -1
	V = int32(int64(U<<(uint(P)%32)) ^ int64(U))
	s = V & (q + 1)
	W = p + s<<3
	X = *(*int32)(unsafe.Add(a, uint32(d+s<<2)))
	if X == 0 {
		e = W
		goto c
	}
	t = 2
	u = W
	Y = s
	Z = X
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if h == Z&-2 {
		goto o
	}
p:
	v = (t + Y) & V
	aa = p + v<<3
	ab = *(*int32)(unsafe.Add(a, uint32(d+v<<2)))
	if ab != 0 {
		t = t + 1
		u = aa
		Y = v
		Z = ab
		goto n
	}
	e = aa
c:
	aU = *(*int32)(unsafe.Add(a, uint32(e)+4))
	aM = *(*int64)(unsafe.Add(a, uint32(aU+16)))
	w = base.I32_wrap_i64(aM)
	if aM&-4294967296 != -523986010112 {
		goto q
	}
	i = 0
r:
	aV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	ac = aV - 1
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = ac
	if ac != 0 {
		goto b
	}
	ad = 1
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ae&3 != 0 {
		z = ad
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(ae)+24))
	if x == 0 {
		z = ad
		goto e
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(x)+44)))
	if aW&1 != 0 {
		goto s
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	z = base.B2i32(a2 == 0)
e:
	a3 = *(*int32)(unsafe.Add(a, uint32(w)))
	if a3|base.B2i32(z == 0) != 0 {
		goto b
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if a4 != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = l0
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+45)))
	if a5&8 == 0 {
		goto b
	}
	al = 0
	am = l0 & -1048576
	a6 = *(*int32)(unsafe.Add(a, uint32(am)+32))
	a7 = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	if a7 != 4 {
		A = al
		goto f
	}
	an = am - -64
	a8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an+int32(uint32(l0)>>6)&16380-256)))))
	ao = int32(uint32(l0) >> 3)
	if int32(uint32(a8)>>(uint(ao)%32))&1 != 0 {
		A = al
		goto f
	}
	ap = 1
	aq = ao&131071 + ap
	a9 = 0
	ba = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an+int32(uint32(aq)>>3)&32764-256)))))
	A = base.B2i32(int32(uint32(ba)>>(uint(aq)%32))&ap == a9)
f:
	if A != 0 {
		goto b
	}
	bb = *(*int32)(unsafe.Add(a, uint32(o)+32))
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+1324))
	c = bc + 32
	bd = m.G0
	k = bd - 16
	m.G0 = k
	be = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if be == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ar = -2
	B = *(*int32)(unsafe.Add(a, uint32(g+12)))
	as = B * -480352335
	if uint32(as) <= 1 {
		goto t
	}
	l = as & ar
u:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	C = int32(uint32(l) >> (uint(at) % 32))
	au = f + C<<2
	D = *(*int32)(unsafe.Add(a, uint32(au)))
	if D == 0 {
		goto a
	}
	av = 32 - at
	if f != 0 {
		goto v
	}
	aw = 0
w:
	ax = f + aw<<2
	if l == D&-2 {
		goto x
	}
y:
	az = -1
	aA = int32(int64(az<<(uint(av)%32)) ^ int64(az))
	aB = aA & (C + 1)
	aC = f + aB<<2
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	if aD == 0 {
		goto a
	}
	E = 2
	F = aB
	G = aD
	aE = aC
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if l == G&-2 {
		goto A
	}
B:
	aG = (E + F) & aA
	aH = f + aG<<2
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	if aI != 0 {
		E = E + 1
		F = aG
		G = aI
		aE = aH
		goto z
	}
a:
	m.G0 = k + 16
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bl & -2049
b:
	m.G0 = g + 16
	m.StepsLeft = b
	return
h:
	Q = int32(1) << (uint(P) % 32)
	goto i
j:
	h = R
	goto k
l:
	aS = *(*int32)(unsafe.Add(a, uint32(r)))
	if aS == l0 {
		e = r
		goto c
	}
	goto m
o:
	aT = *(*int32)(unsafe.Add(a, uint32(u)))
	if aT == l0 {
		e = u
		goto c
	}
	goto p
q:
	i = w
	goto r
s:
	j = *(*int32)(unsafe.Add(a, uint32(x)))
	aX = *(*int32)(unsafe.Add(a, uint32(j)))
	aY = *(*int32)(unsafe.Add(a, uint32(j)+8))
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(j)+28)))
	a0 = *(*int32)(unsafe.Add(a, uint32(j&-1048576)+4))
	a1 = 1
	*(*uint8)(unsafe.Add(a, uint32(a0)+uint32(_consts[15]))) = uint8(a1)
	af = aZ & 31
	ag = aX - af
	ah = 0
	ai = *(*int32)(unsafe.Add(a, _consts[16]))
	aj = ah - ai
	y = aj & ag
	ak = *(*int32)(unsafe.Add(a, _consts[17]))
	if base.B2i32(uint32(ak) <= uint32(y))&base.B2i32(uint32((ag+(af+aY)+ai+(y^-1))&aj+y) <= uint32(ak+146800640)) == ah {
		goto C
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8611950
	base.Wasm_trap_unreachable()
	for {
	}
C:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8587849
	base.Wasm_trap_unreachable()
	for {
	}
t:
	l = ar
	goto u
v:
	aw = int32(1) << (uint(av) % 32)
	goto w
g:
	if uint32(aJ) < 2 {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = base.I64_extend_i32_u(aL) | base.I64_extend_i32_u(aK)<<32
	m.StepsLeft = b - 1
	Fn2547(m, c, k+8)
	a = m.M
	b = m.StepsLeft
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	bi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if bi != 0 {
		goto D
	}
	n = 0
E:
	if uint32(n) < 5 {
		goto a
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uint32(int32(uint32(n)>>2)) < uint32(bj) {
		goto a
	}
	m.StepsLeft = b - 1
	bk = Fn2503(m, c, int32(uint32(n)>>1), 0)
	a = m.M
	b = m.StepsLeft
	goto a
x:
	ay = ax + C<<3
	bf = *(*int32)(unsafe.Add(a, uint32(ay)))
	if bf == B {
		aJ = D
		aK = au
		aL = ay
		goto g
	}
	goto y
A:
	aF = ax + F<<3
	bg = *(*int32)(unsafe.Add(a, uint32(aF)))
	if bg == B {
		aJ = G
		aK = aE
		aL = aF
		goto g
	}
	goto B
D:
	n = int32(1) << (uint(32-bh) % 32)
	goto E
}
func Fn2500(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var o, I, b, J, K, e, L, N, f, O, g, p, h, P, i, q int32
	var Q, r, R, s, t, u, d, S, T, j, U, V, W, X, k, Y int32
	var Z, v, w, aa, ab, ac, x, y, z, ad, ae, af, ag, ah, ai, aj int32
	var A, ak, al, l int32
	var am, B, C, D, E, an, ao, n, F, G, H, ap int64
	o = 0
	I = m.G0
	b = I - 112
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if J < 2 {
		l = o
		goto c
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if K == 0 {
		l = o
		goto c
	}
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	e = l1 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = e
	L = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = L
	m.StepsLeft = c - 1
	N = Fn6741(m, l1, b+32)
	a = m.M
	c = m.StepsLeft
	if N != 0 {
		goto d
	}
	A = 0
e:
	ak = *(*int32)(unsafe.Add(a, uint32(b)+24))
	al = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	l = A
c:
	m.G0 = b + 112
	m.StepsLeft = c
	return l
d:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 0
	f = l1 + 1104
	O = *(*int32)(unsafe.Add(a, uint32(l1)+1104))
	if f == O {
		goto f
	}
g:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	h = l1 + 1128
	P = *(*int32)(unsafe.Add(a, uint32(l1)+1128))
	if h == P {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	am = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+72)))
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	r = b + 8
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = r
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = Q
	B = -498216206336
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = am | B
	C = int64(*(*uint32)(unsafe.Add(a, uint32(l0)+12)))
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = b + 96
	if C == 0 {
		goto j
	}
	D = C | B
k:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = D
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = r
	R = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = b + 60
	E = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = E
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = E
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = l1 + 56
	s = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(s)
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = R
	an = *(*int64)(unsafe.Add(a, uint32(b)+32))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = an
	t = 16
	u = b + t
	d = b + 40
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	ao = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(S-t))) = ao
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	n = *(*int64)(unsafe.Add(a, uint32(b+104)))
	*(*int64)(unsafe.Add(a, uint32(T-8))) = n
	if n&-4294967296 != -498216206336 {
		goto b
	}
	j = base.I32_wrap_i64(n)
	U = *(*int32)(unsafe.Add(a, uint32(j)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(W)+6)))
	if X&2 == 0 {
		goto b
	}
	F = *(*int64)(unsafe.Add(a, uint32(u)))
	if F&-4294967296 != -498216206336 {
		goto a
	}
	k = base.I32_wrap_i64(F)
	Y = *(*int32)(unsafe.Add(a, uint32(k)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	v = *(*int32)(unsafe.Add(a, uint32(Z)))
	if base.B2i32(v != 25515568)&base.B2i32(v != 25515592) != 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(k+16)))
	if G&96 != 0 {
		goto a
	}
	w = base.I32_wrap_i64(G)
	if w&128|base.B2i32(w&7 == 6) != 0 {
		goto a
	}
	H = int64(*(*uint32)(unsafe.Add(a, uint32(k+32))))
	if H == 0 {
		goto a
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(H))+8)))
	if aa&14 == 0 {
		goto b
	}
a:
	ab = *(*int32)(unsafe.Add(a, uint32(d)))
	ac = *(*int32)(unsafe.Add(a, uint32(j+56)))
	x = *(*int32)(unsafe.Add(a, uint32(ac)+840))
	if x != 0 {
		goto l
	}
	y = j
m:
	*(*int64)(unsafe.Add(a, uint32(ab-8))) = base.I64_extend_i32_u(y) | -498216206336
b:
	m.StepsLeft = c - 1
	z = Fn5155(m, l1, d, 0, s)
	a = m.M
	c = m.StepsLeft
	if z != 0 {
		goto n
	}
o:
	ae = *(*int32)(unsafe.Add(a, uint32(b)+60))
	af = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	ag = *(*int32)(unsafe.Add(a, uint32(b)+96))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(ag))) = ah
	ai = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	A = z
	goto e
f:
	*(*int64)(unsafe.Add(a, uint32(l1)+1120)) = -523986010112
	g = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1104)) = g + 3936
	p = *(*int32)(unsafe.Add(a, uint32(g)+3940))
	*(*int32)(unsafe.Add(a, uint32(l1)+1108)) = p
	*(*int32)(unsafe.Add(a, uint32(p))) = f
	*(*int32)(unsafe.Add(a, uint32(g)+3940)) = f
	goto g
h:
	*(*int32)(unsafe.Add(a, uint32(l1)+1140)) = 0
	i = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*int32)(unsafe.Add(a, uint32(l1)+1128)) = i + 3816
	q = *(*int32)(unsafe.Add(a, uint32(i)+3820))
	*(*int32)(unsafe.Add(a, uint32(l1)+1132)) = q
	*(*int32)(unsafe.Add(a, uint32(q))) = h
	*(*int32)(unsafe.Add(a, uint32(i)+3820)) = h
	goto i
j:
	D = -532575944704
	goto k
l:
	y = x
	goto m
n:
	ad = *(*int32)(unsafe.Add(a, uint32(d)))
	ap = *(*int64)(unsafe.Add(a, uint32(ad-16)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = ap
	goto o
}
func Fn2546(m *base.Module, l0 int32, l1 int32) {
	var aS uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var V, j, c, aT, aU, e, aV, o, z, W, aW, p, q, aX, X, Y int32
	var A, k, aY, Z, f, aa, aZ, a0, ab, ac, a1, B, ad, ae, a2, a3 int32
	var r, a4, af, ag, a5, C, a6, a7, a8, ah, D, E, F, a9, ba, bb int32
	var bc, bd, be, bf, ai, s, bg, bh, g, t, bi, d, aj, l, bj, ak int32
	var h, al, bk, bl, am, an, bm, G, ao, ap, bn, bo, u, bp, aq, ar int32
	var bq, H, br, bs, bt, I, v, as, bu, at, au, w, bv, av, aw, ax int32
	var ay, J, K, L, az, N, bw, O, x, bx, P, Q, by, aA, aB, bz int32
	var bA, aC, bB, bC, aD, bD, bE, bF, bG, R, bH, bI, aE, bJ, n, bK int32
	var aF, i, aG, bL, bM, aH, aI, bN, S, aJ, aK, bO, bP, y, bQ, aL int32
	var aM, bR, T, bS, bT, bU, bV, aN, aO, bW, bX, aP, bY, bZ, aQ, b0 int32
	var b1, b2, b3, U, b4, b5, aR, b6 int32
	var b7, b8, b9, ca, cb int64
	_, _, _, _, _, _, _, _ = a8, bt, bx, bH, bJ, bU, b4, b6
	V = 0
	j = m.G0
	c = j + -64
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l0)+25)) = uint8(V)
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if aT != 0 {
		goto n
	}
o:
	e = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if e != 0 {
		goto p
	}
	o = 0
q:
	z = e + o<<2
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	W = z + o<<3
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = W
	if e == 0 {
		goto i
	}
	aW = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(aW) {
		goto i
	}
	p = o<<2 + e + 8
	q = e + 4
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(W) <= uint32(p) {
		goto s
	}
	aX = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(aX) < 2 {
		p = p + 8
		q = q + 4
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
i:
	b7 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b7
	b8 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = b8
	X = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(X)
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(X)
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(Y)
	A = l0 + 32
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = A
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = A
	k = j + -56
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(k)+20)))
	if aY != Y {
		goto a
	}
	Z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	b9 = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	*(*int64)(unsafe.Add(a, uint32(Z)+8)) = b9 + 256
	f = *(*int32)(unsafe.Add(a, uint32(k)+16))
	aa = *(*int32)(unsafe.Add(a, uint32(f)+24))
	aZ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+8)))
	ab = 32 - a0
	ac = int32(1) << (uint(ab) % 32)
	a1 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if a1 != 0 {
		goto t
	}
	B = 0
u:
	if uint32(aa+aZ) < uint32(int32(uint32(B*3)>>2)) {
		goto a
	}
	ad = 2
	if uint32(aa) < uint32(int32(uint32(B)>>(uint(ad)%32))) {
		goto v
	}
	ae = ac
w:
	m.StepsLeft = b - 1
	a2 = Fn2503(m, f, ae, 0)
	a = m.M
	b = m.StepsLeft
	if a2 != 2 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn2583(m, f)
	a = m.M
	b = m.StepsLeft
a:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+21)))
	if a3 != 1 {
		goto b
	}
	r = *(*int32)(unsafe.Add(a, uint32(k)+16))
	a4 = *(*int32)(unsafe.Add(a, uint32(r)+20))
	af = a4 << 2
	if 12 <= uint32(af) {
		goto x
	}
	C = 4
y:
	a6 = *(*int32)(unsafe.Add(a, uint32(r)+16))
	if a6 == 0 {
		goto b
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+8)))
	if int32(uint32(C)>>(uint(32-a7)%32)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	a8 = Fn2503(m, r, C, 0)
	a = m.M
	b = m.StepsLeft
b:
	ah = *(*int32)(unsafe.Add(a, uint32(c)+32))
	D = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if ah == D {
		goto j
	}
	E = ah
	F = V
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(E)))
	ba = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ba)
	if a9 == 0 {
		goto A
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l1)))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+16))
	m.StepsLeft = b - 1
	be = m.T0[bd].(func(*base.Module, int32, int32, int32) int32)(m, l1, E, 8397245)
	a = m.M
	b = m.StepsLeft
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bf)
	if be != 0 {
		s = F
		goto k
	}
	m.StepsLeft = b - 1
	Fn2547(m, A, j+-32)
	a = m.M
	b = m.StepsLeft
	ai = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(ai)
	s = ai
k:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bh = *(*int32)(unsafe.Add(a, uint32(c)+36))
	g = bg + 8
	t = bh + 4
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(D) <= uint32(g) {
		goto C
	}
	bi = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(bi) < 2 {
		g = g + 8
		t = t + 4
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	if g != D {
		E = g
		F = s
		goto z
	}
	if s == 0 {
		goto j
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	aj = Fn1044(m, d+5328)
	a = m.M
	b = m.StepsLeft
	if aj != 0 {
		goto D
	}
	l = j + -32
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l)+20)))
	if bj != 1 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l)+16))
	ca = *(*int64)(unsafe.Add(a, uint32(ak)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = ca + 256
	h = *(*int32)(unsafe.Add(a, uint32(l)+16))
	al = *(*int32)(unsafe.Add(a, uint32(h)+24))
	bk = *(*int32)(unsafe.Add(a, uint32(h)+20))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	am = 32 - bl
	an = int32(1) << (uint(am) % 32)
	bm = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if bm != 0 {
		goto E
	}
	G = 0
F:
	if uint32(al+bk) < uint32(int32(uint32(G*3)>>2)) {
		goto c
	}
	ao = 2
	if uint32(al) < uint32(int32(uint32(G)>>(uint(ao)%32))) {
		goto G
	}
	ap = an
H:
	m.StepsLeft = b - 1
	bn = Fn2503(m, h, ap, 0)
	a = m.M
	b = m.StepsLeft
	if bn != 2 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn2583(m, h)
	a = m.M
	b = m.StepsLeft
c:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l)+21)))
	if bo != 1 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(l)+16))
	bp = *(*int32)(unsafe.Add(a, uint32(u)+20))
	aq = bp << 2
	if 12 <= uint32(aq) {
		goto I
	}
	H = 4
J:
	br = *(*int32)(unsafe.Add(a, uint32(u)+16))
	if br == 0 {
		goto d
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(u)+8)))
	if int32(uint32(H)>>(uint(32-bs)%32)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	bt = Fn2503(m, u, H, 0)
	a = m.M
	b = m.StepsLeft
d:
	I = 0
	v = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	as = v & 128
	bu = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	at = v & 15
	if at == I {
		K = I
		L = I
		goto e
	}
	au = m.G1
	w = au + 52
	bv = *(*int32)(unsafe.Add(a, uint32(w)+20))
	av = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if bv != av&1073741823 {
		P = 63
		goto f
	}
	if v&3 != 1 {
		goto l
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if aw == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))) = aw - 1
	Q = 0
K:
	if Q == 0 {
		goto m
	}
	by = m.G1
	aA = 40
	*(*int32)(unsafe.Add(a, uint32(by+aA))) = Q
	aB = 8530192
	bz = m.G1
	bA = *(*int32)(unsafe.Add(a, uint32(bz+aA)))
	m.StepsLeft = b - 1
	aC = Fn927(m, bA)
	a = m.M
	b = m.StepsLeft
	bB = *(*int32)(unsafe.Add(a, _consts[22]))
	if bB < 0 {
		goto L
	}
	m.StepsLeft = b - 1
	bC = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aD = bC
M:
	bD = *(*int32)(unsafe.Add(a, _consts[23]))
	bE = *(*int32)(unsafe.Add(a, _consts[24]))
	bF = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if bF == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	bG = Fn1018(m, aB)
	a = m.M
	b = m.StepsLeft
	R = 25925896
	m.StepsLeft = b - 1
	bH = Fn985(m, aB, bG, 1, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, R)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, R)
	a = m.M
	b = m.StepsLeft
N:
	m.StepsLeft = b - 1
	bI = Fn1018(m, aC)
	a = m.M
	b = m.StepsLeft
	aE = 25925896
	m.StepsLeft = b - 1
	bJ = Fn985(m, aC, bI, 1, aE)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = bE
	*(*int32)(unsafe.Add(a, _consts[23])) = bD
	if base.B2i32(aD == 0) == 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
n:
	aU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+24)) = uint8(aU)
	goto o
p:
	o = int32(1) << (uint(32-aV) % 32)
	goto q
t:
	B = ac
	goto u
v:
	ae = ad << (uint(ab) % 32)
	goto w
x:
	ag = 1
	a5 = base.I32_div_u_s(af|2, int32(3))
	C = ag << (uint(0-base.I32_clz(a5-ag)) % 32)
	goto y
D:
	bV = m.G1
	aN = 40
	*(*int32)(unsafe.Add(a, uint32(bV+aN))) = aj
	aO = 8530256
	bW = m.G1
	bX = *(*int32)(unsafe.Add(a, uint32(bW+aN)))
	m.StepsLeft = b - 1
	aP = Fn927(m, bX)
	a = m.M
	b = m.StepsLeft
	bY = *(*int32)(unsafe.Add(a, _consts[22]))
	if bY < 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	bZ = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aQ = bZ
R:
	b0 = *(*int32)(unsafe.Add(a, _consts[23]))
	b1 = *(*int32)(unsafe.Add(a, _consts[24]))
	b2 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if b2 == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	b3 = Fn1018(m, aO)
	a = m.M
	b = m.StepsLeft
	U = 25925896
	m.StepsLeft = b - 1
	b4 = Fn985(m, aO, b3, 1, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, U)
	a = m.M
	b = m.StepsLeft
S:
	m.StepsLeft = b - 1
	b5 = Fn1018(m, aP)
	a = m.M
	b = m.StepsLeft
	aR = 25925896
	m.StepsLeft = b - 1
	b6 = Fn985(m, aP, b5, 1, aR)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aR)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = b1
	*(*int32)(unsafe.Add(a, _consts[23])) = b0
	if base.B2i32(aQ == 0) == 0 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
m:
	m.G0 = c - -64
	m.StepsLeft = b
	return
j:
	n = j + -32
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(n)+20)))
	if bK != 1 {
		goto g
	}
	aF = *(*int32)(unsafe.Add(a, uint32(n)+16))
	cb = *(*int64)(unsafe.Add(a, uint32(aF)+8))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = cb + 256
	i = *(*int32)(unsafe.Add(a, uint32(n)+16))
	aG = *(*int32)(unsafe.Add(a, uint32(i)+24))
	bL = *(*int32)(unsafe.Add(a, uint32(i)+20))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+8)))
	aH = 32 - bM
	aI = int32(1) << (uint(aH) % 32)
	bN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if bN != 0 {
		goto V
	}
	S = 0
W:
	if uint32(aG+bL) < uint32(int32(uint32(S*3)>>2)) {
		goto g
	}
	aJ = 2
	if uint32(aG) < uint32(int32(uint32(S)>>(uint(aJ)%32))) {
		goto X
	}
	aK = aI
Y:
	m.StepsLeft = b - 1
	bO = Fn2503(m, i, aK, 0)
	a = m.M
	b = m.StepsLeft
	if bO != 2 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn2583(m, i)
	a = m.M
	b = m.StepsLeft
g:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(n)+21)))
	if bP != 1 {
		goto h
	}
	y = *(*int32)(unsafe.Add(a, uint32(n)+16))
	bQ = *(*int32)(unsafe.Add(a, uint32(y)+20))
	aL = bQ << 2
	if 12 <= uint32(aL) {
		goto Z
	}
	T = 4
aa:
	bS = *(*int32)(unsafe.Add(a, uint32(y)+16))
	if bS == 0 {
		goto h
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if int32(uint32(T)>>(uint(32-bT)%32)) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	bU = Fn2503(m, y, T, 0)
	a = m.M
	b = m.StepsLeft
h:
	goto m
A:
	bb = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(bb)
	s = F
	goto k
E:
	G = an
	goto F
G:
	ap = ao << (uint(am) % 32)
	goto H
I:
	ar = 1
	bq = base.I32_div_u_s(aq|2, int32(3))
	H = ar << (uint(0-base.I32_clz(bq-ar)) % 32)
	goto J
f:
	Q = P
	goto K
e:
	az = d + 5332
ab:
	aS++
	if aS&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	bw = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(az))), base.Ui32(N), base.Ui32(K)))
	if N != bw {
		goto ab
	}
	O = 0
	if base.B2i32(at == O)|base.B2i32(as == O) == O {
		goto ac
	}
ad:
	x = 0
	if base.B2i32(bu == x)&base.B2i32(x <= N) != 0 {
		P = x
		goto f
	}
	bx = base.AtomicNotify(m, az, int32(0), int32(1))
	P = x
	goto f
l:
	if as != 0 {
		goto ae
	}
af:
	ax = av << 1 & (v << 29) >> 31 & 2147483647
	ay = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	J = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(ay))) = J
	if J == au+124 {
		K = ax
		L = w
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(J-4))) = ay
	K = ax
	L = w
	goto e
ae:
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = d + 5344
	goto af
ac:
	*(*int32)(unsafe.Add(a, uint32(L)+80)) = 0
	goto ad
L:
	aD = 0
	goto M
O:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto P
V:
	S = aI
	goto W
X:
	aK = aJ << (uint(aH) % 32)
	goto Y
Z:
	aM = 1
	bR = base.I32_div_u_s(aL|2, int32(3))
	T = aM << (uint(0-base.I32_clz(bR-aM)) % 32)
	goto aa
Q:
	aQ = 0
	goto R
T:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto U
}
func Fn2607(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, af, ag, ah, ai, x, y, f, aj, g, z, h, A, B, C, D int32
	var i, E, F, j, G, k, l, H, ak, n, I, J, al, am, K, an int32
	var ao, L, ap, aq, N, O, ar, o, P, Q, as, R, S, p, at, q int32
	var T, r, U, V, W, X, s, Y, Z, t, aa, u, v, ab, au, w int32
	var ac, c, av, ad, aw, ax, ae, ay, d int32
	e = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(af) < 2 {
		d = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al == 1 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	N = 32 - aq
	O = int32(1) << (uint(N) % 32)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar != 0 {
		goto e
	}
	o = 0
f:
	if uint32(L+ap) < uint32(int32(uint32(o*3)>>2)) {
		c = J
		goto b
	}
	P = 2
	if uint32(L) < uint32(int32(uint32(o)>>(uint(P)%32))) {
		goto g
	}
	Q = O
h:
	m.StepsLeft = b - 1
	as = Fn2608(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	if as == 2 {
		d = e
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	S = 32 - R
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(uint32(at) >> (uint(R) % 32))
	T = 2
	r = p + q<<(uint(T)%32)
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(U) < uint32(T) {
		goto i
	}
	W = -1
	X = r
	s = 1
	Y = q
	Z = U
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Z | t
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = (s + Y) & int32(int64(W<<(uint(S)%32))^int64(W))
	v = aa + u<<2
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(t) < uint32(ab) {
		X = v
		s = s + t
		Y = u
		Z = ab
		goto j
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	w = v
	ac = aa + int32(1)<<(uint(32-au)%32)<<2 + u<<3
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	c = w
b:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = ax
	ae = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay + ae
	d = ae
a:
	m.StepsLeft = b
	return d
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	ai = Fn2608(m, l0, int32(1)<<(uint(32-ah)%32))
	a = m.M
	b = m.StepsLeft
	if ai == 2 {
		d = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = 32 - x
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = int32(uint32(aj) >> (uint(x) % 32))
	z = 2
	h = f + g<<(uint(z)%32)
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(A) < uint32(z) {
		goto l
	}
	C = -1
	D = h
	i = 1
	E = g
	F = A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = F | j
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = (i + E) & int32(int64(C<<(uint(y)%32))^int64(C))
	l = G + k<<2
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(j) < uint32(H) {
		D = l
		i = i + j
		E = k
		F = H
		goto m
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	n = l
	I = G + int32(1)<<(uint(32-ak)%32)<<2 + k<<3
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	c = n
	goto b
l:
	if f != 0 {
		goto o
	}
	B = 0
p:
	n = h
	I = f + B<<2 + g<<3
	goto n
o:
	B = int32(1) << (uint(y) % 32)
	goto p
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = am - K
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = an | K
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = ao
	goto b
e:
	o = O
	goto f
g:
	Q = P << (uint(N) % 32)
	goto h
i:
	if p != 0 {
		goto q
	}
	V = 0
r:
	w = r
	ac = p + V<<2 + q<<3
	goto k
q:
	V = int32(1) << (uint(S) % 32)
	goto r
}
func Fn2622(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, c, P, Q, R, v, e, S, T, w, g, U, V, W, l, X int32
	var Y, h, Z, i, aa, j, ab, x, ac, f, y, z, k, A, n, o int32
	var B, C, D, ad, E, F, G, H, p, q, r, ae, I, J, s, K int32
	var L, af, t, ag, ah, d, N, u int32
	O = m.G0
	c = O - 144
	m.G0 = c
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if Q != 0 {
		u = 1
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 34359738368
	R = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = R
	v = c + 48
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = v
	e = 0
	S = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	m.StepsLeft = b - 1
	T = Fn3152(m, S, c+32)
	a = m.M
	b = m.StepsLeft
	if T == e {
		d = e
		goto a
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if w == 0 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if l1 == 0 {
		goto g
	}
	h = g
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h+4)))
	i = *(*int32)(unsafe.Add(a, uint32(h)))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	j = aa + 304
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(j)+72)))
	if ab != 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = c + 144
	m.StepsLeft = b
	return u
a:
	N = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if N == v {
		u = d
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
	u = d
	goto b
f:
	d = 1
	goto a
g:
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	V = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	m.StepsLeft = b - 1
	l = Fn3183(m, V+240, W)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		*(*int32)(unsafe.Add(a, uint32(c))) = l
		m.StepsLeft = b - 1
		Fn2623(m, l0, U, 229, c)
		a = m.M
		b = m.StepsLeft
		m.StepsLeft = b - 1
		Fn1062(m, l)
		a = m.M
		b = m.StepsLeft
		d = e
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(X)+73)) = uint8(Y)
	d = e
	goto a
j:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	m.StepsLeft = b - 1
	t = Fn3183(m, af+240, i)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	m.StepsLeft = b - 1
	Fn2623(m, l0, Z, 229, c+16)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	d = e
	goto a
l:
	d = 1
	goto a
c:
	if K == 0 {
		goto j
	}
	L = h + 12
	if L != g+w*12 {
		h = L
		goto h
	}
	goto l
i:
	x = 0
	ac = *(*int32)(unsafe.Add(a, uint32(j)+60))
	if ac == x {
		K = x
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(j)+56))
	y = -2
	z = i * -1640531527
	if uint32(z) <= 1 {
		goto m
	}
	k = z & y
n:
	A = int32(*(*uint8)(unsafe.Add(a, uint32(j)+48)))
	n = int32(uint32(k) >> (uint(A) % 32))
	o = *(*int32)(unsafe.Add(a, uint32(f+n<<2)))
	if o == 0 {
		goto d
	}
	B = 32 - A
	if f != 0 {
		goto o
	}
	C = 0
p:
	D = f + C<<2
	if k == o&-2 {
		goto q
	}
r:
	E = -1
	F = int32(int64(E<<(uint(B)%32)) ^ int64(E))
	G = F & (n + 1)
	H = *(*int32)(unsafe.Add(a, uint32(f+G<<2)))
	if H == 0 {
		goto d
	}
	p = H
	q = G
	r = 2
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == p&-2 {
		goto t
	}
u:
	I = (q + r) & F
	J = *(*int32)(unsafe.Add(a, uint32(f+I<<2)))
	if J != 0 {
		p = J
		q = I
		r = r + 1
		goto s
	}
d:
	s = 0
e:
	K = base.B2i32(1 < uint32(s))
	goto c
m:
	k = y
	goto n
o:
	C = int32(1) << (uint(B) % 32)
	goto p
q:
	ad = *(*int32)(unsafe.Add(a, uint32(D+n*12)))
	if i == ad {
		s = o
		goto e
	}
	goto r
t:
	ae = *(*int32)(unsafe.Add(a, uint32(D+q*12)))
	if i == ae {
		s = p
		goto e
	}
	goto u
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(ag)+73)) = uint8(ah)
	d = e
	goto a
}
func Fn3013(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ad, ae, af, ag, u, v, e, ah, f, w, g, x, y, z, A int32
	var h, B, C, i, D, j, k, E, ai, F, G, aj, ak, al, H, am int32
	var I, an, ao, J, K, ap, l, L, N, aq, O, P, n, ar, o, Q int32
	var p, R, S, T, U, q, V, W, r, X, s, t, Y, as, Z, aa int32
	var at, au, ab, av, aw, ac, ax, c int32
	d = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ad) < 2 {
		c = d
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == 1 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	J = 32 - ao
	K = int32(1) << (uint(J) % 32)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap != 0 {
		goto e
	}
	l = 0
f:
	if uint32(I+an) < uint32(int32(uint32(l*3)>>2)) {
		goto a
	}
	L = 2
	if uint32(I) < uint32(int32(uint32(l)>>(uint(L)%32))) {
		goto g
	}
	N = K
h:
	m.StepsLeft = b - 1
	aq = Fn2954(m, l0, N)
	a = m.M
	b = m.StepsLeft
	switch aq - 1 {
	case 0:
		goto i
	case 1:
		c = d
		goto b
	default:
	}
a:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = aw
	ac = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ax + ac
	c = ac
b:
	m.StepsLeft = b
	return c
c:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	ag = Fn2954(m, l0, int32(1)<<(uint(32-af)%32))
	a = m.M
	b = m.StepsLeft
	if ag == 2 {
		c = d
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	v = 32 - u
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = int32(uint32(ah) >> (uint(u) % 32))
	w = 2
	g = e + f<<(uint(w)%32)
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(x) < uint32(w) {
		goto j
	}
	z = -1
	A = f
	h = 1
	B = g
	C = x
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C | i
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = (A + h) & int32(int64(z<<(uint(v)%32))^int64(z))
	k = D + j<<2
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(i) < uint32(E) {
		A = j
		h = h + i
		B = k
		C = E
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	F = k
	G = D + int32(1)<<(uint(32-ai)%32)<<2 + j<<4
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	goto a
j:
	if e != 0 {
		goto m
	}
	y = 0
n:
	F = g
	G = e + y<<2 + f<<4
	goto l
m:
	y = int32(1) << (uint(v) % 32)
	goto n
d:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al - H
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am | H
	goto a
e:
	l = K
	goto f
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	P = 32 - O
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(uint32(ar) >> (uint(O) % 32))
	Q = 2
	p = n + o<<(uint(Q)%32)
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(R) < uint32(Q) {
		goto o
	}
	T = -1
	U = o
	q = 1
	V = p
	W = R
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W | r
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = (U + q) & int32(int64(T<<(uint(P)%32))^int64(T))
	t = X + s<<2
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(r) < uint32(Y) {
		U = s
		q = q + r
		V = t
		W = Y
		goto p
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	Z = t
	aa = X + int32(1)<<(uint(32-as)%32)<<2 + s<<4
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	goto a
g:
	N = L << (uint(J) % 32)
	goto h
o:
	if n != 0 {
		goto r
	}
	S = 0
s:
	Z = p
	aa = n + S<<2 + o<<4
	goto q
r:
	S = int32(1) << (uint(P) % 32)
	goto s
}
func Fn3016(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var v, w, J, K, j, x, L, N, O, y, P, Q, R, k, S, c int32
	var l, z, A, d, n, o, e, T, B, p, C, U, f, V, W, q int32
	var X, D, Y, Z, E, aa, g, ab, ac, ad, h, F, r, G, ae, af int32
	var i, s, H, ag, ah, ai, I, aj, t, ak, al, am, u, an, ao, ap int32
	v = 0
	w = *(*int32)(unsafe.Add(a, uint32(l0)))
	J = int32(*(*uint8)(unsafe.Add(a, uint32(w)+4)))
	if J&4 == v {
		goto d
	}
	K = int32(*(*uint16)(unsafe.Add(a, uint32(w)+68)))
	if K&7 == 1 {
		goto d
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	x = j + 1
	if x < 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if j == L {
		goto i
	}
	y = x
j:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = y
	P = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	Q = 199
	*(*uint8)(unsafe.Add(a, uint32(P+j))) = uint8(Q)
	R = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	k = R + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = k
	S = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(k) <= uint32(S) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = k
	m.StepsLeft = b
	return 1
e:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(ao)+74)) = uint8(ap)
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return 1
d:
	c = l0
	l = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+420))
	if z != 0 {
		goto l
	}
	r = l
m:
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if G != 0 {
		c = G
		l = r
		goto k
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+400))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+392))
	i = af + r
f:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	H = s + 3
	if H < 0 {
		goto e
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uint32(ag-s) <= 2 {
		goto n
	}
	I = H
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = I
	aj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	t = aj + s
	ak = int32(uint32(i) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(ak)
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(i)
	al = 200
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(al)
	am = *(*int32)(unsafe.Add(a, uint32(l0)+184))
	u = am + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = u
	an = *(*int32)(unsafe.Add(a, uint32(l0)+180))
	if uint32(u) <= uint32(an) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+180)) = u
	goto a
i:
	m.StepsLeft = b - 1
	N = Fn11124(m, l0+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if N != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		y = O + 1
		goto j
	}
	m.StepsLeft = b
	return 0
l:
	A = *(*int32)(unsafe.Add(a, uint32(c)+320))
	d = l
	n = z
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+56))
	if uint32(o) < uint32(A) {
		goto q
	}
	aa = m.G0
	g = aa - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = A
	*(*int32)(unsafe.Add(a, uint32(g))) = o
	m.StepsLeft = b - 1
	ab = Fn10873(m, 8584077, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = ab
	base.Wasm_trap_unreachable()
	for {
	}
r:
	r = h
	goto m
b:
	F = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if F != 0 {
		d = h
		n = F
		goto p
	}
	goto r
c:
	h = d + 1
	goto b
g:
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(e)+405)))
	if ad == 0 {
		h = d
		goto b
	}
	goto c
s:
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(e)+404)))
	if ac != 1 {
		i = d
		goto f
	}
	goto g
q:
	e = *(*int32)(unsafe.Add(a, uint32(c)+308))
	T = *(*int32)(unsafe.Add(a, uint32(c)+316))
	B = *(*int32)(unsafe.Add(a, uint32(T+o<<2)))
	if -1879048192 <= B {
		goto t
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(e)+396)))
	if Y == 0 {
		goto s
	}
	goto g
h:
	if E&2 == 0 {
		h = d
		goto b
	}
	goto c
u:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	E = Z
	goto h
t:
	p = B & 268435455
	C = *(*int32)(unsafe.Add(a, uint32(e)+156))
	if uint32(C) <= uint32(p) {
		goto v
	}
	W = *(*int32)(unsafe.Add(a, uint32(e)+152))
	q = W + p*20
	X = int32(*(*uint8)(unsafe.Add(a, uint32(q)+16)))
	switch X {
	case 0:
		goto w
	default:
		goto u
	case 9, 12, 13:
		goto c
	}
v:
	U = m.G0
	f = U - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = C
	*(*int32)(unsafe.Add(a, uint32(f))) = p
	m.StepsLeft = b - 1
	V = Fn10873(m, 8584077, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = V
	base.Wasm_trap_unreachable()
	for {
	}
w:
	D = int32(*(*uint8)(unsafe.Add(a, uint32(q)+17)))
	if D&4 != 0 {
		E = D
		goto h
	}
	i = d
	goto f
n:
	m.StepsLeft = b - 1
	ah = Fn11124(m, l0+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if ah != 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(l0)+20))
		I = ai + 3
		goto o
	}
	m.StepsLeft = b
	return 0
}
func Fn3098(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, af, ag, ah, ai, x, y, f, aj, g, z, h, A, B, C, D int32
	var i, E, F, j, G, k, l, H, ak, n, I, J, al, am, K, an int32
	var ao, L, ap, aq, N, O, ar, o, P, Q, as, R, S, p, at, q int32
	var T, r, U, V, W, X, s, Y, Z, t, aa, u, v, ab, au, w int32
	var ac, c, av, ad, aw, ae, ax, d int32
	var ay int64
	e = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(af) < 2 {
		d = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al == 1 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	N = 32 - aq
	O = int32(1) << (uint(N) % 32)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar != 0 {
		goto e
	}
	o = 0
f:
	if uint32(L+ap) < uint32(int32(uint32(o*3)>>2)) {
		c = J
		goto b
	}
	P = 2
	if uint32(L) < uint32(int32(uint32(o)>>(uint(P)%32))) {
		goto g
	}
	Q = O
h:
	m.StepsLeft = b - 1
	as = Fn2954(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	if as == 2 {
		d = e
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	S = 32 - R
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(uint32(at) >> (uint(R) % 32))
	T = 2
	r = p + q<<(uint(T)%32)
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(U) < uint32(T) {
		goto i
	}
	W = -1
	X = r
	s = 1
	Y = q
	Z = U
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Z | t
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = (s + Y) & int32(int64(W<<(uint(S)%32))^int64(W))
	v = aa + u<<2
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(t) < uint32(ab) {
		X = v
		s = s + t
		Y = u
		Z = ab
		goto j
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	w = v
	ac = aa + int32(1)<<(uint(32-au)%32)<<2 + u<<4
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	c = w
b:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aw
	ay = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(ad)+8)) = ay
	ae = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ax + ae
	d = ae
a:
	m.StepsLeft = b
	return d
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	ai = Fn2954(m, l0, int32(1)<<(uint(32-ah)%32))
	a = m.M
	b = m.StepsLeft
	if ai == 2 {
		d = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = 32 - x
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = int32(uint32(aj) >> (uint(x) % 32))
	z = 2
	h = f + g<<(uint(z)%32)
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(A) < uint32(z) {
		goto l
	}
	C = -1
	D = h
	i = 1
	E = g
	F = A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = F | j
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = (i + E) & int32(int64(C<<(uint(y)%32))^int64(C))
	l = G + k<<2
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(j) < uint32(H) {
		D = l
		i = i + j
		E = k
		F = H
		goto m
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	n = l
	I = G + int32(1)<<(uint(32-ak)%32)<<2 + k<<4
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	c = n
	goto b
l:
	if f != 0 {
		goto o
	}
	B = 0
p:
	n = h
	I = f + B<<2 + g<<4
	goto n
o:
	B = int32(1) << (uint(y) % 32)
	goto p
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = am - K
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = an | K
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = ao
	goto b
e:
	o = O
	goto f
g:
	Q = P << (uint(N) % 32)
	goto h
i:
	if p != 0 {
		goto q
	}
	V = 0
r:
	w = r
	ac = p + V<<2 + q<<4
	goto k
q:
	V = int32(1) << (uint(S) % 32)
	goto r
}
func Fn3191(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ag, h, o, H, ah, ai, aj, I, ak, al, J, am, an, ao, ap, aq int32
	var ar, K, p, f, q, L, as, at, au, N, av, O, aw, P, ax, ay int32
	var r, az, c, aA, aB, Q, j, R, aC, aD, aE, aF, aG, S, aH, aI int32
	var aJ, aK, s, T, aL, aM, U, aN, aO, t, aP, u, v, d, aQ, V int32
	var k, W, aR, aS, aT, aU, aV, X, aW, aX, aY, aZ, w, Y, a0, a1 int32
	var Z, a2, a3, x, a4, y, g, z, aa, a5, a6, a7, ab, a8, a9, ba int32
	var A, bb, bc, bd, be, ac, i, e, l, ad, bf, bg, bh, bi, bj, ae int32
	var B, bk, bl, bm, af, bn, C, n, bo, bp, D, bq, E, F, G, br int32
	var bs int32
	_, _ = aH, aW
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+32)))
	if ag != 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if ap != 9 {
		goto l
	}
	i = 81
m:
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	l = *(*int32)(unsafe.Add(a, uint32(e)+20))
	ad = l + 1
	if ad < 0 {
		goto n
	}
	bh = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if l == bh {
		goto o
	}
	ae = ad
p:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ae
	B = i << 3
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(B)+uint32(_consts[29]))))
	if bk&1 != 0 {
		goto q
	}
r:
	bm = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*uint8)(unsafe.Add(a, uint32(bm+l))) = uint8(i)
	af = int32(*(*int8)(unsafe.Add(a, uint32(B)+uint32(_consts[30]))))
	if 0 <= af {
		n = af
		goto b
	}
	bn = *(*int32)(unsafe.Add(a, uint32(e)+16))
	C = int32(*(*uint16)(unsafe.Add(a, uint32(bn+l)+1)))
	if 3 <= uint32(i-131) {
		goto s
	}
	n = C + 3
b:
	bo = int32(*(*int8)(unsafe.Add(a, uint32(B)+uint32(_consts[31]))))
	bp = *(*int32)(unsafe.Add(a, uint32(e)+184))
	D = bo + (bp - n)
	*(*int32)(unsafe.Add(a, uint32(e)+184)) = D
	bq = *(*int32)(unsafe.Add(a, uint32(e)+180))
	if uint32(bq) < uint32(D) {
		goto t
	}
u:
	E = 1
f:
	if E != 0 {
		goto g
	}
a:
	m.StepsLeft = b
	return 0
c:
	br = *(*int32)(unsafe.Add(a, uint32(G)+4))
	bs = 1
	*(*uint8)(unsafe.Add(a, uint32(br)+74)) = uint8(bs)
	goto a
d:
	m.StepsLeft = b
	return F
g:
	F = 1
	goto d
k:
	h = *(*int32)(unsafe.Add(a, uint32(l0)))
	o = *(*int32)(unsafe.Add(a, uint32(h)+20))
	H = o + 2
	if H < 0 {
		G = h
		goto c
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(ah-o) <= 1 {
		goto v
	}
	I = H
w:
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = I
	ak = *(*int32)(unsafe.Add(a, uint32(h)+16))
	al = 1962
	*(*uint16)(unsafe.Add(a, uint32(ak+o))) = uint16(al)
	J = *(*int32)(unsafe.Add(a, uint32(h)+184))
	am = *(*int32)(unsafe.Add(a, uint32(h)+180))
	if uint32(am) < uint32(J) {
		goto x
	}
y:
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ao = Fn2994(m, an, 2)
	a = m.M
	b = m.StepsLeft
	if ao != 0 {
		goto g
	}
	goto a
v:
	m.StepsLeft = b - 1
	ai = Fn11124(m, h+12, 2, 128)
	a = m.M
	b = m.StepsLeft
	if ai == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)+20))
	I = aj + 2
	goto w
x:
	*(*int32)(unsafe.Add(a, uint32(h)+180)) = J
	goto y
l:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	ar = Fn11126(m, aq, 2, 233)
	a = m.M
	b = m.StepsLeft
	if ar == 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch K - 3 {
	case 0, 2:
		goto z
	default:
	case 4, 6:
		p = 6
		goto h
	case 5:
		goto A
	case 7:
		goto B
	}
	if K&-3 != 4 {
		p = 5
		goto h
	}
z:
	p = 6
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)))
	q = *(*int32)(unsafe.Add(a, uint32(f)+20))
	L = q + 3
	if L < 0 {
		G = f
		goto c
	}
	as = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(as-q) <= 2 {
		goto C
	}
	N = L
D:
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = N
	av = *(*int32)(unsafe.Add(a, uint32(f)+300))
	O = 1
	*(*int32)(unsafe.Add(a, uint32(f)+300)) = av + O
	aw = *(*int32)(unsafe.Add(a, uint32(f)+16))
	P = aw + q
	*(*uint8)(unsafe.Add(a, uint32(P)+2)) = uint8(p)
	ax = 343
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(ax)
	ay = *(*int32)(unsafe.Add(a, uint32(f)+184))
	r = ay + O
	*(*int32)(unsafe.Add(a, uint32(f)+184)) = r
	az = *(*int32)(unsafe.Add(a, uint32(f)+180))
	if uint32(r) <= uint32(az) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(f)+180)) = r
e:
	g = *(*int32)(unsafe.Add(a, uint32(l0)))
	z = *(*int32)(unsafe.Add(a, uint32(g)+20))
	aa = z + 1
	if aa < 0 {
		G = g
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(g)+24))
	if z == a5 {
		goto E
	}
	ab = aa
F:
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = ab
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	a9 = 226
	*(*uint8)(unsafe.Add(a, uint32(a8+z))) = uint8(a9)
	ba = *(*int32)(unsafe.Add(a, uint32(g)+184))
	A = ba - 1
	*(*int32)(unsafe.Add(a, uint32(g)+184)) = A
	bb = *(*int32)(unsafe.Add(a, uint32(g)+180))
	if uint32(bb) < uint32(A) {
		goto G
	}
H:
	bc = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	bd = Fn11126(m, bc, 2, 232)
	a = m.M
	b = m.StepsLeft
	if bd == 0 {
		F = 0
		goto d
	}
	be = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if be == 8 {
		goto I
	}
	ac = 81
J:
	i = ac
	goto m
A:
	v = 0
	d = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = 87
	V = 3
	k = *(*int32)(unsafe.Add(a, uint32(d)+20))
	W = k + V
	if W < v {
		goto K
	}
	aT = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if uint32(aT-k) <= 2 {
		goto L
	}
	X = W
M:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = X
	aW = 25497656
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if aX&1 != 0 {
		goto N
	}
O:
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	w = aZ + k
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(V)
	*(*uint8)(unsafe.Add(a, uint32(w)+1)) = uint8(v)
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aQ)
	Y = int32(*(*int8)(unsafe.Add(a, _consts[33])))
	if 0 <= Y {
		Z = Y
		goto P
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(a0+k)+1)))
	Z = a1 + 2
P:
	a2 = int32(*(*int8)(unsafe.Add(a, _consts[34])))
	a3 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	x = a2 + (a3 - Z)
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = x
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+180))
	if uint32(a4) < uint32(x) {
		goto Q
	}
R:
	y = 1
i:
	if y == 0 {
		F = v
		goto d
	}
	goto e
B:
	c = *(*int32)(unsafe.Add(a, uint32(l0)))
	aA = 87
	aB = 2
	Q = 3
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	R = j + Q
	if R < 0 {
		goto S
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uint32(aE-j) <= 2 {
		goto T
	}
	S = R
U:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = S
	aH = 25497656
	aI = int32(*(*uint8)(unsafe.Add(a, _consts[32])))
	if aI&1 != 0 {
		goto V
	}
W:
	aK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s = aK + j
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(Q)
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(aB)
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(aA)
	T = int32(*(*int8)(unsafe.Add(a, _consts[33])))
	if 0 <= T {
		U = T
		goto X
	}
	aL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(aL+j)+1)))
	U = aM + 2
X:
	aN = int32(*(*int8)(unsafe.Add(a, _consts[34])))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+184))
	t = aN + (aO - U)
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = t
	aP = *(*int32)(unsafe.Add(a, uint32(c)+180))
	if uint32(aP) < uint32(t) {
		goto Y
	}
Z:
	u = 1
j:
	if u != 0 {
		goto e
	}
	goto a
C:
	m.StepsLeft = b - 1
	at = Fn11124(m, f+12, 3, 128)
	a = m.M
	b = m.StepsLeft
	if at == 0 {
		goto a
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+20))
	N = au + 3
	goto D
S:
	aC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aD = 1
	*(*uint8)(unsafe.Add(a, uint32(aC)+74)) = uint8(aD)
	u = 0
	goto j
T:
	m.StepsLeft = b - 1
	aF = Fn2959(m, c+12, 3)
	a = m.M
	b = m.StepsLeft
	if aF != 0 {
		aG = *(*int32)(unsafe.Add(a, uint32(c)+20))
		S = aG + 3
		goto U
	}
	u = 0
	goto j
V:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+300))
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = aJ + 1
	goto W
Y:
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = t
	goto Z
K:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aS = 1
	*(*uint8)(unsafe.Add(a, uint32(aR)+74)) = uint8(aS)
	y = 0
	goto i
L:
	m.StepsLeft = b - 1
	aU = Fn2959(m, d+12, 3)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		aV = *(*int32)(unsafe.Add(a, uint32(d)+20))
		X = aV + 3
		goto M
	}
	y = 0
	goto i
N:
	aY = *(*int32)(unsafe.Add(a, uint32(d)+300))
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = aY + 1
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = x
	goto R
E:
	m.StepsLeft = b - 1
	a6 = Fn11124(m, g+12, 1, 128)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		goto a
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	ab = a7 + 1
	goto F
G:
	*(*int32)(unsafe.Add(a, uint32(g)+180)) = A
	goto H
I:
	ac = 66
	goto J
n:
	bf = *(*int32)(unsafe.Add(a, uint32(e)+4))
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(bf)+74)) = uint8(bg)
	E = 0
	goto f
o:
	m.StepsLeft = b - 1
	bi = Fn2959(m, e+12, 1)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		bj = *(*int32)(unsafe.Add(a, uint32(e)+20))
		ae = bj + 1
		goto p
	}
	E = 0
	goto f
q:
	bl = *(*int32)(unsafe.Add(a, uint32(e)+300))
	*(*int32)(unsafe.Add(a, uint32(e)+300)) = bl + 1
	goto r
s:
	if i == 227 {
		n = C
		goto b
	}
	n = C + 2
	goto b
t:
	*(*int32)(unsafe.Add(a, uint32(e)+180)) = D
	goto u
}
func Fn3213(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, c, o, p, q, aK, aL, aM, r, P, aN, aO, s, Q, aP, aQ int32
	var R, S, T, U, aR, V, t, u, W, v, X, Y, aS, Z, aa, aT int32
	var g, ab, ac, ad, ae, af, h, w, ag, x, y, ah, ai, z, aj, ak int32
	var al, A, am, B, C, D, aU, an, ao, d, aV, ap, aq, e, aW, aX int32
	var E, F, G, aY, aZ, a0, H, ar, a1, a2, I, as, a3, a4, f, at int32
	var a5, J, au, i, av, j, K, aw, ax, L, a6, ay, az, aA, aB, N int32
	var k, O, a7, aC, aD, aE, aF, aG, l, aH, aI, a8, n, a9 int32
	var ba int64
	aJ = m.G0
	c = aJ - 16
	m.G0 = c
	o = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	p = *(*int32)(unsafe.Add(a, uint32(l1)))
	q = *(*int32)(unsafe.Add(a, uint32(p)))
	aK = *(*int32)(unsafe.Add(a, uint32(q)+76))
	if uint32(o) < uint32(aK) {
		goto e
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
g:
	a8 = m.G0
	n = a8 - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = P
	*(*int32)(unsafe.Add(a, uint32(n))) = r
	m.StepsLeft = b - 1
	a9 = Fn10873(m, 8584077, n)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = a9
	base.Wasm_trap_unreachable()
	for {
	}
e:
	aL = *(*int32)(unsafe.Add(a, uint32(q)+80))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(aL+o*20)+18)))
	if aM&4 == 0 {
		goto h
	}
	s = q
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(s)+108))
	if uint32(aP) <= uint32(Q) {
		goto f
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+112))
	R = *(*int32)(unsafe.Add(a, uint32(aQ+Q<<2)))
	S = 0
	T = l0 + 8
	U = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	t = 32 - V
	u = int32(1) << (uint(t) % 32)
	W = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if W != 0 {
		goto j
	}
	v = S
k:
	if uint32(int32(uint32(v*3)>>2)) <= uint32(U+aR) {
		goto l
	}
	g = W
	ab = V
	ac = t
	ad = u
m:
	ae = -2
	af = R * -480352335
	if uint32(af) <= 1 {
		goto n
	}
	h = af & ae
o:
	w = int32(uint32(h) >> (uint(ab) % 32))
	ag = 2
	x = g + w<<(uint(ag)%32)
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	if uint32(y) < uint32(ag) {
		goto p
	}
	ai = -1
	z = 1
	aj = x
	ak = y
	al = w
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = 1
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak | A
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	B = (z + al) & int32(int64(ai<<(uint(ac)%32))^int64(ai))
	C = am + B<<2
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	if uint32(A) < uint32(D) {
		z = z + A
		aj = C
		ak = D
		al = B
		goto q
	}
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	an = C
	ao = D
	d = am + int32(1)<<(uint(32-aU)%32)<<2 + B*48
r:
	if ao == 1 {
		goto s
	}
	aq = h
t:
	*(*int32)(unsafe.Add(a, uint32(an))) = aq
	e = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = e
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 27
	*(*int32)(unsafe.Add(a, uint32(d))) = R
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aW + 1
	aX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aX
	ba = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c))) = ba
	E = *(*int32)(unsafe.Add(a, uint32(c)+4))
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	aY = *(*int32)(unsafe.Add(a, uint32(G)+76))
	if uint32(E) < uint32(aY) {
		goto u
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
h:
	r = o - 1
	P = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if uint32(P) <= uint32(r) {
		goto g
	}
	aN = *(*int32)(unsafe.Add(a, uint32(p)+4))
	aO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN+r<<2)))))
	s = aO
	goto i
b:
	m.G0 = c + 16
	m.StepsLeft = b
	return aI
j:
	v = u
	goto k
l:
	X = 2
	if uint32(U) < uint32(int32(uint32(v)>>(uint(X)%32))) {
		goto v
	}
	Y = u
w:
	m.StepsLeft = b - 1
	aS = Fn3214(m, T, Y)
	a = m.M
	b = m.StepsLeft
	if aS == 2 {
		aI = S
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	aa = 32 - Z
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	g = aT
	ab = Z
	ac = aa
	ad = int32(1) << (uint(aa) % 32)
	goto m
v:
	Y = X << (uint(t) % 32)
	goto w
n:
	h = ae
	goto o
p:
	if g != 0 {
		goto x
	}
	ah = 0
y:
	an = x
	ao = y
	d = g + ah<<2 + w*48
	goto r
x:
	ah = ad
	goto y
s:
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	ap = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = aV - ap
	aq = h | ap
	goto t
c:
	aI = aH
	goto b
z:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
A:
	m.StepsLeft = b - 1
	Fn10874(m, H, ar)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	aZ = *(*int32)(unsafe.Add(a, uint32(G)+80))
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+E*20)+18)))
	if a0&4 == 0 {
		goto B
	}
	I = G
C:
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	a3 = *(*int32)(unsafe.Add(a, uint32(I)+108))
	if uint32(a3) <= uint32(as) {
		goto z
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a4 == 0 {
		goto D
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	at = -2
	a5 = *(*int32)(unsafe.Add(a, uint32(I)+112))
	J = *(*int32)(unsafe.Add(a, uint32(a5+as<<2)))
	au = J * -480352335
	if uint32(au) <= 1 {
		goto E
	}
	i = au & at
F:
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	j = int32(uint32(i) >> (uint(av) % 32))
	K = *(*int32)(unsafe.Add(a, uint32(f+j<<2)))
	if K == 0 {
		l = e
		goto a
	}
	aw = 32 - av
	if f != 0 {
		goto G
	}
	ax = 0
H:
	L = f + ax<<2
	if i == K&-2 {
		goto I
	}
J:
	ay = -1
	az = int32(int64(ay<<(uint(aw)%32)) ^ int64(ay))
	aA = az & (j + 1)
	aB = *(*int32)(unsafe.Add(a, uint32(f+aA<<2)))
	if aB == 0 {
		l = e
		goto a
	}
	N = aB
	k = aA
	O = 2
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == N&-2 {
		goto L
	}
M:
	aC = (k + O) & az
	aD = *(*int32)(unsafe.Add(a, uint32(f+aC<<2)))
	if aD != 0 {
		N = aD
		k = aC
		O = O + 1
		goto K
	}
	l = e
a:
	aH = l
	goto c
B:
	H = E - 1
	ar = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if uint32(ar) <= uint32(H) {
		goto A
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	a2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1+H<<2)))))
	I = a2
	goto C
D:
	aH = 0
	goto c
E:
	i = at
	goto F
G:
	ax = int32(1) << (uint(aw) % 32)
	goto H
d:
	if 1 < uint32(aE) {
		goto N
	}
	aG = 0
O:
	l = aG
	goto a
I:
	a6 = *(*int32)(unsafe.Add(a, uint32(L+j*48)))
	if a6 == J {
		aE = K
		aF = j
		goto d
	}
	goto J
L:
	a7 = *(*int32)(unsafe.Add(a, uint32(L+k*48)))
	if a7 == J {
		aE = N
		aF = k
		goto d
	}
	goto M
N:
	aG = L + aF*48 + 8
	goto O
}
func Fn3237(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aA, n, aB, aC, aD, Q, aE, d, o, aF, R, v, s, S, aG, T int32
	var aH, w, aI, p, U, V, x, W, aJ, aK, X, aL, aM, aN, aO, h int32
	var aP, Y, y, Z, aQ, aa, aR, ab, z, ac, aS, aT, ad, ae, aU, t int32
	var A, af, aV, B, aW, c, aX, aY, u, ag, ah, ai, aj, ak, C, i int32
	var al, am, an, D, ao, q, ap, e, aq, k, ar, aZ, a0, as, E, F int32
	var G, at, a1, a2, a3, a4, a5, r, f, au, l, av, a6, a7, aw, H int32
	var I, J, ax, a8, a9, ba, bb, bc, bd, be, bf, g, K, bg, bh, bi int32
	var ay, bj, bk, bl, bm, bn, bo, L, N int32
	var az, j, O, P, bp int64
	aA = m.G0
	n = aA - 16
	m.G0 = n
	aB = *(*int32)(unsafe.Add(a, uint32(l3)))
	aC = *(*int32)(unsafe.Add(a, uint32(aB)))
	aD = *(*int32)(unsafe.Add(a, uint32(aC)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+1311)))
	if uint32(l2) < uint32(aE) {
		goto l
	}
	m.StepsLeft = b - 1
	aW = Fn3396(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	c = aW
e:
	if c == 0 {
		goto m
	}
	az = 0
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = az
	*(*int64)(unsafe.Add(a, uint32(c))) = az
	aX = *(*int32)(unsafe.Add(a, uint32(l3)))
	aY = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(aX))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25516576
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25516624
	u = c + 16
	ag = *(*int32)(unsafe.Add(a, uint32(aD+4)))
	ah = int32(uint32(ag) >> 8)
	ai = ah & 255
	if ai == aY {
		goto h
	}
	aj = ah & 7
	if 8 <= uint32(ai) {
		goto n
	}
	am = 0
o:
	an = aj
	D = u + am<<3
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(D))) = -523986010112
	ao = an - 1
	if ao != 0 {
		an = ao
		D = D + 8
		goto p
	}
h:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = -541165879296
	q = 0
	ap = n + 8
	O = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(c+16))) = O
	if uint64(O) < 18446743571198377984 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(O)&-1048576)))
	if e == 0 {
		goto a
	}
	aq = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aq != c {
		goto f
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(q) < uint32(k) {
		goto q
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	as = a0 + k
	if uint32(as) < uint32(q) {
		goto f
	}
	E = 1
	F = as
r:
	if uint32(q) < uint32(k) {
		goto s
	}
	G = k
t:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = G
	if uint32(E) < uint32(F) {
		goto u
	}
	at = E
v:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = at - G
w:
	*(*int64)(unsafe.Add(a, uint32(n)+8)) = 0
	r = 2
	P = *(*int64)(unsafe.Add(a, uint32(ap)))
	*(*int64)(unsafe.Add(a, uint32(c+32))) = P
	if uint64(P) < 18446743571198377984 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(P)&-1048576)))
	if f == 0 {
		goto b
	}
	au = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if au != c {
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(r) < uint32(l) {
		goto x
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aw = a7 + l
	if uint32(aw) < uint32(r) {
		goto g
	}
	H = 3
	I = aw
y:
	if uint32(r) < uint32(l) {
		goto z
	}
	J = l
A:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = J
	if uint32(H) < uint32(I) {
		goto B
	}
	ax = H
C:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = ax - J
D:
	if l1 == 1 {
		goto E
	}
F:
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	be = *(*int32)(unsafe.Add(a, uint32(bd)+796))
	if be == 0 {
		N = c
		goto i
	}
	bf = m.G0
	g = bf - 16
	m.G0 = g
	K = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1304)))
	if bg != 0 {
		L = c
		goto j
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if bh == 4 {
		L = c
		goto j
	}
	bi = 1
	*(*uint8)(unsafe.Add(a, uint32(K)+1304)) = uint8(bi)
	ay = 12
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = l0 + ay
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = c
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = g + 4
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = bj
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	m.StepsLeft = b - 1
	Fn5501(m, bk, l0, g+ay)
	a = m.M
	b = m.StepsLeft
	bl = *(*int32)(unsafe.Add(a, uint32(g)+12))
	bm = *(*int32)(unsafe.Add(a, uint32(g)+4))
	bn = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	bo = 0
	*(*uint8)(unsafe.Add(a, uint32(K)+1304)) = uint8(bo)
	L = bl
j:
	m.G0 = g + 16
	N = L
i:
	m.G0 = n + 16
	m.StepsLeft = b
	return N
l:
	d = Q + 1400
	o = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aF = *(*int32)(unsafe.Add(a, uint32(o)+4))
	R = *(*int32)(unsafe.Add(a, uint32(o)))
	v = R + 8
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+uint32(_consts[35]))))
	S = v + s
	if uint32(S) <= uint32(aF) {
		goto G
	}
	w = 0
	aI = *(*int32)(unsafe.Add(a, uint32(d)))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m.StepsLeft = b - 1
	U = Fn3680(m, p)
	a = m.M
	b = m.StepsLeft
	if U == 99 {
		goto H
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+160))
	if aL != 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn3483(m, aM+832, U)
	a = m.M
	b = m.StepsLeft
	aN = *(*int32)(unsafe.Add(a, _consts[36]))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aI+aN))))
	if aO != 1 {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	aP = *(*int32)(unsafe.Add(a, uint32(h)+4))
	Y = *(*int32)(unsafe.Add(a, uint32(h)))
	y = Y + 8
	Z = y + s
	if uint32(Z) <= uint32(aP) {
		goto I
	}
	m.StepsLeft = b - 1
	aR = Fn3680(m, h)
	a = m.M
	b = m.StepsLeft
	if aR != 99 {
		goto c
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)))
	z = ab + 8
	ac = s + z
	aS = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(aS) < uint32(ac) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = ac
	*(*int32)(unsafe.Add(a, uint32(ab))) = w | d
	aT = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ad = aT + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = ad
	if ad != 200 {
		t = z
		goto d
	}
	ae = z
J:
	A = h
	af = ae
K:
	aV = *(*int32)(unsafe.Add(a, uint32(A)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aV
	*(*int32)(unsafe.Add(a, uint32(A)+156)) = d
	B = af
k:
	c = B
	goto e
G:
	*(*int32)(unsafe.Add(a, uint32(o))) = S
	*(*int32)(unsafe.Add(a, uint32(R))) = d
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = aG + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = T
	if T != 200 {
		c = v
		goto e
	}
	aH = *(*int32)(unsafe.Add(a, uint32(o)+156))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aH
	*(*int32)(unsafe.Add(a, uint32(o)+156)) = d
	c = v
	goto e
d:
	B = t
	goto k
H:
	V = *(*int32)(unsafe.Add(a, uint32(p)))
	x = V + 8
	W = x + s
	aJ = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(aJ) < uint32(W) {
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(p))) = W
	*(*int32)(unsafe.Add(a, uint32(V))) = w | d
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	X = aK + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = X
	if X != 200 {
		t = x
		goto d
	}
	A = p
	af = x
	goto K
L:
	B = 0
	goto k
c:
	m.StepsLeft = b - 1
	aU = Fn3396(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	t = aU
	goto d
I:
	*(*int32)(unsafe.Add(a, uint32(h))) = Z
	*(*int32)(unsafe.Add(a, uint32(Y))) = w | d
	aQ = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aa = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aa
	if aa == 200 {
		ae = y
		goto J
	}
	t = y
	goto d
m:
	N = 0
	goto i
n:
	ak = int32(uint32(ag)>>11) & 31
	C = 0
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = u + C
	j = -523986010112
	*(*int64)(unsafe.Add(a, uint32(i))) = j
	*(*int64)(unsafe.Add(a, uint32(i+56))) = j
	*(*int64)(unsafe.Add(a, uint32(i+48))) = j
	*(*int64)(unsafe.Add(a, uint32(i+40))) = j
	*(*int64)(unsafe.Add(a, uint32(i+32))) = j
	*(*int64)(unsafe.Add(a, uint32(i+24))) = j
	*(*int64)(unsafe.Add(a, uint32(i+16))) = j
	*(*int64)(unsafe.Add(a, uint32(i+8))) = j
	al = C - -64
	if ak<<6 != al {
		C = al
		goto M
	}
	if aj == 0 {
		goto h
	}
	am = ak << 3
	goto o
N:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto w
f:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if a1 != 1 {
		goto a
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if a2 != 0 {
		goto a
	}
	if aq != 0 {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = q
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = c
	a4 = *(*int32)(unsafe.Add(a, uint32(e)+172))
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(a4) < uint32(a5) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto a
q:
	ar = 1
	if uint32(ar) < uint32(k) {
		goto f
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+196))
	E = ar
	F = aZ + k
	goto r
s:
	G = q
	goto t
u:
	at = F
	goto v
O:
	m.StepsLeft = b - 1
	a3 = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if a3 == 0 {
		goto N
	}
	goto P
Q:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto D
g:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if a8 != 1 {
		goto b
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c&-1048576)))
	if a9 != 0 {
		goto b
	}
	if au != 0 {
		goto R
	}
S:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = r
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = c
	bb = *(*int32)(unsafe.Add(a, uint32(f)+172))
	bc = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(bb) < uint32(bc) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, f, 21)
	a = m.M
	b = m.StepsLeft
	goto b
x:
	av = 3
	if uint32(av) < uint32(l) {
		goto g
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	H = av
	I = a6 + l
	goto y
z:
	J = r
	goto A
B:
	ax = I
	goto C
R:
	m.StepsLeft = b - 1
	ba = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if ba == 0 {
		goto Q
	}
	goto S
E:
	bp = int64(*(*uint16)(unsafe.Add(a, uint32(u)+2)))
	*(*int64)(unsafe.Add(a, uint32(u))) = bp<<16 | -541165879288
	goto F
}
func Fn3261(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, af, ag, ah, ai, x, y, f, aj, g, z, h, A, B, C, D int32
	var i, E, F, j, G, k, l, H, ak, n, I, J, al, am, K, an int32
	var ao, L, ap, aq, N, O, ar, o, P, Q, as, R, S, p, at, q int32
	var T, r, U, V, W, X, s, Y, Z, t, aa, u, v, ab, au, w int32
	var ac, c, av, ad, aw, ax, ae, ay, d int32
	e = 0
	af = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(af) < 2 {
		d = e
		goto a
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ag == 0 {
		goto c
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(J)))
	if al == 1 {
		goto d
	}
	L = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	N = 32 - aq
	O = int32(1) << (uint(N) % 32)
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ar != 0 {
		goto e
	}
	o = 0
f:
	if uint32(L+ap) < uint32(int32(uint32(o*3)>>2)) {
		c = J
		goto b
	}
	P = 2
	if uint32(L) < uint32(int32(uint32(o)>>(uint(P)%32))) {
		goto g
	}
	Q = O
h:
	m.StepsLeft = b - 1
	as = Fn2954(m, l0, Q)
	a = m.M
	b = m.StepsLeft
	if as == 2 {
		d = e
		goto a
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	S = 32 - R
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	at = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	q = int32(uint32(at) >> (uint(R) % 32))
	T = 2
	r = p + q<<(uint(T)%32)
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(U) < uint32(T) {
		goto i
	}
	W = -1
	X = r
	s = 1
	Y = q
	Z = U
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Z | t
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	u = (s + Y) & int32(int64(W<<(uint(S)%32))^int64(W))
	v = aa + u<<2
	ab = *(*int32)(unsafe.Add(a, uint32(v)))
	if uint32(t) < uint32(ab) {
		X = v
		s = s + t
		Y = u
		Z = ab
		goto j
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	w = v
	ac = aa + int32(1)<<(uint(32-au)%32)<<2 + u<<4
k:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = w
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	c = w
b:
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(c))) = av
	ad = *(*int32)(unsafe.Add(a, uint32(l1)))
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ad))) = aw
	ax = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = ax
	ae = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay + ae
	d = ae
a:
	m.StepsLeft = b
	return d
c:
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	ai = Fn2954(m, l0, int32(1)<<(uint(32-ah)%32))
	a = m.M
	b = m.StepsLeft
	if ai == 2 {
		d = e
		goto a
	}
	x = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	y = 32 - x
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	g = int32(uint32(aj) >> (uint(x) % 32))
	z = 2
	h = f + g<<(uint(z)%32)
	A = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(A) < uint32(z) {
		goto l
	}
	C = -1
	D = h
	i = 1
	E = g
	F = A
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j = 1
	*(*int32)(unsafe.Add(a, uint32(D))) = F | j
	G = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	k = (i + E) & int32(int64(C<<(uint(y)%32))^int64(C))
	l = G + k<<2
	H = *(*int32)(unsafe.Add(a, uint32(l)))
	if uint32(j) < uint32(H) {
		D = l
		i = i + j
		E = k
		F = H
		goto m
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	n = l
	I = G + int32(1)<<(uint(32-ak)%32)<<2 + k<<4
n:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = n
	*(*int32)(unsafe.Add(a, uint32(l1))) = I
	c = n
	goto b
l:
	if f != 0 {
		goto o
	}
	B = 0
p:
	n = h
	I = f + B<<2 + g<<4
	goto n
o:
	B = int32(1) << (uint(y) % 32)
	goto p
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = am - K
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = an | K
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	c = ao
	goto b
e:
	o = O
	goto f
g:
	Q = P << (uint(N) % 32)
	goto h
i:
	if p != 0 {
		goto q
	}
	V = 0
r:
	w = r
	ac = p + V<<2 + q<<4
	goto k
q:
	V = int32(1) << (uint(S) % 32)
	goto r
}
func Fn3327(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aZ, f, W, p, X, q, r, Y, a0, a1, a2, g, a3, a4, a5, a6 int32
	var a7, B, C, c, s, Z, t, a8, D, a9, aa, ba, ab, l, u, v int32
	var ac, E, bb, j, ad, ae, F, bc, af, bd, G, ag, be, ah, H, bf int32
	var ai, aj, ak, al, I, bg, am, bh, an, ao, ap, h, bi, aq, bj, ar int32
	var bk, k, as, n, at, au, o, bl, av, w, J, K, L, aw, ax, ay int32
	var az, N, aA, aB, O, aC, aD, P, x, Q, bm, aE, d, bn, aF, bo int32
	var bp, y, bq, br, i, aG, bs, aH, aI, aJ, bt, aK, bu, bv, aL, bw int32
	var R, bx, by, S, bz, aM, bA, bB, aN, bC, T, bD, bE, z, aO, aP int32
	var U, aQ, aR, aS, bF, bG, bH, bI, V, aT, bJ, A, aU, aV, aW, bK int32
	var bL, aX, aY, bM, e int32
	aZ = m.G0
	f = aZ - 16
	m.G0 = f
	W = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if uint32(W-p) < uint32(l4) {
		e = 1
		goto a
	}
	X = l0 + 92
	q = 0
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = p + q
	if uint32(l4+p) <= uint32(r) {
		goto o
	}
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = r + Y
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l3+q))))
	if a0 == a1 {
		q = q + Y
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = p
	e = 1
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
o:
	if l2 != 0 {
		goto p
	}
	B = r
	C = W
q:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(C) <= uint32(B) {
		e = 1
		goto a
	}
	c = l0 + 8
	s = B
	Z = C
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	t = int32(*(*int8)(unsafe.Add(a, uint32(s))))
	if 0 <= t {
		goto s
	}
	k = f + 8
	as = 0
	n = *(*int32)(unsafe.Add(a, uint32(X)+12))
	at = *(*int32)(unsafe.Add(a, uint32(X)+8))
	if uint32(at) <= uint32(n) {
		goto t
	}
	au = int32(*(*int8)(unsafe.Add(a, uint32(n))))
	o = au & 255
	if 0 <= au {
		goto u
	}
	av = o & 224
	if av == 192 {
		goto v
	}
	if o&240 == 224 {
		goto w
	}
	if o&248 != 240 {
		goto b
	}
	w = 3
	J = 65536
	K = as
	L = 7
h:
	aw = n + 1
	if at-aw < w {
		goto b
	}
	ax = int32(*(*int8)(unsafe.Add(a, uint32(aw))))
	if -65 < ax {
		goto b
	}
	ay = o & L
	az = ay << 6
	N = az | ax&63
	if av == 192 {
		goto x
	}
	aA = int32(*(*int8)(unsafe.Add(a, uint32(n)+2)))
	if -65 < aA {
		goto b
	}
	aB = N << 6
	O = aB | aA&63
	if K != 0 {
		goto y
	}
	aC = int32(*(*int8)(unsafe.Add(a, uint32(n)+3)))
	if -65 < aC {
		goto b
	}
	aD = O << 6
	P = O
	x = aD | aC&63
	Q = aD
i:
	if base.B2i32(P&32736 == 864)|base.B2i32(1114111 < uint32(Q)) != 0 {
		goto b
	}
	if uint32(J) <= uint32(x) {
		goto z
	}
b:
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
e:
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if aE == 0 {
		goto d
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(d) <= 127 {
		goto A
	}
	if d == 160 {
		y = 1
		goto f
	}
	if 65535 < uint32(d) {
		y = 0
		goto f
	}
	aF = 6
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(aF)%32)))+uint32(_consts[37]))))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(d&63|bo<<(uint(aF)%32))+uint32(_consts[38]))))
	y = base.B2i32(bp == 1)
f:
	if y&1 != 0 {
		goto d
	}
	bq = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = bq + aE
	br = m.G0
	i = br - 16
	m.G0 = i
	aG = d - 1114112
	if uint32(aG) <= 4293918719 {
		goto B
	}
	bs = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(bs)
	aH = d&1023 | -9216
	aI = i + 12
C:
	*(*uint16)(unsafe.Add(a, uint32(aI))) = uint16(aH)
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bt = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aJ == bt {
		goto D
	}
	aL = aJ
E:
	bw = *(*int32)(unsafe.Add(a, uint32(c)+4))
	R = 1
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	*(*uint16)(unsafe.Add(a, uint32(bw+aL<<(uint(R)%32)))) = uint16(bx)
	by = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = by + R
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = S
	if uint32(aG) < 4293918720 {
		z = R
		goto g
	}
	bz = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bz == S {
		goto F
	}
	aN = S
G:
	bC = *(*int32)(unsafe.Add(a, uint32(c)+4))
	T = 1
	bD = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	*(*uint16)(unsafe.Add(a, uint32(bC+aN<<(uint(T)%32)))) = uint16(bD)
	bE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bE + T
	z = T
g:
	m.G0 = i + 16
	if z != 0 {
		goto j
	}
	e = 0
	goto a
p:
	*(*int32)(unsafe.Add(a, uint32(f))) = l5
	a2 = m.G0
	g = a2 - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	a3 = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(a3)
	m.StepsLeft = b - 1
	a4 = Fn2743(m, l0, g+4, 211, g+12)
	a = m.M
	b = m.StepsLeft
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if 3 <= uint32(a5) {
		goto H
	}
	m.G0 = g + 16
	if a4 == 0 {
		e = 0
		goto a
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	B = a7
	C = a6
	goto q
H:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
I:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if U == 0 {
		e = 1
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aR = U + 1
	if 0 <= aR {
		goto J
	}
	bH = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bI = 1
	*(*uint8)(unsafe.Add(a, uint32(bH)+74)) = uint8(bI)
K:
	V = 0
L:
	aT = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = V
	if aT != 0 {
		goto M
	}
	A = V
N:
	aU = 0
	if A == aU {
		e = aU
		goto a
	}
	aV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aV != 0 {
		goto O
	}
	aX = A
P:
	aY = 1
	bM = 0
	*(*uint16)(unsafe.Add(a, uint32(aX+U<<(uint(aY)%32)))) = uint16(bM)
	e = aY
	goto a
d:
	goto I
j:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(aO) < uint32(aP) {
		s = aO
		Z = aP
		goto r
	}
	goto d
s:
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+uint32(_consts[12]))))
	if a8 != 0 {
		goto d
	}
	D = s + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = D
	if base.B2i32(l1 == 0)|base.B2i32(t != 42)|base.B2i32(uint32(Z) <= uint32(D)) != 0 {
		goto Q
	}
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if a9 == 47 {
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = s
		goto d
	}
Q:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ba = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if aa == ba {
		goto R
	}
	aq = aa
S:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ar = 1
	*(*uint16)(unsafe.Add(a, uint32(bj+aq<<(uint(ar)%32)))) = uint16(t)
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = bk + ar
	goto j
R:
	ab = 0
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l == l0+24 {
		goto T
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if u == 0 {
		goto U
	}
	if 536870911 < uint32(u) {
		goto V
	}
	v = 1
	ac = u << 2
	j = u<<(uint(v)%32) | base.B2i32(uint32(v) < uint32(v<<(uint(0-base.I32_clz(ac-v))%32)-ac))
k:
	if l0+24 == l {
		goto W
	}
	aj = 1
	ak = j << (uint(aj) % 32)
	m.StepsLeft = b - 1
	al = Fn1064(m, l, ak)
	a = m.M
	b = m.StepsLeft
	if al != 0 {
		ao = al
		goto l
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	if I&1 == 0 {
		goto X
	}
	am = I & -2
	bh = *(*int32)(unsafe.Add(a, uint32(am)+112))
	m.StepsLeft = b - 1
	an = Fn5610(m, bh, 2, ak, l, am)
	a = m.M
	b = m.StepsLeft
	if an != 0 {
		ao = an
		goto l
	}
	h = 0
c:
	if h == 0 {
		e = ab
		goto a
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aq = bi
	goto S
V:
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&1 != 0 {
		goto Y
	}
	bb = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+74)) = uint8(bb)
	h = 0
	goto c
T:
	j = 64
	goto k
U:
	j = 1
	goto k
Y:
	m.StepsLeft = b - 1
	Fn6732(m, E&-2)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto c
m:
	h = ap
	goto c
W:
	ad = j << 1
	m.StepsLeft = b - 1
	ae = Fn1061(m, ad)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		goto Z
	}
	ah = l
	H = ae
aa:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = bf << 1
	if ai != 0 {
		goto ab
	}
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = H
	h = 1
	goto c
Z:
	F = *(*int32)(unsafe.Add(a, uint32(c)))
	if F&1 == 0 {
		goto ad
	}
	af = F & -2
	bd = *(*int32)(unsafe.Add(a, uint32(af)+112))
	G = 0
	m.StepsLeft = b - 1
	ag = Fn5610(m, bd, G, ad, G, af)
	a = m.M
	b = m.StepsLeft
	if ag == G {
		ap = ab
		goto m
	}
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ah = be
	H = ag
	goto aa
ad:
	bc = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+73)) = uint8(bc)
	h = 0
	goto c
ab:
	base.MemoryCopy(m, H, ah, ai)
	goto ac
l:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ao
	ap = aj
	goto m
X:
	bg = 1
	*(*uint8)(unsafe.Add(a, uint32(I)+73)) = uint8(bg)
	h = 0
	goto c
t:
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	goto e
u:
	bl = 1
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(bl)
	*(*int32)(unsafe.Add(a, uint32(k))) = o
	goto e
z:
	*(*int32)(unsafe.Add(a, uint32(k))) = x
	bm = w + 1
	*(*uint8)(unsafe.Add(a, uint32(k)+4)) = uint8(bm)
	goto e
v:
	w = 1
	J = 128
	K = as
	L = 31
	goto h
w:
	w = 2
	J = 2048
	K = 1
	L = 15
	goto h
x:
	P = ay
	x = N
	Q = az
	goto i
y:
	P = N
	x = O
	Q = aB
	goto i
A:
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))))
	y = bn
	goto f
B:
	aH = d
	aI = i + 14
	goto C
D:
	aK = 0
	m.StepsLeft = b - 1
	bu = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if bu == aK {
		z = aK
		goto g
	}
	bv = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aL = bv
	goto E
F:
	aM = 0
	m.StepsLeft = b - 1
	bA = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if bA == aM {
		z = aM
		goto g
	}
	bB = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = bB
	goto G
J:
	m.StepsLeft = b - 1
	aS = Fn1061(m, aR<<1)
	a = m.M
	b = m.StepsLeft
	if aS != 0 {
		V = aS
		goto L
	}
	bF = *(*int32)(unsafe.Add(a, uint32(aQ)))
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(bF)+73)) = uint8(bG)
	goto K
M:
	m.StepsLeft = b - 1
	Fn1062(m, aT)
	a = m.M
	b = m.StepsLeft
	bJ = *(*int32)(unsafe.Add(a, uint32(l6)))
	A = bJ
	goto N
O:
	aW = aV << 1
	if aW != 0 {
		goto ae
	}
af:
	bL = *(*int32)(unsafe.Add(a, uint32(l6)))
	aX = bL
	goto P
ae:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, A, bK, aW)
	goto af
}
func Fn3354(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, f, N, O, p, P, w, k, Q, aJ, aK, aL, g, aM, aN, aO int32
	var aP, aQ, x, y, c, l, R, q, aR, z, aS, S, aT, T, n, r int32
	var s, U, A, aU, j, V, W, B, aV, X, aW, C, Y, aX, Z, D int32
	var aY, aa, ab, ac, ad, E, aZ, ae, a0, af, ag, ah, h, a1, ai, a2 int32
	var aj, a3, o, F, ak, G, al, am, a4, a5, an, d, a6, ao, a7, a8 int32
	var t, a9, i, ap, ba, aq, ar, as, bb, at, bc, bd, au, be, H, bf int32
	var bg, I, bh, av, bi, bj, aw, bk, J, bl, bm, u, ax, ay, K, az int32
	var aA, aB, bn, bo, bp, bq, L, aC, br, v, aD, aE, aF, bs, bt, aG int32
	var aH, bu, e int32
	aI = m.G0
	f = aI - 16
	m.G0 = f
	N = 1
	O = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	p = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if uint32(int32(uint32(O-p)>>(uint(N)%32))) < uint32(l4) {
		e = N
		goto a
	}
	P = l0 + 92
	w = l3
	k = p
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(p+l4<<1) <= uint32(k) {
		goto m
	}
	Q = k + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = Q
	aJ = int32(*(*int8)(unsafe.Add(a, uint32(w))))
	aK = int32(*(*uint16)(unsafe.Add(a, uint32(k))))
	if aK == aJ&65535 {
		w = w + 1
		k = Q
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = p
	e = 1
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return e
m:
	if l2 != 0 {
		goto n
	}
	x = k
	y = O
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if uint32(y) <= uint32(x) {
		e = 1
		goto a
	}
	c = l0 + 8
	l = x
	R = y
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q = int32(*(*uint16)(unsafe.Add(a, uint32(l))))
	if uint32(q) <= 127 {
		goto q
	}
	o = f + 8
	F = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ak = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if uint32(ak) <= uint32(F) {
		goto r
	}
	G = int32(*(*uint16)(unsafe.Add(a, uint32(F))))
	if G&64512 != 55296 {
		goto f
	}
	al = F + 2
	if uint32(ak) <= uint32(al) {
		goto f
	}
	am = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	if am&64512 == 56320 {
		goto s
	}
f:
	a4 = 1
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(a4)
	*(*int32)(unsafe.Add(a, uint32(o))) = G
g:
	an = int32(*(*uint8)(unsafe.Add(a, uint32(f)+12)))
	if an == 0 {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(d) <= 127 {
		goto t
	}
	if d == 160 {
		t = 1
		goto d
	}
	if 65535 < uint32(d) {
		t = 0
		goto d
	}
	ao = 6
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(d)>>(uint(ao)%32)))+uint32(_consts[37]))))
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(d&63|a7<<(uint(ao)%32))+uint32(_consts[38]))))
	t = base.B2i32(a8 == 1)
d:
	if t&1 != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l + an<<1
	a9 = m.G0
	i = a9 - 16
	m.G0 = i
	ap = d - 1114112
	if uint32(ap) <= 4293918719 {
		goto u
	}
	ba = int32(uint32(d)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(i)+14)) = uint16(ba)
	aq = d&1023 | -9216
	ar = i + 12
v:
	*(*uint16)(unsafe.Add(a, uint32(ar))) = uint16(aq)
	as = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if as == bb {
		goto w
	}
	au = as
x:
	be = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = 1
	bf = int32(*(*uint16)(unsafe.Add(a, uint32(i)+14)))
	*(*uint16)(unsafe.Add(a, uint32(be+au<<(uint(H)%32)))) = uint16(bf)
	bg = *(*int32)(unsafe.Add(a, uint32(c)+8))
	I = bg + H
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = I
	if uint32(ap) < 4293918720 {
		u = H
		goto e
	}
	bh = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if bh == I {
		goto y
	}
	aw = I
z:
	bk = *(*int32)(unsafe.Add(a, uint32(c)+4))
	J = 1
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(i)+12)))
	*(*uint16)(unsafe.Add(a, uint32(bk+aw<<(uint(J)%32)))) = uint16(bl)
	bm = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bm + J
	u = J
e:
	m.G0 = i + 16
	if u != 0 {
		goto h
	}
	e = 0
	goto a
n:
	*(*int32)(unsafe.Add(a, uint32(f))) = l5
	aL = m.G0
	g = aL - 16
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = f
	aM = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+8)) = uint8(aM)
	m.StepsLeft = b - 1
	aN = Fn2743(m, l0, g+4, 211, g+12)
	a = m.M
	b = m.StepsLeft
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	if 3 <= uint32(aO) {
		goto A
	}
	m.G0 = g + 16
	if aN == 0 {
		e = 0
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	aQ = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	x = aQ
	y = aP
	goto o
A:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
B:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if K == 0 {
		e = 1
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aA = K + 1
	if 0 <= aA {
		goto C
	}
	bp = *(*int32)(unsafe.Add(a, uint32(az)))
	bq = 1
	*(*uint8)(unsafe.Add(a, uint32(bp)+74)) = uint8(bq)
D:
	L = 0
E:
	aC = *(*int32)(unsafe.Add(a, uint32(l6)))
	*(*int32)(unsafe.Add(a, uint32(l6))) = L
	if aC != 0 {
		goto F
	}
	v = L
G:
	aD = 0
	if v == aD {
		e = aD
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if aE != 0 {
		goto H
	}
	aG = v
I:
	aH = 1
	bu = 0
	*(*uint16)(unsafe.Add(a, uint32(aG+K<<(uint(aH)%32)))) = uint16(bu)
	e = aH
	goto a
c:
	goto B
h:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+100))
	if uint32(ax) < uint32(ay) {
		l = ax
		R = ay
		goto p
	}
	goto c
q:
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(q)+uint32(_consts[12]))))
	if aR != 0 {
		goto c
	}
	z = l + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = z
	if base.B2i32(l1 == 0)|base.B2i32(q != 42)|base.B2i32(uint32(R) <= uint32(z)) != 0 {
		goto J
	}
	aS = int32(*(*uint16)(unsafe.Add(a, uint32(z))))
	if aS == 47 {
		*(*int32)(unsafe.Add(a, uint32(l0)+104)) = l
		goto c
	}
J:
	S = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if S == aT {
		goto K
	}
	ai = S
L:
	a2 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aj = 1
	*(*uint16)(unsafe.Add(a, uint32(a2+ai<<(uint(aj)%32)))) = uint16(q)
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = a3 + aj
	goto h
K:
	T = 0
	n = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if n == l0+24 {
		goto M
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if r == 0 {
		goto N
	}
	if 536870911 < uint32(r) {
		goto O
	}
	s = 1
	U = r << 2
	j = r<<(uint(s)%32) | base.B2i32(uint32(s) < uint32(s<<(uint(0-base.I32_clz(U-s))%32)-U))
i:
	if l0+24 == n {
		goto P
	}
	ab = 1
	ac = j << (uint(ab) % 32)
	m.StepsLeft = b - 1
	ad = Fn1064(m, n, ac)
	a = m.M
	b = m.StepsLeft
	if ad != 0 {
		ag = ad
		goto j
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)))
	if E&1 == 0 {
		goto Q
	}
	ae = E & -2
	a0 = *(*int32)(unsafe.Add(a, uint32(ae)+112))
	m.StepsLeft = b - 1
	af = Fn5610(m, a0, 2, ac, n, ae)
	a = m.M
	b = m.StepsLeft
	if af != 0 {
		ag = af
		goto j
	}
	h = 0
b:
	if h == 0 {
		e = T
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ai = a1
	goto L
O:
	A = *(*int32)(unsafe.Add(a, uint32(c)))
	if A&1 != 0 {
		goto R
	}
	aU = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+74)) = uint8(aU)
	h = 0
	goto b
M:
	j = 64
	goto i
N:
	j = 1
	goto i
R:
	m.StepsLeft = b - 1
	Fn6732(m, A&-2)
	a = m.M
	b = m.StepsLeft
	h = 0
	goto b
k:
	h = ah
	goto b
P:
	V = j << 1
	m.StepsLeft = b - 1
	W = Fn1061(m, V)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto S
	}
	Z = n
	D = W
T:
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aa = aY << 1
	if aa != 0 {
		goto U
	}
V:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = D
	h = 1
	goto b
S:
	B = *(*int32)(unsafe.Add(a, uint32(c)))
	if B&1 == 0 {
		goto W
	}
	X = B & -2
	aW = *(*int32)(unsafe.Add(a, uint32(X)+112))
	C = 0
	m.StepsLeft = b - 1
	Y = Fn5610(m, aW, C, V, C, X)
	a = m.M
	b = m.StepsLeft
	if Y == C {
		ah = T
		goto k
	}
	aX = *(*int32)(unsafe.Add(a, uint32(c)+4))
	Z = aX
	D = Y
	goto T
W:
	aV = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+73)) = uint8(aV)
	h = 0
	goto b
U:
	base.MemoryCopy(m, D, Z, aa)
	goto V
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ag
	ah = ab
	goto k
Q:
	aZ = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+73)) = uint8(aZ)
	h = 0
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(o))) = 0
	goto g
s:
	a5 = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(o))) = G<<10 + am - 56613888
	goto g
t:
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+uint32(_consts[12]))))
	t = a6
	goto d
u:
	aq = d
	ar = i + 14
	goto v
w:
	at = 0
	m.StepsLeft = b - 1
	bc = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if bc == at {
		u = at
		goto e
	}
	bd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	au = bd
	goto x
y:
	av = 0
	m.StepsLeft = b - 1
	bi = Fn2167(m, c, 1)
	a = m.M
	b = m.StepsLeft
	if bi == av {
		u = av
		goto e
	}
	bj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aw = bj
	goto z
C:
	m.StepsLeft = b - 1
	aB = Fn1061(m, aA<<1)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		L = aB
		goto E
	}
	bn = *(*int32)(unsafe.Add(a, uint32(az)))
	bo = 1
	*(*uint8)(unsafe.Add(a, uint32(bn)+73)) = uint8(bo)
	goto D
F:
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
	br = *(*int32)(unsafe.Add(a, uint32(l6)))
	v = br
	goto G
H:
	aF = aE << 1
	if aF != 0 {
		goto X
	}
Y:
	bt = *(*int32)(unsafe.Add(a, uint32(l6)))
	aG = bt
	goto I
X:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	base.MemoryCopy(m, v, bs, aF)
	goto Y
}
func Fn3560(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, c, aa, d, t, u, e, v, k, w, l, x, y, z, A, ab int32
	var B, C, D, E, F, n, o, p, G, H, ac, I, J, K, L, f int32
	var g, q, ad, ae, r, N, s, O, af, P, Q, R, S, ag, ah, ai int32
	var T, U, aj, ak, h, al, V, am, W, an, X, ao, Y, Z, ap, aq int32
	var i, ar int32
	_ = ar
	j = l1 & -1048576
	c = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aa = *(*int32)(unsafe.Add(a, uint32(c)+1844))
	if aa == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+1840))
	t = -2
	u = l1 * -480352335
	if uint32(u) <= 1 {
		goto f
	}
	e = u & t
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1832)))
	k = int32(uint32(e) >> (uint(v) % 32))
	w = d + k<<2
	l = *(*int32)(unsafe.Add(a, uint32(w)))
	if l == 0 {
		goto a
	}
	x = 32 - v
	if d != 0 {
		goto h
	}
	y = 0
i:
	z = d + y<<2
	if e == l&-2 {
		goto j
	}
k:
	B = -1
	C = int32(int64(B<<(uint(x)%32)) ^ int64(B))
	D = C & (k + 1)
	E = d + D<<2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto a
	}
	n = 2
	o = F
	p = D
	G = E
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == o&-2 {
		goto m
	}
n:
	I = (n + p) & C
	J = d + I<<2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 0 {
		n = n + 1
		o = K
		p = I
		G = J
		goto l
	}
a:
	m.StepsLeft = b
	return
f:
	e = t
	goto g
h:
	y = int32(1) << (uint(x) % 32)
	goto i
c:
	if uint32(L) < 2 {
		goto a
	}
	q = 0
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ad == q {
		goto o
	}
	r = q
	N = q
p:
	s = g + 4
	O = 2
	af = *(*int32)(unsafe.Add(a, uint32(j)))
	if af != 0 {
		h = O
		goto b
	}
	P = int32(uint32(l1) >> 3)
	Q = int32(1) << (uint(P) % 32)
	R = j - -64
	S = R + int32(uint32(l1)>>6)&16380 - 256
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if Q&ag != 0 {
		h = O
		goto b
	}
	ah = 0
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S)))))
	if ai&Q != 0 {
		h = ah
		goto b
	}
	T = 1
	U = P&131071 + T
	aj = 0
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R+int32(uint32(U)>>3)&32764-256)))))
	h = base.B2i32(ak&(T<<(uint(U)%32)) != aj)
b:
	m.StepsLeft = b - 1
	Fn3555(m, l0, s, h)
	a = m.M
	b = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if al != 0 {
		goto d
	}
	V = g + 16
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if am&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(f))) = 0
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	if V == X {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, X)
	a = m.M
	b = m.StepsLeft
e:
	ao = *(*int32)(unsafe.Add(a, uint32(c)+1844))
	Y = 1
	Z = ao - Y
	*(*int32)(unsafe.Add(a, uint32(c)+1844)) = Z
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1832)))
	aq = *(*int32)(unsafe.Add(a, uint32(c)+1840))
	if aq != 0 {
		goto r
	}
	i = 0
s:
	if base.B2i32(uint32(i) < 5)|base.B2i32(uint32(int32(uint32(i)>>2)) < uint32(Z)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ar = Fn3604(m, c+1832, int32(uint32(i)>>1))
	a = m.M
	b = m.StepsLeft
d:
	if r == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(r)+104)) = N
	goto a
j:
	A = z + k*24
	ab = *(*int32)(unsafe.Add(a, uint32(A)))
	if ab == l1 {
		L = l
		f = w
		g = A
		goto c
	}
	goto k
m:
	H = z + p*24
	ac = *(*int32)(unsafe.Add(a, uint32(H)))
	if ac == l1 {
		L = o
		f = G
		g = H
		goto c
	}
	goto n
o:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	r = l0
	N = ae
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(f))) = 1
	W = *(*int32)(unsafe.Add(a, uint32(s)))
	if V != W {
		goto t
	}
u:
	an = *(*int32)(unsafe.Add(a, uint32(c)+1848))
	*(*int32)(unsafe.Add(a, uint32(c)+1848)) = an + 1
	goto e
t:
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	goto u
r:
	i = Y << (uint(32-ap) % 32)
	goto s
}
func Fn3561(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var s, c, Z, d, t, u, e, v, i, w, j, x, y, z, A, aa int32
	var B, C, D, E, F, k, l, n, G, H, ab, I, J, K, L, f int32
	var g, o, ac, ad, p, N, q, O, P, Q, R, ae, af, ag, S, T int32
	var ah, ai, r, aj, U, ak, V, al, W, am, X, Y, an, ao, h, ap int32
	_ = ap
	s = l1 & -1048576
	c = *(*int32)(unsafe.Add(a, uint32(s)+32))
	Z = *(*int32)(unsafe.Add(a, uint32(c)+1844))
	if Z == 0 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(c)+1840))
	t = -2
	u = l1 * -480352335
	if uint32(u) <= 1 {
		goto f
	}
	e = u & t
g:
	v = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1832)))
	i = int32(uint32(e) >> (uint(v) % 32))
	w = d + i<<2
	j = *(*int32)(unsafe.Add(a, uint32(w)))
	if j == 0 {
		goto a
	}
	x = 32 - v
	if d != 0 {
		goto h
	}
	y = 0
i:
	z = d + y<<2
	if e == j&-2 {
		goto j
	}
k:
	B = -1
	C = int32(int64(B<<(uint(x)%32)) ^ int64(B))
	D = C & (i + 1)
	E = d + D<<2
	F = *(*int32)(unsafe.Add(a, uint32(E)))
	if F == 0 {
		goto a
	}
	k = 2
	l = F
	n = D
	G = E
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if e == l&-2 {
		goto m
	}
n:
	I = (k + n) & C
	J = d + I<<2
	K = *(*int32)(unsafe.Add(a, uint32(J)))
	if K != 0 {
		k = k + 1
		l = K
		n = I
		G = J
		goto l
	}
a:
	m.StepsLeft = b
	return
f:
	e = t
	goto g
h:
	y = int32(1) << (uint(x) % 32)
	goto i
b:
	if uint32(L) < 2 {
		goto a
	}
	o = 0
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ac == o {
		goto o
	}
	p = o
	N = o
p:
	q = f + 4
	O = int32(uint32(l1) >> 3)
	P = int32(1) << (uint(O) % 32)
	Q = s - -64
	R = Q + int32(uint32(l1)>>6)&16380 - 256
	ae = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	if P&ae != 0 {
		r = 2
		goto c
	}
	af = 0
	ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(R)))))
	if ag&P != 0 {
		r = af
		goto c
	}
	S = 1
	T = O&131071 + S
	ah = 0
	ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Q+int32(uint32(T)>>3)&32764-256)))))
	r = base.B2i32(ai&(S<<(uint(T)%32)) != ah)
c:
	m.StepsLeft = b - 1
	Fn3555(m, l0, q, r)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if aj != 0 {
		goto d
	}
	U = f + 16
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if ak&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	W = *(*int32)(unsafe.Add(a, uint32(q)))
	if U == W {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
e:
	am = *(*int32)(unsafe.Add(a, uint32(c)+1844))
	X = 1
	Y = am - X
	*(*int32)(unsafe.Add(a, uint32(c)+1844)) = Y
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1832)))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+1840))
	if ao != 0 {
		goto r
	}
	h = 0
s:
	if base.B2i32(uint32(h) < 5)|base.B2i32(uint32(int32(uint32(h)>>2)) < uint32(Y)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	ap = Fn3604(m, c+1832, int32(uint32(h)>>1))
	a = m.M
	b = m.StepsLeft
d:
	if p == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(p)+104)) = N
	goto a
j:
	A = z + i*24
	aa = *(*int32)(unsafe.Add(a, uint32(A)))
	if aa == l1 {
		L = j
		f = A
		g = w
		goto b
	}
	goto k
m:
	H = z + n*24
	ab = *(*int32)(unsafe.Add(a, uint32(H)))
	if ab == l1 {
		L = l
		f = H
		g = G
		goto b
	}
	goto n
o:
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	p = l0
	N = ad
	goto p
q:
	*(*int32)(unsafe.Add(a, uint32(g))) = 1
	V = *(*int32)(unsafe.Add(a, uint32(q)))
	if U != V {
		goto t
	}
u:
	al = *(*int32)(unsafe.Add(a, uint32(c)+1848))
	*(*int32)(unsafe.Add(a, uint32(c)+1848)) = al + 1
	goto e
t:
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
	goto u
r:
	h = X << (uint(32-an) % 32)
	goto s
}
func Fn3606(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, Q, l, n, R, S, T, o, U, d, f, p, q, r, s, t int32
	var u, V, W, v, w, x, X, y, g, h, z, A, Y, Z, B, aa int32
	var e, i, C, D, E, F, G, ab, ac, H, ad, I, j, k, J, ae int32
	var K, L, N, O, P, af int32
	var ag, ah, ai, aj int64
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if c == 1 {
		goto b
	}
	Q = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(Q)
	l = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	n = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if l|n == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = l
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = n
	ag = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	ah = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = ah
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ag
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	S = R ^ 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(S)
b:
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if uint32(T) < 5 {
		goto f
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
g:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
f:
	o = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if o != 0 {
		goto h
	}
c:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if A != 0 {
		goto i
	}
j:
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if 5 <= uint32(Z) {
		goto g
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if B != 0 {
		goto k
	}
l:
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ae == c {
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(c)
	K = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	N = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if L|N != 0 {
		goto m
	}
	if c != 2 {
		goto a
	}
	O = 0
	if K&1 == O {
		goto a
	}
	P = O
n:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = L
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = N
	ai = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	aj = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = aj
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ai
	af = P & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(af)
a:
	m.StepsLeft = b
	return base.B2i32(A == 0)
h:
	U = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = U
	f = o
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = f << 2
	q = d + p
	r = *(*int32)(unsafe.Add(a, uint32(q-4)))
	if r&7 != 0 {
		g = d
		h = -1
		goto d
	}
	s = q - 8
	t = *(*int32)(unsafe.Add(a, uint32(s)))
	if t&3 != 1 {
		g = d
		h = -2
		goto d
	}
	u = int32(uint32(t) >> 2)
	V = *(*int32)(unsafe.Add(a, uint32(r)+12))
	W = *(*int32)(unsafe.Add(a, uint32(V-16)))
	v = u - int32(uint32(W)>>21)
	if uint32(v) <= uint32(u) {
		goto p
	}
	w = 0
q:
	*(*int32)(unsafe.Add(a, uint32(s))) = w<<2 | 1
	x = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	X = int32(*(*uint8)(unsafe.Add(a, uint32(x+p-4))))
	if X&7 != 0 {
		goto r
	}
	y = -2
s:
	g = x
	h = y
d:
	z = h + f
	if z != 0 {
		d = g
		f = z
		goto o
	}
	goto c
p:
	w = v
	goto q
r:
	y = -1
	goto s
i:
	m.StepsLeft = b - 1
	Y = Fn3564(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto c
	}
	goto j
k:
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = aa
	i = B
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = i << 2
	D = e + C
	E = *(*int32)(unsafe.Add(a, uint32(D-4)))
	if E&7 != 0 {
		j = e
		k = -1
		goto e
	}
	F = D - 8
	G = *(*int32)(unsafe.Add(a, uint32(F)))
	if G&3 != 1 {
		j = e
		k = -2
		goto e
	}
	ab = *(*int32)(unsafe.Add(a, uint32(E)+12))
	ac = *(*int32)(unsafe.Add(a, uint32(ab-16)))
	*(*int32)(unsafe.Add(a, uint32(F))) = int32(uint32(ac)>>19)&8188 + G
	H = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(H+C-4))))
	if ad&7 != 0 {
		goto u
	}
	I = -2
v:
	j = H
	k = I
e:
	J = k + i
	if J != 0 {
		e = j
		i = J
		goto t
	}
	goto l
u:
	I = -1
	goto v
m:
	P = K ^ 1
	goto n
}
func Fn3641(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, z, d, c, e, A, j, k, l, n, B, C, f, o, p, q int32
	var r, g, D, E, F, G, s, t, h, H, u, I, J, K, L, N int32
	var O, P, Q, v, R, S, T, U, w, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, x, aj, ak, al, am, y, an, ao, ap int32
	var aq, ar, as, at, au, av int32
	_, _, _, _, _, _, _, _, _, _, _, _ = E, I, Q, U, X, aa, ad, ai, am, ap, as, av
	i = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == i {
		goto a
	}
	e = c & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(e)+32))
	j = *(*int32)(unsafe.Add(a, uint32(A)+12))
	k = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if k == 2 {
		goto c
	}
	l = base.B2i32(j == 3)
d:
	if l != 1 {
		goto a
	}
	n = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if B == n {
		goto e
	}
	f = n
	o = i
f:
	p = int32(uint32(c) >> 3)
	q = int32(1) << (uint(p) % 32)
	r = e - -64
	g = r + int32(uint32(c)>>6)&16380 - 256
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	if q&D != 0 {
		goto b
	}
	if k == 2 {
		goto g
	}
	s = 1
	t = p&131071 + s
	h = r + int32(uint32(t)>>3)&32764 - 256
	H = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	u = s << (uint(t) % 32)
	if H&u != 0 {
		goto b
	}
	I = 0
	J = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(h)))))
	K = int32(int64(J) | int64(u))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(K))
h:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if L != 0 {
		goto i
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, 8519920)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != aj {
		goto j
	}
k:
	ak = *(*int32)(unsafe.Add(a, uint32(l0)))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+24))
	m.StepsLeft = b - 1
	am = m.T0[al].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+20, 8477795)
	a = m.M
	b = m.StepsLeft
	y = 8519358
	an = *(*int32)(unsafe.Add(a, uint32(l0)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)+4))
	m.StepsLeft = b - 1
	ap = m.T0[ao].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+4, y)
	a = m.M
	b = m.StepsLeft
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	m.StepsLeft = b - 1
	as = m.T0[ar].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, y)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = *(*int32)(unsafe.Add(a, uint32(at)+12))
	m.StepsLeft = b - 1
	av = m.T0[au].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+96, 8502719)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
b:
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = o
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return 1
c:
	l = base.B2i32(int32(1)<<(uint(j)%32)&140 != 0)
	goto d
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	f = l0
	o = C
	goto f
g:
	E = 0
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g)))))
	G = int32(int64(F) | int64(q))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(g))), uint32(G))
	goto h
i:
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = N
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, 8519920)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)))
	if v != R {
		goto l
	}
m:
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+24))
	m.StepsLeft = b - 1
	U = m.T0[T].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+20, 8477795)
	a = m.M
	b = m.StepsLeft
	w = 8519358
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = *(*int32)(unsafe.Add(a, uint32(V)+4))
	m.StepsLeft = b - 1
	X = m.T0[W].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+4, w)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(l0)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	m.StepsLeft = b - 1
	aa = m.T0[Z].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, w)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+12))
	m.StepsLeft = b - 1
	ad = m.T0[ac].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+96, 8502719)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(v))
	goto m
j:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(x))
	goto k
}
func Fn3655(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, z, d, c, e, A, h, i, j, k, B, C, f, l, n, o int32
	var p, q, D, E, r, s, t, F, u, G, H, I, J, K, L, v int32
	var N, O, P, Q, w, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, x, af, ag, ah, ai, y, aj, ak, al, am, an, ao, ap int32
	var aq, ar int32
	_, _, _, _, _, _, _, _, _, _, _, _ = E, G, L, Q, T, W, Z, ae, ai, al, ao, ar
	g = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if c == g {
		goto a
	}
	e = c & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(e)+32))
	h = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if i == 2 {
		goto c
	}
	j = base.B2i32(h == 3)
d:
	if j != 1 {
		goto a
	}
	k = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if B == k {
		goto e
	}
	f = k
	l = g
f:
	n = int32(uint32(c) >> 3)
	o = int32(1) << (uint(n) % 32)
	p = e - -64
	q = p + int32(uint32(c)>>6)&16380 - 256
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if o&D != 0 {
		goto b
	}
	if i == 2 {
		goto g
	}
	r = 1
	s = n&131071 + r
	t = p + int32(uint32(s)>>3)&32764 - 256
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	u = r << (uint(s) % 32)
	if F&u != 0 {
		goto b
	}
	G = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(t))), base.Ui32(u)))
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, 8519920)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != af {
		goto j
	}
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+20, 8477795)
	a = m.M
	b = m.StepsLeft
	y = 8519358
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+4, y)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, y)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+96, 8502719)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
b:
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = l
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return 1
c:
	j = base.B2i32(int32(1)<<(uint(h)%32)&140 != 0)
	goto d
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	f = l0
	l = C
	goto f
g:
	E = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(o)))
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, 8519920)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if v != N {
		goto l
	}
m:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+20, 8477795)
	a = m.M
	b = m.StepsLeft
	w = 8519358
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+4, w)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, w)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+96, 8502719)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(v))
	goto m
j:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(x))
	goto k
}
func Fn3667(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, z, d, c, e, A, h, i, j, k, B, C, f, l, n, o int32
	var p, q, D, E, r, s, t, F, u, G, H, I, J, K, L, v int32
	var N, O, P, Q, w, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, x, af, ag, ah, ai, y, aj, ak, al, am, an, ao, ap int32
	var aq, ar int32
	_, _, _, _, _, _, _, _, _, _, _, _ = E, G, L, Q, T, W, Z, ae, ai, al, ao, ar
	g = 0
	z = m.G0
	d = z - 16
	m.G0 = d
	c = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)))))
	if c == g {
		goto a
	}
	e = c & -1048576
	A = *(*int32)(unsafe.Add(a, uint32(e)+32))
	h = *(*int32)(unsafe.Add(a, uint32(A)+12))
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if i == 2 {
		goto c
	}
	j = base.B2i32(h == 3)
d:
	if j != 1 {
		goto a
	}
	k = 0
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if B == k {
		goto e
	}
	f = k
	l = g
f:
	n = int32(uint32(c) >> 3)
	o = int32(1) << (uint(n) % 32)
	p = e - -64
	q = p + int32(uint32(c)>>6)&16380 - 256
	D = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)))))
	if o&D != 0 {
		goto b
	}
	if i == 2 {
		goto g
	}
	r = 1
	s = n&131071 + r
	t = p + int32(uint32(s)>>3)&32764 - 256
	F = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)))))
	u = r << (uint(s) % 32)
	if F&u != 0 {
		goto b
	}
	G = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(t))), base.Ui32(u)))
h:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if H != 0 {
		goto i
	}
	aa = *(*int32)(unsafe.Add(a, uint32(e)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = aa
	ab = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(l0)))
	ad = *(*int32)(unsafe.Add(a, uint32(ac)+24))
	m.StepsLeft = b - 1
	ae = m.T0[ad].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+12, 8519920)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(d)+12))
	af = *(*int32)(unsafe.Add(a, uint32(c)))
	if x != af {
		goto j
	}
k:
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+24))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+20, 8477795)
	a = m.M
	b = m.StepsLeft
	y = 8519358
	aj = *(*int32)(unsafe.Add(a, uint32(l0)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	m.StepsLeft = b - 1
	al = m.T0[ak].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+4, y)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(l0)))
	an = *(*int32)(unsafe.Add(a, uint32(am)+4))
	m.StepsLeft = b - 1
	ao = m.T0[an].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, y)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)+12))
	m.StepsLeft = b - 1
	ar = m.T0[aq].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+96, 8502719)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
b:
	if f == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+104)) = l
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return 1
c:
	j = base.B2i32(int32(1)<<(uint(h)%32)&140 != 0)
	goto d
e:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(l0)+104)) = 0
	f = l0
	l = C
	goto f
g:
	E = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(q))), base.Ui32(o)))
	goto h
i:
	I = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = I
	J = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(J)+24))
	m.StepsLeft = b - 1
	L = m.T0[K].(func(*base.Module, int32, int32, int32) int32)(m, l0, d+8, 8519920)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(d)+8))
	N = *(*int32)(unsafe.Add(a, uint32(c)))
	if v != N {
		goto l
	}
m:
	O = *(*int32)(unsafe.Add(a, uint32(l0)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+24))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+20, 8477795)
	a = m.M
	b = m.StepsLeft
	w = 8519358
	R = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.StepsLeft = b - 1
	T = m.T0[S].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+4, w)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l0)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+4))
	m.StepsLeft = b - 1
	W = m.T0[V].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+12, w)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(l0)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+12))
	m.StepsLeft = b - 1
	Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, l0, c+96, 8502719)
	a = m.M
	b = m.StepsLeft
	goto b
l:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(v))
	goto m
j:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(c))), uint32(x))
	goto k
}
func Fn3946(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bh, bi, l, b, bj, s, t, d, e, K, ad, g, bk, L, u, N int32
	var v, n, ae, af, ag, ah, ai, w, aj, bl, O, ak, al, am, bm, bn int32
	var an, ao, bo, ap, h, bp, P, x, Q, y, o, aq, ar, as, at, au int32
	var z, av, bq, R, aw, ax, ay, br, bs, az, aA, bt, aB, i, bu, S int32
	var A, T, B, p, aC, aD, aE, aF, aG, C, aH, bv, U, aI, aJ, aK int32
	var bw, bx, aL, aM, by, aN, j, bz, V, D, W, E, q, aO, aP, aQ int32
	var aR, aS, F, aT, bA, X, aU, aV, aW, bB, bC, aX, aY, bD, bE, bF int32
	var bG, aZ, G, a0, a1, r, a2, a3, a4, a5, f, a6, a7, a8, Y, H int32
	var bH, I, bI, bJ, J, Z, aa, ab, bK, bL, ac, k, bM, bN, bO, a9 int32
	var bP, ba, bQ, bR, bb, bc, bd, be, bf, bg, bS, bT, bU int32
	var bV, bW, bX, bY int64
	bh = l1
	bi = m.G0
	l = bi - 16
	m.G0 = l
	b = l0 + 32
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	s = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	t = bj - s
	d = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	e = d + 8
	if l4 != 0 {
		goto m
	}
	K = l0 + 72
n:
	if l2 != 0 {
		goto o
	}
	if l3 != 0 {
		goto p
	}
	if uint32(t) < uint32(e) {
		goto q
	}
	aX = d
	aY = s
r:
	bD = 49
	*(*uint8)(unsafe.Add(a, uint32(aY+aX))) = uint8(bD)
a:
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(bE+bF+2))) = uint16(bh)
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aZ = bG + 4
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aZ
	G = *(*int32)(unsafe.Add(a, uint32(K)))
	if G&1 != 0 {
		goto s
	}
	be = 1
	*(*int32)(unsafe.Add(a, uint32(K))) = aZ << (uint(be) % 32)
	if uint32(G) < 4294967294 {
		goto t
	}
	bf = 0
u:
	bg = bf
v:
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bS+bT+4))) = bg
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bU + 8
	m.G0 = l + 16
	m.StepsLeft = c
	return
m:
	K = l4
	goto n
o:
	if l3 != 0 {
		goto w
	}
	if uint32(t) < uint32(e) {
		goto x
	}
	az = d
	aA = s
y:
	bt = 52
	*(*uint8)(unsafe.Add(a, uint32(aA+az))) = uint8(bt)
	goto a
w:
	if uint32(t) < uint32(e) {
		goto z
	}
	an = d
	ao = s
A:
	bo = 53
	*(*uint8)(unsafe.Add(a, uint32(ao+an))) = uint8(bo)
	goto a
z:
	ad = 1024
	if uint32(e) < uint32(ad) {
		g = ad
		goto f
	}
	if uint32(e) <= 1048576 {
		g = int32(1) << (uint(0-base.I32_clz(d+7)) % 32)
		goto f
	}
	g = (d + 1048583) & -1048576
f:
	bk = m.G0
	L = bk - 32
	m.G0 = L
	u = *(*int32)(unsafe.Add(a, uint32(b)+8))
	N = *(*int32)(unsafe.Add(a, uint32(b)+4))
	v = u - N
	if uint32(v) < uint32(g) {
		goto B
	}
	if uint32(v) <= uint32(g) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = g + N
b:
	m.G0 = L + 32
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	an = bm
	ao = bn
	goto A
C:
	m.StepsLeft = c - 1
	Fn160(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
B:
	n = g - v
	ae = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(n) <= uint32(ae-u) {
		goto D
	}
	if g < 0 {
		goto C
	}
	af = ae - N
	ag = af << 1
	if uint32(g) < uint32(ag) {
		goto E
	}
	ah = g
F:
	if 1073741823 <= uint32(af) {
		goto G
	}
	ai = ah
H:
	m.StepsLeft = c - 1
	w = Fn3894(m, L+12, ai, v, l0+48)
	a = m.M
	c = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if n != 0 {
		goto I
	}
J:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = aj + n
	bl = *(*int32)(unsafe.Add(a, uint32(w)+4))
	O = *(*int32)(unsafe.Add(a, uint32(b)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(b)+8))
	al = bl + (O - ak)
	am = ak - O
	if am != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = al
	bV = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bV
	goto b
D:
	if n != 0 {
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = u + n
	goto b
M:
	base.MemoryFill(m, u, int32(0), n)
	goto N
E:
	ah = ag
	goto F
G:
	ai = 2147483647
	goto H
I:
	base.MemoryFill(m, aj, int32(0), n)
	goto J
K:
	base.MemoryCopy(m, al, O, am)
	goto L
x:
	ap = 1024
	if uint32(e) < uint32(ap) {
		h = ap
		goto g
	}
	if uint32(e) <= 1048576 {
		h = int32(1) << (uint(0-base.I32_clz(d+7)) % 32)
		goto g
	}
	h = (d + 1048583) & -1048576
g:
	bp = m.G0
	P = bp - 32
	m.G0 = P
	x = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Q = *(*int32)(unsafe.Add(a, uint32(b)+4))
	y = x - Q
	if uint32(y) < uint32(h) {
		goto O
	}
	if uint32(y) <= uint32(h) {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h + Q
c:
	m.G0 = P + 32
	br = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	az = br
	aA = bs
	goto y
P:
	m.StepsLeft = c - 1
	Fn160(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
O:
	o = h - y
	aq = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(o) <= uint32(aq-x) {
		goto Q
	}
	if h < 0 {
		goto P
	}
	ar = aq - Q
	as = ar << 1
	if uint32(h) < uint32(as) {
		goto R
	}
	at = h
S:
	if 1073741823 <= uint32(ar) {
		goto T
	}
	au = at
U:
	m.StepsLeft = c - 1
	z = Fn3894(m, P+12, au, y, l0+48)
	a = m.M
	c = m.StepsLeft
	av = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if o != 0 {
		goto V
	}
W:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = av + o
	bq = *(*int32)(unsafe.Add(a, uint32(z)+4))
	R = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ax = bq + (R - aw)
	ay = aw - R
	if ay != 0 {
		goto X
	}
Y:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ax
	bW = *(*int64)(unsafe.Add(a, uint32(z)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bW
	goto c
Q:
	if o != 0 {
		goto Z
	}
aa:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = x + o
	goto c
Z:
	base.MemoryFill(m, x, int32(0), o)
	goto aa
R:
	at = as
	goto S
T:
	au = 2147483647
	goto U
V:
	base.MemoryFill(m, av, int32(0), o)
	goto W
X:
	base.MemoryCopy(m, ax, R, ay)
	goto Y
p:
	if uint32(t) < uint32(e) {
		goto ab
	}
	aL = d
	aM = s
ac:
	by = 50
	*(*uint8)(unsafe.Add(a, uint32(aM+aL))) = uint8(by)
	goto a
ab:
	aB = 1024
	if uint32(e) < uint32(aB) {
		i = aB
		goto h
	}
	if uint32(e) <= 1048576 {
		i = int32(1) << (uint(0-base.I32_clz(d+7)) % 32)
		goto h
	}
	i = (d + 1048583) & -1048576
h:
	bu = m.G0
	S = bu - 32
	m.G0 = S
	A = *(*int32)(unsafe.Add(a, uint32(b)+8))
	T = *(*int32)(unsafe.Add(a, uint32(b)+4))
	B = A - T
	if uint32(B) < uint32(i) {
		goto ad
	}
	if uint32(B) <= uint32(i) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = i + T
d:
	m.G0 = S + 32
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bx = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aL = bw
	aM = bx
	goto ac
ae:
	m.StepsLeft = c - 1
	Fn160(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	p = i - B
	aC = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(p) <= uint32(aC-A) {
		goto af
	}
	if i < 0 {
		goto ae
	}
	aD = aC - T
	aE = aD << 1
	if uint32(i) < uint32(aE) {
		goto ag
	}
	aF = i
ah:
	if 1073741823 <= uint32(aD) {
		goto ai
	}
	aG = aF
aj:
	m.StepsLeft = c - 1
	C = Fn3894(m, S+12, aG, B, l0+48)
	a = m.M
	c = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if p != 0 {
		goto ak
	}
al:
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = aH + p
	bv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	U = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aJ = bv + (U - aI)
	aK = aI - U
	if aK != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aJ
	bX = *(*int64)(unsafe.Add(a, uint32(C)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bX
	goto d
af:
	if p != 0 {
		goto ao
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = A + p
	goto d
ao:
	base.MemoryFill(m, A, int32(0), p)
	goto ap
ag:
	aF = aE
	goto ah
ai:
	aG = 2147483647
	goto aj
ak:
	base.MemoryFill(m, aH, int32(0), p)
	goto al
am:
	base.MemoryCopy(m, aJ, U, aK)
	goto an
q:
	aN = 1024
	if uint32(e) < uint32(aN) {
		j = aN
		goto i
	}
	if uint32(e) <= 1048576 {
		j = int32(1) << (uint(0-base.I32_clz(d+7)) % 32)
		goto i
	}
	j = (d + 1048583) & -1048576
i:
	bz = m.G0
	V = bz - 32
	m.G0 = V
	D = *(*int32)(unsafe.Add(a, uint32(b)+8))
	W = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = D - W
	if uint32(E) < uint32(j) {
		goto aq
	}
	if uint32(E) <= uint32(j) {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = j + W
e:
	m.G0 = V + 32
	bB = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aX = bB
	aY = bC
	goto r
ar:
	m.StepsLeft = c - 1
	Fn160(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	q = j - E
	aO = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if uint32(q) <= uint32(aO-D) {
		goto as
	}
	if j < 0 {
		goto ar
	}
	aP = aO - W
	aQ = aP << 1
	if uint32(j) < uint32(aQ) {
		goto at
	}
	aR = j
au:
	if 1073741823 <= uint32(aP) {
		goto av
	}
	aS = aR
aw:
	m.StepsLeft = c - 1
	F = Fn3894(m, V+12, aS, E, l0+48)
	a = m.M
	c = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if q != 0 {
		goto ax
	}
ay:
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = aT + q
	bA = *(*int32)(unsafe.Add(a, uint32(F)+4))
	X = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aV = bA + (X - aU)
	aW = aU - X
	if aW != 0 {
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aV
	bY = *(*int64)(unsafe.Add(a, uint32(F)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = bY
	goto e
as:
	if q != 0 {
		goto aB
	}
aC:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = D + q
	goto e
aB:
	base.MemoryFill(m, D, int32(0), q)
	goto aC
at:
	aR = aQ
	goto au
av:
	aS = 2147483647
	goto aw
ax:
	base.MemoryFill(m, aT, int32(0), q)
	goto ay
az:
	base.MemoryCopy(m, aV, X, aW)
	goto aA
s:
	a0 = int32(uint32(G) >> 1)
	*(*int32)(unsafe.Add(a, uint32(l))) = a0
	a1 = l + 8
	r = l0 + 56
	a2 = l + 4
	a3 = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if a3 == 0 {
		goto aD
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a2)))
	f = a3
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if a5 < a6 {
		goto aE
	}
	if a5 <= a6 {
		goto aF
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a8 != 0 {
		f = a8
		goto j
	}
	Y = f
	H = f + 4
k:
	bH = *(*int32)(unsafe.Add(a, uint32(r)+8))
	I = *(*int32)(unsafe.Add(a, uint32(bH)))
	bI = *(*int32)(unsafe.Add(a, uint32(I)+32))
	if uint32(bI) <= 23 {
		goto aG
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if J == 0 {
		goto l
	}
	Z = *(*int32)(unsafe.Add(a, uint32(J)+4))
	aa = (0-Z)&7 + Z
	ab = aa + 24
	bK = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if base.B2i32(uint32(bK) < uint32(ab))|base.B2i32(uint32(ab) < uint32(Z)) != 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(J)+4)) = ab
	if aa != 0 {
		k = aa
		goto aH
	}
l:
	m.StepsLeft = c - 1
	bL = Fn2611(m, I, 24)
	a = m.M
	c = m.StepsLeft
	ac = bL
aI:
	if ac == 0 {
		goto aJ
	}
	k = ac
aH:
	bM = *(*int32)(unsafe.Add(a, uint32(a2)))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = Y
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bN
	*(*int32)(unsafe.Add(a, uint32(H))) = k
	bO = *(*int32)(unsafe.Add(a, uint32(r)))
	a9 = *(*int32)(unsafe.Add(a, uint32(bO)))
	if a9 != 0 {
		goto aK
	}
	ba = k
aL:
	bQ = *(*int32)(unsafe.Add(a, uint32(r)+4))
	m.StepsLeft = c - 1
	Fn3977(m, bQ, ba)
	a = m.M
	c = m.StepsLeft
	bR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	bb = 1
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = bR + bb
	bc = k
	bd = bb
aM:
	*(*uint8)(unsafe.Add(a, uint32(a1)+4)) = uint8(bd)
	*(*int32)(unsafe.Add(a, uint32(a1))) = bc
	bg = a0
	goto v
aJ:
	m.StepsLeft = c - 1
	Fn6691(m, 8398187)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aD:
	a4 = l0 + 60
	Y = a4
	H = a4
	goto k
aE:
	a7 = *(*int32)(unsafe.Add(a, uint32(f)))
	if a7 != 0 {
		f = a7
		goto j
	}
	Y = f
	H = f
	goto k
aF:
	bc = f
	bd = 0
	goto aM
aG:
	m.StepsLeft = c - 1
	bJ = Fn2612(m, I, 24)
	a = m.M
	c = m.StepsLeft
	ac = bJ
	goto aI
aK:
	*(*int32)(unsafe.Add(a, uint32(r))) = a9
	bP = *(*int32)(unsafe.Add(a, uint32(H)))
	ba = bP
	goto aL
t:
	bf = int32(uint32(G) >> (uint(be) % 32))
	goto u
}
func Fn4077(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aj, ak, t, n, al, am, o, u, v, w, an, ao, x, c, ap, K int32
	var aq, ar, as, p, at, au, q, y, z, A, av, aw, B, d, L, N int32
	var e, O, P, g, Q, R, S, C, r, k, ax, ay, T, az, U, aA int32
	var aB, V, aC, aD, W, f, X, Y, h, Z, aa, ab, D, s, l, aE int32
	var aF, ac, aG, ad, aH, aI, ae, aJ, aK, E, F, aL, G, af, aM, ag int32
	var aN, ah, aO, ai, aP, aQ, aR, aS, H, aT, i, I, aU, aV, j, J int32
	var aW int32
	_, _ = aO, aQ
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+41)))
	t = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	n = *(*int32)(unsafe.Add(a, uint32(t)))
	al = *(*int32)(unsafe.Add(a, uint32(n)+32))
	if uint32(al) <= 51 {
		goto o
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if o == 0 {
		goto d
	}
	u = *(*int32)(unsafe.Add(a, uint32(o)+4))
	v = (0-u)&7 + u
	w = v + 52
	an = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if base.B2i32(uint32(an) < uint32(w))|base.B2i32(uint32(w) < uint32(u)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = w
	if v != 0 {
		c = v
		goto p
	}
d:
	m.StepsLeft = b - 1
	ao = Fn2611(m, n, 52)
	a = m.M
	b = m.StepsLeft
	x = ao
q:
	if x == 0 {
		goto r
	}
	c = x
p:
	ap = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	K = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	*(*uint8)(unsafe.Add(a, uint32(c)+16)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ap
	*(*int32)(unsafe.Add(a, uint32(c)+17)) = K
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+48)) = uint8(ak)
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(c))) = 25407456
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if aq != 1 {
		goto e
	}
	m.StepsLeft = b - 1
	ar = Fn4023(m, c, l1)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto e
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	p = *(*int32)(unsafe.Add(a, uint32(t)))
	at = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if uint32(at) <= 43 {
		goto s
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q == 0 {
		goto f
	}
	y = *(*int32)(unsafe.Add(a, uint32(q)+4))
	z = (0-y)&7 + y
	A = z + 44
	av = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if base.B2i32(uint32(av) < uint32(A))|base.B2i32(uint32(A) < uint32(y)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = A
	if z != 0 {
		d = z
		goto t
	}
f:
	m.StepsLeft = b - 1
	aw = Fn2611(m, p, 44)
	a = m.M
	b = m.StepsLeft
	B = aw
u:
	if B == 0 {
		goto v
	}
	d = B
t:
	L = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = L
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(as)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = -65536
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 1
	*(*int32)(unsafe.Add(a, uint32(d))) = 25407368
	N = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if N == L {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(N)))
	if e == 0 {
		goto a
	}
	O = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if O == 0 {
		goto w
	}
	g = O
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(d) < uint32(Q) {
		goto x
	}
	if uint32(d) <= uint32(Q) {
		goto h
	}
	S = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if S != 0 {
		g = S
		goto g
	}
	C = g
	r = g + 4
i:
	m.StepsLeft = b - 1
	k = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if k != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	aV = m.G0
	j = aV - 1056
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 8402548
	J = j + 32
	m.StepsLeft = b - 1
	Fn3720(m, J, 8452071, j+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(j))) = J
	aW = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	Fn973(m, aW, 8631474, j)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = J
	base.Wasm_trap_unreachable()
	for {
	}
r:
	aT = m.G0
	i = aT - 1056
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 8402548
	I = i + 32
	m.StepsLeft = b - 1
	Fn3720(m, I, 8452071, i+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(i))) = I
	aU = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	Fn973(m, aU, 8631474, i)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = I
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.StepsLeft = b - 1
	am = Fn2612(m, n, 52)
	a = m.M
	b = m.StepsLeft
	x = am
	goto q
b:
	m.StepsLeft = b
	return H
j:
	aL = *(*int32)(unsafe.Add(a, uint32(F)))
	G = *(*int32)(unsafe.Add(a, uint32(aL)+16))
	af = 0
	aM = *(*int32)(unsafe.Add(a, uint32(G)+8))
	ag = *(*int32)(unsafe.Add(a, uint32(aM)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if af < aN {
		goto z
	}
k:
	m.StepsLeft = b - 1
	aQ = Fn3887(m, ag, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	aR = *(*int32)(unsafe.Add(a, uint32(F)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	m.StepsLeft = b - 1
	Fn4070(m, aS, E)
	a = m.M
	b = m.StepsLeft
	H = E
	goto b
e:
	W = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if W == 0 {
		goto c
	}
	f = *(*int32)(unsafe.Add(a, uint32(W)))
	if f == 0 {
		goto c
	}
	X = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if X == 0 {
		goto A
	}
	h = X
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)+16))
	if uint32(c) < uint32(Z) {
		goto B
	}
	if uint32(c) <= uint32(Z) {
		goto m
	}
	ab = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ab != 0 {
		h = ab
		goto l
	}
	D = h
	s = h + 4
n:
	m.StepsLeft = b - 1
	l = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	m.StepsLeft = b - 1
	au = Fn2612(m, p, 44)
	a = m.M
	b = m.StepsLeft
	B = au
	goto u
a:
	aD = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if aD == 0 {
		H = d
		goto b
	}
	E = d
	F = l1 + 1076
	goto j
h:
	goto a
w:
	P = e + 4
	C = P
	r = P
	goto i
x:
	R = *(*int32)(unsafe.Add(a, uint32(g)))
	if R != 0 {
		g = R
		goto g
	}
	C = g
	r = g
	goto i
y:
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = C
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	ax = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(r))) = k
	ay = *(*int32)(unsafe.Add(a, uint32(e)))
	T = *(*int32)(unsafe.Add(a, uint32(ay)))
	if T != 0 {
		goto D
	}
	U = k
E:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aA, U)
	a = m.M
	b = m.StepsLeft
	aB = *(*int32)(unsafe.Add(a, uint32(e)+8))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = aB + V
	aC = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = aC + V
	goto h
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = T
	az = *(*int32)(unsafe.Add(a, uint32(r)))
	U = az
	goto E
c:
	aK = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if aK != 1 {
		H = c
		goto b
	}
	E = c
	F = l1 + 1076
	goto j
m:
	goto c
A:
	Y = f + 4
	D = Y
	s = Y
	goto n
B:
	aa = *(*int32)(unsafe.Add(a, uint32(h)))
	if aa != 0 {
		h = aa
		goto l
	}
	D = h
	s = h
	goto n
C:
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = c
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = D
	*(*int64)(unsafe.Add(a, uint32(l))) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aE
	*(*int32)(unsafe.Add(a, uint32(s))) = l
	aF = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(aF)))
	if ac != 0 {
		goto F
	}
	ad = l
G:
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aH, ad)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ae = 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = aI + ae
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = aJ + ae
	goto m
F:
	*(*int32)(unsafe.Add(a, uint32(f))) = ac
	aG = *(*int32)(unsafe.Add(a, uint32(s)))
	ad = aG
	goto G
z:
	ah = af
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aO = Fn3887(m, ag, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	ai = ah + 1
	aP = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if ai < aP {
		ah = ai
		goto H
	}
	goto k
	goto k
}
func Fn4123(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, Z, aa, j, ab, ac, ad, L, y, q, ax, ay, ae, az, u, z int32
	var aA, A, c, aB, f, B, N, aC, aD, o, O, aE, v, aF, aG, af int32
	var k, aH, aI, s, P, C, aJ, aK, ag, ah, l, Q, aL, w, aM, aN int32
	var ai, n, aO, aP, t, R, D, aQ, aR, aj, aS, r, aT, E, e, F int32
	var S, G, ak, T, aU, x, al, am, aV, g, an, ao, ap, U, H, p int32
	var aW, aX, aq, aY, ar, aZ, a0, as, a1, V, a2, a3, a4, a5, W, a6 int32
	var a7, a8, a9, ba, bb, bc, at, bd, be, bf, bg, bh, X, bi, bj, bk int32
	var bl, bm, bn, h, bo, bp, I, Y, au, bq, br, bs, bt, bu, bv, bw int32
	var bx, by, bz, av, bA, aw, bB, bC, bD, bE, bF, bG, i, bH, J, K int32
	var bI int32
	var bJ, bK, bL, bM, bN, bO int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = aU, ba, be, bm, bq, br, bs, bt, bu, bv, bw, by, bz, bA, bD, bF
	d = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if d == 0 {
		goto c
	}
	Z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Z == 0 {
		goto k
	}
	j = Z
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+16))
	if uint32(l1) < uint32(ab) {
		goto l
	}
	if uint32(l1) <= uint32(ab) {
		goto c
	}
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if ad != 0 {
		j = ad
		goto d
	}
	L = j
	y = j + 4
e:
	m.StepsLeft = b - 1
	q = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if q == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = l1
	ax = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(q))) = 0
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(y))) = q
	ay = *(*int32)(unsafe.Add(a, uint32(d)))
	ae = *(*int32)(unsafe.Add(a, uint32(ay)))
	if ae != 0 {
		goto n
	}
	u = q
o:
	z = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aA = base.B2i32(z == u)
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(aA)
	if z == u {
		goto b
	}
	A = u
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c = *(*int32)(unsafe.Add(a, uint32(A)+8))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aB != 0 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = *(*int32)(unsafe.Add(a, uint32(f)))
	if B == c {
		goto q
	}
	if B == 0 {
		goto f
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	if aK != 0 {
		goto f
	}
	ag = B
r:
	ah = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+12)) = uint8(ah)
	*(*uint8)(unsafe.Add(a, uint32(f)+12)) = uint8(base.B2i32(z == f))
	*(*uint8)(unsafe.Add(a, uint32(ag)+12)) = uint8(ah)
	if f != z {
		A = f
		goto p
	}
b:
	aR = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aj = 1
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aR + aj
	aS = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aS + aj
c:
	r = l0 + 4
	aT = m.G0
	E = aT - 16
	m.G0 = E
	e = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if e == 0 {
		goto g
	}
	F = e + 4
	S = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if S == 0 {
		goto s
	}
	G = S
	ak = F
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(G)+16))
	aU = base.B2i32(uint32(T) < uint32(l1))
	if uint32(T) < uint32(l1) {
		goto u
	}
	x = G
v:
	if uint32(T) < uint32(l1) {
		goto w
	}
	al = 0
x:
	am = *(*int32)(unsafe.Add(a, uint32(G+al)))
	if am != 0 {
		G = am
		ak = x
		goto t
	}
	if x != F {
		goto y
	}
z:
	g = S
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(g)+16))
	if uint32(l1) < uint32(an) {
		goto A
	}
	if uint32(l1) <= uint32(an) {
		goto B
	}
	ap = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if ap != 0 {
		g = ap
		goto h
	}
	U = g
	H = g + 4
i:
	m.StepsLeft = b - 1
	p = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = l1
	aW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = U
	*(*int64)(unsafe.Add(a, uint32(p))) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = aW
	*(*int32)(unsafe.Add(a, uint32(H))) = p
	aX = *(*int32)(unsafe.Add(a, uint32(e)))
	aq = *(*int32)(unsafe.Add(a, uint32(aX)))
	if aq != 0 {
		goto D
	}
	ar = p
E:
	aZ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	m.StepsLeft = b - 1
	Fn3977(m, aZ, ar)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	as = 1
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = a0 + as
	a1 = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = a1 + as
	V = p
j:
	a2 = *(*int32)(unsafe.Add(a, uint32(V)+20))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if a3 == 1 {
		goto F
	}
G:
	bb = *(*int32)(unsafe.Add(a, uint32(r)))
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	*(*uint8)(unsafe.Add(a, uint32(E)+15)) = uint8(bc)
	at = 1
	m.StepsLeft = b - 1
	bd = Fn3887(m, bb, E+15, at)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	be = Fn658(m, bd, a2)
	a = m.M
	b = m.StepsLeft
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[41])))
	if bf != at {
		goto g
	}
	bg = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	bh = Fn3887(m, bg, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	X = 1
	m.StepsLeft = b - 1
	bi = Fn3887(m, bh, 8578998, X)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bj = Fn3887(m, bi, 8573190, X)
	a = m.M
	b = m.StepsLeft
	bk = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	bl = Fn658(m, bj, bk)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	bm = Fn3887(m, bl, 8478658, X)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = E + 16
	bn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	h = Fn3887(m, bn, 8572967, 2)
	a = m.M
	b = m.StepsLeft
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+8)))
	bp = m.G0
	I = bp - 16
	m.G0 = I
	Y = 1
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = bo & Y
	switch au {
	case 0:
		goto a
	case 1:
		goto I
	case 2:
		goto J
	case 3, 5, 6, 7, 9, 10, 11, 12, 13, 14, 15, 17, 18, 19, 20, 21, 22, 23, 24, 25, 26, 27, 28, 29, 30, 31, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 54, 55, 56, 57, 58, 59, 60, 61, 62, 63:
		goto K
	case 4:
		goto L
	case 8:
		goto M
	case 16:
		goto N
	case 32:
		goto O
	case 64:
		goto P
	default:
	}
	if au == 128 {
		goto Q
	}
K:
	bx = 63
	*(*uint8)(unsafe.Add(a, uint32(I)+15)) = uint8(bx)
	m.StepsLeft = b - 1
	by = Fn3887(m, h, I+15, 1)
	a = m.M
	b = m.StepsLeft
a:
	av = Y << 1
	if av&254 != 0 {
		Y = av
		goto H
	}
	m.G0 = I + 16
	m.StepsLeft = b - 1
	bA = Fn3887(m, h, 8629114, 2)
	a = m.M
	b = m.StepsLeft
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	bB = *(*int32)(unsafe.Add(a, uint32(aw)))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	m.StepsLeft = b - 1
	bD = m.T0[bC].(func(*base.Module, int32, int32, int32) int32)(m, aw, l0, l2)
	a = m.M
	b = m.StepsLeft
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	bF = Fn3887(m, bE, 8623502, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 0
m:
	bG = m.G0
	i = bG + -64
	m.G0 = i
	bH = int32(*(*uint16)(unsafe.Add(a, _consts[42])))
	*(*uint16)(unsafe.Add(a, uint32(i)+48)) = uint16(bH)
	bJ = *(*int64)(unsafe.Add(a, _consts[43]))
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = bJ
	bK = *(*int64)(unsafe.Add(a, _consts[44]))
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = bK
	bL = *(*int64)(unsafe.Add(a, _consts[45]))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = bL
	bM = *(*int64)(unsafe.Add(a, _consts[46]))
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = bM
	bN = *(*int64)(unsafe.Add(a, _consts[47]))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = bN
	bO = *(*int64)(unsafe.Add(a, _consts[48]))
	*(*int64)(unsafe.Add(a, uint32(i))) = bO
	J = 24
	K = 32
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(J&15)+uint32(_consts[49]))))
	*(*uint8)(unsafe.Add(a, uint32(i+K))) = uint8(bI)
	if uint32(J) < 16 {
		goto S
	}
	if 17 < uint32(K) {
		J = int32(uint32(J) >> 4)
		K = K - 1
		goto R
	}
S:
	m.StepsLeft = b - 1
	Fn10871(m, i)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	aa = d + 4
	L = aa
	y = aa
	goto e
l:
	ac = *(*int32)(unsafe.Add(a, uint32(j)))
	if ac != 0 {
		j = ac
		goto d
	}
	L = j
	y = j
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(d))) = ae
	az = *(*int32)(unsafe.Add(a, uint32(y)))
	u = az
	goto o
T:
	l = *(*int32)(unsafe.Add(a, uint32(c)))
	if l != A {
		goto U
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(c))) = Q
	if Q != 0 {
		goto V
	}
	w = f
W:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = w
	aM = *(*int32)(unsafe.Add(a, uint32(w)))
	if aM == c {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = l
Y:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l
	aN = *(*int32)(unsafe.Add(a, uint32(l)+8))
	ai = l
	n = aN
Z:
	aO = 1
	*(*uint8)(unsafe.Add(a, uint32(ai)+12)) = uint8(aO)
	aP = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+12)) = uint8(aP)
	t = *(*int32)(unsafe.Add(a, uint32(n)+4))
	R = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = R
	if R != 0 {
		goto aa
	}
ab:
	D = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = D
	aQ = *(*int32)(unsafe.Add(a, uint32(D)))
	if aQ == n {
		goto ac
	}
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = t
ad:
	*(*int32)(unsafe.Add(a, uint32(t))) = n
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = t
	goto b
f:
	goto T
q:
	N = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if N == 0 {
		goto ae
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(N)+12)))
	if aC == 0 {
		ag = N
		goto r
	}
ae:
	aD = *(*int32)(unsafe.Add(a, uint32(c)))
	if aD == A {
		goto af
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+4))
	O = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = O
	if O != 0 {
		goto ag
	}
	v = f
ah:
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = v
	aF = *(*int32)(unsafe.Add(a, uint32(v)))
	if aF == c {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = o
aj:
	*(*int32)(unsafe.Add(a, uint32(o))) = c
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = o
	aG = *(*int32)(unsafe.Add(a, uint32(o)+8))
	af = o
	k = aG
ak:
	aH = 1
	*(*uint8)(unsafe.Add(a, uint32(af)+12)) = uint8(aH)
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(k)+12)) = uint8(aI)
	s = *(*int32)(unsafe.Add(a, uint32(k)))
	P = *(*int32)(unsafe.Add(a, uint32(s)+4))
	*(*int32)(unsafe.Add(a, uint32(k))) = P
	if P != 0 {
		goto al
	}
am:
	C = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = C
	aJ = *(*int32)(unsafe.Add(a, uint32(C)))
	if aJ == k {
		goto an
	}
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = s
ao:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = s
	goto b
af:
	af = c
	k = f
	goto ak
ag:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = c
	aE = *(*int32)(unsafe.Add(a, uint32(c)+8))
	v = aE
	goto ah
ai:
	*(*int32)(unsafe.Add(a, uint32(v))) = o
	goto aj
al:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = k
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(C))) = s
	goto ao
U:
	ai = c
	n = f
	goto Z
V:
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = c
	aL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = aL
	goto W
X:
	*(*int32)(unsafe.Add(a, uint32(w))) = l
	goto Y
aa:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = n
	goto ab
ac:
	*(*int32)(unsafe.Add(a, uint32(D))) = t
	goto ad
C:
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
s:
	U = F
	H = F
	goto i
u:
	x = ak
	goto v
w:
	al = 4
	goto x
y:
	aV = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if uint32(aV) <= uint32(l1) {
		V = x
		goto j
	}
	goto z
A:
	ao = *(*int32)(unsafe.Add(a, uint32(g)))
	if ao != 0 {
		g = ao
		goto h
	}
	U = g
	H = g
	goto i
B:
	V = g
	goto j
D:
	*(*int32)(unsafe.Add(a, uint32(e))) = aq
	aY = *(*int32)(unsafe.Add(a, uint32(H)))
	ar = aY
	goto E
F:
	a4 = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = b - 1
	a5 = Fn3887(m, a4, 8539853, 2)
	a = m.M
	b = m.StepsLeft
	W = 1
	m.StepsLeft = b - 1
	a6 = Fn3887(m, a5, 8578743, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	a7 = Fn3887(m, a6, 8573190, W)
	a = m.M
	b = m.StepsLeft
	a8 = *(*int32)(unsafe.Add(a, uint32(r)+8))
	m.StepsLeft = b - 1
	a9 = Fn658(m, a7, a8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ba = Fn3887(m, a9, 8478658, W)
	a = m.M
	b = m.StepsLeft
	goto G
Q:
	m.StepsLeft = b - 1
	bz = Fn3887(m, h, 8403408, 1)
	a = m.M
	b = m.StepsLeft
	goto a
M:
	m.StepsLeft = b - 1
	bw = Fn3887(m, h, 8399452, 1)
	a = m.M
	b = m.StepsLeft
	goto a
N:
	m.StepsLeft = b - 1
	bv = Fn3887(m, h, 8406692, 1)
	a = m.M
	b = m.StepsLeft
	goto a
O:
	m.StepsLeft = b - 1
	bu = Fn3887(m, h, 8452466, 1)
	a = m.M
	b = m.StepsLeft
	goto a
L:
	m.StepsLeft = b - 1
	bt = Fn3887(m, h, 8478658, 1)
	a = m.M
	b = m.StepsLeft
	goto a
I:
	m.StepsLeft = b - 1
	bs = Fn3887(m, h, 8487934, 1)
	a = m.M
	b = m.StepsLeft
	goto a
J:
	m.StepsLeft = b - 1
	br = Fn3887(m, h, 8497247, 1)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	m.StepsLeft = b - 1
	bq = Fn3887(m, h, 8533050, 1)
	a = m.M
	b = m.StepsLeft
	goto a
}
func Fn4255(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, k, U, V, W, X, t, Y, Z, d, e, az, l, aA, aB, n int32
	var u, v, w, aC, aD, x, aa, y, z, aE, ab, A, ac, ad, o, ae int32
	var aF, af, ag, ah, B, ai, aj, f, g, aG, p, aH, aI, q, C, D int32
	var E, aJ, aK, F, ak, G, H, aL, al, I, am, an, ao, J, h, ap int32
	var aq, ar, as, K, at, au, i, j, aM, r, aN, aO, s, L, N, O int32
	var aP, aQ, P, av, Q, R, aR, aw, S, ax, ay, T int32
	c = l1
	if uint32(c) <= 65535 {
		goto f
	}
	ad = int32(uint32(c)>>10) - 10304
	o = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(o) < uint32(ae) {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)))
	ag = o - af
	ah = ag >> 1
	if ah <= -2 {
		goto a
	}
	B = ae - af
	ai = ah + 1
	if uint32(ai) < uint32(B) {
		goto h
	}
	aj = ai
i:
	if 2147483646 <= uint32(B) {
		goto j
	}
	f = aj
k:
	if f != 0 {
		goto l
	}
	G = 0
m:
	H = ag + G
	*(*uint16)(unsafe.Add(a, uint32(H))) = uint16(ad)
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	al = *(*int32)(unsafe.Add(a, uint32(l0)))
	I = aL - al
	am = H - I
	if I != 0 {
		goto n
	}
o:
	an = G + f<<1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = an
	*(*int32)(unsafe.Add(a, uint32(l0))) = am
	ao = H
	J = an
p:
	h = ao + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = h
	ap = c&1023 | -9216
	if uint32(h) < uint32(J) {
		goto q
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l0)))
	ar = h - aq
	as = ar >> 1
	if as <= -2 {
		goto a
	}
	K = J - aq
	at = as + 1
	if uint32(at) < uint32(K) {
		goto r
	}
	au = at
s:
	if 2147483646 <= uint32(K) {
		goto t
	}
	i = au
u:
	if i != 0 {
		goto v
	}
	Q = 0
w:
	R = ar + Q
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(ap)
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aw = *(*int32)(unsafe.Add(a, uint32(l0)))
	S = aR - aw
	ax = R - S
	if S != 0 {
		goto x
	}
y:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = Q + i<<1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ax
	ay = R
z:
	T = ay
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = T + 2
	m.StepsLeft = b
	return
a:
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	U = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(k) < uint32(U) {
		goto A
	}
	V = *(*int32)(unsafe.Add(a, uint32(l0)))
	W = k - V
	X = W >> 1
	if X <= -2 {
		goto a
	}
	t = U - V
	Y = X + 1
	if uint32(Y) < uint32(t) {
		goto B
	}
	Z = Y
C:
	if 2147483646 <= uint32(t) {
		goto D
	}
	d = Z
E:
	if d != 0 {
		goto F
	}
	y = 0
G:
	z = W + y
	*(*uint16)(unsafe.Add(a, uint32(z))) = uint16(c)
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	A = aE - ab
	ac = z - A
	if A != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = y + d<<1
	*(*int32)(unsafe.Add(a, uint32(l0))) = ac
	T = z
	goto b
A:
	*(*uint16)(unsafe.Add(a, uint32(k))) = uint16(c)
	T = k
	goto b
B:
	Z = t
	goto C
D:
	d = 2147483647
	goto E
F:
	e = d << 1
	if 0 <= e|d {
		goto J
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	y = aa
	goto G
L:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
J:
	az = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	l = *(*int32)(unsafe.Add(a, uint32(az)))
	aA = *(*int32)(unsafe.Add(a, uint32(l)+32))
	if uint32(aA) < uint32(e) {
		goto M
	}
	n = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if n == 0 {
		goto c
	}
	u = *(*int32)(unsafe.Add(a, uint32(n)+4))
	v = (0-u)&7 + u
	w = v + e
	aC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if base.B2i32(uint32(aC) < uint32(w))|base.B2i32(uint32(w) < uint32(u)) != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = w
	if v != 0 {
		aa = v
		goto N
	}
c:
	m.StepsLeft = b - 1
	aD = Fn2611(m, l, e)
	a = m.M
	b = m.StepsLeft
	x = aD
O:
	if x == 0 {
		goto L
	}
	aa = x
N:
	goto K
M:
	m.StepsLeft = b - 1
	aB = Fn2612(m, l, e)
	a = m.M
	b = m.StepsLeft
	x = aB
	goto O
H:
	base.MemoryCopy(m, ac, ab, A)
	goto I
g:
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(ad)
	aF = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ao = o
	J = aF
	goto p
h:
	aj = B
	goto i
j:
	f = 2147483647
	goto k
l:
	g = f << 1
	if 0 <= g|f {
		goto P
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	G = ak
	goto m
R:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	aG = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	p = *(*int32)(unsafe.Add(a, uint32(aG)))
	aH = *(*int32)(unsafe.Add(a, uint32(p)+32))
	if uint32(aH) < uint32(g) {
		goto S
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if q == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(q)+4))
	D = (0-C)&7 + C
	E = D + g
	aJ = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if base.B2i32(uint32(aJ) < uint32(E))|base.B2i32(uint32(E) < uint32(C)) != 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = E
	if D != 0 {
		ak = D
		goto T
	}
d:
	m.StepsLeft = b - 1
	aK = Fn2611(m, p, g)
	a = m.M
	b = m.StepsLeft
	F = aK
U:
	if F == 0 {
		goto R
	}
	ak = F
T:
	goto Q
S:
	m.StepsLeft = b - 1
	aI = Fn2612(m, p, g)
	a = m.M
	b = m.StepsLeft
	F = aI
	goto U
n:
	base.MemoryCopy(m, am, al, I)
	goto o
q:
	*(*uint16)(unsafe.Add(a, uint32(h))) = uint16(ap)
	ay = h
	goto z
r:
	au = K
	goto s
t:
	i = 2147483647
	goto u
v:
	j = i << 1
	if 0 <= j|i {
		goto V
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
W:
	Q = av
	goto w
X:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	aM = *(*int32)(unsafe.Add(a, uint32(l0+12)))
	r = *(*int32)(unsafe.Add(a, uint32(aM)))
	aN = *(*int32)(unsafe.Add(a, uint32(r)+32))
	if uint32(aN) < uint32(j) {
		goto Y
	}
	s = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if s == 0 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(s)+4))
	N = (0-L)&7 + L
	O = N + j
	aP = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if base.B2i32(uint32(aP) < uint32(O))|base.B2i32(uint32(O) < uint32(L)) != 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = O
	if N != 0 {
		av = N
		goto Z
	}
e:
	m.StepsLeft = b - 1
	aQ = Fn2611(m, r, j)
	a = m.M
	b = m.StepsLeft
	P = aQ
aa:
	if P == 0 {
		goto X
	}
	av = P
Z:
	goto W
Y:
	m.StepsLeft = b - 1
	aO = Fn2612(m, r, j)
	a = m.M
	b = m.StepsLeft
	P = aO
	goto aa
x:
	base.MemoryCopy(m, ax, aw, S)
	goto y
}
func Fn4316(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, F, G, l, ab, h, n, H, o, i, I, p, ac, q, g, ad int32
	var J, ae, af, r, s, ag, t, ah, ai, aj, ak, al, am, an, j, u int32
	var ao, v, w, K, c, d, ap, L, aq, N, ar, O, P, as, Q, R int32
	var S, x, y, at, au, av, aw, ax, ay, az, aA, k, z, aB, aC, T int32
	var A, B, e, f, aD, U, aE, V, aF, W, aG, X, C, Y, Z, aH int32
	var aa, D int32
	var aI, aJ int64
	E = 24
	F = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if F == E {
		goto j
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if h != 0 {
		goto k
	}
	o = 1
l:
	i = o * 24
	m.StepsLeft = b - 1
	I = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	if I != 0 {
		T = h
		A = F
		B = I
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p&1 != 0 {
		goto m
	}
	ac = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+73)) = uint8(ac)
	m.StepsLeft = b
	return 0
a:
	m.StepsLeft = b
	return D
f:
	if T == 0 {
		goto n
	}
	e = B
	f = A
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aD = *(*int32)(unsafe.Add(a, uint32(f)))
	*(*int32)(unsafe.Add(a, uint32(e))) = aD
	U = 4
	aE = *(*int32)(unsafe.Add(a, uint32(f+U)))
	*(*int32)(unsafe.Add(a, uint32(e+U))) = aE
	V = 8
	aF = *(*int32)(unsafe.Add(a, uint32(f+V)))
	*(*int32)(unsafe.Add(a, uint32(e+V))) = aF
	W = 20
	aG = *(*int32)(unsafe.Add(a, uint32(f+W)))
	*(*int32)(unsafe.Add(a, uint32(e+W))) = aG
	X = 12
	aJ = *(*int64)(unsafe.Add(a, uint32(f+X)))
	*(*int64)(unsafe.Add(a, uint32(e+X))) = aJ
	C = 24
	Y = f + C
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if uint32(Y) < uint32(Z+aH*C) {
		e = e + C
		f = Y
		goto o
	}
	aa = Z
p:
	m.StepsLeft = b - 1
	Fn1062(m, aa)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = o
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = B
	D = 1
	goto a
m:
	x = 0
	y = p & -2
	at = *(*int32)(unsafe.Add(a, uint32(y)+112))
	au = m.G1
	av = *(*int32)(unsafe.Add(a, uint32(au+172)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)+112))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+968))
	if ax != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3511(m, at+832)
	a = m.M
	b = m.StepsLeft
	switch x {
	case 0:
		goto q
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
g:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if K != 0 {
		goto t
	}
u:
	S = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = S
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = w
	m.StepsLeft = b
	return S
v:
	r = 0
	s = l & -2
	ag = *(*int32)(unsafe.Add(a, uint32(s)+112))
	t = 24
	ah = m.G1
	ai = *(*int32)(unsafe.Add(a, uint32(ah+172)))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+112))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+968))
	if ak != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, ag+832)
	a = m.M
	b = m.StepsLeft
	switch r {
	case 0:
		goto w
	case 1:
		goto x
	case 2:
		goto y
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
j:
	m.StepsLeft = b - 1
	G = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if G != 0 {
		v = E
		w = G
		goto g
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)))
	if l&1 != 0 {
		goto v
	}
	ab = 1
	*(*uint8)(unsafe.Add(a, uint32(l)+73)) = uint8(ab)
	m.StepsLeft = b
	return 0
z:
	q = *(*int32)(unsafe.Add(a, uint32(l0)))
	if q&1 != 0 {
		goto A
	}
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+74)) = uint8(af)
	m.StepsLeft = b
	return 0
k:
	if 44739242 < uint32(h) {
		goto z
	}
	n = 1
	H = h * 48
	o = h<<(uint(n)%32) | base.B2i32(23 < uint32(n<<(uint(0-base.I32_clz(H-n))%32)-H))
	goto l
A:
	g = q & -2
	if g != 0 {
		goto B
	}
C:
	m.StepsLeft = b
	return 0
B:
	ad = *(*int32)(unsafe.Add(a, uint32(g)+160))
	J = 1
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = ad + J
	m.StepsLeft = b - 1
	Fn1069(m, g, 129, 0)
	a = m.M
	b = m.StepsLeft
	ae = *(*int32)(unsafe.Add(a, uint32(g)+160))
	*(*int32)(unsafe.Add(a, uint32(g)+160)) = ae - J
	goto C
D:
	if u == 0 {
		D = r
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	v = ao
	w = u
	goto g
h:
	goto D
c:
	u = 0
	goto h
d:
	if j != 0 {
		u = j
		goto h
	}
	if s == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, s)
	a = m.M
	b = m.StepsLeft
	goto c
w:
	m.StepsLeft = b - 1
	an = Fn1061(m, t)
	a = m.M
	b = m.StepsLeft
	j = an
	goto d
y:
	m.StepsLeft = b - 1
	am = Fn1064(m, r, t)
	a = m.M
	b = m.StepsLeft
	j = am
	goto d
x:
	m.StepsLeft = b - 1
	al = Fn1063(m, t, 1)
	a = m.M
	b = m.StepsLeft
	j = al
	goto d
t:
	c = v
	d = w
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)))
	*(*int32)(unsafe.Add(a, uint32(d))) = ap
	L = 4
	aq = *(*int32)(unsafe.Add(a, uint32(c+L)))
	*(*int32)(unsafe.Add(a, uint32(d+L))) = aq
	N = 8
	ar = *(*int32)(unsafe.Add(a, uint32(c+N)))
	*(*int32)(unsafe.Add(a, uint32(d+N))) = ar
	O = 12
	aI = *(*int64)(unsafe.Add(a, uint32(c+O)))
	*(*int64)(unsafe.Add(a, uint32(d+O))) = aI
	P = 20
	as = *(*int32)(unsafe.Add(a, uint32(c+P)))
	*(*int32)(unsafe.Add(a, uint32(d+P))) = as
	Q = 24
	R = c + Q
	if uint32(R) < uint32(v+K*24) {
		c = R
		d = d + Q
		goto E
	}
	goto u
F:
	if z == 0 {
		D = x
		goto a
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	T = aB
	A = aC
	B = z
	goto f
i:
	goto F
b:
	z = 0
	goto i
e:
	if k != 0 {
		z = k
		goto i
	}
	if y == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, y)
	a = m.M
	b = m.StepsLeft
	goto b
q:
	m.StepsLeft = b - 1
	aA = Fn1061(m, i)
	a = m.M
	b = m.StepsLeft
	k = aA
	goto e
s:
	m.StepsLeft = b - 1
	az = Fn1064(m, x, i)
	a = m.M
	b = m.StepsLeft
	k = az
	goto e
r:
	m.StepsLeft = b - 1
	ay = Fn1063(m, i, 1)
	a = m.M
	b = m.StepsLeft
	k = ay
	goto e
n:
	aa = A
	goto p
}
func Fn4767(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var as, P, at, f, au, av, aw, Q, ax, g, c, ay, t, az, u, R int32
	var v, aA, w, S, T, o, aB, i, U, V, W, X, Y, p, Z, aa int32
	var x, y, aC, q, r, ab, aD, ac, z, ad, ae, aE, af, aF, ag, j int32
	var ah, aG, aH, ai, aI, aj, aJ, A, B, aK, aL, aM, C, aN, aO, ak int32
	var aP, D, k, s, aQ, E, aR, aS, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var d, F, al, G, h, am, a1, a2, an, H, I, J, ao, a3, a4, a5 int32
	var a6, a7, e, a8, K, a9, L, ap, N, ba, O, aq, l int32
	var n, ar int64
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if as != 0 {
		goto a
	}
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(P)+9)))
	if at&128 == 0 {
		goto a
	}
	f = int32(uint32(l3) >> 8)
	au = *(*int32)(unsafe.Add(a, uint32(P)))
	av = *(*int32)(unsafe.Add(a, uint32(au)))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(av+5))))
	if uint32(f) < uint32(aw) {
		goto a
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	ax = *(*int32)(unsafe.Add(a, uint32(Q)+84))
	m.StepsLeft = b - 1
	g = Fn7024(m, ax+2448, Q, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l4))) = g
	if g == 0 {
		goto j
	}
	o = 0
	if l2&1 == o {
		goto k
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612110
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return l
a:
	l = 0
	goto b
j:
	c = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	ay = *(*int32)(unsafe.Add(a, uint32(c)+1100))
	if ay < 2 {
		l = 0
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+1100)) = 0
	t = c + 1104
	az = *(*int32)(unsafe.Add(a, uint32(c)+1104))
	if t == az {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = -523986010112
	v = c + 1128
	aA = *(*int32)(unsafe.Add(a, uint32(c)+1128))
	if v == aA {
		goto n
	}
o:
	T = 0
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = T
	m.StepsLeft = b
	return T
l:
	*(*int64)(unsafe.Add(a, uint32(c)+1120)) = -523986010112
	u = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1104)) = u + 3936
	R = *(*int32)(unsafe.Add(a, uint32(u)+3940))
	*(*int32)(unsafe.Add(a, uint32(c)+1108)) = R
	*(*int32)(unsafe.Add(a, uint32(R))) = t
	*(*int32)(unsafe.Add(a, uint32(u)+3940)) = t
	goto m
n:
	*(*int32)(unsafe.Add(a, uint32(c)+1140)) = 0
	w = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(c)+1128)) = w + 3816
	S = *(*int32)(unsafe.Add(a, uint32(w)+3820))
	*(*int32)(unsafe.Add(a, uint32(c)+1132)) = S
	*(*int32)(unsafe.Add(a, uint32(S))) = v
	*(*int32)(unsafe.Add(a, uint32(w)+3820)) = v
	goto o
g:
	if ah == 0 {
		goto a
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+4))
	ai = int32(uint32(aH)>>6) & 31
	if uint32(f) < uint32(ai) {
		goto p
	}
	aI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	aj = aI + (f-ai)<<3
q:
	n = *(*int64)(unsafe.Add(a, uint32(aj)))
	if uint64(n) < 18446743571198377984 {
		goto h
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n)&-1048576)))
	if aJ == 0 {
		goto h
	}
	if (n|8589934592)&-4294967296 != -489626271744 {
		goto a
	}
h:
	A = 1
	if n&-4294967296 != -489626271744 {
		l = A
		goto b
	}
	B = base.I32_wrap_i64(n)
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if aK&8 != 0 {
		l = A
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if 1000 < uint32(aL) {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	m.StepsLeft = b - 1
	C = Fn6706(m, aM, B)
	a = m.M
	b = m.StepsLeft
	if C != 0 {
		goto r
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	a8 = *(*int32)(unsafe.Add(a, uint32(e)+1100))
	if 2 <= a8 {
		goto s
	}
t:
	goto a
k:
	aB = *(*int32)(unsafe.Add(a, uint32(g)+12))
	if aB == -1 {
		j = o
		goto c
	}
	i = int32(uint32(l3) >> 12)
	U = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if uint32(i) < uint32(U) {
		goto u
	}
	p = i + 1
	Z = p << 2
	aa = *(*int32)(unsafe.Add(a, uint32(g)))
	if aa == 0 {
		goto v
	}
	m.StepsLeft = b - 1
	y = Fn1064(m, aa, Z)
	a = m.M
	b = m.StepsLeft
	if y == 0 {
		j = o
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(g))) = y
	aC = *(*int32)(unsafe.Add(a, uint32(g)+4))
	q = aC
	r = y
w:
	if q == p {
		goto i
	}
	ab = (p - q) << 2
	if ab == 0 {
		goto i
	}
	base.MemoryFill(m, r+q<<2, int32(0), ab)
i:
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = p
	aD = *(*int32)(unsafe.Add(a, uint32(r+i<<2)))
	ac = aD
	z = int32(uint32(l3)>>7) & 30
	ad = r
x:
	ae = i << 2
	*(*int32)(unsafe.Add(a, uint32(ad+ae))) = ac & int32(int64(int32(3)<<(uint(z)%32))^int64(int32(-1)))
	aE = *(*int32)(unsafe.Add(a, uint32(g)))
	af = aE + ae
	aF = *(*int32)(unsafe.Add(a, uint32(af)))
	ag = 1
	*(*int32)(unsafe.Add(a, uint32(af))) = int32(int64(aF) | int64(ag<<(uint(z)%32)))
	ah = ag
	goto g
c:
	ah = j
	goto g
y:
	j = 0
	goto c
z:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8601810
	base.Wasm_trap_unreachable()
	for {
	}
u:
	V = 1
	W = *(*int32)(unsafe.Add(a, uint32(g)))
	X = *(*int32)(unsafe.Add(a, uint32(W+i<<2)))
	Y = int32(uint32(l3)>>7) & 30
	switch int32(uint32(X)>>(uint(Y)%32))&3 - V {
	case 0:
		j = V
		goto c
	case 1:
		goto y
	case 2:
		goto z
	default:
		ac = X
		z = Y
		ad = W
		goto x
	}
v:
	m.StepsLeft = b - 1
	x = Fn1061(m, Z)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = x
	if x != 0 {
		q = U
		r = x
		goto w
	}
	j = o
	goto c
p:
	aj = l1 + f<<3 + 16
	goto q
r:
	aN = *(*int32)(unsafe.Add(a, uint32(l1)))
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	ak = int32(uint32(aO)>>6) & 31
	if uint32(f) < uint32(ak) {
		goto A
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	D = aP + (f-ak)<<3
B:
	ar = *(*int64)(unsafe.Add(a, uint32(D)))
	if uint64(ar) < 18446743571198377984 {
		goto d
	}
	k = base.I32_wrap_i64(ar)
	s = k & -1048576
	aQ = *(*int32)(unsafe.Add(a, uint32(s)))
	if aQ != 0 {
		goto d
	}
	E = *(*int32)(unsafe.Add(a, uint32(s)+32))
	aR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if aR == 0 {
		goto d
	}
	aS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(s+int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(aS)>>(uint(int32(uint32(k)>>3))%32))&1 != 0 {
		goto d
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if aT == 1 {
		goto C
	}
D:
	aY = *(*int32)(unsafe.Add(a, uint32(E)+4))
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, aY, k, a0)
	a = m.M
	b = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(D))) = base.I64_extend_i32_u(C) | -489626271744
	d = *(*int32)(unsafe.Add(a, uint32(C&-1048576)))
	if d == 0 {
		l = A
		goto b
	}
	F = 1
	al = *(*int32)(unsafe.Add(a, uint32(d)+188))
	G = l1 | 0
	if al != G {
		goto e
	}
	h = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(f) < uint32(h) {
		goto E
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	an = a2 + h
	if uint32(an) < uint32(f) {
		goto e
	}
	H = f + F
	I = an
F:
	if uint32(f) < uint32(h) {
		goto G
	}
	J = h
H:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = J
	if uint32(H) < uint32(I) {
		goto I
	}
	ao = H
J:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ao - J
K:
	m.StepsLeft = b
	return 1
A:
	D = l1 + f<<3 + 16
	goto B
C:
	aU = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+68))
	aW = m.G1
	aX = *(*int32)(unsafe.Add(a, uint32(aW+172)))
	if aV != aX {
		goto d
	}
	goto D
e:
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if a3 != 1 {
		goto f
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(G&-1048576)))
	if a4 != 0 {
		goto f
	}
	if al != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = F
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = f
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = G
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+172))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(a6) < uint32(a7) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, d, 21)
	a = m.M
	b = m.StepsLeft
f:
	goto K
E:
	am = f + F
	if uint32(am) < uint32(h) {
		goto e
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+196))
	H = am
	I = a1 + h
	goto F
G:
	J = f
	goto H
I:
	ao = I
	goto J
N:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	m.StepsLeft = b - 1
	a5 = Fn1126(m, d+160, d+188)
	a = m.M
	b = m.StepsLeft
	if a5 == 0 {
		goto N
	}
	goto M
s:
	*(*int32)(unsafe.Add(a, uint32(e)+1100)) = 0
	K = e + 1104
	a9 = *(*int32)(unsafe.Add(a, uint32(e)+1104))
	if K == a9 {
		goto O
	}
P:
	*(*int64)(unsafe.Add(a, uint32(e)+1120)) = -523986010112
	N = e + 1128
	ba = *(*int32)(unsafe.Add(a, uint32(e)+1128))
	if N == ba {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(e)+1140)) = 0
	goto t
O:
	*(*int64)(unsafe.Add(a, uint32(e)+1120)) = -523986010112
	L = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+1104)) = L + 3936
	ap = *(*int32)(unsafe.Add(a, uint32(L)+3940))
	*(*int32)(unsafe.Add(a, uint32(e)+1108)) = ap
	*(*int32)(unsafe.Add(a, uint32(ap))) = K
	*(*int32)(unsafe.Add(a, uint32(L)+3940)) = K
	goto P
Q:
	*(*int32)(unsafe.Add(a, uint32(e)+1140)) = 0
	O = *(*int32)(unsafe.Add(a, uint32(e)+112))
	*(*int32)(unsafe.Add(a, uint32(e)+1128)) = O + 3816
	aq = *(*int32)(unsafe.Add(a, uint32(O)+3820))
	*(*int32)(unsafe.Add(a, uint32(e)+1132)) = aq
	*(*int32)(unsafe.Add(a, uint32(aq))) = N
	*(*int32)(unsafe.Add(a, uint32(O)+3820)) = N
	goto R
}
func Fn4781(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, N, O, P, Q, R, S, q, T, r, U, V, W, X, Y, Z int32
	var aa, g, ab, s, ac, ad, j, d, t, u, ae, af, ag, v, ah, ai int32
	var aj, w, ak, al, k, am, an, ao, x, ap, aq, ar, as, at, au, av int32
	var e, b, y, aw, ax, ay, z, az, aA, aB, A, aC, aD, l, h, aE int32
	var aF, aG, B, aH, aI, aJ, aK, C, aL, D, aM, aN, aO, E, aP, aQ int32
	var F, aR, aS, n, aT, aU, aV, G, aW, aX, aY, H, aZ, a0, o, a1 int32
	var a2, a3, I, a4, a5, a6, J, a7, a8, p, a9, ba, bb, K, bc, bd int32
	var be, bf, bg, i int32
	var L int64
	f = 0
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+44)))
	if N == f {
		goto b
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	Q = *(*int32)(unsafe.Add(a, uint32(P)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	S = *(*int32)(unsafe.Add(a, uint32(R-4)))
	q = S
c:
	if q != 0 {
		i = f
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	L = *(*int64)(unsafe.Add(a, uint32(T)))
	if L&-4294967296 != -498216206336 {
		i = f
		goto a
	}
	r = base.I32_wrap_i64(L)
	U = *(*int32)(unsafe.Add(a, uint32(r)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	W = *(*int32)(unsafe.Add(a, uint32(V)))
	if W != 25457472 {
		i = f
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+296))
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(Z<<3)+uint32(_consts[50]))))
	if aa&16 != 0 {
		goto d
	}
e:
	m.StepsLeft = c - 1
	ad = Fn4823(m, l0)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	j = Fn4832(m, l0, ad)
	a = m.M
	c = m.StepsLeft
	d = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	t = d + 16
	u = *(*int32)(unsafe.Add(a, uint32(d)+20))
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if u == ae {
		goto f
	}
	v = u
g:
	ah = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ai = 0
	*(*uint8)(unsafe.Add(a, uint32(v+ah))) = uint8(ai)
	aj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	w = aj + 1
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = w
	k = w
h:
	am = *(*int32)(unsafe.Add(a, uint32(d)+24))
	if am == k {
		goto i
	}
	x = k
j:
	ap = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aq = 0
	*(*uint8)(unsafe.Add(a, uint32(x+ap))) = uint8(aq)
	ar = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ar + 1
k:
	at = *(*int32)(unsafe.Add(a, uint32(d)+68))
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = at + 1
	m.StepsLeft = c - 1
	Fn4706(m, d, j)
	a = m.M
	c = m.StepsLeft
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	av = *(*int32)(unsafe.Add(a, uint32(r)))
	m.StepsLeft = c - 1
	Fn11169(m, au, j, av, 4, 0, 20)
	a = m.M
	c = m.StepsLeft
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	b = e + 16
	y = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if y == aw {
		goto l
	}
	z = y
m:
	az = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aA = 39
	*(*uint8)(unsafe.Add(a, uint32(z+az))) = uint8(aA)
	aB = *(*int32)(unsafe.Add(a, uint32(e)+20))
	A = aB + 1
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = A
	l = A
n:
	h = l1 & 255
	aE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if aE == l {
		goto o
	}
	B = l
p:
	aH = *(*int32)(unsafe.Add(a, uint32(e)+16))
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(B+aH))) = uint8(aI)
	aJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aJ + 1
q:
	C = 1
	aL = *(*int32)(unsafe.Add(a, uint32(e)+68))
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = aL + C
	m.StepsLeft = c - 1
	Fn4706(m, e, j)
	a = m.M
	c = m.StepsLeft
	D = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if D == aM {
		goto r
	}
	E = D
s:
	aP = *(*int32)(unsafe.Add(a, uint32(b)))
	*(*uint8)(unsafe.Add(a, uint32(E+aP))) = uint8(h)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+4))
	F = aQ + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = F
	n = F
t:
	aT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if aT == n {
		goto u
	}
	G = n
v:
	aW = *(*int32)(unsafe.Add(a, uint32(b)))
	aX = int32(uint32(h) >> 8)
	*(*uint8)(unsafe.Add(a, uint32(G+aW))) = uint8(aX)
	aY = *(*int32)(unsafe.Add(a, uint32(b)+4))
	H = aY + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = H
	o = H
w:
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a1 == o {
		goto x
	}
	I = o
y:
	a4 = *(*int32)(unsafe.Add(a, uint32(b)))
	a5 = int32(uint32(h) >> 16)
	*(*uint8)(unsafe.Add(a, uint32(I+a4))) = uint8(a5)
	a6 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	J = a6 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = J
	p = J
z:
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if a9 == p {
		goto A
	}
	K = p
B:
	bc = *(*int32)(unsafe.Add(a, uint32(b)))
	bd = int32(uint32(h) >> 24)
	*(*uint8)(unsafe.Add(a, uint32(K+bc))) = uint8(bd)
	be = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = be + 1
C:
	bg = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(bg)+308)) = 8497138
	i = C
a:
	m.StepsLeft = c
	return i
b:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	q = O
	goto c
d:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ab = *(*int32)(unsafe.Add(a, uint32(g)+64))
	s = 1
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = ab + s
	ac = *(*int32)(unsafe.Add(a, uint32(g)+72))
	*(*int32)(unsafe.Add(a, uint32(g)+72)) = ac + s
	goto e
D:
	ak = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(ak)
	al = *(*int32)(unsafe.Add(a, uint32(d)+20))
	k = al
	goto h
f:
	m.StepsLeft = c - 1
	af = Fn11088(m, t, 1, 64)
	a = m.M
	c = m.StepsLeft
	if af == 0 {
		goto D
	}
	ag = *(*int32)(unsafe.Add(a, uint32(d)+20))
	v = ag
	goto g
E:
	as = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+60)) = uint8(as)
	goto k
i:
	m.StepsLeft = c - 1
	an = Fn11088(m, t, 1, 64)
	a = m.M
	c = m.StepsLeft
	if an == 0 {
		goto E
	}
	ao = *(*int32)(unsafe.Add(a, uint32(d)+20))
	x = ao
	goto j
F:
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(aC)
	aD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	l = aD
	goto n
l:
	m.StepsLeft = c - 1
	ax = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if ax == 0 {
		goto F
	}
	ay = *(*int32)(unsafe.Add(a, uint32(e)+20))
	z = ay
	goto m
G:
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+60)) = uint8(aK)
	goto q
o:
	m.StepsLeft = c - 1
	aF = Fn11088(m, b, 1, 64)
	a = m.M
	c = m.StepsLeft
	if aF == 0 {
		goto G
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+20))
	B = aG
	goto p
H:
	aR = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aR)
	aS = *(*int32)(unsafe.Add(a, uint32(b)+4))
	n = aS
	goto t
r:
	m.StepsLeft = c - 1
	aN = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if aN == 0 {
		goto H
	}
	aO = *(*int32)(unsafe.Add(a, uint32(b)+4))
	E = aO
	goto s
I:
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(aZ)
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	o = a0
	goto w
u:
	m.StepsLeft = c - 1
	aU = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if aU == 0 {
		goto I
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+4))
	G = aV
	goto v
J:
	a7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(a7)
	a8 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	p = a8
	goto z
x:
	m.StepsLeft = c - 1
	a2 = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if a2 == 0 {
		goto J
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	I = a3
	goto y
K:
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+44)) = uint8(bf)
	goto C
A:
	m.StepsLeft = c - 1
	ba = Fn1773(m, b, 1)
	a = m.M
	c = m.StepsLeft
	if ba == 0 {
		goto K
	}
	bb = *(*int32)(unsafe.Add(a, uint32(b)+4))
	K = bb
	goto B
}
func Fn4957(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, c, I, J, K, d, f, L, p, q, r, s, N, O, t, g int32
	var P, h, u, Q, R, S, T, U, v, V, W, w, X, Y, x, j int32
	var i, Z, k, l, n, y, z, A, B, aa, C, ab, ac, ad, ae, af int32
	var D, ag, ah, ai, aj, ak, al, am int32
	var e, E, an, ao, F, o, ap, aq, ar, as, at, G, au, av, aw int64
	_ = ai
	H = m.G0
	c = H - 96
	m.G0 = c
	I = *(*int32)(unsafe.Add(a, uint32(l1)+68))
	J = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+12)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l1 + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(l1)+68)) = l0 + 4
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25432296
	if l2 != 0 {
		goto b
	}
	d = 0
c:
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = e
	f = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+160)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+168)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+104)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+208)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+200)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+192)) = e
	if l2 != 0 {
		goto d
	}
	p = -1
e:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+268)) = uint8(q)
	*(*int64)(unsafe.Add(a, uint32(l0)+224)) = 1099511627776
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = p
	E = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+232)) = E
	*(*int64)(unsafe.Add(a, uint32(l0)+240)) = E
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = q
	if d != 0 {
		goto f
	}
g:
	m.G0 = c + 96
	m.StepsLeft = b
	return l0
b:
	K = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	d = K
	goto c
d:
	L = *(*int32)(unsafe.Add(a, uint32(l2)+220))
	p = L
	goto e
f:
	r = l0 + 252
	s = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+268)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+268)) = uint8(s)
	switch s {
	case 0:
		goto a
	case 1:
		goto h
	case 2:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a:
	t = l0 + 100
	g = l0 + 24
	P = m.G0
	h = P - 16
	m.G0 = h
	m.StepsLeft = b - 1
	u = Fn4935(m, d)
	a = m.M
	b = m.StepsLeft
	Q = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if Q == 7 {
		goto j
	}
	m.StepsLeft = b - 1
	ai = Fn4937(m, d)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	N = *(*int32)(unsafe.Add(a, uint32(l2)+252))
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = N
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+256)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+256)) = uint8(O)
	ao = *(*int64)(unsafe.Add(a, uint32(l2)+260))
	*(*int64)(unsafe.Add(a, uint32(l0)+260)) = ao
	goto a
h:
	an = *(*int64)(unsafe.Add(a, uint32(l2)+252))
	*(*int64)(unsafe.Add(a, uint32(r))) = an
	goto a
k:
	ap = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = ap
	aq = *(*int64)(unsafe.Add(a, uint32(c)+24))
	*(*int64)(unsafe.Add(a, uint32(g)+24)) = aq
	ar = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = ar
	as = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = as
	at = *(*int64)(unsafe.Add(a, uint32(c)))
	*(*int64)(unsafe.Add(a, uint32(g))) = at
	G = *(*int64)(unsafe.Add(a, uint32(c)+40))
	*(*int64)(unsafe.Add(a, uint32(l0)+64)) = G
	au = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = au
	aj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = aj
	if base.I32_wrap_i64(G) != 0 {
		goto l
	}
m:
	av = *(*int64)(unsafe.Add(a, uint32(c)+84))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = av
	aw = *(*int64)(unsafe.Add(a, uint32(c)+76))
	*(*int64)(unsafe.Add(a, uint32(t))) = aw
	am = *(*int32)(unsafe.Add(a, uint32(l2)+216))
	*(*int32)(unsafe.Add(a, uint32(l0)+216)) = am - 1
	m.StepsLeft = b - 1
	Fn4946(m, l0)
	a = m.M
	b = m.StepsLeft
	goto g
j:
	R = *(*int32)(unsafe.Add(a, uint32(d)+24))
	S = *(*int32)(unsafe.Add(a, uint32(R)+120))
	T = *(*int32)(unsafe.Add(a, uint32(S)+28))
	U = *(*int32)(unsafe.Add(a, uint32(u)+28))
	m.StepsLeft = b - 1
	v = Fn4935(m, d)
	a = m.M
	b = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(v)+36))
	W = *(*int32)(unsafe.Add(a, uint32(v)+32))
	m.StepsLeft = b - 1
	w = Fn4935(m, d)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(w)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(w)+28))
	x = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = x
	j = u + U
	*(*int32)(unsafe.Add(a, uint32(c))) = T + j
	i = j + (X - Y)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i + (V - W)
	if j != 0 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	B = Fn4935(m, d)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(B)+36))
	m.StepsLeft = b - 1
	C = Fn4935(m, d)
	a = m.M
	b = m.StepsLeft
	ab = *(*int32)(unsafe.Add(a, uint32(C)+40))
	ac = *(*int32)(unsafe.Add(a, uint32(C)+36))
	m.StepsLeft = b - 1
	Fn4699(m, c+40, c, B+aa, ab-ac)
	a = m.M
	b = m.StepsLeft
	ad = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ad == 7 {
		goto p
	}
	D = d
q:
	ag = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = r
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ag
	m.StepsLeft = b - 1
	ah = Fn4935(m, d)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = ah
	m.G0 = h + 16
	goto k
n:
	m.StepsLeft = b - 1
	Fn4977(m, 43, 8463534, 0)
	a = m.M
	b = m.StepsLeft
	Z = *(*int32)(unsafe.Add(a, uint32(c)))
	k = Z
	l = x
	F = 0
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 1
	y = k + n
	*(*int32)(unsafe.Add(a, uint32(c))) = y
	z = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	o = base.I64_extend_i32_u(int32(uint32(z)>>(uint(n)%32)))<<(uint(base.I64_extend_i32_u(l))%64) | F
	if z&n != 0 {
		k = y
		l = l + 7
		F = o
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = int64(uint64(o) >> 6)
	A = base.I32_wrap_i64(o) & 63
	*(*uint8)(unsafe.Add(a, uint32(c)+20)) = uint8(A)
	*(*int32)(unsafe.Add(a, uint32(h))) = A
	m.StepsLeft = b - 1
	Fn4977(m, 43, 8406582, h)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	ae = *(*int32)(unsafe.Add(a, uint32(d)+24))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+120))
	D = af + 20
	goto q
l:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+56))
	al = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	m.StepsLeft = b - 1
	m.T0[al].(func(*base.Module, int32, int32))(m, c+56, l0+80)
	a = m.M
	b = m.StepsLeft
	goto m
}
func Fn5037(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ad, x, c, ae, y, af, ag, ah, f, n, ai, z, aj, A, o, ak int32
	var al, B, C, am, an, D, ao, E, F, ap, aq, g, ar, as, i, at int32
	var p, au, j, av, d, k, G, h, aw, ax, ay, H, az, aA, aB, I int32
	var J, q, K, aC, aD, r, s, L, e, t, aE, N, aF, O, u, aG int32
	var aH, P, Q, aI, aJ, R, aK, S, T, aL, aM, aN, aO, aP, aQ, aR int32
	var aS, aT, aU, U, aV, V, aW, aX, aY, W, X, aZ, a0, Y, a1, a2 int32
	var v, a3, Z, a4, aa, a5, a6, a7, w, ab, a8, ac, a9, l, ba, bb int32
	var bc, bd int32
	var be, bf int64
	ad = m.G0
	x = 48
	c = ad - x
	m.G0 = c
	be = *(*int64)(unsafe.Add(a, uint32(l3)))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = be
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l1 + 52
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	y = 16
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = c + y
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae
	af = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ag = *(*int32)(unsafe.Add(a, uint32(l4)))
	*(*int32)(unsafe.Add(a, uint32(l1)+48)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l1 + x
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ag
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(ah+y)))
	if f == 0 {
		goto a
	}
	n = f & -1048576
	ai = *(*int32)(unsafe.Add(a, uint32(n)))
	if ai != 0 {
		goto a
	}
	z = n - -64
	aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(f)>>6)&16380-256)))))
	A = int32(uint32(f) >> 3)
	if int32(uint32(aj)>>(uint(A)%32))&1 != 0 {
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(n)+32))
	ak = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)+8))))
	if ak != 0 {
		goto i
	}
	ao = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if ao == 1 {
		goto a
	}
	E = 1
	F = A&131071 + E
	ap = 0
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(z+int32(uint32(F)>>3)&32764-256)))))
	if int32(uint32(aq)>>(uint(F)%32))&E == ap {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, f)
	a = m.M
	b = m.StepsLeft
a:
	g = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ar = *(*int32)(unsafe.Add(a, uint32(f)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	i = *(*int32)(unsafe.Add(a, uint32(as)+4))
	at = *(*int32)(unsafe.Add(a, uint32(i)+792))
	p = 1
	*(*int32)(unsafe.Add(a, uint32(i)+792)) = at + p
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = i
	au = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = au
	j = c + 12
	av = m.G0
	d = av - 16
	m.G0 = d
	k = *(*int32)(unsafe.Add(a, uint32(j)))
	switch k & 7 {
	case 0:
		goto j
	default:
		r = p
	case 4:
		goto k
	}
e:
	m.G0 = d + 16
	if r == 0 {
		goto f
	}
	s = c + 24
	bf = *(*int64)(unsafe.Add(a, uint32(c)+24))
	L = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bf != base.I64_extend_i32_u(L)|-498216206336 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(L+16)))
	if e == 0 {
		goto b
	}
	t = e & -1048576
	aE = *(*int32)(unsafe.Add(a, uint32(t)))
	if aE != 0 {
		goto b
	}
	N = t - -64
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N+int32(uint32(e)>>6)&16380-256)))))
	O = int32(uint32(e) >> 3)
	if int32(uint32(aF)>>(uint(O)%32))&1 != 0 {
		goto b
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)+32))
	aG = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u)+8))))
	if aG != 0 {
		goto l
	}
	aK = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if aK == 1 {
		goto b
	}
	S = 1
	T = O&131071 + S
	aL = 0
	aM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N+int32(uint32(T)>>3)&32764-256)))))
	if int32(uint32(aM)>>(uint(T)%32))&S == aL {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3593(m, e)
	a = m.M
	b = m.StepsLeft
b:
	aN = *(*int32)(unsafe.Add(a, uint32(e)))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+4)))
	if aO&48 == 0 {
		goto m
	}
n:
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(e) | -498216206336
o:
	aU = *(*int32)(unsafe.Add(a, uint32(l2)))
	U = *(*int32)(unsafe.Add(a, uint32(aU+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = U
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = l1 + 12
	aV = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aV
	V = c + 44
	aW = *(*int32)(unsafe.Add(a, uint32(U)))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)))
	aY = *(*int32)(unsafe.Add(a, uint32(aX)))
	W = *(*int32)(unsafe.Add(a, uint32(aY)+20))
	if W == 0 {
		goto h
	}
	X = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if X == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	aZ = m.T0[X].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l1, V, s, j, l5)
	a = m.M
	b = m.StepsLeft
	Y = aZ
p:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	v = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	if g != 0 {
		goto q
	}
	Z = 0
r:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = Z
	if v != 0 {
		goto s
	}
t:
	aa = 0
	if Y == aa {
		l = aa
		goto c
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)))
	m.StepsLeft = b - 1
	a7 = Fn1079(m, a6, l1, l5)
	a = m.M
	b = m.StepsLeft
	l = a7
c:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(ba))) = bb
	bc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(bc))) = bd
	m.G0 = c + 48
	m.StepsLeft = b
	return l
i:
	al = *(*int32)(unsafe.Add(a, uint32(o)+4))
	B = 7
	C = f & B
	if C == B {
		goto u
	}
	D = C
v:
	m.StepsLeft = b - 1
	Fn3508(m, al, f&-8, D)
	a = m.M
	b = m.StepsLeft
	goto a
u:
	am = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	an = *(*int32)(unsafe.Add(a, uint32(am<<2)+uint32(_consts[11])))
	D = an
	goto v
f:
	w = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = g
	ab = 0
	if g != 0 {
		goto w
	}
	ac = 0
x:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = ac
	if w == 0 {
		l = ab
		goto c
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(w)+792))
	*(*int32)(unsafe.Add(a, uint32(w)+792)) = a9 - 1
	l = ab
	goto c
k:
	G = 4
	h = k ^ G
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+28))
	*(*int32)(unsafe.Add(a, uint32(l1)+28)) = d + G
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = aw
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = l1 + 28
	ax = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if ax != -1 {
		goto y
	}
	H = *(*int32)(unsafe.Add(a, uint32(k&-1048576)+32))
	az = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	if H == az {
		q = h
		goto d
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(H)+16)))
	if aA != 1 {
		goto z
	}
	I = h
A:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = I
	m.StepsLeft = b - 1
	J = Fn6029(m, l1, d+12)
	a = m.M
	b = m.StepsLeft
	if J != 0 {
		q = J
		goto d
	}
	K = 0
B:
	aC = *(*int32)(unsafe.Add(a, uint32(d)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(aC))) = aD
	r = K
	goto e
j:
	m.StepsLeft = b - 1
	Fn3402(m, l1, k)
	a = m.M
	b = m.StepsLeft
	r = p
	goto e
d:
	*(*int32)(unsafe.Add(a, uint32(j))) = q | 4
	K = 1
	goto B
y:
	m.StepsLeft = b - 1
	Fn3403(m, l1, h)
	a = m.M
	b = m.StepsLeft
	ay = *(*int32)(unsafe.Add(a, uint32(d)+12))
	q = ay
	goto d
z:
	aB = *(*int32)(unsafe.Add(a, uint32(h)))
	I = aB
	goto A
g:
	aR = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	m.StepsLeft = b - 1
	aT = Fn1079(m, aS, l1, s)
	a = m.M
	b = m.StepsLeft
	if aT == 0 {
		goto f
	}
	goto o
l:
	aH = *(*int32)(unsafe.Add(a, uint32(u)+4))
	P = 7
	Q = e & P
	if Q == P {
		goto C
	}
	R = Q
D:
	m.StepsLeft = b - 1
	Fn3508(m, aH, e&-8, R)
	a = m.M
	b = m.StepsLeft
	goto b
C:
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI<<2)+uint32(_consts[11])))
	R = aJ
	goto D
m:
	aP = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	if aQ == 25437567 {
		goto g
	}
	goto n
h:
	m.StepsLeft = b - 1
	a0 = Fn6978(m, l1, V, s, j, l5)
	a = m.M
	b = m.StepsLeft
	Y = a0
	goto p
q:
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	Z = a3
	goto r
s:
	a4 = *(*int32)(unsafe.Add(a, uint32(v)+792))
	*(*int32)(unsafe.Add(a, uint32(v)+792)) = a4 - 1
	goto t
w:
	a8 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	ac = a8
	goto x
}
func Fn5047(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var z, U, d, V, W, f, p, X, A, Y, B, q, Z, aa, C, D int32
	var ab, ac, E, ad, F, G, ae, af, r, ag, ah, l, ai, aj, ak, c int32
	var al, h, am, an, ao, ap, H, aq, ar, as, at, s, n, i, I, j int32
	var o, au, t, av, aw, ax, ay, az, aA, aB, aC, aD, aE, e, J, g int32
	var K, aF, aG, L, u, v, w, N, aH, aI, aJ, aK, aL, aM, aN, aO int32
	var k, aP, aQ, x, aR, O, aS, P, aT, aU, aV, aW, aX, aY, aZ, a0 int32
	var Q, a1, a2 int32
	var R, a3, S, T, y int64
	z = 0
	U = m.G0
	d = U - 32
	m.G0 = d
	V = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = z
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l1 + 36
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = V
	W = *(*int32)(unsafe.Add(a, uint32(l2)))
	f = *(*int32)(unsafe.Add(a, uint32(W+16)))
	if f == z {
		goto a
	}
	p = f & -1048576
	X = *(*int32)(unsafe.Add(a, uint32(p)))
	if X != 0 {
		goto a
	}
	A = p - -64
	Y = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(f)>>6)&16380-256)))))
	B = int32(uint32(f) >> 3)
	if int32(uint32(Y)>>(uint(B)%32))&1 != 0 {
		goto a
	}
	q = *(*int32)(unsafe.Add(a, uint32(p)+32))
	Z = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(q)+8))))
	if Z != 0 {
		goto f
	}
	ad = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if ad == 1 {
		goto a
	}
	F = 1
	G = B&131071 + F
	ae = 0
	af = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A+int32(uint32(G)>>3)&32764-256)))))
	if int32(uint32(af)>>(uint(G)%32))&F == ae {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3593(m, f)
	a = m.M
	b = m.StepsLeft
a:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(f)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	l = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(l)+792))
	*(*int32)(unsafe.Add(a, uint32(l)+792)) = ai + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = l
	aj = *(*int32)(unsafe.Add(a, uint32(l)+4))
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = aj
	ak = m.G0
	c = ak - 32
	m.G0 = c
	al = *(*int32)(unsafe.Add(a, uint32(l2)))
	h = *(*int32)(unsafe.Add(a, uint32(al+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h
	*(*int32)(unsafe.Add(a, uint32(c))) = l1 + 12
	am = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = am
	an = *(*int32)(unsafe.Add(a, uint32(h)))
	ao = *(*int32)(unsafe.Add(a, uint32(an)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	if ap == 25457472 {
		goto g
	}
	m.StepsLeft = b - 1
	aO = Fn5067(m, l1, c+8)
	a = m.M
	b = m.StepsLeft
	k = aO
e:
	aP = *(*int32)(unsafe.Add(a, uint32(c)))
	aQ = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aP))) = aQ
	m.G0 = c + 32
	x = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	*(*int32)(unsafe.Add(a, uint32(l1)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = k
	if r != 0 {
		goto h
	}
	O = 0
i:
	*(*int32)(unsafe.Add(a, uint32(l1)+84)) = O
	if x != 0 {
		goto j
	}
k:
	if k == 0 {
		goto l
	}
	P = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l1 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = P
	aT = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = aT
	m.StepsLeft = b - 1
	Fn3402(m, l1, P)
	a = m.M
	b = m.StepsLeft
	aU = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	aV = *(*int32)(unsafe.Add(a, uint32(aU)+1856))
	aW = *(*int32)(unsafe.Add(a, uint32(d)+28))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+28)))
	m.StepsLeft = b - 1
	aY = Fn5545(m, aV, l1, d+16, aX)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(aZ))) = a0
	Q = aY
m:
	a1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	a2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(a1))) = a2
	m.G0 = d + 32
	m.StepsLeft = b
	return Q
f:
	aa = *(*int32)(unsafe.Add(a, uint32(q)+4))
	C = 7
	D = f & C
	if D == C {
		goto n
	}
	E = D
o:
	m.StepsLeft = b - 1
	Fn3508(m, aa, f&-8, E)
	a = m.M
	b = m.StepsLeft
	goto a
n:
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab<<2)+uint32(_consts[11])))
	E = ac
	goto o
g:
	R = *(*int64)(unsafe.Add(a, uint32(h+40)))
	if R&-4294967296 != -523986010112 {
		goto p
	}
	H = 24
	a3 = *(*int64)(unsafe.Add(a, uint32(h+H)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1 + H
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(a3)
	aq = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aq
	*(*int32)(unsafe.Add(a, uint32(l1)+24)) = c + 12
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+1856))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(h+32))))
	m.StepsLeft = b - 1
	s = Fn5545(m, as, l1, c+20, at)
	a = m.M
	b = m.StepsLeft
	if s != 0 {
		goto q
	}
r:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	k = s
	goto e
p:
	k = base.I32_wrap_i64(R)
	goto e
q:
	n = *(*int32)(unsafe.Add(a, uint32(c)+8))
	S = -502511173632
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = base.I64_extend_i32_u(s) | S
	i = 3
	I = n + 40
	T = *(*int64)(unsafe.Add(a, uint32(I)))
	if uint64(T) < uint64(S) {
		goto c
	}
	j = base.I32_wrap_i64(T)
	o = j & -1048576
	au = *(*int32)(unsafe.Add(a, uint32(o)))
	if au != 0 {
		goto c
	}
	t = *(*int32)(unsafe.Add(a, uint32(o)+32))
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t)+8))))
	if av == 0 {
		goto c
	}
	aw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o+int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(aw)>>(uint(int32(uint32(j)>>3))%32))&1 != 0 {
		goto c
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if ax == 1 {
		goto s
	}
t:
	aC = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	aE = *(*int32)(unsafe.Add(a, uint32(aD<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, aC, j, aE)
	a = m.M
	b = m.StepsLeft
c:
	y = *(*int64)(unsafe.Add(a, uint32(c+24)))
	*(*int64)(unsafe.Add(a, uint32(I))) = y
	if uint64(y) < 18446743571198377984 {
		goto b
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(y)&-1048576)))
	if e == 0 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if J != n {
		goto d
	}
	g = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(i) < uint32(g) {
		goto u
	}
	aG = *(*int32)(unsafe.Add(a, uint32(e)+196))
	L = aG + g
	if uint32(L) < uint32(i) {
		goto d
	}
	u = 4
	v = L
v:
	if uint32(i) < uint32(g) {
		goto w
	}
	w = g
x:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = w
	if uint32(u) < uint32(v) {
		goto y
	}
	N = u
z:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = N - w
A:
	goto r
s:
	ay = *(*int32)(unsafe.Add(a, uint32(o)+4))
	az = *(*int32)(unsafe.Add(a, uint32(ay)+68))
	aA = m.G1
	aB = *(*int32)(unsafe.Add(a, uint32(aA+172)))
	if az != aB {
		goto c
	}
	goto t
B:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto A
d:
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aH != 1 {
		goto b
	}
	aI = *(*int32)(unsafe.Add(a, uint32(n&-1048576)))
	if aI != 0 {
		goto b
	}
	if J != 0 {
		goto C
	}
D:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = i
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = n
	aK = *(*int32)(unsafe.Add(a, uint32(e)+172))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(aK) < uint32(aL) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto b
u:
	K = 4
	if uint32(K) < uint32(g) {
		goto d
	}
	aF = *(*int32)(unsafe.Add(a, uint32(e)+196))
	u = K
	v = aF + g
	goto v
w:
	w = i
	goto x
y:
	N = v
	goto z
C:
	m.StepsLeft = b - 1
	aJ = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if aJ == 0 {
		goto B
	}
	goto D
h:
	aR = *(*int32)(unsafe.Add(a, uint32(r)+4))
	O = aR
	goto i
j:
	aS = *(*int32)(unsafe.Add(a, uint32(x)+792))
	*(*int32)(unsafe.Add(a, uint32(x)+792)) = aS - 1
	goto k
l:
	Q = 0
	goto m
}
func Fn5227(m *base.Module, l0 int64, l1 int64, l2 int32, l3 int32) int64 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, i, j, q, c, r, I, s, t, e, u, v, J, w, K, k int32
	var x, L, N, d, O, y, z, P, l, A, n, Q, R, S, o, T int32
	var U, f, V, W, B, X, Y, Z, g, aa, C, p, ab, ac, D, E int32
	var F, ad, ae, G int32
	var af, H, ag int64
	h = *(*int32)(unsafe.Add(a, uint32(l3)+284))
	i = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = l0
	j = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = l1
	q = 1
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = q
	c = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	r = *(*int32)(unsafe.Add(a, uint32(l3)+280))
	I = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	s = 8
	*(*int64)(unsafe.Add(a, uint32(h-s))) = 4294967296
	t = 12
	e = h - t
	*(*int32)(unsafe.Add(a, uint32(e))) = I + 48
	*(*int32)(unsafe.Add(a, uint32(r))) = e
	u = 16
	v = h - u
	*(*int32)(unsafe.Add(a, uint32(v))) = t
	J = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(J)+36)) = e
	w = *(*int32)(unsafe.Add(a, uint32(c)+112))
	K = *(*int32)(unsafe.Add(a, uint32(w)+60))
	*(*int32)(unsafe.Add(a, uint32(w)+60)) = v
	k = *(*int32)(unsafe.Add(a, uint32(l3)))
	x = i + s
	L = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	N = m.G0
	d = N - u
	m.G0 = d
	O = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	*(*int32)(unsafe.Add(a, uint32(l2)+4)) = O + q
	y = j + 24
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = y
	z = *(*int32)(unsafe.Add(a, uint32(k)+16))
	P = *(*int32)(unsafe.Add(a, uint32(z)+92))
	if P == 0 {
		goto c
	}
	Y = *(*int32)(unsafe.Add(a, uint32(z)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y)))
	g = Z
b:
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l2+16))))
	if aa&32 == 0 {
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if C&3 != 0 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(C)+28))
	if p == 0 {
		goto a
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(p)+68)))
	if ab != 1 {
		goto a
	}
	ac = 2
	*(*uint8)(unsafe.Add(a, uint32(p)+68)) = uint8(ac)
a:
	D = 8469461
	m.StepsLeft = b - 1
	Fn4321(m, c, l2, D, 0)
	a = m.M
	b = m.StepsLeft
	E = 11
	m.StepsLeft = b - 1
	Fn4325(m, D, c, k, l2, E, x, d+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	F = Fn4326(m, c, y, x, d+E)
	a = m.M
	b = m.StepsLeft
	if F != 0 {
		goto d
	}
e:
	m.G0 = d + 16
	ad = *(*int32)(unsafe.Add(a, uint32(e)))
	*(*int32)(unsafe.Add(a, uint32(r))) = ad
	ae = *(*int32)(unsafe.Add(a, uint32(c)+112))
	*(*int32)(unsafe.Add(a, uint32(ae)+60)) = K
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = H
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = H
	if F != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l3)+288)) = 1
	m.StepsLeft = b
	return -506806140916
c:
	l = *(*int32)(unsafe.Add(a, uint32(k)+60))
	A = l & 3
	if 2 <= uint32(A) {
		goto g
	}
	o = l & -4
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	if T&1 != 0 {
		goto h
	}
	f = o
i:
	V = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	if V&1 != 0 {
		goto j
	}
	B = f
k:
	X = *(*int32)(unsafe.Add(a, uint32(B+32)))
	g = X
	goto b
l:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if A == 3 {
		goto l
	}
	n = l & -4
	Q = 0
	R = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	if R&1 == Q {
		g = n
		goto b
	}
	S = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)))))
	g = S & -8
	goto b
h:
	U = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(o)))))
	f = U & -8
	goto i
j:
	W = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	B = W & -8
	goto k
d:
	af = int64(*(*uint8)(unsafe.Add(a, uint32(d)+11)))
	*(*int64)(unsafe.Add(a, uint32(L+72))) = af | -515396075520
	goto e
f:
	G = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ag = *(*int64)(unsafe.Add(a, uint32(G)+72))
	*(*int64)(unsafe.Add(a, uint32(G)+72)) = -523986010112
	m.StepsLeft = b
	return ag
}
func Fn5342(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, e, P, Q, y, R, n, o, S, T, U, z, V, W, g, i int32
	var X, Y, f, Z, aa, ab, ac, p, A, ad, ae, af, ag, ah, j, ai int32
	var aj, q, ak, d, B, r, al, am, an, ao, ap, aq, k, ar, C, s int32
	var as, at, au, D, av, c, E, t, aw, ax, ay, az, aA, aB, l, aC int32
	var F, G, aD, aE, aF, aG, H, aH, aI, I, J, aJ, h, aK, aL, aM int32
	var aN int32
	var K, aO, aP, u, aQ, v, aR, aS, L, w, aT, x, aU, aV, N int64
	O = m.G0
	e = O - 32
	m.G0 = e
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = l0 + 12
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + 20
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = P
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = Q
	y = e + 8
	R = *(*int32)(unsafe.Add(a, uint32(l1)))
	n = R
e:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = *(*int64)(unsafe.Add(a, uint32(n - -64)))
	if K&-4294967296 == -532575944704 {
		goto c
	}
	o = base.I32_wrap_i64(K)
	S = *(*int32)(unsafe.Add(a, uint32(o)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	if U != 25454256 {
		goto f
	}
	g = o
g:
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = g
	i = 0
	if g == i {
		h = i
		goto a
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(g+16))))
	switch X - 1 {
	case 0:
		goto h
	case 1:
		goto i
	default:
	}
	av = m.G0
	c = av - 32
	m.G0 = c
	E = *(*int32)(unsafe.Add(a, uint32(l1)))
	w = *(*int64)(unsafe.Add(a, uint32(E - -64)))
	if w&-4294967296 != -532575944704 {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(c))) = -532575944704
	m.StepsLeft = b - 1
	Fn1121(m, E, 6, c)
	a = m.M
	b = m.StepsLeft
	x = w
l:
	l = base.I32_wrap_i64(x)
	if l == 0 {
		goto m
	}
	aU = *(*int64)(unsafe.Add(a, uint32(l+32)))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = aC
	*(*uint32)(unsafe.Add(a, uint32(c)+28)) = uint32(aU)
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	aV = int64(*(*uint32)(unsafe.Add(a, uint32(F+76))))
	if aV<<32 != -498216206336 {
		goto n
	}
o:
	m.StepsLeft = b - 1
	G = Fn6690(m, l0, 8637704, 1)
	a = m.M
	b = m.StepsLeft
	if G == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aD
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(G) | -498216206336
	m.StepsLeft = b - 1
	aE = Fn1951(m, l0, c+28, c+8)
	a = m.M
	b = m.StepsLeft
	aF = *(*int32)(unsafe.Add(a, uint32(c)))
	aG = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	H = aE
q:
	aH = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	I = H
r:
	m.G0 = c + 32
	if I == 0 {
		h = i
		goto a
	}
s:
	J = *(*int32)(unsafe.Add(a, uint32(l1)))
	aJ = *(*int32)(unsafe.Add(a, uint32(J+56)))
	if aJ != 5 {
		n = J
		goto e
	}
t:
	h = 1
a:
	aK = *(*int32)(unsafe.Add(a, uint32(e)))
	aL = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aK))) = aL
	aM = *(*int32)(unsafe.Add(a, uint32(e)+20))
	aN = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(aM))) = aN
	m.G0 = e + 32
	m.StepsLeft = b
	return h
u:
	*(*int64)(unsafe.Add(a, uint32(n+56))) = -541165879290
	goto t
c:
	goto u
f:
	z = *(*int32)(unsafe.Add(a, uint32(o)+12))
	V = *(*int32)(unsafe.Add(a, uint32(z-12)))
	if V == 0 {
		goto c
	}
	W = *(*int32)(unsafe.Add(a, uint32(z)))
	g = W
	goto g
i:
	aP = *(*int64)(unsafe.Add(a, uint32(g+24)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aP
	ak = m.G0
	d = ak - 32
	m.G0 = d
	B = *(*int32)(unsafe.Add(a, uint32(l1)))
	u = *(*int64)(unsafe.Add(a, uint32(B - -64)))
	if u&-4294967296 != -532575944704 {
		goto v
	}
w:
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -532575944704
	m.StepsLeft = b - 1
	Fn1121(m, B, 6, d+8)
	a = m.M
	b = m.StepsLeft
	v = u
x:
	k = base.I32_wrap_i64(v)
	if k == 0 {
		goto y
	}
	aR = *(*int64)(unsafe.Add(a, uint32(k+32)))
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ar
	*(*uint32)(unsafe.Add(a, uint32(d)+16)) = uint32(aR)
	C = *(*int32)(unsafe.Add(a, uint32(l1)))
	aS = int64(*(*uint32)(unsafe.Add(a, uint32(C+76))))
	if aS<<32 != -498216206336 {
		goto z
	}
A:
	m.StepsLeft = b - 1
	as = Fn1950(m, l0, d+16, y, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	at = *(*int32)(unsafe.Add(a, uint32(d)+8))
	au = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	D = as
B:
	m.G0 = d + 32
	if D != 0 {
		goto s
	}
	h = i
	goto a
h:
	aO = *(*int64)(unsafe.Add(a, uint32(g+24)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = aO
	Y = m.G0
	f = Y - 16
	m.G0 = f
	Z = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(Z+56))) = -541165879291
	m.StepsLeft = b - 1
	aa = Fn1982(m, l0, l1, y, 6, 7)
	a = m.M
	b = m.StepsLeft
	if aa != 0 {
		goto C
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if ab < 2 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 52
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = ac
	p = 0
	A = f + 8
	m.StepsLeft = b - 1
	ad = Fn5187(m, l0, A)
	a = m.M
	b = m.StepsLeft
	if ad == p {
		j = p
		goto b
	}
	m.StepsLeft = b - 1
	ae = Fn5341(m, l0, l1, A)
	a = m.M
	b = m.StepsLeft
	if ae == 0 {
		j = p
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	ag = *(*int32)(unsafe.Add(a, uint32(af+56)))
	if ag == 5 {
		j = 1
		goto b
	}
	m.StepsLeft = b - 1
	ah = Fn5342(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	j = ah
b:
	ai = *(*int32)(unsafe.Add(a, uint32(f)))
	aj = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	q = j
d:
	m.G0 = f + 16
	h = q
	goto a
C:
	q = 1
	goto d
D:
	q = 0
	goto d
E:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l0 + 12
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 8
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ao
	m.StepsLeft = b - 1
	aQ = Fn5406(m, r, l0)
	a = m.M
	b = m.StepsLeft
	ap = *(*int32)(unsafe.Add(a, uint32(d)+8))
	aq = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(ap))) = aq
	v = aQ
	goto x
v:
	r = base.I32_wrap_i64(u)
	al = *(*int32)(unsafe.Add(a, uint32(r)))
	am = *(*int32)(unsafe.Add(a, uint32(al)))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an != 25454256 {
		goto E
	}
	goto w
y:
	D = 0
	goto B
z:
	L = -532575944704
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = L
	s = d + 24
	m.StepsLeft = b - 1
	Fn1121(m, k, 1, s)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = L
	m.StepsLeft = b - 1
	Fn1121(m, k, 2, s)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = v&4294967295 | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, C, 7, s)
	a = m.M
	b = m.StepsLeft
	goto A
F:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = t
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 12
	az = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = az
	m.StepsLeft = b - 1
	aT = Fn5406(m, t, l0)
	a = m.M
	b = m.StepsLeft
	aA = *(*int32)(unsafe.Add(a, uint32(c)))
	aB = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	x = aT
	goto l
j:
	t = base.I32_wrap_i64(w)
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	ay = *(*int32)(unsafe.Add(a, uint32(ax)))
	if ay != 25454256 {
		goto F
	}
	goto k
m:
	I = 0
	goto r
n:
	N = -532575944704
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	m.StepsLeft = b - 1
	Fn1121(m, l, 1, c)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c))) = N
	m.StepsLeft = b - 1
	Fn1121(m, l, 2, c)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c))) = x&4294967295 | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, F, 7, c)
	a = m.M
	b = m.StepsLeft
	goto o
p:
	H = 0
	goto q
}
func Fn5345(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var O, e, P, Q, R, S, i, A, T, f, U, V, g, W, o, B int32
	var X, p, Y, q, C, Z, r, D, E, aa, ab, s, ac, ad, ae, c int32
	var F, t, af, ag, ah, ai, aj, ak, k, al, G, u, am, an, ao, H int32
	var ap, aq, ar, d, as, at, I, au, v, w, av, aw, ax, J, ay, az int32
	var h, l, aA, aB, aC, aD, K, aE, j, aF, aG, aH, aI, n, aJ, aK int32
	var x int32
	var y, aL, z, aM, aN, L, N, aO, aP int64
	O = m.G0
	e = O - 16
	m.G0 = e
	P = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(P+56))) = -541165879291
	m.StepsLeft = b - 1
	Q = Fn1982(m, l0, l1, l2, 6, 7)
	a = m.M
	b = m.StepsLeft
	if Q != 0 {
		goto f
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if R < 2 {
		goto g
	}
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	S = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = S
	i = 0
	A = e + 8
	T = m.G0
	f = T - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = l0 + 12
	U = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = f + 4
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = U
	m.StepsLeft = b - 1
	V = Fn6741(m, l0, A)
	a = m.M
	b = m.StepsLeft
	if V == i {
		s = i
		goto c
	}
	g = l0 + 1128
	W = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if g == W {
		goto h
	}
i:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = X
	p = l0 + 1104
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if p == Y {
		goto j
	}
k:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if g == Z {
		goto l
	}
m:
	E = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = E
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if aa == E {
		s = 1
		goto c
	}
	m.StepsLeft = b - 1
	ab = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	s = ab
c:
	ac = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ad = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	m.G0 = f + 16
	if s == 0 {
		n = i
		goto b
	}
	ae = m.G0
	c = ae - 32
	m.G0 = c
	F = *(*int32)(unsafe.Add(a, uint32(l1)))
	y = *(*int64)(unsafe.Add(a, uint32(F - -64)))
	if y&-4294967296 != -532575944704 {
		goto n
	}
o:
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -532575944704
	m.StepsLeft = b - 1
	Fn1121(m, F, 6, c+8)
	a = m.M
	b = m.StepsLeft
	z = y
p:
	k = base.I32_wrap_i64(z)
	if k == 0 {
		goto q
	}
	aM = *(*int64)(unsafe.Add(a, uint32(k+32)))
	al = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = al
	*(*uint32)(unsafe.Add(a, uint32(c)+16)) = uint32(aM)
	G = *(*int32)(unsafe.Add(a, uint32(l1)))
	aN = int64(*(*uint32)(unsafe.Add(a, uint32(G+76))))
	if aN<<32 != -498216206336 {
		goto r
	}
s:
	m.StepsLeft = b - 1
	am = Fn1950(m, l0, c+16, A, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	an = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ao = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(an))) = ao
	H = am
t:
	m.G0 = c + 32
	if H == 0 {
		n = i
		goto b
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap+56)))
	if aq == 5 {
		n = 1
		goto b
	}
	ar = m.G0
	d = ar - 32
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = l0 + 12
	as = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = as
	at = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d
	*(*int32)(unsafe.Add(a, uint32(d))) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = at
	I = d + 8
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = au
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int64)(unsafe.Add(a, uint32(v - -64)))
	if N&-4294967296 == -532575944704 {
		goto d
	}
	w = base.I32_wrap_i64(N)
	av = *(*int32)(unsafe.Add(a, uint32(w)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	ax = *(*int32)(unsafe.Add(a, uint32(aw)))
	if ax != 25454256 {
		goto v
	}
	h = w
w:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = h
	l = 0
	if h == l {
		j = l
		goto a
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(h+16))))
	switch aA - 1 {
	case 0:
		goto x
	case 1:
		goto y
	default:
	}
	m.StepsLeft = b - 1
	aD = Fn5343(m, l0, l1, 8637704, 1)
	a = m.M
	b = m.StepsLeft
	if aD == 0 {
		j = l
		goto a
	}
z:
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	aE = *(*int32)(unsafe.Add(a, uint32(K+56)))
	if aE != 5 {
		v = K
		goto u
	}
A:
	j = 1
a:
	aF = *(*int32)(unsafe.Add(a, uint32(d)))
	aG = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(aF))) = aG
	aH = *(*int32)(unsafe.Add(a, uint32(d)+20))
	aI = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(aH))) = aI
	m.G0 = d + 32
	n = j
b:
	aJ = *(*int32)(unsafe.Add(a, uint32(e)))
	aK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = aK
	x = n
e:
	m.G0 = e + 16
	m.StepsLeft = b
	return x
f:
	x = 1
	goto e
g:
	x = 0
	goto e
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = o + 3816
	B = *(*int32)(unsafe.Add(a, uint32(o)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = B
	*(*int32)(unsafe.Add(a, uint32(B))) = g
	*(*int32)(unsafe.Add(a, uint32(o)+3820)) = g
	goto i
j:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = q + 3936
	C = *(*int32)(unsafe.Add(a, uint32(q)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = C
	*(*int32)(unsafe.Add(a, uint32(C))) = p
	*(*int32)(unsafe.Add(a, uint32(q)+3940)) = p
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = r + 3816
	D = *(*int32)(unsafe.Add(a, uint32(r)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = D
	*(*int32)(unsafe.Add(a, uint32(D))) = g
	*(*int32)(unsafe.Add(a, uint32(r)+3820)) = g
	goto m
B:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 12
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ai
	m.StepsLeft = b - 1
	aL = Fn5406(m, t, l0)
	a = m.M
	b = m.StepsLeft
	aj = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(aj))) = ak
	z = aL
	goto p
n:
	t = base.I32_wrap_i64(y)
	af = *(*int32)(unsafe.Add(a, uint32(t)))
	ag = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)))
	if ah != 25454256 {
		goto B
	}
	goto o
q:
	H = 0
	goto t
r:
	L = -532575944704
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	u = c + 24
	m.StepsLeft = b - 1
	Fn1121(m, k, 1, u)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = L
	m.StepsLeft = b - 1
	Fn1121(m, k, 2, u)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = z&4294967295 | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, G, 7, u)
	a = m.M
	b = m.StepsLeft
	goto s
C:
	*(*int64)(unsafe.Add(a, uint32(v+56))) = -541165879290
	goto A
d:
	goto C
v:
	J = *(*int32)(unsafe.Add(a, uint32(w)+12))
	ay = *(*int32)(unsafe.Add(a, uint32(J-12)))
	if ay == 0 {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(J)))
	h = az
	goto w
y:
	aP = *(*int64)(unsafe.Add(a, uint32(h+24)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aP
	m.StepsLeft = b - 1
	aC = Fn5341(m, l0, l1, I)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto z
	}
	j = l
	goto a
x:
	aO = *(*int64)(unsafe.Add(a, uint32(h+24)))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = aO
	m.StepsLeft = b - 1
	aB = Fn5345(m, l0, l1, I)
	a = m.M
	b = m.StepsLeft
	j = aB
	goto a
}
func Fn5556(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ar, c, S, C, as, r, D, s, at, au, E, F, i, T, G, H int32
	var j, e, t, I, U, V, J, W, K, k, X, L, N, l, f, u int32
	var O, Y, Z, aa, v, ab, w, av, g, aw, n, x, ac, d, h, o int32
	var ad, P, ae, af, ag, ah, Q, ai, aj, y, p, ak, z, al, am, A int32
	var ax, an, ay, az, B, ao, ap, aA, aq, R, q int32
	ar = m.G0
	c = ar - 32
	m.G0 = c
	S = *(*int32)(unsafe.Add(b, uint32(l1)))
	if S&16 == 0 {
		goto j
	}
	r = l1
	D = S
k:
	s = *(*int32)(unsafe.Add(b, uint32(r)+4))
	at = *(*int32)(unsafe.Add(b, uint32(r)+8))
	au = 0
	*(*uint8)(unsafe.Add(b, uint32(l2))) = uint8(au)
	if D&64 != 0 {
		goto l
	}
	E = at
m:
	if D&1024 != 0 {
		goto n
	}
	if s == 0 {
		goto o
	}
	K = E
	k = 0
	X = s
p:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = 1
	N = int32(*(*uint16)(unsafe.Add(b, uint32(K))))
	switch N&255 - 100 {
	case 0:
		goto q
	default:
		v = N
	case 3:
		f = 2
		u = L
		goto c
	case 5:
		goto r
	case 9:
		goto s
	case 15:
		goto t
	case 17:
		goto u
	case 18:
		goto v
	case 21:
		goto w
	}
f:
	*(*uint16)(unsafe.Add(b, uint32(c)+30)) = uint16(v)
	*(*int32)(unsafe.Add(b, uint32(c)+24)) = c + 32
	*(*int32)(unsafe.Add(b, uint32(c)+20)) = c + 30
	ab = 16
	w = c + 20
	av = m.G0
	g = av - ab
	m.G0 = g
	aw = *(*int32)(unsafe.Add(b, uint32(w)+4))
	n = *(*int32)(unsafe.Add(b, uint32(w)))
	x = aw - n
	if 2 <= uint32(x) {
		goto x
	}
	z = 0
y:
	al = z + 1
	m.StepsLeft = a - 1
	am = Fn1061(m, al)
	b = m.M
	a = m.StepsLeft
	if am == 0 {
		goto z
	}
	B = am
	ao = x
A:
	*(*int32)(unsafe.Add(b, uint32(g)+12)) = int32(uint32(ao) >> 1)
	*(*int32)(unsafe.Add(b, uint32(g)+8)) = z
	if n != 0 {
		goto B
	}
	ap = 2
C:
	m.StepsLeft = a - 1
	Fn324(m, ap, g+12, B, g+8)
	b = m.M
	a = m.StepsLeft
	aA = 0
	*(*uint8)(unsafe.Add(b, uint32(B+z))) = uint8(aA)
	aq = B
D:
	*(*int32)(unsafe.Add(b, uint32(c+ab))) = aq
	m.G0 = g + 16
	R = *(*int32)(unsafe.Add(b, uint32(c)+16))
	if R == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(b, uint32(c))) = R
	m.StepsLeft = a - 1
	Fn11038(m, l0, 22, c, 3)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a - 1
	Fn1062(m, R)
	b = m.M
	a = m.StepsLeft
h:
	q = 0
d:
	m.G0 = c + 32
	m.StepsLeft = a
	return q
j:
	m.StepsLeft = a - 1
	C = Fn5955(m, l1, l0)
	b = m.M
	a = m.StepsLeft
	if C == 0 {
		goto h
	}
	as = *(*int32)(unsafe.Add(b, uint32(C)))
	r = C
	D = as
	goto k
l:
	E = r + 8
	goto m
n:
	if s == 0 {
		goto E
	}
	F = E
	i = 0
	T = s
F:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	G = 1
	H = int32(*(*uint8)(unsafe.Add(b, uint32(F))))
	switch H - 100 {
	case 0:
		goto G
	default:
		v = H
		goto f
	case 3:
		e = 2
		t = G
		goto e
	case 5:
		goto H
	case 9:
		goto I
	case 15:
		goto J
	case 17:
		goto K
	case 18:
		goto L
	case 21:
		goto M
	}
E:
	q = 1
	goto d
N:
	q = J
	goto d
e:
	I = 0
	if e&16 != 0 {
		goto O
	}
	U = I
P:
	if e&i|base.B2i32(t == I)&int32(uint32(i)>>4)|U != 0 {
		v = H
		goto f
	}
	V = e | i
	*(*uint8)(unsafe.Add(b, uint32(l2))) = uint8(V)
	J = 1
	W = T - J
	if W != 0 {
		F = F + J
		i = V
		T = W
		goto F
	}
	goto N
a:
	e = j
	t = G
	goto e
G:
	j = 64
	goto a
M:
	j = 8
	goto a
L:
	e = 128
	t = 0
	goto e
K:
	j = 16
	goto a
J:
	j = 32
	goto a
I:
	j = 4
	goto a
H:
	e = 1
	t = G
	goto e
O:
	U = base.B2i32(base.I32_extend8_s(i) < I)
	goto P
o:
	q = 1
	goto d
Q:
	q = 1
	goto d
c:
	O = 0
	if f&16 != 0 {
		goto R
	}
	Y = O
S:
	if f&k|base.B2i32(u == O)&int32(uint32(k)>>4)|Y != 0 {
		v = N
		goto f
	}
	Z = f | k
	*(*uint8)(unsafe.Add(b, uint32(l2))) = uint8(Z)
	aa = X - 1
	if aa != 0 {
		K = K + 2
		k = Z
		X = aa
		goto p
	}
	goto Q
b:
	f = l
	u = L
	goto c
q:
	l = 64
	goto b
w:
	l = 8
	goto b
v:
	f = 128
	u = 0
	goto c
u:
	l = 16
	goto b
t:
	l = 32
	goto b
s:
	l = 4
	goto b
r:
	f = 1
	u = L
	goto c
R:
	Y = base.B2i32(base.I32_extend8_s(k) < O)
	goto S
x:
	ac = n + x&-2
	d = n
	h = int32(uint32(x) >> 1)
T:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	o = int32(*(*uint16)(unsafe.Add(b, uint32(d))))
	if uint32(o) < 128 {
		y = d
		p = h
		goto g
	}
	if o&63488 != 55296 {
		goto U
	}
	ad = 56320
	if o&ad != ad {
		goto V
	}
W:
	y = d
	p = h + 2
g:
	ak = y + 2
	if uint32(ak) < uint32(ac) {
		d = ak
		h = p
		goto T
	}
	z = p
	goto y
X:
	y = d
	p = h + 2
	goto g
i:
	Q = int32(uint32(ag) >> 11)
	ai = af
Y:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aj = ai + 1
	if Q != 0 {
		Q = int32(uint32(Q) >> 5)
		ai = aj
		goto Y
	}
	y = ah
	p = aj
	goto g
U:
	af = h
	ag = o
	ah = d
	goto i
Z:
	ae = int32(*(*uint16)(unsafe.Add(b, uint32(P))))
	if ae&64512 != 56320 {
		goto X
	}
	af = h - 1
	ag = o<<10 + ae - 56613888
	ah = P
	goto i
V:
	P = d + 2
	if P != ac {
		goto Z
	}
	goto W
z:
	A = 0
	ax = *(*int32)(unsafe.Add(b, uint32(l0)+112))
	m.StepsLeft = a - 1
	an = Fn5610(m, ax, A, al, A, l0)
	b = m.M
	a = m.StepsLeft
	if an == A {
		aq = A
		goto D
	}
	ay = *(*int32)(unsafe.Add(b, uint32(w)+4))
	az = *(*int32)(unsafe.Add(b, uint32(w)))
	B = an
	ao = ay - az
	goto A
B:
	ap = n
	goto C
}
func Fn5596(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ap uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var h, c, aq, e, ar, I, r, s, J, K, as, i, L, at, N, au int32
	var O, av, t, aw, ax, ay, az, aA, aB, aC, l, u, aD, f, v, aE int32
	var w, P, j, aF, aG, aH, Q, x, R, k, aI, aJ, aK, aL, aM, S int32
	var aN, T, n, g, U, aO, V, W, d, aP, aQ, y, o, X, aR, Y int32
	var Z, p, aS, aa, ab, ac, ad, z, A, B, ae, C, aT, D, q, aU int32
	var E, F, aV, aW, af, ag, aX, aY, ah, aZ, a0, ai, a1, a2, a3, a4 int32
	var G, a5, a6, aj, a7, a8, ak, al, a9, ba, am, bb, bc, an, bd, be int32
	var bf, bg, H, bh, bi, ao, bj int32
	var bk, bl int64
	_, _, _, _, _ = aU, a5, a7, bh, bj
	h = m.G0
	c = h + -64
	m.G0 = c
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if e != 0 {
		goto i
	}
	I = 0
j:
	r = I << 2
	s = e + r
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = s
	J = s + r
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = J
	K = l0 + 16
	if e == 0 {
		goto e
	}
	as = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(as) {
		goto e
	}
	i = e + 4
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = i + r
	if uint32(L) < uint32(J) {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = L
e:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
	bk = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = bk
	bl = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = bl
	N = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(N)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = K
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(N)
	au = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(au)
	m.StepsLeft = b - 1
	Fn5597(m, h+-56)
	a = m.M
	b = m.StepsLeft
	O = *(*int32)(unsafe.Add(a, uint32(c)+32))
	av = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if O != av {
		goto n
	}
o:
	if l2 != 0 {
		goto p
	}
	d = 0
q:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if aP != 0 {
		goto r
	}
s:
	if l2 == 0 {
		goto f
	}
	y = 0
	o = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	X = o & 128
	aR = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	Y = o & 15
	if Y == y {
		A = y
		B = y
		goto c
	}
	Z = m.G1
	p = Z + 52
	aS = *(*int32)(unsafe.Add(a, uint32(p)+20))
	aa = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if aS != aa&1073741823 {
		E = 63
		goto d
	}
	if o&3 != 1 {
		goto g
	}
	ab = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if ab == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))) = ab - 1
	F = 0
t:
	if F != 0 {
		goto u
	}
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+56)))
	if aV == 0 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn5597(m, h+-32)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = c - -64
	m.StepsLeft = b
	return aq
i:
	I = int32(1) << (uint(32-ar) % 32)
	goto j
l:
	at = *(*int32)(unsafe.Add(a, uint32(i)))
	if uint32(at) < 2 {
		i = i + 4
		goto k
	}
	goto m
n:
	t = O
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = *(*int32)(unsafe.Add(a, uint32(t)))
	ax = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ax)
	if aw == 0 {
		goto w
	}
	az = *(*int32)(unsafe.Add(a, uint32(l1)))
	aA = *(*int32)(unsafe.Add(a, uint32(az)+12))
	m.StepsLeft = b - 1
	aB = m.T0[aA].(func(*base.Module, int32, int32, int32) int32)(m, l1, t, 8487296)
	a = m.M
	b = m.StepsLeft
	aC = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(aC)
	if aB != 0 {
		goto h
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+48))
	u = h + -32
	aD = m.G0
	f = aD - 16
	m.G0 = f
	v = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if aE&1 != 0 {
		goto x
	}
	Q = 0
	*(*int32)(unsafe.Add(a, uint32(v))) = Q
	x = *(*int32)(unsafe.Add(a, uint32(u)))
	R = *(*int32)(unsafe.Add(a, uint32(x)))
	if R == Q {
		goto a
	}
	k = *(*int32)(unsafe.Add(a, uint32(R&-1048576)))
	if k == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = x
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(k)+273)))
	if aI != 1 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(k)+156))
	if x == aJ {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1413(m, k+128, f+12)
	a = m.M
	b = m.StepsLeft
a:
	aK = *(*int32)(unsafe.Add(a, uint32(l)+20))
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = aK - 1
	m.G0 = f + 16
	aL = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(aL)
h:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+32))
	S = 4
	aN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	T = *(*int32)(unsafe.Add(a, uint32(c)+40))
	n = aN + S
	g = aM + S
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = n
	if uint32(T) <= uint32(g) {
		goto A
	}
	U = 4
	aO = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(aO) < 2 {
		n = n + U
		g = g + U
		goto z
	}
A:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = g
	if g != T {
		t = g
		goto v
	}
	goto o
w:
	ay = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ay)
	goto h
x:
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	w = *(*int32)(unsafe.Add(a, uint32(u)))
	P = *(*int32)(unsafe.Add(a, uint32(w)))
	if P == 0 {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(P&-1048576)))
	if j == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = w
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if aF != 1 {
		goto b
	}
	aG = *(*int32)(unsafe.Add(a, uint32(j)+156))
	if w == aG {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1413(m, j+128, f+8)
	a = m.M
	b = m.StepsLeft
b:
	aH = *(*int32)(unsafe.Add(a, uint32(l)+24))
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = aH + 1
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(j)+156)) = 0
	goto b
y:
	*(*int32)(unsafe.Add(a, uint32(k)+156)) = 0
	goto a
u:
	a8 = m.G1
	ak = 40
	*(*int32)(unsafe.Add(a, uint32(a8+ak))) = F
	al = 8530192
	a9 = m.G1
	ba = *(*int32)(unsafe.Add(a, uint32(a9+ak)))
	m.StepsLeft = b - 1
	am = Fn927(m, ba)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, _consts[22]))
	if bb < 0 {
		goto C
	}
	m.StepsLeft = b - 1
	bc = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	an = bc
D:
	bd = *(*int32)(unsafe.Add(a, _consts[23]))
	be = *(*int32)(unsafe.Add(a, _consts[24]))
	bf = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if bf == 0 {
		goto E
	}
	m.StepsLeft = b - 1
	bg = Fn1018(m, al)
	a = m.M
	b = m.StepsLeft
	H = 25925896
	m.StepsLeft = b - 1
	bh = Fn985(m, al, bg, 1, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, H)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, H)
	a = m.M
	b = m.StepsLeft
E:
	m.StepsLeft = b - 1
	bi = Fn1018(m, am)
	a = m.M
	b = m.StepsLeft
	ao = 25925896
	m.StepsLeft = b - 1
	bj = Fn985(m, am, bi, 1, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = be
	*(*int32)(unsafe.Add(a, _consts[23])) = bd
	if base.B2i32(an == 0) == 0 {
		goto F
	}
G:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
H:
	aW = m.G1
	af = 40
	*(*int32)(unsafe.Add(a, uint32(aW+af))) = W
	ag = 8530256
	aX = m.G1
	aY = *(*int32)(unsafe.Add(a, uint32(aX+af)))
	m.StepsLeft = b - 1
	ah = Fn927(m, aY)
	a = m.M
	b = m.StepsLeft
	aZ = *(*int32)(unsafe.Add(a, _consts[22]))
	if aZ < 0 {
		goto I
	}
	m.StepsLeft = b - 1
	a0 = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	ai = a0
J:
	a1 = *(*int32)(unsafe.Add(a, _consts[23]))
	a2 = *(*int32)(unsafe.Add(a, _consts[24]))
	a3 = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if a3 == 0 {
		goto K
	}
	m.StepsLeft = b - 1
	a4 = Fn1018(m, ag)
	a = m.M
	b = m.StepsLeft
	G = 25925896
	m.StepsLeft = b - 1
	a5 = Fn985(m, ag, a4, 1, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, G)
	a = m.M
	b = m.StepsLeft
K:
	m.StepsLeft = b - 1
	a6 = Fn1018(m, ah)
	a = m.M
	b = m.StepsLeft
	aj = 25925896
	m.StepsLeft = b - 1
	a7 = Fn985(m, ah, a6, 1, aj)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aj)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = a2
	*(*int32)(unsafe.Add(a, _consts[23])) = a1
	if base.B2i32(ai == 0) == 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
p:
	V = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	W = Fn1044(m, V+5328)
	a = m.M
	b = m.StepsLeft
	if W != 0 {
		goto H
	}
	d = V
	goto q
r:
	m.StepsLeft = b - 1
	Fn5597(m, h+-32)
	a = m.M
	b = m.StepsLeft
	aQ = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(aQ)
	goto s
d:
	F = E
	goto t
c:
	ae = d + 5332
N:
	ap++
	if ap&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	C = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	aT = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(ae))), base.Ui32(C), base.Ui32(A)))
	if C != aT {
		goto N
	}
	D = 0
	if base.B2i32(Y == D)|base.B2i32(X == D) == D {
		goto O
	}
P:
	q = 0
	if base.B2i32(aR == q)&base.B2i32(q <= C) != 0 {
		E = q
		goto d
	}
	aU = base.AtomicNotify(m, ae, int32(0), int32(1))
	E = q
	goto d
g:
	if X != 0 {
		goto Q
	}
R:
	ac = aa << 1 & (o << 29) >> 31 & 2147483647
	ad = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	z = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(ad))) = z
	if z == Z+124 {
		A = ac
		B = p
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(z-4))) = ad
	A = ac
	B = p
	goto c
Q:
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = d + 5344
	goto R
O:
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = 0
	goto P
I:
	ai = 0
	goto J
L:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto M
C:
	an = 0
	goto D
F:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto G
}
func Fn5606(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ah uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, ai, e, aj, D, o, p, E, F, ak, g, G, al, H, am int32
	var I, q, r, an, ao, ap, aq, ar, as, at, au, h, av, J, aw, ax int32
	var K, s, ay, L, f, j, N, az, d, O, t, k, P, aA, Q, R int32
	var l, aB, S, T, U, V, u, v, w, W, x, aC, y, n, aD, z int32
	var A, aE, X, Y, aF, aG, Z, aH, aI, aa, aJ, aK, aL, aM, B, aN int32
	var aO, ab, aP, aQ, ac, ad, aR, aS, ae, aT, aU, af, aV, aW, aX, aY int32
	var C, aZ, a0, ag, a1 int32
	var a2, a3 int64
	_, _, _, _, _ = aD, aN, aP, aZ, a1
	i = m.G0
	c = i + -64
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if e != 0 {
		goto f
	}
	D = 0
g:
	o = D << 2
	p = e + o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	E = p + o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	F = l0 + 16
	if e == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(ak) {
		goto c
	}
	g = e + 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = g + o
	if uint32(G) < uint32(E) {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a3
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(H)
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(am)
	m.StepsLeft = b - 1
	Fn5607(m, i+-56)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if I != q {
		goto k
	}
l:
	if l2 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5607(m, i+-32)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = c - -64
	m.StepsLeft = b
	return ai
f:
	D = int32(1) << (uint(32-aj) % 32)
	goto g
i:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(al) < 2 {
		g = g + 4
		goto h
	}
	goto j
k:
	r = I
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ao)
	if an == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+36))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l1, r, 8487296)
	a = m.M
	b = m.StepsLeft
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(au)
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if at != 0 {
		s = h
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if av&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
r:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ax - K
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(K)
	s = h
d:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = 4
	f = ay + L
	j = s + L
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(f) {
		goto t
	}
	N = 4
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(az) < 2 {
		f = f + N
		j = j + N
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	if f != q {
		r = f
		goto o
	}
	goto l
p:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = aq
	goto d
q:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = aw + J
	goto r
u:
	aQ = m.G1
	ac = 40
	*(*int32)(unsafe.Add(a, uint32(aQ+ac))) = O
	ad = 8530256
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR+ac)))
	m.StepsLeft = b - 1
	ae = Fn927(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, _consts[22]))
	if aT < 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aU = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	af = aU
w:
	aV = *(*int32)(unsafe.Add(a, _consts[23]))
	aW = *(*int32)(unsafe.Add(a, _consts[24]))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if aX == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aY = Fn1018(m, ad)
	a = m.M
	b = m.StepsLeft
	C = 25925896
	m.StepsLeft = b - 1
	aZ = Fn985(m, ad, aY, 1, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, C)
	a = m.M
	b = m.StepsLeft
x:
	m.StepsLeft = b - 1
	a0 = Fn1018(m, ae)
	a = m.M
	b = m.StepsLeft
	ag = 25925896
	m.StepsLeft = b - 1
	a1 = Fn985(m, ae, a0, 1, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = aW
	*(*int32)(unsafe.Add(a, _consts[23])) = aV
	if base.B2i32(af == 0) == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	O = Fn1044(m, d+5328)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5607(m, i+-32)
	a = m.M
	b = m.StepsLeft
	t = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	P = k & 128
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	Q = k & 15
	if Q == t {
		v = t
		w = t
		goto a
	}
	R = m.G1
	l = R + 52
	aB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if aB != S&1073741823 {
		z = 63
		goto b
	}
	if k&3 != 1 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if T == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))) = T - 1
	A = 0
A:
	if A == 0 {
		goto n
	}
	aE = m.G1
	X = 40
	*(*int32)(unsafe.Add(a, uint32(aE+X))) = A
	Y = 8530192
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+X)))
	m.StepsLeft = b - 1
	Z = Fn927(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, _consts[22]))
	if aH < 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aI = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aa = aI
C:
	aJ = *(*int32)(unsafe.Add(a, _consts[23]))
	aK = *(*int32)(unsafe.Add(a, _consts[24]))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if aL == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aM = Fn1018(m, Y)
	a = m.M
	b = m.StepsLeft
	B = 25925896
	m.StepsLeft = b - 1
	aN = Fn985(m, Y, aM, 1, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, B)
	a = m.M
	b = m.StepsLeft
D:
	m.StepsLeft = b - 1
	aO = Fn1018(m, Z)
	a = m.M
	b = m.StepsLeft
	ab = 25925896
	m.StepsLeft = b - 1
	aP = Fn985(m, Z, aO, 1, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = aK
	*(*int32)(unsafe.Add(a, _consts[23])) = aJ
	if base.B2i32(aa == 0) == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = z
	goto A
a:
	W = d + 5332
G:
	ah++
	if ah&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	aC = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(W))), base.Ui32(x), base.Ui32(v)))
	if x != aC {
		goto G
	}
	y = 0
	if base.B2i32(Q == y)|base.B2i32(P == y) == y {
		goto H
	}
I:
	n = 0
	if base.B2i32(aA == n)&base.B2i32(n <= x) != 0 {
		z = n
		goto b
	}
	aD = base.AtomicNotify(m, W, int32(0), int32(1))
	z = n
	goto b
e:
	if P != 0 {
		goto J
	}
K:
	U = S << 1 & (k << 29) >> 31 & 2147483647
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(V))) = u
	if u == R+124 {
		v = U
		w = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u-4))) = V
	v = U
	w = l
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = d + 5344
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = 0
	goto I
B:
	aa = 0
	goto C
E:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto F
v:
	af = 0
	goto w
y:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto z
}
func Fn5631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var k, J, c, f, K, q, l, L, N, d, O, P, r, g, s, t int32
	var Q, R, S, e, T, u, v, n, o, w, U, x, h, V, W, y int32
	var z, A, X, i, Y, B, C, p, Z, j, aa, ab int32
	var D, E, F, G, H, I int64
	k = 0
	J = m.G0
	c = J - 16
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(k)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = l0 + 12
	f = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = f
	K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 4
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	if f == k {
		j = k
		goto b
	}
	if l3 != 0 {
		goto e
	}
	o = f
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	U = *(*int32)(unsafe.Add(a, uint32(w)+340))
	x = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if x == 0 {
		goto a
	}
	G = *(*int64)(unsafe.Add(a, uint32(o+72)))
	if G&-4294967296 != -523986010112 {
		goto g
	}
	h = 0
h:
	if h != 25928760 {
		goto i
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if y == 0 {
		goto a
	}
	z = o + 16
	A = *(*int32)(unsafe.Add(a, uint32(w)+568))
	if A == 0 {
		i = z
		goto d
	}
	X = *(*int32)(unsafe.Add(a, uint32(y)+296))
	if X == A {
		goto a
	}
	i = z
d:
	H = *(*int64)(unsafe.Add(a, uint32(i)+40))
	if base.B2i32(H&-4294967296 == -532575944704)|base.B2i32(H&4294967295 == 0) == 0 {
		goto j
	}
k:
	B = 0
	I = *(*int64)(unsafe.Add(a, uint32(i)+48))
	C = base.I32_wrap_i64(I)
	if I&-4294967296 == -498216206336 {
		goto l
	}
	p = B
m:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = p
	if p != 0 {
		o = C
		goto f
	}
	j = B
b:
	aa = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ab = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	m.G0 = c + 16
	m.StepsLeft = b
	return j
a:
	Z = *(*int32)(unsafe.Add(a, uint32(c)+12))
	j = Z
	goto b
e:
	q = f
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	L = *(*int32)(unsafe.Add(a, uint32(l)+uint32(_consts[8])))
	N = *(*int32)(unsafe.Add(a, uint32(L)+1628))
	d = q + 16
	O = *(*int32)(unsafe.Add(a, uint32(d)))
	if N == O {
		e = d
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(l)+340))
	r = *(*int32)(unsafe.Add(a, uint32(P)+8))
	if r == 0 {
		goto a
	}
	D = *(*int64)(unsafe.Add(a, uint32(d)+56))
	if D&-4294967296 != -523986010112 {
		goto o
	}
	g = 0
p:
	if g == 25928760 {
		goto q
	}
	if g == 25928768 {
		goto a
	}
	m.StepsLeft = b - 1
	R = m.T0[r].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	b = m.StepsLeft
	if R != 0 {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+12))
	e = S + 16
c:
	E = *(*int64)(unsafe.Add(a, uint32(e)+40))
	if base.B2i32(E&-4294967296 == -532575944704)|base.B2i32(E&4294967295 == 0) == 0 {
		goto r
	}
s:
	u = 0
	F = *(*int64)(unsafe.Add(a, uint32(e)+48))
	v = base.I32_wrap_i64(F)
	if F&-4294967296 == -498216206336 {
		goto t
	}
	n = u
u:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	if n != 0 {
		q = v
		goto n
	}
	j = u
	goto b
o:
	g = base.I32_wrap_i64(D) & -2
	goto p
q:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if s == 0 {
		goto a
	}
	t = *(*int32)(unsafe.Add(a, uint32(l)+568))
	if t == 0 {
		e = d
		goto c
	}
	Q = *(*int32)(unsafe.Add(a, uint32(s)+296))
	if Q == t {
		goto a
	}
	e = d
	goto c
r:
	T = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(T)
	goto s
t:
	n = v
	goto u
g:
	h = base.I32_wrap_i64(G) & -2
	goto h
i:
	if h == 25928768 {
		goto a
	}
	m.StepsLeft = b - 1
	V = m.T0[x].(func(*base.Module, int32, int32) int32)(m, l1, h)
	a = m.M
	b = m.StepsLeft
	if V != 0 {
		goto a
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	i = W + 16
	goto d
j:
	Y = 1
	*(*uint8)(unsafe.Add(a, uint32(l4))) = uint8(Y)
	goto k
l:
	p = C
	goto m
}
func Fn5683(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aD, b1, aE, d, ae, D, aF, u, b2, c, af, aG, b3, b4, b5, b6 int32
	var aH, aI, b7, aJ, E, b8, b9, ca, cb, aK, aL, aM, cc, cd, ce, aN int32
	var cf, f, cg, aO, aP, aQ, v, aR, w, F, ch, ag, ci, cj, ck, cl int32
	var cm, cn, co, cp, cq, cr, e, aS, i, aT, cs, ct, aU, ah, ai, aj int32
	var aV, cu, cv, cw, cx, cy, aW, aX, ak, cz, al, j, aY, aZ, cA, am int32
	var cB, a0, G, cC, k, a1, H, an, ao, a2, cD, a3, a4, I, a5, a6 int32
	var J, cE, a7, cF, cG, K, a8, a9, cH, ba, cI, cJ, ap, cK, bb, L int32
	var cL, l, cM, x, N, bc, g, n, y, bd, aq, be, bf, bg, bh, ar int32
	var bi, bj, O, z, bk, P, bl, bm, Q, cN, bn, cO, cP, R, bo, bp int32
	var cQ, bq, cR, as, S, br, bs, at, cS, o, au, bt, bu, cT, av, cU int32
	var bv, T, cV, p, bw, U, aw, ax, bx, cW, by, bz, V, bA, bB, W int32
	var cX, bC, cY, cZ, X, bD, bE, c0, bF, c1, ay, c2, bG, Y, c3, q int32
	var c4, A, Z, bH, h, r, B, bI, az, bJ, bK, bL, bM, aA, bN, bO int32
	var aa, C, bP, ab, bQ, bR, ac, c5, bS, c6, c7, ad, bT, bU, c8, bV int32
	var bW, c9, s, bX, da, t int32
	var aB, bY, bZ, aC, db, b0 int64
	aD = 0
	b1 = m.G0
	aE = 16
	d = b1 - aE
	m.G0 = d
	ae = l1 + aE
	aB = *(*int64)(unsafe.Add(a, uint32(ae)))
	if base.B2i32(aB&1024 == 0) == aD {
		goto m
	}
	as = 8431490
	if aB&6144 != 0 {
		t = as
		goto b
	}
	b0 = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if b0&-4294967296 == -523986010112 {
		t = as
		goto b
	}
	S = base.I32_wrap_i64(b0)
	if S == 0 {
		t = as
		goto b
	}
	br = *(*int32)(unsafe.Add(a, uint32(S)))
	if br&16 == 0 {
		goto n
	}
	o = S
	au = br
o:
	bt = o + 8
	bu = au & 64
	if au&1024 != 0 {
		goto p
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bu != 0 {
		goto q
	}
	ay = c1
r:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ay
	c2 = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ay + c2<<1
	bG = d + 4
	Y = d + 8
	c3 = m.G0
	q = c3 - 16
	m.G0 = q
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	A = *(*int32)(unsafe.Add(a, uint32(Y)))
	Z = c4 - A
	if 2 <= uint32(Z) {
		goto s
	}
	ab = 0
t:
	bQ = ab + 1
	m.StepsLeft = b - 1
	bR = Fn1061(m, bQ)
	a = m.M
	b = m.StepsLeft
	if bR == 0 {
		goto u
	}
	ad = bR
	bT = Z
v:
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = int32(uint32(bT) >> 1)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = ab
	if A != 0 {
		goto w
	}
	bU = 2
x:
	m.StepsLeft = b - 1
	Fn324(m, bU, q+12, ad, q+8)
	a = m.M
	b = m.StepsLeft
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(ad+ab))) = uint8(c8)
	bV = ad
y:
	*(*int32)(unsafe.Add(a, uint32(bG))) = bV
	m.G0 = q + 16
	bW = bG
z:
	c9 = *(*int32)(unsafe.Add(a, uint32(bW)))
	s = c9
e:
	bX = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = s
	if bX == 0 {
		t = s
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, bX)
	a = m.M
	b = m.StepsLeft
	da = *(*int32)(unsafe.Add(a, uint32(l2)))
	t = da
b:
	m.G0 = d + 16
	m.StepsLeft = b
	return t
m:
	bY = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if bY&-4294967296 != -523986010112 {
		goto A
	}
	D = 0
B:
	if aB&7 == 4 {
		goto C
	}
	aF = 2
D:
	u = 0
	b2 = m.G0
	c = b2 - 128
	m.G0 = c
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(u)
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 1
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25954156
	af = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = af
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l0 | aG
	if aF == aG {
		goto E
	}
	m.StepsLeft = b - 1
	b4 = Fn1158(m, c+12, 8628268)
	a = m.M
	b = m.StepsLeft
	if b4 == 0 {
		f = u
		goto c
	}
F:
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if b5&16 == 0 {
		goto G
	}
	aI = D
H:
	m.StepsLeft = b - 1
	b7 = Fn1104(m, c+12, aI)
	a = m.M
	b = m.StepsLeft
	if b7 == 0 {
		f = u
		goto c
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	E = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	if aJ == E {
		goto I
	}
	aK = aJ - E
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cc = *(*int32)(unsafe.Add(a, uint32(c)+116))
	if cc == 1 {
		goto J
	}
	m.StepsLeft = b - 1
	ce = Fn6721(m, aM, aL+E<<1, aK)
	a = m.M
	b = m.StepsLeft
	aN = ce
K:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(c)+124)))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cf
	f = aN
c:
	cg = *(*int32)(unsafe.Add(a, uint32(c)+116))
	switch cg - 1 {
	case 0:
		goto L
	case 1:
		goto M
	default:
	}
f:
	m.G0 = c + 128
	if f == 0 {
		t = aD
		goto b
	}
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = base.I64_extend_i32_u(f) | -489626271744
	v = 3
	aR = l1 + 40
	bZ = *(*int64)(unsafe.Add(a, uint32(aR)))
	if uint64(bZ) < 18446743571198377984 {
		goto d
	}
	w = base.I32_wrap_i64(bZ)
	F = w & -1048576
	ch = *(*int32)(unsafe.Add(a, uint32(F)))
	if ch != 0 {
		goto d
	}
	ag = *(*int32)(unsafe.Add(a, uint32(F)+32))
	ci = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ag)+8))))
	if ci == 0 {
		goto d
	}
	cj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(F+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(cj)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto d
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+16)))
	if ck == 1 {
		goto N
	}
O:
	cp = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	cr = *(*int32)(unsafe.Add(a, uint32(cq<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, cp, w, cr)
	a = m.M
	b = m.StepsLeft
d:
	aC = *(*int64)(unsafe.Add(a, uint32(d+8)))
	*(*int64)(unsafe.Add(a, uint32(aR))) = aC
	if uint64(aC) < 18446743571198377984 {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aC)&-1048576)))
	if e == 0 {
		goto a
	}
	aS = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if aS != l1 {
		goto g
	}
	i = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(v) < uint32(i) {
		goto P
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aU = ct + i
	if uint32(aU) < uint32(v) {
		goto g
	}
	ah = 4
	ai = aU
Q:
	if uint32(v) < uint32(i) {
		goto R
	}
	aj = i
S:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = aj
	if uint32(ah) < uint32(ai) {
		goto T
	}
	aV = ah
U:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = aV - aj
V:
	db = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(ae))) = db&4294966271 | -541165879296
	aW = *(*int32)(unsafe.Add(a, uint32(f)))
	if aW&16 == 0 {
		goto W
	}
	al = aW
	j = f
X:
	aY = j + 8
	aZ = al & 64
	if al&1024 != 0 {
		goto Y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aZ != 0 {
		goto Z
	}
	ap = cJ
aa:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = ap
	cK = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ap + cK<<1
	bb = d + 4
	L = d + 8
	cL = m.G0
	l = cL - 16
	m.G0 = l
	cM = *(*int32)(unsafe.Add(a, uint32(L)+4))
	x = *(*int32)(unsafe.Add(a, uint32(L)))
	N = cM - x
	if 2 <= uint32(N) {
		goto ab
	}
	P = 0
ac:
	bl = P + 1
	m.StepsLeft = b - 1
	bm = Fn1061(m, bl)
	a = m.M
	b = m.StepsLeft
	if bm == 0 {
		goto ad
	}
	R = bm
	bo = N
ae:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = int32(uint32(bo) >> 1)
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = P
	if x != 0 {
		goto af
	}
	bp = 2
ag:
	m.StepsLeft = b - 1
	Fn324(m, bp, l+12, R, l+8)
	a = m.M
	b = m.StepsLeft
	cQ = 0
	*(*uint8)(unsafe.Add(a, uint32(R+P))) = uint8(cQ)
	bq = R
ah:
	*(*int32)(unsafe.Add(a, uint32(bb))) = bq
	m.G0 = l + 16
	cR = *(*int32)(unsafe.Add(a, uint32(bb)))
	s = cR
	goto e
A:
	D = base.I32_wrap_i64(bY)
	goto B
C:
	aF = 1
	goto D
E:
	m.StepsLeft = b - 1
	b3 = Fn1158(m, c+12, 8628273)
	a = m.M
	b = m.StepsLeft
	if b3 != 0 {
		goto F
	}
	f = u
	goto c
G:
	b6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	m.StepsLeft = b - 1
	aH = Fn5955(m, D, b6)
	a = m.M
	b = m.StepsLeft
	if aH == 0 {
		f = u
		goto c
	}
	aI = aH
	goto H
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	b9 = *(*int32)(unsafe.Add(a, uint32(b8)+112))
	ca = *(*int32)(unsafe.Add(a, uint32(b9)+uint32(_consts[8])))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+448))
	f = cb
	goto c
J:
	m.StepsLeft = b - 1
	cd = Fn6720(m, aM, E+aL, aK)
	a = m.M
	b = m.StepsLeft
	aN = cd
	goto K
j:
	m.StepsLeft = b - 1
	Fn1062(m, aQ)
	a = m.M
	b = m.StepsLeft
	goto f
M:
	aP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aP == af {
		goto f
	}
	aQ = aP
	goto j
L:
	aO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if aO != af {
		aQ = aO
		goto j
	}
	goto f
N:
	cl = *(*int32)(unsafe.Add(a, uint32(F)+4))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)+68))
	cn = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(cn+172)))
	if cm != co {
		goto d
	}
	goto O
ai:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto V
g:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if cu != 1 {
		goto a
	}
	cv = *(*int32)(unsafe.Add(a, uint32(l1&-1048576)))
	if cv != 0 {
		goto a
	}
	if aS != 0 {
		goto aj
	}
ak:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = l1
	cx = *(*int32)(unsafe.Add(a, uint32(e)+172))
	cy = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(cx) < uint32(cy) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 21)
	a = m.M
	b = m.StepsLeft
	goto a
P:
	aT = 4
	if uint32(aT) < uint32(i) {
		goto g
	}
	cs = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ah = aT
	ai = cs + i
	goto Q
R:
	aj = v
	goto S
T:
	aV = ai
	goto U
aj:
	m.StepsLeft = b - 1
	cw = Fn1126(m, e+160, e+188)
	a = m.M
	b = m.StepsLeft
	if cw == 0 {
		goto ai
	}
	goto ak
W:
	aX = 0
	m.StepsLeft = b - 1
	ak = Fn5955(m, f, l0)
	a = m.M
	b = m.StepsLeft
	if ak == aX {
		s = aX
		goto e
	}
	cz = *(*int32)(unsafe.Add(a, uint32(ak)))
	al = cz
	j = ak
	goto X
Y:
	cA = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if aZ != 0 {
		goto al
	}
	am = cA
am:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = am
	cB = *(*int32)(unsafe.Add(a, uint32(j)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = am + cB
	a0 = d + 4
	G = d + 8
	cC = m.G0
	k = cC - 16
	m.G0 = k
	a1 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	H = *(*int32)(unsafe.Add(a, uint32(G)))
	an = a1 - H
	if an != 0 {
		goto an
	}
	I = 0
ao:
	a5 = I + 1
	m.StepsLeft = b - 1
	a6 = Fn1061(m, a5)
	a = m.M
	b = m.StepsLeft
	if a6 == 0 {
		goto ap
	}
	K = a6
	a8 = an
aq:
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = a8
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = I
	if H != 0 {
		goto ar
	}
	a9 = 1
as:
	m.StepsLeft = b - 1
	Fn317(m, a9, k+12, K, k+8)
	a = m.M
	b = m.StepsLeft
	cH = 0
	*(*uint8)(unsafe.Add(a, uint32(K+I))) = uint8(cH)
	ba = K
at:
	*(*int32)(unsafe.Add(a, uint32(a0))) = ba
	m.G0 = k + 16
	cI = *(*int32)(unsafe.Add(a, uint32(a0)))
	s = cI
	goto e
al:
	am = aY
	goto am
an:
	ao = H
	a2 = an
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	a3 = a2 + int32(uint32(cD)>>7)
	a4 = ao + 1
	if uint32(a4) < uint32(a1) {
		ao = a4
		a2 = a3
		goto au
	}
	I = a3
	goto ao
ap:
	J = 0
	cE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	a7 = Fn5610(m, cE, J, a5, J, l0)
	a = m.M
	b = m.StepsLeft
	if a7 == J {
		ba = J
		goto at
	}
	cF = *(*int32)(unsafe.Add(a, uint32(G)+4))
	cG = *(*int32)(unsafe.Add(a, uint32(G)))
	K = a7
	a8 = cF - cG
	goto aq
ar:
	a9 = H
	goto as
Z:
	ap = aY
	goto aa
ab:
	bc = x + N&-2
	g = x
	n = int32(uint32(N) >> 1)
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(g))))
	if uint32(y) < 128 {
		O = g
		z = n
		goto h
	}
	if y&63488 != 55296 {
		goto aw
	}
	bd = 56320
	if y&bd != bd {
		goto ax
	}
ay:
	O = g
	z = n + 2
h:
	bk = O + 2
	if uint32(bk) < uint32(bc) {
		g = bk
		n = z
		goto av
	}
	P = z
	goto ac
az:
	O = g
	z = n + 2
	goto h
k:
	ar = int32(uint32(bg) >> 11)
	bi = bf
aA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = bi + 1
	if ar != 0 {
		ar = int32(uint32(ar) >> 5)
		bi = bj
		goto aA
	}
	O = bh
	z = bj
	goto h
aw:
	bf = n
	bg = y
	bh = g
	goto k
aB:
	be = int32(*(*uint16)(unsafe.Add(a, uint32(aq))))
	if be&64512 != 56320 {
		goto az
	}
	bf = n - 1
	bg = y<<10 + be - 56613888
	bh = aq
	goto k
ax:
	aq = g + 2
	if aq != bc {
		goto aB
	}
	goto ay
ad:
	Q = 0
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	bn = Fn5610(m, cN, Q, bl, Q, l0)
	a = m.M
	b = m.StepsLeft
	if bn == Q {
		bq = Q
		goto ah
	}
	cO = *(*int32)(unsafe.Add(a, uint32(L)+4))
	cP = *(*int32)(unsafe.Add(a, uint32(L)))
	R = bn
	bo = cO - cP
	goto ae
af:
	bp = x
	goto ag
n:
	bs = 0
	m.StepsLeft = b - 1
	at = Fn5955(m, S, l0)
	a = m.M
	b = m.StepsLeft
	if at == bs {
		s = bs
		goto e
	}
	cS = *(*int32)(unsafe.Add(a, uint32(at)))
	o = at
	au = cS
	goto o
p:
	cT = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if bu != 0 {
		goto aC
	}
	av = cT
aD:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = av
	cU = *(*int32)(unsafe.Add(a, uint32(o)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = av + cU
	bv = d + 4
	T = d + 8
	cV = m.G0
	p = cV - 16
	m.G0 = p
	bw = *(*int32)(unsafe.Add(a, uint32(T)+4))
	U = *(*int32)(unsafe.Add(a, uint32(T)))
	aw = bw - U
	if aw != 0 {
		goto aE
	}
	V = 0
aF:
	bA = V + 1
	m.StepsLeft = b - 1
	bB = Fn1061(m, bA)
	a = m.M
	b = m.StepsLeft
	if bB == 0 {
		goto aG
	}
	X = bB
	bD = aw
aH:
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bD
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = V
	if U != 0 {
		goto aI
	}
	bE = 1
aJ:
	m.StepsLeft = b - 1
	Fn317(m, bE, p+12, X, p+8)
	a = m.M
	b = m.StepsLeft
	c0 = 0
	*(*uint8)(unsafe.Add(a, uint32(X+V))) = uint8(c0)
	bF = X
aK:
	*(*int32)(unsafe.Add(a, uint32(bv))) = bF
	m.G0 = p + 16
	bW = bv
	goto z
aC:
	av = bt
	goto aD
aE:
	ax = U
	bx = aw
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	by = bx + int32(uint32(cW)>>7)
	bz = ax + 1
	if uint32(bz) < uint32(bw) {
		ax = bz
		bx = by
		goto aL
	}
	V = by
	goto aF
aG:
	W = 0
	cX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	bC = Fn5610(m, cX, W, bA, W, l0)
	a = m.M
	b = m.StepsLeft
	if bC == W {
		bF = W
		goto aK
	}
	cY = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cZ = *(*int32)(unsafe.Add(a, uint32(T)))
	X = bC
	bD = cY - cZ
	goto aH
aI:
	bE = U
	goto aJ
q:
	ay = bt
	goto r
s:
	bH = A + Z&-2
	h = A
	r = int32(uint32(Z) >> 1)
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	B = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(B) < 128 {
		aa = h
		C = r
		goto i
	}
	if B&63488 != 55296 {
		goto aN
	}
	bI = 56320
	if B&bI != bI {
		goto aO
	}
aP:
	aa = h
	C = r + 2
i:
	bP = aa + 2
	if uint32(bP) < uint32(bH) {
		h = bP
		r = C
		goto aM
	}
	ab = C
	goto t
aQ:
	aa = h
	C = r + 2
	goto i
l:
	aA = int32(uint32(bL) >> 11)
	bN = bK
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = bN + 1
	if aA != 0 {
		aA = int32(uint32(aA) >> 5)
		bN = bO
		goto aR
	}
	aa = bM
	C = bO
	goto i
aN:
	bK = r
	bL = B
	bM = h
	goto l
aS:
	bJ = int32(*(*uint16)(unsafe.Add(a, uint32(az))))
	if bJ&64512 != 56320 {
		goto aQ
	}
	bK = r - 1
	bL = B<<10 + bJ - 56613888
	bM = az
	goto l
aO:
	az = h + 2
	if az != bH {
		goto aS
	}
	goto aP
u:
	ac = 0
	c5 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	bS = Fn5610(m, c5, ac, bQ, ac, l0)
	a = m.M
	b = m.StepsLeft
	if bS == ac {
		bV = ac
		goto y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(Y)))
	ad = bS
	bT = c6 - c7
	goto v
w:
	bU = A
	goto x
}
func Fn5931(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ae, af, ag, ah, q, r, s, ai, t, u, c, v, w, x, y int32
	var g, z, A, h, B, i, j, C, aj, D, E, F, ak, al, am, G int32
	var an, H, ao, ap, I, J, aq, k, K, L, ar, N, O, P, as, Q int32
	var R, d, S, T, U, V, l, W, X, n, Y, o, p, Z, at, aa int32
	var ab, ac, au, av, aw, ax, ad, ay, e int32
	f = 0
	ae = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ae) < 2 {
		e = f
		goto b
	}
	af = *(*int32)(unsafe.Add(a, uint32(l1)))
	if af == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	al = *(*int32)(unsafe.Add(a, uint32(ak)))
	if al == 1 {
		goto d
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	I = 32 - ap
	J = int32(1) << (uint(I) % 32)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if aq != 0 {
		goto e
	}
	k = 0
f:
	if uint32(H+ao) < uint32(int32(uint32(k*3)>>2)) {
		goto a
	}
	K = 2
	if uint32(H) < uint32(int32(uint32(k)>>(uint(K)%32))) {
		goto g
	}
	L = J
h:
	m.StepsLeft = b - 1
	ar = Fn5929(m, l0, L)
	a = m.M
	b = m.StepsLeft
	switch ar - 1 {
	case 0:
		goto i
	case 1:
		e = f
		goto b
	default:
	}
a:
	au = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	av = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(au))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l2)))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l2))) = 0
	*(*int32)(unsafe.Add(a, uint32(ax))) = aw
	ad = 1
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ay + ad
	e = ad
b:
	m.StepsLeft = b
	return e
c:
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	ah = Fn5929(m, l0, int32(1)<<(uint(32-ag)%32))
	a = m.M
	b = m.StepsLeft
	if ah == 2 {
		e = f
		goto b
	}
	q = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	r = 32 - q
	s = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	t = int32(uint32(ai) >> (uint(q) % 32))
	u = 2
	c = s + t<<(uint(u)%32)
	v = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(v) < uint32(u) {
		goto j
	}
	x = -1
	y = c
	g = 1
	z = t
	A = v
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(y))) = A | h
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	i = (g + z) & int32(int64(x<<(uint(r)%32))^int64(x))
	j = B + i<<2
	C = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(h) < uint32(C) {
		y = j
		g = g + h
		z = i
		A = C
		goto k
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	D = 2
	E = j
	F = B + int32(1)<<(uint(32-aj)%32)<<(uint(D)%32) + i<<(uint(D)%32)
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = E
	*(*int32)(unsafe.Add(a, uint32(l1))) = F
	goto a
j:
	if s != 0 {
		goto m
	}
	w = 0
n:
	E = c
	F = c + w<<2
	goto l
m:
	w = int32(1) << (uint(r) % 32)
	goto n
d:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	G = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = am - G
	an = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = an | G
	goto a
e:
	k = J
	goto f
i:
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	O = 32 - N
	P = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	as = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Q = int32(uint32(as) >> (uint(N) % 32))
	R = 2
	d = P + Q<<(uint(R)%32)
	S = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(S) < uint32(R) {
		goto o
	}
	U = -1
	V = d
	l = 1
	W = Q
	X = S
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = X | n
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	o = (l + W) & int32(int64(U<<(uint(O)%32))^int64(U))
	p = Y + o<<2
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(n) < uint32(Z) {
		V = p
		l = l + n
		W = o
		X = Z
		goto p
	}
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	aa = 2
	ab = p
	ac = Y + int32(1)<<(uint(32-at)%32)<<(uint(aa)%32) + o<<(uint(aa)%32)
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ab
	*(*int32)(unsafe.Add(a, uint32(l1))) = ac
	goto a
g:
	L = K << (uint(I) % 32)
	goto h
o:
	if P != 0 {
		goto r
	}
	T = 0
s:
	ab = d
	ac = d + T<<2
	goto q
r:
	T = int32(1) << (uint(O) % 32)
	goto s
}
func Fn5944(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ah uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, ai, e, aj, D, o, p, E, F, ak, g, G, al, H, am int32
	var I, q, r, an, ao, ap, aq, ar, as, at, au, h, av, J, aw, ax int32
	var K, s, ay, L, f, j, N, az, d, O, t, k, P, aA, Q, R int32
	var l, aB, S, T, U, V, u, v, w, W, x, aC, y, n, aD, z int32
	var A, aE, X, Y, aF, aG, Z, aH, aI, aa, aJ, aK, aL, aM, B, aN int32
	var aO, ab, aP, aQ, ac, ad, aR, aS, ae, aT, aU, af, aV, aW, aX, aY int32
	var C, aZ, a0, ag, a1 int32
	var a2, a3 int64
	_, _, _, _, _ = aD, aN, aP, aZ, a1
	i = m.G0
	c = i + -64
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if e != 0 {
		goto f
	}
	D = 0
g:
	o = D << 2
	p = e + o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	E = p + o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	F = l0 + 16
	if e == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(ak) {
		goto c
	}
	g = e + 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = g + o
	if uint32(G) < uint32(E) {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a3
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(H)
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(am)
	m.StepsLeft = b - 1
	Fn5906(m, i+-56)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if I != q {
		goto k
	}
l:
	if l2 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5906(m, i+-32)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = c - -64
	m.StepsLeft = b
	return ai
f:
	D = int32(1) << (uint(32-aj) % 32)
	goto g
i:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(al) < 2 {
		g = g + 4
		goto h
	}
	goto j
k:
	r = I
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ao)
	if an == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l1, r, 8487296)
	a = m.M
	b = m.StepsLeft
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(au)
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if at != 0 {
		s = h
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if av&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
r:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ax - K
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(K)
	s = h
d:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = 4
	f = ay + L
	j = s + L
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(f) {
		goto t
	}
	N = 4
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(az) < 2 {
		f = f + N
		j = j + N
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	if f != q {
		r = f
		goto o
	}
	goto l
p:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = aq
	goto d
q:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aw + J
	goto r
u:
	aQ = m.G1
	ac = 40
	*(*int32)(unsafe.Add(a, uint32(aQ+ac))) = O
	ad = 8530256
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR+ac)))
	m.StepsLeft = b - 1
	ae = Fn927(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, _consts[22]))
	if aT < 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aU = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	af = aU
w:
	aV = *(*int32)(unsafe.Add(a, _consts[23]))
	aW = *(*int32)(unsafe.Add(a, _consts[24]))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if aX == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aY = Fn1018(m, ad)
	a = m.M
	b = m.StepsLeft
	C = 25925896
	m.StepsLeft = b - 1
	aZ = Fn985(m, ad, aY, 1, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, C)
	a = m.M
	b = m.StepsLeft
x:
	m.StepsLeft = b - 1
	a0 = Fn1018(m, ae)
	a = m.M
	b = m.StepsLeft
	ag = 25925896
	m.StepsLeft = b - 1
	a1 = Fn985(m, ae, a0, 1, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = aW
	*(*int32)(unsafe.Add(a, _consts[23])) = aV
	if base.B2i32(af == 0) == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	O = Fn1044(m, d+5328)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5906(m, i+-32)
	a = m.M
	b = m.StepsLeft
	t = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	P = k & 128
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	Q = k & 15
	if Q == t {
		v = t
		w = t
		goto a
	}
	R = m.G1
	l = R + 52
	aB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if aB != S&1073741823 {
		z = 63
		goto b
	}
	if k&3 != 1 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if T == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))) = T - 1
	A = 0
A:
	if A == 0 {
		goto n
	}
	aE = m.G1
	X = 40
	*(*int32)(unsafe.Add(a, uint32(aE+X))) = A
	Y = 8530192
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+X)))
	m.StepsLeft = b - 1
	Z = Fn927(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, _consts[22]))
	if aH < 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aI = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aa = aI
C:
	aJ = *(*int32)(unsafe.Add(a, _consts[23]))
	aK = *(*int32)(unsafe.Add(a, _consts[24]))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if aL == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aM = Fn1018(m, Y)
	a = m.M
	b = m.StepsLeft
	B = 25925896
	m.StepsLeft = b - 1
	aN = Fn985(m, Y, aM, 1, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, B)
	a = m.M
	b = m.StepsLeft
D:
	m.StepsLeft = b - 1
	aO = Fn1018(m, Z)
	a = m.M
	b = m.StepsLeft
	ab = 25925896
	m.StepsLeft = b - 1
	aP = Fn985(m, Z, aO, 1, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = aK
	*(*int32)(unsafe.Add(a, _consts[23])) = aJ
	if base.B2i32(aa == 0) == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = z
	goto A
a:
	W = d + 5332
G:
	ah++
	if ah&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	aC = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(W))), base.Ui32(x), base.Ui32(v)))
	if x != aC {
		goto G
	}
	y = 0
	if base.B2i32(Q == y)|base.B2i32(P == y) == y {
		goto H
	}
I:
	n = 0
	if base.B2i32(aA == n)&base.B2i32(n <= x) != 0 {
		z = n
		goto b
	}
	aD = base.AtomicNotify(m, W, int32(0), int32(1))
	z = n
	goto b
e:
	if P != 0 {
		goto J
	}
K:
	U = S << 1 & (k << 29) >> 31 & 2147483647
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(V))) = u
	if u == R+124 {
		v = U
		w = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u-4))) = V
	v = U
	w = l
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = d + 5344
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = 0
	goto I
B:
	aa = 0
	goto C
E:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto F
v:
	af = 0
	goto w
y:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto z
}
func Fn5948(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ah uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, ai, e, aj, D, o, p, E, F, ak, g, G, al, H, am int32
	var I, q, r, an, ao, ap, aq, ar, as, at, au, h, av, J, aw, ax int32
	var K, s, ay, L, f, j, N, az, d, O, t, k, P, aA, Q, R int32
	var l, aB, S, T, U, V, u, v, w, W, x, aC, y, n, aD, z int32
	var A, aE, X, Y, aF, aG, Z, aH, aI, aa, aJ, aK, aL, aM, B, aN int32
	var aO, ab, aP, aQ, ac, ad, aR, aS, ae, aT, aU, af, aV, aW, aX, aY int32
	var C, aZ, a0, ag, a1 int32
	var a2, a3 int64
	_, _, _, _, _ = aD, aN, aP, aZ, a1
	i = m.G0
	c = i + -64
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if e != 0 {
		goto f
	}
	D = 0
g:
	o = D << 2
	p = e + o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	E = p + o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	F = l0 + 16
	if e == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(ak) {
		goto c
	}
	g = e + 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = g + o
	if uint32(G) < uint32(E) {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a3
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(H)
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(am)
	m.StepsLeft = b - 1
	Fn5906(m, i+-56)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if I != q {
		goto k
	}
l:
	if l2 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5906(m, i+-32)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = c - -64
	m.StepsLeft = b
	return ai
f:
	D = int32(1) << (uint(32-aj) % 32)
	goto g
i:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(al) < 2 {
		g = g + 4
		goto h
	}
	goto j
k:
	r = I
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ao)
	if an == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+44))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l1, r, 8487296)
	a = m.M
	b = m.StepsLeft
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(au)
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if at != 0 {
		s = h
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if av&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
r:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ax - K
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(K)
	s = h
d:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = 4
	f = ay + L
	j = s + L
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(f) {
		goto t
	}
	N = 4
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(az) < 2 {
		f = f + N
		j = j + N
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	if f != q {
		r = f
		goto o
	}
	goto l
p:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = aq
	goto d
q:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aw + J
	goto r
u:
	aQ = m.G1
	ac = 40
	*(*int32)(unsafe.Add(a, uint32(aQ+ac))) = O
	ad = 8530256
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR+ac)))
	m.StepsLeft = b - 1
	ae = Fn927(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, _consts[22]))
	if aT < 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aU = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	af = aU
w:
	aV = *(*int32)(unsafe.Add(a, _consts[23]))
	aW = *(*int32)(unsafe.Add(a, _consts[24]))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if aX == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aY = Fn1018(m, ad)
	a = m.M
	b = m.StepsLeft
	C = 25925896
	m.StepsLeft = b - 1
	aZ = Fn985(m, ad, aY, 1, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, C)
	a = m.M
	b = m.StepsLeft
x:
	m.StepsLeft = b - 1
	a0 = Fn1018(m, ae)
	a = m.M
	b = m.StepsLeft
	ag = 25925896
	m.StepsLeft = b - 1
	a1 = Fn985(m, ae, a0, 1, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = aW
	*(*int32)(unsafe.Add(a, _consts[23])) = aV
	if base.B2i32(af == 0) == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	O = Fn1044(m, d+5328)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5906(m, i+-32)
	a = m.M
	b = m.StepsLeft
	t = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	P = k & 128
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	Q = k & 15
	if Q == t {
		v = t
		w = t
		goto a
	}
	R = m.G1
	l = R + 52
	aB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if aB != S&1073741823 {
		z = 63
		goto b
	}
	if k&3 != 1 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if T == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))) = T - 1
	A = 0
A:
	if A == 0 {
		goto n
	}
	aE = m.G1
	X = 40
	*(*int32)(unsafe.Add(a, uint32(aE+X))) = A
	Y = 8530192
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+X)))
	m.StepsLeft = b - 1
	Z = Fn927(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, _consts[22]))
	if aH < 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aI = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aa = aI
C:
	aJ = *(*int32)(unsafe.Add(a, _consts[23]))
	aK = *(*int32)(unsafe.Add(a, _consts[24]))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if aL == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aM = Fn1018(m, Y)
	a = m.M
	b = m.StepsLeft
	B = 25925896
	m.StepsLeft = b - 1
	aN = Fn985(m, Y, aM, 1, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, B)
	a = m.M
	b = m.StepsLeft
D:
	m.StepsLeft = b - 1
	aO = Fn1018(m, Z)
	a = m.M
	b = m.StepsLeft
	ab = 25925896
	m.StepsLeft = b - 1
	aP = Fn985(m, Z, aO, 1, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = aK
	*(*int32)(unsafe.Add(a, _consts[23])) = aJ
	if base.B2i32(aa == 0) == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = z
	goto A
a:
	W = d + 5332
G:
	ah++
	if ah&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	aC = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(W))), base.Ui32(x), base.Ui32(v)))
	if x != aC {
		goto G
	}
	y = 0
	if base.B2i32(Q == y)|base.B2i32(P == y) == y {
		goto H
	}
I:
	n = 0
	if base.B2i32(aA == n)&base.B2i32(n <= x) != 0 {
		z = n
		goto b
	}
	aD = base.AtomicNotify(m, W, int32(0), int32(1))
	z = n
	goto b
e:
	if P != 0 {
		goto J
	}
K:
	U = S << 1 & (k << 29) >> 31 & 2147483647
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(V))) = u
	if u == R+124 {
		v = U
		w = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u-4))) = V
	v = U
	w = l
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = d + 5344
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = 0
	goto I
B:
	aa = 0
	goto C
E:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto F
v:
	af = 0
	goto w
y:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto z
}
func Fn5949(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var ah uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, c, ai, e, aj, D, o, p, E, F, ak, g, G, al, H, am int32
	var I, q, r, an, ao, ap, aq, ar, as, at, au, h, av, J, aw, ax int32
	var K, s, ay, L, f, j, N, az, d, O, t, k, P, aA, Q, R int32
	var l, aB, S, T, U, V, u, v, w, W, x, aC, y, n, aD, z int32
	var A, aE, X, Y, aF, aG, Z, aH, aI, aa, aJ, aK, aL, aM, B, aN int32
	var aO, ab, aP, aQ, ac, ad, aR, aS, ae, aT, aU, af, aV, aW, aX, aY int32
	var C, aZ, a0, ag, a1 int32
	var a2, a3 int64
	_, _, _, _, _ = aD, aN, aP, aZ, a1
	i = m.G0
	c = i + -64
	m.G0 = c
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = e
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if e != 0 {
		goto f
	}
	D = 0
g:
	o = D << 2
	p = e + o
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = p
	E = p + o
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	F = l0 + 16
	if e == 0 {
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)))
	if 1 < uint32(ak) {
		goto c
	}
	g = e + 4
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = g + o
	if uint32(G) < uint32(E) {
		goto i
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = G
c:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = F
	a2 = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = a2
	a3 = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = a3
	H = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+52)) = uint16(H)
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = F
	*(*uint16)(unsafe.Add(a, uint32(c)+28)) = uint16(H)
	am = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+56)) = uint8(am)
	m.StepsLeft = b - 1
	Fn5906(m, i+-56)
	a = m.M
	b = m.StepsLeft
	I = *(*int32)(unsafe.Add(a, uint32(c)+32))
	q = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if I != q {
		goto k
	}
l:
	if l2 != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn5906(m, i+-32)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = c - -64
	m.StepsLeft = b
	return ai
f:
	D = int32(1) << (uint(32-aj) % 32)
	goto g
i:
	al = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(al) < 2 {
		g = g + 4
		goto h
	}
	goto j
k:
	r = I
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	an = *(*int32)(unsafe.Add(a, uint32(r)))
	ao = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ao)
	if an == 0 {
		goto p
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l1)))
	as = *(*int32)(unsafe.Add(a, uint32(ar)+20))
	m.StepsLeft = b - 1
	at = m.T0[as].(func(*base.Module, int32, int32, int32) int32)(m, l1, r, 8487296)
	a = m.M
	b = m.StepsLeft
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(au)
	h = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if at != 0 {
		s = h
		goto d
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	if av&1 != 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
r:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	K = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = ax - K
	*(*uint8)(unsafe.Add(a, uint32(c)+53)) = uint8(K)
	s = h
d:
	ay = *(*int32)(unsafe.Add(a, uint32(c)+32))
	L = 4
	f = ay + L
	j = s + L
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q) <= uint32(f) {
		goto t
	}
	N = 4
	az = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(az) < 2 {
		f = f + N
		j = j + N
		goto s
	}
t:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = j
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = f
	if f != q {
		r = f
		goto o
	}
	goto l
p:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ap)
	aq = *(*int32)(unsafe.Add(a, uint32(c)+36))
	s = aq
	goto d
q:
	J = 1
	*(*int32)(unsafe.Add(a, uint32(h))) = J
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aw + J
	goto r
u:
	aQ = m.G1
	ac = 40
	*(*int32)(unsafe.Add(a, uint32(aQ+ac))) = O
	ad = 8530256
	aR = m.G1
	aS = *(*int32)(unsafe.Add(a, uint32(aR+ac)))
	m.StepsLeft = b - 1
	ae = Fn927(m, aS)
	a = m.M
	b = m.StepsLeft
	aT = *(*int32)(unsafe.Add(a, _consts[22]))
	if aT < 0 {
		goto v
	}
	m.StepsLeft = b - 1
	aU = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	af = aU
w:
	aV = *(*int32)(unsafe.Add(a, _consts[23]))
	aW = *(*int32)(unsafe.Add(a, _consts[24]))
	aX = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if aX == 0 {
		goto x
	}
	m.StepsLeft = b - 1
	aY = Fn1018(m, ad)
	a = m.M
	b = m.StepsLeft
	C = 25925896
	m.StepsLeft = b - 1
	aZ = Fn985(m, ad, aY, 1, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, C)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, C)
	a = m.M
	b = m.StepsLeft
x:
	m.StepsLeft = b - 1
	a0 = Fn1018(m, ae)
	a = m.M
	b = m.StepsLeft
	ag = 25925896
	m.StepsLeft = b - 1
	a1 = Fn985(m, ae, a0, 1, ag)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ag)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = aW
	*(*int32)(unsafe.Add(a, _consts[23])) = aV
	if base.B2i32(af == 0) == 0 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
m:
	d = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	m.StepsLeft = b - 1
	O = Fn1044(m, d+5328)
	a = m.M
	b = m.StepsLeft
	if O != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn5906(m, i+-32)
	a = m.M
	b = m.StepsLeft
	t = 0
	k = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[18])))
	P = k & 128
	aA = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[19])))
	Q = k & 15
	if Q == t {
		v = t
		w = t
		goto a
	}
	R = m.G1
	l = R + 52
	aB = *(*int32)(unsafe.Add(a, uint32(l)+20))
	S = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	if aB != S&1073741823 {
		z = 63
		goto b
	}
	if k&3 != 1 {
		goto e
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21])))
	if T == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[21]))) = T - 1
	A = 0
A:
	if A == 0 {
		goto n
	}
	aE = m.G1
	X = 40
	*(*int32)(unsafe.Add(a, uint32(aE+X))) = A
	Y = 8530192
	aF = m.G1
	aG = *(*int32)(unsafe.Add(a, uint32(aF+X)))
	m.StepsLeft = b - 1
	Z = Fn927(m, aG)
	a = m.M
	b = m.StepsLeft
	aH = *(*int32)(unsafe.Add(a, _consts[22]))
	if aH < 0 {
		goto B
	}
	m.StepsLeft = b - 1
	aI = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aa = aI
C:
	aJ = *(*int32)(unsafe.Add(a, _consts[23]))
	aK = *(*int32)(unsafe.Add(a, _consts[24]))
	aL = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if aL == 0 {
		goto D
	}
	m.StepsLeft = b - 1
	aM = Fn1018(m, Y)
	a = m.M
	b = m.StepsLeft
	B = 25925896
	m.StepsLeft = b - 1
	aN = Fn985(m, Y, aM, 1, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, B)
	a = m.M
	b = m.StepsLeft
D:
	m.StepsLeft = b - 1
	aO = Fn1018(m, Z)
	a = m.M
	b = m.StepsLeft
	ab = 25925896
	m.StepsLeft = b - 1
	aP = Fn985(m, Z, aO, 1, ab)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = aK
	*(*int32)(unsafe.Add(a, _consts[23])) = aJ
	if base.B2i32(aa == 0) == 0 {
		goto E
	}
F:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
b:
	A = z
	goto A
a:
	W = d + 5332
G:
	ah++
	if ah&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	x = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[20])))
	aC = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(W))), base.Ui32(x), base.Ui32(v)))
	if x != aC {
		goto G
	}
	y = 0
	if base.B2i32(Q == y)|base.B2i32(P == y) == y {
		goto H
	}
I:
	n = 0
	if base.B2i32(aA == n)&base.B2i32(n <= x) != 0 {
		z = n
		goto b
	}
	aD = base.AtomicNotify(m, W, int32(0), int32(1))
	z = n
	goto b
e:
	if P != 0 {
		goto J
	}
K:
	U = S << 1 & (k << 29) >> 31 & 2147483647
	V = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[27])))
	u = *(*int32)(unsafe.Add(a, uint32(d)+uint32(_consts[28])))
	*(*int32)(unsafe.Add(a, uint32(V))) = u
	if u == R+124 {
		v = U
		w = l
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(u-4))) = V
	v = U
	w = l
	goto a
J:
	*(*int32)(unsafe.Add(a, uint32(l)+80)) = d + 5344
	goto K
H:
	*(*int32)(unsafe.Add(a, uint32(w)+80)) = 0
	goto I
B:
	aa = 0
	goto C
E:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto F
v:
	af = 0
	goto w
y:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto z
}
func Fn6254(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, O, P, Q, R, p, S, q, r, T, s, h, U, V, i, t int32
	var u, v, W, w, x, y, X, Y, j, z, A, B, c, C, D, E int32
	var Z, aa, ab, d, F, e, ac, G, H, ad, ae, af, ag, ah, ai, k int32
	var f, I, g int32
	var l, n, J, K, L, N int64
	o = 0
	if l2 == o {
		goto h
	}
	l = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if l&-4294967296 != -498216206336 {
		goto e
	}
	n = *(*int64)(unsafe.Add(a, uint32(l1+16)))
	if n&-4294967296 != -498216206336 {
		goto e
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(O-16))))
	if P&8 == 0 {
		goto f
	}
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(Q-16))))
	if R&8 == 0 {
		goto f
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(l)+16)))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if S != 0 {
		goto i
	}
	q = 24
j:
	r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(n)+16)))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	if T != 0 {
		goto k
	}
	s = 24
l:
	if p+q == r+s {
		goto a
	}
g:
	h = 1
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(U)))
	i = *(*int32)(unsafe.Add(a, uint32(V)))
	t = 25494368
	if uint32(i) < uint32(t) {
		goto m
	}
	u = t
n:
	if uint32(i) < 25494080 {
		goto o
	}
	v = u
p:
	W = base.I32_div_s(i-v, int32(24))
	if 1 < uint32(W-9) {
		g = h
		goto b
	}
	w = l2 << 3
	if w == 0 {
		g = h
		goto b
	}
	J = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if J&-4294967296 != -523986010112 {
		goto q
	}
	x = 0
r:
	K = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if K&-4294967296 != -523986010112 {
		goto s
	}
	y = 0
t:
	base.MemoryCopy(m, l3<<3+x, y, w)
	g = h
b:
	m.StepsLeft = b
	return g
h:
	m.StepsLeft = b
	return 1
u:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
a:
	X = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)))
	j = *(*int32)(unsafe.Add(a, uint32(Y)))
	z = 25494368
	if uint32(j) < uint32(z) {
		goto v
	}
	A = z
w:
	if uint32(j) < 25494080 {
		goto x
	}
	B = A
y:
	c = base.I32_div_s(j-B, int32(24))
	if uint32(c-9) <= 1 {
		goto z
	}
	if base.B2i32(int32(base.Ui32(int32(28671))>>(uint(c)%32))&1 == 0)|base.B2i32(14 < uint32(c)) != 0 {
		goto u
	}
	Z = *(*int32)(unsafe.Add(a, uint32(l0)))
	aa = *(*int32)(unsafe.Add(a, uint32(Z&-1048576)+32))
	ab = *(*int32)(unsafe.Add(a, uint32(c<<2)+uint32(_consts[51])))
	d = ab * l2
	m.StepsLeft = b - 1
	F = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		goto A
	}
	I = F
B:
	m.StepsLeft = b - 1
	Fn1062(m, I)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
f:
	if base.I32_wrap_i64(l) == base.I32_wrap_i64(n) {
		goto a
	}
	goto g
e:
	if l0 != l1 {
		goto g
	}
	goto a
i:
	q = 96
	goto j
k:
	s = 96
	goto l
m:
	u = 25494080
	goto n
o:
	v = 25493792
	goto p
q:
	x = base.I32_wrap_i64(J)
	goto r
s:
	y = base.I32_wrap_i64(K)
	goto t
v:
	A = 25494080
	goto w
x:
	B = 25493792
	goto y
z:
	C = l2 << 3
	if C != 0 {
		goto C
	}
D:
	m.StepsLeft = b
	return 1
C:
	L = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if L&-4294967296 != -523986010112 {
		goto E
	}
	D = 0
F:
	N = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if N&-4294967296 != -523986010112 {
		goto G
	}
	E = 0
H:
	base.MemoryCopy(m, l3<<3+D, E, C)
	goto D
E:
	D = base.I32_wrap_i64(L)
	goto F
G:
	E = base.I32_wrap_i64(N)
	goto H
A:
	e = 0
	ac = m.G1
	G = *(*int32)(unsafe.Add(a, uint32(ac+172)))
	H = *(*int32)(unsafe.Add(a, uint32(aa)))
	ad = *(*int32)(unsafe.Add(a, uint32(H)+68))
	if G != ad {
		k = e
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(G)+112))
	af = *(*int32)(unsafe.Add(a, uint32(ae)+968))
	if af != 0 {
		k = e
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, H+832)
	a = m.M
	b = m.StepsLeft
	switch e {
	case 0:
		goto I
	case 1:
		goto J
	case 2:
		goto K
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
d:
	if f == 0 {
		g = o
		goto b
	}
	I = f
	goto B
c:
	f = k
	goto d
I:
	m.StepsLeft = b - 1
	ai = Fn1061(m, d)
	a = m.M
	b = m.StepsLeft
	k = ai
	goto c
K:
	m.StepsLeft = b - 1
	ah = Fn1064(m, e, d)
	a = m.M
	b = m.StepsLeft
	f = ah
	goto d
J:
	m.StepsLeft = b - 1
	ag = Fn1063(m, d, 1)
	a = m.M
	b = m.StepsLeft
	f = ag
	goto d
}
func Fn6322(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int64) int64 {
	b := m.StepsLeft
	a := m.M
	var j, v, aa, k, w, x, o, ab, y, z, A, ac, B, g int64
	var l, p, ad, ae, af, C, e, ag, ah, D, ai, aj, ak, al, c, E int32
	var am, an, F, ao, ap, aq, ar, as, at, au, av, aw, h, G, H, I int32
	var q, ax, J, ay, K, az, r, L, N, O, f, aA, aB, P, aC, aD int32
	var aE, aF, d, Q, aG, aH, R, aI, aJ, aK, aL, aM, aN, aO, aP, aQ int32
	var i, S, T, U, s, aR, V, aS, W, t, X, Y, n, Z, u int32
	j = -1
	if l3&-4294967296 != -493921239040 {
		g = j
		goto e
	}
	l = base.I32_wrap_i64(l3)
	p = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if 2 < uint32(p) {
		g = j
		goto e
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if ad&8 != 0 {
		g = j
		goto e
	}
	if p == 0 {
		k = 0
		goto f
	}
	v = int64(*(*uint32)(unsafe.Add(a, uint32(l)+8)))
	if p != 2 {
		k = v
		goto f
	}
	aa = int64(*(*uint32)(unsafe.Add(a, uint32(l)+12)))
	k = aa<<32 | v
f:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = int32(*(*uint8)(unsafe.Add(a, uint32(ae-16))))
	if af&8 != 0 {
		goto g
	}
	if uint32(l2) <= uint32(l1) {
		goto h
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if O != 0 {
		goto i
	}
	f = 0
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA-16))))
	if aB&8 != 0 {
		d = f
		goto a
	}
	y = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if y&-4294967296 == -515396075520 {
		d = f
		goto a
	}
	P = base.I32_wrap_i64(y)
	if P == 0 {
		d = f
		goto a
	}
	z = *(*int64)(unsafe.Add(a, uint32(P+40)))
	if base.B2i32(z&8 == 0) == 0 {
		goto j
	}
	if z&16 == 0 {
		d = f
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if aC != 0 {
		d = f
		goto a
	}
	aD = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aD != 0 {
		d = f
		goto a
	}
	aE = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if aE != 0 {
		d = 1
		goto a
	}
	aF = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	d = base.B2i32(aF != 0)
a:
	Q = d
k:
	if Q != 0 {
		goto c
	}
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(aG-16))))
	if aH&8 == 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	aI = *(*int32)(unsafe.Add(a, uint32(R)))
	aJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	aK = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if aK != 25489056 {
		goto c
	}
	aL = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if aL == 0 {
		goto c
	}
	aM = *(*int32)(unsafe.Add(a, uint32(R+16)))
	aN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)+8))))
	aO = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	aP = *(*int32)(unsafe.Add(a, uint32(l0)))
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)))
	i = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if base.B2i32(uint32(i) < 25493792)|base.B2i32(25494656 <= uint32(i)) != 0 {
		goto l
	}
	S = 25494368
	if uint32(i) < uint32(S) {
		goto m
	}
	T = S
n:
	if uint32(i) < 25494080 {
		goto o
	}
	U = T
p:
	s = base.I32_div_s(i-U, int32(24))
	if base.B2i32(14 < uint32(s))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(s)%32))&1 == 0) != 0 {
		goto q
	}
	aR = *(*int32)(unsafe.Add(a, uint32(s<<2)+uint32(_consts[52])))
	V = aR
r:
	aS = base.I32_div_u_s(aN-aO, V)
	W = aS
s:
	if uint32(W) < uint32(l2) {
		goto c
	}
	A = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if A&-4294967296 != -523986010112 {
		goto t
	}
	t = 0
u:
	X = 3
	Y = t + l1<<(uint(X)%32)
	n = Y
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = *(*int64)(unsafe.Add(a, uint32(n)))
	if ac == k {
		u = n
		goto w
	}
	Z = n + 8
	if uint32(Z) < uint32(Y+(l2-l1)<<(uint(X)%32)) {
		n = Z
		goto v
	}
	u = 0
w:
	if u != 0 {
		goto x
	}
	B = -1
y:
	g = B
e:
	m.StepsLeft = b
	return g
c:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
h:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8614055
	base.Wasm_trap_unreachable()
	for {
	}
z:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8593623
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if uint32(l2) <= uint32(l1) {
		goto z
	}
	C = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if C != 0 {
		goto A
	}
	e = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(ag-16))))
	if ah&8 != 0 {
		c = e
		goto b
	}
	w = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if w&-4294967296 == -515396075520 {
		c = e
		goto b
	}
	D = base.I32_wrap_i64(w)
	if D == 0 {
		c = e
		goto b
	}
	x = *(*int64)(unsafe.Add(a, uint32(D+40)))
	if base.B2i32(x&8 == 0) == 0 {
		goto B
	}
	if x&16 == 0 {
		c = e
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l0+24)))
	if ai != 0 {
		c = e
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	if aj != 0 {
		c = e
		goto b
	}
	ak = *(*int32)(unsafe.Add(a, uint32(l0+56)))
	if ak != 0 {
		c = 1
		goto b
	}
	al = *(*int32)(unsafe.Add(a, uint32(l0 - -64)))
	c = base.B2i32(al != 0)
b:
	E = c
C:
	if E != 0 {
		goto d
	}
	am = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(am-16))))
	if an&8 == 0 {
		goto d
	}
	F = *(*int32)(unsafe.Add(a, uint32(l0+16)))
	ao = *(*int32)(unsafe.Add(a, uint32(F)))
	ap = *(*int32)(unsafe.Add(a, uint32(ao)))
	aq = *(*int32)(unsafe.Add(a, uint32(ap)))
	if aq != 25489056 {
		goto d
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0+48)))
	if ar == 0 {
		goto d
	}
	as = *(*int32)(unsafe.Add(a, uint32(F+16)))
	at = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(as)+8))))
	au = *(*int32)(unsafe.Add(a, uint32(l0+32)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)))
	aw = *(*int32)(unsafe.Add(a, uint32(av)))
	h = *(*int32)(unsafe.Add(a, uint32(aw)))
	if base.B2i32(uint32(h) < 25493792)|base.B2i32(25494656 <= uint32(h)) != 0 {
		goto D
	}
	G = 25494368
	if uint32(h) < uint32(G) {
		goto E
	}
	H = G
F:
	if uint32(h) < 25494080 {
		goto G
	}
	I = H
H:
	q = base.I32_div_s(h-I, int32(24))
	if base.B2i32(14 < uint32(q))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(q)%32))&1 == 0) != 0 {
		goto I
	}
	ax = *(*int32)(unsafe.Add(a, uint32(q<<2)+uint32(_consts[52])))
	J = ax
J:
	ay = base.I32_div_u_s(at-au, J)
	K = ay
K:
	if uint32(K) < uint32(l2) {
		goto d
	}
	az = *(*int32)(unsafe.Add(a, uint32(l0+40)))
	r = az + l1<<3
	L = l2 - l1
	o = base.I64_extend_i32_u(l1)
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int64)(unsafe.Add(a, uint32(r)))
	if k == ab {
		goto M
	}
	N = L - 1
	if N != 0 {
		r = r + 8
		L = N
		o = o + 1
		goto L
	}
	g = j
	goto e
A:
	K = C
	goto K
B:
	E = 1
	goto C
I:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
D:
	J = 1
	goto J
E:
	H = 25494080
	goto F
G:
	I = 25493792
	goto H
M:
	m.StepsLeft = b
	return o
i:
	W = O
	goto s
j:
	Q = 1
	goto k
q:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
l:
	V = 1
	goto r
m:
	T = 25494080
	goto n
o:
	U = 25493792
	goto p
t:
	t = base.I32_wrap_i64(A)
	goto u
x:
	B = base.I64_extend_i32_s((u - t) >> 3)
	goto y
}
func Fn6430(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, l, H, n, p, q, r, I, f, J, g, s, t, u, K, v int32
	var L, N, O, P, h, i, w, x, y, Q, z, R, S, T, U, j int32
	var k, A, B, C, V, D, W, X, Y, c, E, d, F, e, G int32
	o = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if o != 0 {
		l = o
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			H = *(*int32)(unsafe.Add(a, uint32(l0)+80))
			n = *(*int32)(unsafe.Add(a, uint32(H+l<<2-4)))
			*(*int32)(unsafe.Add(a, uint32(l0)+84)) = l - 1
			p = *(*int32)(unsafe.Add(a, uint32(n)+104))
			if p != 0 {
				m.StepsLeft = b - 1
				Fn1062(m, p)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			q = *(*int32)(unsafe.Add(a, uint32(n)))
			*(*int32)(unsafe.Add(a, uint32(n))) = 0
			if q != 0 {
				m.StepsLeft = b - 1
				Fn1062(m, q)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			r = *(*int32)(unsafe.Add(a, uint32(l0)+84))
			if r != 0 {
				l = r
				continue
			}
			break
			break
		}
	} else {
	}
	I = m.G0
	f = I - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = 0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J != 0 {
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			g = *(*int32)(unsafe.Add(a, uint32(l0)))
			s = 0
			*(*int32)(unsafe.Add(a, uint32(l0))) = s
			t = *(*int32)(unsafe.Add(a, uint32(g)))
			*(*int32)(unsafe.Add(a, uint32(g))) = s
			u = *(*int32)(unsafe.Add(a, uint32(l0)))
			*(*int32)(unsafe.Add(a, uint32(l0))) = t
			if u != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, u)
				a = m.M
				b = m.StepsLeft
				K = *(*int32)(unsafe.Add(a, uint32(l0)))
				v = K
			} else {
				v = t
			}
			if v == 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
			} else {
			}
			L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			N = *(*int32)(unsafe.Add(a, uint32(g)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+36)) = L + (g - N)
			*(*int32)(unsafe.Add(a, uint32(f)+12)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, g)
			a = m.M
			b = m.StepsLeft
			O = *(*int32)(unsafe.Add(a, uint32(l0)+4))
			if O != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	P = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if P != 0 {
		h = l0 + 8
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			i = *(*int32)(unsafe.Add(a, uint32(h)))
			w = 0
			*(*int32)(unsafe.Add(a, uint32(h))) = w
			x = *(*int32)(unsafe.Add(a, uint32(i)))
			*(*int32)(unsafe.Add(a, uint32(i))) = w
			y = *(*int32)(unsafe.Add(a, uint32(h)))
			*(*int32)(unsafe.Add(a, uint32(h))) = x
			if y != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, y)
				a = m.M
				b = m.StepsLeft
				Q = *(*int32)(unsafe.Add(a, uint32(h)))
				z = Q
			} else {
				z = x
			}
			if z == 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
			} else {
			}
			R = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			S = *(*int32)(unsafe.Add(a, uint32(i)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+36)) = R + (i - S)
			*(*int32)(unsafe.Add(a, uint32(f)+8)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, i)
			a = m.M
			b = m.StepsLeft
			T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
			if T != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if U != 0 {
		j = l0 + 16
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			k = *(*int32)(unsafe.Add(a, uint32(j)))
			A = 0
			*(*int32)(unsafe.Add(a, uint32(j))) = A
			B = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(k))) = A
			C = *(*int32)(unsafe.Add(a, uint32(j)))
			*(*int32)(unsafe.Add(a, uint32(j))) = B
			if C != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, C)
				a = m.M
				b = m.StepsLeft
				V = *(*int32)(unsafe.Add(a, uint32(j)))
				D = V
			} else {
				D = B
			}
			if D == 0 {
				*(*int32)(unsafe.Add(a, uint32(l0)+20)) = 0
			} else {
			}
			W = *(*int32)(unsafe.Add(a, uint32(l0)+36))
			X = *(*int32)(unsafe.Add(a, uint32(k)+8))
			*(*int32)(unsafe.Add(a, uint32(l0)+36)) = W + (k - X)
			*(*int32)(unsafe.Add(a, uint32(f)+4)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, k)
			a = m.M
			b = m.StepsLeft
			Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
			if Y != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	m.G0 = f + 16
	c = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = 0
	if c != 0 {
		if c != 0 {
			*(*int32)(unsafe.Add(a, uint32(c)+4)) = c + 16
			E = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = 0
			if E != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, E)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	if d != 0 {
		if d != 0 {
			*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 16
			F = *(*int32)(unsafe.Add(a, uint32(d)))
			*(*int32)(unsafe.Add(a, uint32(d))) = 0
			if F != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, F)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	if e != 0 {
		if e != 0 {
			*(*int32)(unsafe.Add(a, uint32(e)+4)) = e + 16
			G = *(*int32)(unsafe.Add(a, uint32(e)))
			*(*int32)(unsafe.Add(a, uint32(e))) = 0
			if G != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, G)
				a = m.M
				b = m.StepsLeft
			} else {
			}
			m.StepsLeft = b - 1
			Fn1062(m, e)
			a = m.M
			b = m.StepsLeft
		} else {
		}
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn6465(m *base.Module, l0 int32, l1 int32, l2 int64, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, u, L, N, O, v, w, d, k, P, Q, R, l, S, T int32
	var U, n, x, o, p, V, W, y, z, A, f, q, X, Y, Z, r int32
	var aa, B, ab, ac, C, s, t, D, E, ad, ae, F, G int32
	var h, i, af, ag, H, I, j, J, K, g int64
	e = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	c = *(*int32)(unsafe.Add(a, uint32(l3)))
	h = *(*int64)(unsafe.Add(a, uint32(l1)))
	u = base.B2i32(l2 < h)
	i = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	if u|base.B2i32(i < l2) == 0 {
		goto d
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	if l2 < af {
		goto a
	}
	ag = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	if ag < l2 {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	m.StepsLeft = b
	return N
d:
	L = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	m.StepsLeft = b
	return L
a:
	*(*int64)(unsafe.Add(a, uint32(l1)+24)) = i
	*(*int64)(unsafe.Add(a, uint32(l1)+16)) = h
	O = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	*(*int32)(unsafe.Add(a, uint32(l1)+36)) = O
	if u == 0 {
		goto e
	}
	J = -8639997408000
	if h <= J {
		goto f
	}
	K = h
g:
	g = K - 2592000
	if g <= l2 {
		goto h
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = l2
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l2
	D = 1
	E = l0 + e>>(uint(D)%32)
	if e&D != 0 {
		goto i
	}
	F = c
j:
	m.StepsLeft = b - 1
	G = m.T0[F].(func(*base.Module, int32, int64) int32)(m, E, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = G
	m.StepsLeft = b
	return G
e:
	v = 1
	w = e & v
	d = l0 + e>>(uint(v)%32)
	H = 8639997408000
	if H <= i {
		goto k
	}
	I = i
l:
	j = I + 2592000
	if l2 <= j {
		goto m
	}
	if w != 0 {
		goto n
	}
	y = c
o:
	m.StepsLeft = b - 1
	z = m.T0[y].(func(*base.Module, int32, int64) int32)(m, d, l2)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = z
	*(*int64)(unsafe.Add(a, uint32(l1))) = l2
	m.StepsLeft = b
	return z
k:
	I = H
	goto l
m:
	if w == 0 {
		goto p
	}
	Q = *(*int32)(unsafe.Add(a, uint32(d)))
	R = *(*int32)(unsafe.Add(a, uint32(Q+c)))
	m.StepsLeft = b - 1
	l = m.T0[R].(func(*base.Module, int32, int64) int32)(m, d, j)
	a = m.M
	b = m.StepsLeft
	S = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if l == S {
		p = l
		goto b
	}
	T = *(*int32)(unsafe.Add(a, uint32(d)))
	U = *(*int32)(unsafe.Add(a, uint32(T+c)))
	n = l
	x = U
q:
	m.StepsLeft = b - 1
	o = m.T0[x].(func(*base.Module, int32, int64) int32)(m, d, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = o
	if n != o {
		goto r
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = l2
	p = n
b:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = j
	m.StepsLeft = b
	return p
p:
	m.StepsLeft = b - 1
	k = m.T0[c].(func(*base.Module, int32, int64) int32)(m, d, j)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if k != P {
		n = k
		x = c
		goto q
	}
	p = k
	goto b
r:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l2
	m.StepsLeft = b
	return o
n:
	V = *(*int32)(unsafe.Add(a, uint32(d)))
	W = *(*int32)(unsafe.Add(a, uint32(V+c)))
	y = W
	goto o
f:
	K = J
	goto g
h:
	A = 1
	f = l0 + e>>(uint(A)%32)
	if e&A == 0 {
		goto s
	}
	Y = *(*int32)(unsafe.Add(a, uint32(f)))
	Z = *(*int32)(unsafe.Add(a, uint32(Y+c)))
	m.StepsLeft = b - 1
	r = m.T0[Z].(func(*base.Module, int32, int64) int32)(m, f, g)
	a = m.M
	b = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if r != aa {
		goto t
	}
	B = r
u:
	*(*int64)(unsafe.Add(a, uint32(l1))) = g
	m.StepsLeft = b
	return B
c:
	m.StepsLeft = b - 1
	t = m.T0[C].(func(*base.Module, int32, int64) int32)(m, f, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l1)+32)) = t
	if t == s {
		goto v
	}
	*(*int64)(unsafe.Add(a, uint32(l1))) = l2
	m.StepsLeft = b
	return t
t:
	ab = *(*int32)(unsafe.Add(a, uint32(f)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab+c)))
	C = ac
	s = r
	goto c
s:
	m.StepsLeft = b - 1
	q = m.T0[c].(func(*base.Module, int32, int64) int32)(m, f, g)
	a = m.M
	b = m.StepsLeft
	X = *(*int32)(unsafe.Add(a, uint32(l1)+32))
	if q == X {
		B = q
		goto u
	}
	C = c
	s = q
	goto c
v:
	*(*int64)(unsafe.Add(a, uint32(l1)+8)) = l2
	*(*int64)(unsafe.Add(a, uint32(l1))) = g
	m.StepsLeft = b
	return s
i:
	ad = *(*int32)(unsafe.Add(a, uint32(E)))
	ae = *(*int32)(unsafe.Add(a, uint32(ad+c)))
	F = ae
	goto j
}
func Fn6609(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var k uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j, x, aQ, n, Y, aR, d, c, Z, aS, aT, aU, aV, aW, aX, y int32
	var o, aa, aY, ab, ac, p, aZ, ad, ae, af, ag, z, A, B, C, D int32
	var a0, E, q, a1, F, G, a2, H, r, ah, a3, ai, aj, s, a4, ak int32
	var al, am, an, I, J, K, L, N, a5, O, t, a6, P, Q, ao, a7 int32
	var R, ap, a8, a9, ba, bb, e, aq, bc, bd, ar, u, as, be, S, l int32
	var at, v, g, au, av, w, aw, h, bf, f, T, bg, bh, ax, bi, bj int32
	var bk, bl, bm, bn, bo, bp, bq, br, bs, ay, bt, az, bu, bv, i, bw int32
	var aA, bx, aB, aC, by, aD, bz, bA, bB, U, bC, aE, aF, bD, bE, aG int32
	var bF, bG, aH, bH, bI, bJ, bK, V, bL, bM, aI, bN, bO, bP, aJ, bQ int32
	var bR, aK, bS, bT, aL, bU, bV, bW, bX, W, bY, bZ, aM, b0 int32
	var aN, aO, b1, aP, X, b2 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = a1, a6, bi, bk, bm, bo, bp, br, bt, bu, bz, bL, bN, bY, b0
	j = l2
	x = 0
	aQ = m.G0
	n = aQ - 16
	m.G0 = n
	m.StepsLeft = b - 1
	Y = Fn6607(m, l1, j)
	a = m.M
	b = m.StepsLeft
	if Y == x {
		U = x
		goto f
	}
	aR = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aN = *(*int64)(unsafe.Add(a, uint32(aR+24)))
	if aN&-4294967296 == -523986010112 {
		goto k
	}
	d = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	*(*uint32)(unsafe.Add(a, uint32(n)+12)) = uint32(aN)
	c = d + 440
	m.StepsLeft = b - 1
	Z = Fn1044(m, c)
	a = m.M
	b = m.StepsLeft
	if Z != 0 {
		goto l
	}
	aS = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if 0 < aS {
		goto g
	}
m:
	aV = *(*int32)(unsafe.Add(a, uint32(d)+548))
	if aV != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	a2 = Fn11036(m, d+464, 2147483647, -1)
	a = m.M
	b = m.StepsLeft
	if a2 != 0 {
		goto a
	}
	H = 0
	r = *(*int32)(unsafe.Add(a, uint32(c)))
	ah = r & 128
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ai = r & 15
	if ai == H {
		J = H
		K = H
		goto b
	}
	aj = m.G1
	s = aj + 52
	a4 = *(*int32)(unsafe.Add(a, uint32(s)+20))
	ak = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if a4 != ak&1073741823 {
		P = 63
		goto c
	}
	if r&3 != 1 {
		goto h
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if al == 0 {
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = al - 1
	Q = 0
o:
	if Q != 0 {
		goto p
	}
q:
	ao = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if ao != 0 {
		goto r
	}
	R = 0
s:
	ap = *(*int32)(unsafe.Add(a, uint32(j)+12))
	aO = *(*int64)(unsafe.Add(a, uint32(ap+24)))
	if aO&-4294967296 == -523986010112 {
		goto t
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(ap)))
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	b1 = *(*int64)(unsafe.Add(a, uint32(ba)+32))
	bb = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aO))+4))
	e = *(*int32)(unsafe.Add(a, uint32(l0)))
	aq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	bc = *(*int32)(unsafe.Add(a, uint32(e)))
	if uint32(bc) <= uint32(aq) {
		goto u
	}
v:
	bu = 4
	bv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+4))))
	i = bv + aq*40
	bw = 8637602
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i))), uint32(bw))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+4)), uint32(Y))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+8)), uint32(j))
	if R != 0 {
		goto w
	}
	aC = -1
x:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+28)), uint32(aC))
	atomic.StoreUint64((*uint64)(unsafe.Add(a, uint32(i)+16)), uint64(b1))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+24)), uint32(bb))
	by = 1114116
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(i)+32)), uint32(by))
	aD = 1
	bz = 8
	bA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	bB = bA + aD
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+8)), uint32(bB))
	U = aD
f:
	m.G0 = n + 16
	m.StepsLeft = b
	return U
i:
	aJ = 8530192
	bQ = m.G1
	bR = *(*int32)(unsafe.Add(a, uint32(bQ+40)))
	m.StepsLeft = b - 1
	aK = Fn927(m, bR)
	a = m.M
	b = m.StepsLeft
	bS = *(*int32)(unsafe.Add(a, _consts[22]))
	if bS < 0 {
		goto y
	}
	m.StepsLeft = b - 1
	bT = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aL = bT
z:
	bU = *(*int32)(unsafe.Add(a, _consts[23]))
	bV = *(*int32)(unsafe.Add(a, _consts[24]))
	bW = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	if bW == 0 {
		goto A
	}
	m.StepsLeft = b - 1
	bX = Fn1018(m, aJ)
	a = m.M
	b = m.StepsLeft
	W = 25925896
	m.StepsLeft = b - 1
	bY = Fn985(m, aJ, bX, 1, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, W)
	a = m.M
	b = m.StepsLeft
A:
	m.StepsLeft = b - 1
	bZ = Fn1018(m, aK)
	a = m.M
	b = m.StepsLeft
	aM = 25925896
	m.StepsLeft = b - 1
	b0 = Fn985(m, aK, bZ, 1, aM)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aM)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = bV
	*(*int32)(unsafe.Add(a, _consts[23])) = bU
	if base.B2i32(aL == 0) == 0 {
		goto B
	}
C:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
p:
	bP = m.G1
	*(*int32)(unsafe.Add(a, uint32(bP+40))) = Q
	goto i
D:
	bO = m.G1
	*(*int32)(unsafe.Add(a, uint32(bO+40))) = G
	goto i
l:
	bC = m.G1
	aE = 40
	*(*int32)(unsafe.Add(a, uint32(bC+aE))) = Z
	aF = 8530256
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD+aE)))
	m.StepsLeft = b - 1
	aG = Fn927(m, bE)
	a = m.M
	b = m.StepsLeft
	bF = *(*int32)(unsafe.Add(a, _consts[22]))
	if bF < 0 {
		goto E
	}
	m.StepsLeft = b - 1
	bG = Fn1027(m, 25925896)
	a = m.M
	b = m.StepsLeft
	aH = bG
F:
	bH = *(*int32)(unsafe.Add(a, _consts[23]))
	bI = *(*int32)(unsafe.Add(a, _consts[24]))
	bJ = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	if bJ == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	bK = Fn1018(m, aF)
	a = m.M
	b = m.StepsLeft
	V = 25925896
	m.StepsLeft = b - 1
	bL = Fn985(m, aF, bK, 1, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 58, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 32, V)
	a = m.M
	b = m.StepsLeft
G:
	m.StepsLeft = b - 1
	bM = Fn1018(m, aG)
	a = m.M
	b = m.StepsLeft
	aI = 25925896
	m.StepsLeft = b - 1
	bN = Fn985(m, aG, bM, 1, aI)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn976(m, 10, aI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[24])) = bI
	*(*int32)(unsafe.Add(a, _consts[23])) = bH
	if base.B2i32(aH == 0) == 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
k:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8620160
	base.Wasm_trap_unreachable()
	for {
	}
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	aT = Fn1039(m, d+464, c, 0)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		goto a
	}
	aU = *(*int32)(unsafe.Add(a, uint32(d)+536))
	if 0 < aU {
		goto g
	}
	goto m
n:
	m.StepsLeft = b - 1
	aW = Fn6605(m, d+512, n+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aX = Fn11036(m, d+464, 2147483647, -1)
	a = m.M
	b = m.StepsLeft
	if aX != 0 {
		goto a
	}
	y = 0
	o = *(*int32)(unsafe.Add(a, uint32(c)))
	aa = o & 128
	aY = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ab = o & 15
	if ab == y {
		A = y
		B = y
		goto d
	}
	ac = m.G1
	p = ac + 52
	aZ = *(*int32)(unsafe.Add(a, uint32(p)+20))
	ad = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if aZ != ad&1073741823 {
		F = 63
		goto e
	}
	if o&3 != 1 {
		goto j
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ae == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ae - 1
	G = 0
J:
	if G != 0 {
		goto D
	}
	if aW != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	U = x
	goto f
e:
	G = F
	goto J
d:
	C = d + 444
K:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)))
	a0 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(C))), base.Ui32(D), base.Ui32(A)))
	if D != a0 {
		goto K
	}
	E = 0
	if base.B2i32(ab == E)|base.B2i32(aa == E) == E {
		goto L
	}
M:
	q = 0
	if base.B2i32(aY == q)&base.B2i32(q <= D) != 0 {
		F = q
		goto e
	}
	a1 = base.AtomicNotify(m, C, int32(0), int32(1))
	F = q
	goto e
j:
	if aa != 0 {
		goto N
	}
O:
	af = ad << 1 & (o << 29) >> 31 & 2147483647
	ag = *(*int32)(unsafe.Add(a, uint32(c)+12))
	z = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ag))) = z
	if z == ac+124 {
		A = af
		B = p
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(z-4))) = ag
	A = af
	B = p
	goto d
N:
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = d + 456
	goto O
L:
	*(*int32)(unsafe.Add(a, uint32(B)+80)) = 0
	goto M
c:
	Q = P
	goto o
b:
	L = d + 444
P:
	k++
	if k&16383 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	N = *(*int32)(unsafe.Add(a, uint32(L)))
	a5 = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(L))), base.Ui32(N), base.Ui32(J)))
	if N != a5 {
		goto P
	}
	O = 0
	if base.B2i32(ai == O)|base.B2i32(ah == O) == O {
		goto Q
	}
R:
	t = 0
	if base.B2i32(a3 == t)&base.B2i32(t <= N) != 0 {
		P = t
		goto c
	}
	a6 = base.AtomicNotify(m, L, int32(0), int32(1))
	P = t
	goto c
h:
	if ah != 0 {
		goto S
	}
T:
	am = ak << 1 & (r << 29) >> 31 & 2147483647
	an = *(*int32)(unsafe.Add(a, uint32(c)+12))
	I = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(an))) = I
	if I == aj+124 {
		J = am
		K = s
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(I-4))) = an
	J = am
	K = s
	goto b
S:
	*(*int32)(unsafe.Add(a, uint32(s)+80)) = d + 456
	goto T
Q:
	*(*int32)(unsafe.Add(a, uint32(K)+80)) = 0
	goto R
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(ao)+8))
	R = a7 + 33
	goto s
u:
	bd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+8))))
	ar = bd + 1
	u = *(*int32)(unsafe.Add(a, uint32(e)))
	if u != 0 {
		goto U
	}
	S = 102
V:
	if uint32(S) < uint32(ar) {
		goto W
	}
	l = S
X:
	aP = base.I64_extend_i32_u(l) * 40
	if base.I32_wrap_i64(int64(uint64(aP)>>32)) != 0 {
		goto Y
	}
	at = base.I32_wrap_i64(aP)
Z:
	m.StepsLeft = b - 1
	v = Fn909(m, at)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto aa
	}
ab:
	if u != 0 {
		goto ac
	}
ad:
	bt = 4
	az = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+4))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(e)+4)), uint32(v))
	*(*int32)(unsafe.Add(a, uint32(e))) = l
	if az != 0 {
		goto ae
	}
af:
	goto v
U:
	as = 1
	be = base.I32_div_u_s(as<<(uint(0-base.I32_clz(u*80-as))%32), int32(40))
	S = be
	goto V
W:
	l = ar
	goto X
Y:
	at = -1
	goto Z
aa:
	g = v
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = X
	*(*int64)(unsafe.Add(a, uint32(g+16))) = X
	au = 0
	*(*int32)(unsafe.Add(a, uint32(g+8))) = au
	*(*int64)(unsafe.Add(a, uint32(g+24))) = X
	*(*int32)(unsafe.Add(a, uint32(g+32))) = au
	av = g + 40
	if av != v+l*40 {
		g = av
		goto ag
	}
	goto ab
ac:
	w = 0
	aw = u
ah:
	k++
	if k&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = w + v
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+4))))
	f = bf + w
	T = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+32))))
	if T&256 != 0 {
		goto ai
	}
	bh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)))))
	ax = bh
aj:
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h))), uint32(ax))
	bi = 4
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+4))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+4)), uint32(bj))
	bk = 8
	bl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+8))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+8)), uint32(bl))
	bm = 28
	bn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+28))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+28)), uint32(bn))
	bo = 16
	b2 = int64(atomic.LoadUint64((*uint64)(unsafe.Add(a, uint32(f)+16))))
	atomic.StoreUint64((*uint64)(unsafe.Add(a, uint32(h)+16)), uint64(b2))
	bp = 24
	bq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+24))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+24)), uint32(bq))
	br = 32
	bs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f)+32))))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(h)+32)), uint32(bs))
	ay = aw - 1
	if ay != 0 {
		w = w + 40
		aw = ay
		goto ah
	}
	goto ad
ak:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8613916
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	if 4784128 <= uint32(T) {
		goto ak
	}
	bg = *(*int32)(unsafe.Add(a, uint32(int32(uint32(T)>>16)*12)+uint32(_consts[53])))
	ax = bg
	goto aj
ae:
	m.StepsLeft = b - 1
	Fn1062(m, az)
	a = m.M
	b = m.StepsLeft
	goto af
w:
	aA = *(*int32)(unsafe.Add(a, uint32(j)+52))
	if aA != 0 {
		goto al
	}
	aB = 0
am:
	aC = R - aB
	goto x
al:
	bx = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aB = bx + 33
	goto am
E:
	aH = 0
	goto F
H:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto I
y:
	aL = 0
	goto z
B:
	m.StepsLeft = b - 1
	Fn1028(m, 25925896)
	a = m.M
	b = m.StepsLeft
	goto C
}
func Fn6689(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var f, ag, ah, q, ai, aj, r, s, t, ak, u, v, c, w, x, y int32
	var z, g, A, B, h, C, i, j, D, al, E, F, G, am, an, ao int32
	var H, ap, I, aq, ar, J, K, as, k, L, N, O, at, P, Q, R int32
	var au, S, T, d, U, V, W, X, l, Y, Z, n, aa, o, p, ab int32
	var av, ac, ad, ae, aw, ax, ay, az, af, aA, e int32
	f = 0
	ag = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ag) < 2 {
		e = f
		goto b
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ah == 0 {
		goto c
	}
	am = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	an = *(*int32)(unsafe.Add(a, uint32(am)))
	if an == 1 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	J = 32 - ar
	K = int32(1) << (uint(J) % 32)
	as = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if as != 0 {
		goto e
	}
	k = 0
f:
	if uint32(I+aq) < uint32(int32(uint32(k*3)>>2)) {
		goto a
	}
	L = 2
	if uint32(I) < uint32(int32(uint32(k)>>(uint(L)%32))) {
		goto g
	}
	N = K
h:
	O = 1
	m.StepsLeft = b - 1
	at = Fn5600(m, l0, N, O)
	a = m.M
	b = m.StepsLeft
	switch at - O {
	case 0:
		goto i
	case 1:
		e = f
		goto b
	default:
	}
a:
	aw = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(aw))) = ax
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	az = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = az
	af = 1
	aA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = aA + af
	e = af
b:
	m.StepsLeft = b
	return e
c:
	q = 1
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	m.StepsLeft = b - 1
	aj = Fn5600(m, l0, q<<(uint(32-ai)%32), q)
	a = m.M
	b = m.StepsLeft
	if aj == 2 {
		e = f
		goto b
	}
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	s = 32 - r
	t = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ak = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	u = int32(uint32(ak) >> (uint(r) % 32))
	v = 2
	c = t + u<<(uint(v)%32)
	w = *(*int32)(unsafe.Add(a, uint32(c)))
	if uint32(w) < uint32(v) {
		goto j
	}
	y = -1
	z = c
	g = 1
	A = u
	B = w
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h = 1
	*(*int32)(unsafe.Add(a, uint32(z))) = B | h
	C = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	i = (g + A) & int32(int64(y<<(uint(s)%32))^int64(y))
	j = C + i<<2
	D = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(h) < uint32(D) {
		z = j
		g = g + h
		A = i
		B = D
		goto k
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	E = 2
	F = j
	G = C + int32(1)<<(uint(32-al)%32)<<(uint(E)%32) + i<<(uint(E)%32)
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	goto a
j:
	if t != 0 {
		goto m
	}
	x = 0
n:
	F = c
	G = c + x<<2
	goto l
m:
	x = int32(1) << (uint(s) % 32)
	goto n
d:
	ao = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = ao - H
	ap = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ap | H
	goto a
e:
	k = K
	goto f
i:
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	Q = 32 - P
	R = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	S = int32(uint32(au) >> (uint(P) % 32))
	T = 2
	d = R + S<<(uint(T)%32)
	U = *(*int32)(unsafe.Add(a, uint32(d)))
	if uint32(U) < uint32(T) {
		goto o
	}
	W = -1
	X = d
	l = 1
	Y = S
	Z = U
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = 1
	*(*int32)(unsafe.Add(a, uint32(X))) = Z | n
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o = (l + Y) & int32(int64(W<<(uint(Q)%32))^int64(W))
	p = aa + o<<2
	ab = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(n) < uint32(ab) {
		X = p
		l = l + n
		Y = o
		Z = ab
		goto p
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	ac = 2
	ad = p
	ae = aa + int32(1)<<(uint(32-av)%32)<<(uint(ac)%32) + o<<(uint(ac)%32)
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ad
	*(*int32)(unsafe.Add(a, uint32(l1))) = ae
	goto a
g:
	N = L << (uint(J) % 32)
	goto h
o:
	if R != 0 {
		goto r
	}
	V = 0
s:
	ad = d
	ae = d + V<<2
	goto q
r:
	V = int32(1) << (uint(Q) % 32)
	goto s
}
func Fn6694(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, c, ap, v, aq, ar, as, at, au, av, K, L, w, N, k, O int32
	var aw, n, ax, h, x, P, Q, ay, f, R, i, j, S, T, U, az int32
	var aA, V, y, aB, aC, aD, W, X, Y, Z, aE, aa, aF, aG, aH, s int32
	var aI, aJ, aK, ab, ac, z, aL, t, aM, aN, d, ad, aO, A, o, aP int32
	var ae, aQ, aR, aS, aT, aU, aV, B, aW, aX, aY, af, aZ, a0, a1, a2 int32
	var a3, a4, a5, ag, a6, a7, a8, a9, ba, bb, bc, bd, be, ah, bf, C int32
	var ai, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, aj, D, ak, bq, br int32
	var al, am, bs, bt, an, bu, bv, p, bw, l, g, u, bx, E, by, bz int32
	var bA, bB, bC, bD, bE, bF, bG, bH, F, G, bI, q, bJ, bK, r, bL int32
	var bM, bN, bO, H, I, J, ao int32
	e = m.G0
	c = e + -64
	m.G0 = c
	ap = *(*int32)(unsafe.Add(a, uint32(l1)))
	v = *(*int32)(unsafe.Add(a, uint32(ap+56)))
	aq = *(*int32)(unsafe.Add(a, uint32(v)+776))
	if aq == 0 {
		goto o
	}
	ao = 1
p:
	m.G0 = c - -64
	m.StepsLeft = b
	return ao
o:
	ar = *(*int32)(unsafe.Add(a, uint32(v)+656))
	if ar != 0 {
		goto q
	}
	m.StepsLeft = b - 1
	as = Fn6632(m, l0, l1, 82, 1)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto r
	}
	au = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(au+56)))
	K = av
s:
	L = *(*int32)(unsafe.Add(a, uint32(K)+660))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = L
	w = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = w
	N = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -44
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = N
	if L == 0 {
		goto t
	}
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = k
	O = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(O)
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1
	aw = 25514952
	n = e + -32
	ax = m.G0
	h = ax - 16
	m.G0 = h
	x = *(*int32)(unsafe.Add(a, uint32(n)+12))
	P = int32(*(*uint8)(unsafe.Add(a, uint32(n)+8)))
	if P == O {
		goto u
	}
	f = P
v:
	switch f {
	case 0, 9, 10, 11:
		goto w
	case 1:
		goto x
	case 2, 3, 4:
		i = 0
		j = f
		goto a
	case 5, 6, 7:
		goto y
	default:
	case 13, 14, 15:
		goto z
	case 17, 18, 19:
		goto A
	case 21, 22, 23:
		goto B
	case 25, 26, 27:
		R = f
		goto g
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
e:
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	ao = J
	goto p
q:
	K = v
	goto s
r:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -44
	H = l0 + 12
	I = at
	J = 0
	goto e
t:
	H = w
	I = N
	J = 0
	goto e
C:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = z
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = w
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e + -56
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aL
	if z == 0 {
		r = k
		goto d
	}
	t = e + -48
	aM = 25514976
	aN = m.G0
	d = aN - 48
	m.G0 = d
	ad = 1
	aO = *(*int32)(unsafe.Add(a, _consts[54]))
	if aO == 0 {
		C = ad
		goto h
	}
	A = d + 44
	o = aM
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d + 36
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = aP
	ae = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = ae
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ae
	m.StepsLeft = b - 1
	aQ = Fn1091(m, l0, d+12, A)
	a = m.M
	b = m.StepsLeft
	if aQ != 0 {
		goto E
	}
F:
	a6 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a7 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(a6))) = a7
G:
	C = 0
h:
	m.G0 = d + 48
	if C == 0 {
		r = k
		goto d
	}
	ai = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ai != 0 {
		goto H
	}
I:
	aj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	D = *(*int32)(unsafe.Add(a, uint32(aj)))
	ak = *(*int32)(unsafe.Add(a, uint32(D)+8))
	if ak&16384 == 0 {
		goto J
	}
	an = aj
K:
	bu = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = an
	bv = *(*int32)(unsafe.Add(a, uint32(bu+56)))
	p = bv + 776
	bw = m.G0
	l = bw - 16
	m.G0 = l
	g = *(*int32)(unsafe.Add(a, uint32(p)))
	if g == 0 {
		goto c
	}
	u = g & -1048576
	bx = *(*int32)(unsafe.Add(a, uint32(u)))
	if bx != 0 {
		goto c
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)+32))
	by = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if by == 0 {
		goto c
	}
	bz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(g)>>6)&16380-192)))))
	if int32(uint32(bz)>>(uint(int32(uint32(g)>>3))%32))&1 != 0 {
		goto c
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if bA == 1 {
		goto L
	}
M:
	bF = *(*int32)(unsafe.Add(a, uint32(E)+4))
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	bH = *(*int32)(unsafe.Add(a, uint32(bG<<2)+uint32(_consts[11])))
	m.StepsLeft = b - 1
	Fn3508(m, bF, g, bH)
	a = m.M
	b = m.StepsLeft
c:
	F = *(*int32)(unsafe.Add(a, uint32(e+-32)))
	*(*int32)(unsafe.Add(a, uint32(p))) = F
	if F == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(F&-1048576)))
	if G == 0 {
		goto i
	}
	if g != 0 {
		goto N
	}
O:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = p
	m.StepsLeft = b - 1
	Fn1422(m, G, G+128, l+8, 20)
	a = m.M
	b = m.StepsLeft
b:
	m.G0 = l + 16
	r = 1
d:
	bL = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(bL))) = bM
	bN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	bO = *(*int32)(unsafe.Add(a, uint32(c)+24))
	H = bN
	I = bO
	J = r
	goto e
a:
	S = 0
	T = *(*int32)(unsafe.Add(a, _consts[55]))
	if T == S {
		y = S
		goto j
	}
	U = 0
	az = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if az == U {
		y = U
		goto j
	}
	aA = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aA&128 != 0 {
		goto P
	}
	V = 1
Q:
	y = V
j:
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aC = *(*int32)(unsafe.Add(a, uint32(e+-36)))
	aD = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	W = Fn5881(m, l0, aw, aB, aC, i, aD)
	a = m.M
	b = m.StepsLeft
	X = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = X
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = W
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Y
	if W != 0 {
		goto R
	}
	ab = Y
	ac = X
	z = k
S:
	*(*int32)(unsafe.Add(a, uint32(ac))) = ab
	m.G0 = h + 16
	goto C
y:
	i = 2
	j = f
	goto a
g:
	i = 16
	j = R
	goto a
u:
	Q = int32(*(*uint8)(unsafe.Add(a, _consts[57])))
	if 16 < uint32(Q) {
		R = 25
		goto g
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(Q)+uint32(_consts[14]))))
	f = ay
	goto v
B:
	i = 12
	j = f
	goto a
A:
	i = 8
	j = f
	goto a
x:
	i = 7
	j = f
	goto a
z:
	i = 6
	j = f
	goto a
w:
	i = 4
	j = f
	goto a
P:
	V = 2
	goto Q
R:
	Z = 1
	aE = *(*int32)(unsafe.Add(a, uint32(n)))
	if aE != 0 {
		s = Z
		goto f
	}
	aa = *(*int32)(unsafe.Add(a, _consts[55]))
	if aa == 0 {
		goto k
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aa)+24))
	if aF == 0 {
		goto k
	}
	aG = int32(*(*uint8)(unsafe.Add(a, _consts[56])))
	if aG&16 == 0 {
		s = Z
		goto f
	}
k:
	if x == 0 {
		goto T
	}
	aH = *(*int32)(unsafe.Add(a, uint32(x)+4))
	s = aH & 1
f:
	m.StepsLeft = b - 1
	aI = Fn1633(m, l0, (j+y)&255, s, h+12, x)
	a = m.M
	b = m.StepsLeft
	aJ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	aK = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ab = aK
	ac = aJ
	z = aI
	goto S
T:
	s = 0
	goto f
U:
	C = ad
	goto h
l:
	ah = o + 20
	bf = *(*int32)(unsafe.Add(a, uint32(ah)))
	if bf != 0 {
		o = ah
		goto D
	}
	goto U
V:
	a8 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = a8
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = base.I64_extend_i32_u(ag) | -498216206336
	a9 = int32(*(*uint16)(unsafe.Add(a, uint32(o+14))))
	m.StepsLeft = b - 1
	ba = Fn6838(m, l0, t, A, d+24, a9&64511)
	a = m.M
	b = m.StepsLeft
	bb = *(*int32)(unsafe.Add(a, uint32(d)+16))
	bc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(bb))) = bc
	bd = *(*int32)(unsafe.Add(a, uint32(d)+36))
	be = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(bd))) = be
	if ba != 0 {
		goto l
	}
	goto G
E:
	aR = *(*int32)(unsafe.Add(a, uint32(t)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	aU = *(*int32)(unsafe.Add(a, uint32(aT)))
	aV = *(*int32)(unsafe.Add(a, uint32(aU+4)))
	B = *(*int32)(unsafe.Add(a, uint32(d)+44))
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+45)))
	if aX == 0 {
		goto W
	}
X:
	if aV&-33554432 != -1610612736 {
		goto m
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+uint32(_consts[8])))
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+184))
	if B != a3 {
		goto m
	}
n:
	a4 = *(*int32)(unsafe.Add(a, uint32(d)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(a4))) = a5
	goto l
m:
	m.StepsLeft = b - 1
	ag = Fn1092(m, l0, o, A)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		goto V
	}
	goto F
W:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	af = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[8])))
	aZ = *(*int32)(unsafe.Add(a, uint32(af)+1832))
	if B == aZ {
		goto n
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(af)+1900))
	if B == a0 {
		goto n
	}
	goto X
H:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 + 48
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bg
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+uint32(_consts[58])))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = e + -12
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bj | 4
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(ai) | -489626271744
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = n
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = bk
	m.StepsLeft = b - 1
	bl = Fn6838(m, l0, t, e+-4, e+-24, 2)
	a = m.M
	b = m.StepsLeft
	bm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	bn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(bm))) = bn
	bo = *(*int32)(unsafe.Add(a, uint32(c)+52))
	bp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(bo))) = bp
	if bl == 0 {
		r = k
		goto d
	}
	goto I
J:
	bq = *(*int32)(unsafe.Add(a, uint32(D)))
	br = *(*int32)(unsafe.Add(a, uint32(bq)+8))
	al = *(*int32)(unsafe.Add(a, uint32(D)+4))
	am = 31
	m.StepsLeft = b - 1
	bs = Fn5878(m, l0, t, ak|16384, br, int32(uint32(al)>>6)&(al<<27>>(uint(am)%32))&am)
	a = m.M
	b = m.StepsLeft
	if bs == 0 {
		r = k
		goto d
	}
	bt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	an = bt
	goto K
L:
	bB = *(*int32)(unsafe.Add(a, uint32(u)+4))
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+68))
	bD = m.G1
	bE = *(*int32)(unsafe.Add(a, uint32(bD+172)))
	if bC != bE {
		goto c
	}
	goto M
i:
	if g == 0 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if q == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = p
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if bJ != 1 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(a, uint32(q)+156))
	if p == bK {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1413(m, q+128, l+12)
	a = m.M
	b = m.StepsLeft
	goto b
N:
	bI = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if bI != 0 {
		goto b
	}
	goto O
Y:
	*(*int32)(unsafe.Add(a, uint32(q)+156)) = 0
	goto b
}
func Fn6913(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, c, Z, aa, ab, ac, s, ad, ae, af, ag, ah, t, ai, aj, u int32
	var v, ak, d, al, k, l, w, e, f, x, am, y, i, z, an, n int32
	var A, ao, B, C, D, ap, o, E, aq, F, G, ar, as, at, au, av int32
	var p, g, H, h, I, aw, J, j, K, ax, q, L, ay, N, O, P int32
	var az, r, Q, aA, R, S, aB, aC, aD, aE, aF, T, aG, aH, aI, U int32
	var aJ, aK, V, W, X, aL, aM, aN, aO int32
	var aP, aQ, aR int64
	Y = m.G0
	c = Y - 48
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l2)+76))
	if uint32(l4) < uint32(Z) {
		goto c
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c:
	aa = *(*int32)(unsafe.Add(a, uint32(l2)+84))
	if uint32(aa) <= uint32(l4) {
		goto d
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l2)+80))
	ac = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	s = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ad
	ae = int32(*(*uint16)(unsafe.Add(a, uint32(ab+l4*20)+16)))
	if ae != 0 {
		goto e
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	aj = *(*int32)(unsafe.Add(a, uint32(l3)+32))
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = aj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 24
	u = 36
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + u
	v = ac + l4*u
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	m.StepsLeft = b - 1
	d = Fn3396(m, l0, 28)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto g
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+32))
	l = *(*int32)(unsafe.Add(a, uint32(c)+44))
	w = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d))), uint32(w))
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 3
	if l == w {
		goto a
	}
	e = *(*int32)(unsafe.Add(a, uint32(l&-1048576)))
	if e == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + 8
	f = e + 128
	x = c + 12
	am = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if am != 1 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(x)))
	i = *(*int32)(unsafe.Add(a, uint32(e)+256))
	z = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if z != 0 {
		goto h
	}
i:
	D = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if D != 0 {
		goto j
	}
k:
	ar = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if ar != 0 {
		goto l
	}
m:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	at = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = at
	au = *(*int32)(unsafe.Add(a, uint32(f)+12))
	av = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if uint32(au) < uint32(av) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, e, 20)
	a = m.M
	b = m.StepsLeft
a:
	p = v + 4
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = k
	if k == 0 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(k&-1048576)))
	if g == 0 {
		goto b
	}
	H = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d + H
	h = g + 128
	I = c + H
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if aw != 1 {
		goto b
	}
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	j = *(*int32)(unsafe.Add(a, uint32(g)+256))
	K = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if K != 0 {
		goto n
	}
o:
	P = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if P != 0 {
		goto p
	}
q:
	aB = *(*int32)(unsafe.Add(a, uint32(h)+28))
	if aB != 0 {
		goto r
	}
s:
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = 0
	aD = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aD
	aE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	aF = *(*int32)(unsafe.Add(a, uint32(h)+24))
	if uint32(aE) < uint32(aF) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 20)
	a = m.M
	b = m.StepsLeft
b:
	aP = *(*int64)(unsafe.Add(a, uint32(p)+16))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aP
	aQ = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aQ
	aR = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aR
	T = 0
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = T
	*(*int64)(unsafe.Add(a, uint32(d)+44)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ak
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 16
	aG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aG
	m.StepsLeft = b - 1
	aH = Fn6912(m, l0, l1, l2, l3, c+20, l4)
	a = m.M
	b = m.StepsLeft
	aI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if aH != 0 {
		goto t
	}
	U = T
u:
	aJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	V = aJ
	W = U
	X = aK
v:
	*(*int32)(unsafe.Add(a, uint32(X))) = V
	aL = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(aL))) = aM
	aN = *(*int32)(unsafe.Add(a, uint32(c)+36))
	aO = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(aN))) = aO
	m.G0 = c + 48
	m.StepsLeft = b
	return W
e:
	af = *(*int32)(unsafe.Add(a, uint32(l3)+16))
	ag = *(*int32)(unsafe.Add(a, uint32(l3)+36))
	ah = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	if ah == 1 {
		goto w
	}
	t = af + (l4-ag)<<2
x:
	ai = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = ai
	goto f
w:
	t = l3 + 12
	goto x
g:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = c + 12
	V = al
	W = 0
	X = l0 + 16
	goto v
y:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h:
	an = *(*int32)(unsafe.Add(a, uint32(i)+8))
	n = an
	A = z << 2
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(n)))
	if uint32(y-ao) <= 1048575 {
		goto a
	}
	B = 4
	C = A - B
	if C != 0 {
		n = n + B
		A = C
		goto z
	}
	goto i
j:
	ap = *(*int32)(unsafe.Add(a, uint32(i)+80))
	o = ap
	E = D << 2
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	if uint32(y-aq) <= 1048575 {
		goto a
	}
	F = 4
	G = E - F
	if G != 0 {
		o = o + F
		E = G
		goto A
	}
	goto k
l:
	m.StepsLeft = b - 1
	as = Fn1535(m, f, e+156)
	a = m.M
	b = m.StepsLeft
	if as == 0 {
		goto y
	}
	goto m
B:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
n:
	ax = *(*int32)(unsafe.Add(a, uint32(j)+8))
	q = ax
	L = K << 2
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(q)))
	if uint32(J-ay) <= 1048575 {
		goto b
	}
	N = 4
	O = L - N
	if O != 0 {
		q = q + N
		L = O
		goto C
	}
	goto o
p:
	az = *(*int32)(unsafe.Add(a, uint32(j)+80))
	r = az
	Q = P << 2
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(r)))
	if uint32(J-aA) <= 1048575 {
		goto b
	}
	R = 4
	S = Q - R
	if S != 0 {
		r = r + R
		Q = S
		goto D
	}
	goto q
r:
	m.StepsLeft = b - 1
	aC = Fn1535(m, h, g+156)
	a = m.M
	b = m.StepsLeft
	if aC == 0 {
		goto B
	}
	goto s
t:
	U = aI
	goto u
}
func Fn6953(m *base.Module, l0 int32, l1 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var B, c, C, f, D, E, j, F, k, t, l, G, n, u, o, H int32
	var I, J, K, L, e, g, v, N, O, P, Q, R, S, T, U, V int32
	var p, W, w, X, b, q, r, Y, x, y, Z, aa, z, ab, ac, ad int32
	var ae, af, ag, ah, h, A, ai, aj, ak, al int32
	var am, i, an, s, ao int64
	_ = E
	B = m.G0
	c = B - 32
	m.G0 = c
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c))) = l0 + 52
	C = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = C
	f = c + 8
	m.StepsLeft = d - 1
	D = Fn6741(m, l0, f)
	a = m.M
	d = m.StepsLeft
	if D == 0 {
		m.StepsLeft = d - 1
		E = Fn6741(m, l0, f)
		a = m.M
		d = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	j = l0 + 1104
	F = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if j == F {
		*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
		k = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = k + 3936
		t = *(*int32)(unsafe.Add(a, uint32(k)+3940))
		*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = t
		*(*int32)(unsafe.Add(a, uint32(t))) = j
		*(*int32)(unsafe.Add(a, uint32(k)+3940)) = j
	} else {
	}
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	l = l0 + 1128
	G = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if l == G {
		*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
		n = *(*int32)(unsafe.Add(a, uint32(l0)+112))
		*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = n + 3816
		u = *(*int32)(unsafe.Add(a, uint32(n)+3820))
		*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = u
		*(*int32)(unsafe.Add(a, uint32(u))) = l
		*(*int32)(unsafe.Add(a, uint32(n)+3820)) = l
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	H = *(*int32)(unsafe.Add(a, uint32(o)))
	I = *(*int32)(unsafe.Add(a, uint32(H)))
	J = *(*int32)(unsafe.Add(a, uint32(I)))
	if J == 25377408 {
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
		K = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = K
		L = m.G0
		e = L - 16
		m.G0 = e
		g = c + 28
		v = *(*int32)(unsafe.Add(a, uint32(g)))
		N = *(*int32)(unsafe.Add(a, uint32(v+32)))
		if N == 0 {
			p = 1
		} else {
			O = *(*int32)(unsafe.Add(a, _consts[59]))
			if O != 0 {
				m.StepsLeft = d - 1
				P = Fn6950(m, l0, g, 25516880, 1)
				a = m.M
				d = m.StepsLeft
				p = P
			} else {
				*(*int64)(unsafe.Add(a, uint32(v+32))) = -541165879296
				Q = *(*int32)(unsafe.Add(a, uint32(g)))
				am = *(*int64)(unsafe.Add(a, uint32(Q+48)))
				R = *(*int32)(unsafe.Add(a, uint32(l0)+52))
				*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
				*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
				*(*int32)(unsafe.Add(a, uint32(e)+4)) = R
				*(*int64)(unsafe.Add(a, uint32(e)+8)) = am
				S = *(*int32)(unsafe.Add(a, uint32(g)))
				m.StepsLeft = d - 1
				T = Fn1743(m, S, l0, e+8, f)
				a = m.M
				d = m.StepsLeft
				U = *(*int32)(unsafe.Add(a, uint32(e)))
				V = *(*int32)(unsafe.Add(a, uint32(e)+4))
				*(*int32)(unsafe.Add(a, uint32(U))) = V
				p = T
			}
		}
		m.G0 = e + 16
		A = p
	} else {
		*(*int32)(unsafe.Add(a, uint32(c)+28)) = o
		*(*int32)(unsafe.Add(a, uint32(c)+20)) = l0 + 12
		W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 20
		*(*int32)(unsafe.Add(a, uint32(c)+24)) = W
		w = c + 28
		X = m.G0
		b = X - 96
		m.G0 = b
		q = 1
		r = *(*int32)(unsafe.Add(a, uint32(w)))
		i = *(*int64)(unsafe.Add(a, uint32(r+16)))
		if base.I32_wrap_i64(i)&q != 0 {
			h = q
		} else {
			if base.B2i32(i&8 == 0) == 0 {
				if i&16 != 0 {
					h = q
				} else {
					*(*int64)(unsafe.Add(a, uint32(r+16))) = i&4294967278 | -541165879280
					m.StepsLeft = d - 1
					Y = Fn1950(m, l0, w, f, 2, 25355320)
					a = m.M
					d = m.StepsLeft
					h = Y
				}
			} else {
				x = 32
				an = *(*int64)(unsafe.Add(a, uint32(r+x)))
				y = l0 + 52
				*(*int32)(unsafe.Add(a, uint32(b)+24)) = y
				*(*int64)(unsafe.Add(a, uint32(b)+32)) = an
				Z = *(*int32)(unsafe.Add(a, uint32(l0)+52))
				*(*int32)(unsafe.Add(a, uint32(b)+28)) = Z
				*(*int32)(unsafe.Add(a, uint32(b)+8)) = y
				s = -523986010112
				*(*int64)(unsafe.Add(a, uint32(b)+16)) = s
				*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 8
				*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
				aa = *(*int32)(unsafe.Add(a, uint32(l0)+56))
				*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 60
				*(*int64)(unsafe.Add(a, uint32(b)+80)) = s
				*(*int64)(unsafe.Add(a, uint32(b)+72)) = s
				*(*int32)(unsafe.Add(a, uint32(b)+56)) = 25362028
				*(*int32)(unsafe.Add(a, uint32(b)+60)) = l0 + 56
				z = 0
				*(*uint8)(unsafe.Add(a, uint32(b)+48)) = uint8(z)
				*(*int32)(unsafe.Add(a, uint32(b)+44)) = 1
				*(*int32)(unsafe.Add(a, uint32(b)+40)) = b + 88
				*(*int32)(unsafe.Add(a, uint32(b)+64)) = aa
				ao = *(*int64)(unsafe.Add(a, uint32(f)))
				*(*int64)(unsafe.Add(a, uint32(b)+88)) = ao
				m.StepsLeft = d - 1
				ab = Fn5157(m, l0, b+x, 8637704, b+40, b+16, z)
				a = m.M
				d = m.StepsLeft
				ac = *(*int32)(unsafe.Add(a, uint32(b)+60))
				ad = *(*int32)(unsafe.Add(a, uint32(b)+64))
				*(*int32)(unsafe.Add(a, uint32(ac))) = ad
				ae = *(*int32)(unsafe.Add(a, uint32(b)+8))
				af = *(*int32)(unsafe.Add(a, uint32(b)+12))
				*(*int32)(unsafe.Add(a, uint32(ae))) = af
				ag = *(*int32)(unsafe.Add(a, uint32(b)+24))
				ah = *(*int32)(unsafe.Add(a, uint32(b)+28))
				*(*int32)(unsafe.Add(a, uint32(ag))) = ah
				h = ab
			}
		}
		m.G0 = b + 96
		A = h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	aj = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(ai))) = aj
	ak = *(*int32)(unsafe.Add(a, uint32(c)))
	al = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	m.G0 = c + 32
	m.StepsLeft = d
	return A
}
func Fn6957(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var s, e, b, f, Q, R, S, T, U, j, t, u, V, k, W, v int32
	var l, w, g, x, y, z, X, A, Y, Z, n, aa, ab, B, h, ac int32
	var C, D, ad, E, o, F, ae, G, af, ag, H, ah, p, ai, aj, I int32
	var ak, al, J, i, K, q, L, am, d, an, ao, N, r, O, ap int32
	var P, aq int64
	_ = ao
	s = 0
	e = m.G0
	b = e + -64
	m.G0 = b
	f = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+968))
	if base.B2i32(f == s)|base.B2i32(R&-2 == 2) != 0 {
		goto d
	}
	S = *(*int32)(unsafe.Add(a, uint32(f)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	j = *(*int32)(unsafe.Add(a, uint32(U)))
	if j == 0 {
		goto d
	}
	t = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	if t == 0 {
		K = s
		goto e
	}
	u = *(*int32)(unsafe.Add(a, uint32(t)))
	if j != u {
		K = u
		goto e
	}
d:
	P = *(*int64)(unsafe.Add(a, uint32(f+48)))
	if P&-4294967296 == -523986010112 {
		i = 1
		goto a
	}
	aq = int64(*(*uint32)(unsafe.Add(a, uint32(f+60))))
	if aq<<32 != -523986010112 {
		goto f
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(P)))))
	switch V {
	case 0:
		k = 8402578
		goto b
	default:
	case 2:
		goto g
	case 4:
		goto h
	}
f:
	W = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = e + -20
	v = 0
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25516972
	*(*int64)(unsafe.Add(a, uint32(b)+52)) = 4
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = W
	m.StepsLeft = c - 1
	l = Fn6958(m, l0, l1, e+-12, v, e+-28)
	a = m.M
	c = m.StepsLeft
	if l != 0 {
		goto c
	}
	w = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if w == 0 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(b)+52))
	x = w << 2
	y = 4
	z = x - y
	if z&y == 0 {
		goto i
	}
	B = g
j:
	if z == 0 {
		goto c
	}
	h = B
k:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ac = *(*int32)(unsafe.Add(a, uint32(h)))
	C = 48
	D = ac + C
	ad = *(*int32)(unsafe.Add(a, uint32(D)))
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(ad))) = uint8(E)
	o = *(*int32)(unsafe.Add(a, uint32(D)))
	F = 0
	*(*int32)(unsafe.Add(a, uint32(o)+4)) = F
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(o)+1)))
	G = 253
	af = ae & G
	*(*uint8)(unsafe.Add(a, uint32(o)+1)) = uint8(af)
	ag = *(*int32)(unsafe.Add(a, uint32(h+4)))
	H = ag + C
	ah = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*uint8)(unsafe.Add(a, uint32(ah))) = uint8(E)
	p = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*int32)(unsafe.Add(a, uint32(p)+4)) = F
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(p)+1)))
	aj = ai & G
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(aj)
	I = h + 8
	if I != g+x {
		h = I
		goto k
	}
c:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = 25516972
	ak = *(*int32)(unsafe.Add(a, uint32(b)+44))
	al = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	J = *(*int32)(unsafe.Add(a, uint32(b)+52))
	if J == 4 {
		i = l
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, J)
	a = m.M
	c = m.StepsLeft
	i = l
a:
	m.G0 = b - -64
	m.StepsLeft = c
	return i
e:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = q
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = j
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = K
	L = e + -48
	am = m.G0
	d = am - 32
	m.G0 = d
	an = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, _consts[60])), base.Ui32(q), base.Ui32(int32(1))))
	if an == q {
		goto l
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8598557
	base.Wasm_trap_unreachable()
	for {
	}
b:
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	m.StepsLeft = c - 1
	Fn11038(m, l0, 655, b, 3)
	a = m.M
	c = m.StepsLeft
	i = 0
	goto a
h:
	k = 8492814
	goto b
g:
	k = 8495187
	goto b
i:
	X = *(*int32)(unsafe.Add(a, uint32(g)))
	A = X + 48
	Y = *(*int32)(unsafe.Add(a, uint32(A)))
	Z = 1
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(Z)
	n = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(n)+1)))
	ab = aa & 253
	*(*uint8)(unsafe.Add(a, uint32(n)+1)) = uint8(ab)
	B = g + 4
	goto j
m:
	*(*int32)(unsafe.Add(a, _consts[7])) = 25958560
	base.Wasm_trap_unreachable()
	for {
	}
n:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623262
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25958560
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25355336
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 1024
	m.StepsLeft = c - 1
	ao = Fn10906(m, d+16, 8532912, L)
	a = m.M
	c = m.StepsLeft
	N = 1023
	r = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(N) <= uint32(r) {
		goto o
	}
	O = r
p:
	ap = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[61]))) = uint8(ap)
	if 1024 <= uint32(r) {
		goto n
	}
	m.G0 = d + 32
	goto m
o:
	O = N
	goto p
}
func Fn6981(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var W, a7, c, i, X, a8, Y, Z, aa, h, ab, ac, ad, ae, q, af int32
	var ag, d, ah, ai, j, aj, ak, a9, ba, bb, al, bc, bd, be, bf, am int32
	var z, bg, k, an, ao, r, ap, s, A, aq, ar, B, bh, as, at, au int32
	var av, t, C, D, bi, aw, ax, ay, az, l, E, bj, bk, bl, bm, aA int32
	var F, G, aB, aC, aD, H, I, aE, aF, u, bn, aG, aH, aI, aJ, e int32
	var aK, aL, n, aM, aN, bo, bp, bq, aO, br, bs, bt, bu, aP, J, bv int32
	var o, aQ, aR, v, aS, w, K, aT, aU, L, bw, aV, aW, aX, aY, x int32
	var N, O, bx, aZ, a0, a1, a2, p, P, by, bz, Q, R, bA, f, S int32
	var bB, bC, g, T, bD int32
	var bE, bF, a3, bG, a4, bH, bI, bJ, bK, U, bL, y, a5, bM, a6, bN int64
	var bO, bP, V int64
	W = 0
	a7 = m.G0
	c = a7 - 32
	m.G0 = c
	i = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(l2)))
	if X != 0 {
		goto r
	}
	h = -2
s:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if ab == 0 {
		goto t
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	ad = int32(uint32(h) >> (uint(ac) % 32))
	ae = 2
	q = ab + ad<<(uint(ae)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = q
	af = q + int32(1)<<(uint(32-ac)%32)<<(uint(ae)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = af
	ag = *(*int32)(unsafe.Add(a, uint32(q)))
	if ag == 0 {
		goto u
	}
	if ag&-2 != h {
		goto c
	}
	d = *(*int32)(unsafe.Add(a, uint32(af)))
	ah = *(*int32)(unsafe.Add(a, uint32(l2)))
	if d != ah {
		goto v
	}
w:
	bJ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	V = bJ
f:
	*(*int64)(unsafe.Add(a, uint32(l0))) = V
	R = h
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = R
	m.G0 = c + 32
	m.StepsLeft = b
	return
x:
	bC = m.G0
	g = bC - 1056
	m.G0 = g
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 8524949
	T = g + 32
	m.StepsLeft = b - 1
	Fn3720(m, T, 8452071, g+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(g))) = T
	bD = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	Fn973(m, bD, 8631474, g)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = T
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bA = m.G0
	f = bA - 1056
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 8524949
	S = f + 32
	m.StepsLeft = b - 1
	Fn3720(m, S, 8452071, f+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(f))) = S
	bB = *(*int32)(unsafe.Add(a, _consts[39]))
	m.StepsLeft = b - 1
	Fn973(m, bB, 8631474, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[7])) = S
	base.Wasm_trap_unreachable()
	for {
	}
r:
	m.StepsLeft = b - 1
	a8 = Fn1423(m, X, c+24)
	a = m.M
	b = m.StepsLeft
	if a8 == 0 {
		goto z
	}
	Y = -2
	bE = *(*int64)(unsafe.Add(a, uint32(c)+24))
	Z = base.I32_wrap_i64(bE) * -1640531527
	if uint32(Z) <= 1 {
		goto A
	}
	aa = Z & Y
B:
	h = aa
	goto s
z:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	R = W
	goto g
A:
	aa = Y
	goto B
t:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	R = h
	goto g
u:
	bF = *(*int64)(unsafe.Add(a, uint32(c)+8))
	V = bF
	goto f
c:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	bm = 0
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(bm)
	aA = -1
	bK = *(*int64)(unsafe.Add(a, uint32(c)))
	F = q
	G = 1
	aB = ad
	aC = W
	U = bK
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC != 0 {
		H = c
		y = U
		I = 1
		goto h
	}
	aD = *(*int32)(unsafe.Add(a, uint32(F)))
	if aD == 1 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(F))) = aD | 1
	H = c + 8
	y = U
	I = 0
h:
	aE = *(*int32)(unsafe.Add(a, uint32(i)+8))
	aF = (G + aB) & int32(int64(aA<<(uint(32-bl)%32))^int64(aA))
	u = aE + aF<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = u
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if aE != 0 {
		goto E
	}
	aG = 0
F:
	aH = u + aG<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aH
	aI = *(*int32)(unsafe.Add(a, uint32(u)))
	if aI == 0 {
		Q = H
		goto d
	}
	if aI&-2 != h {
		goto e
	}
	aJ = c + 8
	e = *(*int32)(unsafe.Add(a, uint32(aH)))
	aK = *(*int32)(unsafe.Add(a, uint32(l2)))
	if e == aK {
		Q = aJ
		goto d
	}
	aL = 0
	if base.B2i32(e == aL)|base.B2i32(aK == aL) != 0 {
		goto e
	}
	n = 0
	aM = e & -1048576
	aN = *(*int32)(unsafe.Add(a, uint32(aM)))
	if aN == n {
		goto G
	}
	bq = *(*int32)(unsafe.Add(a, uint32(e-8)))
	aO = bq & 3
H:
	if aO != 0 {
		goto i
	}
	br = *(*int32)(unsafe.Add(a, uint32(e)))
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(br)+4)))
	if bs&16 == 0 {
		goto i
	}
	bt = *(*int32)(unsafe.Add(a, uint32(e)+8))
	a5 = *(*int64)(unsafe.Add(a, uint32(bt-8)))
	if 1 < uint64(a5) {
		a6 = a5
		goto j
	}
	P = 0
k:
	if P == 0 {
		goto e
	}
	bN = *(*int64)(unsafe.Add(a, uint32(c)+16))
	by = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	bz = Fn1423(m, by, c+24)
	a = m.M
	b = m.StepsLeft
	if bz == 0 {
		goto x
	}
	bO = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if bN == bO {
		Q = aJ
		goto d
	}
e:
	F = u
	G = G + 1
	aB = aF
	aC = I
	U = y
	goto C
v:
	ai = 0
	if base.B2i32(d == ai)|base.B2i32(ah == ai) != 0 {
		goto c
	}
	j = 0
	aj = d & -1048576
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == j {
		goto I
	}
	bb = *(*int32)(unsafe.Add(a, uint32(d-8)))
	al = bb & 3
J:
	if al != 0 {
		goto l
	}
	bc = *(*int32)(unsafe.Add(a, uint32(d)))
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+4)))
	if bd&16 == 0 {
		goto l
	}
	be = *(*int32)(unsafe.Add(a, uint32(d)+8))
	a3 = *(*int64)(unsafe.Add(a, uint32(be-8)))
	if 1 < uint64(a3) {
		a4 = a3
		goto m
	}
	E = 0
n:
	if E == 0 {
		goto c
	}
	bH = *(*int64)(unsafe.Add(a, uint32(c)+16))
	bj = *(*int32)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	bk = Fn1423(m, bj, c+24)
	a = m.M
	b = m.StepsLeft
	if bk == 0 {
		goto y
	}
	bI = *(*int64)(unsafe.Add(a, uint32(c)+24))
	if bH != bI {
		goto c
	}
	goto w
a:
	E = l
	goto n
m:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = a4
	l = 1
	goto a
l:
	if ak != 0 {
		goto K
	}
	am = aj + 32
L:
	z = *(*int32)(unsafe.Add(a, uint32(am)))
	bg = *(*int32)(unsafe.Add(a, uint32(z)+1724))
	if bg == 0 {
		goto M
	}
	k = *(*int32)(unsafe.Add(a, uint32(z)+1720))
	an = -2
	ao = d * -480352335
	if uint32(ao) <= 1 {
		goto N
	}
	r = ao & an
O:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(z)+1712)))
	s = int32(uint32(r) >> (uint(ap) % 32))
	A = *(*int32)(unsafe.Add(a, uint32(k+s<<2)))
	if A == 0 {
		l = j
		goto a
	}
	aq = 32 - ap
	if k != 0 {
		goto P
	}
	ar = 0
Q:
	B = k + ar<<2
	if r == A&-2 {
		goto R
	}
S:
	as = -1
	at = int32(int64(as<<(uint(aq)%32)) ^ int64(as))
	au = at & (s + 1)
	av = *(*int32)(unsafe.Add(a, uint32(k+au<<2)))
	if av == 0 {
		l = j
		goto a
	}
	t = au
	C = av
	D = 2
T:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if r == C&-2 {
		goto U
	}
V:
	aw = (t + D) & at
	ax = *(*int32)(unsafe.Add(a, uint32(k+aw<<2)))
	if ax != 0 {
		t = aw
		C = ax
		D = D + 1
		goto T
	}
	l = j
	goto a
I:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ba = *(*int32)(unsafe.Add(a, uint32(a9<<2)+uint32(_consts[62])))
	al = ba
	goto J
K:
	bf = *(*int32)(unsafe.Add(a, uint32(d-8)))
	am = bf & -4
	goto L
M:
	E = 0
	goto n
N:
	r = an
	goto O
P:
	ar = int32(1) << (uint(aq) % 32)
	goto Q
o:
	if uint32(az) < 2 {
		l = j
		goto a
	}
	bG = *(*int64)(unsafe.Add(a, uint32(B+ay<<4)+8))
	a4 = bG
	goto m
R:
	bh = *(*int32)(unsafe.Add(a, uint32(B+s<<4)))
	if bh == d {
		ay = s
		az = A
		goto o
	}
	goto S
U:
	bi = *(*int32)(unsafe.Add(a, uint32(B+t<<4)))
	if bi == d {
		ay = t
		az = C
		goto o
	}
	goto V
W:
	*(*int64)(unsafe.Add(a, uint32(c))) = y
	bP = *(*int64)(unsafe.Add(a, uint32(Q)))
	V = bP
	goto f
D:
	bL = *(*int64)(unsafe.Add(a, uint32(c)+8))
	H = c
	y = bL
	I = 1
	goto h
E:
	aG = int32(1) << (uint(32-bn) % 32)
	goto F
d:
	goto W
b:
	P = p
	goto k
j:
	*(*int64)(unsafe.Add(a, uint32(c+16))) = a6
	p = 1
	goto b
i:
	if aN != 0 {
		goto X
	}
	aP = aM + 32
Y:
	J = *(*int32)(unsafe.Add(a, uint32(aP)))
	bv = *(*int32)(unsafe.Add(a, uint32(J)+1724))
	if bv == 0 {
		goto Z
	}
	o = *(*int32)(unsafe.Add(a, uint32(J)+1720))
	aQ = -2
	aR = e * -480352335
	if uint32(aR) <= 1 {
		goto aa
	}
	v = aR & aQ
ab:
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1712)))
	w = int32(uint32(v) >> (uint(aS) % 32))
	K = *(*int32)(unsafe.Add(a, uint32(o+w<<2)))
	if K == 0 {
		p = n
		goto b
	}
	aT = 32 - aS
	if o != 0 {
		goto ac
	}
	aU = 0
ad:
	L = o + aU<<2
	if v == K&-2 {
		goto ae
	}
af:
	aV = -1
	aW = int32(int64(aV<<(uint(aT)%32)) ^ int64(aV))
	aX = aW & (w + 1)
	aY = *(*int32)(unsafe.Add(a, uint32(o+aX<<2)))
	if aY == 0 {
		p = n
		goto b
	}
	x = aX
	N = aY
	O = 2
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if v == N&-2 {
		goto ah
	}
p:
	aZ = (x + O) & aW
	a0 = *(*int32)(unsafe.Add(a, uint32(o+aZ<<2)))
	if a0 != 0 {
		x = aZ
		N = a0
		O = O + 1
		goto ag
	}
	p = n
	goto b
G:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(e&-4096)+4)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo<<2)+uint32(_consts[62])))
	aO = bp
	goto H
X:
	bu = *(*int32)(unsafe.Add(a, uint32(e-8)))
	aP = bu & -4
	goto Y
Z:
	P = 0
	goto k
aa:
	v = aQ
	goto ab
ac:
	aU = int32(1) << (uint(aT) % 32)
	goto ad
q:
	if uint32(a2) < 2 {
		p = n
		goto b
	}
	bM = *(*int64)(unsafe.Add(a, uint32(L+a1<<4)+8))
	a6 = bM
	goto j
ae:
	bw = *(*int32)(unsafe.Add(a, uint32(L+w<<4)))
	if bw == e {
		a1 = w
		a2 = K
		goto q
	}
	goto af
ah:
	bx = *(*int32)(unsafe.Add(a, uint32(L+x<<4)))
	if bx == e {
		a1 = x
		a2 = N
		goto q
	}
	goto p
	goto p
}
func Fn6989(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aL, Q, l, C, n, R, aM, S, aN, T, r, U, aO, aP, V, W int32
	var X, Y, o, Z, f, aQ, aR, aS, aT, aa, ab, aU, ac, ad, aV, ae int32
	var af, aW, aX, D, E, F, s, g, aY, h, G, ag, H, t, aZ, a0 int32
	var a1, a2, u, ah, ai, a3, a4, aj, ak, a5, al, am, a6, v, i, a7 int32
	var I, c, j, a8, an, ao, a9, ap, aq, ba, ar, as, w, d, x, bb int32
	var bc, k, at, au, av, p, J, aw, ax, ay, az, aA, aB, bd, K, aC int32
	var be, bf, y, bg, aD, bh, aE, bi, bj, bk, L, bl, e, aF, bm, aG int32
	var N, aH, bn, aI, O, aJ, z, A, aK, P, B, bo, q int32
	_, _, _, _, _ = be, bf, bi, bj, bk
	aL = m.G0
	Q = 16
	l = aL - Q
	m.G0 = l
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	n = C - Q
	R = *(*int32)(unsafe.Add(a, uint32(n)))
	if 2097152 <= uint32(R) {
		goto j
	}
	X = n
	Y = C
k:
	o = X
	Z = Y
	f = 0
l:
	aQ = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	aR = *(*int32)(unsafe.Add(a, uint32(l0)))
	aS = *(*int32)(unsafe.Add(a, uint32(aR)))
	aT = *(*int32)(unsafe.Add(a, uint32(aS)))
	if aT == 25358736 {
		goto m
	}
	ac = 0
n:
	ad = 0
	m.StepsLeft = b - 1
	aV = Fn6990(m, l1, l2+f, ac, l+12)
	a = m.M
	b = m.StepsLeft
	if aV == ad {
		q = ad
		goto a
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	af = ae - 16
	aW = *(*int32)(unsafe.Add(a, uint32(af)))
	aX = *(*int32)(unsafe.Add(a, uint32(l)+12))
	D = af
	E = aW
	F = ae
	s = aX
o:
	g = D - int32(uint32(E)>>18)&16376
	aY = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E&1|(base.B2i32(F == 25516576)|base.B2i32(F == 25516600)) == 0 {
		goto p
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	I = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	c = s << 3
	if base.B2i32(I == 0)|base.B2i32(1024 < uint32(c)) != 0 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	a8 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	an = *(*int32)(unsafe.Add(a, uint32(j)))
	ao = an + c
	if uint32(a8) < uint32(ao) {
		goto q
	}
	ar = an
	as = ao
r:
	*(*int32)(unsafe.Add(a, uint32(j))) = as
	A = ar
s:
	aK = (f+aY)<<3 + 16
	if aK == 0 {
		P = A
		goto h
	}
	base.MemoryCopy(m, A, g, aK)
	P = A
h:
	B = P + f<<3
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = s - f - 2
	bo = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = bo & -2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B + 16
	q = 1
a:
	m.G0 = l + 16
	m.StepsLeft = b
	return q
j:
	aM = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if 21 <= uint32(aM) {
		goto t
	}
u:
	m.StepsLeft = b - 1
	Fn6982(m, l0)
	a = m.M
	b = m.StepsLeft
	T = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	r = T - 16
	U = T
v:
	aO = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if uint32(l2) <= uint32(aO) {
		q = 1
		goto a
	}
	aP = *(*int32)(unsafe.Add(a, uint32(r)))
	V = int32(uint32(aP) >> 21)
	if uint32(l2) <= uint32(l2+V) {
		o = r
		Z = U
		f = V
		goto l
	}
	m.StepsLeft = b - 1
	Fn6982(m, l0)
	a = m.M
	b = m.StepsLeft
	W = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	X = W - 16
	Y = W
	goto k
t:
	S = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aN = base.I32_div_u_s(S+int32(uint32(R)>>21)+2, int32(3))
	if uint32(aN) <= uint32(S) {
		r = n
		U = C
		goto v
	}
	goto u
m:
	aa = 2
	ab = *(*int32)(unsafe.Add(a, uint32(o)))
	if ab&aa != 0 {
		D = o
		E = ab
		F = Z
		s = l2 + f + aa
		goto o
	}
	aU = *(*int32)(unsafe.Add(a, uint32(o)+12))
	ac = aU
	goto n
p:
	h = *(*int32)(unsafe.Add(a, uint32(l1)+80))
	G = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	ag = 3
	H = (f+aQ)<<(uint(ag)%32) + 16
	t = s << (uint(ag) % 32)
	aZ = *(*int32)(unsafe.Add(a, uint32(l0&-1048576)))
	if aZ == 0 {
		goto w
	}
	if g&1048575 != 0 {
		goto x
	}
y:
	m.StepsLeft = b - 1
	a2 = Fn3412(m, G+996, g, t, 1)
	a = m.M
	b = m.StepsLeft
	i = a2
b:
	if i != 0 {
		P = i
		goto h
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	q = 0
	goto a
w:
	m.StepsLeft = b - 1
	a0 = Fn3412(m, G+996, g, t, 0)
	a = m.M
	b = m.StepsLeft
	i = a0
	goto b
z:
	if uint32(t) < uint32(H) {
		goto A
	}
	u = (t + 7) & -8
	if 1024 < uint32(u) {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(h)))
	ai = ah + u
	a3 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(a3) < uint32(ai) {
		goto B
	}
	al = ah
	am = ai
C:
	*(*int32)(unsafe.Add(a, uint32(h))) = am
	v = al
D:
	if v == 0 {
		goto E
	}
	if H != 0 {
		goto F
	}
G:
	i = v
	goto b
x:
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(g&-1048576)+8)))
	if a1 != 2 {
		goto z
	}
	goto y
A:
	i = g
	goto b
d:
	m.StepsLeft = b - 1
	a6 = Fn3406(m, G+996, u, 1)
	a = m.M
	b = m.StepsLeft
	v = a6
	goto D
B:
	m.StepsLeft = b - 1
	a4 = Fn3680(m, h)
	a = m.M
	b = m.StepsLeft
	if a4 != 99 {
		goto d
	}
	aj = *(*int32)(unsafe.Add(a, uint32(h)))
	ak = aj + u
	a5 = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if uint32(a5) < uint32(ak) {
		goto d
	}
	al = aj
	am = ak
	goto C
E:
	i = 0
	goto b
F:
	base.MemoryCopy(m, v, g, H)
	goto G
c:
	w = 0
	d = a7 + 996
	x = base.B2i32(I != w)
	if 1044481 <= uint32(c) {
		goto H
	}
	if uint32(c) <= 4080 {
		goto I
	}
	k = (c + 4095) & 2093056
	at = 28 - base.I32_clz(k-1)
	m.StepsLeft = b - 1
	au = Fn3409(m, d, k, at, 16, x)
	a = m.M
	b = m.StepsLeft
	if au == 0 {
		goto J
	}
	p = au
K:
	J = p & -1048576
	aw = int32(uint32(p)>>15) & 28
	ax = J | aw
	ay = 1
	az = 12
	aA = int32(uint32(p) >> (uint(az) % 32))
	aB = ay << (uint(aA) % 32)
	bd = *(*int32)(unsafe.Add(a, uint32(ax)+52))
	*(*int32)(unsafe.Add(a, uint32(ax)+52)) = int32(int64(aB) | int64(bd))
	K = aA&255 + int32(uint32(k)>>(uint(az)%32)) - ay
	aC = int32(uint32(K) >> 5)
	if uint32(K) < 256 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn10874(m, aC, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
q:
	m.StepsLeft = b - 1
	a9 = Fn3680(m, j)
	a = m.M
	b = m.StepsLeft
	if a9 != 99 {
		goto c
	}
	ap = *(*int32)(unsafe.Add(a, uint32(j)))
	aq = ap + c
	ba = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if uint32(ba) < uint32(aq) {
		goto c
	}
	ar = ap
	as = aq
	goto r
e:
	if z != 0 {
		A = z
		goto s
	}
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	q = w
	goto a
H:
	m.StepsLeft = b - 1
	bb = Fn3407(m, d, c, x, 0)
	a = m.M
	b = m.StepsLeft
	z = bb
	goto e
I:
	m.StepsLeft = b - 1
	bc = Fn3408(m, d, c, x, 0)
	a = m.M
	b = m.StepsLeft
	z = bc
	goto e
i:
	z = aJ
	goto e
J:
	m.StepsLeft = b - 1
	av = Fn3410(m, d, k, at, x)
	a = m.M
	b = m.StepsLeft
	if av == 0 {
		aJ = w
		goto i
	}
	p = av
	goto K
f:
	aJ = p
	goto i
L:
	be = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(J+aC<<2)+84)), base.Ui32(int32(1)<<(uint(K)%32))))
	if I != w {
		goto M
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bi = 48
	bj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aE)+48))))
	bk = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aE)+48)), base.Ui32(k)))
	L = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bl = *(*int32)(unsafe.Add(a, uint32(L)+136))
	if bl != 0 {
		goto g
	}
	e = *(*int32)(unsafe.Add(a, uint32(d)+12))
	aF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+48))))
	bm = *(*int32)(unsafe.Add(a, uint32(e)+60))
	aG = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if aG == -1 {
		goto N
	}
	N = aG
O:
	if uint32(N) <= uint32(aF) {
		goto P
	}
	aH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(e)+72))))
	bn = *(*int32)(unsafe.Add(a, uint32(e)+84))
	aI = *(*int32)(unsafe.Add(a, uint32(e)+92))
	if aI == -1 {
		goto Q
	}
	O = aI
R:
	if uint32(aH) < uint32(O) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3485(m, L, e, 29, aH, O)
	a = m.M
	b = m.StepsLeft
g:
	goto f
M:
	bf = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(J+aw)+116)), base.Ui32(aB)))
	y = *(*int32)(unsafe.Add(a, uint32(d)+8))
	bg = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[63])))
	aD = bg + k
	*(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[63]))) = aD
	bh = *(*int32)(unsafe.Add(a, uint32(y)+uint32(_consts[64])))
	if uint32(aD) <= uint32(bh<<3) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3683(m, y+4992)
	a = m.M
	b = m.StepsLeft
	goto f
N:
	N = bm
	goto O
P:
	m.StepsLeft = b - 1
	Fn3485(m, L, e, 5, aF, N)
	a = m.M
	b = m.StepsLeft
	goto f
Q:
	O = bn
	goto R
}
func Fn7078(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, ad, ae, af, ag, u, v, e, ah, f, w, g, x, y, z, A int32
	var h, B, C, i, D, j, k, E, ai, F, G, aj, ak, al, H, am int32
	var I, an, ao, J, K, ap, l, L, N, aq, O, P, n, ar, o, Q int32
	var p, R, S, T, U, q, V, W, r, X, s, t, Y, as, Z, aa int32
	var at, au, ab, av, aw, ac, ax, c int32
	d = 0
	ad = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if uint32(ad) < 2 {
		c = d
		goto b
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ae == 0 {
		goto c
	}
	aj = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)))
	if ak == 1 {
		goto d
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	an = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	J = 32 - ao
	K = int32(1) << (uint(J) % 32)
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ap != 0 {
		goto e
	}
	l = 0
f:
	if uint32(I+an) < uint32(int32(uint32(l*3)>>2)) {
		goto a
	}
	L = 2
	if uint32(I) < uint32(int32(uint32(l)>>(uint(L)%32))) {
		goto g
	}
	N = K
h:
	m.StepsLeft = b - 1
	aq = Fn2608(m, l0, N)
	a = m.M
	b = m.StepsLeft
	switch aq - 1 {
	case 0:
		goto i
	case 1:
		c = d
		goto b
	default:
	}
a:
	at = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	au = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(at))) = au
	ab = *(*int32)(unsafe.Add(a, uint32(l1)))
	av = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(ab))) = av
	aw = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = aw
	ac = 1
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ax + ac
	c = ac
b:
	m.StepsLeft = b
	return c
c:
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	m.StepsLeft = b - 1
	ag = Fn2608(m, l0, int32(1)<<(uint(32-af)%32))
	a = m.M
	b = m.StepsLeft
	if ag == 2 {
		c = d
		goto b
	}
	u = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	v = 32 - u
	e = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ah = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	f = int32(uint32(ah) >> (uint(u) % 32))
	w = 2
	g = e + f<<(uint(w)%32)
	x = *(*int32)(unsafe.Add(a, uint32(g)))
	if uint32(x) < uint32(w) {
		goto j
	}
	z = -1
	A = f
	h = 1
	B = g
	C = x
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C | i
	D = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	j = (A + h) & int32(int64(z<<(uint(v)%32))^int64(z))
	k = D + j<<2
	E = *(*int32)(unsafe.Add(a, uint32(k)))
	if uint32(i) < uint32(E) {
		A = j
		h = h + i
		B = k
		C = E
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	F = k
	G = D + int32(1)<<(uint(32-ai)%32)<<2 + j<<3
l:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = F
	*(*int32)(unsafe.Add(a, uint32(l1))) = G
	goto a
j:
	if e != 0 {
		goto m
	}
	y = 0
n:
	F = g
	G = e + y<<2 + f<<3
	goto l
m:
	y = int32(1) << (uint(v) % 32)
	goto n
d:
	al = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = al - H
	am = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = am | H
	goto a
e:
	l = K
	goto f
i:
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	P = 32 - O
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ar = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	o = int32(uint32(ar) >> (uint(O) % 32))
	Q = 2
	p = n + o<<(uint(Q)%32)
	R = *(*int32)(unsafe.Add(a, uint32(p)))
	if uint32(R) < uint32(Q) {
		goto o
	}
	T = -1
	U = o
	q = 1
	V = p
	W = R
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r = 1
	*(*int32)(unsafe.Add(a, uint32(V))) = W | r
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	s = (U + q) & int32(int64(T<<(uint(P)%32))^int64(T))
	t = X + s<<2
	Y = *(*int32)(unsafe.Add(a, uint32(t)))
	if uint32(r) < uint32(Y) {
		U = s
		q = q + r
		V = t
		W = Y
		goto p
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	Z = t
	aa = X + int32(1)<<(uint(32-as)%32)<<2 + s<<3
q:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(l1))) = aa
	goto a
g:
	N = L << (uint(J) % 32)
	goto h
o:
	if n != 0 {
		goto r
	}
	S = 0
s:
	Z = p
	aa = n + S<<2 + o<<3
	goto q
r:
	S = int32(1) << (uint(P) % 32)
	goto s
}
func Fn7137(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, Q, o, R, c, x, S, j, T, q, y, z, A, U, B, V int32
	var W, k, r, C, D, E, X, F, Y, Z, l, s, G, H, I, aa int32
	var J, ab, t, g, h, ac, u, n, v, ad, K, ae, e, L, N int32
	var f, O, w, d, P, i, af, ag, ah, ai, aj, ak int64
	_ = Q
	p = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	*(*int32)(unsafe.Add(a, uint32(l0))) = p
	if p != 0 {
		Q = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(p)+4)), base.Ui32(int32(1))))
	} else {
	}
	o = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = o
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+40)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+28)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = l2
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = l1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = l4
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = l6
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = l5
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = l3
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = o
	O = 8
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = O
	w = 34359738368
	*(*int64)(unsafe.Add(a, uint32(l0)+80)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+60)) = 1
	*(*int64)(unsafe.Add(a, uint32(l0)+88)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+72)) = O
	*(*int64)(unsafe.Add(a, uint32(l0)+100)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = 8
	*(*int64)(unsafe.Add(a, uint32(l0)+108)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = w
	*(*int64)(unsafe.Add(a, uint32(l0)+612)) = w
	*(*int32)(unsafe.Add(a, uint32(l0)+116)) = l0 + 128
	*(*int32)(unsafe.Add(a, uint32(l0)+608)) = l0 + 620
	*(*int64)(unsafe.Add(a, uint32(l0)+976)) = f
	*(*uint8)(unsafe.Add(a, uint32(l0)+972)) = uint8(o)
	*(*int32)(unsafe.Add(a, uint32(l0)+1024)) = o
	*(*int64)(unsafe.Add(a, uint32(l0)+984)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+992)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+1000)) = f
	R = *(*int32)(unsafe.Add(a, _consts[65]))
	*(*int32)(unsafe.Add(a, uint32(l0)+1032)) = R
	c = l0 + 984
	x = 4096
	S = m.G0
	j = S - 16
	m.G0 = j
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if T != 0 {
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			q = *(*int32)(unsafe.Add(a, uint32(c)))
			y = 0
			*(*int32)(unsafe.Add(a, uint32(c))) = y
			z = *(*int32)(unsafe.Add(a, uint32(q)))
			*(*int32)(unsafe.Add(a, uint32(q))) = y
			A = *(*int32)(unsafe.Add(a, uint32(c)))
			*(*int32)(unsafe.Add(a, uint32(c))) = z
			if A != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, A)
				a = m.M
				b = m.StepsLeft
				U = *(*int32)(unsafe.Add(a, uint32(c)))
				B = U
			} else {
				B = z
			}
			if B == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(j)+12)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, q)
			a = m.M
			b = m.StepsLeft
			V = *(*int32)(unsafe.Add(a, uint32(c)+4))
			if V != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if W != 0 {
		k = l0 + 992
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			r = *(*int32)(unsafe.Add(a, uint32(k)))
			C = 0
			*(*int32)(unsafe.Add(a, uint32(k))) = C
			D = *(*int32)(unsafe.Add(a, uint32(r)))
			*(*int32)(unsafe.Add(a, uint32(r))) = C
			E = *(*int32)(unsafe.Add(a, uint32(k)))
			*(*int32)(unsafe.Add(a, uint32(k))) = D
			if E != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, E)
				a = m.M
				b = m.StepsLeft
				X = *(*int32)(unsafe.Add(a, uint32(k)))
				F = X
			} else {
				F = D
			}
			if F == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(j)+8)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, r)
			a = m.M
			b = m.StepsLeft
			Y = *(*int32)(unsafe.Add(a, uint32(c)+12))
			if Y != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Z != 0 {
		l = l0 + 1000
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			s = *(*int32)(unsafe.Add(a, uint32(l)))
			G = 0
			*(*int32)(unsafe.Add(a, uint32(l))) = G
			H = *(*int32)(unsafe.Add(a, uint32(s)))
			*(*int32)(unsafe.Add(a, uint32(s))) = G
			I = *(*int32)(unsafe.Add(a, uint32(l)))
			*(*int32)(unsafe.Add(a, uint32(l))) = H
			if I != 0 {
				m.StepsLeft = b - 1
				Fn2133(m, I)
				a = m.M
				b = m.StepsLeft
				aa = *(*int32)(unsafe.Add(a, uint32(l)))
				J = aa
			} else {
				J = H
			}
			if J == 0 {
				*(*int32)(unsafe.Add(a, uint32(c)+20)) = 0
			} else {
			}
			*(*int32)(unsafe.Add(a, uint32(j)+4)) = 0
			m.StepsLeft = b - 1
			Fn2133(m, s)
			a = m.M
			b = m.StepsLeft
			ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
			if ab != 0 {
				continue
			}
			break
			break
		}
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = x
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = x
	t = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = t
	m.G0 = j + 16
	g = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+2952)) = g
	*(*uint8)(unsafe.Add(a, uint32(l0)+2920)) = uint8(g)
	*(*uint8)(unsafe.Add(a, uint32(l0)+1040)) = uint8(g)
	d = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+2928)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+2936)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+2964)) = g
	*(*int64)(unsafe.Add(a, uint32(l0)+2944)) = 8
	P = 34359738368
	*(*int64)(unsafe.Add(a, uint32(l0)+2972)) = P
	*(*int64)(unsafe.Add(a, uint32(l0)+2956)) = 4
	*(*int64)(unsafe.Add(a, uint32(l0)+3464)) = P
	*(*int32)(unsafe.Add(a, uint32(l0)+2968)) = l0 + 2980
	*(*int64)(unsafe.Add(a, uint32(l0)+3892)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+3884)) = g
	*(*int32)(unsafe.Add(a, uint32(l0)+3460)) = l0 + 3472
	*(*int64)(unsafe.Add(a, uint32(l0)+3824)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+3832)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+3840)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+3848)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+3856)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+3864)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+3872)) = d
	*(*uint8)(unsafe.Add(a, uint32(l0)+3880)) = uint8(g)
	*(*int64)(unsafe.Add(a, uint32(l0)+3900)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+3888)) = 4
	*(*int64)(unsafe.Add(a, uint32(l0)+3908)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+3916)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+3924)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+3932)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+3940)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+3948)) = d
	h = l0 + 3908
	ac = m.G0
	u = ac - 16
	m.G0 = u
	n = u + 12
	*(*int32)(unsafe.Add(a, uint32(n))) = g
	v = *(*int32)(unsafe.Add(a, _consts[66]))
	if base.B2i32(v < g)|base.B2i32(v&2147483646 == 2) != 0 {
		K = 28
	} else {
		ad = *(*int32)(unsafe.Add(a, uint32(n)))
		*(*int32)(unsafe.Add(a, uint32(n))) = ad&-2147483648 | v
		K = 0
	}
	if K == 0 {
		ae = m.G0
		e = ae - 48
		i = 0
		*(*int64)(unsafe.Add(a, uint32(e))) = i
		af = *(*int64)(unsafe.Add(a, uint32(e)))
		*(*int64)(unsafe.Add(a, uint32(h))) = af
		*(*int64)(unsafe.Add(a, uint32(e)+8)) = i
		ag = *(*int64)(unsafe.Add(a, uint32(e)+8))
		*(*int64)(unsafe.Add(a, uint32(h)+8)) = ag
		*(*int64)(unsafe.Add(a, uint32(e)+16)) = i
		ah = *(*int64)(unsafe.Add(a, uint32(e)+16))
		*(*int64)(unsafe.Add(a, uint32(h)+16)) = ah
		*(*int64)(unsafe.Add(a, uint32(e)+24)) = i
		ai = *(*int64)(unsafe.Add(a, uint32(e)+24))
		*(*int64)(unsafe.Add(a, uint32(h)+24)) = ai
		*(*int64)(unsafe.Add(a, uint32(e)+32)) = i
		aj = *(*int64)(unsafe.Add(a, uint32(e)+32))
		*(*int64)(unsafe.Add(a, uint32(h)+32)) = aj
		*(*int64)(unsafe.Add(a, uint32(e)+40)) = i
		ak = *(*int64)(unsafe.Add(a, uint32(e)+40))
		*(*int64)(unsafe.Add(a, uint32(h)+40)) = ak
		if n == 0 {
		} else {
			L = *(*int32)(unsafe.Add(a, uint32(n)))
			*(*int32)(unsafe.Add(a, uint32(h)+16)) = L & 2147483647
			if 0 <= L {
			} else {
				*(*int32)(unsafe.Add(a, uint32(h))) = -1
			}
		}
		m.G0 = u + 16
		N = 0
		*(*int32)(unsafe.Add(a, uint32(l0)+3964)) = N
		*(*int64)(unsafe.Add(a, uint32(l0)+3956)) = 2288
		*(*int32)(unsafe.Add(a, uint32(l0)+3976)) = N
		*(*int64)(unsafe.Add(a, uint32(l0)+3980)) = 0
		*(*int64)(unsafe.Add(a, uint32(l0)+3968)) = 4
		m.StepsLeft = b
		return l0
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8609022
	base.Wasm_trap_unreachable()
	for {
	}
}
func Fn7479(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var J, f, g, r, K, L, s, d, ab, N, ac, ad, h, c, i, t int32
	var ae, u, v, af, ag, ah, ai, aj, ak, al, am, j, w, an, x, e int32
	var O, k, y, ao, P, Q, R, S, l, T, U, z, ap, A, B, aq int32
	var ar, as, at, au, av, aw, ax, n, C, ay, D, E, az, o, F, aA int32
	var V, W, G, X, Y, p, Z, aa, aB, H, q, I int32
	J = 16
	f = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if f == l0+J {
		h = J
		goto a
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if g == 0 {
		goto k
	}
	if uint32(g) <= 268435455 {
		goto l
	}
	s = *(*int32)(unsafe.Add(a, uint32(l0)))
	if s&1 != 0 {
		goto m
	}
	ad = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+74)) = uint8(ad)
	m.StepsLeft = b
	return 0
a:
	c = h << 2
	m.StepsLeft = b - 1
	i = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	if l0+16 == f {
		goto n
	}
	if i == 0 {
		goto o
	}
	D = f
	E = i
p:
	az = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if az == 0 {
		H = D
		goto g
	}
	o = D
	F = E
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(o)))
	*(*int32)(unsafe.Add(a, uint32(o))) = 0
	*(*int32)(unsafe.Add(a, uint32(F))) = aA
	V = 4
	W = o + V
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = G + X<<2
	if uint32(W) < uint32(Y) {
		o = W
		F = F + V
		goto q
	}
	if X == 0 {
		goto r
	}
	p = G
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(p)))
	*(*int32)(unsafe.Add(a, uint32(p))) = 0
	if Z != 0 {
		goto t
	}
u:
	aa = p + 4
	if uint32(aa) < uint32(Y) {
		p = aa
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	H = aB
g:
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	q = E
b:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = h
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = q
	I = 1
h:
	m.StepsLeft = b
	return I
k:
	h = 1
	goto a
l:
	r = 1
	K = 3
	L = g << (uint(K) % 32)
	h = g<<(uint(r)%32) | base.B2i32(uint32(K) < uint32(r<<(uint(0-base.I32_clz(L-r))%32)-L))
	goto a
m:
	d = s & -2
	if d != 0 {
		goto v
	}
w:
	m.StepsLeft = b
	return 0
v:
	ab = *(*int32)(unsafe.Add(a, uint32(d)+160))
	N = 1
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = ab + N
	m.StepsLeft = b - 1
	Fn1069(m, d, 129, 0)
	a = m.M
	b = m.StepsLeft
	ac = *(*int32)(unsafe.Add(a, uint32(d)+160))
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = ac - N
	goto w
n:
	if i == 0 {
		goto x
	}
	x = f
	e = i
y:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if O == 0 {
		q = e
		goto b
	}
	k = x
	y = e
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ao = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(y))) = ao
	P = 4
	Q = k + P
	if uint32(Q) < uint32(x+O<<2) {
		k = Q
		y = y + P
		goto z
	}
	R = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if R == 0 {
		q = e
		goto b
	}
	S = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	l = S
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	T = *(*int32)(unsafe.Add(a, uint32(l)))
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	if T != 0 {
		goto B
	}
C:
	U = l + 4
	if uint32(U) < uint32(S+R<<2) {
		l = U
		goto A
	}
	q = e
	goto b
x:
	t = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t&1 == 0 {
		goto D
	}
	u = 0
	v = t & -2
	af = *(*int32)(unsafe.Add(a, uint32(v)+112))
	ag = m.G1
	ah = *(*int32)(unsafe.Add(a, uint32(ag+172)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah)+112))
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+968))
	if aj != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3511(m, af+832)
	a = m.M
	b = m.StepsLeft
	switch u {
	case 0:
		goto E
	case 1:
		goto F
	case 2:
		goto G
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
D:
	ae = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+73)) = uint8(ae)
	m.StepsLeft = b
	return 0
H:
	if w == 0 {
		I = u
		goto h
	}
	an = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	x = an
	e = w
	goto y
i:
	goto H
c:
	w = 0
	goto i
d:
	if j != 0 {
		w = j
		goto i
	}
	if v == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn6684(m, v)
	a = m.M
	b = m.StepsLeft
	goto c
E:
	m.StepsLeft = b - 1
	am = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	j = am
	goto d
G:
	m.StepsLeft = b - 1
	al = Fn1064(m, u, c)
	a = m.M
	b = m.StepsLeft
	j = al
	goto d
F:
	m.StepsLeft = b - 1
	ak = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	j = ak
	goto d
B:
	m.StepsLeft = b - 1
	Fn1062(m, T)
	a = m.M
	b = m.StepsLeft
	goto C
o:
	z = *(*int32)(unsafe.Add(a, uint32(l0)))
	if z&1 == 0 {
		goto I
	}
	A = 0
	B = z & -2
	aq = *(*int32)(unsafe.Add(a, uint32(B)+112))
	ar = m.G1
	as = *(*int32)(unsafe.Add(a, uint32(ar+172)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+112))
	au = *(*int32)(unsafe.Add(a, uint32(at)+968))
	if au != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3511(m, aq+832)
	a = m.M
	b = m.StepsLeft
	switch A {
	case 0:
		goto J
	case 1:
		goto K
	case 2:
		goto L
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ap = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+73)) = uint8(ap)
	m.StepsLeft = b
	return 0
M:
	if C == 0 {
		I = A
		goto h
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	D = ay
	E = C
	goto p
j:
	goto M
e:
	C = 0
	goto j
f:
	if n != 0 {
		C = n
		goto j
	}
	if B == 0 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn6684(m, B)
	a = m.M
	b = m.StepsLeft
	goto e
J:
	m.StepsLeft = b - 1
	ax = Fn1061(m, c)
	a = m.M
	b = m.StepsLeft
	n = ax
	goto f
L:
	m.StepsLeft = b - 1
	aw = Fn1064(m, A, c)
	a = m.M
	b = m.StepsLeft
	n = aw
	goto f
K:
	m.StepsLeft = b - 1
	av = Fn1063(m, c, 1)
	a = m.M
	b = m.StepsLeft
	n = av
	goto f
r:
	H = G
	goto g
t:
	m.StepsLeft = b - 1
	Fn1062(m, Z)
	a = m.M
	b = m.StepsLeft
	goto u
}
func Fn7835(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var e, b, J, K, L, i, N, f, O, P, v, w, x, Q, R, S int32
	var T, y, z, U, V, W, X, Y, Z, aa, ab, ac, ad, ae, af, ag int32
	var ah, p, A, B, ai, j, aj, q, k, r, ak, g, C, s, al, l int32
	var t, D, E, F, am, an, G, ao, ap, aq, ar, as, at, au, h int32
	var av, aw, n, o int64
	var H, ax, d, u, I float64
	e = m.G0
	b = e + -64
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	K = *(*int32)(unsafe.Add(a, uint32(l1)))
	L = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	i = *(*int32)(unsafe.Add(a, uint32(L)))
	av = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	N = *(*int32)(unsafe.Add(a, uint32(l0)))
	f = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = f + 52
	O = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = e + -32
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = O
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = av | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = f + 48
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = K
	P = *(*int32)(unsafe.Add(a, uint32(f)+48))
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = e + -48
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = P
	v = J + 8
	w = e + -40
	x = e + -24
	Q = *(*int32)(unsafe.Add(a, uint32(i)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)))
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	T = *(*int32)(unsafe.Add(a, uint32(S)))
	y = *(*int32)(unsafe.Add(a, uint32(T)+20))
	if y != 0 {
		goto e
	}
f:
	m.StepsLeft = c - 1
	U = Fn6978(m, f, i, x, w, v)
	a = m.M
	c = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(b)+16))
	W = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(V))) = W
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(X))) = Y
	if U != 0 {
		goto b
	}
	h = 0
a:
	m.G0 = b - -64
	m.StepsLeft = c
	return h
b:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aw = int64(*(*uint32)(unsafe.Add(a, uint32(ae)+12)))
	if aw<<32 != -523986010112 {
		goto g
	}
h:
	h = 1
	goto a
i:
	m.StepsLeft = c - 1
	Z = m.T0[z].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, f, i, x, w, v)
	a = m.M
	c = m.StepsLeft
	aa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ab = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(aa))) = ab
	ac = *(*int32)(unsafe.Add(a, uint32(b)+32))
	ad = *(*int32)(unsafe.Add(a, uint32(b)+36))
	*(*int32)(unsafe.Add(a, uint32(ac))) = ad
	if Z != 0 {
		goto b
	}
	h = 0
	goto a
e:
	z = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if z != 0 {
		goto i
	}
	goto f
g:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ag = 1
	*(*uint8)(unsafe.Add(a, uint32(af))) = uint8(ag)
	ah = *(*int32)(unsafe.Add(a, uint32(l0)))
	p = *(*int32)(unsafe.Add(a, uint32(ah)))
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	n = *(*int64)(unsafe.Add(a, uint32(A)+8))
	if uint64(n) <= 18446743536838639615 {
		goto j
	}
	B = 0
	m.StepsLeft = c - 1
	ai = Fn1672(m, p, A+8, e+-48)
	a = m.M
	c = m.StepsLeft
	if ai == B {
		h = B
		goto a
	}
	ax = *(*float64)(unsafe.Add(a, uint32(b)+16))
	d = ax
k:
	u = float64(0)
	if base.F64_eq(d, u) != 0 {
		goto l
	}
	I = base.F64_add(base.F64_trunc(d), u)
m:
	if base.B2i32(uint64(base.I64_reinterpret_f64(d)&9223372036854775807) <= 9218868437227405311)&base.F64_eq(I, d) == 0 {
		goto n
	}
	*(*float64)(unsafe.Add(a, uint32(l2))) = d
	goto h
j:
	if uint64(n) < 18446743528248705024 {
		goto o
	}
	H = base.F64_convert_i32_s(base.I32_wrap_i64(n))
p:
	d = H
	goto k
o:
	H = base.F64_reinterpret_i64(n)
	goto p
l:
	I = u
	goto m
n:
	j = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = c - 1
	q = Fn5450(m, p, aj, j)
	a = m.M
	c = m.StepsLeft
	if q == j {
		h = j
		goto a
	}
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = o
	k = e + -32
	r = 0
	ak = m.G0
	g = ak - 16
	m.G0 = g
	if base.B2i32(base.F64_ge(d, float64(-2.147483648e+09)) == r)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(d)&9223372036854775807))|(base.B2i32(base.F64_le(d, float64(2.147483647e+09)) == r)|base.F64_ne(d, base.F64_trunc(d))) == r {
		goto q
	}
	ap = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if ap&1 != 0 {
		goto c
	}
	m.StepsLeft = c - 1
	aq = Fn894(m, 25959620)
	a = m.M
	c = m.StepsLeft
	if aq == 0 {
		goto c
	}
	*(*int64)(unsafe.Add(a, _consts[68])) = 6
	*(*int64)(unsafe.Add(a, _consts[69])) = 94489280506
	ar = 101
	*(*uint8)(unsafe.Add(a, _consts[70])) = uint8(ar)
	*(*int32)(unsafe.Add(a, _consts[71])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[72])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[73])) = 9
	*(*int32)(unsafe.Add(a, _consts[74])) = 0
	m.StepsLeft = c - 1
	Fn895(m, 25959620)
	a = m.M
	c = m.StepsLeft
c:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 32
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = k
	m.StepsLeft = c - 1
	Fn10886(m, d, g+4)
	a = m.M
	c = m.StepsLeft
	as = *(*int32)(unsafe.Add(a, uint32(g)+12))
	at = *(*int32)(unsafe.Add(a, uint32(g)+4))
	au = 0
	*(*uint8)(unsafe.Add(a, uint32(as+at))) = uint8(au)
r:
	m.G0 = g + 16
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = q
	*(*int32)(unsafe.Add(a, uint32(b))) = k
	m.StepsLeft = c - 1
	Fn11038(m, p, 741, b, 1)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, q)
	a = m.M
	c = m.StepsLeft
	h = j
	goto a
q:
	C = e + -1
	s = base.I32_trunc_sat_f64_s(d)
	if 0 <= s {
		goto s
	}
	al = 45
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(al)
	l = 0 - s
	t = e + -31
t:
	D = C - t
	if D <= 9 {
		goto u
	}
d:
	m.StepsLeft = c - 1
	an = Fn622(m, t, l)
	a = m.M
	c = m.StepsLeft
	G = an
v:
	ao = 0
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(ao)
	goto r
s:
	l = s
	t = k
	goto t
u:
	E = 1
	F = int32(uint32((32-base.I32_clz(l|E))*1233) >> 12)
	am = *(*int32)(unsafe.Add(a, uint32(F<<2)+uint32(_consts[67])))
	if D < F-base.B2i32(uint32(l) < uint32(am))+E {
		G = C
		goto v
	}
	goto d
	goto d
}
func Fn8024(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var r, ab, c, ac, g, ad, b, e, s, u, v, w, x, f, o, ae int32
	var p, y, z, A, af, ag, ah, q, ai, aj, t, ak, al int32
	var B, am, an, ao int64
	var h, i, j, k, l, n, C, D, E, F, G, H, I, J, K, L float64
	var N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa float64
	r = 0
	ab = m.G0
	c = ab - 48
	m.G0 = c
	ac = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 8 | 4
	B = 0
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25536256
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = B
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ac
	g = c + 24
	ad = m.G0
	b = ad - 16
	m.G0 = b
	e = *(*int32)(unsafe.Add(a, uint32(l2)))
	s = int32(*(*int8)(unsafe.Add(a, uint32(l1))))
	if s == r {
		goto h
	}
	if e&384 == 0 {
		f = 8519562
		goto a
	}
	if e&1 == 0 {
		f = 8399302
		goto a
	}
	u = s & 255
	if uint32(u-5) < 11 {
		goto g
	}
	switch u - 1 {
	case 0, 2:
		goto g
	case 1, 3:
		goto i
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8605562
	base.Wasm_trap_unreachable()
	for {
	}
e:
	ak = *(*int32)(unsafe.Add(a, uint32(c)+12))
	al = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ak))) = al
	m.G0 = c + 48
	m.StepsLeft = d
	return t
j:
	if q == 0 {
		t = r
		goto e
	}
	h = *(*float64)(unsafe.Add(a, uint32(l2)+88))
	i = *(*float64)(unsafe.Add(a, uint32(l2)+80))
	j = *(*float64)(unsafe.Add(a, uint32(l2)+72))
	k = *(*float64)(unsafe.Add(a, uint32(l2)+64))
	l = *(*float64)(unsafe.Add(a, uint32(l2)+56))
	n = *(*float64)(unsafe.Add(a, uint32(l2)+48))
	if l3 == 0 {
		goto k
	}
	m.StepsLeft = d - 1
	ai = Fn8025(m, l0, n, l, k, j, i, h)
	a = m.M
	d = m.StepsLeft
	if ai == 0 {
		t = r
		goto e
	}
	V = h
	W = i
	X = j
	Y = k
	Z = l
	aa = n
l:
	aj = *(*int32)(unsafe.Add(a, uint32(g)+8))
	*(*int32)(unsafe.Add(a, uint32(l4)+8)) = aj
	ao = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(l4))) = ao
	*(*int32)(unsafe.Add(a, uint32(l4)+32)) = base.I32_trunc_sat_f64_s(V)
	*(*int32)(unsafe.Add(a, uint32(l4)+28)) = base.I32_trunc_sat_f64_s(W)
	*(*int32)(unsafe.Add(a, uint32(l4)+24)) = base.I32_trunc_sat_f64_s(X)
	*(*int32)(unsafe.Add(a, uint32(l4)+20)) = base.I32_trunc_sat_f64_s(Y)
	*(*int32)(unsafe.Add(a, uint32(l4)+16)) = base.I32_trunc_sat_f64_s(Z)
	*(*int32)(unsafe.Add(a, uint32(l4)+12)) = base.I32_trunc_sat_f64_s(aa)
	t = 1
	goto e
b:
	m.G0 = b + 16
	goto j
f:
	o = 0
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+4)) = 0
	m.StepsLeft = d - 1
	ae = Fn7796(m, l0, s, l2, l3, b+4)
	a = m.M
	d = m.StepsLeft
	if ae == o {
		q = o
		goto b
	}
	p = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if uint32(p+271820) < 547580 {
		goto c
	}
	if p < 0 {
		goto m
	}
	if p != 275760 {
		goto d
	}
	z = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if z == 9 {
		goto n
	}
	A = base.B2i32(z < 10)
o:
	if A != 0 {
		goto c
	}
d:
	m.StepsLeft = d - 1
	Fn1069(m, l0, 753, 0)
	a = m.M
	d = m.StepsLeft
	q = o
	goto b
a:
	*(*int32)(unsafe.Add(a, uint32(b))) = f
	m.StepsLeft = d - 1
	Fn1069(m, l0, 745, b)
	a = m.M
	d = m.StepsLeft
	q = 0
	goto b
h:
	if e&8192 == 0 {
		f = 8464644
		goto a
	}
	if e&1 == 0 {
		f = 8399302
		goto a
	}
	if e&384 != 0 {
		goto f
	}
	f = 8488334
	goto a
g:
	v = 2
	w = e & v
	if int32(uint32(w)>>1) != int32(uint32(e&4)>>(uint(v)%32)) {
		goto p
	}
	if e&8196 != 0 {
		goto f
	}
	f = 8464920
	goto a
i:
	if e&8192 != 0 {
		goto f
	}
	f = 8464644
	goto a
p:
	if w != 0 {
		goto q
	}
	x = 8536996
r:
	f = x
	goto a
q:
	x = 8464920
	goto r
c:
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	ah = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ah
	an = *(*int64)(unsafe.Add(a, uint32(b)+4))
	*(*int64)(unsafe.Add(a, uint32(g))) = an
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = am
	q = 1
	goto b
n:
	ag = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if 14 <= ag {
		goto d
	}
	goto c
s:
	af = *(*int32)(unsafe.Add(a, uint32(b)+12))
	if af <= 18 {
		goto d
	}
	goto c
m:
	if p != -271821 {
		goto d
	}
	y = *(*int32)(unsafe.Add(a, uint32(b)+8))
	if y == 4 {
		goto s
	}
	A = base.B2i32(3 < y)
	goto o
k:
	C = float64(999)
	if base.F64_gt(h, C) != 0 {
		goto t
	}
	D = h
u:
	if base.F64_lt(h, float64(0)) != 0 {
		goto v
	}
	E = D
w:
	F = float64(999)
	if base.F64_gt(i, F) != 0 {
		goto x
	}
	G = i
y:
	if base.F64_lt(i, float64(0)) != 0 {
		goto z
	}
	H = G
A:
	I = float64(999)
	if base.F64_gt(j, I) != 0 {
		goto B
	}
	J = j
C:
	if base.F64_lt(j, float64(0)) != 0 {
		goto D
	}
	K = J
E:
	L = float64(59)
	if base.F64_gt(k, L) != 0 {
		goto F
	}
	N = k
G:
	if base.F64_lt(k, float64(0)) != 0 {
		goto H
	}
	O = N
I:
	P = float64(59)
	if base.F64_gt(l, P) != 0 {
		goto J
	}
	Q = l
K:
	if base.F64_lt(l, float64(0)) != 0 {
		goto L
	}
	R = Q
M:
	S = float64(23)
	if base.F64_gt(n, S) != 0 {
		goto N
	}
	T = n
O:
	if base.F64_lt(n, float64(0)) != 0 {
		goto P
	}
	U = T
Q:
	V = E
	W = H
	X = K
	Y = O
	Z = R
	aa = U
	goto l
t:
	D = C
	goto u
v:
	E = float64(0)
	goto w
x:
	G = F
	goto y
z:
	H = float64(0)
	goto A
B:
	J = I
	goto C
D:
	K = float64(0)
	goto E
F:
	N = L
	goto G
H:
	O = float64(0)
	goto I
J:
	Q = P
	goto K
L:
	R = float64(0)
	goto M
N:
	T = S
	goto O
P:
	U = float64(0)
	goto Q
}
func Fn8066(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var N, b, O, g, h, P, Q, i, j, k, l, n, o, p, q, r int32
	var s, t, u, v, w, x, y, z, A, B, C, D, E, F, G, H int32
	var I, J, K, c, R, S, L, T, U int32
	var e, f int64
	N = m.G0
	b = N - 128
	m.G0 = b
	O = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b - -64 | 4
	e = 0
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = e
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25538884
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+112)) = e
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = -523986010112
	g = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = g
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = O
	if l1 != 0 {
		h = l2 + 16
	} else {
		h = 8637704
	}
	m.StepsLeft = d - 1
	P = Fn8065(m, l0, h, 8637704, b+80)
	a = m.M
	d = m.StepsLeft
	if P != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(l0)+56))
		*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b | 4
		f = 0
		*(*int64)(unsafe.Add(a, uint32(b)+16)) = f
		*(*int32)(unsafe.Add(a, uint32(b))) = 25538884
		*(*int64)(unsafe.Add(a, uint32(b)+24)) = f
		*(*int64)(unsafe.Add(a, uint32(b)+32)) = f
		*(*int64)(unsafe.Add(a, uint32(b)+40)) = f
		*(*int64)(unsafe.Add(a, uint32(b)+48)) = f
		*(*int64)(unsafe.Add(a, uint32(b)+56)) = -523986010112
		*(*int32)(unsafe.Add(a, uint32(b)+4)) = g
		*(*int32)(unsafe.Add(a, uint32(b)+8)) = Q
		if uint32(l1) <= 1 {
			i = 8637704
		} else {
			i = l2 + 24
		}
		m.StepsLeft = d - 1
		j = Fn8065(m, l0, i, 8637704, b+16)
		a = m.M
		d = m.StepsLeft
		if j != 0 {
			k = *(*int32)(unsafe.Add(a, uint32(b)+80))
			l = *(*int32)(unsafe.Add(a, uint32(b)+16))
			if k != l {
				if k < l {
					n = -1
				} else {
					n = 1
				}
				c = n
			} else {
				o = *(*int32)(unsafe.Add(a, uint32(b)+84))
				p = *(*int32)(unsafe.Add(a, uint32(b)+20))
				if o != p {
					if o < p {
						q = -1
					} else {
						q = 1
					}
					c = q
				} else {
					r = *(*int32)(unsafe.Add(a, uint32(b)+88))
					s = *(*int32)(unsafe.Add(a, uint32(b)+24))
					if r != s {
						if r < s {
							t = -1
						} else {
							t = 1
						}
						c = t
					} else {
						u = *(*int32)(unsafe.Add(a, uint32(b)+92))
						v = *(*int32)(unsafe.Add(a, uint32(b)+28))
						if u != v {
							if u < v {
								w = -1
							} else {
								w = 1
							}
							c = w
						} else {
							x = *(*int32)(unsafe.Add(a, uint32(b)+96))
							y = *(*int32)(unsafe.Add(a, uint32(b)+32))
							if x != y {
								if x < y {
									z = -1
								} else {
									z = 1
								}
								c = z
							} else {
								A = *(*int32)(unsafe.Add(a, uint32(b)+100))
								B = *(*int32)(unsafe.Add(a, uint32(b)+36))
								if A != B {
									if A < B {
										C = -1
									} else {
										C = 1
									}
									c = C
								} else {
									D = *(*int32)(unsafe.Add(a, uint32(b)+104))
									E = *(*int32)(unsafe.Add(a, uint32(b)+40))
									if D != E {
										if D < E {
											F = -1
										} else {
											F = 1
										}
										c = F
									} else {
										G = *(*int32)(unsafe.Add(a, uint32(b)+108))
										H = *(*int32)(unsafe.Add(a, uint32(b)+44))
										if G != H {
											if G < H {
												I = -1
											} else {
												I = 1
											}
											c = I
										} else {
											J = *(*int32)(unsafe.Add(a, uint32(b)+112))
											K = *(*int32)(unsafe.Add(a, uint32(b)+48))
											c = base.B2i32(K < J) - base.B2i32(J < K)
										}
									}
								}
							}
						}
					}
				}
			}
			*(*int64)(unsafe.Add(a, uint32(l2))) = base.I64_extend_i32_u(c) | -541165879296
		} else {
		}
		R = *(*int32)(unsafe.Add(a, uint32(b)+4))
		S = *(*int32)(unsafe.Add(a, uint32(b)+8))
		*(*int32)(unsafe.Add(a, uint32(R))) = S
		L = j
	} else {
		L = 0
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+68))
	U = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	m.G0 = b + 128
	m.StepsLeft = d
	return L
}
func Fn8281(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var K, c, L, e, N, o, p, q, O, P, Q, h, R, S, i, T int32
	var U, r, V, W, j, s, t, u, X, Y, v, Z, aa, k, w, ab int32
	var ac, x, ad, ae, y, l, z, A, af, ag, B, C, D, E, d int32
	var ah, F, G, f, H, I, n, g int64
	var J, ai float64
	K = m.G0
	c = K - 32
	m.G0 = c
	L = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ah = *(*int64)(unsafe.Add(a, uint32(l2)))
	m.StepsLeft = b - 1
	e = Fn8282(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto c
	}
	N = base.I32_div_s(L, int32(1000000))
	o = c + 8
	F = base.I64_extend_i32_s(N) + ah*1000
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(e)))
	G = 0
	*(*int64)(unsafe.Add(a, uint32(o))) = G
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = G
	q = 25908952
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	J = base.F64_convert_i64_s(F)
	O = *(*int32)(unsafe.Add(a, uint32(p)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+56))
	m.StepsLeft = b - 1
	Q = m.T0[P].(func(*base.Module, int32, float64, int32, int32) int32)(m, p, J, 0, c)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = q
	ai = *(*float64)(unsafe.Add(a, uint32(c)+8))
	h = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if h != 0 {
		goto e
	}
f:
	i = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if i != 0 {
		goto g
	}
h:
	if Q == 0 {
		goto i
	}
	j = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = j
	s = *(*int32)(unsafe.Add(a, uint32(e)))
	t = c + 28
	u = c + 24
	X = *(*int32)(unsafe.Add(a, uint32(s)))
	Y = *(*int32)(unsafe.Add(a, uint32(X)+24))
	m.StepsLeft = b - 1
	m.T0[Y].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, s, J, j, c, t, u)
	a = m.M
	b = m.StepsLeft
	v = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if j < v {
		goto j
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+28))
	aa = *(*int32)(unsafe.Add(a, uint32(c)))
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = k
	w = *(*int32)(unsafe.Add(a, uint32(e)))
	f = base.I64_trunc_sat_f64_s(ai)
	ab = *(*int32)(unsafe.Add(a, uint32(w)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+24))
	m.StepsLeft = b - 1
	m.T0[ac].(func(*base.Module, int32, float64, int32, int32, int32, int32))(m, w, base.F64_convert_i64_s(f), k, c, t, u)
	a = m.M
	b = m.StepsLeft
	x = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if k < x {
		goto k
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(c)))
	if Z+aa == ad+ae {
		F = f
		goto d
	}
	H = 1000
	I = base.I64_div_s(f, H)
	n = f - I*H
	g = n>>63 + I
	if -8640000000000 <= g {
		goto l
	}
m:
	A = 1
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if af == 0 {
		d = A
		goto a
	}
	ag = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+16)) = uint8(ag)
	d = A
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return d
c:
	d = 0
	goto a
b:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	d = 0
	goto a
n:
	D = 0
	*(*int32)(unsafe.Add(a, uint32(l3)+17)) = D
	E = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+16)) = uint8(E)
	*(*int64)(unsafe.Add(a, uint32(l3))) = g
	*(*int32)(unsafe.Add(a, uint32(l3)+20)) = D
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = l * 1000000
	d = E
	goto a
k:
	if x == 7 {
		goto b
	}
	C = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, C, 1)
	a = m.M
	b = m.StepsLeft
	d = C
	goto a
j:
	if v == 7 {
		goto b
	}
	B = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 532, B, 1)
	a = m.M
	b = m.StepsLeft
	d = B
	goto a
e:
	R = *(*int32)(unsafe.Add(a, uint32(h)))
	S = *(*int32)(unsafe.Add(a, uint32(R)+4))
	m.StepsLeft = b - 1
	m.T0[S].(func(*base.Module, int32))(m, h)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	T = *(*int32)(unsafe.Add(a, uint32(i)))
	U = *(*int32)(unsafe.Add(a, uint32(T)+4))
	m.StepsLeft = b - 1
	m.T0[U].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	r = 1
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+16)))
	if V == 0 {
		d = r
		goto a
	}
	W = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+16)) = uint8(W)
	d = r
	goto a
l:
	y = base.I32_wrap_i64(n)
	if n < 0 {
		goto o
	}
	l = y
p:
	if g == 8640000000000 {
		goto q
	}
	z = base.B2i32(g < 8640000000001)
r:
	if z != 0 {
		goto n
	}
	goto m
o:
	l = y + 1000
	goto p
q:
	z = base.B2i32(l == 0)
	goto r
}
func Fn8309(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var aV, b, P, Q, R, p, v, aW, aX, aY, aZ, w, S, a0, c, T int32
	var U, a1, x, V, a2, W, a3, a4, X, a5, y, a6, Y, Z, z, aa int32
	var q, A, a7, B, ab, C, ac, ad, ae, af, ag, ah, ai, aj, D, a8 int32
	var a9, ak, al, ba, bb, bc, bd, be, bf, i int32
	var am, an, j, E, ao, ap, k, F, G, g, H, aq, ar, as, r, s int64
	var I, at, bg, bh, l, au, av, J, aw, ax, ay, e, az, aA, bi, K int64
	var bj, aB, aC, t, bk, n, bl, bm, bn, bo, bp, bq, u, br, bs, aD int64
	var aE, aF, L, aG, aH, o, N, aI, aJ, aK, O, f, aL, h, aM, aN int64
	var aO, aP, aQ, aR, aS, aT, bt, aU int64
	_ = a1
	aV = m.G0
	b = aV - 112
	m.G0 = b
	P = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if 6 <= P {
		goto e
	}
	W = 0
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = W
	n = 0
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = n
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = n
	m.StepsLeft = d - 1
	a3 = Fn8310(m, l0, l1, l2, P, b+40)
	a = m.M
	d = m.StepsLeft
	if a3 == W {
		i = 0
		goto a
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	if a4 != 11 {
		goto b
	}
	X = 1
	a5 = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if a5 != X {
		goto b
	}
	bl = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(l4)+40)) = bl
	bm = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int64)(unsafe.Add(a, uint32(l4)+32)) = bm
	bn = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = bn
	bo = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = bo
	bp = *(*int64)(unsafe.Add(a, uint32(b)+48))
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = bp
	bq = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l4))) = bq
	i = X
a:
	m.G0 = b + 112
	m.StepsLeft = d
	return i
c:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
f:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
e:
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	p = R - Q
	if base.B2i32(0 < Q) != base.B2i32(p < R) {
		goto f
	}
	am = *(*int64)(unsafe.Add(a, uint32(l1)))
	an = *(*int64)(unsafe.Add(a, uint32(l2)))
	j = an - am
	v = base.B2i32(0 < am) ^ base.B2i32(j < an)
	aW = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	aX = *(*int32)(unsafe.Add(a, uint32(l3)))
	aY = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if p < 0 {
		goto g
	}
	if v != 0 {
		goto c
	}
	w = p
	k = j
h:
	S = b + 40
	a0 = m.G0
	c = a0 - 96
	m.G0 = c
	T = aX - 5
	if 7 <= uint32(T) {
		goto i
	}
	F = *(*int64)(unsafe.Add(a, uint32(T<<3)+uint32(_consts[75])))
	G = base.I64_extend_i32_u(aY)
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = F * G
	g = 32
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = int64(uint64(int64(uint64(F)>>(uint(g)%64))*G+int64(uint64(F&4227857385*G)>>(uint(g)%64))) >> (uint(g) % 64))
	H = 1000000000
	aq = k * H
	ar = aq + base.I64_extend_i32_s(w)
	*(*int64)(unsafe.Add(a, uint32(c))) = ar
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = base.I64_extend_i32_u(base.B2i32(uint64(ar) < uint64(aq))) + (base.I64_extend_i32_s(w>>31) + k>>63&-1000000000 + int64(uint64(int64(uint64(k)>>(uint(g)%64))*H+int64(uint64(k&4294967295*H)>>(uint(g)%64)))>>(uint(g)%64)))
	U = c - -64
	m.StepsLeft = d - 1
	Fn8051(m, U, c, c+16, aW)
	a = m.M
	d = m.StepsLeft
	as = 0
	r = *(*int64)(unsafe.Add(a, uint32(c)+16))
	s = *(*int64)(unsafe.Add(a, uint32(c)+64))
	I = r * s
	if I != as {
		goto j
	}
	at = as
k:
	bg = *(*int64)(unsafe.Add(a, uint32(c)+24))
	bh = *(*int64)(unsafe.Add(a, uint32(c)+72))
	l = 32
	au = int64(uint64(r) >> (uint(l) % 64))
	av = int64(uint64(s) >> (uint(l) % 64))
	J = 4294967295
	aw = r & J
	ax = s & J
	ay = int64(uint64(aw*ax)>>(uint(l)%64)) + aw*av
	e = bg*s + r*bh + au*av + int64(uint64(ay)>>(uint(l)%64)) + int64(uint64(ax*au+ay&J)>>(uint(l)%64))
	a1 = base.B2i32(e < 0)
	if e < 0 {
		goto l
	}
	az = e
m:
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = az
	if e < 0 {
		goto n
	}
	aA = I
o:
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = aA
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 1000000000
	m.StepsLeft = d - 1
	Fn4374(m, U, c+48, c+32)
	a = m.M
	d = m.StepsLeft
	bi = *(*int64)(unsafe.Add(a, uint32(c)+64))
	K = e >> 63
	bj = *(*int64)(unsafe.Add(a, uint32(c)+80))
	aB = K ^ bj - K
	x = base.I32_wrap_i64(aB)
	if x < 0 {
		goto p
	}
	V = x
q:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = V
	aC = 63
	*(*int64)(unsafe.Add(a, uint32(S))) = K ^ bi + int64(uint64(e)>>(uint(aC)%64)) + aB<<32>>(uint(aC)%64)
	m.G0 = c + 96
	t = 0
	*(*int64)(unsafe.Add(a, uint32(l4)+24)) = t
	*(*int64)(unsafe.Add(a, uint32(l4)+16)) = t
	*(*int64)(unsafe.Add(a, uint32(l4)+8)) = t
	*(*int64)(unsafe.Add(a, uint32(l4))) = t
	bk = *(*int64)(unsafe.Add(a, uint32(b)+40))
	*(*int64)(unsafe.Add(a, uint32(l4)+32)) = bk
	a2 = *(*int32)(unsafe.Add(a, uint32(b)+48))
	*(*int32)(unsafe.Add(a, uint32(l4)+40)) = a2
	i = 1
	goto a
g:
	E = j - 1
	aZ = base.B2i32(j <= E)
	if v|aZ != 0 {
		goto c
	}
	if j <= E {
		goto r
	}
	ao = E
s:
	if v != 0 {
		goto t
	}
	ap = ao
u:
	w = p + 1000000000
	k = ap
	goto h
r:
	ao = 0
	goto s
t:
	ap = -1
	goto u
i:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8586004
	base.Wasm_trap_unreachable()
	for {
	}
j:
	at = -1
	goto k
l:
	az = at - e
	goto m
n:
	aA = 0 - I
	goto o
p:
	V = x + 1000000000
	goto q
b:
	y = 0
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = y
	u = 0
	*(*int64)(unsafe.Add(a, uint32(b)+24)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = u
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = u
	*(*int64)(unsafe.Add(a, uint32(b))) = u
	br = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = br
	bs = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = bs
	m.StepsLeft = d - 1
	a6 = Fn8290(m, l0, l1, b+88)
	a = m.M
	d = m.StepsLeft
	if a6 == y {
		i = y
		goto a
	}
	Y = b + 96
	aD = *(*int64)(unsafe.Add(a, uint32(b)+88))
	aE = 1000000000
	aF = base.I64_div_s(aD, aE)
	L = aD - aF*aE
	Z = base.I32_wrap_i64(L)
	if L < 0 {
		goto v
	}
	z = Z
w:
	aa = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	q = aa + z
	if base.B2i32(z < 0) == base.B2i32(q < aa) {
		goto x
	}
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
y:
	bb = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	bd = *(*int32)(unsafe.Add(a, uint32(l3)))
	be = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	m.StepsLeft = d - 1
	bf = Fn7838(m, l0, b+40, l1, l2, b, l1+16, l1+24, bb, bc, bd, be, l4)
	a = m.M
	d = m.StepsLeft
	i = bf
	goto a
d:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8612200
	base.Wasm_trap_unreachable()
	for {
	}
v:
	z = Z + 1000000000
	goto w
x:
	aG = L>>63 + aF
	aH = *(*int64)(unsafe.Add(a, uint32(Y)))
	o = aH + aG
	A = base.B2i32(aG < 0) ^ base.B2i32(o < aH)
	if 1000000000 <= q {
		goto z
	}
	if A != 0 {
		goto d
	}
	aK = o
	B = q
A:
	ab = 1000000
	C = base.I32_div_s(B, ab)
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = C
	ac = B - C*ab
	ad = 1000
	ae = base.I32_div_s(ac, ad)
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = ae
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ac - ae*ad
	O = 1000
	f = base.I64_extend_i32_s(C) + aK*O
	aL = base.I64_div_s(f, O)
	h = 63
	aM = 60
	aN = base.I64_rem_s((f-aL*O)>>(uint(h)%64)+aL, aM)
	af = 60
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = base.I32_wrap_i64(aN>>(uint(h)%64))&af + base.I32_wrap_i64(aN)
	aO = 60000
	aP = base.I64_div_s(f, aO)
	aQ = base.I64_rem_s((f-aP*aO)>>(uint(h)%64)+aP, aM)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = base.I32_wrap_i64(aQ>>(uint(h)%64))&af + base.I32_wrap_i64(aQ)
	aR = 3600000
	aS = base.I64_div_s(f, aR)
	aT = base.I64_rem_s((f-aS*aR)>>(uint(h)%64)+aS, int64(24))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = base.I32_wrap_i64(aT>>(uint(h)%64))&24 + base.I32_wrap_i64(aT)
	bt = base.I64_div_u_s(f+46387767571200000, int64(86400000))
	ag = 3
	ah = base.I32_wrap_i64(bt)<<2 | ag
	ai = 146097
	aj = base.I32_div_u_s(ah, ai)
	aU = base.I64_extend_i32_u(ah-aj*ai|ag) * 2939745
	D = base.I32_wrap_i64(aU)
	a8 = base.B2i32(3598247879 < uint32(D))
	*(*int32)(unsafe.Add(a, uint32(b))) = aj*100 + base.I32_wrap_i64(int64(uint64(aU)>>32)) + a8 - 1468000
	a9 = base.I32_div_u_s(D, int32(11758980))
	ak = a9*2141 + 132377
	if 3598247879 < uint32(D) {
		goto B
	}
	al = 1
C:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = int32(uint32(ak)>>16) + al
	ba = base.I32_div_u_s(ak&65535, int32(2141))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ba + 1
	goto y
z:
	N = o + 1
	a7 = base.B2i32(N < o)
	if A|a7 != 0 {
		goto d
	}
	if N < o {
		goto D
	}
	aI = N
E:
	if A != 0 {
		goto F
	}
	aJ = aI
G:
	aK = aJ
	B = q - 1000000000
	goto A
D:
	aI = 0
	goto E
F:
	aJ = 1
	goto G
B:
	al = -11
	goto C
}
func Fn8313(m *base.Module, l0 int32, l1 int32) {
	a := m.M
	var E, am, F, i, e, an, p, d, G, c, ao, q, ap, H, I, r int32
	var aq, J, ar, K, as, L, v, j, N, w, x, O, g, at, P, Q int32
	var h, au, R, av, S, aw, T, ax, U, ay, V, k, W, y, X, az int32
	var l, z, b, aA, aB, f, s, A, n, B, Y, aC, Z, aa, ab, aD int32
	var ac, ad, t, C, aE, o, D, ae, af, aF, ag, ah, ai, aG, aj, ak int32
	var u, al int32
	E = 0
	am = m.G0
	F = 16
	i = am - F
	m.G0 = i
	e = i + 8
	an = m.G0
	p = an - F
	d = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	G = d + 4
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(c) < uint32(G) {
		goto d
	}
	if uint32(c) <= uint32(d) {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	q = ao + d
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(q))))
	H = ap - 48
	if 9 < uint32(H&255) {
		goto d
	}
	I = c - d
	if uint32(I) <= uint32(c) {
		goto m
	}
	r = 0
n:
	if r == 1 {
		goto a
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(q+1))))
	J = aq - 48
	if 9 < uint32(J&255) {
		goto d
	}
	if r == 2 {
		goto a
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(q+2))))
	K = (ar - 48) & 255
	if 9 < uint32(K) {
		goto d
	}
	if r == 3 {
		goto a
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(q+3))))
	L = (as - 48) & 255
	if 9 < uint32(L) {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = G
	v = 10
	*(*int32)(unsafe.Add(a, uint32(e))) = ((J+H*v)&255*v+K)*v + L
e:
	X = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if X != 0 {
		goto o
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+8))
	l = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	z = l + 1
	b = *(*int32)(unsafe.Add(a, uint32(l1)))
	if uint32(b) < uint32(z) {
		f = l
		s = E
		goto i
	}
	if uint32(b) <= uint32(l) {
		goto c
	}
	aA = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA+l))))
	if aB != 45 {
		f = l
		s = E
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = z
	f = z
	s = 1
i:
	A = 767
	n = f + 2
	if uint32(b) < uint32(n) {
		t = A
		goto g
	}
	if uint32(b) <= uint32(f) {
		goto c
	}
	B = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	Y = B + f
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(Y))))
	Z = aC - 48
	if 9 < uint32(Z&255) {
		t = A
		goto g
	}
	aa = b - f
	if uint32(aa) <= uint32(b) {
		goto p
	}
	ab = 0
q:
	if ab == 1 {
		goto c
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(Y+1))))
	ac = aD - 48
	if 9 < uint32(ac&255) {
		t = A
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = n
	ad = ac + Z*10
	if uint32((ad-1)&255) < 12 {
		goto r
	}
	t = 773
g:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = t
f:
	m.G0 = i + 16
	return
a:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
d:
	j = d + 1
	if uint32(c) < uint32(j) {
		goto j
	}
	if uint32(c) <= uint32(d) {
		goto a
	}
	N = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	w = int32(*(*uint8)(unsafe.Add(a, uint32(N+d))))
	switch w - 43 {
	case 0:
		x = p + 14
		goto k
	default:
	case 2:
		goto s
	}
	x = p + 16
k:
	if x-(p+14) == 2 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = j
	O = d + 7
	if uint32(c) < uint32(O) {
		goto b
	}
	if uint32(c) <= uint32(j) {
		goto a
	}
	g = j + N
	at = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	P = at - 48
	if 9 < uint32(P&255) {
		goto b
	}
	Q = c - j
	if uint32(Q) <= uint32(c) {
		goto t
	}
	h = 0
u:
	if h == 1 {
		goto a
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(g+1))))
	R = au - 48
	if 9 < uint32(R&255) {
		goto b
	}
	if h == 2 {
		goto a
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(g+2))))
	S = (av - 48) & 255
	if 9 < uint32(S) {
		goto b
	}
	if h == 3 {
		goto a
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(g+3))))
	T = (aw - 48) & 255
	if 9 < uint32(T) {
		goto b
	}
	if h == 4 {
		goto a
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(g+4))))
	U = (ax - 48) & 255
	if 9 < uint32(U) {
		goto b
	}
	if h == 5 {
		goto a
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(g+5))))
	V = (ay - 48) & 255
	if 9 < uint32(V) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = O
	k = 10
	W = ((((R+P*k)&255*k+S)*k+T)*k+U)*k + V
	if w != 43 {
		goto v
	}
	y = W
w:
	if y|base.B2i32(w == 43) == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 0
	*(*int32)(unsafe.Add(a, uint32(e))) = y
	goto e
m:
	r = I
	goto n
j:
	*(*int64)(unsafe.Add(a, uint32(e))) = 3289944948736
	goto e
s:
	x = p + 15
	goto k
b:
	*(*int64)(unsafe.Add(a, uint32(e))) = 3285649981440
	goto e
t:
	h = Q
	goto u
v:
	y = 0 - W
	goto w
x:
	*(*int64)(unsafe.Add(a, uint32(e))) = 3281355014144
	goto e
c:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
o:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = X
	goto f
r:
	C = f + 3
	if uint32(C) <= uint32(b) {
		goto y
	}
z:
	if s != 0 {
		goto l
	}
	o = n
A:
	D = 768
	ae = o + 2
	if uint32(b) < uint32(ae) {
		u = D
		goto h
	}
	if uint32(b) <= uint32(o) {
		goto c
	}
	af = o + B
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(af))))
	ag = aF - 48
	if 9 < uint32(ag&255) {
		u = D
		goto h
	}
	ah = b - o
	if uint32(ah) <= uint32(b) {
		goto B
	}
	ai = 0
C:
	if ai == 1 {
		goto c
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(af+1))))
	aj = aG - 48
	if 9 < uint32(aj&255) {
		u = D
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ae
	ak = aj + ag*10
	if uint32((ak-1)&255) < 31 {
		goto D
	}
	u = 774
h:
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = u
	goto f
p:
	ab = aa
	goto q
l:
	*(*int64)(unsafe.Add(a, uint32(l0))) = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = 3453153705984
	goto f
E:
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = C
	if s != 0 {
		o = C
		goto A
	}
	goto l
y:
	if uint32(b) <= uint32(n) {
		goto c
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(n+B))))
	if aE == 45 {
		goto E
	}
	goto z
D:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	al = 255
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ad & al
	*(*int32)(unsafe.Add(a, uint32(l0))) = az
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = ak & al
	goto f
B:
	ai = ah
	goto C
}
func Fn8453(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a5, d, a6, s, t, a7, j, a8, a9, ba, L, N, u, bb, bc, bd int32
	var O, be, bf, P, Q, R, bg, bh, bi, S, bj, T, bk, U, bl, bm int32
	var h, v, bn, k, bo, bp, bq, V, W, w, br, bs, bt, X, bu, bv int32
	var Y, Z, aa, bw, bx, by, ab, bz, ac, bA, ad, bB, bC, ae, af, ag int32
	var bD, ah, ai, x, bE, bF, i, bG, bH, aj, ak, q, bI, y, bJ, l int32
	var bK, bL, bM, al, am, z, bN, bO, bP, an, bQ, bR, ao, ap, aq, bS int32
	var bT, bU, ar, bV, as, bW, at, bX, bY, A, bZ, n, b0, b1, b2, au int32
	var av, B, b3, b4, b5, aw, b6, b7, ax, ay, az, b8, b9, ca, aA, cb int32
	var aB, cc, aC, cd, ce, o, C, aD, D, aE, cf, aF, c, cg, e, E int32
	var ch, F, ci, G, aG, H, I, aH, cj, aI, aJ, aK, aL, aM, aN, aO int32
	var f, g, aP, ck, aQ, cl, aR, cm, aS, cn, r, co, cp, cq, cr, aT int32
	var aU, aV, cs, ct, cu, aW, cv, aX, cw, aY, cx, aZ, cy, cz, cA, a0 int32
	var cB, a1, cC, a2, cD, p, J, a3, K, a4 int32
	var cE int64
	_, _, _, _, _ = bg, bw, bS, b8, cy
	a5 = m.G0
	d = a5 - 80
	m.G0 = d
	a6 = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if a6 == 513 {
		goto n
	}
o:
	h = l0 + 44
	v = 0
	bn = m.G0
	k = bn - 16
	m.G0 = k
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = v
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = v
	bo = *(*int32)(unsafe.Add(a, uint32(h)))
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch bp {
	case 0:
		w = 8637602
		goto b
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 80
	m.StepsLeft = b
	return
n:
	s = l0 + 44
	t = 0
	a7 = m.G0
	j = a7 - 16
	m.G0 = j
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = t
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = t
	a8 = *(*int32)(unsafe.Add(a, uint32(s)))
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(s)+8)))
	switch a9 {
	case 0:
		u = 8637602
		goto c
	case 1:
		goto r
	case 2:
		goto s
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bm&1 == 0 {
		goto a
	}
	goto o
c:
	m.StepsLeft = b - 1
	bb = Fn8533(m, a8, u, 8408959, t, l1, j+8, j+12)
	a = m.M
	b = m.StepsLeft
	bc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if bc <= 0 {
		goto u
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bh&4 == 0 {
		goto d
	}
	bi = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	S = bi - 4
	bj = *(*int32)(unsafe.Add(a, uint32(S)))
	T = bj - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto d
	}
	bk = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	U = bk - 4
	if U == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
d:
	bl = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bl)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
v:
	m.G0 = j + 16
	goto t
r:
	u = l0 + 67
	goto c
s:
	ba = *(*int32)(unsafe.Add(a, uint32(s)+32))
	L = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	if L != 0 {
		goto w
	}
	N = 8637602
x:
	u = N
	goto c
w:
	N = L
	goto x
u:
	bd = *(*int32)(unsafe.Add(a, uint32(j)+8))
	O = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if O&1 != 0 {
		goto y
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	P = base.I32_extend16_s(O)
	if P < 0 {
		goto z
	}
	Q = P >> 5
A:
	R = Q
B:
	m.StepsLeft = b - 1
	bg = Fn8759(m, l2, 0, R, bb, 0, bd)
	a = m.M
	b = m.StepsLeft
	goto v
y:
	be = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(be)
	R = 0
	goto B
z:
	Q = bf
	goto A
C:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bC&1 == 0 {
		goto a
	}
	ae = 0
	af = 95
	m.StepsLeft = b - 1
	ag = Fn1014(m, l1, af)
	a = m.M
	b = m.StepsLeft
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(ag))))
	if bD == af {
		goto D
	}
	ah = ae
E:
	if ah != 0 {
		goto F
	}
	ai = 8637602
	x = 0
	m.StepsLeft = b - 1
	bE = Fn8485(m, d+8, ai, x, x, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = l1
	m.StepsLeft = b - 1
	bF = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = bF
	cE = *(*int64)(unsafe.Add(a, uint32(d)+72))
	*(*int64)(unsafe.Add(a, uint32(d))) = cE
	m.StepsLeft = b - 1
	i = Fn8479(m, bE, d, 1)
	a = m.M
	b = m.StepsLeft
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	switch bG {
	case 0:
		q = ai
		goto e
	case 1:
		goto G
	case 2:
		goto H
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b - 1
	br = Fn8533(m, bo, w, 8447456, v, l1, k+8, k+12)
	a = m.M
	b = m.StepsLeft
	bs = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if bs <= 0 {
		goto I
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bx&4 == 0 {
		goto f
	}
	by = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ab = by - 4
	bz = *(*int32)(unsafe.Add(a, uint32(ab)))
	ac = bz - 1
	*(*int32)(unsafe.Add(a, uint32(ab))) = ac
	if ac != 0 {
		goto f
	}
	bA = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ad = bA - 4
	if ad == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, ad)
	a = m.M
	b = m.StepsLeft
f:
	bB = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bB)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
J:
	m.G0 = k + 16
	goto C
p:
	w = l0 + 67
	goto b
q:
	bq = *(*int32)(unsafe.Add(a, uint32(h)+32))
	V = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	if V != 0 {
		goto K
	}
	W = 8637602
L:
	w = W
	goto b
K:
	W = V
	goto L
I:
	bt = *(*int32)(unsafe.Add(a, uint32(k)+8))
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if X&1 != 0 {
		goto M
	}
	bv = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	Y = base.I32_extend16_s(X)
	if Y < 0 {
		goto N
	}
	Z = Y >> 5
O:
	aa = Z
P:
	m.StepsLeft = b - 1
	bw = Fn8759(m, l2, 0, aa, br, 0, bt)
	a = m.M
	b = m.StepsLeft
	goto J
M:
	bu = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bu)
	aa = 0
	goto P
N:
	Z = bv
	goto O
Q:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25543456
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if cD != 2 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if p == 0 {
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(p)+8))
	a3 = 0
	if base.B2i32(J == a3)|base.B2i32(J == 25542640) == a3 {
		goto R
	}
S:
	K = *(*int32)(unsafe.Add(a, uint32(p)+4))
	a4 = 0
	if base.B2i32(K == a4)|base.B2i32(K == 25542640) == a4 {
		goto T
	}
U:
	if p == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto a
D:
	ah = ag
	goto E
F:
	aF = 1
V:
	if base.B2i32(l3 == ae)|base.B2i32(aF == 0) != 0 {
		goto a
	}
	c = d + 8
	cg = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cg)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	if l1 != 0 {
		goto W
	}
g:
	aZ = 0
	m.StepsLeft = b - 1
	cy = Fn8750(m, l2, c, aZ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if cz&4 == aZ {
		goto a
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a0 = cA - 4
	cB = *(*int32)(unsafe.Add(a, uint32(a0)))
	a1 = cB - 1
	*(*int32)(unsafe.Add(a, uint32(a0))) = a1
	if a1 != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	a2 = cC - 4
	if a2 == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	goto a
e:
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+592))
	if bI == 513 {
		goto X
	}
Y:
	A = 0
	bZ = m.G0
	n = bZ - 16
	m.G0 = n
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = A
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = A
	b0 = *(*int32)(unsafe.Add(a, uint32(h)))
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch b1 {
	case 0:
		B = 8637602
		goto h
	case 1:
		goto Z
	case 2:
		goto aa
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
G:
	q = i + 19
	goto e
H:
	bH = *(*int32)(unsafe.Add(a, uint32(i)+28))
	aj = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if aj != 0 {
		goto ab
	}
	ak = 8637602
ac:
	q = ak
	goto e
ab:
	ak = aj
	goto ac
X:
	y = 0
	bJ = m.G0
	l = bJ - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = y
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = y
	bK = *(*int32)(unsafe.Add(a, uint32(h)))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	switch bL {
	case 0:
		z = 8637602
		goto i
	case 1:
		goto ad
	case 2:
		goto ae
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bY&1 == 0 {
		goto Q
	}
	goto Y
i:
	m.StepsLeft = b - 1
	bN = Fn8533(m, bK, z, 8408959, y, q, l+8, l+12)
	a = m.M
	b = m.StepsLeft
	bO = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if bO <= 0 {
		goto ag
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if bT&4 == 0 {
		goto j
	}
	bU = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ar = bU - 4
	bV = *(*int32)(unsafe.Add(a, uint32(ar)))
	as = bV - 1
	*(*int32)(unsafe.Add(a, uint32(ar))) = as
	if as != 0 {
		goto j
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	at = bW - 4
	if at == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
j:
	bX = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bX)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
ah:
	m.G0 = l + 16
	goto af
ad:
	z = l0 + 67
	goto i
ae:
	bM = *(*int32)(unsafe.Add(a, uint32(h)+32))
	al = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if al != 0 {
		goto ai
	}
	am = 8637602
aj:
	z = am
	goto i
ai:
	am = al
	goto aj
ag:
	bP = *(*int32)(unsafe.Add(a, uint32(l)+8))
	an = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if an&1 != 0 {
		goto ak
	}
	bR = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ao = base.I32_extend16_s(an)
	if ao < 0 {
		goto al
	}
	ap = ao >> 5
am:
	aq = ap
an:
	m.StepsLeft = b - 1
	bS = Fn8759(m, l2, 0, aq, bN, 0, bP)
	a = m.M
	b = m.StepsLeft
	goto ah
ak:
	bQ = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(bQ)
	aq = 0
	goto an
al:
	ap = bR
	goto am
ao:
	*(*int32)(unsafe.Add(a, uint32(i))) = 25543456
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(i)+4)))
	if ce != 2 {
		goto k
	}
	o = *(*int32)(unsafe.Add(a, uint32(i)+28))
	if o == 0 {
		goto k
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aD = 0
	if base.B2i32(C == aD)|base.B2i32(C == 25542640) == aD {
		goto ap
	}
aq:
	D = *(*int32)(unsafe.Add(a, uint32(o)+4))
	aE = 0
	if base.B2i32(D == aE)|base.B2i32(D == 25542640) == aE {
		goto ar
	}
as:
	if o == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
k:
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	aF = cf & 1
	goto V
h:
	m.StepsLeft = b - 1
	b3 = Fn8533(m, b0, B, 8447456, A, q, n+8, n+12)
	a = m.M
	b = m.StepsLeft
	b4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if b4 <= 0 {
		goto at
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+4)))
	if b9&4 == 0 {
		goto l
	}
	ca = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aA = ca - 4
	cb = *(*int32)(unsafe.Add(a, uint32(aA)))
	aB = cb - 1
	*(*int32)(unsafe.Add(a, uint32(aA))) = aB
	if aB != 0 {
		goto l
	}
	cc = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	aC = cc - 4
	if aC == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
l:
	cd = 1
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(cd)
	*(*int64)(unsafe.Add(a, uint32(l2)+12)) = 0
au:
	m.G0 = n + 16
	goto ao
Z:
	B = l0 + 67
	goto h
aa:
	b2 = *(*int32)(unsafe.Add(a, uint32(h)+32))
	au = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if au != 0 {
		goto av
	}
	av = 8637602
aw:
	B = av
	goto h
av:
	av = au
	goto aw
at:
	b5 = *(*int32)(unsafe.Add(a, uint32(n)+8))
	aw = int32(*(*uint16)(unsafe.Add(a, uint32(l2)+4)))
	if aw&1 != 0 {
		goto ax
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	ax = base.I32_extend16_s(aw)
	if ax < 0 {
		goto ay
	}
	ay = ax >> 5
az:
	az = ay
aA:
	m.StepsLeft = b - 1
	b8 = Fn8759(m, l2, 0, az, b3, 0, b5)
	a = m.M
	b = m.StepsLeft
	goto au
ax:
	b6 = 2
	*(*uint16)(unsafe.Add(a, uint32(l2)+4)) = uint16(b6)
	az = 0
	goto aA
ay:
	ay = b7
	goto az
ap:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto aq
ar:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto as
W:
	m.StepsLeft = b - 1
	e = Fn1018(m, l1)
	a = m.M
	b = m.StepsLeft
	E = 0
	m.StepsLeft = b - 1
	ch = Fn8754(m, c, e, e, E, E, E)
	a = m.M
	b = m.StepsLeft
	F = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if ch != 0 {
		goto aB
	}
	if F&4 == 0 {
		goto m
	}
	cu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aW = cu - 4
	cv = *(*int32)(unsafe.Add(a, uint32(aW)))
	aX = cv - 1
	*(*int32)(unsafe.Add(a, uint32(aW))) = aX
	if aX != 0 {
		goto m
	}
	cw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aY = cw - 4
	if aY == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, aY)
	a = m.M
	b = m.StepsLeft
m:
	cx = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cx)
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = 0
	goto g
aB:
	if 0 < e {
		goto aC
	}
	aV = F
aD:
	cs = aV&31 | e<<5
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(cs)
	goto g
aE:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = e
	ct = aU | 65504
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(ct)
	goto g
aC:
	ci = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if F&2 != 0 {
		goto aF
	}
	G = ci
aG:
	aG = e & 7
	if aG == 0 {
		goto aH
	}
	H = l1
	I = G
	aH = aG
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(H))))
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(cj)
	aI = I + 2
	aJ = 1
	aK = H + aJ
	aL = aH - aJ
	if aL != 0 {
		H = aK
		I = aI
		aH = aL
		goto aI
	}
	aM = aK
	aN = aI
	aO = e & -8
aJ:
	if 8 <= uint32(e) {
		goto aK
	}
aL:
	aU = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if 1023 < uint32(e) {
		goto aE
	}
	aV = aU
	goto aD
aF:
	G = d + 14
	goto aG
aH:
	aM = l1
	aN = G
	aO = e
	goto aJ
aK:
	f = aM
	g = aN
	aP = aO + 8
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint16)(unsafe.Add(a, uint32(g))) = uint16(ck)
	aQ = 2
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(f+1))))
	*(*uint16)(unsafe.Add(a, uint32(g+aQ))) = uint16(cl)
	aR = 4
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(f+aQ))))
	*(*uint16)(unsafe.Add(a, uint32(g+aR))) = uint16(cm)
	aS = 6
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(f+3))))
	*(*uint16)(unsafe.Add(a, uint32(g+aS))) = uint16(cn)
	r = 8
	co = int32(*(*uint8)(unsafe.Add(a, uint32(f+aR))))
	*(*uint16)(unsafe.Add(a, uint32(g+r))) = uint16(co)
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(f+5))))
	*(*uint16)(unsafe.Add(a, uint32(g+10))) = uint16(cp)
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(f+aS))))
	*(*uint16)(unsafe.Add(a, uint32(g+12))) = uint16(cq)
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(f+7))))
	*(*uint16)(unsafe.Add(a, uint32(g+14))) = uint16(cr)
	aT = aP - r
	if r < aT {
		f = f + r
		g = g + 16
		aP = aT
		goto aM
	}
	goto aL
R:
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
	goto S
T:
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	goto U
}
func Fn8478(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, d, E, q, c, g, F, r, G, h, e, s, t, i, u, H int32
	var v, I, j, f, k, w, l, x, y, z, n, A, J, K, L, N int32
	var o, B, p, C, O, P, Q, R, S int32
	var T, U, V, W, X int64
	D = m.G0
	d = D - 16
	m.G0 = d
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch E {
	case 0:
		goto a
	case 1:
		goto d
	case 2:
		goto e
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = d + 16
	m.StepsLeft = b
	return
d:
	U = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = U
	V = *(*int64)(unsafe.Add(a, uint32(l1)+16))
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = V
	W = *(*int64)(unsafe.Add(a, uint32(l1)+8))
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = W
	X = *(*int64)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(l0))) = X
	goto a
e:
	q = 0
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = q
	m.StepsLeft = b - 1
	c = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if c == q {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(l1)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	F = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = F
	r = d + 12
	G = *(*int32)(unsafe.Add(a, uint32(r)))
	if 0 < G {
		goto c
	}
	h = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if h == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	e = Fn1018(m, h)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		goto g
	}
	s = e + 1
	if s == 0 {
		goto h
	}
	m.StepsLeft = b - 1
	i = Fn1061(m, s)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = i
	if i == 0 {
		goto b
	}
	u = i
i:
	if e != 0 {
		goto j
	}
k:
	H = *(*int32)(unsafe.Add(a, uint32(c)+4))
	v = 0
	*(*uint8)(unsafe.Add(a, uint32(H+e))) = uint8(v)
	I = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if I == v {
		goto b
	}
	j = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if j == 0 {
		goto c
	}
	m.StepsLeft = b - 1
	f = Fn1018(m, j)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto l
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+8))
	x = 0
	if base.B2i32(l == x)|base.B2i32(l == 25542640) == x {
		goto m
	}
n:
	y = f + 1
	if y == 0 {
		goto o
	}
	m.StepsLeft = b - 1
	n = Fn1061(m, y)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = n
	if n == 0 {
		goto b
	}
	A = n
p:
	if f != 0 {
		goto q
	}
r:
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	K = 0
	*(*uint8)(unsafe.Add(a, uint32(J+f))) = uint8(K)
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if L != 0 {
		goto c
	}
b:
	*(*int32)(unsafe.Add(a, uint32(r))) = 7
c:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c
	N = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if 0 < N {
		goto s
	}
	O = 2
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(O)
	P = *(*int32)(unsafe.Add(a, uint32(l1)+9))
	*(*int32)(unsafe.Add(a, uint32(l0)+9)) = P
	T = *(*int64)(unsafe.Add(a, uint32(l1)+1))
	*(*int64)(unsafe.Add(a, uint32(l0)+1)) = T
	Q = *(*int32)(unsafe.Add(a, uint32(l1)+13))
	*(*int32)(unsafe.Add(a, uint32(l0)+13)) = Q
	R = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+17)))
	*(*uint16)(unsafe.Add(a, uint32(l0)+17)) = uint16(R)
	S = *(*int32)(unsafe.Add(a, uint32(l1)+19))
	*(*int32)(unsafe.Add(a, uint32(l0)+19)) = S
	goto a
f:
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = 0
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 0
	goto b
h:
	t = 25542640
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = t
	u = t
	goto i
j:
	base.MemoryCopy(m, u, h, e)
	goto k
l:
	k = *(*int32)(unsafe.Add(a, uint32(c)+8))
	w = 0
	if base.B2i32(k == w)|base.B2i32(k == 25542640) == w {
		goto t
	}
u:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 0
	goto b
t:
	m.StepsLeft = b - 1
	Fn1062(m, k)
	a = m.M
	b = m.StepsLeft
	goto u
m:
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto n
o:
	z = 25542640
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = z
	A = z
	goto p
q:
	base.MemoryCopy(m, A, j, f)
	goto r
s:
	o = *(*int32)(unsafe.Add(a, uint32(c)+8))
	B = 0
	if base.B2i32(o == B)|base.B2i32(o == 25542640) == B {
		goto v
	}
w:
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	C = 0
	if base.B2i32(p == C)|base.B2i32(p == 25542640) == C {
		goto x
	}
y:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	goto a
v:
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
	goto y
}
func Fn8669(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, o, c, f, O, g, h, u, P, i, v, w, p, Q, j, k int32
	var x, l, d, R, S, T, q, U, V, W, y, X, n, z, A, B int32
	var Y, C, r, D, E, F, G, H, Z, I, J, aa, ab, ac, K, s int32
	var ad, L, ae, N, af, ag, ah, t int32
	_ = Q
	e = 0
	if e < l1 {
		goto e
	}
	o = e
f:
	if 1114111 <= o {
		goto g
	}
	c = o
h:
	f = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	O = *(*int32)(unsafe.Add(a, uint32(f)))
	if O <= c {
		goto i
	}
	d = e
j:
	R = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if R|S != 0 {
		goto a
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if T&1 != 0 {
		goto a
	}
	q = f + d<<2
	U = *(*int32)(unsafe.Add(a, uint32(q)))
	if U-1 == c {
		goto k
	}
	if d <= 0 {
		goto c
	}
	J = q - 4
	aa = *(*int32)(unsafe.Add(a, uint32(J)))
	if c != aa {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = c + 1
b:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if t == 0 {
		goto a
	}
	if t != 25542640 {
		goto l
	}
m:
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = 0
a:
	m.StepsLeft = b
	return l0
e:
	o = l1
	goto f
g:
	c = 1114111
	goto h
i:
	g = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h = g - 1
	u = 2
	if base.B2i32(g == u)|base.B2i32(g < u) != 0 {
		l = h
		goto d
	}
	P = *(*int32)(unsafe.Add(a, uint32(f+g<<2-8)))
	if P <= c {
		l = h
		goto d
	}
	i = int32(uint32(h) >> 1)
	v = h
	w = e
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	p = *(*int32)(unsafe.Add(a, uint32(f+i<<2)))
	Q = base.B2i32(c < p)
	if c < p {
		goto o
	}
	j = i
p:
	if c < p {
		goto q
	}
	k = v
r:
	x = int32(uint32(j+k) >> 1)
	if j != x {
		i = x
		v = k
		w = j
		goto n
	}
	l = k
d:
	if l&1 != 0 {
		goto a
	}
	d = l
	goto j
o:
	j = w
	goto p
q:
	k = i
	goto r
k:
	*(*int32)(unsafe.Add(a, uint32(q))) = c
	if 1114111 <= l1 {
		goto s
	}
t:
	if d <= 0 {
		goto b
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	z = d << 2
	A = n + z
	B = A - 4
	Y = *(*int32)(unsafe.Add(a, uint32(B)))
	if c != Y {
		goto b
	}
	C = A + 4
	r = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if uint32(C) < uint32(n+r<<2) {
		goto u
	}
	I = r
v:
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = I - 2
	goto b
s:
	V = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	W = Fn8667(m, l0, V+1)
	a = m.M
	b = m.StepsLeft
	if W == 0 {
		goto a
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = y + 1
	X = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(X+y<<2))) = 1114112
	goto t
u:
	D = n + z
	E = D + 8
	F = r<<2 + n
	if uint32(F) < uint32(E) {
		goto w
	}
	G = F
x:
	H = (G-D-5)&-4 + 4
	if H != 0 {
		goto y
	}
z:
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	I = Z
	goto v
w:
	G = E
	goto x
y:
	base.MemoryCopy(m, B, C, H)
	goto z
c:
	ab = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m.StepsLeft = b - 1
	ac = Fn8667(m, l0, ab+2)
	a = m.M
	b = m.StepsLeft
	if ac == 0 {
		goto a
	}
	K = 2
	s = d << (uint(K) % 32)
	ad = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	L = (ad - d) << (uint(K) % 32)
	if L != 0 {
		goto A
	}
B:
	af = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(af+s))) = c
	ag = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(ag+s+4))) = c + 1
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = ah + 2
	goto b
A:
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	N = ae + s
	base.MemoryCopy(m, N+8, N, L)
	goto B
l:
	m.StepsLeft = b - 1
	Fn1062(m, t)
	a = m.M
	b = m.StepsLeft
	goto m
}
func Fn8717(m *base.Module, l0 int32, l1 int32) {
	g := m.StepsLeft
	a := m.M
	var e, h, H, l, n, I, o, s, c, t, u, v, J, f, i, K int32
	var p, j, L, q, w, d, x, y, z, k, N, b, O, A, P, B int32
	var C, D, Q, E, R, F, r, G, S int32
	if l1&4 == 0 {
		goto b
	}
c:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	e = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if e != 0 {
		goto e
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(J)+4))
	i = *(*int32)(unsafe.Add(a, uint32(l0)))
	K = *(*int32)(unsafe.Add(a, uint32(i)+8))
	p = int32(*(*int16)(unsafe.Add(a, uint32(i)+4)))
	if p < 0 {
		goto f
	}
	j = p >> 5
g:
	if base.B2i32(j <= f)|base.B2i32(uint32(j) <= uint32(f)) != 0 {
		goto b
	}
	L = *(*int32)(unsafe.Add(a, uint32(i)+16))
	if p&2 != 0 {
		goto h
	}
	q = L
i:
	w = q + f<<1
	d = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if d&63488 != 55296 {
		k = d
		goto d
	}
	if d&1024 == 0 {
		goto j
	}
	if f <= 0 {
		b = d
		goto a
	}
	z = int32(*(*uint16)(unsafe.Add(a, uint32(w-2))))
	if z&64512 != 55296 {
		b = d
		goto a
	}
	b = d + z<<10 - 56613888
a:
	if base.B2i32(uint32(b-8234) < 4294967268)|base.B2i32(uint32(b-8208) < 24) != 0 {
		goto b
	}
k:
	if e != 0 {
		goto l
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	Q = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = Q + 1
	E = *(*int32)(unsafe.Add(a, uint32(l0)))
	R = *(*int32)(unsafe.Add(a, uint32(E)+8))
	F = int32(*(*int16)(unsafe.Add(a, uint32(E)+4)))
	if F < 0 {
		goto m
	}
	r = F >> 5
n:
	G = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if S <= r {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = r
	goto c
b:
	m.StepsLeft = g
	return
d:
	if 255 < uint32(k) {
		b = k
		goto a
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(k)+uint32(_consts[76]))))
	if N&4 == 0 {
		goto b
	}
	goto k
e:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	H = *(*int32)(unsafe.Add(a, uint32(e)+8))
	l = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if l < 0 {
		goto o
	}
	n = l >> 5
p:
	if uint32(n) <= uint32(h) {
		goto b
	}
	I = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if l&2 != 0 {
		goto q
	}
	o = I
r:
	s = o + h<<1
	c = int32(*(*uint16)(unsafe.Add(a, uint32(s))))
	if c&63488 != 55296 {
		k = c
		goto d
	}
	if c&1024 == 0 {
		goto s
	}
	if h <= 0 {
		b = c
		goto a
	}
	v = int32(*(*uint16)(unsafe.Add(a, uint32(s-2))))
	if v&64512 != 55296 {
		b = c
		goto a
	}
	b = c + v<<10 - 56613888
	goto a
o:
	n = H
	goto p
q:
	o = e + 6
	goto r
s:
	t = h + 1
	if t == n {
		b = c
		goto a
	}
	u = int32(*(*uint16)(unsafe.Add(a, uint32(o+t<<1))))
	if u&64512 != 56320 {
		b = c
		goto a
	}
	b = c<<10 + u - 56613888
	goto a
f:
	j = K
	goto g
h:
	q = i + 6
	goto i
j:
	x = f + 1
	if x == j {
		b = d
		goto a
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(q+x<<1))))
	if y&64512 != 56320 {
		b = d
		goto a
	}
	b = d<<10 + y - 56613888
	goto a
l:
	O = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	A = O + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = A
	P = *(*int32)(unsafe.Add(a, uint32(e)+8))
	B = int32(*(*int16)(unsafe.Add(a, uint32(e)+4)))
	if B < 0 {
		goto t
	}
	C = B >> 5
u:
	if A != C {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = 0
	goto c
t:
	C = P
	goto u
m:
	r = R
	goto n
}
func Fn8777(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var aw, ax, ay, bK, az, A, aA, t, T, h, bL, aB, B, aC, U, aD int32
	var V, aE, W, aF, bM, aG, C, aH, u, aI, aJ, aK, v, X, w, D int32
	var aL, bN, Y, E, aM, aN, F, Z, aO, bO, aa, aP, bP, ab, ac, bQ int32
	var G, aQ, aR, ad, c, aS, f, i, x, p, H, ae, j, aT, af, I int32
	var aU, aV, aW, aX, aY, ag, bR, bS, bT, aZ, a0, a1, ah, a2, ai, a3 int32
	var bU, y, d, a4, a5, a6, a7, aj, a8, a9, ba, bb, ak, bc, bd, be int32
	var bf, bg, al, q, bh, J, bV, bW, bi, am, bj, z, k, K, bk, bX int32
	var bl, bm, l, an, bn, L, bo, bp, o, ao, ap, aq, N, bq, bY, br int32
	var bZ, b0, b1, O, bs, bt, bu, bv, bw, n, b2, b3, bx, b4, ar, by int32
	var bz, g, as, at, b5, P, b6, b7, bA, Q, b8, b9, ca, e, r, s int32
	var R, cb, bB, bC, cc, bD, S, bE, bF, au, bG, bH, bI, bJ, cd, av int32
	_ = cd
	aw = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if aw&1 != 0 {
		goto b
	}
	ax = int32(*(*uint16)(unsafe.Add(b, uint32(l2)+4)))
	if ax&1 != 0 {
		goto b
	}
	ay = int32(*(*uint16)(unsafe.Add(b, uint32(l4)+4)))
	if ay&1|base.B2i32(l3 < 0) != 0 {
		goto b
	}
	bK = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	az = base.I32_extend16_s(ax)
	if az < 0 {
		goto p
	}
	A = az >> 5
q:
	aA = 0
	if A <= aA {
		goto r
	}
	t = aA
s:
	T = A - t
	if l3 < T {
		goto t
	}
	h = T
u:
	if h == 0 {
		goto b
	}
	bL = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	aB = base.I32_extend16_s(aw)
	if aB < 0 {
		goto v
	}
	B = aB >> 5
w:
	aC = 0
	if B <= aC {
		goto x
	}
	U = aC
y:
	aD = B - U
	if l1 < aD {
		goto z
	}
	V = aD
A:
	aE = 0
	if aE <= l1 {
		goto B
	}
	W = aE
C:
	aF = 0
	if base.B2i32(W <= aF)|base.B2i32(W < h)|base.B2i32(T < aF) != 0 {
		goto b
	}
	bM = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	aG = base.I32_extend16_s(ay)
	if aG < 0 {
		goto D
	}
	C = aG >> 5
E:
	aH = 0
	if C <= aH {
		goto F
	}
	u = aH
G:
	aI = C - u
	if l5 < aI {
		goto H
	}
	aJ = aI
I:
	aK = 0
	if aK <= l5 {
		goto J
	}
	v = aK
K:
	X = 6
	w = U
	D = V
L:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aL = int32(*(*uint16)(unsafe.Add(b, uint32(l2)+4)))
	if aL&1 != 0 {
		goto b
	}
	bN = *(*int32)(unsafe.Add(b, uint32(l2)+8))
	Y = base.I32_extend16_s(aL)
	if Y < 0 {
		goto M
	}
	E = Y >> 5
N:
	if t < E {
		goto O
	}
	aM = E
P:
	aN = 0
	if aN <= t {
		goto Q
	}
	F = aN
R:
	Z = E - F
	aO = 0
	if base.B2i32(Z <= aO)|base.B2i32(F < aO) != 0 {
		goto b
	}
	bO = *(*int32)(unsafe.Add(b, uint32(l2)+16))
	if Y&2 != 0 {
		goto S
	}
	aa = bO
T:
	if aa == 0 {
		goto b
	}
	aP = int32(*(*uint16)(unsafe.Add(b, uint32(l0)+4)))
	if aP&1 != 0 {
		goto b
	}
	bP = *(*int32)(unsafe.Add(b, uint32(l0)+16))
	ab = base.I32_extend16_s(aP)
	if ab&2 != 0 {
		goto U
	}
	ac = bP
V:
	bQ = *(*int32)(unsafe.Add(b, uint32(l0)+8))
	if ab < 0 {
		goto W
	}
	G = ab >> 5
X:
	if w < G {
		goto Y
	}
	aQ = G
Z:
	aR = 0
	if aR <= w {
		goto aa
	}
	ad = aR
ab:
	c = ac + ad<<1
	aS = G - ad
	if D < aS {
		goto ac
	}
	f = aS
ad:
	i = aa + F<<1
	if h < Z {
		goto ae
	}
	x = Z
af:
	if base.B2i32(i == 0)|base.B2i32(x < -1) != 0 {
		r = c
		goto e
	}
	if base.B2i32(c == 0)|base.B2i32(f < -1) != 0 {
		goto a
	}
	if f&x < 0 {
		goto ag
	}
	if x < 0 {
		goto ah
	}
	y = x
ai:
	if y == 0 {
		r = c
		goto e
	}
	d = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	if base.B2i32(d&-2048 == 55296)|base.B2i32(y != 1) == 0 {
		goto aj
	}
	l = y << 1
	if f < 0 {
		goto ak
	}
	if f < y {
		goto a
	}
	by = f << 1
	if by == l-2 {
		goto a
	}
	bz = c + by
	g = c
	as = c + l
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	at = g + 2
	b5 = int32(*(*uint16)(unsafe.Add(b, uint32(g))))
	if b5 != d {
		goto h
	}
	if l != 2 {
		goto am
	}
	Q = at
an:
	if base.B2i32(d&64512 != 56320)|base.B2i32(c == g) == 0 {
		goto ao
	}
ap:
	if Q == bz {
		e = g
		goto c
	}
	b9 = int32(*(*uint16)(unsafe.Add(b, uint32(Q-2))))
	if b9&-1024 != 55296 {
		e = g
		goto c
	}
	ca = int32(*(*uint16)(unsafe.Add(b, uint32(Q))))
	if ca&64512 != 56320 {
		e = g
		goto c
	}
h:
	if at != bz-l+2 {
		g = at
		as = as + 2
		goto al
	}
a:
	e = 0
c:
	s = e
g:
	if s == 0 {
		goto b
	}
	R = (s - ac) >> 1
	if R < 0 {
		goto b
	}
	cb = *(*int32)(unsafe.Add(b, uint32(l4)+16))
	bB = int32(*(*uint16)(unsafe.Add(b, uint32(l4)+4)))
	if bB&2 != 0 {
		goto aq
	}
	bC = cb
ar:
	cc = *(*int32)(unsafe.Add(b, uint32(l4)+8))
	bD = base.I32_extend16_s(bB)
	if bD < 0 {
		goto as
	}
	S = bD >> 5
at:
	if u < S {
		goto au
	}
	bE = S
av:
	bF = 0
	if bF <= u {
		goto aw
	}
	au = bF
ax:
	bG = S - au
	if v < bG {
		goto ay
	}
	bH = bG
az:
	bI = 0
	if bI <= v {
		goto aA
	}
	bJ = bI
aB:
	m.StepsLeft = a - 1
	cd = Fn8759(m, l0, R, h, bC, au, bJ)
	b = m.M
	a = m.StepsLeft
	av = w + D - (h + R)
	if av <= 0 {
		goto b
	}
	if h <= av {
		w = v + R
		D = av
		goto L
	}
b:
	m.StepsLeft = a
	return
p:
	A = bK
	goto q
r:
	t = A
	goto s
t:
	h = l3
	goto u
v:
	B = bL
	goto w
x:
	U = B
	goto y
z:
	V = l1
	goto A
B:
	W = V
	goto C
D:
	C = bM
	goto E
F:
	u = C
	goto G
H:
	aJ = l5
	goto I
J:
	v = aJ
	goto K
M:
	E = bN
	goto N
O:
	aM = t
	goto P
Q:
	F = aM
	goto R
S:
	aa = l2 + X
	goto T
U:
	ac = l0 + X
	goto V
W:
	G = bQ
	goto X
Y:
	aQ = w
	goto Z
aa:
	ad = aQ
	goto ab
ac:
	f = D
	goto ad
ae:
	x = h
	goto af
e:
	s = r
	goto g
ag:
	p = int32(*(*uint16)(unsafe.Add(b, uint32(i))))
	if p == 0 {
		r = c
		goto e
	}
	H = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	ae = int32(*(*uint16)(unsafe.Add(b, uint32(i)+2)))
	if ae|base.B2i32(p&63488 == 55296) == 0 {
		goto aC
	}
	if H&65535 == 0 {
		goto a
	}
	j = c
	aT = H
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = j + 2
	if aT&65535 != p {
		goto i
	}
	if ae != 0 {
		goto aE
	}
	ag = af
aF:
	if base.B2i32(p&64512 != 56320)|base.B2i32(c == j) == 0 {
		goto aG
	}
aH:
	bS = int32(*(*uint16)(unsafe.Add(b, uint32(ag-2))))
	if bS&64512 != 55296 {
		e = j
		goto c
	}
	bT = int32(*(*uint16)(unsafe.Add(b, uint32(ag))))
	if bT&64512 != 56320 {
		e = j
		goto c
	}
i:
	aZ = int32(*(*uint16)(unsafe.Add(b, uint32(af))))
	if aZ != 0 {
		j = af
		aT = aZ
		goto aD
	}
	goto a
aI:
	a0 = c
	a1 = H
aJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if a1&65535 == 0 {
		goto a
	}
	ah = a0 + 2
	a2 = int32(*(*uint16)(unsafe.Add(b, uint32(ah))))
	if a2 != p {
		a0 = ah
		a1 = a2
		goto aJ
	}
	e = ah
	goto c
aC:
	if H&65535 != p {
		goto aI
	}
	r = c
	goto e
aE:
	I = 2
	aU = ae
aK:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aV = int32(*(*uint16)(unsafe.Add(b, uint32(j+I))))
	if aV == 0 {
		goto a
	}
	if aV != aU&65535 {
		goto i
	}
	aW = 2
	aX = I + aW
	aY = int32(*(*uint16)(unsafe.Add(b, uint32(i+I+aW))))
	if aY != 0 {
		I = aX
		aU = aY
		goto aK
	}
	ag = j + aX
	goto aF
aG:
	bR = int32(*(*uint16)(unsafe.Add(b, uint32(j-2))))
	if bR&64512 == 55296 {
		goto i
	}
	goto aH
ah:
	ai = 0
aL:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a3 = ai + 2
	bU = int32(*(*uint16)(unsafe.Add(b, uint32(i+ai))))
	if bU != 0 {
		ai = a3
		goto aL
	}
	y = (a3 - 2) >> 1
	goto ai
aj:
	if f < 0 {
		goto aM
	}
	if f == 0 {
		goto a
	}
	K = c
	bk = f << 1
aN:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bX = int32(*(*uint16)(unsafe.Add(b, uint32(K))))
	if d == bX {
		r = K
		goto e
	}
	bl = 2
	bm = bk - bl
	if bm != 0 {
		K = K + bl
		bk = bm
		goto aN
	}
	goto a
aM:
	if d&63488 != 55296 {
		goto aO
	}
	a9 = 0
	if c == a9 {
		k = a9
		goto d
	}
	ba = 0
	bb = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if bb == ba {
		k = ba
		goto d
	}
	ak = c + 2
	if bb == d {
		goto aP
	}
	be = 0
	bf = int32(*(*uint16)(unsafe.Add(b, uint32(ak))))
	if bf == be {
		k = be
		goto d
	}
	bg = bf
	al = d & 56320
aQ:
	q = c
	bh = bg
	J = ak
aR:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bh != d {
		goto k
	}
	if al == 55296 {
		goto aS
	}
	if al != 56320 {
		k = J
		goto d
	}
	bV = int32(*(*uint16)(unsafe.Add(b, uint32(q))))
	if bV&64512 == 55296 {
		goto k
	}
	k = J
d:
	s = k
	goto g
f:
	k = z
	goto d
aO:
	a4 = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if a4 == d {
		z = c
		goto f
	}
	a5 = c
	a6 = a4
aT:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	a7 = 0
	if a6 == a7 {
		k = a7
		goto d
	}
	aj = a5 + 2
	a8 = int32(*(*uint16)(unsafe.Add(b, uint32(aj))))
	if a8 != d {
		a5 = aj
		a6 = a8
		goto aT
	}
	z = aj
	goto f
aP:
	bc = 55296
	if d&56320 != bc {
		z = c
		goto f
	}
	bd = int32(*(*uint16)(unsafe.Add(b, uint32(ak))))
	if bd&64512 == 56320 {
		bg = bd
		al = bc
		goto aQ
	}
	z = c
	goto f
aU:
	k = 0
	goto d
l:
	bj = 2
	if am != 0 {
		q = q + bj
		bh = am
		J = J + bj
		goto aR
	}
	goto aU
aS:
	bi = int32(*(*uint16)(unsafe.Add(b, uint32(q+4))))
	if bi&64512 == 56320 {
		am = bi
		goto l
	}
	z = q + 2
	goto f
k:
	bW = int32(*(*uint16)(unsafe.Add(b, uint32(q+4))))
	am = bW
	goto l
ak:
	an = int32(*(*uint16)(unsafe.Add(b, uint32(c))))
	if an == 0 {
		goto a
	}
	bn = 2
	L = c + bn
	if l != bn {
		goto aV
	}
	if an == d {
		goto aW
	}
	bt = int32(*(*uint16)(unsafe.Add(b, uint32(L))))
	if bt != 0 {
		bv = bt
		goto m
	}
	goto a
aV:
	bo = c + l
	bp = an
	o = c
	ao = L
	ap = bo
	aq = bo - 2
aX:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bp&65535 != d {
		goto j
	}
	N = 2
aY:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	bq = int32(*(*uint16)(unsafe.Add(b, uint32(o+N))))
	if bq == 0 {
		goto a
	}
	bY = int32(*(*uint16)(unsafe.Add(b, uint32(i+N))))
	if bq != bY {
		goto j
	}
	br = N + 2
	if l != br {
		N = br
		goto aY
	}
	if base.B2i32(c == o)|base.B2i32(d&64512 != 56320) == 0 {
		goto aZ
	}
a0:
	b0 = int32(*(*uint16)(unsafe.Add(b, uint32(aq))))
	if b0&64512 != 55296 {
		e = o
		goto c
	}
	b1 = int32(*(*uint16)(unsafe.Add(b, uint32(ap))))
	if b1&64512 != 56320 {
		e = o
		goto c
	}
j:
	O = 2
	bs = int32(*(*uint16)(unsafe.Add(b, uint32(ao))))
	if bs != 0 {
		bp = bs
		o = o + O
		ao = ao + O
		ap = ap + O
		aq = aq + O
		goto aX
	}
	goto a
aZ:
	bZ = int32(*(*uint16)(unsafe.Add(b, uint32(o-2))))
	if bZ&64512 == 55296 {
		goto j
	}
	goto a0
m:
	bw = bv
	n = L
a1:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	if bw&65535 != d {
		goto n
	}
	if base.B2i32(d&64512 != 56320) == 0 {
		goto a2
	}
a3:
	b3 = int32(*(*uint16)(unsafe.Add(b, uint32(n))))
	if b3&64512 != 55296 {
		goto a4
	}
	bx = int32(*(*uint16)(unsafe.Add(b, uint32(n+2))))
	if bx&64512 == 56320 {
		ar = bx
		goto o
	}
	s = n
	goto g
a5:
	bu = int32(*(*uint16)(unsafe.Add(b, uint32(L))))
	if bu&64512 != 56320 {
		e = c
		goto c
	}
	bv = bu
	goto m
aW:
	if d&64512 == 55296 {
		goto a5
	}
	r = c
	goto e
o:
	if ar&65535 != 0 {
		bw = ar
		n = n + 2
		goto a1
	}
	goto a
n:
	b4 = int32(*(*uint16)(unsafe.Add(b, uint32(n+2))))
	ar = b4
	goto o
a2:
	b2 = int32(*(*uint16)(unsafe.Add(b, uint32(n-2))))
	if b2&64512 == 55296 {
		goto n
	}
	goto a3
a4:
	s = n
	goto g
am:
	P = 2
a6:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b6 = int32(*(*uint16)(unsafe.Add(b, uint32(g+P))))
	b7 = int32(*(*uint16)(unsafe.Add(b, uint32(i+P))))
	if b6 != b7 {
		goto h
	}
	bA = P + 2
	if l != bA {
		P = bA
		goto a6
	}
	Q = as
	goto an
ao:
	b8 = int32(*(*uint16)(unsafe.Add(b, uint32(g-2))))
	if b8&64512 == 55296 {
		goto h
	}
	goto ap
aq:
	bC = l4 + X
	goto ar
as:
	S = cc
	goto at
au:
	bE = u
	goto av
aw:
	au = bE
	goto ax
ay:
	bH = v
	goto az
aA:
	bJ = bH
	goto aB
}
func Fn8866(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var H, j, c, aH, T, h, aI, f, aJ, I, U, V, W, aK, aL, aM int32
	var aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, s, o, J, X, aX, aY int32
	var e, n, Y, K, aZ, Z, a0, a1, a2, a3, L, a4, aa, d, i, N int32
	var a5, t, p, ab, a6, u, ac, a7, a8, ad, a9, ae, af, O, v, ba int32
	var ag, ah, ai, aj, ak, w, x, al, y, bb, am, z, bc, an, P, ao int32
	var bd, be, ap, aq, ar, bf, bg, as, bh, k, q, bi, l, bj, at, bk int32
	var A, bl, bm, au, av, g, aw, r, Q, B, ax, C, ay, D, az, R int32
	var bn, aA, aB, E, F, bo, aC, S, aD, G, aE, bp, aF, bq, aG int32
	_, _, _ = aR, aV, bn
	H = 0
	j = m.G0
	c = j + -64
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l3)+52)) = H
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = H
	aH = *(*int32)(unsafe.Add(a, uint32(l3)))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(H)
	if l1 != 0 {
		goto l
	}
	as = 0
m:
	if as != 0 {
		goto h
	}
	bh = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	if bh != 0 {
		goto c
	}
h:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = k
	q = j + -60
	bi = m.G0
	l = bi - 16
	m.G0 = l
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = k
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(q)+8)) = uint16(k)
	*(*int32)(unsafe.Add(a, uint32(q))) = j + -51
	bj = *(*int32)(unsafe.Add(a, uint32(j+-4)))
	if k < bj {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = q
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = 25543276
	if l0 != 0 {
		g = l0
		goto d
	}
	at = *(*int32)(unsafe.Add(a, _consts[77]))
	if at == 0 {
		goto n
	}
	A = at
o:
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(A)+4)))
	switch bl {
	case 0:
		g = 8637602
		goto d
	case 1:
		goto p
	case 2:
		goto q
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	m.G0 = c - -64
	m.StepsLeft = b
	return
l:
	T = 8412177
	h = j + -4
	aI = m.G0
	f = aI - 16
	m.G0 = f
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	if h == 0 {
		goto a
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < aJ {
		goto a
	}
	if l1 == 0 {
		goto r
	}
	I = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	if base.B2i32(I&-268435456 != 536870912)&base.B2i32(I&-536870912 != 1073741824) == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(h))) = 17
a:
	m.G0 = f + 16
	aW = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if 0 < aW {
		goto h
	}
	s = *(*int32)(unsafe.Add(a, uint32(l2)+4))
	o = *(*int32)(unsafe.Add(a, uint32(l2)+88))
	if o&-268435456 == 1610612736 {
		goto t
	}
	if uint32(o) <= 268435455 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = 17
	aa = 0
	d = aa
	i = aa
b:
	N = j + -4
	a5 = *(*int32)(unsafe.Add(a, uint32(N)))
	if 0 < a5 {
		goto f
	}
	t = i
	p = d
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p < 0 {
		goto w
	}
	if p == 0 {
		goto i
	}
	a6 = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	u = a6
	ac = p - 1
x:
	if uint32(u&65535) <= 127 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(N))) = 26
A:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+60))
	as = base.B2i32(0 < bg)
	goto m
r:
	*(*int32)(unsafe.Add(a, uint32(h))) = 1
	goto a
s:
	U = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	V = f + 8
	m.StepsLeft = b - 1
	W = Fn8891(m, U+20, I, f+4, V)
	a = m.M
	b = m.StepsLeft
	if W == -1 {
		goto B
	}
	aS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aT = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aU = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	m.StepsLeft = b - 1
	aV = Fn8846(m, U, W, aS, -1, aT, aU, 0, l2, h)
	a = m.M
	b = m.StepsLeft
	goto a
j:
	*(*int32)(unsafe.Add(a, uint32(h))) = 2
	goto a
B:
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = T
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+92)))
	if aK == 0 {
		goto j
	}
	m.StepsLeft = b - 1
	aL = Fn8856(m, l1, V, f+12, h)
	a = m.M
	b = m.StepsLeft
	aM = *(*int32)(unsafe.Add(a, uint32(h)))
	if 0 < aM {
		goto j
	}
	aN = *(*int32)(unsafe.Add(a, uint32(f)+12))
	aO = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(l1+12)))
	aQ = *(*int32)(unsafe.Add(a, uint32(l1+16)))
	m.StepsLeft = b - 1
	aR = Fn8846(m, aL, aN, aO, -1, aP, aQ, 0, l2, h)
	a = m.M
	b = m.StepsLeft
	goto a
t:
	J = o & 268435455
	X = *(*int32)(unsafe.Add(a, uint32(s)+48))
	if J < X {
		goto C
	}
	aY = *(*int32)(unsafe.Add(a, uint32(s)+28))
	e = aY + (J-X)<<1
D:
	n = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if n&64512 != 56320 {
		goto E
	}
	if uint32(n) <= 57326 {
		goto F
	}
	if uint32(n) <= 57342 {
		goto G
	}
	a1 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	d = a1 | a2<<16
	i = e + 6
	goto b
C:
	aX = *(*int32)(unsafe.Add(a, uint32(s)+44))
	e = aX + J<<1
	goto D
E:
	if n != 0 {
		goto H
	}
	Z = e
I:
	d = (Z - e) >> 1
	i = e
	goto b
H:
	Y = e
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	K = Y + 2
	aZ = int32(*(*uint16)(unsafe.Add(a, uint32(K))))
	if aZ != 0 {
		Y = K
		goto J
	}
	Z = K
	goto I
F:
	d = n & 1023
	i = e + 2
	goto b
G:
	a0 = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	d = a0 | n<<16 + 537985024
	i = e + 4
	goto b
u:
	if o != 0 {
		goto K
	}
	L = 25856192
L:
	a4 = *(*int32)(unsafe.Add(a, uint32(L)))
	d = a4
	i = L + 4
	goto b
K:
	a3 = *(*int32)(unsafe.Add(a, uint32(s)+24))
	L = a3 + o<<2
	goto L
f:
	goto A
i:
	a8 = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	ad = 0
	m.StepsLeft = b - 1
	a9 = Fn8438(m, l3, d+a8+1, ad, N)
	a = m.M
	b = m.StepsLeft
	if a9 == ad {
		goto f
	}
	ae = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	af = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < d {
		goto M
	}
	ap = af
	aq = ae
N:
	ar = d + aq
	*(*int32)(unsafe.Add(a, uint32(l3)+52)) = ar
	bf = 0
	*(*uint8)(unsafe.Add(a, uint32(ar+ap))) = uint8(bf)
	goto f
w:
	ab = int32(*(*uint16)(unsafe.Add(a, uint32(t))))
	if ab != 0 {
		u = ab
		ac = p
		goto x
	}
	goto i
y:
	a7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(u)>>3)&8188)+uint32(_consts[78])))
	if int32(uint32(a7)>>(uint(u)%32))&1 != 0 {
		t = t + 2
		p = ac
		goto v
	}
	goto z
M:
	O = af + ae
	if d&1 != 0 {
		goto O
	}
	ai = i
	aj = O
	ak = d
P:
	if d != 1 {
		goto Q
	}
R:
	bd = *(*int32)(unsafe.Add(a, uint32(l3)+52))
	be = *(*int32)(unsafe.Add(a, uint32(l3)))
	ap = be
	aq = bd
	goto N
O:
	v = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(v) <= 127 {
		goto S
	}
T:
	ag = 0
U:
	*(*uint8)(unsafe.Add(a, uint32(O))) = uint8(ag)
	ah = 1
	ai = i + 2
	aj = O + ah
	ak = d - ah
	goto P
S:
	ba = *(*int32)(unsafe.Add(a, uint32(int32(uint32(v)>>3)&8188)+uint32(_consts[78])))
	if int32(uint32(ba)>>(uint(v)%32))&1 != 0 {
		ag = v
		goto U
	}
	goto T
Q:
	w = ai
	x = aj
	al = ak + 2
V:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	y = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if uint32(y) <= 127 {
		goto W
	}
X:
	am = 0
Y:
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(am)
	z = int32(*(*uint16)(unsafe.Add(a, uint32(w+2))))
	if uint32(z) <= 127 {
		goto Z
	}
aa:
	an = 0
ab:
	*(*uint8)(unsafe.Add(a, uint32(x+1))) = uint8(an)
	P = 2
	ao = al - P
	if P < ao {
		w = w + 4
		x = x + P
		al = ao
		goto V
	}
	goto R
W:
	bb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(y)>>3)&8188)+uint32(_consts[78])))
	if int32(uint32(bb)>>(uint(y)%32))&1 != 0 {
		am = y
		goto Y
	}
	goto X
Z:
	bc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(z)>>3)&8188)+uint32(_consts[78])))
	if int32(uint32(bc)>>(uint(z)%32))&1 != 0 {
		an = z
		goto ab
	}
	goto aa
ac:
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+8)))
	if bo == 0 {
		goto k
	}
	aC = *(*int32)(unsafe.Add(a, uint32(l3)))
	if aC == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, aC)
	a = m.M
	b = m.StepsLeft
k:
	S = *(*int32)(unsafe.Add(a, uint32(c)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+4)) = S
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	*(*uint8)(unsafe.Add(a, uint32(l3)+8)) = uint8(aD)
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aE = j + -51
	if G != aE {
		goto ad
	}
	aF = l3 + 9
	*(*int32)(unsafe.Add(a, uint32(l3))) = aF
	if S != 0 {
		goto ae
	}
af:
	bq = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(l3)+52)) = bq
	aG = 0
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = aG
	if base.B2i32(aD == aG)|base.B2i32(G == 25542640) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, G)
	a = m.M
	b = m.StepsLeft
	goto c
e:
	m.G0 = l + 16
	goto ac
d:
	m.StepsLeft = b - 1
	aw = Fn1022(m, g, 95)
	a = m.M
	b = m.StepsLeft
	r = aw - g
	if aw != 0 {
		goto ag
	}
	Q = 0
ah:
	if Q <= 0 {
		goto e
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if uint32((B-65)&255) < 26 {
		goto ai
	}
	ax = B
aj:
	if base.B2i32(B == 0)|base.B2i32(ax != 117) != 0 {
		E = r
		F = k
		goto g
	}
	C = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if uint32((C-65)&255) < 26 {
		goto ak
	}
	ay = C
al:
	if base.B2i32(C == 0)|base.B2i32(ay != 110) != 0 {
		E = r
		F = k
		goto g
	}
	D = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	if uint32((D-65)&255) < 26 {
		goto am
	}
	az = D
an:
	if base.B2i32(D == 0)|base.B2i32(az != 100) != 0 {
		E = r
		F = k
		goto g
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	bn = base.B2i32(R == 95)
	if R == 95 {
		goto ao
	}
	aA = r
ap:
	if R == 95 {
		goto aq
	}
	aB = 0
ar:
	E = aA
	F = aB
g:
	m.StepsLeft = b - 1
	Fn8467(m, l+4, g+F, E)
	a = m.M
	b = m.StepsLeft
	goto e
n:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 0
	m.StepsLeft = b - 1
	bk = Fn8475(m, l+12)
	a = m.M
	b = m.StepsLeft
	A = bk
	goto o
p:
	g = A + 19
	goto d
q:
	bm = *(*int32)(unsafe.Add(a, uint32(A)+28))
	au = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	if au != 0 {
		goto as
	}
	av = 8637602
at:
	g = av
	goto d
as:
	av = au
	goto at
ag:
	Q = r
	goto ah
ai:
	ax = B | 32
	goto aj
ak:
	ay = C | 32
	goto al
am:
	az = D | 32
	goto an
ao:
	aA = Q - 3
	goto ap
aq:
	aB = 3
	goto ar
ad:
	*(*int32)(unsafe.Add(a, uint32(l3))) = G
	bp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(l3)+52)) = bp
	goto c
ae:
	base.MemoryCopy(m, aF, aE, S)
	goto af
}
func Fn9000(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.StepsLeft
	b := m.M
	var J, o, p, as, at, K, q, r, L, N, c, i, s, t, e, au int32
	var O, P, u, Q, v, w, x, R, j, y, z, S, T, U, d, A int32
	var V, W, X, Y, Z, B, C, aa, ab, f, ac, D, E, F, av, ad int32
	var ae, af, ag, G, H, ah, ai, k, I, aj, ak, g, l, al, am, h int32
	var an, ao, ap, aq, ar, n int32
	J = 0
	o = *(*int32)(unsafe.Add(b, uint32(l1)))
	if o == -1 {
		goto d
	}
	p = l0 + 100
	as = int32(*(*int8)(unsafe.Add(b, uint32(l0)+104)))
	at = int32(*(*int8)(unsafe.Add(b, uint32(l0)+105)))
	if at <= as {
		goto e
	}
	Z = o
	B = J
	C = l1 + 4
f:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	aa = l1 + B*384
	ab = 0
	f = Z
	ac = 24
	D = C
	E = ab
	F = ab
g:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	av = base.B2i32(31 < f)
	ad = av << 2
	ae = *(*int32)(unsafe.Add(b, uint32(ad+(aa+E<<5))))
	if ae == -1 {
		goto h
	}
	af = int32(*(*uint8)(unsafe.Add(b, uint32(ae+p))))
	if af == 0 {
		goto i
	}
	G = 0
	H = ad + D
	ah = af
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ai = base.I32_extend8_s(ah)
	if ai < G {
		goto k
	}
	k = ai
l:
	I = *(*int32)(unsafe.Add(b, uint32(H)))
	aj = base.B2i32(I == -1)
	if I == -1 {
		g = k
		l = aj
		goto a
	}
	ak = int32(*(*uint8)(unsafe.Add(b, uint32(I+p))))
	if ak != 0 {
		G = k
		H = H + 4
		ah = ak
		goto j
	}
	g = k
	l = aj
a:
	if 31 < f {
		goto m
	}
	al = f
n:
	am = l & base.B2i32(F < g)
	if am != 0 {
		goto o
	}
	h = ac
p:
	if am != 0 {
		goto q
	}
	an = F
r:
	ao = E + 1
	ap = *(*int32)(unsafe.Add(b, uint32(aa+ao<<5)))
	if ap != -1 {
		f = ap
		ac = h
		D = D + 32
		E = ao
		F = an
		goto g
	}
	aq = B + 1
	ar = *(*int32)(unsafe.Add(b, uint32(l1+aq*384)))
	if ar == -1 {
		n = h
		goto b
	}
	if h == 24 {
		Z = ar
		B = aq
		C = C + 384
		goto f
	}
	n = h
b:
	m.StepsLeft = a
	return n
d:
	m.StepsLeft = a
	return 24
e:
	K = o
	q = l1 + 4
	r = J
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	L = l1 + r*384
	N = 0
	c = K
	i = 24
	s = q
	t = N
	e = N
t:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	au = base.B2i32(31 < c)
	O = au << 2
	P = *(*int32)(unsafe.Add(b, uint32(O+(L+t<<5))))
	if P == -1 {
		goto u
	}
	u = 0
	Q = P
	v = O + s
v:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	w = int32(*(*int8)(unsafe.Add(b, uint32(Q+p))))
	if w == 0 {
		d = i
		A = e
		goto c
	}
	if w < u {
		goto w
	}
	x = w
x:
	R = *(*int32)(unsafe.Add(b, uint32(v)))
	if R != -1 {
		u = x
		Q = R
		v = v + 4
		goto v
	}
	j = x
y:
	if j <= e {
		d = i
		A = e
		goto c
	}
	y = c & 31
	if y == 5 {
		goto z
	}
	z = y
A:
	if 31 < c {
		goto B
	}
	S = c
C:
	if z != y {
		goto D
	}
	T = j
E:
	if 31 < c {
		goto F
	}
	U = j
G:
	d = S
	A = U
c:
	V = t + 1
	W = *(*int32)(unsafe.Add(b, uint32(L+V<<5)))
	if W != -1 {
		c = W
		i = d
		s = s + 32
		t = V
		e = A
		goto t
	}
	X = r + 1
	Y = *(*int32)(unsafe.Add(b, uint32(l1+X*384)))
	if Y == -1 {
		n = d
		goto b
	}
	if d == 24 {
		K = Y
		q = q + 384
		r = X
		goto s
	}
	n = d
	goto b
u:
	j = 0
	goto y
w:
	x = u
	goto x
z:
	z = i
	goto A
B:
	S = z
	goto C
D:
	T = e
	goto E
F:
	U = T
	goto G
h:
	g = 0
	l = 1
	goto a
i:
	ag = 0
	g = ag
	l = ag
	goto a
k:
	k = G
	goto l
m:
	al = f & 31
	goto n
o:
	h = al
	goto p
q:
	an = g
	goto r
}
func Fn9160(m *base.Module, l0 float64) float64 {
	var f int64
	var d int32
	var b, h, a, i, c, j, k, e, l, g, n, o float64
	f = base.I64_reinterpret_f64(l0)
	d = base.I32_wrap_i64(int64(uint64(f)>>32)) & 2147483647
	if 1072693248 <= uint32(d) {
		goto a
	}
	if uint32(d) <= 1071644671 {
		goto b
	}
	h = float64(1)
	a = base.F64_mul(base.F64_sub(h, base.F64_abs(l0)), float64(0.5))
	i = base.F64_div(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, base.F64_add(base.F64_mul(a, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), h))
	c = base.F64_sqrt(a)
	if 1072640819 <= uint32(d) {
		goto c
	}
	k = float64(0.7853981633974483)
	e = base.F64_reinterpret_i64(base.I64_reinterpret_f64(c) & -4294967296)
	l = base.F64_div(base.F64_sub(a, base.F64_mul(e, e)), base.F64_add(c, e))
	g = base.F64_add(base.F64_sub(base.F64_sub(k, base.F64_add(e, e)), base.F64_sub(base.F64_mul(base.F64_add(c, c), i), base.F64_sub(float64(6.123233995736766e-17), base.F64_add(l, l)))), k)
d:
	if f < 0 {
		goto e
	}
	n = g
f:
	o = n
g:
	return o
a:
	if base.I32_wrap_i64(f)|(d-1072693248) != 0 {
		return base.F64_div(float64(0), base.F64_sub(l0, l0))
	}
	return base.F64_add(base.F64_mul(l0, float64(1.5707963267948966)), float64(7.52316384526264e-37))
b:
	if uint32(d+-1048576) < 1044381696 {
		o = l0
		goto g
	}
	b = base.F64_mul(l0, l0)
	return base.F64_add(base.F64_mul(l0, base.F64_div(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(3.479331075960212e-05)), float64(0.0007915349942898145))), float64(-0.04005553450067941))), float64(0.20121253213486293))), float64(-0.3255658186224009))), float64(0.16666666666666666))), base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, base.F64_add(base.F64_mul(b, float64(0.07703815055590194)), float64(-0.6882839716054533))), float64(2.0209457602335057))), float64(-2.403394911734414))), float64(1)))), l0)
c:
	j = base.F64_add(base.F64_mul(c, i), c)
	g = base.F64_sub(float64(1.5707963267948966), base.F64_add(base.F64_add(j, j), float64(-6.123233995736766e-17)))
	goto d
e:
	n = base.F64_neg(g)
	goto f
}
func Fn9530(m *base.Module, l0 int32, l1 float64) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aI, cw, c, cx, X, Y, aJ, h, aK, aL, Z, cy, aa, aM, aN, ab int32
	var aO, aP, aQ, aR, aS, cz, ac, cA, aT, aU, aV, aW, cB, w, cC, cD int32
	var F, p, ad, ae, af, aX, aY, cE, cF, aZ, cG, a0, a1, cH, cI, a2 int32
	var x, G, a3, cJ, a4, cK, a5, a6, a7, a8, cL, cM, H, cN, ag, I int32
	var a9, ba, bb, bc, cO, cP, cQ, cR, bd, ah, cS, k, ai, be, bf, aj int32
	var bg, bh, cT, bi, cU, cV, bj, cW, ak, bk, e, cX, bl, J, cY, cZ int32
	var y, bm, al, am, bn, bo, an, bp, z, ao, c0, c1, bq, c2, c3, c4 int32
	var c5, br, bs, ap, c6, c7, c8, c9 int32
	var da, K, A, bt, db, L, bu, bv, bw, aq, bx, by, ar, N, bz, as int64
	var at, bA, bB, bC, l, s, d, au, bD, bE, q, bF, bG, bH, bI, bJ int64
	var av, aw, bK, t, bL, bM, bN, bO, bP, bQ, bR, bS, bT, bU, O, ax int64
	var bV, bW, bX, bY, ay, bZ, b0, b1, b2, az, P, aA, b3, B, i, b4 int64
	var C, b5, Q, b6, aB, b7, R, n, f, b8, S, D, T, U, E, b9 int64
	var j, ca, u, r, cb, g, cc, V, aC, aD, aE, cd, ce, cf, o, cg int64
	var dc, ch, v, ci, cj, W, ck, dd, cl, de, aF, aG, cm, aH, df, cn int64
	var co, cp, cq, cr, dg, cs, ct, cu, dh, cv float64
	_, _ = cy, cG
	aI = 0
	cw = m.G0
	c = cw - 80
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = aI
	*(*float64)(unsafe.Add(a, uint32(l0)+24)) = l1
	cx = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(cx)
	X = base.I32_wrap_i64(int64(uint64(base.I64_reinterpret_f64(l1))>>52)) & 2047
	if base.B2i32(1075 < uint32(X))|base.F64_ne(l1, base.F64_trunc(l1)) == aI {
		goto i
	}
	if 2046 <= uint32(X-1) {
		goto j
	}
	k = base.I32_trunc_sat_f64_s(base.F64_div(base.F64_convert_i32_s(1075-X), float64(3.321928094887362)))
	if k < 0 {
		goto k
	}
	if uint32(k) < 22 {
		goto l
	}
	cp = l1
	ai = k
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	be = ai - 22
	cq = base.F64_mul(cp, float64(1e+22))
	if 43 < uint32(ai) {
		cp = cq
		ai = be
		goto m
	}
	cr = cq
	bf = be
n:
	dg = *(*float64)(unsafe.Add(a, uint32(bf<<3)+uint32(_consts[79])))
	cv = base.F64_mul(cr, dg)
o:
	ch = base.I64_trunc_sat_f64_s(base.F64_floor(base.F64_add(cv, float64(0.5))))
	if ch == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn9518(m, l0, ch)
	a = m.M
	b = m.StepsLeft
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cT - k
b:
	m.G0 = c + 80
	m.StepsLeft = b
	return
i:
	m.StepsLeft = b - 1
	Fn9518(m, l0, base.I64_trunc_sat_f64_s(l1))
	a = m.M
	b = m.StepsLeft
	goto b
c:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cV == 1 {
		goto p
	}
q:
	ak = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ak
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = ak
	v = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+24)) = v
	*(*uint8)(unsafe.Add(a, uint32(l0)+17)) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(l0)+8)) = v
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = v
	bk = c + 32
	e = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if e <= 16 {
		goto r
	}
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+56)))
	if cY == 0 {
		goto s
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if e <= y {
		goto t
	}
	bm = e << 1
	m.StepsLeft = b - 1
	al = Fn1061(m, bm)
	a = m.M
	b = m.StepsLeft
	am = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if y != 0 {
		goto u
	}
v:
	bn = e - y
	if bn != 0 {
		goto w
	}
x:
	if am != 25542640 {
		goto y
	}
z:
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = al
	bo = bm
A:
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = bo
t:
	an = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(an)
	bp = bk + e
	z = 0
	ao = bp - an
B:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(ao))))
	bq = 48
	c2 = c1 - bq
	*(*uint8)(unsafe.Add(a, uint32(c0+z))) = uint8(c2)
	c3 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(bp+(z^-2)))))
	c5 = c4 - bq
	*(*uint8)(unsafe.Add(a, uint32(c3+z+1))) = uint8(c5)
	br = 2
	bs = ao - br
	ap = z + br
	if e&2147483646 != ap {
		z = ap
		ao = bs
		goto B
	}
	if e&an == 0 {
		goto d
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(bs))))
	c8 = c7 - 48
	*(*uint8)(unsafe.Add(a, uint32(c6+ap))) = uint8(c8)
d:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cX - e
	c9 = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+57)) = uint8(c9)
	goto b
C:
	bi = 1
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bi
	cU = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+32)) = uint16(cU)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = bi
	goto c
j:
	if base.F64_eq(l1, float64(0)) != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = 18
	Y = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = Y
	da = *(*int64)(unsafe.Add(a, uint32(c)+72))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = da
	co = base.F64_abs(l1)
	aJ = c + 16
	h = c + 28
	aK = c + 24
	K = base.I64_reinterpret_f64(co)
	A = K & 4503599627370495
	bt = A | 4503599627370496
	aL = base.I32_wrap_i64(int64(uint64(K)>>52))&2047 - 1075
	db = *(*int64)(unsafe.Add(a, uint32(aJ)))
	L = K & 9218868437227405312
	if L == 0 {
		goto D
	}
	Z = aL
	bv = bt
E:
	bw = bv << 11
	cy = base.B2i32(L == 0)
	if L == 0 {
		goto F
	}
	aq = bt
G:
	bx = 1
	by = aq << (uint(bx) % 64)
	if L == 0 {
		goto H
	}
	aa = aL
I:
	aM = aa - 1
	aN = aM
	ar = by | bx
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = aN - 10
	N = ar << 10
	if uint64(ar) < 17592186044416 {
		aN = ab
		ar = N
		goto J
	}
	if 0 <= N {
		goto K
	}
	aQ = ab
	at = N
L:
	bA = 0
	aR = base.B2i32(A == bA) & base.B2i32(K&9214364837600034816 != bA)
	if aR != 0 {
		goto M
	}
	bB = by
N:
	if aR != 0 {
		goto O
	}
	aS = aM
P:
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	cz = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-50-Z), float64(0.30102999566398114))))+347, int32(8))
	ac = cz << 4
	bC = *(*int64)(unsafe.Add(a, uint32(ac)+uint32(_consts[80])))
	l = 4294967295
	s = bC & l
	d = 32
	au = int64(uint64(at) >> (uint(d) % 64))
	bD = s * au
	bE = int64(uint64(bD) >> (uint(d) % 64))
	q = int64(uint64(bC) >> (uint(d) % 64))
	bF = at & l
	bG = q * bF
	bH = int64(uint64(bG) >> (uint(d) % 64))
	bI = bE + bH
	bJ = q * au
	av = 2147483648
	aw = int64(uint64(bD&l+int64(uint64(bF*s)>>(uint(d)%64))+bG&l+av) >> (uint(d) % 64))
	bK = bI + bJ + aw
	t = 1
	bL = (bB - t) << (uint(base.I64_extend_i32_u(aS-aQ)) % 64)
	bM = int64(uint64(bL) >> (uint(d) % 64))
	bN = s * bM
	bO = bL & l
	bP = q * bO
	bQ = int64(uint64(bN)>>(uint(d)%64)) + int64(uint64(bP)>>(uint(d)%64))
	bR = bM * q
	bS = int64(uint64(bN&l+int64(uint64(bO*s)>>(uint(d)%64))+bP&l+av) >> (uint(d) % 64))
	bT = bK - (bQ + bR + bS)
	bU = 2
	O = bT + bU
	ax = bK + t
	bV = 4294965248
	bW = bw & bV
	bX = q * bW
	bY = int64(uint64(bX) >> (uint(d) % 64))
	ay = int64(uint64(bw) >> (uint(d) % 64))
	bZ = s * ay
	b0 = int64(uint64(bZ) >> (uint(d) % 64))
	b1 = ay * q
	b2 = int64(uint64(bX&bV+int64(uint64(bW*s)>>(uint(d)%64))+bZ&l+av) >> (uint(d) % 64))
	az = ax - (bY + (b0 + b1) + b2)
	P = az + t
	aA = az - t
	b3 = b0 + bY + b2
	cA = int32(*(*int16)(unsafe.Add(a, uint32(ac)+uint32(_consts[81]))))
	aT = Z + cA
	B = base.I64_extend_i32_u(-53 - aT)
	i = t << (uint(B) % 64)
	b4 = i - t
	C = ax & b4
	aU = (aT*1233 + 145494) >> 12
	aV = aU + 1
	aW = base.I32_wrap_i64(int64(uint64(ax) >> (uint(B) % 64)))
	cB = *(*int32)(unsafe.Add(a, uint32(aV<<2)+uint32(_consts[82])))
	if uint32(aW) < uint32(cB) {
		goto Q
	}
	w = aV
R:
	cC = *(*int32)(unsafe.Add(a, uint32(w<<2)+uint32(_consts[82])))
	cD = int32(*(*int16)(unsafe.Add(a, uint32(ac)+uint32(_consts[83]))))
	F = base.I32_wrap_i64(db)
	p = cC
	ad = w
	ae = 0
	af = aW
S:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ad <= 0 {
		goto T
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(h)))
	a4 = base.I32_div_u_s(af, p)
	cK = a4 + 48
	*(*uint8)(unsafe.Add(a, uint32(F+cJ))) = uint8(cK)
	a5 = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = a5 + 1
	a6 = af - p*a4
	u = base.I64_extend_i32_u(a6) << (uint(B) % 64)
	r = u + C
	if uint64(r) < uint64(O) {
		goto U
	}
	cN = base.I32_div_u_s(p, int32(10))
	ag = cN
	I = ae
f:
	a9 = ad - 1
	if uint64(O) <= uint64(r) {
		p = ag
		ad = a9
		ae = I
		af = a6
		goto S
	}
	ba = a9
	bb = I
V:
	bc = 0
	if bb&1 == bc {
		bd = bc
		goto W
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aJ)))
	cP = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(aK))) = ba - cD + cP
	cQ = *(*int32)(unsafe.Add(a, uint32(h)))
	cR = 0
	*(*uint8)(unsafe.Add(a, uint32(cO+cQ))) = uint8(cR)
	bd = 1
W:
	if bd != 0 {
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 18
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = Y
	dc = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = dc
	ah = 0
	m.StepsLeft = b - 1
	Fn10875(m, co, ah, ah, c+8, h, aK)
	a = m.M
	b = m.StepsLeft
	cS = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*uint8)(unsafe.Add(a, uint32(Y+cS))) = uint8(ah)
	goto c
D:
	bu = base.I64_clz(A)
	Z = -1063 - base.I32_wrap_i64(bu)
	bv = A << (uint(52-(bu^63)) % 64)
	goto E
F:
	aq = A
	goto G
H:
	aa = -1074
	goto I
K:
	aO = ab
	bz = N
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aP = aO - 1
	as = bz << 1
	if 0 <= as {
		aO = aP
		bz = as
		goto X
	}
	aQ = aP
	at = as
	goto L
M:
	bB = aq << 2
	goto N
O:
	aS = aa - 2
	goto P
Q:
	w = aU
	goto R
T:
	b5 = C
	Q = 1
	b6 = O
	aX = w >> 31 & w
	aY = ae
Y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cE = *(*int32)(unsafe.Add(a, uint32(h)))
	aB = 10
	b7 = b5 * aB
	cF = base.I32_wrap_i64(int64(uint64(b7)>>(uint(B)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(F+cE))) = uint8(cF)
	aZ = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h))) = aZ + 1
	R = Q * aB
	n = b6 * aB
	f = b7 & b4
	cG = base.B2i32(uint64(n) <= uint64(f))
	if uint64(n) <= uint64(f) {
		G = aY
		goto g
	}
	b8 = R * az
	S = b8 + R
	a0 = base.B2i32(uint64(n-f) < uint64(i))
	if uint64(n-f) < uint64(i) {
		goto Z
	}
	D = b8 - R
	if uint64(D) <= uint64(f) {
		x = a0
		j = f
		goto a
	}
	a1 = aZ + F
	T = f
	U = 0
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = T + i
	if base.B2i32(uint64(E) < uint64(D))|base.B2i32(uint64(T+(i-D)) <= uint64(U+(D-f))) == 0 {
		goto ab
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	cI = cH - 1
	*(*uint8)(unsafe.Add(a, uint32(a1))) = uint8(cI)
	b9 = U + (n - (f + i))
	a2 = base.B2i32(uint64(b9) < uint64(i))
	if uint64(D) <= uint64(E) {
		x = a2
		j = E
		goto a
	}
	if uint64(i) <= uint64(b9) {
		T = E
		U = U - i
		goto aa
	}
	x = a2
	j = E
a:
	if base.B2i32(uint64(S) <= uint64(j))|x == 0 {
		goto ac
	}
ad:
	G = base.B2i32(uint64(Q*20) <= uint64(j)) & base.B2i32(uint64(j) <= uint64(Q*-40+n))
g:
	a3 = aX - 1
	if uint64(n) <= uint64(f) {
		b5 = f
		Q = R
		b6 = n
		aX = a3
		aY = G
		goto Y
	}
	ba = a3
	bb = G
	goto V
Z:
	x = a0
	j = f
	goto a
ab:
	x = 0
	j = T
	goto a
ac:
	ca = j + i
	if base.B2i32(uint64(ca) < uint64(S))|base.B2i32(uint64(ca-S) < uint64(S-j)) != 0 {
		G = 0
		goto g
	}
	goto ad
U:
	cb = O - r
	g = base.I64_extend_i32_u(p) << (uint(B) % 64)
	a7 = base.B2i32(uint64(cb) < uint64(g))
	if uint64(aA) <= uint64(r) {
		H = a7
		o = r
		goto e
	}
	if uint64(cb) < uint64(g) {
		H = a7
		o = r
		goto e
	}
	a8 = a5 + F
	cc = C + g
	V = bI + aw + bJ
	aC = cc
	aD = C
	aE = g + (b3 + C + q*(ay-au) - bE - bH - aw)
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = aC + u
	if base.B2i32(uint64(V+(0-(b3+b1)-r)) < uint64(u+aE))&base.B2i32(uint64(aA) <= uint64(cd)) != 0 {
		goto af
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	cM = cL - 1
	*(*uint8)(unsafe.Add(a, uint32(a8))) = uint8(cM)
	ce = aD + g
	cf = V + (2 - (bS + bQ + bR) - (cc + u))
	if uint64(cd) < uint64(aA) {
		goto ag
	}
ah:
	H = base.B2i32(uint64(cf) < uint64(g))
	o = ce + u
e:
	if base.B2i32(uint64(P) <= uint64(o))|H == 0 {
		goto ai
	}
aj:
	ag = p
	I = base.B2i32(uint64(o) <= uint64(bT-bU)) & base.B2i32(1 < uint64(o))
	goto f
af:
	H = 0
	o = aD + u
	goto e
ag:
	if uint64(g) <= uint64(cf) {
		V = V - g
		aC = aC + g
		aD = ce
		aE = g + aE
		goto ae
	}
	goto ah
ai:
	cg = o + g
	if base.B2i32(uint64(cg) < uint64(P))|base.B2i32(uint64(cg-P) < uint64(P-o)) != 0 {
		ag = p
		I = 0
		goto f
	}
	goto aj
h:
	dh = *(*float64)(unsafe.Add(a, uint32(25882240-bh<<3)))
	cv = base.F64_div(cu, dh)
	goto o
ak:
	cs = l1
	aj = k
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bg = aj + 22
	ct = base.F64_div(cs, float64(1e+22))
	if uint32(aj) < 4294967253 {
		cs = ct
		aj = bg
		goto al
	}
	cu = ct
	bh = bg
	goto h
k:
	if uint32(k) <= 4294967274 {
		goto ak
	}
	cu = l1
	bh = k
	goto h
l:
	cr = l1
	bf = k
	goto n
p:
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bj != 25542640 {
		goto am
	}
an:
	cW = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+56)) = uint8(cW)
	goto q
am:
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
	goto an
r:
	if e <= 0 {
		goto ao
	}
	bl = bk + e
	if e != 1 {
		goto ap
	}
	cm = v
	aH = v
aq:
	df = int64(*(*int8)(unsafe.Add(a, uint32(bl+(base.I32_wrap_i64(aH)^-1)))))
	cn = (df-48)<<(uint(aH<<2)%64) | cm
ar:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = cn
	goto d
ao:
	*(*int64)(unsafe.Add(a, uint32(l0)+48)) = 0
	goto d
ap:
	ci = base.I64_extend_i32_u(e)
	J = bl - 2
	cj = 0
	W = 4
	ck = v
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dd = int64(*(*int8)(unsafe.Add(a, uint32(J+1))))
	cl = 48
	de = int64(*(*int8)(unsafe.Add(a, uint32(J))))
	aF = (dd-cl)<<(uint(W-4)%64) | cj | (de-cl)<<(uint(W)%64)
	aG = ck + 2
	if ci&2147483646 != aG {
		J = J - 2
		cj = aF
		W = W + 8
		ck = aG
		goto as
	}
	if ci&1 == 0 {
		cn = aF
		goto ar
	}
	cm = aF
	aH = aG
	goto aq
s:
	m.StepsLeft = b - 1
	cZ = Fn1063(m, 1, e)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cZ
	bo = e
	goto A
u:
	base.MemoryCopy(m, al, am, y)
	goto v
w:
	base.MemoryFill(m, y+al, int32(0), bn)
	goto x
y:
	m.StepsLeft = b - 1
	Fn1062(m, am)
	a = m.M
	b = m.StepsLeft
	goto z
}
func Fn9538(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var C, c, D, E, F, G, r, H, I, J, K, i, s, g, t, u int32
	var d, L, v, N, e, j, O, P, k, l, Q, R, S, T, w, x int32
	var y, U, n, h, V, W, f, o, X, Y, p, q, Z, aa, ab, ac int32
	var z, A, B, ad int32
	var ae, af int64
	_, _, _, _, _, _ = G, I, N, U, W, ad
	C = m.G0
	c = C - 16
	m.G0 = c
	D = 2
	*(*uint16)(unsafe.Add(a, uint32(l0)+4)) = uint16(D)
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25837860
	E = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+16)))
	if E&1 != 0 {
		goto d
	}
e:
	r = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if r == 0 {
		goto f
	}
	J = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	i = J + K
	s = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if i < s {
		goto g
	}
	g = s
h:
	t = i + r
	u = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	if u < t {
		goto i
	}
	d = u
j:
	if d <= 0 {
		goto k
	}
	e = d - 1
	j = d<<2 - 4
l:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	k = O + P
	l = e - k
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if Q == 1 {
		goto m
	}
	if 15 < uint32(l) {
		goto a
	}
	ae = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	w = base.I32_wrap_i64(int64(uint64(ae)>>(uint(base.I64_extend_i32_u(j-k<<2))%64))) & 15
n:
	x = base.I32_extend8_s(w) + 48
	if 65535 < uint32(x) {
		goto o
	}
	y = x
p:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(y)
	m.StepsLeft = b - 1
	U = Fn8749(m, l0, c+12, 0, 1)
	a = m.M
	b = m.StepsLeft
o:
	n = 1
	if uint32(n) < uint32(e+n) {
		e = e - n
		j = j - 4
		goto l
	}
	h = -1
q:
	if g < 0 {
		goto r
	}
s:
	if h < g {
		goto c
	}
	f = h
	o = h << 2
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	X = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(l1)+44))
	p = X + Y
	q = f - p
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+56)))
	if Z == 1 {
		goto u
	}
	if 15 < uint32(q) {
		goto b
	}
	af = *(*int64)(unsafe.Add(a, uint32(l1)+48))
	z = base.I32_wrap_i64(int64(uint64(af)>>(uint(base.I64_extend_i32_u(o-p<<2))%64))) & 15
v:
	A = base.I32_extend8_s(z) + 48
	if 65535 < uint32(A) {
		goto w
	}
	B = A
x:
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(B)
	m.StepsLeft = b - 1
	ad = Fn8749(m, l0, c+12, 0, 1)
	a = m.M
	b = m.StepsLeft
w:
	if g < f {
		f = f - 1
		o = o - 4
		goto t
	}
c:
	m.G0 = c + 16
	m.StepsLeft = b
	return
d:
	F = 45
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(F)
	m.StepsLeft = b - 1
	G = Fn8749(m, l0, c+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto e
f:
	H = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(H)
	m.StepsLeft = b - 1
	I = Fn8749(m, l0, c+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto c
g:
	g = i
	goto h
i:
	d = t
	goto j
k:
	L = 48
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(L)
	v = 1
	m.StepsLeft = b - 1
	N = Fn8749(m, l0, c+12, 0, v)
	a = m.M
	b = m.StepsLeft
	h = d - v
	goto q
a:
	y = 48
	goto p
m:
	if l < 0 {
		goto a
	}
	R = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if R <= l {
		goto a
	}
	S = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	T = int32(*(*uint8)(unsafe.Add(a, uint32(S-k+e))))
	w = T
	goto n
r:
	V = 46
	*(*uint16)(unsafe.Add(a, uint32(c)+12)) = uint16(V)
	m.StepsLeft = b - 1
	W = Fn8749(m, l0, c+12, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto s
b:
	B = 48
	goto x
u:
	if q < 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	if aa <= q {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l1)+48))
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(ab-p+f))))
	z = ac
	goto v
}
func Fn9543(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var e, L, N, f, O, P, g, Q, R, h, S, T, i, U, V, j int32
	var W, X, k, Y, Z, l, aa, ab, n, ac, ad, o, ae, af, p, ag int32
	var ah, q, ai, aj, ak, w, r, c, s, x, y, t, z, A, al, u int32
	var B, am, v, C, an, D, ao, ap, E, aq, F, ar, G, d, as, H int32
	var at, au, I, av, J, aw, K int32
	e = *(*int32)(unsafe.Add(a, uint32(l0)+460))
	if e != 0 {
		L = *(*int32)(unsafe.Add(a, uint32(e)))
		N = *(*int32)(unsafe.Add(a, uint32(L)+4))
		m.StepsLeft = b - 1
		m.T0[N].(func(*base.Module, int32))(m, e)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	f = *(*int32)(unsafe.Add(a, uint32(l0)+456))
	if f != 0 {
		O = *(*int32)(unsafe.Add(a, uint32(f)))
		P = *(*int32)(unsafe.Add(a, uint32(O)+4))
		m.StepsLeft = b - 1
		m.T0[P].(func(*base.Module, int32))(m, f)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	g = *(*int32)(unsafe.Add(a, uint32(l0)+452))
	if g != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(g)))
		R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
		m.StepsLeft = b - 1
		m.T0[R].(func(*base.Module, int32))(m, g)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	h = *(*int32)(unsafe.Add(a, uint32(l0)+448))
	if h != 0 {
		S = *(*int32)(unsafe.Add(a, uint32(h)))
		T = *(*int32)(unsafe.Add(a, uint32(S)+4))
		m.StepsLeft = b - 1
		m.T0[T].(func(*base.Module, int32))(m, h)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	i = *(*int32)(unsafe.Add(a, uint32(l0)+444))
	if i != 0 {
		U = *(*int32)(unsafe.Add(a, uint32(i)))
		V = *(*int32)(unsafe.Add(a, uint32(U)+4))
		m.StepsLeft = b - 1
		m.T0[V].(func(*base.Module, int32))(m, i)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+440))
	if j != 0 {
		W = *(*int32)(unsafe.Add(a, uint32(j)))
		X = *(*int32)(unsafe.Add(a, uint32(W)+4))
		m.StepsLeft = b - 1
		m.T0[X].(func(*base.Module, int32))(m, j)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	k = *(*int32)(unsafe.Add(a, uint32(l0)+436))
	if k != 0 {
		Y = *(*int32)(unsafe.Add(a, uint32(k)))
		Z = *(*int32)(unsafe.Add(a, uint32(Y)+4))
		m.StepsLeft = b - 1
		m.T0[Z].(func(*base.Module, int32))(m, k)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	l = *(*int32)(unsafe.Add(a, uint32(l0)+432))
	if l != 0 {
		aa = *(*int32)(unsafe.Add(a, uint32(l)))
		ab = *(*int32)(unsafe.Add(a, uint32(aa)+4))
		m.StepsLeft = b - 1
		m.T0[ab].(func(*base.Module, int32))(m, l)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	n = *(*int32)(unsafe.Add(a, uint32(l0)+428))
	if n != 0 {
		ac = *(*int32)(unsafe.Add(a, uint32(n)))
		ad = *(*int32)(unsafe.Add(a, uint32(ac)+4))
		m.StepsLeft = b - 1
		m.T0[ad].(func(*base.Module, int32))(m, n)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	o = *(*int32)(unsafe.Add(a, uint32(l0)+424))
	if o != 0 {
		ae = *(*int32)(unsafe.Add(a, uint32(o)))
		af = *(*int32)(unsafe.Add(a, uint32(ae)+4))
		m.StepsLeft = b - 1
		m.T0[af].(func(*base.Module, int32))(m, o)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	p = *(*int32)(unsafe.Add(a, uint32(l0)+420))
	if p != 0 {
		ag = *(*int32)(unsafe.Add(a, uint32(p)))
		ah = *(*int32)(unsafe.Add(a, uint32(ag)+4))
		m.StepsLeft = b - 1
		m.T0[ah].(func(*base.Module, int32))(m, p)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+416))
	if q != 0 {
		ai = *(*int32)(unsafe.Add(a, uint32(q)))
		aj = *(*int32)(unsafe.Add(a, uint32(ai)+4))
		m.StepsLeft = b - 1
		m.T0[aj].(func(*base.Module, int32))(m, q)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 25882588
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+368)))
	if ak == 0 {
	} else {
		w = *(*int32)(unsafe.Add(a, uint32(l0)+360))
		if w == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, w)
			a = m.M
			b = m.StepsLeft
		}
	}
	r = l0 + 344
	*(*int32)(unsafe.Add(a, uint32(r))) = 25879776
	c = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if c != 0 {
		s = *(*int32)(unsafe.Add(a, uint32(c)+52))
		x = 0
		if base.B2i32(s == x)|base.B2i32(s == 25542640) == x {
			m.StepsLeft = b - 1
			Fn1062(m, s)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		y = *(*int32)(unsafe.Add(a, uint32(c)+4))
		if 0 < y {
			t = 0
			z = y
			A = 0
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				al = *(*int32)(unsafe.Add(a, uint32(c)+8))
				u = *(*int32)(unsafe.Add(a, uint32(al+t)))
				B = 0
				if base.B2i32(u == B)|base.B2i32(u == 25542640) == B {
					m.StepsLeft = b - 1
					Fn1062(m, u)
					a = m.M
					b = m.StepsLeft
					am = *(*int32)(unsafe.Add(a, uint32(c)+4))
					v = am
				} else {
					v = z
				}
				C = A + 1
				if C < v {
					t = t + 4
					z = v
					A = C
					continue
				}
				break
				break
			}
		} else {
		}
		an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+16)))
		if an == 0 {
		} else {
			D = *(*int32)(unsafe.Add(a, uint32(c)+8))
			if D == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, D)
				a = m.M
				b = m.StepsLeft
			}
		}
		if c != 25542640 {
			m.StepsLeft = b - 1
			Fn1062(m, c)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		*(*int32)(unsafe.Add(a, uint32(r)+4)) = 0
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+252)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(l0)+248)) = 25886640
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+256)))
	if ao&4 == 0 {
	} else {
		ap = *(*int32)(unsafe.Add(a, uint32(l0)+268))
		E = ap - 4
		aq = *(*int32)(unsafe.Add(a, uint32(E)))
		F = aq - 1
		*(*int32)(unsafe.Add(a, uint32(E))) = F
		if F != 0 {
		} else {
			ar = *(*int32)(unsafe.Add(a, uint32(l0)+268))
			G = ar - 4
			if G == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, G)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+228)) = 25887160
	d = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if d == 0 {
	} else {
		as = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
		if as == 0 {
		} else {
			H = *(*int32)(unsafe.Add(a, uint32(d)))
			if H == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, H)
				a = m.M
				b = m.StepsLeft
			}
		}
		if d == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, d)
			a = m.M
			b = m.StepsLeft
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 25837860
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if at&4 == 0 {
	} else {
		au = *(*int32)(unsafe.Add(a, uint32(l0)+52))
		I = au - 4
		av = *(*int32)(unsafe.Add(a, uint32(I)))
		J = av - 1
		*(*int32)(unsafe.Add(a, uint32(I))) = J
		if J != 0 {
		} else {
			aw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
			K = aw - 4
			if K == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, K)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	m.StepsLeft = b
	return l0
}
func Fn9698(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var an, c, g, I, ao, J, ap, n, o, aq, p, K, ar, L, as, N int32
	var O, q, r, s, P, Q, R, t, S, u, at, T, v, j, k, U int32
	var V, w, h, W, X, Y, x, y, Z, i, l, f, au, aa, ab, z int32
	var av, A, ac, ad, aw, ae, af, B, C, D, ag, ah, ai, E, aj, F int32
	var ax, G, ak, ay, al, az, d, H, aA, am, e int32
	an = m.G0
	c = an - 80
	m.G0 = c
	g = 1
	I = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+200)))
	if I&g != 0 {
		goto g
	}
	J = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+72)))
	if J&1 != 0 {
		e = g
		goto a
	}
	ap = *(*int32)(unsafe.Add(a, uint32(l0)+204))
	n = base.I32_extend16_s(I)
	if n < 0 {
		goto h
	}
	o = n >> 5
i:
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	p = base.I32_extend16_s(J)
	if p < 0 {
		goto j
	}
	K = p >> 5
k:
	if o != K {
		e = g
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(l0)+212))
	if n&2 != 0 {
		goto l
	}
	L = ar
m:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	if p&2 != 0 {
		goto n
	}
	N = as
o:
	O = o << 1
	q = 0
	if O == q {
		u = q
		goto c
	}
	r = L
	s = N
	P = O
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	R = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	if Q == R {
		goto q
	}
	u = Q - R
c:
	if u != 0 {
		e = g
		goto a
	}
r:
	at = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	T = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+136)))
	v = base.I32_extend16_s(T)
	if v < 0 {
		goto s
	}
	j = v >> 5
t:
	if 0 < j {
		goto u
	}
	k = j
v:
	if T&17 == 0 {
		goto w
	}
x:
	W = l0 + k<<1 + 138
y:
	X = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(X)
	Y = 0
	y = Y
	Z = W
	i = X
	l = Y
z:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = y
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = l
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = Z
	f = 1
	if i&f != 0 {
		goto A
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+8)))
	if aa&1 != 0 {
		d = f
		goto b
	}
	ab = base.I32_extend16_s(i)
	if ab < 0 {
		goto B
	}
	z = ab >> 5
C:
	av = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	A = base.I32_extend16_s(aa)
	if A < 0 {
		goto D
	}
	ac = A >> 5
E:
	if z != ac {
		d = f
		goto b
	}
	if i&2 != 0 {
		goto F
	}
	ad = l
G:
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if A&2 != 0 {
		goto H
	}
	ae = aw
I:
	af = z << 1
	B = 0
	if af == B {
		F = B
		goto d
	}
	C = ad
	D = ae
	ag = af
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if ah == ai {
		goto K
	}
	F = ah - ai
d:
	if F != 0 {
		d = f
		goto b
	}
L:
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	G = int32(*(*int16)(unsafe.Add(a, uint32(l0)+136)))
	if G < 0 {
		goto M
	}
	ak = G >> 5
N:
	if ak == 0 {
		d = f
		goto b
	}
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if G&2 != 0 {
		goto O
	}
	al = ay
P:
	az = int32(*(*uint16)(unsafe.Add(a, uint32(al))))
	d = base.B2i32(az != 45)
b:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	if i&4 == 0 {
		e = d
		goto a
	}
	H = l - 4
	aA = *(*int32)(unsafe.Add(a, uint32(H)))
	am = aA - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = am
	if am != 0 {
		e = d
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, H)
	a = m.M
	b = m.StepsLeft
	e = d
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return e
g:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+72)))
	if ao&1 != 0 {
		goto r
	}
	e = g
	goto a
h:
	o = ap
	goto i
j:
	K = aq
	goto k
l:
	L = l0 + 202
	goto m
n:
	N = l0 + 74
	goto o
q:
	t = 1
	S = P - t
	if S != 0 {
		r = r + t
		s = s + t
		P = S
		goto p
	}
	u = q
	goto c
s:
	j = at
	goto t
u:
	k = 1
	goto v
e:
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(x)
	y = h
	Z = w
	i = x
	l = w
	goto z
Q:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = h
	x = 65512
	goto e
f:
	w = V + k<<1
	h = j - k
	if h < 0 {
		W = w
		goto y
	}
	if 1023 < uint32(h) {
		goto Q
	}
	x = h<<5 | 8
	goto e
w:
	if v&2 != 0 {
		goto R
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+148))
	if U != 0 {
		V = U
		goto f
	}
	goto x
R:
	V = l0 + 138
	goto f
A:
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if au&1 != 0 {
		goto L
	}
	d = f
	goto b
B:
	z = y
	goto C
D:
	ac = av
	goto E
F:
	ad = c + 22
	goto G
H:
	ae = l0 + 10
	goto I
K:
	E = 1
	aj = ag - E
	if aj != 0 {
		C = C + E
		D = D + E
		ag = aj
		goto J
	}
	F = B
	goto d
M:
	ak = ax
	goto N
O:
	al = l0 + 138
	goto P
}
func Fn9905(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var c, S, z, A, B, T, C, U, j, D, V, n, o, W, g, p int32
	var E, q, F, X, d, Y, G, H, I, Z, J, aa, k, K, ab, r int32
	var s, ac, h, t, L, u, N, ad, ae, af, O, ag, l, P, ah, v int32
	var w, ai, i, x, Q, y, R, aj int32
	var e, f int64
	c = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+116)) = uint8(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+96)) = -2
	S = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+84)) = uint16(S)
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c
	z = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+46)) = uint8(z)
	*(*uint16)(unsafe.Add(a, uint32(l0)+44)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = c
	A = 25879776
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = A
	*(*uint8)(unsafe.Add(a, uint32(l0)+34)) = uint8(z)
	*(*uint16)(unsafe.Add(a, uint32(l0)+32)) = uint16(c)
	*(*int32)(unsafe.Add(a, uint32(l0)+28)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = A
	e = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+16)) = e
	B = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+184)) = c
	*(*int64)(unsafe.Add(a, uint32(l0)+176)) = e
	*(*uint16)(unsafe.Add(a, uint32(l0)+172)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+164)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+140)) = B
	*(*uint8)(unsafe.Add(a, uint32(l0)+136)) = uint8(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(l0)+120)) = e
	T = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+108)) = uint16(T)
	*(*uint16)(unsafe.Add(a, uint32(l0)+160)) = uint16(c)
	*(*int64)(unsafe.Add(a, uint32(l0)+152)) = e
	*(*int64)(unsafe.Add(a, uint32(l0)+144)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+188)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+192)) = 25543456
	*(*uint8)(unsafe.Add(a, uint32(l0)+196)) = uint8(c)
	C = l0 + 192
	U = m.G0
	j = U - 32
	m.G0 = j
	D = *(*int32)(unsafe.Add(a, _consts[77]))
	if D == 0 {
		*(*int32)(unsafe.Add(a, uint32(j)+28)) = 0
		m.StepsLeft = b - 1
		V = Fn8475(m, j+28)
		a = m.M
		b = m.StepsLeft
		n = V
	} else {
		n = D
	}
	if C == n {
	} else {
		o = l0 + 196
		W = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
		if W != 2 {
		} else {
			g = *(*int32)(unsafe.Add(a, uint32(C)+28))
			if g == 0 {
			} else {
				p = *(*int32)(unsafe.Add(a, uint32(g)+8))
				E = 0
				if base.B2i32(p == E)|base.B2i32(p == 25542640) == E {
					m.StepsLeft = b - 1
					Fn1062(m, p)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				q = *(*int32)(unsafe.Add(a, uint32(g)+4))
				F = 0
				if base.B2i32(q == F)|base.B2i32(q == 25542640) == F {
					m.StepsLeft = b - 1
					Fn1062(m, q)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				if g == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, g)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		X = 0
		*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(X)
		m.StepsLeft = b - 1
		Fn8478(m, o, n+4)
		a = m.M
		b = m.StepsLeft
	}
	m.G0 = j + 32
	d = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+348)) = uint8(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+328)) = -2
	Y = 65533
	*(*uint16)(unsafe.Add(a, uint32(l0)+316)) = uint16(Y)
	*(*int32)(unsafe.Add(a, uint32(l0)+312)) = 4
	*(*int32)(unsafe.Add(a, uint32(l0)+304)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+280)) = d
	G = 17
	*(*uint8)(unsafe.Add(a, uint32(l0)+278)) = uint8(G)
	*(*uint16)(unsafe.Add(a, uint32(l0)+276)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+272)) = d
	H = 25879776
	*(*int32)(unsafe.Add(a, uint32(l0)+268)) = H
	*(*uint8)(unsafe.Add(a, uint32(l0)+266)) = uint8(G)
	*(*uint16)(unsafe.Add(a, uint32(l0)+264)) = uint16(d)
	*(*int32)(unsafe.Add(a, uint32(l0)+260)) = d
	*(*int32)(unsafe.Add(a, uint32(l0)+256)) = H
	f = 0
	*(*int64)(unsafe.Add(a, uint32(l0)+248)) = f
	I = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = I
	*(*int32)(unsafe.Add(a, uint32(l0)+416)) = d
	*(*int64)(unsafe.Add(a, uint32(l0)+408)) = f
	*(*uint16)(unsafe.Add(a, uint32(l0)+404)) = uint16(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+396)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+372)) = I
	*(*uint8)(unsafe.Add(a, uint32(l0)+368)) = uint8(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+360)) = 38654705671
	*(*int64)(unsafe.Add(a, uint32(l0)+352)) = f
	Z = 65535
	*(*uint16)(unsafe.Add(a, uint32(l0)+340)) = uint16(Z)
	*(*uint16)(unsafe.Add(a, uint32(l0)+392)) = uint16(d)
	*(*int64)(unsafe.Add(a, uint32(l0)+384)) = f
	*(*int64)(unsafe.Add(a, uint32(l0)+376)) = f
	*(*int32)(unsafe.Add(a, uint32(l0)+420)) = 3
	*(*int32)(unsafe.Add(a, uint32(l0)+424)) = 25543456
	*(*uint8)(unsafe.Add(a, uint32(l0)+428)) = uint8(d)
	J = l0 + 424
	aa = m.G0
	k = aa - 32
	m.G0 = k
	K = *(*int32)(unsafe.Add(a, _consts[77]))
	if K == 0 {
		*(*int32)(unsafe.Add(a, uint32(k)+28)) = 0
		m.StepsLeft = b - 1
		ab = Fn8475(m, k+28)
		a = m.M
		b = m.StepsLeft
		r = ab
	} else {
		r = K
	}
	if J == r {
	} else {
		s = l0 + 428
		ac = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
		if ac != 2 {
		} else {
			h = *(*int32)(unsafe.Add(a, uint32(J)+28))
			if h == 0 {
			} else {
				t = *(*int32)(unsafe.Add(a, uint32(h)+8))
				L = 0
				if base.B2i32(t == L)|base.B2i32(t == 25542640) == L {
					m.StepsLeft = b - 1
					Fn1062(m, t)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				u = *(*int32)(unsafe.Add(a, uint32(h)+4))
				N = 0
				if base.B2i32(u == N)|base.B2i32(u == 25542640) == N {
					m.StepsLeft = b - 1
					Fn1062(m, u)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				if h == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, h)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		ad = 0
		*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(ad)
		m.StepsLeft = b - 1
		Fn8478(m, s, r+4)
		a = m.M
		b = m.StepsLeft
	}
	m.G0 = k + 32
	ae = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+488)) = uint8(ae)
	*(*int32)(unsafe.Add(a, uint32(l0)+484)) = 25543456
	*(*int64)(unsafe.Add(a, uint32(l0)+476)) = 8589934592
	af = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+472)) = uint8(af)
	O = l0 + 484
	ag = m.G0
	l = ag - 32
	m.G0 = l
	P = *(*int32)(unsafe.Add(a, _consts[77]))
	if P == 0 {
		*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
		m.StepsLeft = b - 1
		ah = Fn8475(m, l+28)
		a = m.M
		b = m.StepsLeft
		v = ah
	} else {
		v = P
	}
	if O == v {
	} else {
		w = l0 + 488
		ai = int32(*(*uint8)(unsafe.Add(a, uint32(w))))
		if ai != 2 {
		} else {
			i = *(*int32)(unsafe.Add(a, uint32(O)+28))
			if i == 0 {
			} else {
				x = *(*int32)(unsafe.Add(a, uint32(i)+8))
				Q = 0
				if base.B2i32(x == Q)|base.B2i32(x == 25542640) == Q {
					m.StepsLeft = b - 1
					Fn1062(m, x)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				y = *(*int32)(unsafe.Add(a, uint32(i)+4))
				R = 0
				if base.B2i32(y == R)|base.B2i32(y == 25542640) == R {
					m.StepsLeft = b - 1
					Fn1062(m, y)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				if i == 25542640 {
				} else {
					m.StepsLeft = b - 1
					Fn1062(m, i)
					a = m.M
					b = m.StepsLeft
				}
			}
		}
		aj = 0
		*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(aj)
		m.StepsLeft = b - 1
		Fn8478(m, w, v+4)
		a = m.M
		b = m.StepsLeft
	}
	m.G0 = l + 32
	m.StepsLeft = b
	return l0
}
func Fn10048(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, aj, u, v, i, J, w, j, k, l, d, K, L, r, b, ak int32
	var x, N, O, P, al, f, y, e, am, Q, s, an, R, p, S, n int32
	var ao, ap, z, aq, ar, as, at, T, au, U, av, o, aw, ax, V, A int32
	var ay, t, B, az, W, aA, C, aB, g, aC, aD, D, aE, aF, aG, aH int32
	var X, aI, Y, aJ, q, aK, E, F, G, H, aL, aM, Z, aN, I, aa int32
	var aO, ab, aP, ac, aQ, aR, ad, ae, af, ag, aS int32
	var ah, ai float64
	h = 0
	aj = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h < aj {
		goto f
	}
	u = 6
	v = 1
	if base.F64_lt(base.F64_abs(l1), float64(2.1)) == 0 {
		j = u
		k = v
		l = h
		goto b
	}
	ah = base.F64_mul(l1, float64(100))
	if base.F64_lt(ah, float64(0)) != 0 {
		goto m
	}
	ai = float64(0.5)
n:
	i = base.I32_trunc_sat_f64_s(base.F64_add(ah, ai))
	if i < 0 {
		goto o
	}
	if i == 0 {
		goto p
	}
	if i == 100 {
		goto q
	}
	if i != 200 {
		j = u
		k = v
		l = h
		goto b
	}
	w = 4
g:
	j = w
	k = 0
	l = h
b:
	switch l2 {
	case 0:
		d = 10
		goto a
	case 1:
		goto r
	case 2:
		goto s
	case 3:
		goto t
	case 4:
		goto u
	case 5:
		goto v
	case 6:
		goto w
	case 7:
		goto x
	case 8:
		goto y
	case 9:
		goto z
	case 10:
		goto A
	case 11:
		goto B
	case 12:
		goto C
	case 13:
		goto D
	case 14:
		goto E
	default:
	}
d:
	m.StepsLeft = c - 1
	Fn10047(m, l0, l1, l2, l3, l4)
	a = m.M
	c = m.StepsLeft
f:
	m.StepsLeft = c
	return
q:
	w = 3
	goto g
p:
	j = 2
	k = 0
	l = 1
	goto b
F:
	J = 0
	j = J
	k = J
	l = h
	goto b
m:
	ai = float64(-0.5)
	goto n
o:
	if i == -200 {
		goto F
	}
	if i != -100 {
		j = u
		k = v
		l = h
		goto b
	}
	w = 1
	goto g
h:
	r = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	b = l3 + 4
	ak = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	x = ak
G:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	N = r + K*384 + L<<6 + 16 + x*5760
	O = int32(*(*uint16)(unsafe.Add(a, uint32(N)+4)))
	if 31 < uint32(O) {
		f = N
		y = O
		goto H
	}
	P = *(*int32)(unsafe.Add(a, uint32(r+20240+x<<2)))
	if P != -1 {
		x = P
		goto G
	}
	al = int32(*(*uint16)(unsafe.Add(a, uint32(r)+uint32(_consts[84]))))
	f = r + 20176
	y = al
H:
	e = *(*int32)(unsafe.Add(a, uint32(l3)+132))
	am = *(*int32)(unsafe.Add(a, uint32(f)+8))
	Q = base.I32_extend16_s(y)
	if Q < 0 {
		goto I
	}
	s = Q >> 5
J:
	switch s {
	case 0:
		goto c
	case 1:
		goto K
	default:
	}
	C = 0
	aB = 64
	g = s - C
	aC = *(*int32)(unsafe.Add(a, uint32(l4)))
	if C < aC {
		q = g
		goto e
	}
	if e != 0 {
		goto i
	}
	aD = *(*int32)(unsafe.Add(a, uint32(b)+124))
	D = aD - g
	if D < 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = D
	aE = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aE + g
	q = D
e:
	if g <= 0 {
		goto c
	}
	aK = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aK {
		goto c
	}
	E = 0
	F = C
	G = q << 1
	H = q
L:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(b)+4))
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aM != 0 {
		goto M
	}
	Z = l3 + 8
N:
	aN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	I = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if I < 0 {
		goto O
	}
	aa = I >> 5
P:
	if uint32(F) < uint32(aa) {
		goto Q
	}
	ac = 65535
R:
	*(*uint16)(unsafe.Add(a, uint32(Z+G))) = uint16(ac)
	aQ = *(*int32)(unsafe.Add(a, uint32(b)+84))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aR != 0 {
		goto S
	}
	ad = l3 + 88
T:
	*(*uint8)(unsafe.Add(a, uint32(ad+H))) = uint8(aB)
	ae = 2
	af = 1
	ag = F + af
	if s != ag {
		E = E + ae
		F = ag
		G = G + ae
		H = H + af
		goto L
	}
c:
	aS = *(*int32)(unsafe.Add(a, uint32(l3)+132))
	if aS != 0 {
		goto f
	}
	goto d
a:
	if k != 0 {
		goto d
	}
	K = d
	L = j
	goto h
w:
	d = 14
	goto a
v:
	d = 13
	goto a
E:
	d = 6
	goto a
D:
	d = 5
	goto a
C:
	d = 4
	goto a
B:
	d = 3
	goto a
A:
	d = 2
	goto a
z:
	d = 1
	goto a
y:
	d = 0
	goto a
x:
	if l == 0 {
		goto d
	}
	K = 11
	L = 5
	goto h
u:
	d = 7
	goto a
t:
	d = 8
	goto a
s:
	d = 9
	goto a
r:
	d = 12
	goto a
K:
	an = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if y&2 != 0 {
		goto U
	}
	R = an
V:
	p = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	S = 64
	if uint32(p) < 65536 {
		goto W
	}
	n = 2
X:
	ao = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < ao {
		goto j
	}
	if e != 0 {
		goto k
	}
	ap = *(*int32)(unsafe.Add(a, uint32(b)+124))
	z = ap - n
	if z < 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = z
	aq = *(*int32)(unsafe.Add(a, uint32(b)+128))
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = aq + n
	o = z
l:
	aw = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < aw {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(b)+84))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if V != 0 {
		goto Y
	}
	A = l3 + 88
Z:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+4))
	if V != 0 {
		goto aa
	}
	t = l3 + 8
ab:
	if uint32(p) <= 65535 {
		goto ac
	}
	B = 1
	az = int32(uint32(p)>>10) - 10304
	*(*uint16)(unsafe.Add(a, uint32(t+o<<(uint(B)%32)))) = uint16(az)
	W = o + B
	aA = p&1023 | 56320
	*(*uint16)(unsafe.Add(a, uint32(t+W<<(uint(B)%32)))) = uint16(aA)
	*(*uint8)(unsafe.Add(a, uint32(A+W))) = uint8(S)
ad:
	*(*uint8)(unsafe.Add(a, uint32(A+o))) = uint8(S)
j:
	goto c
I:
	s = am
	goto J
U:
	R = f + 6
	goto V
W:
	n = 1
	goto X
k:
	ar = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if e != ar {
		goto ae
	}
	as = *(*int32)(unsafe.Add(a, uint32(b)+8))
	at = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if at != 0 {
		goto af
	}
	T = 40
ag:
	au = *(*int32)(unsafe.Add(a, uint32(b)+124))
	U = au + e
	if !(T-U < n) {
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = e + n
		o = U
		goto l
	}
ae:
	m.StepsLeft = c - 1
	av = Fn9499(m, b, e, n, l4)
	a = m.M
	c = m.StepsLeft
	o = av
	goto l
af:
	T = as
	goto ag
Y:
	A = ax
	goto Z
aa:
	t = ay
	goto ab
ac:
	*(*uint16)(unsafe.Add(a, uint32(t+o<<1))) = uint16(p)
	goto ad
i:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+128))
	if e != aF {
		goto ah
	}
	aG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(b))))
	if aH != 0 {
		goto ai
	}
	X = 40
aj:
	aI = *(*int32)(unsafe.Add(a, uint32(b)+124))
	Y = aI + e
	if !(X-Y < g) {
		*(*int32)(unsafe.Add(a, uint32(b)+128)) = e + g
		q = Y
		goto e
	}
ah:
	m.StepsLeft = c - 1
	aJ = Fn9499(m, b, e, g, l4)
	a = m.M
	c = m.StepsLeft
	q = aJ
	goto e
ai:
	X = aG
	goto aj
M:
	Z = aL
	goto N
O:
	aa = aN
	goto P
Q:
	aO = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if I&2 != 0 {
		goto ak
	}
	ab = aO
al:
	aP = int32(*(*uint16)(unsafe.Add(a, uint32(ab+E))))
	ac = aP
	goto R
ak:
	ab = f + 6
	goto al
S:
	ad = aQ
	goto T
}
func Fn10212(m *base.Module, l0 int32, l1 float64) int32 {
	a := m.StepsLeft
	b := m.M
	var D, e, aj, g, s, ak, E, al, F, G, t, i, H, am, u, I int32
	var d, j, J, an, ao, K, L, v, ap int32
	var N, f, k, O, l, w, P, x, Q, R, S, n, y, T, z, U int64
	var V, c, W, o, A, X, Y, aq, Z, p, aa, ab, ac, B, ar, C int64
	var ad, q, ae, af, as int64
	var r, ag, h, ah, ai float64
	_ = al
	D = 0
	e = *(*int32)(unsafe.Add(b, uint32(l0)+68))
	aj = *(*int32)(unsafe.Add(b, uint32(e)))
	N = *(*int64)(unsafe.Add(b, uint32(aj)))
	g = *(*int32)(unsafe.Add(b, uint32(l0)+72))
	if 2 <= uint32(g) {
		goto f
	}
	p = N
g:
	r = base.F64_add(base.F64_mul(l1, base.F64_convert_i64_s(p)), float64(0.5))
	if uint64(base.I64_reinterpret_f64(r)&9223372036854775807) <= 9218868437227405312 {
		goto h
	}
	ac = 0
i:
	if g == 0 {
		d = D
		goto a
	}
	t = e
	B = 18014398509481984
	i = 0
	H = D
j:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	am = *(*int32)(unsafe.Add(b, uint32(t)))
	ar = *(*int64)(unsafe.Add(b, uint32(am)))
	C = base.I64_rem_s(ar*ac, p)
	ad = p - C
	if ad < C {
		goto k
	}
	q = C
l:
	if B <= q {
		ae = B
		u = H
		goto b
	}
	if base.B2i32(q == 0) == 0 {
		ae = q
		u = i
		goto b
	}
	d = i
a:
	j = d + 1
	if uint32(g) <= uint32(j) {
		v = d
		goto c
	}
	J = 2
	an = *(*int32)(unsafe.Add(b, uint32(e+j<<(uint(J)%32))))
	af = *(*int64)(unsafe.Add(b, uint32(an)))
	ao = *(*int32)(unsafe.Add(b, uint32(e+d<<(uint(J)%32))))
	as = *(*int64)(unsafe.Add(b, uint32(ao)))
	if af != as {
		v = d
		goto c
	}
	ai = base.F64_mul(l1, base.F64_convert_i64_s(af))
	if base.F64_ge(ai, float64(2)) != 0 {
		goto m
	}
	K = d
n:
	if base.F64_lt(ai, float64(0.5)) != 0 {
		goto o
	}
	L = K
p:
	v = L
c:
	ap = *(*int32)(unsafe.Add(b, uint32(e+v<<2)))
	m.StepsLeft = a
	return ap
f:
	f = N
	s = 1
q:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ak = *(*int32)(unsafe.Add(b, uint32(e+s<<2)))
	k = *(*int64)(unsafe.Add(b, uint32(ak)))
	if base.I32_wrap_i64(k|f)&1 != 0 {
		goto r
	}
	l = f
	w = k
	P = 0
s:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	x = 1
	Q = P + x
	R = w >> (uint(x) % 64)
	S = l >> (uint(x) % 64)
	if (w|l)&2 == 0 {
		l = S
		w = R
		P = Q
		goto s
	}
	n = S
	y = R
	T = Q
	E = base.B2i32(l&2 == 0)
t:
	if E != 0 {
		goto u
	}
	z = 0 - y
v:
	if base.B2i32(z == 0) == 0 {
		goto w
	}
	Y = n
x:
	aq = base.I64_div_s(f, Y<<(uint(T)%64))
	Z = aq * k
	F = s + 1
	if F != g {
		f = Z
		s = F
		goto q
	}
	p = Z
	goto g
r:
	O = 0
	n = f
	y = k
	T = O
	E = base.B2i32(f&1 == O)
	goto t
u:
	z = n
	goto v
w:
	U = n
	V = y
	c = z
d:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	W = 1
	if c&W == 0 {
		c = c >> (uint(W) % 64)
		goto d
	}
	al = base.B2i32(0 < c)
	if 0 < c {
		goto y
	}
	o = U
z:
	if 0 < c {
		goto A
	}
	A = 0 - c
B:
	X = o - A
	if X != 0 {
		U = o
		V = A
		c = X
		goto d
	}
	Y = o
	goto x
y:
	o = c
	goto z
A:
	A = V
	goto B
h:
	ag = float64(-1.8014398509481984e+16)
	if base.F64_lt(r, ag) != 0 {
		h = ag
		goto e
	}
	if base.F64_gt(r, float64(1.8014398509481984e+16)) == 0 {
		h = r
		goto e
	}
	h = float64(1.8014398509481984e+16)
e:
	G = base.F64_lt(h, float64(0))
	if G != 0 {
		goto C
	}
	ah = h
D:
	aa = base.I64_trunc_sat_f64_s(base.F64_floor(ah))
	if G != 0 {
		goto E
	}
	ab = aa
F:
	ac = ab
	goto i
C:
	ah = base.F64_neg(h)
	goto D
E:
	ab = 0 - aa
	goto F
G:
	d = u
	goto a
b:
	I = i + 1
	if g != I {
		t = t + 4
		B = ae
		i = I
		H = u
		goto j
	}
	goto G
k:
	q = ad
	goto l
m:
	K = j
	goto n
o:
	L = j
	goto p
}
func Fn10236(m *base.Module, l0 int32, l1 float64, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aK, c, aL, aM, aN, i, aO, N, g, aP, j, y, aQ, O, aR, P int32
	var Q, z, o, R, aS, A, S, f, p, T, aT, aU, U, V, B, aV int32
	var W, aW, aX, C, aY, q, X, aZ, a0, Y, D, Z, aa, a1, a2, a3 int32
	var a4, a5, E, ab, a6, k, ac, ad, a7, a8, a9, ae, ba, af, bb, ag int32
	var d, ah, ai, r, aj, l, ak, al, am, n, an float64
	var ao, h, s, ap, t, F, aq, G, ar, as, at, u, H, au, I, av int64
	var aw, e, ax, v, J, ay, az, bc, aA, w, aB, aC, aD, K, bd, L int64
	var aE, x, aF, aG, be, aH, aI, aJ int64
	_, _, _ = aR, a3, a7
	aK = m.G0
	c = aK - 80
	m.G0 = c
	aL = *(*int32)(unsafe.Add(a, uint32(l5)))
	if 0 < aL {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(l0)))
	aN = *(*int32)(unsafe.Add(a, uint32(aM)+36))
	m.StepsLeft = b - 1
	d = m.T0[aN].(func(*base.Module, int32, float64) float64)(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	ah = base.F64_abs(d)
	if base.F64_eq(ah, math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto j
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if base.F64_eq(base.F64_floor(d), d) != 0 {
		goto k
	}
	if q == 0 {
		goto b
	}
	if 64 <= l4 {
		goto l
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Y = Fn10213(m, q, d)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn10224(m, Y, d, l2, a0+l3, l4+1, l5)
	a = m.M
	b = m.StepsLeft
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return
j:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(i)+120)))
	if aO != 0 {
		goto m
	}
	W = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if W != 0 {
		C = W
		goto c
	}
	aW = *(*int32)(unsafe.Add(a, uint32(i)+104))
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+172))
	C = aX
c:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn10224(m, C, d, l2, aY+l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	goto a
m:
	ai = math.Float64frombits(uint64(0x7ff0000000000000))
	N = 0
	g = *(*int32)(unsafe.Add(a, uint32(i)+68))
	aP = *(*int32)(unsafe.Add(a, uint32(g)))
	ao = *(*int64)(unsafe.Add(a, uint32(aP)))
	j = *(*int32)(unsafe.Add(a, uint32(i)+72))
	if 2 <= uint32(j) {
		goto n
	}
	w = ao
o:
	r = base.F64_add(base.F64_mul(ai, base.F64_convert_i64_s(w)), float64(0.5))
	if uint64(base.I64_reinterpret_f64(r)&9223372036854775807) <= 9218868437227405312 {
		goto p
	}
	aD = 0
q:
	if j == 0 {
		f = N
		goto d
	}
	z = g
	K = 18014398509481984
	o = 0
	R = N
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aS = *(*int32)(unsafe.Add(a, uint32(z)))
	bd = *(*int64)(unsafe.Add(a, uint32(aS)))
	L = base.I64_rem_s(bd*aD, w)
	aE = w - L
	if aE < L {
		goto s
	}
	x = L
t:
	if K <= x {
		aF = K
		A = R
		goto e
	}
	if base.B2i32(x == 0) == 0 {
		aF = x
		A = o
		goto e
	}
	f = o
d:
	p = f + 1
	if uint32(j) <= uint32(p) {
		B = f
		goto f
	}
	T = 2
	aT = *(*int32)(unsafe.Add(a, uint32(g+p<<(uint(T)%32))))
	aG = *(*int64)(unsafe.Add(a, uint32(aT)))
	aU = *(*int32)(unsafe.Add(a, uint32(g+f<<(uint(T)%32))))
	be = *(*int64)(unsafe.Add(a, uint32(aU)))
	if aG != be {
		B = f
		goto f
	}
	al = base.F64_mul(ai, base.F64_convert_i64_s(aG))
	if base.F64_ge(al, float64(2)) != 0 {
		goto u
	}
	U = f
v:
	if base.F64_lt(al, float64(0.5)) != 0 {
		goto w
	}
	V = U
x:
	B = V
f:
	aV = *(*int32)(unsafe.Add(a, uint32(g+B<<2)))
	C = aV
	goto c
n:
	h = ao
	y = 1
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(g+y<<2)))
	s = *(*int64)(unsafe.Add(a, uint32(aQ)))
	if base.I32_wrap_i64(s|h)&1 != 0 {
		goto z
	}
	t = h
	F = s
	aq = 0
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	G = 1
	ar = aq + G
	as = F >> (uint(G) % 64)
	at = t >> (uint(G) % 64)
	if (F|t)&2 == 0 {
		t = at
		F = as
		aq = ar
		goto A
	}
	u = at
	H = as
	au = ar
	O = base.B2i32(t&2 == 0)
B:
	if O != 0 {
		goto C
	}
	I = 0 - H
D:
	if base.B2i32(I == 0) == 0 {
		goto E
	}
	az = u
F:
	bc = base.I64_div_s(h, az<<(uint(au)%64))
	aA = bc * s
	P = y + 1
	if P != j {
		h = aA
		y = P
		goto y
	}
	w = aA
	goto o
z:
	ap = 0
	u = h
	H = s
	au = ap
	O = base.B2i32(h&1 == ap)
	goto B
C:
	I = u
	goto D
E:
	av = u
	aw = H
	e = I
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = 1
	if e&ax == 0 {
		e = e >> (uint(ax) % 64)
		goto g
	}
	aR = base.B2i32(0 < e)
	if 0 < e {
		goto G
	}
	v = av
H:
	if 0 < e {
		goto I
	}
	J = 0 - e
J:
	ay = v - J
	if ay != 0 {
		av = v
		aw = J
		e = ay
		goto g
	}
	az = v
	goto F
G:
	v = e
	goto H
I:
	J = aw
	goto J
p:
	aj = float64(-1.8014398509481984e+16)
	if base.F64_lt(r, aj) != 0 {
		l = aj
		goto h
	}
	if base.F64_gt(r, float64(1.8014398509481984e+16)) == 0 {
		l = r
		goto h
	}
	l = float64(1.8014398509481984e+16)
h:
	Q = base.F64_lt(l, float64(0))
	if Q != 0 {
		goto K
	}
	ak = l
L:
	aB = base.I64_trunc_sat_f64_s(base.F64_floor(ak))
	if Q != 0 {
		goto M
	}
	aC = aB
N:
	aD = aC
	goto q
K:
	ak = base.F64_neg(l)
	goto L
M:
	aC = 0 - aB
	goto N
O:
	f = A
	goto d
e:
	S = o + 1
	if j != S {
		z = z + 4
		K = aF
		o = S
		R = A
		goto r
	}
	goto O
s:
	x = aE
	goto t
u:
	U = p
	goto v
w:
	V = p
	goto x
b:
	D = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	if D == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	Z = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+4)) = uint16(Z)
	aa = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = aa
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 4294967295
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 25872676
	a1 = *(*int32)(unsafe.Add(a, uint32(D)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+32))
	m.StepsLeft = b - 1
	a3 = m.T0[a2].(func(*base.Module, int32, float64, int32, int32) int32)(m, D, d, c, c - -64)
	a = m.M
	b = m.StepsLeft
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E = int32(*(*int16)(unsafe.Add(a, uint32(c)+4)))
	if E&Z != 0 {
		goto P
	}
	ab = a5
Q:
	a6 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if E < 0 {
		goto R
	}
	k = E >> 5
S:
	ac = 0
	if ac < k {
		goto T
	}
	ad = ac
U:
	m.StepsLeft = b - 1
	a7 = Fn8759(m, l2, a4+l3, aa, ab, k>>31&k, ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c))) = 25837860
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	if a8&4 == 0 {
		goto a
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ae = a9 - 4
	ba = *(*int32)(unsafe.Add(a, uint32(ae)))
	af = ba - 1
	*(*int32)(unsafe.Add(a, uint32(ae))) = af
	if af != 0 {
		goto a
	}
	bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ag = bb - 4
	if ag == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, ag)
	a = m.M
	b = m.StepsLeft
	goto a
k:
	if q == 0 {
		goto b
	}
	if uint64(base.I64_reinterpret_f64(ah)) <= 9218868437227405312 {
		goto V
	}
	aJ = 0
W:
	aZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	m.StepsLeft = b - 1
	Fn10211(m, q, aJ, l2, aZ+l3, l4, l5)
	a = m.M
	b = m.StepsLeft
	goto a
V:
	am = float64(-1.8014398509481984e+16)
	if base.F64_lt(d, am) != 0 {
		n = am
		goto i
	}
	if base.F64_gt(d, float64(1.8014398509481984e+16)) == 0 {
		n = d
		goto i
	}
	n = float64(1.8014398509481984e+16)
i:
	X = base.F64_lt(n, float64(0))
	if X != 0 {
		goto X
	}
	an = n
Y:
	aH = base.I64_trunc_sat_f64_s(base.F64_floor(an))
	if X != 0 {
		goto Z
	}
	aI = aH
aa:
	aJ = aI
	goto W
X:
	an = base.F64_neg(n)
	goto Y
Z:
	aI = 0 - aH
	goto aa
l:
	*(*int32)(unsafe.Add(a, uint32(l5))) = 27
	goto a
P:
	ab = c + 6
	goto Q
R:
	k = a6
	goto S
T:
	ad = k
	goto U
}
func Fn10289(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var T, d, c, e, B, U, V, o, C, p, W, g, q, D, r, E int32
	var X, Y, h, s, F, t, G, Z, j, H, aa, ab, I, ac, ad, ae int32
	var J, af, u, K, L, N, k, v, i, ag, O, ah, ai, P, aj, Q int32
	var w, x, ak, R, al, am, an, ao, l, S, ap, f, y, z, aq, ar int32
	var as, n int32
	var A int64
	var at float64
	_, _, _ = U, V, ac
	T = m.G0
	d = T - 16
	m.G0 = d
	m.StepsLeft = b - 1
	c = Fn1061(m, 232)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		e = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(e)
		B = 25543456
		*(*int32)(unsafe.Add(a, uint32(c)+4)) = B
		*(*int32)(unsafe.Add(a, uint32(c))) = 25872636
		m.StepsLeft = b - 1
		U = Fn8480(m, c+4, e, e)
		a = m.M
		b = m.StepsLeft
		*(*uint8)(unsafe.Add(a, uint32(c)+44)) = uint8(e)
		*(*int32)(unsafe.Add(a, uint32(c)+40)) = B
		m.StepsLeft = b - 1
		V = Fn8480(m, c+40, e, e)
		a = m.M
		b = m.StepsLeft
		if c != l0 {
			o = c + 44
			C = 8
			p = c + C
			W = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
			if W != 2 {
			} else {
				g = *(*int32)(unsafe.Add(a, uint32(c)+32))
				if g == 0 {
				} else {
					q = *(*int32)(unsafe.Add(a, uint32(g)+8))
					D = 0
					if base.B2i32(q == D)|base.B2i32(q == 25542640) == D {
						m.StepsLeft = b - 1
						Fn1062(m, q)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					r = *(*int32)(unsafe.Add(a, uint32(g)+4))
					E = 0
					if base.B2i32(r == E)|base.B2i32(r == 25542640) == E {
						m.StepsLeft = b - 1
						Fn1062(m, r)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if g == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, g)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			X = 0
			*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(X)
			m.StepsLeft = b - 1
			Fn8478(m, p, l0+C)
			a = m.M
			b = m.StepsLeft
			Y = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
			if Y != 2 {
			} else {
				h = *(*int32)(unsafe.Add(a, uint32(c)+68))
				if h == 0 {
				} else {
					s = *(*int32)(unsafe.Add(a, uint32(h)+8))
					F = 0
					if base.B2i32(s == F)|base.B2i32(s == 25542640) == F {
						m.StepsLeft = b - 1
						Fn1062(m, s)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					t = *(*int32)(unsafe.Add(a, uint32(h)+4))
					G = 0
					if base.B2i32(t == G)|base.B2i32(t == 25542640) == G {
						m.StepsLeft = b - 1
						Fn1062(m, t)
						a = m.M
						b = m.StepsLeft
					} else {
					}
					if h == 25542640 {
					} else {
						m.StepsLeft = b - 1
						Fn1062(m, h)
						a = m.M
						b = m.StepsLeft
					}
				}
			}
			Z = 0
			*(*uint8)(unsafe.Add(a, uint32(o))) = uint8(Z)
			m.StepsLeft = b - 1
			Fn8478(m, o, l0+44)
			a = m.M
			b = m.StepsLeft
		} else {
		}
		j = 0
		*(*uint8)(unsafe.Add(a, uint32(c)+80)) = uint8(j)
		*(*int32)(unsafe.Add(a, uint32(c)+76)) = 25543456
		*(*int32)(unsafe.Add(a, uint32(c))) = 25897712
		H = 80
		m.StepsLeft = b - 1
		Fn8478(m, c+H, l0+H)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(c)+112)) = 25897936
		aa = 2
		*(*uint16)(unsafe.Add(a, uint32(c)+124)) = uint16(aa)
		*(*int32)(unsafe.Add(a, uint32(c)+120)) = 25837860
		ab = *(*int32)(unsafe.Add(a, uint32(l0)+116))
		*(*int32)(unsafe.Add(a, uint32(c)+116)) = ab
		I = 120
		m.StepsLeft = b - 1
		ac = Fn8750(m, c+I, l0+I, j)
		a = m.M
		b = m.StepsLeft
		A = 0
		*(*int64)(unsafe.Add(a, uint32(c)+200)) = A
		*(*int64)(unsafe.Add(a, uint32(c)+192)) = A
		*(*int64)(unsafe.Add(a, uint32(c)+184)) = A
		ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+208)))
		*(*uint8)(unsafe.Add(a, uint32(c)+208)) = uint8(ad)
		ae = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+209)))
		*(*uint16)(unsafe.Add(a, uint32(c)+209)) = uint16(ae)
		*(*int32)(unsafe.Add(a, uint32(d)+12)) = j
		J = 112
		m.StepsLeft = b - 1
		af = Fn10296(m, c+J, l0+J, d+12)
		a = m.M
		b = m.StepsLeft
		if af == j {
			u = 0
			*(*int32)(unsafe.Add(a, uint32(c)+204)) = u
			*(*int32)(unsafe.Add(a, uint32(c)+192)) = u
			*(*int32)(unsafe.Add(a, uint32(c)+207)) = u
			K = int32(*(*uint16)(unsafe.Add(a, uint32(c)+124)))
			if K&1 != 0 {
				L = 2
			} else {
				L = K & 30
			}
			*(*uint16)(unsafe.Add(a, uint32(c)+124)) = uint16(L)
		} else {
		}
		N = c + 76
		k = 0
		*(*int32)(unsafe.Add(a, uint32(c)+212)) = k
		*(*int32)(unsafe.Add(a, uint32(c)+228)) = k
		*(*int32)(unsafe.Add(a, uint32(c)+224)) = 25897768
		at = *(*float64)(unsafe.Add(a, uint32(l0)+216))
		*(*float64)(unsafe.Add(a, uint32(c)+216)) = at
		*(*int32)(unsafe.Add(a, uint32(d)+8)) = k
		v = *(*int32)(unsafe.Add(a, uint32(l0)+212))
		if v == k {
			m.StepsLeft = b - 1
			i = Fn11024(m, N, d+8, 25895896)
			a = m.M
			b = m.StepsLeft
			ag = *(*int32)(unsafe.Add(a, uint32(d)+8))
			if 0 < ag {
				l = 0
			} else {
				O = *(*int32)(unsafe.Add(a, uint32(i)+16))
				ah = *(*int32)(unsafe.Add(a, uint32(O)))
				ai = *(*int32)(unsafe.Add(a, uint32(ah)+16))
				m.StepsLeft = b - 1
				P = m.T0[ai].(func(*base.Module, int32) int32)(m, O)
				a = m.M
				b = m.StepsLeft
				aj = *(*int32)(unsafe.Add(a, uint32(i)+8))
				Q = aj - 1
				*(*int32)(unsafe.Add(a, uint32(i)+8)) = Q
				if Q == 0 {
					w = *(*int32)(unsafe.Add(a, uint32(i)+12))
					if w != 0 {
						x = w
					} else {
						x = i
					}
					ak = *(*int32)(unsafe.Add(a, uint32(x)))
					if w != 0 {
						R = 12
					} else {
						R = 4
					}
					al = *(*int32)(unsafe.Add(a, uint32(ak+R)))
					m.StepsLeft = b - 1
					m.T0[al].(func(*base.Module, int32))(m, x)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				if P != 0 {
					l = P
				} else {
					*(*int32)(unsafe.Add(a, uint32(d)+8)) = 7
					l = 0
				}
			}
		} else {
			am = *(*int32)(unsafe.Add(a, uint32(v)))
			an = *(*int32)(unsafe.Add(a, uint32(am)+16))
			m.StepsLeft = b - 1
			ao = m.T0[an].(func(*base.Module, int32) int32)(m, v)
			a = m.M
			b = m.StepsLeft
			l = ao
		}
		*(*int32)(unsafe.Add(a, uint32(c)+212)) = l
		S = *(*int32)(unsafe.Add(a, uint32(l0)+228))
		if S == 0 {
			m.StepsLeft = b - 1
			ap = Fn9974(m, N, d+8)
			a = m.M
			b = m.StepsLeft
			n = ap
		} else {
			m.StepsLeft = b - 1
			f = Fn1061(m, 16)
			a = m.M
			b = m.StepsLeft
			if f == 0 {
				n = 0
			} else {
				y = 0
				*(*int32)(unsafe.Add(a, uint32(f)+12)) = y
				*(*int64)(unsafe.Add(a, uint32(f)+4)) = 0
				*(*int32)(unsafe.Add(a, uint32(f))) = 25893048
				m.StepsLeft = b - 1
				z = Fn9963(m, f, S)
				a = m.M
				b = m.StepsLeft
				aq = *(*int32)(unsafe.Add(a, uint32(f)+12))
				if aq <= y {
					n = z
				} else {
					ar = *(*int32)(unsafe.Add(a, uint32(z)))
					as = *(*int32)(unsafe.Add(a, uint32(ar)+4))
					m.StepsLeft = b - 1
					m.T0[as].(func(*base.Module, int32))(m, z)
					a = m.M
					b = m.StepsLeft
					n = y
				}
			}
		}
		*(*int32)(unsafe.Add(a, uint32(c)+228)) = n
	} else {
	}
	m.G0 = d + 16
	m.StepsLeft = b
	return c
}
func Fn10410(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var i, K, L, N, j, O, k, P, l, d, Q, R, S, T, n, U int32
	var o, V, p, W, X, q, Y, r, Z, s, aa, t, e, u, v, ab int32
	var w, ac, ad, f, x, y, z, A, B, g, C, D, ae, c, E, af int32
	var h, F, ag, G, H, I, J int32
	i = 0
	*(*int32)(unsafe.Add(a, uint32(l0))) = 25902228
	K = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+20)) = 6242
	*(*int32)(unsafe.Add(a, uint32(l0)+376)) = 25837860
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+380)))
	if L&4 == i {
	} else {
		N = *(*int32)(unsafe.Add(a, uint32(l0)+392))
		j = N - 4
		O = *(*int32)(unsafe.Add(a, uint32(j)))
		k = O - 1
		*(*int32)(unsafe.Add(a, uint32(j))) = k
		if k != 0 {
		} else {
			P = *(*int32)(unsafe.Add(a, uint32(l0)+392))
			l = P - 4
			if l == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, l)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	d = *(*int32)(unsafe.Add(a, uint32(l0)+372))
	if d != 0 {
		Q = *(*int32)(unsafe.Add(a, uint32(d)))
		R = *(*int32)(unsafe.Add(a, uint32(Q)+4))
		m.StepsLeft = b - 1
		m.T0[R].(func(*base.Module, int32))(m, d)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 25837860
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+312)))
	if S&4 == 0 {
	} else {
		T = *(*int32)(unsafe.Add(a, uint32(l0)+324))
		n = T - 4
		U = *(*int32)(unsafe.Add(a, uint32(n)))
		o = U - 1
		*(*int32)(unsafe.Add(a, uint32(n))) = o
		if o != 0 {
		} else {
			V = *(*int32)(unsafe.Add(a, uint32(l0)+324))
			p = V - 4
			if p == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, p)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+244)) = 25837860
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+248)))
	if W&4 == 0 {
	} else {
		X = *(*int32)(unsafe.Add(a, uint32(l0)+260))
		q = X - 4
		Y = *(*int32)(unsafe.Add(a, uint32(q)))
		r = Y - 1
		*(*int32)(unsafe.Add(a, uint32(q))) = r
		if r != 0 {
		} else {
			Z = *(*int32)(unsafe.Add(a, uint32(l0)+260))
			s = Z - 4
			if s == 25542640 {
			} else {
				m.StepsLeft = b - 1
				Fn1062(m, s)
				a = m.M
				b = m.StepsLeft
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+220)) = 25857440
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+236))
	if aa == 0 {
	} else {
		t = *(*int32)(unsafe.Add(a, uint32(l0)+224))
		if t <= 0 {
		} else {
			e = 0
			u = i
			v = t
			for {
				b--
				if b < 0 {
					b = base.StepsOut(m, b)
				}
				ab = *(*int32)(unsafe.Add(a, uint32(l0)+232))
				w = *(*int32)(unsafe.Add(a, uint32(ab+e)))
				if w != 0 {
					ac = *(*int32)(unsafe.Add(a, uint32(l0)+236))
					m.StepsLeft = b - 1
					m.T0[ac].(func(*base.Module, int32))(m, w)
					a = m.M
					b = m.StepsLeft
					ad = *(*int32)(unsafe.Add(a, uint32(l0)+224))
					f = ad
				} else {
					f = v
				}
				x = u + 1
				if x < f {
					e = e + 4
					u = x
					v = f
					continue
				}
				break
				break
			}
		}
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+224)) = 0
	y = *(*int32)(unsafe.Add(a, uint32(l0)+232))
	if y != 25542640 {
		m.StepsLeft = b - 1
		Fn1062(m, y)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	z = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+232)) = z
	A = *(*int32)(unsafe.Add(a, uint32(l0)+172))
	if z < A {
		B = 0
		g = B
		C = A
		D = B
		for {
			b--
			if b < 0 {
				b = base.StepsOut(m, b)
			}
			ae = *(*int32)(unsafe.Add(a, uint32(l0)+176))
			c = *(*int32)(unsafe.Add(a, uint32(ae+g)))
			if c != 0 {
				E = *(*int32)(unsafe.Add(a, uint32(c)))
				if E != 0 {
					m.StepsLeft = b - 1
					Fn8591(m, E)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				if c != 25542640 {
					m.StepsLeft = b - 1
					Fn1062(m, c)
					a = m.M
					b = m.StepsLeft
				} else {
				}
				af = *(*int32)(unsafe.Add(a, uint32(l0)+172))
				h = af
			} else {
				h = C
			}
			F = D + 1
			if F < h {
				g = g + 4
				C = h
				D = F
				continue
			}
			break
			break
		}
	} else {
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+184)))
	if ag == 0 {
	} else {
		G = *(*int32)(unsafe.Add(a, uint32(l0)+176))
		if G == 25542640 {
		} else {
			m.StepsLeft = b - 1
			Fn1062(m, G)
			a = m.M
			b = m.StepsLeft
		}
	}
	H = *(*int32)(unsafe.Add(a, uint32(l0)+116))
	if H != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, H)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	I = *(*int32)(unsafe.Add(a, uint32(l0)+60))
	if I != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, I)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if J != 0 {
		m.StepsLeft = b - 1
		Fn8591(m, J)
		a = m.M
		b = m.StepsLeft
	} else {
	}
	m.StepsLeft = b
	return l0
}
func Fn10482(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, e, c, i, F, G, d, H, I, t, J, u, K, v, j, L int32
	var N, k, O, P, l, Q, R, S, T, U, V, n, W, X, h, o int32
	var w, f, Y, x, p, q, Z, y, aa, z, r, A, B, C, s, ab int32
	var ac, D, g int32
	E = m.G0
	e = E - 16
	m.G0 = e
	c = *(*int32)(unsafe.Add(a, uint32(l0)+348))
	if c == 0 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if i != 0 {
		goto e
	}
f:
	d = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if d == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25837860
	H = int32(*(*uint8)(unsafe.Add(a, uint32(d)+28)))
	if H&4 == 0 {
		goto a
	}
	I = *(*int32)(unsafe.Add(a, uint32(d)+40))
	t = I - 4
	J = *(*int32)(unsafe.Add(a, uint32(t)))
	u = J - 1
	*(*int32)(unsafe.Add(a, uint32(t))) = u
	if u != 0 {
		goto a
	}
	K = *(*int32)(unsafe.Add(a, uint32(d)+40))
	v = K - 4
	if v == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
a:
	if d == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, d)
	a = m.M
	b = m.StepsLeft
d:
	j = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if j != 0 {
		goto g
	}
h:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = 0
	if c == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
c:
	k = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = k
	O = *(*int32)(unsafe.Add(a, uint32(l1)))
	P = *(*int32)(unsafe.Add(a, uint32(O)+104))
	m.StepsLeft = b - 1
	m.T0[P].(func(*base.Module, int32, int32))(m, l1, k)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	l = Fn899(m, l1, 25896052, 25895488, k)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto i
	}
j:
	S = *(*int32)(unsafe.Add(a, uint32(l1)))
	T = *(*int32)(unsafe.Add(a, uint32(S)+92))
	m.StepsLeft = b - 1
	m.T0[T].(func(*base.Module, int32, int32))(m, l1, 1)
	a = m.M
	b = m.StepsLeft
	U = *(*int32)(unsafe.Add(a, uint32(l1)))
	V = *(*int32)(unsafe.Add(a, uint32(U)+120))
	m.StepsLeft = b - 1
	m.T0[V].(func(*base.Module, int32, int32))(m, l1, 0)
	a = m.M
	b = m.StepsLeft
	n = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if n != 0 {
		goto k
	}
l:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = l1
	h = *(*int32)(unsafe.Add(a, uint32(l0)+344))
	if h != 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = 0
	B = l1
n:
	C = 0
	m.StepsLeft = b - 1
	s = Fn899(m, B, 25896052, 25895488, C)
	a = m.M
	b = m.StepsLeft
	if s == C {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(s)))
	ac = *(*int32)(unsafe.Add(a, uint32(ab)+156))
	m.StepsLeft = b - 1
	D = m.T0[ac].(func(*base.Module, int32) int32)(m, s)
	a = m.M
	b = m.StepsLeft
	if D == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	g = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if g != 0 {
		goto o
	}
p:
	*(*int32)(unsafe.Add(a, uint32(l0)+348)) = g
b:
	m.G0 = e + 16
	m.StepsLeft = b
	return
e:
	F = *(*int32)(unsafe.Add(a, uint32(i)))
	G = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = b - 1
	m.T0[G].(func(*base.Module, int32))(m, i)
	a = m.M
	b = m.StepsLeft
	goto f
g:
	L = *(*int32)(unsafe.Add(a, uint32(j)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	m.T0[N].(func(*base.Module, int32))(m, j)
	a = m.M
	b = m.StepsLeft
	goto h
i:
	Q = *(*int32)(unsafe.Add(a, uint32(l)))
	R = *(*int32)(unsafe.Add(a, uint32(Q)+264))
	m.StepsLeft = b - 1
	m.T0[R].(func(*base.Module, int32, int32))(m, l, 0)
	a = m.M
	b = m.StepsLeft
	goto j
k:
	W = *(*int32)(unsafe.Add(a, uint32(n)))
	X = *(*int32)(unsafe.Add(a, uint32(W)+4))
	m.StepsLeft = b - 1
	m.T0[X].(func(*base.Module, int32))(m, n)
	a = m.M
	b = m.StepsLeft
	goto l
m:
	o = 0
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	w = o + h
	f = *(*int32)(unsafe.Add(a, uint32(w)))
	if f != 0 {
		goto r
	}
s:
	z = o + 4
	if z != 152 {
		o = z
		goto q
	}
	if h != 25542640 {
		goto t
	}
u:
	r = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+344)) = r
	A = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = r
	if A == r {
		goto b
	}
	B = A
	goto n
r:
	Y = *(*int32)(unsafe.Add(a, uint32(f)+8))
	x = Y - 1
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = x
	if x == 0 {
		goto v
	}
w:
	*(*int32)(unsafe.Add(a, uint32(w))) = 0
	goto s
v:
	p = *(*int32)(unsafe.Add(a, uint32(f)+12))
	if p != 0 {
		goto x
	}
	q = f
y:
	Z = *(*int32)(unsafe.Add(a, uint32(q)))
	if p != 0 {
		goto z
	}
	y = 4
A:
	aa = *(*int32)(unsafe.Add(a, uint32(Z+y)))
	m.StepsLeft = b - 1
	m.T0[aa].(func(*base.Module, int32))(m, q)
	a = m.M
	b = m.StepsLeft
	goto w
x:
	q = p
	goto y
z:
	y = 12
	goto A
t:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto u
o:
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(g))) = 2
	m.StepsLeft = b - 1
	Fn9850(m, g, l0+284, D, e+12)
	a = m.M
	b = m.StepsLeft
	goto p
}
func Fn10559(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var ah, b, ai, f, aj, ak, h, al, p, am, g, q, A, an, ao, ap int32
	var aq, l, B, v, C, D, ar, as, E, F, r, w, G, H, x, I int32
	var s, at, J, K, n, au, L, y, av, aw, ax, N, O, ay, az, aA int32
	var P, Q, d, i, t, aB, R, S, aC, aD, z, T, aE, j, U, aF int32
	var aG, u, k, aH, V, W, X, aI, aJ, Y, aK, Z, aL, aa, aM, ab int32
	var e, aN, aO, ac, ad, aP, ae, aQ, af, ag int32
	var o, aR int64
	_, _ = aI, aN
	ah = m.G0
	b = ah - 448
	m.G0 = b
	ai = *(*int32)(unsafe.Add(a, uint32(l4)))
	if ai <= 0 {
		goto j
	}
k:
	m.G0 = b + 448
	m.StepsLeft = c
	return l2
j:
	f = 0
	*(*int32)(unsafe.Add(a, uint32(b)+352)) = f
	*(*uint8)(unsafe.Add(a, uint32(b)+220)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+216)) = 8
	*(*uint8)(unsafe.Add(a, uint32(b)+208)) = uint8(f)
	*(*int64)(unsafe.Add(a, uint32(b)+200)) = 20
	*(*uint8)(unsafe.Add(a, uint32(b)+76)) = uint8(f)
	o = 0
	*(*int64)(unsafe.Add(a, uint32(b)+368)) = o
	*(*uint8)(unsafe.Add(a, uint32(b)+364)) = uint8(f)
	*(*int32)(unsafe.Add(a, uint32(b)+360)) = 25882208
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25887292
	*(*uint16)(unsafe.Add(a, uint32(b)+376)) = uint16(f)
	*(*int64)(unsafe.Add(a, uint32(b)+384)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+392)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+400)) = o
	*(*int64)(unsafe.Add(a, uint32(b)+408)) = o
	*(*uint16)(unsafe.Add(a, uint32(b)+416)) = uint16(f)
	*(*int32)(unsafe.Add(a, uint32(b)+424)) = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+428)) = f
	*(*uint16)(unsafe.Add(a, uint32(b)+432)) = uint16(f)
	aj = 17
	*(*uint8)(unsafe.Add(a, uint32(b)+434)) = uint8(aj)
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = 8637602
	*(*int32)(unsafe.Add(a, uint32(b)+212)) = b + 224
	m.StepsLeft = c - 1
	Fn9336(m, l1, b+360, l4)
	a = m.M
	c = m.StepsLeft
	ak = *(*int32)(unsafe.Add(a, uint32(l4)))
	if f < ak {
		goto a
	}
	h = b + 72
	m.StepsLeft = c - 1
	Fn9548(m, l0+80, h, l4)
	a = m.M
	c = m.StepsLeft
	al = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < al {
		goto a
	}
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = 0
	p = 0
	am = m.G0
	g = am - 32
	m.G0 = g
	q = *(*int32)(unsafe.Add(a, uint32(l3)+4))
	if q == -1 {
		n = p
		goto b
	}
	if 14 <= uint32(q) {
		goto l
	}
	A = 2
	*(*uint8)(unsafe.Add(a, uint32(g)+24)) = uint8(A)
	*(*int64)(unsafe.Add(a, uint32(g))) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = q
	aR = *(*int64)(unsafe.Add(a, uint32(l3)+8))
	*(*int64)(unsafe.Add(a, uint32(g)+12)) = aR
	m.StepsLeft = c - 1
	an = Fn9495(m, h, g, 0)
	a = m.M
	c = m.StepsLeft
	if an != 0 {
		goto m
	}
	if q != 1 {
		n = p
		goto b
	}
	aq = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	if aq != 0 {
		n = p
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(h)+128))
	B = *(*int32)(unsafe.Add(a, uint32(h)+132))
	if B <= 0 {
		s = l
		goto d
	}
	v = B + l
	C = l + 1
	if C < v {
		goto n
	}
	D = C
o:
	ar = *(*int32)(unsafe.Add(a, uint32(h)+88))
	as = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if as != 0 {
		goto p
	}
	E = b + 160
q:
	F = 0
	r = l
r:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	w = int32(*(*uint8)(unsafe.Add(a, uint32(r+E))))
	switch w - 32 {
	case 0, 6:
		x = 1
		goto e
	default:
	}
	G = base.B2i32(w == 34)
	if w == 34 {
		x = G
		goto e
	}
	H = 1
	if (F^H)&H == 0 {
		s = r
		goto d
	}
	x = G
e:
	I = r + 1
	if I < v {
		F = x
		r = I
		goto r
	}
	s = D
d:
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = s - l
	at = *(*int32)(unsafe.Add(a, uint32(h)+128))
	J = s - at
	K = 0
s:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = J
	n = K
b:
	m.G0 = g + 32
	if n == 0 {
		goto f
	}
	au = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	L = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if L < 0 {
		goto t
	}
	y = L >> 5
u:
	if y == 0 {
		goto f
	}
	av = *(*int32)(unsafe.Add(a, uint32(l3)+8))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = av + y
	aw = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	N = int32(*(*int16)(unsafe.Add(a, uint32(l2)+4)))
	if N < 0 {
		goto v
	}
	O = N >> 5
w:
	*(*int32)(unsafe.Add(a, uint32(l3)+12)) = aw + O
f:
	ay = *(*int32)(unsafe.Add(a, uint32(b)+200))
	az = *(*int32)(unsafe.Add(a, uint32(b)+80))
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if aA != 0 {
		goto x
	}
	P = b + 80
y:
	*(*int32)(unsafe.Add(a, uint32(b)+444)) = ay<<1 + P
	Q = 8
	d = b + Q
	i = *(*int32)(unsafe.Add(a, uint32(b)+204))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(Q)
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	t = *(*int32)(unsafe.Add(a, uint32(b+444)))
	if t == 0 {
		goto z
	}
	R = -1
	S = base.B2i32(i == R)
	if S&1|base.B2i32(i < R) == 0 {
		goto A
	}
B:
	aD = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aD)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
g:
	aF = *(*int32)(unsafe.Add(a, uint32(b)+444))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = aF
	aG = *(*int32)(unsafe.Add(a, uint32(d)+8))
	u = int32(*(*int16)(unsafe.Add(a, uint32(d)+4)))
	if u < 0 {
		goto C
	}
	k = u >> 5
D:
	if k != 0 {
		goto E
	}
	Y = u
F:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	if Y&4 == 0 {
		goto a
	}
	aK = *(*int32)(unsafe.Add(a, uint32(d)+16))
	Z = aK - 4
	aL = *(*int32)(unsafe.Add(a, uint32(Z)))
	aa = aL - 1
	*(*int32)(unsafe.Add(a, uint32(Z))) = aa
	if aa != 0 {
		goto a
	}
	aM = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ab = aM - 4
	if ab == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, ab)
	a = m.M
	c = m.StepsLeft
a:
	e = b + 72
	*(*int32)(unsafe.Add(a, uint32(e))) = 25887292
	m.StepsLeft = c - 1
	aN = Fn9506(m, b+424)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+288)) = 25882208
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+344)))
	if aO == 1 {
		goto G
	}
H:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25879664
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+148)))
	if aP == 0 {
		goto h
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+140))
	if ae == 25542640 {
		goto h
	}
	m.StepsLeft = c - 1
	Fn1062(m, ae)
	a = m.M
	c = m.StepsLeft
h:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aQ != 1 {
		goto i
	}
	af = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if af != 25542640 {
		goto I
	}
J:
	ag = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if ag == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, ag)
	a = m.M
	c = m.StepsLeft
i:
	goto k
l:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	n = p
	goto b
m:
	ao = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = ao
	ap = *(*int32)(unsafe.Add(a, uint32(g)+16))
	J = ap
	K = 1
	goto s
n:
	D = v
	goto o
p:
	E = ar
	goto q
t:
	y = au
	goto u
v:
	O = ax
	goto w
x:
	P = az
	goto y
z:
	aB = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aB)
	goto g
c:
	if j <= 1023 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = j
	U = 65512
L:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = t
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = j + 0
	goto g
M:
	if i != -1 {
		j = i
		goto c
	}
	z = 0
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	T = z + 2
	aE = int32(*(*uint16)(unsafe.Add(a, uint32(t+z))))
	if aE != 0 {
		z = T
		goto N
	}
	j = (T - 2) >> 1
	goto c
A:
	if S|1 != 0 {
		goto M
	}
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(t+i<<1))))
	if aC == 0 {
		j = i
		goto c
	}
	goto B
K:
	U = j<<5 | 8
	goto L
C:
	k = aG
	goto D
E:
	aH = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if u&2 != 0 {
		goto O
	}
	V = aH
P:
	W = 0
	if W < k {
		goto Q
	}
	X = W
R:
	m.StepsLeft = c - 1
	aI = Fn8749(m, l2, V, k>>31&k, X)
	a = m.M
	c = m.StepsLeft
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	Y = aJ
	goto F
O:
	V = b + 14
	goto P
Q:
	X = k
	goto R
G:
	ac = *(*int32)(unsafe.Add(a, uint32(e)+336))
	if ac != 25542640 {
		goto S
	}
T:
	ad = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+344)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = ad
	goto H
S:
	m.StepsLeft = c - 1
	Fn1062(m, ac)
	a = m.M
	c = m.StepsLeft
	goto T
I:
	m.StepsLeft = c - 1
	Fn1062(m, af)
	a = m.M
	c = m.StepsLeft
	goto J
}
func Fn10709(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, N, f, O, o, e, P, c, Q, R, x, j, S, T, U, k int32
	var p, V, y, q, z, W, A, X, Y, B, Z, aa, C, r, ab, D int32
	var ac, l, s, t, ad, E, i, F, u, v, ae, af, w, n, G, H int32
	var I, J, ag, d, ah, ai, aj, ak, h int32
	var K, L int64
	g = 0
	N = m.G0
	f = N - 16
	m.G0 = f
	O = *(*int32)(unsafe.Add(a, uint32(l2)))
	if g < O {
		h = g
		goto a
	}
	m.StepsLeft = b - 1
	o = Fn10820(m, l1)
	a = m.M
	b = m.StepsLeft
	if o == 0 {
		goto i
	}
	m.StepsLeft = b - 1
	c = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		goto j
	}
	L = 0
	*(*int64)(unsafe.Add(a, uint32(c)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(c))) = 25857440
	*(*int64)(unsafe.Add(a, uint32(c)+12)) = L
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 4745
	R = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < R {
		goto c
	}
	m.StepsLeft = b - 1
	x = Fn1061(m, 32)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = x
	if x == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 8
	j = g
k:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if j < S {
		goto l
	}
	m.StepsLeft = b - 1
	d = Fn1061(m, 124)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+104)) = 32
	ah = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(ah)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(d))) = 25907680
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = d + 68
	ai = *(*int32)(unsafe.Add(a, uint32(c)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = ai
	h = d
a:
	m.G0 = f + 16
	m.StepsLeft = b
	return h
i:
	m.StepsLeft = b - 1
	e = Fn1061(m, 124)
	a = m.M
	b = m.StepsLeft
	if e == 0 {
		h = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = 32
	P = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25837860
	K = 0
	*(*int64)(unsafe.Add(a, uint32(e)+108)) = K
	*(*int32)(unsafe.Add(a, uint32(e))) = 25907680
	*(*int64)(unsafe.Add(a, uint32(e)+116)) = K
	*(*int32)(unsafe.Add(a, uint32(e)+100)) = e + 68
	h = e
	goto a
j:
	Q = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < Q {
		h = g
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	h = g
	goto a
c:
	aj = *(*int32)(unsafe.Add(a, uint32(c)))
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	m.StepsLeft = b - 1
	m.T0[ak].(func(*base.Module, int32))(m, c)
	a = m.M
	b = m.StepsLeft
	h = g
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto c
l:
	T = *(*int32)(unsafe.Add(a, uint32(o)+12))
	U = *(*int32)(unsafe.Add(a, uint32(T+j<<2)))
	k = *(*int32)(unsafe.Add(a, uint32(U)))
	p = *(*int32)(unsafe.Add(a, uint32(c)+4))
	V = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if V != 0 {
		goto m
	}
	if p <= 0 {
		goto d
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+12))
	C = p
	r = aa
n:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ab = *(*int32)(unsafe.Add(a, uint32(r)))
	if k == ab {
		goto b
	}
	D = C - 1
	if D != 0 {
		C = D
		r = r + 4
		goto n
	}
d:
	ac = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ac <= 0 {
		goto o
	}
b:
	ag = *(*int32)(unsafe.Add(a, uint32(l2)))
	if ag <= 0 {
		j = j + 1
		goto k
	}
	goto c
m:
	if p <= 0 {
		goto d
	}
	y = 0
	q = y
	z = y
p:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = k
	W = *(*int32)(unsafe.Add(a, uint32(c)+12))
	A = *(*int32)(unsafe.Add(a, uint32(W+q)))
	X = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = k
	*(*int32)(unsafe.Add(a, uint32(f))) = A
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = A
	m.StepsLeft = b - 1
	Y = m.T0[X].(func(*base.Module, int32, int32) int32)(m, f+4, f)
	a = m.M
	b = m.StepsLeft
	if Y != 0 {
		goto b
	}
	B = z + 1
	Z = *(*int32)(unsafe.Add(a, uint32(c+4)))
	if B < Z {
		q = q + 4
		z = B
		goto p
	}
	goto d
e:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	goto b
h:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = I
	*(*int32)(unsafe.Add(a, uint32(J+H<<2))) = k
	goto b
f:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = i
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = n
	G = *(*int32)(unsafe.Add(a, uint32(c)+4))
	H = G
	I = G + 1
	J = n
	goto h
o:
	l = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if l <= -2 {
		goto e
	}
	s = l + 1
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if l < t {
		goto q
	}
	if 1073741824 <= t {
		goto e
	}
	E = t << 1
	if s < E {
		goto r
	}
	i = s
s:
	if 536870912 <= uint32(i) {
		goto e
	}
	F = i << 2
	u = 25542640
	v = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if v == u {
		goto t
	}
	if i == 0 {
		goto u
	}
	m.StepsLeft = b - 1
	af = Fn1064(m, v, F)
	a = m.M
	b = m.StepsLeft
	w = af
v:
	if w != 0 {
		n = w
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto b
q:
	ad = *(*int32)(unsafe.Add(a, uint32(c)+12))
	H = l
	I = s
	J = ad
	goto h
r:
	i = E
	goto s
t:
	if i == 0 {
		n = u
		goto f
	}
	m.StepsLeft = b - 1
	ae = Fn1061(m, F)
	a = m.M
	b = m.StepsLeft
	w = ae
	goto v
u:
	m.StepsLeft = b - 1
	Fn1062(m, v)
	a = m.M
	b = m.StepsLeft
	n = u
	goto f
}
func Fn10724(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 float64, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, Y, c, Z, aa, ab, ac, j, q, d, f, g, ad, r, s, ae int32
	var t, af, ag, ah, ai, u, aj, v, ak, w, al, x, y, am, an, ao int32
	var z, ap, A, aq, B, C, e, D, E, ar, F, G, k, l, n, as int32
	var H, at, I, au, J, av, aw, K, ax, L, ay, N, o, O, az, h int32
	var P, i, Q, R, aA, S, aB, T, aC, U, aD, V, aE, W, X int32
	_ = ai
	p = 0
	Y = m.G0
	c = Y - 80
	m.G0 = c
	Z = *(*int32)(unsafe.Add(a, uint32(l6)))
	if p < Z {
		goto a
	}
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+4)))
	if uint32(aa) < 32 {
		goto a
	}
	m.StepsLeft = b - 1
	ab = Fn10702(m, l0, l1, l6)
	a = m.M
	b = m.StepsLeft
	if l3 <= 0 {
		goto a
	}
	ac = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < ac {
		goto a
	}
	j = l2
	q = l3
	d = l5
	f = p
j:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = *(*int32)(unsafe.Add(a, uint32(j)))
	ad = base.B2i32(base.I32_popcnt(g) != 1)
	if base.I32_popcnt(g) != 1 {
		goto h
	}
	r = base.I32_ctz(g)
	if 6 < uint32(r) {
		goto h
	}
	s = 2
	ae = *(*int32)(unsafe.Add(a, uint32(r<<(uint(s)%32))+uint32(_consts[85])))
	t = *(*int32)(unsafe.Add(a, uint32(ab+ae<<(uint(s)%32))))
	if t != 0 {
		G = f
		k = t
		goto k
	}
h:
	if f == 0 {
		goto l
	}
	e = f
m:
	if ad|base.B2i32(e == 25907828) != 0 {
		i = e
		goto b
	}
	D = base.I32_ctz(g)
	if 6 < uint32(D) {
		i = e
		goto b
	}
	E = 2
	ar = *(*int32)(unsafe.Add(a, uint32(D<<(uint(E)%32))+uint32(_consts[85])))
	F = *(*int32)(unsafe.Add(a, uint32(e+ar<<(uint(E)%32))))
	if F == 0 {
		i = e
		goto b
	}
	G = e
	k = F
k:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = k
	l = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if l&16 == 0 {
		goto n
	}
i:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = k
	W = G
o:
	X = q - 1
	if X != 0 {
		j = j + 4
		q = X
		d = d - -64
		f = W
		goto j
	}
a:
	m.G0 = c + 80
	m.StepsLeft = b
	return
b:
	Q = 4
	R = d + Q
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if aA&Q == 0 {
		goto c
	}
	S = d + 16
	aB = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aB - 4
	aC = *(*int32)(unsafe.Add(a, uint32(T)))
	U = aC - 1
	*(*int32)(unsafe.Add(a, uint32(T))) = U
	if U != 0 {
		goto c
	}
	aD = *(*int32)(unsafe.Add(a, uint32(S)))
	V = aD - 4
	if V == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, V)
	a = m.M
	b = m.StepsLeft
c:
	aE = 1
	*(*uint16)(unsafe.Add(a, uint32(R))) = uint16(aE)
	*(*int64)(unsafe.Add(a, uint32(d+12))) = 0
	W = i
	goto o
l:
	af = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+20)) = uint16(af)
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	ag = *(*int32)(unsafe.Add(a, uint32(l0)))
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+28))
	m.StepsLeft = b - 1
	ai = m.T0[ah].(func(*base.Module, int32, int32, float64, int32) int32)(m, l0, l1, l4, c+16)
	a = m.M
	b = m.StepsLeft
	u = int32(*(*uint16)(unsafe.Add(a, uint32(c)+20)))
	if uint32(u) <= 31 {
		goto p
	}
	m.StepsLeft = b - 1
	y = Fn10703(m, l0, c+16, l6)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	am = *(*int32)(unsafe.Add(a, uint32(l6)))
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+20)))
	if an&4 == 0 {
		goto d
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+32))
	z = ao - 4
	ap = *(*int32)(unsafe.Add(a, uint32(z)))
	A = ap - 1
	*(*int32)(unsafe.Add(a, uint32(z))) = A
	if A != 0 {
		goto d
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+32))
	B = aq - 4
	if B == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, B)
	a = m.M
	b = m.StepsLeft
d:
	if 0 < am {
		goto a
	}
	if y != 0 {
		goto q
	}
	C = 25907828
r:
	e = C
	goto m
p:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 25837860
	if u&4 == 0 {
		goto e
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+32))
	v = aj - 4
	ak = *(*int32)(unsafe.Add(a, uint32(v)))
	w = ak - 1
	*(*int32)(unsafe.Add(a, uint32(v))) = w
	if w != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+32))
	x = al - 4
	if x == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, x)
	a = m.M
	b = m.StepsLeft
e:
	i = 25907828
	goto b
q:
	C = y
	goto r
n:
	n = *(*int32)(unsafe.Add(a, uint32(c+12)))
	if n == 0 {
		goto s
	}
	if l&4 == 0 {
		goto f
	}
	aw = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = aw - 4
	ax = *(*int32)(unsafe.Add(a, uint32(K)))
	L = ax - 1
	*(*int32)(unsafe.Add(a, uint32(K))) = L
	if L != 0 {
		goto f
	}
	ay = *(*int32)(unsafe.Add(a, uint32(d)+16))
	N = ay - 4
	if N == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, N)
	a = m.M
	b = m.StepsLeft
f:
	o = 0
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = o + 2
	az = int32(*(*uint16)(unsafe.Add(a, uint32(n+o))))
	if az != 0 {
		o = O
		goto t
	}
	h = (O - 2) >> 1
	if h <= 1023 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = h
	P = 65512
v:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = n
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(P)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = h + 1
	goto i
s:
	if l&4 == 0 {
		goto g
	}
	as = *(*int32)(unsafe.Add(a, uint32(d)+16))
	H = as - 4
	at = *(*int32)(unsafe.Add(a, uint32(H)))
	I = at - 1
	*(*int32)(unsafe.Add(a, uint32(H))) = I
	if I != 0 {
		goto g
	}
	au = *(*int32)(unsafe.Add(a, uint32(d)+16))
	J = au - 4
	if J == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, J)
	a = m.M
	b = m.StepsLeft
g:
	av = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(av)
	goto i
u:
	P = h<<5 | 8
	goto v
}
func Fn10740(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var l, D, d, E, F, G, H, s, h, i, t, u, f, v, n, I int32
	var J, j, K, o, L, N, g, e, w, p, x, O, y, P, Q, z int32
	var R, S, T, q, r, k, U, b, A, V, B, W, X, Y, Z, C int32
	var aa int32
	l = 0
	D = m.G0
	d = D - 32
	m.G0 = d
	E = *(*int32)(unsafe.Add(a, uint32(l2)))
	F = *(*int32)(unsafe.Add(a, uint32(E)+44))
	m.StepsLeft = c - 1
	m.T0[F].(func(*base.Module, int32, int32, int32))(m, d+4, l2, l4)
	a = m.M
	c = m.StepsLeft
	G = *(*int32)(unsafe.Add(a, uint32(l4)))
	if l < G {
	} else {
		H = *(*int32)(unsafe.Add(a, uint32(d)+20))
		if H <= 0 {
		} else {
			s = l0 + 4
			h = 0
			i = l
			t = l
			for {
				c--
				if c < 0 {
					c = base.StepsOut(m, c)
				}
				u = *(*int32)(unsafe.Add(a, uint32(d)+4))
				if u != 0 {
					f = *(*int32)(unsafe.Add(a, uint32(l2)+4))
					v = *(*int32)(unsafe.Add(a, uint32(f)+20))
					n = int32(*(*uint16)(unsafe.Add(a, uint32(h+u))))
					if n < v {
						I = *(*int32)(unsafe.Add(a, uint32(f)+4))
						g = f
						e = I + n
					} else {
						J = *(*int32)(unsafe.Add(a, uint32(f)+12))
						g = f
						e = J + n - v
					}
				} else {
					j = *(*int32)(unsafe.Add(a, uint32(l2)+4))
					K = *(*int32)(unsafe.Add(a, uint32(d)+8))
					o = *(*int32)(unsafe.Add(a, uint32(K+i)))
					if 0 <= o {
						L = *(*int32)(unsafe.Add(a, uint32(j)+4))
						g = j
						e = L + o
					} else {
						N = *(*int32)(unsafe.Add(a, uint32(j)+12))
						g = j
						e = N + o&2147483647
					}
				}
				w = *(*int32)(unsafe.Add(a, uint32(d)+12))
				if w != 0 {
					p = int32(*(*uint16)(unsafe.Add(a, uint32(h+w))))
					x = *(*int32)(unsafe.Add(a, uint32(g)+32))
					if x <= p {
						O = *(*int32)(unsafe.Add(a, uint32(g)+28))
						y = O + (p - x)
					} else {
						y = p
					}
					z = y | 1610612736
				} else {
					P = *(*int32)(unsafe.Add(a, uint32(d)+16))
					Q = *(*int32)(unsafe.Add(a, uint32(P+i)))
					z = Q
				}
				*(*int32)(unsafe.Add(a, uint32(l2)+12)) = z
				R = *(*int32)(unsafe.Add(a, uint32(l2)))
				S = *(*int32)(unsafe.Add(a, uint32(R)+48))
				m.StepsLeft = c - 1
				T = m.T0[S].(func(*base.Module, int32) int32)(m, l2)
				a = m.M
				c = m.StepsLeft
				q = -1
				r = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
				if r == 0 {
					b = q
				} else {
					k = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
					if k == 0 {
						b = q
					} else {
						U = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
						if U != 0 {
							b = q
						} else {
							switch r - 108 {
							case 0:
								switch k - 100 {
								case 0:
									b = 3
								default:
									b = -1
								case 3:
									b = 1
								case 15:
									b = 2
								}
							default:
								b = 0 - (base.B2i32(r != 101) | base.B2i32(k != 99))
							case 7:
								switch k - 100 {
								case 0:
									b = 6
								default:
									b = -1
								case 3:
									b = 4
								case 15:
									b = 5
								}
							}
						}
					}
				}
				if T != 0 {
					if b == -1 {
					} else {
						A = s + b<<2
						V = *(*int32)(unsafe.Add(a, uint32(A)))
						if V != 0 {
						} else {
							*(*int32)(unsafe.Add(a, uint32(A))) = 25908490
						}
					}
				} else {
					if b == -1 {
					} else {
						B = s + b<<2
						W = *(*int32)(unsafe.Add(a, uint32(B)))
						if W != 0 {
						} else {
							X = *(*int32)(unsafe.Add(a, uint32(l2)))
							Y = *(*int32)(unsafe.Add(a, uint32(X)+16))
							m.StepsLeft = c - 1
							Z = m.T0[Y].(func(*base.Module, int32, int32, int32) int32)(m, l2, d+28, l4)
							a = m.M
							c = m.StepsLeft
							*(*int32)(unsafe.Add(a, uint32(B))) = Z
						}
					}
				}
				C = t + 1
				aa = *(*int32)(unsafe.Add(a, uint32(d)+20))
				if C < aa {
					h = h + 2
					i = i + 4
					t = C
					continue
				}
				break
				break
			}
		}
	}
	m.G0 = d + 32
	m.StepsLeft = c
	return
}
func Fn10778(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var E, ao, f, ap, aq, F, G, ar, v, w, as, at, au, x, H, av int32
	var j, aw, d, y, q, r, ax, I, ay, J, az, K, aA, L, N, O int32
	var aB, aC, P, aD, Q, aE, R, aF, aG, S, aH, T, aI, U, z, V int32
	var aJ, l, W, X, aK, e, aL, aM, Y, Z, aa, ab, s, c, aN, n int32
	var aO, ac, aP, aQ, ad, aR, ae, aS, af, k, aT, aU, aV, aW, ag, i int32
	var aX, aY, ah, aZ, ai, a0, aj, g, ak, al, A, a1, a2, B, t, u int32
	var a3, o, C, am, D, an, h int32
	var p int64
	_, _ = aO, aT
	E = 0
	ao = m.G0
	f = ao - 160
	m.G0 = f
	ap = *(*int32)(unsafe.Add(a, uint32(l3)))
	if E < ap {
		h = E
		goto a
	}
	if l0 == 0 {
		goto l
	}
	if l1 < 0 {
		goto m
	}
	j = l1
n:
	aw = 2
	*(*uint16)(unsafe.Add(a, uint32(f)+76)) = uint16(aw)
	*(*int32)(unsafe.Add(a, uint32(f)+72)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(f)+152)) = l0
	d = f + 72
	y = int32(uint32(l1) >> 31)
	q = int32(*(*uint16)(unsafe.Add(a, uint32(d)+4)))
	if q&16 == 0 {
		goto o
	}
d:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = l0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = 0
	m.StepsLeft = b - 1
	X = Fn10583(m, d, f+36)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		i = X
		goto e
	}
	aK = m.G0
	e = aK - 80
	m.G0 = e
	m.StepsLeft = b - 1
	aL = Fn10585(m, d, e+76, e+72, e+68, e - -64)
	a = m.M
	b = m.StepsLeft
	if aL == 0 {
		goto p
	}
	aM = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(aM)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	Y = *(*int32)(unsafe.Add(a, uint32(e)+72))
	Z = *(*int32)(unsafe.Add(a, uint32(e)+68))
	aa = *(*int32)(unsafe.Add(a, uint32(e)+64))
	ab = *(*int32)(unsafe.Add(a, uint32(e)+76))
	m.StepsLeft = b - 1
	s = Fn10586(m, Y, Z, aa, int32(uint32(ab)>>31), e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	c = Fn1061(m, 136)
	a = m.M
	b = m.StepsLeft
	if c != 0 {
		goto q
	}
r:
	*(*int32)(unsafe.Add(a, uint32(s))) = 25837860
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if aP&4 == 0 {
		k = c
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s)+16))
	ad = aQ - 4
	aR = *(*int32)(unsafe.Add(a, uint32(ad)))
	ae = aR - 1
	*(*int32)(unsafe.Add(a, uint32(ad))) = ae
	if ae != 0 {
		k = c
		goto c
	}
	aS = *(*int32)(unsafe.Add(a, uint32(s)+16))
	af = aS - 4
	if af == 25542640 {
		k = c
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, af)
	a = m.M
	b = m.StepsLeft
	k = c
c:
	m.G0 = e + 80
	if k != 0 {
		i = k
		goto e
	}
	m.StepsLeft = b - 1
	aT = Fn10578(m)
	a = m.M
	b = m.StepsLeft
	aU = 25957880
	aV = *(*int32)(unsafe.Add(a, _consts[90]))
	aW = *(*int32)(unsafe.Add(a, uint32(aV)+48))
	m.StepsLeft = b - 1
	ag = m.T0[aW].(func(*base.Module, int32) int32)(m, aU)
	a = m.M
	b = m.StepsLeft
	if ag != 0 {
		i = ag
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	i = 0
e:
	*(*int32)(unsafe.Add(a, uint32(d))) = 25837860
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(f)+76)))
	if aX&4 == 0 {
		g = i
		goto b
	}
	aY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ah = aY - 4
	aZ = *(*int32)(unsafe.Add(a, uint32(ah)))
	ai = aZ - 1
	*(*int32)(unsafe.Add(a, uint32(ah))) = ai
	if ai != 0 {
		g = i
		goto b
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	aj = a0 - 4
	if aj == 25542640 {
		g = i
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	g = i
b:
	ak = *(*int32)(unsafe.Add(a, uint32(l3)))
	if g != 0 {
		goto i
	}
	al = 0
	if al < ak {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 7
	h = al
a:
	m.G0 = f + 160
	m.StepsLeft = b
	return h
l:
	aq = *(*int32)(unsafe.Add(a, _consts[86]))
	if aq == 0 {
		goto s
	}
	ar = *(*int32)(unsafe.Add(a, _consts[89]))
	v = ar
t:
	if v != 0 {
		w = v
		goto j
	}
	g = 0
	goto b
j:
	as = *(*int32)(unsafe.Add(a, uint32(w)))
	at = *(*int32)(unsafe.Add(a, uint32(as)+48))
	m.StepsLeft = b - 1
	au = m.T0[at].(func(*base.Module, int32) int32)(m, w)
	a = m.M
	b = m.StepsLeft
	g = au
	goto b
s:
	*(*int32)(unsafe.Add(a, _consts[87])) = 1363
	*(*int32)(unsafe.Add(a, _consts[86])) = 1
	*(*int32)(unsafe.Add(a, _consts[88])) = 1364
	F = *(*int32)(unsafe.Add(a, _consts[89]))
	if F != 0 {
		w = F
		goto j
	}
	m.StepsLeft = b - 1
	G = Fn10587(m)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[89])) = G
	v = G
	goto t
m:
	x = 0
u:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = x + 2
	av = int32(*(*uint16)(unsafe.Add(a, uint32(l0+x))))
	if av != 0 {
		x = H
		goto u
	}
	j = (H - 2) >> 1
	goto n
o:
	r = *(*int32)(unsafe.Add(a, uint32(f+152)))
	if r == 0 {
		goto v
	}
	L = -1
	N = base.B2i32(j == L)
	O = 0
	if N&base.B2i32(y == O)|base.B2i32(j < L) == O {
		goto w
	}
x:
	if q&4 == 0 {
		goto f
	}
	aC = *(*int32)(unsafe.Add(a, uint32(d)+16))
	P = aC - 4
	aD = *(*int32)(unsafe.Add(a, uint32(P)))
	Q = aD - 1
	*(*int32)(unsafe.Add(a, uint32(P))) = Q
	if Q != 0 {
		goto f
	}
	aE = *(*int32)(unsafe.Add(a, uint32(d)+16))
	R = aE - 4
	if R == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, R)
	a = m.M
	b = m.StepsLeft
f:
	aF = 1
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aF)
	*(*int64)(unsafe.Add(a, uint32(d)+12)) = 0
	goto d
v:
	if q&4 == 0 {
		goto g
	}
	ax = *(*int32)(unsafe.Add(a, uint32(d)+16))
	I = ax - 4
	ay = *(*int32)(unsafe.Add(a, uint32(I)))
	J = ay - 1
	*(*int32)(unsafe.Add(a, uint32(I))) = J
	if J != 0 {
		goto g
	}
	az = *(*int32)(unsafe.Add(a, uint32(d)+16))
	K = az - 4
	if K == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
g:
	aA = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(aA)
	goto d
k:
	if q&4 == 0 {
		goto h
	}
	aG = *(*int32)(unsafe.Add(a, uint32(d)+16))
	S = aG - 4
	aH = *(*int32)(unsafe.Add(a, uint32(S)))
	T = aH - 1
	*(*int32)(unsafe.Add(a, uint32(S))) = T
	if T != 0 {
		goto h
	}
	aI = *(*int32)(unsafe.Add(a, uint32(d)+16))
	U = aI - 4
	if U == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
h:
	if j == -1 {
		goto y
	}
	l = j
z:
	if l <= 1023 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = l
	W = 65512
B:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = r
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l + base.B2i32(y != 0)
	goto d
w:
	if N|base.B2i32(y == 0) != 0 {
		goto k
	}
	aB = int32(*(*uint16)(unsafe.Add(a, uint32(r+j<<1))))
	if aB == 0 {
		goto k
	}
	goto x
y:
	z = 0
C:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = z + 2
	aJ = int32(*(*uint16)(unsafe.Add(a, uint32(r+z))))
	if aJ != 0 {
		z = V
		goto C
	}
	l = (V - 2) >> 1
	goto z
A:
	W = l<<5 | 8
	goto B
p:
	k = 0
	goto c
q:
	aN = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+8)) = uint16(aN)
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c))) = 25906288
	n = 0
	m.StepsLeft = b - 1
	aO = Fn8750(m, c+4, s, n)
	a = m.M
	b = m.StepsLeft
	p = 0
	*(*int64)(unsafe.Add(a, uint32(c)+88)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+70)) = uint8(n)
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25903012
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+79)) = p
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = p
	*(*uint8)(unsafe.Add(a, uint32(c)+116)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 3600000
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 4294967297
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = p
	ac = 60
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ab * ((Y*ac+Z)*ac + aa) * 1000
	goto r
i:
	A = 0
	if A < ak {
		goto D
	}
	B = 0
	m.StepsLeft = b - 1
	t = Fn8485(m, f+72, l2, B, B, B)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	u = Fn8961(m, g, t, l3)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(t))) = 25543456
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+4)))
	if a3 != 2 {
		h = u
		goto a
	}
	o = *(*int32)(unsafe.Add(a, uint32(t)+28))
	if o == 0 {
		h = u
		goto a
	}
	C = *(*int32)(unsafe.Add(a, uint32(o)+8))
	am = 0
	if base.B2i32(C == am)|base.B2i32(C == 25542640) == am {
		goto E
	}
F:
	D = *(*int32)(unsafe.Add(a, uint32(o)+4))
	an = 0
	if base.B2i32(D == an)|base.B2i32(D == 25542640) == an {
		goto G
	}
H:
	if o == 25542640 {
		h = u
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
	h = u
	goto a
D:
	if g == 0 {
		h = A
		goto a
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(g)))
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	m.StepsLeft = b - 1
	m.T0[a2].(func(*base.Module, int32))(m, g)
	a = m.M
	b = m.StepsLeft
	h = A
	goto a
E:
	m.StepsLeft = b - 1
	Fn1062(m, C)
	a = m.M
	b = m.StepsLeft
	goto F
G:
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
	goto H
}
func Fn10787(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, E, b, F, o, G, i, p, H, f, q, I, J, g, d, j int32
	var r, s, t, K, k, u, L, l, v, w, N, x, n, O, P, y int32
	var Q, z, R, A, S, T, B, U, C, V, D, e int32
	h = 0
	E = m.G0
	b = E - 144
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l6)))
	if h < F {
		e = h
		goto a
	}
	o = 0
	if l1|base.B2i32(l2 == o) == o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	if l1 == 0 {
		goto h
	}
	if -1 <= l2 {
		goto i
	}
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(I)
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l1
	m.StepsLeft = c - 1
	Fn9290(m, b+16, l0, b+80, l3, l6)
	a = m.M
	c = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if g < 0 {
		goto j
	}
	d = g >> 5
k:
	j = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < j {
		goto b
	}
	r = 1
	if l5 != 0 {
		goto l
	}
	s = r
m:
	t = 0
	if base.B2i32(s == t)|(g&1|base.B2i32(l5 < t)) != 0 {
		n = r
		goto e
	}
	if base.B2i32(l5 < d)|base.B2i32(d <= 0) != 0 {
		l = j
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g&2 != 0 {
		goto n
	}
	k = K
o:
	if k == l4 {
		l = j
		goto f
	}
	u = d << 1
	if u != 0 {
		goto p
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(l6)))
	l = L
f:
	v = 0
	if base.B2i32(d < v)|base.B2i32(v < l) != 0 {
		goto b
	}
	if uint32(d) < uint32(l5) {
		goto r
	}
	if l5 == d {
		goto s
	}
	x = 15
t:
	n = x
e:
	*(*int32)(unsafe.Add(a, uint32(l6))) = n
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l4
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if O&4 == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = P - 4
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	z = Q - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = R - 4
	if A == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, A)
	a = m.M
	c = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if S&4 == 0 {
		e = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	B = T - 4
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	C = U - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		e = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	D = V - 4
	if D == 25542640 {
		e = d
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, D)
	a = m.M
	c = m.StepsLeft
	e = d
a:
	m.G0 = b + 144
	m.StepsLeft = c
	return e
g:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	e = h
	goto a
h:
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(G)
	goto d
i:
	if l2 == -1 {
		goto u
	}
	f = l2
v:
	if f <= 1023 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	q = 65512
x:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l1
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = base.B2i32(l2 == -1) + f
	goto d
u:
	i = 0
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = i + 2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l1+i))))
	if H != 0 {
		i = p
		goto y
	}
	f = (p - 2) >> 1
	goto v
w:
	q = f<<5 | 8
	goto x
j:
	d = J
	goto k
l:
	s = l4
	goto m
n:
	k = b + 22
	goto o
p:
	base.MemoryCopy(m, l4, k, u)
	goto q
r:
	w = 0
	*(*uint16)(unsafe.Add(a, uint32(l4+d<<1))) = uint16(w)
	N = *(*int32)(unsafe.Add(a, uint32(l6)))
	if N == -124 {
		n = w
		goto e
	}
	goto b
s:
	x = -124
	goto t
}
func Fn10788(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var h, E, b, F, o, G, i, p, H, f, q, I, J, g, d, j int32
	var r, s, t, K, k, u, L, l, v, w, N, x, n, O, P, y int32
	var Q, z, R, A, S, T, B, U, C, V, D, e int32
	h = 0
	E = m.G0
	b = E - 144
	m.G0 = b
	F = *(*int32)(unsafe.Add(a, uint32(l4)))
	if h < F {
		e = h
		goto a
	}
	o = 0
	if l0|base.B2i32(l1 == o) == o {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	if l0 == 0 {
		goto h
	}
	if -1 <= l1 {
		goto i
	}
	I = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(I)
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 0
d:
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = l0
	m.StepsLeft = c - 1
	Fn9284(m, b+16, b+80)
	a = m.M
	c = m.StepsLeft
	J = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g = int32(*(*int16)(unsafe.Add(a, uint32(b)+20)))
	if g < 0 {
		goto j
	}
	d = g >> 5
k:
	j = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < j {
		goto b
	}
	r = 1
	if l3 != 0 {
		goto l
	}
	s = r
m:
	t = 0
	if base.B2i32(s == t)|(g&1|base.B2i32(l3 < t)) != 0 {
		n = r
		goto e
	}
	if base.B2i32(l3 < d)|base.B2i32(d <= 0) != 0 {
		l = j
		goto f
	}
	K = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if g&2 != 0 {
		goto n
	}
	k = K
o:
	if k == l2 {
		l = j
		goto f
	}
	u = d << 1
	if u != 0 {
		goto p
	}
q:
	L = *(*int32)(unsafe.Add(a, uint32(l4)))
	l = L
f:
	v = 0
	if base.B2i32(d < v)|base.B2i32(v < l) != 0 {
		goto b
	}
	if uint32(d) < uint32(l3) {
		goto r
	}
	if l3 == d {
		goto s
	}
	x = 15
t:
	n = x
e:
	*(*int32)(unsafe.Add(a, uint32(l4))) = n
b:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	O = int32(*(*uint8)(unsafe.Add(a, uint32(b)+20)))
	if O&4 == 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(b)+32))
	y = P - 4
	Q = *(*int32)(unsafe.Add(a, uint32(y)))
	z = Q - 1
	*(*int32)(unsafe.Add(a, uint32(y))) = z
	if z != 0 {
		goto c
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+32))
	A = R - 4
	if A == 25542640 {
		goto c
	}
	m.StepsLeft = c - 1
	Fn1062(m, A)
	a = m.M
	c = m.StepsLeft
c:
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = 25837860
	S = int32(*(*uint8)(unsafe.Add(a, uint32(b)+84)))
	if S&4 == 0 {
		e = d
		goto a
	}
	T = *(*int32)(unsafe.Add(a, uint32(b)+96))
	B = T - 4
	U = *(*int32)(unsafe.Add(a, uint32(B)))
	C = U - 1
	*(*int32)(unsafe.Add(a, uint32(B))) = C
	if C != 0 {
		e = d
		goto a
	}
	V = *(*int32)(unsafe.Add(a, uint32(b)+96))
	D = V - 4
	if D == 25542640 {
		e = d
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, D)
	a = m.M
	c = m.StepsLeft
	e = d
a:
	m.G0 = b + 144
	m.StepsLeft = c
	return e
g:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 1
	e = h
	goto a
h:
	G = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(G)
	goto d
i:
	if l1 == -1 {
		goto u
	}
	f = l1
v:
	if f <= 1023 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(b)+88)) = f
	q = 65512
x:
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = l0
	*(*uint16)(unsafe.Add(a, uint32(b)+84)) = uint16(q)
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = base.B2i32(l1 == -1) + f
	goto d
u:
	i = 0
y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	p = i + 2
	H = int32(*(*uint16)(unsafe.Add(a, uint32(l0+i))))
	if H != 0 {
		i = p
		goto y
	}
	f = (p - 2) >> 1
	goto v
w:
	q = f<<5 | 8
	goto x
j:
	d = J
	goto k
l:
	s = l2
	goto m
n:
	k = b + 22
	goto o
p:
	base.MemoryCopy(m, l2, k, u)
	goto q
r:
	w = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+d<<1))) = uint16(w)
	N = *(*int32)(unsafe.Add(a, uint32(l4)))
	if N == -124 {
		n = w
		goto e
	}
	goto b
s:
	x = -124
	goto t
}
func Fn10814(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var f, I, b, J, K, q, r, s, g, L, N, O, P, Q, R, h int32
	var S, T, t, u, v, i, U, w, x, V, W, j, y, k, d, z int32
	var l, A, X, n, B, Y, o, C, D, Z, E, p, aa, ab, F, ac int32
	var G, ad, H, e int32
	f = 0
	I = m.G0
	b = I - 80
	m.G0 = b
	J = *(*int32)(unsafe.Add(a, uint32(l3)))
	if f < J {
		e = f
		goto a
	}
	if l2 == 0 {
		goto f
	}
	if l1 == 0 {
		goto g
	}
	K = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if K != 1178881536 {
		goto h
	}
	q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if q == 0 {
		goto i
	}
	g = l1 + 312
	L = *(*int32)(unsafe.Add(a, uint32(g)))
	N = *(*int32)(unsafe.Add(a, uint32(L)+12))
	m.StepsLeft = c - 1
	O = m.T0[N].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	c = m.StepsLeft
	if O != 0 {
		goto c
	}
	P = *(*int32)(unsafe.Add(a, uint32(g)))
	Q = *(*int32)(unsafe.Add(a, uint32(P)+16))
	m.StepsLeft = c - 1
	R = m.T0[Q].(func(*base.Module, int32) int32)(m, g)
	a = m.M
	c = m.StepsLeft
	if R != 0 {
		goto c
	}
	h = q
j:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)+72))
	m.StepsLeft = c - 1
	T = Fn9976(m, S, g)
	a = m.M
	c = m.StepsLeft
	if T != 0 {
		goto k
	}
	t = *(*int32)(unsafe.Add(a, uint32(h)+68))
	if t != 0 {
		h = t
		goto j
	}
c:
	u = 25893106
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = u
	v = 168
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(v)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 6
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = u
	i = v
l:
	k = i
	d = int32(uint32(i) >> 5)
	z = b + 20
m:
	l = *(*int32)(unsafe.Add(a, uint32(l3)))
	if 0 < l {
		goto b
	}
	A = 1
	if base.B2i32(l2 == 0)|k&A != 0 {
		p = A
		goto d
	}
	if base.B2i32(d <= 0)|base.B2i32(5 < d) != 0 {
		o = l
		goto e
	}
	X = *(*int32)(unsafe.Add(a, uint32(b)+32))
	if k&2 != 0 {
		goto n
	}
	n = X
o:
	if n == l2 {
		o = l
		goto e
	}
	B = d << 1
	if B != 0 {
		goto p
	}
q:
	Y = *(*int32)(unsafe.Add(a, uint32(l3)))
	o = Y
e:
	C = 0
	if base.B2i32(d < C)|base.B2i32(C < o) != 0 {
		goto b
	}
	if uint32(d) < 5 {
		goto r
	}
	if d == 5 {
		goto s
	}
	E = 15
t:
	p = E
d:
	*(*int32)(unsafe.Add(a, uint32(l3))) = p
b:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = l2
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	if aa&4 == 0 {
		e = d
		goto a
	}
	ab = *(*int32)(unsafe.Add(a, uint32(b)+32))
	F = ab - 4
	ac = *(*int32)(unsafe.Add(a, uint32(F)))
	G = ac - 1
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	if G != 0 {
		e = d
		goto a
	}
	ad = *(*int32)(unsafe.Add(a, uint32(b)+32))
	H = ad - 4
	if H == 25542640 {
		e = d
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, H)
	a = m.M
	c = m.StepsLeft
	e = d
a:
	m.G0 = b + 80
	m.StepsLeft = c
	return e
f:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	e = f
	goto a
g:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 1
	e = f
	goto a
h:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 3
	e = f
	goto a
k:
	U = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(U)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	w = 0
	m.StepsLeft = c - 1
	x = Fn8750(m, b+16, h+4, w)
	a = m.M
	c = m.StepsLeft
	V = *(*int32)(unsafe.Add(a, uint32(x)+8))
	W = int32(*(*uint16)(unsafe.Add(a, uint32(b)+20)))
	j = base.I32_extend16_s(W)
	if j < w {
		goto u
	}
	y = j >> 5
v:
	k = j
	d = y
	z = x + 4
	goto m
i:
	r = 25893088
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = r
	s = 264
	*(*uint16)(unsafe.Add(a, uint32(b)+20)) = uint16(s)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = 9
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = r
	i = s
	goto l
u:
	y = V
	goto v
n:
	n = b + 22
	goto o
p:
	base.MemoryCopy(m, l2, n, B)
	goto q
r:
	D = 0
	*(*uint16)(unsafe.Add(a, uint32(l2+d<<1))) = uint16(D)
	Z = *(*int32)(unsafe.Add(a, uint32(l3)))
	if Z == -124 {
		p = D
		goto d
	}
	goto b
s:
	E = -124
	goto t
}
func Fn10882(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	a := m.M
	var e, f, g, c, o, t, h, u, S, v, p, q, d, w, i, x int32
	var T, y, U, j, V, W, z, X, Y, A, B, C, D, Z, aa, E int32
	var F, ab, G, H, I, k, J, K, L, ac, ad, r, N, O, ae, l int32
	var af, P, s, n, ag, Q, R, ah int32
	e = int32(*(*int16)(unsafe.Add(a, uint32(l0)+2)))
	f = int32(*(*int16)(unsafe.Add(a, uint32(l1)+2)))
	if f < e {
		goto d
	}
	E = e
	F = f
e:
	ab = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if ab <= 0 {
		goto a
	}
	G = 2
	H = l0 + (base.I32_extend16_s(F)<<(uint(G)%32) - base.I32_extend16_s(E)<<(uint(G)%32))
	I = 0
	k = 4
	J = I
	K = I
f:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	L = k + H
	ac = *(*int32)(unsafe.Add(a, uint32(L)))
	ad = *(*int32)(unsafe.Add(a, uint32(l1+k)))
	r = ac - (K + ad)
	*(*int32)(unsafe.Add(a, uint32(L))) = r & 268435455
	N = k + 4
	O = J + 1
	ae = int32(*(*int16)(unsafe.Add(a, uint32(l1))))
	if O < ae {
		k = N
		J = O
		K = int32(uint32(r) >> 31)
		goto f
	}
	if 0 <= r {
		goto a
	}
	l = N + H
g:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = *(*int32)(unsafe.Add(a, uint32(l)))
	P = af - 1
	*(*int32)(unsafe.Add(a, uint32(l))) = P & 268435455
	if P < 0 {
		l = l + 4
		goto g
	}
a:
	s = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if 0 < s {
		goto h
	}
	if s != 0 {
		goto b
	}
c:
	ah = 0
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(ah)
b:
	m.StepsLeft = b
	return
i:
	*(*int32)(unsafe.Add(a, _consts[7])) = 8608094
	base.Wasm_trap_unreachable()
	for {
	}
d:
	g = e - f
	c = int32(*(*int16)(unsafe.Add(a, uint32(l0))))
	if 128 < g+c {
		goto i
	}
	if 0 < c {
		goto j
	}
	A = c
	B = e
k:
	C = g << 2
	if C != 0 {
		goto l
	}
m:
	D = B - g
	*(*uint16)(unsafe.Add(a, uint32(l0)+2)) = uint16(D)
	Z = A + g
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(Z)
	aa = int32(*(*uint16)(unsafe.Add(a, uint32(l1)+2)))
	E = D
	F = aa
	goto e
j:
	if c&3 == 0 {
		goto n
	}
	o = 2
	t = c & 3
	h = l0 + c<<(uint(o)%32)
	u = t
o:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*int32)(unsafe.Add(a, uint32(h+(e<<(uint(o)%32)-f<<(uint(o)%32))))) = S
	v = u - 1
	if v != 0 {
		h = h - 4
		u = v
		goto o
	}
	p = c - t
p:
	if 4 <= uint32(c) {
		goto q
	}
r:
	X = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+2)))
	Y = int32(*(*uint16)(unsafe.Add(a, uint32(l0))))
	A = Y
	B = X
	goto k
n:
	p = c
	goto p
q:
	q = 2
	d = p<<(uint(q)%32) + l0 - 12
	w = p + 4
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i = d + (e<<(uint(q)%32) - f<<(uint(q)%32))
	x = 12
	T = *(*int32)(unsafe.Add(a, uint32(d+x)))
	*(*int32)(unsafe.Add(a, uint32(i+x))) = T
	y = 8
	U = *(*int32)(unsafe.Add(a, uint32(d+y)))
	*(*int32)(unsafe.Add(a, uint32(i+y))) = U
	j = 4
	V = *(*int32)(unsafe.Add(a, uint32(d+j)))
	*(*int32)(unsafe.Add(a, uint32(i+j))) = V
	W = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(i))) = W
	z = w - j
	if j < z {
		d = d - 16
		w = z
		goto s
	}
	goto r
l:
	base.MemoryFill(m, l0+4, int32(0), C)
	goto m
h:
	n = s
t:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ag = *(*int32)(unsafe.Add(a, uint32(l0+n&65535<<2)))
	if ag != 0 {
		goto b
	}
	Q = 1
	R = n - Q
	*(*uint16)(unsafe.Add(a, uint32(l0))) = uint16(R)
	if Q < base.I32_extend16_s(n) {
		n = R
		goto t
	}
	goto c
	goto c
}
func Fn10886(m *base.Module, l0 float64, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dK, e, a2, a3, dL, dM, dN, a4, I, g, ap, dO, h, dP, a5, a6 int32
	var a7, aq, dQ, ar, a8, a9, as, ba, bb, bc, bd, be, dR, at, dS, bf int32
	var bg, bh, bi, dT, z, dU, dV, J, r, au, av, aw, bj, bk, dW, dX int32
	var bl, dY, bm, bn, dZ, d0, bo, A, K, bp, d1, bq, d2, br, bs, bt int32
	var bu, d3, d4, L, d5, ax, N, bv, bw, bx, by, d6, d7, d8, d9, bz int32
	var ay, ea, eb, ec, bA, ed, ee, c, ef, eg, eh, O, f, bB, bC, j int32
	var bD, ei, ej, bE, ek, el, bF, bG, bH, bI, P, em, Q, bJ, en, bK int32
	var eo, bL, ep, bM, bN, bO, bP, eq, er, bQ, es, et, eu, az, bR, bS int32
	var bT, R, ev, S, bU, ew, bV, ex, bW, ey, bX, bY, bZ, b0, ez, eA int32
	var b1, eB, eC, b2, eD, aA, b3, b4, b5, T, eE, U, b6, eF, b7, eG int32
	var b8, eH, b9, ca, cb, cc, eI, eJ, cd, ce, eK, eL, cf, cg, ch, V int32
	var eM, W, ci, eN, cj, eO, ck, eP, cl, cm, cn, co, eQ, eR, cp, eS int32
	var cq, eT, eU, X, eV, eW, eX, aB, cr, cs, ct, Y, eY, Z, cu, eZ int32
	var cv, e0, cw, e1, cx, cy, cz, cA, e2, e3, cB, cC, cD, e4, e5, e6 int32
	var cE, cF, e7, e8, e9, cG, cH, aC, aa, fa, u, fb, cI, fc, aD, fd int32
	var fe, ff, aE, fg, fh, fi, fj, cJ, cK, fk, fl, aF, fm, fn, fo, cL int32
	var B, fp, fq, cM, fr, fs, cN, ft, cO, fu, fv, fw, fx, cP, cQ, ab int32
	var aG, aH, cR, fy, ac, aI, cS, cT, v, cU, aJ, cV, aK, C, fz, fA int32
	var fB, ad, aL, fC, fD, fE int32
	var fF, fG, ae, D, cW, fH, af, cX, cY, cZ, aM, c0, c1, aN, ag, c2 int64
	var aO, aP, c3, c4, c5, o, w, d, aQ, c6, c7, s, c8, c9, da, db int64
	var dc, aR, aS, dd, x, de, df, dg, dh, di, dj, dk, dl, dm, dn, ah int64
	var aT, do, dp, dq, dr, aU, ds, dt, du, dv, aV, ai, aW, dw, E, l int64
	var dx, F, dy, aj, dz, aX, dA, ak, p, i, dB, al, G, am, an, H int64
	var dC, n, dD, y, t, dE, k, dF, ao, aY, aZ, a0, dG, dH, dI, q int64
	var dJ, fI int64
	var a1 float64
	_, _, _, _ = dQ, dY, eh, e9
	dK = m.G0
	e = dK - 48
	m.G0 = e
	if 9218868437227405312 <= uint64(base.I64_reinterpret_f64(l0)&9223372036854775807) {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 0
	I = e + 16
	g = e + 12
	ap = e + 44
	dO = m.G0
	h = dO - 80
	m.G0 = h
	fF = int64(uint64(base.I64_reinterpret_f64(l0)) >> 63)
	*(*uint8)(unsafe.Add(a, uint32(e+43))) = uint8(fF)
	if base.F64_ne(l0, float64(0)) != 0 {
		goto q
	}
r:
	dP = 48
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(dP)
	a5 = 1
	*(*int32)(unsafe.Add(a, uint32(g))) = a5
	*(*int32)(unsafe.Add(a, uint32(ap))) = a5
g:
	m.G0 = h + 80
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(e)+43)))
	if eb != 1 {
		goto h
	}
	if base.F64_eq(l0, float64(0)) != 0 {
		goto s
	}
t:
	bA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bA + 1
	ed = *(*int32)(unsafe.Add(a, uint32(l1)))
	ee = 45
	*(*uint8)(unsafe.Add(a, uint32(bA+ed))) = uint8(ee)
h:
	c = *(*int32)(unsafe.Add(a, uint32(e)+44))
	ef = *(*int32)(unsafe.Add(a, _consts[69]))
	if c <= ef {
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, _consts[91]))
	if eg < c {
		goto i
	}
	eh = 25959584
	O = e + 16
	f = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bB = f - c
	bC = 0
	if bC < bB {
		goto u
	}
	j = bC
v:
	if c <= 0 {
		goto w
	}
	eB = *(*int32)(unsafe.Add(a, uint32(l1)))
	eC = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b2 = eB + eC
	if f <= c {
		goto x
	}
	if c != 0 {
		goto y
	}
z:
	eS = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cq = eS + c
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cq + 1
	eT = *(*int32)(unsafe.Add(a, uint32(l1)))
	eU = 46
	*(*uint8)(unsafe.Add(a, uint32(eT+cq))) = uint8(eU)
	X = f - c
	if X != 0 {
		goto A
	}
B:
	eX = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = eX + X
	aB = j - X
	if aB <= 0 {
		goto b
	}
	cr = aB & 3
	if uint32(f-(c+j)) <= 4294967292 {
		goto C
	}
D:
	cy = cr
E:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cz = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cA = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cz + cA
	e2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e3 = 48
	*(*uint8)(unsafe.Add(a, uint32(cz+e2))) = uint8(e3)
	cB = cy - cA
	if cB != 0 {
		cy = cB
		goto E
	}
b:
	if j != 0 {
		goto a
	}
	cC = *(*int32)(unsafe.Add(a, _consts[73]))
	if cC&2 != 0 {
		goto F
	}
	cE = cC
G:
	if cE&4 == 0 {
		goto a
	}
	cF = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cF + 1
	e7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e8 = 48
	*(*uint8)(unsafe.Add(a, uint32(cF+e7))) = uint8(e8)
a:
	m.G0 = e + 48
	m.StepsLeft = b
	return
d:
	m.StepsLeft = b - 1
	aL = Fn1018(m, ad)
	a = m.M
	b = m.StepsLeft
	if aL != 0 {
		goto H
	}
I:
	fE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fE + aL
	goto a
p:
	if base.F64_eq(base.F64_abs(l0), math.Float64frombits(uint64(0x7ff0000000000000))) != 0 {
		goto J
	}
	a4 = *(*int32)(unsafe.Add(a, _consts[71]))
	if a4 != 0 {
		ad = a4
		goto d
	}
	goto a
J:
	a2 = *(*int32)(unsafe.Add(a, _consts[72]))
	if a2 == 0 {
		goto a
	}
	if base.F64_lt(l0, float64(0)) == 0 {
		ad = a2
		goto d
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = a3 + 1
	dL = *(*int32)(unsafe.Add(a, uint32(l1)))
	dM = 45
	*(*uint8)(unsafe.Add(a, uint32(a3+dL))) = uint8(dM)
	dN = *(*int32)(unsafe.Add(a, _consts[72]))
	ad = dN
	goto d
K:
	*(*int32)(unsafe.Add(a, uint32(h)+76)) = 18
	*(*int32)(unsafe.Add(a, uint32(h)+72)) = I
	fG = *(*int64)(unsafe.Add(a, uint32(h)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = fG
	a6 = h + 8
	ae = base.I64_reinterpret_f64(a1)
	D = ae & 4503599627370495
	cW = D | 4503599627370496
	a7 = base.I32_wrap_i64(int64(uint64(ae)>>52))&2047 - 1075
	fH = *(*int64)(unsafe.Add(a, uint32(a6)))
	af = ae & 9218868437227405312
	if af == 0 {
		goto L
	}
	aq = a7
	cY = cW
M:
	cZ = cY << 11
	dQ = base.B2i32(af == 0)
	if af == 0 {
		goto N
	}
	aM = cW
O:
	c0 = 1
	c1 = aM << (uint(c0) % 64)
	if af == 0 {
		goto P
	}
	ar = a7
Q:
	a8 = ar - 1
	a9 = a8
	aN = c1 | c0
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	as = a9 - 10
	ag = aN << 10
	if uint64(aN) < 17592186044416 {
		a9 = as
		aN = ag
		goto R
	}
	if 0 <= ag {
		goto S
	}
	bc = as
	aP = ag
T:
	c3 = 0
	bd = base.B2i32(D == c3) & base.B2i32(ae&9214364837600034816 != c3)
	if bd != 0 {
		goto U
	}
	c4 = c1
V:
	if bd != 0 {
		goto W
	}
	be = a8
X:
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	dR = base.I32_div_s(base.I32_trunc_sat_f64_s(base.F64_ceil(base.F64_mul(base.F64_convert_i32_s(-50-aq), float64(0.30102999566398114))))+347, int32(8))
	at = dR << 4
	c5 = *(*int64)(unsafe.Add(a, uint32(at)+uint32(_consts[80])))
	o = 4294967295
	w = c5 & o
	d = 32
	aQ = int64(uint64(aP) >> (uint(d) % 64))
	c6 = w * aQ
	c7 = int64(uint64(c6) >> (uint(d) % 64))
	s = int64(uint64(c5) >> (uint(d) % 64))
	c8 = aP & o
	c9 = s * c8
	da = int64(uint64(c9) >> (uint(d) % 64))
	db = c7 + da
	dc = s * aQ
	aR = 2147483648
	aS = int64(uint64(c6&o+int64(uint64(c8*w)>>(uint(d)%64))+c9&o+aR) >> (uint(d) % 64))
	dd = db + dc + aS
	x = 1
	de = (c4 - x) << (uint(base.I64_extend_i32_u(be-bc)) % 64)
	df = int64(uint64(de) >> (uint(d) % 64))
	dg = w * df
	dh = de & o
	di = s * dh
	dj = int64(uint64(dg)>>(uint(d)%64)) + int64(uint64(di)>>(uint(d)%64))
	dk = df * s
	dl = int64(uint64(dg&o+int64(uint64(dh*w)>>(uint(d)%64))+di&o+aR) >> (uint(d) % 64))
	dm = dd - (dj + dk + dl)
	dn = 2
	ah = dm + dn
	aT = dd + x
	do = 4294965248
	dp = cZ & do
	dq = s * dp
	dr = int64(uint64(dq) >> (uint(d) % 64))
	aU = int64(uint64(cZ) >> (uint(d) % 64))
	ds = w * aU
	dt = int64(uint64(ds) >> (uint(d) % 64))
	du = aU * s
	dv = int64(uint64(dq&do+int64(uint64(dp*w)>>(uint(d)%64))+ds&o+aR) >> (uint(d) % 64))
	aV = aT - (dr + (dt + du) + dv)
	ai = aV + x
	aW = aV - x
	dw = dt + dr + dv
	dS = int32(*(*int16)(unsafe.Add(a, uint32(at)+uint32(_consts[81]))))
	bf = aq + dS
	E = base.I64_extend_i32_u(-53 - bf)
	l = x << (uint(E) % 64)
	dx = l - x
	F = aT & dx
	bg = (bf*1233 + 145494) >> 12
	bh = bg + 1
	bi = base.I32_wrap_i64(int64(uint64(aT) >> (uint(E) % 64)))
	dT = *(*int32)(unsafe.Add(a, uint32(bh<<2)+uint32(_consts[82])))
	if uint32(bi) < uint32(dT) {
		goto Y
	}
	z = bh
Z:
	dU = *(*int32)(unsafe.Add(a, uint32(z<<2)+uint32(_consts[82])))
	dV = int32(*(*int16)(unsafe.Add(a, uint32(at)+uint32(_consts[83]))))
	J = base.I32_wrap_i64(fH)
	r = dU
	au = z
	av = 0
	aw = bi
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if au <= 0 {
		goto ab
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(g)))
	bq = base.I32_div_u_s(aw, r)
	d2 = bq + 48
	*(*uint8)(unsafe.Add(a, uint32(J+d1))) = uint8(d2)
	br = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = br + 1
	bs = aw - r*bq
	y = base.I64_extend_i32_u(bs) << (uint(E) % 64)
	t = y + F
	if uint64(t) < uint64(ah) {
		goto ac
	}
	d5 = base.I32_div_u_s(r, int32(10))
	ax = d5
	N = av
j:
	bv = au - 1
	if uint64(ah) <= uint64(t) {
		r = ax
		au = bv
		av = N
		aw = bs
		goto aa
	}
	bw = bv
	bx = N
ad:
	by = 0
	if bx&1 == by {
		bz = by
		goto ae
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(a6)))
	d7 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(ap))) = bw - dV + d7
	d8 = *(*int32)(unsafe.Add(a, uint32(g)))
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(d6+d8))) = uint8(d9)
	bz = 1
ae:
	if bz != 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 18
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = I
	fI = *(*int64)(unsafe.Add(a, uint32(h)+40))
	*(*int64)(unsafe.Add(a, uint32(h))) = fI
	ay = 0
	m.StepsLeft = b - 1
	Fn10875(m, a1, ay, ay, h, g, ap)
	a = m.M
	b = m.StepsLeft
	ea = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*uint8)(unsafe.Add(a, uint32(I+ea))) = uint8(ay)
	goto g
q:
	a1 = base.F64_abs(l0)
	if base.F32_ne(base.F32_demote_f64(a1), float32(0))|1 != 0 {
		goto K
	}
	goto r
L:
	cX = base.I64_clz(D)
	aq = -1063 - base.I32_wrap_i64(cX)
	cY = D << (uint(52-(cX^63)) % 64)
	goto M
N:
	aM = D
	goto O
P:
	ar = -1074
	goto Q
S:
	ba = as
	c2 = ag
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bb = ba - 1
	aO = c2 << 1
	if 0 <= aO {
		ba = bb
		c2 = aO
		goto af
	}
	bc = bb
	aP = aO
	goto T
U:
	c4 = aM << 2
	goto V
W:
	be = ar - 2
	goto X
Y:
	z = bg
	goto Z
ab:
	dy = F
	aj = 1
	dz = ah
	bj = z >> 31 & z
	bk = av
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(g)))
	aX = 10
	dA = dy * aX
	dX = base.I32_wrap_i64(int64(uint64(dA)>>(uint(E)%64))) + 48
	*(*uint8)(unsafe.Add(a, uint32(J+dW))) = uint8(dX)
	bl = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = bl + 1
	ak = aj * aX
	p = dz * aX
	i = dA & dx
	dY = base.B2i32(uint64(p) <= uint64(i))
	if uint64(p) <= uint64(i) {
		K = bk
		goto k
	}
	dB = ak * aV
	al = dB + ak
	bm = base.B2i32(uint64(p-i) < uint64(l))
	if uint64(p-i) < uint64(l) {
		goto ah
	}
	G = dB - ak
	if uint64(G) <= uint64(i) {
		A = bm
		n = i
		goto c
	}
	bn = bl + J
	am = i
	an = 0
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = am + l
	if base.B2i32(uint64(H) < uint64(G))|base.B2i32(uint64(am+(l-G)) <= uint64(an+(G-i))) == 0 {
		goto aj
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(bn))))
	d0 = dZ - 1
	*(*uint8)(unsafe.Add(a, uint32(bn))) = uint8(d0)
	dC = an + (p - (i + l))
	bo = base.B2i32(uint64(dC) < uint64(l))
	if uint64(G) <= uint64(H) {
		A = bo
		n = H
		goto c
	}
	if uint64(l) <= uint64(dC) {
		am = H
		an = an - l
		goto ai
	}
	A = bo
	n = H
c:
	if base.B2i32(uint64(al) <= uint64(n))|A == 0 {
		goto ak
	}
al:
	K = base.B2i32(uint64(aj*20) <= uint64(n)) & base.B2i32(uint64(n) <= uint64(aj*-40+p))
k:
	bp = bj - 1
	if uint64(p) <= uint64(i) {
		dy = i
		aj = ak
		dz = p
		bj = bp
		bk = K
		goto ag
	}
	bw = bp
	bx = K
	goto ad
ah:
	A = bm
	n = i
	goto c
aj:
	A = 0
	n = am
	goto c
ak:
	dD = n + l
	if base.B2i32(uint64(dD) < uint64(al))|base.B2i32(uint64(dD-al) < uint64(al-n)) != 0 {
		K = 0
		goto k
	}
	goto al
ac:
	dE = ah - t
	k = base.I64_extend_i32_u(r) << (uint(E) % 64)
	bt = base.B2i32(uint64(dE) < uint64(k))
	if uint64(aW) <= uint64(t) {
		L = bt
		q = t
		goto e
	}
	if uint64(dE) < uint64(k) {
		L = bt
		q = t
		goto e
	}
	bu = br + J
	dF = F + k
	ao = db + aS + dc
	aY = dF
	aZ = F
	a0 = k + (dw + F + s*(aU-aQ) - c7 - da - aS)
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dG = aY + y
	if base.B2i32(uint64(ao+(0-(dw+du)-t)) < uint64(y+a0))&base.B2i32(uint64(aW) <= uint64(dG)) != 0 {
		goto an
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	d4 = d3 - 1
	*(*uint8)(unsafe.Add(a, uint32(bu))) = uint8(d4)
	dH = aZ + k
	dI = ao + (2 - (dl + dj + dk) - (dF + y))
	if uint64(dG) < uint64(aW) {
		goto ao
	}
ap:
	L = base.B2i32(uint64(dI) < uint64(k))
	q = dH + y
e:
	if base.B2i32(uint64(ai) <= uint64(q))|L == 0 {
		goto aq
	}
ar:
	ax = r
	N = base.B2i32(uint64(q) <= uint64(dm-dn)) & base.B2i32(1 < uint64(q))
	goto j
an:
	L = 0
	q = aZ + y
	goto e
ao:
	if uint64(k) <= uint64(dI) {
		ao = ao - k
		aY = aY + k
		aZ = dH
		a0 = k + a0
		goto am
	}
	goto ap
aq:
	dJ = q + k
	if base.B2i32(uint64(dJ) < uint64(ai))|base.B2i32(uint64(dJ-ai) < uint64(ai-q)) != 0 {
		ax = r
		N = 0
		goto j
	}
	goto ar
s:
	ec = *(*int32)(unsafe.Add(a, _consts[73]))
	if ec&8 != 0 {
		goto h
	}
	goto t
i:
	e9 = 25959584
	cG = 16
	cH = *(*int32)(unsafe.Add(a, uint32(e)+12))
	aC = 1
	aa = c - aC
	fa = m.G0
	u = fa - cG
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(e+cG))))
	cI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cI + aC
	fc = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(cI+fc))) = uint8(fb)
	if cH == aC {
		goto as
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cK = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cJ + cK
	fk = *(*int32)(unsafe.Add(a, uint32(l1)))
	fl = 46
	*(*uint8)(unsafe.Add(a, uint32(cJ+fk))) = uint8(fl)
	aF = cH - cK
	if aF != 0 {
		goto at
	}
au:
	fo = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cL = fo + aF
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cL
	B = cL
f:
	fp = int32(*(*uint8)(unsafe.Add(a, _consts[70])))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = B + 1
	fq = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(fq+B))) = uint8(fp)
	if aa < 0 {
		goto av
	}
	ft = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if ft&1 != 0 {
		goto aw
	}
ax:
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+15)) = uint8(fw)
	if aa != 0 {
		cP = aa
		goto l
	}
	fx = 48
	*(*uint8)(unsafe.Add(a, uint32(u)+14)) = uint8(fx)
	ac = 4
ay:
	aI = 5
	cS = aI - ac
	cT = *(*int32)(unsafe.Add(a, _consts[74]))
	if aI <= cT {
		goto az
	}
	v = cT
aA:
	if v <= cS {
		goto aB
	}
	cU = 5
	aJ = cU - v
	cV = ac + v - cU
	if cV == 0 {
		aK = aJ
		C = v
		goto m
	}
	base.MemoryFill(m, u+10+aJ, int32(48), cV)
	aK = aJ
	C = v
m:
	if C != 0 {
		goto aC
	}
aD:
	fB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = fB + C
	goto a
u:
	j = bB
	goto v
w:
	bD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bD + 1
	ei = *(*int32)(unsafe.Add(a, uint32(l1)))
	ej = 48
	*(*uint8)(unsafe.Add(a, uint32(bD+ei))) = uint8(ej)
	if j <= 0 {
		goto b
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bE + 1
	ek = *(*int32)(unsafe.Add(a, uint32(l1)))
	el = 46
	*(*uint8)(unsafe.Add(a, uint32(bE+ek))) = uint8(el)
	if c == 0 {
		goto n
	}
	bF = 0 - c
	bG = bF & 3
	if uint32(c) <= 4294967292 {
		goto aE
	}
aF:
	bN = bG
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	bP = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bO + bP
	eq = *(*int32)(unsafe.Add(a, uint32(l1)))
	er = 48
	*(*uint8)(unsafe.Add(a, uint32(bO+eq))) = uint8(er)
	bQ = bN - bP
	if bQ != 0 {
		bN = bQ
		goto aG
	}
n:
	if f != 0 {
		goto aH
	}
aI:
	eu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = eu + f
	az = c - f + j
	if az <= 0 {
		goto a
	}
	bR = az & 3
	if uint32(f-(c+j)) <= 4294967292 {
		goto aJ
	}
aK:
	bY = bR
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bZ + b0
	ez = *(*int32)(unsafe.Add(a, uint32(l1)))
	eA = 48
	*(*uint8)(unsafe.Add(a, uint32(bZ+ez))) = uint8(eA)
	b1 = bY - b0
	if b1 != 0 {
		bY = b1
		goto aL
	}
	goto a
aE:
	bH = bF & -4
aM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bI = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	P = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bI + P
	em = *(*int32)(unsafe.Add(a, uint32(l1)))
	Q = 48
	*(*uint8)(unsafe.Add(a, uint32(bI+em))) = uint8(Q)
	bJ = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bJ + P
	en = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(bJ+en))) = uint8(Q)
	bK = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bK + P
	eo = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(bK+eo))) = uint8(Q)
	bL = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bL + P
	ep = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(bL+ep))) = uint8(Q)
	bM = bH - 4
	if bM != 0 {
		bH = bM
		goto aM
	}
	if bG == 0 {
		goto n
	}
	goto aF
aH:
	es = *(*int32)(unsafe.Add(a, uint32(l1)))
	et = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, es+et, O, f)
	goto aI
aJ:
	bS = az & 2147483644
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	R = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bT + R
	ev = *(*int32)(unsafe.Add(a, uint32(l1)))
	S = 48
	*(*uint8)(unsafe.Add(a, uint32(bT+ev))) = uint8(S)
	bU = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bU + R
	ew = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(bU+ew))) = uint8(S)
	bV = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bV + R
	ex = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(bV+ex))) = uint8(S)
	bW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = bW + R
	ey = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(bW+ey))) = uint8(S)
	bX = bS - 4
	if bX != 0 {
		bS = bX
		goto aN
	}
	if bR == 0 {
		goto a
	}
	goto aK
x:
	if f != 0 {
		goto aO
	}
aP:
	eD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = eD + f
	aA = c - f
	if aA <= 0 {
		goto o
	}
	b3 = aA & 3
	if uint32(f-c) <= 4294967292 {
		goto aQ
	}
aR:
	ca = b3
aS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	cc = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cb + cc
	eI = *(*int32)(unsafe.Add(a, uint32(l1)))
	eJ = 48
	*(*uint8)(unsafe.Add(a, uint32(cb+eI))) = uint8(eJ)
	cd = ca - cc
	if cd != 0 {
		ca = cd
		goto aS
	}
o:
	if j <= 0 {
		goto b
	}
	ce = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ce + 1
	eK = *(*int32)(unsafe.Add(a, uint32(l1)))
	eL = 46
	*(*uint8)(unsafe.Add(a, uint32(ce+eK))) = uint8(eL)
	cf = j & 3
	if 4 <= uint32(j) {
		goto aT
	}
aU:
	cm = cf
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	co = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cn + co
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	eR = 48
	*(*uint8)(unsafe.Add(a, uint32(cn+eQ))) = uint8(eR)
	cp = cm - co
	if cp != 0 {
		cm = cp
		goto aV
	}
	goto a
aO:
	base.MemoryCopy(m, b2, O, f)
	goto aP
aQ:
	b4 = aA & 2147483644
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	T = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b5 + T
	eE = *(*int32)(unsafe.Add(a, uint32(l1)))
	U = 48
	*(*uint8)(unsafe.Add(a, uint32(b5+eE))) = uint8(U)
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b6 + T
	eF = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(b6+eF))) = uint8(U)
	b7 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b7 + T
	eG = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(b7+eG))) = uint8(U)
	b8 = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = b8 + T
	eH = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(b8+eH))) = uint8(U)
	b9 = b4 - 4
	if b9 != 0 {
		b4 = b9
		goto aW
	}
	if b3 == 0 {
		goto o
	}
	goto aR
aT:
	cg = j & 2147483644
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ch = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	V = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ch + V
	eM = *(*int32)(unsafe.Add(a, uint32(l1)))
	W = 48
	*(*uint8)(unsafe.Add(a, uint32(ch+eM))) = uint8(W)
	ci = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ci + V
	eN = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(ci+eN))) = uint8(W)
	cj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cj + V
	eO = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(cj+eO))) = uint8(W)
	ck = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ck + V
	eP = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(ck+eP))) = uint8(W)
	cl = cg - 4
	if cl != 0 {
		cg = cl
		goto aX
	}
	if cf == 0 {
		goto a
	}
	goto aU
y:
	base.MemoryCopy(m, b2, O, c)
	goto z
A:
	eV = *(*int32)(unsafe.Add(a, uint32(l1)))
	eW = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, eV+eW, O+c, X)
	goto B
C:
	cs = aB & 2147483644
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ct = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	Y = 1
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = ct + Y
	eY = *(*int32)(unsafe.Add(a, uint32(l1)))
	Z = 48
	*(*uint8)(unsafe.Add(a, uint32(ct+eY))) = uint8(Z)
	cu = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cu + Y
	eZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(cu+eZ))) = uint8(Z)
	cv = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cv + Y
	e0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(cv+e0))) = uint8(Z)
	cw = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cw + Y
	e1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*uint8)(unsafe.Add(a, uint32(cw+e1))) = uint8(Z)
	cx = cs - 4
	if cx != 0 {
		cs = cx
		goto aY
	}
	if cr == 0 {
		goto b
	}
	goto D
F:
	cD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cD + 1
	e4 = *(*int32)(unsafe.Add(a, uint32(l1)))
	e5 = 46
	*(*uint8)(unsafe.Add(a, uint32(cD+e4))) = uint8(e5)
	e6 = *(*int32)(unsafe.Add(a, _consts[73]))
	cE = e6
	goto G
as:
	aD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fd = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if fd&32 == 0 {
		B = aD
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aD + 1
	fe = *(*int32)(unsafe.Add(a, uint32(l1)))
	ff = 46
	*(*uint8)(unsafe.Add(a, uint32(fe+aD))) = uint8(ff)
	aE = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	fg = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if fg&64 == 0 {
		B = aE
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = aE + 1
	fh = *(*int32)(unsafe.Add(a, uint32(l1)))
	fi = 48
	*(*uint8)(unsafe.Add(a, uint32(fh+aE))) = uint8(fi)
	fj = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	B = fj
	goto f
at:
	fm = *(*int32)(unsafe.Add(a, uint32(l1)))
	fn = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, fm+fn, e+17, aF)
	goto au
l:
	cQ = 5
	ab = cP
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = cQ - 1
	aH = 10
	cR = base.I32_div_u_s(ab, aH)
	fy = ab - cR*aH | 48
	*(*uint8)(unsafe.Add(a, uint32(aG+(u+aH)))) = uint8(fy)
	if 9 < uint32(ab) {
		cQ = aG
		ab = cR
		goto aZ
	}
	ac = aG
	goto ay
av:
	cM = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cM + 1
	fr = *(*int32)(unsafe.Add(a, uint32(l1)))
	fs = 45
	*(*uint8)(unsafe.Add(a, uint32(cM+fr))) = uint8(fs)
	cN = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+15)) = uint8(cN)
	cP = cN - aa
	goto l
aw:
	cO = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	*(*int32)(unsafe.Add(a, uint32(l1)+8)) = cO + 1
	fu = *(*int32)(unsafe.Add(a, uint32(l1)))
	fv = 43
	*(*uint8)(unsafe.Add(a, uint32(cO+fu))) = uint8(fv)
	goto ax
az:
	v = aI
	goto aA
aB:
	aK = ac
	C = cS
	goto m
aC:
	fz = *(*int32)(unsafe.Add(a, uint32(l1)))
	fA = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, fz+fA, u+10+aK, C)
	goto aD
H:
	fC = *(*int32)(unsafe.Add(a, uint32(l1)))
	fD = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	base.MemoryCopy(m, fC+fD, ad, aL)
	goto I
}
func Fn10925(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var au, b, av, aw, y, Q, ax, R, S, ay, T, az, z, aA, U, aB int32
	var V, s, o, W, X, p, t, aC, A, aD, aE, aF, aG, aH, aI, aJ int32
	var aK, aL, aM, d, Y, i, Z, aN, aO, aa, B, C, D, ab, aP, aQ int32
	var aR, aS, aT, g, ac, j, ad, q, u, aU, E, aV, aW, aX, aY, aZ int32
	var a0, a1, a2, a3, a4, e, ae, k, af, a5, a6, ag, F, G, H, ah int32
	var a7, a8, a9, ba, bb, bc, bd, l, ai, r, v, be, I, bf, bg, bh int32
	var bi, bj, bk, bl, bm, bn, bo, f, aj, n, ak, bp, bq, al, J, K int32
	var L, am, br, bs, bt, bu, bv, w, bw, bx, by, bz, bA, bB, an int32
	var ao, ap, x, aq, h, bC, ar, N, as, O, bD, at, P int64
	au = m.G0
	b = au - 128
	m.G0 = b
	av = *(*int32)(unsafe.Add(a, uint32(l1)))
	ao = *(*int64)(unsafe.Add(a, uint32(av+16)))
	ap = ao & -4294967296
	if ap != -489626271744 {
		goto m
	}
	an = 1
n:
	m.G0 = b + 128
	m.StepsLeft = c
	return an
m:
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = l0 + 12
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 108
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = aw
	y = 0
	if ap != -523986010112 {
		goto o
	}
	Q = y
p:
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = Q
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	R = b + 68
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = R
	x = 0
	*(*int64)(unsafe.Add(a, uint32(b)+100)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+84)) = x
	*(*int64)(unsafe.Add(a, uint32(b)+76)) = x
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25524844
	S = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = S
	ay = *(*int32)(unsafe.Add(a, uint32(l1)))
	aq = *(*int64)(unsafe.Add(a, uint32(ay+24)))
	if aq&-4294967296 == -523986010112 {
		goto k
	}
	T = base.I32_wrap_i64(aq)
	if T == 0 {
		goto k
	}
	az = 64
	*(*uint8)(unsafe.Add(a, uint32(b)+104)) = uint8(az)
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = T
k:
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 12
	h = 0
	*(*int64)(unsafe.Add(a, uint32(b)+46)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+38)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+54)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+30)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 25524864
	z = 0
	*(*uint16)(unsafe.Add(a, uint32(b)+62)) = uint16(z)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = S
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+53)) = h
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = h
	bC = *(*int64)(unsafe.Add(a, uint32(l4)))
	*(*int64)(unsafe.Add(a, uint32(b)+20)) = bC
	aA = int32(*(*uint16)(unsafe.Add(a, uint32(l3))))
	*(*uint16)(unsafe.Add(a, uint32(b)+28)) = uint16(aA)
	U = b + 20
	m.StepsLeft = c - 1
	aB = Fn7593(m, l0, l2, b+116, b+76, 64, z, U)
	a = m.M
	c = m.StepsLeft
	if aB == z {
		w = y
		goto g
	}
	m.StepsLeft = c - 1
	V = Fn7588(m, U, l0)
	a = m.M
	c = m.StepsLeft
	if V == 0 {
		w = y
		goto g
	}
	s = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(V) | -489626271744
	o = 0
	W = b + 120
	X = s + 16
	ar = *(*int64)(unsafe.Add(a, uint32(X)))
	if uint64(ar) < 18446743571198377984 {
		goto d
	}
	p = base.I32_wrap_i64(ar)
	t = p & -1048576
	aC = *(*int32)(unsafe.Add(a, uint32(t)))
	if aC != 0 {
		goto d
	}
	A = *(*int32)(unsafe.Add(a, uint32(t)+32))
	aD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(A)+8))))
	if aD == 0 {
		goto d
	}
	aE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(t+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(aE)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto d
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(A)+16)))
	if aF == 1 {
		goto q
	}
r:
	aK = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	aM = *(*int32)(unsafe.Add(a, uint32(aL<<2)+uint32(_consts[11])))
	m.StepsLeft = c - 1
	Fn3508(m, aK, p, aM)
	a = m.M
	c = m.StepsLeft
d:
	N = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(X))) = N
	if uint64(N) < 18446743571198377984 {
		goto a
	}
	d = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(N)&-1048576)))
	if d == 0 {
		goto a
	}
	Y = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if Y != s {
		goto h
	}
	i = *(*int32)(unsafe.Add(a, uint32(d)+192))
	if uint32(o) < uint32(i) {
		goto s
	}
	aO = *(*int32)(unsafe.Add(a, uint32(d)+196))
	aa = aO + i
	if uint32(aa) < uint32(o) {
		goto h
	}
	B = 1
	C = aa
t:
	if uint32(o) < uint32(i) {
		goto u
	}
	D = i
v:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = D
	if uint32(B) < uint32(C) {
		goto w
	}
	ab = B
x:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = ab - D
y:
	g = *(*int32)(unsafe.Add(a, uint32(l1)))
	ac = *(*int32)(unsafe.Add(a, uint32(b)+56))
	if ac != 0 {
		goto z
	}
	bc = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	bd = *(*int32)(unsafe.Add(a, uint32(bc)+uint32(_consts[8])))
	bD = int64(*(*uint32)(unsafe.Add(a, uint32(bd)+316)))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD | -489626271744
	l = 1
	ai = g + 24
	at = *(*int64)(unsafe.Add(a, uint32(ai)))
	if uint64(at) < 18446743571198377984 {
		goto e
	}
	r = base.I32_wrap_i64(at)
	v = r & -1048576
	be = *(*int32)(unsafe.Add(a, uint32(v)))
	if be != 0 {
		goto e
	}
	I = *(*int32)(unsafe.Add(a, uint32(v)+32))
	bf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(I)+8))))
	if bf == 0 {
		goto e
	}
	bg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(v+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(bg)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto e
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(I)+16)))
	if bh == 1 {
		goto A
	}
B:
	bm = *(*int32)(unsafe.Add(a, uint32(I)+4))
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	bo = *(*int32)(unsafe.Add(a, uint32(bn<<2)+uint32(_consts[11])))
	m.StepsLeft = c - 1
	Fn3508(m, bm, r, bo)
	a = m.M
	c = m.StepsLeft
e:
	P = *(*int64)(unsafe.Add(a, uint32(b+120)))
	*(*int64)(unsafe.Add(a, uint32(ai))) = P
	if uint64(P) < 18446743571198377984 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(P)&-1048576)))
	if f == 0 {
		goto b
	}
	aj = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aj != g {
		goto i
	}
	n = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(l) < uint32(n) {
		goto C
	}
	bq = *(*int32)(unsafe.Add(a, uint32(f)+196))
	al = bq + n
	if uint32(al) < uint32(l) {
		goto i
	}
	J = 2
	K = al
D:
	if uint32(l) < uint32(n) {
		goto E
	}
	L = n
F:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = L
	if uint32(J) < uint32(K) {
		goto G
	}
	am = J
H:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = am - L
I:
	w = l
g:
	bw = *(*int32)(unsafe.Add(a, uint32(b)+12))
	bx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	*(*int32)(unsafe.Add(a, uint32(bw))) = bx
	by = *(*int32)(unsafe.Add(a, uint32(b)+68))
	bz = *(*int32)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(by))) = bz
	bA = *(*int32)(unsafe.Add(a, uint32(b)+108))
	bB = *(*int32)(unsafe.Add(a, uint32(b)+112))
	*(*int32)(unsafe.Add(a, uint32(bA))) = bB
	an = w
	goto n
o:
	Q = base.I32_wrap_i64(ao)
	goto p
q:
	aG = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(aG)+68))
	aI = m.G1
	aJ = *(*int32)(unsafe.Add(a, uint32(aI+172)))
	if aH != aJ {
		goto d
	}
	goto r
J:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto y
h:
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(d)+273)))
	if aP != 1 {
		goto a
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(s&-1048576)))
	if aQ != 0 {
		goto a
	}
	if Y != 0 {
		goto K
	}
L:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = s
	aS = *(*int32)(unsafe.Add(a, uint32(d)+172))
	aT = *(*int32)(unsafe.Add(a, uint32(d)+184))
	if uint32(aS) < uint32(aT) {
		goto a
	}
	m.StepsLeft = c - 1
	Fn3388(m, d, 21)
	a = m.M
	c = m.StepsLeft
	goto a
s:
	Z = 1
	if uint32(Z) < uint32(i) {
		goto h
	}
	aN = *(*int32)(unsafe.Add(a, uint32(d)+196))
	B = Z
	C = aN + i
	goto t
u:
	D = o
	goto v
w:
	ab = C
	goto x
K:
	m.StepsLeft = c - 1
	aR = Fn1126(m, d+160, d+188)
	a = m.M
	c = m.StepsLeft
	if aR == 0 {
		goto J
	}
	goto L
z:
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(ac) | -489626271744
	j = 1
	ad = g + 24
	as = *(*int64)(unsafe.Add(a, uint32(ad)))
	if uint64(as) < 18446743571198377984 {
		goto f
	}
	q = base.I32_wrap_i64(as)
	u = q & -1048576
	aU = *(*int32)(unsafe.Add(a, uint32(u)))
	if aU != 0 {
		goto f
	}
	E = *(*int32)(unsafe.Add(a, uint32(u)+32))
	aV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(E)+8))))
	if aV == 0 {
		goto f
	}
	aW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(u+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(aW)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto f
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(E)+16)))
	if aX == 1 {
		goto M
	}
N:
	a2 = *(*int32)(unsafe.Add(a, uint32(E)+4))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	a4 = *(*int32)(unsafe.Add(a, uint32(a3<<2)+uint32(_consts[11])))
	m.StepsLeft = c - 1
	Fn3508(m, a2, q, a4)
	a = m.M
	c = m.StepsLeft
f:
	O = *(*int64)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(ad))) = O
	if uint64(O) < 18446743571198377984 {
		goto c
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(O)&-1048576)))
	if e == 0 {
		goto c
	}
	ae = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if ae != g {
		goto j
	}
	k = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(j) < uint32(k) {
		goto O
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	ag = a6 + k
	if uint32(ag) < uint32(j) {
		goto j
	}
	F = 2
	G = ag
P:
	if uint32(j) < uint32(k) {
		goto Q
	}
	H = k
R:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = H
	if uint32(F) < uint32(G) {
		goto S
	}
	ah = F
T:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = ah - H
U:
	w = j
	goto g
M:
	aY = *(*int32)(unsafe.Add(a, uint32(u)+4))
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+68))
	a0 = m.G1
	a1 = *(*int32)(unsafe.Add(a, uint32(a0+172)))
	if aZ != a1 {
		goto f
	}
	goto N
V:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto U
j:
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if a7 != 1 {
		goto c
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if a8 != 0 {
		goto c
	}
	if ae != 0 {
		goto W
	}
X:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = j
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = g
	ba = *(*int32)(unsafe.Add(a, uint32(e)+172))
	bb = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(ba) < uint32(bb) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto c
O:
	af = 2
	if uint32(af) < uint32(k) {
		goto j
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(e)+196))
	F = af
	G = a5 + k
	goto P
Q:
	H = j
	goto R
S:
	ah = G
	goto T
W:
	m.StepsLeft = c - 1
	a9 = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if a9 == 0 {
		goto V
	}
	goto X
A:
	bi = *(*int32)(unsafe.Add(a, uint32(v)+4))
	bj = *(*int32)(unsafe.Add(a, uint32(bi)+68))
	bk = m.G1
	bl = *(*int32)(unsafe.Add(a, uint32(bk+172)))
	if bj != bl {
		goto e
	}
	goto B
Y:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto I
i:
	br = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if br != 1 {
		goto b
	}
	bs = *(*int32)(unsafe.Add(a, uint32(g&-1048576)))
	if bs != 0 {
		goto b
	}
	if aj != 0 {
		goto Z
	}
l:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = l
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = g
	bu = *(*int32)(unsafe.Add(a, uint32(f)+172))
	bv = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(bu) < uint32(bv) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
	goto b
C:
	ak = 2
	if uint32(ak) < uint32(n) {
		goto i
	}
	bp = *(*int32)(unsafe.Add(a, uint32(f)+196))
	J = ak
	K = bp + n
	goto D
E:
	L = l
	goto F
G:
	am = K
	goto H
Z:
	m.StepsLeft = c - 1
	bt = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if bt == 0 {
		goto Y
	}
	goto l
	goto l
}
func Fn11158(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, ba, bb, bc, d, c, bd, G, aa, q, i, H, ab, g, be, I int32
	var r, J, s, l, ac, ad, ae, af, ag, t, ah, bf, K, ai, aj, ak int32
	var bg, bh, al, am, bi, bj, bk, bl, bm, an, u, ao, ap, n, aq, ar int32
	var as, at, e, au, av, aw, L, v, bn, w, bo, bp, x, N, O, P int32
	var bq, br, Q, j, bs, bt, bu, ax, bv, ay, bw, bx, az, aA, aB, aC int32
	var aD, aE, by, bz, R, aF, h, bA, S, y, T, z, o, aG, aH, aI int32
	var aJ, aK, A, aL, bB, U, aM, aN, aO, bC, bD, aP, aQ, bE, bF, bG int32
	var bH, bI, aR, B, aS, aT, p, aU, aV, aW, aX, f, aY, aZ, a0, V int32
	var C, bJ, D, bK, bL, E, W, X, Y, bM, bN, Z, k, bO, bP, bQ int32
	var a1, bR, a2, bS, bT, a3, a4, a5, a6, a7, a8, bU, bV, a9, bW int32
	var bX, bY int64
	F = l1
	ba = l4
	bb = l5
	bc = m.G0
	d = bc - 16
	m.G0 = d
	c = l0 + 32
	bd = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aa = bd - G
	if l3 != 0 {
		goto k
	}
	q = l0 + 72
l:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	if 65536 <= uint32(F) {
		goto m
	}
	R = i + 12
	if uint32(aa) < uint32(R) {
		goto n
	}
	aP = G
	aQ = i
o:
	*(*uint8)(unsafe.Add(a, uint32(aQ+aP))) = uint8(ba)
	bE = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bF = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*uint16)(unsafe.Add(a, uint32(bE+bF+2))) = uint16(F)
	bG = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bG+bH+4))) = l2
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aR = bI + 8
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = aR
	B = *(*int32)(unsafe.Add(a, uint32(q)))
	if B&1 != 0 {
		goto p
	}
	a6 = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = aR << (uint(a6) % 32)
	if uint32(B) < 4294967294 {
		goto q
	}
	a7 = 0
r:
	a8 = a7
s:
	bU = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bV = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bU+bV+8))) = a8
	a9 = 12
t:
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = a9 + bW
	m.G0 = d + 16
	m.StepsLeft = b
	return
k:
	q = l3
	goto l
m:
	H = i + 16
	if uint32(aa) < uint32(H) {
		goto u
	}
	al = G
	am = i
v:
	*(*uint8)(unsafe.Add(a, uint32(am+al))) = uint8(bb)
	bi = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bj = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bi+bj+4))) = F
	bk = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(bk+bl+8))) = l2
	bm = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	an = bm + 12
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = an
	u = *(*int32)(unsafe.Add(a, uint32(q)))
	if u&1 != 0 {
		goto w
	}
	aC = 1
	*(*int32)(unsafe.Add(a, uint32(q))) = an << (uint(aC) % 32)
	if uint32(u) < 4294967294 {
		goto x
	}
	aD = 0
y:
	aE = aD
z:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bz = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(by+bz+12))) = aE
	a9 = 16
	goto t
u:
	ab = 1024
	if uint32(H) < uint32(ab) {
		g = ab
		goto c
	}
	if uint32(H) <= 1048576 {
		g = int32(1) << (uint(0-base.I32_clz(i+15)) % 32)
		goto c
	}
	g = (i + 1048591) & -1048576
c:
	be = m.G0
	I = be - 32
	m.G0 = I
	r = *(*int32)(unsafe.Add(a, uint32(c)+8))
	J = *(*int32)(unsafe.Add(a, uint32(c)+4))
	s = r - J
	if uint32(s) < uint32(g) {
		goto A
	}
	if uint32(s) <= uint32(g) {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = g + J
a:
	m.G0 = I + 32
	bg = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	al = bg
	am = bh
	goto v
B:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
A:
	l = g - s
	ac = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(l) <= uint32(ac-r) {
		goto C
	}
	if g < 0 {
		goto B
	}
	ad = ac - J
	ae = ad << 1
	if uint32(g) < uint32(ae) {
		goto D
	}
	af = g
E:
	if 1073741823 <= uint32(ad) {
		goto F
	}
	ag = af
G:
	m.StepsLeft = b - 1
	t = Fn3894(m, I+12, ag, s, l0+48)
	a = m.M
	b = m.StepsLeft
	ah = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if l != 0 {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = ah + l
	bf = *(*int32)(unsafe.Add(a, uint32(t)+4))
	K = *(*int32)(unsafe.Add(a, uint32(c)+4))
	ai = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aj = bf + (K - ai)
	ak = ai - K
	if ak != 0 {
		goto J
	}
K:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aj
	bX = *(*int64)(unsafe.Add(a, uint32(t)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bX
	goto a
C:
	if l != 0 {
		goto L
	}
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = r + l
	goto a
L:
	base.MemoryFill(m, r, int32(0), l)
	goto M
D:
	af = ae
	goto E
F:
	ag = 2147483647
	goto G
H:
	base.MemoryFill(m, ah, int32(0), l)
	goto I
J:
	base.MemoryCopy(m, aj, K, ak)
	goto K
w:
	ao = int32(uint32(u) >> 1)
	*(*int32)(unsafe.Add(a, uint32(d))) = ao
	ap = d + 8
	n = l0 + 56
	aq = d + 4
	ar = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if ar == 0 {
		goto N
	}
	at = *(*int32)(unsafe.Add(a, uint32(aq)))
	e = ar
d:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	au = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if at < au {
		goto O
	}
	if at <= au {
		goto P
	}
	aw = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if aw != 0 {
		e = aw
		goto d
	}
	L = e
	v = e + 4
e:
	bn = *(*int32)(unsafe.Add(a, uint32(n)+8))
	w = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(w)+32))
	if uint32(bo) <= 23 {
		goto Q
	}
	x = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if x == 0 {
		goto f
	}
	N = *(*int32)(unsafe.Add(a, uint32(x)+4))
	O = (0-N)&7 + N
	P = O + 24
	bq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if base.B2i32(uint32(bq) < uint32(P))|base.B2i32(uint32(P) < uint32(N)) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = P
	if O != 0 {
		j = O
		goto R
	}
f:
	m.StepsLeft = b - 1
	br = Fn2611(m, w, 24)
	a = m.M
	b = m.StepsLeft
	Q = br
S:
	if Q == 0 {
		goto T
	}
	j = Q
R:
	bs = *(*int32)(unsafe.Add(a, uint32(aq)))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = bs
	bt = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = L
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = bt
	*(*int32)(unsafe.Add(a, uint32(v))) = j
	bu = *(*int32)(unsafe.Add(a, uint32(n)))
	ax = *(*int32)(unsafe.Add(a, uint32(bu)))
	if ax != 0 {
		goto U
	}
	ay = j
V:
	bw = *(*int32)(unsafe.Add(a, uint32(n)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bw, ay)
	a = m.M
	b = m.StepsLeft
	bx = *(*int32)(unsafe.Add(a, uint32(n)+12))
	az = 1
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = bx + az
	aA = j
	aB = az
W:
	*(*uint8)(unsafe.Add(a, uint32(ap)+4)) = uint8(aB)
	*(*int32)(unsafe.Add(a, uint32(ap))) = aA
	aE = ao
	goto z
T:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
N:
	as = l0 + 60
	L = as
	v = as
	goto e
O:
	av = *(*int32)(unsafe.Add(a, uint32(e)))
	if av != 0 {
		e = av
		goto d
	}
	L = e
	v = e
	goto e
P:
	aA = e
	aB = 0
	goto W
Q:
	m.StepsLeft = b - 1
	bp = Fn2612(m, w, 24)
	a = m.M
	b = m.StepsLeft
	Q = bp
	goto S
U:
	*(*int32)(unsafe.Add(a, uint32(n))) = ax
	bv = *(*int32)(unsafe.Add(a, uint32(v)))
	ay = bv
	goto V
x:
	aD = int32(uint32(u) >> (uint(aC) % 32))
	goto y
n:
	aF = 1024
	if uint32(R) < uint32(aF) {
		h = aF
		goto g
	}
	if uint32(R) <= 1048576 {
		h = int32(1) << (uint(0-base.I32_clz(i+11)) % 32)
		goto g
	}
	h = (i + 1048587) & -1048576
g:
	bA = m.G0
	S = bA - 32
	m.G0 = S
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	T = *(*int32)(unsafe.Add(a, uint32(c)+4))
	z = y - T
	if uint32(z) < uint32(h) {
		goto X
	}
	if uint32(z) <= uint32(h) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = h + T
b:
	m.G0 = S + 32
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aP = bC
	aQ = bD
	goto o
Y:
	m.StepsLeft = b - 1
	Fn160(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
X:
	o = h - z
	aG = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if uint32(o) <= uint32(aG-y) {
		goto Z
	}
	if h < 0 {
		goto Y
	}
	aH = aG - T
	aI = aH << 1
	if uint32(h) < uint32(aI) {
		goto aa
	}
	aJ = h
ab:
	if 1073741823 <= uint32(aH) {
		goto ac
	}
	aK = aJ
ad:
	m.StepsLeft = b - 1
	A = Fn3894(m, S+12, aK, z, l0+48)
	a = m.M
	b = m.StepsLeft
	aL = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if o != 0 {
		goto ae
	}
af:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = aL + o
	bB = *(*int32)(unsafe.Add(a, uint32(A)+4))
	U = *(*int32)(unsafe.Add(a, uint32(c)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(c)+8))
	aN = bB + (U - aM)
	aO = aM - U
	if aO != 0 {
		goto ag
	}
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aN
	bY = *(*int64)(unsafe.Add(a, uint32(A)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = bY
	goto b
Z:
	if o != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = y + o
	goto b
ai:
	base.MemoryFill(m, y, int32(0), o)
	goto aj
aa:
	aJ = aI
	goto ab
ac:
	aK = 2147483647
	goto ad
ae:
	base.MemoryFill(m, aL, int32(0), o)
	goto af
ag:
	base.MemoryCopy(m, aN, U, aO)
	goto ah
p:
	aS = int32(uint32(B) >> 1)
	*(*int32)(unsafe.Add(a, uint32(d))) = aS
	aT = d + 8
	p = l0 + 56
	aU = d + 4
	aV = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if aV == 0 {
		goto ak
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aU)))
	f = aV
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aY = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if aX < aY {
		goto al
	}
	if aX <= aY {
		goto am
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a0 != 0 {
		f = a0
		goto h
	}
	V = f
	C = f + 4
i:
	bJ = *(*int32)(unsafe.Add(a, uint32(p)+8))
	D = *(*int32)(unsafe.Add(a, uint32(bJ)))
	bK = *(*int32)(unsafe.Add(a, uint32(D)+32))
	if uint32(bK) <= 23 {
		goto an
	}
	E = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if E == 0 {
		goto j
	}
	W = *(*int32)(unsafe.Add(a, uint32(E)+4))
	X = (0-W)&7 + W
	Y = X + 24
	bM = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if base.B2i32(uint32(bM) < uint32(Y))|base.B2i32(uint32(Y) < uint32(W)) != 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = Y
	if X != 0 {
		k = X
		goto ao
	}
j:
	m.StepsLeft = b - 1
	bN = Fn2611(m, D, 24)
	a = m.M
	b = m.StepsLeft
	Z = bN
ap:
	if Z == 0 {
		goto aq
	}
	k = Z
ao:
	bO = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = bO
	bP = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = V
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = bP
	*(*int32)(unsafe.Add(a, uint32(C))) = k
	bQ = *(*int32)(unsafe.Add(a, uint32(p)))
	a1 = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if a1 != 0 {
		goto ar
	}
	a2 = k
as:
	bS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	m.StepsLeft = b - 1
	Fn3977(m, bS, a2)
	a = m.M
	b = m.StepsLeft
	bT = *(*int32)(unsafe.Add(a, uint32(p)+12))
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = bT + a3
	a4 = k
	a5 = a3
at:
	*(*uint8)(unsafe.Add(a, uint32(aT)+4)) = uint8(a5)
	*(*int32)(unsafe.Add(a, uint32(aT))) = a4
	a8 = aS
	goto s
aq:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ak:
	aW = l0 + 60
	V = aW
	C = aW
	goto i
al:
	aZ = *(*int32)(unsafe.Add(a, uint32(f)))
	if aZ != 0 {
		f = aZ
		goto h
	}
	V = f
	C = f
	goto i
am:
	a4 = f
	a5 = 0
	goto at
an:
	m.StepsLeft = b - 1
	bL = Fn2612(m, D, 24)
	a = m.M
	b = m.StepsLeft
	Z = bL
	goto ap
ar:
	*(*int32)(unsafe.Add(a, uint32(p))) = a1
	bR = *(*int32)(unsafe.Add(a, uint32(C)))
	a2 = bR
	goto as
q:
	a7 = int32(uint32(B) >> (uint(a6) % 32))
	goto r
}
