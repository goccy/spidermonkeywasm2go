//go:build !arm64 && !amd64

package p43

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p42"
	"sync/atomic"
	"unsafe"
)

func Fn24(m *base.Module, l0 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	var b int32
	m.StepsLeft = a - 1
	b = Fn1061(m, l0)
	a = m.StepsLeft
	m.StepsLeft = a
	return b
}
func Fn1148(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bg, h5, c, cP, cQ, h6, cR, cS, cT, bh, h7, ac, bi, cU, cV, cW int32
	var cX, bj, cY, bk, cZ, c0, h8, bl, c1, h9, c2, ia, ib, F, bm, T int32
	var aI, h, c3, c4, aJ, c5, w, c6, ic, id, c7, bn, c8, ie, ig, ih int32
	var bo, ii, ij, ik, c9, bp, da, il, im, in, db, dc, io, dd, aK, de int32
	var ip, df, t, G, H, x, dg, bq, y, ad, iq, u, aL, ir, dh, di int32
	var br, is, dj, bs, it, dk, dl, bt, iu, dm, bu, U, V, iv, bv, iw int32
	var aM, ix, dn, iy, iz, do, iA, dp, iB, iC, dq, I, z, aN, bw, iD int32
	var iE, aO, aP, dr, iF, iG, iH, ds, bx, ae, dt, by, iI, bz, J, K int32
	var iJ, iK, du, dv, iL, bA, j, iM, dw, iN, dx, bB, iO, af, aQ, iP int32
	var bC, iQ, iR, iS, iT, iU, iV, iW, iX, iY, dy, iZ, i0, i1, i2, dz int32
	var i3, i4, bD, bE, i5, i6, i7, i8, i9, ag, bF, aR, bG, dA, dB, ja int32
	var jb, dC, jc, W, bH, jd, dD, je, bI, dE, jf, jg, jh, dF, ji, dG int32
	var dH, dI, bJ, dJ, X, bK, bL, jj, f, d, jk, jl, dK, bM, jm, jn int32
	var jo, dL, jp, jq, bN, jr, dM, dN, dO, dP, js, jt, bO, ju, dQ, dR int32
	var dS, dT, jv, jw, bP, jx, dU, dV, dW, bQ, jy, dX, dY, dZ, d0, jz int32
	var jA, aS, jB, d1, d2, d3, jC, d4, d5, d6, d7, jD, jE, bR, jF, d8 int32
	var d9, ea, aT, jG, eb, ec, ed, jH, ee, ef, eg, eh, jI, jJ, ah, jK int32
	var ei, ej, ek, jL, el, em, en, jM, eo, ep, eq, er, jN, jO, p, es int32
	var jP, jQ, jR, jS, et, eu, ai, bS, jT, A, jU, aU, ev, jV, jW, jX int32
	var ew, jY, ex, jZ, ey, j0, ez, eA, eB, eC, j1, j2, eD, eE, eF, bT int32
	var j3, j4, j5, eG, j6, eH, j7, j8, j9, ka, kb, eI, kc, kd, ke, B int32
	var kf, eJ, kg, kh, eK, eL, ki, kj, Y, aV, kk, eM, eN, eO, kl, eP int32
	var km, eQ, kn, ko, kp, eR, kq, kr, eS, aj, eT, ks, kt, ku, Z, kv int32
	var L, ak, kw, N, aW, kx, eU, bU, eV, ky, eW, eX, kz, eY, bV, eZ int32
	var kA, e0, e1, C, e2, kB, e3, e4, kC, kD, e5, kE, kF, kG, al, e6 int32
	var e7, am, kH, kI, e8, i, O, aX, aY, kJ, kK, kL, e9, kM, fa, aZ int32
	var fb, fc, fd, fe, kN, ff, fg, P, an, fh, bW, ao, bX, bY, fi, a0 int32
	var ap, fj, bZ, b0, fk, fl, fm, fn, b1, fo, b2, a1, b3, aq, fp, fq int32
	var fr, fs, ft, ar, fu, fv, fw, fx, fy, fz, fA, as, b4, a2, b5, v int32
	var b6, b7, b8, at, fB, fC, b9, ca, fD, kO, cb, fE, fF, cc, fG, fH int32
	var fI, cd, ce, fJ, kP, au, a3, av, a4, cf, a5, fK, fL, fM, fN, fO int32
	var cg, fP, kQ, fQ, fR, fS, fT, fU, fV, fW, fX, ch, ci, fY, kR, cj int32
	var fZ, f0, f1, f2, ck, f3, cl, kS, f4, f5, f6, f7, f8, f9, q, r int32
	var kT, ga, kU, gb, kV, gc, kW, gd, kX, ge, kY, gf, kZ, gg, k0, gh int32
	var gi, gj, cm, Q, gk, cn, a6, gl, k1, g, k2, gm, k3, k, e, k4 int32
	var k5, gn, co, k6, k7, k8, gp, k9, la, cp, lb, gq, gr, gs, gt, lc int32
	var ld, cq, le, gu, gv, gw, gx, lf, lg, cr, lh, gy, gz, gA, cs, li int32
	var gB, gC, gD, gE, lj, lk, a7, ll, gF, gG, gH, lm, gI, gJ, gK, gL int32
	var ln, lo, ct, lp, gM, gN, gO, a8, lq, gP, gQ, gR, lr, gS, gT, gU int32
	var gV, ls, lt, aw, lu, gW, gX, gY, lv, gZ, g0, g1, lw, g2, g3, g4 int32
	var g5, lx, ly, s, cu, lz, lA, lB, a9, lC, lD, lE, lF, lG, g6, g7 int32
	var ax, cv, lH, D, lI, ba, g8, lJ, lK, lL, g9, lM, ha, lN, hb, lO int32
	var hc, hd, he, hf, lP, lQ, hg, hh, hi, cw, lR, lS, lT, hj, lU, hk int32
	var lV, lW, lX, lY, lZ, hl, l4, l5, l6, E, l7, hm, l8, l9, ma, hn int32
	var ho, mb, bb, mc, md, bc, me, hp, ay, az, aA, hq, l, R, n, mf int32
	var hr, aB, mg, hs, mh, ht, cx, mi, aC, bd, mj, cy, mk, ml, mm, mn int32
	var mo, mp, mq, mr, ms, hu, mt, hv, mu, mv, mw, hw, mx, my, cz, cA int32
	var mz, mA, aD, cB, be, cC, hx, hy, mB, mC, hz, mD, aa, cD, mE, hA int32
	var mF, cE, hB, mG, mH, mI, hC, mJ, hD, hE, hF, mK, mL, mM, mN, hG int32
	var mO, mP, mQ, hH, mR, mS, mT, mU, mV, mW, mX, hI, o, hJ, hK, mY int32
	var hL, cF, hM, cG, mZ, m0, aE, cH, bf, cI, hN, hO, m1, m2, hP, m3 int32
	var ab, cJ, m4, hQ, m5, cK, hR, m6, m7, m8, hS, m9, hT, hU, hV, na int32
	var nb, hW, hX, nc, aF, S, cL, cM int32
	var aG, nd, aH, hY, cN, cO, hZ, h0, h1, h2 int64
	var h3, ne, h4 float64
	_, _, _, _ = je, mg, mF, m5
	bg = 0
	h5 = m.G0
	c = h5 - 176
	m.G0 = c
	cP = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if cP&64 == bg {
		goto P
	}
	aG = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	if aG&-4294967296 == -541165879296 {
		goto Q
	}
	bh = l2 + 16
	if 18446743528248705024 <= uint64(aG) {
		goto R
	}
	aH = aG
S:
	ac = base.I32_wrap_i64(int64(uint64(aH)>>52)) & 2047
	if base.B2i32(uint32(ac) < 1023)|base.B2i32(1106 < uint32(ac)) == 0 {
		goto T
	}
	bk = bg
U:
	cN = *(*int64)(unsafe.Add(a, uint32(bh)))
	if 18446743536838639615 < uint64(cN) {
		goto V
	}
	cZ = base.I32_wrap_i64(cN)
	c0 = bk
	cO = cN
W:
	if uint64(cO) < 18446743528248705024 {
		goto X
	}
	h3 = base.F64_convert_i32_s(cZ)
Y:
	bl = c0
	h4 = h3
Z:
	if base.F64_ne(h4, base.F64_convert_i32_u(bl)) != 0 {
		goto aa
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	h9 = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	c2 = h9 - 16
	ia = *(*int32)(unsafe.Add(a, uint32(c2)+12))
	ib = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	F = ia
	bm = c2
	T = c1
	aI = ib
	h = bl
ab:
	c3 = 3
	c4 = 12
	if base.B2i32(aI&c3 == c3)|base.B2i32(aI&c4 == c4) == 0 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 64
	aF = c
n:
	cL = aF
	cM = 1
y:
	m.G0 = cL + 176
	m.StepsLeft = b
	return cM
c:
	cL = S
	cM = 0
	goto y
P:
	cQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	h6 = *(*int32)(unsafe.Add(a, uint32(cQ)+12))
	cR = h6 - 16
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+12))
	F = cS
	bm = cR
	T = cQ
	aI = cP
	h = cS
	goto ab
V:
	m.StepsLeft = b - 1
	h8 = Fn1672(m, l0, bh, c+88)
	a = m.M
	b = m.StepsLeft
	if h8 == 0 {
		S = c
		goto c
	}
	ne = *(*float64)(unsafe.Add(a, uint32(c)+88))
	bl = bk
	h4 = ne
	goto Z
Q:
	cT = base.I32_wrap_i64(aG)
	cZ = cT
	c0 = cT
	cO = aG
	goto W
R:
	m.StepsLeft = b - 1
	h7 = Fn1672(m, l0, bh, c+88)
	a = m.M
	b = m.StepsLeft
	if h7 == 0 {
		S = c
		goto c
	}
	nd = *(*int64)(unsafe.Add(a, uint32(c)+88))
	aH = nd
	goto S
T:
	bi = (ac - 1023) & 65535
	cU = 52
	if 1076 <= uint32(ac) {
		goto ae
	}
	hY = int64(uint64(aH) >> (uint(base.I64_extend_i32_u(cU-bi)) % 64))
af:
	cV = base.I32_wrap_i64(hY)
	cW = 1
	cX = cW << (uint(bi) % 32)
	if uint32(ac) < 1055 {
		goto ag
	}
	bj = cV
ah:
	if aH < 0 {
		goto ai
	}
	cY = bj
aj:
	bk = cY
	goto U
ae:
	hY = aH << (uint(base.I64_extend_i32_u(bi-cU)) % 64)
	goto af
ag:
	bj = int32(int64(cV&(cX-cW)) + int64(cX))
	goto ah
ai:
	cY = 0 - bj
	goto aj
X:
	h3 = base.F64_reinterpret_i64(cO)
	goto Y
aa:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 33, 0, 1)
	a = m.M
	b = m.StepsLeft
	S = c
	goto c
ak:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
al:
	w = 1
	if uint32(F) <= uint32(h) {
		l = h
		R = w
		goto d
	}
	if aJ&256 == 0 {
		goto z
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(T)))
	ic = *(*int32)(unsafe.Add(a, uint32(c6)))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+4))
	c7 = *(*int32)(unsafe.Add(a, uint32(id)))
	bn = *(*int32)(unsafe.Add(a, uint32(c7)+96))
	c8 = c7 + 92
	if bn == c8 {
		goto z
	}
	ie = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if aJ&32|base.B2i32(ie != c8) != 0 {
		goto h
	}
	ig = *(*int32)(unsafe.Add(a, uint32(bn)+8))
	if ig != T {
		bo = c6
		goto A
	}
h:
	if uint32(F-h) <= 16777215 {
		goto am
	}
	Y = 0
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+68)) = 4
	aV = l0 | 1
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = aV
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	eM = c + 8
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = eM
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aV
	eN = c + 32
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = eN
	eO = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = eO
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25358704
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = kk
	kl = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = Y
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 27
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aV
	eP = 25361960
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eP
	*(*int64)(unsafe.Add(a, uint32(c)+104)) = 103079215104
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = c + 16
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = eM
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = eO
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+163)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = kl
	km = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eQ = c + 88
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eQ
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = km
	m.StepsLeft = b - 1
	kn = Fn6680(m, eQ, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = eP
	ko = *(*int32)(unsafe.Add(a, uint32(c)+116))
	kp = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kp
	eR = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if eR != 0 {
		goto an
	}
ao:
	kq = *(*int32)(unsafe.Add(a, uint32(c)+88))
	kr = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(kq))) = kr
	if kn == 0 {
		am = Y
		goto o
	}
	eS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if eS == 0 {
		goto ap
	}
	aj = 0
	eT = eS
aq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ks = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if ks != 0 {
		goto ar
	}
	Z = eT
as:
	if uint32(Z) <= uint32(aj) {
		goto at
	}
	kv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	L = *(*int32)(unsafe.Add(a, uint32(kv+aj<<2)))
	if L&1 != 0 {
		goto au
	}
	if L&6 != 0 {
		al = Z
		goto t
	}
	ak = *(*int32)(unsafe.Add(a, uint32(L)))
	if ak&512 == 0 {
		al = Z
		goto t
	}
	if ak&2048 != 0 {
		goto av
	}
	kw = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if ak&64 != 0 {
		goto aw
	}
	N = kw
ax:
	aW = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if ak&1024 != 0 {
		goto ay
	}
	kz = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	eY = (kz + 208) & 255
	if uint32(aW) < 2 {
		C = eY
		goto i
	}
	bV = N + 2
	eZ = eY
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kA = int32(*(*uint16)(unsafe.Add(a, uint32(bV))))
	e0 = eZ*10 + (kA+208)&255
	e1 = bV + 2
	if uint32(e1) < uint32(N+aW<<1) {
		bV = e1
		eZ = e0
		goto az
	}
	C = e0
i:
	if base.B2i32(uint32(C) < uint32(h))|base.B2i32(uint32(F) <= uint32(C)) != 0 {
		al = Z
		goto t
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	kB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if e2 == kB {
		goto aA
	}
	e5 = e2
aB:
	kE = *(*int32)(unsafe.Add(a, uint32(c)+68))
	*(*int32)(unsafe.Add(a, uint32(kE+e5<<2))) = C
	kF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = kF + 1
	kG = *(*int32)(unsafe.Add(a, uint32(c)+24))
	al = kG
t:
	e6 = 1
	e7 = aj + e6
	if uint32(e7) < uint32(al) {
		aj = e7
		eT = al
		goto aq
	}
	am = e6
o:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 25358724
	kH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	kI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(kH))) = kI
	e8 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if eN != e8 {
		goto aC
	}
aD:
	if am == 0 {
		goto u
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+92)) = 4
	O = c + 88
	aX = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if uint32(aX) < uint32(i) {
		goto aE
	}
	ff = i
aF:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = ff
	fg = 1
aG:
	if fg == 0 {
		goto aH
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+68))
	an = *(*int32)(unsafe.Add(a, uint32(c)+92))
	fh = 0
	if uint32(i) < 2 {
		goto v
	}
	bW = P
	ao = fh
	bX = fh
	bY = -1
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = ao + 1
	a0 = ao + 3
	if uint32(i) < uint32(a0) {
		goto aJ
	}
	ap = a0
aK:
	if fi == ap {
		goto B
	}
	fj = bX * -3
	if (fj-ap)&1 == 0 {
		goto aL
	}
	b1 = fi
aM:
	if ap == 2-fj {
		goto B
	}
	fo = b1 << 2
	b2 = P + fo
	a1 = b1
	b3 = fo + (P - 4)
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aq = b3
	fp = ao
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = aq + 4
	fr = *(*int32)(unsafe.Add(a, uint32(fq)))
	fs = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(fs) < uint32(fr) {
		goto aP
	}
aQ:
	ar = b2
	fu = bY
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fv = ar + 4
	fw = *(*int32)(unsafe.Add(a, uint32(fv)))
	fx = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(fx) < uint32(fw) {
		goto aS
	}
aT:
	fz = 8
	fA = a1 + 2
	if fA != ap {
		b2 = b2 + fz
		a1 = fA
		b3 = b3 + fz
		goto aN
	}
B:
	if uint32(a0) < uint32(i) {
		bW = bW + 12
		ao = a0
		bX = bX + 1
		bY = bY + 3
		goto aI
	}
	if 4 <= uint32(i) {
		goto aU
	}
	f1 = P
aV:
	if f1 != an {
		goto v
	}
	f2 = i & 7
	if f2 == 0 {
		goto aW
	}
	ck = an
	f3 = f2
	cl = P
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kS = *(*int32)(unsafe.Add(a, uint32(ck)))
	*(*int32)(unsafe.Add(a, uint32(cl))) = kS
	f4 = 4
	f5 = cl + f4
	f6 = ck + f4
	f7 = f3 - 1
	if f7 != 0 {
		ck = f6
		f3 = f7
		cl = f5
		goto aX
	}
	f8 = f6
	f9 = f5
aY:
	if uint32((i-1)&1073741823) < 7 {
		goto v
	}
	q = f8
	r = f9
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kT = *(*int32)(unsafe.Add(a, uint32(q)))
	*(*int32)(unsafe.Add(a, uint32(r))) = kT
	ga = 4
	kU = *(*int32)(unsafe.Add(a, uint32(q+ga)))
	*(*int32)(unsafe.Add(a, uint32(r+ga))) = kU
	gb = 8
	kV = *(*int32)(unsafe.Add(a, uint32(q+gb)))
	*(*int32)(unsafe.Add(a, uint32(r+gb))) = kV
	gc = 12
	kW = *(*int32)(unsafe.Add(a, uint32(q+gc)))
	*(*int32)(unsafe.Add(a, uint32(r+gc))) = kW
	gd = 16
	kX = *(*int32)(unsafe.Add(a, uint32(q+gd)))
	*(*int32)(unsafe.Add(a, uint32(r+gd))) = kX
	ge = 20
	kY = *(*int32)(unsafe.Add(a, uint32(q+ge)))
	*(*int32)(unsafe.Add(a, uint32(r+ge))) = kY
	gf = 24
	kZ = *(*int32)(unsafe.Add(a, uint32(q+gf)))
	*(*int32)(unsafe.Add(a, uint32(r+gf))) = kZ
	gg = 28
	k0 = *(*int32)(unsafe.Add(a, uint32(q+gg)))
	*(*int32)(unsafe.Add(a, uint32(r+gg))) = k0
	gh = 32
	gi = q + gh
	if gi != an+i<<2 {
		q = gi
		r = r + gh
		goto aZ
	}
v:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if gj != 4 {
		goto a0
	}
a1:
	if i == 0 {
		ay = h
		az = w
		aA = 1
		goto j
	}
	cm = l0 + 48
	Q = c + 96
	gk = 0
	cn = gk
	a6 = gk
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gl = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if uint32(a6) < uint32(gl) {
		goto a3
	}
	lB = m.G0
	a9 = lB - 16
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = gl
	*(*int32)(unsafe.Add(a, uint32(a9))) = a6
	m.StepsLeft = b - 1
	lC = Fn10873(m, 8584077, a9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = lC
	base.Wasm_trap_unreachable()
	for {
	}
a4:
	if F == h {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 65
	aF = c
	goto n
ac:
	aJ = *(*int32)(unsafe.Add(a, uint32(bm)))
	if aJ&2 == 0 {
		goto al
	}
	c5 = 48
	if aI&c5 != c5 {
		goto a4
	}
	goto ad
a5:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	aF = c
	goto n
d:
	n = *(*int32)(unsafe.Add(a, uint32(l1)))
	mf = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hr = mf - 16
	aB = *(*int32)(unsafe.Add(a, uint32(hr)+4))
	mg = base.B2i32(uint32(l) < uint32(aB))
	if uint32(l) < uint32(aB) {
		goto a6
	}
	hs = aB
a7:
	if uint32(l) < uint32(aB) {
		goto a8
	}
	hv = hr
a9:
	*(*int32)(unsafe.Add(a, uint32(hv)+4)) = hs
	mu = *(*int32)(unsafe.Add(a, uint32(n)))
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(mu)+8)))
	if mv&2 == 0 {
		goto C
	}
	mw = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hw = mw - 16
	mx = *(*int32)(unsafe.Add(a, uint32(hw)))
	if 2097152 <= uint32(mx) {
		goto ba
	}
	cz = hw
bb:
	cA = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	mz = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if cA == mz {
		goto C
	}
	mA = m.G0
	aD = mA - 16
	m.G0 = aD
	cB = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if base.B2i32(cB == 25516576)|base.B2i32(cB == 25516600) != 0 {
		goto p
	}
	be = cB - 16
	cC = *(*int32)(unsafe.Add(a, uint32(be)))
	if cC&1 != 0 {
		goto p
	}
	if uint32(cC) < 2097152 {
		goto bc
	}
	hx = *(*int32)(unsafe.Add(a, uint32(be)+8))
	hy = int32(uint32(cC) >> 21)
	mB = base.I32_div_u_s(hx+hy+2, int32(3))
	if uint32(mB) <= uint32(hx) {
		aa = hy
		cD = be
		goto D
	}
	m.StepsLeft = b - 1
	Fn6982(m, n)
	a = m.M
	b = m.StepsLeft
	mC = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hz = mC - 16
	mD = *(*int32)(unsafe.Add(a, uint32(hz)))
	aa = int32(uint32(mD) >> 21)
	cD = hz
D:
	mE = *(*int32)(unsafe.Add(a, uint32(cD)+8))
	hA = 0
	*(*int32)(unsafe.Add(a, uint32(aD)+12)) = hA
	m.StepsLeft = b - 1
	mF = Fn6990(m, l0, cA+aa, hA, aD+12)
	a = m.M
	b = m.StepsLeft
	cE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	hB = aa + mE + 2
	if cE == hB {
		goto p
	}
	mG = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	mI = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hC = mI - 16
	mJ = *(*int32)(unsafe.Add(a, uint32(hC)))
	hD = 3
	m.StepsLeft = b - 1
	hE = Fn3686(m, mG, mH, n, hC-int32(uint32(mJ)>>18)&16376, hB<<(uint(hD)%32), cE<<(uint(hD)%32))
	a = m.M
	b = m.StepsLeft
	if hE == 0 {
		goto bd
	}
	hF = hE + aa<<3
	*(*int32)(unsafe.Add(a, uint32(hF+8))) = cE - aa - 2
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = hF + 16
p:
	m.G0 = aD + 16
	mK = *(*int32)(unsafe.Add(a, uint32(n)+12))
	*(*int32)(unsafe.Add(a, uint32(mK-8))) = cA
C:
	mL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if l < 0 {
		goto be
	}
bf:
	mN = *(*int32)(unsafe.Add(a, uint32(mL)+12))
	*(*int32)(unsafe.Add(a, uint32(mN-4))) = l
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	if hG&48 == 16 {
		goto bg
	}
	hI = hG
bh:
	if hI&48 == 16 {
		goto bi
	}
bj:
	if R == 0 {
		goto bk
	}
	*(*int32)(unsafe.Add(a, uint32(l3))) = 0
	aF = c
	goto n
j:
	hq = *(*int32)(unsafe.Add(a, uint32(c)+68))
	if hq != 4 {
		goto bl
	}
bm:
	if aA == 0 {
		S = c
		goto c
	}
	l = ay
	R = az
	goto d
E:
	ay = h
	az = w
	aA = 0
	goto j
u:
	ay = h
	az = w
	aA = 0
	goto j
aH:
	hp = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if hp == 4 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, hp)
	a = m.M
	b = m.StepsLeft
	goto u
bn:
	md = m.G0
	bc = md - 16
	m.G0 = bc
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(bc))) = ae
	m.StepsLeft = b - 1
	me = Fn10873(m, 8584077, bc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = me
	base.Wasm_trap_unreachable()
	for {
	}
A:
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(bo)+8)))
	if ii&4 != 0 {
		goto bo
	}
	bA = bm
	j = T
bp:
	iM = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	dw = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if uint32(dw) <= uint32(h) {
		goto w
	}
	iN = m.G1
	dx = dw
	bB = h << 3
bq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	hZ = *(*int64)(unsafe.Add(a, uint32(iO+bB)))
	if uint64(hZ) < 18446743571198377984 {
		goto k
	}
	af = base.I32_wrap_i64(hZ)
	aQ = af & -1048576
	iP = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if iP != 0 {
		goto k
	}
	bC = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	iQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bC)+8))))
	if iQ == 0 {
		goto k
	}
	iR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aQ+int32(uint32(af)>>6)&16380-192)))))
	if int32(uint32(iR)>>(uint(int32(uint32(af)>>3))%32))&1 != 0 {
		goto k
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(bC)+16)))
	if iS == 1 {
		goto br
	}
bs:
	iW = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(af&-4096)+4)))
	iY = *(*int32)(unsafe.Add(a, uint32(iX<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, iW, af, iY)
	a = m.M
	b = m.StepsLeft
k:
	dy = dx - 1
	if h != dy {
		dx = dy
		bB = bB + 8
		goto bq
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(iZ-12))) = h
	i0 = *(*int32)(unsafe.Add(a, uint32(j)))
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(i0)+8)))
	if i1&2 == 0 {
		goto w
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dz = i2 - 16
	i3 = *(*int32)(unsafe.Add(a, uint32(dz)))
	if 2097152 <= uint32(i3) {
		goto bt
	}
	bD = dz
bu:
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	i5 = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if bE != i5 {
		goto bv
	}
w:
	if uint32(iM) <= uint32(h) {
		l = h
		R = w
		goto d
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(j)))
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+8)))
	if i8&2 != 0 {
		l = h
		R = w
		goto d
	}
	i9 = m.G0
	ag = i9 - 16
	m.G0 = ag
	bF = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if base.B2i32(bF == 25516576)|base.B2i32(bF == 25516600) != 0 {
		goto q
	}
	aR = bF - 16
	bG = *(*int32)(unsafe.Add(a, uint32(aR)))
	if bG&1 != 0 {
		goto q
	}
	if uint32(bG) < 2097152 {
		goto bw
	}
	dA = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	dB = int32(uint32(bG) >> 21)
	ja = base.I32_div_u_s(dA+dB+2, int32(3))
	if uint32(ja) <= uint32(dA) {
		W = dB
		bH = aR
		goto F
	}
	m.StepsLeft = b - 1
	Fn6982(m, j)
	a = m.M
	b = m.StepsLeft
	jb = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dC = jb - 16
	jc = *(*int32)(unsafe.Add(a, uint32(dC)))
	W = int32(uint32(jc) >> 21)
	bH = dC
F:
	jd = *(*int32)(unsafe.Add(a, uint32(bH)+8))
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(ag)+12)) = dD
	m.StepsLeft = b - 1
	je = Fn6990(m, l0, h+W, dD, ag+12)
	a = m.M
	b = m.StepsLeft
	bI = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	dE = W + jd + 2
	if bI == dE {
		goto q
	}
	jf = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	jh = *(*int32)(unsafe.Add(a, uint32(j)+12))
	dF = jh - 16
	ji = *(*int32)(unsafe.Add(a, uint32(dF)))
	dG = 3
	m.StepsLeft = b - 1
	dH = Fn3686(m, jf, jg, j, dF-int32(uint32(ji)>>18)&16376, dE<<(uint(dG)%32), bI<<(uint(dG)%32))
	a = m.M
	b = m.StepsLeft
	if dH == 0 {
		goto bx
	}
	dI = dH + W<<3
	*(*int32)(unsafe.Add(a, uint32(dI+8))) = bI - W - 2
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = dI + 16
q:
	m.G0 = ag + 16
	l = h
	R = w
	goto d
z:
	if aJ&32 != 0 {
		goto h
	}
	ih = *(*int32)(unsafe.Add(a, uint32(T)))
	bo = ih
	goto A
by:
	if J&1 == 0 {
		S = c
		goto c
	}
	goto h
bo:
	ij = *(*int32)(unsafe.Add(a, uint32(bo)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)+4))
	c9 = *(*int32)(unsafe.Add(a, uint32(ik)))
	bp = *(*int32)(unsafe.Add(a, uint32(c9)+96))
	da = c9 + 92
	if bp != da {
		goto bz
	}
bA:
	in = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25358704
	*(*int64)(unsafe.Add(a, uint32(c)+108)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = in
	db = 1
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = l0 | db
	dc = c + 116
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = dc
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l0 + 56
	io = *(*int32)(unsafe.Add(a, uint32(l1)))
	dd = *(*int32)(unsafe.Add(a, uint32(io)))
	aK = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	de = aK & 15
	if de == 0 {
		J = aK
		K = db
		goto g
	}
	ip = *(*int32)(unsafe.Add(a, uint32(dd)+16))
	df = 48
	t = ip
	G = de
	H = aK
	x = bg
x:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dg = 1
	bq = G - dg
	y = *(*int32)(unsafe.Add(a, uint32(t+G<<2)))
	if y&dg != 0 {
		goto bB
	}
	if y&6 != 0 {
		I = H
		z = x
		goto r
	}
	ad = *(*int32)(unsafe.Add(a, uint32(y)))
	if ad&512 == 0 {
		I = H
		z = x
		goto r
	}
	if ad&2048 != 0 {
		goto bC
	}
	iq = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if ad&64 != 0 {
		goto bD
	}
	u = iq
bE:
	aL = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if ad&1024 != 0 {
		goto bF
	}
	it = int32(*(*uint16)(unsafe.Add(a, uint32(u))))
	dk = (it + 208) & 255
	if uint32(aL) < 2 {
		U = dk
		V = u
		goto l
	}
	dl = dk
	bt = u + 2
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iu = int32(*(*uint16)(unsafe.Add(a, uint32(bt))))
	dm = dl*10 + (iu+208)&255
	bu = bt + 2
	if uint32(bu) < uint32(u+aL<<1) {
		dl = dm
		bt = bu
		goto bG
	}
	U = dm
	V = bu
l:
	if uint32(U) < uint32(h) {
		I = V
		z = x
		goto r
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if iv&8 == 0 {
		goto bH
	}
	aM = 1
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(t+bq<<(uint(aM)%32))+36)))
	if ix&aM != 0 {
		dn = aM
		goto G
	}
	J = aM
	K = 0
g:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25358724
	iJ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	iK = *(*int32)(unsafe.Add(a, uint32(c)+96))
	*(*int32)(unsafe.Add(a, uint32(iJ))) = iK
	du = *(*int32)(unsafe.Add(a, uint32(c)+104))
	if dc != du {
		goto bI
	}
bJ:
	if K == 0 {
		goto by
	}
	dv = *(*int32)(unsafe.Add(a, uint32(l1)))
	iL = *(*int32)(unsafe.Add(a, uint32(dv)+12))
	bA = iL - 16
	j = dv
	goto bp
bz:
	il = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	if il != da {
		goto h
	}
	im = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if im == T {
		goto h
	}
	goto bA
bK:
	if z == 0 {
		goto bL
	}
	ds = 0
	bx = ds
	ae = ds
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dt = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if uint32(dt) <= uint32(ae) {
		goto bn
	}
	by = 0
	iI = *(*int32)(unsafe.Add(a, uint32(c)+104))
	m.StepsLeft = b - 1
	bz = Fn5900(m, l0, l1, iI+bx)
	a = m.M
	b = m.StepsLeft
	if bz == by {
		J = by
		K = bz
		goto g
	}
	if z-1 != ae {
		bx = bx + 4
		ae = ae + 1
		goto bM
	}
	J = by
	K = bz
	goto g
r:
	if base.B2i32(aK&df != df) == 0 {
		goto bN
	}
	if G != 1 {
		G = bq
		H = I
		x = z
		goto x
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if iG&16 == 0 {
		goto H
	}
	iH = *(*int32)(unsafe.Add(a, uint32(t)+36))
	t = iH
	G = 8
	H = I
	x = z
	goto x
bB:
	U = int32(uint32(y) >> 1)
	V = H
	goto l
bC:
	U = int32(uint32(ad) >> 16)
	V = H
	goto l
bD:
	u = y + 8
	goto bE
bF:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	dh = (ir - 48) & 255
	if uint32(aL) < 2 {
		U = dh
		V = u
		goto l
	}
	di = dh
	br = u + 1
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	is = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	dj = di*10 + (is-48)&255
	bs = br + 1
	if uint32(bs) < uint32(u+aL) {
		di = dj
		br = bs
		goto bO
	}
	U = dj
	V = bs
	goto l
G:
	iy = *(*int32)(unsafe.Add(a, uint32(c)+112))
	if iy == x {
		goto bP
	}
	dp = x
bQ:
	iB = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(iB+dp<<2))) = y
	iC = *(*int32)(unsafe.Add(a, uint32(c)+108))
	dq = iC + 1
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = dq
	I = dn
	z = dq
	goto r
bH:
	bv = 1
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(t+bq<<2)+44)))
	if iw&bv != 0 {
		dn = bv
		goto G
	}
	J = bv
	K = 0
	goto g
bP:
	m.StepsLeft = b - 1
	iz = Fn1084(m, c+100, 1)
	a = m.M
	b = m.StepsLeft
	if iz != 0 {
		iA = *(*int32)(unsafe.Add(a, uint32(c)+108))
		dp = iA
		goto bQ
	}
	do = 0
	J = do
	K = do
	goto g
H:
	goto bK
bN:
	aN = t
	bw = G
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bw) <= 1 {
		goto bS
	}
	aO = aN
	aP = bw - 1
bT:
	dr = 2
	iF = *(*int32)(unsafe.Add(a, uint32(aP<<(uint(dr)%32)+aO)))
	if iF == dr {
		aN = aO
		bw = aP
		goto bR
	}
	t = aO
	G = aP
	H = I
	x = z
	goto x
bS:
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	if iD&16 == 0 {
		goto H
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aN)+36))
	aO = iE
	aP = 8
	goto bT
bL:
	J = I
	K = 1
	goto g
bI:
	m.StepsLeft = b - 1
	Fn1062(m, du)
	a = m.M
	b = m.StepsLeft
	goto bJ
br:
	iT = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	iU = *(*int32)(unsafe.Add(a, uint32(iT)+68))
	iV = *(*int32)(unsafe.Add(a, uint32(iN+172)))
	if iU != iV {
		goto k
	}
	goto bs
bt:
	m.StepsLeft = b - 1
	Fn6982(m, j)
	a = m.M
	b = m.StepsLeft
	i4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	bD = i4 - 16
	goto bu
bv:
	m.StepsLeft = b - 1
	Fn6983(m, j, l0, bE)
	a = m.M
	b = m.StepsLeft
	i6 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(i6-8))) = bE
	goto w
bw:
	W = 0
	bH = aR
	goto F
bx:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6687(m, l0)
	a = m.M
	b = m.StepsLeft
	goto q
am:
	bJ = l0 + 48
	dJ = 1
	X = c + 96
	bK = F
	bL = F<<(uint(dJ)%32) - dJ
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bJ
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2
	jj = *(*int32)(unsafe.Add(a, uint32(bJ)))
	*(*int32)(unsafe.Add(a, uint32(bJ))) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = jj
	f = bK - 1
	if 0 <= f {
		goto bV
	}
	d = c + 4
	if uint32(f) <= 999999 {
		goto bW
	}
	if uint32(f) <= 99999999 {
		goto bX
	}
	bR = base.I32_div_u_s(f, int32(100000000))
	if uint32(f) <= 999999999 {
		goto bY
	}
	ah = 1
	jK = int32(*(*uint16)(unsafe.Add(a, uint32(bR<<(uint(ah)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(jK)
	ei = f - bR*100000000
	ej = 1000000
	ek = base.I32_div_u_s(ei, ej)
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(ek<<(uint(ah)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(jL)
	el = ei - ek*ej
	em = 10000
	en = base.I32_div_u_s(el, em)
	jM = int32(*(*uint16)(unsafe.Add(a, uint32(en<<(uint(ah)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(jM)
	eo = el - en*em
	ep = 65535
	eq = 100
	er = base.I32_div_u_s(eo&ep, eq)
	jN = int32(*(*uint16)(unsafe.Add(a, uint32(er<<(uint(ah)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(jN)
	jO = int32(*(*uint16)(unsafe.Add(a, uint32((eo-er*eq)&ep<<(uint(ah)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+8)) = uint16(jO)
	p = c + 14
a:
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = 0
	m.StepsLeft = b - 1
	es = Fn6707(m, l0, d, p-d, c - -64)
	a = m.M
	b = m.StepsLeft
	if es == 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = es
b0:
	jP = *(*int32)(unsafe.Add(a, uint32(l1)))
	jQ = *(*int32)(unsafe.Add(a, uint32(jP)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)))
	et = *(*int32)(unsafe.Add(a, uint32(jS)+20))
	if et != 0 {
		goto b1
	}
b2:
	ai = c + 84
	bS = 0
	jT = m.G0
	A = jT - 16
	m.G0 = A
	*(*uint16)(unsafe.Add(a, uint32(A)+12)) = uint16(bS)
	m.StepsLeft = b - 1
	jU = Fn6997(m, l0, l1, X, A+8)
	a = m.M
	b = m.StepsLeft
	if jU == bS {
		B = bS
		goto e
	}
	aU = *(*int32)(unsafe.Add(a, uint32(l1)))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if ev == 0 {
		goto b3
	}
	ey = 1
	h0 = *(*int64)(unsafe.Add(a, uint32(A)+8))
	switch base.I32_wrap_i64(int64(uint64(h0)>>32))&255 - 3 {
	case 0:
		goto b4
	case 1:
		goto b5
	default:
	}
	bT = base.I32_wrap_i64(h0)
I:
	if bT&1 == 0 {
		goto b6
	}
	if ev == 4 {
		goto b7
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(aU)))
	j4 = *(*int32)(unsafe.Add(a, uint32(j3)))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)))
	eG = *(*int32)(unsafe.Add(a, uint32(j5)+8))
	if eG != 0 {
		goto b8
	}
	eH = 0
b9:
	m.StepsLeft = b - 1
	j7 = Fn7018(m, l0, eH, l1, X, ai)
	a = m.M
	b = m.StepsLeft
	if j7 == 0 {
		B = 0
		goto e
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ai)))
	if j8 != 0 {
		B = 1
		goto e
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+12)))
	if j9 == 3 {
		goto ca
	}
	eI = 0
	m.StepsLeft = b - 1
	kc = Fn5900(m, l0, l1, X)
	a = m.M
	b = m.StepsLeft
	if kc == eI {
		B = eI
		goto e
	}
cb:
	kd = *(*int32)(unsafe.Add(a, uint32(X)))
	m.StepsLeft = b - 1
	ke = Fn6704(m, l0, l1, kd)
	a = m.M
	b = m.StepsLeft
	B = ke
e:
	m.G0 = A + 16
	eJ = B
cc:
	kg = *(*int32)(unsafe.Add(a, uint32(c)+88))
	kh = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(kg))) = kh
	if eJ == 0 {
		S = c
		goto c
	}
	eK = *(*int32)(unsafe.Add(a, uint32(c)+84))
	eL = base.B2i32(eK == 0)
	if eK == 0 {
		goto cd
	}
	l = bK
	R = eL
	goto d
ce:
	l = h
	R = eL
	goto d
cd:
	if uint32(h) < uint32(f) {
		bK = f
		bL = bL - 2
		goto bU
	}
	goto ce
bZ:
	ki = *(*int32)(unsafe.Add(a, uint32(c)+88))
	kj = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(ki))) = kj
	cL = c
	cM = 0
	goto y
bV:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bL
	goto b0
bW:
	if uint32(f) <= 9999 {
		goto cf
	}
	bN = base.I32_div_u_s(f, int32(10000))
	if uint32(f) <= 99999 {
		goto cg
	}
	bO = 1
	ju = int32(*(*uint16)(unsafe.Add(a, uint32(bN<<(uint(bO)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(ju)
	dQ = f - bN*10000
	dR = 65535
	dS = 100
	dT = base.I32_div_u_s(dQ&dR, dS)
	jv = int32(*(*uint16)(unsafe.Add(a, uint32(dT<<(uint(bO)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(jv)
	jw = int32(*(*uint16)(unsafe.Add(a, uint32((dQ-dT*dS)&dR<<(uint(bO)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(jw)
	p = c + 10
	goto a
cf:
	if uint32(f) <= 99 {
		goto ch
	}
	dK = f & 65535
	bM = base.I32_div_u_s(dK, int32(100))
	if uint32(f) <= 999 {
		goto ci
	}
	dL = 1
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(bM<<(uint(dL)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(jp)
	jq = int32(*(*uint16)(unsafe.Add(a, uint32((f-bM*100)&65535<<(uint(dL)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(jq)
	p = c + 8
	goto a
ch:
	if !(uint32(f) <= 9) {
		jl = int32(*(*uint16)(unsafe.Add(a, uint32(f<<1)+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(jl)
		p = c + 6
		goto a
	}
	jk = f | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jk)
	p = c + 5
	goto a
ci:
	jm = bM | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jm)
	jn = base.I32_rem_u_s(dK, int32(100))
	jo = int32(*(*uint16)(unsafe.Add(a, uint32(jn<<1)+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(jo)
	p = c + 7
	goto a
cg:
	jr = bN | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jr)
	dM = base.I32_rem_u_s(f, int32(10000))
	dN = 100
	dO = base.I32_div_u_s(dM, dN)
	dP = 1
	js = int32(*(*uint16)(unsafe.Add(a, uint32(dO<<(uint(dP)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(js)
	jt = int32(*(*uint16)(unsafe.Add(a, uint32((dM-dO*dN)&65535<<(uint(dP)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(jt)
	p = c + 9
	goto a
bX:
	bP = base.I32_div_u_s(f, int32(1000000))
	if !(uint32(f) <= 9999999) {
		aS = 1
		jB = int32(*(*uint16)(unsafe.Add(a, uint32(bP<<(uint(aS)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(d))) = uint16(jB)
		d1 = f - bP*1000000
		d2 = 10000
		d3 = base.I32_div_u_s(d1, d2)
		jC = int32(*(*uint16)(unsafe.Add(a, uint32(d3<<(uint(aS)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+2)) = uint16(jC)
		d4 = d1 - d3*d2
		d5 = 65535
		d6 = 100
		d7 = base.I32_div_u_s(d4&d5, d6)
		jD = int32(*(*uint16)(unsafe.Add(a, uint32(d7<<(uint(aS)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+4)) = uint16(jD)
		jE = int32(*(*uint16)(unsafe.Add(a, uint32((d4-d7*d6)&d5<<(uint(aS)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(d)+6)) = uint16(jE)
		p = c + 12
		goto a
	}
	jx = bP + 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jx)
	dU = base.I32_rem_u_s(f, int32(1000000))
	dV = 10000
	dW = base.I32_div_u_s(dU, dV)
	bQ = 1
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(dW<<(uint(bQ)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(jy)
	dX = dU - dW*dV
	dY = 65535
	dZ = 100
	d0 = base.I32_div_u_s(dX&dY, dZ)
	jz = int32(*(*uint16)(unsafe.Add(a, uint32(d0<<(uint(bQ)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(jz)
	jA = int32(*(*uint16)(unsafe.Add(a, uint32((dX-d0*dZ)&dY<<(uint(bQ)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(jA)
	p = c + 11
	goto a
bY:
	jF = bR | 48
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(jF)
	d8 = base.I32_rem_u_s(f, int32(100000000))
	d9 = 1000000
	ea = base.I32_div_u_s(d8, d9)
	aT = 1
	jG = int32(*(*uint16)(unsafe.Add(a, uint32(ea<<(uint(aT)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+1)) = uint16(jG)
	eb = d8 - ea*d9
	ec = 10000
	ed = base.I32_div_u_s(eb, ec)
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(ed<<(uint(aT)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+3)) = uint16(jH)
	ee = eb - ed*ec
	ef = 65535
	eg = 100
	eh = base.I32_div_u_s(ee&ef, eg)
	jI = int32(*(*uint16)(unsafe.Add(a, uint32(eh<<(uint(aT)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+5)) = uint16(jI)
	jJ = int32(*(*uint16)(unsafe.Add(a, uint32((ee-eh*eg)&ef<<(uint(aT)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(d)+7)) = uint16(jJ)
	p = c + 13
	goto a
cj:
	m.StepsLeft = b - 1
	kf = m.T0[eu].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, X, c+84)
	a = m.M
	b = m.StepsLeft
	eJ = kf
	goto cc
b1:
	eu = *(*int32)(unsafe.Add(a, uint32(et)+24))
	if eu != 0 {
		goto cj
	}
	goto b2
b3:
	jV = *(*int32)(unsafe.Add(a, uint32(aU)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW)))
	ew = *(*int32)(unsafe.Add(a, uint32(jX)+8))
	if ew != 0 {
		goto ck
	}
	ex = 0
cl:
	m.StepsLeft = b - 1
	jZ = Fn7018(m, l0, ex, l1, X, ai)
	a = m.M
	b = m.StepsLeft
	B = jZ
	goto e
ck:
	jY = *(*int32)(unsafe.Add(a, uint32(ew)+4))
	ex = jY
	goto cl
b5:
	eC = 7
	j1 = *(*int32)(unsafe.Add(a, uint32(aU)))
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	eD = *(*int32)(unsafe.Add(a, uint32(j2)))
	if uint32(eD) < 25494368 {
		goto cm
	}
	eE = eC
cn:
	if uint32(eD) < 25494080 {
		goto co
	}
	eF = eE
cp:
	bT = eF
	goto I
b4:
	j0 = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	ez = *(*int32)(unsafe.Add(a, uint32(j0-16)))
	if ez&32 != 0 {
		goto cq
	}
	eA = 7
cr:
	if ez&64 != 0 {
		goto cs
	}
	eB = eA
ct:
	bT = eB
	goto I
cq:
	eA = 6
	goto cr
cs:
	eB = 2
	goto ct
cm:
	eE = 2
	goto cn
co:
	eF = eC
	goto cp
b6:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 10
	B = ey
	goto e
b7:
	*(*int32)(unsafe.Add(a, uint32(ai))) = 10
	B = ey
	goto e
b8:
	j6 = *(*int32)(unsafe.Add(a, uint32(eG)+4))
	eH = j6
	goto b9
ca:
	ka = *(*int32)(unsafe.Add(a, uint32(l1)))
	kb = *(*int32)(unsafe.Add(a, uint32(A)+8))
	m.StepsLeft = b - 1
	Fn1165(m, ka, kb)
	a = m.M
	b = m.StepsLeft
	goto cb
an:
	m.StepsLeft = b - 1
	Fn1062(m, eR)
	a = m.M
	b = m.StepsLeft
	goto ao
at:
	mb = m.G0
	bb = mb - 16
	m.G0 = bb
	*(*int32)(unsafe.Add(a, uint32(bb)+4)) = Z
	*(*int32)(unsafe.Add(a, uint32(bb))) = aj
	m.StepsLeft = b - 1
	mc = Fn10873(m, 8584077, bb)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = mc
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	am = 1
	goto o
ar:
	m.StepsLeft = b - 1
	kt = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	if kt != 0 {
		ku = *(*int32)(unsafe.Add(a, uint32(c)+24))
		Z = ku
		goto as
	}
	am = 0
	goto o
au:
	C = int32(uint32(L) >> 1)
	goto i
av:
	C = int32(uint32(ak) >> 16)
	goto i
aw:
	N = L + 8
	goto ax
ay:
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	eU = (kx - 48) & 255
	if uint32(aW) < 2 {
		C = eU
		goto i
	}
	bU = N + 1
	eV = eU
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(bU))))
	eW = eV*10 + (ky-48)&255
	eX = bU + 1
	if uint32(eX) < uint32(aW+N) {
		bU = eX
		eV = eW
		goto cu
	}
	C = eW
	goto i
aA:
	e3 = 1
	e4 = 3
	m.StepsLeft = b - 1
	kC = Fn11042(m, c - -64, e3, 2, e4, e4, 268435455, 4, e3)
	a = m.M
	b = m.StepsLeft
	if kC != 0 {
		kD = *(*int32)(unsafe.Add(a, uint32(c)+72))
		e5 = kD
		goto aB
	}
	am = 0
	goto o
aC:
	m.StepsLeft = b - 1
	Fn1062(m, e8)
	a = m.M
	b = m.StepsLeft
	goto aD
aE:
	aY = i - aX
	kJ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	if uint32(kJ-aX) < uint32(aY) {
		goto cv
	}
	e9 = aX
cw:
	kM = *(*int32)(unsafe.Add(a, uint32(O)+4))
	fa = 2
	aZ = kM + e9<<(uint(fa)%32)
	fb = aZ + aY<<(uint(fa)%32)
	fc = aZ + 4
	if uint32(fc) < uint32(fb) {
		goto cx
	}
	fd = fc
cy:
	fe = (fd+(aZ^-1))&-4 + 4
	if fe != 0 {
		goto cz
	}
cA:
	kN = *(*int32)(unsafe.Add(a, uint32(O)+8))
	ff = kN + aY
	goto aF
cv:
	m.StepsLeft = b - 1
	kK = Fn1150(m, O, aY)
	a = m.M
	b = m.StepsLeft
	if kK != 0 {
		kL = *(*int32)(unsafe.Add(a, uint32(O)+8))
		e9 = kL
		goto cw
	}
	fg = 0
	goto aG
cx:
	fd = fb
	goto cy
cz:
	base.MemoryFill(m, aZ, int32(0), fe)
	goto cA
aJ:
	ap = i
	goto aK
aL:
	bZ = 0
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = bZ + bW
	fk = b0 + 4
	fl = *(*int32)(unsafe.Add(a, uint32(fk)))
	fm = *(*int32)(unsafe.Add(a, uint32(b0)))
	if uint32(fm) < uint32(fl) {
		goto cC
	}
cD:
	b1 = ao + 2
	goto aM
cC:
	*(*int32)(unsafe.Add(a, uint32(b0))) = fl
	*(*int32)(unsafe.Add(a, uint32(fk))) = fm
	fn = bZ - 4
	if fn != -4 {
		bZ = fn
		goto cB
	}
	goto cD
aP:
	*(*int32)(unsafe.Add(a, uint32(aq))) = fr
	*(*int32)(unsafe.Add(a, uint32(fq))) = fs
	ft = fp + 1
	if a1 != ft {
		aq = aq - 4
		fp = ft
		goto aO
	}
	goto aQ
aS:
	*(*int32)(unsafe.Add(a, uint32(ar))) = fw
	*(*int32)(unsafe.Add(a, uint32(fv))) = fx
	fy = fu + 1
	if a1 != fy {
		ar = ar - 4
		fu = fy
		goto aR
	}
	goto aT
aU:
	b4 = an
	b5 = P
	b6 = 3
	as = b4
	a2 = b5
	v = b6
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b7 = v << 1
	b8 = i << 2
	at = 0
cF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = v + at
	if uint32(i) <= uint32(fB) {
		goto cG
	}
	fF = i - fB
	if uint32(v) < uint32(fF) {
		goto cH
	}
	cc = fF
cI:
	fG = 2
	fH = at << (uint(fG) % 32)
	fI = as + fH
	cd = fH + a2
	ce = cd + v<<(uint(fG)%32)
	fJ = *(*int32)(unsafe.Add(a, uint32(ce)))
	kP = *(*int32)(unsafe.Add(a, uint32(ce-4)))
	if uint32(fJ) <= uint32(kP) {
		goto cJ
	}
	au = fI
	a3 = v
	av = cd
	a4 = ce
	cf = fJ
	a5 = cc
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = *(*int32)(unsafe.Add(a, uint32(av)))
	if uint32(cf) <= uint32(fK) {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(au))) = cf
	fM = a5 - 1
	if fM == 0 {
		goto cM
	}
	fN = a3
	fO = av
	cg = a4 + 4
	fP = fM
cN:
	kQ = *(*int32)(unsafe.Add(a, uint32(cg)))
	au = au + 4
	a3 = fN
	av = fO
	a4 = cg
	cf = kQ
	a5 = fP
	goto cK
cO:
	f1 = as
	goto aV
cP:
	if uint32(b7) < uint32(i) {
		b4 = a2
		b5 = as
		b6 = b7
		as = b4
		a2 = b5
		v = b6
		goto cE
	}
	goto cO
J:
	goto cP
cG:
	fC = at << 2
	b9 = a2 + fC
	ca = fC + as
	fD = b8
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kO = *(*int32)(unsafe.Add(a, uint32(b9)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = kO
	cb = 4
	fE = fD - cb
	if fE != 0 {
		b9 = b9 + cb
		ca = ca + cb
		fD = fE
		goto cQ
	}
	goto J
cH:
	cc = v
	goto cI
K:
	fX = 2
	ch = fT
	ci = fV
	fY = fU<<(uint(fX)%32) + fW<<(uint(fX)%32)
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kR = *(*int32)(unsafe.Add(a, uint32(ci)))
	*(*int32)(unsafe.Add(a, uint32(ch))) = kR
	cj = 4
	fZ = fY - cj
	if fZ != 0 {
		ch = ch + cj
		ci = ci + cj
		fY = fZ
		goto cR
	}
	f0 = b7 + at
	if uint32(f0) < uint32(i) {
		b8 = b8 - v<<3
		at = f0
		goto cF
	}
	goto J
cJ:
	fT = fI
	fU = v
	fV = cd
	fW = cc
	goto K
L:
	fT = au + 4
	fU = fQ
	fV = fR
	fW = fS
	goto K
cM:
	fQ = a3
	fR = av
	fS = 0
	goto L
cS:
	fQ = 0
	fR = a4
	fS = a5
	goto L
cL:
	*(*int32)(unsafe.Add(a, uint32(au))) = fK
	fL = a3 - 1
	if fL == 0 {
		goto cS
	}
	fN = fL
	fO = av + 4
	cg = a4
	fP = a5
	goto cN
aW:
	f8 = an
	f9 = P
	goto aY
a0:
	m.StepsLeft = b - 1
	Fn1062(m, gj)
	a = m.M
	b = m.StepsLeft
	goto a1
cT:
	ho = 1
	ay = g + ho
	az = 0
	aA = ho
	goto j
cU:
	ay = h
	az = w
	aA = 1
	goto j
M:
	lD = *(*int32)(unsafe.Add(a, uint32(l1)))
	lE = *(*int32)(unsafe.Add(a, uint32(lD)))
	lF = *(*int32)(unsafe.Add(a, uint32(lE)))
	lG = *(*int32)(unsafe.Add(a, uint32(lF)))
	g6 = *(*int32)(unsafe.Add(a, uint32(lG)+20))
	if g6 != 0 {
		goto cV
	}
cW:
	ax = c + 4
	cv = 0
	lH = m.G0
	D = lH - 16
	m.G0 = D
	*(*uint16)(unsafe.Add(a, uint32(D)+12)) = uint16(cv)
	m.StepsLeft = b - 1
	lI = Fn6997(m, l0, l1, Q, D+8)
	a = m.M
	b = m.StepsLeft
	if lI == cv {
		E = cv
		goto f
	}
	ba = *(*int32)(unsafe.Add(a, uint32(l1)))
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(D)+12)))
	if g8 == 0 {
		goto cX
	}
	hb = 1
	h1 = *(*int64)(unsafe.Add(a, uint32(D)+8))
	switch base.I32_wrap_i64(int64(uint64(h1)>>32))&255 - 3 {
	case 0:
		goto cY
	case 1:
		goto cZ
	default:
	}
	cw = base.I32_wrap_i64(h1)
N:
	if cw&1 == 0 {
		goto c0
	}
	if g8 == 4 {
		goto c1
	}
	lR = *(*int32)(unsafe.Add(a, uint32(ba)))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)))
	hj = *(*int32)(unsafe.Add(a, uint32(lT)+8))
	if hj != 0 {
		goto c2
	}
	hk = 0
c3:
	m.StepsLeft = b - 1
	lV = Fn7018(m, l0, hk, l1, Q, ax)
	a = m.M
	b = m.StepsLeft
	if lV == 0 {
		E = 0
		goto f
	}
	lW = *(*int32)(unsafe.Add(a, uint32(ax)))
	if lW != 0 {
		E = 1
		goto f
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(D)+12)))
	if lX == 3 {
		goto c4
	}
	hl = 0
	m.StepsLeft = b - 1
	l4 = Fn5900(m, l0, l1, Q)
	a = m.M
	b = m.StepsLeft
	if l4 == hl {
		E = hl
		goto f
	}
c5:
	l5 = *(*int32)(unsafe.Add(a, uint32(Q)))
	m.StepsLeft = b - 1
	l6 = Fn6704(m, l0, l1, l5)
	a = m.M
	b = m.StepsLeft
	E = l6
f:
	m.G0 = D + 16
	hm = E
c6:
	l8 = *(*int32)(unsafe.Add(a, uint32(c)+88))
	l9 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(l8))) = l9
	if hm == 0 {
		goto E
	}
	ma = *(*int32)(unsafe.Add(a, uint32(c)+4))
	if ma != 0 {
		goto cT
	}
	hn = a6 + 1
	if i != hn {
		cn = cn + 4
		a6 = hn
		goto a2
	}
	goto cU
a3:
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+68))
	g = *(*int32)(unsafe.Add(a, uint32(k1+cn)))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = -1
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = 2
	k2 = *(*int32)(unsafe.Add(a, uint32(cm)))
	*(*int32)(unsafe.Add(a, uint32(cm))) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = k2
	if 0 <= g {
		goto c7
	}
	k3 = m.G0
	k = k3 - 32
	m.G0 = k
	e = k + 22
	if uint32(g) <= 999999 {
		goto c8
	}
	if uint32(g) <= 99999999 {
		goto c9
	}
	ct = base.I32_div_u_s(g, int32(100000000))
	if uint32(g) <= 999999999 {
		goto da
	}
	aw = 1
	lu = int32(*(*uint16)(unsafe.Add(a, uint32(ct<<(uint(aw)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(lu)
	gW = g - ct*100000000
	gX = 1000000
	gY = base.I32_div_u_s(gW, gX)
	lv = int32(*(*uint16)(unsafe.Add(a, uint32(gY<<(uint(aw)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(lv)
	gZ = gW - gY*gX
	g0 = 10000
	g1 = base.I32_div_u_s(gZ, g0)
	lw = int32(*(*uint16)(unsafe.Add(a, uint32(g1<<(uint(aw)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(lw)
	g2 = gZ - g1*g0
	g3 = 65535
	g4 = 100
	g5 = base.I32_div_u_s(g2&g3, g4)
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(g5<<(uint(aw)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(lx)
	ly = int32(*(*uint16)(unsafe.Add(a, uint32((g2-g5*g4)&g3<<(uint(aw)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+8)) = uint16(ly)
	s = k + 32
b:
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = 0
	m.StepsLeft = b - 1
	cu = Fn6707(m, l0, e, s-e, k+8)
	a = m.M
	b = m.StepsLeft
	if cu != 0 {
		goto db
	}
dc:
	m.G0 = k + 32
	if cu != 0 {
		goto M
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c)+88))
	lA = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(lz))) = lA
	goto E
c7:
	gm = 1
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = g<<(uint(gm)%32) | gm
	goto M
c8:
	if uint32(g) <= 9999 {
		goto dd
	}
	cp = base.I32_div_u_s(g, int32(10000))
	if uint32(g) <= 99999 {
		goto de
	}
	cq = 1
	le = int32(*(*uint16)(unsafe.Add(a, uint32(cp<<(uint(cq)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(le)
	gu = g - cp*10000
	gv = 65535
	gw = 100
	gx = base.I32_div_u_s(gu&gv, gw)
	lf = int32(*(*uint16)(unsafe.Add(a, uint32(gx<<(uint(cq)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(lf)
	lg = int32(*(*uint16)(unsafe.Add(a, uint32((gu-gx*gw)&gv<<(uint(cq)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(lg)
	s = k + 28
	goto b
dd:
	if uint32(g) <= 99 {
		goto df
	}
	gn = g & 65535
	co = base.I32_div_u_s(gn, int32(100))
	if uint32(g) <= 999 {
		goto dg
	}
	gp = 1
	k9 = int32(*(*uint16)(unsafe.Add(a, uint32(co<<(uint(gp)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(k9)
	la = int32(*(*uint16)(unsafe.Add(a, uint32((g-co*100)&65535<<(uint(gp)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(la)
	s = k + 26
	goto b
df:
	if !(uint32(g) <= 9) {
		k5 = int32(*(*uint16)(unsafe.Add(a, uint32(g<<1)+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(k5)
		s = k + 24
		goto b
	}
	k4 = g | 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(k4)
	s = k + 23
	goto b
dg:
	k6 = co | 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(k6)
	k7 = base.I32_rem_u_s(gn, int32(100))
	k8 = int32(*(*uint16)(unsafe.Add(a, uint32(k7<<1)+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(k8)
	s = k + 25
	goto b
de:
	lb = cp | 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(lb)
	gq = base.I32_rem_u_s(g, int32(10000))
	gr = 100
	gs = base.I32_div_u_s(gq, gr)
	gt = 1
	lc = int32(*(*uint16)(unsafe.Add(a, uint32(gs<<(uint(gt)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(lc)
	ld = int32(*(*uint16)(unsafe.Add(a, uint32((gq-gs*gr)&65535<<(uint(gt)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+3)) = uint16(ld)
	s = k + 27
	goto b
c9:
	cr = base.I32_div_u_s(g, int32(1000000))
	if !(uint32(g) <= 9999999) {
		a7 = 1
		ll = int32(*(*uint16)(unsafe.Add(a, uint32(cr<<(uint(a7)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(ll)
		gF = g - cr*1000000
		gG = 10000
		gH = base.I32_div_u_s(gF, gG)
		lm = int32(*(*uint16)(unsafe.Add(a, uint32(gH<<(uint(a7)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(e)+2)) = uint16(lm)
		gI = gF - gH*gG
		gJ = 65535
		gK = 100
		gL = base.I32_div_u_s(gI&gJ, gK)
		ln = int32(*(*uint16)(unsafe.Add(a, uint32(gL<<(uint(a7)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(ln)
		lo = int32(*(*uint16)(unsafe.Add(a, uint32((gI-gL*gK)&gJ<<(uint(a7)%32))+uint32(_consts[2]))))
		*(*uint16)(unsafe.Add(a, uint32(e)+6)) = uint16(lo)
		s = k + 30
		goto b
	}
	lh = cr + 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(lh)
	gy = base.I32_rem_u_s(g, int32(1000000))
	gz = 10000
	gA = base.I32_div_u_s(gy, gz)
	cs = 1
	li = int32(*(*uint16)(unsafe.Add(a, uint32(gA<<(uint(cs)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(li)
	gB = gy - gA*gz
	gC = 65535
	gD = 100
	gE = base.I32_div_u_s(gB&gC, gD)
	lj = int32(*(*uint16)(unsafe.Add(a, uint32(gE<<(uint(cs)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+3)) = uint16(lj)
	lk = int32(*(*uint16)(unsafe.Add(a, uint32((gB-gE*gD)&gC<<(uint(cs)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+5)) = uint16(lk)
	s = k + 29
	goto b
da:
	lp = ct | 48
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(lp)
	gM = base.I32_rem_u_s(g, int32(100000000))
	gN = 1000000
	gO = base.I32_div_u_s(gM, gN)
	a8 = 1
	lq = int32(*(*uint16)(unsafe.Add(a, uint32(gO<<(uint(a8)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+1)) = uint16(lq)
	gP = gM - gO*gN
	gQ = 10000
	gR = base.I32_div_u_s(gP, gQ)
	lr = int32(*(*uint16)(unsafe.Add(a, uint32(gR<<(uint(a8)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+3)) = uint16(lr)
	gS = gP - gR*gQ
	gT = 65535
	gU = 100
	gV = base.I32_div_u_s(gS&gT, gU)
	ls = int32(*(*uint16)(unsafe.Add(a, uint32(gV<<(uint(a8)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+5)) = uint16(ls)
	lt = int32(*(*uint16)(unsafe.Add(a, uint32((gS-gV*gU)&gT<<(uint(a8)%32))+uint32(_consts[2]))))
	*(*uint16)(unsafe.Add(a, uint32(e)+7)) = uint16(lt)
	s = k + 31
	goto b
db:
	*(*int32)(unsafe.Add(a, uint32(Q))) = cu
	goto dc
dh:
	m.StepsLeft = b - 1
	l7 = m.T0[g7].(func(*base.Module, int32, int32, int32, int32) int32)(m, l0, l1, Q, c+4)
	a = m.M
	b = m.StepsLeft
	hm = l7
	goto c6
cV:
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)+24))
	if g7 != 0 {
		goto dh
	}
	goto cW
cX:
	lJ = *(*int32)(unsafe.Add(a, uint32(ba)))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)))
	g9 = *(*int32)(unsafe.Add(a, uint32(lL)+8))
	if g9 != 0 {
		goto di
	}
	ha = 0
dj:
	m.StepsLeft = b - 1
	lN = Fn7018(m, l0, ha, l1, Q, ax)
	a = m.M
	b = m.StepsLeft
	E = lN
	goto f
di:
	lM = *(*int32)(unsafe.Add(a, uint32(g9)+4))
	ha = lM
	goto dj
cZ:
	hf = 7
	lP = *(*int32)(unsafe.Add(a, uint32(ba)))
	lQ = *(*int32)(unsafe.Add(a, uint32(lP)))
	hg = *(*int32)(unsafe.Add(a, uint32(lQ)))
	if uint32(hg) < 25494368 {
		goto dk
	}
	hh = hf
dl:
	if uint32(hg) < 25494080 {
		goto dm
	}
	hi = hh
dn:
	cw = hi
	goto N
cY:
	lO = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	hc = *(*int32)(unsafe.Add(a, uint32(lO-16)))
	if hc&32 != 0 {
		goto do
	}
	hd = 7
dp:
	if hc&64 != 0 {
		goto dq
	}
	he = hd
dr:
	cw = he
	goto N
do:
	hd = 6
	goto dp
dq:
	he = 2
	goto dr
dk:
	hh = 2
	goto dl
dm:
	hi = hf
	goto dn
c0:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 10
	E = hb
	goto f
c1:
	*(*int32)(unsafe.Add(a, uint32(ax))) = 10
	E = hb
	goto f
c2:
	lU = *(*int32)(unsafe.Add(a, uint32(hj)+4))
	hk = lU
	goto c3
c4:
	lY = *(*int32)(unsafe.Add(a, uint32(l1)))
	lZ = *(*int32)(unsafe.Add(a, uint32(D)+8))
	m.StepsLeft = b - 1
	Fn1165(m, lY, lZ)
	a = m.M
	b = m.StepsLeft
	goto c5
bl:
	m.StepsLeft = b - 1
	Fn1062(m, hq)
	a = m.M
	b = m.StepsLeft
	goto bm
a6:
	hs = l
	goto a7
a8:
	mh = m.G1
	ht = aB - l
	cx = l << 3
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	mi = *(*int32)(unsafe.Add(a, uint32(n)+12))
	h2 = *(*int64)(unsafe.Add(a, uint32(mi+cx)))
	if uint64(h2) < 18446743571198377984 {
		goto m
	}
	aC = base.I32_wrap_i64(h2)
	bd = aC & -1048576
	mj = *(*int32)(unsafe.Add(a, uint32(bd)))
	if mj != 0 {
		goto m
	}
	cy = *(*int32)(unsafe.Add(a, uint32(bd)+32))
	mk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cy)+8))))
	if mk == 0 {
		goto m
	}
	ml = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bd+int32(uint32(aC)>>6)&16380-192)))))
	if int32(uint32(ml)>>(uint(int32(uint32(aC)>>3))%32))&1 != 0 {
		goto m
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(cy)+16)))
	if mm == 1 {
		goto dt
	}
du:
	mq = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(aC&-4096)+4)))
	ms = *(*int32)(unsafe.Add(a, uint32(mr<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, mq, aC, ms)
	a = m.M
	b = m.StepsLeft
m:
	hu = ht - 1
	if hu != 0 {
		ht = hu
		cx = cx + 8
		goto ds
	}
	mt = *(*int32)(unsafe.Add(a, uint32(n)+12))
	hv = mt - 16
	goto a9
dt:
	mn = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	mo = *(*int32)(unsafe.Add(a, uint32(mn)+68))
	mp = *(*int32)(unsafe.Add(a, uint32(mh+172)))
	if mo != mp {
		goto m
	}
	goto du
ba:
	m.StepsLeft = b - 1
	Fn6982(m, n)
	a = m.M
	b = m.StepsLeft
	my = *(*int32)(unsafe.Add(a, uint32(n)+12))
	cz = my - 16
	goto bb
bc:
	aa = 0
	cD = be
	goto D
bd:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6687(m, l0)
	a = m.M
	b = m.StepsLeft
	goto p
be:
	mM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	m.StepsLeft = b - 1
	Fn6676(m, mM+24248, l0)
	a = m.M
	b = m.StepsLeft
	goto bf
bg:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = l0 + 48
	mO = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = mO
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	mQ = *(*int32)(unsafe.Add(a, uint32(mP)+uint32(_consts[3])))
	hH = *(*int32)(unsafe.Add(a, uint32(mQ)+1004))
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = hH
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c + 88
	mR = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	Fn6985(m, c+4, mR, l0, hH)
	a = m.M
	b = m.StepsLeft
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+8)))
	if mS == 0 {
		goto ak
	}
	mT = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	mU = Fn5898(m, l0, l1, c+96, mT&251)
	a = m.M
	b = m.StepsLeft
	mV = *(*int32)(unsafe.Add(a, uint32(c)+88))
	mW = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(mV))) = mW
	if mU == 0 {
		S = c
		goto c
	}
	mX = int32(*(*uint16)(unsafe.Add(a, uint32(l2))))
	hI = mX
	goto bh
bi:
	o = *(*int32)(unsafe.Add(a, uint32(l1)))
	hJ = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hK = hJ - 16
	mY = *(*int32)(unsafe.Add(a, uint32(hK)))
	if 2097152 <= uint32(mY) {
		goto dv
	}
	cF = hK
	hM = hJ
dw:
	cG = *(*int32)(unsafe.Add(a, uint32(cF)+4))
	mZ = *(*int32)(unsafe.Add(a, uint32(cF)+8))
	if cG != mZ {
		goto dx
	}
	hW = hM
dy:
	hX = hW - 16
	nc = *(*int32)(unsafe.Add(a, uint32(hX)))
	*(*int32)(unsafe.Add(a, uint32(hX))) = nc | 2
	goto bj
dv:
	m.StepsLeft = b - 1
	Fn6982(m, o)
	a = m.M
	b = m.StepsLeft
	hL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	cF = hL - 16
	hM = hL
	goto dw
dx:
	m0 = m.G0
	aE = m0 - 16
	m.G0 = aE
	cH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if base.B2i32(cH == 25516576)|base.B2i32(cH == 25516600) != 0 {
		goto s
	}
	bf = cH - 16
	cI = *(*int32)(unsafe.Add(a, uint32(bf)))
	if cI&1 != 0 {
		goto s
	}
	if uint32(cI) < 2097152 {
		goto dz
	}
	hN = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	hO = int32(uint32(cI) >> 21)
	m1 = base.I32_div_u_s(hN+hO+2, int32(3))
	if uint32(m1) <= uint32(hN) {
		ab = hO
		cJ = bf
		goto O
	}
	m.StepsLeft = b - 1
	Fn6982(m, o)
	a = m.M
	b = m.StepsLeft
	m2 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hP = m2 - 16
	m3 = *(*int32)(unsafe.Add(a, uint32(hP)))
	ab = int32(uint32(m3) >> 21)
	cJ = hP
O:
	m4 = *(*int32)(unsafe.Add(a, uint32(cJ)+8))
	hQ = 0
	*(*int32)(unsafe.Add(a, uint32(aE)+12)) = hQ
	m.StepsLeft = b - 1
	m5 = Fn6990(m, l0, cG+ab, hQ, aE+12)
	a = m.M
	b = m.StepsLeft
	cK = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	hR = ab + m4 + 2
	if cK == hR {
		goto s
	}
	m6 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	m8 = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hS = m8 - 16
	m9 = *(*int32)(unsafe.Add(a, uint32(hS)))
	hT = 3
	m.StepsLeft = b - 1
	hU = Fn3686(m, m6, m7, o, hS-int32(uint32(m9)>>18)&16376, hR<<(uint(hT)%32), cK<<(uint(hT)%32))
	a = m.M
	b = m.StepsLeft
	if hU == 0 {
		goto dA
	}
	hV = hU + ab<<3
	*(*int32)(unsafe.Add(a, uint32(hV+8))) = cK - ab - 2
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = hV + 16
s:
	m.G0 = aE + 16
	na = *(*int32)(unsafe.Add(a, uint32(o)+12))
	*(*int32)(unsafe.Add(a, uint32(na-8))) = cG
	nb = *(*int32)(unsafe.Add(a, uint32(o)+12))
	hW = nb
	goto dy
dz:
	ab = 0
	cJ = bf
	goto O
dA:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6687(m, l0)
	a = m.M
	b = m.StepsLeft
	goto s
bk:
	*(*int32)(unsafe.Add(a, uint32(l3))) = 11
	aF = c
	goto n
}
func Fn2272(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var c4, B, c5, G, c6, c7, aY, aZ, X, Y, a0, a1, a2, a3, c8, b int32
	var am, q, c9, a4, u, a5, da, an, a6, db, H, a7, dc, g, Z, I int32
	var dd, ao, A, f, a8, a9, de, J, ba, o, v, K, C, df, L, ap int32
	var bb, aq, bc, dg, dh, di, dj, dk, dl, dm, dn, do, dp, N, ar, bd int32
	var as, be, dq, dr, O, at, bf, au, bg, ds, bh, dt, P, av, bi, aw int32
	var bj, bk, bl, e, du, dv, dw, D, dx, dy, dz, dA, dB, dC, aa, dD int32
	var dE, dF, Q, ax, bm, ay, bn, dG, bo, dH, R, az, bp, aA, bq, aB int32
	var br, dI, bs, bt, bu, bv, bw, bx, by, aC, bz, bA, dJ, bB, bC, ab int32
	var bD, bE, bF, bG, bH, bI, bJ, dK, w, dL, dM, dN, dO, dP, dQ, ac int32
	var dR, bK, bL, bM, bN, bO, bP, bQ, bR, bS, aD, bT, bU, dS, bV, bW int32
	var ad, bX, bY, bZ, b0, b1, b2, b3, dT, x, dU, dV, dW, dX, dY, dZ int32
	var ae, d0, d1, y, d2, d3, d4, d5, d6, d7, af, b4, aE, b5, b6, d8 int32
	var d9, ag, b7, b8, ea, eb, ec, ed, ee, ef, eg, ah, b9, ca, cb, eh int32
	var ei, ai, cc, cd, ej, ek, el, em, en, eo, ep, aj, eq, ce, er, es int32
	var et, eu, ev, ew, ex, ak, E, ey, r, z, S, F, ez, T, aF, cf int32
	var aG, cg, eA, eB, eC, eD, eE, eF, eG, eH, eI, h, eJ, ch, eK, eL int32
	var eM, ci, eN, cj, eO, ck, eP, eQ, eR, cl, i, eS, cm, eT, eU, eV int32
	var cn, eW, co, eX, cp, eY, eZ, cq, j, e0, cr, e1, e2, e3, cs, e4 int32
	var ct, e5, cu, e6, e7, cv, k, e8, cw, e9, fa, fb, cx, fc, cy, fd int32
	var cz, fe, ff, fg, U, aH, cA, aI, cB, aJ, aK, V, fh, cC, fi, aL int32
	var fj, fk, aM, s, aN, cD, cE, aO, cF, cG, fl, aP, cH, fm, aQ, cI int32
	var fn, cJ, aR, t, aS, cK, cL, aT, cM, cN, fo, aU, cO, fp, aV, cP int32
	var fq, cQ, cR, l, fr, cS, fs, ft, fu, cT, fv, cU, fw, cV, fx, fy int32
	var fz, W, aW, cW, aX, cX, fA, fB, cY, fC, cZ, fD, c0, fE, d, n int32
	var c1, al, c2, c3 int32
	var fF, fG, fH, fI, fJ, fK, fL, fM, fN, fO, fP, fQ, fR, fS, fT, fU int64
	var fV, fW, fX, fY, fZ, f0, f1, f2, f3, f4, f5, f6, f7, f8, f9, ga int64
	var gb, gc, gd, ge, gf, gg, gh, gi, gj, gk, gl, gm, gn, gp, gq, gr int64
	var gs, gt, gu, gv, gw, gx, gy, gz, gA, gB, gC, gD, gE, gF, gG, gH int64
	var gI, gJ, gK, gL, gM, gN, gO, gP, gQ, p int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = dv, eK, eP, eQ, eT, eY, eZ, e1, e6, e7, e9, fe, ff, fs, fx, fy
	c4 = m.G0
	B = c4 - 288
	m.G0 = B
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+68)))
	*(*uint8)(unsafe.Add(a, uint32(l0)+8)) = uint8(base.B2i32(c5 != 0))
	m.StepsLeft = c - 1
	G = Fn2270(m, B+12, l2)
	a = m.M
	c = m.StepsLeft
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(G)+268)))
	if c6 == 1 {
		goto T
	}
U:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 0
	al = 5
c:
	c2 = *(*int32)(unsafe.Add(a, uint32(G)))
	if c2 != G+12 {
		goto V
	}
W:
	m.G0 = B + 288
	m.StepsLeft = c
	return al
X:
	*(*int32)(unsafe.Add(a, uint32(l0))) = q
	if q == 0 {
		al = 5
		goto c
	}
	m.StepsLeft = c - 1
	d = Fn1061(m, 448)
	a = m.M
	c = m.StepsLeft
	if d != 0 {
		goto Y
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = 0
	al = 3
	goto c
T:
	c7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aY = *(*int32)(unsafe.Add(a, uint32(l2)+100))
	aZ = *(*int32)(unsafe.Add(a, uint32(l2)+104))
	*(*int32)(unsafe.Add(a, uint32(B)+284)) = 0
	X = *(*int32)(unsafe.Add(a, uint32(G)))
	Y = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if 4 <= uint32(aY) {
		goto Z
	}
	a0 = aY
aa:
	a1 = 3
	if uint32(a1) <= uint32(aZ) {
		goto ab
	}
	a2 = aZ
ac:
	a3 = B + 284
	c8 = m.G0
	b = c8 - 2528
	m.G0 = b
	am = base.I32_wrap_i64(base.I64_extend_i32_u(int32(1)) * base.I64_extend_i32_u(int32(536)))
	m.StepsLeft = c - 1
	q = Fn1061(m, am)
	a = m.M
	c = m.StepsLeft
	if q == 0 {
		goto A
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(q-4))))
	a4 = 0
	if base.B2i32(c9&3 == a4)|base.B2i32(am == a4) != 0 {
		goto A
	}
	base.MemoryFill(m, q, int32(0), am)
A:
	if q == 0 {
		goto ad
	}
	*(*int32)(unsafe.Add(a, uint32(q))) = 1314014720
	m.StepsLeft = c - 1
	u = Fn9905(m, q+8)
	a = m.M
	c = m.StepsLeft
	a5 = 0
	*(*int32)(unsafe.Add(a, uint32(q)+528)) = a5
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = 25837860
	if X == a5 {
		goto ae
	}
	if -1 <= Y {
		goto af
	}
	dc = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+2468)) = uint16(dc)
	*(*int64)(unsafe.Add(a, uint32(b)+2476)) = 0
B:
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = X
	g = b + 280
	Z = 0
	m.StepsLeft = c - 1
	I = Fn8485(m, b+244, c7, Z, Z, Z)
	a = m.M
	c = m.StepsLeft
	dd = m.G0
	ao = dd - 528
	m.G0 = ao
	m.StepsLeft = c - 1
	A = Fn9905(m, ao)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	f = Fn9905(m, g)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+520)) = Z
	a8 = 8
	m.StepsLeft = c - 1
	Fn9541(m, f+a8, A+a8)
	a = m.M
	c = m.StepsLeft
	a9 = 240
	m.StepsLeft = c - 1
	Fn9541(m, f+a9, A+a9)
	a = m.M
	c = m.StepsLeft
	de = *(*int32)(unsafe.Add(a, uint32(A)+480))
	*(*int32)(unsafe.Add(a, uint32(f)+480)) = de
	fF = *(*int64)(unsafe.Add(a, uint32(A)+472))
	*(*int64)(unsafe.Add(a, uint32(f)+472)) = fF
	J = f + 488
	ba = 484
	o = f + ba
	v = A + ba
	if o == v {
		goto d
	}
	c3 = 488
	K = A + c3
	C = f + c3
	df = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if df != 2 {
		goto e
	}
	L = *(*int32)(unsafe.Add(a, uint32(o)+28))
	if L == 0 {
		goto e
	}
	ap = *(*int32)(unsafe.Add(a, uint32(L)+8))
	bb = 0
	if base.B2i32(ap == bb)|base.B2i32(ap == 25542640) == bb {
		goto ag
	}
ah:
	aq = *(*int32)(unsafe.Add(a, uint32(L)+4))
	bc = 0
	if base.B2i32(aq == bc)|base.B2i32(aq == 25542640) == bc {
		goto ai
	}
aj:
	if L == 25542640 {
		goto e
	}
	m.StepsLeft = c - 1
	Fn1062(m, L)
	a = m.M
	c = m.StepsLeft
e:
	dg = 0
	*(*uint8)(unsafe.Add(a, uint32(C))) = uint8(dg)
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	switch dh {
	case 0:
		goto d
	case 1:
		goto ak
	case 2:
		goto al
	default:
	}
	m.StepsLeft = c - 1
	Fn10872(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	a0 = 1
	goto aa
ab:
	a2 = a1
	goto ac
a:
	m.G0 = b + 2528
	fE = *(*int32)(unsafe.Add(a, uint32(B)+284))
	if fE <= 0 {
		goto X
	}
	goto U
ad:
	*(*int32)(unsafe.Add(a, uint32(a3))) = 7
	goto a
ae:
	da = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+2468)) = uint16(da)
	goto B
af:
	if Y == -1 {
		goto am
	}
	H = Y
an:
	if H <= 1023 {
		goto ao
	}
	*(*int32)(unsafe.Add(a, uint32(b)+2472)) = H
	a7 = 65512
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+2480)) = X
	*(*uint16)(unsafe.Add(a, uint32(b)+2468)) = uint16(a7)
	*(*int32)(unsafe.Add(a, uint32(b)+2476)) = H + base.B2i32(Y == -1)
	goto B
am:
	an = 0
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a6 = an + 2
	db = int32(*(*uint16)(unsafe.Add(a, uint32(an+X))))
	if db != 0 {
		an = a6
		goto aq
	}
	H = (a6 - 2) >> 1
	goto an
ao:
	a7 = H<<5 | 8
	goto ap
C:
	if o != I {
		goto ar
	}
as:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(f)+196)))
	if dr != 2 {
		goto f
	}
	O = *(*int32)(unsafe.Add(a, uint32(f)+220))
	if O == 0 {
		goto f
	}
	at = *(*int32)(unsafe.Add(a, uint32(O)+8))
	bf = 0
	if base.B2i32(at == bf)|base.B2i32(at == 25542640) == bf {
		goto at
	}
au:
	au = *(*int32)(unsafe.Add(a, uint32(O)+4))
	bg = 0
	if base.B2i32(au == bg)|base.B2i32(au == 25542640) == bg {
		goto av
	}
aw:
	if O == 25542640 {
		goto f
	}
	m.StepsLeft = c - 1
	Fn1062(m, O)
	a = m.M
	c = m.StepsLeft
f:
	ds = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+196)) = uint8(ds)
	m.StepsLeft = c - 1
	Fn8478(m, f+196, J)
	a = m.M
	c = m.StepsLeft
	bh = f + 428
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(f)+428)))
	if dt != 2 {
		goto g
	}
	P = *(*int32)(unsafe.Add(a, uint32(f)+452))
	if P == 0 {
		goto g
	}
	av = *(*int32)(unsafe.Add(a, uint32(P)+8))
	bi = 0
	if base.B2i32(av == bi)|base.B2i32(av == 25542640) == bi {
		goto ax
	}
ay:
	aw = *(*int32)(unsafe.Add(a, uint32(P)+4))
	bj = 0
	if base.B2i32(aw == bj)|base.B2i32(aw == 25542640) == bj {
		goto az
	}
aA:
	if P == 25542640 {
		goto g
	}
	m.StepsLeft = c - 1
	Fn1062(m, P)
	a = m.M
	c = m.StepsLeft
g:
	bk = 0
	*(*uint8)(unsafe.Add(a, uint32(bh))) = uint8(bk)
	m.StepsLeft = c - 1
	Fn8478(m, bh, J)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9909(m, A)
	a = m.M
	c = m.StepsLeft
	m.G0 = ao + 528
	bl = b + 8
	m.StepsLeft = c - 1
	Fn9852(m, bl, b+2464, b+2392, a3)
	a = m.M
	c = m.StepsLeft
	e = b + 808
	m.StepsLeft = c - 1
	du = Fn9540(m, b+816, b+288)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	dv = Fn9540(m, b+1048, b+520)
	a = m.M
	c = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(e)+488)) = uint8(bk)
	*(*int32)(unsafe.Add(a, uint32(e)+484)) = 25543456
	dw = *(*int32)(unsafe.Add(a, uint32(g)+480))
	*(*int32)(unsafe.Add(a, uint32(e)+480)) = dw
	fL = *(*int64)(unsafe.Add(a, uint32(g)+472))
	*(*int64)(unsafe.Add(a, uint32(e)+472)) = fL
	D = b + 1296
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(g)+488)))
	switch dx {
	case 0:
		goto h
	case 1:
		goto aB
	case 2:
		goto aC
	default:
	}
	m.StepsLeft = c - 1
	Fn10871(m, 8630079)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto C
ag:
	m.StepsLeft = c - 1
	Fn1062(m, ap)
	a = m.M
	c = m.StepsLeft
	goto ah
ai:
	m.StepsLeft = c - 1
	Fn1062(m, aq)
	a = m.M
	c = m.StepsLeft
	goto aj
ak:
	fH = *(*int64)(unsafe.Add(a, uint32(K)+24))
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = fH
	fI = *(*int64)(unsafe.Add(a, uint32(K)+16))
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = fI
	fJ = *(*int64)(unsafe.Add(a, uint32(K)+8))
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = fJ
	fK = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(C))) = fK
	goto d
al:
	di = *(*int32)(unsafe.Add(a, uint32(v)+28))
	dj = 2
	*(*uint8)(unsafe.Add(a, uint32(o)+4)) = uint8(dj)
	*(*int32)(unsafe.Add(a, uint32(o)+28)) = di
	dk = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+4)) = uint8(dk)
	dl = *(*int32)(unsafe.Add(a, uint32(v)+13))
	*(*int32)(unsafe.Add(a, uint32(o)+13)) = dl
	fG = *(*int64)(unsafe.Add(a, uint32(v)+5))
	*(*int64)(unsafe.Add(a, uint32(o)+5)) = fG
	dm = *(*int32)(unsafe.Add(a, uint32(v)+17))
	*(*int32)(unsafe.Add(a, uint32(o)+17)) = dm
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(v)+21)))
	*(*uint16)(unsafe.Add(a, uint32(o)+21)) = uint16(dn)
	do = *(*int32)(unsafe.Add(a, uint32(v)+23))
	*(*int32)(unsafe.Add(a, uint32(o)+23)) = do
	goto C
ar:
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	if dp != 2 {
		goto i
	}
	N = *(*int32)(unsafe.Add(a, uint32(f)+512))
	if N == 0 {
		goto i
	}
	ar = *(*int32)(unsafe.Add(a, uint32(N)+8))
	bd = 0
	if base.B2i32(ar == bd)|base.B2i32(ar == 25542640) == bd {
		goto aD
	}
aE:
	as = *(*int32)(unsafe.Add(a, uint32(N)+4))
	be = 0
	if base.B2i32(as == be)|base.B2i32(as == 25542640) == be {
		goto aF
	}
aG:
	if N == 25542640 {
		goto i
	}
	m.StepsLeft = c - 1
	Fn1062(m, N)
	a = m.M
	c = m.StepsLeft
i:
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(J))) = uint8(dq)
	m.StepsLeft = c - 1
	Fn8478(m, J, I+4)
	a = m.M
	c = m.StepsLeft
	goto as
aD:
	m.StepsLeft = c - 1
	Fn1062(m, ar)
	a = m.M
	c = m.StepsLeft
	goto aE
aF:
	m.StepsLeft = c - 1
	Fn1062(m, as)
	a = m.M
	c = m.StepsLeft
	goto aG
at:
	m.StepsLeft = c - 1
	Fn1062(m, at)
	a = m.M
	c = m.StepsLeft
	goto au
av:
	m.StepsLeft = c - 1
	Fn1062(m, au)
	a = m.M
	c = m.StepsLeft
	goto aw
ax:
	m.StepsLeft = c - 1
	Fn1062(m, av)
	a = m.M
	c = m.StepsLeft
	goto ay
az:
	m.StepsLeft = c - 1
	Fn1062(m, aw)
	a = m.M
	c = m.StepsLeft
	goto aA
h:
	dD = *(*int32)(unsafe.Add(a, uint32(g)+520))
	*(*int32)(unsafe.Add(a, uint32(e)+520)) = dD
	*(*int32)(unsafe.Add(a, uint32(g)+520)) = 0
	m.StepsLeft = c - 1
	Fn9541(m, du, bl)
	a = m.M
	c = m.StepsLeft
	dE = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+472)) = uint8(dE)
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(e)+196)))
	if dF != 2 {
		goto j
	}
	Q = *(*int32)(unsafe.Add(a, uint32(e)+220))
	if Q == 0 {
		goto j
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	bm = 0
	if base.B2i32(ax == bm)|base.B2i32(ax == 25542640) == bm {
		goto aH
	}
aI:
	ay = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	bn = 0
	if base.B2i32(ay == bn)|base.B2i32(ay == 25542640) == bn {
		goto aJ
	}
aK:
	if Q == 25542640 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, Q)
	a = m.M
	c = m.StepsLeft
j:
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+196)) = uint8(dG)
	m.StepsLeft = c - 1
	Fn8478(m, b+1004, D)
	a = m.M
	c = m.StepsLeft
	bo = b + 1236
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(e)+428)))
	if dH != 2 {
		goto k
	}
	R = *(*int32)(unsafe.Add(a, uint32(e)+452))
	if R == 0 {
		goto k
	}
	az = *(*int32)(unsafe.Add(a, uint32(R)+8))
	bp = 0
	if base.B2i32(az == bp)|base.B2i32(az == 25542640) == bp {
		goto aL
	}
aM:
	aA = *(*int32)(unsafe.Add(a, uint32(R)+4))
	bq = 0
	if base.B2i32(aA == bq)|base.B2i32(aA == 25542640) == bq {
		goto aN
	}
aO:
	if R == 25542640 {
		goto k
	}
	m.StepsLeft = c - 1
	Fn1062(m, R)
	a = m.M
	c = m.StepsLeft
k:
	aB = 0
	*(*uint8)(unsafe.Add(a, uint32(bo))) = uint8(aB)
	m.StepsLeft = c - 1
	Fn8478(m, bo, D)
	a = m.M
	c = m.StepsLeft
	br = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+1360)) = br
	*(*int32)(unsafe.Add(a, uint32(b)+1372)) = br
	dI = *(*int32)(unsafe.Add(a, uint32(b)+828))
	*(*int32)(unsafe.Add(a, uint32(b)+1356)) = dI
	fS = *(*int64)(unsafe.Add(a, uint32(b)+820))
	*(*int64)(unsafe.Add(a, uint32(b)+1348)) = fS
	bs = *(*int32)(unsafe.Add(a, uint32(b)+836))
	*(*int32)(unsafe.Add(a, uint32(b)+836)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = bs
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(b)+840)))
	*(*uint16)(unsafe.Add(a, uint32(b)+1368)) = uint16(bt)
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+842)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1370)) = uint8(bu)
	bv = *(*int32)(unsafe.Add(a, uint32(b)+848))
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = aB
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = bv
	bw = int32(*(*uint16)(unsafe.Add(a, uint32(b)+852)))
	*(*uint16)(unsafe.Add(a, uint32(b)+1380)) = uint16(bw)
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+854)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1382)) = uint8(bx)
	by = b + 1384
	base.MemoryCopy(m, by, b+856, int32(69))
	aC = *(*int32)(unsafe.Add(a, uint32(b)+928))
	*(*int32)(unsafe.Add(a, uint32(b)+1456)) = aC
	bz = 1
	bA = aC - bz
	if uint32(bA) <= uint32(bz) {
		goto aP
	}
aQ:
	fT = *(*int64)(unsafe.Add(a, uint32(b)+944))
	*(*int64)(unsafe.Add(a, uint32(b)+1472)) = fT
	fU = *(*int64)(unsafe.Add(a, uint32(b)+936))
	*(*int64)(unsafe.Add(a, uint32(b)+1464)) = fU
	bB = *(*int32)(unsafe.Add(a, uint32(b)+952))
	*(*int32)(unsafe.Add(a, uint32(b)+1480)) = bB
	bC = *(*int32)(unsafe.Add(a, uint32(b)+956))
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(b)+956)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1484)) = bC
	bD = *(*int32)(unsafe.Add(a, uint32(b)+960))
	*(*int32)(unsafe.Add(a, uint32(b)+1488)) = bD
	bE = *(*int32)(unsafe.Add(a, uint32(b)+964))
	*(*int32)(unsafe.Add(a, uint32(b)+964)) = ab
	*(*int32)(unsafe.Add(a, uint32(b)+1492)) = bE
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(b)+968)))
	*(*uint16)(unsafe.Add(a, uint32(b)+1496)) = uint16(bF)
	bG = *(*int32)(unsafe.Add(a, uint32(b)+972))
	*(*int32)(unsafe.Add(a, uint32(b)+1500)) = bG
	bH = *(*int32)(unsafe.Add(a, uint32(b)+976))
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = bH
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(b)+980)))
	*(*uint16)(unsafe.Add(a, uint32(b)+1508)) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = ab
	bJ = *(*int32)(unsafe.Add(a, uint32(b)+984))
	*(*int32)(unsafe.Add(a, uint32(b)+1512)) = bJ
	dK = *(*int32)(unsafe.Add(a, uint32(b)+996))
	*(*int32)(unsafe.Add(a, uint32(b)+1524)) = dK
	fV = *(*int64)(unsafe.Add(a, uint32(b)+988))
	*(*int64)(unsafe.Add(a, uint32(b)+1516)) = fV
	*(*uint8)(unsafe.Add(a, uint32(b)+1532)) = uint8(ab)
	*(*int32)(unsafe.Add(a, uint32(b)+1528)) = 25543456
	w = b + 1532
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1004)))
	switch dL {
	case 0:
		goto l
	case 1:
		goto aR
	case 2:
		goto aS
	default:
	}
b:
	m.StepsLeft = c - 1
	Fn10871(m, 8630079)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aB:
	aa = b + 768
	fO = *(*int64)(unsafe.Add(a, uint32(aa)+24))
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = fO
	fP = *(*int64)(unsafe.Add(a, uint32(aa)+16))
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = fP
	fQ = *(*int64)(unsafe.Add(a, uint32(aa)+8))
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = fQ
	fR = *(*int64)(unsafe.Add(a, uint32(aa)))
	*(*int64)(unsafe.Add(a, uint32(D))) = fR
	goto h
aC:
	dy = 2
	*(*uint8)(unsafe.Add(a, uint32(e)+488)) = uint8(dy)
	dz = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+488)) = uint8(dz)
	dA = *(*int32)(unsafe.Add(a, uint32(g)+512))
	*(*int32)(unsafe.Add(a, uint32(e)+512)) = dA
	fM = *(*int64)(unsafe.Add(a, uint32(g)+489))
	*(*int64)(unsafe.Add(a, uint32(e)+489)) = fM
	fN = *(*int64)(unsafe.Add(a, uint32(g)+497))
	*(*int64)(unsafe.Add(a, uint32(e)+497)) = fN
	dB = int32(*(*uint16)(unsafe.Add(a, uint32(g)+505)))
	*(*uint16)(unsafe.Add(a, uint32(e)+505)) = uint16(dB)
	dC = *(*int32)(unsafe.Add(a, uint32(g)+507))
	*(*int32)(unsafe.Add(a, uint32(e)+507)) = dC
	goto h
aH:
	m.StepsLeft = c - 1
	Fn1062(m, ax)
	a = m.M
	c = m.StepsLeft
	goto aI
aJ:
	m.StepsLeft = c - 1
	Fn1062(m, ay)
	a = m.M
	c = m.StepsLeft
	goto aK
aL:
	m.StepsLeft = c - 1
	Fn1062(m, az)
	a = m.M
	c = m.StepsLeft
	goto aM
aN:
	m.StepsLeft = c - 1
	Fn1062(m, aA)
	a = m.M
	c = m.StepsLeft
	goto aO
aP:
	dJ = *(*int32)(unsafe.Add(a, uint32(b)+932))
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = dJ
	*(*int32)(unsafe.Add(a, uint32(b)+932)) = 0
	goto aQ
m:
	*(*int32)(unsafe.Add(a, uint32(b)+1856)) = 0
	*(*int32)(unsafe.Add(a, uint32(b)+2384)) = b4
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = a2
	E = b + 1864
	m.StepsLeft = c - 1
	Fn9541(m, u+8, b+1872)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn9541(m, u+240, b+2104)
	a = m.M
	c = m.StepsLeft
	ey = *(*int32)(unsafe.Add(a, uint32(E)+480))
	*(*int32)(unsafe.Add(a, uint32(u)+480)) = ey
	gL = *(*int64)(unsafe.Add(a, uint32(E)+472))
	*(*int64)(unsafe.Add(a, uint32(u)+472)) = gL
	r = u + 484
	z = b + 2348
	if r == z {
		goto n
	}
	S = b + 2352
	F = u + 488
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	if ez != 2 {
		goto o
	}
	T = *(*int32)(unsafe.Add(a, uint32(r)+28))
	if T == 0 {
		goto o
	}
	aF = *(*int32)(unsafe.Add(a, uint32(T)+8))
	cf = 0
	if base.B2i32(aF == cf)|base.B2i32(aF == 25542640) == cf {
		goto aT
	}
aU:
	aG = *(*int32)(unsafe.Add(a, uint32(T)+4))
	cg = 0
	if base.B2i32(aG == cg)|base.B2i32(aG == 25542640) == cg {
		goto aV
	}
aW:
	if T == 25542640 {
		goto o
	}
	m.StepsLeft = c - 1
	Fn1062(m, T)
	a = m.M
	c = m.StepsLeft
o:
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(F))) = uint8(eA)
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(S))))
	switch eB {
	case 0:
		goto n
	case 1:
		goto aX
	case 2:
		goto aY
	default:
	}
	m.StepsLeft = c - 1
	Fn10872(m)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	ak = b + 2352
	gH = *(*int64)(unsafe.Add(a, uint32(y)+24))
	*(*int64)(unsafe.Add(a, uint32(ak)+24)) = gH
	gI = *(*int64)(unsafe.Add(a, uint32(y)+16))
	*(*int64)(unsafe.Add(a, uint32(ak)+16)) = gI
	gJ = *(*int64)(unsafe.Add(a, uint32(y)+8))
	*(*int64)(unsafe.Add(a, uint32(ak)+8)) = gJ
	gK = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(ak))) = gK
	goto m
l:
	dR = *(*int32)(unsafe.Add(a, uint32(b)+1060))
	*(*int32)(unsafe.Add(a, uint32(b)+1588)) = dR
	f2 = *(*int64)(unsafe.Add(a, uint32(b)+1052))
	*(*int64)(unsafe.Add(a, uint32(b)+1580)) = f2
	bK = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+1592)) = bK
	bL = *(*int32)(unsafe.Add(a, uint32(b)+1068))
	bM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1068)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = bL
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1072)))
	*(*uint16)(unsafe.Add(a, uint32(b)+1600)) = uint16(bN)
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1074)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1602)) = uint8(bO)
	*(*int32)(unsafe.Add(a, uint32(b)+1604)) = bK
	bP = *(*int32)(unsafe.Add(a, uint32(b)+1080))
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = bP
	bQ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1084)))
	*(*uint16)(unsafe.Add(a, uint32(b)+1612)) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(b)+1080)) = bM
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1086)))
	*(*uint8)(unsafe.Add(a, uint32(b)+1614)) = uint8(bR)
	bS = b + 1616
	base.MemoryCopy(m, bS, b+1088, int32(69))
	aD = *(*int32)(unsafe.Add(a, uint32(b)+1160))
	*(*int32)(unsafe.Add(a, uint32(b)+1688)) = aD
	bT = 1
	bU = aD - bT
	if uint32(bU) <= uint32(bT) {
		goto a0
	}
a1:
	f3 = *(*int64)(unsafe.Add(a, uint32(b)+1176))
	*(*int64)(unsafe.Add(a, uint32(b)+1704)) = f3
	f4 = *(*int64)(unsafe.Add(a, uint32(b)+1168))
	*(*int64)(unsafe.Add(a, uint32(b)+1696)) = f4
	bV = *(*int32)(unsafe.Add(a, uint32(b)+1184))
	*(*int32)(unsafe.Add(a, uint32(b)+1712)) = bV
	bW = *(*int32)(unsafe.Add(a, uint32(b)+1188))
	ad = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1188)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+1716)) = bW
	bX = *(*int32)(unsafe.Add(a, uint32(b)+1192))
	*(*int32)(unsafe.Add(a, uint32(b)+1720)) = bX
	bY = *(*int32)(unsafe.Add(a, uint32(b)+1196))
	*(*int32)(unsafe.Add(a, uint32(b)+1196)) = ad
	*(*int32)(unsafe.Add(a, uint32(b)+1724)) = bY
	bZ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1200)))
	*(*uint16)(unsafe.Add(a, uint32(b)+1728)) = uint16(bZ)
	b0 = *(*int32)(unsafe.Add(a, uint32(b)+1204))
	*(*int32)(unsafe.Add(a, uint32(b)+1732)) = b0
	b1 = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	*(*int32)(unsafe.Add(a, uint32(b)+1736)) = b1
	b2 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1212)))
	*(*uint16)(unsafe.Add(a, uint32(b)+1740)) = uint16(b2)
	*(*int32)(unsafe.Add(a, uint32(b)+1208)) = ad
	b3 = *(*int32)(unsafe.Add(a, uint32(b)+1216))
	*(*int32)(unsafe.Add(a, uint32(b)+1744)) = b3
	dT = *(*int32)(unsafe.Add(a, uint32(b)+1228))
	*(*int32)(unsafe.Add(a, uint32(b)+1756)) = dT
	f5 = *(*int64)(unsafe.Add(a, uint32(b)+1220))
	*(*int64)(unsafe.Add(a, uint32(b)+1748)) = f5
	*(*uint8)(unsafe.Add(a, uint32(b)+1764)) = uint8(ad)
	*(*int32)(unsafe.Add(a, uint32(b)+1760)) = 25543456
	x = b + 1764
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1236)))
	switch dU {
	case 0:
		goto p
	case 1:
		goto a2
	case 2:
		goto a3
	default:
		goto b
	}
aR:
	ac = b + 1004
	fY = *(*int64)(unsafe.Add(a, uint32(ac)+24))
	*(*int64)(unsafe.Add(a, uint32(w)+24)) = fY
	fZ = *(*int64)(unsafe.Add(a, uint32(ac)+16))
	*(*int64)(unsafe.Add(a, uint32(w)+16)) = fZ
	f0 = *(*int64)(unsafe.Add(a, uint32(ac)+8))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = f0
	f1 = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(w))) = f1
	goto l
aS:
	dM = *(*int32)(unsafe.Add(a, uint32(b)+1028))
	*(*int32)(unsafe.Add(a, uint32(b)+1556)) = dM
	dN = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+1532)) = uint8(dN)
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1004)) = uint8(dO)
	fW = *(*int64)(unsafe.Add(a, uint32(b)+1005))
	*(*int64)(unsafe.Add(a, uint32(b)+1533)) = fW
	fX = *(*int64)(unsafe.Add(a, uint32(b)+1013))
	*(*int64)(unsafe.Add(a, uint32(b)+1541)) = fX
	dP = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1021)))
	*(*uint16)(unsafe.Add(a, uint32(b)+1549)) = uint16(dP)
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+1023))
	*(*int32)(unsafe.Add(a, uint32(b)+1551)) = dQ
	goto l
a0:
	dS = *(*int32)(unsafe.Add(a, uint32(b)+1164))
	*(*int32)(unsafe.Add(a, uint32(b)+1692)) = dS
	*(*int32)(unsafe.Add(a, uint32(b)+1164)) = 0
	goto a1
p:
	d0 = *(*int32)(unsafe.Add(a, uint32(b)+1288))
	*(*int32)(unsafe.Add(a, uint32(b)+1816)) = d0
	gc = *(*int64)(unsafe.Add(a, uint32(b)+1280))
	*(*int64)(unsafe.Add(a, uint32(b)+1808)) = gc
	d1 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1824)) = uint8(d1)
	*(*int32)(unsafe.Add(a, uint32(b)+1820)) = 25543456
	y = b + 1824
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1296)))
	switch d2 {
	case 0:
		goto q
	case 1:
		goto a4
	case 2:
		goto a5
	default:
		goto b
	}
a2:
	ae = b + 1236
	f8 = *(*int64)(unsafe.Add(a, uint32(ae)+24))
	*(*int64)(unsafe.Add(a, uint32(x)+24)) = f8
	f9 = *(*int64)(unsafe.Add(a, uint32(ae)+16))
	*(*int64)(unsafe.Add(a, uint32(x)+16)) = f9
	ga = *(*int64)(unsafe.Add(a, uint32(ae)+8))
	*(*int64)(unsafe.Add(a, uint32(x)+8)) = ga
	gb = *(*int64)(unsafe.Add(a, uint32(ae)))
	*(*int64)(unsafe.Add(a, uint32(x))) = gb
	goto p
a3:
	dV = *(*int32)(unsafe.Add(a, uint32(b)+1260))
	*(*int32)(unsafe.Add(a, uint32(b)+1788)) = dV
	dW = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+1764)) = uint8(dW)
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1236)) = uint8(dX)
	f6 = *(*int64)(unsafe.Add(a, uint32(b)+1237))
	*(*int64)(unsafe.Add(a, uint32(b)+1765)) = f6
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+1245))
	*(*int64)(unsafe.Add(a, uint32(b)+1773)) = f7
	dY = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1253)))
	*(*uint16)(unsafe.Add(a, uint32(b)+1781)) = uint16(dY)
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+1255))
	*(*int32)(unsafe.Add(a, uint32(b)+1783)) = dZ
	goto p
q:
	b4 = *(*int32)(unsafe.Add(a, uint32(b)+1328))
	*(*int32)(unsafe.Add(a, uint32(b)+1856)) = b4
	aE = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1328)) = aE
	*(*int32)(unsafe.Add(a, uint32(b)+1812)) = a0
	*(*uint8)(unsafe.Add(a, uint32(b)+1898)) = uint8(bu)
	*(*uint16)(unsafe.Add(a, uint32(b)+1896)) = uint16(bt)
	*(*int32)(unsafe.Add(a, uint32(b)+1892)) = bs
	b5 = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+1888)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+1364)) = aE
	*(*uint8)(unsafe.Add(a, uint32(b)+1910)) = uint8(bx)
	*(*uint16)(unsafe.Add(a, uint32(b)+1908)) = uint16(bw)
	*(*int32)(unsafe.Add(a, uint32(b)+1904)) = bv
	*(*int32)(unsafe.Add(a, uint32(b)+1900)) = b5
	*(*int32)(unsafe.Add(a, uint32(b)+1376)) = aE
	b6 = b + 1348
	gj = *(*int64)(unsafe.Add(a, uint32(b6)))
	*(*int64)(unsafe.Add(a, uint32(b)+1876)) = gj
	d8 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+1884)) = d8
	base.MemoryCopy(m, b+1912, by, int32(69))
	*(*int32)(unsafe.Add(a, uint32(b)+1984)) = aC
	if uint32(bA) <= 1 {
		goto a6
	}
a7:
	*(*int32)(unsafe.Add(a, uint32(b)+2016)) = bD
	*(*int32)(unsafe.Add(a, uint32(b)+2012)) = bC
	*(*int32)(unsafe.Add(a, uint32(b)+2008)) = bB
	ag = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1484)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+2028)) = bG
	*(*uint16)(unsafe.Add(a, uint32(b)+2024)) = uint16(bF)
	*(*int32)(unsafe.Add(a, uint32(b)+2020)) = bE
	*(*int32)(unsafe.Add(a, uint32(b)+1492)) = ag
	*(*int32)(unsafe.Add(a, uint32(b)+2040)) = bJ
	*(*uint16)(unsafe.Add(a, uint32(b)+2036)) = uint16(bI)
	*(*int32)(unsafe.Add(a, uint32(b)+2032)) = bH
	*(*int32)(unsafe.Add(a, uint32(b)+1504)) = ag
	b7 = b + 1464
	gk = *(*int64)(unsafe.Add(a, uint32(b7)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2000)) = gk
	gl = *(*int64)(unsafe.Add(a, uint32(b7)))
	*(*int64)(unsafe.Add(a, uint32(b)+1992)) = gl
	b8 = b + 1516
	gm = *(*int64)(unsafe.Add(a, uint32(b8)))
	*(*int64)(unsafe.Add(a, uint32(b)+2044)) = gm
	ea = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+2052)) = ea
	*(*uint8)(unsafe.Add(a, uint32(b)+2060)) = uint8(ag)
	*(*int32)(unsafe.Add(a, uint32(b)+2056)) = 25543456
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1532)))
	switch eb {
	case 0:
		goto r
	case 1:
		goto a8
	case 2:
		goto a9
	default:
		goto b
	}
a4:
	af = b + 1296
	gf = *(*int64)(unsafe.Add(a, uint32(af)+24))
	*(*int64)(unsafe.Add(a, uint32(y)+24)) = gf
	gg = *(*int64)(unsafe.Add(a, uint32(af)+16))
	*(*int64)(unsafe.Add(a, uint32(y)+16)) = gg
	gh = *(*int64)(unsafe.Add(a, uint32(af)+8))
	*(*int64)(unsafe.Add(a, uint32(y)+8)) = gh
	gi = *(*int64)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(y))) = gi
	goto q
a5:
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+1320))
	*(*int32)(unsafe.Add(a, uint32(b)+1848)) = d3
	d4 = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+1824)) = uint8(d4)
	d5 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1296)) = uint8(d5)
	gd = *(*int64)(unsafe.Add(a, uint32(b)+1297))
	*(*int64)(unsafe.Add(a, uint32(b)+1825)) = gd
	ge = *(*int64)(unsafe.Add(a, uint32(b)+1305))
	*(*int64)(unsafe.Add(a, uint32(b)+1833)) = ge
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1313)))
	*(*uint16)(unsafe.Add(a, uint32(b)+1841)) = uint16(d6)
	d7 = *(*int32)(unsafe.Add(a, uint32(b)+1315))
	*(*int32)(unsafe.Add(a, uint32(b)+1843)) = d7
	goto q
a6:
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+1460))
	*(*int32)(unsafe.Add(a, uint32(b)+1988)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+1460)) = 0
	goto a7
r:
	*(*uint8)(unsafe.Add(a, uint32(b)+2130)) = uint8(bO)
	*(*uint16)(unsafe.Add(a, uint32(b)+2128)) = uint16(bN)
	*(*int32)(unsafe.Add(a, uint32(b)+2124)) = bL
	b9 = 25879776
	*(*int32)(unsafe.Add(a, uint32(b)+2120)) = b9
	ca = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1596)) = ca
	*(*uint8)(unsafe.Add(a, uint32(b)+2142)) = uint8(bR)
	*(*uint16)(unsafe.Add(a, uint32(b)+2140)) = uint16(bQ)
	*(*int32)(unsafe.Add(a, uint32(b)+2136)) = bP
	*(*int32)(unsafe.Add(a, uint32(b)+2132)) = b9
	*(*int32)(unsafe.Add(a, uint32(b)+1608)) = ca
	cb = b + 1580
	eh = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+2116)) = eh
	gu = *(*int64)(unsafe.Add(a, uint32(cb)))
	*(*int64)(unsafe.Add(a, uint32(b)+2108)) = gu
	base.MemoryCopy(m, b+2144, bS, int32(69))
	*(*int32)(unsafe.Add(a, uint32(b)+2216)) = aD
	if uint32(bU) <= 1 {
		goto ba
	}
bb:
	*(*int32)(unsafe.Add(a, uint32(b)+2248)) = bX
	*(*int32)(unsafe.Add(a, uint32(b)+2244)) = bW
	*(*int32)(unsafe.Add(a, uint32(b)+2240)) = bV
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1716)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2260)) = b0
	*(*uint16)(unsafe.Add(a, uint32(b)+2256)) = uint16(bZ)
	*(*int32)(unsafe.Add(a, uint32(b)+2252)) = bY
	*(*int32)(unsafe.Add(a, uint32(b)+1724)) = ai
	*(*int32)(unsafe.Add(a, uint32(b)+2272)) = b3
	*(*uint16)(unsafe.Add(a, uint32(b)+2268)) = uint16(b2)
	*(*int32)(unsafe.Add(a, uint32(b)+2264)) = b1
	*(*int32)(unsafe.Add(a, uint32(b)+1736)) = ai
	cc = b + 1696
	gv = *(*int64)(unsafe.Add(a, uint32(cc)+8))
	*(*int64)(unsafe.Add(a, uint32(b)+2232)) = gv
	gw = *(*int64)(unsafe.Add(a, uint32(cc)))
	*(*int64)(unsafe.Add(a, uint32(b)+2224)) = gw
	cd = b + 1748
	gx = *(*int64)(unsafe.Add(a, uint32(cd)))
	*(*int64)(unsafe.Add(a, uint32(b)+2276)) = gx
	ej = *(*int32)(unsafe.Add(a, uint32(cd)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+2284)) = ej
	*(*uint8)(unsafe.Add(a, uint32(b)+2292)) = uint8(ai)
	*(*int32)(unsafe.Add(a, uint32(b)+2288)) = 25543456
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1764)))
	switch ek {
	case 0:
		goto s
	case 1:
		goto bc
	case 2:
		goto bd
	default:
		goto b
	}
a8:
	ah = b + 2060
	gq = *(*int64)(unsafe.Add(a, uint32(w)+24))
	*(*int64)(unsafe.Add(a, uint32(ah)+24)) = gq
	gr = *(*int64)(unsafe.Add(a, uint32(w)+16))
	*(*int64)(unsafe.Add(a, uint32(ah)+16)) = gr
	gs = *(*int64)(unsafe.Add(a, uint32(w)+8))
	*(*int64)(unsafe.Add(a, uint32(ah)+8)) = gs
	gt = *(*int64)(unsafe.Add(a, uint32(w)))
	*(*int64)(unsafe.Add(a, uint32(ah))) = gt
	goto r
a9:
	ec = *(*int32)(unsafe.Add(a, uint32(b)+1556))
	*(*int32)(unsafe.Add(a, uint32(b)+2084)) = ec
	ed = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+2060)) = uint8(ed)
	ee = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1532)) = uint8(ee)
	gn = *(*int64)(unsafe.Add(a, uint32(b)+1533))
	*(*int64)(unsafe.Add(a, uint32(b)+2061)) = gn
	gp = *(*int64)(unsafe.Add(a, uint32(b)+1541))
	*(*int64)(unsafe.Add(a, uint32(b)+2069)) = gp
	ef = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1549)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2077)) = uint16(ef)
	eg = *(*int32)(unsafe.Add(a, uint32(b)+1551))
	*(*int32)(unsafe.Add(a, uint32(b)+2079)) = eg
	goto r
ba:
	ei = *(*int32)(unsafe.Add(a, uint32(b)+1692))
	*(*int32)(unsafe.Add(a, uint32(b)+2220)) = ei
	*(*int32)(unsafe.Add(a, uint32(b)+1692)) = 0
	goto bb
s:
	eq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+2352)) = uint8(eq)
	*(*int32)(unsafe.Add(a, uint32(b)+2348)) = 25543456
	ce = b + 1808
	er = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+2344)) = er
	gE = *(*int64)(unsafe.Add(a, uint32(ce)))
	*(*int64)(unsafe.Add(a, uint32(b)+2336)) = gE
	es = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1824)))
	switch es {
	case 0:
		goto m
	case 1:
		goto aZ
	case 2:
		goto be
	default:
		goto b
	}
bc:
	aj = b + 2292
	gA = *(*int64)(unsafe.Add(a, uint32(x)+24))
	*(*int64)(unsafe.Add(a, uint32(aj)+24)) = gA
	gB = *(*int64)(unsafe.Add(a, uint32(x)+16))
	*(*int64)(unsafe.Add(a, uint32(aj)+16)) = gB
	gC = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(aj)+8)) = gC
	gD = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(aj))) = gD
	goto s
bd:
	el = *(*int32)(unsafe.Add(a, uint32(b)+1788))
	*(*int32)(unsafe.Add(a, uint32(b)+2316)) = el
	em = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+2292)) = uint8(em)
	en = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1764)) = uint8(en)
	gy = *(*int64)(unsafe.Add(a, uint32(b)+1765))
	*(*int64)(unsafe.Add(a, uint32(b)+2293)) = gy
	gz = *(*int64)(unsafe.Add(a, uint32(b)+1773))
	*(*int64)(unsafe.Add(a, uint32(b)+2301)) = gz
	eo = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1781)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2309)) = uint16(eo)
	ep = *(*int32)(unsafe.Add(a, uint32(b)+1783))
	*(*int32)(unsafe.Add(a, uint32(b)+2311)) = ep
	goto s
be:
	et = *(*int32)(unsafe.Add(a, uint32(b)+1848))
	*(*int32)(unsafe.Add(a, uint32(b)+2376)) = et
	eu = 2
	*(*uint8)(unsafe.Add(a, uint32(b)+2352)) = uint8(eu)
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1824)) = uint8(ev)
	gF = *(*int64)(unsafe.Add(a, uint32(b)+1825))
	*(*int64)(unsafe.Add(a, uint32(b)+2353)) = gF
	gG = *(*int64)(unsafe.Add(a, uint32(b)+1833))
	*(*int64)(unsafe.Add(a, uint32(b)+2361)) = gG
	ew = int32(*(*uint16)(unsafe.Add(a, uint32(b)+1841)))
	*(*uint16)(unsafe.Add(a, uint32(b)+2369)) = uint16(ew)
	ex = *(*int32)(unsafe.Add(a, uint32(b)+1843))
	*(*int32)(unsafe.Add(a, uint32(b)+2371)) = ex
	goto m
D:
	h = *(*int32)(unsafe.Add(a, uint32(u)+520))
	if h == 0 {
		goto E
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(h)+1488)))
	if eJ == 0 {
		goto F
	}
	ch = *(*int32)(unsafe.Add(a, uint32(h)+1480))
	if ch == 25542640 {
		goto F
	}
	m.StepsLeft = c - 1
	Fn1062(m, ch)
	a = m.M
	c = m.StepsLeft
F:
	m.StepsLeft = c - 1
	eK = Fn9543(m, h+1016)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h)+952)) = 25837860
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(h)+956)))
	if eL&4 == 0 {
		goto t
	}
	eM = *(*int32)(unsafe.Add(a, uint32(h)+968))
	ci = eM - 4
	eN = *(*int32)(unsafe.Add(a, uint32(ci)))
	cj = eN - 1
	*(*int32)(unsafe.Add(a, uint32(ci))) = cj
	if cj != 0 {
		goto t
	}
	eO = *(*int32)(unsafe.Add(a, uint32(h)+968))
	ck = eO - 4
	if ck == 25542640 {
		goto t
	}
	m.StepsLeft = c - 1
	Fn1062(m, ck)
	a = m.M
	c = m.StepsLeft
t:
	m.StepsLeft = c - 1
	eP = Fn9543(m, h+472)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	eQ = Fn9543(m, h+8)
	a = m.M
	c = m.StepsLeft
	if h == 25542640 {
		goto E
	}
	m.StepsLeft = c - 1
	Fn1062(m, h)
	a = m.M
	c = m.StepsLeft
E:
	eR = *(*int32)(unsafe.Add(a, uint32(E)+520))
	*(*int32)(unsafe.Add(a, uint32(u)+520)) = eR
	cl = 0
	*(*int32)(unsafe.Add(a, uint32(E)+520)) = cl
	i = *(*int32)(unsafe.Add(a, uint32(E)+520))
	if i == cl {
		goto G
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(i)+1488)))
	if eS == 0 {
		goto H
	}
	cm = *(*int32)(unsafe.Add(a, uint32(i)+1480))
	if cm == 25542640 {
		goto H
	}
	m.StepsLeft = c - 1
	Fn1062(m, cm)
	a = m.M
	c = m.StepsLeft
H:
	m.StepsLeft = c - 1
	eT = Fn9543(m, i+1016)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i)+952)) = 25837860
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(i)+956)))
	if eU&4 == 0 {
		goto u
	}
	eV = *(*int32)(unsafe.Add(a, uint32(i)+968))
	cn = eV - 4
	eW = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = eW - 1
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	if co != 0 {
		goto u
	}
	eX = *(*int32)(unsafe.Add(a, uint32(i)+968))
	cp = eX - 4
	if cp == 25542640 {
		goto u
	}
	m.StepsLeft = c - 1
	Fn1062(m, cp)
	a = m.M
	c = m.StepsLeft
u:
	m.StepsLeft = c - 1
	eY = Fn9543(m, i+472)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	eZ = Fn9543(m, i+8)
	a = m.M
	c = m.StepsLeft
	if i == 25542640 {
		goto G
	}
	m.StepsLeft = c - 1
	Fn1062(m, i)
	a = m.M
	c = m.StepsLeft
G:
	m.StepsLeft = c - 1
	Fn9909(m, E)
	a = m.M
	c = m.StepsLeft
	cq = b + 1336
	j = *(*int32)(unsafe.Add(a, uint32(cq)+520))
	if j == 0 {
		goto I
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+1488)))
	if e0 == 0 {
		goto J
	}
	cr = *(*int32)(unsafe.Add(a, uint32(j)+1480))
	if cr == 25542640 {
		goto J
	}
	m.StepsLeft = c - 1
	Fn1062(m, cr)
	a = m.M
	c = m.StepsLeft
J:
	m.StepsLeft = c - 1
	e1 = Fn9543(m, j+1016)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+952)) = 25837860
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+956)))
	if e2&4 == 0 {
		goto v
	}
	e3 = *(*int32)(unsafe.Add(a, uint32(j)+968))
	cs = e3 - 4
	e4 = *(*int32)(unsafe.Add(a, uint32(cs)))
	ct = e4 - 1
	*(*int32)(unsafe.Add(a, uint32(cs))) = ct
	if ct != 0 {
		goto v
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(j)+968))
	cu = e5 - 4
	if cu == 25542640 {
		goto v
	}
	m.StepsLeft = c - 1
	Fn1062(m, cu)
	a = m.M
	c = m.StepsLeft
v:
	m.StepsLeft = c - 1
	e6 = Fn9543(m, j+472)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	e7 = Fn9543(m, j+8)
	a = m.M
	c = m.StepsLeft
	if j == 25542640 {
		goto I
	}
	m.StepsLeft = c - 1
	Fn1062(m, j)
	a = m.M
	c = m.StepsLeft
I:
	m.StepsLeft = c - 1
	Fn9909(m, cq)
	a = m.M
	c = m.StepsLeft
	cv = b + 808
	k = *(*int32)(unsafe.Add(a, uint32(cv)+520))
	if k == 0 {
		goto K
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1488)))
	if e8 == 0 {
		goto L
	}
	cw = *(*int32)(unsafe.Add(a, uint32(k)+1480))
	if cw == 25542640 {
		goto L
	}
	m.StepsLeft = c - 1
	Fn1062(m, cw)
	a = m.M
	c = m.StepsLeft
L:
	m.StepsLeft = c - 1
	e9 = Fn9543(m, k+1016)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(k)+952)) = 25837860
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(k)+956)))
	if fa&4 == 0 {
		goto w
	}
	fb = *(*int32)(unsafe.Add(a, uint32(k)+968))
	cx = fb - 4
	fc = *(*int32)(unsafe.Add(a, uint32(cx)))
	cy = fc - 1
	*(*int32)(unsafe.Add(a, uint32(cx))) = cy
	if cy != 0 {
		goto w
	}
	fd = *(*int32)(unsafe.Add(a, uint32(k)+968))
	cz = fd - 4
	if cz == 25542640 {
		goto w
	}
	m.StepsLeft = c - 1
	Fn1062(m, cz)
	a = m.M
	c = m.StepsLeft
w:
	m.StepsLeft = c - 1
	fe = Fn9543(m, k+472)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	ff = Fn9543(m, k+8)
	a = m.M
	c = m.StepsLeft
	if k == 25542640 {
		goto K
	}
	m.StepsLeft = c - 1
	Fn1062(m, k)
	a = m.M
	c = m.StepsLeft
K:
	m.StepsLeft = c - 1
	Fn9909(m, cv)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+192)) = 25543456
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+196)))
	if fg != 2 {
		goto x
	}
	U = *(*int32)(unsafe.Add(a, uint32(b)+220))
	if U == 0 {
		goto x
	}
	aH = *(*int32)(unsafe.Add(a, uint32(U)+8))
	cA = 0
	if base.B2i32(aH == cA)|base.B2i32(aH == 25542640) == cA {
		goto bf
	}
bg:
	aI = *(*int32)(unsafe.Add(a, uint32(U)+4))
	cB = 0
	if base.B2i32(aI == cB)|base.B2i32(aI == 25542640) == cB {
		goto bh
	}
bi:
	if U == 25542640 {
		goto x
	}
	m.StepsLeft = c - 1
	Fn1062(m, U)
	a = m.M
	c = m.StepsLeft
x:
	aJ = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if aJ != 0 {
		goto bj
	}
bk:
	aK = *(*int32)(unsafe.Add(a, uint32(b)+156))
	if aK != 0 {
		goto bl
	}
bm:
	V = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if V == 0 {
		goto M
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(V)+8)))
	if fh == 0 {
		goto N
	}
	cC = *(*int32)(unsafe.Add(a, uint32(V)))
	if cC == 25542640 {
		goto N
	}
	m.StepsLeft = c - 1
	Fn1062(m, cC)
	a = m.M
	c = m.StepsLeft
N:
	if V == 25542640 {
		goto M
	}
	m.StepsLeft = c - 1
	Fn1062(m, V)
	a = m.M
	c = m.StepsLeft
M:
	fi = *(*int32)(unsafe.Add(a, uint32(b)+120))
	switch fi - 1 {
	case 0, 1:
		goto bn
	default:
	}
O:
	aM = b + 36
	*(*int32)(unsafe.Add(a, uint32(aM))) = 25879776
	s = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	if s != 0 {
		goto bo
	}
bp:
	aR = b + 24
	*(*int32)(unsafe.Add(a, uint32(aR))) = 25879776
	t = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if t != 0 {
		goto bq
	}
br:
	cR = b + 280
	l = *(*int32)(unsafe.Add(a, uint32(cR)+520))
	if l == 0 {
		goto P
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+1488)))
	if fr == 0 {
		goto Q
	}
	cS = *(*int32)(unsafe.Add(a, uint32(l)+1480))
	if cS == 25542640 {
		goto Q
	}
	m.StepsLeft = c - 1
	Fn1062(m, cS)
	a = m.M
	c = m.StepsLeft
Q:
	m.StepsLeft = c - 1
	fs = Fn9543(m, l+1016)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+952)) = 25837860
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l)+956)))
	if ft&4 == 0 {
		goto y
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l)+968))
	cT = fu - 4
	fv = *(*int32)(unsafe.Add(a, uint32(cT)))
	cU = fv - 1
	*(*int32)(unsafe.Add(a, uint32(cT))) = cU
	if cU != 0 {
		goto y
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l)+968))
	cV = fw - 4
	if cV == 25542640 {
		goto y
	}
	m.StepsLeft = c - 1
	Fn1062(m, cV)
	a = m.M
	c = m.StepsLeft
y:
	m.StepsLeft = c - 1
	fx = Fn9543(m, l+472)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	fy = Fn9543(m, l+8)
	a = m.M
	c = m.StepsLeft
	if l == 25542640 {
		goto P
	}
	m.StepsLeft = c - 1
	Fn1062(m, l)
	a = m.M
	c = m.StepsLeft
P:
	m.StepsLeft = c - 1
	Fn9909(m, cR)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I))) = 25543456
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(I)+4)))
	if fz != 2 {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if W == 0 {
		goto z
	}
	aW = *(*int32)(unsafe.Add(a, uint32(W)+8))
	cW = 0
	if base.B2i32(aW == cW)|base.B2i32(aW == 25542640) == cW {
		goto bs
	}
bt:
	aX = *(*int32)(unsafe.Add(a, uint32(W)+4))
	cX = 0
	if base.B2i32(aX == cX)|base.B2i32(aX == 25542640) == cX {
		goto bu
	}
bv:
	if W == 25542640 {
		goto z
	}
	m.StepsLeft = c - 1
	Fn1062(m, W)
	a = m.M
	c = m.StepsLeft
z:
	*(*int32)(unsafe.Add(a, uint32(b)+2464)) = 25837860
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+2468)))
	if fA&4 == 0 {
		goto a
	}
	fB = *(*int32)(unsafe.Add(a, uint32(b)+2480))
	cY = fB - 4
	fC = *(*int32)(unsafe.Add(a, uint32(cY)))
	cZ = fC - 1
	*(*int32)(unsafe.Add(a, uint32(cY))) = cZ
	if cZ != 0 {
		goto a
	}
	fD = *(*int32)(unsafe.Add(a, uint32(b)+2480))
	c0 = fD - 4
	if c0 == 25542640 {
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, c0)
	a = m.M
	c = m.StepsLeft
	goto a
n:
	goto D
aT:
	m.StepsLeft = c - 1
	Fn1062(m, aF)
	a = m.M
	c = m.StepsLeft
	goto aU
aV:
	m.StepsLeft = c - 1
	Fn1062(m, aG)
	a = m.M
	c = m.StepsLeft
	goto aW
aX:
	gN = *(*int64)(unsafe.Add(a, uint32(S)+24))
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = gN
	gO = *(*int64)(unsafe.Add(a, uint32(S)+16))
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = gO
	gP = *(*int64)(unsafe.Add(a, uint32(S)+8))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = gP
	gQ = *(*int64)(unsafe.Add(a, uint32(S)))
	*(*int64)(unsafe.Add(a, uint32(F))) = gQ
	goto n
aY:
	eC = *(*int32)(unsafe.Add(a, uint32(z)+28))
	eD = 2
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(eD)
	*(*int32)(unsafe.Add(a, uint32(r)+28)) = eC
	eE = 0
	*(*uint8)(unsafe.Add(a, uint32(z)+4)) = uint8(eE)
	eF = *(*int32)(unsafe.Add(a, uint32(z)+13))
	*(*int32)(unsafe.Add(a, uint32(r)+13)) = eF
	gM = *(*int64)(unsafe.Add(a, uint32(z)+5))
	*(*int64)(unsafe.Add(a, uint32(r)+5)) = gM
	eG = *(*int32)(unsafe.Add(a, uint32(z)+17))
	*(*int32)(unsafe.Add(a, uint32(r)+17)) = eG
	eH = int32(*(*uint16)(unsafe.Add(a, uint32(z)+21)))
	*(*uint16)(unsafe.Add(a, uint32(r)+21)) = uint16(eH)
	eI = *(*int32)(unsafe.Add(a, uint32(z)+23))
	*(*int32)(unsafe.Add(a, uint32(r)+23)) = eI
	goto D
bf:
	m.StepsLeft = c - 1
	Fn1062(m, aH)
	a = m.M
	c = m.StepsLeft
	goto bg
bh:
	m.StepsLeft = c - 1
	Fn1062(m, aI)
	a = m.M
	c = m.StepsLeft
	goto bi
bj:
	if aJ != 25542640 {
		goto bw
	}
bx:
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = 0
	goto bk
bw:
	m.StepsLeft = c - 1
	Fn1062(m, aJ)
	a = m.M
	c = m.StepsLeft
	goto bx
bl:
	if aK != 25542640 {
		goto by
	}
bz:
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = 0
	goto bm
by:
	m.StepsLeft = c - 1
	Fn1062(m, aK)
	a = m.M
	c = m.StepsLeft
	goto bz
bn:
	aL = *(*int32)(unsafe.Add(a, uint32(b)+124))
	if aL == 0 {
		goto O
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aL)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+4))
	m.StepsLeft = c - 1
	m.T0[fk].(func(*base.Module, int32))(m, aL)
	a = m.M
	c = m.StepsLeft
	goto O
bo:
	aN = *(*int32)(unsafe.Add(a, uint32(s)+52))
	cD = 0
	if base.B2i32(aN == cD)|base.B2i32(aN == 25542640) == cD {
		goto bA
	}
bB:
	cE = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if 0 < cE {
		goto bC
	}
bD:
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(s)+16)))
	if fn == 0 {
		goto R
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if cJ == 25542640 {
		goto R
	}
	m.StepsLeft = c - 1
	Fn1062(m, cJ)
	a = m.M
	c = m.StepsLeft
R:
	if s != 25542640 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = 0
	goto bp
bA:
	m.StepsLeft = c - 1
	Fn1062(m, aN)
	a = m.M
	c = m.StepsLeft
	goto bB
bC:
	aO = 0
	cF = cE
	cG = 0
bG:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(fl+aO)))
	cH = 0
	if base.B2i32(aP == cH)|base.B2i32(aP == 25542640) == cH {
		goto bH
	}
	aQ = cF
bI:
	cI = cG + 1
	if cI < aQ {
		aO = aO + 4
		cF = aQ
		cG = cI
		goto bG
	}
	goto bD
bH:
	m.StepsLeft = c - 1
	Fn1062(m, aP)
	a = m.M
	c = m.StepsLeft
	fm = *(*int32)(unsafe.Add(a, uint32(s)+4))
	aQ = fm
	goto bI
bE:
	m.StepsLeft = c - 1
	Fn1062(m, s)
	a = m.M
	c = m.StepsLeft
	goto bF
bq:
	aS = *(*int32)(unsafe.Add(a, uint32(t)+52))
	cK = 0
	if base.B2i32(aS == cK)|base.B2i32(aS == 25542640) == cK {
		goto bJ
	}
bK:
	cL = *(*int32)(unsafe.Add(a, uint32(t)+4))
	if 0 < cL {
		goto bL
	}
bM:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(t)+16)))
	if fq == 0 {
		goto S
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if cQ == 25542640 {
		goto S
	}
	m.StepsLeft = c - 1
	Fn1062(m, cQ)
	a = m.M
	c = m.StepsLeft
S:
	if t != 25542640 {
		goto bN
	}
bO:
	*(*int32)(unsafe.Add(a, uint32(aR)+4)) = 0
	goto br
bJ:
	m.StepsLeft = c - 1
	Fn1062(m, aS)
	a = m.M
	c = m.StepsLeft
	goto bK
bL:
	aT = 0
	cM = cL
	cN = 0
bP:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fo = *(*int32)(unsafe.Add(a, uint32(t)+8))
	aU = *(*int32)(unsafe.Add(a, uint32(fo+aT)))
	cO = 0
	if base.B2i32(aU == cO)|base.B2i32(aU == 25542640) == cO {
		goto bQ
	}
	aV = cM
bR:
	cP = cN + 1
	if cP < aV {
		aT = aT + 4
		cM = aV
		cN = cP
		goto bP
	}
	goto bM
bQ:
	m.StepsLeft = c - 1
	Fn1062(m, aU)
	a = m.M
	c = m.StepsLeft
	fp = *(*int32)(unsafe.Add(a, uint32(t)+4))
	aV = fp
	goto bR
bN:
	m.StepsLeft = c - 1
	Fn1062(m, t)
	a = m.M
	c = m.StepsLeft
	goto bO
bs:
	m.StepsLeft = c - 1
	Fn1062(m, aW)
	a = m.M
	c = m.StepsLeft
	goto bt
bu:
	m.StepsLeft = c - 1
	Fn1062(m, aX)
	a = m.M
	c = m.StepsLeft
	goto bv
Y:
	n = 0
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = n
	*(*uint8)(unsafe.Add(a, uint32(d)+172)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+168)) = 8
	*(*uint8)(unsafe.Add(a, uint32(d)+160)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = 20
	*(*uint8)(unsafe.Add(a, uint32(d)+28)) = uint8(n)
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = n
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25887324
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 1178881536
	*(*int32)(unsafe.Add(a, uint32(d))) = 1430672896
	p = 0
	*(*int64)(unsafe.Add(a, uint32(d)+320)) = p
	*(*uint8)(unsafe.Add(a, uint32(d)+316)) = uint8(n)
	c1 = 25882208
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = c1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25887356
	*(*uint16)(unsafe.Add(a, uint32(d)+328)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+164)) = d + 176
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = d + 24
	*(*uint16)(unsafe.Add(a, uint32(d)+368)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(d)+360)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+352)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+344)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+336)) = p
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = c1
	*(*uint8)(unsafe.Add(a, uint32(d)+380)) = uint8(n)
	*(*int64)(unsafe.Add(a, uint32(d)+384)) = p
	*(*uint16)(unsafe.Add(a, uint32(d)+392)) = uint16(n)
	*(*int64)(unsafe.Add(a, uint32(d)+400)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+408)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+416)) = p
	*(*int64)(unsafe.Add(a, uint32(d)+424)) = p
	*(*uint16)(unsafe.Add(a, uint32(d)+432)) = uint16(n)
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = 3
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = d
	al = n
	goto c
V:
	m.StepsLeft = c - 1
	Fn1062(m, c2)
	a = m.M
	c = m.StepsLeft
	goto W
}
func Fn2794(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, gd, c, ge, gf, bh, gg, gh, gi, gj, bi, cq, cr, cs, gk, ct int32
	var bj, cu, gl, cv, gm, cw, cx, gn, gp, gq, gr, gs, gt, gu, cy, gv int32
	var cz, gw, bk, gx, gy, as, at, d, cA, cB, gz, cC, cD, gA, gB, cE int32
	var cF, gC, gD, cG, cH, cI, cJ, cK, cL, cM, cN, gE, gF, cO, cP, gG int32
	var cQ, gH, k, Q, cR, bl, gI, cS, cT, cU, gJ, cV, gK, gL, cW, gM int32
	var gN, cX, cY, cZ, gO, c0, gP, gQ, c1, gR, gS, gT, c2, gU, gV, gW int32
	var gX, gY, c3, gZ, g0, g1, g2, bm, T, g3, c4, c5, c6, g4, c7, c8 int32
	var g5, c9, bn, da, g6, db, dc, g7, au, A, bo, dd, g8, g9, av, de int32
	var bp, bq, df, ha, hb, hc, dg, hd, he, hf, hg, hh, dh, br, v, h int32
	var B, l, U, hi, V, hj, W, hk, aw, hl, ax, di, ay, bs, dj, dk int32
	var az, bt, hm, bu, aA, bv, bw, dl, dm, C, D, n, X, hn, Y, ho int32
	var Z, hp, aB, hq, aC, dn, aD, bx, do, dp, aE, by, hr, bz, aF, bA int32
	var bB, dq, hs, dr, ht, bC, s, ds, dt, hu, du, dv, hv, dw, hw, hx int32
	var dx, hy, hz, dy, hA, dz, bD, dA, hB, dB, hC, aG, dC, bE, dD, hD int32
	var hE, dE, dF, dG, hF, hG, hH, hI, dH, aa, dI, bF, hJ, dJ, hK, hL int32
	var dK, hM, dL, dM, i, E, F, o, ab, hN, ac, hO, ad, hP, aH, hQ int32
	var aI, dN, aJ, bG, dO, dP, aK, bH, hR, bI, aL, bJ, bK, dQ, dR, G int32
	var H, p, ae, hS, af, hT, ag, hU, aM, hV, aN, dS, aO, bL, dT, dU int32
	var aP, bM, hW, bN, aQ, bO, bP, dV, hX, dW, bQ, dX, hY, dY, hZ, dZ int32
	var d0, d1, d2, h0, d3, bR, d4, h1, d5, d6, h2, aR, aS, bS, d7, h3 int32
	var h4, aT, d8, bT, bU, d9, h5, h6, h7, ea, h8, eb, h9, ia, ib, ic int32
	var ec, bV, w, j, I, q, ah, id, ai, ie, aj, ig, aU, ih, aV, ed int32
	var aW, bW, ee, ef, aX, bX, ii, bY, aY, bZ, b0, eg, eh, J, K, r int32
	var ak, ij, al, ik, am, il, aZ, im, a0, ei, a1, b1, ej, ek, a2, b2 int32
	var in, b3, a3, b4, b5, el, io, em, a4, en, eo, ip, ep, iq, ir, b6 int32
	var t, eq, er, is, es, et, it, eu, iu, iv, ev, iw, ew, L, ix, iy int32
	var ex, iz, iA, iB, b7, iC, ey, ez, eA, iD, eB, iE, eC, iF, eD, eE int32
	var eF, eG, iG, eH, b8, eI, iH, eJ, eK, iI, b9, iJ, eL, eM, iK, iL int32
	var eN, iM, iN, a5, N, eO, eP, eQ, iO, ca, u, eR, eS, iP, eT, eU int32
	var iQ, eV, iR, iS, eW, iT, eX, iU, eY, eZ, e0, e1, e2, iV, e3, cb int32
	var e4, iW, e5, e6, iX, cc, iY, e7, e8, iZ, i0, e9, i1, fa, i2, i3 int32
	var fb, i4, cd, i5, i6, i7, fc, i8, an, a6, a7, i9, ja, jb, jc, fd int32
	var jd, fe, ff, ao, g, fg, x, fh, fi, je, fj, fk, jf, fl, ap, fm int32
	var jg, fn, jh, ji, jj, jk, jl, fo, ce, jm, fp, cf, jn, jo, y, jp int32
	var jq, jr, fq, js, jt, fr, ju, z, jv, jw, jx, jy, fs, ft, jz, fu int32
	var jA, fv, jB, jC, jD, jE, jF, a8, jG, jH, a9, jI, jJ, jK, jL, jM int32
	var jN, jO, jP, jQ, cg, jR, fw, jS, f, fx, fy, fz, ba, fA, jT, jU int32
	var jV, ch, jW, ci, jX, jY, jZ, j0, j1, bb, j2, j3, j4, j5, j6, bc int32
	var j7, fB, bd, j8, cj, j9, ka, be, kb, kc, kd, fC, fD, fE, fF, ke int32
	var fG, fH, kf, kg, fI, fJ, O, kh, ki, fK, kj, kk, kl, ck, km, fL int32
	var fM, kn, cl, ko, kp, aq, fN, fO, kq, fP, fQ, kr, ks, fR, fS, cm int32
	var fT, P, kt, ku, fU, kv, kw, kx, cn, ky, fV, fW, kz, co, kA, fX int32
	var kB, ar, fY, fZ, kC, f0, f1, kD, kE, f2, f3, cp, f4, f5, f6, kF int32
	var f7, f8, kG, kH, f9, kI, kJ, kK, ga, e, kL, gb, bf, kM, kN, kO int32
	var gc, bg, kP, kQ, kR, kS, kT, R, kU, kV int32
	_, _, _, _, _, _ = hm, hr, hR, hW, ii, in
	S = 0
	gd = m.G0
	c = gd - 160
	m.G0 = c
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gf = *(*int32)(unsafe.Add(a, uint32(l0+ge<<5+628)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gg = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = c + 116
	gh = 9
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(gh)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = gg
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bh + 16
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	if bi&2 == S {
		goto R
	}
S:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cr != 0 {
		goto T
	}
	bj = 0
	cu = c + 76
	m.StepsLeft = b - 1
	gl = Fn3341(m, l0+936, cu, bj)
	a = m.M
	b = m.StepsLeft
	if gl == bj {
		R = bj
		goto d
	}
	cv = cu
U:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if gm == 58 {
		goto V
	}
	bk = 1
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gx + bk
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gy - bk) & 3
	as = bk
	at = S
k:
	d = l0 + 936
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cA != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	gA = Fn3341(m, d, c+76, 2)
	a = m.M
	b = m.StepsLeft
	if gA == 0 {
		goto X
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	cE = gB
Y:
	cF = cE & 255
	if cF == 15 {
		goto Z
	}
	if cF == 58 {
		goto aa
	}
	cJ = 262
ab:
	m.StepsLeft = b - 1
	Fn11114(m, l0, cJ, 0, 1)
	a = m.M
	b = m.StepsLeft
X:
	R = 0
d:
	kU = *(*int32)(unsafe.Add(a, uint32(c)+116))
	kV = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kV
	m.G0 = c + 160
	m.StepsLeft = b
	return R
ac:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cq = 0
	if int32(uint32(bi&16384)>>14)&base.B2i32(bi&6 != cq) == cq {
		as = 1
		at = S
		goto k
	}
	goto S
T:
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cr - cs
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ct = (gk + cs) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ct
	cv = l0 + ct<<5 + 624
	goto U
V:
	cw = 0
	cx = 1
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	if gq&16386 != 2 {
		as = cw
		at = cx
		goto k
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	m.StepsLeft = b - 1
	gt = m.T0[gs].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+26)))
	if gu != 0 {
		gv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		cz = *(*int32)(unsafe.Add(a, uint32(gv)+8))
		gw = *(*int32)(unsafe.Add(a, uint32(cz)+4))
		*(*int32)(unsafe.Add(a, uint32(cz)+4)) = gw | 16384
		as = cw
		at = cx
		goto k
	}
	cy = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, cy, 1)
	a = m.M
	b = m.StepsLeft
	R = cy
	goto d
Z:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(cK)
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cL != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	gE = Fn3341(m, d, c+159, 1)
	a = m.M
	b = m.StepsLeft
	if gE == 0 {
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cO = 1
	cP = gF + cO
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cP
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cQ = (gG - cO) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cQ
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+159)))
	k = cP
	Q = cQ
	cR = gH
ae:
	bl = cR & 255
	switch bl - 40 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29:
		goto l
	case 18:
		goto ah
	case 23:
		goto ai
	case 30:
		goto aj
	default:
	}
	if bl != 2 {
		goto l
	}
	gI = 1095
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(gI)
g:
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	if base.B2i32(fC != 1094)&at != 0 {
		goto ak
	}
	switch fC - 1093 {
	case 0:
		f4 = 10
		goto al
	default:
	case 2:
		goto am
	}
	f4 = 11
al:
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(f4)
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if f5 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	kG = Fn3341(m, d, c+128, 2)
	a = m.M
	b = m.StepsLeft
	if kG == 0 {
		goto ao
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	f9 = kH
ap:
	if f9&255 == 16 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 264, 0, 1)
	a = m.M
	b = m.StepsLeft
ao:
	e = 0
a:
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if kL == 0 {
		R = e
		goto d
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if gb != 0 {
		goto aq
	}
ar:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if gc != 0 {
		goto as
	}
at:
	kS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	kT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kT
	R = e
	goto d
W:
	cB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cA - cB
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cC = (gz + cB) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cC
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cC<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(cD)
	cE = cD
	goto Y
aa:
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	if int32(uint32(cG&16384)>>14) != 0 {
		goto au
	}
	cH = 221
av:
	if cG&6 != 0 {
		goto aw
	}
	cI = 221
ax:
	cJ = cI
	goto ab
au:
	cH = 262
	goto av
aw:
	cI = cH
	goto ax
b:
	e = 0
	goto a
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(cM+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(cN)
	k = cL
	Q = cM
	cR = cN
	goto ae
c:
	jM = *(*int32)(unsafe.Add(a, uint32(l0)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	m.StepsLeft = b - 1
	jO = m.T0[jN].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+20)))
	if jP == 1 {
		goto ay
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if jQ != 0 {
		goto ac
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jR = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	*(*int32)(unsafe.Add(a, uint32(cg)+20)) = c + 76
	fw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(fw)
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(jS)+80))
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+36))
	fz = fy + fw
	*(*int32)(unsafe.Add(a, uint32(fx)+36)) = fz
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cg + 20
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jR
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = fy
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fz == ba {
		goto az
	}
	jU = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if ch == 0 {
		goto aA
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(f)+140))
	bc = *(*int32)(unsafe.Add(a, uint32(j6+ch<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = ch - 1
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+392)))
	if j7 == 0 {
		goto n
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if fB == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, fB)
	a = m.M
	b = m.StepsLeft
n:
	base.MemoryFill(m, bc, int32(0), int32(393))
	bd = bc
o:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bd
	if bd == 0 {
		goto b
	}
	j8 = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(j8)
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cj + 16
	j9 = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	*(*int32)(unsafe.Add(a, uint32(cj)+16)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = j9
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c)+159)))
	switch ka - 41 {
	case 0:
		be = 1058
		goto h
	default:
	case 17:
		goto aB
	case 22:
		goto aC
	case 29:
		goto aD
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604647
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+136))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn2623(m, jJ, jK, jL, 0)
	a = m.M
	b = m.StepsLeft
	e = g
	goto a
aF:
	m.StepsLeft = b - 1
	Fn2623(m, l0, ao, 162, 0)
	a = m.M
	b = m.StepsLeft
	e = g
	goto a
aG:
	m.StepsLeft = b - 1
	Fn11114(m, d, 134, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
aH:
	jH = m.G0
	a9 = jH - 16
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(a9))) = aT
	m.StepsLeft = b - 1
	jI = Fn10873(m, 8584077, a9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = jI
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	jF = m.G0
	a8 = jF - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(a8))) = av
	m.StepsLeft = b - 1
	jG = Fn10873(m, 8584077, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = jG
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	jE = 1095
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(jE)
	goto g
aK:
	jB = *(*int32)(unsafe.Add(a, uint32(c)+128))
	jC = *(*int32)(unsafe.Add(a, uint32(c)+148))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+152))
	m.StepsLeft = b - 1
	Fn2623(m, jB, jC, jD, 0)
	a = m.M
	b = m.StepsLeft
	e = g
	goto a
aL:
	m.StepsLeft = b - 1
	Fn11114(m, d, 134, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if i9 != 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	jb = Fn3341(m, d, c+128, 1)
	a = m.M
	b = m.StepsLeft
	if jb == 0 {
		goto b
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jc + fd
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fe = (jd - fd) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fe
	ff = fe
aN:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+(ff<<5+32)&96+628)))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l0
	fg = 1
	m.StepsLeft = b - 1
	x = Fn2780(m, l0, fg, l1, fg, c+128)
	a = m.M
	b = m.StepsLeft
	if x == g {
		e = g
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fh != 0 {
		goto aO
	}
	fk = c + 114
	m.StepsLeft = b - 1
	jf = Fn3341(m, d, fk, 1)
	a = m.M
	b = m.StepsLeft
	if jf == 0 {
		e = g
		goto a
	}
	fl = fk
aP:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	fm = base.B2i32(ap == 65)
	if fm|base.B2i32(ap == 94) == 0 {
		goto aQ
	}
aR:
	if fm|base.B2i32(ap == 94) == 0 {
		goto aS
	}
	fo = base.B2i32(ap != 65)
	if fo|(a7^1) == 0 {
		goto aT
	}
	if a6^1|fo == 0 {
		goto aU
	}
	if ap == 94 {
		goto aV
	}
	ce = 1094
aW:
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(ce)
	if x&-2 == 30 {
		goto aX
	}
	if uint32(x-15) <= 4 {
		goto aY
	}
	if x == 27 {
		goto aZ
	}
	if (x-21)&-7 == 0 {
		goto j
	}
	if x != 13 {
		goto aF
	}
	fr = 0
	ju = m.G0
	z = ju - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = fr
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ao
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(fr)
	m.StepsLeft = b - 1
	jv = Fn2739(m, l0, z+4, 162, z+12)
	a = m.M
	b = m.StepsLeft
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if 3 <= uint32(jw) {
		goto a0
	}
	m.G0 = z + 16
	if jv == 0 {
		e = g
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
	jx = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if jx == 1 {
		goto aE
	}
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	fs = jy
a1:
	if fs&65535 == 1094 {
		goto a2
	}
	fu = 0
	m.StepsLeft = b - 1
	jA = Fn2780(m, l0, fu, l1, 1, fu)
	a = m.M
	b = m.StepsLeft
	fv = jA
a3:
	if fv != 0 {
		goto g
	}
	e = g
	goto a
e:
	a6 = an
	a7 = 0
	goto i
p:
	i7 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = i7 + fc
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (i8 - fc) & 3
	an = T
	goto e
q:
	cd = 1
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = i5 + cd
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (i6 - cd) & 3
	a6 = 0
	a7 = cd
	goto i
l:
	if as^1|base.B2i32(bl != 57) != 0 {
		goto a4
	}
	if k != 0 {
		goto a5
	}
	e2 = c + 128
	m.StepsLeft = b - 1
	iV = Fn3341(m, d, e2, 1)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if iV == 0 {
		cc = e3
		goto r
	}
	cb = e3
	e4 = e2
a6:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	if iW == 57 {
		cc = cb
		goto r
	}
	e5 = 1
	e6 = cb + e5
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = e6
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iX - e5) & 3
	cc = e6
r:
	if cc != 0 {
		goto a7
	}
	e7 = c + 128
	e8 = 0
	m.StepsLeft = b - 1
	iZ = Fn3341(m, d, e7, e8)
	a = m.M
	b = m.StepsLeft
	if iZ == e8 {
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = i0 + e9
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (i1 - e9) & 3
	fa = e7
a8:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = i3 + fb
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (i4 - fb) & 3
	a6 = base.B2i32(i2 == 65)
	a7 = S
	goto i
ai:
	if k != 0 {
		goto a9
	}
	eG = c + 128
	m.StepsLeft = b - 1
	iG = Fn3341(m, d, eG, 1)
	a = m.M
	b = m.StepsLeft
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if iG == 0 {
		b9 = eH
		goto s
	}
	b8 = eH
	eI = eG
ba:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if iH == 63 {
		b9 = b8
		goto s
	}
	eJ = 1
	eK = b8 + eJ
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eK
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iI - eJ) & 3
	b9 = eK
s:
	if b9 != 0 {
		goto bb
	}
	eM = 0
	m.StepsLeft = b - 1
	iK = Fn3341(m, d, c+128, eM)
	a = m.M
	b = m.StepsLeft
	if iK == eM {
		goto b
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iL + eN
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iM - eN) & 3
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	a5 = iN
bc:
	switch a5&255 - 11 {
	case 0, 2:
		goto c
	default:
	}
	if uint32((a5-56)&255) < 16 {
		goto c
	}
	N = a5 & 255
	if base.B2i32(uint32(N-73) < 6)|base.B2i32(N == 17) != 0 {
		goto c
	}
	if N == 94 {
		goto q
	}
	eO = 28
	if uint32(eO) <= uint32((N-eO)&255) {
		goto bd
	}
be:
	eQ = 1
bf:
	if eQ == 0 {
		goto q
	}
	iO = m.G0
	ca = iO - 16
	m.G0 = ca
	u = d - 936
	eR = *(*int32)(unsafe.Add(a, uint32(u)+756))
	if eR != 0 {
		goto bg
	}
	eU = ca + 15
	m.StepsLeft = b - 1
	iQ = Fn3341(m, d, eU, 0)
	a = m.M
	b = m.StepsLeft
	if iQ == 0 {
		goto t
	}
	eV = eU
bh:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if iR == N {
		goto t
	}
	iS = *(*int32)(unsafe.Add(a, uint32(u)+756))
	eW = 1
	*(*int32)(unsafe.Add(a, uint32(u)+756)) = iS + eW
	iT = *(*int32)(unsafe.Add(a, uint32(u)+752))
	*(*int32)(unsafe.Add(a, uint32(u)+752)) = (iT - eW) & 3
t:
	m.G0 = ca + 16
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if uint32(eX) <= 125 {
		goto bi
	}
	eY = 8573029
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eY
	m.StepsLeft = b - 1
	Fn11114(m, l0, 297, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
aj:
	if k != 0 {
		goto bk
	}
	d2 = c + 128
	m.StepsLeft = b - 1
	h0 = Fn3341(m, d, d2, 1)
	a = m.M
	b = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if h0 == 0 {
		aR = d3
		goto u
	}
	bR = d3
	d4 = d2
bl:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if h1 == 70 {
		aR = bR
		goto u
	}
	d5 = 1
	d6 = bR + d5
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = d6
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (h2 - d5) & 3
	aR = d6
u:
	aS = l0 + 624
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d7 = aS + bS<<5
	if aR != 0 {
		goto bm
	}
	eb = 0
	m.StepsLeft = b - 1
	h9 = Fn3341(m, d, c+128, eb)
	a = m.M
	b = m.StepsLeft
	if h9 == eb {
		goto b
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ib = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ec = ia + 1
	bV = ic
	w = ib
bn:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ec
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bV - 1) & 3
	j = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(j)+532))
	q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(I) < uint32(q) {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn10874(m, I, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	if c2&16390 == 2 {
		goto bp
	}
	bm = c2
bq:
	T = 0
	if base.B2i32(bm&6 == T)|base.B2i32(bm&16384 == T) != 0 {
		an = T
		goto e
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+159)))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if c4 != 0 {
		goto br
	}
	c8 = c + 128
	m.StepsLeft = b - 1
	g5 = Fn3341(m, d, c8, 1)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if g5 == 0 {
		au = c9
		goto v
	}
	bn = c9
	da = c8
bs:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if g6 == g3 {
		au = bn
		goto v
	}
	db = 1
	dc = bn + db
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dc
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (g7 - db) & 3
	au = dc
v:
	A = l0 + 624
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dd = A + bo<<5
	if au != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	he = Fn3341(m, d, c+128, 1)
	a = m.M
	b = m.StepsLeft
	if he == 0 {
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hg = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dh = hf + 1
	br = hh
	v = hg
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dh
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (br - 1) & 3
	h = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(h)+532))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(B) < uint32(l) {
		goto bv
	}
	m.StepsLeft = b - 1
	Fn10874(m, B, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if k != 0 {
		goto bw
	}
	cZ = c + 128
	m.StepsLeft = b - 1
	gO = Fn3341(m, d, cZ, 1)
	a = m.M
	b = m.StepsLeft
	if gO == 0 {
		goto c
	}
	c0 = cZ
bx:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if gP == 41 {
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	c1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gQ + c1
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gR - c1) & 3
	goto c
af:
	if k != 0 {
		goto by
	}
	cU = c + 128
	m.StepsLeft = b - 1
	gJ = Fn3341(m, d, cU, 1)
	a = m.M
	b = m.StepsLeft
	if gJ == 0 {
		goto w
	}
	cV = cU
bz:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if gK == 40 {
		goto w
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gL + cW
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gM - cW) & 3
w:
	m.StepsLeft = b - 1
	gN = Fn2783(m, l0, l1, 1057, c+114, c+72)
	a = m.M
	b = m.StepsLeft
	if gN == 0 {
		goto b
	}
	goto g
by:
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = k - cS
	cT = (Q + cS) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cT
	cV = l0 + cT<<5 + 624
	goto bz
bw:
	cX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = k - cX
	cY = (Q + cX) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cY
	c0 = l0 + cY<<5 + 624
	goto bx
bp:
	gU = *(*int32)(unsafe.Add(a, uint32(l0)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	m.StepsLeft = b - 1
	gW = m.T0[gV].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+26)))
	if gX != 0 {
		gY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		c3 = *(*int32)(unsafe.Add(a, uint32(gY)+8))
		gZ = *(*int32)(unsafe.Add(a, uint32(c3)+4))
		*(*int32)(unsafe.Add(a, uint32(c3)+4)) = gZ | 16384
		g0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g1 = *(*int32)(unsafe.Add(a, uint32(g0)+8))
		g2 = *(*int32)(unsafe.Add(a, uint32(g1)+4))
		bm = g2
		goto bq
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
br:
	c5 = 1
	c6 = c4 - c5
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c6
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	c7 = (g4 + c5) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = c7
	bn = c6
	da = l0 + c7<<5 + 624
	goto bs
x:
	if dr&255 != 70 {
		goto p
	}
	ht = m.G0
	bC = ht - 16
	m.G0 = bC
	s = d - 936
	ds = *(*int32)(unsafe.Add(a, uint32(s)+756))
	if ds != 0 {
		goto bA
	}
	dv = bC + 15
	m.StepsLeft = b - 1
	hv = Fn3341(m, d, dv, 1)
	a = m.M
	b = m.StepsLeft
	if hv == 0 {
		goto y
	}
	dw = dv
bB:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if hw == 70 {
		goto y
	}
	hx = *(*int32)(unsafe.Add(a, uint32(s)+756))
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(s)+756)) = hx + dx
	hy = *(*int32)(unsafe.Add(a, uint32(s)+752))
	*(*int32)(unsafe.Add(a, uint32(s)+752)) = (hy - dx) & 3
y:
	m.G0 = bC + 16
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dy = A + hz<<5
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if hA == 0 {
		goto z
	}
	dz = c + 128
	bD = l0 + 88
	dA = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	dB = 0
	hC = *(*int32)(unsafe.Add(a, uint32(bD)+528))
	aG = hB - hC
	dC = aG + 1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if uint32(dC) < uint32(bE) {
		goto bC
	}
	dF = dB
	dG = dB
bD:
	*(*uint8)(unsafe.Add(a, uint32(dz)+1)) = uint8(dG)
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(dF)
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+129)))
	if hF == 0 {
		goto bE
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if hG == 0 {
		goto z
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(A+(hH+1)&3<<5))))
	bQ = hI
bF:
	if uint32((bQ-56)&255) < 16 {
		goto c
	}
	dX = bQ & 255
	if base.B2i32(uint32(dX-73) < 6)|base.B2i32(dX == 17) != 0 {
		goto c
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dY = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hY + dY
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = hZ&3 ^ dY
	an = T
	goto e
bt:
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	av = g8 - g9
	de = av + 1
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bp) <= uint32(de) {
		goto aL
	}
	if uint32(bp) <= uint32(av) {
		goto aI
	}
	bq = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	df = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ha = *(*int32)(unsafe.Add(a, uint32(df+av<<2)))
	if uint32(bq) < uint32(ha) {
		goto bG
	}
	hb = *(*int32)(unsafe.Add(a, uint32(df+de<<2)))
	if !(uint32(hb) <= uint32(bq)) {
		hc = int32(*(*uint8)(unsafe.Add(a, uint32(A+(bo+1)&3<<5))))
		dr = hc
		goto x
	}
bG:
	dg = (bo + 1) & 3
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(A+dg<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(hd)
	dh = au
	br = dg
	v = bq
	goto bu
A:
	dm = A + br<<5
	C = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	D = *(*int32)(unsafe.Add(a, uint32(h)+532))
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(D) < uint32(n) {
		goto bH
	}
	m.StepsLeft = b - 1
	Fn10874(m, D, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.StepsLeft = b - 1
	Fn10874(m, az, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	m.StepsLeft = b - 1
	Fn10874(m, aw, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	m.StepsLeft = b - 1
	Fn10874(m, W, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	m.StepsLeft = b - 1
	Fn10874(m, V, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(U+B<<2)))
	if uint32(hi) <= uint32(v) {
		goto bM
	}
	ax = 0
bN:
	di = l - 2
	if uint32(di) <= uint32(ax) {
		goto bO
	}
	ay = ax
	bs = di
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = 1
	dk = int32(uint32(bs-ay)>>(uint(dj)%32)) + ay
	az = dk + dj
	if uint32(l) <= uint32(az) {
		goto bI
	}
	bt = *(*int32)(unsafe.Add(a, uint32(U+az<<2)))
	hm = base.B2i32(uint32(v) < uint32(bt))
	if uint32(v) < uint32(bt) {
		goto bQ
	}
	bu = bs
bR:
	if uint32(v) < uint32(bt) {
		goto bS
	}
	aA = az
bT:
	if uint32(aA) < uint32(bu) {
		ay = aA
		bs = bu
		goto bP
	}
	bv = aA
bU:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = bv
	bw = bv
B:
	dl = bw
	goto A
bM:
	V = B + 1
	if uint32(l) <= uint32(V) {
		goto bL
	}
	hj = *(*int32)(unsafe.Add(a, uint32(U+V<<2)))
	if uint32(v) < uint32(hj) {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = V
	W = B + 2
	if uint32(l) <= uint32(W) {
		goto bK
	}
	hk = *(*int32)(unsafe.Add(a, uint32(U+W<<2)))
	if uint32(v) < uint32(hk) {
		bw = V
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = W
	aw = B + 3
	if uint32(l) <= uint32(aw) {
		goto bJ
	}
	hl = *(*int32)(unsafe.Add(a, uint32(U+aw<<2)))
	if uint32(v) < uint32(hl) {
		bw = W
		goto B
	}
	ax = aw
	goto bN
bV:
	dl = B
	goto A
bO:
	bv = ax
	goto bU
bQ:
	bu = dk
	goto bR
bS:
	aA = ay
	goto bT
C:
	if dl != dq {
		goto p
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	dr = hs
	goto x
bW:
	m.StepsLeft = b - 1
	Fn10874(m, aE, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.StepsLeft = b - 1
	Fn10874(m, aB, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	m.StepsLeft = b - 1
	Fn10874(m, Z, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	m.StepsLeft = b - 1
	Fn10874(m, Y, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(X+D<<2)))
	if uint32(hn) <= uint32(C) {
		goto b0
	}
	aC = 0
b1:
	dn = n - 2
	if uint32(dn) <= uint32(aC) {
		goto b2
	}
	aD = aC
	bx = dn
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = 1
	dp = int32(uint32(bx-aD)>>(uint(do)%32)) + aD
	aE = dp + do
	if uint32(n) <= uint32(aE) {
		goto bW
	}
	by = *(*int32)(unsafe.Add(a, uint32(X+aE<<2)))
	hr = base.B2i32(uint32(C) < uint32(by))
	if uint32(C) < uint32(by) {
		goto b4
	}
	bz = bx
b5:
	if uint32(C) < uint32(by) {
		goto b6
	}
	aF = aE
b7:
	if uint32(aF) < uint32(bz) {
		aD = aF
		bx = bz
		goto b3
	}
	bA = aF
b8:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = bA
	bB = bA
D:
	dq = bB
	goto C
b0:
	Y = D + 1
	if uint32(n) <= uint32(Y) {
		goto bZ
	}
	ho = *(*int32)(unsafe.Add(a, uint32(X+Y<<2)))
	if uint32(C) < uint32(ho) {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = Y
	Z = D + 2
	if uint32(n) <= uint32(Z) {
		goto bY
	}
	hp = *(*int32)(unsafe.Add(a, uint32(X+Z<<2)))
	if uint32(C) < uint32(hp) {
		bB = Y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = Z
	aB = D + 3
	if uint32(n) <= uint32(aB) {
		goto bX
	}
	hq = *(*int32)(unsafe.Add(a, uint32(X+aB<<2)))
	if uint32(C) < uint32(hq) {
		bB = Z
		goto D
	}
	aC = aB
	goto b1
b9:
	dq = D
	goto C
b2:
	bA = aC
	goto b8
b4:
	bz = dp
	goto b5
b6:
	aF = aD
	goto b7
bA:
	dt = 1
	*(*int32)(unsafe.Add(a, uint32(s)+756)) = ds - dt
	hu = *(*int32)(unsafe.Add(a, uint32(s)+752))
	du = (hu + dt) & 3
	*(*int32)(unsafe.Add(a, uint32(s)+752)) = du
	dw = s + du<<5 + 624
	goto bB
z:
	dH = c + 128
	aa = d - 936
	dI = *(*int32)(unsafe.Add(a, uint32(aa)+756))
	if dI != 0 {
		goto ca
	}
	m.StepsLeft = b - 1
	hL = Fn3341(m, d, dH, 0)
	a = m.M
	b = m.StepsLeft
	dK = hL
cb:
	if dK == 0 {
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hM + dL
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dM - dL) & 3
	i = l0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	F = *(*int32)(unsafe.Add(a, uint32(i)+532))
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(F) < uint32(o) {
		goto cc
	}
	m.StepsLeft = b - 1
	Fn10874(m, F, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	m.StepsLeft = b - 1
	Fn10874(m, aG, bE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	if uint32(bE) <= uint32(aG) {
		goto cd
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(dD+aG<<2)))
	if uint32(hD) <= uint32(dA) {
		goto ce
	}
	dE = 0
cf:
	dF = dE
	dG = 1
	goto bD
ce:
	hE = *(*int32)(unsafe.Add(a, uint32(dD+dC<<2)))
	dE = base.B2i32(uint32(dA) < uint32(hE))
	goto cf
bE:
	m.StepsLeft = b - 1
	Fn11114(m, d, 134, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
ca:
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(aa)+756)) = dI - bF
	hJ = *(*int32)(unsafe.Add(a, uint32(aa)+752))
	dJ = (hJ + bF) & 3
	*(*int32)(unsafe.Add(a, uint32(aa)+752)) = dJ
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(aa+dJ<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(hK)
	dK = bF
	goto cb
E:
	dR = A + dM<<5
	G = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	H = *(*int32)(unsafe.Add(a, uint32(i)+532))
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(H) < uint32(p) {
		goto cg
	}
	m.StepsLeft = b - 1
	Fn10874(m, H, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m.StepsLeft = b - 1
	Fn10874(m, aK, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	m.StepsLeft = b - 1
	Fn10874(m, aH, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	m.StepsLeft = b - 1
	Fn10874(m, ad, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	m.StepsLeft = b - 1
	Fn10874(m, ac, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(ab+F<<2)))
	if uint32(hN) <= uint32(E) {
		goto cl
	}
	aI = 0
cm:
	dN = o - 2
	if uint32(dN) <= uint32(aI) {
		goto cn
	}
	aJ = aI
	bG = dN
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = 1
	dP = int32(uint32(bG-aJ)>>(uint(dO)%32)) + aJ
	aK = dP + dO
	if uint32(o) <= uint32(aK) {
		goto ch
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ab+aK<<2)))
	hR = base.B2i32(uint32(E) < uint32(bH))
	if uint32(E) < uint32(bH) {
		goto cp
	}
	bI = bG
cq:
	if uint32(E) < uint32(bH) {
		goto cr
	}
	aL = aK
cs:
	if uint32(aL) < uint32(bI) {
		aJ = aL
		bG = bI
		goto co
	}
	bJ = aL
ct:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = bJ
	bK = bJ
F:
	dQ = bK
	goto E
cl:
	ac = F + 1
	if uint32(o) <= uint32(ac) {
		goto ck
	}
	hO = *(*int32)(unsafe.Add(a, uint32(ab+ac<<2)))
	if uint32(E) < uint32(hO) {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = ac
	ad = F + 2
	if uint32(o) <= uint32(ad) {
		goto cj
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ab+ad<<2)))
	if uint32(E) < uint32(hP) {
		bK = ac
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = ad
	aH = F + 3
	if uint32(o) <= uint32(aH) {
		goto ci
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(ab+aH<<2)))
	if uint32(E) < uint32(hQ) {
		bK = ad
		goto F
	}
	aI = aH
	goto cm
cu:
	dQ = F
	goto E
cn:
	bJ = aI
	goto ct
cp:
	bI = dP
	goto cq
cr:
	aL = aJ
	goto cs
G:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if dQ != dV {
		goto cv
	}
	dW = hX
cw:
	bQ = dW
	goto bF
cx:
	m.StepsLeft = b - 1
	Fn10874(m, aP, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	m.StepsLeft = b - 1
	Fn10874(m, aM, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	m.StepsLeft = b - 1
	Fn10874(m, ag, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	m.StepsLeft = b - 1
	Fn10874(m, af, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(ae+H<<2)))
	if uint32(hS) <= uint32(G) {
		goto cB
	}
	aN = 0
cC:
	dS = p - 2
	if uint32(dS) <= uint32(aN) {
		goto cD
	}
	aO = aN
	bL = dS
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = 1
	dU = int32(uint32(bL-aO)>>(uint(dT)%32)) + aO
	aP = dU + dT
	if uint32(p) <= uint32(aP) {
		goto cx
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ae+aP<<2)))
	hW = base.B2i32(uint32(G) < uint32(bM))
	if uint32(G) < uint32(bM) {
		goto cF
	}
	bN = bL
cG:
	if uint32(G) < uint32(bM) {
		goto cH
	}
	aQ = aP
cI:
	if uint32(aQ) < uint32(bN) {
		aO = aQ
		bL = bN
		goto cE
	}
	bO = aQ
cJ:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = bO
	bP = bO
H:
	dV = bP
	goto G
cB:
	af = H + 1
	if uint32(p) <= uint32(af) {
		goto cA
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ae+af<<2)))
	if uint32(G) < uint32(hT) {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = af
	ag = H + 2
	if uint32(p) <= uint32(ag) {
		goto cz
	}
	hU = *(*int32)(unsafe.Add(a, uint32(ae+ag<<2)))
	if uint32(G) < uint32(hU) {
		bP = af
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = ag
	aM = H + 3
	if uint32(p) <= uint32(aM) {
		goto cy
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ae+aM<<2)))
	if uint32(G) < uint32(hV) {
		bP = ag
		goto H
	}
	aN = aM
	goto cC
cK:
	dV = H
	goto G
cD:
	bO = aN
	goto cJ
cF:
	bN = dU
	goto cG
cH:
	aQ = aO
	goto cI
cv:
	dW = 1
	goto cw
bk:
	dZ = 1
	d0 = k - dZ
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = d0
	d1 = (Q + dZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = d1
	bR = d0
	d4 = l0 + d1<<5 + 624
	goto bl
I:
	en = 255
	eo = a4 & en
	if base.B2i32(eo == 17)|base.B2i32(uint32((a4-56)&en) < 16) == 0 {
		goto cL
	}
	if eo != 65 {
		goto c
	}
	ir = m.G0
	b6 = ir - 16
	m.G0 = b6
	t = d - 936
	eq = *(*int32)(unsafe.Add(a, uint32(t)+756))
	if eq != 0 {
		goto cM
	}
	et = b6 + 15
	m.StepsLeft = b - 1
	it = Fn3341(m, d, et, 0)
	a = m.M
	b = m.StepsLeft
	if it == 0 {
		goto J
	}
	eu = et
cN:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if iu == 65 {
		goto J
	}
	iv = *(*int32)(unsafe.Add(a, uint32(t)+756))
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(t)+756)) = iv + ev
	iw = *(*int32)(unsafe.Add(a, uint32(t)+752))
	*(*int32)(unsafe.Add(a, uint32(t)+752)) = (iw - ev) & 3
J:
	m.G0 = b6 + 16
	ew = c + 128
	L = d - 936
	ix = *(*int32)(unsafe.Add(a, uint32(L)+756))
	if ix != 0 {
		goto cO
	}
	m.StepsLeft = b - 1
	iA = Fn3341(m, d, ew, 1)
	a = m.M
	b = m.StepsLeft
	if iA != 0 {
		goto cP
	}
	ey = 0
cQ:
	ez = ey
cR:
	if ez == 0 {
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if iD == 110 {
		goto cS
	}
	eC = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eA + eC
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = iF&3 ^ eC
	an = 0
	goto e
bm:
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	aT = h3 - h4
	d8 = aT + 1
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bT) <= uint32(d8) {
		goto aG
	}
	if uint32(bT) <= uint32(aT) {
		goto aH
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	h5 = *(*int32)(unsafe.Add(a, uint32(d9+aT<<2)))
	if uint32(bU) < uint32(h5) {
		goto cT
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(d9+d8<<2)))
	if !(uint32(h6) <= uint32(bU)) {
		h7 = int32(*(*uint8)(unsafe.Add(a, uint32(aS+(bS+1)&3<<5))))
		a4 = h7
		goto I
	}
cT:
	ea = (bS + 1) & 3
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(aS+ea<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(h8)
	ec = aR
	bV = ea
	w = bU
	goto bn
K:
	eh = aS + bV<<5
	J = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	K = *(*int32)(unsafe.Add(a, uint32(j)+532))
	r = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(K) < uint32(r) {
		goto cU
	}
	m.StepsLeft = b - 1
	Fn10874(m, K, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	m.StepsLeft = b - 1
	Fn10874(m, aX, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	m.StepsLeft = b - 1
	Fn10874(m, aU, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	m.StepsLeft = b - 1
	Fn10874(m, aj, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m.StepsLeft = b - 1
	Fn10874(m, ai, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	id = *(*int32)(unsafe.Add(a, uint32(ah+I<<2)))
	if uint32(id) <= uint32(w) {
		goto cZ
	}
	aV = 0
c0:
	ed = q - 2
	if uint32(ed) <= uint32(aV) {
		goto c1
	}
	aW = aV
	bW = ed
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = 1
	ef = int32(uint32(bW-aW)>>(uint(ee)%32)) + aW
	aX = ef + ee
	if uint32(q) <= uint32(aX) {
		goto cV
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ah+aX<<2)))
	ii = base.B2i32(uint32(w) < uint32(bX))
	if uint32(w) < uint32(bX) {
		goto c3
	}
	bY = bW
c4:
	if uint32(w) < uint32(bX) {
		goto c5
	}
	aY = aX
c6:
	if uint32(aY) < uint32(bY) {
		aW = aY
		bW = bY
		goto c2
	}
	bZ = aY
c7:
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = bZ
	b0 = bZ
L:
	eg = b0
	goto K
cZ:
	ai = I + 1
	if uint32(q) <= uint32(ai) {
		goto cY
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ah+ai<<2)))
	if uint32(w) < uint32(ie) {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = ai
	aj = I + 2
	if uint32(q) <= uint32(aj) {
		goto cX
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ah+aj<<2)))
	if uint32(w) < uint32(ig) {
		b0 = ai
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = aj
	aU = I + 3
	if uint32(q) <= uint32(aU) {
		goto cW
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ah+aU<<2)))
	if uint32(w) < uint32(ih) {
		b0 = aj
		goto L
	}
	aV = aU
	goto c0
c8:
	eg = I
	goto K
c1:
	bZ = aV
	goto c7
c3:
	bY = ef
	goto c4
c5:
	aY = aW
	goto c6
M:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if el != eg {
		goto c9
	}
	em = io
da:
	a4 = em
	goto I
db:
	m.StepsLeft = b - 1
	Fn10874(m, a2, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	m.StepsLeft = b - 1
	Fn10874(m, aZ, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	m.StepsLeft = b - 1
	Fn10874(m, am, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
de:
	m.StepsLeft = b - 1
	Fn10874(m, al, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(ak+K<<2)))
	if uint32(ij) <= uint32(J) {
		goto df
	}
	a0 = 0
dg:
	ei = r - 2
	if uint32(ei) <= uint32(a0) {
		goto dh
	}
	a1 = a0
	b1 = ei
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = 1
	ek = int32(uint32(b1-a1)>>(uint(ej)%32)) + a1
	a2 = ek + ej
	if uint32(r) <= uint32(a2) {
		goto db
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ak+a2<<2)))
	in = base.B2i32(uint32(J) < uint32(b2))
	if uint32(J) < uint32(b2) {
		goto dj
	}
	b3 = b1
dk:
	if uint32(J) < uint32(b2) {
		goto dl
	}
	a3 = a2
dm:
	if uint32(a3) < uint32(b3) {
		a1 = a3
		b1 = b3
		goto di
	}
	b4 = a3
dn:
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = b4
	b5 = b4
N:
	el = b5
	goto M
df:
	al = K + 1
	if uint32(r) <= uint32(al) {
		goto de
	}
	ik = *(*int32)(unsafe.Add(a, uint32(ak+al<<2)))
	if uint32(J) < uint32(ik) {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = al
	am = K + 2
	if uint32(r) <= uint32(am) {
		goto dd
	}
	il = *(*int32)(unsafe.Add(a, uint32(ak+am<<2)))
	if uint32(J) < uint32(il) {
		b5 = al
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = am
	aZ = K + 3
	if uint32(r) <= uint32(aZ) {
		goto dc
	}
	im = *(*int32)(unsafe.Add(a, uint32(ak+aZ<<2)))
	if uint32(J) < uint32(im) {
		b5 = am
		goto N
	}
	a0 = aZ
	goto dg
do:
	el = K
	goto M
dh:
	b4 = a0
	goto dn
dj:
	b3 = ek
	goto dk
dl:
	a3 = a1
	goto dm
c9:
	em = 1
	goto da
cL:
	if uint32((a4-73)&255) < 6 {
		goto c
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ep = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ip + ep
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iq - ep) & 3
	an = 0
	goto e
cM:
	er = 1
	*(*int32)(unsafe.Add(a, uint32(t)+756)) = eq - er
	is = *(*int32)(unsafe.Add(a, uint32(t)+752))
	es = (is + er) & 3
	*(*int32)(unsafe.Add(a, uint32(t)+752)) = es
	eu = t + es<<5 + 624
	goto cN
cO:
	iy = *(*int32)(unsafe.Add(a, uint32(L)+752))
	ex = 1
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(L+(iy+ex)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ew))) = uint8(iz)
	ez = ex
	goto cR
cP:
	iB = *(*int32)(unsafe.Add(a, uint32(L)+756))
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(L)+756)) = iB + b7
	iC = *(*int32)(unsafe.Add(a, uint32(L)+752))
	*(*int32)(unsafe.Add(a, uint32(L)+752)) = (iC - b7) & 3
	ey = b7
	goto cQ
cS:
	eB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eA + eB
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iE - eB) & 3
	goto c
a9:
	eD = 1
	eE = k - eD
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eE
	eF = (Q + eD) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eF
	b8 = eE
	eI = l0 + eF<<5 + 624
	goto ba
bb:
	iJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(iJ+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(eL)
	a5 = eL
	goto bc
dp:
	eQ = base.B2i32(uint32((N-25)&255) < 3)
	goto bf
bd:
	eP = N - 72
	if base.B2i32(35 <= uint32(eP&255))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(eP))%64)))&1 == 0) != 0 {
		goto dp
	}
	goto be
bg:
	eS = 1
	*(*int32)(unsafe.Add(a, uint32(u)+756)) = eR - eS
	iP = *(*int32)(unsafe.Add(a, uint32(u)+752))
	eT = (iP + eS) & 3
	*(*int32)(unsafe.Add(a, uint32(u)+752)) = eT
	eV = u + eT<<5 + 624
	goto bh
bi:
	iU = *(*int32)(unsafe.Add(a, uint32(eX<<2)+uint32(_consts[4])))
	eY = iU
	goto bj
a4:
	a6 = 0
	a7 = S
	goto i
a5:
	eZ = 1
	e0 = k - eZ
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = e0
	e1 = (Q + eZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = e1
	cb = e0
	e4 = l0 + e1<<5 + 624
	goto a6
a7:
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fa = l0 + (iY+1)&3<<5 + 624
	goto a8
aM:
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ff = ja
	goto aN
aO:
	fi = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fh - fi
	je = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fj = (je + fi) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fj
	fl = l0 + fj<<5 + 624
	goto aP
aQ:
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jg + fn
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jh - fn) & 3
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
	ji = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if ji != 1 {
		goto aJ
	}
	jj = *(*int32)(unsafe.Add(a, uint32(c)+128))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+136))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn2623(m, jj, jk, jl, 0)
	a = m.M
	b = m.StepsLeft
	e = g
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8424367
	m.StepsLeft = b - 1
	Fn2623(m, l0, ao, 164, c)
	a = m.M
	b = m.StepsLeft
	e = g
	goto a
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8497331
	m.StepsLeft = b - 1
	Fn2623(m, l0, ao, 164, c+16)
	a = m.M
	b = m.StepsLeft
	e = g
	goto a
aV:
	ce = 1093
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	jm = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if jm == 1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
	fs = ce
	goto a1
aY:
	if x == 16 {
		goto dq
	}
	fp = 0
dr:
	if x == 18 {
		goto ds
	}
	cf = fp
dt:
	if cf == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cf
	jn = 0
	jo = m.G0
	y = jo - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ao
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(jn)
	m.StepsLeft = b - 1
	jp = Fn2739(m, l0, y+4, 171, y+12)
	a = m.M
	b = m.StepsLeft
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if 3 <= uint32(jq) {
		goto du
	}
	m.G0 = y + 16
	if jp != 0 {
		goto j
	}
	e = g
	goto a
dq:
	fp = 8432773
	goto dr
ds:
	cf = 8482065
	goto dt
du:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fq = *(*int32)(unsafe.Add(a, uint32(jr)+8))
	js = int32(*(*uint16)(unsafe.Add(a, uint32(fq)+33)))
	jt = js & 65023
	*(*uint16)(unsafe.Add(a, uint32(fq)+33)) = uint16(jt)
	goto j
a0:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	ft = 0
	m.StepsLeft = b - 1
	jz = Fn2781(m, l0, ft, l1, 1, ft)
	a = m.M
	b = m.StepsLeft
	fv = jz
	goto a3
ay:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 280, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
az:
	jT = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, jT, 133, c+48, 2)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
aA:
	jW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = jW + 1
	jX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(jX) < uint32(ci) {
		goto dv
	}
dw:
	jZ = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if uint32(jZ) < uint32(ci) {
		goto dx
	}
dy:
	m.StepsLeft = b - 1
	bb = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		base.MemoryFill(m, bb, int32(0), int32(400))
		j2 = *(*int32)(unsafe.Add(a, uint32(f)))
		j3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(j2+j3<<2))) = bb
		j4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = j4 + 1
		bd = bb
		goto o
	}
O:
	j5 = 1
	*(*uint8)(unsafe.Add(a, uint32(jV)+73)) = uint8(j5)
	bd = 0
	goto o
dv:
	m.StepsLeft = b - 1
	jY = Fn2953(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if jY == 0 {
		goto O
	}
	goto dw
dx:
	j0 = *(*int32)(unsafe.Add(a, uint32(f)+144))
	m.StepsLeft = b - 1
	j1 = Fn2953(m, f+140, ci-j0)
	a = m.M
	b = m.StepsLeft
	if j1 == 0 {
		goto O
	}
	goto dy
h:
	m.StepsLeft = b - 1
	kb = Fn2783(m, l0, l1, be, c+114, c+72)
	a = m.M
	b = m.StepsLeft
	kc = *(*int32)(unsafe.Add(a, uint32(c)+128))
	kd = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(kc))) = kd
	if kb != 0 {
		goto g
	}
	e = 0
	goto a
aD:
	be = 1059
	goto h
aC:
	be = 1078
	goto h
aB:
	be = 1060
	goto h
ak:
	fD = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, gf, 683, fD)
	a = m.M
	b = m.StepsLeft
	e = fD
	goto a
m:
	m.StepsLeft = b - 1
	kI = Fn2793(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if kI == 0 {
		goto dz
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if kJ == 0 {
		goto dA
	}
	m.StepsLeft = b - 1
	kK = Fn2633(m, l0, c+76)
	a = m.M
	b = m.StepsLeft
	if kK != 0 {
		goto dB
	}
	ga = 0
dC:
	e = ga
	goto a
am:
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fE != 0 {
		goto dD
	}
	m.StepsLeft = b - 1
	kf = Fn3341(m, d, c+128, 2)
	a = m.M
	b = m.StepsLeft
	if kf == 0 {
		goto dE
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	fI = kg
dF:
	if fI&255 == 2 {
		goto dG
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 283, 0, 1)
	a = m.M
	b = m.StepsLeft
dE:
	e = 0
	goto a
dG:
	fJ = c + 128
	O = d - 936
	kh = *(*int32)(unsafe.Add(a, uint32(O)+756))
	if kh != 0 {
		goto dH
	}
	m.StepsLeft = b - 1
	kk = Fn3341(m, d, fJ, 1)
	a = m.M
	b = m.StepsLeft
	if kk != 0 {
		goto dI
	}
	fL = 0
dJ:
	fM = fL
dK:
	if fM == 0 {
		goto f
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if kn != 2 {
		goto dL
	}
dM:
	kp = m.G0
	aq = kp - 16
	m.G0 = aq
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fN != 0 {
		goto dN
	}
	m.StepsLeft = b - 1
	kr = Fn3341(m, l0+936, aq+15, 2)
	a = m.M
	b = m.StepsLeft
	if kr == 0 {
		goto dO
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+15)))
	fR = ks
dP:
	if 2 == fR {
		goto dQ
	}
	fS = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 282, fS)
	a = m.M
	b = m.StepsLeft
	cm = fS
P:
	m.G0 = aq + 16
	if cm == 0 {
		goto f
	}
	fT = c + 128
	P = d - 936
	kt = *(*int32)(unsafe.Add(a, uint32(P)+756))
	if kt != 0 {
		goto dR
	}
	m.StepsLeft = b - 1
	kw = Fn3341(m, d, fT, 1)
	a = m.M
	b = m.StepsLeft
	if kw != 0 {
		goto dS
	}
	fV = 0
dT:
	fW = fV
dU:
	if fW == 0 {
		goto f
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if kz != 16 {
		goto dV
	}
dW:
	fX = 16
	kB = m.G0
	ar = kB - fX
	m.G0 = ar
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fY != 0 {
		goto dX
	}
	m.StepsLeft = b - 1
	kD = Fn3341(m, l0+936, ar+15, 2)
	a = m.M
	b = m.StepsLeft
	if kD == 0 {
		goto dY
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+15)))
	f2 = kE
dZ:
	if fX == f2 {
		goto d0
	}
	f3 = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 264, f3)
	a = m.M
	b = m.StepsLeft
	cp = f3
Q:
	m.G0 = ar + 16
	if cp != 0 {
		goto m
	}
f:
	e = 0
	goto a
dD:
	fF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fE - fF
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fG = (ke + fF) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fG
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fG<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(fH)
	fI = fH
	goto dF
dH:
	ki = *(*int32)(unsafe.Add(a, uint32(O)+752))
	fK = 1
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(O+(ki+fK)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(fJ))) = uint8(kj)
	fM = fK
	goto dK
dI:
	kl = *(*int32)(unsafe.Add(a, uint32(O)+756))
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(O)+756)) = kl + ck
	km = *(*int32)(unsafe.Add(a, uint32(O)+752))
	*(*int32)(unsafe.Add(a, uint32(O)+752)) = (km - ck) & 3
	fL = ck
	goto dJ
dL:
	cl = 0
	m.StepsLeft = b - 1
	ko = Fn2780(m, l0, cl, l1, 1, cl)
	a = m.M
	b = m.StepsLeft
	if ko == cl {
		goto f
	}
	goto dM
dN:
	fO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fN - fO
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fP = (kq + fO) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fP
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fP<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(aq)+15)) = uint8(fQ)
	fR = fQ
	goto dP
dO:
	cm = 0
	goto P
dQ:
	cm = 1
	goto P
dR:
	ku = *(*int32)(unsafe.Add(a, uint32(P)+752))
	fU = 1
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(P+(ku+fU)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(kv)
	fW = fU
	goto dU
dS:
	kx = *(*int32)(unsafe.Add(a, uint32(P)+756))
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(P)+756)) = kx + cn
	ky = *(*int32)(unsafe.Add(a, uint32(P)+752))
	*(*int32)(unsafe.Add(a, uint32(P)+752)) = (ky - cn) & 3
	fV = cn
	goto dT
dV:
	co = 0
	m.StepsLeft = b - 1
	kA = Fn2780(m, l0, co, l1, 1, co)
	a = m.M
	b = m.StepsLeft
	if kA == co {
		goto f
	}
	goto dW
dX:
	fZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fY - fZ
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f0 = (kC + fZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = f0
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f0<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ar)+15)) = uint8(f1)
	f2 = f1
	goto dZ
dY:
	cp = 0
	goto Q
d0:
	cp = 1
	goto Q
an:
	f6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = f5 - f6
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f7 = (kF + f6) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = f7
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f7<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(f8)
	f9 = f8
	goto ap
dz:
	e = 0
	goto a
dA:
	R = 1
	goto d
dB:
	ga = 9
	goto dC
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+92))
	kM = *(*int32)(unsafe.Add(a, uint32(bf)+700))
	kN = *(*int32)(unsafe.Add(a, uint32(bf)+704))
	*(*int32)(unsafe.Add(a, uint32(kM+kN<<2))) = gb
	kO = *(*int32)(unsafe.Add(a, uint32(bf)+704))
	*(*int32)(unsafe.Add(a, uint32(bf)+704)) = kO + 1
	goto ar
as:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+84))
	kP = *(*int32)(unsafe.Add(a, uint32(bg)+140))
	kQ = *(*int32)(unsafe.Add(a, uint32(bg)+144))
	*(*int32)(unsafe.Add(a, uint32(kP+kQ<<2))) = gc
	kR = *(*int32)(unsafe.Add(a, uint32(bg)+144))
	*(*int32)(unsafe.Add(a, uint32(bg)+144)) = kR + 1
	goto at
}
func Fn2920(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var S, gd, c, ge, gf, bh, gg, gh, gi, gj, bi, cq, cr, cs, gk, ct int32
	var bj, cu, gl, cv, gm, cw, cx, gn, gp, gq, gr, gs, gt, gu, cy, gv int32
	var cz, gw, bk, gx, gy, as, at, d, cA, cB, gz, cC, cD, gA, gB, cE int32
	var cF, gC, gD, cG, cH, cI, cJ, cK, cL, cM, cN, gE, gF, cO, cP, gG int32
	var cQ, gH, k, Q, cR, bl, gI, cS, cT, cU, gJ, cV, gK, gL, cW, gM int32
	var gN, cX, cY, cZ, gO, c0, gP, gQ, c1, gR, gS, gT, c2, gU, gV, gW int32
	var gX, gY, c3, gZ, g0, g1, g2, bm, T, g3, c4, c5, c6, g4, c7, c8 int32
	var g5, c9, bn, da, g6, db, dc, g7, au, A, bo, dd, g8, g9, av, de int32
	var bp, bq, df, ha, hb, hc, dg, hd, he, hf, hg, hh, dh, br, v, h int32
	var B, l, U, hi, V, hj, W, hk, aw, hl, ax, di, ay, bs, dj, dk int32
	var az, bt, hm, bu, aA, bv, bw, dl, dm, C, D, n, X, hn, Y, ho int32
	var Z, hp, aB, hq, aC, dn, aD, bx, do, dp, aE, by, hr, bz, aF, bA int32
	var bB, dq, hs, dr, ht, bC, s, ds, dt, hu, du, dv, hv, dw, hw, hx int32
	var dx, hy, hz, dy, hA, dz, bD, dA, hB, dB, hC, aG, dC, bE, dD, hD int32
	var hE, dE, dF, dG, hF, hG, hH, hI, dH, aa, dI, bF, hJ, dJ, hK, hL int32
	var dK, hM, dL, dM, i, E, F, o, ab, hN, ac, hO, ad, hP, aH, hQ int32
	var aI, dN, aJ, bG, dO, dP, aK, bH, hR, bI, aL, bJ, bK, dQ, dR, G int32
	var H, p, ae, hS, af, hT, ag, hU, aM, hV, aN, dS, aO, bL, dT, dU int32
	var aP, bM, hW, bN, aQ, bO, bP, dV, hX, dW, bQ, dX, hY, dY, hZ, dZ int32
	var d0, d1, d2, h0, d3, bR, d4, h1, d5, d6, h2, aR, aS, bS, d7, h3 int32
	var h4, aT, d8, bT, bU, d9, h5, h6, h7, ea, h8, eb, h9, ia, ib, ic int32
	var ec, bV, w, j, I, q, ah, id, ai, ie, aj, ig, aU, ih, aV, ed int32
	var aW, bW, ee, ef, aX, bX, ii, bY, aY, bZ, b0, eg, eh, J, K, r int32
	var ak, ij, al, ik, am, il, aZ, im, a0, ei, a1, b1, ej, ek, a2, b2 int32
	var in, b3, a3, b4, b5, el, io, em, a4, en, eo, ip, ep, iq, ir, b6 int32
	var t, eq, er, is, es, et, it, eu, iu, iv, ev, iw, ew, L, ix, iy int32
	var ex, iz, iA, iB, b7, iC, ey, ez, eA, iD, eB, iE, eC, iF, eD, eE int32
	var eF, eG, iG, eH, b8, eI, iH, eJ, eK, iI, b9, iJ, eL, eM, iK, iL int32
	var eN, iM, iN, a5, N, eO, eP, eQ, iO, ca, u, eR, eS, iP, eT, eU int32
	var iQ, eV, iR, iS, eW, iT, eX, iU, eY, eZ, e0, e1, e2, iV, e3, cb int32
	var e4, iW, e5, e6, iX, cc, iY, e7, e8, iZ, i0, e9, i1, fa, i2, i3 int32
	var fb, i4, cd, i5, i6, i7, fc, i8, an, a6, a7, i9, ja, jb, jc, fd int32
	var jd, fe, ff, ao, g, fg, x, fh, fi, je, fj, fk, jf, fl, ap, fm int32
	var jg, fn, jh, ji, jj, jk, jl, fo, ce, jm, fp, cf, jn, jo, y, jp int32
	var jq, jr, fq, js, jt, fr, ju, z, jv, jw, jx, jy, fs, ft, jz, fu int32
	var jA, fv, jB, jC, jD, jE, jF, a8, jG, jH, a9, jI, jJ, jK, jL, jM int32
	var jN, jO, jP, jQ, cg, jR, fw, jS, f, fx, fy, fz, ba, fA, jT, jU int32
	var jV, ch, jW, ci, jX, jY, jZ, j0, j1, bb, j2, j3, j4, j5, j6, bc int32
	var j7, fB, bd, j8, cj, j9, ka, be, kb, kc, kd, fC, fD, fE, fF, ke int32
	var fG, fH, kf, kg, fI, fJ, O, kh, ki, fK, kj, kk, kl, ck, km, fL int32
	var fM, kn, cl, ko, kp, aq, fN, fO, kq, fP, fQ, kr, ks, fR, fS, cm int32
	var fT, P, kt, ku, fU, kv, kw, kx, cn, ky, fV, fW, kz, co, kA, fX int32
	var kB, ar, fY, fZ, kC, f0, f1, kD, kE, f2, f3, cp, f4, f5, f6, kF int32
	var f7, f8, kG, kH, f9, kI, kJ, kK, ga, e, kL, gb, bf, kM, kN, kO int32
	var gc, bg, kP, kQ, kR, kS, kT, R, kU, kV int32
	_, _, _, _, _, _ = hm, hr, hR, hW, ii, in
	S = 0
	gd = m.G0
	c = gd - 160
	m.G0 = c
	ge = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gf = *(*int32)(unsafe.Add(a, uint32(l0+ge<<5+628)))
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gg = *(*int32)(unsafe.Add(a, uint32(bh)+16))
	*(*int32)(unsafe.Add(a, uint32(bh)+16)) = c + 116
	gh = 9
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(gh)
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = gg
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = bh + 16
	gi = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gj = *(*int32)(unsafe.Add(a, uint32(gi)+8))
	bi = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	if bi&2 == S {
		goto R
	}
S:
	cr = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cr != 0 {
		goto T
	}
	bj = 0
	cu = c + 76
	m.StepsLeft = b - 1
	gl = Fn3359(m, l0+936, cu, bj)
	a = m.M
	b = m.StepsLeft
	if gl == bj {
		R = bj
		goto d
	}
	cv = cu
U:
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(cv))))
	if gm == 58 {
		goto V
	}
	bk = 1
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gx + bk
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gy - bk) & 3
	as = bk
	at = S
k:
	d = l0 + 936
	cA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cA != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	gA = Fn3359(m, d, c+76, 2)
	a = m.M
	b = m.StepsLeft
	if gA == 0 {
		goto X
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+76)))
	cE = gB
Y:
	cF = cE & 255
	if cF == 15 {
		goto Z
	}
	if cF == 58 {
		goto aa
	}
	cJ = 262
ab:
	m.StepsLeft = b - 1
	Fn11114(m, l0, cJ, 0, 1)
	a = m.M
	b = m.StepsLeft
X:
	R = 0
d:
	kU = *(*int32)(unsafe.Add(a, uint32(c)+116))
	kV = *(*int32)(unsafe.Add(a, uint32(c)+120))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kV
	m.G0 = c + 160
	m.StepsLeft = b
	return R
ac:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
R:
	cq = 0
	if int32(uint32(bi&16384)>>14)&base.B2i32(bi&6 != cq) == cq {
		as = 1
		at = S
		goto k
	}
	goto S
T:
	cs = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cr - cs
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ct = (gk + cs) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ct
	cv = l0 + ct<<5 + 624
	goto U
V:
	cw = 0
	cx = 1
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gp = *(*int32)(unsafe.Add(a, uint32(gn)+8))
	gq = *(*int32)(unsafe.Add(a, uint32(gp)+4))
	if gq&16386 != 2 {
		as = cw
		at = cx
		goto k
	}
	gr = *(*int32)(unsafe.Add(a, uint32(l0)))
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	m.StepsLeft = b - 1
	gt = m.T0[gs].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+26)))
	if gu != 0 {
		gv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		cz = *(*int32)(unsafe.Add(a, uint32(gv)+8))
		gw = *(*int32)(unsafe.Add(a, uint32(cz)+4))
		*(*int32)(unsafe.Add(a, uint32(cz)+4)) = gw | 16384
		as = cw
		at = cx
		goto k
	}
	cy = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, cy, 1)
	a = m.M
	b = m.StepsLeft
	R = cy
	goto d
Z:
	cK = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(cK)
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(cK)
	cL = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if cL != 0 {
		goto ad
	}
	m.StepsLeft = b - 1
	gE = Fn3359(m, d, c+159, 1)
	a = m.M
	b = m.StepsLeft
	if gE == 0 {
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cO = 1
	cP = gF + cO
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cP
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cQ = (gG - cO) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cQ
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+159)))
	k = cP
	Q = cQ
	cR = gH
ae:
	bl = cR & 255
	switch bl - 40 {
	case 0:
		goto af
	case 1:
		goto ag
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 19, 20, 21, 22, 24, 25, 26, 27, 28, 29:
		goto l
	case 18:
		goto ah
	case 23:
		goto ai
	case 30:
		goto aj
	default:
	}
	if bl != 2 {
		goto l
	}
	gI = 1095
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(gI)
g:
	fC = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	if base.B2i32(fC != 1094)&at != 0 {
		goto ak
	}
	switch fC - 1093 {
	case 0:
		f4 = 10
		goto al
	default:
	case 2:
		goto am
	}
	f4 = 11
al:
	*(*uint8)(unsafe.Add(a, uint32(c)+124)) = uint8(f4)
	f5 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if f5 != 0 {
		goto an
	}
	m.StepsLeft = b - 1
	kG = Fn3359(m, d, c+128, 2)
	a = m.M
	b = m.StepsLeft
	if kG == 0 {
		goto ao
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	f9 = kH
ap:
	if f9&255 == 16 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 264, 0, 1)
	a = m.M
	b = m.StepsLeft
ao:
	e = 0
a:
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if kL == 0 {
		R = e
		goto d
	}
	gb = *(*int32)(unsafe.Add(a, uint32(c)+96))
	if gb != 0 {
		goto aq
	}
ar:
	gc = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if gc != 0 {
		goto as
	}
at:
	kS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	kT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kT
	R = e
	goto d
W:
	cB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = cA - cB
	gz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cC = (gz + cB) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cC
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0+cC<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+76)) = uint8(cD)
	cE = cD
	goto Y
aa:
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)+8))
	cG = *(*int32)(unsafe.Add(a, uint32(gD)+4))
	if int32(uint32(cG&16384)>>14) != 0 {
		goto au
	}
	cH = 221
av:
	if cG&6 != 0 {
		goto aw
	}
	cI = 221
ax:
	cJ = cI
	goto ab
au:
	cH = 262
	goto av
aw:
	cI = cH
	goto ax
b:
	e = 0
	goto a
ad:
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(cM+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+159)) = uint8(cN)
	k = cL
	Q = cM
	cR = cN
	goto ae
c:
	jM = *(*int32)(unsafe.Add(a, uint32(l0)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+4))
	m.StepsLeft = b - 1
	jO = m.T0[jN].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(jO)+20)))
	if jP == 1 {
		goto ay
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if jQ != 0 {
		goto ac
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jR = *(*int32)(unsafe.Add(a, uint32(cg)+20))
	*(*int32)(unsafe.Add(a, uint32(cg)+20)) = c + 76
	fw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+108)) = uint8(fw)
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	f = *(*int32)(unsafe.Add(a, uint32(jS)+80))
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+36))
	fz = fy + fw
	*(*int32)(unsafe.Add(a, uint32(fx)+36)) = fz
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cg + 20
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jR
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ba
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = fy
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = f
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = f
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	if fz == ba {
		goto az
	}
	jU = *(*int32)(unsafe.Add(a, uint32(fA)+8))
	jV = *(*int32)(unsafe.Add(a, uint32(jU)))
	ch = *(*int32)(unsafe.Add(a, uint32(f)+144))
	if ch == 0 {
		goto aA
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(f)+140))
	bc = *(*int32)(unsafe.Add(a, uint32(j6+ch<<2-4)))
	*(*int32)(unsafe.Add(a, uint32(f)+144)) = ch - 1
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(bc)+392)))
	if j7 == 0 {
		goto n
	}
	fB = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if fB == 0 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, fB)
	a = m.M
	b = m.StepsLeft
n:
	base.MemoryFill(m, bc, int32(0), int32(393))
	bd = bc
o:
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = bd
	if bd == 0 {
		goto b
	}
	j8 = 8
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(j8)
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cj + 16
	j9 = *(*int32)(unsafe.Add(a, uint32(cj)+16))
	*(*int32)(unsafe.Add(a, uint32(cj)+16)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = j9
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(c)+159)))
	switch ka - 41 {
	case 0:
		be = 1058
		goto h
	default:
	case 17:
		goto aB
	case 22:
		goto aC
	case 29:
		goto aD
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604647
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	jJ = *(*int32)(unsafe.Add(a, uint32(c)+128))
	jK = *(*int32)(unsafe.Add(a, uint32(c)+136))
	jL = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn2623(m, jJ, jK, jL, 0)
	a = m.M
	b = m.StepsLeft
	e = g
	goto a
aF:
	m.StepsLeft = b - 1
	Fn2623(m, l0, ao, 162, 0)
	a = m.M
	b = m.StepsLeft
	e = g
	goto a
aG:
	m.StepsLeft = b - 1
	Fn11114(m, d, 134, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
aH:
	jH = m.G0
	a9 = jH - 16
	m.G0 = a9
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = bT
	*(*int32)(unsafe.Add(a, uint32(a9))) = aT
	m.StepsLeft = b - 1
	jI = Fn10873(m, 8584077, a9)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = jI
	base.Wasm_trap_unreachable()
	for {
	}
aI:
	jF = m.G0
	a8 = jF - 16
	m.G0 = a8
	*(*int32)(unsafe.Add(a, uint32(a8)+4)) = bp
	*(*int32)(unsafe.Add(a, uint32(a8))) = av
	m.StepsLeft = b - 1
	jG = Fn10873(m, 8584077, a8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = jG
	base.Wasm_trap_unreachable()
	for {
	}
aJ:
	jE = 1095
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(jE)
	goto g
aK:
	jB = *(*int32)(unsafe.Add(a, uint32(c)+128))
	jC = *(*int32)(unsafe.Add(a, uint32(c)+148))
	jD = *(*int32)(unsafe.Add(a, uint32(c)+152))
	m.StepsLeft = b - 1
	Fn2623(m, jB, jC, jD, 0)
	a = m.M
	b = m.StepsLeft
	e = g
	goto a
aL:
	m.StepsLeft = b - 1
	Fn11114(m, d, 134, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto b
i:
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if i9 != 0 {
		goto aM
	}
	m.StepsLeft = b - 1
	jb = Fn3359(m, d, c+128, 1)
	a = m.M
	b = m.StepsLeft
	if jb == 0 {
		goto b
	}
	jc = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jc + fd
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fe = (jd - fd) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fe
	ff = fe
aN:
	ao = *(*int32)(unsafe.Add(a, uint32(l0+(ff<<5+32)&96+628)))
	g = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = l0
	fg = 1
	m.StepsLeft = b - 1
	x = Fn2906(m, l0, fg, l1, fg, c+128)
	a = m.M
	b = m.StepsLeft
	if x == g {
		e = g
		goto a
	}
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fh != 0 {
		goto aO
	}
	fk = c + 114
	m.StepsLeft = b - 1
	jf = Fn3359(m, d, fk, 1)
	a = m.M
	b = m.StepsLeft
	if jf == 0 {
		e = g
		goto a
	}
	fl = fk
aP:
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(fl))))
	fm = base.B2i32(ap == 65)
	if fm|base.B2i32(ap == 94) == 0 {
		goto aQ
	}
aR:
	if fm|base.B2i32(ap == 94) == 0 {
		goto aS
	}
	fo = base.B2i32(ap != 65)
	if fo|(a7^1) == 0 {
		goto aT
	}
	if a6^1|fo == 0 {
		goto aU
	}
	if ap == 94 {
		goto aV
	}
	ce = 1094
aW:
	*(*uint16)(unsafe.Add(a, uint32(c)+114)) = uint16(ce)
	if x&-2 == 30 {
		goto aX
	}
	if uint32(x-15) <= 4 {
		goto aY
	}
	if x == 27 {
		goto aZ
	}
	if (x-21)&-7 == 0 {
		goto j
	}
	if x != 13 {
		goto aF
	}
	fr = 0
	ju = m.G0
	z = ju - 16
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = fr
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = ao
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(fr)
	m.StepsLeft = b - 1
	jv = Fn2739(m, l0, z+4, 162, z+12)
	a = m.M
	b = m.StepsLeft
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if 3 <= uint32(jw) {
		goto a0
	}
	m.G0 = z + 16
	if jv == 0 {
		e = g
		goto a
	}
j:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
	jx = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if jx == 1 {
		goto aE
	}
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(c)+114)))
	fs = jy
a1:
	if fs&65535 == 1094 {
		goto a2
	}
	fu = 0
	m.StepsLeft = b - 1
	jA = Fn2906(m, l0, fu, l1, 1, fu)
	a = m.M
	b = m.StepsLeft
	fv = jA
a3:
	if fv != 0 {
		goto g
	}
	e = g
	goto a
e:
	a6 = an
	a7 = 0
	goto i
p:
	i7 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fc = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = i7 + fc
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (i8 - fc) & 3
	an = T
	goto e
q:
	cd = 1
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = i5 + cd
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (i6 - cd) & 3
	a6 = 0
	a7 = cd
	goto i
l:
	if as^1|base.B2i32(bl != 57) != 0 {
		goto a4
	}
	if k != 0 {
		goto a5
	}
	e2 = c + 128
	m.StepsLeft = b - 1
	iV = Fn3359(m, d, e2, 1)
	a = m.M
	b = m.StepsLeft
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if iV == 0 {
		cc = e3
		goto r
	}
	cb = e3
	e4 = e2
a6:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(e4))))
	if iW == 57 {
		cc = cb
		goto r
	}
	e5 = 1
	e6 = cb + e5
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = e6
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iX - e5) & 3
	cc = e6
r:
	if cc != 0 {
		goto a7
	}
	e7 = c + 128
	e8 = 0
	m.StepsLeft = b - 1
	iZ = Fn3359(m, d, e7, e8)
	a = m.M
	b = m.StepsLeft
	if iZ == e8 {
		goto b
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	e9 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = i0 + e9
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (i1 - e9) & 3
	fa = e7
a8:
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(fa))))
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fb = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = i3 + fb
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (i4 - fb) & 3
	a6 = base.B2i32(i2 == 65)
	a7 = S
	goto i
ai:
	if k != 0 {
		goto a9
	}
	eG = c + 128
	m.StepsLeft = b - 1
	iG = Fn3359(m, d, eG, 1)
	a = m.M
	b = m.StepsLeft
	eH = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if iG == 0 {
		b9 = eH
		goto s
	}
	b8 = eH
	eI = eG
ba:
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	if iH == 63 {
		b9 = b8
		goto s
	}
	eJ = 1
	eK = b8 + eJ
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eK
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iI - eJ) & 3
	b9 = eK
s:
	if b9 != 0 {
		goto bb
	}
	eM = 0
	m.StepsLeft = b - 1
	iK = Fn3359(m, d, c+128, eM)
	a = m.M
	b = m.StepsLeft
	if iK == eM {
		goto b
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eN = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iL + eN
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iM - eN) & 3
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	a5 = iN
bc:
	switch a5&255 - 11 {
	case 0, 2:
		goto c
	default:
	}
	if uint32((a5-56)&255) < 16 {
		goto c
	}
	N = a5 & 255
	if base.B2i32(uint32(N-73) < 6)|base.B2i32(N == 17) != 0 {
		goto c
	}
	if N == 94 {
		goto q
	}
	eO = 28
	if uint32(eO) <= uint32((N-eO)&255) {
		goto bd
	}
be:
	eQ = 1
bf:
	if eQ == 0 {
		goto q
	}
	iO = m.G0
	ca = iO - 16
	m.G0 = ca
	u = d - 936
	eR = *(*int32)(unsafe.Add(a, uint32(u)+756))
	if eR != 0 {
		goto bg
	}
	eU = ca + 15
	m.StepsLeft = b - 1
	iQ = Fn3359(m, d, eU, 0)
	a = m.M
	b = m.StepsLeft
	if iQ == 0 {
		goto t
	}
	eV = eU
bh:
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(eV))))
	if iR == N {
		goto t
	}
	iS = *(*int32)(unsafe.Add(a, uint32(u)+756))
	eW = 1
	*(*int32)(unsafe.Add(a, uint32(u)+756)) = iS + eW
	iT = *(*int32)(unsafe.Add(a, uint32(u)+752))
	*(*int32)(unsafe.Add(a, uint32(u)+752)) = (iT - eW) & 3
t:
	m.G0 = ca + 16
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if uint32(eX) <= 125 {
		goto bi
	}
	eY = 8573029
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = eY
	m.StepsLeft = b - 1
	Fn11114(m, l0, 297, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
aj:
	if k != 0 {
		goto bk
	}
	d2 = c + 128
	m.StepsLeft = b - 1
	h0 = Fn3359(m, d, d2, 1)
	a = m.M
	b = m.StepsLeft
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if h0 == 0 {
		aR = d3
		goto u
	}
	bR = d3
	d4 = d2
bl:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(d4))))
	if h1 == 70 {
		aR = bR
		goto u
	}
	d5 = 1
	d6 = bR + d5
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = d6
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (h2 - d5) & 3
	aR = d6
u:
	aS = l0 + 624
	bS = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d7 = aS + bS<<5
	if aR != 0 {
		goto bm
	}
	eb = 0
	m.StepsLeft = b - 1
	h9 = Fn3359(m, d, c+128, eb)
	a = m.M
	b = m.StepsLeft
	if h9 == eb {
		goto b
	}
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ib = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	ic = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ec = ia + 1
	bV = ic
	w = ib
bn:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ec
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (bV - 1) & 3
	j = l0 + 88
	I = *(*int32)(unsafe.Add(a, uint32(j)+532))
	q = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(I) < uint32(q) {
		goto bo
	}
	m.StepsLeft = b - 1
	Fn10874(m, I, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ah:
	gS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+8))
	c2 = *(*int32)(unsafe.Add(a, uint32(gT)+4))
	if c2&16390 == 2 {
		goto bp
	}
	bm = c2
bq:
	T = 0
	if base.B2i32(bm&6 == T)|base.B2i32(bm&16384 == T) != 0 {
		an = T
		goto e
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+159)))
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if c4 != 0 {
		goto br
	}
	c8 = c + 128
	m.StepsLeft = b - 1
	g5 = Fn3359(m, d, c8, 1)
	a = m.M
	b = m.StepsLeft
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if g5 == 0 {
		au = c9
		goto v
	}
	bn = c9
	da = c8
bs:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(da))))
	if g6 == g3 {
		au = bn
		goto v
	}
	db = 1
	dc = bn + db
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dc
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (g7 - db) & 3
	au = dc
v:
	A = l0 + 624
	bo = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dd = A + bo<<5
	if au != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	he = Fn3359(m, d, c+128, 1)
	a = m.M
	b = m.StepsLeft
	if he == 0 {
		goto b
	}
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	hg = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	hh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dh = hf + 1
	br = hh
	v = hg
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dh
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (br - 1) & 3
	h = l0 + 88
	B = *(*int32)(unsafe.Add(a, uint32(h)+532))
	l = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(B) < uint32(l) {
		goto bv
	}
	m.StepsLeft = b - 1
	Fn10874(m, B, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ag:
	if k != 0 {
		goto bw
	}
	cZ = c + 128
	m.StepsLeft = b - 1
	gO = Fn3359(m, d, cZ, 1)
	a = m.M
	b = m.StepsLeft
	if gO == 0 {
		goto c
	}
	c0 = cZ
bx:
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	if gP == 41 {
		goto c
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	c1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gQ + c1
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gR - c1) & 3
	goto c
af:
	if k != 0 {
		goto by
	}
	cU = c + 128
	m.StepsLeft = b - 1
	gJ = Fn3359(m, d, cU, 1)
	a = m.M
	b = m.StepsLeft
	if gJ == 0 {
		goto w
	}
	cV = cU
bz:
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(cV))))
	if gK == 40 {
		goto w
	}
	gL = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gL + cW
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gM - cW) & 3
w:
	m.StepsLeft = b - 1
	gN = Fn2909(m, l0, l1, 1057, c+114, c+72)
	a = m.M
	b = m.StepsLeft
	if gN == 0 {
		goto b
	}
	goto g
by:
	cS = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = k - cS
	cT = (Q + cS) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cT
	cV = l0 + cT<<5 + 624
	goto bz
bw:
	cX = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = k - cX
	cY = (Q + cX) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = cY
	c0 = l0 + cY<<5 + 624
	goto bx
bp:
	gU = *(*int32)(unsafe.Add(a, uint32(l0)))
	gV = *(*int32)(unsafe.Add(a, uint32(gU)+4))
	m.StepsLeft = b - 1
	gW = m.T0[gV].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(gW)+26)))
	if gX != 0 {
		gY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		c3 = *(*int32)(unsafe.Add(a, uint32(gY)+8))
		gZ = *(*int32)(unsafe.Add(a, uint32(c3)+4))
		*(*int32)(unsafe.Add(a, uint32(c3)+4)) = gZ | 16384
		g0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
		g1 = *(*int32)(unsafe.Add(a, uint32(g0)+8))
		g2 = *(*int32)(unsafe.Add(a, uint32(g1)+4))
		bm = g2
		goto bq
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 148, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
br:
	c5 = 1
	c6 = c4 - c5
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c6
	g4 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	c7 = (g4 + c5) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = c7
	bn = c6
	da = l0 + c7<<5 + 624
	goto bs
x:
	if dr&255 != 70 {
		goto p
	}
	ht = m.G0
	bC = ht - 16
	m.G0 = bC
	s = d - 936
	ds = *(*int32)(unsafe.Add(a, uint32(s)+756))
	if ds != 0 {
		goto bA
	}
	dv = bC + 15
	m.StepsLeft = b - 1
	hv = Fn3359(m, d, dv, 1)
	a = m.M
	b = m.StepsLeft
	if hv == 0 {
		goto y
	}
	dw = dv
bB:
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(dw))))
	if hw == 70 {
		goto y
	}
	hx = *(*int32)(unsafe.Add(a, uint32(s)+756))
	dx = 1
	*(*int32)(unsafe.Add(a, uint32(s)+756)) = hx + dx
	hy = *(*int32)(unsafe.Add(a, uint32(s)+752))
	*(*int32)(unsafe.Add(a, uint32(s)+752)) = (hy - dx) & 3
y:
	m.G0 = bC + 16
	hz = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dy = A + hz<<5
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if hA == 0 {
		goto z
	}
	dz = c + 128
	bD = l0 + 88
	dA = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	dB = 0
	hC = *(*int32)(unsafe.Add(a, uint32(bD)+528))
	aG = hB - hC
	dC = aG + 1
	bE = *(*int32)(unsafe.Add(a, uint32(bD)+8))
	if uint32(dC) < uint32(bE) {
		goto bC
	}
	dF = dB
	dG = dB
bD:
	*(*uint8)(unsafe.Add(a, uint32(dz)+1)) = uint8(dG)
	*(*uint8)(unsafe.Add(a, uint32(dz))) = uint8(dF)
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+129)))
	if hF == 0 {
		goto bE
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if hG == 0 {
		goto z
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(A+(hH+1)&3<<5))))
	bQ = hI
bF:
	if uint32((bQ-56)&255) < 16 {
		goto c
	}
	dX = bQ & 255
	if base.B2i32(uint32(dX-73) < 6)|base.B2i32(dX == 17) != 0 {
		goto c
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dY = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hY + dY
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = hZ&3 ^ dY
	an = T
	goto e
bt:
	g8 = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	g9 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	av = g8 - g9
	de = av + 1
	bp = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bp) <= uint32(de) {
		goto aL
	}
	if uint32(bp) <= uint32(av) {
		goto aI
	}
	bq = *(*int32)(unsafe.Add(a, uint32(dd)+8))
	df = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	ha = *(*int32)(unsafe.Add(a, uint32(df+av<<2)))
	if uint32(bq) < uint32(ha) {
		goto bG
	}
	hb = *(*int32)(unsafe.Add(a, uint32(df+de<<2)))
	if !(uint32(hb) <= uint32(bq)) {
		hc = int32(*(*uint8)(unsafe.Add(a, uint32(A+(bo+1)&3<<5))))
		dr = hc
		goto x
	}
bG:
	dg = (bo + 1) & 3
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(A+dg<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(hd)
	dh = au
	br = dg
	v = bq
	goto bu
A:
	dm = A + br<<5
	C = *(*int32)(unsafe.Add(a, uint32(dm)+4))
	D = *(*int32)(unsafe.Add(a, uint32(h)+532))
	n = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if uint32(D) < uint32(n) {
		goto bH
	}
	m.StepsLeft = b - 1
	Fn10874(m, D, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bI:
	m.StepsLeft = b - 1
	Fn10874(m, az, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bJ:
	m.StepsLeft = b - 1
	Fn10874(m, aw, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bK:
	m.StepsLeft = b - 1
	Fn10874(m, W, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bL:
	m.StepsLeft = b - 1
	Fn10874(m, V, l)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	U = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hi = *(*int32)(unsafe.Add(a, uint32(U+B<<2)))
	if uint32(hi) <= uint32(v) {
		goto bM
	}
	ax = 0
bN:
	di = l - 2
	if uint32(di) <= uint32(ax) {
		goto bO
	}
	ay = ax
	bs = di
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dj = 1
	dk = int32(uint32(bs-ay)>>(uint(dj)%32)) + ay
	az = dk + dj
	if uint32(l) <= uint32(az) {
		goto bI
	}
	bt = *(*int32)(unsafe.Add(a, uint32(U+az<<2)))
	hm = base.B2i32(uint32(v) < uint32(bt))
	if uint32(v) < uint32(bt) {
		goto bQ
	}
	bu = bs
bR:
	if uint32(v) < uint32(bt) {
		goto bS
	}
	aA = az
bT:
	if uint32(aA) < uint32(bu) {
		ay = aA
		bs = bu
		goto bP
	}
	bv = aA
bU:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = bv
	bw = bv
B:
	dl = bw
	goto A
bM:
	V = B + 1
	if uint32(l) <= uint32(V) {
		goto bL
	}
	hj = *(*int32)(unsafe.Add(a, uint32(U+V<<2)))
	if uint32(v) < uint32(hj) {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = V
	W = B + 2
	if uint32(l) <= uint32(W) {
		goto bK
	}
	hk = *(*int32)(unsafe.Add(a, uint32(U+W<<2)))
	if uint32(v) < uint32(hk) {
		bw = V
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = W
	aw = B + 3
	if uint32(l) <= uint32(aw) {
		goto bJ
	}
	hl = *(*int32)(unsafe.Add(a, uint32(U+aw<<2)))
	if uint32(v) < uint32(hl) {
		bw = W
		goto B
	}
	ax = aw
	goto bN
bV:
	dl = B
	goto A
bO:
	bv = ax
	goto bU
bQ:
	bu = dk
	goto bR
bS:
	aA = ay
	goto bT
C:
	if dl != dq {
		goto p
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	dr = hs
	goto x
bW:
	m.StepsLeft = b - 1
	Fn10874(m, aE, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bX:
	m.StepsLeft = b - 1
	Fn10874(m, aB, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bY:
	m.StepsLeft = b - 1
	Fn10874(m, Z, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bZ:
	m.StepsLeft = b - 1
	Fn10874(m, Y, n)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bH:
	X = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hn = *(*int32)(unsafe.Add(a, uint32(X+D<<2)))
	if uint32(hn) <= uint32(C) {
		goto b0
	}
	aC = 0
b1:
	dn = n - 2
	if uint32(dn) <= uint32(aC) {
		goto b2
	}
	aD = aC
	bx = dn
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = 1
	dp = int32(uint32(bx-aD)>>(uint(do)%32)) + aD
	aE = dp + do
	if uint32(n) <= uint32(aE) {
		goto bW
	}
	by = *(*int32)(unsafe.Add(a, uint32(X+aE<<2)))
	hr = base.B2i32(uint32(C) < uint32(by))
	if uint32(C) < uint32(by) {
		goto b4
	}
	bz = bx
b5:
	if uint32(C) < uint32(by) {
		goto b6
	}
	aF = aE
b7:
	if uint32(aF) < uint32(bz) {
		aD = aF
		bx = bz
		goto b3
	}
	bA = aF
b8:
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = bA
	bB = bA
D:
	dq = bB
	goto C
b0:
	Y = D + 1
	if uint32(n) <= uint32(Y) {
		goto bZ
	}
	ho = *(*int32)(unsafe.Add(a, uint32(X+Y<<2)))
	if uint32(C) < uint32(ho) {
		goto b9
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = Y
	Z = D + 2
	if uint32(n) <= uint32(Z) {
		goto bY
	}
	hp = *(*int32)(unsafe.Add(a, uint32(X+Z<<2)))
	if uint32(C) < uint32(hp) {
		bB = Y
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(h)+532)) = Z
	aB = D + 3
	if uint32(n) <= uint32(aB) {
		goto bX
	}
	hq = *(*int32)(unsafe.Add(a, uint32(X+aB<<2)))
	if uint32(C) < uint32(hq) {
		bB = Z
		goto D
	}
	aC = aB
	goto b1
b9:
	dq = D
	goto C
b2:
	bA = aC
	goto b8
b4:
	bz = dp
	goto b5
b6:
	aF = aD
	goto b7
bA:
	dt = 1
	*(*int32)(unsafe.Add(a, uint32(s)+756)) = ds - dt
	hu = *(*int32)(unsafe.Add(a, uint32(s)+752))
	du = (hu + dt) & 3
	*(*int32)(unsafe.Add(a, uint32(s)+752)) = du
	dw = s + du<<5 + 624
	goto bB
z:
	dH = c + 128
	aa = d - 936
	dI = *(*int32)(unsafe.Add(a, uint32(aa)+756))
	if dI != 0 {
		goto ca
	}
	m.StepsLeft = b - 1
	hL = Fn3359(m, d, dH, 0)
	a = m.M
	b = m.StepsLeft
	dK = hL
cb:
	if dK == 0 {
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	dL = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = hM + dL
	dM = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (dM - dL) & 3
	i = l0 + 88
	E = *(*int32)(unsafe.Add(a, uint32(dy)+8))
	F = *(*int32)(unsafe.Add(a, uint32(i)+532))
	o = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(F) < uint32(o) {
		goto cc
	}
	m.StepsLeft = b - 1
	Fn10874(m, F, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cd:
	m.StepsLeft = b - 1
	Fn10874(m, aG, bE)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bC:
	if uint32(bE) <= uint32(aG) {
		goto cd
	}
	dD = *(*int32)(unsafe.Add(a, uint32(bD)+4))
	hD = *(*int32)(unsafe.Add(a, uint32(dD+aG<<2)))
	if uint32(hD) <= uint32(dA) {
		goto ce
	}
	dE = 0
cf:
	dF = dE
	dG = 1
	goto bD
ce:
	hE = *(*int32)(unsafe.Add(a, uint32(dD+dC<<2)))
	dE = base.B2i32(uint32(dA) < uint32(hE))
	goto cf
bE:
	m.StepsLeft = b - 1
	Fn11114(m, d, 134, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
ca:
	bF = 1
	*(*int32)(unsafe.Add(a, uint32(aa)+756)) = dI - bF
	hJ = *(*int32)(unsafe.Add(a, uint32(aa)+752))
	dJ = (hJ + bF) & 3
	*(*int32)(unsafe.Add(a, uint32(aa)+752)) = dJ
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(aa+dJ<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(hK)
	dK = bF
	goto cb
E:
	dR = A + dM<<5
	G = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	H = *(*int32)(unsafe.Add(a, uint32(i)+532))
	p = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if uint32(H) < uint32(p) {
		goto cg
	}
	m.StepsLeft = b - 1
	Fn10874(m, H, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ch:
	m.StepsLeft = b - 1
	Fn10874(m, aK, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	m.StepsLeft = b - 1
	Fn10874(m, aH, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cj:
	m.StepsLeft = b - 1
	Fn10874(m, ad, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ck:
	m.StepsLeft = b - 1
	Fn10874(m, ac, o)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	ab = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hN = *(*int32)(unsafe.Add(a, uint32(ab+F<<2)))
	if uint32(hN) <= uint32(E) {
		goto cl
	}
	aI = 0
cm:
	dN = o - 2
	if uint32(dN) <= uint32(aI) {
		goto cn
	}
	aJ = aI
	bG = dN
co:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dO = 1
	dP = int32(uint32(bG-aJ)>>(uint(dO)%32)) + aJ
	aK = dP + dO
	if uint32(o) <= uint32(aK) {
		goto ch
	}
	bH = *(*int32)(unsafe.Add(a, uint32(ab+aK<<2)))
	hR = base.B2i32(uint32(E) < uint32(bH))
	if uint32(E) < uint32(bH) {
		goto cp
	}
	bI = bG
cq:
	if uint32(E) < uint32(bH) {
		goto cr
	}
	aL = aK
cs:
	if uint32(aL) < uint32(bI) {
		aJ = aL
		bG = bI
		goto co
	}
	bJ = aL
ct:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = bJ
	bK = bJ
F:
	dQ = bK
	goto E
cl:
	ac = F + 1
	if uint32(o) <= uint32(ac) {
		goto ck
	}
	hO = *(*int32)(unsafe.Add(a, uint32(ab+ac<<2)))
	if uint32(E) < uint32(hO) {
		goto cu
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = ac
	ad = F + 2
	if uint32(o) <= uint32(ad) {
		goto cj
	}
	hP = *(*int32)(unsafe.Add(a, uint32(ab+ad<<2)))
	if uint32(E) < uint32(hP) {
		bK = ac
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = ad
	aH = F + 3
	if uint32(o) <= uint32(aH) {
		goto ci
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(ab+aH<<2)))
	if uint32(E) < uint32(hQ) {
		bK = ad
		goto F
	}
	aI = aH
	goto cm
cu:
	dQ = F
	goto E
cn:
	bJ = aI
	goto ct
cp:
	bI = dP
	goto cq
cr:
	aL = aJ
	goto cs
G:
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if dQ != dV {
		goto cv
	}
	dW = hX
cw:
	bQ = dW
	goto bF
cx:
	m.StepsLeft = b - 1
	Fn10874(m, aP, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	m.StepsLeft = b - 1
	Fn10874(m, aM, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cz:
	m.StepsLeft = b - 1
	Fn10874(m, ag, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	m.StepsLeft = b - 1
	Fn10874(m, af, p)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cg:
	ae = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hS = *(*int32)(unsafe.Add(a, uint32(ae+H<<2)))
	if uint32(hS) <= uint32(G) {
		goto cB
	}
	aN = 0
cC:
	dS = p - 2
	if uint32(dS) <= uint32(aN) {
		goto cD
	}
	aO = aN
	bL = dS
cE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dT = 1
	dU = int32(uint32(bL-aO)>>(uint(dT)%32)) + aO
	aP = dU + dT
	if uint32(p) <= uint32(aP) {
		goto cx
	}
	bM = *(*int32)(unsafe.Add(a, uint32(ae+aP<<2)))
	hW = base.B2i32(uint32(G) < uint32(bM))
	if uint32(G) < uint32(bM) {
		goto cF
	}
	bN = bL
cG:
	if uint32(G) < uint32(bM) {
		goto cH
	}
	aQ = aP
cI:
	if uint32(aQ) < uint32(bN) {
		aO = aQ
		bL = bN
		goto cE
	}
	bO = aQ
cJ:
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = bO
	bP = bO
H:
	dV = bP
	goto G
cB:
	af = H + 1
	if uint32(p) <= uint32(af) {
		goto cA
	}
	hT = *(*int32)(unsafe.Add(a, uint32(ae+af<<2)))
	if uint32(G) < uint32(hT) {
		goto cK
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = af
	ag = H + 2
	if uint32(p) <= uint32(ag) {
		goto cz
	}
	hU = *(*int32)(unsafe.Add(a, uint32(ae+ag<<2)))
	if uint32(G) < uint32(hU) {
		bP = af
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(i)+532)) = ag
	aM = H + 3
	if uint32(p) <= uint32(aM) {
		goto cy
	}
	hV = *(*int32)(unsafe.Add(a, uint32(ae+aM<<2)))
	if uint32(G) < uint32(hV) {
		bP = ag
		goto H
	}
	aN = aM
	goto cC
cK:
	dV = H
	goto G
cD:
	bO = aN
	goto cJ
cF:
	bN = dU
	goto cG
cH:
	aQ = aO
	goto cI
cv:
	dW = 1
	goto cw
bk:
	dZ = 1
	d0 = k - dZ
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = d0
	d1 = (Q + dZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = d1
	bR = d0
	d4 = l0 + d1<<5 + 624
	goto bl
I:
	en = 255
	eo = a4 & en
	if base.B2i32(eo == 17)|base.B2i32(uint32((a4-56)&en) < 16) == 0 {
		goto cL
	}
	if eo != 65 {
		goto c
	}
	ir = m.G0
	b6 = ir - 16
	m.G0 = b6
	t = d - 936
	eq = *(*int32)(unsafe.Add(a, uint32(t)+756))
	if eq != 0 {
		goto cM
	}
	et = b6 + 15
	m.StepsLeft = b - 1
	it = Fn3359(m, d, et, 0)
	a = m.M
	b = m.StepsLeft
	if it == 0 {
		goto J
	}
	eu = et
cN:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(eu))))
	if iu == 65 {
		goto J
	}
	iv = *(*int32)(unsafe.Add(a, uint32(t)+756))
	ev = 1
	*(*int32)(unsafe.Add(a, uint32(t)+756)) = iv + ev
	iw = *(*int32)(unsafe.Add(a, uint32(t)+752))
	*(*int32)(unsafe.Add(a, uint32(t)+752)) = (iw - ev) & 3
J:
	m.G0 = b6 + 16
	ew = c + 128
	L = d - 936
	ix = *(*int32)(unsafe.Add(a, uint32(L)+756))
	if ix != 0 {
		goto cO
	}
	m.StepsLeft = b - 1
	iA = Fn3359(m, d, ew, 1)
	a = m.M
	b = m.StepsLeft
	if iA != 0 {
		goto cP
	}
	ey = 0
cQ:
	ez = ey
cR:
	if ez == 0 {
		goto b
	}
	eA = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if iD == 110 {
		goto cS
	}
	eC = 2
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eA + eC
	iF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = iF&3 ^ eC
	an = 0
	goto e
bm:
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+760))
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+616))
	aT = h3 - h4
	d8 = aT + 1
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+96))
	if uint32(bT) <= uint32(d8) {
		goto aG
	}
	if uint32(bT) <= uint32(aT) {
		goto aH
	}
	bU = *(*int32)(unsafe.Add(a, uint32(d7)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(l0)+92))
	h5 = *(*int32)(unsafe.Add(a, uint32(d9+aT<<2)))
	if uint32(bU) < uint32(h5) {
		goto cT
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(d9+d8<<2)))
	if !(uint32(h6) <= uint32(bU)) {
		h7 = int32(*(*uint8)(unsafe.Add(a, uint32(aS+(bS+1)&3<<5))))
		a4 = h7
		goto I
	}
cT:
	ea = (bS + 1) & 3
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(aS+ea<<5))))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(h8)
	ec = aR
	bV = ea
	w = bU
	goto bn
K:
	eh = aS + bV<<5
	J = *(*int32)(unsafe.Add(a, uint32(eh)+4))
	K = *(*int32)(unsafe.Add(a, uint32(j)+532))
	r = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if uint32(K) < uint32(r) {
		goto cU
	}
	m.StepsLeft = b - 1
	Fn10874(m, K, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	m.StepsLeft = b - 1
	Fn10874(m, aX, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cW:
	m.StepsLeft = b - 1
	Fn10874(m, aU, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	m.StepsLeft = b - 1
	Fn10874(m, aj, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	m.StepsLeft = b - 1
	Fn10874(m, ai, q)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	ah = *(*int32)(unsafe.Add(a, uint32(j)+4))
	id = *(*int32)(unsafe.Add(a, uint32(ah+I<<2)))
	if uint32(id) <= uint32(w) {
		goto cZ
	}
	aV = 0
c0:
	ed = q - 2
	if uint32(ed) <= uint32(aV) {
		goto c1
	}
	aW = aV
	bW = ed
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ee = 1
	ef = int32(uint32(bW-aW)>>(uint(ee)%32)) + aW
	aX = ef + ee
	if uint32(q) <= uint32(aX) {
		goto cV
	}
	bX = *(*int32)(unsafe.Add(a, uint32(ah+aX<<2)))
	ii = base.B2i32(uint32(w) < uint32(bX))
	if uint32(w) < uint32(bX) {
		goto c3
	}
	bY = bW
c4:
	if uint32(w) < uint32(bX) {
		goto c5
	}
	aY = aX
c6:
	if uint32(aY) < uint32(bY) {
		aW = aY
		bW = bY
		goto c2
	}
	bZ = aY
c7:
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = bZ
	b0 = bZ
L:
	eg = b0
	goto K
cZ:
	ai = I + 1
	if uint32(q) <= uint32(ai) {
		goto cY
	}
	ie = *(*int32)(unsafe.Add(a, uint32(ah+ai<<2)))
	if uint32(w) < uint32(ie) {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = ai
	aj = I + 2
	if uint32(q) <= uint32(aj) {
		goto cX
	}
	ig = *(*int32)(unsafe.Add(a, uint32(ah+aj<<2)))
	if uint32(w) < uint32(ig) {
		b0 = ai
		goto L
	}
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = aj
	aU = I + 3
	if uint32(q) <= uint32(aU) {
		goto cW
	}
	ih = *(*int32)(unsafe.Add(a, uint32(ah+aU<<2)))
	if uint32(w) < uint32(ih) {
		b0 = aj
		goto L
	}
	aV = aU
	goto c0
c8:
	eg = I
	goto K
c1:
	bZ = aV
	goto c7
c3:
	bY = ef
	goto c4
c5:
	aY = aW
	goto c6
M:
	io = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if el != eg {
		goto c9
	}
	em = io
da:
	a4 = em
	goto I
db:
	m.StepsLeft = b - 1
	Fn10874(m, a2, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dc:
	m.StepsLeft = b - 1
	Fn10874(m, aZ, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dd:
	m.StepsLeft = b - 1
	Fn10874(m, am, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
de:
	m.StepsLeft = b - 1
	Fn10874(m, al, r)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cU:
	ak = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ij = *(*int32)(unsafe.Add(a, uint32(ak+K<<2)))
	if uint32(ij) <= uint32(J) {
		goto df
	}
	a0 = 0
dg:
	ei = r - 2
	if uint32(ei) <= uint32(a0) {
		goto dh
	}
	a1 = a0
	b1 = ei
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ej = 1
	ek = int32(uint32(b1-a1)>>(uint(ej)%32)) + a1
	a2 = ek + ej
	if uint32(r) <= uint32(a2) {
		goto db
	}
	b2 = *(*int32)(unsafe.Add(a, uint32(ak+a2<<2)))
	in = base.B2i32(uint32(J) < uint32(b2))
	if uint32(J) < uint32(b2) {
		goto dj
	}
	b3 = b1
dk:
	if uint32(J) < uint32(b2) {
		goto dl
	}
	a3 = a2
dm:
	if uint32(a3) < uint32(b3) {
		a1 = a3
		b1 = b3
		goto di
	}
	b4 = a3
dn:
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = b4
	b5 = b4
N:
	el = b5
	goto M
df:
	al = K + 1
	if uint32(r) <= uint32(al) {
		goto de
	}
	ik = *(*int32)(unsafe.Add(a, uint32(ak+al<<2)))
	if uint32(J) < uint32(ik) {
		goto do
	}
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = al
	am = K + 2
	if uint32(r) <= uint32(am) {
		goto dd
	}
	il = *(*int32)(unsafe.Add(a, uint32(ak+am<<2)))
	if uint32(J) < uint32(il) {
		b5 = al
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(j)+532)) = am
	aZ = K + 3
	if uint32(r) <= uint32(aZ) {
		goto dc
	}
	im = *(*int32)(unsafe.Add(a, uint32(ak+aZ<<2)))
	if uint32(J) < uint32(im) {
		b5 = am
		goto N
	}
	a0 = aZ
	goto dg
do:
	el = K
	goto M
dh:
	b4 = a0
	goto dn
dj:
	b3 = ek
	goto dk
dl:
	a3 = a1
	goto dm
c9:
	em = 1
	goto da
cL:
	if uint32((a4-73)&255) < 6 {
		goto c
	}
	ip = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	ep = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ip + ep
	iq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iq - ep) & 3
	an = 0
	goto e
cM:
	er = 1
	*(*int32)(unsafe.Add(a, uint32(t)+756)) = eq - er
	is = *(*int32)(unsafe.Add(a, uint32(t)+752))
	es = (is + er) & 3
	*(*int32)(unsafe.Add(a, uint32(t)+752)) = es
	eu = t + es<<5 + 624
	goto cN
cO:
	iy = *(*int32)(unsafe.Add(a, uint32(L)+752))
	ex = 1
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(L+(iy+ex)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ew))) = uint8(iz)
	ez = ex
	goto cR
cP:
	iB = *(*int32)(unsafe.Add(a, uint32(L)+756))
	b7 = 1
	*(*int32)(unsafe.Add(a, uint32(L)+756)) = iB + b7
	iC = *(*int32)(unsafe.Add(a, uint32(L)+752))
	*(*int32)(unsafe.Add(a, uint32(L)+752)) = (iC - b7) & 3
	ey = b7
	goto cQ
cS:
	eB = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eA + eB
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iE - eB) & 3
	goto c
a9:
	eD = 1
	eE = k - eD
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = eE
	eF = (Q + eD) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = eF
	b8 = eE
	eI = l0 + eF<<5 + 624
	goto ba
bb:
	iJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(iJ+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(eL)
	a5 = eL
	goto bc
dp:
	eQ = base.B2i32(uint32((N-25)&255) < 3)
	goto bf
bd:
	eP = N - 72
	if base.B2i32(35 <= uint32(eP&255))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(eP))%64)))&1 == 0) != 0 {
		goto dp
	}
	goto be
bg:
	eS = 1
	*(*int32)(unsafe.Add(a, uint32(u)+756)) = eR - eS
	iP = *(*int32)(unsafe.Add(a, uint32(u)+752))
	eT = (iP + eS) & 3
	*(*int32)(unsafe.Add(a, uint32(u)+752)) = eT
	eV = u + eT<<5 + 624
	goto bh
bi:
	iU = *(*int32)(unsafe.Add(a, uint32(eX<<2)+uint32(_consts[4])))
	eY = iU
	goto bj
a4:
	a6 = 0
	a7 = S
	goto i
a5:
	eZ = 1
	e0 = k - eZ
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = e0
	e1 = (Q + eZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = e1
	cb = e0
	e4 = l0 + e1<<5 + 624
	goto a6
a7:
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fa = l0 + (iY+1)&3<<5 + 624
	goto a8
aM:
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ff = ja
	goto aN
aO:
	fi = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fh - fi
	je = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fj = (je + fi) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fj
	fl = l0 + fj<<5 + 624
	goto aP
aQ:
	jg = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	fn = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = jg + fn
	jh = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (jh - fn) & 3
	goto aR
aS:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
	ji = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if ji != 1 {
		goto aJ
	}
	jj = *(*int32)(unsafe.Add(a, uint32(c)+128))
	jk = *(*int32)(unsafe.Add(a, uint32(c)+136))
	jl = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn2623(m, jj, jk, jl, 0)
	a = m.M
	b = m.StepsLeft
	e = g
	goto a
aT:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8424367
	m.StepsLeft = b - 1
	Fn2623(m, l0, ao, 164, c)
	a = m.M
	b = m.StepsLeft
	e = g
	goto a
aU:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 8497331
	m.StepsLeft = b - 1
	Fn2623(m, l0, ao, 164, c+16)
	a = m.M
	b = m.StepsLeft
	e = g
	goto a
aV:
	ce = 1093
	goto aW
aX:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 0
	jm = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if jm == 1 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 0
	fs = ce
	goto a1
aY:
	if x == 16 {
		goto dq
	}
	fp = 0
dr:
	if x == 18 {
		goto ds
	}
	cf = fp
dt:
	if cf == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cf
	jn = 0
	jo = m.G0
	y = jo - 16
	m.G0 = y
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = c + 32
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ao
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(jn)
	m.StepsLeft = b - 1
	jp = Fn2739(m, l0, y+4, 171, y+12)
	a = m.M
	b = m.StepsLeft
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if 3 <= uint32(jq) {
		goto du
	}
	m.G0 = y + 16
	if jp != 0 {
		goto j
	}
	e = g
	goto a
dq:
	fp = 8432773
	goto dr
ds:
	cf = 8482065
	goto dt
du:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
aZ:
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fq = *(*int32)(unsafe.Add(a, uint32(jr)+8))
	js = int32(*(*uint16)(unsafe.Add(a, uint32(fq)+33)))
	jt = js & 65023
	*(*uint16)(unsafe.Add(a, uint32(fq)+33)) = uint16(jt)
	goto j
a0:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	ft = 0
	m.StepsLeft = b - 1
	jz = Fn2907(m, l0, ft, l1, 1, ft)
	a = m.M
	b = m.StepsLeft
	fv = jz
	goto a3
ay:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 280, 0, 1)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
az:
	jT = *(*int32)(unsafe.Add(a, uint32(fA)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = 8409645
	m.StepsLeft = b - 1
	Fn11114(m, jT, 133, c+48, 2)
	a = m.M
	b = m.StepsLeft
	e = 0
	goto a
aA:
	jW = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ci = jW + 1
	jX = *(*int32)(unsafe.Add(a, uint32(f)+8))
	if uint32(jX) < uint32(ci) {
		goto dv
	}
dw:
	jZ = *(*int32)(unsafe.Add(a, uint32(f)+148))
	if uint32(jZ) < uint32(ci) {
		goto dx
	}
dy:
	m.StepsLeft = b - 1
	bb = Fn1061(m, 400)
	a = m.M
	b = m.StepsLeft
	if bb != 0 {
		base.MemoryFill(m, bb, int32(0), int32(400))
		j2 = *(*int32)(unsafe.Add(a, uint32(f)))
		j3 = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(j2+j3<<2))) = bb
		j4 = *(*int32)(unsafe.Add(a, uint32(f)+4))
		*(*int32)(unsafe.Add(a, uint32(f)+4)) = j4 + 1
		bd = bb
		goto o
	}
O:
	j5 = 1
	*(*uint8)(unsafe.Add(a, uint32(jV)+73)) = uint8(j5)
	bd = 0
	goto o
dv:
	m.StepsLeft = b - 1
	jY = Fn2953(m, f, 1)
	a = m.M
	b = m.StepsLeft
	if jY == 0 {
		goto O
	}
	goto dw
dx:
	j0 = *(*int32)(unsafe.Add(a, uint32(f)+144))
	m.StepsLeft = b - 1
	j1 = Fn2953(m, f+140, ci-j0)
	a = m.M
	b = m.StepsLeft
	if j1 == 0 {
		goto O
	}
	goto dy
h:
	m.StepsLeft = b - 1
	kb = Fn2909(m, l0, l1, be, c+114, c+72)
	a = m.M
	b = m.StepsLeft
	kc = *(*int32)(unsafe.Add(a, uint32(c)+128))
	kd = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(kc))) = kd
	if kb != 0 {
		goto g
	}
	e = 0
	goto a
aD:
	be = 1059
	goto h
aC:
	be = 1078
	goto h
aB:
	be = 1060
	goto h
ak:
	fD = 0
	m.StepsLeft = b - 1
	Fn2623(m, l0, gf, 683, fD)
	a = m.M
	b = m.StepsLeft
	e = fD
	goto a
m:
	m.StepsLeft = b - 1
	kI = Fn2919(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if kI == 0 {
		goto dz
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+108)))
	if kJ == 0 {
		goto dA
	}
	m.StepsLeft = b - 1
	kK = Fn2633(m, l0, c+76)
	a = m.M
	b = m.StepsLeft
	if kK != 0 {
		goto dB
	}
	ga = 0
dC:
	e = ga
	goto a
am:
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fE != 0 {
		goto dD
	}
	m.StepsLeft = b - 1
	kf = Fn3359(m, d, c+128, 2)
	a = m.M
	b = m.StepsLeft
	if kf == 0 {
		goto dE
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	fI = kg
dF:
	if fI&255 == 2 {
		goto dG
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 283, 0, 1)
	a = m.M
	b = m.StepsLeft
dE:
	e = 0
	goto a
dG:
	fJ = c + 128
	O = d - 936
	kh = *(*int32)(unsafe.Add(a, uint32(O)+756))
	if kh != 0 {
		goto dH
	}
	m.StepsLeft = b - 1
	kk = Fn3359(m, d, fJ, 1)
	a = m.M
	b = m.StepsLeft
	if kk != 0 {
		goto dI
	}
	fL = 0
dJ:
	fM = fL
dK:
	if fM == 0 {
		goto f
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if kn != 2 {
		goto dL
	}
dM:
	kp = m.G0
	aq = kp - 16
	m.G0 = aq
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fN != 0 {
		goto dN
	}
	m.StepsLeft = b - 1
	kr = Fn3359(m, l0+936, aq+15, 2)
	a = m.M
	b = m.StepsLeft
	if kr == 0 {
		goto dO
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+15)))
	fR = ks
dP:
	if 2 == fR {
		goto dQ
	}
	fS = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 282, fS)
	a = m.M
	b = m.StepsLeft
	cm = fS
P:
	m.G0 = aq + 16
	if cm == 0 {
		goto f
	}
	fT = c + 128
	P = d - 936
	kt = *(*int32)(unsafe.Add(a, uint32(P)+756))
	if kt != 0 {
		goto dR
	}
	m.StepsLeft = b - 1
	kw = Fn3359(m, d, fT, 1)
	a = m.M
	b = m.StepsLeft
	if kw != 0 {
		goto dS
	}
	fV = 0
dT:
	fW = fV
dU:
	if fW == 0 {
		goto f
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+128)))
	if kz != 16 {
		goto dV
	}
dW:
	fX = 16
	kB = m.G0
	ar = kB - fX
	m.G0 = ar
	fY = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fY != 0 {
		goto dX
	}
	m.StepsLeft = b - 1
	kD = Fn3359(m, l0+936, ar+15, 2)
	a = m.M
	b = m.StepsLeft
	if kD == 0 {
		goto dY
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+15)))
	f2 = kE
dZ:
	if fX == f2 {
		goto d0
	}
	f3 = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 264, f3)
	a = m.M
	b = m.StepsLeft
	cp = f3
Q:
	m.G0 = ar + 16
	if cp != 0 {
		goto m
	}
f:
	e = 0
	goto a
dD:
	fF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fE - fF
	ke = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fG = (ke + fF) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fG
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fG<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(fH)
	fI = fH
	goto dF
dH:
	ki = *(*int32)(unsafe.Add(a, uint32(O)+752))
	fK = 1
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(O+(ki+fK)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(fJ))) = uint8(kj)
	fM = fK
	goto dK
dI:
	kl = *(*int32)(unsafe.Add(a, uint32(O)+756))
	ck = 1
	*(*int32)(unsafe.Add(a, uint32(O)+756)) = kl + ck
	km = *(*int32)(unsafe.Add(a, uint32(O)+752))
	*(*int32)(unsafe.Add(a, uint32(O)+752)) = (km - ck) & 3
	fL = ck
	goto dJ
dL:
	cl = 0
	m.StepsLeft = b - 1
	ko = Fn2906(m, l0, cl, l1, 1, cl)
	a = m.M
	b = m.StepsLeft
	if ko == cl {
		goto f
	}
	goto dM
dN:
	fO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fN - fO
	kq = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fP = (kq + fO) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fP
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fP<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(aq)+15)) = uint8(fQ)
	fR = fQ
	goto dP
dO:
	cm = 0
	goto P
dQ:
	cm = 1
	goto P
dR:
	ku = *(*int32)(unsafe.Add(a, uint32(P)+752))
	fU = 1
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(P+(ku+fU)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(fT))) = uint8(kv)
	fW = fU
	goto dU
dS:
	kx = *(*int32)(unsafe.Add(a, uint32(P)+756))
	cn = 1
	*(*int32)(unsafe.Add(a, uint32(P)+756)) = kx + cn
	ky = *(*int32)(unsafe.Add(a, uint32(P)+752))
	*(*int32)(unsafe.Add(a, uint32(P)+752)) = (ky - cn) & 3
	fV = cn
	goto dT
dV:
	co = 0
	m.StepsLeft = b - 1
	kA = Fn2906(m, l0, co, l1, 1, co)
	a = m.M
	b = m.StepsLeft
	if kA == co {
		goto f
	}
	goto dW
dX:
	fZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fY - fZ
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f0 = (kC + fZ) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = f0
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f0<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ar)+15)) = uint8(f1)
	f2 = f1
	goto dZ
dY:
	cp = 0
	goto Q
d0:
	cp = 1
	goto Q
an:
	f6 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = f5 - f6
	kF = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f7 = (kF + f6) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = f7
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+f7<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(c)+128)) = uint8(f8)
	f9 = f8
	goto ap
dz:
	e = 0
	goto a
dA:
	R = 1
	goto d
dB:
	ga = 9
	goto dC
aq:
	bf = *(*int32)(unsafe.Add(a, uint32(c)+92))
	kM = *(*int32)(unsafe.Add(a, uint32(bf)+700))
	kN = *(*int32)(unsafe.Add(a, uint32(bf)+704))
	*(*int32)(unsafe.Add(a, uint32(kM+kN<<2))) = gb
	kO = *(*int32)(unsafe.Add(a, uint32(bf)+704))
	*(*int32)(unsafe.Add(a, uint32(bf)+704)) = kO + 1
	goto ar
as:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+84))
	kP = *(*int32)(unsafe.Add(a, uint32(bg)+140))
	kQ = *(*int32)(unsafe.Add(a, uint32(bg)+144))
	*(*int32)(unsafe.Add(a, uint32(kP+kQ<<2))) = gc
	kR = *(*int32)(unsafe.Add(a, uint32(bg)+144))
	*(*int32)(unsafe.Add(a, uint32(bg)+144)) = kR + 1
	goto at
}
func Fn3153(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var cQ, c, bq, g, br, bs, bt, q, bu, r, Z, k, b, L, N, aa int32
	var O, cR, cS, cT, ab, cU, cV, bv, s, o, bw, bx, au, cW, by, cX int32
	var cY, cZ, c0, c1, c2, c3, c4, c5, c6, c7, c8, c9, da, bz, db, n int32
	var l, bA, av, dc, dd, de, df, dg, dh, di, dj, dk, dl, dm, dn, do int32
	var dp, dq, dr, ds, dt, du, bB, dv, bC, ac, dw, dx, bD, dy, dz, dA int32
	var dB, dC, dD, dE, dF, aw, bE, ad, ax, ae, ay, az, aA, aB, dG, dH int32
	var dI, af, P, dJ, bF, dK, ag, bG, bH, ah, aC, aD, aE, ai, aF, aG int32
	var dL, dM, dN, x, dO, dP, aj, bI, bJ, aH, D, bK, bL, aI, ak, bM int32
	var aJ, aK, dQ, bN, bO, aL, bP, al, bQ, aM, dR, dS, dT, y, aN, aO int32
	var aP, aQ, aR, dU, bR, bS, aS, am, bT, aT, aU, dV, bU, bV, aV, bW int32
	var dW, dX, Q, bX, dY, an, aW, bY, bZ, b0, b1, ao, b2, b3, aX, aY int32
	var dZ, b4, b5, p, aZ, d0, E, d1, d2, d3, b6, b7, a0, b8, d4, b9 int32
	var ca, d5, d6, d7, a1, a2, z, a3, a4, a5, d8, cb, cc, cd, d9, e int32
	var ap, ce, F, a6, cf, ea, eb, ec, ed, ee, ef, eg, eh, ei, ej, ek int32
	var el, em, en, eo, ep, eq, er, es, et, cg, h, t, ch, R, a7, ci int32
	var eu, ev, ew, ex, ey, ez, cj, eA, ck, eB, cl, eC, eD, eE, eF, eG int32
	var eH, i, u, cm, S, a8, cn, eI, eJ, eK, eL, eM, eN, co, eO, cp int32
	var eP, cq, eQ, eR, eS, eT, eU, eV, cr, a9, eW, eX, eY, eZ, e0, e1 int32
	var e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh int32
	var fi, cs, ba, bb, ct, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft int32
	var fu, fv, fw, fx, fy, fz, fA, fB, fC, cu, T, cv, fD, w, fE, fF int32
	var aq, bc, fG, bd, cw, fH, G, be, cx, fI, bf, fJ, fK, H, I, fL int32
	var fM, fN, bg, ar, fO, bh, bi, fP, U, as, fQ, cy, f, j, v, V int32
	var fR, cz, cA, bj, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1, f2, f3 int32
	var f4, f5, f6, cB, f7, cC, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, gj, gk, gl, gm, gn, cD, gp, gq, gr, gs, gt, gu, gv, gw, gx int32
	var gy, gz, A, gA, gB, bk, bl, gC, W, X, cE, gD, bm, cF, gE, Y int32
	var J, K, gF, gG, gH, bn, at, gI, bo, bp, gJ, B, C, gK, cG, gL int32
	var gM, gN, gO, cH, gP, gQ, gR, gS, gT, gU, gV, gW, gX, gY, cI, gZ int64
	var g0, g1, g2, g3, g4, g5, g6, g7, g8, g9, ha, hb, hc, cJ, hd, he int64
	var hf, hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu int64
	var hv, hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, cK int64
	var hK, cL, hL, cM, hM, hN, hO, hP, hQ, hR, hS, cN, hT, cO, hU, cP int64
	var hV, hW, hX, hY, hZ, h0, h1, h2, h3, h4, h5, h6, h7, h8, h9, ia int64
	var ib, ic, id, ie, ig, ih, ii, ij, ik, il, im, in, io, ip, iq, ir int64
	var is, it, iu, iv, iw, ix, iy, iz, iA, iB, iC, iD, iE, iF, iG, iH int64
	var iI, iJ, iK, iL, iM, iN, iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX int64
	var iY, iZ, i0, i1, i2 int64
	_, _, _ = dQ, dV, dZ
	cQ = m.G0
	c = cQ + -64
	m.G0 = c
	bq = l0
	g = l1
	br = l2
	bs = l3
q:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bt = g - 32
	q = g - 36
	bu = g - 20
	r = g - 24
	Z = g - 8
	k = g - 12
	b = bq
	L = br
	N = bs
j:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aa = g - b
	O = base.I32_div_s(aa, int32(12))
	switch O {
	case 0, 1:
		goto a
	case 2:
		goto r
	case 3:
		goto s
	case 4:
		goto t
	case 5:
		goto u
	default:
	}
	if aa <= 287 {
		goto v
	}
	if L == 0 {
		goto w
	}
	e = b + int32(uint32(O)>>1)*12
	ap = *(*int32)(unsafe.Add(a, uint32(Z)))
	if 1537 <= uint32(aa) {
		goto x
	}
	cs = 4
	ba = b + cs
	bb = *(*int32)(unsafe.Add(a, uint32(ba)))
	ct = e + cs
	fj = *(*int32)(unsafe.Add(a, uint32(ct)))
	if uint32(fj) <= uint32(bb) {
		goto y
	}
	if uint32(ap) < uint32(bb) {
		goto z
	}
	fv = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fv
	ir = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ir
	fw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fw
	is = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = is
	fx = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fx
	it = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = it
	fy = *(*int32)(unsafe.Add(a, uint32(Z)))
	fz = *(*int32)(unsafe.Add(a, uint32(ba)))
	if uint32(fz) <= uint32(fy) {
		goto b
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fA
	iu = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = iu
	fB = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fB
	iv = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iv
	fC = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = fC
	iw = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(k))) = iw
b:
	cu = 1
	T = L - cu
	cv = N & cu
	if cv != 0 {
		goto A
	}
	w = *(*int32)(unsafe.Add(a, uint32(b+4)))
	fE = *(*int32)(unsafe.Add(a, uint32(b-8)))
	if uint32(fE) < uint32(w) {
		A = w
		goto m
	}
	fF = *(*int32)(unsafe.Add(a, uint32(Z)))
	if uint32(fF) <= uint32(w) {
		goto B
	}
	bd = b
C:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cw = bd + 12
	fH = *(*int32)(unsafe.Add(a, uint32(bd+16)))
	if uint32(fH) <= uint32(w) {
		bd = cw
		goto C
	}
	G = cw
n:
	if uint32(G) < uint32(g) {
		goto D
	}
	bf = g
E:
	fJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fK = *(*int32)(unsafe.Add(a, uint32(b)))
	if uint32(G) < uint32(bf) {
		goto F
	}
	U = G
G:
	as = U - 12
	if as != b {
		goto H
	}
I:
	*(*int32)(unsafe.Add(a, uint32(as))) = fK
	*(*int32)(unsafe.Add(a, uint32(U-4))) = fJ
	*(*int32)(unsafe.Add(a, uint32(U-8))) = w
	b = U
	L = T
	N = 0
	goto j
J:
	m.G0 = c - -64
	m.StepsLeft = d
	return
a:
	goto J
m:
	gA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gB = *(*int32)(unsafe.Add(a, uint32(b)))
	bk = 0
K:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bl = bk + 12
	gC = *(*int32)(unsafe.Add(a, uint32(bk+b+16)))
	if uint32(gC) < uint32(A) {
		bk = bl
		goto K
	}
	W = bl + b
	if bl == 12 {
		goto L
	}
	bm = g
M:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cF = bm - 12
	gE = *(*int32)(unsafe.Add(a, uint32(bm-8)))
	if uint32(A) <= uint32(gE) {
		bm = cF
		goto M
	}
	Y = cF
o:
	if uint32(W) < uint32(Y) {
		goto N
	}
	B = W
O:
	C = B - 12
	if C != b {
		goto P
	}
Q:
	*(*int32)(unsafe.Add(a, uint32(C))) = gB
	*(*int32)(unsafe.Add(a, uint32(B-4))) = gA
	*(*int32)(unsafe.Add(a, uint32(B-8))) = A
	if uint32(Y) <= uint32(W) {
		goto R
	}
S:
	m.StepsLeft = d - 1
	Fn3153(m, b, C, T, cv)
	a = m.M
	d = m.StepsLeft
	b = B
	L = T
	N = 0
	goto j
u:
	cy = 12
	f = b + cy
	j = b + 24
	v = b + 36
	V = g - cy
	fR = m.G0
	cz = fR - 192
	m.G0 = cz
	cA = *(*int32)(unsafe.Add(a, uint32(b+28)))
	bj = *(*int32)(unsafe.Add(a, uint32(b+16)))
	fS = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(fS) <= uint32(bj) {
		goto T
	}
	if uint32(cA) < uint32(bj) {
		goto U
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f2
	iH = *(*int64)(unsafe.Add(a, uint32(b)))
	iI = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iI
	*(*int64)(unsafe.Add(a, uint32(f))) = iH
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f1
	f3 = *(*int32)(unsafe.Add(a, uint32(b+28)))
	f4 = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(f4) <= uint32(f3) {
		goto c
	}
	f5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	f6 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = f6
	iJ = *(*int64)(unsafe.Add(a, uint32(f)))
	iK = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(f))) = iK
	*(*int64)(unsafe.Add(a, uint32(j))) = iJ
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = f5
c:
	cB = b + 40
	f7 = *(*int32)(unsafe.Add(a, uint32(cB)))
	cC = b + 28
	f8 = *(*int32)(unsafe.Add(a, uint32(cC)))
	if uint32(f8) <= uint32(f7) {
		goto k
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = ga
	iL = *(*int64)(unsafe.Add(a, uint32(j)))
	iM = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(j))) = iM
	*(*int64)(unsafe.Add(a, uint32(v))) = iL
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = f9
	gb = *(*int32)(unsafe.Add(a, uint32(cC)))
	gc = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(gc) <= uint32(gb) {
		goto k
	}
	gd = *(*int32)(unsafe.Add(a, uint32(f)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = ge
	iN = *(*int64)(unsafe.Add(a, uint32(f)))
	iO = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(f))) = iO
	*(*int64)(unsafe.Add(a, uint32(j))) = iN
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = gd
	gf = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gg = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(gg) <= uint32(gf) {
		goto k
	}
	gh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gi = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gi
	iP = *(*int64)(unsafe.Add(a, uint32(b)))
	iQ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iQ
	*(*int64)(unsafe.Add(a, uint32(f))) = iP
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gh
k:
	gj = *(*int32)(unsafe.Add(a, uint32(V+4)))
	gk = *(*int32)(unsafe.Add(a, uint32(cB)))
	if uint32(gk) <= uint32(gj) {
		goto i
	}
	gl = *(*int32)(unsafe.Add(a, uint32(v)+8))
	gm = *(*int32)(unsafe.Add(a, uint32(V)+8))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = gm
	iR = *(*int64)(unsafe.Add(a, uint32(v)))
	iS = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(v))) = iS
	*(*int64)(unsafe.Add(a, uint32(V))) = iR
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = gl
	gn = *(*int32)(unsafe.Add(a, uint32(b+40)))
	cD = b + 28
	gp = *(*int32)(unsafe.Add(a, uint32(cD)))
	if uint32(gp) <= uint32(gn) {
		goto i
	}
	gq = *(*int32)(unsafe.Add(a, uint32(j)+8))
	gr = *(*int32)(unsafe.Add(a, uint32(v)+8))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = gr
	iT = *(*int64)(unsafe.Add(a, uint32(j)))
	iU = *(*int64)(unsafe.Add(a, uint32(v)))
	*(*int64)(unsafe.Add(a, uint32(j))) = iU
	*(*int64)(unsafe.Add(a, uint32(v))) = iT
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = gq
	gs = *(*int32)(unsafe.Add(a, uint32(cD)))
	gt = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(gt) <= uint32(gs) {
		goto i
	}
	gu = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gv
	iV = *(*int64)(unsafe.Add(a, uint32(f)))
	iW = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(f))) = iW
	*(*int64)(unsafe.Add(a, uint32(j))) = iV
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = gu
	gw = *(*int32)(unsafe.Add(a, uint32(b+16)))
	gx = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(gx) <= uint32(gw) {
		goto i
	}
	gy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gz
	iX = *(*int64)(unsafe.Add(a, uint32(b)))
	iY = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iY
	*(*int64)(unsafe.Add(a, uint32(f))) = iX
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = gy
i:
	m.G0 = cz + 192
	goto a
t:
	n = b + 24
	l = b + 12
	bA = *(*int32)(unsafe.Add(a, uint32(b+28)))
	av = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dc = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(dc) <= uint32(av) {
		goto V
	}
	if uint32(bA) < uint32(av) {
		goto W
	}
	dn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dn
	g8 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g8
	g9 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b))) = g9
	do = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = do
	ha = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l))) = ha
	dp = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dp
	dq = *(*int32)(unsafe.Add(a, uint32(b+28)))
	dr = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(dr) <= uint32(dq) {
		goto d
	}
	hb = *(*int64)(unsafe.Add(a, uint32(n)))
	hc = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(n))) = hc
	*(*int64)(unsafe.Add(a, uint32(l))) = hb
	ds = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dt
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = ds
d:
	du = *(*int32)(unsafe.Add(a, uint32(g-8)))
	bB = b + 28
	dv = *(*int32)(unsafe.Add(a, uint32(bB)))
	if uint32(dv) <= uint32(du) {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bC
	cJ = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cJ
	ac = g - 12
	hd = *(*int64)(unsafe.Add(a, uint32(ac)))
	*(*int64)(unsafe.Add(a, uint32(n))) = hd
	dw = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dw
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(ac))) = cJ
	dx = *(*int32)(unsafe.Add(a, uint32(bB)))
	bD = b + 16
	dy = *(*int32)(unsafe.Add(a, uint32(bD)))
	if uint32(dy) <= uint32(dx) {
		goto a
	}
	he = *(*int64)(unsafe.Add(a, uint32(n)))
	hf = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(n))) = hf
	*(*int64)(unsafe.Add(a, uint32(l))) = he
	dz = *(*int32)(unsafe.Add(a, uint32(n)+8))
	dA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dz
	dB = *(*int32)(unsafe.Add(a, uint32(bD)))
	dC = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(dC) <= uint32(dB) {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dD
	hg = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hg
	hh = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hh
	dE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dE
	hi = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l))) = hi
	dF = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dF
	goto a
s:
	bv = 12
	s = g - bv
	o = b + bv
	bw = g - 8
	bx = *(*int32)(unsafe.Add(a, uint32(bw)))
	au = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(cW) <= uint32(au) {
		goto X
	}
	if uint32(bx) < uint32(au) {
		goto Y
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c6
	gW = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gW
	gX = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gX
	c7 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c7
	gY = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(o))) = gY
	c8 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(bw)))
	da = *(*int32)(unsafe.Add(a, uint32(b+16)))
	if uint32(da) <= uint32(c9) {
		goto a
	}
	bz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = bz
	cI = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cI
	gZ = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(o))) = gZ
	db = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = db
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = bz
	*(*int64)(unsafe.Add(a, uint32(s))) = cI
	goto a
r:
	cR = *(*int32)(unsafe.Add(a, uint32(g-8)))
	cS = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(cS) <= uint32(cR) {
		goto a
	}
	cT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cT
	gM = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gM
	ab = g - 12
	cU = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cU
	gN = *(*int64)(unsafe.Add(a, uint32(ab)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gN
	cV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(ab)+8)) = cV
	gO = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(ab))) = gO
	goto a
X:
	if uint32(au) <= uint32(bx) {
		goto a
	}
	by = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = by
	cH = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cH
	gP = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(o))) = gP
	cX = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = cX
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = by
	*(*int64)(unsafe.Add(a, uint32(s))) = cH
	cY = *(*int32)(unsafe.Add(a, uint32(b+16)))
	cZ = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(cZ) <= uint32(cY) {
		goto a
	}
	c0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c0
	gQ = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gQ
	gR = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gR
	c1 = *(*int32)(unsafe.Add(a, uint32(o)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c1
	gS = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(o))) = gS
	c2 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = c2
	goto a
Y:
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c3
	gT = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = gT
	c4 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = c4
	gU = *(*int64)(unsafe.Add(a, uint32(s)))
	*(*int64)(unsafe.Add(a, uint32(b))) = gU
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c5
	gV = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(s))) = gV
	goto a
V:
	if uint32(av) <= uint32(bA) {
		goto d
	}
	g0 = *(*int64)(unsafe.Add(a, uint32(n)))
	g1 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(n))) = g1
	*(*int64)(unsafe.Add(a, uint32(l))) = g0
	dd = *(*int32)(unsafe.Add(a, uint32(n)+8))
	de = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = de
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dd
	df = *(*int32)(unsafe.Add(a, uint32(b+16)))
	dg = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(dg) <= uint32(df) {
		goto d
	}
	dh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dh
	g2 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g2
	g3 = *(*int64)(unsafe.Add(a, uint32(l)))
	*(*int64)(unsafe.Add(a, uint32(b))) = g3
	di = *(*int32)(unsafe.Add(a, uint32(l)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = di
	g4 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(l))) = g4
	dj = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = dj
	goto d
W:
	dk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dk
	g5 = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = g5
	g6 = *(*int64)(unsafe.Add(a, uint32(n)))
	*(*int64)(unsafe.Add(a, uint32(b))) = g6
	dl = *(*int32)(unsafe.Add(a, uint32(n)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dl
	g7 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(n))) = g7
	dm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = dm
	goto d
v:
	aw = b + 12
	bE = base.B2i32(g == b) | base.B2i32(aw == g)
	if N&1 != 0 {
		goto Z
	}
	if bE != 0 {
		goto a
	}
	aC = aw
	aE = b - 8
	aF = b
	ah = aC
	aD = aE
	ai = aF
aa:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aG = *(*int32)(unsafe.Add(a, uint32(ai+16)))
	dL = *(*int32)(unsafe.Add(a, uint32(ai+4)))
	if uint32(aG) < uint32(dL) {
		goto ab
	}
ac:
	bI = 12
	bJ = ah + bI
	if bJ != g {
		aC = bJ
		aE = aD + bI
		aF = ah
		ah = aC
		aD = aE
		ai = aF
		goto aa
	}
	goto a
Z:
	if bE != 0 {
		goto a
	}
	ax = aw
	ay = b
	aA = 0
	ad = ax
	ae = ay
	az = aA
ad:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aB = *(*int32)(unsafe.Add(a, uint32(ae+16)))
	dG = *(*int32)(unsafe.Add(a, uint32(ae+4)))
	if uint32(aB) < uint32(dG) {
		goto ae
	}
af:
	bG = 12
	bH = ad + bG
	if bH != g {
		ax = bH
		ay = ad
		aA = az + bG
		ad = ax
		ae = ay
		az = aA
		goto ad
	}
	goto a
ae:
	dH = *(*int32)(unsafe.Add(a, uint32(ae)+20))
	dI = *(*int32)(unsafe.Add(a, uint32(ad)))
	af = az
ag:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	P = b + af
	dJ = *(*int32)(unsafe.Add(a, uint32(P)+8))
	*(*int32)(unsafe.Add(a, uint32(P+20))) = dJ
	hj = *(*int64)(unsafe.Add(a, uint32(P)))
	*(*int64)(unsafe.Add(a, uint32(P+12))) = hj
	if af == 0 {
		ag = b
		goto ah
	}
	bF = af - 12
	dK = *(*int32)(unsafe.Add(a, uint32(P-8)))
	if uint32(aB) < uint32(dK) {
		af = bF
		goto ag
	}
	ag = b + bF + 12
ah:
	*(*int32)(unsafe.Add(a, uint32(ag)+8)) = dH
	*(*int32)(unsafe.Add(a, uint32(ag)+4)) = aB
	*(*int32)(unsafe.Add(a, uint32(ag))) = dI
	goto af
ab:
	dM = *(*int32)(unsafe.Add(a, uint32(ai)+20))
	dN = *(*int32)(unsafe.Add(a, uint32(ah)))
	x = aD
ai:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dO = *(*int32)(unsafe.Add(a, uint32(x+16)))
	*(*int32)(unsafe.Add(a, uint32(x+28))) = dO
	hk = *(*int64)(unsafe.Add(a, uint32(x+8)))
	*(*int64)(unsafe.Add(a, uint32(x+20))) = hk
	dP = *(*int32)(unsafe.Add(a, uint32(x)))
	aj = x - 12
	if uint32(aG) < uint32(dP) {
		x = aj
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(aj+28))) = dM
	*(*int32)(unsafe.Add(a, uint32(aj+24))) = aG
	*(*int32)(unsafe.Add(a, uint32(aj+20))) = dN
	goto ac
w:
	if g == b {
		goto a
	}
	aH = int32(uint32(O-2) >> 1)
	D = aH
aj:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(aH) < uint32(D) {
		goto p
	}
	bK = 1
	bL = D << (uint(bK) % 32)
	aI = bL | bK
	ak = b + aI*12
	bM = bL + 2
	if bM < O {
		goto ak
	}
	aL = ak
	bP = aI
al:
	al = b + D*12
	bQ = 4
	aM = *(*int32)(unsafe.Add(a, uint32(al+bQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(aL+bQ)))
	if uint32(dR) < uint32(aM) {
		goto p
	}
	dS = *(*int32)(unsafe.Add(a, uint32(al)+8))
	dT = *(*int32)(unsafe.Add(a, uint32(al)))
	aN = aL
	aP = bP
	aR = al
	y = aN
	aO = aP
	aQ = aR
am:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dU = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = dU
	hl = *(*int64)(unsafe.Add(a, uint32(y)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = hl
	if aH < aO {
		goto an
	}
	bR = 1
	bS = aO << (uint(bR) % 32)
	aS = bS | bR
	am = b + aS*12
	bT = bS + 2
	if bT < O {
		goto ao
	}
	aV = am
	bW = aS
ap:
	dW = *(*int32)(unsafe.Add(a, uint32(aV+4)))
	if uint32(aM) <= uint32(dW) {
		aN = aV
		aP = bW
		aR = y
		y = aN
		aO = aP
		aQ = aR
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = dS
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(y))) = dT
p:
	if 0 < D {
		D = D - 1
		goto aj
	}
	dX = base.I32_div_u_s(aa, int32(12))
	Q = dX
	bX = g
aq:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	dY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = dY
	hm = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hm
	an = b
	aW = 0
ar:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bY = 1
	bZ = aW << (uint(bY) % 32)
	b0 = bZ | bY
	b1 = 12
	ao = an + aW*b1
	b2 = ao + b1
	b3 = bZ + 2
	if Q <= b3 {
		goto as
	}
	aX = *(*int32)(unsafe.Add(a, uint32(ao+16)))
	aY = *(*int32)(unsafe.Add(a, uint32(ao+28)))
	dZ = base.B2i32(uint32(aX) < uint32(aY))
	if uint32(aX) < uint32(aY) {
		goto at
	}
	b4 = b0
au:
	if uint32(aX) < uint32(aY) {
		goto av
	}
	b5 = b2
aw:
	p = b5
	aZ = b4
ax:
	d0 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = d0
	hn = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(an))) = hn
	if aZ <= int32(uint32(Q-2)>>1) {
		an = p
		aW = aZ
		goto ar
	}
	E = bX - 12
	if E == p {
		goto ay
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d2
	hp = *(*int64)(unsafe.Add(a, uint32(E)))
	*(*int64)(unsafe.Add(a, uint32(p))) = hp
	hq = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(E))) = hq
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = d3
	b6 = p - b + 12
	if b6 < 13 {
		goto l
	}
	b7 = 4
	a0 = *(*int32)(unsafe.Add(a, uint32(p+b7)))
	b8 = 12
	d4 = base.I32_div_u_s(b6, b8)
	b9 = int32(uint32(d4-2) >> 1)
	ca = b + b9*b8
	d5 = *(*int32)(unsafe.Add(a, uint32(ca+b7)))
	if uint32(a0) <= uint32(d5) {
		goto l
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d7 = *(*int32)(unsafe.Add(a, uint32(p)))
	a2 = p
	a3 = ca
	a5 = b9
	a1 = a2
	z = a3
	a4 = a5
az:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(z)+8))
	*(*int32)(unsafe.Add(a, uint32(a1)+8)) = d8
	hr = *(*int64)(unsafe.Add(a, uint32(z)))
	*(*int64)(unsafe.Add(a, uint32(a1))) = hr
	if a4 == 0 {
		goto aA
	}
	cb = 1
	cc = int32(uint32(a4-cb) >> (uint(cb) % 32))
	cd = b + cc*12
	d9 = *(*int32)(unsafe.Add(a, uint32(cd+4)))
	if uint32(d9) < uint32(a0) {
		a2 = z
		a3 = cd
		a5 = cc
		a1 = a2
		z = a3
		a4 = a5
		goto az
	}
aA:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = d6
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = a0
	*(*int32)(unsafe.Add(a, uint32(z))) = d7
l:
	if 2 < Q {
		Q = Q - 1
		bX = E
		goto aq
	}
	goto a
ak:
	aJ = *(*int32)(unsafe.Add(a, uint32(ak+4)))
	aK = *(*int32)(unsafe.Add(a, uint32(ak+16)))
	dQ = base.B2i32(uint32(aJ) < uint32(aK))
	if uint32(aJ) < uint32(aK) {
		goto aB
	}
	bN = aI
aC:
	if uint32(aJ) < uint32(aK) {
		goto aD
	}
	bO = 0
aE:
	aL = ak + bO
	bP = bN
	goto al
aB:
	bN = bM
	goto aC
aD:
	bO = 12
	goto aE
ao:
	aT = *(*int32)(unsafe.Add(a, uint32(am+4)))
	aU = *(*int32)(unsafe.Add(a, uint32(am+16)))
	dV = base.B2i32(uint32(aT) < uint32(aU))
	if uint32(aT) < uint32(aU) {
		goto aF
	}
	bU = aS
aG:
	if uint32(aT) < uint32(aU) {
		goto aH
	}
	bV = 0
aI:
	aV = am + bV
	bW = bU
	goto ap
aF:
	bU = bT
	goto aG
aH:
	bV = 12
	goto aI
as:
	p = b2
	aZ = b0
	goto ax
at:
	b4 = b3
	goto au
av:
	b5 = ao + 24
	goto aw
ay:
	d1 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(p)+8)) = d1
	ho = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(p))) = ho
	goto l
x:
	ce = 4
	F = e + ce
	a6 = *(*int32)(unsafe.Add(a, uint32(F)))
	cf = b + ce
	ea = *(*int32)(unsafe.Add(a, uint32(cf)))
	if uint32(ea) <= uint32(a6) {
		goto aJ
	}
	if uint32(ap) < uint32(a6) {
		goto aK
	}
	em = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = em
	hB = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hB
	en = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = en
	hC = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hC
	eo = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eo
	hD = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(e))) = hD
	ep = *(*int32)(unsafe.Add(a, uint32(Z)))
	eq = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(eq) <= uint32(ep) {
		goto e
	}
	er = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = er
	hE = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hE
	es = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = es
	hF = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(e))) = hF
	et = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = et
	hG = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(k))) = hG
e:
	cg = 12
	h = e - cg
	t = b + cg
	ch = *(*int32)(unsafe.Add(a, uint32(bu)))
	R = e - 8
	a7 = *(*int32)(unsafe.Add(a, uint32(R)))
	ci = b + 16
	eu = *(*int32)(unsafe.Add(a, uint32(ci)))
	if uint32(eu) <= uint32(a7) {
		goto aL
	}
	if uint32(ch) < uint32(a7) {
		goto aM
	}
	cl = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cl
	cM = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cM
	hM = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(t))) = hM
	eC = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = eC
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cl
	*(*int64)(unsafe.Add(a, uint32(h))) = cM
	eD = *(*int32)(unsafe.Add(a, uint32(bu)))
	eE = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(eE) <= uint32(eD) {
		goto f
	}
	eF = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eF
	hN = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hN
	eG = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = eG
	hO = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(h))) = hO
	eH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = eH
	hP = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(r))) = hP
f:
	i = e + 12
	u = b + 24
	cm = *(*int32)(unsafe.Add(a, uint32(bt)))
	S = e + 16
	a8 = *(*int32)(unsafe.Add(a, uint32(S)))
	cn = b + 28
	eI = *(*int32)(unsafe.Add(a, uint32(cn)))
	if uint32(eI) <= uint32(a8) {
		goto aN
	}
	if uint32(cm) < uint32(a8) {
		goto aO
	}
	cq = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cq
	cP = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cP
	hV = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(u))) = hV
	eQ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = eQ
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = cq
	*(*int64)(unsafe.Add(a, uint32(i))) = cP
	eR = *(*int32)(unsafe.Add(a, uint32(bt)))
	eS = *(*int32)(unsafe.Add(a, uint32(S)))
	if uint32(eS) <= uint32(eR) {
		goto g
	}
	eT = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eT
	hW = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hW
	eU = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eU
	hX = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(i))) = hX
	eV = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = eV
	hY = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(q))) = hY
g:
	cr = *(*int32)(unsafe.Add(a, uint32(S)))
	a9 = *(*int32)(unsafe.Add(a, uint32(F)))
	eW = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(eW) <= uint32(a9) {
		goto aP
	}
	if uint32(cr) < uint32(a9) {
		goto aQ
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e8
	h8 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h8
	h9 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(h))) = h9
	e9 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e9
	ia = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(e))) = ia
	fa = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fa
	fb = *(*int32)(unsafe.Add(a, uint32(S)))
	fc = *(*int32)(unsafe.Add(a, uint32(F)))
	if uint32(fc) <= uint32(fb) {
		goto h
	}
	fd = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fd
	ib = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ib
	ic = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ic
	fe = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fe
	id = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(i))) = id
	ff = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = ff
h:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fg
	ie = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ie
	fh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fh
	ig = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ig
	fi = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fi
	ih = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(e))) = ih
	goto b
aJ:
	if uint32(a6) <= uint32(ap) {
		goto e
	}
	eb = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eb
	hs = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hs
	ec = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ec
	ht = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ht
	ed = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = ed
	hu = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(k))) = hu
	ee = *(*int32)(unsafe.Add(a, uint32(F)))
	ef = *(*int32)(unsafe.Add(a, uint32(cf)))
	if uint32(ef) <= uint32(ee) {
		goto e
	}
	eg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eg
	hv = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hv
	eh = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = eh
	hw = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hw
	ei = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ei
	hx = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(e))) = hx
	goto e
aK:
	ej = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ej
	hy = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hy
	ek = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = ek
	hz = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = hz
	el = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = el
	hA = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(k))) = hA
	goto e
aL:
	if uint32(a7) <= uint32(ch) {
		goto f
	}
	ev = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ev
	hH = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hH
	ew = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = ew
	hI = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(h))) = hI
	ex = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ex
	hJ = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(r))) = hJ
	ey = *(*int32)(unsafe.Add(a, uint32(R)))
	ez = *(*int32)(unsafe.Add(a, uint32(ci)))
	if uint32(ez) <= uint32(ey) {
		goto f
	}
	cj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cj
	cK = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cK
	hK = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(t))) = hK
	eA = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = eA
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = cj
	*(*int64)(unsafe.Add(a, uint32(h))) = cK
	goto f
aM:
	ck = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ck
	cL = *(*int64)(unsafe.Add(a, uint32(t)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cL
	hL = *(*int64)(unsafe.Add(a, uint32(r)))
	*(*int64)(unsafe.Add(a, uint32(t))) = hL
	eB = *(*int32)(unsafe.Add(a, uint32(r)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = eB
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(r))) = cL
	goto f
aN:
	if uint32(a8) <= uint32(cm) {
		goto g
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eJ
	hQ = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hQ
	eK = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eK
	hR = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(i))) = hR
	eL = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = eL
	hS = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(q))) = hS
	eM = *(*int32)(unsafe.Add(a, uint32(S)))
	eN = *(*int32)(unsafe.Add(a, uint32(cn)))
	if uint32(eN) <= uint32(eM) {
		goto g
	}
	co = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = co
	cN = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cN
	hT = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(u))) = hT
	eO = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = eO
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = co
	*(*int64)(unsafe.Add(a, uint32(i))) = cN
	goto g
aO:
	cp = *(*int32)(unsafe.Add(a, uint32(u)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cp
	cO = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = cO
	hU = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(u))) = hU
	eP = *(*int32)(unsafe.Add(a, uint32(q)+8))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = eP
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = cp
	*(*int64)(unsafe.Add(a, uint32(q))) = cO
	goto g
aP:
	if uint32(a9) <= uint32(cr) {
		goto h
	}
	eX = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = eX
	hZ = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = hZ
	h0 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(e))) = h0
	eY = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = eY
	h1 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(i))) = h1
	eZ = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eZ
	e0 = *(*int32)(unsafe.Add(a, uint32(F)))
	e1 = *(*int32)(unsafe.Add(a, uint32(R)))
	if uint32(e1) <= uint32(e0) {
		goto h
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e2
	h2 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h2
	h3 = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(h))) = h3
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e3
	h4 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(e))) = h4
	e4 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = e4
	goto h
aQ:
	e5 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = e5
	h5 = *(*int64)(unsafe.Add(a, uint32(h)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = h5
	h6 = *(*int64)(unsafe.Add(a, uint32(i)))
	*(*int64)(unsafe.Add(a, uint32(h))) = h6
	e6 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = e6
	h7 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(i))) = h7
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = e7
	goto h
y:
	if uint32(bb) <= uint32(ap) {
		goto b
	}
	fk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fk
	ii = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ii
	fl = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fl
	ij = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(b))) = ij
	fm = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = fm
	ik = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(k))) = ik
	fn = *(*int32)(unsafe.Add(a, uint32(ba)))
	fo = *(*int32)(unsafe.Add(a, uint32(ct)))
	if uint32(fo) <= uint32(fn) {
		goto b
	}
	fp = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fp
	il = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = il
	fq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = fq
	im = *(*int64)(unsafe.Add(a, uint32(b)))
	*(*int64)(unsafe.Add(a, uint32(e))) = im
	fr = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fr
	in = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(b))) = in
	goto b
z:
	fs = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fs
	io = *(*int64)(unsafe.Add(a, uint32(e)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = io
	ft = *(*int32)(unsafe.Add(a, uint32(k)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = ft
	ip = *(*int64)(unsafe.Add(a, uint32(k)))
	*(*int64)(unsafe.Add(a, uint32(e))) = ip
	fu = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = fu
	iq = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(k))) = iq
	goto b
A:
	fD = *(*int32)(unsafe.Add(a, uint32(b)+4))
	A = fD
	goto m
B:
	aq = b + 16
aR:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bc = aq - 4
	if uint32(g) <= uint32(bc) {
		G = bc
		goto n
	}
	fG = *(*int32)(unsafe.Add(a, uint32(aq)))
	if uint32(fG) <= uint32(w) {
		aq = aq + 12
		goto aR
	}
	G = bc
	goto n
D:
	be = g
aS:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	cx = be - 12
	fI = *(*int32)(unsafe.Add(a, uint32(be-8)))
	if uint32(w) < uint32(fI) {
		be = cx
		goto aS
	}
	bf = cx
	goto E
F:
	H = G
	I = bf
aT:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	fL = *(*int32)(unsafe.Add(a, uint32(H)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fL
	ix = *(*int64)(unsafe.Add(a, uint32(H)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = ix
	fM = *(*int32)(unsafe.Add(a, uint32(I)+8))
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = fM
	iy = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(H))) = iy
	fN = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = fN
	iz = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(I))) = iz
	bg = H
aU:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	ar = bg + 12
	fO = *(*int32)(unsafe.Add(a, uint32(bg+16)))
	if uint32(fO) <= uint32(w) {
		bg = ar
		goto aU
	}
	bh = I
aV:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bi = bh - 12
	fP = *(*int32)(unsafe.Add(a, uint32(bh-8)))
	if uint32(w) < uint32(fP) {
		bh = bi
		goto aV
	}
	if uint32(ar) < uint32(bi) {
		H = ar
		I = bi
		goto aT
	}
	U = ar
	goto G
H:
	fQ = *(*int32)(unsafe.Add(a, uint32(as)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fQ
	iA = *(*int64)(unsafe.Add(a, uint32(as)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iA
	goto I
T:
	if uint32(bj) <= uint32(cA) {
		goto c
	}
	fT = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fU
	iB = *(*int64)(unsafe.Add(a, uint32(f)))
	iC = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(f))) = iC
	*(*int64)(unsafe.Add(a, uint32(j))) = iB
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = fT
	fV = *(*int32)(unsafe.Add(a, uint32(b+16)))
	fW = *(*int32)(unsafe.Add(a, uint32(b+4)))
	if uint32(fW) <= uint32(fV) {
		goto c
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(f)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fY
	iD = *(*int64)(unsafe.Add(a, uint32(b)))
	iE = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iE
	*(*int64)(unsafe.Add(a, uint32(f))) = iD
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = fX
	goto c
U:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	f0 = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f0
	iF = *(*int64)(unsafe.Add(a, uint32(b)))
	iG = *(*int64)(unsafe.Add(a, uint32(j)))
	*(*int64)(unsafe.Add(a, uint32(b))) = iG
	*(*int64)(unsafe.Add(a, uint32(j))) = iF
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = fZ
	goto c
L:
	X = g
aW:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	if uint32(X) <= uint32(W) {
		goto aX
	}
	cE = X - 12
	gD = *(*int32)(unsafe.Add(a, uint32(X-8)))
	if uint32(A) <= uint32(gD) {
		X = cE
		goto aW
	}
	Y = cE
	goto o
aX:
	Y = X
	goto o
N:
	J = W
	K = Y
aY:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	gF = *(*int32)(unsafe.Add(a, uint32(J)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = gF
	iZ = *(*int64)(unsafe.Add(a, uint32(J)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = iZ
	gG = *(*int32)(unsafe.Add(a, uint32(K)+8))
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = gG
	i0 = *(*int64)(unsafe.Add(a, uint32(K)))
	*(*int64)(unsafe.Add(a, uint32(J))) = i0
	gH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = gH
	i1 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(K))) = i1
	bn = J
aZ:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	at = bn + 12
	gI = *(*int32)(unsafe.Add(a, uint32(bn+16)))
	if uint32(gI) < uint32(A) {
		bn = at
		goto aZ
	}
	bo = K
a0:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	bp = bo - 12
	gJ = *(*int32)(unsafe.Add(a, uint32(bo-8)))
	if uint32(A) <= uint32(gJ) {
		bo = bp
		goto a0
	}
	if uint32(at) < uint32(bp) {
		J = at
		K = bp
		goto aY
	}
	B = at
	goto O
P:
	gK = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gK
	i2 = *(*int64)(unsafe.Add(a, uint32(C)))
	*(*int64)(unsafe.Add(a, uint32(b))) = i2
	goto Q
R:
	m.StepsLeft = d - 1
	cG = Fn3170(m, b, C)
	a = m.M
	d = m.StepsLeft
	m.StepsLeft = d - 1
	gL = Fn3170(m, B, g)
	a = m.M
	d = m.StepsLeft
	if gL != 0 {
		goto a1
	}
	if cG != 0 {
		b = B
		L = T
		goto j
	}
	goto S
a1:
	if cG == 0 {
		bq = b
		g = C
		br = T
		bs = N
		goto q
	}
	goto a
	goto a
}
func Fn4097(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var j4, c, aS, j5, j6, j7, aT, j8, j9, aU, b8, b9, ca, ka, kb, cb int32
	var l, kc, cc, fF, A, fG, fH, X, fI, fJ, fK, cd, aV, aq, kd, ke int32
	var fL, kf, fM, kg, kh, fN, ki, kj, kk, ce, fO, kl, fP, km, fQ, kn int32
	var fR, ko, kp, kq, kr, ks, kt, aW, ku, kv, aX, cf, cg, ch, kw, kx int32
	var ci, n, ky, cj, fS, B, fT, fU, Y, fV, fW, fX, ck, aY, ar, kz int32
	var kA, fY, kB, fZ, kC, kD, f0, kE, kF, kG, cl, f1, kH, f2, kI, f3 int32
	var kJ, f4, kK, kL, kM, kN, cm, cn, kO, kP, aZ, kQ, kR, a0, co, cp int32
	var cq, kS, kT, cr, u, kU, f5, as, f6, C, f7, f8, Z, f9, ga, gb int32
	var cs, a1, at, kV, kW, gc, kX, gd, kY, kZ, ge, k0, k1, k2, ct, gf int32
	var k3, gg, k4, gh, k5, gi, k6, k7, k8, k9, cu, cv, la, lb, a2, lc int32
	var ld, a3, cw, cx, cy, le, lf, cz, v, lg, gj, au, gk, D, gl, gm int32
	var aa, gn, gp, gq, cA, a4, av, lh, li, gr, lj, gs, lk, ll, gt, lm int32
	var ln, lo, cB, gu, lp, gv, lq, gw, lr, gx, ls, lt, lu, lv, lw, lx int32
	var a5, ly, lz, a6, cC, cD, cE, lA, lB, cF, o, lC, cG, gy, E, gz int32
	var gA, ab, gB, gC, gD, cH, a7, aw, lD, lE, gE, lF, gF, lG, lH, gG int32
	var lI, lJ, lK, cI, gH, lL, gI, lM, gJ, lN, gK, lO, lP, lQ, lR, ax int32
	var gL, gM, lS, cJ, lT, gN, lU, lV, a8, lW, lX, a9, cK, cL, cM, lY int32
	var lZ, cN, d, l3, gO, gP, F, gQ, gR, ac, gS, gT, gU, cO, ba, ay int32
	var l4, l5, gV, l6, gW, l7, l8, gX, l9, ma, mb, cP, gY, mc, gZ, md int32
	var g0, me, g1, mf, mg, mh, mi, bb, mj, mk, bc, cQ, cR, cS, ml, mm int32
	var cT, cU, bd, mn, mo, be, cV, cW, cX, mp, mq, cY, aQ, g2, bf, mr int32
	var ms, bg, cZ, c0, c1, mt, mu, c2, s, bh, mv, mw, bi, c3, c4, c5 int32
	var mx, my, c6, c7, c8, g3, g4, g5, g6, mz, aR, bj, mA, mB, bk, c9 int32
	var da, db, mC, mD, dc, dd, g7, g8, mE, g9, mF, ha, de, mG, mH, bl int32
	var mI, mJ, bm, df, dg, dh, mK, mL, di, p, mM, dj, hb, G, hc, hd int32
	var ad, he, hf, hg, dk, bn, az, mN, mO, hh, mP, hi, mQ, mR, hj, mS int32
	var mT, mU, dl, hk, mV, hl, mW, hm, mX, hn, mY, mZ, m0, m1, m2, m3 int32
	var bo, m4, m5, bp, dm, dn, do, m6, m7, dp, q, m8, bq, ho, H, hp int32
	var hq, ae, hr, hs, ht, dq, br, aA, m9, na, hu, nb, hv, nc, nd, hw int32
	var ne, nf, ng, dr, hx, nh, hy, ni, hz, nj, hA, nk, nl, nm, nn, no int32
	var bs, np, nq, bt, ds, dt, du, nr, ns, dv, aK, hB, nt, nu, nv, bu int32
	var nw, nx, bv, dw, dx, dy, ny, nz, dz, r, nA, dA, hC, I, hD, hE int32
	var af, hF, hG, hH, dB, bw, aB, nB, nC, hI, nD, hJ, nE, nF, hK, nG int32
	var nH, nI, dC, hL, nJ, hM, nK, hN, nL, hO, nM, nN, nO, nP, nQ, hP int32
	var bx, nR, nS, by, dD, dE, dF, nT, nU, dG, k, dH, dI, bz, nV, nW int32
	var bA, dJ, dK, dL, nX, nY, dM, w, bB, nZ, n0, bC, dN, dO, dP, n1 int32
	var n2, dQ, hQ, dR, hR, dS, n3, hS, hT, n4, dT, hU, J, hV, hW, ag int32
	var hX, hY, hZ, dU, bD, aC, n5, n6, h0, n7, h1, n8, n9, h2, oa, ob int32
	var oc, dV, h3, od, h4, oe, h5, of, h6, og, oh, oi, oj, ok, ol, aL int32
	var bE, om, on, bF, dW, dX, dY, oo, op, dZ, h, oq, d0, or, d1, os int32
	var R, d2, h7, ot, ou, h8, h9, d3, d4, ia, ov, ow, d5, d6, S, d7 int32
	var ib, ox, oy, ic, id, d8, d9, ie, oz, oA, ea, eb, ig, ih, K, ii int32
	var ij, ah, ik, il, im, ec, bG, aD, oB, oC, in, oD, io, oE, oF, ip int32
	var oG, oH, oI, ed, iq, oJ, ir, oK, is, oL, it, oM, oN, oO, oP, oQ int32
	var oR, oS, oT, aM, bH, oU, oV, bI, ee, ef, eg, oW, oX, eh, f, oY int32
	var ei, oZ, ej, o0, T, ek, iu, o1, o2, iv, iw, el, em, ix, o3, o4 int32
	var en, eo, o5, o6, bJ, o7, o8, bK, ep, eq, er, o9, pa, es, x, pb int32
	var et, U, eu, iy, pc, pd, iz, iA, ev, ew, iB, pe, pf, ex, ey, iC int32
	var iD, L, iE, iF, ai, iG, iH, iI, ez, bL, aE, pg, ph, iJ, pi, iK int32
	var pj, pk, iL, pl, pm, pn, eA, iM, po, iN, pp, iO, pq, iP, pr, ps int32
	var pt, pu, aF, iQ, iR, pv, eB, pw, iS, iT, px, aN, bM, py, pz, bN int32
	var eC, eD, eE, pA, pB, eF, g, pC, eG, pD, eH, pE, pF, bO, pG, pH int32
	var bP, eI, eJ, eK, pI, pJ, eL, aO, pK, eM, eN, pL, iU, iV, pM, pN int32
	var pO, bQ, pP, pQ, bR, eO, eP, eQ, pR, pS, eR, e, pT, iW, iX, N int32
	var iY, iZ, aj, i0, i1, i2, eS, bS, aG, pU, pV, i3, pW, i4, pX, pY int32
	var i5, pZ, p0, p1, eT, i6, p2, i7, p3, i8, p4, i9, p5, p6, p7, p8 int32
	var p9, bT, qa, qb, bU, eU, eV, eW, qc, qd, eX, aP, ja, qe, qf, qg int32
	var bV, qh, qi, bW, eY, eZ, e0, qj, qk, e1, i, e2, e3, bX, ql, qm int32
	var bY, e4, e5, e6, qn, qo, e7, y, bZ, qp, qq, b0, e8, e9, fa, qr int32
	var qs, fb, jb, fc, jc, fd, qt, jd, je, qu, fe, jf, O, jg, jh, ak int32
	var ji, jj, jk, ff, b1, aH, qv, qw, jl, qx, jm, qy, qz, jn, qA, qB int32
	var qC, fg, jo, qD, jp, qE, jq, qF, jr, qG, qH, qI, qJ, qK, qL, b2 int32
	var qM, qN, b3, fh, fi, fj, qO, qP, fk, j, qQ, js, jt, P, ju, jv int32
	var al, jw, jx, jy, fl, b4, aI, qR, qS, jz, qT, jA, qU, qV, jB, qW int32
	var qX, qY, fm, jC, qZ, jD, q0, jE, q1, jF, q2, q3, q4, q5, V, fn int32
	var jG, q6, q7, jH, jI, fo, fp, jJ, q8, q9, fq, ra, rb, b5, rc, rd int32
	var b6, fr, fs, ft, re, rf, fu, z, rg, fv, W, fw, jK, rh, ri, jL int32
	var jM, fx, fy, jN, rj, rk, fz, jO, Q, jP, jQ, am, jR, jS, jT, fA int32
	var b7, aJ, rl, rm, jU, rn, jV, ro, rp, jW, rq, rr, rs, fB, jX, rt int32
	var jY, ru, jZ, rv, j0, rw, rx, ry, rz, t, rA, an, fC, rB, rC, ao int32
	var fD, rD, rE, ap, fE, rF int32
	var j1, j2, j3 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = kn, kp, kJ, kL, k5, k7, lr, lt, lN, lP, me, mg, mX, mZ, nj, nl
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = nL, nN, of, oh, oL, oN, pq, ps, p4, p6, qF, qH, q1, q3, rv, rx
	j4 = m.G0
	c = j4 - 32
	m.G0 = c
	aS = *(*int32)(unsafe.Add(a, uint32(l1)+1084))
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aS
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	switch j5 {
	case 0:
		goto a8
	case 1:
		goto a9
	case 2:
		goto ba
	case 3:
		goto bb
	case 4:
		goto bc
	case 5:
		goto bd
	case 6:
		goto be
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8602799
	base.Wasm_trap_unreachable()
	for {
	}
b:
	rE = m.G0
	ap = rE - 1056
	m.G0 = ap
	*(*int32)(unsafe.Add(a, uint32(ap)+16)) = 8402548
	fE = ap + 32
	m.StepsLeft = b - 1
	Fn3720(m, fE, 8452071, ap+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(ap)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(ap))) = fE
	rF = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn973(m, rF, 8631474, ap)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fE
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	rC = m.G0
	ao = rC - 1056
	m.G0 = ao
	*(*int32)(unsafe.Add(a, uint32(ao)+16)) = 8398187
	fD = ao + 32
	m.StepsLeft = b - 1
	Fn3720(m, fD, 8452071, ao+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ao)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(ao)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(ao))) = fD
	rD = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn973(m, rD, 8631474, ao)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fD
	base.Wasm_trap_unreachable()
	for {
	}
bg:
	rA = m.G0
	an = rA - 1056
	m.G0 = an
	*(*int32)(unsafe.Add(a, uint32(an)+16)) = 8398187
	fC = an + 32
	m.StepsLeft = b - 1
	Fn3720(m, fC, 8452071, an+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(an)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(an))) = fC
	rB = *(*int32)(unsafe.Add(a, _consts[5]))
	m.StepsLeft = b - 1
	Fn973(m, rB, 8631474, an)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fC
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = c + 32
	m.StepsLeft = b
	return t
ba:
	aF = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if aF <= 65534 {
		goto bh
	}
	iR = aF
bi:
	pv = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+33)) = uint8(pv)
	eB = iR
bj:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 2
	pw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(pw)
	iS = c + 8
	iT = c + 28
	px = m.G0
	aN = px - 16
	m.G0 = aN
	bM = *(*int32)(unsafe.Add(a, uint32(aS)))
	py = *(*int32)(unsafe.Add(a, uint32(bM)+32))
	if uint32(py) <= 47 {
		goto bk
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if bN == 0 {
		goto s
	}
	eC = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	eD = (0-eC)&7 + eC
	eE = eD + 48
	pA = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if base.B2i32(uint32(pA) < uint32(eE))|base.B2i32(uint32(eE) < uint32(eC)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = eE
	if eD != 0 {
		g = eD
		goto t
	}
s:
	m.StepsLeft = b - 1
	pB = Fn2611(m, bM, 48)
	a = m.M
	b = m.StepsLeft
	eF = pB
bl:
	if eF != 0 {
		g = eF
		goto t
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bc:
	ax = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if ax <= 65534 {
		goto bm
	}
	gM = ax
bn:
	lS = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+33)) = uint8(lS)
	cJ = gM
bo:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cJ
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ax
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = l2
	lT = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+8)) = uint8(lT)
	gN = 0
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	lV = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	a8 = *(*int32)(unsafe.Add(a, uint32(lV)))
	lW = *(*int32)(unsafe.Add(a, uint32(a8)+32))
	if uint32(lW) <= 67 {
		goto bp
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if a9 == 0 {
		goto u
	}
	cK = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	cL = (0-cK)&7 + cK
	cM = cL + 68
	lY = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if base.B2i32(uint32(lY) < uint32(cM))|base.B2i32(uint32(cM) < uint32(cK)) != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cM
	if cL != 0 {
		d = cL
		goto v
	}
u:
	m.StepsLeft = b - 1
	lZ = Fn2611(m, a8, 68)
	a = m.M
	b = m.StepsLeft
	cN = lZ
bq:
	if cN != 0 {
		d = cN
		goto v
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bb:
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	lx = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	a5 = *(*int32)(unsafe.Add(a, uint32(lx)))
	ly = *(*int32)(unsafe.Add(a, uint32(a5)+32))
	if uint32(ly) <= 47 {
		goto br
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	if a6 == 0 {
		goto w
	}
	cC = *(*int32)(unsafe.Add(a, uint32(a6)+4))
	cD = (0-cC)&7 + cC
	cE = cD + 48
	lA = *(*int32)(unsafe.Add(a, uint32(a6)+8))
	if base.B2i32(uint32(lA) < uint32(cE))|base.B2i32(uint32(cE) < uint32(cC)) != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+4)) = cE
	if cD != 0 {
		o = cD
		goto x
	}
w:
	m.StepsLeft = b - 1
	lB = Fn2611(m, a5, 48)
	a = m.M
	b = m.StepsLeft
	cF = lB
bs:
	if cF != 0 {
		o = cF
		goto x
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
be:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	cv = 0
	if base.B2i32(cu&144 == cv)|base.B2i32(cu&1 == cv) == cv {
		goto bt
	}
	lb = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	a2 = *(*int32)(unsafe.Add(a, uint32(lb)))
	lc = *(*int32)(unsafe.Add(a, uint32(a2)+32))
	if uint32(lc) <= 47 {
		goto bu
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 == 0 {
		goto y
	}
	cw = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	cx = (0-cw)&7 + cw
	cy = cx + 48
	le = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if base.B2i32(uint32(le) < uint32(cy))|base.B2i32(uint32(cy) < uint32(cw)) != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = cy
	if cx != 0 {
		v = cx
		goto bv
	}
y:
	m.StepsLeft = b - 1
	lf = Fn2611(m, a2, 48)
	a = m.M
	b = m.StepsLeft
	cz = lf
bw:
	if cz == 0 {
		goto b
	}
	v = cz
bv:
	lg = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	gj = 0
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = gj
	*(*uint8)(unsafe.Add(a, uint32(v)+16)) = uint8(cu)
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(v)+36)) = lg
	*(*int32)(unsafe.Add(a, uint32(v)+17)) = gj
	*(*int32)(unsafe.Add(a, uint32(v)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(v)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(v)+44)) = 3
	*(*int32)(unsafe.Add(a, uint32(v))) = 25407280
	au = v
bx:
	gk = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if gk == 0 {
		goto c
	}
	D = *(*int32)(unsafe.Add(a, uint32(gk)))
	if D == 0 {
		goto c
	}
	gl = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if gl == 0 {
		goto by
	}
	aa = gl
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	if uint32(au) < uint32(gn) {
		goto bz
	}
	if uint32(au) <= uint32(gn) {
		goto A
	}
	gq = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if gq != 0 {
		aa = gq
		goto z
	}
	cA = aa
	a4 = aa + 4
B:
	m.StepsLeft = b - 1
	av = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if av != 0 {
		goto bA
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bd:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	cn = 0
	if base.B2i32(cm&144 == cn)|base.B2i32(cm&1 == cn) == cn {
		goto bB
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	aZ = *(*int32)(unsafe.Add(a, uint32(kP)))
	kQ = *(*int32)(unsafe.Add(a, uint32(aZ)+32))
	if uint32(kQ) <= 47 {
		goto bC
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	if a0 == 0 {
		goto C
	}
	co = *(*int32)(unsafe.Add(a, uint32(a0)+4))
	cp = (0-co)&7 + co
	cq = cp + 48
	kS = *(*int32)(unsafe.Add(a, uint32(a0)+8))
	if base.B2i32(uint32(kS) < uint32(cq))|base.B2i32(uint32(cq) < uint32(co)) != 0 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(a0)+4)) = cq
	if cp != 0 {
		u = cp
		goto bD
	}
C:
	m.StepsLeft = b - 1
	kT = Fn2611(m, aZ, 48)
	a = m.M
	b = m.StepsLeft
	cr = kT
bE:
	if cr == 0 {
		goto b
	}
	u = cr
bD:
	kU = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	f5 = 0
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = f5
	*(*uint8)(unsafe.Add(a, uint32(u)+16)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(u)+36)) = kU
	*(*int32)(unsafe.Add(a, uint32(u)+17)) = f5
	*(*int32)(unsafe.Add(a, uint32(u)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(u)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(u)+44)) = 2
	*(*int32)(unsafe.Add(a, uint32(u))) = 25407280
	as = u
bF:
	f6 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if f6 == 0 {
		goto d
	}
	C = *(*int32)(unsafe.Add(a, uint32(f6)))
	if C == 0 {
		goto d
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(C)+4))
	if f7 == 0 {
		goto bG
	}
	Z = f7
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	if uint32(as) < uint32(f9) {
		goto bH
	}
	if uint32(as) <= uint32(f9) {
		goto E
	}
	gb = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	if gb != 0 {
		Z = gb
		goto D
	}
	cs = Z
	a1 = Z + 4
F:
	m.StepsLeft = b - 1
	at = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	kt = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	aW = *(*int32)(unsafe.Add(a, uint32(kt)))
	ku = *(*int32)(unsafe.Add(a, uint32(aW)+32))
	if uint32(ku) <= 47 {
		goto bJ
	}
	aX = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	if aX == 0 {
		goto G
	}
	cf = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	cg = (0-cf)&7 + cf
	ch = cg + 48
	kw = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	if base.B2i32(uint32(kw) < uint32(ch))|base.B2i32(uint32(ch) < uint32(cf)) != 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = ch
	if cg != 0 {
		n = cg
		goto bK
	}
G:
	m.StepsLeft = b - 1
	kx = Fn2611(m, aW, 48)
	a = m.M
	b = m.StepsLeft
	ci = kx
bL:
	if ci == 0 {
		goto b
	}
	n = ci
bK:
	ky = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	cj = 0
	*(*int32)(unsafe.Add(a, uint32(n)+24)) = cj
	*(*uint8)(unsafe.Add(a, uint32(n)+16)) = uint8(ks)
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(n)+36)) = ky
	*(*int32)(unsafe.Add(a, uint32(n)+17)) = cj
	*(*int32)(unsafe.Add(a, uint32(n)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(n)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(n)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(n))) = 25407280
	fS = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if fS == cj {
		goto e
	}
	B = *(*int32)(unsafe.Add(a, uint32(fS)))
	if B == 0 {
		goto e
	}
	fT = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if fT == 0 {
		goto bM
	}
	Y = fT
H:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fV = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if uint32(n) < uint32(fV) {
		goto bN
	}
	if uint32(n) <= uint32(fV) {
		goto I
	}
	fX = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if fX != 0 {
		Y = fX
		goto H
	}
	ck = Y
	aY = Y + 4
J:
	m.StepsLeft = b - 1
	ar = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if ar != 0 {
		goto bO
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	j7 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	aT = *(*int32)(unsafe.Add(a, uint32(j7)))
	j8 = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	if uint32(j8) <= 47 {
		goto bP
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if aU == 0 {
		goto K
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	b9 = (0-b8)&7 + b8
	ca = b9 + 48
	ka = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if base.B2i32(uint32(ka) < uint32(ca))|base.B2i32(uint32(ca) < uint32(b8)) != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = ca
	if b9 != 0 {
		l = b9
		goto bQ
	}
K:
	m.StepsLeft = b - 1
	kb = Fn2611(m, aT, 48)
	a = m.M
	b = m.StepsLeft
	cb = kb
bR:
	if cb == 0 {
		goto b
	}
	l = cb
bQ:
	kc = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	cc = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = cc
	*(*uint8)(unsafe.Add(a, uint32(l)+16)) = uint8(j6)
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(l)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(l)+36)) = kc
	*(*int32)(unsafe.Add(a, uint32(l)+17)) = cc
	*(*int32)(unsafe.Add(a, uint32(l)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(l)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+44)) = 4
	*(*int32)(unsafe.Add(a, uint32(l))) = 25407280
	fF = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if fF == cc {
		goto f
	}
	A = *(*int32)(unsafe.Add(a, uint32(fF)))
	if A == 0 {
		goto f
	}
	fG = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if fG == 0 {
		goto bS
	}
	X = fG
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fI = *(*int32)(unsafe.Add(a, uint32(X)+16))
	if uint32(l) < uint32(fI) {
		goto bT
	}
	if uint32(l) <= uint32(fI) {
		goto M
	}
	fK = *(*int32)(unsafe.Add(a, uint32(X)+4))
	if fK != 0 {
		X = fK
		goto L
	}
	cd = X
	aV = X + 4
N:
	m.StepsLeft = b - 1
	aq = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aq != 0 {
		goto bU
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bP:
	m.StepsLeft = b - 1
	j9 = Fn2612(m, aT, 48)
	a = m.M
	b = m.StepsLeft
	cb = j9
	goto bR
f:
	kj = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if kj != 1 {
		t = l
		goto a
	}
	kk = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	ce = *(*int32)(unsafe.Add(a, uint32(kk)+16))
	fO = 0
	kl = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(kl)+20))
	km = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if fO < km {
		goto bV
	}
bW:
	m.StepsLeft = b - 1
	kp = Fn3887(m, fP, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	kq = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	kr = *(*int32)(unsafe.Add(a, uint32(kq)+8))
	m.StepsLeft = b - 1
	Fn4070(m, kr, l)
	a = m.M
	b = m.StepsLeft
	t = l
	goto a
M:
	goto f
bS:
	fH = A + 4
	cd = fH
	aV = fH
	goto N
bT:
	fJ = *(*int32)(unsafe.Add(a, uint32(X)))
	if fJ != 0 {
		X = fJ
		goto L
	}
	cd = X
	aV = X
	goto N
bU:
	*(*int32)(unsafe.Add(a, uint32(aq)+16)) = l
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = cd
	*(*int64)(unsafe.Add(a, uint32(aq))) = 0
	kd = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(aq)+20)) = kd
	*(*int32)(unsafe.Add(a, uint32(aV))) = aq
	ke = *(*int32)(unsafe.Add(a, uint32(A)))
	fL = *(*int32)(unsafe.Add(a, uint32(ke)))
	if fL != 0 {
		goto bX
	}
	fM = aq
bY:
	kg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	m.StepsLeft = b - 1
	Fn3977(m, kg, fM)
	a = m.M
	b = m.StepsLeft
	kh = *(*int32)(unsafe.Add(a, uint32(A)+8))
	fN = 1
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = kh + fN
	ki = *(*int32)(unsafe.Add(a, uint32(A)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = ki + fN
	goto M
bX:
	*(*int32)(unsafe.Add(a, uint32(A))) = fL
	kf = *(*int32)(unsafe.Add(a, uint32(aV)))
	fM = kf
	goto bY
bV:
	fQ = fO
bZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	kn = Fn3887(m, fP, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	fR = fQ + 1
	ko = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	if fR < ko {
		fQ = fR
		goto bZ
	}
	goto bW
bJ:
	m.StepsLeft = b - 1
	kv = Fn2612(m, aW, 48)
	a = m.M
	b = m.StepsLeft
	ci = kv
	goto bL
e:
	kF = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if kF != 1 {
		t = n
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	cl = *(*int32)(unsafe.Add(a, uint32(kG)+16))
	f1 = 0
	kH = *(*int32)(unsafe.Add(a, uint32(cl)+8))
	f2 = *(*int32)(unsafe.Add(a, uint32(kH)+20))
	kI = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if f1 < kI {
		goto b0
	}
b1:
	m.StepsLeft = b - 1
	kL = Fn3887(m, f2, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	kM = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+8))
	m.StepsLeft = b - 1
	Fn4070(m, kN, n)
	a = m.M
	b = m.StepsLeft
	t = n
	goto a
I:
	goto e
bM:
	fU = B + 4
	ck = fU
	aY = fU
	goto J
bN:
	fW = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fW != 0 {
		Y = fW
		goto H
	}
	ck = Y
	aY = Y
	goto J
bO:
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(ar)+8)) = ck
	*(*int64)(unsafe.Add(a, uint32(ar))) = 0
	kz = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(ar)+20)) = kz
	*(*int32)(unsafe.Add(a, uint32(aY))) = ar
	kA = *(*int32)(unsafe.Add(a, uint32(B)))
	fY = *(*int32)(unsafe.Add(a, uint32(kA)))
	if fY != 0 {
		goto b2
	}
	fZ = ar
b3:
	kC = *(*int32)(unsafe.Add(a, uint32(B)+4))
	m.StepsLeft = b - 1
	Fn3977(m, kC, fZ)
	a = m.M
	b = m.StepsLeft
	kD = *(*int32)(unsafe.Add(a, uint32(B)+8))
	f0 = 1
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = kD + f0
	kE = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = kE + f0
	goto I
b2:
	*(*int32)(unsafe.Add(a, uint32(B))) = fY
	kB = *(*int32)(unsafe.Add(a, uint32(aY)))
	fZ = kB
	goto b3
b0:
	f3 = f1
b4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	kJ = Fn3887(m, f2, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	f4 = f3 + 1
	kK = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	if f4 < kK {
		f3 = f4
		goto b4
	}
	goto b1
bB:
	m.StepsLeft = b - 1
	kO = Fn4098(m, l1, l2, 5)
	a = m.M
	b = m.StepsLeft
	as = kO
	goto bF
bC:
	m.StepsLeft = b - 1
	kR = Fn2612(m, aZ, 48)
	a = m.M
	b = m.StepsLeft
	cr = kR
	goto bE
d:
	k1 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if k1 != 1 {
		t = as
		goto a
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	ct = *(*int32)(unsafe.Add(a, uint32(k2)+16))
	gf = 0
	k3 = *(*int32)(unsafe.Add(a, uint32(ct)+8))
	gg = *(*int32)(unsafe.Add(a, uint32(k3)+20))
	k4 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if gf < k4 {
		goto b5
	}
b6:
	m.StepsLeft = b - 1
	k7 = Fn3887(m, gg, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	k8 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	k9 = *(*int32)(unsafe.Add(a, uint32(k8)+8))
	m.StepsLeft = b - 1
	Fn4070(m, k9, as)
	a = m.M
	b = m.StepsLeft
	t = as
	goto a
E:
	goto d
bG:
	f8 = C + 4
	cs = f8
	a1 = f8
	goto F
bH:
	ga = *(*int32)(unsafe.Add(a, uint32(Z)))
	if ga != 0 {
		Z = ga
		goto D
	}
	cs = Z
	a1 = Z
	goto F
bI:
	*(*int32)(unsafe.Add(a, uint32(at)+16)) = as
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = cs
	*(*int64)(unsafe.Add(a, uint32(at))) = 0
	kV = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(at)+20)) = kV
	*(*int32)(unsafe.Add(a, uint32(a1))) = at
	kW = *(*int32)(unsafe.Add(a, uint32(C)))
	gc = *(*int32)(unsafe.Add(a, uint32(kW)))
	if gc != 0 {
		goto b7
	}
	gd = at
b8:
	kY = *(*int32)(unsafe.Add(a, uint32(C)+4))
	m.StepsLeft = b - 1
	Fn3977(m, kY, gd)
	a = m.M
	b = m.StepsLeft
	kZ = *(*int32)(unsafe.Add(a, uint32(C)+8))
	ge = 1
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = kZ + ge
	k0 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = k0 + ge
	goto E
b7:
	*(*int32)(unsafe.Add(a, uint32(C))) = gc
	kX = *(*int32)(unsafe.Add(a, uint32(a1)))
	gd = kX
	goto b8
b5:
	gh = gf
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	k5 = Fn3887(m, gg, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	gi = gh + 1
	k6 = *(*int32)(unsafe.Add(a, uint32(ct)+4))
	if gi < k6 {
		gh = gi
		goto b9
	}
	goto b6
bt:
	m.StepsLeft = b - 1
	la = Fn4098(m, l1, l2, 6)
	a = m.M
	b = m.StepsLeft
	au = la
	goto bx
bu:
	m.StepsLeft = b - 1
	ld = Fn2612(m, a2, 48)
	a = m.M
	b = m.StepsLeft
	cz = ld
	goto bw
c:
	ln = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if ln != 1 {
		t = au
		goto a
	}
	lo = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	cB = *(*int32)(unsafe.Add(a, uint32(lo)+16))
	gu = 0
	lp = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(lp)+20))
	lq = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if gu < lq {
		goto ca
	}
cb:
	m.StepsLeft = b - 1
	lt = Fn3887(m, gv, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	lu = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+8))
	m.StepsLeft = b - 1
	Fn4070(m, lv, au)
	a = m.M
	b = m.StepsLeft
	t = au
	goto a
A:
	goto c
by:
	gm = D + 4
	cA = gm
	a4 = gm
	goto B
bz:
	gp = *(*int32)(unsafe.Add(a, uint32(aa)))
	if gp != 0 {
		aa = gp
		goto z
	}
	cA = aa
	a4 = aa
	goto B
bA:
	*(*int32)(unsafe.Add(a, uint32(av)+16)) = au
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = cA
	*(*int64)(unsafe.Add(a, uint32(av))) = 0
	lh = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(av)+20)) = lh
	*(*int32)(unsafe.Add(a, uint32(a4))) = av
	li = *(*int32)(unsafe.Add(a, uint32(D)))
	gr = *(*int32)(unsafe.Add(a, uint32(li)))
	if gr != 0 {
		goto cc
	}
	gs = av
cd:
	lk = *(*int32)(unsafe.Add(a, uint32(D)+4))
	m.StepsLeft = b - 1
	Fn3977(m, lk, gs)
	a = m.M
	b = m.StepsLeft
	ll = *(*int32)(unsafe.Add(a, uint32(D)+8))
	gt = 1
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = ll + gt
	lm = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = lm + gt
	goto A
cc:
	*(*int32)(unsafe.Add(a, uint32(D))) = gr
	lj = *(*int32)(unsafe.Add(a, uint32(a4)))
	gs = lj
	goto cd
ca:
	gw = gu
ce:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	lr = Fn3887(m, gv, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	gx = gw + 1
	ls = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if gx < ls {
		gw = gx
		goto ce
	}
	goto cb
cf:
	gy = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if gy == 0 {
		goto g
	}
	E = *(*int32)(unsafe.Add(a, uint32(gy)))
	if E == 0 {
		goto g
	}
	gz = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if gz == 0 {
		goto cg
	}
	ab = gz
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gB = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	if uint32(o) < uint32(gB) {
		goto ch
	}
	if uint32(o) <= uint32(gB) {
		goto P
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if gD != 0 {
		ab = gD
		goto O
	}
	cH = ab
	a7 = ab + 4
Q:
	m.StepsLeft = b - 1
	aw = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aw != 0 {
		goto ci
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
x:
	lC = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = cG
	*(*uint8)(unsafe.Add(a, uint32(o)+16)) = uint8(lw)
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(o)+36)) = lC
	*(*int32)(unsafe.Add(a, uint32(o)+17)) = cG
	*(*int32)(unsafe.Add(a, uint32(o)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(o)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(o)+44)) = cG
	*(*int32)(unsafe.Add(a, uint32(o))) = 25407280
	goto cf
br:
	m.StepsLeft = b - 1
	lz = Fn2612(m, a5, 48)
	a = m.M
	b = m.StepsLeft
	cF = lz
	goto bs
g:
	lJ = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if lJ != 1 {
		t = o
		goto a
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	cI = *(*int32)(unsafe.Add(a, uint32(lK)+16))
	gH = 0
	lL = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	gI = *(*int32)(unsafe.Add(a, uint32(lL)+20))
	lM = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if gH < lM {
		goto cj
	}
ck:
	m.StepsLeft = b - 1
	lP = Fn3887(m, gI, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	lQ = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+8))
	m.StepsLeft = b - 1
	Fn4070(m, lR, o)
	a = m.M
	b = m.StepsLeft
	t = o
	goto a
P:
	goto g
cg:
	gA = E + 4
	cH = gA
	a7 = gA
	goto Q
ch:
	gC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if gC != 0 {
		ab = gC
		goto O
	}
	cH = ab
	a7 = ab
	goto Q
ci:
	*(*int32)(unsafe.Add(a, uint32(aw)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = cH
	*(*int64)(unsafe.Add(a, uint32(aw))) = 0
	lD = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(aw)+20)) = lD
	*(*int32)(unsafe.Add(a, uint32(a7))) = aw
	lE = *(*int32)(unsafe.Add(a, uint32(E)))
	gE = *(*int32)(unsafe.Add(a, uint32(lE)))
	if gE != 0 {
		goto cl
	}
	gF = aw
cm:
	lG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	m.StepsLeft = b - 1
	Fn3977(m, lG, gF)
	a = m.M
	b = m.StepsLeft
	lH = *(*int32)(unsafe.Add(a, uint32(E)+8))
	gG = 1
	*(*int32)(unsafe.Add(a, uint32(E)+8)) = lH + gG
	lI = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = lI + gG
	goto P
cl:
	*(*int32)(unsafe.Add(a, uint32(E))) = gE
	lF = *(*int32)(unsafe.Add(a, uint32(a7)))
	gF = lF
	goto cm
cj:
	gJ = gH
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	lN = Fn3887(m, gI, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	gK = gJ + 1
	lO = *(*int32)(unsafe.Add(a, uint32(cI)+4))
	if gK < lO {
		gJ = gK
		goto cn
	}
	goto ck
co:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = ax + 2
	cJ = gL
	goto bo
bm:
	gL = ax + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = gL
	if ax != 65534 {
		goto co
	}
	gM = 65535
	goto bn
cp:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = d
	gP = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if gP == 0 {
		goto h
	}
	F = *(*int32)(unsafe.Add(a, uint32(gP)))
	if F == 0 {
		goto h
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if gQ == 0 {
		goto cq
	}
	ac = gQ
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	if uint32(d) < uint32(gS) {
		goto cr
	}
	if uint32(d) <= uint32(gS) {
		goto S
	}
	gU = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	if gU != 0 {
		ac = gU
		goto R
	}
	cO = ac
	ba = ac + 4
T:
	m.StepsLeft = b - 1
	ay = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if ay != 0 {
		goto cs
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
v:
	l3 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	gO = 0
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = gO
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(lU)
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(d)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = l3
	*(*int32)(unsafe.Add(a, uint32(d)+17)) = gO
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(d)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = 6
	*(*int32)(unsafe.Add(a, uint32(d))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = gN
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = gN
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = cJ
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = ax
	goto cp
bp:
	m.StepsLeft = b - 1
	lX = Fn2612(m, a8, 68)
	a = m.M
	b = m.StepsLeft
	cN = lX
	goto bq
h:
	ma = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if ma == 1 {
		goto ct
	}
cu:
	bb = *(*int32)(unsafe.Add(a, uint32(aS)))
	mj = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	if uint32(mj) <= 3 {
		goto cv
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bc == 0 {
		goto U
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	cR = (0-cQ)&7 + cQ
	cS = cR + 4
	ml = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if base.B2i32(uint32(ml) < uint32(cS))|base.B2i32(uint32(cS) < uint32(cQ)) != 0 {
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cS
	if cR != 0 {
		cU = cR
		goto cw
	}
U:
	m.StepsLeft = b - 1
	mm = Fn2611(m, bb, 4)
	a = m.M
	b = m.StepsLeft
	cT = mm
cx:
	if cT == 0 {
		goto bg
	}
	cU = cT
cw:
	*(*int32)(unsafe.Add(a, uint32(cU))) = 655373
	bd = *(*int32)(unsafe.Add(a, uint32(aS)))
	mn = *(*int32)(unsafe.Add(a, uint32(bd)+32))
	if uint32(mn) <= 11 {
		goto cy
	}
	be = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if be == 0 {
		goto V
	}
	cV = *(*int32)(unsafe.Add(a, uint32(be)+4))
	cW = (0-cV)&7 + cV
	cX = cW + 12
	mp = *(*int32)(unsafe.Add(a, uint32(be)+8))
	if base.B2i32(uint32(mp) < uint32(cX))|base.B2i32(uint32(cX) < uint32(cV)) != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(be)+4)) = cX
	if cW != 0 {
		aQ = cW
		goto cz
	}
V:
	m.StepsLeft = b - 1
	mq = Fn2611(m, bd, 12)
	a = m.M
	b = m.StepsLeft
	cY = mq
cA:
	if cY == 0 {
		goto b
	}
	aQ = cY
cz:
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 25409348
	*(*int32)(unsafe.Add(a, uint32(aQ)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(aQ)+4)) = cU
	g2 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bf = *(*int32)(unsafe.Add(a, uint32(g2)))
	mr = *(*int32)(unsafe.Add(a, uint32(bf)+32))
	if uint32(mr) <= 11 {
		goto cB
	}
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+4))
	if bg == 0 {
		goto W
	}
	cZ = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	c0 = (0-cZ)&7 + cZ
	c1 = c0 + 12
	mt = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if base.B2i32(uint32(mt) < uint32(c1))|base.B2i32(uint32(c1) < uint32(cZ)) != 0 {
		goto W
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+4)) = c1
	if c0 != 0 {
		s = c0
		goto cC
	}
W:
	m.StepsLeft = b - 1
	mu = Fn2611(m, bf, 12)
	a = m.M
	b = m.StepsLeft
	c2 = mu
cD:
	if c2 == 0 {
		goto b
	}
	s = c2
cC:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(s))) = 4294967296
	bh = *(*int32)(unsafe.Add(a, uint32(g2)))
	mv = *(*int32)(unsafe.Add(a, uint32(bh)+32))
	if uint32(mv) <= 11 {
		goto cE
	}
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	if bi == 0 {
		goto X
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	c4 = (0-c3)&7 + c3
	c5 = c4 + 12
	mx = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if base.B2i32(uint32(mx) < uint32(c5))|base.B2i32(uint32(c5) < uint32(c3)) != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+4)) = c5
	if c4 != 0 {
		c7 = c4
		goto cF
	}
X:
	m.StepsLeft = b - 1
	my = Fn2611(m, bh, 12)
	a = m.M
	b = m.StepsLeft
	c6 = my
cG:
	if c6 == 0 {
		goto bf
	}
	c7 = c6
cF:
	*(*int32)(unsafe.Add(a, uint32(s))) = c7
	c8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	g3 = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if c8 < g3 {
		goto cH
	}
	g5 = 1
	g6 = g3<<(uint(g5)%32) | g5
	mz = *(*int32)(unsafe.Add(a, uint32(c)+28))
	j1 = base.I64_extend_i32_u(g6) * 12
	if base.I32_wrap_i64(int64(uint64(j1)>>32)) != 0 {
		goto Y
	}
	aR = base.I32_wrap_i64(j1)
	if aR < 0 {
		goto Y
	}
	bj = *(*int32)(unsafe.Add(a, uint32(mz)))
	mA = *(*int32)(unsafe.Add(a, uint32(bj)+32))
	if uint32(mA) < uint32(aR) {
		goto cI
	}
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	if bk == 0 {
		goto Z
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(bk)+4))
	da = (0-c9)&7 + c9
	db = da + aR
	mC = *(*int32)(unsafe.Add(a, uint32(bk)+8))
	if base.B2i32(uint32(mC) < uint32(db))|base.B2i32(uint32(db) < uint32(c9)) != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bk)+4)) = db
	if da != 0 {
		dd = da
		goto cJ
	}
Z:
	m.StepsLeft = b - 1
	mD = Fn2611(m, bj, aR)
	a = m.M
	b = m.StepsLeft
	dc = mD
cK:
	if dc == 0 {
		goto cL
	}
	dd = dc
cJ:
	g7 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if g7 <= 0 {
		goto aa
	}
	g8 = g7 * 12
	if g8 == 0 {
		goto aa
	}
	mE = *(*int32)(unsafe.Add(a, uint32(s)))
	base.MemoryCopy(m, dd, mE, g8)
aa:
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = g6
	*(*int32)(unsafe.Add(a, uint32(s))) = dd
	g9 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = g9 + 1
	mF = *(*int32)(unsafe.Add(a, uint32(s)))
	ha = mF + g9*12
	*(*int32)(unsafe.Add(a, uint32(ha))) = -1
	de = ha
cM:
	*(*int32)(unsafe.Add(a, uint32(de)+8)) = aQ
	*(*int32)(unsafe.Add(a, uint32(de)+4)) = 0
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	mH = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bl = *(*int32)(unsafe.Add(a, uint32(mH)))
	mI = *(*int32)(unsafe.Add(a, uint32(bl)+32))
	if uint32(mI) <= 47 {
		goto cN
	}
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+4))
	if bm == 0 {
		goto ab
	}
	df = *(*int32)(unsafe.Add(a, uint32(bm)+4))
	dg = (0-df)&7 + df
	dh = dg + 48
	mK = *(*int32)(unsafe.Add(a, uint32(bm)+8))
	if base.B2i32(uint32(mK) < uint32(dh))|base.B2i32(uint32(dh) < uint32(df)) != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(bm)+4)) = dh
	if dg != 0 {
		p = dg
		goto ac
	}
ab:
	m.StepsLeft = b - 1
	mL = Fn2611(m, bl, 48)
	a = m.M
	b = m.StepsLeft
	di = mL
cO:
	if di != 0 {
		p = di
		goto ac
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
S:
	goto h
cq:
	gR = F + 4
	cO = gR
	ba = gR
	goto T
cr:
	gT = *(*int32)(unsafe.Add(a, uint32(ac)))
	if gT != 0 {
		ac = gT
		goto R
	}
	cO = ac
	ba = ac
	goto T
cs:
	*(*int32)(unsafe.Add(a, uint32(ay)+16)) = d
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = cO
	*(*int64)(unsafe.Add(a, uint32(ay))) = 0
	l4 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(ay)+20)) = l4
	*(*int32)(unsafe.Add(a, uint32(ba))) = ay
	l5 = *(*int32)(unsafe.Add(a, uint32(F)))
	gV = *(*int32)(unsafe.Add(a, uint32(l5)))
	if gV != 0 {
		goto cP
	}
	gW = ay
cQ:
	l7 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	m.StepsLeft = b - 1
	Fn3977(m, l7, gW)
	a = m.M
	b = m.StepsLeft
	l8 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	gX = 1
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = l8 + gX
	l9 = *(*int32)(unsafe.Add(a, uint32(F)+12))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = l9 + gX
	goto S
cP:
	*(*int32)(unsafe.Add(a, uint32(F))) = gV
	l6 = *(*int32)(unsafe.Add(a, uint32(ba)))
	gW = l6
	goto cQ
ct:
	mb = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	cP = *(*int32)(unsafe.Add(a, uint32(mb)+16))
	gY = 0
	mc = *(*int32)(unsafe.Add(a, uint32(cP)+8))
	gZ = *(*int32)(unsafe.Add(a, uint32(mc)+20))
	md = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if gY < md {
		goto cR
	}
cS:
	m.StepsLeft = b - 1
	mg = Fn3887(m, gZ, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	mh = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	mi = *(*int32)(unsafe.Add(a, uint32(mh)+8))
	m.StepsLeft = b - 1
	Fn4070(m, mi, d)
	a = m.M
	b = m.StepsLeft
	goto cu
cR:
	g0 = gY
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	me = Fn3887(m, gZ, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	g1 = g0 + 1
	mf = *(*int32)(unsafe.Add(a, uint32(cP)+4))
	if g1 < mf {
		g0 = g1
		goto cT
	}
	goto cS
cv:
	m.StepsLeft = b - 1
	mk = Fn2612(m, bb, 4)
	a = m.M
	b = m.StepsLeft
	cT = mk
	goto cx
cy:
	m.StepsLeft = b - 1
	mo = Fn2612(m, bd, 12)
	a = m.M
	b = m.StepsLeft
	cY = mo
	goto cA
cB:
	m.StepsLeft = b - 1
	ms = Fn2612(m, bf, 12)
	a = m.M
	b = m.StepsLeft
	c2 = ms
	goto cD
cE:
	m.StepsLeft = b - 1
	mw = Fn2612(m, bh, 12)
	a = m.M
	b = m.StepsLeft
	c6 = mw
	goto cG
cH:
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = c8 + 1
	g4 = c7 + c8*12
	*(*int32)(unsafe.Add(a, uint32(g4))) = -1
	de = g4
	goto cM
cL:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cI:
	m.StepsLeft = b - 1
	mB = Fn2612(m, bj, aR)
	a = m.M
	b = m.StepsLeft
	dc = mB
	goto cK
cU:
	hb = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if hb == 0 {
		goto i
	}
	G = *(*int32)(unsafe.Add(a, uint32(hb)))
	if G == 0 {
		goto i
	}
	hc = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if hc == 0 {
		goto cV
	}
	ad = hc
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	he = *(*int32)(unsafe.Add(a, uint32(ad)+16))
	if uint32(p) < uint32(he) {
		goto cW
	}
	if uint32(p) <= uint32(he) {
		goto ae
	}
	hg = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	if hg != 0 {
		ad = hg
		goto ad
	}
	dk = ad
	bn = ad + 4
af:
	m.StepsLeft = b - 1
	az = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if az != 0 {
		goto cX
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ac:
	mM = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dj = 0
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = dj
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(mG)
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(p)+36)) = mM
	*(*int32)(unsafe.Add(a, uint32(p)+17)) = dj
	*(*int32)(unsafe.Add(a, uint32(p)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(p)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(p)+44)) = dj
	*(*int32)(unsafe.Add(a, uint32(p))) = 25407280
	goto cU
cN:
	m.StepsLeft = b - 1
	mJ = Fn2612(m, bl, 48)
	a = m.M
	b = m.StepsLeft
	di = mJ
	goto cO
i:
	mT = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if mT == 1 {
		goto cY
	}
cZ:
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bo = *(*int32)(unsafe.Add(a, uint32(m3)))
	m4 = *(*int32)(unsafe.Add(a, uint32(bo)+32))
	if uint32(m4) <= 51 {
		goto c0
	}
	bp = *(*int32)(unsafe.Add(a, uint32(bo)+4))
	if bp == 0 {
		goto ag
	}
	dm = *(*int32)(unsafe.Add(a, uint32(bp)+4))
	dn = (0-dm)&7 + dm
	do = dn + 52
	m6 = *(*int32)(unsafe.Add(a, uint32(bp)+8))
	if base.B2i32(uint32(m6) < uint32(do))|base.B2i32(uint32(do) < uint32(dm)) != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(bp)+4)) = do
	if dn != 0 {
		q = dn
		goto c1
	}
ag:
	m.StepsLeft = b - 1
	m7 = Fn2611(m, bo, 52)
	a = m.M
	b = m.StepsLeft
	dp = m7
c2:
	if dp == 0 {
		goto b
	}
	q = dp
c1:
	m8 = *(*int32)(unsafe.Add(a, uint32(p)+36))
	bq = 0
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = bq
	*(*uint8)(unsafe.Add(a, uint32(q)+16)) = uint8(m2)
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(q)+36)) = m8
	*(*int32)(unsafe.Add(a, uint32(q)+17)) = bq
	*(*int32)(unsafe.Add(a, uint32(q)+40)) = p
	*(*int64)(unsafe.Add(a, uint32(q)+28)) = 0
	*(*uint8)(unsafe.Add(a, uint32(q)+48)) = uint8(bq)
	*(*int32)(unsafe.Add(a, uint32(q)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(q))) = 25407456
	ho = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if ho == bq {
		goto j
	}
	H = *(*int32)(unsafe.Add(a, uint32(ho)))
	if H == 0 {
		goto j
	}
	hp = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if hp == 0 {
		goto c3
	}
	ae = hp
ah:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hr = *(*int32)(unsafe.Add(a, uint32(ae)+16))
	if uint32(q) < uint32(hr) {
		goto c4
	}
	if uint32(q) <= uint32(hr) {
		goto ai
	}
	ht = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	if ht != 0 {
		ae = ht
		goto ah
	}
	dq = ae
	br = ae + 4
aj:
	m.StepsLeft = b - 1
	aA = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto c5
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	goto i
cV:
	hd = G + 4
	dk = hd
	bn = hd
	goto af
cW:
	hf = *(*int32)(unsafe.Add(a, uint32(ad)))
	if hf != 0 {
		ad = hf
		goto ad
	}
	dk = ad
	bn = ad
	goto af
cX:
	*(*int32)(unsafe.Add(a, uint32(az)+16)) = p
	*(*int32)(unsafe.Add(a, uint32(az)+8)) = dk
	*(*int64)(unsafe.Add(a, uint32(az))) = 0
	mN = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(az)+20)) = mN
	*(*int32)(unsafe.Add(a, uint32(bn))) = az
	mO = *(*int32)(unsafe.Add(a, uint32(G)))
	hh = *(*int32)(unsafe.Add(a, uint32(mO)))
	if hh != 0 {
		goto c6
	}
	hi = az
c7:
	mQ = *(*int32)(unsafe.Add(a, uint32(G)+4))
	m.StepsLeft = b - 1
	Fn3977(m, mQ, hi)
	a = m.M
	b = m.StepsLeft
	mR = *(*int32)(unsafe.Add(a, uint32(G)+8))
	hj = 1
	*(*int32)(unsafe.Add(a, uint32(G)+8)) = mR + hj
	mS = *(*int32)(unsafe.Add(a, uint32(G)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+12)) = mS + hj
	goto ae
c6:
	*(*int32)(unsafe.Add(a, uint32(G))) = hh
	mP = *(*int32)(unsafe.Add(a, uint32(bn)))
	hi = mP
	goto c7
cY:
	mU = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	dl = *(*int32)(unsafe.Add(a, uint32(mU)+16))
	hk = 0
	mV = *(*int32)(unsafe.Add(a, uint32(dl)+8))
	hl = *(*int32)(unsafe.Add(a, uint32(mV)+20))
	mW = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if hk < mW {
		goto c8
	}
c9:
	m.StepsLeft = b - 1
	mZ = Fn3887(m, hl, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	m0 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	m1 = *(*int32)(unsafe.Add(a, uint32(m0)+8))
	m.StepsLeft = b - 1
	Fn4070(m, m1, p)
	a = m.M
	b = m.StepsLeft
	goto cZ
c8:
	hm = hk
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	mX = Fn3887(m, hl, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	hn = hm + 1
	mY = *(*int32)(unsafe.Add(a, uint32(dl)+4))
	if hn < mY {
		hm = hn
		goto da
	}
	goto c9
c0:
	m.StepsLeft = b - 1
	m5 = Fn2612(m, bo, 52)
	a = m.M
	b = m.StepsLeft
	dp = m5
	goto c2
j:
	nf = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if nf == 1 {
		goto db
	}
dc:
	no = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(no)))
	np = *(*int32)(unsafe.Add(a, uint32(bs)+32))
	if uint32(np) <= 15 {
		goto dd
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)+4))
	if bt == 0 {
		goto ak
	}
	ds = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dt = (0-ds)&7 + ds
	du = dt + 16
	nr = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if base.B2i32(uint32(nr) < uint32(du))|base.B2i32(uint32(du) < uint32(ds)) != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(bt)+4)) = du
	if dt != 0 {
		aK = dt
		goto de
	}
ak:
	m.StepsLeft = b - 1
	ns = Fn2611(m, bs, 16)
	a = m.M
	b = m.StepsLeft
	dv = ns
df:
	if dv == 0 {
		goto b
	}
	aK = dv
de:
	hB = 0
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = hB
	nt = 366
	*(*uint16)(unsafe.Add(a, uint32(aK)+8)) = uint16(nt)
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = hB
	*(*int32)(unsafe.Add(a, uint32(aK))) = 25409020
	nu = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	nv = *(*int32)(unsafe.Add(a, uint32(d)+36))
	bu = *(*int32)(unsafe.Add(a, uint32(nv)))
	nw = *(*int32)(unsafe.Add(a, uint32(bu)+32))
	if uint32(nw) <= 47 {
		goto dg
	}
	bv = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	if bv == 0 {
		goto al
	}
	dw = *(*int32)(unsafe.Add(a, uint32(bv)+4))
	dx = (0-dw)&7 + dw
	dy = dx + 48
	ny = *(*int32)(unsafe.Add(a, uint32(bv)+8))
	if base.B2i32(uint32(ny) < uint32(dy))|base.B2i32(uint32(dy) < uint32(dw)) != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = dy
	if dx != 0 {
		r = dx
		goto am
	}
al:
	m.StepsLeft = b - 1
	nz = Fn2611(m, bu, 48)
	a = m.M
	b = m.StepsLeft
	dz = nz
dh:
	if dz != 0 {
		r = dz
		goto am
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	goto j
c3:
	hq = H + 4
	dq = hq
	br = hq
	goto aj
c4:
	hs = *(*int32)(unsafe.Add(a, uint32(ae)))
	if hs != 0 {
		ae = hs
		goto ah
	}
	dq = ae
	br = ae
	goto aj
c5:
	*(*int32)(unsafe.Add(a, uint32(aA)+16)) = q
	*(*int32)(unsafe.Add(a, uint32(aA)+8)) = dq
	*(*int64)(unsafe.Add(a, uint32(aA))) = 0
	m9 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(aA)+20)) = m9
	*(*int32)(unsafe.Add(a, uint32(br))) = aA
	na = *(*int32)(unsafe.Add(a, uint32(H)))
	hu = *(*int32)(unsafe.Add(a, uint32(na)))
	if hu != 0 {
		goto di
	}
	hv = aA
dj:
	nc = *(*int32)(unsafe.Add(a, uint32(H)+4))
	m.StepsLeft = b - 1
	Fn3977(m, nc, hv)
	a = m.M
	b = m.StepsLeft
	nd = *(*int32)(unsafe.Add(a, uint32(H)+8))
	hw = 1
	*(*int32)(unsafe.Add(a, uint32(H)+8)) = nd + hw
	ne = *(*int32)(unsafe.Add(a, uint32(H)+12))
	*(*int32)(unsafe.Add(a, uint32(H)+12)) = ne + hw
	goto ai
di:
	*(*int32)(unsafe.Add(a, uint32(H))) = hu
	nb = *(*int32)(unsafe.Add(a, uint32(br)))
	hv = nb
	goto dj
db:
	ng = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	dr = *(*int32)(unsafe.Add(a, uint32(ng)+16))
	hx = 0
	nh = *(*int32)(unsafe.Add(a, uint32(dr)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(nh)+20))
	ni = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	if hx < ni {
		goto dk
	}
dl:
	m.StepsLeft = b - 1
	nl = Fn3887(m, hy, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	nm = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	nn = *(*int32)(unsafe.Add(a, uint32(nm)+8))
	m.StepsLeft = b - 1
	Fn4070(m, nn, q)
	a = m.M
	b = m.StepsLeft
	goto dc
dk:
	hz = hx
dm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	nj = Fn3887(m, hy, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	hA = hz + 1
	nk = *(*int32)(unsafe.Add(a, uint32(dr)+4))
	if hA < nk {
		hz = hA
		goto dm
	}
	goto dl
dd:
	m.StepsLeft = b - 1
	nq = Fn2612(m, bs, 16)
	a = m.M
	b = m.StepsLeft
	dv = nq
	goto df
dn:
	hC = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if hC == 0 {
		goto k
	}
	I = *(*int32)(unsafe.Add(a, uint32(hC)))
	if I == 0 {
		goto k
	}
	hD = *(*int32)(unsafe.Add(a, uint32(I)+4))
	if hD == 0 {
		goto do
	}
	af = hD
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hF = *(*int32)(unsafe.Add(a, uint32(af)+16))
	if uint32(r) < uint32(hF) {
		goto dp
	}
	if uint32(r) <= uint32(hF) {
		goto ao
	}
	hH = *(*int32)(unsafe.Add(a, uint32(af)+4))
	if hH != 0 {
		af = hH
		goto an
	}
	dB = af
	bw = af + 4
ap:
	m.StepsLeft = b - 1
	aB = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aB != 0 {
		goto dq
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	nA = *(*int32)(unsafe.Add(a, uint32(d)+36))
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = dA
	*(*uint8)(unsafe.Add(a, uint32(r)+16)) = uint8(nu)
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(r)+36)) = nA
	*(*int32)(unsafe.Add(a, uint32(r)+17)) = dA
	*(*int32)(unsafe.Add(a, uint32(r)+40)) = d
	*(*int64)(unsafe.Add(a, uint32(r)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(r)+44)) = dA
	*(*int32)(unsafe.Add(a, uint32(r))) = 25407280
	goto dn
dg:
	m.StepsLeft = b - 1
	nx = Fn2612(m, bu, 48)
	a = m.M
	b = m.StepsLeft
	dz = nx
	goto dh
k:
	nH = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if nH == 1 {
		goto dr
	}
ds:
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	hP = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bx = *(*int32)(unsafe.Add(a, uint32(hP)))
	nR = *(*int32)(unsafe.Add(a, uint32(bx)+32))
	if uint32(nR) <= 51 {
		goto dt
	}
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	if by == 0 {
		goto aq
	}
	dD = *(*int32)(unsafe.Add(a, uint32(by)+4))
	dE = (0-dD)&7 + dD
	dF = dE + 52
	nT = *(*int32)(unsafe.Add(a, uint32(by)+8))
	if base.B2i32(uint32(nT) < uint32(dF))|base.B2i32(uint32(dF) < uint32(dD)) != 0 {
		goto aq
	}
	*(*int32)(unsafe.Add(a, uint32(by)+4)) = dF
	if dE != 0 {
		k = dE
		goto du
	}
aq:
	m.StepsLeft = b - 1
	nU = Fn2611(m, bx, 52)
	a = m.M
	b = m.StepsLeft
	dG = nU
dv:
	if dG == 0 {
		goto b
	}
	k = dG
du:
	dH = 0
	dI = *(*int32)(unsafe.Add(a, uint32(r)+36))
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = dH
	*(*uint8)(unsafe.Add(a, uint32(k)+16)) = uint8(nQ)
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(k)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = dI
	*(*int32)(unsafe.Add(a, uint32(k)+17)) = dH
	*(*int32)(unsafe.Add(a, uint32(k)+40)) = r
	*(*int64)(unsafe.Add(a, uint32(k)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(k))) = 25407456
	bz = *(*int32)(unsafe.Add(a, uint32(dI)))
	nV = *(*int32)(unsafe.Add(a, uint32(bz)+32))
	if uint32(nV) <= 11 {
		goto dw
	}
	bA = *(*int32)(unsafe.Add(a, uint32(bz)+4))
	if bA == 0 {
		goto ar
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	dK = (0-dJ)&7 + dJ
	dL = dK + 12
	nX = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if base.B2i32(uint32(nX) < uint32(dL))|base.B2i32(uint32(dL) < uint32(dJ)) != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+4)) = dL
	if dK != 0 {
		w = dK
		goto dx
	}
ar:
	m.StepsLeft = b - 1
	nY = Fn2611(m, bz, 12)
	a = m.M
	b = m.StepsLeft
	dM = nY
dy:
	if dM == 0 {
		goto dz
	}
	w = dM
dx:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(w))) = 4294967296
	bB = *(*int32)(unsafe.Add(a, uint32(dI)))
	nZ = *(*int32)(unsafe.Add(a, uint32(bB)+32))
	if uint32(nZ) <= 11 {
		goto dA
	}
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+4))
	if bC == 0 {
		goto as
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bC)+4))
	dO = (0-dN)&7 + dN
	dP = dO + 12
	n1 = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if base.B2i32(uint32(n1) < uint32(dP))|base.B2i32(uint32(dP) < uint32(dN)) != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, uint32(bC)+4)) = dP
	if dO != 0 {
		hQ = dO
		goto dB
	}
as:
	m.StepsLeft = b - 1
	n2 = Fn2611(m, bB, 12)
	a = m.M
	b = m.StepsLeft
	dQ = n2
dC:
	if dQ == 0 {
		goto dD
	}
	hQ = dQ
dB:
	*(*int32)(unsafe.Add(a, uint32(w))) = hQ
	*(*uint8)(unsafe.Add(a, uint32(k)+48)) = uint8(dH)
	*(*int32)(unsafe.Add(a, uint32(k)+44)) = w
	dR = *(*int32)(unsafe.Add(a, uint32(w)+8))
	hR = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if dR < hR {
		goto dE
	}
	dS = 1
	n3 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	m.StepsLeft = b - 1
	Fn3979(m, w, hR<<(uint(dS)%32)|dS, n3)
	a = m.M
	b = m.StepsLeft
	hS = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = hS + dS
	hT = hS
dF:
	n4 = *(*int32)(unsafe.Add(a, uint32(w)))
	dT = n4 + hT*12
	*(*int32)(unsafe.Add(a, uint32(dT))) = -1
	*(*int32)(unsafe.Add(a, uint32(dT)+8)) = aK
	*(*int32)(unsafe.Add(a, uint32(dT)+4)) = 1
	hU = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if hU == 0 {
		goto l
	}
	J = *(*int32)(unsafe.Add(a, uint32(hU)))
	if J == 0 {
		goto l
	}
	hV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if hV == 0 {
		goto dG
	}
	ag = hV
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	if uint32(k) < uint32(hX) {
		goto dH
	}
	if uint32(k) <= uint32(hX) {
		goto au
	}
	hZ = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	if hZ != 0 {
		ag = hZ
		goto at
	}
	dU = ag
	bD = ag + 4
av:
	m.StepsLeft = b - 1
	aC = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto dI
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ao:
	goto k
do:
	hE = I + 4
	dB = hE
	bw = hE
	goto ap
dp:
	hG = *(*int32)(unsafe.Add(a, uint32(af)))
	if hG != 0 {
		af = hG
		goto an
	}
	dB = af
	bw = af
	goto ap
dq:
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = r
	*(*int32)(unsafe.Add(a, uint32(aB)+8)) = dB
	*(*int64)(unsafe.Add(a, uint32(aB))) = 0
	nB = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(aB)+20)) = nB
	*(*int32)(unsafe.Add(a, uint32(bw))) = aB
	nC = *(*int32)(unsafe.Add(a, uint32(I)))
	hI = *(*int32)(unsafe.Add(a, uint32(nC)))
	if hI != 0 {
		goto dJ
	}
	hJ = aB
dK:
	nE = *(*int32)(unsafe.Add(a, uint32(I)+4))
	m.StepsLeft = b - 1
	Fn3977(m, nE, hJ)
	a = m.M
	b = m.StepsLeft
	nF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	hK = 1
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = nF + hK
	nG = *(*int32)(unsafe.Add(a, uint32(I)+12))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = nG + hK
	goto ao
dJ:
	*(*int32)(unsafe.Add(a, uint32(I))) = hI
	nD = *(*int32)(unsafe.Add(a, uint32(bw)))
	hJ = nD
	goto dK
dr:
	nI = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	dC = *(*int32)(unsafe.Add(a, uint32(nI)+16))
	hL = 0
	nJ = *(*int32)(unsafe.Add(a, uint32(dC)+8))
	hM = *(*int32)(unsafe.Add(a, uint32(nJ)+20))
	nK = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if hL < nK {
		goto dL
	}
dM:
	m.StepsLeft = b - 1
	nN = Fn3887(m, hM, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	nO = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	nP = *(*int32)(unsafe.Add(a, uint32(nO)+8))
	m.StepsLeft = b - 1
	Fn4070(m, nP, r)
	a = m.M
	b = m.StepsLeft
	goto ds
dL:
	hN = hL
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	nL = Fn3887(m, hM, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	hO = hN + 1
	nM = *(*int32)(unsafe.Add(a, uint32(dC)+4))
	if hO < nM {
		hN = hO
		goto dN
	}
	goto dM
dt:
	m.StepsLeft = b - 1
	nS = Fn2612(m, bx, 52)
	a = m.M
	b = m.StepsLeft
	dG = nS
	goto dv
dD:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dz:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dw:
	m.StepsLeft = b - 1
	nW = Fn2612(m, bz, 12)
	a = m.M
	b = m.StepsLeft
	dM = nW
	goto dy
dA:
	m.StepsLeft = b - 1
	n0 = Fn2612(m, bB, 12)
	a = m.M
	b = m.StepsLeft
	dQ = n0
	goto dC
dE:
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = dR + 1
	hT = dR
	goto dF
l:
	ob = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if ob == 1 {
		goto dO
	}
dP:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(ok)
	ol = m.G0
	aL = ol - 16
	m.G0 = aL
	bE = *(*int32)(unsafe.Add(a, uint32(hP)))
	om = *(*int32)(unsafe.Add(a, uint32(bE)+32))
	if uint32(om) <= 47 {
		goto dQ
	}
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if bF == 0 {
		goto aw
	}
	dW = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	dX = (0-dW)&7 + dW
	dY = dX + 48
	oo = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if base.B2i32(uint32(oo) < uint32(dY))|base.B2i32(uint32(dY) < uint32(dW)) != 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = dY
	if dX != 0 {
		h = dX
		goto ax
	}
aw:
	m.StepsLeft = b - 1
	op = Fn2611(m, bE, 48)
	a = m.M
	b = m.StepsLeft
	dZ = op
dR:
	if dZ != 0 {
		h = dZ
		goto ax
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
au:
	goto l
dG:
	hW = J + 4
	dU = hW
	bD = hW
	goto av
dH:
	hY = *(*int32)(unsafe.Add(a, uint32(ag)))
	if hY != 0 {
		ag = hY
		goto at
	}
	dU = ag
	bD = ag
	goto av
dI:
	*(*int32)(unsafe.Add(a, uint32(aC)+16)) = k
	*(*int32)(unsafe.Add(a, uint32(aC)+8)) = dU
	*(*int64)(unsafe.Add(a, uint32(aC))) = 0
	n5 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(aC)+20)) = n5
	*(*int32)(unsafe.Add(a, uint32(bD))) = aC
	n6 = *(*int32)(unsafe.Add(a, uint32(J)))
	h0 = *(*int32)(unsafe.Add(a, uint32(n6)))
	if h0 != 0 {
		goto dS
	}
	h1 = aC
dT:
	n8 = *(*int32)(unsafe.Add(a, uint32(J)+4))
	m.StepsLeft = b - 1
	Fn3977(m, n8, h1)
	a = m.M
	b = m.StepsLeft
	n9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	h2 = 1
	*(*int32)(unsafe.Add(a, uint32(J)+8)) = n9 + h2
	oa = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = oa + h2
	goto au
dS:
	*(*int32)(unsafe.Add(a, uint32(J))) = h0
	n7 = *(*int32)(unsafe.Add(a, uint32(bD)))
	h1 = n7
	goto dT
dO:
	oc = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	dV = *(*int32)(unsafe.Add(a, uint32(oc)+16))
	h3 = 0
	od = *(*int32)(unsafe.Add(a, uint32(dV)+8))
	h4 = *(*int32)(unsafe.Add(a, uint32(od)+20))
	oe = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if h3 < oe {
		goto dU
	}
dV:
	m.StepsLeft = b - 1
	oh = Fn3887(m, h4, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	oi = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+8))
	m.StepsLeft = b - 1
	Fn4070(m, oj, k)
	a = m.M
	b = m.StepsLeft
	goto dP
dU:
	h5 = h3
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	of = Fn3887(m, h4, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	h6 = h5 + 1
	og = *(*int32)(unsafe.Add(a, uint32(dV)+4))
	if h6 < og {
		h5 = h6
		goto dW
	}
	goto dV
ay:
	*(*int32)(unsafe.Add(a, uint32(d6))) = q
	*(*int32)(unsafe.Add(a, uint32(d6)+4)) = 0
	S = *(*int32)(unsafe.Add(a, uint32(h)+40))
	d7 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ib = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if d7 < ib {
		goto dX
	}
	oy = *(*int32)(unsafe.Add(a, uint32(h)+36))
	ic = 1
	id = ib<<(uint(ic)%32) | ic
	m.StepsLeft = b - 1
	d8 = Fn11164(m, oy, id, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	d9 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if 0 < d9 {
		goto dY
	}
	ea = d9
dZ:
	*(*int32)(unsafe.Add(a, uint32(S)+4)) = id
	*(*int32)(unsafe.Add(a, uint32(S))) = d8
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = ea + 1
	eb = d8 + ea<<3
d0:
	*(*int32)(unsafe.Add(a, uint32(eb))) = k
	ig = 0
	*(*int32)(unsafe.Add(a, uint32(eb)+4)) = ig
	ih = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if ih == ig {
		goto m
	}
	K = *(*int32)(unsafe.Add(a, uint32(ih)))
	if K == 0 {
		goto m
	}
	ii = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if ii == 0 {
		goto d1
	}
	ah = ii
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ik = *(*int32)(unsafe.Add(a, uint32(ah)+16))
	if uint32(h) < uint32(ik) {
		goto d2
	}
	if uint32(h) <= uint32(ik) {
		goto aA
	}
	im = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	if im != 0 {
		ah = im
		goto az
	}
	ec = ah
	bG = ah + 4
aB:
	m.StepsLeft = b - 1
	aD = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aD != 0 {
		goto d3
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d4:
	R = *(*int32)(unsafe.Add(a, uint32(h)+40))
	d2 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	h7 = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if d2 < h7 {
		goto d5
	}
	ou = *(*int32)(unsafe.Add(a, uint32(h)+36))
	h8 = 1
	h9 = h7<<(uint(h8)%32) | h8
	m.StepsLeft = b - 1
	d3 = Fn11164(m, ou, h9, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	d4 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	if 0 < d4 {
		goto d6
	}
	d5 = d4
d7:
	*(*int32)(unsafe.Add(a, uint32(R)+4)) = h9
	*(*int32)(unsafe.Add(a, uint32(R))) = d3
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = d5 + 1
	d6 = d3 + d5<<3
	goto ay
ax:
	oq = *(*int32)(unsafe.Add(a, uint32(c+4)))
	d0 = *(*int32)(unsafe.Add(a, uint32(c+28)))
	or = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	d1 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = d1
	*(*uint8)(unsafe.Add(a, uint32(h)+16)) = uint8(or)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(h)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = d0
	*(*int32)(unsafe.Add(a, uint32(h)+17)) = d1
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(aL)+12)) = oq
	*(*int32)(unsafe.Add(a, uint32(aL)+8)) = d0
	*(*int32)(unsafe.Add(a, uint32(h))) = 25407544
	m.StepsLeft = b - 1
	os = Fn3993(m, d0, aL+12, aL+8)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(h)+44)) = uint16(d1)
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = os
	m.G0 = aL + 16
	goto d4
dQ:
	m.StepsLeft = b - 1
	on = Fn2612(m, bE, 48)
	a = m.M
	b = m.StepsLeft
	dZ = on
	goto dR
d5:
	*(*int32)(unsafe.Add(a, uint32(R)+8)) = d2 + 1
	ot = *(*int32)(unsafe.Add(a, uint32(R)))
	d6 = ot + d2<<3
	goto ay
d6:
	ia = d4 << 3
	if ia != 0 {
		goto d8
	}
d9:
	ow = *(*int32)(unsafe.Add(a, uint32(R)+8))
	d5 = ow
	goto d7
d8:
	ov = *(*int32)(unsafe.Add(a, uint32(R)))
	base.MemoryCopy(m, d3, ov, ia)
	goto d9
dX:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = d7 + 1
	ox = *(*int32)(unsafe.Add(a, uint32(S)))
	eb = ox + d7<<3
	goto d0
dY:
	ie = d9 << 3
	if ie != 0 {
		goto ea
	}
eb:
	oA = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ea = oA
	goto dZ
ea:
	oz = *(*int32)(unsafe.Add(a, uint32(S)))
	base.MemoryCopy(m, d8, oz, ie)
	goto eb
m:
	oH = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if oH == 1 {
		goto ec
	}
ed:
	m.StepsLeft = b - 1
	oQ = Fn4100(m, c+8, l1, h)
	a = m.M
	b = m.StepsLeft
	oR = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = 2
	oS = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	*(*uint8)(unsafe.Add(a, uint32(c)+3)) = uint8(oS)
	oT = m.G0
	aM = oT - 16
	m.G0 = aM
	bH = *(*int32)(unsafe.Add(a, uint32(oR)))
	oU = *(*int32)(unsafe.Add(a, uint32(bH)+32))
	if uint32(oU) <= 47 {
		goto ee
	}
	bI = *(*int32)(unsafe.Add(a, uint32(bH)+4))
	if bI == 0 {
		goto aC
	}
	ee = *(*int32)(unsafe.Add(a, uint32(bI)+4))
	ef = (0-ee)&7 + ee
	eg = ef + 48
	oW = *(*int32)(unsafe.Add(a, uint32(bI)+8))
	if base.B2i32(uint32(oW) < uint32(eg))|base.B2i32(uint32(eg) < uint32(ee)) != 0 {
		goto aC
	}
	*(*int32)(unsafe.Add(a, uint32(bI)+4)) = eg
	if ef != 0 {
		f = ef
		goto aD
	}
aC:
	m.StepsLeft = b - 1
	oX = Fn2611(m, bH, 48)
	a = m.M
	b = m.StepsLeft
	eh = oX
ef:
	if eh != 0 {
		f = eh
		goto aD
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	goto m
d1:
	ij = K + 4
	ec = ij
	bG = ij
	goto aB
d2:
	il = *(*int32)(unsafe.Add(a, uint32(ah)))
	if il != 0 {
		ah = il
		goto az
	}
	ec = ah
	bG = ah
	goto aB
d3:
	*(*int32)(unsafe.Add(a, uint32(aD)+16)) = h
	*(*int32)(unsafe.Add(a, uint32(aD)+8)) = ec
	*(*int64)(unsafe.Add(a, uint32(aD))) = 0
	oB = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = oB
	*(*int32)(unsafe.Add(a, uint32(bG))) = aD
	oC = *(*int32)(unsafe.Add(a, uint32(K)))
	in = *(*int32)(unsafe.Add(a, uint32(oC)))
	if in != 0 {
		goto eg
	}
	io = aD
eh:
	oE = *(*int32)(unsafe.Add(a, uint32(K)+4))
	m.StepsLeft = b - 1
	Fn3977(m, oE, io)
	a = m.M
	b = m.StepsLeft
	oF = *(*int32)(unsafe.Add(a, uint32(K)+8))
	ip = 1
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = oF + ip
	oG = *(*int32)(unsafe.Add(a, uint32(K)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = oG + ip
	goto aA
eg:
	*(*int32)(unsafe.Add(a, uint32(K))) = in
	oD = *(*int32)(unsafe.Add(a, uint32(bG)))
	io = oD
	goto eh
ec:
	oI = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	ed = *(*int32)(unsafe.Add(a, uint32(oI)+16))
	iq = 0
	oJ = *(*int32)(unsafe.Add(a, uint32(ed)+8))
	ir = *(*int32)(unsafe.Add(a, uint32(oJ)+20))
	oK = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if iq < oK {
		goto ei
	}
ej:
	m.StepsLeft = b - 1
	oN = Fn3887(m, ir, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	oO = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	oP = *(*int32)(unsafe.Add(a, uint32(oO)+8))
	m.StepsLeft = b - 1
	Fn4070(m, oP, h)
	a = m.M
	b = m.StepsLeft
	goto ed
ei:
	is = iq
ek:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	oL = Fn3887(m, ir, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	it = is + 1
	oM = *(*int32)(unsafe.Add(a, uint32(ed)+4))
	if it < oM {
		is = it
		goto ek
	}
	goto ej
aE:
	*(*int32)(unsafe.Add(a, uint32(eo))) = oQ
	*(*int32)(unsafe.Add(a, uint32(eo)+4)) = 0
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	o6 = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	bJ = *(*int32)(unsafe.Add(a, uint32(o6)))
	o7 = *(*int32)(unsafe.Add(a, uint32(bJ)+32))
	if uint32(o7) <= 47 {
		goto el
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if bK == 0 {
		goto aF
	}
	ep = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	eq = (0-ep)&7 + ep
	er = eq + 48
	o9 = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if base.B2i32(uint32(o9) < uint32(er))|base.B2i32(uint32(er) < uint32(ep)) != 0 {
		goto aF
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = er
	if eq != 0 {
		x = eq
		goto aG
	}
aF:
	m.StepsLeft = b - 1
	pa = Fn2611(m, bJ, 48)
	a = m.M
	b = m.StepsLeft
	es = pa
em:
	if es != 0 {
		x = es
		goto aG
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
en:
	T = *(*int32)(unsafe.Add(a, uint32(f)+40))
	ek = *(*int32)(unsafe.Add(a, uint32(T)+8))
	iu = *(*int32)(unsafe.Add(a, uint32(T)+4))
	if ek < iu {
		goto eo
	}
	o2 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	iv = 1
	iw = iu<<(uint(iv)%32) | iv
	m.StepsLeft = b - 1
	el = Fn11164(m, o2, iw, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	em = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if 0 < em {
		goto ep
	}
	en = em
eq:
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = iw
	*(*int32)(unsafe.Add(a, uint32(T))) = el
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = en + 1
	eo = el + en<<3
	goto aE
aD:
	oY = *(*int32)(unsafe.Add(a, uint32(c+4)))
	ei = *(*int32)(unsafe.Add(a, uint32(c+28)))
	oZ = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	ej = 0
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ej
	*(*uint8)(unsafe.Add(a, uint32(f)+16)) = uint8(oZ)
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(f)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ei
	*(*int32)(unsafe.Add(a, uint32(f)+17)) = ej
	*(*int64)(unsafe.Add(a, uint32(f)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(aM)+12)) = oY
	*(*int32)(unsafe.Add(a, uint32(aM)+8)) = ei
	*(*int32)(unsafe.Add(a, uint32(f))) = 25407544
	m.StepsLeft = b - 1
	o0 = Fn3993(m, ei, aM+12, aM+8)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(f)+44)) = uint16(ej)
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = o0
	m.G0 = aM + 16
	goto en
ee:
	m.StepsLeft = b - 1
	oV = Fn2612(m, bH, 48)
	a = m.M
	b = m.StepsLeft
	eh = oV
	goto ef
eo:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = ek + 1
	o1 = *(*int32)(unsafe.Add(a, uint32(T)))
	eo = o1 + ek<<3
	goto aE
ep:
	ix = em << 3
	if ix != 0 {
		goto er
	}
es:
	o4 = *(*int32)(unsafe.Add(a, uint32(T)+8))
	en = o4
	goto eq
er:
	o3 = *(*int32)(unsafe.Add(a, uint32(T)))
	base.MemoryCopy(m, el, o3, ix)
	goto es
et:
	U = *(*int32)(unsafe.Add(a, uint32(f)+40))
	eu = *(*int32)(unsafe.Add(a, uint32(U)+8))
	iy = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if eu < iy {
		goto eu
	}
	pd = *(*int32)(unsafe.Add(a, uint32(f)+36))
	iz = 1
	iA = iy<<(uint(iz)%32) | iz
	m.StepsLeft = b - 1
	ev = Fn11164(m, pd, iA, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	ew = *(*int32)(unsafe.Add(a, uint32(U)+8))
	if 0 < ew {
		goto ev
	}
	ex = ew
ew:
	*(*int32)(unsafe.Add(a, uint32(U)+4)) = iA
	*(*int32)(unsafe.Add(a, uint32(U))) = ev
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = ex + 1
	ey = ev + ex<<3
ex:
	*(*int32)(unsafe.Add(a, uint32(ey))) = x
	iC = 0
	*(*int32)(unsafe.Add(a, uint32(ey)+4)) = iC
	iD = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if iD == iC {
		goto n
	}
	L = *(*int32)(unsafe.Add(a, uint32(iD)))
	if L == 0 {
		goto n
	}
	iE = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if iE == 0 {
		goto ey
	}
	ai = iE
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iG = *(*int32)(unsafe.Add(a, uint32(ai)+16))
	if uint32(f) < uint32(iG) {
		goto ez
	}
	if uint32(f) <= uint32(iG) {
		goto aI
	}
	iI = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	if iI != 0 {
		ai = iI
		goto aH
	}
	ez = ai
	bL = ai + 4
aJ:
	m.StepsLeft = b - 1
	aE = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aE != 0 {
		goto eA
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aG:
	pb = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	et = 0
	*(*int32)(unsafe.Add(a, uint32(x)+24)) = et
	*(*uint8)(unsafe.Add(a, uint32(x)+16)) = uint8(o5)
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(x)+36)) = pb
	*(*int32)(unsafe.Add(a, uint32(x)+17)) = et
	*(*int32)(unsafe.Add(a, uint32(x)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(x)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(x)+44)) = et
	*(*int32)(unsafe.Add(a, uint32(x))) = 25407280
	goto et
el:
	m.StepsLeft = b - 1
	o8 = Fn2612(m, bJ, 48)
	a = m.M
	b = m.StepsLeft
	es = o8
	goto em
eu:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = eu + 1
	pc = *(*int32)(unsafe.Add(a, uint32(U)))
	ey = pc + eu<<3
	goto ex
ev:
	iB = ew << 3
	if iB != 0 {
		goto eB
	}
eC:
	pf = *(*int32)(unsafe.Add(a, uint32(U)+8))
	ex = pf
	goto ew
eB:
	pe = *(*int32)(unsafe.Add(a, uint32(U)))
	base.MemoryCopy(m, ev, pe, iB)
	goto eC
n:
	pm = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if pm != 1 {
		t = f
		goto a
	}
	pn = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	eA = *(*int32)(unsafe.Add(a, uint32(pn)+16))
	iM = 0
	po = *(*int32)(unsafe.Add(a, uint32(eA)+8))
	iN = *(*int32)(unsafe.Add(a, uint32(po)+20))
	pp = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	if iM < pp {
		goto eD
	}
eE:
	m.StepsLeft = b - 1
	ps = Fn3887(m, iN, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	pt = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+8))
	m.StepsLeft = b - 1
	Fn4070(m, pu, f)
	a = m.M
	b = m.StepsLeft
	t = f
	goto a
aI:
	goto n
ey:
	iF = L + 4
	ez = iF
	bL = iF
	goto aJ
ez:
	iH = *(*int32)(unsafe.Add(a, uint32(ai)))
	if iH != 0 {
		ai = iH
		goto aH
	}
	ez = ai
	bL = ai
	goto aJ
eA:
	*(*int32)(unsafe.Add(a, uint32(aE)+16)) = f
	*(*int32)(unsafe.Add(a, uint32(aE)+8)) = ez
	*(*int64)(unsafe.Add(a, uint32(aE))) = 0
	pg = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(aE)+20)) = pg
	*(*int32)(unsafe.Add(a, uint32(bL))) = aE
	ph = *(*int32)(unsafe.Add(a, uint32(L)))
	iJ = *(*int32)(unsafe.Add(a, uint32(ph)))
	if iJ != 0 {
		goto eF
	}
	iK = aE
eG:
	pj = *(*int32)(unsafe.Add(a, uint32(L)+4))
	m.StepsLeft = b - 1
	Fn3977(m, pj, iK)
	a = m.M
	b = m.StepsLeft
	pk = *(*int32)(unsafe.Add(a, uint32(L)+8))
	iL = 1
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = pk + iL
	pl = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = pl + iL
	goto aI
eF:
	*(*int32)(unsafe.Add(a, uint32(L))) = iJ
	pi = *(*int32)(unsafe.Add(a, uint32(bL)))
	iK = pi
	goto eG
eD:
	iO = iM
eH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	pq = Fn3887(m, iN, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	iP = iO + 1
	pr = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	if iP < pr {
		iO = iP
		goto eH
	}
	goto eE
eI:
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = aF + 2
	eB = iQ
	goto bj
bh:
	iQ = aF + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+4)) = iQ
	if aF != 65534 {
		goto eI
	}
	iR = 65535
	goto bi
eJ:
	pF = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 3
	bO = *(*int32)(unsafe.Add(a, uint32(pF)))
	pG = *(*int32)(unsafe.Add(a, uint32(bO)+32))
	if uint32(pG) <= 11 {
		goto eK
	}
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if bP == 0 {
		goto aK
	}
	eI = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	eJ = (0-eI)&7 + eI
	eK = eJ + 12
	pI = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if base.B2i32(uint32(pI) < uint32(eK))|base.B2i32(uint32(eK) < uint32(eI)) != 0 {
		goto aK
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = eK
	if eJ != 0 {
		aO = eJ
		goto eL
	}
aK:
	m.StepsLeft = b - 1
	pJ = Fn2611(m, bO, 12)
	a = m.M
	b = m.StepsLeft
	eL = pJ
eM:
	if eL == 0 {
		goto eN
	}
	aO = eL
eL:
	pK = *(*int32)(unsafe.Add(a, uint32(iT)))
	eM = *(*int32)(unsafe.Add(a, uint32(iS)))
	eN = 0
	*(*int32)(unsafe.Add(a, uint32(aO)+8)) = eN
	*(*int32)(unsafe.Add(a, uint32(aO)+4)) = eM
	*(*int32)(unsafe.Add(a, uint32(aO))) = eN
	if eN < eM {
		goto eO
	}
	iU = 0
eP:
	*(*int32)(unsafe.Add(a, uint32(aO))) = iU
	iV = 0
	pM = *(*int32)(unsafe.Add(a, uint32(c)+28))
	m.StepsLeft = b - 1
	Fn4079(m, 110, aO, iV, pM)
	a = m.M
	b = m.StepsLeft
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	pO = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	bQ = *(*int32)(unsafe.Add(a, uint32(pO)))
	pP = *(*int32)(unsafe.Add(a, uint32(bQ)+32))
	if uint32(pP) <= 67 {
		goto eQ
	}
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)+4))
	if bR == 0 {
		goto aL
	}
	eO = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	eP = (0-eO)&7 + eO
	eQ = eP + 68
	pR = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if base.B2i32(uint32(pR) < uint32(eQ))|base.B2i32(uint32(eQ) < uint32(eO)) != 0 {
		goto aL
	}
	*(*int32)(unsafe.Add(a, uint32(bR)+4)) = eQ
	if eP != 0 {
		e = eP
		goto aM
	}
aL:
	m.StepsLeft = b - 1
	pS = Fn2611(m, bQ, 68)
	a = m.M
	b = m.StepsLeft
	eR = pS
eR:
	if eR != 0 {
		e = eR
		goto aM
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	pC = *(*int32)(unsafe.Add(a, uint32(iS)))
	eG = *(*int32)(unsafe.Add(a, uint32(iT)))
	pD = int32(*(*uint8)(unsafe.Add(a, uint32(c+4))))
	eH = 0
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = eH
	*(*uint8)(unsafe.Add(a, uint32(g)+16)) = uint8(pD)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(g)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = eG
	*(*int32)(unsafe.Add(a, uint32(g)+17)) = eH
	*(*int64)(unsafe.Add(a, uint32(g)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(aN)+12)) = pC
	*(*int32)(unsafe.Add(a, uint32(aN)+8)) = eG
	*(*int32)(unsafe.Add(a, uint32(g))) = 25407544
	m.StepsLeft = b - 1
	pE = Fn3993(m, eG, aN+12, aN+8)
	a = m.M
	b = m.StepsLeft
	*(*uint16)(unsafe.Add(a, uint32(g)+44)) = uint16(eH)
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = pE
	m.G0 = aN + 16
	goto eJ
bk:
	m.StepsLeft = b - 1
	pz = Fn2612(m, bM, 48)
	a = m.M
	b = m.StepsLeft
	eF = pz
	goto bl
eN:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eK:
	m.StepsLeft = b - 1
	pH = Fn2612(m, bO, 12)
	a = m.M
	b = m.StepsLeft
	eL = pH
	goto eM
eO:
	m.StepsLeft = b - 1
	pL = Fn4037(m, pK, eM)
	a = m.M
	b = m.StepsLeft
	iU = pL
	goto eP
eS:
	iX = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if iX == 0 {
		goto o
	}
	N = *(*int32)(unsafe.Add(a, uint32(iX)))
	if N == 0 {
		goto o
	}
	iY = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if iY == 0 {
		goto eT
	}
	aj = iY
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aj)+16))
	if uint32(e) < uint32(i0) {
		goto eU
	}
	if uint32(e) <= uint32(i0) {
		goto aO
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(aj)+4))
	if i2 != 0 {
		aj = i2
		goto aN
	}
	eS = aj
	bS = aj + 4
aP:
	m.StepsLeft = b - 1
	aG = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aG != 0 {
		goto eV
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	pT = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	iW = 0
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = iW
	*(*uint8)(unsafe.Add(a, uint32(e)+16)) = uint8(pN)
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = pT
	*(*int32)(unsafe.Add(a, uint32(e)+17)) = iW
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(e)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = 6
	*(*int32)(unsafe.Add(a, uint32(e))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = -1
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = iV
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = eB
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = aF
	goto eS
eQ:
	m.StepsLeft = b - 1
	pQ = Fn2612(m, bQ, 68)
	a = m.M
	b = m.StepsLeft
	eR = pQ
	goto eR
o:
	p0 = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if p0 == 1 {
		goto eW
	}
eX:
	p9 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bT = *(*int32)(unsafe.Add(a, uint32(p9)))
	qa = *(*int32)(unsafe.Add(a, uint32(bT)+32))
	if uint32(qa) <= 15 {
		goto eY
	}
	bU = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if bU == 0 {
		goto aQ
	}
	eU = *(*int32)(unsafe.Add(a, uint32(bU)+4))
	eV = (0-eU)&7 + eU
	eW = eV + 16
	qc = *(*int32)(unsafe.Add(a, uint32(bU)+8))
	if base.B2i32(uint32(qc) < uint32(eW))|base.B2i32(uint32(eW) < uint32(eU)) != 0 {
		goto aQ
	}
	*(*int32)(unsafe.Add(a, uint32(bU)+4)) = eW
	if eV != 0 {
		aP = eV
		goto eZ
	}
aQ:
	m.StepsLeft = b - 1
	qd = Fn2611(m, bT, 16)
	a = m.M
	b = m.StepsLeft
	eX = qd
e0:
	if eX == 0 {
		goto b
	}
	aP = eX
eZ:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 25409020
	ja = 0
	*(*int32)(unsafe.Add(a, uint32(aP)+12)) = ja
	qe = 366
	*(*uint16)(unsafe.Add(a, uint32(aP)+8)) = uint16(qe)
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ja
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	qg = *(*int32)(unsafe.Add(a, uint32(c)+28))
	bV = *(*int32)(unsafe.Add(a, uint32(qg)))
	qh = *(*int32)(unsafe.Add(a, uint32(bV)+32))
	if uint32(qh) <= 51 {
		goto e1
	}
	bW = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	if bW == 0 {
		goto aR
	}
	eY = *(*int32)(unsafe.Add(a, uint32(bW)+4))
	eZ = (0-eY)&7 + eY
	e0 = eZ + 52
	qj = *(*int32)(unsafe.Add(a, uint32(bW)+8))
	if base.B2i32(uint32(qj) < uint32(e0))|base.B2i32(uint32(e0) < uint32(eY)) != 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(bW)+4)) = e0
	if eZ != 0 {
		i = eZ
		goto e2
	}
aR:
	m.StepsLeft = b - 1
	qk = Fn2611(m, bV, 52)
	a = m.M
	b = m.StepsLeft
	e1 = qk
e3:
	if e1 == 0 {
		goto b
	}
	i = e1
e2:
	e2 = 0
	e3 = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = e2
	*(*uint8)(unsafe.Add(a, uint32(i)+16)) = uint8(qf)
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = e3
	*(*int32)(unsafe.Add(a, uint32(i)+17)) = e2
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = e
	*(*int64)(unsafe.Add(a, uint32(i)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 25407456
	bX = *(*int32)(unsafe.Add(a, uint32(e3)))
	ql = *(*int32)(unsafe.Add(a, uint32(bX)+32))
	if uint32(ql) <= 11 {
		goto e4
	}
	bY = *(*int32)(unsafe.Add(a, uint32(bX)+4))
	if bY == 0 {
		goto aS
	}
	e4 = *(*int32)(unsafe.Add(a, uint32(bY)+4))
	e5 = (0-e4)&7 + e4
	e6 = e5 + 12
	qn = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if base.B2i32(uint32(qn) < uint32(e6))|base.B2i32(uint32(e6) < uint32(e4)) != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(bY)+4)) = e6
	if e5 != 0 {
		y = e5
		goto e5
	}
aS:
	m.StepsLeft = b - 1
	qo = Fn2611(m, bX, 12)
	a = m.M
	b = m.StepsLeft
	e7 = qo
e6:
	if e7 == 0 {
		goto e7
	}
	y = e7
e5:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(y))) = 4294967296
	bZ = *(*int32)(unsafe.Add(a, uint32(e3)))
	qp = *(*int32)(unsafe.Add(a, uint32(bZ)+32))
	if uint32(qp) <= 11 {
		goto e8
	}
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	if b0 == 0 {
		goto aT
	}
	e8 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	e9 = (0-e8)&7 + e8
	fa = e9 + 12
	qr = *(*int32)(unsafe.Add(a, uint32(b0)+8))
	if base.B2i32(uint32(qr) < uint32(fa))|base.B2i32(uint32(fa) < uint32(e8)) != 0 {
		goto aT
	}
	*(*int32)(unsafe.Add(a, uint32(b0)+4)) = fa
	if e9 != 0 {
		jb = e9
		goto e9
	}
aT:
	m.StepsLeft = b - 1
	qs = Fn2611(m, bZ, 12)
	a = m.M
	b = m.StepsLeft
	fb = qs
fa:
	if fb == 0 {
		goto fb
	}
	jb = fb
e9:
	*(*int32)(unsafe.Add(a, uint32(y))) = jb
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(e2)
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = y
	fc = *(*int32)(unsafe.Add(a, uint32(y)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if fc < jc {
		goto fc
	}
	fd = 1
	qt = *(*int32)(unsafe.Add(a, uint32(i)+36))
	m.StepsLeft = b - 1
	Fn3979(m, y, jc<<(uint(fd)%32)|fd, qt)
	a = m.M
	b = m.StepsLeft
	jd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = jd + fd
	je = jd
fd:
	qu = *(*int32)(unsafe.Add(a, uint32(y)))
	fe = qu + je*12
	*(*int32)(unsafe.Add(a, uint32(fe))) = -1
	*(*int32)(unsafe.Add(a, uint32(fe)+8)) = aP
	*(*int32)(unsafe.Add(a, uint32(fe)+4)) = 1
	jf = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if jf == 0 {
		goto p
	}
	O = *(*int32)(unsafe.Add(a, uint32(jf)))
	if O == 0 {
		goto p
	}
	jg = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if jg == 0 {
		goto fe
	}
	ak = jg
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ji = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	if uint32(i) < uint32(ji) {
		goto ff
	}
	if uint32(i) <= uint32(ji) {
		goto aV
	}
	jk = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	if jk != 0 {
		ak = jk
		goto aU
	}
	ff = ak
	b1 = ak + 4
aW:
	m.StepsLeft = b - 1
	aH = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aH != 0 {
		goto fg
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	goto o
eT:
	iZ = N + 4
	eS = iZ
	bS = iZ
	goto aP
eU:
	i1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	if i1 != 0 {
		aj = i1
		goto aN
	}
	eS = aj
	bS = aj
	goto aP
eV:
	*(*int32)(unsafe.Add(a, uint32(aG)+16)) = e
	*(*int32)(unsafe.Add(a, uint32(aG)+8)) = eS
	*(*int64)(unsafe.Add(a, uint32(aG))) = 0
	pU = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(aG)+20)) = pU
	*(*int32)(unsafe.Add(a, uint32(bS))) = aG
	pV = *(*int32)(unsafe.Add(a, uint32(N)))
	i3 = *(*int32)(unsafe.Add(a, uint32(pV)))
	if i3 != 0 {
		goto fh
	}
	i4 = aG
fi:
	pX = *(*int32)(unsafe.Add(a, uint32(N)+4))
	m.StepsLeft = b - 1
	Fn3977(m, pX, i4)
	a = m.M
	b = m.StepsLeft
	pY = *(*int32)(unsafe.Add(a, uint32(N)+8))
	i5 = 1
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = pY + i5
	pZ = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = pZ + i5
	goto aO
fh:
	*(*int32)(unsafe.Add(a, uint32(N))) = i3
	pW = *(*int32)(unsafe.Add(a, uint32(bS)))
	i4 = pW
	goto fi
eW:
	p1 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	eT = *(*int32)(unsafe.Add(a, uint32(p1)+16))
	i6 = 0
	p2 = *(*int32)(unsafe.Add(a, uint32(eT)+8))
	i7 = *(*int32)(unsafe.Add(a, uint32(p2)+20))
	p3 = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if i6 < p3 {
		goto fj
	}
fk:
	m.StepsLeft = b - 1
	p6 = Fn3887(m, i7, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	p7 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	p8 = *(*int32)(unsafe.Add(a, uint32(p7)+8))
	m.StepsLeft = b - 1
	Fn4070(m, p8, e)
	a = m.M
	b = m.StepsLeft
	goto eX
fj:
	i8 = i6
fl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	p4 = Fn3887(m, i7, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	i9 = i8 + 1
	p5 = *(*int32)(unsafe.Add(a, uint32(eT)+4))
	if i9 < p5 {
		i8 = i9
		goto fl
	}
	goto fk
eY:
	m.StepsLeft = b - 1
	qb = Fn2612(m, bT, 16)
	a = m.M
	b = m.StepsLeft
	eX = qb
	goto e0
e1:
	m.StepsLeft = b - 1
	qi = Fn2612(m, bV, 52)
	a = m.M
	b = m.StepsLeft
	e1 = qi
	goto e3
fb:
	m.StepsLeft = b - 1
	Fn6691(m, 8398187)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e7:
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e4:
	m.StepsLeft = b - 1
	qm = Fn2612(m, bX, 12)
	a = m.M
	b = m.StepsLeft
	e7 = qm
	goto e6
e8:
	m.StepsLeft = b - 1
	qq = Fn2612(m, bZ, 12)
	a = m.M
	b = m.StepsLeft
	fb = qq
	goto fa
fc:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = fc + 1
	je = fc
	goto fd
p:
	qB = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if qB == 1 {
		goto fm
	}
fn:
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	qL = *(*int32)(unsafe.Add(a, uint32(i)+36))
	b2 = *(*int32)(unsafe.Add(a, uint32(qL)))
	qM = *(*int32)(unsafe.Add(a, uint32(b2)+32))
	if uint32(qM) <= 67 {
		goto fo
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	if b3 == 0 {
		goto aX
	}
	fh = *(*int32)(unsafe.Add(a, uint32(b3)+4))
	fi = (0-fh)&7 + fh
	fj = fi + 68
	qO = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if base.B2i32(uint32(qO) < uint32(fj))|base.B2i32(uint32(fj) < uint32(fh)) != 0 {
		goto aX
	}
	*(*int32)(unsafe.Add(a, uint32(b3)+4)) = fj
	if fi != 0 {
		j = fi
		goto aY
	}
aX:
	m.StepsLeft = b - 1
	qP = Fn2611(m, b2, 68)
	a = m.M
	b = m.StepsLeft
	fk = qP
fp:
	if fk != 0 {
		j = fk
		goto aY
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	goto p
fe:
	jh = O + 4
	ff = jh
	b1 = jh
	goto aW
ff:
	jj = *(*int32)(unsafe.Add(a, uint32(ak)))
	if jj != 0 {
		ak = jj
		goto aU
	}
	ff = ak
	b1 = ak
	goto aW
fg:
	*(*int32)(unsafe.Add(a, uint32(aH)+16)) = i
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = ff
	*(*int64)(unsafe.Add(a, uint32(aH))) = 0
	qv = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(aH)+20)) = qv
	*(*int32)(unsafe.Add(a, uint32(b1))) = aH
	qw = *(*int32)(unsafe.Add(a, uint32(O)))
	jl = *(*int32)(unsafe.Add(a, uint32(qw)))
	if jl != 0 {
		goto fq
	}
	jm = aH
fr:
	qy = *(*int32)(unsafe.Add(a, uint32(O)+4))
	m.StepsLeft = b - 1
	Fn3977(m, qy, jm)
	a = m.M
	b = m.StepsLeft
	qz = *(*int32)(unsafe.Add(a, uint32(O)+8))
	jn = 1
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = qz + jn
	qA = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = qA + jn
	goto aV
fq:
	*(*int32)(unsafe.Add(a, uint32(O))) = jl
	qx = *(*int32)(unsafe.Add(a, uint32(b1)))
	jm = qx
	goto fr
fm:
	qC = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	fg = *(*int32)(unsafe.Add(a, uint32(qC)+16))
	jo = 0
	qD = *(*int32)(unsafe.Add(a, uint32(fg)+8))
	jp = *(*int32)(unsafe.Add(a, uint32(qD)+20))
	qE = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	if jo < qE {
		goto fs
	}
ft:
	m.StepsLeft = b - 1
	qH = Fn3887(m, jp, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	qI = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	qJ = *(*int32)(unsafe.Add(a, uint32(qI)+8))
	m.StepsLeft = b - 1
	Fn4070(m, qJ, i)
	a = m.M
	b = m.StepsLeft
	goto fn
fs:
	jq = jo
fu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	qF = Fn3887(m, jp, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	jr = jq + 1
	qG = *(*int32)(unsafe.Add(a, uint32(fg)+4))
	if jr < qG {
		jq = jr
		goto fu
	}
	goto ft
fv:
	jt = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if jt == 0 {
		goto q
	}
	P = *(*int32)(unsafe.Add(a, uint32(jt)))
	if P == 0 {
		goto q
	}
	ju = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ju == 0 {
		goto fw
	}
	al = ju
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = *(*int32)(unsafe.Add(a, uint32(al)+16))
	if uint32(j) < uint32(jw) {
		goto fx
	}
	if uint32(j) <= uint32(jw) {
		goto a0
	}
	jy = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if jy != 0 {
		al = jy
		goto aZ
	}
	fl = al
	b4 = al + 4
a1:
	m.StepsLeft = b - 1
	aI = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aI != 0 {
		goto fy
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	qQ = *(*int32)(unsafe.Add(a, uint32(i)+36))
	js = 0
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = js
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(qK)
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = qQ
	*(*int32)(unsafe.Add(a, uint32(j)+17)) = js
	*(*int32)(unsafe.Add(a, uint32(j)+40)) = i
	*(*int64)(unsafe.Add(a, uint32(j)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+64)) = 4
	*(*int32)(unsafe.Add(a, uint32(j))) = 25407052
	*(*int32)(unsafe.Add(a, uint32(j)+60)) = e
	*(*int32)(unsafe.Add(a, uint32(j)+48)) = eB
	*(*int32)(unsafe.Add(a, uint32(j)+44)) = aF
	goto fv
fo:
	m.StepsLeft = b - 1
	qN = Fn2612(m, b2, 68)
	a = m.M
	b = m.StepsLeft
	fk = qN
	goto fp
q:
	qX = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if qX == 1 {
		goto fz
	}
fA:
	j2 = base.I64_extend_i32_u(j)
	V = *(*int32)(unsafe.Add(a, uint32(g)+40))
	fn = *(*int32)(unsafe.Add(a, uint32(V)+8))
	jG = *(*int32)(unsafe.Add(a, uint32(V)+4))
	if fn < jG {
		goto fB
	}
	q7 = *(*int32)(unsafe.Add(a, uint32(g)+36))
	jH = 1
	jI = jG<<(uint(jH)%32) | jH
	m.StepsLeft = b - 1
	fo = Fn11164(m, q7, jI, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	fp = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if 0 < fp {
		goto fC
	}
	fq = fp
fD:
	*(*int32)(unsafe.Add(a, uint32(V)+4)) = jI
	*(*int32)(unsafe.Add(a, uint32(V))) = fo
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = fq + 1
	*(*int64)(unsafe.Add(a, uint32(fo+fq<<3))) = j2
fE:
	ra = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+24)))
	rb = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	b5 = *(*int32)(unsafe.Add(a, uint32(rb)))
	rc = *(*int32)(unsafe.Add(a, uint32(b5)+32))
	if uint32(rc) <= 47 {
		goto fF
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	if b6 == 0 {
		goto a2
	}
	fr = *(*int32)(unsafe.Add(a, uint32(b6)+4))
	fs = (0-fr)&7 + fr
	ft = fs + 48
	re = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if base.B2i32(uint32(re) < uint32(ft))|base.B2i32(uint32(ft) < uint32(fr)) != 0 {
		goto a2
	}
	*(*int32)(unsafe.Add(a, uint32(b6)+4)) = ft
	if fs != 0 {
		z = fs
		goto a3
	}
a2:
	m.StepsLeft = b - 1
	rf = Fn2611(m, b5, 48)
	a = m.M
	b = m.StepsLeft
	fu = rf
fG:
	if fu != 0 {
		z = fu
		goto a3
	}
	m.StepsLeft = b - 1
	Fn6691(m, 8402548)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	goto q
fw:
	jv = P + 4
	fl = jv
	b4 = jv
	goto a1
fx:
	jx = *(*int32)(unsafe.Add(a, uint32(al)))
	if jx != 0 {
		al = jx
		goto aZ
	}
	fl = al
	b4 = al
	goto a1
fy:
	*(*int32)(unsafe.Add(a, uint32(aI)+16)) = j
	*(*int32)(unsafe.Add(a, uint32(aI)+8)) = fl
	*(*int64)(unsafe.Add(a, uint32(aI))) = 0
	qR = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(aI)+20)) = qR
	*(*int32)(unsafe.Add(a, uint32(b4))) = aI
	qS = *(*int32)(unsafe.Add(a, uint32(P)))
	jz = *(*int32)(unsafe.Add(a, uint32(qS)))
	if jz != 0 {
		goto fH
	}
	jA = aI
fI:
	qU = *(*int32)(unsafe.Add(a, uint32(P)+4))
	m.StepsLeft = b - 1
	Fn3977(m, qU, jA)
	a = m.M
	b = m.StepsLeft
	qV = *(*int32)(unsafe.Add(a, uint32(P)+8))
	jB = 1
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = qV + jB
	qW = *(*int32)(unsafe.Add(a, uint32(P)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = qW + jB
	goto a0
fH:
	*(*int32)(unsafe.Add(a, uint32(P))) = jz
	qT = *(*int32)(unsafe.Add(a, uint32(b4)))
	jA = qT
	goto fI
fz:
	qY = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	fm = *(*int32)(unsafe.Add(a, uint32(qY)+16))
	jC = 0
	qZ = *(*int32)(unsafe.Add(a, uint32(fm)+8))
	jD = *(*int32)(unsafe.Add(a, uint32(qZ)+20))
	q0 = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	if jC < q0 {
		goto fJ
	}
fK:
	m.StepsLeft = b - 1
	q3 = Fn3887(m, jD, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	q4 = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	q5 = *(*int32)(unsafe.Add(a, uint32(q4)+8))
	m.StepsLeft = b - 1
	Fn4070(m, q5, j)
	a = m.M
	b = m.StepsLeft
	goto fA
fJ:
	jE = jC
fL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	q1 = Fn3887(m, jD, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	jF = jE + 1
	q2 = *(*int32)(unsafe.Add(a, uint32(fm)+4))
	if jF < q2 {
		jE = jF
		goto fL
	}
	goto fK
fB:
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = fn + 1
	q6 = *(*int32)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(q6+fn<<3))) = j2
	goto fE
fC:
	jJ = fp << 3
	if jJ != 0 {
		goto fM
	}
fN:
	q9 = *(*int32)(unsafe.Add(a, uint32(V)+8))
	fq = q9
	goto fD
fM:
	q8 = *(*int32)(unsafe.Add(a, uint32(V)))
	base.MemoryCopy(m, fo, q8, jJ)
	goto fN
fO:
	j3 = base.I64_extend_i32_u(z)
	W = *(*int32)(unsafe.Add(a, uint32(g)+40))
	fw = *(*int32)(unsafe.Add(a, uint32(W)+8))
	jK = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if fw < jK {
		goto fP
	}
	ri = *(*int32)(unsafe.Add(a, uint32(g)+36))
	jL = 1
	jM = jK<<(uint(jL)%32) | jL
	m.StepsLeft = b - 1
	fx = Fn11164(m, ri, jM, 3, 536870911)
	a = m.M
	b = m.StepsLeft
	fy = *(*int32)(unsafe.Add(a, uint32(W)+8))
	if 0 < fy {
		goto fQ
	}
	fz = fy
fR:
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = jM
	*(*int32)(unsafe.Add(a, uint32(W))) = fx
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = fz + 1
	*(*int64)(unsafe.Add(a, uint32(fx+fz<<3))) = j3
fS:
	jO = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	if jO == 0 {
		goto r
	}
	Q = *(*int32)(unsafe.Add(a, uint32(jO)))
	if Q == 0 {
		goto r
	}
	jP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if jP == 0 {
		goto fT
	}
	am = jP
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jR = *(*int32)(unsafe.Add(a, uint32(am)+16))
	if uint32(g) < uint32(jR) {
		goto fU
	}
	if uint32(g) <= uint32(jR) {
		goto a5
	}
	jT = *(*int32)(unsafe.Add(a, uint32(am)+4))
	if jT != 0 {
		am = jT
		goto a4
	}
	fA = am
	b7 = am + 4
a6:
	m.StepsLeft = b - 1
	aJ = Fn1061(m, 24)
	a = m.M
	b = m.StepsLeft
	if aJ != 0 {
		goto fV
	}
	m.StepsLeft = b - 1
	Fn10870(m, 24)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	rg = *(*int32)(unsafe.Add(a, uint32(l2)+36))
	fv = 0
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = fv
	*(*uint8)(unsafe.Add(a, uint32(z)+16)) = uint8(ra)
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = -1
	*(*int64)(unsafe.Add(a, uint32(z)+4)) = -8589934592
	*(*int32)(unsafe.Add(a, uint32(z)+36)) = rg
	*(*int32)(unsafe.Add(a, uint32(z)+17)) = fv
	*(*int32)(unsafe.Add(a, uint32(z)+40)) = l2
	*(*int64)(unsafe.Add(a, uint32(z)+28)) = 0
	*(*int32)(unsafe.Add(a, uint32(z)+44)) = fv
	*(*int32)(unsafe.Add(a, uint32(z))) = 25407280
	goto fO
fF:
	m.StepsLeft = b - 1
	rd = Fn2612(m, b5, 48)
	a = m.M
	b = m.StepsLeft
	fu = rd
	goto fG
fP:
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = fw + 1
	rh = *(*int32)(unsafe.Add(a, uint32(W)))
	*(*int64)(unsafe.Add(a, uint32(rh+fw<<3))) = j3
	goto fS
fQ:
	jN = fy << 3
	if jN != 0 {
		goto fW
	}
fX:
	rk = *(*int32)(unsafe.Add(a, uint32(W)+8))
	fz = rk
	goto fR
fW:
	rj = *(*int32)(unsafe.Add(a, uint32(W)))
	base.MemoryCopy(m, fx, rj, jN)
	goto fX
r:
	rr = int32(*(*uint8)(unsafe.Add(a, _consts[6])))
	if rr != 1 {
		t = g
		goto a
	}
	rs = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	fB = *(*int32)(unsafe.Add(a, uint32(rs)+16))
	jX = 0
	rt = *(*int32)(unsafe.Add(a, uint32(fB)+8))
	jY = *(*int32)(unsafe.Add(a, uint32(rt)+20))
	ru = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	if jX < ru {
		goto fY
	}
a7:
	m.StepsLeft = b - 1
	rx = Fn3887(m, jY, 8629143, 2)
	a = m.M
	b = m.StepsLeft
	ry = *(*int32)(unsafe.Add(a, uint32(l1)+1076))
	rz = *(*int32)(unsafe.Add(a, uint32(ry)+8))
	m.StepsLeft = b - 1
	Fn4070(m, rz, g)
	a = m.M
	b = m.StepsLeft
	t = g
	goto a
a5:
	goto r
fT:
	jQ = Q + 4
	fA = jQ
	b7 = jQ
	goto a6
fU:
	jS = *(*int32)(unsafe.Add(a, uint32(am)))
	if jS != 0 {
		am = jS
		goto a4
	}
	fA = am
	b7 = am
	goto a6
fV:
	*(*int32)(unsafe.Add(a, uint32(aJ)+16)) = g
	*(*int32)(unsafe.Add(a, uint32(aJ)+8)) = fA
	*(*int64)(unsafe.Add(a, uint32(aJ))) = 0
	rl = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(aJ)+20)) = rl
	*(*int32)(unsafe.Add(a, uint32(b7))) = aJ
	rm = *(*int32)(unsafe.Add(a, uint32(Q)))
	jU = *(*int32)(unsafe.Add(a, uint32(rm)))
	if jU != 0 {
		goto fZ
	}
	jV = aJ
f0:
	ro = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	m.StepsLeft = b - 1
	Fn3977(m, ro, jV)
	a = m.M
	b = m.StepsLeft
	rp = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	jW = 1
	*(*int32)(unsafe.Add(a, uint32(Q)+8)) = rp + jW
	rq = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = rq + jW
	goto a5
fZ:
	*(*int32)(unsafe.Add(a, uint32(Q))) = jU
	rn = *(*int32)(unsafe.Add(a, uint32(b7)))
	jV = rn
	goto f0
fY:
	jZ = jX
f1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	rv = Fn3887(m, jY, 8629912, 2)
	a = m.M
	b = m.StepsLeft
	j0 = jZ + 1
	rw = *(*int32)(unsafe.Add(a, uint32(fB)+4))
	if j0 < rw {
		jZ = j0
		goto f1
	}
	goto a7
	goto a7
}
func Fn5652(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var gr, c, bD, gs, gt, bE, bF, gu, z, gv, gw, gx, gy, gz, gA, A int32
	var bG, B, bH, bI, bJ, bK, T, ai, bL, i, aj, gB, gC, gD, gE, bM int32
	var gF, gG, gH, gI, gJ, bN, gK, bO, bP, bQ, gL, gM, bR, gN, bS, bT int32
	var ak, al, gO, q, gP, bU, am, bV, bW, bX, an, gQ, gR, bY, gS, gT int32
	var bZ, gU, gV, gW, gX, b0, ao, gY, gZ, g0, b1, g1, C, g2, g3, g4 int32
	var g5, b2, g6, b3, b4, g7, g8, g9, b5, ha, b6, hb, hc, hd, b7, ap int32
	var aq, b8, b9, ca, cb, ar, as, cc, cd, U, he, ce, at, cf, l, V int32
	var hf, cg, hg, hh, hi, hj, hk, ch, hl, ci, cj, ck, hm, hn, cl, ho int32
	var cm, cn, au, av, hp, r, hq, co, aw, cp, cq, cr, ax, hr, hs, cs int32
	var ht, hu, ct, hv, hw, hx, hy, cu, ay, hz, hA, hB, cv, hC, D, hD int32
	var hE, hF, hG, cw, hH, cx, hI, cy, hJ, hK, hL, cz, hM, cA, hN, cB int32
	var cC, hO, cD, hP, W, hQ, n, X, hR, cE, hS, hT, hU, hV, hW, hX int32
	var az, aA, hY, d, aB, cF, hZ, h0, y, cG, h1, h2, h3, h4, h5, cH int32
	var cI, cJ, h6, h7, h8, h9, e, aC, aD, ia, ib, ic, cK, cL, cM, cN int32
	var cO, cP, cQ, g, cR, id, ie, ig, aE, cS, cT, ih, ii, ij, ik, il int32
	var im, in, Y, h, cU, R, io, ip, cV, aF, cW, aG, cX, cY, iq, ir int32
	var is, it, iu, cZ, aH, c0, iv, c1, c2, c3, iw, ix, c4, iy, c5, c6 int32
	var aI, aJ, iz, s, iA, c7, aK, c8, c9, da, aL, iB, iC, db, iD, iE int32
	var dc, iF, iG, iH, iI, dd, aM, iJ, iK, iL, de, iM, iN, iO, df, dg int32
	var dh, di, S, aN, iP, dj, iQ, iR, dk, dl, iS, E, iT, iU, iV, iW int32
	var iX, iY, F, dm, t, dn, do, dp, aO, dq, dr, j, aP, iZ, i0, i1 int32
	var i2, ds, i3, i4, i5, i6, i7, dt, i8, du, dv, dw, i9, ja, dx, jb int32
	var dy, dz, aQ, aR, jc, u, jd, dA, aS, dB, dC, dD, aT, je, jf, dE int32
	var jg, jh, dF, ji, jj, jk, jl, dG, aU, jm, jn, jo, dH, jp, G, jq int32
	var jr, js, jt, dI, ju, dJ, dK, jv, jw, jx, dL, jy, dM, jz, dN, jA int32
	var dO, aV, dP, aW, dQ, dR, aX, dS, dT, aY, dU, jB, dV, dW, o, Z int32
	var jC, dX, jD, jE, jF, jG, jH, dY, jI, dZ, d0, d1, jJ, jK, d2, jL int32
	var d3, d4, aZ, a0, jM, v, jN, d5, a1, d6, d7, d8, a2, jO, jP, d9 int32
	var jQ, jR, ea, jS, jT, jU, jV, eb, a3, jW, jX, jY, ec, jZ, H, j0 int32
	var j1, j2, j3, ed, j4, ee, j5, ef, j6, j7, j8, eg, j9, eh, ka, f int32
	var ei, ej, ek, el, aa, a4, em, k, a5, kb, kc, kd, ke, en, kf, kg int32
	var kh, ki, kj, eo, kk, ep, eq, er, kl, km, es, kn, et, eu, a6, a7 int32
	var ko, w, kp, ev, a8, ew, ex, ey, a9, kq, kr, ez, ks, kt, eA, ku int32
	var kv, kw, kx, eB, ba, ky, kz, kA, eC, kB, I, kC, kD, kE, kF, eD int32
	var kG, eE, eF, kH, kI, kJ, eG, kK, eH, kL, kM, eI, eJ, bb, bc, eK int32
	var eL, eM, eN, bd, be, eO, eP, ab, kN, eQ, bf, eR, p, ac, kO, eS int32
	var kP, kQ, kR, kS, kT, eT, kU, eU, eV, eW, kV, kW, eX, kX, eY, eZ int32
	var bg, bh, kY, x, kZ, e0, bi, e1, e2, e3, bj, k0, k1, e4, k2, k3 int32
	var e5, k4, k5, k6, k7, e6, bk, k8, k9, la, e7, lb, J, lc, ld, le int32
	var lf, e8, lg, e9, lh, fa, li, lj, lk, fb, ll, fc, lm, fd, bl, ln int32
	var fe, ff, fg, fh, fi, ad, fj, fk, bm, fl, fm, fn, fo, bn, fp, bo int32
	var fq, bp, bq, fr, lo, fs, lp, ft, fu, lq, lr, fv, fw, ls, br, fx int32
	var fy, lt, fz, fA, fB, fC, fD, ae, fE, fF, fG, fH, fI, bs, fJ, bt int32
	var fK, bu, bv, fL, lu, fM, N, K, O, P, Q, fN, lv, fO, af, fP int32
	var lw, bw, fQ, lx, fR, fS, fT, ly, bx, fU, lz, fV, fW, lA, lB, lC int32
	var lD, lE, lF, L int32
	var lG, fX, fY, fZ, f0, f1, lH, lI, f2, by, f3, f4, lJ, lK, ag, f5 int64
	var bz, lL, bA, lM, lN, f6, f7, lO, f8, f9, ga, gb, gc, gd, bB, ge int64
	var gf, gg, lP, gh, gi, gj, gk, gl, lQ, lR, gm, bC, gn, gp, lS, ah int64
	var lT, gq int64
	_, _, _, _, _, _, _, _ = gY, hz, iJ, iN, jm, jW, ky, k8
	gr = m.G0
	c = gr - 32
	m.G0 = c
	bD = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if bD != 0 {
		goto O
	}
	bE = 0
P:
	bF = -2
	gu = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	z = -1640531527
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	gw = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	gx = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	gy = *(*int32)(unsafe.Add(a, uint32(l2)))
	gz = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	gA = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	A = 5
	bG = (gu*z ^ base.I32_rotl((base.I32_rotl((gv^base.I32_rotl((gw^base.I32_rotl((gx^base.I32_rotl((gy^base.I32_rotl((gz^base.I32_rotl(gA, A))*z, A))*z, A))*z, A))*z, A))*z, A)^bE)*z, A)) * -480352335
	if uint32(bG) <= 1 {
		goto Q
	}
	B = bG & bF
R:
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if bH == 0 {
		cC = B
		goto w
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	bJ = int32(uint32(B) >> (uint(bI) % 32))
	bK = 2
	T = bH + bJ<<(uint(bK)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = T
	ai = T + int32(1)<<(uint(32-bI)%32)<<(uint(bK)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = ai
	bL = *(*int32)(unsafe.Add(a, uint32(T)))
	if bL == 0 {
		goto S
	}
	if bL&-2 != B {
		goto a
	}
	i = *(*int32)(unsafe.Add(a, uint32(ai)))
	if i == 0 {
		goto n
	}
	aj = i & -1048576
	gB = *(*int32)(unsafe.Add(a, uint32(aj)))
	if gB != 0 {
		goto n
	}
	gC = *(*int32)(unsafe.Add(a, uint32(aj)+32))
	gD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gC)+8))))
	if gD != 0 {
		goto T
	}
	bN = aj - -64
	gK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bN+int32(uint32(i)>>6)&16380-256)))))
	bO = int32(uint32(i) >> 3)
	if int32(uint32(gK)>>(uint(bO)%32))&1 != 0 {
		goto n
	}
	bP = 1
	bQ = bO&131071 + bP
	gL = 0
	gM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bN+int32(uint32(bQ)>>3)&32764-256)))))
	if int32(uint32(gM)>>(uint(bQ)%32))&bP == gL {
		goto n
	}
	bR = 7
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	bS = *(*int32)(unsafe.Add(a, uint32(gN<<2)+uint32(_consts[1])))
	if uint32(bR) <= uint32(bS) {
		goto U
	}
	bT = bS
V:
	ak = i | bT
	al = 0
	gO = m.G0
	q = gO - 16
	m.G0 = q
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(al)
	*(*uint8)(unsafe.Add(a, uint32(q)+8)) = uint8(al)
	gP = m.G1
	bU = *(*int32)(unsafe.Add(a, uint32(gP+172)))
	if bU != 0 {
		goto W
	}
	bX = al
X:
	an = ak & -1048576
	gQ = *(*int32)(unsafe.Add(a, uint32(an)))
	if gQ == 0 {
		goto Y
	}
	gR = *(*int32)(unsafe.Add(a, uint32(ak&-8-8)))
	bY = gR & -4
Z:
	gS = *(*int32)(unsafe.Add(a, uint32(bY)))
	gT = *(*int32)(unsafe.Add(a, uint32(gS)+12))
	if gT != 1 {
		goto aa
	}
	b0 = bX
ab:
	if b0 == 0 {
		goto x
	}
	ao = *(*int32)(unsafe.Add(a, uint32(q)+8))
	if ao == 0 {
		goto x
	}
	gY = 8
	gZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)+8))))
	g0 = gZ - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ao)+8)), uint32(g0))
x:
	m.G0 = q + 16
n:
	g1 = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	C = *(*int32)(unsafe.Add(a, uint32(ai)))
	g2 = *(*int32)(unsafe.Add(a, uint32(C+32)))
	if g1 != g2 {
		goto a
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	g4 = *(*int32)(unsafe.Add(a, uint32(C+40)))
	if g3 != g4 {
		goto a
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	fX = *(*int64)(unsafe.Add(a, uint32(C - -64)))
	if fX&-4294967296 == -498216206336 {
		goto ac
	}
	b2 = 0
ad:
	if g5 != b2 {
		goto a
	}
	g6 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	fY = *(*int64)(unsafe.Add(a, uint32(C+72)))
	b3 = base.I32_wrap_i64(fY)
	fZ = fY & -4294967296
	if fZ != -523986010112 {
		goto ae
	}
	b4 = 0
af:
	if g6 != b4 {
		goto a
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	g8 = *(*int32)(unsafe.Add(a, uint32(C+16)))
	if g7 != g8 {
		goto a
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	f0 = *(*int64)(unsafe.Add(a, uint32(C+48)))
	if f0&-4294967296 != -532575944704 {
		goto ag
	}
	b5 = 0
ah:
	if g9 != b5 {
		goto a
	}
	ha = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	f1 = *(*int64)(unsafe.Add(a, uint32(C+56)))
	if f1&-4294967296 != -532575944704 {
		goto ai
	}
	b6 = 0
aj:
	if ha != b6 {
		goto a
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	if hb != (base.B2i32(fZ == -523986010112)|b3)&1 {
		goto a
	}
	lH = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ag = lH
y:
	cD = l1 + 112
	hP = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	f5 = *(*int64)(unsafe.Add(a, uint32(hP)+4048))
	W = base.I32_wrap_i64(ag)
	if W == 0 {
		az = cD
		aA = B
		bz = f5
		goto u
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ag)>>32)))))
	if uint32(hQ) < 2 {
		az = cD
		aA = B
		bz = f5
		goto u
	}
	n = *(*int32)(unsafe.Add(a, uint32(W)))
	if n == 0 {
		goto g
	}
	X = n & -1048576
	hR = *(*int32)(unsafe.Add(a, uint32(X)))
	if hR != 0 {
		goto g
	}
	cE = *(*int32)(unsafe.Add(a, uint32(X)+32))
	hS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cE)+8))))
	if hS == 0 {
		goto ak
	}
	hT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(X+int32(uint32(n)>>6)&16380-192)))))
	if int32(uint32(hT)>>(uint(int32(uint32(n)>>3))%32))&1 != 0 {
		goto g
	}
	hU = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	hW = *(*int32)(unsafe.Add(a, uint32(hV<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, hU, n, hW)
	a = m.M
	b = m.StepsLeft
	hX = *(*int32)(unsafe.Add(a, uint32(W)))
	L = hX
h:
	m.G0 = c + 32
	m.StepsLeft = b
	return L
al:
	S = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(df))) = dg
	aN = 0
	if S == aN {
		L = aN
		goto h
	}
	iP = *(*int32)(unsafe.Add(a, uint32(az)))
	lO = *(*int64)(unsafe.Add(a, uint32(iP)+4048))
	if bz == lO {
		f = aA
		goto i
	}
	dj = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if dj != 0 {
		goto am
	}
	dk = 0
an:
	dl = -2
	iS = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	E = -1640531527
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	iU = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	iV = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	iW = *(*int32)(unsafe.Add(a, uint32(l2)))
	iX = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	iY = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	F = 5
	dm = (iS*E ^ base.I32_rotl((base.I32_rotl((iT^base.I32_rotl((iU^base.I32_rotl((iV^base.I32_rotl((iW^base.I32_rotl((iX^base.I32_rotl(iY, F))*E, F))*E, F))*E, F))*E, F))*E, F)^dk)*E, F)) * -480352335
	if uint32(dm) <= 1 {
		goto ao
	}
	t = dm & dl
ap:
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if dn == 0 {
		f = t
		goto i
	}
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	dp = int32(uint32(t) >> (uint(do) % 32))
	aO = dn + dp<<2
	dq = *(*int32)(unsafe.Add(a, uint32(aO)))
	if dq == 0 {
		f = t
		goto i
	}
	if dq&-2 != t {
		goto e
	}
	dr = aO + int32(1)<<(uint(32-do)%32)<<2
	j = *(*int32)(unsafe.Add(a, uint32(dr)))
	if j == 0 {
		goto o
	}
	aP = j & -1048576
	iZ = *(*int32)(unsafe.Add(a, uint32(aP)))
	if iZ != 0 {
		goto o
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(aP)+32))
	i1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(i0)+8))))
	if i1 != 0 {
		goto aq
	}
	dt = aP - -64
	i8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dt+int32(uint32(j)>>6)&16380-256)))))
	du = int32(uint32(j) >> 3)
	if int32(uint32(i8)>>(uint(du)%32))&1 != 0 {
		goto o
	}
	dv = 1
	dw = du&131071 + dv
	i9 = 0
	ja = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dt+int32(uint32(dw)>>3)&32764-256)))))
	if int32(uint32(ja)>>(uint(dw)%32))&dv == i9 {
		goto o
	}
	dx = 7
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	dy = *(*int32)(unsafe.Add(a, uint32(jb<<2)+uint32(_consts[1])))
	if uint32(dx) <= uint32(dy) {
		goto ar
	}
	dz = dy
as:
	aQ = j | dz
	aR = 0
	jc = m.G0
	u = jc - 16
	m.G0 = u
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(aR)
	*(*uint8)(unsafe.Add(a, uint32(u)+8)) = uint8(aR)
	jd = m.G1
	dA = *(*int32)(unsafe.Add(a, uint32(jd+172)))
	if dA != 0 {
		goto at
	}
	dD = aR
au:
	aT = aQ & -1048576
	je = *(*int32)(unsafe.Add(a, uint32(aT)))
	if je == 0 {
		goto av
	}
	jf = *(*int32)(unsafe.Add(a, uint32(aQ&-8-8)))
	dE = jf & -4
aw:
	jg = *(*int32)(unsafe.Add(a, uint32(dE)))
	jh = *(*int32)(unsafe.Add(a, uint32(jg)+12))
	if jh != 1 {
		goto ax
	}
	dG = dD
ay:
	if dG == 0 {
		goto z
	}
	aU = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aU == 0 {
		goto z
	}
	jm = 8
	jn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aU)+8))))
	jo = jn - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aU)+8)), uint32(jo))
z:
	m.G0 = u + 16
o:
	jp = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	G = *(*int32)(unsafe.Add(a, uint32(dr)))
	jq = *(*int32)(unsafe.Add(a, uint32(G+32)))
	if jp != jq {
		goto e
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	js = *(*int32)(unsafe.Add(a, uint32(G+40)))
	if jr != js {
		goto e
	}
	jt = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	f8 = *(*int64)(unsafe.Add(a, uint32(G - -64)))
	if f8&-4294967296 == -498216206336 {
		goto az
	}
	dI = 0
aA:
	if jt != dI {
		goto e
	}
	ju = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	f9 = *(*int64)(unsafe.Add(a, uint32(G+72)))
	dJ = base.I32_wrap_i64(f9)
	ga = f9 & -4294967296
	if ga != -523986010112 {
		goto aB
	}
	dK = 0
aC:
	if ju != dK {
		goto e
	}
	jv = *(*int32)(unsafe.Add(a, uint32(l2)))
	jw = *(*int32)(unsafe.Add(a, uint32(G+16)))
	if jv != jw {
		goto e
	}
	jx = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	gb = *(*int64)(unsafe.Add(a, uint32(G+48)))
	if gb&-4294967296 != -532575944704 {
		goto aD
	}
	dL = 0
aE:
	if jx != dL {
		goto e
	}
	jy = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	gc = *(*int64)(unsafe.Add(a, uint32(G+56)))
	if gc&-4294967296 != -532575944704 {
		goto aF
	}
	dM = 0
aG:
	if jy != dM {
		goto e
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	if jz == (base.B2i32(ga == -523986010112)|dJ)&1 {
		f = t
		goto i
	}
e:
	dN = -1
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	dO = 0
	aV = 1
	dP = dp
	aW = aO
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dO != 0 {
		aX = 1
		goto A
	}
	dQ = 1
	dR = *(*int32)(unsafe.Add(a, uint32(aW)))
	if dR == dQ {
		aX = dQ
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(aW))) = dR | 1
	aX = 0
A:
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dT = (aV + dP) & int32(int64(dN<<(uint(32-jA)%32))^int64(dN))
	aY = dS + dT<<2
	dU = *(*int32)(unsafe.Add(a, uint32(aY)))
	if dU == 0 {
		f = t
		goto i
	}
	if dU&-2 != t {
		goto f
	}
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if dS != 0 {
		goto aI
	}
	dV = 0
aJ:
	dW = aY + dV<<2
	o = *(*int32)(unsafe.Add(a, uint32(dW)))
	if o == 0 {
		goto j
	}
	Z = o & -1048576
	jC = *(*int32)(unsafe.Add(a, uint32(Z)))
	if jC != 0 {
		goto j
	}
	dX = *(*int32)(unsafe.Add(a, uint32(Z)+32))
	jD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dX)+8))))
	if jD != 0 {
		goto aK
	}
	dY = Z - -64
	jI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dY+int32(uint32(o)>>6)&16380-256)))))
	dZ = int32(uint32(o) >> 3)
	if int32(uint32(jI)>>(uint(dZ)%32))&1 != 0 {
		goto j
	}
	d0 = 1
	d1 = dZ&131071 + d0
	jJ = 0
	jK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dY+int32(uint32(d1)>>3)&32764-256)))))
	if int32(uint32(jK)>>(uint(d1)%32))&d0 == jJ {
		goto j
	}
	d2 = 7
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	d3 = *(*int32)(unsafe.Add(a, uint32(jL<<2)+uint32(_consts[1])))
	if uint32(d2) <= uint32(d3) {
		goto aL
	}
	d4 = d3
aM:
	aZ = o | d4
	a0 = 0
	jM = m.G0
	v = jM - 16
	m.G0 = v
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(a0)
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(a0)
	jN = m.G1
	d5 = *(*int32)(unsafe.Add(a, uint32(jN+172)))
	if d5 != 0 {
		goto aN
	}
	d8 = a0
aO:
	a2 = aZ & -1048576
	jO = *(*int32)(unsafe.Add(a, uint32(a2)))
	if jO == 0 {
		goto aP
	}
	jP = *(*int32)(unsafe.Add(a, uint32(aZ&-8-8)))
	d9 = jP & -4
aQ:
	jQ = *(*int32)(unsafe.Add(a, uint32(d9)))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ)+12))
	if jR != 1 {
		goto aR
	}
	eb = d8
aS:
	if eb == 0 {
		goto B
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if a3 == 0 {
		goto B
	}
	jW = 8
	jX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3)+8))))
	jY = jX - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a3)+8)), uint32(jY))
B:
	m.G0 = v + 16
j:
	jZ = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	H = *(*int32)(unsafe.Add(a, uint32(dW)))
	j0 = *(*int32)(unsafe.Add(a, uint32(H+32)))
	if jZ != j0 {
		goto f
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	j2 = *(*int32)(unsafe.Add(a, uint32(H+40)))
	if j1 != j2 {
		goto f
	}
	j3 = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	gd = *(*int64)(unsafe.Add(a, uint32(H - -64)))
	if gd&-4294967296 == -498216206336 {
		goto aT
	}
	ed = 0
aU:
	if j3 != ed {
		goto f
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bB = *(*int64)(unsafe.Add(a, uint32(H+72)))
	ee = base.I32_wrap_i64(bB)
	j5 = base.B2i32(bB&-4294967296 == -523986010112)
	if bB&-4294967296 == -523986010112 {
		goto aV
	}
	ef = ee & -2
aW:
	if j4 != ef {
		goto f
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(l2)))
	j7 = *(*int32)(unsafe.Add(a, uint32(H+16)))
	if j6 != j7 {
		goto f
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	ge = *(*int64)(unsafe.Add(a, uint32(H+48)))
	if ge&-4294967296 != -532575944704 {
		goto aX
	}
	eg = 0
aY:
	if j8 != eg {
		goto f
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	gf = *(*int64)(unsafe.Add(a, uint32(H+56)))
	if gf&-4294967296 != -532575944704 {
		goto aZ
	}
	eh = 0
a0:
	if j9 != eh {
		goto f
	}
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	if ka == (ee|j5)&1 {
		f = t
		goto i
	}
f:
	dO = aX
	aV = aV + 1
	dP = dT
	aW = aY
	goto aH
C:
	*(*int32)(unsafe.Add(a, uint32(di))) = dh
	L = 0
	goto h
D:
	*(*int64)(unsafe.Add(a, uint32(e+72))) = f7
	m.StepsLeft = b - 1
	iO = Fn6844(m, l1, c+cP, 1)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if iO != 0 {
		goto al
	}
	dh = dg
	di = df
	goto C
a1:
	iN = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(aH)+4)), base.Ui32(int32(1))))
	f7 = base.I64_extend_i32_u(aH | cZ)
	goto D
g:
	iM = *(*int32)(unsafe.Add(a, uint32(W)))
	L = iM
	goto h
ak:
	c0 = X - -64
	iv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c0+int32(uint32(n)>>6)&16380-256)))))
	c1 = int32(uint32(n) >> 3)
	if int32(uint32(iv)>>(uint(c1)%32))&1 != 0 {
		goto g
	}
	c2 = 1
	c3 = c1&131071 + c2
	iw = 0
	ix = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c0+int32(uint32(c3)>>3)&32764-256)))))
	if int32(uint32(ix)>>(uint(c3)%32))&c2 == iw {
		goto g
	}
	c4 = 7
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	c5 = *(*int32)(unsafe.Add(a, uint32(iy<<2)+uint32(_consts[1])))
	if uint32(c4) <= uint32(c5) {
		goto a2
	}
	c6 = c5
a3:
	aI = n | c6
	aJ = 0
	iz = m.G0
	s = iz - 16
	m.G0 = s
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(aJ)
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(aJ)
	iA = m.G1
	c7 = *(*int32)(unsafe.Add(a, uint32(iA+172)))
	if c7 != 0 {
		goto a4
	}
	da = aJ
a5:
	aL = aI & -1048576
	iB = *(*int32)(unsafe.Add(a, uint32(aL)))
	if iB == 0 {
		goto a6
	}
	iC = *(*int32)(unsafe.Add(a, uint32(aI&-8-8)))
	db = iC & -4
a7:
	iD = *(*int32)(unsafe.Add(a, uint32(db)))
	iE = *(*int32)(unsafe.Add(a, uint32(iD)+12))
	if iE != 1 {
		goto a8
	}
	dd = da
a9:
	if dd == 0 {
		goto E
	}
	aM = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if aM == 0 {
		goto E
	}
	iJ = 8
	iK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM)+8))))
	iL = iK - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aM)+8)), uint32(iL))
E:
	m.G0 = s + 16
	goto g
u:
	hY = m.G0
	d = hY - 48
	m.G0 = d
	aB = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	cF = *(*int32)(unsafe.Add(a, uint32(aB)+72))
	hZ = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + 36
	h0 = 1
	*(*uint8)(unsafe.Add(a, uint32(aB)+736)) = uint8(h0)
	y = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = y
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = hZ
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = cF
	cG = *(*int32)(unsafe.Add(a, uint32(cF+56)))
	h1 = *(*int32)(unsafe.Add(a, uint32(cG)+504))
	if h1 == 0 {
		goto ba
	}
	cH = cG
bb:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = y
	cI = *(*int32)(unsafe.Add(a, uint32(cH)+508))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = cI
	cJ = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 24
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cJ
	if cI == 0 {
		goto bc
	}
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 0
	h6 = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+16)) = uint8(h6)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = 1
	m.StepsLeft = b - 1
	h7 = Fn6850(m, l1, 25488168, d+32, d+8)
	a = m.M
	b = m.StepsLeft
	h8 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	h9 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	e = h7
	aC = h9
	aD = h8
F:
	*(*int32)(unsafe.Add(a, uint32(aD))) = aC
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(aB)+736)) = uint8(ia)
	ib = *(*int32)(unsafe.Add(a, uint32(d)+36))
	ic = *(*int32)(unsafe.Add(a, uint32(d)+40))
	*(*int32)(unsafe.Add(a, uint32(ib))) = ic
	m.G0 = d + 48
	cK = l1 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cK
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = e
	cL = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = cL
	if e == 0 {
		dh = cL
		di = cK
		goto C
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cM != 0 {
		goto bd
	}
be:
	cN = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	if cN != 0 {
		goto bf
	}
bg:
	cO = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	if cO != 0 {
		goto bh
	}
bi:
	cP = 16
	cQ = *(*int32)(unsafe.Add(a, uint32(l2)))
	*(*int64)(unsafe.Add(a, uint32(e+cP))) = base.I64_extend_i32_u(cQ) | -489626271744
	g = *(*int32)(unsafe.Add(a, uint32(cQ&-1048576)))
	if g == 0 {
		goto p
	}
	cR = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if cR != e {
		goto bj
	}
	id = *(*int32)(unsafe.Add(a, uint32(g)+192))
	switch id {
	case 0:
		goto bk
	case 1:
		goto bl
	default:
	}
bj:
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if ih != 1 {
		goto p
	}
	ii = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if ii != 0 {
		goto p
	}
	if cR != 0 {
		goto bm
	}
bn:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = e
	ik = *(*int32)(unsafe.Add(a, uint32(g)+172))
	il = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(ik) < uint32(il) {
		goto p
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
p:
	lL = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+4)))
	bA = -541165879296
	*(*int64)(unsafe.Add(a, uint32(e+24))) = lL | bA
	lM = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+8)))
	*(*int64)(unsafe.Add(a, uint32(e+32))) = lM | bA
	lN = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+12)))
	*(*int64)(unsafe.Add(a, uint32(e+40))) = lN | bA
	im = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	m.StepsLeft = b - 1
	Fn11193(m, e, im, 4294967300, 5, 4, 48)
	a = m.M
	b = m.StepsLeft
	in = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	m.StepsLeft = b - 1
	Fn11193(m, e, in, 4294967301, 6, 5, 56)
	a = m.M
	b = m.StepsLeft
	Y = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	if Y != 0 {
		goto bo
	}
	f6 = -532575944704
bp:
	*(*int64)(unsafe.Add(a, uint32(e - -64))) = f6
	if Y == 0 {
		goto k
	}
	h = *(*int32)(unsafe.Add(a, uint32(Y&-1048576)))
	if h == 0 {
		goto k
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if cU != e {
		goto v
	}
	R = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if 7 <= uint32(R) {
		goto bq
	}
	ip = *(*int32)(unsafe.Add(a, uint32(h)+196))
	cV = ip + R
	if uint32(cV) < 6 {
		goto v
	}
	aF = cV
br:
	cW = 6
	if uint32(cW) <= uint32(R) {
		goto bs
	}
	aG = R
bt:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = aG
	cX = 7
	if uint32(aF) <= uint32(cX) {
		goto bu
	}
	cY = aF
bv:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = cY - aG
bw:
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	aH = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	if aH != 0 {
		goto a1
	}
	f7 = base.I64_extend_i32_u(cZ)
	goto D
w:
	hO = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	lK = *(*int64)(unsafe.Add(a, uint32(hO)+4048))
	az = l1 + 112
	aA = cC
	bz = lK
	goto u
bx:
	cC = 0
	goto w
O:
	m.StepsLeft = b - 1
	gs = Fn1423(m, bD, c+8)
	a = m.M
	b = m.StepsLeft
	if gs == 0 {
		goto bx
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bE = gt
	goto P
Q:
	B = bF
	goto R
S:
	lG = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ag = lG
	goto y
a:
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	hd = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(hd)
	b7 = -1
	ap = 1
	aq = T
	b8 = bJ
	b9 = 0
by:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = c + 24
	if b9 != 0 {
		ar = ca
		as = 1
		goto G
	}
	cb = *(*int32)(unsafe.Add(a, uint32(aq)))
	if cb == 1 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(aq))) = cb | 1
	ar = c + 8
	as = 0
G:
	cc = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cd = (ap + b8) & int32(int64(b7<<(uint(32-hc)%32))^int64(b7))
	U = cc + cd<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = U
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if cc != 0 {
		goto bA
	}
	ce = 0
bB:
	at = U + ce<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = at
	cf = *(*int32)(unsafe.Add(a, uint32(U)))
	if cf != 0 {
		goto bC
	}
	cB = ar
bD:
	lJ = *(*int64)(unsafe.Add(a, uint32(cB)))
	ag = lJ
	goto y
T:
	gE = 0
	bM = i & -1048576
	gF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bM|int32(uint32(i)>>6)&16380-192)))))
	if int32(uint32(gF)>>(uint(int32(uint32(i)>>3))%32))&1 == gE {
		goto bE
	}
bF:
	goto n
bE:
	gG = *(*int32)(unsafe.Add(a, uint32(bM)+32))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+4))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(i&-4096)+4)))
	gJ = *(*int32)(unsafe.Add(a, uint32(gI<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, gH, i, gJ)
	a = m.M
	b = m.StepsLeft
	goto bF
U:
	bT = bR
	goto V
W:
	am = *(*int32)(unsafe.Add(a, uint32(bU)+76))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = am
	if am != 0 {
		goto bG
	}
bH:
	bW = 1
	*(*uint8)(unsafe.Add(a, uint32(q)+12)) = uint8(bW)
	bX = bW
	goto X
bG:
	bV = 0
	m.StepsLeft = b - 1
	Fn1154(m, am, 8495374, bV, q+8, 31, bV)
	a = m.M
	b = m.StepsLeft
	goto bH
bI:
	b1 = 0
	m.StepsLeft = b - 1
	Fn10874(m, b1, b1)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Y:
	bY = an + 32
	goto Z
aa:
	bZ = *(*int32)(unsafe.Add(a, uint32(an)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(bZ)+3444))
	if gU == 0 {
		goto bI
	}
	gV = *(*int32)(unsafe.Add(a, uint32(bZ)+3440))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)))
	m.StepsLeft = b - 1
	Fn3524(m, gW, ak)
	a = m.M
	b = m.StepsLeft
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(q)+12)))
	b0 = gX
	goto ab
ac:
	b2 = base.I32_wrap_i64(fX)
	goto ad
ae:
	b4 = b3 & -2
	goto af
ag:
	b5 = base.I32_wrap_i64(f0)
	goto ah
ai:
	b6 = base.I32_wrap_i64(f1)
	goto aj
bz:
	lI = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = lI
	ar = ca
	as = 1
	goto G
bA:
	ce = int32(1) << (uint(32-he) % 32)
	goto bB
b:
	ap = ap + 1
	aq = U
	b8 = cd
	b9 = as
	goto by
bC:
	if cf&-2 != B {
		goto b
	}
	l = *(*int32)(unsafe.Add(a, uint32(at)))
	if l == 0 {
		goto l
	}
	V = l & -1048576
	hf = *(*int32)(unsafe.Add(a, uint32(V)))
	if hf != 0 {
		goto l
	}
	cg = *(*int32)(unsafe.Add(a, uint32(V)+32))
	hg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cg)+8))))
	if hg != 0 {
		goto bJ
	}
	ch = V - -64
	hl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ch+int32(uint32(l)>>6)&16380-256)))))
	ci = int32(uint32(l) >> 3)
	if int32(uint32(hl)>>(uint(ci)%32))&1 != 0 {
		goto l
	}
	cj = 1
	ck = ci&131071 + cj
	hm = 0
	hn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ch+int32(uint32(ck)>>3)&32764-256)))))
	if int32(uint32(hn)>>(uint(ck)%32))&cj == hm {
		goto l
	}
	cl = 7
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	cm = *(*int32)(unsafe.Add(a, uint32(ho<<2)+uint32(_consts[1])))
	if uint32(cl) <= uint32(cm) {
		goto bK
	}
	cn = cm
bL:
	au = l | cn
	av = 0
	hp = m.G0
	r = hp - 16
	m.G0 = r
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(av)
	*(*uint8)(unsafe.Add(a, uint32(r)+8)) = uint8(av)
	hq = m.G1
	co = *(*int32)(unsafe.Add(a, uint32(hq+172)))
	if co != 0 {
		goto bM
	}
	cr = av
bN:
	ax = au & -1048576
	hr = *(*int32)(unsafe.Add(a, uint32(ax)))
	if hr == 0 {
		goto bO
	}
	hs = *(*int32)(unsafe.Add(a, uint32(au&-8-8)))
	cs = hs & -4
bP:
	ht = *(*int32)(unsafe.Add(a, uint32(cs)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+12))
	if hu != 1 {
		goto bQ
	}
	cu = cr
bR:
	if cu == 0 {
		goto H
	}
	ay = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if ay == 0 {
		goto H
	}
	hz = 8
	hA = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay)+8))))
	hB = hA - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ay)+8)), uint32(hB))
H:
	m.G0 = r + 16
l:
	hC = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	D = *(*int32)(unsafe.Add(a, uint32(at)))
	hD = *(*int32)(unsafe.Add(a, uint32(D+32)))
	if hC != hD {
		goto b
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	hF = *(*int32)(unsafe.Add(a, uint32(D+40)))
	if hE != hF {
		goto b
	}
	hG = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	f2 = *(*int64)(unsafe.Add(a, uint32(D - -64)))
	if f2&-4294967296 == -498216206336 {
		goto bS
	}
	cw = 0
bT:
	if hG != cw {
		goto b
	}
	hH = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	by = *(*int64)(unsafe.Add(a, uint32(D+72)))
	cx = base.I32_wrap_i64(by)
	hI = base.B2i32(by&-4294967296 == -523986010112)
	if by&-4294967296 == -523986010112 {
		goto bU
	}
	cy = cx & -2
bV:
	if hH != cy {
		goto b
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	hK = *(*int32)(unsafe.Add(a, uint32(D+16)))
	if hJ != hK {
		goto b
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	f3 = *(*int64)(unsafe.Add(a, uint32(D+48)))
	if f3&-4294967296 != -532575944704 {
		goto bW
	}
	cz = 0
bX:
	if hL != cz {
		goto b
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	f4 = *(*int64)(unsafe.Add(a, uint32(D+56)))
	if f4&-4294967296 != -532575944704 {
		goto bY
	}
	cA = 0
bZ:
	if hM != cA {
		goto b
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	if hN != (cx|hI)&1 {
		goto b
	}
	cB = c + 8
	goto bD
bJ:
	hh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(V+int32(uint32(l)>>6)&16380-192)))))
	if int32(uint32(hh)>>(uint(int32(uint32(l)>>3))%32))&1 != 0 {
		goto l
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cg)+4))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	hk = *(*int32)(unsafe.Add(a, uint32(hj<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, hi, l, hk)
	a = m.M
	b = m.StepsLeft
	goto l
bK:
	cn = cl
	goto bL
bM:
	aw = *(*int32)(unsafe.Add(a, uint32(co)+76))
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = aw
	if aw != 0 {
		goto b0
	}
b1:
	cq = 1
	*(*uint8)(unsafe.Add(a, uint32(r)+12)) = uint8(cq)
	cr = cq
	goto bN
b0:
	cp = 0
	m.StepsLeft = b - 1
	Fn1154(m, aw, 8495374, cp, r+8, 31, cp)
	a = m.M
	b = m.StepsLeft
	goto b1
b2:
	cv = 0
	m.StepsLeft = b - 1
	Fn10874(m, cv, cv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	cs = ax + 32
	goto bP
bQ:
	ct = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	hv = *(*int32)(unsafe.Add(a, uint32(ct)+3444))
	if hv == 0 {
		goto b2
	}
	hw = *(*int32)(unsafe.Add(a, uint32(ct)+3440))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)))
	m.StepsLeft = b - 1
	Fn3524(m, hx, au)
	a = m.M
	b = m.StepsLeft
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(r)+12)))
	cu = hy
	goto bR
bS:
	cw = base.I32_wrap_i64(f2)
	goto bT
bU:
	cy = 0
	goto bV
bW:
	cz = base.I32_wrap_i64(f3)
	goto bX
bY:
	cA = base.I32_wrap_i64(f4)
	goto bZ
ba:
	m.StepsLeft = b - 1
	h2 = Fn6632(m, l1, d+44, 63, 1)
	a = m.M
	b = m.StepsLeft
	if h2 != 0 {
		h4 = *(*int32)(unsafe.Add(a, uint32(d)+44))
		h5 = *(*int32)(unsafe.Add(a, uint32(h4+56)))
		cH = h5
		goto bb
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*int32)(unsafe.Add(a, uint32(y))) = d + 24
	e = 0
	aC = h3
	aD = y
	goto F
bc:
	e = 0
	aC = cJ
	aD = y
	goto F
bd:
	m.StepsLeft = b - 1
	Fn3402(m, l1, cM)
	a = m.M
	b = m.StepsLeft
	goto be
bf:
	m.StepsLeft = b - 1
	Fn3402(m, l1, cN)
	a = m.M
	b = m.StepsLeft
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn3402(m, l1, cO)
	a = m.M
	b = m.StepsLeft
	goto bi
b3:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	cS = 1
	if uint32(aE) <= uint32(cS) {
		goto b4
	}
	cT = aE
b5:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = cT
	goto p
bk:
	ig = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aE = ig
	goto I
bl:
	ie = *(*int32)(unsafe.Add(a, uint32(g)+196))
	aE = ie + 1
	goto I
b4:
	cT = cS
	goto b5
bm:
	m.StepsLeft = b - 1
	ij = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if ij == 0 {
		goto b3
	}
	goto bn
bo:
	f6 = base.I64_extend_i32_u(Y) | -498216206336
	goto bp
b6:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k:
	goto bw
v:
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if iq != 1 {
		goto k
	}
	ir = *(*int32)(unsafe.Add(a, uint32(e&-1048576)))
	if ir != 0 {
		goto k
	}
	if cU != 0 {
		goto b7
	}
b8:
	*(*int64)(unsafe.Add(a, uint32(h)+192)) = 4294967302
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = e
	it = *(*int32)(unsafe.Add(a, uint32(h)+172))
	iu = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(it) < uint32(iu) {
		goto k
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto k
bq:
	if R != 7 {
		goto v
	}
	io = *(*int32)(unsafe.Add(a, uint32(h)+196))
	aF = io + 7
	goto br
bs:
	aG = cW
	goto bt
bu:
	cY = cX
	goto bv
b7:
	m.StepsLeft = b - 1
	is = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if is == 0 {
		goto b6
	}
	goto b8
a2:
	c6 = c4
	goto a3
a4:
	aK = *(*int32)(unsafe.Add(a, uint32(c7)+76))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = aK
	if aK != 0 {
		goto b9
	}
ca:
	c9 = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(c9)
	da = c9
	goto a5
b9:
	c8 = 0
	m.StepsLeft = b - 1
	Fn1154(m, aK, 8495374, c8, s+8, 31, c8)
	a = m.M
	b = m.StepsLeft
	goto ca
cb:
	de = 0
	m.StepsLeft = b - 1
	Fn10874(m, de, de)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	db = aL + 32
	goto a7
a8:
	dc = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	iF = *(*int32)(unsafe.Add(a, uint32(dc)+3444))
	if iF == 0 {
		goto cb
	}
	iG = *(*int32)(unsafe.Add(a, uint32(dc)+3440))
	iH = *(*int32)(unsafe.Add(a, uint32(iG)))
	m.StepsLeft = b - 1
	Fn3524(m, iH, aI)
	a = m.M
	b = m.StepsLeft
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	dd = iI
	goto a9
s:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	L = aN
	goto h
i:
	if uint32(f) < 2 {
		goto s
	}
	gg = *(*int64)(unsafe.Add(a, uint32(l0)))
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ei != 0 {
		goto cc
	}
	gq = gg
cd:
	m.StepsLeft = b - 1
	ln = Fn5655(m, l0, int32(1)<<(uint(32-base.I32_wrap_i64(gq)&255)%32))
	a = m.M
	b = m.StepsLeft
	if ln == 2 {
		goto s
	}
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	ff = 32 - fe
	fg = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fh = int32(uint32(f) >> (uint(fe) % 32))
	fi = 2
	ad = fg + fh<<(uint(fi)%32)
	fj = *(*int32)(unsafe.Add(a, uint32(ad)))
	if uint32(fi) <= uint32(fj) {
		goto ce
	}
	if fg != 0 {
		goto cf
	}
	fk = 0
cg:
	N = ad
	K = ad + fk<<2
	O = f
q:
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	*(*int32)(unsafe.Add(a, uint32(K))) = S
	P = *(*int32)(unsafe.Add(a, uint32(S&-1048576)))
	if P != 0 {
		goto ch
	}
ci:
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = lF + 1
	L = S
	goto h
am:
	m.StepsLeft = b - 1
	iQ = Fn1423(m, dj, c+8)
	a = m.M
	b = m.StepsLeft
	if iQ == 0 {
		goto s
	}
	iR = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dk = iR
	goto an
ao:
	t = dl
	goto ap
aq:
	i2 = 0
	ds = j & -1048576
	i3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ds|int32(uint32(j)>>6)&16380-192)))))
	if int32(uint32(i3)>>(uint(int32(uint32(j)>>3))%32))&1 == i2 {
		goto cj
	}
ck:
	goto o
cj:
	i4 = *(*int32)(unsafe.Add(a, uint32(ds)+32))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)+4))
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(j&-4096)+4)))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, i5, j, i7)
	a = m.M
	b = m.StepsLeft
	goto ck
ar:
	dz = dx
	goto as
at:
	aS = *(*int32)(unsafe.Add(a, uint32(dA)+76))
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = aS
	if aS != 0 {
		goto cl
	}
cm:
	dC = 1
	*(*uint8)(unsafe.Add(a, uint32(u)+12)) = uint8(dC)
	dD = dC
	goto au
cl:
	dB = 0
	m.StepsLeft = b - 1
	Fn1154(m, aS, 8495374, dB, u+8, 31, dB)
	a = m.M
	b = m.StepsLeft
	goto cm
cn:
	dH = 0
	m.StepsLeft = b - 1
	Fn10874(m, dH, dH)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
av:
	dE = aT + 32
	goto aw
ax:
	dF = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	ji = *(*int32)(unsafe.Add(a, uint32(dF)+3444))
	if ji == 0 {
		goto cn
	}
	jj = *(*int32)(unsafe.Add(a, uint32(dF)+3440))
	jk = *(*int32)(unsafe.Add(a, uint32(jj)))
	m.StepsLeft = b - 1
	Fn3524(m, jk, aQ)
	a = m.M
	b = m.StepsLeft
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(u)+12)))
	dG = jl
	goto ay
az:
	dI = base.I32_wrap_i64(f8)
	goto aA
aB:
	dK = dJ & -2
	goto aC
aD:
	dL = base.I32_wrap_i64(gb)
	goto aE
aF:
	dM = base.I32_wrap_i64(gc)
	goto aG
aI:
	dV = int32(1) << (uint(32-jB) % 32)
	goto aJ
aK:
	jE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Z+int32(uint32(o)>>6)&16380-192)))))
	if int32(uint32(jE)>>(uint(int32(uint32(o)>>3))%32))&1 != 0 {
		goto j
	}
	jF = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	jH = *(*int32)(unsafe.Add(a, uint32(jG<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, jF, o, jH)
	a = m.M
	b = m.StepsLeft
	goto j
aL:
	d4 = d2
	goto aM
aN:
	a1 = *(*int32)(unsafe.Add(a, uint32(d5)+76))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = a1
	if a1 != 0 {
		goto co
	}
cp:
	d7 = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(d7)
	d8 = d7
	goto aO
co:
	d6 = 0
	m.StepsLeft = b - 1
	Fn1154(m, a1, 8495374, d6, v+8, 31, d6)
	a = m.M
	b = m.StepsLeft
	goto cp
cq:
	ec = 0
	m.StepsLeft = b - 1
	Fn10874(m, ec, ec)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	d9 = a2 + 32
	goto aQ
aR:
	ea = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(ea)+3444))
	if jS == 0 {
		goto cq
	}
	jT = *(*int32)(unsafe.Add(a, uint32(ea)+3440))
	jU = *(*int32)(unsafe.Add(a, uint32(jT)))
	m.StepsLeft = b - 1
	Fn3524(m, jU, aZ)
	a = m.M
	b = m.StepsLeft
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(v)+12)))
	eb = jV
	goto aS
aT:
	ed = base.I32_wrap_i64(gd)
	goto aU
aV:
	ef = 0
	goto aW
aX:
	eg = base.I32_wrap_i64(ge)
	goto aY
aZ:
	eh = base.I32_wrap_i64(gf)
	goto a0
cr:
	if fl == 1 {
		goto cs
	}
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	fv = 32 - lr
	fw = int32(1) << (uint(fv) % 32)
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if ls != 0 {
		goto ct
	}
	br = 0
cu:
	if uint32(fu+lq) < uint32(int32(uint32(br*3)>>2)) {
		N = bm
		K = bl
		O = f
		goto q
	}
	fx = 2
	if uint32(fu) < uint32(int32(uint32(br)>>(uint(fx)%32))) {
		goto cv
	}
	fy = fw
cw:
	m.StepsLeft = b - 1
	lt = Fn5655(m, l0, fy)
	a = m.M
	b = m.StepsLeft
	if lt == 2 {
		goto s
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	fA = 32 - fz
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	fC = int32(uint32(f) >> (uint(fz) % 32))
	fD = 2
	ae = fB + fC<<(uint(fD)%32)
	fE = *(*int32)(unsafe.Add(a, uint32(ae)))
	if uint32(fE) < uint32(fD) {
		goto cx
	}
	fG = -1
	fH = fC
	fI = ae
	bs = 1
	fJ = fE
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ | bt
	fK = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bu = int32(int64(fG<<(uint(fA)%32))^int64(fG)) & (fH + bs)
	bv = fK + bu<<2
	fL = *(*int32)(unsafe.Add(a, uint32(bv)))
	if uint32(bt) < uint32(fL) {
		fH = bu
		fI = bv
		bs = bs + bt
		fJ = fL
		goto cy
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	fM = 2
	N = bv
	K = fK + int32(1)<<(uint(32-lu)%32)<<(uint(fM)%32) + bu<<(uint(fM)%32)
	O = f
	goto q
ce:
	fm = -1
	fn = fh
	fo = ad
	bn = 1
	fp = fj
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = 1
	*(*int32)(unsafe.Add(a, uint32(fo))) = fp | bo
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	bp = int32(int64(fm<<(uint(ff)%32))^int64(fm)) & (fn + bn)
	bq = fq + bp<<2
	fr = *(*int32)(unsafe.Add(a, uint32(bq)))
	if uint32(bo) < uint32(fr) {
		fn = bp
		fo = bq
		bn = bn + bo
		fp = fr
		goto cz
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	fs = 2
	N = bq
	K = fq + int32(1)<<(uint(32-lo)%32)<<(uint(fs)%32) + bp<<(uint(fs)%32)
	O = f
	goto q
cA:
	bm = base.I32_wrap_i64(int64(uint64(ah) >> 32))
	fl = *(*int32)(unsafe.Add(a, uint32(bm)))
	if uint32(fl) < 2 {
		goto cr
	}
	L = S
	goto h
cc:
	ej = base.I32_wrap_i64(gg) & 255
	ek = int32(uint32(f) >> (uint(ej) % 32))
	el = 2
	aa = ei + ek<<(uint(el)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aa
	a4 = aa + int32(1)<<(uint(32-ej)%32)<<(uint(el)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = a4
	em = *(*int32)(unsafe.Add(a, uint32(aa)))
	if em == 0 {
		goto cB
	}
	if em&-2 != f {
		goto c
	}
	k = *(*int32)(unsafe.Add(a, uint32(a4)))
	if k == 0 {
		goto r
	}
	a5 = k & -1048576
	kb = *(*int32)(unsafe.Add(a, uint32(a5)))
	if kb != 0 {
		goto r
	}
	kc = *(*int32)(unsafe.Add(a, uint32(a5)+32))
	kd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(kc)+8))))
	if kd != 0 {
		goto cC
	}
	eo = a5 - -64
	kk = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eo+int32(uint32(k)>>6)&16380-256)))))
	ep = int32(uint32(k) >> 3)
	if int32(uint32(kk)>>(uint(ep)%32))&1 != 0 {
		goto r
	}
	eq = 1
	er = ep&131071 + eq
	kl = 0
	km = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eo+int32(uint32(er)>>3)&32764-256)))))
	if int32(uint32(km)>>(uint(er)%32))&eq == kl {
		goto r
	}
	es = 7
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	et = *(*int32)(unsafe.Add(a, uint32(kn<<2)+uint32(_consts[1])))
	if uint32(es) <= uint32(et) {
		goto cD
	}
	eu = et
cE:
	a6 = k | eu
	a7 = 0
	ko = m.G0
	w = ko - 16
	m.G0 = w
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(a7)
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(a7)
	kp = m.G1
	ev = *(*int32)(unsafe.Add(a, uint32(kp+172)))
	if ev != 0 {
		goto cF
	}
	ey = a7
cG:
	a9 = a6 & -1048576
	kq = *(*int32)(unsafe.Add(a, uint32(a9)))
	if kq == 0 {
		goto cH
	}
	kr = *(*int32)(unsafe.Add(a, uint32(a6&-8-8)))
	ez = kr & -4
cI:
	ks = *(*int32)(unsafe.Add(a, uint32(ez)))
	kt = *(*int32)(unsafe.Add(a, uint32(ks)+12))
	if kt != 1 {
		goto cJ
	}
	eB = ey
cK:
	if eB == 0 {
		goto J
	}
	ba = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if ba == 0 {
		goto J
	}
	ky = 8
	kz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ba)+8))))
	kA = kz - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ba)+8)), uint32(kA))
J:
	m.G0 = w + 16
r:
	kB = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	I = *(*int32)(unsafe.Add(a, uint32(a4)))
	kC = *(*int32)(unsafe.Add(a, uint32(I+32)))
	if kB != kC {
		goto c
	}
	kD = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	kE = *(*int32)(unsafe.Add(a, uint32(I+40)))
	if kD != kE {
		goto c
	}
	kF = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	gh = *(*int64)(unsafe.Add(a, uint32(I - -64)))
	if gh&-4294967296 == -498216206336 {
		goto cL
	}
	eD = 0
cM:
	if kF != eD {
		goto c
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	gi = *(*int64)(unsafe.Add(a, uint32(I+72)))
	eE = base.I32_wrap_i64(gi)
	gj = gi & -4294967296
	if gj != -523986010112 {
		goto cN
	}
	eF = 0
cO:
	if kG != eF {
		goto c
	}
	kH = *(*int32)(unsafe.Add(a, uint32(l2)))
	kI = *(*int32)(unsafe.Add(a, uint32(I+16)))
	if kH != kI {
		goto c
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	gk = *(*int64)(unsafe.Add(a, uint32(I+48)))
	if gk&-4294967296 != -532575944704 {
		goto cP
	}
	eG = 0
cQ:
	if kJ != eG {
		goto c
	}
	kK = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	gl = *(*int64)(unsafe.Add(a, uint32(I+56)))
	if gl&-4294967296 != -532575944704 {
		goto cR
	}
	eH = 0
cS:
	if kK != eH {
		goto c
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	if kL != (base.B2i32(gj == -523986010112)|eE)&1 {
		goto c
	}
	lQ = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ah = lQ
K:
	bl = base.I32_wrap_i64(ah)
	if bl != 0 {
		goto cA
	}
	lT = *(*int64)(unsafe.Add(a, uint32(l0)))
	gq = lT
	goto cd
cB:
	lP = *(*int64)(unsafe.Add(a, uint32(c)+8))
	ah = lP
	goto K
c:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	eI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+24)) = uint8(eI)
	eJ = -1
	bb = 1
	bc = aa
	eK = eI
	eL = ek
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eM = c + 24
	if eK != 0 {
		bd = eM
		be = 1
		goto L
	}
	eN = *(*int32)(unsafe.Add(a, uint32(bc)))
	if eN == 1 {
		goto cU
	}
	*(*int32)(unsafe.Add(a, uint32(bc))) = eN | 1
	bd = c + 8
	be = 0
L:
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eP = (bb + eL) & int32(int64(eJ<<(uint(32-kM)%32))^int64(eJ))
	ab = eO + eP<<2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = ab
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if eO != 0 {
		goto cV
	}
	eQ = 0
cW:
	bf = ab + eQ<<2
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bf
	eR = *(*int32)(unsafe.Add(a, uint32(ab)))
	if eR != 0 {
		goto cX
	}
	fd = bd
cY:
	lS = *(*int64)(unsafe.Add(a, uint32(fd)))
	ah = lS
	goto K
cC:
	ke = 0
	en = k & -1048576
	kf = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(en|int32(uint32(k)>>6)&16380-192)))))
	if int32(uint32(kf)>>(uint(int32(uint32(k)>>3))%32))&1 == ke {
		goto cZ
	}
c0:
	goto r
cZ:
	kg = *(*int32)(unsafe.Add(a, uint32(en)+32))
	kh = *(*int32)(unsafe.Add(a, uint32(kg)+4))
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(k&-4096)+4)))
	kj = *(*int32)(unsafe.Add(a, uint32(ki<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, kh, k, kj)
	a = m.M
	b = m.StepsLeft
	goto c0
cD:
	eu = es
	goto cE
cF:
	a8 = *(*int32)(unsafe.Add(a, uint32(ev)+76))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = a8
	if a8 != 0 {
		goto c1
	}
c2:
	ex = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(ex)
	ey = ex
	goto cG
c1:
	ew = 0
	m.StepsLeft = b - 1
	Fn1154(m, a8, 8495374, ew, w+8, 31, ew)
	a = m.M
	b = m.StepsLeft
	goto c2
c3:
	eC = 0
	m.StepsLeft = b - 1
	Fn10874(m, eC, eC)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cH:
	ez = a9 + 32
	goto cI
cJ:
	eA = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	ku = *(*int32)(unsafe.Add(a, uint32(eA)+3444))
	if ku == 0 {
		goto c3
	}
	kv = *(*int32)(unsafe.Add(a, uint32(eA)+3440))
	kw = *(*int32)(unsafe.Add(a, uint32(kv)))
	m.StepsLeft = b - 1
	Fn3524(m, kw, a6)
	a = m.M
	b = m.StepsLeft
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	eB = kx
	goto cK
cL:
	eD = base.I32_wrap_i64(gh)
	goto cM
cN:
	eF = eE & -2
	goto cO
cP:
	eG = base.I32_wrap_i64(gk)
	goto cQ
cR:
	eH = base.I32_wrap_i64(gl)
	goto cS
cU:
	lR = *(*int64)(unsafe.Add(a, uint32(c)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = lR
	bd = eM
	be = 1
	goto L
cV:
	eQ = int32(1) << (uint(32-kN) % 32)
	goto cW
d:
	bb = bb + 1
	bc = ab
	eK = be
	eL = eP
	goto cT
cX:
	if eR&-2 != f {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(bf)))
	if p == 0 {
		goto m
	}
	ac = p & -1048576
	kO = *(*int32)(unsafe.Add(a, uint32(ac)))
	if kO != 0 {
		goto m
	}
	eS = *(*int32)(unsafe.Add(a, uint32(ac)+32))
	kP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eS)+8))))
	if kP != 0 {
		goto c4
	}
	eT = ac - -64
	kU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eT+int32(uint32(p)>>6)&16380-256)))))
	eU = int32(uint32(p) >> 3)
	if int32(uint32(kU)>>(uint(eU)%32))&1 != 0 {
		goto m
	}
	eV = 1
	eW = eU&131071 + eV
	kV = 0
	kW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eT+int32(uint32(eW)>>3)&32764-256)))))
	if int32(uint32(kW)>>(uint(eW)%32))&eV == kV {
		goto m
	}
	eX = 7
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	eY = *(*int32)(unsafe.Add(a, uint32(kX<<2)+uint32(_consts[1])))
	if uint32(eX) <= uint32(eY) {
		goto c5
	}
	eZ = eY
c6:
	bg = p | eZ
	bh = 0
	kY = m.G0
	x = kY - 16
	m.G0 = x
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(bh)
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(bh)
	kZ = m.G1
	e0 = *(*int32)(unsafe.Add(a, uint32(kZ+172)))
	if e0 != 0 {
		goto c7
	}
	e3 = bh
c8:
	bj = bg & -1048576
	k0 = *(*int32)(unsafe.Add(a, uint32(bj)))
	if k0 == 0 {
		goto c9
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(bg&-8-8)))
	e4 = k1 & -4
da:
	k2 = *(*int32)(unsafe.Add(a, uint32(e4)))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+12))
	if k3 != 1 {
		goto db
	}
	e6 = e3
dc:
	if e6 == 0 {
		goto M
	}
	bk = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bk == 0 {
		goto M
	}
	k8 = 8
	k9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bk)+8))))
	la = k9 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bk)+8)), uint32(la))
M:
	m.G0 = x + 16
m:
	lb = *(*int32)(unsafe.Add(a, uint32(l2)+8))
	J = *(*int32)(unsafe.Add(a, uint32(bf)))
	lc = *(*int32)(unsafe.Add(a, uint32(J+32)))
	if lb != lc {
		goto d
	}
	ld = *(*int32)(unsafe.Add(a, uint32(l2)+12))
	le = *(*int32)(unsafe.Add(a, uint32(J+40)))
	if ld != le {
		goto d
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l2)+24))
	gm = *(*int64)(unsafe.Add(a, uint32(J - -64)))
	if gm&-4294967296 == -498216206336 {
		goto dd
	}
	e8 = 0
de:
	if lf != e8 {
		goto d
	}
	lg = *(*int32)(unsafe.Add(a, uint32(l2)+28))
	bC = *(*int64)(unsafe.Add(a, uint32(J+72)))
	e9 = base.I32_wrap_i64(bC)
	lh = base.B2i32(bC&-4294967296 == -523986010112)
	if bC&-4294967296 == -523986010112 {
		goto df
	}
	fa = e9 & -2
dg:
	if lg != fa {
		goto d
	}
	li = *(*int32)(unsafe.Add(a, uint32(l2)))
	lj = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if li != lj {
		goto d
	}
	lk = *(*int32)(unsafe.Add(a, uint32(l2)+16))
	gn = *(*int64)(unsafe.Add(a, uint32(J+48)))
	if gn&-4294967296 != -532575944704 {
		goto dh
	}
	fb = 0
di:
	if lk != fb {
		goto d
	}
	ll = *(*int32)(unsafe.Add(a, uint32(l2)+20))
	gp = *(*int64)(unsafe.Add(a, uint32(J+56)))
	if gp&-4294967296 != -532575944704 {
		goto dj
	}
	fc = 0
dk:
	if ll != fc {
		goto d
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(l2)+32)))
	if lm != (e9|lh)&1 {
		goto d
	}
	fd = c + 8
	goto cY
c4:
	kQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ac+int32(uint32(p)>>6)&16380-192)))))
	if int32(uint32(kQ)>>(uint(int32(uint32(p)>>3))%32))&1 != 0 {
		goto m
	}
	kR = *(*int32)(unsafe.Add(a, uint32(eS)+4))
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	kT = *(*int32)(unsafe.Add(a, uint32(kS<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, kR, p, kT)
	a = m.M
	b = m.StepsLeft
	goto m
c5:
	eZ = eX
	goto c6
c7:
	bi = *(*int32)(unsafe.Add(a, uint32(e0)+76))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bi
	if bi != 0 {
		goto dl
	}
dm:
	e2 = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+12)) = uint8(e2)
	e3 = e2
	goto c8
dl:
	e1 = 0
	m.StepsLeft = b - 1
	Fn1154(m, bi, 8495374, e1, x+8, 31, e1)
	a = m.M
	b = m.StepsLeft
	goto dm
dn:
	e7 = 0
	m.StepsLeft = b - 1
	Fn10874(m, e7, e7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c9:
	e4 = bj + 32
	goto da
db:
	e5 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	k4 = *(*int32)(unsafe.Add(a, uint32(e5)+3444))
	if k4 == 0 {
		goto dn
	}
	k5 = *(*int32)(unsafe.Add(a, uint32(e5)+3440))
	k6 = *(*int32)(unsafe.Add(a, uint32(k5)))
	m.StepsLeft = b - 1
	Fn3524(m, k6, bg)
	a = m.M
	b = m.StepsLeft
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(x)+12)))
	e6 = k7
	goto dc
dd:
	e8 = base.I32_wrap_i64(gm)
	goto de
df:
	fa = 0
	goto dg
dh:
	fb = base.I32_wrap_i64(gn)
	goto di
dj:
	fc = base.I32_wrap_i64(gp)
	goto dk
cf:
	fk = int32(1) << (uint(ff) % 32)
	goto cg
cs:
	lp = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ft = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+16)) = lp - ft
	N = bm
	K = bl
	O = f | ft
	goto q
ct:
	br = fw
	goto cu
cv:
	fy = fx << (uint(fv) % 32)
	goto cw
cx:
	if fB != 0 {
		goto do
	}
	fF = 0
dp:
	N = ae
	K = ae + fF<<2
	O = f
	goto q
do:
	fF = int32(1) << (uint(fA) % 32)
	goto dp
ch:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = K
	Q = P + 128
	fN = c + 8
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(P)+273)))
	if lv != 1 {
		goto t
	}
	fO = *(*int32)(unsafe.Add(a, uint32(fN)))
	af = *(*int32)(unsafe.Add(a, uint32(P)+256))
	fP = *(*int32)(unsafe.Add(a, uint32(af)+12))
	if fP != 0 {
		goto dq
	}
dr:
	fT = *(*int32)(unsafe.Add(a, uint32(af)+84))
	if fT != 0 {
		goto ds
	}
dt:
	lA = *(*int32)(unsafe.Add(a, uint32(Q)+28))
	if lA != 0 {
		goto du
	}
N:
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = 0
	lC = *(*int32)(unsafe.Add(a, uint32(fN)))
	*(*int32)(unsafe.Add(a, uint32(Q)+28)) = lC
	lD = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	lE = *(*int32)(unsafe.Add(a, uint32(Q)+24))
	if uint32(lD) < uint32(lE) {
		goto t
	}
	m.StepsLeft = b - 1
	Fn3388(m, P, 20)
	a = m.M
	b = m.StepsLeft
t:
	goto ci
dv:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dq:
	lw = *(*int32)(unsafe.Add(a, uint32(af)+8))
	bw = lw
	fQ = fP << 2
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lx = *(*int32)(unsafe.Add(a, uint32(bw)))
	if uint32(fO-lx) <= 1048575 {
		goto t
	}
	fR = 4
	fS = fQ - fR
	if fS != 0 {
		bw = bw + fR
		fQ = fS
		goto dw
	}
	goto dr
ds:
	ly = *(*int32)(unsafe.Add(a, uint32(af)+80))
	bx = ly
	fU = fT << 2
dx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lz = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(fO-lz) <= 1048575 {
		goto t
	}
	fV = 4
	fW = fU - fV
	if fW != 0 {
		bx = bx + fV
		fU = fW
		goto dx
	}
	goto dt
du:
	m.StepsLeft = b - 1
	lB = Fn1535(m, Q, P+156)
	a = m.M
	b = m.StepsLeft
	if lB == 0 {
		goto dv
	}
	goto N
	goto N
}
func Fn6256(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	a := m.StepsLeft
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	b := m.M
	var ah, ai, bd, be, ae, bf, bg, bh, af int64
	var aj, ea, eb, ec, ed, bi, ee, bj, bk, ef, bl, ak, al, bm, u, t int32
	var eg, eh, am, bn, bo, bp, bq, br, bs, an, bt, ao, ei, bu, z, c int32
	var bv, bw, ap, bx, by, bz, bA, A, aq, bB, ar, bC, as, ej, d, bD int32
	var bE, at, bF, bG, bH, bI, B, bJ, bK, au, bL, av, ek, bM, C, e int32
	var bN, bO, aw, bP, bQ, bR, bS, D, bT, bU, bV, ax, bW, ay, el, f int32
	var bX, bY, az, bZ, b0, b1, b2, E, b3, b4, b5, aA, b6, aB, em, b7 int32
	var F, g, b8, b9, aC, ca, cb, cc, cd, G, ce, cf, aD, cg, aE, en int32
	var h, ch, ci, aF, cj, ck, cl, cm, H, cn, co, aG, cp, aH, cq, I int32
	var i, cr, cs, aI, ct, cu, cv, cw, J, cx, cy, aJ, cz, aK, K, w int32
	var L, cA, cB, cC, aL, cD, cE, cF, cG, N, cH, cI, cJ, cK, v, eo int32
	var ep, aM, cL, cM, cN, eq, cO, cP, cQ, O, er, es, x, cR, P, et int32
	var cS, cT, eu, ev, ew, ex, ey, ez, aN, ag, j, cU, eA, eB, aO, cV int32
	var cW, cX, cY, aP, cZ, aQ, eC, c0, Q, k, c1, c2, aR, c3, c4, c5 int32
	var c6, R, c7, c8, aS, c9, aT, eD, l, da, db, aU, dc, dd, de, df int32
	var S, dg, dh, di, aV, aW, eE, dj, T, n, dk, dl, aX, dm, dn, do int32
	var dp, U, dq, dr, aY, ds, aZ, eF, o, dt, du, a0, dv, dw, dx, dy int32
	var V, dz, dA, dB, a1, a2, eG, dC, W, p, dD, dE, a3, dF, dG, dH int32
	var dI, X, dJ, a4, dK, a5, eH, q, dL, dM, a6, dN, dO, dP, dQ, Y int32
	var dR, dS, a7, a8, dT, Z, r, dU, dV, a9, dW, dX, dY, dZ, aa, d0 int32
	var d1, ba, bb, ab, y, ac, d2, d3, d4, bc, d5, d6, d7, d8, ad, d9 int32
	var s int32
	if l2 == 0 {
		goto z
	}
	ah = *(*int64)(unsafe.Add(b, uint32(l0+16)))
	if ah&-4294967296 != -498216206336 {
		goto w
	}
	aj = l1 + 16
	ai = *(*int64)(unsafe.Add(b, uint32(aj)))
	if ai&-4294967296 != -498216206336 {
		goto w
	}
	ea = *(*int32)(unsafe.Add(b, uint32(l0)+12))
	eb = int32(*(*uint8)(unsafe.Add(b, uint32(ea-16))))
	if eb&8 == 0 {
		goto x
	}
	ec = *(*int32)(unsafe.Add(b, uint32(l1)+12))
	ed = int32(*(*uint8)(unsafe.Add(b, uint32(ec-16))))
	if ed&8 == 0 {
		goto x
	}
	bi = *(*int32)(unsafe.Add(b, uint32(base.I32_wrap_i64(ah)+16)))
	ee = int32(*(*uint8)(unsafe.Add(b, uint32(bi))))
	if ee != 0 {
		goto A
	}
	bj = 24
B:
	bk = *(*int32)(unsafe.Add(b, uint32(base.I32_wrap_i64(ai)+16)))
	ef = int32(*(*uint8)(unsafe.Add(b, uint32(bk))))
	if ef != 0 {
		goto C
	}
	bl = 24
D:
	if bi+bj != bk+bl {
		ak = aj
		goto t
	}
y:
	cJ = 1
	bf = *(*int64)(unsafe.Add(b, uint32(l0+40)))
	if bf&-4294967296 != -523986010112 {
		goto E
	}
	cK = 0
F:
	v = l3<<(uint(cJ)%32) + cK
	eo = *(*int32)(unsafe.Add(b, uint32(l1)))
	ep = *(*int32)(unsafe.Add(b, uint32(eo)))
	aM = *(*int32)(unsafe.Add(b, uint32(ep)))
	cL = 25494368
	if uint32(aM) < uint32(cL) {
		goto G
	}
	cM = cL
H:
	if uint32(aM) < 25494080 {
		goto I
	}
	cN = cM
J:
	eq = base.I32_div_s(aM-cN, int32(24))
	switch eq {
	case 0, 1, 8:
		O = cJ
		goto c
	case 2, 3:
		goto K
	case 4, 5, 6:
		goto L
	case 7, 9, 10, 13:
		goto M
	case 11:
		goto N
	default:
	case 14:
		goto O
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.StepsLeft = a
	return 1
P:
	*(*int32)(unsafe.Add(b, _consts[0])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.StepsLeft = a
	return s
t:
	al = 1
	bd = *(*int64)(unsafe.Add(b, uint32(l0+40)))
	if bd&-4294967296 != -523986010112 {
		goto Q
	}
	bm = 0
R:
	u = l3<<(uint(al)%32) + bm
	be = *(*int64)(unsafe.Add(b, uint32(ak)+24))
	if be&-4294967296 != -523986010112 {
		goto S
	}
	t = 0
T:
	eg = *(*int32)(unsafe.Add(b, uint32(l1)))
	eh = *(*int32)(unsafe.Add(b, uint32(eg)))
	am = *(*int32)(unsafe.Add(b, uint32(eh)))
	bn = 25494368
	if uint32(am) < uint32(bn) {
		goto U
	}
	bo = bn
V:
	if uint32(am) < 25494080 {
		goto W
	}
	bp = bo
X:
	bq = am - bp
	if bq == 264 {
		goto Y
	}
	bs = base.I32_div_s(bq, int32(24))
	switch bs {
	case 0:
		goto Z
	case 1, 8:
		goto aa
	case 2:
		goto ab
	case 3:
		goto ac
	case 4:
		goto ad
	case 5:
		goto ae
	case 6:
		goto af
	case 7:
		goto ag
	default:
	case 11:
		s = al
		goto a
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
x:
	if base.I32_wrap_i64(ah) == base.I32_wrap_i64(ai) {
		goto y
	}
	ak = aj
	goto t
w:
	if l0 == l1 {
		goto y
	}
	ak = l1 + 16
	goto t
A:
	bj = 96
	goto B
C:
	bl = 96
	goto D
Q:
	bm = base.I32_wrap_i64(bd)
	goto R
S:
	t = base.I32_wrap_i64(be)
	goto T
U:
	bo = 25494080
	goto V
W:
	bp = 25493792
	goto X
Y:
	br = l2 << 1
	if br == 0 {
		s = al
		goto a
	}
	base.MemoryCopy(m, u, t, br)
	m.StepsLeft = a
	return 1
ag:
	aJ = u
	cz = l2
	aK = t
ah:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ae = *(*int64)(unsafe.Add(b, uint32(aK)))
	K = base.I32_wrap_i64(int64(uint64(ae)>>48)) & 32768
	w = base.I32_wrap_i64(int64(uint64(ae) >> 32))
	L = w & 2147483647
	if 2146435072 <= uint32(L) {
		goto ai
	}
	if 1089470464 <= uint32(L) {
		goto aj
	}
	cB = base.I32_wrap_i64(ae)
	if 1058013184 <= uint32(L) {
		goto ak
	}
	if uint32(L) < 1046478848 {
		N = K
		goto d
	}
	aL = w&1048575 | 1048576
	cD = int32(uint32(L) >> 20)
	cE = 1018 - cD
	cF = int32(uint32(aL) >> (uint(1019-cD) % 32))
	cG = -1
	N = int32(uint32(aL)>>(uint(cE)%32))&(cF|base.B2i32(aL&int32(int64(cG<<(uint(cE)%32))^int64(cG))|cB != 0))&1 + (K | cF)
d:
	*(*uint16)(unsafe.Add(b, uint32(aJ))) = uint16(N)
	cH = 1
	cI = cz - cH
	if cI != 0 {
		aJ = aJ + 2
		cz = cI
		aK = aK + 8
		goto ah
	}
	s = cH
	goto a
af:
	aG = u
	cp = l2
	aH = t
al:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	cq = *(*int32)(unsafe.Add(b, uint32(aH)))
	I = int32(uint32(cq)>>16) & 32768
	i = cq & 2147483647
	if 2139095040 <= uint32(i) {
		goto am
	}
	if 1199570944 <= uint32(i) {
		goto an
	}
	if 947912704 <= uint32(i) {
		goto ao
	}
	if uint32(i) < 855638016 {
		J = I
		goto e
	}
	aI = i&8388607 | 8388608
	ct = int32(uint32(i) >> 23)
	cu = 125 - ct
	cv = int32(uint32(aI) >> (uint(126-ct) % 32))
	cw = -1
	J = int32(uint32(aI)>>(uint(cu)%32))&(cv|base.B2i32(aI&int32(int64(cw<<(uint(cu)%32))^int64(cw)) != 0))&1 + (cv | I)
e:
	*(*uint16)(unsafe.Add(b, uint32(aG))) = uint16(J)
	cx = 1
	cy = cp - cx
	if cy != 0 {
		aG = aG + 2
		cp = cy
		aH = aH + 4
		goto al
	}
	s = cx
	goto a
ae:
	aD = u
	cg = l2
	aE = t
ap:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	en = *(*int32)(unsafe.Add(b, uint32(aE)))
	h = base.I32_reinterpret_f32(base.F32_convert_i32_u(en))
	if 2139095040 <= uint32(h) {
		goto aq
	}
	if 1199570943 < uint32(h) {
		H = 31744
		goto f
	}
	if 947912704 <= uint32(h) {
		goto ar
	}
	if uint32(h) < 855638016 {
		H = 0
		goto f
	}
	aF = h&8388607 | 8388608
	cj = int32(uint32(h) >> 23)
	ck = 125 - cj
	cl = int32(uint32(aF) >> (uint(126-cj) % 32))
	cm = -1
	H = int32(uint32(aF)>>(uint(ck)%32))&(cl|base.B2i32(aF&int32(int64(cm<<(uint(ck)%32))^int64(cm)) != 0))&1 + cl
f:
	*(*uint16)(unsafe.Add(b, uint32(aD))) = uint16(H)
	cn = 1
	co = cg - cn
	if co != 0 {
		aD = aD + 2
		cg = co
		aE = aE + 4
		goto ap
	}
	s = cn
	goto a
ad:
	aA = u
	b6 = l2
	aB = t
as:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	em = *(*int32)(unsafe.Add(b, uint32(aB)))
	b7 = base.I32_reinterpret_f32(base.F32_convert_i32_s(em))
	F = int32(uint32(b7)>>16) & 32768
	g = b7 & 2147483647
	if 2139095040 <= uint32(g) {
		goto at
	}
	if 1199570944 <= uint32(g) {
		goto au
	}
	if 947912704 <= uint32(g) {
		goto av
	}
	if uint32(g) < 855638016 {
		G = F
		goto g
	}
	aC = g&8388607 | 8388608
	ca = int32(uint32(g) >> 23)
	cb = 125 - ca
	cc = int32(uint32(aC) >> (uint(126-ca) % 32))
	cd = -1
	G = int32(uint32(aC)>>(uint(cb)%32))&(cc|base.B2i32(aC&int32(int64(cd<<(uint(cb)%32))^int64(cd)) != 0))&1 + (cc | F)
g:
	*(*uint16)(unsafe.Add(b, uint32(aA))) = uint16(G)
	ce = 1
	cf = b6 - ce
	if cf != 0 {
		aA = aA + 2
		b6 = cf
		aB = aB + 4
		goto as
	}
	s = ce
	goto a
ac:
	ax = u
	bW = l2
	ay = t
aw:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	el = int32(*(*uint16)(unsafe.Add(b, uint32(ay))))
	f = base.I32_reinterpret_f32(base.F32_convert_i32_u(el))
	if 2139095040 <= uint32(f) {
		goto ax
	}
	if 1199570943 < uint32(f) {
		E = 31744
		goto h
	}
	if 947912704 <= uint32(f) {
		goto ay
	}
	if uint32(f) < 855638016 {
		E = 0
		goto h
	}
	az = f&8388607 | 8388608
	bZ = int32(uint32(f) >> 23)
	b0 = 125 - bZ
	b1 = int32(uint32(az) >> (uint(126-bZ) % 32))
	b2 = -1
	E = int32(uint32(az)>>(uint(b0)%32))&(b1|base.B2i32(az&int32(int64(b2<<(uint(b0)%32))^int64(b2)) != 0))&1 + b1
h:
	b3 = 2
	*(*uint16)(unsafe.Add(b, uint32(ax))) = uint16(E)
	b4 = 1
	b5 = bW - b4
	if b5 != 0 {
		ax = ax + b3
		bW = b5
		ay = ay + b3
		goto aw
	}
	s = b4
	goto a
ab:
	au = u
	bL = l2
	av = t
az:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ek = int32(*(*int16)(unsafe.Add(b, uint32(av))))
	bM = base.I32_reinterpret_f32(base.F32_convert_i32_s(ek))
	C = int32(uint32(bM)>>16) & 32768
	e = bM & 2147483647
	if 2139095040 <= uint32(e) {
		goto aA
	}
	if 1199570944 <= uint32(e) {
		goto aB
	}
	if 947912704 <= uint32(e) {
		goto aC
	}
	if uint32(e) < 855638016 {
		D = C
		goto i
	}
	aw = e&8388607 | 8388608
	bP = int32(uint32(e) >> 23)
	bQ = 125 - bP
	bR = int32(uint32(aw) >> (uint(126-bP) % 32))
	bS = -1
	D = int32(uint32(aw)>>(uint(bQ)%32))&(bR|base.B2i32(aw&int32(int64(bS<<(uint(bQ)%32))^int64(bS)) != 0))&1 + (bR | C)
i:
	bT = 2
	*(*uint16)(unsafe.Add(b, uint32(au))) = uint16(D)
	bU = 1
	bV = bL - bU
	if bV != 0 {
		au = au + bT
		bL = bV
		av = av + bT
		goto az
	}
	s = bU
	goto a
aa:
	ar = u
	bC = l2
	as = t
aD:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ej = int32(*(*uint8)(unsafe.Add(b, uint32(as))))
	d = base.I32_reinterpret_f32(base.F32_convert_i32_u(ej))
	if 2139095040 <= uint32(d) {
		goto aE
	}
	if 1199570943 < uint32(d) {
		B = 31744
		goto j
	}
	if 947912704 <= uint32(d) {
		goto aF
	}
	if uint32(d) < 855638016 {
		B = 0
		goto j
	}
	at = d&8388607 | 8388608
	bF = int32(uint32(d) >> 23)
	bG = 125 - bF
	bH = int32(uint32(at) >> (uint(126-bF) % 32))
	bI = -1
	B = int32(uint32(at)>>(uint(bG)%32))&(bH|base.B2i32(at&int32(int64(bI<<(uint(bG)%32))^int64(bI)) != 0))&1 + bH
j:
	bJ = 1
	*(*uint16)(unsafe.Add(b, uint32(ar))) = uint16(B)
	bK = bC - bJ
	if bK != 0 {
		ar = ar + 2
		bC = bK
		as = as + bJ
		goto aD
	}
	m.StepsLeft = a
	return 1
Z:
	an = u
	bt = l2 - bs
	ao = t
aG:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	ei = int32(*(*int8)(unsafe.Add(b, uint32(ao))))
	bu = base.I32_reinterpret_f32(base.F32_convert_i32_s(ei))
	z = int32(uint32(bu)>>16) & 32768
	c = bu & 2147483647
	if 2139095040 <= uint32(c) {
		goto aH
	}
	if 1199570944 <= uint32(c) {
		goto aI
	}
	if 947912704 <= uint32(c) {
		goto aJ
	}
	if uint32(c) < 855638016 {
		A = z
		goto k
	}
	ap = c&8388607 | 8388608
	bx = int32(uint32(c) >> 23)
	by = 125 - bx
	bz = int32(uint32(ap) >> (uint(126-bx) % 32))
	bA = -1
	A = int32(uint32(ap)>>(uint(by)%32))&(bz|base.B2i32(ap&int32(int64(bA<<(uint(by)%32))^int64(bA)) != 0))&1 + (bz | z)
k:
	aq = 1
	*(*uint16)(unsafe.Add(b, uint32(an))) = uint16(A)
	bB = bt - aq
	if bB != 0 {
		an = an + 2
		bt = bB
		ao = ao + aq
		goto aG
	}
	s = aq
	goto a
aH:
	if c != 2139095040 {
		goto aK
	}
	bv = 0
aL:
	A = z | bv | 31744
	goto k
aK:
	bv = int32(uint32(c)>>13)&511 | 512
	goto aL
aI:
	A = z | 31744
	goto k
aJ:
	bw = int32(uint32(c) >> 13)
	A = (bw|base.B2i32(c&4095 != 0))&int32(uint32(c)>>12)&1 + (bw - 114688 | z)
	goto k
aE:
	if d == 2139095040 {
		goto aM
	}
	bD = int32(uint32(d)>>13)&511 | 32256
aN:
	B = bD
	goto j
aM:
	bD = 31744
	goto aN
aF:
	bE = int32(uint32(d) >> 13)
	B = bE + (bE|base.B2i32(d&4095 != 0))&int32(uint32(d)>>12)&1 - 114688
	goto j
aA:
	if e != 2139095040 {
		goto aO
	}
	bN = 0
aP:
	D = C | bN | 31744
	goto i
aO:
	bN = int32(uint32(e)>>13)&511 | 512
	goto aP
aB:
	D = C | 31744
	goto i
aC:
	bO = int32(uint32(e) >> 13)
	D = (bO|base.B2i32(e&4095 != 0))&int32(uint32(e)>>12)&1 + (bO - 114688 | C)
	goto i
ax:
	if f == 2139095040 {
		goto aQ
	}
	bX = int32(uint32(f)>>13)&511 | 32256
aR:
	E = bX
	goto h
aQ:
	bX = 31744
	goto aR
ay:
	bY = int32(uint32(f) >> 13)
	E = bY + (bY|base.B2i32(f&4095 != 0))&int32(uint32(f)>>12)&1 - 114688
	goto h
at:
	if g != 2139095040 {
		goto aS
	}
	b8 = 0
aT:
	G = F | b8 | 31744
	goto g
aS:
	b8 = int32(uint32(g)>>13)&511 | 512
	goto aT
au:
	G = F | 31744
	goto g
av:
	b9 = int32(uint32(g) >> 13)
	G = (b9|base.B2i32(g&4095 != 0))&int32(uint32(g)>>12)&1 + (b9 - 114688 | F)
	goto g
aq:
	if h == 2139095040 {
		goto aU
	}
	ch = int32(uint32(h)>>13)&511 | 32256
aV:
	H = ch
	goto f
aU:
	ch = 31744
	goto aV
ar:
	ci = int32(uint32(h) >> 13)
	H = ci + (ci|base.B2i32(h&4095 != 0))&int32(uint32(h)>>12)&1 - 114688
	goto f
am:
	if i != 2139095040 {
		goto aW
	}
	cr = 0
aX:
	J = I | cr | 31744
	goto e
aW:
	cr = int32(uint32(i)>>13)&511 | 512
	goto aX
an:
	J = I | 31744
	goto e
ao:
	cs = int32(uint32(i) >> 13)
	J = (cs|base.B2i32(i&4095 != 0))&int32(uint32(i)>>12)&1 + (cs - 114688 | I)
	goto e
ai:
	if ae&4503599627370495 == 0 {
		goto aY
	}
	cA = int32(uint32(w)>>10)&511 | 512
aZ:
	N = K | cA | 31744
	goto d
aY:
	cA = 0
	goto aZ
aj:
	N = K | 31744
	goto d
ak:
	cC = int32(uint32(w) >> 10)
	N = (cC|base.B2i32(w&511|cB != 0))&int32(uint32(w)>>9)&1 + (cC&2097151 - 1032192 | K)
	goto d
E:
	cK = base.I32_wrap_i64(bf)
	goto F
c:
	er = *(*int32)(unsafe.Add(b, uint32(l0)))
	es = *(*int32)(unsafe.Add(b, uint32(er&-1048576)+32))
	x = l2 * O
	m.StepsLeft = a - 1
	cR = Fn1061(m, x)
	b = m.M
	a = m.StepsLeft
	if cR == 0 {
		goto a0
	}
	j = cR
a1:
	if x != 0 {
		goto a2
	}
a3:
	eA = *(*int32)(unsafe.Add(b, uint32(l1)))
	eB = *(*int32)(unsafe.Add(b, uint32(eA)))
	aO = *(*int32)(unsafe.Add(b, uint32(eB)))
	cV = 25494368
	if uint32(aO) < uint32(cV) {
		goto a4
	}
	cW = cV
a5:
	if uint32(aO) < 25494080 {
		goto a6
	}
	cX = cW
a7:
	cY = base.I32_div_s(aO-cX, int32(24))
	switch cY {
	case 0:
		goto a8
	case 1, 8:
		goto a9
	case 2:
		goto ba
	case 3:
		goto bb
	case 4:
		goto bc
	case 5:
		goto bd
	case 6:
		goto be
	case 7:
		goto bf
	default:
		goto P
	case 11:
		goto b
	}
K:
	O = 2
	goto c
O:
	O = 16
	goto c
M:
	O = 8
	goto c
L:
	O = 4
	goto c
N:
	cO = 1
	cP = l2 << (uint(cO) % 32)
	if cP == 0 {
		s = cO
		goto a
	}
	bg = *(*int64)(unsafe.Add(b, uint32(l1+40)))
	if bg&-4294967296 != -523986010112 {
		goto bg
	}
	cQ = 0
bh:
	base.MemoryCopy(m, v, cQ, cP)
	m.StepsLeft = a
	return 1
G:
	cM = 25494080
	goto H
I:
	cN = 25493792
	goto J
bg:
	cQ = base.I32_wrap_i64(bg)
	goto bh
a0:
	P = 0
	et = m.G1
	cS = *(*int32)(unsafe.Add(b, uint32(et+172)))
	cT = *(*int32)(unsafe.Add(b, uint32(es)))
	eu = *(*int32)(unsafe.Add(b, uint32(cT)+68))
	if cS != eu {
		aN = P
		goto u
	}
	ev = *(*int32)(unsafe.Add(b, uint32(cS)+112))
	ew = *(*int32)(unsafe.Add(b, uint32(ev)+968))
	if ew != 0 {
		aN = P
		goto u
	}
	m.StepsLeft = a - 1
	Fn3511(m, cT+832)
	b = m.M
	a = m.StepsLeft
	switch P {
	case 0:
		goto bi
	case 1:
		goto bj
	case 2:
		goto bk
	default:
	}
	*(*int32)(unsafe.Add(b, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
v:
	if ag == 0 {
		s = P
		goto a
	}
	j = ag
	goto a1
u:
	ag = aN
	goto v
bi:
	m.StepsLeft = a - 1
	ez = Fn1061(m, x)
	b = m.M
	a = m.StepsLeft
	aN = ez
	goto u
bk:
	m.StepsLeft = a - 1
	ey = Fn1064(m, P, x)
	b = m.M
	a = m.StepsLeft
	ag = ey
	goto v
bj:
	m.StepsLeft = a - 1
	ex = Fn1063(m, x, 1)
	b = m.M
	a = m.StepsLeft
	ag = ex
	goto v
a2:
	bh = *(*int64)(unsafe.Add(b, uint32(l1+40)))
	if bh&-4294967296 != -523986010112 {
		goto bl
	}
	cU = 0
bm:
	base.MemoryCopy(m, j, cU, x)
	goto a3
bl:
	cU = base.I32_wrap_i64(bh)
	goto bm
b:
	m.StepsLeft = a - 1
	Fn1062(m, j)
	b = m.M
	a = m.StepsLeft
	m.StepsLeft = a
	return 1
bf:
	d1 = l2
	ba = v
	bb = j
bn:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	af = *(*int64)(unsafe.Add(b, uint32(bb)))
	ab = base.I32_wrap_i64(int64(uint64(af)>>48)) & 32768
	y = base.I32_wrap_i64(int64(uint64(af) >> 32))
	ac = y & 2147483647
	if 2146435072 <= uint32(ac) {
		goto bo
	}
	if 1089470464 <= uint32(ac) {
		goto bp
	}
	d3 = base.I32_wrap_i64(af)
	if 1058013184 <= uint32(ac) {
		goto bq
	}
	if uint32(ac) < 1046478848 {
		ad = ab
		goto l
	}
	bc = y&1048575 | 1048576
	d5 = int32(uint32(ac) >> 20)
	d6 = 1018 - d5
	d7 = int32(uint32(bc) >> (uint(1019-d5) % 32))
	d8 = -1
	ad = int32(uint32(bc)>>(uint(d6)%32))&(d7|base.B2i32(bc&int32(int64(d8<<(uint(d6)%32))^int64(d8))|d3 != 0))&1 + (ab | d7)
l:
	*(*uint16)(unsafe.Add(b, uint32(ba))) = uint16(ad)
	d9 = d1 - 1
	if d9 != 0 {
		d1 = d9
		ba = ba + 2
		bb = bb + 8
		goto bn
	}
	goto b
be:
	dS = l2
	a7 = v
	a8 = j
br:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	dT = *(*int32)(unsafe.Add(b, uint32(a8)))
	Z = int32(uint32(dT)>>16) & 32768
	r = dT & 2147483647
	if 2139095040 <= uint32(r) {
		goto bs
	}
	if 1199570944 <= uint32(r) {
		goto bt
	}
	if 947912704 <= uint32(r) {
		goto bu
	}
	if uint32(r) < 855638016 {
		aa = Z
		goto m
	}
	a9 = r&8388607 | 8388608
	dW = int32(uint32(r) >> 23)
	dX = 125 - dW
	dY = int32(uint32(a9) >> (uint(126-dW) % 32))
	dZ = -1
	aa = int32(uint32(a9)>>(uint(dX)%32))&(dY|base.B2i32(a9&int32(int64(dZ<<(uint(dX)%32))^int64(dZ)) != 0))&1 + (Z | dY)
m:
	*(*uint16)(unsafe.Add(b, uint32(a7))) = uint16(aa)
	d0 = dS - 1
	if d0 != 0 {
		dS = d0
		a7 = a7 + 2
		a8 = a8 + 4
		goto br
	}
	goto b
bd:
	a4 = j
	dK = l2
	a5 = v
bv:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eH = *(*int32)(unsafe.Add(b, uint32(a4)))
	q = base.I32_reinterpret_f32(base.F32_convert_i32_u(eH))
	if 2139095040 <= uint32(q) {
		goto bw
	}
	if 1199570943 < uint32(q) {
		Y = 31744
		goto n
	}
	if 947912704 <= uint32(q) {
		goto bx
	}
	if uint32(q) < 855638016 {
		Y = 0
		goto n
	}
	a6 = q&8388607 | 8388608
	dN = int32(uint32(q) >> 23)
	dO = 125 - dN
	dP = int32(uint32(a6) >> (uint(126-dN) % 32))
	dQ = -1
	Y = int32(uint32(a6)>>(uint(dO)%32))&(dP|base.B2i32(a6&int32(int64(dQ<<(uint(dO)%32))^int64(dQ)) != 0))&1 + dP
n:
	*(*uint16)(unsafe.Add(b, uint32(a5))) = uint16(Y)
	dR = dK - 1
	if dR != 0 {
		a4 = a4 + 4
		dK = dR
		a5 = a5 + 2
		goto bv
	}
	goto b
bc:
	dB = l2
	a1 = v
	a2 = j
by:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eG = *(*int32)(unsafe.Add(b, uint32(a2)))
	dC = base.I32_reinterpret_f32(base.F32_convert_i32_s(eG))
	W = int32(uint32(dC)>>16) & 32768
	p = dC & 2147483647
	if 2139095040 <= uint32(p) {
		goto bz
	}
	if 1199570944 <= uint32(p) {
		goto bA
	}
	if 947912704 <= uint32(p) {
		goto bB
	}
	if uint32(p) < 855638016 {
		X = W
		goto o
	}
	a3 = p&8388607 | 8388608
	dF = int32(uint32(p) >> 23)
	dG = 125 - dF
	dH = int32(uint32(a3) >> (uint(126-dF) % 32))
	dI = -1
	X = int32(uint32(a3)>>(uint(dG)%32))&(dH|base.B2i32(a3&int32(int64(dI<<(uint(dG)%32))^int64(dI)) != 0))&1 + (W | dH)
o:
	*(*uint16)(unsafe.Add(b, uint32(a1))) = uint16(X)
	dJ = dB - 1
	if dJ != 0 {
		dB = dJ
		a1 = a1 + 2
		a2 = a2 + 4
		goto by
	}
	goto b
bb:
	aY = j
	ds = l2
	aZ = v
bC:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eF = int32(*(*uint16)(unsafe.Add(b, uint32(aY))))
	o = base.I32_reinterpret_f32(base.F32_convert_i32_u(eF))
	if 2139095040 <= uint32(o) {
		goto bD
	}
	if 1199570943 < uint32(o) {
		V = 31744
		goto p
	}
	if 947912704 <= uint32(o) {
		goto bE
	}
	if uint32(o) < 855638016 {
		V = 0
		goto p
	}
	a0 = o&8388607 | 8388608
	dv = int32(uint32(o) >> 23)
	dw = 125 - dv
	dx = int32(uint32(a0) >> (uint(126-dv) % 32))
	dy = -1
	V = int32(uint32(a0)>>(uint(dw)%32))&(dx|base.B2i32(a0&int32(int64(dy<<(uint(dw)%32))^int64(dy)) != 0))&1 + dx
p:
	dz = 2
	*(*uint16)(unsafe.Add(b, uint32(aZ))) = uint16(V)
	dA = ds - 1
	if dA != 0 {
		aY = aY + dz
		ds = dA
		aZ = aZ + dz
		goto bC
	}
	goto b
ba:
	di = l2
	aV = v
	aW = j
bF:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eE = int32(*(*int16)(unsafe.Add(b, uint32(aW))))
	dj = base.I32_reinterpret_f32(base.F32_convert_i32_s(eE))
	T = int32(uint32(dj)>>16) & 32768
	n = dj & 2147483647
	if 2139095040 <= uint32(n) {
		goto bG
	}
	if 1199570944 <= uint32(n) {
		goto bH
	}
	if 947912704 <= uint32(n) {
		goto bI
	}
	if uint32(n) < 855638016 {
		U = T
		goto q
	}
	aX = n&8388607 | 8388608
	dm = int32(uint32(n) >> 23)
	dn = 125 - dm
	do = int32(uint32(aX) >> (uint(126-dm) % 32))
	dp = -1
	U = int32(uint32(aX)>>(uint(dn)%32))&(do|base.B2i32(aX&int32(int64(dp<<(uint(dn)%32))^int64(dp)) != 0))&1 + (T | do)
q:
	dq = 2
	*(*uint16)(unsafe.Add(b, uint32(aV))) = uint16(U)
	dr = di - 1
	if dr != 0 {
		di = dr
		aV = aV + dq
		aW = aW + dq
		goto bF
	}
	goto b
a9:
	aS = j
	c9 = l2
	aT = v
bJ:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eD = int32(*(*uint8)(unsafe.Add(b, uint32(aS))))
	l = base.I32_reinterpret_f32(base.F32_convert_i32_u(eD))
	if 2139095040 <= uint32(l) {
		goto bK
	}
	if 1199570943 < uint32(l) {
		S = 31744
		goto r
	}
	if 947912704 <= uint32(l) {
		goto bL
	}
	if uint32(l) < 855638016 {
		S = 0
		goto r
	}
	aU = l&8388607 | 8388608
	dc = int32(uint32(l) >> 23)
	dd = 125 - dc
	de = int32(uint32(aU) >> (uint(126-dc) % 32))
	df = -1
	S = int32(uint32(aU)>>(uint(dd)%32))&(de|base.B2i32(aU&int32(int64(df<<(uint(dd)%32))^int64(df)) != 0))&1 + de
r:
	dg = 1
	*(*uint16)(unsafe.Add(b, uint32(aT))) = uint16(S)
	dh = c9 - dg
	if dh != 0 {
		aS = aS + dg
		c9 = dh
		aT = aT + 2
		goto bJ
	}
	goto b
a8:
	aP = j
	cZ = l2 - cY
	aQ = v
bM:
	a--
	if a < 0 {
		a = base.StepsOut(m, a)
	}
	eC = int32(*(*int8)(unsafe.Add(b, uint32(aP))))
	c0 = base.I32_reinterpret_f32(base.F32_convert_i32_s(eC))
	Q = int32(uint32(c0)>>16) & 32768
	k = c0 & 2147483647
	if 2139095040 <= uint32(k) {
		goto bN
	}
	if 1199570944 <= uint32(k) {
		goto bO
	}
	if 947912704 <= uint32(k) {
		goto bP
	}
	if uint32(k) < 855638016 {
		R = Q
		goto s
	}
	aR = k&8388607 | 8388608
	c3 = int32(uint32(k) >> 23)
	c4 = 125 - c3
	c5 = int32(uint32(aR) >> (uint(126-c3) % 32))
	c6 = -1
	R = int32(uint32(aR)>>(uint(c4)%32))&(c5|base.B2i32(aR&int32(int64(c6<<(uint(c4)%32))^int64(c6)) != 0))&1 + (Q | c5)
s:
	c7 = 1
	*(*uint16)(unsafe.Add(b, uint32(aQ))) = uint16(R)
	c8 = cZ - c7
	if c8 != 0 {
		aP = aP + c7
		cZ = c8
		aQ = aQ + 2
		goto bM
	}
	goto b
a4:
	cW = 25494080
	goto a5
a6:
	cX = 25493792
	goto a7
bN:
	if k != 2139095040 {
		goto bQ
	}
	c1 = 0
bR:
	R = Q | c1 | 31744
	goto s
bQ:
	c1 = int32(uint32(k)>>13)&511 | 512
	goto bR
bO:
	R = Q | 31744
	goto s
bP:
	c2 = int32(uint32(k) >> 13)
	R = (c2|base.B2i32(k&4095 != 0))&int32(uint32(k)>>12)&1 + (c2 - 114688 | Q)
	goto s
bK:
	if l == 2139095040 {
		goto bS
	}
	da = int32(uint32(l)>>13)&511 | 32256
bT:
	S = da
	goto r
bS:
	da = 31744
	goto bT
bL:
	db = int32(uint32(l) >> 13)
	S = db + (db|base.B2i32(l&4095 != 0))&int32(uint32(l)>>12)&1 - 114688
	goto r
bG:
	if n != 2139095040 {
		goto bU
	}
	dk = 0
bV:
	U = T | dk | 31744
	goto q
bU:
	dk = int32(uint32(n)>>13)&511 | 512
	goto bV
bH:
	U = T | 31744
	goto q
bI:
	dl = int32(uint32(n) >> 13)
	U = (dl|base.B2i32(n&4095 != 0))&int32(uint32(n)>>12)&1 + (dl - 114688 | T)
	goto q
bD:
	if o == 2139095040 {
		goto bW
	}
	dt = int32(uint32(o)>>13)&511 | 32256
bX:
	V = dt
	goto p
bW:
	dt = 31744
	goto bX
bE:
	du = int32(uint32(o) >> 13)
	V = du + (du|base.B2i32(o&4095 != 0))&int32(uint32(o)>>12)&1 - 114688
	goto p
bz:
	if p != 2139095040 {
		goto bY
	}
	dD = 0
bZ:
	X = W | dD | 31744
	goto o
bY:
	dD = int32(uint32(p)>>13)&511 | 512
	goto bZ
bA:
	X = W | 31744
	goto o
bB:
	dE = int32(uint32(p) >> 13)
	X = (dE|base.B2i32(p&4095 != 0))&int32(uint32(p)>>12)&1 + (dE - 114688 | W)
	goto o
bw:
	if q == 2139095040 {
		goto b0
	}
	dL = int32(uint32(q)>>13)&511 | 32256
b1:
	Y = dL
	goto n
b0:
	dL = 31744
	goto b1
bx:
	dM = int32(uint32(q) >> 13)
	Y = dM + (dM|base.B2i32(q&4095 != 0))&int32(uint32(q)>>12)&1 - 114688
	goto n
bs:
	if r != 2139095040 {
		goto b2
	}
	dU = 0
b3:
	aa = Z | dU | 31744
	goto m
b2:
	dU = int32(uint32(r)>>13)&511 | 512
	goto b3
bt:
	aa = Z | 31744
	goto m
bu:
	dV = int32(uint32(r) >> 13)
	aa = (dV|base.B2i32(r&4095 != 0))&int32(uint32(r)>>12)&1 + (dV - 114688 | Z)
	goto m
bo:
	if af&4503599627370495 == 0 {
		goto b4
	}
	d2 = int32(uint32(y)>>10)&511 | 512
b5:
	ad = ab | d2 | 31744
	goto l
b4:
	d2 = 0
	goto b5
bp:
	ad = ab | 31744
	goto l
bq:
	d4 = int32(uint32(y) >> 10)
	ad = (d4|base.B2i32(y&511|d3 != 0))&int32(uint32(y)>>9)&1 + (d4&2097151 - 1032192 | ab)
	goto l
}
func Fn6436(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	var hj uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ax, hk, c3, hl, d, ad, hm, c4, hn, ho, hp, hq, hr, c5, c6, c7 int32
	var hs, c8, aV, aW, c9, ht, J, da, hu, hv, hw, hx, hy, hz, l, aX int32
	var hA, db, hB, dc, aY, hC, hD, dd, de, hE, hF, df, hG, dg, dh, hH int32
	var hI, di, hJ, A, hK, dj, dk, hL, dl, hM, hN, hO, aZ, dm, hP, hQ int32
	var hR, hS, ae, dn, hT, K, do, hU, hV, hW, hX, hY, hZ, n, a0, h0 int32
	var dp, h1, dq, a1, h2, h3, dr, ds, h4, h5, dt, h6, du, dv, h7, h8 int32
	var dw, h9, g, dx, ia, ib, ic, a2, dy, id, ie, dz, dA, ig, ih, ii int32
	var ij, ik, j, il, a3, dB, im, in, a4, io, dC, ip, dD, dE, iq, ir int32
	var is, dF, dG, it, iu, dH, iv, dI, dJ, iw, ix, a5, iy, s, iz, dK int32
	var a6, dL, dM, dN, a7, iA, iB, dO, iC, iD, dP, iE, iF, iG, iH, dQ int32
	var a8, iI, iJ, iK, dR, a9, iL, iM, iN, iO, ba, dS, iP, iQ, iR, iS int32
	var dT, iT, dU, iU, iV, iW, iX, iY, dV, bb, iZ, i0, dW, i1, x, i2 int32
	var i3, dX, dY, i4, i5, i6, i7, dZ, i8, c, af, ag, ay, i9, ah, d0 int32
	var ja, jb, jc, bc, d1, az, d2, bd, be, d3, d4, d5, d6, jd, d7, d8 int32
	var d9, ea, bf, bg, bh, eb, je, ec, ed, ee, ai, jf, aj, ef, eg, aA int32
	var eh, bi, ei, bj, ej, ek, el, em, jg, en, eo, ep, eq, er, bk, bl int32
	var bm, es, et, jh, eu, ev, ew, ex, ey, ez, bn, ji, jj, q, aB, jk int32
	var eA, jl, jm, jn, jo, jp, eB, jq, eC, eD, eE, jr, js, eF, jt, eG int32
	var eH, bo, bp, ju, t, jv, eI, bq, eJ, eK, eL, br, jw, jx, eM, jy int32
	var jz, eN, jA, jB, jC, jD, eO, bs, jE, jF, jG, eP, jH, u, bt, jI int32
	var eQ, jJ, eR, bu, jK, jL, eS, eT, jM, jN, eU, jO, eV, eW, jP, jQ int32
	var bv, jR, v, jS, eX, bw, eY, eZ, e0, bx, jT, jU, e1, jV, jW, e2 int32
	var jX, jY, jZ, j0, e3, by, j1, j2, j3, e4, j4, j5, j6, ak, e5, j7 int32
	var e6, B, j8, j9, ka, aC, e7, k, aD, L, e8, bz, e9, bA, fa, fb int32
	var bB, kb, kc, fc, fd, bC, bD, bE, fe, ff, fg, kd, C, bF, bG, bH int32
	var bI, fh, fi, bJ, ke, fj, aE, bK, bL, kf, D, bM, al, bN, fk, fl int32
	var kg, kh, fm, fn, bO, bP, fo, bQ, fp, fq, fr, fs, ft, bR, fu, bS int32
	var fv, bT, bU, fw, ki, kj, kk, fx, fy, kl, km, fz, fA, bV, fB, fC int32
	var kn, fD, fE, bW, bX, fF, bY, fG, fH, fI, fJ, fK, bZ, fL, b0, fM int32
	var b1, b2, fN, ko, h, N, O, kp, kq, b3, o, fO, fP, kr, ks, kt int32
	var fQ, fR, fS, ku, b4, kv, kw, kx, ky, fT, fU, kz, aF, aG, fV, kA int32
	var kB, kC, e, kD, kE, fW, kF, kG, kH, fX, kI, kJ, fY, fZ, i, b5 int32
	var P, f0, f1, b6, f2, b7, f3, f4, b8, kK, f5, f6, f7, b9, ca, f8 int32
	var cb, f9, ga, kL, E, cc, cd, ce, cf, gb, gc, cg, kM, gd, aH, ch int32
	var ci, kN, Q, cj, R, ge, gf, kO, kP, gg, gh, ck, cl, gi, cm, gj int32
	var gk, gl, gm, cn, gn, gp, co, gq, cp, cq, gr, kQ, kR, kS, gs, gt int32
	var kT, kU, gu, gv, cr, gw, gx, gy, kV, gz, gA, cs, ct, gB, cu, gC int32
	var gD, gE, gF, cv, gG, gH, cw, gI, cx, cy, gJ, kW, y, F, G, kX int32
	var aI, f, kY, kZ, gK, k0, k1, k2, S, k3, k4, cz, k5, k6, H, k7 int32
	var T, am, aJ, k8, cA, k9, la, lb, lc, ld, le, lf, lg, lh, li, cB int32
	var lj, an, lk, ll, cC, lm, ln, lo, lp, gL, gM, cD, I, gN, gO, lq int32
	var U, ao, aK, lr, cE, ls, lt, lu, lv, lw, lx, ly, lz, lA, lB, cF int32
	var lC, ap, lD, lE, gP, lF, V, gQ, lG, lH, lI, cG, cH, gR, lJ, lK int32
	var lL, lM, cI, gS, lN, gT, lO, W, aq, lP, lQ, lR, cJ, cK, lS, lT int32
	var aL, lU, cL, lV, lW, lX, lY, lZ, l3, l4, l5, l6, l7, gU, ar, l8 int32
	var X, as, aM, l9, cM, ma, mb, mc, md, me, mf, mg, mh, mi, mj, cN int32
	var mk, at, ml, mm, gV, gW, au, mn, Y, r, aN, mo, cO, mp, mq, mr int32
	var ms, mt, mu, mv, mw, mx, my, cP, cQ, mz, av, mA, mB, mC, Z, mD int32
	var mE, gX, mF, p, aw, cR, mG, gY, mH, gZ, g0, mI, mJ, mK, g1, g2 int32
	var mL, mM, g3, mN, g4, g5, mO, mP, cS, mQ, w, mR, g6, cT, g7, g8 int32
	var g9, cU, mS, mT, ha, mU, mV, hb, mW, mX, mY, mZ, hc, cV, m0, m1 int32
	var m2, hd, z int32
	var m3, m4, m5, he, m6, hf, m7, m8, m9, cW, cX, na, nb, aO, aP, nc int64
	var aQ, nd, ne, nf, ng, hg, nh, ni, nj, cY, cZ, nk, nl, aR, aS, nm int64
	var aT, aU, aa, c0, hh, hi, ab, c1, nn, ac, c2 int64
	_, _, _, _, _, _, _ = iI, jE, j1, kt, kx, kC, m0
	ax = 0
	hk = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hk == ax {
		z = 1
		goto d
	}
	c3 = 0
	hl = m.G0
	d = hl - 48
	m.G0 = d
	ad = *(*int32)(unsafe.Add(a, uint32(l2)))
	hm = *(*int32)(unsafe.Add(a, uint32(ad)))
	c4 = *(*int32)(unsafe.Add(a, uint32(hm)))
	hn = *(*int32)(unsafe.Add(a, uint32(c4)+4))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)))
	if l0 == ho {
		goto ab
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	c8 = 12
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = d + c8
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l1 + c8
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = hs
	aV = 1
	aW = *(*int32)(unsafe.Add(a, uint32(l2)))
	c9 = *(*int32)(unsafe.Add(a, uint32(aW)))
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(c9)+4)))
	if ht&48 != 0 {
		A = aW
		goto w
	}
	J = aW
	da = c9
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hu = *(*int32)(unsafe.Add(a, uint32(J)+8))
	hv = *(*int32)(unsafe.Add(a, uint32(hu)+4))
	if hv != 25437567 {
		A = J
		goto w
	}
	hw = *(*int32)(unsafe.Add(a, uint32(J&-1048576)+4))
	hx = *(*int32)(unsafe.Add(a, uint32(hw)+672))
	hy = *(*int32)(unsafe.Add(a, uint32(da)))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)))
	if hx == hz {
		A = J
		goto w
	}
	l = *(*int32)(unsafe.Add(a, uint32(J+16)))
	if l == 0 {
		goto f
	}
	aX = l & -1048576
	hA = *(*int32)(unsafe.Add(a, uint32(aX)))
	if hA != 0 {
		goto f
	}
	db = aX - -64
	hB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(db+int32(uint32(l)>>6)&16380-256)))))
	dc = int32(uint32(l) >> 3)
	if int32(uint32(hB)>>(uint(dc)%32))&1 != 0 {
		goto f
	}
	aY = *(*int32)(unsafe.Add(a, uint32(aX)+32))
	hC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aY)+8))))
	if hC != 0 {
		goto ad
	}
	hG = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	if hG == 1 {
		goto f
	}
	dg = 1
	dh = dc&131071 + dg
	hH = 0
	hI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(db+int32(uint32(dh)>>3)&32764-256)))))
	if int32(uint32(hI)>>(uint(dh)%32))&dg == hH {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3593(m, l)
	a = m.M
	b = m.StepsLeft
f:
	di = *(*int32)(unsafe.Add(a, uint32(l)))
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(di)+4)))
	if hJ&48 == 0 {
		J = l
		da = di
		goto ac
	}
	A = l
w:
	*(*int32)(unsafe.Add(a, uint32(l2))) = A
	hK = *(*int32)(unsafe.Add(a, uint32(A)))
	dj = *(*int32)(unsafe.Add(a, uint32(hK)))
	dk = *(*int32)(unsafe.Add(a, uint32(dj)+4))
	hL = *(*int32)(unsafe.Add(a, uint32(dk)))
	if hL == l0 {
		x = aV
		goto e
	}
	dl = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dl == 25395224 {
		goto B
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if hM == 0 {
		goto ae
	}
af:
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1 + 52
	hO = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hO
	m.StepsLeft = b - 1
	m3 = Fn5054(m, A)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = m3
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25436552
	aZ = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(aZ)
	m.StepsLeft = b - 1
	dm = Fn5055(m, l1, 25436536, d+40, aZ, d+24)
	a = m.M
	b = m.StepsLeft
	hP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hQ
	*(*int32)(unsafe.Add(a, uint32(l2))) = dm
	x = base.B2i32(dm != aZ)
e:
	i2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	i3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i3
	dX = x
ag:
	m.G0 = d + 48
	if dX == 0 {
		z = c3
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(l2)))
	i4 = *(*int32)(unsafe.Add(a, uint32(dY)))
	i5 = *(*int32)(unsafe.Add(a, uint32(i4)))
	i6 = *(*int32)(unsafe.Add(a, uint32(i5)+4))
	i7 = *(*int32)(unsafe.Add(a, uint32(i6)))
	if l0 != i7 {
		goto ah
	}
	p = dY
ai:
	aw = 1
	cR = p & -1048576
	mG = *(*int32)(unsafe.Add(a, uint32(cR)))
	if mG != 0 {
		z = aw
		goto d
	}
	gY = cR - -64
	mH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gY+int32(uint32(p)>>6)&16380-256)))))
	gZ = int32(uint32(p) >> 3)
	if int32(uint32(mH)>>(uint(gZ)%32))&1 != 0 {
		z = aw
		goto d
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(cR)+32))
	mI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g0)+8))))
	if mI != 0 {
		goto aj
	}
	mN = *(*int32)(unsafe.Add(a, uint32(g0)+12))
	if mN == 1 {
		z = aw
		goto d
	}
	g4 = 1
	g5 = gZ&131071 + g4
	mO = 0
	mP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gY+int32(uint32(g5)>>3)&32764-256)))))
	if int32(uint32(mP)>>(uint(g5)%32))&g4 == mO {
		z = aw
		goto d
	}
	cS = 0
	mQ = m.G0
	w = mQ - 16
	m.G0 = w
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(cS)
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(cS)
	mR = m.G1
	g6 = *(*int32)(unsafe.Add(a, uint32(mR+172)))
	if g6 != 0 {
		goto ak
	}
	g9 = cS
al:
	cU = p & -1048576
	mS = *(*int32)(unsafe.Add(a, uint32(cU)))
	if mS == 0 {
		goto am
	}
	mT = *(*int32)(unsafe.Add(a, uint32(p&-8-8)))
	ha = mT & -4
an:
	mU = *(*int32)(unsafe.Add(a, uint32(ha)))
	mV = *(*int32)(unsafe.Add(a, uint32(mU)+12))
	if mV != 1 {
		goto ao
	}
	hc = g9
ap:
	if hc == 0 {
		goto C
	}
	cV = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if cV == 0 {
		goto C
	}
	m0 = 8
	m1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cV)+8))))
	m2 = m1 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(cV)+8)), uint32(m2))
C:
	m.G0 = w + 16
	z = aw
d:
	m.StepsLeft = b
	return z
ab:
	hp = *(*int32)(unsafe.Add(a, uint32(c4)))
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(hp)+6)))
	if hq&2 != 0 {
		goto aq
	}
	c7 = ad
ar:
	*(*int32)(unsafe.Add(a, uint32(l2))) = c7
	dX = 1
	goto ag
aq:
	hr = *(*int32)(unsafe.Add(a, uint32(ad+56)))
	c5 = *(*int32)(unsafe.Add(a, uint32(hr)+840))
	if c5 != 0 {
		goto as
	}
	c6 = ad
at:
	c7 = c6
	goto ar
as:
	c6 = c5
	goto at
ad:
	hD = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	dd = 7
	de = l & dd
	if de == dd {
		goto au
	}
	df = de
av:
	m.StepsLeft = b - 1
	Fn3508(m, hD, l&-8, df)
	a = m.M
	b = m.StepsLeft
	goto f
au:
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	hF = *(*int32)(unsafe.Add(a, uint32(hE<<2)+uint32(_consts[1])))
	df = hF
	goto av
B:
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(dl)+6)))
	if hR&2 == 0 {
		goto b
	}
	hS = *(*int32)(unsafe.Add(a, uint32(A+56)))
	ae = *(*int32)(unsafe.Add(a, uint32(hS)+840))
	if ae == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = ae
	dn = *(*int32)(unsafe.Add(a, uint32(ae)))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(dn)+4)))
	if hT&48 != 0 {
		g = ae
		goto x
	}
	K = ae
	do = dn
aw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hU = *(*int32)(unsafe.Add(a, uint32(K)+8))
	hV = *(*int32)(unsafe.Add(a, uint32(hU)+4))
	if hV != 25437567 {
		g = K
		goto x
	}
	hW = *(*int32)(unsafe.Add(a, uint32(K&-1048576)+4))
	hX = *(*int32)(unsafe.Add(a, uint32(hW)+672))
	hY = *(*int32)(unsafe.Add(a, uint32(do)))
	hZ = *(*int32)(unsafe.Add(a, uint32(hY)))
	if hX == hZ {
		g = K
		goto x
	}
	n = *(*int32)(unsafe.Add(a, uint32(K+16)))
	if n == 0 {
		goto g
	}
	a0 = n & -1048576
	h0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	if h0 != 0 {
		goto g
	}
	dp = a0 - -64
	h1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dp+int32(uint32(n)>>6)&16380-256)))))
	dq = int32(uint32(n) >> 3)
	if int32(uint32(h1)>>(uint(dq)%32))&1 != 0 {
		goto g
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(a0)+32))
	h2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a1)+8))))
	if h2 != 0 {
		goto ax
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(a1)+12))
	if h6 == 1 {
		goto g
	}
	du = 1
	dv = dq&131071 + du
	h7 = 0
	h8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dp+int32(uint32(dv)>>3)&32764-256)))))
	if int32(uint32(h8)>>(uint(dv)%32))&du == h7 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3593(m, n)
	a = m.M
	b = m.StepsLeft
g:
	dw = *(*int32)(unsafe.Add(a, uint32(n)))
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(dw)+4)))
	if h9&48 == 0 {
		K = n
		do = dw
		goto aw
	}
	g = n
x:
	*(*int32)(unsafe.Add(a, uint32(l2))) = g
	dx = *(*int32)(unsafe.Add(a, uint32(g)))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(dx)+4)))
	if ia&48 != 0 {
		goto D
	}
	ib = *(*int32)(unsafe.Add(a, uint32(g)+8))
	if ib != 25436536 {
		goto D
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1 + 52
	ic = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = ic
	m.StepsLeft = b - 1
	m4 = Fn5054(m, g)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = m4
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25436552
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(a2)
	m.StepsLeft = b - 1
	dy = Fn5055(m, l1, 25436536, d+40, a2, d+24)
	a = m.M
	b = m.StepsLeft
	id = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ie = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(id))) = ie
	*(*int32)(unsafe.Add(a, uint32(l2))) = dy
	x = base.B2i32(dy != a2)
	goto e
ae:
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(dk)+960)))
	if hN != 1 {
		goto B
	}
	goto af
b:
	a9 = *(*int32)(unsafe.Add(a, uint32(l2)))
	iL = *(*int32)(unsafe.Add(a, uint32(a9)))
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(iL)+4)))
	if iM&48 != 0 {
		goto E
	}
	iN = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if iN != 25436536 {
		goto E
	}
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = l1 + 52
	iO = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = d + 32
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = iO
	m.StepsLeft = b - 1
	m6 = Fn5054(m, a9)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = m6
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25436552
	ba = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+24)) = uint8(ba)
	m.StepsLeft = b - 1
	dS = Fn5055(m, l1, 25436536, d+40, ba, d+24)
	a = m.M
	b = m.StepsLeft
	iP = *(*int32)(unsafe.Add(a, uint32(d)+32))
	iQ = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iQ
	*(*int32)(unsafe.Add(a, uint32(l2))) = dS
	x = base.B2i32(dS != ba)
	goto e
ax:
	h3 = *(*int32)(unsafe.Add(a, uint32(a1)+4))
	dr = 7
	ds = n & dr
	if ds == dr {
		goto ay
	}
	dt = ds
az:
	m.StepsLeft = b - 1
	Fn3508(m, h3, n&-8, dt)
	a = m.M
	b = m.StepsLeft
	goto g
ay:
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4<<2)+uint32(_consts[1])))
	dt = h5
	goto az
D:
	dz = *(*int32)(unsafe.Add(a, uint32(dx)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+4))
	ig = *(*int32)(unsafe.Add(a, uint32(dA)))
	if ig == l0 {
		goto y
	}
	ih = *(*int32)(unsafe.Add(a, uint32(dz)))
	if ih == 25395224 {
		goto y
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+88)))
	if ii == 0 {
		goto aA
	}
aB:
	ik = m.G0
	j = ik - 32
	m.G0 = j
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = l1 + 52
	il = *(*int32)(unsafe.Add(a, uint32(l1)+52))
	*(*int32)(unsafe.Add(a, uint32(l1)+52)) = j + 16
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = il
	if g != 0 {
		goto aC
	}
	he = -541165879292
aD:
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = he
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 25436552
	a3 = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+8)) = uint8(a3)
	m.StepsLeft = b - 1
	dB = Fn5055(m, l1, 25436536, j+24, a3, j+8)
	a = m.M
	b = m.StepsLeft
	im = *(*int32)(unsafe.Add(a, uint32(j)+16))
	in = *(*int32)(unsafe.Add(a, uint32(j)+20))
	*(*int32)(unsafe.Add(a, uint32(im))) = in
	m.G0 = j + 32
	*(*int32)(unsafe.Add(a, uint32(l2))) = dB
	x = base.B2i32(dB != a3)
	goto e
y:
	a4 = g & -1048576
	io = *(*int32)(unsafe.Add(a, uint32(a4)))
	if io != 0 {
		goto b
	}
	dC = a4 - -64
	ip = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dC+int32(uint32(g)>>6)&16380-256)))))
	dD = int32(uint32(g) >> 3)
	if int32(uint32(ip)>>(uint(dD)%32))&1 != 0 {
		goto b
	}
	dE = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	iq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dE)+8))))
	if iq != 0 {
		goto aE
	}
	iv = *(*int32)(unsafe.Add(a, uint32(dE)+12))
	if iv == 1 {
		goto b
	}
	dI = 1
	dJ = dD&131071 + dI
	iw = 0
	ix = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dC+int32(uint32(dJ)>>3)&32764-256)))))
	if int32(uint32(ix)>>(uint(dJ)%32))&dI == iw {
		goto b
	}
	a5 = 0
	iy = m.G0
	s = iy - 16
	m.G0 = s
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(a5)
	*(*uint8)(unsafe.Add(a, uint32(s)+8)) = uint8(a5)
	iz = m.G1
	dK = *(*int32)(unsafe.Add(a, uint32(iz+172)))
	if dK != 0 {
		goto aF
	}
	dN = a5
aG:
	a7 = g & -1048576
	iA = *(*int32)(unsafe.Add(a, uint32(a7)))
	if iA == 0 {
		goto aH
	}
	iB = *(*int32)(unsafe.Add(a, uint32(g&-8-8)))
	dO = iB & -4
aI:
	iC = *(*int32)(unsafe.Add(a, uint32(dO)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)+12))
	if iD != 1 {
		goto aJ
	}
	dQ = dN
aK:
	if dQ == 0 {
		goto F
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if a8 == 0 {
		goto F
	}
	iI = 8
	iJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a8)+8))))
	iK = iJ - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(a8)+8)), uint32(iK))
F:
	m.G0 = s + 16
	goto b
aA:
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(dA)+960)))
	if ij != 1 {
		goto y
	}
	goto aB
aC:
	m.StepsLeft = b - 1
	m5 = Fn5054(m, g)
	a = m.M
	b = m.StepsLeft
	he = m5
	goto aD
aE:
	ir = *(*int32)(unsafe.Add(a, uint32(g&-1048576)+32))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+4))
	dF = 7
	dG = g & dF
	if dG == dF {
		goto aL
	}
	dH = dG
aM:
	m.StepsLeft = b - 1
	Fn3508(m, is, g&-8, dH)
	a = m.M
	b = m.StepsLeft
	goto b
aL:
	it = int32(*(*uint8)(unsafe.Add(a, uint32(g&-4096)+4)))
	iu = *(*int32)(unsafe.Add(a, uint32(it<<2)+uint32(_consts[1])))
	dH = iu
	goto aM
aF:
	a6 = *(*int32)(unsafe.Add(a, uint32(dK)+76))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = a6
	if a6 != 0 {
		goto aN
	}
aO:
	dM = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+12)) = uint8(dM)
	dN = dM
	goto aG
aN:
	dL = 0
	m.StepsLeft = b - 1
	Fn1154(m, a6, 8495374, dL, s+8, 31, dL)
	a = m.M
	b = m.StepsLeft
	goto aO
aP:
	dR = 0
	m.StepsLeft = b - 1
	Fn10874(m, dR, dR)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	dO = a7 + 32
	goto aI
aJ:
	dP = *(*int32)(unsafe.Add(a, uint32(a7)+4))
	iE = *(*int32)(unsafe.Add(a, uint32(dP)+3444))
	if iE == 0 {
		goto aP
	}
	iF = *(*int32)(unsafe.Add(a, uint32(dP)+3440))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	m.StepsLeft = b - 1
	Fn3524(m, iG, g)
	a = m.M
	b = m.StepsLeft
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(s)+12)))
	dQ = iH
	goto aK
E:
	iR = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	iS = *(*int32)(unsafe.Add(a, uint32(iR)+572))
	dT = *(*int32)(unsafe.Add(a, uint32(iS)+4))
	if dT == 0 {
		x = aV
		goto e
	}
	iT = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	dU = iT + 1
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = dU
	iU = *(*int32)(unsafe.Add(a, uint32(l1)+108))
	if uint32(iU) <= uint32(dU) {
		goto G
	}
	iV = *(*int32)(unsafe.Add(a, uint32(l1)+92))
	if uint32(d) <= uint32(iV) {
		goto G
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l1)+88))
	m.StepsLeft = b - 1
	m.T0[dT].(func(*base.Module, int32, int32, int32, int32, int32, int32))(m, l1, iW+72, 8637760, l2, d+20, l2)
	a = m.M
	b = m.StepsLeft
	iX = *(*int32)(unsafe.Add(a, uint32(l2)))
	iY = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = iY - 1
	if iX != 0 {
		x = aV
		goto e
	}
aQ:
	x = 0
	goto e
G:
	dV = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l1)+84))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(bb)+1304)))
	i0 = 1
	*(*uint8)(unsafe.Add(a, uint32(bb)+1304)) = uint8(i0)
	m.StepsLeft = b - 1
	Fn1069(m, l1, 135, dV)
	a = m.M
	b = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(l1)+1100))
	if base.B2i32(dW < 2)|base.B2i32(dW == 3) == dV {
		goto aR
	}
aS:
	*(*uint8)(unsafe.Add(a, uint32(bb)+1304)) = uint8(iZ)
	i1 = *(*int32)(unsafe.Add(a, uint32(l1)+104))
	*(*int32)(unsafe.Add(a, uint32(l1)+104)) = i1 - 1
	goto aQ
aR:
	*(*int32)(unsafe.Add(a, uint32(l1)+1100)) = 4
	goto aS
ah:
	dZ = 0
	i8 = m.G0
	c = i8 - 80
	m.G0 = c
	af = c + 24
	ag = l0 + 16
	ay = *(*int32)(unsafe.Add(a, uint32(l2)))
	i9 = *(*int32)(unsafe.Add(a, uint32(ag)+20))
	if i9 == dZ {
		goto a
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	d0 = -2
	ja = *(*int32)(unsafe.Add(a, uint32(ay)))
	jb = *(*int32)(unsafe.Add(a, uint32(ja)))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+4))
	bc = *(*int32)(unsafe.Add(a, uint32(jc)))
	d1 = bc * -480352335
	if uint32(d1) <= 1 {
		goto aT
	}
	az = d1 & d0
aU:
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+8)))
	bd = int32(uint32(az) >> (uint(d2) % 32))
	be = *(*int32)(unsafe.Add(a, uint32(ah+bd<<2)))
	if be == 0 {
		goto a
	}
	d3 = 32 - d2
	if ah != 0 {
		goto aV
	}
	d4 = 0
aW:
	d5 = ah + d4<<2
	if az == be&-2 {
		goto aX
	}
aY:
	d7 = -1
	d8 = int32(int64(d7<<(uint(d3)%32)) ^ int64(d7))
	d9 = d8 & (bd + 1)
	ea = *(*int32)(unsafe.Add(a, uint32(ah+d9<<2)))
	if ea == 0 {
		goto a
	}
	bf = 2
	bg = ea
	bh = d9
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if az == bg&-2 {
		goto a0
	}
a1:
	ec = (bf + bh) & d8
	ed = *(*int32)(unsafe.Add(a, uint32(ah+ec<<2)))
	if ed != 0 {
		bf = bf + 1
		bg = ed
		bh = ec
		goto aZ
	}
a:
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 0
	*(*int64)(unsafe.Add(a, uint32(af))) = 0
a2:
	bn = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bn == 0 {
		goto H
	}
	ji = *(*int32)(unsafe.Add(a, uint32(c)+28))
	jj = *(*int32)(unsafe.Add(a, uint32(ji)))
	if uint32(jj) < 2 {
		goto H
	}
	q = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	if q == 0 {
		goto h
	}
	aB = q & -1048576
	jk = *(*int32)(unsafe.Add(a, uint32(aB)))
	if jk != 0 {
		goto h
	}
	eA = *(*int32)(unsafe.Add(a, uint32(aB)+32))
	jl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eA)+8))))
	if jl != 0 {
		goto a3
	}
	eB = aB - -64
	jq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eB+int32(uint32(q)>>6)&16380-256)))))
	eC = int32(uint32(q) >> 3)
	if int32(uint32(jq)>>(uint(eC)%32))&1 != 0 {
		goto h
	}
	eD = 1
	eE = eC&131071 + eD
	jr = 0
	js = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eB+int32(uint32(eE)>>3)&32764-256)))))
	if int32(uint32(js)>>(uint(eE)%32))&eD == jr {
		goto h
	}
	eF = 7
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	eG = *(*int32)(unsafe.Add(a, uint32(jt<<2)+uint32(_consts[1])))
	if uint32(eF) <= uint32(eG) {
		goto a4
	}
	eH = eG
a5:
	bo = q | eH
	bp = 0
	ju = m.G0
	t = ju - 16
	m.G0 = t
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(bp)
	*(*uint8)(unsafe.Add(a, uint32(t)+8)) = uint8(bp)
	jv = m.G1
	eI = *(*int32)(unsafe.Add(a, uint32(jv+172)))
	if eI != 0 {
		goto a6
	}
	eL = bp
a7:
	br = bo & -1048576
	jw = *(*int32)(unsafe.Add(a, uint32(br)))
	if jw == 0 {
		goto a8
	}
	jx = *(*int32)(unsafe.Add(a, uint32(bo&-8-8)))
	eM = jx & -4
a9:
	jy = *(*int32)(unsafe.Add(a, uint32(eM)))
	jz = *(*int32)(unsafe.Add(a, uint32(jy)+12))
	if jz != 1 {
		goto ba
	}
	eO = eL
bb:
	if eO == 0 {
		goto I
	}
	bs = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if bs == 0 {
		goto I
	}
	jE = 8
	jF = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bs)+8))))
	jG = jF - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(bs)+8)), uint32(jG))
I:
	m.G0 = t + 16
h:
	jH = *(*int32)(unsafe.Add(a, uint32(bn)+4))
	*(*int32)(unsafe.Add(a, uint32(l2))) = jH
	gX = 1
bc:
	m.G0 = c + 80
	if gX == 0 {
		z = c3
		goto d
	}
	mF = *(*int32)(unsafe.Add(a, uint32(l2)))
	p = mF
	goto ai
aT:
	az = d0
	goto aU
aV:
	d4 = int32(1) << (uint(d3) % 32)
	goto aW
J:
	if uint32(ee) < 2 {
		goto a
	}
	jf = *(*int32)(unsafe.Add(a, uint32(ai)+28))
	if jf == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(ai)+24))
	ef = -2
	eg = ay * -480352335
	if uint32(eg) <= 1 {
		goto bd
	}
	aA = eg & ef
be:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	bi = int32(uint32(aA) >> (uint(eh) % 32))
	ei = aj + bi<<2
	bj = *(*int32)(unsafe.Add(a, uint32(ei)))
	if bj == 0 {
		goto a
	}
	ej = 32 - eh
	if aj != 0 {
		goto bf
	}
	ek = 0
bg:
	el = aj + ek<<2
	if aA == bj&-2 {
		goto bh
	}
bi:
	en = -1
	eo = int32(int64(en<<(uint(ej)%32)) ^ int64(en))
	ep = eo & (bi + 1)
	eq = aj + ep<<2
	er = *(*int32)(unsafe.Add(a, uint32(eq)))
	if er == 0 {
		goto a
	}
	bk = 2
	bl = er
	bm = ep
	es = eq
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aA == bl&-2 {
		goto bk
	}
bl:
	eu = (bk + bm) & eo
	ev = aj + eu<<2
	ew = *(*int32)(unsafe.Add(a, uint32(ev)))
	if ew != 0 {
		bk = bk + 1
		bl = ew
		bm = eu
		es = ev
		goto bj
	}
	goto a
aX:
	d6 = d5 + bd*56
	jd = *(*int32)(unsafe.Add(a, uint32(d6)))
	if jd == bc {
		ee = be
		ai = d6
		goto J
	}
	goto aY
a0:
	eb = d5 + bh*56
	je = *(*int32)(unsafe.Add(a, uint32(eb)))
	if je == bc {
		ee = bg
		ai = eb
		goto J
	}
	goto a1
bd:
	aA = ef
	goto be
bf:
	ek = int32(1) << (uint(ej) % 32)
	goto bg
K:
	if uint32(ex) < 2 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = ai + 8
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(af))) = ez
	goto a2
bh:
	em = el + bi<<3
	jg = *(*int32)(unsafe.Add(a, uint32(em)))
	if jg == ay {
		ex = bj
		ey = ei
		ez = em
		goto K
	}
	goto bi
bk:
	et = el + bm<<3
	jh = *(*int32)(unsafe.Add(a, uint32(et)))
	if jh == ay {
		ex = bl
		ey = es
		ez = et
		goto K
	}
	goto bl
H:
	u = *(*int32)(unsafe.Add(a, uint32(l2)))
	bt = u & -1048576
	jI = *(*int32)(unsafe.Add(a, uint32(bt)))
	if jI != 0 {
		goto o
	}
	eQ = bt - -64
	jJ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eQ+int32(uint32(u)>>6)&16380-256)))))
	eR = int32(uint32(u) >> 3)
	if int32(uint32(jJ)>>(uint(eR)%32))&1 != 0 {
		goto o
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+32))
	jK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bu)+8))))
	if jK != 0 {
		goto bm
	}
	jO = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	if jO == 1 {
		goto o
	}
	eV = 1
	eW = eR&131071 + eV
	jP = 0
	jQ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eQ+int32(uint32(eW)>>3)&32764-256)))))
	if int32(uint32(jQ)>>(uint(eW)%32))&eV == jP {
		goto o
	}
	bv = 0
	jR = m.G0
	v = jR - 16
	m.G0 = v
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(bv)
	*(*uint8)(unsafe.Add(a, uint32(v)+8)) = uint8(bv)
	jS = m.G1
	eX = *(*int32)(unsafe.Add(a, uint32(jS+172)))
	if eX != 0 {
		goto bn
	}
	e0 = bv
bo:
	bx = u & -1048576
	jT = *(*int32)(unsafe.Add(a, uint32(bx)))
	if jT == 0 {
		goto bp
	}
	jU = *(*int32)(unsafe.Add(a, uint32(u&-8-8)))
	e1 = jU & -4
bq:
	jV = *(*int32)(unsafe.Add(a, uint32(e1)))
	jW = *(*int32)(unsafe.Add(a, uint32(jV)+12))
	if jW != 1 {
		goto br
	}
	e3 = e0
bs:
	if e3 == 0 {
		goto L
	}
	by = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if by == 0 {
		goto L
	}
	j1 = 8
	j2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(by)+8))))
	j3 = j2 - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(by)+8)), uint32(j3))
L:
	m.G0 = v + 16
o:
	j4 = *(*int32)(unsafe.Add(a, uint32(l1)+112))
	j5 = *(*int32)(unsafe.Add(a, uint32(j4)+572))
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	m.StepsLeft = b - 1
	ak = m.T0[j6].(func(*base.Module, int32, int32, int32) int32)(m, l1, 8637760, l2)
	a = m.M
	b = m.StepsLeft
	e5 = 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = l1 + e5
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak
	j7 = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	*(*int32)(unsafe.Add(a, uint32(l1)+12)) = c + e5
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = j7
	if ak == 0 {
		Z = ax
		goto p
	}
	e6 = -2
	B = *(*int32)(unsafe.Add(a, uint32(l2)))
	j8 = *(*int32)(unsafe.Add(a, uint32(B)))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	aC = *(*int32)(unsafe.Add(a, uint32(ka)))
	e7 = aC * -480352335
	if uint32(e7) <= 1 {
		goto bt
	}
	k = e7 & e6
bu:
	aD = 0
	L = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if L == aD {
		goto bv
	}
	hf = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	e8 = base.I32_wrap_i64(hf) & 255
	bz = int32(uint32(k) >> (uint(e8) % 32))
	e9 = 2
	bA = L + bz<<(uint(e9)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bA
	fa = 32 - e8
	fb = L + int32(1)<<(uint(fa)%32)<<(uint(e9)%32) + bz*56
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fb
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	if bB == 0 {
		goto bw
	}
	if bB&-2 != k {
		goto M
	}
	kb = *(*int32)(unsafe.Add(a, uint32(fb)))
	if kb != aC {
		goto M
	}
	m8 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aE = L
	aQ = m8
N:
	bK = base.I32_wrap_i64(int64(uint64(aQ) >> 32))
	bL = base.I32_wrap_i64(aQ)
	if bL == 0 {
		goto bx
	}
	kf = *(*int32)(unsafe.Add(a, uint32(bK)))
	if 1 < uint32(kf) {
		e = bL
		goto by
	}
	D = bL
	bM = aE
	al = bK
O:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = bN
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bN
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = 29
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 4
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fk
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fk
	if k == bN {
		aF = aD
		aG = D
		goto z
	}
	if D == 0 {
		goto bz
	}
	kj = *(*int32)(unsafe.Add(a, uint32(al)))
	if kj == 1 {
		goto bA
	}
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	km = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	fz = 32 - km
	fA = int32(1) << (uint(fz) % 32)
	if bM != 0 {
		goto bB
	}
	bV = 0
bC:
	if uint32(fy+kl) < uint32(int32(uint32(bV*3)>>2)) {
		h = D
		N = al
		O = k
		goto q
	}
	fB = 2
	if uint32(fy) < uint32(int32(uint32(bV)>>(uint(fB)%32))) {
		goto bD
	}
	fC = fA
bE:
	m.StepsLeft = b - 1
	kn = Fn6434(m, ag, fC, 1)
	a = m.M
	b = m.StepsLeft
	if kn == 2 {
		aF = aD
		aG = D
		goto z
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	fE = 32 - fD
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bX = int32(uint32(k) >> (uint(fD) % 32))
	fF = 2
	bY = bW + bX<<(uint(fF)%32)
	fG = *(*int32)(unsafe.Add(a, uint32(bY)))
	if uint32(fG) < uint32(fF) {
		goto bF
	}
	fI = -1
	fJ = bX
	fK = fG
	bZ = 1
	fL = bY
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b0 = 1
	*(*int32)(unsafe.Add(a, uint32(fL))) = fK | b0
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	b1 = int32(int64(fI<<(uint(fE)%32))^int64(fI)) & (fJ + bZ)
	b2 = fM + b1<<2
	fN = *(*int32)(unsafe.Add(a, uint32(b2)))
	if uint32(b0) < uint32(fN) {
		fJ = b1
		fK = fN
		bZ = bZ + b0
		fL = b2
		goto bG
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	h = fM + int32(1)<<(uint(32-ko)%32)<<2 + b1*56
	N = b2
	O = k
q:
	*(*int32)(unsafe.Add(a, uint32(N))) = O
	*(*int32)(unsafe.Add(a, uint32(h))) = aC
	kp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = kp
	nd = *(*int64)(unsafe.Add(a, uint32(c)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = nd
	kq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = kq
	ne = *(*int64)(unsafe.Add(a, uint32(c)+44))
	*(*int64)(unsafe.Add(a, uint32(h)+28)) = ne
	b3 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = b3
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = b3
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = 0
	o = c + 24
	fO = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if fO == b3 {
		goto bH
	}
	fR = fO << 2
	if 12 <= uint32(fR) {
		goto bI
	}
	b4 = 4
bJ:
	kv = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if kv == 0 {
		goto A
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	if int32(uint32(b4)>>(uint(32-kw)%32)) != 0 {
		goto A
	}
	m.StepsLeft = b - 1
	kx = Fn1130(m, o, b4, 0)
	a = m.M
	b = m.StepsLeft
A:
	ky = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = ky
	ng = *(*int64)(unsafe.Add(a, uint32(c)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+48)) = ng
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 0
	fT = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if fT == 4 {
		goto bK
	}
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = fT
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 0
bL:
	fU = 1
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = kz + fU
	aF = fU
	aG = h
z:
	fV = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if fV != 0 {
		goto bM
	}
bN:
	if aF == 0 {
		goto r
	}
	e = aG
by:
	kD = *(*int32)(unsafe.Add(a, uint32(B&-1048576)))
	if kD == 0 {
		goto bO
	}
bP:
	fW = *(*int32)(unsafe.Add(a, uint32(e)+48))
	kF = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if fW == kF {
		goto bQ
	}
	fX = fW
bR:
	kI = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(kI+fX<<2))) = B
	kJ = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = kJ + 1
bS:
	fY = -2
	fZ = B * -480352335
	if uint32(fZ) <= 1 {
		goto bT
	}
	i = fZ & fY
bU:
	b5 = 0
	P = *(*int32)(unsafe.Add(a, uint32(e)+24))
	if P == b5 {
		goto bV
	}
	hg = *(*int64)(unsafe.Add(a, uint32(e)+16))
	f1 = base.I32_wrap_i64(hg) & 255
	b6 = int32(uint32(i) >> (uint(f1) % 32))
	f2 = 2
	b7 = P + b6<<(uint(f2)%32)
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = b7
	f3 = 32 - f1
	f4 = P + int32(1)<<(uint(f3)%32)<<(uint(f2)%32) + b6<<3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = f4
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)))
	if b8 == 0 {
		goto bW
	}
	if b8&-2 != i {
		goto P
	}
	kK = *(*int32)(unsafe.Add(a, uint32(f4)))
	if kK != B {
		goto P
	}
	ni = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aH = P
	aT = ni
Q:
	ch = base.I32_wrap_i64(int64(uint64(aT) >> 32))
	ci = base.I32_wrap_i64(aT)
	if ci == 0 {
		Q = b5
		cj = aH
		R = ch
		goto R
	}
	kN = *(*int32)(unsafe.Add(a, uint32(ch)))
	if 2 <= uint32(kN) {
		goto bX
	}
	Q = ci
	cj = aH
	R = ch
R:
	if i == 0 {
		goto r
	}
	ge = e + 8
	if Q == 0 {
		goto bY
	}
	kR = *(*int32)(unsafe.Add(a, uint32(R)))
	if kR == 1 {
		goto bZ
	}
	gt = *(*int32)(unsafe.Add(a, uint32(e)+32))
	kT = *(*int32)(unsafe.Add(a, uint32(e)+28))
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	gu = 32 - kU
	gv = int32(1) << (uint(gu) % 32)
	if cj != 0 {
		goto b0
	}
	cr = 0
b1:
	if uint32(gt+kT) < uint32(int32(uint32(cr*3)>>2)) {
		y = Q
		F = R
		G = i
		goto i
	}
	gw = 2
	if uint32(gt) < uint32(int32(uint32(cr)>>(uint(gw)%32))) {
		goto b2
	}
	gx = gv
b3:
	gy = 1
	m.StepsLeft = b - 1
	kV = Fn1130(m, ge, gx, gy)
	a = m.M
	b = m.StepsLeft
	switch kV - gy {
	case 0:
		goto b4
	case 1:
		goto r
	default:
		y = Q
		F = R
		G = i
	}
i:
	*(*int32)(unsafe.Add(a, uint32(F))) = G
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = ak
	*(*int32)(unsafe.Add(a, uint32(y))) = B
	kX = *(*int32)(unsafe.Add(a, uint32(e)+28))
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = kX + 1
b5:
	mC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	*(*int32)(unsafe.Add(a, uint32(l2))) = mC
	Z = 1
p:
	mD = *(*int32)(unsafe.Add(a, uint32(c)+12))
	mE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(mD))) = mE
	gX = Z
	goto bc
a3:
	jm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aB+int32(uint32(q)>>6)&16380-192)))))
	if int32(uint32(jm)>>(uint(int32(uint32(q)>>3))%32))&1 != 0 {
		goto h
	}
	jn = *(*int32)(unsafe.Add(a, uint32(eA)+4))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(q&-4096)+4)))
	jp = *(*int32)(unsafe.Add(a, uint32(jo<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, jn, q, jp)
	a = m.M
	b = m.StepsLeft
	goto h
a4:
	eH = eF
	goto a5
a6:
	bq = *(*int32)(unsafe.Add(a, uint32(eI)+76))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = bq
	if bq != 0 {
		goto b6
	}
b7:
	eK = 1
	*(*uint8)(unsafe.Add(a, uint32(t)+12)) = uint8(eK)
	eL = eK
	goto a7
b6:
	eJ = 0
	m.StepsLeft = b - 1
	Fn1154(m, bq, 8495374, eJ, t+8, 31, eJ)
	a = m.M
	b = m.StepsLeft
	goto b7
b8:
	eP = 0
	m.StepsLeft = b - 1
	Fn10874(m, eP, eP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a8:
	eM = br + 32
	goto a9
ba:
	eN = *(*int32)(unsafe.Add(a, uint32(br)+4))
	jA = *(*int32)(unsafe.Add(a, uint32(eN)+3444))
	if jA == 0 {
		goto b8
	}
	jB = *(*int32)(unsafe.Add(a, uint32(eN)+3440))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	m.StepsLeft = b - 1
	Fn3524(m, jC, bo)
	a = m.M
	b = m.StepsLeft
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(t)+12)))
	eO = jD
	goto bb
bm:
	jL = *(*int32)(unsafe.Add(a, uint32(bu)+4))
	eS = 7
	eT = u & eS
	if eT == eS {
		goto b9
	}
	eU = eT
ca:
	m.StepsLeft = b - 1
	Fn3508(m, jL, u&-8, eU)
	a = m.M
	b = m.StepsLeft
	goto o
b9:
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(u&-4096)+4)))
	jN = *(*int32)(unsafe.Add(a, uint32(jM<<2)+uint32(_consts[1])))
	eU = jN
	goto ca
bn:
	bw = *(*int32)(unsafe.Add(a, uint32(eX)+76))
	*(*int32)(unsafe.Add(a, uint32(v)+8)) = bw
	if bw != 0 {
		goto cb
	}
cc:
	eZ = 1
	*(*uint8)(unsafe.Add(a, uint32(v)+12)) = uint8(eZ)
	e0 = eZ
	goto bo
cb:
	eY = 0
	m.StepsLeft = b - 1
	Fn1154(m, bw, 8495374, eY, v+8, 31, eY)
	a = m.M
	b = m.StepsLeft
	goto cc
cd:
	e4 = 0
	m.StepsLeft = b - 1
	Fn10874(m, e4, e4)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	e1 = bx + 32
	goto bq
br:
	e2 = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	jX = *(*int32)(unsafe.Add(a, uint32(e2)+3444))
	if jX == 0 {
		goto cd
	}
	jY = *(*int32)(unsafe.Add(a, uint32(e2)+3440))
	jZ = *(*int32)(unsafe.Add(a, uint32(jY)))
	m.StepsLeft = b - 1
	Fn3524(m, jZ, u)
	a = m.M
	b = m.StepsLeft
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(v)+12)))
	e3 = j0
	goto bs
bt:
	k = e6
	goto bu
bX:
	*(*int32)(unsafe.Add(a, uint32(ci)+4)) = ak
	goto b5
r:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	aI = 0
	f = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kY = *(*int32)(unsafe.Add(a, uint32(f)))
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(kY)+4)))
	if kZ&48 != 0 {
		Z = aI
		goto p
	}
	gK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k0 = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	if k0 != 25437567 {
		Z = aI
		goto p
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(gK)+12)))
	if k1&1 == 0 {
		Z = aI
		goto p
	}
	k2 = m.G0
	S = k2 - 16
	m.G0 = S
	k3 = *(*int32)(unsafe.Add(a, uint32(f)))
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(k3)+4)))
	if k4&48 != 0 {
		goto j
	}
	cz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	k5 = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	if base.B2i32(k5 != 25437567)|base.B2i32(cz == 25436536) != 0 {
		goto j
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(cz)+12))
	if k6&1 == 0 {
		goto j
	}
	H = f + 32
	aU = *(*int64)(unsafe.Add(a, uint32(H)))
	if aU&-4294967296 == -523986010112 {
		goto j
	}
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = -523986010112
	if 18446743571198377984 <= uint64(aU) {
		goto ce
	}
	*(*int64)(unsafe.Add(a, uint32(H))) = -523986010112
cf:
	cC = base.I32_wrap_i64(aU)
	lm = *(*int32)(unsafe.Add(a, uint32(f+16)))
	ln = *(*int32)(unsafe.Add(a, uint32(lm)))
	lo = *(*int32)(unsafe.Add(a, uint32(ln)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)+4))
	gL = *(*int32)(unsafe.Add(a, uint32(lp)))
	gM = *(*int32)(unsafe.Add(a, uint32(gL)+76))
	if f != gM {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(gL)+76)) = cC
j:
	gP = 16
	m.G0 = S + gP
	lF = m.G0
	V = lF - gP
	m.G0 = V
	gQ = *(*int32)(unsafe.Add(a, uint32(f)))
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(gQ)+4)))
	if lG&48 != 0 {
		goto c
	}
	lH = *(*int32)(unsafe.Add(a, uint32(f)+8))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+4))
	if lI != 25437567 {
		goto c
	}
	cG = f
	cH = gQ
	gR = f + 8
ch:
	hj++
	if hj&4095 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lJ = *(*int32)(unsafe.Add(a, uint32(cG&-1048576)+4))
	lK = *(*int32)(unsafe.Add(a, uint32(lJ)+672))
	lL = *(*int32)(unsafe.Add(a, uint32(cH)))
	lM = *(*int32)(unsafe.Add(a, uint32(lL)))
	if lK == lM {
		cJ = cG
		cK = cH
		goto S
	}
	cI = *(*int32)(unsafe.Add(a, uint32(gR+8)))
	gS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cI)))))
	if gS&1 != 0 {
		goto ci
	}
	W = cI
	aq = gS
cj:
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+4)))
	if lP&48 != 0 {
		cJ = W
		cK = aq
		goto S
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(W)+8))
	lR = *(*int32)(unsafe.Add(a, uint32(lQ)+4))
	if lR == 25437567 {
		cG = W
		cH = aq
		gR = W + 8
		goto ch
	}
	cJ = W
	cK = aq
S:
	if cJ == f {
		goto c
	}
	lS = *(*int32)(unsafe.Add(a, uint32(cK&-1048576)+32))
	lT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(lS)+8))))
	if lT == 0 {
		goto c
	}
	aL = f & -1048576
	lU = *(*int32)(unsafe.Add(a, uint32(aL)))
	if lU != 0 {
		goto c
	}
	cL = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	lV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cL)+8))))
	if lV == 0 {
		goto c
	}
	lW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL+int32(uint32(f)>>6)&16380-192)))))
	if int32(uint32(lW)>>(uint(int32(uint32(f)>>3))%32))&1 != 0 {
		goto c
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(cL)+16)))
	if lX == 1 {
		goto ck
	}
cl:
	l5 = *(*int32)(unsafe.Add(a, uint32(cL)+4))
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(f&-4096)+4)))
	l7 = *(*int32)(unsafe.Add(a, uint32(l6<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, l5, f, l7)
	a = m.M
	b = m.StepsLeft
c:
	m.StepsLeft = b - 1
	nn = Fn5054(m, f)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(V))) = nn
	gU = 16
	ar = f + gU
	l8 = m.G0
	X = l8 - gU
	m.G0 = X
	ac = *(*int64)(unsafe.Add(a, uint32(ar)))
	if uint64(ac) < 18446743571198377984 {
		goto s
	}
	as = base.I32_wrap_i64(ac)
	aM = as & -1048576
	l9 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if l9 != 0 {
		goto s
	}
	cM = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	ma = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cM)+8))))
	if ma == 0 {
		goto s
	}
	mb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM+int32(uint32(as)>>6)&16380-192)))))
	if int32(uint32(mb)>>(uint(int32(uint32(as)>>3))%32))&1 != 0 {
		goto s
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(cM)+16)))
	if mc == 1 {
		goto cm
	}
cn:
	mh = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(as&-4096)+4)))
	mj = *(*int32)(unsafe.Add(a, uint32(mi<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, mh, as, mj)
	a = m.M
	b = m.StepsLeft
s:
	c2 = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(ar))) = c2
	if uint64(c2) < 18446743571198377984 {
		goto T
	}
	cN = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(c2)&-1048576)))
	if cN == 0 {
		goto T
	}
	if 18446743571198377984 <= uint64(ac) {
		goto co
	}
cp:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = ar
	m.StepsLeft = b - 1
	Fn1422(m, cN, cN, X+8, 19)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = X + 16
	gV = 0
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = gV
	gW = 12
	au = f + gW
	mn = m.G0
	Y = mn - 16
	m.G0 = Y
	r = *(*int32)(unsafe.Add(a, uint32(au)))
	if r == gV {
		goto t
	}
	aN = r & -1048576
	mo = *(*int32)(unsafe.Add(a, uint32(aN)))
	if mo != 0 {
		goto t
	}
	cO = *(*int32)(unsafe.Add(a, uint32(aN)+32))
	mp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cO)+8))))
	if mp == 0 {
		goto t
	}
	mq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aN+int32(uint32(r)>>6)&16380-192)))))
	if int32(uint32(mq)>>(uint(int32(uint32(r)>>3))%32))&1 != 0 {
		goto t
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(cO)+16)))
	if mr == 1 {
		goto cq
	}
cr:
	mw = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(r&-4096)+4)))
	my = *(*int32)(unsafe.Add(a, uint32(mx<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, mw, r, my)
	a = m.M
	b = m.StepsLeft
t:
	cP = *(*int32)(unsafe.Add(a, uint32(V+gW)))
	*(*int32)(unsafe.Add(a, uint32(au))) = cP
	if cP == 0 {
		goto U
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(cP&-1048576)))
	if cQ == 0 {
		goto U
	}
	if r != 0 {
		goto cs
	}
ct:
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = au
	m.StepsLeft = b - 1
	Fn1422(m, cQ, cQ+128, Y+8, 20)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = Y + 16
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 25436536
	m.G0 = V + 16
	Z = aI
	goto p
bv:
	D = ax
	bM = 0
	al = ax
	goto O
bw:
	m7 = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aE = L
	aQ = m7
	goto N
M:
	kc = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(kc)
	fc = -1
	m9 = *(*int64)(unsafe.Add(a, uint32(c)+72))
	fd = bz
	bC = bB
	bD = L
	bE = 1
	fe = bA
	ff = dZ
	cW = hf
	cX = m9
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = c + 72
	if ff != 0 {
		C = bD
		bF = fg
		aO = cW
		aP = cX
		bG = 1
		goto V
	}
	if bC == 1 {
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(fe))) = bC | 1
	nb = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	kd = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	C = kd
	bF = c + 24
	aO = nb
	aP = cX
	bG = 0
V:
	bH = (fd + bE) & int32(int64(fc<<(uint(fa)%32))^int64(fc))
	bI = C + bH<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bI
	if C != 0 {
		goto cw
	}
	fh = 0
cx:
	fi = C + fh<<2 + bH*56
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = fi
	bJ = *(*int32)(unsafe.Add(a, uint32(bI)))
	if bJ != 0 {
		goto cy
	}
	fj = bF
cz:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aP
	nc = *(*int64)(unsafe.Add(a, uint32(fj)))
	aE = C
	aQ = nc
	goto N
cv:
	na = *(*int64)(unsafe.Add(a, uint32(c)+24))
	C = bD
	bF = fg
	aO = cW
	aP = na
	bG = 1
	goto V
cw:
	fh = int32(1) << (uint(32-base.I32_wrap_i64(aO)&255) % 32)
	goto cx
W:
	fd = bH
	bC = bJ
	bD = C
	bE = bE + 1
	fe = bI
	ff = bG
	cW = aO
	cX = aP
	goto cu
cy:
	if bJ&-2 != k {
		goto W
	}
	ke = *(*int32)(unsafe.Add(a, uint32(fi)))
	if ke != aC {
		goto W
	}
	fj = c + 24
	goto cz
bx:
	D = 0
	bM = aE
	al = bK
	goto O
bz:
	fl = 1
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	m.StepsLeft = b - 1
	kh = Fn6434(m, ag, fl<<(uint(32-kg)%32), fl)
	a = m.M
	b = m.StepsLeft
	if kh == 2 {
		aF = aD
		aG = 0
		goto z
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	fn = 32 - fm
	bO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bP = int32(uint32(k) >> (uint(fm) % 32))
	fo = 2
	bQ = bO + bP<<(uint(fo)%32)
	fp = *(*int32)(unsafe.Add(a, uint32(bQ)))
	if uint32(fp) < uint32(fo) {
		goto cA
	}
	fr = -1
	fs = bP
	ft = fp
	bR = 1
	fu = bQ
cB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(fu))) = ft | bS
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	bT = int32(int64(fr<<(uint(fn)%32))^int64(fr)) & (fs + bR)
	bU = fv + bT<<2
	fw = *(*int32)(unsafe.Add(a, uint32(bU)))
	if uint32(bS) < uint32(fw) {
		fs = bT
		ft = fw
		bR = bR + bS
		fu = bU
		goto cB
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	h = fv + int32(1)<<(uint(32-ki)%32)<<2 + bT*56
	N = bU
	O = k
	goto q
cA:
	if bO != 0 {
		goto cC
	}
	fq = 0
cD:
	h = bO + fq<<2 + bP*56
	N = bQ
	O = k
	goto q
cC:
	fq = int32(1) << (uint(fn) % 32)
	goto cD
bA:
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+40))
	fx = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+40)) = kk - fx
	h = D
	N = al
	O = k | fx
	goto q
bB:
	bV = fA
	goto bC
bD:
	fC = fB << (uint(fz) % 32)
	goto bE
bF:
	if bW != 0 {
		goto cE
	}
	fH = 0
cF:
	h = bW + fH<<2 + bX*56
	N = bY
	O = k
	goto q
cE:
	fH = int32(1) << (uint(fE) % 32)
	goto cF
bH:
	fP = *(*int32)(unsafe.Add(a, uint32(o)+16))
	if fP != 0 {
		goto cG
	}
cH:
	fQ = 0
	*(*int32)(unsafe.Add(a, uint32(o)+24)) = fQ
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = fQ
	nf = *(*int64)(unsafe.Add(a, uint32(o)+8))
	*(*int64)(unsafe.Add(a, uint32(o)+8)) = nf&-256 + 286
	goto A
cG:
	kr = *(*int32)(unsafe.Add(a, uint32(o)))
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(o)+8)))
	kt = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(kr)+48)), base.Ui32(int32(12)<<(uint(32-ks)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, fP)
	a = m.M
	b = m.StepsLeft
	goto cH
bI:
	fS = 1
	ku = base.I32_div_u_s(fR|2, int32(3))
	b4 = fS << (uint(0-base.I32_clz(ku-fS)) % 32)
	goto bJ
bK:
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 4
	goto bL
bM:
	kA = *(*int32)(unsafe.Add(a, uint32(c)+24))
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(c)+32)))
	kC = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(kA)+48)), base.Ui32(int32(12)<<(uint(32-kB)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, fV)
	a = m.M
	b = m.StepsLeft
	goto bN
bO:
	kE = *(*int32)(unsafe.Add(a, uint32(ak&-1048576)))
	if kE == 0 {
		goto bS
	}
	goto bP
bQ:
	m.StepsLeft = b - 1
	kG = Fn2496(m, e+40)
	a = m.M
	b = m.StepsLeft
	if kG == 0 {
		goto r
	}
	kH = *(*int32)(unsafe.Add(a, uint32(e)+48))
	fX = kH
	goto bR
bT:
	i = fY
	goto bU
bV:
	f0 = 0
	Q = b5
	cj = f0
	R = f0
	goto R
bW:
	nh = *(*int64)(unsafe.Add(a, uint32(c)+24))
	aH = P
	aT = nh
	goto Q
P:
	f5 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+72)) = uint8(f5)
	f6 = -1
	nj = *(*int64)(unsafe.Add(a, uint32(c)+72))
	f7 = b7
	b9 = 1
	ca = P
	f8 = b6
	cb = b8
	f9 = f5
	cY = hg
	cZ = nj
cI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ga = c + 72
	if f9 != 0 {
		E = ca
		cc = ga
		aR = cY
		aS = cZ
		cd = 1
		goto X
	}
	if cb == 1 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(f7))) = cb | 1
	nl = *(*int64)(unsafe.Add(a, uint32(e)+16))
	kL = *(*int32)(unsafe.Add(a, uint32(e)+24))
	E = kL
	cc = c + 24
	aR = nl
	aS = cZ
	cd = 0
X:
	ce = (b9 + f8) & int32(int64(f6<<(uint(f3)%32))^int64(f6))
	cf = E + ce<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = cf
	if E != 0 {
		goto cK
	}
	gb = 0
cL:
	gc = E + gb<<2 + ce<<3
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gc
	cg = *(*int32)(unsafe.Add(a, uint32(cf)))
	if cg != 0 {
		goto cM
	}
	gd = cc
cN:
	*(*int64)(unsafe.Add(a, uint32(c)+72)) = aS
	nm = *(*int64)(unsafe.Add(a, uint32(gd)))
	aH = E
	aT = nm
	goto Q
cJ:
	nk = *(*int64)(unsafe.Add(a, uint32(c)+24))
	E = ca
	cc = ga
	aR = cY
	aS = nk
	cd = 1
	goto X
cK:
	gb = int32(1) << (uint(32-base.I32_wrap_i64(aR)&255) % 32)
	goto cL
Y:
	f7 = cf
	b9 = b9 + 1
	ca = E
	f8 = ce
	cb = cg
	f9 = cd
	cY = aR
	cZ = aS
	goto cI
cM:
	if cg&-2 != i {
		goto Y
	}
	kM = *(*int32)(unsafe.Add(a, uint32(gc)))
	if kM != B {
		goto Y
	}
	gd = c + 24
	goto cN
bY:
	gf = 1
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	m.StepsLeft = b - 1
	kP = Fn1130(m, ge, gf<<(uint(32-kO)%32), gf)
	a = m.M
	b = m.StepsLeft
	if kP == 2 {
		goto r
	}
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	gh = 32 - gg
	ck = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cl = int32(uint32(i) >> (uint(gg) % 32))
	gi = 2
	cm = ck + cl<<(uint(gi)%32)
	gj = *(*int32)(unsafe.Add(a, uint32(cm)))
	if uint32(gj) < uint32(gi) {
		goto cO
	}
	gl = -1
	gm = cl
	cn = 1
	gn = cm
	gp = gj
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	co = 1
	*(*int32)(unsafe.Add(a, uint32(gn))) = gp | co
	gq = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cp = int32(int64(gl<<(uint(gh)%32))^int64(gl)) & (gm + cn)
	cq = gq + cp<<2
	gr = *(*int32)(unsafe.Add(a, uint32(cq)))
	if uint32(co) < uint32(gr) {
		gm = cp
		cn = cn + co
		gn = cq
		gp = gr
		goto cP
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	y = gq + int32(1)<<(uint(32-kQ)%32)<<2 + cp<<3
	F = cq
	G = i
	goto i
cO:
	if ck != 0 {
		goto cQ
	}
	gk = 0
cR:
	y = ck + gk<<2 + cl<<3
	F = cm
	G = i
	goto i
cQ:
	gk = int32(1) << (uint(gh) % 32)
	goto cR
bZ:
	kS = *(*int32)(unsafe.Add(a, uint32(e)+32))
	gs = 1
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = kS - gs
	y = Q
	F = R
	G = i | gs
	goto i
b0:
	cr = gv
	goto b1
b4:
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	gA = 32 - gz
	cs = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ct = int32(uint32(i) >> (uint(gz) % 32))
	gB = 2
	cu = cs + ct<<(uint(gB)%32)
	gC = *(*int32)(unsafe.Add(a, uint32(cu)))
	if uint32(gC) < uint32(gB) {
		goto cS
	}
	gE = -1
	gF = ct
	cv = 1
	gG = cu
	gH = gC
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cw = 1
	*(*int32)(unsafe.Add(a, uint32(gG))) = gH | cw
	gI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	cx = int32(int64(gE<<(uint(gA)%32))^int64(gE)) & (gF + cv)
	cy = gI + cx<<2
	gJ = *(*int32)(unsafe.Add(a, uint32(cy)))
	if uint32(cw) < uint32(gJ) {
		gF = cx
		cv = cv + cw
		gG = cy
		gH = gJ
		goto cT
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	y = gI + int32(1)<<(uint(32-kW)%32)<<2 + cx<<3
	F = cy
	G = i
	goto i
b2:
	gx = gw << (uint(gu) % 32)
	goto b3
cS:
	if cs != 0 {
		goto cU
	}
	gD = 0
cV:
	y = cs + gD<<2 + ct<<3
	F = cu
	G = i
	goto i
cU:
	gD = int32(1) << (uint(gA) % 32)
	goto cV
ce:
	k7 = m.G0
	T = k7 - 16
	m.G0 = T
	aa = *(*int64)(unsafe.Add(a, uint32(H)))
	if uint64(aa) < 18446743571198377984 {
		goto u
	}
	am = base.I32_wrap_i64(aa)
	aJ = am & -1048576
	k8 = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if k8 != 0 {
		goto u
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aJ)+32))
	k9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cA)+8))))
	if k9 == 0 {
		goto u
	}
	la = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ+int32(uint32(am)>>6)&16380-192)))))
	if int32(uint32(la)>>(uint(int32(uint32(am)>>3))%32))&1 != 0 {
		goto u
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(cA)+16)))
	if lb == 1 {
		goto cW
	}
cX:
	lg = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(am&-4096)+4)))
	li = *(*int32)(unsafe.Add(a, uint32(lh<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, lg, am, li)
	a = m.M
	b = m.StepsLeft
u:
	c0 = *(*int64)(unsafe.Add(a, uint32(S+8)))
	*(*int64)(unsafe.Add(a, uint32(H))) = c0
	if uint64(c0) < 18446743571198377984 {
		goto Z
	}
	cB = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(c0)&-1048576)))
	if cB == 0 {
		goto Z
	}
	if 18446743571198377984 <= uint64(aa) {
		goto cY
	}
cZ:
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = H
	m.StepsLeft = b - 1
	Fn1422(m, cB, cB, T+8, 19)
	a = m.M
	b = m.StepsLeft
m:
	m.G0 = T + 16
	goto cf
cW:
	lc = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	ld = *(*int32)(unsafe.Add(a, uint32(lc)+68))
	le = m.G1
	lf = *(*int32)(unsafe.Add(a, uint32(le+172)))
	if ld != lf {
		goto u
	}
	goto cX
Z:
	if uint64(aa) < 18446743571198377984 {
		goto m
	}
	an = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&-1048576)))
	if an == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = H
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(an)+273)))
	if lk != 1 {
		goto m
	}
	ll = *(*int32)(unsafe.Add(a, uint32(an)+28))
	if H == ll {
		goto c0
	}
	m.StepsLeft = b - 1
	Fn1413(m, an, T+12)
	a = m.M
	b = m.StepsLeft
	goto m
cY:
	lj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aa)&-1048576)))
	if lj != 0 {
		goto m
	}
	goto cZ
c0:
	*(*int32)(unsafe.Add(a, uint32(an)+28)) = 0
	goto m
cg:
	cD = gM
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cD == 0 {
		goto c2
	}
	I = cD + 32
	hh = *(*int64)(unsafe.Add(a, uint32(I)))
	gN = base.I32_wrap_i64(hh)
	if f != gN {
		cD = gN
		goto c1
	}
	if cC != 0 {
		goto c3
	}
	hi = -532575944704
c4:
	*(*int64)(unsafe.Add(a, uint32(S)+8)) = hi
	gO = 0
	if base.B2i32(cC == gO)&base.B2i32(uint64(hh) < 18446743571198377984) == gO {
		goto c5
	}
	*(*int64)(unsafe.Add(a, uint32(I))) = -532575944704
	goto j
c2:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8584972
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	hi = aU&4294967295 | -498216206336
	goto c4
c5:
	lq = m.G0
	U = lq - 16
	m.G0 = U
	ab = *(*int64)(unsafe.Add(a, uint32(I)))
	if uint64(ab) < 18446743571198377984 {
		goto v
	}
	ao = base.I32_wrap_i64(ab)
	aK = ao & -1048576
	lr = *(*int32)(unsafe.Add(a, uint32(aK)))
	if lr != 0 {
		goto v
	}
	cE = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	ls = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cE)+8))))
	if ls == 0 {
		goto v
	}
	lt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK+int32(uint32(ao)>>6)&16380-192)))))
	if int32(uint32(lt)>>(uint(int32(uint32(ao)>>3))%32))&1 != 0 {
		goto v
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(cE)+16)))
	if lu == 1 {
		goto c6
	}
c7:
	lz = *(*int32)(unsafe.Add(a, uint32(cE)+4))
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(ao&-4096)+4)))
	lB = *(*int32)(unsafe.Add(a, uint32(lA<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, lz, ao, lB)
	a = m.M
	b = m.StepsLeft
v:
	c1 = *(*int64)(unsafe.Add(a, uint32(S+8)))
	*(*int64)(unsafe.Add(a, uint32(I))) = c1
	if uint64(c1) < 18446743571198377984 {
		goto aa
	}
	cF = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(c1)&-1048576)))
	if cF == 0 {
		goto aa
	}
	if 18446743571198377984 <= uint64(ab) {
		goto c8
	}
c9:
	*(*int32)(unsafe.Add(a, uint32(U)+8)) = I
	m.StepsLeft = b - 1
	Fn1422(m, cF, cF, U+8, 19)
	a = m.M
	b = m.StepsLeft
n:
	m.G0 = U + 16
	goto j
c6:
	lv = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+68))
	lx = m.G1
	ly = *(*int32)(unsafe.Add(a, uint32(lx+172)))
	if lw != ly {
		goto v
	}
	goto c7
aa:
	if uint64(ab) < 18446743571198377984 {
		goto n
	}
	ap = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ab)&-1048576)))
	if ap == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = I
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+273)))
	if lD != 1 {
		goto n
	}
	lE = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	if I == lE {
		goto da
	}
	m.StepsLeft = b - 1
	Fn1413(m, ap, U+12)
	a = m.M
	b = m.StepsLeft
	goto n
c8:
	lC = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ab)&-1048576)))
	if lC != 0 {
		goto n
	}
	goto c9
da:
	*(*int32)(unsafe.Add(a, uint32(ap)+28)) = 0
	goto n
ci:
	lN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cI)))))
	gT = lN & -8
	lO = *(*int32)(unsafe.Add(a, uint32(gT)))
	W = gT
	aq = lO
	goto cj
ck:
	lY = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+68))
	l3 = m.G1
	l4 = *(*int32)(unsafe.Add(a, uint32(l3+172)))
	if lZ != l4 {
		goto c
	}
	goto cl
cm:
	md = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	me = *(*int32)(unsafe.Add(a, uint32(md)+68))
	mf = m.G1
	mg = *(*int32)(unsafe.Add(a, uint32(mf+172)))
	if me != mg {
		goto s
	}
	goto cn
T:
	if uint64(ac) < 18446743571198377984 {
		goto k
	}
	at = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ac)&-1048576)))
	if at == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(X)+12)) = ar
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(at)+273)))
	if ml != 1 {
		goto k
	}
	mm = *(*int32)(unsafe.Add(a, uint32(at)+28))
	if ar == mm {
		goto db
	}
	m.StepsLeft = b - 1
	Fn1413(m, at, X+12)
	a = m.M
	b = m.StepsLeft
	goto k
co:
	mk = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ac)&-1048576)))
	if mk != 0 {
		goto k
	}
	goto cp
db:
	*(*int32)(unsafe.Add(a, uint32(at)+28)) = 0
	goto k
cq:
	ms = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	mt = *(*int32)(unsafe.Add(a, uint32(ms)+68))
	mu = m.G1
	mv = *(*int32)(unsafe.Add(a, uint32(mu+172)))
	if mt != mv {
		goto t
	}
	goto cr
U:
	if r == 0 {
		goto l
	}
	av = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if av == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = au
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(av)+273)))
	if mA != 1 {
		goto l
	}
	mB = *(*int32)(unsafe.Add(a, uint32(av)+156))
	if au == mB {
		goto dc
	}
	m.StepsLeft = b - 1
	Fn1413(m, av+128, Y+12)
	a = m.M
	b = m.StepsLeft
	goto l
cs:
	mz = *(*int32)(unsafe.Add(a, uint32(r&-1048576)))
	if mz != 0 {
		goto l
	}
	goto ct
dc:
	*(*int32)(unsafe.Add(a, uint32(av)+156)) = 0
	goto l
aj:
	mJ = *(*int32)(unsafe.Add(a, uint32(p&-1048576)+32))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ)+4))
	g1 = 7
	g2 = p & g1
	if g2 == g1 {
		goto dd
	}
	g3 = g2
de:
	m.StepsLeft = b - 1
	Fn3508(m, mK, p&-8, g3)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
dd:
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	mM = *(*int32)(unsafe.Add(a, uint32(mL<<2)+uint32(_consts[1])))
	g3 = mM
	goto de
ak:
	cT = *(*int32)(unsafe.Add(a, uint32(g6)+76))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = cT
	if cT != 0 {
		goto df
	}
dg:
	g8 = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+12)) = uint8(g8)
	g9 = g8
	goto al
df:
	g7 = 0
	m.StepsLeft = b - 1
	Fn1154(m, cT, 8495374, g7, w+8, 31, g7)
	a = m.M
	b = m.StepsLeft
	goto dg
dh:
	hd = 0
	m.StepsLeft = b - 1
	Fn10874(m, hd, hd)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
am:
	ha = cU + 32
	goto an
ao:
	hb = *(*int32)(unsafe.Add(a, uint32(cU)+4))
	mW = *(*int32)(unsafe.Add(a, uint32(hb)+3444))
	if mW == 0 {
		goto dh
	}
	mX = *(*int32)(unsafe.Add(a, uint32(hb)+3440))
	mY = *(*int32)(unsafe.Add(a, uint32(mX)))
	m.StepsLeft = b - 1
	Fn3524(m, mY, p)
	a = m.M
	b = m.StepsLeft
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(w)+12)))
	hc = mZ
	goto ap
}
func Fn6680(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ew, c, bw, ex, bx, i, by, bz, ey, ez, bA, aN, aO, eA, eB, eC int32
	var eD, bB, aP, aQ, eE, eF, bC, bD, k, bE, g, bF, Y, Z, bG, bH int32
	var bI, q, bJ, bK, aR, eG, eH, aS, eI, eJ, bL, eK, eL, eM, eN, eO int32
	var eP, eQ, eR, bM, eS, bN, bO, aT, eT, bP, bQ, bR, eU, eV, eW, bS int32
	var bT, bU, bV, eX, eY, bW, aU, eZ, e0, e1, e2, bX, bY, e3, bZ, b0 int32
	var e4, d, e5, b1, b2, L, aV, e6, e7, b3, b4, b5, aa, G, e8, b6 int32
	var e9, fa, b7, fb, fc, aW, b8, fd, fe, ff, b9, ca, aX, fg, fh, fi int32
	var cb, aY, N, cc, fj, fk, aZ, r, fl, fm, cd, fn, ab, fo, fp, ac int32
	var fq, fr, ad, fs, ft, e, fu, ce, cf, O, a0, fv, fw, cg, ch, ci int32
	var H, ae, fx, cj, fy, fz, fA, fB, a1, ck, af, fC, a2, fD, s, cl int32
	var fE, fF, fG, cm, fH, cn, fI, fJ, co, cp, a3, fK, fL, fM, cq, ag int32
	var a4, cr, a5, fN, a6, fO, t, cs, fP, fQ, fR, ct, fS, cu, fT, fU int32
	var cv, cw, u, fV, fW, cx, fX, v, fY, fZ, a7, cy, cz, cA, cB, f0 int32
	var cC, cD, cE, f1, f2, cF, cG, cH, P, cI, a8, a9, ba, ah, f3, w int32
	var cJ, f4, f5, f6, cK, f7, cL, f8, cM, f9, x, cN, ga, gb, gc, cO int32
	var gd, ge, ai, gf, gg, bb, cP, cQ, gh, h, cR, cS, gi, cT, cU, I int32
	var gj, gk, cV, gl, gm, gn, gp, o, cW, gq, gr, cX, gs, gt, gu, gv int32
	var gw, gx, gy, gz, gA, Q, cY, cZ, c0, bc, gB, c1, gC, aj, bd, c2 int32
	var gD, y, c3, gE, gF, gG, c4, gH, c5, gI, gJ, c6, gK, ak, gL, c7 int32
	var gM, gN, al, c8, c9, gO, da, l, z, db, be, J, gP, gQ, gR, gS int32
	var dc, am, gT, A, dd, gU, gV, gW, de, gX, df, gY, gZ, an, bf, g0 int32
	var g1, ao, ap, dg, g2, g3, g4, dh, g5, di, g6, R, dj, g7, g8, g9 int32
	var dk, dl, dm, dn, do, bg, dp, ha, hb, dq, dr, bh, ds, hc, hd, he int32
	var hf, dt, hg, hh, bi, hi, aq, du, dv, hj, dw, j, S, B, dx, T int32
	var K, dy, hk, hl, dz, bj, bk, dA, bl, hm, hn, ho, dB, bm, hp, hq int32
	var dC, dD, bn, ar, as, hr, C, dE, hs, ht, hu, dF, hv, dG, hw, dH int32
	var hx, D, dI, hy, hz, hA, dJ, hB, hC, at, p, au, bo, hD, hE, av int32
	var aw, dK, hF, hG, hH, U, dL, dM, dN, dO, ax, ay, hI, hJ, dP, dQ int32
	var dR, az, V, hK, dS, dT, dU, dV, aA, aB, hL, hM, dW, dX, dY, hN int32
	var hO, hP, hQ, dZ, bp, hR, aC, d0, d1, d2, hS, d3, n, E, bq, br int32
	var d4, hT, hU, hV, d5, bs, d6, hW, F, d7, hX, hY, hZ, d8, h0, d9 int32
	var h1, h2, aD, bt, h3, h4, aE, aF, ea, h5, h6, h7, W, eb, ec, ed int32
	var ee, aG, aH, h8, h9, ef, eg, eh, X, ia, ei, ej, ek, el, aI, aJ int32
	var ib, ic, em, en, eo, id, ie, ig, ep, ih, ii, ij, ik, eq, il, im int32
	var in, io, er, f, bu, bv, ip, aK, iq int32
	var aL, aM, es, et, eu, ev int64
	ew = m.G0
	c = ew - 80
	m.G0 = c
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+77)))
	if ex == 1 {
		goto S
	}
	i = bw
T:
	by = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if i&24 != 0 {
		k = i
		goto c
	}
	bz = *(*int32)(unsafe.Add(a, uint32(by)))
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+4)))
	if ey&16 == 0 {
		k = i
		goto c
	}
	ez = *(*int32)(unsafe.Add(a, uint32(bz)))
	bA = *(*int32)(unsafe.Add(a, uint32(ez)+8))
	if bA != 0 {
		goto U
	}
V:
	bD = i | 8
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bD
	k = bD
c:
	bE = 8
	g = l0 + bE
	bF = 48
	Y = l1 + bF
	Z = l1 + 56
	bG = l1 | 1
	bH = k & bE
	bI = c + 24
	q = c + bF
	bJ = c + 32
	bK = by
W:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aR = *(*int32)(unsafe.Add(a, uint32(bK)))
	eG = *(*int32)(unsafe.Add(a, uint32(aR)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	aS = *(*int32)(unsafe.Add(a, uint32(eH)+8))
	if aS != 0 {
		goto X
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if bZ&16 != 0 {
		goto p
	}
	b0 = bZ
Y:
	if b0&48 == 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591931
	base.Wasm_trap_unreachable()
	for {
	}
S:
	bx = bw | 8
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = bx
	i = bx
	goto T
U:
	aN = bA
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)))
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+4)))
	if eA&16 == 0 {
		k = i
		goto c
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if eB&16 != 0 {
		k = i
		goto c
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aN)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(eC-12)))
	if eD != 0 {
		k = i
		goto c
	}
	bB = *(*int32)(unsafe.Add(a, uint32(aO)))
	aP = *(*int32)(unsafe.Add(a, uint32(bB)))
	if base.B2i32(25493792 <= uint32(aP))&base.B2i32(uint32(aP) < 25494656) != 0 {
		k = i
		goto c
	}
	aQ = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if aQ != 0 {
		goto ab
	}
ac:
	bC = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if bC != 0 {
		aN = bC
		goto aa
	}
	goto V
ab:
	eE = *(*int32)(unsafe.Add(a, uint32(aQ)+12))
	if eE != 0 {
		k = i
		goto c
	}
	eF = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	if eF != 0 {
		k = i
		goto c
	}
	goto ac
q:
	ip = m.G0
	aK = ip - 16
	m.G0 = aK
	*(*int32)(unsafe.Add(a, uint32(aK)+4)) = bu
	*(*int32)(unsafe.Add(a, uint32(aK))) = bv
	m.StepsLeft = b - 1
	iq = Fn10873(m, 8584077, aK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = iq
	base.Wasm_trap_unreachable()
	for {
	}
ad:
	m.G0 = c + 80
	m.StepsLeft = b
	return f
a:
	goto ad
b:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if id == 0 {
		goto ae
	}
af:
	ep = 1
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if ih&8 != 0 {
		f = ep
		goto a
	}
	ii = *(*int32)(unsafe.Add(a, uint32(g)))
	ij = *(*int32)(unsafe.Add(a, uint32(ii)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	eq = *(*int32)(unsafe.Add(a, uint32(ik)+8))
	if eq != 1 {
		goto ag
	}
	m.StepsLeft = b - 1
	il = Fn5002(m, l1, g, g)
	a = m.M
	b = m.StepsLeft
	if il != 0 {
		goto A
	}
	f = 0
	goto a
p:
	if bH == 0 {
		goto ah
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)))
	fY = *(*int32)(unsafe.Add(a, uint32(v)))
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(fY)+9)))
	if fZ&200 != 0 {
		goto ai
	}
aj:
	a7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a7&16 == 0 {
		goto ak
	}
	if a7&64 != 0 {
		bp = v
		goto r
	}
	cB = *(*int32)(unsafe.Add(a, uint32(v)))
	f0 = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	cC = f0
	cD = cB
	cE = 1
al:
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(v)+12))
	cG = *(*int32)(unsafe.Add(a, uint32(cF-12)))
	if cG == 0 {
		goto am
	}
	cH = 0
	P = 1
	cI = cH
	a8 = cF
	a9 = cH
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	es = *(*int64)(unsafe.Add(a, uint32(a8)))
	et = es & -4294967296
	if base.B2i32(base.I32_wrap_i64(es) != 1)&base.B2i32(et == -506806140928) != 0 {
		goto ao
	}
	if et != -506806140928 {
		goto ap
	}
	bb = 1
aq:
	cP = a9 + 1
	if cG != cP {
		P = P + 2
		cI = bb
		a8 = a8 + 8
		a9 = cP
		goto an
	}
	cQ = *(*int32)(unsafe.Add(a, uint32(g)))
	gh = *(*int32)(unsafe.Add(a, uint32(cQ)))
	h = cQ
	cR = bb
	cS = gh
ar:
	gi = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = *(*int32)(unsafe.Add(a, uint32(gi)))
	if base.B2i32(uint32(cT) < 25493792)|base.B2i32(25494656 <= uint32(cT)) != 0 {
		goto h
	}
	cU = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if cU == 0 {
		goto as
	}
	aj = cU
at:
	if aj < 0 {
		goto au
	}
	if aj == 0 {
		goto h
	}
	bd = 1
	c2 = aj
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if gD&64 != 0 {
		goto B
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	c3 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if c3 == gE {
		goto aw
	}
	c4 = c3
ax:
	gH = *(*int32)(unsafe.Add(a, uint32(y)+4))
	c5 = 2
	*(*int32)(unsafe.Add(a, uint32(gH+c4<<(uint(c5)%32)))) = bd
	gI = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = gI + 1
	gJ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if gJ == c5 {
		goto B
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 2
B:
	c6 = c2 - 1
	if c6 != 0 {
		bd = bd + 2
		c2 = c6
		goto av
	}
h:
	if cE == 0 {
		goto b
	}
	gK = *(*int32)(unsafe.Add(a, uint32(g)))
	ak = *(*int32)(unsafe.Add(a, uint32(gK)))
	gL = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	c7 = gL & 4
	if c7 != 0 {
		goto ay
	}
	bi = ak
az:
	hi = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aq = *(*int32)(unsafe.Add(a, uint32(hi)+8))
	du = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	dv = du & 15
	if dv == 0 {
		goto aA
	}
	hj = *(*int32)(unsafe.Add(a, uint32(bi)+16))
	dw = 48
	j = hj
	S = 0
	B = dv
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dx = 1
	T = B - dx
	K = *(*int32)(unsafe.Add(a, uint32(j+B<<2)))
	dy = K & 7
	if dy == 4 {
		p = dx
		goto t
	}
	if c7 == 0 {
		goto C
	}
	if K&1 != 0 {
		goto D
	}
	if dy != 0 {
		goto C
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(K)+1)))
	if hk&2 != 0 {
		goto D
	}
C:
	hl = *(*int32)(unsafe.Add(a, uint32(j)))
	dz = hl & 8
	if dz == 0 {
		goto aB
	}
	bk = int32(*(*uint16)(unsafe.Add(a, uint32(j+T<<1)+36)))
	if bk&28 == 4 {
		dA = bk
		goto E
	}
	dC = bk
	dD = -1073741824
aC:
	bn = dC & 65535
	ar = dD
F:
	as = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if int32(uint32(bn&2)>>1)|as&16 == 0 {
		goto d
	}
	if K&7 == 4 {
		goto aD
	}
	if as&64 != 0 {
		goto d
	}
G:
	C = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	hs = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if dE == hs {
		goto aE
	}
	dF = dE
aF:
	hv = *(*int32)(unsafe.Add(a, uint32(C)+4))
	dG = 2
	*(*int32)(unsafe.Add(a, uint32(hv+dF<<(uint(dG)%32)))) = K
	hw = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = hw + 1
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if dH == dG {
		goto d
	}
	if uint32(ar) <= 3221225471 {
		goto aG
	}
aH:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 2
	at = 1
u:
	if at != 0 {
		p = S
		goto t
	}
	f = 0
	goto a
X:
	eI = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	if eI != 0 {
		goto aI
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	if bX&16 == 0 {
		b0 = bX
		goto Y
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	if bY == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 2
	m.StepsLeft = b - 1
	e3 = m.T0[bY].(func(*base.Module, int32, int32) int32)(m, l1, g)
	a = m.M
	b = m.StepsLeft
	if e3 != 0 {
		goto p
	}
	f = 0
	goto a
aI:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 2
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25358704
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = eJ
	bL = 0
	eK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)))
	eP = *(*int32)(unsafe.Add(a, uint32(eO)+8))
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+12))
	m.StepsLeft = b - 1
	eR = m.T0[eQ].(func(*base.Module, int32, int32, int32, int32) int32)(m, l1, g, bJ, base.B2i32(eK&16 == bL))
	a = m.M
	b = m.StepsLeft
	if eR != 0 {
		goto aJ
	}
	bV = bL
aK:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25358724
	eX = *(*int32)(unsafe.Add(a, uint32(c)+24))
	eY = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(eX))) = eY
	bW = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q != bW {
		goto aL
	}
aM:
	aU = 0
	if bV == aU {
		f = aU
		goto a
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(g)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(e0)+4)))
	if e1&16 == 0 {
		goto b
	}
	m.StepsLeft = b - 1
	e2 = Fn6681(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if e2 != 0 {
		goto b
	}
	f = aU
	goto a
aJ:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = Y
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 2
	bM = *(*int32)(unsafe.Add(a, uint32(Y)))
	*(*int32)(unsafe.Add(a, uint32(Y))) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bM
	eS = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if eS == 0 {
		goto aN
	}
	bN = 0
	bO = bN
	aT = bN
aO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	bP = *(*int32)(unsafe.Add(a, uint32(eT+aT)))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bP
	m.StepsLeft = b - 1
	bQ = Fn6678(m, l0, bP, 1, -1073741824)
	a = m.M
	b = m.StepsLeft
	if bQ == 0 {
		goto aP
	}
	bR = bO + 1
	eU = *(*int32)(unsafe.Add(a, uint32(c)+40))
	if uint32(bR) < uint32(eU) {
		bO = bR
		aT = aT + 4
		goto aO
	}
aP:
	eV = *(*int32)(unsafe.Add(a, uint32(c)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(c)+8))
	bS = bQ
	bT = eV
	bU = eW
aQ:
	*(*int32)(unsafe.Add(a, uint32(bU))) = bT
	bV = bS
	goto aK
aN:
	bS = 1
	bT = bM
	bU = Y
	goto aQ
aL:
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
	goto aM
Z:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 2
	if bH == 0 {
		goto aR
	}
	ft = m.G0
	e = ft - 112
	m.G0 = e
	fu = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	ce = 56
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = e + ce
	*(*int64)(unsafe.Add(a, uint32(e)+72)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 25358704
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = l1 | 1
	cf = e + 80
	*(*int32)(unsafe.Add(a, uint32(e)+68)) = cf
	O = l1 + ce
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = fu
	a0 = l0 + 8
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if fv&48 != 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	fM = Fn5063(m, l1, a0, e - -64)
	a = m.M
	b = m.StepsLeft
	if fM == 0 {
		goto aT
	}
	cq = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if cq == 0 {
		goto aU
	}
	ag = 0
	a4 = 0
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if uint32(cr) <= uint32(ag) {
		goto aW
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fN = *(*int32)(unsafe.Add(a, uint32(e)+68))
	a6 = *(*int32)(unsafe.Add(a, uint32(fN+a4)))
	if a6&7 == 4 {
		goto aX
	}
	if a5&64 != 0 {
		goto m
	}
H:
	t = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cs = *(*int32)(unsafe.Add(a, uint32(t)+8))
	fP = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if cs == fP {
		goto aY
	}
	ct = cs
aZ:
	fS = *(*int32)(unsafe.Add(a, uint32(t)+4))
	cu = 2
	*(*int32)(unsafe.Add(a, uint32(fS+ct<<(uint(cu)%32)))) = a6
	fT = *(*int32)(unsafe.Add(a, uint32(t)+8))
	*(*int32)(unsafe.Add(a, uint32(t)+8)) = fT + 1
	fU = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if fU == cu {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 2
m:
	cv = 1
	cw = ag + cv
	if cq != cw {
		ag = cw
		a4 = a4 + 4
		goto aV
	}
	u = cv
i:
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = 25358724
	fV = *(*int32)(unsafe.Add(a, uint32(e)+56))
	fW = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	cx = *(*int32)(unsafe.Add(a, uint32(e)+68))
	if cf != cx {
		goto a0
	}
a1:
	m.G0 = e + 112
	if u != 0 {
		goto b
	}
	f = 0
	goto a
aR:
	e4 = m.G0
	d = e4 - 112
	m.G0 = d
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	b1 = 56
	*(*int32)(unsafe.Add(a, uint32(l1)+56)) = d + b1
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 25358704
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = l1 | 1
	b2 = d + 80
	*(*int32)(unsafe.Add(a, uint32(d)+68)) = b2
	L = l1 + b1
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = e5
	aV = l0 + 8
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if e6&48 != 0 {
		goto a2
	}
	m.StepsLeft = b - 1
	fi = Fn5063(m, l1, aV, d - -64)
	a = m.M
	b = m.StepsLeft
	if fi == 0 {
		goto a3
	}
	cb = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if cb == 0 {
		goto a4
	}
	aY = 0
	N = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cc = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(cc) <= uint32(N) {
		goto a6
	}
	fj = *(*int32)(unsafe.Add(a, uint32(d)+68))
	fk = *(*int32)(unsafe.Add(a, uint32(fj+aY)))
	m.StepsLeft = b - 1
	aZ = Fn6678(m, l0, fk, 1, -1073741824)
	a = m.M
	b = m.StepsLeft
	if aZ == 0 {
		r = aZ
		goto j
	}
	if N != cb-1 {
		aY = aY + 4
		N = N + 1
		goto a5
	}
	r = aZ
j:
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = 25358724
	fl = *(*int32)(unsafe.Add(a, uint32(d)+56))
	fm = *(*int32)(unsafe.Add(a, uint32(d)+60))
	*(*int32)(unsafe.Add(a, uint32(fl))) = fm
	cd = *(*int32)(unsafe.Add(a, uint32(d)+68))
	if b2 != cd {
		goto a7
	}
a8:
	m.G0 = d + 112
	if r != 0 {
		goto b
	}
	f = 0
	goto a
a6:
	fr = m.G0
	ad = fr - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+4)) = cc
	*(*int32)(unsafe.Add(a, uint32(ad))) = N
	m.StepsLeft = b - 1
	fs = Fn10873(m, 8584077, ad)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fs
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	fp = m.G0
	ac = fp - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+4)) = b8
	*(*int32)(unsafe.Add(a, uint32(ac))) = G
	m.StepsLeft = b - 1
	fq = Fn10873(m, 8584077, ac)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fq
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	fn = m.G0
	ab = fn - 16
	m.G0 = ab
	*(*int32)(unsafe.Add(a, uint32(ab)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(ab))) = G
	m.StepsLeft = b - 1
	fo = Fn10873(m, 8584077, ab)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fo
	base.Wasm_trap_unreachable()
	for {
	}
a2:
	m.StepsLeft = b - 1
	e7 = Fn5059(m, l1, aV, d - -64)
	a = m.M
	b = m.StepsLeft
	if e7 == 0 {
		goto bb
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*int32)(unsafe.Add(a, uint32(L))) = d | 4
	aL = 0
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = aL
	*(*int32)(unsafe.Add(a, uint32(d))) = 25377396
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = aL
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aL
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = aL
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = b3
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if b4 == 0 {
		goto bc
	}
	b5 = 0
	aa = b5
	G = b5
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if e8&16 != 0 {
		aW = 0
		goto I
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(b6) <= uint32(G) {
		goto ba
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(d)+68))
	m.StepsLeft = b - 1
	fa = Fn5056(m, l1, aV, e9+aa, d+16)
	a = m.M
	b = m.StepsLeft
	if fa == 0 {
		goto be
	}
	b7 = 0
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	if fb == b7 {
		aW = b7
		goto I
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(d)+16)))
	aW = int32(uint32(fc&8) >> 3)
I:
	b8 = *(*int32)(unsafe.Add(a, uint32(d)+72))
	if uint32(b8) <= uint32(G) {
		goto a9
	}
	fd = *(*int32)(unsafe.Add(a, uint32(d)+68))
	fe = *(*int32)(unsafe.Add(a, uint32(fd+aa)))
	m.StepsLeft = b - 1
	ff = Fn6678(m, l0, fe, aW, -1073741824)
	a = m.M
	b = m.StepsLeft
	if ff == 0 {
		goto bf
	}
	b9 = 1
	ca = G + b9
	if b4 != ca {
		aa = aa + 4
		G = ca
		goto bd
	}
	aX = b9
J:
	fg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	r = aX
	goto j
bb:
	r = 0
	goto j
bc:
	*(*int32)(unsafe.Add(a, uint32(L))) = b3
	r = 1
	goto j
be:
	aX = 0
	goto J
bf:
	aX = 0
	goto J
a3:
	r = 0
	goto j
a4:
	r = 1
	goto j
a7:
	m.StepsLeft = b - 1
	Fn1062(m, cd)
	a = m.M
	b = m.StepsLeft
	goto a8
aW:
	bu = cr
	bv = ag
	goto q
aS:
	m.StepsLeft = b - 1
	fw = Fn5059(m, l1, a0, e - -64)
	a = m.M
	b = m.StepsLeft
	if fw == 0 {
		goto bg
	}
	cg = *(*int32)(unsafe.Add(a, uint32(O)))
	*(*int32)(unsafe.Add(a, uint32(O))) = e | 4
	aM = 0
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = aM
	*(*int32)(unsafe.Add(a, uint32(e))) = 25377396
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = aM
	*(*int64)(unsafe.Add(a, uint32(e)+32)) = aM
	*(*int64)(unsafe.Add(a, uint32(e)+40)) = aM
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = O
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = cg
	ch = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if ch == 0 {
		goto bh
	}
	ci = 0
	H = ci
	ae = ci
bi:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if fx&16 != 0 {
		a1 = 1
		goto K
	}
	cj = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if uint32(cj) <= uint32(H) {
		bu = cj
		bv = H
		goto q
	}
	fy = *(*int32)(unsafe.Add(a, uint32(e)+68))
	m.StepsLeft = b - 1
	fz = Fn5056(m, l1, a0, fy+ae, e+16)
	a = m.M
	b = m.StepsLeft
	if fz == 0 {
		goto bj
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+40)))
	if fA == 0 {
		a1 = 1
		goto K
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	a1 = base.B2i32(fB&8 == 0)
K:
	ck = *(*int32)(unsafe.Add(a, uint32(e)+72))
	if uint32(ck) <= uint32(H) {
		bu = ck
		bv = H
		goto q
	}
	af = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if a1&base.B2i32(af&16 == 0) != 0 {
		goto k
	}
	fC = *(*int32)(unsafe.Add(a, uint32(e)+68))
	a2 = *(*int32)(unsafe.Add(a, uint32(fC+ae)))
	if a2&7 == 4 {
		goto bk
	}
	if af&64 != 0 {
		goto k
	}
L:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cl = *(*int32)(unsafe.Add(a, uint32(s)+8))
	fE = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if cl == fE {
		goto bl
	}
	cm = cl
bm:
	fH = *(*int32)(unsafe.Add(a, uint32(s)+4))
	cn = 2
	*(*int32)(unsafe.Add(a, uint32(fH+cm<<(uint(cn)%32)))) = a2
	fI = *(*int32)(unsafe.Add(a, uint32(s)+8))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = fI + 1
	fJ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if fJ == cn {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 2
k:
	co = 1
	cp = H + co
	if ch != cp {
		H = cp
		ae = ae + 4
		goto bi
	}
	a3 = co
M:
	fK = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fL = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fL
	u = a3
	goto i
bg:
	u = 0
	goto i
bh:
	*(*int32)(unsafe.Add(a, uint32(O))) = cg
	u = 1
	goto i
bj:
	a3 = 0
	goto M
bk:
	if af&32 == 0 {
		goto k
	}
	if af&4 != 0 {
		goto L
	}
	fD = *(*int32)(unsafe.Add(a, uint32(a2&-8)+4))
	if fD != -3 {
		goto L
	}
	goto k
bl:
	m.StepsLeft = b - 1
	fF = Fn1084(m, s, 1)
	a = m.M
	b = m.StepsLeft
	if fF != 0 {
		fG = *(*int32)(unsafe.Add(a, uint32(s)+8))
		cm = fG
		goto bm
	}
	a3 = 0
	goto M
aT:
	u = 0
	goto i
aU:
	u = 1
	goto i
aX:
	if a5&32 == 0 {
		goto m
	}
	if a5&4 != 0 {
		goto H
	}
	fO = *(*int32)(unsafe.Add(a, uint32(a6&-8)+4))
	if fO != -3 {
		goto H
	}
	goto m
aY:
	m.StepsLeft = b - 1
	fQ = Fn1084(m, t, 1)
	a = m.M
	b = m.StepsLeft
	if fQ != 0 {
		fR = *(*int32)(unsafe.Add(a, uint32(t)+8))
		ct = fR
		goto aZ
	}
	u = 0
	goto i
a0:
	m.StepsLeft = b - 1
	Fn1062(m, cx)
	a = m.M
	b = m.StepsLeft
	goto a1
ah:
	m.StepsLeft = b - 1
	fX = Fn6681(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if fX != 0 {
		goto b
	}
	f = 0
	goto a
ai:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 2
	goto aj
r:
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aC = *(*int32)(unsafe.Add(a, uint32(hR)+8))
	d0 = *(*int32)(unsafe.Add(a, uint32(bp)))
	d1 = *(*int32)(unsafe.Add(a, uint32(d0)+4))
	d2 = d1 & 15
	if d2 == 0 {
		goto bn
	}
	hS = *(*int32)(unsafe.Add(a, uint32(d0)+16))
	d3 = 48
	n = hS
	E = d2
v:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bq = E - 1
	br = *(*int32)(unsafe.Add(a, uint32(n+E<<2)))
	d4 = br & 7
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if hT&8 == 0 {
		goto bo
	}
	if d4 != 4 {
		goto l
	}
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(n+bq<<1)+36)))
	d5 = hV
bp:
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	d6 = 0
	if base.B2i32(d5&2|bs&16 == d6)|base.B2i32(bs&32 == d6) != 0 {
		goto l
	}
	if bs&4 == 0 {
		goto bq
	}
br:
	F = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	hX = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if d7 == hX {
		goto bs
	}
	d8 = d7
bt:
	h0 = *(*int32)(unsafe.Add(a, uint32(F)+4))
	d9 = 2
	*(*int32)(unsafe.Add(a, uint32(h0+d8<<(uint(d9)%32)))) = br
	h1 = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h1 + 1
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if h2 == d9 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 2
l:
	if base.B2i32(d1&d3 != d3) == 0 {
		goto bu
	}
	if E != 1 {
		E = bq
		goto v
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	if h6&16 == 0 {
		goto N
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(n)+36))
	n = h7
	E = 8
	goto v
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25358724
	hP = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hQ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(hP))) = hQ
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q != dZ {
		goto bw
	}
bx:
	f = 0
	goto a
by:
	if cA != 0 {
		bp = v
		goto r
	}
	goto b
ak:
	cy = *(*int32)(unsafe.Add(a, uint32(v)))
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	cA = cz & 16
	if a7&64 != 0 {
		goto by
	}
	cC = cz
	cD = cy
	cE = int32(uint32(cA) >> 4)
	goto al
ao:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
am:
	h = v
	cR = 0
	cS = cD
	goto ar
ap:
	if cC&32 != 0 {
		goto bz
	}
	ba = a9 | -2147483648
bA:
	ah = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if 1|ah&16 == 0 {
		goto e
	}
	if P&7 == 4 {
		goto bB
	}
	if ah&64 != 0 {
		goto e
	}
O:
	w = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cJ = *(*int32)(unsafe.Add(a, uint32(w)+8))
	f4 = *(*int32)(unsafe.Add(a, uint32(w)+12))
	if cJ == f4 {
		goto bC
	}
	cK = cJ
bD:
	f7 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	cL = 2
	*(*int32)(unsafe.Add(a, uint32(f7+cK<<(uint(cL)%32)))) = P
	f8 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = f8 + 1
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if cM == cL {
		goto e
	}
	if uint32(ba) <= 3221225471 {
		goto bE
	}
bF:
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 2
	ai = 1
w:
	if ai == 0 {
		goto bG
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if gf == 0 {
		goto bH
	}
bI:
	bb = cI
	goto aq
bz:
	ba = -1073741824
	goto bA
e:
	ai = 1
	goto w
bB:
	if ah&32 == 0 {
		goto e
	}
	if ah&4 != 0 {
		goto O
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(P&-8)+4))
	if f3 != -3 {
		goto O
	}
	goto e
bC:
	m.StepsLeft = b - 1
	f5 = Fn1084(m, w, 1)
	a = m.M
	b = m.StepsLeft
	if f5 != 0 {
		f6 = *(*int32)(unsafe.Add(a, uint32(w)+8))
		cK = f6
		goto bD
	}
	ai = 0
	goto w
bJ:
	if cM != 1 {
		goto e
	}
	x = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ga = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if cN == ga {
		goto bK
	}
	cO = cN
bL:
	gd = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(gd+cO<<2))) = ba
	ge = *(*int32)(unsafe.Add(a, uint32(x)+8))
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = ge + 1
	goto e
bE:
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if f9&1 == 0 {
		goto bJ
	}
	goto bF
bK:
	m.StepsLeft = b - 1
	gb = Fn6679(m, x)
	a = m.M
	b = m.StepsLeft
	if gb != 0 {
		gc = *(*int32)(unsafe.Add(a, uint32(x)+8))
		cO = gc
		goto bL
	}
	ai = 0
	goto w
bG:
	f = 0
	goto a
bH:
	gg = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+78)) = uint8(gg)
	goto bI
au:
	m.StepsLeft = b - 1
	Fn6684(m, l1)
	a = m.M
	b = m.StepsLeft
	f = 0
	goto a
as:
	I = 0
	gj = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(gj-16))))
	if gk&8 != 0 {
		o = I
		goto f
	}
	eu = *(*int64)(unsafe.Add(a, uint32(h+16)))
	if eu&-4294967296 == -515396075520 {
		o = I
		goto f
	}
	cV = base.I32_wrap_i64(eu)
	if cV == 0 {
		o = I
		goto f
	}
	ev = *(*int64)(unsafe.Add(a, uint32(cV+40)))
	if base.B2i32(ev&8 == 0) == 0 {
		goto bM
	}
	if ev&16 == 0 {
		o = I
		goto f
	}
	gl = *(*int32)(unsafe.Add(a, uint32(h+24)))
	if gl != 0 {
		o = I
		goto f
	}
	gm = *(*int32)(unsafe.Add(a, uint32(h+32)))
	if gm != 0 {
		o = I
		goto f
	}
	gn = *(*int32)(unsafe.Add(a, uint32(h+56)))
	if gn != 0 {
		o = 1
		goto f
	}
	gp = *(*int32)(unsafe.Add(a, uint32(h - -64)))
	o = base.B2i32(gp != 0)
f:
	cW = o
bN:
	if cW != 0 {
		goto h
	}
	gq = *(*int32)(unsafe.Add(a, uint32(h)+12))
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(gq-16))))
	if gr&8 == 0 {
		goto h
	}
	cX = *(*int32)(unsafe.Add(a, uint32(h+16)))
	gs = *(*int32)(unsafe.Add(a, uint32(cX)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs)))
	gu = *(*int32)(unsafe.Add(a, uint32(gt)))
	if gu != 25489056 {
		goto h
	}
	gv = *(*int32)(unsafe.Add(a, uint32(h+48)))
	if gv == 0 {
		goto h
	}
	gw = *(*int32)(unsafe.Add(a, uint32(cX+16)))
	gx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gw)+8))))
	gy = *(*int32)(unsafe.Add(a, uint32(h+32)))
	gz = *(*int32)(unsafe.Add(a, uint32(h)))
	gA = *(*int32)(unsafe.Add(a, uint32(gz)))
	Q = *(*int32)(unsafe.Add(a, uint32(gA)))
	if base.B2i32(uint32(Q) < 25493792)|base.B2i32(25494656 <= uint32(Q)) != 0 {
		goto bO
	}
	cY = 25494368
	if uint32(Q) < uint32(cY) {
		goto bP
	}
	cZ = cY
bQ:
	if uint32(Q) < 25494080 {
		goto bR
	}
	c0 = cZ
bS:
	bc = base.I32_div_s(Q-c0, int32(24))
	if base.B2i32(14 < uint32(bc))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(bc)%32))&1 == 0) != 0 {
		goto bT
	}
	gB = *(*int32)(unsafe.Add(a, uint32(bc<<2)+uint32(_consts[7])))
	c1 = gB
bU:
	gC = base.I32_div_u_s(gx-gy, c1)
	aj = gC
	goto at
bM:
	cW = 1
	goto bN
bT:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	c1 = 1
	goto bU
bP:
	cZ = 25494080
	goto bQ
bR:
	c0 = 25493792
	goto bS
aw:
	m.StepsLeft = b - 1
	gF = Fn1084(m, y, 1)
	a = m.M
	b = m.StepsLeft
	if gF != 0 {
		gG = *(*int32)(unsafe.Add(a, uint32(y)+8))
		c4 = gG
		goto ax
	}
	f = 0
	goto a
ay:
	if cR&1 == 0 {
		goto bV
	}
	al = f2
bW:
	c8 = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	c9 = c8 & 15
	if c9 == 0 {
		goto x
	}
	gO = *(*int32)(unsafe.Add(a, uint32(ak)+16))
	da = 48
	l = gO
	z = c9
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	db = 1
	be = z - db
	J = *(*int32)(unsafe.Add(a, uint32(l+z<<2)))
	if J&db == 0 {
		goto bX
	}
bY:
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if gQ&8 != 0 {
		goto bZ
	}
	gS = *(*int32)(unsafe.Add(a, uint32(l+be<<2)+44))
	dc = gS
b0:
	am = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if dc&2|am&16 == 0 {
		goto g
	}
	if J&7 == 4 {
		goto b1
	}
	if am&64 != 0 {
		goto g
	}
P:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dd = *(*int32)(unsafe.Add(a, uint32(A)+8))
	gU = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if dd == gU {
		goto b2
	}
	de = dd
b3:
	gX = *(*int32)(unsafe.Add(a, uint32(A)+4))
	df = 2
	*(*int32)(unsafe.Add(a, uint32(gX+de<<(uint(df)%32)))) = J
	gY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = gY + 1
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if gZ == df {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+80)) = 2
g:
	if base.B2i32(c8&da != da) == 0 {
		goto b4
	}
	if z != 1 {
		z = be
		goto y
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if g3&16 == 0 {
		goto x
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l)+36))
	l = g4
	z = 8
	goto y
bV:
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	gN = *(*int32)(unsafe.Add(a, uint32(gM)+8))
	al = gN
	goto bW
x:
	dh = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	g5 = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	g6 = *(*int32)(unsafe.Add(a, uint32(Z)))
	*(*int32)(unsafe.Add(a, uint32(Z))) = bI
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bG
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = q
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = Z
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25358704
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = g6
	R = di - al
	dj = 0
	if di != al {
		goto b5
	}
	dq = q
	dr = dj
	bh = dj
b6:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dr
	ds = g5 + al<<2
	if bh != 0 {
		goto b7
	}
b8:
	hc = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	hd = Fn6683(m, ds, R, hc)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = 25358724
	he = *(*int32)(unsafe.Add(a, uint32(c)+24))
	hf = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(he))) = hf
	dt = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if q != dt {
		goto b9
	}
ca:
	if hd == 0 {
		goto cb
	}
	hg = *(*int32)(unsafe.Add(a, uint32(g)))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	bi = hh
	goto az
bX:
	if J&6 != 0 {
		goto g
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(J)+1)))
	if gP&2 == 0 {
		goto g
	}
	goto bY
bZ:
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(l+be<<1)+36)))
	dc = gR
	goto b0
b1:
	if am&32 == 0 {
		goto g
	}
	if am&4 != 0 {
		goto P
	}
	gT = *(*int32)(unsafe.Add(a, uint32(J&-8)+4))
	if gT != -3 {
		goto P
	}
	goto g
b2:
	m.StepsLeft = b - 1
	gV = Fn1084(m, A, 1)
	a = m.M
	b = m.StepsLeft
	if gV != 0 {
		gW = *(*int32)(unsafe.Add(a, uint32(A)+8))
		de = gW
		goto b3
	}
	f = 0
	goto a
b4:
	an = l
	bf = z
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bf) <= 1 {
		goto cd
	}
	ao = an
	ap = bf - 1
ce:
	dg = 2
	g2 = *(*int32)(unsafe.Add(a, uint32(ap<<(uint(dg)%32)+ao)))
	if g2 == dg {
		an = ao
		bf = ap
		goto cc
	}
	l = ao
	z = ap
	goto y
cd:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if g0&16 == 0 {
		goto x
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(an)+36))
	ao = g1
	ap = 8
	goto ce
b5:
	if 9 <= uint32(R) {
		goto cf
	}
	dk = q
	dl = 0
cg:
	dm = 2
	dn = dk + dl<<(uint(dm)%32)
	do = R << (uint(dm) % 32)
	bg = dn
ch:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bg))) = 2
	dp = bg + 4
	if uint32(dp) < uint32(dn+do) {
		bg = dp
		goto ch
	}
	ha = *(*int32)(unsafe.Add(a, uint32(c)+40))
	hb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dq = hb
	dr = ha + R
	bh = do
	goto b6
cf:
	m.StepsLeft = b - 1
	g7 = Fn1084(m, bJ, R)
	a = m.M
	b = m.StepsLeft
	if g7 == 0 {
		goto bv
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(c)+40))
	g9 = *(*int32)(unsafe.Add(a, uint32(c)+36))
	dk = g9
	dl = g8
	goto cg
b7:
	base.MemoryCopy(m, dq, ds, bh)
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn1062(m, dt)
	a = m.M
	b = m.StepsLeft
	goto ca
cb:
	f = 0
	goto a
n:
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if hK != 1 {
		goto z
	}
	dS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dT = *(*int32)(unsafe.Add(a, uint32(dS)+8))
	if aq == dT {
		goto z
	}
	dU = dT<<2 - 4
	if dU <= V {
		goto z
	}
	dV = *(*int32)(unsafe.Add(a, uint32(dS)+4))
	aA = dV + dU
	aB = V + dV
ci:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hL = *(*int32)(unsafe.Add(a, uint32(aB)))
	hM = *(*int32)(unsafe.Add(a, uint32(aA)))
	*(*int32)(unsafe.Add(a, uint32(aB))) = hM
	*(*int32)(unsafe.Add(a, uint32(aA))) = hL
	dW = 4
	dX = aB + dW
	dY = aA - dW
	if uint32(dX) < uint32(dY) {
		aA = dY
		aB = dX
		goto ci
	}
z:
	hN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	if az&int32(uint32(hN&32)>>5) == 0 {
		goto b
	}
	hO = *(*int32)(unsafe.Add(a, uint32(g)))
	bp = hO
	goto r
aA:
	az = 0
	V = aq << 2
	goto n
cj:
	U = aq << 2
	dL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+8))
	if aq == dM {
		az = p
		V = U
		goto n
	}
	dN = dM<<2 - 4
	if dN <= U {
		az = p
		V = U
		goto n
	}
	dO = *(*int32)(unsafe.Add(a, uint32(dL)+4))
	ax = dO + dN
	ay = dO + U
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = *(*int32)(unsafe.Add(a, uint32(ay)))
	hJ = *(*int32)(unsafe.Add(a, uint32(ax)))
	*(*int32)(unsafe.Add(a, uint32(ay))) = hJ
	*(*int32)(unsafe.Add(a, uint32(ax))) = hI
	dP = 4
	dQ = ay + dP
	dR = ax - dP
	if uint32(dQ) < uint32(dR) {
		ax = dR
		ay = dQ
		goto ck
	}
	az = p
	V = U
	goto n
t:
	if base.B2i32(du&dw != dw) == 0 {
		goto cl
	}
	if B != 1 {
		S = p
		B = T
		goto s
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if hG&16 == 0 {
		goto Q
	}
	hH = *(*int32)(unsafe.Add(a, uint32(j)+36))
	j = hH
	S = p
	B = 8
	goto s
D:
	p = S
	goto t
E:
	bl = int32(uint32(dA) >> 8)
	hm = *(*int32)(unsafe.Add(a, uint32(g)))
	hn = *(*int32)(unsafe.Add(a, uint32(hm)))
	ho = *(*int32)(unsafe.Add(a, uint32(hn)+4))
	dB = int32(uint32(ho)>>6) & 31
	if uint32(bl) < uint32(dB) {
		goto cm
	}
	bm = bl - dB
cn:
	if dz == 0 {
		goto co
	}
	hq = int32(*(*uint16)(unsafe.Add(a, uint32(j+T<<1)+36)))
	dC = hq
	dD = bm
	goto aC
aB:
	bj = *(*int32)(unsafe.Add(a, uint32(j+T<<2)+44))
	if bj&28 != 4 {
		bn = bj
		ar = -1073741824
		goto F
	}
	dA = bj
	goto E
cm:
	bm = bl | 1073741824
	goto cn
co:
	hp = *(*int32)(unsafe.Add(a, uint32(j+T<<2)+44))
	bn = hp
	ar = bm
	goto F
d:
	at = 1
	goto u
aD:
	if as&32 == 0 {
		goto d
	}
	if as&4 != 0 {
		goto G
	}
	hr = *(*int32)(unsafe.Add(a, uint32(K&-8)+4))
	if hr != -3 {
		goto G
	}
	goto d
aE:
	m.StepsLeft = b - 1
	ht = Fn1084(m, C, 1)
	a = m.M
	b = m.StepsLeft
	if ht != 0 {
		hu = *(*int32)(unsafe.Add(a, uint32(C)+8))
		dF = hu
		goto aF
	}
	at = 0
	goto u
cp:
	if dH != 1 {
		goto d
	}
	D = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	hy = *(*int32)(unsafe.Add(a, uint32(D)+12))
	if dI == hy {
		goto cq
	}
	dJ = dI
cr:
	hB = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(hB+dJ<<2))) = ar
	hC = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(D)+8)) = hC + 1
	goto d
aG:
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+76)))
	if hx&1 == 0 {
		goto cp
	}
	goto aH
cq:
	m.StepsLeft = b - 1
	hz = Fn6679(m, D)
	a = m.M
	b = m.StepsLeft
	if hz != 0 {
		hA = *(*int32)(unsafe.Add(a, uint32(D)+8))
		dJ = hA
		goto cr
	}
	at = 0
	goto u
Q:
	goto cj
cl:
	au = j
	bo = B
cs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bo) <= 1 {
		goto ct
	}
	av = au
	aw = bo - 1
cu:
	dK = 2
	hF = *(*int32)(unsafe.Add(a, uint32(aw<<(uint(dK)%32)+av)))
	if hF == dK {
		au = av
		bo = aw
		goto cs
	}
	j = av
	S = p
	B = aw
	goto s
ct:
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if hD&16 == 0 {
		goto Q
	}
	hE = *(*int32)(unsafe.Add(a, uint32(au)+36))
	av = hE
	aw = 8
	goto cu
bw:
	m.StepsLeft = b - 1
	Fn1062(m, dZ)
	a = m.M
	b = m.StepsLeft
	goto bx
o:
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	if ia != 1 {
		goto b
	}
	ei = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ej = *(*int32)(unsafe.Add(a, uint32(ei)+8))
	if aC == ej {
		goto b
	}
	ek = ej<<2 - 4
	if ek <= X {
		goto b
	}
	el = *(*int32)(unsafe.Add(a, uint32(ei)+4))
	aI = el + ek
	aJ = el + X
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ib = *(*int32)(unsafe.Add(a, uint32(aJ)))
	ic = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(aJ))) = ic
	*(*int32)(unsafe.Add(a, uint32(aI))) = ib
	em = 4
	en = aJ + em
	eo = aI - em
	if uint32(en) < uint32(eo) {
		aI = eo
		aJ = en
		goto cv
	}
	goto b
bn:
	X = aC << 2
	goto o
cw:
	W = aC << 2
	eb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ec = *(*int32)(unsafe.Add(a, uint32(eb)+8))
	if aC == ec {
		X = W
		goto o
	}
	ed = ec<<2 - 4
	if ed <= W {
		X = W
		goto o
	}
	ee = *(*int32)(unsafe.Add(a, uint32(eb)+4))
	aG = ee + ed
	aH = ee + W
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	h9 = *(*int32)(unsafe.Add(a, uint32(aG)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = h9
	*(*int32)(unsafe.Add(a, uint32(aG))) = h8
	ef = 4
	eg = aH + ef
	eh = aG - ef
	if uint32(eg) < uint32(eh) {
		aG = eh
		aH = eg
		goto cx
	}
	X = W
	goto o
bo:
	if d4 != 4 {
		goto l
	}
	hU = *(*int32)(unsafe.Add(a, uint32(n+bq<<2)+44))
	d5 = hU
	goto bp
bq:
	hW = *(*int32)(unsafe.Add(a, uint32(br&-8)+4))
	if hW == -3 {
		goto l
	}
	goto br
bs:
	m.StepsLeft = b - 1
	hY = Fn1084(m, F, 1)
	a = m.M
	b = m.StepsLeft
	if hY != 0 {
		hZ = *(*int32)(unsafe.Add(a, uint32(F)+8))
		d8 = hZ
		goto bt
	}
	f = 0
	goto a
N:
	goto cw
bu:
	aD = n
	bt = E
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(bt) <= 1 {
		goto cz
	}
	aE = aD
	aF = bt - 1
cA:
	ea = 2
	h5 = *(*int32)(unsafe.Add(a, uint32(aF<<(uint(ea)%32)+aE)))
	if h5 == ea {
		aD = aE
		bt = aF
		goto cy
	}
	n = aE
	E = aF
	goto v
cz:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(aD))))
	if h3&16 == 0 {
		goto N
	}
	h4 = *(*int32)(unsafe.Add(a, uint32(aD)+36))
	aE = h4
	aF = 8
	goto cA
ae:
	ie = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ig = *(*int32)(unsafe.Add(a, uint32(ie)+8))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = ig
	goto af
A:
	im = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+76)) = uint8(im)
	in = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l1)+1260))))
	if in == 0 {
		goto R
	}
	m.StepsLeft = b - 1
	io = Fn5615(m, l1)
	a = m.M
	b = m.StepsLeft
	if io != 0 {
		goto R
	}
	f = 0
	goto a
ag:
	*(*int32)(unsafe.Add(a, uint32(g))) = eq
	goto A
R:
	er = *(*int32)(unsafe.Add(a, uint32(g)))
	if er != 0 {
		bK = er
		goto W
	}
	f = ep
	goto a
}
func Fn7686(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bB, h1, c, h2, dF, S, h3, bC, h4, H, h5, dG, dH, aH, h6, bD int32
	var dI, h7, an, aI, h8, bE, h9, ia, ib, ic, id, ie, ig, ih, ii, dJ int32
	var ij, dK, ik, bF, bG, bH, bI, dL, il, im, dM, dN, dO, dP, in, bJ int32
	var io, ip, dQ, aJ, ao, dR, ap, aK, iq, bK, ir, is, it, iu, iv, iw int32
	var ix, iy, iz, iA, h, dS, T, dT, iB, iC, dU, bL, bM, bN, dV, iD int32
	var iE, iF, iG, iH, aq, iI, dW, iJ, iK, bO, dX, dY, iL, iM, i, iN int32
	var bP, bQ, iO, iP, dZ, aL, ar, d0, as, aM, iQ, bR, iR, iS, iT, iU int32
	var iV, iW, iX, iY, iZ, i0, j, d1, U, d2, i1, i2, d3, bS, bT, bU int32
	var d4, i3, i4, i5, i6, i7, i8, i9, ja, d5, jb, aN, jc, d6, jd, je int32
	var jf, at, au, jg, jh, d7, p, d8, ji, d9, av, q, ea, aO, eb, aP int32
	var ec, bV, aQ, jj, jk, jl, jm, bW, bX, ed, ee, ef, bY, eg, jn, eh int32
	var ei, ej, ek, jo, aR, el, em, V, en, eo, jp, ep, jq, jr, js, bZ int32
	var b0, eq, er, b1, es, et, jt, eu, ev, ew, ju, ex, aw, ey, b2, b3 int32
	var ez, jv, eA, jw, b4, aS, b5, ax, b6, b7, jx, eB, b8, b9, ca, cb int32
	var cc, cd, eC, eD, eE, jy, eF, ce, jz, jA, jB, jC, jD, eG, jE, eH int32
	var jF, jG, jH, eI, jI, eJ, jJ, eK, jK, jL, aT, jM, jN, aU, r, l int32
	var ay, eL, eM, aV, jO, jP, cf, B, g, cg, jQ, az, W, eN, eO, eP int32
	var ch, aW, jR, jS, jT, jU, ci, cj, eQ, eR, eS, ck, eT, jV, eU, eV int32
	var eW, eX, I, eY, X, eZ, e0, jW, e1, jX, jY, jZ, cl, cm, e2, e3 int32
	var cn, e4, e5, j0, e6, e7, e8, aX, e9, co, j1, fa, fb, aY, fc, cp int32
	var fd, fe, ff, fg, cq, fh, aZ, fi, j2, j3, j4, j5, cr, cs, fj, fk int32
	var fl, ct, fm, j6, fn, fo, fp, cu, cv, cw, fq, fr, cx, fs, j7, ft int32
	var fu, cy, cz, fv, cA, fw, fx, Y, fy, fz, j8, j9, fA, ka, kb, cB int32
	var cC, fB, fC, fD, cD, fE, fF, kc, fG, fH, cE, fI, fJ, cF, fK, kd int32
	var fL, ke, cG, J, n, cH, cI, kf, fM, a0, fN, a1, a2, fO, fP, fQ int32
	var fR, fS, fT, cJ, fU, fV, Z, cK, a3, kg, fW, kh, fX, ki, kj, cL int32
	var cM, fY, cN, cO, fZ, kk, f0, f1, cP, C, D, a4, f2, cQ, a5, a6 int32
	var f3, f4, cR, f5, f6, aa, a7, f7, kl, km, kn, ko, kp, kq, kr, ab int32
	var f8, f9, ga, ac, gb, t, E, a8, ks, gc, a9, cS, ba, kt, gd, bb int32
	var cT, bc, ku, cU, bd, cV, be, kv, ge, gf, K, L, aA, gg, kw, bf int32
	var cW, kx, gh, gi, gj, gk, cX, gl, cY, ad, ae, bg, gm, ky, gn, gp int32
	var af, cZ, c0, c1, gq, gr, gs, c2, gt, c3, gu, gv, gw, bh, c4, gx int32
	var bi, gy, c5, bj, bk, gz, gA, c6, gB, gC, ag, bl, gD, kz, kA, kB int32
	var kC, kD, c7, c8, bm, gE, c9, bn, bo, gF, gG, da, gH, gI, ah, bp int32
	var gJ, kE, kF, kG, kH, kI, kJ, kK, kL, kM, gK, kN, u, bq, db, br int32
	var kO, kP, kQ, v, gL, gM, kR, gN, kS, kT, kU, kV, kW, kX, gO, kY int32
	var gP, kZ, ai, aj, k0, k1, k2, e, N, bs, gQ, gR, gS, k3, k4, k5 int32
	var k6, w, gT, gU, k7, gV, dc, k8, gW, gX, k9, la, gY, x, O, d int32
	var lb, gZ, g0, lc, ld, g1, g2, bt, le, lf, lg, lh, g3, g4, li, lj int32
	var lk, ll, lm, ln, lo, lp, lq, lr, ls, lt, g5, dd, de, df, lu, lv int32
	var lw, lx, ly, dg, lz, lA, lB, lC, g6, lD, f, lE, lF, lG, lH, lI int32
	var lJ, lK, lL, g7, lM, g8, lN, lO, lP, lQ, lR, lS, lT, lU, lV, lW int32
	var lX, lY, y, aB, lZ, g9, aC, bu, aD, aE, ha, l4, hb, dh, l5, hc int32
	var hd, di, dj, l6, l7, he, hf, l8, hg, dk, dl, dm, hh, hi, hj, dn int32
	var hk, do, hl, dp, l9, hm, aF, dq, ma, hn, P, ho, dr, mb, Q, bv int32
	var mc, ds, md, me, bw, hp, hq, mf, dt, hr, mg, bx, hs, mh, ht, mi int32
	var ak, du, mj, mk, ml, mm, hu, mn, al, mo, mp, mq, hv, by, mr, ms int32
	var hw, hx, mt, hy, bz, mu, mv, mw, z, hz, hA, mx, hB, my, mz, mA int32
	var mB, hC, A, o, k, mC, mD, mE, mF, mG, mH, mI, mJ, mK, mL, mM int32
	var mN, mO, mP, mQ, mR, mS, mT, mU, mV, hD, hE, F int32
	var hF, hG, dv, dw, dx, dy, mW, hH, dz, mX, mY, mZ, aG, hI, hJ, hK int64
	var hL, dA, hM, hN, hO, hP, hQ, hR, m0, m1, m2, m3, s, bA, dB, dC int64
	var m4, am, dD, m5, G, R, m6, m7, m8, hS, m9, na, nb, nc, nd, ne int64
	var nf, ng, nh, ni, nj, nk, nl, nm, nn, no, np, nq, dE, nr, hT, ns int64
	var nt, nu, nv, nw, nx, ny, hU, hV, hW int64
	var hX, hY, hZ, h0 float64
	bB = 0
	h1 = m.G0
	c = h1 - 192
	m.G0 = c
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 132
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25380808
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = l0 | 1
	dF = c + 156
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = dF
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = h2
	S = c + 140
	m.StepsLeft = b - 1
	h3 = Fn7583(m, l0, l2, S)
	a = m.M
	b = m.StepsLeft
	if h3 != 0 {
		goto am
	}
	bJ = bB
an:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25380808
	io = *(*int32)(unsafe.Add(a, uint32(c)+132))
	ip = *(*int32)(unsafe.Add(a, uint32(c)+136))
	*(*int32)(unsafe.Add(a, uint32(io))) = ip
	dQ = *(*int32)(unsafe.Add(a, uint32(c)+144))
	if dF != dQ {
		goto ao
	}
ap:
	if bJ == 0 {
		goto aq
	}
	aJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = base.I64_extend_i32_u(bJ) | -498216206336
	ao = 0
	dR = aJ + 16
	hG = *(*int64)(unsafe.Add(a, uint32(dR)))
	if uint64(hG) < 18446743571198377984 {
		goto n
	}
	ap = base.I32_wrap_i64(hG)
	aK = ap & -1048576
	iq = *(*int32)(unsafe.Add(a, uint32(aK)))
	if iq != 0 {
		goto n
	}
	bK = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	ir = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bK)+8))))
	if ir == 0 {
		goto n
	}
	is = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK+int32(uint32(ap)>>6)&16380-192)))))
	if int32(uint32(is)>>(uint(int32(uint32(ap)>>3))%32))&1 != 0 {
		goto n
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+16)))
	if it == 1 {
		goto ar
	}
as:
	iy = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(ap&-4096)+4)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, iy, ap, iA)
	a = m.M
	b = m.StepsLeft
n:
	dv = *(*int64)(unsafe.Add(a, uint32(c+128)))
	*(*int64)(unsafe.Add(a, uint32(dR))) = dv
	if uint64(dv) < 18446743571198377984 {
		goto i
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dv)&-1048576)))
	if h == 0 {
		goto i
	}
	dS = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if dS != aJ {
		goto z
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if uint32(ao) < uint32(T) {
		goto at
	}
	iC = *(*int32)(unsafe.Add(a, uint32(h)+196))
	dU = iC + T
	if uint32(dU) < uint32(ao) {
		goto z
	}
	bL = 1
	bM = dU
au:
	if uint32(ao) < uint32(T) {
		goto av
	}
	bN = T
aw:
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = bN
	if uint32(bL) < uint32(bM) {
		goto ax
	}
	dV = bL
ay:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = dV - bN
az:
	aq = 0
	*(*int32)(unsafe.Add(a, uint32(c)+131)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = aq
	dw = 0
	*(*int64)(unsafe.Add(a, uint32(c)+148)) = dw
	*(*uint8)(unsafe.Add(a, uint32(c)+144)) = uint8(aq)
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = 6
	*(*int64)(unsafe.Add(a, uint32(c)+156)) = dw
	*(*int32)(unsafe.Add(a, uint32(c)+163)) = aq
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = dw
	*(*uint16)(unsafe.Add(a, uint32(c)+172)) = uint16(aq)
	iI = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+167)) = uint16(iI)
	dx = *(*int64)(unsafe.Add(a, uint32(l3)))
	dy = dx & -4294967296
	if dy != -523986010112 {
		goto aA
	}
	nk = *(*int64)(unsafe.Add(a, _consts[8]))
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = nk
	nl = *(*int64)(unsafe.Add(a, _consts[9]))
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = nl
	nm = *(*int64)(unsafe.Add(a, _consts[10]))
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = nm
	nn = *(*int64)(unsafe.Add(a, _consts[11]))
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = nn
	no = *(*int64)(unsafe.Add(a, _consts[12]))
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = no
	np = *(*int64)(unsafe.Add(a, _consts[13]))
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = np
	nq = *(*int64)(unsafe.Add(a, _consts[14]))
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = nq
	dE = 549755813760
aB:
	hC = *(*int32)(unsafe.Add(a, uint32(l1)))
	A = c + 128
	o = int32(*(*uint16)(unsafe.Add(a, uint32(A))))
	if uint32(o) <= 99 {
		goto aC
	}
	if uint32(o) <= 999 {
		goto aD
	}
	if uint32(o) <= 2499 {
		goto aE
	}
	if o == 2500 {
		goto aF
	}
	if o == 5000 {
		goto aG
	}
u:
	k = 25531806
a:
	nr = int64(*(*int8)(unsafe.Add(a, uint32(A)+4)))
	hT = 16
	ns = int64(*(*int8)(unsafe.Add(a, uint32(A)+3)))
	nt = int64(*(*int8)(unsafe.Add(a, uint32(A)+2)))
	nu = int64(*(*int8)(unsafe.Add(a, uint32(A)+5)))
	nv = int64(*(*int8)(unsafe.Add(a, uint32(A)+6)))
	nw = int64(*(*uint32)(unsafe.Add(a, uint32(A)+8)))
	nx = int64(*(*uint32)(unsafe.Add(a, uint32(A)+12)))
	ny = int64(*(*int8)(unsafe.Add(a, uint32(A)+16)))
	hU = nr<<(uint(hT)%64) + 65536 | (ns<<9 + 512 | (base.I64_extend_i32_s((k-25531776)>>1) | (nt<<4 - hT))) | nu<<23 | nv<<28 | nw<<33 | nx<<37 | ny<<39
	hZ = base.F64_reinterpret_i64(hU)
	if base.F64_ne(hZ, hZ) != 0 {
		goto aH
	}
	hV = hU
aI:
	*(*int64)(unsafe.Add(a, uint32(hC+40))) = hV
	h0 = base.F64_reinterpret_i64(dE)
	if base.F64_ne(h0, h0) != 0 {
		goto aJ
	}
	hW = dE
aK:
	*(*int64)(unsafe.Add(a, uint32(hC+32))) = hW
	F = 1
f:
	m.G0 = c + 192
	m.StepsLeft = b
	return F
am:
	bC = 0
	h4 = *(*int32)(unsafe.Add(a, uint32(S)+8))
	m.StepsLeft = b - 1
	H = Fn1181(m, l0, h4, bC, bC)
	a = m.M
	b = m.StepsLeft
	if H == bC {
		goto J
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dG = h5 - 16
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+4))
	aH = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(aH) < uint32(dH) {
		goto aL
	}
	dK = dG
aM:
	*(*int32)(unsafe.Add(a, uint32(dK)+4)) = aH
	ik = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if ik == 0 {
		goto J
	}
	bF = 0
	bG = bF
	bH = bF
	bI = bF
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = *(*int32)(unsafe.Add(a, uint32(H)+12))
	il = *(*int32)(unsafe.Add(a, uint32(dL-16)))
	im = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dM = *(*int32)(unsafe.Add(a, uint32(im+bG)))
	*(*int64)(unsafe.Add(a, uint32(dL+bH))) = base.I64_extend_i32_u(dM) | -489626271744
	dN = *(*int32)(unsafe.Add(a, uint32(dM&-1048576)))
	if dN != 0 {
		goto aO
	}
aP:
	dP = bI + 1
	in = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if uint32(dP) < uint32(in) {
		bG = bG + 4
		bH = bH + 8
		bI = dP
		goto aN
	}
J:
	bJ = H
	goto an
aL:
	h6 = m.G1
	bD = aH << 3
	dI = dH - aH
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(H)+12))
	hF = *(*int64)(unsafe.Add(a, uint32(h7+bD)))
	if uint64(hF) < 18446743571198377984 {
		goto o
	}
	an = base.I32_wrap_i64(hF)
	aI = an & -1048576
	h8 = *(*int32)(unsafe.Add(a, uint32(aI)))
	if h8 != 0 {
		goto o
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aI)+32))
	h9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bE)+8))))
	if h9 == 0 {
		goto o
	}
	ia = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aI+int32(uint32(an)>>6)&16380-192)))))
	if int32(uint32(ia)>>(uint(int32(uint32(an)>>3))%32))&1 != 0 {
		goto o
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+16)))
	if ib == 1 {
		goto aR
	}
aS:
	ig = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(an&-4096)+4)))
	ii = *(*int32)(unsafe.Add(a, uint32(ih<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, ig, an, ii)
	a = m.M
	b = m.StepsLeft
o:
	dJ = dI - 1
	if dJ != 0 {
		bD = bD + 8
		dI = dJ
		goto aQ
	}
	ij = *(*int32)(unsafe.Add(a, uint32(H)+12))
	dK = ij - 16
	goto aM
aR:
	ic = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+68))
	ie = *(*int32)(unsafe.Add(a, uint32(h6+172)))
	if id != ie {
		goto o
	}
	goto aS
aO:
	dO = 1
	m.StepsLeft = b - 1
	Fn1174(m, dN, H, dO, bI+int32(uint32(il)>>21), dO)
	a = m.M
	b = m.StepsLeft
	goto aP
ao:
	m.StepsLeft = b - 1
	Fn1062(m, dQ)
	a = m.M
	b = m.StepsLeft
	goto ap
aq:
	F = 0
	goto f
ar:
	iu = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+68))
	iw = m.G1
	ix = *(*int32)(unsafe.Add(a, uint32(iw+172)))
	if iv != ix {
		goto n
	}
	goto as
aT:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	goto az
z:
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if iD != 1 {
		goto i
	}
	iE = *(*int32)(unsafe.Add(a, uint32(aJ&-1048576)))
	if iE != 0 {
		goto i
	}
	if dS != 0 {
		goto aU
	}
aV:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = ao
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = aJ
	iG = *(*int32)(unsafe.Add(a, uint32(h)+172))
	iH = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(iG) < uint32(iH) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto i
at:
	dT = 1
	if uint32(dT) < uint32(T) {
		goto z
	}
	iB = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bL = dT
	bM = iB + T
	goto au
av:
	bN = ao
	goto aw
ax:
	dV = bM
	goto ay
aU:
	m.StepsLeft = b - 1
	iF = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if iF == 0 {
		goto aT
	}
	goto aV
K:
	*(*int32)(unsafe.Add(a, uint32(hD))) = hE
	F = 0
	goto f
p:
	mS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(c)+88))
	mV = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mV
	F = bP
	goto f
g:
	mQ = *(*int32)(unsafe.Add(a, uint32(c)+112))
	mR = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mR
	goto p
A:
	mM = *(*int32)(unsafe.Add(a, uint32(c)+100))
	mN = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(mM))) = mN
	mO = *(*int32)(unsafe.Add(a, uint32(c)+112))
	mP = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(mO))) = mP
	goto p
aW:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(mI))) = mJ
	mK = *(*int32)(unsafe.Add(a, uint32(c)+88))
	mL = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(mK))) = mL
	F = dc
	goto f
B:
	mE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(mE))) = mF
	mG = *(*int32)(unsafe.Add(a, uint32(c)+88))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(mG))) = mH
	F = 0
	goto f
aX:
	mC = *(*int32)(unsafe.Add(a, uint32(c)+88))
	mD = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(mC))) = mD
	F = 0
	goto f
aA:
	if dy == -498216206336 {
		goto aY
	}
	if dx&-17179869184 == -532575944704 {
		goto aZ
	}
	m.StepsLeft = b - 1
	iK = Fn6871(m, l0, l3)
	a = m.M
	b = m.StepsLeft
	bO = iK
a0:
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = bO
	dX = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = dX
	dY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 88
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = dY
	if bO == 0 {
		hD = dX
		hE = dY
		goto K
	}
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 25530196
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 2
	mW = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = mW
	i = c + 96
	m.StepsLeft = b - 1
	iN = Fn7685(m, l0, i, iM+1032, c+56, 540, c+100)
	a = m.M
	b = m.StepsLeft
	if iN == 0 {
		goto aX
	}
	bP = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = bP
	bQ = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bQ
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 76
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = iO
	m.StepsLeft = b - 1
	iP = Fn7687(m, l0, i, 6, c+84)
	a = m.M
	b = m.StepsLeft
	if iP == bP {
		goto p
	}
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if dZ != 0 {
		goto a1
	}
a2:
	i8 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 25532056
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 4
	mX = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = mX
	m.StepsLeft = b - 1
	ja = Fn7685(m, l0, i, i9+1740, c+48, 540, c+100)
	a = m.M
	b = m.StepsLeft
	if ja == 0 {
		goto p
	}
	d5 = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(d5) <= 3 {
		goto a3
	}
	aN = 0
a4:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = aN
	jc = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 112
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = bQ
	d6 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = d6
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = jc
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	je = *(*int32)(unsafe.Add(a, uint32(jd)+uint32(_consts[3])))
	m.StepsLeft = b - 1
	jf = Fn7688(m, l0, i, je+260, c+120)
	a = m.M
	b = m.StepsLeft
	if jf == d6 {
		goto g
	}
	at = c + 164
	au = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if au == 0 {
		goto a5
	}
	jg = *(*int32)(unsafe.Add(a, uint32(au)+4))
	if jg != 3 {
		goto C
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(au))))
	if jh&16 == 0 {
		goto a6
	}
	p = au
a7:
	d8 = 0
	ji = *(*int32)(unsafe.Add(a, uint32(p)+8))
	d9 = *(*int32)(unsafe.Add(a, uint32(p)))
	if d9&64 != 0 {
		goto a8
	}
	av = ji
a9:
	q = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if d9&1024 != 0 {
		goto ba
	}
	if av != 0 {
		goto bb
	}
	aR = 2
bc:
	if uint32(q) <= 15 {
		goto bd
	}
	m.StepsLeft = b - 1
	ju = Fn329(m, aR, q)
	a = m.M
	b = m.StepsLeft
	ex = ju
be:
	aw = ex
v:
	if aw == 0 {
		goto C
	}
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+102)) = uint8(ey)
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(ey)
	b2 = c + 100
	b3 = *(*int32)(unsafe.Add(a, uint32(p)))
	if b3&1024 != 0 {
		goto bf
	}
	jw = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if b3&64 != 0 {
		goto bg
	}
	b4 = jw
bh:
	if b4 != 0 {
		goto bi
	}
	aS = 2
bj:
	if b2 != 0 {
		goto bk
	}
	b5 = 1
bl:
	ax = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if uint32(ax) <= 15 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn320(m, aS, ax, b5, ax)
	a = m.M
	b = m.StepsLeft
w:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+102)))
	if uint32((b8-97)&255) < 26 {
		goto bn
	}
	b9 = b8
bo:
	*(*uint8)(unsafe.Add(a, uint32(c)+102)) = uint8(b9)
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(c)+101)))
	if uint32((ca-97)&255) < 26 {
		goto bp
	}
	cb = ca
bq:
	*(*uint8)(unsafe.Add(a, uint32(c)+101)) = uint8(cb)
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if uint32((cc-97)&255) < 26 {
		goto br
	}
	cd = cc
bs:
	*(*uint8)(unsafe.Add(a, uint32(c)+100)) = uint8(cd)
	eC = 65
	eD = 255
	eE = 25
	if base.B2i32(uint32(eE) < uint32((cd-eC)&eD))|base.B2i32(uint32(eE) < uint32((cb-eC)&eD)) != 0 {
		goto C
	}
	if uint32((b9-65)&255) < 26 {
		goto bt
	}
C:
	jy = *(*int32)(unsafe.Add(a, uint32(c)+120))
	eF = 0
	m.StepsLeft = b - 1
	ce = Fn5450(m, l0, jy, eF)
	a = m.M
	b = m.StepsLeft
	if ce == eF {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = ce
	m.StepsLeft = b - 1
	Fn11038(m, l0, 533, c+32, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, ce)
	a = m.M
	b = m.StepsLeft
	goto g
aY:
	bO = base.I32_wrap_i64(dx)
	goto a0
aZ:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = 8428180
	if dy == -532575944704 {
		goto bu
	}
	dW = 8529440
bv:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = dW
	m.StepsLeft = b - 1
	Fn11038(m, l0, 16, c - -64, 1)
	a = m.M
	b = m.StepsLeft
	iJ = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	hD = l0 + 12
	hE = iJ
	goto K
bu:
	dW = 8480040
	goto bv
a1:
	aL = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(c)+112)) = base.I64_extend_i32_u(dZ) | -489626271744
	ar = 1
	d0 = aL + 24
	hH = *(*int64)(unsafe.Add(a, uint32(d0)))
	if uint64(hH) < 18446743571198377984 {
		goto q
	}
	as = base.I32_wrap_i64(hH)
	aM = as & -1048576
	iQ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if iQ != 0 {
		goto q
	}
	bR = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	iR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bR)+8))))
	if iR == 0 {
		goto q
	}
	iS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM+int32(uint32(as)>>6)&16380-192)))))
	if int32(uint32(iS)>>(uint(int32(uint32(as)>>3))%32))&1 != 0 {
		goto q
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(bR)+16)))
	if iT == 1 {
		goto bw
	}
bx:
	iY = *(*int32)(unsafe.Add(a, uint32(bR)+4))
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(as&-4096)+4)))
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ<<2)+uint32(_consts[1])))
	m.StepsLeft = b - 1
	Fn3508(m, iY, as, i0)
	a = m.M
	b = m.StepsLeft
q:
	dz = *(*int64)(unsafe.Add(a, uint32(c+112)))
	*(*int64)(unsafe.Add(a, uint32(d0))) = dz
	if uint64(dz) < 18446743571198377984 {
		goto j
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dz)&-1048576)))
	if j == 0 {
		goto j
	}
	d1 = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if d1 != aL {
		goto D
	}
	U = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(ar) < uint32(U) {
		goto by
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(j)+196))
	d3 = i2 + U
	if uint32(d3) < uint32(ar) {
		goto D
	}
	bS = 2
	bT = d3
bz:
	if uint32(ar) < uint32(U) {
		goto bA
	}
	bU = U
bB:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = bU
	if uint32(bS) < uint32(bT) {
		goto bC
	}
	d4 = bS
bD:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = d4 - bU
bE:
	goto a2
bw:
	iU = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	iV = *(*int32)(unsafe.Add(a, uint32(iU)+68))
	iW = m.G1
	iX = *(*int32)(unsafe.Add(a, uint32(iW+172)))
	if iV != iX {
		goto q
	}
	goto bx
bF:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
j:
	goto bE
D:
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if i3 != 1 {
		goto j
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(aL&-1048576)))
	if i4 != 0 {
		goto j
	}
	if d1 != 0 {
		goto bG
	}
bH:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = ar
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = aL
	i6 = *(*int32)(unsafe.Add(a, uint32(j)+172))
	i7 = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(i6) < uint32(i7) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
	goto j
by:
	d2 = 2
	if uint32(d2) < uint32(U) {
		goto D
	}
	i1 = *(*int32)(unsafe.Add(a, uint32(j)+196))
	bS = d2
	bT = i1 + U
	goto bz
bA:
	bU = ar
	goto bB
bC:
	d4 = bT
	goto bD
bG:
	m.StepsLeft = b - 1
	i5 = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if i5 == 0 {
		goto bF
	}
	goto bH
a3:
	jb = *(*int32)(unsafe.Add(a, uint32(d5<<2)+uint32(_consts[15])))
	aN = jb
	goto a4
L:
	jB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 25532104
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 4
	mY = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = mY
	m.StepsLeft = b - 1
	jD = Fn7685(m, l0, i, jC+264, c+24, 540, c+124)
	a = m.M
	b = m.StepsLeft
	if jD == 0 {
		goto g
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uint32(eG) <= 3 {
		goto bI
	}
	eH = 0
bJ:
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = eH
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jG = *(*int32)(unsafe.Add(a, uint32(jF)+uint32(_consts[3])))
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 25532144
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 2
	mZ = *(*int64)(unsafe.Add(a, uint32(c)+100))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = mZ
	m.StepsLeft = b - 1
	jH = Fn7685(m, l0, i, jG+268, c+16, 540, c+124)
	a = m.M
	b = m.StepsLeft
	if jH == 0 {
		goto g
	}
	eI = *(*int32)(unsafe.Add(a, uint32(c)+124))
	if uint32(eI) <= 1 {
		goto bK
	}
	eJ = 0
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = eJ
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = c + 100
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = bQ
	eK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = eK
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	jL = *(*int32)(unsafe.Add(a, uint32(jK)+uint32(_consts[3])))
	aT = c + 108
	m.StepsLeft = b - 1
	jM = Fn7688(m, l0, i, jL+1916, aT)
	a = m.M
	b = m.StepsLeft
	if jM == eK {
		goto A
	}
	jN = *(*int32)(unsafe.Add(a, uint32(c)+108))
	if jN == 0 {
		goto bM
	}
	aU = 0
	r = m.G0
	l = r + -64
	m.G0 = l
	ay = *(*int32)(unsafe.Add(a, uint32(aT)))
	eL = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	if 39 < uint32(eL) {
		u = ay
		goto d
	}
	eM = *(*int32)(unsafe.Add(a, uint32(ay)))
	if eM&16 == 0 {
		goto bN
	}
	cf = eM
	B = ay
	g = eL
bO:
	cg = B + 8
	jQ = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if cf&64 != 0 {
		goto bP
	}
	az = jQ
bQ:
	if cf&1024 != 0 {
		goto bR
	}
	if az != 0 {
		goto bS
	}
	I = 2
bT:
	if 15 < uint32(g) {
		goto bU
	}
	if g == 0 {
		goto k
	}
	eY = g & 3
	if 4 <= uint32(g) {
		goto bV
	}
	e2 = aU
	e3 = bB
bW:
	cn = I + e2<<1
	e4 = e3
	e5 = eY
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j0 = int32(*(*uint16)(unsafe.Add(a, uint32(cn))))
	e6 = j0 | e4
	e7 = e5 - 1
	if e7 != 0 {
		cn = cn + 2
		e4 = e6
		e5 = e7
		goto bX
	}
	e8 = e6
bY:
	if uint32(e8&65535) < 128 {
		goto k
	}
E:
	kN = *(*int32)(unsafe.Add(a, uint32(aT)))
	u = kN
d:
	bq = 0
	m.StepsLeft = b - 1
	db = Fn5450(m, l0, u, bq)
	a = m.M
	b = m.StepsLeft
	if db == bq {
		br = bq
		goto F
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = db
	m.StepsLeft = b - 1
	Fn11038(m, l0, 534, l, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, db)
	a = m.M
	b = m.StepsLeft
	br = bq
F:
	m.G0 = l - -64
	if br == 0 {
		goto A
	}
bZ:
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[3])))
	kQ = m.G0
	v = kQ - 32
	m.G0 = v
	*(*int32)(unsafe.Add(a, uint32(v)+24)) = 25532172
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = 3
	m0 = *(*int64)(unsafe.Add(a, uint32(v)+20))
	*(*int64)(unsafe.Add(a, uint32(v)+8)) = m0
	m.StepsLeft = b - 1
	gL = Fn7685(m, l0, i, kP+1920, v+8, 540, v+28)
	a = m.M
	b = m.StepsLeft
	if gL != 0 {
		goto b0
	}
b1:
	m.G0 = v + 32
	kS = *(*int32)(unsafe.Add(a, uint32(c)+100))
	kT = *(*int32)(unsafe.Add(a, uint32(c)+104))
	*(*int32)(unsafe.Add(a, uint32(kS))) = kT
	kU = *(*int32)(unsafe.Add(a, uint32(c)+112))
	kV = *(*int32)(unsafe.Add(a, uint32(c)+116))
	*(*int32)(unsafe.Add(a, uint32(kU))) = kV
	if gL == 0 {
		goto p
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	kX = *(*int32)(unsafe.Add(a, uint32(kW)+uint32(_consts[3])))
	gO = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = 25531812
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = 4
	m1 = *(*int64)(unsafe.Add(a, uint32(c)+112))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = m1
	m.StepsLeft = b - 1
	kY = Fn7685(m, l0, i, kX+1288, c+8, 540, c+100)
	a = m.M
	b = m.StepsLeft
	if kY == 0 {
		goto B
	}
	gP = *(*int32)(unsafe.Add(a, uint32(c)+100))
	if uint32(gP) <= 3 {
		goto b2
	}
	ai = 0
b3:
	*(*uint8)(unsafe.Add(a, uint32(c)+172)) = uint8(ai)
	if ai&255|base.B2i32(gO != 2) == 0 {
		goto b4
	}
	if gO != 1 {
		goto b5
	}
	gQ = 0
b6:
	gR = gQ
	gS = 0
b7:
	m.StepsLeft = b - 1
	k3 = Fn7682(m, l0, c+128, i, gS, gR, base.I32_extend8_s(ai))
	a = m.M
	b = m.StepsLeft
	if k3 == 0 {
		goto B
	}
	k4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[3])))
	k6 = m.G0
	w = k6 - 32
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = 2
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = 25531848
	m2 = *(*int64)(unsafe.Add(a, uint32(w)+20))
	*(*int64)(unsafe.Add(a, uint32(w)+8)) = m2
	m.StepsLeft = b - 1
	gT = Fn7685(m, l0, i, k5+212, w+8, 540, w+28)
	a = m.M
	b = m.StepsLeft
	if gT != 0 {
		goto b8
	}
b9:
	m.G0 = w + 32
	if gT == 0 {
		goto B
	}
	dc = 0
	k8 = base.B2i32(ai&255 == 3)
	if ai&255 == 3 {
		goto ca
	}
	gW = dc
cb:
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = gW
	gX = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(gX)
	*(*uint8)(unsafe.Add(a, uint32(c)+116)) = uint8(gX)
	k9 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	la = *(*int32)(unsafe.Add(a, uint32(k9)+uint32(_consts[3])))
	gY = la + 1964
	x = c + 112
	O = m.G0
	d = O + -64
	m.G0 = d
	lb = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	gZ = O + -48
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = gZ
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = -523986010112
	g0 = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = g0
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = lb
	lc = *(*int32)(unsafe.Add(a, uint32(gY)))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = g0
	m3 = int64(*(*uint32)(unsafe.Add(a, uint32(i))))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = O + -32
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = m3 | -498216206336
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = gZ
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = O + -12
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = lc
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = ld
	g1 = O + -4
	g2 = O + -24
	bt = O + -40
	le = *(*int32)(unsafe.Add(a, uint32(i)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	lh = *(*int32)(unsafe.Add(a, uint32(lg)))
	g3 = *(*int32)(unsafe.Add(a, uint32(lh)+20))
	if g3 != 0 {
		goto cc
	}
cd:
	m.StepsLeft = b - 1
	li = Fn6978(m, l0, i, g2, g1, bt)
	a = m.M
	b = m.StepsLeft
	lj = *(*int32)(unsafe.Add(a, uint32(d)+52))
	lk = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(lj))) = lk
	ll = *(*int32)(unsafe.Add(a, uint32(d)+32))
	lm = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(ll))) = lm
	if li != 0 {
		goto M
	}
l:
	mj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(mj))) = mk
	by = 0
G:
	m.G0 = d - -64
	if by == 0 {
		goto aW
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(x)+4)))
	if mr == 0 {
		goto ce
	}
	hx = *(*int32)(unsafe.Add(a, uint32(x)))
	switch hx {
	case 0:
		hy = hx
		goto N
	case 1:
		goto cf
	case 2:
		goto cg
	case 3, 4:
		goto ch
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8596567
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	if aN != 2 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 543, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto g
bt:
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+102)))
	*(*uint8)(unsafe.Add(a, uint32(at)+2)) = uint8(jz)
	jA = int32(*(*uint16)(unsafe.Add(a, uint32(c)+100)))
	*(*uint16)(unsafe.Add(a, uint32(at))) = uint16(jA)
	goto L
a6:
	m.StepsLeft = b - 1
	d7 = Fn5955(m, au, l0)
	a = m.M
	b = m.StepsLeft
	if d7 == 0 {
		goto g
	}
	p = d7
	goto a7
a8:
	av = p + 8
	goto a9
ba:
	ea = 1
	if av != 0 {
		goto ci
	}
	aO = ea
cj:
	if uint32(q) <= 15 {
		goto ck
	}
	m.StepsLeft = b - 1
	jo = Fn328(m, aO, q)
	a = m.M
	b = m.StepsLeft
	aw = jo
	goto v
ci:
	aO = av
	goto cj
ck:
	if q == 0 {
		ex = ea
		goto be
	}
	eb = q & 3
	aP = 0
	if 4 <= uint32(q) {
		goto cl
	}
	ed = aP
	ee = aP
cm:
	ef = ed
	bY = aO + ee
	eg = eb
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	eh = jn | ef
	ei = 1
	ej = eg - ei
	if ej != 0 {
		ef = eh
		bY = bY + ei
		eg = ej
		goto cn
	}
	ek = eh
co:
	aw = base.B2i32(0 <= base.I32_extend8_s(ek))
	goto v
cl:
	ec = aP
	bV = aP
cp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aQ = aO + bV
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+3))))
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+2))))
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(aQ+1))))
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	bW = jj | (jk | (jl | (jm | ec)))
	bX = bV + 4
	if q&12 != bX {
		ec = bW
		bV = bX
		goto cp
	}
	if eb == 0 {
		ek = bW
		goto co
	}
	ed = bW
	ee = bX
	goto cm
bb:
	aR = av
	goto bc
bd:
	if q == 0 {
		goto cq
	}
	el = q & 3
	em = 0
	if 4 <= uint32(q) {
		goto cr
	}
	eq = em
	er = d8
cs:
	b1 = aR + eq<<1
	es = er
	et = el
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jt = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	eu = jt | es
	ev = et - 1
	if ev != 0 {
		b1 = b1 + 2
		es = eu
		et = ev
		goto ct
	}
	ew = eu
cu:
	aw = base.B2i32(uint32(ew&65535) < 128)
	goto v
cq:
	aw = 1
	goto v
cr:
	V = aR
	en = em
	eo = d8
cv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jp = int32(*(*uint16)(unsafe.Add(a, uint32(V+6))))
	ep = 4
	jq = int32(*(*uint16)(unsafe.Add(a, uint32(V+ep))))
	jr = int32(*(*uint16)(unsafe.Add(a, uint32(V+2))))
	js = int32(*(*uint16)(unsafe.Add(a, uint32(V))))
	bZ = jp | (jq | (jr | (js | eo)))
	b0 = en + ep
	if q&12 != b0 {
		V = V + 8
		en = b0
		eo = bZ
		goto cv
	}
	if el == 0 {
		ew = bZ
		goto cu
	}
	eq = b0
	er = bZ
	goto cs
bf:
	ez = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if ez == 0 {
		goto w
	}
	jv = *(*int32)(unsafe.Add(a, uint32(p)+8))
	if b3&64 != 0 {
		goto cw
	}
	eA = jv
cx:
	base.MemoryCopy(m, b2, eA, ez)
	goto w
cw:
	eA = p + 8
	goto cx
bg:
	b4 = p + 8
	goto bh
bi:
	aS = b4
	goto bj
bk:
	b5 = b2
	goto bl
bm:
	if ax == 0 {
		goto w
	}
	b6 = b5
	b7 = aS
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	*(*uint8)(unsafe.Add(a, uint32(b6))) = uint8(jx)
	eB = b7 + 2
	if uint32(eB) < uint32(aS+ax<<1) {
		b6 = b6 + 1
		b7 = eB
		goto cy
	}
	goto w
bn:
	b9 = b8 - 32
	goto bo
bp:
	cb = ca - 32
	goto bq
br:
	cd = cc - 32
	goto bs
bI:
	jE = *(*int32)(unsafe.Add(a, uint32(eG<<2)+uint32(_consts[16])))
	eH = jE
	goto bJ
bK:
	jI = *(*int32)(unsafe.Add(a, uint32(eI<<2)+uint32(_consts[17])))
	eJ = jI
	goto bL
bM:
	if aN != 3 {
		goto bZ
	}
	m.StepsLeft = b - 1
	Fn11038(m, l0, 544, 0, 1)
	a = m.M
	b = m.StepsLeft
	goto A
bN:
	m.StepsLeft = b - 1
	aV = Fn5955(m, ay, l0)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		jO = *(*int32)(unsafe.Add(a, uint32(aV)+4))
		jP = *(*int32)(unsafe.Add(a, uint32(aV)))
		cf = jP
		B = aV
		g = jO
		goto bO
	}
	br = 0
	goto F
bP:
	az = cg
	goto bQ
k:
	aG = 0
	*(*int64)(unsafe.Add(a, uint32(l)+47)) = aG
	*(*int64)(unsafe.Add(a, uint32(l)+40)) = aG
	*(*int64)(unsafe.Add(a, uint32(l)+32)) = aG
	*(*int64)(unsafe.Add(a, uint32(l)+24)) = aG
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = aG
	cF = *(*int32)(unsafe.Add(a, uint32(B)))
	if cF&1024 != 0 {
		goto cz
	}
	ke = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if cF&64 != 0 {
		goto cA
	}
	cG = ke
cB:
	if cG != 0 {
		goto cC
	}
	J = 2
cD:
	n = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if uint32(n) <= 15 {
		goto cE
	}
	a0 = r + -48
	if uint32(n) <= uint32(n) {
		goto cF
	}
	m.StepsLeft = b - 1
	Fn197(m, 21522060, 97, 21522380)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bU:
	cw = 0
	fq = g << 1
	fr = fq & 2147483616
	if fr == cw {
		goto O
	}
	cx = I
	fs = fr
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	j7 = Fn326(m, cx)
	a = m.M
	b = m.StepsLeft
	if j7 != 0 {
		goto cH
	}
	fJ = 0
cI:
	if fJ == 0 {
		goto E
	}
	goto k
cJ:
	aX = g & 2147483632
	if aX == 0 {
		goto P
	}
	e9 = aX
	co = W
cK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	j1 = Fn311(m, co)
	a = m.M
	b = m.StepsLeft
	if j1 != 0 {
		goto cL
	}
	cv = 0
Q:
	if cv == 0 {
		goto E
	}
	goto k
bR:
	if az != 0 {
		goto cM
	}
	W = 1
cN:
	if 15 < uint32(g) {
		goto cJ
	}
	if g == 0 {
		goto k
	}
	eN = g & 3
	eO = 0
	if 4 <= uint32(g) {
		goto cO
	}
	eQ = eO
	eR = aU
cP:
	eS = eQ
	ck = eR + W
	eT = eN
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(ck))))
	eU = jV | eS
	eV = 1
	eW = eT - eV
	if eW != 0 {
		eS = eU
		ck = ck + eV
		eT = eW
		goto cQ
	}
	eX = eU
cR:
	if base.I32_extend8_s(eX) < 0 {
		goto E
	}
	goto k
cM:
	W = az
	goto cN
cO:
	eP = eO
	ch = aU
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aW = ch + W
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(aW+3))))
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(aW+2))))
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(aW+1))))
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	ci = jR | (jS | (jT | (jU | eP)))
	cj = ch + 4
	if g&12 != cj {
		eP = ci
		ch = cj
		goto cS
	}
	if eN == 0 {
		eX = ci
		goto cR
	}
	eQ = ci
	eR = cj
	goto cP
bS:
	I = az
	goto bT
bV:
	X = I
	eZ = aU
	e0 = bB
cT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jW = int32(*(*uint16)(unsafe.Add(a, uint32(X+6))))
	e1 = 4
	jX = int32(*(*uint16)(unsafe.Add(a, uint32(X+e1))))
	jY = int32(*(*uint16)(unsafe.Add(a, uint32(X+2))))
	jZ = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	cl = jW | (jX | (jY | (jZ | e0)))
	cm = eZ + e1
	if g&12 != cm {
		X = X + 8
		eZ = cm
		e0 = cl
		goto cT
	}
	if eY == 0 {
		e8 = cl
		goto bY
	}
	e2 = cm
	e3 = cl
	goto bW
P:
	aY = g & 15
	if aY == 0 {
		goto cU
	}
	fc = W + aX
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(fc))))
	if aY == 1 {
		cu = cp
		goto R
	}
	fd = aY - 1
	fe = 3
	ff = fd & fe
	fg = 0
	if uint32(fe) <= uint32(aY-2) {
		goto cV
	}
	fj = fg
	fk = cp
cW:
	fl = ff
	ct = fj + aX + W + 1
	fm = fk
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	fn = j6 | fm
	fo = 1
	fp = fl - fo
	if fp != 0 {
		fl = fp
		ct = ct + fo
		fm = fn
		goto cX
	}
	cu = fn
R:
	cv = base.B2i32(0 <= base.I32_extend8_s(cu))
	goto Q
cL:
	fa = 16
	fb = e9 - fa
	if fb != 0 {
		e9 = fb
		co = co + fa
		goto cK
	}
	goto P
cU:
	cv = 1
	goto Q
cV:
	cq = fg
	fh = cp
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aZ = cq + fc
	fi = 4
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+fi))))
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+3))))
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+2))))
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ+1))))
	cr = j2 | (j3 | (j4 | (j5 | fh)))
	cs = cq + fi
	if fd&-4 != cs {
		cq = cs
		fh = cr
		goto cY
	}
	if ff == 0 {
		cu = cr
		goto R
	}
	fj = cs
	fk = cr
	goto cW
O:
	cy = fq & 30
	if cy != 0 {
		goto cZ
	}
	fI = 1
c0:
	fJ = fI
	goto cI
cH:
	ft = 32
	fu = fs - ft
	if fu != 0 {
		cx = cx + ft
		fs = fu
		goto cG
	}
	goto O
cZ:
	cz = int32(*(*uint16)(unsafe.Add(a, uint32(I+g&1073741808<<1))))
	if cy == 2 {
		cE = cz
		goto S
	}
	fv = 1
	cA = int32(uint32(cy-2) >> (uint(fv) % 32))
	fw = 3
	fx = cA & fw
	if uint32(fw) <= uint32(cA-fv) {
		goto c1
	}
	fB = cz
	fC = cw
c2:
	fD = 1
	cD = g<<(uint(fD)%32)&2147483616 + fC<<(uint(fD)%32) + I + 2
	fE = fB
	fF = fx
c3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kc = int32(*(*uint16)(unsafe.Add(a, uint32(cD))))
	fG = kc | fE
	fH = fF - 1
	if fH != 0 {
		cD = cD + 2
		fE = fG
		fF = fH
		goto c3
	}
	cE = fG
S:
	fI = base.B2i32(uint32(cE&65535) < 128)
	goto c0
c1:
	Y = g<<1&2147483616 + I + 8
	fy = cz
	fz = cw
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	j9 = int32(*(*uint16)(unsafe.Add(a, uint32(Y-2))))
	fA = 4
	ka = int32(*(*uint16)(unsafe.Add(a, uint32(Y-fA))))
	kb = int32(*(*uint16)(unsafe.Add(a, uint32(Y-6))))
	cB = j8 | (j9 | (ka | (kb | fy)))
	cC = fz + fA
	if cA&2147483644 != cC {
		Y = Y + 8
		fy = cB
		fz = cC
		goto c4
	}
	if fx == 0 {
		cE = cB
		goto S
	}
	fB = cB
	fC = cC
	goto c2
r:
	cP = r + -2
	hI = base.I64_extend_i32_u(r + -48)
	C = *(*int32)(unsafe.Add(a, uint32(aT)))
	D = *(*int32)(unsafe.Add(a, uint32(C)+4))
	hJ = 32
	hK = hI | base.I64_extend_i32_u(D)<<(uint(hJ)%64)
	hL = int64(uint64(hK) >> (uint(hJ) % 64))
	a4 = base.I32_wrap_i64(hL)
	f2 = base.I32_wrap_i64(hK)
	cQ = 45
	a5 = 0
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a6 = int32(uint32(cQ) >> 1)
	f3 = a6<<2 + a5
	f4 = *(*int32)(unsafe.Add(a, uint32(f3)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	cR = Fn1018(m, f4)
	a = m.M
	b = m.StepsLeft
	if uint32(a4) < uint32(cR) {
		goto c6
	}
	f5 = cR
c7:
	m.StepsLeft = b - 1
	f6 = Fn1011(m, f4, f2, f5)
	a = m.M
	b = m.StepsLeft
	if f6 == 0 {
		goto c8
	}
	if f6 < 0 {
		goto T
	}
	aa = a5
	a7 = a6
U:
	if a7 != 0 {
		cQ = a7
		a5 = aa
		goto c5
	}
	if aa == 180 {
		goto V
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aa)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	kl = Fn1018(m, f7)
	a = m.M
	b = m.StepsLeft
	if kl != a4 {
		goto V
	}
	m.StepsLeft = b - 1
	km = Fn1011(m, f2, f7, a4)
	a = m.M
	b = m.StepsLeft
	if km == 0 {
		goto c9
	}
V:
	kn = 0
	*(*uint16)(unsafe.Add(a, uint32(cP))) = uint16(kn)
da:
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(l)+63)))
	if kq != 0 {
		goto db
	}
	dA = *(*int64)(unsafe.Add(a, _consts[19]))
	ab = base.I32_wrap_i64(int64(uint64(dA) >> 32))
	if 4294967296 <= uint64(dA) {
		goto dc
	}
	bh = 0
dd:
	c4 = r + -2
	if uint32(D) < uint32(bh) {
		goto de
	}
	gx = bh
df:
	hM = 32
	hN = base.I64_extend_i32_u(gx)<<(uint(hM)%64) | hI
	hO = int64(uint64(hN) >> (uint(hM) % 64))
	bi = base.I32_wrap_i64(hO)
	gy = base.I32_wrap_i64(hN)
	c5 = 45
	bj = 0
dg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bk = int32(uint32(c5) >> 1)
	gz = bk<<2 + bj
	gA = *(*int32)(unsafe.Add(a, uint32(gz)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	c6 = Fn1018(m, gA)
	a = m.M
	b = m.StepsLeft
	if uint32(bi) < uint32(c6) {
		goto dh
	}
	gB = c6
di:
	m.StepsLeft = b - 1
	gC = Fn1011(m, gA, gy, gB)
	a = m.M
	b = m.StepsLeft
	if gC == 0 {
		goto dj
	}
	if gC < 0 {
		goto W
	}
	ag = bj
	bl = bk
X:
	if bl != 0 {
		c5 = bl
		bj = ag
		goto dg
	}
	if ag == 180 {
		goto Y
	}
	gD = *(*int32)(unsafe.Add(a, uint32(ag)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	kz = Fn1018(m, gD)
	a = m.M
	b = m.StepsLeft
	if kz != bi {
		goto Y
	}
	m.StepsLeft = b - 1
	kA = Fn1011(m, gy, gD, bi)
	a = m.M
	b = m.StepsLeft
	if kA == 0 {
		goto dk
	}
Y:
	kB = 0
	*(*uint16)(unsafe.Add(a, uint32(c4))) = uint16(kB)
dl:
	c7 = ab + bh
	if uint32(D) < uint32(c7) {
		goto dm
	}
	c8 = r + -4
	hP = 32
	hQ = base.I64_extend_i32_u(r+-48+c7) | base.I64_extend_i32_u(D-c7)<<(uint(hP)%64)
	hR = int64(uint64(hQ) >> (uint(hP) % 64))
	bm = base.I32_wrap_i64(hR)
	gE = base.I32_wrap_i64(hQ)
	c9 = 45
	bn = 0
dn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bo = int32(uint32(c9) >> 1)
	gF = bo<<2 + bn
	gG = *(*int32)(unsafe.Add(a, uint32(gF)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	da = Fn1018(m, gG)
	a = m.M
	b = m.StepsLeft
	if uint32(bm) < uint32(da) {
		goto do
	}
	gH = da
dp:
	m.StepsLeft = b - 1
	gI = Fn1011(m, gG, gE, gH)
	a = m.M
	b = m.StepsLeft
	if gI == 0 {
		goto dq
	}
	if gI < 0 {
		goto Z
	}
	ah = bn
	bp = bo
aa:
	if bp != 0 {
		c9 = bp
		bn = ah
		goto dn
	}
	if ah == 180 {
		goto ab
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(ah)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	kE = Fn1018(m, gJ)
	a = m.M
	b = m.StepsLeft
	if kE != bm {
		goto ab
	}
	m.StepsLeft = b - 1
	kF = Fn1011(m, gE, gJ, bm)
	a = m.M
	b = m.StepsLeft
	if kF == 0 {
		goto dr
	}
ab:
	kG = 0
	*(*uint16)(unsafe.Add(a, uint32(c8))) = uint16(kG)
ds:
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(l)+63)))
	if kJ == 0 {
		u = C
		goto d
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(l)+61)))
	if kK == 0 {
		u = C
		goto d
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(l)+62)))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(l)+60)))
	gK = kL | kM<<8
dt:
	*(*uint16)(unsafe.Add(a, uint32(c+167))) = uint16(gK)
	br = 1
	goto F
cz:
	fK = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if fK == 0 {
		goto r
	}
	kd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if cF&64 != 0 {
		goto du
	}
	fL = kd
dv:
	base.MemoryCopy(m, r+-48, fL, fK)
	goto r
du:
	fL = cg
	goto dv
cA:
	cG = cg
	goto cB
cC:
	J = cG
	goto cD
cE:
	if n == 0 {
		goto r
	}
	cH = J
	cI = r + -48
dw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(kf)
	fM = cH + 2
	if uint32(fM) < uint32(J+n<<1) {
		cH = fM
		cI = cI + 1
		goto dw
	}
	goto r
cF:
	fN = int32(uint32(n) >> 5)
	if fN != 0 {
		goto dx
	}
dy:
	if n&16 != 0 {
		goto dz
	}
dA:
	fT = n & 15
	if fT == 0 {
		goto ac
	}
	cJ = n & 1073741808
	fU = n & 3
	fV = 0
	if 4 <= uint32(fT) {
		goto dB
	}
	cM = fV
dC:
	fY = 1
	cN = J + (n<<(uint(fY)%32)&2147483616 + cM<<(uint(fY)%32))
	cO = a0 + (cM + cJ)
	fZ = fU
dD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(cN))))
	*(*uint8)(unsafe.Add(a, uint32(cO))) = uint8(kk)
	f0 = 1
	f1 = fZ - f0
	if f1 != 0 {
		cN = cN + 2
		cO = cO + f0
		fZ = f1
		goto dD
	}
ac:
	goto r
dx:
	a1 = J
	a2 = a0
	fO = fN
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	m.StepsLeft = b - 1
	Fn321(m, a1, a2)
	a = m.M
	b = m.StepsLeft
	fP = 32
	m.StepsLeft = b - 1
	Fn321(m, a1+fP, a2+16)
	a = m.M
	b = m.StepsLeft
	fQ = fO - 1
	if fQ != 0 {
		a1 = a1 - -64
		a2 = a2 + fP
		fO = fQ
		goto dE
	}
	goto dy
dz:
	fR = 4
	fS = int32(uint32(n)>>(uint(fR)%32)) & 67108862
	m.StepsLeft = b - 1
	Fn321(m, J+fS<<5, a0+fS<<(uint(fR)%32))
	a = m.M
	b = m.StepsLeft
	goto dA
dB:
	Z = J + cJ<<1
	cK = fV
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a3 = cK + (a0 + cJ)
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(Z))))
	*(*uint8)(unsafe.Add(a, uint32(a3))) = uint8(kg)
	fW = 2
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(Z+fW))))
	*(*uint8)(unsafe.Add(a, uint32(a3+1))) = uint8(kh)
	fX = 4
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(Z+fX))))
	*(*uint8)(unsafe.Add(a, uint32(a3+fW))) = uint8(ki)
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(Z+6))))
	*(*uint8)(unsafe.Add(a, uint32(a3+3))) = uint8(kj)
	cL = cK + fX
	if n&12 != cL {
		Z = Z + 8
		cK = cL
		goto dF
	}
	if fU == 0 {
		goto ac
	}
	cM = cL
	goto dC
T:
	aa = f3 + 4
	a7 = cQ + (a6 ^ -1)
	goto U
c6:
	f5 = a4
	goto c7
c8:
	if uint64(base.I64_extend_i32_u(cR)) < uint64(hL) {
		goto T
	}
	aa = a5
	a7 = a6
	goto U
c9:
	ko = 1
	*(*uint8)(unsafe.Add(a, uint32(cP)+1)) = uint8(ko)
	kp = int32(uint32(aa) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(cP))) = uint8(kp)
	goto da
dm:
	m.StepsLeft = b - 1
	Fn11063(m, 8452682, 8627577)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
db:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(l)+62)))
	gK = kr | -256
	goto dt
dc:
	if D < ab {
		u = C
		goto d
	}
	f8 = r + -48
	f9 = f8 + D
	ga = base.I32_wrap_i64(dA)
	ac = int32(*(*int8)(unsafe.Add(a, uint32(ga))))
	gb = D
	t = f8
dG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = gb - ab + 1
	a8 = 0
	if base.B2i32(t&3 == a8)|base.B2i32(E == a8) == a8 {
		goto dH
	}
	K = t
	L = E
	aA = base.B2i32(E != a8)
x:
	if aA == 0 {
		goto ad
	}
	gg = ac & 255
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	if base.B2i32(gg == kw)|base.B2i32(uint32(L) < 4) == 0 {
		goto dI
	}
	gl = K
	cY = L
dJ:
	if cY == 0 {
		goto ad
	}
	ad = gl
	ae = cY
s:
	bg = ad
	gm = ae
dK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(bg))))
	if ac&255 == ky {
		goto dL
	}
	gn = 1
	gp = gm - gn
	if gp != 0 {
		bg = bg + gn
		gm = gp
		goto dK
	}
ad:
	af = 0
dM:
	if af == 0 {
		u = C
		goto d
	}
	cZ = 0
	if ab == cZ {
		c3 = cZ
		goto ae
	}
	c0 = af
	c1 = ga
	gq = ab
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(c1))))
	if gr == gs {
		goto dO
	}
	c3 = gr - gs
ae:
	if c3 != 0 {
		goto dP
	}
	if af == f9 {
		u = C
		goto d
	}
	gw = af - (r + -48)
	if gw == -1 {
		u = C
		goto d
	}
	bh = gw
	goto dd
dH:
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	if ks == ac&255 {
		goto dQ
	}
	gc = 1
	a9 = E - gc
	cS = 0
	ba = t + gc
	if base.B2i32(ba&3 == cS)|base.B2i32(a9 == cS) != 0 {
		K = ba
		L = a9
		aA = base.B2i32(a9 != cS)
		goto x
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(ba))))
	if kt == ac&255 {
		ad = ba
		ae = a9
		goto s
	}
	gd = 2
	bb = E - gd
	cT = 0
	bc = t + gd
	if base.B2i32(bc&3 == cT)|base.B2i32(bb == cT) != 0 {
		K = bc
		L = bb
		aA = base.B2i32(bb != cT)
		goto x
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	if ku == ac&255 {
		ad = bc
		ae = bb
		goto s
	}
	cU = 3
	bd = E - cU
	cV = 0
	be = t + cU
	if base.B2i32(be&cU == cV)|base.B2i32(bd == cV) != 0 {
		K = be
		L = bd
		aA = base.B2i32(bd != cV)
		goto x
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	if kv == ac&255 {
		ad = be
		ae = bd
		goto s
	}
	ge = 4
	gf = E - ge
	K = t + ge
	L = gf
	aA = base.B2i32(gf != 0)
	goto x
dQ:
	ad = t
	ae = E
	goto s
dI:
	bf = K
	cW = L
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kx = *(*int32)(unsafe.Add(a, uint32(bf)))
	gh = kx ^ gg*16843009
	gi = -2139062144
	if (16843008-gh|gh)&gi != gi {
		ad = bf
		ae = cW
		goto s
	}
	gj = 4
	gk = bf + gj
	cX = cW - gj
	if 3 < uint32(cX) {
		bf = gk
		cW = cX
		goto dR
	}
	gl = gk
	cY = cX
	goto dJ
dL:
	af = bg
	goto dM
dO:
	c2 = 1
	gt = gq - c2
	if gt != 0 {
		c0 = c0 + c2
		c1 = c1 + c2
		gq = gt
		goto dN
	}
	c3 = cZ
	goto ae
dP:
	gu = af + 1
	gv = f9 - gu
	if gv < ab {
		u = C
		goto d
	}
	gb = gv
	t = gu
	goto dG
de:
	gx = D
	goto df
W:
	ag = gz + 4
	bl = c5 + (bk ^ -1)
	goto X
dh:
	gB = bi
	goto di
dj:
	if uint64(base.I64_extend_i32_u(c6)) < uint64(hO) {
		goto W
	}
	ag = bj
	bl = bk
	goto X
dk:
	kC = 1
	*(*uint8)(unsafe.Add(a, uint32(c4)+1)) = uint8(kC)
	kD = int32(uint32(ag) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(kD)
	goto dl
Z:
	ah = gF + 4
	bp = c9 + (bo ^ -1)
	goto aa
do:
	gH = bm
	goto dp
dq:
	if uint64(base.I64_extend_i32_u(da)) < uint64(hR) {
		goto Z
	}
	ah = bn
	bp = bo
	goto aa
dr:
	kH = 1
	*(*uint8)(unsafe.Add(a, uint32(c8)+1)) = uint8(kH)
	kI = int32(uint32(ah) >> 2)
	*(*uint8)(unsafe.Add(a, uint32(c8))) = uint8(kI)
	goto ds
b0:
	gM = *(*int32)(unsafe.Add(a, uint32(v)+28))
	if uint32(gM) <= 2 {
		goto dS
	}
	gN = 0
dT:
	*(*int32)(unsafe.Add(a, uint32(c+160))) = gN
	goto b1
dS:
	kR = *(*int32)(unsafe.Add(a, uint32(gM<<2)+uint32(_consts[20])))
	gN = kR
	goto dT
b2:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(gP)+uint32(_consts[21]))))
	ai = kZ
	goto b3
b4:
	aj = 3
	k0 = int32(*(*int8)(unsafe.Add(a, uint32(at)+2)))
	k1 = int32(*(*int8)(unsafe.Add(a, uint32(at)+1)))
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(at))))
	e = (k0 - 65 | (k1<<5 - 2080 | (k2<<10 - 1024))) & 65535
	if uint32(e) <= 12034 {
		goto dU
	}
	if uint32(e) <= 21255 {
		goto dV
	}
	if uint32(e) <= 23556 {
		goto dW
	}
	if base.B2i32(e == 23557)|base.B2i32(e == 24037) != 0 {
		goto b
	}
	if e != 24005 {
		goto c
	}
b:
	bs = 0
af:
	gR = bs
	gS = bs
	goto b7
c:
	bs = 2
	goto af
h:
	bs = N
	goto af
ag:
	N = 4
	goto h
dU:
	if uint32(e) <= 8777 {
		goto dX
	}
	if uint32(e) <= 10628 {
		goto dY
	}
	if base.B2i32(e == 10629)|base.B2i32(e == 10806) != 0 {
		goto b
	}
	if e != 10947 {
		goto c
	}
	N = aj
	goto h
dX:
	if uint32(e) <= 3364 {
		goto dZ
	}
	if base.B2i32(e == 3365)|base.B2i32(e == 6565) != 0 {
		goto b
	}
	if e != 8707 {
		goto c
	}
	N = aj
	goto h
dZ:
	switch e - 2405 {
	case 0:
		goto ag
	case 1, 2, 3, 4, 5, 6, 7, 8, 9:
		goto c
	case 10:
		goto b
	default:
	}
	if e == 1251 {
		N = aj
		goto h
	}
	if e != 1285 {
		goto c
	}
	goto b
dY:
	if e == 8778 {
		goto b
	}
	if e == 9667 {
		N = aj
		goto h
	}
	if e != 9720 {
		goto c
	}
	goto b
dV:
	if uint32(e) <= 18116 {
		goto d0
	}
	if e == 18117 {
		goto b
	}
	if e == 19875 {
		N = aj
		goto h
	}
	if e != 20695 {
		goto c
	}
	goto b
d0:
	if base.B2i32(e == 12035)|base.B2i32(e == 14737) != 0 {
		N = aj
		goto h
	}
	if e != 16134 {
		goto c
	}
	goto b
dW:
	switch e - 21256 {
	case 0:
		goto b
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto c
	case 14:
		goto ag
	default:
	}
	if base.B2i32(e == 21923)|base.B2i32(e == 22165) != 0 {
		goto b
	}
	goto c
b5:
	gQ = 3
	goto b6
b8:
	gU = *(*int32)(unsafe.Add(a, uint32(w)+28))
	if uint32(gU) <= 1 {
		goto d1
	}
	gV = 0
d2:
	*(*uint8)(unsafe.Add(a, uint32(c+173))) = uint8(gV)
	goto b9
d1:
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(gU)+uint32(_consts[22]))))
	gV = k7
	goto d2
ca:
	gW = 2
	goto cb
ah:
	*(*int32)(unsafe.Add(a, uint32(x))) = k8
	hv = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+4)) = uint8(hv)
	by = hv
	goto G
m:
	mo = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mp = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(mo))) = mp
	*(*uint8)(unsafe.Add(a, uint32(x))) = uint8(al)
	mq = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+4)) = uint8(mq)
	by = g5
	goto G
H:
	ml = *(*int32)(unsafe.Add(a, uint32(d)+16))
	mm = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(ml))) = mm
	if 4 < uint32(aE) {
		goto ah
	}
	hu = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+4)) = uint8(hu)
	mn = *(*int32)(unsafe.Add(a, uint32(aE<<2)+uint32(_consts[23])))
	*(*int32)(unsafe.Add(a, uint32(x))) = mn
	by = hu
	goto G
M:
	s = *(*int64)(unsafe.Add(a, uint32(d)+24))
	bA = s & -4294967296
	if bA == -523986010112 {
		goto d3
	}
	g5 = 1
	if s == -515396075519 {
		al = g5
		goto m
	}
	if bA != -541165879296 {
		goto d4
	}
	if base.I32_wrap_i64(s) != 0 {
		am = s
		goto t
	}
	al = 0
	goto m
d5:
	m.StepsLeft = b - 1
	ln = m.T0[g4].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, i, g2, g1, bt)
	a = m.M
	b = m.StepsLeft
	lo = *(*int32)(unsafe.Add(a, uint32(d)+52))
	lp = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(lo))) = lp
	lq = *(*int32)(unsafe.Add(a, uint32(d)+32))
	lr = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(lq))) = lr
	if ln == 0 {
		goto l
	}
	goto M
cc:
	g4 = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	if g4 != 0 {
		goto d5
	}
	goto cd
d3:
	ls = *(*int32)(unsafe.Add(a, uint32(d)+16))
	lt = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(ls))) = lt
	goto ah
t:
	if am&-4294967296 == -489626271744 {
		goto d6
	}
	lD = m.G0
	f = lD - 16
	m.G0 = f
	dD = *(*int64)(unsafe.Add(a, uint32(bt)))
	if dD&-4294967296 == -498216206336 {
		goto d7
	}
	G = dD
d8:
	R = G & -4294967296
	if R != -541165879296 {
		goto d9
	}
	m.StepsLeft = b - 1
	lI = Fn1778(m, l0, base.I32_wrap_i64(G), 0)
	a = m.M
	b = m.StepsLeft
	y = lI
e:
	m.G0 = f + 16
	aB = y
ea:
	if aB == 0 {
		goto l
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if lZ&16 == 0 {
		goto eb
	}
	aC = aB
ec:
	bu = aC + 8
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	aE = 0
ed:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ha = aE << 3
	l4 = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[24])))
	if l4 != aD {
		goto ai
	}
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+uint32(_consts[25])))
	dh = *(*int32)(unsafe.Add(a, uint32(aC)))
	if dh&1024 == 0 {
		goto ee
	}
	l8 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if dh&64 != 0 {
		goto ef
	}
	hg = l8
eg:
	dk = 0
	if aD == dk {
		do = dk
		goto aj
	}
	dl = hb
	dm = hg
	hh = aD
eh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(dl))))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(dm))))
	if hi == hj {
		goto ei
	}
	do = hi - hj
aj:
	if do == 0 {
		goto H
	}
ai:
	hl = aE + 1
	if hl != 5 {
		aE = hl
		goto ed
	}
	dp = *(*int32)(unsafe.Add(a, uint32(gY)))
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(dp))))
	if l9&16 == 0 {
		goto ej
	}
	aF = dp
ek:
	dq = 0
	ma = m.G0
	hn = 16
	P = ma - hn
	m.G0 = P
	ho = *(*int32)(unsafe.Add(a, uint32(aF)))
	if ho&hn == dq {
		goto el
	}
	Q = aF
	bv = ho
em:
	if bv&1024 == 0 {
		goto en
	}
	bw = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	hp = bw + 1
	m.StepsLeft = b - 1
	hq = Fn1061(m, hp)
	a = m.M
	b = m.StepsLeft
	if hq == 0 {
		goto eo
	}
	bx = hq
	hs = bv
ep:
	if bw != 0 {
		goto eq
	}
er:
	mi = 0
	*(*uint8)(unsafe.Add(a, uint32(bx+bw))) = uint8(mi)
	ak = bx
I:
	m.G0 = P + 16
	if ak == 0 {
		goto l
	}
	m.StepsLeft = b - 1
	du = Fn5450(m, l0, aC, 34)
	a = m.M
	b = m.StepsLeft
	if du != 0 {
		goto es
	}
et:
	m.StepsLeft = b - 1
	Fn1062(m, ak)
	a = m.M
	b = m.StepsLeft
	goto l
eu:
	dd = 0
	if s&-17179869184 == -532575944704 {
		al = dd
		goto m
	}
	if uint64(s) <= 18446743528248705023 {
		goto ev
	}
	if bA == -485331304448 {
		am = s
		goto t
	}
	dB = *(*int64)(unsafe.Add(a, uint32(bt)))
	dC = dB & -4294967296
	if dC != -493921239040 {
		goto ew
	}
ex:
	lC = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(dB))+4))
	g6 = base.B2i32(lC != 0)
ey:
	if g6 == 0 {
		al = dd
		goto m
	}
	m4 = *(*int64)(unsafe.Add(a, uint32(d)+24))
	am = m4
	goto t
d4:
	if bA != -515396075520 {
		goto eu
	}
	if base.I32_wrap_i64(s) != 0 {
		am = s
		goto t
	}
	al = 0
	goto m
ev:
	hX = base.F64_reinterpret_i64(s)
	hY = float64(0)
	if base.F64_gt(hX, hY)|base.F64_lt(hX, hY) != 0 {
		am = s
		goto t
	}
	al = dd
	goto m
ez:
	de = base.I32_wrap_i64(dB)
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(df)+4)))
	if lu&48 != 0 {
		dg = df
		goto ak
	}
	lv = *(*int32)(unsafe.Add(a, uint32(de)+8))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+4))
	if lw != 25437567 {
		dg = df
		goto ak
	}
	m.StepsLeft = b - 1
	lx = Fn5119(m, de)
	a = m.M
	b = m.StepsLeft
	ly = *(*int32)(unsafe.Add(a, uint32(lx)))
	dg = ly
ak:
	lz = *(*int32)(unsafe.Add(a, uint32(dg)))
	lA = *(*int32)(unsafe.Add(a, uint32(lz)))
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(lA)+4)))
	g6 = base.B2i32(lB&64 == 0)
	goto ey
ew:
	if dC == -489626271744 {
		goto ex
	}
	if dC == -498216206336 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8616190
	base.Wasm_trap_unreachable()
	for {
	}
d6:
	aB = base.I32_wrap_i64(am)
	goto ea
eA:
	lW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	lX = *(*int32)(unsafe.Add(a, uint32(lW)+uint32(_consts[3])))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+1300))
	y = lY
	goto e
eB:
	lU = *(*int32)(unsafe.Add(a, uint32(f)))
	lV = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(lU))) = lV
	y = 0
	goto e
d7:
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = dD
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 52
	lE = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = lE
	m.StepsLeft = b - 1
	lF = Fn6869(m, l0, 3, f+8)
	a = m.M
	b = m.StepsLeft
	if lF == 0 {
		goto eB
	}
	m5 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	lG = *(*int32)(unsafe.Add(a, uint32(f)))
	lH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(lG))) = lH
	G = m5
	goto d8
eC:
	if uint64(G) <= 18446743528248705023 {
		goto eD
	}
	if R <= -493921239041 {
		goto eE
	}
	if R != -493921239040 {
		goto eF
	}
	*(*uint32)(unsafe.Add(a, uint32(f)+8)) = uint32(G)
	*(*int32)(unsafe.Add(a, uint32(f))) = l0 + 32
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = f
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = lN
	m.StepsLeft = b - 1
	lO = Fn5390(m, l0, f+8, 10)
	a = m.M
	b = m.StepsLeft
	lP = *(*int32)(unsafe.Add(a, uint32(f)))
	lQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	*(*int32)(unsafe.Add(a, uint32(lP))) = lQ
	y = lO
	goto e
d9:
	if R != -489626271744 {
		goto eC
	}
	y = base.I32_wrap_i64(G)
	goto e
eD:
	m.StepsLeft = b - 1
	lJ = Fn1790(m, l0, base.F64_reinterpret_i64(G), 10)
	a = m.M
	b = m.StepsLeft
	y = lJ
	goto e
al:
	lR = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[3])))
	lT = *(*int32)(unsafe.Add(a, uint32(lS)+2112))
	y = lT
	goto e
eE:
	if R == -532575944704 {
		goto eA
	}
	if R != -515396075520 {
		goto al
	}
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	lL = *(*int32)(unsafe.Add(a, uint32(lK)+uint32(_consts[3])))
	if base.I32_wrap_i64(G) != 0 {
		goto eG
	}
	g7 = 544
eH:
	lM = *(*int32)(unsafe.Add(a, uint32(lL+g7)))
	y = lM
	goto e
eG:
	g7 = 1876
	goto eH
eF:
	if R != -485331304448 {
		goto al
	}
	g8 = 0
	m.StepsLeft = b - 1
	Fn1069(m, l0, 634, g8)
	a = m.M
	b = m.StepsLeft
	y = g8
	goto e
eb:
	m.StepsLeft = b - 1
	g9 = Fn5955(m, aB, l0)
	a = m.M
	b = m.StepsLeft
	if g9 == 0 {
		goto l
	}
	aC = g9
	goto ec
ee:
	if aD == 0 {
		goto H
	}
	l5 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if dh&64 != 0 {
		goto eI
	}
	hc = l5
eJ:
	hd = aD
	di = hb
	dj = hc
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	l6 = int32(*(*uint16)(unsafe.Add(a, uint32(dj))))
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(di))))
	if l6 != l7 {
		goto ai
	}
	he = 1
	hf = hd - he
	if hf != 0 {
		hd = hf
		di = di + he
		dj = dj + 2
		goto eK
	}
	goto H
eI:
	hc = bu
	goto eJ
ef:
	hg = bu
	goto eg
ei:
	dn = 1
	hk = hh - dn
	if hk != 0 {
		dl = dl + dn
		dm = dm + dn
		hh = hk
		goto eh
	}
	do = dk
	goto aj
ej:
	m.StepsLeft = b - 1
	hm = Fn5955(m, dp, l0)
	a = m.M
	b = m.StepsLeft
	if hm == 0 {
		goto l
	}
	aF = hm
	goto ek
el:
	m.StepsLeft = b - 1
	dr = Fn5955(m, aF, l0)
	a = m.M
	b = m.StepsLeft
	if dr == 0 {
		ak = dq
		goto I
	}
	mb = *(*int32)(unsafe.Add(a, uint32(dr)))
	Q = dr
	bv = mb
	goto em
en:
	mc = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if bv&64 != 0 {
		goto eL
	}
	ds = mc
eM:
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = ds
	md = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = ds + md<<1
	m.StepsLeft = b - 1
	Fn6423(m, P+12, l0, P+4)
	a = m.M
	b = m.StepsLeft
	me = *(*int32)(unsafe.Add(a, uint32(P)+12))
	ak = me
	goto I
eL:
	ds = Q + 8
	goto eM
eo:
	mf = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dt = 0
	m.StepsLeft = b - 1
	hr = Fn5610(m, mf, dt, hp, dt, l0)
	a = m.M
	b = m.StepsLeft
	if hr == dt {
		ak = dq
		goto I
	}
	mg = *(*int32)(unsafe.Add(a, uint32(Q)))
	bx = hr
	hs = mg
	goto ep
eq:
	mh = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if hs&64 != 0 {
		goto eN
	}
	ht = mh
eO:
	base.MemoryCopy(m, bx, ht, bw)
	goto er
eN:
	ht = Q + 8
	goto eO
es:
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = du
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	m.StepsLeft = b - 1
	Fn11038(m, l0, 540, d, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, du)
	a = m.M
	b = m.StepsLeft
	goto et
y:
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = bz
	mu = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	mv = *(*int32)(unsafe.Add(a, uint32(mu)+uint32(_consts[3])))
	mw = m.G0
	z = mw - 32
	m.G0 = z
	*(*int32)(unsafe.Add(a, uint32(z)+24)) = 25531944
	*(*int32)(unsafe.Add(a, uint32(z)+20)) = 5
	m6 = *(*int64)(unsafe.Add(a, uint32(z)+20))
	*(*int64)(unsafe.Add(a, uint32(z)+8)) = m6
	m.StepsLeft = b - 1
	hz = Fn7685(m, l0, i, mv+1676, z+8, 540, z+28)
	a = m.M
	b = m.StepsLeft
	if hz != 0 {
		goto eP
	}
eQ:
	m.G0 = z + 32
	my = *(*int32)(unsafe.Add(a, uint32(c)+76))
	mz = *(*int32)(unsafe.Add(a, uint32(c)+80))
	*(*int32)(unsafe.Add(a, uint32(my))) = mz
	mA = *(*int32)(unsafe.Add(a, uint32(c)+88))
	mB = *(*int32)(unsafe.Add(a, uint32(c)+92))
	*(*int32)(unsafe.Add(a, uint32(mA))) = mB
	if hz == 0 {
		F = dc
		goto f
	}
	m7 = int64(*(*int8)(unsafe.Add(a, uint32(c)+166)))
	m8 = int64(*(*int8)(unsafe.Add(a, uint32(c)+165)))
	hS = 5
	m9 = int64(*(*uint8)(unsafe.Add(a, uint32(c)+164)))
	na = int64(*(*int32)(unsafe.Add(a, uint32(c)+148)))
	nb = int64(*(*int32)(unsafe.Add(a, uint32(c)+152)))
	nc = int64(*(*int32)(unsafe.Add(a, uint32(c)+156)))
	nd = int64(*(*int32)(unsafe.Add(a, uint32(c)+160)))
	ne = int64(*(*uint8)(unsafe.Add(a, uint32(c)+167)))
	nf = int64(*(*uint8)(unsafe.Add(a, uint32(c)+168)))
	ng = int64(*(*int8)(unsafe.Add(a, uint32(c)+172)))
	nh = int64(*(*int8)(unsafe.Add(a, uint32(c)+173)))
	ni = int64(*(*uint32)(unsafe.Add(a, uint32(c)+176)))
	nj = int64(*(*uint32)(unsafe.Add(a, uint32(c)+180)))
	dE = (m7+65471|(m8<<(uint(hS)%64)+63456|(m9<<10+64512)))<<7&8388480 | (na | nb<<2 | nc<<4 | nd<<(uint(hS)%64) | ne<<31 | nf<<23 | ng<<39) | nh<<41 | ni<<42 | nj<<44
	goto aB
ce:
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	if ms != 0 {
		goto eR
	}
	hw = 3
eS:
	bz = hw
	goto y
eR:
	hw = 1
	goto eS
N:
	bz = hy
	goto y
cf:
	hy = 2
	goto N
ch:
	mt = *(*int32)(unsafe.Add(a, uint32(c+100)))
	bz = mt
	goto y
cg:
	bz = 1
	goto y
eP:
	hA = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if uint32(hA) <= 4 {
		goto eT
	}
	hB = 0
eU:
	*(*int32)(unsafe.Add(a, uint32(c+180))) = hB
	goto eQ
eT:
	mx = *(*int32)(unsafe.Add(a, uint32(hA<<2)+uint32(_consts[26])))
	hB = mx
	goto eU
aG:
	k = 25531804
	goto a
aF:
	k = 25531802
	goto a
eV:
	k = 25531798
	goto a
eW:
	k = 25531794
	goto a
eX:
	k = 25531790
	goto a
eY:
	k = 25531788
	goto a
eZ:
	k = 25531786
	goto a
e0:
	k = 25531784
	goto a
e1:
	k = 25531782
	goto a
e2:
	k = 25531780
	goto a
e3:
	k = 25531778
	goto a
aC:
	switch o - 1 {
	case 0:
		k = 25531776
		goto a
	case 1:
		goto e3
	default:
		goto u
	case 4:
		goto e2
	case 9:
		goto e1
	case 19:
		goto e0
	case 24:
		goto eZ
	case 49:
		goto eY
	}
aD:
	if uint32(o) <= 249 {
		goto e4
	}
	if o == 250 {
		goto eW
	}
	if o != 500 {
		goto u
	}
	k = 25531796
	goto a
e4:
	if o == 100 {
		goto eX
	}
	if o != 200 {
		goto u
	}
	k = 25531792
	goto a
aE:
	if o == 1000 {
		goto eV
	}
	if o != 2000 {
		goto u
	}
	k = 25531800
	goto a
aH:
	hV = 9221120237041090560
	goto aI
aJ:
	hW = 9221120237041090560
	goto aK
}
func Fn8865(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var I, nM, c, bE, nN, dB, dC, nO, nP, dD, cg, nQ, ho, dE, hp, dF int32
	var nR, hq, hr, hs, nS, dG, dH, nT, nU, ht, hu, nV, ch, nW, nX, hv int32
	var hw, bF, nY, dI, nZ, hx, hy, dJ, n0, dK, hz, w, n1, aG, hA, n2 int32
	var a3, dL, ci, a4, dM, dN, dO, n3, n4, hB, hC, dP, dQ, dR, n5, n6 int32
	var hD, hE, dS, dT, hF, hG, n7, n8, n9, x, oa, aH, hH, hI, ob, a5 int32
	var dU, cj, a6, dV, dW, dX, oc, od, hJ, hK, dY, dZ, d0, oe, of, hL int32
	var hM, d1, d2, hN, hO, og, oh, hP, a7, oi, h, ck, d3, n, oj, S int32
	var ok, d4, hQ, hR, hS, ol, om, on, oo, op, oq, or, os, ot, ou, ov int32
	var ow, ox, cl, oy, ay, d5, oz, aI, oA, cm, bG, hT, oB, cn, hU, oC int32
	var oD, hV, oE, hW, hX, d6, co, oF, hY, hZ, h0, h1, h2, cp, cq, h3 int32
	var cr, oG, h4, cs, oH, h5, d7, h6, oI, oJ, h7, h8, h9, oK, ct, cu int32
	var oL, oM, ia, oN, ib, ic, oO, oP, oQ, J, aU, cv, d8, T, oR, id int32
	var ie, oS, U, d9, bH, ig, oT, ih, oU, oV, ea, oW, oX, oY, oZ, o0 int32
	var ii, ij, o1, o2, o3, o4, ik, o5, o6, o7, il, cw, o8, o9, pa, eb int32
	var im, pb, az, a8, K, a9, ec, V, pc, in, io, pd, W, ed, bI, ip int32
	var pe, iq, pf, pg, ee, ph, pi, pj, pk, pl, ir, is, pm, pn, po, pp int32
	var it, pq, pr, bJ, ps, iu, pt, ef, eg, eh, iv, iw, ix, ei, iy, ej int32
	var pu, y, aJ, iz, iA, pv, ba, ek, cx, bb, el, em, en, pw, px, iB int32
	var iC, eo, ep, eq, py, pz, iD, iE, er, es, iF, iG, pA, pB, iH, cy int32
	var pC, iI, et, iJ, cz, iK, iL, pD, pE, pF, iM, pG, pH, pI, bK, pJ int32
	var i, eu, ev, o, pK, X, pL, ew, iN, iO, iP, pM, pN, pO, pP, pQ int32
	var pR, pS, pT, pU, pV, pW, pX, pY, cA, pZ, aA, ex, p0, aK, p1, cB int32
	var bL, iQ, p2, cC, iR, p3, p4, iS, p5, iT, iU, ey, cD, p6, iV, iW int32
	var iX, iY, iZ, cE, cF, i0, cG, p7, i1, cH, p8, i2, ez, i3, p9, qa int32
	var i4, i5, i6, qb, cI, cJ, qc, qd, i7, qe, i8, i9, qf, qg, qh, L int32
	var aV, cK, eA, Y, qi, ja, jb, qj, Z, eB, bM, jc, qk, jd, ql, qm int32
	var eC, qn, qo, qp, qq, qr, je, jf, qs, qt, qu, qv, jg, qw, qx, bN int32
	var qy, qz, qA, eD, jh, qB, aB, bc, N, bd, eE, aa, qC, ji, jj, qD int32
	var ab, eF, bO, jk, qE, jl, qF, qG, eG, qH, qI, qJ, qK, qL, jm, jn int32
	var qM, qN, qO, qP, jo, qQ, qR, bP, qS, jp, qT, eH, eI, eJ, jq, jr int32
	var js, eK, jt, eL, qU, z, aL, ju, jv, qV, be, eM, cL, bf, eN, eO int32
	var eP, qW, qX, jw, jx, eQ, eR, eS, qY, qZ, jy, jz, eT, eU, jA, jB int32
	var q0, q1, jC, cM, q2, jD, eV, jE, cN, jF, jG, q3, q4, q5, jH, q6 int32
	var q7, q8, q9, A, ra, aM, jI, jJ, rb, bg, eW, cO, bh, eX, eY, eZ int32
	var rc, rd, jK, jL, e0, e1, e2, re, rf, jM, jN, e3, e4, jO, jP, rg int32
	var rh, ri, B, rj, aN, jQ, jR, rk, bi, e5, cP, bj, e6, e7, e8, rl int32
	var rm, jS, jT, e9, fa, fb, rn, ro, jU, jV, fc, fd, jW, jX, rp, rq int32
	var cQ, rr, j, fe, aW, k, rs, ac, rt, ff, jY, jZ, j0, ru, rv, rw int32
	var rx, ry, rz, rA, rB, rC, rD, rE, rF, rG, j1, j2, rH, ad, rI, fg int32
	var j3, j4, j5, rJ, rK, rL, rM, rN, rO, rP, rQ, rR, rS, rT, rU, rV int32
	var rW, fh, rX, O, bQ, bk, fi, ae, rY, fj, bR, j6, rZ, j7, r0, r1 int32
	var fk, r2, r3, r4, r5, r6, j8, j9, r7, r8, r9, sa, ka, sb, sc, cR int32
	var cS, kb, sd, se, kc, sf, kd, ke, sg, sh, si, sj, bl, cT, sk, aC int32
	var fl, sl, aX, sm, cU, bS, kf, sn, cV, kg, so, sp, kh, sq, ki, kj int32
	var fm, cW, sr, kk, kl, km, kn, ko, cX, cY, kp, cZ, ss, kq, c0, st int32
	var kr, fn, ks, su, sv, kt, ku, kv, sw, c1, c2, sx, sy, kw, sz, kx int32
	var ky, sA, sB, kz, fo, kA, fp, fq, fr, c3, kB, fs, ft, sC, C, sD int32
	var fu, kC, fv, fw, fx, c4, kD, fy, fz, sE, aD, kE, kF, sF, sG, sH int32
	var bT, sI, c5, sJ, sK, sL, fA, fB, fC, kG, kH, kI, fD, kJ, fE, fF int32
	var sM, P, c6, bm, fG, af, sN, kK, kL, sO, ag, fH, bU, kM, sP, kN int32
	var sQ, sR, fI, sS, sT, sU, sV, sW, kO, kP, sX, sY, sZ, s0, kQ, s1 int32
	var s2, s3, kR, s4, kS, s5, kT, s6, kU, D, s7, aO, kV, kW, s8, bn int32
	var fJ, c7, bo, fK, fL, fM, s9, ta, kX, kY, fN, fO, fP, tb, tc, kZ int32
	var k0, fQ, fR, k1, k2, td, te, tf, k3, c8, tg, k4, fS, k5, c9, k6 int32
	var k7, th, ti, k8, tj, tk, da, tl, tm, fT, k9, tn, fU, fV, fW, la int32
	var lb, lc, fX, ld, fY, le, fZ, Q, aY, db, aP, f0, ah, to, lf, lg int32
	var tp, ai, f1, bV, lh, tq, li, tr, ts, f2, tt, tu, tv, tw, tx, lj int32
	var lk, ty, tz, tA, tB, ll, tC, tD, tE, E, tF, aQ, lm, tG, bp, f3 int32
	var dc, bq, f4, f5, f6, tH, tI, ln, lo, f7, f8, f9, tJ, tK, lp, lq int32
	var ga, gb, lr, ls, tL, tM, tN, F, tO, aR, lt, lu, tP, br, gc, dd int32
	var bs, gd, ge, gf, tQ, tR, lv, lw, gg, gh, gi, tS, tT, lx, ly, gj int32
	var gk, lz, lA, tU, tV, de, tW, p, gl, aZ, l, tX, aj, tY, gm, lB int32
	var lC, lD, tZ, t0, t1, t2, t3, t4, t5, t6, t7, t8, t9, ua, ub, lE int32
	var lF, uc, ak, ud, gn, lG, lH, lI, ue, uf, ug, uh, ui, uj, uk, ul int32
	var um, un, uo, up, uq, ur, gp, us, R, bW, bt, gq, al, ut, gr, bX int32
	var lJ, uu, lK, uv, uw, gs, ux, uy, uz, uA, uB, lL, lM, uC, uD, uE int32
	var uF, lN, uG, uH, df, dg, lO, uI, uJ, lP, uK, lQ, lR, uL, uM, uN int32
	var uO, bu, dh, uP, aE, gt, uQ, a0, uR, di, bY, lS, uS, dj, lT, uT int32
	var uU, lU, uV, lV, lW, gu, dk, uW, lX, lY, lZ, l5, l6, dl, dm, l7 int32
	var dn, uX, l8, do, uY, l9, gv, ma, uZ, u0, mb, mc, md, u1, dp, dq int32
	var u2, u3, me, u4, mf, mg, u5, u6, gw, G, u7, aS, mh, u8, bv, gx int32
	var dr, bw, gy, gz, gA, u9, va, mi, mj, gB, gC, gD, vb, vc, mk, ml int32
	var gE, gF, mm, mn, vd, ve, vf, mo, ds, vg, mp, gG, mq, dt, mr, ms int32
	var vh, vi, gH, vj, vk, bZ, vl, H, vm, aT, mt, mu, vn, bx, gI, du int32
	var by, gJ, gK, gL, vo, vp, mv, mw, gM, gN, gO, vq, vr, mx, my, gP int32
	var gQ, mz, mA, vs, vt, vu, s, b0, bz, b1, gR, am, vv, gS, b2, mB int32
	var vw, mC, vx, vy, gT, vz, vA, vB, gU, vC, mD, mE, vD, vE, vF, vG int32
	var mF, vH, vI, d, vJ, b3, t, gV, an, vK, mG, mH, vL, ao, gW, b4 int32
	var mI, vM, mJ, vN, vO, gX, vP, vQ, vR, gY, vS, mK, mL, vT, vU, vV int32
	var vW, mM, vX, vY, e, b5, bA, gZ, ap, vZ, g0, b6, mN, v0, mO, v1 int32
	var v2, g1, v3, v4, v5, g2, v6, mP, mQ, v7, v8, v9, wa, mR, wb, wc int32
	var q, a1, dv, g3, aq, wd, mS, mT, we, ar, g4, b7, mU, wf, mV, wg int32
	var wh, g5, wi, wj, wk, wl, wm, mW, mX, wn, wo, wp, wq, mY, wr, ws int32
	var u, b8, bB, b9, g6, as, wt, g7, ca, mZ, wu, m0, wv, ww, g8, wx int32
	var wy, wz, g9, wA, m1, m2, wB, wC, wD, wE, m3, wF, wG, f, wH, cb int32
	var v, ha, at, wI, m4, m5, wJ, au, hb, cc, m6, wK, m7, wL, wM, hc int32
	var wN, wO, wP, hd, wQ, m8, m9, wR, wS, wT, wU, na, wV, wW, g, cd int32
	var bC, he, av, wX, hf, ce, nb, wY, nc, wZ, w0, hg, w1, w2, w3, hh int32
	var w4, nd, ne, w5, w6, w7, w8, nf, w9, xa, r, a2, dw, hi, aw, xb int32
	var ng, nh, xc, ax, hj, cf, ni, xd, nj, xe, xf, hk, xg, xh, xi, xj int32
	var xk, nk, nl, xl, xm, xn, xo, nm, xp, xq, nn, dx, xr, no, hl, np int32
	var dy, nq, nr, xs, xt, ns, dz, xu, nt, hm, nu, dA, nv, nw, xv, xw int32
	var xx, nx, aF, ny, xy, xz, nz, nA, nB, nC, bD, xA, nD, xB, nE, hn int32
	var xC, nF, xD, nG, xE, nH, xF, nI, xG, nJ, xH, nK, xI, nL int32
	var xJ, xK, xL, xM int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = os, ow, oW, oZ, ph, pk, pT, pX, qn, qq, qH, qK, rB, rF, rQ, rU
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = r2, r5, sS, sV, tt, tw, t6, ua, ul, up, ux, uA, vz, vP, v3, wi
	_, _, _, _, _, _, _ = wl, wx, wN, w1, xg, xj, xz
	I = 0
	nM = m.G0
	c = nM - 784
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = I
	bE = 40
	*(*int32)(unsafe.Add(a, uint32(c)+716)) = bE
	*(*uint16)(unsafe.Add(a, uint32(c)+720)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(c)+712)) = c + 721
	*(*int32)(unsafe.Add(a, uint32(c)+708)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+656)) = c + 665
	*(*uint16)(unsafe.Add(a, uint32(c)+664)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+604)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+600)) = c + 609
	*(*uint16)(unsafe.Add(a, uint32(c)+608)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+548)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+544)) = c + 553
	*(*uint16)(unsafe.Add(a, uint32(c)+552)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = I
	*(*int32)(unsafe.Add(a, uint32(c)+492)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+488)) = c + 497
	*(*uint16)(unsafe.Add(a, uint32(c)+496)) = uint16(I)
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = I
	nN = *(*int32)(unsafe.Add(a, uint32(l4)))
	if I < nN {
		goto I
	}
	dB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = dB
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+212)) = uint16(dB)
	dC = c + 213
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = dC
	if l2 == dB {
		goto J
	}
	nO = int32(*(*uint8)(unsafe.Add(a, uint32(l2))))
	if nO == 0 {
		goto J
	}
	m.StepsLeft = b - 1
	nP = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	dD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = dD
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 40
	cg = c + 157
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = cg
	*(*uint16)(unsafe.Add(a, uint32(c)+156)) = uint16(dD)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 148
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = nP
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = l2
	xJ = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = xJ
	m.StepsLeft = b - 1
	Fn8629(m, l3, c+24, c+36, c+260)
	a = m.M
	b = m.StepsLeft
	nQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	if nQ == dD {
		goto an
	}
	ho = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if ho == 25542640 {
		goto an
	}
	m.StepsLeft = b - 1
	Fn1062(m, ho)
	a = m.M
	b = m.StepsLeft
an:
	dE = *(*int32)(unsafe.Add(a, uint32(c)+152))
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = dE
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	*(*uint8)(unsafe.Add(a, uint32(c)+212)) = uint8(hp)
	dF = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if cg != dF {
		goto cy
	}
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = dC
	if dE != 0 {
		goto cz
	}
cA:
	hr = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = hr
	hs = 0
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = hs
	if hp == hs {
		dG = hr
		goto ao
	}
	m.StepsLeft = b - 1
	Fn1062(m, dF)
	a = m.M
	b = m.StepsLeft
	nS = *(*int32)(unsafe.Add(a, uint32(c)+256))
	dG = nS
ao:
	if dG != 7 {
		goto J
	}
	dH = *(*int32)(unsafe.Add(a, uint32(c)+204))
	nT = *(*int32)(unsafe.Add(a, uint32(dH)))
	nU = *(*int32)(unsafe.Add(a, uint32(dH+3)))
	if nT^1634100580|(nU^1953264993) != 0 {
		goto J
	}
	ht = 0
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = ht
	*(*uint8)(unsafe.Add(a, uint32(dH))) = uint8(ht)
J:
	if l3 != 0 {
		bF = l3
		goto K
	}
	hu = *(*int32)(unsafe.Add(a, _consts[27]))
	if hu == 0 {
		goto cB
	}
	ch = hu
cC:
	nW = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+4)))
	switch nW {
	case 0:
		bF = 8637602
		goto K
	case 1:
		goto cD
	case 2:
		goto cE
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+552)))
	if xF == 0 {
		goto ap
	}
	nI = *(*int32)(unsafe.Add(a, uint32(c)+544))
	if nI == 25542640 {
		goto ap
	}
	m.StepsLeft = b - 1
	Fn1062(m, nI)
	a = m.M
	b = m.StepsLeft
ap:
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+608)))
	if xG == 0 {
		goto aq
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if nJ == 25542640 {
		goto aq
	}
	m.StepsLeft = b - 1
	Fn1062(m, nJ)
	a = m.M
	b = m.StepsLeft
aq:
	xH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+664)))
	if xH == 0 {
		goto ar
	}
	nK = *(*int32)(unsafe.Add(a, uint32(c)+656))
	if nK == 25542640 {
		goto ar
	}
	m.StepsLeft = b - 1
	Fn1062(m, nK)
	a = m.M
	b = m.StepsLeft
ar:
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+720)))
	if xI == 0 {
		goto as
	}
	nL = *(*int32)(unsafe.Add(a, uint32(c)+712))
	if nL == 25542640 {
		goto as
	}
	m.StepsLeft = b - 1
	Fn1062(m, nL)
	a = m.M
	b = m.StepsLeft
as:
	m.G0 = c + 784
	m.StepsLeft = b
	return
cy:
	nR = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(nR)
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = cg
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = dF
	hq = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = hq
	dG = hq
	goto ao
cz:
	base.MemoryCopy(m, dC, cg, dE)
	goto cA
K:
	m.StepsLeft = b - 1
	nY = Fn1018(m, bF)
	a = m.M
	b = m.StepsLeft
	dI = 0
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = dI
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 40
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = c + 157
	*(*uint16)(unsafe.Add(a, uint32(c)+156)) = uint16(dI)
	nZ = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if dI < nZ {
		goto cF
	}
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = c + 148
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = nY
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = bF
	xK = *(*int64)(unsafe.Add(a, uint32(c)+92))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = xK
	dJ = c + 260
	m.StepsLeft = b - 1
	Fn8640(m, c+16, c+36, 2, dJ)
	a = m.M
	b = m.StepsLeft
	n0 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	dK = 0
	hz = 112
	base.MemoryFill(m, c+376, dK, hz)
	base.MemoryFill(m, c+264, dK, hz)
	if dK < n0 {
		goto C
	}
	w = c + 544
	n1 = *(*int32)(unsafe.Add(a, uint32(c)+200))
	aG = n1 + 1
	hA = 0
	n2 = *(*int32)(unsafe.Add(a, uint32(dJ)))
	if hA < n2 {
		dS = hA
		goto Q
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if aG <= a3 {
		dS = 1
		goto Q
	}
	dL = *(*int32)(unsafe.Add(a, uint32(w)+52))
	ci = dL + 1
	a4 = aG + a3
	if base.B2i32(a4 <= aG)|base.B2i32(a4 <= 0) != 0 {
		goto at
	}
	m.StepsLeft = b - 1
	dM = Fn1061(m, a4)
	a = m.M
	b = m.StepsLeft
	if dM == 0 {
		goto at
	}
	if dL < 0 {
		goto au
	}
	if ci < a3 {
		goto cG
	}
	dN = a3
cH:
	if dN < a4 {
		goto cI
	}
	dO = a4
cJ:
	if dO == 0 {
		goto au
	}
	n3 = *(*int32)(unsafe.Add(a, uint32(w)))
	base.MemoryCopy(m, dM, n3, dO)
au:
	n4 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if n4 == 0 {
		goto av
	}
	hB = *(*int32)(unsafe.Add(a, uint32(w)))
	if hB == 25542640 {
		goto av
	}
	m.StepsLeft = b - 1
	Fn1062(m, hB)
	a = m.M
	b = m.StepsLeft
av:
	hC = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(hC)
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = a4
	*(*int32)(unsafe.Add(a, uint32(w))) = dM
	dT = hC
aw:
	if dT == 0 {
		goto ax
	}
	hF = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = hF
	hG = hF + 1
	if hG == 0 {
		goto ax
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(c)+544))
	n8 = *(*int32)(unsafe.Add(a, uint32(c)+148))
	base.MemoryCopy(m, n7, n8, hG)
ax:
	n9 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if 0 < n9 {
		goto C
	}
	x = c + 600
	oa = *(*int32)(unsafe.Add(a, uint32(c)+200))
	aH = oa + 1
	hH = 0
	hI = c + 260
	ob = *(*int32)(unsafe.Add(a, uint32(hI)))
	if hH < ob {
		d1 = hH
		goto R
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if aH <= a5 {
		d1 = 1
		goto R
	}
	dU = *(*int32)(unsafe.Add(a, uint32(x)+52))
	cj = dU + 1
	a6 = aH + a5
	if base.B2i32(a6 <= aH)|base.B2i32(a6 <= 0) != 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	dV = Fn1061(m, a6)
	a = m.M
	b = m.StepsLeft
	if dV == 0 {
		goto ay
	}
	if dU < 0 {
		goto az
	}
	if cj < a5 {
		goto cK
	}
	dW = a5
cL:
	if dW < a6 {
		goto cM
	}
	dX = a6
cN:
	if dX == 0 {
		goto az
	}
	oc = *(*int32)(unsafe.Add(a, uint32(x)))
	base.MemoryCopy(m, dV, oc, dX)
az:
	od = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if od == 0 {
		goto aA
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(x)))
	if hJ == 25542640 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn1062(m, hJ)
	a = m.M
	b = m.StepsLeft
aA:
	hK = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(hK)
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = a6
	*(*int32)(unsafe.Add(a, uint32(x))) = dV
	d2 = hK
aB:
	if d2 == 0 {
		goto C
	}
	hN = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = hN
	hO = hN + 1
	if hO == 0 {
		goto C
	}
	og = *(*int32)(unsafe.Add(a, uint32(c)+600))
	oh = *(*int32)(unsafe.Add(a, uint32(c)+148))
	base.MemoryCopy(m, og, oh, hO)
C:
	hP = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if 0 < hP {
		hn = hP
		goto aC
	}
	a7 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = a7
	oi = *(*int32)(unsafe.Add(a, uint32(c)+544))
	m.StepsLeft = b - 1
	h = Fn8848(m, a7, a7, oi, a7, c+260)
	a = m.M
	b = m.StepsLeft
	ck = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if base.B2i32(ck&-2 == -128)&a7 == a7 {
		goto cO
	}
	o7 = 0
	*(*uint8)(unsafe.Add(a, 0)) = uint8(o7)
m:
	il = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = il
	if h != 0 {
		goto cP
	}
cQ:
	bJ = *(*int32)(unsafe.Add(a, uint32(c)+652))
	ps = *(*int32)(unsafe.Add(a, uint32(c)+596))
	if bJ == ps {
		goto cR
	}
cS:
	pu = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if 0 < pu {
		goto L
	}
	y = c + 544
	aJ = bJ + 1
	iz = 0
	iA = c + 260
	pv = *(*int32)(unsafe.Add(a, uint32(iA)))
	if iz < pv {
		er = iz
		goto S
	}
	ba = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if aJ <= ba {
		er = 1
		goto S
	}
	ek = *(*int32)(unsafe.Add(a, uint32(y)+52))
	cx = ek + 1
	bb = aJ + ba
	if base.B2i32(bb <= aJ)|base.B2i32(bb <= 0) != 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	el = Fn1061(m, bb)
	a = m.M
	b = m.StepsLeft
	if el == 0 {
		goto aD
	}
	if ek < 0 {
		goto aE
	}
	if cx < ba {
		goto cT
	}
	em = ba
cU:
	if em < bb {
		goto cV
	}
	en = bb
cW:
	if en == 0 {
		goto aE
	}
	pw = *(*int32)(unsafe.Add(a, uint32(y)))
	base.MemoryCopy(m, el, pw, en)
aE:
	px = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if px == 0 {
		goto aF
	}
	iB = *(*int32)(unsafe.Add(a, uint32(y)))
	if iB == 25542640 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn1062(m, iB)
	a = m.M
	b = m.StepsLeft
aF:
	iC = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(iC)
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = bb
	*(*int32)(unsafe.Add(a, uint32(y))) = el
	es = iC
aG:
	if es == 0 {
		goto L
	}
	iF = *(*int32)(unsafe.Add(a, uint32(c)+652))
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = iF
	iG = iF + 1
	if iG == 0 {
		goto L
	}
	pA = *(*int32)(unsafe.Add(a, uint32(c)+544))
	pB = *(*int32)(unsafe.Add(a, uint32(c)+600))
	base.MemoryCopy(m, pA, pB, iG)
L:
	if h == 0 {
		goto T
	}
	iH = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if iH != 0 {
		goto cX
	}
cY:
	et = *(*int32)(unsafe.Add(a, uint32(h)+8))
	iJ = 0
	if base.B2i32(et == iJ)|base.B2i32(et == 25542640) == iJ {
		goto cZ
	}
c0:
	cz = *(*int32)(unsafe.Add(a, uint32(h)+16))
	iK = 0
	if base.B2i32(cz == 25542640)|base.B2i32(cz == iK)|base.B2i32(cz == h+20) == iK {
		goto c1
	}
c2:
	iL = 0
	*(*int32)(unsafe.Add(a, uint32(h)+84)) = iL
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = iL
	pD = *(*int32)(unsafe.Add(a, uint32(h)+96))
	if base.B2i32(h == 25542640)|base.B2i32(pD != 19700503) != 0 {
		goto T
	}
	pE = *(*int32)(unsafe.Add(a, uint32(h)+100))
	if pE != 19641227 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
T:
	pF = *(*int32)(unsafe.Add(a, uint32(c)+764))
	if pF != 0 {
		goto n
	}
	iM = *(*int32)(unsafe.Add(a, uint32(c)+652))
	if iM == 0 {
		goto n
	}
	if iM == 4 {
		goto c3
	}
c4:
	pI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < pI {
		goto n
	}
c5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = bK
	pJ = *(*int32)(unsafe.Add(a, uint32(c)+544))
	m.StepsLeft = b - 1
	i = Fn8848(m, bK, bK, pJ, bK, c+260)
	a = m.M
	b = m.StepsLeft
	eu = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if bK < eu {
		goto c6
	}
	if eu != 0 {
		goto u
	}
	ev = c + 376
	o = c + 260
	pK = m.G0
	X = pK - 16
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = l1
	if o == 0 {
		goto v
	}
	pL = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < pL {
		goto v
	}
	if i == 0 {
		goto c7
	}
	ew = *(*int32)(unsafe.Add(a, uint32(i)+88))
	if base.B2i32(ew&-268435456 != 536870912)&base.B2i32(ew&-536870912 != 1073741824) == 0 {
		goto c8
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 17
v:
	m.G0 = X + 16
	pY = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if pY != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	cA = Fn8857(m, ev, 8421925, c+92, o)
	a = m.M
	b = m.StepsLeft
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if 0 < pZ {
		goto u
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aA == 0 {
		goto u
	}
	ex = 0
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = ex
	p0 = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*uint8)(unsafe.Add(a, uint32(p0))) = uint8(ex)
	aK = c + 712
	p1 = *(*int32)(unsafe.Add(a, uint32(o)))
	if ex < p1 {
		goto U
	}
	cB = cA
	bL = aA
c9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bL < 0 {
		goto da
	}
	if bL == 0 {
		goto aH
	}
	p2 = int32(*(*uint16)(unsafe.Add(a, uint32(cB))))
	cC = p2
	iR = bL - 1
db:
	if uint32(cC&65535) <= 127 {
		goto dc
	}
dd:
	*(*int32)(unsafe.Add(a, uint32(o))) = 26
de:
	cI = c + 656
	cJ = c + 544
	if cI == cJ {
		goto M
	}
	qc = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < qc {
		goto M
	}
	qd = *(*int32)(unsafe.Add(a, uint32(cJ)+52))
	i7 = 0
	m.StepsLeft = b - 1
	qe = Fn8438(m, cI, qd+1, i7, o)
	a = m.M
	b = m.StepsLeft
	if qe == i7 {
		goto M
	}
	i8 = *(*int32)(unsafe.Add(a, uint32(cJ)+52))
	*(*int32)(unsafe.Add(a, uint32(cI)+52)) = i8
	i9 = i8 + 1
	if i9 == 0 {
		goto M
	}
	qf = *(*int32)(unsafe.Add(a, uint32(cI)))
	qg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	base.MemoryCopy(m, qf, qg, i9)
M:
	qh = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if qh != 0 {
		goto u
	}
	L = c + 204
	aV = *(*int32)(unsafe.Add(a, uint32(aK)))
	cK = *(*int32)(unsafe.Add(a, uint32(c)+764))
	eA = m.G0
	Y = eA + -64
	m.G0 = Y
	qi = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < qi {
		goto c
	}
	ja = 0
	if aV|base.B2i32(cK == ja) != 0 {
		goto df
	}
	jb = ja
dg:
	if jb == 0 {
		goto dh
	}
	if cK < 0 {
		goto di
	}
	Z = cK
dj:
	if Z <= 0 {
		goto c
	}
	eB = *(*int32)(unsafe.Add(a, uint32(L)))
	bM = *(*int32)(unsafe.Add(a, uint32(L)+52))
	jc = eB + bM
	if jc == aV {
		goto dk
	}
	if base.B2i32(uint32(aV) < uint32(eB))|base.B2i32(uint32(jc) <= uint32(aV)) != 0 {
		goto aI
	}
	qm = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if Z < qm-bM {
		goto aI
	}
	eC = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+60)) = eC
	*(*int32)(unsafe.Add(a, uint32(Y)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(Y)+16)) = uint16(eC)
	*(*int32)(unsafe.Add(a, uint32(Y)+8)) = eA + -47
	m.StepsLeft = b - 1
	qn = Fn8440(m, eA+-56, aV, Z, o)
	a = m.M
	b = m.StepsLeft
	qo = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	qp = *(*int32)(unsafe.Add(a, uint32(Y)+60))
	m.StepsLeft = b - 1
	qq = Fn8440(m, L, qo, qp, o)
	a = m.M
	b = m.StepsLeft
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if qr == eC {
		goto c
	}
	je = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if je == 25542640 {
		goto c
	}
	m.StepsLeft = b - 1
	Fn1062(m, je)
	a = m.M
	b = m.StepsLeft
c:
	m.G0 = Y - -64
u:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 0
	if i != 0 {
		goto dl
	}
dm:
	bP = *(*int32)(unsafe.Add(a, uint32(c)+652))
	qS = *(*int32)(unsafe.Add(a, uint32(c)+596))
	if bP == qS {
		goto dn
	}
do:
	qU = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if 0 < qU {
		goto N
	}
	z = c + 544
	aL = bP + 1
	ju = 0
	jv = c + 260
	qV = *(*int32)(unsafe.Add(a, uint32(jv)))
	if ju < qV {
		eT = ju
		goto V
	}
	be = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if aL <= be {
		eT = 1
		goto V
	}
	eM = *(*int32)(unsafe.Add(a, uint32(z)+52))
	cL = eM + 1
	bf = aL + be
	if base.B2i32(bf <= aL)|base.B2i32(bf <= 0) != 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	eN = Fn1061(m, bf)
	a = m.M
	b = m.StepsLeft
	if eN == 0 {
		goto aJ
	}
	if eM < 0 {
		goto aK
	}
	if cL < be {
		goto dp
	}
	eO = be
dq:
	if eO < bf {
		goto dr
	}
	eP = bf
ds:
	if eP == 0 {
		goto aK
	}
	qW = *(*int32)(unsafe.Add(a, uint32(z)))
	base.MemoryCopy(m, eN, qW, eP)
aK:
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if qX == 0 {
		goto aL
	}
	jw = *(*int32)(unsafe.Add(a, uint32(z)))
	if jw == 25542640 {
		goto aL
	}
	m.StepsLeft = b - 1
	Fn1062(m, jw)
	a = m.M
	b = m.StepsLeft
aL:
	jx = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(jx)
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = bf
	*(*int32)(unsafe.Add(a, uint32(z))) = eN
	eU = jx
aM:
	if eU == 0 {
		goto N
	}
	jA = *(*int32)(unsafe.Add(a, uint32(c)+652))
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = jA
	jB = jA + 1
	if jB == 0 {
		goto N
	}
	q0 = *(*int32)(unsafe.Add(a, uint32(c)+544))
	q1 = *(*int32)(unsafe.Add(a, uint32(c)+600))
	base.MemoryCopy(m, q0, q1, jB)
N:
	if i == 0 {
		goto W
	}
	jC = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if jC != 0 {
		goto dt
	}
du:
	eV = *(*int32)(unsafe.Add(a, uint32(i)+8))
	jE = 0
	if base.B2i32(eV == jE)|base.B2i32(eV == 25542640) == jE {
		goto dv
	}
dw:
	cN = *(*int32)(unsafe.Add(a, uint32(i)+16))
	jF = 0
	if base.B2i32(cN == 25542640)|base.B2i32(cN == jF)|base.B2i32(cN == i+20) == jF {
		goto dx
	}
dy:
	jG = 0
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = jG
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = jG
	q3 = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if base.B2i32(i == 25542640)|base.B2i32(q3 != 19700503) != 0 {
		goto W
	}
	q4 = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if q4 != 19641227 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
W:
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+764))
	if q5 != 0 {
		goto n
	}
	jH = *(*int32)(unsafe.Add(a, uint32(c)+652))
	if jH == 0 {
		goto n
	}
	if jH == 4 {
		goto dz
	}
dA:
	q8 = *(*int32)(unsafe.Add(a, uint32(l4)))
	if q8 <= 0 {
		goto c5
	}
n:
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if 0 < q9 {
		goto D
	}
	A = c + 544
	ra = *(*int32)(unsafe.Add(a, uint32(c)+200))
	aM = ra + 1
	jI = 0
	jJ = c + 260
	rb = *(*int32)(unsafe.Add(a, uint32(jJ)))
	if jI < rb {
		e3 = jI
		goto X
	}
	bg = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if aM <= bg {
		e3 = 1
		goto X
	}
	eW = *(*int32)(unsafe.Add(a, uint32(A)+52))
	cO = eW + 1
	bh = aM + bg
	if base.B2i32(bh <= aM)|base.B2i32(bh <= 0) != 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	eX = Fn1061(m, bh)
	a = m.M
	b = m.StepsLeft
	if eX == 0 {
		goto aN
	}
	if eW < 0 {
		goto aO
	}
	if cO < bg {
		goto dB
	}
	eY = bg
dC:
	if eY < bh {
		goto dD
	}
	eZ = bh
dE:
	if eZ == 0 {
		goto aO
	}
	rc = *(*int32)(unsafe.Add(a, uint32(A)))
	base.MemoryCopy(m, eX, rc, eZ)
aO:
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if rd == 0 {
		goto aP
	}
	jK = *(*int32)(unsafe.Add(a, uint32(A)))
	if jK == 25542640 {
		goto aP
	}
	m.StepsLeft = b - 1
	Fn1062(m, jK)
	a = m.M
	b = m.StepsLeft
aP:
	jL = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(jL)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = bh
	*(*int32)(unsafe.Add(a, uint32(A))) = eX
	e4 = jL
aQ:
	if e4 == 0 {
		goto aR
	}
	jO = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = jO
	jP = jO + 1
	if jP == 0 {
		goto aR
	}
	rg = *(*int32)(unsafe.Add(a, uint32(c)+544))
	rh = *(*int32)(unsafe.Add(a, uint32(c)+148))
	base.MemoryCopy(m, rg, rh, jP)
aR:
	ri = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if 0 < ri {
		goto D
	}
	B = c + 600
	rj = *(*int32)(unsafe.Add(a, uint32(c)+200))
	aN = rj + 1
	jQ = 0
	jR = c + 260
	rk = *(*int32)(unsafe.Add(a, uint32(jR)))
	if jQ < rk {
		fc = jQ
		goto Y
	}
	bi = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if aN <= bi {
		fc = 1
		goto Y
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(B)+52))
	cP = e5 + 1
	bj = aN + bi
	if base.B2i32(bj <= aN)|base.B2i32(bj <= 0) != 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	e6 = Fn1061(m, bj)
	a = m.M
	b = m.StepsLeft
	if e6 == 0 {
		goto aS
	}
	if e5 < 0 {
		goto aT
	}
	if cP < bi {
		goto dF
	}
	e7 = bi
dG:
	if e7 < bj {
		goto dH
	}
	e8 = bj
dI:
	if e8 == 0 {
		goto aT
	}
	rl = *(*int32)(unsafe.Add(a, uint32(B)))
	base.MemoryCopy(m, e6, rl, e8)
aT:
	rm = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if rm == 0 {
		goto aU
	}
	jS = *(*int32)(unsafe.Add(a, uint32(B)))
	if jS == 25542640 {
		goto aU
	}
	m.StepsLeft = b - 1
	Fn1062(m, jS)
	a = m.M
	b = m.StepsLeft
aU:
	jT = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(jT)
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = bj
	*(*int32)(unsafe.Add(a, uint32(B))) = e6
	fd = jT
aV:
	if fd == 0 {
		goto D
	}
	jW = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = jW
	jX = jW + 1
	if jX == 0 {
		goto D
	}
	rp = *(*int32)(unsafe.Add(a, uint32(c)+600))
	rq = *(*int32)(unsafe.Add(a, uint32(c)+148))
	base.MemoryCopy(m, rp, rq, jX)
D:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = 0
	rr = *(*int32)(unsafe.Add(a, uint32(c)+544))
	m.StepsLeft = b - 1
	j = Fn8848(m, cQ, cQ, rr, cQ, c+260)
	a = m.M
	b = m.StepsLeft
	fe = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if cQ < fe {
		goto dJ
	}
	if fe != 0 {
		goto a
	}
	aW = c + 376
	k = c + 260
	rs = m.G0
	ac = rs - 16
	m.G0 = ac
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = l1
	if k == 0 {
		goto w
	}
	rt = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < rt {
		goto w
	}
	if j == 0 {
		goto dK
	}
	ff = *(*int32)(unsafe.Add(a, uint32(j)+88))
	if base.B2i32(ff&-268435456 != 536870912)&base.B2i32(ff&-536870912 != 1073741824) == 0 {
		goto dL
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 17
w:
	m.G0 = ac + 16
	rG = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if rG != 0 {
		goto a
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	j2 = c + 264
	rH = m.G0
	ad = rH - 16
	m.G0 = ad
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = j1
	if k == 0 {
		goto x
	}
	rI = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < rI {
		goto x
	}
	if aW == 0 {
		goto dM
	}
	fg = *(*int32)(unsafe.Add(a, uint32(aW)+88))
	if base.B2i32(fg&-268435456 != 536870912)&base.B2i32(fg&-536870912 != 1073741824) == 0 {
		goto dN
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 17
x:
	m.G0 = ad + 16
	rV = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if rV != 0 {
		goto a
	}
	rW = *(*int32)(unsafe.Add(a, uint32(c)+596))
	if rW == 0 {
		goto dO
	}
	cR = c + 488
	cS = c + 544
	kb = c + 260
	if cR == cS {
		goto E
	}
	sd = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 0 < sd {
		goto E
	}
	se = *(*int32)(unsafe.Add(a, uint32(cS)+52))
	kc = 0
	m.StepsLeft = b - 1
	sf = Fn8438(m, cR, se+1, kc, kb)
	a = m.M
	b = m.StepsLeft
	if sf == kc {
		goto E
	}
	kd = *(*int32)(unsafe.Add(a, uint32(cS)+52))
	*(*int32)(unsafe.Add(a, uint32(cR)+52)) = kd
	ke = kd + 1
	if ke == 0 {
		goto E
	}
	sg = *(*int32)(unsafe.Add(a, uint32(cR)))
	sh = *(*int32)(unsafe.Add(a, uint32(cS)))
	base.MemoryCopy(m, sg, sh, ke)
E:
	si = *(*int32)(unsafe.Add(a, uint32(c)+708))
	sj = *(*int32)(unsafe.Add(a, uint32(c)+540))
	if si <= sj {
		goto a
	}
	bl = c + 260
	m.StepsLeft = b - 1
	cT = Fn8857(m, c+376, 8421925, c+92, bl)
	a = m.M
	b = m.StepsLeft
	sk = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if 0 < sk {
		goto a
	}
	aC = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aC == 0 {
		goto a
	}
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = fl
	sl = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*uint8)(unsafe.Add(a, uint32(sl))) = uint8(fl)
	aX = c + 712
	sm = *(*int32)(unsafe.Add(a, uint32(bl)))
	if fl < sm {
		goto Z
	}
	cU = cT
	bS = aC
dP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bS < 0 {
		goto dQ
	}
	if bS == 0 {
		goto aW
	}
	sn = int32(*(*uint16)(unsafe.Add(a, uint32(cU))))
	cV = sn
	kg = bS - 1
dR:
	if uint32(cV&65535) <= 127 {
		goto dS
	}
dT:
	*(*int32)(unsafe.Add(a, uint32(bl))) = 26
dU:
	c1 = c + 656
	c2 = c + 488
	if c1 == c2 {
		goto a
	}
	sx = *(*int32)(unsafe.Add(a, uint32(bl)))
	if 0 < sx {
		goto a
	}
	sy = *(*int32)(unsafe.Add(a, uint32(c2)+52))
	kw = 0
	m.StepsLeft = b - 1
	sz = Fn8438(m, c1, sy+1, kw, bl)
	a = m.M
	b = m.StepsLeft
	if sz == kw {
		goto a
	}
	kx = *(*int32)(unsafe.Add(a, uint32(c2)+52))
	*(*int32)(unsafe.Add(a, uint32(c1)+52)) = kx
	ky = kx + 1
	if ky == 0 {
		goto a
	}
	sA = *(*int32)(unsafe.Add(a, uint32(c1)))
	sB = *(*int32)(unsafe.Add(a, uint32(c2)))
	base.MemoryCopy(m, sA, sB, ky)
a:
	kz = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = kz
	if j == kz {
		goto y
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	kA = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	if base.B2i32(fo == 0)|base.B2i32(fo != kA) != 0 {
		fs = fo
		ft = kA
		goto aX
	}
	fp = l1 + 1
	fq = 8440919
dV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(fq))))
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(fp))))
	if c3 == 0 {
		fs = c3
		ft = fr
		goto aX
	}
	kB = 1
	if c3 == fr {
		fp = fp + kB
		fq = fq + kB
		goto dV
	}
	fs = c3
	ft = fr
aX:
	if fs-ft != 0 {
		goto y
	}
	sC = *(*int32)(unsafe.Add(a, uint32(j)+12))
	C = *(*int32)(unsafe.Add(a, uint32(sC)))
	if C == 0 {
		goto y
	}
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if sD == 0 {
		goto y
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	kC = int32(*(*uint8)(unsafe.Add(a, _consts[29])))
	if base.B2i32(fu == 0)|base.B2i32(fu != kC) != 0 {
		fy = fu
		fz = kC
		goto aY
	}
	fv = C + 1
	fw = 8409832
dW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(fw))))
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(fv))))
	if c4 == 0 {
		fy = c4
		fz = fx
		goto aY
	}
	kD = 1
	if c4 == fx {
		fv = fv + kD
		fw = fw + kD
		goto dW
	}
	fy = c4
	fz = fx
aY:
	if fy-fz == 0 {
		goto y
	}
	m.StepsLeft = b - 1
	sE = Fn1018(m, C)
	a = m.M
	b = m.StepsLeft
	aD = 0
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = aD
	kE = 40
	*(*int32)(unsafe.Add(a, uint32(c)+96)) = kE
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = c + 101
	*(*uint16)(unsafe.Add(a, uint32(c)+100)) = uint16(aD)
	*(*int32)(unsafe.Add(a, uint32(c)+776)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+780)) = c + 92
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = sE
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = C
	xL = *(*int64)(unsafe.Add(a, uint32(c)+36))
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = xL
	kF = c + 260
	m.StepsLeft = b - 1
	Fn8631(m, c+8, c+776, aD, aD, aD, aD, kF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aD
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = kE
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 45
	*(*uint16)(unsafe.Add(a, uint32(c)+44)) = uint16(aD)
	sF = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if aD < sF {
		goto O
	}
	sG = *(*int32)(unsafe.Add(a, uint32(c)+596))
	sH = *(*int32)(unsafe.Add(a, uint32(c)+544))
	*(*int32)(unsafe.Add(a, uint32(c)+768)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+772)) = c + 36
	*(*int32)(unsafe.Add(a, uint32(c)+780)) = sG
	*(*int32)(unsafe.Add(a, uint32(c)+776)) = sH
	xM = *(*int64)(unsafe.Add(a, uint32(c)+776))
	*(*int64)(unsafe.Add(a, uint32(c))) = xM
	bT = 0
	m.StepsLeft = b - 1
	Fn8631(m, c, c+768, bT, bT, bT, bT, kF)
	a = m.M
	b = m.StepsLeft
	sI = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if bT < sI {
		goto aa
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+144))
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if c5 == sJ {
		goto dX
	}
dY:
	fF = 0
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = fF
	sM = *(*int32)(unsafe.Add(a, uint32(c)+600))
	*(*uint8)(unsafe.Add(a, uint32(sM))) = uint8(fF)
	P = c + 600
	m.StepsLeft = b - 1
	c6 = Fn1018(m, C)
	a = m.M
	b = m.StepsLeft
	bm = c + 260
	fG = m.G0
	af = fG + -64
	m.G0 = af
	sN = *(*int32)(unsafe.Add(a, uint32(bm)))
	if fF < sN {
		goto d
	}
	kK = 0
	if C|base.B2i32(c6 == kK) != 0 {
		goto dZ
	}
	kL = kK
d0:
	if kL == 0 {
		goto d1
	}
	if c6 < 0 {
		goto d2
	}
	ag = c6
d3:
	if ag <= 0 {
		goto d
	}
	fH = *(*int32)(unsafe.Add(a, uint32(P)))
	bU = *(*int32)(unsafe.Add(a, uint32(P)+52))
	kM = fH + bU
	if kM == C {
		goto d4
	}
	if base.B2i32(uint32(C) < uint32(fH))|base.B2i32(uint32(kM) <= uint32(C)) != 0 {
		goto aZ
	}
	sR = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if ag < sR-bU {
		goto aZ
	}
	fI = 0
	*(*int32)(unsafe.Add(a, uint32(af)+60)) = fI
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(af)+16)) = uint16(fI)
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = fG + -47
	m.StepsLeft = b - 1
	sS = Fn8440(m, fG+-56, C, ag, bm)
	a = m.M
	b = m.StepsLeft
	sT = *(*int32)(unsafe.Add(a, uint32(af)+8))
	sU = *(*int32)(unsafe.Add(a, uint32(af)+60))
	m.StepsLeft = b - 1
	sV = Fn8440(m, P, sT, sU, bm)
	a = m.M
	b = m.StepsLeft
	sW = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	if sW == fI {
		goto d
	}
	kO = *(*int32)(unsafe.Add(a, uint32(af)+8))
	if kO == 25542640 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn1062(m, kO)
	a = m.M
	b = m.StepsLeft
d:
	m.G0 = af - -64
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if s3 == 0 {
		goto a0
	}
	kR = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if kR == 25542640 {
		goto a0
	}
	m.StepsLeft = b - 1
	Fn1062(m, kR)
	a = m.M
	b = m.StepsLeft
a0:
	s4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if s4 == 0 {
		goto a1
	}
	kS = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if kS == 25542640 {
		goto a1
	}
	m.StepsLeft = b - 1
	Fn1062(m, kS)
	a = m.M
	b = m.StepsLeft
a1:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 0
ab:
	tf = *(*int32)(unsafe.Add(a, uint32(c)+600))
	m.StepsLeft = b - 1
	Fn8866(m, tf, j, c+376, c+544)
	a = m.M
	b = m.StepsLeft
	if j == 0 {
		goto ac
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if k3 != 0 {
		goto d5
	}
d6:
	fS = *(*int32)(unsafe.Add(a, uint32(j)+8))
	k5 = 0
	if base.B2i32(fS == k5)|base.B2i32(fS == 25542640) == k5 {
		goto d7
	}
d8:
	c9 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	k6 = 0
	if base.B2i32(c9 == 25542640)|base.B2i32(c9 == k6)|base.B2i32(c9 == j+20) == k6 {
		goto d9
	}
ea:
	k7 = 0
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = k7
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = k7
	th = *(*int32)(unsafe.Add(a, uint32(j)+96))
	if base.B2i32(j == 25542640)|base.B2i32(th != 19700503) != 0 {
		goto ac
	}
	ti = *(*int32)(unsafe.Add(a, uint32(j)+100))
	if ti != 19641227 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
ac:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 0
	k8 = *(*int32)(unsafe.Add(a, uint32(c)+540))
	if k8 != 0 {
		bZ = k8
		goto F
	}
	tj = *(*int32)(unsafe.Add(a, uint32(c)+652))
	if tj != 0 {
		goto eb
	}
ec:
	da = *(*int32)(unsafe.Add(a, uint32(c)+256))
	tl = *(*int32)(unsafe.Add(a, uint32(c)+764))
	if da != tl {
		goto ed
	}
	fT = 0
	if da == fT {
		bZ = fT
		goto F
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	tn = *(*int32)(unsafe.Add(a, uint32(c)+712))
	fU = 0
	if da == fU {
		fY = fU
		goto a2
	}
	fV = k9
	fW = tn
	la = da
ee:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(fV))))
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(fW))))
	if lb == lc {
		goto ef
	}
	fY = lb - lc
a2:
	if fY == 0 {
		bZ = fT
		goto F
	}
	le = k9
eg:
	fZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = fZ
	*(*uint8)(unsafe.Add(a, uint32(le))) = uint8(fZ)
	Q = c + 204
	aY = *(*int32)(unsafe.Add(a, uint32(c)+712))
	db = *(*int32)(unsafe.Add(a, uint32(c)+764))
	aP = c + 260
	f0 = m.G0
	ah = f0 + -64
	m.G0 = ah
	to = *(*int32)(unsafe.Add(a, uint32(aP)))
	if fZ < to {
		goto e
	}
	lf = 0
	if aY|base.B2i32(db == lf) != 0 {
		goto eh
	}
	lg = lf
ei:
	if lg == 0 {
		goto ej
	}
	if db < 0 {
		goto ek
	}
	ai = db
el:
	if ai <= 0 {
		goto e
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(Q)))
	bV = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	lh = f1 + bV
	if lh == aY {
		goto em
	}
	if base.B2i32(uint32(aY) < uint32(f1))|base.B2i32(uint32(lh) <= uint32(aY)) != 0 {
		goto a3
	}
	ts = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if ai < ts-bV {
		goto a3
	}
	f2 = 0
	*(*int32)(unsafe.Add(a, uint32(ah)+60)) = f2
	*(*int32)(unsafe.Add(a, uint32(ah)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ah)+16)) = uint16(f2)
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = f0 + -47
	m.StepsLeft = b - 1
	tt = Fn8440(m, f0+-56, aY, ai, aP)
	a = m.M
	b = m.StepsLeft
	tu = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	tv = *(*int32)(unsafe.Add(a, uint32(ah)+60))
	m.StepsLeft = b - 1
	tw = Fn8440(m, Q, tu, tv, aP)
	a = m.M
	b = m.StepsLeft
	tx = int32(*(*uint8)(unsafe.Add(a, uint32(ah)+16)))
	if tx == f2 {
		goto e
	}
	lj = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if lj == 25542640 {
		goto e
	}
	m.StepsLeft = b - 1
	Fn1062(m, lj)
	a = m.M
	b = m.StepsLeft
e:
	m.G0 = ah - -64
	tE = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if 0 < tE {
		goto G
	}
	E = c + 544
	tF = *(*int32)(unsafe.Add(a, uint32(c)+200))
	aQ = tF + 1
	lm = 0
	tG = *(*int32)(unsafe.Add(a, uint32(aP)))
	if lm < tG {
		ga = lm
		goto ad
	}
	bp = *(*int32)(unsafe.Add(a, uint32(E)+4))
	if aQ <= bp {
		ga = 1
		goto ad
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(E)+52))
	dc = f3 + 1
	bq = aQ + bp
	if base.B2i32(bq <= aQ)|base.B2i32(bq <= 0) != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	f4 = Fn1061(m, bq)
	a = m.M
	b = m.StepsLeft
	if f4 == 0 {
		goto a4
	}
	if f3 < 0 {
		goto a5
	}
	if dc < bp {
		goto en
	}
	f5 = bp
eo:
	if f5 < bq {
		goto ep
	}
	f6 = bq
eq:
	if f6 == 0 {
		goto a5
	}
	tH = *(*int32)(unsafe.Add(a, uint32(E)))
	base.MemoryCopy(m, f4, tH, f6)
a5:
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if tI == 0 {
		goto a6
	}
	ln = *(*int32)(unsafe.Add(a, uint32(E)))
	if ln == 25542640 {
		goto a6
	}
	m.StepsLeft = b - 1
	Fn1062(m, ln)
	a = m.M
	b = m.StepsLeft
a6:
	lo = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(lo)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = bq
	*(*int32)(unsafe.Add(a, uint32(E))) = f4
	gb = lo
a7:
	if gb == 0 {
		goto a8
	}
	lr = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+596)) = lr
	ls = lr + 1
	if ls == 0 {
		goto a8
	}
	tL = *(*int32)(unsafe.Add(a, uint32(c)+544))
	tM = *(*int32)(unsafe.Add(a, uint32(c)+148))
	base.MemoryCopy(m, tL, tM, ls)
a8:
	tN = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if 0 < tN {
		goto G
	}
	F = c + 600
	tO = *(*int32)(unsafe.Add(a, uint32(c)+200))
	aR = tO + 1
	lt = 0
	lu = c + 260
	tP = *(*int32)(unsafe.Add(a, uint32(lu)))
	if lt < tP {
		gj = lt
		goto ae
	}
	br = *(*int32)(unsafe.Add(a, uint32(F)+4))
	if aR <= br {
		gj = 1
		goto ae
	}
	gc = *(*int32)(unsafe.Add(a, uint32(F)+52))
	dd = gc + 1
	bs = aR + br
	if base.B2i32(bs <= aR)|base.B2i32(bs <= 0) != 0 {
		goto a9
	}
	m.StepsLeft = b - 1
	gd = Fn1061(m, bs)
	a = m.M
	b = m.StepsLeft
	if gd == 0 {
		goto a9
	}
	if gc < 0 {
		goto ba
	}
	if dd < br {
		goto er
	}
	ge = br
es:
	if ge < bs {
		goto et
	}
	gf = bs
eu:
	if gf == 0 {
		goto ba
	}
	tQ = *(*int32)(unsafe.Add(a, uint32(F)))
	base.MemoryCopy(m, gd, tQ, gf)
ba:
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if tR == 0 {
		goto bb
	}
	lv = *(*int32)(unsafe.Add(a, uint32(F)))
	if lv == 25542640 {
		goto bb
	}
	m.StepsLeft = b - 1
	Fn1062(m, lv)
	a = m.M
	b = m.StepsLeft
bb:
	lw = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+8)) = uint8(lw)
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = bs
	*(*int32)(unsafe.Add(a, uint32(F))) = gd
	gk = lw
bc:
	if gk == 0 {
		goto G
	}
	lz = *(*int32)(unsafe.Add(a, uint32(c)+200))
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = lz
	lA = lz + 1
	if lA == 0 {
		goto G
	}
	tU = *(*int32)(unsafe.Add(a, uint32(c)+600))
	tV = *(*int32)(unsafe.Add(a, uint32(c)+148))
	base.MemoryCopy(m, tU, tV, lA)
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	de = 0
	tW = *(*int32)(unsafe.Add(a, uint32(c)+544))
	m.StepsLeft = b - 1
	p = Fn8848(m, de, de, tW, de, c+260)
	a = m.M
	b = m.StepsLeft
	gl = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if de < gl {
		goto ev
	}
	if gl != 0 {
		goto b
	}
	aZ = c + 376
	l = c + 260
	tX = m.G0
	aj = tX - 16
	m.G0 = aj
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = l1
	if l == 0 {
		goto z
	}
	tY = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < tY {
		goto z
	}
	if p == 0 {
		goto ew
	}
	gm = *(*int32)(unsafe.Add(a, uint32(p)+88))
	if base.B2i32(gm&-268435456 != 536870912)&base.B2i32(gm&-536870912 != 1073741824) == 0 {
		goto ex
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
z:
	m.G0 = aj + 16
	ub = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if ub != 0 {
		goto b
	}
	lE = *(*int32)(unsafe.Add(a, uint32(c)+204))
	lF = c + 264
	uc = m.G0
	ak = uc - 16
	m.G0 = ak
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = lE
	if l == 0 {
		goto A
	}
	ud = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < ud {
		goto A
	}
	if aZ == 0 {
		goto ey
	}
	gn = *(*int32)(unsafe.Add(a, uint32(aZ)+88))
	if base.B2i32(gn&-268435456 != 536870912)&base.B2i32(gn&-536870912 != 1073741824) == 0 {
		goto ez
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 17
A:
	m.G0 = ak + 16
	uq = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if uq != 0 {
		goto b
	}
	ur = *(*int32)(unsafe.Add(a, uint32(c)+596))
	if ur == 0 {
		goto eA
	}
	df = c + 488
	dg = c + 544
	lO = c + 260
	if df == dg {
		goto H
	}
	uI = *(*int32)(unsafe.Add(a, uint32(lO)))
	if 0 < uI {
		goto H
	}
	uJ = *(*int32)(unsafe.Add(a, uint32(dg)+52))
	lP = 0
	m.StepsLeft = b - 1
	uK = Fn8438(m, df, uJ+1, lP, lO)
	a = m.M
	b = m.StepsLeft
	if uK == lP {
		goto H
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(dg)+52))
	*(*int32)(unsafe.Add(a, uint32(df)+52)) = lQ
	lR = lQ + 1
	if lR == 0 {
		goto H
	}
	uL = *(*int32)(unsafe.Add(a, uint32(df)))
	uM = *(*int32)(unsafe.Add(a, uint32(dg)))
	base.MemoryCopy(m, uL, uM, lR)
H:
	uN = *(*int32)(unsafe.Add(a, uint32(c)+708))
	uO = *(*int32)(unsafe.Add(a, uint32(c)+540))
	if uN <= uO {
		goto b
	}
	bu = c + 260
	m.StepsLeft = b - 1
	dh = Fn8857(m, c+376, 8421925, c+92, bu)
	a = m.M
	b = m.StepsLeft
	uP = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if 0 < uP {
		goto b
	}
	aE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if aE == 0 {
		goto b
	}
	gt = 0
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = gt
	uQ = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*uint8)(unsafe.Add(a, uint32(uQ))) = uint8(gt)
	a0 = c + 712
	uR = *(*int32)(unsafe.Add(a, uint32(bu)))
	if gt < uR {
		goto af
	}
	di = dh
	bY = aE
eB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bY < 0 {
		goto eC
	}
	if bY == 0 {
		goto bd
	}
	uS = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	dj = uS
	lT = bY - 1
eD:
	if uint32(dj&65535) <= 127 {
		goto eE
	}
eF:
	*(*int32)(unsafe.Add(a, uint32(bu))) = 26
eG:
	dp = c + 656
	dq = c + 488
	if dp == dq {
		goto b
	}
	u2 = *(*int32)(unsafe.Add(a, uint32(bu)))
	if 0 < u2 {
		goto b
	}
	u3 = *(*int32)(unsafe.Add(a, uint32(dq)+52))
	me = 0
	m.StepsLeft = b - 1
	u4 = Fn8438(m, dp, u3+1, me, bu)
	a = m.M
	b = m.StepsLeft
	if u4 == me {
		goto b
	}
	mf = *(*int32)(unsafe.Add(a, uint32(dq)+52))
	*(*int32)(unsafe.Add(a, uint32(dp)+52)) = mf
	mg = mf + 1
	if mg == 0 {
		goto b
	}
	u5 = *(*int32)(unsafe.Add(a, uint32(dp)))
	u6 = *(*int32)(unsafe.Add(a, uint32(dq)))
	base.MemoryCopy(m, u5, u6, mg)
b:
	gw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = gw
	G = c + 600
	u7 = *(*int32)(unsafe.Add(a, uint32(c)+596))
	aS = u7 + 1
	mh = c + 260
	u8 = *(*int32)(unsafe.Add(a, uint32(mh)))
	if gw < u8 {
		gE = gw
		goto ag
	}
	bv = *(*int32)(unsafe.Add(a, uint32(G)+4))
	if aS <= bv {
		gE = 1
		goto ag
	}
	gx = *(*int32)(unsafe.Add(a, uint32(G)+52))
	dr = gx + 1
	bw = aS + bv
	if base.B2i32(bw <= aS)|base.B2i32(bw <= 0) != 0 {
		goto be
	}
	m.StepsLeft = b - 1
	gy = Fn1061(m, bw)
	a = m.M
	b = m.StepsLeft
	if gy == 0 {
		goto be
	}
	if gx < 0 {
		goto bf
	}
	if dr < bv {
		goto eH
	}
	gz = bv
eI:
	if gz < bw {
		goto eJ
	}
	gA = bw
eK:
	if gA == 0 {
		goto bf
	}
	u9 = *(*int32)(unsafe.Add(a, uint32(G)))
	base.MemoryCopy(m, gy, u9, gA)
bf:
	va = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if va == 0 {
		goto bg
	}
	mi = *(*int32)(unsafe.Add(a, uint32(G)))
	if mi == 25542640 {
		goto bg
	}
	m.StepsLeft = b - 1
	Fn1062(m, mi)
	a = m.M
	b = m.StepsLeft
bg:
	mj = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(mj)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = bw
	*(*int32)(unsafe.Add(a, uint32(G))) = gy
	gF = mj
bh:
	if gF == 0 {
		goto bi
	}
	mm = *(*int32)(unsafe.Add(a, uint32(c)+596))
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = mm
	mn = mm + 1
	if mn == 0 {
		goto bi
	}
	vd = *(*int32)(unsafe.Add(a, uint32(c)+600))
	ve = *(*int32)(unsafe.Add(a, uint32(c)+544))
	base.MemoryCopy(m, vd, ve, mn)
bi:
	vf = *(*int32)(unsafe.Add(a, uint32(c)+600))
	m.StepsLeft = b - 1
	Fn8866(m, vf, p, c+376, c+544)
	a = m.M
	b = m.StepsLeft
	if p == 0 {
		goto ah
	}
	mo = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if mo != 0 {
		goto eL
	}
eM:
	gG = *(*int32)(unsafe.Add(a, uint32(p)+8))
	mq = 0
	if base.B2i32(gG == mq)|base.B2i32(gG == 25542640) == mq {
		goto eN
	}
eO:
	dt = *(*int32)(unsafe.Add(a, uint32(p)+16))
	mr = 0
	if base.B2i32(dt == 25542640)|base.B2i32(dt == mr)|base.B2i32(dt == p+20) == mr {
		goto eP
	}
eQ:
	ms = 0
	*(*int32)(unsafe.Add(a, uint32(p)+84)) = ms
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = ms
	vh = *(*int32)(unsafe.Add(a, uint32(p)+96))
	if base.B2i32(p == 25542640)|base.B2i32(vh != 19700503) != 0 {
		goto ah
	}
	vi = *(*int32)(unsafe.Add(a, uint32(p)+100))
	if vi != 19641227 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, p)
	a = m.M
	b = m.StepsLeft
ah:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 0
	gH = *(*int32)(unsafe.Add(a, uint32(c)+540))
	if gH != 0 {
		bZ = gH
		goto F
	}
	vj = *(*int32)(unsafe.Add(a, uint32(c)+652))
	if vj == 0 {
		bZ = gH
		goto F
	}
	vk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if vk <= 0 {
		goto G
	}
ai:
	nn = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if nn != 0 {
		goto eR
	}
eS:
	hl = *(*int32)(unsafe.Add(a, uint32(c)+384))
	np = 0
	if base.B2i32(hl == np)|base.B2i32(hl == 25542640) == np {
		goto eT
	}
eU:
	dy = *(*int32)(unsafe.Add(a, uint32(c)+392))
	nq = 0
	if base.B2i32(dy == 25542640)|base.B2i32(dy == nq)|base.B2i32(dy == c+396) == nq {
		goto eV
	}
eW:
	nr = 0
	*(*int32)(unsafe.Add(a, uint32(c)+460)) = nr
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = nr
	xs = *(*int32)(unsafe.Add(a, uint32(c)+472))
	if xs != 19700503 {
		goto bj
	}
	xt = *(*int32)(unsafe.Add(a, uint32(c)+476))
	if xt != 19641227 {
		goto bj
	}
	m.StepsLeft = b - 1
	Fn1062(m, c+376)
	a = m.M
	b = m.StepsLeft
bj:
	ns = *(*int32)(unsafe.Add(a, uint32(c)+268))
	if ns != 0 {
		goto eX
	}
eY:
	hm = *(*int32)(unsafe.Add(a, uint32(c)+272))
	nu = 0
	if base.B2i32(hm == nu)|base.B2i32(hm == 25542640) == nu {
		goto eZ
	}
e0:
	dA = *(*int32)(unsafe.Add(a, uint32(c)+280))
	nv = 0
	if base.B2i32(dA == 25542640)|base.B2i32(dA == nv)|base.B2i32(dA == c+284) == nv {
		goto e1
	}
e2:
	nw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+348)) = nw
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = nw
	xv = *(*int32)(unsafe.Add(a, uint32(c)+360))
	if xv != 19700503 {
		goto bk
	}
	xw = *(*int32)(unsafe.Add(a, uint32(c)+364))
	if xw != 19641227 {
		goto bk
	}
	m.StepsLeft = b - 1
	Fn1062(m, c+264)
	a = m.M
	b = m.StepsLeft
bk:
	xx = *(*int32)(unsafe.Add(a, uint32(l4)))
	if xx <= 0 {
		goto e3
	}
	nC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0))) = uint8(nC)
	bD = nC
bl:
	if bD < 0 {
		goto aj
	}
	xA = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < xA {
		goto aj
	}
	if bD < 258 {
		goto e4
	}
	if bD == 258 {
		goto e5
	}
	nE = 15
e6:
	hn = nE
aC:
	*(*int32)(unsafe.Add(a, uint32(l4))) = hn
aj:
	xC = int32(*(*uint8)(unsafe.Add(a, uint32(c)+156)))
	if xC == 0 {
		goto bm
	}
	nF = *(*int32)(unsafe.Add(a, uint32(c)+148))
	if nF == 25542640 {
		goto bm
	}
	m.StepsLeft = b - 1
	Fn1062(m, nF)
	a = m.M
	b = m.StepsLeft
bm:
	xD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+212)))
	if xD == 0 {
		goto bn
	}
	nG = *(*int32)(unsafe.Add(a, uint32(c)+204))
	if nG == 25542640 {
		goto bn
	}
	m.StepsLeft = b - 1
	Fn1062(m, nG)
	a = m.M
	b = m.StepsLeft
bn:
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+496)))
	if xE == 0 {
		goto I
	}
	nH = *(*int32)(unsafe.Add(a, uint32(c)+488))
	if nH == 25542640 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, nH)
	a = m.M
	b = m.StepsLeft
	goto I
cB:
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = 0
	m.StepsLeft = b - 1
	nV = Fn8475(m, c+148)
	a = m.M
	b = m.StepsLeft
	ch = nV
	goto cC
cD:
	bF = ch + 19
	goto K
cE:
	nX = *(*int32)(unsafe.Add(a, uint32(ch)+28))
	hv = *(*int32)(unsafe.Add(a, uint32(nX)+4))
	if hv != 0 {
		goto e7
	}
	hw = 8637602
e8:
	bF = hw
	goto K
e7:
	hw = hv
	goto e8
cF:
	hx = 0
	hy = 112
	base.MemoryFill(m, c+376, hx, hy)
	base.MemoryFill(m, c+264, hx, hy)
	goto C
Q:
	dT = dS
	goto aw
at:
	if aG <= 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	dP = Fn1061(m, aG)
	a = m.M
	b = m.StepsLeft
	if dP == 0 {
		goto bo
	}
	if dL < 0 {
		goto bp
	}
	if ci < a3 {
		goto e9
	}
	dQ = a3
fa:
	if dQ < aG {
		goto fb
	}
	dR = aG
fc:
	if dR == 0 {
		goto bp
	}
	n5 = *(*int32)(unsafe.Add(a, uint32(w)))
	base.MemoryCopy(m, dP, n5, dR)
bp:
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+8)))
	if n6 == 0 {
		goto bq
	}
	hD = *(*int32)(unsafe.Add(a, uint32(w)))
	if hD == 25542640 {
		goto bq
	}
	m.StepsLeft = b - 1
	Fn1062(m, hD)
	a = m.M
	b = m.StepsLeft
bq:
	hE = 1
	*(*uint8)(unsafe.Add(a, uint32(w)+8)) = uint8(hE)
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = aG
	*(*int32)(unsafe.Add(a, uint32(w))) = dP
	dT = hE
	goto aw
cG:
	dN = ci
	goto cH
cI:
	dO = dN
	goto cJ
bo:
	*(*int32)(unsafe.Add(a, uint32(dJ))) = 7
	dS = 0
	goto Q
e9:
	dQ = ci
	goto fa
fb:
	dR = dQ
	goto fc
R:
	d2 = d1
	goto aB
ay:
	if aH <= 0 {
		goto br
	}
	m.StepsLeft = b - 1
	dY = Fn1061(m, aH)
	a = m.M
	b = m.StepsLeft
	if dY == 0 {
		goto br
	}
	if dU < 0 {
		goto bs
	}
	if cj < a5 {
		goto fd
	}
	dZ = a5
fe:
	if dZ < aH {
		goto ff
	}
	d0 = aH
fg:
	if d0 == 0 {
		goto bs
	}
	oe = *(*int32)(unsafe.Add(a, uint32(x)))
	base.MemoryCopy(m, dY, oe, d0)
bs:
	of = int32(*(*uint8)(unsafe.Add(a, uint32(x)+8)))
	if of == 0 {
		goto bt
	}
	hL = *(*int32)(unsafe.Add(a, uint32(x)))
	if hL == 25542640 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn1062(m, hL)
	a = m.M
	b = m.StepsLeft
bt:
	hM = 1
	*(*uint8)(unsafe.Add(a, uint32(x)+8)) = uint8(hM)
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = aH
	*(*int32)(unsafe.Add(a, uint32(x))) = dY
	d2 = hM
	goto aB
cK:
	dW = cj
	goto cL
cM:
	dX = dW
	goto cN
br:
	*(*int32)(unsafe.Add(a, uint32(hI))) = 7
	d1 = 0
	goto R
fd:
	dZ = cj
	goto fe
ff:
	d0 = dZ
	goto fg
cO:
	if 0 < ck {
		goto fh
	}
	if ck != 0 {
		goto m
	}
	d3 = c + 376
	n = c + 260
	oj = m.G0
	S = oj - 16
	m.G0 = S
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = l1
	if n == 0 {
		goto B
	}
	ok = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < ok {
		goto B
	}
	if h == 0 {
		goto fi
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(h)+88))
	if base.B2i32(d4&-268435456 != 536870912)&base.B2i32(d4&-536870912 != 1073741824) == 0 {
		goto fj
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 17
B:
	m.G0 = S + 16
	ox = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if ox != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	cl = Fn8857(m, d3, 8421925, c+92, n)
	a = m.M
	b = m.StepsLeft
	oy = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if 0 < oy {
		goto m
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if ay == 0 {
		goto m
	}
	d5 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+764)) = d5
	oz = *(*int32)(unsafe.Add(a, uint32(c)+712))
	*(*uint8)(unsafe.Add(a, uint32(oz))) = uint8(d5)
	aI = c + 712
	oA = *(*int32)(unsafe.Add(a, uint32(n)))
	if d5 < oA {
		goto ak
	}
	cm = cl
	bG = ay
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if bG < 0 {
		goto fl
	}
	if bG == 0 {
		goto bu
	}
	oB = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	cn = oB
	hU = bG - 1
fm:
	if uint32(cn&65535) <= 127 {
		goto fn
	}
fo:
	*(*int32)(unsafe.Add(a, uint32(n))) = 26
fp:
	ct = c + 656
	cu = c + 544
	if ct == cu {
		goto P
	}
	oL = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < oL {
		goto P
	}
	oM = *(*int32)(unsafe.Add(a, uint32(cu)+52))
	ia = 0
	m.StepsLeft = b - 1
	oN = Fn8438(m, ct, oM+1, ia, n)
	a = m.M
	b = m.StepsLeft
	if oN == ia {
		goto P
	}
	ib = *(*int32)(unsafe.Add(a, uint32(cu)+52))
	*(*int32)(unsafe.Add(a, uint32(ct)+52)) = ib
	ic = ib + 1
	if ic == 0 {
		goto P
	}
	oO = *(*int32)(unsafe.Add(a, uint32(ct)))
	oP = *(*int32)(unsafe.Add(a, uint32(cu)))
	base.MemoryCopy(m, oO, oP, ic)
P:
	oQ = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if oQ != 0 {
		goto m
	}
	J = c + 204
	aU = *(*int32)(unsafe.Add(a, uint32(aI)))
	cv = *(*int32)(unsafe.Add(a, uint32(c)+764))
	d8 = m.G0
	T = d8 + -64
	m.G0 = T
	oR = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < oR {
		goto f
	}
	id = 0
	if aU|base.B2i32(cv == id) != 0 {
		goto fq
	}
	ie = id
fr:
	if ie == 0 {
		goto fs
	}
	if cv < 0 {
		goto ft
	}
	U = cv
fu:
	if U <= 0 {
		goto f
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(J)))
	bH = *(*int32)(unsafe.Add(a, uint32(J)+52))
	ig = d9 + bH
	if ig == aU {
		goto fv
	}
	if base.B2i32(uint32(aU) < uint32(d9))|base.B2i32(uint32(ig) <= uint32(aU)) != 0 {
		goto bv
	}
	oV = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if U < oV-bH {
		goto bv
	}
	ea = 0
	*(*int32)(unsafe.Add(a, uint32(T)+60)) = ea
	*(*int32)(unsafe.Add(a, uint32(T)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(T)+16)) = uint16(ea)
	*(*int32)(unsafe.Add(a, uint32(T)+8)) = d8 + -47
	m.StepsLeft = b - 1
	oW = Fn8440(m, d8+-56, aU, U, n)
	a = m.M
	b = m.StepsLeft
	oX = *(*int32)(unsafe.Add(a, uint32(T)+8))
	oY = *(*int32)(unsafe.Add(a, uint32(T)+60))
	m.StepsLeft = b - 1
	oZ = Fn8440(m, J, oX, oY, n)
	a = m.M
	b = m.StepsLeft
	o0 = int32(*(*uint8)(unsafe.Add(a, uint32(T)+16)))
	if o0 == ea {
		goto f
	}
	ii = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if ii == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, ii)
	a = m.M
	b = m.StepsLeft
f:
	m.G0 = T - -64
	goto m
fh:
	*(*int32)(unsafe.Add(a, uint32(l4))) = ck
	goto m
fi:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto B
fj:
	hQ = *(*int32)(unsafe.Add(a, uint32(h)+4))
	hR = S + 8
	m.StepsLeft = b - 1
	hS = Fn8891(m, hQ+20, d4, S+4, hR)
	a = m.M
	b = m.StepsLeft
	if hS == -1 {
		goto fw
	}
	ot = *(*int32)(unsafe.Add(a, uint32(S)+8))
	ou = *(*int32)(unsafe.Add(a, uint32(h+12)))
	ov = *(*int32)(unsafe.Add(a, uint32(h+16)))
	m.StepsLeft = b - 1
	ow = Fn8846(m, hQ, hS, ot, -1, ou, ov, 0, d3, n)
	a = m.M
	b = m.StepsLeft
	goto B
bw:
	*(*int32)(unsafe.Add(a, uint32(n))) = 2
	goto B
fw:
	*(*int32)(unsafe.Add(a, uint32(S)+8)) = l1
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(h)+92)))
	if ol == 0 {
		goto bw
	}
	m.StepsLeft = b - 1
	om = Fn8856(m, h, hR, S+12, n)
	a = m.M
	b = m.StepsLeft
	on = *(*int32)(unsafe.Add(a, uint32(n)))
	if 0 < on {
		goto bw
	}
	oo = *(*int32)(unsafe.Add(a, uint32(S)+12))
	op = *(*int32)(unsafe.Add(a, uint32(S)+8))
	oq = *(*int32)(unsafe.Add(a, uint32(h+12)))
	or = *(*int32)(unsafe.Add(a, uint32(h+16)))
	m.StepsLeft = b - 1
	os = Fn8846(m, om, oo, op, -1, oq, or, 0, d3, n)
	a = m.M
	b = m.StepsLeft
	goto B
ak:
	goto fp
bu:
	oD = *(*int32)(unsafe.Add(a, uint32(aI)+52))
	hV = 0
	m.StepsLeft = b - 1
	oE = Fn8438(m, aI, ay+oD+1, hV, n)
	a = m.M
	b = m.StepsLeft
	if oE == hV {
		goto ak
	}
	hW = *(*int32)(unsafe.Add(a, uint32(aI)+52))
	hX = *(*int32)(unsafe.Add(a, uint32(aI)))
	if 0 < ay {
		goto fx
	}
	h7 = hX
	h8 = hW
fy:
	h9 = ay + h8
	*(*int32)(unsafe.Add(a, uint32(aI)+52)) = h9
	oK = 0
	*(*uint8)(unsafe.Add(a, uint32(h9+h7))) = uint8(oK)
	goto ak
fl:
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(cm))))
	if hT != 0 {
		cn = hT
		hU = bG
		goto fm
	}
	goto bu
fn:
	oC = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cn)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(oC)>>(uint(cn)%32))&1 != 0 {
		cm = cm + 2
		bG = hU
		goto fk
	}
	goto fo
fx:
	d6 = hX + hW
	if ay&1 != 0 {
		goto fz
	}
	h0 = cl
	h1 = d6
	h2 = ay
fA:
	if ay != 1 {
		goto fB
	}
fC:
	oI = *(*int32)(unsafe.Add(a, uint32(aI)+52))
	oJ = *(*int32)(unsafe.Add(a, uint32(aI)))
	h7 = oJ
	h8 = oI
	goto fy
fz:
	co = int32(*(*uint16)(unsafe.Add(a, uint32(cl))))
	if uint32(co) <= 127 {
		goto fD
	}
fE:
	hY = 0
fF:
	*(*uint8)(unsafe.Add(a, uint32(d6))) = uint8(hY)
	hZ = 1
	h0 = cl + 2
	h1 = d6 + hZ
	h2 = ay - hZ
	goto fA
fD:
	oF = *(*int32)(unsafe.Add(a, uint32(int32(uint32(co)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(oF)>>(uint(co)%32))&1 != 0 {
		hY = co
		goto fF
	}
	goto fE
fB:
	cp = h0
	cq = h1
	h3 = h2 + 2
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cr = int32(*(*uint16)(unsafe.Add(a, uint32(cp))))
	if uint32(cr) <= 127 {
		goto fH
	}
fI:
	h4 = 0
fJ:
	*(*uint8)(unsafe.Add(a, uint32(cq))) = uint8(h4)
	cs = int32(*(*uint16)(unsafe.Add(a, uint32(cp+2))))
	if uint32(cs) <= 127 {
		goto fK
	}
fL:
	h5 = 0
fM:
	*(*uint8)(unsafe.Add(a, uint32(cq+1))) = uint8(h5)
	d7 = 2
	h6 = h3 - d7
	if d7 < h6 {
		cp = cp + 4
		cq = cq + d7
		h3 = h6
		goto fG
	}
	goto fC
fH:
	oG = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cr)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(oG)>>(uint(cr)%32))&1 != 0 {
		h4 = cr
		goto fJ
	}
	goto fI
fK:
	oH = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cs)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(oH)>>(uint(cs)%32))&1 != 0 {
		h5 = cs
		goto fM
	}
	goto fL
fq:
	ie = base.B2i32(-1 <= cv)
	goto fr
fs:
	*(*int32)(unsafe.Add(a, uint32(n))) = 1
	goto f
ft:
	m.StepsLeft = b - 1
	oS = Fn1018(m, aU)
	a = m.M
	b = m.StepsLeft
	U = oS
	goto fu
fv:
	oT = *(*int32)(unsafe.Add(a, uint32(J)+4))
	if !(oT-bH <= U) {
		ih = U + bH
		*(*int32)(unsafe.Add(a, uint32(J)+52)) = ih
		oU = 0
		*(*uint8)(unsafe.Add(a, uint32(ih+d9))) = uint8(oU)
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(n))) = 5
	goto f
bv:
	ij = 0
	m.StepsLeft = b - 1
	o1 = Fn8438(m, J, U+bH+1, ij, n)
	a = m.M
	b = m.StepsLeft
	if o1 == ij {
		goto f
	}
	if U != 0 {
		goto fN
	}
fO:
	o4 = *(*int32)(unsafe.Add(a, uint32(J)+52))
	ik = o4 + U
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = ik
	o5 = *(*int32)(unsafe.Add(a, uint32(J)))
	o6 = 0
	*(*uint8)(unsafe.Add(a, uint32(o5+ik))) = uint8(o6)
	goto f
fN:
	o2 = *(*int32)(unsafe.Add(a, uint32(J)))
	o3 = *(*int32)(unsafe.Add(a, uint32(J)+52))
	base.MemoryCopy(m, o2+o3, aU, U)
	goto fO
cP:
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = cw
	o8 = *(*int32)(unsafe.Add(a, uint32(c)+600))
	*(*uint8)(unsafe.Add(a, uint32(o8))) = uint8(cw)
	o9 = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if cw < o9 {
		az = il
		a8 = cw
		goto bx
	}
	pa = *(*int32)(unsafe.Add(a, uint32(h)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(pa)))
	if eb == 0 {
		goto fP
	}
	m.StepsLeft = b - 1
	pb = Fn1018(m, eb)
	a = m.M
	b = m.StepsLeft
	az = eb
	a8 = pb
bx:
	K = c + 600
	a9 = c + 260
	ec = m.G0
	V = ec + -64
	m.G0 = V
	pc = *(*int32)(unsafe.Add(a, uint32(a9)))
	if 0 < pc {
		goto g
	}
	in = 0
	if az|base.B2i32(a8 == in) != 0 {
		goto fQ
	}
	io = in
fR:
	if io == 0 {
		goto fS
	}
	if a8 < 0 {
		goto fT
	}
	W = a8
fU:
	if W <= 0 {
		goto g
	}
	ed = *(*int32)(unsafe.Add(a, uint32(K)))
	bI = *(*int32)(unsafe.Add(a, uint32(K)+52))
	ip = ed + bI
	if ip == az {
		goto fV
	}
	if base.B2i32(uint32(az) < uint32(ed))|base.B2i32(uint32(ip) <= uint32(az)) != 0 {
		goto by
	}
	pg = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if W < pg-bI {
		goto by
	}
	ee = 0
	*(*int32)(unsafe.Add(a, uint32(V)+60)) = ee
	*(*int32)(unsafe.Add(a, uint32(V)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(V)+16)) = uint16(ee)
	*(*int32)(unsafe.Add(a, uint32(V)+8)) = ec + -47
	m.StepsLeft = b - 1
	ph = Fn8440(m, ec+-56, az, W, a9)
	a = m.M
	b = m.StepsLeft
	pi = *(*int32)(unsafe.Add(a, uint32(V)+8))
	pj = *(*int32)(unsafe.Add(a, uint32(V)+60))
	m.StepsLeft = b - 1
	pk = Fn8440(m, K, pi, pj, a9)
	a = m.M
	b = m.StepsLeft
	pl = int32(*(*uint8)(unsafe.Add(a, uint32(V)+16)))
	if pl == ee {
		goto g
	}
	ir = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if ir == 25542640 {
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, ir)
	a = m.M
	b = m.StepsLeft
g:
	m.G0 = V - -64
	goto cQ
fP:
	im = 0
	az = im
	a8 = im
	goto bx
fQ:
	io = base.B2i32(-1 <= a8)
	goto fR
fS:
	*(*int32)(unsafe.Add(a, uint32(a9))) = 1
	goto g
fT:
	m.StepsLeft = b - 1
	pd = Fn1018(m, az)
	a = m.M
	b = m.StepsLeft
	W = pd
	goto fU
fV:
	pe = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if !(pe-bI <= W) {
		iq = W + bI
		*(*int32)(unsafe.Add(a, uint32(K)+52)) = iq
		pf = 0
		*(*uint8)(unsafe.Add(a, uint32(iq+ed))) = uint8(pf)
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = 5
	goto g
by:
	is = 0
	m.StepsLeft = b - 1
	pm = Fn8438(m, K, W+bI+1, is, a9)
	a = m.M
	b = m.StepsLeft
	if pm == is {
		goto g
	}
	if W != 0 {
		goto fW
	}
fX:
	pp = *(*int32)(unsafe.Add(a, uint32(K)+52))
	it = pp + W
	*(*int32)(unsafe.Add(a, uint32(K)+52)) = it
	pq = *(*int32)(unsafe.Add(a, uint32(K)))
	pr = 0
	*(*uint8)(unsafe.Add(a, uint32(pq+it))) = uint8(pr)
	goto g
fW:
	pn = *(*int32)(unsafe.Add(a, uint32(K)))
	po = *(*int32)(unsafe.Add(a, uint32(K)+52))
	base.MemoryCopy(m, pn+po, az, W)
	goto fX
bz:
	m.StepsLeft = b - 1
	Fn8866(m, iu, h, c+376, c+544)
	a = m.M
	b = m.StepsLeft
	goto L
cR:
	iu = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if bJ == 0 {
		goto bz
	}
	pt = *(*int32)(unsafe.Add(a, uint32(c)+544))
	ef = 0
	if bJ == ef {
		ej = ef
		goto bA
	}
	eg = iu
	eh = pt
	iv = bJ
fY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(eg))))
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(eh))))
	if iw == ix {
		goto fZ
	}
	ej = iw - ix
bA:
	if ej == 0 {
		goto bz
	}
	goto cS
fZ:
	ei = 1
	iy = iv - ei
	if iy != 0 {
		eg = eg + ei
		eh = eh + ei
		iv = iy
		goto fY
	}
	ej = ef
	goto bA
S:
	es = er
	goto aG
aD:
	if aJ <= 0 {
		goto bB
	}
	m.StepsLeft = b - 1
	eo = Fn1061(m, aJ)
	a = m.M
	b = m.StepsLeft
	if eo == 0 {
		goto bB
	}
	if ek < 0 {
		goto bC
	}
	if cx < ba {
		goto f0
	}
	ep = ba
f1:
	if ep < aJ {
		goto f2
	}
	eq = aJ
f3:
	if eq == 0 {
		goto bC
	}
	py = *(*int32)(unsafe.Add(a, uint32(y)))
	base.MemoryCopy(m, eo, py, eq)
bC:
	pz = int32(*(*uint8)(unsafe.Add(a, uint32(y)+8)))
	if pz == 0 {
		goto bD
	}
	iD = *(*int32)(unsafe.Add(a, uint32(y)))
	if iD == 25542640 {
		goto bD
	}
	m.StepsLeft = b - 1
	Fn1062(m, iD)
	a = m.M
	b = m.StepsLeft
bD:
	iE = 1
	*(*uint8)(unsafe.Add(a, uint32(y)+8)) = uint8(iE)
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = aJ
	*(*int32)(unsafe.Add(a, uint32(y))) = eo
	es = iE
	goto aG
cT:
	em = cx
	goto cU
cV:
	en = em
	goto cW
bB:
	*(*int32)(unsafe.Add(a, uint32(iA))) = 7
	er = 0
	goto S
f0:
	ep = cx
	goto f1
f2:
	eq = ep
	goto f3
cX:
	cy = iH
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pC = *(*int32)(unsafe.Add(a, uint32(cy)+64))
	*(*int32)(unsafe.Add(a, uint32(cy)+64)) = pC - 1
	iI = *(*int32)(unsafe.Add(a, uint32(cy)+8))
	if iI != 0 {
		cy = iI
		goto f4
	}
	goto cY
cZ:
	m.StepsLeft = b - 1
	Fn1062(m, et)
	a = m.M
	b = m.StepsLeft
	goto c0
c1:
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
	goto c2
c3:
	pG = *(*int32)(unsafe.Add(a, uint32(c)+600))
	pH = *(*int32)(unsafe.Add(a, uint32(pG)))
	if pH == 1953460082 {
		goto n
	}
	goto c4
c6:
	*(*int32)(unsafe.Add(a, uint32(l4))) = eu
	goto u
c7:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto v
c8:
	iN = *(*int32)(unsafe.Add(a, uint32(i)+4))
	iO = X + 8
	m.StepsLeft = b - 1
	iP = Fn8891(m, iN+20, ew, X+4, iO)
	a = m.M
	b = m.StepsLeft
	if iP == -1 {
		goto f5
	}
	pU = *(*int32)(unsafe.Add(a, uint32(X)+8))
	pV = *(*int32)(unsafe.Add(a, uint32(i+12)))
	pW = *(*int32)(unsafe.Add(a, uint32(i+16)))
	m.StepsLeft = b - 1
	pX = Fn8846(m, iN, iP, pU, -1, pV, pW, 0, ev, o)
	a = m.M
	b = m.StepsLeft
	goto v
bE:
	*(*int32)(unsafe.Add(a, uint32(o))) = 2
	goto v
f5:
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = l1
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(i)+92)))
	if pM == 0 {
		goto bE
	}
	m.StepsLeft = b - 1
	pN = Fn8856(m, i, iO, X+12, o)
	a = m.M
	b = m.StepsLeft
	pO = *(*int32)(unsafe.Add(a, uint32(o)))
	if 0 < pO {
		goto bE
	}
	pP = *(*int32)(unsafe.Add(a, uint32(X)+12))
	pQ = *(*int32)(unsafe.Add(a, uint32(X)+8))
	pR = *(*int32)(unsafe.Add(a, uint32(i+12)))
	pS = *(*int32)(unsafe.Add(a, uint32(i+16)))
	m.StepsLeft = b - 1
	pT = Fn8846(m, pN, pP, pQ, -1, pR, pS, 0, ev, o)
	a = m.M
	b = m.StepsLeft
	goto v
U:
	goto de
aH:
	p4 = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	iS = 0
	m.StepsLeft = b - 1
	p5 = Fn8438(m, aK, aA+p4+1, iS, o)
	a = m.M
	b = m.StepsLeft
	if p5 == iS {
		goto U
	}
	iT = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	iU = *(*int32)(unsafe.Add(a, uint32(aK)))
	if 0 < aA {
		goto f6
	}
	i4 = iU
	i5 = iT
f7:
	i6 = aA + i5
	*(*int32)(unsafe.Add(a, uint32(aK)+52)) = i6
	qb = 0
	*(*uint8)(unsafe.Add(a, uint32(i6+i4))) = uint8(qb)
	goto U
da:
	iQ = int32(*(*uint16)(unsafe.Add(a, uint32(cB))))
	if iQ != 0 {
		cC = iQ
		iR = bL
		goto db
	}
	goto aH
dc:
	p3 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cC)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(p3)>>(uint(cC)%32))&1 != 0 {
		cB = cB + 2
		bL = iR
		goto c9
	}
	goto dd
f6:
	ey = iU + iT
	if aA&1 != 0 {
		goto f8
	}
	iX = cA
	iY = ey
	iZ = aA
f9:
	if aA != 1 {
		goto ga
	}
gb:
	p9 = *(*int32)(unsafe.Add(a, uint32(aK)+52))
	qa = *(*int32)(unsafe.Add(a, uint32(aK)))
	i4 = qa
	i5 = p9
	goto f7
f8:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(cA))))
	if uint32(cD) <= 127 {
		goto gc
	}
gd:
	iV = 0
ge:
	*(*uint8)(unsafe.Add(a, uint32(ey))) = uint8(iV)
	iW = 1
	iX = cA + 2
	iY = ey + iW
	iZ = aA - iW
	goto f9
gc:
	p6 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cD)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(p6)>>(uint(cD)%32))&1 != 0 {
		iV = cD
		goto ge
	}
	goto gd
ga:
	cE = iX
	cF = iY
	i0 = iZ + 2
gf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cG = int32(*(*uint16)(unsafe.Add(a, uint32(cE))))
	if uint32(cG) <= 127 {
		goto gg
	}
gh:
	i1 = 0
gi:
	*(*uint8)(unsafe.Add(a, uint32(cF))) = uint8(i1)
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(cE+2))))
	if uint32(cH) <= 127 {
		goto gj
	}
gk:
	i2 = 0
gl:
	*(*uint8)(unsafe.Add(a, uint32(cF+1))) = uint8(i2)
	ez = 2
	i3 = i0 - ez
	if ez < i3 {
		cE = cE + 4
		cF = cF + ez
		i0 = i3
		goto gf
	}
	goto gb
gg:
	p7 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cG)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(p7)>>(uint(cG)%32))&1 != 0 {
		i1 = cG
		goto gi
	}
	goto gh
gj:
	p8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cH)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(p8)>>(uint(cH)%32))&1 != 0 {
		i2 = cH
		goto gl
	}
	goto gk
df:
	jb = base.B2i32(-1 <= cK)
	goto dg
dh:
	*(*int32)(unsafe.Add(a, uint32(o))) = 1
	goto c
di:
	m.StepsLeft = b - 1
	qj = Fn1018(m, aV)
	a = m.M
	b = m.StepsLeft
	Z = qj
	goto dj
dk:
	qk = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if !(qk-bM <= Z) {
		jd = Z + bM
		*(*int32)(unsafe.Add(a, uint32(L)+52)) = jd
		ql = 0
		*(*uint8)(unsafe.Add(a, uint32(jd+eB))) = uint8(ql)
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(o))) = 5
	goto c
aI:
	jf = 0
	m.StepsLeft = b - 1
	qs = Fn8438(m, L, Z+bM+1, jf, o)
	a = m.M
	b = m.StepsLeft
	if qs == jf {
		goto c
	}
	if Z != 0 {
		goto gm
	}
gn:
	qv = *(*int32)(unsafe.Add(a, uint32(L)+52))
	jg = qv + Z
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = jg
	qw = *(*int32)(unsafe.Add(a, uint32(L)))
	qx = 0
	*(*uint8)(unsafe.Add(a, uint32(qw+jg))) = uint8(qx)
	goto c
gm:
	qt = *(*int32)(unsafe.Add(a, uint32(L)))
	qu = *(*int32)(unsafe.Add(a, uint32(L)+52))
	base.MemoryCopy(m, qt+qu, aV, Z)
	goto gn
dl:
	bN = 0
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = bN
	qy = *(*int32)(unsafe.Add(a, uint32(c)+600))
	*(*uint8)(unsafe.Add(a, uint32(qy))) = uint8(bN)
	qz = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if bN < qz {
		aB = bN
		bc = bN
		goto bF
	}
	qA = *(*int32)(unsafe.Add(a, uint32(i)+12))
	eD = *(*int32)(unsafe.Add(a, uint32(qA)))
	if eD == 0 {
		goto gp
	}
	m.StepsLeft = b - 1
	qB = Fn1018(m, eD)
	a = m.M
	b = m.StepsLeft
	aB = eD
	bc = qB
bF:
	N = c + 600
	bd = c + 260
	eE = m.G0
	aa = eE + -64
	m.G0 = aa
	qC = *(*int32)(unsafe.Add(a, uint32(bd)))
	if 0 < qC {
		goto h
	}
	ji = 0
	if aB|base.B2i32(bc == ji) != 0 {
		goto gq
	}
	jj = ji
gr:
	if jj == 0 {
		goto gs
	}
	if bc < 0 {
		goto gt
	}
	ab = bc
gu:
	if ab <= 0 {
		goto h
	}
	eF = *(*int32)(unsafe.Add(a, uint32(N)))
	bO = *(*int32)(unsafe.Add(a, uint32(N)+52))
	jk = eF + bO
	if jk == aB {
		goto gv
	}
	if base.B2i32(uint32(aB) < uint32(eF))|base.B2i32(uint32(jk) <= uint32(aB)) != 0 {
		goto bG
	}
	qG = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if ab < qG-bO {
		goto bG
	}
	eG = 0
	*(*int32)(unsafe.Add(a, uint32(aa)+60)) = eG
	*(*int32)(unsafe.Add(a, uint32(aa)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(aa)+16)) = uint16(eG)
	*(*int32)(unsafe.Add(a, uint32(aa)+8)) = eE + -47
	m.StepsLeft = b - 1
	qH = Fn8440(m, eE+-56, aB, ab, bd)
	a = m.M
	b = m.StepsLeft
	qI = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	qJ = *(*int32)(unsafe.Add(a, uint32(aa)+60))
	m.StepsLeft = b - 1
	qK = Fn8440(m, N, qI, qJ, bd)
	a = m.M
	b = m.StepsLeft
	qL = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+16)))
	if qL == eG {
		goto h
	}
	jm = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	if jm == 25542640 {
		goto h
	}
	m.StepsLeft = b - 1
	Fn1062(m, jm)
	a = m.M
	b = m.StepsLeft
h:
	m.G0 = aa - -64
	goto dm
gp:
	jh = 0
	aB = jh
	bc = jh
	goto bF
gq:
	jj = base.B2i32(-1 <= bc)
	goto gr
gs:
	*(*int32)(unsafe.Add(a, uint32(bd))) = 1
	goto h
gt:
	m.StepsLeft = b - 1
	qD = Fn1018(m, aB)
	a = m.M
	b = m.StepsLeft
	ab = qD
	goto gu
gv:
	qE = *(*int32)(unsafe.Add(a, uint32(N)+4))
	if !(qE-bO <= ab) {
		jl = ab + bO
		*(*int32)(unsafe.Add(a, uint32(N)+52)) = jl
		qF = 0
		*(*uint8)(unsafe.Add(a, uint32(jl+eF))) = uint8(qF)
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 5
	goto h
bG:
	jn = 0
	m.StepsLeft = b - 1
	qM = Fn8438(m, N, ab+bO+1, jn, bd)
	a = m.M
	b = m.StepsLeft
	if qM == jn {
		goto h
	}
	if ab != 0 {
		goto gw
	}
gx:
	qP = *(*int32)(unsafe.Add(a, uint32(N)+52))
	jo = qP + ab
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = jo
	qQ = *(*int32)(unsafe.Add(a, uint32(N)))
	qR = 0
	*(*uint8)(unsafe.Add(a, uint32(qQ+jo))) = uint8(qR)
	goto h
gw:
	qN = *(*int32)(unsafe.Add(a, uint32(N)))
	qO = *(*int32)(unsafe.Add(a, uint32(N)+52))
	base.MemoryCopy(m, qN+qO, aB, ab)
	goto gx
bH:
	m.StepsLeft = b - 1
	Fn8866(m, jp, i, c+376, c+544)
	a = m.M
	b = m.StepsLeft
	goto N
dn:
	jp = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if bP == 0 {
		goto bH
	}
	qT = *(*int32)(unsafe.Add(a, uint32(c)+544))
	eH = 0
	if bP == eH {
		eL = eH
		goto bI
	}
	eI = jp
	eJ = qT
	jq = bP
gy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(eI))))
	js = int32(*(*uint8)(unsafe.Add(a, uint32(eJ))))
	if jr == js {
		goto gz
	}
	eL = jr - js
bI:
	if eL == 0 {
		goto bH
	}
	goto do
gz:
	eK = 1
	jt = jq - eK
	if jt != 0 {
		eI = eI + eK
		eJ = eJ + eK
		jq = jt
		goto gy
	}
	eL = eH
	goto bI
V:
	eU = eT
	goto aM
aJ:
	if aL <= 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	eQ = Fn1061(m, aL)
	a = m.M
	b = m.StepsLeft
	if eQ == 0 {
		goto bJ
	}
	if eM < 0 {
		goto bK
	}
	if cL < be {
		goto gA
	}
	eR = be
gB:
	if eR < aL {
		goto gC
	}
	eS = aL
gD:
	if eS == 0 {
		goto bK
	}
	qY = *(*int32)(unsafe.Add(a, uint32(z)))
	base.MemoryCopy(m, eQ, qY, eS)
bK:
	qZ = int32(*(*uint8)(unsafe.Add(a, uint32(z)+8)))
	if qZ == 0 {
		goto bL
	}
	jy = *(*int32)(unsafe.Add(a, uint32(z)))
	if jy == 25542640 {
		goto bL
	}
	m.StepsLeft = b - 1
	Fn1062(m, jy)
	a = m.M
	b = m.StepsLeft
bL:
	jz = 1
	*(*uint8)(unsafe.Add(a, uint32(z)+8)) = uint8(jz)
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = aL
	*(*int32)(unsafe.Add(a, uint32(z))) = eQ
	eU = jz
	goto aM
dp:
	eO = cL
	goto dq
dr:
	eP = eO
	goto ds
bJ:
	*(*int32)(unsafe.Add(a, uint32(jv))) = 7
	eT = 0
	goto V
gA:
	eR = cL
	goto gB
gC:
	eS = eR
	goto gD
dt:
	cM = jC
gE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(cM)+64))
	*(*int32)(unsafe.Add(a, uint32(cM)+64)) = q2 - 1
	jD = *(*int32)(unsafe.Add(a, uint32(cM)+8))
	if jD != 0 {
		cM = jD
		goto gE
	}
	goto du
dv:
	m.StepsLeft = b - 1
	Fn1062(m, eV)
	a = m.M
	b = m.StepsLeft
	goto dw
dx:
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	goto dy
dz:
	q6 = *(*int32)(unsafe.Add(a, uint32(c)+600))
	q7 = *(*int32)(unsafe.Add(a, uint32(q6)))
	if q7 == 1953460082 {
		goto n
	}
	goto dA
X:
	e4 = e3
	goto aQ
aN:
	if aM <= 0 {
		goto bM
	}
	m.StepsLeft = b - 1
	e0 = Fn1061(m, aM)
	a = m.M
	b = m.StepsLeft
	if e0 == 0 {
		goto bM
	}
	if eW < 0 {
		goto bN
	}
	if cO < bg {
		goto gF
	}
	e1 = bg
gG:
	if e1 < aM {
		goto gH
	}
	e2 = aM
gI:
	if e2 == 0 {
		goto bN
	}
	re = *(*int32)(unsafe.Add(a, uint32(A)))
	base.MemoryCopy(m, e0, re, e2)
bN:
	rf = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	if rf == 0 {
		goto bO
	}
	jM = *(*int32)(unsafe.Add(a, uint32(A)))
	if jM == 25542640 {
		goto bO
	}
	m.StepsLeft = b - 1
	Fn1062(m, jM)
	a = m.M
	b = m.StepsLeft
bO:
	jN = 1
	*(*uint8)(unsafe.Add(a, uint32(A)+8)) = uint8(jN)
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = aM
	*(*int32)(unsafe.Add(a, uint32(A))) = e0
	e4 = jN
	goto aQ
dB:
	eY = cO
	goto dC
dD:
	eZ = eY
	goto dE
bM:
	*(*int32)(unsafe.Add(a, uint32(jJ))) = 7
	e3 = 0
	goto X
gF:
	e1 = cO
	goto gG
gH:
	e2 = e1
	goto gI
Y:
	fd = fc
	goto aV
aS:
	if aN <= 0 {
		goto bP
	}
	m.StepsLeft = b - 1
	e9 = Fn1061(m, aN)
	a = m.M
	b = m.StepsLeft
	if e9 == 0 {
		goto bP
	}
	if e5 < 0 {
		goto bQ
	}
	if cP < bi {
		goto gJ
	}
	fa = bi
gK:
	if fa < aN {
		goto gL
	}
	fb = aN
gM:
	if fb == 0 {
		goto bQ
	}
	rn = *(*int32)(unsafe.Add(a, uint32(B)))
	base.MemoryCopy(m, e9, rn, fb)
bQ:
	ro = int32(*(*uint8)(unsafe.Add(a, uint32(B)+8)))
	if ro == 0 {
		goto bR
	}
	jU = *(*int32)(unsafe.Add(a, uint32(B)))
	if jU == 25542640 {
		goto bR
	}
	m.StepsLeft = b - 1
	Fn1062(m, jU)
	a = m.M
	b = m.StepsLeft
bR:
	jV = 1
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(jV)
	*(*int32)(unsafe.Add(a, uint32(B)+4)) = aN
	*(*int32)(unsafe.Add(a, uint32(B))) = e9
	fd = jV
	goto aV
dF:
	e7 = cP
	goto dG
dH:
	e8 = e7
	goto dI
bP:
	*(*int32)(unsafe.Add(a, uint32(jR))) = 7
	fc = 0
	goto Y
gJ:
	fa = cP
	goto gK
gL:
	fb = fa
	goto gM
F:
	vl = *(*int32)(unsafe.Add(a, uint32(l4)))
	if 0 < vl {
		goto ai
	}
	if bZ == 0 {
		goto gN
	}
gO:
	H = c + 600
	vm = *(*int32)(unsafe.Add(a, uint32(c)+540))
	aT = vm + 1
	mt = 0
	mu = c + 260
	vn = *(*int32)(unsafe.Add(a, uint32(mu)))
	if mt < vn {
		gP = mt
		goto al
	}
	bx = *(*int32)(unsafe.Add(a, uint32(H)+4))
	if aT <= bx {
		gP = 1
		goto al
	}
	gI = *(*int32)(unsafe.Add(a, uint32(H)+52))
	du = gI + 1
	by = aT + bx
	if base.B2i32(by <= aT)|base.B2i32(by <= 0) != 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	gJ = Fn1061(m, by)
	a = m.M
	b = m.StepsLeft
	if gJ == 0 {
		goto bS
	}
	if gI < 0 {
		goto bT
	}
	if du < bx {
		goto gP
	}
	gK = bx
gQ:
	if gK < by {
		goto gR
	}
	gL = by
gS:
	if gL == 0 {
		goto bT
	}
	vo = *(*int32)(unsafe.Add(a, uint32(H)))
	base.MemoryCopy(m, gJ, vo, gL)
bT:
	vp = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if vp == 0 {
		goto bU
	}
	mv = *(*int32)(unsafe.Add(a, uint32(H)))
	if mv == 25542640 {
		goto bU
	}
	m.StepsLeft = b - 1
	Fn1062(m, mv)
	a = m.M
	b = m.StepsLeft
bU:
	mw = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(mw)
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = by
	*(*int32)(unsafe.Add(a, uint32(H))) = gJ
	gQ = mw
bV:
	if gQ == 0 {
		goto bW
	}
	mz = *(*int32)(unsafe.Add(a, uint32(c)+540))
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = mz
	mA = mz + 1
	if mA == 0 {
		goto bW
	}
	vs = *(*int32)(unsafe.Add(a, uint32(c)+600))
	vt = *(*int32)(unsafe.Add(a, uint32(c)+488))
	base.MemoryCopy(m, vs, vt, mA)
bW:
	vu = *(*int32)(unsafe.Add(a, uint32(c)+256))
	if vu != 0 {
		goto gT
	}
	u = c + 600
	b8 = 8572878
	bB = 1
	b9 = c + 260
	g6 = m.G0
	as = g6 + -64
	m.G0 = as
	wt = *(*int32)(unsafe.Add(a, uint32(b9)))
	if 0 < wt {
		f = u
		goto o
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(u)))
	ca = *(*int32)(unsafe.Add(a, uint32(u)+52))
	mZ = g7 + ca
	if mZ == b8 {
		goto gU
	}
	if base.B2i32(uint32(b8) < uint32(g7))|base.B2i32(uint32(mZ) <= uint32(b8)) != 0 {
		goto bX
	}
	ww = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bB < ww-ca {
		goto bX
	}
	g8 = 0
	*(*int32)(unsafe.Add(a, uint32(as)+60)) = g8
	*(*int32)(unsafe.Add(a, uint32(as)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(as)+16)) = uint16(g8)
	*(*int32)(unsafe.Add(a, uint32(as)+8)) = g6 + -47
	m.StepsLeft = b - 1
	wx = Fn8440(m, g6+-56, b8, bB, b9)
	a = m.M
	b = m.StepsLeft
	wy = *(*int32)(unsafe.Add(a, uint32(as)+8))
	wz = *(*int32)(unsafe.Add(a, uint32(as)+60))
	m.StepsLeft = b - 1
	g9 = Fn8440(m, u, wy, wz, b9)
	a = m.M
	b = m.StepsLeft
	wA = int32(*(*uint8)(unsafe.Add(a, uint32(as)+16)))
	if wA == g8 {
		f = g9
		goto o
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if m1 == 25542640 {
		f = g9
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, m1)
	a = m.M
	b = m.StepsLeft
	f = g9
o:
	m.G0 = as - -64
	if l2 != 0 {
		goto gV
	}
	cb = 0
gW:
	v = c + 260
	ha = m.G0
	at = ha + -64
	m.G0 = at
	wI = *(*int32)(unsafe.Add(a, uint32(v)))
	if 0 < wI {
		g = f
		goto i
	}
	m4 = 0
	if l2|base.B2i32(cb == m4) != 0 {
		goto gX
	}
	m5 = m4
gY:
	if m5 == 0 {
		goto gZ
	}
	if cb < 0 {
		goto g0
	}
	au = cb
g1:
	if au <= 0 {
		g = f
		goto i
	}
	hb = *(*int32)(unsafe.Add(a, uint32(f)))
	cc = *(*int32)(unsafe.Add(a, uint32(f)+52))
	m6 = hb + cc
	if m6 == l2 {
		goto g2
	}
	if base.B2i32(uint32(l2) < uint32(hb))|base.B2i32(uint32(m6) <= uint32(l2)) != 0 {
		goto bY
	}
	wM = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if au < wM-cc {
		goto bY
	}
	hc = 0
	*(*int32)(unsafe.Add(a, uint32(at)+60)) = hc
	*(*int32)(unsafe.Add(a, uint32(at)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(at)+16)) = uint16(hc)
	*(*int32)(unsafe.Add(a, uint32(at)+8)) = ha + -47
	m.StepsLeft = b - 1
	wN = Fn8440(m, ha+-56, l2, au, v)
	a = m.M
	b = m.StepsLeft
	wO = *(*int32)(unsafe.Add(a, uint32(at)+8))
	wP = *(*int32)(unsafe.Add(a, uint32(at)+60))
	m.StepsLeft = b - 1
	hd = Fn8440(m, f, wO, wP, v)
	a = m.M
	b = m.StepsLeft
	wQ = int32(*(*uint8)(unsafe.Add(a, uint32(at)+16)))
	if wQ == hc {
		g = hd
		goto i
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(at)+8))
	if m8 == 25542640 {
		g = hd
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, m8)
	a = m.M
	b = m.StepsLeft
	g = hd
i:
	m.G0 = at - -64
	cd = 8573152
	bC = 1
	he = m.G0
	av = he + -64
	m.G0 = av
	wX = *(*int32)(unsafe.Add(a, uint32(v)))
	if 0 < wX {
		r = g
		goto p
	}
	hf = *(*int32)(unsafe.Add(a, uint32(g)))
	ce = *(*int32)(unsafe.Add(a, uint32(g)+52))
	nb = hf + ce
	if nb == cd {
		goto g3
	}
	if base.B2i32(uint32(cd) < uint32(hf))|base.B2i32(uint32(nb) <= uint32(cd)) != 0 {
		goto bZ
	}
	w0 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bC < w0-ce {
		goto bZ
	}
	hg = 0
	*(*int32)(unsafe.Add(a, uint32(av)+60)) = hg
	*(*int32)(unsafe.Add(a, uint32(av)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(av)+16)) = uint16(hg)
	*(*int32)(unsafe.Add(a, uint32(av)+8)) = he + -47
	m.StepsLeft = b - 1
	w1 = Fn8440(m, he+-56, cd, bC, v)
	a = m.M
	b = m.StepsLeft
	w2 = *(*int32)(unsafe.Add(a, uint32(av)+8))
	w3 = *(*int32)(unsafe.Add(a, uint32(av)+60))
	m.StepsLeft = b - 1
	hh = Fn8440(m, g, w2, w3, v)
	a = m.M
	b = m.StepsLeft
	w4 = int32(*(*uint8)(unsafe.Add(a, uint32(av)+16)))
	if w4 == hg {
		r = hh
		goto p
	}
	nd = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if nd == 25542640 {
		r = hh
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, nd)
	a = m.M
	b = m.StepsLeft
	r = hh
p:
	m.G0 = av - -64
	a2 = *(*int32)(unsafe.Add(a, uint32(c)+712))
	dw = *(*int32)(unsafe.Add(a, uint32(c)+764))
	hi = m.G0
	aw = hi + -64
	m.G0 = aw
	xb = *(*int32)(unsafe.Add(a, uint32(v)))
	if 0 < xb {
		goto j
	}
	ng = 0
	if a2|base.B2i32(dw == ng) != 0 {
		goto g4
	}
	nh = ng
g5:
	if nh == 0 {
		goto g6
	}
	if dw < 0 {
		goto g7
	}
	ax = dw
g8:
	if ax <= 0 {
		goto j
	}
	hj = *(*int32)(unsafe.Add(a, uint32(r)))
	cf = *(*int32)(unsafe.Add(a, uint32(r)+52))
	ni = hj + cf
	if ni == a2 {
		goto g9
	}
	if base.B2i32(uint32(a2) < uint32(hj))|base.B2i32(uint32(ni) <= uint32(a2)) != 0 {
		goto b0
	}
	xf = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if ax < xf-cf {
		goto b0
	}
	hk = 0
	*(*int32)(unsafe.Add(a, uint32(aw)+60)) = hk
	*(*int32)(unsafe.Add(a, uint32(aw)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(aw)+16)) = uint16(hk)
	*(*int32)(unsafe.Add(a, uint32(aw)+8)) = hi + -47
	m.StepsLeft = b - 1
	xg = Fn8440(m, hi+-56, a2, ax, v)
	a = m.M
	b = m.StepsLeft
	xh = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	xi = *(*int32)(unsafe.Add(a, uint32(aw)+60))
	m.StepsLeft = b - 1
	xj = Fn8440(m, r, xh, xi, v)
	a = m.M
	b = m.StepsLeft
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(aw)+16)))
	if xk == hk {
		goto j
	}
	nk = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if nk == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, nk)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = aw - -64
	goto ai
dJ:
	*(*int32)(unsafe.Add(a, uint32(l4))) = fe
	goto a
dK:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto w
dL:
	jY = *(*int32)(unsafe.Add(a, uint32(j)+4))
	jZ = ac + 8
	m.StepsLeft = b - 1
	j0 = Fn8891(m, jY+20, ff, ac+4, jZ)
	a = m.M
	b = m.StepsLeft
	if j0 == -1 {
		goto ha
	}
	rC = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	rD = *(*int32)(unsafe.Add(a, uint32(j+12)))
	rE = *(*int32)(unsafe.Add(a, uint32(j+16)))
	m.StepsLeft = b - 1
	rF = Fn8846(m, jY, j0, rC, -1, rD, rE, 0, aW, k)
	a = m.M
	b = m.StepsLeft
	goto w
b1:
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	goto w
ha:
	*(*int32)(unsafe.Add(a, uint32(ac)+8)) = l1
	ru = int32(*(*uint8)(unsafe.Add(a, uint32(j)+92)))
	if ru == 0 {
		goto b1
	}
	m.StepsLeft = b - 1
	rv = Fn8856(m, j, jZ, ac+12, k)
	a = m.M
	b = m.StepsLeft
	rw = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < rw {
		goto b1
	}
	rx = *(*int32)(unsafe.Add(a, uint32(ac)+12))
	ry = *(*int32)(unsafe.Add(a, uint32(ac)+8))
	rz = *(*int32)(unsafe.Add(a, uint32(j+12)))
	rA = *(*int32)(unsafe.Add(a, uint32(j+16)))
	m.StepsLeft = b - 1
	rB = Fn8846(m, rv, rx, ry, -1, rz, rA, 0, aW, k)
	a = m.M
	b = m.StepsLeft
	goto w
dM:
	*(*int32)(unsafe.Add(a, uint32(k))) = 1
	goto x
dN:
	j3 = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	j4 = ad + 8
	m.StepsLeft = b - 1
	j5 = Fn8891(m, j3+20, fg, ad+4, j4)
	a = m.M
	b = m.StepsLeft
	if j5 == -1 {
		goto hb
	}
	rR = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	rS = *(*int32)(unsafe.Add(a, uint32(c+388)))
	rT = *(*int32)(unsafe.Add(a, uint32(c+392)))
	m.StepsLeft = b - 1
	rU = Fn8846(m, j3, j5, rR, -1, rS, rT, 0, j2, k)
	a = m.M
	b = m.StepsLeft
	goto x
b2:
	*(*int32)(unsafe.Add(a, uint32(k))) = 2
	goto x
hb:
	*(*int32)(unsafe.Add(a, uint32(ad)+8)) = j1
	rJ = int32(*(*uint8)(unsafe.Add(a, uint32(aW)+92)))
	if rJ == 0 {
		goto b2
	}
	m.StepsLeft = b - 1
	rK = Fn8856(m, aW, j4, ad+12, k)
	a = m.M
	b = m.StepsLeft
	rL = *(*int32)(unsafe.Add(a, uint32(k)))
	if 0 < rL {
		goto b2
	}
	rM = *(*int32)(unsafe.Add(a, uint32(ad)+12))
	rN = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	rO = *(*int32)(unsafe.Add(a, uint32(c+388)))
	rP = *(*int32)(unsafe.Add(a, uint32(c+392)))
	m.StepsLeft = b - 1
	rQ = Fn8846(m, rK, rM, rN, -1, rO, rP, 0, j2, k)
	a = m.M
	b = m.StepsLeft
	goto x
dO:
	fh = 0
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = fh
	rX = *(*int32)(unsafe.Add(a, uint32(c)+488))
	*(*uint8)(unsafe.Add(a, uint32(rX))) = uint8(fh)
	O = c + 488
	bQ = 8409831
	bk = 4
	fi = m.G0
	ae = fi + -64
	m.G0 = ae
	rY = *(*int32)(unsafe.Add(a, uint32(k)))
	if fh < rY {
		goto q
	}
	fj = *(*int32)(unsafe.Add(a, uint32(O)))
	bR = *(*int32)(unsafe.Add(a, uint32(O)+52))
	j6 = fj + bR
	if j6 == bQ {
		goto hc
	}
	if base.B2i32(uint32(bQ) < uint32(fj))|base.B2i32(uint32(j6) <= uint32(bQ)) != 0 {
		goto b3
	}
	r1 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if bk < r1-bR {
		goto b3
	}
	fk = 0
	*(*int32)(unsafe.Add(a, uint32(ae)+60)) = fk
	*(*int32)(unsafe.Add(a, uint32(ae)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ae)+16)) = uint16(fk)
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = fi + -47
	m.StepsLeft = b - 1
	r2 = Fn8440(m, fi+-56, bQ, bk, k)
	a = m.M
	b = m.StepsLeft
	r3 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	r4 = *(*int32)(unsafe.Add(a, uint32(ae)+60))
	m.StepsLeft = b - 1
	r5 = Fn8440(m, O, r3, r4, k)
	a = m.M
	b = m.StepsLeft
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if r6 == fk {
		goto q
	}
	j8 = *(*int32)(unsafe.Add(a, uint32(ae)+8))
	if j8 == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, j8)
	a = m.M
	b = m.StepsLeft
q:
	m.G0 = ae - -64
	goto E
hc:
	rZ = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if !(rZ-bR <= bk) {
		j7 = bk + bR
		*(*int32)(unsafe.Add(a, uint32(O)+52)) = j7
		r0 = 0
		*(*uint8)(unsafe.Add(a, uint32(j7+fj))) = uint8(r0)
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(k))) = 5
	goto q
b3:
	j9 = 0
	m.StepsLeft = b - 1
	r7 = Fn8438(m, O, bR+5, j9, k)
	a = m.M
	b = m.StepsLeft
	if r7 == j9 {
		goto q
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(O)))
	r9 = *(*int32)(unsafe.Add(a, uint32(O)+52))
	base.MemoryCopy(m, r8+r9, bQ, bk)
	sa = *(*int32)(unsafe.Add(a, uint32(O)+52))
	ka = sa + bk
	*(*int32)(unsafe.Add(a, uint32(O)+52)) = ka
	sb = *(*int32)(unsafe.Add(a, uint32(O)))
	sc = 0
	*(*uint8)(unsafe.Add(a, uint32(sb+ka))) = uint8(sc)
	goto q
Z:
	goto dU
aW:
	sp = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	kh = 0
	m.StepsLeft = b - 1
	sq = Fn8438(m, aX, aC+sp+1, kh, bl)
	a = m.M
	b = m.StepsLeft
	if sq == kh {
		goto Z
	}
	ki = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	kj = *(*int32)(unsafe.Add(a, uint32(aX)))
	if 0 < aC {
		goto hd
	}
	kt = kj
	ku = ki
he:
	kv = aC + ku
	*(*int32)(unsafe.Add(a, uint32(aX)+52)) = kv
	sw = 0
	*(*uint8)(unsafe.Add(a, uint32(kv+kt))) = uint8(sw)
	goto Z
dQ:
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(cU))))
	if kf != 0 {
		cV = kf
		kg = bS
		goto dR
	}
	goto aW
dS:
	so = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cV)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(so)>>(uint(cV)%32))&1 != 0 {
		cU = cU + 2
		bS = kg
		goto dP
	}
	goto dT
hd:
	fm = kj + ki
	if aC&1 != 0 {
		goto hf
	}
	km = cT
	kn = fm
	ko = aC
hg:
	if aC != 1 {
		goto hh
	}
hi:
	su = *(*int32)(unsafe.Add(a, uint32(aX)+52))
	sv = *(*int32)(unsafe.Add(a, uint32(aX)))
	kt = sv
	ku = su
	goto he
hf:
	cW = int32(*(*uint16)(unsafe.Add(a, uint32(cT))))
	if uint32(cW) <= 127 {
		goto hj
	}
hk:
	kk = 0
hl:
	*(*uint8)(unsafe.Add(a, uint32(fm))) = uint8(kk)
	kl = 1
	km = cT + 2
	kn = fm + kl
	ko = aC - kl
	goto hg
hj:
	sr = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cW)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(sr)>>(uint(cW)%32))&1 != 0 {
		kk = cW
		goto hl
	}
	goto hk
hh:
	cX = km
	cY = kn
	kp = ko + 2
hm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = int32(*(*uint16)(unsafe.Add(a, uint32(cX))))
	if uint32(cZ) <= 127 {
		goto hn
	}
ho:
	kq = 0
hp:
	*(*uint8)(unsafe.Add(a, uint32(cY))) = uint8(kq)
	c0 = int32(*(*uint16)(unsafe.Add(a, uint32(cX+2))))
	if uint32(c0) <= 127 {
		goto hq
	}
hr:
	kr = 0
hs:
	*(*uint8)(unsafe.Add(a, uint32(cY+1))) = uint8(kr)
	fn = 2
	ks = kp - fn
	if fn < ks {
		cX = cX + 4
		cY = cY + fn
		kp = ks
		goto hm
	}
	goto hi
hn:
	ss = *(*int32)(unsafe.Add(a, uint32(int32(uint32(cZ)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(ss)>>(uint(cZ)%32))&1 != 0 {
		kq = cZ
		goto hp
	}
	goto ho
hq:
	st = *(*int32)(unsafe.Add(a, uint32(int32(uint32(c0)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(st)>>(uint(c0)%32))&1 != 0 {
		kr = c0
		goto hs
	}
	goto hr
y:
	D = c + 600
	s7 = *(*int32)(unsafe.Add(a, uint32(c)+596))
	aO = s7 + 1
	kV = 0
	kW = c + 260
	s8 = *(*int32)(unsafe.Add(a, uint32(kW)))
	if kV < s8 {
		fQ = kV
		goto am
	}
	bn = *(*int32)(unsafe.Add(a, uint32(D)+4))
	if aO <= bn {
		fQ = 1
		goto am
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(D)+52))
	c7 = fJ + 1
	bo = aO + bn
	if base.B2i32(bo <= aO)|base.B2i32(bo <= 0) != 0 {
		goto b4
	}
	m.StepsLeft = b - 1
	fK = Fn1061(m, bo)
	a = m.M
	b = m.StepsLeft
	if fK == 0 {
		goto b4
	}
	if fJ < 0 {
		goto b5
	}
	if c7 < bn {
		goto ht
	}
	fL = bn
hu:
	if fL < bo {
		goto hv
	}
	fM = bo
hw:
	if fM == 0 {
		goto b5
	}
	s9 = *(*int32)(unsafe.Add(a, uint32(D)))
	base.MemoryCopy(m, fK, s9, fM)
b5:
	ta = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if ta == 0 {
		goto b6
	}
	kX = *(*int32)(unsafe.Add(a, uint32(D)))
	if kX == 25542640 {
		goto b6
	}
	m.StepsLeft = b - 1
	Fn1062(m, kX)
	a = m.M
	b = m.StepsLeft
b6:
	kY = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(kY)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(D))) = fK
	fR = kY
b7:
	if fR == 0 {
		goto ab
	}
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+596))
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = k1
	k2 = k1 + 1
	if k2 == 0 {
		goto ab
	}
	td = *(*int32)(unsafe.Add(a, uint32(c)+600))
	te = *(*int32)(unsafe.Add(a, uint32(c)+544))
	base.MemoryCopy(m, td, te, k2)
	goto ab
O:
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+100)))
	if s6 == 0 {
		goto b8
	}
	kU = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if kU == 25542640 {
		goto b8
	}
	m.StepsLeft = b - 1
	Fn1062(m, kU)
	a = m.M
	b = m.StepsLeft
b8:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = 0
	goto y
aa:
	s5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if s5 == 0 {
		goto O
	}
	kT = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if kT == 25542640 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, kT)
	a = m.M
	b = m.StepsLeft
	goto O
dX:
	if c5 == 0 {
		goto aa
	}
	sK = *(*int32)(unsafe.Add(a, uint32(c)+92))
	sL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fA = 0
	if c5 == fA {
		fE = fA
		goto b9
	}
	fB = sK
	fC = sL
	kG = c5
hx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(fB))))
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(fC))))
	if kH == kI {
		goto hy
	}
	fE = kH - kI
b9:
	if fE == 0 {
		goto aa
	}
	goto dY
hy:
	fD = 1
	kJ = kG - fD
	if kJ != 0 {
		fB = fB + fD
		fC = fC + fD
		kG = kJ
		goto hx
	}
	fE = fA
	goto b9
dZ:
	kL = base.B2i32(-1 <= c6)
	goto d0
d1:
	*(*int32)(unsafe.Add(a, uint32(bm))) = 1
	goto d
d2:
	m.StepsLeft = b - 1
	sO = Fn1018(m, C)
	a = m.M
	b = m.StepsLeft
	ag = sO
	goto d3
d4:
	sP = *(*int32)(unsafe.Add(a, uint32(P)+4))
	if !(sP-bU <= ag) {
		kN = ag + bU
		*(*int32)(unsafe.Add(a, uint32(P)+52)) = kN
		sQ = 0
		*(*uint8)(unsafe.Add(a, uint32(kN+fH))) = uint8(sQ)
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(bm))) = 5
	goto d
aZ:
	kP = 0
	m.StepsLeft = b - 1
	sX = Fn8438(m, P, ag+bU+1, kP, bm)
	a = m.M
	b = m.StepsLeft
	if sX == kP {
		goto d
	}
	if ag != 0 {
		goto hz
	}
hA:
	s0 = *(*int32)(unsafe.Add(a, uint32(P)+52))
	kQ = s0 + ag
	*(*int32)(unsafe.Add(a, uint32(P)+52)) = kQ
	s1 = *(*int32)(unsafe.Add(a, uint32(P)))
	s2 = 0
	*(*uint8)(unsafe.Add(a, uint32(s1+kQ))) = uint8(s2)
	goto d
hz:
	sY = *(*int32)(unsafe.Add(a, uint32(P)))
	sZ = *(*int32)(unsafe.Add(a, uint32(P)+52))
	base.MemoryCopy(m, sY+sZ, C, ag)
	goto hA
am:
	fR = fQ
	goto b7
b4:
	if aO <= 0 {
		goto ca
	}
	m.StepsLeft = b - 1
	fN = Fn1061(m, aO)
	a = m.M
	b = m.StepsLeft
	if fN == 0 {
		goto ca
	}
	if fJ < 0 {
		goto cb
	}
	if c7 < bn {
		goto hB
	}
	fO = bn
hC:
	if fO < aO {
		goto hD
	}
	fP = aO
hE:
	if fP == 0 {
		goto cb
	}
	tb = *(*int32)(unsafe.Add(a, uint32(D)))
	base.MemoryCopy(m, fN, tb, fP)
cb:
	tc = int32(*(*uint8)(unsafe.Add(a, uint32(D)+8)))
	if tc == 0 {
		goto cc
	}
	kZ = *(*int32)(unsafe.Add(a, uint32(D)))
	if kZ == 25542640 {
		goto cc
	}
	m.StepsLeft = b - 1
	Fn1062(m, kZ)
	a = m.M
	b = m.StepsLeft
cc:
	k0 = 1
	*(*uint8)(unsafe.Add(a, uint32(D)+8)) = uint8(k0)
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = aO
	*(*int32)(unsafe.Add(a, uint32(D))) = fN
	fR = k0
	goto b7
ht:
	fL = c7
	goto hu
hv:
	fM = fL
	goto hw
ca:
	*(*int32)(unsafe.Add(a, uint32(kW))) = 7
	fQ = 0
	goto am
hB:
	fO = c7
	goto hC
hD:
	fP = fO
	goto hE
d5:
	c8 = k3
hF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tg = *(*int32)(unsafe.Add(a, uint32(c8)+64))
	*(*int32)(unsafe.Add(a, uint32(c8)+64)) = tg - 1
	k4 = *(*int32)(unsafe.Add(a, uint32(c8)+8))
	if k4 != 0 {
		c8 = k4
		goto hF
	}
	goto d6
d7:
	m.StepsLeft = b - 1
	Fn1062(m, fS)
	a = m.M
	b = m.StepsLeft
	goto d8
d9:
	m.StepsLeft = b - 1
	Fn1062(m, c9)
	a = m.M
	b = m.StepsLeft
	goto ea
eb:
	tk = *(*int32)(unsafe.Add(a, uint32(l4)))
	if tk <= 0 {
		goto D
	}
	goto ec
ed:
	tm = *(*int32)(unsafe.Add(a, uint32(c)+204))
	le = tm
	goto eg
ef:
	fX = 1
	ld = la - fX
	if ld != 0 {
		fV = fV + fX
		fW = fW + fX
		la = ld
		goto ee
	}
	fY = fU
	goto a2
eh:
	lg = base.B2i32(-1 <= db)
	goto ei
ej:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 1
	goto e
ek:
	m.StepsLeft = b - 1
	tp = Fn1018(m, aY)
	a = m.M
	b = m.StepsLeft
	ai = tp
	goto el
em:
	tq = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if !(tq-bV <= ai) {
		li = ai + bV
		*(*int32)(unsafe.Add(a, uint32(Q)+52)) = li
		tr = 0
		*(*uint8)(unsafe.Add(a, uint32(li+f1))) = uint8(tr)
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(aP))) = 5
	goto e
a3:
	lk = 0
	m.StepsLeft = b - 1
	ty = Fn8438(m, Q, ai+bV+1, lk, aP)
	a = m.M
	b = m.StepsLeft
	if ty == lk {
		goto e
	}
	if ai != 0 {
		goto hG
	}
hH:
	tB = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	ll = tB + ai
	*(*int32)(unsafe.Add(a, uint32(Q)+52)) = ll
	tC = *(*int32)(unsafe.Add(a, uint32(Q)))
	tD = 0
	*(*uint8)(unsafe.Add(a, uint32(tC+ll))) = uint8(tD)
	goto e
hG:
	tz = *(*int32)(unsafe.Add(a, uint32(Q)))
	tA = *(*int32)(unsafe.Add(a, uint32(Q)+52))
	base.MemoryCopy(m, tz+tA, aY, ai)
	goto hH
ad:
	gb = ga
	goto a7
a4:
	if aQ <= 0 {
		goto cd
	}
	m.StepsLeft = b - 1
	f7 = Fn1061(m, aQ)
	a = m.M
	b = m.StepsLeft
	if f7 == 0 {
		goto cd
	}
	if f3 < 0 {
		goto ce
	}
	if dc < bp {
		goto hI
	}
	f8 = bp
hJ:
	if f8 < aQ {
		goto hK
	}
	f9 = aQ
hL:
	if f9 == 0 {
		goto ce
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(E)))
	base.MemoryCopy(m, f7, tJ, f9)
ce:
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(E)+8)))
	if tK == 0 {
		goto cf
	}
	lp = *(*int32)(unsafe.Add(a, uint32(E)))
	if lp == 25542640 {
		goto cf
	}
	m.StepsLeft = b - 1
	Fn1062(m, lp)
	a = m.M
	b = m.StepsLeft
cf:
	lq = 1
	*(*uint8)(unsafe.Add(a, uint32(E)+8)) = uint8(lq)
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = aQ
	*(*int32)(unsafe.Add(a, uint32(E))) = f7
	gb = lq
	goto a7
en:
	f5 = dc
	goto eo
ep:
	f6 = f5
	goto eq
cd:
	*(*int32)(unsafe.Add(a, uint32(aP))) = 7
	ga = 0
	goto ad
hI:
	f8 = dc
	goto hJ
hK:
	f9 = f8
	goto hL
ae:
	gk = gj
	goto bc
a9:
	if aR <= 0 {
		goto cg
	}
	m.StepsLeft = b - 1
	gg = Fn1061(m, aR)
	a = m.M
	b = m.StepsLeft
	if gg == 0 {
		goto cg
	}
	if gc < 0 {
		goto ch
	}
	if dd < br {
		goto hM
	}
	gh = br
hN:
	if gh < aR {
		goto hO
	}
	gi = aR
hP:
	if gi == 0 {
		goto ch
	}
	tS = *(*int32)(unsafe.Add(a, uint32(F)))
	base.MemoryCopy(m, gg, tS, gi)
ch:
	tT = int32(*(*uint8)(unsafe.Add(a, uint32(F)+8)))
	if tT == 0 {
		goto ci
	}
	lx = *(*int32)(unsafe.Add(a, uint32(F)))
	if lx == 25542640 {
		goto ci
	}
	m.StepsLeft = b - 1
	Fn1062(m, lx)
	a = m.M
	b = m.StepsLeft
ci:
	ly = 1
	*(*uint8)(unsafe.Add(a, uint32(F)+8)) = uint8(ly)
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = aR
	*(*int32)(unsafe.Add(a, uint32(F))) = gg
	gk = ly
	goto bc
er:
	ge = dd
	goto es
et:
	gf = ge
	goto eu
cg:
	*(*int32)(unsafe.Add(a, uint32(lu))) = 7
	gj = 0
	goto ae
hM:
	gh = dd
	goto hN
hO:
	gi = gh
	goto hP
ev:
	*(*int32)(unsafe.Add(a, uint32(l4))) = gl
	goto b
ew:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto z
ex:
	lB = *(*int32)(unsafe.Add(a, uint32(p)+4))
	lC = aj + 8
	m.StepsLeft = b - 1
	lD = Fn8891(m, lB+20, gm, aj+4, lC)
	a = m.M
	b = m.StepsLeft
	if lD == -1 {
		goto hQ
	}
	t7 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	t8 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	t9 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	m.StepsLeft = b - 1
	ua = Fn8846(m, lB, lD, t7, -1, t8, t9, 0, aZ, l)
	a = m.M
	b = m.StepsLeft
	goto z
cj:
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	goto z
hQ:
	*(*int32)(unsafe.Add(a, uint32(aj)+8)) = l1
	tZ = int32(*(*uint8)(unsafe.Add(a, uint32(p)+92)))
	if tZ == 0 {
		goto cj
	}
	m.StepsLeft = b - 1
	t0 = Fn8856(m, p, lC, aj+12, l)
	a = m.M
	b = m.StepsLeft
	t1 = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < t1 {
		goto cj
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(aj)+12))
	t3 = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	t4 = *(*int32)(unsafe.Add(a, uint32(p+12)))
	t5 = *(*int32)(unsafe.Add(a, uint32(p+16)))
	m.StepsLeft = b - 1
	t6 = Fn8846(m, t0, t2, t3, -1, t4, t5, 0, aZ, l)
	a = m.M
	b = m.StepsLeft
	goto z
ey:
	*(*int32)(unsafe.Add(a, uint32(l))) = 1
	goto A
ez:
	lG = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	lH = ak + 8
	m.StepsLeft = b - 1
	lI = Fn8891(m, lG+20, gn, ak+4, lH)
	a = m.M
	b = m.StepsLeft
	if lI == -1 {
		goto hR
	}
	um = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	un = *(*int32)(unsafe.Add(a, uint32(c+388)))
	uo = *(*int32)(unsafe.Add(a, uint32(c+392)))
	m.StepsLeft = b - 1
	up = Fn8846(m, lG, lI, um, -1, un, uo, 0, lF, l)
	a = m.M
	b = m.StepsLeft
	goto A
ck:
	*(*int32)(unsafe.Add(a, uint32(l))) = 2
	goto A
hR:
	*(*int32)(unsafe.Add(a, uint32(ak)+8)) = lE
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+92)))
	if ue == 0 {
		goto ck
	}
	m.StepsLeft = b - 1
	uf = Fn8856(m, aZ, lH, ak+12, l)
	a = m.M
	b = m.StepsLeft
	ug = *(*int32)(unsafe.Add(a, uint32(l)))
	if 0 < ug {
		goto ck
	}
	uh = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	ui = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	uj = *(*int32)(unsafe.Add(a, uint32(c+388)))
	uk = *(*int32)(unsafe.Add(a, uint32(c+392)))
	m.StepsLeft = b - 1
	ul = Fn8846(m, uf, uh, ui, -1, uj, uk, 0, lF, l)
	a = m.M
	b = m.StepsLeft
	goto A
eA:
	gp = 0
	*(*int32)(unsafe.Add(a, uint32(c)+540)) = gp
	us = *(*int32)(unsafe.Add(a, uint32(c)+488))
	*(*uint8)(unsafe.Add(a, uint32(us))) = uint8(gp)
	R = c + 488
	bW = 8409831
	bt = 4
	gq = m.G0
	al = gq + -64
	m.G0 = al
	ut = *(*int32)(unsafe.Add(a, uint32(l)))
	if gp < ut {
		goto r
	}
	gr = *(*int32)(unsafe.Add(a, uint32(R)))
	bX = *(*int32)(unsafe.Add(a, uint32(R)+52))
	lJ = gr + bX
	if lJ == bW {
		goto hS
	}
	if base.B2i32(uint32(bW) < uint32(gr))|base.B2i32(uint32(lJ) <= uint32(bW)) != 0 {
		goto cl
	}
	uw = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if bt < uw-bX {
		goto cl
	}
	gs = 0
	*(*int32)(unsafe.Add(a, uint32(al)+60)) = gs
	*(*int32)(unsafe.Add(a, uint32(al)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(al)+16)) = uint16(gs)
	*(*int32)(unsafe.Add(a, uint32(al)+8)) = gq + -47
	m.StepsLeft = b - 1
	ux = Fn8440(m, gq+-56, bW, bt, l)
	a = m.M
	b = m.StepsLeft
	uy = *(*int32)(unsafe.Add(a, uint32(al)+8))
	uz = *(*int32)(unsafe.Add(a, uint32(al)+60))
	m.StepsLeft = b - 1
	uA = Fn8440(m, R, uy, uz, l)
	a = m.M
	b = m.StepsLeft
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	if uB == gs {
		goto r
	}
	lL = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if lL == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, lL)
	a = m.M
	b = m.StepsLeft
r:
	m.G0 = al - -64
	goto H
hS:
	uu = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if !(uu-bX <= bt) {
		lK = bt + bX
		*(*int32)(unsafe.Add(a, uint32(R)+52)) = lK
		uv = 0
		*(*uint8)(unsafe.Add(a, uint32(lK+gr))) = uint8(uv)
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(l))) = 5
	goto r
cl:
	lM = 0
	m.StepsLeft = b - 1
	uC = Fn8438(m, R, bX+5, lM, l)
	a = m.M
	b = m.StepsLeft
	if uC == lM {
		goto r
	}
	uD = *(*int32)(unsafe.Add(a, uint32(R)))
	uE = *(*int32)(unsafe.Add(a, uint32(R)+52))
	base.MemoryCopy(m, uD+uE, bW, bt)
	uF = *(*int32)(unsafe.Add(a, uint32(R)+52))
	lN = uF + bt
	*(*int32)(unsafe.Add(a, uint32(R)+52)) = lN
	uG = *(*int32)(unsafe.Add(a, uint32(R)))
	uH = 0
	*(*uint8)(unsafe.Add(a, uint32(uG+lN))) = uint8(uH)
	goto r
af:
	goto eG
bd:
	uU = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	lU = 0
	m.StepsLeft = b - 1
	uV = Fn8438(m, a0, aE+uU+1, lU, bu)
	a = m.M
	b = m.StepsLeft
	if uV == lU {
		goto af
	}
	lV = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	lW = *(*int32)(unsafe.Add(a, uint32(a0)))
	if 0 < aE {
		goto hT
	}
	mb = lW
	mc = lV
hU:
	md = aE + mc
	*(*int32)(unsafe.Add(a, uint32(a0)+52)) = md
	u1 = 0
	*(*uint8)(unsafe.Add(a, uint32(md+mb))) = uint8(u1)
	goto af
eC:
	lS = int32(*(*uint16)(unsafe.Add(a, uint32(di))))
	if lS != 0 {
		dj = lS
		lT = bY
		goto eD
	}
	goto bd
eE:
	uT = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dj)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(uT)>>(uint(dj)%32))&1 != 0 {
		di = di + 2
		bY = lT
		goto eB
	}
	goto eF
hT:
	gu = lW + lV
	if aE&1 != 0 {
		goto hV
	}
	lZ = dh
	l5 = gu
	l6 = aE
hW:
	if aE != 1 {
		goto hX
	}
hY:
	uZ = *(*int32)(unsafe.Add(a, uint32(a0)+52))
	u0 = *(*int32)(unsafe.Add(a, uint32(a0)))
	mb = u0
	mc = uZ
	goto hU
hV:
	dk = int32(*(*uint16)(unsafe.Add(a, uint32(dh))))
	if uint32(dk) <= 127 {
		goto hZ
	}
h0:
	lX = 0
h1:
	*(*uint8)(unsafe.Add(a, uint32(gu))) = uint8(lX)
	lY = 1
	lZ = dh + 2
	l5 = gu + lY
	l6 = aE - lY
	goto hW
hZ:
	uW = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dk)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(uW)>>(uint(dk)%32))&1 != 0 {
		lX = dk
		goto h1
	}
	goto h0
hX:
	dl = lZ
	dm = l5
	l7 = l6 + 2
h2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dn = int32(*(*uint16)(unsafe.Add(a, uint32(dl))))
	if uint32(dn) <= 127 {
		goto h3
	}
h4:
	l8 = 0
h5:
	*(*uint8)(unsafe.Add(a, uint32(dm))) = uint8(l8)
	do = int32(*(*uint16)(unsafe.Add(a, uint32(dl+2))))
	if uint32(do) <= 127 {
		goto h6
	}
h7:
	l9 = 0
h8:
	*(*uint8)(unsafe.Add(a, uint32(dm+1))) = uint8(l9)
	gv = 2
	ma = l7 - gv
	if gv < ma {
		dl = dl + 4
		dm = dm + gv
		l7 = ma
		goto h2
	}
	goto hY
h3:
	uX = *(*int32)(unsafe.Add(a, uint32(int32(uint32(dn)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(uX)>>(uint(dn)%32))&1 != 0 {
		l8 = dn
		goto h5
	}
	goto h4
h6:
	uY = *(*int32)(unsafe.Add(a, uint32(int32(uint32(do)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(uY)>>(uint(do)%32))&1 != 0 {
		l9 = do
		goto h8
	}
	goto h7
ag:
	gF = gE
	goto bh
be:
	if aS <= 0 {
		goto cm
	}
	m.StepsLeft = b - 1
	gB = Fn1061(m, aS)
	a = m.M
	b = m.StepsLeft
	if gB == 0 {
		goto cm
	}
	if gx < 0 {
		goto cn
	}
	if dr < bv {
		goto h9
	}
	gC = bv
ia:
	if gC < aS {
		goto ib
	}
	gD = aS
ic:
	if gD == 0 {
		goto cn
	}
	vb = *(*int32)(unsafe.Add(a, uint32(G)))
	base.MemoryCopy(m, gB, vb, gD)
cn:
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(G)+8)))
	if vc == 0 {
		goto co
	}
	mk = *(*int32)(unsafe.Add(a, uint32(G)))
	if mk == 25542640 {
		goto co
	}
	m.StepsLeft = b - 1
	Fn1062(m, mk)
	a = m.M
	b = m.StepsLeft
co:
	ml = 1
	*(*uint8)(unsafe.Add(a, uint32(G)+8)) = uint8(ml)
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = aS
	*(*int32)(unsafe.Add(a, uint32(G))) = gB
	gF = ml
	goto bh
eH:
	gz = dr
	goto eI
eJ:
	gA = gz
	goto eK
cm:
	*(*int32)(unsafe.Add(a, uint32(mh))) = 7
	gE = 0
	goto ag
h9:
	gC = dr
	goto ia
ib:
	gD = gC
	goto ic
eL:
	ds = mo
id:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vg = *(*int32)(unsafe.Add(a, uint32(ds)+64))
	*(*int32)(unsafe.Add(a, uint32(ds)+64)) = vg - 1
	mp = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	if mp != 0 {
		ds = mp
		goto id
	}
	goto eM
eN:
	m.StepsLeft = b - 1
	Fn1062(m, gG)
	a = m.M
	b = m.StepsLeft
	goto eO
eP:
	m.StepsLeft = b - 1
	Fn1062(m, dt)
	a = m.M
	b = m.StepsLeft
	goto eQ
gN:
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	goto gO
al:
	gQ = gP
	goto bV
bS:
	if aT <= 0 {
		goto cp
	}
	m.StepsLeft = b - 1
	gM = Fn1061(m, aT)
	a = m.M
	b = m.StepsLeft
	if gM == 0 {
		goto cp
	}
	if gI < 0 {
		goto cq
	}
	if du < bx {
		goto ie
	}
	gN = bx
ig:
	if gN < aT {
		goto ih
	}
	gO = aT
ii:
	if gO == 0 {
		goto cq
	}
	vq = *(*int32)(unsafe.Add(a, uint32(H)))
	base.MemoryCopy(m, gM, vq, gO)
cq:
	vr = int32(*(*uint8)(unsafe.Add(a, uint32(H)+8)))
	if vr == 0 {
		goto cr
	}
	mx = *(*int32)(unsafe.Add(a, uint32(H)))
	if mx == 25542640 {
		goto cr
	}
	m.StepsLeft = b - 1
	Fn1062(m, mx)
	a = m.M
	b = m.StepsLeft
cr:
	my = 1
	*(*uint8)(unsafe.Add(a, uint32(H)+8)) = uint8(my)
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = aT
	*(*int32)(unsafe.Add(a, uint32(H))) = gM
	gQ = my
	goto bV
gP:
	gK = du
	goto gQ
gR:
	gL = gK
	goto gS
cp:
	*(*int32)(unsafe.Add(a, uint32(mu))) = 7
	gP = 0
	goto al
ie:
	gN = du
	goto ig
ih:
	gO = gN
	goto ii
gT:
	s = c + 600
	b0 = 8572878
	bz = 1
	b1 = c + 260
	gR = m.G0
	am = gR + -64
	m.G0 = am
	vv = *(*int32)(unsafe.Add(a, uint32(b1)))
	if 0 < vv {
		d = s
		goto s
	}
	gS = *(*int32)(unsafe.Add(a, uint32(s)))
	b2 = *(*int32)(unsafe.Add(a, uint32(s)+52))
	mB = gS + b2
	if mB == b0 {
		goto ij
	}
	if base.B2i32(uint32(b0) < uint32(gS))|base.B2i32(uint32(mB) <= uint32(b0)) != 0 {
		goto cs
	}
	vy = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if bz < vy-b2 {
		goto cs
	}
	gT = 0
	*(*int32)(unsafe.Add(a, uint32(am)+60)) = gT
	*(*int32)(unsafe.Add(a, uint32(am)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(am)+16)) = uint16(gT)
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = gR + -47
	m.StepsLeft = b - 1
	vz = Fn8440(m, gR+-56, b0, bz, b1)
	a = m.M
	b = m.StepsLeft
	vA = *(*int32)(unsafe.Add(a, uint32(am)+8))
	vB = *(*int32)(unsafe.Add(a, uint32(am)+60))
	m.StepsLeft = b - 1
	gU = Fn8440(m, s, vA, vB, b1)
	a = m.M
	b = m.StepsLeft
	vC = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if vC == gT {
		d = gU
		goto s
	}
	mD = *(*int32)(unsafe.Add(a, uint32(am)+8))
	if mD == 25542640 {
		d = gU
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, mD)
	a = m.M
	b = m.StepsLeft
	d = gU
s:
	m.G0 = am - -64
	if l2 != 0 {
		goto ik
	}
	b3 = 0
il:
	t = c + 260
	gV = m.G0
	an = gV + -64
	m.G0 = an
	vK = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < vK {
		e = d
		goto k
	}
	mG = 0
	if l2|base.B2i32(b3 == mG) != 0 {
		goto im
	}
	mH = mG
in:
	if mH == 0 {
		goto io
	}
	if b3 < 0 {
		goto ip
	}
	ao = b3
iq:
	if ao <= 0 {
		e = d
		goto k
	}
	gW = *(*int32)(unsafe.Add(a, uint32(d)))
	b4 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	mI = gW + b4
	if mI == l2 {
		goto ir
	}
	if base.B2i32(uint32(l2) < uint32(gW))|base.B2i32(uint32(mI) <= uint32(l2)) != 0 {
		goto ct
	}
	vO = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if ao < vO-b4 {
		goto ct
	}
	gX = 0
	*(*int32)(unsafe.Add(a, uint32(an)+60)) = gX
	*(*int32)(unsafe.Add(a, uint32(an)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(an)+16)) = uint16(gX)
	*(*int32)(unsafe.Add(a, uint32(an)+8)) = gV + -47
	m.StepsLeft = b - 1
	vP = Fn8440(m, gV+-56, l2, ao, t)
	a = m.M
	b = m.StepsLeft
	vQ = *(*int32)(unsafe.Add(a, uint32(an)+8))
	vR = *(*int32)(unsafe.Add(a, uint32(an)+60))
	m.StepsLeft = b - 1
	gY = Fn8440(m, d, vQ, vR, t)
	a = m.M
	b = m.StepsLeft
	vS = int32(*(*uint8)(unsafe.Add(a, uint32(an)+16)))
	if vS == gX {
		e = gY
		goto k
	}
	mK = *(*int32)(unsafe.Add(a, uint32(an)+8))
	if mK == 25542640 {
		e = gY
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, mK)
	a = m.M
	b = m.StepsLeft
	e = gY
k:
	m.G0 = an - -64
	b5 = 8573152
	bA = 1
	gZ = m.G0
	ap = gZ + -64
	m.G0 = ap
	vZ = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < vZ {
		q = e
		goto t
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(e)))
	b6 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	mN = g0 + b6
	if mN == b5 {
		goto is
	}
	if base.B2i32(uint32(b5) < uint32(g0))|base.B2i32(uint32(mN) <= uint32(b5)) != 0 {
		goto cu
	}
	v2 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if bA < v2-b6 {
		goto cu
	}
	g1 = 0
	*(*int32)(unsafe.Add(a, uint32(ap)+60)) = g1
	*(*int32)(unsafe.Add(a, uint32(ap)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(ap)+16)) = uint16(g1)
	*(*int32)(unsafe.Add(a, uint32(ap)+8)) = gZ + -47
	m.StepsLeft = b - 1
	v3 = Fn8440(m, gZ+-56, b5, bA, t)
	a = m.M
	b = m.StepsLeft
	v4 = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	v5 = *(*int32)(unsafe.Add(a, uint32(ap)+60))
	m.StepsLeft = b - 1
	g2 = Fn8440(m, e, v4, v5, t)
	a = m.M
	b = m.StepsLeft
	v6 = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+16)))
	if v6 == g1 {
		q = g2
		goto t
	}
	mP = *(*int32)(unsafe.Add(a, uint32(ap)+8))
	if mP == 25542640 {
		q = g2
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, mP)
	a = m.M
	b = m.StepsLeft
	q = g2
t:
	m.G0 = ap - -64
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+204))
	dv = *(*int32)(unsafe.Add(a, uint32(c)+256))
	g3 = m.G0
	aq = g3 + -64
	m.G0 = aq
	wd = *(*int32)(unsafe.Add(a, uint32(t)))
	if 0 < wd {
		goto l
	}
	mS = 0
	if a1|base.B2i32(dv == mS) != 0 {
		goto it
	}
	mT = mS
iu:
	if mT == 0 {
		goto iv
	}
	if dv < 0 {
		goto iw
	}
	ar = dv
ix:
	if ar <= 0 {
		goto l
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(q)))
	b7 = *(*int32)(unsafe.Add(a, uint32(q)+52))
	mU = g4 + b7
	if mU == a1 {
		goto iy
	}
	if base.B2i32(uint32(a1) < uint32(g4))|base.B2i32(uint32(mU) <= uint32(a1)) != 0 {
		goto cv
	}
	wh = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ar < wh-b7 {
		goto cv
	}
	g5 = 0
	*(*int32)(unsafe.Add(a, uint32(aq)+60)) = g5
	*(*int32)(unsafe.Add(a, uint32(aq)+12)) = 40
	*(*uint16)(unsafe.Add(a, uint32(aq)+16)) = uint16(g5)
	*(*int32)(unsafe.Add(a, uint32(aq)+8)) = g3 + -47
	m.StepsLeft = b - 1
	wi = Fn8440(m, g3+-56, a1, ar, t)
	a = m.M
	b = m.StepsLeft
	wj = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	wk = *(*int32)(unsafe.Add(a, uint32(aq)+60))
	m.StepsLeft = b - 1
	wl = Fn8440(m, q, wj, wk, t)
	a = m.M
	b = m.StepsLeft
	wm = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	if wm == g5 {
		goto l
	}
	mW = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if mW == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, mW)
	a = m.M
	b = m.StepsLeft
l:
	m.G0 = aq - -64
	goto ai
ij:
	vw = *(*int32)(unsafe.Add(a, uint32(s)+4))
	if !(vw-b2 <= bz) {
		mC = bz + b2
		*(*int32)(unsafe.Add(a, uint32(s)+52)) = mC
		vx = 0
		*(*uint8)(unsafe.Add(a, uint32(mC+gS))) = uint8(vx)
		d = s
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b1))) = 5
	d = s
	goto s
cs:
	mE = 0
	m.StepsLeft = b - 1
	vD = Fn8438(m, s, b2+2, mE, b1)
	a = m.M
	b = m.StepsLeft
	if vD == mE {
		d = s
		goto s
	}
	vE = *(*int32)(unsafe.Add(a, uint32(s)))
	vF = *(*int32)(unsafe.Add(a, uint32(s)+52))
	base.MemoryCopy(m, vE+vF, b0, bz)
	vG = *(*int32)(unsafe.Add(a, uint32(s)+52))
	mF = vG + bz
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = mF
	vH = *(*int32)(unsafe.Add(a, uint32(s)))
	vI = 0
	*(*uint8)(unsafe.Add(a, uint32(vH+mF))) = uint8(vI)
	d = s
	goto s
ik:
	m.StepsLeft = b - 1
	vJ = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	b3 = vJ
	goto il
im:
	mH = base.B2i32(-1 <= b3)
	goto in
io:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	e = d
	goto k
ip:
	m.StepsLeft = b - 1
	vL = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	ao = vL
	goto iq
ir:
	vM = *(*int32)(unsafe.Add(a, uint32(d)+4))
	if !(vM-b4 <= ao) {
		mJ = ao + b4
		*(*int32)(unsafe.Add(a, uint32(d)+52)) = mJ
		vN = 0
		*(*uint8)(unsafe.Add(a, uint32(mJ+gW))) = uint8(vN)
		e = d
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 5
	e = d
	goto k
ct:
	mL = 0
	m.StepsLeft = b - 1
	vT = Fn8438(m, d, ao+b4+1, mL, t)
	a = m.M
	b = m.StepsLeft
	if vT == mL {
		e = d
		goto k
	}
	if ao != 0 {
		goto iz
	}
iA:
	vW = *(*int32)(unsafe.Add(a, uint32(d)+52))
	mM = vW + ao
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = mM
	vX = *(*int32)(unsafe.Add(a, uint32(d)))
	vY = 0
	*(*uint8)(unsafe.Add(a, uint32(vX+mM))) = uint8(vY)
	e = d
	goto k
iz:
	vU = *(*int32)(unsafe.Add(a, uint32(d)))
	vV = *(*int32)(unsafe.Add(a, uint32(d)+52))
	base.MemoryCopy(m, vU+vV, l2, ao)
	goto iA
is:
	v0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if !(v0-b6 <= bA) {
		mO = bA + b6
		*(*int32)(unsafe.Add(a, uint32(e)+52)) = mO
		v1 = 0
		*(*uint8)(unsafe.Add(a, uint32(mO+g0))) = uint8(v1)
		q = e
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 5
	q = e
	goto t
cu:
	mQ = 0
	m.StepsLeft = b - 1
	v7 = Fn8438(m, e, b6+2, mQ, t)
	a = m.M
	b = m.StepsLeft
	if v7 == mQ {
		q = e
		goto t
	}
	v8 = *(*int32)(unsafe.Add(a, uint32(e)))
	v9 = *(*int32)(unsafe.Add(a, uint32(e)+52))
	base.MemoryCopy(m, v8+v9, b5, bA)
	wa = *(*int32)(unsafe.Add(a, uint32(e)+52))
	mR = wa + bA
	*(*int32)(unsafe.Add(a, uint32(e)+52)) = mR
	wb = *(*int32)(unsafe.Add(a, uint32(e)))
	wc = 0
	*(*uint8)(unsafe.Add(a, uint32(wb+mR))) = uint8(wc)
	q = e
	goto t
it:
	mT = base.B2i32(-1 <= dv)
	goto iu
iv:
	*(*int32)(unsafe.Add(a, uint32(t))) = 1
	goto l
iw:
	m.StepsLeft = b - 1
	we = Fn1018(m, a1)
	a = m.M
	b = m.StepsLeft
	ar = we
	goto ix
iy:
	wf = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if !(wf-b7 <= ar) {
		mV = ar + b7
		*(*int32)(unsafe.Add(a, uint32(q)+52)) = mV
		wg = 0
		*(*uint8)(unsafe.Add(a, uint32(mV+g4))) = uint8(wg)
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(t))) = 5
	goto l
cv:
	mX = 0
	m.StepsLeft = b - 1
	wn = Fn8438(m, q, ar+b7+1, mX, t)
	a = m.M
	b = m.StepsLeft
	if wn == mX {
		goto l
	}
	if ar != 0 {
		goto iB
	}
iC:
	wq = *(*int32)(unsafe.Add(a, uint32(q)+52))
	mY = wq + ar
	*(*int32)(unsafe.Add(a, uint32(q)+52)) = mY
	wr = *(*int32)(unsafe.Add(a, uint32(q)))
	ws = 0
	*(*uint8)(unsafe.Add(a, uint32(wr+mY))) = uint8(ws)
	goto l
iB:
	wo = *(*int32)(unsafe.Add(a, uint32(q)))
	wp = *(*int32)(unsafe.Add(a, uint32(q)+52))
	base.MemoryCopy(m, wo+wp, a1, ar)
	goto iC
gU:
	wu = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if !(wu-ca <= bB) {
		m0 = bB + ca
		*(*int32)(unsafe.Add(a, uint32(u)+52)) = m0
		wv = 0
		*(*uint8)(unsafe.Add(a, uint32(m0+g7))) = uint8(wv)
		f = u
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = 5
	f = u
	goto o
bX:
	m2 = 0
	m.StepsLeft = b - 1
	wB = Fn8438(m, u, ca+2, m2, b9)
	a = m.M
	b = m.StepsLeft
	if wB == m2 {
		f = u
		goto o
	}
	wC = *(*int32)(unsafe.Add(a, uint32(u)))
	wD = *(*int32)(unsafe.Add(a, uint32(u)+52))
	base.MemoryCopy(m, wC+wD, b8, bB)
	wE = *(*int32)(unsafe.Add(a, uint32(u)+52))
	m3 = wE + bB
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = m3
	wF = *(*int32)(unsafe.Add(a, uint32(u)))
	wG = 0
	*(*uint8)(unsafe.Add(a, uint32(wF+m3))) = uint8(wG)
	f = u
	goto o
gV:
	m.StepsLeft = b - 1
	wH = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	cb = wH
	goto gW
gX:
	m5 = base.B2i32(-1 <= cb)
	goto gY
gZ:
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	g = f
	goto i
g0:
	m.StepsLeft = b - 1
	wJ = Fn1018(m, l2)
	a = m.M
	b = m.StepsLeft
	au = wJ
	goto g1
g2:
	wK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if !(wK-cc <= au) {
		m7 = au + cc
		*(*int32)(unsafe.Add(a, uint32(f)+52)) = m7
		wL = 0
		*(*uint8)(unsafe.Add(a, uint32(m7+hb))) = uint8(wL)
		g = f
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 5
	g = f
	goto i
bY:
	m9 = 0
	m.StepsLeft = b - 1
	wR = Fn8438(m, f, au+cc+1, m9, v)
	a = m.M
	b = m.StepsLeft
	if wR == m9 {
		g = f
		goto i
	}
	if au != 0 {
		goto iD
	}
iE:
	wU = *(*int32)(unsafe.Add(a, uint32(f)+52))
	na = wU + au
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = na
	wV = *(*int32)(unsafe.Add(a, uint32(f)))
	wW = 0
	*(*uint8)(unsafe.Add(a, uint32(wV+na))) = uint8(wW)
	g = f
	goto i
iD:
	wS = *(*int32)(unsafe.Add(a, uint32(f)))
	wT = *(*int32)(unsafe.Add(a, uint32(f)+52))
	base.MemoryCopy(m, wS+wT, l2, au)
	goto iE
g3:
	wY = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if !(wY-ce <= bC) {
		nc = bC + ce
		*(*int32)(unsafe.Add(a, uint32(g)+52)) = nc
		wZ = 0
		*(*uint8)(unsafe.Add(a, uint32(nc+hf))) = uint8(wZ)
		r = g
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 5
	r = g
	goto p
bZ:
	ne = 0
	m.StepsLeft = b - 1
	w5 = Fn8438(m, g, ce+2, ne, v)
	a = m.M
	b = m.StepsLeft
	if w5 == ne {
		r = g
		goto p
	}
	w6 = *(*int32)(unsafe.Add(a, uint32(g)))
	w7 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	base.MemoryCopy(m, w6+w7, cd, bC)
	w8 = *(*int32)(unsafe.Add(a, uint32(g)+52))
	nf = w8 + bC
	*(*int32)(unsafe.Add(a, uint32(g)+52)) = nf
	w9 = *(*int32)(unsafe.Add(a, uint32(g)))
	xa = 0
	*(*uint8)(unsafe.Add(a, uint32(w9+nf))) = uint8(xa)
	r = g
	goto p
g4:
	nh = base.B2i32(-1 <= dw)
	goto g5
g6:
	*(*int32)(unsafe.Add(a, uint32(v))) = 1
	goto j
g7:
	m.StepsLeft = b - 1
	xc = Fn1018(m, a2)
	a = m.M
	b = m.StepsLeft
	ax = xc
	goto g8
g9:
	xd = *(*int32)(unsafe.Add(a, uint32(r)+4))
	if !(xd-cf <= ax) {
		nj = ax + cf
		*(*int32)(unsafe.Add(a, uint32(r)+52)) = nj
		xe = 0
		*(*uint8)(unsafe.Add(a, uint32(nj+hj))) = uint8(xe)
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 5
	goto j
b0:
	nl = 0
	m.StepsLeft = b - 1
	xl = Fn8438(m, r, ax+cf+1, nl, v)
	a = m.M
	b = m.StepsLeft
	if xl == nl {
		goto j
	}
	if ax != 0 {
		goto iF
	}
iG:
	xo = *(*int32)(unsafe.Add(a, uint32(r)+52))
	nm = xo + ax
	*(*int32)(unsafe.Add(a, uint32(r)+52)) = nm
	xp = *(*int32)(unsafe.Add(a, uint32(r)))
	xq = 0
	*(*uint8)(unsafe.Add(a, uint32(xp+nm))) = uint8(xq)
	goto j
iF:
	xm = *(*int32)(unsafe.Add(a, uint32(r)))
	xn = *(*int32)(unsafe.Add(a, uint32(r)+52))
	base.MemoryCopy(m, xm+xn, a2, ax)
	goto iG
eR:
	dx = nn
iH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xr = *(*int32)(unsafe.Add(a, uint32(dx)+64))
	*(*int32)(unsafe.Add(a, uint32(dx)+64)) = xr - 1
	no = *(*int32)(unsafe.Add(a, uint32(dx)+8))
	if no != 0 {
		dx = no
		goto iH
	}
	goto eS
eT:
	m.StepsLeft = b - 1
	Fn1062(m, hl)
	a = m.M
	b = m.StepsLeft
	goto eU
eV:
	m.StepsLeft = b - 1
	Fn1062(m, dy)
	a = m.M
	b = m.StepsLeft
	goto eW
eX:
	dz = ns
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	xu = *(*int32)(unsafe.Add(a, uint32(dz)+64))
	*(*int32)(unsafe.Add(a, uint32(dz)+64)) = xu - 1
	nt = *(*int32)(unsafe.Add(a, uint32(dz)+8))
	if nt != 0 {
		dz = nt
		goto iI
	}
	goto eY
eZ:
	m.StepsLeft = b - 1
	Fn1062(m, hm)
	a = m.M
	b = m.StepsLeft
	goto e0
e1:
	m.StepsLeft = b - 1
	Fn1062(m, dA)
	a = m.M
	b = m.StepsLeft
	goto e2
e3:
	nx = 258
	aF = *(*int32)(unsafe.Add(a, uint32(c)+652))
	if nx <= aF {
		goto iJ
	}
	ny = aF
iK:
	if ny <= 0 {
		goto cw
	}
	xy = *(*int32)(unsafe.Add(a, uint32(c)+260))
	if 0 < xy {
		goto cw
	}
	if l0 != 0 {
		goto iL
	}
	nB = 1
iM:
	*(*int32)(unsafe.Add(a, uint32(c)+260)) = nB
cw:
	if aF != 0 {
		bD = aF
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l4))) = 2
	bD = 0
	goto bl
iJ:
	ny = nx
	goto iK
iL:
	xz = base.B2i32(258 < aF)
	if 258 < aF {
		goto cx
	}
	nz = *(*int32)(unsafe.Add(a, uint32(c)+600))
	if base.B2i32(aF == 0)|base.B2i32(nz == l0) != 0 {
		goto cx
	}
	base.MemoryCopy(m, l0, nz, aF)
cx:
	if 258 < aF {
		goto iN
	}
	nA = -124
iO:
	nB = nA
	goto iM
iN:
	nA = 15
	goto iO
e4:
	nD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0+bD))) = uint8(nD)
	xB = *(*int32)(unsafe.Add(a, uint32(l4)))
	if xB == -124 {
		hn = nD
		goto aC
	}
	goto aj
e5:
	nE = -124
	goto e6
}
func Fn10151(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var F, kI, c, kJ, es, r, kK, kL, kM, cn, kN, a9, kO, s, co, cp int32
	var et, cq, cr, ba, eu, cs, kP, kQ, ax, kR, ev, bb, kS, kT, ew, ex int32
	var ay, ct, ey, kU, ez, cu, kV, eA, eB, bc, eC, cv, kW, eD, ak, k int32
	var az, kX, kY, kZ, k0, eE, eF, cw, bd, t, k1, cx, k2, k3, eG, eH int32
	var k4, W, eI, k5, k6, eJ, eK, cy, be, y, eL, k7, eM, eN, k8, k9 int32
	var la, eO, lb, lc, eP, R, eQ, bf, ld, eR, cz, eS, bg, eT, eU, le int32
	var lf, lg, cA, eV, lh, eW, bh, eX, li, o, D, lj, lk, eY, ll, eZ int32
	var lm, e0, cB, e1, e2, ln, lo, lp, lq, lr, ls, e3, lt, e4, lu, e5 int32
	var cC, lv, lw, cD, cE, e6, lx, e7, e8, ly, lz, e9, fa, fb, lA, lB int32
	var cF, cG, lC, j, lD, bi, fc, lE, cH, cI, lF, aA, cJ, fd, cK, fe int32
	var lG, e, lH, lI, ff, f, lJ, lK, fg, lL, fh, lM, fi, fj, cL, lN int32
	var fk, bj, fl, lO, cM, lP, lQ, fm, cN, fn, bk, cO, fo, fp, fq, cP int32
	var bl, fr, lR, fs, ft, bm, X, lS, fu, bn, lT, cQ, fv, lU, lV, lW int32
	var fw, cR, bo, bp, fx, bq, fy, fz, fA, cS, fB, br, lX, fC, bs, fD int32
	var bt, aB, lY, lZ, fE, cT, bu, bv, fF, fG, fH, cU, fI, fJ, fK, al int32
	var fL, fM, l3, fN, fO, fP, fQ, fR, N, fS, cV, l4, am, l5, l6, O int32
	var bw, aC, fT, l7, bx, fU, l8, l9, fV, ma, fW, fX, cW, by, mb, fY int32
	var fZ, f0, f1, f2, bz, bA, f3, bB, mc, f4, bC, md, f5, cX, f6, me int32
	var mf, f7, f8, f9, mg, mh, mi, ga, mj, gb, mk, gc, Y, gd, cY, cZ int32
	var ge, ml, mm, gf, gg, gh, mn, gi, gj, mo, gk, bD, gl, gm, c0, gn int32
	var gp, gq, gr, mp, bE, gs, gt, gu, gv, mq, gw, gx, mr, aD, gy, c1 int32
	var ms, gz, gA, c2, gB, gC, gD, aE, aF, gE, gF, c3, c4, gG, gH, gI int32
	var gJ, mt, c5, mu, P, bF, mv, mw, mx, gK, my, gL, mz, aG, an, mA int32
	var aH, c6, gM, c7, gN, mB, mC, mD, mE, mF, mG, mH, mI, mJ, mK, aI int32
	var c8, gO, c9, gP, gQ, mL, aJ, gR, mM, Z, gS, gT, gU, gV, ao, mN int32
	var da, db, mO, aK, gW, aL, mP, dc, dd, mQ, gX, gY, gZ, g0, de, df int32
	var g1, g2, g3, g4, g5, aM, dg, mR, mS, g6, mT, g7, mU, g8, mV, g9 int32
	var ha, dh, mW, aN, di, hb, dj, hc, mX, mY, hd, he, mZ, aO, dk, hf int32
	var dl, hg, bG, m0, m1, hh, m2, hi, m3, hj, bH, m4, m5, hk, m6, hl int32
	var m7, hm, m8, m9, hn, na, ho, nb, hp, nc, hq, nd, aa, ab, ne, hr int32
	var hs, nf, ht, hu, ng, hv, hw, nh, ni, hx, nj, hy, nk, hz, nl, nm int32
	var hA, nn, hB, no, hC, np, hD, G, nq, p, B, nr, hE, ns, u, nt int32
	var nu, nv, hF, hG, nw, aP, hH, hI, nx, ny, ap, nz, nA, d, nB, bI int32
	var bJ, hJ, dm, nC, dn, hK, bK, hL, hM, nD, do, nE, nF, nG, l, dp int32
	var nH, dq, bL, ac, dr, nI, aq, hN, hO, nJ, nK, hP, hQ, ds, bM, S int32
	var i, w, hR, nL, nM, hS, nN, hT, dt, hU, du, dv, dw, bN, hV, dx int32
	var dy, nO, nP, nQ, nR, dz, bO, H, hW, dA, hX, dB, hY, aQ, ar, dC int32
	var hZ, h0, h1, nS, h2, h3, h4, h5, nT, h6, bP, bQ, bR, bS, h7, dD int32
	var h8, bT, h9, ia, ib, ic, nU, dE, dF, dG, dH, id, ie, ig, ih, nV int32
	var nW, ii, ij, ik, il, dI, dJ, z, A, nX, T, dK, im, nY, nZ, in int32
	var as, io, ip, dL, dM, iq, x, ir, is, dN, dO, n0, n1, g, n2, h int32
	var n3, it, iu, n4, iv, iw, n5, ix, iy, n6, n7, iz, n8, iA, n9, iB int32
	var oa, ob, iC, oc, iD, od, iE, iF, iG, iH, oe, iI, iJ, of, iK, iL int32
	var og, iM, iN, oh, oi, iO, oj, iP, ok, iQ, ol, om, iR, on, iS, oo int32
	var iT, iU, dP, dQ, op, oq, or, v, os, ot, iV, iW, ou, iX, iY, ov int32
	var iZ, i0, ow, ox, i1, oy, i2, oz, i3, oA, oB, i4, oC, i5, oD, i6 int32
	var i7, i8, i9, oE, ja, jb, oF, jc, jd, oG, je, jf, oH, oI, jg, oJ int32
	var jh, oK, ji, oL, oM, jj, oN, jk, oO, jl, oP, bU, oQ, oR, jm, aR int32
	var oS, jn, jo, oT, jp, bV, dR, jq, jr, js, jt, oU, oV, oW, ju, oX int32
	var jv, oY, jw, oZ, n, o0, I, dS, o1, dT, o2, dU, jx, dV, dW, jy int32
	var o3, jz, jA, jB, jC, jD, jE, jF, J, K, jG, o4, jH, o5, jI, o6 int32
	var jJ, o7, bW, o8, o9, pa, pb, jK, jL, jM, pc, pd, pe, jN, pf, jO int32
	var pg, jP, ph, pi, Q, pj, at, pk, pl, pm, pn, jQ, po, jR, pp, jS int32
	var pq, pr, jT, ps, dX, pt, pu, jU, bX, pv, jV, dY, jW, bY, jX, jY int32
	var pw, px, jZ, bZ, py, j0, dZ, j1, b0, j2, j3, pz, pA, j4, b1, pB int32
	var j5, d0, j6, b2, j7, j8, pC, pD, j9, b3, pE, ka, d1, kb, b4, kc int32
	var kd, pF, pG, pH, pI, au, aS, aT, av, aw, U, aU, aV, aW, pJ, aX int32
	var d2, ke, d3, kf, pK, kg, d4, pL, pM, pN, pO, pP, b5, d5, d6, b6 int32
	var d7, d8, d9, ea, E, V, ad, L, aY, aZ, ae, af, kh, pQ, ki, pR int32
	var a0, pS, pT, pU, pV, pW, pX, b7, a1, pY, pZ, p0, a2, eb, kj, ec int32
	var kk, p1, p2, kl, p3, km, p4, kn, b8, p5, p6, ko, p7, kp, p8, kq int32
	var p9, qa, kr, qb, ks, qc, kt, b9, qd, a3, ca, cb, ed, ag, cc, qe int32
	var qf, qg, qh, ee, ah, cd, ef, ce, cf, eg, eh, qi, cg, ch, qj, qk int32
	var a4, ei, ku, ej, kv, ek, ci, ql, qm, a5, el, kw, em, kx, qn, qo int32
	var qp, en, eo, ep, C, ai, q, aj, ky, cj, qq, kz, eq, kA, ck, kB int32
	var kC, qr, qs, qt, qu, kD, qv, kE, qw, kF, er, qx, qy, cl, cm, a6 int32
	var qz, qA, a7, a8 int32
	var qB, qC, qD, qE, qF, qG, kG, kH int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = k2, lA, mp, mt, mx, mY, nL, nM, nO, nP, n0, n2, oq, os, oQ, oU
	_, _, _ = pl, qj, ql
	F = 0
	kI = m.G0
	c = kI - 448
	m.G0 = c
	kJ = *(*int32)(unsafe.Add(a, uint32(l2)))
	if F < kJ {
		a7 = c
		a8 = F
		goto b
	}
	if 17 <= uint32(l1) {
		goto aL
	}
	es = 1
	if l1 == 8 {
		goto aM
	}
	r = l1
aN:
	if es<<(uint(r)%32)&81182 == 0 {
		goto aO
	}
	kK = int32(*(*uint8)(unsafe.Add(a, _consts[31])))
	if kK != 0 {
		goto aP
	}
	*(*int32)(unsafe.Add(a, _consts[32])) = 1363
	kM = 1
	*(*uint8)(unsafe.Add(a, _consts[31])) = uint8(kM)
	*(*int32)(unsafe.Add(a, _consts[33])) = 5979
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = cn
	kN = 4
	a9 = c + 380
	kO = *(*int32)(unsafe.Add(a, uint32(a9)))
	if kO <= cn {
		goto aQ
	}
aR:
	ax = 0
al:
	*(*int32)(unsafe.Add(a, _consts[34])) = ax
	kR = *(*int32)(unsafe.Add(a, uint32(c)+380))
	if 0 < kR {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ax)+20)) = 5980
	bb = ax
am:
	if bb != 0 {
		goto aT
	}
	m.StepsLeft = b - 1
	eD = Fn9915(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	ak = eD
	k = eD
an:
	az = 0
	kX = *(*int32)(unsafe.Add(a, uint32(l2)))
	if az < kX {
		cl = c
		cm = az
		a6 = k
		goto h
	}
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+380)) = 25837860
	kY = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+384)) = uint16(kY)
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch kZ {
	case 0:
		cw = 8637602
		goto i
	case 1:
		goto aU
	case 2:
		goto aV
	default:
	}
aW:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = a7 + 448
	m.StepsLeft = b
	return a8
aL:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 1
	a7 = c
	a8 = F
	goto b
aM:
	r = es
	goto aN
aO:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 16
	a7 = c
	a8 = F
	goto b
aP:
	kL = *(*int32)(unsafe.Add(a, _consts[34]))
	bb = kL
	goto am
aQ:
	m.StepsLeft = b - 1
	s = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if s == 0 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(s)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = cn
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = 4746
	*(*int32)(unsafe.Add(a, uint32(s)+4)) = 5112
	*(*uint8)(unsafe.Add(a, uint32(s)+48)) = uint8(kN)
	*(*int64)(unsafe.Add(a, uint32(s)+40)) = 1056964608
	co = *(*int32)(unsafe.Add(a, _consts[35]))
	*(*int32)(unsafe.Add(a, uint32(s)+28)) = co
	cp = co * 12
	if cp == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	cq = Fn1061(m, cp)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s))) = cq
	if cq == 0 {
		goto aZ
	}
	cr = cq
a0:
	ba = cr
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(ba))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(ba+8))) = 0
	eu = ba + 12
	if uint32(eu) < uint32(cp+cr) {
		ba = eu
		goto a1
	}
	cs = 0
	*(*int32)(unsafe.Add(a, uint32(s)+36)) = cs
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = cs
	kP = 1
	*(*uint8)(unsafe.Add(a, uint32(s)+49)) = uint8(kP)
	*(*int32)(unsafe.Add(a, uint32(s)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(co), float32(0.5)))
	kQ = *(*int32)(unsafe.Add(a, uint32(a9)))
	if cs < kQ {
		goto ao
	}
	ax = s
	goto al
aX:
	*(*int32)(unsafe.Add(a, uint32(a9))) = 7
	ax = 0
	goto al
ao:
	m.StepsLeft = b - 1
	Fn1062(m, s)
	a = m.M
	b = m.StepsLeft
	goto aR
aZ:
	*(*int32)(unsafe.Add(a, uint32(a9))) = 7
	goto ao
aY:
	et = 25542640
	*(*int32)(unsafe.Add(a, uint32(s))) = et
	cr = et
	goto a0
aS:
	ev = 0
	*(*int32)(unsafe.Add(a, _consts[34])) = ev
	bb = ev
	goto am
h:
	if a6 == 0 {
		a7 = cl
		a8 = cm
		goto b
	}
	qz = *(*int32)(unsafe.Add(a, uint32(a6)))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+4))
	m.StepsLeft = b - 1
	m.T0[qA].(func(*base.Module, int32))(m, a6)
	a = m.M
	b = m.StepsLeft
	a7 = cl
	a8 = cm
	goto b
i:
	bd = 0
	m.StepsLeft = b - 1
	t = Fn8848(m, bd, bd, cw, bd, l2)
	a = m.M
	b = m.StepsLeft
	k1 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bd < k1 {
		C = c
		ai = az
		q = t
		aj = k
		goto a
	}
	m.StepsLeft = b - 1
	cx = Fn1061(m, 2436)
	a = m.M
	b = m.StepsLeft
	if cx != 0 {
		goto a2
	}
a3:
	m.StepsLeft = b - 1
	Fn8962(m, c+444, cx, l2)
	a = m.M
	b = m.StepsLeft
	k3 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < k3 {
		C = c
		ai = az
		q = t
		aj = k
		goto a
	}
	eG = ak + 73
	eH = *(*int32)(unsafe.Add(a, uint32(r<<2)+uint32(_consts[36])))
	k4 = m.G0
	W = k4 - 16
	m.G0 = W
	if 5 <= uint32(eH) {
		goto a4
	}
	eI = *(*int32)(unsafe.Add(a, uint32(eH<<2)+uint32(_consts[37])))
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch k5 {
	case 0:
		cy = 8637602
		goto j
	case 1:
		goto a5
	case 2:
		goto a6
	default:
	}
a4:
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	cw = l0 + 19
	goto i
aT:
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch kS {
	case 0:
		ay = 8637602
	case 1:
		goto a7
	case 2:
		goto a8
	default:
		goto aW
	}
ap:
	m.StepsLeft = b - 1
	ct = Fn1018(m, ay)
	a = m.M
	b = m.StepsLeft
	ey = 32
	kU = base.I32_div_s(ct-ey, ey)
	if 0 < ct {
		goto a9
	}
	bc = F
ba:
	m.StepsLeft = b - 1
	eC = Fn8593(m, bb, bc)
	a = m.M
	b = m.StepsLeft
	if eC != 0 {
		ak = eC
		k = F
		goto an
	}
	m.StepsLeft = b - 1
	cv = Fn9915(m, l0, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = cv
	kW = *(*int32)(unsafe.Add(a, _consts[34]))
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = bc
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = cv
	m.StepsLeft = b - 1
	Fn8594(m, c+380, kW, c+28, c+24, 2, l2)
	a = m.M
	b = m.StepsLeft
	ak = cv
	k = F
	goto an
a8:
	kT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ew = *(*int32)(unsafe.Add(a, uint32(kT)+4))
	if ew != 0 {
		goto bb
	}
	ex = 8637602
bc:
	ay = ex
	goto ap
a7:
	ay = l0 + 19
	goto ap
bb:
	ex = ew
	goto bc
a9:
	ez = F
	cu = ay
bd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	eA = kV + ez*37
	eB = cu + kU + 1
	if uint32(eB) < uint32(ct+ay) {
		ez = eA
		cu = eB
		goto bd
	}
	bc = eA
	goto ba
aV:
	k0 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eE = *(*int32)(unsafe.Add(a, uint32(k0)+4))
	if eE != 0 {
		goto be
	}
	eF = 8637602
bf:
	cw = eF
	goto i
be:
	eF = eE
	goto bf
a:
	if q != 0 {
		goto bg
	}
bh:
	*(*int32)(unsafe.Add(a, uint32(C)+380)) = 25837860
	qt = int32(*(*uint8)(unsafe.Add(a, uint32(C)+384)))
	if qt&4 == 0 {
		goto k
	}
	qu = *(*int32)(unsafe.Add(a, uint32(C)+396))
	kD = qu - 4
	qv = *(*int32)(unsafe.Add(a, uint32(kD)))
	kE = qv - 1
	*(*int32)(unsafe.Add(a, uint32(kD))) = kE
	if kE != 0 {
		goto k
	}
	qw = *(*int32)(unsafe.Add(a, uint32(C)+396))
	kF = qw - 4
	if kF == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, kF)
	a = m.M
	b = m.StepsLeft
k:
	er = *(*int32)(unsafe.Add(a, uint32(C)+444))
	if er == 0 {
		cl = C
		cm = ai
		a6 = aj
		goto h
	}
	qx = *(*int32)(unsafe.Add(a, uint32(er)))
	qy = *(*int32)(unsafe.Add(a, uint32(qx)+4))
	m.StepsLeft = b - 1
	m.T0[qy].(func(*base.Module, int32))(m, er)
	a = m.M
	b = m.StepsLeft
	cl = C
	cm = ai
	a6 = aj
	goto h
a2:
	m.StepsLeft = b - 1
	k2 = Fn9310(m, cx, l0, l2)
	a = m.M
	b = m.StepsLeft
	goto a3
bi:
	lg = 8
	*(*uint16)(unsafe.Add(a, uint32(c)+320)) = uint16(lg)
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = 25837860
	if R != 0 {
		goto bj
	}
	li = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+320)) = uint16(li)
bk:
	o = c + 380
	D = c + 316
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(o)+4)))
	if lj&4 == 0 {
		goto l
	}
	lk = *(*int32)(unsafe.Add(a, uint32(o)+16))
	eY = lk - 4
	ll = *(*int32)(unsafe.Add(a, uint32(eY)))
	eZ = ll - 1
	*(*int32)(unsafe.Add(a, uint32(eY))) = eZ
	if eZ != 0 {
		goto l
	}
	lm = *(*int32)(unsafe.Add(a, uint32(o)+16))
	e0 = lm - 4
	if e0 == 25542640 {
		goto l
	}
	m.StepsLeft = b - 1
	Fn1062(m, e0)
	a = m.M
	b = m.StepsLeft
l:
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(D)+4)))
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(cB)
	e1 = base.I32_extend16_s(cB)
	if cB&2 != 0 {
		goto bl
	}
	ln = *(*int32)(unsafe.Add(a, uint32(D)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = ln
	lo = *(*int32)(unsafe.Add(a, uint32(D)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = lo
	if e1 < 0 {
		goto bm
	}
bn:
	lq = 1
	*(*uint16)(unsafe.Add(a, uint32(D)+4)) = uint16(lq)
	*(*int64)(unsafe.Add(a, uint32(D)+12)) = 0
m:
	*(*int32)(unsafe.Add(a, uint32(D))) = 25837860
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(D)+4)))
	if lr&4 == 0 {
		goto n
	}
	ls = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e3 = ls - 4
	lt = *(*int32)(unsafe.Add(a, uint32(e3)))
	e4 = lt - 1
	*(*int32)(unsafe.Add(a, uint32(e3))) = e4
	if e4 != 0 {
		goto n
	}
	lu = *(*int32)(unsafe.Add(a, uint32(D)+16))
	e5 = lu - 4
	if e5 == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, e5)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = R
	cC = 0
	lv = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cC < lv {
		C = c
		ai = cC
		q = t
		aj = k
		goto a
	}
	if base.B2i32(int32(1)<<(uint(l1)%32)&78852 == 0)|base.B2i32(16 < uint32(l1)) != 0 {
		goto aq
	}
	lw = *(*int32)(unsafe.Add(a, uint32(c)+444))
	cD = *(*int32)(unsafe.Add(a, uint32(lw)+2036))
	if cD == 0 {
		goto aq
	}
	cE = cC
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e6 = cE + 2
	lx = int32(*(*uint16)(unsafe.Add(a, uint32(cD+cE))))
	if lx != 0 {
		cE = e6
		goto bo
	}
	e7 = 1
	e8 = int32(*(*uint16)(unsafe.Add(a, uint32(o)+4)))
	if e8&e7 != 0 {
		goto bp
	}
	lz = *(*int32)(unsafe.Add(a, uint32(o)+8))
	e9 = base.I32_extend16_s(e8)
	if e9 < 0 {
		goto bq
	}
	fa = e9 >> 5
br:
	fb = fa
bs:
	m.StepsLeft = b - 1
	lA = Fn8759(m, o, 0, fb, cD, 0, (e6-2)>>(uint(e7)%32))
	a = m.M
	b = m.StepsLeft
aq:
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+72)))
	if lB != 0 {
		goto bt
	}
	if r == 10 {
		goto bu
	}
bv:
	np = *(*int32)(unsafe.Add(a, uint32(c)+444))
	m.StepsLeft = b - 1
	hD = Fn1061(m, 116)
	a = m.M
	b = m.StepsLeft
	if hD == 0 {
		goto bw
	}
	G = 0
	nq = m.G0
	p = nq - 48
	m.G0 = p
	m.StepsLeft = b - 1
	B = Fn10057(m, hD, np, l2)
	a = m.M
	b = m.StepsLeft
	nr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if G < nr {
		E = l2
		V = c
		ad = G
		L = B
		aY = p
		aZ = r
		ae = t
		af = k
		goto d
	}
	hE = 0
	if base.B2i32(int32(1)<<(uint(r)%32)&80900 == hE)|base.B2i32(16 < uint32(r)) == hE {
		goto bx
	}
	pN = *(*int32)(unsafe.Add(a, uint32(B)+112))
	m.StepsLeft = b - 1
	Fn9814(m, o, pN+8, 1, l2)
	a = m.M
	b = m.StepsLeft
	b5 = l2
	d5 = c
	d6 = G
	b6 = B
	d7 = p
	d8 = r
	d9 = t
	ea = k
ar:
	m.StepsLeft = b - 1
	Fn10059(m, b6, b5)
	a = m.M
	b = m.StepsLeft
	E = b5
	V = d5
	ad = d6
	L = b6
	aY = d7
	aZ = d8
	ae = d9
	af = ea
d:
	m.G0 = aY + 48
	kh = 0
	*(*int32)(unsafe.Add(a, uint32(V)+444)) = kh
	pQ = *(*int32)(unsafe.Add(a, uint32(E)))
	if pQ <= kh {
		goto by
	}
bz:
	pW = *(*int32)(unsafe.Add(a, uint32(L)))
	pX = *(*int32)(unsafe.Add(a, uint32(pW)+4))
	m.StepsLeft = b - 1
	m.T0[pX].(func(*base.Module, int32))(m, L)
	a = m.M
	b = m.StepsLeft
	C = V
	ai = ad
	q = ae
	aj = af
	goto a
j:
	be = 0
	m.StepsLeft = b - 1
	y = Fn8848(m, be, be, cy, be, l2)
	a = m.M
	b = m.StepsLeft
	eL = 25891414
	k7 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if be < k7 {
		R = eL
		goto e
	}
	eM = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = eM
	m.StepsLeft = b - 1
	eN = Fn9892(m, y, eG, eI, l2, W+12)
	a = m.M
	b = m.StepsLeft
	k8 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eM < k8 {
		R = eL
		goto e
	}
	k9 = *(*int32)(unsafe.Add(a, uint32(W)+12))
	if k9 <= 0 {
		goto bA
	}
	m.StepsLeft = b - 1
	la = Fn1015(m, 8469585, eG)
	a = m.M
	b = m.StepsLeft
	if la == 0 {
		R = eN
		goto e
	}
	eO = 0
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = eO
	m.StepsLeft = b - 1
	lb = Fn9892(m, y, 8469585, eI, l2, W+12)
	a = m.M
	b = m.StepsLeft
	lc = *(*int32)(unsafe.Add(a, uint32(l2)))
	if eO < lc {
		goto bB
	}
	eP = lb
bC:
	R = eP
e:
	if y == 0 {
		goto o
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(y)+4))
	if eQ != 0 {
		goto bD
	}
bE:
	cz = *(*int32)(unsafe.Add(a, uint32(y)+8))
	eS = 0
	if base.B2i32(cz == eS)|base.B2i32(cz == 25542640) == eS {
		goto bF
	}
bG:
	bg = *(*int32)(unsafe.Add(a, uint32(y)+16))
	eT = 0
	if base.B2i32(bg == 25542640)|base.B2i32(bg == eT)|base.B2i32(bg == y+20) == eT {
		goto bH
	}
bI:
	eU = 0
	*(*int32)(unsafe.Add(a, uint32(y)+84)) = eU
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = eU
	le = *(*int32)(unsafe.Add(a, uint32(y)+96))
	if base.B2i32(y == 25542640)|base.B2i32(le != 19700503) != 0 {
		goto o
	}
	lf = *(*int32)(unsafe.Add(a, uint32(y)+100))
	if lf != 19641227 {
		goto o
	}
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
o:
	m.G0 = W + 16
	goto bi
a5:
	cy = l0 + 19
	goto j
a6:
	k6 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	eJ = *(*int32)(unsafe.Add(a, uint32(k6)+4))
	if eJ != 0 {
		goto bJ
	}
	eK = 8637602
bK:
	cy = eK
	goto j
bJ:
	eK = eJ
	goto bK
bA:
	R = eN
	goto e
bB:
	eP = 25891414
	goto bC
bD:
	bf = eQ
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ld = *(*int32)(unsafe.Add(a, uint32(bf)+64))
	*(*int32)(unsafe.Add(a, uint32(bf)+64)) = ld - 1
	eR = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	if eR != 0 {
		bf = eR
		goto bL
	}
	goto bE
bF:
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
	goto bG
bH:
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	goto bI
bj:
	cA = az
bM:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = cA + 2
	lh = int32(*(*uint16)(unsafe.Add(a, uint32(cA+R))))
	if lh != 0 {
		cA = eV
		goto bM
	}
	eW = 1
	bh = (eV - 2) >> (uint(eW) % 32)
	if bh <= 1023 {
		goto bN
	}
	*(*int32)(unsafe.Add(a, uint32(c)+324)) = bh
	eX = 65512
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = R
	*(*uint16)(unsafe.Add(a, uint32(c)+320)) = uint16(eX)
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = bh + eW
	goto bk
bN:
	eX = bh<<5 | 8
	goto bO
bl:
	if o == D {
		goto m
	}
	e2 = e1 >> 5 << 1
	if e2 == 0 {
		goto m
	}
	base.MemoryCopy(m, c+386, c+322, e2)
	goto m
bm:
	lp = *(*int32)(unsafe.Add(a, uint32(D)+8))
	*(*int32)(unsafe.Add(a, uint32(o)+8)) = lp
	goto bn
bp:
	ly = 2
	*(*uint16)(unsafe.Add(a, uint32(o)+4)) = uint16(ly)
	fb = 0
	goto bs
bq:
	fa = lz
	goto br
p:
	C = en
	ai = 0
	q = eo
	aj = ep
	goto a
bw:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	en = c
	eo = t
	ep = k
	goto p
q:
	eh = 0
	qi = m.G0
	cg = qi - 48
	m.G0 = cg
	m.StepsLeft = b - 1
	ch = Fn8485(m, cg+12, eg, eh, eh, eh)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	qj = Fn8486(m, ah+4, ch)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ch))) = 25543456
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+4)))
	if qk != 2 {
		goto r
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(ch)+28))
	if a4 == 0 {
		goto r
	}
	ei = *(*int32)(unsafe.Add(a, uint32(a4)+8))
	ku = 0
	if base.B2i32(ei == ku)|base.B2i32(ei == 25542640) == ku {
		goto bP
	}
bQ:
	ej = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	kv = 0
	if base.B2i32(ej == kv)|base.B2i32(ej == 25542640) == kv {
		goto bR
	}
bS:
	if a4 == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
r:
	ek = 0
	m.StepsLeft = b - 1
	ci = Fn8485(m, cg+12, ef, ek, ek, ek)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ql = Fn8486(m, ah+40, ci)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ci))) = 25543456
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+4)))
	if qm != 2 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(ci)+28))
	if a5 == 0 {
		goto s
	}
	el = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	kw = 0
	if base.B2i32(el == kw)|base.B2i32(el == 25542640) == kw {
		goto bT
	}
bU:
	em = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	kx = 0
	if base.B2i32(em == kx)|base.B2i32(em == 25542640) == kx {
		goto bV
	}
bW:
	if a5 == 25542640 {
		goto s
	}
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
s:
	m.G0 = cg + 48
	qn = *(*int32)(unsafe.Add(a, uint32(ee)))
	if qn <= 0 {
		goto bX
	}
	qo = *(*int32)(unsafe.Add(a, uint32(ah)))
	qp = *(*int32)(unsafe.Add(a, uint32(qo)+4))
	m.StepsLeft = b - 1
	m.T0[qp].(func(*base.Module, int32))(m, ah)
	a = m.M
	b = m.StepsLeft
	en = cd
	eo = ce
	ep = cf
	goto p
t:
	if ag == 0 {
		goto bY
	}
	qe = *(*int32)(unsafe.Add(a, uint32(ag)+12))
	qf = *(*int32)(unsafe.Add(a, uint32(qe)))
	qg = *(*int32)(unsafe.Add(a, uint32(ag)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(qg)))
	ee = a3
	ah = ca
	cd = cb
	ef = qf
	ce = ag
	cf = cc
	eg = qh
	goto q
bZ:
	m.StepsLeft = b - 1
	b7 = Fn10179(m, he, hd, j, l2)
	a = m.M
	b = m.StepsLeft
	a1 = c + 188
	pY = *(*int32)(unsafe.Add(a, uint32(b7)))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+188))
	m.StepsLeft = b - 1
	m.T0[pZ].(func(*base.Module, int32, int32, int32))(m, b7, a1, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j))) = 25543456
	p0 = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if p0 != 2 {
		goto u
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if a2 == 0 {
		goto u
	}
	eb = *(*int32)(unsafe.Add(a, uint32(a2)+8))
	kj = 0
	if base.B2i32(eb == kj)|base.B2i32(eb == 25542640) == kj {
		goto b0
	}
b1:
	ec = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	kk = 0
	if base.B2i32(ec == kk)|base.B2i32(ec == 25542640) == kk {
		goto b2
	}
b3:
	if a2 == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(a1))) = 25837860
	p1 = int32(*(*uint8)(unsafe.Add(a, uint32(a1)+4)))
	if p1&4 == 0 {
		goto v
	}
	p2 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	kl = p2 - 4
	p3 = *(*int32)(unsafe.Add(a, uint32(kl)))
	km = p3 - 1
	*(*int32)(unsafe.Add(a, uint32(kl))) = km
	if km != 0 {
		goto v
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	kn = p4 - 4
	if kn == 25542640 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn1062(m, kn)
	a = m.M
	b = m.StepsLeft
v:
	b8 = c + 252
	*(*int32)(unsafe.Add(a, uint32(b8))) = 25837860
	p5 = int32(*(*uint8)(unsafe.Add(a, uint32(b8)+4)))
	if p5&4 == 0 {
		goto w
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	ko = p6 - 4
	p7 = *(*int32)(unsafe.Add(a, uint32(ko)))
	kp = p7 - 1
	*(*int32)(unsafe.Add(a, uint32(ko))) = kp
	if kp != 0 {
		goto w
	}
	p8 = *(*int32)(unsafe.Add(a, uint32(b8)+16))
	kq = p8 - 4
	if kq == 25542640 {
		goto w
	}
	m.StepsLeft = b - 1
	Fn1062(m, kq)
	a = m.M
	b = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if p9&4 == 0 {
		goto x
	}
	qa = *(*int32)(unsafe.Add(a, uint32(f)+16))
	kr = qa - 4
	qb = *(*int32)(unsafe.Add(a, uint32(kr)))
	ks = qb - 1
	*(*int32)(unsafe.Add(a, uint32(kr))) = ks
	if ks != 0 {
		goto x
	}
	qc = *(*int32)(unsafe.Add(a, uint32(f)+16))
	kt = qc - 4
	if kt == 25542640 {
		goto x
	}
	m.StepsLeft = b - 1
	Fn1062(m, kt)
	a = m.M
	b = m.StepsLeft
x:
	b9 = 0
	qd = *(*int32)(unsafe.Add(a, uint32(l2)))
	if b9 < qd {
		ee = l2
		ah = b7
		cd = c
		ef = b9
		ce = t
		cf = k
		eg = b9
		goto q
	}
	a3 = l2
	ca = b7
	cb = c
	ed = b9
	ag = t
	cc = k
	goto t
bt:
	cF = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+320)) = uint16(cF)
	cG = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = cG
	*(*uint16)(unsafe.Add(a, uint32(c)+256)) = uint16(cF)
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = cG
	*(*uint16)(unsafe.Add(a, uint32(c)+192)) = uint16(cF)
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = cG
	lC = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(lC)
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = 25543456
	j = c + 152
	lD = m.G0
	bi = lD - 32
	m.G0 = bi
	fc = *(*int32)(unsafe.Add(a, _consts[27]))
	if fc == 0 {
		goto b4
	}
	cH = fc
b5:
	if j == cH {
		goto b6
	}
	cI = c + 156
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(cI))))
	if lF != 2 {
		goto y
	}
	aA = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if aA == 0 {
		goto y
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	fd = 0
	if base.B2i32(cJ == fd)|base.B2i32(cJ == 25542640) == fd {
		goto b7
	}
b8:
	cK = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	fe = 0
	if base.B2i32(cK == fe)|base.B2i32(cK == 25542640) == fe {
		goto b9
	}
ca:
	if aA == 25542640 {
		goto y
	}
	m.StepsLeft = b - 1
	Fn1062(m, aA)
	a = m.M
	b = m.StepsLeft
y:
	lG = 0
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(lG)
	m.StepsLeft = b - 1
	Fn8478(m, cI, cH+4)
	a = m.M
	b = m.StepsLeft
b6:
	m.G0 = bi + 32
	e = c + 88
	lH = *(*int32)(unsafe.Add(a, uint32(ak)))
	lI = *(*int32)(unsafe.Add(a, uint32(lH)+12))
	m.StepsLeft = b - 1
	m.T0[lI].(func(*base.Module, int32, int32))(m, e, ak)
	a = m.M
	b = m.StepsLeft
	ff = 0
	m.StepsLeft = b - 1
	f = Fn8750(m, c+316, e, ff)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if lJ&4 == ff {
		goto z
	}
	lK = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fg = lK - 4
	lL = *(*int32)(unsafe.Add(a, uint32(fg)))
	fh = lL - 1
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	if fh != 0 {
		goto z
	}
	lM = *(*int32)(unsafe.Add(a, uint32(e)+16))
	fi = lM - 4
	if fi == 25542640 {
		goto z
	}
	m.StepsLeft = b - 1
	Fn1062(m, fi)
	a = m.M
	b = m.StepsLeft
z:
	fj = 47
	cL = 0
	lN = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fk = int32(*(*int16)(unsafe.Add(a, uint32(c)+320)))
	if fk < cL {
		goto cb
	}
	bj = fk >> 5
cc:
	fl = 0
	lO = m.G0
	cM = lO - 16
	m.G0 = cM
	lP = *(*int32)(unsafe.Add(a, uint32(f)+16))
	lQ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fm = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	*(*uint16)(unsafe.Add(a, uint32(cM)+14)) = uint16(fj)
	if fm&2 != 0 {
		goto cd
	}
	cN = lP
ce:
	fn = base.I32_extend16_s(fm)
	if fn < 0 {
		goto cf
	}
	bk = fn >> 5
cg:
	if cL < bk {
		goto ch
	}
	cO = bk
ci:
	fo = bk - cO
	if bj < fo {
		goto cj
	}
	fp = fo
ck:
	fq = 0
	if fq <= bj {
		goto cl
	}
	cP = fq
cm:
	if cP <= 0 {
		bm = fl
		goto as
	}
	bl = cN + cO<<1
	fr = cP << 1
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lR = int32(*(*uint16)(unsafe.Add(a, uint32(bl))))
	if fj == lR {
		goto co
	}
	fs = 2
	ft = fr - fs
	if ft != 0 {
		bl = bl + fs
		fr = ft
		goto cn
	}
	bm = fl
as:
	m.G0 = cM + 16
	if bm != 0 {
		goto cp
	}
	X = -1
cq:
	lS = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fu = int32(*(*int16)(unsafe.Add(a, uint32(c)+320)))
	if fu < 0 {
		goto cr
	}
	bn = fu >> 5
cs:
	lT = m.G0
	cQ = lT - 16
	m.G0 = cQ
	fv = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if fv&1 == 0 {
		goto ct
	}
	bt = -1
cu:
	m.G0 = cQ + 16
	if X < bt {
		goto cv
	}
	if l0 != j {
		goto cw
	}
cx:
	m.StepsLeft = b - 1
	mY = Fn8750(m, c+188, f, 0)
	a = m.M
	b = m.StepsLeft
	hd = 3
cy:
	m.StepsLeft = b - 1
	he = Fn1061(m, 268)
	a = m.M
	b = m.StepsLeft
	if he != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	*(*int32)(unsafe.Add(a, uint32(j))) = 25543456
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(j)+4)))
	if mZ != 2 {
		goto A
	}
	aO = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if aO == 0 {
		goto A
	}
	dk = *(*int32)(unsafe.Add(a, uint32(aO)+8))
	hf = 0
	if base.B2i32(dk == hf)|base.B2i32(dk == 25542640) == hf {
		goto cz
	}
cA:
	dl = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	hg = 0
	if base.B2i32(dl == hg)|base.B2i32(dl == 25542640) == hg {
		goto cB
	}
cC:
	if aO == 25542640 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
A:
	bG = c + 188
	*(*int32)(unsafe.Add(a, uint32(bG))) = 25837860
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+4)))
	if m0&4 == 0 {
		goto B
	}
	m1 = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	hh = m1 - 4
	m2 = *(*int32)(unsafe.Add(a, uint32(hh)))
	hi = m2 - 1
	*(*int32)(unsafe.Add(a, uint32(hh))) = hi
	if hi != 0 {
		goto B
	}
	m3 = *(*int32)(unsafe.Add(a, uint32(bG)+16))
	hj = m3 - 4
	if hj == 25542640 {
		goto B
	}
	m.StepsLeft = b - 1
	Fn1062(m, hj)
	a = m.M
	b = m.StepsLeft
B:
	bH = c + 252
	*(*int32)(unsafe.Add(a, uint32(bH))) = 25837860
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(bH)+4)))
	if m4&4 == 0 {
		goto C
	}
	m5 = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	hk = m5 - 4
	m6 = *(*int32)(unsafe.Add(a, uint32(hk)))
	hl = m6 - 1
	*(*int32)(unsafe.Add(a, uint32(hk))) = hl
	if hl != 0 {
		goto C
	}
	m7 = *(*int32)(unsafe.Add(a, uint32(bH)+16))
	hm = m7 - 4
	if hm == 25542640 {
		goto C
	}
	m.StepsLeft = b - 1
	Fn1062(m, hm)
	a = m.M
	b = m.StepsLeft
C:
	*(*int32)(unsafe.Add(a, uint32(f))) = 25837860
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+4)))
	if m8&4 == 0 {
		goto D
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hn = m9 - 4
	na = *(*int32)(unsafe.Add(a, uint32(hn)))
	ho = na - 1
	*(*int32)(unsafe.Add(a, uint32(hn))) = ho
	if ho != 0 {
		goto D
	}
	nb = *(*int32)(unsafe.Add(a, uint32(f)+16))
	hp = nb - 4
	if hp == 25542640 {
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, hp)
	a = m.M
	b = m.StepsLeft
D:
	en = c
	eo = t
	ep = k
	goto p
b4:
	*(*int32)(unsafe.Add(a, uint32(bi)+28)) = 0
	m.StepsLeft = b - 1
	lE = Fn8475(m, bi+28)
	a = m.M
	b = m.StepsLeft
	cH = lE
	goto b5
b7:
	m.StepsLeft = b - 1
	Fn1062(m, cJ)
	a = m.M
	b = m.StepsLeft
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn1062(m, cK)
	a = m.M
	b = m.StepsLeft
	goto ca
cb:
	bj = lN
	goto cc
cd:
	cN = f + 6
	goto ce
cf:
	bk = lQ
	goto cg
ch:
	cO = cL
	goto ci
cj:
	fp = bj
	goto ck
cl:
	cP = fp
	goto cm
co:
	bm = bl
	goto as
cp:
	X = (bm - cN) >> 1
	goto cq
cr:
	bn = lS
	goto cs
ct:
	lU = *(*int32)(unsafe.Add(a, uint32(f)+16))
	lV = *(*int32)(unsafe.Add(a, uint32(f)+8))
	lW = 47
	*(*uint16)(unsafe.Add(a, uint32(cQ)+14)) = uint16(lW)
	fw = 0
	cR = base.I32_extend16_s(fv)
	if cR&2 != 0 {
		goto cD
	}
	bo = lU
cE:
	if cR < 0 {
		goto cF
	}
	bp = cR >> 5
cG:
	fx = 0
	if bp <= fx {
		goto cH
	}
	bq = fx
cI:
	fy = bp - bq
	if bn < fy {
		goto cJ
	}
	fz = fy
cK:
	fA = 0
	if fA <= bn {
		goto cL
	}
	cS = fA
cM:
	if cS <= 0 {
		bs = fw
		goto at
	}
	fB = 1
	br = cS << (uint(fB) % 32)
cN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lX = int32(*(*uint16)(unsafe.Add(a, uint32(bq<<(uint(fB)%32)+bo-2+br))))
	if lX != 47 {
		goto cO
	}
	bs = bq<<1 + bo + br - 2
at:
	if bs != 0 {
		goto cP
	}
	fD = -1
cQ:
	bt = fD
	goto cu
cD:
	bo = f + 6
	goto cE
cF:
	bp = lV
	goto cG
cH:
	bq = bp
	goto cI
cJ:
	fz = bn
	goto cK
cL:
	cS = fz
	goto cM
cO:
	fC = br - 2
	if fC != 0 {
		br = fC
		goto cN
	}
	bs = fw
	goto at
cP:
	fD = (bs - bo) >> 1
	goto cQ
cv:
	aB = 0
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = aB
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+40)) = uint16(aB)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 41
	lY = m.G0
	lZ = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fE = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	cT = base.I32_extend16_s(fE)
	if cT < aB {
		goto cR
	}
	bu = cT >> 5
cS:
	if aB < bu {
		goto cT
	}
	bv = bu
cU:
	if fE&17 == 0 {
		goto cV
	}
cW:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	fL = c + 92
	fM = f + bv<<1 + 6
cX:
	l3 = 1
	*(*uint16)(unsafe.Add(a, uint32(fL))) = uint16(l3)
	fN = 0
	fP = fN
	fQ = fN
	fR = fM
cY:
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = fP
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = fQ
	*(*int32)(unsafe.Add(a, uint32(lY-16)+12)) = fR
	N = c + 32
	fS = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	cV = base.I32_extend16_s(fS)
	if fS&17 != 0 {
		am = 0
		goto au
	}
	if cV&2 != 0 {
		am = c + 94
		goto au
	}
	l4 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	am = l4
au:
	l5 = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < l5 {
		goto E
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if cV < 0 {
		goto cZ
	}
	O = cV >> 5
c0:
	bw = am
	aC = O
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aC < 0 {
		goto c2
	}
	if aC == 0 {
		goto av
	}
	l7 = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	bx = l7
	fU = aC - 1
c3:
	if uint32(bx&65535) <= 127 {
		goto c4
	}
c5:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 26
c6:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if mh&4 == 0 {
		goto F
	}
	mi = *(*int32)(unsafe.Add(a, uint32(e)+16))
	ga = mi - 4
	mj = *(*int32)(unsafe.Add(a, uint32(ga)))
	gb = mj - 1
	*(*int32)(unsafe.Add(a, uint32(ga))) = gb
	if gb != 0 {
		goto F
	}
	mk = *(*int32)(unsafe.Add(a, uint32(e)+16))
	gc = mk - 4
	if gc == 25542640 {
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, gc)
	a = m.M
	b = m.StepsLeft
F:
	Y = c + 252
	gd = 1
	cY = X + gd
	cZ = bt + (X ^ -1)
	ge = int32(*(*uint16)(unsafe.Add(a, uint32(Y)+4)))
	if ge&gd != 0 {
		goto c7
	}
	mm = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	gf = base.I32_extend16_s(ge)
	if gf < 0 {
		goto c8
	}
	gg = gf >> 5
c9:
	gh = gg
da:
	mn = *(*int32)(unsafe.Add(a, uint32(f)+16))
	gi = int32(*(*uint16)(unsafe.Add(a, uint32(f)+4)))
	if gi&2 != 0 {
		goto db
	}
	gj = mn
dc:
	mo = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gk = base.I32_extend16_s(gi)
	if gk < 0 {
		goto dd
	}
	bD = gk >> 5
de:
	if cY < bD {
		goto df
	}
	gl = bD
dg:
	gm = 0
	if gm <= cY {
		goto dh
	}
	c0 = gm
di:
	gn = bD - c0
	if cZ < gn {
		goto dj
	}
	gp = gn
dk:
	gq = 0
	if gq <= cZ {
		goto dl
	}
	gr = gq
dm:
	m.StepsLeft = b - 1
	mp = Fn8759(m, Y, 0, gh, gj, c0, gr)
	a = m.M
	b = m.StepsLeft
	bE = c + 188
	gs = int32(*(*uint16)(unsafe.Add(a, uint32(bE)+4)))
	if gs&1 != 0 {
		goto dn
	}
	gu = gs
do:
	gv = 0
	mq = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	gw = base.I32_extend16_s(gu)
	if gw < gv {
		goto dp
	}
	gx = gw >> 5
dq:
	mr = *(*int32)(unsafe.Add(a, uint32(f)+16))
	aD = int32(*(*int16)(unsafe.Add(a, uint32(f)+4)))
	if aD&2 != 0 {
		goto dr
	}
	gy = mr
ds:
	c1 = bt + 1
	if c1 < 0 {
		goto dt
	}
	gz = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gA = aD >> 5
	if aD < 0 {
		goto du
	}
	c2 = gA
dv:
	if c1 < c2 {
		goto dw
	}
	gB = c2
dx:
	gC = gA
	gD = gz
	aE = gB
dy:
	if aD < 0 {
		goto dz
	}
	aF = gC
dA:
	if aE < aF {
		goto dB
	}
	gE = aF
dC:
	gF = 0
	if gF <= aE {
		goto dD
	}
	c3 = gF
dE:
	c4 = aF - aE
	gG = aF - c3
	if c4 < gG {
		goto dF
	}
	gH = gG
dG:
	gI = 0
	if gI <= c4 {
		goto dH
	}
	gJ = gI
dI:
	m.StepsLeft = b - 1
	mt = Fn8759(m, bE, gv, gx, gy, c3, gJ)
	a = m.M
	b = m.StepsLeft
	c5 = *(*int32)(unsafe.Add(a, uint32(N)))
	mu = m.G0
	P = mu - 16
	m.G0 = P
	if c5 != 0 {
		goto dJ
	}
	gK = *(*int32)(unsafe.Add(a, _consts[27]))
	if gK == 0 {
		goto dK
	}
	gL = gK
dL:
	mz = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(mz)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25543456
	m.StepsLeft = b - 1
	Fn8478(m, c+92, gL+4)
	a = m.M
	b = m.StepsLeft
dM:
	m.G0 = P + 16
	if j == e {
		goto G
	}
	aG = c + 92
	an = c + 156
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	if mA != 2 {
		goto H
	}
	aH = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if aH == 0 {
		goto H
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	gM = 0
	if base.B2i32(c6 == gM)|base.B2i32(c6 == 25542640) == gM {
		goto dN
	}
dO:
	c7 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	gN = 0
	if base.B2i32(c7 == gN)|base.B2i32(c7 == 25542640) == gN {
		goto dP
	}
dQ:
	if aH == 25542640 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, aH)
	a = m.M
	b = m.StepsLeft
H:
	mB = 0
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(mB)
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	switch mC {
	case 0:
		goto G
	case 1:
		goto dR
	case 2:
		goto dS
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cR:
	bu = lZ
	goto cS
cT:
	bv = aB
	goto cU
dT:
	if uint32(al) <= 1023 {
		goto dU
	}
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = al
	fO = 65512
dV:
	*(*uint16)(unsafe.Add(a, uint32(fH))) = uint16(fO)
	fP = al
	fQ = cU
	fR = cU
	goto cY
aw:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	fH = c + 92
	cU = fG + bv<<1
	fI = bu - bv
	if X < fI {
		goto dW
	}
	fJ = fI
dX:
	fK = 0
	if fK <= X {
		goto dY
	}
	al = fK
dZ:
	if 0 <= al {
		goto dT
	}
	fL = fH
	fM = cU
	goto cX
cV:
	if cT&2 != 0 {
		goto d0
	}
	fF = *(*int32)(unsafe.Add(a, uint32(f)+16))
	if fF != 0 {
		fG = fF
		goto aw
	}
	goto cW
d0:
	fG = f + 6
	goto aw
dW:
	fJ = X
	goto dX
dY:
	al = fJ
	goto dZ
dU:
	fO = al<<5 | 8
	goto dV
E:
	goto c6
cZ:
	O = l6
	goto c0
av:
	l9 = *(*int32)(unsafe.Add(a, uint32(N)+52))
	fV = 0
	m.StepsLeft = b - 1
	ma = Fn8438(m, N, O+l9+1, fV, l2)
	a = m.M
	b = m.StepsLeft
	if ma == fV {
		goto E
	}
	fW = *(*int32)(unsafe.Add(a, uint32(N)+52))
	fX = *(*int32)(unsafe.Add(a, uint32(N)))
	if 0 < O {
		goto d1
	}
	f7 = fX
	f8 = fW
d2:
	f9 = f8 + O
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = f9
	mg = 0
	*(*uint8)(unsafe.Add(a, uint32(f9+f7))) = uint8(mg)
	goto E
c2:
	fT = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	if fT != 0 {
		bx = fT
		fU = aC
		goto c3
	}
	goto av
c4:
	l8 = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bx)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(l8)>>(uint(bx)%32))&1 != 0 {
		bw = bw + 2
		aC = fU
		goto c1
	}
	goto c5
d1:
	cW = fW + fX
	if O&1 != 0 {
		goto d3
	}
	f0 = cW
	f1 = am
	f2 = O
d4:
	if O != 1 {
		goto d5
	}
d6:
	me = *(*int32)(unsafe.Add(a, uint32(N)))
	mf = *(*int32)(unsafe.Add(a, uint32(N)+52))
	f7 = me
	f8 = mf
	goto d2
d3:
	by = int32(*(*uint16)(unsafe.Add(a, uint32(am))))
	if uint32(by) <= 127 {
		goto d7
	}
d8:
	fY = 0
d9:
	*(*uint8)(unsafe.Add(a, uint32(cW))) = uint8(fY)
	fZ = 1
	f0 = cW + fZ
	f1 = am + 2
	f2 = O - fZ
	goto d4
d7:
	mb = *(*int32)(unsafe.Add(a, uint32(int32(uint32(by)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(mb)>>(uint(by)%32))&1 != 0 {
		fY = by
		goto d9
	}
	goto d8
d5:
	bz = f0
	bA = f1
	f3 = f2 + 2
ea:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(bA))))
	if uint32(bB) <= 127 {
		goto eb
	}
ec:
	f4 = 0
ed:
	*(*uint8)(unsafe.Add(a, uint32(bz))) = uint8(f4)
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(bA+2))))
	if uint32(bC) <= 127 {
		goto ee
	}
ef:
	f5 = 0
eg:
	*(*uint8)(unsafe.Add(a, uint32(bz+1))) = uint8(f5)
	cX = 2
	f6 = f3 - cX
	if cX < f6 {
		bz = bz + cX
		bA = bA + 4
		f3 = f6
		goto ea
	}
	goto d6
eb:
	mc = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bB)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(mc)>>(uint(bB)%32))&1 != 0 {
		f4 = bB
		goto ed
	}
	goto ec
ee:
	md = *(*int32)(unsafe.Add(a, uint32(int32(uint32(bC)>>3)&8188)+uint32(_consts[30])))
	if int32(uint32(md)>>(uint(bC)%32))&1 != 0 {
		f5 = bC
		goto eg
	}
	goto ef
c7:
	ml = 2
	*(*uint16)(unsafe.Add(a, uint32(Y)+4)) = uint16(ml)
	gh = 0
	goto da
c8:
	gg = mm
	goto c9
db:
	gj = f + 6
	goto dc
dd:
	bD = mo
	goto de
df:
	gl = cY
	goto dg
dh:
	c0 = gl
	goto di
dj:
	gp = cZ
	goto dk
dl:
	gr = gp
	goto dm
dn:
	gt = 2
	*(*uint16)(unsafe.Add(a, uint32(bE)+4)) = uint16(gt)
	gu = gt
	goto do
dp:
	gx = mq
	goto dq
dr:
	gy = f + 6
	goto ds
dt:
	ms = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gC = aD >> 5
	gD = ms
	aE = 0
	goto dy
du:
	c2 = gz
	goto dv
dw:
	gB = c1
	goto dx
dz:
	aF = gD
	goto dA
dB:
	gE = aE
	goto dC
dD:
	c3 = gE
	goto dE
dF:
	gH = c4
	goto dG
dH:
	gJ = gH
	goto dI
dJ:
	bF = 0
	m.StepsLeft = b - 1
	mv = Fn8485(m, e, 8637602, bF, bF, bF)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = c5
	m.StepsLeft = b - 1
	mw = Fn1018(m, c5)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = mw
	qB = *(*int64)(unsafe.Add(a, uint32(P)+8))
	*(*int64)(unsafe.Add(a, uint32(P))) = qB
	m.StepsLeft = b - 1
	mx = Fn8479(m, mv, P, bF)
	a = m.M
	b = m.StepsLeft
	goto dM
dK:
	*(*int32)(unsafe.Add(a, uint32(P)+8)) = 0
	m.StepsLeft = b - 1
	my = Fn8475(m, P+8)
	a = m.M
	b = m.StepsLeft
	gL = my
	goto dL
ax:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25543456
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if mK != 2 {
		goto I
	}
	aI = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if aI == 0 {
		goto I
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	gO = 0
	if base.B2i32(c8 == gO)|base.B2i32(c8 == 25542640) == gO {
		goto eh
	}
ei:
	c9 = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	gP = 0
	if base.B2i32(c9 == gP)|base.B2i32(c9 == 25542640) == gP {
		goto ej
	}
ek:
	if aI == 25542640 {
		goto I
	}
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
I:
	gQ = 25895780
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = gQ
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = gQ
	mL = 424
	*(*uint16)(unsafe.Add(a, uint32(c)+92)) = uint16(mL)
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+100)) = 14
	aJ = int32(*(*int16)(unsafe.Add(a, uint32(Y)+4)))
	gR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if gR&1 != 0 {
		goto el
	}
	if aJ&1 != 0 {
		aM = 255
		goto f
	}
	mM = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	if aJ < 0 {
		goto em
	}
	Z = aJ >> 5
en:
	gS = Z & (Z >> 31)
	gT = Z - gS
	if Z < gT {
		goto eo
	}
	gU = gT
ep:
	gV = 0
	if gV <= Z {
		goto eq
	}
	ao = gV
er:
	mN = *(*int32)(unsafe.Add(a, uint32(e)+16))
	da = base.I32_extend16_s(gR)
	if da&2 != 0 {
		goto es
	}
	db = mN
et:
	if db == 0 {
		goto eu
	}
	mO = *(*int32)(unsafe.Add(a, uint32(e)+8))
	if da < 0 {
		goto ev
	}
	aK = da >> 5
ew:
	gW = 0
	if gW < aK {
		goto ex
	}
	aL = gW
ey:
	mP = base.B2i32(ao < aL)
	dc = base.B2i32(aL < ao) - mP
	if ao < aL {
		goto ez
	}
	dd = aL
eA:
	if dd <= 0 {
		aM = dc
		goto f
	}
	mQ = *(*int32)(unsafe.Add(a, uint32(Y)+16))
	if aJ&2 != 0 {
		goto eB
	}
	gX = mQ
eC:
	gY = gS<<1 + gX
	gZ = db + aK>>31&aK<<1
	if gY == gZ {
		aM = dc
		goto f
	}
	g0 = dd + 1
	de = gY
	df = gZ
eD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g1 = int32(*(*uint16)(unsafe.Add(a, uint32(de))))
	g2 = int32(*(*uint16)(unsafe.Add(a, uint32(df))))
	if g1 == g2 {
		goto eE
	}
	aM = int32(uint32(g1-g2)>>15) | 1
f:
	dg = base.I32_extend8_s(aM)
ay:
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if mR&4 == 0 {
		goto J
	}
	mS = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g6 = mS - 4
	mT = *(*int32)(unsafe.Add(a, uint32(g6)))
	g7 = mT - 1
	*(*int32)(unsafe.Add(a, uint32(g6))) = g7
	if g7 != 0 {
		goto J
	}
	mU = *(*int32)(unsafe.Add(a, uint32(e)+16))
	g8 = mU - 4
	if g8 == 25542640 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, g8)
	a = m.M
	b = m.StepsLeft
J:
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+40)))
	if mV == 0 {
		goto az
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(N)))
	if g9 == 25542640 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn1062(m, g9)
	a = m.M
	b = m.StepsLeft
az:
	if dg != 0 {
		goto eF
	}
	ha = 0
eG:
	hd = ha
	goto cy
G:
	goto ax
dN:
	m.StepsLeft = b - 1
	Fn1062(m, c6)
	a = m.M
	b = m.StepsLeft
	goto dO
dP:
	m.StepsLeft = b - 1
	Fn1062(m, c7)
	a = m.M
	b = m.StepsLeft
	goto dQ
dR:
	qD = *(*int64)(unsafe.Add(a, uint32(aG)+24))
	*(*int64)(unsafe.Add(a, uint32(an)+24)) = qD
	qE = *(*int64)(unsafe.Add(a, uint32(aG)+16))
	*(*int64)(unsafe.Add(a, uint32(an)+16)) = qE
	qF = *(*int64)(unsafe.Add(a, uint32(aG)+8))
	*(*int64)(unsafe.Add(a, uint32(an)+8)) = qF
	qG = *(*int64)(unsafe.Add(a, uint32(aG)))
	*(*int64)(unsafe.Add(a, uint32(an))) = qG
	goto G
dS:
	mD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	mE = 2
	*(*uint8)(unsafe.Add(a, uint32(j)+4)) = uint8(mE)
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = mD
	mF = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+4)) = uint8(mF)
	mG = *(*int32)(unsafe.Add(a, uint32(e)+13))
	*(*int32)(unsafe.Add(a, uint32(j)+13)) = mG
	qC = *(*int64)(unsafe.Add(a, uint32(e)+5))
	*(*int64)(unsafe.Add(a, uint32(j)+5)) = qC
	mH = *(*int32)(unsafe.Add(a, uint32(e)+17))
	*(*int32)(unsafe.Add(a, uint32(j)+17)) = mH
	mI = int32(*(*uint16)(unsafe.Add(a, uint32(e)+21)))
	*(*uint16)(unsafe.Add(a, uint32(j)+21)) = uint16(mI)
	mJ = *(*int32)(unsafe.Add(a, uint32(e)+23))
	*(*int32)(unsafe.Add(a, uint32(j)+23)) = mJ
	goto ax
eh:
	m.StepsLeft = b - 1
	Fn1062(m, c8)
	a = m.M
	b = m.StepsLeft
	goto ei
ej:
	m.StepsLeft = b - 1
	Fn1062(m, c9)
	a = m.M
	b = m.StepsLeft
	goto ek
el:
	dg = base.I32_extend8_s((aJ ^ -1) & 1)
	goto ay
em:
	Z = mM
	goto en
eo:
	gU = Z
	goto ep
eq:
	ao = gU
	goto er
es:
	db = c + 94
	goto et
eu:
	dg = base.I32_extend8_s(base.B2i32(ao != 0))
	goto ay
ev:
	aK = mO
	goto ew
ex:
	aL = aK
	goto ey
ez:
	dd = ao
	goto eA
eB:
	gX = c + 258
	goto eC
eE:
	g3 = 2
	g4 = 1
	g5 = g0 - g4
	if g4 < g5 {
		g0 = g5
		de = de + g3
		df = df + g3
		goto eD
	}
	aM = dc
	goto f
eF:
	ha = 3
	goto eG
cw:
	dh = c + 156
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(dh))))
	if mW != 2 {
		goto K
	}
	aN = *(*int32)(unsafe.Add(a, uint32(j)+28))
	if aN == 0 {
		goto K
	}
	di = *(*int32)(unsafe.Add(a, uint32(aN)+8))
	hb = 0
	if base.B2i32(di == hb)|base.B2i32(di == 25542640) == hb {
		goto eH
	}
eI:
	dj = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	hc = 0
	if base.B2i32(dj == hc)|base.B2i32(dj == 25542640) == hc {
		goto eJ
	}
eK:
	if aN == 25542640 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, aN)
	a = m.M
	b = m.StepsLeft
K:
	mX = 0
	*(*uint8)(unsafe.Add(a, uint32(dh))) = uint8(mX)
	m.StepsLeft = b - 1
	Fn8478(m, dh, l0+4)
	a = m.M
	b = m.StepsLeft
	goto cx
eH:
	m.StepsLeft = b - 1
	Fn1062(m, di)
	a = m.M
	b = m.StepsLeft
	goto eI
eJ:
	m.StepsLeft = b - 1
	Fn1062(m, dj)
	a = m.M
	b = m.StepsLeft
	goto eK
cz:
	m.StepsLeft = b - 1
	Fn1062(m, dk)
	a = m.M
	b = m.StepsLeft
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn1062(m, dl)
	a = m.M
	b = m.StepsLeft
	goto cC
bu:
	*(*int32)(unsafe.Add(a, uint32(c)+332)) = 25895808
	nc = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+320)) = uint16(nc)
	hq = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+316)) = hq
	*(*int32)(unsafe.Add(a, uint32(c)+328)) = 2
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 25895812
	nd = 72
	*(*uint16)(unsafe.Add(a, uint32(c)+256)) = uint16(nd)
	*(*int32)(unsafe.Add(a, uint32(c)+252)) = hq
	*(*int32)(unsafe.Add(a, uint32(c)+264)) = 3
	aa = c + 316
	ab = c + 252
	ne = *(*int32)(unsafe.Add(a, uint32(o)+8))
	hr = int32(*(*int16)(unsafe.Add(a, uint32(o)+4)))
	if hr < 0 {
		goto eL
	}
	hs = hr >> 5
eM:
	nf = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	ht = int32(*(*int16)(unsafe.Add(a, uint32(aa)+4)))
	if ht < 0 {
		goto eN
	}
	hu = ht >> 5
eO:
	ng = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	hv = int32(*(*int16)(unsafe.Add(a, uint32(ab)+4)))
	if hv < 0 {
		goto eP
	}
	hw = hv >> 5
eQ:
	m.StepsLeft = b - 1
	Fn8777(m, o, hs, aa, hu, ab, hw)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ab))) = 25837860
	nh = int32(*(*uint8)(unsafe.Add(a, uint32(ab)+4)))
	if nh&4 == 0 {
		goto L
	}
	ni = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	hx = ni - 4
	nj = *(*int32)(unsafe.Add(a, uint32(hx)))
	hy = nj - 1
	*(*int32)(unsafe.Add(a, uint32(hx))) = hy
	if hy != 0 {
		goto L
	}
	nk = *(*int32)(unsafe.Add(a, uint32(ab)+16))
	hz = nk - 4
	if hz == 25542640 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, hz)
	a = m.M
	b = m.StepsLeft
L:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = 25895812
	*(*int32)(unsafe.Add(a, uint32(aa))) = 25837860
	nl = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+4)))
	if nl&4 == 0 {
		goto M
	}
	nm = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	hA = nm - 4
	nn = *(*int32)(unsafe.Add(a, uint32(hA)))
	hB = nn - 1
	*(*int32)(unsafe.Add(a, uint32(hA))) = hB
	if hB != 0 {
		goto M
	}
	no = *(*int32)(unsafe.Add(a, uint32(aa)+16))
	hC = no - 4
	if hC == 25542640 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, hC)
	a = m.M
	b = m.StepsLeft
M:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = 25895808
	goto bv
eL:
	hs = ne
	goto eM
eN:
	hu = nf
	goto eO
eP:
	hw = ng
	goto eQ
eR:
	pO = *(*int32)(unsafe.Add(a, uint32(aw)))
	pP = *(*int32)(unsafe.Add(a, uint32(pO)+4))
	m.StepsLeft = b - 1
	m.T0[pP].(func(*base.Module, int32))(m, aw)
	a = m.M
	b = m.StepsLeft
	E = au
	V = aS
	ad = aT
	L = av
	aY = U
	aZ = aU
	ae = aV
	af = aW
	goto d
bx:
	ns = *(*int32)(unsafe.Add(a, uint32(B)+112))
	m.StepsLeft = b - 1
	Fn9814(m, o, ns+8, 2, l2)
	a = m.M
	b = m.StepsLeft
	if r != 11 {
		b5 = l2
		d5 = c
		d6 = G
		b6 = B
		d7 = p
		d8 = r
		d9 = t
		ea = k
		goto ar
	}
	m.StepsLeft = b - 1
	u = Fn1061(m, 20)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto eS
	}
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 25543456
	nu = *(*int32)(unsafe.Add(a, uint32(B)+112))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)+744))
	hF = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+16)) = uint8(hF)
	hG = p + 16
	m.StepsLeft = b - 1
	Fn8478(m, hG, nv+1932)
	a = m.M
	b = m.StepsLeft
	kG = 0
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = kG
	*(*int32)(unsafe.Add(a, uint32(u))) = 25886280
	*(*int64)(unsafe.Add(a, uint32(u)+12)) = kG
	nw = *(*int32)(unsafe.Add(a, uint32(l2)))
	if hF < nw {
		au = l2
		aS = c
		aT = G
		av = B
		aw = u
		U = p
		aU = r
		aV = t
		aW = k
		goto N
	}
	m.StepsLeft = b - 1
	aP = Fn1061(m, 36)
	a = m.M
	b = m.StepsLeft
	if aP == 0 {
		goto eT
	}
	hH = 0
	*(*uint8)(unsafe.Add(a, uint32(aP)+4)) = uint8(hH)
	*(*int32)(unsafe.Add(a, uint32(aP))) = 25543456
	hI = aP + 4
	m.StepsLeft = b - 1
	Fn8478(m, hI, hG)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = aP
	nx = int32(*(*uint8)(unsafe.Add(a, uint32(p)+16)))
	if nx == hH {
		goto aA
	}
	ny = int32(*(*uint8)(unsafe.Add(a, uint32(hI))))
	if ny != 0 {
		goto aA
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	au = l2
	aS = c
	aT = G
	av = B
	aw = u
	U = p
	aU = r
	aV = t
	aW = k
N:
	*(*int32)(unsafe.Add(a, uint32(U)+12)) = 25543456
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(U)+16)))
	if pJ != 2 {
		goto O
	}
	aX = *(*int32)(unsafe.Add(a, uint32(U)+40))
	if aX == 0 {
		goto O
	}
	d2 = *(*int32)(unsafe.Add(a, uint32(aX)+8))
	ke = 0
	if base.B2i32(d2 == ke)|base.B2i32(d2 == 25542640) == ke {
		goto eU
	}
eV:
	d3 = *(*int32)(unsafe.Add(a, uint32(aX)+4))
	kf = 0
	if base.B2i32(d3 == kf)|base.B2i32(d3 == 25542640) == kf {
		goto eW
	}
eX:
	if aX == 25542640 {
		goto O
	}
	m.StepsLeft = b - 1
	Fn1062(m, aX)
	a = m.M
	b = m.StepsLeft
O:
	pK = *(*int32)(unsafe.Add(a, uint32(au)))
	if 0 < pK {
		goto eR
	}
	kg = *(*int32)(unsafe.Add(a, uint32(av)+112))
	d4 = *(*int32)(unsafe.Add(a, uint32(kg)+40))
	if d4 != 0 {
		goto eY
	}
eZ:
	*(*int32)(unsafe.Add(a, uint32(kg)+40)) = aw
	b5 = au
	d5 = aS
	d6 = aT
	b6 = av
	d7 = U
	d8 = aU
	d9 = aV
	ea = aW
	goto ar
eS:
	nt = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < nt {
		E = l2
		V = c
		ad = G
		L = B
		aY = p
		aZ = r
		ae = t
		af = k
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	E = l2
	V = c
	ad = G
	L = B
	aY = p
	aZ = r
	ae = t
	af = k
	goto d
eT:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = 0
	au = l2
	aS = c
	aT = G
	av = B
	aw = u
	U = p
	aU = r
	aV = t
	aW = k
	goto N
aA:
	ap = p + 12
	m.StepsLeft = b - 1
	nz = Fn9974(m, ap, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u)+8)) = nz
	nA = m.G0
	d = nA - 240
	m.G0 = d
	nB = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < nB {
		goto c
	}
	bI = *(*int32)(unsafe.Add(a, uint32(u)+4))
	if bI == 0 {
		goto P
	}
	bJ = -1
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = 12
	dm = *(*int32)(unsafe.Add(a, uint32(bI)))
	nC = *(*int32)(unsafe.Add(a, uint32(dm)+28))
	dn = bJ*hJ + hJ
	hK = bJ
e0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = hK + 1
	if nC <= bK {
		goto e1
	}
	hL = *(*int32)(unsafe.Add(a, uint32(dm)))
	hM = dn + 12
	nD = *(*int32)(unsafe.Add(a, uint32(hL+dn)))
	if nD < 0 {
		dn = hM
		hK = bK
		goto e0
	}
	do = *(*int32)(unsafe.Add(a, uint32(hM+hL-8)))
	if do == 0 {
		bJ = bK
		goto aB
	}
	nE = *(*int32)(unsafe.Add(a, uint32(do)))
	nF = *(*int32)(unsafe.Add(a, uint32(nE)+4))
	m.StepsLeft = b - 1
	m.T0[nF].(func(*base.Module, int32))(m, do)
	a = m.M
	b = m.StepsLeft
	bJ = bK
	goto aB
c:
	m.G0 = d + 240
	au = l2
	aS = c
	aT = G
	av = B
	aw = u
	U = p
	aU = r
	aV = t
	aW = k
	goto N
P:
	nG = *(*int32)(unsafe.Add(a, uint32(l2)))
	if nG <= 0 {
		goto e2
	}
e3:
	dr = 0
aC:
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = dr
	nI = *(*int32)(unsafe.Add(a, uint32(l2)))
	if 0 < nI {
		goto c
	}
	m.StepsLeft = b - 1
	aq = Fn9915(m, ap, l2)
	a = m.M
	b = m.StepsLeft
	hN = *(*int32)(unsafe.Add(a, uint32(l2)))
	hO = 0
	if aq|base.B2i32(hO < hN) == hO {
		goto e4
	}
	if 0 < hN {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = 0
	nJ = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	switch nJ {
	case 0:
		ds = 8637602
		goto R
	case 1:
		goto e5
	case 2:
		goto e6
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e1:
	m.StepsLeft = b - 1
	Fn8591(m, dm)
	a = m.M
	b = m.StepsLeft
	if bI == 25542640 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn1062(m, bI)
	a = m.M
	b = m.StepsLeft
	goto P
e2:
	m.StepsLeft = b - 1
	l = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if l != 0 {
		goto e7
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	dr = 0
	goto aC
e8:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
	goto e3
e9:
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = 0
	*(*int64)(unsafe.Add(a, uint32(l)+36)) = 63
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 4771
	*(*int32)(unsafe.Add(a, uint32(l))) = l + 4
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = 5635
	dr = l
	goto aC
e7:
	dp = 0
	*(*int32)(unsafe.Add(a, uint32(l)+24)) = dp
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = 5633
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = 5634
	*(*int32)(unsafe.Add(a, uint32(l))) = dp
	nH = 4
	*(*uint16)(unsafe.Add(a, uint32(l)+52)) = uint16(nH)
	*(*int64)(unsafe.Add(a, uint32(l)+44)) = 1056964608
	*(*int32)(unsafe.Add(a, uint32(l)+32)) = 127
	m.StepsLeft = b - 1
	dq = Fn1061(m, 1524)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = dq
	if dq == dp {
		goto e8
	}
	bL = 0
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ac = bL + dq
	kH = 2147483649
	*(*int64)(unsafe.Add(a, uint32(ac))) = kH
	*(*int64)(unsafe.Add(a, uint32(ac+8))) = -9223372032559808512
	*(*int64)(unsafe.Add(a, uint32(ac+16))) = 0
	*(*int32)(unsafe.Add(a, uint32(ac+32))) = 0
	*(*int64)(unsafe.Add(a, uint32(ac+24))) = kH
	if 1487 < uint32(bL) {
		goto e9
	}
	*(*int32)(unsafe.Add(a, uint32(ac+44))) = 0
	*(*int64)(unsafe.Add(a, uint32(ac+36))) = 2147483649
	bL = bL + 48
	goto fa
e4:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto c
Q:
	if aq == 0 {
		goto c
	}
	pH = *(*int32)(unsafe.Add(a, uint32(aq)))
	pI = *(*int32)(unsafe.Add(a, uint32(pH)+4))
	m.StepsLeft = b - 1
	m.T0[pI].(func(*base.Module, int32))(m, aq)
	a = m.M
	b = m.StepsLeft
	goto c
R:
	bM = 0
	S = d + 236
	m.StepsLeft = b - 1
	i = Fn8848(m, bM, bM, ds, bM, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	w = Fn8850(m, i, 25886322, bM, S)
	a = m.M
	b = m.StepsLeft
	hR = aq + 73
	m.StepsLeft = b - 1
	nL = Fn8850(m, w, hR, i, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nM = Fn8850(m, i, 25886337, i, S)
	a = m.M
	b = m.StepsLeft
	hS = d + 232
	m.StepsLeft = b - 1
	nN = Fn8849(m, i, 25886346, hS, S)
	a = m.M
	b = m.StepsLeft
	hT = *(*int32)(unsafe.Add(a, uint32(d)+236))
	if hT == 2 {
		goto fb
	}
	dz = hT
	bO = nN
fc:
	if dz <= 0 {
		goto fd
	}
	if dz != 7 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
g:
	if w != 0 {
		goto fe
	}
ff:
	if i == 0 {
		goto Q
	}
	if i == 0 {
		goto S
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if j9 != 0 {
		goto fg
	}
fh:
	d1 = *(*int32)(unsafe.Add(a, uint32(i)+8))
	kb = 0
	if base.B2i32(d1 == kb)|base.B2i32(d1 == 25542640) == kb {
		goto fi
	}
fj:
	b4 = *(*int32)(unsafe.Add(a, uint32(i)+16))
	kc = 0
	if base.B2i32(b4 == 25542640)|base.B2i32(b4 == kc)|base.B2i32(b4 == i+20) == kc {
		goto fk
	}
fl:
	kd = 0
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = kd
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = kd
	pF = *(*int32)(unsafe.Add(a, uint32(i)+96))
	if base.B2i32(i == 25542640)|base.B2i32(pF != 19700503) != 0 {
		goto S
	}
	pG = *(*int32)(unsafe.Add(a, uint32(i)+100))
	if pG != 19641227 {
		goto S
	}
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
S:
	goto Q
e5:
	ds = p + 31
	goto R
e6:
	nK = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	hP = *(*int32)(unsafe.Add(a, uint32(nK)+4))
	if hP != 0 {
		goto fm
	}
	hQ = 8637602
fn:
	ds = hQ
	goto R
fm:
	hQ = hP
	goto fn
fb:
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(hR))))
	hU = int32(*(*uint8)(unsafe.Add(a, _consts[38])))
	if base.B2i32(dt == 0)|base.B2i32(dt != hU) != 0 {
		dx = dt
		dy = hU
		goto aD
	}
	du = aq + 74
	dv = 25886361
fo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(dv))))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(du))))
	if bN == 0 {
		dx = bN
		dy = dw
		goto aD
	}
	hV = 1
	if bN == dw {
		du = du + hV
		dv = dv + hV
		goto fo
	}
	dx = bN
	dy = dw
aD:
	if dx-dy == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = 0
	m.StepsLeft = b - 1
	nO = Fn8850(m, w, 25886360, i, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nP = Fn8850(m, i, 25886337, i, S)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	nQ = Fn8849(m, i, 25886346, hS, S)
	a = m.M
	b = m.StepsLeft
	nR = *(*int32)(unsafe.Add(a, uint32(d)+236))
	dz = nR
	bO = nQ
	goto fc
aE:
	if T != 0 {
		goto fp
	}
fq:
	if A != 0 {
		goto fr
	}
fs:
	if z == 0 {
		goto g
	}
	if z == 0 {
		goto T
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if jZ != 0 {
		goto ft
	}
fu:
	dZ = *(*int32)(unsafe.Add(a, uint32(z)+8))
	j1 = 0
	if base.B2i32(dZ == j1)|base.B2i32(dZ == 25542640) == j1 {
		goto fv
	}
fw:
	b0 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	j2 = 0
	if base.B2i32(b0 == 25542640)|base.B2i32(b0 == j2)|base.B2i32(b0 == z+20) == j2 {
		goto fx
	}
fy:
	j3 = 0
	*(*int32)(unsafe.Add(a, uint32(z)+84)) = j3
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = j3
	pz = *(*int32)(unsafe.Add(a, uint32(z)+96))
	if base.B2i32(z == 25542640)|base.B2i32(pz != 19700503) != 0 {
		goto T
	}
	pA = *(*int32)(unsafe.Add(a, uint32(z)+100))
	if pA != 19641227 {
		goto T
	}
	m.StepsLeft = b - 1
	Fn1062(m, z)
	a = m.M
	b = m.StepsLeft
T:
	goto g
aF:
	*(*int32)(unsafe.Add(a, uint32(l2))) = 7
	goto aE
fz:
	if 0 < dK {
		dX = dK
		goto aG
	}
	im = 0
	nY = *(*int32)(unsafe.Add(a, uint32(T)))
	nZ = *(*int32)(unsafe.Add(a, uint32(nY)+20))
	m.StepsLeft = b - 1
	in = m.T0[nZ].(func(*base.Module, int32, int32, int32) int32)(m, T, im, d+236)
	a = m.M
	b = m.StepsLeft
	if in == im {
		goto aH
	}
	as = in
fA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	io = *(*int32)(unsafe.Add(a, uint32(d)+236))
	if 0 < io {
		dX = io
		goto aG
	}
	ip = 0
	*(*int32)(unsafe.Add(a, uint32(d)+224)) = ip
	m.StepsLeft = b - 1
	dL = Fn8849(m, A, as, d+228, d+224)
	a = m.M
	b = m.StepsLeft
	dM = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if base.B2i32(dL == ip)|base.B2i32(dM == 7) != 0 {
		goto fB
	}
	if 0 < dM {
		goto U
	}
	iq = *(*int32)(unsafe.Add(a, uint32(d)+228))
	if iq <= 0 {
		goto U
	}
	m.StepsLeft = b - 1
	x = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if x != 0 {
		goto fC
	}
	ir = 7
fD:
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = ir
aH:
	ps = *(*int32)(unsafe.Add(a, uint32(d)+236))
	dX = ps
aG:
	if dX != 7 {
		goto aE
	}
	goto aF
fd:
	H = *(*int32)(unsafe.Add(a, uint32(d)+232))
	if H <= 0 {
		goto fE
	}
	if H == 1 {
		goto fF
	}
	hX = 1
	dB = 0
	hY = H
	aQ = dB
	ar = bO + 2
	dC = H - hX
	hZ = dB
	h0 = dB
	h1 = F
fG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nS = int32(*(*uint16)(unsafe.Add(a, uint32(ar-2))))
	if nS == 59 {
		goto fH
	}
	h2 = hY
	h3 = hZ
	h4 = h0
	h5 = h1
fI:
	nT = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if nT == 59 {
		goto fJ
	}
	bP = h2
	bQ = h3
	bR = h4
	bS = h5
fK:
	h7 = 2
	dD = aQ + h7
	if H&2147483646 != dD {
		hY = bP
		aQ = dD
		ar = ar + 4
		dC = dC - h7
		hZ = bQ
		h0 = bR
		h1 = bS
		goto fG
	}
	if H&hX == 0 {
		dE = bP
		dF = bQ
		dG = bR
		dH = bS
		goto aI
	}
	h8 = bP
	bT = dD
	h9 = bQ
	ia = bR
	ib = bS
fL:
	ic = bO + bT<<1
	nU = int32(*(*uint16)(unsafe.Add(a, uint32(ic))))
	if nU != 59 {
		dE = h8
		dF = h9
		dG = ia
		dH = ib
		goto aI
	}
	dE = bT
	dF = H + (bT ^ -1)
	dG = ic + 2
	dH = 1
aI:
	id = dE
	ie = base.B2i32(dH&255 == 0)
	ig = dF
	ih = dG
fM:
	nV = int32(*(*uint8)(unsafe.Add(a, uint32(ap)+4)))
	switch nV {
	case 0:
		ik = 8637602
		goto aJ
	case 1:
		goto fN
	case 2:
		goto fO
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fE:
	hW = 0
	id = H
	ie = 1
	ig = hW
	ih = hW
	goto fM
fF:
	dA = 0
	h8 = H
	bT = dA
	h9 = dA
	ia = dA
	ib = F
	goto fL
fH:
	h2 = aQ
	h3 = dC
	h4 = ar
	h5 = 1
	goto fI
fJ:
	h6 = 1
	bP = aQ + h6
	bQ = H + (aQ ^ -2)
	bR = ar + 2
	bS = h6
	goto fK
aK:
	dI = 0
	dJ = d + 236
	m.StepsLeft = b - 1
	z = Fn8848(m, 0, 8453086, il, dI, dJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	A = Fn8850(m, z, 25886368, dI, dJ)
	a = m.M
	b = m.StepsLeft
	nX = *(*int32)(unsafe.Add(a, uint32(u)+8))
	m.StepsLeft = b - 1
	T = Fn9978(m, nX, dJ)
	a = m.M
	b = m.StepsLeft
	dK = *(*int32)(unsafe.Add(a, uint32(d)+236))
	if T|base.B2i32(dI < dK) != 0 {
		goto fz
	}
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = 7
	goto aF
aJ:
	il = ik
	goto aK
fN:
	ik = p + 31
	goto aJ
fO:
	nW = *(*int32)(unsafe.Add(a, uint32(ap)+28))
	ii = *(*int32)(unsafe.Add(a, uint32(nW)+4))
	if ii != 0 {
		goto fP
	}
	ij = 8637602
fQ:
	il = ij
	goto aK
fP:
	ij = ii
	goto fQ
U:
	pq = *(*int32)(unsafe.Add(a, uint32(T)))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+20))
	m.StepsLeft = b - 1
	jT = m.T0[pr].(func(*base.Module, int32, int32, int32) int32)(m, T, 0, d+236)
	a = m.M
	b = m.StepsLeft
	if jT != 0 {
		as = jT
		goto fA
	}
	goto aH
fC:
	is = 2
	*(*uint16)(unsafe.Add(a, uint32(x)+4)) = uint16(is)
	dN = 25837860
	*(*int32)(unsafe.Add(a, uint32(x))) = dN
	dO = 0
	m.StepsLeft = b - 1
	n0 = Fn8749(m, x, dL, dO, iq)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = 25886390
	n1 = 104
	*(*uint16)(unsafe.Add(a, uint32(d)+164)) = uint16(n1)
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = dN
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+100)) = uint16(is)
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = dN
	g = d + 96
	m.StepsLeft = b - 1
	n2 = Fn8749(m, g, bO, dO, id)
	a = m.M
	b = m.StepsLeft
	h = d + 160
	n3 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	it = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	if it < dO {
		goto fR
	}
	iu = it >> 5
fS:
	n4 = *(*int32)(unsafe.Add(a, uint32(h)+8))
	iv = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if iv < 0 {
		goto fT
	}
	iw = iv >> 5
fU:
	n5 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	ix = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if ix < 0 {
		goto fV
	}
	iy = ix >> 5
fW:
	m.StepsLeft = b - 1
	Fn8777(m, x, iu, h, iw, g, iy)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	n6 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if n6&4 == 0 {
		goto V
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	iz = n7 - 4
	n8 = *(*int32)(unsafe.Add(a, uint32(iz)))
	iA = n8 - 1
	*(*int32)(unsafe.Add(a, uint32(iz))) = iA
	if iA != 0 {
		goto V
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(g)+16))
	iB = n9 - 4
	if iB == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, iB)
	a = m.M
	b = m.StepsLeft
V:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	oa = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if oa&4 == 0 {
		goto W
	}
	ob = *(*int32)(unsafe.Add(a, uint32(h)+16))
	iC = ob - 4
	oc = *(*int32)(unsafe.Add(a, uint32(iC)))
	iD = oc - 1
	*(*int32)(unsafe.Add(a, uint32(iC))) = iD
	if iD != 0 {
		goto W
	}
	od = *(*int32)(unsafe.Add(a, uint32(h)+16))
	iE = od - 4
	if iE == 25542640 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, iE)
	a = m.M
	b = m.StepsLeft
W:
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = 25886390
	*(*int32)(unsafe.Add(a, uint32(d)+176)) = 25886398
	iF = 104
	*(*uint16)(unsafe.Add(a, uint32(d)+164)) = uint16(iF)
	iG = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = iG
	iH = 4
	*(*int32)(unsafe.Add(a, uint32(d)+172)) = iH
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 25886406
	*(*uint16)(unsafe.Add(a, uint32(d)+100)) = uint16(iF)
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = iG
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = iH
	oe = *(*int32)(unsafe.Add(a, uint32(x)+8))
	iI = int32(*(*int16)(unsafe.Add(a, uint32(x)+4)))
	if iI < 0 {
		goto fX
	}
	iJ = iI >> 5
fY:
	of = *(*int32)(unsafe.Add(a, uint32(h)+8))
	iK = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if iK < 0 {
		goto fZ
	}
	iL = iK >> 5
f0:
	og = *(*int32)(unsafe.Add(a, uint32(g)+8))
	iM = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if iM < 0 {
		goto f1
	}
	iN = iM >> 5
f2:
	m.StepsLeft = b - 1
	Fn8777(m, x, iJ, h, iL, g, iN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if oh&4 == 0 {
		goto X
	}
	oi = *(*int32)(unsafe.Add(a, uint32(g)+16))
	iO = oi - 4
	oj = *(*int32)(unsafe.Add(a, uint32(iO)))
	iP = oj - 1
	*(*int32)(unsafe.Add(a, uint32(iO))) = iP
	if iP != 0 {
		goto X
	}
	ok = *(*int32)(unsafe.Add(a, uint32(g)+16))
	iQ = ok - 4
	if iQ == 25542640 {
		goto X
	}
	m.StepsLeft = b - 1
	Fn1062(m, iQ)
	a = m.M
	b = m.StepsLeft
X:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = 25886406
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	ol = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if ol&4 == 0 {
		goto Y
	}
	om = *(*int32)(unsafe.Add(a, uint32(h)+16))
	iR = om - 4
	on = *(*int32)(unsafe.Add(a, uint32(iR)))
	iS = on - 1
	*(*int32)(unsafe.Add(a, uint32(iR))) = iS
	if iS != 0 {
		goto Y
	}
	oo = *(*int32)(unsafe.Add(a, uint32(h)+16))
	iT = oo - 4
	if iT == 25542640 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn1062(m, iT)
	a = m.M
	b = m.StepsLeft
Y:
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = 25886398
	if ie == 0 {
		goto f3
	}
f4:
	oZ = *(*int32)(unsafe.Add(a, uint32(u)+4))
	n = d + 160
	o0 = 2
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(o0)
	*(*int32)(unsafe.Add(a, uint32(n))) = 25837860
	if as != 0 {
		goto f5
	}
Z:
	pi = m.G0
	Q = pi - 32
	m.G0 = Q
	pj = *(*int32)(unsafe.Add(a, uint32(oZ)))
	m.StepsLeft = b - 1
	at = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto f6
	}
f7:
	*(*int32)(unsafe.Add(a, uint32(Q)+24)) = at
	*(*int32)(unsafe.Add(a, uint32(Q)+16)) = at
	*(*int32)(unsafe.Add(a, uint32(Q)+12)) = x
	*(*int32)(unsafe.Add(a, uint32(Q)+20)) = x
	m.StepsLeft = b - 1
	Fn8594(m, Q+28, pj, Q+16, Q+12, 3, l2)
	a = m.M
	b = m.StepsLeft
	m.G0 = Q + 32
	*(*int32)(unsafe.Add(a, uint32(n))) = 25837860
	pm = int32(*(*uint8)(unsafe.Add(a, uint32(n)+4)))
	if pm&4 == 0 {
		goto aa
	}
	pn = *(*int32)(unsafe.Add(a, uint32(n)+16))
	jQ = pn - 4
	po = *(*int32)(unsafe.Add(a, uint32(jQ)))
	jR = po - 1
	*(*int32)(unsafe.Add(a, uint32(jQ))) = jR
	if jR != 0 {
		goto aa
	}
	pp = *(*int32)(unsafe.Add(a, uint32(n)+16))
	jS = pp - 4
	if jS == 25542640 {
		goto aa
	}
	m.StepsLeft = b - 1
	Fn1062(m, jS)
	a = m.M
	b = m.StepsLeft
aa:
	goto U
fB:
	ir = dM
	goto fD
fR:
	iu = n3
	goto fS
fT:
	iw = n4
	goto fU
fV:
	iy = n5
	goto fW
fX:
	iJ = oe
	goto fY
fZ:
	iL = of
	goto f0
f1:
	iN = og
	goto f2
f3:
	iU = 2
	*(*uint16)(unsafe.Add(a, uint32(d)+164)) = uint16(iU)
	dP = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+160)) = dP
	dQ = 0
	op = *(*int32)(unsafe.Add(a, uint32(d)+228))
	m.StepsLeft = b - 1
	oq = Fn8749(m, h, dL, dQ, op)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 25886390
	or = 104
	*(*uint16)(unsafe.Add(a, uint32(d)+100)) = uint16(or)
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = dP
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 4
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(iU)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dP
	v = d + 32
	m.StepsLeft = b - 1
	os = Fn8749(m, v, ih, dQ, ig)
	a = m.M
	b = m.StepsLeft
	ot = *(*int32)(unsafe.Add(a, uint32(h)+8))
	iV = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if iV < dQ {
		goto f8
	}
	iW = iV >> 5
f9:
	ou = *(*int32)(unsafe.Add(a, uint32(g)+8))
	iX = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if iX < 0 {
		goto ga
	}
	iY = iX >> 5
gb:
	ov = *(*int32)(unsafe.Add(a, uint32(v)+8))
	iZ = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if iZ < 0 {
		goto gc
	}
	i0 = iZ >> 5
gd:
	m.StepsLeft = b - 1
	Fn8777(m, h, iW, g, iY, v, i0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v))) = 25837860
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if ow&4 == 0 {
		goto ab
	}
	ox = *(*int32)(unsafe.Add(a, uint32(v)+16))
	i1 = ox - 4
	oy = *(*int32)(unsafe.Add(a, uint32(i1)))
	i2 = oy - 1
	*(*int32)(unsafe.Add(a, uint32(i1))) = i2
	if i2 != 0 {
		goto ab
	}
	oz = *(*int32)(unsafe.Add(a, uint32(v)+16))
	i3 = oz - 4
	if i3 == 25542640 {
		goto ab
	}
	m.StepsLeft = b - 1
	Fn1062(m, i3)
	a = m.M
	b = m.StepsLeft
ab:
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if oA&4 == 0 {
		goto ac
	}
	oB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i4 = oB - 4
	oC = *(*int32)(unsafe.Add(a, uint32(i4)))
	i5 = oC - 1
	*(*int32)(unsafe.Add(a, uint32(i4))) = i5
	if i5 != 0 {
		goto ac
	}
	oD = *(*int32)(unsafe.Add(a, uint32(g)+16))
	i6 = oD - 4
	if i6 == 25542640 {
		goto ac
	}
	m.StepsLeft = b - 1
	Fn1062(m, i6)
	a = m.M
	b = m.StepsLeft
ac:
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = 25886390
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = 25886398
	i7 = 104
	*(*uint16)(unsafe.Add(a, uint32(d)+100)) = uint16(i7)
	i8 = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = i8
	i9 = 4
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = i9
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25886406
	*(*uint16)(unsafe.Add(a, uint32(d)+36)) = uint16(i7)
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = i8
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = i9
	oE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	ja = int32(*(*int16)(unsafe.Add(a, uint32(h)+4)))
	if ja < 0 {
		goto ge
	}
	jb = ja >> 5
gf:
	oF = *(*int32)(unsafe.Add(a, uint32(g)+8))
	jc = int32(*(*int16)(unsafe.Add(a, uint32(g)+4)))
	if jc < 0 {
		goto gg
	}
	jd = jc >> 5
gh:
	oG = *(*int32)(unsafe.Add(a, uint32(v)+8))
	je = int32(*(*int16)(unsafe.Add(a, uint32(v)+4)))
	if je < 0 {
		goto gi
	}
	jf = je >> 5
gj:
	m.StepsLeft = b - 1
	Fn8777(m, h, jb, g, jd, v, jf)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(v))) = 25837860
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(v)+4)))
	if oH&4 == 0 {
		goto ad
	}
	oI = *(*int32)(unsafe.Add(a, uint32(v)+16))
	jg = oI - 4
	oJ = *(*int32)(unsafe.Add(a, uint32(jg)))
	jh = oJ - 1
	*(*int32)(unsafe.Add(a, uint32(jg))) = jh
	if jh != 0 {
		goto ad
	}
	oK = *(*int32)(unsafe.Add(a, uint32(v)+16))
	ji = oK - 4
	if ji == 25542640 {
		goto ad
	}
	m.StepsLeft = b - 1
	Fn1062(m, ji)
	a = m.M
	b = m.StepsLeft
ad:
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = 25886406
	*(*int32)(unsafe.Add(a, uint32(g))) = 25837860
	oL = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	if oL&4 == 0 {
		goto ae
	}
	oM = *(*int32)(unsafe.Add(a, uint32(g)+16))
	jj = oM - 4
	oN = *(*int32)(unsafe.Add(a, uint32(jj)))
	jk = oN - 1
	*(*int32)(unsafe.Add(a, uint32(jj))) = jk
	if jk != 0 {
		goto ae
	}
	oO = *(*int32)(unsafe.Add(a, uint32(g)+16))
	jl = oO - 4
	if jl == 25542640 {
		goto ae
	}
	m.StepsLeft = b - 1
	Fn1062(m, jl)
	a = m.M
	b = m.StepsLeft
ae:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 25886398
	oP = 59
	*(*uint16)(unsafe.Add(a, uint32(d)+96)) = uint16(oP)
	bU = 0
	m.StepsLeft = b - 1
	oQ = Fn8749(m, x, g, bU, 1)
	a = m.M
	b = m.StepsLeft
	oR = *(*int32)(unsafe.Add(a, uint32(d)+168))
	jm = int32(*(*int16)(unsafe.Add(a, uint32(d)+164)))
	if jm < bU {
		goto gk
	}
	aR = jm >> 5
gl:
	if aR != 0 {
		goto gm
	}
gn:
	*(*int32)(unsafe.Add(a, uint32(h))) = 25837860
	oV = int32(*(*uint8)(unsafe.Add(a, uint32(h)+4)))
	if oV&4 == 0 {
		goto af
	}
	oW = *(*int32)(unsafe.Add(a, uint32(h)+16))
	ju = oW - 4
	oX = *(*int32)(unsafe.Add(a, uint32(ju)))
	jv = oX - 1
	*(*int32)(unsafe.Add(a, uint32(ju))) = jv
	if jv != 0 {
		goto af
	}
	oY = *(*int32)(unsafe.Add(a, uint32(h)+16))
	jw = oY - 4
	if jw == 25542640 {
		goto af
	}
	m.StepsLeft = b - 1
	Fn1062(m, jw)
	a = m.M
	b = m.StepsLeft
af:
	goto f4
f8:
	iW = ot
	goto f9
ga:
	iY = ou
	goto gb
gc:
	i0 = ov
	goto gd
ge:
	jb = oE
	goto gf
gg:
	jd = oF
	goto gh
gi:
	jf = oG
	goto gj
gk:
	aR = oR
	goto gl
gm:
	oS = *(*int32)(unsafe.Add(a, uint32(h)+16))
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(h)+4)))
	if jn&2 != 0 {
		goto gp
	}
	jo = oS
gq:
	oT = *(*int32)(unsafe.Add(a, uint32(h)+8))
	jp = base.I32_extend16_s(jn)
	if jp < 0 {
		goto gr
	}
	bV = jp >> 5
gs:
	if bU < bV {
		goto gt
	}
	dR = bV
gu:
	jq = bV - dR
	if aR < jq {
		goto gv
	}
	jr = jq
gw:
	js = 0
	if js <= aR {
		goto gx
	}
	jt = js
gy:
	m.StepsLeft = b - 1
	oU = Fn8749(m, x, jo, dR, jt)
	a = m.M
	b = m.StepsLeft
	goto gn
gp:
	jo = d + 166
	goto gq
gr:
	bV = oT
	goto gs
gt:
	dR = bU
	goto gu
gv:
	jr = aR
	goto gw
gx:
	jt = jr
	goto gy
f5:
	m.StepsLeft = b - 1
	I = Fn1018(m, as)
	a = m.M
	b = m.StepsLeft
	dS = 0
	m.StepsLeft = b - 1
	o1 = Fn8754(m, n, I, I, dS, dS, dS)
	a = m.M
	b = m.StepsLeft
	dT = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if o1 != 0 {
		goto gz
	}
	if dT&4 == 0 {
		goto ag
	}
	pe = *(*int32)(unsafe.Add(a, uint32(n)+16))
	jN = pe - 4
	pf = *(*int32)(unsafe.Add(a, uint32(jN)))
	jO = pf - 1
	*(*int32)(unsafe.Add(a, uint32(jN))) = jO
	if jO != 0 {
		goto ag
	}
	pg = *(*int32)(unsafe.Add(a, uint32(n)+16))
	jP = pg - 4
	if jP == 25542640 {
		goto ag
	}
	m.StepsLeft = b - 1
	Fn1062(m, jP)
	a = m.M
	b = m.StepsLeft
ag:
	ph = 1
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(ph)
	*(*int64)(unsafe.Add(a, uint32(n)+12)) = 0
	goto Z
gz:
	if 0 < I {
		goto gA
	}
	jM = dT
gB:
	pc = jM&31 | I<<5
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(pc)
	goto Z
gC:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = I
	pd = jL | 65504
	*(*uint16)(unsafe.Add(a, uint32(n)+4)) = uint16(pd)
	goto Z
gA:
	o2 = *(*int32)(unsafe.Add(a, uint32(n)+16))
	if dT&2 != 0 {
		goto gD
	}
	dU = o2
gE:
	jx = I & 7
	if jx == 0 {
		goto gF
	}
	dV = as
	dW = dU
	jy = jx
gG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o3 = int32(*(*uint8)(unsafe.Add(a, uint32(dV))))
	*(*uint16)(unsafe.Add(a, uint32(dW))) = uint16(o3)
	jz = dW + 2
	jA = 1
	jB = dV + jA
	jC = jy - jA
	if jC != 0 {
		dV = jB
		dW = jz
		jy = jC
		goto gG
	}
	jD = jB
	jE = jz
	jF = I & -8
gH:
	if 8 <= uint32(I) {
		goto gI
	}
gJ:
	jL = int32(*(*uint16)(unsafe.Add(a, uint32(n)+4)))
	if 1023 < uint32(I) {
		goto gC
	}
	jM = jL
	goto gB
gD:
	dU = d + 166
	goto gE
gF:
	jD = as
	jE = dU
	jF = I
	goto gH
gI:
	J = jD
	K = jE
	jG = jF + 8
gK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	o4 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(o4)
	jH = 2
	o5 = int32(*(*uint8)(unsafe.Add(a, uint32(J+1))))
	*(*uint16)(unsafe.Add(a, uint32(K+jH))) = uint16(o5)
	jI = 4
	o6 = int32(*(*uint8)(unsafe.Add(a, uint32(J+jH))))
	*(*uint16)(unsafe.Add(a, uint32(K+jI))) = uint16(o6)
	jJ = 6
	o7 = int32(*(*uint8)(unsafe.Add(a, uint32(J+3))))
	*(*uint16)(unsafe.Add(a, uint32(K+jJ))) = uint16(o7)
	bW = 8
	o8 = int32(*(*uint8)(unsafe.Add(a, uint32(J+jI))))
	*(*uint16)(unsafe.Add(a, uint32(K+bW))) = uint16(o8)
	o9 = int32(*(*uint8)(unsafe.Add(a, uint32(J+5))))
	*(*uint16)(unsafe.Add(a, uint32(K+10))) = uint16(o9)
	pa = int32(*(*uint8)(unsafe.Add(a, uint32(J+jJ))))
	*(*uint16)(unsafe.Add(a, uint32(K+12))) = uint16(pa)
	pb = int32(*(*uint8)(unsafe.Add(a, uint32(J+7))))
	*(*uint16)(unsafe.Add(a, uint32(K+14))) = uint16(pb)
	jK = jG - bW
	if bW < jK {
		J = J + bW
		K = K + 16
		jG = jK
		goto gK
	}
	goto gJ
f6:
	pk = 2
	*(*uint16)(unsafe.Add(a, uint32(at)+4)) = uint16(pk)
	*(*int32)(unsafe.Add(a, uint32(at))) = 25837860
	m.StepsLeft = b - 1
	pl = Fn8750(m, at, n, 0)
	a = m.M
	b = m.StepsLeft
	goto f7
fp:
	pt = *(*int32)(unsafe.Add(a, uint32(T)))
	pu = *(*int32)(unsafe.Add(a, uint32(pt)+4))
	m.StepsLeft = b - 1
	m.T0[pu].(func(*base.Module, int32))(m, T)
	a = m.M
	b = m.StepsLeft
	goto fq
fr:
	if A == 0 {
		goto ah
	}
	jU = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if jU != 0 {
		goto gL
	}
gM:
	dY = *(*int32)(unsafe.Add(a, uint32(A)+8))
	jW = 0
	if base.B2i32(dY == jW)|base.B2i32(dY == 25542640) == jW {
		goto gN
	}
gO:
	bY = *(*int32)(unsafe.Add(a, uint32(A)+16))
	jX = 0
	if base.B2i32(bY == 25542640)|base.B2i32(bY == jX)|base.B2i32(bY == A+20) == jX {
		goto gP
	}
gQ:
	jY = 0
	*(*int32)(unsafe.Add(a, uint32(A)+84)) = jY
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = jY
	pw = *(*int32)(unsafe.Add(a, uint32(A)+96))
	if base.B2i32(A == 25542640)|base.B2i32(pw != 19700503) != 0 {
		goto ah
	}
	px = *(*int32)(unsafe.Add(a, uint32(A)+100))
	if px != 19641227 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, A)
	a = m.M
	b = m.StepsLeft
ah:
	goto fs
gL:
	bX = jU
gR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pv = *(*int32)(unsafe.Add(a, uint32(bX)+64))
	*(*int32)(unsafe.Add(a, uint32(bX)+64)) = pv - 1
	jV = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	if jV != 0 {
		bX = jV
		goto gR
	}
	goto gM
gN:
	m.StepsLeft = b - 1
	Fn1062(m, dY)
	a = m.M
	b = m.StepsLeft
	goto gO
gP:
	m.StepsLeft = b - 1
	Fn1062(m, bY)
	a = m.M
	b = m.StepsLeft
	goto gQ
ft:
	bZ = jZ
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	py = *(*int32)(unsafe.Add(a, uint32(bZ)+64))
	*(*int32)(unsafe.Add(a, uint32(bZ)+64)) = py - 1
	j0 = *(*int32)(unsafe.Add(a, uint32(bZ)+8))
	if j0 != 0 {
		bZ = j0
		goto gS
	}
	goto fu
fv:
	m.StepsLeft = b - 1
	Fn1062(m, dZ)
	a = m.M
	b = m.StepsLeft
	goto fw
fx:
	m.StepsLeft = b - 1
	Fn1062(m, b0)
	a = m.M
	b = m.StepsLeft
	goto fy
fe:
	if w == 0 {
		goto ai
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	if j4 != 0 {
		goto gT
	}
gU:
	d0 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	j6 = 0
	if base.B2i32(d0 == j6)|base.B2i32(d0 == 25542640) == j6 {
		goto gV
	}
gW:
	b2 = *(*int32)(unsafe.Add(a, uint32(w)+16))
	j7 = 0
	if base.B2i32(b2 == 25542640)|base.B2i32(b2 == j7)|base.B2i32(b2 == w+20) == j7 {
		goto gX
	}
gY:
	j8 = 0
	*(*int32)(unsafe.Add(a, uint32(w)+84)) = j8
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = j8
	pC = *(*int32)(unsafe.Add(a, uint32(w)+96))
	if base.B2i32(w == 25542640)|base.B2i32(pC != 19700503) != 0 {
		goto ai
	}
	pD = *(*int32)(unsafe.Add(a, uint32(w)+100))
	if pD != 19641227 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn1062(m, w)
	a = m.M
	b = m.StepsLeft
ai:
	goto ff
gT:
	b1 = j4
gZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pB = *(*int32)(unsafe.Add(a, uint32(b1)+64))
	*(*int32)(unsafe.Add(a, uint32(b1)+64)) = pB - 1
	j5 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if j5 != 0 {
		b1 = j5
		goto gZ
	}
	goto gU
gV:
	m.StepsLeft = b - 1
	Fn1062(m, d0)
	a = m.M
	b = m.StepsLeft
	goto gW
gX:
	m.StepsLeft = b - 1
	Fn1062(m, b2)
	a = m.M
	b = m.StepsLeft
	goto gY
fg:
	b3 = j9
g0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	pE = *(*int32)(unsafe.Add(a, uint32(b3)+64))
	*(*int32)(unsafe.Add(a, uint32(b3)+64)) = pE - 1
	ka = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	if ka != 0 {
		b3 = ka
		goto g0
	}
	goto fh
fi:
	m.StepsLeft = b - 1
	Fn1062(m, d1)
	a = m.M
	b = m.StepsLeft
	goto fj
fk:
	m.StepsLeft = b - 1
	Fn1062(m, b4)
	a = m.M
	b = m.StepsLeft
	goto fl
eU:
	m.StepsLeft = b - 1
	Fn1062(m, d2)
	a = m.M
	b = m.StepsLeft
	goto eV
eW:
	m.StepsLeft = b - 1
	Fn1062(m, d3)
	a = m.M
	b = m.StepsLeft
	goto eX
eY:
	pL = *(*int32)(unsafe.Add(a, uint32(d4)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+4))
	m.StepsLeft = b - 1
	m.T0[pM].(func(*base.Module, int32))(m, d4)
	a = m.M
	b = m.StepsLeft
	goto eZ
by:
	if aZ != 13 {
		a3 = E
		ca = L
		cb = V
		ed = ad
		ag = ae
		cc = af
		goto t
	}
	ki = 1
	pR = *(*int32)(unsafe.Add(a, uint32(E)))
	if 0 < pR {
		goto aj
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(L)+112))
	if a0 == 0 {
		goto g1
	}
	pS = int32(*(*uint8)(unsafe.Add(a, uint32(a0)+44)))
	if pS == 0 {
		goto g2
	}
g3:
	pU = 0
	*(*uint8)(unsafe.Add(a, uint32(a0)+44)) = uint8(pU)
	*(*int32)(unsafe.Add(a, uint32(a0)+48)) = ki
	m.StepsLeft = b - 1
	Fn10059(m, L, E)
	a = m.M
	b = m.StepsLeft
aj:
	pV = *(*int32)(unsafe.Add(a, uint32(E)))
	if pV <= 0 {
		a3 = E
		ca = L
		cb = V
		ed = ad
		ag = ae
		cc = af
		goto t
	}
	goto bz
g1:
	*(*int32)(unsafe.Add(a, uint32(E))) = 7
	goto aj
g2:
	pT = *(*int32)(unsafe.Add(a, uint32(a0)+48))
	if ki == pT {
		goto aj
	}
	goto g3
b0:
	m.StepsLeft = b - 1
	Fn1062(m, eb)
	a = m.M
	b = m.StepsLeft
	goto b1
b2:
	m.StepsLeft = b - 1
	Fn1062(m, ec)
	a = m.M
	b = m.StepsLeft
	goto b3
bY:
	*(*int32)(unsafe.Add(a, uint32(a3))) = 1
	ee = a3
	ah = ca
	cd = cb
	ef = ed
	ce = ag
	cf = cc
	eg = 0
	goto q
bP:
	m.StepsLeft = b - 1
	Fn1062(m, ei)
	a = m.M
	b = m.StepsLeft
	goto bQ
bR:
	m.StepsLeft = b - 1
	Fn1062(m, ej)
	a = m.M
	b = m.StepsLeft
	goto bS
bT:
	m.StepsLeft = b - 1
	Fn1062(m, el)
	a = m.M
	b = m.StepsLeft
	goto bU
bV:
	m.StepsLeft = b - 1
	Fn1062(m, em)
	a = m.M
	b = m.StepsLeft
	goto bW
bX:
	C = cd
	ai = ah
	q = ce
	aj = cf
	goto a
bg:
	if q == 0 {
		goto ak
	}
	ky = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if ky != 0 {
		goto g4
	}
g5:
	eq = *(*int32)(unsafe.Add(a, uint32(q)+8))
	kA = 0
	if base.B2i32(eq == kA)|base.B2i32(eq == 25542640) == kA {
		goto g6
	}
g7:
	ck = *(*int32)(unsafe.Add(a, uint32(q)+16))
	kB = 0
	if base.B2i32(ck == 25542640)|base.B2i32(ck == kB)|base.B2i32(ck == q+20) == kB {
		goto g8
	}
g9:
	kC = 0
	*(*int32)(unsafe.Add(a, uint32(q)+84)) = kC
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = kC
	qr = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if base.B2i32(q == 25542640)|base.B2i32(qr != 19700503) != 0 {
		goto ak
	}
	qs = *(*int32)(unsafe.Add(a, uint32(q)+100))
	if qs != 19641227 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
ak:
	goto bh
g4:
	cj = ky
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qq = *(*int32)(unsafe.Add(a, uint32(cj)+64))
	*(*int32)(unsafe.Add(a, uint32(cj)+64)) = qq - 1
	kz = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if kz != 0 {
		cj = kz
		goto ha
	}
	goto g5
g6:
	m.StepsLeft = b - 1
	Fn1062(m, eq)
	a = m.M
	b = m.StepsLeft
	goto g7
g8:
	m.StepsLeft = b - 1
	Fn1062(m, ck)
	a = m.M
	b = m.StepsLeft
	goto g9
}
