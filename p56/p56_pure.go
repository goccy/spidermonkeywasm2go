//go:build !arm64 && !amd64

package p56

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p55"
	"sync/atomic"
	"unsafe"
)

func Fn125(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bz, hh, c, r, hi, d, hj, df, aL, hk, aM, hl, dg, hm, K, bA int32
	var aN, dh, bB, hn, di, bC, dj, dk, bD, dl, dm, ap, ho, dn, hp, hq int32
	var do, dp, hr, dq, aO, hs, ad, dr, ht, aP, ds, bE, hu, B, G, aq int32
	var hv, bF, dt, bG, v, du, hw, i, hx, hy, bH, hz, hA, dv, dw, dx int32
	var ar, hB, hC, bI, dy, bJ, bK, dz, dA, bL, hD, hE, dB, bM, dC, hF int32
	var hG, hH, dD, hI, hJ, hK, hL, hM, hN, hO, hP, hQ, hR, dE, dF, hS int32
	var hT, hU, dG, hV, hW, hX, hY, hZ, h0, dH, aQ, h1, aR, bN, dI, bO int32
	var h2, h3, dJ, aS, h4, aT, h5, h6, h7, aU, h8, h9, s, bP, ia, ae int32
	var ib, g, ic, id, ie, dK, ig, ih, ii, ij, aV, dL, ik, il, im, in int32
	var io, dM, dN, dO, ip, iq, ir, is, it, dP, iu, iv, iw, ix, iy, iz int32
	var iA, iB, iC, iD, dQ, aW, bQ, iE, iF, iG, bR, iH, dR, dS, aX, h int32
	var as, dT, iI, x, iJ, L, at, iK, N, aY, iL, dU, dV, bS, iM, dW int32
	var dX, iN, dY, dZ, bT, iO, d0, d1, bU, aZ, d2, bV, iP, iQ, iR, iS int32
	var d3, d4, iT, y, iU, O, au, iV, P, a0, iW, d5, d6, bW, iX, d7 int32
	var d8, iY, d9, ea, bX, iZ, eb, ec, bY, a1, ed, bZ, i0, i1, i2, i3 int32
	var ee, ef, i4, z, i5, Q, av, i6, R, a2, i7, eg, eh, b0, i8, ei int32
	var ej, i9, ek, el, b1, ja, em, en, b2, a3, eo, b3, jb, jc, jd, je int32
	var ep, eq, er, jf, A, jg, S, aw, jh, T, a4, ji, es, et, b4, jj int32
	var eu, ev, jk, ew, ex, b5, jl, ey, ez, b6, a5, eA, b7, jm, jn, jo int32
	var jp, eB, jq, eC, a6, jr, js, af, a7, jt, t, ju, jv, b8, jw, a8 int32
	var jx, eD, jy, a9, eE, eF, jz, b9, jA, jB, jC, eG, jD, jE, jF, ba int32
	var bb, jG, u, jH, jI, ca, jJ, bc, jK, eH, jL, bd, eI, eJ, jM, cb int32
	var jN, jO, jP, eK, jQ, jR, jS, cc, jT, jU, jV, jW, jX, f, cd, jY int32
	var jZ, j0, eL, F, j1, U, j2, j3, V, ax, j4, eM, eN, eO, j5, eP int32
	var eQ, eR, j6, eS, eT, eU, eV, j7, j8, eW, H, eX, eY, eZ, ce, j9 int32
	var ay, e0, be, ka, cf, bf, kb, kc, kd, ke, kf, e1, kg, kh, ki, bg int32
	var kj, e2, kk, cg, kl, w, km, ch, e3, e4, kn, ko, kp, kq, e5, ci int32
	var kr, e6, e, ks, cj, e7, ag, e8, ah, j, e9, kt, bh, fa, ck, fb int32
	var fc, cl, fd, fe, cm, ai, cn, ku, kv, co, bi, ff, kw, bj, fg, bk int32
	var fh, bl, cp, fi, kx, ky, cq, kz, kA, fj, fk, fl, fm, cr, fn, fo int32
	var kB, kC, bm, cs, kD, kE, kF, fp, kG, fq, az, kH, kI, ct, kJ, kK int32
	var kL, kM, cu, kN, kO, fr, fs, kP, kQ, kR, ft, fu, fv, kS, kT, kU int32
	var cv, kV, kW, fw, cw, kX, cx, fx, cy, kY, cz, fy, kZ, k0, k1, k2 int32
	var cA, k3, k4, fz, k5, k6, fA, k7, k8, fB, k9, la, fC, lb, lc, ld int32
	var le, lf, k, cB, lg, cC, fD, cD, lh, cE, fE, li, lj, lk, ll, lm int32
	var ln, lo, l, fF, lp, aA, lq, fG, lr, ls, fH, n, cF, lt, cG, fI int32
	var cH, lu, cI, fJ, lv, lw, cJ, aj, fK, fL, lx, fM, C, cK, fN, fO int32
	var cL, ly, ak, cM, fP, fQ, lz, cN, lA, fR, lB, cO, lC, fS, fT, lD int32
	var al, lE, aB, lF, bn, lG, W, X, lH, cP, cQ, lI, lJ, lK, fU, lL int32
	var lM, lN, fV, fW, lO, lP, fX, lQ, fY, bo, lR, lS, lT, lU, lV, o int32
	var cR, lW, cS, fZ, cT, lX, cU, f0, f1, f2, f3, f4, f5, cV, cW, cX int32
	var lY, f6, lZ, bp, f7, f8, f9, ga, l1, l2, cY, aC, bq, cZ, c0, gb int32
	var l3, br, c1, l4, Y, l5, aD, bs, aE, l6, l7, aF, c2, gc, gd, ge int32
	var gf, l8, l9, gg, gh, gi, gj, gk, p, D, I, ma, Z, mb, mc, aa int32
	var aG, md, gl, gm, gn, me, gp, gq, gr, mf, gs, gt, gu, gv, mg, mh int32
	var gw, J, gx, gy, gz, c3, mi, am, gA, bt, mj, aH, bu, mk, ml, mm int32
	var mn, mo, c4, mp, mq, mr, ms, mt, gB, gC, mu, bv, mv, gD, mw, gE int32
	var gF, ab, mx, my, mz, bw, c5, aI, mA, mB, mC, mD, aJ, gG, gH, gI int32
	var gJ, gK, bx, gL, mE, E, by, mF, mG, gM, c6, ac, mH, mI, q, mJ int32
	var mK, gN, c7, mL, mM, gO, c8, gP, gQ, gR, mN, mO, gS, mP, mQ, mR int32
	var mS, mT, gT, mU, mV, mW, gU, mX, gV, mY, mZ, m0, gW, aK, m1, m2 int32
	var m3, m4, m5, m6, gX, m7, m8, gY, c9, an, gZ, g0, g1, da, g2, g3 int64
	var m9, na, db, dc, nb, nc, nd, ne, g4, g5, nf, dd, g6, g7, g8, ng int64
	var g9, ha, hb, nh, ni, ao, hc, hd, de, he, hf, nj, nk, hg int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = hP, hX, jx, jK, kj, lm, lF, l8, mp, mU, mV, mW, mX, mZ, m0, m1
	_ = m2
	bz = 0
	hh = m.G0
	c = hh - 256
	m.G0 = c
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0
	r = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(bz)
	*(*uint8)(unsafe.Add(a, uint32(c)+28)) = uint8(bz)
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = r
	m3 = *(*int64)(unsafe.Add(a, uint32(l0)+24))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = m3
	hi = *(*int32)(unsafe.Add(a, uint32(r)+56))
	m.StepsLeft = b - 1
	d = Fn1072(m, 33554432, hi)
	a = m.M
	b = m.StepsLeft
	if d == bz {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(d)+1208)) = c + 24
	aM = 1024
	*(*int32)(unsafe.Add(a, uint32(d)+100)) = aM
	*(*int64)(unsafe.Add(a, uint32(d)+92)) = 4398046512128
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+1276)), uint32(aM))
	*(*int32)(unsafe.Add(a, uint32(d)+1040)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+1280)) = aM
	*(*int32)(unsafe.Add(a, uint32(d)+108)) = 350
	hl = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+1272)) = uint8(hl)
	dg = *(*int32)(unsafe.Add(a, uint32(d)+1240))
	hm = *(*int32)(unsafe.Add(a, uint32(d)+1244))
	if dg == hm {
		goto D
	}
	dn = dg
E:
	hp = *(*int32)(unsafe.Add(a, uint32(d)+1236))
	*(*int32)(unsafe.Add(a, uint32(hp+dn<<2))) = 6
	hq = *(*int32)(unsafe.Add(a, uint32(d)+1240))
	do = 1
	*(*int32)(unsafe.Add(a, uint32(d)+1240)) = hq + do
	dp = do
F:
	if dp == 0 {
		goto G
	}
	ad = r - -64
	m.StepsLeft = b - 1
	dr = Fn1044(m, ad)
	a = m.M
	b = m.StepsLeft
	if dr != 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = d
	ds = 24
	bE = l0 + ds
	m4 = *(*int64)(unsafe.Add(a, uint32(bE)))
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = m4
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = c + ds
	hu = m.G0
	B = hu - 32
	m.G0 = B
	G = r + 116
	aq = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aq
	hv = *(*int32)(unsafe.Add(a, uint32(G)+8))
	*(*int32)(unsafe.Add(a, uint32(B)+24)) = G
	bF = c + 80
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = bF
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = B + 12
	if uint32(aq) < uint32(hv) {
		goto I
	}
	dt = 16
	bG = B + dt
	v = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	du = *(*int32)(unsafe.Add(a, uint32(bG)+4))
	hw = m.G0
	i = hw - dt
	m.G0 = i
	hx = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hy = *(*int32)(unsafe.Add(a, uint32(v)))
	bH = (hx-hy)>>4 + 1
	if 268435456 <= uint32(bH) {
		goto J
	}
	hz = *(*int32)(unsafe.Add(a, uint32(v)+8))
	hA = *(*int32)(unsafe.Add(a, uint32(v)))
	dv = hz - hA
	dw = dv >> 3
	if uint32(bH) < uint32(dw) {
		goto K
	}
	dx = bH
L:
	if 2147483632 <= uint32(dv) {
		goto M
	}
	ar = dx
N:
	hB = *(*int32)(unsafe.Add(a, uint32(v)+4))
	hC = *(*int32)(unsafe.Add(a, uint32(v)))
	gX = 0
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = gX
	*(*int64)(unsafe.Add(a, uint32(i))) = gX
	if ar != 0 {
		goto O
	}
	bK = 0
P:
	dz = 4
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = bK + ar<<(uint(dz)%32)
	dA = bK + (hB-hC)>>4<<(uint(dz)%32)
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dA
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dA
	bL = *(*int32)(unsafe.Add(a, uint32(i)+8))
	m7 = *(*int64)(unsafe.Add(a, uint32(du)+8))
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = m7
	m8 = *(*int64)(unsafe.Add(a, uint32(du)))
	*(*int64)(unsafe.Add(a, uint32(bL))) = m8
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bL + 16
	hD = *(*int32)(unsafe.Add(a, uint32(i)+4))
	hE = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dB = *(*int32)(unsafe.Add(a, uint32(v)))
	bM = hE - dB
	dC = hD - bM
	if bM != 0 {
		goto Q
	}
R:
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = dC
	hF = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v)+4)) = hF
	m.StepsLeft = b - 1
	Fn161(m, v, i)
	a = m.M
	b = m.StepsLeft
	hG = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i))) = hG
	hH = *(*int32)(unsafe.Add(a, uint32(v)+4))
	dD = *(*int32)(unsafe.Add(a, uint32(i)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dD - (dD-hI)&-16
	hJ = *(*int32)(unsafe.Add(a, uint32(i)))
	m.StepsLeft = b - 1
	Fn1062(m, hJ)
	a = m.M
	b = m.StepsLeft
	m.G0 = i + 16
	hK = *(*int32)(unsafe.Add(a, uint32(bG)))
	*(*int32)(unsafe.Add(a, uint32(hK))) = hH
S:
	hL = *(*int32)(unsafe.Add(a, uint32(B)+12))
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = hL
	m.G0 = B + 32
	m.StepsLeft = b - 1
	hM = Fn127(m, r+140, bE)
	a = m.M
	b = m.StepsLeft
	if hM != 0 {
		goto T
	}
U:
	m.StepsLeft = b - 1
	hX = Fn1046(m, ad)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	hY = Fn6737(m, d)
	a = m.M
	b = m.StepsLeft
	if hY != 0 {
		goto V
	}
W:
	h0 = m.G0
	dH = 16
	aQ = h0 - dH
	m.G0 = aQ
	*(*int32)(unsafe.Add(a, uint32(aQ))) = 8571013
	h1 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	Fn973(m, h1, 8630882, aQ)
	a = m.M
	b = m.StepsLeft
	m.G0 = aQ + dH
	cY = c
	aC = r
	bq = d
	cZ = ad
	c0 = G
X:
	m.StepsLeft = b - 1
	gb = Fn1044(m, cZ)
	a = m.M
	b = m.StepsLeft
	if gb != 0 {
		goto Y
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(aC)+120))
	l4 = *(*int32)(unsafe.Add(a, uint32(aC)+116))
	Y = l4
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if Y != c1 {
		goto aa
	}
	aF = Y
	c2 = c1
ab:
	if aF != c2 {
		goto ac
	}
ad:
	m.StepsLeft = b - 1
	l8 = Fn1046(m, cZ)
	a = m.M
	b = m.StepsLeft
	l9 = *(*int32)(unsafe.Add(a, uint32(cY)+52))
	gg = l9
	gh = cY
	gi = aC
	gj = bq
ae:
	m.StepsLeft = b - 1
	Fn6729(m, gj)
	a = m.M
	b = m.StepsLeft
	gk = gg
	p = gh
	D = gi
af:
	*(*int32)(unsafe.Add(a, uint32(p)+88)) = 0
	*(*int64)(unsafe.Add(a, uint32(p)+80)) = 0
	I = p + 192
	ao = *(*int64)(unsafe.Add(a, uint32(gk)+24))
	ma = m.G0
	Z = ma - 32
	m.G0 = Z
	if uint64(ao) <= 4294967295 {
		goto ag
	}
	if 10000000000 <= uint64(ao) {
		goto ah
	}
	de = ao
	aa = Z
ai:
	he = 100000000
	hf = base.I64_div_u_s(de, he)
	aG = 1
	md = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(hf)<<(uint(aG)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(aa))) = uint16(md)
	gl = base.I32_wrap_i64(de - hf*he)
	gm = 1000000
	gn = base.I32_div_u_s(gl, gm)
	me = int32(*(*uint16)(unsafe.Add(a, uint32(gn<<(uint(aG)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(aa)+2)) = uint16(me)
	gp = gl - gn*gm
	gq = 10000
	gr = base.I32_div_u_s(gp, gq)
	mf = int32(*(*uint16)(unsafe.Add(a, uint32(gr<<(uint(aG)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(aa)+4)) = uint16(mf)
	gs = gp - gr*gq
	gt = 65535
	gu = 100
	gv = base.I32_div_u_s(gs&gt, gu)
	mg = int32(*(*uint16)(unsafe.Add(a, uint32(gv<<(uint(aG)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(aa)+6)) = uint16(mg)
	mh = int32(*(*uint16)(unsafe.Add(a, uint32((gs-gv*gu)&gt<<(uint(aG)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(aa)+8)) = uint16(mh)
	gw = aa + 10
aj:
	J = gw - Z
	if uint32(J) < 2147483639 {
		goto ak
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	hj = m.G0
	df = 16
	aL = hj - df
	m.G0 = aL
	*(*int32)(unsafe.Add(a, uint32(aL))) = 8570939
	hk = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	Fn973(m, hk, 8630882, aL)
	a = m.M
	b = m.StepsLeft
	m.G0 = aL + df
	gk = l0
	p = c
	D = r
	goto af
D:
	K = d + 1236
	bA = *(*int32)(unsafe.Add(a, uint32(K)))
	if bA != d+1248 {
		goto al
	}
	dh = 0
	m.StepsLeft = b - 1
	bB = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if bB == dh {
		ap = dh
		goto c
	}
	hn = *(*int32)(unsafe.Add(a, uint32(K)+4))
	di = hn << 2
	if di != 0 {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = 4
	*(*int32)(unsafe.Add(a, uint32(K))) = bB
	ap = 1
c:
	if ap == 0 {
		goto ao
	}
	ho = *(*int32)(unsafe.Add(a, uint32(d)+1240))
	dn = ho
	goto E
n:
	dl = 0
	m.StepsLeft = b - 1
	dm = Fn1064(m, bA, bD<<2)
	a = m.M
	b = m.StepsLeft
	if dm == dl {
		ap = dl
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = bD
	*(*int32)(unsafe.Add(a, uint32(K))) = dm
	ap = 1
	goto c
ap:
	bC = 1
	dj = 3
	dk = aN << (uint(dj) % 32)
	bD = aN<<(uint(bC)%32) | base.B2i32(uint32(dj) < uint32(bC<<(uint(0-base.I32_clz(dk-bC))%32)-dk))
	goto n
al:
	aN = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if aN == 0 {
		bD = 1
		goto n
	}
	if uint32(aN) <= 268435455 {
		goto ap
	}
	ap = 0
	goto c
am:
	base.MemoryCopy(m, bB, bA, di)
	goto an
ao:
	dp = 0
	goto F
G:
	hr = m.G0
	dq = 16
	aO = hr - dq
	m.G0 = aO
	*(*int32)(unsafe.Add(a, uint32(aO))) = 8570987
	hs = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	Fn973(m, hs, 8630882, aO)
	a = m.M
	b = m.StepsLeft
	m.G0 = aO + dq
	gg = l0
	gh = c
	gi = r
	gj = d
	goto ae
H:
	ht = m.G0
	aP = ht - 16
	m.G0 = aP
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = 8530321
	*(*int32)(unsafe.Add(a, uint32(aP))) = dr
	m.StepsLeft = b - 1
	Fn624(m, 8627643, aP)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	m5 = *(*int64)(unsafe.Add(a, uint32(bF)+8))
	*(*int64)(unsafe.Add(a, uint32(aq)+8)) = m5
	m6 = *(*int64)(unsafe.Add(a, uint32(bF)))
	*(*int64)(unsafe.Add(a, uint32(aq))) = m6
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = aq + 16
	goto S
J:
	m.StepsLeft = b - 1
	Fn155(m, 8453963)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
K:
	dx = dw
	goto L
M:
	ar = 268435455
	goto N
O:
	if 268435456 <= uint32(ar) {
		goto aq
	}
	bI = ar << 4
	dy = 0
	m.StepsLeft = b - 1
	bJ = Fn1061(m, bI)
	a = m.M
	b = m.StepsLeft
	if bJ|base.B2i32(bI == dy) == dy {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(i))) = bJ
	bK = bJ
	goto P
aq:
	m.StepsLeft = b - 1
	Fn624(m, 8518470, 0)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	m.StepsLeft = b - 1
	Fn10870(m, bI)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
Q:
	base.MemoryCopy(m, dC, dB, bM)
	goto R
T:
	hN = 1
	base.AtomicStore32_8(m, c, int32(40), hN)
	hO = 0
	hP = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(d)+1260)), base.Ui32(int32(8))))
	hQ = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(d)+1276)), uint32(hQ))
	hR = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	m.StepsLeft = b - 1
	dE = Fn1044(m, hR)
	a = m.M
	b = m.StepsLeft
	if dE == hO {
		goto as
	}
	hV = m.G1
	*(*int32)(unsafe.Add(a, uint32(hV+40))) = dE
	m.StepsLeft = b - 1
	Fn990(m, 8530256)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
at:
	goto U
au:
	hW = m.G1
	*(*int32)(unsafe.Add(a, uint32(hW+40))) = dG
	m.StepsLeft = b - 1
	Fn990(m, 8530192)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
av:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8609871
	base.Wasm_trap_unreachable()
	for {
	}
as:
	dF = *(*int32)(unsafe.Add(a, uint32(d)+1268))
	if base.B2i32(dF == 2)|base.B2i32(uint32(dF-4) < 4294967293) == 0 {
		goto aw
	}
ax:
	hU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[2]))))
	m.StepsLeft = b - 1
	dG = Fn1046(m, hU)
	a = m.M
	b = m.StepsLeft
	if dG != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	Fn7353(m, d)
	a = m.M
	b = m.StepsLeft
	goto at
aw:
	*(*int32)(unsafe.Add(a, uint32(d)+1268)) = 2
	hS = *(*int32)(unsafe.Add(a, uint32(d)+1264))
	m.StepsLeft = b - 1
	hT = Fn1033(m, hS)
	a = m.M
	b = m.StepsLeft
	if hT != 0 {
		goto av
	}
	goto ax
ay:
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = d
	c9 = 0
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = c9
	*(*int64)(unsafe.Add(a, uint32(c)+96)) = c9
	aR = 0
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = aR
	*(*int64)(unsafe.Add(a, uint32(c)+80)) = 8589934592
	*(*int32)(unsafe.Add(a, uint32(c)+103)) = aR
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = aR
	bN = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+107)) = uint8(bN)
	*(*uint8)(unsafe.Add(a, uint32(c)+112)) = uint8(aR)
	*(*int64)(unsafe.Add(a, uint32(c)+120)) = c9
	*(*uint8)(unsafe.Add(a, uint32(c)+131)) = uint8(bN)
	dI = c + 80
	*(*uint8)(unsafe.Add(a, uint32(dI)+26)) = uint8(bN)
	m.StepsLeft = b - 1
	bO = Fn1089(m, d, 25925616, dI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = d + 12
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bO
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = h2
	if bO == 0 {
		goto az
	}
	aT = c + 60
	*(*int32)(unsafe.Add(a, uint32(aT))) = d
	h5 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	*(*int32)(unsafe.Add(a, uint32(aT)+4)) = h5
	h6 = *(*int32)(unsafe.Add(a, uint32(bO)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)))
	aU = *(*int32)(unsafe.Add(a, uint32(h7)+4))
	h8 = *(*int32)(unsafe.Add(a, uint32(aU)+792))
	*(*int32)(unsafe.Add(a, uint32(aU)+792)) = h8 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = aU
	h9 = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = h9
	s = *(*int32)(unsafe.Add(a, uint32(c)+140))
	bP = 0
	ia = *(*int32)(unsafe.Add(a, uint32(s)+88))
	ae = ia + 72
	ib = m.G0
	g = ib - 32
	m.G0 = g
	ic = *(*int32)(unsafe.Add(a, uint32(s)+112))
	id = *(*int32)(unsafe.Add(a, uint32(ic)+uint32(_consts[4])))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+2112))
	dK = s + 48
	*(*int32)(unsafe.Add(a, uint32(g))) = dK
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ie
	ig = *(*int32)(unsafe.Add(a, uint32(s)+48))
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = g
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ig
	m.StepsLeft = b - 1
	ih = Fn6838(m, s, ae, g+8, 8637704, 14)
	a = m.M
	b = m.StepsLeft
	ii = *(*int32)(unsafe.Add(a, uint32(g)))
	ij = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(ii))) = ij
	if ih == bP {
		aX = bP
		goto f
	}
	aV = *(*int32)(unsafe.Add(a, uint32(ae)))
	dL = *(*int32)(unsafe.Add(a, uint32(aV+56)))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(dL)+1036)))
	if ik == 0 {
		goto aA
	}
aB:
	dQ = 0
	aW = dQ
	bQ = dQ
aC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch aW {
	case 0, 3:
		goto o
	default:
	}
	iE = *(*int32)(unsafe.Add(a, uint32(ae)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE+56)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF+bQ)))
	if iG != 0 {
		goto o
	}
	bR = 0
	m.StepsLeft = b - 1
	iH = Fn6632(m, s, ae, aW, bR)
	a = m.M
	b = m.StepsLeft
	if iH == bR {
		aX = bR
		goto f
	}
o:
	dR = 1
	dS = bQ + 8
	if dS != 776 {
		aW = aW + dR
		bQ = dS
		goto aC
	}
	aX = dR
f:
	m.G0 = g + 32
	if aX == 0 {
		goto d
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+140))
	as = c + 76
	dT = 8539297
	iI = m.G0
	x = iI - 16
	m.G0 = x
	m.StepsLeft = b - 1
	iJ = Fn1018(m, dT)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(x))) = 0
	m.StepsLeft = b - 1
	L = Fn6707(m, h, dT, iJ, x)
	a = m.M
	b = m.StepsLeft
	if L == 0 {
		goto aD
	}
	at = *(*int32)(unsafe.Add(a, uint32(L)))
	if at&512 == 0 {
		bV = L
		goto p
	}
	if at&2048 != 0 {
		goto aE
	}
	iK = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if at&64 != 0 {
		goto aF
	}
	N = iK
aG:
	aY = *(*int32)(unsafe.Add(a, uint32(L)+4))
	if at&1024 != 0 {
		goto aH
	}
	iN = int32(*(*uint16)(unsafe.Add(a, uint32(N))))
	dY = (iN + 208) & 255
	if uint32(aY) < 2 {
		aZ = dY
		goto g
	}
	dZ = dY
	bT = N + 2
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iO = int32(*(*uint16)(unsafe.Add(a, uint32(bT))))
	d0 = dZ*10 + (iO+208)&255
	d1 = bT + 2
	if uint32(d1) < uint32(N+aY<<1) {
		dZ = d0
		bT = d1
		goto aI
	}
	bU = d0
aJ:
	if bU < 0 {
		bV = L
		goto p
	}
	aZ = bU
g:
	d2 = 1
	bV = aZ<<(uint(d2)%32) | d2
p:
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = bV
	*(*int32)(unsafe.Add(a, uint32(x))) = h + 48
	iP = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = x
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = iP
	m.StepsLeft = b - 1
	iQ = Fn6774(m, h, as, x+8, 7, 2, 0)
	a = m.M
	b = m.StepsLeft
	iR = *(*int32)(unsafe.Add(a, uint32(x)))
	iS = *(*int32)(unsafe.Add(a, uint32(x)+4))
	*(*int32)(unsafe.Add(a, uint32(iR))) = iS
	d3 = iQ
aK:
	m.G0 = x + 16
	if d3 == 0 {
		goto d
	}
	d4 = 8539346
	iT = m.G0
	y = iT - 16
	m.G0 = y
	m.StepsLeft = b - 1
	iU = Fn1018(m, d4)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(y))) = 0
	m.StepsLeft = b - 1
	O = Fn6707(m, h, d4, iU, y)
	a = m.M
	b = m.StepsLeft
	if O == 0 {
		goto aL
	}
	au = *(*int32)(unsafe.Add(a, uint32(O)))
	if au&512 == 0 {
		bZ = O
		goto q
	}
	if au&2048 != 0 {
		goto aM
	}
	iV = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if au&64 != 0 {
		goto aN
	}
	P = iV
aO:
	a0 = *(*int32)(unsafe.Add(a, uint32(O)+4))
	if au&1024 != 0 {
		goto aP
	}
	iY = int32(*(*uint16)(unsafe.Add(a, uint32(P))))
	d9 = (iY + 208) & 255
	if uint32(a0) < 2 {
		a1 = d9
		goto h
	}
	ea = d9
	bX = P + 2
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iZ = int32(*(*uint16)(unsafe.Add(a, uint32(bX))))
	eb = ea*10 + (iZ+208)&255
	ec = bX + 2
	if uint32(ec) < uint32(P+a0<<1) {
		ea = eb
		bX = ec
		goto aQ
	}
	bY = eb
aR:
	if bY < 0 {
		bZ = O
		goto q
	}
	a1 = bY
h:
	ed = 1
	bZ = a1<<(uint(ed)%32) | ed
q:
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = bZ
	*(*int32)(unsafe.Add(a, uint32(y))) = h + 48
	i0 = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = y
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = i0
	m.StepsLeft = b - 1
	i1 = Fn6774(m, h, as, y+8, 8, 1, 0)
	a = m.M
	b = m.StepsLeft
	i2 = *(*int32)(unsafe.Add(a, uint32(y)))
	i3 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	*(*int32)(unsafe.Add(a, uint32(i2))) = i3
	ee = i1
aS:
	m.G0 = y + 16
	if ee == 0 {
		goto d
	}
	ef = 8539330
	i4 = m.G0
	z = i4 - 16
	m.G0 = z
	m.StepsLeft = b - 1
	i5 = Fn1018(m, ef)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(z))) = 0
	m.StepsLeft = b - 1
	Q = Fn6707(m, h, ef, i5, z)
	a = m.M
	b = m.StepsLeft
	if Q == 0 {
		goto aT
	}
	av = *(*int32)(unsafe.Add(a, uint32(Q)))
	if av&512 == 0 {
		b3 = Q
		goto r
	}
	if av&2048 != 0 {
		goto aU
	}
	i6 = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	if av&64 != 0 {
		goto aV
	}
	R = i6
aW:
	a2 = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if av&1024 != 0 {
		goto aX
	}
	i9 = int32(*(*uint16)(unsafe.Add(a, uint32(R))))
	ek = (i9 + 208) & 255
	if uint32(a2) < 2 {
		a3 = ek
		goto i
	}
	el = ek
	b1 = R + 2
aY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ja = int32(*(*uint16)(unsafe.Add(a, uint32(b1))))
	em = el*10 + (ja+208)&255
	en = b1 + 2
	if uint32(en) < uint32(R+a2<<1) {
		el = em
		b1 = en
		goto aY
	}
	b2 = em
aZ:
	if b2 < 0 {
		b3 = Q
		goto r
	}
	a3 = b2
i:
	eo = 1
	b3 = a3<<(uint(eo)%32) | eo
r:
	*(*int32)(unsafe.Add(a, uint32(z)+8)) = b3
	*(*int32)(unsafe.Add(a, uint32(z))) = h + 48
	jb = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = z
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = jb
	m.StepsLeft = b - 1
	jc = Fn6774(m, h, as, z+8, 9, 1, 0)
	a = m.M
	b = m.StepsLeft
	jd = *(*int32)(unsafe.Add(a, uint32(z)))
	je = *(*int32)(unsafe.Add(a, uint32(z)+4))
	*(*int32)(unsafe.Add(a, uint32(jd))) = je
	ep = jc
a0:
	m.G0 = z + 16
	if ep == 0 {
		goto d
	}
	eq = 8539312
	er = 0
	jf = m.G0
	A = jf - 16
	m.G0 = A
	m.StepsLeft = b - 1
	jg = Fn1018(m, eq)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(A))) = 0
	m.StepsLeft = b - 1
	S = Fn6707(m, h, eq, jg, A)
	a = m.M
	b = m.StepsLeft
	if S == er {
		goto a1
	}
	aw = *(*int32)(unsafe.Add(a, uint32(S)))
	if aw&512 == 0 {
		b7 = S
		goto s
	}
	if aw&2048 != 0 {
		goto a2
	}
	jh = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if aw&64 != 0 {
		goto a3
	}
	T = jh
a4:
	a4 = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if aw&1024 != 0 {
		goto a5
	}
	jk = int32(*(*uint16)(unsafe.Add(a, uint32(T))))
	ew = (jk + 208) & 255
	if uint32(a4) < 2 {
		a5 = ew
		goto j
	}
	ex = ew
	b5 = T + 2
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jl = int32(*(*uint16)(unsafe.Add(a, uint32(b5))))
	ey = ex*10 + (jl+208)&255
	ez = b5 + 2
	if uint32(ez) < uint32(T+a4<<1) {
		ex = ey
		b5 = ez
		goto a6
	}
	b6 = ey
a7:
	if b6 < 0 {
		b7 = S
		goto s
	}
	a5 = b6
j:
	eA = 1
	b7 = a5<<(uint(eA)%32) | eA
s:
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(A))) = h + 48
	jm = *(*int32)(unsafe.Add(a, uint32(h)+48))
	*(*int32)(unsafe.Add(a, uint32(h)+48)) = A
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = jm
	m.StepsLeft = b - 1
	jn = Fn6774(m, h, as, A+8, 10, er, 0)
	a = m.M
	b = m.StepsLeft
	jo = *(*int32)(unsafe.Add(a, uint32(A)))
	jp = *(*int32)(unsafe.Add(a, uint32(A)+4))
	*(*int32)(unsafe.Add(a, uint32(jo))) = jp
	eB = jn
a8:
	m.G0 = A + 16
	if eB != 0 {
		goto a9
	}
d:
	jq = m.G0
	eC = 16
	a6 = jq - eC
	m.G0 = a6
	*(*int32)(unsafe.Add(a, uint32(a6))) = 8570960
	jr = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	Fn973(m, jr, 8630882, a6)
	a = m.M
	b = m.StepsLeft
	m.G0 = a6 + eC
	f1 = c
	f2 = r
	f3 = d
	f4 = ad
	f5 = G
ba:
	cV = *(*int32)(unsafe.Add(a, uint32(aT)))
	cW = *(*int32)(unsafe.Add(a, uint32(cV)+88))
	cX = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	*(*int32)(unsafe.Add(a, uint32(cV)+88)) = cX
	if cX != 0 {
		goto bb
	}
	f6 = 0
bc:
	*(*int32)(unsafe.Add(a, uint32(cV)+84)) = f6
	if cW != 0 {
		goto bd
	}
be:
	bp = f1
	f7 = f2
	f8 = f3
	f9 = f4
	ga = f5
bf:
	l1 = *(*int32)(unsafe.Add(a, uint32(bp)+68))
	l2 = *(*int32)(unsafe.Add(a, uint32(bp)+72))
	*(*int32)(unsafe.Add(a, uint32(l1))) = l2
	m.StepsLeft = b - 1
	Fn175(m, c+124)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn175(m, c+120)
	a = m.M
	b = m.StepsLeft
	cY = bp
	aC = f7
	bq = f8
	cZ = f9
	c0 = ga
	goto X
V:
	gY = 4294967296
	*(*int64)(unsafe.Add(a, uint32(c)+8)) = gY
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = gY
	m.StepsLeft = b - 1
	hZ = Fn6667(m, d, c+8)
	a = m.M
	b = m.StepsLeft
	if hZ != 0 {
		goto ay
	}
	goto W
az:
	h3 = m.G0
	dJ = 16
	aS = h3 - dJ
	m.G0 = aS
	*(*int32)(unsafe.Add(a, uint32(aS))) = 8570973
	h4 = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	Fn973(m, h4, 8630882, aS)
	a = m.M
	b = m.StepsLeft
	m.G0 = aS + dJ
	bp = c
	f7 = r
	f8 = d
	f9 = ad
	ga = G
	goto bf
a9:
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = c + 140
	js = base.AtomicLoad32_8u(m, c, int32(40))
	if js != 0 {
		goto k
	}
	af = c + 56
	a7 = 0
	jt = m.G0
	t = jt - 96
	m.G0 = t
	ju = *(*int32)(unsafe.Add(a, uint32(af)))
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	m.StepsLeft = b - 1
	b8 = Fn1093(m, t+32, jv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b8)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(b8))) = 8573016
	*(*uint8)(unsafe.Add(a, uint32(t)+28)) = uint8(a7)
	jw = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	a8 = int32(*(*int8)(unsafe.Add(a, uint32(l0)+11)))
	jx = base.B2i32(a8 < a7)
	if a8 < a7 {
		goto bg
	}
	eD = a8
bh:
	jy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if a8 < a7 {
		goto bi
	}
	a9 = l0
bj:
	if a9 != 0 {
		goto bk
	}
	eE = 0
bl:
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = eE
	if a9 != 0 {
		goto bm
	}
	eF = 8637777
bn:
	*(*int32)(unsafe.Add(a, uint32(t)+20)) = eF
	jz = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(t)+8)) = -523986010112
	b9 = *(*int32)(unsafe.Add(a, uint32(jz)))
	jA = *(*int32)(unsafe.Add(a, uint32(b9)+52))
	*(*int32)(unsafe.Add(a, uint32(b9)+52)) = t
	*(*int32)(unsafe.Add(a, uint32(t))) = b9 + 52
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = jA
	jB = *(*int32)(unsafe.Add(a, uint32(af)))
	jC = *(*int32)(unsafe.Add(a, uint32(jB)))
	eG = t + 20
	m.StepsLeft = b - 1
	jD = Fn6451(m, jC, b8, eG, t+8)
	a = m.M
	b = m.StepsLeft
	jE = *(*int32)(unsafe.Add(a, uint32(t)))
	jF = *(*int32)(unsafe.Add(a, uint32(t)+4))
	*(*int32)(unsafe.Add(a, uint32(jE))) = jF
	m.StepsLeft = b - 1
	Fn116(m, eG)
	a = m.M
	b = m.StepsLeft
	m.G0 = t + 96
	if jD == 0 {
		goto k
	}
	ba = l0 + 12
	bb = 0
	jG = m.G0
	u = jG - 96
	m.G0 = u
	jH = *(*int32)(unsafe.Add(a, uint32(af)))
	jI = *(*int32)(unsafe.Add(a, uint32(jH)))
	m.StepsLeft = b - 1
	ca = Fn1093(m, u+32, jI)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ca)+48)) = 1
	*(*int32)(unsafe.Add(a, uint32(ca))) = 8572981
	*(*uint8)(unsafe.Add(a, uint32(u)+28)) = uint8(bb)
	jJ = *(*int32)(unsafe.Add(a, uint32(ba)+4))
	bc = int32(*(*int8)(unsafe.Add(a, uint32(ba)+11)))
	jK = base.B2i32(bc < bb)
	if bc < bb {
		goto bo
	}
	eH = bc
bp:
	jL = *(*int32)(unsafe.Add(a, uint32(ba)))
	if bc < bb {
		goto bq
	}
	bd = ba
br:
	if bd != 0 {
		goto bs
	}
	eI = 0
bt:
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = eI
	if bd != 0 {
		goto bu
	}
	eJ = 8637777
bv:
	*(*int32)(unsafe.Add(a, uint32(u)+20)) = eJ
	jM = *(*int32)(unsafe.Add(a, uint32(af)))
	*(*int64)(unsafe.Add(a, uint32(u)+8)) = -523986010112
	cb = *(*int32)(unsafe.Add(a, uint32(jM)))
	jN = *(*int32)(unsafe.Add(a, uint32(cb)+52))
	*(*int32)(unsafe.Add(a, uint32(cb)+52)) = u
	*(*int32)(unsafe.Add(a, uint32(u))) = cb + 52
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = jN
	jO = *(*int32)(unsafe.Add(a, uint32(af)))
	jP = *(*int32)(unsafe.Add(a, uint32(jO)))
	eK = u + 20
	m.StepsLeft = b - 1
	jQ = Fn6451(m, jP, ca, eK, u+8)
	a = m.M
	b = m.StepsLeft
	jR = *(*int32)(unsafe.Add(a, uint32(u)))
	jS = *(*int32)(unsafe.Add(a, uint32(u)+4))
	*(*int32)(unsafe.Add(a, uint32(jR))) = jS
	m.StepsLeft = b - 1
	Fn116(m, eK)
	a = m.M
	b = m.StepsLeft
	m.G0 = u + 96
	if jQ == 0 {
		goto k
	}
	cc = c + 248
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if jT != 0 {
		goto a
	}
	jU = base.AtomicLoad32_8u(m, c, int32(40))
	if jU != 0 {
		goto a
	}
	jV = base.AtomicLoad32_8u(m, r, int32(88))
	if jV != 0 {
		goto a
	}
	jW = 0
	jX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, _consts[5]))))
	an = *(*int64)(unsafe.Add(a, uint32(bE)))
	f = *(*int32)(unsafe.Add(a, uint32(c)+140))
	cd = f + 52
	*(*int32)(unsafe.Add(a, uint32(c)+240)) = cd
	*(*int64)(unsafe.Add(a, uint32(c)+248)) = -523986010112
	jY = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = c + 240
	*(*int32)(unsafe.Add(a, uint32(c)+244)) = jY
	m.StepsLeft = b - 1
	jZ = Fn5493(m, f, as, 8539207, cc)
	a = m.M
	b = m.StepsLeft
	if jZ == jW {
		goto e
	}
	gZ = *(*int64)(unsafe.Add(a, uint32(c)+248))
	if gZ&-4294967296 != -498216206336 {
		goto e
	}
	m.StepsLeft = b - 1
	j0 = Fn6421(m, base.I32_wrap_i64(gZ))
	a = m.M
	b = m.StepsLeft
	if j0 == 0 {
		goto e
	}
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+239)) = uint8(eL)
	*(*int32)(unsafe.Add(a, uint32(c)+232)) = eL
	*(*int64)(unsafe.Add(a, uint32(c)+224)) = 0
	F = c + 192
	j1 = m.G0
	U = j1 - 32
	m.G0 = U
	if uint64(an) <= 4294967295 {
		goto by
	}
	if 10000000000 <= uint64(an) {
		goto bz
	}
	da = an
	V = U
bA:
	g2 = 100000000
	g3 = base.I64_div_u_s(da, g2)
	ax = 1
	j4 = int32(*(*uint16)(unsafe.Add(a, uint32(base.I32_wrap_i64(g3)<<(uint(ax)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(V))) = uint16(j4)
	eM = base.I32_wrap_i64(da - g3*g2)
	eN = 1000000
	eO = base.I32_div_u_s(eM, eN)
	j5 = int32(*(*uint16)(unsafe.Add(a, uint32(eO<<(uint(ax)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(V)+2)) = uint16(j5)
	eP = eM - eO*eN
	eQ = 10000
	eR = base.I32_div_u_s(eP, eQ)
	j6 = int32(*(*uint16)(unsafe.Add(a, uint32(eR<<(uint(ax)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(V)+4)) = uint16(j6)
	eS = eP - eR*eQ
	eT = 65535
	eU = 100
	eV = base.I32_div_u_s(eS&eT, eU)
	j7 = int32(*(*uint16)(unsafe.Add(a, uint32(eV<<(uint(ax)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(V)+6)) = uint16(j7)
	j8 = int32(*(*uint16)(unsafe.Add(a, uint32((eS-eV*eU)&eT<<(uint(ax)%32))+uint32(_consts[1]))))
	*(*uint16)(unsafe.Add(a, uint32(V)+8)) = uint16(j8)
	eW = V + 10
bB:
	H = eW - U
	if uint32(H) < 2147483639 {
		goto bC
	}
	m.StepsLeft = b - 1
	Fn608(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aA:
	il = *(*int32)(unsafe.Add(a, uint32(aV)))
	im = *(*int32)(unsafe.Add(a, uint32(il)))
	in = *(*int32)(unsafe.Add(a, uint32(im)))
	io = int32(*(*uint8)(unsafe.Add(a, uint32(in)+6)))
	if io&2 != 0 {
		goto bD
	}
	dO = aV
bE:
	ip = *(*int32)(unsafe.Add(a, uint32(s)+52))
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = g
	*(*int32)(unsafe.Add(a, uint32(g))) = s + 52
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ip
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = base.I64_extend_i32_u(dO) | -498216206336
	iq = *(*int32)(unsafe.Add(a, uint32(s)+112))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+uint32(_consts[4])))
	is = *(*int32)(unsafe.Add(a, uint32(ir)+736))
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = dK
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = is
	it = *(*int32)(unsafe.Add(a, uint32(s)+48))
	*(*int32)(unsafe.Add(a, uint32(s)+48)) = g + 20
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = it
	dP = 8
	m.StepsLeft = b - 1
	iu = Fn6838(m, s, ae, g+28, g+dP, dP)
	a = m.M
	b = m.StepsLeft
	iv = *(*int32)(unsafe.Add(a, uint32(g)+20))
	iw = *(*int32)(unsafe.Add(a, uint32(g)+24))
	*(*int32)(unsafe.Add(a, uint32(iv))) = iw
	if iu == 0 {
		goto bF
	}
	iz = *(*int32)(unsafe.Add(a, uint32(ae)))
	iA = *(*int32)(unsafe.Add(a, uint32(iz+56)))
	iB = 1
	*(*uint8)(unsafe.Add(a, uint32(iA)+1036)) = uint8(iB)
	iC = *(*int32)(unsafe.Add(a, uint32(g)))
	iD = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iD
	goto aB
bD:
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+840))
	if dM != 0 {
		goto bG
	}
	dN = aV
bH:
	dO = dN
	goto bE
bG:
	dN = dM
	goto bH
bF:
	ix = *(*int32)(unsafe.Add(a, uint32(g)))
	iy = *(*int32)(unsafe.Add(a, uint32(g)+4))
	*(*int32)(unsafe.Add(a, uint32(ix))) = iy
	aX = bP
	goto f
aD:
	d3 = 0
	goto aK
aE:
	aZ = int32(uint32(at) >> 16)
	goto g
aF:
	N = L + 8
	goto aG
aH:
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(N))))
	dU = (iL - 48) & 255
	if uint32(aY) < 2 {
		aZ = dU
		goto g
	}
	dV = dU
	bS = N + 1
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(bS))))
	dW = dV*10 + (iM-48)&255
	dX = bS + 1
	if uint32(dX) < uint32(N+aY) {
		dV = dW
		bS = dX
		goto bI
	}
	bU = dW
	goto aJ
aL:
	ee = 0
	goto aS
aM:
	a1 = int32(uint32(au) >> 16)
	goto h
aN:
	P = O + 8
	goto aO
aP:
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	d5 = (iW - 48) & 255
	if uint32(a0) < 2 {
		a1 = d5
		goto h
	}
	d6 = d5
	bW = P + 1
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	d7 = d6*10 + (iX-48)&255
	d8 = bW + 1
	if uint32(d8) < uint32(P+a0) {
		d6 = d7
		bW = d8
		goto bJ
	}
	bY = d7
	goto aR
aT:
	ep = 0
	goto a0
aU:
	a3 = int32(uint32(av) >> 16)
	goto i
aV:
	R = Q + 8
	goto aW
aX:
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	eg = (i7 - 48) & 255
	if uint32(a2) < 2 {
		a3 = eg
		goto i
	}
	eh = eg
	b0 = R + 1
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	ei = eh*10 + (i8-48)&255
	ej = b0 + 1
	if uint32(ej) < uint32(R+a2) {
		eh = ei
		b0 = ej
		goto bK
	}
	b2 = ei
	goto aZ
a1:
	eB = 0
	goto a8
a2:
	a5 = int32(uint32(aw) >> 16)
	goto j
a3:
	T = S + 8
	goto a4
a5:
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(T))))
	es = (ji - 48) & 255
	if uint32(a4) < 2 {
		a5 = es
		goto j
	}
	et = es
	b4 = T + 1
bL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(b4))))
	eu = et*10 + (jj-48)&255
	ev = b4 + 1
	if uint32(ev) < uint32(T+a4) {
		et = eu
		b4 = ev
		goto bL
	}
	b6 = eu
	goto a7
a:
	o = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(o)+1100)) = 0
	cR = o + 1104
	lW = *(*int32)(unsafe.Add(a, uint32(o)+1104))
	if cR == lW {
		goto bM
	}
bN:
	*(*int64)(unsafe.Add(a, uint32(o)+1120)) = -523986010112
	cT = o + 1128
	lX = *(*int32)(unsafe.Add(a, uint32(o)+1128))
	if cT == lX {
		goto bO
	}
bP:
	*(*int32)(unsafe.Add(a, uint32(o)+1140)) = 0
	f1 = c
	f2 = r
	f3 = d
	f4 = ad
	f5 = G
	goto ba
k:
	ln = base.AtomicLoad32_8u(m, c, int32(40))
	if ln != 0 {
		goto a
	}
	lo = base.AtomicLoad32_8u(m, r, int32(88))
	if lo != 0 {
		goto a
	}
	l = c + 240
	fF = 8629095
	m.StepsLeft = b - 1
	lp = Fn1018(m, fF)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn609(m, l, fF, lp)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = -523986010112
	aA = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = aA + 52
	lq = *(*int32)(unsafe.Add(a, uint32(aA)+52))
	*(*int32)(unsafe.Add(a, uint32(aA)+52)) = c + 168
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = lq
	fG = c + 176
	lr = *(*int32)(unsafe.Add(a, uint32(aA)+1100))
	if 2 <= lr {
		goto bQ
	}
	fH = 0
bR:
	if fH != 0 {
		goto bS
	}
bT:
	lO = *(*int32)(unsafe.Add(a, uint32(l)))
	lP = int32(*(*int8)(unsafe.Add(a, uint32(l)+11)))
	if lP < 0 {
		goto bU
	}
	fX = l
bV:
	lQ = m.G0
	fY = 16
	bo = lQ - fY
	m.G0 = bo
	*(*int32)(unsafe.Add(a, uint32(bo))) = fX
	lR = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	Fn973(m, lR, 8630882, bo)
	a = m.M
	b = m.StepsLeft
	m.G0 = bo + fY
	lS = *(*int32)(unsafe.Add(a, uint32(c)+168))
	lT = *(*int32)(unsafe.Add(a, uint32(c)+172))
	*(*int32)(unsafe.Add(a, uint32(lS))) = lT
	lU = int32(*(*int8)(unsafe.Add(a, uint32(l)+11)))
	if lU < 0 {
		goto bW
	}
bX:
	goto a
bg:
	eD = jw
	goto bh
bi:
	a9 = jy
	goto bj
bk:
	eE = eD
	goto bl
bm:
	eF = a9
	goto bn
bo:
	eH = jJ
	goto bp
bq:
	bd = jL
	goto br
bs:
	eI = eH
	goto bt
bu:
	eJ = bd
	goto bv
e:
	ld = *(*int32)(unsafe.Add(a, uint32(c)+240))
	le = *(*int32)(unsafe.Add(a, uint32(c)+244))
	*(*int32)(unsafe.Add(a, uint32(ld))) = le
	lf = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	Fn6738(m, lf)
	a = m.M
	b = m.StepsLeft
	k = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(k)+1100)) = 0
	cB = k + 1104
	lg = *(*int32)(unsafe.Add(a, uint32(k)+1104))
	if cB == lg {
		goto bY
	}
bZ:
	*(*int64)(unsafe.Add(a, uint32(k)+1120)) = -523986010112
	cD = k + 1128
	lh = *(*int32)(unsafe.Add(a, uint32(k)+1128))
	if cD == lh {
		goto b0
	}
b1:
	*(*int32)(unsafe.Add(a, uint32(k)+1140)) = 0
	li = int32(*(*uint8)(unsafe.Add(a, uint32(c)+28)))
	if li != 0 {
		goto a
	}
	lj = base.AtomicLoad32_8u(m, c, int32(40))
	if lj != 0 {
		goto a
	}
	lk = base.AtomicLoad32_8u(m, r, int32(88))
	if lk != 0 {
		goto a
	}
	ll = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	g9 = Fn5432(m, ll)
	a = m.M
	b = m.StepsLeft
	if g9 < 0 {
		goto b2
	}
	ha = g9 * 1000000
b3:
	lm = base.AtomicWait32(m, int32(0), int32(25945264), jX, ha)
	goto bw
b4:
	fB = c + 212
	k9 = int32(*(*int8)(unsafe.Add(a, uint32(fB)+11)))
	if k9 < 0 {
		goto b5
	}
b6:
	fC = c + 224
	lb = int32(*(*int8)(unsafe.Add(a, uint32(fC)+11)))
	if lb < 0 {
		goto b7
	}
b8:
	goto e
l:
	goto b4
b9:
	ay = c + 168
	e0 = 0
	m.StepsLeft = b - 1
	be = Fn616(m, F, e0, 8539854)
	a = m.M
	b = m.StepsLeft
	ka = *(*int32)(unsafe.Add(a, uint32(be)+8))
	*(*int32)(unsafe.Add(a, uint32(ay)+8)) = ka
	m9 = *(*int64)(unsafe.Add(a, uint32(be)))
	*(*int64)(unsafe.Add(a, uint32(ay))) = m9
	*(*int64)(unsafe.Add(a, uint32(be))) = 0
	*(*int32)(unsafe.Add(a, uint32(be)+8)) = e0
	cf = c + 212
	m.StepsLeft = b - 1
	bf = Fn612(m, ay, 8539784)
	a = m.M
	b = m.StepsLeft
	kb = *(*int32)(unsafe.Add(a, uint32(bf)+8))
	*(*int32)(unsafe.Add(a, uint32(cf)+8)) = kb
	na = *(*int64)(unsafe.Add(a, uint32(bf)))
	*(*int64)(unsafe.Add(a, uint32(cf))) = na
	*(*int64)(unsafe.Add(a, uint32(bf))) = 0
	*(*int32)(unsafe.Add(a, uint32(bf)+8)) = 0
	kc = int32(*(*int8)(unsafe.Add(a, uint32(ay)+11)))
	if kc < 0 {
		goto ca
	}
cb:
	ke = int32(*(*int8)(unsafe.Add(a, uint32(F)+11)))
	if ke < 0 {
		goto cc
	}
cd:
	e1 = c + 224
	m.StepsLeft = b - 1
	kg = Fn138(m, 25937032, cf, c+239, e1)
	a = m.M
	b = m.StepsLeft
	if kg == 0 {
		goto l
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(c)+239)))
	if kh != 82 {
		goto l
	}
	ki = *(*int32)(unsafe.Add(a, uint32(c)+228))
	bg = int32(*(*int8)(unsafe.Add(a, uint32(c)+235)))
	kj = base.B2i32(bg < 0)
	if bg < 0 {
		goto ce
	}
	e2 = bg
cf:
	if e2 == 0 {
		goto l
	}
	kk = *(*int32)(unsafe.Add(a, uint32(c)+224))
	if bg < 0 {
		goto cg
	}
	cg = e1
ch:
	kl = m.G0
	w = kl - 128
	m.G0 = w
	*(*int32)(unsafe.Add(a, uint32(w)+40)) = cg
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = cg
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = -1
	db = 0
	*(*int64)(unsafe.Add(a, uint32(w)+96)) = db
	km = *(*int32)(unsafe.Add(a, uint32(w)+40))
	ch = *(*int32)(unsafe.Add(a, uint32(w)+4))
	*(*int64)(unsafe.Add(a, uint32(w)+104)) = base.I64_extend_i32_s(km - ch)
	e3 = *(*int32)(unsafe.Add(a, uint32(w)+8))
	if 1|base.B2i32(base.I64_extend_i32_s(e3-ch) <= db) != 0 {
		goto ci
	}
	e4 = ch + base.I32_wrap_i64(db)
cj:
	*(*int32)(unsafe.Add(a, uint32(w)+92)) = e4
	m.StepsLeft = b - 1
	dc = Fn1007(m, w, 10, 1, -1)
	a = m.M
	b = m.StepsLeft
	m.G0 = w + 128
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = cd
	*(*int64)(unsafe.Add(a, uint32(c)+200)) = -523986010112
	kn = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = F
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = kn
	m.StepsLeft = b - 1
	ko = Fn105(m, f, dc, c+200)
	a = m.M
	b = m.StepsLeft
	if ko != 0 {
		goto ck
	}
cl:
	if base.B2i32(dc == 0) == 0 {
		goto cm
	}
cn:
	k3 = *(*int32)(unsafe.Add(a, uint32(c)+192))
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+196))
	*(*int32)(unsafe.Add(a, uint32(k3))) = k4
	fz = c + 212
	k5 = int32(*(*int8)(unsafe.Add(a, uint32(fz)+11)))
	if k5 < 0 {
		goto co
	}
cp:
	fA = c + 224
	k7 = int32(*(*int8)(unsafe.Add(a, uint32(fA)+11)))
	if k7 < 0 {
		goto cq
	}
cr:
	goto bx
by:
	m.StepsLeft = b - 1
	j2 = Fn622(m, U, base.I32_wrap_i64(an))
	a = m.M
	b = m.StepsLeft
	eW = j2
	goto bB
bz:
	g0 = 10000000000
	g1 = base.I64_div_u_s(an, g0)
	m.StepsLeft = b - 1
	j3 = Fn622(m, U, base.I32_wrap_i64(g1))
	a = m.M
	b = m.StepsLeft
	da = an - g1*g0
	V = j3
	goto bA
bC:
	if uint32(H) <= 10 {
		goto cs
	}
	eX = 2147483640
	eY = H & eX
	m.StepsLeft = b - 1
	eZ = Fn909(m, eY+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = eY - eX
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = H
	*(*int32)(unsafe.Add(a, uint32(F))) = eZ
	ce = eZ
ct:
	if H != 0 {
		goto cu
	}
cv:
	j9 = 0
	*(*uint8)(unsafe.Add(a, uint32(ce+H))) = uint8(j9)
	m.G0 = U + 32
	goto b9
cs:
	*(*uint8)(unsafe.Add(a, uint32(F)+11)) = uint8(H)
	ce = F
	goto ct
cu:
	base.MemoryCopy(m, ce, U, H)
	goto cv
ca:
	kd = *(*int32)(unsafe.Add(a, uint32(ay)))
	m.StepsLeft = b - 1
	Fn1062(m, kd)
	a = m.M
	b = m.StepsLeft
	goto cb
cc:
	kf = *(*int32)(unsafe.Add(a, uint32(F)))
	m.StepsLeft = b - 1
	Fn1062(m, kf)
	a = m.M
	b = m.StepsLeft
	goto cd
ce:
	e2 = ki
	goto cf
cg:
	cg = kk
	goto ch
ci:
	e4 = e3
	goto cj
ck:
	kp = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = c + 168 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = f + 56
	*(*int32)(unsafe.Add(a, uint32(c)+168)) = 8637692
	nb = *(*int64)(unsafe.Add(a, uint32(c)+200))
	*(*int64)(unsafe.Add(a, uint32(c)+184)) = nb
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = kp
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = cd
	*(*int64)(unsafe.Add(a, uint32(c)+160)) = -523986010112
	kq = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = c + 152
	*(*int32)(unsafe.Add(a, uint32(c)+156)) = kq
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = c + 184
	e5 = 1
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = e5
	ci = 0
	kr = m.G0
	e6 = 144
	e = kr - e6
	m.G0 = e
	ks = *(*int32)(unsafe.Add(a, uint32(f)+56))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = e + 44
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(ci)
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = 0
	*(*int32)(unsafe.Add(a, uint32(e)+72)) = 8
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = ci
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(e)+56)) = f | e5
	cj = e + 80
	*(*int32)(unsafe.Add(a, uint32(e)+60)) = cj
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = f + 56
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = ks
	e7 = c + e6
	ag = *(*int32)(unsafe.Add(a, uint32(e7)))
	if 500001 <= uint32(ag) {
		goto cw
	}
	ah = ag + 2
	if 7 <= uint32(ag) {
		goto cx
	}
	fj = cj
	fk = ci
cy:
	fl = 3
	fm = fj + fk<<(uint(fl)%32)
	cr = fm
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(cr))) = -523986010112
	fn = cr + 8
	if uint32(fn) < uint32(fm+ah<<(uint(fl)%32)) {
		cr = fn
		goto cz
	}
	fo = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+32)) = uint8(fo)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = ag
	kB = *(*int32)(unsafe.Add(a, uint32(e)+64))
	*(*int32)(unsafe.Add(a, uint32(e)+64)) = kB + ah
	kC = *(*int32)(unsafe.Add(a, uint32(e)+60))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = kC + 16
	if ag != 0 {
		goto cA
	}
cB:
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = f + 52
	g4 = int64(*(*uint32)(unsafe.Add(a, _consts[6])))
	kG = *(*int32)(unsafe.Add(a, uint32(f)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = e + 8
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = kG
	if g4 == 0 {
		goto cC
	}
	g5 = g4 | -498216206336
cD:
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = g5
	fq = 16
	az = e + 24
	kH = *(*int32)(unsafe.Add(a, uint32(az)))
	nf = *(*int64)(unsafe.Add(a, uint32(cc)))
	*(*int64)(unsafe.Add(a, uint32(kH-fq))) = nf
	kI = *(*int32)(unsafe.Add(a, uint32(az)))
	dd = *(*int64)(unsafe.Add(a, uint32(e+fq)))
	*(*int64)(unsafe.Add(a, uint32(kI-8))) = dd
	if dd&-4294967296 != -498216206336 {
		goto m
	}
	ct = base.I32_wrap_i64(dd)
	kJ = *(*int32)(unsafe.Add(a, uint32(ct)))
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	kL = *(*int32)(unsafe.Add(a, uint32(kK)))
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(kL)+6)))
	if kM&2 == 0 {
		goto m
	}
	g6 = *(*int64)(unsafe.Add(a, uint32(cc)))
	if g6&-4294967296 != -498216206336 {
		goto b
	}
	cu = base.I32_wrap_i64(g6)
	kN = *(*int32)(unsafe.Add(a, uint32(cu)))
	kO = *(*int32)(unsafe.Add(a, uint32(kN)))
	fr = *(*int32)(unsafe.Add(a, uint32(kO)))
	if base.B2i32(fr != 25515568)&base.B2i32(fr != 25515592) != 0 {
		goto b
	}
	g7 = *(*int64)(unsafe.Add(a, uint32(cu+16)))
	if g7&96 != 0 {
		goto b
	}
	fs = base.I32_wrap_i64(g7)
	if fs&128|base.B2i32(fs&7 == 6) != 0 {
		goto b
	}
	g8 = int64(*(*uint32)(unsafe.Add(a, uint32(cu+32))))
	if g8 == 0 {
		goto b
	}
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(g8))+8)))
	if kP&14 == 0 {
		goto m
	}
b:
	kQ = *(*int32)(unsafe.Add(a, uint32(az)))
	kR = *(*int32)(unsafe.Add(a, uint32(ct+56)))
	ft = *(*int32)(unsafe.Add(a, uint32(kR)+840))
	if ft != 0 {
		goto cE
	}
	fu = ct
cF:
	*(*int64)(unsafe.Add(a, uint32(kQ-8))) = base.I64_extend_i32_u(fu) | -498216206336
m:
	m.StepsLeft = b - 1
	fv = Fn5155(m, f, az, 0, 0)
	a = m.M
	b = m.StepsLeft
	if fv != 0 {
		goto cG
	}
cH:
	kT = *(*int32)(unsafe.Add(a, uint32(e)+8))
	kU = *(*int32)(unsafe.Add(a, uint32(e)+12))
	*(*int32)(unsafe.Add(a, uint32(kT))) = kU
	cv = fv
t:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = 8637672
	kV = *(*int32)(unsafe.Add(a, uint32(e)+44))
	kW = *(*int32)(unsafe.Add(a, uint32(e)+48))
	*(*int32)(unsafe.Add(a, uint32(kV))) = kW
	fw = *(*int32)(unsafe.Add(a, uint32(e)+60))
	if cj != fw {
		goto cI
	}
cJ:
	m.G0 = e + 144
	if cv == 0 {
		goto cK
	}
cL:
	kZ = *(*int32)(unsafe.Add(a, uint32(c)+152))
	k0 = *(*int32)(unsafe.Add(a, uint32(c)+156))
	*(*int32)(unsafe.Add(a, uint32(kZ))) = k0
	k1 = *(*int32)(unsafe.Add(a, uint32(c)+172))
	k2 = *(*int32)(unsafe.Add(a, uint32(c)+176))
	*(*int32)(unsafe.Add(a, uint32(k1))) = k2
	goto cl
cM:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
cw:
	e8 = 0
	m.StepsLeft = b - 1
	Fn11038(m, f, 118, e8, 1)
	a = m.M
	b = m.StepsLeft
	cv = e8
	goto t
cx:
	j = e + 56
	e9 = e + 80
	if ah == 1 {
		goto cN
	}
cO:
	bh = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fa = 1
	if ah == fa {
		goto cP
	}
	cl = ah + bh
	if base.B2i32(uint32(cl) < uint32(ah))|base.B2i32(134217727 < uint32(cl)) != 0 {
		cm = 0
		goto u
	}
	fd = 1
	fe = 3
	cm = int32(uint32(fd<<(uint(0-base.I32_clz(cl<<(uint(fe)%32)-fd))%32)) >> (uint(fe) % 32))
u:
	ai = cm
v:
	if ai == 0 {
		goto cQ
	}
	kv = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if kv != e9 {
		goto cR
	}
	co = ai
cS:
	m.StepsLeft = b - 1
	bi = Fn163(m, j, co)
	a = m.M
	b = m.StepsLeft
	if bi != 0 {
		goto cT
	}
cU:
	cq = base.B2i32(bi != 0)
w:
	if cq == 0 {
		goto cV
	}
	kz = *(*int32)(unsafe.Add(a, uint32(e)+64))
	kA = *(*int32)(unsafe.Add(a, uint32(e)+60))
	fj = kA
	fk = kz
	goto cy
cR:
	m.StepsLeft = b - 1
	bk = Fn163(m, j, ai)
	a = m.M
	b = m.StepsLeft
	if bk != 0 {
		goto cW
	}
cX:
	cq = base.B2i32(bk != 0)
	goto w
cN:
	kt = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if kt == e9 {
		co = 16
		goto cS
	}
	goto cO
cP:
	if bh == 0 {
		cm = fa
		goto u
	}
	if 134217727 < uint32(bh) {
		ai = 0
		goto v
	}
	ck = 1
	fb = bh << (uint(ck) % 32)
	fc = fb << 3
	ai = base.B2i32(7 < uint32(ck<<(uint(0-base.I32_clz(fc-ck))%32)-fc)) | fb
	goto v
cQ:
	cn = *(*int32)(unsafe.Add(a, uint32(j)))
	if cn&1 != 0 {
		goto cY
	}
	ku = 1
	*(*uint8)(unsafe.Add(a, uint32(cn)+74)) = uint8(ku)
cZ:
	cq = 0
	goto w
cY:
	m.StepsLeft = b - 1
	Fn6732(m, cn&-2)
	a = m.M
	b = m.StepsLeft
	goto cZ
cT:
	ff = *(*int32)(unsafe.Add(a, uint32(j)+4))
	kw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	bj = 0
c0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fg = bj + ff
	if !(uint32(fg) < uint32(ff+kw<<3)) {
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = co
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = bi
		goto cU
	}
	nc = *(*int64)(unsafe.Add(a, uint32(fg)))
	*(*int64)(unsafe.Add(a, uint32(bj+bi))) = nc
	bj = bj + 8
	goto c0
cW:
	fh = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bl = 0
	cp = fh
c1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = bl + fh
	kx = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if !(uint32(fi) < uint32(cp+kx<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, cp)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(j)+16)) = ai
		*(*int32)(unsafe.Add(a, uint32(j)+4)) = bk
		goto cX
	}
	nd = *(*int64)(unsafe.Add(a, uint32(fi)))
	*(*int64)(unsafe.Add(a, uint32(bl+bk))) = nd
	ky = *(*int32)(unsafe.Add(a, uint32(j)+4))
	bl = bl + 8
	cp = ky
	goto c1
cV:
	cv = 0
	goto t
cA:
	bm = fo
	cs = 0
c2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kD = *(*int32)(unsafe.Add(a, uint32(e)+28))
	if uint32(kD) <= uint32(cs) {
		goto cM
	}
	kE = *(*int32)(unsafe.Add(a, uint32(e)+24))
	kF = *(*int32)(unsafe.Add(a, uint32(e7)+4))
	ne = *(*int64)(unsafe.Add(a, uint32(kF+bm)))
	*(*int64)(unsafe.Add(a, uint32(kE+bm))) = ne
	fp = cs + 1
	if ag != fp {
		bm = bm + 8
		cs = fp
		goto c2
	}
	goto cB
cC:
	g5 = -532575944704
	goto cD
cE:
	fu = ft
	goto cF
cG:
	kS = *(*int32)(unsafe.Add(a, uint32(az)))
	ng = *(*int64)(unsafe.Add(a, uint32(kS-16)))
	*(*int64)(unsafe.Add(a, uint32(c+160))) = ng
	goto cH
cI:
	m.StepsLeft = b - 1
	Fn1062(m, fw)
	a = m.M
	b = m.StepsLeft
	goto cJ
cK:
	*(*int32)(unsafe.Add(a, uint32(f)+1100)) = 0
	cw = f + 1104
	kX = *(*int32)(unsafe.Add(a, uint32(f)+1104))
	if cw == kX {
		goto c3
	}
c4:
	*(*int64)(unsafe.Add(a, uint32(f)+1120)) = -523986010112
	cy = f + 1128
	kY = *(*int32)(unsafe.Add(a, uint32(f)+1128))
	if cy == kY {
		goto c5
	}
c6:
	*(*int32)(unsafe.Add(a, uint32(f)+1140)) = 0
	goto cL
c3:
	*(*int64)(unsafe.Add(a, uint32(f)+1120)) = -523986010112
	cx = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+1104)) = cx + 3936
	fx = *(*int32)(unsafe.Add(a, uint32(cx)+3940))
	*(*int32)(unsafe.Add(a, uint32(f)+1108)) = fx
	*(*int32)(unsafe.Add(a, uint32(fx))) = cw
	*(*int32)(unsafe.Add(a, uint32(cx)+3940)) = cw
	goto c4
c5:
	*(*int32)(unsafe.Add(a, uint32(f)+1140)) = 0
	cz = *(*int32)(unsafe.Add(a, uint32(f)+112))
	*(*int32)(unsafe.Add(a, uint32(f)+1128)) = cz + 3816
	fy = *(*int32)(unsafe.Add(a, uint32(cz)+3820))
	*(*int32)(unsafe.Add(a, uint32(f)+1132)) = fy
	*(*int32)(unsafe.Add(a, uint32(fy))) = cy
	*(*int32)(unsafe.Add(a, uint32(cz)+3820)) = cy
	goto c6
cm:
	m.StepsLeft = b - 1
	Fn627(m, 25936996)
	a = m.M
	b = m.StepsLeft
	cA = base.I32_wrap_i64(dc)
	if cA != 0 {
		goto c7
	}
c8:
	m.StepsLeft = b - 1
	Fn1062(m, cA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn628(m, 25936996)
	a = m.M
	b = m.StepsLeft
	goto cn
c7:
	m.StepsLeft = b - 1
	Fn6005(m, cA)
	a = m.M
	b = m.StepsLeft
	goto c8
co:
	k6 = *(*int32)(unsafe.Add(a, uint32(fz)))
	m.StepsLeft = b - 1
	Fn1062(m, k6)
	a = m.M
	b = m.StepsLeft
	goto cp
cq:
	k8 = *(*int32)(unsafe.Add(a, uint32(fA)))
	m.StepsLeft = b - 1
	Fn1062(m, k8)
	a = m.M
	b = m.StepsLeft
	goto cr
b5:
	la = *(*int32)(unsafe.Add(a, uint32(fB)))
	m.StepsLeft = b - 1
	Fn1062(m, la)
	a = m.M
	b = m.StepsLeft
	goto b6
b7:
	lc = *(*int32)(unsafe.Add(a, uint32(fC)))
	m.StepsLeft = b - 1
	Fn1062(m, lc)
	a = m.M
	b = m.StepsLeft
	goto b8
bY:
	*(*int64)(unsafe.Add(a, uint32(k)+1120)) = -523986010112
	cC = *(*int32)(unsafe.Add(a, uint32(k)+112))
	*(*int32)(unsafe.Add(a, uint32(k)+1104)) = cC + 3936
	fD = *(*int32)(unsafe.Add(a, uint32(cC)+3940))
	*(*int32)(unsafe.Add(a, uint32(k)+1108)) = fD
	*(*int32)(unsafe.Add(a, uint32(fD))) = cB
	*(*int32)(unsafe.Add(a, uint32(cC)+3940)) = cB
	goto bZ
b0:
	*(*int32)(unsafe.Add(a, uint32(k)+1140)) = 0
	cE = *(*int32)(unsafe.Add(a, uint32(k)+112))
	*(*int32)(unsafe.Add(a, uint32(k)+1128)) = cE + 3816
	fE = *(*int32)(unsafe.Add(a, uint32(cE)+3820))
	*(*int32)(unsafe.Add(a, uint32(k)+1132)) = fE
	*(*int32)(unsafe.Add(a, uint32(fE))) = cD
	*(*int32)(unsafe.Add(a, uint32(cE)+3820)) = cD
	goto b1
b2:
	ha = -1
	goto b3
bQ:
	m.StepsLeft = b - 1
	ls = Fn6741(m, aA, fG)
	a = m.M
	b = m.StepsLeft
	fH = ls
	goto bR
bS:
	n = *(*int32)(unsafe.Add(a, uint32(c)+140))
	*(*int32)(unsafe.Add(a, uint32(n)+1100)) = 0
	cF = n + 1104
	lt = *(*int32)(unsafe.Add(a, uint32(n)+1104))
	if cF == lt {
		goto c9
	}
da:
	*(*int64)(unsafe.Add(a, uint32(n)+1120)) = -523986010112
	cH = n + 1128
	lu = *(*int32)(unsafe.Add(a, uint32(n)+1128))
	if cH == lu {
		goto db
	}
dc:
	*(*int32)(unsafe.Add(a, uint32(n)+1140)) = 0
	hb = *(*int64)(unsafe.Add(a, uint32(c)+176))
	if hb&-4294967296 == -489626271744 {
		goto dd
	}
	lv = *(*int32)(unsafe.Add(a, uint32(c)+140))
	m.StepsLeft = b - 1
	lw = Fn5996(m, lv, fG)
	a = m.M
	b = m.StepsLeft
	cJ = lw
de:
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = cJ
	aj = *(*int32)(unsafe.Add(a, uint32(c)+140))
	fK = aj + 24
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = fK
	fL = *(*int32)(unsafe.Add(a, uint32(aj)+24))
	*(*int32)(unsafe.Add(a, uint32(aj)+24)) = c + 192
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = fL
	if cJ != 0 {
		goto df
	}
	fV = fL
	fW = fK
dg:
	*(*int32)(unsafe.Add(a, uint32(fW))) = fV
	goto bT
c9:
	*(*int64)(unsafe.Add(a, uint32(n)+1120)) = -523986010112
	cG = *(*int32)(unsafe.Add(a, uint32(n)+112))
	*(*int32)(unsafe.Add(a, uint32(n)+1104)) = cG + 3936
	fI = *(*int32)(unsafe.Add(a, uint32(cG)+3940))
	*(*int32)(unsafe.Add(a, uint32(n)+1108)) = fI
	*(*int32)(unsafe.Add(a, uint32(fI))) = cF
	*(*int32)(unsafe.Add(a, uint32(cG)+3940)) = cF
	goto da
db:
	*(*int32)(unsafe.Add(a, uint32(n)+1140)) = 0
	cI = *(*int32)(unsafe.Add(a, uint32(n)+112))
	*(*int32)(unsafe.Add(a, uint32(n)+1128)) = cI + 3816
	fJ = *(*int32)(unsafe.Add(a, uint32(cI)+3820))
	*(*int32)(unsafe.Add(a, uint32(n)+1132)) = fJ
	*(*int32)(unsafe.Add(a, uint32(fJ))) = cH
	*(*int32)(unsafe.Add(a, uint32(cI)+3820)) = cH
	goto dc
dd:
	cJ = base.I32_wrap_i64(hb)
	goto de
df:
	lx = m.G0
	fM = 16
	C = lx - fM
	m.G0 = C
	cK = *(*int32)(unsafe.Add(a, uint32(c+200)))
	fN = *(*int32)(unsafe.Add(a, uint32(cK)))
	if fN&fM == 0 {
		goto dh
	}
	ak = cK
	cM = fN
di:
	fP = ak + 8
	fQ = cM & 64
	if cM&1024 != 0 {
		goto dj
	}
	lB = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if fQ != 0 {
		goto dk
	}
	cO = lB
dl:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = cO
	lC = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cO + lC<<1
	fS = C + 12
	m.StepsLeft = b - 1
	Fn6418(m, fS, aj, C+4)
	a = m.M
	b = m.StepsLeft
	fT = fS
dm:
	lD = *(*int32)(unsafe.Add(a, uint32(fT)))
	al = lD
dn:
	m.G0 = C + 16
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = al
	if al != 0 {
		goto do
	}
dp:
	fU = c + 152
	lL = *(*int32)(unsafe.Add(a, uint32(fU)))
	*(*int32)(unsafe.Add(a, uint32(fU))) = 0
	m.StepsLeft = b - 1
	Fn1062(m, lL)
	a = m.M
	b = m.StepsLeft
	lM = *(*int32)(unsafe.Add(a, uint32(c)+196))
	lN = *(*int32)(unsafe.Add(a, uint32(c)+192))
	fV = lM
	fW = lN
	goto dg
dh:
	fO = 0
	m.StepsLeft = b - 1
	cL = Fn5955(m, cK, aj)
	a = m.M
	b = m.StepsLeft
	if cL == fO {
		al = fO
		goto dn
	}
	ly = *(*int32)(unsafe.Add(a, uint32(cL)))
	ak = cL
	cM = ly
	goto di
dj:
	lz = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if fQ != 0 {
		goto dq
	}
	cN = lz
dr:
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = cN
	lA = *(*int32)(unsafe.Add(a, uint32(ak)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = cN + lA
	fR = C + 12
	m.StepsLeft = b - 1
	Fn6424(m, fR, aj, C+4)
	a = m.M
	b = m.StepsLeft
	fT = fR
	goto dm
dq:
	cN = fP
	goto dr
dk:
	cO = fP
	goto dl
do:
	lE = *(*int32)(unsafe.Add(a, uint32(l)+8))
	aB = int32(*(*int8)(unsafe.Add(a, uint32(l)+11)))
	lF = base.B2i32(aB < 0)
	if aB < 0 {
		goto ds
	}
	bn = 10
dt:
	lG = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if aB < 0 {
		goto du
	}
	W = aB
dv:
	m.StepsLeft = b - 1
	X = Fn1018(m, al)
	a = m.M
	b = m.StepsLeft
	if uint32(bn-W) < uint32(X) {
		goto dw
	}
	if X != 0 {
		goto dx
	}
x:
	goto dp
ds:
	bn = lE&2147483647 - 1
	goto dt
du:
	W = lG
	goto dv
dw:
	m.StepsLeft = b - 1
	Fn613(m, l, bn, X+W-bn, W, W, X, al)
	a = m.M
	b = m.StepsLeft
	goto x
dx:
	lH = *(*int32)(unsafe.Add(a, uint32(l)))
	if aB < 0 {
		goto dy
	}
	cP = l
dz:
	if X != 0 {
		goto dA
	}
dB:
	cQ = X + W
	lI = int32(*(*int8)(unsafe.Add(a, uint32(l)+11)))
	if lI < 0 {
		goto dC
	}
	lJ = cQ & 127
	*(*uint8)(unsafe.Add(a, uint32(l)+11)) = uint8(lJ)
dD:
	lK = 0
	*(*uint8)(unsafe.Add(a, uint32(cQ+cP))) = uint8(lK)
	goto x
dy:
	cP = lH
	goto dz
dA:
	base.MemoryCopy(m, cP+W, al, X)
	goto dB
dC:
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = cQ
	goto dD
bU:
	fX = lO
	goto bV
bW:
	lV = *(*int32)(unsafe.Add(a, uint32(l)))
	m.StepsLeft = b - 1
	Fn1062(m, lV)
	a = m.M
	b = m.StepsLeft
	goto bX
bM:
	*(*int64)(unsafe.Add(a, uint32(o)+1120)) = -523986010112
	cS = *(*int32)(unsafe.Add(a, uint32(o)+112))
	*(*int32)(unsafe.Add(a, uint32(o)+1104)) = cS + 3936
	fZ = *(*int32)(unsafe.Add(a, uint32(cS)+3940))
	*(*int32)(unsafe.Add(a, uint32(o)+1108)) = fZ
	*(*int32)(unsafe.Add(a, uint32(fZ))) = cR
	*(*int32)(unsafe.Add(a, uint32(cS)+3940)) = cR
	goto bN
bO:
	*(*int32)(unsafe.Add(a, uint32(o)+1140)) = 0
	cU = *(*int32)(unsafe.Add(a, uint32(o)+112))
	*(*int32)(unsafe.Add(a, uint32(o)+1128)) = cU + 3816
	f0 = *(*int32)(unsafe.Add(a, uint32(cU)+3820))
	*(*int32)(unsafe.Add(a, uint32(o)+1132)) = f0
	*(*int32)(unsafe.Add(a, uint32(f0))) = cT
	*(*int32)(unsafe.Add(a, uint32(cU)+3820)) = cT
	goto bP
bb:
	lY = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	f6 = lY
	goto bc
bd:
	lZ = *(*int32)(unsafe.Add(a, uint32(cW)+792))
	*(*int32)(unsafe.Add(a, uint32(cW)+792)) = lZ - 1
	goto be
Y:
	l3 = m.G0
	br = l3 - 16
	m.G0 = br
	*(*int32)(unsafe.Add(a, uint32(br)+4)) = 8530321
	*(*int32)(unsafe.Add(a, uint32(br))) = gb
	m.StepsLeft = b - 1
	Fn624(m, 8627643, br)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dE:
	Y = Y + 16
	goto Z
aa:
	l5 = *(*int32)(unsafe.Add(a, uint32(Y+8)))
	if l5 != bq {
		goto dE
	}
	aD = Y
	bs = Y
y:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aE = bs + 16
	if c1 == aE {
		l7 = *(*int32)(unsafe.Add(a, uint32(aC)+120))
		aF = aD
		c2 = l7
		goto ab
	}
	l6 = *(*int32)(unsafe.Add(a, uint32(bs+24)))
	if l6 == bq {
		bs = aE
		goto y
	}
	nh = *(*int64)(unsafe.Add(a, uint32(aE)+8))
	*(*int64)(unsafe.Add(a, uint32(aD)+8)) = nh
	ni = *(*int64)(unsafe.Add(a, uint32(aE)))
	*(*int64)(unsafe.Add(a, uint32(aD))) = ni
	aD = aD + 16
	bs = aE
	goto y
ac:
	gc = *(*int32)(unsafe.Add(a, uint32(c0)+4))
	gd = c2 - aF
	ge = aF + gd
	gf = gc - ge
	if gf != 0 {
		goto dF
	}
dG:
	*(*int32)(unsafe.Add(a, uint32(c0)+4)) = gc - gd
	goto ad
dF:
	base.MemoryCopy(m, aF, ge, gf)
	goto dG
dH:
	am = p + 240
	gA = 0
	m.StepsLeft = b - 1
	bt = Fn616(m, I, gA, 8539854)
	a = m.M
	b = m.StepsLeft
	mj = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	*(*int32)(unsafe.Add(a, uint32(am)+8)) = mj
	nj = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(am))) = nj
	*(*int64)(unsafe.Add(a, uint32(bt))) = 0
	*(*int32)(unsafe.Add(a, uint32(bt)+8)) = gA
	aH = p + 168
	m.StepsLeft = b - 1
	bu = Fn612(m, am, 8539784)
	a = m.M
	b = m.StepsLeft
	mk = *(*int32)(unsafe.Add(a, uint32(bu)+8))
	*(*int32)(unsafe.Add(a, uint32(aH)+8)) = mk
	nk = *(*int64)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(aH))) = nk
	*(*int64)(unsafe.Add(a, uint32(bu))) = 0
	*(*int32)(unsafe.Add(a, uint32(bu)+8)) = 0
	ml = int32(*(*int8)(unsafe.Add(a, uint32(am)+11)))
	if ml < 0 {
		goto dI
	}
dJ:
	mn = int32(*(*int8)(unsafe.Add(a, uint32(I)+11)))
	if mn < 0 {
		goto dK
	}
dL:
	c4 = p + 80
	m.StepsLeft = b - 1
	mp = Fn138(m, 25937020, aH, am, c4)
	a = m.M
	b = m.StepsLeft
	mq = int32(*(*int8)(unsafe.Add(a, uint32(aH)+11)))
	if mq < 0 {
		goto dM
	}
dN:
	ms = int32(*(*int8)(unsafe.Add(a, uint32(c4)+11)))
	if ms < 0 {
		goto dO
	}
dP:
	gB = D - -64
	m.StepsLeft = b - 1
	gC = Fn1044(m, gB)
	a = m.M
	b = m.StepsLeft
	if gC != 0 {
		goto dQ
	}
	mv = m.G1
	gD = mv + 52
	*(*int32)(unsafe.Add(a, uint32(p)+168)) = gD
	mw = *(*int32)(unsafe.Add(a, uint32(D)+104))
	gE = *(*int32)(unsafe.Add(a, uint32(D)+108))
	*(*int32)(unsafe.Add(a, uint32(p)+80)) = gD
	gF = D + 104
	ab = mw
dR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ab == gE {
		aJ = ab
		goto z
	}
	mx = *(*int32)(unsafe.Add(a, uint32(ab)))
	my = *(*int32)(unsafe.Add(a, uint32(p+80)))
	m.StepsLeft = b - 1
	mz = Fn174(m, mx, my)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(mz != 0) == 0 {
		goto dS
	}
	bw = ab
	c5 = ab
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = c5 + 4
	if aI == gE {
		aJ = bw
		goto z
	}
	mA = *(*int32)(unsafe.Add(a, uint32(aI)))
	mB = *(*int32)(unsafe.Add(a, uint32(p+80)))
	m.StepsLeft = b - 1
	mC = Fn174(m, mA, mB)
	a = m.M
	b = m.StepsLeft
	if mC != 0 {
		c5 = aI
		goto A
	}
	mD = *(*int32)(unsafe.Add(a, uint32(aI)))
	*(*int32)(unsafe.Add(a, uint32(bw))) = mD
	bw = bw + 4
	c5 = aI
	goto A
ag:
	m.StepsLeft = b - 1
	mb = Fn622(m, Z, base.I32_wrap_i64(ao))
	a = m.M
	b = m.StepsLeft
	gw = mb
	goto aj
ah:
	hc = 10000000000
	hd = base.I64_div_u_s(ao, hc)
	m.StepsLeft = b - 1
	mc = Fn622(m, Z, base.I32_wrap_i64(hd))
	a = m.M
	b = m.StepsLeft
	de = ao - hd*hc
	aa = mc
	goto ai
ak:
	if uint32(J) <= 10 {
		goto dT
	}
	gx = 2147483640
	gy = J & gx
	m.StepsLeft = b - 1
	gz = Fn909(m, gy+8)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(I)+8)) = gy - gx
	*(*int32)(unsafe.Add(a, uint32(I)+4)) = J
	*(*int32)(unsafe.Add(a, uint32(I))) = gz
	c3 = gz
dU:
	if J != 0 {
		goto dV
	}
dW:
	mi = 0
	*(*uint8)(unsafe.Add(a, uint32(c3+J))) = uint8(mi)
	m.G0 = Z + 32
	goto dH
dT:
	*(*uint8)(unsafe.Add(a, uint32(I)+11)) = uint8(J)
	c3 = I
	goto dU
dV:
	base.MemoryCopy(m, c3, Z, J)
	goto dW
dI:
	mm = *(*int32)(unsafe.Add(a, uint32(am)))
	m.StepsLeft = b - 1
	Fn1062(m, mm)
	a = m.M
	b = m.StepsLeft
	goto dJ
dK:
	mo = *(*int32)(unsafe.Add(a, uint32(I)))
	m.StepsLeft = b - 1
	Fn1062(m, mo)
	a = m.M
	b = m.StepsLeft
	goto dL
dM:
	mr = *(*int32)(unsafe.Add(a, uint32(aH)))
	m.StepsLeft = b - 1
	Fn1062(m, mr)
	a = m.M
	b = m.StepsLeft
	goto dN
dO:
	mt = *(*int32)(unsafe.Add(a, uint32(c4)))
	m.StepsLeft = b - 1
	Fn1062(m, mt)
	a = m.M
	b = m.StepsLeft
	goto dP
dQ:
	mu = m.G0
	bv = mu - 16
	m.G0 = bv
	*(*int32)(unsafe.Add(a, uint32(bv)+4)) = 8530321
	*(*int32)(unsafe.Add(a, uint32(bv))) = gC
	m.StepsLeft = b - 1
	Fn624(m, 8627643, bv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dS:
	ab = ab + 4
	goto dR
z:
	gG = *(*int32)(unsafe.Add(a, uint32(D)+108))
	if aJ != gG {
		goto dX
	}
dY:
	bx = D + 152
	gL = p + 168
	mE = m.G0
	E = mE - 32
	m.G0 = E
	by = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = by
	mF = *(*int32)(unsafe.Add(a, uint32(bx)+8))
	*(*int32)(unsafe.Add(a, uint32(E)+24)) = bx
	*(*int32)(unsafe.Add(a, uint32(E)+20)) = gL
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = E + 12
	if uint32(by) < uint32(mF) {
		goto dZ
	}
	gM = 16
	c6 = E + gM
	ac = *(*int32)(unsafe.Add(a, uint32(c6)+8))
	mH = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	mI = m.G0
	q = mI - gM
	m.G0 = q
	mJ = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mK = *(*int32)(unsafe.Add(a, uint32(ac)))
	gN = 2
	m.StepsLeft = b - 1
	c7 = Fn177(m, ac, (mJ-mK)>>(uint(gN)%32)+1)
	a = m.M
	b = m.StepsLeft
	mL = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	mM = *(*int32)(unsafe.Add(a, uint32(ac)))
	hg = 0
	*(*int64)(unsafe.Add(a, uint32(q)+8)) = hg
	*(*int64)(unsafe.Add(a, uint32(q))) = hg
	if c7 != 0 {
		goto d0
	}
	c8 = 0
d1:
	gP = 2
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = c8 + c7<<(uint(gP)%32)
	gQ = c8 + (mL-mM)>>(uint(gN)%32)<<(uint(gP)%32)
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = gQ
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = gQ
	gR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	mN = *(*int32)(unsafe.Add(a, uint32(mH)))
	*(*int32)(unsafe.Add(a, uint32(gR))) = mN
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = gR + 4
	m.StepsLeft = b - 1
	Fn158(m, ac, q)
	a = m.M
	b = m.StepsLeft
	mO = *(*int32)(unsafe.Add(a, uint32(ac)+4))
	gS = *(*int32)(unsafe.Add(a, uint32(q)+8))
	mP = *(*int32)(unsafe.Add(a, uint32(q)+4))
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = gS - (gS-mP)&-4
	mQ = *(*int32)(unsafe.Add(a, uint32(q)))
	m.StepsLeft = b - 1
	Fn1062(m, mQ)
	a = m.M
	b = m.StepsLeft
	m.G0 = q + 16
	mR = *(*int32)(unsafe.Add(a, uint32(c6)))
	*(*int32)(unsafe.Add(a, uint32(mR))) = mO
d2:
	mS = *(*int32)(unsafe.Add(a, uint32(E)+12))
	*(*int32)(unsafe.Add(a, uint32(bx)+4)) = mS
	m.G0 = E + 32
	mT = *(*int32)(unsafe.Add(a, uint32(p)+52))
	gT = mT + 24
	m.StepsLeft = b - 1
	mU = Fn127(m, D+128, gT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mV = Fn127(m, D+140, gT)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	mW = Fn1046(m, gB)
	a = m.M
	b = m.StepsLeft
	gU = 1
	mX = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(D)+92)), base.Ui32(gU)))
	gV = 0
	mY = 25945264
	mZ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, _consts[5])), base.Ui32(gU)))
	m0 = base.AtomicNotify(m, gV, mY, int32(2147483647))
	gW = p + 52
	aK = *(*int32)(unsafe.Add(a, uint32(gW)))
	*(*int32)(unsafe.Add(a, uint32(gW))) = gV
	if aK != 0 {
		goto d3
	}
d4:
	m.G0 = p + 256
	m.StepsLeft = b
	return 0
dX:
	gH = *(*int32)(unsafe.Add(a, uint32(gF)+4))
	gI = gG - aJ
	gJ = aJ + gI
	gK = gH - gJ
	if gK != 0 {
		goto d5
	}
d6:
	*(*int32)(unsafe.Add(a, uint32(gF)+4)) = gH - gI
	goto dY
d5:
	base.MemoryCopy(m, aJ, gJ, gK)
	goto d6
dZ:
	mG = *(*int32)(unsafe.Add(a, uint32(gL)))
	*(*int32)(unsafe.Add(a, uint32(by))) = mG
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = by + 4
	goto d2
d0:
	m.StepsLeft = b - 1
	gO = Fn178(m, c7)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q))) = gO
	c8 = gO
	goto d1
d3:
	if aK != 0 {
		goto d7
	}
B:
	m.StepsLeft = b - 1
	Fn1062(m, aK)
	a = m.M
	b = m.StepsLeft
	goto d4
d7:
	m.StepsLeft = b - 1
	m1 = Fn610(m, aK+12)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	m2 = Fn610(m, aK)
	a = m.M
	b = m.StepsLeft
	goto B
	goto B
}
func Fn1816(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var g, H, c, bC, fF, aA, cH, bD, fG, fH, cI, fI, fJ, bE, fK, v int32
	var fL, i, fM, fN, fO, fP, fQ, fR, fS, fT, cJ, fU, cK, fV, fW, fX int32
	var fY, fZ, f0, f1, f2, f3, f4, f5, f6, N, bF, aB, f7, cL, aS, aT int32
	var cM, bG, bH, f8, bI, f9, ga, gb, cN, cO, bJ, cP, cQ, bK, gc, aU int32
	var gd, ge, gf, bL, cR, gg, aC, aV, gh, gi, aj, ab, aD, cS, cT, bM int32
	var cU, cV, cW, cX, cY, gj, cZ, c0, gk, c1, gl, bN, bO, gm, gn, gp int32
	var aE, bP, c2, c3, gq, gr, gs, bQ, bR, gt, aW, gu, gv, y, c4, ak int32
	var gw, gx, gy, gz, c5, gA, gB, gC, gD, gE, gF, bS, c6, c7, c8, r int32
	var gG, gH, bT, gI, aX, gJ, gK, c9, da, aF, al, db, gL, gM, dc, gN int32
	var dd, O, gO, de, I, aG, df, dg, am, aY, gP, dh, gQ, di, gR, gS int32
	var dj, gT, dk, bU, bV, bW, dl, dm, dn, do, gU, bX, gV, dp, gW, gX int32
	var dq, bY, bZ, b0, dr, ds, dt, du, aZ, aH, a0, b1, gY, j, R, b2 int32
	var gZ, dv, g0, g1, dw, aI, g2, g3, dx, g4, dy, g5, g6, g7, dz, a1 int32
	var ac, C, g8, g9, ha, dA, b3, a2, dB, dC, dD, b4, b5, hb, dE, hc int32
	var hd, he, dF, dG, hf, hg, S, hh, hi, a3, hj, dH, D, a4, T, b6 int32
	var hk, dI, dJ, hl, dK, f, an, hm, hn, dL, ao, dM, b7, a5, dN, ho int32
	var dO, dP, E, aJ, dQ, hp, dR, hq, hr, hs, dS, ap, a6, ht, dT, aq int32
	var hu, a7, a8, hv, dU, P, hw, dV, aK, a9, ba, hx, dW, dX, dY, b8 int32
	var bb, b9, hy, dZ, ca, aL, bc, hz, bd, hA, d0, cb, U, cc, hB, d1 int32
	var cd, hC, d2, d3, k, w, hD, hE, hF, hG, hH, d4, V, be, hI, ce int32
	var e, d5, d6, hJ, hK, hL, hM, hN, hO, hP, d7, d8, hQ, hR, cf, cg int32
	var d9, hS, ea, x, s, t, bf, hT, ch, ar, hU, eb, bg, bh, hV, ci int32
	var ad, hW, ec, bi, hX, ed, cj, bj, hY, ck, aM, hZ, bk, h0, ee, cl int32
	var ef, as, at, z, h1, eg, au, h2, h3, h4, h5, eh, h6, h7, h8, h9 int32
	var ia, ib, ei, ej, ek, el, bl, ic, id, ie, ig, bm, A, ih, em, av int32
	var ii, ij, ik, il, en, im, in, io, ip, iq, ir, eo, ep, eq, er, bn int32
	var is, it, iu, iv, bo, cm, aN, iw, ix, iy, B, iz, es, aw, iA, iB int32
	var iC, iD, et, iE, eu, iF, iG, iH, iI, iJ, iK, ev, ew, ex, ey, ax int32
	var iL, iM, iN, iO, iP, iQ, bp, iR, ay, iS, ez, aO, iT, iU, eA, eB int32
	var iV, eC, eD, iW, iX, iY, cn, J, iZ, eE, eF, bq, i0, i1, i2, eG int32
	var i3, i4, i5, eH, i6, i7, i8, eI, co, cp, i9, ja, l, n, o, jb int32
	var jc, eJ, q, br, jd, eK, K, eL, eM, bs, je, jf, jg, eN, jh, ji int32
	var jj, jk, eO, jl, jm, jn, h, cq, jo, jp, eP, Q, ae, cr, jq, eQ int32
	var jr, js, eR, aP, jt, ju, eS, jv, eT, jw, jx, jy, eU, bt, af, F int32
	var jz, jA, jB, eV, cs, bu, eW, eX, eY, ct, cu, jC, eZ, jD, jE, jF int32
	var e0, e1, jG, jH, W, L, e2, e3, bv, jI, jJ, jK, e4, jL, jM, jN int32
	var jO, e5, jP, jQ, jR, d, az, cv, jS, e6, jT, jU, e7, jV, jW, e8 int32
	var jX, e9, jY, jZ, j0, fa, bw, ag, j1, j2, j3, fb, cw, bx, fc, fd int32
	var fe, cx, cy, j4, ff, j5, j6, j7, fg, fh, j8, fi, j9, X, fj, fk int32
	var by, ka, kb, kc, fl, kd, ke, kf, kg, fm, kh, ki, kj, fn, p, Y int32
	var cz, kk, fo, kl, km, fp, aQ, kn, ko, fq, kp, fr, kq, kr, ks, fs int32
	var bz, ah, G, kt, ku, kv, ft, cA, bA, fu, fv, fw, cB, cC, kw, fx int32
	var kx, ky, kz, fy, fz, kA, kB, Z, u, kC, kD, kE, kF, fA, fB, fC int32
	var cD, kG, kH int32
	var aR, cE, kI, aa, ai, bB, fD, cF, kJ, cG, fE int64
	_, _, _, _ = hC, h1, ih, iz
	g = 0
	H = m.G0
	c = H + -64
	m.G0 = c
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	fF = *(*int32)(unsafe.Add(a, uint32(bC)+24))
	*(*int32)(unsafe.Add(a, uint32(bC)+24)) = H + -12
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = g
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = bC + 24
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = fF
	aA = *(*int32)(unsafe.Add(a, uint32(l1)))
	cH = aA & 7
	if cH == 4 {
		goto ae
	}
	bE = *(*int32)(unsafe.Add(a, uint32(l0)))
	fK = *(*int32)(unsafe.Add(a, uint32(bE)+52))
	*(*int32)(unsafe.Add(a, uint32(bE)+52)) = H + -32
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bE + 52
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fK
	if cH == 0 {
		aR = base.I64_extend_i32_u(aA) | -489626271744
		goto y
	}
	if aA&1 == 0 {
		aR = -523986010112
		goto y
	}
	aR = base.I64_extend_i32_u(int32(uint32(aA)>>1)) | -541165879296
y:
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = aR
	if aR&-4294967296 == -489626271744 {
		goto af
	}
	v = *(*int32)(unsafe.Add(a, uint32(l0)))
	fL = m.G0
	i = fL - 16
	m.G0 = i
	cE = *(*int64)(unsafe.Add(a, uint32(H+-24)))
	if cE&-4294967296 == -498216206336 {
		goto ag
	}
	aa = cE
ah:
	ai = aa & -4294967296
	if ai != -541165879296 {
		goto ai
	}
	m.StepsLeft = b - 1
	fQ = Fn1778(m, v, base.I32_wrap_i64(aa), 0)
	a = m.M
	b = m.StepsLeft
	N = fQ
d:
	m.G0 = i + 16
	bF = N
aj:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bF
	if bF == 0 {
		goto s
	}
	aB = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aB&7 != 0 {
		goto z
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(aB)))
	if cL&64 != 0 {
		goto ak
	}
	aS = f7
al:
	aT = *(*int32)(unsafe.Add(a, uint32(aB)+4))
	if cL&1024 != 0 {
		goto am
	}
	m.StepsLeft = b - 1
	gg = Fn5130(m, aS, aT)
	a = m.M
	b = m.StepsLeft
	aC = gg
l:
	aV = aC
t:
	if aV != 0 {
		goto z
	}
	gh = *(*int32)(unsafe.Add(a, uint32(l0)))
	gi = *(*int32)(unsafe.Add(a, uint32(c)+60))
	m.StepsLeft = b - 1
	aj = Fn5450(m, gh, gi, 39)
	a = m.M
	b = m.StepsLeft
	if aj == 0 {
		goto s
	}
	ab = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aD = Fn1018(m, aj)
	a = m.M
	b = m.StepsLeft
	if uint32(aD) <= 2 {
		goto an
	}
	if uint32(aD) < 1073741823 {
		goto e
	}
	gj = *(*int32)(unsafe.Add(a, uint32(ab)+160))
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(ab)+160)) = gj + cZ
	c0 = 0
	m.StepsLeft = b - 1
	Fn1069(m, ab, 129, c0)
	a = m.M
	b = m.StepsLeft
	gk = *(*int32)(unsafe.Add(a, uint32(ab)+160))
	*(*int32)(unsafe.Add(a, uint32(ab)+160)) = gk - cZ
	bO = c0
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = bO
	m.StepsLeft = b - 1
	Fn1062(m, aj)
	a = m.M
	b = m.StepsLeft
	if bO == 0 {
		goto s
	}
z:
	gm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	gn = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(gm))) = gn
ap:
	gp = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	aE = Fn6046(m, gp, l2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aE
	bP = *(*int32)(unsafe.Add(a, uint32(l0)))
	c2 = *(*int32)(unsafe.Add(a, uint32(bP)+24))
	*(*int32)(unsafe.Add(a, uint32(bP)+24)) = H + -32
	c3 = bP + 24
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c3
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c2
	if aE == 0 {
		goto aq
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	if gq&16 == 0 {
		goto ar
	}
	bQ = aE
as:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = bQ
	bR = *(*int32)(unsafe.Add(a, uint32(l0)))
	gt = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	*(*int32)(unsafe.Add(a, uint32(bR)+24)) = H + -44
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = bR + 24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = gt
	aW = 0
	if bQ == aW {
		u = aW
		goto b
	}
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(gu))))
	if gv != 1 {
		r = g
		goto A
	}
	y = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	c4 = y + 4
	ak = *(*int32)(unsafe.Add(a, uint32(y)+16))
	gw = *(*int32)(unsafe.Add(a, uint32(y)+104))
	if gw == 1 {
		goto at
	}
	gD = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if uint32(gD-ak) <= 1 {
		goto au
	}
	bS = ak
av:
	c6 = bS + 2
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = c6
	if uint32(c6) < uint32(ak) {
		goto aw
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if c7 != 0 {
		goto ax
	}
	c8 = 2
ay:
	*(*int32)(unsafe.Add(a, uint32(ak<<1+c8))) = 2097196
	r = bS
A:
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	gH = 1
	*(*uint8)(unsafe.Add(a, uint32(gG))) = uint8(gH)
	if l3 == 3 {
		goto az
	}
	bT = *(*int32)(unsafe.Add(a, uint32(l0)))
	gI = *(*int32)(unsafe.Add(a, uint32(bT)+12))
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = H + -56
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = bT + 12
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gI
	aX = *(*int32)(unsafe.Add(a, uint32(l2)))
	gJ = *(*int32)(unsafe.Add(a, uint32(aX)))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)))
	c9 = *(*int32)(unsafe.Add(a, uint32(gK)))
	if base.B2i32(c9 != 25515568)&base.B2i32(c9 != 25515592) != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aX
	bB = *(*int64)(unsafe.Add(a, uint32(aX+16)))
	fD = bB & 7
	if l3|base.B2i32(fD != 4) == 0 {
		goto aA
	}
	if base.B2i32(l3 != 1)|base.B2i32(fD != 5) == 0 {
		goto aB
	}
	if l3 != 2 {
		goto f
	}
B:
	if bB&6144 != 0 {
		goto f
	}
	cF = *(*int64)(unsafe.Add(a, uint32(aX+40)))
	if base.B2i32(cF&-4294967296 == -523986010112)|base.B2i32(cF&4294967295 == 0) != 0 {
		goto f
	}
	da = *(*int32)(unsafe.Add(a, uint32(l0)))
	aF = base.I32_wrap_i64(cF)
	al = *(*int32)(unsafe.Add(a, uint32(c)+60))
	if aF == al {
		a0 = 1
		goto m
	}
	db = 0
	gL = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(al)+4))
	if gL != gM {
		a0 = db
		goto m
	}
	dc = *(*int32)(unsafe.Add(a, uint32(aF)))
	if dc&8 != 0 {
		goto aC
	}
aD:
	if dc&16 != 0 {
		O = aF
		goto C
	}
	m.StepsLeft = b - 1
	dd = Fn5955(m, aF, da)
	a = m.M
	b = m.StepsLeft
	if dd != 0 {
		O = dd
		goto C
	}
	b1 = 0
D:
	if b1 == 0 {
		cp = 0
		goto E
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+7)))
	if gY != 1 {
		goto f
	}
	j = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	R = *(*int32)(unsafe.Add(a, uint32(c)+28))
	b2 = j + 4
	gZ = *(*int32)(unsafe.Add(a, uint32(j)+104))
	if gZ != 1 {
		goto F
	}
	dv = *(*int32)(unsafe.Add(a, uint32(R)))
	if dv&1024 != 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	g6 = Fn5134(m, j)
	a = m.M
	b = m.StepsLeft
	if g6 != 0 {
		goto F
	}
	S = 0
g:
	cp = S
E:
	i9 = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ja = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(i9))) = ja
	u = cp
b:
	kC = *(*int32)(unsafe.Add(a, uint32(c)+20))
	kD = *(*int32)(unsafe.Add(a, uint32(c)+24))
	*(*int32)(unsafe.Add(a, uint32(kC))) = kD
	kE = *(*int32)(unsafe.Add(a, uint32(c)+32))
	kF = *(*int32)(unsafe.Add(a, uint32(c)+36))
	fA = u
	fB = kF
	fC = kE
aF:
	*(*int32)(unsafe.Add(a, uint32(fC))) = fB
	cD = fA
G:
	kG = *(*int32)(unsafe.Add(a, uint32(c)+52))
	kH = *(*int32)(unsafe.Add(a, uint32(c)+56))
	*(*int32)(unsafe.Add(a, uint32(kG))) = kH
	m.G0 = c - -64
	m.StepsLeft = b
	return cD
H:
	jd = *(*int32)(unsafe.Add(a, uint32(l1)))
	eK = jd & 7
	if eK == 4 {
		goto aG
	}
aH:
	h = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	cq = *(*int32)(unsafe.Add(a, uint32(c)+60))
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(cq))))
	if jo&16 != 0 {
		Q = cq
		goto I
	}
	jp = *(*int32)(unsafe.Add(a, uint32(h)))
	m.StepsLeft = b - 1
	eP = Fn5955(m, cq, jp)
	a = m.M
	b = m.StepsLeft
	if eP != 0 {
		Q = eP
		goto I
	}
	u = 0
	goto b
a:
	jb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	jc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(jb))) = jc
	eJ = l
	q = n
	br = o
	goto H
f:
	a3 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hj = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	dH = *(*int32)(unsafe.Add(a, uint32(a3)))
	if dH&64 != 0 {
		goto aI
	}
	D = hj
aJ:
	a4 = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	if dH&1024 != 0 {
		goto aK
	}
	U = 0
	if a4 == U {
		l = U
		n = r
		o = g
		goto a
	}
	cc = D + a4<<1
	hB = int32(*(*uint16)(unsafe.Add(a, uint32(D))))
	if hB != 40 {
		goto aL
	}
	d1 = cc - 2
	cd = int32(*(*uint16)(unsafe.Add(a, uint32(d1))))
	hC = base.B2i32(cd == 41)
	if cd == 41 {
		goto aM
	}
	d2 = cc
aN:
	if cd == 41 {
		goto aO
	}
	d3 = 0
aP:
	k = d2
	w = D + d3
aQ:
	if uint32(k-w) < 10 {
		V = w
		goto k
	}
	hD = int32(*(*uint16)(unsafe.Add(a, uint32(w))))
	if hD != 97 {
		V = w
		goto k
	}
	hE = int32(*(*uint16)(unsafe.Add(a, uint32(w)+2)))
	if hE != 115 {
		V = w
		goto k
	}
	hF = int32(*(*uint16)(unsafe.Add(a, uint32(w)+4)))
	if hF != 121 {
		V = w
		goto k
	}
	hG = int32(*(*uint16)(unsafe.Add(a, uint32(w)+6)))
	if hG != 110 {
		V = w
		goto k
	}
	hH = int32(*(*uint16)(unsafe.Add(a, uint32(w)+8)))
	if hH == 99 {
		goto aR
	}
	d4 = 0
aS:
	V = w + d4
k:
	if uint32(k) <= uint32(V) {
		e = V
		goto J
	}
	be = V
aT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hI = int32(*(*uint16)(unsafe.Add(a, uint32(be))))
	if hI != 32 {
		e = be
		goto J
	}
	ce = be + 2
	if uint32(ce) < uint32(k) {
		be = ce
		goto aT
	}
	e = ce
J:
	d5 = k - e
	if 16 <= uint32(d5) {
		goto aU
	}
	if uint32(d5) < 6 {
		x = e
		s = r
		t = g
		goto c
	}
	hP = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	d7 = hP
aV:
	d8 = d7&65535 - 103
	if d8 != 0 {
		goto aW
	}
	hQ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if hQ == 101 {
		goto K
	}
	x = e
	s = r
	t = g
c:
	if uint32(k) <= uint32(x) {
		ar = x
		goto L
	}
	bf = x
aX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hT = int32(*(*uint16)(unsafe.Add(a, uint32(bf))))
	if hT != 32 {
		ar = bf
		goto L
	}
	ch = bf + 2
	if uint32(ch) < uint32(k) {
		bf = ch
		goto aX
	}
	ar = ch
L:
	if 2 <= uint32(k-ar) {
		goto aY
	}
	bg = ar
aZ:
	if uint32(k) <= uint32(bg) {
		ad = bg
		goto M
	}
	bh = bg
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hV = int32(*(*uint16)(unsafe.Add(a, uint32(bh))))
	if hV != 32 {
		ad = bh
		goto M
	}
	ci = bh + 2
	if uint32(ci) < uint32(k) {
		bh = ci
		goto a0
	}
	ad = ci
M:
	if uint32(k-ad) < 2 {
		goto N
	}
	hW = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if hW != 91 {
		goto N
	}
	ec = ad + 2
	if uint32(k) <= uint32(ec) {
		l = U
		n = s
		o = t
		goto a
	}
	bi = ec
a1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = int32(*(*uint16)(unsafe.Add(a, uint32(bi))))
	if hX != 93 {
		goto a2
	}
	cj = bi + 2
	if uint32(k) <= uint32(cj) {
		aM = cj
		goto O
	}
	bj = cj
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hY = int32(*(*uint16)(unsafe.Add(a, uint32(bj))))
	if hY != 32 {
		aM = bj
		goto O
	}
	ck = bj + 2
	if uint32(ck) < uint32(k) {
		bj = ck
		goto a3
	}
	aM = ck
O:
	if uint32(k) <= uint32(aM) {
		l = U
		n = s
		o = t
		goto a
	}
	hZ = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	if hZ != 40 {
		l = U
		n = s
		o = t
		goto a
	}
	cl = aM
a4:
	ef = 1
	as = int32(uint32(cl-D) >> (uint(ef) % 32))
	at = int32(uint32(k-cl) >> (uint(ef) % 32))
a5:
	switch l3 - 1 {
	case 0:
		goto a6
	case 1:
		goto a7
	default:
	}
	z = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	h1 = 8628273
	eg = z + 4
	au = *(*int32)(unsafe.Add(a, uint32(z)+16))
	h2 = *(*int32)(unsafe.Add(a, uint32(z)+104))
	if h2 == 1 {
		goto a8
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if uint32(h9-au) <= 3 {
		goto a9
	}
	ei = au
ba:
	ej = ei + 4
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = ej
	if uint32(au) <= uint32(ej) {
		goto bb
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
aw:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
s:
	hh = *(*int32)(unsafe.Add(a, uint32(c)+32))
	hi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(hh))) = hi
	cD = 0
	goto G
ae:
	bD = *(*int32)(unsafe.Add(a, uint32(l0)))
	fG = *(*int32)(unsafe.Add(a, uint32(bD)+52))
	*(*int32)(unsafe.Add(a, uint32(bD)+52)) = H + -32
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = bD + 52
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = fG
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = base.I64_extend_i32_u(aA&-8) | -485331304448
	fH = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	cI = Fn6046(m, fH, H+-24)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = cI
	fI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+36))
	*(*int32)(unsafe.Add(a, uint32(fI))) = fJ
	if cI != 0 {
		goto ap
	}
	cD = g
	goto G
af:
	bF = base.I32_wrap_i64(aR)
	goto aj
bc:
	f4 = *(*int32)(unsafe.Add(a, uint32(v)+112))
	f5 = *(*int32)(unsafe.Add(a, uint32(f4)+uint32(_consts[4])))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+1300))
	N = f6
	goto d
bd:
	f2 = *(*int32)(unsafe.Add(a, uint32(i)))
	f3 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(f2))) = f3
	N = 0
	goto d
ag:
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 52
	fM = *(*int32)(unsafe.Add(a, uint32(v)+52))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = fM
	m.StepsLeft = b - 1
	fN = Fn6869(m, v, 3, i+8)
	a = m.M
	b = m.StepsLeft
	if fN == 0 {
		goto bd
	}
	kI = *(*int64)(unsafe.Add(a, uint32(i)+8))
	fO = *(*int32)(unsafe.Add(a, uint32(i)))
	fP = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fP
	aa = kI
	goto ah
be:
	if uint64(aa) <= 18446743528248705023 {
		goto bf
	}
	if ai <= -493921239041 {
		goto bg
	}
	if ai != -493921239040 {
		goto bh
	}
	*(*uint32)(unsafe.Add(a, uint32(i)+8)) = uint32(aa)
	*(*int32)(unsafe.Add(a, uint32(i))) = v + 32
	fV = *(*int32)(unsafe.Add(a, uint32(v)+32))
	*(*int32)(unsafe.Add(a, uint32(v)+32)) = i
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = fV
	m.StepsLeft = b - 1
	fW = Fn5390(m, v, i+8, 10)
	a = m.M
	b = m.StepsLeft
	fX = *(*int32)(unsafe.Add(a, uint32(i)))
	fY = *(*int32)(unsafe.Add(a, uint32(i)+4))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fY
	N = fW
	goto d
ai:
	if ai != -489626271744 {
		goto be
	}
	N = base.I32_wrap_i64(aa)
	goto d
bf:
	m.StepsLeft = b - 1
	fR = Fn1790(m, v, base.F64_reinterpret_i64(aa), 10)
	a = m.M
	b = m.StepsLeft
	N = fR
	goto d
P:
	fZ = *(*int32)(unsafe.Add(a, uint32(v)+112))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)+uint32(_consts[4])))
	f1 = *(*int32)(unsafe.Add(a, uint32(f0)+2112))
	N = f1
	goto d
bg:
	if ai == -532575944704 {
		goto bc
	}
	if ai != -515396075520 {
		goto P
	}
	fS = *(*int32)(unsafe.Add(a, uint32(v)+112))
	fT = *(*int32)(unsafe.Add(a, uint32(fS)+uint32(_consts[4])))
	if base.I32_wrap_i64(aa) != 0 {
		goto bi
	}
	cJ = 544
bj:
	fU = *(*int32)(unsafe.Add(a, uint32(fT+cJ)))
	N = fU
	goto d
bi:
	cJ = 1876
	goto bj
bh:
	if ai != -485331304448 {
		goto P
	}
	cK = 0
	m.StepsLeft = b - 1
	Fn1069(m, v, 634, cK)
	a = m.M
	b = m.StepsLeft
	N = cK
	goto d
ak:
	aS = aB + 8
	goto al
am:
	if aT == 0 {
		goto bk
	}
	cM = int32(*(*int8)(unsafe.Add(a, uint32(aS))))
	bG = cM & 255
	bH = 0
	if bH <= cM {
		goto bl
	}
	bI = 6
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bG)>>(uint(bI)%32)))+uint32(_consts[7]))))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(bG&63|f9<<(uint(bI)%32))+uint32(_consts[8]))))
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(ga*bI)+uint32(_consts[9]))))
	if gb&2 == 0 {
		aC = bH
		goto l
	}
bm:
	cN = 1
	if aT == cN {
		aC = cN
		goto l
	}
	cO = 1
	bJ = aS + cO
	cP = aT - cO
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = int32(*(*int8)(unsafe.Add(a, uint32(bJ))))
	bK = cQ & 255
	if 0 <= cQ {
		goto bo
	}
	aU = 6
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(int32(uint32(bK)>>(uint(aU)%32)))+uint32(_consts[7]))))
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(bK&63|gd<<(uint(aU)%32))+uint32(_consts[8]))))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge*aU)+uint32(_consts[9]))))
	if gf&aU != 0 {
		goto Q
	}
	aV = 0
	goto t
bk:
	aV = 0
	goto t
bl:
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+uint32(_consts[10]))))
	if f8 != 0 {
		goto bm
	}
	aC = bH
	goto l
bp:
	aC = bL
	goto l
Q:
	bL = 1
	cR = cP - bL
	if cR != 0 {
		bJ = bJ + bL
		cP = cR
		goto bn
	}
	goto bp
bo:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(bK)+uint32(_consts[11]))))
	if gc != 0 {
		goto Q
	}
	aV = 0
	goto t
u:
	bO = bN
	goto ao
e:
	m.StepsLeft = b - 1
	gl = Fn5977(m, ab, aj, aD, 0)
	a = m.M
	b = m.StepsLeft
	bN = gl
	goto u
bq:
	c1 = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[12])))
	if c1 != 0 {
		bN = c1
		goto u
	}
	goto e
an:
	cS = *(*int32)(unsafe.Add(a, uint32(ab)+112))
	if aD == 0 {
		goto bq
	}
	cT = *(*int32)(unsafe.Add(a, uint32(cS)+uint32(_consts[13])))
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(aj))))
	if aD == 1 {
		goto br
	}
	if base.I32_extend8_s(bM) < 0 {
		goto e
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(bM)+uint32(_consts[14]))))
	if cU == 255 {
		goto e
	}
	cV = int32(*(*int8)(unsafe.Add(a, uint32(aj)+1)))
	if cV < 0 {
		goto e
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(cV)+uint32(_consts[14]))))
	if cW == 255 {
		goto e
	}
	cX = cT + cU<<8 + cW<<2
bs:
	cY = *(*int32)(unsafe.Add(a, uint32(cX)))
	if cY == 0 {
		goto e
	}
	bN = cY
	goto u
br:
	cX = cT + bM<<2 + 16384
	goto bs
aq:
	fA = 0
	fB = c2
	fC = c3
	goto aF
ar:
	gr = *(*int32)(unsafe.Add(a, uint32(l0)))
	m.StepsLeft = b - 1
	gs = Fn5955(m, aE, gr)
	a = m.M
	b = m.StepsLeft
	bQ = gs
	goto as
at:
	gx = *(*int32)(unsafe.Add(a, uint32(y)+20))
	if uint32(gx) < uint32(ak+2) {
		goto bt
	}
	c5 = ak
bu:
	gA = *(*int32)(unsafe.Add(a, uint32(y)+12))
	gB = 8236
	*(*uint16)(unsafe.Add(a, uint32(c5+gA))) = uint16(gB)
	gC = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = gC + 2
	r = g
	goto A
bt:
	m.StepsLeft = b - 1
	gy = Fn1105(m, c4, 2)
	a = m.M
	b = m.StepsLeft
	if gy == 0 {
		u = aW
		goto b
	}
	gz = *(*int32)(unsafe.Add(a, uint32(y)+16))
	c5 = gz
	goto bu
au:
	m.StepsLeft = b - 1
	gE = Fn1106(m, c4, 2)
	a = m.M
	b = m.StepsLeft
	if gE == 0 {
		u = aW
		goto b
	}
	gF = *(*int32)(unsafe.Add(a, uint32(y)+16))
	bS = gF
	goto av
ax:
	c8 = c7
	goto ay
az:
	eJ = 0
	q = r
	br = g
	goto H
aA:
	if base.B2i32(bB&1024 == 0) == 0 {
		goto f
	}
	goto B
aB:
	if bB&1024 == 0 {
		goto B
	}
	goto f
m:
	*(*uint8)(unsafe.Add(a, uint32(H+-57))) = uint8(a0)
	b1 = 1
	goto D
aC:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if gN&8 != 0 {
		a0 = db
		goto m
	}
	goto aD
C:
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	if gO&16 != 0 {
		I = al
		goto R
	}
	m.StepsLeft = b - 1
	de = Fn5955(m, al, da)
	a = m.M
	b = m.StepsLeft
	if de != 0 {
		I = de
		goto R
	}
	b1 = 0
	goto D
R:
	aG = *(*int32)(unsafe.Add(a, uint32(I)))
	df = 1024
	dg = aG & df
	am = *(*int32)(unsafe.Add(a, uint32(O)+4))
	aY = *(*int32)(unsafe.Add(a, uint32(O)))
	if aY&df == 0 {
		goto bv
	}
	gU = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if aY&64 != 0 {
		goto bw
	}
	bX = gU
bx:
	if dg != 0 {
		goto by
	}
	if am == 0 {
		goto bz
	}
	gX = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if aG&64 != 0 {
		goto bA
	}
	dq = gX
bB:
	bY = dq
	bZ = am - 1
	b0 = bX
bC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dr = int32(*(*uint16)(unsafe.Add(a, uint32(bY))))
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	dt = base.B2i32(dr == ds)
	if dr != ds {
		aZ = dt
		goto v
	}
	du = 1
	if bZ != 0 {
		bY = bY + 2
		bZ = bZ - du
		b0 = b0 + du
		goto bC
	}
	aZ = dt
v:
	aH = aZ
n:
	a0 = aH
	goto m
bv:
	if dg == 0 {
		goto bD
	}
	if am == 0 {
		goto bE
	}
	gS = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if aG&64 != 0 {
		goto bF
	}
	dj = gS
bG:
	gT = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if aY&64 != 0 {
		goto bH
	}
	dk = gT
bI:
	bU = dk
	bV = am - 1
	bW = dj
bJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dl = int32(*(*uint16)(unsafe.Add(a, uint32(bU))))
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(bW))))
	dn = base.B2i32(dl == dm)
	if dl != dm {
		aZ = dn
		goto v
	}
	do = 1
	if bV != 0 {
		bU = bU + 2
		bV = bV - do
		bW = bW + do
		goto bJ
	}
	aZ = dn
	goto v
bD:
	gP = *(*int32)(unsafe.Add(a, uint32(O)+8))
	if aY&64 != 0 {
		goto bK
	}
	dh = gP
bL:
	gQ = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if aG&64 != 0 {
		goto bM
	}
	di = gQ
bN:
	m.StepsLeft = b - 1
	gR = Fn1011(m, dh, di, am<<1)
	a = m.M
	b = m.StepsLeft
	aH = base.B2i32(gR == 0)
	goto n
bK:
	dh = O + 8
	goto bL
bM:
	di = I + 8
	goto bN
bE:
	aH = 1
	goto n
bF:
	dj = I + 8
	goto bG
bH:
	dk = O + 8
	goto bI
bw:
	bX = O + 8
	goto bx
by:
	gV = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if aG&64 != 0 {
		goto bO
	}
	dp = gV
bP:
	m.StepsLeft = b - 1
	gW = Fn1011(m, bX, dp, am)
	a = m.M
	b = m.StepsLeft
	aH = base.B2i32(gW == 0)
	goto n
bO:
	dp = I + 8
	goto bP
bz:
	aH = 1
	goto n
bA:
	dq = I + 8
	goto bB
F:
	g7 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	dz = *(*int32)(unsafe.Add(a, uint32(R)))
	if dz&64 != 0 {
		goto bQ
	}
	a1 = g7
bR:
	ac = *(*int32)(unsafe.Add(a, uint32(j)+16))
	C = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if dz&1024 != 0 {
		goto bS
	}
	hc = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(hc) < uint32(C+ac) {
		goto bT
	}
	dF = ac
bU:
	dG = C << 1
	if dG != 0 {
		goto bV
	}
bW:
	hg = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = hg + C
bX:
	S = 1
	goto g
aE:
	g0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	g1 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	dw = *(*int32)(unsafe.Add(a, uint32(j)+16))
	aI = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if uint32(g1) < uint32(dw+aI) {
		goto bY
	}
	dx = dw
bZ:
	if aI != 0 {
		goto b0
	}
b1:
	g5 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = g5 + aI
	S = 1
	goto g
bY:
	m.StepsLeft = b - 1
	g2 = Fn1105(m, b2, aI)
	a = m.M
	b = m.StepsLeft
	if g2 != 0 {
		g3 = *(*int32)(unsafe.Add(a, uint32(j)+16))
		dx = g3
		goto bZ
	}
	S = 0
	goto g
b0:
	g4 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dv&64 != 0 {
		goto b2
	}
	dy = g0
b3:
	base.MemoryCopy(m, g4+dx, dy, aI)
	goto b1
b2:
	dy = R + 8
	goto b3
bQ:
	a1 = R + 8
	goto bR
b4:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
bS:
	g8 = *(*int32)(unsafe.Add(a, uint32(j)+20))
	if uint32(g8-ac) < uint32(C) {
		goto b5
	}
	dA = ac
b6:
	b3 = dA + C
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = b3
	if uint32(b3) < uint32(ac) {
		goto b4
	}
	if a1 != 0 {
		goto b7
	}
	a2 = 1
b8:
	dB = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if dB != 0 {
		goto b9
	}
	dC = 2
ca:
	dD = ac<<1 + dC
	if uint32(C) <= 15 {
		goto cb
	}
	m.StepsLeft = b - 1
	Fn315(m, a2, C, dD, b3-ac)
	a = m.M
	b = m.StepsLeft
	S = 1
	goto g
b5:
	m.StepsLeft = b - 1
	g9 = Fn1106(m, b2, C)
	a = m.M
	b = m.StepsLeft
	if g9 != 0 {
		ha = *(*int32)(unsafe.Add(a, uint32(j)+16))
		dA = ha
		goto b6
	}
	S = 0
	goto g
b7:
	a2 = a1
	goto b8
b9:
	dC = dB
	goto ca
cb:
	if C == 0 {
		goto cc
	}
	b4 = dD
	b5 = a2
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(b5))))
	*(*uint16)(unsafe.Add(a, uint32(b4))) = uint16(hb)
	dE = b5 + 1
	if uint32(dE) < uint32(a2+C) {
		b4 = b4 + 2
		b5 = dE
		goto cd
	}
	goto bX
cc:
	S = 1
	goto g
bT:
	m.StepsLeft = b - 1
	hd = Fn1106(m, b2, C)
	a = m.M
	b = m.StepsLeft
	if hd != 0 {
		he = *(*int32)(unsafe.Add(a, uint32(j)+16))
		dF = he
		goto bU
	}
	S = 0
	goto g
bV:
	hf = *(*int32)(unsafe.Add(a, uint32(j)+12))
	base.MemoryCopy(m, hf+dF<<1, a1, dG)
	goto bW
aI:
	D = a3 + 8
	goto aJ
aK:
	T = 0
	if a4 == T {
		l = T
		n = r
		o = g
		goto a
	}
	b6 = D + a4
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	if hk != 40 {
		goto ce
	}
	dI = b6 - 1
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI))))
	hl = base.B2i32(dJ == 41)
	if dJ == 41 {
		goto cf
	}
	dK = b6
cg:
	f = dK
	an = D + hl
ch:
	if 5 <= uint32(f-an) {
		goto ci
	}
	ao = an
cj:
	if uint32(f) <= uint32(ao) {
		E = ao
		aJ = r
		goto S
	}
	dM = f - ao
	b7 = ao + dM
	a5 = ao
	dN = dM
ck:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if ho != 32 {
		E = a5
		aJ = b7
		goto S
	}
	dO = 1
	dP = dN - dO
	if dP != 0 {
		a5 = a5 + dO
		dN = dP
		goto ck
	}
	E = b7
	aJ = b7
S:
	dQ = f - E
	if 8 <= uint32(dQ) {
		goto cl
	}
	if uint32(dQ) < 3 {
		ap = E
		goto w
	}
cm:
	hp = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	dR = E + 2
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if hp^25959|(hq^116) == 0 {
		goto cn
	}
	hr = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(dR))))
	if hr^25971|(hs^116) != 0 {
		goto co
	}
	dS = 3
cp:
	ap = E + dS
w:
	if uint32(f) <= uint32(ap) {
		aq = ap
		goto T
	}
	a6 = ap
cq:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if ht != 32 {
		aq = a6
		goto T
	}
	dT = a6 + 1
	if dT != f {
		a6 = dT
		goto cq
	}
	aq = f
T:
	if aq != f {
		goto cr
	}
	a7 = aq
cs:
	if uint32(f) <= uint32(a7) {
		P = a7
		goto U
	}
	a8 = a7
ct:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(a8))))
	if hv != 32 {
		P = a8
		goto U
	}
	dU = a8 + 1
	if dU != f {
		a8 = dU
		goto ct
	}
	P = f
U:
	if P == f {
		goto V
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(P))))
	if hw != 91 {
		goto V
	}
	dV = P + 1
	if uint32(f) <= uint32(dV) {
		l = T
		n = aJ
		o = g
		goto a
	}
	aK = f - P
	a9 = dV
	ba = aK - 2
cu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if hx != 93 {
		goto cv
	}
	b8 = a9 + 1
	if uint32(f) <= uint32(b8) {
		aL = b8
		bc = ba
		goto W
	}
	bb = b8
	b9 = ba
cw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if hy != 32 {
		aL = bb
		bc = b9
		goto W
	}
	dZ = 1
	ca = b9 - dZ
	if ca != 0 {
		bb = bb + dZ
		b9 = ca
		goto cw
	}
	aL = P + aK
	bc = ca
W:
	if uint32(f) <= uint32(aL) {
		l = T
		n = bc
		o = aK
		goto a
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(aL))))
	if hz == 40 {
		cb = aL
		goto X
	}
	l = T
	n = bc
	o = aK
	goto a
ce:
	f = b6
	an = D
	goto ch
cf:
	dK = dI
	goto cg
ci:
	hm = *(*int32)(unsafe.Add(a, uint32(an)))
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(an+4))))
	if hm^1853453153|(hn^99) != 0 {
		goto cx
	}
	dL = 5
cy:
	ao = an + dL
	goto cj
cx:
	dL = 0
	goto cy
cl:
	kJ = *(*int64)(unsafe.Add(a, uint32(E)))
	if kJ != 7957695015192261990 {
		goto cm
	}
	ap = E + 8
	goto w
cn:
	ap = E + 3
	goto w
co:
	dS = 0
	goto cp
cr:
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(aq))))
	a7 = aq + base.B2i32(hu == 42)
	goto cs
X:
	as = cb - D
	at = f - cb
	goto a5
V:
	if uint32(f) <= uint32(P) {
		l = T
		n = aJ
		o = g
		goto a
	}
	bd = P
cz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(bd))))
	if hA != 40 {
		goto cA
	}
	cb = bd
	goto X
cv:
	dW = 1
	dX = ba - dW
	dY = a9 + dW
	if f != dY {
		a9 = dY
		ba = dX
		goto cu
	}
	l = T
	n = dX
	o = aK
	goto a
cA:
	d0 = bd + 1
	if f != d0 {
		bd = d0
		goto cz
	}
	l = T
	n = aJ
	o = g
	goto a
aL:
	k = cc
	w = D
	goto aQ
aM:
	d2 = d1
	goto aN
aO:
	d3 = 2
	goto aP
aR:
	d4 = 10
	goto aS
Y:
	hS = int32(*(*uint16)(unsafe.Add(a, uint32(e+cg))))
	if hS == cf {
		goto cB
	}
	ea = 0
cC:
	x = e + ea
	s = cf
	t = cg
	goto c
aU:
	d6 = int32(*(*uint16)(unsafe.Add(a, uint32(e))))
	if d6 != 102 {
		d7 = d6
		goto aV
	}
	hJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if hJ != 117 {
		x = e
		s = r
		t = g
		goto c
	}
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	if hK != 110 {
		x = e
		s = r
		t = g
		goto c
	}
	hL = int32(*(*uint16)(unsafe.Add(a, uint32(e)+6)))
	if hL != 99 {
		x = e
		s = r
		t = g
		goto c
	}
	hM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+8)))
	if hM != 116 {
		x = e
		s = r
		t = g
		goto c
	}
	hN = int32(*(*uint16)(unsafe.Add(a, uint32(e)+10)))
	if hN != 105 {
		x = e
		s = r
		t = g
		goto c
	}
	hO = int32(*(*uint16)(unsafe.Add(a, uint32(e)+12)))
	if hO != 111 {
		x = e
		s = r
		t = g
		goto c
	}
	cf = 110
	cg = 14
	d9 = 16
	goto Y
K:
	cf = 116
	cg = 4
	d9 = 6
	goto Y
cD:
	hR = int32(*(*uint16)(unsafe.Add(a, uint32(e)+2)))
	if hR != 101 {
		x = e
		s = r
		t = g
		goto c
	}
	goto K
aW:
	if d8 == 12 {
		goto cD
	}
	x = e
	s = r
	t = g
	goto c
cB:
	ea = d9
	goto cC
aY:
	hU = int32(*(*uint16)(unsafe.Add(a, uint32(ar))))
	if hU == 42 {
		goto cE
	}
	eb = 0
cF:
	bg = ar + eb
	goto aZ
cE:
	eb = 2
	goto cF
N:
	if uint32(k) <= uint32(ad) {
		l = U
		n = s
		o = t
		goto a
	}
	bk = ad
cG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h0 = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if h0 == 40 {
		cl = bk
		goto a4
	}
	ee = bk + 2
	if uint32(ee) < uint32(k) {
		bk = ee
		goto cG
	}
	l = U
	n = s
	o = t
	goto a
a2:
	ed = bi + 2
	if uint32(ed) < uint32(k) {
		bi = ed
		goto a1
	}
	l = U
	n = s
	o = t
	goto a
o:
	cp = 0
	goto E
a7:
	cm = 1
	aN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aN == 0 {
		l = cm
		n = at
		o = as
		goto a
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(aN+16))))
	if iw&32 == 0 {
		ay = aN
		goto x
	}
	ix = *(*int32)(unsafe.Add(a, uint32(aN+32)))
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(ix)+41)))
	if iy&64 == 0 {
		ay = aN
		goto x
	}
	B = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	iz = 8628700
	es = B + 4
	aw = *(*int32)(unsafe.Add(a, uint32(B)+16))
	iA = *(*int32)(unsafe.Add(a, uint32(B)+104))
	if iA == 1 {
		goto cH
	}
	iI = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if uint32(iI-aw) <= 5 {
		goto cI
	}
	ev = aw
cJ:
	ew = ev + 6
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = ew
	if uint32(aw) <= uint32(ew) {
		goto cK
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
a6:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ih = 8628268
	em = A + 4
	av = *(*int32)(unsafe.Add(a, uint32(A)+16))
	ii = *(*int32)(unsafe.Add(a, uint32(A)+104))
	if ii == 1 {
		goto cL
	}
	ip = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if uint32(ip-av) <= 3 {
		goto cM
	}
	eo = av
cN:
	ep = eo + 4
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = ep
	if uint32(av) <= uint32(ep) {
		goto cO
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
p:
	if bm == 0 {
		goto o
	}
	l = 1
	n = at
	o = as
	goto a
a8:
	h3 = *(*int32)(unsafe.Add(a, uint32(z)+20))
	if uint32(h3) < uint32(au+4) {
		goto cP
	}
	eh = au
cQ:
	h6 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	h7 = *(*int32)(unsafe.Add(a, _consts[15]))
	*(*int32)(unsafe.Add(a, uint32(eh+h6))) = h7
	h8 = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = h8 + 4
	bm = 1
	goto p
cP:
	m.StepsLeft = b - 1
	h4 = Fn1105(m, eg, 4)
	a = m.M
	b = m.StepsLeft
	if h4 != 0 {
		h5 = *(*int32)(unsafe.Add(a, uint32(z)+16))
		eh = h5
		goto cQ
	}
	bm = 0
	goto p
a9:
	m.StepsLeft = b - 1
	ia = Fn1106(m, eg, 4)
	a = m.M
	b = m.StepsLeft
	if ia != 0 {
		ib = *(*int32)(unsafe.Add(a, uint32(z)+16))
		ei = ib
		goto ba
	}
	bm = 0
	goto p
bb:
	ek = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ek != 0 {
		goto cR
	}
	el = 2
cS:
	bl = au<<1 + el
	ic = int32(*(*uint8)(unsafe.Add(a, _consts[15])))
	*(*uint16)(unsafe.Add(a, uint32(bl))) = uint16(ic)
	id = int32(*(*uint8)(unsafe.Add(a, _consts[16])))
	*(*uint16)(unsafe.Add(a, uint32(bl)+2)) = uint16(id)
	ie = int32(*(*uint8)(unsafe.Add(a, _consts[17])))
	*(*uint16)(unsafe.Add(a, uint32(bl)+4)) = uint16(ie)
	ig = int32(*(*uint8)(unsafe.Add(a, _consts[18])))
	*(*uint16)(unsafe.Add(a, uint32(bl)+6)) = uint16(ig)
	bm = 1
	goto p
cR:
	el = ek
	goto cS
q:
	if bo == 0 {
		goto o
	}
	l = 1
	n = at
	o = as
	goto a
cL:
	ij = *(*int32)(unsafe.Add(a, uint32(A)+20))
	if uint32(ij) < uint32(av+4) {
		goto cT
	}
	en = av
cU:
	im = *(*int32)(unsafe.Add(a, uint32(A)+12))
	in = *(*int32)(unsafe.Add(a, _consts[19]))
	*(*int32)(unsafe.Add(a, uint32(en+im))) = in
	io = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = io + 4
	bo = 1
	goto q
cT:
	m.StepsLeft = b - 1
	ik = Fn1105(m, em, 4)
	a = m.M
	b = m.StepsLeft
	if ik != 0 {
		il = *(*int32)(unsafe.Add(a, uint32(A)+16))
		en = il
		goto cU
	}
	bo = 0
	goto q
cM:
	m.StepsLeft = b - 1
	iq = Fn1106(m, em, 4)
	a = m.M
	b = m.StepsLeft
	if iq != 0 {
		ir = *(*int32)(unsafe.Add(a, uint32(A)+16))
		eo = ir
		goto cN
	}
	bo = 0
	goto q
cO:
	eq = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if eq != 0 {
		goto cV
	}
	er = 2
cW:
	bn = av<<1 + er
	is = int32(*(*uint8)(unsafe.Add(a, _consts[19])))
	*(*uint16)(unsafe.Add(a, uint32(bn))) = uint16(is)
	it = int32(*(*uint8)(unsafe.Add(a, _consts[20])))
	*(*uint16)(unsafe.Add(a, uint32(bn)+2)) = uint16(it)
	iu = int32(*(*uint8)(unsafe.Add(a, _consts[21])))
	*(*uint16)(unsafe.Add(a, uint32(bn)+4)) = uint16(iu)
	iv = int32(*(*uint8)(unsafe.Add(a, _consts[22])))
	*(*uint16)(unsafe.Add(a, uint32(bn)+6)) = uint16(iv)
	bo = 1
	goto q
cV:
	er = eq
	goto cW
x:
	iS = m.G0
	ez = 16
	aO = iS - ez
	m.G0 = aO
	cG = *(*int64)(unsafe.Add(a, uint32(ay+ez)))
	if base.B2i32(cG&32 == 0) == 0 {
		goto cX
	}
	if cG&64 == 0 {
		cn = 0
		goto Z
	}
	if cG&8 == 0 {
		goto cY
	}
	eA = *(*int32)(unsafe.Add(a, uint32(ay&-1048576)+4))
	fE = *(*int64)(unsafe.Add(a, uint32(ay+48)))
	if fE&-4294967296 == -489626271744 {
		goto cZ
	}
	eB = 0
c0:
	m.StepsLeft = b - 1
	Fn5688(m, aO+4, eA, eB)
	a = m.M
	b = m.StepsLeft
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+12)))
	if iV == 0 {
		goto c1
	}
	eC = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	eD = *(*int32)(unsafe.Add(a, uint32(eA)+376))
	iW = *(*int32)(unsafe.Add(a, uint32(eD)+84))
	if uint32(iW) <= uint32(eC) {
		goto c2
	}
	iX = *(*int32)(unsafe.Add(a, uint32(eD)+88))
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(iX+eC*36)+1)))
	cn = int32(uint32(iY) >> 7)
Z:
	m.G0 = aO + 16
	if cn == 0 {
		l = cm
		n = at
		o = as
		goto a
	}
	J = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	iZ = 42
	eE = J + 4
	eF = *(*int32)(unsafe.Add(a, uint32(J)+20))
	bq = *(*int32)(unsafe.Add(a, uint32(J)+16))
	i0 = *(*int32)(unsafe.Add(a, uint32(J)+104))
	if i0 == 1 {
		goto c3
	}
	if bq == eF {
		goto c4
	}
	eH = bq
c5:
	i6 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	i7 = 42
	*(*uint16)(unsafe.Add(a, uint32(i6+eH<<1))) = uint16(i7)
c6:
	i8 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	eI = 1
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = i8 + eI
	co = eI
aa:
	if co != 0 {
		l = cm
		n = at
		o = as
		goto a
	}
	goto o
r:
	if bp == 0 {
		goto o
	}
	iR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ay = iR
	goto x
cH:
	iB = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if uint32(iB) < uint32(aw+6) {
		goto c7
	}
	et = aw
c8:
	iE = *(*int32)(unsafe.Add(a, uint32(B)+12))
	eu = et + iE
	iF = int32(*(*uint16)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(eu)+4)) = uint16(iF)
	iG = *(*int32)(unsafe.Add(a, _consts[24]))
	*(*int32)(unsafe.Add(a, uint32(eu))) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = iH + 6
	bp = 1
	goto r
c7:
	m.StepsLeft = b - 1
	iC = Fn1105(m, es, 6)
	a = m.M
	b = m.StepsLeft
	if iC != 0 {
		iD = *(*int32)(unsafe.Add(a, uint32(B)+16))
		et = iD
		goto c8
	}
	bp = 0
	goto r
cI:
	m.StepsLeft = b - 1
	iJ = Fn1106(m, es, 6)
	a = m.M
	b = m.StepsLeft
	if iJ != 0 {
		iK = *(*int32)(unsafe.Add(a, uint32(B)+16))
		ev = iK
		goto cJ
	}
	bp = 0
	goto r
cK:
	ex = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if ex != 0 {
		goto c9
	}
	ey = 2
da:
	ax = aw<<1 + ey
	iL = int32(*(*uint8)(unsafe.Add(a, _consts[24])))
	*(*uint16)(unsafe.Add(a, uint32(ax))) = uint16(iL)
	iM = int32(*(*uint8)(unsafe.Add(a, _consts[25])))
	*(*uint16)(unsafe.Add(a, uint32(ax)+2)) = uint16(iM)
	iN = int32(*(*uint8)(unsafe.Add(a, _consts[26])))
	*(*uint16)(unsafe.Add(a, uint32(ax)+4)) = uint16(iN)
	iO = int32(*(*uint8)(unsafe.Add(a, _consts[27])))
	*(*uint16)(unsafe.Add(a, uint32(ax)+6)) = uint16(iO)
	iP = int32(*(*uint8)(unsafe.Add(a, _consts[23])))
	*(*uint16)(unsafe.Add(a, uint32(ax)+8)) = uint16(iP)
	iQ = int32(*(*uint8)(unsafe.Add(a, _consts[28])))
	*(*uint16)(unsafe.Add(a, uint32(ax)+10)) = uint16(iQ)
	bp = 1
	goto r
c9:
	ey = ex
	goto da
c2:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
c1:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
cY:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
cX:
	iT = *(*int32)(unsafe.Add(a, uint32(ay+32)))
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(iT)+41)))
	cn = int32(uint32(iU) >> 7)
	goto Z
cZ:
	eB = base.I32_wrap_i64(fE)
	goto c0
c3:
	if bq == eF {
		goto db
	}
	eG = bq
dc:
	i3 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	*(*uint8)(unsafe.Add(a, uint32(eG+i3))) = uint8(iZ)
	goto c6
db:
	m.StepsLeft = b - 1
	i1 = Fn1105(m, eE, 1)
	a = m.M
	b = m.StepsLeft
	if i1 != 0 {
		i2 = *(*int32)(unsafe.Add(a, uint32(J)+16))
		eG = i2
		goto dc
	}
	co = 0
	goto aa
c4:
	m.StepsLeft = b - 1
	i4 = Fn1106(m, eE, 1)
	a = m.M
	b = m.StepsLeft
	if i4 != 0 {
		i5 = *(*int32)(unsafe.Add(a, uint32(J)+16))
		eH = i5
		goto c5
	}
	co = 0
	goto aa
aG:
	K = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	eL = K + 4
	eM = *(*int32)(unsafe.Add(a, uint32(K)+20))
	bs = *(*int32)(unsafe.Add(a, uint32(K)+16))
	je = *(*int32)(unsafe.Add(a, uint32(K)+104))
	if je == 1 {
		goto dd
	}
	if eM == bs {
		goto de
	}
	eO = bs
df:
	jl = *(*int32)(unsafe.Add(a, uint32(K)+12))
	jm = 91
	*(*uint16)(unsafe.Add(a, uint32(jl+eO<<1))) = uint16(jm)
dg:
	jn = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = jn + 1
	goto aH
dd:
	if eM == bs {
		goto dh
	}
	eN = bs
di:
	jh = *(*int32)(unsafe.Add(a, uint32(K)+12))
	ji = 91
	*(*uint8)(unsafe.Add(a, uint32(eN+jh))) = uint8(ji)
	goto dg
dh:
	m.StepsLeft = b - 1
	jf = Fn1105(m, eL, 1)
	a = m.M
	b = m.StepsLeft
	if jf != 0 {
		jg = *(*int32)(unsafe.Add(a, uint32(K)+16))
		eN = jg
		goto di
	}
	u = 0
	goto b
de:
	m.StepsLeft = b - 1
	jj = Fn1106(m, eL, 1)
	a = m.M
	b = m.StepsLeft
	if jj != 0 {
		jk = *(*int32)(unsafe.Add(a, uint32(K)+16))
		eO = jk
		goto df
	}
	u = 0
	goto b
I:
	ae = 0
	cr = h + 4
	jq = *(*int32)(unsafe.Add(a, uint32(h)+104))
	if jq != 1 {
		goto ab
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(Q)))
	if eQ&1024 != 0 {
		goto dj
	}
	m.StepsLeft = b - 1
	jx = Fn5134(m, h)
	a = m.M
	b = m.StepsLeft
	if jx != 0 {
		goto ab
	}
	W = 0
h:
	if W == 0 {
		u = ae
		goto b
	}
	if eK == 4 {
		goto dk
	}
dl:
	d = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	if eJ != 0 {
		goto dm
	}
	fj = d + 4
	fk = *(*int32)(unsafe.Add(a, uint32(d)+20))
	by = *(*int32)(unsafe.Add(a, uint32(d)+16))
	ka = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if ka == 1 {
		goto dn
	}
	if by == fk {
		goto do
	}
	fm = by
dp:
	kh = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ki = 58
	*(*uint16)(unsafe.Add(a, uint32(kh+fm<<1))) = uint16(ki)
dq:
	kj = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fn = 1
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = kj + fn
	p = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	Y = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cz = p + 4
	kk = *(*int32)(unsafe.Add(a, uint32(p)+104))
	if kk != fn {
		goto ac
	}
	fo = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fo&1024 != 0 {
		goto dr
	}
	m.StepsLeft = b - 1
	kr = Fn5134(m, p)
	a = m.M
	b = m.StepsLeft
	if kr != 0 {
		goto ac
	}
	Z = 0
i:
	if Z == 0 {
		u = ae
		goto b
	}
ds:
	u = 1
	goto b
ab:
	jy = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	eU = *(*int32)(unsafe.Add(a, uint32(Q)))
	if eU&64 != 0 {
		goto dt
	}
	bt = jy
du:
	af = *(*int32)(unsafe.Add(a, uint32(h)+16))
	F = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if eU&1024 != 0 {
		goto dv
	}
	jD = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(jD) < uint32(F+af) {
		goto dw
	}
	e0 = af
dx:
	e1 = F << 1
	if e1 != 0 {
		goto dy
	}
dz:
	jH = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = jH + F
dA:
	W = 1
	goto h
dj:
	jr = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	js = *(*int32)(unsafe.Add(a, uint32(h)+20))
	eR = *(*int32)(unsafe.Add(a, uint32(h)+16))
	aP = *(*int32)(unsafe.Add(a, uint32(Q)+4))
	if uint32(js) < uint32(eR+aP) {
		goto dB
	}
	eS = eR
dC:
	if aP != 0 {
		goto dD
	}
dE:
	jw = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = jw + aP
	W = 1
	goto h
dB:
	m.StepsLeft = b - 1
	jt = Fn1105(m, cr, aP)
	a = m.M
	b = m.StepsLeft
	if jt != 0 {
		ju = *(*int32)(unsafe.Add(a, uint32(h)+16))
		eS = ju
		goto dC
	}
	W = 0
	goto h
dD:
	jv = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eQ&64 != 0 {
		goto dF
	}
	eT = jr
dG:
	base.MemoryCopy(m, jv+eS, eT, aP)
	goto dE
dF:
	eT = Q + 8
	goto dG
dt:
	bt = Q + 8
	goto du
dH:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	jz = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if uint32(jz-af) < uint32(F) {
		goto dI
	}
	eV = af
dJ:
	cs = eV + F
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = cs
	if uint32(cs) < uint32(af) {
		goto dH
	}
	if bt != 0 {
		goto dK
	}
	bu = 1
dL:
	eW = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if eW != 0 {
		goto dM
	}
	eX = 2
dN:
	eY = af<<1 + eX
	if uint32(F) <= 15 {
		goto dO
	}
	m.StepsLeft = b - 1
	Fn315(m, bu, F, eY, cs-af)
	a = m.M
	b = m.StepsLeft
	W = 1
	goto h
dI:
	m.StepsLeft = b - 1
	jA = Fn1106(m, cr, F)
	a = m.M
	b = m.StepsLeft
	if jA != 0 {
		jB = *(*int32)(unsafe.Add(a, uint32(h)+16))
		eV = jB
		goto dJ
	}
	W = 0
	goto h
dK:
	bu = bt
	goto dL
dM:
	eX = eW
	goto dN
dO:
	if F == 0 {
		goto dP
	}
	ct = eY
	cu = bu
dQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(cu))))
	*(*uint16)(unsafe.Add(a, uint32(ct))) = uint16(jC)
	eZ = cu + 1
	if uint32(eZ) < uint32(bu+F) {
		ct = ct + 2
		cu = eZ
		goto dQ
	}
	goto dA
dP:
	W = 1
	goto h
dw:
	m.StepsLeft = b - 1
	jE = Fn1106(m, cr, F)
	a = m.M
	b = m.StepsLeft
	if jE != 0 {
		jF = *(*int32)(unsafe.Add(a, uint32(h)+16))
		e0 = jF
		goto dx
	}
	W = 0
	goto h
dy:
	jG = *(*int32)(unsafe.Add(a, uint32(h)+12))
	base.MemoryCopy(m, jG+e0<<1, bt, e1)
	goto dz
dk:
	L = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	e2 = L + 4
	e3 = *(*int32)(unsafe.Add(a, uint32(L)+20))
	bv = *(*int32)(unsafe.Add(a, uint32(L)+16))
	jI = *(*int32)(unsafe.Add(a, uint32(L)+104))
	if jI == 1 {
		goto dR
	}
	if bv == e3 {
		goto dS
	}
	e5 = bv
dT:
	jP = *(*int32)(unsafe.Add(a, uint32(L)+12))
	jQ = 93
	*(*uint16)(unsafe.Add(a, uint32(jP+e5<<1))) = uint16(jQ)
dU:
	jR = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = jR + 1
	goto dl
dR:
	if bv == e3 {
		goto dV
	}
	e4 = bv
dW:
	jL = *(*int32)(unsafe.Add(a, uint32(L)+12))
	jM = 93
	*(*uint8)(unsafe.Add(a, uint32(e4+jL))) = uint8(jM)
	goto dU
dV:
	m.StepsLeft = b - 1
	jJ = Fn1105(m, e2, 1)
	a = m.M
	b = m.StepsLeft
	if jJ == 0 {
		u = ae
		goto b
	}
	jK = *(*int32)(unsafe.Add(a, uint32(L)+16))
	e4 = jK
	goto dW
dS:
	m.StepsLeft = b - 1
	jN = Fn1106(m, e2, 1)
	a = m.M
	b = m.StepsLeft
	if jN == 0 {
		u = ae
		goto b
	}
	jO = *(*int32)(unsafe.Add(a, uint32(L)+16))
	e5 = jO
	goto dT
dm:
	az = *(*int32)(unsafe.Add(a, uint32(c)+28))
	cv = d + 4
	jS = *(*int32)(unsafe.Add(a, uint32(d)+104))
	if jS != 1 {
		goto ad
	}
	e6 = *(*int32)(unsafe.Add(a, uint32(az)))
	if e6&1024 != 0 {
		goto dX
	}
	m.StepsLeft = b - 1
	jZ = Fn5134(m, d)
	a = m.M
	b = m.StepsLeft
	if jZ != 0 {
		goto ad
	}
	X = 0
j:
	if X != 0 {
		goto ds
	}
	u = ae
	goto b
ad:
	j0 = *(*int32)(unsafe.Add(a, uint32(az)+8))
	fa = *(*int32)(unsafe.Add(a, uint32(az)))
	if fa&64 != 0 {
		goto dY
	}
	bw = j0
dZ:
	ag = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if fa&1024 != 0 {
		goto d0
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(j5) < uint32(q+ag) {
		goto d1
	}
	fg = ag
d2:
	fh = q << 1
	if fh != 0 {
		goto d3
	}
d4:
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = j9 + q
d5:
	X = 1
	goto j
dX:
	jT = *(*int32)(unsafe.Add(a, uint32(az)+8))
	jU = *(*int32)(unsafe.Add(a, uint32(d)+20))
	e7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	if uint32(jU) < uint32(e7+q) {
		goto d6
	}
	e8 = e7
d7:
	if q != 0 {
		goto d8
	}
d9:
	jY = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = jY + q
	X = 1
	goto j
d6:
	m.StepsLeft = b - 1
	jV = Fn1105(m, cv, q)
	a = m.M
	b = m.StepsLeft
	if jV != 0 {
		jW = *(*int32)(unsafe.Add(a, uint32(d)+16))
		e8 = jW
		goto d7
	}
	X = 0
	goto j
d8:
	jX = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if e6&64 != 0 {
		goto ea
	}
	e9 = jT
eb:
	base.MemoryCopy(m, jX+e8, e9+br, q)
	goto d9
ea:
	e9 = az + 8
	goto eb
dY:
	bw = az + 8
	goto dZ
ec:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
d0:
	j1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	if uint32(j1-ag) < uint32(q) {
		goto ed
	}
	fb = ag
ee:
	cw = fb + q
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = cw
	if uint32(cw) < uint32(ag) {
		goto ec
	}
	if bw != 0 {
		goto ef
	}
	bx = 1
eg:
	fc = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if fc != 0 {
		goto eh
	}
	fd = 2
ei:
	fe = ag<<1 + fd
	if uint32(q) <= 15 {
		goto ej
	}
	m.StepsLeft = b - 1
	Fn315(m, bx, q, fe, cw-ag)
	a = m.M
	b = m.StepsLeft
	X = 1
	goto j
ed:
	m.StepsLeft = b - 1
	j2 = Fn1106(m, cv, q)
	a = m.M
	b = m.StepsLeft
	if j2 != 0 {
		j3 = *(*int32)(unsafe.Add(a, uint32(d)+16))
		fb = j3
		goto ee
	}
	X = 0
	goto j
ef:
	bx = bw + br
	goto eg
eh:
	fd = fc
	goto ei
ej:
	if q == 0 {
		goto ek
	}
	cx = fe
	cy = bx
el:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(cy))))
	*(*uint16)(unsafe.Add(a, uint32(cx))) = uint16(j4)
	ff = cy + 1
	if uint32(ff) < uint32(bx+q) {
		cx = cx + 2
		cy = ff
		goto el
	}
	goto d5
ek:
	X = 1
	goto j
d1:
	m.StepsLeft = b - 1
	j6 = Fn1106(m, cv, q)
	a = m.M
	b = m.StepsLeft
	if j6 != 0 {
		j7 = *(*int32)(unsafe.Add(a, uint32(d)+16))
		fg = j7
		goto d2
	}
	X = 0
	goto j
d3:
	j8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	fi = 1
	base.MemoryCopy(m, j8+fg<<(uint(fi)%32), bw+br<<(uint(fi)%32), fh)
	goto d4
dn:
	if by == fk {
		goto em
	}
	fl = by
en:
	kd = *(*int32)(unsafe.Add(a, uint32(d)+12))
	ke = 58
	*(*uint8)(unsafe.Add(a, uint32(fl+kd))) = uint8(ke)
	goto dq
em:
	m.StepsLeft = b - 1
	kb = Fn1105(m, fj, 1)
	a = m.M
	b = m.StepsLeft
	if kb == 0 {
		u = ae
		goto b
	}
	kc = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fl = kc
	goto en
do:
	m.StepsLeft = b - 1
	kf = Fn1106(m, fj, 1)
	a = m.M
	b = m.StepsLeft
	if kf == 0 {
		u = ae
		goto b
	}
	kg = *(*int32)(unsafe.Add(a, uint32(d)+16))
	fm = kg
	goto dp
ac:
	ks = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	fs = *(*int32)(unsafe.Add(a, uint32(Y)))
	if fs&64 != 0 {
		goto eo
	}
	bz = ks
ep:
	ah = *(*int32)(unsafe.Add(a, uint32(p)+16))
	G = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if fs&1024 != 0 {
		goto eq
	}
	kx = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(kx) < uint32(G+ah) {
		goto er
	}
	fy = ah
es:
	fz = G << 1
	if fz != 0 {
		goto et
	}
eu:
	kB = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = kB + G
ev:
	Z = 1
	goto i
dr:
	kl = *(*int32)(unsafe.Add(a, uint32(Y)+8))
	km = *(*int32)(unsafe.Add(a, uint32(p)+20))
	fp = *(*int32)(unsafe.Add(a, uint32(p)+16))
	aQ = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	if uint32(km) < uint32(fp+aQ) {
		goto ew
	}
	fq = fp
ex:
	if aQ != 0 {
		goto ey
	}
ez:
	kq = *(*int32)(unsafe.Add(a, uint32(p)+16))
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = kq + aQ
	Z = 1
	goto i
ew:
	m.StepsLeft = b - 1
	kn = Fn1105(m, cz, aQ)
	a = m.M
	b = m.StepsLeft
	if kn != 0 {
		ko = *(*int32)(unsafe.Add(a, uint32(p)+16))
		fq = ko
		goto ex
	}
	Z = 0
	goto i
ey:
	kp = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if fo&64 != 0 {
		goto eA
	}
	fr = kl
eB:
	base.MemoryCopy(m, kp+fq, fr, aQ)
	goto ez
eA:
	fr = Y + 8
	goto eB
eo:
	bz = Y + 8
	goto ep
eC:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
eq:
	kt = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(kt-ah) < uint32(G) {
		goto eD
	}
	ft = ah
eE:
	cA = ft + G
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = cA
	if uint32(cA) < uint32(ah) {
		goto eC
	}
	if bz != 0 {
		goto eF
	}
	bA = 1
eG:
	fu = *(*int32)(unsafe.Add(a, uint32(p)+12))
	if fu != 0 {
		goto eH
	}
	fv = 2
eI:
	fw = ah<<1 + fv
	if uint32(G) <= 15 {
		goto eJ
	}
	m.StepsLeft = b - 1
	Fn315(m, bA, G, fw, cA-ah)
	a = m.M
	b = m.StepsLeft
	Z = 1
	goto i
eD:
	m.StepsLeft = b - 1
	ku = Fn1106(m, cz, G)
	a = m.M
	b = m.StepsLeft
	if ku != 0 {
		kv = *(*int32)(unsafe.Add(a, uint32(p)+16))
		ft = kv
		goto eE
	}
	Z = 0
	goto i
eF:
	bA = bz
	goto eG
eH:
	fv = fu
	goto eI
eJ:
	if G == 0 {
		goto eK
	}
	cB = fw
	cC = bA
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(cC))))
	*(*uint16)(unsafe.Add(a, uint32(cB))) = uint16(kw)
	fx = cC + 1
	if uint32(fx) < uint32(bA+G) {
		cB = cB + 2
		cC = fx
		goto eL
	}
	goto ev
eK:
	Z = 1
	goto i
er:
	m.StepsLeft = b - 1
	ky = Fn1106(m, cz, G)
	a = m.M
	b = m.StepsLeft
	if ky != 0 {
		kz = *(*int32)(unsafe.Add(a, uint32(p)+16))
		fy = kz
		goto es
	}
	Z = 0
	goto i
et:
	kA = *(*int32)(unsafe.Add(a, uint32(p)+12))
	base.MemoryCopy(m, kA+fy<<1, bz, fz)
	goto eu
}
func Fn1988(m *base.Module, l0 int32, l1 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var c8, b, q, k, c9, a9, Q, da, db, ba, R, ae, dc, dd, de, df int32
	var dg, bb, bc, dh, di, dj, bd, dk, dl, dm, dn, do, dp, af, dq, dr int32
	var d, be, bf, ag, ds, bg, dt, bh, du, dv, bi, bj, dw, bk, bl, bm int32
	var bn, dx, bo, bp, ah, bq, dy, br, dz, bs, dA, dB, dC, dD, dE, dF int32
	var dG, dH, dI, D, bt, bu, E, S, dJ, ai, dK, dL, dM, dN, dO, dP int32
	var dQ, dR, dS, dT, e, bv, t, bw, dU, dV, bx, aj, ak, al, by, dW int32
	var dX, dY, dZ, d0, F, bz, G, T, d1, am, d2, d3, d4, d5, d6, d7 int32
	var d8, d9, ea, eb, f, bA, u, bB, ec, ed, bC, an, ao, ap, bD, ee int32
	var ef, eg, eh, ei, ej, H, bE, I, U, ek, aq, el, em, en, eo, ep int32
	var eq, er, es, et, eu, g, bF, v, bG, ev, ew, bH, ar, as, at, bI int32
	var ex, ey, ez, eA, eB, eC, bJ, bK, bL, eD, eE, i, eF, au, bM, av int32
	var eG, eH, eI, V, eJ, eK, eL, bN, aw, eM, eN, J, eO, eP, eQ, eR int32
	var eS, ax, ay, eT, bO, eU, W, eV, eW, az, aA, eX, eY, eZ, bP, bQ int32
	var e0, w, e1, aB, bR, e2, aC, e3, aD, bS, e4, aE, bT, bU, e5, e6 int32
	var aF, e7, aG, e8, e9, fa, fb, X, fc, fd, bV, fe, ff, fg, fh, bW int32
	var bX, bY, fi, fj, fk, bZ, b0, fl, fm, fn, fo, fp, fq, fr, aH, fs int32
	var ft, b1, b2, fu, x, fv, aI, b3, fw, aJ, fx, aK, b4, fy, aL, b5 int32
	var b6, fz, fA, aM, K, fB, fC, b7, fD, y, b8, fE, fF, fG, fH, fI int32
	var fJ, l, aN, fK, b9, fL, ca, aO, fM, fN, cb, cc, fO, fP, cd, fQ int32
	var ce, cf, fR, fS, cg, fT, r, fU, fV, fW, aP, ch, fX, fY, Y, fZ int32
	var f0, f1, f2, f3, f4, f5, f6, L, f7, f8, ci, f9, z, cj, ga, gb int32
	var gc, gd, ge, gf, n, aQ, gg, ck, gh, cl, aR, gi, gj, cm, cn, gk int32
	var gl, co, gm, cp, cq, gn, gp, cr, gq, s, gr, gs, gt, aS, cs, gu int32
	var N, ct, gv, aT, gw, cu, gx, gy, gz, gA, cv, gB, gC, j, gD, aU int32
	var cw, aV, gE, gF, gG, Z, gH, gI, gJ, cx, aW, gK, gL, O, gM, gN int32
	var gO, gP, gQ, aX, aY, gR, cy, gS, aa, gT, gU, aZ, gV, gW, gX, gY int32
	var gZ, g0, g1, ab, g2, g3, g4, g5, o, g6, h, g7, ac, A, g8, g9 int32
	var ha, cz, hb, hc, hd, cA, cB, cC, ad, he, hf, hg, hh, hi, hj, hk int32
	var a0, hl, hm, cD, hn, B, ho, a1, cE, hp, a2, hq, a3, cF, hr, a4 int32
	var cG, cH, hs, ht, cI, hu, hv, hw, P, hx, hy, hz, hA, cJ, hB, hC int32
	var C int32
	var hD, p, a5, cK, cL, cM, cN, cO, cP, cQ, cR, cS, hE, hF, cT, cU int64
	var hG, hH, hI, cV, cW, hJ, cX, cY, hK, hL, cZ, hM, c0, a6, hN, c1 int64
	var a7, hO, c2, c3, c4, c5, a8, hP, c6, hQ, c7, hR, hS, hT, hU, hV int64
	var hW, hX int64
	c8 = m.G0
	b = c8 - 160
	m.G0 = b
	q = *(*int32)(unsafe.Add(a, uint32(l1)+60))
	k = *(*int32)(unsafe.Add(a, uint32(l1)+56))
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l1))))
	switch c9 - 4 {
	case 0:
		goto L
	case 1:
		goto M
	case 2:
		goto N
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8604860
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = b + 160
	m.StepsLeft = c
	return C
x:
	hB = *(*int32)(unsafe.Add(a, uint32(b)+148))
	hC = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(hB))) = hC
	C = cJ
	goto b
y:
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 52
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = hk
	*(*int32)(unsafe.Add(a, uint32(b))) = Q
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = a0
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = hl
	hm = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if hm < 2 {
		P = a0
		goto k
	}
	cD = b + 32
	m.StepsLeft = c - 1
	hn = Fn6741(m, l0, cD)
	a = m.M
	c = m.StepsLeft
	if hn == 0 {
		P = a0
		goto k
	}
	B = l0 + 1128
	ho = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if B == ho {
		goto O
	}
P:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	hp = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = hp
	a2 = l0 + 1104
	hq = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if a2 == hq {
		goto Q
	}
R:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	hr = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if B == hr {
		goto S
	}
T:
	cH = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = cH
	hs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if hs != 0 {
		goto U
	}
z:
	cI = 1
	hu = *(*int32)(unsafe.Add(a, uint32(k)))
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(hu+16))))
	if hv&cI != 0 {
		P = cI
		goto k
	}
	m.StepsLeft = c - 1
	hw = Fn1950(m, l0, k, cD, 2, b+8)
	a = m.M
	c = m.StepsLeft
	P = hw
k:
	hx = *(*int32)(unsafe.Add(a, uint32(b)))
	hy = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(hx))) = hy
	hz = *(*int32)(unsafe.Add(a, uint32(b)+24))
	hA = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(hz))) = hA
	cJ = P
	goto x
l:
	he = *(*int32)(unsafe.Add(a, uint32(b)+116))
	hf = *(*int32)(unsafe.Add(a, uint32(b)+120))
	*(*int32)(unsafe.Add(a, uint32(he))) = hf
	hg = *(*int32)(unsafe.Add(a, uint32(b)+28))
	hh = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(b)+4))
	hj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj
	if ad != 0 {
		cJ = 1
		goto x
	}
	goto y
a:
	o = b + 24
	g6 = m.G0
	h = g6 - 48
	m.G0 = h
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 0
	g7 = 45
	*(*uint8)(unsafe.Add(a, uint32(h)+40)) = uint8(g7)
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = 0
	ac = h + 32
	m.StepsLeft = c - 1
	A = Fn6851(m, l0, 25377664, 8637760, ac)
	a = m.M
	c = m.StepsLeft
	if A != 0 {
		goto V
	}
W:
	m.G0 = h + 48
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = Q
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = A
	cz = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = cz
	if A == 0 {
		goto X
	}
	m.StepsLeft = c - 1
	hb = Fn1971(m, l0, ae, b+136)
	a = m.M
	c = m.StepsLeft
	hc = *(*int32)(unsafe.Add(a, uint32(b)+132))
	hd = *(*int32)(unsafe.Add(a, uint32(b)+128))
	cA = hc
	cB = hb
	cC = hd
Y:
	*(*int32)(unsafe.Add(a, uint32(cC))) = cA
	ad = cB
	goto l
m:
	g2 = *(*int32)(unsafe.Add(a, uint32(b)+24))
	g3 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(g2))) = g3
	g4 = *(*int32)(unsafe.Add(a, uint32(b)+128))
	g5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	*(*int32)(unsafe.Add(a, uint32(g4))) = g5
	C = ab
	goto b
A:
	L = *(*int32)(unsafe.Add(a, uint32(k)))
	f7 = *(*int32)(unsafe.Add(a, uint32(L)))
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+4)))
	if f8&48 != 0 {
		aS = L
		goto B
	}
	ci = *(*int32)(unsafe.Add(a, uint32(L)))
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+4)))
	if f9&48 != 0 {
		s = L
		goto n
	}
	z = L
	cj = ci
Z:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	ga = *(*int32)(unsafe.Add(a, uint32(z)+8))
	gb = *(*int32)(unsafe.Add(a, uint32(ga)+4))
	if gb != 25437567 {
		s = z
		goto n
	}
	gc = *(*int32)(unsafe.Add(a, uint32(z&-1048576)+4))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)+672))
	ge = *(*int32)(unsafe.Add(a, uint32(cj)))
	gf = *(*int32)(unsafe.Add(a, uint32(ge)))
	if gd == gf {
		s = z
		goto n
	}
	n = *(*int32)(unsafe.Add(a, uint32(z+16)))
	if n == 0 {
		goto c
	}
	aQ = n & -1048576
	gg = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if gg != 0 {
		goto c
	}
	ck = aQ - -64
	gh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ck+int32(uint32(n)>>6)&16380-256)))))
	cl = int32(uint32(n) >> 3)
	if int32(uint32(gh)>>(uint(cl)%32))&1 != 0 {
		goto c
	}
	aR = *(*int32)(unsafe.Add(a, uint32(aQ)+32))
	gi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aR)+8))))
	if gi != 0 {
		goto aa
	}
	gm = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if gm == 1 {
		goto c
	}
	cp = 1
	cq = cl&131071 + cp
	gn = 0
	gp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ck+int32(uint32(cq)>>3)&32764-256)))))
	if int32(uint32(gp)>>(uint(cq)%32))&cp == gn {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3593(m, n)
	a = m.M
	c = m.StepsLeft
c:
	cr = *(*int32)(unsafe.Add(a, uint32(n)))
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(cr)+4)))
	if gq&48 == 0 {
		z = n
		cj = cr
		goto Z
	}
	s = n
n:
	gr = *(*int32)(unsafe.Add(a, uint32(s)))
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(gr)+4)))
	if gs&48 != 0 {
		aS = s
		goto B
	}
	gt = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if gt == 25436536 {
		goto ab
	}
	aS = s
B:
	cs = 1
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(aS+16))))
	if gu&cs != 0 {
		ab = cs
		goto m
	}
ab:
	c7 = *(*int64)(unsafe.Add(a, uint32(b)+32))
	if c7&-4294967296 != -498216206336 {
		goto o
	}
	N = base.I32_wrap_i64(c7)
	ct = *(*int32)(unsafe.Add(a, uint32(N)))
	gv = *(*int32)(unsafe.Add(a, uint32(ct)))
	aT = *(*int32)(unsafe.Add(a, uint32(gv)))
	if base.B2i32(aT == 25515568)|base.B2i32(aT == 25515592) != 0 {
		aZ = N
		goto p
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+4)))
	if gw&48 == 0 {
		goto ac
	}
	cv = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if cv == 0 {
		goto o
	}
	gB = *(*int32)(unsafe.Add(a, uint32(cv)+28))
	if gB != 0 {
		aZ = N
		goto p
	}
o:
	gC = m.G0
	j = gC - 32
	m.G0 = j
	gD = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = j | 4
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j))) = 25378040
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = gD
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = l0 + 56
	hR = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = hR
	aU = j + 24
	cw = j + 16
	aV = *(*int32)(unsafe.Add(a, uint32(k)))
	gE = *(*int32)(unsafe.Add(a, uint32(aV)))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+4)))
	if gF&48 != 0 {
		goto ad
	}
	m.StepsLeft = c - 1
	Z = Fn5119(m, aV)
	a = m.M
	c = m.StepsLeft
	gH = *(*int32)(unsafe.Add(a, uint32(Z)))
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+4)))
	if gI&48 != 0 {
		goto C
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	if gJ != 25436536 {
		goto C
	}
	cx = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 123, cx)
	a = m.M
	c = m.StepsLeft
	aa = cx
q:
	gT = *(*int32)(unsafe.Add(a, uint32(j)+4))
	gU = *(*int32)(unsafe.Add(a, uint32(j)+8))
	*(*int32)(unsafe.Add(a, uint32(gT))) = gU
	m.G0 = j + 32
	ab = aa
	goto m
D:
	f5 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	f6 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(f5))) = f6
	ad = 0
	goto l
L:
	f3 = *(*int32)(unsafe.Add(a, uint32(l1)+64))
	m.StepsLeft = c - 1
	f4 = Fn1989(m, l0, k, q, f3)
	a = m.M
	c = m.StepsLeft
	C = f4
	goto b
N:
	bK = 1
	bL = *(*int32)(unsafe.Add(a, uint32(k)))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(bL+16))))
	if eD&bK != 0 {
		C = bK
		goto b
	}
	c6 = *(*int64)(unsafe.Add(a, uint32(q)))
	if c6&-4294967296 != -498216206336 {
		goto ae
	}
	az = base.I32_wrap_i64(c6)
	if az == bL {
		goto af
	}
	X = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = X
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 128
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = fc
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = az
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 24
	bV = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = fd
	fe = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ff = *(*int32)(unsafe.Add(a, uint32(fe)+uint32(_consts[4])))
	fg = *(*int32)(unsafe.Add(a, uint32(ff)+1772))
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = fg
	fh = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fh
	bW = b + 8
	bX = b + 32
	bY = b + 136
	fi = *(*int32)(unsafe.Add(a, uint32(az)))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)))
	bZ = *(*int32)(unsafe.Add(a, uint32(fk)+20))
	if bZ != 0 {
		goto ag
	}
ah:
	m.StepsLeft = c - 1
	fl = Fn6978(m, l0, bY, q, bW, bX)
	a = m.M
	c = m.StepsLeft
	fm = *(*int32)(unsafe.Add(a, uint32(b)))
	fn = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(fm))) = fn
	if fl == 0 {
		goto E
	}
	goto A
M:
	hD = *(*int64)(unsafe.Add(a, uint32(q)))
	a9 = 12
	Q = l0 + a9
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = Q
	*(*uint32)(unsafe.Add(a, uint32(b)+156)) = uint32(hD)
	da = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = da
	db = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 4
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(b))) = 25380696
	ba = 0
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = ba
	R = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = db
	ae = b + 156
	m.StepsLeft = c - 1
	dc = Fn1986(m, l0, ae, 1, b+a9)
	a = m.M
	c = m.StepsLeft
	if dc == ba {
		goto ai
	}
	p = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = p
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = p
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25377980
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = 25380848
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = R
	df = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = df
	dg = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(b)+124)) = dg
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = b + 24 | 4
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = b + 116
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = R
	*(*int32)(unsafe.Add(a, uint32(b)+128)) = 25376204
	*(*int64)(unsafe.Add(a, uint32(b)+140)) = 0
	bb = *(*int32)(unsafe.Add(a, uint32(l0)+1284))
	bc = b + 140
	dh = *(*int32)(unsafe.Add(a, uint32(bb)))
	di = *(*int32)(unsafe.Add(a, uint32(dh)+8))
	m.StepsLeft = c - 1
	dj = m.T0[di].(func(*base.Module, int32, int32, int32, int32) int32)(m, bb, l0, bc, b+144)
	a = m.M
	c = m.StepsLeft
	if dj == 0 {
		goto D
	}
	bd = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if bd != 0 {
		goto aj
	}
	af = 0
ak:
	a5 = -532575944704
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = a5
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -541165879296
	cK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+144)))
	if cK == 0 {
		goto al
	}
	cL = cK | -498216206336
am:
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = cL
	cM = int64(*(*uint32)(unsafe.Add(a, uint32(b)+20)))
	if cM == 0 {
		goto an
	}
	cN = cM | -498216206336
ao:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = cN
	cO = int64(*(*uint32)(unsafe.Add(a, uint32(b)+16)))
	if cO == 0 {
		goto ap
	}
	cP = cO | -498216206336
aq:
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = cP
	cQ = int64(*(*uint32)(unsafe.Add(a, uint32(b)+12)))
	if cQ == 0 {
		goto ar
	}
	cR = cQ | -498216206336
as:
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = cR
	if af != 0 {
		goto at
	}
	cS = -532575944704
au:
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = cS
	dq = *(*int32)(unsafe.Add(a, uint32(b)+132))
	dr = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(dq))) = dr
	hE = int64(*(*uint32)(unsafe.Add(a, uint32(k))))
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = hE | -498216206336
	hF = *(*int64)(unsafe.Add(a, uint32(b)+48))
	cT = hF&4294967291 | -541165879292
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = cT
	d = *(*int32)(unsafe.Add(a, uint32(b)+156))
	cU = *(*int64)(unsafe.Add(a, uint32(d+16)))
	be = base.I32_wrap_i64(cU)
	if be&1 != 0 {
		goto av
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dA = *(*int32)(unsafe.Add(a, uint32(d)))
	dB = *(*int32)(unsafe.Add(a, uint32(dA)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+4))
	if bs != dC {
		goto a
	}
	hJ = int64(*(*uint32)(unsafe.Add(a, uint32(d+28))))
	if hJ<<32 != -523986010112 {
		goto a
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if dD != 0 {
		goto a
	}
	cX = *(*int64)(unsafe.Add(a, uint32(b)+96))
	cY = cX & -4294967296
	if cY != -532575944704 {
		goto aw
	}
	dH = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if dH != 0 {
		goto a
	}
ax:
	dI = *(*int32)(unsafe.Add(a, uint32(b)+80))
	if dI != 0 {
		goto a
	}
	hL = int64(*(*uint32)(unsafe.Add(a, uint32(b)+108)))
	if hL<<32 != -532575944704 {
		goto a
	}
	if cY == -532575944704 {
		goto ay
	}
	cZ = 768
az:
	*(*int64)(unsafe.Add(a, uint32(d+16))) = (cU|cT<<16)&4294967039 | cZ | -541165879296
	hM = *(*int64)(unsafe.Add(a, uint32(b)+56))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hM
	D = 1
	bt = b + 128
	bu = d + 24
	c0 = *(*int64)(unsafe.Add(a, uint32(bu)))
	if uint64(c0) < 18446743571198377984 {
		goto h
	}
	E = base.I32_wrap_i64(c0)
	S = E & -1048576
	dJ = *(*int32)(unsafe.Add(a, uint32(S)))
	if dJ != 0 {
		goto h
	}
	ai = *(*int32)(unsafe.Add(a, uint32(S)+32))
	dK = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ai)+8))))
	if dK == 0 {
		goto h
	}
	dL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(S+int32(uint32(E)>>6)&16380-192)))))
	if int32(uint32(dL)>>(uint(int32(uint32(E)>>3))%32))&1 != 0 {
		goto h
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+16)))
	if dM == 1 {
		goto aA
	}
aB:
	dR = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(E&-4096)+4)))
	dT = *(*int32)(unsafe.Add(a, uint32(dS<<2)+uint32(_consts[29])))
	m.StepsLeft = c - 1
	Fn3508(m, dR, E, dT)
	a = m.M
	c = m.StepsLeft
h:
	a6 = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = a6
	if uint64(a6) < 18446743571198377984 {
		goto d
	}
	e = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a6)&-1048576)))
	if e == 0 {
		goto d
	}
	bv = *(*int32)(unsafe.Add(a, uint32(e)+188))
	if bv != d {
		goto r
	}
	t = *(*int32)(unsafe.Add(a, uint32(e)+192))
	if uint32(D) < uint32(t) {
		goto aC
	}
	dV = *(*int32)(unsafe.Add(a, uint32(e)+196))
	bx = dV + t
	if uint32(bx) < uint32(D) {
		goto r
	}
	aj = 2
	ak = bx
aD:
	if uint32(D) < uint32(t) {
		goto aE
	}
	al = t
aF:
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = al
	if uint32(aj) < uint32(ak) {
		goto aG
	}
	by = aj
aH:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = by - al
aI:
	hN = *(*int64)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = hN
	F = 4
	bz = d + 48
	c1 = *(*int64)(unsafe.Add(a, uint32(bz)))
	if uint64(c1) < 18446743571198377984 {
		goto i
	}
	G = base.I32_wrap_i64(c1)
	T = G & -1048576
	d1 = *(*int32)(unsafe.Add(a, uint32(T)))
	if d1 != 0 {
		goto i
	}
	am = *(*int32)(unsafe.Add(a, uint32(T)+32))
	d2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(am)+8))))
	if d2 == 0 {
		goto i
	}
	d3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(T+int32(uint32(G)>>6)&16380-192)))))
	if int32(uint32(d3)>>(uint(int32(uint32(G)>>3))%32))&1 != 0 {
		goto i
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+16)))
	if d4 == 1 {
		goto aJ
	}
aK:
	d9 = *(*int32)(unsafe.Add(a, uint32(am)+4))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(G&-4096)+4)))
	eb = *(*int32)(unsafe.Add(a, uint32(ea<<2)+uint32(_consts[29])))
	m.StepsLeft = c - 1
	Fn3508(m, d9, G, eb)
	a = m.M
	c = m.StepsLeft
i:
	a7 = *(*int64)(unsafe.Add(a, uint32(bt)))
	*(*int64)(unsafe.Add(a, uint32(bz))) = a7
	if uint64(a7) < 18446743571198377984 {
		goto e
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a7)&-1048576)))
	if f == 0 {
		goto e
	}
	bA = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if bA != d {
		goto s
	}
	u = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(F) < uint32(u) {
		goto aL
	}
	ed = *(*int32)(unsafe.Add(a, uint32(f)+196))
	bC = ed + u
	if uint32(bC) < uint32(F) {
		goto s
	}
	an = 5
	ao = bC
aM:
	if uint32(F) < uint32(u) {
		goto aN
	}
	ap = u
aO:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ap
	if uint32(an) < uint32(ao) {
		goto aP
	}
	bD = an
aQ:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = bD - ap
aR:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(b)+48)))
	if ej&156 != 0 {
		goto aS
	}
	c2 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+40)))
	if c2 == 0 {
		goto aT
	}
	c3 = c2 | -498216206336
aU:
	c4 = c3
aV:
	*(*int64)(unsafe.Add(a, uint32(b)+128)) = c4
	H = 5
	bE = d + 56
	c5 = *(*int64)(unsafe.Add(a, uint32(bE)))
	if uint64(c5) < 18446743571198377984 {
		goto j
	}
	I = base.I32_wrap_i64(c5)
	U = I & -1048576
	ek = *(*int32)(unsafe.Add(a, uint32(U)))
	if ek != 0 {
		goto j
	}
	aq = *(*int32)(unsafe.Add(a, uint32(U)+32))
	el = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aq)+8))))
	if el == 0 {
		goto j
	}
	em = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(I)>>6)&16380-192)))))
	if int32(uint32(em)>>(uint(int32(uint32(I)>>3))%32))&1 != 0 {
		goto j
	}
	en = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+16)))
	if en == 1 {
		goto aW
	}
aX:
	es = *(*int32)(unsafe.Add(a, uint32(aq)+4))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(I&-4096)+4)))
	eu = *(*int32)(unsafe.Add(a, uint32(et<<2)+uint32(_consts[29])))
	m.StepsLeft = c - 1
	Fn3508(m, es, I, eu)
	a = m.M
	c = m.StepsLeft
j:
	a8 = *(*int64)(unsafe.Add(a, uint32(b+128)))
	*(*int64)(unsafe.Add(a, uint32(bE))) = a8
	if uint64(a8) < 18446743571198377984 {
		goto f
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(a8)&-1048576)))
	if g == 0 {
		goto f
	}
	bF = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if bF != d {
		goto t
	}
	v = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(H) < uint32(v) {
		goto aY
	}
	ew = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bH = ew + v
	if uint32(bH) < uint32(H) {
		goto t
	}
	ar = 6
	as = bH
aZ:
	if uint32(H) < uint32(v) {
		goto a0
	}
	at = v
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = at
	if uint32(ar) < uint32(as) {
		goto a2
	}
	bI = ar
a3:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = bI - at
a4:
	eC = *(*int32)(unsafe.Add(a, uint32(b)+156))
	bJ = eC + 16
	hP = *(*int64)(unsafe.Add(a, uint32(bJ)))
	*(*int64)(unsafe.Add(a, uint32(bJ))) = hP&4294967291 | -541165879292
	ad = 1
	goto l
ai:
	dd = *(*int32)(unsafe.Add(a, uint32(b)+4))
	de = *(*int32)(unsafe.Add(a, uint32(b)+8))
	*(*int32)(unsafe.Add(a, uint32(dd))) = de
	goto y
aj:
	dk = *(*int32)(unsafe.Add(a, uint32(bd+56)))
	dl = *(*int32)(unsafe.Add(a, uint32(dk)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = dl
	dm = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	dn = *(*int32)(unsafe.Add(a, uint32(dm)))
	m.StepsLeft = c - 1
	do = Fn6436(m, dn, l0, bc)
	a = m.M
	c = m.StepsLeft
	if do == 0 {
		goto D
	}
	dp = *(*int32)(unsafe.Add(a, uint32(b)+140))
	af = dp
	goto ak
al:
	cL = a5
	goto am
an:
	cN = -532575944704
	goto ao
ap:
	cP = -532575944704
	goto aq
ar:
	cR = -532575944704
	goto as
at:
	cS = base.I64_extend_i32_u(af) | -498216206336
	goto au
av:
	hG = *(*int64)(unsafe.Add(a, uint32(b)+72))
	hH = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if base.I32_wrap_i64(hG|hH) != 0 {
		goto a
	}
	hI = int64(*(*uint32)(unsafe.Add(a, uint32(b)+108)))
	if hI<<32 != -532575944704 {
		goto a
	}
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	ag = *(*int32)(unsafe.Add(a, uint32(b)+40))
	if ag != 0 {
		goto a5
	}
a6:
	if be&2 != 0 {
		goto a7
	}
	bi = 40
a8:
	cW = *(*int64)(unsafe.Add(a, uint32(b+24+bi)))
	if cW&-4294967296 == -498216206336 {
		goto a9
	}
ba:
	m.StepsLeft = c - 1
	dz = Fn1970(m, l0, ae, b+24)
	a = m.M
	c = m.StepsLeft
	ad = dz
	goto l
a5:
	ds = *(*int32)(unsafe.Add(a, uint32(ag)))
	bg = *(*int32)(unsafe.Add(a, uint32(ds)))
	dt = *(*int32)(unsafe.Add(a, uint32(bg)))
	if dt != 25380976 {
		goto a
	}
	cV = *(*int64)(unsafe.Add(a, uint32(ag+40)))
	if cV&-4294967296 != -498216206336 {
		goto F
	}
	bh = base.I32_wrap_i64(cV)
	if bh == 0 {
		goto F
	}
	du = *(*int32)(unsafe.Add(a, uint32(bh+16)))
	if du != 0 {
		goto a
	}
F:
	dv = *(*int32)(unsafe.Add(a, uint32(bg)+4))
	if dv != bf {
		goto a
	}
	goto a6
a7:
	bi = 32
	goto a8
a9:
	bj = base.I32_wrap_i64(cW)
	dw = *(*int32)(unsafe.Add(a, uint32(bj)))
	bk = *(*int32)(unsafe.Add(a, uint32(dw)))
	bl = *(*int32)(unsafe.Add(a, uint32(bk)))
	if bl == 25455664 {
		goto bb
	}
	ah = bl
	bq = bk
bc:
	if ah != 25515568 {
		goto bd
	}
be:
	dy = *(*int32)(unsafe.Add(a, uint32(bq)+4))
	br = dy
bf:
	if br != bf {
		goto a
	}
	goto ba
bb:
	bm = bj
bg:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bn = *(*int32)(unsafe.Add(a, uint32(bm+16)))
	dx = *(*int32)(unsafe.Add(a, uint32(bn)))
	bo = *(*int32)(unsafe.Add(a, uint32(dx)))
	bp = *(*int32)(unsafe.Add(a, uint32(bo)))
	if bp == 25455664 {
		bm = bn
		goto bg
	}
	ah = bp
	bq = bo
	goto bc
bd:
	if ah != 25515592 {
		br = 0
		goto bf
	}
	goto be
aw:
	dE = *(*int32)(unsafe.Add(a, uint32(bs)+72))
	dF = *(*int32)(unsafe.Add(a, uint32(dE+56)))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+12))
	if dG != base.I32_wrap_i64(cX) {
		goto a
	}
	hK = int64(*(*uint32)(unsafe.Add(a, uint32(b)+72)))
	if hK == 0 {
		goto ax
	}
	goto a
ay:
	cZ = 256
	goto az
aA:
	dN = *(*int32)(unsafe.Add(a, uint32(S)+4))
	dO = *(*int32)(unsafe.Add(a, uint32(dN)+68))
	dP = m.G1
	dQ = *(*int32)(unsafe.Add(a, uint32(dP+172)))
	if dO != dQ {
		goto h
	}
	goto aB
bh:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto aI
r:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if dW != 1 {
		goto d
	}
	dX = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if dX != 0 {
		goto d
	}
	if bv != 0 {
		goto bi
	}
bj:
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+192)) = D
	*(*int32)(unsafe.Add(a, uint32(e)+188)) = d
	dZ = *(*int32)(unsafe.Add(a, uint32(e)+172))
	d0 = *(*int32)(unsafe.Add(a, uint32(e)+184))
	if uint32(dZ) < uint32(d0) {
		goto d
	}
	m.StepsLeft = c - 1
	Fn3388(m, e, 21)
	a = m.M
	c = m.StepsLeft
	goto d
aC:
	bw = 2
	if uint32(bw) < uint32(t) {
		goto r
	}
	dU = *(*int32)(unsafe.Add(a, uint32(e)+196))
	aj = bw
	ak = dU + t
	goto aD
aE:
	al = D
	goto aF
aG:
	by = ak
	goto aH
bi:
	m.StepsLeft = c - 1
	dY = Fn1126(m, e+160, e+188)
	a = m.M
	c = m.StepsLeft
	if dY == 0 {
		goto bh
	}
	goto bj
aJ:
	d5 = *(*int32)(unsafe.Add(a, uint32(T)+4))
	d6 = *(*int32)(unsafe.Add(a, uint32(d5)+68))
	d7 = m.G1
	d8 = *(*int32)(unsafe.Add(a, uint32(d7+172)))
	if d6 != d8 {
		goto i
	}
	goto aK
bk:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto aR
s:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if ee != 1 {
		goto e
	}
	ef = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if ef != 0 {
		goto e
	}
	if bA != 0 {
		goto bl
	}
bm:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = F
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = d
	eh = *(*int32)(unsafe.Add(a, uint32(f)+172))
	ei = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(eh) < uint32(ei) {
		goto e
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
	goto e
aL:
	bB = 5
	if uint32(bB) < uint32(u) {
		goto s
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)+196))
	an = bB
	ao = ec + u
	goto aM
aN:
	ap = F
	goto aO
aP:
	bD = ao
	goto aQ
bl:
	m.StepsLeft = c - 1
	eg = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if eg == 0 {
		goto bk
	}
	goto bm
aS:
	hO = *(*int64)(unsafe.Add(a, uint32(b)+88))
	c4 = hO
	goto aV
aT:
	c3 = -532575944704
	goto aU
aW:
	eo = *(*int32)(unsafe.Add(a, uint32(U)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(eo)+68))
	eq = m.G1
	er = *(*int32)(unsafe.Add(a, uint32(eq+172)))
	if ep != er {
		goto j
	}
	goto aX
bn:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto a4
t:
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if ex != 1 {
		goto f
	}
	ey = *(*int32)(unsafe.Add(a, uint32(d&-1048576)))
	if ey != 0 {
		goto f
	}
	if bF != 0 {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = H
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = d
	eA = *(*int32)(unsafe.Add(a, uint32(g)+172))
	eB = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(eA) < uint32(eB) {
		goto f
	}
	m.StepsLeft = c - 1
	Fn3388(m, g, 21)
	a = m.M
	c = m.StepsLeft
	goto f
aY:
	bG = 6
	if uint32(bG) < uint32(v) {
		goto t
	}
	ev = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ar = bG
	as = ev + v
	goto aZ
a0:
	at = H
	goto a1
a2:
	bI = as
	goto a3
bo:
	m.StepsLeft = c - 1
	ez = Fn1126(m, g+160, g+188)
	a = m.M
	c = m.StepsLeft
	if ez == 0 {
		goto bn
	}
	goto bp
ae:
	eE = m.G0
	i = eE - 32
	m.G0 = i
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i | 4
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i))) = 25378040
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = eF
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0 + 56
	hQ = *(*int64)(unsafe.Add(a, uint32(q)))
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = hQ
	au = i + 24
	bM = i + 16
	av = *(*int32)(unsafe.Add(a, uint32(k)))
	eG = *(*int32)(unsafe.Add(a, uint32(av)))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(eG)+4)))
	if eH&48 != 0 {
		goto bq
	}
	m.StepsLeft = c - 1
	V = Fn5119(m, av)
	a = m.M
	c = m.StepsLeft
	eJ = *(*int32)(unsafe.Add(a, uint32(V)))
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(eJ)+4)))
	if eK&48 != 0 {
		goto G
	}
	eL = *(*int32)(unsafe.Add(a, uint32(V)+8))
	if eL != 25436536 {
		goto G
	}
	bN = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 123, bN)
	a = m.M
	c = m.StepsLeft
	W = bN
u:
	eV = *(*int32)(unsafe.Add(a, uint32(i)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(i)+8))
	*(*int32)(unsafe.Add(a, uint32(eV))) = eW
	m.G0 = i + 32
	C = W
	goto b
bq:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = av
	m.StepsLeft = c - 1
	eI = Fn1950(m, l0, bM, au, 1, 25355320)
	a = m.M
	c = m.StepsLeft
	W = eI
	goto u
G:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = V
	aw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	eM = *(*int32)(unsafe.Add(a, uint32(V)))
	eN = *(*int32)(unsafe.Add(a, uint32(eM)))
	J = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	eO = *(*int32)(unsafe.Add(a, uint32(J)+792))
	*(*int32)(unsafe.Add(a, uint32(J)+792)) = eO + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = J
	eP = *(*int32)(unsafe.Add(a, uint32(J)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(J)))
	m.StepsLeft = c - 1
	eR = Fn1079(m, eQ, l0, au)
	a = m.M
	c = m.StepsLeft
	if eR != 0 {
		goto br
	}
	ax = 0
bs:
	ay = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aw
	if aw != 0 {
		goto bt
	}
	bO = 0
bu:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = bO
	if ay == 0 {
		W = ax
		goto u
	}
	eU = *(*int32)(unsafe.Add(a, uint32(ay)+792))
	*(*int32)(unsafe.Add(a, uint32(ay)+792)) = eU - 1
	W = ax
	goto u
br:
	m.StepsLeft = c - 1
	eS = Fn1950(m, l0, bM, au, 1, 25355320)
	a = m.M
	c = m.StepsLeft
	ax = eS
	goto bs
bt:
	eT = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bO = eT
	goto bu
af:
	aA = 0
	m.StepsLeft = c - 1
	Fn11038(m, l0, 673, aA, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = -523986010112
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = eX
	*(*int32)(unsafe.Add(a, uint32(b))) = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 0
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = eY
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if eZ < 2 {
		aG = aA
		goto H
	}
	bP = b + 32
	bQ = b + 8
	m.StepsLeft = c - 1
	e0 = Fn6741(m, l0, bP)
	a = m.M
	c = m.StepsLeft
	if e0 == 0 {
		goto bv
	}
	w = l0 + 1128
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if w == e1 {
		goto bw
	}
bx:
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = e2
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aC = l0 + 1104
	e3 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aC == e3 {
		goto by
	}
bz:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	e4 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if w == e4 {
		goto bA
	}
bB:
	bU = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = bU
	e5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if e5 == bU {
		goto bC
	}
	m.StepsLeft = c - 1
	e6 = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	aF = e6
I:
	if aF == 0 {
		aG = aA
		goto H
	}
	m.StepsLeft = c - 1
	e7 = Fn1950(m, l0, k, bP, 2, bQ)
	a = m.M
	c = m.StepsLeft
	aG = e7
H:
	e8 = *(*int32)(unsafe.Add(a, uint32(b)))
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(e8))) = e9
	fa = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fb = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(fa))) = fb
	C = aG
	goto b
bv:
	aF = 0
	goto I
bw:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aB = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aB + 3816
	bR = *(*int32)(unsafe.Add(a, uint32(aB)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bR
	*(*int32)(unsafe.Add(a, uint32(bR))) = w
	*(*int32)(unsafe.Add(a, uint32(aB)+3820)) = w
	goto bx
by:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aD + 3936
	bS = *(*int32)(unsafe.Add(a, uint32(aD)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = bS
	*(*int32)(unsafe.Add(a, uint32(bS))) = aC
	*(*int32)(unsafe.Add(a, uint32(aD)+3940)) = aC
	goto bz
bA:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aE = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aE + 3816
	bT = *(*int32)(unsafe.Add(a, uint32(aE)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = bT
	*(*int32)(unsafe.Add(a, uint32(bT))) = w
	*(*int32)(unsafe.Add(a, uint32(aE)+3820)) = w
	goto bB
bC:
	aF = 1
	goto I
E:
	*(*int32)(unsafe.Add(a, uint32(b))) = bV
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = -523986010112
	fr = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = fr
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	aH = 0
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aH
	fs = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = fs
	ft = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if ft < 2 {
		Y = aH
		goto v
	}
	b1 = b + 8
	b2 = b + 156
	m.StepsLeft = c - 1
	fu = Fn6741(m, l0, b1)
	a = m.M
	c = m.StepsLeft
	if fu == 0 {
		goto bD
	}
	x = l0 + 1128
	fv = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if x == fv {
		goto bE
	}
bF:
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(b2))) = fw
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	aJ = l0 + 1104
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aJ == fx {
		goto bG
	}
bH:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if x == fy {
		goto bI
	}
bJ:
	b6 = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = b6
	fz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if fz == b6 {
		goto bK
	}
	m.StepsLeft = c - 1
	fA = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	aM = fA
J:
	if aM == 0 {
		Y = aH
		goto v
	}
	K = *(*int32)(unsafe.Add(a, uint32(k)))
	fB = *(*int32)(unsafe.Add(a, uint32(K)))
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(fB)+4)))
	if fC&48 != 0 {
		aP = K
		goto K
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(K)))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+4)))
	if fD&48 != 0 {
		r = K
		goto w
	}
	y = K
	b8 = b7
bL:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fE = *(*int32)(unsafe.Add(a, uint32(y)+8))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+4))
	if fF != 25437567 {
		r = y
		goto w
	}
	fG = *(*int32)(unsafe.Add(a, uint32(y&-1048576)+4))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+672))
	fI = *(*int32)(unsafe.Add(a, uint32(b8)))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	if fH == fJ {
		r = y
		goto w
	}
	l = *(*int32)(unsafe.Add(a, uint32(y+16)))
	if l == 0 {
		goto g
	}
	aN = l & -1048576
	fK = *(*int32)(unsafe.Add(a, uint32(aN)))
	if fK != 0 {
		goto g
	}
	b9 = aN - -64
	fL = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b9+int32(uint32(l)>>6)&16380-256)))))
	ca = int32(uint32(l) >> 3)
	if int32(uint32(fL)>>(uint(ca)%32))&1 != 0 {
		goto g
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN)+32))
	fM = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aO)+8))))
	if fM != 0 {
		goto bM
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(aO)+12))
	if fQ == 1 {
		goto g
	}
	ce = 1
	cf = ca&131071 + ce
	fR = 0
	fS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b9+int32(uint32(cf)>>3)&32764-256)))))
	if int32(uint32(fS)>>(uint(cf)%32))&ce == fR {
		goto g
	}
	m.StepsLeft = c - 1
	Fn3593(m, l)
	a = m.M
	c = m.StepsLeft
g:
	cg = *(*int32)(unsafe.Add(a, uint32(l)))
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(cg)+4)))
	if fT&48 == 0 {
		y = l
		b8 = cg
		goto bL
	}
	r = l
w:
	fU = *(*int32)(unsafe.Add(a, uint32(r)))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU)+4)))
	if fV&48 != 0 {
		aP = r
		goto K
	}
	fW = *(*int32)(unsafe.Add(a, uint32(r)+8))
	if fW == 25436536 {
		goto bN
	}
	aP = r
K:
	ch = 1
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(aP+16))))
	if fX&ch != 0 {
		Y = ch
		goto v
	}
bN:
	m.StepsLeft = c - 1
	fY = Fn1950(m, l0, k, b1, 2, b2)
	a = m.M
	c = m.StepsLeft
	Y = fY
v:
	fZ = *(*int32)(unsafe.Add(a, uint32(b)+148))
	f0 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f0
	f1 = *(*int32)(unsafe.Add(a, uint32(b)))
	f2 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(f1))) = f2
	ab = Y
	goto m
bO:
	m.StepsLeft = c - 1
	fo = m.T0[b0].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, bY, q, bW, bX)
	a = m.M
	c = m.StepsLeft
	fp = *(*int32)(unsafe.Add(a, uint32(b)))
	fq = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fq
	if fo != 0 {
		goto A
	}
	goto E
ag:
	b0 = *(*int32)(unsafe.Add(a, uint32(bZ)+12))
	if b0 != 0 {
		goto bO
	}
	goto ah
bD:
	aM = 0
	goto J
bE:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aI + 3816
	b3 = *(*int32)(unsafe.Add(a, uint32(aI)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = b3
	*(*int32)(unsafe.Add(a, uint32(b3))) = x
	*(*int32)(unsafe.Add(a, uint32(aI)+3820)) = x
	goto bF
bG:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aK + 3936
	b4 = *(*int32)(unsafe.Add(a, uint32(aK)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = b4
	*(*int32)(unsafe.Add(a, uint32(b4))) = aJ
	*(*int32)(unsafe.Add(a, uint32(aK)+3940)) = aJ
	goto bH
bI:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aL + 3816
	b5 = *(*int32)(unsafe.Add(a, uint32(aL)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = b5
	*(*int32)(unsafe.Add(a, uint32(b5))) = x
	*(*int32)(unsafe.Add(a, uint32(aL)+3820)) = x
	goto bJ
bK:
	aM = 1
	goto J
bM:
	fN = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	cb = 7
	cc = l & cb
	if cc == cb {
		goto bP
	}
	cd = cc
bQ:
	m.StepsLeft = c - 1
	Fn3508(m, fN, l&-8, cd)
	a = m.M
	c = m.StepsLeft
	goto g
bP:
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO<<2)+uint32(_consts[29])))
	cd = fP
	goto bQ
aa:
	gj = *(*int32)(unsafe.Add(a, uint32(aR)+4))
	cm = 7
	cn = n & cm
	if cn == cm {
		goto bR
	}
	co = cn
bS:
	m.StepsLeft = c - 1
	Fn3508(m, gj, n&-8, co)
	a = m.M
	c = m.StepsLeft
	goto c
bR:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	gl = *(*int32)(unsafe.Add(a, uint32(gk<<2)+uint32(_consts[29])))
	co = gl
	goto bS
p:
	gV = *(*int32)(unsafe.Add(a, uint32(k)))
	*(*int32)(unsafe.Add(a, uint32(b))) = X
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = gV
	gW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = gW
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = X
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = aZ
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 148
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = b
	m.StepsLeft = c - 1
	gX = Fn1989(m, l0, b+8, q, b+156)
	a = m.M
	c = m.StepsLeft
	gY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gZ = *(*int32)(unsafe.Add(a, uint32(b)+152))
	*(*int32)(unsafe.Add(a, uint32(gY))) = gZ
	g0 = *(*int32)(unsafe.Add(a, uint32(b)))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(g0))) = g1
	ab = gX
	goto m
ac:
	cu = *(*int32)(unsafe.Add(a, uint32(N)+8))
	gx = *(*int32)(unsafe.Add(a, uint32(cu)))
	gy = *(*int32)(unsafe.Add(a, uint32(gx)+132))
	m.StepsLeft = c - 1
	gz = m.T0[gy].(func(*base.Module, int32, int32) int32)(m, cu, N)
	a = m.M
	c = m.StepsLeft
	if gz == 0 {
		goto o
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+32))
	aZ = gA
	goto p
ad:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = aV
	m.StepsLeft = c - 1
	gG = Fn1950(m, l0, cw, aU, 1, 25355320)
	a = m.M
	c = m.StepsLeft
	aa = gG
	goto q
C:
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = Z
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gK = *(*int32)(unsafe.Add(a, uint32(Z)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)))
	O = *(*int32)(unsafe.Add(a, uint32(gL)+4))
	gM = *(*int32)(unsafe.Add(a, uint32(O)+792))
	*(*int32)(unsafe.Add(a, uint32(O)+792)) = gM + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = O
	gN = *(*int32)(unsafe.Add(a, uint32(O)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = gN
	gO = *(*int32)(unsafe.Add(a, uint32(O)))
	m.StepsLeft = c - 1
	gP = Fn1079(m, gO, l0, aU)
	a = m.M
	c = m.StepsLeft
	if gP != 0 {
		goto bT
	}
	aX = 0
bU:
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = aW
	if aW != 0 {
		goto bV
	}
	cy = 0
bW:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = cy
	if aY == 0 {
		aa = aX
		goto q
	}
	gS = *(*int32)(unsafe.Add(a, uint32(aY)+792))
	*(*int32)(unsafe.Add(a, uint32(aY)+792)) = gS - 1
	aa = aX
	goto q
bT:
	m.StepsLeft = c - 1
	gQ = Fn1950(m, l0, cw, aU, 1, 25355320)
	a = m.M
	c = m.StepsLeft
	aX = gQ
	goto bU
bV:
	gR = *(*int32)(unsafe.Add(a, uint32(aW)+4))
	cy = gR
	goto bW
V:
	g8 = *(*int32)(unsafe.Add(a, uint32(o)+16))
	hS = *(*int64)(unsafe.Add(a, uint32(o)+32))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = hS
	hT = *(*int64)(unsafe.Add(a, uint32(o)+40))
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = hT
	g9 = *(*int32)(unsafe.Add(a, uint32(o)+48))
	ha = *(*int32)(unsafe.Add(a, uint32(o)+56))
	hU = *(*int64)(unsafe.Add(a, uint32(o)+72))
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = hU
	hV = *(*int64)(unsafe.Add(a, uint32(o)+80))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = hV
	m.StepsLeft = c - 1
	Fn2035(m, A, g8, ac, h+24, g9, ha, h+16, h+8)
	a = m.M
	c = m.StepsLeft
	hW = int64(*(*uint32)(unsafe.Add(a, uint32(o)+24)))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = hW | -541165879296
	m.StepsLeft = c - 1
	Fn1121(m, A, 9, ac)
	a = m.M
	c = m.StepsLeft
	hX = *(*int64)(unsafe.Add(a, uint32(o)+64))
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = hX
	m.StepsLeft = c - 1
	Fn1121(m, A, 10, ac)
	a = m.M
	c = m.StepsLeft
	goto W
X:
	cA = cz
	cB = 0
	cC = Q
	goto Y
O:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = a1 + 3816
	cE = *(*int32)(unsafe.Add(a, uint32(a1)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cE
	*(*int32)(unsafe.Add(a, uint32(cE))) = B
	*(*int32)(unsafe.Add(a, uint32(a1)+3820)) = B
	goto P
Q:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	a3 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = a3 + 3936
	cF = *(*int32)(unsafe.Add(a, uint32(a3)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = cF
	*(*int32)(unsafe.Add(a, uint32(cF))) = a2
	*(*int32)(unsafe.Add(a, uint32(a3)+3940)) = a2
	goto R
S:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = a4 + 3816
	cG = *(*int32)(unsafe.Add(a, uint32(a4)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cG
	*(*int32)(unsafe.Add(a, uint32(cG))) = B
	*(*int32)(unsafe.Add(a, uint32(a4)+3820)) = B
	goto T
U:
	m.StepsLeft = c - 1
	ht = Fn5615(m, l0)
	a = m.M
	c = m.StepsLeft
	if ht == 0 {
		P = cH
		goto k
	}
	goto z
	goto z
}
func Fn2219(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var p, c, h, K, z, g, bd, d, A, bV, ak, al, B, bW, am, dD int32
	var an, dE, bX, dF, dG, bY, dH, dI, dJ, dK, L, bZ, be, b0, b1, ao int32
	var ap, b2, aq, b3, ar, as, dL, dM, b4, b5, N, O, dN, dO, b6, b7 int32
	var b8, b9, q, bf, dP, bg, at, ca, au, bh, P, bi, av, C, cb, aw int32
	var dQ, ax, dR, bj, dS, dT, bk, dU, dV, cc, dW, dX, cd, bl, ce, cf int32
	var ay, cg, az, aA, ch, aB, aC, dY, dZ, ci, cj, Q, R, S, d0, d1 int32
	var T, aD, ck, cl, cm, d2, cn, d3, co, D, cp, bm, d4, bn, U, cq int32
	var aE, cr, cs, ct, r, bo, aF, E, cu, aG, d5, aH, d6, cv, d7, d8 int32
	var cw, d9, ea, eb, ec, V, cx, aI, cy, aJ, aK, cz, aL, cA, aM, aN int32
	var ed, ee, cB, cC, W, X, ef, eg, aO, aP, bp, eh, e, Y, Z, aa int32
	var bq, br, F, ei, ej, cD, bs, cE, cF, cG, ek, el, em, cH, cI, cJ int32
	var bt, bu, k, l, bv, cK, cL, cM, en, eo, cN, cO, cP, cQ, bw, ep int32
	var bx, eq, by, bz, cR, cS, cT, s, ab, t, f, u, er, es, cU, aQ int32
	var bA, cV, bB, G, cW, et, eu, bC, cX, n, cY, cZ, c0, bD, c1, aR int32
	var bE, ev, c2, c3, c4, ew, bF, c5, v, i, j, aS, c6, c7, c8, ex int32
	var c9, da, db, w, ac, bG, bH, aT, H, dc, aU, ey, aV, ez, bI, eA int32
	var eB, bJ, eC, eD, dd, eE, eF, de, aW, df, aX, aY, dg, aZ, dh, a0 int32
	var a1, eG, eH, di, dj, ad, ae, af, eI, eJ, eK, eL, dk, bK, a2, bL int32
	var eM, dl, dm, dn, eN, bM, ag, x, y, a3, do, dp, dq, bN, eO, dr int32
	var ds, I, dt, bO, bP, o, bQ, bR, a4, J, du, a5, eP, a6, eQ, bS int32
	var eR, eS, bT, eT, eU, dv, eV, eW, ah, dw, a7, dx, a8, a9, dy, ba int32
	var dz, bb, bc, eX, eY, dA, dB, ai, aj, eZ, e0, e1, e2, dC, bU int32
	var e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff, fg, fh, fi int64
	var fj, fk, fl, fm, fn, fo int64
	if l4 == 0 {
		goto a
	}
	p = l0
	c = l1
	h = l2
	K = l3
	z = l4
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if base.B2i32(K <= l6)|base.B2i32(z <= l6) == 0 {
		goto x
	}
	if K <= z {
		goto y
	}
	if c == h {
		goto a
	}
	a2 = 0
z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = l5 + a2
	eM = 0
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(eM)
	dl = 1
	dm = bL + dl
	*(*int64)(unsafe.Add(a, uint32(dm))) = 0
	dn = c + a2
	fl = *(*int64)(unsafe.Add(a, uint32(dn+dl)))
	*(*int64)(unsafe.Add(a, uint32(dm))) = fl
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(dn))))
	*(*uint8)(unsafe.Add(a, uint32(bL))) = uint8(eN)
	bM = a2 + 9
	if c+bM != h {
		a2 = bM
		goto z
	}
	ag = c
	x = h
	y = l5 + bM
A:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if p == ag {
		goto B
	}
	ds = 8
	I = ag - ds
	dt = 9
	bO = ag - dt
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	o = y - ds
	bQ = y - dt
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	if uint32(bP) < uint32(bR) {
		goto C
	}
	a4 = bR
D:
	if 4 <= uint32(a4) {
		goto E
	}
	a8 = I
	a9 = o
	dy = o
F:
	ba = o + a4
	if ba == a9 {
		ai = a8
		aj = ba
		goto e
	}
	dz = ba - dy
	bb = a8
	bc = a9
G:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	if eX != eY {
		goto H
	}
	dA = 1
	dB = bc + dA
	if dB != ba {
		bb = bb + dA
		bc = dB
		goto G
	}
	ai = a8 + dz
	aj = a9 + dz
e:
	if ai == I+bP {
		goto m
	}
	if o+bR != aj {
		goto I
	}
n:
	fn = *(*int64)(unsafe.Add(a, uint32(I)))
	*(*int64)(unsafe.Add(a, uint32(x-8))) = fn
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(bO))))
	*(*uint8)(unsafe.Add(a, uint32(x-9))) = uint8(e1)
	dC = bO
	bU = y
J:
	if l5 != bU {
		ag = dC
		x = x - 9
		y = bU
		goto A
	}
a:
	m.StepsLeft = b
	return
x:
	if K == 0 {
		goto a
	}
	g = c + 1
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	d = p
	A = K
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bV = d + 1
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(d))))
	if uint32(ak) < uint32(bd) {
		goto L
	}
	al = bd
M:
	if 4 <= uint32(al) {
		goto N
	}
	ao = bV
	ap = g
	b2 = g
O:
	aq = al + g
	if aq == ap {
		N = ao
		O = aq
		goto f
	}
	b3 = aq - b2
	ar = ao
	as = ap
P:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(as))))
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(ar))))
	if dL != dM {
		goto Q
	}
	b4 = 1
	b5 = as + b4
	if b5 != aq {
		ar = ar + b4
		as = b5
		goto P
	}
	N = ao + b3
	O = ap + b3
f:
	if N != bV+ak {
		goto R
	}
S:
	b6 = A - 1
	if b6 != 0 {
		d = d + 9
		A = b6
		goto K
	}
	goto a
T:
	if A < z {
		goto U
	}
	if A == 1 {
		goto V
	}
	co = base.I32_div_s(A, int32(2))
	D = d + co*9
	if c == h {
		goto W
	}
	cp = D + 1
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(D))))
	d4 = base.I32_div_s(h-c, int32(9))
	bn = d4
	U = 0
X:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cq = 1
	aE = int32(uint32(bn) >> (uint(cq) % 32))
	cr = aE * 9
	cs = cr + U
	ct = c + cs
	r = ct + cq
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(ct))))
	if uint32(bm) < uint32(bo) {
		goto Y
	}
	aF = bo
Z:
	if 4 <= uint32(aF) {
		goto aa
	}
	aJ = cp
	aK = r
	cz = r
ab:
	aL = aF + r
	if aL == aK {
		W = aJ
		X = aL
		goto g
	}
	cA = aL - cz
	aM = aJ
	aN = aK
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(aN))))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	if ed != ee {
		goto ad
	}
	cB = 1
	cC = aN + cB
	if cC != aL {
		aM = aM + cB
		aN = cC
		goto ac
	}
	W = aJ + cA
	X = aK + cA
g:
	if W == cp+bm {
		aO = U
		aP = aE
		goto o
	}
	if X == r+bo {
		goto p
	}
	ef = int32(*(*int8)(unsafe.Add(a, uint32(X))))
	eg = int32(*(*int8)(unsafe.Add(a, uint32(W))))
	if ef < eg {
		goto p
	}
	aO = U
	aP = aE
o:
	if aP != 0 {
		bn = aP
		U = aO
		goto X
	}
	bp = aO
ae:
	eh = base.I32_div_u_s(bp, int32(9))
	e = D
	Y = eh
	Z = bp
	aa = co
af:
	bq = z - Y
	br = A - aa
	F = c + Z
	if c == e {
		n = F
		goto b
	}
	if Z == 0 {
		n = e
		goto b
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(e)+1))
	e6 = *(*int64)(unsafe.Add(a, uint32(g)))
	*(*int64)(unsafe.Add(a, uint32(e)+1)) = e6
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(e))) = uint8(ej)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ei)
	*(*int64)(unsafe.Add(a, uint32(g))) = e5
	cD = 9
	bs = e + cD
	if Z == cD {
		goto ag
	}
	cE = 9
	cF = c + cE
	cG = Z - 18
	ek = base.I32_div_u_s(cG, cE)
	if ek&1 != 0 {
		goto ah
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(e)+10))
	e8 = *(*int64)(unsafe.Add(a, uint32(c)+10))
	*(*int64)(unsafe.Add(a, uint32(e)+10)) = e8
	el = int32(*(*uint8)(unsafe.Add(a, uint32(e)+9)))
	em = int32(*(*uint8)(unsafe.Add(a, uint32(c)+9)))
	*(*uint8)(unsafe.Add(a, uint32(e)+9)) = uint8(em)
	*(*uint8)(unsafe.Add(a, uint32(c)+9)) = uint8(el)
	*(*int64)(unsafe.Add(a, uint32(c)+10)) = e7
	if c == bs {
		goto ai
	}
	cH = c
aj:
	cI = 18
	cJ = c + cI
	bt = e + cI
	bu = cH
ak:
	if uint32(cG) < 9 {
		s = bt
		ab = bu
		goto q
	}
	k = cJ
	l = bt
	bv = bu
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cK = 1
	cL = l + cK
	e9 = *(*int64)(unsafe.Add(a, uint32(cL)))
	cM = k + cK
	fa = *(*int64)(unsafe.Add(a, uint32(cM)))
	*(*int64)(unsafe.Add(a, uint32(cL))) = fa
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(eo)
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(en)
	*(*int64)(unsafe.Add(a, uint32(cM))) = e9
	cN = 10
	cO = l + cN
	fb = *(*int64)(unsafe.Add(a, uint32(cO)))
	cP = k + cN
	fc = *(*int64)(unsafe.Add(a, uint32(cP)))
	*(*int64)(unsafe.Add(a, uint32(cO))) = fc
	cQ = 9
	bw = l + cQ
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(bw))))
	bx = k + cQ
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(bx))))
	*(*uint8)(unsafe.Add(a, uint32(bw))) = uint8(eq)
	*(*uint8)(unsafe.Add(a, uint32(bx))) = uint8(ep)
	*(*int64)(unsafe.Add(a, uint32(cP))) = fb
	if l == bv {
		goto am
	}
	by = bv
an:
	if bw == by {
		goto ao
	}
	bz = by
ap:
	cR = 18
	cS = l + cR
	cT = k + cR
	if cT != F {
		k = cT
		l = cS
		bv = bz
		goto al
	}
	s = cS
	ab = bz
q:
	if s == ab {
		n = s
		goto b
	}
	t = s
	f = ab
	u = ab
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = *(*int64)(unsafe.Add(a, uint32(t)+1))
	fe = *(*int64)(unsafe.Add(a, uint32(u)+1))
	*(*int64)(unsafe.Add(a, uint32(t)+1)) = fe
	er = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	es = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(es)
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(er)
	*(*int64)(unsafe.Add(a, uint32(u)+1)) = fd
	cU = 9
	aQ = t + cU
	bA = u + cU
	if F != bA {
		goto aq
	}
	if aQ == f {
		n = s
		goto b
	}
	bB = f + 9
	G = aQ
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = G + 1
	ff = *(*int64)(unsafe.Add(a, uint32(cW)))
	fg = *(*int64)(unsafe.Add(a, uint32(f)+1))
	*(*int64)(unsafe.Add(a, uint32(cW))) = fg
	et = int32(*(*uint8)(unsafe.Add(a, uint32(G))))
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	*(*uint8)(unsafe.Add(a, uint32(G))) = uint8(eu)
	*(*uint8)(unsafe.Add(a, uint32(f))) = uint8(et)
	*(*int64)(unsafe.Add(a, uint32(f)+1)) = ff
	bC = G + 9
	if bB != F {
		goto as
	}
	if bC != f {
		G = bC
		goto ar
	}
	n = s
b:
	if Y+aa < br+bq {
		goto at
	}
	m.StepsLeft = b - 1
	Fn2219(m, n, F, h, br, bq, l5, l6)
	a = m.M
	b = m.StepsLeft
	cY = d
	cZ = n
	c0 = aa
	bD = Y
	c1 = e
au:
	if bD != 0 {
		p = cY
		c = c1
		h = cZ
		K = c0
		z = bD
		goto w
	}
	goto a
L:
	al = ak
	goto M
N:
	B = 0
	bW = al
av:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	am = B + g
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(am))))
	an = d + B
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(an+1))))
	if dD != dE {
		L = 0
		goto h
	}
	bX = 1
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(am+bX))))
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(an+2))))
	if dF != dG {
		L = bX
		goto h
	}
	bY = 2
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(am+bY))))
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(an+3))))
	if dH != dI {
		L = bY
		goto h
	}
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(am+3))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(an+4))))
	if dJ == dK {
		goto aw
	}
	L = 3
h:
	N = d + L + B + 1
	O = g + L + B
	goto f
ax:
	b1 = be + g
	ao = d + be + 1
	ap = b1
	b2 = b1
	goto O
aw:
	bZ = 4
	be = B + bZ
	b0 = bW - bZ
	if 3 < uint32(b0) {
		B = be
		bW = b0
		goto av
	}
	goto ax
Q:
	N = ar
	O = as
	goto f
s:
	goto T
R:
	if O == g+bd {
		goto s
	}
	dN = int32(*(*int8)(unsafe.Add(a, uint32(O))))
	dO = int32(*(*int8)(unsafe.Add(a, uint32(N))))
	if dN < dO {
		goto s
	}
	goto S
U:
	b7 = base.I32_div_s(z, int32(2))
	b8 = b7 * 9
	if d == c {
		goto ay
	}
	b9 = c + b8
	q = b9 + 1
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	dP = base.I32_div_s(c-d, int32(9))
	bg = dP
	at = d
az:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ca = 1
	au = int32(uint32(bg) >> (uint(ca) % 32))
	bh = at + au*9
	P = bh + ca
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(bh))))
	if uint32(bi) < uint32(bf) {
		goto aA
	}
	av = bf
aB:
	if uint32(av) < 4 {
		goto aC
	}
	C = 0
	cb = av
aD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aw = C + q
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	ax = P + C
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(ax))))
	if dQ != dR {
		Q = 0
		goto c
	}
	bj = 1
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(aw+bj))))
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(ax+bj))))
	if dS != dT {
		Q = bj
		goto c
	}
	bk = 2
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(aw+bk))))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(ax+bk))))
	if dU != dV {
		Q = bk
		goto c
	}
	cc = 3
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(aw+cc))))
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(ax+cc))))
	if dW != dX {
		goto aE
	}
	cd = 4
	bl = C + cd
	ce = cb - cd
	if 3 < uint32(ce) {
		C = bl
		cb = ce
		goto aD
	}
	cf = bl + q
	ay = P + bl
	cg = cf
	az = cf
aF:
	aA = av + q
	if az == aA {
		R = ay
		S = aA
		goto i
	}
	ch = aA - cg
	aB = ay
	aC = az
aG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(aC))))
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(aB))))
	if dY != dZ {
		goto aH
	}
	ci = 1
	cj = aC + ci
	if cj != aA {
		aB = aB + ci
		aC = cj
		goto aG
	}
	R = ay + ch
	S = az + ch
i:
	if R == P+bi {
		goto t
	}
	if S == q+bf {
		T = at
		aD = au
		goto u
	}
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(S))))
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(R))))
	if d1 <= d0 {
		goto t
	}
	T = at
	aD = au
u:
	if aD != 0 {
		bg = aD
		at = T
		goto az
	}
	ck = T
	cl = T
	cm = d
aI:
	d2 = base.I32_div_s(ck-cm, int32(9))
	e = cl
	Y = b7
	Z = b8
	aa = d2
	goto af
ay:
	ck = c
	cl = d
	cm = c
	goto aI
c:
	R = P + Q + C
	S = Q + q + C
	goto i
aE:
	Q = 3
	goto c
aA:
	av = bi
	goto aB
aC:
	ay = P
	cg = q
	az = q
	goto aF
aH:
	R = aB
	S = aC
	goto i
t:
	T = bh + 9
	aD = bg + (au ^ -1)
	goto u
V:
	e3 = *(*int64)(unsafe.Add(a, uint32(d)+1))
	cn = c + 1
	e4 = *(*int64)(unsafe.Add(a, uint32(cn)))
	*(*int64)(unsafe.Add(a, uint32(d)+1)) = e4
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	*(*uint8)(unsafe.Add(a, uint32(d))) = uint8(d3)
	*(*uint8)(unsafe.Add(a, uint32(c))) = uint8(ak)
	*(*int64)(unsafe.Add(a, uint32(cn))) = e3
	m.StepsLeft = b
	return
W:
	bp = 0
	goto ae
Y:
	aF = bm
	goto Z
aa:
	E = 0
	cu = aF
aJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aG = E + r
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(aG))))
	aH = E + D
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(aH+1))))
	if d5 != d6 {
		V = 0
		goto j
	}
	cv = 1
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+cv))))
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(aH+2))))
	if d7 != d8 {
		V = cv
		goto j
	}
	cw = 2
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(aG+cw))))
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(aH+3))))
	if d9 != ea {
		V = cw
		goto j
	}
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(aG+3))))
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(aH+4))))
	if eb == ec {
		goto aK
	}
	V = 3
j:
	W = V + D + E + 1
	X = r + V + E
	goto g
aL:
	aJ = aI + D + 1
	aK = aI + r
	cz = U + g + cr + aI
	goto ab
aK:
	cx = 4
	aI = E + cx
	cy = cu - cx
	if 3 < uint32(cy) {
		E = aI
		cu = cy
		goto aJ
	}
	goto aL
ad:
	W = aM
	X = aN
	goto g
p:
	aO = cs + 9
	aP = bn + (aE ^ -1)
	goto o
ag:
	s = bs
	ab = c
	goto q
ah:
	cJ = cF
	bt = bs
	bu = c
	goto ak
ai:
	cH = cF
	goto aj
am:
	by = k
	goto an
ao:
	bz = bx
	goto ap
aq:
	if aQ == f {
		goto aM
	}
	cV = f
aN:
	t = aQ
	f = cV
	u = bA
	goto r
aM:
	cV = bA
	goto aN
as:
	if bC == f {
		goto aO
	}
	cX = f
aP:
	t = G + 9
	f = cX
	u = bB
	goto r
aO:
	cX = bB
	goto aP
at:
	m.StepsLeft = b - 1
	Fn2219(m, d, e, n, aa, Y, l5, l6)
	a = m.M
	b = m.StepsLeft
	cY = n
	cZ = h
	c0 = br
	bD = bq
	c1 = F
	goto au
y:
	if p == c {
		goto a
	}
	aR = 0
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = l5 + aR
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(ev)
	c2 = 1
	c3 = bE + c2
	*(*int64)(unsafe.Add(a, uint32(c3))) = 0
	c4 = p + aR
	fh = *(*int64)(unsafe.Add(a, uint32(c4+c2)))
	*(*int64)(unsafe.Add(a, uint32(c3))) = fh
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c4))))
	*(*uint8)(unsafe.Add(a, uint32(bE))) = uint8(ew)
	bF = aR + 9
	if p+bF != c {
		aR = bF
		goto aQ
	}
	c5 = l5 + bF
	v = p
	i = c
	j = l5
aR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if i == h {
		goto aS
	}
	db = 1
	w = i + db
	ac = j + db
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if uint32(bG) < uint32(bH) {
		goto aT
	}
	aT = bH
aU:
	if uint32(aT) < 4 {
		goto aV
	}
	H = 0
	dc = aT
aW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aU = w + H
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	aV = ac + H
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(aV))))
	if ey != ez {
		ad = 0
		goto d
	}
	bI = 1
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(aU+bI))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(aV+bI))))
	if eA != eB {
		ad = bI
		goto d
	}
	bJ = 2
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(aU+bJ))))
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(aV+bJ))))
	if eC != eD {
		ad = bJ
		goto d
	}
	dd = 3
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(aU+dd))))
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(aV+dd))))
	if eE != eF {
		goto aX
	}
	de = 4
	aW = H + de
	df = dc - de
	if 3 < uint32(df) {
		H = aW
		dc = df
		goto aW
	}
	aX = ac + aW
	aY = w + aW
	dg = i + aW + 1
aY:
	aZ = w + aT
	if aZ == aY {
		ae = aX
		af = aZ
		goto k
	}
	dh = aZ - dg
	a0 = aX
	a1 = aY
aZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(a1))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if eG != eH {
		goto a0
	}
	di = 1
	dj = a1 + di
	if dj != aZ {
		a0 = a0 + di
		a1 = dj
		goto aZ
	}
	ae = aX + dh
	af = dh + aY
k:
	if ae == ac+bG {
		goto v
	}
	if w+bH != af {
		goto a1
	}
a2:
	fj = *(*int64)(unsafe.Add(a, uint32(i+1)))
	*(*int64)(unsafe.Add(a, uint32(v)+1)) = fj
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(eK)
	dk = i + 9
	bK = j
a3:
	if bK != c5 {
		v = v + 9
		i = dk
		j = bK
		goto aR
	}
	goto a
aS:
	aS = 0
a4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c6 = v + aS
	c7 = 1
	c8 = j + aS
	fi = *(*int64)(unsafe.Add(a, uint32(c8+c7)))
	*(*int64)(unsafe.Add(a, uint32(c6+c7))) = fi
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(c8))))
	*(*uint8)(unsafe.Add(a, uint32(c6))) = uint8(ex)
	c9 = 9
	da = aS + c9
	if c5-9 != j+da-c9 {
		aS = da
		goto a4
	}
	goto a
d:
	ae = ad + ac + H
	af = w + ad + H
	goto k
aX:
	ad = 3
	goto d
aT:
	aT = bG
	goto aU
aV:
	aX = ac
	aY = w
	dg = w
	goto aY
a0:
	ae = a0
	af = a1
	goto k
v:
	fk = *(*int64)(unsafe.Add(a, uint32(j+1)))
	*(*int64)(unsafe.Add(a, uint32(v)+1)) = fk
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(eL)
	dk = i
	bK = j + 9
	goto a3
a1:
	eI = int32(*(*int8)(unsafe.Add(a, uint32(af))))
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(ae))))
	if eJ <= eI {
		goto v
	}
	goto a2
B:
	a3 = 0
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	do = x + a3
	dp = 8
	dq = a3 + y
	fm = *(*int64)(unsafe.Add(a, uint32(dq-dp)))
	*(*int64)(unsafe.Add(a, uint32(do-dp))) = fm
	bN = 9
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(dq-bN))))
	*(*uint8)(unsafe.Add(a, uint32(do-bN))) = uint8(eO)
	dr = a3 - bN
	if y+dr != l5 {
		a3 = dr
		goto a5
	}
	goto a
C:
	a4 = bP
	goto D
E:
	J = 0
	du = a4
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a5 = o + J
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	a6 = I + J
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(a6))))
	if eP != eQ {
		ah = 0
		goto l
	}
	bS = 1
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(a5+bS))))
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(a6+bS))))
	if eR != eS {
		ah = bS
		goto l
	}
	bT = 2
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(a5+bT))))
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(a6+bT))))
	if eT != eU {
		ah = bT
		goto l
	}
	dv = 3
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(a5+dv))))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(a6+dv))))
	if eV == eW {
		goto a7
	}
	ah = 3
l:
	ai = I + ah + J
	aj = o + ah + J
	goto e
a8:
	a8 = I + a7
	a9 = o + a7
	dy = y + a7 - 8
	goto F
a7:
	dw = 4
	a7 = J + dw
	dx = du - dw
	if 3 < uint32(dx) {
		J = a7
		du = dx
		goto a6
	}
	goto a8
H:
	ai = bb
	aj = bc
	goto e
m:
	fo = *(*int64)(unsafe.Add(a, uint32(o)))
	*(*int64)(unsafe.Add(a, uint32(x-8))) = fo
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(bQ))))
	*(*uint8)(unsafe.Add(a, uint32(x-9))) = uint8(e2)
	dC = ag
	bU = bQ
	goto J
I:
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(aj))))
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(ai))))
	if e0 <= eZ {
		goto m
	}
	goto n
	goto n
}
func Fn2283(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var bZ, b, j, b0, b1, b2, av, b3, b4, b5, t, b6, b7, b8, b9, ca int32
	var h, cb, u, V, cc, cd, ce, aw, cf, ax, ay, cg, ch, ci, cj, az int32
	var aA, aB, aC, ck, cl, cm, aD, aE, cn, co, cp, cq, cr, cs, ct, cu int32
	var cv, cw, cx, W, cy, cz, cA, cB, cC, cD, cE, cF, aF, l, cG, aG int32
	var cH, cI, cJ, cK, aH, cL, cM, v, cN, aI, w, aJ, cO, cP, cQ, cR int32
	var cS, cT, cU, cV, X, F, x, aK, y, G, cW, Y, cX, cY, cZ, c0 int32
	var c1, c2, c3, c4, c5, c6, f, aL, p, aM, c7, c8, aN, Z, aa, ab int32
	var aO, c9, da, db, dc, dd, de, df, dg, n, dh, di, dj, H, ac, dk int32
	var aP, aQ, aR, dl, dm, dn, do, aS, aT, I, dp, dq, dr, e, ds, dt int32
	var du, dv, dw, dx, dy, dz, aU, dA, aV, dB, dC, dD, dE, dF, dG, dH int32
	var dI, dJ, dK, dL, dM, i, J, dN, dO, K, aW, dP, aX, dQ, dR, dS int32
	var ad, q, dT, dU, L, aY, aZ, z, N, dV, ae, dW, dX, dY, dZ, d0 int32
	var d1, d2, d3, d4, d5, a0, O, A, a1, a2, B, P, d6, af, d7, d8 int32
	var d9, ea, eb, ec, ed, ee, ef, eg, g, a3, r, a4, eh, ei, a5, ag int32
	var ah, ai, a6, ej, ek, el, em, en, eo, ep, aj, eq, er, a7, es, et int32
	var a8, eu, ev, ew, ex, ey, ez, a9, ba, eA, Q, R, eB, bb, eC, eD int32
	var eE, bc, eF, bd, be, S, eG, eH, eI, bf, bg, eJ, eK, eL, eM, eN int32
	var eO, eP, eQ, eR, eS, bh, eT, eU, eV, bi, eW, eX, bj, bk, eY, eZ int32
	var e0, bl, bm, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, bn int32
	var fd, fe, ff, bo, bp, bq, fg, fh, fi, fj, br, bs, bt, fk, s, bu int32
	var fl, d, fm, C, fn, fo, fp, bv, fq, fr, T, bw, fs, ft, fu, fv int32
	var bx, by, ak, fw, bz, fx, D, fy, fz, fA, bA, E, U, fB, al, fC int32
	var fD, fE, fF, fG, fH, fI, fJ, fK, fL, am, fM, fN, bB, fO, fP, bC int32
	var fQ, fR, fS, fT, an, fU, fV, ao, fW, fX, ap, fY, fZ, f0 int32
	var aq, f1, bD, bE, f2, f3, ar, bF, f4, bG, bH, as, bI, bJ, at, f5 int64
	var k, o, bK, bL, bM, bN, bO, bP, au, f6, bQ, bR, bS, f7, f8, f9 int64
	var bT, bU, ga, bV, bW, bX, bY, gb int64
	_, _, _ = b4, b7, fY
	bZ = m.G0
	b = bZ - 144
	m.G0 = b
	j = *(*int32)(unsafe.Add(a, uint32(l0)+76))
	*(*int32)(unsafe.Add(a, uint32(b)+108)) = j
	if j != 0 {
		goto C
	}
D:
	aq = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	h = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+104)) = 0
	cb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 96
	*(*int32)(unsafe.Add(a, uint32(b)+100)) = cb
	u = l2 + 16
	if l1 != 0 {
		goto E
	}
	V = 8637704
F:
	m.StepsLeft = c - 1
	cc = Fn2282(m, l0, V, b+95)
	a = m.M
	c = m.StepsLeft
	if cc == 0 {
		ao = 0
		goto o
	}
	if aq != -506806140923 {
		goto G
	}
	f3 = *(*int64)(unsafe.Add(a, uint32(u+l1<<3)))
	*(*uint32)(unsafe.Add(a, uint32(b)+104)) = uint32(f3)
i:
	aF = b + 104
	ar = *(*int64)(unsafe.Add(a, uint32(V)))
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = ar
	l = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = l
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	aG = b + 72
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = aG
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cG
	if ar&-4294967296 != -498216206336 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*uint32)(unsafe.Add(a, uint32(b)+120)) = uint32(ar)
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = cH
	m.StepsLeft = c - 1
	cI = Fn1120(m, l0, b+120, b+68)
	a = m.M
	c = m.StepsLeft
	cJ = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cK = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	aH = 0
	if cI == aH {
		an = aH
		goto p
	}
	cL = *(*int32)(unsafe.Add(a, uint32(b)+68))
	if cL != 5 {
		goto I
	}
	v = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = v
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = h
	cN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aI = 24
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + aI
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cN
	w = l0 + aI
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = w
	aJ = 0
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aJ
	cO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = cO
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = l0 + 36
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aJ
	cP = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = cP
	cQ = *(*int32)(unsafe.Add(a, uint32(v)))
	cR = *(*int32)(unsafe.Add(a, uint32(cQ)))
	cS = *(*int32)(unsafe.Add(a, uint32(cR)))
	if cS == 25457472 {
		goto J
	}
	m.StepsLeft = c - 1
	dg = Fn5067(m, l0, b+32)
	a = m.M
	c = m.StepsLeft
	n = dg
q:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = n
	if n == 0 {
		goto K
	}
	dh = *(*int32)(unsafe.Add(a, uint32(n)))
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = dh
	di = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	dj = *(*int32)(unsafe.Add(a, uint32(n&-1048576)+32))
	if di != dj {
		goto L
	}
M:
	H = int32(*(*uint8)(unsafe.Add(a, uint32(n)+28)))
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	ac = 0
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = ac
	dk = *(*int32)(unsafe.Add(a, uint32(h)))
	aP = b + 56
	*(*int32)(unsafe.Add(a, uint32(h))) = aP
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = dk
	aQ = b - -64
	if aq != -506806140923 {
		goto r
	}
	aR = *(*int32)(unsafe.Add(a, uint32(u+l1<<3)))
	dl = *(*int32)(unsafe.Add(a, uint32(l2)))
	if aR == dl {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = aR
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = aP
	m.StepsLeft = c - 1
	dm = Fn6852(m, l0, b+120, 11, aQ)
	a = m.M
	c = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(b)+112))
	do = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(dn))) = do
	aS = 0
	if dm == aS {
		a7 = aS
		goto N
	}
r:
	aT = 0
	m.StepsLeft = c - 1
	I = Fn5544(m, l0, aT, aQ, aF)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = I
	dp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = dp
	if I == aT {
		aj = ac
		goto s
	}
	if uint32(l1) < 2 {
		goto O
	}
	bI = *(*int64)(unsafe.Add(a, uint32(l2)+24))
	bJ = bI & -4294967296
	if bJ == -523986010112 {
		goto P
	}
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+55)) = uint8(dq)
	if bJ == -489626271744 {
		goto Q
	}
	dr = m.G0
	e = dr - 16
	m.G0 = e
	at = *(*int64)(unsafe.Add(a, uint32(l2+24)))
	if at&-4294967296 == -498216206336 {
		goto R
	}
	k = at
S:
	o = k & -4294967296
	if o != -541165879296 {
		goto T
	}
	m.StepsLeft = c - 1
	dw = Fn1778(m, l0, base.I32_wrap_i64(k), 0)
	a = m.M
	c = m.StepsLeft
	i = dw
a:
	m.G0 = e + 16
	J = i
U:
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = w
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = J
	dN = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*int32)(unsafe.Add(a, uint32(w))) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = dN
	if J == 0 {
		goto j
	}
	m.StepsLeft = c - 1
	dO = Fn5556(m, l0, J, b+55)
	a = m.M
	c = m.StepsLeft
	if dO == 0 {
		goto j
	}
	K = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	if K != H {
		goto V
	}
W:
	if (K^H)&144 != 0 {
		goto X
	}
	aX = K
Y:
	dQ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	dR = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dR
	dS = *(*int32)(unsafe.Add(a, uint32(b)+120))
	ad = aX
	q = dS
t:
	dT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dU = m.G0
	L = dU - 16
	m.G0 = L
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = -523986010112
	m.StepsLeft = c - 1
	Fn1121(m, q, 3, L+8)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn5546(m, q, dT)
	a = m.M
	c = m.StepsLeft
	aY = q + 32
	bK = -541165879296
	bL = *(*int64)(unsafe.Add(a, uint32(aY)))
	if bL&-4294967296 != bK {
		goto Z
	}
	bM = bL & 4294967040
aa:
	*(*int64)(unsafe.Add(a, uint32(aY))) = base.I64_extend_i32_u(ad)&255 | bM | -541165879296
	aZ = q + 16
	bN = *(*int64)(unsafe.Add(a, uint32(aZ)))
	if uint64(bN) < 18446743571198377984 {
		goto d
	}
	z = base.I32_wrap_i64(bN)
	N = z & -1048576
	dV = *(*int32)(unsafe.Add(a, uint32(N)))
	if dV != 0 {
		goto d
	}
	ae = *(*int32)(unsafe.Add(a, uint32(N)+32))
	dW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ae)+8))))
	if dW == 0 {
		goto d
	}
	dX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(N+int32(uint32(z)>>6)&16380-192)))))
	if int32(uint32(dX)>>(uint(int32(uint32(z)>>3))%32))&1 != 0 {
		goto d
	}
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+16)))
	if dY == 1 {
		goto ab
	}
ac:
	d3 = *(*int32)(unsafe.Add(a, uint32(ae)+4))
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(z&-4096)+4)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4<<2)+uint32(_consts[29])))
	m.StepsLeft = c - 1
	Fn3508(m, d3, z, d5)
	a = m.M
	c = m.StepsLeft
d:
	*(*int64)(unsafe.Add(a, uint32(aZ))) = -541165879296
	m.G0 = L + 16
	a0 = *(*int32)(unsafe.Add(a, uint32(b)+140))
	if a0 != 0 {
		goto ad
	}
ae:
	f6 = int64(*(*uint32)(unsafe.Add(a, uint32(b)+120)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = f6 | -498216206336
	aj = 1
s:
	eq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	er = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(eq))) = er
	a7 = aj
N:
	es = *(*int32)(unsafe.Add(a, uint32(b)+56))
	et = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(es))) = et
	a8 = a7
af:
	eu = *(*int32)(unsafe.Add(a, uint32(b)+132))
	ev = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(eu))) = ev
	ew = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ex = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(ew))) = ex
	ey = *(*int32)(unsafe.Add(a, uint32(b)+24))
	ez = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ey))) = ez
	an = a8
p:
	fU = *(*int32)(unsafe.Add(a, uint32(b)+72))
	fV = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(fU))) = fV
	ao = an
o:
	fW = *(*int32)(unsafe.Add(a, uint32(b)+96))
	fX = *(*int32)(unsafe.Add(a, uint32(b)+100))
	*(*int32)(unsafe.Add(a, uint32(fW))) = fX
	ap = *(*int32)(unsafe.Add(a, uint32(b)+108))
	if ap != 0 {
		goto ag
	}
ah:
	m.G0 = b + 144
	m.StepsLeft = c
	return ao
C:
	b0 = 8465713
	b1 = 8453647
	b2 = b + 108
	av = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	b3 = *(*int32)(unsafe.Add(a, uint32(j)))
	if uint32(b3) <= uint32(av) {
		goto ai
	}
aj:
	b4 = 4
	b5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+4))))
	t = b5 + av*40
	b6 = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t))), uint32(b0))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t)+4)), uint32(b1))
	b7 = 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t)+8)), uint32(b2))
	b8 = 1376385
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t)+32)), uint32(b8))
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(t)+24)), uint32(b6))
	b9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)+8))))
	ca = b9 + 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(j)+8)), uint32(ca))
	goto D
ai:
	m.StepsLeft = c - 1
	Fn5250(m, j)
	a = m.M
	c = m.StepsLeft
	goto aj
E:
	V = u
	goto F
u:
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = a9
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l
	bQ = -523986010112
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = bQ
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bQ
	ba = b + 8
	*(*int32)(unsafe.Add(a, uint32(l))) = ba
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = b + 24
	Q = b + 16
	R = b + 32
	if eA == 1 {
		goto ak
	}
	f7 = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(b)+32)) = f7
	if uint32(l1) <= 1 {
		goto al
	}
	bn = l2 + 24
am:
	f8 = *(*int64)(unsafe.Add(a, uint32(bn)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = f8
an:
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	ff = *(*int32)(unsafe.Add(a, uint32(h)))
	bo = b + 132
	*(*int32)(unsafe.Add(a, uint32(h))) = bo
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = ff
	bp = b + 140
	if aq != -506806140923 {
		goto v
	}
	bq = *(*int32)(unsafe.Add(a, uint32(u+l1<<3)))
	fg = *(*int32)(unsafe.Add(a, uint32(l2)))
	if bq == fg {
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bq
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = bo
	m.StepsLeft = c - 1
	fh = Fn6852(m, l0, b+120, 11, bp)
	a = m.M
	c = m.StepsLeft
	fi = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fj = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(fi))) = fj
	br = 0
	if fh == br {
		bB = br
		goto ao
	}
v:
	bs = 0
	m.StepsLeft = c - 1
	bt = Fn5544(m, l0, bs, bp, aF)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+120)) = bt
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = fk
	if bt == bs {
		goto ap
	}
	s = 0
	bu = b + 120
	fl = m.G0
	d = fl - 32
	m.G0 = d
	fm = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = d + 20
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = s
	C = l0 + 24
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = C
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = fm
	f9 = int64(*(*uint32)(unsafe.Add(a, uint32(R)+4)))
	if f9<<32 == -523986010112 {
		goto aq
	}
	m.StepsLeft = c - 1
	bv = Fn6726(m, l0, R)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = bv
	if bv == 0 {
		D = s
		goto h
	}
ar:
	fq = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+19)) = uint8(fq)
	bT = *(*int64)(unsafe.Add(a, uint32(Q)))
	bU = bT & -4294967296
	if bU != -523986010112 {
		goto as
	}
	bx = 0
at:
	m.StepsLeft = c - 1
	by = Fn2281(m, l0, d+28, bx)
	a = m.M
	c = m.StepsLeft
	if by == 0 {
		D = s
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(bu)))
	ga = int64(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	fw = *(*int32)(unsafe.Add(a, uint32(d)+28))
	*(*int64)(unsafe.Add(a, uint32(d))) = -523986010112
	m.StepsLeft = c - 1
	Fn1121(m, ak, 3, d)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn5546(m, ak, fw)
	a = m.M
	c = m.StepsLeft
	bz = ak + 32
	bV = -541165879296
	bW = *(*int64)(unsafe.Add(a, uint32(bz)))
	if bW&-4294967296 != bV {
		goto au
	}
	bX = bW & 4294967040
av:
	*(*int64)(unsafe.Add(a, uint32(bz))) = ga | bX | -541165879296
	fx = *(*int32)(unsafe.Add(a, uint32(bu)))
	*(*int64)(unsafe.Add(a, uint32(d))) = base.I64_extend_i32_u(by) | -502511173632
	m.StepsLeft = c - 1
	Fn1121(m, fx, 3, d)
	a = m.M
	c = m.StepsLeft
	D = 1
h:
	fy = *(*int32)(unsafe.Add(a, uint32(d)+20))
	fz = *(*int32)(unsafe.Add(a, uint32(d)+24))
	*(*int32)(unsafe.Add(a, uint32(fy))) = fz
	m.G0 = d + 32
	if D == 0 {
		am = s
		goto w
	}
	fA = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bA = fA + 16
	bY = *(*int64)(unsafe.Add(a, uint32(bA)))
	if uint64(bY) < 18446743571198377984 {
		goto e
	}
	E = base.I32_wrap_i64(bY)
	U = E & -1048576
	fB = *(*int32)(unsafe.Add(a, uint32(U)))
	if fB != 0 {
		goto e
	}
	al = *(*int32)(unsafe.Add(a, uint32(U)+32))
	fC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(al)+8))))
	if fC == 0 {
		goto e
	}
	fD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(U+int32(uint32(E)>>6)&16380-192)))))
	if int32(uint32(fD)>>(uint(int32(uint32(E)>>3))%32))&1 != 0 {
		goto e
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(al)+16)))
	if fE == 1 {
		goto aw
	}
ax:
	fJ = *(*int32)(unsafe.Add(a, uint32(al)+4))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(E&-4096)+4)))
	fL = *(*int32)(unsafe.Add(a, uint32(fK<<2)+uint32(_consts[29])))
	m.StepsLeft = c - 1
	Fn3508(m, fJ, E, fL)
	a = m.M
	c = m.StepsLeft
e:
	*(*int64)(unsafe.Add(a, uint32(bA))) = -541165879296
	gb = int64(*(*uint32)(unsafe.Add(a, uint32(b)+120)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = gb | -498216206336
	am = 1
w:
	fM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(fM))) = fN
	bB = am
ao:
	fO = *(*int32)(unsafe.Add(a, uint32(b)+132))
	fP = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(fO))) = fP
	bC = bB
ay:
	fQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	fR = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(fQ))) = fR
	fS = *(*int32)(unsafe.Add(a, uint32(b)+24))
	fT = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(fS))) = fT
	an = bC
	goto p
j:
	eo = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ep = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(eo))) = ep
	aj = ac
	goto s
az:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
G:
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+95)))
	if cd != 1 {
		goto i
	}
	if 2 <= uint32(l1) {
		goto aA
	}
	if l1 == 0 {
		goto az
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = h
	bD = *(*int64)(unsafe.Add(a, uint32(u)))
	ce = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 8
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = ce
	aw = base.I32_wrap_i64(bD)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = aw
	cf = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	ax = b + 72
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ax
	ay = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = cf
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	ch = *(*int32)(unsafe.Add(a, uint32(cg)+uint32(_consts[4])))
	ci = *(*int32)(unsafe.Add(a, uint32(ch)+236))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = ay
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bD&4294967295 | -498216206336
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ax
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = ci
	cj = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 24
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cj
	az = b + 32
	aA = b + 120
	aB = b + 80
	aC = b + 16
	ck = *(*int32)(unsafe.Add(a, uint32(aw)))
	cl = *(*int32)(unsafe.Add(a, uint32(ck)))
	cm = *(*int32)(unsafe.Add(a, uint32(cl)))
	aD = *(*int32)(unsafe.Add(a, uint32(cm)+20))
	if aD != 0 {
		goto aC
	}
aD:
	m.StepsLeft = c - 1
	cn = Fn6978(m, l0, aC, aA, az, aB)
	a = m.M
	c = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(co))) = cp
	cq = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cr = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(cq))) = cr
	if cn != 0 {
		goto x
	}
	W = 0
y:
	cy = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cz = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(cy))) = cz
	cA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	ao = W
	goto o
aA:
	f1 = int64(*(*uint32)(unsafe.Add(a, uint32(l2)+28)))
	if f1<<32 == -523986010112 {
		goto aB
	}
	goto i
z:
	cC = *(*int32)(unsafe.Add(a, uint32(b)+72))
	cD = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(cC))) = cD
	cE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	cF = *(*int32)(unsafe.Add(a, uint32(b)+12))
	*(*int32)(unsafe.Add(a, uint32(cE))) = cF
	goto i
x:
	bE = *(*int64)(unsafe.Add(a, uint32(b)+80))
	if bE&-4294967296 != -498216206336 {
		goto z
	}
	cx = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cx != base.I32_wrap_i64(bE) {
		goto z
	}
	f2 = *(*int64)(unsafe.Add(a, uint32(l2)+16))
	*(*int64)(unsafe.Add(a, uint32(l2))) = f2
	W = 1
	goto y
aE:
	m.StepsLeft = c - 1
	cs = m.T0[aE].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, aC, aA, az, aB)
	a = m.M
	c = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(b)+24))
	cu = *(*int32)(unsafe.Add(a, uint32(b)+28))
	*(*int32)(unsafe.Add(a, uint32(ct))) = cu
	cv = *(*int32)(unsafe.Add(a, uint32(b)+112))
	cw = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(cv))) = cw
	if cs != 0 {
		goto x
	}
	W = 0
	goto y
aC:
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if aE != 0 {
		goto aE
	}
	goto aD
H:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 18
	a9 = aG
	goto u
I:
	cM = *(*int32)(unsafe.Add(a, uint32(l)))
	a9 = cM
	goto u
J:
	bF = *(*int64)(unsafe.Add(a, uint32(v+40)))
	if bF&-4294967296 != -523986010112 {
		goto aF
	}
	f4 = *(*int64)(unsafe.Add(a, uint32(v+24)))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = w
	*(*uint32)(unsafe.Add(a, uint32(b)+120)) = uint32(f4)
	*(*int32)(unsafe.Add(a, uint32(l0)+24)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = b + 8
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	cU = *(*int32)(unsafe.Add(a, uint32(cT)+1856))
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(v+32))))
	m.StepsLeft = c - 1
	X = Fn5545(m, cU, l0, b+120, cV)
	a = m.M
	c = m.StepsLeft
	if X != 0 {
		goto aG
	}
aH:
	de = *(*int32)(unsafe.Add(a, uint32(b)+112))
	df = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(de))) = df
	n = X
	goto q
aF:
	n = base.I32_wrap_i64(bF)
	goto q
aG:
	F = *(*int32)(unsafe.Add(a, uint32(b)+32))
	bG = -502511173632
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = base.I64_extend_i32_u(X) | bG
	x = 3
	aK = F + 40
	bH = *(*int64)(unsafe.Add(a, uint32(aK)))
	if uint64(bH) < uint64(bG) {
		goto f
	}
	y = base.I32_wrap_i64(bH)
	G = y & -1048576
	cW = *(*int32)(unsafe.Add(a, uint32(G)))
	if cW != 0 {
		goto f
	}
	Y = *(*int32)(unsafe.Add(a, uint32(G)+32))
	cX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(Y)+8))))
	if cX == 0 {
		goto f
	}
	cY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(G+int32(uint32(y)>>6)&16380-192)))))
	if int32(uint32(cY)>>(uint(int32(uint32(y)>>3))%32))&1 != 0 {
		goto f
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+16)))
	if cZ == 1 {
		goto aI
	}
aJ:
	c4 = *(*int32)(unsafe.Add(a, uint32(Y)+4))
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(y&-4096)+4)))
	c6 = *(*int32)(unsafe.Add(a, uint32(c5<<2)+uint32(_consts[29])))
	m.StepsLeft = c - 1
	Fn3508(m, c4, y, c6)
	a = m.M
	c = m.StepsLeft
f:
	as = *(*int64)(unsafe.Add(a, uint32(b+56)))
	*(*int64)(unsafe.Add(a, uint32(aK))) = as
	if uint64(as) < 18446743571198377984 {
		goto b
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(as)&-1048576)))
	if f == 0 {
		goto b
	}
	aL = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if aL != F {
		goto k
	}
	p = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if uint32(x) < uint32(p) {
		goto aK
	}
	c8 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	aN = c8 + p
	if uint32(aN) < uint32(x) {
		goto k
	}
	Z = 4
	aa = aN
aL:
	if uint32(x) < uint32(p) {
		goto aM
	}
	ab = p
aN:
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = ab
	if uint32(Z) < uint32(aa) {
		goto aO
	}
	aO = Z
aP:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = aO - ab
aQ:
	goto aH
aI:
	c0 = *(*int32)(unsafe.Add(a, uint32(G)+4))
	c1 = *(*int32)(unsafe.Add(a, uint32(c0)+68))
	c2 = m.G1
	c3 = *(*int32)(unsafe.Add(a, uint32(c2+172)))
	if c1 != c3 {
		goto f
	}
	goto aJ
aR:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto aQ
k:
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if c9 != 1 {
		goto b
	}
	da = *(*int32)(unsafe.Add(a, uint32(F&-1048576)))
	if da != 0 {
		goto b
	}
	if aL != 0 {
		goto aS
	}
aT:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = x
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = F
	dc = *(*int32)(unsafe.Add(a, uint32(f)+172))
	dd = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(dc) < uint32(dd) {
		goto b
	}
	m.StepsLeft = c - 1
	Fn3388(m, f, 21)
	a = m.M
	c = m.StepsLeft
	goto b
aK:
	aM = 4
	if uint32(aM) < uint32(p) {
		goto k
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(f)+196))
	Z = aM
	aa = c7 + p
	goto aL
aM:
	ab = x
	goto aN
aO:
	aO = aa
	goto aP
aS:
	m.StepsLeft = c - 1
	db = Fn1126(m, f+160, f+188)
	a = m.M
	c = m.StepsLeft
	if db == 0 {
		goto aR
	}
	goto aT
K:
	a8 = 0
	goto af
L:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto M
O:
	ad = H
	q = I
	goto t
P:
	ad = H
	q = I
	goto t
Q:
	J = base.I32_wrap_i64(bI)
	goto U
aU:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dL = *(*int32)(unsafe.Add(a, uint32(dK)+uint32(_consts[4])))
	dM = *(*int32)(unsafe.Add(a, uint32(dL)+1300))
	i = dM
	goto a
aV:
	dI = *(*int32)(unsafe.Add(a, uint32(e)))
	dJ = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(dI))) = dJ
	i = 0
	goto a
R:
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = at
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 52
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = ds
	m.StepsLeft = c - 1
	dt = Fn6869(m, l0, 3, e+8)
	a = m.M
	c = m.StepsLeft
	if dt == 0 {
		goto aV
	}
	f5 = *(*int64)(unsafe.Add(a, uint32(e)+8))
	du = *(*int32)(unsafe.Add(a, uint32(e)))
	dv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(du))) = dv
	k = f5
	goto S
aW:
	if uint64(k) <= 18446743528248705023 {
		goto aX
	}
	if o <= -493921239041 {
		goto aY
	}
	if o != -493921239040 {
		goto aZ
	}
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(k)
	*(*int32)(unsafe.Add(a, uint32(e))) = l0 + 32
	dB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+32)) = e
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = dB
	m.StepsLeft = c - 1
	dC = Fn5390(m, l0, e+8, 10)
	a = m.M
	c = m.StepsLeft
	dD = *(*int32)(unsafe.Add(a, uint32(e)))
	dE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	*(*int32)(unsafe.Add(a, uint32(dD))) = dE
	i = dC
	goto a
T:
	if o != -489626271744 {
		goto aW
	}
	i = base.I32_wrap_i64(k)
	goto a
aX:
	m.StepsLeft = c - 1
	dx = Fn1790(m, l0, base.F64_reinterpret_i64(k), 10)
	a = m.M
	c = m.StepsLeft
	i = dx
	goto a
A:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dG = *(*int32)(unsafe.Add(a, uint32(dF)+uint32(_consts[4])))
	dH = *(*int32)(unsafe.Add(a, uint32(dG)+2112))
	i = dH
	goto a
aY:
	if o == -532575944704 {
		goto aU
	}
	if o != -515396075520 {
		goto A
	}
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+uint32(_consts[4])))
	if base.I32_wrap_i64(k) != 0 {
		goto a0
	}
	aU = 544
a1:
	dA = *(*int32)(unsafe.Add(a, uint32(dz+aU)))
	i = dA
	goto a
a0:
	aU = 1876
	goto a1
aZ:
	if o != -485331304448 {
		goto A
	}
	aV = 0
	m.StepsLeft = c - 1
	Fn1069(m, l0, 634, aV)
	a = m.M
	c = m.StepsLeft
	i = aV
	goto a
V:
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = 0
	goto W
X:
	m.StepsLeft = c - 1
	aW = Fn2281(m, l0, b+16, K)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = aW
	if aW == 0 {
		goto j
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+55)))
	aX = dP
	goto Y
Z:
	bM = bK
	goto aa
ab:
	dZ = *(*int32)(unsafe.Add(a, uint32(N)+4))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)+68))
	d1 = m.G1
	d2 = *(*int32)(unsafe.Add(a, uint32(d1+172)))
	if d0 != d2 {
		goto d
	}
	goto ac
ad:
	O = *(*int32)(unsafe.Add(a, uint32(b)+120))
	bO = -502511173632
	*(*int64)(unsafe.Add(a, uint32(b)+40)) = base.I64_extend_i32_u(a0) | bO
	A = 3
	a1 = 40
	a2 = O + a1
	bP = *(*int64)(unsafe.Add(a, uint32(a2)))
	if uint64(bP) < uint64(bO) {
		goto g
	}
	B = base.I32_wrap_i64(bP)
	P = B & -1048576
	d6 = *(*int32)(unsafe.Add(a, uint32(P)))
	if d6 != 0 {
		goto g
	}
	af = *(*int32)(unsafe.Add(a, uint32(P)+32))
	d7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(af)+8))))
	if d7 == 0 {
		goto g
	}
	d8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(P+int32(uint32(B)>>6)&16380-192)))))
	if int32(uint32(d8)>>(uint(int32(uint32(B)>>3))%32))&1 != 0 {
		goto g
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+16)))
	if d9 == 1 {
		goto a2
	}
a3:
	ee = *(*int32)(unsafe.Add(a, uint32(af)+4))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(B&-4096)+4)))
	eg = *(*int32)(unsafe.Add(a, uint32(ef<<2)+uint32(_consts[29])))
	m.StepsLeft = c - 1
	Fn3508(m, ee, B, eg)
	a = m.M
	c = m.StepsLeft
g:
	au = *(*int64)(unsafe.Add(a, uint32(b+a1)))
	*(*int64)(unsafe.Add(a, uint32(a2))) = au
	if uint64(au) < 18446743571198377984 {
		goto c
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(au)&-1048576)))
	if g == 0 {
		goto c
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if a3 != O {
		goto l
	}
	r = *(*int32)(unsafe.Add(a, uint32(g)+192))
	if uint32(A) < uint32(r) {
		goto a4
	}
	ei = *(*int32)(unsafe.Add(a, uint32(g)+196))
	a5 = ei + r
	if uint32(a5) < uint32(A) {
		goto l
	}
	ag = 4
	ah = a5
a5:
	if uint32(A) < uint32(r) {
		goto a6
	}
	ai = r
a7:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = ai
	if uint32(ag) < uint32(ah) {
		goto a8
	}
	a6 = ag
a9:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = a6 - ai
ba:
	goto ae
a2:
	ea = *(*int32)(unsafe.Add(a, uint32(P)+4))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)+68))
	ec = m.G1
	ed = *(*int32)(unsafe.Add(a, uint32(ec+172)))
	if eb != ed {
		goto g
	}
	goto a3
bb:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto ba
l:
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if ej != 1 {
		goto c
	}
	ek = *(*int32)(unsafe.Add(a, uint32(O&-1048576)))
	if ek != 0 {
		goto c
	}
	if a3 != 0 {
		goto bc
	}
bd:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = A
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = O
	em = *(*int32)(unsafe.Add(a, uint32(g)+172))
	en = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(em) < uint32(en) {
		goto c
	}
	m.StepsLeft = c - 1
	Fn3388(m, g, 21)
	a = m.M
	c = m.StepsLeft
	goto c
a4:
	a4 = 4
	if uint32(a4) < uint32(r) {
		goto l
	}
	eh = *(*int32)(unsafe.Add(a, uint32(g)+196))
	ag = a4
	ah = eh + r
	goto a5
a6:
	ai = A
	goto a7
a8:
	a6 = ah
	goto a9
bc:
	m.StepsLeft = c - 1
	el = Fn1126(m, g+160, g+188)
	a = m.M
	c = m.StepsLeft
	if el == 0 {
		goto bb
	}
	goto bd
m:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fe = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(fd))) = fe
	goto an
ak:
	eB = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b + 56
	*(*int32)(unsafe.Add(a, uint32(b)+56)) = h
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = eB
	bR = *(*int64)(unsafe.Add(a, uint32(b)+80))
	bb = base.I32_wrap_i64(bR)
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = bb
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eD = *(*int32)(unsafe.Add(a, uint32(eC)+uint32(_consts[4])))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+1692))
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = bR&4294967295 | -498216206336
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = ba
	bc = l0 + 48
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eE
	eF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eF
	bd = b + 140
	be = b + 120
	S = b - -64
	eG = *(*int32)(unsafe.Add(a, uint32(bb)))
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	eI = *(*int32)(unsafe.Add(a, uint32(eH)))
	bf = *(*int32)(unsafe.Add(a, uint32(eI)+20))
	if bf != 0 {
		goto be
	}
bf:
	m.StepsLeft = c - 1
	eJ = Fn6978(m, l0, S, be, bd, R)
	a = m.M
	c = m.StepsLeft
	eK = *(*int32)(unsafe.Add(a, uint32(b)+132))
	eL = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(eK))) = eL
	eM = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eN = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(eM))) = eN
	if eJ != 0 {
		goto B
	}
n:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+56))
	fc = *(*int32)(unsafe.Add(a, uint32(b)+60))
	*(*int32)(unsafe.Add(a, uint32(fb))) = fc
	bC = 0
	goto ay
B:
	if uint32(l1) <= 1 {
		goto bg
	}
	bh = l2 + 24
bh:
	bS = *(*int64)(unsafe.Add(a, uint32(bh)))
	*(*int64)(unsafe.Add(a, uint32(b)+16)) = bS
	if bS&-4294967296 != -523986010112 {
		goto m
	}
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+uint32(_consts[4])))
	eV = *(*int32)(unsafe.Add(a, uint32(eU)+588))
	bi = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = base.I64_extend_i32_u(bi) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(b)+112)) = l
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = b + 112
	*(*int32)(unsafe.Add(a, uint32(b)+116)) = eW
	*(*int32)(unsafe.Add(a, uint32(b)+132)) = bc
	*(*int32)(unsafe.Add(a, uint32(b)+140)) = eV
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b + 132
	*(*int32)(unsafe.Add(a, uint32(b)+136)) = eX
	bj = b + 140
	bk = b + 120
	eY = *(*int32)(unsafe.Add(a, uint32(bi)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)))
	e0 = *(*int32)(unsafe.Add(a, uint32(eZ)))
	bl = *(*int32)(unsafe.Add(a, uint32(e0)+20))
	if bl != 0 {
		goto bi
	}
bj:
	m.StepsLeft = c - 1
	e1 = Fn6978(m, l0, S, bk, bj, Q)
	a = m.M
	c = m.StepsLeft
	e2 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e3 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	e5 = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
	if e1 == 0 {
		goto n
	}
	goto m
bk:
	m.StepsLeft = c - 1
	eO = m.T0[bg].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, S, be, bd, R)
	a = m.M
	c = m.StepsLeft
	eP = *(*int32)(unsafe.Add(a, uint32(b)+132))
	eQ = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(eP))) = eQ
	eR = *(*int32)(unsafe.Add(a, uint32(b)+112))
	eS = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(eR))) = eS
	if eO == 0 {
		goto n
	}
	goto B
be:
	bg = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	if bg != 0 {
		goto bk
	}
	goto bf
bg:
	bh = 8637704
	goto bh
bl:
	m.StepsLeft = c - 1
	e6 = m.T0[bm].(func(*base.Module, int32, int32, int32, int32, int32) int32)(m, l0, S, bk, bj, Q)
	a = m.M
	c = m.StepsLeft
	e7 = *(*int32)(unsafe.Add(a, uint32(b)+132))
	e8 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	*(*int32)(unsafe.Add(a, uint32(e7))) = e8
	e9 = *(*int32)(unsafe.Add(a, uint32(b)+112))
	fa = *(*int32)(unsafe.Add(a, uint32(b)+116))
	*(*int32)(unsafe.Add(a, uint32(e9))) = fa
	if e6 != 0 {
		goto m
	}
	goto n
bi:
	bm = *(*int32)(unsafe.Add(a, uint32(bl)+12))
	if bm != 0 {
		goto bl
	}
	goto bj
al:
	bn = 8637704
	goto am
ap:
	am = 0
	goto w
aq:
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+uint32(_consts[4])))
	fp = *(*int32)(unsafe.Add(a, uint32(fo)+448))
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = fp
	goto ar
bm:
	*(*int32)(unsafe.Add(a, uint32(C))) = bw
	D = s
	goto h
as:
	if bU == -489626271744 {
		goto bn
	}
	m.StepsLeft = c - 1
	fr = Fn5996(m, l0, Q)
	a = m.M
	c = m.StepsLeft
	T = fr
bo:
	*(*int32)(unsafe.Add(a, uint32(d))) = C
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = T
	bw = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*int32)(unsafe.Add(a, uint32(C))) = d
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bw
	if T == 0 {
		goto bm
	}
	m.StepsLeft = c - 1
	fs = Fn5556(m, l0, T, d+19)
	a = m.M
	c = m.StepsLeft
	ft = *(*int32)(unsafe.Add(a, uint32(d)))
	fu = *(*int32)(unsafe.Add(a, uint32(d)+4))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fu
	if fs == 0 {
		D = s
		goto h
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(d)+19)))
	bx = fv
	goto at
bn:
	T = base.I32_wrap_i64(bT)
	goto bo
au:
	bX = bV
	goto av
aw:
	fF = *(*int32)(unsafe.Add(a, uint32(U)+4))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+68))
	fH = m.G1
	fI = *(*int32)(unsafe.Add(a, uint32(fH+172)))
	if fG != fI {
		goto e
	}
	goto ax
ag:
	fY = 8
	fZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)+8))))
	f0 = fZ - 1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ap)+8)), uint32(f0))
	goto ah
}
func Fn2382(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var D, fo, c, aN, cg, fp, fq, ch, s, ci, cj, fr, fs, ft, fu, fv int32
	var ck, aO, cl, cm, fw, cn, E, fx, co, F, fy, t, fz, fA, fB, cp int32
	var fC, fD, fE, u, cq, cr, fF, aP, fG, cs, aQ, aR, fH, aS, ct, fI int32
	var fJ, fK, fL, cu, fM, fN, aT, fO, fP, fQ, aU, fR, v, cv, cw, fS int32
	var fT, cx, fU, fV, cy, cz, fW, fX, cA, z, cB, f, aV, k, e, d int32
	var aW, fY, cC, fZ, f0, aX, cD, w, aY, cE, aZ, cF, a0, cG, cH, cI int32
	var cJ, l, a1, cK, G, cL, cM, f1, f2, f3, cN, f4, f5, f6, f7, cO int32
	var a2, f8, H, cP, cQ, ah, cR, ai, a3, cS, cT, a4, f9, cU, cV, cW int32
	var cX, aj, a5, a6, ga, cY, cZ, c0, c1, I, a7, gb, a8, gc, gd, c2 int32
	var c3, a9, ba, c4, c5, c6, bb, bc, bd, be, bf, ge, c7, c8, c9, da int32
	var db, n, dc, bg, dd, J, de, df, gf, gg, gh, dg, gi, gj, gk, gl int32
	var dh, bh, gm, K, di, dj, ak, dk, al, bi, dl, dm, bj, gn, dn, do int32
	var dp, dq, am, bk, bl, gp, dr, ds, dt, du, L, bm, gq, an, dv, gr int32
	var A, dw, bn, dx, bo, dy, bp, dz, dA, dB, dC, o, bq, dD, N, dE int32
	var dF, gs, gt, gu, dG, gv, gw, gx, gy, dH, br, gz, O, dI, dJ, ao int32
	var dK, ap, bs, dL, dM, bt, gA, dN, dO, dP, dQ, aq, bu, bv, gB, dR int32
	var dS, dT, dU, P, bw, gC, gD, dV, dW, dX, bx, by, dY, dZ, d0, bz int32
	var bA, bB, bC, bD, gE, d1, d2, d3, d4, d5, p, d6, bE, d7, Q, d8 int32
	var d9, gF, gG, gH, ea, gI, gJ, gK, gL, eb, bF, gM, R, ec, ed, ar int32
	var ee, as, bG, ef, eg, bH, gN, eh, ei, ej, ek, at, bI, bJ, gO, el int32
	var em, en, eo, S, bK, gP, au, ep, gQ, eq, gR, gS, T, q, er, U int32
	var av, gT, bL, gU, gV, gW, gX, gY, gZ, g0, g1, g2, g3, g, es, g4 int32
	var g5, g6, bM, et, eu, g7, g8, g9, ha, hb, B, ev, V, aw, hc, bN int32
	var hd, he, hf, hg, hh, hi, hj, hk, hl, hm, h, ew, ax, hn, ho, ex int32
	var bO, ey, ez, eA, hp, hq, hr, hs, ht, eB, eC, W, ay, hu, bP, hv int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, i, eD, az, hF, hG, eE, bQ int32
	var eF, eG, eH, hH, hI, hJ, hK, hL, bR, hM, x, bS, hN, eI, hO, j int32
	var eJ, hP, hQ, eK, hR, eL, X, eM, eN, eO, hS, hT, hU, eP, eQ, hV int32
	var C, hW, aA, hX, hY, aB, eR, bT, hZ, Y, h0, aC, h1, h2, aD, bU int32
	var bV, bW, h3, h4, bX, Z, aE, aF, bY, h5, h6, h7, aG, eS, aH, eT int32
	var h8, eU, eV, eW, h9, ia, eX, ib, ic, r, eY, id, ie, ig, ih, ii int32
	var bZ, eZ, ij, ik, il, b0, im, in, b1, e0, e1, io, b2, y, ip, iq int32
	var ir, is, e2, e3, e4, e5, e6, aI, it, iu, b3, b4 int32
	var iv, e7, e8, aJ, iw, b5, e9, b6, b7, fa, ix, b8, aa, fb, iy, fc int64
	var iz, iA, iB, iC, b9, iD, aK, ca, ab, fd, iE, fe, iF, iG, iH, ac int64
	var ff, iI, cb, ad, fg, iJ, fh, iK, iL, iM, iN, cc, iO, aL, cd, ae int64
	var fi, iP, fj, iQ, iR, iS, af, aM, ag, fk, fl, ce, fm, iT, cf, fn int64
	var iU int64
	_, _ = ic, im
	D = 0
	fo = m.G0
	c = fo - 80
	m.G0 = c
	iv = *(*int64)(unsafe.Add(a, uint32(l2)+8))
	if iv != -506806140923 {
		goto ai
	}
	aN = l2 + 16
	if l1 != 0 {
		goto aj
	}
	cg = 8637704
ak:
	e7 = *(*int64)(unsafe.Add(a, uint32(cg)))
	e8 = e7 & -4294967296
	if e8 == -498216206336 {
		goto z
	}
	if e8 == -485331304448 {
		goto al
	}
am:
	m.StepsLeft = b - 1
	Fn11038(m, l0, 705, 0, 1)
	a = m.M
	b = m.StepsLeft
	b3 = D
	b4 = c
A:
	m.G0 = b4 + 80
	m.StepsLeft = b
	return b3
ai:
	*(*int32)(unsafe.Add(a, uint32(c))) = 8498074
	m.StepsLeft = b - 1
	Fn11038(m, l0, 50, c, 1)
	a = m.M
	b = m.StepsLeft
	b3 = D
	b4 = c
	goto A
z:
	fq = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ch = c + 56
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	s = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fq
	ci = c - -64
	cj = *(*int32)(unsafe.Add(a, uint32(aN+l1<<3)))
	fr = *(*int32)(unsafe.Add(a, uint32(l2)))
	if cj != fr {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	fv = 45
	*(*uint8)(unsafe.Add(a, uint32(c)+32)) = uint8(fv)
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = 0
	ck = c + 24
	m.StepsLeft = b - 1
	aO = Fn6851(m, l0, 25394760, ci, ck)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = aO
	cl = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cm = c + 44
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cl
	if aO != 0 {
		goto ap
	}
	e2 = D
	e3 = c
	e4 = cl
	e5 = s
aq:
	*(*int32)(unsafe.Add(a, uint32(e5))) = e4
	e6 = e2
	aI = e3
ar:
	it = *(*int32)(unsafe.Add(a, uint32(aI)+56))
	iu = *(*int32)(unsafe.Add(a, uint32(aI)+60))
	*(*int32)(unsafe.Add(a, uint32(it))) = iu
	b3 = e6
	b4 = aI
	goto A
aj:
	cg = aN
	goto ak
al:
	fp = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(e7))+4))
	if fp != -2 {
		goto z
	}
	goto am
an:
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = s
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = cj
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 24
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ch
	m.StepsLeft = b - 1
	fs = Fn6852(m, l0, c+32, 81, ci)
	a = m.M
	b = m.StepsLeft
	ft = *(*int32)(unsafe.Add(a, uint32(c)+24))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+28))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fu
	if fs == 0 {
		e6 = D
		aI = c
		goto ar
	}
	goto ao
ap:
	if l1 != 0 {
		goto as
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8607433
	base.Wasm_trap_unreachable()
	for {
	}
u:
	ip = *(*int32)(unsafe.Add(a, uint32(y)+24))
	iq = *(*int32)(unsafe.Add(a, uint32(y)+28))
	*(*int32)(unsafe.Add(a, uint32(ip))) = iq
	ir = *(*int32)(unsafe.Add(a, uint32(y)+48))
	is = *(*int32)(unsafe.Add(a, uint32(y)+44))
	e2 = b2
	e3 = y
	e4 = ir
	e5 = is
	goto aq
B:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	b2 = 0
	y = c
	goto u
as:
	aJ = *(*int64)(unsafe.Add(a, uint32(aN)))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = aJ
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0 + 52
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = ck
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = fw
	if aJ&-4294967296 == -498216206336 {
		goto at
	}
	aT = base.I32_wrap_i64(aJ)
	fO = *(*int32)(unsafe.Add(a, uint32(aT&-1048576)+32))
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(fO)+16)))
	if fP != 1 {
		goto au
	}
	aU = aT
av:
	b5 = base.I64_extend_i32_u(aU) | -485331304448
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = b5
	fR = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	if uint32(fR) < 15 {
		j = aO
		cf = b5
		goto aw
	}
	e9 = b5
ax:
	v = c + 32
	cv = base.I32_wrap_i64(e9)
	cw = cv & -1048576
	fS = *(*int32)(unsafe.Add(a, uint32(cw)))
	if fS == 0 {
		goto ay
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cv-8)))
	cx = fT & -4
az:
	fU = *(*int32)(unsafe.Add(a, uint32(cx)))
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = v
	m.StepsLeft = b - 1
	fV = Fn3849(m, fU+2344, c+68)
	a = m.M
	b = m.StepsLeft
	if fV == 0 {
		goto B
	}
	cy = *(*int32)(unsafe.Add(a, uint32(v)))
	cz = cy & -1048576
	fW = *(*int32)(unsafe.Add(a, uint32(cz)))
	if fW == 0 {
		goto aA
	}
	fX = *(*int32)(unsafe.Add(a, uint32(cy-8)))
	cA = fX & -4
aB:
	z = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = *(*int32)(unsafe.Add(a, uint32(z)+2304))
	if cB == 0 {
		goto aC
	}
	k = cB
aD:
	e = m.G0
	d = e + -64
	m.G0 = d
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = v
	fa = *(*int64)(unsafe.Add(a, uint32(v)))
	aW = base.I32_wrap_i64(fa)
	if fa&-4294967296 == -485331304448 {
		goto aE
	}
	cC = 0
	if aW == cC {
		aX = cC
		goto C
	}
	m.StepsLeft = b - 1
	fZ = Fn1423(m, aW, d)
	a = m.M
	b = m.StepsLeft
	if fZ == 0 {
		a8 = 0
		goto D
	}
	f0 = *(*int32)(unsafe.Add(a, uint32(d)))
	aX = f0
C:
	cD = aX * -1640531527
	if uint32(cD) <= 1 {
		goto aF
	}
	w = cD & -2
aG:
	aY = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if aY == 0 {
		a8 = w
		goto D
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+72)))
	aZ = int32(uint32(w) >> (uint(cE) % 32))
	cF = 2
	a0 = aY + aZ<<(uint(cF)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = a0
	cG = aY + int32(1)<<(uint(32-cE)%32)<<(uint(cF)%32) + aZ*24
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = cG
	cH = *(*int32)(unsafe.Add(a, uint32(a0)))
	if cH == 0 {
		goto aH
	}
	if cH&-2 != w {
		goto a
	}
	b8 = *(*int64)(unsafe.Add(a, uint32(cG)))
	if 18446743528248705024 <= uint64(b8) {
		goto aI
	}
	cI = 0
aJ:
	aa = *(*int64)(unsafe.Add(a, uint32(v)))
	if 18446743528248705024 <= uint64(aa) {
		goto aK
	}
	cJ = 0
aL:
	if cI != cJ {
		goto a
	}
	l = base.I32_wrap_i64(b8)
	if aa&-4294967296 == -485331304448 {
		goto aM
	}
	a1 = base.I32_wrap_i64(aa)
	if l == a1 {
		goto E
	}
	cK = 0
	if base.B2i32(l == cK)|base.B2i32(a1 == cK) != 0 {
		goto a
	}
	G = 0
	cL = l & -1048576
	cM = *(*int32)(unsafe.Add(a, uint32(cL)))
	if cM == G {
		goto aN
	}
	f3 = *(*int32)(unsafe.Add(a, uint32(l-8)))
	cN = f3 & 3
aO:
	if cN != 0 {
		goto F
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(l)))
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(f4)+4)))
	if f5&16 == 0 {
		goto F
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fb = *(*int64)(unsafe.Add(a, uint32(f6-8)))
	if 1 < uint64(fb) {
		fc = fb
		goto G
	}
	a7 = 0
H:
	if a7 == 0 {
		goto a
	}
	iz = *(*int64)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	gb = Fn1423(m, a1, d)
	a = m.M
	b = m.StepsLeft
	if gb == 0 {
		goto p
	}
	iA = *(*int64)(unsafe.Add(a, uint32(d)))
	if iz != iA {
		goto a
	}
E:
	iB = *(*int64)(unsafe.Add(a, uint32(d)+56))
	ac = iB
I:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = w
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = ac
	dv = base.I32_wrap_i64(ac)
	if dv == 0 {
		A = w
		goto J
	}
	gr = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(ac)>>32)))))
	if 1 < uint32(gr) {
		T = dv
		goto K
	}
	A = w
J:
	dw = 1
	ff = base.I64_extend_i32_u(d | dw)
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = ff
	*(*int64)(unsafe.Add(a, uint32(d))) = ff
	if uint32(A) <= uint32(dw) {
		goto aP
	}
	bn = *(*int32)(unsafe.Add(a, uint32(k)+80))
	if bn != 0 {
		goto aQ
	}
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
L:
	eq = 0
	m.StepsLeft = b - 1
	gR = Fn3455(m, k - -64, e+-48, e+-36, d)
	a = m.M
	b = m.StepsLeft
	if gR == eq {
		bR = eq
		goto M
	}
	gS = *(*int32)(unsafe.Add(a, uint32(d)+16))
	T = gS
K:
	aM = *(*int64)(unsafe.Add(a, uint32(T)+8))
	q = *(*int32)(unsafe.Add(a, uint32(c+52)))
	ag = base.I64_extend_i32_u(q)
	*(*int64)(unsafe.Add(a, uint32(T)+8)) = ag
	er = q + 16
	fk = *(*int64)(unsafe.Add(a, uint32(er)))
	if uint64(fk) < 18446743571198377984 {
		goto g
	}
	U = base.I32_wrap_i64(fk)
	av = U & -1048576
	gT = *(*int32)(unsafe.Add(a, uint32(av)))
	if gT != 0 {
		goto g
	}
	bL = *(*int32)(unsafe.Add(a, uint32(av)+32))
	gU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bL)+8))))
	if gU == 0 {
		goto g
	}
	gV = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av+int32(uint32(U)>>6)&16380-192)))))
	if int32(uint32(gV)>>(uint(int32(uint32(U)>>3))%32))&1 != 0 {
		goto g
	}
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+16)))
	if gW == 1 {
		goto aR
	}
aS:
	g1 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(U&-4096)+4)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2<<2)+uint32(_consts[29])))
	m.StepsLeft = b - 1
	Fn3508(m, g1, U, g3)
	a = m.M
	b = m.StepsLeft
g:
	*(*int64)(unsafe.Add(a, uint32(er))) = aM
	if uint64(aM) < 18446743571198377984 {
		goto b
	}
	g = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aM)&-1048576)))
	if g == 0 {
		goto b
	}
	es = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if es != q {
		goto aT
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(g)+192))
	switch g4 {
	case 0:
		goto aU
	case 1:
		goto aV
	default:
	}
aT:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if g7 != 1 {
		goto b
	}
	g8 = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if g8 != 0 {
		goto b
	}
	if es != 0 {
		goto aW
	}
aX:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = q
	ha = *(*int32)(unsafe.Add(a, uint32(g)+172))
	hb = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(ha) < uint32(hb) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, g, 21)
	a = m.M
	b = m.StepsLeft
b:
	B = base.I32_wrap_i64(aM)
	if B&1 == 0 {
		goto aY
	}
	*(*int64)(unsafe.Add(a, uint32(B&-2)+8)) = ag
aZ:
	eB = 1
	ce = base.I64_extend_i32_u(T + 8 | eB)
	eC = q + 24
	fm = *(*int64)(unsafe.Add(a, uint32(eC)))
	if uint64(fm) < 18446743571198377984 {
		goto h
	}
	W = base.I32_wrap_i64(fm)
	ay = W & -1048576
	hu = *(*int32)(unsafe.Add(a, uint32(ay)))
	if hu != 0 {
		goto h
	}
	bP = *(*int32)(unsafe.Add(a, uint32(ay)+32))
	hv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bP)+8))))
	if hv == 0 {
		goto h
	}
	hw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ay+int32(uint32(W)>>6)&16380-192)))))
	if int32(uint32(hw)>>(uint(int32(uint32(W)>>3))%32))&1 != 0 {
		goto h
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+16)))
	if hx == 1 {
		goto a0
	}
a1:
	hC = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(W&-4096)+4)))
	hE = *(*int32)(unsafe.Add(a, uint32(hD<<2)+uint32(_consts[29])))
	m.StepsLeft = b - 1
	Fn3508(m, hC, W, hE)
	a = m.M
	b = m.StepsLeft
h:
	*(*int64)(unsafe.Add(a, uint32(eC))) = ce
	if uint64(ce) < 18446743571198377984 {
		goto c
	}
	i = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ce)&-1048576)))
	if i == 0 {
		goto c
	}
	eD = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if eD != q {
		goto v
	}
	az = *(*int32)(unsafe.Add(a, uint32(i)+192))
	if 2 <= uint32(az) {
		goto a2
	}
	hG = *(*int32)(unsafe.Add(a, uint32(i)+196))
	eE = hG + az
	if eE == 0 {
		goto v
	}
	bQ = eE
a3:
	eF = base.B2i32(az != 0)
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = eF
	eG = 2
	if uint32(bQ) <= uint32(eG) {
		goto a4
	}
	eH = bQ
a5:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = eH - eF
a6:
	bR = eB
M:
	m.G0 = d - -64
	if bR != 0 {
		eI = 1
		goto a7
	}
a8:
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	eI = 0
a7:
	if eI == 0 {
		goto B
	}
	hO = *(*int32)(unsafe.Add(a, uint32(c)+52))
	iT = int64(*(*uint32)(unsafe.Add(a, uint32(c)+32)))
	j = hO
	cf = iT
aw:
	eJ = base.I32_wrap_i64(cf)
	hP = *(*int32)(unsafe.Add(a, uint32(j)))
	hQ = *(*int32)(unsafe.Add(a, uint32(hP)+4))
	eK = int32(uint32(hQ)>>6) & 31
	if 3 <= uint32(eK) {
		goto a9
	}
	hR = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eL = hR + (2-eK)<<3
ba:
	fn = *(*int64)(unsafe.Add(a, uint32(eL)))
	if fn&-4294967296 == -523986010112 {
		C = 0
		goto q
	}
	X = base.I32_wrap_i64(fn)
	eM = 0
	eN = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j)))))
	eO = *(*int32)(unsafe.Add(a, uint32(eN&-1048576)+32))
	hS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eO)+8))))
	if base.B2i32(X == eM)|base.B2i32(hS == eM) != 0 {
		C = X
		goto q
	}
	hT = *(*int32)(unsafe.Add(a, uint32(eN)))
	hU = *(*int32)(unsafe.Add(a, uint32(hT)))
	eP = *(*int32)(unsafe.Add(a, uint32(hU)+8))
	if eP == 0 {
		C = X
		goto q
	}
	eQ = *(*int32)(unsafe.Add(a, uint32(eP)+36))
	if eQ == 0 {
		C = X
		goto q
	}
	hV = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	m.StepsLeft = b - 1
	m.T0[eQ].(func(*base.Module, int32, int32))(m, hV, j)
	a = m.M
	b = m.StepsLeft
	C = X
q:
	*(*int64)(unsafe.Add(a, uint32(j+32))) = cf & 4294967295
	if eJ == 0 {
		goto d
	}
	hW = *(*int32)(unsafe.Add(a, uint32(j&-1048576)))
	if hW != 0 {
		goto d
	}
	aA = *(*int32)(unsafe.Add(a, uint32(eJ&-1048576)))
	if aA == 0 {
		goto d
	}
	if C != 0 {
		goto bb
	}
bc:
	hY = *(*int32)(unsafe.Add(a, uint32(aA)+240))
	if j == hY {
		goto d
	}
	aB = j & -4096
	eR = *(*int32)(unsafe.Add(a, uint32(aB)+16))
	if eR == 25952916 {
		goto bd
	}
	e0 = eR
be:
	e1 = e0 + int32(uint32(j)>>6)&60
	io = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	*(*int32)(unsafe.Add(a, uint32(e1)+8)) = int32(int64(io) | int64(int32(1)<<(uint(int32(uint32(j)>>3))%32)))
	*(*int32)(unsafe.Add(a, uint32(aA)+240)) = j
d:
	iU = int64(*(*uint32)(unsafe.Add(a, uint32(c)+52)))
	*(*int64)(unsafe.Add(a, uint32(l2))) = iU | -498216206336
	b2 = 1
	y = c
	goto u
at:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = s
	*(*uint32)(unsafe.Add(a, uint32(c)+76)) = uint32(aJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cm
	cn = c + 76
	m.StepsLeft = b - 1
	E = Fn5121(m, cn, l0)
	a = m.M
	b = m.StepsLeft
	if E == 0 {
		t = E
		goto w
	}
	fx = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if fx == E {
		t = E
		goto w
	}
	co = E
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = co
	m.StepsLeft = b - 1
	F = Fn5121(m, cn, l0)
	a = m.M
	b = m.StepsLeft
	if F == 0 {
		t = F
		goto w
	}
	fy = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if fy != F {
		co = F
		goto bf
	}
	t = F
w:
	fz = *(*int32)(unsafe.Add(a, uint32(c)+68))
	fA = *(*int32)(unsafe.Add(a, uint32(c)+72))
	*(*int32)(unsafe.Add(a, uint32(fz))) = fA
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	fB = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*int32)(unsafe.Add(a, uint32(s))) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fB
	if t == 0 {
		cu = 0
		m.StepsLeft = b - 1
		Fn11038(m, l0, 124, cu, 1)
		a = m.M
		b = m.StepsLeft
		fM = *(*int32)(unsafe.Add(a, uint32(c)+12))
		fN = *(*int32)(unsafe.Add(a, uint32(c)+16))
		*(*int32)(unsafe.Add(a, uint32(fM))) = fN
		b2 = cu
		y = c
		goto u
	}
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = base.I64_extend_i32_u(t) | -498216206336
	cp = *(*int32)(unsafe.Add(a, uint32(t)))
	fC = *(*int32)(unsafe.Add(a, uint32(cp)))
	fD = *(*int32)(unsafe.Add(a, uint32(fC)))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(fD)+4)))
	if fE&16 == 0 {
		goto N
	}
	u = *(*int32)(unsafe.Add(a, uint32(cp&-1048576)+32))
	cq = *(*int32)(unsafe.Add(a, uint32(u)+2328))
	cr = *(*int32)(unsafe.Add(a, uint32(u)+2332))
	if uint32(cq) < uint32(cr) {
		goto bg
	}
	aP = cr << 1
	if 8192 < uint32(aP) {
		goto O
	}
	fG = *(*int32)(unsafe.Add(a, uint32(u)+2324))
	cs = 8
	if uint32(aP) <= uint32(cs) {
		goto bh
	}
	aQ = aP
bi:
	m.StepsLeft = b - 1
	aR = Fn1064(m, fG, aQ<<2)
	a = m.M
	b = m.StepsLeft
	if aR == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(u)+2324)) = aR
	*(*int32)(unsafe.Add(a, uint32(u)+2332)) = aQ
	fH = *(*int32)(unsafe.Add(a, uint32(u)+2328))
	aS = fH
	ct = aR
bj:
	*(*int32)(unsafe.Add(a, uint32(u)+2328)) = aS + 1
	*(*int32)(unsafe.Add(a, uint32(ct+aS<<2))) = t
N:
	fK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(fK))) = fL
	iw = *(*int64)(unsafe.Add(a, uint32(c)+32))
	e9 = iw
	goto ax
O:
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)+576))
	m.StepsLeft = b - 1
	m.T0[fJ].(func(*base.Module, int32, int32))(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	goto N
bg:
	fF = *(*int32)(unsafe.Add(a, uint32(u)+2324))
	aS = cq
	ct = fF
	goto bj
bh:
	aQ = cs
	goto bi
au:
	fQ = *(*int32)(unsafe.Add(a, uint32(aT)))
	aU = fQ
	goto av
ay:
	cx = cw + 32
	goto az
bk:
	*(*int32)(unsafe.Add(a, uint32(z)+2304)) = 0
	goto a8
aA:
	cA = cz + 32
	goto aB
aC:
	m.StepsLeft = b - 1
	f = Fn1061(m, 96)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto bk
	}
	aV = 0
	*(*int32)(unsafe.Add(a, uint32(f)+88)) = aV
	b6 = 0
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = b6
	b7 = 27
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = b7
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = aV
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = b6
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = b7
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = z
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aV
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = b6
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = b7
	*(*int32)(unsafe.Add(a, uint32(f))) = z
	*(*int32)(unsafe.Add(a, uint32(z)+2304)) = f
	k = f
	goto aD
p:
	hM = m.G0
	x = hM - 1056
	m.G0 = x
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = 8524949
	bS = x + 32
	m.StepsLeft = b - 1
	Fn3720(m, bS, 8452071, x+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(x))) = bS
	hN = *(*int32)(unsafe.Add(a, _consts[0]))
	m.StepsLeft = b - 1
	Fn973(m, hN, 8631474, x)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = bS
	base.Wasm_trap_unreachable()
	for {
	}
a:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(k)+72)))
	gd = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+48)) = uint8(gd)
	c2 = -1
	iC = *(*int64)(unsafe.Add(a, uint32(d)+48))
	c3 = aZ
	a9 = a0
	ba = 1
	c4 = D
	b9 = iC
bl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = e + -16
	if c4 != 0 {
		bb = c5
		aK = b9
		bc = 1
		goto P
	}
	c6 = *(*int32)(unsafe.Add(a, uint32(a9)))
	if c6 == 1 {
		goto bm
	}
	*(*int32)(unsafe.Add(a, uint32(a9))) = c6 | 1
	bb = e + -8
	aK = b9
	bc = 0
P:
	bd = *(*int32)(unsafe.Add(a, uint32(k)+80))
	be = (c3 + ba) & int32(int64(c2<<(uint(32-gc)%32))^int64(c2))
	bf = bd + be<<2
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bf
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(k)+72)))
	if bd != 0 {
		goto bn
	}
	c7 = 0
bo:
	c8 = bd + c7<<2 + be*24
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = c8
	c9 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if c9 == 0 {
		an = bb
		goto r
	}
	if c9&-2 != w {
		goto i
	}
	ca = *(*int64)(unsafe.Add(a, uint32(c8)))
	if 18446743528248705024 <= uint64(ca) {
		goto bp
	}
	da = 0
bq:
	ab = *(*int64)(unsafe.Add(a, uint32(v)))
	if 18446743528248705024 <= uint64(ab) {
		goto br
	}
	db = 0
bs:
	if da != db {
		goto i
	}
	n = base.I32_wrap_i64(ca)
	if ab&-4294967296 == -485331304448 {
		goto bt
	}
	dc = e + -8
	bg = base.I32_wrap_i64(ab)
	if n == bg {
		an = dc
		goto r
	}
	dd = 0
	if base.B2i32(n == dd)|base.B2i32(bg == dd) != 0 {
		goto i
	}
	J = 0
	de = n & -1048576
	df = *(*int32)(unsafe.Add(a, uint32(de)))
	if df == J {
		goto bu
	}
	gh = *(*int32)(unsafe.Add(a, uint32(n-8)))
	dg = gh & 3
bv:
	if dg != 0 {
		goto Q
	}
	gi = *(*int32)(unsafe.Add(a, uint32(n)))
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(gi)+4)))
	if gj&16 == 0 {
		goto Q
	}
	gk = *(*int32)(unsafe.Add(a, uint32(n)+8))
	fd = *(*int64)(unsafe.Add(a, uint32(gk-8)))
	if 1 < uint64(fd) {
		fe = fd
		goto R
	}
	bm = 0
S:
	if bm == 0 {
		goto i
	}
	iF = *(*int64)(unsafe.Add(a, uint32(d)+16))
	m.StepsLeft = b - 1
	gq = Fn1423(m, bg, d)
	a = m.M
	b = m.StepsLeft
	if gq == 0 {
		goto p
	}
	iG = *(*int64)(unsafe.Add(a, uint32(d)))
	if iF == iG {
		an = dc
		goto r
	}
i:
	c3 = be
	a9 = bf
	ba = ba + 1
	c4 = bc
	b9 = aK
	goto bl
D:
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = a8
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = 0
	A = a8
	goto J
aE:
	fY = *(*int32)(unsafe.Add(a, uint32(aW)+8))
	aX = fY
	goto C
aF:
	w = -2
	goto aG
aH:
	ix = *(*int64)(unsafe.Add(a, uint32(d)+56))
	ac = ix
	goto I
aI:
	cI = base.I32_wrap_i64(int64(uint64(b8)>>32)) & 15
	goto aJ
aK:
	cJ = base.I32_wrap_i64(int64(uint64(aa)>>32)) & 15
	goto aL
aM:
	if l == base.I32_wrap_i64(aa) {
		goto E
	}
	goto a
j:
	a7 = I
	goto H
G:
	*(*int64)(unsafe.Add(a, uint32(e+-48))) = fc
	I = 1
	goto j
F:
	if cM != 0 {
		goto bw
	}
	cO = cL + 32
bx:
	a2 = *(*int32)(unsafe.Add(a, uint32(cO)))
	f8 = *(*int32)(unsafe.Add(a, uint32(a2)+1724))
	if f8 == 0 {
		goto by
	}
	H = *(*int32)(unsafe.Add(a, uint32(a2)+1720))
	cP = -2
	cQ = l * -480352335
	if uint32(cQ) <= 1 {
		goto bz
	}
	ah = cQ & cP
bA:
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(a2)+1712)))
	ai = int32(uint32(ah) >> (uint(cR) % 32))
	a3 = *(*int32)(unsafe.Add(a, uint32(H+ai<<2)))
	if a3 == 0 {
		I = G
		goto j
	}
	cS = 32 - cR
	if H != 0 {
		goto bB
	}
	cT = 0
bC:
	a4 = H + cT<<2
	if ah == a3&-2 {
		goto bD
	}
bE:
	cU = -1
	cV = int32(int64(cU<<(uint(cS)%32)) ^ int64(cU))
	cW = cV & (ai + 1)
	cX = *(*int32)(unsafe.Add(a, uint32(H+cW<<2)))
	if cX == 0 {
		I = G
		goto j
	}
	aj = cW
	a5 = cX
	a6 = 2
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ah == a5&-2 {
		goto bG
	}
bH:
	cY = (aj + a6) & cV
	cZ = *(*int32)(unsafe.Add(a, uint32(H+cY<<2)))
	if cZ != 0 {
		aj = cY
		a5 = cZ
		a6 = a6 + 1
		goto bF
	}
	I = G
	goto j
aN:
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(l&-4096)+4)))
	f2 = *(*int32)(unsafe.Add(a, uint32(f1<<2)+uint32(_consts[30])))
	cN = f2
	goto aO
bw:
	f7 = *(*int32)(unsafe.Add(a, uint32(l-8)))
	cO = f7 & -4
	goto bx
by:
	a7 = 0
	goto H
bz:
	ah = cP
	goto bA
bB:
	cT = int32(1) << (uint(cS) % 32)
	goto bC
T:
	if uint32(c1) < 2 {
		I = G
		goto j
	}
	iy = *(*int64)(unsafe.Add(a, uint32(a4+c0<<4)+8))
	fc = iy
	goto G
bD:
	f9 = *(*int32)(unsafe.Add(a, uint32(a4+ai<<4)))
	if f9 == l {
		c0 = ai
		c1 = a3
		goto T
	}
	goto bE
bG:
	ga = *(*int32)(unsafe.Add(a, uint32(a4+aj<<4)))
	if ga == l {
		c0 = aj
		c1 = a5
		goto T
	}
	goto bH
r:
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = aK
	iH = *(*int64)(unsafe.Add(a, uint32(an)))
	ac = iH
	goto I
bm:
	iD = *(*int64)(unsafe.Add(a, uint32(d)+56))
	bb = c5
	aK = iD
	bc = 1
	goto P
bn:
	c7 = int32(1) << (uint(32-ge) % 32)
	goto bo
bp:
	da = base.I32_wrap_i64(int64(uint64(ca)>>32)) & 15
	goto bq
br:
	db = base.I32_wrap_i64(int64(uint64(ab)>>32)) & 15
	goto bs
bt:
	if n != base.I32_wrap_i64(ab) {
		goto i
	}
	an = e + -8
	goto r
k:
	bm = L
	goto S
R:
	*(*int64)(unsafe.Add(a, uint32(e+-48))) = fe
	L = 1
	goto k
Q:
	if df != 0 {
		goto bI
	}
	dh = de + 32
bJ:
	bh = *(*int32)(unsafe.Add(a, uint32(dh)))
	gm = *(*int32)(unsafe.Add(a, uint32(bh)+1724))
	if gm == 0 {
		goto bK
	}
	K = *(*int32)(unsafe.Add(a, uint32(bh)+1720))
	di = -2
	dj = n * -480352335
	if uint32(dj) <= 1 {
		goto bL
	}
	ak = dj & di
bM:
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(bh)+1712)))
	al = int32(uint32(ak) >> (uint(dk) % 32))
	bi = *(*int32)(unsafe.Add(a, uint32(K+al<<2)))
	if bi == 0 {
		L = J
		goto k
	}
	dl = 32 - dk
	if K != 0 {
		goto bN
	}
	dm = 0
bO:
	bj = K + dm<<2
	if ak == bi&-2 {
		goto bP
	}
bQ:
	dn = -1
	do = int32(int64(dn<<(uint(dl)%32)) ^ int64(dn))
	dp = do & (al + 1)
	dq = *(*int32)(unsafe.Add(a, uint32(K+dp<<2)))
	if dq == 0 {
		L = J
		goto k
	}
	am = dp
	bk = dq
	bl = 2
bR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ak == bk&-2 {
		goto bS
	}
bT:
	dr = (am + bl) & do
	ds = *(*int32)(unsafe.Add(a, uint32(K+dr<<2)))
	if ds != 0 {
		am = dr
		bk = ds
		bl = bl + 1
		goto bR
	}
	L = J
	goto k
bu:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(n&-4096)+4)))
	gg = *(*int32)(unsafe.Add(a, uint32(gf<<2)+uint32(_consts[30])))
	dg = gg
	goto bv
bI:
	gl = *(*int32)(unsafe.Add(a, uint32(n-8)))
	dh = gl & -4
	goto bJ
bK:
	bm = 0
	goto S
bL:
	ak = di
	goto bM
bN:
	dm = int32(1) << (uint(dl) % 32)
	goto bO
U:
	if uint32(du) < 2 {
		L = J
		goto k
	}
	iE = *(*int64)(unsafe.Add(a, uint32(bj+dt<<4)+8))
	fe = iE
	goto R
bP:
	gn = *(*int32)(unsafe.Add(a, uint32(bj+al<<4)))
	if gn == n {
		dt = al
		du = bi
		goto U
	}
	goto bQ
bS:
	gp = *(*int32)(unsafe.Add(a, uint32(bj+am<<4)))
	if gp == n {
		dt = am
		du = bk
		goto U
	}
	goto bT
aP:
	bR = 0
	goto M
x:
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = af
	ep = base.I32_wrap_i64(af)
	if ep == 0 {
		goto L
	}
	gQ = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(af)>>32)))))
	if 2 <= uint32(gQ) {
		T = ep
		goto K
	}
	goto L
e:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(k)+72)))
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(dV)
	dW = -1
	iN = *(*int64)(unsafe.Add(a, uint32(d)+32))
	dX = bo
	bx = bp
	by = 1
	dY = dV
	cc = iN
bU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dZ = e + -32
	if dY != 0 {
		bz = dZ
		aL = cc
		bA = 1
		goto V
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	if d0 == 1 {
		goto bV
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = d0 | 1
	bz = e + -24
	aL = cc
	bA = 0
V:
	bB = *(*int32)(unsafe.Add(a, uint32(k)+80))
	bC = (dX + by) & int32(int64(dW<<(uint(32-gD)%32))^int64(dW))
	bD = bB + bC<<2
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bD
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(k)+72)))
	if bB != 0 {
		goto bW
	}
	d1 = 0
bX:
	d2 = bB + d1<<2 + bC*24
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = d2
	d3 = *(*int32)(unsafe.Add(a, uint32(bD)))
	if d3 == 0 {
		au = bz
		goto s
	}
	if d3&-2 != A {
		goto l
	}
	cd = *(*int64)(unsafe.Add(a, uint32(d2)))
	if 18446743528248705024 <= uint64(cd) {
		goto bY
	}
	d4 = 0
bZ:
	ae = *(*int64)(unsafe.Add(a, uint32(v)))
	if 18446743528248705024 <= uint64(ae) {
		goto b0
	}
	d5 = 0
b1:
	if d4 != d5 {
		goto l
	}
	p = base.I32_wrap_i64(cd)
	if ae&-4294967296 == -485331304448 {
		goto b2
	}
	d6 = e + -24
	bE = base.I32_wrap_i64(ae)
	if p == bE {
		au = d6
		goto s
	}
	d7 = 0
	if base.B2i32(p == d7)|base.B2i32(bE == d7) != 0 {
		goto l
	}
	Q = 0
	d8 = p & -1048576
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	if d9 == Q {
		goto b3
	}
	gH = *(*int32)(unsafe.Add(a, uint32(p-8)))
	ea = gH & 3
b4:
	if ea != 0 {
		goto W
	}
	gI = *(*int32)(unsafe.Add(a, uint32(p)))
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+4)))
	if gJ&16 == 0 {
		goto W
	}
	gK = *(*int32)(unsafe.Add(a, uint32(p)+8))
	fi = *(*int64)(unsafe.Add(a, uint32(gK-8)))
	if 1 < uint64(fi) {
		fj = fi
		goto X
	}
	bK = 0
Y:
	if bK == 0 {
		goto l
	}
	iQ = *(*int64)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	gP = Fn1423(m, bE, e+-8)
	a = m.M
	b = m.StepsLeft
	if gP == 0 {
		goto p
	}
	iR = *(*int64)(unsafe.Add(a, uint32(d)+56))
	if iQ == iR {
		au = d6
		goto s
	}
l:
	dX = bC
	bx = bD
	by = by + 1
	dY = bA
	cc = aL
	goto bU
aQ:
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(k)+72)))
	bo = int32(uint32(A) >> (uint(dx) % 32))
	dy = 2
	bp = bn + bo<<(uint(dy)%32)
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = bp
	dz = bn + int32(1)<<(uint(32-dx)%32)<<(uint(dy)%32) + bo*24
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = dz
	dA = *(*int32)(unsafe.Add(a, uint32(bp)))
	if dA == 0 {
		goto b5
	}
	if dA&-2 != A {
		goto e
	}
	cb = *(*int64)(unsafe.Add(a, uint32(dz)))
	if 18446743528248705024 <= uint64(cb) {
		goto b6
	}
	dB = 0
b7:
	ad = *(*int64)(unsafe.Add(a, uint32(v)))
	if 18446743528248705024 <= uint64(ad) {
		goto b8
	}
	dC = 0
b9:
	if dB != dC {
		goto e
	}
	o = base.I32_wrap_i64(cb)
	if ad&-4294967296 == -485331304448 {
		goto ca
	}
	bq = base.I32_wrap_i64(ad)
	if o == bq {
		goto Z
	}
	dD = 0
	if base.B2i32(o == dD)|base.B2i32(bq == dD) != 0 {
		goto e
	}
	N = 0
	dE = o & -1048576
	dF = *(*int32)(unsafe.Add(a, uint32(dE)))
	if dF == N {
		goto cb
	}
	gu = *(*int32)(unsafe.Add(a, uint32(o-8)))
	dG = gu & 3
cc:
	if dG != 0 {
		goto aa
	}
	gv = *(*int32)(unsafe.Add(a, uint32(o)))
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(gv)+4)))
	if gw&16 == 0 {
		goto aa
	}
	gx = *(*int32)(unsafe.Add(a, uint32(o)+8))
	fg = *(*int64)(unsafe.Add(a, uint32(gx-8)))
	if 1 < uint64(fg) {
		fh = fg
		goto ab
	}
	bw = 0
ac:
	if bw == 0 {
		goto e
	}
	iK = *(*int64)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	gC = Fn1423(m, bq, e+-8)
	a = m.M
	b = m.StepsLeft
	if gC == 0 {
		goto p
	}
	iL = *(*int64)(unsafe.Add(a, uint32(d)+56))
	if iK != iL {
		goto e
	}
Z:
	iM = *(*int64)(unsafe.Add(a, uint32(d)+40))
	af = iM
	goto x
b5:
	iI = *(*int64)(unsafe.Add(a, uint32(d)+40))
	af = iI
	goto x
b6:
	dB = base.I32_wrap_i64(int64(uint64(cb)>>32)) & 15
	goto b7
b8:
	dC = base.I32_wrap_i64(int64(uint64(ad)>>32)) & 15
	goto b9
ca:
	if o == base.I32_wrap_i64(ad) {
		goto Z
	}
	goto e
m:
	bw = P
	goto ac
ab:
	*(*int64)(unsafe.Add(a, uint32(e+-16))) = fh
	P = 1
	goto m
aa:
	if dF != 0 {
		goto cd
	}
	dH = dE + 32
ce:
	br = *(*int32)(unsafe.Add(a, uint32(dH)))
	gz = *(*int32)(unsafe.Add(a, uint32(br)+1724))
	if gz == 0 {
		goto cf
	}
	O = *(*int32)(unsafe.Add(a, uint32(br)+1720))
	dI = -2
	dJ = o * -480352335
	if uint32(dJ) <= 1 {
		goto cg
	}
	ao = dJ & dI
ch:
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(br)+1712)))
	ap = int32(uint32(ao) >> (uint(dK) % 32))
	bs = *(*int32)(unsafe.Add(a, uint32(O+ap<<2)))
	if bs == 0 {
		P = N
		goto m
	}
	dL = 32 - dK
	if O != 0 {
		goto ci
	}
	dM = 0
cj:
	bt = O + dM<<2
	if ao == bs&-2 {
		goto ck
	}
cl:
	dN = -1
	dO = int32(int64(dN<<(uint(dL)%32)) ^ int64(dN))
	dP = dO & (ap + 1)
	dQ = *(*int32)(unsafe.Add(a, uint32(O+dP<<2)))
	if dQ == 0 {
		P = N
		goto m
	}
	aq = dP
	bu = dQ
	bv = 2
cm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ao == bu&-2 {
		goto cn
	}
co:
	dR = (aq + bv) & dO
	dS = *(*int32)(unsafe.Add(a, uint32(O+dR<<2)))
	if dS != 0 {
		aq = dR
		bu = dS
		bv = bv + 1
		goto cm
	}
	P = N
	goto m
cb:
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(o&-4096)+4)))
	gt = *(*int32)(unsafe.Add(a, uint32(gs<<2)+uint32(_consts[30])))
	dG = gt
	goto cc
cd:
	gy = *(*int32)(unsafe.Add(a, uint32(o-8)))
	dH = gy & -4
	goto ce
cf:
	bw = 0
	goto ac
cg:
	ao = dI
	goto ch
ci:
	dM = int32(1) << (uint(dL) % 32)
	goto cj
ad:
	if uint32(dU) < 2 {
		P = N
		goto m
	}
	iJ = *(*int64)(unsafe.Add(a, uint32(bt+dT<<4)+8))
	fh = iJ
	goto ab
ck:
	gA = *(*int32)(unsafe.Add(a, uint32(bt+ap<<4)))
	if gA == o {
		dT = ap
		dU = bs
		goto ad
	}
	goto cl
cn:
	gB = *(*int32)(unsafe.Add(a, uint32(bt+aq<<4)))
	if gB == o {
		dT = aq
		dU = bu
		goto ad
	}
	goto co
s:
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = aL
	iS = *(*int64)(unsafe.Add(a, uint32(au)))
	af = iS
	goto x
bV:
	iO = *(*int64)(unsafe.Add(a, uint32(d)+40))
	bz = dZ
	aL = iO
	bA = 1
	goto V
bW:
	d1 = int32(1) << (uint(32-gE) % 32)
	goto bX
bY:
	d4 = base.I32_wrap_i64(int64(uint64(cd)>>32)) & 15
	goto bZ
b0:
	d5 = base.I32_wrap_i64(int64(uint64(ae)>>32)) & 15
	goto b1
b2:
	if p != base.I32_wrap_i64(ae) {
		goto l
	}
	au = e + -24
	goto s
n:
	bK = S
	goto Y
X:
	*(*int64)(unsafe.Add(a, uint32(e+-16))) = fj
	S = 1
	goto n
W:
	if d9 != 0 {
		goto cp
	}
	eb = d8 + 32
cq:
	bF = *(*int32)(unsafe.Add(a, uint32(eb)))
	gM = *(*int32)(unsafe.Add(a, uint32(bF)+1724))
	if gM == 0 {
		goto cr
	}
	R = *(*int32)(unsafe.Add(a, uint32(bF)+1720))
	ec = -2
	ed = p * -480352335
	if uint32(ed) <= 1 {
		goto cs
	}
	ar = ed & ec
ct:
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(bF)+1712)))
	as = int32(uint32(ar) >> (uint(ee) % 32))
	bG = *(*int32)(unsafe.Add(a, uint32(R+as<<2)))
	if bG == 0 {
		S = Q
		goto n
	}
	ef = 32 - ee
	if R != 0 {
		goto cu
	}
	eg = 0
cv:
	bH = R + eg<<2
	if ar == bG&-2 {
		goto cw
	}
cx:
	eh = -1
	ei = int32(int64(eh<<(uint(ef)%32)) ^ int64(eh))
	ej = ei & (as + 1)
	ek = *(*int32)(unsafe.Add(a, uint32(R+ej<<2)))
	if ek == 0 {
		S = Q
		goto n
	}
	at = ej
	bI = ek
	bJ = 2
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if ar == bI&-2 {
		goto cz
	}
cA:
	el = (at + bJ) & ei
	em = *(*int32)(unsafe.Add(a, uint32(R+el<<2)))
	if em != 0 {
		at = el
		bI = em
		bJ = bJ + 1
		goto cy
	}
	S = Q
	goto n
b3:
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(p&-4096)+4)))
	gG = *(*int32)(unsafe.Add(a, uint32(gF<<2)+uint32(_consts[30])))
	ea = gG
	goto b4
cp:
	gL = *(*int32)(unsafe.Add(a, uint32(p-8)))
	eb = gL & -4
	goto cq
cr:
	bK = 0
	goto Y
cs:
	ar = ec
	goto ct
cu:
	eg = int32(1) << (uint(ef) % 32)
	goto cv
ae:
	if uint32(eo) < 2 {
		S = Q
		goto n
	}
	iP = *(*int64)(unsafe.Add(a, uint32(bH+en<<4)+8))
	fj = iP
	goto X
cw:
	gN = *(*int32)(unsafe.Add(a, uint32(bH+as<<4)))
	if gN == p {
		en = as
		eo = bG
		goto ae
	}
	goto cx
cz:
	gO = *(*int32)(unsafe.Add(a, uint32(bH+at<<4)))
	if gO == p {
		en = at
		eo = bI
		goto ae
	}
	goto cA
aR:
	gX = *(*int32)(unsafe.Add(a, uint32(av)+4))
	gY = *(*int32)(unsafe.Add(a, uint32(gX)+68))
	gZ = m.G1
	g0 = *(*int32)(unsafe.Add(a, uint32(gZ+172)))
	if gY != g0 {
		goto g
	}
	goto aS
cB:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	et = 1
	if uint32(bM) <= uint32(et) {
		goto cC
	}
	eu = bM
cD:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = eu
	goto b
aU:
	g6 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bM = g6
	goto af
aV:
	g5 = *(*int32)(unsafe.Add(a, uint32(g)+196))
	bM = g5 + 1
	goto af
cC:
	eu = et
	goto cD
aW:
	m.StepsLeft = b - 1
	g9 = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if g9 == 0 {
		goto cB
	}
	goto aX
aY:
	ev = B + 24
	fl = *(*int64)(unsafe.Add(a, uint32(ev)))
	if uint64(fl) < 18446743571198377984 {
		goto o
	}
	V = base.I32_wrap_i64(fl)
	aw = V & -1048576
	hc = *(*int32)(unsafe.Add(a, uint32(aw)))
	if hc != 0 {
		goto o
	}
	bN = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	hd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bN)+8))))
	if hd == 0 {
		goto o
	}
	he = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw+int32(uint32(V)>>6)&16380-192)))))
	if int32(uint32(he)>>(uint(int32(uint32(V)>>3))%32))&1 != 0 {
		goto o
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(bN)+16)))
	if hf == 1 {
		goto cE
	}
cF:
	hk = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(V&-4096)+4)))
	hm = *(*int32)(unsafe.Add(a, uint32(hl<<2)+uint32(_consts[29])))
	m.StepsLeft = b - 1
	Fn3508(m, hk, V, hm)
	a = m.M
	b = m.StepsLeft
o:
	*(*int64)(unsafe.Add(a, uint32(ev))) = ag
	if uint64(ag) < 18446743571198377984 {
		goto f
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ag)&-1048576)))
	if h == 0 {
		goto f
	}
	ew = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if ew != B {
		goto y
	}
	ax = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if 2 <= uint32(ax) {
		goto cG
	}
	ho = *(*int32)(unsafe.Add(a, uint32(h)+196))
	ex = ho + ax
	if ex == 0 {
		goto y
	}
	bO = ex
cH:
	ey = base.B2i32(ax != 0)
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = ey
	ez = 2
	if uint32(bO) <= uint32(ez) {
		goto cI
	}
	eA = bO
cJ:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = eA - ey
cK:
	goto aZ
cE:
	hg = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)+68))
	hi = m.G1
	hj = *(*int32)(unsafe.Add(a, uint32(hi+172)))
	if hh != hj {
		goto o
	}
	goto cF
cL:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto cK
y:
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if hp != 1 {
		goto f
	}
	hq = *(*int32)(unsafe.Add(a, uint32(B&-1048576)))
	if hq != 0 {
		goto f
	}
	if ew != 0 {
		goto cM
	}
cN:
	*(*int64)(unsafe.Add(a, uint32(h)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = B
	hs = *(*int32)(unsafe.Add(a, uint32(h)+172))
	ht = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(hs) < uint32(ht) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, h, 21)
	a = m.M
	b = m.StepsLeft
	goto f
cG:
	if ax != 2 {
		goto y
	}
	hn = *(*int32)(unsafe.Add(a, uint32(h)+196))
	bO = hn + 2
	goto cH
cI:
	eA = ez
	goto cJ
cM:
	m.StepsLeft = b - 1
	hr = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if hr == 0 {
		goto cL
	}
	goto cN
a0:
	hy = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	hz = *(*int32)(unsafe.Add(a, uint32(hy)+68))
	hA = m.G1
	hB = *(*int32)(unsafe.Add(a, uint32(hA+172)))
	if hz != hB {
		goto h
	}
	goto a1
cO:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto a6
v:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if hH != 1 {
		goto c
	}
	hI = *(*int32)(unsafe.Add(a, uint32(q&-1048576)))
	if hI != 0 {
		goto c
	}
	if eD != 0 {
		goto cP
	}
cQ:
	*(*int64)(unsafe.Add(a, uint32(i)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = q
	hK = *(*int32)(unsafe.Add(a, uint32(i)+172))
	hL = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(hK) < uint32(hL) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, i, 21)
	a = m.M
	b = m.StepsLeft
	goto c
a2:
	if az != 2 {
		goto v
	}
	hF = *(*int32)(unsafe.Add(a, uint32(i)+196))
	bQ = hF + 2
	goto a3
a4:
	eH = eG
	goto a5
cP:
	m.StepsLeft = b - 1
	hJ = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if hJ == 0 {
		goto cO
	}
	goto cQ
a9:
	eL = j + 32
	goto ba
bb:
	hX = *(*int32)(unsafe.Add(a, uint32(C&-1048576)))
	if hX != 0 {
		goto d
	}
	goto bc
bd:
	bT = aA + 232
	hZ = *(*int32)(unsafe.Add(a, uint32(aB&-1048576)+32))
	Y = *(*int32)(unsafe.Add(a, uint32(hZ)))
	h0 = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[31])))
	if h0 == 0 {
		goto cR
	}
	aC = *(*int32)(unsafe.Add(a, uint32(bT)))
	h1 = *(*int32)(unsafe.Add(a, uint32(aC)+32))
	if uint32(h1) <= 71 {
		goto cS
	}
	aD = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	if aD == 0 {
		goto ag
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	bV = (0-bU)&7 + bU
	bW = bV + 72
	h3 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	if base.B2i32(uint32(h3) < uint32(bW))|base.B2i32(uint32(bW) < uint32(bU)) != 0 {
		goto ag
	}
	*(*int32)(unsafe.Add(a, uint32(aD)+4)) = bW
	if bV != 0 {
		Z = bV
		goto cT
	}
ag:
	m.StepsLeft = b - 1
	h4 = Fn2611(m, aC, 72)
	a = m.M
	b = m.StepsLeft
	bX = h4
cU:
	if bX == 0 {
		goto cV
	}
	Z = bX
cT:
	*(*int32)(unsafe.Add(a, uint32(Z))) = aB
	base.MemoryFill(m, Z+4, int32(0), int32(68))
	*(*int32)(unsafe.Add(a, uint32(aB)+16)) = Z
	aE = *(*int32)(unsafe.Add(a, uint32(bT)))
	aF = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	if aF != 0 {
		goto cW
	}
cX:
	h6 = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	if h6 == 0 {
		goto t
	}
	h7 = *(*int32)(unsafe.Add(a, uint32(aE)))
	aG = h7
ah:
	eS = 0
	if aG != 0 {
		goto cY
	}
	eW = eS
cZ:
	h9 = *(*int32)(unsafe.Add(a, uint32(bT)+4))
	if uint32(eW) < uint32(h9) {
		goto t
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[32]))))
	if ia == 0 {
		goto c0
	}
c1:
	r = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[33])))
	eY = *(*int32)(unsafe.Add(a, uint32(r)+144))
	id = *(*int32)(unsafe.Add(a, uint32(eY)))
	ie = *(*int32)(unsafe.Add(a, uint32(id)+968))
	if ie == 3 {
		goto t
	}
	ig = *(*int32)(unsafe.Add(a, uint32(r)+204))
	if ig != 99 {
		goto t
	}
	ih = *(*int32)(unsafe.Add(a, uint32(r)))
	*(*int32)(unsafe.Add(a, uint32(r)+208)) = ih
	ii = *(*int32)(unsafe.Add(a, uint32(r)+20))
	bZ = ii - 1
	eZ = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if uint32(eZ) <= uint32(bZ) {
		goto c2
	}
	ij = *(*int32)(unsafe.Add(a, uint32(r)+8))
	ik = *(*int32)(unsafe.Add(a, uint32(ij+bZ<<2)))
	*(*int32)(unsafe.Add(a, uint32(r)+204)) = 17
	*(*int32)(unsafe.Add(a, uint32(r))) = ik - -1048576
	il = *(*int32)(unsafe.Add(a, uint32(eY)))
	b0 = *(*int32)(unsafe.Add(a, uint32(il)+68))
	im = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(b0)+1260)), base.Ui32(int32(1))))
	in = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(b0)+1276)), uint32(in))
	m.StepsLeft = b - 1
	Fn7353(m, b0)
	a = m.M
	b = m.StepsLeft
t:
	b1 = Z
c3:
	if b1 == 0 {
		goto d
	}
	e0 = b1
	goto be
cR:
	b1 = 0
	goto c3
c2:
	m.StepsLeft = b - 1
	Fn10874(m, bZ, eZ)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cV:
	m.StepsLeft = b - 1
	Fn6691(m, 8424931)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cS:
	m.StepsLeft = b - 1
	h2 = Fn2612(m, aC, 72)
	a = m.M
	b = m.StepsLeft
	bX = h2
	goto cU
cW:
	bY = *(*int32)(unsafe.Add(a, uint32(aE)))
	if bY != aF {
		aG = bY
		goto ah
	}
	h5 = *(*int32)(unsafe.Add(a, uint32(aF)+4))
	if h5 != aF+16 {
		aG = bY
		goto ah
	}
	goto cX
cY:
	aH = aG
	eT = eS
c4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h8 = *(*int32)(unsafe.Add(a, uint32(aH)+4))
	eU = h8 + (eT - aH) - 16
	eV = *(*int32)(unsafe.Add(a, uint32(aH)))
	if eV != 0 {
		aH = eV
		eT = eU
		goto c4
	}
	eW = eU
	goto cZ
c0:
	eX = 1
	*(*uint8)(unsafe.Add(a, uint32(Y)+uint32(_consts[32]))) = uint8(eX)
	ib = *(*int32)(unsafe.Add(a, uint32(Y)+uint32(_consts[34])))
	ic = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ib)+2284)), base.Ui32(eX)))
	goto c1
}
func Fn2675(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cW, gi, d, f, gj, gk, cX, cY, gl, gm, cZ, gn, gp, c0, gq, bd int32
	var gr, I, be, gs, gt, av, gu, gv, aw, bf, bg, bh, gw, gx, bi, gy int32
	var gz, A, gA, gB, gC, V, c1, gD, gE, gF, k, gG, c2, c3, gH, c4 int32
	var gI, c5, gJ, c6, gK, gL, gM, gN, gO, gP, gQ, gR, c7, gS, gT, c8 int32
	var gU, l, gV, ax, gW, gX, ay, bj, bk, bl, gY, gZ, bm, g0, g1, e int32
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, q, hb, c9, da, db, hc, dc int32
	var dd, de, hd, df, bn, dg, he, dh, di, hf, az, dj, hg, dk, dl, hh int32
	var hi, dm, hj, W, dn, do, hk, dp, dq, hl, hm, B, bo, dr, bp, ds int32
	var dt, X, hn, du, ho, D, hp, J, dv, dw, dx, aA, aB, hq, hr, aC int32
	var bq, dy, dz, hs, ht, hu, br, hv, Y, dA, dB, hw, hx, dC, dD, Z int32
	var bs, hy, dE, hz, hA, hB, hC, hD, n, hE, dF, hF, aD, hG, hH, aE int32
	var bt, bu, bv, hI, hJ, bw, hK, hL, r, hM, dG, hN, hO, bx, hP, dH int32
	var dI, hQ, g, hR, hS, K, L, hT, hU, aa, dJ, dK, dL, by, dM, dN int32
	var aF, bz, bA, bB, bC, hV, dO, dP, bD, dQ, bE, dR, dS, bF, bG, bH int32
	var dT, hW, bI, dU, bJ, dV, bK, dW, dX, dY, ab, ac, ad, dZ, d0, ae int32
	var d1, hX, hY, d2, d3, hZ, d4, h0, d5, h1, aG, h2, h3, h4, h5, af int32
	var d6, d7, h6, d8, d9, h7, h8, ea, eb, bL, h9, ag, ec, ed, ia, ee int32
	var ef, ib, ic, eg, eh, bM, bN, id, bO, ie, ei, bP, ej, ek, ig, ih int32
	var ii, ij, ik, el, aH, E, il, im, em, in, io, ip, bQ, iq, en, eo int32
	var ep, eq, ir, bR, s, er, es, is, et, eu, it, ev, iu, iv, ew, iw int32
	var F, ix, iy, ex, iz, iA, iB, bS, iC, ey, ez, iD, eA, iE, iF, N int32
	var eB, ah, eC, bT, iG, eD, iH, iI, eE, O, eF, bU, eG, eH, iJ, P int32
	var eI, eJ, eK, aI, aJ, iK, iL, aK, bV, eL, eM, iM, iN, iO, bW, iP int32
	var ai, eN, eO, iQ, iR, eP, eQ, aj, bX, iS, eR, iT, iU, iV, iW, iX int32
	var o, iY, eS, iZ, aL, i0, i1, aM, bY, bZ, b0, i2, i3, b1, i4, i5 int32
	var t, i6, eT, i7, i8, b2, i9, eU, eV, ja, h, jb, jc, Q, R, jd int32
	var je, ak, eW, eX, eY, b3, eZ, e0, aN, b4, b5, b6, b7, jf, e1, e2 int32
	var b8, e3, b9, e4, e5, ca, cb, cc, e6, jg, cd, e7, ce, e8, cf, e9 int32
	var fa, fb, al, am, an, fc, fd, ao, fe, jh, ji, ff, fg, jj, fh, jk int32
	var fi, jl, jm, aO, jn, jo, aP, cg, ch, ci, jp, jq, cj, jr, js, u int32
	var jt, fj, ju, jv, ck, C, jw, S, fk, fl, fm, aQ, aR, jx, jy, aS int32
	var cl, fn, fo, jz, jA, jB, cm, jC, ap, fp, fq, jD, jE, fr, fs, aq int32
	var cn, jF, ft, jG, jH, jI, jJ, jK, G, jL, fu, jM, aT, jN, jO, aU int32
	var co, cp, cq, jP, jQ, cr, jR, jS, v, jT, fv, jU, jV, cs, jW, fw int32
	var jX, aV, jY, jZ, aW, j0, aX, H, j1, j2, fx, j3, j4, j5, ct, j6 int32
	var fy, fz, j7, j8, cu, w, fA, fB, j9, fC, fD, ka, fE, kb, kc, fF int32
	var kd, ar, fG, cv, ke, fH, kf, kg, fI, fJ, fK, kh, fL, fM, cw, ki int32
	var T, U, kj, as, fN, fO, kk, fP, fQ, kl, km, fR, fS, cx, kn, at int32
	var fT, fU, ko, fV, fW, kp, kq, fX, fY, cy, cz, au, kr, fZ, ks, aY int32
	var kt, ku, aZ, cA, cB, cC, kv, kw, cD, kx, ky, x, kz, a0, kA, kB int32
	var kC, kD, kE, kF, kG, f0, kH, kI, a1, a2, kJ, kK, a3, cE, cF, cG int32
	var kL, kM, cH, kN, kO, y, a4, kP, kQ, a5, cI, cJ, cK, kR, kS, cL int32
	var kT, kU, j, kV, kW, kX, kY, kZ, cM, z, f1, f2, k0, f3, f4, k1 int32
	var f5, k2, k3, f6, k4, k5, k6, k7, k8, cN, a6, k9, la, a7, a8, lb int32
	var lc, a9, cO, cP, cQ, ld, le, cR, lf, lg, p, lh, li, lj, lk, ba int32
	var bb, ll, lm, bc, cS, cT, cU, ln, lo, cV, lp, lq, i, lr, f7, ls int32
	var lt, lu, lv, lw, lx, f8, c int32
	var ly, lz, f9, lA, ga, lB, lC, gb, gc, lD, gd, ge, lE, lF, gf, lG int64
	var gg, gh, lH, lI int64
	cW = 0
	gi = m.G0
	d = gi - 80
	m.G0 = d
	f = l0 + 948
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gj != 0 {
		goto ae
	}
	cY = 0
	m.StepsLeft = b - 1
	gl = Fn3324(m, f, d+39, cY)
	a = m.M
	b = m.StepsLeft
	if gl == cY {
		c = cW
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gm + cZ
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gn - cZ) & 3
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+39)))
	c0 = gp
af:
	switch c0&255 - 8 {
	case 0, 7:
		goto ag
	default:
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = V
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gD = *(*int32)(unsafe.Add(a, uint32(c1)+16))
	if gD == V {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 232, 0, 1)
	a = m.M
	b = m.StepsLeft
	c = V
a:
	m.G0 = d + 80
	m.StepsLeft = b
	return c
ae:
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(gk+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+39)) = uint8(cX)
	c0 = cX
	goto af
ag:
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gq + bd
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gr - bd) & 3
	I = 0
	m.StepsLeft = b - 1
	be = Fn2649(m, l0, I, l1, bd, I, I)
	a = m.M
	b = m.StepsLeft
	if be == I {
		c = I
		goto a
	}
	m.StepsLeft = b - 1
	gs = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if gs == 0 {
		c = I
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ly = *(*int64)(unsafe.Add(a, uint32(l0+gt<<5+628)))
	lz = int64(*(*uint32)(unsafe.Add(a, uint32(be)+4)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	gu = *(*int32)(unsafe.Add(a, uint32(av)+32))
	if uint32(gu) <= 19 {
		goto aj
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bg = (0-bf)&7 + bf
	bh = bg + 20
	gw = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if base.B2i32(uint32(gw) < uint32(bh))|base.B2i32(uint32(bh) < uint32(bf)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bh
	if bg != 0 {
		A = bg
		goto t
	}
s:
	m.StepsLeft = b - 1
	gx = Fn2611(m, av, 20)
	a = m.M
	b = m.StepsLeft
	bi = gx
ak:
	if bi != 0 {
		A = bi
		goto t
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	gz = 1
	*(*uint8)(unsafe.Add(a, uint32(gy)+73)) = uint8(gz)
	c = 0
	goto a
t:
	gA = 1002
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(gA)
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	gC = gB & 248
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(gC)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = ly&-4294967296 | lz
	c = A
	goto a
aj:
	m.StepsLeft = b - 1
	gv = Fn2612(m, av, 20)
	a = m.M
	b = m.StepsLeft
	bi = gv
	goto ak
al:
	k = l0 + 628
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f9 = int64(*(*uint32)(unsafe.Add(a, uint32(k+gG<<5))))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if c2 != 0 {
		goto am
	}
	c5 = 0
	m.StepsLeft = b - 1
	gJ = Fn3324(m, f, d+79, c5)
	a = m.M
	b = m.StepsLeft
	if gJ == c5 {
		c = V
		goto a
	}
an:
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+78)) = uint8(c6)
	gK = *(*int32)(unsafe.Add(a, uint32(l0)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	m.StepsLeft = b - 1
	gM = m.T0[gL].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM)+29)))
	if gN&4 == c6 {
		goto j
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if gO != 60 {
		goto j
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gP != 0 {
		goto ao
	}
	c7 = 0
	m.StepsLeft = b - 1
	gS = Fn3324(m, f, d+78, c7)
	a = m.M
	b = m.StepsLeft
	if gS == c7 {
		c = V
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gT + c8
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gU - c8) & 3
j:
	l = l0 + 920
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lA = *(*int64)(unsafe.Add(a, uint32(k+gV<<5)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	gW = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	if uint32(gW) <= 31 {
		goto ap
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ay == 0 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bk = (0-bj)&7 + bj
	bl = bk + 32
	gY = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if base.B2i32(uint32(gY) < uint32(bl))|base.B2i32(uint32(bl) < uint32(bj)) != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bl
	if bk != 0 {
		e = bk
		goto v
	}
u:
	m.StepsLeft = b - 1
	gZ = Fn2611(m, ax, 32)
	a = m.M
	b = m.StepsLeft
	bm = gZ
aq:
	if bm != 0 {
		e = bm
		goto v
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l)))
	g1 = 1
	*(*uint8)(unsafe.Add(a, uint32(g0)+73)) = uint8(g1)
	c = 0
	goto a
ah:
	gE = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+4)))
	if gF&2 != 0 {
		goto al
	}
	goto ai
am:
	c3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c2 - c3
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	c4 = (gH + c3) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = c4
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c4<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+79)) = uint8(gI)
	goto an
ao:
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(gQ+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+78)) = uint8(gR)
	goto j
v:
	g2 = 1080
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(g2)
	ga = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ga
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = ga
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = lA
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 16
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	g4 = g3 & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(g4)
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if g5 == 20 {
		goto ar
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	m.StepsLeft = b - 1
	g9 = m.T0[g8].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+29)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if base.B2i32(ha&4 == 0)|base.B2i32(q != 60) != 0 {
		goto w
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+78)))
	if hb != 101 {
		goto w
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if c9 != 0 {
		goto as
	}
	dd = d + 40
	de = 0
	m.StepsLeft = b - 1
	hd = Fn3324(m, f, dd, de)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if hd == de {
		az = df
		goto x
	}
	bn = df
	dg = dd
at:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if he == 101 {
		az = bn
		goto x
	}
	dh = 1
	di = bn + dh
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = di
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hf - dh) & 3
	az = di
x:
	if az != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	hh = Fn3324(m, f, d+40, 2)
	a = m.M
	b = m.StepsLeft
	if hh == 0 {
		goto av
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	dm = hi
aw:
	if dm&255 == 56 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 142, 0, 1)
	a = m.M
	b = m.StepsLeft
av:
	c = 0
	goto a
ap:
	m.StepsLeft = b - 1
	gX = Fn2612(m, ax, 32)
	a = m.M
	b = m.StepsLeft
	bm = gX
	goto aq
k:
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fZ = kr << 5
	lG = *(*int64)(unsafe.Add(a, uint32(k+fZ)))
	ks = *(*int32)(unsafe.Add(a, uint32(l0+fZ+640)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kt = *(*int32)(unsafe.Add(a, uint32(aY)+32))
	if uint32(kt) <= 23 {
		goto ay
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if aZ == 0 {
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	cB = (0-cA)&7 + cA
	cC = cB + 24
	kv = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if base.B2i32(uint32(kv) < uint32(cC))|base.B2i32(uint32(cC) < uint32(cA)) != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = cC
	if cB != 0 {
		x = cB
		goto z
	}
y:
	m.StepsLeft = b - 1
	kw = Fn2611(m, aY, 24)
	a = m.M
	b = m.StepsLeft
	cD = kw
az:
	if cD != 0 {
		x = cD
		goto z
	}
	kx = *(*int32)(unsafe.Add(a, uint32(l)))
	ky = 1
	*(*uint8)(unsafe.Add(a, uint32(kx)+73)) = uint8(ky)
	c = 0
	goto a
ar:
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lB = *(*int64)(unsafe.Add(a, uint32(k+g6<<5)))
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(lB)
	cz = 0
	au = 1
	goto k
w:
	if q != 101 {
		goto aA
	}
	bO = 0
	m.StepsLeft = b - 1
	ie = Fn2711(m, l0, e)
	a = m.M
	b = m.StepsLeft
	if ie == bO {
		c = bO
		goto a
	}
	T = bO
	U = 1
b:
	kj = m.G0
	as = kj - 16
	m.G0 = as
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fN != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	kl = Fn3324(m, l0+948, as+15, 2)
	a = m.M
	b = m.StepsLeft
	if kl == 0 {
		goto aC
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(as)+15)))
	fR = km
aD:
	if 61 == fR {
		goto aE
	}
	fS = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 222, fS)
	a = m.M
	b = m.StepsLeft
	cx = fS
A:
	m.G0 = as + 16
	if cx == 0 {
		goto aF
	}
	kn = m.G0
	at = kn - 16
	m.G0 = at
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fT != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	kp = Fn3324(m, l0+948, at+15, 2)
	a = m.M
	b = m.StepsLeft
	if kp == 0 {
		goto aH
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(at)+15)))
	fX = kq
aI:
	if 20 == fX {
		goto aJ
	}
	fY = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 252, fY)
	a = m.M
	b = m.StepsLeft
	cy = fY
B:
	m.G0 = at + 16
	if cy == 0 {
		c = 0
		goto a
	}
	cz = T
	au = U
	goto k
as:
	da = 1
	db = c9 - da
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = db
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dc = (hc + da) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dc
	bn = db
	dg = l0 + dc<<5 + 624
	goto at
ax:
	hj = m.G0
	W = hj - 16
	m.G0 = W
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dn != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	hl = Fn3324(m, l0+948, W+15, 2)
	a = m.M
	b = m.StepsLeft
	if hl == 0 {
		X = 0
		goto c
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(W)+15)))
	B = hm
aL:
	bo = 1
	dr = 28
	bp = 255
	if base.B2i32(uint32((B-dr)&bp) < uint32(dr))|base.B2i32(uint32((B-73)&bp) < 6)|(base.B2i32(B == 17)|base.B2i32(uint32((B-56)&bp) < 16)) != 0 {
		X = bo
		goto c
	}
	ds = B - 72
	if 35 <= uint32(ds&255) {
		goto aM
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(ds))%64)))&1|base.B2i32(uint32((B-25)&255) < 3) != 0 {
		X = bo
		goto c
	}
aN:
	dt = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 255, dt, 1)
	a = m.M
	b = m.StepsLeft
	X = dt
c:
	m.G0 = W + 16
	if X == 0 {
		goto aO
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	du = 5
	ho = *(*int32)(unsafe.Add(a, uint32(k+hn<<(uint(du)%32))))
	D = 0
	hp = m.G0
	J = hp - 32
	m.G0 = J
	dv = l0 + 624
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dx = dw << (uint(du) % 32)
	aA = dv + dx
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if uint32((aB-17)&255) <= 1 {
		goto aP
	}
	m.StepsLeft = b - 1
	hx = Fn3364(m, aB&255)
	a = m.M
	b = m.StepsLeft
	dC = aB
	dD = dx
	Z = hx
aQ:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+dD+628)))
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(hy)+8))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+5)))
	if hz&1 == 0 {
		goto aR
	}
aS:
	if Z == 536871040 {
		goto aT
	}
	if Z != 536870925 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 8432773
	m.StepsLeft = b - 1
	hB = Fn2688(m, l0, bs, 171, J)
	a = m.M
	b = m.StepsLeft
	if hB == 0 {
		goto l
	}
	n = 536870925
m:
	m.G0 = J + 32
	if n == 0 {
		c = D
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lC = *(*int64)(unsafe.Add(a, uint32(l0+hE<<5+628)))
	if n == 536870925 {
		goto aU
	}
aV:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hG = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	if uint32(hG) <= 23 {
		goto aW
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aE == 0 {
		goto D
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bu = (0-bt)&7 + bt
	bv = bu + 24
	hI = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if base.B2i32(uint32(hI) < uint32(bv))|base.B2i32(uint32(bv) < uint32(bt)) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bv
	if bu != 0 {
		r = bu
		goto E
	}
D:
	m.StepsLeft = b - 1
	hJ = Fn2611(m, aD, 24)
	a = m.M
	b = m.StepsLeft
	bw = hJ
aX:
	if bw != 0 {
		r = bw
		goto E
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hL = 1
	*(*uint8)(unsafe.Add(a, uint32(hK)+73)) = uint8(hL)
	bx = 0
aY:
	if bx == 0 {
		c = D
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dH = 5
	gb = *(*int64)(unsafe.Add(a, uint32(k+hP<<(uint(dH)%32))))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = gb
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gb
	dI = 0
	m.StepsLeft = b - 1
	hQ = Fn2682(m, l0, n, dH, d+8, dI)
	a = m.M
	b = m.StepsLeft
	if hQ == dI {
		c = D
		goto a
	}
	g = d + 40
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+96))
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(hS)+12))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(L)+392)))
	if hT != 0 {
		goto aZ
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if d0 != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	gc = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gc
	*(*int64)(unsafe.Add(a, uint32(g))) = gc
	hZ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(hZ)
F:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if d4 != 0 {
		goto a2
	}
	d5 = h0
a3:
	h1 = 1
	*(*uint8)(unsafe.Add(a, uint32(d5)+13)) = uint8(h1)
	m.StepsLeft = b - 1
	aG = Fn11118(m, l, ho, bx, 1082)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		c = D
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(h3))) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aG + 12
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h4 + 1
	h5 = m.G0
	af = h5 - 16
	m.G0 = af
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if d6 != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	h7 = Fn3324(m, l0+948, af+15, 2)
	a = m.M
	b = m.StepsLeft
	if h7 == 0 {
		goto a5
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+15)))
	ea = h8
a6:
	if 61 == ea {
		goto a7
	}
	eb = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 222, eb)
	a = m.M
	b = m.StepsLeft
	bL = eb
G:
	m.G0 = af + 16
	if bL == 0 {
		c = D
		goto a
	}
	h9 = m.G0
	ag = h9 - 16
	m.G0 = ag
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ec != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	ib = Fn3324(m, l0+948, ag+15, 2)
	a = m.M
	b = m.StepsLeft
	if ib == 0 {
		goto a9
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+15)))
	eg = ic
ba:
	if 20 == eg {
		goto bb
	}
	eh = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 252, eh)
	a = m.M
	b = m.StepsLeft
	bM = eh
H:
	m.G0 = ag + 16
	if bM != 0 {
		cz = 0
		au = 2
		goto k
	}
	c = D
	goto a
au:
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = az - dj
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dk = (hg + dj) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dk
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dk<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(dl)
	dm = dl
	goto aw
aK:
	do = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dn - do
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dp = (hk + do) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dp
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dp<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(W)+15)) = uint8(dq)
	B = dq
	goto aL
aM:
	if uint32((B-25)&255) < 3 {
		X = bo
		goto c
	}
	goto aN
aO:
	c = 0
	goto a
bc:
	m.StepsLeft = b - 1
	Fn10874(m, bq, dz)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	hq = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if aC&-268435456 == 268435456 {
		goto bd
	}
	br = aC & -268238848
	if br != 537001984 {
		goto be
	}
	Y = 2
d:
	if Y != hr-hq {
		goto bf
	}
	dA = aB
bg:
	dB = dw << 5
	hw = *(*int32)(unsafe.Add(a, uint32(dv+dB)+16))
	dC = dA
	dD = dB
	Z = hw
	goto aQ
bd:
	bq = aC & 268435455
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+276))
	if uint32(dz) <= uint32(bq) {
		goto bc
	}
	hs = *(*int32)(unsafe.Add(a, uint32(dy)+272))
	ht = *(*int32)(unsafe.Add(a, uint32(hs+bq<<2)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+4))
	Y = hu
	goto d
bh:
	Y = 3
	goto d
be:
	if br == 536936448 {
		Y = 1
		goto d
	}
	if br != 536870912 {
		goto bh
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aC&65535*12)+uint32(_consts[35])))
	Y = hv
	goto d
bf:
	dA = 126
	goto bg
l:
	n = 0
	goto m
aT:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 8482065
	m.StepsLeft = b - 1
	hD = Fn2688(m, l0, bs, 171, J+16)
	a = m.M
	b = m.StepsLeft
	if hD != 0 {
		n = 536871040
		goto m
	}
	goto l
C:
	m.StepsLeft = b - 1
	hC = Fn2679(m, l0, Z, bs, D, dC&255)
	a = m.M
	b = m.StepsLeft
	if hC == 0 {
		goto l
	}
	n = Z
	goto m
aR:
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(dE)+33)))
	if hA&64 == 0 {
		goto C
	}
	goto aS
aU:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hF = *(*int32)(unsafe.Add(a, uint32(dF)+168))
	*(*int32)(unsafe.Add(a, uint32(dF)+168)) = hF + 1
	goto aV
E:
	hM = 1030
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(hM)
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(dG)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dG
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = lC
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	hO = hN & 248
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(hO)
	bx = r
	goto aY
aW:
	m.StepsLeft = b - 1
	hH = Fn2612(m, aD, 24)
	a = m.M
	b = m.StepsLeft
	bw = hH
	goto aX
aZ:
	hU = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if hU == 0 {
		ab = K
		ac = K
		ad = K
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	dK = 32 - dJ
	if aa != 0 {
		goto bi
	}
	dL = 0
bj:
	by = aa + dL<<2
	dM = -2
	dN = n * -1640531527
	if uint32(dN) <= 1 {
		goto bk
	}
	aF = dN & dM
bl:
	bz = int32(uint32(aF) >> (uint(dJ) % 32))
	bA = by + bz<<4
	bB = aa + bz<<2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC == 0 {
		ab = bA
		ac = bB
		ad = K
		goto e
	}
	if aF == bC&-2 {
		goto bm
	}
bn:
	dO = -1
	dP = int32(int64(dO<<(uint(dK)%32)) ^ int64(dO))
	bD = dP & (bz + 1)
	dQ = by + bD<<4
	bE = aa + bD<<2
	dR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dR == 0 {
		ab = dQ
		ac = bE
		ad = K
		goto e
	}
	dS = bD
	bF = dQ
	bG = 2
	bH = dR
	dT = bE
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF == bH&-2 {
		goto bp
	}
bq:
	bI = (dS + bG) & dP
	dU = by + bI<<4
	bJ = aa + bI<<2
	dV = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dV != 0 {
		dS = bI
		bF = dU
		bG = bG + 1
		bH = dV
		dT = bJ
		goto bo
	}
	ab = dU
	ac = bJ
	ad = K
e:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(dZ)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	goto F
bi:
	dL = int32(1) << (uint(dK) % 32)
	goto bj
bk:
	aF = dM
	goto bl
I:
	if 1 < uint32(dW) {
		goto br
	}
	dY = 0
bs:
	ab = bK
	ac = dX
	ad = dY
	goto e
bm:
	hV = *(*int32)(unsafe.Add(a, uint32(bA)))
	if n == hV {
		bK = bA
		dW = bC
		dX = bB
		goto I
	}
	goto bn
bp:
	hW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if n == hW {
		bK = bF
		dW = bH
		dX = dT
		goto I
	}
	goto bq
br:
	dY = bK
	goto bs
a0:
	ae = L + 8
	d1 = d0 << 4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if hX == n {
		goto bu
	}
	d2 = 16
	d3 = d1 - d2
	if d3 != 0 {
		ae = ae + d2
		d1 = d3
		goto bt
	}
	goto a1
bu:
	hY = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(hY)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto F
a2:
	d5 = d4
	goto a3
a4:
	d7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = d6 - d7
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d8 = (h6 + d7) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = d8
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d8<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(af)+15)) = uint8(d9)
	ea = d9
	goto a6
a5:
	bL = 0
	goto G
a7:
	bL = 1
	goto G
a8:
	ed = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ec - ed
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ee = (ia + ed) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ee
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ee<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ag)+15)) = uint8(ef)
	eg = ef
	goto ba
a9:
	bM = 0
	goto H
bb:
	bM = 1
	goto H
bv:
	ei = 28
	bP = 255
	if base.B2i32(uint32((q-ei)&bP) < uint32(ei))|base.B2i32(uint32((q-73)&bP) < 6)|(base.B2i32(q == 17)|base.B2i32(uint32((q-56)&bP) < 16)) == 0 {
		goto bw
	}
bx:
	ek = 1
by:
	if ek != 0 {
		goto bz
	}
	fM = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 205, fM, 1)
	a = m.M
	b = m.StepsLeft
	c = fM
	goto a
aA:
	if q != 13 {
		goto bv
	}
	bN = 0
	m.StepsLeft = b - 1
	id = Fn2710(m, l0, e)
	a = m.M
	b = m.StepsLeft
	if id == bN {
		c = bN
		goto a
	}
	T = bN
	U = 1
	goto b
bA:
	cw = 0
	m.StepsLeft = b - 1
	ki = Fn2711(m, l0, e)
	a = m.M
	b = m.StepsLeft
	if ki == cw {
		c = cw
		goto a
	}
	T = cw
	U = aW
	goto b
bB:
	ek = base.B2i32(uint32((q-25)&255) < 3)
	goto by
bw:
	ej = q - 72
	if base.B2i32(35 <= uint32(ej&255))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(ej))%64)))&1 == 0) != 0 {
		goto bB
	}
	goto bx
bz:
	ig = *(*int32)(unsafe.Add(a, uint32(l0)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	m.StepsLeft = b - 1
	ii = m.T0[ih].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+29)))
	if ij&2 == 0 {
		goto f
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if ik != 68 {
		goto f
	}
	el = 0
	aH = d + 79
	E = f - 948
	il = *(*int32)(unsafe.Add(a, uint32(E)+756))
	if il != 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	io = Fn3324(m, f, aH, el)
	a = m.M
	b = m.StepsLeft
	if io != 0 {
		goto bD
	}
	en = 0
bE:
	eo = en
bF:
	if eo == 0 {
		c = el
		goto a
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if ep == 3 {
		goto f
	}
	if ep == 61 {
		goto bG
	}
bH:
	N = 0
	eB = d + 79
	ah = f - 948
	eC = *(*int32)(unsafe.Add(a, uint32(ah)+756))
	if eC != 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	iI = Fn3324(m, f, eB, N)
	a = m.M
	b = m.StepsLeft
	eE = iI
bJ:
	if eE == 0 {
		c = N
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	eF = 28
	bU = 255
	if base.B2i32(uint32((O-eF)&bU) < uint32(eF))|base.B2i32(uint32((O-73)&bU) < 6)|(base.B2i32(O == 17)|base.B2i32(uint32((O-56)&bU) < 16)) == 0 {
		goto bK
	}
bL:
	eH = 1
bM:
	if eH == 0 {
		goto bN
	}
	iJ = m.G0
	P = iJ - 32
	m.G0 = P
	eI = l0 + 624
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eK = eJ << 5
	aI = eI + eK
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if uint32((aJ-17)&255) <= 1 {
		goto bO
	}
	m.StepsLeft = b - 1
	iR = Fn3364(m, aJ&255)
	a = m.M
	b = m.StepsLeft
	eP = aJ
	eQ = eK
	aj = iR
bP:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+eQ+628)))
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(iS)+8))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+5)))
	if iT&1 == 0 {
		goto bQ
	}
bR:
	if aj == 536871040 {
		goto bS
	}
	if aj != 536870925 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 8432773
	m.StepsLeft = b - 1
	iV = Fn2688(m, l0, bX, 171, P)
	a = m.M
	b = m.StepsLeft
	if iV == 0 {
		goto n
	}
	o = 536870925
o:
	m.G0 = P + 32
	if o == 0 {
		c = N
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lD = *(*int64)(unsafe.Add(a, uint32(l0+iY<<5+628)))
	if o == 536870925 {
		goto bT
	}
bU:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	i0 = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	if uint32(i0) <= 23 {
		goto bV
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if aM == 0 {
		goto K
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bZ = (0-bY)&7 + bY
	b0 = bZ + 24
	i2 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if base.B2i32(uint32(i2) < uint32(b0))|base.B2i32(uint32(b0) < uint32(bY)) != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = b0
	if bZ != 0 {
		t = bZ
		goto L
	}
K:
	m.StepsLeft = b - 1
	i3 = Fn2611(m, aL, 24)
	a = m.M
	b = m.StepsLeft
	b1 = i3
bW:
	if b1 != 0 {
		t = b1
		goto L
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	i5 = 1
	*(*uint8)(unsafe.Add(a, uint32(i4)+73)) = uint8(i5)
	b2 = 0
bX:
	if b2 == 0 {
		c = N
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eU = 5
	gd = *(*int64)(unsafe.Add(a, uint32(k+i9<<(uint(eU)%32))))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = gd
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gd
	eV = 0
	m.StepsLeft = b - 1
	ja = Fn2682(m, l0, o, eU, d+16, eV)
	a = m.M
	b = m.StepsLeft
	if ja == eV {
		c = N
		goto a
	}
	h = d + 40
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+96))
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(jc)+12))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(R)+392)))
	if jd != 0 {
		goto bY
	}
	fd = *(*int32)(unsafe.Add(a, uint32(R)))
	if fd != 0 {
		goto bZ
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	ge = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ge
	*(*int64)(unsafe.Add(a, uint32(h))) = ge
	jj = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(jj)
M:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+40))
	jk = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if fh != 0 {
		goto b1
	}
	fi = jk
b2:
	jl = 1
	*(*uint8)(unsafe.Add(a, uint32(fi)+13)) = uint8(jl)
	T = b2
	U = cW
	goto b
f:
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lE = *(*int64)(unsafe.Add(a, uint32(l0+jm<<5+628)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	jn = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	if uint32(jn) <= 23 {
		goto b3
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP == 0 {
		goto N
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ch = (0-cg)&7 + cg
	ci = ch + 24
	jp = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if base.B2i32(uint32(jp) < uint32(ci))|base.B2i32(uint32(ci) < uint32(cg)) != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ci
	if ch != 0 {
		u = ch
		goto O
	}
N:
	m.StepsLeft = b - 1
	jq = Fn2611(m, aO, 24)
	a = m.M
	b = m.StepsLeft
	cj = jq
b4:
	if cj != 0 {
		u = cj
		goto O
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	js = 1
	*(*uint8)(unsafe.Add(a, uint32(jr)+73)) = uint8(js)
	ck = 0
b5:
	if ck == 0 {
		goto b6
	}
	C = 0
	jw = m.G0
	S = jw - 32
	m.G0 = S
	fk = l0 + 624
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fm = fl << 5
	aQ = fk + fm
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if uint32((aR-17)&255) <= 1 {
		goto b7
	}
	m.StepsLeft = b - 1
	jE = Fn3364(m, aR&255)
	a = m.M
	b = m.StepsLeft
	fr = aR
	fs = fm
	aq = jE
b8:
	cn = *(*int32)(unsafe.Add(a, uint32(l0+fs+628)))
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(jF)+8))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+5)))
	if jG&1 == 0 {
		goto b9
	}
ca:
	if aq == 536871040 {
		goto cb
	}
	if aq != 536870925 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 8432773
	m.StepsLeft = b - 1
	jI = Fn2688(m, l0, cn, 171, S)
	a = m.M
	b = m.StepsLeft
	if jI == 0 {
		goto p
	}
	G = 536870925
q:
	m.G0 = S + 32
	if G == 0 {
		c = C
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lF = *(*int64)(unsafe.Add(a, uint32(l0+jL<<5+628)))
	if G == 536870925 {
		goto cc
	}
cd:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	jN = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	if uint32(jN) <= 23 {
		goto ce
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if aU == 0 {
		goto Q
	}
	co = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cp = (0-co)&7 + co
	cq = cp + 24
	jP = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if base.B2i32(uint32(jP) < uint32(cq))|base.B2i32(uint32(cq) < uint32(co)) != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cq
	if cp != 0 {
		v = cp
		goto R
	}
Q:
	m.StepsLeft = b - 1
	jQ = Fn2611(m, aT, 24)
	a = m.M
	b = m.StepsLeft
	cr = jQ
cf:
	if cr != 0 {
		v = cr
		goto R
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	jS = 1
	*(*uint8)(unsafe.Add(a, uint32(jR)+73)) = uint8(jS)
	cs = 0
cg:
	if cs == 0 {
		c = C
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gf = *(*int64)(unsafe.Add(a, uint32(k+jW<<5)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = gf
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gf
	fw = 0
	m.StepsLeft = b - 1
	jX = Fn2682(m, l0, G, 9, d+24, fw)
	a = m.M
	b = m.StepsLeft
	if jX == fw {
		c = C
		goto a
	}
	m.StepsLeft = b - 1
	aV = Fn11119(m, l, ck, cs, 1081)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		c = C
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aV + 12
	aW = 1
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j0 + aW
	aX = d + 79
	H = f - 948
	j1 = *(*int32)(unsafe.Add(a, uint32(H)+756))
	if j1 != 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	j4 = Fn3324(m, f, aX, 0)
	a = m.M
	b = m.StepsLeft
	if j4 != 0 {
		goto ci
	}
	fy = 0
cj:
	fz = fy
ck:
	if fz == 0 {
		c = C
		goto a
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if j7 != 3 {
		T = C
		U = aW
		goto b
	}
	j8 = m.G0
	cu = j8 - 16
	m.G0 = cu
	w = f - 948
	fA = *(*int32)(unsafe.Add(a, uint32(w)+756))
	if fA != 0 {
		goto cl
	}
	fD = cu + 15
	m.StepsLeft = b - 1
	ka = Fn3324(m, f, fD, 0)
	a = m.M
	b = m.StepsLeft
	if ka == 0 {
		goto S
	}
	fE = fD
cm:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	if kb == 3 {
		goto S
	}
	kc = *(*int32)(unsafe.Add(a, uint32(w)+756))
	fF = 1
	*(*int32)(unsafe.Add(a, uint32(w)+756)) = kc + fF
	kd = *(*int32)(unsafe.Add(a, uint32(w)+752))
	*(*int32)(unsafe.Add(a, uint32(w)+752)) = (kd - fF) & 3
S:
	m.G0 = cu + 16
	ar = f - 948
	fG = *(*int32)(unsafe.Add(a, uint32(ar)+756))
	if fG != 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	kg = Fn3324(m, f, aX, 0)
	a = m.M
	b = m.StepsLeft
	fI = kg
co:
	if fI == 0 {
		c = C
		goto a
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if fJ == 101 {
		goto bA
	}
	if fJ == 13 {
		goto cp
	}
	fL = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 254, fL, 1)
	a = m.M
	b = m.StepsLeft
	c = fL
	goto a
bC:
	im = *(*int32)(unsafe.Add(a, uint32(E)+752))
	em = 1
	in = int32(*(*uint8)(unsafe.Add(a, uint32(E+(im+em)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(in)
	eo = em
	goto bF
bD:
	ip = *(*int32)(unsafe.Add(a, uint32(E)+756))
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(E)+756)) = ip + bQ
	iq = *(*int32)(unsafe.Add(a, uint32(E)+752))
	*(*int32)(unsafe.Add(a, uint32(E)+752)) = (iq - bQ) & 3
	en = bQ
	goto bE
bG:
	eq = 0
	ir = m.G0
	bR = ir - 16
	m.G0 = bR
	s = f - 948
	er = *(*int32)(unsafe.Add(a, uint32(s)+756))
	if er != 0 {
		goto cq
	}
	eu = bR + 15
	m.StepsLeft = b - 1
	it = Fn3324(m, f, eu, eq)
	a = m.M
	b = m.StepsLeft
	if it == 0 {
		goto T
	}
	ev = eu
cr:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if iu == 61 {
		goto T
	}
	iv = *(*int32)(unsafe.Add(a, uint32(s)+756))
	ew = 1
	*(*int32)(unsafe.Add(a, uint32(s)+756)) = iv + ew
	iw = *(*int32)(unsafe.Add(a, uint32(s)+752))
	*(*int32)(unsafe.Add(a, uint32(s)+752)) = (iw - ew) & 3
T:
	m.G0 = bR + 16
	F = f - 948
	ix = *(*int32)(unsafe.Add(a, uint32(F)+756))
	if ix != 0 {
		goto cs
	}
	m.StepsLeft = b - 1
	iA = Fn3324(m, f, aH, 0)
	a = m.M
	b = m.StepsLeft
	if iA != 0 {
		goto ct
	}
	ey = 0
cu:
	ez = ey
cv:
	if ez == 0 {
		c = eq
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iD + eA
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iE - eA) & 3
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if iF != 61 {
		goto f
	}
	goto bH
cq:
	es = 1
	*(*int32)(unsafe.Add(a, uint32(s)+756)) = er - es
	is = *(*int32)(unsafe.Add(a, uint32(s)+752))
	et = (is + es) & 3
	*(*int32)(unsafe.Add(a, uint32(s)+752)) = et
	ev = s + et<<5 + 624
	goto cr
cs:
	iy = *(*int32)(unsafe.Add(a, uint32(F)+752))
	ex = 1
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(F+(iy+ex)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(iz)
	ez = ex
	goto cv
ct:
	iB = *(*int32)(unsafe.Add(a, uint32(F)+756))
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(F)+756)) = iB + bS
	iC = *(*int32)(unsafe.Add(a, uint32(F)+752))
	*(*int32)(unsafe.Add(a, uint32(F)+752)) = (iC - bS) & 3
	ey = bS
	goto cu
bI:
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(ah)+756)) = eC - bT
	iG = *(*int32)(unsafe.Add(a, uint32(ah)+752))
	eD = (iG + bT) & 3
	*(*int32)(unsafe.Add(a, uint32(ah)+752)) = eD
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(ah+eD<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(iH)
	eE = bT
	goto bJ
cw:
	eH = base.B2i32(uint32((O-25)&255) < 3)
	goto bM
bK:
	eG = O - 72
	if base.B2i32(35 <= uint32(eG&255))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(eG))%64)))&1 == 0) != 0 {
		goto cw
	}
	goto bL
bN:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 206, 0, 1)
	a = m.M
	b = m.StepsLeft
	c = N
	goto a
cx:
	m.StepsLeft = b - 1
	Fn10874(m, bV, eM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	iK = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if aK&-268435456 == 268435456 {
		goto cy
	}
	bW = aK & -268238848
	if bW != 537001984 {
		goto cz
	}
	ai = 2
g:
	if ai != iL-iK {
		goto cA
	}
	eN = aJ
cB:
	eO = eJ << 5
	iQ = *(*int32)(unsafe.Add(a, uint32(eI+eO)+16))
	eP = eN
	eQ = eO
	aj = iQ
	goto bP
cy:
	bV = aK & 268435455
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+276))
	if uint32(eM) <= uint32(bV) {
		goto cx
	}
	iM = *(*int32)(unsafe.Add(a, uint32(eL)+272))
	iN = *(*int32)(unsafe.Add(a, uint32(iM+bV<<2)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	ai = iO
	goto g
cC:
	ai = 3
	goto g
cz:
	if bW == 536936448 {
		ai = 1
		goto g
	}
	if bW != 536870912 {
		goto cC
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aK&65535*12)+uint32(_consts[35])))
	ai = iP
	goto g
cA:
	eN = 126
	goto cB
n:
	o = 0
	goto o
bS:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 8482065
	m.StepsLeft = b - 1
	iX = Fn2688(m, l0, bX, 171, P+16)
	a = m.M
	b = m.StepsLeft
	if iX != 0 {
		o = 536871040
		goto o
	}
	goto n
J:
	m.StepsLeft = b - 1
	iW = Fn2679(m, l0, aj, bX, 0, eP&255)
	a = m.M
	b = m.StepsLeft
	if iW == 0 {
		goto n
	}
	o = aj
	goto o
bQ:
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(eR)+33)))
	if iU&64 == 0 {
		goto J
	}
	goto bR
bT:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(eS)+168))
	*(*int32)(unsafe.Add(a, uint32(eS)+168)) = iZ + 1
	goto bU
L:
	i6 = 1030
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(i6)
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(eT)
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = eT
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = lD
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	i8 = i7 & 248
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(i8)
	b2 = t
	goto bX
bV:
	m.StepsLeft = b - 1
	i1 = Fn2612(m, aL, 24)
	a = m.M
	b = m.StepsLeft
	b1 = i1
	goto bW
bY:
	je = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if je == 0 {
		al = Q
		am = Q
		an = Q
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	eX = 32 - eW
	if ak != 0 {
		goto cD
	}
	eY = 0
cE:
	b3 = ak + eY<<2
	eZ = -2
	e0 = o * -1640531527
	if uint32(e0) <= 1 {
		goto cF
	}
	aN = e0 & eZ
cG:
	b4 = int32(uint32(aN) >> (uint(eW) % 32))
	b5 = b3 + b4<<4
	b6 = ak + b4<<2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 == 0 {
		al = b5
		am = b6
		an = Q
		goto h
	}
	if aN == b7&-2 {
		goto cH
	}
cI:
	e1 = -1
	e2 = int32(int64(e1<<(uint(eX)%32)) ^ int64(e1))
	b8 = e2 & (b4 + 1)
	e3 = b3 + b8<<4
	b9 = ak + b8<<2
	e4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if e4 == 0 {
		al = e3
		am = b9
		an = Q
		goto h
	}
	e5 = b8
	ca = e3
	cb = 2
	cc = e4
	e6 = b9
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == cc&-2 {
		goto cK
	}
cL:
	cd = (e5 + cb) & e2
	e7 = b3 + cd<<4
	ce = ak + cd<<2
	e8 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if e8 != 0 {
		e5 = cd
		ca = e7
		cb = cb + 1
		cc = e8
		e6 = ce
		goto cJ
	}
	al = e7
	am = ce
	an = Q
h:
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(fc)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = fc
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	goto M
cD:
	eY = int32(1) << (uint(eX) % 32)
	goto cE
cF:
	aN = eZ
	goto cG
U:
	if 1 < uint32(e9) {
		goto cM
	}
	fb = 0
cN:
	al = cf
	am = fa
	an = fb
	goto h
cH:
	jf = *(*int32)(unsafe.Add(a, uint32(b5)))
	if o == jf {
		cf = b5
		e9 = b7
		fa = b6
		goto U
	}
	goto cI
cK:
	jg = *(*int32)(unsafe.Add(a, uint32(ca)))
	if o == jg {
		cf = ca
		e9 = cc
		fa = e6
		goto U
	}
	goto cL
cM:
	fb = cf
	goto cN
bZ:
	ao = R + 8
	fe = fd << 4
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if jh == o {
		goto cP
	}
	ff = 16
	fg = fe - ff
	if fg != 0 {
		ao = ao + ff
		fe = fg
		goto cO
	}
	goto b0
cP:
	ji = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(ji)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto M
b1:
	fi = fh
	goto b2
O:
	jt = 1030
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(jt)
	fj = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+20)) = uint8(fj)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 536870991
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = fj
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = lE
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	jv = ju & 248
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(jv)
	ck = u
	goto b5
b3:
	m.StepsLeft = b - 1
	jo = Fn2612(m, aO, 24)
	a = m.M
	b = m.StepsLeft
	cj = jo
	goto b4
b6:
	c = 0
	goto a
cQ:
	m.StepsLeft = b - 1
	Fn10874(m, cl, fo)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	jx = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if aS&-268435456 == 268435456 {
		goto cR
	}
	cm = aS & -268238848
	if cm != 537001984 {
		goto cS
	}
	ap = 2
i:
	if ap != jy-jx {
		goto cT
	}
	fp = aR
cU:
	fq = fl << 5
	jD = *(*int32)(unsafe.Add(a, uint32(fk+fq)+16))
	fr = fp
	fs = fq
	aq = jD
	goto b8
cR:
	cl = aS & 268435455
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+276))
	if uint32(fo) <= uint32(cl) {
		goto cQ
	}
	jz = *(*int32)(unsafe.Add(a, uint32(fn)+272))
	jA = *(*int32)(unsafe.Add(a, uint32(jz+cl<<2)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	ap = jB
	goto i
cV:
	ap = 3
	goto i
cS:
	if cm == 536936448 {
		ap = 1
		goto i
	}
	if cm != 536870912 {
		goto cV
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aS&65535*12)+uint32(_consts[35])))
	ap = jC
	goto i
cT:
	fp = 126
	goto cU
p:
	G = 0
	goto q
cb:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 8482065
	m.StepsLeft = b - 1
	jK = Fn2688(m, l0, cn, 171, S+16)
	a = m.M
	b = m.StepsLeft
	if jK != 0 {
		G = 536871040
		goto q
	}
	goto p
P:
	m.StepsLeft = b - 1
	jJ = Fn2679(m, l0, aq, cn, C, fr&255)
	a = m.M
	b = m.StepsLeft
	if jJ == 0 {
		goto p
	}
	G = aq
	goto q
b9:
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(ft)+33)))
	if jH&64 == 0 {
		goto P
	}
	goto ca
cc:
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jM = *(*int32)(unsafe.Add(a, uint32(fu)+168))
	*(*int32)(unsafe.Add(a, uint32(fu)+168)) = jM + 1
	goto cd
R:
	jT = 1030
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(jT)
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+20)) = uint8(fv)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = fv
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = lF
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	jV = jU & 248
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(jV)
	cs = v
	goto cg
ce:
	m.StepsLeft = b - 1
	jO = Fn2612(m, aT, 24)
	a = m.M
	b = m.StepsLeft
	cr = jO
	goto cf
ch:
	j2 = *(*int32)(unsafe.Add(a, uint32(H)+752))
	fx = 1
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(H+(j2+fx)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(j3)
	fz = fx
	goto ck
ci:
	j5 = *(*int32)(unsafe.Add(a, uint32(H)+756))
	ct = 1
	*(*int32)(unsafe.Add(a, uint32(H)+756)) = j5 + ct
	j6 = *(*int32)(unsafe.Add(a, uint32(H)+752))
	*(*int32)(unsafe.Add(a, uint32(H)+752)) = (j6 - ct) & 3
	fy = ct
	goto cj
cl:
	fB = 1
	*(*int32)(unsafe.Add(a, uint32(w)+756)) = fA - fB
	j9 = *(*int32)(unsafe.Add(a, uint32(w)+752))
	fC = (j9 + fB) & 3
	*(*int32)(unsafe.Add(a, uint32(w)+752)) = fC
	fE = w + fC<<5 + 624
	goto cm
cn:
	cv = 1
	*(*int32)(unsafe.Add(a, uint32(ar)+756)) = fG - cv
	ke = *(*int32)(unsafe.Add(a, uint32(ar)+752))
	fH = (ke + cv) & 3
	*(*int32)(unsafe.Add(a, uint32(ar)+752)) = fH
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ar+fH<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(kf)
	fI = cv
	goto co
cp:
	fK = 0
	m.StepsLeft = b - 1
	kh = Fn2710(m, l0, e)
	a = m.M
	b = m.StepsLeft
	if kh != 0 {
		T = fK
		U = aW
		goto b
	}
	c = fK
	goto a
aB:
	fO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fN - fO
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fP = (kk + fO) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fP
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fP<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(as)+15)) = uint8(fQ)
	fR = fQ
	goto aD
aC:
	cx = 0
	goto A
aE:
	cx = 1
	goto A
aF:
	c = 0
	goto a
aG:
	fU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fT - fU
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fV = (ko + fU) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fV
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fV<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(at)+15)) = uint8(fW)
	fX = fW
	goto aI
aH:
	cy = 0
	goto B
aJ:
	cy = 1
	goto B
z:
	kz = 1036
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(kz)
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+20)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ks
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = a0
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = lG
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	kB = kA & 248
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(kB)
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if kC != 0 {
		goto cW
	}
	m.StepsLeft = b - 1
	kF = Fn3324(m, f, d+79, 1)
	a = m.M
	b = m.StepsLeft
	if kF == 0 {
		c = a0
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kG + f0
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (kH - f0) & 3
cX:
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gg = *(*int64)(unsafe.Add(a, uint32(k+kI<<5)))
	if au == 0 {
		goto cY
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kP = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	if uint32(kP) <= 31 {
		goto cZ
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if a5 == 0 {
		goto V
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	cJ = (0-cI)&7 + cI
	cK = cJ + 32
	kR = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if base.B2i32(uint32(kR) < uint32(cK))|base.B2i32(uint32(cK) < uint32(cI)) != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cK
	if cJ != 0 {
		j = cJ
		goto W
	}
V:
	m.StepsLeft = b - 1
	kS = Fn2611(m, a4, 32)
	a = m.M
	b = m.StepsLeft
	cL = kS
c0:
	if cL != 0 {
		j = cL
		goto W
	}
	kT = *(*int32)(unsafe.Add(a, uint32(l)))
	kU = 1
	*(*uint8)(unsafe.Add(a, uint32(kT)+73)) = uint8(kU)
	c = 0
	goto a
ay:
	m.StepsLeft = b - 1
	ku = Fn2612(m, aY, 24)
	a = m.M
	b = m.StepsLeft
	cD = ku
	goto az
cW:
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(kD+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+79)) = uint8(kE)
	goto cX
r:
	a6 = 0
	m.StepsLeft = b - 1
	k9 = Fn2654(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if k9 == a6 {
		c = a6
		goto a
	}
	la = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lH = *(*int64)(unsafe.Add(a, uint32(k+la<<5)))
	a7 = 24
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(a8)+32))
	if uint32(lb) < uint32(a7) {
		goto c1
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if a9 == 0 {
		goto X
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	cP = (0-cO)&7 + cO
	cQ = cP + a7
	ld = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if base.B2i32(uint32(ld) < uint32(cQ))|base.B2i32(uint32(cQ) < uint32(cO)) != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cQ
	if cP != 0 {
		p = cP
		goto Y
	}
X:
	m.StepsLeft = b - 1
	le = Fn2611(m, a8, a7)
	a = m.M
	b = m.StepsLeft
	cR = le
c2:
	if cR != 0 {
		p = cR
		goto Y
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l)))
	lg = 1
	*(*uint8)(unsafe.Add(a, uint32(lf)+73)) = uint8(lg)
	p = 0
Y:
	if p == 0 {
		c = a6
		goto a
	}
	lh = 1085
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(lh)
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cN
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	li = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	lj = li & 248
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(lj)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = lH&-4294967296 | f9
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lI = *(*int64)(unsafe.Add(a, uint32(k+lk<<5)))
	ba = 28
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	if uint32(ll) < uint32(ba) {
		goto c3
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bc == 0 {
		goto Z
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	cT = (0-cS)&7 + cS
	cU = cT + ba
	ln = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if base.B2i32(uint32(ln) < uint32(cU))|base.B2i32(uint32(cU) < uint32(cS)) != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cU
	if cT != 0 {
		i = cT
		goto aa
	}
Z:
	m.StepsLeft = b - 1
	lo = Fn2611(m, bb, ba)
	a = m.M
	b = m.StepsLeft
	cV = lo
c4:
	if cV != 0 {
		i = cV
		goto aa
	}
	lp = *(*int32)(unsafe.Add(a, uint32(l)))
	lq = 1
	*(*uint8)(unsafe.Add(a, uint32(lp)+73)) = uint8(lq)
	i = 0
aa:
	if i == 0 {
		c = a6
		goto a
	}
	lr = 1079
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(lr)
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	if au != 0 {
		goto c5
	}
	f7 = cz
c6:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f7
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	lt = ls & 248
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(lt)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = lI&-4294967296 | f9
	lu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+8))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+40))
	m.StepsLeft = b - 1
	lx = Fn1761(m, lw, i)
	a = m.M
	b = m.StepsLeft
	if lx != 0 {
		goto c7
	}
	f8 = 0
c8:
	c = f8
	goto a
c9:
	k6 = 1108
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(k6)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = gg
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	k8 = k7 & 248
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(k8)
	cN = y
	goto r
cY:
	a1 = 16
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(a2)+32))
	if uint32(kJ) < uint32(a1) {
		goto da
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 == 0 {
		goto ab
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	cF = (0-cE)&7 + cE
	cG = cF + a1
	kL = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if base.B2i32(uint32(kL) < uint32(cG))|base.B2i32(uint32(cG) < uint32(cE)) != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = cG
	if cF != 0 {
		y = cF
		goto ac
	}
ab:
	m.StepsLeft = b - 1
	kM = Fn2611(m, a2, a1)
	a = m.M
	b = m.StepsLeft
	cH = kM
db:
	if cH != 0 {
		y = cH
		goto ac
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l)))
	kO = 1
	*(*uint8)(unsafe.Add(a, uint32(kN)+73)) = uint8(kO)
	y = 0
ac:
	if y != 0 {
		goto c9
	}
	c = a0
	goto a
da:
	m.StepsLeft = b - 1
	kK = Fn2612(m, a2, a1)
	a = m.M
	b = m.StepsLeft
	cH = kK
	goto db
W:
	kV = 1083
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(kV)
	gh = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = gh
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = gh
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = gg
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 16
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	kX = kW & 248
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(kX)
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if kY != 42 {
		cN = j
		goto r
	}
	kZ = m.G0
	cM = kZ - 16
	m.G0 = cM
	z = f - 948
	f1 = *(*int32)(unsafe.Add(a, uint32(z)+756))
	if f1 != 0 {
		goto dc
	}
	f4 = cM + 15
	m.StepsLeft = b - 1
	k1 = Fn3324(m, f, f4, 1)
	a = m.M
	b = m.StepsLeft
	if k1 == 0 {
		goto ad
	}
	f5 = f4
dd:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if k2 == 42 {
		goto ad
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(z)+756))
	f6 = 1
	*(*int32)(unsafe.Add(a, uint32(z)+756)) = k3 + f6
	k4 = *(*int32)(unsafe.Add(a, uint32(z)+752))
	*(*int32)(unsafe.Add(a, uint32(z)+752)) = (k4 - f6) & 3
ad:
	m.G0 = cM + 16
	m.StepsLeft = b - 1
	k5 = Fn2713(m, l0, j)
	a = m.M
	b = m.StepsLeft
	if k5 != 0 {
		cN = j
		goto r
	}
	c = 0
	goto a
cZ:
	m.StepsLeft = b - 1
	kQ = Fn2612(m, a4, 32)
	a = m.M
	b = m.StepsLeft
	cL = kQ
	goto c0
dc:
	f2 = 1
	*(*int32)(unsafe.Add(a, uint32(z)+756)) = f1 - f2
	k0 = *(*int32)(unsafe.Add(a, uint32(z)+752))
	f3 = (k0 + f2) & 3
	*(*int32)(unsafe.Add(a, uint32(z)+752)) = f3
	f5 = z + f3<<5 + 624
	goto dd
c1:
	m.StepsLeft = b - 1
	lc = Fn2612(m, a8, a7)
	a = m.M
	b = m.StepsLeft
	cR = lc
	goto c2
c3:
	m.StepsLeft = b - 1
	lm = Fn2612(m, bb, ba)
	a = m.M
	b = m.StepsLeft
	cV = lm
	goto c4
c5:
	f7 = e
	goto c6
c7:
	f8 = i
	goto c8
}
func Fn2863(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var cW, gi, d, f, gj, gk, cX, cY, gl, gm, cZ, gn, gp, c0, gq, bd int32
	var gr, I, be, gs, gt, av, gu, gv, aw, bf, bg, bh, gw, gx, bi, gy int32
	var gz, A, gA, gB, gC, V, c1, gD, gE, gF, k, gG, c2, c3, gH, c4 int32
	var gI, c5, gJ, c6, gK, gL, gM, gN, gO, gP, gQ, gR, c7, gS, gT, c8 int32
	var gU, l, gV, ax, gW, gX, ay, bj, bk, bl, gY, gZ, bm, g0, g1, e int32
	var g2, g3, g4, g5, g6, g7, g8, g9, ha, q, hb, c9, da, db, hc, dc int32
	var dd, de, hd, df, bn, dg, he, dh, di, hf, az, dj, hg, dk, dl, hh int32
	var hi, dm, hj, W, dn, do, hk, dp, dq, hl, hm, B, bo, dr, bp, ds int32
	var dt, X, hn, du, ho, D, hp, J, dv, dw, dx, aA, aB, hq, hr, aC int32
	var bq, dy, dz, hs, ht, hu, br, hv, Y, dA, dB, hw, hx, dC, dD, Z int32
	var bs, hy, dE, hz, hA, hB, hC, hD, n, hE, dF, hF, aD, hG, hH, aE int32
	var bt, bu, bv, hI, hJ, bw, hK, hL, r, hM, dG, hN, hO, bx, hP, dH int32
	var dI, hQ, g, hR, hS, K, L, hT, hU, aa, dJ, dK, dL, by, dM, dN int32
	var aF, bz, bA, bB, bC, hV, dO, dP, bD, dQ, bE, dR, dS, bF, bG, bH int32
	var dT, hW, bI, dU, bJ, dV, bK, dW, dX, dY, ab, ac, ad, dZ, d0, ae int32
	var d1, hX, hY, d2, d3, hZ, d4, h0, d5, h1, aG, h2, h3, h4, h5, af int32
	var d6, d7, h6, d8, d9, h7, h8, ea, eb, bL, h9, ag, ec, ed, ia, ee int32
	var ef, ib, ic, eg, eh, bM, bN, id, bO, ie, ei, bP, ej, ek, ig, ih int32
	var ii, ij, ik, el, aH, E, il, im, em, in, io, ip, bQ, iq, en, eo int32
	var ep, eq, ir, bR, s, er, es, is, et, eu, it, ev, iu, iv, ew, iw int32
	var F, ix, iy, ex, iz, iA, iB, bS, iC, ey, ez, iD, eA, iE, iF, N int32
	var eB, ah, eC, bT, iG, eD, iH, iI, eE, O, eF, bU, eG, eH, iJ, P int32
	var eI, eJ, eK, aI, aJ, iK, iL, aK, bV, eL, eM, iM, iN, iO, bW, iP int32
	var ai, eN, eO, iQ, iR, eP, eQ, aj, bX, iS, eR, iT, iU, iV, iW, iX int32
	var o, iY, eS, iZ, aL, i0, i1, aM, bY, bZ, b0, i2, i3, b1, i4, i5 int32
	var t, i6, eT, i7, i8, b2, i9, eU, eV, ja, h, jb, jc, Q, R, jd int32
	var je, ak, eW, eX, eY, b3, eZ, e0, aN, b4, b5, b6, b7, jf, e1, e2 int32
	var b8, e3, b9, e4, e5, ca, cb, cc, e6, jg, cd, e7, ce, e8, cf, e9 int32
	var fa, fb, al, am, an, fc, fd, ao, fe, jh, ji, ff, fg, jj, fh, jk int32
	var fi, jl, jm, aO, jn, jo, aP, cg, ch, ci, jp, jq, cj, jr, js, u int32
	var jt, fj, ju, jv, ck, C, jw, S, fk, fl, fm, aQ, aR, jx, jy, aS int32
	var cl, fn, fo, jz, jA, jB, cm, jC, ap, fp, fq, jD, jE, fr, fs, aq int32
	var cn, jF, ft, jG, jH, jI, jJ, jK, G, jL, fu, jM, aT, jN, jO, aU int32
	var co, cp, cq, jP, jQ, cr, jR, jS, v, jT, fv, jU, jV, cs, jW, fw int32
	var jX, aV, jY, jZ, aW, j0, aX, H, j1, j2, fx, j3, j4, j5, ct, j6 int32
	var fy, fz, j7, j8, cu, w, fA, fB, j9, fC, fD, ka, fE, kb, kc, fF int32
	var kd, ar, fG, cv, ke, fH, kf, kg, fI, fJ, fK, kh, fL, fM, cw, ki int32
	var T, U, kj, as, fN, fO, kk, fP, fQ, kl, km, fR, fS, cx, kn, at int32
	var fT, fU, ko, fV, fW, kp, kq, fX, fY, cy, cz, au, kr, fZ, ks, aY int32
	var kt, ku, aZ, cA, cB, cC, kv, kw, cD, kx, ky, x, kz, a0, kA, kB int32
	var kC, kD, kE, kF, kG, f0, kH, kI, a1, a2, kJ, kK, a3, cE, cF, cG int32
	var kL, kM, cH, kN, kO, y, a4, kP, kQ, a5, cI, cJ, cK, kR, kS, cL int32
	var kT, kU, j, kV, kW, kX, kY, kZ, cM, z, f1, f2, k0, f3, f4, k1 int32
	var f5, k2, k3, f6, k4, k5, k6, k7, k8, cN, a6, k9, la, a7, a8, lb int32
	var lc, a9, cO, cP, cQ, ld, le, cR, lf, lg, p, lh, li, lj, lk, ba int32
	var bb, ll, lm, bc, cS, cT, cU, ln, lo, cV, lp, lq, i, lr, f7, ls int32
	var lt, lu, lv, lw, lx, f8, c int32
	var ly, lz, f9, lA, ga, lB, lC, gb, gc, lD, gd, ge, lE, lF, gf, lG int64
	var gg, gh, lH, lI int64
	cW = 0
	gi = m.G0
	d = gi - 80
	m.G0 = d
	f = l0 + 948
	gj = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gj != 0 {
		goto ae
	}
	cY = 0
	m.StepsLeft = b - 1
	gl = Fn3351(m, f, d+39, cY)
	a = m.M
	b = m.StepsLeft
	if gl == cY {
		c = cW
		goto a
	}
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	cZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gm + cZ
	gn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gn - cZ) & 3
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(d)+39)))
	c0 = gp
af:
	switch c0&255 - 8 {
	case 0, 7:
		goto ag
	default:
	}
	V = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+944)) = V
	c1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	gD = *(*int32)(unsafe.Add(a, uint32(c1)+16))
	if gD == V {
		goto ah
	}
ai:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 232, 0, 1)
	a = m.M
	b = m.StepsLeft
	c = V
a:
	m.G0 = d + 80
	m.StepsLeft = b
	return c
ae:
	gk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(gk+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+39)) = uint8(cX)
	c0 = cX
	goto af
ag:
	gq = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	bd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gq + bd
	gr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gr - bd) & 3
	I = 0
	m.StepsLeft = b - 1
	be = Fn2838(m, l0, I, l1, bd, I, I)
	a = m.M
	b = m.StepsLeft
	if be == I {
		c = I
		goto a
	}
	m.StepsLeft = b - 1
	gs = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if gs == 0 {
		c = I
		goto a
	}
	gt = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ly = *(*int64)(unsafe.Add(a, uint32(l0+gt<<5+628)))
	lz = int64(*(*uint32)(unsafe.Add(a, uint32(be)+4)))
	av = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	gu = *(*int32)(unsafe.Add(a, uint32(av)+32))
	if uint32(gu) <= 19 {
		goto aj
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+4))
	if aw == 0 {
		goto s
	}
	bf = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	bg = (0-bf)&7 + bf
	bh = bg + 20
	gw = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if base.B2i32(uint32(gw) < uint32(bh))|base.B2i32(uint32(bh) < uint32(bf)) != 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(aw)+4)) = bh
	if bg != 0 {
		A = bg
		goto t
	}
s:
	m.StepsLeft = b - 1
	gx = Fn2611(m, av, 20)
	a = m.M
	b = m.StepsLeft
	bi = gx
ak:
	if bi != 0 {
		A = bi
		goto t
	}
	gy = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	gz = 1
	*(*uint8)(unsafe.Add(a, uint32(gy)+73)) = uint8(gz)
	c = 0
	goto a
t:
	gA = 1002
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(gA)
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = 0
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	gC = gB & 248
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(gC)
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = ly&-4294967296 | lz
	c = A
	goto a
aj:
	m.StepsLeft = b - 1
	gv = Fn2612(m, av, 20)
	a = m.M
	b = m.StepsLeft
	bi = gv
	goto ak
al:
	k = l0 + 628
	gG = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	f9 = int64(*(*uint32)(unsafe.Add(a, uint32(k+gG<<5))))
	c2 = *(*int32)(unsafe.Add(a, uint32(l0+756)))
	if c2 != 0 {
		goto am
	}
	c5 = 0
	m.StepsLeft = b - 1
	gJ = Fn3351(m, f, d+79, c5)
	a = m.M
	b = m.StepsLeft
	if gJ == c5 {
		c = V
		goto a
	}
an:
	c6 = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+78)) = uint8(c6)
	gK = *(*int32)(unsafe.Add(a, uint32(l0)))
	gL = *(*int32)(unsafe.Add(a, uint32(gK)+4))
	m.StepsLeft = b - 1
	gM = m.T0[gL].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(gM)+29)))
	if gN&4 == c6 {
		goto j
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if gO != 60 {
		goto j
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if gP != 0 {
		goto ao
	}
	c7 = 0
	m.StepsLeft = b - 1
	gS = Fn3351(m, f, d+78, c7)
	a = m.M
	b = m.StepsLeft
	if gS == c7 {
		c = V
		goto a
	}
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	c8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = gT + c8
	gU = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (gU - c8) & 3
j:
	l = l0 + 920
	gV = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lA = *(*int64)(unsafe.Add(a, uint32(k+gV<<5)))
	ax = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	gW = *(*int32)(unsafe.Add(a, uint32(ax)+32))
	if uint32(gW) <= 31 {
		goto ap
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	if ay == 0 {
		goto u
	}
	bj = *(*int32)(unsafe.Add(a, uint32(ay)+4))
	bk = (0-bj)&7 + bj
	bl = bk + 32
	gY = *(*int32)(unsafe.Add(a, uint32(ay)+8))
	if base.B2i32(uint32(gY) < uint32(bl))|base.B2i32(uint32(bl) < uint32(bj)) != 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(ay)+4)) = bl
	if bk != 0 {
		e = bk
		goto v
	}
u:
	m.StepsLeft = b - 1
	gZ = Fn2611(m, ax, 32)
	a = m.M
	b = m.StepsLeft
	bm = gZ
aq:
	if bm != 0 {
		e = bm
		goto v
	}
	g0 = *(*int32)(unsafe.Add(a, uint32(l)))
	g1 = 1
	*(*uint8)(unsafe.Add(a, uint32(g0)+73)) = uint8(g1)
	c = 0
	goto a
ah:
	gE = *(*int32)(unsafe.Add(a, uint32(c1)+8))
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(gE)+4)))
	if gF&2 != 0 {
		goto al
	}
	goto ai
am:
	c3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = c2 - c3
	gH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	c4 = (gH + c3) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = c4
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(l0+c4<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+79)) = uint8(gI)
	goto an
ao:
	gQ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(gQ+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+78)) = uint8(gR)
	goto j
v:
	g2 = 1080
	*(*uint16)(unsafe.Add(a, uint32(e))) = uint16(g2)
	ga = 0
	*(*int64)(unsafe.Add(a, uint32(e)+24)) = ga
	*(*int64)(unsafe.Add(a, uint32(e)+12)) = ga
	*(*int64)(unsafe.Add(a, uint32(e)+4)) = lA
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = e + 16
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	g4 = g3 & 248
	*(*uint8)(unsafe.Add(a, uint32(e)+2)) = uint8(g4)
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if g5 == 20 {
		goto ar
	}
	g7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+4))
	m.StepsLeft = b - 1
	g9 = m.T0[g8].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(g9)+29)))
	q = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if base.B2i32(ha&4 == 0)|base.B2i32(q != 60) != 0 {
		goto w
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(d)+78)))
	if hb != 101 {
		goto w
	}
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if c9 != 0 {
		goto as
	}
	dd = d + 40
	de = 0
	m.StepsLeft = b - 1
	hd = Fn3351(m, f, dd, de)
	a = m.M
	b = m.StepsLeft
	df = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if hd == de {
		az = df
		goto x
	}
	bn = df
	dg = dd
at:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(dg))))
	if he == 101 {
		az = bn
		goto x
	}
	dh = 1
	di = bn + dh
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = di
	hf = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (hf - dh) & 3
	az = di
x:
	if az != 0 {
		goto au
	}
	m.StepsLeft = b - 1
	hh = Fn3351(m, f, d+40, 2)
	a = m.M
	b = m.StepsLeft
	if hh == 0 {
		goto av
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(d)+40)))
	dm = hi
aw:
	if dm&255 == 56 {
		goto ax
	}
	m.StepsLeft = b - 1
	Fn11114(m, l0, 142, 0, 1)
	a = m.M
	b = m.StepsLeft
av:
	c = 0
	goto a
ap:
	m.StepsLeft = b - 1
	gX = Fn2612(m, ax, 32)
	a = m.M
	b = m.StepsLeft
	bm = gX
	goto aq
k:
	kr = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fZ = kr << 5
	lG = *(*int64)(unsafe.Add(a, uint32(k+fZ)))
	ks = *(*int32)(unsafe.Add(a, uint32(l0+fZ+640)))
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kt = *(*int32)(unsafe.Add(a, uint32(aY)+32))
	if uint32(kt) <= 23 {
		goto ay
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(aY)+4))
	if aZ == 0 {
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(aZ)+4))
	cB = (0-cA)&7 + cA
	cC = cB + 24
	kv = *(*int32)(unsafe.Add(a, uint32(aZ)+8))
	if base.B2i32(uint32(kv) < uint32(cC))|base.B2i32(uint32(cC) < uint32(cA)) != 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = cC
	if cB != 0 {
		x = cB
		goto z
	}
y:
	m.StepsLeft = b - 1
	kw = Fn2611(m, aY, 24)
	a = m.M
	b = m.StepsLeft
	cD = kw
az:
	if cD != 0 {
		x = cD
		goto z
	}
	kx = *(*int32)(unsafe.Add(a, uint32(l)))
	ky = 1
	*(*uint8)(unsafe.Add(a, uint32(kx)+73)) = uint8(ky)
	c = 0
	goto a
ar:
	g6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lB = *(*int64)(unsafe.Add(a, uint32(k+g6<<5)))
	*(*uint32)(unsafe.Add(a, uint32(e)+8)) = uint32(lB)
	cz = 0
	au = 1
	goto k
w:
	if q != 101 {
		goto aA
	}
	bO = 0
	m.StepsLeft = b - 1
	ie = Fn2878(m, l0, e)
	a = m.M
	b = m.StepsLeft
	if ie == bO {
		c = bO
		goto a
	}
	T = bO
	U = 1
b:
	kj = m.G0
	as = kj - 16
	m.G0 = as
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fN != 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	kl = Fn3351(m, l0+948, as+15, 2)
	a = m.M
	b = m.StepsLeft
	if kl == 0 {
		goto aC
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(as)+15)))
	fR = km
aD:
	if 61 == fR {
		goto aE
	}
	fS = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 222, fS)
	a = m.M
	b = m.StepsLeft
	cx = fS
A:
	m.G0 = as + 16
	if cx == 0 {
		goto aF
	}
	kn = m.G0
	at = kn - 16
	m.G0 = at
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if fT != 0 {
		goto aG
	}
	m.StepsLeft = b - 1
	kp = Fn3351(m, l0+948, at+15, 2)
	a = m.M
	b = m.StepsLeft
	if kp == 0 {
		goto aH
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(at)+15)))
	fX = kq
aI:
	if 20 == fX {
		goto aJ
	}
	fY = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 252, fY)
	a = m.M
	b = m.StepsLeft
	cy = fY
B:
	m.G0 = at + 16
	if cy == 0 {
		c = 0
		goto a
	}
	cz = T
	au = U
	goto k
as:
	da = 1
	db = c9 - da
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = db
	hc = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dc = (hc + da) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dc
	bn = db
	dg = l0 + dc<<5 + 624
	goto at
ax:
	hj = m.G0
	W = hj - 16
	m.G0 = W
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if dn != 0 {
		goto aK
	}
	m.StepsLeft = b - 1
	hl = Fn3351(m, l0+948, W+15, 2)
	a = m.M
	b = m.StepsLeft
	if hl == 0 {
		X = 0
		goto c
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(W)+15)))
	B = hm
aL:
	bo = 1
	dr = 28
	bp = 255
	if base.B2i32(uint32((B-dr)&bp) < uint32(dr))|base.B2i32(uint32((B-73)&bp) < 6)|(base.B2i32(B == 17)|base.B2i32(uint32((B-56)&bp) < 16)) != 0 {
		X = bo
		goto c
	}
	ds = B - 72
	if 35 <= uint32(ds&255) {
		goto aM
	}
	if base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(ds))%64)))&1|base.B2i32(uint32((B-25)&255) < 3) != 0 {
		X = bo
		goto c
	}
aN:
	dt = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 255, dt, 1)
	a = m.M
	b = m.StepsLeft
	X = dt
c:
	m.G0 = W + 16
	if X == 0 {
		goto aO
	}
	hn = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	du = 5
	ho = *(*int32)(unsafe.Add(a, uint32(k+hn<<(uint(du)%32))))
	D = 0
	hp = m.G0
	J = hp - 32
	m.G0 = J
	dv = l0 + 624
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dx = dw << (uint(du) % 32)
	aA = dv + dx
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(aA))))
	if uint32((aB-17)&255) <= 1 {
		goto aP
	}
	m.StepsLeft = b - 1
	hx = Fn3364(m, aB&255)
	a = m.M
	b = m.StepsLeft
	dC = aB
	dD = dx
	Z = hx
aQ:
	bs = *(*int32)(unsafe.Add(a, uint32(l0+dD+628)))
	hy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dE = *(*int32)(unsafe.Add(a, uint32(hy)+8))
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(dE)+5)))
	if hz&1 == 0 {
		goto aR
	}
aS:
	if Z == 536871040 {
		goto aT
	}
	if Z != 536870925 {
		goto C
	}
	*(*int32)(unsafe.Add(a, uint32(J))) = 8432773
	m.StepsLeft = b - 1
	hB = Fn2688(m, l0, bs, 171, J)
	a = m.M
	b = m.StepsLeft
	if hB == 0 {
		goto l
	}
	n = 536870925
m:
	m.G0 = J + 32
	if n == 0 {
		c = D
		goto a
	}
	hE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lC = *(*int64)(unsafe.Add(a, uint32(l0+hE<<5+628)))
	if n == 536870925 {
		goto aU
	}
aV:
	aD = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	hG = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	if uint32(hG) <= 23 {
		goto aW
	}
	aE = *(*int32)(unsafe.Add(a, uint32(aD)+4))
	if aE == 0 {
		goto D
	}
	bt = *(*int32)(unsafe.Add(a, uint32(aE)+4))
	bu = (0-bt)&7 + bt
	bv = bu + 24
	hI = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	if base.B2i32(uint32(hI) < uint32(bv))|base.B2i32(uint32(bv) < uint32(bt)) != 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(aE)+4)) = bv
	if bu != 0 {
		r = bu
		goto E
	}
D:
	m.StepsLeft = b - 1
	hJ = Fn2611(m, aD, 24)
	a = m.M
	b = m.StepsLeft
	bw = hJ
aX:
	if bw != 0 {
		r = bw
		goto E
	}
	hK = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	hL = 1
	*(*uint8)(unsafe.Add(a, uint32(hK)+73)) = uint8(hL)
	bx = 0
aY:
	if bx == 0 {
		c = D
		goto a
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dH = 5
	gb = *(*int64)(unsafe.Add(a, uint32(k+hP<<(uint(dH)%32))))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = gb
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = gb
	dI = 0
	m.StepsLeft = b - 1
	hQ = Fn2867(m, l0, n, dH, d+8, dI)
	a = m.M
	b = m.StepsLeft
	if hQ == dI {
		c = D
		goto a
	}
	g = d + 40
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hS = *(*int32)(unsafe.Add(a, uint32(hR)+96))
	K = 0
	L = *(*int32)(unsafe.Add(a, uint32(hS)+12))
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(L)+392)))
	if hT != 0 {
		goto aZ
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(L)))
	if d0 != 0 {
		goto a0
	}
a1:
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = 0
	gc = 0
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = gc
	*(*int64)(unsafe.Add(a, uint32(g))) = gc
	hZ = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(hZ)
F:
	d4 = *(*int32)(unsafe.Add(a, uint32(d)+40))
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if d4 != 0 {
		goto a2
	}
	d5 = h0
a3:
	h1 = 1
	*(*uint8)(unsafe.Add(a, uint32(d5)+13)) = uint8(h1)
	m.StepsLeft = b - 1
	aG = Fn11118(m, l, ho, bx, 1082)
	a = m.M
	b = m.StepsLeft
	if aG == 0 {
		c = D
		goto a
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(aG)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = h2
	h3 = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(h3))) = aG
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aG + 12
	h4 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = h4 + 1
	h5 = m.G0
	af = h5 - 16
	m.G0 = af
	d6 = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if d6 != 0 {
		goto a4
	}
	m.StepsLeft = b - 1
	h7 = Fn3351(m, l0+948, af+15, 2)
	a = m.M
	b = m.StepsLeft
	if h7 == 0 {
		goto a5
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(af)+15)))
	ea = h8
a6:
	if 61 == ea {
		goto a7
	}
	eb = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 222, eb)
	a = m.M
	b = m.StepsLeft
	bL = eb
G:
	m.G0 = af + 16
	if bL == 0 {
		c = D
		goto a
	}
	h9 = m.G0
	ag = h9 - 16
	m.G0 = ag
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if ec != 0 {
		goto a8
	}
	m.StepsLeft = b - 1
	ib = Fn3351(m, l0+948, ag+15, 2)
	a = m.M
	b = m.StepsLeft
	if ib == 0 {
		goto a9
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+15)))
	eg = ic
ba:
	if 20 == eg {
		goto bb
	}
	eh = 0
	m.StepsLeft = b - 1
	Fn2644(m, l0, 252, eh)
	a = m.M
	b = m.StepsLeft
	bM = eh
H:
	m.G0 = ag + 16
	if bM != 0 {
		cz = 0
		au = 2
		goto k
	}
	c = D
	goto a
au:
	dj = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = az - dj
	hg = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dk = (hg + dj) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dk
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dk<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+40)) = uint8(dl)
	dm = dl
	goto aw
aK:
	do = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = dn - do
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	dp = (hk + do) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = dp
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l0+dp<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(W)+15)) = uint8(dq)
	B = dq
	goto aL
aM:
	if uint32((B-25)&255) < 3 {
		X = bo
		goto c
	}
	goto aN
aO:
	c = 0
	goto a
bc:
	m.StepsLeft = b - 1
	Fn10874(m, bq, dz)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aP:
	hq = *(*int32)(unsafe.Add(a, uint32(aA)+4))
	hr = *(*int32)(unsafe.Add(a, uint32(aA)+8))
	aC = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	if aC&-268435456 == 268435456 {
		goto bd
	}
	br = aC & -268238848
	if br != 537001984 {
		goto be
	}
	Y = 2
d:
	if Y != hr-hq {
		goto bf
	}
	dA = aB
bg:
	dB = dw << 5
	hw = *(*int32)(unsafe.Add(a, uint32(dv+dB)+16))
	dC = dA
	dD = dB
	Z = hw
	goto aQ
bd:
	bq = aC & 268435455
	dy = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dz = *(*int32)(unsafe.Add(a, uint32(dy)+276))
	if uint32(dz) <= uint32(bq) {
		goto bc
	}
	hs = *(*int32)(unsafe.Add(a, uint32(dy)+272))
	ht = *(*int32)(unsafe.Add(a, uint32(hs+bq<<2)))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+4))
	Y = hu
	goto d
bh:
	Y = 3
	goto d
be:
	if br == 536936448 {
		Y = 1
		goto d
	}
	if br != 536870912 {
		goto bh
	}
	hv = *(*int32)(unsafe.Add(a, uint32(aC&65535*12)+uint32(_consts[35])))
	Y = hv
	goto d
bf:
	dA = 126
	goto bg
l:
	n = 0
	goto m
aT:
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = 8482065
	m.StepsLeft = b - 1
	hD = Fn2688(m, l0, bs, 171, J+16)
	a = m.M
	b = m.StepsLeft
	if hD != 0 {
		n = 536871040
		goto m
	}
	goto l
C:
	m.StepsLeft = b - 1
	hC = Fn2679(m, l0, Z, bs, D, dC&255)
	a = m.M
	b = m.StepsLeft
	if hC == 0 {
		goto l
	}
	n = Z
	goto m
aR:
	hA = int32(*(*uint16)(unsafe.Add(a, uint32(dE)+33)))
	if hA&64 == 0 {
		goto C
	}
	goto aS
aU:
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hF = *(*int32)(unsafe.Add(a, uint32(dF)+168))
	*(*int32)(unsafe.Add(a, uint32(dF)+168)) = hF + 1
	goto aV
E:
	hM = 1030
	*(*uint16)(unsafe.Add(a, uint32(r))) = uint16(hM)
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+20)) = uint8(dG)
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = dG
	*(*int64)(unsafe.Add(a, uint32(r)+4)) = lC
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(r)+2)))
	hO = hN & 248
	*(*uint8)(unsafe.Add(a, uint32(r)+2)) = uint8(hO)
	bx = r
	goto aY
aW:
	m.StepsLeft = b - 1
	hH = Fn2612(m, aD, 24)
	a = m.M
	b = m.StepsLeft
	bw = hH
	goto aX
aZ:
	hU = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if hU == 0 {
		ab = K
		ac = K
		ad = K
		goto e
	}
	aa = *(*int32)(unsafe.Add(a, uint32(L)+8))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	dK = 32 - dJ
	if aa != 0 {
		goto bi
	}
	dL = 0
bj:
	by = aa + dL<<2
	dM = -2
	dN = n * -1640531527
	if uint32(dN) <= 1 {
		goto bk
	}
	aF = dN & dM
bl:
	bz = int32(uint32(aF) >> (uint(dJ) % 32))
	bA = by + bz<<4
	bB = aa + bz<<2
	bC = *(*int32)(unsafe.Add(a, uint32(bB)))
	if bC == 0 {
		ab = bA
		ac = bB
		ad = K
		goto e
	}
	if aF == bC&-2 {
		goto bm
	}
bn:
	dO = -1
	dP = int32(int64(dO<<(uint(dK)%32)) ^ int64(dO))
	bD = dP & (bz + 1)
	dQ = by + bD<<4
	bE = aa + bD<<2
	dR = *(*int32)(unsafe.Add(a, uint32(bE)))
	if dR == 0 {
		ab = dQ
		ac = bE
		ad = K
		goto e
	}
	dS = bD
	bF = dQ
	bG = 2
	bH = dR
	dT = bE
bo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aF == bH&-2 {
		goto bp
	}
bq:
	bI = (dS + bG) & dP
	dU = by + bI<<4
	bJ = aa + bI<<2
	dV = *(*int32)(unsafe.Add(a, uint32(bJ)))
	if dV != 0 {
		dS = bI
		bF = dU
		bG = bG + 1
		bH = dV
		dT = bJ
		goto bo
	}
	ab = dU
	ac = bJ
	ad = K
e:
	dZ = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(dZ)
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ac
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = ab
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = dZ
	*(*int32)(unsafe.Add(a, uint32(g))) = ad
	goto F
bi:
	dL = int32(1) << (uint(dK) % 32)
	goto bj
bk:
	aF = dM
	goto bl
I:
	if 1 < uint32(dW) {
		goto br
	}
	dY = 0
bs:
	ab = bK
	ac = dX
	ad = dY
	goto e
bm:
	hV = *(*int32)(unsafe.Add(a, uint32(bA)))
	if n == hV {
		bK = bA
		dW = bC
		dX = bB
		goto I
	}
	goto bn
bp:
	hW = *(*int32)(unsafe.Add(a, uint32(bF)))
	if n == hW {
		bK = bF
		dW = bH
		dX = dT
		goto I
	}
	goto bq
br:
	dY = bK
	goto bs
a0:
	ae = L + 8
	d1 = d0 << 4
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hX = *(*int32)(unsafe.Add(a, uint32(ae)))
	if hX == n {
		goto bu
	}
	d2 = 16
	d3 = d1 - d2
	if d3 != 0 {
		ae = ae + d2
		d1 = d3
		goto bt
	}
	goto a1
bu:
	hY = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+20)) = uint8(hY)
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = ae
	*(*int64)(unsafe.Add(a, uint32(g)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = ae
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	goto F
a2:
	d5 = d4
	goto a3
a4:
	d7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = d6 - d7
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	d8 = (h6 + d7) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = d8
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0+d8<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(af)+15)) = uint8(d9)
	ea = d9
	goto a6
a5:
	bL = 0
	goto G
a7:
	bL = 1
	goto G
a8:
	ed = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = ec - ed
	ia = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	ee = (ia + ed) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = ee
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l0+ee<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(ag)+15)) = uint8(ef)
	eg = ef
	goto ba
a9:
	bM = 0
	goto H
bb:
	bM = 1
	goto H
bv:
	ei = 28
	bP = 255
	if base.B2i32(uint32((q-ei)&bP) < uint32(ei))|base.B2i32(uint32((q-73)&bP) < 6)|(base.B2i32(q == 17)|base.B2i32(uint32((q-56)&bP) < 16)) == 0 {
		goto bw
	}
bx:
	ek = 1
by:
	if ek != 0 {
		goto bz
	}
	fM = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 205, fM, 1)
	a = m.M
	b = m.StepsLeft
	c = fM
	goto a
aA:
	if q != 13 {
		goto bv
	}
	bN = 0
	m.StepsLeft = b - 1
	id = Fn2877(m, l0, e)
	a = m.M
	b = m.StepsLeft
	if id == bN {
		c = bN
		goto a
	}
	T = bN
	U = 1
	goto b
bA:
	cw = 0
	m.StepsLeft = b - 1
	ki = Fn2878(m, l0, e)
	a = m.M
	b = m.StepsLeft
	if ki == cw {
		c = cw
		goto a
	}
	T = cw
	U = aW
	goto b
bB:
	ek = base.B2i32(uint32((q-25)&255) < 3)
	goto by
bw:
	ej = q - 72
	if base.B2i32(35 <= uint32(ej&255))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(ej))%64)))&1 == 0) != 0 {
		goto bB
	}
	goto bx
bz:
	ig = *(*int32)(unsafe.Add(a, uint32(l0)))
	ih = *(*int32)(unsafe.Add(a, uint32(ig)+4))
	m.StepsLeft = b - 1
	ii = m.T0[ih].(func(*base.Module, int32) int32)(m, l0)
	a = m.M
	b = m.StepsLeft
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(ii)+29)))
	if ij&2 == 0 {
		goto f
	}
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if ik != 68 {
		goto f
	}
	el = 0
	aH = d + 79
	E = f - 948
	il = *(*int32)(unsafe.Add(a, uint32(E)+756))
	if il != 0 {
		goto bC
	}
	m.StepsLeft = b - 1
	io = Fn3351(m, f, aH, el)
	a = m.M
	b = m.StepsLeft
	if io != 0 {
		goto bD
	}
	en = 0
bE:
	eo = en
bF:
	if eo == 0 {
		c = el
		goto a
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if ep == 3 {
		goto f
	}
	if ep == 61 {
		goto bG
	}
bH:
	N = 0
	eB = d + 79
	ah = f - 948
	eC = *(*int32)(unsafe.Add(a, uint32(ah)+756))
	if eC != 0 {
		goto bI
	}
	m.StepsLeft = b - 1
	iI = Fn3351(m, f, eB, N)
	a = m.M
	b = m.StepsLeft
	eE = iI
bJ:
	if eE == 0 {
		c = N
		goto a
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	eF = 28
	bU = 255
	if base.B2i32(uint32((O-eF)&bU) < uint32(eF))|base.B2i32(uint32((O-73)&bU) < 6)|(base.B2i32(O == 17)|base.B2i32(uint32((O-56)&bU) < 16)) == 0 {
		goto bK
	}
bL:
	eH = 1
bM:
	if eH == 0 {
		goto bN
	}
	iJ = m.G0
	P = iJ - 32
	m.G0 = P
	eI = l0 + 624
	eJ = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eK = eJ << 5
	aI = eI + eK
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(aI))))
	if uint32((aJ-17)&255) <= 1 {
		goto bO
	}
	m.StepsLeft = b - 1
	iR = Fn3364(m, aJ&255)
	a = m.M
	b = m.StepsLeft
	eP = aJ
	eQ = eK
	aj = iR
bP:
	bX = *(*int32)(unsafe.Add(a, uint32(l0+eQ+628)))
	iS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	eR = *(*int32)(unsafe.Add(a, uint32(iS)+8))
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(eR)+5)))
	if iT&1 == 0 {
		goto bQ
	}
bR:
	if aj == 536871040 {
		goto bS
	}
	if aj != 536870925 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(P))) = 8432773
	m.StepsLeft = b - 1
	iV = Fn2688(m, l0, bX, 171, P)
	a = m.M
	b = m.StepsLeft
	if iV == 0 {
		goto n
	}
	o = 536870925
o:
	m.G0 = P + 32
	if o == 0 {
		c = N
		goto a
	}
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lD = *(*int64)(unsafe.Add(a, uint32(l0+iY<<5+628)))
	if o == 536870925 {
		goto bT
	}
bU:
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	i0 = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	if uint32(i0) <= 23 {
		goto bV
	}
	aM = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if aM == 0 {
		goto K
	}
	bY = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	bZ = (0-bY)&7 + bY
	b0 = bZ + 24
	i2 = *(*int32)(unsafe.Add(a, uint32(aM)+8))
	if base.B2i32(uint32(i2) < uint32(b0))|base.B2i32(uint32(b0) < uint32(bY)) != 0 {
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = b0
	if bZ != 0 {
		t = bZ
		goto L
	}
K:
	m.StepsLeft = b - 1
	i3 = Fn2611(m, aL, 24)
	a = m.M
	b = m.StepsLeft
	b1 = i3
bW:
	if b1 != 0 {
		t = b1
		goto L
	}
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	i5 = 1
	*(*uint8)(unsafe.Add(a, uint32(i4)+73)) = uint8(i5)
	b2 = 0
bX:
	if b2 == 0 {
		c = N
		goto a
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	eU = 5
	gd = *(*int64)(unsafe.Add(a, uint32(k+i9<<(uint(eU)%32))))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = gd
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = gd
	eV = 0
	m.StepsLeft = b - 1
	ja = Fn2867(m, l0, o, eU, d+16, eV)
	a = m.M
	b = m.StepsLeft
	if ja == eV {
		c = N
		goto a
	}
	h = d + 40
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jc = *(*int32)(unsafe.Add(a, uint32(jb)+96))
	Q = 0
	R = *(*int32)(unsafe.Add(a, uint32(jc)+12))
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(R)+392)))
	if jd != 0 {
		goto bY
	}
	fd = *(*int32)(unsafe.Add(a, uint32(R)))
	if fd != 0 {
		goto bZ
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = 0
	ge = 0
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = ge
	*(*int64)(unsafe.Add(a, uint32(h))) = ge
	jj = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(jj)
M:
	fh = *(*int32)(unsafe.Add(a, uint32(d)+40))
	jk = *(*int32)(unsafe.Add(a, uint32(d)+44))
	if fh != 0 {
		goto b1
	}
	fi = jk
b2:
	jl = 1
	*(*uint8)(unsafe.Add(a, uint32(fi)+13)) = uint8(jl)
	T = b2
	U = cW
	goto b
f:
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lE = *(*int64)(unsafe.Add(a, uint32(l0+jm<<5+628)))
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	jn = *(*int32)(unsafe.Add(a, uint32(aO)+32))
	if uint32(jn) <= 23 {
		goto b3
	}
	aP = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	if aP == 0 {
		goto N
	}
	cg = *(*int32)(unsafe.Add(a, uint32(aP)+4))
	ch = (0-cg)&7 + cg
	ci = ch + 24
	jp = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	if base.B2i32(uint32(jp) < uint32(ci))|base.B2i32(uint32(ci) < uint32(cg)) != 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(aP)+4)) = ci
	if ch != 0 {
		u = ch
		goto O
	}
N:
	m.StepsLeft = b - 1
	jq = Fn2611(m, aO, 24)
	a = m.M
	b = m.StepsLeft
	cj = jq
b4:
	if cj != 0 {
		u = cj
		goto O
	}
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	js = 1
	*(*uint8)(unsafe.Add(a, uint32(jr)+73)) = uint8(js)
	ck = 0
b5:
	if ck == 0 {
		goto b6
	}
	C = 0
	jw = m.G0
	S = jw - 32
	m.G0 = S
	fk = l0 + 624
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fm = fl << 5
	aQ = fk + fm
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	if uint32((aR-17)&255) <= 1 {
		goto b7
	}
	m.StepsLeft = b - 1
	jE = Fn3364(m, aR&255)
	a = m.M
	b = m.StepsLeft
	fr = aR
	fs = fm
	aq = jE
b8:
	cn = *(*int32)(unsafe.Add(a, uint32(l0+fs+628)))
	jF = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ft = *(*int32)(unsafe.Add(a, uint32(jF)+8))
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(ft)+5)))
	if jG&1 == 0 {
		goto b9
	}
ca:
	if aq == 536871040 {
		goto cb
	}
	if aq != 536870925 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(S))) = 8432773
	m.StepsLeft = b - 1
	jI = Fn2688(m, l0, cn, 171, S)
	a = m.M
	b = m.StepsLeft
	if jI == 0 {
		goto p
	}
	G = 536870925
q:
	m.G0 = S + 32
	if G == 0 {
		c = C
		goto a
	}
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lF = *(*int64)(unsafe.Add(a, uint32(l0+jL<<5+628)))
	if G == 536870925 {
		goto cc
	}
cd:
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	jN = *(*int32)(unsafe.Add(a, uint32(aT)+32))
	if uint32(jN) <= 23 {
		goto ce
	}
	aU = *(*int32)(unsafe.Add(a, uint32(aT)+4))
	if aU == 0 {
		goto Q
	}
	co = *(*int32)(unsafe.Add(a, uint32(aU)+4))
	cp = (0-co)&7 + co
	cq = cp + 24
	jP = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if base.B2i32(uint32(jP) < uint32(cq))|base.B2i32(uint32(cq) < uint32(co)) != 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+4)) = cq
	if cp != 0 {
		v = cp
		goto R
	}
Q:
	m.StepsLeft = b - 1
	jQ = Fn2611(m, aT, 24)
	a = m.M
	b = m.StepsLeft
	cr = jQ
cf:
	if cr != 0 {
		v = cr
		goto R
	}
	jR = *(*int32)(unsafe.Add(a, uint32(l0)+920))
	jS = 1
	*(*uint8)(unsafe.Add(a, uint32(jR)+73)) = uint8(jS)
	cs = 0
cg:
	if cs == 0 {
		c = C
		goto a
	}
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gf = *(*int64)(unsafe.Add(a, uint32(k+jW<<5)))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = gf
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = gf
	fw = 0
	m.StepsLeft = b - 1
	jX = Fn2867(m, l0, G, 9, d+24, fw)
	a = m.M
	b = m.StepsLeft
	if jX == fw {
		c = C
		goto a
	}
	m.StepsLeft = b - 1
	aV = Fn11119(m, l, ck, cs, 1081)
	a = m.M
	b = m.StepsLeft
	if aV == 0 {
		c = C
		goto a
	}
	jY = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = jY
	jZ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(jZ))) = aV
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = aV + 12
	aW = 1
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = j0 + aW
	aX = d + 79
	H = f - 948
	j1 = *(*int32)(unsafe.Add(a, uint32(H)+756))
	if j1 != 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	j4 = Fn3351(m, f, aX, 0)
	a = m.M
	b = m.StepsLeft
	if j4 != 0 {
		goto ci
	}
	fy = 0
cj:
	fz = fy
ck:
	if fz == 0 {
		c = C
		goto a
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if j7 != 3 {
		T = C
		U = aW
		goto b
	}
	j8 = m.G0
	cu = j8 - 16
	m.G0 = cu
	w = f - 948
	fA = *(*int32)(unsafe.Add(a, uint32(w)+756))
	if fA != 0 {
		goto cl
	}
	fD = cu + 15
	m.StepsLeft = b - 1
	ka = Fn3351(m, f, fD, 0)
	a = m.M
	b = m.StepsLeft
	if ka == 0 {
		goto S
	}
	fE = fD
cm:
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(fE))))
	if kb == 3 {
		goto S
	}
	kc = *(*int32)(unsafe.Add(a, uint32(w)+756))
	fF = 1
	*(*int32)(unsafe.Add(a, uint32(w)+756)) = kc + fF
	kd = *(*int32)(unsafe.Add(a, uint32(w)+752))
	*(*int32)(unsafe.Add(a, uint32(w)+752)) = (kd - fF) & 3
S:
	m.G0 = cu + 16
	ar = f - 948
	fG = *(*int32)(unsafe.Add(a, uint32(ar)+756))
	if fG != 0 {
		goto cn
	}
	m.StepsLeft = b - 1
	kg = Fn3351(m, f, aX, 0)
	a = m.M
	b = m.StepsLeft
	fI = kg
co:
	if fI == 0 {
		c = C
		goto a
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if fJ == 101 {
		goto bA
	}
	if fJ == 13 {
		goto cp
	}
	fL = 0
	m.StepsLeft = b - 1
	Fn11114(m, l0, 254, fL, 1)
	a = m.M
	b = m.StepsLeft
	c = fL
	goto a
bC:
	im = *(*int32)(unsafe.Add(a, uint32(E)+752))
	em = 1
	in = int32(*(*uint8)(unsafe.Add(a, uint32(E+(im+em)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(in)
	eo = em
	goto bF
bD:
	ip = *(*int32)(unsafe.Add(a, uint32(E)+756))
	bQ = 1
	*(*int32)(unsafe.Add(a, uint32(E)+756)) = ip + bQ
	iq = *(*int32)(unsafe.Add(a, uint32(E)+752))
	*(*int32)(unsafe.Add(a, uint32(E)+752)) = (iq - bQ) & 3
	en = bQ
	goto bE
bG:
	eq = 0
	ir = m.G0
	bR = ir - 16
	m.G0 = bR
	s = f - 948
	er = *(*int32)(unsafe.Add(a, uint32(s)+756))
	if er != 0 {
		goto cq
	}
	eu = bR + 15
	m.StepsLeft = b - 1
	it = Fn3351(m, f, eu, eq)
	a = m.M
	b = m.StepsLeft
	if it == 0 {
		goto T
	}
	ev = eu
cr:
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(ev))))
	if iu == 61 {
		goto T
	}
	iv = *(*int32)(unsafe.Add(a, uint32(s)+756))
	ew = 1
	*(*int32)(unsafe.Add(a, uint32(s)+756)) = iv + ew
	iw = *(*int32)(unsafe.Add(a, uint32(s)+752))
	*(*int32)(unsafe.Add(a, uint32(s)+752)) = (iw - ew) & 3
T:
	m.G0 = bR + 16
	F = f - 948
	ix = *(*int32)(unsafe.Add(a, uint32(F)+756))
	if ix != 0 {
		goto cs
	}
	m.StepsLeft = b - 1
	iA = Fn3351(m, f, aH, 0)
	a = m.M
	b = m.StepsLeft
	if iA != 0 {
		goto ct
	}
	ey = 0
cu:
	ez = ey
cv:
	if ez == 0 {
		c = eq
		goto a
	}
	iD = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	eA = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = iD + eA
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (iE - eA) & 3
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if iF != 61 {
		goto f
	}
	goto bH
cq:
	es = 1
	*(*int32)(unsafe.Add(a, uint32(s)+756)) = er - es
	is = *(*int32)(unsafe.Add(a, uint32(s)+752))
	et = (is + es) & 3
	*(*int32)(unsafe.Add(a, uint32(s)+752)) = et
	ev = s + et<<5 + 624
	goto cr
cs:
	iy = *(*int32)(unsafe.Add(a, uint32(F)+752))
	ex = 1
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(F+(iy+ex)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(iz)
	ez = ex
	goto cv
ct:
	iB = *(*int32)(unsafe.Add(a, uint32(F)+756))
	bS = 1
	*(*int32)(unsafe.Add(a, uint32(F)+756)) = iB + bS
	iC = *(*int32)(unsafe.Add(a, uint32(F)+752))
	*(*int32)(unsafe.Add(a, uint32(F)+752)) = (iC - bS) & 3
	ey = bS
	goto cu
bI:
	bT = 1
	*(*int32)(unsafe.Add(a, uint32(ah)+756)) = eC - bT
	iG = *(*int32)(unsafe.Add(a, uint32(ah)+752))
	eD = (iG + bT) & 3
	*(*int32)(unsafe.Add(a, uint32(ah)+752)) = eD
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(ah+eD<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(eB))) = uint8(iH)
	eE = bT
	goto bJ
cw:
	eH = base.B2i32(uint32((O-25)&255) < 3)
	goto bM
bK:
	eG = O - 72
	if base.B2i32(35 <= uint32(eG&255))|base.B2i32(base.I32_wrap_i64(int64(base.Ui64(int64(25784483841))>>(uint(base.I64_extend_i32_u(eG))%64)))&1 == 0) != 0 {
		goto cw
	}
	goto bL
bN:
	m.StepsLeft = b - 1
	Fn11114(m, l0, 206, 0, 1)
	a = m.M
	b = m.StepsLeft
	c = N
	goto a
cx:
	m.StepsLeft = b - 1
	Fn10874(m, bV, eM)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bO:
	iK = *(*int32)(unsafe.Add(a, uint32(aI)+4))
	iL = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	if aK&-268435456 == 268435456 {
		goto cy
	}
	bW = aK & -268238848
	if bW != 537001984 {
		goto cz
	}
	ai = 2
g:
	if ai != iL-iK {
		goto cA
	}
	eN = aJ
cB:
	eO = eJ << 5
	iQ = *(*int32)(unsafe.Add(a, uint32(eI+eO)+16))
	eP = eN
	eQ = eO
	aj = iQ
	goto bP
cy:
	bV = aK & 268435455
	eL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+276))
	if uint32(eM) <= uint32(bV) {
		goto cx
	}
	iM = *(*int32)(unsafe.Add(a, uint32(eL)+272))
	iN = *(*int32)(unsafe.Add(a, uint32(iM+bV<<2)))
	iO = *(*int32)(unsafe.Add(a, uint32(iN)+4))
	ai = iO
	goto g
cC:
	ai = 3
	goto g
cz:
	if bW == 536936448 {
		ai = 1
		goto g
	}
	if bW != 536870912 {
		goto cC
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aK&65535*12)+uint32(_consts[35])))
	ai = iP
	goto g
cA:
	eN = 126
	goto cB
n:
	o = 0
	goto o
bS:
	*(*int32)(unsafe.Add(a, uint32(P)+16)) = 8482065
	m.StepsLeft = b - 1
	iX = Fn2688(m, l0, bX, 171, P+16)
	a = m.M
	b = m.StepsLeft
	if iX != 0 {
		o = 536871040
		goto o
	}
	goto n
J:
	m.StepsLeft = b - 1
	iW = Fn2679(m, l0, aj, bX, 0, eP&255)
	a = m.M
	b = m.StepsLeft
	if iW == 0 {
		goto n
	}
	o = aj
	goto o
bQ:
	iU = int32(*(*uint16)(unsafe.Add(a, uint32(eR)+33)))
	if iU&64 == 0 {
		goto J
	}
	goto bR
bT:
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iZ = *(*int32)(unsafe.Add(a, uint32(eS)+168))
	*(*int32)(unsafe.Add(a, uint32(eS)+168)) = iZ + 1
	goto bU
L:
	i6 = 1030
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(i6)
	eT = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+20)) = uint8(eT)
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = o
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = eT
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = lD
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	i8 = i7 & 248
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(i8)
	b2 = t
	goto bX
bV:
	m.StepsLeft = b - 1
	i1 = Fn2612(m, aL, 24)
	a = m.M
	b = m.StepsLeft
	b1 = i1
	goto bW
bY:
	je = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if je == 0 {
		al = Q
		am = Q
		an = Q
		goto h
	}
	ak = *(*int32)(unsafe.Add(a, uint32(R)+8))
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	eX = 32 - eW
	if ak != 0 {
		goto cD
	}
	eY = 0
cE:
	b3 = ak + eY<<2
	eZ = -2
	e0 = o * -1640531527
	if uint32(e0) <= 1 {
		goto cF
	}
	aN = e0 & eZ
cG:
	b4 = int32(uint32(aN) >> (uint(eW) % 32))
	b5 = b3 + b4<<4
	b6 = ak + b4<<2
	b7 = *(*int32)(unsafe.Add(a, uint32(b6)))
	if b7 == 0 {
		al = b5
		am = b6
		an = Q
		goto h
	}
	if aN == b7&-2 {
		goto cH
	}
cI:
	e1 = -1
	e2 = int32(int64(e1<<(uint(eX)%32)) ^ int64(e1))
	b8 = e2 & (b4 + 1)
	e3 = b3 + b8<<4
	b9 = ak + b8<<2
	e4 = *(*int32)(unsafe.Add(a, uint32(b9)))
	if e4 == 0 {
		al = e3
		am = b9
		an = Q
		goto h
	}
	e5 = b8
	ca = e3
	cb = 2
	cc = e4
	e6 = b9
cJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aN == cc&-2 {
		goto cK
	}
cL:
	cd = (e5 + cb) & e2
	e7 = b3 + cd<<4
	ce = ak + cd<<2
	e8 = *(*int32)(unsafe.Add(a, uint32(ce)))
	if e8 != 0 {
		e5 = cd
		ca = e7
		cb = cb + 1
		cc = e8
		e6 = ce
		goto cJ
	}
	al = e7
	am = ce
	an = Q
h:
	fc = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(fc)
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = am
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = al
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = fc
	*(*int32)(unsafe.Add(a, uint32(h))) = an
	goto M
cD:
	eY = int32(1) << (uint(eX) % 32)
	goto cE
cF:
	aN = eZ
	goto cG
U:
	if 1 < uint32(e9) {
		goto cM
	}
	fb = 0
cN:
	al = cf
	am = fa
	an = fb
	goto h
cH:
	jf = *(*int32)(unsafe.Add(a, uint32(b5)))
	if o == jf {
		cf = b5
		e9 = b7
		fa = b6
		goto U
	}
	goto cI
cK:
	jg = *(*int32)(unsafe.Add(a, uint32(ca)))
	if o == jg {
		cf = ca
		e9 = cc
		fa = e6
		goto U
	}
	goto cL
cM:
	fb = cf
	goto cN
bZ:
	ao = R + 8
	fe = fd << 4
cO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jh = *(*int32)(unsafe.Add(a, uint32(ao)))
	if jh == o {
		goto cP
	}
	ff = 16
	fg = fe - ff
	if fg != 0 {
		ao = ao + ff
		fe = fg
		goto cO
	}
	goto b0
cP:
	ji = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+20)) = uint8(ji)
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = ao
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(h))) = 0
	goto M
b1:
	fi = fh
	goto b2
O:
	jt = 1030
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(jt)
	fj = 0
	*(*uint8)(unsafe.Add(a, uint32(u)+20)) = uint8(fj)
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = 536870991
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = fj
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = lE
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	jv = ju & 248
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(jv)
	ck = u
	goto b5
b3:
	m.StepsLeft = b - 1
	jo = Fn2612(m, aO, 24)
	a = m.M
	b = m.StepsLeft
	cj = jo
	goto b4
b6:
	c = 0
	goto a
cQ:
	m.StepsLeft = b - 1
	Fn10874(m, cl, fo)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b7:
	jx = *(*int32)(unsafe.Add(a, uint32(aQ)+4))
	jy = *(*int32)(unsafe.Add(a, uint32(aQ)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(aQ)+16))
	if aS&-268435456 == 268435456 {
		goto cR
	}
	cm = aS & -268238848
	if cm != 537001984 {
		goto cS
	}
	ap = 2
i:
	if ap != jy-jx {
		goto cT
	}
	fp = aR
cU:
	fq = fl << 5
	jD = *(*int32)(unsafe.Add(a, uint32(fk+fq)+16))
	fr = fp
	fs = fq
	aq = jD
	goto b8
cR:
	cl = aS & 268435455
	fn = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+276))
	if uint32(fo) <= uint32(cl) {
		goto cQ
	}
	jz = *(*int32)(unsafe.Add(a, uint32(fn)+272))
	jA = *(*int32)(unsafe.Add(a, uint32(jz+cl<<2)))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+4))
	ap = jB
	goto i
cV:
	ap = 3
	goto i
cS:
	if cm == 536936448 {
		ap = 1
		goto i
	}
	if cm != 536870912 {
		goto cV
	}
	jC = *(*int32)(unsafe.Add(a, uint32(aS&65535*12)+uint32(_consts[35])))
	ap = jC
	goto i
cT:
	fp = 126
	goto cU
p:
	G = 0
	goto q
cb:
	*(*int32)(unsafe.Add(a, uint32(S)+16)) = 8482065
	m.StepsLeft = b - 1
	jK = Fn2688(m, l0, cn, 171, S+16)
	a = m.M
	b = m.StepsLeft
	if jK != 0 {
		G = 536871040
		goto q
	}
	goto p
P:
	m.StepsLeft = b - 1
	jJ = Fn2679(m, l0, aq, cn, C, fr&255)
	a = m.M
	b = m.StepsLeft
	if jJ == 0 {
		goto p
	}
	G = aq
	goto q
b9:
	jH = int32(*(*uint16)(unsafe.Add(a, uint32(ft)+33)))
	if jH&64 == 0 {
		goto P
	}
	goto ca
cc:
	fu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jM = *(*int32)(unsafe.Add(a, uint32(fu)+168))
	*(*int32)(unsafe.Add(a, uint32(fu)+168)) = jM + 1
	goto cd
R:
	jT = 1030
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(jT)
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(v)+20)) = uint8(fv)
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = G
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = fv
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = lF
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	jV = jU & 248
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(jV)
	cs = v
	goto cg
ce:
	m.StepsLeft = b - 1
	jO = Fn2612(m, aT, 24)
	a = m.M
	b = m.StepsLeft
	cr = jO
	goto cf
ch:
	j2 = *(*int32)(unsafe.Add(a, uint32(H)+752))
	fx = 1
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(H+(j2+fx)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(j3)
	fz = fx
	goto ck
ci:
	j5 = *(*int32)(unsafe.Add(a, uint32(H)+756))
	ct = 1
	*(*int32)(unsafe.Add(a, uint32(H)+756)) = j5 + ct
	j6 = *(*int32)(unsafe.Add(a, uint32(H)+752))
	*(*int32)(unsafe.Add(a, uint32(H)+752)) = (j6 - ct) & 3
	fy = ct
	goto cj
cl:
	fB = 1
	*(*int32)(unsafe.Add(a, uint32(w)+756)) = fA - fB
	j9 = *(*int32)(unsafe.Add(a, uint32(w)+752))
	fC = (j9 + fB) & 3
	*(*int32)(unsafe.Add(a, uint32(w)+752)) = fC
	fE = w + fC<<5 + 624
	goto cm
cn:
	cv = 1
	*(*int32)(unsafe.Add(a, uint32(ar)+756)) = fG - cv
	ke = *(*int32)(unsafe.Add(a, uint32(ar)+752))
	fH = (ke + cv) & 3
	*(*int32)(unsafe.Add(a, uint32(ar)+752)) = fH
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(ar+fH<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(aX))) = uint8(kf)
	fI = cv
	goto co
cp:
	fK = 0
	m.StepsLeft = b - 1
	kh = Fn2877(m, l0, e)
	a = m.M
	b = m.StepsLeft
	if kh != 0 {
		T = fK
		U = aW
		goto b
	}
	c = fK
	goto a
aB:
	fO = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fN - fO
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fP = (kk + fO) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fP
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fP<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(as)+15)) = uint8(fQ)
	fR = fQ
	goto aD
aC:
	cx = 0
	goto A
aE:
	cx = 1
	goto A
aF:
	c = 0
	goto a
aG:
	fU = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = fT - fU
	ko = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	fV = (ko + fU) & 3
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = fV
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l0+fV<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(at)+15)) = uint8(fW)
	fX = fW
	goto aI
aH:
	cy = 0
	goto B
aJ:
	cy = 1
	goto B
z:
	kz = 1036
	*(*uint16)(unsafe.Add(a, uint32(x))) = uint16(kz)
	a0 = 0
	*(*uint8)(unsafe.Add(a, uint32(x)+20)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = ks
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = a0
	*(*int64)(unsafe.Add(a, uint32(x)+4)) = lG
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(x)+2)))
	kB = kA & 248
	*(*uint8)(unsafe.Add(a, uint32(x)+2)) = uint8(kB)
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	if kC != 0 {
		goto cW
	}
	m.StepsLeft = b - 1
	kF = Fn3351(m, f, d+79, 1)
	a = m.M
	b = m.StepsLeft
	if kF == 0 {
		c = a0
		goto a
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+756))
	f0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+756)) = kG + f0
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	*(*int32)(unsafe.Add(a, uint32(l0)+752)) = (kH - f0) & 3
cX:
	kI = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	gg = *(*int64)(unsafe.Add(a, uint32(k+kI<<5)))
	if au == 0 {
		goto cY
	}
	a4 = *(*int32)(unsafe.Add(a, uint32(l0)+924))
	kP = *(*int32)(unsafe.Add(a, uint32(a4)+32))
	if uint32(kP) <= 31 {
		goto cZ
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(a4)+4))
	if a5 == 0 {
		goto V
	}
	cI = *(*int32)(unsafe.Add(a, uint32(a5)+4))
	cJ = (0-cI)&7 + cI
	cK = cJ + 32
	kR = *(*int32)(unsafe.Add(a, uint32(a5)+8))
	if base.B2i32(uint32(kR) < uint32(cK))|base.B2i32(uint32(cK) < uint32(cI)) != 0 {
		goto V
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = cK
	if cJ != 0 {
		j = cJ
		goto W
	}
V:
	m.StepsLeft = b - 1
	kS = Fn2611(m, a4, 32)
	a = m.M
	b = m.StepsLeft
	cL = kS
c0:
	if cL != 0 {
		j = cL
		goto W
	}
	kT = *(*int32)(unsafe.Add(a, uint32(l)))
	kU = 1
	*(*uint8)(unsafe.Add(a, uint32(kT)+73)) = uint8(kU)
	c = 0
	goto a
ay:
	m.StepsLeft = b - 1
	ku = Fn2612(m, aY, 24)
	a = m.M
	b = m.StepsLeft
	cD = ku
	goto az
cW:
	kD = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(l0+(kD+1)&3<<5)+624)))
	*(*uint8)(unsafe.Add(a, uint32(d)+79)) = uint8(kE)
	goto cX
r:
	a6 = 0
	m.StepsLeft = b - 1
	k9 = Fn2843(m, l0, 1)
	a = m.M
	b = m.StepsLeft
	if k9 == a6 {
		c = a6
		goto a
	}
	la = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lH = *(*int64)(unsafe.Add(a, uint32(k+la<<5)))
	a7 = 24
	a8 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	lb = *(*int32)(unsafe.Add(a, uint32(a8)+32))
	if uint32(lb) < uint32(a7) {
		goto c1
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if a9 == 0 {
		goto X
	}
	cO = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	cP = (0-cO)&7 + cO
	cQ = cP + a7
	ld = *(*int32)(unsafe.Add(a, uint32(a9)+8))
	if base.B2i32(uint32(ld) < uint32(cQ))|base.B2i32(uint32(cQ) < uint32(cO)) != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = cQ
	if cP != 0 {
		p = cP
		goto Y
	}
X:
	m.StepsLeft = b - 1
	le = Fn2611(m, a8, a7)
	a = m.M
	b = m.StepsLeft
	cR = le
c2:
	if cR != 0 {
		p = cR
		goto Y
	}
	lf = *(*int32)(unsafe.Add(a, uint32(l)))
	lg = 1
	*(*uint8)(unsafe.Add(a, uint32(lf)+73)) = uint8(lg)
	p = 0
Y:
	if p == 0 {
		c = a6
		goto a
	}
	lh = 1085
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(lh)
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = cN
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = x
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = 0
	li = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	lj = li & 248
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(lj)
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = lH&-4294967296 | f9
	lk = *(*int32)(unsafe.Add(a, uint32(l0)+752))
	lI = *(*int64)(unsafe.Add(a, uint32(k+lk<<5)))
	ba = 28
	bb = *(*int32)(unsafe.Add(a, uint32(l)+4))
	ll = *(*int32)(unsafe.Add(a, uint32(bb)+32))
	if uint32(ll) < uint32(ba) {
		goto c3
	}
	bc = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bc == 0 {
		goto Z
	}
	cS = *(*int32)(unsafe.Add(a, uint32(bc)+4))
	cT = (0-cS)&7 + cS
	cU = cT + ba
	ln = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if base.B2i32(uint32(ln) < uint32(cU))|base.B2i32(uint32(cU) < uint32(cS)) != 0 {
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+4)) = cU
	if cT != 0 {
		i = cT
		goto aa
	}
Z:
	m.StepsLeft = b - 1
	lo = Fn2611(m, bb, ba)
	a = m.M
	b = m.StepsLeft
	cV = lo
c4:
	if cV != 0 {
		i = cV
		goto aa
	}
	lp = *(*int32)(unsafe.Add(a, uint32(l)))
	lq = 1
	*(*uint8)(unsafe.Add(a, uint32(lp)+73)) = uint8(lq)
	i = 0
aa:
	if i == 0 {
		c = a6
		goto a
	}
	lr = 1079
	*(*uint16)(unsafe.Add(a, uint32(i))) = uint16(lr)
	*(*uint8)(unsafe.Add(a, uint32(i)+24)) = uint8(au)
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = p
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 0
	if au != 0 {
		goto c5
	}
	f7 = cz
c6:
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = f7
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(i)+2)))
	lt = ls & 248
	*(*uint8)(unsafe.Add(a, uint32(i)+2)) = uint8(lt)
	*(*int64)(unsafe.Add(a, uint32(i)+4)) = lI&-4294967296 | f9
	lu = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lv = *(*int32)(unsafe.Add(a, uint32(lu)+8))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+40))
	m.StepsLeft = b - 1
	lx = Fn1761(m, lw, i)
	a = m.M
	b = m.StepsLeft
	if lx != 0 {
		goto c7
	}
	f8 = 0
c8:
	c = f8
	goto a
c9:
	k6 = 1108
	*(*uint16)(unsafe.Add(a, uint32(y))) = uint16(k6)
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(y)+4)) = gg
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(y)+2)))
	k8 = k7 & 248
	*(*uint8)(unsafe.Add(a, uint32(y)+2)) = uint8(k8)
	cN = y
	goto r
cY:
	a1 = 16
	a2 = *(*int32)(unsafe.Add(a, uint32(l)+4))
	kJ = *(*int32)(unsafe.Add(a, uint32(a2)+32))
	if uint32(kJ) < uint32(a1) {
		goto da
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(a2)+4))
	if a3 == 0 {
		goto ab
	}
	cE = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	cF = (0-cE)&7 + cE
	cG = cF + a1
	kL = *(*int32)(unsafe.Add(a, uint32(a3)+8))
	if base.B2i32(uint32(kL) < uint32(cG))|base.B2i32(uint32(cG) < uint32(cE)) != 0 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = cG
	if cF != 0 {
		y = cF
		goto ac
	}
ab:
	m.StepsLeft = b - 1
	kM = Fn2611(m, a2, a1)
	a = m.M
	b = m.StepsLeft
	cH = kM
db:
	if cH != 0 {
		y = cH
		goto ac
	}
	kN = *(*int32)(unsafe.Add(a, uint32(l)))
	kO = 1
	*(*uint8)(unsafe.Add(a, uint32(kN)+73)) = uint8(kO)
	y = 0
ac:
	if y != 0 {
		goto c9
	}
	c = a0
	goto a
da:
	m.StepsLeft = b - 1
	kK = Fn2612(m, a2, a1)
	a = m.M
	b = m.StepsLeft
	cH = kK
	goto db
W:
	kV = 1083
	*(*uint16)(unsafe.Add(a, uint32(j))) = uint16(kV)
	gh = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = gh
	*(*int64)(unsafe.Add(a, uint32(j)+12)) = gh
	*(*int64)(unsafe.Add(a, uint32(j)+4)) = gg
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = j + 16
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(j)+2)))
	kX = kW & 248
	*(*uint8)(unsafe.Add(a, uint32(j)+2)) = uint8(kX)
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(d)+79)))
	if kY != 42 {
		cN = j
		goto r
	}
	kZ = m.G0
	cM = kZ - 16
	m.G0 = cM
	z = f - 948
	f1 = *(*int32)(unsafe.Add(a, uint32(z)+756))
	if f1 != 0 {
		goto dc
	}
	f4 = cM + 15
	m.StepsLeft = b - 1
	k1 = Fn3351(m, f, f4, 1)
	a = m.M
	b = m.StepsLeft
	if k1 == 0 {
		goto ad
	}
	f5 = f4
dd:
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(f5))))
	if k2 == 42 {
		goto ad
	}
	k3 = *(*int32)(unsafe.Add(a, uint32(z)+756))
	f6 = 1
	*(*int32)(unsafe.Add(a, uint32(z)+756)) = k3 + f6
	k4 = *(*int32)(unsafe.Add(a, uint32(z)+752))
	*(*int32)(unsafe.Add(a, uint32(z)+752)) = (k4 - f6) & 3
ad:
	m.G0 = cM + 16
	m.StepsLeft = b - 1
	k5 = Fn2879(m, l0, j)
	a = m.M
	b = m.StepsLeft
	if k5 != 0 {
		cN = j
		goto r
	}
	c = 0
	goto a
cZ:
	m.StepsLeft = b - 1
	kQ = Fn2612(m, a4, 32)
	a = m.M
	b = m.StepsLeft
	cL = kQ
	goto c0
dc:
	f2 = 1
	*(*int32)(unsafe.Add(a, uint32(z)+756)) = f1 - f2
	k0 = *(*int32)(unsafe.Add(a, uint32(z)+752))
	f3 = (k0 + f2) & 3
	*(*int32)(unsafe.Add(a, uint32(z)+752)) = f3
	f5 = z + f3<<5 + 624
	goto dd
c1:
	m.StepsLeft = b - 1
	lc = Fn2612(m, a8, a7)
	a = m.M
	b = m.StepsLeft
	cR = lc
	goto c2
c3:
	m.StepsLeft = b - 1
	lm = Fn2612(m, bb, ba)
	a = m.M
	b = m.StepsLeft
	cV = lm
	goto c4
c5:
	f7 = e
	goto c6
c7:
	f8 = i
	goto c8
}
func Fn3440(m *base.Module, l0 int32, l1 int32, l2 int64) {
	var Z uint32
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var y, c5, b, bp, q, bq, br, aa, ab, ac, ad, z, bs, bt, bu, bv int32
	var bw, bx, n, ae, af, by, r, bz, ag, A, ah, ai, c6, c7, B, bA int32
	var bB, bC, bD, j, c8, bE, bF, aj, ak, al, C, bG, D, c9, bH, bI int32
	var bJ, bK, e, da, am, bL, bM, an, bN, d, db, o, dc, dd, bO, ao int32
	var de, ap, df, bP, dg, bQ, s, bR, bS, aq, ar, as, E, bT, dh, at int32
	var bU, di, F, bV, au, bW, bX, dj, t, bY, bZ, av, aw, ax, G, b0 int32
	var b1, dk, H, dl, i, dm, ay, az, dn, b2, g, aA, I, b3, do, b4 int32
	var b5, J, dp, b6, b7, b8, b9, aB, aC, aD, aE, aF, dq, aG, K, dr int32
	var aH, aI, ds, ca, aJ, cb, dt, du, dv, dw, cc, dx, cd, L, ce, N int32
	var cf, dy, aK, cg, dz, aL, ch, aM, O, dA, aN, ci, aO, aP, cj, p int32
	var aQ, ck, u, cl, cm, dB, P, dC, aR, Q, aS, aT, dD, cn, dE, R int32
	var co, dF, f, dG, dH, k, v, aU, dI, dJ, cp, dK, dL, dM, cq, cr int32
	var dN, cs, dO, dP, dQ, dR, dS, dT, ct, dU, dV, cu, dW, cv, dX, dY int32
	var cw, dZ, d0, d1, d2, aV, aW, d3, d4, d5, d6, d7, aX, aY, d8, d9 int32
	var ea, eb, ec, aZ, a0, ed, ee, ef, eg, eh, a1, a2, ei, ej, ek, el int32
	var em, a3, a4, en, eo, ep, eq, er, a5, a6, es, et, eu, ev, ew, a7 int32
	var a8, ex, ey, ez, eA, eB, a9, eC, eD, h, ba, S, cx, eE, cy, cz int32
	var T, eF, cA, cB, cC, cD, bb, bc, bd, be, bf, eG, bg, U, eH, bh int32
	var bi, eI, cE, bj, cF, eJ, eK, eL, eM, cG, eN, cH, eO, eP, eQ, eR int32
	var cI, eS, eT, cJ, eU, eV, cK, eW, eX, eY, eZ, bk, e0, e1, cL, e2 int32
	var cM, e3, e4, cN, e5, e6, cO, e7, e8, e9, fa, bl, fb, fc, cP, fd int32
	var l, V, cQ, W, cR, bm, cS, cT, cU, cV, X, cW, w, cX, cY, cZ int64
	var x, c0, fe, c1, c2, ff, bn, c3, bo, c4, Y int64
	_, _, _, _, _, _, _, _ = dr, dy, dT, eH, e0, e2, fb, fd
	y = 0
	c5 = m.G0
	b = c5 - 1168
	m.G0 = b
	if base.I32_wrap_i64(l2)&1 == y {
		goto L
	}
	bp = y
M:
	q = bp
	cR = 0
N:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bq = 64
	br = q + 1
	if uint32(br) <= uint32(bq) {
		goto O
	}
	aa = br
P:
	bm = int64(1) << (uint(base.I64_extend_i32_u(q&255)) % 64)
	cS = 0
	if bm&19993770695056 == cS {
		goto Q
	}
	cT = cS
R:
	if uint32((q-31)&255) < 254 {
		goto S
	}
	cU = bm
T:
	cV = cU | cR
	ab = q
U:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if ab == aa-1 {
		goto V
	}
	ac = ab + 1
	if int64(uint64(l2)>>(uint(base.I64_extend_i32_u(ac))%64))&1 == 0 {
		ab = ac
		goto U
	}
	ad = ac
W:
	if ad != 64 {
		q = ad
		cR = cV
		goto N
	}
	X = cV
X:
	cW = l2 & (X ^ -1)
	w = 0
	z = l1 + 576
	bs = y
Y:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	cX = int64(uint64(X) >> (uint(w) % 64))
	if cX&1 == 0 {
		goto y
	}
	bt = *(*int32)(unsafe.Add(a, uint32(z-4)))
	if bt == 0 {
		goto y
	}
	bu = *(*int32)(unsafe.Add(a, uint32(bt)+8))
	if bu != 0 {
		n = bu
		ae = bs
		goto z
	}
y:
	if w == 44 {
		goto Z
	}
	if cX&2 == 0 {
		goto A
	}
	bw = *(*int32)(unsafe.Add(a, uint32(z)))
	if bw == 0 {
		goto A
	}
	bx = *(*int32)(unsafe.Add(a, uint32(bw)+8))
	if bx != 0 {
		goto aa
	}
A:
	cY = w + 2
	w = cY
	z = z + 8
	bs = base.I32_wrap_i64(cY)
	goto Y
L:
	l = 0
ab:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	V = int64(uint64(l2) >> (uint(l) % 64))
	if V&2 != 0 {
		goto ac
	}
	if V&4 != 0 {
		goto ad
	}
	if V&8 == 0 {
		goto ae
	}
	W = l + 3
d:
	bp = base.I32_wrap_i64(W)
	goto M
ac:
	W = l + 1
	goto d
ad:
	W = l + 2
	goto d
ae:
	if l == 60 {
		goto af
	}
	cQ = l + 4
	if V&16 == 0 {
		l = cQ
		goto ab
	}
	W = cQ
	goto d
af:
	X = 0
	goto X
O:
	aa = bq
	goto P
Q:
	cT = bm
	goto R
S:
	cU = cT
	goto T
V:
	ad = aa
	goto W
e:
	c6 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1160)) = uint8(c6)
	cZ = 0
	*(*int64)(unsafe.Add(a, uint32(b)+1152)) = cZ
	c7 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1148)) = uint8(c7)
	*(*int64)(unsafe.Add(a, uint32(b)+1136)) = cW
	*(*int32)(unsafe.Add(a, uint32(b)+1144)) = l1
	x = cZ
	B = l1 + 576
ag:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	c0 = int64(uint64(cW) >> (uint(x) % 64))
	if c0&1 == 0 {
		goto B
	}
	bA = *(*int32)(unsafe.Add(a, uint32(B-4)))
	if bA == 0 {
		goto B
	}
	bB = *(*int32)(unsafe.Add(a, uint32(bA)+8))
	if bB != 0 {
		j = bB
		goto C
	}
B:
	fe = x + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1148)) = uint8(fe)
	if x == 44 {
		goto D
	}
	if c0&2 == 0 {
		goto E
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)))
	if bC == 0 {
		goto E
	}
	bD = *(*int32)(unsafe.Add(a, uint32(bC)+8))
	if bD != 0 {
		j = bD
		goto C
	}
E:
	c1 = x + 2
	*(*uint8)(unsafe.Add(a, uint32(b)+1148)) = uint8(c1)
	x = c1
	B = B + 8
	goto ag
z:
	af = 255
	by = n
ah:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	r = *(*int32)(unsafe.Add(a, uint32(by)+8))
	bz = base.B2i32(r == n)
	if r == n {
		ag = r
		A = n
		ah = ae
		ai = bz
		goto e
	}
	if af != 0 {
		af = af - 1
		by = r
		goto ah
	}
	ag = r
	A = n
	ah = ae
	ai = bz
	goto e
aa:
	n = bx
	ae = base.I32_wrap_i64(w) + 1
	goto z
Z:
	bv = 0
	ag = bv
	A = bv
	ah = 45
	ai = 1
	goto e
D:
	bI = 25954296
	*(*int32)(unsafe.Add(a, uint32(b)+1132)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+1120)) = 4294967296
	bJ = b + 1128
	*(*int32)(unsafe.Add(a, uint32(b)+1116)) = bJ
	m.StepsLeft = c - 1
	bK = Fn1044(m, bI)
	a = m.M
	c = m.StepsLeft
	if bK == 0 {
		goto ai
	}
	eR = m.G1
	*(*int32)(unsafe.Add(a, uint32(eR+40))) = bK
aj:
	cI = 8530256
	eS = m.G1
	eT = *(*int32)(unsafe.Add(a, uint32(eS+40)))
	m.StepsLeft = c - 1
	cJ = Fn927(m, eT)
	a = m.M
	c = m.StepsLeft
	eU = *(*int32)(unsafe.Add(a, _consts[36]))
	if eU < 0 {
		goto ak
	}
	m.StepsLeft = c - 1
	eV = Fn1027(m, 25925896)
	a = m.M
	c = m.StepsLeft
	cK = eV
al:
	eW = *(*int32)(unsafe.Add(a, _consts[37]))
	eX = *(*int32)(unsafe.Add(a, _consts[38]))
	eY = int32(*(*uint8)(unsafe.Add(a, _consts[39])))
	if eY == 0 {
		goto am
	}
	m.StepsLeft = c - 1
	eZ = Fn1018(m, cI)
	a = m.M
	c = m.StepsLeft
	bk = 25925896
	m.StepsLeft = c - 1
	e0 = Fn985(m, cI, eZ, 1, bk)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 58, bk)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 32, bk)
	a = m.M
	c = m.StepsLeft
am:
	m.StepsLeft = c - 1
	e1 = Fn1018(m, cJ)
	a = m.M
	c = m.StepsLeft
	cL = 25925896
	m.StepsLeft = c - 1
	e2 = Fn985(m, cJ, e1, 1, cL)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 10, cL)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[38])) = eX
	*(*int32)(unsafe.Add(a, _consts[37])) = eW
	if base.B2i32(cK == 0) == 0 {
		goto an
	}
ao:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606152
	base.Wasm_trap_unreachable()
	for {
	}
ap:
	c8 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1160)) = uint8(c8)
	*(*int32)(unsafe.Add(a, uint32(b)+1152)) = j
	bE = j
	bF = 256
aq:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aj = *(*int32)(unsafe.Add(a, uint32(bE)+8))
	if aj == j {
		D = aj
		goto c
	}
	ak = *(*int32)(unsafe.Add(a, uint32(aj)+8))
	if ak == j {
		D = ak
		goto c
	}
	al = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	if al == j {
		D = al
		goto c
	}
	C = *(*int32)(unsafe.Add(a, uint32(al)+8))
	if C == j {
		D = C
		goto c
	}
	bG = bF - 4
	if bG != 0 {
		bE = C
		bF = bG
		goto aq
	}
	bH = C
ar:
	*(*int32)(unsafe.Add(a, uint32(b)+1156)) = bH
	goto D
C:
	goto ap
as:
	c9 = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1160)) = uint8(c9)
	bH = D
	goto ar
c:
	goto as
F:
	cM = 8530192
	e3 = m.G1
	e4 = *(*int32)(unsafe.Add(a, uint32(e3+40)))
	m.StepsLeft = c - 1
	cN = Fn927(m, e4)
	a = m.M
	c = m.StepsLeft
	e5 = *(*int32)(unsafe.Add(a, _consts[36]))
	if e5 < 0 {
		goto at
	}
	m.StepsLeft = c - 1
	e6 = Fn1027(m, 25925896)
	a = m.M
	c = m.StepsLeft
	cO = e6
au:
	e7 = *(*int32)(unsafe.Add(a, _consts[37]))
	e8 = *(*int32)(unsafe.Add(a, _consts[38]))
	e9 = int32(*(*uint8)(unsafe.Add(a, _consts[40])))
	if e9 == 0 {
		goto av
	}
	m.StepsLeft = c - 1
	fa = Fn1018(m, cM)
	a = m.M
	c = m.StepsLeft
	bl = 25925896
	m.StepsLeft = c - 1
	fb = Fn985(m, cM, fa, 1, bl)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 58, bl)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 32, bl)
	a = m.M
	c = m.StepsLeft
av:
	m.StepsLeft = c - 1
	fc = Fn1018(m, cN)
	a = m.M
	c = m.StepsLeft
	cP = 25925896
	m.StepsLeft = c - 1
	fd = Fn985(m, cN, fc, 1, cP)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn976(m, 10, cP)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[38])) = e8
	*(*int32)(unsafe.Add(a, _consts[37])) = e7
	if base.B2i32(cO == 0) == 0 {
		goto aw
	}
ax:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8606077
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	e = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1104)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+976)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+968)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+840)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+832)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+704)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+696)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+568)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+560)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+432)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+424)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+296)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+288)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+160)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+152)) = uint8(e)
	*(*uint8)(unsafe.Add(a, uint32(b)+24)) = uint8(e)
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = e
	da = 58
	*(*uint8)(unsafe.Add(a, uint32(b)+12)) = uint8(da)
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = b + 1116
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = l0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+2852))
	if am == e {
		goto f
	}
	bL = 8
	if uint32(bL) <= uint32(am) {
		goto ay
	}
	bM = am
az:
	an = y
aA:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bN = *(*int32)(unsafe.Add(a, uint32(b)+1152))
	if bN == 0 {
		goto f
	}
	d = b + 24 + an*136
	db = int32(*(*uint8)(unsafe.Add(a, uint32(d)+128)))
	if db == 0 {
		goto aB
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619937
	base.Wasm_trap_unreachable()
	for {
	}
f:
	g = *(*int32)(unsafe.Add(a, uint32(b)+1132))
	aA = 0
	I = *(*int32)(unsafe.Add(a, uint32(g)))
	b3 = I & 128
	do = *(*int32)(unsafe.Add(a, uint32(g)+8))
	b4 = I & 15
	if b4 == aA {
		aC = aA
		aD = aA
		goto g
	}
	b5 = m.G1
	J = b5 + 52
	dp = *(*int32)(unsafe.Add(a, uint32(J)+20))
	b6 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if dp != b6&1073741823 {
		aH = 63
		goto h
	}
	if I&3 != 1 {
		goto G
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(g)+20))
	if b7 == 0 {
		goto G
	}
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = b7 - 1
	aI = 0
aC:
	if aI == 0 {
		goto aD
	}
	eQ = m.G1
	*(*int32)(unsafe.Add(a, uint32(eQ+40))) = aI
	goto F
ay:
	bM = bL
	goto az
i:
	az = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+128)) = uint8(az)
	m.StepsLeft = c - 1
	Fn3763(m, l0, d, b+1116)
	a = m.M
	c = m.StepsLeft
	dn = *(*int32)(unsafe.Add(a, uint32(b)+20))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = dn + az
	b2 = an + az
	if b2 != bM {
		an = b2
		goto aA
	}
	goto f
j:
	*(*int32)(unsafe.Add(a, uint32(b)+1156)) = ay
	goto i
a:
	dm = 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1160)) = uint8(dm)
	ay = i
	goto j
aB:
	c2 = 0
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = c2
	o = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+32)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = 1
	dc = 58
	*(*uint8)(unsafe.Add(a, uint32(d)+20)) = uint8(dc)
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = l0
	*(*uint8)(unsafe.Add(a, uint32(d)+12)) = uint8(o)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = c2
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = o
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = bN
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = o
	dd = 2
	*(*uint8)(unsafe.Add(a, uint32(d)+104)) = uint8(dd)
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = o
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = 9223372036854775807
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = 1561
	*(*int32)(unsafe.Add(a, uint32(d))) = 25399900
	bO = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = bO
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bO
	*(*int32)(unsafe.Add(a, uint32(d)+64)) = b + 1136
	ao = *(*int32)(unsafe.Add(a, uint32(b)+1156))
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = ao
	de = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1160)))
	if de == o {
		goto aE
	}
	*(*int32)(unsafe.Add(a, uint32(b)+1152)) = 0
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1148)))
	at = dh + 1
	*(*uint8)(unsafe.Add(a, uint32(b)+1148)) = uint8(at)
	bU = at & 255
	if 44 < uint32(bU) {
		goto i
	}
	di = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	ff = *(*int64)(unsafe.Add(a, uint32(b)+1136))
	bn = base.I64_extend_i32_u(at) & 255
	F = di + bU<<2 + 572
aF:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if int64(uint64(ff)>>(uint(bn)%64))&1 == 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(F)))
	if bV == 0 {
		goto k
	}
	au = *(*int32)(unsafe.Add(a, uint32(bV)+8))
	if au == 0 {
		goto k
	}
	bW = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1160)) = uint8(bW)
	*(*int32)(unsafe.Add(a, uint32(b)+1152)) = au
	bX = *(*int32)(unsafe.Add(a, uint32(F)))
	if bX != 0 {
		goto aG
	}
	t = bW
aH:
	bY = au
	bZ = 256
aI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	av = *(*int32)(unsafe.Add(a, uint32(bY)+8))
	if av == t {
		i = av
		goto a
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av)+8))
	if aw == t {
		i = aw
		goto a
	}
	ax = *(*int32)(unsafe.Add(a, uint32(aw)+8))
	if ax == t {
		i = ax
		goto a
	}
	G = *(*int32)(unsafe.Add(a, uint32(ax)+8))
	if G == t {
		i = G
		goto a
	}
	b0 = bZ - 4
	if b0 != 0 {
		bY = G
		bZ = b0
		goto aI
	}
	ay = G
	goto j
aJ:
	dk = m.G0
	H = dk - 16
	m.G0 = H
	*(*int32)(unsafe.Add(a, uint32(H)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(H))) = ap
	m.StepsLeft = c - 1
	dl = Fn10873(m, 8584077, H)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = dl
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	*(*int32)(unsafe.Add(a, uint32(b)+1152)) = ao
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1148)))
	if 45 <= uint32(ap) {
		goto aJ
	}
	df = *(*int32)(unsafe.Add(a, uint32(b)+1144))
	bP = *(*int32)(unsafe.Add(a, uint32(df+ap<<2)+572))
	if bP == 0 {
		goto aK
	}
	dg = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	bQ = 256
	s = dg
aL:
	bR = ao
	bS = bQ
aM:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aq = *(*int32)(unsafe.Add(a, uint32(bR)+8))
	if aq == s {
		i = aq
		goto a
	}
	ar = *(*int32)(unsafe.Add(a, uint32(aq)+8))
	if ar == s {
		i = ar
		goto a
	}
	as = *(*int32)(unsafe.Add(a, uint32(ar)+8))
	if as == s {
		i = as
		goto a
	}
	E = *(*int32)(unsafe.Add(a, uint32(as)+8))
	if E == s {
		i = E
		goto a
	}
	bT = bS - 4
	if bT != 0 {
		bR = E
		bS = bT
		goto aM
	}
	ay = E
	goto j
aK:
	bQ = 256
	s = 0
	goto aL
k:
	c3 = bn + 1
	b1 = base.I32_wrap_i64(c3)
	*(*uint8)(unsafe.Add(a, uint32(b)+1148)) = uint8(b1)
	if b1&255 != 45 {
		bn = c3
		F = F + 4
		goto aF
	}
	goto i
aG:
	dj = *(*int32)(unsafe.Add(a, uint32(bX)+8))
	t = dj
	goto aH
h:
	aI = aH
	goto aC
g:
	aE = g + 4
aN:
	Z++
	if Z&16383 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aE)))
	dq = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(aE))), base.Ui32(aF), base.Ui32(aC)))
	if aF != dq {
		goto aN
	}
	aG = 0
	if base.B2i32(b4 == aG)|base.B2i32(b3 == aG) == aG {
		goto aO
	}
aP:
	K = 0
	if base.B2i32(do == K)&base.B2i32(K <= aF) != 0 {
		aH = K
		goto h
	}
	dr = base.AtomicNotify(m, aE, int32(0), int32(1))
	aH = K
	goto h
G:
	if b3 != 0 {
		goto aQ
	}
aR:
	b8 = b6 << 1 & (I << 29) >> 31 & 2147483647
	b9 = *(*int32)(unsafe.Add(a, uint32(g)+12))
	aB = *(*int32)(unsafe.Add(a, uint32(g)+16))
	*(*int32)(unsafe.Add(a, uint32(b9))) = aB
	if aB == b5+124 {
		aC = b8
		aD = J
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(aB-4))) = b9
	aC = b8
	aD = J
	goto g
aQ:
	*(*int32)(unsafe.Add(a, uint32(J)+80)) = g + 16
	goto aR
aO:
	*(*int32)(unsafe.Add(a, uint32(aD)+80)) = 0
	goto aP
aD:
	ds = *(*int32)(unsafe.Add(a, uint32(b)+1120))
	if ds != 0 {
		goto aS
	}
aT:
	cd = 0
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = cd
	if A == cd {
		goto l
	}
	L = ag
	ce = A
	N = ah
	cf = ai
aU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = L
	*(*int32)(unsafe.Add(a, uint32(b))) = ce
	m.StepsLeft = c - 1
	dy = Fn3445(m, l0, b)
	a = m.M
	c = m.StepsLeft
	if cf == 0 {
		goto aV
	}
	aN = N + 1
	ci = aN & 255
	if 44 < uint32(ci) {
		goto l
	}
	bo = base.I64_extend_i32_u(aN) & 255
	aO = l1 + 572 + ci<<2
	aP = aN
aW:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if int64(uint64(X)>>(uint(bo)%64))&1 == 0 {
		goto m
	}
	cj = *(*int32)(unsafe.Add(a, uint32(aO)))
	if cj == 0 {
		goto m
	}
	p = *(*int32)(unsafe.Add(a, uint32(cj)+8))
	if p == 0 {
		goto m
	}
	aQ = 255
	ck = p
aX:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	u = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	cl = base.B2i32(u == p)
	if u == p {
		aR = u
		Q = p
		aS = aP
		aT = cl
		goto H
	}
	if aQ != 0 {
		aQ = aQ - 1
		ck = u
		goto aX
	}
	aR = u
	Q = p
	aS = aP
	aT = cl
H:
	if Q != 0 {
		L = aR
		ce = Q
		N = aS
		cf = aT
		goto aU
	}
l:
	dD = *(*int32)(unsafe.Add(a, uint32(b)+1132))
	m.StepsLeft = c - 1
	cn = Fn1044(m, dD)
	a = m.M
	c = m.StepsLeft
	if cn == 0 {
		goto aY
	}
	eO = m.G1
	*(*int32)(unsafe.Add(a, uint32(eO+40))) = cn
	goto aj
aS:
	ca = 0
	aJ = ca
	cb = ca
aZ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dt = *(*int32)(unsafe.Add(a, uint32(b)+1116))
	du = *(*int32)(unsafe.Add(a, uint32(dt+aJ)))
	dv = *(*int32)(unsafe.Add(a, _consts[41]))
	dw = *(*int32)(unsafe.Add(a, uint32(dv)+324))
	m.StepsLeft = c - 1
	m.T0[dw].(func(*base.Module, int32))(m, du)
	a = m.M
	c = m.StepsLeft
	cc = cb + 1
	dx = *(*int32)(unsafe.Add(a, uint32(b)+1120))
	if uint32(cc) < uint32(dx) {
		aJ = aJ + 4
		cb = cc
		goto aZ
	}
	goto aT
I:
	aR = O
	Q = L
	aS = N
	aT = dA
	goto H
a0:
	dB = m.G0
	P = dB - 16
	m.G0 = P
	*(*int32)(unsafe.Add(a, uint32(P)+4)) = 45
	*(*int32)(unsafe.Add(a, uint32(P))) = aK
	m.StepsLeft = c - 1
	dC = Fn10873(m, 8584077, P)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = dC
	base.Wasm_trap_unreachable()
	for {
	}
aV:
	aK = N & 255
	if 45 <= uint32(aK) {
		goto a0
	}
	cg = *(*int32)(unsafe.Add(a, uint32(l1+572+aK<<2)))
	if cg != 0 {
		goto a1
	}
	aL = 0
a2:
	ch = L
	aM = 255
a3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	O = *(*int32)(unsafe.Add(a, uint32(ch)+8))
	dA = base.B2i32(O == aL)
	if O == aL {
		goto I
	}
	if aM != 0 {
		ch = O
		aM = aM - 1
		goto a3
	}
	goto I
a1:
	dz = *(*int32)(unsafe.Add(a, uint32(cg)+8))
	aL = dz
	goto a2
m:
	c4 = bo + 1
	cm = base.I32_wrap_i64(c4)
	if cm&255 != 45 {
		bo = c4
		aO = aO + 4
		aP = cm
		goto aW
	}
	goto l
a4:
	eP = m.G1
	*(*int32)(unsafe.Add(a, uint32(eP+40))) = bi
	goto F
b:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
aY:
	dE = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if dE != 0 {
		goto a6
	}
a7:
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1104)))
	if d0 == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = 25399900
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+1080)))
	if 3 <= uint32(d1) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = 25400100
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+988)))
	if d2 != 0 {
		goto n
	}
	aV = *(*int32)(unsafe.Add(a, uint32(b)+980))
	aW = b + 980
	if aV == aW {
		goto n
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(b)+984))
	*(*int32)(unsafe.Add(a, uint32(d3))) = aV
	d4 = *(*int32)(unsafe.Add(a, uint32(b)+984))
	*(*int32)(unsafe.Add(a, uint32(aV)+4)) = d4
	*(*int32)(unsafe.Add(a, uint32(b)+984)) = aW
	*(*int32)(unsafe.Add(a, uint32(b)+980)) = aW
n:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+968)))
	if d5 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = 25399900
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+944)))
	if 2 < uint32(d6) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+840)) = 25400100
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+852)))
	if d7 != 0 {
		goto o
	}
	aX = *(*int32)(unsafe.Add(a, uint32(b)+844))
	aY = b + 844
	if aX == aY {
		goto o
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(b)+848))
	*(*int32)(unsafe.Add(a, uint32(d8))) = aX
	d9 = *(*int32)(unsafe.Add(a, uint32(b)+848))
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = d9
	*(*int32)(unsafe.Add(a, uint32(b)+848)) = aY
	*(*int32)(unsafe.Add(a, uint32(b)+844)) = aY
o:
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(b)+832)))
	if ea == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = 25399900
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+808)))
	if 2 < uint32(eb) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = 25400100
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(b)+716)))
	if ec != 0 {
		goto p
	}
	aZ = *(*int32)(unsafe.Add(a, uint32(b)+708))
	a0 = b + 708
	if aZ == a0 {
		goto p
	}
	ed = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(ed))) = aZ
	ee = *(*int32)(unsafe.Add(a, uint32(b)+712))
	*(*int32)(unsafe.Add(a, uint32(aZ)+4)) = ee
	*(*int32)(unsafe.Add(a, uint32(b)+712)) = a0
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = a0
p:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(b)+696)))
	if ef == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = 25399900
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(b)+672)))
	if 2 < uint32(eg) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+568)) = 25400100
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+580)))
	if eh != 0 {
		goto q
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(b)+572))
	a2 = b + 572
	if a1 == a2 {
		goto q
	}
	ei = *(*int32)(unsafe.Add(a, uint32(b)+576))
	*(*int32)(unsafe.Add(a, uint32(ei))) = a1
	ej = *(*int32)(unsafe.Add(a, uint32(b)+576))
	*(*int32)(unsafe.Add(a, uint32(a1)+4)) = ej
	*(*int32)(unsafe.Add(a, uint32(b)+576)) = a2
	*(*int32)(unsafe.Add(a, uint32(b)+572)) = a2
q:
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(b)+560)))
	if ek == 0 {
		goto r
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 25399900
	el = int32(*(*uint8)(unsafe.Add(a, uint32(b)+536)))
	if 2 < uint32(el) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = 25400100
	em = int32(*(*uint8)(unsafe.Add(a, uint32(b)+444)))
	if em != 0 {
		goto r
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(b)+436))
	a4 = b + 436
	if a3 == a4 {
		goto r
	}
	en = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(en))) = a3
	eo = *(*int32)(unsafe.Add(a, uint32(b)+440))
	*(*int32)(unsafe.Add(a, uint32(a3)+4)) = eo
	*(*int32)(unsafe.Add(a, uint32(b)+440)) = a4
	*(*int32)(unsafe.Add(a, uint32(b)+436)) = a4
r:
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(b)+424)))
	if ep == 0 {
		goto s
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 25399900
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+400)))
	if 2 < uint32(eq) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+296)) = 25400100
	er = int32(*(*uint8)(unsafe.Add(a, uint32(b)+308)))
	if er != 0 {
		goto s
	}
	a5 = *(*int32)(unsafe.Add(a, uint32(b)+300))
	a6 = b + 300
	if a5 == a6 {
		goto s
	}
	es = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(es))) = a5
	et = *(*int32)(unsafe.Add(a, uint32(b)+304))
	*(*int32)(unsafe.Add(a, uint32(a5)+4)) = et
	*(*int32)(unsafe.Add(a, uint32(b)+304)) = a6
	*(*int32)(unsafe.Add(a, uint32(b)+300)) = a6
s:
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+288)))
	if eu == 0 {
		goto t
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25399900
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(b)+264)))
	if 2 < uint32(ev) {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = 25400100
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(b)+172)))
	if ew != 0 {
		goto t
	}
	a7 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	a8 = b + 164
	if a7 == a8 {
		goto t
	}
	ex = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(ex))) = a7
	ey = *(*int32)(unsafe.Add(a, uint32(b)+168))
	*(*int32)(unsafe.Add(a, uint32(a7)+4)) = ey
	*(*int32)(unsafe.Add(a, uint32(b)+168)) = a8
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = a8
t:
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(b)+152)))
	if ez == 0 {
		goto u
	}
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = 25399900
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+128)))
	if 2 < uint32(eA) {
		goto b
	}
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+36)))
	if eB != 0 {
		goto u
	}
	a9 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if a9 == b+28 {
		goto u
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(eC))) = a9
	eD = *(*int32)(unsafe.Add(a, uint32(b)+32))
	*(*int32)(unsafe.Add(a, uint32(a9)+4)) = eD
u:
	h = *(*int32)(unsafe.Add(a, uint32(b)+1132))
	ba = 0
	S = *(*int32)(unsafe.Add(a, uint32(h)))
	cx = S & 128
	eE = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cy = S & 15
	if cy == ba {
		bc = ba
		bd = ba
		goto v
	}
	cz = m.G1
	T = cz + 52
	eF = *(*int32)(unsafe.Add(a, uint32(T)+20))
	cA = *(*int32)(unsafe.Add(a, uint32(h)+4))
	if eF != cA&1073741823 {
		bh = 63
		goto w
	}
	if S&3 != 1 {
		goto J
	}
	cB = *(*int32)(unsafe.Add(a, uint32(h)+20))
	if cB == 0 {
		goto J
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = cB - 1
	bi = 0
a8:
	if bi != 0 {
		goto a4
	}
	eI = *(*int32)(unsafe.Add(a, uint32(b)+1120))
	if eI != 0 {
		goto a9
	}
ba:
	*(*int32)(unsafe.Add(a, uint32(b)+1120)) = 0
	cH = *(*int32)(unsafe.Add(a, uint32(b)+1116))
	if bJ != cH {
		goto bb
	}
bc:
	m.G0 = b + 1168
	m.StepsLeft = c
	return
a6:
	R = b + 152
	co = 0
bd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(R))))
	if dF == 0 {
		goto a5
	}
	f = *(*int32)(unsafe.Add(a, uint32(b)+8))
	dG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	dH = m.G0
	k = dH - 32
	m.G0 = k
	v = f + 144
	aU = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if aU == 0 {
		goto K
	}
	dI = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(dI+aU-1))))
	if dJ != 0 {
		goto K
	}
	cp = aU
be:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	dK = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	dL = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	dM = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	cq = 1
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(dM+cp-cq))))
	*(*uint8)(unsafe.Add(a, uint32(dK+dL))) = uint8(cr)
	dN = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = dN + cq
	m.StepsLeft = c - 1
	Fn3729(m, v, cr)
	a = m.M
	c = m.StepsLeft
	cs = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if cs != 0 {
		cp = cs
		goto be
	}
	dO = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	dP = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	dQ = 128
	*(*uint8)(unsafe.Add(a, uint32(dO+dP))) = uint8(dQ)
	dR = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	*(*int32)(unsafe.Add(a, uint32(f)+2404)) = dR + 1
K:
	m.StepsLeft = c - 1
	dS = Fn3718(m, v, 19)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn3730(m, v, dS)
	a = m.M
	c = m.StepsLeft
	Y = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = Y
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = Y
	*(*int64)(unsafe.Add(a, uint32(k))) = Y
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = Y
	m.StepsLeft = c - 1
	dT = Fn3478(m, R-128, dG, k)
	a = m.M
	c = m.StepsLeft
	ct = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if ct != 0 {
		goto bf
	}
	cu = 127
bg:
	m.StepsLeft = c - 1
	Fn3729(m, v, cu&255)
	a = m.M
	c = m.StepsLeft
	dW = *(*int32)(unsafe.Add(a, uint32(f)+2388))
	if dW != 0 {
		goto x
	}
	cv = *(*int32)(unsafe.Add(a, uint32(f)+2404))
	if cv == 0 {
		goto x
	}
	dX = *(*int32)(unsafe.Add(a, uint32(f)+2400))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(dX+cv-1))))
	if dY != 128 {
		goto x
	}
	m.StepsLeft = c - 1
	Fn3731(m, v)
	a = m.M
	c = m.StepsLeft
x:
	m.G0 = k + 32
	cw = co + 1
	dZ = *(*int32)(unsafe.Add(a, uint32(b)+20))
	if uint32(cw) < uint32(dZ) {
		R = R + 136
		co = cw
		goto bd
	}
	goto a7
bf:
	dU = *(*int32)(unsafe.Add(a, uint32(f)+2384))
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(dU+ct-1))))
	cu = dV
	goto bg
w:
	bi = bh
	goto a8
v:
	be = h + 4
bh:
	Z++
	if Z&16383 == 0 {
		base.SpinRelax()
	}
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	bf = *(*int32)(unsafe.Add(a, uint32(be)))
	eG = int32(base.AtomicRmwCmpxchgU32((*uint32)(unsafe.Add(a, uint32(be))), base.Ui32(bf), base.Ui32(bc)))
	if bf != eG {
		goto bh
	}
	bg = 0
	if base.B2i32(cy == bg)|base.B2i32(cx == bg) == bg {
		goto bi
	}
bj:
	U = 0
	if base.B2i32(eE == U)&base.B2i32(U <= bf) != 0 {
		bh = U
		goto w
	}
	eH = base.AtomicNotify(m, be, int32(0), int32(1))
	bh = U
	goto w
J:
	if cx != 0 {
		goto bk
	}
bl:
	cC = cA << 1 & (S << 29) >> 31 & 2147483647
	cD = *(*int32)(unsafe.Add(a, uint32(h)+12))
	bb = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(cD))) = bb
	if bb == cz+124 {
		bc = cC
		bd = T
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(bb-4))) = cD
	bc = cC
	bd = T
	goto v
bk:
	*(*int32)(unsafe.Add(a, uint32(T)+80)) = h + 16
	goto bl
bi:
	*(*int32)(unsafe.Add(a, uint32(bd)+80)) = 0
	goto bj
a9:
	cE = 0
	bj = cE
	cF = cE
bm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	eJ = *(*int32)(unsafe.Add(a, uint32(b)+1116))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ+bj)))
	eL = *(*int32)(unsafe.Add(a, _consts[41]))
	eM = *(*int32)(unsafe.Add(a, uint32(eL)+324))
	m.StepsLeft = c - 1
	m.T0[eM].(func(*base.Module, int32))(m, eK)
	a = m.M
	c = m.StepsLeft
	cG = cF + 1
	eN = *(*int32)(unsafe.Add(a, uint32(b)+1120))
	if uint32(cG) < uint32(eN) {
		bj = bj + 4
		cF = cG
		goto bm
	}
	goto ba
bb:
	m.StepsLeft = c - 1
	Fn1062(m, cH)
	a = m.M
	c = m.StepsLeft
	goto bc
ak:
	cK = 0
	goto al
an:
	m.StepsLeft = c - 1
	Fn1028(m, 25925896)
	a = m.M
	c = m.StepsLeft
	goto ao
at:
	cO = 0
	goto au
aw:
	m.StepsLeft = c - 1
	Fn1028(m, 25925896)
	a = m.M
	c = m.StepsLeft
	goto ax
}
func Fn3453(m *base.Module, l0 int32, l1 int32, l2 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var X, g, Y, h, w, Z, i, d, j, x, n, aa, ab, ac, ad, ae int32
	var af, ag, ah, ai, y, o, z, e, aj, ak, c, al, f, A, p, B int32
	var k, C, D, E, F, q, G, H, I, am, J, K, L, N, O, r int32
	var s, t, P, an, Q, R, S, u, v, T, ao, ap, U, V, aq, ar int32
	var l, as, W, at, au int32
	_, _ = as, au
	X = m.G0
	g = X - 16
	m.G0 = g
	if l2 != 0 {
		goto d
	}
e:
	if l1 != 0 {
		goto f
	}
g:
	m.G0 = g + 16
	m.StepsLeft = b
	return
d:
	Y = m.G1
	h = l1
	w = l2
h:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Z = *(*int32)(unsafe.Add(a, uint32(h)))
	if uint32(Z) < 2 {
		goto a
	}
	i = h + l2<<2
	d = *(*int32)(unsafe.Add(a, uint32(i)))
	if d == 0 {
		goto a
	}
	j = d & -1048576
	x = *(*int32)(unsafe.Add(a, uint32(j)))
	if x == 0 {
		goto i
	}
	e = x
j:
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = i
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(e)+273)))
	if aj != 1 {
		goto a
	}
	ak = *(*int32)(unsafe.Add(a, uint32(e)+156))
	if ak == i {
		goto k
	}
	c = e + 128
	al = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al == 0 {
		goto a
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+8))
	A = -2
	p = *(*int32)(unsafe.Add(a, uint32(g+12)))
	B = p * -480352335
	if uint32(B) <= 1 {
		goto l
	}
	k = B & A
m:
	C = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	D = int32(uint32(k) >> (uint(C) % 32))
	E = D << 2
	F = f + E
	q = *(*int32)(unsafe.Add(a, uint32(F)))
	if q == 0 {
		goto a
	}
	G = 32 - C
	if f != 0 {
		goto n
	}
	H = 0
o:
	I = f + H<<2
	if k == q&-2 {
		goto p
	}
q:
	J = -1
	K = int32(int64(J<<(uint(G)%32)) ^ int64(J))
	L = K & (D + 1)
	N = f + L<<2
	O = *(*int32)(unsafe.Add(a, uint32(N)))
	if O == 0 {
		goto a
	}
	r = 2
	s = O
	t = L
	P = N
r:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if k == s&-2 {
		goto s
	}
t:
	Q = (r + t) & K
	R = f + Q<<2
	S = *(*int32)(unsafe.Add(a, uint32(R)))
	if S != 0 {
		r = r + 1
		s = S
		t = Q
		P = R
		goto r
	}
a:
	W = w - 1
	if W != 0 {
		h = h + 4
		w = W
		goto h
	}
	goto e
i:
	n = *(*int32)(unsafe.Add(a, uint32(j)+32))
	aa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(n)+8))))
	if aa == 0 {
		goto a
	}
	ab = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(j+int32(uint32(d)>>6)&16380-192)))))
	if int32(uint32(ab)>>(uint(int32(uint32(d)>>3))%32))&1 != 0 {
		o = d
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(n)+16)))
	if ac == 1 {
		goto u
	}
v:
	ag = *(*int32)(unsafe.Add(a, uint32(n)+4))
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(d&-4096)+4)))
	ai = *(*int32)(unsafe.Add(a, uint32(ah<<2)+uint32(_consts[29])))
	m.StepsLeft = b - 1
	Fn3508(m, ag, d, ai)
	a = m.M
	b = m.StepsLeft
	y = *(*int32)(unsafe.Add(a, uint32(i)))
	if y == 0 {
		goto a
	}
	o = y
b:
	z = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if z == 0 {
		goto a
	}
	e = z
	goto j
u:
	ad = *(*int32)(unsafe.Add(a, uint32(j)+4))
	ae = *(*int32)(unsafe.Add(a, uint32(ad)+68))
	af = *(*int32)(unsafe.Add(a, uint32(Y+172)))
	if ae != af {
		o = d
		goto b
	}
	goto v
k:
	*(*int32)(unsafe.Add(a, uint32(e)+156)) = 0
	goto a
l:
	k = A
	goto m
n:
	H = int32(1) << (uint(G) % 32)
	goto o
c:
	if uint32(u) < 2 {
		goto a
	}
	if u&1 != 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
x:
	ap = *(*int32)(unsafe.Add(a, uint32(c)+12))
	U = 1
	V = ap - U
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = V
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ar = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if ar != 0 {
		goto y
	}
	l = 0
z:
	if base.B2i32(uint32(l) < 5)|base.B2i32(uint32(int32(uint32(l)>>2)) < uint32(V)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	as = Fn1135(m, c, int32(uint32(l)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
p:
	am = *(*int32)(unsafe.Add(a, uint32(E+I)))
	if am == p {
		u = q
		v = F
		goto c
	}
	goto q
s:
	an = *(*int32)(unsafe.Add(a, uint32(I+t<<2)))
	if an == p {
		u = s
		v = P
		goto c
	}
	goto t
w:
	T = 1
	*(*int32)(unsafe.Add(a, uint32(v))) = T
	ao = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = ao + T
	goto x
y:
	l = U << (uint(32-aq) % 32)
	goto z
f:
	at = *(*int32)(unsafe.Add(a, uint32(l0)))
	au = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(at)+48)), base.Ui32(l2<<3)))
	m.StepsLeft = b - 1
	Fn1062(m, l1)
	a = m.M
	b = m.StepsLeft
	goto g
}
func Fn3502(m *base.Module, l0 int32, l1 int32, l2 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var aJ, fg, q, fh, bA, bB, fi, fj, fk, fl, fm, Z, fn, bC, fo, fp int32
	var fq, fr, fs, u, bD, bE, ft, fu, bF, aa, fv, bG, bH, bI, bJ, fw int32
	var fx, bK, fy, aK, ab, bL, bM, bN, bO, bP, bQ, fz, fA, bR, bS, bT int32
	var fB, bU, aL, aM, bV, bW, fC, fD, fE, bX, fF, fG, bY, fH, aN, ac int32
	var bZ, b0, b1, b2, b3, fI, fJ, b4, fK, b5, aO, aP, b6, fL, b7, b8 int32
	var b9, ca, cb, fM, fN, cc, cd, fO, fP, i, ce, fQ, D, fR, fS, v int32
	var c, fT, E, cf, fU, fV, cg, fW, F, ch, fX, ci, fY, cj, ck, fZ int32
	var G, f0, aQ, f1, f2, w, f3, j, cl, f4, f5, f6, f7, f8, cm, H int32
	var f9, aR, ga, ad, gb, gc, cn, gd, co, ge, gf, r, gg, I, gh, cp int32
	var gi, cq, cr, cs, gj, ct, cu, cv, cw, gk, cx, gl, gm, gn, f, cy int32
	var aS, aT, gp, aU, gq, cz, gr, gs, gt, gu, gv, J, gw, aV, gx, ae int32
	var gy, gz, gA, cA, cB, cC, gB, gC, gD, gE, af, x, cD, cE, gF, gG int32
	var cF, ag, gH, cG, cH, cI, cJ, gI, gJ, cK, gK, aW, ah, cL, cM, cN int32
	var cO, cP, cQ, gL, gM, cR, cS, cT, gN, cU, aX, aY, cV, cW, gO, gP int32
	var gQ, cX, gR, gS, cY, gT, aZ, ai, cZ, c0, c1, c2, c3, gU, gV, c4 int32
	var gW, c5, a0, a1, c6, gX, c7, c8, c9, da, db, gY, gZ, dc, dd, g0 int32
	var g1, k, de, g2, K, g3, g4, y, d, g5, L, df, g6, g7, dg, g8 int32
	var N, dh, g9, di, ha, dj, dk, hb, O, hc, a2, hd, he, z, hf, l int32
	var dl, hg, hh, hi, hj, hk, dm, P, hl, a3, hm, aj, hn, ho, dn, hp int32
	var do, hq, hr, s, hs, Q, ht, dp, hu, dq, dr, ds, hv, dt, du, dv int32
	var dw, hw, dx, hx, hy, hz, g, dy, a4, a5, hA, a6, hB, dz, hC, hD int32
	var hE, hF, hG, R, hH, a7, hI, ak, hJ, hK, hL, dA, dB, dC, hM, hN int32
	var hO, hP, al, A, dD, dE, hQ, hR, dF, am, hS, dG, dH, dI, dJ, hT int32
	var hU, dK, hV, an, a8, dL, dM, dN, dO, dP, dQ, hW, hX, dR, dS, dT int32
	var hY, dU, a9, ba, dV, dW, hZ, h0, dX, h1, ao, bb, dY, dZ, d0, d1 int32
	var d2, h2, h3, d3, h4, d4, bc, bd, d5, h5, d6, d7, d8, d9, ea, h6 int32
	var h7, eb, ec, h8, h9, n, ed, ia, S, ib, ic, B, e, id, T, ee int32
	var ie, ig, ef, ih, U, eg, ii, eh, ij, ei, ej, ik, V, il, be, im int32
	var in, C, io, o, ek, ip, iq, ir, is, it, el, W, iu, bf, iv, ap int32
	var iw, ix, em, iy, en, iz, iA, t, iB, X, iC, eo, iD, ep, eq, er int32
	var iE, es, et, eu, ev, iF, ew, iG, iH, iI, h, ex, bg, bh, iJ, bi int32
	var iK, ey, iL, iM, iN, iO, iP, Y, iQ, bj, iR, aq, iS, iT, iU, ez int32
	var eA, eB, iV, iW, iX, iY, ar, p, bk, iZ, as, i0, eC, i1, at, i2 int32
	var i3, eD, eE, eF, i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf int64
	var bl, eG, au, jg, jh, eH, bm, av, ji, bn, eI, aw, eJ, eK, bo, jj int64
	var jk, eL, jl, eM, jm, jn, eN, ax, eO, eP, eQ, jo, jp, jq, jr, bp int64
	var eR, ay, js, jt, ju, jv, jw, jx, jy, jz, bq, eS, az, jA, jB, eT int64
	var br, aA, jC, bs, eU, aB, eV, eW, bt, jD, jE, eX, jF, eY, jG, jH int64
	var eZ, aC, e0, e1, e2, jI, jJ, jK, jL, bu, e3, aD, jM, jN, jO, jP int64
	var jQ, jR, jS, jT, bv, e4, aE, jU, jV, e5, bw, aF, jW, bx, e6, aG int64
	var e7, e8, by, jX, jY, e9, jZ, fa, j0, j1, fb, aH, fc, fd, fe, j2 int64
	var j3, j4, j5, bz, ff, aI int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = f4, f8, gh, gq, gr, gv, hg, hk, ht, hB, hC, hG, ip, it, iC, iK
	_, _ = iL, iP
	aJ = 0
	fg = m.G0
	q = fg - 16
	m.G0 = q
	i3 = *(*int64)(unsafe.Add(a, uint32(l1)))
	if 0 < i3 {
		goto C
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+43)))
	if fh&1 != 0 {
		goto C
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if bA == 1 {
		p = aJ
		goto b
	}
	bB = *(*int32)(unsafe.Add(a, uint32(l1)+8))
	if bB == 0 {
		goto D
	}
	fi = 0
	fj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bB)))))
	if fj == fi {
		goto D
	}
	fk = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+40)) = uint8(fk)
D:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+40)))
	if fl != 0 {
		p = aJ
		goto b
	}
	if bA == 0 {
		goto aj
	}
ak:
	*(*int64)(unsafe.Add(a, uint32(l1))) = 1000
C:
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	switch fq {
	case 0:
		goto al
	case 1:
		goto am
	case 2:
		goto an
	case 3:
		goto ao
	case 4:
		goto ap
	default:
	}
c:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
j:
	eC = 0
	i1 = m.G0
	at = i1 - 16
	m.G0 = at
	*(*int32)(unsafe.Add(a, uint32(at)+4)) = eC
	*(*int32)(unsafe.Add(a, uint32(at))) = eC
	m.StepsLeft = b - 1
	i2 = Fn10873(m, 8584077, at)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = i2
	base.Wasm_trap_unreachable()
	for {
	}
k:
	iZ = m.G0
	as = iZ - 16
	m.G0 = as
	*(*int32)(unsafe.Add(a, uint32(as)+4)) = 127
	*(*int32)(unsafe.Add(a, uint32(as))) = bk
	m.StepsLeft = b - 1
	i0 = Fn10873(m, 8584077, as)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = i0
	base.Wasm_trap_unreachable()
	for {
	}
a:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8598627
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622400
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.G0 = q + 16
	m.StepsLeft = b
	return p
aj:
	fm = m.G0
	Z = fm - 16
	m.G0 = Z
	fn = *(*int32)(unsafe.Add(a, _consts[42]))
	m.StepsLeft = b - 1
	bC = Fn918(m, fn, 1, Z+8)
	a = m.M
	b = m.StepsLeft
	if bC != 0 {
		goto ar
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = 0
	eD = *(*int64)(unsafe.Add(a, uint32(Z)+8))
	eE = 1000000000
	eF = base.I64_div_u_s(eD, eE)
	*(*int64)(unsafe.Add(a, uint32(q))) = eF
	i4 = eD - eF*eE
	*(*uint32)(unsafe.Add(a, uint32(q)+8)) = uint32(i4)
as:
	m.G0 = Z + 16
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l1)+32)))
	if fp != 0 {
		goto aq
	}
	i5 = *(*int64)(unsafe.Add(a, uint32(l1)+24))
	i6 = int64(*(*int32)(unsafe.Add(a, uint32(q)+8)))
	i7 = *(*int64)(unsafe.Add(a, uint32(q)))
	if uint64(i5) <= uint64(i6+i7*1000000000) {
		p = aJ
		goto b
	}
	goto ak
ar:
	fo = m.G1
	*(*int32)(unsafe.Add(a, uint32(fo+40))) = bC
	goto as
ap:
	A = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dD == 2 {
		goto at
	}
	dE = 52
au:
	hQ = *(*int32)(unsafe.Add(a, uint32(l0+dE)+12))
	if hQ == 0 {
		goto av
	}
aw:
	dF = 0
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if am == 2 {
		goto E
	}
	hS = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(hS)
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	dH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	dI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if dH|dI != 0 {
		goto ax
	}
	if dG&1 == 0 {
		goto E
	}
	dJ = dF
ay:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = dH
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = dI
	jM = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	jN = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = jN
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = jM
	hT = dJ & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(hT)
E:
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if uint32(hU) < 5 {
		goto az
	}
	goto c
ao:
	x = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if cD == 2 {
		goto aA
	}
	cE = 52
aB:
	gF = *(*int32)(unsafe.Add(a, uint32(l0+cE)+12))
	if gF == 0 {
		goto aC
	}
aD:
	cF = 0
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ag == 2 {
		goto F
	}
	gH = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(gH)
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if cH|cI != 0 {
		goto aE
	}
	if cG&1 == 0 {
		goto F
	}
	cJ = cF
aF:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cH
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = cI
	js = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	jt = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = jt
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = js
	gI = cJ & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(gI)
F:
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if uint32(gJ) < 5 {
		goto aG
	}
	goto c
an:
	u = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if bD == 2 {
		goto aH
	}
	bE = 52
aI:
	ft = *(*int32)(unsafe.Add(a, uint32(l0+bE)+12))
	if ft == 0 {
		goto aJ
	}
aK:
	bF = 0
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if aa == 2 {
		goto G
	}
	fv = 2
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(fv)
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	bH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	bI = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if bH|bI != 0 {
		goto aL
	}
	if bG&1 == 0 {
		goto G
	}
	bJ = bF
aM:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = bH
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = bI
	i8 = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	i9 = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = i9
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = i8
	fw = bJ & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(fw)
G:
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if uint32(fx) < 5 {
		goto aN
	}
	goto c
am:
	m.StepsLeft = b - 1
	fs = Fn3503(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	p = fs
	goto b
al:
	m.StepsLeft = b - 1
	fr = Fn3503(m, l0, l1, l2)
	a = m.M
	b = m.StepsLeft
	p = fr
	goto b
d:
	p = af
	goto b
H:
	if cc == 1 {
		goto aO
	}
	cd = 52
aP:
	fO = *(*int32)(unsafe.Add(a, uint32(l0+cd)+12))
	if fO == 0 {
		goto aQ
	}
aR:
	if l2 != 0 {
		goto aS
	}
	m.StepsLeft = b - 1
	fS = Fn3603(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if fS != 0 {
		goto l
	}
	af = 0
	goto d
aH:
	bE = 36
	goto aI
aJ:
	fu = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[43])))
	if fu == 0 {
		cc = bD
		goto H
	}
	goto aK
aT:
	if base.B2i32(bW == 0) == 0 {
		af = bF
		goto d
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cc = fN
	goto H
aL:
	bJ = bG ^ 1
	goto aM
aN:
	bK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bK != 0 {
		goto aU
	}
m:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bW != 0 {
		goto aV
	}
	fD = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if fE == 2 {
		goto aW
	}
	bX = 3544
aX:
	m.StepsLeft = b - 1
	Fn3553(m, l0, fD+bX+832)
	a = m.M
	b = m.StepsLeft
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if fF != 0 {
		goto m
	}
aY:
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if 5 <= uint32(fG) {
		goto c
	}
	bY = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if bY != 0 {
		goto aZ
	}
a0:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if fL == aa {
		goto n
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aa)
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	b8 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	b9 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if b8|b9 != 0 {
		goto a1
	}
	if aa != 2 {
		goto n
	}
	ca = 0
	if b7&1 == ca {
		goto n
	}
	cb = ca
a2:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = b8
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = b9
	ja = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	jb = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = jb
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ja
	fM = cb & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(fM)
n:
	goto aT
aU:
	fy = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aK = bK
	ab = fy
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bL = aK << 2
	bM = ab + bL
	bN = *(*int32)(unsafe.Add(a, uint32(bM-4)))
	if bN&7 != 0 {
		aL = ab
		aM = -1
		goto I
	}
	bO = bM - 8
	bP = *(*int32)(unsafe.Add(a, uint32(bO)))
	if bP&3 != 1 {
		aL = ab
		aM = -2
		goto I
	}
	bQ = int32(uint32(bP) >> 2)
	fz = *(*int32)(unsafe.Add(a, uint32(bN)+12))
	fA = *(*int32)(unsafe.Add(a, uint32(fz-16)))
	bR = bQ - int32(uint32(fA)>>21)
	if uint32(bR) <= uint32(bQ) {
		goto a4
	}
	bS = 0
a5:
	*(*int32)(unsafe.Add(a, uint32(bO))) = bS<<2 | 1
	bT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(bT+bL-4))))
	if fB&7 != 0 {
		goto a6
	}
	bU = -2
a7:
	aL = bT
	aM = bU
I:
	bV = aM + aK
	if bV != 0 {
		aK = bV
		ab = aL
		goto a3
	}
	goto m
a4:
	bS = bR
	goto a5
a6:
	bU = -1
	goto a7
aV:
	m.StepsLeft = b - 1
	fC = Fn3563(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if fC != 0 {
		goto m
	}
	goto aY
aW:
	bX = 3540
	goto aX
aZ:
	fH = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aN = bY
	ac = fH
a8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = aN << 2
	b0 = ac + bZ
	b1 = *(*int32)(unsafe.Add(a, uint32(b0-4)))
	if b1&7 != 0 {
		aO = ac
		aP = -1
		goto J
	}
	b2 = b0 - 8
	b3 = *(*int32)(unsafe.Add(a, uint32(b2)))
	if b3&3 != 1 {
		aO = ac
		aP = -2
		goto J
	}
	fI = *(*int32)(unsafe.Add(a, uint32(b1)+12))
	fJ = *(*int32)(unsafe.Add(a, uint32(fI-16)))
	*(*int32)(unsafe.Add(a, uint32(b2))) = int32(uint32(fJ)>>19)&8188 + b3
	b4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(b4+bZ-4))))
	if fK&7 != 0 {
		goto a9
	}
	b5 = -2
ba:
	aO = b4
	aP = b5
J:
	b6 = aP + aN
	if b6 != 0 {
		aN = b6
		ac = aO
		goto a8
	}
	goto a0
a9:
	b5 = -1
	goto ba
a1:
	cb = b7 ^ 1
	goto a2
l:
	gB = *(*int32)(unsafe.Add(a, uint32(u)+3444))
	if gB != 0 {
		goto bb
	}
	goto j
aO:
	cd = 36
	goto aP
aQ:
	fP = *(*int32)(unsafe.Add(a, uint32(u)+uint32(_consts[44])))
	if fP == 0 {
		goto l
	}
	goto aR
K:
	c = i + 976
	fT = m.G0
	E = fT - 16
	m.G0 = E
	switch v - 66 {
	case 0:
		goto bc
	case 1:
		w = 128
		goto o
	default:
	}
	cf = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cf != 0 {
		goto bd
	}
	cg = 127
be:
	if 66 <= uint32(v) {
		goto bf
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(v<<3)+uint32(_consts[45]))))
	F = fW
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(F) {
		goto bh
	}
	ch = F << 4
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[46]))))
	if fX == cg {
		w = F
		goto o
	}
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(ch)+uint32(_consts[47]))))
	if ci != 127 {
		F = ci
		goto bg
	}
	m.StepsLeft = b - 1
	fY = Fn3719(m, v)
	a = m.M
	b = m.StepsLeft
	cj = 66
	ck = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if ck == 0 {
		aQ = cj
		goto L
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	G = int32(*(*uint8)(unsafe.Add(a, uint32(fZ+ck-1))))
	if base.B2i32(G == 0)|base.B2i32(G == 127) != 0 {
		aQ = cj
		goto L
	}
	if 127 <= uint32(G) {
		goto bi
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(G<<4)+uint32(_consts[48]))))
	aQ = f0
L:
	m.StepsLeft = b - 1
	f1 = Fn3719(m, aQ)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = f1
	*(*int32)(unsafe.Add(a, uint32(E))) = fY
	m.StepsLeft = b - 1
	f2 = Fn10873(m, 8451942, E)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = f2
	base.Wasm_trap_unreachable()
	for {
	}
bj:
	v = 22
	goto K
aS:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ce = *(*int32)(unsafe.Add(a, uint32(i)+3220))
	if ce == 0 {
		goto a
	}
	fQ = *(*int32)(unsafe.Add(a, uint32(i)+3216))
	D = int32(*(*uint8)(unsafe.Add(a, uint32(fQ+ce-1))))
	if base.B2i32(D == 0)|base.B2i32(D == 127) != 0 {
		goto a
	}
	if 127 <= uint32(D) {
		bk = D
		goto k
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(D<<4)+uint32(_consts[48]))))
	switch fR - 23 {
	case 0:
		goto bj
	default:
		goto a
	case 7:
		v = 25
		goto K
	}
bk:
	f3 = m.G0
	j = f3 - 16
	m.G0 = j
	cl = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cl == 0 {
		goto bl
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(f6+cl-1))))
	m.StepsLeft = b - 1
	f8 = Fn914(m, 25349928, j)
	a = m.M
	b = m.StepsLeft
	je = int64(*(*int32)(unsafe.Add(a, uint32(j)+8)))
	jf = *(*int64)(unsafe.Add(a, uint32(j)))
	bl = je + jf*1000000000
	cm = 127
	H = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if f7 == cm {
		goto bm
	}
	if H == 0 {
		cn = cm
		goto M
	}
	f9 = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(f9+H-1))))
	if 127 <= uint32(aR) {
		cn = aR
		goto M
	}
	eG = *(*int64)(unsafe.Add(a, uint32(c - -64 + aR<<3)))
	if uint64(eG) <= uint64(bl) {
		goto bn
	}
	ga = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(ga)
	ad = H
	au = eG
p:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	*(*uint8)(unsafe.Add(a, uint32(gb+ad))) = uint8(w)
	gc = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = gc + 1
	if 127 <= uint32(w) {
		goto bo
	}
	*(*int64)(unsafe.Add(a, uint32(c+w<<3)+64)) = au
	m.G0 = j + 16
	m.StepsLeft = b - 1
	gd = Fn3603(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	co = *(*int32)(unsafe.Add(a, uint32(i)+3220))
	if co != 0 {
		goto bp
	}
	r = 127
bq:
	gg = m.G0
	I = gg - 16
	m.G0 = I
	m.StepsLeft = b - 1
	gh = Fn914(m, 25349928, I)
	a = m.M
	b = m.StepsLeft
	if uint32(r) < 127 {
		goto br
	}
	m.StepsLeft = b - 1
	Fn10874(m, r, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bh:
	m.StepsLeft = b - 1
	Fn10874(m, F, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bf:
	m.StepsLeft = b - 1
	Fn10874(m, v, 66)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
o:
	m.G0 = E + 16
	goto bk
bc:
	w = 127
	goto o
bd:
	fU = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(fU+cf-1))))
	cg = fV
	goto be
bi:
	m.StepsLeft = b - 1
	Fn10874(m, G, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bo:
	m.StepsLeft = b - 1
	Fn10874(m, w, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
M:
	m.StepsLeft = b - 1
	Fn10874(m, cn, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bl:
	m.StepsLeft = b - 1
	f4 = Fn914(m, 25349928, j)
	a = m.M
	b = m.StepsLeft
	jc = int64(*(*int32)(unsafe.Add(a, uint32(j)+8)))
	jd = *(*int64)(unsafe.Add(a, uint32(j)))
	f5 = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	ad = f5
	au = jc + jd*1000000000
	goto p
bm:
	ad = H
	au = bl
	goto p
bn:
	ad = H
	au = bl
	goto p
bp:
	ge = *(*int32)(unsafe.Add(a, uint32(i)+3216))
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(ge+co-1))))
	r = gf
	goto bq
bs:
	gk = *(*int32)(unsafe.Add(a, uint32(i)+3220))
	if gk != 0 {
		goto e
	}
	cx = *(*int32)(unsafe.Add(a, uint32(i)+3236))
	if cx == 0 {
		goto e
	}
	gl = *(*int32)(unsafe.Add(a, uint32(i)+3232))
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(gl+cx-1))))
	if gm != 128 {
		goto e
	}
	gn = m.G0
	f = gn - 16
	m.G0 = f
	cy = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if cy != 0 {
		goto bt
	}
	cB = 0
	m.StepsLeft = b - 1
	Fn10874(m, cB, cB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	cw = 0
	m.StepsLeft = b - 1
	Fn10874(m, cw, cw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bv:
	cv = 0
	m.StepsLeft = b - 1
	Fn10874(m, cv, cv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
br:
	jg = int64(*(*int32)(unsafe.Add(a, uint32(I)+8)))
	jh = *(*int64)(unsafe.Add(a, uint32(I)))
	eH = jg + jh*1000000000
	cp = c - -64 + r<<3
	bm = *(*int64)(unsafe.Add(a, uint32(cp)))
	if uint64(eH) < uint64(bm) {
		goto bw
	}
	av = eH
bx:
	if r != 0 {
		goto by
	}
	*(*int64)(unsafe.Add(a, uint32(c)+1088)) = av
	cr = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cr == 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = cr - 1
	ji = *(*int64)(unsafe.Add(a, uint32(c)+64))
	bn = ji
bz:
	eI = 9223372036854775807
	aw = av - bn
	if uint64(eI) <= uint64(aw) {
		goto bA
	}
	eJ = aw
bB:
	if 0 < aw {
		goto bC
	}
	eK = aw
bD:
	if uint64(bn) < uint64(av) {
		goto bE
	}
	bo = eK
bF:
	cs = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cs != 0 {
		goto bG
	}
bH:
	*(*int64)(unsafe.Add(a, uint32(cp))) = 0
	cu = c + r<<3
	jk = *(*int64)(unsafe.Add(a, uint32(cu)+1104))
	*(*int64)(unsafe.Add(a, uint32(cu)+1104)) = jk + bo
	m.G0 = I + 16
	goto bs
bw:
	gi = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(gi)
	av = bm
	goto bx
by:
	cq = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cq == 0 {
		goto bv
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = cq - 1
	bn = bm
	goto bz
bA:
	eJ = eI
	goto bB
bC:
	eK = int64(-9223372036854775807 - 1)
	goto bD
bE:
	bo = eJ
	goto bF
bG:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+48))
	ct = gj + cs*2176 + r<<3 - 2072
	jj = *(*int64)(unsafe.Add(a, uint32(ct)))
	*(*int64)(unsafe.Add(a, uint32(ct))) = jj + bo
	goto bH
e:
	if gd != 0 {
		goto l
	}
	af = 0
	goto d
N:
	m.StepsLeft = b - 1
	Fn10874(m, cC, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bt:
	aS = cy - 1
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = aS
	if aS == 0 {
		goto O
	}
	aT = aS
bI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gp = *(*int32)(unsafe.Add(a, uint32(c)+2256))
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(gp+aT-1))))
	if uint32((aU-127)&255) < 2 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(c)+2260)) = aT - 1
	if aU != 0 {
		goto bJ
	}
	eL = *(*int64)(unsafe.Add(a, uint32(c)+1088))
	m.StepsLeft = b - 1
	gq = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	jl = *(*int64)(unsafe.Add(a, uint32(c)+1096))
	eM = 9223372036854775807
	jm = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	jn = *(*int64)(unsafe.Add(a, uint32(f)))
	eN = jm + jn*1000000000
	ax = eN - eL
	if uint64(eM) <= uint64(ax) {
		goto bK
	}
	eO = ax
bL:
	if 0 < ax {
		goto bM
	}
	eP = ax
bN:
	if uint64(eL) < uint64(eN) {
		goto bO
	}
	eQ = eP
bP:
	*(*int64)(unsafe.Add(a, uint32(c)+1096)) = jl + eQ
	cz = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if cz == 0 {
		goto bQ
	}
	gt = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(gt+cz-1))))
	m.StepsLeft = b - 1
	gv = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	jq = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	jr = *(*int64)(unsafe.Add(a, uint32(f)))
	bp = jq + jr*1000000000
	J = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	if gu == 127 {
		goto bR
	}
	if J == 0 {
		goto bS
	}
	gw = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(gw+J-1))))
	if 127 <= uint32(aV) {
		cC = aV
		goto N
	}
	eR = *(*int64)(unsafe.Add(a, uint32(c - -64 + aV<<3)))
	if uint64(eR) <= uint64(bp) {
		goto bT
	}
	gx = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+2308)) = uint8(gx)
	ae = J
	ay = eR
q:
	gy = *(*int32)(unsafe.Add(a, uint32(c)+2240))
	gz = 0
	*(*uint8)(unsafe.Add(a, uint32(gy+ae))) = uint8(gz)
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = ay
	gA = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	*(*int32)(unsafe.Add(a, uint32(c)+2244)) = gA + 1
bU:
	cA = *(*int32)(unsafe.Add(a, uint32(c)+2260))
	if cA != 0 {
		aT = cA
		goto bI
	}
O:
	m.G0 = f + 16
	goto e
bJ:
	m.StepsLeft = b - 1
	Fn3730(m, c, aU)
	a = m.M
	b = m.StepsLeft
	goto bU
bK:
	eO = eM
	goto bL
bM:
	eP = int64(-9223372036854775807 - 1)
	goto bN
bO:
	eQ = eO
	goto bP
bQ:
	m.StepsLeft = b - 1
	gr = Fn914(m, 25349928, f)
	a = m.M
	b = m.StepsLeft
	jo = int64(*(*int32)(unsafe.Add(a, uint32(f)+8)))
	jp = *(*int64)(unsafe.Add(a, uint32(f)))
	gs = *(*int32)(unsafe.Add(a, uint32(c)+2244))
	ae = gs
	ay = jo + jp*1000000000
	goto q
bR:
	ae = J
	ay = bp
	goto q
bS:
	cC = 127
	goto N
bT:
	ae = J
	ay = bp
	goto q
bb:
	gC = *(*int32)(unsafe.Add(a, uint32(u)+3440))
	gD = *(*int32)(unsafe.Add(a, uint32(gC)))
	if l0 != gD {
		goto P
	}
	gE = *(*int32)(unsafe.Add(a, uint32(u)+3456))
	if gE == 0 {
		goto P
	}
	m.StepsLeft = b - 1
	Fn3565(m, u+832, l2)
	a = m.M
	b = m.StepsLeft
P:
	af = 1
	goto d
f:
	p = al
	goto b
Q:
	if dc == 1 {
		goto bV
	}
	dd = 52
bW:
	g0 = *(*int32)(unsafe.Add(a, uint32(l0+dd)+12))
	if g0 == 0 {
		goto bX
	}
bY:
	if l2 != 0 {
		goto bZ
	}
	m.StepsLeft = b - 1
	g4 = Fn3605(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if g4 != 0 {
		goto r
	}
	al = 0
	goto f
aA:
	cE = 36
	goto aB
aC:
	gG = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[43])))
	if gG == 0 {
		dc = cD
		goto Q
	}
	goto aD
b0:
	if base.B2i32(cW == 0) == 0 {
		al = cF
		goto f
	}
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	dc = gZ
	goto Q
aE:
	cJ = cG ^ 1
	goto aF
aG:
	cK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cK != 0 {
		goto b1
	}
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cW != 0 {
		goto b2
	}
	gP = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if gQ == 2 {
		goto b3
	}
	cX = 3544
b4:
	m.StepsLeft = b - 1
	Fn3553(m, l0, gP+cX+832)
	a = m.M
	b = m.StepsLeft
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if gR != 0 {
		goto s
	}
b5:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if 5 <= uint32(gS) {
		goto c
	}
	cY = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if cY != 0 {
		goto b6
	}
b7:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if gX == ag {
		goto t
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(ag)
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	c9 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if c8|c9 != 0 {
		goto b8
	}
	if ag != 2 {
		goto t
	}
	da = 0
	if c7&1 == da {
		goto t
	}
	db = da
b9:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = c8
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = c9
	ju = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	jv = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = jv
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = ju
	gY = db & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(gY)
t:
	goto b0
b1:
	gK = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aW = cK
	ah = gK
ca:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = aW << 2
	cM = ah + cL
	cN = *(*int32)(unsafe.Add(a, uint32(cM-4)))
	if cN&7 != 0 {
		aX = ah
		aY = -1
		goto R
	}
	cO = cM - 8
	cP = *(*int32)(unsafe.Add(a, uint32(cO)))
	if cP&3 != 1 {
		aX = ah
		aY = -2
		goto R
	}
	cQ = int32(uint32(cP) >> 2)
	gL = *(*int32)(unsafe.Add(a, uint32(cN)+12))
	gM = *(*int32)(unsafe.Add(a, uint32(gL-16)))
	cR = cQ - int32(uint32(gM)>>21)
	if uint32(cR) <= uint32(cQ) {
		goto cb
	}
	cS = 0
cc:
	*(*int32)(unsafe.Add(a, uint32(cO))) = cS<<2 | 1
	cT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(cT+cL-4))))
	if gN&7 != 0 {
		goto cd
	}
	cU = -2
ce:
	aX = cT
	aY = cU
R:
	cV = aY + aW
	if cV != 0 {
		aW = cV
		ah = aX
		goto ca
	}
	goto s
cb:
	cS = cR
	goto cc
cd:
	cU = -1
	goto ce
b2:
	m.StepsLeft = b - 1
	gO = Fn3554(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if gO != 0 {
		goto s
	}
	goto b5
b3:
	cX = 3540
	goto b4
b6:
	gT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aZ = cY
	ai = gT
cf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cZ = aZ << 2
	c0 = ai + cZ
	c1 = *(*int32)(unsafe.Add(a, uint32(c0-4)))
	if c1&7 != 0 {
		a0 = ai
		a1 = -1
		goto S
	}
	c2 = c0 - 8
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)))
	if c3&3 != 1 {
		a0 = ai
		a1 = -2
		goto S
	}
	gU = *(*int32)(unsafe.Add(a, uint32(c1)+12))
	gV = *(*int32)(unsafe.Add(a, uint32(gU-16)))
	*(*int32)(unsafe.Add(a, uint32(c2))) = int32(uint32(gV)>>19)&8188 + c3
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(c4+cZ-4))))
	if gW&7 != 0 {
		goto cg
	}
	c5 = -2
ch:
	a0 = c4
	a1 = c5
S:
	c6 = a1 + aZ
	if c6 != 0 {
		aZ = c6
		ai = a0
		goto cf
	}
	goto b7
cg:
	c5 = -1
	goto ch
b8:
	db = c7 ^ 1
	goto b9
r:
	hM = *(*int32)(unsafe.Add(a, uint32(x)+3444))
	if hM != 0 {
		goto ci
	}
	goto j
bV:
	dd = 36
	goto bW
bX:
	g1 = *(*int32)(unsafe.Add(a, uint32(x)+uint32(_consts[44])))
	if g1 == 0 {
		goto r
	}
	goto bY
T:
	d = k + 976
	g5 = m.G0
	L = g5 - 16
	m.G0 = L
	switch y - 66 {
	case 0:
		goto cj
	case 1:
		z = 128
		goto u
	default:
	}
	df = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if df != 0 {
		goto ck
	}
	dg = 127
cl:
	if 66 <= uint32(y) {
		goto cm
	}
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(y<<3)+uint32(_consts[45]))))
	N = g8
cn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(N) {
		goto co
	}
	dh = N << 4
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[46]))))
	if g9 == dg {
		z = N
		goto u
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(dh)+uint32(_consts[47]))))
	if di != 127 {
		N = di
		goto cn
	}
	m.StepsLeft = b - 1
	ha = Fn3719(m, y)
	a = m.M
	b = m.StepsLeft
	dj = 66
	dk = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if dk == 0 {
		a2 = dj
		goto U
	}
	hb = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	O = int32(*(*uint8)(unsafe.Add(a, uint32(hb+dk-1))))
	if base.B2i32(O == 0)|base.B2i32(O == 127) != 0 {
		a2 = dj
		goto U
	}
	if 127 <= uint32(O) {
		goto cp
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(O<<4)+uint32(_consts[48]))))
	a2 = hc
U:
	m.StepsLeft = b - 1
	hd = Fn3719(m, a2)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = hd
	*(*int32)(unsafe.Add(a, uint32(L))) = ha
	m.StepsLeft = b - 1
	he = Fn10873(m, 8451942, L)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = he
	base.Wasm_trap_unreachable()
	for {
	}
cq:
	y = 22
	goto T
bZ:
	k = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	de = *(*int32)(unsafe.Add(a, uint32(k)+3220))
	if de == 0 {
		goto a
	}
	g2 = *(*int32)(unsafe.Add(a, uint32(k)+3216))
	K = int32(*(*uint8)(unsafe.Add(a, uint32(g2+de-1))))
	if base.B2i32(K == 0)|base.B2i32(K == 127) != 0 {
		goto a
	}
	if 127 <= uint32(K) {
		bk = K
		goto k
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(K<<4)+uint32(_consts[48]))))
	switch g3 - 23 {
	case 0:
		goto cq
	default:
		goto a
	case 7:
		y = 25
		goto T
	}
cr:
	hf = m.G0
	l = hf - 16
	m.G0 = l
	dl = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if dl == 0 {
		goto cs
	}
	hi = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(hi+dl-1))))
	m.StepsLeft = b - 1
	hk = Fn914(m, 25349928, l)
	a = m.M
	b = m.StepsLeft
	jy = int64(*(*int32)(unsafe.Add(a, uint32(l)+8)))
	jz = *(*int64)(unsafe.Add(a, uint32(l)))
	bq = jy + jz*1000000000
	dm = 127
	P = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if hj == dm {
		goto ct
	}
	if P == 0 {
		dn = dm
		goto V
	}
	hl = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(hl+P-1))))
	if 127 <= uint32(a3) {
		dn = a3
		goto V
	}
	eS = *(*int64)(unsafe.Add(a, uint32(d - -64 + a3<<3)))
	if uint64(eS) <= uint64(bq) {
		goto cu
	}
	hm = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(hm)
	aj = P
	az = eS
v:
	hn = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	*(*uint8)(unsafe.Add(a, uint32(hn+aj))) = uint8(z)
	ho = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = ho + 1
	if 127 <= uint32(z) {
		goto cv
	}
	*(*int64)(unsafe.Add(a, uint32(d+z<<3)+64)) = az
	m.G0 = l + 16
	m.StepsLeft = b - 1
	hp = Fn3605(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	do = *(*int32)(unsafe.Add(a, uint32(k)+3220))
	if do != 0 {
		goto cw
	}
	s = 127
cx:
	hs = m.G0
	Q = hs - 16
	m.G0 = Q
	m.StepsLeft = b - 1
	ht = Fn914(m, 25349928, Q)
	a = m.M
	b = m.StepsLeft
	if uint32(s) < 127 {
		goto cy
	}
	m.StepsLeft = b - 1
	Fn10874(m, s, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
co:
	m.StepsLeft = b - 1
	Fn10874(m, N, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cm:
	m.StepsLeft = b - 1
	Fn10874(m, y, 66)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	m.G0 = L + 16
	goto cr
cj:
	z = 127
	goto u
ck:
	g6 = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(g6+df-1))))
	dg = g7
	goto cl
cp:
	m.StepsLeft = b - 1
	Fn10874(m, O, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cv:
	m.StepsLeft = b - 1
	Fn10874(m, z, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
V:
	m.StepsLeft = b - 1
	Fn10874(m, dn, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cs:
	m.StepsLeft = b - 1
	hg = Fn914(m, 25349928, l)
	a = m.M
	b = m.StepsLeft
	jw = int64(*(*int32)(unsafe.Add(a, uint32(l)+8)))
	jx = *(*int64)(unsafe.Add(a, uint32(l)))
	hh = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	aj = hh
	az = jw + jx*1000000000
	goto v
ct:
	aj = P
	az = bq
	goto v
cu:
	aj = P
	az = bq
	goto v
cw:
	hq = *(*int32)(unsafe.Add(a, uint32(k)+3216))
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(hq+do-1))))
	s = hr
	goto cx
cz:
	hw = *(*int32)(unsafe.Add(a, uint32(k)+3220))
	if hw != 0 {
		goto g
	}
	dx = *(*int32)(unsafe.Add(a, uint32(k)+3236))
	if dx == 0 {
		goto g
	}
	hx = *(*int32)(unsafe.Add(a, uint32(k)+3232))
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(hx+dx-1))))
	if hy != 128 {
		goto g
	}
	hz = m.G0
	g = hz - 16
	m.G0 = g
	dy = *(*int32)(unsafe.Add(a, uint32(d)+2260))
	if dy != 0 {
		goto cA
	}
	dB = 0
	m.StepsLeft = b - 1
	Fn10874(m, dB, dB)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cB:
	dw = 0
	m.StepsLeft = b - 1
	Fn10874(m, dw, dw)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cC:
	dv = 0
	m.StepsLeft = b - 1
	Fn10874(m, dv, dv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	jA = int64(*(*int32)(unsafe.Add(a, uint32(Q)+8)))
	jB = *(*int64)(unsafe.Add(a, uint32(Q)))
	eT = jA + jB*1000000000
	dp = d - -64 + s<<3
	br = *(*int64)(unsafe.Add(a, uint32(dp)))
	if uint64(eT) < uint64(br) {
		goto cD
	}
	aA = eT
cE:
	if s != 0 {
		goto cF
	}
	*(*int64)(unsafe.Add(a, uint32(d)+1088)) = aA
	dr = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if dr == 0 {
		goto cB
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = dr - 1
	jC = *(*int64)(unsafe.Add(a, uint32(d)+64))
	bs = jC
cG:
	eU = 9223372036854775807
	aB = aA - bs
	if uint64(eU) <= uint64(aB) {
		goto cH
	}
	eV = aB
cI:
	if 0 < aB {
		goto cJ
	}
	eW = aB
cK:
	if uint64(bs) < uint64(aA) {
		goto cL
	}
	bt = eW
cM:
	ds = *(*int32)(unsafe.Add(a, uint32(d)+52))
	if ds != 0 {
		goto cN
	}
cO:
	*(*int64)(unsafe.Add(a, uint32(dp))) = 0
	du = d + s<<3
	jE = *(*int64)(unsafe.Add(a, uint32(du)+1104))
	*(*int64)(unsafe.Add(a, uint32(du)+1104)) = jE + bt
	m.G0 = Q + 16
	goto cz
cD:
	hu = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(hu)
	aA = br
	goto cE
cF:
	dq = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if dq == 0 {
		goto cC
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = dq - 1
	bs = br
	goto cG
cH:
	eV = eU
	goto cI
cJ:
	eW = int64(-9223372036854775807 - 1)
	goto cK
cL:
	bt = eV
	goto cM
cN:
	hv = *(*int32)(unsafe.Add(a, uint32(d)+48))
	dt = hv + ds*2176 + s<<3 - 2072
	jD = *(*int64)(unsafe.Add(a, uint32(dt)))
	*(*int64)(unsafe.Add(a, uint32(dt))) = jD + bt
	goto cO
g:
	if hp != 0 {
		goto r
	}
	al = 0
	goto f
W:
	m.StepsLeft = b - 1
	Fn10874(m, dC, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cA:
	a4 = dy - 1
	*(*int32)(unsafe.Add(a, uint32(d)+2260)) = a4
	if a4 == 0 {
		goto X
	}
	a5 = a4
cP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hA = *(*int32)(unsafe.Add(a, uint32(d)+2256))
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(hA+a5-1))))
	if uint32((a6-127)&255) < 2 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+2260)) = a5 - 1
	if a6 != 0 {
		goto cQ
	}
	eX = *(*int64)(unsafe.Add(a, uint32(d)+1088))
	m.StepsLeft = b - 1
	hB = Fn914(m, 25349928, g)
	a = m.M
	b = m.StepsLeft
	jF = *(*int64)(unsafe.Add(a, uint32(d)+1096))
	eY = 9223372036854775807
	jG = int64(*(*int32)(unsafe.Add(a, uint32(g)+8)))
	jH = *(*int64)(unsafe.Add(a, uint32(g)))
	eZ = jG + jH*1000000000
	aC = eZ - eX
	if uint64(eY) <= uint64(aC) {
		goto cR
	}
	e0 = aC
cS:
	if 0 < aC {
		goto cT
	}
	e1 = aC
cU:
	if uint64(eX) < uint64(eZ) {
		goto cV
	}
	e2 = e1
cW:
	*(*int64)(unsafe.Add(a, uint32(d)+1096)) = jF + e2
	dz = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if dz == 0 {
		goto cX
	}
	hE = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(hE+dz-1))))
	m.StepsLeft = b - 1
	hG = Fn914(m, 25349928, g)
	a = m.M
	b = m.StepsLeft
	jK = int64(*(*int32)(unsafe.Add(a, uint32(g)+8)))
	jL = *(*int64)(unsafe.Add(a, uint32(g)))
	bu = jK + jL*1000000000
	R = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	if hF == 127 {
		goto cY
	}
	if R == 0 {
		goto cZ
	}
	hH = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(hH+R-1))))
	if 127 <= uint32(a7) {
		dC = a7
		goto W
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(d - -64 + a7<<3)))
	if uint64(e3) <= uint64(bu) {
		goto c0
	}
	hI = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+2308)) = uint8(hI)
	ak = R
	aD = e3
w:
	hJ = *(*int32)(unsafe.Add(a, uint32(d)+2240))
	hK = 0
	*(*uint8)(unsafe.Add(a, uint32(hJ+ak))) = uint8(hK)
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = aD
	hL = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	*(*int32)(unsafe.Add(a, uint32(d)+2244)) = hL + 1
c1:
	dA = *(*int32)(unsafe.Add(a, uint32(d)+2260))
	if dA != 0 {
		a5 = dA
		goto cP
	}
X:
	m.G0 = g + 16
	goto g
cQ:
	m.StepsLeft = b - 1
	Fn3730(m, d, a6)
	a = m.M
	b = m.StepsLeft
	goto c1
cR:
	e0 = eY
	goto cS
cT:
	e1 = int64(-9223372036854775807 - 1)
	goto cU
cV:
	e2 = e0
	goto cW
cX:
	m.StepsLeft = b - 1
	hC = Fn914(m, 25349928, g)
	a = m.M
	b = m.StepsLeft
	jI = int64(*(*int32)(unsafe.Add(a, uint32(g)+8)))
	jJ = *(*int64)(unsafe.Add(a, uint32(g)))
	hD = *(*int32)(unsafe.Add(a, uint32(d)+2244))
	ak = hD
	aD = jI + jJ*1000000000
	goto w
cY:
	ak = R
	aD = bu
	goto w
cZ:
	dC = 127
	goto W
c0:
	ak = R
	aD = bu
	goto w
ci:
	hN = *(*int32)(unsafe.Add(a, uint32(x)+3440))
	hO = *(*int32)(unsafe.Add(a, uint32(hN)))
	if l0 != hO {
		goto Y
	}
	hP = *(*int32)(unsafe.Add(a, uint32(x)+3456))
	if hP == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Fn3565(m, x+832, l2)
	a = m.M
	b = m.StepsLeft
Y:
	al = 1
	goto f
h:
	p = ar
	goto b
Z:
	if eb == 1 {
		goto c2
	}
	ec = 52
c3:
	h8 = *(*int32)(unsafe.Add(a, uint32(l0+ec)+12))
	if h8 == 0 {
		goto c4
	}
c5:
	if l2 != 0 {
		goto c6
	}
	m.StepsLeft = b - 1
	ic = Fn3606(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if ic != 0 {
		goto x
	}
	ar = 0
	goto h
at:
	dE = 36
	goto au
av:
	hR = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[43])))
	if hR == 0 {
		eb = dD
		goto Z
	}
	goto aw
c7:
	if base.B2i32(dW == 0) == 0 {
		ar = dF
		goto h
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	eb = h7
	goto Z
ax:
	dJ = dG ^ 1
	goto ay
az:
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if dK != 0 {
		goto c8
	}
aa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dW = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if dW != 0 {
		goto c9
	}
da:
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	if 5 <= uint32(h0) {
		goto c
	}
	dX = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if dX != 0 {
		goto db
	}
dc:
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if h5 == am {
		goto y
	}
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(am)
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	d8 = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	if d7|d8 != 0 {
		goto dd
	}
	if am != 2 {
		goto y
	}
	d9 = 0
	if d6&1 == d9 {
		goto y
	}
	ea = d9
de:
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = d7
	*(*int32)(unsafe.Add(a, uint32(l0)+48)) = d8
	jO = *(*int64)(unsafe.Add(a, uint32(l0)+36))
	jP = *(*int64)(unsafe.Add(a, uint32(l0)+52))
	*(*int64)(unsafe.Add(a, uint32(l0)+36)) = jP
	*(*int64)(unsafe.Add(a, uint32(l0)+52)) = jO
	h6 = ea & 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(h6)
y:
	goto c7
c8:
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	an = hV
	a8 = dK
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dL = a8 << 2
	dM = an + dL
	dN = *(*int32)(unsafe.Add(a, uint32(dM-4)))
	if dN&7 != 0 {
		a9 = an
		ba = -1
		goto ab
	}
	dO = dM - 8
	dP = *(*int32)(unsafe.Add(a, uint32(dO)))
	if dP&3 != 1 {
		a9 = an
		ba = -2
		goto ab
	}
	dQ = int32(uint32(dP) >> 2)
	hW = *(*int32)(unsafe.Add(a, uint32(dN)+12))
	hX = *(*int32)(unsafe.Add(a, uint32(hW-16)))
	dR = dQ - int32(uint32(hX)>>21)
	if uint32(dR) <= uint32(dQ) {
		goto dg
	}
	dS = 0
dh:
	*(*int32)(unsafe.Add(a, uint32(dO))) = dS<<2 | 1
	dT = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(dT+dL-4))))
	if hY&7 != 0 {
		goto di
	}
	dU = -2
dj:
	a9 = dT
	ba = dU
ab:
	dV = ba + a8
	if dV != 0 {
		an = a9
		a8 = dV
		goto df
	}
	goto aa
dg:
	dS = dR
	goto dh
di:
	dU = -1
	goto dj
c9:
	m.StepsLeft = b - 1
	hZ = Fn3564(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	if hZ != 0 {
		goto aa
	}
	goto da
db:
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	ao = h1
	bb = dX
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dY = bb << 2
	dZ = ao + dY
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ-4)))
	if d0&7 != 0 {
		bc = ao
		bd = -1
		goto ac
	}
	d1 = dZ - 8
	d2 = *(*int32)(unsafe.Add(a, uint32(d1)))
	if d2&3 != 1 {
		bc = ao
		bd = -2
		goto ac
	}
	h2 = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	h3 = *(*int32)(unsafe.Add(a, uint32(h2-16)))
	*(*int32)(unsafe.Add(a, uint32(d1))) = int32(uint32(h3)>>19)&8188 + d2
	d3 = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(d3+dY-4))))
	if h4&7 != 0 {
		goto dl
	}
	d4 = -2
dm:
	bc = d3
	bd = d4
ac:
	d5 = bd + bb
	if d5 != 0 {
		ao = bc
		bb = d5
		goto dk
	}
	goto dc
dl:
	d4 = -1
	goto dm
dd:
	ea = d6 ^ 1
	goto de
x:
	iV = *(*int32)(unsafe.Add(a, uint32(A)+3444))
	if iV != 0 {
		goto dn
	}
	goto j
c2:
	ec = 36
	goto c3
c4:
	h9 = *(*int32)(unsafe.Add(a, uint32(A)+uint32(_consts[44])))
	if h9 == 0 {
		goto x
	}
	goto c5
ad:
	e = n + 976
	id = m.G0
	T = id - 16
	m.G0 = T
	switch B - 66 {
	case 0:
		goto do
	case 1:
		C = 128
		goto z
	default:
	}
	ee = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if ee != 0 {
		goto dp
	}
	ef = 127
dq:
	if 66 <= uint32(B) {
		goto dr
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(B<<3)+uint32(_consts[45]))))
	U = ih
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if 127 <= uint32(U) {
		goto dt
	}
	eg = U << 4
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[46]))))
	if ii == ef {
		C = U
		goto z
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg)+uint32(_consts[47]))))
	if eh != 127 {
		U = eh
		goto ds
	}
	m.StepsLeft = b - 1
	ij = Fn3719(m, B)
	a = m.M
	b = m.StepsLeft
	ei = 66
	ej = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if ej == 0 {
		be = ei
		goto ae
	}
	ik = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	V = int32(*(*uint8)(unsafe.Add(a, uint32(ik+ej-1))))
	if base.B2i32(V == 0)|base.B2i32(V == 127) != 0 {
		be = ei
		goto ae
	}
	if 127 <= uint32(V) {
		goto du
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(V<<4)+uint32(_consts[48]))))
	be = il
ae:
	m.StepsLeft = b - 1
	im = Fn3719(m, be)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(T)+4)) = im
	*(*int32)(unsafe.Add(a, uint32(T))) = ij
	m.StepsLeft = b - 1
	in = Fn10873(m, 8451942, T)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = in
	base.Wasm_trap_unreachable()
	for {
	}
dv:
	B = 22
	goto ad
c6:
	n = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	ed = *(*int32)(unsafe.Add(a, uint32(n)+3220))
	if ed == 0 {
		goto a
	}
	ia = *(*int32)(unsafe.Add(a, uint32(n)+3216))
	S = int32(*(*uint8)(unsafe.Add(a, uint32(ia+ed-1))))
	if base.B2i32(S == 0)|base.B2i32(S == 127) != 0 {
		goto a
	}
	if 127 <= uint32(S) {
		bk = S
		goto k
	}
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(S<<4)+uint32(_consts[48]))))
	switch ib - 23 {
	case 0:
		goto dv
	default:
		goto a
	case 7:
		B = 25
		goto ad
	}
dw:
	io = m.G0
	o = io - 16
	m.G0 = o
	ek = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if ek == 0 {
		goto dx
	}
	ir = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	is = int32(*(*uint8)(unsafe.Add(a, uint32(ir+ek-1))))
	m.StepsLeft = b - 1
	it = Fn914(m, 25349928, o)
	a = m.M
	b = m.StepsLeft
	jS = int64(*(*int32)(unsafe.Add(a, uint32(o)+8)))
	jT = *(*int64)(unsafe.Add(a, uint32(o)))
	bv = jS + jT*1000000000
	el = 127
	W = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if is == el {
		goto dy
	}
	if W == 0 {
		em = el
		goto af
	}
	iu = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(iu+W-1))))
	if 127 <= uint32(bf) {
		em = bf
		goto af
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(e - -64 + bf<<3)))
	if uint64(e4) <= uint64(bv) {
		goto dz
	}
	iv = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(iv)
	ap = W
	aE = e4
A:
	iw = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	*(*uint8)(unsafe.Add(a, uint32(iw+ap))) = uint8(C)
	ix = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = ix + 1
	if 127 <= uint32(C) {
		goto dA
	}
	*(*int64)(unsafe.Add(a, uint32(e+C<<3)+64)) = aE
	m.G0 = o + 16
	m.StepsLeft = b - 1
	iy = Fn3606(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	en = *(*int32)(unsafe.Add(a, uint32(n)+3220))
	if en != 0 {
		goto dB
	}
	t = 127
dC:
	iB = m.G0
	X = iB - 16
	m.G0 = X
	m.StepsLeft = b - 1
	iC = Fn914(m, 25349928, X)
	a = m.M
	b = m.StepsLeft
	if uint32(t) < 127 {
		goto dD
	}
	m.StepsLeft = b - 1
	Fn10874(m, t, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dt:
	m.StepsLeft = b - 1
	Fn10874(m, U, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dr:
	m.StepsLeft = b - 1
	Fn10874(m, B, 66)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
z:
	m.G0 = T + 16
	goto dw
do:
	C = 127
	goto z
dp:
	ie = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(ie+ee-1))))
	ef = ig
	goto dq
du:
	m.StepsLeft = b - 1
	Fn10874(m, V, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dA:
	m.StepsLeft = b - 1
	Fn10874(m, C, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
af:
	m.StepsLeft = b - 1
	Fn10874(m, em, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dx:
	m.StepsLeft = b - 1
	ip = Fn914(m, 25349928, o)
	a = m.M
	b = m.StepsLeft
	jQ = int64(*(*int32)(unsafe.Add(a, uint32(o)+8)))
	jR = *(*int64)(unsafe.Add(a, uint32(o)))
	iq = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	ap = iq
	aE = jQ + jR*1000000000
	goto A
dy:
	ap = W
	aE = bv
	goto A
dz:
	ap = W
	aE = bv
	goto A
dB:
	iz = *(*int32)(unsafe.Add(a, uint32(n)+3216))
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(iz+en-1))))
	t = iA
	goto dC
dE:
	iF = *(*int32)(unsafe.Add(a, uint32(n)+3220))
	if iF != 0 {
		goto i
	}
	ew = *(*int32)(unsafe.Add(a, uint32(n)+3236))
	if ew == 0 {
		goto i
	}
	iG = *(*int32)(unsafe.Add(a, uint32(n)+3232))
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(iG+ew-1))))
	if iH != 128 {
		goto i
	}
	iI = m.G0
	h = iI - 16
	m.G0 = h
	ex = *(*int32)(unsafe.Add(a, uint32(e)+2260))
	if ex != 0 {
		goto dF
	}
	eA = 0
	m.StepsLeft = b - 1
	Fn10874(m, eA, eA)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dG:
	ev = 0
	m.StepsLeft = b - 1
	Fn10874(m, ev, ev)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dH:
	eu = 0
	m.StepsLeft = b - 1
	Fn10874(m, eu, eu)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dD:
	jU = int64(*(*int32)(unsafe.Add(a, uint32(X)+8)))
	jV = *(*int64)(unsafe.Add(a, uint32(X)))
	e5 = jU + jV*1000000000
	eo = e - -64 + t<<3
	bw = *(*int64)(unsafe.Add(a, uint32(eo)))
	if uint64(e5) < uint64(bw) {
		goto dI
	}
	aF = e5
dJ:
	if t != 0 {
		goto dK
	}
	*(*int64)(unsafe.Add(a, uint32(e)+1088)) = aF
	eq = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if eq == 0 {
		goto dG
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = eq - 1
	jW = *(*int64)(unsafe.Add(a, uint32(e)+64))
	bx = jW
dL:
	e6 = 9223372036854775807
	aG = aF - bx
	if uint64(e6) <= uint64(aG) {
		goto dM
	}
	e7 = aG
dN:
	if 0 < aG {
		goto dO
	}
	e8 = aG
dP:
	if uint64(bx) < uint64(aF) {
		goto dQ
	}
	by = e8
dR:
	er = *(*int32)(unsafe.Add(a, uint32(e)+52))
	if er != 0 {
		goto dS
	}
dT:
	*(*int64)(unsafe.Add(a, uint32(eo))) = 0
	et = e + t<<3
	jY = *(*int64)(unsafe.Add(a, uint32(et)+1104))
	*(*int64)(unsafe.Add(a, uint32(et)+1104)) = jY + by
	m.G0 = X + 16
	goto dE
dI:
	iD = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(iD)
	aF = bw
	goto dJ
dK:
	ep = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if ep == 0 {
		goto dH
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = ep - 1
	bx = bw
	goto dL
dM:
	e7 = e6
	goto dN
dO:
	e8 = int64(-9223372036854775807 - 1)
	goto dP
dQ:
	by = e7
	goto dR
dS:
	iE = *(*int32)(unsafe.Add(a, uint32(e)+48))
	es = iE + er*2176 + t<<3 - 2072
	jX = *(*int64)(unsafe.Add(a, uint32(es)))
	*(*int64)(unsafe.Add(a, uint32(es))) = jX + by
	goto dT
i:
	if iy != 0 {
		goto x
	}
	ar = 0
	goto h
ag:
	m.StepsLeft = b - 1
	Fn10874(m, eB, 127)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dF:
	bg = ex - 1
	*(*int32)(unsafe.Add(a, uint32(e)+2260)) = bg
	if bg == 0 {
		goto ah
	}
	bh = bg
dU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(e)+2256))
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(iJ+bh-1))))
	if uint32((bi-127)&255) < 2 {
		goto ah
	}
	*(*int32)(unsafe.Add(a, uint32(e)+2260)) = bh - 1
	if bi != 0 {
		goto dV
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(e)+1088))
	m.StepsLeft = b - 1
	iK = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	jZ = *(*int64)(unsafe.Add(a, uint32(e)+1096))
	fa = 9223372036854775807
	j0 = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	j1 = *(*int64)(unsafe.Add(a, uint32(h)))
	fb = j0 + j1*1000000000
	aH = fb - e9
	if uint64(fa) <= uint64(aH) {
		goto dW
	}
	fc = aH
dX:
	if 0 < aH {
		goto dY
	}
	fd = aH
dZ:
	if uint64(e9) < uint64(fb) {
		goto d0
	}
	fe = fd
d1:
	*(*int64)(unsafe.Add(a, uint32(e)+1096)) = jZ + fe
	ey = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if ey == 0 {
		goto d2
	}
	iN = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(iN+ey-1))))
	m.StepsLeft = b - 1
	iP = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	j4 = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	j5 = *(*int64)(unsafe.Add(a, uint32(h)))
	bz = j4 + j5*1000000000
	Y = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	if iO == 127 {
		goto d3
	}
	if Y == 0 {
		goto d4
	}
	iQ = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(iQ+Y-1))))
	if 127 <= uint32(bj) {
		eB = bj
		goto ag
	}
	ff = *(*int64)(unsafe.Add(a, uint32(e - -64 + bj<<3)))
	if uint64(ff) <= uint64(bz) {
		goto d5
	}
	iR = 1
	*(*uint8)(unsafe.Add(a, uint32(e)+2308)) = uint8(iR)
	aq = Y
	aI = ff
B:
	iS = *(*int32)(unsafe.Add(a, uint32(e)+2240))
	iT = 0
	*(*uint8)(unsafe.Add(a, uint32(iS+aq))) = uint8(iT)
	*(*int64)(unsafe.Add(a, uint32(e)+64)) = aI
	iU = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	*(*int32)(unsafe.Add(a, uint32(e)+2244)) = iU + 1
d6:
	ez = *(*int32)(unsafe.Add(a, uint32(e)+2260))
	if ez != 0 {
		bh = ez
		goto dU
	}
ah:
	m.G0 = h + 16
	goto i
dV:
	m.StepsLeft = b - 1
	Fn3730(m, e, bi)
	a = m.M
	b = m.StepsLeft
	goto d6
dW:
	fc = fa
	goto dX
dY:
	fd = int64(-9223372036854775807 - 1)
	goto dZ
d0:
	fe = fc
	goto d1
d2:
	m.StepsLeft = b - 1
	iL = Fn914(m, 25349928, h)
	a = m.M
	b = m.StepsLeft
	j2 = int64(*(*int32)(unsafe.Add(a, uint32(h)+8)))
	j3 = *(*int64)(unsafe.Add(a, uint32(h)))
	iM = *(*int32)(unsafe.Add(a, uint32(e)+2244))
	aq = iM
	aI = j2 + j3*1000000000
	goto B
d3:
	aq = Y
	aI = bz
	goto B
d4:
	eB = 127
	goto ag
d5:
	aq = Y
	aI = bz
	goto B
dn:
	iW = *(*int32)(unsafe.Add(a, uint32(A)+3440))
	iX = *(*int32)(unsafe.Add(a, uint32(iW)))
	if l0 != iX {
		goto ai
	}
	iY = *(*int32)(unsafe.Add(a, uint32(A)+3456))
	if iY == 0 {
		goto ai
	}
	m.StepsLeft = b - 1
	Fn3565(m, A+832, l2)
	a = m.M
	b = m.StepsLeft
ai:
	ar = 1
	goto h
}
func Fn4283(m *base.Module, l0 int32, l1 int32) int32 {
	g := m.StepsLeft
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	a := m.M
	var dv, o, Y, c, bf, t, dw, dx, bg, bh, bi, bj, bk, aC, dy, dz int32
	var bl, bm, d, aD, bn, dA, dB, aE, dC, dD, dE, bo, dF, dG, aF, dH int32
	var dI, dJ, bp, dK, dL, aG, dM, dN, dO, bq, dP, dQ, aH, dR, dS, dT int32
	var br, dU, dV, aI, dW, dX, dY, bs, aJ, aK, dZ, d0, bt, d1, d2, ak int32
	var d3, d4, d5, bu, bv, d6, bw, al, aL, d7, d8, bx, d9, by, bz, bA int32
	var bB, ea, eb, ec, ed, bC, ee, bD, aM, bE, ef, eg, eh, bF, bG, aN int32
	var am, an, Z, B, aO, ei, ej, ek, bH, bI, bJ, bK, el, bL, bM, ao int32
	var I, aa, em, en, bN, bO, aP, ab, ap, eo, ep, eq, er, aq, bP, es int32
	var bQ, bR, et, aQ, ac, eu, ev, aR, ew, ex, ey, aS, J, u, ar, as int32
	var aT, aU, C, aV, bS, bT, bU, ez, bV, bW, bX, bY, bZ, b0, b1, eA int32
	var b2, D, E, ad, aW, b3, b4, eB, eC, eD, b5, b6, b7, b8, aX, b9 int32
	var ca, cb, cc, K, eE, eF, cd, ce, cf, cg, eG, ch, ci, at, eH, eI int32
	var eJ, eK, eL, cj, ck, eM, eN, cl, cm, cn, eO, eP, aY, eQ, eR, eS int32
	var eT, eU, eV, eW, eX, eY, co, cp, eZ, e0, cq, cr, cs, j, f, ct int32
	var e1, e2, e3, aZ, e4, e5, e6, e7, e8, e9, fa, cu, cv, cw, fb, fc int32
	var fd, a0, fe, ff, fg, fh, cx, cy, fi, fj, fk, cz, cA, cB, cC, fl int32
	var fm, fn, cD, fo, y, a1, cE, L, cF, fp, cG, N, cH, O, a2, fq int32
	var cI, cJ, P, au, av, fr, cK, a3, cL, cM, cN, fs, cO, q, z, Q int32
	var cP, cQ, a4, aw, a5, cR, cS, cT, cU, cV, cW, a6, ft, e, R, fu int32
	var S, ae, T, af, ax, h, fv, cX, a7, cY, cZ, c0, fw, c1, k, i int32
	var l, c2, U, ay, az, F, aA, fx, a8, c3, a9, c4, fy, c5, c6, c7 int32
	var c8, c9, G, p, A, ag, H, da, db, dc, dd, ba, de, V, W, X int32
	var ah, ai, bb, bc, aB, fz, df, aj, bd, dg, dh, fA, di, dj, dk, dl int32
	var dm, dn, do, dp, v, r, w, s, fB, n, x, fC, fD, fE, fF, fG int32
	var be, fH, fI, fJ, fK, fL, fM, dq, dr, fN, fO, ds, dt, du, b int32
	_ = fp
	dv = m.G0
	o = dv - 16
	m.G0 = o
	Y = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	c = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Y < c {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aC = c + 1
J:
	dy = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dy)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aC
	j = aC
	f = 2097152
K:
	ct = int32(*(*int8)(unsafe.Add(a, uint32(l0)+40)))
	if l1|base.B2i32(0 <= ct) != 0 {
		goto L
	}
	switch f - 33 {
	case 0, 2, 4, 5, 11, 12, 25, 26, 27, 28, 29, 31, 63, 93:
		goto M
	default:
	}
L:
	if ct&-112 == 0 {
		goto N
	}
O:
	switch f - 36 {
	case 0, 4, 5, 6, 7, 10, 11, 27, 55, 56, 57, 58, 87, 88, 89:
		goto P
	default:
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if e8 != 0 {
		goto Q
	}
	e9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(e9)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	fa = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(fa)
	cu = -1
	if 65535 < uint32(f) {
		goto R
	}
	cv = cu
S:
	if f == 2097152 {
		goto T
	}
	cw = cv
U:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cw + j
	b = 0
a:
	m.G0 = o + 16
	m.StepsLeft = g
	return b
s:
	switch aD - 48 {
	case 0:
		goto V
	case 1, 2, 3, 4, 5, 6, 7:
		goto t
	default:
		j = d
		f = aD
		goto K
	case 51:
		goto W
	case 54:
		goto X
	case 62:
		goto Y
	case 66:
		goto Z
	case 68:
		goto aa
	case 69:
		goto ab
	case 70:
		goto ac
	case 72:
		goto ad
	}
ae:
	dz = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(dz+Y))))
	bm = Y + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bm
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bl
	d = bm
	aD = bl
	goto s
I:
	bf = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	t = base.B2i32(uint32(bf) <= uint32(o))
	if uint32(bf) <= uint32(o) {
		goto ae
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dw == 1 {
		goto af
	}
	bg = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bg
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bg)
	bh = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bi = -1
	if 65535 < uint32(bh) {
		goto ag
	}
	bj = bi
ah:
	if bh == 2097152 {
		goto ai
	}
	bk = bj
aj:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bk + Y
	aC = c
	goto J
af:
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	d = Y
	aD = dx
	goto s
ag:
	bj = -2
	goto ah
ai:
	bk = bi
	goto aj
ab:
	if d < c {
		goto ak
	}
	eS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eS)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
g:
	m.StepsLeft = g - 1
	eT = Fn4254(m, l0, o+8)
	a = m.M
	g = m.StepsLeft
	if eT != 0 {
		goto al
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if eV&144 != 0 {
		goto u
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if eW&1 != 0 {
		goto u
	}
	b = 117
	goto a
ad:
	if d < c {
		goto am
	}
	ey = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
h:
	aS = m.G0
	J = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	u = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	ar = u + 1
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	aT = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	aV = C - 48
	if 10 <= uint32(aV) {
		goto an
	}
	bT = aV
ao:
	if J < u {
		goto ap
	}
	eA = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eA)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ar
	b2 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b2
	D = ar
	E = b2
	ad = as
i:
	aW = E - 48
	if 10 <= uint32(aW) {
		goto aq
	}
	b4 = aW
ar:
	if u <= D {
		goto as
	}
	if uint32(aU) <= uint32(aS) {
		goto at
	}
	if ad&1 != 0 {
		goto j
	}
	eD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eD)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	b5 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = b5
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(b5)
	b6 = -1
	if 65535 < uint32(E) {
		goto au
	}
	b7 = b6
av:
	if E == 2097152 {
		goto aw
	}
	b8 = b7
ax:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = b8 + D
j:
	*(*int32)(unsafe.Add(a, uint32(o+12))) = b4 + bT<<4
	ci = 1
ay:
	at = ci
k:
	if at != 0 {
		goto az
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if eI&144 != 0 {
		goto v
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if eJ&1 != 0 {
		goto v
	}
	b = 120
	goto a
t:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if ef&144 == 0 {
		goto aA
	}
aB:
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if eh != 0 {
		goto aC
	}
	bF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bF)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 9
	bG = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bG)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - bG
	b = bF
	goto a
V:
	if d < c {
		goto aD
	}
	bE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bE)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	b = bE
	goto a
W:
	if c <= d {
		ak = 2097152
		goto w
	}
	bs = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(bs+d))))
	if 25 < uint32(aJ&223-65) {
		ak = aJ
		goto w
	}
	aK = d + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aK
	if aK < c {
		goto aE
	}
	d2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(d2)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
l:
	b = aJ & 31
	goto a
ac:
	if d < c {
		goto aF
	}
	dY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dY)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	b = 11
	goto a
aa:
	if d < c {
		goto aG
	}
	dT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dT)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	b = 9
	goto a
Z:
	if d < c {
		goto aH
	}
	dO = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dO)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	b = 13
	goto a
Y:
	if d < c {
		goto aI
	}
	dJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	b = 10
	goto a
X:
	if !(d < c) {
		dE = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dE)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
		b = 12
		goto a
	}
	if t != 0 {
		dC = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		dD = int32(*(*uint8)(unsafe.Add(a, uint32(dC+d))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dD
		b = 12
		goto a
	}
	bn = 12
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dA != 0 {
		b = bn
		goto a
	}
	dB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dB)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aE = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aE
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aE)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aE
	b = bn
	goto a
aI:
	if t != 0 {
		dH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		dI = int32(*(*uint8)(unsafe.Add(a, uint32(dH+d))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dI
		b = 10
		goto a
	}
	bo = 10
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dF != 0 {
		b = bo
		goto a
	}
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dG)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aF = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aF
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aF)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aF
	b = bo
	goto a
aH:
	if t != 0 {
		dM = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		dN = int32(*(*uint8)(unsafe.Add(a, uint32(dM+d))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dN
		b = 13
		goto a
	}
	bp = 13
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dK != 0 {
		b = bp
		goto a
	}
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aG
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aG)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aG
	b = bp
	goto a
aG:
	if t != 0 {
		dR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		dS = int32(*(*uint8)(unsafe.Add(a, uint32(dR+d))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dS
		b = 9
		goto a
	}
	bq = 9
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dP != 0 {
		b = bq
		goto a
	}
	dQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aH
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aH
	b = bq
	goto a
aF:
	if t != 0 {
		dW = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		dX = int32(*(*uint8)(unsafe.Add(a, uint32(dW+d))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = dX
		b = 11
		goto a
	}
	br = 11
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dU != 0 {
		b = br
		goto a
	}
	dV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dV)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aI = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aI
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aI
	b = br
	goto a
w:
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	if d3&144 == 0 {
		goto aJ
	}
aK:
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if d5 != 0 {
		goto aL
	}
	bu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bu)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	bv = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bv)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - bv
	b = bu
	goto a
aE:
	if t != 0 {
		d1 = int32(*(*uint8)(unsafe.Add(a, uint32(aK+bs))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = d1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 2
		goto l
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if dZ != 0 {
		goto l
	}
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(d0)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d
	bt = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bt
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bt)
	goto l
aM:
	if base.B2i32(ak != 95)&base.B2i32(9 < uint32(ak-48))|l1 != 0 {
		b = 92
		goto a
	}
	d6 = m.G0
	bw = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	al = bw + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = al
	aL = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if al < aL {
		goto aN
	}
	ec = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ec)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aL + 1
m:
	b = ak & 31
	goto a
aJ:
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if d4&1 == 0 {
		goto aM
	}
	goto aK
aL:
	b = 0
	goto a
aN:
	d7 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(d6) < uint32(d7)) {
		ea = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		eb = int32(*(*uint8)(unsafe.Add(a, uint32(ea+al))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bw + 2
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eb
		goto m
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if d8 != 0 {
		goto m
	}
	bx = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bx
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bx)
	d9 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(d9)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aL
	by = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bz = -1
	if 65535 < uint32(by) {
		goto aO
	}
	bA = bz
aP:
	if by == 2097152 {
		goto aQ
	}
	bB = bA
aR:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bB + al
	goto m
aO:
	bA = -2
	goto aP
aQ:
	bB = bz
	goto aR
aD:
	ed = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(ed+d))))
	if 245 < uint32((bC-58)&255) {
		goto t
	}
	if t != 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bC
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		b = 0
		goto a
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ee == 0 {
		bD = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(bD)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		aM = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aM
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aM)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aM
		b = bD
		goto a
	}
	b = 0
	goto a
aS:
	aN = m.G0
	am = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	an = am - 48
	Z = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	B = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	if Z < B {
		goto aT
	}
	bP = an
aU:
	es = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(es)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = B + 1
	ac = bP
d:
	b = ac
	goto a
aA:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if eg&1 == 0 {
		goto aS
	}
	goto aB
aC:
	b = 0
	goto a
x:
	et = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(et)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aQ
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aQ)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bQ - aQ
	ac = bR
	goto d
y:
	if ao&-8 != 48 {
		aq = an
		goto e
	}
	aa = an<<3 + ao - 48
	if I < B {
		goto aV
	}
	bP = aa
	goto aU
aW:
	el = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(el+Z))))
	bM = Z + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bM
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bL
	ao = bL
	I = bM
	goto y
aT:
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	ei = base.B2i32(uint32(aO) <= uint32(aN))
	if uint32(aO) <= uint32(aN) {
		goto aW
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if ej != 0 {
		ao = am
		I = Z
		goto y
	}
	ek = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ek)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	bH = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bH
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bH)
	bI = -1
	if 65535 < uint32(am) {
		goto aX
	}
	bJ = bI
aY:
	if am == 2097152 {
		goto aZ
	}
	bK = bJ
a0:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bK + Z
	ac = an
	goto d
aX:
	bJ = -2
	goto aY
aZ:
	bK = bI
	goto a0
e:
	ac = aq
	goto d
z:
	if base.B2i32(aP&248 != 48)|base.B2i32(31 < uint32(aa)) != 0 {
		aq = aa
		goto e
	}
	ap = aa<<3 + aP - 48
	if ab < B {
		goto a1
	}
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(er)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = B + 1
	aq = ap
	goto e
a2:
	en = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(en+I))))
	bO = I + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bO
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bN
	aP = bN
	ab = bO
	goto z
aV:
	if uint32(aO) <= uint32(aN) {
		goto a2
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if em != 0 {
		aP = ao
		ab = I
		goto z
	}
	bQ = I
	bR = aa
	goto x
a1:
	if ei != 0 {
		ep = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		eq = int32(*(*uint8)(unsafe.Add(a, uint32(ep+ab))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ab + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eq
		ac = ap
		goto d
	}
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if eo != 0 {
		aq = ap
		goto e
	}
	bQ = ab
	bR = ap
	goto x
am:
	if t != 0 {
		ew = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		ex = int32(*(*uint8)(unsafe.Add(a, uint32(ew+d))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ex
		goto h
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if eu != 0 {
		goto h
	}
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ev)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aR
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aR)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aR
	goto h
A:
	ca = -1
	if 65535 < uint32(C) {
		goto a3
	}
	cb = ca
a4:
	if C == 2097152 {
		goto a5
	}
	cc = cb
a6:
	K = cc + J
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = K
	eE = base.B2i32(K < u)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eE)
	if K < u {
		goto a7
	}
	ch = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ch)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	at = ch
	goto k
an:
	bS = aV | 32
	if 6 <= uint32(bS-49) {
		aX = C
		b9 = as
		goto A
	}
	bT = bS - 39
	goto ao
ap:
	if !(uint32(aS) < uint32(aU)) {
		b0 = int32(*(*uint8)(unsafe.Add(a, uint32(J+aT))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = b0
		b1 = J + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = b1
		D = b1
		E = b0
		ad = as
		goto i
	}
	bU = 1
	if as&bU != 0 {
		D = J
		E = C
		ad = bU
		goto i
	}
	ez = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(ez)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = u
	bV = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bV
	bW = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bW
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bW)
	bX = -1
	if 65535 < uint32(C) {
		goto a8
	}
	bY = bX
a9:
	if C == 2097152 {
		goto ba
	}
	bZ = bY
bb:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = bZ + J
	D = u
	E = bV
	ad = 1
	goto i
a8:
	bY = -2
	goto a9
ba:
	bZ = bX
	goto bb
aq:
	b3 = aW | 32
	if !(5 < uint32(b3-49)) {
		b4 = b3 - 39
		goto ar
	}
	aX = E
	b9 = ad
	goto A
as:
	eB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eB)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = ar
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	goto j
at:
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(D+aT))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eC
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = D + 1
	goto j
au:
	b7 = -2
	goto av
aw:
	b8 = b6
	goto ax
a3:
	cb = -2
	goto a4
a5:
	cc = ca
	goto a6
a7:
	if !(uint32(aS) < uint32(aU)) {
		eG = int32(*(*uint8)(unsafe.Add(a, uint32(K+aT))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eG
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = K + 1
		at = 0
		goto k
	}
	if b9&1 != 0 {
		ci = 0
		goto ay
	}
	eF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eF)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = u
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	cd = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cd
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cd)
	ce = -1
	if 65535 < uint32(aX) {
		goto bc
	}
	cf = ce
bd:
	if aX == 2097152 {
		goto be
	}
	cg = cf
bf:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cg + K
	at = 0
	goto k
bc:
	cf = -2
	goto bd
be:
	cg = ce
	goto bf
az:
	eH = *(*int32)(unsafe.Add(a, uint32(o)+12))
	b = eH
	goto a
v:
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if eK != 0 {
		goto bg
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(eL)
	cj = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(cj)
	ck = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	eN = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = eN
	cl = -1
	if 65535 < uint32(ck) {
		goto bh
	}
	cm = cl
bi:
	if ck == 2097152 {
		goto bj
	}
	cn = cm
bk:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eM + cn
	b = cj
	goto a
bg:
	b = 0
	goto a
bh:
	cm = -2
	goto bi
bj:
	cn = cl
	goto bk
ak:
	if t != 0 {
		eQ = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		eR = int32(*(*uint8)(unsafe.Add(a, uint32(eQ+d))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = d + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = eR
		goto g
	}
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if eO != 0 {
		goto g
	}
	eP = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(eP)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aY = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aY
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aY)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d - aY
	goto g
al:
	eU = *(*int32)(unsafe.Add(a, uint32(o)+8))
	b = eU
	goto a
u:
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if eX != 0 {
		goto bl
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 10
	eY = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(eY)
	co = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(co)
	cp = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	eZ = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	e0 = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e0
	cq = -1
	if 65535 < uint32(cp) {
		goto bm
	}
	cr = cq
bn:
	if cp == 2097152 {
		goto bo
	}
	cs = cr
bp:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = eZ + cs
	b = co
	goto a
bl:
	b = 0
	goto a
bm:
	cr = -2
	goto bn
bo:
	cs = cq
	goto bp
M:
	if !(j < c) {
		e6 = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(e6)
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
		b = f
		goto a
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(o) < uint32(e1)) {
		e4 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		e5 = int32(*(*uint8)(unsafe.Add(a, uint32(e4+j))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = e5
		b = f
		goto a
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if e2 != 0 {
		b = f
		goto a
	}
	e3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(e3)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	aZ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = aZ
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(aZ)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j - aZ
	b = f
	goto a
bq:
	if f == 99 {
		goto br
	}
	if j < c {
		goto bs
	}
	fn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fn)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
n:
	if f != 107 {
		b = f
		goto a
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if cD != 0 {
		goto B
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+67)))
	if fo&1 != 0 {
		goto B
	}
	y = m.G0
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	cE = -1
	L = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	if 65535 < uint32(L) {
		goto bt
	}
	cF = cE
bu:
	fp = base.B2i32(L == 2097152)
	if L == 2097152 {
		goto bv
	}
	cG = cF
bw:
	N = a1 + cG
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+48))
	if l1 != 0 {
		cW = a1
		a6 = L
		goto C
	}
	if L == 2097152 {
		goto o
	}
	O = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	a2 = O + 1
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	cI = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	cJ = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	P = a1
	au = L
	av = fq
bx:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if P < O {
		goto by
	}
	fs = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fs)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = a2
	cO = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cO
	q = a2
	z = cO
	Q = av
p:
	switch au - 92 {
	case 0:
		goto bz
	case 1:
		cW = q
		a6 = z
		goto C
	default:
		a4 = q
		aw = z
		a5 = Q
	}
D:
	if aw != 2097152 {
		P = a4
		au = aw
		av = a5
		goto bx
	}
o:
	fB = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	n = fB
	x = cH
b:
	fC = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+67)) = uint8(fC)
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = x
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = N
	fD = base.B2i32(N < n)
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fD)
	if N < n {
		goto bA
	}
	fJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fJ)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n + 1
q:
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+68)))
	if fK != 0 {
		goto E
	}
	b = 107
	goto a
N:
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+41)))
	if e7&1 == 0 {
		goto bq
	}
	goto O
P:
	if j < c {
		goto bB
	}
	fg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fg)
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c + 1
	b = f
	goto a
Q:
	b = 0
	goto a
R:
	cv = -2
	goto S
T:
	cw = cu
	goto U
bB:
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(o) < uint32(fb)) {
		fe = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		ff = int32(*(*uint8)(unsafe.Add(a, uint32(fe+j))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ff
		b = f
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if fc != 0 {
		b = f
		goto a
	}
	fd = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fd)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	a0 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a0
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(a0)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j - a0
	b = f
	goto a
br:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if fh == 0 {
		cx = 0
		*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(cx)
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
		cy = 1
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cy)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j - cy
		b = cx
		goto a
	}
	b = 0
	goto a
bs:
	fi = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(o) < uint32(fi)) {
		fl = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		fm = int32(*(*uint8)(unsafe.Add(a, uint32(fl+j))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = j + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fm
		goto n
	}
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if fj != 0 {
		goto n
	}
	fk = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fk)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	cz = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cz
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cz)
	cA = -1
	if 65535 < uint32(f) {
		goto bC
	}
	cB = cA
bD:
	if f == 2097152 {
		goto bE
	}
	cC = cB
bF:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cC + j
	goto n
bC:
	cB = -2
	goto bD
bE:
	cC = cA
	goto bF
E:
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if fL != 0 {
		goto bG
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = 8
	fM = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(fM)
	dq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(dq)
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+36))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	fN = *(*int32)(unsafe.Add(a, uint32(l0)+44))
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = fO
	ds = -1
	if 65535 < uint32(dr) {
		goto bH
	}
	dt = ds
bI:
	if dr == 2097152 {
		goto bJ
	}
	du = dt
bK:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = fN + du
	b = dq
	goto a
B:
	if cD != 0 {
		goto E
	}
	b = 107
	goto a
bt:
	cF = -2
	goto bu
bv:
	cG = cE
	goto bw
C:
	if a6 == 2097152 {
		goto o
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+40)))
	e = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	R = e + 1
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	S = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	ae = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	T = cW
	af = a6
	ax = fu
	h = cH
bL:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if T < e {
		goto bM
	}
	fw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fw)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = R
	c1 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c1
	k = c1
	i = R
	l = ax
r:
	switch af - 91 {
	case 0:
		goto bN
	case 1:
		goto bO
	default:
	}
	if af == 40 {
		goto bP
	}
	v = i
	r = k
	w = l
	s = h
c:
	if r != 2097152 {
		T = v
		af = r
		ax = w
		h = s
		goto bL
	}
	n = e
	x = s
	goto b
F:
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cV
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	goto o
bQ:
	cR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = cR
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(cR)
	cS = -1
	if 65535 < uint32(z) {
		goto bR
	}
	cT = cS
bS:
	if z == 2097152 {
		goto bT
	}
	cU = cT
bU:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cU + q
	cV = O
	goto F
by:
	if !(uint32(y) < uint32(cJ)) {
		cM = int32(*(*uint8)(unsafe.Add(a, uint32(P+cI))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cM
		cN = P + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cN
		q = cN
		z = cM
		Q = av
		goto p
	}
	if av&1 != 0 {
		goto bV
	}
	fr = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fr)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = O
	cK = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cK
	a3 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a3
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(a3)
	if 65535 < uint32(au) {
		goto bW
	}
	cL = -1
bX:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cL + P
	q = O
	z = cK
	Q = a3
	goto p
bV:
	q = P
	z = au
	Q = 1
	goto p
bW:
	cL = -2
	goto bX
bz:
	if O <= q {
		goto bY
	}
	if uint32(y) < uint32(cJ) {
		goto bZ
	}
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(q+cI))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cP
	cQ = q + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = cQ
	a4 = cQ
	aw = cP
	a5 = Q
	goto D
bY:
	cV = a2
	goto F
bZ:
	if Q&1 == 0 {
		goto bQ
	}
	a4 = q
	aw = z
	a5 = 1
	goto D
bR:
	cT = -2
	goto bS
bT:
	cU = cS
	goto bU
bM:
	if !(uint32(y) < uint32(ae)) {
		cZ = int32(*(*uint8)(unsafe.Add(a, uint32(T+S))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cZ
		c0 = T + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c0
		k = cZ
		i = c0
		l = ax
		goto r
	}
	if ax&1 != 0 {
		goto b0
	}
	fv = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fv)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	cX = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = cX
	a7 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a7
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(a7)
	if 65535 < uint32(af) {
		goto b1
	}
	cY = -1
b2:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cY + T
	k = cX
	i = e
	l = a7
	goto r
b0:
	k = af
	i = T
	l = 1
	goto r
b1:
	cY = -2
	goto b2
bO:
	if i < e {
		goto b3
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	n = e
	x = h
	goto b
bP:
	if k != 63 {
		goto b4
	}
	if i < e {
		goto b5
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	n = e
	x = h
	goto b
bN:
	if k == 2097152 {
		n = e
		x = h
		goto b
	}
	c2 = k
	U = i
	ay = k
	az = l
	F = 0
	aA = l
b6:
	g--
	if g < 0 {
		g = base.StepsOut(m, g)
	}
	if U < e {
		goto b7
	}
	fy = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fy)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = R
	c5 = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = c5
	c6 = R
	c7 = az
	c8 = aA
	c9 = c5
b8:
	G = c9
	p = c6
	A = 2097152
	ag = c7
	H = c8
G:
	switch ay - 91 {
	case 0:
		goto b9
	case 1:
		goto ca
	case 2:
		goto cb
	default:
		V = G
		W = p
		X = A
		ah = F
		ai = H
	}
f:
	if X != 2097152 {
		c2 = V
		U = W
		ay = X
		az = ag
		F = ah
		aA = ai
		goto b6
	}
	v = W
	r = V
	w = ag
	s = h
	goto c
b7:
	if !(uint32(y) < uint32(ae)) {
		a9 = int32(*(*uint8)(unsafe.Add(a, uint32(U+S))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = a9
		c4 = U + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = c4
		G = a9
		p = c4
		A = a9
		ag = az
		H = aA
		goto G
	}
	if aA&1 != 0 {
		goto cc
	}
	fx = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fx)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = e
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	a8 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = a8
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(a8)
	if 65535 < uint32(ay) {
		goto cd
	}
	c3 = -1
ce:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c3 + U
	c6 = e
	c7 = a8
	c8 = 1
	c9 = 2097152
	goto b8
cc:
	G = c2
	p = U
	A = ay
	ag = az
	H = 1
	goto G
cd:
	c3 = -2
	goto ce
cb:
	if F == 0 {
		goto cf
	}
	V = G
	W = p
	X = A
	ah = F - 1
	ai = H
	goto f
b9:
	V = G
	W = p
	X = A
	ah = F + int32(uint32(ft)>>7)
	ai = H
	goto f
ca:
	if !(p < e) {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		n = e
		x = h
		goto b
	}
	if !(uint32(y) < uint32(ae)) {
		ba = int32(*(*uint8)(unsafe.Add(a, uint32(p+S))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = ba
		de = p + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = de
		V = ba
		W = de
		X = ba
		ah = F
		ai = H
		goto f
	}
	if H&1 != 0 {
		goto cg
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	da = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = da
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(da)
	db = -1
	if 65535 < uint32(A) {
		goto ch
	}
	dc = db
ci:
	if A == 2097152 {
		goto cj
	}
	dd = dc
ck:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dd + p
	n = e
	x = h
	goto b
cg:
	V = G
	W = p
	X = A
	ah = F
	ai = 1
	goto f
ch:
	dc = -2
	goto ci
cj:
	dd = db
	goto ck
cf:
	v = p
	r = G
	w = ag
	s = h
	goto c
H:
	v = di
	r = dj
	w = l
	s = h + 1
	goto c
b4:
	di = i
	dj = k
	goto H
cl:
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(i+S))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = bc
	aB = i + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = aB
	if bc != 60 {
		goto cm
	}
	if e <= aB {
		goto cn
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(aB+S))))
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = aj
	bd = i + 2
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = bd
	if base.B2i32(aj == 33)|base.B2i32(aj == 61) != 0 {
		v = bd
		r = aj
		w = l
		s = h
		goto c
	}
	dg = bd
	dh = aj
co:
	fA = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+68)) = uint8(fA)
	di = dg
	dj = dh
	goto H
b5:
	if uint32(ae) <= uint32(y) {
		goto cl
	}
	if l&1 == 0 {
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
		bb = 1
		*(*int32)(unsafe.Add(a, uint32(l0)+8)) = bb
		*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(bb)
		*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i - bb
		n = e
		x = h
		goto b
	}
	v = i
	r = 63
	w = 1
	s = h
	goto c
cm:
	v = aB
	r = bc
	w = l
	s = h
	goto c
cn:
	fz = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fz)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = R
	df = 2097152
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = df
	dg = R
	dh = df
	goto co
b3:
	if !(uint32(y) < uint32(ae)) {
		do = int32(*(*uint8)(unsafe.Add(a, uint32(i+S))))
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = do
		dp = i + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = dp
		v = dp
		r = do
		w = l
		s = h
		goto c
	}
	if l&1 != 0 {
		goto cp
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	dk = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = dk
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(dk)
	dl = -1
	if 65535 < uint32(k) {
		goto cq
	}
	dm = dl
cr:
	if k == 2097152 {
		goto cs
	}
	dn = dm
ct:
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = dn + i
	n = e
	x = h
	goto b
cp:
	v = i
	r = k
	w = 1
	s = h
	goto c
cq:
	dm = -2
	goto cr
cs:
	dn = dl
	goto ct
bA:
	fE = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	if !(uint32(y) < uint32(fE)) {
		fH = *(*int32)(unsafe.Add(a, uint32(l0)+28))
		fI = int32(*(*uint8)(unsafe.Add(a, uint32(fH+N))))
		*(*int32)(unsafe.Add(a, uint32(l0)+44)) = N + 1
		*(*int32)(unsafe.Add(a, uint32(l0)+36)) = fI
		goto q
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+69)))
	if fF != 0 {
		goto q
	}
	fG = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+64)) = uint8(fG)
	*(*int32)(unsafe.Add(a, uint32(l0)+44)) = n
	*(*int32)(unsafe.Add(a, uint32(l0)+36)) = 2097152
	be = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+8)) = be
	*(*uint8)(unsafe.Add(a, uint32(l0)+69)) = uint8(be)
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = N - be
	goto q
bG:
	b = 0
	goto a
bH:
	dt = -2
	goto bI
bJ:
	du = ds
	goto bK
}
func Fn6369(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dc, aF, Q, aG, ai, dd, u, aj, g, aH, de, c, v, d, aI, df int32
	var dg, ak, dh, di, dj, dk, aJ, aK, al, dl, dm, dn, do, aL, aM, aN int32
	var dp, dq, dr, ds, aO, aP, aQ, dt, du, dv, dw, aR, w, x, R, aS int32
	var aT, aU, aV, y, z, k, dx, dy, dz, dA, dB, dC, dD, dE, aW, dF int32
	var dG, dH, dI, dJ, dK, aX, dL, dM, aY, aZ, am, A, p, an, S, a0 int32
	var dN, dO, dP, dQ, a1, ao, T, a2, dR, a3, a4, dS, a5, a6, a7, dT int32
	var a8, a9, ba, dU, bb, bc, bd, be, dV, bf, bg, bh, dW, bi, bj, bk int32
	var bl, dX, bm, bn, bo, dY, bp, U, B, C, bq, ap, br, bs, h, V int32
	var D, bt, dZ, bu, bv, d0, bw, bx, d1, by, bz, d2, bA, bB, bC, d3 int32
	var bD, bE, d4, bF, bG, d5, bH, bI, d6, bJ, bK, bL, bM, aq, l, E int32
	var W, X, ar, bN, d7, bO, bP, d8, bQ, as, at, d9, ea, eb, ec, bR int32
	var bS, au, ed, ee, ef, eg, bT, bU, bV, eh, ei, ej, ek, bW, bX, bY int32
	var el, em, en, eo, bZ, F, G, Y, b0, b1, b2, b3, H, I, n, ep int32
	var eq, er, es, et, eu, ev, ew, b4, ex, ey, ez, eA, eB, eC, b5, eD int32
	var eE, b6, b7, av, J, q, aw, Z, b8, eF, eG, eH, eI, b9, ax, aa int32
	var ca, eJ, cb, cc, eK, cd, ce, cf, eL, cg, ch, ci, eM, cj, ck, cl int32
	var cm, eN, cn, co, cp, eO, cq, cr, cs, ct, eP, cu, cv, cw, eQ, cx int32
	var ab, K, L, cy, ay, cz, cA, i, ac, N, cB, eR, cC, cD, eS, cE int32
	var cF, eT, cG, cH, eU, cI, cJ, cK, eV, cL, cM, eW, cN, cO, eX, cP int32
	var cQ, eY, cR, cS, cT, cU, az, o, O, ad, ae, aA, cV, eZ, cW, cX int32
	var e0, cY, aB, e, e1, cZ, aC, c0, e2, e3, c1, e4, e5, aD, af, c2 int32
	var c3, r, s, P, f, e6, t, c4, e7, c5, c6, e8, aE, c7, e9, c8 int32
	var c9, fa, ag, da, fb, fc, j, fd, ah int32
	var db int64
	dc = m.G0
	aF = 16
	Q = dc - aF
	m.G0 = Q
	aG = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aG&aF == 0 {
		goto n
	}
	u = l1
	aj = aG
o:
	g = l2 << 1
	aH = u + 8
	de = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if aj&64 != 0 {
		goto p
	}
	c = de
q:
	db = *(*int64)(unsafe.Add(a, uint32(l3+40)))
	v = base.I32_wrap_i64(db)
	if db&-4294967296 != -523986010112 {
		goto r
	}
	d = 0
s:
	aI = aj & 1024
	df = *(*int32)(unsafe.Add(a, uint32(l3)+12))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(df-16))))
	if dg&8 != 0 {
		goto t
	}
	if aI != 0 {
		goto u
	}
	aa = 0
	if uint32(l2) < 4 {
		o = aa
		O = d
		goto c
	}
	if d&3 == 0 {
		goto v
	}
	ca = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32(ca) <= 255 {
		goto w
	}
	cb = -16
x:
	cc = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if 255 < uint32(cc) {
		e = aa
		goto a
	}
	eK = int32(*(*int8)(unsafe.Add(a, uint32(cc)+uint32(_consts[49]))))
	cd = cb | eK
	if cd < 0 {
		e = aa
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(cd)
	ce = d + 1
	if ce&3 == 0 {
		goto y
	}
	cf = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(cf) <= 255 {
		goto z
	}
	cg = -16
A:
	ch = 2
	ci = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if 255 < uint32(ci) {
		e = ch
		goto a
	}
	eM = int32(*(*int8)(unsafe.Add(a, uint32(ci)+uint32(_consts[49]))))
	cj = cg | eM
	if cj < 0 {
		e = ch
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(cj)
	ck = 2
	cl = d + ck
	if cl&3 == 0 {
		goto B
	}
	cm = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if uint32(cm) <= 255 {
		goto C
	}
	cn = -16
D:
	co = 4
	cp = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if 255 < uint32(cp) {
		e = co
		goto a
	}
	eO = int32(*(*int8)(unsafe.Add(a, uint32(cp)+uint32(_consts[49]))))
	cq = cn | eO
	if cq < 0 {
		e = co
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(cq)
	cr = 3
	cs = d + cr
	if cs&cr == 0 {
		goto E
	}
	ct = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if uint32(ct) <= 255 {
		goto F
	}
	cu = -16
G:
	cv = 6
	cw = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if 255 < uint32(cw) {
		e = cv
		goto a
	}
	eQ = int32(*(*int8)(unsafe.Add(a, uint32(cw)+uint32(_consts[49]))))
	cx = cu | eQ
	if cx < 0 {
		e = cv
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(cx)
	ab = 6
	K = 8
	L = d + 4
g:
	cy = g - 8
	if uint32(cy) <= uint32(ab) {
		o = K
		O = L
		goto c
	}
	ay = K
	cz = L
	cA = cy
H:
	i = c + ay<<1
	ac = ay
	N = cz
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cB = int32(*(*uint16)(unsafe.Add(a, uint32(i+4))))
	if uint32(cB) <= 255 {
		goto J
	}
	cC = -4096
K:
	cD = int32(*(*uint16)(unsafe.Add(a, uint32(i+6))))
	if uint32(cD) <= 255 {
		goto L
	}
	cE = -256
M:
	cF = int32(*(*uint16)(unsafe.Add(a, uint32(i))))
	if uint32(cF) <= 255 {
		goto N
	}
	cG = -16
O:
	cH = int32(*(*uint16)(unsafe.Add(a, uint32(i+2))))
	if uint32(cH) <= 255 {
		goto P
	}
	cI = -1
Q:
	cJ = cI | (cC | cE | cG)
	if cJ < 0 {
		o = ac
		O = N
		goto c
	}
	cK = int32(*(*uint16)(unsafe.Add(a, uint32(i+12))))
	if uint32(cK) <= 255 {
		goto R
	}
	cL = -4096
S:
	cM = int32(*(*uint16)(unsafe.Add(a, uint32(i+14))))
	if uint32(cM) <= 255 {
		goto T
	}
	cN = -256
U:
	cO = int32(*(*uint16)(unsafe.Add(a, uint32(i+8))))
	if uint32(cO) <= 255 {
		goto V
	}
	cP = -16
W:
	cQ = int32(*(*uint16)(unsafe.Add(a, uint32(i+10))))
	if uint32(cQ) <= 255 {
		goto X
	}
	cR = -1
Y:
	cS = cR | (cL | cN | cP)
	if cS < 0 {
		o = ac
		O = N
		goto c
	}
	cT = 16
	*(*int32)(unsafe.Add(a, uint32(N))) = cS<<(uint(cT)%32) | cJ
	cU = N + 4
	az = ac + 8
	if uint32(az) <= uint32(cA) {
		i = i + cT
		ac = az
		N = cU
		goto I
	}
	o = az
	O = cU
c:
	if uint32(g) <= uint32(o) {
		e = o
		goto a
	}
	ad = c + o<<1
	ae = o
	aA = O
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cV = int32(*(*uint16)(unsafe.Add(a, uint32(ad))))
	if uint32(cV) <= 255 {
		goto aa
	}
	cW = -16
ab:
	cX = int32(*(*uint16)(unsafe.Add(a, uint32(ad+2))))
	if 255 < uint32(cX) {
		e = ae
		goto a
	}
	e0 = int32(*(*int8)(unsafe.Add(a, uint32(cX)+uint32(_consts[49]))))
	cY = cW | e0
	if cY < 0 {
		e = ae
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(aA))) = uint8(cY)
	aB = ae + 2
	if uint32(aB) < uint32(g) {
		ad = ad + 4
		ae = aB
		aA = aA + 1
		goto Z
	}
	e = aB
a:
	if uint32(g) <= uint32(e) {
		goto ac
	}
	e1 = *(*int32)(unsafe.Add(a, uint32(u)+8))
	cZ = *(*int32)(unsafe.Add(a, uint32(u)))
	if cZ&64 != 0 {
		goto ad
	}
	aC = e1
ae:
	if cZ&1024 != 0 {
		goto af
	}
	c1 = aC + e<<1
	e4 = int32(*(*uint16)(unsafe.Add(a, uint32(c1)+2)))
	e5 = int32(*(*uint16)(unsafe.Add(a, uint32(c1))))
	aD = e4
	af = e5
ag:
	if uint32((af&65503-65)&65535) < 6 {
		goto ah
	}
	c2 = af
ai:
	if uint32((af-48)&65535) < 10 {
		goto aj
	}
	c3 = c2
ak:
	r = c3 & 65535
	s = 0
	P = m.G0
	f = P + -64
	m.G0 = f
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 25397120
	*(*uint8)(unsafe.Add(a, uint32(f)+32)) = uint8(s)
	e6 = *(*int32)(unsafe.Add(a, _consts[50]))
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = e6
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = l0
	*(*uint8)(unsafe.Add(a, uint32(f)+40)) = uint8(base.B2i32(l0 != s))
	m.StepsLeft = b - 1
	t = Fn1061(m, 64)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = t
	if t == s {
		goto al
	}
	c5 = 0
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(c5)
	*(*uint8)(unsafe.Add(a, uint32(t)+63)) = uint8(c5)
	*(*int32)(unsafe.Add(a, uint32(f)+48)) = 64
	if uint32((r-32)&65535) <= 94 {
		goto am
	}
	if 254 < uint32((r-1)&65535) {
		c8 = r
		goto l
	}
	aE = r
an:
	m.StepsLeft = b - 1
	c7 = Fn1010(m, 25455824, aE, 19)
	a = m.M
	b = m.StepsLeft
	if c7 == 0 {
		c8 = aE
		goto l
	}
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(c7)+1)))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = e9
	m.StepsLeft = b - 1
	Fn5445(m, P+-36, 8534728, P+-48)
	a = m.M
	b = m.StepsLeft
m:
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(f)+32)))
	if fa == 1 {
		goto ao
	}
	*(*int64)(unsafe.Add(a, uint32(f)+48)) = 0
	fc = *(*int32)(unsafe.Add(a, uint32(f)+44))
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 0
	j = fc
b:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 25455760
	fd = *(*int32)(unsafe.Add(a, uint32(f)+44))
	m.StepsLeft = b - 1
	Fn1062(m, fd)
	a = m.M
	b = m.StepsLeft
	m.G0 = f - -64
	if j == 0 {
		goto ap
	}
	*(*int32)(unsafe.Add(a, uint32(Q))) = j
	m.StepsLeft = b - 1
	Fn11038(m, l0, 612, Q, 1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, j)
	a = m.M
	b = m.StepsLeft
	ah = 0
h:
	m.G0 = Q + 16
	m.StepsLeft = b
	return ah
n:
	m.StepsLeft = b - 1
	ai = Fn5955(m, l1, l0)
	a = m.M
	b = m.StepsLeft
	if ai != 0 {
		dd = *(*int32)(unsafe.Add(a, uint32(ai)))
		u = ai
		aj = dd
		goto o
	}
	ah = 0
	goto h
p:
	c = aH
	goto q
r:
	d = v
	goto s
t:
	if aI != 0 {
		goto aq
	}
	T = 0
	if uint32(l2) < 4 {
		l = T
		E = d
		goto d
	}
	if d&3 == 0 {
		goto ar
	}
	a2 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if uint32(a2) <= 255 {
		goto as
	}
	a3 = -16
at:
	a4 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+2)))
	if 255 < uint32(a4) {
		e = T
		goto a
	}
	dS = int32(*(*int8)(unsafe.Add(a, uint32(a4)+uint32(_consts[49]))))
	a5 = a3 | dS
	if a5 < 0 {
		e = T
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(a5)
	a6 = d + 1
	if a6&3 == 0 {
		goto au
	}
	a7 = int32(*(*uint16)(unsafe.Add(a, uint32(c)+4)))
	if uint32(a7) <= 255 {
		goto av
	}
	a8 = -16
aw:
	a9 = 2
	ba = int32(*(*uint16)(unsafe.Add(a, uint32(c)+6)))
	if 255 < uint32(ba) {
		e = a9
		goto a
	}
	dU = int32(*(*int8)(unsafe.Add(a, uint32(ba)+uint32(_consts[49]))))
	bb = a8 | dU
	if bb < 0 {
		e = a9
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bb)
	bc = 2
	bd = d + bc
	if bd&3 == 0 {
		goto ax
	}
	be = int32(*(*uint16)(unsafe.Add(a, uint32(c)+8)))
	if uint32(be) <= 255 {
		goto ay
	}
	bf = -16
az:
	bg = 4
	bh = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	if 255 < uint32(bh) {
		e = bg
		goto a
	}
	dW = int32(*(*int8)(unsafe.Add(a, uint32(bh)+uint32(_consts[49]))))
	bi = bf | dW
	if bi < 0 {
		e = bg
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bi)
	bj = 3
	bk = d + bj
	if bk&bj == 0 {
		goto aA
	}
	bl = int32(*(*uint16)(unsafe.Add(a, uint32(c)+12)))
	if uint32(bl) <= 255 {
		goto aB
	}
	bm = -16
aC:
	bn = 6
	bo = int32(*(*uint16)(unsafe.Add(a, uint32(c)+14)))
	if 255 < uint32(bo) {
		e = bn
		goto a
	}
	dY = int32(*(*int8)(unsafe.Add(a, uint32(bo)+uint32(_consts[49]))))
	bp = bm | dY
	if bp < 0 {
		e = bn
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bp)
	U = 6
	B = 8
	C = d + 4
i:
	bq = g - 8
	if uint32(bq) <= uint32(U) {
		l = B
		E = C
		goto d
	}
	ap = B
	br = C
	bs = bq
aD:
	h = c + ap<<1
	V = ap
	D = br
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = int32(*(*uint16)(unsafe.Add(a, uint32(h+4))))
	if uint32(bt) <= 255 {
		goto aF
	}
	bu = -4096
aG:
	bv = int32(*(*uint16)(unsafe.Add(a, uint32(h+6))))
	if uint32(bv) <= 255 {
		goto aH
	}
	bw = -256
aI:
	bx = int32(*(*uint16)(unsafe.Add(a, uint32(h))))
	if uint32(bx) <= 255 {
		goto aJ
	}
	by = -16
aK:
	bz = int32(*(*uint16)(unsafe.Add(a, uint32(h+2))))
	if uint32(bz) <= 255 {
		goto aL
	}
	bA = -1
aM:
	bB = bA | (bu | bw | by)
	if bB < 0 {
		l = V
		E = D
		goto d
	}
	bC = int32(*(*uint16)(unsafe.Add(a, uint32(h+12))))
	if uint32(bC) <= 255 {
		goto aN
	}
	bD = -4096
aO:
	bE = int32(*(*uint16)(unsafe.Add(a, uint32(h+14))))
	if uint32(bE) <= 255 {
		goto aP
	}
	bF = -256
aQ:
	bG = int32(*(*uint16)(unsafe.Add(a, uint32(h+8))))
	if uint32(bG) <= 255 {
		goto aR
	}
	bH = -16
aS:
	bI = int32(*(*uint16)(unsafe.Add(a, uint32(h+10))))
	if uint32(bI) <= 255 {
		goto aT
	}
	bJ = -1
aU:
	bK = bJ | (bD | bF | bH)
	if bK < 0 {
		l = V
		E = D
		goto d
	}
	bL = 16
	*(*int32)(unsafe.Add(a, uint32(D))) = bK<<(uint(bL)%32) | bB
	bM = D + 4
	aq = V + 8
	if uint32(aq) <= uint32(bs) {
		h = h + bL
		V = aq
		D = bM
		goto aE
	}
	l = aq
	E = bM
d:
	if uint32(g) <= uint32(l) {
		e = l
		goto a
	}
	W = c + l<<1
	X = l
	ar = E
aV:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bN = int32(*(*uint16)(unsafe.Add(a, uint32(W))))
	if uint32(bN) <= 255 {
		goto aW
	}
	bO = -16
aX:
	bP = int32(*(*uint16)(unsafe.Add(a, uint32(W+2))))
	if 255 < uint32(bP) {
		e = X
		goto a
	}
	d8 = int32(*(*int8)(unsafe.Add(a, uint32(bP)+uint32(_consts[49]))))
	bQ = bO | d8
	if bQ < 0 {
		e = X
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(ar))) = uint8(bQ)
	as = X + 2
	if uint32(as) < uint32(g) {
		W = W + 4
		X = as
		ar = ar + 1
		goto aV
	}
	e = as
	goto a
aq:
	ak = 0
	if uint32(l2) < 4 {
		goto aY
	}
	if d&3 == 0 {
		goto aZ
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	di = int32(*(*int8)(unsafe.Add(a, uint32(dh)+uint32(_consts[49]))))
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	dk = int32(*(*int8)(unsafe.Add(a, uint32(dj)+uint32(_consts[49]))))
	aJ = di | dk<<4
	if aJ < 0 {
		e = ak
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(aJ)
	aK = d + 1
	if aK&3 == 0 {
		goto a0
	}
	al = 4
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	dm = int32(*(*int8)(unsafe.Add(a, uint32(dl)+uint32(_consts[49]))))
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	do = int32(*(*int8)(unsafe.Add(a, uint32(dn)+uint32(_consts[49]))))
	aL = dm | do<<(uint(al)%32)
	if aL < 0 {
		goto a1
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(aL)
	aM = 2
	aN = d + aM
	if aN&3 == 0 {
		w = aN
		x = al
		R = aM
		goto j
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	dq = int32(*(*int8)(unsafe.Add(a, uint32(dp)+uint32(_consts[49]))))
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ds = int32(*(*int8)(unsafe.Add(a, uint32(dr)+uint32(_consts[49]))))
	aO = dq | ds<<4
	if aO < 0 {
		e = al
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(aO)
	aP = 3
	aQ = d + aP
	if aQ&aP == 0 {
		goto a2
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	du = int32(*(*int8)(unsafe.Add(a, uint32(dt)+uint32(_consts[49]))))
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	dw = int32(*(*int8)(unsafe.Add(a, uint32(dv)+uint32(_consts[49]))))
	aR = du | dw<<4
	if aR < 0 {
		goto a3
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(aR)
	w = d + 4
	x = 8
	R = 6
j:
	aS = g - 8
	if uint32(aS) <= uint32(R) {
		A = w
		p = x
		goto e
	}
	aT = w
	aU = x
	aV = aS
a4:
	y = aT
	z = aU
a5:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	k = z + c
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(k+3))))
	dy = int32(*(*int8)(unsafe.Add(a, uint32(dx)+uint32(_consts[49]))))
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(k+2))))
	dA = int32(*(*int8)(unsafe.Add(a, uint32(dz)+uint32(_consts[49]))))
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	dC = int32(*(*int8)(unsafe.Add(a, uint32(dB)+uint32(_consts[49]))))
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(k+1))))
	dE = int32(*(*int8)(unsafe.Add(a, uint32(dD)+uint32(_consts[49]))))
	aW = dy<<8 | dA<<12 | dC<<4 | dE
	if aW < 0 {
		A = y
		p = z
		goto e
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(k+5))))
	dG = int32(*(*int8)(unsafe.Add(a, uint32(dF)+uint32(_consts[49]))))
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(k+7))))
	dI = int32(*(*int8)(unsafe.Add(a, uint32(dH)+uint32(_consts[49]))))
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(k+6))))
	dK = int32(*(*int8)(unsafe.Add(a, uint32(dJ)+uint32(_consts[49]))))
	aX = 4
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(k+aX))))
	dM = int32(*(*int8)(unsafe.Add(a, uint32(dL)+uint32(_consts[49]))))
	aY = dG | (dI<<8 | dK<<12 | dM<<(uint(aX)%32))
	if aY < 0 {
		A = y
		p = z
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(y))) = aY<<16 | aW
	aZ = y + 4
	am = z + 8
	if uint32(am) <= uint32(aV) {
		y = aZ
		z = am
		goto a5
	}
	A = aZ
	p = am
e:
	if uint32(g) <= uint32(p) {
		e = p
		goto a
	}
	an = A
	S = p
a6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = S + c
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	dO = int32(*(*int8)(unsafe.Add(a, uint32(dN)+uint32(_consts[49]))))
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(a0+1))))
	dQ = int32(*(*int8)(unsafe.Add(a, uint32(dP)+uint32(_consts[49]))))
	a1 = dO<<4 | dQ
	if a1 < 0 {
		e = S
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(an))) = uint8(a1)
	ao = S + 2
	if uint32(ao) < uint32(g) {
		an = an + 1
		S = ao
		goto a6
	}
	e = ao
	goto a
aY:
	A = d
	p = ak
	goto e
aZ:
	aT = d
	aU = ak
	aV = g - 8
	goto a4
a0:
	w = aK
	x = 2
	R = 0
	goto j
a1:
	e = 2
	goto a
a2:
	w = aQ
	x = 6
	R = 4
	goto j
a3:
	e = 6
	goto a
ar:
	ap = T
	br = d
	bs = g - 8
	goto aD
as:
	dR = int32(*(*int8)(unsafe.Add(a, uint32(a2)+uint32(_consts[49]))))
	a3 = dR << 4
	goto at
au:
	U = 0
	B = 2
	C = a6
	goto i
av:
	dT = int32(*(*int8)(unsafe.Add(a, uint32(a7)+uint32(_consts[49]))))
	a8 = dT << 4
	goto aw
ax:
	U = bc
	B = 4
	C = bd
	goto i
ay:
	dV = int32(*(*int8)(unsafe.Add(a, uint32(be)+uint32(_consts[49]))))
	bf = dV << 4
	goto az
aA:
	U = 4
	B = 6
	C = bk
	goto i
aB:
	dX = int32(*(*int8)(unsafe.Add(a, uint32(bl)+uint32(_consts[49]))))
	bm = dX << 4
	goto aC
aF:
	dZ = int32(*(*int8)(unsafe.Add(a, uint32(bt)+uint32(_consts[49]))))
	bu = dZ << 12
	goto aG
aH:
	d0 = int32(*(*int8)(unsafe.Add(a, uint32(bv)+uint32(_consts[49]))))
	bw = d0 << 8
	goto aI
aJ:
	d1 = int32(*(*int8)(unsafe.Add(a, uint32(bx)+uint32(_consts[49]))))
	by = d1 << 4
	goto aK
aL:
	d2 = int32(*(*int8)(unsafe.Add(a, uint32(bz)+uint32(_consts[49]))))
	bA = d2
	goto aM
aN:
	d3 = int32(*(*int8)(unsafe.Add(a, uint32(bC)+uint32(_consts[49]))))
	bD = d3 << 12
	goto aO
aP:
	d4 = int32(*(*int8)(unsafe.Add(a, uint32(bE)+uint32(_consts[49]))))
	bF = d4 << 8
	goto aQ
aR:
	d5 = int32(*(*int8)(unsafe.Add(a, uint32(bG)+uint32(_consts[49]))))
	bH = d5 << 4
	goto aS
aT:
	d6 = int32(*(*int8)(unsafe.Add(a, uint32(bI)+uint32(_consts[49]))))
	bJ = d6
	goto aU
aW:
	d7 = int32(*(*int8)(unsafe.Add(a, uint32(bN)+uint32(_consts[49]))))
	bO = d7 << 4
	goto aX
u:
	at = 0
	if uint32(l2) < 4 {
		goto a7
	}
	if d&3 == 0 {
		goto a8
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(c+1))))
	ea = int32(*(*int8)(unsafe.Add(a, uint32(d9)+uint32(_consts[49]))))
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	ec = int32(*(*int8)(unsafe.Add(a, uint32(eb)+uint32(_consts[49]))))
	bR = ea | ec<<4
	if bR < 0 {
		e = at
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(v))) = uint8(bR)
	bS = d + 1
	if bS&3 == 0 {
		goto a9
	}
	au = 4
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(c+3))))
	ee = int32(*(*int8)(unsafe.Add(a, uint32(ed)+uint32(_consts[49]))))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	eg = int32(*(*int8)(unsafe.Add(a, uint32(ef)+uint32(_consts[49]))))
	bT = ee | eg<<(uint(au)%32)
	if bT < 0 {
		goto ba
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+1)) = uint8(bT)
	bU = 2
	bV = d + bU
	if bV&3 == 0 {
		F = bV
		G = au
		Y = bU
		goto k
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(c+5))))
	ei = int32(*(*int8)(unsafe.Add(a, uint32(eh)+uint32(_consts[49]))))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(c)+4)))
	ek = int32(*(*int8)(unsafe.Add(a, uint32(ej)+uint32(_consts[49]))))
	bW = ei | ek<<4
	if bW < 0 {
		e = au
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+2)) = uint8(bW)
	bX = 3
	bY = d + bX
	if bY&bX == 0 {
		goto bb
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(c+7))))
	em = int32(*(*int8)(unsafe.Add(a, uint32(el)+uint32(_consts[49]))))
	en = int32(*(*uint8)(unsafe.Add(a, uint32(c)+6)))
	eo = int32(*(*int8)(unsafe.Add(a, uint32(en)+uint32(_consts[49]))))
	bZ = em | eo<<4
	if bZ < 0 {
		goto bc
	}
	*(*uint8)(unsafe.Add(a, uint32(d)+3)) = uint8(bZ)
	F = d + 4
	G = 8
	Y = 6
k:
	b0 = g - 8
	if uint32(b0) <= uint32(Y) {
		J = F
		q = G
		goto f
	}
	b1 = F
	b2 = G
	b3 = b0
bd:
	H = b1
	I = b2
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n = I + c
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(n+3))))
	eq = int32(*(*int8)(unsafe.Add(a, uint32(ep)+uint32(_consts[49]))))
	er = int32(*(*uint8)(unsafe.Add(a, uint32(n+2))))
	es = int32(*(*int8)(unsafe.Add(a, uint32(er)+uint32(_consts[49]))))
	et = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	eu = int32(*(*int8)(unsafe.Add(a, uint32(et)+uint32(_consts[49]))))
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(n+1))))
	ew = int32(*(*int8)(unsafe.Add(a, uint32(ev)+uint32(_consts[49]))))
	b4 = eq<<8 | es<<12 | eu<<4 | ew
	if b4 < 0 {
		J = H
		q = I
		goto f
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(n+5))))
	ey = int32(*(*int8)(unsafe.Add(a, uint32(ex)+uint32(_consts[49]))))
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(n+7))))
	eA = int32(*(*int8)(unsafe.Add(a, uint32(ez)+uint32(_consts[49]))))
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(n+6))))
	eC = int32(*(*int8)(unsafe.Add(a, uint32(eB)+uint32(_consts[49]))))
	b5 = 4
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(n+b5))))
	eE = int32(*(*int8)(unsafe.Add(a, uint32(eD)+uint32(_consts[49]))))
	b6 = ey | (eA<<8 | eC<<12 | eE<<(uint(b5)%32))
	if b6 < 0 {
		J = H
		q = I
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(H))) = b6<<16 | b4
	b7 = H + 4
	av = I + 8
	if uint32(av) <= uint32(b3) {
		H = b7
		I = av
		goto be
	}
	J = b7
	q = av
f:
	if uint32(g) <= uint32(q) {
		e = q
		goto a
	}
	aw = J
	Z = q
bf:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = Z + c
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(b8))))
	eG = int32(*(*int8)(unsafe.Add(a, uint32(eF)+uint32(_consts[49]))))
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(b8+1))))
	eI = int32(*(*int8)(unsafe.Add(a, uint32(eH)+uint32(_consts[49]))))
	b9 = eG<<4 | eI
	if b9 < 0 {
		e = Z
		goto a
	}
	*(*uint8)(unsafe.Add(a, uint32(aw))) = uint8(b9)
	ax = Z + 2
	if uint32(ax) < uint32(g) {
		aw = aw + 1
		Z = ax
		goto bf
	}
	e = ax
	goto a
a7:
	J = d
	q = at
	goto f
a8:
	b1 = d
	b2 = at
	b3 = g - 8
	goto bd
a9:
	F = bS
	G = 2
	Y = 0
	goto k
ba:
	e = 2
	goto a
bb:
	F = bY
	G = 6
	Y = 4
	goto k
bc:
	e = 6
	goto a
v:
	ay = aa
	cz = d
	cA = g - 8
	goto H
w:
	eJ = int32(*(*int8)(unsafe.Add(a, uint32(ca)+uint32(_consts[49]))))
	cb = eJ << 4
	goto x
y:
	ab = 0
	K = 2
	L = ce
	goto g
z:
	eL = int32(*(*int8)(unsafe.Add(a, uint32(cf)+uint32(_consts[49]))))
	cg = eL << 4
	goto A
B:
	ab = ck
	K = 4
	L = cl
	goto g
C:
	eN = int32(*(*int8)(unsafe.Add(a, uint32(cm)+uint32(_consts[49]))))
	cn = eN << 4
	goto D
E:
	ab = 4
	K = 6
	L = cs
	goto g
F:
	eP = int32(*(*int8)(unsafe.Add(a, uint32(ct)+uint32(_consts[49]))))
	cu = eP << 4
	goto G
J:
	eR = int32(*(*int8)(unsafe.Add(a, uint32(cB)+uint32(_consts[49]))))
	cC = eR << 12
	goto K
L:
	eS = int32(*(*int8)(unsafe.Add(a, uint32(cD)+uint32(_consts[49]))))
	cE = eS << 8
	goto M
N:
	eT = int32(*(*int8)(unsafe.Add(a, uint32(cF)+uint32(_consts[49]))))
	cG = eT << 4
	goto O
P:
	eU = int32(*(*int8)(unsafe.Add(a, uint32(cH)+uint32(_consts[49]))))
	cI = eU
	goto Q
R:
	eV = int32(*(*int8)(unsafe.Add(a, uint32(cK)+uint32(_consts[49]))))
	cL = eV << 12
	goto S
T:
	eW = int32(*(*int8)(unsafe.Add(a, uint32(cM)+uint32(_consts[49]))))
	cN = eW << 8
	goto U
V:
	eX = int32(*(*int8)(unsafe.Add(a, uint32(cO)+uint32(_consts[49]))))
	cP = eX << 4
	goto W
X:
	eY = int32(*(*int8)(unsafe.Add(a, uint32(cQ)+uint32(_consts[49]))))
	cR = eY
	goto Y
aa:
	eZ = int32(*(*int8)(unsafe.Add(a, uint32(cV)+uint32(_consts[49]))))
	cW = eZ << 4
	goto ab
ac:
	ah = 1
	goto h
ad:
	aC = aH
	goto ae
af:
	c0 = aC + e
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(c0)+1)))
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c0))))
	aD = e2
	af = e3
	goto ag
ah:
	c2 = aD
	goto ai
aj:
	c3 = aD
	goto ak
al:
	m.StepsLeft = b - 1
	Fn5443(m, P+-36)
	a = m.M
	b = m.StepsLeft
	c4 = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if c4 == 0 {
		j = s
		goto b
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if e7&1 == 0 {
		j = s
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, c4)
	a = m.M
	b = m.StepsLeft
	j = s
	goto b
l:
	*(*int32)(unsafe.Add(a, uint32(f))) = c8
	if uint32(r) < 256 {
		goto bg
	}
	c9 = 8541750
bh:
	m.StepsLeft = b - 1
	Fn5445(m, P+-36, c9, f)
	a = m.M
	b = m.StepsLeft
	goto m
am:
	c6 = 92
	if r == c6 {
		aE = c6
		goto an
	}
	*(*uint8)(unsafe.Add(a, uint32(t))) = uint8(r)
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(t)+1)) = uint8(e8)
	*(*int32)(unsafe.Add(a, uint32(f)+52)) = 1
	goto m
bg:
	c9 = 8541764
	goto bh
ao:
	ag = 0
	da = *(*int32)(unsafe.Add(a, uint32(f)+36))
	if da == ag {
		j = ag
		goto b
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(f)+40)))
	if fb&1 == 0 {
		j = ag
		goto b
	}
	m.StepsLeft = b - 1
	Fn6684(m, da)
	a = m.M
	b = m.StepsLeft
	j = ag
	goto b
ap:
	ah = 0
	goto h
}
func Fn6503(m *base.Module, l0 int32, l1 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var a3, hy, c, t, hz, av, O, P, e, hA, aw, Q, hB, ax, hC, R int32
	var ay, az, aA, cO, hD, hE, hF, hG, hH, cP, hI, w, cQ, a4, hJ, hK int32
	var hL, hM, hN, hO, a5, x, a6, cR, cS, S, cT, hP, hQ, h, hR, T int32
	var cU, a7, cV, aB, cW, cX, cY, cZ, a8, c0, c1, c2, hS, c3, c4, c5 int32
	var c6, c7, a9, ba, bb, c8, hT, c9, da, db, bc, bd, dc, hU, hV, dd int32
	var de, hW, hX, aC, hY, y, z, df, hZ, dg, aD, dh, h0, be, di, h1 int32
	var dj, dk, dl, h2, bf, dm, h3, dn, do, h4, h5, h6, h7, h8, bg, bh int32
	var h9, A, bi, ia, dp, dq, U, dr, ib, ic, id, ds, dt, du, V, dv int32
	var ie, ig, ih, dw, ii, bj, ij, B, bk, ik, dx, dy, W, dz, il, im int32
	var in, dA, dB, dC, X, dD, io, ip, iq, dE, dF, bl, dG, bm, bn, dH int32
	var aE, bo, dI, bp, bq, dJ, dK, dL, br, dM, dN, bs, dO, bt, bu, bv int32
	var ir, dP, dQ, aF, is, dR, dS, bw, bx, dT, Y, it, iu, i, iv, Z int32
	var dU, by, dV, aG, dW, dX, dY, dZ, bz, d0, d1, d2, iw, d3, d4, d5 int32
	var d6, d7, bA, bB, bC, d8, ix, d9, ea, eb, bD, bE, ec, iy, iz, ed int32
	var ee, iA, iB, aH, iC, C, D, ef, iD, eg, aI, eh, iE, bF, ei, iF int32
	var ej, ek, el, iG, bG, em, iH, en, eo, iI, iJ, iK, iL, iM, iN, ep int32
	var aa, iO, iP, j, iQ, ab, eq, bH, er, aJ, es, et, eu, ev, bI, ew int32
	var ex, ey, iR, ez, eA, eB, eC, eD, bJ, bK, bL, eE, iS, eF, eG, eH int32
	var bM, bN, eI, iT, iU, eJ, eK, iV, iW, aK, iX, eL, aL, ac, ad, iY int32
	var E, aM, iZ, eM, i0, eN, eO, i1, bO, eP, eQ, i2, eR, bP, eS, eT int32
	var eU, u, i3, aN, eV, eW, i4, eX, i5, eY, i6, eZ, e0, aO, i7, e1 int32
	var e2, e3, e4, v, e5, F, e6, G, e7, e8, bQ, bR, e9, bS, fa, fb int32
	var fc, fd, bT, fe, bU, ff, fg, bV, bW, fh, fi, fj, fk, p, f, d int32
	var bX, fl, fm, ae, i8, i9, k, ja, af, fn, bY, fo, aP, fp, fq, fr int32
	var fs, bZ, ft, fu, fv, jb, fw, fx, fy, fz, fA, b0, b1, b2, fB, jc int32
	var fC, fD, fE, b3, b4, fF, jd, je, fG, fH, jf, jg, aQ, jh, H, I int32
	var fI, ji, fJ, aR, fK, jj, b5, fL, jk, fM, fN, fO, jl, b6, fP, jm int32
	var fQ, fR, jn, jo, jp, jq, jr, b7, fS, b8, fT, ag, js, jt, l, ju int32
	var ah, fU, b9, fV, aS, fW, fX, fY, fZ, ca, f0, f1, f2, jv, f3, f4 int32
	var f5, f6, f7, cb, cc, cd, f8, jw, f9, ga, gb, ce, cf, gc, jx, jy int32
	var gd, ge, jz, jA, aT, jB, J, K, gf, jC, gg, aU, gh, jD, cg, gi int32
	var jE, gj, gk, gl, jF, ch, gm, jG, gn, gp, jH, jI, jJ, jK, jL, gq int32
	var ai, jM, jN, n, jO, aj, gr, ci, gs, aV, gt, gu, gv, gw, cj, gx int32
	var gy, gz, jP, gA, gB, gC, gD, gE, ck, cl, cm, gF, jQ, gG, gH, gI int32
	var cn, co, gJ, jR, jS, gK, gL, jT, jU, aW, jV, gM, g, jW, q, cp int32
	var gN, ak, jX, jY, cq, cr, jZ, j0, cs, al, j1, j2, j3, r, ct, gO int32
	var am, j4, j5, cu, cv, j6, j7, cw, an, j8, j9, gP, ao, ka, kb, o int32
	var kc, ap, gQ, cx, gR, aX, gS, gT, gU, gV, cy, gW, gX, gY, kd, gZ int32
	var g0, g1, g2, g3, cz, cA, cB, g4, ke, g5, g6, g7, cC, cD, g8, kf int32
	var kg, g9, ha, kh, ki, aY, kj, kk, kl, km, cE, cF, hb, hc, hd, kn int32
	var he, hf, ko, cG, kp, kq, kr, s, cH, ks, aZ, aq, ar, a0, kt, as int32
	var at, ku, a1, cI, kv, L, hg, cJ, kw, kx, ky, kz, kA, kB, hh, kC int32
	var kD, kE, kF, kG, kH, kI, hi, a2, N, au, kJ, hj, hk, hl, kK, kL int32
	var hm, hn, ho, kM, cK, kN, kO, kP, hp, hq, kQ, cL, kR, kS int32
	var cM, hr, kT, kU, kV, kW, kX, hs, ht, hu, hv, kY, kZ, k0, k1, k2 int64
	var k3, k4, k5, k6, cN, hw, k7, hx int64
	_, _, _, _, _, _, _, _, _, _ = hN, hY, iC, iX, jh, jB, jV, kj, kr, kL
	a3 = 0
	hy = m.G0
	c = hy - 80
	m.G0 = c
	t = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = t
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if t != 0 {
		goto K
	}
	av = a3
L:
	O = t + av<<2
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = O
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = O
	P = O + av*24
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = P
	e = l0 + 88
	if t == 0 {
		ax = O
		goto z
	}
	hA = *(*int32)(unsafe.Add(a, uint32(t)))
	if 1 < uint32(hA) {
		ax = O
		goto z
	}
	aw = t + 4
	Q = av<<2 + t + 24
M:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P) <= uint32(Q) {
		goto N
	}
	hB = *(*int32)(unsafe.Add(a, uint32(aw)))
	if uint32(hB) < 2 {
		aw = aw + 4
		Q = Q + 24
		goto M
	}
N:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aw
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = Q
	ax = Q
z:
	hC = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+36)) = uint16(hC)
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = e
	if ax == P {
		goto o
	}
	R = c - -64
	ay = ax
	az = a3
	aA = a3
O:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cO = *(*int32)(unsafe.Add(a, uint32(ay)+16))
	hD = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(hD)
	if cO == 0 {
		goto P
	}
	hF = *(*int32)(unsafe.Add(a, uint32(l1)))
	hG = *(*int32)(unsafe.Add(a, uint32(hF)+12))
	m.StepsLeft = b - 1
	hH = m.T0[hG].(func(*base.Module, int32, int32, int32) int32)(m, l1, ay+16, 8501147)
	a = m.M
	b = m.StepsLeft
	cP = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(cP)
	if hH == cP {
		goto Q
	}
	hI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w = hI
R:
	cM = *(*int64)(unsafe.Add(a, uint32(w)+8))
	cQ = *(*int32)(unsafe.Add(a, uint32(w)))
	a4 = *(*int32)(unsafe.Add(a, uint32(w)+4))
	hJ = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(hJ)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a4
	if a4 == 0 {
		goto S
	}
	hL = *(*int32)(unsafe.Add(a, uint32(l1)))
	hM = *(*int32)(unsafe.Add(a, uint32(hL)+8))
	m.StepsLeft = b - 1
	hN = m.T0[hM].(func(*base.Module, int32, int32, int32) int32)(m, l1, c+12, 8508297)
	a = m.M
	b = m.StepsLeft
	hO = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(hO)
	a5 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if a5 == a4 {
		aL = w
		ac = az
		ad = aA
		goto t
	}
	hr = *(*int64)(unsafe.Add(a, uint32(c)+16))
	*(*int64)(unsafe.Add(a, uint32(c)+40)) = hr
	x = base.I32_wrap_i64(hr)
	a6 = *(*int32)(unsafe.Add(a, uint32(x)+16))
	cR = 0
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = cR
	kT = *(*int64)(unsafe.Add(a, uint32(x)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = kT
	kU = *(*int64)(unsafe.Add(a, uint32(x)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = kU
	if a6 == cR {
		goto T
	}
	cS = a6 & -1048576
	S = *(*int32)(unsafe.Add(a, uint32(cS)))
	if S == 0 {
		goto c
	}
	cT = x + 16
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cT
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(S)+273)))
	if hP != 1 {
		goto c
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(S)+156))
	if cT == hQ {
		goto U
	}
	h = S + 128
	hR = *(*int32)(unsafe.Add(a, uint32(h)+12))
	if hR == 0 {
		goto c
	}
	T = *(*int32)(unsafe.Add(a, uint32(h)+8))
	cU = -2
	a7 = *(*int32)(unsafe.Add(a, uint32(c+76)))
	cV = a7 * -480352335
	if uint32(cV) <= 1 {
		goto V
	}
	aB = cV & cU
W:
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	cX = int32(uint32(aB) >> (uint(cW) % 32))
	cY = cX << 2
	cZ = T + cY
	a8 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if a8 == 0 {
		goto c
	}
	c0 = 32 - cW
	if T != 0 {
		goto X
	}
	c1 = 0
Y:
	c2 = T + c1<<2
	if aB == a8&-2 {
		goto Z
	}
aa:
	c3 = -1
	c4 = int32(int64(c3<<(uint(c0)%32)) ^ int64(c3))
	c5 = c4 & (cX + 1)
	c6 = T + c5<<2
	c7 = *(*int32)(unsafe.Add(a, uint32(c6)))
	if c7 == 0 {
		goto c
	}
	a9 = 2
	ba = c7
	bb = c5
	c8 = c6
ab:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aB == ba&-2 {
		goto ac
	}
ad:
	c9 = (a9 + bb) & c4
	da = T + c9<<2
	db = *(*int32)(unsafe.Add(a, uint32(da)))
	if db != 0 {
		a9 = a9 + 1
		ba = db
		bb = c9
		c8 = da
		goto ab
	}
c:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a6
	y = *(*int32)(unsafe.Add(a, uint32(cS)))
	if y == 0 {
		goto g
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = R
	z = y + 128
	df = c + 76
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(y)+273)))
	if hZ != 1 {
		goto g
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	aD = *(*int32)(unsafe.Add(a, uint32(y)+256))
	dh = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if dh != 0 {
		goto ae
	}
af:
	dl = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if dl != 0 {
		goto ag
	}
ah:
	h4 = *(*int32)(unsafe.Add(a, uint32(z)+28))
	if h4 != 0 {
		goto ai
	}
aj:
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = 0
	h6 = *(*int32)(unsafe.Add(a, uint32(df)))
	*(*int32)(unsafe.Add(a, uint32(z)+28)) = h6
	h7 = *(*int32)(unsafe.Add(a, uint32(z)+12))
	h8 = *(*int32)(unsafe.Add(a, uint32(z)+24))
	if uint32(h7) < uint32(h8) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, y, 20)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = a5
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = cM
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = cQ
	bj = c + 40
	ij = m.G0
	B = ij - 16
	m.G0 = B
	bk = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(bk))))
	if ik&1 != 0 {
		goto ak
	}
	dA = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = dA
	dB = *(*int32)(unsafe.Add(a, uint32(bj)))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)+16))
	if dC == dA {
		goto m
	}
	X = *(*int32)(unsafe.Add(a, uint32(dC&-1048576)))
	if X == 0 {
		goto m
	}
	dD = dB + 16
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = dD
	io = int32(*(*uint8)(unsafe.Add(a, uint32(X)+273)))
	if io != 1 {
		goto m
	}
	ip = *(*int32)(unsafe.Add(a, uint32(X)+156))
	if dD == ip {
		goto al
	}
	m.StepsLeft = b - 1
	Fn1413(m, X+128, B+12)
	a = m.M
	b = m.StepsLeft
m:
	iq = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = iq - 1
	m.G0 = B + 16
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	dF = 32 - dE
	bl = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	dG = -2
	bm = -1640531527
	bn = 5
	dH = (base.I32_rotl((base.I32_wrap_i64(int64(uint64(cM)>>32))^base.I32_rotl((base.I32_wrap_i64(cM)^base.I32_rotl(cQ*bm, bn))*bm, bn))*bm, bn) ^ a5) * -480352335
	if uint32(dH) <= 1 {
		goto am
	}
	aE = dH & dG
an:
	bo = int32(uint32(aE) >> (uint(dE) % 32))
	dI = 2
	bp = bl + bo<<(uint(dI)%32)
	bq = *(*int32)(unsafe.Add(a, uint32(bp)))
	if uint32(bq) < uint32(dI) {
		goto ao
	}
	dK = -1
	dL = bo
	br = 1
	dM = bp
	dN = bq
ap:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = 1
	*(*int32)(unsafe.Add(a, uint32(dM))) = dN | bs
	dO = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	bt = (dL + br) & int32(int64(dK<<(uint(dF)%32))^int64(dK))
	bu = dO + bt<<2
	bv = *(*int32)(unsafe.Add(a, uint32(bu)))
	if uint32(bs) < uint32(bv) {
		dL = bt
		br = br + bs
		dM = bu
		dN = bv
		goto ap
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	dP = bu
	dQ = bv
	aF = dO + int32(1)<<(uint(32-ir)%32)<<2 + bt*24
aq:
	if dQ == 1 {
		goto ar
	}
	dS = aE
as:
	*(*int32)(unsafe.Add(a, uint32(dP))) = dS
	kW = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(aF)+8)) = kW
	kX = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(aF))) = kX
	bw = *(*int32)(unsafe.Add(a, uint32(c)+64))
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	bx = aF + 16
	if bw != 0 {
		goto at
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = 0
A:
	iN = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	*(*int32)(unsafe.Add(a, uint32(l0)+108)) = iN + 1
	ep = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if ep == 0 {
		goto b
	}
	aa = *(*int32)(unsafe.Add(a, uint32(ep&-1048576)))
	if aa == 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = R
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+273)))
	if iO != 1 {
		goto b
	}
	iP = *(*int32)(unsafe.Add(a, uint32(aa)+156))
	if R == iP {
		goto au
	}
	j = aa + 128
	iQ = *(*int32)(unsafe.Add(a, uint32(j)+12))
	if iQ == 0 {
		goto b
	}
	ab = *(*int32)(unsafe.Add(a, uint32(j)+8))
	eq = -2
	bH = *(*int32)(unsafe.Add(a, uint32(c+76)))
	er = bH * -480352335
	if uint32(er) <= 1 {
		goto av
	}
	aJ = er & eq
aw:
	es = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	et = int32(uint32(aJ) >> (uint(es) % 32))
	eu = et << 2
	ev = ab + eu
	bI = *(*int32)(unsafe.Add(a, uint32(ev)))
	if bI == 0 {
		goto b
	}
	ew = 32 - es
	if ab != 0 {
		goto ax
	}
	ex = 0
ay:
	ey = ab + ex<<2
	if aJ == bI&-2 {
		goto az
	}
aA:
	ez = -1
	eA = int32(int64(ez<<(uint(ew)%32)) ^ int64(ez))
	eB = eA & (et + 1)
	eC = ab + eB<<2
	eD = *(*int32)(unsafe.Add(a, uint32(eC)))
	if eD == 0 {
		goto b
	}
	bJ = 2
	bK = eD
	bL = eB
	eE = eC
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aJ == bK&-2 {
		goto aC
	}
aD:
	eF = (bJ + bL) & eA
	eG = ab + eF<<2
	eH = *(*int32)(unsafe.Add(a, uint32(eG)))
	if eH != 0 {
		bJ = bJ + 1
		bK = eH
		bL = eF
		eE = eG
		goto aB
	}
b:
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+36)) = uint8(eL)
	aL = x
	ac = eL
	ad = aA
t:
	iY = *(*int32)(unsafe.Add(a, uint32(c)+20))
	E = aL + 24
	aM = iY + 4
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(P) <= uint32(E) {
		goto aF
	}
	iZ = *(*int32)(unsafe.Add(a, uint32(aM)))
	if uint32(iZ) < 2 {
		E = E + 24
		aM = aM + 4
		goto aE
	}
aF:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = aM
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = E
	if E != P {
		ay = E
		az = ac
		aA = ad
		goto O
	}
	if ac&1 == 0 {
		goto h
	}
	hs = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = hs + 256
	eM = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	eN = 32 - base.I32_wrap_i64(hs)&255
	eO = int32(1) << (uint(eN) % 32)
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if i1 != 0 {
		goto aG
	}
	bO = 0
aH:
	if uint32(eM+i0) < uint32(int32(uint32(bO*3)>>2)) {
		goto h
	}
	eP = 2
	if uint32(eM) < uint32(int32(uint32(bO)>>(uint(eP)%32))) {
		goto aI
	}
	eQ = eO
aJ:
	m.StepsLeft = b - 1
	i2 = Fn6506(m, e, eQ)
	a = m.M
	b = m.StepsLeft
	if i2 != 2 {
		goto h
	}
	eR = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = eR
	ht = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	*(*int64)(unsafe.Add(a, uint32(l0)+96)) = ht + 256
	bP = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if bP == eR {
		goto h
	}
	eS = 32 - base.I32_wrap_i64(ht)&255
	eT = int32(1) << (uint(eS) % 32)
	if 2 <= uint32(eS) {
		goto aK
	}
	e0 = eT
	aO = bP
aL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(aO)))
	*(*int32)(unsafe.Add(a, uint32(aO))) = i7 & -2
	e1 = e0 - 1
	if e1 != 0 {
		e0 = e1
		aO = aO + 4
		goto aL
	}
aM:
	e2 = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if e2 == 0 {
		goto h
	}
	hu = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	e3 = base.I32_wrap_i64(hu) & 255
	e4 = 32 - e3
	v = c - -64
	e5 = e3
	F = e2
	e6 = e4
	G = 0
	e7 = int32(1) << (uint(e4) % 32)
	hv = hu
aN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e8 = 2
	bQ = F + G<<(uint(e8)%32)
	bR = *(*int32)(unsafe.Add(a, uint32(bQ)))
	e9 = 0
	if base.B2i32(uint32(e8) <= uint32(bR))&base.B2i32(bR&1 == e9) == e9 {
		goto aO
	}
	bS = int32(uint32(bR) >> (uint(e5) % 32))
	fa = F + bS<<2
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	if fb&1 != 0 {
		goto aP
	}
	bV = bS
	bW = fa
	fh = fb
aQ:
	if bV == G {
		goto a
	}
	fi = 2
	fj = F + e7<<(uint(fi)%32)
	fk = 24
	p = fj + bV*fk
	f = fj + G*fk
	d = f + 16
	if uint32(fi) <= uint32(fh) {
		goto aR
	}
	k0 = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = k0
	k1 = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(p))) = k1
	b7 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fS = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fS
	b8 = p + 16
	if b7 == fS {
		goto aS
	}
	fT = b7 & -1048576
	ag = *(*int32)(unsafe.Add(a, uint32(fT)))
	if ag == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	js = int32(*(*uint8)(unsafe.Add(a, uint32(ag)+273)))
	if js != 1 {
		goto d
	}
	jt = *(*int32)(unsafe.Add(a, uint32(ag)+156))
	if d == jt {
		goto aT
	}
	l = ag + 128
	ju = *(*int32)(unsafe.Add(a, uint32(l)+12))
	if ju == 0 {
		goto d
	}
	ah = *(*int32)(unsafe.Add(a, uint32(l)+8))
	fU = -2
	b9 = *(*int32)(unsafe.Add(a, uint32(c+48)))
	fV = b9 * -480352335
	if uint32(fV) <= 1 {
		goto aU
	}
	aS = fV & fU
aV:
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	fX = int32(uint32(aS) >> (uint(fW) % 32))
	fY = fX << 2
	fZ = ah + fY
	ca = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if ca == 0 {
		goto d
	}
	f0 = 32 - fW
	if ah != 0 {
		goto aW
	}
	f1 = 0
aX:
	f2 = ah + f1<<2
	if aS == ca&-2 {
		goto aY
	}
aZ:
	f3 = -1
	f4 = int32(int64(f3<<(uint(f0)%32)) ^ int64(f3))
	f5 = f4 & (fX + 1)
	f6 = ah + f5<<2
	f7 = *(*int32)(unsafe.Add(a, uint32(f6)))
	if f7 == 0 {
		goto d
	}
	cb = 2
	cc = f7
	cd = f5
	f8 = f6
a0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aS == cc&-2 {
		goto a1
	}
a2:
	f9 = (cb + cd) & f4
	ga = ah + f9<<2
	gb = *(*int32)(unsafe.Add(a, uint32(ga)))
	if gb != 0 {
		cb = cb + 1
		cc = gb
		cd = f9
		f8 = ga
		goto a0
	}
d:
	*(*int32)(unsafe.Add(a, uint32(b8))) = b7
	J = *(*int32)(unsafe.Add(a, uint32(fT)))
	if J == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = b8
	K = J + 128
	gf = c + 48
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(J)+273)))
	if jC != 1 {
		goto i
	}
	gg = *(*int32)(unsafe.Add(a, uint32(gf)))
	aU = *(*int32)(unsafe.Add(a, uint32(J)+256))
	gh = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	if gh != 0 {
		goto a3
	}
a4:
	gl = *(*int32)(unsafe.Add(a, uint32(aU)+84))
	if gl != 0 {
		goto a5
	}
a6:
	jH = *(*int32)(unsafe.Add(a, uint32(K)+28))
	if jH != 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = 0
	jJ = *(*int32)(unsafe.Add(a, uint32(gf)))
	*(*int32)(unsafe.Add(a, uint32(K)+28)) = jJ
	jK = *(*int32)(unsafe.Add(a, uint32(K)+12))
	jL = *(*int32)(unsafe.Add(a, uint32(K)+24))
	if uint32(jK) < uint32(jL) {
		goto i
	}
	m.StepsLeft = b - 1
	Fn3388(m, J, 20)
	a = m.M
	b = m.StepsLeft
i:
	gq = *(*int32)(unsafe.Add(a, uint32(d)))
	if gq == 0 {
		goto a
	}
	ai = *(*int32)(unsafe.Add(a, uint32(gq&-1048576)))
	if ai == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = d
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(ai)+273)))
	if jM != 1 {
		goto a
	}
	jN = *(*int32)(unsafe.Add(a, uint32(ai)+156))
	if d == jN {
		goto a9
	}
	n = ai + 128
	jO = *(*int32)(unsafe.Add(a, uint32(n)+12))
	if jO == 0 {
		goto a
	}
	aj = *(*int32)(unsafe.Add(a, uint32(n)+8))
	gr = -2
	ci = *(*int32)(unsafe.Add(a, uint32(c+48)))
	gs = ci * -480352335
	if uint32(gs) <= 1 {
		goto ba
	}
	aV = gs & gr
bb:
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	gu = int32(uint32(aV) >> (uint(gt) % 32))
	gv = gu << 2
	gw = aj + gv
	cj = *(*int32)(unsafe.Add(a, uint32(gw)))
	if cj == 0 {
		goto a
	}
	gx = 32 - gt
	if aj != 0 {
		goto bc
	}
	gy = 0
bd:
	gz = aj + gy<<2
	if aV == cj&-2 {
		goto be
	}
bf:
	gA = -1
	gB = int32(int64(gA<<(uint(gx)%32)) ^ int64(gA))
	gC = gB & (gu + 1)
	gD = aj + gC<<2
	gE = *(*int32)(unsafe.Add(a, uint32(gD)))
	if gE == 0 {
		goto a
	}
	ck = 2
	cl = gE
	cm = gC
	gF = gD
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aV == cl&-2 {
		goto bh
	}
bi:
	gG = (ck + cm) & gB
	gH = aj + gG<<2
	gI = *(*int32)(unsafe.Add(a, uint32(gH)))
	if gI != 0 {
		ck = ck + 1
		cl = gI
		cm = gG
		gF = gH
		goto bg
	}
a:
	kk = *(*int32)(unsafe.Add(a, uint32(bQ)))
	kl = *(*int32)(unsafe.Add(a, uint32(bW)))
	*(*int32)(unsafe.Add(a, uint32(bQ))) = kl
	*(*int32)(unsafe.Add(a, uint32(bW))) = kk | 1
	k6 = *(*int64)(unsafe.Add(a, uint32(l0)+96))
	km = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	cE = km
	cF = G
	cN = k6
bj:
	if cE == 0 {
		goto h
	}
	hb = base.I32_wrap_i64(cN) & 255
	hc = 32 - hb
	hd = int32(1) << (uint(hc) % 32)
	if uint32(cF) < uint32(hd) {
		e5 = hb
		F = cE
		e6 = hc
		G = cF
		e7 = hd
		hv = cN
		goto aN
	}
h:
	if ad == 0 {
		goto o
	}
	kn = *(*int32)(unsafe.Add(a, uint32(l0)+108))
	he = kn << 2
	if 12 <= uint32(he) {
		goto bk
	}
	cG = 4
bl:
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+104))
	if kp == 0 {
		goto o
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+96)))
	if int32(uint32(cG)>>(uint(32-kq)%32)) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	kr = Fn6506(m, e, cG)
	a = m.M
	b = m.StepsLeft
o:
	s = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = s
	cH = 0
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if s != 0 {
		goto bm
	}
	aZ = cH
bn:
	aq = s + aZ<<2
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = aq
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = aq
	ar = aq + aZ*24
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = ar
	a0 = l0 + 120
	if s == 0 {
		goto bo
	}
	kt = *(*int32)(unsafe.Add(a, uint32(s)))
	if 1 < uint32(kt) {
		a1 = aq
		cI = s
		goto B
	}
	as = s + 4
	at = aZ<<2 + s + 24
bp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(ar) <= uint32(at) {
		goto bq
	}
	ku = *(*int32)(unsafe.Add(a, uint32(as)))
	if uint32(ku) < 2 {
		as = as + 4
		at = at + 24
		goto bp
	}
bq:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = as
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = at
	a1 = at
	cI = as
B:
	kv = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+68)) = uint16(kv)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = a0
	if a1 != ar {
		goto br
	}
	hj = cH
bs:
	hk = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	if hk == 0 {
		goto bt
	}
	hn = hk << 2
	if 12 <= uint32(hn) {
		goto bu
	}
	cK = 4
bv:
	kN = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if kN == 0 {
		goto u
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if int32(uint32(cK)>>(uint(32-kO)%32)) != 0 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn6508(m, a0, cK)
	a = m.M
	b = m.StepsLeft
u:
	if hj&1 == 0 {
		goto v
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+140))
	hp = kP << 2
	if 12 <= uint32(hp) {
		goto bw
	}
	cL = 4
bx:
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if kR == 0 {
		goto v
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+128)))
	if int32(uint32(cL)>>(uint(32-kS)%32)) != 0 {
		goto v
	}
	m.StepsLeft = b - 1
	Fn6508(m, a0, cL)
	a = m.M
	b = m.StepsLeft
v:
	m.G0 = c + 80
	m.StepsLeft = b
	return
K:
	av = int32(1) << (uint(32-hz) % 32)
	goto L
T:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	goto g
Q:
	bg = 16
	kV = *(*int64)(unsafe.Add(a, uint32(cO+bg)))
	*(*uint32)(unsafe.Add(a, uint32(c)+48)) = uint32(kV)
	m.StepsLeft = b - 1
	Fn6504(m, l0+120, c+48)
	a = m.M
	b = m.StepsLeft
	bh = c + bg
	h9 = m.G0
	A = h9 - bg
	m.G0 = A
	bi = *(*int32)(unsafe.Add(a, uint32(bh)+4))
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	if ia&1 != 0 {
		goto by
	}
	ds = 0
	*(*int32)(unsafe.Add(a, uint32(bi))) = ds
	dt = *(*int32)(unsafe.Add(a, uint32(bh)))
	du = *(*int32)(unsafe.Add(a, uint32(dt)+16))
	if du == ds {
		goto n
	}
	V = *(*int32)(unsafe.Add(a, uint32(du&-1048576)))
	if V == 0 {
		goto n
	}
	dv = dt + 16
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = dv
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(V)+273)))
	if ie != 1 {
		goto n
	}
	ig = *(*int32)(unsafe.Add(a, uint32(V)+156))
	if dv == ig {
		goto bz
	}
	m.StepsLeft = b - 1
	Fn1413(m, V+128, A+12)
	a = m.M
	b = m.StepsLeft
n:
	ih = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = ih - 1
	m.G0 = A + 16
	dw = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+37)) = uint8(dw)
	ii = *(*int32)(unsafe.Add(a, uint32(c)+16))
	aL = ii
	ac = az
	ad = dw
	goto t
P:
	hE = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(hE)
	w = ay
	goto R
S:
	hK = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(hK)
	aL = w
	ac = az
	ad = aA
	goto t
U:
	*(*int32)(unsafe.Add(a, uint32(S)+156)) = 0
	goto c
V:
	aB = cU
	goto W
X:
	c1 = int32(1) << (uint(c0) % 32)
	goto Y
C:
	if uint32(bc) < 2 {
		goto c
	}
	if bc&1 != 0 {
		goto bA
	}
	*(*int32)(unsafe.Add(a, uint32(bd))) = 0
bB:
	hV = *(*int32)(unsafe.Add(a, uint32(h)+12))
	dd = 1
	de = hV - dd
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = de
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(h))))
	hX = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if hX != 0 {
		goto bC
	}
	aC = 0
bD:
	if base.B2i32(uint32(aC) < 5)|base.B2i32(uint32(int32(uint32(aC)>>2)) < uint32(de)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	hY = Fn1135(m, h, int32(uint32(aC)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
Z:
	hS = *(*int32)(unsafe.Add(a, uint32(cY+c2)))
	if hS == a7 {
		bc = a8
		bd = cZ
		goto C
	}
	goto aa
ac:
	hT = *(*int32)(unsafe.Add(a, uint32(c2+bb<<2)))
	if hT == a7 {
		bc = ba
		bd = c8
		goto C
	}
	goto ad
bA:
	dc = 1
	*(*int32)(unsafe.Add(a, uint32(bd))) = dc
	hU = *(*int32)(unsafe.Add(a, uint32(h)+16))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = hU + dc
	goto bB
bC:
	aC = dd << (uint(32-hW) % 32)
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	h0 = *(*int32)(unsafe.Add(a, uint32(aD)+8))
	be = h0
	di = dh << 2
bF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(be)))
	if uint32(dg-h1) <= 1048575 {
		goto g
	}
	dj = 4
	dk = di - dj
	if dk != 0 {
		be = be + dj
		di = dk
		goto bF
	}
	goto af
ag:
	h2 = *(*int32)(unsafe.Add(a, uint32(aD)+80))
	bf = h2
	dm = dl << 2
bG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(bf)))
	if uint32(dg-h3) <= 1048575 {
		goto g
	}
	dn = 4
	do = dm - dn
	if do != 0 {
		bf = bf + dn
		dm = do
		goto bG
	}
	goto ah
ai:
	m.StepsLeft = b - 1
	h5 = Fn1535(m, z, y+156)
	a = m.M
	b = m.StepsLeft
	if h5 == 0 {
		goto bE
	}
	goto aj
by:
	*(*int32)(unsafe.Add(a, uint32(bi))) = 1
	dp = *(*int32)(unsafe.Add(a, uint32(bh)))
	dq = *(*int32)(unsafe.Add(a, uint32(dp)+16))
	if dq == 0 {
		goto p
	}
	U = *(*int32)(unsafe.Add(a, uint32(dq&-1048576)))
	if U == 0 {
		goto p
	}
	dr = dp + 16
	*(*int32)(unsafe.Add(a, uint32(A)+8)) = dr
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(U)+273)))
	if ib != 1 {
		goto p
	}
	ic = *(*int32)(unsafe.Add(a, uint32(U)+156))
	if dr == ic {
		goto bH
	}
	m.StepsLeft = b - 1
	Fn1413(m, U+128, A+8)
	a = m.M
	b = m.StepsLeft
p:
	id = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = id + 1
	goto n
bH:
	*(*int32)(unsafe.Add(a, uint32(U)+156)) = 0
	goto p
bz:
	*(*int32)(unsafe.Add(a, uint32(V)+156)) = 0
	goto n
ak:
	*(*int32)(unsafe.Add(a, uint32(bk))) = 1
	dx = *(*int32)(unsafe.Add(a, uint32(bj)))
	dy = *(*int32)(unsafe.Add(a, uint32(dx)+16))
	if dy == 0 {
		goto q
	}
	W = *(*int32)(unsafe.Add(a, uint32(dy&-1048576)))
	if W == 0 {
		goto q
	}
	dz = dx + 16
	*(*int32)(unsafe.Add(a, uint32(B)+8)) = dz
	il = int32(*(*uint8)(unsafe.Add(a, uint32(W)+273)))
	if il != 1 {
		goto q
	}
	im = *(*int32)(unsafe.Add(a, uint32(W)+156))
	if dz == im {
		goto bI
	}
	m.StepsLeft = b - 1
	Fn1413(m, W+128, B+8)
	a = m.M
	b = m.StepsLeft
q:
	in = *(*int32)(unsafe.Add(a, uint32(e)+24))
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = in + 1
	goto m
bI:
	*(*int32)(unsafe.Add(a, uint32(W)+156)) = 0
	goto q
al:
	*(*int32)(unsafe.Add(a, uint32(X)+156)) = 0
	goto m
am:
	aE = dG
	goto an
ao:
	if bl != 0 {
		goto bJ
	}
	dJ = 0
bK:
	dP = bp
	dQ = bq
	aF = bl + dJ<<2 + bo*24
	goto aq
bJ:
	dJ = int32(1) << (uint(dF) % 32)
	goto bK
ar:
	is = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	dR = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+112)) = is - dR
	dS = aE | dR
	goto as
at:
	dT = bw & -1048576
	Y = *(*int32)(unsafe.Add(a, uint32(dT)))
	if Y == 0 {
		goto e
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = R
	it = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+273)))
	if it != 1 {
		goto e
	}
	iu = *(*int32)(unsafe.Add(a, uint32(Y)+156))
	if R == iu {
		goto bL
	}
	i = Y + 128
	iv = *(*int32)(unsafe.Add(a, uint32(i)+12))
	if iv == 0 {
		goto e
	}
	Z = *(*int32)(unsafe.Add(a, uint32(i)+8))
	dU = -2
	by = *(*int32)(unsafe.Add(a, uint32(c+76)))
	dV = by * -480352335
	if uint32(dV) <= 1 {
		goto bM
	}
	aG = dV & dU
bN:
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	dX = int32(uint32(aG) >> (uint(dW) % 32))
	dY = dX << 2
	dZ = Z + dY
	bz = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if bz == 0 {
		goto e
	}
	d0 = 32 - dW
	if Z != 0 {
		goto bO
	}
	d1 = 0
bP:
	d2 = Z + d1<<2
	if aG == bz&-2 {
		goto bQ
	}
bR:
	d3 = -1
	d4 = int32(int64(d3<<(uint(d0)%32)) ^ int64(d3))
	d5 = d4 & (dX + 1)
	d6 = Z + d5<<2
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if d7 == 0 {
		goto e
	}
	bA = 2
	bB = d7
	bC = d5
	d8 = d6
bS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aG == bB&-2 {
		goto bT
	}
bU:
	d9 = (bA + bC) & d4
	ea = Z + d9<<2
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if eb != 0 {
		bA = bA + 1
		bB = eb
		bC = d9
		d8 = ea
		goto bS
	}
e:
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw
	C = *(*int32)(unsafe.Add(a, uint32(dT)))
	if C == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bx
	D = C + 128
	ef = c + 76
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(C)+273)))
	if iD != 1 {
		goto r
	}
	eg = *(*int32)(unsafe.Add(a, uint32(ef)))
	aI = *(*int32)(unsafe.Add(a, uint32(C)+256))
	eh = *(*int32)(unsafe.Add(a, uint32(aI)+12))
	if eh != 0 {
		goto bV
	}
bW:
	el = *(*int32)(unsafe.Add(a, uint32(aI)+84))
	if el != 0 {
		goto bX
	}
bY:
	iI = *(*int32)(unsafe.Add(a, uint32(D)+28))
	if iI != 0 {
		goto bZ
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = 0
	iK = *(*int32)(unsafe.Add(a, uint32(ef)))
	*(*int32)(unsafe.Add(a, uint32(D)+28)) = iK
	iL = *(*int32)(unsafe.Add(a, uint32(D)+12))
	iM = *(*int32)(unsafe.Add(a, uint32(D)+24))
	if uint32(iL) < uint32(iM) {
		goto r
	}
	m.StepsLeft = b - 1
	Fn3388(m, C, 20)
	a = m.M
	b = m.StepsLeft
r:
	goto A
bL:
	*(*int32)(unsafe.Add(a, uint32(Y)+156)) = 0
	goto e
bM:
	aG = dU
	goto bN
bO:
	d1 = int32(1) << (uint(d0) % 32)
	goto bP
D:
	if uint32(bD) < 2 {
		goto e
	}
	if bD&1 != 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(bE))) = 0
b2:
	iz = *(*int32)(unsafe.Add(a, uint32(i)+12))
	ed = 1
	ee = iz - ed
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = ee
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	iB = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if iB != 0 {
		goto b3
	}
	aH = 0
b4:
	if base.B2i32(uint32(aH) < 5)|base.B2i32(uint32(int32(uint32(aH)>>2)) < uint32(ee)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	iC = Fn1135(m, i, int32(uint32(aH)>>1))
	a = m.M
	b = m.StepsLeft
	goto e
bQ:
	iw = *(*int32)(unsafe.Add(a, uint32(dY+d2)))
	if iw == by {
		bD = bz
		bE = dZ
		goto D
	}
	goto bR
bT:
	ix = *(*int32)(unsafe.Add(a, uint32(d2+bC<<2)))
	if ix == by {
		bD = bB
		bE = d8
		goto D
	}
	goto bU
b1:
	ec = 1
	*(*int32)(unsafe.Add(a, uint32(bE))) = ec
	iy = *(*int32)(unsafe.Add(a, uint32(i)+16))
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = iy + ec
	goto b2
b3:
	aH = ed << (uint(32-iA) % 32)
	goto b4
b5:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
bV:
	iE = *(*int32)(unsafe.Add(a, uint32(aI)+8))
	bF = iE
	ei = eh << 2
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iF = *(*int32)(unsafe.Add(a, uint32(bF)))
	if uint32(eg-iF) <= 1048575 {
		goto r
	}
	ej = 4
	ek = ei - ej
	if ek != 0 {
		bF = bF + ej
		ei = ek
		goto b6
	}
	goto bW
bX:
	iG = *(*int32)(unsafe.Add(a, uint32(aI)+80))
	bG = iG
	em = el << 2
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iH = *(*int32)(unsafe.Add(a, uint32(bG)))
	if uint32(eg-iH) <= 1048575 {
		goto r
	}
	en = 4
	eo = em - en
	if eo != 0 {
		bG = bG + en
		em = eo
		goto b7
	}
	goto bY
bZ:
	m.StepsLeft = b - 1
	iJ = Fn1535(m, D, C+156)
	a = m.M
	b = m.StepsLeft
	if iJ == 0 {
		goto b5
	}
	goto b0
au:
	*(*int32)(unsafe.Add(a, uint32(aa)+156)) = 0
	goto b
av:
	aJ = eq
	goto aw
ax:
	ex = int32(1) << (uint(ew) % 32)
	goto ay
E:
	if uint32(bM) < 2 {
		goto b
	}
	if bM&1 != 0 {
		goto b8
	}
	*(*int32)(unsafe.Add(a, uint32(bN))) = 0
b9:
	iU = *(*int32)(unsafe.Add(a, uint32(j)+12))
	eJ = 1
	eK = iU - eJ
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = eK
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	iW = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if iW != 0 {
		goto ca
	}
	aK = 0
cb:
	if base.B2i32(uint32(aK) < 5)|base.B2i32(uint32(int32(uint32(aK)>>2)) < uint32(eK)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	iX = Fn1135(m, j, int32(uint32(aK)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
az:
	iR = *(*int32)(unsafe.Add(a, uint32(eu+ey)))
	if iR == bH {
		bM = bI
		bN = ev
		goto E
	}
	goto aA
aC:
	iS = *(*int32)(unsafe.Add(a, uint32(ey+bL<<2)))
	if iS == bH {
		bM = bK
		bN = eE
		goto E
	}
	goto aD
b8:
	eI = 1
	*(*int32)(unsafe.Add(a, uint32(bN))) = eI
	iT = *(*int32)(unsafe.Add(a, uint32(j)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = iT + eI
	goto b9
ca:
	aK = eJ << (uint(32-iV) % 32)
	goto cb
aG:
	bO = eO
	goto aH
aI:
	eQ = eP << (uint(eN) % 32)
	goto aJ
aK:
	eU = eT & -4
	u = bP
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(u)))
	aN = -2
	*(*int32)(unsafe.Add(a, uint32(u))) = i3 & aN
	eV = 4
	eW = u + eV
	i4 = *(*int32)(unsafe.Add(a, uint32(eW)))
	*(*int32)(unsafe.Add(a, uint32(eW))) = i4 & aN
	eX = u + 8
	i5 = *(*int32)(unsafe.Add(a, uint32(eX)))
	*(*int32)(unsafe.Add(a, uint32(eX))) = i5 & aN
	eY = u + 12
	i6 = *(*int32)(unsafe.Add(a, uint32(eY)))
	*(*int32)(unsafe.Add(a, uint32(eY))) = i6 & aN
	eZ = eU - eV
	if eZ != 0 {
		eU = eZ
		u = u + 16
		goto cc
	}
	goto aM
aO:
	cE = F
	cF = G + 1
	cN = hv
	goto bj
aP:
	fc = -1
	fd = bS
	bT = 1
cd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fe = 1
	bU = (fd + bT) & int32(int64(fc<<(uint(e6)%32))^int64(fc))
	ff = F + bU<<2
	fg = *(*int32)(unsafe.Add(a, uint32(ff)))
	if fg&fe != 0 {
		fd = bU
		bT = bT + fe
		goto cd
	}
	bV = bU
	bW = ff
	fh = fg
	goto aQ
w:
	k2 = *(*int64)(unsafe.Add(a, uint32(p)+8))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = k2
	k3 = *(*int64)(unsafe.Add(a, uint32(p)))
	*(*int64)(unsafe.Add(a, uint32(f))) = k3
	gM = 16
	g = p + gM
	jW = m.G0
	q = jW - gM
	m.G0 = q
	cp = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	if cp != 0 {
		goto ce
	}
	j0 = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = 0
	cs = j0
cf:
	if cs == 0 {
		goto j
	}
	al = *(*int32)(unsafe.Add(a, uint32(cs&-1048576)))
	if al == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = d
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(al)+273)))
	if j1 != 1 {
		goto j
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(al)+156))
	if d == j2 {
		goto cg
	}
	m.StepsLeft = b - 1
	Fn1413(m, al+128, q+12)
	a = m.M
	b = m.StepsLeft
j:
	m.G0 = q + 16
	k4 = *(*int64)(unsafe.Add(a, uint32(c)+56))
	*(*int64)(unsafe.Add(a, uint32(p)+8)) = k4
	k5 = *(*int64)(unsafe.Add(a, uint32(c)+48))
	*(*int64)(unsafe.Add(a, uint32(p))) = k5
	j3 = m.G0
	r = j3 - 16
	m.G0 = r
	ct = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*int32)(unsafe.Add(a, uint32(v))) = 0
	if ct != 0 {
		goto ch
	}
	j7 = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = 0
	cw = j7
ci:
	if cw == 0 {
		goto k
	}
	an = *(*int32)(unsafe.Add(a, uint32(cw&-1048576)))
	if an == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = g
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(an)+273)))
	if j8 != 1 {
		goto k
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(an)+156))
	if g == j9 {
		goto cj
	}
	m.StepsLeft = b - 1
	Fn1413(m, an+128, r+12)
	a = m.M
	b = m.StepsLeft
k:
	m.G0 = r + 16
	gP = *(*int32)(unsafe.Add(a, uint32(c)+64))
	if gP == 0 {
		goto a
	}
	ao = *(*int32)(unsafe.Add(a, uint32(gP&-1048576)))
	if ao == 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(ao)+273)))
	if ka != 1 {
		goto a
	}
	kb = *(*int32)(unsafe.Add(a, uint32(ao)+156))
	if v == kb {
		goto ck
	}
	o = ao + 128
	kc = *(*int32)(unsafe.Add(a, uint32(o)+12))
	if kc == 0 {
		goto l
	}
	ap = *(*int32)(unsafe.Add(a, uint32(o)+8))
	gQ = -2
	cx = *(*int32)(unsafe.Add(a, uint32(c+40)))
	gR = cx * -480352335
	if uint32(gR) <= 1 {
		goto cl
	}
	aX = gR & gQ
cm:
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	gT = int32(uint32(aX) >> (uint(gS) % 32))
	gU = gT << 2
	gV = ap + gU
	cy = *(*int32)(unsafe.Add(a, uint32(gV)))
	if cy == 0 {
		goto l
	}
	gW = 32 - gS
	if ap != 0 {
		goto cn
	}
	gX = 0
co:
	gY = ap + gX<<2
	if aX == cy&-2 {
		goto cp
	}
cq:
	gZ = -1
	g0 = int32(int64(gZ<<(uint(gW)%32)) ^ int64(gZ))
	g1 = g0 & (gT + 1)
	g2 = ap + g1<<2
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	if g3 == 0 {
		goto l
	}
	cz = 2
	cA = g3
	cB = g1
	g4 = g2
cr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aX == cA&-2 {
		goto cs
	}
ct:
	g5 = (cz + cB) & g0
	g6 = ap + g5<<2
	g7 = *(*int32)(unsafe.Add(a, uint32(g6)))
	if g7 != 0 {
		cz = cz + 1
		cA = g7
		cB = g5
		g4 = g6
		goto cr
	}
l:
	goto a
aS:
	*(*int32)(unsafe.Add(a, uint32(b8))) = 0
	goto i
cu:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = 0
	goto w
aR:
	kY = *(*int64)(unsafe.Add(a, uint32(f)+8))
	*(*int64)(unsafe.Add(a, uint32(c)+56)) = kY
	kZ = *(*int64)(unsafe.Add(a, uint32(f)))
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = kZ
	bX = *(*int32)(unsafe.Add(a, uint32(f)+16))
	fl = 0
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fl
	if bX == fl {
		goto cu
	}
	fm = bX & -1048576
	ae = *(*int32)(unsafe.Add(a, uint32(fm)))
	if ae == 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = d
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(ae)+273)))
	if i8 != 1 {
		goto f
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(ae)+156))
	if d == i9 {
		goto cv
	}
	k = ae + 128
	ja = *(*int32)(unsafe.Add(a, uint32(k)+12))
	if ja == 0 {
		goto f
	}
	af = *(*int32)(unsafe.Add(a, uint32(k)+8))
	fn = -2
	bY = *(*int32)(unsafe.Add(a, uint32(c+40)))
	fo = bY * -480352335
	if uint32(fo) <= 1 {
		goto cw
	}
	aP = fo & fn
cx:
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	fq = int32(uint32(aP) >> (uint(fp) % 32))
	fr = fq << 2
	fs = af + fr
	bZ = *(*int32)(unsafe.Add(a, uint32(fs)))
	if bZ == 0 {
		goto f
	}
	ft = 32 - fp
	if af != 0 {
		goto cy
	}
	fu = 0
cz:
	fv = af + fu<<2
	if aP == bZ&-2 {
		goto cA
	}
cB:
	fw = -1
	fx = int32(int64(fw<<(uint(ft)%32)) ^ int64(fw))
	fy = fx & (fq + 1)
	fz = af + fy<<2
	fA = *(*int32)(unsafe.Add(a, uint32(fz)))
	if fA == 0 {
		goto f
	}
	b0 = 2
	b1 = fA
	b2 = fy
	fB = fz
cC:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aP == b1&-2 {
		goto cD
	}
cE:
	fC = (b0 + b2) & fx
	fD = af + fC<<2
	fE = *(*int32)(unsafe.Add(a, uint32(fD)))
	if fE != 0 {
		b0 = b0 + 1
		b1 = fE
		b2 = fC
		fB = fD
		goto cC
	}
f:
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = bX
	H = *(*int32)(unsafe.Add(a, uint32(fm)))
	if H == 0 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = v
	I = H + 128
	fI = c + 40
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(H)+273)))
	if ji != 1 {
		goto s
	}
	fJ = *(*int32)(unsafe.Add(a, uint32(fI)))
	aR = *(*int32)(unsafe.Add(a, uint32(H)+256))
	fK = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if fK != 0 {
		goto cF
	}
cG:
	fO = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	if fO != 0 {
		goto cH
	}
cI:
	jn = *(*int32)(unsafe.Add(a, uint32(I)+28))
	if jn != 0 {
		goto cJ
	}
cK:
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = 0
	jp = *(*int32)(unsafe.Add(a, uint32(fI)))
	*(*int32)(unsafe.Add(a, uint32(I)+28)) = jp
	jq = *(*int32)(unsafe.Add(a, uint32(I)+12))
	jr = *(*int32)(unsafe.Add(a, uint32(I)+24))
	if uint32(jq) < uint32(jr) {
		goto s
	}
	m.StepsLeft = b - 1
	Fn3388(m, H, 20)
	a = m.M
	b = m.StepsLeft
s:
	goto w
cv:
	*(*int32)(unsafe.Add(a, uint32(ae)+156)) = 0
	goto f
cw:
	aP = fn
	goto cx
cy:
	fu = int32(1) << (uint(ft) % 32)
	goto cz
F:
	if uint32(b3) < 2 {
		goto f
	}
	if b3&1 != 0 {
		goto cL
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
cM:
	je = *(*int32)(unsafe.Add(a, uint32(k)+12))
	fG = 1
	fH = je - fG
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = fH
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	jg = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if jg != 0 {
		goto cN
	}
	aQ = 0
cO:
	if base.B2i32(uint32(aQ) < 5)|base.B2i32(uint32(int32(uint32(aQ)>>2)) < uint32(fH)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	jh = Fn1135(m, k, int32(uint32(aQ)>>1))
	a = m.M
	b = m.StepsLeft
	goto f
cA:
	jb = *(*int32)(unsafe.Add(a, uint32(fr+fv)))
	if jb == bY {
		b3 = bZ
		b4 = fs
		goto F
	}
	goto cB
cD:
	jc = *(*int32)(unsafe.Add(a, uint32(fv+b2<<2)))
	if jc == bY {
		b3 = b1
		b4 = fB
		goto F
	}
	goto cE
cL:
	fF = 1
	*(*int32)(unsafe.Add(a, uint32(b4))) = fF
	jd = *(*int32)(unsafe.Add(a, uint32(k)+16))
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = jd + fF
	goto cM
cN:
	aQ = fG << (uint(32-jf) % 32)
	goto cO
cP:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cF:
	jj = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	b5 = jj
	fL = fK << 2
cQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jk = *(*int32)(unsafe.Add(a, uint32(b5)))
	if uint32(fJ-jk) <= 1048575 {
		goto s
	}
	fM = 4
	fN = fL - fM
	if fN != 0 {
		b5 = b5 + fM
		fL = fN
		goto cQ
	}
	goto cG
cH:
	jl = *(*int32)(unsafe.Add(a, uint32(aR)+80))
	b6 = jl
	fP = fO << 2
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = *(*int32)(unsafe.Add(a, uint32(b6)))
	if uint32(fJ-jm) <= 1048575 {
		goto s
	}
	fQ = 4
	fR = fP - fQ
	if fR != 0 {
		b6 = b6 + fQ
		fP = fR
		goto cR
	}
	goto cI
cJ:
	m.StepsLeft = b - 1
	jo = Fn1535(m, I, H+156)
	a = m.M
	b = m.StepsLeft
	if jo == 0 {
		goto cP
	}
	goto cK
aT:
	*(*int32)(unsafe.Add(a, uint32(ag)+156)) = 0
	goto d
aU:
	aS = fU
	goto aV
aW:
	f1 = int32(1) << (uint(f0) % 32)
	goto aX
G:
	if uint32(ce) < 2 {
		goto d
	}
	if ce&1 != 0 {
		goto cS
	}
	*(*int32)(unsafe.Add(a, uint32(cf))) = 0
cT:
	jy = *(*int32)(unsafe.Add(a, uint32(l)+12))
	gd = 1
	ge = jy - gd
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = ge
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	jA = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if jA != 0 {
		goto cU
	}
	aT = 0
cV:
	if base.B2i32(uint32(aT) < 5)|base.B2i32(uint32(int32(uint32(aT)>>2)) < uint32(ge)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	jB = Fn1135(m, l, int32(uint32(aT)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
aY:
	jv = *(*int32)(unsafe.Add(a, uint32(fY+f2)))
	if jv == b9 {
		ce = ca
		cf = fZ
		goto G
	}
	goto aZ
a1:
	jw = *(*int32)(unsafe.Add(a, uint32(f2+cd<<2)))
	if jw == b9 {
		ce = cc
		cf = f8
		goto G
	}
	goto a2
cS:
	gc = 1
	*(*int32)(unsafe.Add(a, uint32(cf))) = gc
	jx = *(*int32)(unsafe.Add(a, uint32(l)+16))
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = jx + gc
	goto cT
cU:
	aT = gd << (uint(32-jz) % 32)
	goto cV
cW:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a3:
	jD = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	cg = jD
	gi = gh << 2
cX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jE = *(*int32)(unsafe.Add(a, uint32(cg)))
	if uint32(gg-jE) <= 1048575 {
		goto i
	}
	gj = 4
	gk = gi - gj
	if gk != 0 {
		cg = cg + gj
		gi = gk
		goto cX
	}
	goto a4
a5:
	jF = *(*int32)(unsafe.Add(a, uint32(aU)+80))
	ch = jF
	gm = gl << 2
cY:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jG = *(*int32)(unsafe.Add(a, uint32(ch)))
	if uint32(gg-jG) <= 1048575 {
		goto i
	}
	gn = 4
	gp = gm - gn
	if gp != 0 {
		ch = ch + gn
		gm = gp
		goto cY
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	jI = Fn1535(m, K, J+156)
	a = m.M
	b = m.StepsLeft
	if jI == 0 {
		goto cW
	}
	goto a8
a9:
	*(*int32)(unsafe.Add(a, uint32(ai)+156)) = 0
	goto a
ba:
	aV = gr
	goto bb
bc:
	gy = int32(1) << (uint(gx) % 32)
	goto bd
H:
	if uint32(cn) < 2 {
		goto a
	}
	if cn&1 != 0 {
		goto cZ
	}
	*(*int32)(unsafe.Add(a, uint32(co))) = 0
c0:
	jS = *(*int32)(unsafe.Add(a, uint32(n)+12))
	gK = 1
	gL = jS - gK
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = gL
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(n))))
	jU = *(*int32)(unsafe.Add(a, uint32(n)+8))
	if jU != 0 {
		goto c1
	}
	aW = 0
c2:
	if base.B2i32(uint32(aW) < 5)|base.B2i32(uint32(int32(uint32(aW)>>2)) < uint32(gL)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	jV = Fn1135(m, n, int32(uint32(aW)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
be:
	jP = *(*int32)(unsafe.Add(a, uint32(gv+gz)))
	if jP == ci {
		cn = cj
		co = gw
		goto H
	}
	goto bf
bh:
	jQ = *(*int32)(unsafe.Add(a, uint32(gz+cm<<2)))
	if jQ == ci {
		cn = cl
		co = gF
		goto H
	}
	goto bi
cZ:
	gJ = 1
	*(*int32)(unsafe.Add(a, uint32(co))) = gJ
	jR = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = jR + gJ
	goto c0
c1:
	aW = gK << (uint(32-jT) % 32)
	goto c2
ce:
	gN = cp & -1048576
	ak = *(*int32)(unsafe.Add(a, uint32(gN)))
	if ak == 0 {
		goto x
	}
	*(*int32)(unsafe.Add(a, uint32(q)+4)) = g
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(ak)+273)))
	if jX != 1 {
		goto x
	}
	jY = *(*int32)(unsafe.Add(a, uint32(ak)+156))
	if g == jY {
		goto c3
	}
	m.StepsLeft = b - 1
	Fn1413(m, ak+128, q+4)
	a = m.M
	b = m.StepsLeft
x:
	cq = *(*int32)(unsafe.Add(a, uint32(d)))
	*(*int32)(unsafe.Add(a, uint32(d))) = cp
	cr = *(*int32)(unsafe.Add(a, uint32(gN)))
	if cr == 0 {
		cs = cq
		goto cf
	}
	if cq != 0 {
		goto c4
	}
c5:
	*(*int32)(unsafe.Add(a, uint32(q)+8)) = d
	m.StepsLeft = b - 1
	Fn1422(m, cr, cr+128, q+8, 20)
	a = m.M
	b = m.StepsLeft
	goto j
c3:
	*(*int32)(unsafe.Add(a, uint32(ak)+156)) = 0
	goto x
c4:
	jZ = *(*int32)(unsafe.Add(a, uint32(cq&-1048576)))
	if jZ != 0 {
		goto j
	}
	goto c5
cg:
	*(*int32)(unsafe.Add(a, uint32(al)+156)) = 0
	goto j
ch:
	gO = ct & -1048576
	am = *(*int32)(unsafe.Add(a, uint32(gO)))
	if am == 0 {
		goto y
	}
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = v
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(am)+273)))
	if j4 != 1 {
		goto y
	}
	j5 = *(*int32)(unsafe.Add(a, uint32(am)+156))
	if v == j5 {
		goto c6
	}
	m.StepsLeft = b - 1
	Fn1413(m, am+128, r+4)
	a = m.M
	b = m.StepsLeft
y:
	cu = *(*int32)(unsafe.Add(a, uint32(g)))
	*(*int32)(unsafe.Add(a, uint32(g))) = ct
	cv = *(*int32)(unsafe.Add(a, uint32(gO)))
	if cv == 0 {
		cw = cu
		goto ci
	}
	if cu != 0 {
		goto c7
	}
c8:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = g
	m.StepsLeft = b - 1
	Fn1422(m, cv, cv+128, r+8, 20)
	a = m.M
	b = m.StepsLeft
	goto k
c6:
	*(*int32)(unsafe.Add(a, uint32(am)+156)) = 0
	goto y
c7:
	j6 = *(*int32)(unsafe.Add(a, uint32(cu&-1048576)))
	if j6 != 0 {
		goto k
	}
	goto c8
cj:
	*(*int32)(unsafe.Add(a, uint32(an)+156)) = 0
	goto k
ck:
	*(*int32)(unsafe.Add(a, uint32(ao)+156)) = 0
	goto a
cl:
	aX = gQ
	goto cm
cn:
	gX = int32(1) << (uint(gW) % 32)
	goto co
I:
	if uint32(cC) < 2 {
		goto l
	}
	if cC&1 != 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(cD))) = 0
da:
	kg = *(*int32)(unsafe.Add(a, uint32(o)+12))
	g9 = 1
	ha = kg - g9
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = ha
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	ki = *(*int32)(unsafe.Add(a, uint32(o)+8))
	if ki != 0 {
		goto db
	}
	aY = 0
dc:
	if base.B2i32(uint32(aY) < 5)|base.B2i32(uint32(int32(uint32(aY)>>2)) < uint32(ha)) != 0 {
		goto l
	}
	m.StepsLeft = b - 1
	kj = Fn1135(m, o, int32(uint32(aY)>>1))
	a = m.M
	b = m.StepsLeft
	goto l
cp:
	kd = *(*int32)(unsafe.Add(a, uint32(gU+gY)))
	if kd == cx {
		cC = cy
		cD = gV
		goto I
	}
	goto cq
cs:
	ke = *(*int32)(unsafe.Add(a, uint32(gY+cB<<2)))
	if ke == cx {
		cC = cA
		cD = g4
		goto I
	}
	goto ct
c9:
	g8 = 1
	*(*int32)(unsafe.Add(a, uint32(cD))) = g8
	kf = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = kf + g8
	goto da
db:
	aY = g9 << (uint(32-kh) % 32)
	goto dc
bk:
	hf = 1
	ko = base.I32_div_u_s(he|2, int32(3))
	cG = hf << (uint(0-base.I32_clz(ko-hf)) % 32)
	goto bl
bm:
	aZ = int32(1) << (uint(32-ks) % 32)
	goto bn
bo:
	a1 = aq
	cI = 0
	goto B
br:
	L = a1
	hg = cI
	cJ = cH
dd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	kw = *(*int32)(unsafe.Add(a, uint32(L)))
	kx = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(kx)
	if kw == 0 {
		goto de
	}
	kz = *(*int32)(unsafe.Add(a, uint32(l1)))
	kA = *(*int32)(unsafe.Add(a, uint32(kz)+12))
	m.StepsLeft = b - 1
	kB = m.T0[kA].(func(*base.Module, int32, int32, int32) int32)(m, l1, L, 8487296)
	a = m.M
	b = m.StepsLeft
	hh = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(hh)
	if kB == hh {
		goto df
	}
dg:
	kC = *(*int32)(unsafe.Add(a, uint32(L)+12))
	kD = 1
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(kD)
	if kC == 0 {
		goto dh
	}
	kF = *(*int32)(unsafe.Add(a, uint32(l1)))
	kG = *(*int32)(unsafe.Add(a, uint32(kF)+8))
	m.StepsLeft = b - 1
	kH = m.T0[kG].(func(*base.Module, int32, int32, int32) int32)(m, l1, L+12, 8538674)
	a = m.M
	b = m.StepsLeft
	kI = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(kI)
	if kH != 0 {
		a2 = cJ
		goto J
	}
df:
	m.StepsLeft = b - 1
	Fn6507(m, a0, c+48)
	a = m.M
	b = m.StepsLeft
	hi = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+69)) = uint8(hi)
	a2 = hi
J:
	N = L + 24
	au = hg + 4
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = au
	if uint32(ar) <= uint32(N) {
		goto dj
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(au)))
	if uint32(kJ) < 2 {
		N = N + 24
		au = au + 4
		goto di
	}
dj:
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = N
	if N != ar {
		L = N
		hg = au
		cJ = a2
		goto dd
	}
	hj = a2
	goto bs
de:
	ky = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(ky)
	goto dg
dh:
	kE = 0
	*(*uint8)(unsafe.Add(a, uint32(l1)+20)) = uint8(kE)
	a2 = cJ
	goto J
bt:
	hw = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	hl = *(*int32)(unsafe.Add(a, uint32(l0)+136))
	if hl != 0 {
		goto dk
	}
	hx = hw
dl:
	hm = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+144)) = hm
	*(*int32)(unsafe.Add(a, uint32(l0)+136)) = hm
	*(*int64)(unsafe.Add(a, uint32(l0)+128)) = hx&-256 + 286
	goto u
dk:
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+120))
	kL = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(kK)+48)), base.Ui32(int32(28)<<(uint(32-base.I32_wrap_i64(hw)&255)%32))))
	m.StepsLeft = b - 1
	Fn1062(m, hl)
	a = m.M
	b = m.StepsLeft
	k7 = *(*int64)(unsafe.Add(a, uint32(l0)+128))
	hx = k7
	goto dl
bu:
	ho = 1
	kM = base.I32_div_u_s(hn|2, int32(3))
	cK = ho << (uint(0-base.I32_clz(kM-ho)) % 32)
	goto bv
bw:
	hq = 1
	kQ = base.I32_div_u_s(hp|2, int32(3))
	cL = hq << (uint(0-base.I32_clz(kQ-hq)) % 32)
	goto bx
}
func Fn6796(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var Y, fy, c, fz, z, aW, fA, fB, ce, Z, cf, cg, fC, fD, fE, fF int32
	var ch, ci, fG, cj, ck, fH, fI, fJ, fK, cl, fL, aX, aY, P, cm, fM int32
	var J, fN, fO, aZ, fP, cn, a0, a1, fQ, co, a2, cp, fR, fS, t, fT int32
	var am, fU, fV, fW, a3, cq, a4, fX, fY, fZ, a5, f0, f1, an, f2, f3 int32
	var cr, f4, f5, f6, aa, f7, f8, cs, ct, a6, cu, f9, ga, cv, gb, cw int32
	var g, cx, gc, gd, ge, gf, cy, a7, gg, gh, ao, gi, gj, cz, cA, a8 int32
	var gk, gl, cB, gm, cC, a9, cD, gn, gp, gq, ba, cE, bb, gr, gs, gt int32
	var bc, gu, gv, ap, gw, gx, cF, gy, gz, aq, gA, gB, gC, gD, bd, be int32
	var cG, gE, K, cH, gF, gG, gH, gI, gJ, gK, gL, ar, ab, cI, cJ, gM int32
	var gN, gO, gP, gQ, cK, gR, gS, gT, gU, gV, gW, gX, as, at, bf, r int32
	var cL, gY, gZ, g0, au, g1, g2, g3, bg, cM, bh, g4, g5, g6, bi, g7 int32
	var g8, av, g9, ha, cN, hb, hc, hd, ac, he, hf, cO, cP, bj, cQ, hg int32
	var hh, cR, hi, hj, hk, d, e, hl, L, hm, cS, hn, ho, hp, hq, hr int32
	var hs, ht, hu, hv, aw, cT, hw, hx, cU, cV, hy, cW, hz, ad, hA, hB int32
	var hC, hD, hE, hF, hG, hH, cX, hI, hJ, hK, hL, hM, hN, ax, hO, hP int32
	var N, hQ, k, hR, ay, cY, hS, az, cZ, bk, c0, c1, bl, c2, c3, bm int32
	var Q, bn, hT, hU, bo, aA, c4, hV, aB, c5, aC, c6, aD, bp, c7, hW int32
	var hX, bq, A, hY, l, hZ, c8, c9, da, h0, br, db, h1, h2, dc, dd int32
	var aE, de, h3, h4, h5, h6, h7, ae, h8, h9, df, dg, dh, di, aF, dj int32
	var ia, dk, ib, dl, dm, ic, id, bs, bt, dn, do, ie, dp, ig, ih, bu int32
	var ii, dq, ij, af, ik, il, im, in, io, ip, iq, ir, dr, is, it, iu int32
	var iv, iw, ix, aG, iy, iz, f, iA, ds, h, iB, iC, iD, iE, iF, iG int32
	var dt, du, bv, dv, iH, i, iI, dw, iJ, iK, dx, dy, dz, dA, dB, dC int32
	var bw, iL, iM, iN, iO, dD, R, dE, iP, iQ, S, T, dF, dG, iR, dH int32
	var aH, dI, iS, bx, dJ, iT, dK, dL, dM, iU, by, dN, iV, dO, dP, iW int32
	var iX, iY, iZ, i0, bz, i1, i2, dQ, i3, i4, aI, o, i5, bA, bB, s int32
	var aJ, dR, B, U, i6, dS, dT, i7, dU, dV, i8, dW, dX, aK, C, aL int32
	var i9, ja, V, dY, dZ, d0, ag, bC, d1, d2, d3, d4, d5, d6, jb, bD int32
	var d7, jc, jd, aM, je, d8, jf, d9, jg, jh, ji, bE, jj, D, ea, jk int32
	var eb, bF, ec, jl, ed, bG, ee, aN, n, ah, j, ef, W, eg, jm, jn int32
	var eh, bH, bI, bJ, ei, jo, jp, jq, jr, js, bK, bL, aO, jt, ej, ek int32
	var bM, el, bN, em, en, eo, bO, ep, eq, er, es, aP, E, et, u, eu int32
	var ev, ew, ex, ey, ez, bP, bQ, aQ, eA, p, eB, ju, eC, aR, eD, jv int32
	var bR, eE, jw, eF, eG, eH, jx, bS, eI, jy, eJ, eK, jz, jA, jB, jC int32
	var jD, bT, eL, jE, bU, eM, bV, eN, bW, eO, v, eP, eQ, bX, eR, bY int32
	var eS, bZ, eT, w, eU, eV, q, eW, eX, eY, jF, eZ, jG, jH, jI, jJ int32
	var b0, jK, jL, e0, F, aS, jM, ai, e1, e2, aT, e3, b1, b2, e4, e5 int32
	var e6, e7, jN, e8, e9, fa, fb, b3, b4, b5, fc, jO, fd, fe, ff, b6 int32
	var jP, jQ, jR, x, fg, aU, b7, jS, jT, fh, b8, fi, jU, y, jV, fj int32
	var fk, aj, jW, b9, O, ca, jX, jY, fl, fm, jZ, j0, j1, j2, j3, j4 int32
	var cb, j5, j6, fn, ak, j7, j8, fo, j9, ka, fp, kb, kc, kd, fq, fr int32
	var fs, ke, kf, kg, ft, kh, ki int32
	var al, fu, G, X, aV, fv, fw, kj, kk, kl, fx, km, kn, ko, kp, cc int64
	var kq, kr, ks, kt, ku, kv, kw, kx, ky, cd, H, I int64
	_, _, _, _, _, _, _, _, _ = fS, ga, gZ, hh, jc, jd, jg, jh, ji
	Y = 0
	fy = m.G0
	c = fy - 432
	m.G0 = c
	fz = *(*int32)(unsafe.Add(a, uint32(l1)))
	z = *(*int32)(unsafe.Add(a, uint32(fz-8)))
	*(*int32)(unsafe.Add(a, uint32(c)+428)) = z
	aW = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+420)) = aW
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 420
	*(*int32)(unsafe.Add(a, uint32(c)+424)) = fA
	fB = m.G0
	ce = 16
	Z = fB - ce
	m.G0 = Z
	al = *(*int64)(unsafe.Add(a, uint32(z+ce)))
	if al&7 != 0 {
		P = Y
		goto e
	}
	cf = base.I32_wrap_i64(al)
	if base.B2i32(cf&96 == 0)|cf&16 != 0 {
		P = Y
		goto e
	}
	if base.B2i32(al&32 == 0) == 0 {
		goto Z
	}
	if al&64 == 0 {
		goto aa
	}
	if al&8 == 0 {
		goto ab
	}
	ch = *(*int32)(unsafe.Add(a, uint32(z&-1048576)+4))
	fu = *(*int64)(unsafe.Add(a, uint32(z+48)))
	if fu&-4294967296 == -489626271744 {
		goto ac
	}
	ci = 0
ad:
	m.StepsLeft = b - 1
	Fn5688(m, Z+4, ch, ci)
	a = m.M
	b = m.StepsLeft
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(Z)+12)))
	if fG == 0 {
		goto ae
	}
	cj = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	ck = *(*int32)(unsafe.Add(a, uint32(ch)+376))
	fH = *(*int32)(unsafe.Add(a, uint32(ck)+84))
	if uint32(fH) <= uint32(cj) {
		goto af
	}
	fI = *(*int32)(unsafe.Add(a, uint32(ck)+88))
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(fI+cj*36)+1)))
	if fJ&128 != 0 {
		P = 0
		goto e
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(z+16))))
	cl = base.B2i32(fK&32 == 0)
ag:
	fL = *(*int32)(unsafe.Add(a, uint32(z+32)))
	aX = *(*int32)(unsafe.Add(a, uint32(fL)+40))
	if cl != 0 {
		aY = aX
		goto D
	}
	if aX&16384 != 0 {
		P = 0
		goto e
	}
	aY = aX
D:
	P = base.B2i32(aY&256 == 0)
e:
	m.G0 = Z + 16
	if P == 0 {
		goto ah
	}
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = c + 148
	G = 0
	*(*int64)(unsafe.Add(a, uint32(c)+28)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = l0
	*(*int64)(unsafe.Add(a, uint32(c)+36)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+44)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+52)) = G
	J = 0
	*(*int32)(unsafe.Add(a, uint32(c)+140)) = J
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(J)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = J
	fN = 2
	*(*uint8)(unsafe.Add(a, uint32(c)+156)) = uint8(fN)
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = J
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25432296
	*(*int64)(unsafe.Add(a, uint32(c)+168)) = G
	*(*int64)(unsafe.Add(a, uint32(c)+176)) = G
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = J
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = fO
	*(*int32)(unsafe.Add(a, uint32(c)+152)) = l0 + 68
	*(*int32)(unsafe.Add(a, uint32(c)+148)) = fM
	aZ = c + 208
	fP = m.G0
	cn = fP - 16
	m.G0 = cn
	*(*int64)(unsafe.Add(a, uint32(aZ))) = G
	*(*int32)(unsafe.Add(a, uint32(aZ)+32)) = J
	*(*int64)(unsafe.Add(a, uint32(aZ)+8)) = G
	m.G0 = cn + 16
	X = 0
	*(*int64)(unsafe.Add(a, uint32(c)+252)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+244)) = X
	a0 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = a0
	*(*int64)(unsafe.Add(a, uint32(c)+264)) = X
	*(*int64)(unsafe.Add(a, uint32(c)+272)) = X
	*(*int32)(unsafe.Add(a, uint32(c)+280)) = a0
	a1 = c + 304
	fQ = m.G0
	co = fQ - 16
	m.G0 = co
	*(*int64)(unsafe.Add(a, uint32(a1))) = X
	*(*int32)(unsafe.Add(a, uint32(a1)+32)) = a0
	*(*int64)(unsafe.Add(a, uint32(a1)+8)) = X
	m.G0 = co + 16
	aV = 0
	*(*int64)(unsafe.Add(a, uint32(c)+348)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+340)) = aV
	a2 = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+412)) = uint8(a2)
	*(*int64)(unsafe.Add(a, uint32(c)+368)) = 1099511627776
	*(*int64)(unsafe.Add(a, uint32(c)+376)) = aV
	*(*int64)(unsafe.Add(a, uint32(c)+384)) = aV
	*(*int32)(unsafe.Add(a, uint32(c)+392)) = a2
	m.StepsLeft = b - 1
	Fn4940(m, c+144, a2)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn6591(m, c+24)
	a = m.M
	b = m.StepsLeft
ai:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cp = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if base.B2i32(cp == 0)|base.B2i32(cp != 2) != 0 {
		goto E
	}
	fR = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if fR != 2 {
		goto E
	}
	m.StepsLeft = b - 1
	fS = Fn6593(m, c+24)
	a = m.M
	b = m.StepsLeft
	goto ai
aj:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8622428
	base.Wasm_trap_unreachable()
	for {
	}
F:
	kh = *(*int32)(unsafe.Add(a, uint32(c)+420))
	ki = *(*int32)(unsafe.Add(a, uint32(c)+424))
	*(*int32)(unsafe.Add(a, uint32(kh))) = ki
	m.G0 = c + 432
	m.StepsLeft = b
	return ft
af:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
ae:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
ab:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8620896
	base.Wasm_trap_unreachable()
	for {
	}
Z:
	cg = 0
	fC = *(*int32)(unsafe.Add(a, uint32(z+32)))
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(fC)+41)))
	if fD&128 == cg {
		cl = cg
		goto ag
	}
	P = Y
	goto e
aa:
	fE = *(*int32)(unsafe.Add(a, uint32(z+32)))
	fF = *(*int32)(unsafe.Add(a, uint32(fE)+40))
	aY = fF
	goto D
ac:
	ci = base.I32_wrap_i64(fu)
	goto ad
ah:
	cm = 0
	m.StepsLeft = b - 1
	Fn11038(m, l0, 68, cm, 1)
	a = m.M
	b = m.StepsLeft
	ft = cm
	goto F
ak:
	t = c + 24
	fT = *(*int32)(unsafe.Add(a, uint32(t)+12))
	am = fT
q:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch am {
	case 0:
		goto G
	case 1:
		goto al
	default:
	}
	fU = *(*int32)(unsafe.Add(a, uint32(t)+48))
	if fU == 0 {
		goto am
	}
	fW = *(*int32)(unsafe.Add(a, uint32(t)+44))
	a3 = *(*int32)(unsafe.Add(a, uint32(fW)+12))
	cq = a3 & 3
	if 2 <= uint32(cq) {
		goto an
	}
	a5 = a3 & -4
	f0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5)))))
	if f0&1 != 0 {
		goto ao
	}
	an = a5
ap:
	f2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)))))
	if f2&1 != 0 {
		goto aq
	}
	cr = an
ar:
	f4 = *(*int32)(unsafe.Add(a, uint32(cr+32)))
	aa = f4
i:
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(aa)+40)))
	if f7&8 == 0 {
		goto G
	}
	m.StepsLeft = b - 1
	f8 = Fn6593(m, t)
	a = m.M
	b = m.StepsLeft
	cs = 0
	ct = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if ct == cs {
		am = cs
		goto q
	}
	a6 = ct
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cu = 2
	f9 = *(*int32)(unsafe.Add(a, uint32(t)+108))
	if base.B2i32(a6 != cu)|base.B2i32(f9 != cu) != 0 {
		am = a6
		goto q
	}
	m.StepsLeft = b - 1
	ga = Fn6593(m, f8)
	a = m.M
	b = m.StepsLeft
	cv = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if cv != 0 {
		a6 = cv
		goto as
	}
	am = 0
	goto q
E:
	goto ak
at:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if gb != 0 {
		goto au
	}
av:
	hj = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(hj-16))) = -532575944704
	fs = 1
aw:
	*(*int32)(unsafe.Add(a, uint32(c)+144)) = 25432296
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(c)+412)))
	if 3 <= uint32(ke) {
		goto aj
	}
	kf = *(*int32)(unsafe.Add(a, uint32(c)+152))
	kg = *(*int32)(unsafe.Add(a, uint32(c)+148))
	*(*int32)(unsafe.Add(a, uint32(kf))) = kg
	ft = fs
	goto F
G:
	goto at
al:
	f5 = *(*int32)(unsafe.Add(a, uint32(t)+24))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)+8))
	aa = f6
	goto i
am:
	fV = *(*int32)(unsafe.Add(a, uint32(t)+360))
	aa = fV
	goto i
ax:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
an:
	if cq == 3 {
		goto ax
	}
	a4 = a3 & -4
	fX = 0
	fY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)))))
	if fY&1 == fX {
		aa = a4
		goto i
	}
	fZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a4)))))
	aa = fZ & -8
	goto i
ao:
	f1 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a5)))))
	an = f1 & -8
	goto ap
aq:
	f3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(an)))))
	cr = f3 & -8
	goto ar
ay:
	hk = m.G0
	d = hk - 128
	m.G0 = d
	e = c + 24
	hl = m.G0
	L = hl - 16
	m.G0 = L
	hm = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch hm - 1 {
	case 0:
		goto az
	case 1:
		goto aA
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
au:
	cw = c + 428
aB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	g = c + 24
	cx = 0
	gc = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch gc - 1 {
	case 0:
		goto aC
	case 1:
		goto aD
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
aE:
	goto av
r:
	if be != 0 {
		goto aF
	}
aG:
	m.StepsLeft = b - 1
	r = Fn6593(m, c+24)
	a = m.M
	b = m.StepsLeft
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cL = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if base.B2i32(cL == 0)|base.B2i32(cL != 2) != 0 {
		goto H
	}
	gY = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if gY != 2 {
		goto H
	}
	m.StepsLeft = b - 1
	gZ = Fn6593(m, r)
	a = m.M
	b = m.StepsLeft
	goto aH
I:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
s:
	be = bd
	goto r
aC:
	gB = *(*int32)(unsafe.Add(a, uint32(g)+24))
	gC = *(*int32)(unsafe.Add(a, uint32(gB)+8))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(gC)+40)))
	bd = int32(uint32(gD&4) >> 2)
	goto s
aD:
	gd = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if gd != 1 {
		bd = cx
		goto s
	}
	ge = *(*int32)(unsafe.Add(a, uint32(g)+48))
	switch ge {
	case 0:
		goto aI
	case 1:
		goto aJ
	default:
	}
	gq = *(*int32)(unsafe.Add(a, uint32(g)+44))
	ba = *(*int32)(unsafe.Add(a, uint32(gq)+12))
	cE = ba & 3
	if 2 <= uint32(cE) {
		goto aK
	}
	bc = ba & -4
	gu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)))))
	if gu&1 != 0 {
		goto aL
	}
	ap = bc
aM:
	gw = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	if gw&1 != 0 {
		goto aN
	}
	cF = ap
aO:
	gy = *(*int32)(unsafe.Add(a, uint32(cF+32)))
	aq = gy
t:
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(aq)+40)))
	be = int32(uint32(gA&4) >> 2)
	goto r
aI:
	gz = *(*int32)(unsafe.Add(a, uint32(g)+360))
	aq = gz
	goto t
aJ:
	gf = *(*int32)(unsafe.Add(a, uint32(g)+44))
	cy = *(*int32)(unsafe.Add(a, uint32(gf)+12))
	if cy&2 != 0 {
		bd = cx
		goto s
	}
	a7 = cy & -4
	gg = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)))))
	if gg&1 != 0 {
		goto aP
	}
	ao = a7
aQ:
	gi = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	if gi&1 != 0 {
		goto aR
	}
	cz = ao
aS:
	cA = *(*int32)(unsafe.Add(a, uint32(cz+32)))
	a8 = *(*int32)(unsafe.Add(a, uint32(cA)+48))
	if a8 == 0 {
		goto I
	}
	gk = *(*int32)(unsafe.Add(a, uint32(cA)+52))
	gl = *(*int32)(unsafe.Add(a, uint32(gk)+8))
	cB = *(*int32)(unsafe.Add(a, uint32(gl)+20))
	gm = *(*int32)(unsafe.Add(a, uint32(a8)))
	if uint32(gm) <= uint32(cB) {
		goto I
	}
	cC = a8 + 8
	if cC != 0 {
		goto aT
	}
	a9 = 4
aU:
	if a9 != 0 {
		goto aV
	}
	cD = 4
aW:
	gn = *(*int32)(unsafe.Add(a, uint32(cB<<2+cD)))
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(gn&-8)+4)))
	be = base.B2i32(gp != 14)
	goto r
aP:
	gh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a7)))))
	ao = gh & -8
	goto aQ
aR:
	gj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ao)))))
	cz = gj & -8
	goto aS
aT:
	a9 = cC
	goto aU
aV:
	cD = a9
	goto aW
aX:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	if cE == 3 {
		goto aX
	}
	bb = ba & -4
	gr = 0
	gs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)))))
	if gs&1 == gr {
		aq = bb
		goto t
	}
	gt = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bb)))))
	aq = gt & -8
	goto t
aL:
	gv = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bc)))))
	ap = gv & -8
	goto aM
aN:
	gx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ap)))))
	cF = gx & -8
	goto aO
aF:
	cG = 0
	gE = m.G0
	K = gE - 16
	m.G0 = K
	cH = *(*int32)(unsafe.Add(a, uint32(g)+12))
	switch cH - 1 {
	case 0:
		goto aY
	case 1:
		goto aZ
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
a0:
	if bf != 0 {
		goto ay
	}
	goto aG
u:
	ab = *(*int32)(unsafe.Add(a, uint32(cw)))
	cI = 16
	fv = *(*int64)(unsafe.Add(a, uint32(ab+cI)))
	fw = *(*int64)(unsafe.Add(a, uint32(ar+cI)))
	if (fv^fw)&4294935319 != 0 {
		bf = cG
		goto J
	}
	if base.B2i32(fv&fw&32 == 0) == 0 {
		goto a1
	}
a2:
	if cH != 2 {
		goto a3
	}
	cK = *(*int32)(unsafe.Add(a, uint32(g)+48))
	gR = *(*int32)(unsafe.Add(a, uint32(g)+108))
	if gR == 1 {
		goto a4
	}
	if cK != 1 {
		goto K
	}
a5:
	gV = *(*int32)(unsafe.Add(a, uint32(g)+44))
	gW = *(*int32)(unsafe.Add(a, uint32(gV)+12))
	as = gW & -4
	at = ab
v:
	bf = base.B2i32(as == at)
J:
	m.G0 = K + 16
	goto a0
aY:
	gJ = *(*int32)(unsafe.Add(a, uint32(g)+24))
	gK = *(*int32)(unsafe.Add(a, uint32(gJ)+44))
	gL = *(*int32)(unsafe.Add(a, uint32(gK-16)))
	ar = gL
	goto u
aZ:
	gF = *(*int32)(unsafe.Add(a, uint32(g)+48))
	if gF != 1 {
		gI = *(*int32)(unsafe.Add(a, uint32(g)+344))
		ar = gI
		goto u
	}
	gG = *(*int32)(unsafe.Add(a, uint32(g)+44))
	gH = *(*int32)(unsafe.Add(a, uint32(gG)+12))
	ar = gH & -4
	goto u
a1:
	cJ = 32
	gM = *(*int32)(unsafe.Add(a, uint32(ar+cJ)))
	gN = *(*int32)(unsafe.Add(a, uint32(ab+cJ)))
	if gM != gN {
		bf = cG
		goto J
	}
	goto a2
a3:
	gO = *(*int32)(unsafe.Add(a, uint32(g)+24))
	gP = *(*int32)(unsafe.Add(a, uint32(gO)+44))
	gQ = *(*int32)(unsafe.Add(a, uint32(gP-16)))
	as = gQ
	at = ab
	goto v
K:
	gX = *(*int32)(unsafe.Add(a, uint32(g)+344))
	as = gX
	at = ab
	goto v
a4:
	switch cK {
	case 0, 7:
	case 1:
		goto a5
	default:
		goto K
	}
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(K))) = l0
	*(*int32)(unsafe.Add(a, uint32(K)+8)) = c + 68
	gS = *(*int32)(unsafe.Add(a, uint32(g)+36))
	*(*int32)(unsafe.Add(a, uint32(K)+4)) = gS
	m.StepsLeft = b - 1
	gT = Fn4959(m, c+144, K)
	a = m.M
	b = m.StepsLeft
	gU = *(*int32)(unsafe.Add(a, uint32(cw)))
	as = gT
	at = gU
	goto v
a6:
	g0 = *(*int32)(unsafe.Add(a, uint32(r)+12))
	au = g0
w:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	switch au {
	case 0:
		goto L
	case 1:
		goto a7
	default:
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(r)+48))
	if g1 == 0 {
		goto a8
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(r)+44))
	bg = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	cM = bg & 3
	if 2 <= uint32(cM) {
		goto a9
	}
	bi = bg & -4
	g7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)))))
	if g7&1 != 0 {
		goto ba
	}
	av = bi
bb:
	g9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)))))
	if g9&1 != 0 {
		goto bc
	}
	cN = av
bd:
	hb = *(*int32)(unsafe.Add(a, uint32(cN+32)))
	ac = hb
j:
	he = int32(*(*uint8)(unsafe.Add(a, uint32(ac)+40)))
	if he&8 == 0 {
		goto L
	}
	m.StepsLeft = b - 1
	hf = Fn6593(m, r)
	a = m.M
	b = m.StepsLeft
	cO = 0
	cP = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cP == cO {
		au = cO
		goto w
	}
	bj = cP
be:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cQ = 2
	hg = *(*int32)(unsafe.Add(a, uint32(r)+108))
	if base.B2i32(bj != cQ)|base.B2i32(hg != cQ) != 0 {
		au = bj
		goto w
	}
	m.StepsLeft = b - 1
	hh = Fn6593(m, hf)
	a = m.M
	b = m.StepsLeft
	cR = *(*int32)(unsafe.Add(a, uint32(r)+12))
	if cR != 0 {
		bj = cR
		goto be
	}
	au = 0
	goto w
H:
	goto a6
bf:
	hi = *(*int32)(unsafe.Add(a, uint32(c)+36))
	if hi != 0 {
		goto aB
	}
	goto aE
L:
	goto bf
a7:
	hc = *(*int32)(unsafe.Add(a, uint32(r)+24))
	hd = *(*int32)(unsafe.Add(a, uint32(hc)+8))
	ac = hd
	goto j
a8:
	g2 = *(*int32)(unsafe.Add(a, uint32(r)+360))
	ac = g2
	goto j
bg:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8596799
	base.Wasm_trap_unreachable()
	for {
	}
a9:
	if cM == 3 {
		goto bg
	}
	bh = bg & -4
	g4 = 0
	g5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bh)))))
	if g5&1 == g4 {
		ac = bh
		goto j
	}
	g6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bh)))))
	ac = g6 & -8
	goto j
ba:
	g8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bi)))))
	av = g8 & -8
	goto bb
bc:
	ha = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(av)))))
	cN = ha & -8
	goto bd
bh:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aW
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ak
	fp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 12
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = fp
	if ak != 0 {
		goto bi
	}
	fq = fp
	fr = aW
bj:
	*(*int32)(unsafe.Add(a, uint32(fr))) = fq
	fs = base.B2i32(ak != 0)
	goto aw
bk:
	cT = 12
	*(*int32)(unsafe.Add(a, uint32(d)+116)) = l0 + cT
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = aw
	hw = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 116
	*(*int32)(unsafe.Add(a, uint32(d)+120)) = hw
	hx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + cT
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = 0
	cU = 1
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = l0 | cU
	*(*int32)(unsafe.Add(a, uint32(d))) = e
	cV = d + 48
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = cV
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8637788
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = hx
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = 8
	hy = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch hy - cU {
	case 0:
		goto bl
	case 1:
		goto bm
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
k:
	m.G0 = L + 16
	goto bk
az:
	ht = *(*int32)(unsafe.Add(a, uint32(e)+24))
	hu = *(*int32)(unsafe.Add(a, uint32(ht)+44))
	hv = *(*int32)(unsafe.Add(a, uint32(hu-16)))
	aw = hv
	goto k
aA:
	cS = *(*int32)(unsafe.Add(a, uint32(e)+48))
	hn = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if hn == 1 {
		goto bn
	}
	if cS != 1 {
		goto M
	}
bo:
	hq = *(*int32)(unsafe.Add(a, uint32(e)+44))
	hr = *(*int32)(unsafe.Add(a, uint32(hq)+12))
	aw = hr & -4
	goto k
M:
	hs = *(*int32)(unsafe.Add(a, uint32(e)+344))
	aw = hs
	goto k
bn:
	switch cS {
	case 0, 7:
	case 1:
		goto bo
	default:
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
	*(*int32)(unsafe.Add(a, uint32(L))) = l0
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = c + 68
	ho = *(*int32)(unsafe.Add(a, uint32(e)+36))
	*(*int32)(unsafe.Add(a, uint32(L)+4)) = ho
	m.StepsLeft = b - 1
	hp = Fn4959(m, c+144, L)
	a = m.M
	b = m.StepsLeft
	aw = hp
	goto k
bp:
	*(*int32)(unsafe.Add(a, _consts[3])) = 8589258
	base.Wasm_trap_unreachable()
	for {
	}
N:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = 8637672
	j7 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	j8 = *(*int32)(unsafe.Add(a, uint32(d)+16))
	*(*int32)(unsafe.Add(a, uint32(j7))) = j8
	fo = *(*int32)(unsafe.Add(a, uint32(d)+28))
	if cV != fo {
		goto bq
	}
br:
	j9 = *(*int32)(unsafe.Add(a, uint32(d)+116))
	ka = *(*int32)(unsafe.Add(a, uint32(d)+120))
	*(*int32)(unsafe.Add(a, uint32(j9))) = ka
	m.G0 = d + 128
	goto bh
f:
	hQ = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if uint32(hQ) < uint32(N) {
		goto bs
	}
bt:
	A = *(*int32)(unsafe.Add(a, uint32(d)))
	hY = m.G0
	l = hY - 32
	m.G0 = l
	hZ = *(*int32)(unsafe.Add(a, uint32(A)+12))
	switch hZ - 1 {
	case 0:
		goto bu
	case 1:
		goto bv
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
l:
	hO = *(*int32)(unsafe.Add(a, uint32(ax)))
	hP = *(*int32)(unsafe.Add(a, uint32(hO)+8))
	N = int32(uint32(hP) >> 7)
	goto f
bl:
	hM = *(*int32)(unsafe.Add(a, uint32(e)+24))
	hN = *(*int32)(unsafe.Add(a, uint32(hM)+4))
	N = hN
	goto f
bm:
	cW = *(*int32)(unsafe.Add(a, uint32(e)+48))
	hz = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if hz != 1 {
		goto bw
	}
	switch cW {
	case 0, 7:
		goto bx
	default:
	}
bw:
	cX = c + 68
	switch cW {
	case 0, 1:
		ax = cX
		goto l
	default:
	case 7:
		goto by
	}
	hK = *(*int32)(unsafe.Add(a, uint32(cX)))
	hL = *(*int32)(unsafe.Add(a, uint32(hK)+12))
	N = hL
	goto f
bx:
	ad = *(*int32)(unsafe.Add(a, uint32(e)+136))
	if ad == 0 {
		goto bz
	}
	hA = *(*int32)(unsafe.Add(a, uint32(e)+336))
	hB = *(*int32)(unsafe.Add(a, uint32(e)+340))
	if !(uint32(hB) <= uint32(hA)) {
		hC = *(*int32)(unsafe.Add(a, uint32(e)+368))
		N = hC
		goto f
	}
bz:
	hD = *(*int32)(unsafe.Add(a, uint32(ad)+4))
	switch hD {
	case 0, 1:
		ax = ad
		goto l
	default:
	case 7:
		goto bA
	}
	hG = *(*int32)(unsafe.Add(a, uint32(ad)))
	hH = *(*int32)(unsafe.Add(a, uint32(hG)+12))
	N = hH
	goto f
bA:
	hE = *(*int32)(unsafe.Add(a, uint32(ad)+24))
	hF = *(*int32)(unsafe.Add(a, uint32(hE)+120))
	ax = hF + 20
	goto l
by:
	hI = *(*int32)(unsafe.Add(a, uint32(e)+68))
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+120))
	ax = hJ + 20
	goto l
bs:
	k = d + 24
	hR = *(*int32)(unsafe.Add(a, uint32(d)+32))
	ay = N - hR
	cY = d + 48
	if ay == 1 {
		goto bB
	}
bC:
	az = *(*int32)(unsafe.Add(a, uint32(k)+8))
	cZ = 1
	if ay == cZ {
		goto bD
	}
	bl = ay + az
	if base.B2i32(uint32(bl) < uint32(ay))|base.B2i32(134217727 < uint32(bl)) != 0 {
		bm = 0
		goto O
	}
	c2 = 1
	c3 = 3
	bm = int32(uint32(c2<<(uint(0-base.I32_clz(bl<<(uint(c3)%32)-c2))%32)) >> (uint(c3) % 32))
O:
	Q = bm
P:
	if Q == 0 {
		goto bE
	}
	hU = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if hU != cY {
		goto bF
	}
	bo = Q
bG:
	m.StepsLeft = b - 1
	aA = Fn163(m, k, bo)
	a = m.M
	b = m.StepsLeft
	if aA != 0 {
		goto bH
	}
bI:
	bq = base.B2i32(aA != 0)
Q:
	if bq == 0 {
		ak = 0
		goto N
	}
	goto bt
bF:
	m.StepsLeft = b - 1
	aC = Fn163(m, k, Q)
	a = m.M
	b = m.StepsLeft
	if aC != 0 {
		goto bJ
	}
bK:
	bq = base.B2i32(aC != 0)
	goto Q
bB:
	hS = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if hS == cY {
		bo = 16
		goto bG
	}
	goto bC
bD:
	if az == 0 {
		bm = cZ
		goto O
	}
	if 134217727 < uint32(az) {
		Q = 0
		goto P
	}
	bk = 1
	c0 = az << (uint(bk) % 32)
	c1 = c0 << 3
	Q = base.B2i32(7 < uint32(bk<<(uint(0-base.I32_clz(c1-bk))%32)-c1)) | c0
	goto P
bE:
	bn = *(*int32)(unsafe.Add(a, uint32(k)))
	if bn&1 != 0 {
		goto bL
	}
	hT = 1
	*(*uint8)(unsafe.Add(a, uint32(bn)+74)) = uint8(hT)
bM:
	bq = 0
	goto Q
bL:
	m.StepsLeft = b - 1
	Fn6732(m, bn&-2)
	a = m.M
	b = m.StepsLeft
	goto bM
bH:
	c4 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	hV = *(*int32)(unsafe.Add(a, uint32(k)+8))
	aB = 0
bN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c5 = aB + c4
	if !(uint32(c5) < uint32(c4+hV<<3)) {
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = bo
		*(*int32)(unsafe.Add(a, uint32(k)+4)) = aA
		goto bI
	}
	kj = *(*int64)(unsafe.Add(a, uint32(c5)))
	*(*int64)(unsafe.Add(a, uint32(aB+aA))) = kj
	aB = aB + 8
	goto bN
bJ:
	c6 = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aD = 0
	bp = c6
bO:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c7 = aD + c6
	hW = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if !(uint32(c7) < uint32(bp+hW<<3)) {
		m.StepsLeft = b - 1
		Fn1062(m, bp)
		a = m.M
		b = m.StepsLeft
		*(*int32)(unsafe.Add(a, uint32(k)+16)) = Q
		*(*int32)(unsafe.Add(a, uint32(k)+4)) = aC
		goto bK
	}
	kk = *(*int64)(unsafe.Add(a, uint32(c7)))
	*(*int64)(unsafe.Add(a, uint32(aD+aC))) = kk
	hX = *(*int32)(unsafe.Add(a, uint32(k)+4))
	aD = aD + 8
	bp = hX
	goto bO
bP:
	ih = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ih != N {
		goto bp
	}
	bu = d + 124
	ii = *(*int32)(unsafe.Add(a, uint32(e)+12))
	switch ii - 1 {
	case 0:
		goto bQ
	case 1:
		goto bR
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
a:
	m.G0 = l + 32
	goto bP
bv:
	aE = A + 44
	de = *(*int32)(unsafe.Add(a, uint32(A)+48))
	switch de {
	case 0:
		goto bS
	case 1:
		goto bT
	default:
	case 7:
		goto bU
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(aE)))
	h7 = *(*int32)(unsafe.Add(a, uint32(h6)+12))
	ae = h7
bV:
	if de == 7 {
		goto bW
	}
	df = aE
bX:
	if ae == 0 {
		goto a
	}
	dg = *(*int32)(unsafe.Add(a, uint32(df)))
	dh = *(*int32)(unsafe.Add(a, uint32(d)+32))
	if ae != 1 {
		goto bY
	}
	dn = dh
	do = Y
bZ:
	ie = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dp = 3
	ko = *(*int64)(unsafe.Add(a, uint32(dg+24+do<<(uint(dp)%32))))
	*(*int64)(unsafe.Add(a, uint32(ie+dn<<(uint(dp)%32)))) = ko
	ig = *(*int32)(unsafe.Add(a, uint32(d)+32))
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = ig + 1
	goto a
bu:
	c8 = *(*int32)(unsafe.Add(a, uint32(A)+24))
	c9 = *(*int32)(unsafe.Add(a, uint32(c8)+4))
	if c9 == 0 {
		goto a
	}
	da = *(*int32)(unsafe.Add(a, uint32(c8)+44))
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	br = da
	db = h0
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(d)+28))
	kl = *(*int64)(unsafe.Add(a, uint32(br)))
	*(*int64)(unsafe.Add(a, uint32(h1+db<<3))) = kl
	h2 = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dc = h2 + 1
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dc
	dd = br + 8
	if uint32(dd) < uint32(da+c9<<3) {
		br = dd
		db = dc
		goto b0
	}
	goto a
bT:
	h4 = *(*int32)(unsafe.Add(a, uint32(aE)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)+8))
	ae = int32(uint32(h5) >> 7)
	goto bV
bU:
	fx = 0
	*(*int64)(unsafe.Add(a, uint32(l)+16)) = fx
	*(*int64)(unsafe.Add(a, uint32(l)+8)) = fx
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = d
	m.StepsLeft = b - 1
	Fn5328(m, A+120, l0, l+28, l+8)
	a = m.M
	b = m.StepsLeft
	goto a
bS:
	*(*int32)(unsafe.Add(a, uint32(l)+20)) = 0
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = aE
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = l0
	h3 = *(*int32)(unsafe.Add(a, uint32(A)+36))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = h3
	*(*int32)(unsafe.Add(a, uint32(l)+28)) = d
	m.StepsLeft = b - 1
	Fn5328(m, A+120, l0, l+28, l+8)
	a = m.M
	b = m.StepsLeft
	goto a
bW:
	h8 = *(*int32)(unsafe.Add(a, uint32(A)+68))
	h9 = *(*int32)(unsafe.Add(a, uint32(h8)+120))
	df = h9 + 20
	goto bX
bY:
	di = dh
	aF = dg + 32
	dj = Y
b1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ia = *(*int32)(unsafe.Add(a, uint32(d)+28))
	dk = 3
	km = *(*int64)(unsafe.Add(a, uint32(aF-8)))
	*(*int64)(unsafe.Add(a, uint32(ia+di<<(uint(dk)%32)))) = km
	ib = *(*int32)(unsafe.Add(a, uint32(d)+32))
	dl = 1
	dm = ib + dl
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = dm
	ic = *(*int32)(unsafe.Add(a, uint32(d)+28))
	kn = *(*int64)(unsafe.Add(a, uint32(aF)))
	*(*int64)(unsafe.Add(a, uint32(ic+dm<<(uint(dk)%32)))) = kn
	id = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bs = id + dl
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = bs
	bt = dj + 2
	if ae&-2 != bt {
		di = bs
		aF = aF + 16
		dj = bt
		goto b1
	}
	if ae&1 == 0 {
		goto a
	}
	dn = bs
	do = bt
	goto bZ
g:
	iA = m.G0
	ds = 32
	h = iA - ds
	m.G0 = h
	iB = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iC = *(*int32)(unsafe.Add(a, uint32(iB)+72))
	iD = *(*int32)(unsafe.Add(a, uint32(iC+56)))
	iE = *(*int32)(unsafe.Add(a, uint32(bu)))
	iF = *(*int32)(unsafe.Add(a, uint32(iE+ds)))
	iG = *(*int32)(unsafe.Add(a, uint32(iF)+40))
	dt = iG & 134217728
	if int32(uint32(dt)>>27) != 0 {
		goto b2
	}
	du = 1012
b3:
	bv = iD + du
	dv = *(*int32)(unsafe.Add(a, uint32(bv)))
	if dv != 0 {
		bz = dv
		goto R
	}
	iH = m.G0
	i = iH - 32
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+20)) = l0 + 12
	iI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = iI
	dw = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iJ = *(*int32)(unsafe.Add(a, uint32(dw)+72))
	iK = *(*int32)(unsafe.Add(a, uint32(iJ+56)))
	dx = *(*int32)(unsafe.Add(a, uint32(iK)+12))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = dx
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = i + 20
	if dt != 0 {
		goto b4
	}
	dy = 25454104
b5:
	dz = 4
	m.StepsLeft = b - 1
	dA = Fn5881(m, l0, dy, dw, dx, dz, dz)
	a = m.M
	b = m.StepsLeft
	dB = l0 + 20
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dB
	*(*int32)(unsafe.Add(a, uint32(i)+16)) = dA
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = dC
	if dA == 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = l0
	m.StepsLeft = b - 1
	bw = Fn1633(m, l0, 9, 1, i+16, 0)
	a = m.M
	b = m.StepsLeft
	if bw != 0 {
		goto b7
	}
b8:
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+796))
	if iM != 0 {
		goto b9
	}
ca:
	iN = *(*int32)(unsafe.Add(a, uint32(i)+8))
	iO = *(*int32)(unsafe.Add(a, uint32(i)+12))
	dD = iO
	R = bw
	dE = iN
cb:
	*(*int32)(unsafe.Add(a, uint32(dE))) = dD
	iP = *(*int32)(unsafe.Add(a, uint32(i)+20))
	iQ = *(*int32)(unsafe.Add(a, uint32(i)+24))
	*(*int32)(unsafe.Add(a, uint32(iP))) = iQ
	m.G0 = i + 32
	if R == 0 {
		fn = 0
		goto S
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = R
	S = *(*int32)(unsafe.Add(a, uint32(R&-1048576)))
	if S == 0 {
		bz = R
		goto R
	}
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = bv
	T = S + 128
	dF = 20
	dG = h + dF
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(S)+273)))
	if iR != 1 {
		goto m
	}
	dH = *(*int32)(unsafe.Add(a, uint32(dG)))
	aH = *(*int32)(unsafe.Add(a, uint32(S)+256))
	dI = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	if dI != 0 {
		goto cc
	}
cd:
	dM = *(*int32)(unsafe.Add(a, uint32(aH)+84))
	if dM != 0 {
		goto ce
	}
cf:
	iW = *(*int32)(unsafe.Add(a, uint32(T)+28))
	if iW != 0 {
		goto cg
	}
ch:
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = 0
	iY = *(*int32)(unsafe.Add(a, uint32(dG)))
	*(*int32)(unsafe.Add(a, uint32(T)+28)) = iY
	iZ = *(*int32)(unsafe.Add(a, uint32(T)+12))
	i0 = *(*int32)(unsafe.Add(a, uint32(T)+24))
	if uint32(iZ) < uint32(i0) {
		goto m
	}
	m.StepsLeft = b - 1
	Fn3388(m, S, dF)
	a = m.M
	b = m.StepsLeft
m:
	bz = R
R:
	i1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i2 = *(*int32)(unsafe.Add(a, uint32(bz)))
	dQ = 20
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h + dQ
	*(*int32)(unsafe.Add(a, uint32(h)+20)) = l0 + dQ
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = i2
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = i1
	i3 = *(*int32)(unsafe.Add(a, uint32(bu)))
	i4 = *(*int32)(unsafe.Add(a, uint32(i3+16)))
	*(*int32)(unsafe.Add(a, uint32(h)+16)) = l0
	aI = 0
	m.StepsLeft = b - 1
	o = Fn1633(m, l0, 9, aI, h+28, aI)
	a = m.M
	b = m.StepsLeft
	if o == aI {
		b7 = aI
		goto x
	}
	i5 = *(*int32)(unsafe.Add(a, uint32(l0)+84))
	bA = o & -1048576
	bB = *(*int32)(unsafe.Add(a, uint32(bA)))
	s = int32(uint32(i4) >> 16)
	if uint32(s) < uint32(f) {
		goto ci
	}
	aJ = s
cj:
	if uint32(aJ) <= 1 {
		goto ck
	}
	dR = aJ
cl:
	B = (dR<<3 + 23) & -8
	if base.B2i32(bB == 0)|base.B2i32(1024 < uint32(B)) != 0 {
		goto y
	}
	U = *(*int32)(unsafe.Add(a, uint32(l0)+80))
	i6 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	dS = *(*int32)(unsafe.Add(a, uint32(U)))
	dT = dS + B
	if uint32(i6) < uint32(dT) {
		goto cm
	}
	dW = dT
	dX = dS
cn:
	*(*int32)(unsafe.Add(a, uint32(U))) = dW
	n = dX
co:
	*(*int64)(unsafe.Add(a, uint32(n)+16)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = aJ
	*(*int32)(unsafe.Add(a, uint32(n))) = 0
	*(*int64)(unsafe.Add(a, uint32(o+24))) = base.I64_extend_i32_u(n)
	kp = int64(*(*uint32)(unsafe.Add(a, uint32(bu))))
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = kp | -498216206336
	ah = 3
	cc = *(*int64)(unsafe.Add(a, uint32(h+8)))
	*(*int64)(unsafe.Add(a, uint32(o+40))) = cc
	if uint64(cc) < 18446743571198377984 {
		goto c
	}
	j = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cc)&-1048576)))
	if j == 0 {
		goto c
	}
	ef = *(*int32)(unsafe.Add(a, uint32(j)+188))
	if ef != o {
		goto z
	}
	W = *(*int32)(unsafe.Add(a, uint32(j)+192))
	if uint32(ah) < uint32(W) {
		goto cp
	}
	jn = *(*int32)(unsafe.Add(a, uint32(j)+196))
	eh = jn + W
	if uint32(eh) < uint32(ah) {
		goto z
	}
	bH = 4
	bI = eh
cq:
	if uint32(ah) < uint32(W) {
		goto cr
	}
	bJ = W
cs:
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = bJ
	if uint32(bH) < uint32(bI) {
		goto ct
	}
	ei = bH
cu:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = ei - bJ
cv:
	*(*int64)(unsafe.Add(a, uint32(o+16))) = base.I64_extend_i32_u(f<<5) | -541165879296
	bK = *(*int32)(unsafe.Add(a, uint32(d)+32))
	bL = bK << 3
	aO = *(*int32)(unsafe.Add(a, uint32(d)+28))
	jt = *(*int32)(unsafe.Add(a, uint32(bA)))
	if jt != 0 {
		goto cw
	}
	if bK == 0 {
		goto n
	}
	bQ = aO
	aQ = n + 16
	eA = bL
cx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cd = *(*int64)(unsafe.Add(a, uint32(bQ)))
	*(*int64)(unsafe.Add(a, uint32(aQ))) = cd
	if uint64(cd) < 18446743571198377984 {
		goto d
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cd)&-1048576)))
	if p == 0 {
		goto d
	}
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = aQ
	eB = h + 8
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if ju != 1 {
		goto d
	}
	eC = *(*int32)(unsafe.Add(a, uint32(eB)))
	aR = *(*int32)(unsafe.Add(a, uint32(p)+256))
	eD = *(*int32)(unsafe.Add(a, uint32(aR)+12))
	if eD != 0 {
		goto cy
	}
cz:
	eH = *(*int32)(unsafe.Add(a, uint32(aR)+84))
	if eH != 0 {
		goto cA
	}
cB:
	jz = *(*int32)(unsafe.Add(a, uint32(p)+28))
	if jz != 0 {
		goto cC
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = 0
	jB = *(*int32)(unsafe.Add(a, uint32(eB)))
	*(*int32)(unsafe.Add(a, uint32(p)+28)) = jB
	jC = *(*int32)(unsafe.Add(a, uint32(p)+12))
	jD = *(*int32)(unsafe.Add(a, uint32(p)+24))
	if uint32(jC) < uint32(jD) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, p, 19)
	a = m.M
	b = m.StepsLeft
d:
	bT = 8
	eL = eA - bT
	if eL != 0 {
		bQ = bQ + bT
		aQ = aQ + bT
		eA = eL
		goto cx
	}
n:
	jE = *(*int32)(unsafe.Add(a, uint32(bA)))
	if jE != 0 {
		goto cE
	}
	if uint32(s) <= uint32(f) {
		goto h
	}
	bX = (s - f) & 7
	if bX != 0 {
		goto cF
	}
	bZ = f
cG:
	if 4294967288 < uint32(f-s) {
		goto h
	}
	eT = s - bZ
	w = n + bZ<<3
cH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	I = -523986010112
	*(*int64)(unsafe.Add(a, uint32(w+72))) = I
	eU = w - -64
	*(*int64)(unsafe.Add(a, uint32(eU))) = I
	*(*int64)(unsafe.Add(a, uint32(w+56))) = I
	*(*int64)(unsafe.Add(a, uint32(w+48))) = I
	*(*int64)(unsafe.Add(a, uint32(w+40))) = I
	*(*int64)(unsafe.Add(a, uint32(w+32))) = I
	*(*int64)(unsafe.Add(a, uint32(w+24))) = I
	*(*int64)(unsafe.Add(a, uint32(w+16))) = I
	eV = eT - 8
	if eV != 0 {
		eT = eV
		w = eU
		goto cH
	}
h:
	q = *(*int32)(unsafe.Add(a, uint32(d)))
	eW = *(*int32)(unsafe.Add(a, uint32(q)+108))
	eX = *(*int32)(unsafe.Add(a, uint32(q)+12))
	if base.B2i32(eX != 2)|base.B2i32(eW != 1) == 0 {
		goto cI
	}
	switch eX - 1 {
	case 0:
		goto cJ
	case 1:
		goto cK
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8598390
	base.Wasm_trap_unreachable()
	for {
	}
o:
	iy = *(*int32)(unsafe.Add(a, uint32(aG)))
	iz = *(*int32)(unsafe.Add(a, uint32(iy)+8))
	f = int32(uint32(iz) >> 7)
	goto g
bQ:
	iw = *(*int32)(unsafe.Add(a, uint32(e)+24))
	ix = *(*int32)(unsafe.Add(a, uint32(iw)+4))
	f = ix
	goto g
bR:
	dq = *(*int32)(unsafe.Add(a, uint32(e)+48))
	ij = *(*int32)(unsafe.Add(a, uint32(e)+108))
	if ij != 1 {
		goto cL
	}
	switch dq {
	case 0, 7:
		goto cM
	default:
	}
cL:
	dr = c + 68
	switch dq {
	case 0, 1:
		aG = dr
		goto o
	default:
	case 7:
		goto cN
	}
	iu = *(*int32)(unsafe.Add(a, uint32(dr)))
	iv = *(*int32)(unsafe.Add(a, uint32(iu)+12))
	f = iv
	goto g
cM:
	af = *(*int32)(unsafe.Add(a, uint32(e)+136))
	if af == 0 {
		goto cO
	}
	ik = *(*int32)(unsafe.Add(a, uint32(e)+336))
	il = *(*int32)(unsafe.Add(a, uint32(e)+340))
	if !(uint32(il) <= uint32(ik)) {
		im = *(*int32)(unsafe.Add(a, uint32(e)+368))
		f = im
		goto g
	}
cO:
	in = *(*int32)(unsafe.Add(a, uint32(af)+4))
	switch in {
	case 0, 1:
		aG = af
		goto o
	default:
	case 7:
		goto cP
	}
	iq = *(*int32)(unsafe.Add(a, uint32(af)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)+12))
	f = ir
	goto g
cP:
	io = *(*int32)(unsafe.Add(a, uint32(af)+24))
	ip = *(*int32)(unsafe.Add(a, uint32(io)+120))
	aG = ip + 20
	goto o
cN:
	is = *(*int32)(unsafe.Add(a, uint32(e)+68))
	it = *(*int32)(unsafe.Add(a, uint32(is)+120))
	aG = it + 20
	goto o
S:
	m.G0 = h + 32
	ak = fn
	goto N
b2:
	du = 1008
	goto b3
b4:
	dy = 25454128
	goto b5
b6:
	dD = dC
	R = 0
	dE = dB
	goto cb
b7:
	*(*int64)(unsafe.Add(a, uint32(bw+24))) = 0
	goto b8
b9:
	m.StepsLeft = b - 1
	Fn5496(m, i+4)
	a = m.M
	b = m.StepsLeft
	goto ca
cQ:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cc:
	iS = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	bx = iS
	dJ = dI << 2
cR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iT = *(*int32)(unsafe.Add(a, uint32(bx)))
	if uint32(dH-iT) <= 1048575 {
		goto m
	}
	dK = 4
	dL = dJ - dK
	if dL != 0 {
		bx = bx + dK
		dJ = dL
		goto cR
	}
	goto cd
ce:
	iU = *(*int32)(unsafe.Add(a, uint32(aH)+80))
	by = iU
	dN = dM << 2
cS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	iV = *(*int32)(unsafe.Add(a, uint32(by)))
	if uint32(dH-iV) <= 1048575 {
		goto m
	}
	dO = 4
	dP = dN - dO
	if dP != 0 {
		by = by + dO
		dN = dP
		goto cS
	}
	goto cf
cg:
	m.StepsLeft = b - 1
	iX = Fn1535(m, T, S+156)
	a = m.M
	b = m.StepsLeft
	if iX == 0 {
		goto cQ
	}
	goto ch
x:
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	jT = *(*int32)(unsafe.Add(a, uint32(jS)+796))
	if jT != 0 {
		goto cT
	}
cU:
	j5 = *(*int32)(unsafe.Add(a, uint32(h)+20))
	j6 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	*(*int32)(unsafe.Add(a, uint32(j5))) = j6
	fn = b7
	goto S
y:
	aK = 0
	C = i5 + 996
	aL = base.B2i32(bB != aK)
	if 1044481 <= uint32(B) {
		goto cV
	}
	if uint32(B) <= 4080 {
		goto cW
	}
	V = (B + 4095) & 2093056
	dY = 28 - base.I32_clz(V-1)
	m.StepsLeft = b - 1
	dZ = Fn3409(m, C, V, dY, 16, aL)
	a = m.M
	b = m.StepsLeft
	if dZ == 0 {
		goto cX
	}
	ag = dZ
cY:
	bC = ag & -1048576
	d1 = int32(uint32(ag)>>15) & 28
	d2 = bC | d1
	d3 = 1
	d4 = 12
	d5 = int32(uint32(ag) >> (uint(d4) % 32))
	d6 = d3 << (uint(d5) % 32)
	jb = *(*int32)(unsafe.Add(a, uint32(d2)+52))
	*(*int32)(unsafe.Add(a, uint32(d2)+52)) = int32(int64(d6) | int64(jb))
	bD = d5&255 + int32(uint32(V)>>(uint(d4)%32)) - d3
	d7 = int32(uint32(bD) >> 5)
	if uint32(bD) < 256 {
		goto cZ
	}
	m.StepsLeft = b - 1
	Fn10874(m, d7, 8)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	aJ = f
	goto cj
ck:
	dR = 1
	goto cl
cm:
	m.StepsLeft = b - 1
	i7 = Fn3680(m, U)
	a = m.M
	b = m.StepsLeft
	if i7 != 99 {
		goto y
	}
	dU = *(*int32)(unsafe.Add(a, uint32(U)))
	dV = dU + B
	i8 = *(*int32)(unsafe.Add(a, uint32(U)+4))
	if uint32(i8) < uint32(dV) {
		goto y
	}
	dW = dV
	dX = dU
	goto cn
A:
	if aN != 0 {
		n = aN
		goto co
	}
	m.StepsLeft = b - 1
	Fn6684(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(o+24))) = 0
	b7 = aK
	goto x
cV:
	m.StepsLeft = b - 1
	i9 = Fn3407(m, C, B, aL, 0)
	a = m.M
	b = m.StepsLeft
	aN = i9
	goto A
cW:
	m.StepsLeft = b - 1
	ja = Fn3408(m, C, B, aL, 0)
	a = m.M
	b = m.StepsLeft
	aN = ja
	goto A
T:
	aN = ee
	goto A
cX:
	m.StepsLeft = b - 1
	d0 = Fn3410(m, C, V, dY, aL)
	a = m.M
	b = m.StepsLeft
	if d0 == 0 {
		ee = aK
		goto T
	}
	ag = d0
	goto cY
B:
	ee = ag
	goto T
cZ:
	jc = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bC+d7<<2)+84)), base.Ui32(int32(1)<<(uint(bD)%32))))
	if bB != aK {
		goto c0
	}
	d9 = *(*int32)(unsafe.Add(a, uint32(C)+12))
	jg = 48
	jh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d9)+48))))
	ji = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(d9)+48)), base.Ui32(V)))
	bE = *(*int32)(unsafe.Add(a, uint32(C)+8))
	jj = *(*int32)(unsafe.Add(a, uint32(bE)+136))
	if jj != 0 {
		goto C
	}
	D = *(*int32)(unsafe.Add(a, uint32(C)+12))
	ea = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+48))))
	jk = *(*int32)(unsafe.Add(a, uint32(D)+60))
	eb = *(*int32)(unsafe.Add(a, uint32(D)+68))
	if eb == -1 {
		goto c1
	}
	bF = eb
c2:
	if uint32(bF) <= uint32(ea) {
		goto c3
	}
	ec = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(D)+72))))
	jl = *(*int32)(unsafe.Add(a, uint32(D)+84))
	ed = *(*int32)(unsafe.Add(a, uint32(D)+92))
	if ed == -1 {
		goto c4
	}
	bG = ed
c5:
	if uint32(ec) < uint32(bG) {
		goto C
	}
	m.StepsLeft = b - 1
	Fn3485(m, bE, D, 29, ec, bG)
	a = m.M
	b = m.StepsLeft
C:
	goto B
c0:
	jd = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(bC+d1)+116)), base.Ui32(d6)))
	aM = *(*int32)(unsafe.Add(a, uint32(C)+8))
	je = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[51])))
	d8 = je + V
	*(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[51]))) = d8
	jf = *(*int32)(unsafe.Add(a, uint32(aM)+uint32(_consts[52])))
	if uint32(d8) <= uint32(jf<<3) {
		goto C
	}
	m.StepsLeft = b - 1
	Fn3683(m, aM+4992)
	a = m.M
	b = m.StepsLeft
	goto B
c1:
	bF = jk
	goto c2
c3:
	m.StepsLeft = b - 1
	Fn3485(m, bE, D, 5, ea, bF)
	a = m.M
	b = m.StepsLeft
	goto B
c4:
	bG = jl
	goto c5
c6:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto cv
z:
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(j)+273)))
	if jo != 1 {
		goto c
	}
	jp = *(*int32)(unsafe.Add(a, uint32(o&-1048576)))
	if jp != 0 {
		goto c
	}
	if ef != 0 {
		goto c7
	}
c8:
	*(*int32)(unsafe.Add(a, uint32(j)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(j)+192)) = ah
	*(*int32)(unsafe.Add(a, uint32(j)+188)) = o
	jr = *(*int32)(unsafe.Add(a, uint32(j)+172))
	js = *(*int32)(unsafe.Add(a, uint32(j)+184))
	if uint32(jr) < uint32(js) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, j, 21)
	a = m.M
	b = m.StepsLeft
	goto c
cp:
	eg = 4
	if uint32(eg) < uint32(W) {
		goto z
	}
	jm = *(*int32)(unsafe.Add(a, uint32(j)+196))
	bH = eg
	bI = jm + W
	goto cq
cr:
	bJ = ah
	goto cs
ct:
	ei = bI
	goto cu
c7:
	m.StepsLeft = b - 1
	jq = Fn1126(m, j+160, j+188)
	a = m.M
	b = m.StepsLeft
	if jq == 0 {
		goto c6
	}
	goto c8
cw:
	if bK == 0 {
		goto n
	}
	ej = 8
	ek = n + ej
	bM = bL - ej
	el = 56
	if bM&el == el {
		goto c9
	}
	bN = aO
	em = 0 - (int32(uint32(bM)>>3)+1)&7
	en = ek
da:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eo = 8
	bO = en + eo
	kq = *(*int64)(unsafe.Add(a, uint32(bN)))
	*(*int64)(unsafe.Add(a, uint32(bO))) = kq
	ep = bN + eo
	eq = em + 1
	if eq != 0 {
		bN = ep
		em = eq
		en = bO
		goto da
	}
	er = ep
	es = bO
db:
	if uint32(bM) < 56 {
		goto n
	}
	aP = 0
dc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	E = aP + es
	et = 8
	u = er + aP
	kr = *(*int64)(unsafe.Add(a, uint32(u)))
	*(*int64)(unsafe.Add(a, uint32(E+et))) = kr
	eu = 16
	ks = *(*int64)(unsafe.Add(a, uint32(u+et)))
	*(*int64)(unsafe.Add(a, uint32(E+eu))) = ks
	ev = 24
	kt = *(*int64)(unsafe.Add(a, uint32(u+eu)))
	*(*int64)(unsafe.Add(a, uint32(E+ev))) = kt
	ew = 32
	ku = *(*int64)(unsafe.Add(a, uint32(u+ev)))
	*(*int64)(unsafe.Add(a, uint32(E+ew))) = ku
	ex = 40
	kv = *(*int64)(unsafe.Add(a, uint32(u+ew)))
	*(*int64)(unsafe.Add(a, uint32(E+ex))) = kv
	ey = 48
	kw = *(*int64)(unsafe.Add(a, uint32(u+ex)))
	*(*int64)(unsafe.Add(a, uint32(E+ey))) = kw
	ez = 56
	kx = *(*int64)(unsafe.Add(a, uint32(u+ey)))
	*(*int64)(unsafe.Add(a, uint32(E+ez))) = kx
	bP = -64
	ky = *(*int64)(unsafe.Add(a, uint32(u+ez)))
	*(*int64)(unsafe.Add(a, uint32(E-bP))) = ky
	if u-bP != aO+bL {
		aP = aP - bP
		goto dc
	}
	goto n
c9:
	er = aO
	es = ek
	goto db
dd:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
cy:
	jv = *(*int32)(unsafe.Add(a, uint32(aR)+8))
	bR = jv
	eE = eD << 2
de:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jw = *(*int32)(unsafe.Add(a, uint32(bR)))
	if uint32(eC-jw) <= 1048575 {
		goto d
	}
	eF = 4
	eG = eE - eF
	if eG != 0 {
		bR = bR + eF
		eE = eG
		goto de
	}
	goto cz
cA:
	jx = *(*int32)(unsafe.Add(a, uint32(aR)+80))
	bS = jx
	eI = eH << 2
df:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jy = *(*int32)(unsafe.Add(a, uint32(bS)))
	if uint32(eC-jy) <= 1048575 {
		goto d
	}
	eJ = 4
	eK = eI - eJ
	if eK != 0 {
		bS = bS + eJ
		eI = eK
		goto df
	}
	goto cB
cC:
	m.StepsLeft = b - 1
	jA = Fn1535(m, p, p+28)
	a = m.M
	b = m.StepsLeft
	if jA == 0 {
		goto dd
	}
	goto cD
cE:
	if uint32(s) <= uint32(f) {
		goto h
	}
	bU = (s - f) & 7
	if bU != 0 {
		goto dg
	}
	bW = f
dh:
	if 4294967288 < uint32(f-s) {
		goto h
	}
	eO = s - bW
	v = n + bW<<3
di:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	H = -523986010112
	*(*int64)(unsafe.Add(a, uint32(v+72))) = H
	eP = v - -64
	*(*int64)(unsafe.Add(a, uint32(eP))) = H
	*(*int64)(unsafe.Add(a, uint32(v+56))) = H
	*(*int64)(unsafe.Add(a, uint32(v+48))) = H
	*(*int64)(unsafe.Add(a, uint32(v+40))) = H
	*(*int64)(unsafe.Add(a, uint32(v+32))) = H
	*(*int64)(unsafe.Add(a, uint32(v+24))) = H
	*(*int64)(unsafe.Add(a, uint32(v+16))) = H
	eQ = eO - 8
	if eQ != 0 {
		eO = eQ
		v = eP
		goto di
	}
	goto h
dg:
	eM = bU
	bV = f<<3 + n + 16
dj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(bV))) = -523986010112
	eN = eM - 1
	if eN != 0 {
		eM = eN
		bV = bV + 8
		goto dj
	}
	bW = f + bU
	goto dh
cF:
	eR = bX
	bY = f<<3 + n + 16
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(bY))) = -523986010112
	eS = eR - 1
	if eS != 0 {
		eR = eS
		bY = bY + 8
		goto dk
	}
	bZ = f + bX
	goto cG
U:
	b7 = o
	goto x
p:
	m.StepsLeft = b - 1
	Fn5252(m, aU, o, n)
	a = m.M
	b = m.StepsLeft
	goto U
dl:
	jJ = *(*int32)(unsafe.Add(a, uint32(q)+36))
	b0 = *(*int32)(unsafe.Add(a, uint32(q)+44))
	jK = *(*int32)(unsafe.Add(a, uint32(q)+340))
	jL = *(*int32)(unsafe.Add(a, uint32(q)+336))
	e0 = jK - jL
	F = 0
	aS = *(*int32)(unsafe.Add(a, uint32(jJ)+48))
	if aS == F {
		x = F
		goto b
	}
	jM = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if jM == 0 {
		x = F
		goto b
	}
	ai = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	e1 = -2
	e2 = b0 * -480352335
	if uint32(e2) <= 1 {
		goto dm
	}
	aT = e2 & e1
dn:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+8)))
	b1 = int32(uint32(aT) >> (uint(e3) % 32))
	b2 = *(*int32)(unsafe.Add(a, uint32(ai+b1<<2)))
	if b2 == 0 {
		x = F
		goto b
	}
	e4 = 32 - e3
	if ai != 0 {
		goto do
	}
	e5 = 0
dp:
	e6 = ai + e5<<2
	if aT == b2&-2 {
		goto dq
	}
dr:
	e8 = -1
	e9 = int32(int64(e8<<(uint(e4)%32)) ^ int64(e8))
	fa = e9 & (b1 + 1)
	fb = *(*int32)(unsafe.Add(a, uint32(ai+fa<<2)))
	if fb == 0 {
		x = F
		goto b
	}
	b3 = 2
	b4 = fb
	b5 = fa
ds:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if aT == b4&-2 {
		goto dt
	}
du:
	fd = (b3 + b5) & e9
	fe = *(*int32)(unsafe.Add(a, uint32(ai+fd<<2)))
	if fe != 0 {
		b3 = b3 + 1
		b4 = fe
		b5 = fd
		goto ds
	}
	x = F
b:
	if x != 0 {
		goto dv
	}
	fg = 0
dw:
	aU = fg
	goto p
cJ:
	jI = *(*int32)(unsafe.Add(a, uint32(q)+24))
	aU = jI
	goto p
dx:
	jH = *(*int32)(unsafe.Add(a, uint32(q)+80))
	aU = jH - 32 | 3
	goto p
V:
	if eZ != 1 {
		goto dl
	}
	jG = *(*int32)(unsafe.Add(a, uint32(q)+44))
	aU = jG - 48 | 1
	goto p
cI:
	eY = *(*int32)(unsafe.Add(a, uint32(q)+48))
	if eY != 0 {
		eZ = eY
		goto V
	}
	goto U
cK:
	if eW != 1 {
		goto dx
	}
	jF = *(*int32)(unsafe.Add(a, uint32(q)+48))
	eZ = jF
	goto V
dm:
	aT = e1
	goto dn
do:
	e5 = int32(1) << (uint(e4) % 32)
	goto dp
W:
	if uint32(ff) < 2 {
		x = F
		goto b
	}
	jP = *(*int32)(unsafe.Add(a, uint32(b6)+12))
	if uint32(jP) <= uint32(e0) {
		x = F
		goto b
	}
	jQ = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	jR = *(*int32)(unsafe.Add(a, uint32(jQ+e0<<2)))
	x = jR
	goto b
dq:
	e7 = e6 + b1*20
	jN = *(*int32)(unsafe.Add(a, uint32(e7)))
	if jN == b0 {
		ff = b2
		b6 = e7
		goto W
	}
	goto dr
dt:
	fc = e6 + b5*20
	jO = *(*int32)(unsafe.Add(a, uint32(fc)))
	if jO == b0 {
		ff = b4
		b6 = fc
		goto W
	}
	goto du
dv:
	fg = x | 2
	goto dw
cT:
	fh = 16
	b8 = h + fh
	fi = 0
	jU = m.G0
	y = jU - fh
	m.G0 = y
	jV = *(*int32)(unsafe.Add(a, uint32(b8)))
	fj = *(*int32)(unsafe.Add(a, uint32(jV)+88))
	fk = *(*int32)(unsafe.Add(a, uint32(fj)+248))
	*(*int32)(unsafe.Add(a, uint32(fj)+248)) = fi
	if fk == fi {
		goto X
	}
	aj = *(*int32)(unsafe.Add(a, uint32(b8)))
	jW = *(*int32)(unsafe.Add(a, uint32(aj)+1100))
	if 1 < jW {
		goto X
	}
	b9 = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	*(*int32)(unsafe.Add(a, uint32(aj)+160)) = b9 + 1
	O = *(*int32)(unsafe.Add(a, uint32(b8)))
	ca = *(*int32)(unsafe.Add(a, uint32(O)+84))
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+1304)))
	if jX != 0 {
		cb = b9
		goto Y
	}
	jY = *(*int32)(unsafe.Add(a, uint32(O)+1100))
	if jY == 4 {
		cb = b9
		goto Y
	}
	fl = 1
	*(*uint8)(unsafe.Add(a, uint32(ca)+1304)) = uint8(fl)
	fm = 12
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = O + fm
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = fk
	jZ = *(*int32)(unsafe.Add(a, uint32(O)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = y + 4
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = jZ
	j0 = *(*int32)(unsafe.Add(a, uint32(O)+88))
	m.StepsLeft = b - 1
	Fn5501(m, j0, O, y+fm)
	a = m.M
	b = m.StepsLeft
	j1 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	j2 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(j1))) = j2
	j3 = 0
	*(*uint8)(unsafe.Add(a, uint32(ca)+1304)) = uint8(j3)
	j4 = *(*int32)(unsafe.Add(a, uint32(aj)+160))
	cb = j4 - fl
Y:
	*(*int32)(unsafe.Add(a, uint32(aj)+160)) = cb
X:
	m.G0 = y + 16
	goto cU
bq:
	m.StepsLeft = b - 1
	Fn1062(m, fo)
	a = m.M
	b = m.StepsLeft
	goto br
bi:
	kb = *(*int32)(unsafe.Add(a, uint32(l1)))
	*(*int64)(unsafe.Add(a, uint32(kb-16))) = base.I64_extend_i32_u(ak) | -498216206336
	kc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	kd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	fq = kc
	fr = kd
	goto bj
}
func Fn6951(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var ab, eO, c, B, eP, eQ, cg, ch, eR, ci, l, cj, eS, eT, eU, eV int32
	var f, aR, eW, ck, cl, eX, eY, cm, eZ, e0, e1, e2, e3, e4, e5, e6 int32
	var aS, aT, e7, C, e8, e9, P, fa, aU, cn, fb, aV, fc, aW, co, fd int32
	var aX, cp, cq, fe, ff, aY, fg, fh, fi, g, aZ, a0, fj, cr, cs, fk int32
	var fl, ct, fm, fn, fo, fp, fq, fr, fs, as, cu, ft, fu, fv, cv, fw int32
	var a1, a2, fx, fy, fz, D, fA, fB, fC, cw, fD, fE, cx, fF, fG, cy int32
	var ac, fH, j, cz, fI, fJ, cA, fK, cB, a3, fL, fM, fN, fO, cC, fP int32
	var fQ, cD, fR, fS, fT, fU, fV, fW, a4, fX, fY, fZ, f0, f1, cE, x int32
	var cF, a5, cG, cH, f2, at, au, a6, cI, cJ, a7, f3, Q, J, cK, cL int32
	var a8, f4, av, cM, f5, cN, f6, a9, cO, f7, cP, cQ, cR, ba, f8, cS int32
	var f9, cT, cU, cV, cW, R, ga, bb, gb, gc, gd, bc, cX, ge, gf, gg int32
	var gh, gi, cY, cZ, gj, d, c0, gk, gl, c1, c2, gm, c3, gn, gp, bd int32
	var c4, gq, gr, c5, ad, c6, gs, K, be, c7, gt, bf, bg, c8, gu, gv int32
	var gw, gx, gy, c9, gz, gA, gB, bh, da, gC, gD, bi, w, S, p, db int32
	var T, dc, gE, gF, dd, bj, bk, bl, de, gG, gH, gI, gJ, gK, df, ae int32
	var q, dg, U, dh, gL, gM, di, bm, bn, bo, dj, gN, gO, gP, gQ, gR int32
	var af, r, dk, V, dl, gS, gT, dm, bp, bq, br, dn, gU, gV, gW, gX int32
	var gY, gZ, do, g0, aw, ag, bs, bt, g1, g2, g3, ax, g4, g5, g6, bu int32
	var g7, dp, g8, ay, g9, bv, ha, L, dq, dr, N, ds, hb, dt, hc, hd int32
	var he, hf, hg, hh, hi, hj, hk, hl, du, hm, az, hn, ho, dv, hp, hq int32
	var dw, hr, hs, aA, ht, hu, hv, hw, hx, aB, hy, ah, bw, bx, dx, hz int32
	var E, hA, hB, hC, dy, hD, hE, dz, hF, hG, dA, dB, dC, hH, hI, hJ int32
	var hK, dD, hL, hM, hN, hO, hP, hQ, hR, h, by, hS, dE, dF, hT, hU int32
	var dG, hV, hW, hX, hY, hZ, h0, h1, h2, aC, bz, h3, F, h4, h5, W int32
	var h6, bA, dH, h7, bB, h8, bC, dI, h9, bD, dJ, dK, ia, ib, bE, ic int32
	var id, ie, i, bF, bG, ig, dL, dM, ih, ii, dN, ij, ik, il, im, in int32
	var io, ip, aD, dO, iq, ir, dP, is, it, dQ, iu, G, iv, iw, ix, dR int32
	var iy, iz, dS, iA, iB, dT, bH, bI, iC, iD, dU, aE, aF, y, aG, aH int32
	var aI, iE, iF, dV, iG, iH, dW, k, dX, e, bJ, iI, iJ, ai, iK, iL int32
	var iM, iN, n, iO, dY, iP, iQ, iR, dZ, iS, iT, iU, iV, bK, d0, H int32
	var d1, z, iW, iX, aj, d2, d3, ak, aJ, iY, bL, iZ, i0, i1, i2, i3 int32
	var i4, i5, i6, i7, i8, s, d4, X, d5, i9, ja, d6, bM, bN, bO, d7 int32
	var jb, jc, jd, je, jf, al, d8, d9, am, aK, jg, bP, jh, ji, jj, jk int32
	var jl, jm, jn, jo, jp, jq, t, ea, Y, eb, jr, js, ec, bQ, bR, bS int32
	var ed, jt, ju, jv, jw, jx, jy, bT, jz, jA, jB, jC, o, jD, ee, jE int32
	var jF, jG, ef, jH, jI, jJ, jK, bU, eg, I, eh, A, jL, jM, an, ei int32
	var ao, aL, jN, bV, jO, jP, jQ, jR, jS, jT, jU, jV, jW, jX, u, ej int32
	var Z, ek, jY, jZ, el, bW, bX, bY, em, j0, j1, j2, j3, j4, ap, en int32
	var aq, aM, j5, bZ, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, v, eo int32
	var aa, ep, kg, kh, eq, b0, b1, b2, er, ki, kj, kk, kl, km, kn, es int32
	var ko, kp, et, kq, kr, ks, kt, ar, b3, ku, kv, O, b4, kw, kx, ky int32
	var kz int32
	var eu, ev, aN, kA, b5, kB, aO, kC, b6, kD, ew, ex, ey, ez, kE, b7 int64
	var b8, kF, b9, kG, kH, eA, kI, eB, aP, kJ, ca, kK, aQ, kL, cb, kM int64
	var kN, eC, eD, eE, eF, kO, eG, cc, eH, cd, eI, eJ, eK, eL, kP, eM int64
	var ce, eN, cf int64
	_, _, _, _, _, _, _, _, _, _, _, _ = eW, eZ, fB, fN, gf, hB, hM, hS, hV, iw, iK, jz
	ab = 0
	eO = m.G0
	c = eO - 208
	m.G0 = c
	B = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(c)+196)) = B
	eP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(c)+200)) = eP
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	eu = *(*int64)(unsafe.Add(a, uint32(eQ+24)))
	cg = c + 196
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = cg
	if eu&-4294967296 != -523986010112 {
		goto U
	}
	ch = ab
V:
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = ch
	eR = *(*int32)(unsafe.Add(a, uint32(l1)))
	ev = *(*int64)(unsafe.Add(a, uint32(eR+16)))
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = B
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 184
	if ev&-4294967296 != -523986010112 {
		goto W
	}
	ci = 0
X:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = ci
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = cg
	l = c + 192
	cj = c + 204
	m.StepsLeft = b - 1
	eS = Fn6957(m, l0, cj)
	a = m.M
	b = m.StepsLeft
	if eS == 0 {
		goto Y
	}
	fv = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*int32)(unsafe.Add(a, uint32(B))) = c + 172
	*(*int32)(unsafe.Add(a, uint32(c)+172)) = B
	cv = 0
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = cv
	*(*int32)(unsafe.Add(a, uint32(c)+176)) = fv
	fw = *(*int32)(unsafe.Add(a, uint32(l1)))
	ew = *(*int64)(unsafe.Add(a, uint32(fw+32)))
	if base.B2i32(ew&-4294967296 == -523986010112)|base.B2i32(ew&255 != 2) == cv {
		goto Z
	}
	*(*int64)(unsafe.Add(a, uint32(c)+136)) = -523986010112
	dD = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = dD
	hL = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 128
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = hL
	m.StepsLeft = b - 1
	hM = Fn6961(m, l0, cj, c+136)
	a = m.M
	b = m.StepsLeft
	eB = *(*int64)(unsafe.Add(a, uint32(c)+136))
	if eB&-4294967296 == -498216206336 {
		goto aa
	}
	hP = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if hP <= 1 {
		goto ab
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = dD
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = -523986010112
	h2 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = h2
	aC = 0
	bz = c + 48
	h3 = m.G0
	F = h3 - 16
	m.G0 = F
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = aC
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = l0 + 12
	h4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = F + 4
	*(*int32)(unsafe.Add(a, uint32(F)+8)) = h4
	m.StepsLeft = b - 1
	h5 = Fn6741(m, l0, bz)
	a = m.M
	b = m.StepsLeft
	if h5 == aC {
		bE = aC
		goto C
	}
	W = l0 + 1128
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if W == h6 {
		goto ac
	}
ad:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	h7 = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = h7
	bB = l0 + 1104
	h8 = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if bB == h8 {
		goto ae
	}
af:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if W == h9 {
		goto ag
	}
ah:
	dK = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = dK
	ia = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if ia == dK {
		bE = 1
		goto C
	}
	m.StepsLeft = b - 1
	ib = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	bE = ib
C:
	ic = *(*int32)(unsafe.Add(a, uint32(F)+4))
	id = *(*int32)(unsafe.Add(a, uint32(F)+8))
	*(*int32)(unsafe.Add(a, uint32(ic))) = id
	m.G0 = F + 16
	if bE != 0 {
		goto ai
	}
	dO = aC
aj:
	iq = *(*int32)(unsafe.Add(a, uint32(c)+40))
	ir = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(iq))) = ir
	dP = dO
ak:
	is = *(*int32)(unsafe.Add(a, uint32(c)+128))
	it = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(is))) = it
	ar = c
	b3 = dP
D:
	ku = *(*int32)(unsafe.Add(a, uint32(ar)+172))
	kv = *(*int32)(unsafe.Add(a, uint32(ar)+176))
	*(*int32)(unsafe.Add(a, uint32(ku))) = kv
	O = ar
	b4 = b3
E:
	kw = *(*int32)(unsafe.Add(a, uint32(O)+184))
	kx = *(*int32)(unsafe.Add(a, uint32(O)+188))
	*(*int32)(unsafe.Add(a, uint32(kw))) = kx
	ky = *(*int32)(unsafe.Add(a, uint32(O)+196))
	kz = *(*int32)(unsafe.Add(a, uint32(O)+200))
	*(*int32)(unsafe.Add(a, uint32(ky))) = kz
	m.G0 = O + 208
	m.StepsLeft = b
	return b4 & 1
U:
	ch = base.I32_wrap_i64(eu)
	goto V
W:
	ci = base.I32_wrap_i64(ev)
	goto X
Y:
	eT = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if eT <= 1 {
		goto al
	}
	*(*int64)(unsafe.Add(a, uint32(c)+48)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = l0 + 52
	e6 = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 40
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = e6
	aS = c + 48
	aT = 0
	e7 = m.G0
	C = e7 - 16
	m.G0 = C
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = aT
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = l0 + 12
	e8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = C + 4
	*(*int32)(unsafe.Add(a, uint32(C)+8)) = e8
	m.StepsLeft = b - 1
	e9 = Fn6741(m, l0, aS)
	a = m.M
	b = m.StepsLeft
	if e9 == aT {
		aY = aT
		goto F
	}
	P = l0 + 1128
	fa = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if P == fa {
		goto am
	}
an:
	*(*int32)(unsafe.Add(a, uint32(l0)+1100)) = 0
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+1140))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = fb
	aV = l0 + 1104
	fc = *(*int32)(unsafe.Add(a, uint32(l0)+1104))
	if aV == fc {
		goto ao
	}
ap:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	fd = *(*int32)(unsafe.Add(a, uint32(l0)+1128))
	if P == fd {
		goto aq
	}
ar:
	cq = 0
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = cq
	fe = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(l0)+1260))))
	if fe == cq {
		aY = 1
		goto F
	}
	m.StepsLeft = b - 1
	ff = Fn5615(m, l0)
	a = m.M
	b = m.StepsLeft
	aY = ff
F:
	fg = *(*int32)(unsafe.Add(a, uint32(C)+4))
	fh = *(*int32)(unsafe.Add(a, uint32(C)+8))
	*(*int32)(unsafe.Add(a, uint32(fg))) = fh
	m.G0 = C + 16
	if aY != 0 {
		goto as
	}
	cu = ab
at:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+40))
	fu = *(*int32)(unsafe.Add(a, uint32(c)+44))
	*(*int32)(unsafe.Add(a, uint32(ft))) = fu
	O = c
	b4 = cu
	goto E
al:
	eU = 8637704
	eV = m.G0
	f = eV - 96
	m.G0 = f
	aR = *(*int32)(unsafe.Add(a, uint32(l)))
	aN = *(*int64)(unsafe.Add(a, uint32(aR+16)))
	if base.I32_wrap_i64(aN)&1 != 0 {
		goto n
	}
	if base.B2i32(aN&8 == 0) == 0 {
		goto au
	}
	ck = 32
	kA = *(*int64)(unsafe.Add(a, uint32(aR+ck)))
	cl = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = cl
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = kA
	eX = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = eX
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cl
	b5 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = b5
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = f + 8
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = f + 24
	eY = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = f + 60
	*(*int64)(unsafe.Add(a, uint32(f)+80)) = b5
	*(*int64)(unsafe.Add(a, uint32(f)+72)) = b5
	*(*int32)(unsafe.Add(a, uint32(f)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(f)+60)) = l0 + 56
	cm = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(cm)
	*(*int32)(unsafe.Add(a, uint32(f)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(f)+40)) = f + 88
	*(*int32)(unsafe.Add(a, uint32(f)+64)) = eY
	kB = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(f)+88)) = kB
	m.StepsLeft = b - 1
	eZ = Fn5157(m, l0, f+ck, 8637704, f+40, f+16, cm)
	a = m.M
	b = m.StepsLeft
	e0 = *(*int32)(unsafe.Add(a, uint32(f)+60))
	e1 = *(*int32)(unsafe.Add(a, uint32(f)+64))
	*(*int32)(unsafe.Add(a, uint32(e0))) = e1
	e2 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	e3 = *(*int32)(unsafe.Add(a, uint32(f)+12))
	*(*int32)(unsafe.Add(a, uint32(e2))) = e3
	e4 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	e5 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	*(*int32)(unsafe.Add(a, uint32(e4))) = e5
n:
	m.G0 = f + 96
	O = c
	b4 = ab
	goto E
au:
	if aN&16 != 0 {
		goto n
	}
	*(*int64)(unsafe.Add(a, uint32(aR+16))) = aN&4294967278 | -541165879280
	m.StepsLeft = b - 1
	eW = Fn1950(m, l0, l, eU, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	goto n
am:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aU = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aU + 3816
	cn = *(*int32)(unsafe.Add(a, uint32(aU)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cn
	*(*int32)(unsafe.Add(a, uint32(cn))) = P
	*(*int32)(unsafe.Add(a, uint32(aU)+3820)) = P
	goto an
ao:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	aW = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = aW + 3936
	co = *(*int32)(unsafe.Add(a, uint32(aW)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = co
	*(*int32)(unsafe.Add(a, uint32(co))) = aV
	*(*int32)(unsafe.Add(a, uint32(aW)+3940)) = aV
	goto ap
aq:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = aX + 3816
	cp = *(*int32)(unsafe.Add(a, uint32(aX)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = cp
	*(*int32)(unsafe.Add(a, uint32(cp))) = P
	*(*int32)(unsafe.Add(a, uint32(aX)+3820)) = P
	goto ar
as:
	fi = m.G0
	g = fi - 96
	m.G0 = g
	aZ = 1
	a0 = *(*int32)(unsafe.Add(a, uint32(l)))
	aO = *(*int64)(unsafe.Add(a, uint32(a0+16)))
	if base.I32_wrap_i64(aO)&aZ != 0 {
		as = aZ
		goto o
	}
	if base.B2i32(aO&8 == 0) == 0 {
		goto av
	}
	cr = 32
	kC = *(*int64)(unsafe.Add(a, uint32(a0+cr)))
	cs = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = cs
	*(*int64)(unsafe.Add(a, uint32(g)+32)) = kC
	fk = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = fk
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = cs
	b6 = -523986010112
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = b6
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = g + 8
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = g + 24
	fl = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = g + 60
	*(*int64)(unsafe.Add(a, uint32(g)+80)) = b6
	*(*int64)(unsafe.Add(a, uint32(g)+72)) = b6
	*(*int32)(unsafe.Add(a, uint32(g)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(g)+60)) = l0 + 56
	ct = 0
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(ct)
	*(*int32)(unsafe.Add(a, uint32(g)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(g)+40)) = g + 88
	*(*int32)(unsafe.Add(a, uint32(g)+64)) = fl
	kD = *(*int64)(unsafe.Add(a, uint32(aS)))
	*(*int64)(unsafe.Add(a, uint32(g)+88)) = kD
	m.StepsLeft = b - 1
	fm = Fn5157(m, l0, g+cr, 8637704, g+40, g+16, ct)
	a = m.M
	b = m.StepsLeft
	fn = *(*int32)(unsafe.Add(a, uint32(g)+60))
	fo = *(*int32)(unsafe.Add(a, uint32(g)+64))
	*(*int32)(unsafe.Add(a, uint32(fn))) = fo
	fp = *(*int32)(unsafe.Add(a, uint32(g)+8))
	fq = *(*int32)(unsafe.Add(a, uint32(g)+12))
	*(*int32)(unsafe.Add(a, uint32(fp))) = fq
	fr = *(*int32)(unsafe.Add(a, uint32(g)+24))
	fs = *(*int32)(unsafe.Add(a, uint32(g)+28))
	*(*int32)(unsafe.Add(a, uint32(fr))) = fs
	as = fm
o:
	m.G0 = g + 96
	cu = as
	goto at
av:
	if aO&16 != 0 {
		as = aZ
		goto o
	}
	*(*int64)(unsafe.Add(a, uint32(a0+16))) = aO&4294967278 | -541165879280
	m.StepsLeft = b - 1
	fj = Fn1950(m, l0, l, aS, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	as = fj
	goto o
G:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = k + 52
	kN = int64(*(*uint32)(unsafe.Add(a, uint32(dX))))
	iI = *(*int32)(unsafe.Add(a, uint32(k)+52))
	*(*int32)(unsafe.Add(a, uint32(k)+52)) = e + 40
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = iI
	*(*int64)(unsafe.Add(a, uint32(e)+48)) = kN | -498216206336
	iJ = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = e + 128
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = bJ
	ai = 0
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = ai
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = iJ
	iK = 8637760
	iL = *(*int32)(unsafe.Add(a, uint32(k)+112))
	iM = *(*int32)(unsafe.Add(a, uint32(iL)+uint32(_consts[4])))
	iN = m.G0
	n = iN - 32
	m.G0 = n
	iO = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = n + 12
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = ai
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = k + 20
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = iO
	dY = *(*int32)(unsafe.Add(a, _consts[6]))
	if dY == ai {
		goto aw
	}
	iT = *(*int32)(unsafe.Add(a, uint32(k)+88))
	iU = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	iV = Fn5881(m, k, 25515592, iT, dY, iU, 0)
	a = m.M
	b = m.StepsLeft
	bK = iV
ax:
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = bK
	if bK != 0 {
		goto H
	}
	z = 0
I:
	iW = *(*int32)(unsafe.Add(a, uint32(n)+12))
	iX = *(*int32)(unsafe.Add(a, uint32(n)+16))
	*(*int32)(unsafe.Add(a, uint32(iW))) = iX
	m.G0 = n + 32
	if z != 0 {
		goto ay
	}
	et = ai
az:
	kq = *(*int32)(unsafe.Add(a, uint32(e)+128))
	kr = *(*int32)(unsafe.Add(a, uint32(e)+132))
	*(*int32)(unsafe.Add(a, uint32(kq))) = kr
	ks = *(*int32)(unsafe.Add(a, uint32(e)+40))
	kt = *(*int32)(unsafe.Add(a, uint32(e)+44))
	*(*int32)(unsafe.Add(a, uint32(ks))) = kt
	ar = e
	b3 = et
	goto D
m:
	*(*int32)(unsafe.Add(a, uint32(y)+104)) = 25516972
	iE = *(*int32)(unsafe.Add(a, uint32(y)+108))
	iF = *(*int32)(unsafe.Add(a, uint32(y)+112))
	*(*int32)(unsafe.Add(a, uint32(iE))) = iF
	dV = *(*int32)(unsafe.Add(a, uint32(y)+116))
	if dV != 4 {
		goto aA
	}
aB:
	*(*int32)(unsafe.Add(a, uint32(y)+128)) = 25516932
	iG = *(*int32)(unsafe.Add(a, uint32(y)+132))
	iH = *(*int32)(unsafe.Add(a, uint32(y)+136))
	*(*int32)(unsafe.Add(a, uint32(iG))) = iH
	dW = *(*int32)(unsafe.Add(a, uint32(y)+152))
	if dW != 0 {
		goto aC
	}
aD:
	if aH == 0 {
		ar = y
		b3 = aG
		goto D
	}
	k = aE
	dX = aF
	e = y
	bJ = aI
	goto G
J:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25355276
	iC = *(*int32)(unsafe.Add(a, uint32(c)+44))
	iD = *(*int32)(unsafe.Add(a, uint32(c)+48))
	*(*int32)(unsafe.Add(a, uint32(iC))) = iD
	dU = *(*int32)(unsafe.Add(a, uint32(c)+56))
	if dU == cE {
		aE = l0
		aF = l1
		y = c
		aG = bH
		aH = bI
		aI = B
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, dU)
	a = m.M
	b = m.StepsLeft
	aE = l0
	aF = l1
	y = c
	aG = bH
	aH = bI
	aI = B
	goto m
aE:
	dQ = 0
	iu = m.G0
	G = iu - 16
	m.G0 = G
	iv = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if iv <= 1 {
		goto aF
	}
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(G))) = l0 + 52
	ix = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = G
	*(*int32)(unsafe.Add(a, uint32(G)+4)) = ix
	dR = G + 8
	m.StepsLeft = b - 1
	iy = Fn5187(m, l0, dR)
	a = m.M
	b = m.StepsLeft
	if iy != 0 {
		goto aG
	}
	dS = 0
aH:
	iA = *(*int32)(unsafe.Add(a, uint32(G)))
	iB = *(*int32)(unsafe.Add(a, uint32(G)+4))
	*(*int32)(unsafe.Add(a, uint32(iA))) = iB
	dT = dS
aI:
	m.G0 = G + 16
	bH = dT
	bI = dQ
	goto J
Z:
	a1 = 0
	*(*int32)(unsafe.Add(a, uint32(c)+160)) = a1
	*(*int64)(unsafe.Add(a, uint32(c)+152)) = 0
	*(*int64)(unsafe.Add(a, uint32(c)+144)) = 27
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = 25516932
	a2 = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = a2
	fx = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = fx
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 108
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = a1
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = 25516972
	*(*int64)(unsafe.Add(a, uint32(c)+116)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+112)) = c + 128 | 4
	*(*int32)(unsafe.Add(a, uint32(c)+108)) = a2
	m.StepsLeft = b - 1
	fy = Fn7031(m, l0, c+204, c+144, c+116)
	a = m.M
	b = m.StepsLeft
	if fy == a1 {
		goto aJ
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+120))
	if ac == 0 {
		goto aK
	}
	f1 = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = c + 44
	*(*int64)(unsafe.Add(a, uint32(c)+60)) = 34359738368
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = 25355296
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = l0 | 1
	cE = c + 68
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = f1
	x = c + 52
	if 9 <= uint32(ac) {
		goto aL
	}
	bb = ac
aM:
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = B
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 0
	gb = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = gb
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = l0 + 52
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = -523986010112
	gc = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = c + 8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = gc
	if bb != 0 {
		goto aN
	}
aO:
	gj = m.G0
	d = gj - 160
	m.G0 = d
	c0 = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	gk = *(*int32)(unsafe.Add(a, uint32(c0)+72))
	gl = *(*int32)(unsafe.Add(a, uint32(gk+56)))
	c1 = *(*int32)(unsafe.Add(a, uint32(gl)+512))
	if c1 != 0 {
		goto aP
	}
	c3 = c0 + 72
	m.StepsLeft = b - 1
	gn = Fn6632(m, l0, c3, 64, 1)
	a = m.M
	b = m.StepsLeft
	if gn == 0 {
		goto aQ
	}
	bd = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = bd
	c4 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = c4
	gq = *(*int32)(unsafe.Add(a, uint32(c3)))
	gr = *(*int32)(unsafe.Add(a, uint32(gq+56)))
	c5 = *(*int32)(unsafe.Add(a, uint32(gr)+512))
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = c5
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 148
	if c5 == 0 {
		goto aR
	}
	ad = bd
	c6 = d + 156
aS:
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 128
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = 25380696
	K = 0
	*(*int32)(unsafe.Add(a, uint32(d)+144)) = K
	be = l0 + 56
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = be
	*(*int32)(unsafe.Add(a, uint32(d)+132)) = gs
	c7 = d + 136
	m.StepsLeft = b - 1
	gt = Fn1967(m, l0, c6, c7, K)
	a = m.M
	b = m.StepsLeft
	if gt == K {
		aA = K
		goto p
	}
	bf = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if bf == 0 {
		goto aT
	}
	gB = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + 88 | 4
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = 25380716
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = be
	*(*int32)(unsafe.Add(a, uint32(d)+96)) = gB
	m.StepsLeft = b - 1
	bh = Fn1190(m, l0)
	a = m.M
	b = m.StepsLeft
	if bh != 0 {
		goto aU
	}
	dw = K
aV:
	hr = *(*int32)(unsafe.Add(a, uint32(d)+92))
	hs = *(*int32)(unsafe.Add(a, uint32(d)+96))
	*(*int32)(unsafe.Add(a, uint32(hr))) = hs
	aA = dw
p:
	ht = *(*int32)(unsafe.Add(a, uint32(d)+128))
	hu = *(*int32)(unsafe.Add(a, uint32(d)+132))
	*(*int32)(unsafe.Add(a, uint32(ht))) = hu
	hv = *(*int32)(unsafe.Add(a, uint32(d)+148))
	hw = *(*int32)(unsafe.Add(a, uint32(d)+152))
	ah = aA
	bw = hw
	bx = hv
K:
	*(*int32)(unsafe.Add(a, uint32(bx))) = bw
	m.G0 = d + 160
	*(*int32)(unsafe.Add(a, uint32(c)+180)) = ah
	if ah == 0 {
		goto L
	}
	dB = ah
	dC = 1
aW:
	hH = *(*int32)(unsafe.Add(a, uint32(c)+8))
	hI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	*(*int32)(unsafe.Add(a, uint32(hH))) = hI
	hJ = *(*int32)(unsafe.Add(a, uint32(c)+28))
	hK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(hJ))) = hK
	bH = dB
	bI = dC
	goto J
aJ:
	fz = m.G0
	D = fz - 16
	m.G0 = D
	fA = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if fA <= 1 {
		goto aX
	}
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(D))) = l0 + 52
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = D
	*(*int32)(unsafe.Add(a, uint32(D)+4)) = fC
	cw = D + 8
	m.StepsLeft = b - 1
	fD = Fn5187(m, l0, cw)
	a = m.M
	b = m.StepsLeft
	if fD != 0 {
		goto aY
	}
	cx = 0
aZ:
	fF = *(*int32)(unsafe.Add(a, uint32(D)))
	fG = *(*int32)(unsafe.Add(a, uint32(D)+4))
	*(*int32)(unsafe.Add(a, uint32(fF))) = fG
	cy = cx
a0:
	m.G0 = D + 16
	aE = l0
	aF = l1
	y = c
	aG = cy
	aH = ab
	aI = B
	goto m
aX:
	m.StepsLeft = b - 1
	fB = Fn1981(m, l0, l, 8637704)
	a = m.M
	b = m.StepsLeft
	cy = 0
	goto a0
aY:
	m.StepsLeft = b - 1
	fE = Fn1981(m, l0, l, cw)
	a = m.M
	b = m.StepsLeft
	cx = fE
	goto aZ
aK:
	fH = m.G0
	j = fH - 48
	m.G0 = j
	cz = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(j)+20)) = cz
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = fI
	fJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	ex = *(*int64)(unsafe.Add(a, uint32(fJ+24)))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 20
	if ex&-4294967296 != -523986010112 {
		goto a1
	}
	cA = 0
a2:
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = cA
	fK = *(*int32)(unsafe.Add(a, uint32(l1)))
	ey = *(*int64)(unsafe.Add(a, uint32(fK+32)))
	if ey&-4294967296 == -523986010112 {
		goto a3
	}
	cB = base.I32_wrap_i64(ey)
a4:
	m.StepsLeft = b - 1
	a3 = Fn6963(m, l0, j+28, cB&255)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = cz
	*(*int32)(unsafe.Add(a, uint32(j)+16)) = a3
	fL = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = j + 8
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = fL
	if a3 == 0 {
		goto a5
	}
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = l0 + 52
	fT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j + 32
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = fT
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = base.I64_extend_i32_u(a3) | -498216206336
	m.StepsLeft = b - 1
	fU = Fn1963(m, l0, l, j+40)
	a = m.M
	b = m.StepsLeft
	fV = *(*int32)(unsafe.Add(a, uint32(j)+32))
	fW = *(*int32)(unsafe.Add(a, uint32(j)+36))
	*(*int32)(unsafe.Add(a, uint32(fV))) = fW
	a4 = fU
M:
	fX = *(*int32)(unsafe.Add(a, uint32(j)+8))
	fY = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(fX))) = fY
	fZ = *(*int32)(unsafe.Add(a, uint32(j)+20))
	f0 = *(*int32)(unsafe.Add(a, uint32(j)+24))
	*(*int32)(unsafe.Add(a, uint32(fZ))) = f0
	m.G0 = j + 48
	aE = l0
	aF = l1
	y = c
	aG = a4
	aH = ab
	aI = B
	goto m
a1:
	cA = base.I32_wrap_i64(ex)
	goto a2
a3:
	cB = 3
	goto a4
a5:
	fM = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if fM <= 1 {
		goto a6
	}
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = l0 + 52
	fO = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = j + 32
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = fO
	cC = j + 40
	m.StepsLeft = b - 1
	fP = Fn5187(m, l0, cC)
	a = m.M
	b = m.StepsLeft
	if fP != 0 {
		goto a7
	}
	cD = 0
a8:
	fR = *(*int32)(unsafe.Add(a, uint32(j)+32))
	fS = *(*int32)(unsafe.Add(a, uint32(j)+36))
	*(*int32)(unsafe.Add(a, uint32(fR))) = fS
	a4 = cD
	goto M
a6:
	m.StepsLeft = b - 1
	fN = Fn1981(m, l0, l, 8637704)
	a = m.M
	b = m.StepsLeft
	a4 = 0
	goto M
a7:
	m.StepsLeft = b - 1
	fQ = Fn1981(m, l0, l, cC)
	a = m.M
	b = m.StepsLeft
	cD = fQ
	goto a8
aL:
	if ac != 1 {
		goto a9
	}
	at = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if at == c+68 {
		Q = 16
		J = at
		goto q
	}
	au = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if au == 0 {
		goto ba
	}
	if 268435455 < uint32(au) {
		goto r
	}
	a6 = 1
	cI = 3
	cJ = au << (uint(cI) % 32)
	Q = au<<(uint(a6)%32) | base.B2i32(uint32(cI) < uint32(a6<<(uint(0-base.I32_clz(cJ-a6))%32)-cJ))
	J = at
q:
	if c+68 == J {
		goto bb
	}
	cQ = Q << 2
	m.StepsLeft = b - 1
	cR = Fn1064(m, J, cQ)
	a = m.M
	b = m.StepsLeft
	if cR != 0 {
		cU = cR
		goto N
	}
	ba = *(*int32)(unsafe.Add(a, uint32(x)))
	if ba&1 == 0 {
		goto bc
	}
	cS = ba & -2
	f9 = *(*int32)(unsafe.Add(a, uint32(cS)+112))
	m.StepsLeft = b - 1
	cT = Fn5610(m, f9, 2, cQ, J, cS)
	a = m.M
	b = m.StepsLeft
	if cT != 0 {
		cU = cT
		goto N
	}
	R = 0
h:
	if R == 0 {
		goto aE
	}
	ga = *(*int32)(unsafe.Add(a, uint32(c)+120))
	bb = ga
	goto aM
r:
	a7 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a7&1 != 0 {
		goto bd
	}
	f3 = 1
	*(*uint8)(unsafe.Add(a, uint32(a7)+74)) = uint8(f3)
	R = 0
	goto h
a9:
	cF = *(*int32)(unsafe.Add(a, uint32(x)+8))
	a5 = cF + ac
	if base.B2i32(uint32(a5) < uint32(cF))|base.B2i32(268435455 < uint32(a5)) != 0 {
		goto r
	}
	cG = 2
	cH = (0 - base.I32_clz(a5<<(uint(cG)%32)-1)) & 31
	if uint32(cH) < uint32(cG) {
		goto r
	}
	f2 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	Q = int32(uint32(int32(1)<<(uint(cH)%32)) >> 2)
	J = f2
	goto q
ba:
	Q = 1
	J = at
	goto q
bd:
	m.StepsLeft = b - 1
	Fn6732(m, a7&-2)
	a = m.M
	b = m.StepsLeft
	R = 0
	goto h
O:
	R = cW
	goto h
P:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = Q
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = cV
	cW = 1
	goto O
bb:
	cK = Q << 2
	m.StepsLeft = b - 1
	cL = Fn1061(m, cK)
	a = m.M
	b = m.StepsLeft
	if cL == 0 {
		goto be
	}
	a9 = cL
	cO = J
bf:
	f7 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cP = f7 << 2
	if cP != 0 {
		goto bg
	}
bh:
	cV = a9
	goto P
be:
	a8 = *(*int32)(unsafe.Add(a, uint32(x)))
	if a8&1 == 0 {
		goto bi
	}
	av = 0
	cM = a8 & -2
	f5 = *(*int32)(unsafe.Add(a, uint32(cM)+112))
	m.StepsLeft = b - 1
	cN = Fn5610(m, f5, av, cK, av, cM)
	a = m.M
	b = m.StepsLeft
	if cN == av {
		cW = av
		goto O
	}
	f6 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	a9 = cN
	cO = f6
	goto bf
bi:
	f4 = 1
	*(*uint8)(unsafe.Add(a, uint32(a8)+73)) = uint8(f4)
	R = 0
	goto h
bg:
	base.MemoryCopy(m, a9, cO, cP)
	goto bh
N:
	cV = cU
	goto P
bc:
	f8 = 1
	*(*uint8)(unsafe.Add(a, uint32(ba)+73)) = uint8(f8)
	R = 0
	goto h
L:
	dx = 0
	hz = m.G0
	E = hz - 16
	m.G0 = E
	hA = *(*int32)(unsafe.Add(a, uint32(l0)+1100))
	if hA <= 1 {
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(E))) = l0 + 52
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = E
	*(*int32)(unsafe.Add(a, uint32(E)+4)) = hC
	dy = E + 8
	m.StepsLeft = b - 1
	hD = Fn5187(m, l0, dy)
	a = m.M
	b = m.StepsLeft
	if hD != 0 {
		goto bk
	}
	dz = 0
bl:
	hF = *(*int32)(unsafe.Add(a, uint32(E)))
	hG = *(*int32)(unsafe.Add(a, uint32(E)+4))
	*(*int32)(unsafe.Add(a, uint32(hF))) = hG
	dA = dz
bm:
	m.G0 = E + 16
	dB = dA
	dC = dx
	goto aW
aN:
	gd = *(*int32)(unsafe.Add(a, uint32(c)+116))
	bc = gd
	cX = bb << 2
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ge = *(*int32)(unsafe.Add(a, uint32(bc)))
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = ge
	m.StepsLeft = b - 1
	gf = Fn6961(m, l0, c+36, c+16)
	a = m.M
	b = m.StepsLeft
	ez = *(*int64)(unsafe.Add(a, uint32(c)+16))
	if ez&-4294967296 != -498216206336 {
		goto L
	}
	gg = *(*int32)(unsafe.Add(a, uint32(c)+56))
	gh = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*uint32)(unsafe.Add(a, uint32(gg+gh<<2))) = uint32(ez)
	gi = *(*int32)(unsafe.Add(a, uint32(c)+60))
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = gi + 1
	cY = 4
	cZ = cX - cY
	if cZ != 0 {
		bc = bc + cY
		cX = cZ
		goto bn
	}
	goto aO
bo:
	hx = m.G0
	aB = hx - 16
	m.G0 = aB
	*(*int32)(unsafe.Add(a, uint32(aB)+4)) = dt
	*(*int32)(unsafe.Add(a, uint32(aB))) = ag
	m.StepsLeft = b - 1
	hy = Fn10873(m, 8584077, aB)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = hy
	base.Wasm_trap_unreachable()
	for {
	}
aR:
	ah = 0
	bw = c4
	bx = bd
	goto K
aP:
	*(*int32)(unsafe.Add(a, uint32(d)+156)) = c1
	c2 = l0 + 12
	*(*int32)(unsafe.Add(a, uint32(d)+148)) = c2
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 148
	*(*int32)(unsafe.Add(a, uint32(d)+152)) = gm
	ad = c2
	c6 = d + 156
	goto aS
aQ:
	gp = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 148
	ah = 0
	bw = gp
	bx = l0 + 12
	goto K
aT:
	m.StepsLeft = b - 1
	bg = Fn1190(m, l0)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = ad
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bg
	c8 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = c8
	if bg == 0 {
		goto bp
	}
	*(*int32)(unsafe.Add(a, uint32(d)+88)) = l0 + 52
	gu = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = d + 88
	*(*int32)(unsafe.Add(a, uint32(d)+92)) = gu
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = base.I64_extend_i32_u(bg) | -498216206336
	m.StepsLeft = b - 1
	gv = Fn1951(m, l0, c7, d+96)
	a = m.M
	b = m.StepsLeft
	gw = *(*int32)(unsafe.Add(a, uint32(d)+136))
	gx = *(*int32)(unsafe.Add(a, uint32(d)+88))
	gy = *(*int32)(unsafe.Add(a, uint32(d)+92))
	*(*int32)(unsafe.Add(a, uint32(gx))) = gy
	if gv != 0 {
		goto bq
	}
	c9 = 0
br:
	gz = *(*int32)(unsafe.Add(a, uint32(d)+48))
	gA = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(gz))) = gA
	aA = c9
	goto p
bp:
	*(*int32)(unsafe.Add(a, uint32(ad))) = c8
	aA = K
	goto p
bq:
	c9 = gw
	goto br
aU:
	*(*int32)(unsafe.Add(a, uint32(d)+112)) = bh
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = base.I64_extend_i32_u(bh) | -498216206336
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = ad
	da = 0
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = da
	gC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 76
	*(*int32)(unsafe.Add(a, uint32(d)+80)) = gC
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = da
	gD = 45
	*(*uint8)(unsafe.Add(a, uint32(d)+56)) = uint8(gD)
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = 0
	bi = d + 48
	m.StepsLeft = b - 1
	w = Fn6851(m, l0, 25377592, 8637760, bi)
	a = m.M
	b = m.StepsLeft
	if w != 0 {
		goto bs
	}
	dv = K
bt:
	hp = *(*int32)(unsafe.Add(a, uint32(d)+76))
	hq = *(*int32)(unsafe.Add(a, uint32(d)+80))
	*(*int32)(unsafe.Add(a, uint32(hp))) = hq
	dw = dv
	goto aV
bs:
	kE = int64(*(*uint32)(unsafe.Add(a, uint32(d)+136)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = kE | -498216206336
	S = 0
	b7 = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(w+16))) = b7
	if uint64(b7) < 18446743571198377984 {
		goto a
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b7)&-1048576)))
	if p == 0 {
		goto a
	}
	db = *(*int32)(unsafe.Add(a, uint32(p)+188))
	if db != w {
		goto s
	}
	T = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if uint32(S) < uint32(T) {
		goto bu
	}
	gF = *(*int32)(unsafe.Add(a, uint32(p)+196))
	dd = gF + T
	if uint32(dd) < uint32(S) {
		goto s
	}
	bj = 1
	bk = dd
bv:
	if uint32(S) < uint32(T) {
		goto bw
	}
	bl = T
bx:
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = bl
	if uint32(bj) < uint32(bk) {
		goto by
	}
	de = bj
bz:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = de - bl
bA:
	df = w + 24
	*(*int64)(unsafe.Add(a, uint32(df))) = -541165879295
	ae = 2
	b8 = *(*int64)(unsafe.Add(a, uint32(d+104)))
	*(*int64)(unsafe.Add(a, uint32(w+32))) = b8
	if uint64(b8) < 18446743571198377984 {
		goto b
	}
	q = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b8)&-1048576)))
	if q == 0 {
		goto b
	}
	dg = *(*int32)(unsafe.Add(a, uint32(q)+188))
	if dg != w {
		goto t
	}
	U = *(*int32)(unsafe.Add(a, uint32(q)+192))
	if uint32(ae) < uint32(U) {
		goto bB
	}
	gM = *(*int32)(unsafe.Add(a, uint32(q)+196))
	di = gM + U
	if uint32(di) < uint32(ae) {
		goto t
	}
	bm = 3
	bn = di
bC:
	if uint32(ae) < uint32(U) {
		goto bD
	}
	bo = U
bE:
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = bo
	if uint32(bm) < uint32(bn) {
		goto bF
	}
	dj = bm
bG:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = dj - bo
bH:
	kF = int64(*(*uint32)(unsafe.Add(a, uint32(d)+140)))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = kF | -498216206336
	af = 3
	b9 = *(*int64)(unsafe.Add(a, uint32(bi)))
	*(*int64)(unsafe.Add(a, uint32(w+40))) = b9
	if uint64(b9) < 18446743571198377984 {
		goto c
	}
	r = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(b9)&-1048576)))
	if r == 0 {
		goto c
	}
	dk = *(*int32)(unsafe.Add(a, uint32(r)+188))
	if dk != w {
		goto u
	}
	V = *(*int32)(unsafe.Add(a, uint32(r)+192))
	if uint32(af) < uint32(V) {
		goto bI
	}
	gT = *(*int32)(unsafe.Add(a, uint32(r)+196))
	dm = gT + V
	if uint32(dm) < uint32(af) {
		goto u
	}
	bp = 4
	bq = dm
bJ:
	if uint32(af) < uint32(V) {
		goto bK
	}
	br = V
bL:
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = br
	if uint32(bp) < uint32(bq) {
		goto bM
	}
	dn = bp
bN:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = dn - br
bO:
	*(*int32)(unsafe.Add(a, uint32(d)+84)) = w
	*(*int64)(unsafe.Add(a, uint32(df))) = base.I64_extend_i32_u(bf) | -541165879296
	gZ = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	do = 52
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = d + do
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = 25380696
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = be
	g0 = *(*int32)(unsafe.Add(a, uint32(d)+136))
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = g0
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = gZ
	aw = l0 + do
	ag = 0
	bs = S
bP:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bt = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	g1 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	g2 = *(*int32)(unsafe.Add(a, uint32(g1)))
	g3 = *(*int32)(unsafe.Add(a, uint32(g2)))
	ax = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	g4 = *(*int32)(unsafe.Add(a, uint32(ax)+792))
	*(*int32)(unsafe.Add(a, uint32(ax)+792)) = g4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = ax
	g5 = *(*int32)(unsafe.Add(a, uint32(ax)+4))
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = g5
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = -523986010112
	m.StepsLeft = b - 1
	g6 = Fn1173(m, l0, d+112, d+32)
	a = m.M
	b = m.StepsLeft
	bu = *(*int32)(unsafe.Add(a, uint32(l0)+88))
	*(*int32)(unsafe.Add(a, uint32(l0)+88)) = bt
	if bt != 0 {
		goto bQ
	}
	dp = 0
bR:
	*(*int32)(unsafe.Add(a, uint32(l0)+84)) = dp
	if bu != 0 {
		goto bS
	}
bT:
	ay = 0
	if g6 == ay {
		az = ay
		goto v
	}
	g9 = 8637704
	bv = 0
	ha = m.G0
	L = ha - 16
	m.G0 = L
	dq = 1
	dr = 8637760
	m.StepsLeft = b - 1
	N = Fn6769(m, l0, 1017, dq, bv, dr, 25380944, dr, dq, bv)
	a = m.M
	b = m.StepsLeft
	if N == bv {
		goto Q
	}
	kG = int64(*(*uint32)(unsafe.Add(a, _consts[55])))
	if kG<<32 == -498216206336 {
		goto bU
	}
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = base.I64_extend_i32_u(ag) | -541165879296
	ds = L + 8
	m.StepsLeft = b - 1
	Fn1121(m, N, 4, ds)
	a = m.M
	b = m.StepsLeft
	kH = int64(*(*uint32)(unsafe.Add(a, uint32(d+84))))
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = kH | -498216206336
	m.StepsLeft = b - 1
	Fn1121(m, N, 5, ds)
	a = m.M
	b = m.StepsLeft
Q:
	m.G0 = L + 16
	if N == 0 {
		az = ay
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = aw
	hb = *(*int32)(unsafe.Add(a, uint32(aw)))
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = hb
	eA = -498216206336
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = base.I64_extend_i32_u(N) | eA
	kI = int64(*(*uint32)(unsafe.Add(a, uint32(d)+144)))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = kI | eA
	*(*int32)(unsafe.Add(a, uint32(d)+16)) = aw
	*(*int32)(unsafe.Add(a, uint32(aw))) = d + 16
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = d + 32
	dt = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if uint32(dt) <= uint32(ag) {
		goto bo
	}
	hc = *(*int32)(unsafe.Add(a, uint32(x)+4))
	hd = *(*int32)(unsafe.Add(a, uint32(hc+bs)))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = hd
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = ad
	he = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(l0)+12)) = d + 4
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = he
	m.StepsLeft = b - 1
	hf = Fn1969(m, l0, d+12, d+40, d+24, d+60)
	a = m.M
	b = m.StepsLeft
	hg = *(*int32)(unsafe.Add(a, uint32(d)+4))
	hh = *(*int32)(unsafe.Add(a, uint32(d)+8))
	*(*int32)(unsafe.Add(a, uint32(hg))) = hh
	hi = *(*int32)(unsafe.Add(a, uint32(d)+16))
	hj = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(hi))) = hj
	hk = *(*int32)(unsafe.Add(a, uint32(d)+32))
	hl = *(*int32)(unsafe.Add(a, uint32(d)+36))
	*(*int32)(unsafe.Add(a, uint32(hk))) = hl
	if hf == 0 {
		az = ay
		goto v
	}
	du = ag + 1
	if bf != du {
		ag = du
		bs = bs + 4
		goto bP
	}
	hm = *(*int32)(unsafe.Add(a, uint32(d)+136))
	az = hm
v:
	hn = *(*int32)(unsafe.Add(a, uint32(d)+52))
	ho = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(hn))) = ho
	dv = az
	goto bt
bV:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
a:
	goto bA
s:
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if gG != 1 {
		goto a
	}
	gH = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if gH != 0 {
		goto a
	}
	if db != 0 {
		goto bW
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = S
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = w
	gJ = *(*int32)(unsafe.Add(a, uint32(p)+172))
	gK = *(*int32)(unsafe.Add(a, uint32(p)+184))
	if uint32(gJ) < uint32(gK) {
		goto a
	}
	m.StepsLeft = b - 1
	Fn3388(m, p, 21)
	a = m.M
	b = m.StepsLeft
	goto a
bu:
	dc = 1
	if uint32(dc) < uint32(T) {
		goto s
	}
	gE = *(*int32)(unsafe.Add(a, uint32(p)+196))
	bj = dc
	bk = gE + T
	goto bv
bw:
	bl = S
	goto bx
by:
	de = bk
	goto bz
bW:
	m.StepsLeft = b - 1
	gI = Fn1126(m, p+160, p+188)
	a = m.M
	b = m.StepsLeft
	if gI == 0 {
		goto bV
	}
	goto bX
bY:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
b:
	goto bH
t:
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(q)+273)))
	if gN != 1 {
		goto b
	}
	gO = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if gO != 0 {
		goto b
	}
	if dg != 0 {
		goto bZ
	}
b0:
	*(*int32)(unsafe.Add(a, uint32(q)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(q)+192)) = ae
	*(*int32)(unsafe.Add(a, uint32(q)+188)) = w
	gQ = *(*int32)(unsafe.Add(a, uint32(q)+172))
	gR = *(*int32)(unsafe.Add(a, uint32(q)+184))
	if uint32(gQ) < uint32(gR) {
		goto b
	}
	m.StepsLeft = b - 1
	Fn3388(m, q, 21)
	a = m.M
	b = m.StepsLeft
	goto b
bB:
	dh = 3
	if uint32(dh) < uint32(U) {
		goto t
	}
	gL = *(*int32)(unsafe.Add(a, uint32(q)+196))
	bm = dh
	bn = gL + U
	goto bC
bD:
	bo = ae
	goto bE
bF:
	dj = bn
	goto bG
bZ:
	m.StepsLeft = b - 1
	gP = Fn1126(m, q+160, q+188)
	a = m.M
	b = m.StepsLeft
	if gP == 0 {
		goto bY
	}
	goto b0
b1:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c:
	goto bO
u:
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(r)+273)))
	if gU != 1 {
		goto c
	}
	gV = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if gV != 0 {
		goto c
	}
	if dk != 0 {
		goto b2
	}
b3:
	*(*int32)(unsafe.Add(a, uint32(r)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(r)+192)) = af
	*(*int32)(unsafe.Add(a, uint32(r)+188)) = w
	gX = *(*int32)(unsafe.Add(a, uint32(r)+172))
	gY = *(*int32)(unsafe.Add(a, uint32(r)+184))
	if uint32(gX) < uint32(gY) {
		goto c
	}
	m.StepsLeft = b - 1
	Fn3388(m, r, 21)
	a = m.M
	b = m.StepsLeft
	goto c
bI:
	dl = 4
	if uint32(dl) < uint32(V) {
		goto u
	}
	gS = *(*int32)(unsafe.Add(a, uint32(r)+196))
	bp = dl
	bq = gS + V
	goto bJ
bK:
	br = af
	goto bL
bM:
	dn = bq
	goto bN
b2:
	m.StepsLeft = b - 1
	gW = Fn1126(m, r+160, r+188)
	a = m.M
	b = m.StepsLeft
	if gW == 0 {
		goto b1
	}
	goto b3
bQ:
	g7 = *(*int32)(unsafe.Add(a, uint32(bt)+4))
	dp = g7
	goto bR
bS:
	g8 = *(*int32)(unsafe.Add(a, uint32(bu)+792))
	*(*int32)(unsafe.Add(a, uint32(bu)+792)) = g8 - 1
	goto bT
bU:
	m.StepsLeft = b - 1
	Fn1121(m, N, 4, g9)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(L)+8)) = -532575944704
	m.StepsLeft = b - 1
	Fn1121(m, N, 5, L+8)
	a = m.M
	b = m.StepsLeft
	goto Q
bj:
	m.StepsLeft = b - 1
	hB = Fn1981(m, l0, l, 8637704)
	a = m.M
	b = m.StepsLeft
	dA = dx
	goto bm
bk:
	m.StepsLeft = b - 1
	hE = Fn1981(m, l0, l, dy)
	a = m.M
	b = m.StepsLeft
	dz = hE
	goto bl
aa:
	*(*uint32)(unsafe.Add(a, uint32(c)+180)) = uint32(eB)
	hN = *(*int32)(unsafe.Add(a, uint32(c)+128))
	hO = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(hN))) = hO
	k = l0
	dX = l1
	e = c
	bJ = B
	goto G
ab:
	hQ = 8637704
	hR = m.G0
	h = hR - 96
	m.G0 = h
	by = *(*int32)(unsafe.Add(a, uint32(l)))
	aP = *(*int64)(unsafe.Add(a, uint32(by+16)))
	if base.I32_wrap_i64(aP)&1 != 0 {
		goto w
	}
	if base.B2i32(aP&8 == 0) == 0 {
		goto b4
	}
	dE = 32
	kJ = *(*int64)(unsafe.Add(a, uint32(by+dE)))
	dF = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = dF
	*(*int64)(unsafe.Add(a, uint32(h)+32)) = kJ
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = hT
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dF
	ca = -523986010112
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = ca
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = h + 8
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = h + 24
	hU = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = h + 60
	*(*int64)(unsafe.Add(a, uint32(h)+80)) = ca
	*(*int64)(unsafe.Add(a, uint32(h)+72)) = ca
	*(*int32)(unsafe.Add(a, uint32(h)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(h)+60)) = l0 + 56
	dG = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(dG)
	*(*int32)(unsafe.Add(a, uint32(h)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(h)+40)) = h + 88
	*(*int32)(unsafe.Add(a, uint32(h)+64)) = hU
	kK = *(*int64)(unsafe.Add(a, _consts[53]))
	*(*int64)(unsafe.Add(a, uint32(h)+88)) = kK
	m.StepsLeft = b - 1
	hV = Fn5157(m, l0, h+dE, 8637704, h+40, h+16, dG)
	a = m.M
	b = m.StepsLeft
	hW = *(*int32)(unsafe.Add(a, uint32(h)+60))
	hX = *(*int32)(unsafe.Add(a, uint32(h)+64))
	*(*int32)(unsafe.Add(a, uint32(hW))) = hX
	hY = *(*int32)(unsafe.Add(a, uint32(h)+8))
	hZ = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(hY))) = hZ
	h0 = *(*int32)(unsafe.Add(a, uint32(h)+24))
	h1 = *(*int32)(unsafe.Add(a, uint32(h)+28))
	*(*int32)(unsafe.Add(a, uint32(h0))) = h1
w:
	m.G0 = h + 96
	dP = 0
	goto ak
b4:
	if aP&16 != 0 {
		goto w
	}
	*(*int64)(unsafe.Add(a, uint32(by+16))) = aP&4294967278 | -541165879280
	m.StepsLeft = b - 1
	hS = Fn1950(m, l0, l, hQ, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	goto w
ac:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bA = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bA + 3816
	dH = *(*int32)(unsafe.Add(a, uint32(bA)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dH
	*(*int32)(unsafe.Add(a, uint32(dH))) = W
	*(*int32)(unsafe.Add(a, uint32(bA)+3820)) = W
	goto ad
ae:
	*(*int64)(unsafe.Add(a, uint32(l0)+1120)) = -523986010112
	bC = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1104)) = bC + 3936
	dI = *(*int32)(unsafe.Add(a, uint32(bC)+3940))
	*(*int32)(unsafe.Add(a, uint32(l0)+1108)) = dI
	*(*int32)(unsafe.Add(a, uint32(dI))) = bB
	*(*int32)(unsafe.Add(a, uint32(bC)+3940)) = bB
	goto af
ag:
	*(*int32)(unsafe.Add(a, uint32(l0)+1140)) = 0
	bD = *(*int32)(unsafe.Add(a, uint32(l0)+112))
	*(*int32)(unsafe.Add(a, uint32(l0)+1128)) = bD + 3816
	dJ = *(*int32)(unsafe.Add(a, uint32(bD)+3820))
	*(*int32)(unsafe.Add(a, uint32(l0)+1132)) = dJ
	*(*int32)(unsafe.Add(a, uint32(dJ))) = W
	*(*int32)(unsafe.Add(a, uint32(bD)+3820)) = W
	goto ah
ai:
	ie = m.G0
	i = ie - 96
	m.G0 = i
	bF = 1
	bG = *(*int32)(unsafe.Add(a, uint32(l)))
	aQ = *(*int64)(unsafe.Add(a, uint32(bG+16)))
	if base.I32_wrap_i64(aQ)&bF != 0 {
		aD = bF
		goto x
	}
	if base.B2i32(aQ&8 == 0) == 0 {
		goto b5
	}
	dL = 32
	kL = *(*int64)(unsafe.Add(a, uint32(bG+dL)))
	dM = l0 + 52
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = dM
	*(*int64)(unsafe.Add(a, uint32(i)+32)) = kL
	ih = *(*int32)(unsafe.Add(a, uint32(l0)+52))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = ih
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = dM
	cb = -523986010112
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = cb
	*(*int32)(unsafe.Add(a, uint32(l0)+52)) = i + 8
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = i + 24
	ii = *(*int32)(unsafe.Add(a, uint32(l0)+56))
	*(*int32)(unsafe.Add(a, uint32(l0)+56)) = i + 60
	*(*int64)(unsafe.Add(a, uint32(i)+80)) = cb
	*(*int64)(unsafe.Add(a, uint32(i)+72)) = cb
	*(*int32)(unsafe.Add(a, uint32(i)+56)) = 25362028
	*(*int32)(unsafe.Add(a, uint32(i)+60)) = l0 + 56
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(dN)
	*(*int32)(unsafe.Add(a, uint32(i)+44)) = 1
	*(*int32)(unsafe.Add(a, uint32(i)+40)) = i + 88
	*(*int32)(unsafe.Add(a, uint32(i)+64)) = ii
	kM = *(*int64)(unsafe.Add(a, uint32(bz)))
	*(*int64)(unsafe.Add(a, uint32(i)+88)) = kM
	m.StepsLeft = b - 1
	ij = Fn5157(m, l0, i+dL, 8637704, i+40, i+16, dN)
	a = m.M
	b = m.StepsLeft
	ik = *(*int32)(unsafe.Add(a, uint32(i)+60))
	il = *(*int32)(unsafe.Add(a, uint32(i)+64))
	*(*int32)(unsafe.Add(a, uint32(ik))) = il
	im = *(*int32)(unsafe.Add(a, uint32(i)+8))
	in = *(*int32)(unsafe.Add(a, uint32(i)+12))
	*(*int32)(unsafe.Add(a, uint32(im))) = in
	io = *(*int32)(unsafe.Add(a, uint32(i)+24))
	ip = *(*int32)(unsafe.Add(a, uint32(i)+28))
	*(*int32)(unsafe.Add(a, uint32(io))) = ip
	aD = ij
x:
	m.G0 = i + 96
	dO = aD
	goto aj
b5:
	if aQ&16 != 0 {
		aD = bF
		goto x
	}
	*(*int64)(unsafe.Add(a, uint32(bG+16))) = aQ&4294967278 | -541165879280
	m.StepsLeft = b - 1
	ig = Fn1950(m, l0, l, bz, 2, 25355320)
	a = m.M
	b = m.StepsLeft
	aD = ig
	goto x
aF:
	m.StepsLeft = b - 1
	iw = Fn1981(m, l0, l, 8637704)
	a = m.M
	b = m.StepsLeft
	dT = dQ
	goto aI
aG:
	m.StepsLeft = b - 1
	iz = Fn1981(m, l0, l, dR)
	a = m.M
	b = m.StepsLeft
	dS = iz
	goto aH
aA:
	m.StepsLeft = b - 1
	Fn1062(m, dV)
	a = m.M
	b = m.StepsLeft
	goto aB
aC:
	m.StepsLeft = b - 1
	Fn1062(m, dW)
	a = m.M
	b = m.StepsLeft
	goto aD
H:
	d0 = 0
	m.StepsLeft = b - 1
	H = Fn3237(m, k, 1, 0, n+20)
	a = m.M
	b = m.StepsLeft
	if H == d0 {
		z = d0
		goto I
	}
	eC = base.I64_extend_i32_u(int32(8))
	*(*int64)(unsafe.Add(a, uint32(H+16))) = eC | -541165879296
	if base.B2i32(eC&96 == 0) == 0 {
		goto b6
	}
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(int32(3810))
	m.StepsLeft = b - 1
	Fn1206(m, H, 1, n+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(H+32))) = 0
b7:
	d1 = *(*int32)(unsafe.Add(a, uint32(iM+448)))
	if d1 != 0 {
		goto b8
	}
b9:
	z = H
	goto I
aw:
	iP = *(*int32)(unsafe.Add(a, uint32(k)+88))
	iQ = *(*int32)(unsafe.Add(a, uint32(iP)+72))
	iR = *(*int32)(unsafe.Add(a, uint32(iQ+56)))
	dZ = *(*int32)(unsafe.Add(a, uint32(iR+908)))
	if dZ == 0 {
		m.StepsLeft = b - 1
		iS = Fn6768(m, k, 1)
		a = m.M
		b = m.StepsLeft
		bK = iS
		goto ax
	}
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = dZ
	goto H
b6:
	eD = 0
	*(*int64)(unsafe.Add(a, uint32(H+32))) = eD
	eE = int64(*(*uint32)(unsafe.Add(a, _consts[6])))
	if eE == eD {
		goto ca
	}
	eF = eE | -498216206336
cb:
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = eF
	m.StepsLeft = b - 1
	Fn1206(m, H, 1, n+24)
	a = m.M
	b = m.StepsLeft
	goto b7
ca:
	eF = -532575944704
	goto cb
b8:
	*(*int64)(unsafe.Add(a, uint32(n)+24)) = base.I64_extend_i32_u(d1) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, H, 3, n+24)
	a = m.M
	b = m.StepsLeft
	goto b9
ay:
	kO = int64(*(*uint32)(unsafe.Add(a, uint32(e)+192)))
	*(*int64)(unsafe.Add(a, uint32(e)+104)) = kO | -498216206336
	aj = 4
	d2 = e + 104
	d3 = z + 48
	eG = *(*int64)(unsafe.Add(a, uint32(d3)))
	if uint64(eG) < 18446743571198377984 {
		goto i
	}
	ak = base.I32_wrap_i64(eG)
	aJ = ak & -1048576
	iY = *(*int32)(unsafe.Add(a, uint32(aJ)))
	if iY != 0 {
		goto i
	}
	bL = *(*int32)(unsafe.Add(a, uint32(aJ)+32))
	iZ = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bL)+8))))
	if iZ == 0 {
		goto i
	}
	i0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aJ+int32(uint32(ak)>>6)&16380-192)))))
	if int32(uint32(i0)>>(uint(int32(uint32(ak)>>3))%32))&1 != 0 {
		goto i
	}
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(bL)+16)))
	if i1 == 1 {
		goto cc
	}
cd:
	i6 = *(*int32)(unsafe.Add(a, uint32(bL)+4))
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(ak&-4096)+4)))
	i8 = *(*int32)(unsafe.Add(a, uint32(i7<<2)+uint32(_consts[29])))
	m.StepsLeft = b - 1
	Fn3508(m, i6, ak, i8)
	a = m.M
	b = m.StepsLeft
i:
	cc = *(*int64)(unsafe.Add(a, uint32(d2)))
	*(*int64)(unsafe.Add(a, uint32(d3))) = cc
	if uint64(cc) < 18446743571198377984 {
		goto d
	}
	s = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cc)&-1048576)))
	if s == 0 {
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(s)+188))
	if d4 != z {
		goto y
	}
	X = *(*int32)(unsafe.Add(a, uint32(s)+192))
	if uint32(aj) < uint32(X) {
		goto ce
	}
	ja = *(*int32)(unsafe.Add(a, uint32(s)+196))
	d6 = ja + X
	if uint32(d6) < uint32(aj) {
		goto y
	}
	bM = 5
	bN = d6
cf:
	if uint32(aj) < uint32(X) {
		goto cg
	}
	bO = X
ch:
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = bO
	if uint32(bM) < uint32(bN) {
		goto ci
	}
	d7 = bM
cj:
	*(*int32)(unsafe.Add(a, uint32(s)+196)) = d7 - bO
ck:
	al = 5
	d8 = e + 48
	d9 = z + 56
	eH = *(*int64)(unsafe.Add(a, uint32(d9)))
	if uint64(eH) < 18446743571198377984 {
		goto j
	}
	am = base.I32_wrap_i64(eH)
	aK = am & -1048576
	jg = *(*int32)(unsafe.Add(a, uint32(aK)))
	if jg != 0 {
		goto j
	}
	bP = *(*int32)(unsafe.Add(a, uint32(aK)+32))
	jh = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bP)+8))))
	if jh == 0 {
		goto j
	}
	ji = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aK+int32(uint32(am)>>6)&16380-192)))))
	if int32(uint32(ji)>>(uint(int32(uint32(am)>>3))%32))&1 != 0 {
		goto j
	}
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(bP)+16)))
	if jj == 1 {
		goto cl
	}
cm:
	jo = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(am&-4096)+4)))
	jq = *(*int32)(unsafe.Add(a, uint32(jp<<2)+uint32(_consts[29])))
	m.StepsLeft = b - 1
	Fn3508(m, jo, am, jq)
	a = m.M
	b = m.StepsLeft
j:
	cd = *(*int64)(unsafe.Add(a, uint32(d8)))
	*(*int64)(unsafe.Add(a, uint32(d9))) = cd
	if uint64(cd) < 18446743571198377984 {
		goto e
	}
	t = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cd)&-1048576)))
	if t == 0 {
		goto e
	}
	ea = *(*int32)(unsafe.Add(a, uint32(t)+188))
	if ea != z {
		goto z
	}
	Y = *(*int32)(unsafe.Add(a, uint32(t)+192))
	if uint32(al) < uint32(Y) {
		goto cn
	}
	js = *(*int32)(unsafe.Add(a, uint32(t)+196))
	ec = js + Y
	if uint32(ec) < uint32(al) {
		goto z
	}
	bQ = 6
	bR = ec
co:
	if uint32(al) < uint32(Y) {
		goto cp
	}
	bS = Y
cq:
	*(*int32)(unsafe.Add(a, uint32(t)+192)) = bS
	if uint32(bQ) < uint32(bR) {
		goto cr
	}
	ed = bQ
cs:
	*(*int32)(unsafe.Add(a, uint32(t)+196)) = ed - bS
ct:
	*(*int32)(unsafe.Add(a, uint32(e)+136)) = z
	jy = *(*int32)(unsafe.Add(a, uint32(k)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = d2
	*(*int32)(unsafe.Add(a, uint32(e)+104)) = bJ
	bT = 0
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = bT
	*(*int32)(unsafe.Add(a, uint32(e)+108)) = jy
	jz = 8637760
	jA = *(*int32)(unsafe.Add(a, uint32(k)+112))
	jB = *(*int32)(unsafe.Add(a, uint32(jA)+uint32(_consts[4])))
	jC = m.G0
	o = jC - 32
	m.G0 = o
	jD = *(*int32)(unsafe.Add(a, uint32(k)+20))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = o + 12
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bT
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = k + 20
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = jD
	ee = *(*int32)(unsafe.Add(a, _consts[6]))
	if ee == bT {
		goto cu
	}
	jI = *(*int32)(unsafe.Add(a, uint32(k)+88))
	jJ = *(*int32)(unsafe.Add(a, _consts[54]))
	m.StepsLeft = b - 1
	jK = Fn5881(m, k, 25515592, jI, ee, jJ, 0)
	a = m.M
	b = m.StepsLeft
	bU = jK
cv:
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = bU
	if bU != 0 {
		goto R
	}
	A = 0
S:
	jL = *(*int32)(unsafe.Add(a, uint32(o)+12))
	jM = *(*int32)(unsafe.Add(a, uint32(o)+16))
	*(*int32)(unsafe.Add(a, uint32(jL))) = jM
	m.G0 = o + 32
	if A != 0 {
		goto cw
	}
	es = ai
cx:
	ko = *(*int32)(unsafe.Add(a, uint32(e)+104))
	kp = *(*int32)(unsafe.Add(a, uint32(e)+108))
	*(*int32)(unsafe.Add(a, uint32(ko))) = kp
	et = es
	goto az
cc:
	i2 = *(*int32)(unsafe.Add(a, uint32(aJ)+4))
	i3 = *(*int32)(unsafe.Add(a, uint32(i2)+68))
	i4 = m.G1
	i5 = *(*int32)(unsafe.Add(a, uint32(i4+172)))
	if i3 != i5 {
		goto i
	}
	goto cd
cy:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
d:
	goto ck
y:
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(s)+273)))
	if jb != 1 {
		goto d
	}
	jc = *(*int32)(unsafe.Add(a, uint32(z&-1048576)))
	if jc != 0 {
		goto d
	}
	if d4 != 0 {
		goto cz
	}
cA:
	*(*int32)(unsafe.Add(a, uint32(s)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(s)+192)) = aj
	*(*int32)(unsafe.Add(a, uint32(s)+188)) = z
	je = *(*int32)(unsafe.Add(a, uint32(s)+172))
	jf = *(*int32)(unsafe.Add(a, uint32(s)+184))
	if uint32(je) < uint32(jf) {
		goto d
	}
	m.StepsLeft = b - 1
	Fn3388(m, s, 21)
	a = m.M
	b = m.StepsLeft
	goto d
ce:
	d5 = 5
	if uint32(d5) < uint32(X) {
		goto y
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(s)+196))
	bM = d5
	bN = i9 + X
	goto cf
cg:
	bO = aj
	goto ch
ci:
	d7 = bN
	goto cj
cz:
	m.StepsLeft = b - 1
	jd = Fn1126(m, s+160, s+188)
	a = m.M
	b = m.StepsLeft
	if jd == 0 {
		goto cy
	}
	goto cA
cl:
	jk = *(*int32)(unsafe.Add(a, uint32(aK)+4))
	jl = *(*int32)(unsafe.Add(a, uint32(jk)+68))
	jm = m.G1
	jn = *(*int32)(unsafe.Add(a, uint32(jm+172)))
	if jl != jn {
		goto j
	}
	goto cm
cB:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e:
	goto ct
z:
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(t)+273)))
	if jt != 1 {
		goto e
	}
	ju = *(*int32)(unsafe.Add(a, uint32(z&-1048576)))
	if ju != 0 {
		goto e
	}
	if ea != 0 {
		goto cC
	}
cD:
	*(*int32)(unsafe.Add(a, uint32(t)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(t)+192)) = al
	*(*int32)(unsafe.Add(a, uint32(t)+188)) = z
	jw = *(*int32)(unsafe.Add(a, uint32(t)+172))
	jx = *(*int32)(unsafe.Add(a, uint32(t)+184))
	if uint32(jw) < uint32(jx) {
		goto e
	}
	m.StepsLeft = b - 1
	Fn3388(m, t, 21)
	a = m.M
	b = m.StepsLeft
	goto e
cn:
	eb = 6
	if uint32(eb) < uint32(Y) {
		goto z
	}
	jr = *(*int32)(unsafe.Add(a, uint32(t)+196))
	bQ = eb
	bR = jr + Y
	goto co
cp:
	bS = al
	goto cq
cr:
	ed = bR
	goto cs
cC:
	m.StepsLeft = b - 1
	jv = Fn1126(m, t+160, t+188)
	a = m.M
	b = m.StepsLeft
	if jv == 0 {
		goto cB
	}
	goto cD
R:
	eg = 0
	m.StepsLeft = b - 1
	I = Fn3237(m, k, 1, 0, o+20)
	a = m.M
	b = m.StepsLeft
	if I == eg {
		A = eg
		goto S
	}
	eI = base.I64_extend_i32_u(int32(8))
	*(*int64)(unsafe.Add(a, uint32(I+16))) = eI | -541165879296
	if base.B2i32(eI&96 == 0) == 0 {
		goto cE
	}
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(int32(3811))
	m.StepsLeft = b - 1
	Fn1206(m, I, 1, o+24)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(I+32))) = 0
cF:
	eh = *(*int32)(unsafe.Add(a, uint32(jB+448)))
	if eh != 0 {
		goto cG
	}
cH:
	A = I
	goto S
cu:
	jE = *(*int32)(unsafe.Add(a, uint32(k)+88))
	jF = *(*int32)(unsafe.Add(a, uint32(jE)+72))
	jG = *(*int32)(unsafe.Add(a, uint32(jF+56)))
	ef = *(*int32)(unsafe.Add(a, uint32(jG+908)))
	if ef == 0 {
		m.StepsLeft = b - 1
		jH = Fn6768(m, k, 1)
		a = m.M
		b = m.StepsLeft
		bU = jH
		goto cv
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = ef
	goto R
cE:
	eJ = 0
	*(*int64)(unsafe.Add(a, uint32(I+32))) = eJ
	eK = int64(*(*uint32)(unsafe.Add(a, _consts[6])))
	if eK == eJ {
		goto cI
	}
	eL = eK | -498216206336
cJ:
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = eL
	m.StepsLeft = b - 1
	Fn1206(m, I, 1, o+24)
	a = m.M
	b = m.StepsLeft
	goto cF
cI:
	eL = -532575944704
	goto cJ
cG:
	*(*int64)(unsafe.Add(a, uint32(o)+24)) = base.I64_extend_i32_u(eh) | -489626271744
	m.StepsLeft = b - 1
	Fn1206(m, I, 3, o+24)
	a = m.M
	b = m.StepsLeft
	goto cH
cw:
	kP = int64(*(*uint32)(unsafe.Add(a, uint32(e)+192)))
	*(*int64)(unsafe.Add(a, uint32(e)+8)) = kP | -498216206336
	an = 4
	ei = A + 48
	eM = *(*int64)(unsafe.Add(a, uint32(ei)))
	if uint64(eM) < 18446743571198377984 {
		goto k
	}
	ao = base.I32_wrap_i64(eM)
	aL = ao & -1048576
	jN = *(*int32)(unsafe.Add(a, uint32(aL)))
	if jN != 0 {
		goto k
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aL)+32))
	jO = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bV)+8))))
	if jO == 0 {
		goto k
	}
	jP = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aL+int32(uint32(ao)>>6)&16380-192)))))
	if int32(uint32(jP)>>(uint(int32(uint32(ao)>>3))%32))&1 != 0 {
		goto k
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(bV)+16)))
	if jQ == 1 {
		goto cK
	}
cL:
	jV = *(*int32)(unsafe.Add(a, uint32(bV)+4))
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(ao&-4096)+4)))
	jX = *(*int32)(unsafe.Add(a, uint32(jW<<2)+uint32(_consts[29])))
	m.StepsLeft = b - 1
	Fn3508(m, jV, ao, jX)
	a = m.M
	b = m.StepsLeft
k:
	ce = *(*int64)(unsafe.Add(a, uint32(e+8)))
	*(*int64)(unsafe.Add(a, uint32(ei))) = ce
	if uint64(ce) < 18446743571198377984 {
		goto f
	}
	u = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ce)&-1048576)))
	if u == 0 {
		goto f
	}
	ej = *(*int32)(unsafe.Add(a, uint32(u)+188))
	if ej != A {
		goto A
	}
	Z = *(*int32)(unsafe.Add(a, uint32(u)+192))
	if uint32(an) < uint32(Z) {
		goto cM
	}
	jZ = *(*int32)(unsafe.Add(a, uint32(u)+196))
	el = jZ + Z
	if uint32(el) < uint32(an) {
		goto A
	}
	bW = 5
	bX = el
cN:
	if uint32(an) < uint32(Z) {
		goto cO
	}
	bY = Z
cP:
	*(*int32)(unsafe.Add(a, uint32(u)+192)) = bY
	if uint32(bW) < uint32(bX) {
		goto cQ
	}
	em = bW
cR:
	*(*int32)(unsafe.Add(a, uint32(u)+196)) = em - bY
cS:
	ap = 5
	en = A + 56
	eN = *(*int64)(unsafe.Add(a, uint32(en)))
	if uint64(eN) < 18446743571198377984 {
		goto l
	}
	aq = base.I32_wrap_i64(eN)
	aM = aq & -1048576
	j5 = *(*int32)(unsafe.Add(a, uint32(aM)))
	if j5 != 0 {
		goto l
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(aM)+32))
	j6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(bZ)+8))))
	if j6 == 0 {
		goto l
	}
	j7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aM+int32(uint32(aq)>>6)&16380-192)))))
	if int32(uint32(j7)>>(uint(int32(uint32(aq)>>3))%32))&1 != 0 {
		goto l
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ)+16)))
	if j8 == 1 {
		goto cT
	}
cU:
	kd = *(*int32)(unsafe.Add(a, uint32(bZ)+4))
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(aq&-4096)+4)))
	kf = *(*int32)(unsafe.Add(a, uint32(ke<<2)+uint32(_consts[29])))
	m.StepsLeft = b - 1
	Fn3508(m, kd, aq, kf)
	a = m.M
	b = m.StepsLeft
l:
	cf = *(*int64)(unsafe.Add(a, uint32(d8)))
	*(*int64)(unsafe.Add(a, uint32(en))) = cf
	if uint64(cf) < 18446743571198377984 {
		goto g
	}
	v = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cf)&-1048576)))
	if v == 0 {
		goto g
	}
	eo = *(*int32)(unsafe.Add(a, uint32(v)+188))
	if eo != A {
		goto B
	}
	aa = *(*int32)(unsafe.Add(a, uint32(v)+192))
	if uint32(ap) < uint32(aa) {
		goto cV
	}
	kh = *(*int32)(unsafe.Add(a, uint32(v)+196))
	eq = kh + aa
	if uint32(eq) < uint32(ap) {
		goto B
	}
	b0 = 6
	b1 = eq
cW:
	if uint32(ap) < uint32(aa) {
		goto cX
	}
	b2 = aa
cY:
	*(*int32)(unsafe.Add(a, uint32(v)+192)) = b2
	if uint32(b0) < uint32(b1) {
		goto cZ
	}
	er = b0
c0:
	*(*int32)(unsafe.Add(a, uint32(v)+196)) = er - b2
c1:
	*(*int32)(unsafe.Add(a, uint32(e)+112)) = A
	m.StepsLeft = b - 1
	kn = Fn1100(m, k, e+180, e+136, e+112, 0)
	a = m.M
	b = m.StepsLeft
	es = kn
	goto cx
cK:
	jR = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	jS = *(*int32)(unsafe.Add(a, uint32(jR)+68))
	jT = m.G1
	jU = *(*int32)(unsafe.Add(a, uint32(jT+172)))
	if jS != jU {
		goto k
	}
	goto cL
c2:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
f:
	goto cS
A:
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(u)+273)))
	if j0 != 1 {
		goto f
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(A&-1048576)))
	if j1 != 0 {
		goto f
	}
	if ej != 0 {
		goto c3
	}
c4:
	*(*int32)(unsafe.Add(a, uint32(u)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(u)+192)) = an
	*(*int32)(unsafe.Add(a, uint32(u)+188)) = A
	j3 = *(*int32)(unsafe.Add(a, uint32(u)+172))
	j4 = *(*int32)(unsafe.Add(a, uint32(u)+184))
	if uint32(j3) < uint32(j4) {
		goto f
	}
	m.StepsLeft = b - 1
	Fn3388(m, u, 21)
	a = m.M
	b = m.StepsLeft
	goto f
cM:
	ek = 5
	if uint32(ek) < uint32(Z) {
		goto A
	}
	jY = *(*int32)(unsafe.Add(a, uint32(u)+196))
	bW = ek
	bX = jY + Z
	goto cN
cO:
	bY = an
	goto cP
cQ:
	em = bX
	goto cR
c3:
	m.StepsLeft = b - 1
	j2 = Fn1126(m, u+160, u+188)
	a = m.M
	b = m.StepsLeft
	if j2 == 0 {
		goto c2
	}
	goto c4
cT:
	j9 = *(*int32)(unsafe.Add(a, uint32(aM)+4))
	ka = *(*int32)(unsafe.Add(a, uint32(j9)+68))
	kb = m.G1
	kc = *(*int32)(unsafe.Add(a, uint32(kb+172)))
	if ka != kc {
		goto l
	}
	goto cU
c5:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
g:
	goto c1
B:
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(v)+273)))
	if ki != 1 {
		goto g
	}
	kj = *(*int32)(unsafe.Add(a, uint32(A&-1048576)))
	if kj != 0 {
		goto g
	}
	if eo != 0 {
		goto c6
	}
T:
	*(*int32)(unsafe.Add(a, uint32(v)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(v)+192)) = ap
	*(*int32)(unsafe.Add(a, uint32(v)+188)) = A
	kl = *(*int32)(unsafe.Add(a, uint32(v)+172))
	km = *(*int32)(unsafe.Add(a, uint32(v)+184))
	if uint32(kl) < uint32(km) {
		goto g
	}
	m.StepsLeft = b - 1
	Fn3388(m, v, 21)
	a = m.M
	b = m.StepsLeft
	goto g
cV:
	ep = 6
	if uint32(ep) < uint32(aa) {
		goto B
	}
	kg = *(*int32)(unsafe.Add(a, uint32(v)+196))
	b0 = ep
	b1 = kg + aa
	goto cW
cX:
	b2 = ap
	goto cY
cZ:
	er = b1
	goto c0
c6:
	m.StepsLeft = b - 1
	kk = Fn1126(m, v+160, v+188)
	a = m.M
	b = m.StepsLeft
	if kk == 0 {
		goto c5
	}
	goto T
	goto T
}
func Fn7150(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var T, fP, b, bH, bI, bJ, bK, bL, bM, fQ, fR, fS, U, bN, J, bO int32
	var i, fT, fU, fV, bP, aZ, fW, a0, V, r, bQ, bR, bS, W, bT, bU int32
	var bV, bW, bX, bY, bZ, b0, b1, b2, b3, b4, b5, ah, ai, aj, b6, K int32
	var b7, fX, fY, X, a1, fZ, f0, f1, b8, f2, Y, b9, ca, cb, f3, cc int32
	var f4, a2, w, cd, f5, f6, ce, cf, cg, ch, a3, Z, f7, f8, aa, ci int32
	var f9, ga, ak, gb, cj, gc, gd, ge, ck, gf, cl, a4, gg, cm, gh, gi int32
	var cn, co, cp, gj, al, cq, a5, cr, cs, gk, ct, gl, cu, a6, cv, gm int32
	var cw, gn, cx, a7, gp, cy, gq, gr, gs, s, A, ab, t, cz, cA, am int32
	var cB, cC, cD, cE, cF, a8, cG, cH, cI, cJ, cK, a9, cL, cM, cN, cO int32
	var cP, cQ, cR, cS, cT, cU, cV, an, ao, ap, aq, ar, cW, cX, I, cY int32
	var gt, gu, gv, gw, cZ, ba, c0, c1, c2, c3, gx, gy, gz, c4, bb, gA int32
	var gB, h, u, v, g, c5, c6, c7, c8, c9, da, db, dc, dd, de, df int32
	var dg, dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv int32
	var bc, dw, dx, x, n, dy, gC, gD, gE, bd, dz, gF, be, dA, dB, dC int32
	var dD, gG, gH, gI, dE, bf, gJ, gK, dF, L, gL, as, gM, gN, bg, dG int32
	var gO, dH, bh, dI, dJ, dK, dL, gP, gQ, gR, dM, bi, gS, gT, N, gU int32
	var at, gV, gW, bj, dN, gX, dO, bk, dP, dQ, dR, dS, gY, gZ, g0, dT int32
	var bl, g1, g2, g3, bm, dU, g4, dV, g5, g6, g7, g8, dW, j, au, av int32
	var g9, k, aw, ha, hb, hc, ax, dX, dY, dZ, ac, d0, d1, ay, d2, hd int32
	var he, az, d3, d4, d5, hf, bn, d6, hg, ad, hh, hi, hj, d7, d8, d9 int32
	var hk, l, ea, hl, hm, hn, eb, bo, ho, hp, ec, ed, e, O, hq, B int32
	var ee, aA, hr, ef, hs, ht, hu, hv, hw, hx, eg, eh, hy, hz, aB, ei int32
	var hA, hB, hC, ej, hD, aC, ek, hE, C, el, aD, hF, em, hG, hH, hI int32
	var hJ, hK, hL, en, eo, hM, hN, aE, ep, hO, hP, hQ, eq, hR, aF, er int32
	var hS, bp, hT, hU, hV, es, f, P, hW, D, et, aG, hX, eu, hY, hZ int32
	var h0, h1, h2, h3, ev, ew, h4, h5, aH, ex, h6, h7, h8, ey, h9, aI int32
	var ez, ia, E, eA, aJ, ib, eB, ic, id, ie, ig, ih, ii, eC, eD, ij int32
	var ik, aK, eE, il, im, in, eF, io, aL, eG, ip, bq, iq, ir, is, eH int32
	var it, ae, eI, iu, eJ, br, iv, eK, iw, aM, ix, iy, aN, iz, iA, iB int32
	var iC, iD, iE, iF, o, bs, iG, F, eL, aO, iH, eM, iI, iJ, iK, iL int32
	var iM, iN, eN, eO, iO, iP, aP, eP, iQ, iR, iS, eQ, iT, aQ, eR, iU int32
	var bt, iV, p, bu, iW, G, eS, aR, iX, eT, iY, iZ, i0, i1, i2, i3 int32
	var eU, eV, i4, i5, aS, eW, i6, i7, i8, eX, i9, aT, eY, ja, bv, jb int32
	var q, bw, jc, H, eZ, aU, jd, e0, je, jf, jg, jh, ji, jj, e1, e2 int32
	var jk, jl, aV, e3, jm, jn, jo, e4, jp, aW, e5, jq, bx, jr, js, jt int32
	var e6, ju, af, e7, jv, e8, by, jw, e9, fa, d, fb, fc, fd, fe, ff int32
	var fg, fh, jx, aX, jy int32
	var aY, fi, jz, Q, bz, jA, R, jB, S, ag, fj, fk, fl, fm, fn, fo int64
	var fp, fq, fr, fs, y, z, ft, fu, fv, jC, fw, fx, jD, jE, fy, jF int64
	var fz, jG, bA, fA, fB, jH, bB, fC, fD, jI, bC, fE, fF, jJ, bD, fG int64
	var fH, jK, bE, fI, fJ, jL, bF, fK, fL, fM, jM, bG, fN, fO int64
	var jN float32
	var jO float64
	T = 0
	fP = m.G0
	b = fP - 1376
	m.G0 = b
	aY = 68719476736
	*(*int64)(unsafe.Add(a, uint32(b)+1220)) = aY
	bH = b + 1232
	*(*int32)(unsafe.Add(a, uint32(b)+1216)) = bH
	fi = 137438953472
	*(*int64)(unsafe.Add(a, uint32(b)+164)) = fi
	*(*int32)(unsafe.Add(a, uint32(b)+152)) = l1
	*(*int32)(unsafe.Add(a, uint32(b)+148)) = l0
	*(*int32)(unsafe.Add(a, uint32(b)+144)) = 1
	*(*int64)(unsafe.Add(a, uint32(b)+436)) = fi
	bI = b + 176
	*(*int32)(unsafe.Add(a, uint32(b)+160)) = bI
	*(*int64)(unsafe.Add(a, uint32(b)+708)) = aY
	bJ = b + 448
	*(*int32)(unsafe.Add(a, uint32(b)+432)) = bJ
	*(*int64)(unsafe.Add(a, uint32(b)+980)) = aY
	bK = b + 720
	*(*int32)(unsafe.Add(a, uint32(b)+704)) = bK
	*(*int64)(unsafe.Add(a, uint32(b)+1056)) = aY
	bL = b + 988
	*(*int32)(unsafe.Add(a, uint32(b)+976)) = bL
	*(*int64)(unsafe.Add(a, uint32(b)+1204)) = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+1196)) = uint8(T)
	*(*int32)(unsafe.Add(a, uint32(b)+1192)) = -1
	bM = b + 1064
	*(*int32)(unsafe.Add(a, uint32(b)+1052)) = bM
	*(*int32)(unsafe.Add(a, uint32(b)+156)) = b + 1216
	jz = *(*int64)(unsafe.Add(a, uint32(l2)))
	*(*int32)(unsafe.Add(a, uint32(b)+1200)) = T
	m.StepsLeft = c - 1
	fQ = Fn7119(m, b+144, T, jz<<2|1)
	a = m.M
	c = m.StepsLeft
	if fQ == T {
		d = T
		goto a
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if fR != 0 {
		goto R
	}
S:
	U = b + 160
	bN = l3 + 12
	J = l3 + 25
	bO = l3 + 8
b:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	i = *(*int32)(unsafe.Add(a, uint32(b)+148))
	fT = *(*int32)(unsafe.Add(a, uint32(i)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fV = *(*int32)(unsafe.Add(a, uint32(i)))
	bP = fT + fU - fV
	*(*int32)(unsafe.Add(a, uint32(b)+1208)) = bP
	aZ = *(*int32)(unsafe.Add(a, uint32(i)+8))
	fW = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if aZ != fW {
		goto T
	}
	X = i
	a1 = bP
U:
	if a1 != 0 {
		goto V
	}
	fZ = *(*int32)(unsafe.Add(a, uint32(X)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(X)+8))
	f1 = *(*int32)(unsafe.Add(a, uint32(X)))
	b8 = fZ + f0 - f1
W:
	f2 = m.G0
	Y = f2 - 16
	m.G0 = Y
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 8518710
	*(*int32)(unsafe.Add(a, uint32(Y))) = b8
	m.StepsLeft = c - 1
	b9 = Fn5132(m, 8452102, Y)
	a = m.M
	c = m.StepsLeft
	if b9 == 0 {
		goto D
	}
	ca = *(*int32)(unsafe.Add(a, uint32(X)+16))
	cb = *(*int32)(unsafe.Add(a, uint32(ca)))
	*(*int32)(unsafe.Add(a, uint32(ca))) = b9
	if cb == 0 {
		goto D
	}
	m.StepsLeft = c - 1
	Fn1062(m, cb)
	a = m.M
	c = m.StepsLeft
D:
	m.G0 = Y + 16
	d = 0
a:
	fb = *(*int32)(unsafe.Add(a, uint32(b)+1052))
	if bM != fb {
		goto X
	}
Y:
	fc = *(*int32)(unsafe.Add(a, uint32(b)+976))
	if bL != fc {
		goto Z
	}
aa:
	fd = *(*int32)(unsafe.Add(a, uint32(b)+704))
	if bK != fd {
		goto ab
	}
ac:
	fe = *(*int32)(unsafe.Add(a, uint32(b)+432))
	if bJ != fe {
		goto ad
	}
ae:
	ff = *(*int32)(unsafe.Add(a, uint32(b)+160))
	if bI != ff {
		goto af
	}
ag:
	fg = *(*int32)(unsafe.Add(a, uint32(b)+1216))
	if bH != fg {
		goto ah
	}
ai:
	m.G0 = b + 1376
	m.StepsLeft = c
	return d
c:
	fh = 0
	jx = m.G0
	aX = jx - 16
	m.G0 = aX
	*(*int32)(unsafe.Add(a, uint32(aX)+4)) = fh
	*(*int32)(unsafe.Add(a, uint32(aX))) = fh
	m.StepsLeft = c - 1
	jy = Fn10873(m, 8584077, aX)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = jy
	base.Wasm_trap_unreachable()
	for {
	}
R:
	fS = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(fS)
	goto S
j:
	d = 0
	goto a
aj:
	d = 0
	goto a
E:
	f4 = 0
	*(*uint8)(unsafe.Add(a, uint32(b)+134)) = uint8(f4)
	*(*int64)(unsafe.Add(a, uint32(b)+120)) = 3
	a2 = cc & 65535
	switch a2 - 11 {
	case 0:
		goto ak
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18, 19, 20, 21, 22, 23, 25, 26, 27, 28, 29, 30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50, 51, 52, 53, 58, 59, 60, 61, 62, 63, 64, 65, 66, 67, 68, 69, 70, 71, 72, 73, 74, 75, 76, 77, 78, 79, 80, 81, 82, 83, 84, 85, 86, 87, 88, 89, 90, 91, 92, 93, 94, 98, 99, 100, 101, 102, 103, 104, 105, 106, 107, 108, 109, 110, 111, 112:
		goto F
	case 24:
		goto al
	case 54:
		goto am
	case 55:
		goto an
	case 56:
		goto ao
	case 57:
		goto ap
	case 95, 96, 97:
		goto aq
	case 113, 114, 115:
		goto ar
	default:
	}
	switch a2 - 208 {
	case 0:
		goto as
	case 1:
		goto F
	case 2:
		goto at
	default:
	}
	if a2 == 251 {
		goto au
	}
F:
	eH = b + 136
	it = m.G0
	ae = it - 16
	m.G0 = ae
	eI = int32(*(*uint16)(unsafe.Add(a, uint32(eH))))
	if 250 <= uint32(eI&255) {
		goto av
	}
	eJ = 0
aw:
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = eJ
	*(*int32)(unsafe.Add(a, uint32(ae))) = eI
	m.StepsLeft = c - 1
	br = Fn5132(m, 8401623, ae)
	a = m.M
	c = m.StepsLeft
	if br != 0 {
		goto ax
	}
	eK = 0
ay:
	m.G0 = ae + 16
	d = eK
	goto a
az:
	f3 = int32(*(*uint16)(unsafe.Add(a, uint32(b)+136)))
	cc = f3
	goto E
T:
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(aZ))))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = aZ + 1
	*(*uint16)(unsafe.Add(a, uint32(b)+136)) = uint16(a0)
	if uint32(a0) < 250 {
		cc = a0
		goto E
	}
	V = *(*int32)(unsafe.Add(a, uint32(i)+4))
	r = *(*int32)(unsafe.Add(a, uint32(i)+8))
	if V == r {
		goto aA
	}
	bQ = int32(*(*int8)(unsafe.Add(a, uint32(r))))
	bR = r + 1
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bR
	bS = bQ & 255
	if 0 <= bQ {
		goto aB
	}
	W = 0
	if V == bR {
		K = W
		goto i
	}
	bT = bS & 127
	bU = int32(*(*int8)(unsafe.Add(a, uint32(r)+1)))
	bV = r + 2
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bV
	bW = bU & 255
	if 0 <= bU {
		goto aC
	}
	if V == bV {
		K = W
		goto i
	}
	bX = bW<<7&16256 | bT
	bY = int32(*(*int8)(unsafe.Add(a, uint32(r)+2)))
	bZ = r + 3
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = bZ
	b0 = bY & 255
	if 0 <= bY {
		goto aD
	}
	if V == bZ {
		K = W
		goto i
	}
	b1 = b0<<14&2080768 | bX
	b2 = int32(*(*int8)(unsafe.Add(a, uint32(r)+3)))
	b3 = r + 4
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = b3
	b4 = b2 & 255
	if 0 <= b2 {
		goto aE
	}
	if V == b3 {
		K = W
		goto i
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = r + 5
	if 15 < uint32(b5) {
		K = W
		goto i
	}
	b6 = b4<<21&266338304 | b5<<28 | b1
aF:
	*(*int32)(unsafe.Add(a, uint32(b+140))) = b6
	K = 1
i:
	b7 = K
aG:
	if b7 != 0 {
		goto az
	}
	fX = *(*int32)(unsafe.Add(a, uint32(b)+1208))
	fY = *(*int32)(unsafe.Add(a, uint32(b)+148))
	X = fY
	a1 = fX
	goto U
aA:
	b7 = 0
	goto aG
k:
	b6 = int32(int64(ai<<(uint(ah)%32)) | int64(aj))
	goto aF
aB:
	ah = 0
	ai = bS
	aj = 0
	goto k
aC:
	ah = 7
	ai = bW
	aj = bT
	goto k
aD:
	ah = 14
	ai = b0
	aj = bX
	goto k
aE:
	ah = 21
	ai = b4
	aj = b1
	goto k
V:
	b8 = a1
	goto W
l:
	goto aj
G:
	fa = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = fa
	*(*int32)(unsafe.Add(a, uint32(J)+3)) = fa
	goto b
au:
	iA = *(*int32)(unsafe.Add(a, uint32(b)+140))
	switch iA {
	case 0:
		goto aH
	case 1:
		goto aI
	default:
	case 6:
		goto aJ
	case 7:
		goto aK
	case 8:
		goto aL
	case 26:
		goto aM
	case 27:
		goto aN
	case 28:
		goto aO
	}
	e6 = b + 136
	ju = m.G0
	af = ju - 16
	m.G0 = af
	e7 = int32(*(*uint16)(unsafe.Add(a, uint32(e6))))
	if 250 <= uint32(e7&255) {
		goto aP
	}
	e8 = 0
aQ:
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = e8
	*(*int32)(unsafe.Add(a, uint32(af))) = e7
	m.StepsLeft = c - 1
	by = Fn5132(m, 8401623, af)
	a = m.M
	c = m.StepsLeft
	if by != 0 {
		goto aR
	}
	e9 = 0
aS:
	m.G0 = af + 16
	d = e9
	goto a
aT:
	iy = m.G0
	aN = iy - 16
	m.G0 = aN
	*(*int32)(unsafe.Add(a, uint32(aN)+4)) = dU
	*(*int32)(unsafe.Add(a, uint32(aN))) = bm
	m.StepsLeft = c - 1
	iz = Fn10873(m, 8584077, aN)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = iz
	base.Wasm_trap_unreachable()
	for {
	}
aU:
	iw = m.G0
	aM = iw - 16
	m.G0 = aM
	*(*int32)(unsafe.Add(a, uint32(aM)+4)) = cv
	*(*int32)(unsafe.Add(a, uint32(aM))) = a6
	m.StepsLeft = c - 1
	ix = Fn10873(m, 8584077, aM)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[3])) = ix
	base.Wasm_trap_unreachable()
	for {
	}
ar:
	fD = 252
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = fD
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 510
	es = 0
	f = b + 144
	P = b + 1368
	hW = m.G0
	D = hW - 32
	m.G0 = D
	et = *(*int32)(unsafe.Add(a, uint32(f)+564))
	if et != 0 {
		goto aV
	}
H:
	ez = 0
	m.StepsLeft = c - 1
	Fn10874(m, ez, ez)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aq:
	fz = 254
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+64)) = fz
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 510
	ed = 0
	e = b + 144
	O = b + 1368
	hq = m.G0
	B = hq - 32
	m.G0 = B
	ee = *(*int32)(unsafe.Add(a, uint32(e)+564))
	if ee != 0 {
		goto aW
	}
I:
	ek = 0
	m.StepsLeft = c - 1
	Fn10874(m, ek, ek)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 510
	g8 = *(*int32)(unsafe.Add(a, uint32(b)+152))
	dW = *(*int32)(unsafe.Add(a, uint32(g8)+32))
	j = *(*int32)(unsafe.Add(a, uint32(b)+148))
	au = 1
	av = b + 1368
	g9 = m.G0
	k = g9 - 48
	m.G0 = k
	aw = *(*int32)(unsafe.Add(a, uint32(j)+8))
	ha = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if aw == ha {
		goto aX
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(aw))))
	if ac&192 == 64 {
		goto aY
	}
	m.StepsLeft = c - 1
	hf = Fn7081(m, j, k+44)
	a = m.M
	c = m.StepsLeft
	bn = *(*int32)(unsafe.Add(a, uint32(k)+44))
	d6 = 0
	hg = *(*int32)(unsafe.Add(a, uint32(dW)+24))
	ad = hf & base.B2i32(d6 <= bn) & base.B2i32(uint32(bn) < uint32(hg))
	if ad == d6 {
		goto aZ
	}
	hk = *(*int32)(unsafe.Add(a, uint32(dW)+20))
	jD = int64(*(*uint32)(unsafe.Add(a, uint32(hk+bn<<2))))
	*(*int64)(unsafe.Add(a, uint32(av))) = base.I64_extend_i32_u(au) | jD<<9 | 200
	l = ad
d:
	m.G0 = k + 48
	if l == 0 {
		goto J
	}
	jE = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	ea = *(*int32)(unsafe.Add(a, uint32(b)+164))
	hl = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if ea == hl {
		goto a0
	}
	eb = ea
a1:
	bo = eb + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bo
	if bo == 0 {
		goto c
	}
	ho = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(ho+bo<<3-8))) = jE
	fy = 0
	*(*int64)(unsafe.Add(a, uint32(bO))) = fy
	*(*int64)(unsafe.Add(a, uint32(bO)+8)) = fy
	hp = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(hp)
	ec = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = ec
	*(*int32)(unsafe.Add(a, uint32(J)+3)) = ec
	jF = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(l3))) = jF
	goto b
at:
	m.StepsLeft = c - 1
	g3 = Fn7153(m, b+144, b+1368)
	a = m.M
	c = m.StepsLeft
	if g3 != 0 {
		goto a2
	}
	d = 0
	goto a
ap:
	N = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gU = *(*int32)(unsafe.Add(a, uint32(N)+4))
	at = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if uint32(gU-at) <= 7 {
		goto a3
	}
	jO = *(*float64)(unsafe.Add(a, uint32(at)))
	*(*int32)(unsafe.Add(a, uint32(N)+8)) = at + 8
	dS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gY = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dS == gY {
		goto a4
	}
	dT = dS
a5:
	bl = dT + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bl
	if bl == 0 {
		goto c
	}
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fx = 248
	*(*int64)(unsafe.Add(a, uint32(g1+bl<<3-8))) = fx
	g2 = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(g2)
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 0
	*(*float64)(unsafe.Add(a, uint32(l3)+8)) = jO
	*(*int64)(unsafe.Add(a, uint32(l3))) = fx
	goto G
K:
	*(*int64)(unsafe.Add(a, uint32(bN))) = 0
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = 0
	gT = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(gT)
	goto G
ao:
	L = *(*int32)(unsafe.Add(a, uint32(b)+148))
	gL = *(*int32)(unsafe.Add(a, uint32(L)+4))
	as = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if uint32(gL-as) <= 3 {
		goto a6
	}
	jN = *(*float32)(unsafe.Add(a, uint32(as)))
	*(*int32)(unsafe.Add(a, uint32(L)+8)) = as + 4
	dL = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gP = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dL == gP {
		goto a7
	}
	dM = dL
a8:
	bi = dM + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bi
	if bi == 0 {
		goto c
	}
	gS = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fw = 250
	*(*int64)(unsafe.Add(a, uint32(gS+bi<<3-8))) = fw
	*(*float32)(unsafe.Add(a, uint32(l3)+8)) = jN
	*(*int64)(unsafe.Add(a, uint32(l3))) = fw
	goto K
an:
	h = *(*int32)(unsafe.Add(a, uint32(b)+148))
	u = 0
	v = *(*int32)(unsafe.Add(a, uint32(h)+4))
	g = *(*int32)(unsafe.Add(a, uint32(h)+8))
	if v == g {
		goto a9
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	c6 = g + 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c6
	fk = base.I64_extend_i32_u(c5 & 127)
	c7 = base.I32_extend8_s(c5)
	if 0 <= c7 {
		goto ba
	}
	if v == c6 {
		n = u
		goto e
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	c9 = g + 2
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = c9
	fl = base.I64_extend_i32_u(c8&127)<<7 | fk
	da = base.I32_extend8_s(c8)
	if 0 <= da {
		goto bb
	}
	if c9 == v {
		n = u
		goto e
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(g)+2)))
	dc = g + 3
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dc
	fm = base.I64_extend_i32_u(db&127)<<14 | fl
	dd = base.I32_extend8_s(db)
	if 0 <= dd {
		goto bc
	}
	if dc == v {
		n = u
		goto e
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(g)+3)))
	df = g + 4
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = df
	fn = base.I64_extend_i32_u(de&127)<<21 | fm
	dg = base.I32_extend8_s(de)
	if 0 <= dg {
		goto bd
	}
	if df == v {
		n = u
		goto e
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(g)+4)))
	di = g + 5
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = di
	fo = base.I64_extend_i32_u(dh&127)<<28 | fn
	dj = base.I32_extend8_s(dh)
	if 0 <= dj {
		goto be
	}
	if di == v {
		n = u
		goto e
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(g)+5)))
	dl = g + 6
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dl
	fp = base.I64_extend_i32_u(dk&127)<<35 | fo
	dm = base.I32_extend8_s(dk)
	if 0 <= dm {
		goto bf
	}
	if dl == v {
		n = u
		goto e
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(g)+6)))
	do = g + 7
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = do
	fq = base.I64_extend_i32_u(dn&127)<<42 | fp
	dp = base.I32_extend8_s(dn)
	if 0 <= dp {
		goto bg
	}
	if do == v {
		n = u
		goto e
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(g)+7)))
	dr = g + 8
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = dr
	fr = base.I64_extend_i32_u(dq&127)<<49 | fq
	ds = base.I32_extend8_s(dq)
	if 0 <= ds {
		goto bh
	}
	if dr == v {
		n = u
		goto e
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(g)+8)))
	du = g + 9
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = du
	fs = base.I64_extend_i32_u(dt&127)<<56 | fr
	dv = base.I32_extend8_s(dt)
	if 0 <= dv {
		goto bi
	}
	if du == v {
		n = u
		goto e
	}
	bc = int32(*(*int8)(unsafe.Add(a, uint32(g)+9)))
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = g + 10
	if bc < 0 {
		n = u
		goto e
	}
	dw = bc & 255
	dx = 126
	if dw&dx != (0-dw&1)&dx {
		n = u
		goto e
	}
	fu = base.I64_extend_i32_u(bc)&255<<63 | fs
bj:
	*(*int64)(unsafe.Add(a, uint32(b+1368))) = fu
	n = 1
e:
	dy = n
bk:
	if dy == 0 {
		goto bl
	}
	dD = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gG = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if dD == gG {
		goto bm
	}
	dE = dD
bn:
	bf = dE + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bf
	if bf == 0 {
		goto c
	}
	gJ = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fv = 252
	*(*int64)(unsafe.Add(a, uint32(gJ+bf<<3-8))) = fv
	gK = 1
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(gK)
	*(*int64)(unsafe.Add(a, uint32(l3)+16)) = 0
	*(*int64)(unsafe.Add(a, uint32(l3))) = fv
	dF = 0
	*(*int32)(unsafe.Add(a, uint32(J))) = dF
	*(*int32)(unsafe.Add(a, uint32(J)+3)) = dF
	jC = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(l3)+8)) = jC
	goto b
am:
	s = *(*int32)(unsafe.Add(a, uint32(b)+148))
	A = 0
	ab = *(*int32)(unsafe.Add(a, uint32(s)+4))
	t = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if ab == t {
		goto bo
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	cA = t + 1
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cA
	am = cz & 127
	cB = base.I32_extend8_s(cz)
	if 0 <= cB {
		goto bp
	}
	if cA == ab {
		I = A
		goto h
	}
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(t)+1)))
	cD = t + 2
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cD
	cE = 7
	cF = cC & 127
	a8 = cF<<(uint(cE)%32) | am
	cG = base.I32_extend8_s(cC)
	if 0 <= cG {
		goto bq
	}
	if cD == ab {
		I = A
		goto h
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	cI = t + 3
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cI
	cJ = 14
	cK = cH & 127
	a9 = cK<<(uint(cJ)%32) | a8
	cL = base.I32_extend8_s(cH)
	if 0 <= cL {
		goto br
	}
	if cI == ab {
		I = A
		goto h
	}
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(t)+3)))
	cN = t + 4
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = cN
	cO = 21
	cP = cM & 127
	cQ = cP<<(uint(cO)%32) | a9
	cR = base.I32_extend8_s(cM)
	if 0 <= cR {
		goto bs
	}
	if cN == ab {
		I = A
		goto h
	}
	cS = int32(*(*int8)(unsafe.Add(a, uint32(t)+4)))
	*(*int32)(unsafe.Add(a, uint32(s)+8)) = t + 5
	if cS < 0 {
		I = A
		goto h
	}
	cT = cS & 255
	cU = 112
	cV = cT << 28
	if cT&cU != cV>>31&cU {
		I = A
		goto h
	}
	cX = cV | cQ
bt:
	*(*int32)(unsafe.Add(a, uint32(b+1368))) = cX
	I = 1
h:
	cY = I
bu:
	if cY == 0 {
		goto bv
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(b)+164))
	gx = *(*int32)(unsafe.Add(a, uint32(b)+168))
	if c3 == gx {
		goto bw
	}
	c4 = c3
bx:
	bb = c4 + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bb
	if bb == 0 {
		goto c
	}
	gA = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fj = 254
	*(*int64)(unsafe.Add(a, uint32(gA+bb<<3-8))) = fj
	gB = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	*(*int32)(unsafe.Add(a, uint32(l3)+8)) = gB
	*(*int64)(unsafe.Add(a, uint32(l3))) = fj
	goto K
al:
	m.StepsLeft = c - 1
	gq = Fn7152(m, b+144, b+1368)
	a = m.M
	c = m.StepsLeft
	if gq != 0 {
		goto by
	}
	d = 0
	goto a
ak:
	w = b + 144
	Q = 0
	cd = *(*int32)(unsafe.Add(a, uint32(w)+564))
	if cd != 0 {
		goto bz
	}
	cp = 0
	m.StepsLeft = c - 1
	Fn10874(m, cp, cp)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
L:
	if al == 0 {
		d = al
		goto a
	}
	cq = *(*int32)(unsafe.Add(a, uint32(b)+708))
	if cq == 0 {
		goto c
	}
	a5 = cq - 1
	*(*int32)(unsafe.Add(a, uint32(b)+708)) = a5
	cr = *(*int32)(unsafe.Add(a, uint32(b)+1056))
	if cr != 0 {
		goto bA
	}
	cy = a5
bB:
	if cy != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = 0
	d = al
	goto a
bC:
	m.StepsLeft = c - 1
	gj = Fn7124(m, w, 8507506)
	a = m.M
	c = m.StepsLeft
	al = gj
	goto L
bz:
	f5 = *(*int32)(unsafe.Add(a, uint32(w)+560))
	m.StepsLeft = c - 1
	f6 = Fn7161(m, w, b+120)
	a = m.M
	c = m.StepsLeft
	if f6 != 0 {
		goto bD
	}
	co = 0
bE:
	al = co
	goto L
bD:
	ce = f5 + cd<<4
	cf = 3
	cg = ce - cf
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	if ch == cf {
		goto bF
	}
	cn = ch
bG:
	*(*uint8)(unsafe.Add(a, uint32(b+1368))) = uint8(cn)
	co = 1
	goto bE
bF:
	bz = *(*int64)(unsafe.Add(a, uint32(ce-16)))
	a3 = base.I32_wrap_i64(bz)
	switch a3&3 - 1 {
	case 0:
		goto bH
	case 1:
		goto bI
	case 2:
		goto bJ
	default:
		S = Q
		ag = Q
	}
m:
	ak = *(*int32)(unsafe.Add(a, uint32(w)+4))
	gb = *(*int32)(unsafe.Add(a, uint32(w)+8))
	cj = *(*int32)(unsafe.Add(a, uint32(w)+1064))
	if cj != 0 {
		goto bK
	}
	gc = *(*int32)(unsafe.Add(a, uint32(ak)+12))
	gd = *(*int32)(unsafe.Add(a, uint32(ak)+8))
	ge = *(*int32)(unsafe.Add(a, uint32(ak)))
	ck = gc + gd - ge
bL:
	m.StepsLeft = c - 1
	gf = Fn7387(m, ak, gb, ck, S, ag)
	a = m.M
	c = m.StepsLeft
	if gf == 0 {
		goto bC
	}
	cl = base.I32_wrap_i64(S)
	a4 = cl & 3
	if 2 <= uint32(a4) {
		goto bM
	}
	cm = a4
bN:
	gh = *(*int32)(unsafe.Add(a, uint32(w)+292))
	*(*int32)(unsafe.Add(a, uint32(w)+292)) = gh - cm
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(cg))))
	cn = gi
	goto bG
n:
	ci = aa + 144
	f9 = *(*int32)(unsafe.Add(a, uint32(aa)+148))
	switch f9 {
	case 0:
		S = R
		ag = Q
		goto m
	case 1:
		goto bO
	default:
	}
	S = R
	ag = base.I64_extend_i32_u(ci | 2)
	goto m
bJ:
	aa = a3 & -4
	R = Q
	goto n
bH:
	S = Q
	ag = bz&-4 | 1
	goto m
bI:
	Z = a3 & -4
	f7 = *(*int32)(unsafe.Add(a, uint32(Z)+4))
	switch f7 {
	case 0:
		aa = Z
		R = Q
		goto n
	case 1:
		goto bP
	default:
	}
	aa = Z
	R = bz & 4294967295
	goto n
bP:
	f8 = *(*int32)(unsafe.Add(a, uint32(Z)))
	jA = *(*int64)(unsafe.Add(a, uint32(f8)))
	aa = Z
	R = jA<<2 | 1
	goto n
bO:
	ga = *(*int32)(unsafe.Add(a, uint32(ci)))
	jB = *(*int64)(unsafe.Add(a, uint32(ga)))
	S = R
	ag = jB<<2 | 1
	goto m
bK:
	ck = cj
	goto bL
bM:
	if a4 != 3 {
		gg = *(*int32)(unsafe.Add(a, uint32(cl&-4)+4))
		cm = gg
		goto bN
	}
	*(*int32)(unsafe.Add(a, _consts[3])) = 8599064
	base.Wasm_trap_unreachable()
	for {
	}
bA:
	cs = cr
bQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	gk = *(*int32)(unsafe.Add(a, uint32(b)+1052))
	ct = gk + cs<<3
	gl = *(*int32)(unsafe.Add(a, uint32(ct-8)))
	if uint32(a5) < uint32(gl) {
		goto bR
	}
bS:
	gp = *(*int32)(unsafe.Add(a, uint32(b)+708))
	cy = gp
	goto bB
bR:
	cu = *(*int32)(unsafe.Add(a, uint32(ct-4)))
	a6 = int32(uint32(cu) >> 5)
	cv = *(*int32)(unsafe.Add(a, uint32(b)+980))
	if uint32(cv) <= uint32(a6) {
		goto aU
	}
	gm = *(*int32)(unsafe.Add(a, uint32(b)+976))
	cw = gm + a6<<2
	gn = *(*int32)(unsafe.Add(a, uint32(cw)))
	*(*int32)(unsafe.Add(a, uint32(cw))) = int32(int64(gn) | int64(int32(1)<<(uint(cu)%32)))
	cx = *(*int32)(unsafe.Add(a, uint32(b)+1056))
	if cx == 0 {
		goto c
	}
	a7 = cx - 1
	*(*int32)(unsafe.Add(a, uint32(b)+1056)) = a7
	if a7 != 0 {
		cs = a7
		goto bQ
	}
	goto bS
by:
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if gr == 0 {
		goto b
	}
	gs = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(gs)
	goto b
bo:
	cY = 0
	goto bu
o:
	if uint32(an) < 64 {
		goto bT
	}
	cW = int32(int64((ap|-128)<<(uint(ar)%32)) | int64(aq))
bU:
	cX = cW
	goto bt
bp:
	an = cB
	ao = am
	ap = am
	aq = A
	ar = A
	goto o
bq:
	an = cG
	ao = a8
	ap = cF
	aq = am
	ar = cE
	goto o
br:
	an = cL
	ao = a9
	ap = cK
	aq = a8
	ar = cJ
	goto o
bs:
	an = cR
	ao = cQ
	ap = cP
	aq = a9
	ar = cO
	goto o
bT:
	cW = ao
	goto bU
bv:
	gt = *(*int32)(unsafe.Add(a, uint32(s)))
	gu = *(*int32)(unsafe.Add(a, uint32(s)+8))
	gv = *(*int32)(unsafe.Add(a, uint32(s)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = 8414370
	*(*int32)(unsafe.Add(a, uint32(b))) = gu + gv - gt
	gw = m.G0
	cZ = 16
	ba = gw - cZ
	m.G0 = ba
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = b
	m.StepsLeft = c - 1
	c0 = Fn5133(m, 8452102, b)
	a = m.M
	c = m.StepsLeft
	m.G0 = ba + cZ
	if c0 == 0 {
		goto j
	}
	c1 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	c2 = *(*int32)(unsafe.Add(a, uint32(c1)))
	*(*int32)(unsafe.Add(a, uint32(c1))) = c0
	if c2 == 0 {
		goto j
	}
	m.StepsLeft = c - 1
	Fn1062(m, c2)
	a = m.M
	c = m.StepsLeft
	goto j
bw:
	m.StepsLeft = c - 1
	gy = Fn11044(m, U, 1, 64)
	a = m.M
	c = m.StepsLeft
	if gy == 0 {
		goto j
	}
	gz = *(*int32)(unsafe.Add(a, uint32(b)+164))
	c4 = gz
	goto bx
a9:
	dy = 0
	goto bk
f:
	if 64 <= uint32(x) {
		goto bV
	}
	ft = 0
bW:
	fu = ft | y
	goto bj
ba:
	x = c7
	y = fk
	z = 7
	goto f
bb:
	x = da
	y = fl
	z = 14
	goto f
bc:
	x = dd
	y = fm
	z = 21
	goto f
bd:
	x = dg
	y = fn
	z = 28
	goto f
be:
	x = dj
	y = fo
	z = 35
	goto f
bf:
	x = dm
	y = fp
	z = 42
	goto f
bg:
	x = dp
	y = fq
	z = 49
	goto f
bh:
	x = ds
	y = fr
	z = 56
	goto f
bi:
	x = dv
	y = fs
	z = 63
	goto f
bV:
	ft = int64(-1) << (uint(z) % 64)
	goto bW
bl:
	gC = *(*int32)(unsafe.Add(a, uint32(h)))
	gD = *(*int32)(unsafe.Add(a, uint32(h)+8))
	gE = *(*int32)(unsafe.Add(a, uint32(h)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = 8414314
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gD + gE - gC
	bd = 16
	dz = b + bd
	gF = m.G0
	be = gF - bd
	m.G0 = be
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = dz
	m.StepsLeft = c - 1
	dA = Fn5133(m, 8452102, dz)
	a = m.M
	c = m.StepsLeft
	m.G0 = be + bd
	if dA == 0 {
		goto l
	}
	dB = *(*int32)(unsafe.Add(a, uint32(h)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(dB)))
	*(*int32)(unsafe.Add(a, uint32(dB))) = dA
	if dC == 0 {
		goto l
	}
	m.StepsLeft = c - 1
	Fn1062(m, dC)
	a = m.M
	c = m.StepsLeft
	goto l
bm:
	m.StepsLeft = c - 1
	gH = Fn11044(m, U, 1, 64)
	a = m.M
	c = m.StepsLeft
	if gH == 0 {
		goto l
	}
	gI = *(*int32)(unsafe.Add(a, uint32(b)+164))
	dE = gI
	goto bn
a6:
	gM = *(*int32)(unsafe.Add(a, uint32(L)))
	gN = *(*int32)(unsafe.Add(a, uint32(L)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = 8414398
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = as + gN - gM
	bg = 0
	dG = b + 32
	gO = m.G0
	dH = 16
	bh = gO - dH
	m.G0 = bh
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = dG
	m.StepsLeft = c - 1
	dI = Fn5133(m, 8452102, dG)
	a = m.M
	c = m.StepsLeft
	m.G0 = bh + dH
	if dI == 0 {
		d = bg
		goto a
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(L)+16))
	dK = *(*int32)(unsafe.Add(a, uint32(dJ)))
	*(*int32)(unsafe.Add(a, uint32(dJ))) = dI
	if dK == 0 {
		d = bg
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, dK)
	a = m.M
	c = m.StepsLeft
	d = bg
	goto a
a7:
	m.StepsLeft = c - 1
	gQ = Fn11044(m, U, 1, 64)
	a = m.M
	c = m.StepsLeft
	if gQ != 0 {
		gR = *(*int32)(unsafe.Add(a, uint32(b)+164))
		dM = gR
		goto a8
	}
	d = 0
	goto a
a3:
	gV = *(*int32)(unsafe.Add(a, uint32(N)))
	gW = *(*int32)(unsafe.Add(a, uint32(N)+12))
	*(*int32)(unsafe.Add(a, uint32(b)+52)) = 8414342
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = at + gW - gV
	bj = 0
	dN = b + 48
	gX = m.G0
	dO = 16
	bk = gX - dO
	m.G0 = bk
	*(*int32)(unsafe.Add(a, uint32(bk)+12)) = dN
	m.StepsLeft = c - 1
	dP = Fn5133(m, 8452102, dN)
	a = m.M
	c = m.StepsLeft
	m.G0 = bk + dO
	if dP == 0 {
		d = bj
		goto a
	}
	dQ = *(*int32)(unsafe.Add(a, uint32(N)+16))
	dR = *(*int32)(unsafe.Add(a, uint32(dQ)))
	*(*int32)(unsafe.Add(a, uint32(dQ))) = dP
	if dR == 0 {
		d = bj
		goto a
	}
	m.StepsLeft = c - 1
	Fn1062(m, dR)
	a = m.M
	c = m.StepsLeft
	d = bj
	goto a
a4:
	m.StepsLeft = c - 1
	gZ = Fn11044(m, U, 1, 64)
	a = m.M
	c = m.StepsLeft
	if gZ != 0 {
		g0 = *(*int32)(unsafe.Add(a, uint32(b)+164))
		dT = g0
		goto a5
	}
	d = 0
	goto a
a2:
	bm = *(*int32)(unsafe.Add(a, uint32(b)+1368))
	dU = *(*int32)(unsafe.Add(a, uint32(l1)+40))
	if uint32(dU) <= uint32(bm) {
		goto aT
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(l1)+36))
	dV = g4 + bm<<2
	g5 = *(*int32)(unsafe.Add(a, uint32(dV)))
	*(*int32)(unsafe.Add(a, uint32(dV))) = g5 | 83886080
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if g6 == 0 {
		goto b
	}
	g7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(g7)
	goto b
J:
	d = 0
	goto a
aX:
	hb = *(*int32)(unsafe.Add(a, uint32(j)))
	hc = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = 8518933
	*(*int32)(unsafe.Add(a, uint32(k))) = hc + aw - hb
	ax = 0
	m.StepsLeft = c - 1
	dX = Fn5132(m, 8452102, k)
	a = m.M
	c = m.StepsLeft
	if dX == ax {
		l = ax
		goto d
	}
	dY = *(*int32)(unsafe.Add(a, uint32(j)+16))
	dZ = *(*int32)(unsafe.Add(a, uint32(dY)))
	*(*int32)(unsafe.Add(a, uint32(dY))) = dX
	if dZ == 0 {
		l = ax
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, dZ)
	a = m.M
	c = m.StepsLeft
	l = ax
	goto d
aY:
	d0 = aw + 1
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = d0
	d1 = ac - 105
	if uint32(d1) <= 11 {
		goto bX
	}
	hd = *(*int32)(unsafe.Add(a, uint32(j)))
	he = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+20)) = 8507669
	*(*int32)(unsafe.Add(a, uint32(k)+16)) = d0 + he - hd
	az = 0
	m.StepsLeft = c - 1
	d3 = Fn5132(m, 8452102, k+16)
	a = m.M
	c = m.StepsLeft
	if d3 == az {
		l = az
		goto d
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)))
	*(*int32)(unsafe.Add(a, uint32(d4))) = d3
	if d5 == 0 {
		l = az
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, d5)
	a = m.M
	c = m.StepsLeft
	l = az
	goto d
bX:
	ay = 1
	d2 = ay << (uint(d1) % 32)
	if d2&1854 != 0 {
		*(*int64)(unsafe.Add(a, uint32(av))) = base.I64_extend_i32_u(ac<<1|au) & 255
		l = ay
		goto d
	}
	if d2&192 == 0 {
		*(*int64)(unsafe.Add(a, uint32(av))) = base.I64_extend_i32_u(ac<<1|au) & 255
		l = ay
		goto d
	}
	*(*int64)(unsafe.Add(a, uint32(av))) = base.I64_extend_i32_u(ac<<1|au) & 255
	l = ay
	goto d
aZ:
	hh = *(*int32)(unsafe.Add(a, uint32(j)))
	hi = *(*int32)(unsafe.Add(a, uint32(j)+8))
	hj = *(*int32)(unsafe.Add(a, uint32(j)+12))
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = 8400594
	*(*int32)(unsafe.Add(a, uint32(k)+32)) = hi + hj - hh
	m.StepsLeft = c - 1
	d7 = Fn5132(m, 8452102, k+32)
	a = m.M
	c = m.StepsLeft
	if d7 == 0 {
		l = ad
		goto d
	}
	d8 = *(*int32)(unsafe.Add(a, uint32(j)+16))
	d9 = *(*int32)(unsafe.Add(a, uint32(d8)))
	*(*int32)(unsafe.Add(a, uint32(d8))) = d7
	if d9 == 0 {
		l = ad
		goto d
	}
	m.StepsLeft = c - 1
	Fn1062(m, d9)
	a = m.M
	c = m.StepsLeft
	l = ad
	goto d
a0:
	m.StepsLeft = c - 1
	hm = Fn11044(m, U, 1, 64)
	a = m.M
	c = m.StepsLeft
	if hm == 0 {
		goto J
	}
	hn = *(*int32)(unsafe.Add(a, uint32(b)+164))
	eb = hn
	goto a1
bY:
	if aC == 0 {
		d = ed
		goto a
	}
	fB = 254
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+56)) = fB
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 510
	hE = m.G0
	C = hE - 32
	m.G0 = C
	el = *(*int32)(unsafe.Add(a, uint32(e)+564))
	if el != 0 {
		goto bZ
	}
M:
	er = 0
	m.StepsLeft = c - 1
	Fn10874(m, er, er)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	m.G0 = B + 32
	goto bY
q:
	bA = *(*int64)(unsafe.Add(a, uint32(O)))
	if bA&510 == 256 {
		aC = 1
		goto p
	}
	fA = *(*int64)(unsafe.Add(a, uint32(b - -64)))
	hz = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aB = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ei = *(*int32)(unsafe.Add(a, uint32(e)+1064))
	if ei == 0 {
		goto b0
	}
	ej = ei
b1:
	*(*int64)(unsafe.Add(a, uint32(B)+16)) = fA
	*(*int64)(unsafe.Add(a, uint32(B)+24)) = bA
	*(*int64)(unsafe.Add(a, uint32(B)+8)) = bA
	*(*int64)(unsafe.Add(a, uint32(B))) = fA
	m.StepsLeft = c - 1
	hD = Fn7388(m, aB, hz, ej, B+8, B)
	a = m.M
	c = m.StepsLeft
	aC = hD
	goto p
aW:
	aA = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hr = *(*int32)(unsafe.Add(a, uint32(e)+560))
	ef = hr + ee<<4
	hs = *(*int32)(unsafe.Add(a, uint32(ef-8)))
	if aA == hs {
		goto b2
	}
	if aA == 0 {
		goto I
	}
	hx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jG = *(*int64)(unsafe.Add(a, uint32(hx+aA<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(O))) = jG
	eg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if eg == 0 {
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = eg - 1
	goto q
b3:
	if aA != 0 {
		goto b4
	}
	eh = 8485692
b5:
	m.StepsLeft = c - 1
	hy = Fn7124(m, e, eh)
	a = m.M
	c = m.StepsLeft
	if hy != 0 {
		goto q
	}
	aC = 0
	goto p
b2:
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(ef-4))))
	if ht != 1 {
		goto b3
	}
	*(*int64)(unsafe.Add(a, uint32(O))) = 256
	hu = *(*int32)(unsafe.Add(a, uint32(e)+24))
	hv = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(hv+1) <= uint32(hu) {
		goto q
	}
	m.StepsLeft = c - 1
	hw = Fn7082(m, b+160, 1)
	a = m.M
	c = m.StepsLeft
	if hw != 0 {
		goto q
	}
	aC = 0
	goto p
b4:
	eh = 8484990
	goto b5
b0:
	hA = *(*int32)(unsafe.Add(a, uint32(aB)+12))
	hB = *(*int32)(unsafe.Add(a, uint32(aB)+8))
	hC = *(*int32)(unsafe.Add(a, uint32(aB)))
	ej = hA + hB - hC
	goto b1
b6:
	if aF == 0 {
		d = ed
		goto a
	}
	hS = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bp = hS + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bp
	if bp == 0 {
		goto c
	}
	hT = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(hT+bp<<3-8))) = 254
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if hU == 0 {
		goto b
	}
	hV = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(hV)
	goto b
r:
	m.G0 = C + 32
	goto b6
s:
	bB = *(*int64)(unsafe.Add(a, uint32(O)))
	if bB&510 == 256 {
		aF = 1
		goto r
	}
	fC = *(*int64)(unsafe.Add(a, uint32(b+56)))
	hN = *(*int32)(unsafe.Add(a, uint32(e)+8))
	aE = *(*int32)(unsafe.Add(a, uint32(e)+4))
	ep = *(*int32)(unsafe.Add(a, uint32(e)+1064))
	if ep == 0 {
		goto b7
	}
	eq = ep
b8:
	*(*int64)(unsafe.Add(a, uint32(C)+16)) = fC
	*(*int64)(unsafe.Add(a, uint32(C)+24)) = bB
	*(*int64)(unsafe.Add(a, uint32(C)+8)) = bB
	*(*int64)(unsafe.Add(a, uint32(C))) = fC
	m.StepsLeft = c - 1
	hR = Fn7388(m, aE, hN, eq, C+8, C)
	a = m.M
	c = m.StepsLeft
	aF = hR
	goto r
bZ:
	aD = *(*int32)(unsafe.Add(a, uint32(e)+20))
	hF = *(*int32)(unsafe.Add(a, uint32(e)+560))
	em = hF + el<<4
	hG = *(*int32)(unsafe.Add(a, uint32(em-8)))
	if aD == hG {
		goto b9
	}
	if aD == 0 {
		goto M
	}
	hL = *(*int32)(unsafe.Add(a, uint32(e)+16))
	jH = *(*int64)(unsafe.Add(a, uint32(hL+aD<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(O))) = jH
	en = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if en == 0 {
		goto M
	}
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = en - 1
	goto s
ca:
	if aD != 0 {
		goto cb
	}
	eo = 8485692
cc:
	m.StepsLeft = c - 1
	hM = Fn7124(m, e, eo)
	a = m.M
	c = m.StepsLeft
	if hM != 0 {
		goto s
	}
	aF = 0
	goto r
b9:
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(em-4))))
	if hH != 1 {
		goto ca
	}
	*(*int64)(unsafe.Add(a, uint32(O))) = 256
	hI = *(*int32)(unsafe.Add(a, uint32(e)+24))
	hJ = *(*int32)(unsafe.Add(a, uint32(e)+20))
	if uint32(hJ+1) <= uint32(hI) {
		goto s
	}
	m.StepsLeft = c - 1
	hK = Fn7082(m, b+160, 1)
	a = m.M
	c = m.StepsLeft
	if hK != 0 {
		goto s
	}
	aF = 0
	goto r
cb:
	eo = 8484990
	goto cc
b7:
	hO = *(*int32)(unsafe.Add(a, uint32(aE)+12))
	hP = *(*int32)(unsafe.Add(a, uint32(aE)+8))
	hQ = *(*int32)(unsafe.Add(a, uint32(aE)))
	eq = hO + hP - hQ
	goto b8
cd:
	if aI == 0 {
		d = es
		goto a
	}
	fF = 252
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = fF
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 510
	ia = m.G0
	E = ia - 32
	m.G0 = E
	eA = *(*int32)(unsafe.Add(a, uint32(f)+564))
	if eA != 0 {
		goto ce
	}
N:
	eG = 0
	m.StepsLeft = c - 1
	Fn10874(m, eG, eG)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
t:
	m.G0 = D + 32
	goto cd
u:
	bC = *(*int64)(unsafe.Add(a, uint32(P)))
	if bC&510 == 256 {
		aI = 1
		goto t
	}
	fE = *(*int64)(unsafe.Add(a, uint32(b+80)))
	h5 = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aH = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ex = *(*int32)(unsafe.Add(a, uint32(f)+1064))
	if ex == 0 {
		goto cf
	}
	ey = ex
cg:
	*(*int64)(unsafe.Add(a, uint32(D)+16)) = fE
	*(*int64)(unsafe.Add(a, uint32(D)+24)) = bC
	*(*int64)(unsafe.Add(a, uint32(D)+8)) = bC
	*(*int64)(unsafe.Add(a, uint32(D))) = fE
	m.StepsLeft = c - 1
	h9 = Fn7388(m, aH, h5, ey, D+8, D)
	a = m.M
	c = m.StepsLeft
	aI = h9
	goto t
aV:
	aG = *(*int32)(unsafe.Add(a, uint32(f)+20))
	hX = *(*int32)(unsafe.Add(a, uint32(f)+560))
	eu = hX + et<<4
	hY = *(*int32)(unsafe.Add(a, uint32(eu-8)))
	if aG == hY {
		goto ch
	}
	if aG == 0 {
		goto H
	}
	h3 = *(*int32)(unsafe.Add(a, uint32(f)+16))
	jI = *(*int64)(unsafe.Add(a, uint32(h3+aG<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(P))) = jI
	ev = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ev == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = ev - 1
	goto u
ci:
	if aG != 0 {
		goto cj
	}
	ew = 8485692
ck:
	m.StepsLeft = c - 1
	h4 = Fn7124(m, f, ew)
	a = m.M
	c = m.StepsLeft
	if h4 != 0 {
		goto u
	}
	aI = 0
	goto t
ch:
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(eu-4))))
	if hZ != 1 {
		goto ci
	}
	*(*int64)(unsafe.Add(a, uint32(P))) = 256
	h0 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	h1 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(h1+1) <= uint32(h0) {
		goto u
	}
	m.StepsLeft = c - 1
	h2 = Fn7082(m, b+160, 1)
	a = m.M
	c = m.StepsLeft
	if h2 != 0 {
		goto u
	}
	aI = 0
	goto t
cj:
	ew = 8484990
	goto ck
cf:
	h6 = *(*int32)(unsafe.Add(a, uint32(aH)+12))
	h7 = *(*int32)(unsafe.Add(a, uint32(aH)+8))
	h8 = *(*int32)(unsafe.Add(a, uint32(aH)))
	ey = h6 + h7 - h8
	goto cg
cl:
	if aL == 0 {
		d = es
		goto a
	}
	ip = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bq = ip + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bq
	if bq == 0 {
		goto c
	}
	iq = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(iq+bq<<3-8))) = 252
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if ir == 0 {
		goto b
	}
	is = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(is)
	goto b
v:
	m.G0 = E + 32
	goto cl
w:
	bD = *(*int64)(unsafe.Add(a, uint32(P)))
	if bD&510 == 256 {
		aL = 1
		goto v
	}
	fG = *(*int64)(unsafe.Add(a, uint32(b+72)))
	ik = *(*int32)(unsafe.Add(a, uint32(f)+8))
	aK = *(*int32)(unsafe.Add(a, uint32(f)+4))
	eE = *(*int32)(unsafe.Add(a, uint32(f)+1064))
	if eE == 0 {
		goto cm
	}
	eF = eE
cn:
	*(*int64)(unsafe.Add(a, uint32(E)+16)) = fG
	*(*int64)(unsafe.Add(a, uint32(E)+24)) = bD
	*(*int64)(unsafe.Add(a, uint32(E)+8)) = bD
	*(*int64)(unsafe.Add(a, uint32(E))) = fG
	m.StepsLeft = c - 1
	io = Fn7388(m, aK, ik, eF, E+8, E)
	a = m.M
	c = m.StepsLeft
	aL = io
	goto v
ce:
	aJ = *(*int32)(unsafe.Add(a, uint32(f)+20))
	ib = *(*int32)(unsafe.Add(a, uint32(f)+560))
	eB = ib + eA<<4
	ic = *(*int32)(unsafe.Add(a, uint32(eB-8)))
	if aJ == ic {
		goto co
	}
	if aJ == 0 {
		goto N
	}
	ii = *(*int32)(unsafe.Add(a, uint32(f)+16))
	jJ = *(*int64)(unsafe.Add(a, uint32(ii+aJ<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(P))) = jJ
	eC = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if eC == 0 {
		goto N
	}
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = eC - 1
	goto w
cp:
	if aJ != 0 {
		goto cq
	}
	eD = 8485692
cr:
	m.StepsLeft = c - 1
	ij = Fn7124(m, f, eD)
	a = m.M
	c = m.StepsLeft
	if ij != 0 {
		goto w
	}
	aL = 0
	goto v
co:
	id = int32(*(*uint8)(unsafe.Add(a, uint32(eB-4))))
	if id != 1 {
		goto cp
	}
	*(*int64)(unsafe.Add(a, uint32(P))) = 256
	ie = *(*int32)(unsafe.Add(a, uint32(f)+24))
	ig = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if uint32(ig+1) <= uint32(ie) {
		goto w
	}
	m.StepsLeft = c - 1
	ih = Fn7082(m, b+160, 1)
	a = m.M
	c = m.StepsLeft
	if ih != 0 {
		goto w
	}
	aL = 0
	goto v
cq:
	eD = 8484990
	goto cr
cm:
	il = *(*int32)(unsafe.Add(a, uint32(aK)+12))
	im = *(*int32)(unsafe.Add(a, uint32(aK)+8))
	in = *(*int32)(unsafe.Add(a, uint32(aK)))
	eF = il + im - in
	goto cn
av:
	iu = *(*int32)(unsafe.Add(a, uint32(eH)+4))
	eJ = iu
	goto aw
ax:
	m.StepsLeft = c - 1
	iv = Fn7124(m, b+144, br)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, br)
	a = m.M
	c = m.StepsLeft
	eK = iv
	goto ay
cs:
	d = 0
	goto a
g:
	js = int32(*(*uint8)(unsafe.Add(a, uint32(l3)+24)))
	if js == 0 {
		goto b
	}
	jt = 0
	*(*uint8)(unsafe.Add(a, uint32(l3)+24)) = uint8(jt)
	goto b
aN:
	fM = 221
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fM
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 510
	q = b + 144
	bw = b + 1368
	jc = m.G0
	H = jc - 32
	m.G0 = H
	eZ = *(*int32)(unsafe.Add(a, uint32(q)+564))
	if eZ != 0 {
		goto ct
	}
O:
	e5 = 0
	m.StepsLeft = c - 1
	Fn10874(m, e5, e5)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	fJ = 223
	*(*int64)(unsafe.Add(a, uint32(b)+96)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fJ
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 510
	p = b + 144
	bu = b + 1368
	iW = m.G0
	G = iW - 32
	m.G0 = G
	eS = *(*int32)(unsafe.Add(a, uint32(p)+564))
	if eS != 0 {
		goto cu
	}
P:
	eY = 0
	m.StepsLeft = c - 1
	Fn10874(m, eY, eY)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aO:
	fH = 254
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+1360)) = fH
	*(*int64)(unsafe.Add(a, uint32(b)+1368)) = 510
	o = b + 144
	bs = b + 1368
	iG = m.G0
	F = iG - 32
	m.G0 = F
	eL = *(*int32)(unsafe.Add(a, uint32(o)+564))
	if eL != 0 {
		goto cv
	}
Q:
	eR = 0
	m.StepsLeft = c - 1
	Fn10874(m, eR, eR)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
aK:
	m.StepsLeft = c - 1
	iF = Fn7160(m, b+144, b+1368)
	a = m.M
	c = m.StepsLeft
	if iF != 0 {
		goto g
	}
	d = 0
	goto a
aL:
	m.StepsLeft = c - 1
	iE = Fn7159(m, b+144, b+1368, b+1360)
	a = m.M
	c = m.StepsLeft
	if iE != 0 {
		goto g
	}
	d = 0
	goto a
aJ:
	m.StepsLeft = c - 1
	iD = Fn7158(m, b+144, b+1368)
	a = m.M
	c = m.StepsLeft
	if iD != 0 {
		goto g
	}
	d = 0
	goto a
aI:
	m.StepsLeft = c - 1
	iC = Fn7157(m, b+144, b+1368)
	a = m.M
	c = m.StepsLeft
	if iC != 0 {
		goto g
	}
	d = 0
	goto a
aH:
	m.StepsLeft = c - 1
	iB = Fn7156(m, b+144, b+1368)
	a = m.M
	c = m.StepsLeft
	if iB != 0 {
		goto g
	}
	d = 0
	goto a
cw:
	if aQ != 0 {
		goto cx
	}
	d = 0
	goto a
x:
	m.G0 = F + 32
	goto cw
y:
	bE = *(*int64)(unsafe.Add(a, uint32(bs)))
	if bE&510 == 256 {
		aQ = 1
		goto x
	}
	fI = *(*int64)(unsafe.Add(a, uint32(b+88)))
	iP = *(*int32)(unsafe.Add(a, uint32(o)+8))
	aP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	eP = *(*int32)(unsafe.Add(a, uint32(o)+1064))
	if eP == 0 {
		goto cy
	}
	eQ = eP
cz:
	*(*int64)(unsafe.Add(a, uint32(F)+16)) = fI
	*(*int64)(unsafe.Add(a, uint32(F)+24)) = bE
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = bE
	*(*int64)(unsafe.Add(a, uint32(F))) = fI
	m.StepsLeft = c - 1
	iT = Fn7388(m, aP, iP, eQ, F+8, F)
	a = m.M
	c = m.StepsLeft
	aQ = iT
	goto x
cv:
	aO = *(*int32)(unsafe.Add(a, uint32(o)+20))
	iH = *(*int32)(unsafe.Add(a, uint32(o)+560))
	eM = iH + eL<<4
	iI = *(*int32)(unsafe.Add(a, uint32(eM-8)))
	if aO == iI {
		goto cA
	}
	if aO == 0 {
		goto Q
	}
	iN = *(*int32)(unsafe.Add(a, uint32(o)+16))
	jK = *(*int64)(unsafe.Add(a, uint32(iN+aO<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(bs))) = jK
	eN = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if eN == 0 {
		goto Q
	}
	*(*int32)(unsafe.Add(a, uint32(o)+20)) = eN - 1
	goto y
cB:
	if aO != 0 {
		goto cC
	}
	eO = 8485692
cD:
	m.StepsLeft = c - 1
	iO = Fn7124(m, o, eO)
	a = m.M
	c = m.StepsLeft
	if iO != 0 {
		goto y
	}
	aQ = 0
	goto x
cA:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(eM-4))))
	if iJ != 1 {
		goto cB
	}
	*(*int64)(unsafe.Add(a, uint32(bs))) = 256
	iK = *(*int32)(unsafe.Add(a, uint32(o)+24))
	iL = *(*int32)(unsafe.Add(a, uint32(o)+20))
	if uint32(iL+1) <= uint32(iK) {
		goto y
	}
	m.StepsLeft = c - 1
	iM = Fn7082(m, b+160, 1)
	a = m.M
	c = m.StepsLeft
	if iM != 0 {
		goto y
	}
	aQ = 0
	goto x
cC:
	eO = 8484990
	goto cD
cy:
	iQ = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	iR = *(*int32)(unsafe.Add(a, uint32(aP)+8))
	iS = *(*int32)(unsafe.Add(a, uint32(aP)))
	eQ = iQ + iR - iS
	goto cz
cx:
	iU = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bt = iU + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bt
	if bt == 0 {
		goto c
	}
	iV = *(*int32)(unsafe.Add(a, uint32(b)+160))
	*(*int64)(unsafe.Add(a, uint32(iV+bt<<3-8))) = 216
	goto g
cE:
	if aT != 0 {
		goto cF
	}
	d = 0
	goto a
z:
	m.G0 = G + 32
	goto cE
A:
	bF = *(*int64)(unsafe.Add(a, uint32(bu)))
	if bF&510 == 256 {
		aT = 1
		goto z
	}
	fK = *(*int64)(unsafe.Add(a, uint32(b+96)))
	i5 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	aS = *(*int32)(unsafe.Add(a, uint32(p)+4))
	eW = *(*int32)(unsafe.Add(a, uint32(p)+1064))
	if eW == 0 {
		goto cG
	}
	eX = eW
cH:
	*(*int64)(unsafe.Add(a, uint32(G)+16)) = fK
	*(*int64)(unsafe.Add(a, uint32(G)+24)) = bF
	*(*int64)(unsafe.Add(a, uint32(G)+8)) = bF
	*(*int64)(unsafe.Add(a, uint32(G))) = fK
	m.StepsLeft = c - 1
	i9 = Fn7388(m, aS, i5, eX, G+8, G)
	a = m.M
	c = m.StepsLeft
	aT = i9
	goto z
cu:
	aR = *(*int32)(unsafe.Add(a, uint32(p)+20))
	iX = *(*int32)(unsafe.Add(a, uint32(p)+560))
	eT = iX + eS<<4
	iY = *(*int32)(unsafe.Add(a, uint32(eT-8)))
	if aR == iY {
		goto cI
	}
	if aR == 0 {
		goto P
	}
	i3 = *(*int32)(unsafe.Add(a, uint32(p)+16))
	jL = *(*int64)(unsafe.Add(a, uint32(i3+aR<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(bu))) = jL
	eU = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if eU == 0 {
		goto P
	}
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = eU - 1
	goto A
cJ:
	if aR != 0 {
		goto cK
	}
	eV = 8485692
cL:
	m.StepsLeft = c - 1
	i4 = Fn7124(m, p, eV)
	a = m.M
	c = m.StepsLeft
	if i4 != 0 {
		goto A
	}
	aT = 0
	goto z
cI:
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(eT-4))))
	if iZ != 1 {
		goto cJ
	}
	*(*int64)(unsafe.Add(a, uint32(bu))) = 256
	i0 = *(*int32)(unsafe.Add(a, uint32(p)+24))
	i1 = *(*int32)(unsafe.Add(a, uint32(p)+20))
	if uint32(i1+1) <= uint32(i0) {
		goto A
	}
	m.StepsLeft = c - 1
	i2 = Fn7082(m, b+160, 1)
	a = m.M
	c = m.StepsLeft
	if i2 != 0 {
		goto A
	}
	aT = 0
	goto z
cK:
	eV = 8484990
	goto cL
cG:
	i6 = *(*int32)(unsafe.Add(a, uint32(aS)+12))
	i7 = *(*int32)(unsafe.Add(a, uint32(aS)+8))
	i8 = *(*int32)(unsafe.Add(a, uint32(aS)))
	eX = i6 + i7 - i8
	goto cH
cF:
	ja = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bv = ja + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bv
	if bv == 0 {
		goto c
	}
	jb = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fL = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(jb+bv<<3-8))) = base.I64_extend_i32_u(base.B2i32(fL&510 != 256)&base.I32_wrap_i64(fL)) | 220
	goto g
cM:
	if aW == 0 {
		goto cs
	}
	jq = *(*int32)(unsafe.Add(a, uint32(b)+164))
	bx = jq + 1
	*(*int32)(unsafe.Add(a, uint32(b)+164)) = bx
	if bx == 0 {
		goto c
	}
	jr = *(*int32)(unsafe.Add(a, uint32(b)+160))
	fO = *(*int64)(unsafe.Add(a, uint32(b)+1368))
	*(*int64)(unsafe.Add(a, uint32(jr+bx<<3-8))) = base.I64_extend_i32_u(base.B2i32(fO&510 != 256)&base.I32_wrap_i64(fO)) | 222
	goto g
B:
	m.G0 = H + 32
	goto cM
C:
	bG = *(*int64)(unsafe.Add(a, uint32(bw)))
	if bG&510 == 256 {
		aW = 1
		goto B
	}
	fN = *(*int64)(unsafe.Add(a, uint32(b+104)))
	jl = *(*int32)(unsafe.Add(a, uint32(q)+8))
	aV = *(*int32)(unsafe.Add(a, uint32(q)+4))
	e3 = *(*int32)(unsafe.Add(a, uint32(q)+1064))
	if e3 == 0 {
		goto cN
	}
	e4 = e3
cO:
	*(*int64)(unsafe.Add(a, uint32(H)+16)) = fN
	*(*int64)(unsafe.Add(a, uint32(H)+24)) = bG
	*(*int64)(unsafe.Add(a, uint32(H)+8)) = bG
	*(*int64)(unsafe.Add(a, uint32(H))) = fN
	m.StepsLeft = c - 1
	jp = Fn7388(m, aV, jl, e4, H+8, H)
	a = m.M
	c = m.StepsLeft
	aW = jp
	goto B
ct:
	aU = *(*int32)(unsafe.Add(a, uint32(q)+20))
	jd = *(*int32)(unsafe.Add(a, uint32(q)+560))
	e0 = jd + eZ<<4
	je = *(*int32)(unsafe.Add(a, uint32(e0-8)))
	if aU == je {
		goto cP
	}
	if aU == 0 {
		goto O
	}
	jj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	jM = *(*int64)(unsafe.Add(a, uint32(jj+aU<<3-8)))
	*(*int64)(unsafe.Add(a, uint32(bw))) = jM
	e1 = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if e1 == 0 {
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = e1 - 1
	goto C
cQ:
	if aU != 0 {
		goto cR
	}
	e2 = 8485692
cS:
	m.StepsLeft = c - 1
	jk = Fn7124(m, q, e2)
	a = m.M
	c = m.StepsLeft
	if jk != 0 {
		goto C
	}
	aW = 0
	goto B
cP:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(e0-4))))
	if jf != 1 {
		goto cQ
	}
	*(*int64)(unsafe.Add(a, uint32(bw))) = 256
	jg = *(*int32)(unsafe.Add(a, uint32(q)+24))
	jh = *(*int32)(unsafe.Add(a, uint32(q)+20))
	if uint32(jh+1) <= uint32(jg) {
		goto C
	}
	m.StepsLeft = c - 1
	ji = Fn7082(m, b+160, 1)
	a = m.M
	c = m.StepsLeft
	if ji != 0 {
		goto C
	}
	aW = 0
	goto B
cR:
	e2 = 8484990
	goto cS
cN:
	jm = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	jn = *(*int32)(unsafe.Add(a, uint32(aV)+8))
	jo = *(*int32)(unsafe.Add(a, uint32(aV)))
	e4 = jm + jn - jo
	goto cO
aP:
	jv = *(*int32)(unsafe.Add(a, uint32(e6)+4))
	e8 = jv
	goto aQ
aR:
	m.StepsLeft = c - 1
	jw = Fn7124(m, b+144, by)
	a = m.M
	c = m.StepsLeft
	m.StepsLeft = c - 1
	Fn1062(m, by)
	a = m.M
	c = m.StepsLeft
	e9 = jw
	goto aS
X:
	m.StepsLeft = c - 1
	Fn1062(m, fb)
	a = m.M
	c = m.StepsLeft
	goto Y
Z:
	m.StepsLeft = c - 1
	Fn1062(m, fc)
	a = m.M
	c = m.StepsLeft
	goto aa
ab:
	m.StepsLeft = c - 1
	Fn1062(m, fd)
	a = m.M
	c = m.StepsLeft
	goto ac
ad:
	m.StepsLeft = c - 1
	Fn1062(m, fe)
	a = m.M
	c = m.StepsLeft
	goto ae
af:
	m.StepsLeft = c - 1
	Fn1062(m, ff)
	a = m.M
	c = m.StepsLeft
	goto ag
ah:
	m.StepsLeft = c - 1
	Fn1062(m, fg)
	a = m.M
	c = m.StepsLeft
	goto ai
}
func Fn8631(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32, l6 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var d, eF, f, eG, eH, eI, o, c, ah, bb, ai, cM, aj, cN, ak, cO int32
	var al, cP, am, cQ, an, cR, T, ao, cS, ap, cT, cU, bc, aq, bd, be int32
	var h, g, i, cV, bf, cW, cX, cY, cZ, H, I, x, J, K, bg, ar int32
	var c0, bh, bi, U, bj, c1, V, j, bk, as, c2, c3, bl, eJ, eK, p int32
	var at, c4, c5, bm, c6, c7, bn, c8, bo, bp, bq, c9, da, eL, eM, au int32
	var br, bs, db, dc, bt, bu, bv, av, dd, bw, bx, de, by, df, bz, bA int32
	var bB, dg, dh, bC, bD, bE, aw, di, bF, bG, dj, dk, eN, eO, dl, dm int32
	var eP, eQ, eR, dn, W, eS, do, dp, e, l, dq, dr, X, ax, ay, ds int32
	var az, aA, aB, bH, dt, eT, eU, Y, bI, du, bJ, dv, bK, dw, bL, dx int32
	var eV, eW, dy, bM, aC, q, r, dz, aD, y, z, dA, bN, A, L, eX int32
	var Z, aE, bO, bP, bQ, dB, bR, aF, aG, bS, bT, N, aa, ab, bU, eY int32
	var eZ, s, bV, dC, bW, dD, bX, dE, e0, bY, aH, bZ, dF, dG, b0, b1 int32
	var b2, aI, dH, b3, b4, dI, b5, dJ, b6, b7, b8, dK, dL, b9, ca, cb int32
	var aJ, dM, cc, cd, dN, dO, e1, e2, dP, dQ, e3, e4, e5, O, dR, ce int32
	var aK, cf, cg, ch, k, t, dS, ci, dT, cj, e6, e7, e8, aL, ck, dU int32
	var dV, dW, dX, aM, e9, aN, dY, dZ, d0, cl, cm, aO, B, ac, cn, fa int32
	var fb, fc, aP, d1, co, d2, fd, n, aQ, d3, aR, u, aS, fe, aT, cp int32
	var aU, ff, aV, cq, aW, fg, d4, aX, cr, aY, fh, d5, C, D, ad, fi int32
	var aZ, cs, fj, d6, d7, d8, d9, ct, ea, cu, P, Q, a0, eb, fk, ec int32
	var ed, cv, ee, ef, cw, eg, v, w, a1, fl, eh, a2, cx, a3, fm, ei int32
	var a4, cy, a5, fn, cz, a6, cA, a7, fo, ej, ek, E, F, ae, fp, a8 int32
	var cB, fq, el, em, en, eo, cC, ep, cD, R, S, a9, eq, fr, er, es int32
	var cE, et, G, fs, eu, cF, ev, cG, ew, cH, af, ex, ba, ey, ez, eA int32
	var cI, eB, eC, ag, ft, fu, fv, fw, fx, fy, cJ, eD, eE int32
	var cK, cL, fz, fA int64
	_ = fs
	d = 0
	eF = m.G0
	f = eF - 48
	m.G0 = f
	eG = *(*int32)(unsafe.Add(a, uint32(l6)))
	if d < eG {
		goto a
	}
	if l5 != 0 {
		goto L
	}
	if l3|(l1|l2) != 0 {
		goto r
	}
	if l4 == 0 {
		goto a
	}
r:
	eI = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	if eI == 0 {
		goto a
	}
	cK = *(*int64)(unsafe.Add(a, uint32(l0)))
	cL = int64(uint64(cK) >> 32)
	o = base.I32_wrap_i64(cL)
	c = base.I32_wrap_i64(cK)
	if cL == 4 {
		goto M
	}
	if uint64(cK) < 12884901888 {
		goto N
	}
	if c == 0 {
		goto O
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if al == 0 {
		goto P
	}
	if uint32((al-65)&255) < 26 {
		goto Q
	}
	cP = al
R:
	if cP != 117 {
		goto m
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((am-65)&255) < 26 {
		goto S
	}
	cQ = am
T:
	if base.B2i32(am == 0)|base.B2i32(cQ != 110) != 0 {
		goto m
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((an-65)&255) < 26 {
		goto U
	}
	cR = an
V:
	if base.B2i32(an == 0)|base.B2i32(cR != 100) != 0 {
		goto m
	}
	if cL == 3 {
		goto s
	}
W:
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	switch cU - 45 {
	case 0, 19:
		goto s
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14, 15, 16, 17, 18:
		h = o
		g = c
		i = d
		goto b
	default:
	}
	if cU != 95 {
		h = o
		g = c
		i = d
		goto b
	}
s:
	bc = 3
	aq = o - bc
	bd = bc
	be = c + bc
X:
	if uint32(aq) < 2 {
		H = aq
		I = be
		x = 0
		J = d
		K = bd
		goto f
	}
	h = aq
	g = be
	i = bd
b:
	cV = 0
	bf = 1
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	switch cW - 73 {
	case 0, 15:
		goto t
	case 1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13, 14:
		H = h
		I = g
		x = cV
		J = bf
		K = i
		goto f
	default:
	}
	cX = cW - 105
	if base.B2i32(cX == 0)|base.B2i32(cX == 15) != 0 {
		goto t
	}
	H = h
	I = g
	x = cV
	J = bf
	K = i
f:
	if uint32(H) <= uint32(x) {
		V = I
		j = x
		bk = J
		as = K
		goto u
	}
	bg = H
	ar = I
	c0 = x
	bh = J
	bi = K
Y:
	U = c0
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(ar+U))))
	if base.B2i32(uint32(bj-45) < 2)|base.B2i32(bj == 64)|base.B2i32(bj == 95) != 0 {
		V = ar
		j = U
		bk = bh
		as = bi
		goto u
	}
	if U == 11 {
		goto aa
	}
	c1 = U + 1
	if bg != c1 {
		U = c1
		goto Z
	}
	V = ar
	j = bg
	bk = bh
	as = bi
u:
	if j != 0 {
		goto ab
	}
	c2 = 0
ac:
	if c2 == 0 {
		W = j + as
		goto v
	}
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	c3 = 4
	if j <= c3 {
		goto ad
	}
	bl = j
ae:
	eJ = *(*int32)(unsafe.Add(a, uint32(l1)))
	eK = *(*int32)(unsafe.Add(a, uint32(eJ)+12))
	m.StepsLeft = b - 1
	p = m.T0[eK].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l1, bl, bl, f+32, 11, f+16)
	a = m.M
	b = m.StepsLeft
	if j != 1 {
		goto af
	}
	bp = d
ag:
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(V+bp))))
	if uint32((bq-65)&255) < 26 {
		goto ah
	}
	c9 = bq
ai:
	*(*uint8)(unsafe.Add(a, uint32(bp+p))) = uint8(c9)
aj:
	if bk == 0 {
		goto w
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(V)+1)))
	if base.B2i32(da != 95)&base.B2i32(da != 45) != 0 {
		goto w
	}
	eL = 45
	*(*uint8)(unsafe.Add(a, uint32(p)+1)) = uint8(eL)
w:
	if j != 3 {
		goto x
	}
	eM = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+3)) = uint8(eM)
	au = 25802228
	br = 8465127
ak:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	db = int32(*(*uint8)(unsafe.Add(a, uint32(br))))
	if base.B2i32(bs == 0)|base.B2i32(bs != db) != 0 {
		bw = bs
		bx = db
		goto y
	}
	dc = 1
	bt = p + dc
	bu = br + dc
al:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	av = int32(*(*uint8)(unsafe.Add(a, uint32(bt))))
	if av == 0 {
		bw = av
		bx = bv
		goto y
	}
	dd = 1
	if av == bv {
		bt = bt + dd
		bu = bu + dd
		goto al
	}
	bw = av
	bx = bv
y:
	if bw-bx == 0 {
		goto am
	}
	de = *(*int32)(unsafe.Add(a, uint32(au)))
	by = au + 4
	if de != 0 {
		au = by
		br = de
		goto ak
	}
	df = *(*int32)(unsafe.Add(a, uint32(by)))
	if df == 0 {
		goto x
	}
	bz = by
	bA = df
an:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if base.B2i32(bB == 0)|base.B2i32(bB != dg) != 0 {
		bF = bB
		bG = dg
		goto z
	}
	dh = 1
	bC = p + dh
	bD = bA + dh
ao:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(bD))))
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(bC))))
	if aw == 0 {
		bF = aw
		bG = bE
		goto z
	}
	di = 1
	if aw == bE {
		bC = bC + di
		bD = bD + di
		goto ao
	}
	bF = aw
	bG = bE
z:
	if bF-bG == 0 {
		dl = bz
		goto A
	}
	dj = bz + 4
	dk = *(*int32)(unsafe.Add(a, uint32(dj)))
	if dk != 0 {
		bz = dj
		bA = dk
		goto an
	}
x:
	eN = *(*int32)(unsafe.Add(a, uint32(l1)))
	eO = *(*int32)(unsafe.Add(a, uint32(eN)+8))
	m.StepsLeft = b - 1
	m.T0[eO].(func(*base.Module, int32, int32, int32))(m, l1, p, j)
	a = m.M
	b = m.StepsLeft
	dn = j
ap:
	W = dn + as
v:
	eS = *(*int32)(unsafe.Add(a, uint32(l6)))
	if 0 < eS {
		goto a
	}
	if W != 0 {
		goto aq
	}
	e = c
	l = o
ar:
	if l5 != 0 {
		goto as
	}
	dq = 0
	if base.B2i32(l2|l3|l4 == dq)|base.B2i32(l == dq) != 0 {
		goto a
	}
at:
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(e))))
	if base.B2i32(dr != 95)&base.B2i32(dr != 45) != 0 {
		q = e
		r = l
		goto c
	}
	X = l - 1
	if X == 0 {
		goto au
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if base.B2i32(uint32(ax-45) < 2)|base.B2i32(ax == 64)|(base.B2i32(ax == 95)|base.B2i32(X == 1))|base.B2i32(uint32((ax&223-91)&255) < 230) != 0 {
		q = e
		r = l
		goto c
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	ds = 2
	if base.B2i32(uint32(ay-45) < uint32(ds))|base.B2i32(ay == 64)|(base.B2i32(ay == 95)|base.B2i32(X == ds))|base.B2i32(uint32((ay&223-91)&255) < 230) != 0 {
		q = e
		r = l
		goto c
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if base.B2i32(uint32(az-45) < 2)|base.B2i32(az == 64)|(base.B2i32(az == 95)|base.B2i32(X == 3))|base.B2i32(uint32((az&223-91)&255) < 230) != 0 {
		q = e
		r = l
		goto c
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if base.B2i32(uint32(aA-45) < 2)|base.B2i32(aA == 64)|(base.B2i32(aA == 95)|base.B2i32(uint32((aA&223-91)&255) < 230)) != 0 {
		q = e
		r = l
		goto c
	}
	if X == 4 {
		goto B
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+5)))
	if base.B2i32(uint32(aB-45) < 2)|base.B2i32(aB == 64)|base.B2i32(aB == 95) != 0 {
		goto B
	}
	if 229 < uint32((aB&223-91)&255) {
		q = e
		r = l
		goto c
	}
B:
	if l2 != 0 {
		goto av
	}
aw:
	dy = 5
	bM = l - dy
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = bM
	aC = e + dy
	*(*int32)(unsafe.Add(a, uint32(l0))) = aC
	if l5 == 0 {
		q = aC
		r = bM
		goto c
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = aC
	aD = base.B2i32(l4 == 0)
	y = aC
	z = bM
C:
	if z == 0 {
		goto a
	}
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	if base.B2i32(dA == 95)|base.B2i32(dA == 45) == 0 {
		goto ax
	}
	bN = 1
	A = y + bN
	L = 0
	eX = m.G0
	Z = eX - 16
	m.G0 = Z
	aE = z - bN
	if aE == L {
		O = L
		goto g
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if base.B2i32(uint32(bO-45) < 2)|base.B2i32(bO == 64)|(base.B2i32(bO == 95)|base.B2i32(aE == 1)) != 0 {
		O = L
		goto g
	}
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if base.B2i32(uint32(bP-45) < 2)|base.B2i32(bP == 64)|base.B2i32(bP == 95) != 0 {
		O = L
		goto g
	}
	bQ = 2
	dB = 1
	if aE == bQ {
		N = bQ
		aa = dB
		ab = L
		goto h
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if base.B2i32(uint32(bR-45) < 2)|base.B2i32(bR == 64)|base.B2i32(bR == 95) != 0 {
		N = bQ
		aa = dB
		ab = L
		goto h
	}
	aF = 3
	aG = 0
	bS = 1
	if aE == aF {
		N = aF
		aa = aG
		ab = bS
		goto h
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(A)+3)))
	if base.B2i32(uint32(bT-45) < 2)|base.B2i32(bT == 95) != 0 {
		N = aF
		aa = aG
		ab = bS
		goto h
	}
	if bT != 64 {
		O = aG
		goto g
	}
	N = aF
	aa = aG
	ab = bS
h:
	if l3 == 0 {
		goto D
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+8)) = 0
	bU = 4
	eY = *(*int32)(unsafe.Add(a, uint32(l3)))
	eZ = *(*int32)(unsafe.Add(a, uint32(eY)+12))
	m.StepsLeft = b - 1
	s = m.T0[eZ].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l3, bU, bU, Z+12, bU, Z+8)
	a = m.M
	b = m.StepsLeft
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	if uint32((bV-97)&255) < 26 {
		goto ay
	}
	dC = bV
az:
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(dC)
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(A)+1)))
	if uint32((bW-97)&255) < 26 {
		goto aA
	}
	dD = bW
aB:
	*(*uint8)(unsafe.Add(a, uint32(s)+1)) = uint8(dD)
	if aa == 0 {
		goto aC
	}
aD:
	if ab == 0 {
		goto E
	}
	e0 = 0
	*(*uint8)(unsafe.Add(a, uint32(s)+3)) = uint8(e0)
	bY = 8568670
	aH = 25805748
aE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(bY))))
	if base.B2i32(bZ == 0)|base.B2i32(bZ != dF) != 0 {
		b3 = bZ
		b4 = dF
		goto F
	}
	dG = 1
	b0 = s + dG
	b1 = bY + dG
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(b1))))
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(b0))))
	if aI == 0 {
		b3 = aI
		b4 = b2
		goto F
	}
	dH = 1
	if aI == b2 {
		b0 = b0 + dH
		b1 = b1 + dH
		goto aF
	}
	b3 = aI
	b4 = b2
F:
	if b3-b4 == 0 {
		goto aG
	}
	dI = *(*int32)(unsafe.Add(a, uint32(aH)))
	b5 = aH + 4
	if dI != 0 {
		bY = dI
		aH = b5
		goto aE
	}
	dJ = *(*int32)(unsafe.Add(a, uint32(b5)))
	if dJ == 0 {
		goto E
	}
	b6 = b5
	b7 = dJ
aH:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(b7))))
	if base.B2i32(b8 == 0)|base.B2i32(b8 != dK) != 0 {
		cc = b8
		cd = dK
		goto G
	}
	dL = 1
	b9 = s + dL
	ca = b7 + dL
aI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(ca))))
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(b9))))
	if aJ == 0 {
		cc = aJ
		cd = cb
		goto G
	}
	dM = 1
	if aJ == cb {
		b9 = b9 + dM
		ca = ca + dM
		goto aI
	}
	cc = aJ
	cd = cb
G:
	if cc-cd == 0 {
		dP = b6
		goto H
	}
	dN = b6 + 4
	dO = *(*int32)(unsafe.Add(a, uint32(dN)))
	if dO != 0 {
		b6 = dN
		b7 = dO
		goto aH
	}
E:
	e1 = *(*int32)(unsafe.Add(a, uint32(l3)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1)+8))
	m.StepsLeft = b - 1
	m.T0[e2].(func(*base.Module, int32, int32, int32))(m, l3, s, N)
	a = m.M
	b = m.StepsLeft
D:
	O = N
g:
	m.G0 = Z + 16
	if O == 0 {
		cf = y
		cg = z
		ch = bN
		goto I
	}
	dR = O + 1
	ce = z - dR
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = ce
	aK = dR + y
	*(*int32)(unsafe.Add(a, uint32(l0))) = aK
	if l5 != 0 {
		goto aJ
	}
	cf = aK
	cg = ce
	ch = 0
I:
	if base.B2i32(l5 == 0)&aD != 0 {
		goto a
	}
	k = cf
	t = cg
	dS = ch
aK:
	if t == 0 {
		goto a
	}
	ci = 0
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if base.B2i32(dT != 95)&base.B2i32(dT != 45) != 0 {
		aO = ci
		B = k
		ac = t
		goto n
	}
	cj = 0
	if uint32(t) < 3 {
		aL = cj
		goto o
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if e6 != 45 {
		aL = cj
		goto o
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	switch e7 - 84 {
	case 0, 1, 4, 32, 33, 36:
		goto aL
	default:
		aL = cj
	}
o:
	if aL != 0 {
		aO = ci
		B = k
		ac = t
		goto n
	}
	ck = 1
	if dS^ck|base.B2i32(t == ck) == 0 {
		goto aM
	}
	aM = ck
aN:
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = t - aM
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = aM + k
	e9 = int32(*(*int8)(unsafe.Add(a, uint32(k))))
	fz = *(*int64)(unsafe.Add(a, uint32(f)+24))
	*(*int64)(unsafe.Add(a, uint32(f)+8)) = fz
	aN = 0
	m.StepsLeft = b - 1
	dY = Fn8636(m, f+8, e9, l4, aN, l6)
	a = m.M
	b = m.StepsLeft
	dZ = *(*int32)(unsafe.Add(a, uint32(l6)))
	if base.B2i32(dY == aN)|base.B2i32(aN < dZ) == aN {
		goto aO
	}
	if 0 < dZ {
		goto a
	}
	aO = ci
	B = k
	ac = t
n:
	cn = 0
	if uint32(ac) < 3 {
		aP = cn
		goto p
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if fa != 45 {
		aP = cn
		goto p
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(B)+1)))
	switch fb - 84 {
	case 0, 1, 4, 32, 33, 36:
		goto aP
	default:
		aP = cn
	}
p:
	if aP == 0 {
		goto a
	}
	d1 = 2
	co = ac - d1
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = co
	d2 = B + d1
	*(*int32)(unsafe.Add(a, uint32(l0))) = d2
	fd = int32(*(*uint16)(unsafe.Add(a, _consts[56])))
	*(*uint16)(unsafe.Add(a, uint32(f)+40)) = uint16(fd)
	fA = *(*int64)(unsafe.Add(a, _consts[57]))
	*(*int64)(unsafe.Add(a, uint32(f)+32)) = fA
	if co == 0 {
		goto a
	}
	n = d2
	aQ = co
aQ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	d3 = 1
	aR = n + d3
	u = aQ - d3
	aS = 0
	if base.B2i32(aR&3 == aS)|base.B2i32(u == aS) == aS {
		goto aR
	}
	C = aR
	D = u
	ad = base.B2i32(u != aS)
i:
	if ad == 0 {
		goto J
	}
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	if base.B2i32(45 == fi)|base.B2i32(uint32(D) < 4) == 0 {
		goto aS
	}
	ea = C
	cu = D
aT:
	if cu == 0 {
		goto J
	}
	P = ea
	Q = cu
d:
	a0 = P
	eb = Q
aU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if 45 == fk {
		goto aV
	}
	ec = 1
	ed = eb - ec
	if ed != 0 {
		a0 = a0 + ec
		eb = ed
		goto aU
	}
J:
	cv = 0
aW:
	if cv == 0 {
		goto a
	}
	ee = cv - n
	if ee == -1 {
		goto a
	}
	ef = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	cw = ee + 1
	if uint32(cw) <= uint32(ef) {
		goto aX
	}
	G = -1
aY:
	fs = base.B2i32(G == -1)
	if G == -1 {
		goto aZ
	}
	eu = G
a0:
	if eu != 9 {
		goto q
	}
	cF = f + 32
	if cF != 0 {
		goto a1
	}
	ev = 0
a2:
	if n == 0 {
		ag = ev
		goto j
	}
	if cF == 0 {
		ag = 1
		goto j
	}
	cG = n
	ew = 9
	cH = cF
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(cH))))
	if af != 0 {
		goto a4
	}
	ex = 0
a5:
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(cG))))
	if ba == 0 {
		ag = ex
		goto j
	}
	if af == 0 {
		ag = 1
		goto j
	}
	if uint32((ba-65)&255) < 26 {
		goto a6
	}
	ey = ba
a7:
	if uint32((af-65)&255) < 26 {
		goto a8
	}
	ez = af
a9:
	eA = ey - ez&255
	if eA != 0 {
		eC = eA
		goto ba
	}
	cI = 1
	eB = ew - cI
	if eB != 0 {
		cG = cG + cI
		ew = eB
		cH = cH + cI
		goto a3
	}
	eC = 0
ba:
	ag = eC
j:
	if ag != 0 {
		goto q
	}
	if aD == 0 {
		goto bb
	}
bc:
	if l5 == 0 {
		goto q
	}
	*(*int32)(unsafe.Add(a, uint32(l5))) = n + 9
q:
	if G == -1 {
		goto a
	}
	cJ = aQ - G
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cJ
	eD = n + G
	*(*int32)(unsafe.Add(a, uint32(l0))) = eD
	if cJ != 0 {
		n = eD
		aQ = cJ
		goto aQ
	}
a:
	m.G0 = f + 48
	m.StepsLeft = b
	return
L:
	eH = *(*int32)(unsafe.Add(a, uint32(l0)))
	*(*int32)(unsafe.Add(a, uint32(l5))) = eH
	goto r
c:
	dz = base.B2i32(l4 == 0)
	if l3|l4 != 0 {
		aD = dz
		y = q
		z = r
		goto C
	}
	if l5 == 0 {
		goto a
	}
	aD = dz
	y = q
	z = r
	goto C
aa:
	*(*int32)(unsafe.Add(a, uint32(l6))) = 1
	goto a
m:
	h = o
	g = c
	i = d
	goto b
k:
	T = 4
	if bb != 117 {
		goto bd
	}
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if ao == 0 {
		goto be
	}
	if uint32((ao-65)&255) < 26 {
		goto bf
	}
	cS = ao
bg:
	if cS != 110 {
		goto bh
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if ap == 0 {
		goto bi
	}
	if uint32((ap-65)&255) < 26 {
		goto bj
	}
	cT = ap
bk:
	if cT == 100 {
		goto W
	}
	h = T
	g = c
	i = d
	goto b
M:
	if c == 0 {
		goto bl
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(c))))
	if ah == 0 {
		goto bm
	}
	if uint32((ah-65)&255) < 26 {
		goto bn
	}
	bb = ah
bo:
	if bb != 114 {
		goto k
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(c)+1)))
	if uint32((ai-65)&255) < 26 {
		goto bp
	}
	cM = ai
bq:
	if base.B2i32(ai == 0)|base.B2i32(cM != 111) != 0 {
		goto k
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+2)))
	if uint32((aj-65)&255) < 26 {
		goto br
	}
	cN = aj
bs:
	if base.B2i32(aj == 0)|base.B2i32(cN != 111) != 0 {
		goto k
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(c)+3)))
	if uint32((ak-65)&255) < 26 {
		goto bt
	}
	cO = ak
bu:
	if base.B2i32(ak == 0)|base.B2i32(cO != 116) != 0 {
		goto k
	}
	W = 4
	goto v
bl:
	h = 4
	g = d
	i = d
	goto b
bm:
	bg = 4
	ar = c
	c0 = d
	bh = 1
	bi = d
	goto Y
bn:
	bb = ah | 32
	goto bo
bp:
	cM = ai | 32
	goto bq
br:
	cN = aj | 32
	goto bs
bt:
	cO = ak | 32
	goto bu
N:
	aq = o
	bd = d
	be = c
	goto X
O:
	h = o
	g = d
	i = d
	goto b
P:
	H = o
	I = c
	x = d
	J = 1
	K = d
	goto f
Q:
	cP = al | 32
	goto R
S:
	cQ = am | 32
	goto T
U:
	cR = an | 32
	goto V
bd:
	h = T
	g = c
	i = d
	goto b
be:
	h = T
	g = c
	i = d
	goto b
bf:
	cS = ao | 32
	goto bg
bh:
	h = T
	g = c
	i = d
	goto b
bi:
	h = T
	g = c
	i = d
	goto b
bj:
	cT = ap | 32
	goto bk
t:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(g)+1)))
	if base.B2i32(cY == 95)|base.B2i32(cY == 45) != 0 {
		goto bv
	}
	cZ = 0
bw:
	H = h
	I = g
	x = cZ
	J = bf
	K = i
	goto f
bv:
	cZ = 2
	goto bw
ab:
	c2 = l1
	goto ac
ad:
	bl = c3
	goto ae
af:
	at = d
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	c4 = at + p
	c5 = V + at
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(c5))))
	if uint32((bm-65)&255) < 26 {
		goto by
	}
	c6 = bm
bz:
	*(*uint8)(unsafe.Add(a, uint32(c4))) = uint8(c6)
	c7 = 1
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(c5+c7))))
	if uint32((bn-65)&255) < 26 {
		goto bA
	}
	c8 = bn
bB:
	*(*uint8)(unsafe.Add(a, uint32(c4+c7))) = uint8(c8)
	bo = at + 2
	if j&-2 != bo {
		at = bo
		goto bx
	}
	if j&1 == 0 {
		goto aj
	}
	bp = bo
	goto ag
by:
	c6 = bm | 32
	goto bz
bA:
	c8 = bn | 32
	goto bB
ah:
	c9 = bq | 32
	goto ai
A:
	dm = *(*int32)(unsafe.Add(a, uint32((dl-25802224)<<14>>16<<2)+uint32(_consts[58])))
	m.StepsLeft = b - 1
	eP = Fn1018(m, dm)
	a = m.M
	b = m.StepsLeft
	eQ = *(*int32)(unsafe.Add(a, uint32(l1)))
	eR = *(*int32)(unsafe.Add(a, uint32(eQ)+8))
	m.StepsLeft = b - 1
	m.T0[eR].(func(*base.Module, int32, int32, int32))(m, l1, dm, eP)
	a = m.M
	b = m.StepsLeft
	dn = 3
	goto ap
am:
	dl = au - 4
	goto A
aq:
	do = o - W
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = do
	dp = W + c
	*(*int32)(unsafe.Add(a, uint32(l0))) = dp
	e = dp
	l = do
	goto ar
as:
	*(*int32)(unsafe.Add(a, uint32(l5))) = e
	if l != 0 {
		goto at
	}
	goto a
au:
	q = e
	r = 1
	goto c
av:
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 0
	bH = 4
	dt = 32
	eT = *(*int32)(unsafe.Add(a, uint32(l2)))
	eU = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	m.StepsLeft = b - 1
	Y = m.T0[eU].(func(*base.Module, int32, int32, int32, int32, int32, int32) int32)(m, l2, bH, bH, f+dt, bH, f+16)
	a = m.M
	b = m.StepsLeft
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(e)+1)))
	if uint32((bI-97)&255) < 26 {
		goto bC
	}
	du = bI
bD:
	*(*uint8)(unsafe.Add(a, uint32(Y))) = uint8(du)
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(e)+2)))
	if uint32((bJ-65)&255) < 26 {
		goto bE
	}
	dv = bJ
bF:
	*(*uint8)(unsafe.Add(a, uint32(Y)+1)) = uint8(dv)
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(e)+3)))
	if uint32((bK-65)&255) < 26 {
		goto bG
	}
	dw = bK
bH:
	*(*uint8)(unsafe.Add(a, uint32(Y)+2)) = uint8(dw)
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(e)+4)))
	if uint32((bL-65)&255) < 26 {
		goto bI
	}
	dx = bL
bJ:
	*(*uint8)(unsafe.Add(a, uint32(Y)+3)) = uint8(dx)
	eV = *(*int32)(unsafe.Add(a, uint32(l2)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	m.StepsLeft = b - 1
	m.T0[eW].(func(*base.Module, int32, int32, int32))(m, l2, Y, 4)
	a = m.M
	b = m.StepsLeft
	goto aw
bC:
	du = bI - dt
	goto bD
bE:
	dv = bJ | 32
	goto bF
bG:
	dw = bK | 32
	goto bH
bI:
	dx = bL | 32
	goto bJ
aJ:
	*(*int32)(unsafe.Add(a, uint32(l5))) = aK
	k = aK
	t = ce
	dS = 0
	goto aK
ax:
	cf = y
	cg = z
	ch = 1
	goto I
ay:
	dC = bV - 32
	goto az
aA:
	dD = bW - 32
	goto aB
aC:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	if uint32((bX-97)&255) < 26 {
		goto bK
	}
	dE = bX
bL:
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(dE)
	goto aD
bK:
	dE = bX - 32
	goto bL
H:
	dQ = *(*int32)(unsafe.Add(a, uint32((dP-25805744)<<14>>16<<2)+uint32(_consts[59])))
	m.StepsLeft = b - 1
	e3 = Fn1018(m, dQ)
	a = m.M
	b = m.StepsLeft
	e4 = *(*int32)(unsafe.Add(a, uint32(l3)))
	e5 = *(*int32)(unsafe.Add(a, uint32(e4)+8))
	m.StepsLeft = b - 1
	m.T0[e5].(func(*base.Module, int32, int32, int32))(m, l3, dQ, e3)
	a = m.M
	b = m.StepsLeft
	goto D
aG:
	dP = aH - 4
	goto H
aL:
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(k)+2)))
	aL = base.B2i32(e8 == 45)
	goto o
aM:
	dU = 2
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(k)+1)))
	if dV == 45 {
		goto bM
	}
	dW = 1
bN:
	if dV == 95 {
		goto bO
	}
	dX = dW
bP:
	aM = dX
	goto aN
bM:
	dW = dU
	goto bN
bO:
	dX = dU
	goto bP
aO:
	d0 = dY + aM
	cl = t - d0
	*(*int32)(unsafe.Add(a, uint32(l0)+4)) = cl
	cm = d0 + k
	*(*int32)(unsafe.Add(a, uint32(l0))) = cm
	if l5 != 0 {
		goto bQ
	}
bR:
	if cl == 0 {
		goto a
	}
	aO = 1
	B = cm
	ac = cl
	goto n
bQ:
	*(*int32)(unsafe.Add(a, uint32(l5))) = cm
	goto bR
aP:
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(B)+2)))
	aP = base.B2i32(fc == 45)
	goto p
aR:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(aR))))
	if fe == 45 {
		goto bS
	}
	aT = u - 1
	cp = 0
	aU = n + 2
	if base.B2i32(aU&3 == cp)|base.B2i32(aT == cp) != 0 {
		C = aU
		D = aT
		ad = base.B2i32(aT != cp)
		goto i
	}
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(aU))))
	if ff == 45 {
		P = aU
		Q = aT
		goto d
	}
	aV = u - 2
	cq = 0
	eE = 3
	aW = n + eE
	if base.B2i32(aW&eE == cq)|base.B2i32(aV == cq) != 0 {
		C = aW
		D = aV
		ad = base.B2i32(aV != cq)
		goto i
	}
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(aW))))
	if fg == 45 {
		P = aW
		Q = aV
		goto d
	}
	d4 = 3
	aX = u - d4
	cr = 0
	aY = n + 4
	if base.B2i32(aY&d4 == cr)|base.B2i32(aX == cr) != 0 {
		C = aY
		D = aX
		ad = base.B2i32(aX != cr)
		goto i
	}
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(aY))))
	if fh == 45 {
		P = aY
		Q = aX
		goto d
	}
	d5 = u - 4
	C = n + 5
	D = d5
	ad = base.B2i32(d5 != 0)
	goto i
bS:
	P = aR
	Q = u
	goto d
aS:
	aZ = C
	cs = D
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fj = *(*int32)(unsafe.Add(a, uint32(aZ)))
	d6 = fj ^ 757935405
	d7 = -2139062144
	if (16843008-d6|d6)&d7 != d7 {
		P = aZ
		Q = cs
		goto d
	}
	d8 = 4
	d9 = aZ + d8
	ct = cs - d8
	if 3 < uint32(ct) {
		aZ = d9
		cs = ct
		goto bT
	}
	ea = d9
	cu = ct
	goto aT
aV:
	cv = a0
	goto aW
aX:
	eg = *(*int32)(unsafe.Add(a, uint32(l0)))
	v = eg + cw
	w = ef - cw
	a1 = 0
	if base.B2i32(v&3 == a1)|base.B2i32(w == a1) == a1 {
		goto bU
	}
	E = v
	F = w
	ae = base.B2i32(w != a1)
l:
	if ae == 0 {
		goto K
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	if base.B2i32(45 == fp)|base.B2i32(uint32(F) < 4) == 0 {
		goto bV
	}
	ep = E
	cD = F
bW:
	if cD == 0 {
		goto K
	}
	R = ep
	S = cD
e:
	a9 = R
	eq = S
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(a9))))
	if 45 == fr {
		goto bY
	}
	er = 1
	es = eq - er
	if es != 0 {
		a9 = a9 + er
		eq = es
		goto bX
	}
K:
	cE = 0
bZ:
	if cE != 0 {
		goto b0
	}
	et = -1
b1:
	G = et
	goto aY
bU:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	if fl == 45 {
		goto b2
	}
	eh = 1
	a2 = w - eh
	cx = 0
	a3 = v + eh
	if base.B2i32(a3&3 == cx)|base.B2i32(a2 == cx) != 0 {
		E = a3
		F = a2
		ae = base.B2i32(a2 != cx)
		goto l
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(a3))))
	if fm == 45 {
		R = a3
		S = a2
		goto e
	}
	ei = 2
	a4 = w - ei
	cy = 0
	a5 = v + ei
	if base.B2i32(a5&3 == cy)|base.B2i32(a4 == cy) != 0 {
		E = a5
		F = a4
		ae = base.B2i32(a4 != cy)
		goto l
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(a5))))
	if fn == 45 {
		R = a5
		S = a4
		goto e
	}
	cz = 3
	a6 = w - cz
	cA = 0
	a7 = v + cz
	if base.B2i32(a7&cz == cA)|base.B2i32(a6 == cA) != 0 {
		E = a7
		F = a6
		ae = base.B2i32(a6 != cA)
		goto l
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(a7))))
	if fo == 45 {
		R = a7
		S = a6
		goto e
	}
	ej = 4
	ek = w - ej
	E = v + ej
	F = ek
	ae = base.B2i32(ek != 0)
	goto l
b2:
	R = v
	S = w
	goto e
bV:
	a8 = E
	cB = F
b3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fq = *(*int32)(unsafe.Add(a, uint32(a8)))
	el = fq ^ 757935405
	em = -2139062144
	if (16843008-el|el)&em != em {
		R = a8
		S = cB
		goto e
	}
	en = 4
	eo = a8 + en
	cC = cB - en
	if 3 < uint32(cC) {
		a8 = eo
		cB = cC
		goto b3
	}
	ep = eo
	cD = cC
	goto bW
bY:
	cE = a9
	goto bZ
b0:
	et = cE - eg
	goto b1
aZ:
	eu = aQ
	goto a0
a1:
	ev = -1
	goto a2
a4:
	ex = -1
	goto a5
a6:
	ey = ba | 32
	goto a7
a8:
	ez = af | 32
	goto a9
bb:
	if aO != 0 {
		goto b4
	}
b5:
	fv = int32(*(*uint16)(unsafe.Add(a, _consts[60])))
	*(*uint16)(unsafe.Add(a, uint32(f)+20)) = uint16(fv)
	fw = *(*int32)(unsafe.Add(a, _consts[61]))
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = fw
	fx = *(*int32)(unsafe.Add(a, uint32(l4)))
	fy = *(*int32)(unsafe.Add(a, uint32(fx)+8))
	m.StepsLeft = b - 1
	m.T0[fy].(func(*base.Module, int32, int32, int32))(m, l4, f+16, 5)
	a = m.M
	b = m.StepsLeft
	goto bc
b4:
	ft = *(*int32)(unsafe.Add(a, uint32(l4)))
	fu = *(*int32)(unsafe.Add(a, uint32(ft)+8))
	m.StepsLeft = b - 1
	m.T0[fu].(func(*base.Module, int32, int32, int32))(m, l4, 8539362, 1)
	a = m.M
	b = m.StepsLeft
	goto b5
}
func Fn9562(m *base.Module, l0 int32) {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var o, ln, d, e, fh, lo, r, lp, ct, fi, fj, fk, lq, lr, ls, lt int32
	var lu, lv, lw, lx, ly, lz, lA, lB, h, lC, fl, aT, fm, cu, cv, cw int32
	var lD, X, fn, fo, f, lE, lF, j, lG, fp, lH, lI, lJ, fq, fr, aU int32
	var lK, fs, cx, ft, aV, fu, lL, lM, lN, lO, fv, fw, fx, lP, fy, lQ int32
	var lR, fz, lS, cy, T, fA, ax, lT, lU, lV, fB, fC, fD, cz, aW, cA int32
	var fE, ay, lW, lX, lY, fF, cB, cC, cD, lZ, l1, l2, fG, cE, fH, fI int32
	var aX, l3, fJ, fK, l4, l5, l6, l7, l8, az, fL, cF, fM, fN, cG, l9 int32
	var Y, fO, aY, cH, ma, fP, c, mb, mc, md, Z, me, mf, aZ, cI, fQ int32
	var a0, a1, fR, fS, mg, fT, cJ, fU, mh, cK, s, cL, mi, mj, fV, fW int32
	var mk, fX, ml, mm, mn, mo, fY, mp, fZ, mq, mr, ms, aa, mt, mu, a2 int32
	var cM, f0, a3, a4, f1, f2, mv, f3, cN, f4, mw, cO, t, cP, mx, my int32
	var f5, f6, mz, f7, mA, mB, mC, mD, f8, mE, mF, mG, ab, mH, mI, a5 int32
	var cQ, f9, a6, a7, ga, gb, mJ, gc, cR, gd, mK, cS, u, cT, mL, mM int32
	var ge, gf, mN, gg, mO, mP, mQ, mR, gh, mS, mT, mU, ac, mV, mW, a8 int32
	var cU, gi, a9, ba, gj, gk, mX, gl, cV, gm, mY, cW, v, cX, mZ, m0 int32
	var gn, gp, m1, gq, m2, m3, m4, m5, gr, m6, m7, m8, ad, m9, na, bb int32
	var cY, gs, bc, bd, gt, gu, nb, gv, cZ, gw, nc, c0, w, c1, nd, ne int32
	var gx, gy, nf, gz, ng, nh, ni, nj, gA, nk, nl, nm, ae, nn, no, be int32
	var c2, gB, bf, bg, gC, gD, np, gE, c3, gF, nq, c4, x, c5, nr, ns int32
	var gG, gH, nt, gI, nu, nv, nw, nx, gJ, ny, nz, nA, af, nB, nC, bh int32
	var c6, gK, bi, bj, gL, gM, nD, gN, c7, gO, nE, c8, y, c9, nF, nG int32
	var gP, gQ, nH, gR, nI, nJ, nK, nL, gS, nM, nN, nO, ag, nP, nQ, bk int32
	var da, gT, bl, bm, gU, gV, nR, gW, db, gX, nS, dc, z, dd, nT, nU int32
	var gY, gZ, nV, g0, nW, nX, nY, nZ, g1, n0, n1, n2, ah, n3, n4, bn int32
	var de, g2, bo, bp, g3, g4, n5, g5, df, g6, n6, dg, A, dh, n7, n8 int32
	var g7, g8, n9, g9, oa, ob, oc, od, ha, oe, of, og, ai, oh, oi, bq int32
	var di, hb, br, bs, hc, hd, oj, he, dj, hf, ok, dk, B, dl, ol, om int32
	var hg, hh, on, hi, oo, op, oq, or, hj, os, ot, ou, aj, ov, ow, bt int32
	var dm, hk, bu, bv, hl, hm, ox, hn, dn, ho, oy, do, C, dp, oz, oA int32
	var hp, hq, oB, hr, oC, oD, oE, oF, hs, oG, oH, oI, ak, oJ, oK, bw int32
	var dq, ht, bx, by, hu, hv, oL, hw, dr, hx, oM, ds, D, dt, oN, oO int32
	var hy, hz, oP, hA, oQ, oR, oS, oT, hB, oU, oV, oW, al, oX, oY, bz int32
	var du, hC, bA, bB, hD, hE, oZ, hF, dv, hG, o0, dw, E, dx, o1, o2 int32
	var hH, hI, o3, hJ, o4, o5, o6, o7, hK, o8, o9, pa, am, pb, pc, bC int32
	var dy, hL, bD, bE, hM, hN, pd, hO, dz, hP, pe, dA, F, dB, pf, pg int32
	var hQ, hR, ph, hS, pi, pj, pk, pl, hT, pm, pn, po, an, pp, pq, bF int32
	var dC, hU, bG, bH, hV, hW, pr, hX, dD, hY, ps, dE, G, dF, pt, pu int32
	var hZ, h0, pv, h1, pw, px, py, pz, h2, pA, pB, pC, ao, pD, pE, bI int32
	var dG, h3, bJ, bK, h4, h5, pF, h6, dH, h7, pG, dI, H, dJ, pH, pI int32
	var h8, h9, pJ, ia, pK, pL, pM, pN, ib, pO, pP, pQ, ap, pR, pS, bL int32
	var dK, ic, bM, bN, id, ie, pT, ig, dL, ih, pU, dM, I, dN, pV, pW int32
	var ii, ij, pX, ik, pY, pZ, p0, p1, il, p2, p3, p4, aq, p5, p6, bO int32
	var dO, im, bP, bQ, in, io, p7, ip, dP, iq, p8, dQ, J, dR, p9, qa int32
	var ir, is, qb, it, qc, qd, qe, qf, iu, qg, qh, qi, ar, qj, qk, bR int32
	var dS, iv, bS, bT, iw, ix, ql, iy, dT, iz, qm, dU, K, dV, qn, qo int32
	var iA, iB, qp, iC, qq, qr, qs, qt, iD, qu, qv, qw, as, qx, qy, bU int32
	var dW, iE, bV, bW, iF, iG, qz, iH, dX, iI, qA, dY, L, dZ, qB, qC int32
	var iJ, iK, qD, iL, qE, qF, qG, qH, iM, qI, qJ, qK, at, qL, qM, bX int32
	var d0, iN, bY, bZ, iO, iP, qN, iQ, d1, iR, qO, d2, N, d3, qP, qQ int32
	var iS, iT, qR, iU, qS, qT, qU, qV, iV, qW, qX, iW, U, qY, O, qZ int32
	var d4, iX, iY, iZ, q0, q1, q2, q3, q4, q5, q6, q7, q8, q9, ra, rb int32
	var g, rc, i0, aA, b0, i1, i2, i3, b1, aB, rd, i4, d5, d6, i5, i6 int32
	var re, rf, k, rg, i7, rh, ri, rj, i8, i9, b2, rk, ja, d7, jb, b3 int32
	var jc, rl, rm, d8, l, rn, aI, jd, ro, rp, i, rq, je, rr, rs, rt int32
	var jf, jg, b4, ru, jh, d9, ji, b5, jj, rv, rw, rx, ry, b6, ea, rz int32
	var rA, eb, rB, jk, rC, rD, au, rE, rF, b7, ec, jl, b8, b9, jm, jn int32
	var rG, jo, ed, jp, rH, ee, P, ef, rI, rJ, jq, jr, rK, js, rL, rM int32
	var rN, rO, jt, rP, rQ, rR, ju, V, jv, jw, jx, aC, jy, jz, rS, rT int32
	var rU, rV, eg, rW, rX, rY, rZ, eh, ei, jA, jB, ej, jC, jD, r0, r1 int32
	var jE, jF, jG, ek, r2, aJ, jH, r3, ca, jI, r4, cb, el, jJ, p, r5 int32
	var Q, r6, jK, jL, jM, em, jN, jO, jP, en, jQ, eo, jR, ep, jS, jT int32
	var av, aD, cc, jU, jV, jW, eq, jX, jY, er, cd, jZ, es, ce, cf, et int32
	var j0, j1, j2, j3, r7, r8, j4, j5, r9, sa, j6, j7, j8, sb, j9, sc int32
	var sd, ka, se, eu, W, kb, aE, sf, sg, sh, kc, kd, ke, ev, cg, ew int32
	var kf, aF, si, sj, sk, kg, ex, ey, ez, sl, sm, sn, kh, eA, ki, kj int32
	var ch, so, kk, kl, sp, sq, sr, ss, st, aK, km, eB, kn, aL, eC, ko int32
	var kp, eD, kq, su, aM, sv, kr, sw, eE, ks, sx, kt, aN, eF, ku, kv int32
	var eG, kw, sy, aO, sz, kx, sA, eH, ky, sB, kz, kA, ci, sC, kB, eI int32
	var kC, cj, kD, kE, sD, sE, kF, ck, sF, kG, eJ, kH, cl, kI, kJ, sG int32
	var sH, aw, aG, aH, aP, sI, kK, R, aQ, aR, eK, kL, kM, sJ, S, eL int32
	var eM, aS, sK, kN, eN, kO, kP, sL, eO, eP, eQ, cm, cn, q, kQ, co int32
	var sM, kR, eR, kS, cp, kT, kU, sN, sO, cq, n, kV, cr, sP, kW, eS int32
	var kX, cs, kY, kZ, sQ, sR int32
	var eT, eU, sS, eV, k0, sT, eW, k1, sU, eX, k2, sV, eY, k3, sW, eZ int64
	var k4, sX, e0, k5, sY, e1, k6, sZ, e2, k7, s0, e3, k8, s1, e4, k9 int64
	var s2, e5, la, s3, e6, lb, s4, e7, lc, s5, e8, ld, s6, e9, le, s7 int64
	var fa, lf, s8, fb, lg, s9, fc, lh, ta, fd, li, tb, fe, lj, tc, ff int64
	var lk, ll, td, fg, lm int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = mi, mp, mx, mE, mL, mS, mZ, m6, nd, nk, nr, ny, nF, nM, nT, n0
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = n7, oe, ol, os, oz, oG, oN, oU, o1, o8, pf, pm, pt, pA, pH, pO
	_, _, _, _, _, _, _, _, _, _, _, _ = pV, p2, p9, qg, qn, qu, qB, qI, qP, qW, rI, rP
	o = 0
	ln = m.G0
	d = ln - 592
	m.G0 = d
	*(*int32)(unsafe.Add(a, _consts[62])) = 5494
	*(*int32)(unsafe.Add(a, _consts[63])) = 1363
	m.StepsLeft = b - 1
	e = Fn8848(m, o, o, 8433777, 2, l0)
	a = m.M
	b = m.StepsLeft
	fh = 8446577
	lo = m.G0
	r = lo - 16
	m.G0 = r
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = fh
	if l0 == o {
		h = o
		goto c
	}
	lp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < lp {
		h = o
		goto c
	}
	if e == 0 {
		goto aG
	}
	ct = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(ct&-268435456 != 536870912)&base.B2i32(ct&-536870912 != 1073741824) == 0 {
		goto aH
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	h = o
c:
	m.G0 = r + 16
	lC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lC <= 0 {
		goto aI
	}
	eO = d
	eP = e
	eQ = h
aJ:
	if eQ == 0 {
		cq = eO
		n = eP
		goto F
	}
	cm = eO
	cn = eP
	q = eQ
aK:
	kQ = *(*int32)(unsafe.Add(a, uint32(q)+4))
	if kQ != 0 {
		goto aL
	}
aM:
	eR = *(*int32)(unsafe.Add(a, uint32(q)+8))
	kS = 0
	if base.B2i32(eR == kS)|base.B2i32(eR == 25542640) == kS {
		goto aN
	}
aO:
	cp = *(*int32)(unsafe.Add(a, uint32(q)+16))
	kT = 0
	if base.B2i32(cp == 25542640)|base.B2i32(cp == kT)|base.B2i32(cp == q+20) == kT {
		goto aP
	}
aQ:
	kU = 0
	*(*int32)(unsafe.Add(a, uint32(q)+84)) = kU
	*(*int32)(unsafe.Add(a, uint32(q)+16)) = kU
	sN = *(*int32)(unsafe.Add(a, uint32(q)+96))
	if base.B2i32(q == 25542640)|base.B2i32(sN != 19700503) != 0 {
		cq = cm
		n = cn
		goto F
	}
	sO = *(*int32)(unsafe.Add(a, uint32(q)+100))
	if sO != 19641227 {
		cq = cm
		n = cn
		goto F
	}
	m.StepsLeft = b - 1
	Fn1062(m, q)
	a = m.M
	b = m.StepsLeft
	cq = cm
	n = cn
F:
	if n == 0 {
		goto G
	}
	kV = *(*int32)(unsafe.Add(a, uint32(n)+4))
	if kV != 0 {
		goto aR
	}
aS:
	eS = *(*int32)(unsafe.Add(a, uint32(n)+8))
	kX = 0
	if base.B2i32(eS == kX)|base.B2i32(eS == 25542640) == kX {
		goto aT
	}
aU:
	cs = *(*int32)(unsafe.Add(a, uint32(n)+16))
	kY = 0
	if base.B2i32(cs == 25542640)|base.B2i32(cs == kY)|base.B2i32(cs == n+20) == kY {
		goto aV
	}
aW:
	kZ = 0
	*(*int32)(unsafe.Add(a, uint32(n)+84)) = kZ
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = kZ
	sQ = *(*int32)(unsafe.Add(a, uint32(n)+96))
	if base.B2i32(n == 25542640)|base.B2i32(sQ != 19700503) != 0 {
		goto G
	}
	sR = *(*int32)(unsafe.Add(a, uint32(n)+100))
	if sR != 19641227 {
		goto G
	}
	m.StepsLeft = b - 1
	Fn1062(m, n)
	a = m.M
	b = m.StepsLeft
G:
	m.G0 = cq + 592
	m.StepsLeft = b
	return
aG:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	h = o
	goto c
aH:
	fi = *(*int32)(unsafe.Add(a, uint32(e)+4))
	fj = r + 8
	m.StepsLeft = b - 1
	fk = Fn8891(m, fi+20, ct, r+4, fj)
	a = m.M
	b = m.StepsLeft
	if fk == -1 {
		goto aX
	}
	ly = *(*int32)(unsafe.Add(a, uint32(r)+8))
	lz = *(*int32)(unsafe.Add(a, uint32(e+12)))
	lA = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	lB = Fn8846(m, fi, fk, ly, -1, lz, lA, 0, o, l0)
	a = m.M
	b = m.StepsLeft
	h = lB
	goto c
N:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	h = o
	goto c
aX:
	*(*int32)(unsafe.Add(a, uint32(r)+8)) = fh
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if lq == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	lr = Fn8856(m, e, fj, r+12, l0)
	a = m.M
	b = m.StepsLeft
	ls = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ls {
		goto N
	}
	lt = *(*int32)(unsafe.Add(a, uint32(r)+12))
	lu = *(*int32)(unsafe.Add(a, uint32(r)+8))
	lv = *(*int32)(unsafe.Add(a, uint32(e+12)))
	lw = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	lx = Fn8846(m, lr, lt, lu, -1, lv, lw, 0, o, l0)
	a = m.M
	b = m.StepsLeft
	h = lx
	goto c
aI:
	fl = *(*int32)(unsafe.Add(a, uint32(h)+108))
	*(*int32)(unsafe.Add(a, _consts[64])) = fl
	aT = fl << 2
	if aT == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	cu = Fn1061(m, aT)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[65])) = cu
	if cu != 0 {
		cv = cu
		goto O
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	cm = d
	cn = e
	q = h
	goto aK
O:
	if aT != 0 {
		goto aZ
	}
a0:
	eT = 0
	*(*int64)(unsafe.Add(a, uint32(d)+564)) = eT
	*(*int32)(unsafe.Add(a, uint32(d)+556)) = 25883420
	cw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+560)) = cw
	*(*int64)(unsafe.Add(a, uint32(d)+572)) = eT
	*(*int64)(unsafe.Add(a, uint32(d)+580)) = eT
	*(*int32)(unsafe.Add(a, uint32(d)+588)) = cw
	lD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cw < lD {
		goto P
	}
	m.StepsLeft = b - 1
	X = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if X != 0 {
		goto a1
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+564)) = 0
P:
	fo = 0
	*(*int32)(unsafe.Add(a, uint32(d)+552)) = fo
	*(*int32)(unsafe.Add(a, uint32(d)+544)) = 25956828
	*(*int32)(unsafe.Add(a, uint32(d)+540)) = cv
	*(*int32)(unsafe.Add(a, uint32(d)+536)) = 25883176
	f = d + 556
	*(*int32)(unsafe.Add(a, uint32(d)+548)) = f
	lE = 8446577
	lF = m.G0
	j = lF - 144
	m.G0 = j
	lG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fo < lG {
		goto H
	}
	fp = j + 32
	base.MemoryFill(m, fp, int32(0), int32(112))
	lH = int32(*(*uint8)(unsafe.Add(a, _consts[66])))
	if lH != 0 {
		goto a2
	}
	fq = e
a3:
	*(*int32)(unsafe.Add(a, uint32(j)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, fq, j+12, d+536, l0)
	a = m.M
	b = m.StepsLeft
a4:
	fr = *(*int32)(unsafe.Add(a, uint32(j)+36))
	if fr != 0 {
		goto a5
	}
a6:
	cx = *(*int32)(unsafe.Add(a, uint32(j)+40))
	ft = 0
	if base.B2i32(cx == ft)|base.B2i32(cx == 25542640) == ft {
		goto a7
	}
a8:
	aV = *(*int32)(unsafe.Add(a, uint32(j)+48))
	fu = 0
	if base.B2i32(aV == 25542640)|base.B2i32(aV == fu)|base.B2i32(aV == j+52) == fu {
		goto a9
	}
ba:
	lL = *(*int32)(unsafe.Add(a, uint32(j)+128))
	if lL != 19700503 {
		goto H
	}
	lM = *(*int32)(unsafe.Add(a, uint32(j)+132))
	if lM != 19641227 {
		goto H
	}
	m.StepsLeft = b - 1
	Fn1062(m, j+32)
	a = m.M
	b = m.StepsLeft
H:
	m.G0 = j + 144
	lN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < lN {
		goto a
	}
	lO = *(*int32)(unsafe.Add(a, uint32(f)+24))
	fv = 0
	fw = *(*int32)(unsafe.Add(a, uint32(f)+32))
	if fv < fw {
		goto bb
	}
	fx = fv
bc:
	if fx != 0 {
		goto a
	}
	if fw != 0 {
		goto bd
	}
	fy = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if fy == 0 {
		goto be
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(f)+12))
	lR = *(*int32)(unsafe.Add(a, uint32(f)+8))
	fz = 0
	m.StepsLeft = b - 1
	Fn8607(m, lQ, fy, 8, 5502, lR, fz, l0)
	a = m.M
	b = m.StepsLeft
	lS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if fz < lS {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(f)+8))
	T = *(*int32)(unsafe.Add(a, uint32(cy)))
	fA = *(*int32)(unsafe.Add(a, uint32(f)+12))
	ax = *(*int32)(unsafe.Add(a, uint32(fA)))
	if 0 <= ax {
		goto bf
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(T-ax))))
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(T+(ax^-1)))))
	fB = 1 - ax
	fC = lU | lV<<8
bg:
	fD = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if fD < 2 {
		cE = cy
		goto Q
	}
	cz = fB + T
	aW = fC
	cA = fA + 8
	fE = fD - 1
bh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(cA)))
	if 0 <= ay {
		goto bi
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(T-ay))))
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(T+(ay^-1)))))
	fF = 1 - ay
	cB = lX | lY<<8
bj:
	cC = T + fF
	if aW != cB {
		goto R
	}
	if aW == 0 {
		goto S
	}
	cD = aW - 1
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(cz+cD))))
	l1 = int32(*(*uint8)(unsafe.Add(a, uint32(cC+cD))))
	if lZ != l1 {
		goto R
	}
	m.StepsLeft = b - 1
	l2 = Fn1011(m, cz, cC, cD)
	a = m.M
	b = m.StepsLeft
	if l2 == 0 {
		goto S
	}
R:
	fG = fE - 1
	if fG != 0 {
		cz = cC
		aW = cB
		cA = cA + 8
		fE = fG
		goto bh
	}
	cE = cy
Q:
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = 0
	fH = 1024
	fI = *(*int32)(unsafe.Add(a, uint32(cE)+52))
	if fI <= fH {
		goto bk
	}
	aX = fI
bl:
	l3 = *(*int32)(unsafe.Add(a, uint32(f)+28))
	if l3 < aX {
		goto bm
	}
bn:
	l4 = *(*int32)(unsafe.Add(a, uint32(f)+20))
	m.StepsLeft = b - 1
	Fn9609(m, f, l4)
	a = m.M
	b = m.StepsLeft
	l5 = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if l5 != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
a:
	l6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < l6 {
		S = d
		eL = e
		eM = h
		goto T
	}
	l7 = *(*int32)(unsafe.Add(a, uint32(d)+584))
	l8 = *(*int32)(unsafe.Add(a, uint32(d)+580))
	az = *(*int32)(unsafe.Add(a, uint32(d)+588))
	if az == 0 {
		goto bo
	}
	m.StepsLeft = b - 1
	cF = Fn1061(m, az)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[67])) = cF
	if cF != 0 {
		fM = cF
		goto U
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	S = d
	eL = e
	eM = h
T:
	*(*int32)(unsafe.Add(a, uint32(S)+556)) = 25883420
	aS = *(*int32)(unsafe.Add(a, uint32(S)+564))
	if aS == 0 {
		goto V
	}
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+8)))
	if sK == 0 {
		goto W
	}
	kN = *(*int32)(unsafe.Add(a, uint32(aS)))
	if kN == 25542640 {
		goto W
	}
	m.StepsLeft = b - 1
	Fn1062(m, kN)
	a = m.M
	b = m.StepsLeft
W:
	if aS == 25542640 {
		goto V
	}
	m.StepsLeft = b - 1
	Fn1062(m, aS)
	a = m.M
	b = m.StepsLeft
V:
	eN = *(*int32)(unsafe.Add(a, uint32(S)+568))
	kO = 0
	if base.B2i32(eN == kO)|base.B2i32(eN == 25542640) == kO {
		goto bp
	}
bq:
	kP = *(*int32)(unsafe.Add(a, uint32(S)+580))
	if kP != 25542640 {
		goto br
	}
bs:
	*(*int32)(unsafe.Add(a, uint32(S)+556)) = 25883640
	sL = *(*int32)(unsafe.Add(a, uint32(S)+560))
	m.StepsLeft = b - 1
	Fn8591(m, sL)
	a = m.M
	b = m.StepsLeft
	eO = S
	eP = eL
	eQ = eM
	goto aJ
aY:
	fm = 25542640
	*(*int32)(unsafe.Add(a, _consts[65])) = fm
	cv = fm
	goto O
aZ:
	base.MemoryFill(m, cv, int32(0), aT)
	goto a0
a1:
	fn = 0
	*(*int32)(unsafe.Add(a, uint32(X)+52)) = fn
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(X)+8)) = uint16(fn)
	*(*int32)(unsafe.Add(a, uint32(X))) = X + 9
	*(*int32)(unsafe.Add(a, uint32(d)+564)) = X
	goto P
a2:
	m.StepsLeft = b - 1
	lI = Fn8850(m, e, lE, fp, l0)
	a = m.M
	b = m.StepsLeft
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < lJ {
		goto a4
	}
	fq = lI
	goto a3
a5:
	aU = fr
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lK = *(*int32)(unsafe.Add(a, uint32(aU)+64))
	*(*int32)(unsafe.Add(a, uint32(aU)+64)) = lK - 1
	fs = *(*int32)(unsafe.Add(a, uint32(aU)+8))
	if fs != 0 {
		aU = fs
		goto bt
	}
	goto a6
a7:
	m.StepsLeft = b - 1
	Fn1062(m, cx)
	a = m.M
	b = m.StepsLeft
	goto a8
a9:
	m.StepsLeft = b - 1
	Fn1062(m, aV)
	a = m.M
	b = m.StepsLeft
	goto ba
S:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto a
bb:
	fx = lO
	goto bc
bd:
	lP = *(*int32)(unsafe.Add(a, uint32(f)+8))
	cE = lP
	goto Q
be:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto a
bf:
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(ax+T))))
	fB = ax + 1
	fC = lT
	goto bg
bi:
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(ay+T))))
	fF = ay + 1
	cB = lW
	goto bj
bk:
	aX = fH
	goto bl
bm:
	fJ = *(*int32)(unsafe.Add(a, uint32(f)+24))
	if fJ != 25542640 {
		goto bu
	}
bv:
	m.StepsLeft = b - 1
	fK = Fn1061(m, aX)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = fK
	if fK == 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = aX
	goto bn
bu:
	m.StepsLeft = b - 1
	Fn1062(m, fJ)
	a = m.M
	b = m.StepsLeft
	goto bv
bw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = 0
	goto a
U:
	fN = l8 + (l7 - az)
	if az != 0 {
		goto bx
	}
by:
	eU = 0
	*(*int64)(unsafe.Add(a, uint32(d)+508)) = eU
	*(*int32)(unsafe.Add(a, uint32(d)+500)) = 25883420
	cG = 0
	*(*int32)(unsafe.Add(a, uint32(d)+504)) = cG
	*(*int64)(unsafe.Add(a, uint32(d)+516)) = eU
	*(*int64)(unsafe.Add(a, uint32(d)+524)) = eU
	*(*int32)(unsafe.Add(a, uint32(d)+532)) = cG
	l9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if cG < l9 {
		R = d
		aQ = e
		aR = h
		goto D
	}
	m.StepsLeft = b - 1
	Y = Fn1061(m, 56)
	a = m.M
	b = m.StepsLeft
	if Y == 0 {
		goto bz
	}
	fO = 0
	*(*int32)(unsafe.Add(a, uint32(Y)+52)) = fO
	*(*int32)(unsafe.Add(a, uint32(Y)+4)) = 40
	*(*uint16)(unsafe.Add(a, uint32(Y)+8)) = uint16(fO)
	*(*int32)(unsafe.Add(a, uint32(Y))) = Y + 9
	*(*int32)(unsafe.Add(a, uint32(d)+508)) = Y
	aY = -256
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cH = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[68])))
	*(*int32)(unsafe.Add(a, uint32(d)+492)) = cH
	if cH != 0 {
		goto bB
	}
	fP = 0
bC:
	*(*int32)(unsafe.Add(a, uint32(d)+496)) = fP
	sS = *(*int64)(unsafe.Add(a, uint32(d)+492))
	*(*int64)(unsafe.Add(a, uint32(d)+168)) = sS
	c = d + 500
	mb = *(*int32)(unsafe.Add(a, uint32(aY)+uint32(_consts[69])))
	mc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < mc {
		goto f
	}
	md = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < md {
		goto bD
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+20))
	me = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Z != me {
		goto bE
	}
	if Z != 0 {
		goto bF
	}
	aZ = 1024
bG:
	if 536870911 < uint32(aZ) {
		goto bH
	}
	cI = aZ << 3
bI:
	if cI == 0 {
		goto bJ
	}
	m.StepsLeft = b - 1
	fQ = Fn1061(m, cI)
	a = m.M
	b = m.StepsLeft
	if fQ == 0 {
		goto bK
	}
	a0 = fQ
bL:
	a1 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if Z <= 0 {
		goto X
	}
	fR = Z << 3
	if fR == 0 {
		goto X
	}
	base.MemoryCopy(m, a0, a1, fR)
X:
	fS = 0
	if base.B2i32(a1 == fS)|base.B2i32(a1 == 25542640) == fS {
		goto bM
	}
	fT = Z
bN:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a0
	cJ = fT
	fU = a0
bO:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cJ + 1
	mh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < mh {
		goto f
	}
	eV = *(*int64)(unsafe.Add(a, uint32(d+168)))
	k0 = int64(uint64(eV) >> 32)
	cK = base.I32_wrap_i64(k0)
	if 65536 <= cK {
		goto bP
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cL = *(*int32)(unsafe.Add(a, uint32(s)+52))
	if cK < 256 {
		goto bQ
	}
	m.StepsLeft = b - 1
	mi = Fn8439(m, s, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(eV)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	mj = *(*int32)(unsafe.Add(a, uint32(s)+52))
	fV = cL ^ -1
	fW = mj
bR:
	m.StepsLeft = b - 1
	mk = Fn8438(m, s, fW+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if mk != 0 {
		goto bS
	}
bT:
	fY = fU + cJ<<3
	*(*int32)(unsafe.Add(a, uint32(fY)+4)) = mb - -64
	*(*int32)(unsafe.Add(a, uint32(fY))) = fV
	m.StepsLeft = b - 1
	mp = Fn8440(m, s, base.I32_wrap_i64(eV), cK, l0)
	a = m.M
	b = m.StepsLeft
f:
	fZ = aY + 8
	if fZ != 0 {
		aY = fZ
		goto bA
	}
	mq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < mq {
		aw = d
		aG = e
		aH = h
		goto I
	}
	*(*int32)(unsafe.Add(a, uint32(d)+488)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+484)) = 8582271
	sT = *(*int64)(unsafe.Add(a, uint32(d)+484))
	*(*int64)(unsafe.Add(a, uint32(d)+160)) = sT
	mr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < mr {
		goto g
	}
	ms = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < ms {
		goto bU
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aa != mt {
		goto bV
	}
	if aa != 0 {
		goto bW
	}
	a2 = 1024
bX:
	if 536870911 < uint32(a2) {
		goto bY
	}
	cM = a2 << 3
bZ:
	if cM == 0 {
		goto b0
	}
	m.StepsLeft = b - 1
	f0 = Fn1061(m, cM)
	a = m.M
	b = m.StepsLeft
	if f0 == 0 {
		goto b1
	}
	a3 = f0
b2:
	a4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aa <= 0 {
		goto Y
	}
	f1 = aa << 3
	if f1 == 0 {
		goto Y
	}
	base.MemoryCopy(m, a3, a4, f1)
Y:
	f2 = 0
	if base.B2i32(a4 == f2)|base.B2i32(a4 == 25542640) == f2 {
		goto b3
	}
	f3 = aa
b4:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a2
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a3
	cN = f3
	f4 = a3
b5:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cN + 1
	mw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < mw {
		goto g
	}
	eW = *(*int64)(unsafe.Add(a, uint32(d+160)))
	k1 = int64(uint64(eW) >> 32)
	cO = base.I32_wrap_i64(k1)
	if 65536 <= cO {
		goto b6
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cP = *(*int32)(unsafe.Add(a, uint32(t)+52))
	if cO < 256 {
		goto b7
	}
	m.StepsLeft = b - 1
	mx = Fn8439(m, t, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(eW)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	my = *(*int32)(unsafe.Add(a, uint32(t)+52))
	f5 = cP ^ -1
	f6 = my
b8:
	m.StepsLeft = b - 1
	mz = Fn8438(m, t, f6+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if mz != 0 {
		goto b9
	}
ca:
	f8 = f4 + cN<<3
	*(*int32)(unsafe.Add(a, uint32(f8)+4)) = 128
	*(*int32)(unsafe.Add(a, uint32(f8))) = f5
	m.StepsLeft = b - 1
	mE = Fn8440(m, t, base.I32_wrap_i64(eW), cO, l0)
	a = m.M
	b = m.StepsLeft
g:
	*(*int32)(unsafe.Add(a, uint32(d)+480)) = 1
	*(*int32)(unsafe.Add(a, uint32(d)+476)) = 8582501
	sU = *(*int64)(unsafe.Add(a, uint32(d)+476))
	*(*int64)(unsafe.Add(a, uint32(d)+152)) = sU
	mF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < mF {
		goto h
	}
	mG = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < mG {
		goto cb
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ab != mH {
		goto cc
	}
	if ab != 0 {
		goto cd
	}
	a5 = 1024
ce:
	if 536870911 < uint32(a5) {
		goto cf
	}
	cQ = a5 << 3
cg:
	if cQ == 0 {
		goto ch
	}
	m.StepsLeft = b - 1
	f9 = Fn1061(m, cQ)
	a = m.M
	b = m.StepsLeft
	if f9 == 0 {
		goto ci
	}
	a6 = f9
cj:
	a7 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ab <= 0 {
		goto Z
	}
	ga = ab << 3
	if ga == 0 {
		goto Z
	}
	base.MemoryCopy(m, a6, a7, ga)
Z:
	gb = 0
	if base.B2i32(a7 == gb)|base.B2i32(a7 == 25542640) == gb {
		goto ck
	}
	gc = ab
cl:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a6
	cR = gc
	gd = a6
cm:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cR + 1
	mK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < mK {
		goto h
	}
	eX = *(*int64)(unsafe.Add(a, uint32(d+152)))
	k2 = int64(uint64(eX) >> 32)
	cS = base.I32_wrap_i64(k2)
	if 65536 <= cS {
		goto cn
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cT = *(*int32)(unsafe.Add(a, uint32(u)+52))
	if cS < 256 {
		goto co
	}
	m.StepsLeft = b - 1
	mL = Fn8439(m, u, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(eX)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	mM = *(*int32)(unsafe.Add(a, uint32(u)+52))
	ge = cT ^ -1
	gf = mM
cp:
	m.StepsLeft = b - 1
	mN = Fn8438(m, u, gf+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if mN != 0 {
		goto cq
	}
cr:
	gh = gd + cR<<3
	*(*int32)(unsafe.Add(a, uint32(gh)+4)) = 129
	*(*int32)(unsafe.Add(a, uint32(gh))) = ge
	m.StepsLeft = b - 1
	mS = Fn8440(m, u, base.I32_wrap_i64(eX), cS, l0)
	a = m.M
	b = m.StepsLeft
h:
	*(*int32)(unsafe.Add(a, uint32(d)+472)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+468)) = 8582295
	sV = *(*int64)(unsafe.Add(a, uint32(d)+468))
	*(*int64)(unsafe.Add(a, uint32(d)+144)) = sV
	mT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < mT {
		goto i
	}
	mU = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < mU {
		goto cs
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+20))
	mV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ac != mV {
		goto ct
	}
	if ac != 0 {
		goto cu
	}
	a8 = 1024
cv:
	if 536870911 < uint32(a8) {
		goto cw
	}
	cU = a8 << 3
cx:
	if cU == 0 {
		goto cy
	}
	m.StepsLeft = b - 1
	gi = Fn1061(m, cU)
	a = m.M
	b = m.StepsLeft
	if gi == 0 {
		goto cz
	}
	a9 = gi
cA:
	ba = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ac <= 0 {
		goto aa
	}
	gj = ac << 3
	if gj == 0 {
		goto aa
	}
	base.MemoryCopy(m, a9, ba, gj)
aa:
	gk = 0
	if base.B2i32(ba == gk)|base.B2i32(ba == 25542640) == gk {
		goto cB
	}
	gl = ac
cC:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = a8
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = a9
	cV = gl
	gm = a9
cD:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cV + 1
	mY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < mY {
		goto i
	}
	eY = *(*int64)(unsafe.Add(a, uint32(d+144)))
	k3 = int64(uint64(eY) >> 32)
	cW = base.I32_wrap_i64(k3)
	if 65536 <= cW {
		goto cE
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+8))
	cX = *(*int32)(unsafe.Add(a, uint32(v)+52))
	if cW < 256 {
		goto cF
	}
	m.StepsLeft = b - 1
	mZ = Fn8439(m, v, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(eY)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	m0 = *(*int32)(unsafe.Add(a, uint32(v)+52))
	gn = cX ^ -1
	gp = m0
cG:
	m.StepsLeft = b - 1
	m1 = Fn8438(m, v, gp+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if m1 != 0 {
		goto cH
	}
cI:
	gr = gm + cV<<3
	*(*int32)(unsafe.Add(a, uint32(gr)+4)) = 130
	*(*int32)(unsafe.Add(a, uint32(gr))) = gn
	m.StepsLeft = b - 1
	m6 = Fn8440(m, v, base.I32_wrap_i64(eY), cW, l0)
	a = m.M
	b = m.StepsLeft
i:
	*(*int32)(unsafe.Add(a, uint32(d)+464)) = 4
	*(*int32)(unsafe.Add(a, uint32(d)+460)) = 8582272
	sW = *(*int64)(unsafe.Add(a, uint32(d)+460))
	*(*int64)(unsafe.Add(a, uint32(d)+136)) = sW
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < m7 {
		goto j
	}
	m8 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < m8 {
		goto cJ
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ad != m9 {
		goto cK
	}
	if ad != 0 {
		goto cL
	}
	bb = 1024
cM:
	if 536870911 < uint32(bb) {
		goto cN
	}
	cY = bb << 3
cO:
	if cY == 0 {
		goto cP
	}
	m.StepsLeft = b - 1
	gs = Fn1061(m, cY)
	a = m.M
	b = m.StepsLeft
	if gs == 0 {
		goto cQ
	}
	bc = gs
cR:
	bd = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ad <= 0 {
		goto ab
	}
	gt = ad << 3
	if gt == 0 {
		goto ab
	}
	base.MemoryCopy(m, bc, bd, gt)
ab:
	gu = 0
	if base.B2i32(bd == gu)|base.B2i32(bd == 25542640) == gu {
		goto cS
	}
	gv = ad
cT:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bb
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bc
	cZ = gv
	gw = bc
cU:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = cZ + 1
	nc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < nc {
		goto j
	}
	eZ = *(*int64)(unsafe.Add(a, uint32(d+136)))
	k4 = int64(uint64(eZ) >> 32)
	c0 = base.I32_wrap_i64(k4)
	if 65536 <= c0 {
		goto cV
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c1 = *(*int32)(unsafe.Add(a, uint32(w)+52))
	if c0 < 256 {
		goto cW
	}
	m.StepsLeft = b - 1
	nd = Fn8439(m, w, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(eZ)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	ne = *(*int32)(unsafe.Add(a, uint32(w)+52))
	gx = c1 ^ -1
	gy = ne
cX:
	m.StepsLeft = b - 1
	nf = Fn8438(m, w, gy+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if nf != 0 {
		goto cY
	}
cZ:
	gA = gw + cZ<<3
	*(*int32)(unsafe.Add(a, uint32(gA)+4)) = 192
	*(*int32)(unsafe.Add(a, uint32(gA))) = gx
	m.StepsLeft = b - 1
	nk = Fn8440(m, w, base.I32_wrap_i64(eZ), c0, l0)
	a = m.M
	b = m.StepsLeft
j:
	*(*int32)(unsafe.Add(a, uint32(d)+456)) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+452)) = 8582287
	sX = *(*int64)(unsafe.Add(a, uint32(d)+452))
	*(*int64)(unsafe.Add(a, uint32(d)+128)) = sX
	nl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < nl {
		goto k
	}
	nm = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < nm {
		goto c0
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ae != nn {
		goto c1
	}
	if ae != 0 {
		goto c2
	}
	be = 1024
c3:
	if 536870911 < uint32(be) {
		goto c4
	}
	c2 = be << 3
c5:
	if c2 == 0 {
		goto c6
	}
	m.StepsLeft = b - 1
	gB = Fn1061(m, c2)
	a = m.M
	b = m.StepsLeft
	if gB == 0 {
		goto c7
	}
	bf = gB
c8:
	bg = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ae <= 0 {
		goto ac
	}
	gC = ae << 3
	if gC == 0 {
		goto ac
	}
	base.MemoryCopy(m, bf, bg, gC)
ac:
	gD = 0
	if base.B2i32(bg == gD)|base.B2i32(bg == 25542640) == gD {
		goto c9
	}
	gE = ae
da:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = be
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bf
	c3 = gE
	gF = bf
db:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c3 + 1
	nq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < nq {
		goto k
	}
	e0 = *(*int64)(unsafe.Add(a, uint32(d+128)))
	k5 = int64(uint64(e0) >> 32)
	c4 = base.I32_wrap_i64(k5)
	if 65536 <= c4 {
		goto dc
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c5 = *(*int32)(unsafe.Add(a, uint32(x)+52))
	if c4 < 256 {
		goto dd
	}
	m.StepsLeft = b - 1
	nr = Fn8439(m, x, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(e0)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	ns = *(*int32)(unsafe.Add(a, uint32(x)+52))
	gG = c5 ^ -1
	gH = ns
de:
	m.StepsLeft = b - 1
	nt = Fn8438(m, x, gH+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if nt != 0 {
		goto df
	}
dg:
	gJ = gF + c3<<3
	*(*int32)(unsafe.Add(a, uint32(gJ)+4)) = 258
	*(*int32)(unsafe.Add(a, uint32(gJ))) = gG
	m.StepsLeft = b - 1
	ny = Fn8440(m, x, base.I32_wrap_i64(e0), c4, l0)
	a = m.M
	b = m.StepsLeft
k:
	*(*int32)(unsafe.Add(a, uint32(d)+448)) = 6
	*(*int32)(unsafe.Add(a, uint32(d)+444)) = 8582301
	sY = *(*int64)(unsafe.Add(a, uint32(d)+444))
	*(*int64)(unsafe.Add(a, uint32(d)+120)) = sY
	nz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < nz {
		goto l
	}
	nA = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < nA {
		goto dh
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if af != nB {
		goto di
	}
	if af != 0 {
		goto dj
	}
	bh = 1024
dk:
	if 536870911 < uint32(bh) {
		goto dl
	}
	c6 = bh << 3
dm:
	if c6 == 0 {
		goto dn
	}
	m.StepsLeft = b - 1
	gK = Fn1061(m, c6)
	a = m.M
	b = m.StepsLeft
	if gK == 0 {
		goto do
	}
	bi = gK
dp:
	bj = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if af <= 0 {
		goto ad
	}
	gL = af << 3
	if gL == 0 {
		goto ad
	}
	base.MemoryCopy(m, bi, bj, gL)
ad:
	gM = 0
	if base.B2i32(bj == gM)|base.B2i32(bj == 25542640) == gM {
		goto dq
	}
	gN = af
dr:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bh
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bi
	c7 = gN
	gO = bi
ds:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = c7 + 1
	nE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < nE {
		goto l
	}
	e1 = *(*int64)(unsafe.Add(a, uint32(d+120)))
	k6 = int64(uint64(e1) >> 32)
	c8 = base.I32_wrap_i64(k6)
	if 65536 <= c8 {
		goto dt
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+8))
	c9 = *(*int32)(unsafe.Add(a, uint32(y)+52))
	if c8 < 256 {
		goto du
	}
	m.StepsLeft = b - 1
	nF = Fn8439(m, y, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(e1)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	nG = *(*int32)(unsafe.Add(a, uint32(y)+52))
	gP = c9 ^ -1
	gQ = nG
dv:
	m.StepsLeft = b - 1
	nH = Fn8438(m, y, gQ+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if nH != 0 {
		goto dw
	}
dx:
	gS = gO + c7<<3
	*(*int32)(unsafe.Add(a, uint32(gS)+4)) = 259
	*(*int32)(unsafe.Add(a, uint32(gS))) = gP
	m.StepsLeft = b - 1
	nM = Fn8440(m, y, base.I32_wrap_i64(e1), c8, l0)
	a = m.M
	b = m.StepsLeft
l:
	*(*int32)(unsafe.Add(a, uint32(d)+440)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+436)) = 8582389
	sZ = *(*int64)(unsafe.Add(a, uint32(d)+436))
	*(*int64)(unsafe.Add(a, uint32(d)+112)) = sZ
	nN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < nN {
		goto m
	}
	nO = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < nO {
		goto dy
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+20))
	nP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ag != nP {
		goto dz
	}
	if ag != 0 {
		goto dA
	}
	bk = 1024
dB:
	if 536870911 < uint32(bk) {
		goto dC
	}
	da = bk << 3
dD:
	if da == 0 {
		goto dE
	}
	m.StepsLeft = b - 1
	gT = Fn1061(m, da)
	a = m.M
	b = m.StepsLeft
	if gT == 0 {
		goto dF
	}
	bl = gT
dG:
	bm = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ag <= 0 {
		goto ae
	}
	gU = ag << 3
	if gU == 0 {
		goto ae
	}
	base.MemoryCopy(m, bl, bm, gU)
ae:
	gV = 0
	if base.B2i32(bm == gV)|base.B2i32(bm == 25542640) == gV {
		goto dH
	}
	gW = ag
dI:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bk
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bl
	db = gW
	gX = bl
dJ:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = db + 1
	nS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < nS {
		goto m
	}
	e2 = *(*int64)(unsafe.Add(a, uint32(d+112)))
	k7 = int64(uint64(e2) >> 32)
	dc = base.I32_wrap_i64(k7)
	if 65536 <= dc {
		goto dK
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dd = *(*int32)(unsafe.Add(a, uint32(z)+52))
	if dc < 256 {
		goto dL
	}
	m.StepsLeft = b - 1
	nT = Fn8439(m, z, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(e2)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	nU = *(*int32)(unsafe.Add(a, uint32(z)+52))
	gY = dd ^ -1
	gZ = nU
dM:
	m.StepsLeft = b - 1
	nV = Fn8438(m, z, gZ+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if nV != 0 {
		goto dN
	}
dO:
	g1 = gX + db<<3
	*(*int32)(unsafe.Add(a, uint32(g1)+4)) = 258
	*(*int32)(unsafe.Add(a, uint32(g1))) = gY
	m.StepsLeft = b - 1
	n0 = Fn8440(m, z, base.I32_wrap_i64(e2), dc, l0)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(d)+432)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+428)) = 8582376
	s0 = *(*int64)(unsafe.Add(a, uint32(d)+428))
	*(*int64)(unsafe.Add(a, uint32(d)+104)) = s0
	n1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < n1 {
		goto n
	}
	n2 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < n2 {
		goto dP
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+20))
	n3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ah != n3 {
		goto dQ
	}
	if ah != 0 {
		goto dR
	}
	bn = 1024
dS:
	if 536870911 < uint32(bn) {
		goto dT
	}
	de = bn << 3
dU:
	if de == 0 {
		goto dV
	}
	m.StepsLeft = b - 1
	g2 = Fn1061(m, de)
	a = m.M
	b = m.StepsLeft
	if g2 == 0 {
		goto dW
	}
	bo = g2
dX:
	bp = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ah <= 0 {
		goto af
	}
	g3 = ah << 3
	if g3 == 0 {
		goto af
	}
	base.MemoryCopy(m, bo, bp, g3)
af:
	g4 = 0
	if base.B2i32(bp == g4)|base.B2i32(bp == 25542640) == g4 {
		goto dY
	}
	g5 = ah
dZ:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bn
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bo
	df = g5
	g6 = bo
d0:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = df + 1
	n6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < n6 {
		goto n
	}
	e3 = *(*int64)(unsafe.Add(a, uint32(d+104)))
	k8 = int64(uint64(e3) >> 32)
	dg = base.I32_wrap_i64(k8)
	if 65536 <= dg {
		goto d1
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dh = *(*int32)(unsafe.Add(a, uint32(A)+52))
	if dg < 256 {
		goto d2
	}
	m.StepsLeft = b - 1
	n7 = Fn8439(m, A, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(e3)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	n8 = *(*int32)(unsafe.Add(a, uint32(A)+52))
	g7 = dh ^ -1
	g8 = n8
d3:
	m.StepsLeft = b - 1
	n9 = Fn8438(m, A, g8+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if n9 != 0 {
		goto d4
	}
d5:
	ha = g6 + df<<3
	*(*int32)(unsafe.Add(a, uint32(ha)+4)) = 259
	*(*int32)(unsafe.Add(a, uint32(ha))) = g7
	m.StepsLeft = b - 1
	oe = Fn8440(m, A, base.I32_wrap_i64(e3), dg, l0)
	a = m.M
	b = m.StepsLeft
n:
	*(*int32)(unsafe.Add(a, uint32(d)+424)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+420)) = 8582363
	s1 = *(*int64)(unsafe.Add(a, uint32(d)+420))
	*(*int64)(unsafe.Add(a, uint32(d)+96)) = s1
	of = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < of {
		goto o
	}
	og = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < og {
		goto d6
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ai != oh {
		goto d7
	}
	if ai != 0 {
		goto d8
	}
	bq = 1024
d9:
	if 536870911 < uint32(bq) {
		goto ea
	}
	di = bq << 3
eb:
	if di == 0 {
		goto ec
	}
	m.StepsLeft = b - 1
	hb = Fn1061(m, di)
	a = m.M
	b = m.StepsLeft
	if hb == 0 {
		goto ed
	}
	br = hb
ee:
	bs = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ai <= 0 {
		goto ag
	}
	hc = ai << 3
	if hc == 0 {
		goto ag
	}
	base.MemoryCopy(m, br, bs, hc)
ag:
	hd = 0
	if base.B2i32(bs == hd)|base.B2i32(bs == 25542640) == hd {
		goto ef
	}
	he = ai
eg:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = br
	dj = he
	hf = br
eh:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dj + 1
	ok = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ok {
		goto o
	}
	e4 = *(*int64)(unsafe.Add(a, uint32(d+96)))
	k9 = int64(uint64(e4) >> 32)
	dk = base.I32_wrap_i64(k9)
	if 65536 <= dk {
		goto ei
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dl = *(*int32)(unsafe.Add(a, uint32(B)+52))
	if dk < 256 {
		goto ej
	}
	m.StepsLeft = b - 1
	ol = Fn8439(m, B, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(e4)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	om = *(*int32)(unsafe.Add(a, uint32(B)+52))
	hg = dl ^ -1
	hh = om
ek:
	m.StepsLeft = b - 1
	on = Fn8438(m, B, hh+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if on != 0 {
		goto el
	}
em:
	hj = hf + dj<<3
	*(*int32)(unsafe.Add(a, uint32(hj)+4)) = 260
	*(*int32)(unsafe.Add(a, uint32(hj))) = hg
	m.StepsLeft = b - 1
	os = Fn8440(m, B, base.I32_wrap_i64(e4), dk, l0)
	a = m.M
	b = m.StepsLeft
o:
	*(*int32)(unsafe.Add(a, uint32(d)+416)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+412)) = 8582350
	s2 = *(*int64)(unsafe.Add(a, uint32(d)+412))
	*(*int64)(unsafe.Add(a, uint32(d)+88)) = s2
	ot = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ot {
		goto p
	}
	ou = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < ou {
		goto en
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ov = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aj != ov {
		goto eo
	}
	if aj != 0 {
		goto ep
	}
	bt = 1024
eq:
	if 536870911 < uint32(bt) {
		goto er
	}
	dm = bt << 3
es:
	if dm == 0 {
		goto et
	}
	m.StepsLeft = b - 1
	hk = Fn1061(m, dm)
	a = m.M
	b = m.StepsLeft
	if hk == 0 {
		goto eu
	}
	bu = hk
ev:
	bv = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aj <= 0 {
		goto ah
	}
	hl = aj << 3
	if hl == 0 {
		goto ah
	}
	base.MemoryCopy(m, bu, bv, hl)
ah:
	hm = 0
	if base.B2i32(bv == hm)|base.B2i32(bv == 25542640) == hm {
		goto ew
	}
	hn = aj
ex:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bu
	dn = hn
	ho = bu
ey:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dn + 1
	oy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < oy {
		goto p
	}
	e5 = *(*int64)(unsafe.Add(a, uint32(d+88)))
	la = int64(uint64(e5) >> 32)
	do = base.I32_wrap_i64(la)
	if 65536 <= do {
		goto ez
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dp = *(*int32)(unsafe.Add(a, uint32(C)+52))
	if do < 256 {
		goto eA
	}
	m.StepsLeft = b - 1
	oz = Fn8439(m, C, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(e5)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	oA = *(*int32)(unsafe.Add(a, uint32(C)+52))
	hp = dp ^ -1
	hq = oA
eB:
	m.StepsLeft = b - 1
	oB = Fn8438(m, C, hq+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if oB != 0 {
		goto eC
	}
eD:
	hs = ho + dn<<3
	*(*int32)(unsafe.Add(a, uint32(hs)+4)) = 261
	*(*int32)(unsafe.Add(a, uint32(hs))) = hp
	m.StepsLeft = b - 1
	oG = Fn8440(m, C, base.I32_wrap_i64(e5), do, l0)
	a = m.M
	b = m.StepsLeft
p:
	*(*int32)(unsafe.Add(a, uint32(d)+408)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+404)) = 8582344
	s3 = *(*int64)(unsafe.Add(a, uint32(d)+404))
	*(*int64)(unsafe.Add(a, uint32(d)+80)) = s3
	oH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < oH {
		goto q
	}
	oI = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < oI {
		goto eE
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ak != oJ {
		goto eF
	}
	if ak != 0 {
		goto eG
	}
	bw = 1024
eH:
	if 536870911 < uint32(bw) {
		goto eI
	}
	dq = bw << 3
eJ:
	if dq == 0 {
		goto eK
	}
	m.StepsLeft = b - 1
	ht = Fn1061(m, dq)
	a = m.M
	b = m.StepsLeft
	if ht == 0 {
		goto eL
	}
	bx = ht
eM:
	by = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ak <= 0 {
		goto ai
	}
	hu = ak << 3
	if hu == 0 {
		goto ai
	}
	base.MemoryCopy(m, bx, by, hu)
ai:
	hv = 0
	if base.B2i32(by == hv)|base.B2i32(by == 25542640) == hv {
		goto eN
	}
	hw = ak
eO:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bw
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bx
	dr = hw
	hx = bx
eP:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dr + 1
	oM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < oM {
		goto q
	}
	e6 = *(*int64)(unsafe.Add(a, uint32(d+80)))
	lb = int64(uint64(e6) >> 32)
	ds = base.I32_wrap_i64(lb)
	if 65536 <= ds {
		goto eQ
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dt = *(*int32)(unsafe.Add(a, uint32(D)+52))
	if ds < 256 {
		goto eR
	}
	m.StepsLeft = b - 1
	oN = Fn8439(m, D, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(e6)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	oO = *(*int32)(unsafe.Add(a, uint32(D)+52))
	hy = dt ^ -1
	hz = oO
eS:
	m.StepsLeft = b - 1
	oP = Fn8438(m, D, hz+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if oP != 0 {
		goto eT
	}
eU:
	hB = hx + dr<<3
	*(*int32)(unsafe.Add(a, uint32(hB)+4)) = 262
	*(*int32)(unsafe.Add(a, uint32(hB))) = hy
	m.StepsLeft = b - 1
	oU = Fn8440(m, D, base.I32_wrap_i64(e6), ds, l0)
	a = m.M
	b = m.StepsLeft
q:
	*(*int32)(unsafe.Add(a, uint32(d)+400)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+396)) = 8582338
	s4 = *(*int64)(unsafe.Add(a, uint32(d)+396))
	*(*int64)(unsafe.Add(a, uint32(d)+72)) = s4
	oV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < oV {
		goto r
	}
	oW = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < oW {
		goto eV
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+20))
	oX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if al != oX {
		goto eW
	}
	if al != 0 {
		goto eX
	}
	bz = 1024
eY:
	if 536870911 < uint32(bz) {
		goto eZ
	}
	du = bz << 3
e0:
	if du == 0 {
		goto e1
	}
	m.StepsLeft = b - 1
	hC = Fn1061(m, du)
	a = m.M
	b = m.StepsLeft
	if hC == 0 {
		goto e2
	}
	bA = hC
e3:
	bB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if al <= 0 {
		goto aj
	}
	hD = al << 3
	if hD == 0 {
		goto aj
	}
	base.MemoryCopy(m, bA, bB, hD)
aj:
	hE = 0
	if base.B2i32(bB == hE)|base.B2i32(bB == 25542640) == hE {
		goto e4
	}
	hF = al
e5:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bz
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bA
	dv = hF
	hG = bA
e6:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dv + 1
	o0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < o0 {
		goto r
	}
	e7 = *(*int64)(unsafe.Add(a, uint32(d+72)))
	lc = int64(uint64(e7) >> 32)
	dw = base.I32_wrap_i64(lc)
	if 65536 <= dw {
		goto e7
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dx = *(*int32)(unsafe.Add(a, uint32(E)+52))
	if dw < 256 {
		goto e8
	}
	m.StepsLeft = b - 1
	o1 = Fn8439(m, E, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(e7)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	o2 = *(*int32)(unsafe.Add(a, uint32(E)+52))
	hH = dx ^ -1
	hI = o2
e9:
	m.StepsLeft = b - 1
	o3 = Fn8438(m, E, hI+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if o3 != 0 {
		goto fa
	}
fb:
	hK = hG + dv<<3
	*(*int32)(unsafe.Add(a, uint32(hK)+4)) = 263
	*(*int32)(unsafe.Add(a, uint32(hK))) = hH
	m.StepsLeft = b - 1
	o8 = Fn8440(m, E, base.I32_wrap_i64(e7), dw, l0)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(d)+392)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+388)) = 8582332
	s5 = *(*int64)(unsafe.Add(a, uint32(d)+388))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = s5
	o9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < o9 {
		goto s
	}
	pa = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < pa {
		goto fc
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if am != pb {
		goto fd
	}
	if am != 0 {
		goto fe
	}
	bC = 1024
ff:
	if 536870911 < uint32(bC) {
		goto fg
	}
	dy = bC << 3
fh:
	if dy == 0 {
		goto fi
	}
	m.StepsLeft = b - 1
	hL = Fn1061(m, dy)
	a = m.M
	b = m.StepsLeft
	if hL == 0 {
		goto fj
	}
	bD = hL
fk:
	bE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if am <= 0 {
		goto ak
	}
	hM = am << 3
	if hM == 0 {
		goto ak
	}
	base.MemoryCopy(m, bD, bE, hM)
ak:
	hN = 0
	if base.B2i32(bE == hN)|base.B2i32(bE == 25542640) == hN {
		goto fl
	}
	hO = am
fm:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bC
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bD
	dz = hO
	hP = bD
fn:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dz + 1
	pe = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < pe {
		goto s
	}
	e8 = *(*int64)(unsafe.Add(a, uint32(d - -64)))
	ld = int64(uint64(e8) >> 32)
	dA = base.I32_wrap_i64(ld)
	if 65536 <= dA {
		goto fo
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dB = *(*int32)(unsafe.Add(a, uint32(F)+52))
	if dA < 256 {
		goto fp
	}
	m.StepsLeft = b - 1
	pf = Fn8439(m, F, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(e8)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	pg = *(*int32)(unsafe.Add(a, uint32(F)+52))
	hQ = dB ^ -1
	hR = pg
fq:
	m.StepsLeft = b - 1
	ph = Fn8438(m, F, hR+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if ph != 0 {
		goto fr
	}
fs:
	hT = hP + dz<<3
	*(*int32)(unsafe.Add(a, uint32(hT)+4)) = 264
	*(*int32)(unsafe.Add(a, uint32(hT))) = hQ
	m.StepsLeft = b - 1
	pm = Fn8440(m, F, base.I32_wrap_i64(e8), dA, l0)
	a = m.M
	b = m.StepsLeft
s:
	*(*int32)(unsafe.Add(a, uint32(d)+384)) = 5
	*(*int32)(unsafe.Add(a, uint32(d)+380)) = 8582326
	s6 = *(*int64)(unsafe.Add(a, uint32(d)+380))
	*(*int64)(unsafe.Add(a, uint32(d)+56)) = s6
	pn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < pn {
		goto t
	}
	po = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < po {
		goto ft
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if an != pp {
		goto fu
	}
	if an != 0 {
		goto fv
	}
	bF = 1024
fw:
	if 536870911 < uint32(bF) {
		goto fx
	}
	dC = bF << 3
fy:
	if dC == 0 {
		goto fz
	}
	m.StepsLeft = b - 1
	hU = Fn1061(m, dC)
	a = m.M
	b = m.StepsLeft
	if hU == 0 {
		goto fA
	}
	bG = hU
fB:
	bH = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if an <= 0 {
		goto al
	}
	hV = an << 3
	if hV == 0 {
		goto al
	}
	base.MemoryCopy(m, bG, bH, hV)
al:
	hW = 0
	if base.B2i32(bH == hW)|base.B2i32(bH == 25542640) == hW {
		goto fC
	}
	hX = an
fD:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bF
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bG
	dD = hX
	hY = bG
fE:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dD + 1
	ps = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ps {
		goto t
	}
	e9 = *(*int64)(unsafe.Add(a, uint32(d+56)))
	le = int64(uint64(e9) >> 32)
	dE = base.I32_wrap_i64(le)
	if 65536 <= dE {
		goto fF
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dF = *(*int32)(unsafe.Add(a, uint32(G)+52))
	if dE < 256 {
		goto fG
	}
	m.StepsLeft = b - 1
	pt = Fn8439(m, G, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(e9)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	pu = *(*int32)(unsafe.Add(a, uint32(G)+52))
	hZ = dF ^ -1
	h0 = pu
fH:
	m.StepsLeft = b - 1
	pv = Fn8438(m, G, h0+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if pv != 0 {
		goto fI
	}
fJ:
	h2 = hY + dD<<3
	*(*int32)(unsafe.Add(a, uint32(h2)+4)) = 265
	*(*int32)(unsafe.Add(a, uint32(h2))) = hZ
	m.StepsLeft = b - 1
	pA = Fn8440(m, G, base.I32_wrap_i64(e9), dE, l0)
	a = m.M
	b = m.StepsLeft
t:
	*(*int32)(unsafe.Add(a, uint32(d)+376)) = 6
	*(*int32)(unsafe.Add(a, uint32(d)+372)) = 8582409
	s7 = *(*int64)(unsafe.Add(a, uint32(d)+372))
	*(*int64)(unsafe.Add(a, uint32(d)+48)) = s7
	pB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < pB {
		goto u
	}
	pC = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < pC {
		goto fK
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ao != pD {
		goto fL
	}
	if ao != 0 {
		goto fM
	}
	bI = 1024
fN:
	if 536870911 < uint32(bI) {
		goto fO
	}
	dG = bI << 3
fP:
	if dG == 0 {
		goto fQ
	}
	m.StepsLeft = b - 1
	h3 = Fn1061(m, dG)
	a = m.M
	b = m.StepsLeft
	if h3 == 0 {
		goto fR
	}
	bJ = h3
fS:
	bK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ao <= 0 {
		goto am
	}
	h4 = ao << 3
	if h4 == 0 {
		goto am
	}
	base.MemoryCopy(m, bJ, bK, h4)
am:
	h5 = 0
	if base.B2i32(bK == h5)|base.B2i32(bK == 25542640) == h5 {
		goto fT
	}
	h6 = ao
fU:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bI
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bJ
	dH = h6
	h7 = bJ
fV:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dH + 1
	pG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < pG {
		goto u
	}
	fa = *(*int64)(unsafe.Add(a, uint32(d+48)))
	lf = int64(uint64(fa) >> 32)
	dI = base.I32_wrap_i64(lf)
	if 65536 <= dI {
		goto fW
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dJ = *(*int32)(unsafe.Add(a, uint32(H)+52))
	if dI < 256 {
		goto fX
	}
	m.StepsLeft = b - 1
	pH = Fn8439(m, H, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(fa)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	pI = *(*int32)(unsafe.Add(a, uint32(H)+52))
	h8 = dJ ^ -1
	h9 = pI
fY:
	m.StepsLeft = b - 1
	pJ = Fn8438(m, H, h9+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if pJ != 0 {
		goto fZ
	}
f0:
	ib = h7 + dH<<3
	*(*int32)(unsafe.Add(a, uint32(ib)+4)) = 266
	*(*int32)(unsafe.Add(a, uint32(ib))) = h8
	m.StepsLeft = b - 1
	pO = Fn8440(m, H, base.I32_wrap_i64(fa), dI, l0)
	a = m.M
	b = m.StepsLeft
u:
	*(*int32)(unsafe.Add(a, uint32(d)+368)) = 6
	*(*int32)(unsafe.Add(a, uint32(d)+364)) = 8582402
	s8 = *(*int64)(unsafe.Add(a, uint32(d)+364))
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = s8
	pP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < pP {
		goto v
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < pQ {
		goto f1
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+20))
	pR = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ap != pR {
		goto f2
	}
	if ap != 0 {
		goto f3
	}
	bL = 1024
f4:
	if 536870911 < uint32(bL) {
		goto f5
	}
	dK = bL << 3
f6:
	if dK == 0 {
		goto f7
	}
	m.StepsLeft = b - 1
	ic = Fn1061(m, dK)
	a = m.M
	b = m.StepsLeft
	if ic == 0 {
		goto f8
	}
	bM = ic
f9:
	bN = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ap <= 0 {
		goto an
	}
	id = ap << 3
	if id == 0 {
		goto an
	}
	base.MemoryCopy(m, bM, bN, id)
an:
	ie = 0
	if base.B2i32(bN == ie)|base.B2i32(bN == 25542640) == ie {
		goto ga
	}
	ig = ap
gb:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bL
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bM
	dL = ig
	ih = bM
gc:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dL + 1
	pU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < pU {
		goto v
	}
	fb = *(*int64)(unsafe.Add(a, uint32(d+40)))
	lg = int64(uint64(fb) >> 32)
	dM = base.I32_wrap_i64(lg)
	if 65536 <= dM {
		goto gd
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dN = *(*int32)(unsafe.Add(a, uint32(I)+52))
	if dM < 256 {
		goto ge
	}
	m.StepsLeft = b - 1
	pV = Fn8439(m, I, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(fb)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	pW = *(*int32)(unsafe.Add(a, uint32(I)+52))
	ii = dN ^ -1
	ij = pW
gf:
	m.StepsLeft = b - 1
	pX = Fn8438(m, I, ij+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if pX != 0 {
		goto gg
	}
gh:
	il = ih + dL<<3
	*(*int32)(unsafe.Add(a, uint32(il)+4)) = 267
	*(*int32)(unsafe.Add(a, uint32(il))) = ii
	m.StepsLeft = b - 1
	p2 = Fn8440(m, I, base.I32_wrap_i64(fb), dM, l0)
	a = m.M
	b = m.StepsLeft
v:
	*(*int32)(unsafe.Add(a, uint32(d)+360)) = 6
	*(*int32)(unsafe.Add(a, uint32(d)+356)) = 8582395
	s9 = *(*int64)(unsafe.Add(a, uint32(d)+356))
	*(*int64)(unsafe.Add(a, uint32(d)+32)) = s9
	p3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < p3 {
		goto w
	}
	p4 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < p4 {
		goto gi
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+20))
	p5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if aq != p5 {
		goto gj
	}
	if aq != 0 {
		goto gk
	}
	bO = 1024
gl:
	if 536870911 < uint32(bO) {
		goto gm
	}
	dO = bO << 3
gn:
	if dO == 0 {
		goto gp
	}
	m.StepsLeft = b - 1
	im = Fn1061(m, dO)
	a = m.M
	b = m.StepsLeft
	if im == 0 {
		goto gq
	}
	bP = im
gr:
	bQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if aq <= 0 {
		goto ao
	}
	in = aq << 3
	if in == 0 {
		goto ao
	}
	base.MemoryCopy(m, bP, bQ, in)
ao:
	io = 0
	if base.B2i32(bQ == io)|base.B2i32(bQ == 25542640) == io {
		goto gs
	}
	ip = aq
gt:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bO
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bP
	dP = ip
	iq = bP
gu:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dP + 1
	p8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < p8 {
		goto w
	}
	fc = *(*int64)(unsafe.Add(a, uint32(d+32)))
	lh = int64(uint64(fc) >> 32)
	dQ = base.I32_wrap_i64(lh)
	if 65536 <= dQ {
		goto gv
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dR = *(*int32)(unsafe.Add(a, uint32(J)+52))
	if dQ < 256 {
		goto gw
	}
	m.StepsLeft = b - 1
	p9 = Fn8439(m, J, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(fc)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	qa = *(*int32)(unsafe.Add(a, uint32(J)+52))
	ir = dR ^ -1
	is = qa
gx:
	m.StepsLeft = b - 1
	qb = Fn8438(m, J, is+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if qb != 0 {
		goto gy
	}
gz:
	iu = iq + dP<<3
	*(*int32)(unsafe.Add(a, uint32(iu)+4)) = 268
	*(*int32)(unsafe.Add(a, uint32(iu))) = ir
	m.StepsLeft = b - 1
	qg = Fn8440(m, J, base.I32_wrap_i64(fc), dQ, l0)
	a = m.M
	b = m.StepsLeft
w:
	*(*int32)(unsafe.Add(a, uint32(d)+352)) = 6
	*(*int32)(unsafe.Add(a, uint32(d)+348)) = 8582382
	ta = *(*int64)(unsafe.Add(a, uint32(d)+348))
	*(*int64)(unsafe.Add(a, uint32(d)+24)) = ta
	qh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < qh {
		goto x
	}
	qi = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < qi {
		goto gA
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ar != qj {
		goto gB
	}
	if ar != 0 {
		goto gC
	}
	bR = 1024
gD:
	if 536870911 < uint32(bR) {
		goto gE
	}
	dS = bR << 3
gF:
	if dS == 0 {
		goto gG
	}
	m.StepsLeft = b - 1
	iv = Fn1061(m, dS)
	a = m.M
	b = m.StepsLeft
	if iv == 0 {
		goto gH
	}
	bS = iv
gI:
	bT = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if ar <= 0 {
		goto ap
	}
	iw = ar << 3
	if iw == 0 {
		goto ap
	}
	base.MemoryCopy(m, bS, bT, iw)
ap:
	ix = 0
	if base.B2i32(bT == ix)|base.B2i32(bT == 25542640) == ix {
		goto gJ
	}
	iy = ar
gK:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bR
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bS
	dT = iy
	iz = bS
gL:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dT + 1
	qm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < qm {
		goto x
	}
	fd = *(*int64)(unsafe.Add(a, uint32(d+24)))
	li = int64(uint64(fd) >> 32)
	dU = base.I32_wrap_i64(li)
	if 65536 <= dU {
		goto gM
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dV = *(*int32)(unsafe.Add(a, uint32(K)+52))
	if dU < 256 {
		goto gN
	}
	m.StepsLeft = b - 1
	qn = Fn8439(m, K, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(fd)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	qo = *(*int32)(unsafe.Add(a, uint32(K)+52))
	iA = dV ^ -1
	iB = qo
gO:
	m.StepsLeft = b - 1
	qp = Fn8438(m, K, iB+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if qp != 0 {
		goto gP
	}
gQ:
	iD = iz + dT<<3
	*(*int32)(unsafe.Add(a, uint32(iD)+4)) = 269
	*(*int32)(unsafe.Add(a, uint32(iD))) = iA
	m.StepsLeft = b - 1
	qu = Fn8440(m, K, base.I32_wrap_i64(fd), dU, l0)
	a = m.M
	b = m.StepsLeft
x:
	*(*int32)(unsafe.Add(a, uint32(d)+344)) = 6
	*(*int32)(unsafe.Add(a, uint32(d)+340)) = 8582369
	tb = *(*int64)(unsafe.Add(a, uint32(d)+340))
	*(*int64)(unsafe.Add(a, uint32(d)+16)) = tb
	qv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < qv {
		goto y
	}
	qw = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < qw {
		goto gR
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if as != qx {
		goto gS
	}
	if as != 0 {
		goto gT
	}
	bU = 1024
gU:
	if 536870911 < uint32(bU) {
		goto gV
	}
	dW = bU << 3
gW:
	if dW == 0 {
		goto gX
	}
	m.StepsLeft = b - 1
	iE = Fn1061(m, dW)
	a = m.M
	b = m.StepsLeft
	if iE == 0 {
		goto gY
	}
	bV = iE
gZ:
	bW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if as <= 0 {
		goto aq
	}
	iF = as << 3
	if iF == 0 {
		goto aq
	}
	base.MemoryCopy(m, bV, bW, iF)
aq:
	iG = 0
	if base.B2i32(bW == iG)|base.B2i32(bW == 25542640) == iG {
		goto g0
	}
	iH = as
g1:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bU
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bV
	dX = iH
	iI = bV
g2:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = dX + 1
	qA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < qA {
		goto y
	}
	fe = *(*int64)(unsafe.Add(a, uint32(d+16)))
	lj = int64(uint64(fe) >> 32)
	dY = base.I32_wrap_i64(lj)
	if 65536 <= dY {
		goto g3
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+8))
	dZ = *(*int32)(unsafe.Add(a, uint32(L)+52))
	if dY < 256 {
		goto g4
	}
	m.StepsLeft = b - 1
	qB = Fn8439(m, L, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(fe)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	qC = *(*int32)(unsafe.Add(a, uint32(L)+52))
	iJ = dZ ^ -1
	iK = qC
g5:
	m.StepsLeft = b - 1
	qD = Fn8438(m, L, iK+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if qD != 0 {
		goto g6
	}
g7:
	iM = iI + dX<<3
	*(*int32)(unsafe.Add(a, uint32(iM)+4)) = 270
	*(*int32)(unsafe.Add(a, uint32(iM))) = iJ
	m.StepsLeft = b - 1
	qI = Fn8440(m, L, base.I32_wrap_i64(fe), dY, l0)
	a = m.M
	b = m.StepsLeft
y:
	*(*int32)(unsafe.Add(a, uint32(d)+336)) = 6
	*(*int32)(unsafe.Add(a, uint32(d)+332)) = 8582356
	tc = *(*int64)(unsafe.Add(a, uint32(d)+332))
	*(*int64)(unsafe.Add(a, uint32(d)+8)) = tc
	qJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < qJ {
		goto z
	}
	qK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < qK {
		goto g8
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+20))
	qL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if at != qL {
		goto g9
	}
	if at != 0 {
		goto ha
	}
	bX = 1024
hb:
	if 536870911 < uint32(bX) {
		goto hc
	}
	d0 = bX << 3
hd:
	if d0 == 0 {
		goto he
	}
	m.StepsLeft = b - 1
	iN = Fn1061(m, d0)
	a = m.M
	b = m.StepsLeft
	if iN == 0 {
		goto hf
	}
	bY = iN
hg:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if at <= 0 {
		goto ar
	}
	iO = at << 3
	if iO == 0 {
		goto ar
	}
	base.MemoryCopy(m, bY, bZ, iO)
ar:
	iP = 0
	if base.B2i32(bZ == iP)|base.B2i32(bZ == 25542640) == iP {
		goto hh
	}
	iQ = at
hi:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = bY
	d1 = iQ
	iR = bY
hj:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = d1 + 1
	qO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < qO {
		goto z
	}
	ff = *(*int64)(unsafe.Add(a, uint32(d+8)))
	lk = int64(uint64(ff) >> 32)
	d2 = base.I32_wrap_i64(lk)
	if 65536 <= d2 {
		goto hk
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+8))
	d3 = *(*int32)(unsafe.Add(a, uint32(N)+52))
	if d2 < 256 {
		goto hl
	}
	m.StepsLeft = b - 1
	qP = Fn8439(m, N, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(ff)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	qQ = *(*int32)(unsafe.Add(a, uint32(N)+52))
	iS = d3 ^ -1
	iT = qQ
hm:
	m.StepsLeft = b - 1
	qR = Fn8438(m, N, iT+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if qR != 0 {
		goto hn
	}
ho:
	iV = iR + d1<<3
	*(*int32)(unsafe.Add(a, uint32(iV)+4)) = 271
	*(*int32)(unsafe.Add(a, uint32(iV))) = iS
	m.StepsLeft = b - 1
	qW = Fn8440(m, N, base.I32_wrap_i64(ff), d2, l0)
	a = m.M
	b = m.StepsLeft
z:
	qX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < qX {
		aw = d
		aG = e
		aH = h
		goto I
	}
	iW = 8433783
	U = 0
	qY = m.G0
	O = qY - 16
	m.G0 = O
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = iW
	if l0 == U {
		g = U
		goto d
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < qZ {
		g = U
		goto d
	}
	if e == 0 {
		goto hp
	}
	d4 = *(*int32)(unsafe.Add(a, uint32(e)+88))
	if base.B2i32(d4&-268435456 != 536870912)&base.B2i32(d4&-536870912 != 1073741824) == 0 {
		goto hq
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 17
	g = U
d:
	m.G0 = O + 16
	rc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < rc {
		goto A
	}
	i0 = *(*int32)(unsafe.Add(a, uint32(g)+108))
	aA = i0 << 2
	if aA == 0 {
		goto hr
	}
	i1 = 1
	ll = base.I64_extend_i32_u(i1) * base.I64_extend_i32_u(aA)
	i2 = base.I32_wrap_i64(ll)
	if uint32(i1|aA) < 65536 {
		b1 = i2
		goto hs
	}
	if base.I32_wrap_i64(int64(uint64(ll)>>32)) != 0 {
		goto ht
	}
	i3 = i2
hu:
	b1 = i3
hs:
	m.StepsLeft = b - 1
	aB = Fn1061(m, b1)
	a = m.M
	b = m.StepsLeft
	if aB == 0 {
		goto as
	}
	rd = int32(*(*uint8)(unsafe.Add(a, uint32(aB-4))))
	i4 = 0
	if base.B2i32(rd&3 == i4)|base.B2i32(b1 == i4) != 0 {
		goto as
	}
	base.MemoryFill(m, aB, int32(0), b1)
as:
	*(*int32)(unsafe.Add(a, _consts[70])) = aB
	if aB == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	d5 = Fn1061(m, aA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[71])) = d5
	if d5 == 0 {
		goto at
	}
	d6 = d5
	i5 = aB
hv:
	if aA != 0 {
		goto hw
	}
hx:
	i6 = 0
	*(*int32)(unsafe.Add(a, uint32(d)+328)) = i6
	*(*int32)(unsafe.Add(a, uint32(d)+324)) = az
	*(*int32)(unsafe.Add(a, uint32(d)+320)) = fN
	*(*int32)(unsafe.Add(a, uint32(d)+316)) = 512
	*(*int32)(unsafe.Add(a, uint32(d)+312)) = c
	*(*int32)(unsafe.Add(a, uint32(d)+308)) = i0
	*(*int32)(unsafe.Add(a, uint32(d)+304)) = d6
	*(*int32)(unsafe.Add(a, uint32(d)+300)) = i5
	*(*int32)(unsafe.Add(a, uint32(d)+296)) = 25883252
	re = 8433783
	rf = m.G0
	k = rf - 144
	m.G0 = k
	rg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if i6 < rg {
		goto J
	}
	i7 = k + 32
	base.MemoryFill(m, i7, int32(0), int32(112))
	rh = int32(*(*uint8)(unsafe.Add(a, _consts[72])))
	if rh != 0 {
		goto hy
	}
	i8 = e
hz:
	*(*int32)(unsafe.Add(a, uint32(k)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(k)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, i8, k+12, d+296, l0)
	a = m.M
	b = m.StepsLeft
hA:
	i9 = *(*int32)(unsafe.Add(a, uint32(k)+36))
	if i9 != 0 {
		goto hB
	}
hC:
	d7 = *(*int32)(unsafe.Add(a, uint32(k)+40))
	jb = 0
	if base.B2i32(d7 == jb)|base.B2i32(d7 == 25542640) == jb {
		goto hD
	}
hE:
	b3 = *(*int32)(unsafe.Add(a, uint32(k)+48))
	jc = 0
	if base.B2i32(b3 == 25542640)|base.B2i32(b3 == jc)|base.B2i32(b3 == k+52) == jc {
		goto hF
	}
hG:
	rl = *(*int32)(unsafe.Add(a, uint32(k)+128))
	if rl != 19700503 {
		goto J
	}
	rm = *(*int32)(unsafe.Add(a, uint32(k)+132))
	if rm != 19641227 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, k+32)
	a = m.M
	b = m.StepsLeft
J:
	m.G0 = k + 144
	d8 = 0
	m.StepsLeft = b - 1
	l = Fn8848(m, d8, 8572580, 8535962, d8, l0)
	a = m.M
	b = m.StepsLeft
	rn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if d8 < rn {
		goto K
	}
	aI = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+260)) = uint8(aI)
	jd = 8
	*(*int32)(unsafe.Add(a, uint32(d)+256)) = jd
	*(*int32)(unsafe.Add(a, uint32(d)+248)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+252)) = d + 264
	*(*uint8)(unsafe.Add(a, uint32(d)+212)) = uint8(aI)
	*(*int32)(unsafe.Add(a, uint32(d)+208)) = jd
	*(*int32)(unsafe.Add(a, uint32(d)+204)) = d + 216
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = aI
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = 25883340
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = d + 200
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = d + 248
	ro = 8422027
	rp = m.G0
	i = rp - 144
	m.G0 = i
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = d + 188
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 25839704
	rq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aI < rq {
		goto L
	}
	je = i + 32
	base.MemoryFill(m, je, int32(0), int32(112))
	rr = int32(*(*uint8)(unsafe.Add(a, _consts[73])))
	if rr != 0 {
		goto hH
	}
	jf = l
hI:
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = -1
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = 25856216
	m.StepsLeft = b - 1
	Fn8853(m, jf, i+12, i+4, l0)
	a = m.M
	b = m.StepsLeft
hJ:
	jg = *(*int32)(unsafe.Add(a, uint32(i)+36))
	if jg != 0 {
		goto hK
	}
hL:
	d9 = *(*int32)(unsafe.Add(a, uint32(i)+40))
	ji = 0
	if base.B2i32(d9 == ji)|base.B2i32(d9 == 25542640) == ji {
		goto hM
	}
hN:
	b5 = *(*int32)(unsafe.Add(a, uint32(i)+48))
	jj = 0
	if base.B2i32(b5 == 25542640)|base.B2i32(b5 == jj)|base.B2i32(b5 == i+52) == jj {
		goto hO
	}
hP:
	rv = *(*int32)(unsafe.Add(a, uint32(i)+128))
	if rv != 19700503 {
		goto L
	}
	rw = *(*int32)(unsafe.Add(a, uint32(i)+132))
	if rw != 19641227 {
		goto L
	}
	m.StepsLeft = b - 1
	Fn1062(m, i+32)
	a = m.M
	b = m.StepsLeft
L:
	m.G0 = i + 144
	rx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < rx {
		goto e
	}
	ry = *(*int32)(unsafe.Add(a, uint32(d)+248))
	if 0 < ry {
		goto hQ
	}
hR:
	ju = 25542640
	V = *(*int32)(unsafe.Add(a, uint32(d)+200))
	if V <= 0 {
		aJ = ju
		goto au
	}
	jv = V & 3
	jw = *(*int32)(unsafe.Add(a, uint32(d)+204))
	jx = 0
	if 4 <= uint32(V) {
		goto hS
	}
	jA = jx
	jB = o
hT:
	ej = jw + jB<<2
	jC = jA
	jD = jv
hU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	r0 = *(*int32)(unsafe.Add(a, uint32(ej)))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)+52))
	jE = 1
	jF = jC + r1 + jE
	jG = jD - jE
	if jG != 0 {
		ej = ej + 4
		jC = jF
		jD = jG
		goto hU
	}
	ek = jF
hV:
	if ek == 0 {
		aJ = 25542640
		goto au
	}
	m.StepsLeft = b - 1
	r2 = Fn1061(m, ek)
	a = m.M
	b = m.StepsLeft
	aJ = r2
au:
	*(*int32)(unsafe.Add(a, _consts[74])) = aJ
	jH = V << 2
	if jH != 0 {
		goto hW
	}
	ca = ju
hX:
	*(*int32)(unsafe.Add(a, _consts[75])) = ca
	if ca != 0 {
		goto hY
	}
	jI = 0
hZ:
	if jI == 0 {
		goto h0
	}
	*(*int32)(unsafe.Add(a, _consts[76])) = V
	if 0 < V {
		goto h1
	}
h2:
	r9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < r9 {
		goto b
	}
	sa = *(*int32)(unsafe.Add(a, uint32(c)+24))
	j6 = 0
	j7 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if j6 < j7 {
		goto h3
	}
	j8 = j6
h4:
	if j8 != 0 {
		goto b
	}
	if j7 != 0 {
		goto h5
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if j9 == 0 {
		goto h6
	}
	sc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	sd = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ka = 0
	m.StepsLeft = b - 1
	Fn8607(m, sc, j9, 8, 5502, sd, ka, l0)
	a = m.M
	b = m.StepsLeft
	se = *(*int32)(unsafe.Add(a, uint32(l0)))
	if ka < se {
		goto b
	}
	eu = *(*int32)(unsafe.Add(a, uint32(c)+8))
	W = *(*int32)(unsafe.Add(a, uint32(eu)))
	kb = *(*int32)(unsafe.Add(a, uint32(c)+12))
	aE = *(*int32)(unsafe.Add(a, uint32(kb)))
	if 0 <= aE {
		goto h7
	}
	sg = int32(*(*uint8)(unsafe.Add(a, uint32(W-aE))))
	sh = int32(*(*uint8)(unsafe.Add(a, uint32(W+(aE^-1)))))
	kc = 1 - aE
	kd = sg | sh<<8
h8:
	ke = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if ke < 2 {
		eA = eu
		goto av
	}
	ev = kc + W
	cg = kd
	ew = kb + 8
	kf = ke - 1
h9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aF = *(*int32)(unsafe.Add(a, uint32(ew)))
	if 0 <= aF {
		goto ia
	}
	sj = int32(*(*uint8)(unsafe.Add(a, uint32(W-aF))))
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(W+(aF^-1)))))
	kg = 1 - aF
	ex = sj | sk<<8
ib:
	ey = W + kg
	if cg != ex {
		goto aw
	}
	if cg == 0 {
		goto ax
	}
	ez = cg - 1
	sl = int32(*(*uint8)(unsafe.Add(a, uint32(ev+ez))))
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(ey+ez))))
	if sl != sm {
		goto aw
	}
	m.StepsLeft = b - 1
	sn = Fn1011(m, ev, ey, ez)
	a = m.M
	b = m.StepsLeft
	if sn == 0 {
		goto ax
	}
aw:
	kh = kf - 1
	if kh != 0 {
		ev = ey
		cg = ex
		ew = ew + 8
		kf = kh
		goto h9
	}
	eA = eu
av:
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = 0
	ki = 1024
	kj = *(*int32)(unsafe.Add(a, uint32(eA)+52))
	if kj <= ki {
		goto ic
	}
	ch = kj
id:
	so = *(*int32)(unsafe.Add(a, uint32(c)+28))
	if so < ch {
		goto ie
	}
ig:
	sp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	m.StepsLeft = b - 1
	Fn9609(m, c, sp)
	a = m.M
	b = m.StepsLeft
	sq = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if sq != 0 {
		goto b
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
b:
	sr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < sr {
		goto e
	}
	ss = *(*int32)(unsafe.Add(a, uint32(c)+28))
	st = *(*int32)(unsafe.Add(a, uint32(c)+24))
	aK = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if aK == 0 {
		goto ih
	}
	m.StepsLeft = b - 1
	eB = Fn1061(m, aK)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[77])) = eB
	if eB != 0 {
		kn = eB
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
e:
	aL = d + 200
	eC = 0
	ko = *(*int32)(unsafe.Add(a, uint32(aL)))
	if eC < ko {
		goto ii
	}
ij:
	sx = int32(*(*uint8)(unsafe.Add(a, uint32(aL)+12)))
	if sx == 0 {
		goto az
	}
	kt = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	if kt == 25542640 {
		goto az
	}
	m.StepsLeft = b - 1
	Fn1062(m, kt)
	a = m.M
	b = m.StepsLeft
az:
	aN = d + 248
	eF = 0
	ku = *(*int32)(unsafe.Add(a, uint32(aN)))
	if eF < ku {
		goto ik
	}
il:
	sB = int32(*(*uint8)(unsafe.Add(a, uint32(aN)+12)))
	if sB == 0 {
		goto K
	}
	kz = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	if kz == 25542640 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, kz)
	a = m.M
	b = m.StepsLeft
K:
	if l == 0 {
		goto A
	}
	if l == 0 {
		goto A
	}
	kA = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if kA != 0 {
		goto im
	}
in:
	eI = *(*int32)(unsafe.Add(a, uint32(l)+8))
	kC = 0
	if base.B2i32(eI == kC)|base.B2i32(eI == 25542640) == kC {
		goto io
	}
ip:
	cj = *(*int32)(unsafe.Add(a, uint32(l)+16))
	kD = 0
	if base.B2i32(cj == 25542640)|base.B2i32(cj == kD)|base.B2i32(cj == l+20) == kD {
		goto iq
	}
ir:
	kE = 0
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = kE
	*(*int32)(unsafe.Add(a, uint32(l)+16)) = kE
	sD = *(*int32)(unsafe.Add(a, uint32(l)+96))
	if base.B2i32(l == 25542640)|base.B2i32(sD != 19700503) != 0 {
		goto A
	}
	sE = *(*int32)(unsafe.Add(a, uint32(l)+100))
	if sE != 19641227 {
		goto A
	}
	m.StepsLeft = b - 1
	Fn1062(m, l)
	a = m.M
	b = m.StepsLeft
A:
	if g == 0 {
		aw = d
		aG = e
		aH = h
		goto I
	}
is:
	if g == 0 {
		goto M
	}
	kF = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if kF != 0 {
		goto it
	}
iu:
	eJ = *(*int32)(unsafe.Add(a, uint32(g)+8))
	kH = 0
	if base.B2i32(eJ == kH)|base.B2i32(eJ == 25542640) == kH {
		goto iv
	}
iw:
	cl = *(*int32)(unsafe.Add(a, uint32(g)+16))
	kI = 0
	if base.B2i32(cl == 25542640)|base.B2i32(cl == kI)|base.B2i32(cl == g+20) == kI {
		goto ix
	}
iy:
	kJ = 0
	*(*int32)(unsafe.Add(a, uint32(g)+84)) = kJ
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = kJ
	sG = *(*int32)(unsafe.Add(a, uint32(g)+96))
	if base.B2i32(g == 25542640)|base.B2i32(sG != 19700503) != 0 {
		goto M
	}
	sH = *(*int32)(unsafe.Add(a, uint32(g)+100))
	if sH != 19641227 {
		goto M
	}
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
M:
	aw = d
	aG = e
	aH = h
I:
	*(*int32)(unsafe.Add(a, uint32(c))) = 25883420
	aP = *(*int32)(unsafe.Add(a, uint32(aw)+508))
	if aP == 0 {
		R = aw
		aQ = aG
		aR = aH
		goto D
	}
	sI = int32(*(*uint8)(unsafe.Add(a, uint32(aP)+8)))
	if sI == 0 {
		goto aA
	}
	kK = *(*int32)(unsafe.Add(a, uint32(aP)))
	if kK == 25542640 {
		goto aA
	}
	m.StepsLeft = b - 1
	Fn1062(m, kK)
	a = m.M
	b = m.StepsLeft
aA:
	if aP == 25542640 {
		R = aw
		aQ = aG
		aR = aH
		goto D
	}
	m.StepsLeft = b - 1
	Fn1062(m, aP)
	a = m.M
	b = m.StepsLeft
	R = aw
	aQ = aG
	aR = aH
D:
	eK = *(*int32)(unsafe.Add(a, uint32(R)+512))
	kL = 0
	if base.B2i32(eK == kL)|base.B2i32(eK == 25542640) == kL {
		goto iz
	}
iA:
	kM = *(*int32)(unsafe.Add(a, uint32(R)+524))
	if kM != 25542640 {
		goto iB
	}
iC:
	*(*int32)(unsafe.Add(a, uint32(R)+500)) = 25883640
	sJ = *(*int32)(unsafe.Add(a, uint32(R)+504))
	m.StepsLeft = b - 1
	Fn8591(m, sJ)
	a = m.M
	b = m.StepsLeft
	S = R
	eL = aQ
	eM = aR
	goto T
bo:
	fL = 25542640
	*(*int32)(unsafe.Add(a, _consts[67])) = fL
	fM = fL
	goto U
bx:
	base.MemoryCopy(m, fM, fN, az)
	goto by
bz:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, uint32(d)+508)) = 0
	*(*int32)(unsafe.Add(a, uint32(d)+500)) = 25883420
	R = d
	aQ = e
	aR = h
	goto D
bB:
	m.StepsLeft = b - 1
	ma = Fn1018(m, cH)
	a = m.M
	b = m.StepsLeft
	fP = ma
	goto bC
bK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto f
bD:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto f
bE:
	mf = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cJ = Z
	fU = mf
	goto bO
bF:
	aZ = Z << 2
	goto bG
bH:
	cI = -1
	goto bI
bJ:
	a0 = 25542640
	goto bL
bM:
	m.StepsLeft = b - 1
	Fn1062(m, a1)
	a = m.M
	b = m.StepsLeft
	mg = *(*int32)(unsafe.Add(a, uint32(c)+20))
	fT = mg
	goto bN
bP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto f
bQ:
	fV = cL
	fW = cL
	goto bR
bS:
	fX = *(*int32)(unsafe.Add(a, uint32(s)+52))
	*(*int32)(unsafe.Add(a, uint32(s)+52)) = fX + 1
	ml = *(*int32)(unsafe.Add(a, uint32(s)))
	*(*uint8)(unsafe.Add(a, uint32(fX+ml))) = uint8(k0)
	mm = *(*int32)(unsafe.Add(a, uint32(s)))
	mn = *(*int32)(unsafe.Add(a, uint32(s)+52))
	mo = 0
	*(*uint8)(unsafe.Add(a, uint32(mm+mn))) = uint8(mo)
	goto bT
b1:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto g
bU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto g
bV:
	mu = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cN = aa
	f4 = mu
	goto b5
bW:
	a2 = aa << 2
	goto bX
bY:
	cM = -1
	goto bZ
b0:
	a3 = 25542640
	goto b2
b3:
	m.StepsLeft = b - 1
	Fn1062(m, a4)
	a = m.M
	b = m.StepsLeft
	mv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	f3 = mv
	goto b4
b6:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto g
b7:
	f5 = cP
	f6 = cP
	goto b8
b9:
	f7 = *(*int32)(unsafe.Add(a, uint32(t)+52))
	*(*int32)(unsafe.Add(a, uint32(t)+52)) = f7 + 1
	mA = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*uint8)(unsafe.Add(a, uint32(f7+mA))) = uint8(k1)
	mB = *(*int32)(unsafe.Add(a, uint32(t)))
	mC = *(*int32)(unsafe.Add(a, uint32(t)+52))
	mD = 0
	*(*uint8)(unsafe.Add(a, uint32(mB+mC))) = uint8(mD)
	goto ca
ci:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto h
cb:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto h
cc:
	mI = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cR = ab
	gd = mI
	goto cm
cd:
	a5 = ab << 2
	goto ce
cf:
	cQ = -1
	goto cg
ch:
	a6 = 25542640
	goto cj
ck:
	m.StepsLeft = b - 1
	Fn1062(m, a7)
	a = m.M
	b = m.StepsLeft
	mJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gc = mJ
	goto cl
cn:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto h
co:
	ge = cT
	gf = cT
	goto cp
cq:
	gg = *(*int32)(unsafe.Add(a, uint32(u)+52))
	*(*int32)(unsafe.Add(a, uint32(u)+52)) = gg + 1
	mO = *(*int32)(unsafe.Add(a, uint32(u)))
	*(*uint8)(unsafe.Add(a, uint32(gg+mO))) = uint8(k2)
	mP = *(*int32)(unsafe.Add(a, uint32(u)))
	mQ = *(*int32)(unsafe.Add(a, uint32(u)+52))
	mR = 0
	*(*uint8)(unsafe.Add(a, uint32(mP+mQ))) = uint8(mR)
	goto cr
cz:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto i
cs:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto i
ct:
	mW = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cV = ac
	gm = mW
	goto cD
cu:
	a8 = ac << 2
	goto cv
cw:
	cU = -1
	goto cx
cy:
	a9 = 25542640
	goto cA
cB:
	m.StepsLeft = b - 1
	Fn1062(m, ba)
	a = m.M
	b = m.StepsLeft
	mX = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gl = mX
	goto cC
cE:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto i
cF:
	gn = cX
	gp = cX
	goto cG
cH:
	gq = *(*int32)(unsafe.Add(a, uint32(v)+52))
	*(*int32)(unsafe.Add(a, uint32(v)+52)) = gq + 1
	m2 = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*uint8)(unsafe.Add(a, uint32(gq+m2))) = uint8(k3)
	m3 = *(*int32)(unsafe.Add(a, uint32(v)))
	m4 = *(*int32)(unsafe.Add(a, uint32(v)+52))
	m5 = 0
	*(*uint8)(unsafe.Add(a, uint32(m3+m4))) = uint8(m5)
	goto cI
cQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto j
cJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto j
cK:
	na = *(*int32)(unsafe.Add(a, uint32(c)+12))
	cZ = ad
	gw = na
	goto cU
cL:
	bb = ad << 2
	goto cM
cN:
	cY = -1
	goto cO
cP:
	bc = 25542640
	goto cR
cS:
	m.StepsLeft = b - 1
	Fn1062(m, bd)
	a = m.M
	b = m.StepsLeft
	nb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gv = nb
	goto cT
cV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto j
cW:
	gx = c1
	gy = c1
	goto cX
cY:
	gz = *(*int32)(unsafe.Add(a, uint32(w)+52))
	*(*int32)(unsafe.Add(a, uint32(w)+52)) = gz + 1
	ng = *(*int32)(unsafe.Add(a, uint32(w)))
	*(*uint8)(unsafe.Add(a, uint32(gz+ng))) = uint8(k4)
	nh = *(*int32)(unsafe.Add(a, uint32(w)))
	ni = *(*int32)(unsafe.Add(a, uint32(w)+52))
	nj = 0
	*(*uint8)(unsafe.Add(a, uint32(nh+ni))) = uint8(nj)
	goto cZ
c7:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto k
c0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto k
c1:
	no = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c3 = ae
	gF = no
	goto db
c2:
	be = ae << 2
	goto c3
c4:
	c2 = -1
	goto c5
c6:
	bf = 25542640
	goto c8
c9:
	m.StepsLeft = b - 1
	Fn1062(m, bg)
	a = m.M
	b = m.StepsLeft
	np = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gE = np
	goto da
dc:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto k
dd:
	gG = c5
	gH = c5
	goto de
df:
	gI = *(*int32)(unsafe.Add(a, uint32(x)+52))
	*(*int32)(unsafe.Add(a, uint32(x)+52)) = gI + 1
	nu = *(*int32)(unsafe.Add(a, uint32(x)))
	*(*uint8)(unsafe.Add(a, uint32(gI+nu))) = uint8(k5)
	nv = *(*int32)(unsafe.Add(a, uint32(x)))
	nw = *(*int32)(unsafe.Add(a, uint32(x)+52))
	nx = 0
	*(*uint8)(unsafe.Add(a, uint32(nv+nw))) = uint8(nx)
	goto dg
do:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto l
dh:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto l
di:
	nC = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c7 = af
	gO = nC
	goto ds
dj:
	bh = af << 2
	goto dk
dl:
	c6 = -1
	goto dm
dn:
	bi = 25542640
	goto dp
dq:
	m.StepsLeft = b - 1
	Fn1062(m, bj)
	a = m.M
	b = m.StepsLeft
	nD = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gN = nD
	goto dr
dt:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto l
du:
	gP = c9
	gQ = c9
	goto dv
dw:
	gR = *(*int32)(unsafe.Add(a, uint32(y)+52))
	*(*int32)(unsafe.Add(a, uint32(y)+52)) = gR + 1
	nI = *(*int32)(unsafe.Add(a, uint32(y)))
	*(*uint8)(unsafe.Add(a, uint32(gR+nI))) = uint8(k6)
	nJ = *(*int32)(unsafe.Add(a, uint32(y)))
	nK = *(*int32)(unsafe.Add(a, uint32(y)+52))
	nL = 0
	*(*uint8)(unsafe.Add(a, uint32(nJ+nK))) = uint8(nL)
	goto dx
dF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto m
dy:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto m
dz:
	nQ = *(*int32)(unsafe.Add(a, uint32(c)+12))
	db = ag
	gX = nQ
	goto dJ
dA:
	bk = ag << 2
	goto dB
dC:
	da = -1
	goto dD
dE:
	bl = 25542640
	goto dG
dH:
	m.StepsLeft = b - 1
	Fn1062(m, bm)
	a = m.M
	b = m.StepsLeft
	nR = *(*int32)(unsafe.Add(a, uint32(c)+20))
	gW = nR
	goto dI
dK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto m
dL:
	gY = dd
	gZ = dd
	goto dM
dN:
	g0 = *(*int32)(unsafe.Add(a, uint32(z)+52))
	*(*int32)(unsafe.Add(a, uint32(z)+52)) = g0 + 1
	nW = *(*int32)(unsafe.Add(a, uint32(z)))
	*(*uint8)(unsafe.Add(a, uint32(g0+nW))) = uint8(k7)
	nX = *(*int32)(unsafe.Add(a, uint32(z)))
	nY = *(*int32)(unsafe.Add(a, uint32(z)+52))
	nZ = 0
	*(*uint8)(unsafe.Add(a, uint32(nX+nY))) = uint8(nZ)
	goto dO
dW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto n
dP:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto n
dQ:
	n4 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	df = ah
	g6 = n4
	goto d0
dR:
	bn = ah << 2
	goto dS
dT:
	de = -1
	goto dU
dV:
	bo = 25542640
	goto dX
dY:
	m.StepsLeft = b - 1
	Fn1062(m, bp)
	a = m.M
	b = m.StepsLeft
	n5 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	g5 = n5
	goto dZ
d1:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto n
d2:
	g7 = dh
	g8 = dh
	goto d3
d4:
	g9 = *(*int32)(unsafe.Add(a, uint32(A)+52))
	*(*int32)(unsafe.Add(a, uint32(A)+52)) = g9 + 1
	oa = *(*int32)(unsafe.Add(a, uint32(A)))
	*(*uint8)(unsafe.Add(a, uint32(g9+oa))) = uint8(k8)
	ob = *(*int32)(unsafe.Add(a, uint32(A)))
	oc = *(*int32)(unsafe.Add(a, uint32(A)+52))
	od = 0
	*(*uint8)(unsafe.Add(a, uint32(ob+oc))) = uint8(od)
	goto d5
ed:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto o
d6:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto o
d7:
	oi = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dj = ai
	hf = oi
	goto eh
d8:
	bq = ai << 2
	goto d9
ea:
	di = -1
	goto eb
ec:
	br = 25542640
	goto ee
ef:
	m.StepsLeft = b - 1
	Fn1062(m, bs)
	a = m.M
	b = m.StepsLeft
	oj = *(*int32)(unsafe.Add(a, uint32(c)+20))
	he = oj
	goto eg
ei:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto o
ej:
	hg = dl
	hh = dl
	goto ek
el:
	hi = *(*int32)(unsafe.Add(a, uint32(B)+52))
	*(*int32)(unsafe.Add(a, uint32(B)+52)) = hi + 1
	oo = *(*int32)(unsafe.Add(a, uint32(B)))
	*(*uint8)(unsafe.Add(a, uint32(hi+oo))) = uint8(k9)
	op = *(*int32)(unsafe.Add(a, uint32(B)))
	oq = *(*int32)(unsafe.Add(a, uint32(B)+52))
	or = 0
	*(*uint8)(unsafe.Add(a, uint32(op+oq))) = uint8(or)
	goto em
eu:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto p
en:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto p
eo:
	ow = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dn = aj
	ho = ow
	goto ey
ep:
	bt = aj << 2
	goto eq
er:
	dm = -1
	goto es
et:
	bu = 25542640
	goto ev
ew:
	m.StepsLeft = b - 1
	Fn1062(m, bv)
	a = m.M
	b = m.StepsLeft
	ox = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hn = ox
	goto ex
ez:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto p
eA:
	hp = dp
	hq = dp
	goto eB
eC:
	hr = *(*int32)(unsafe.Add(a, uint32(C)+52))
	*(*int32)(unsafe.Add(a, uint32(C)+52)) = hr + 1
	oC = *(*int32)(unsafe.Add(a, uint32(C)))
	*(*uint8)(unsafe.Add(a, uint32(hr+oC))) = uint8(la)
	oD = *(*int32)(unsafe.Add(a, uint32(C)))
	oE = *(*int32)(unsafe.Add(a, uint32(C)+52))
	oF = 0
	*(*uint8)(unsafe.Add(a, uint32(oD+oE))) = uint8(oF)
	goto eD
eL:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto q
eE:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto q
eF:
	oK = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dr = ak
	hx = oK
	goto eP
eG:
	bw = ak << 2
	goto eH
eI:
	dq = -1
	goto eJ
eK:
	bx = 25542640
	goto eM
eN:
	m.StepsLeft = b - 1
	Fn1062(m, by)
	a = m.M
	b = m.StepsLeft
	oL = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hw = oL
	goto eO
eQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto q
eR:
	hy = dt
	hz = dt
	goto eS
eT:
	hA = *(*int32)(unsafe.Add(a, uint32(D)+52))
	*(*int32)(unsafe.Add(a, uint32(D)+52)) = hA + 1
	oQ = *(*int32)(unsafe.Add(a, uint32(D)))
	*(*uint8)(unsafe.Add(a, uint32(hA+oQ))) = uint8(lb)
	oR = *(*int32)(unsafe.Add(a, uint32(D)))
	oS = *(*int32)(unsafe.Add(a, uint32(D)+52))
	oT = 0
	*(*uint8)(unsafe.Add(a, uint32(oR+oS))) = uint8(oT)
	goto eU
e2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto r
eV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto r
eW:
	oY = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dv = al
	hG = oY
	goto e6
eX:
	bz = al << 2
	goto eY
eZ:
	du = -1
	goto e0
e1:
	bA = 25542640
	goto e3
e4:
	m.StepsLeft = b - 1
	Fn1062(m, bB)
	a = m.M
	b = m.StepsLeft
	oZ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hF = oZ
	goto e5
e7:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto r
e8:
	hH = dx
	hI = dx
	goto e9
fa:
	hJ = *(*int32)(unsafe.Add(a, uint32(E)+52))
	*(*int32)(unsafe.Add(a, uint32(E)+52)) = hJ + 1
	o4 = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*uint8)(unsafe.Add(a, uint32(hJ+o4))) = uint8(lc)
	o5 = *(*int32)(unsafe.Add(a, uint32(E)))
	o6 = *(*int32)(unsafe.Add(a, uint32(E)+52))
	o7 = 0
	*(*uint8)(unsafe.Add(a, uint32(o5+o6))) = uint8(o7)
	goto fb
fj:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto s
fc:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto s
fd:
	pc = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dz = am
	hP = pc
	goto fn
fe:
	bC = am << 2
	goto ff
fg:
	dy = -1
	goto fh
fi:
	bD = 25542640
	goto fk
fl:
	m.StepsLeft = b - 1
	Fn1062(m, bE)
	a = m.M
	b = m.StepsLeft
	pd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hO = pd
	goto fm
fo:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto s
fp:
	hQ = dB
	hR = dB
	goto fq
fr:
	hS = *(*int32)(unsafe.Add(a, uint32(F)+52))
	*(*int32)(unsafe.Add(a, uint32(F)+52)) = hS + 1
	pi = *(*int32)(unsafe.Add(a, uint32(F)))
	*(*uint8)(unsafe.Add(a, uint32(hS+pi))) = uint8(ld)
	pj = *(*int32)(unsafe.Add(a, uint32(F)))
	pk = *(*int32)(unsafe.Add(a, uint32(F)+52))
	pl = 0
	*(*uint8)(unsafe.Add(a, uint32(pj+pk))) = uint8(pl)
	goto fs
fA:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto t
ft:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto t
fu:
	pq = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dD = an
	hY = pq
	goto fE
fv:
	bF = an << 2
	goto fw
fx:
	dC = -1
	goto fy
fz:
	bG = 25542640
	goto fB
fC:
	m.StepsLeft = b - 1
	Fn1062(m, bH)
	a = m.M
	b = m.StepsLeft
	pr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	hX = pr
	goto fD
fF:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto t
fG:
	hZ = dF
	h0 = dF
	goto fH
fI:
	h1 = *(*int32)(unsafe.Add(a, uint32(G)+52))
	*(*int32)(unsafe.Add(a, uint32(G)+52)) = h1 + 1
	pw = *(*int32)(unsafe.Add(a, uint32(G)))
	*(*uint8)(unsafe.Add(a, uint32(h1+pw))) = uint8(le)
	px = *(*int32)(unsafe.Add(a, uint32(G)))
	py = *(*int32)(unsafe.Add(a, uint32(G)+52))
	pz = 0
	*(*uint8)(unsafe.Add(a, uint32(px+py))) = uint8(pz)
	goto fJ
fR:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto u
fK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto u
fL:
	pE = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dH = ao
	h7 = pE
	goto fV
fM:
	bI = ao << 2
	goto fN
fO:
	dG = -1
	goto fP
fQ:
	bJ = 25542640
	goto fS
fT:
	m.StepsLeft = b - 1
	Fn1062(m, bK)
	a = m.M
	b = m.StepsLeft
	pF = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h6 = pF
	goto fU
fW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto u
fX:
	h8 = dJ
	h9 = dJ
	goto fY
fZ:
	ia = *(*int32)(unsafe.Add(a, uint32(H)+52))
	*(*int32)(unsafe.Add(a, uint32(H)+52)) = ia + 1
	pK = *(*int32)(unsafe.Add(a, uint32(H)))
	*(*uint8)(unsafe.Add(a, uint32(ia+pK))) = uint8(lf)
	pL = *(*int32)(unsafe.Add(a, uint32(H)))
	pM = *(*int32)(unsafe.Add(a, uint32(H)+52))
	pN = 0
	*(*uint8)(unsafe.Add(a, uint32(pL+pM))) = uint8(pN)
	goto f0
f8:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto v
f1:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto v
f2:
	pS = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dL = ap
	ih = pS
	goto gc
f3:
	bL = ap << 2
	goto f4
f5:
	dK = -1
	goto f6
f7:
	bM = 25542640
	goto f9
ga:
	m.StepsLeft = b - 1
	Fn1062(m, bN)
	a = m.M
	b = m.StepsLeft
	pT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ig = pT
	goto gb
gd:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto v
ge:
	ii = dN
	ij = dN
	goto gf
gg:
	ik = *(*int32)(unsafe.Add(a, uint32(I)+52))
	*(*int32)(unsafe.Add(a, uint32(I)+52)) = ik + 1
	pY = *(*int32)(unsafe.Add(a, uint32(I)))
	*(*uint8)(unsafe.Add(a, uint32(ik+pY))) = uint8(lg)
	pZ = *(*int32)(unsafe.Add(a, uint32(I)))
	p0 = *(*int32)(unsafe.Add(a, uint32(I)+52))
	p1 = 0
	*(*uint8)(unsafe.Add(a, uint32(pZ+p0))) = uint8(p1)
	goto gh
gq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto w
gi:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto w
gj:
	p6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dP = aq
	iq = p6
	goto gu
gk:
	bO = aq << 2
	goto gl
gm:
	dO = -1
	goto gn
gp:
	bP = 25542640
	goto gr
gs:
	m.StepsLeft = b - 1
	Fn1062(m, bQ)
	a = m.M
	b = m.StepsLeft
	p7 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ip = p7
	goto gt
gv:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto w
gw:
	ir = dR
	is = dR
	goto gx
gy:
	it = *(*int32)(unsafe.Add(a, uint32(J)+52))
	*(*int32)(unsafe.Add(a, uint32(J)+52)) = it + 1
	qc = *(*int32)(unsafe.Add(a, uint32(J)))
	*(*uint8)(unsafe.Add(a, uint32(it+qc))) = uint8(lh)
	qd = *(*int32)(unsafe.Add(a, uint32(J)))
	qe = *(*int32)(unsafe.Add(a, uint32(J)+52))
	qf = 0
	*(*uint8)(unsafe.Add(a, uint32(qd+qe))) = uint8(qf)
	goto gz
gH:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto x
gA:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto x
gB:
	qk = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dT = ar
	iz = qk
	goto gL
gC:
	bR = ar << 2
	goto gD
gE:
	dS = -1
	goto gF
gG:
	bS = 25542640
	goto gI
gJ:
	m.StepsLeft = b - 1
	Fn1062(m, bT)
	a = m.M
	b = m.StepsLeft
	ql = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iy = ql
	goto gK
gM:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto x
gN:
	iA = dV
	iB = dV
	goto gO
gP:
	iC = *(*int32)(unsafe.Add(a, uint32(K)+52))
	*(*int32)(unsafe.Add(a, uint32(K)+52)) = iC + 1
	qq = *(*int32)(unsafe.Add(a, uint32(K)))
	*(*uint8)(unsafe.Add(a, uint32(iC+qq))) = uint8(li)
	qr = *(*int32)(unsafe.Add(a, uint32(K)))
	qs = *(*int32)(unsafe.Add(a, uint32(K)+52))
	qt = 0
	*(*uint8)(unsafe.Add(a, uint32(qr+qs))) = uint8(qt)
	goto gQ
gY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto y
gR:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto y
gS:
	qy = *(*int32)(unsafe.Add(a, uint32(c)+12))
	dX = as
	iI = qy
	goto g2
gT:
	bU = as << 2
	goto gU
gV:
	dW = -1
	goto gW
gX:
	bV = 25542640
	goto gZ
g0:
	m.StepsLeft = b - 1
	Fn1062(m, bW)
	a = m.M
	b = m.StepsLeft
	qz = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iH = qz
	goto g1
g3:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto y
g4:
	iJ = dZ
	iK = dZ
	goto g5
g6:
	iL = *(*int32)(unsafe.Add(a, uint32(L)+52))
	*(*int32)(unsafe.Add(a, uint32(L)+52)) = iL + 1
	qE = *(*int32)(unsafe.Add(a, uint32(L)))
	*(*uint8)(unsafe.Add(a, uint32(iL+qE))) = uint8(lj)
	qF = *(*int32)(unsafe.Add(a, uint32(L)))
	qG = *(*int32)(unsafe.Add(a, uint32(L)+52))
	qH = 0
	*(*uint8)(unsafe.Add(a, uint32(qF+qG))) = uint8(qH)
	goto g7
hf:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto z
g8:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto z
g9:
	qM = *(*int32)(unsafe.Add(a, uint32(c)+12))
	d1 = at
	iR = qM
	goto hj
ha:
	bX = at << 2
	goto hb
hc:
	d0 = -1
	goto hd
he:
	bY = 25542640
	goto hg
hh:
	m.StepsLeft = b - 1
	Fn1062(m, bZ)
	a = m.M
	b = m.StepsLeft
	qN = *(*int32)(unsafe.Add(a, uint32(c)+20))
	iQ = qN
	goto hi
hk:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto z
hl:
	iS = d3
	iT = d3
	goto hm
hn:
	iU = *(*int32)(unsafe.Add(a, uint32(N)+52))
	*(*int32)(unsafe.Add(a, uint32(N)+52)) = iU + 1
	qS = *(*int32)(unsafe.Add(a, uint32(N)))
	*(*uint8)(unsafe.Add(a, uint32(iU+qS))) = uint8(lk)
	qT = *(*int32)(unsafe.Add(a, uint32(N)))
	qU = *(*int32)(unsafe.Add(a, uint32(N)+52))
	qV = 0
	*(*uint8)(unsafe.Add(a, uint32(qT+qU))) = uint8(qV)
	goto ho
hp:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	g = U
	goto d
hq:
	iX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	iY = O + 8
	m.StepsLeft = b - 1
	iZ = Fn8891(m, iX+20, d4, O+4, iY)
	a = m.M
	b = m.StepsLeft
	if iZ == -1 {
		goto iD
	}
	q8 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	q9 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	ra = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	rb = Fn8846(m, iX, iZ, q8, -1, q9, ra, 0, U, l0)
	a = m.M
	b = m.StepsLeft
	g = rb
	goto d
aB:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 2
	g = U
	goto d
iD:
	*(*int32)(unsafe.Add(a, uint32(O)+8)) = iW
	q0 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+92)))
	if q0 == 0 {
		goto aB
	}
	m.StepsLeft = b - 1
	q1 = Fn8856(m, e, iY, O+12, l0)
	a = m.M
	b = m.StepsLeft
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < q2 {
		goto aB
	}
	q3 = *(*int32)(unsafe.Add(a, uint32(O)+12))
	q4 = *(*int32)(unsafe.Add(a, uint32(O)+8))
	q5 = *(*int32)(unsafe.Add(a, uint32(e+12)))
	q6 = *(*int32)(unsafe.Add(a, uint32(e+16)))
	m.StepsLeft = b - 1
	q7 = Fn8846(m, q1, q3, q4, -1, q5, q6, 0, U, l0)
	a = m.M
	b = m.StepsLeft
	g = q7
	goto d
ay:
	if aK == 0 {
		goto e
	}
	base.MemoryCopy(m, kn, st+(ss-aK), aK)
	goto e
at:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto is
hr:
	b0 = 25542640
	*(*int32)(unsafe.Add(a, _consts[71])) = b0
	*(*int32)(unsafe.Add(a, _consts[70])) = b0
	d6 = b0
	i5 = b0
	goto hv
ht:
	i3 = -1
	goto hu
hw:
	base.MemoryFill(m, d6, int32(0), aA)
	goto hx
hy:
	m.StepsLeft = b - 1
	ri = Fn8850(m, e, re, i7, l0)
	a = m.M
	b = m.StepsLeft
	rj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < rj {
		goto hA
	}
	i8 = ri
	goto hz
hB:
	b2 = i9
iE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rk = *(*int32)(unsafe.Add(a, uint32(b2)+64))
	*(*int32)(unsafe.Add(a, uint32(b2)+64)) = rk - 1
	ja = *(*int32)(unsafe.Add(a, uint32(b2)+8))
	if ja != 0 {
		b2 = ja
		goto iE
	}
	goto hC
hD:
	m.StepsLeft = b - 1
	Fn1062(m, d7)
	a = m.M
	b = m.StepsLeft
	goto hE
hF:
	m.StepsLeft = b - 1
	Fn1062(m, b3)
	a = m.M
	b = m.StepsLeft
	goto hG
hH:
	m.StepsLeft = b - 1
	rs = Fn8850(m, l, ro, je, l0)
	a = m.M
	b = m.StepsLeft
	rt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < rt {
		goto hJ
	}
	jf = rs
	goto hI
hK:
	b4 = jg
iF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ru = *(*int32)(unsafe.Add(a, uint32(b4)+64))
	*(*int32)(unsafe.Add(a, uint32(b4)+64)) = ru - 1
	jh = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	if jh != 0 {
		b4 = jh
		goto iF
	}
	goto hL
hM:
	m.StepsLeft = b - 1
	Fn1062(m, d9)
	a = m.M
	b = m.StepsLeft
	goto hN
hO:
	m.StepsLeft = b - 1
	Fn1062(m, b5)
	a = m.M
	b = m.StepsLeft
	goto hP
hQ:
	b6 = 51200
	ea = 0
iG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rz = *(*int32)(unsafe.Add(a, uint32(d)+252))
	rA = *(*int32)(unsafe.Add(a, uint32(rz+ea)))
	eb = *(*int32)(unsafe.Add(a, uint32(rA)))
	*(*int32)(unsafe.Add(a, uint32(d)+180)) = eb
	if eb != 0 {
		goto iH
	}
	jk = 0
iI:
	*(*int32)(unsafe.Add(a, uint32(d)+184)) = jk
	td = *(*int64)(unsafe.Add(a, uint32(d)+180))
	*(*int64)(unsafe.Add(a, uint32(d))) = td
	rC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < rC {
		goto B
	}
	rD = *(*int32)(unsafe.Add(a, uint32(c)+32))
	if 0 < rD {
		goto iJ
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+20))
	rE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if au != rE {
		goto iK
	}
	if au != 0 {
		goto iL
	}
	b7 = 1024
iM:
	if 536870911 < uint32(b7) {
		goto iN
	}
	ec = b7 << 3
iO:
	if ec == 0 {
		goto iP
	}
	m.StepsLeft = b - 1
	jl = Fn1061(m, ec)
	a = m.M
	b = m.StepsLeft
	if jl == 0 {
		goto iQ
	}
	b8 = jl
iR:
	b9 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	if au <= 0 {
		goto aC
	}
	jm = au << 3
	if jm == 0 {
		goto aC
	}
	base.MemoryCopy(m, b8, b9, jm)
aC:
	jn = 0
	if base.B2i32(b9 == jn)|base.B2i32(b9 == 25542640) == jn {
		goto iS
	}
	jo = au
iT:
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = b7
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = b8
	ed = jo
	jp = b8
iU:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ed + 1
	rH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < rH {
		goto B
	}
	fg = *(*int64)(unsafe.Add(a, uint32(d)))
	lm = int64(uint64(fg) >> 32)
	ee = base.I32_wrap_i64(lm)
	if 65536 <= ee {
		goto iV
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+8))
	ef = *(*int32)(unsafe.Add(a, uint32(P)+52))
	if ee < 256 {
		goto iW
	}
	m.StepsLeft = b - 1
	rI = Fn8439(m, P, base.I32_extend8_s(base.I32_wrap_i64(int64(uint64(fg)>>40))), l0)
	a = m.M
	b = m.StepsLeft
	rJ = *(*int32)(unsafe.Add(a, uint32(P)+52))
	jq = ef ^ -1
	jr = rJ
iX:
	m.StepsLeft = b - 1
	rK = Fn8438(m, P, jr+2, 0, l0)
	a = m.M
	b = m.StepsLeft
	if rK != 0 {
		goto iY
	}
iZ:
	jt = jp + ed<<3
	*(*int32)(unsafe.Add(a, uint32(jt)+4)) = b6
	*(*int32)(unsafe.Add(a, uint32(jt))) = jq
	m.StepsLeft = b - 1
	rP = Fn8440(m, P, base.I32_wrap_i64(fg), ee, l0)
	a = m.M
	b = m.StepsLeft
B:
	rQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < rQ {
		goto e
	}
	rR = *(*int32)(unsafe.Add(a, uint32(d)+248))
	if b6-51199 < rR {
		b6 = b6 + 1
		ea = ea + 4
		goto iG
	}
	goto hR
iH:
	m.StepsLeft = b - 1
	rB = Fn1018(m, eb)
	a = m.M
	b = m.StepsLeft
	jk = rB
	goto iI
iQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto B
iJ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 30
	goto B
iK:
	rF = *(*int32)(unsafe.Add(a, uint32(c)+12))
	ed = au
	jp = rF
	goto iU
iL:
	b7 = au << 2
	goto iM
iN:
	ec = -1
	goto iO
iP:
	b8 = 25542640
	goto iR
iS:
	m.StepsLeft = b - 1
	Fn1062(m, b9)
	a = m.M
	b = m.StepsLeft
	rG = *(*int32)(unsafe.Add(a, uint32(c)+20))
	jo = rG
	goto iT
iV:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto B
iW:
	jq = ef
	jr = ef
	goto iX
iY:
	js = *(*int32)(unsafe.Add(a, uint32(P)+52))
	*(*int32)(unsafe.Add(a, uint32(P)+52)) = js + 1
	rL = *(*int32)(unsafe.Add(a, uint32(P)))
	*(*uint8)(unsafe.Add(a, uint32(js+rL))) = uint8(lm)
	rM = *(*int32)(unsafe.Add(a, uint32(P)))
	rN = *(*int32)(unsafe.Add(a, uint32(P)+52))
	rO = 0
	*(*uint8)(unsafe.Add(a, uint32(rM+rN))) = uint8(rO)
	goto iZ
hS:
	aC = jw
	jy = jx
	jz = o
i0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rS = *(*int32)(unsafe.Add(a, uint32(aC+12)))
	rT = *(*int32)(unsafe.Add(a, uint32(rS)+52))
	rU = *(*int32)(unsafe.Add(a, uint32(aC+8)))
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+52))
	eg = 4
	rW = *(*int32)(unsafe.Add(a, uint32(aC+eg)))
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+52))
	rY = *(*int32)(unsafe.Add(a, uint32(aC)))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+52))
	eh = rT + (rV + (rX + (jy + rZ))) + eg
	ei = jz + eg
	if V&2147483644 != ei {
		aC = aC + 16
		jy = eh
		jz = ei
		goto i0
	}
	if jv == 0 {
		ek = eh
		goto hV
	}
	jA = eh
	jB = ei
	goto hT
hW:
	m.StepsLeft = b - 1
	r3 = Fn1061(m, jH)
	a = m.M
	b = m.StepsLeft
	ca = r3
	goto hX
hY:
	jI = aJ
	goto hZ
h0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto e
h1:
	r4 = *(*int32)(unsafe.Add(a, uint32(d)+204))
	cb = r4
	el = ca
	jJ = V
	p = aJ
i1:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(el))) = p
	r5 = *(*int32)(unsafe.Add(a, uint32(cb)))
	Q = *(*int32)(unsafe.Add(a, uint32(r5)))
	if (Q^p)&3 != 0 {
		goto i2
	}
	if Q&3 == 0 {
		av = Q
		aD = p
		goto E
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	*(*uint8)(unsafe.Add(a, uint32(p))) = uint8(jK)
	if jK == 0 {
		goto C
	}
	jL = 1
	jM = p + jL
	em = Q + jL
	if em&3 == 0 {
		goto i3
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(em))))
	*(*uint8)(unsafe.Add(a, uint32(jM))) = uint8(jN)
	if jN == 0 {
		goto C
	}
	jO = 2
	jP = p + jO
	en = Q + jO
	if en&3 == 0 {
		goto i4
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(en))))
	*(*uint8)(unsafe.Add(a, uint32(jP))) = uint8(jQ)
	if jQ == 0 {
		goto C
	}
	eo = 3
	jR = p + eo
	ep = Q + eo
	if ep&eo == 0 {
		goto i5
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(ep))))
	*(*uint8)(unsafe.Add(a, uint32(jR))) = uint8(jS)
	if jS == 0 {
		goto C
	}
	jT = 4
	av = Q + jT
	aD = p + jT
E:
	cc = *(*int32)(unsafe.Add(a, uint32(av)))
	jU = -2139062144
	if (16843008-cc|cc)&jU != jU {
		es = av
		ce = cc
		cf = aD
		goto aD
	}
	jV = av
	jW = cc
	eq = aD
i6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(eq))) = jW
	jX = 4
	jY = eq + jX
	er = jV + jX
	cd = *(*int32)(unsafe.Add(a, uint32(er)))
	jZ = -2139062144
	if (16843008-cd|cd)&jZ == jZ {
		jV = er
		jW = cd
		eq = jY
		goto i6
	}
	es = er
	ce = cd
	cf = jY
aD:
	*(*uint8)(unsafe.Add(a, uint32(cf))) = uint8(ce)
	if ce&255 == 0 {
		goto C
	}
	et = es + 1
	j0 = cf
i7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = 1
	j2 = j0 + j1
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(et))))
	*(*uint8)(unsafe.Add(a, uint32(j2))) = uint8(j3)
	if j3 != 0 {
		et = et + j1
		j0 = j2
		goto i7
	}
C:
	r7 = *(*int32)(unsafe.Add(a, uint32(cb)))
	r8 = *(*int32)(unsafe.Add(a, uint32(r7)+52))
	j4 = 1
	j5 = jJ - j4
	if j5 != 0 {
		cb = cb + 4
		el = el + 4
		jJ = j5
		p = p + r8 + j4
		goto i1
	}
	goto h2
i2:
	r6 = int32(*(*uint8)(unsafe.Add(a, uint32(Q))))
	es = Q
	ce = r6
	cf = p
	goto aD
i3:
	av = em
	aD = jM
	goto E
i4:
	av = en
	aD = jP
	goto E
i5:
	av = ep
	aD = jR
	goto E
ax:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	goto b
h3:
	j8 = sa
	goto h4
h5:
	sb = *(*int32)(unsafe.Add(a, uint32(c)+8))
	eA = sb
	goto av
h6:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto b
h7:
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(aE+W))))
	kc = aE + 1
	kd = sf
	goto h8
ia:
	si = int32(*(*uint8)(unsafe.Add(a, uint32(aF+W))))
	kg = aF + 1
	ex = si
	goto ib
ic:
	ch = ki
	goto id
ie:
	kk = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if kk != 25542640 {
		goto i8
	}
i9:
	m.StepsLeft = b - 1
	kl = Fn1061(m, ch)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+24)) = kl
	if kl == 0 {
		goto ja
	}
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = ch
	goto ig
i8:
	m.StepsLeft = b - 1
	Fn1062(m, kk)
	a = m.M
	b = m.StepsLeft
	goto i9
ja:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = 0
	goto b
ih:
	km = 25542640
	*(*int32)(unsafe.Add(a, _consts[77])) = km
	kn = km
	goto ay
ii:
	kp = ko
	eD = eC
	kq = eC
jb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	su = *(*int32)(unsafe.Add(a, uint32(aL)+4))
	aM = *(*int32)(unsafe.Add(a, uint32(su+eD)))
	if aM != 0 {
		goto jc
	}
	eE = kp
jd:
	ks = kq + 1
	if ks < eE {
		kp = eE
		eD = eD + 4
		kq = ks
		goto jb
	}
	goto ij
jc:
	sv = int32(*(*uint8)(unsafe.Add(a, uint32(aM)+8)))
	if sv == 0 {
		goto aE
	}
	kr = *(*int32)(unsafe.Add(a, uint32(aM)))
	if kr == 25542640 {
		goto aE
	}
	m.StepsLeft = b - 1
	Fn1062(m, kr)
	a = m.M
	b = m.StepsLeft
aE:
	if aM != 25542640 {
		goto je
	}
jf:
	sw = *(*int32)(unsafe.Add(a, uint32(aL)))
	eE = sw
	goto jd
je:
	m.StepsLeft = b - 1
	Fn1062(m, aM)
	a = m.M
	b = m.StepsLeft
	goto jf
ik:
	kv = ku
	eG = eF
	kw = eF
jg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sy = *(*int32)(unsafe.Add(a, uint32(aN)+4))
	aO = *(*int32)(unsafe.Add(a, uint32(sy+eG)))
	if aO != 0 {
		goto jh
	}
	eH = kv
ji:
	ky = kw + 1
	if ky < eH {
		kv = eH
		eG = eG + 4
		kw = ky
		goto jg
	}
	goto il
jh:
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+8)))
	if sz == 0 {
		goto aF
	}
	kx = *(*int32)(unsafe.Add(a, uint32(aO)))
	if kx == 25542640 {
		goto aF
	}
	m.StepsLeft = b - 1
	Fn1062(m, kx)
	a = m.M
	b = m.StepsLeft
aF:
	if aO != 25542640 {
		goto jj
	}
jk:
	sA = *(*int32)(unsafe.Add(a, uint32(aN)))
	eH = sA
	goto ji
jj:
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto jk
im:
	ci = kA
jl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sC = *(*int32)(unsafe.Add(a, uint32(ci)+64))
	*(*int32)(unsafe.Add(a, uint32(ci)+64)) = sC - 1
	kB = *(*int32)(unsafe.Add(a, uint32(ci)+8))
	if kB != 0 {
		ci = kB
		goto jl
	}
	goto in
io:
	m.StepsLeft = b - 1
	Fn1062(m, eI)
	a = m.M
	b = m.StepsLeft
	goto ip
iq:
	m.StepsLeft = b - 1
	Fn1062(m, cj)
	a = m.M
	b = m.StepsLeft
	goto ir
it:
	ck = kF
jm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sF = *(*int32)(unsafe.Add(a, uint32(ck)+64))
	*(*int32)(unsafe.Add(a, uint32(ck)+64)) = sF - 1
	kG = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if kG != 0 {
		ck = kG
		goto jm
	}
	goto iu
iv:
	m.StepsLeft = b - 1
	Fn1062(m, eJ)
	a = m.M
	b = m.StepsLeft
	goto iw
ix:
	m.StepsLeft = b - 1
	Fn1062(m, cl)
	a = m.M
	b = m.StepsLeft
	goto iy
iz:
	m.StepsLeft = b - 1
	Fn1062(m, eK)
	a = m.M
	b = m.StepsLeft
	goto iA
iB:
	m.StepsLeft = b - 1
	Fn1062(m, kM)
	a = m.M
	b = m.StepsLeft
	goto iC
bp:
	m.StepsLeft = b - 1
	Fn1062(m, eN)
	a = m.M
	b = m.StepsLeft
	goto bq
br:
	m.StepsLeft = b - 1
	Fn1062(m, kP)
	a = m.M
	b = m.StepsLeft
	goto bs
aL:
	co = kQ
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sM = *(*int32)(unsafe.Add(a, uint32(co)+64))
	*(*int32)(unsafe.Add(a, uint32(co)+64)) = sM - 1
	kR = *(*int32)(unsafe.Add(a, uint32(co)+8))
	if kR != 0 {
		co = kR
		goto jn
	}
	goto aM
aN:
	m.StepsLeft = b - 1
	Fn1062(m, eR)
	a = m.M
	b = m.StepsLeft
	goto aO
aP:
	m.StepsLeft = b - 1
	Fn1062(m, cp)
	a = m.M
	b = m.StepsLeft
	goto aQ
aR:
	cr = kV
jo:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	sP = *(*int32)(unsafe.Add(a, uint32(cr)+64))
	*(*int32)(unsafe.Add(a, uint32(cr)+64)) = sP - 1
	kW = *(*int32)(unsafe.Add(a, uint32(cr)+8))
	if kW != 0 {
		cr = kW
		goto jo
	}
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn1062(m, eS)
	a = m.M
	b = m.StepsLeft
	goto aU
aV:
	m.StepsLeft = b - 1
	Fn1062(m, cs)
	a = m.M
	b = m.StepsLeft
	goto aW
}
func Fn9784(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var B, di, d, dj, dk, G, P, dl, aW, dm, dn, do, Q, R, f, aX int32
	var dp, dq, dr, ds, H, S, dt, aY, du, dv, dw, aZ, g, dx, dy, a0 int32
	var dz, dA, dB, c, a1, dC, dD, dE, dF, dG, C, dH, e, dI, i, dJ int32
	var I, dK, a2, a3, dL, dM, a4, q, T, U, as, a5, dN, a6, dO, a7 int32
	var dP, dQ, dR, a8, a9, ba, bb, dS, bc, dT, dU, bd, dV, dW, dX, j int32
	var dY, J, dZ, be, bf, d0, d1, bg, r, V, W, at, bh, d2, bi, d3 int32
	var bj, d4, d5, d6, bk, bl, bm, bn, d7, bo, d8, d9, bp, ea, eb, X int32
	var bq, br, bs, bt, bu, ec, ed, ee, bv, ef, D, eg, eh, ei, bw, K int32
	var bx, au, by, ej, av, ek, Y, n, bz, bA, bB, E, s, bC, aw, bD int32
	var Z, ax, bE, ay, el, em, en, az, eo, aa, ab, bF, ep, bG, ac, bH int32
	var aA, eq, ad, ae, bI, af, bJ, aB, er, es, et, eu, ev, bK, bL, w int32
	var ew, ex, bM, ey, bN, ez, bO, aC, aD, bP, eA, bQ, eB, bR, eC, bS int32
	var eD, eE, eF, eG, aE, x, eH, bT, bU, bV, aF, bW, eI, bX, eJ, eK int32
	var aG, bY, eL, eM, eN, bZ, eO, b0, eP, b1, eQ, eR, aH, b2, b3, eS int32
	var b4, b5, eT, b6, eU, b7, b8, L, b9, t, ca, cb, cc, ag, aI, cd int32
	var aJ, eV, eW, eX, aK, eY, ah, ai, ce, eZ, cf, cg, aj, aL, e0, ak int32
	var al, ch, am, ci, cj, ck, e1, e2, e3, e4, e5, cl, cm, y, e6, e7 int32
	var cn, e8, co, e9, cp, aM, aN, cq, fa, cr, fb, cs, fc, ct, fd, fe int32
	var ff, fg, aO, z, fh, cu, cv, cw, cx, aP, fi, cy, fj, fk, aQ, cz int32
	var fl, fm, fn, cA, fo, cB, fp, cC, fq, fr, fs, ft, fu, aR, A, fv int32
	var cD, cE, cF, cG, aS, fw, cH, fx, fy, aT, cI, fz, fA, fB, cJ, fC int32
	var cK, fD, cL, fE, h, cM, fF, fG, fH, fI, fJ, k, o, fK, N, fL int32
	var cN, cO, fM, fN, cP, u, an, ao, aU, cQ, fO, cR, fP, cS, fQ, fR int32
	var fS, cT, cU, cV, cW, fT, cX, fU, fV, cY, fW, fX, fY, l, p, fZ int32
	var O, f0, cZ, c0, f1, f2, c1, v, ap, aq, aV, c2, f3, c3, f4, c4 int32
	var f5, f6, f7, c5, c6, c7, c8, f8, c9, f9, ga, da, gb, gc, gd, ar int32
	var ge, db, dc, gf, dd, de int32
	var df, F, dg, dh, gg, gh int64
	_, _, _, _, _, _, _, _, _, _ = dq, dy, eq, es, et, eR, e0, e2, e3, fr
	B = 0
	di = m.G0
	d = di - 272
	m.G0 = d
	df = 20
	*(*int64)(unsafe.Add(a, uint32(d)+264)) = df
	*(*uint8)(unsafe.Add(a, uint32(d)+140)) = uint8(B)
	*(*int64)(unsafe.Add(a, uint32(d)+132)) = df
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(B)
	dj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	G = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch dk {
	case 0, 3:
		goto L
	case 1, 4:
		goto M
	case 2:
		aW = B
		goto p
	case 5, 6:
		goto N
	case 7, 8:
		goto O
	default:
	}
d:
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
P:
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	Q = 0
	R = l0 + 264
	m.StepsLeft = b - 1
	Fn9831(m, dj, 1, aW, dm, dn, do, Q, R)
	a = m.M
	b = m.StepsLeft
	f = d + 140
	aX = l0 + 8
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	m.StepsLeft = b - 1
	dq = Fn9732(m, R, f, Q, aX, dp, l1)
	a = m.M
	b = m.StepsLeft
	dr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	H = *(*int32)(unsafe.Add(a, uint32(l0)+252))
	switch ds {
	case 0, 3:
		goto Q
	case 1, 4:
		goto R
	case 2:
		aY = Q
		goto q
	case 5, 6:
		goto S
	case 7, 8:
		goto T
	default:
	}
e:
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
p:
	goto P
f:
	dl = *(*int32)(unsafe.Add(a, uint32(P+G<<2)))
	aW = dl
	goto p
O:
	if 4 <= uint32(G) {
		goto d
	}
	P = 25888364
	goto f
N:
	if 4 <= uint32(G) {
		goto d
	}
	P = 25888348
	goto f
M:
	if 4 <= uint32(G) {
		goto d
	}
	P = 25888332
	goto f
L:
	if 4 <= uint32(G) {
		goto d
	}
	P = 25888316
	goto f
U:
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+29)))
	dv = *(*int32)(unsafe.Add(a, uint32(l0)+256))
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+28)))
	aZ = 0
	m.StepsLeft = b - 1
	Fn9831(m, dr, Q, aY, du, dv, dw, aZ, R)
	a = m.M
	b = m.StepsLeft
	g = d + 8
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	m.StepsLeft = b - 1
	dy = Fn9732(m, R, g, aZ, aX, dx, l1)
	a = m.M
	b = m.StepsLeft
	a0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dz = *(*int32)(unsafe.Add(a, uint32(a0)))
	dA = *(*int32)(unsafe.Add(a, uint32(dz)+20))
	m.StepsLeft = b - 1
	dB = m.T0[dA].(func(*base.Module, int32) int32)(m, a0)
	a = m.M
	b = m.StepsLeft
	if dB != 0 {
		goto V
	}
	m.StepsLeft = b - 1
	h = Fn1061(m, 284)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		ar = B
		goto h
	}
	cM = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	fF = *(*int32)(unsafe.Add(a, uint32(cM)))
	fG = *(*int32)(unsafe.Add(a, uint32(fF)+40))
	m.StepsLeft = b - 1
	fH = m.T0[fG].(func(*base.Module, int32) int32)(m, cM)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(h)+128)) = 20
	fI = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(fI)
	*(*int32)(unsafe.Add(a, uint32(h))) = 25886936
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	k = h + 4
	o = d + 140
	fK = m.G0
	N = fK - 144
	m.G0 = N
	if k == o {
		goto r
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	if fL == 1 {
		goto W
	}
X:
	fN = *(*int32)(unsafe.Add(a, uint32(o)+8))
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if cP != 0 {
		goto Y
	}
	u = 40
Z:
	an = u << 1
	if 41 <= u {
		goto aa
	}
	cR = 0
	if an == cR {
		cW = cR
		goto ab
	}
	fP = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if cP != 0 {
		goto ac
	}
	cS = d + 144
ad:
	cU = h + 8
	cV = cS
ae:
	if an != 0 {
		goto af
	}
ag:
	cW = base.B2i32(40 < u)
ab:
	if u != 0 {
		goto ah
	}
ai:
	fW = *(*int32)(unsafe.Add(a, uint32(o)+124))
	*(*int32)(unsafe.Add(a, uint32(k)+124)) = fW
	fX = *(*int32)(unsafe.Add(a, uint32(o)+128))
	*(*int32)(unsafe.Add(a, uint32(k)+128)) = fX
r:
	m.G0 = N + 144
	*(*int64)(unsafe.Add(a, uint32(h)+260)) = 20
	fY = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+136)) = uint8(fY)
	l = h + 136
	p = d + 8
	fZ = m.G0
	O = fZ - 144
	m.G0 = O
	if l == p {
		goto s
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	if f0 == 1 {
		goto aj
	}
ak:
	f2 = *(*int32)(unsafe.Add(a, uint32(p)+8))
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if c1 != 0 {
		goto al
	}
	v = 40
am:
	ap = v << 1
	if 41 <= v {
		goto an
	}
	c3 = 0
	if ap == c3 {
		c8 = c3
		goto ao
	}
	f4 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	if c1 != 0 {
		goto ap
	}
	c4 = d + 12
aq:
	c6 = h + 140
	c7 = c4
ar:
	if ap != 0 {
		goto as
	}
at:
	c8 = base.B2i32(40 < v)
ao:
	if v != 0 {
		goto au
	}
av:
	gb = *(*int32)(unsafe.Add(a, uint32(p)+124))
	*(*int32)(unsafe.Add(a, uint32(l)+124)) = gb
	gc = *(*int32)(unsafe.Add(a, uint32(p)+128))
	*(*int32)(unsafe.Add(a, uint32(l)+128)) = gc
s:
	m.G0 = O + 144
	*(*int32)(unsafe.Add(a, uint32(h)+272)) = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+269)) = uint8(fJ)
	gd = fH ^ 1
	*(*uint8)(unsafe.Add(a, uint32(h)+268)) = uint8(gd)
	ar = h
h:
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(d)+8)))
	if ge != 1 {
		goto t
	}
	db = *(*int32)(unsafe.Add(a, uint32(d)+12))
	if db != 25542640 {
		goto aw
	}
ax:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+92))
	if dc == 25542640 {
		goto t
	}
	m.StepsLeft = b - 1
	Fn1062(m, dc)
	a = m.M
	b = m.StepsLeft
t:
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(d)+140)))
	if gf != 1 {
		goto u
	}
	dd = *(*int32)(unsafe.Add(a, uint32(d)+144))
	if dd != 25542640 {
		goto ay
	}
az:
	de = *(*int32)(unsafe.Add(a, uint32(d)+224))
	if de == 25542640 {
		goto u
	}
	m.StepsLeft = b - 1
	Fn1062(m, de)
	a = m.M
	b = m.StepsLeft
u:
	m.G0 = d + 272
	m.StepsLeft = b
	return ar
q:
	goto U
g:
	dt = *(*int32)(unsafe.Add(a, uint32(S+H<<2)))
	aY = dt
	goto q
T:
	if 4 <= uint32(H) {
		goto e
	}
	S = 25888364
	goto g
S:
	if 4 <= uint32(H) {
		goto e
	}
	S = 25888348
	goto g
R:
	if 4 <= uint32(H) {
		goto e
	}
	S = 25888332
	goto g
Q:
	if 4 <= uint32(H) {
		goto e
	}
	S = 25888316
	goto g
V:
	m.StepsLeft = b - 1
	c = Fn1061(m, 716)
	a = m.M
	b = m.StepsLeft
	if c == 0 {
		ar = B
		goto h
	}
	a1 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	dC = *(*int32)(unsafe.Add(a, uint32(a1)))
	dD = *(*int32)(unsafe.Add(a, uint32(dC)+40))
	m.StepsLeft = b - 1
	dE = m.T0[dD].(func(*base.Module, int32) int32)(m, a1)
	a = m.M
	b = m.StepsLeft
	dF = dE ^ 1
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	C = *(*int32)(unsafe.Add(a, uint32(l0)+32))
	dH = m.G0
	e = dH - 304
	m.G0 = e
	*(*int64)(unsafe.Add(a, uint32(c)+128)) = 20
	dI = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+4)) = uint8(dI)
	*(*int32)(unsafe.Add(a, uint32(c))) = 25886936
	i = c + 4
	dJ = m.G0
	I = dJ - 144
	m.G0 = I
	if i == f {
		goto v
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(i))))
	if dK == 1 {
		goto aA
	}
aB:
	dM = *(*int32)(unsafe.Add(a, uint32(f)+8))
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if a4 != 0 {
		goto aC
	}
	q = 40
aD:
	T = q << 1
	if 41 <= q {
		goto aE
	}
	a6 = 0
	if T == a6 {
		bb = a6
		goto aF
	}
	dO = *(*int32)(unsafe.Add(a, uint32(f)+4))
	if a4 != 0 {
		goto aG
	}
	a7 = d + 144
aH:
	a9 = c + 8
	ba = a7
aI:
	if T != 0 {
		goto aJ
	}
aK:
	bb = base.B2i32(40 < q)
aF:
	if q != 0 {
		goto aL
	}
aM:
	dV = *(*int32)(unsafe.Add(a, uint32(f)+124))
	*(*int32)(unsafe.Add(a, uint32(i)+124)) = dV
	dW = *(*int32)(unsafe.Add(a, uint32(f)+128))
	*(*int32)(unsafe.Add(a, uint32(i)+128)) = dW
v:
	m.G0 = I + 144
	*(*int64)(unsafe.Add(a, uint32(c)+260)) = 20
	dX = 0
	*(*uint8)(unsafe.Add(a, uint32(c)+136)) = uint8(dX)
	j = c + 136
	dY = m.G0
	J = dY - 144
	m.G0 = J
	if j == g {
		goto w
	}
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(j))))
	if dZ == 1 {
		goto aN
	}
aO:
	d1 = *(*int32)(unsafe.Add(a, uint32(g)+8))
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if bg != 0 {
		goto aP
	}
	r = 40
aQ:
	V = r << 1
	if 41 <= r {
		goto aR
	}
	bi = 0
	if V == bi {
		bn = bi
		goto aS
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if bg != 0 {
		goto aT
	}
	bj = d + 12
aU:
	bl = c + 140
	bm = bj
aV:
	if V != 0 {
		goto aW
	}
aX:
	bn = base.B2i32(40 < r)
aS:
	if r != 0 {
		goto aY
	}
aZ:
	ea = *(*int32)(unsafe.Add(a, uint32(g)+124))
	*(*int32)(unsafe.Add(a, uint32(j)+124)) = ea
	eb = *(*int32)(unsafe.Add(a, uint32(g)+128))
	*(*int32)(unsafe.Add(a, uint32(j)+128)) = eb
w:
	m.G0 = J + 144
	X = 0
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = X
	*(*uint8)(unsafe.Add(a, uint32(c)+269)) = uint8(dG)
	*(*uint8)(unsafe.Add(a, uint32(c)+268)) = uint8(dF)
	F = 0
	*(*int64)(unsafe.Add(a, uint32(c)+308)) = F
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(X)
	dg = 4294967321
	*(*int64)(unsafe.Add(a, uint32(c)+296)) = dg
	*(*int32)(unsafe.Add(a, uint32(c)+292)) = c + 336
	bq = 25808120
	*(*int32)(unsafe.Add(a, uint32(c)+288)) = bq
	br = 25808064
	*(*int32)(unsafe.Add(a, uint32(c)+284)) = br
	*(*int32)(unsafe.Add(a, uint32(c))) = 25886840
	*(*int64)(unsafe.Add(a, uint32(c)+316)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+324)) = F
	*(*uint8)(unsafe.Add(a, uint32(c)+520)) = uint8(X)
	*(*int64)(unsafe.Add(a, uint32(c)+512)) = dg
	*(*int32)(unsafe.Add(a, uint32(c)+508)) = c + 552
	*(*int32)(unsafe.Add(a, uint32(c)+504)) = bq
	*(*int32)(unsafe.Add(a, uint32(c)+500)) = br
	bs = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+440)) = uint16(bs)
	bt = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+436)) = bt
	dh = 4785074604081152
	*(*int64)(unsafe.Add(a, uint32(c)+332)) = dh
	*(*int64)(unsafe.Add(a, uint32(c)+540)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+532)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+524)) = F
	*(*int64)(unsafe.Add(a, uint32(c)+548)) = dh
	*(*int32)(unsafe.Add(a, uint32(c)+652)) = bt
	*(*uint16)(unsafe.Add(a, uint32(c)+656)) = uint16(bs)
	bu = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if bu <= X {
		goto x
	}
	ec = *(*int32)(unsafe.Add(a, uint32(f)+124))
	ed = *(*int32)(unsafe.Add(a, uint32(f)+84))
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ee != 0 {
		goto a0
	}
	bv = d + 224
a1:
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ec+bv+bu-1))))
	if ef != 39 {
		goto x
	}
	D = *(*int32)(unsafe.Add(a, uint32(f)+128))
	if D == 0 {
		s = -1
		goto y
	}
	eg = *(*int32)(unsafe.Add(a, uint32(f)+124))
	eh = *(*int32)(unsafe.Add(a, uint32(f)+4))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if ei != 0 {
		goto a2
	}
	bw = d + 144
a3:
	K = eg<<1 + bw
	bx = 1
	au = D - bx
	by = int32(*(*uint16)(unsafe.Add(a, uint32(K+au<<(uint(bx)%32)))))
	if base.B2i32(by&64512 != 56320)|base.B2i32(D < 2) == 0 {
		goto a4
	}
	Y = au
	n = by
a5:
	if n&63488 != 55296 {
		E = n
		goto c
	}
	if n&1024 == 0 {
		goto a6
	}
	if Y <= 0 {
		E = n
		goto c
	}
	bB = int32(*(*uint16)(unsafe.Add(a, uint32(K+Y<<1-2))))
	if bB&64512 != 55296 {
		E = n
		goto c
	}
	E = n + bB<<10 - 56613888
c:
	s = E
y:
	bC = e + 152
	aw = 0
	m.StepsLeft = b - 1
	Fn9757(m, bC, C, aw, aw, l1)
	a = m.M
	b = m.StepsLeft
	bD = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if bD == aw {
		goto a7
	}
	ay = bD
a8:
	el = *(*int32)(unsafe.Add(a, uint32(ay)))
	em = *(*int32)(unsafe.Add(a, uint32(el)+8))
	m.StepsLeft = b - 1
	en = m.T0[em].(func(*base.Module, int32, int32) int32)(m, ay, s)
	a = m.M
	b = m.StepsLeft
	bJ = en
a9:
	if bJ == 0 {
		goto z
	}
	aB = 0
	m.StepsLeft = b - 1
	Fn9757(m, e, C, 1, aB, l1)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	er = Fn8670(m, c+284, e, aB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	es = Fn8674(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	et = Fn8705(m, er)
	a = m.M
	b = m.StepsLeft
	eu = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(eu)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	ev = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ev <= aB {
		goto ba
	}
	bK = 1860
bb:
	bL = 0
	m.StepsLeft = b - 1
	w = Fn8750(m, e, C+bK, bL)
	a = m.M
	b = m.StepsLeft
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(c)+440)))
	if ew&4 == bL {
		goto i
	}
	ex = *(*int32)(unsafe.Add(a, uint32(c)+452))
	bM = ex - 4
	ey = *(*int32)(unsafe.Add(a, uint32(bM)))
	bN = ey - 1
	*(*int32)(unsafe.Add(a, uint32(bM))) = bN
	if bN != 0 {
		goto i
	}
	ez = *(*int32)(unsafe.Add(a, uint32(c)+452))
	bO = ez - 4
	if bO == 25542640 {
		goto i
	}
	m.StepsLeft = b - 1
	Fn1062(m, bO)
	a = m.M
	b = m.StepsLeft
i:
	aC = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+440)) = uint16(aC)
	aD = base.I32_extend16_s(aC)
	if aC&2 != 0 {
		goto bc
	}
	gg = *(*int64)(unsafe.Add(a, uint32(w)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = gg
	if 0 <= aD {
		goto a
	}
	eD = *(*int32)(unsafe.Add(a, uint32(w)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+444)) = eD
a:
	m.StepsLeft = b - 1
	eR = Fn8674(m, e+152)
	a = m.M
	b = m.StepsLeft
bd:
	b2 = *(*int32)(unsafe.Add(a, uint32(g)+128))
	if b2 <= 0 {
		goto A
	}
	b3 = *(*int32)(unsafe.Add(a, uint32(g)+124))
	eS = *(*int32)(unsafe.Add(a, uint32(g)+84))
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if b4 != 0 {
		goto be
	}
	b5 = d + 92
bf:
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(b3+b5))))
	if eT != 39 {
		goto A
	}
	b6 = 1
	eU = *(*int32)(unsafe.Add(a, uint32(g)+4))
	if b4 != 0 {
		goto bg
	}
	b7 = d + 12
bh:
	b8 = b3<<(uint(b6)%32) + b7
	L = int32(*(*uint16)(unsafe.Add(a, uint32(b8))))
	if base.B2i32(b2 == b6)|base.B2i32(L&63488 != 55296)|L&1024 != 0 {
		t = L
		goto B
	}
	b9 = int32(*(*uint16)(unsafe.Add(a, uint32(b8)+2)))
	if b9&64512 != 56320 {
		t = L
		goto B
	}
	t = L<<10 + b9 - 56613888
B:
	ca = e + 152
	cb = 0
	m.StepsLeft = b - 1
	Fn9757(m, ca, C, cb, 1, l1)
	a = m.M
	b = m.StepsLeft
	cc = *(*int32)(unsafe.Add(a, uint32(e)+176))
	if cc == cb {
		goto bi
	}
	aJ = cc
bj:
	eV = *(*int32)(unsafe.Add(a, uint32(aJ)))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)+8))
	m.StepsLeft = b - 1
	eX = m.T0[eW].(func(*base.Module, int32, int32) int32)(m, aJ, t)
	a = m.M
	b = m.StepsLeft
	ci = eX
bk:
	if ci == 0 {
		goto C
	}
	cj = 1
	m.StepsLeft = b - 1
	Fn9757(m, e, C, cj, cj, l1)
	a = m.M
	b = m.StepsLeft
	ck = 0
	m.StepsLeft = b - 1
	e1 = Fn8670(m, c+500, e, ck)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e2 = Fn8674(m, e)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	e3 = Fn8705(m, e1)
	a = m.M
	b = m.StepsLeft
	e4 = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+4)) = uint16(e4)
	*(*int32)(unsafe.Add(a, uint32(e))) = 25837860
	e5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if e5 <= ck {
		goto bl
	}
	cl = 1860
bm:
	cm = 0
	m.StepsLeft = b - 1
	y = Fn8750(m, e, C+cl, cm)
	a = m.M
	b = m.StepsLeft
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+656)))
	if e6&4 == cm {
		goto j
	}
	e7 = *(*int32)(unsafe.Add(a, uint32(c)+668))
	cn = e7 - 4
	e8 = *(*int32)(unsafe.Add(a, uint32(cn)))
	co = e8 - 1
	*(*int32)(unsafe.Add(a, uint32(cn))) = co
	if co != 0 {
		goto j
	}
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+668))
	cp = e9 - 4
	if cp == 25542640 {
		goto j
	}
	m.StepsLeft = b - 1
	Fn1062(m, cp)
	a = m.M
	b = m.StepsLeft
j:
	aM = int32(*(*uint16)(unsafe.Add(a, uint32(e)+4)))
	*(*uint16)(unsafe.Add(a, uint32(c)+656)) = uint16(aM)
	aN = base.I32_extend16_s(aM)
	if aM&2 != 0 {
		goto bn
	}
	gh = *(*int64)(unsafe.Add(a, uint32(y)+12))
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = gh
	if 0 <= aN {
		goto b
	}
	fd = *(*int32)(unsafe.Add(a, uint32(y)+8))
	*(*int32)(unsafe.Add(a, uint32(c)+660)) = fd
b:
	m.StepsLeft = b - 1
	fr = Fn8674(m, e+152)
	a = m.M
	b = m.StepsLeft
bo:
	m.G0 = e + 304
	ar = c
	goto h
aA:
	a2 = *(*int32)(unsafe.Add(a, uint32(i)+4))
	if a2 != 25542640 {
		goto bp
	}
bq:
	a3 = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if a3 != 25542640 {
		goto br
	}
bs:
	dL = 0
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(dL)
	goto aB
bp:
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	goto bq
br:
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
	goto bs
aC:
	q = dM
	goto aD
bt:
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = q
	dP = 1
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(dP)
	*(*int32)(unsafe.Add(a, uint32(i)+88)) = q
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = U
	*(*int32)(unsafe.Add(a, uint32(i)+84)) = as
	dQ = *(*int32)(unsafe.Add(a, uint32(f)+4))
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dR != 0 {
		goto bu
	}
	a8 = d + 144
bv:
	a9 = U
	ba = a8
	goto aI
aE:
	m.StepsLeft = b - 1
	U = Fn1061(m, T)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	as = Fn1061(m, q)
	a = m.M
	b = m.StepsLeft
	if as != 0 {
		goto bw
	}
	a5 = 0
bx:
	if a5 != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, as)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(I)+136)) = 20
	dN = 0
	*(*uint8)(unsafe.Add(a, uint32(I)+12)) = uint8(dN)
	m.StepsLeft = b - 1
	Fn9497(m, i, I+12)
	a = m.M
	b = m.StepsLeft
	goto v
bw:
	a5 = U
	goto bx
aG:
	a7 = dO
	goto aH
bu:
	a8 = dQ
	goto bv
aJ:
	base.MemoryCopy(m, a9, ba, T)
	goto aK
aL:
	dS = *(*int32)(unsafe.Add(a, uint32(i)+84))
	if bb != 0 {
		goto by
	}
	bc = c + 88
bz:
	dT = *(*int32)(unsafe.Add(a, uint32(f)+84))
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(f))))
	if dU != 0 {
		goto bA
	}
	bd = d + 224
bB:
	base.MemoryCopy(m, bc, bd, q)
	goto aM
by:
	bc = dS
	goto bz
bA:
	bd = dT
	goto bB
aN:
	be = *(*int32)(unsafe.Add(a, uint32(j)+4))
	if be != 25542640 {
		goto bC
	}
bD:
	bf = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if bf != 25542640 {
		goto bE
	}
bF:
	d0 = 0
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(d0)
	goto aO
bC:
	m.StepsLeft = b - 1
	Fn1062(m, be)
	a = m.M
	b = m.StepsLeft
	goto bD
bE:
	m.StepsLeft = b - 1
	Fn1062(m, bf)
	a = m.M
	b = m.StepsLeft
	goto bF
aP:
	r = d1
	goto aQ
bG:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = r
	d4 = 1
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(d4)
	*(*int32)(unsafe.Add(a, uint32(j)+88)) = r
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = W
	*(*int32)(unsafe.Add(a, uint32(j)+84)) = at
	d5 = *(*int32)(unsafe.Add(a, uint32(g)+4))
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if d6 != 0 {
		goto bH
	}
	bk = d + 12
bI:
	bl = W
	bm = bk
	goto aV
aR:
	m.StepsLeft = b - 1
	W = Fn1061(m, V)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	at = Fn1061(m, r)
	a = m.M
	b = m.StepsLeft
	if at != 0 {
		goto bJ
	}
	bh = 0
bK:
	if bh != 0 {
		goto bG
	}
	m.StepsLeft = b - 1
	Fn1062(m, W)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, at)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(J)+136)) = 20
	d2 = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+12)) = uint8(d2)
	m.StepsLeft = b - 1
	Fn9497(m, j, J+12)
	a = m.M
	b = m.StepsLeft
	goto w
bJ:
	bh = W
	goto bK
aT:
	bj = d3
	goto aU
bH:
	bk = d5
	goto bI
aW:
	base.MemoryCopy(m, bl, bm, V)
	goto aX
aY:
	d7 = *(*int32)(unsafe.Add(a, uint32(j)+84))
	if bn != 0 {
		goto bL
	}
	bo = c + 220
bM:
	d8 = *(*int32)(unsafe.Add(a, uint32(g)+84))
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(g))))
	if d9 != 0 {
		goto bN
	}
	bp = d + 92
bO:
	base.MemoryCopy(m, bo, bp, r)
	goto aZ
bL:
	bo = d7
	goto bM
bN:
	bp = d8
	goto bO
x:
	aH = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+440)) = uint16(aH)
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(aH)
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = aH
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = 0
	goto bd
a0:
	bv = ed
	goto a1
a2:
	bw = eh
	goto a3
a4:
	ej = int32(*(*uint16)(unsafe.Add(a, uint32(K+D<<1-4))))
	if ej&64512 == 55296 {
		goto bP
	}
	av = au
bQ:
	ek = int32(*(*uint16)(unsafe.Add(a, uint32(K+av<<1))))
	Y = av
	n = ek
	goto a5
bP:
	av = D - 2
	goto bQ
a6:
	bz = Y + 1
	if D == bz {
		E = n
		goto c
	}
	bA = int32(*(*uint16)(unsafe.Add(a, uint32(K+bz<<1))))
	if bA&64512 != 56320 {
		E = n
		goto c
	}
	s = n<<10 + bA - 56613888
	goto y
z:
	eE = *(*int32)(unsafe.Add(a, uint32(c)+308))
	eF = *(*int32)(unsafe.Add(a, uint32(c)+332))
	if eE|eF != 0 {
		goto D
	}
	eG = *(*int32)(unsafe.Add(a, uint32(c)+292))
	*(*int32)(unsafe.Add(a, uint32(eG))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(c)+300)) = 1
	aE = *(*int32)(unsafe.Add(a, uint32(c)+320))
	if aE != 0 {
		goto bR
	}
bS:
	x = *(*int32)(unsafe.Add(a, uint32(c)+328))
	if x == 0 {
		goto D
	}
	eH = *(*int32)(unsafe.Add(a, uint32(x)+16))
	if eH == 0 {
		goto E
	}
	bT = *(*int32)(unsafe.Add(a, uint32(x)+4))
	if bT <= 0 {
		goto E
	}
	bU = 0
	bV = bU
	aF = bU
	bW = bT
bT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eI = *(*int32)(unsafe.Add(a, uint32(x)+12))
	bX = *(*int32)(unsafe.Add(a, uint32(eI+aF)))
	if bX != 0 {
		goto bU
	}
	aG = bW
bV:
	bY = bV + 1
	if bY < aG {
		bV = bY
		aF = aF + 4
		bW = aG
		goto bT
	}
E:
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = 0
D:
	eL = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+304)) = uint8(eL)
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+440)))
	if eM&4 == 0 {
		goto k
	}
	eN = *(*int32)(unsafe.Add(a, uint32(c)+452))
	bZ = eN - 4
	eO = *(*int32)(unsafe.Add(a, uint32(bZ)))
	b0 = eO - 1
	*(*int32)(unsafe.Add(a, uint32(bZ))) = b0
	if b0 != 0 {
		goto k
	}
	eP = *(*int32)(unsafe.Add(a, uint32(c)+452))
	b1 = eP - 4
	if b1 == 25542640 {
		goto k
	}
	m.StepsLeft = b - 1
	Fn1062(m, b1)
	a = m.M
	b = m.StepsLeft
k:
	eQ = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+440)) = uint16(eQ)
	*(*int64)(unsafe.Add(a, uint32(c)+448)) = 0
	goto a
bW:
	if 1114111 < s {
		goto z
	}
	az = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	eo = *(*int32)(unsafe.Add(a, uint32(az)))
	if s < eo {
		af = B
		goto l
	}
	aa = *(*int32)(unsafe.Add(a, uint32(Z)+16))
	ab = aa - 1
	bF = 2
	if base.B2i32(aa == bF)|base.B2i32(aa < bF) != 0 {
		af = ab
		goto l
	}
	ep = *(*int32)(unsafe.Add(a, uint32(az+aa<<2-8)))
	if ep <= s {
		af = ab
		goto l
	}
	bG = 0
	ac = int32(uint32(ab) >> 1)
	bH = ab
bX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aA = *(*int32)(unsafe.Add(a, uint32(az+ac<<2)))
	eq = base.B2i32(s < aA)
	if s < aA {
		goto bY
	}
	ad = ac
bZ:
	if s < aA {
		goto b0
	}
	ae = bH
b1:
	bI = int32(uint32(ad+ae) >> 1)
	if ad != bI {
		bG = ad
		ac = bI
		bH = ae
		goto bX
	}
	af = ae
l:
	bJ = af & 1
	goto a9
a7:
	Z = bC
b2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ax = *(*int32)(unsafe.Add(a, uint32(Z)+48))
	if ax == 0 {
		goto bW
	}
	bE = *(*int32)(unsafe.Add(a, uint32(ax)+28))
	if bE == 0 {
		Z = ax + 4
		goto b2
	}
	ay = bE
	goto a8
bY:
	ad = bG
	goto bZ
b0:
	ae = ac
	goto b1
ba:
	bK = 2360
	goto bb
bc:
	if c+436 == w {
		goto F
	}
	bP = aD >> 5 << 1
	if bP == 0 {
		goto F
	}
	base.MemoryCopy(m, c+442, w+6, bP)
F:
	*(*int32)(unsafe.Add(a, uint32(w))) = 25837860
	if aD&4 == 0 {
		goto a
	}
	eA = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bQ = eA - 4
	eB = *(*int32)(unsafe.Add(a, uint32(bQ)))
	bR = eB - 1
	*(*int32)(unsafe.Add(a, uint32(bQ))) = bR
	if bR != 0 {
		goto a
	}
	eC = *(*int32)(unsafe.Add(a, uint32(w)+16))
	bS = eC - 4
	if bS == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, bS)
	a = m.M
	b = m.StepsLeft
	goto a
bR:
	if aE != 25542640 {
		goto b3
	}
b4:
	*(*int64)(unsafe.Add(a, uint32(c)+320)) = 0
	goto bS
b3:
	m.StepsLeft = b - 1
	Fn1062(m, aE)
	a = m.M
	b = m.StepsLeft
	goto b4
bU:
	eJ = *(*int32)(unsafe.Add(a, uint32(x)+16))
	m.StepsLeft = b - 1
	m.T0[eJ].(func(*base.Module, int32))(m, bX)
	a = m.M
	b = m.StepsLeft
	eK = *(*int32)(unsafe.Add(a, uint32(x)+4))
	aG = eK
	goto bV
A:
	fs = *(*int32)(unsafe.Add(a, uint32(c)+524))
	ft = *(*int32)(unsafe.Add(a, uint32(c)+548))
	if fs|ft != 0 {
		goto G
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+508))
	*(*int32)(unsafe.Add(a, uint32(fu))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = 1
	aR = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if aR != 0 {
		goto b5
	}
b6:
	A = *(*int32)(unsafe.Add(a, uint32(c)+544))
	if A == 0 {
		goto G
	}
	fv = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if fv == 0 {
		goto H
	}
	cD = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if cD <= 0 {
		goto H
	}
	cE = 0
	cF = cE
	cG = cD
	aS = cE
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fw = *(*int32)(unsafe.Add(a, uint32(A)+12))
	cH = *(*int32)(unsafe.Add(a, uint32(fw+aS)))
	if cH != 0 {
		goto b8
	}
	aT = cG
b9:
	cI = cF + 1
	if cI < aT {
		cF = cI
		cG = aT
		aS = aS + 4
		goto b7
	}
H:
	*(*int32)(unsafe.Add(a, uint32(A)+4)) = 0
G:
	fz = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+520)) = uint8(fz)
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+656)))
	if fA&4 == 0 {
		goto m
	}
	fB = *(*int32)(unsafe.Add(a, uint32(c)+668))
	cJ = fB - 4
	fC = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = fC - 1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	if cK != 0 {
		goto m
	}
	fD = *(*int32)(unsafe.Add(a, uint32(c)+668))
	cL = fD - 4
	if cL == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
m:
	fE = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+656)) = uint16(fE)
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = 0
	goto bo
be:
	b5 = eS
	goto bf
bg:
	b7 = eU
	goto bh
C:
	fe = *(*int32)(unsafe.Add(a, uint32(c)+524))
	ff = *(*int32)(unsafe.Add(a, uint32(c)+548))
	if fe|ff != 0 {
		goto I
	}
	fg = *(*int32)(unsafe.Add(a, uint32(c)+508))
	*(*int32)(unsafe.Add(a, uint32(fg))) = 1114112
	*(*int32)(unsafe.Add(a, uint32(c)+516)) = 1
	aO = *(*int32)(unsafe.Add(a, uint32(c)+536))
	if aO != 0 {
		goto ca
	}
cb:
	z = *(*int32)(unsafe.Add(a, uint32(c)+544))
	if z == 0 {
		goto I
	}
	fh = *(*int32)(unsafe.Add(a, uint32(z)+16))
	if fh == 0 {
		goto J
	}
	cu = *(*int32)(unsafe.Add(a, uint32(z)+4))
	if cu <= 0 {
		goto J
	}
	cv = 0
	cw = cv
	cx = cu
	aP = cv
cc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fi = *(*int32)(unsafe.Add(a, uint32(z)+12))
	cy = *(*int32)(unsafe.Add(a, uint32(fi+aP)))
	if cy != 0 {
		goto cd
	}
	aQ = cx
ce:
	cz = cw + 1
	if cz < aQ {
		cw = cz
		cx = aQ
		aP = aP + 4
		goto cc
	}
J:
	*(*int32)(unsafe.Add(a, uint32(z)+4)) = 0
I:
	fl = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+520)) = uint8(fl)
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+656)))
	if fm&4 == 0 {
		goto n
	}
	fn = *(*int32)(unsafe.Add(a, uint32(c)+668))
	cA = fn - 4
	fo = *(*int32)(unsafe.Add(a, uint32(cA)))
	cB = fo - 1
	*(*int32)(unsafe.Add(a, uint32(cA))) = cB
	if cB != 0 {
		goto n
	}
	fp = *(*int32)(unsafe.Add(a, uint32(c)+668))
	cC = fp - 4
	if cC == 25542640 {
		goto n
	}
	m.StepsLeft = b - 1
	Fn1062(m, cC)
	a = m.M
	b = m.StepsLeft
n:
	fq = 1
	*(*uint16)(unsafe.Add(a, uint32(c)+656)) = uint16(fq)
	*(*int64)(unsafe.Add(a, uint32(c)+664)) = 0
	goto b
cf:
	if 1114111 < t {
		goto C
	}
	aK = *(*int32)(unsafe.Add(a, uint32(ag)+8))
	eY = *(*int32)(unsafe.Add(a, uint32(aK)))
	if t < eY {
		am = 0
		goto o
	}
	ah = *(*int32)(unsafe.Add(a, uint32(ag)+16))
	ai = ah - 1
	ce = 2
	if base.B2i32(ah == ce)|base.B2i32(ah < ce) != 0 {
		am = ai
		goto o
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(aK+ah<<2-8)))
	if eZ <= t {
		am = ai
		goto o
	}
	cf = ai
	cg = 0
	aj = int32(uint32(ai) >> 1)
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK+aj<<2)))
	e0 = base.B2i32(t < aL)
	if t < aL {
		goto ch
	}
	ak = aj
ci:
	if t < aL {
		goto cj
	}
	al = cf
ck:
	ch = int32(uint32(ak+al) >> 1)
	if ak != ch {
		cf = al
		cg = ak
		aj = ch
		goto cg
	}
	am = al
o:
	ci = am & 1
	goto bk
bi:
	ag = ca
cl:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aI = *(*int32)(unsafe.Add(a, uint32(ag)+48))
	if aI == 0 {
		goto cf
	}
	cd = *(*int32)(unsafe.Add(a, uint32(aI)+28))
	if cd == 0 {
		ag = aI + 4
		goto cl
	}
	aJ = cd
	goto bj
ch:
	ak = cg
	goto ci
cj:
	al = aj
	goto ck
bl:
	cl = 2168
	goto bm
bn:
	if c+652 == y {
		goto K
	}
	cq = aN >> 5 << 1
	if cq == 0 {
		goto K
	}
	base.MemoryCopy(m, c+658, y+6, cq)
K:
	*(*int32)(unsafe.Add(a, uint32(y))) = 25837860
	if aN&4 == 0 {
		goto b
	}
	fa = *(*int32)(unsafe.Add(a, uint32(y)+16))
	cr = fa - 4
	fb = *(*int32)(unsafe.Add(a, uint32(cr)))
	cs = fb - 1
	*(*int32)(unsafe.Add(a, uint32(cr))) = cs
	if cs != 0 {
		goto b
	}
	fc = *(*int32)(unsafe.Add(a, uint32(y)+16))
	ct = fc - 4
	if ct == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, ct)
	a = m.M
	b = m.StepsLeft
	goto b
ca:
	if aO != 25542640 {
		goto cm
	}
cn:
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = 0
	goto cb
cm:
	m.StepsLeft = b - 1
	Fn1062(m, aO)
	a = m.M
	b = m.StepsLeft
	goto cn
cd:
	fj = *(*int32)(unsafe.Add(a, uint32(z)+16))
	m.StepsLeft = b - 1
	m.T0[fj].(func(*base.Module, int32))(m, cy)
	a = m.M
	b = m.StepsLeft
	fk = *(*int32)(unsafe.Add(a, uint32(z)+4))
	aQ = fk
	goto ce
b5:
	if aR != 25542640 {
		goto co
	}
cp:
	*(*int64)(unsafe.Add(a, uint32(c)+536)) = 0
	goto b6
co:
	m.StepsLeft = b - 1
	Fn1062(m, aR)
	a = m.M
	b = m.StepsLeft
	goto cp
b8:
	fx = *(*int32)(unsafe.Add(a, uint32(A)+16))
	m.StepsLeft = b - 1
	m.T0[fx].(func(*base.Module, int32))(m, cH)
	a = m.M
	b = m.StepsLeft
	fy = *(*int32)(unsafe.Add(a, uint32(A)+4))
	aT = fy
	goto b9
W:
	cN = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if cN != 25542640 {
		goto cq
	}
cr:
	cO = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if cO != 25542640 {
		goto cs
	}
ct:
	fM = 0
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(fM)
	goto X
cq:
	m.StepsLeft = b - 1
	Fn1062(m, cN)
	a = m.M
	b = m.StepsLeft
	goto cr
cs:
	m.StepsLeft = b - 1
	Fn1062(m, cO)
	a = m.M
	b = m.StepsLeft
	goto ct
Y:
	u = fN
	goto Z
cu:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = u
	fQ = 1
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(fQ)
	*(*int32)(unsafe.Add(a, uint32(k)+88)) = u
	*(*int32)(unsafe.Add(a, uint32(k)+4)) = ao
	*(*int32)(unsafe.Add(a, uint32(k)+84)) = aU
	fR = *(*int32)(unsafe.Add(a, uint32(o)+4))
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if fS != 0 {
		goto cv
	}
	cT = d + 144
cw:
	cU = ao
	cV = cT
	goto ae
aa:
	m.StepsLeft = b - 1
	ao = Fn1061(m, an)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aU = Fn1061(m, u)
	a = m.M
	b = m.StepsLeft
	if aU != 0 {
		goto cx
	}
	cQ = 0
cy:
	if cQ != 0 {
		goto cu
	}
	m.StepsLeft = b - 1
	Fn1062(m, ao)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aU)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(N)+136)) = 20
	fO = 0
	*(*uint8)(unsafe.Add(a, uint32(N)+12)) = uint8(fO)
	m.StepsLeft = b - 1
	Fn9497(m, k, N+12)
	a = m.M
	b = m.StepsLeft
	goto r
cx:
	cQ = ao
	goto cy
ac:
	cS = fP
	goto ad
cv:
	cT = fR
	goto cw
af:
	base.MemoryCopy(m, cU, cV, an)
	goto ag
ah:
	fT = *(*int32)(unsafe.Add(a, uint32(k)+84))
	if cW != 0 {
		goto cz
	}
	cX = h + 88
cA:
	fU = *(*int32)(unsafe.Add(a, uint32(o)+84))
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	if fV != 0 {
		goto cB
	}
	cY = d + 224
cC:
	base.MemoryCopy(m, cX, cY, u)
	goto ai
cz:
	cX = fT
	goto cA
cB:
	cY = fU
	goto cC
aj:
	cZ = *(*int32)(unsafe.Add(a, uint32(l)+4))
	if cZ != 25542640 {
		goto cD
	}
cE:
	c0 = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if c0 != 25542640 {
		goto cF
	}
cG:
	f1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(f1)
	goto ak
cD:
	m.StepsLeft = b - 1
	Fn1062(m, cZ)
	a = m.M
	b = m.StepsLeft
	goto cE
cF:
	m.StepsLeft = b - 1
	Fn1062(m, c0)
	a = m.M
	b = m.StepsLeft
	goto cG
al:
	v = f2
	goto am
cH:
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = v
	f5 = 1
	*(*uint8)(unsafe.Add(a, uint32(l))) = uint8(f5)
	*(*int32)(unsafe.Add(a, uint32(l)+88)) = v
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = aq
	*(*int32)(unsafe.Add(a, uint32(l)+84)) = aV
	f6 = *(*int32)(unsafe.Add(a, uint32(p)+4))
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if f7 != 0 {
		goto cI
	}
	c5 = d + 12
cJ:
	c6 = aq
	c7 = c5
	goto ar
an:
	m.StepsLeft = b - 1
	aq = Fn1061(m, ap)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	aV = Fn1061(m, v)
	a = m.M
	b = m.StepsLeft
	if aV != 0 {
		goto cK
	}
	c2 = 0
cL:
	if c2 != 0 {
		goto cH
	}
	m.StepsLeft = b - 1
	Fn1062(m, aq)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn1062(m, aV)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(O)+136)) = 20
	f3 = 0
	*(*uint8)(unsafe.Add(a, uint32(O)+12)) = uint8(f3)
	m.StepsLeft = b - 1
	Fn9497(m, l, O+12)
	a = m.M
	b = m.StepsLeft
	goto s
cK:
	c2 = aq
	goto cL
ap:
	c4 = f4
	goto aq
cI:
	c5 = f6
	goto cJ
as:
	base.MemoryCopy(m, c6, c7, ap)
	goto at
au:
	f8 = *(*int32)(unsafe.Add(a, uint32(l)+84))
	if c8 != 0 {
		goto cM
	}
	c9 = h + 220
cN:
	f9 = *(*int32)(unsafe.Add(a, uint32(p)+84))
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	if ga != 0 {
		goto cO
	}
	da = d + 92
cP:
	base.MemoryCopy(m, c9, da, v)
	goto av
cM:
	c9 = f8
	goto cN
cO:
	da = f9
	goto cP
aw:
	m.StepsLeft = b - 1
	Fn1062(m, db)
	a = m.M
	b = m.StepsLeft
	goto ax
ay:
	m.StepsLeft = b - 1
	Fn1062(m, dd)
	a = m.M
	b = m.StepsLeft
	goto az
}
func Fn10655(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bn, dG, p, dH, u, bo, dI, bp, dJ, dK, f, ak, al, bq, am, an int32
	var P, br, ao, dL, dM, B, dN, dO, dP, dQ, dR, bs, bt, k, dS, C int32
	var d, dT, c, Q, bu, bv, bw, bx, dU, ap, by, dV, dW, g, aq, ar int32
	var bz, as, at, R, bA, au, dX, dY, av, bB, aw, dZ, ax, d0, d1, bC int32
	var d2, bD, bE, d3, d4, d5, bF, bG, ay, az, aA, bH, o, d6, bI, bJ int32
	var d7, aB, bK, d8, bL, d9, ea, bM, bN, bO, eb, S, bP, ec, aC, bQ int32
	var ed, bR, ee, ef, bS, bT, bU, eg, bV, T, eh, bW, aD, bX, U, bY int32
	var bZ, ei, ej, b0, b1, ek, aE, el, em, aF, en, eo, ep, eq, e, er int32
	var b2, es, V, b3, et, aG, aH, eu, D, aI, b4, aJ, b5, ev, aK, b6 int32
	var b7, W, v, aL, b8, ew, ex, h, aM, aN, b9, aO, aP, X, ca, aQ int32
	var ey, ez, aR, eA, aS, eB, eC, aT, eD, eE, eF, eG, cb, eH, eI, i int32
	var aU, aV, cc, aW, aX, Y, cd, aY, eJ, eK, Z, eL, eM, aa, l, ce int32
	var cf, eN, eO, cg, ch, ci, cj, ab, ck, eP, eQ, eR, cl, cm, aZ, cn int32
	var j, eS, q, a0, eT, a1, co, cp, eU, eV, eW, cq, E, a2, cr, a3 int32
	var cs, ct, cu, a4, cv, eX, eY, eZ, e0, cw, e1, e2, cx, e3, cy, e4 int32
	var cz, e5, cA, cB, F, a5, cC, a6, cD, cE, cF, a7, cG, e6, e7, e8 int32
	var e9, G, fa, r, fb, fc, a8, fd, cH, cI, ac, ad, fe, ff, cJ, fg int32
	var cK, fh, cL, s, a9, cM, fi, cN, ae, cO, H, fj, fk, cP, fl, cQ int32
	var fm, cR, fn, fo, fp, fq, cS, fr, cT, fs, cU, ft, fu, cV, fv, cW int32
	var fw, cX, ba, fx, fy, cY, cZ, n, fz, c0, c1, c2, bb, c3, c4, c5 int32
	var bc, c6, bd, c7, be, c8, c9, w, x, af, da, db, dc, bf, dd, de int32
	var bg, ag, df, bh, ah, ai, bi, dg, dh, di, dj, fA, t, fB, dk, I int32
	var fC, fD, fE, fF, dl, J, dm, y, K, fG, fH, dn, z, fI, do, fJ int32
	var dp, L, N, A, fK, dq, bj, O, dr, ds, dt, fL, aj, bk, du, fM int32
	var fN, dv, dw, dx, dy, bl, dz, fO, fP, bm int32
	var dA, dB, fQ, dC, fR, fS, fT, fU, dD, fV, fW, fX, dE, fY, fZ, f0 int64
	var dF, f1 int64
	var f2 float64
	_, _, _, _ = d0, eb, eg, fI
	bn = 0
	dG = m.G0
	p = dG - 32
	m.G0 = p
	dH = *(*int32)(unsafe.Add(a, uint32(l1)))
	if bn < dH {
		bm = bn
		goto i
	}
	m.StepsLeft = b - 1
	u = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if u == 0 {
		goto O
	}
	bo = 0
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = bo
	*(*int32)(unsafe.Add(a, uint32(u))) = 25907272
	dI = int32(*(*uint8)(unsafe.Add(a, _consts[78])))
	if dI == bo {
		goto P
	}
Q:
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	switch dQ {
	case 0:
		k = 8637602
		goto j
	case 1:
		goto R
	case 2:
		goto S
	default:
	}
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
i:
	m.G0 = p + 32
	m.StepsLeft = b
	return bm
t:
	bm = 0
	goto i
O:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto t
k:
	fO = *(*int32)(unsafe.Add(a, uint32(u)))
	fP = *(*int32)(unsafe.Add(a, uint32(fO)+4))
	m.StepsLeft = b - 1
	m.T0[fP].(func(*base.Module, int32))(m, u)
	a = m.M
	b = m.StepsLeft
	goto t
P:
	bp = 0
	dJ = 4
	dK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dK <= bp {
		goto T
	}
U:
	B = 0
u:
	*(*int32)(unsafe.Add(a, _consts[79])) = B
	dN = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dN {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(B)+20)) = 6418
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = 6414
	*(*int32)(unsafe.Add(a, _consts[63])) = 1363
	*(*int32)(unsafe.Add(a, _consts[80])) = 6419
	dO = 1
	*(*uint8)(unsafe.Add(a, _consts[78])) = uint8(dO)
	dP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < dP {
		goto k
	}
	goto Q
T:
	m.StepsLeft = b - 1
	f = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if f == 0 {
		goto V
	}
	*(*int64)(unsafe.Add(a, uint32(f)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = bp
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = 4738
	*(*int32)(unsafe.Add(a, uint32(f)+4)) = 4737
	*(*uint8)(unsafe.Add(a, uint32(f)+48)) = uint8(dJ)
	*(*int64)(unsafe.Add(a, uint32(f)+40)) = 1056964608
	ak = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(f)+28)) = ak
	al = ak * 12
	if al == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	am = Fn1061(m, al)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(f))) = am
	if am == 0 {
		goto X
	}
	an = am
Y:
	P = an
Z:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(P))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(P+8))) = 0
	br = P + 12
	if uint32(br) < uint32(al+an) {
		P = br
		goto Z
	}
	ao = 0
	*(*int32)(unsafe.Add(a, uint32(f)+36)) = ao
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = ao
	dL = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+49)) = uint8(dL)
	*(*int32)(unsafe.Add(a, uint32(f)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(ak), float32(0.5)))
	dM = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ao < dM {
		goto v
	}
	B = f
	goto u
V:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	B = 0
	goto u
v:
	m.StepsLeft = b - 1
	Fn1062(m, f)
	a = m.M
	b = m.StepsLeft
	goto U
X:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto v
W:
	bq = 25542640
	*(*int32)(unsafe.Add(a, uint32(f))) = bq
	an = bq
	goto Y
j:
	dS = *(*int32)(unsafe.Add(a, _consts[79]))
	m.StepsLeft = b - 1
	C = Fn8593(m, dS, k)
	a = m.M
	b = m.StepsLeft
	if C == 0 {
		goto aa
	}
	fE = *(*int32)(unsafe.Add(a, uint32(C)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+4)) = fE + 1
	fF = m.G0
	dl = 16
	J = fF - dl
	m.G0 = J
	m.StepsLeft = b - 1
	Fn913(m, J)
	a = m.M
	b = m.StepsLeft
	fW = *(*int64)(unsafe.Add(a, uint32(J)))
	fX = *(*int64)(unsafe.Add(a, uint32(J)+8))
	m.G0 = J + dl
	dE = 1000
	fY = base.I64_div_s(fX, dE)
	*(*float64)(unsafe.Add(a, uint32(C)+8)) = base.F64_convert_i64_s(fW*dE + fY)
	z = C
d:
	fI = 25958252
	do = *(*int32)(unsafe.Add(a, _consts[82]))
	*(*int32)(unsafe.Add(a, _consts[82])) = do + 1
	if 99 <= do {
		goto ab
	}
ac:
	if z == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(u)+4)) = z
	bm = u
	goto i
R:
	k = l0 + 19
	goto j
S:
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bs = *(*int32)(unsafe.Add(a, uint32(dR)+4))
	if bs != 0 {
		goto ad
	}
	bt = 8637602
ae:
	k = bt
	goto j
ad:
	bt = bs
	goto ae
e:
	fG = *(*int32)(unsafe.Add(a, uint32(d)))
	fH = *(*int32)(unsafe.Add(a, uint32(fG)+4))
	m.StepsLeft = b - 1
	m.T0[fH].(func(*base.Module, int32))(m, d)
	a = m.M
	b = m.StepsLeft
	dn = 0
	if base.B2i32(y == dn)|base.B2i32(y == 25542640) == dn {
		goto af
	}
ag:
	if K == 0 {
		goto ah
	}
	m.StepsLeft = b - 1
	Fn1062(m, K)
	a = m.M
	b = m.StepsLeft
	z = 0
	goto d
w:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	y = dm
	K = 0
	goto e
aa:
	m.StepsLeft = b - 1
	d = Fn1061(m, 240)
	a = m.M
	b = m.StepsLeft
	if d == 0 {
		*(*int32)(unsafe.Add(a, uint32(l1))) = 7
		z = 0
		goto d
	}
	dT = m.G0
	c = dT - 320
	m.G0 = c
	Q = 0
	*(*uint8)(unsafe.Add(a, uint32(d)+8)) = uint8(Q)
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(d))) = 25907180
	bu = d + 8
	bv = l0 + 4
	m.StepsLeft = b - 1
	Fn8478(m, bu, bv)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = Q
	dA = 0
	*(*int64)(unsafe.Add(a, uint32(d)+188)) = dA
	bw = 34
	*(*int32)(unsafe.Add(a, uint32(d)+128)) = bw
	bx = 25837860
	*(*int32)(unsafe.Add(a, uint32(d)+124)) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+60)) = bw
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = bx
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Q
	*(*int64)(unsafe.Add(a, uint32(d)+40)) = dA
	dU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if Q < dU {
		goto x
	}
	m.StepsLeft = b - 1
	ap = Fn1061(m, 4008)
	a = m.M
	b = m.StepsLeft
	if ap == 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = ap
	*(*int64)(unsafe.Add(a, uint32(ap))) = 0
	by = 4745
	dV = 4
	dW = *(*int32)(unsafe.Add(a, uint32(l1)))
	if dW <= 0 {
		goto aj
	}
ak:
	av = 0
y:
	*(*int32)(unsafe.Add(a, uint32(d)+196)) = av
x:
	dB = 0
	*(*int64)(unsafe.Add(a, uint32(d)+208)) = dB
	bB = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+204)) = uint8(bB)
	*(*int32)(unsafe.Add(a, uint32(d)+200)) = 25907660
	*(*int64)(unsafe.Add(a, uint32(d)+216)) = dB
	aw = 0
	*(*int32)(unsafe.Add(a, uint32(d)+236)) = aw
	*(*uint8)(unsafe.Add(a, uint32(d)+232)) = uint8(aw)
	*(*int32)(unsafe.Add(a, uint32(d)+228)) = 6415
	*(*uint8)(unsafe.Add(a, uint32(d)+224)) = uint8(bB)
	dZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aw < dZ {
		goto b
	}
	m.StepsLeft = b - 1
	ax = Fn1061(m, 8)
	a = m.M
	b = m.StepsLeft
	if ax != 0 {
		goto al
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
am:
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = ax
	d1 = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < d1 {
		goto b
	}
	bC = 25907188
	*(*int32)(unsafe.Add(a, uint32(c)+272)) = bC
	d2 = 104
	*(*uint16)(unsafe.Add(a, uint32(c)+260)) = uint16(d2)
	bD = 25837860
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+268)) = 4
	*(*int32)(unsafe.Add(a, uint32(c)+48)) = bC
	bE = 25907200
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = bE
	*(*int32)(unsafe.Add(a, uint32(c)+208)) = bE
	d3 = 296
	*(*uint16)(unsafe.Add(a, uint32(c)+196)) = uint16(d3)
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = bD
	*(*int32)(unsafe.Add(a, uint32(c)+204)) = 10
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = 0
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(bv))))
	switch d4 {
	case 0:
		ay = 8637602
		goto l
	case 1:
		goto an
	case 2:
		goto ao
	default:
	}
ap:
	m.StepsLeft = b - 1
	Fn10871(m, 8630079)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ai:
	*(*int32)(unsafe.Add(a, uint32(d)+192)) = 0
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto x
aj:
	m.StepsLeft = b - 1
	g = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if g == 0 {
		goto aq
	}
	*(*int64)(unsafe.Add(a, uint32(g)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = by
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = 4744
	*(*uint8)(unsafe.Add(a, uint32(g)+48)) = uint8(dV)
	*(*int64)(unsafe.Add(a, uint32(g)+40)) = 1056964608
	aq = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = aq
	ar = aq * 12
	if ar == 0 {
		goto ar
	}
	m.StepsLeft = b - 1
	as = Fn1061(m, ar)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(g))) = as
	if as == 0 {
		goto as
	}
	at = as
at:
	R = at
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(R))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(R+8))) = 0
	bA = R + 12
	if uint32(bA) < uint32(ar+at) {
		R = bA
		goto au
	}
	au = 0
	*(*int32)(unsafe.Add(a, uint32(g)+36)) = au
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = au
	dX = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+49)) = uint8(dX)
	*(*int32)(unsafe.Add(a, uint32(g)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(aq), float32(0.5)))
	dY = *(*int32)(unsafe.Add(a, uint32(l1)))
	if au < dY {
		goto z
	}
	av = g
	goto y
aq:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	av = 0
	goto y
z:
	m.StepsLeft = b - 1
	Fn1062(m, g)
	a = m.M
	b = m.StepsLeft
	goto ak
as:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto z
ar:
	bz = 25542640
	*(*int32)(unsafe.Add(a, uint32(g))) = bz
	at = bz
	goto at
b:
	m.G0 = c + 320
	ba = 0
	fx = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ba < fx {
		goto av
	}
	m.StepsLeft = b - 1
	fy = Fn1018(m, k)
	a = m.M
	b = m.StepsLeft
	cY = fy + 1
	if cY == 0 {
		n = 25542640
		goto A
	}
	m.StepsLeft = b - 1
	cZ = Fn1061(m, cY)
	a = m.M
	b = m.StepsLeft
	if cZ != 0 {
		n = cZ
		goto A
	}
	dm = 0
	goto w
al:
	m.StepsLeft = b - 1
	d0 = Fn10661(m, ax, l0, l1)
	a = m.M
	b = m.StepsLeft
	goto am
a:
	*(*int32)(unsafe.Add(a, uint32(c)+192)) = 25837860
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+196)))
	if fp&4 == 0 {
		goto m
	}
	fq = *(*int32)(unsafe.Add(a, uint32(c)+208))
	cS = fq - 4
	fr = *(*int32)(unsafe.Add(a, uint32(cS)))
	cT = fr - 1
	*(*int32)(unsafe.Add(a, uint32(cS))) = cT
	if cT != 0 {
		goto m
	}
	fs = *(*int32)(unsafe.Add(a, uint32(c)+208))
	cU = fs - 4
	if cU == 25542640 {
		goto m
	}
	m.StepsLeft = b - 1
	Fn1062(m, cU)
	a = m.M
	b = m.StepsLeft
m:
	*(*int32)(unsafe.Add(a, uint32(c)+256)) = 25837860
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(c)+260)))
	if ft&4 == 0 {
		goto b
	}
	fu = *(*int32)(unsafe.Add(a, uint32(c)+272))
	cV = fu - 4
	fv = *(*int32)(unsafe.Add(a, uint32(cV)))
	cW = fv - 1
	*(*int32)(unsafe.Add(a, uint32(cV))) = cW
	if cW != 0 {
		goto b
	}
	fw = *(*int32)(unsafe.Add(a, uint32(c)+272))
	cX = fw - 4
	if cX == 25542640 {
		goto b
	}
	m.StepsLeft = b - 1
	Fn1062(m, cX)
	a = m.M
	b = m.StepsLeft
	goto b
n:
	l = d + 236
	m.StepsLeft = b - 1
	ce = Fn1018(m, aa)
	a = m.M
	b = m.StepsLeft
	if ce == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = ce
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = aa
	fS = *(*int64)(unsafe.Add(a, uint32(c)+132))
	*(*int64)(unsafe.Add(a, uint32(c)+32)) = fS
	cB = c + 32
	F = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	if F == 0 {
		goto ax
	}
	a6 = *(*int32)(unsafe.Add(a, uint32(l)))
	cD = 0
	if base.B2i32(a6 == cD)|base.B2i32(a6 == 25542640) == cD {
		goto ay
	}
az:
	cE = F + 1
	if cE == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	a7 = Fn1061(m, cE)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = a7
	if a7 == 0 {
		goto B
	}
	cG = a7
aB:
	if F != 0 {
		goto aC
	}
aD:
	e7 = *(*int32)(unsafe.Add(a, uint32(l)))
	e8 = 0
	*(*uint8)(unsafe.Add(a, uint32(e7+F))) = uint8(e8)
B:
	e9 = *(*int32)(unsafe.Add(a, uint32(l)))
	if e9 != 0 {
		goto f
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	m.StepsLeft = b - 1
	Fn10644(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
aE:
	aa = d + 18
	goto n
l:
	az = 0
	aA = c + 188
	m.StepsLeft = b - 1
	bH = Fn8848(m, az, 8509199, ay, az, aA)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	o = Fn8850(m, bH, 25907220, bH, aA)
	a = m.M
	b = m.StepsLeft
	d6 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if az < d6 {
		goto o
	}
	bI = 0
	m.StepsLeft = b - 1
	bJ = Fn8849(m, o, 25907232, bI, aA)
	a = m.M
	b = m.StepsLeft
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if bI < d7 {
		goto C
	}
	aB = 0
aF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bK = aB + 2
	d8 = int32(*(*uint16)(unsafe.Add(a, uint32(aB+bJ))))
	if d8 != 0 {
		aB = bK
		goto aF
	}
	if bK-2 <= 0 {
		goto C
	}
	bL = int32(*(*uint16)(unsafe.Add(a, uint32(c)+260)))
	if bL&1 != 0 {
		goto aG
	}
	ea = *(*int32)(unsafe.Add(a, uint32(c)+264))
	bM = base.I32_extend16_s(bL)
	if bM < 0 {
		goto aH
	}
	bN = int32(uint32(bM&65504) >> 5)
aI:
	bO = bN
aJ:
	m.StepsLeft = b - 1
	eb = Fn8759(m, c+256, 0, bO, bJ, 0, -1)
	a = m.M
	b = m.StepsLeft
C:
	S = 0
	*(*int32)(unsafe.Add(a, uint32(c)+188)) = S
	m.StepsLeft = b - 1
	bP = Fn8849(m, o, 25907245, S, c+188)
	a = m.M
	b = m.StepsLeft
	ec = *(*int32)(unsafe.Add(a, uint32(c)+188))
	if S < ec {
		goto o
	}
	aC = S
aK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bQ = aC + 2
	ed = int32(*(*uint16)(unsafe.Add(a, uint32(aC+bP))))
	if ed != 0 {
		aC = bQ
		goto aK
	}
	if bQ-2 <= 0 {
		goto o
	}
	bR = int32(*(*uint16)(unsafe.Add(a, uint32(c)+196)))
	if bR&1 != 0 {
		goto aL
	}
	ef = *(*int32)(unsafe.Add(a, uint32(c)+200))
	bS = base.I32_extend16_s(bR)
	if bS < 0 {
		goto aM
	}
	bT = int32(uint32(bS&65504) >> 5)
aN:
	bU = bT
aO:
	m.StepsLeft = b - 1
	eg = Fn8759(m, c+192, 0, bU, bP, 0, -1)
	a = m.M
	b = m.StepsLeft
o:
	if o == 0 {
		goto p
	}
	bV = *(*int32)(unsafe.Add(a, uint32(o)+4))
	if bV != 0 {
		goto aP
	}
aQ:
	aD = *(*int32)(unsafe.Add(a, uint32(o)+8))
	bX = 0
	if base.B2i32(aD == bX)|base.B2i32(aD == 25542640) == bX {
		goto aR
	}
aS:
	U = *(*int32)(unsafe.Add(a, uint32(o)+16))
	bY = 0
	if base.B2i32(U == 25542640)|base.B2i32(U == bY)|base.B2i32(U == o+20) == bY {
		goto aT
	}
aU:
	bZ = 0
	*(*int32)(unsafe.Add(a, uint32(o)+84)) = bZ
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = bZ
	ei = *(*int32)(unsafe.Add(a, uint32(o)+96))
	if base.B2i32(o == 25542640)|base.B2i32(ei != 19700503) != 0 {
		goto p
	}
	ej = *(*int32)(unsafe.Add(a, uint32(o)+100))
	if ej != 19641227 {
		goto p
	}
	m.StepsLeft = b - 1
	Fn1062(m, o)
	a = m.M
	b = m.StepsLeft
p:
	b0 = 1
	m.StepsLeft = b - 1
	Fn8545(m, d+52, c+256, b0, b0, l1)
	a = m.M
	b = m.StepsLeft
	b1 = 2
	m.StepsLeft = b - 1
	Fn8545(m, d+120, c+192, b1, b1, l1)
	a = m.M
	b = m.StepsLeft
	ek = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < ek {
		goto aV
	}
	m.StepsLeft = b - 1
	e = Fn1061(m, 608)
	a = m.M
	b = m.StepsLeft
	if e != 0 {
		goto aW
	}
aX:
	*(*int32)(unsafe.Add(a, uint32(d)+188)) = e
	b8 = 0
	ew = 4
	ex = *(*int32)(unsafe.Add(a, uint32(l1)))
	if ex <= b8 {
		goto aY
	}
aZ:
	aR = 0
D:
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = aR
	eA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eA {
		goto a0
	}
	cb = 0
	eH = 4
	eI = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eI <= cb {
		goto a1
	}
a2:
	Z = 0
E:
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = Z
	eL = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < eL {
		goto a3
	}
	*(*int32)(unsafe.Add(a, uint32(Z)+16)) = 6414
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(bu))))
	switch eM {
	case 0:
		aa = 8637602
		goto n
	case 1:
		goto aE
	case 2:
		goto a4
	default:
		goto ap
	}
an:
	ay = l0 + 19
	goto l
ao:
	d5 = *(*int32)(unsafe.Add(a, uint32(l0)+28))
	bF = *(*int32)(unsafe.Add(a, uint32(d5)+4))
	if bF != 0 {
		goto a5
	}
	bG = 8637602
a6:
	ay = bG
	goto l
a5:
	bG = bF
	goto a6
aG:
	d9 = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+260)) = uint16(d9)
	bO = 0
	goto aJ
aH:
	bN = ea
	goto aI
aL:
	ee = 2
	*(*uint16)(unsafe.Add(a, uint32(c)+196)) = uint16(ee)
	bU = 0
	goto aO
aM:
	bT = ef
	goto aN
aP:
	T = bV
a7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eh = *(*int32)(unsafe.Add(a, uint32(T)+64))
	*(*int32)(unsafe.Add(a, uint32(T)+64)) = eh - 1
	bW = *(*int32)(unsafe.Add(a, uint32(T)+8))
	if bW != 0 {
		T = bW
		goto a7
	}
	goto aQ
aR:
	m.StepsLeft = b - 1
	Fn1062(m, aD)
	a = m.M
	b = m.StepsLeft
	goto aS
aT:
	m.StepsLeft = b - 1
	Fn1062(m, U)
	a = m.M
	b = m.StepsLeft
	goto aU
aV:
	aE = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aE != 0 {
		goto a8
	}
a9:
	aF = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aF != 0 {
		goto ba
	}
bb:
	ep = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	Fn8591(m, ep)
	a = m.M
	b = m.StepsLeft
	eq = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	Fn8591(m, eq)
	a = m.M
	b = m.StepsLeft
	goto a
a8:
	el = *(*int32)(unsafe.Add(a, uint32(aE)))
	em = *(*int32)(unsafe.Add(a, uint32(el)+4))
	m.StepsLeft = b - 1
	m.T0[em].(func(*base.Module, int32))(m, aE)
	a = m.M
	b = m.StepsLeft
	goto a9
ba:
	en = *(*int32)(unsafe.Add(a, uint32(aF)))
	eo = *(*int32)(unsafe.Add(a, uint32(en)+4))
	m.StepsLeft = b - 1
	m.T0[eo].(func(*base.Module, int32))(m, aF)
	a = m.M
	b = m.StepsLeft
	goto bb
aW:
	er = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+8)) = uint8(er)
	*(*int32)(unsafe.Add(a, uint32(e)+4)) = 25543456
	*(*int32)(unsafe.Add(a, uint32(e))) = 25543032
	b2 = e + 4
	es = m.G0
	V = es - 32
	m.G0 = V
	b3 = *(*int32)(unsafe.Add(a, _consts[83]))
	if b3 == 0 {
		goto bc
	}
	aG = b3
bd:
	if b2 == aG {
		goto be
	}
	aH = e + 8
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(aH))))
	if eu != 2 {
		goto q
	}
	D = *(*int32)(unsafe.Add(a, uint32(b2)+28))
	if D == 0 {
		goto q
	}
	aI = *(*int32)(unsafe.Add(a, uint32(D)+8))
	b4 = 0
	if base.B2i32(aI == b4)|base.B2i32(aI == 25542640) == b4 {
		goto bf
	}
bg:
	aJ = *(*int32)(unsafe.Add(a, uint32(D)+4))
	b5 = 0
	if base.B2i32(aJ == b5)|base.B2i32(aJ == 25542640) == b5 {
		goto bh
	}
bi:
	if D == 25542640 {
		goto q
	}
	m.StepsLeft = b - 1
	Fn1062(m, D)
	a = m.M
	b = m.StepsLeft
q:
	ev = 0
	*(*uint8)(unsafe.Add(a, uint32(aH))) = uint8(ev)
	m.StepsLeft = b - 1
	Fn8478(m, aH, aG+4)
	a = m.M
	b = m.StepsLeft
be:
	m.G0 = V + 32
	aK = 0
	*(*uint8)(unsafe.Add(a, uint32(e)+52)) = uint8(aK)
	b6 = 25543456
	*(*int32)(unsafe.Add(a, uint32(e)+48)) = b6
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = 8496161
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = aK
	b7 = l0 + 4
	m.StepsLeft = b - 1
	Fn8478(m, e+52, b7)
	a = m.M
	b = m.StepsLeft
	*(*uint8)(unsafe.Add(a, uint32(e)+92)) = uint8(aK)
	*(*int32)(unsafe.Add(a, uint32(e)+88)) = b6
	*(*int32)(unsafe.Add(a, uint32(e)+84)) = 8475698
	m.StepsLeft = b - 1
	Fn8478(m, e+92, b7)
	a = m.M
	b = m.StepsLeft
	*(*int64)(unsafe.Add(a, uint32(e)+592)) = 3298534883840
	W = 2
	*(*uint16)(unsafe.Add(a, uint32(e)+532)) = uint16(W)
	v = 25837860
	*(*int32)(unsafe.Add(a, uint32(e)+528)) = v
	*(*uint16)(unsafe.Add(a, uint32(e)+468)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(e)+464)) = v
	*(*uint16)(unsafe.Add(a, uint32(e)+404)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(e)+400)) = v
	*(*uint16)(unsafe.Add(a, uint32(e)+340)) = uint16(W)
	*(*int32)(unsafe.Add(a, uint32(e)+336)) = v
	*(*int64)(unsafe.Add(a, uint32(e)+328)) = 256
	aL = 34
	*(*int32)(unsafe.Add(a, uint32(e)+268)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+264)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+200)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+196)) = v
	*(*int32)(unsafe.Add(a, uint32(e)+132)) = aL
	*(*int32)(unsafe.Add(a, uint32(e)+128)) = v
	m.StepsLeft = b - 1
	Fn8447(m, e)
	a = m.M
	b = m.StepsLeft
	goto aX
bc:
	*(*int32)(unsafe.Add(a, uint32(V)+28)) = 0
	m.StepsLeft = b - 1
	et = Fn8475(m, V+28)
	a = m.M
	b = m.StepsLeft
	aG = et
	goto bd
bf:
	m.StepsLeft = b - 1
	Fn1062(m, aI)
	a = m.M
	b = m.StepsLeft
	goto bg
bh:
	m.StepsLeft = b - 1
	Fn1062(m, aJ)
	a = m.M
	b = m.StepsLeft
	goto bi
aY:
	m.StepsLeft = b - 1
	h = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if h == 0 {
		goto bj
	}
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = b8
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = 4745
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = 4744
	*(*uint8)(unsafe.Add(a, uint32(h)+48)) = uint8(ew)
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 1056964608
	aM = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(h)+28)) = aM
	aN = aM * 12
	if aN == 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	aO = Fn1061(m, aN)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(h))) = aO
	if aO == 0 {
		goto bl
	}
	aP = aO
bm:
	X = aP
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(X))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(X+8))) = 0
	ca = X + 12
	if uint32(ca) < uint32(aN+aP) {
		X = ca
		goto bn
	}
	aQ = 0
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = aQ
	*(*int32)(unsafe.Add(a, uint32(h)+24)) = aQ
	ey = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+49)) = uint8(ey)
	*(*int32)(unsafe.Add(a, uint32(h)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(aM), float32(0.5)))
	ez = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aQ < ez {
		goto F
	}
	aR = h
	goto D
bj:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	aR = 0
	goto D
F:
	m.StepsLeft = b - 1
	Fn1062(m, h)
	a = m.M
	b = m.StepsLeft
	goto aZ
bl:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto F
bk:
	b9 = 25542640
	*(*int32)(unsafe.Add(a, uint32(h))) = b9
	aP = b9
	goto bm
a0:
	aS = *(*int32)(unsafe.Add(a, uint32(d)+188))
	if aS != 0 {
		goto bo
	}
bp:
	aT = *(*int32)(unsafe.Add(a, uint32(d)+40))
	if aT != 0 {
		goto bq
	}
br:
	eF = *(*int32)(unsafe.Add(a, uint32(d)+44))
	m.StepsLeft = b - 1
	Fn8591(m, eF)
	a = m.M
	b = m.StepsLeft
	eG = *(*int32)(unsafe.Add(a, uint32(d)+48))
	m.StepsLeft = b - 1
	Fn8591(m, eG)
	a = m.M
	b = m.StepsLeft
	goto a
bo:
	eB = *(*int32)(unsafe.Add(a, uint32(aS)))
	eC = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	m.StepsLeft = b - 1
	m.T0[eC].(func(*base.Module, int32))(m, aS)
	a = m.M
	b = m.StepsLeft
	goto bp
bq:
	eD = *(*int32)(unsafe.Add(a, uint32(aT)))
	eE = *(*int32)(unsafe.Add(a, uint32(eD)+4))
	m.StepsLeft = b - 1
	m.T0[eE].(func(*base.Module, int32))(m, aT)
	a = m.M
	b = m.StepsLeft
	goto br
a1:
	m.StepsLeft = b - 1
	i = Fn1061(m, 52)
	a = m.M
	b = m.StepsLeft
	if i == 0 {
		goto bs
	}
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = 0
	*(*int32)(unsafe.Add(a, uint32(i)+12)) = cb
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = 6417
	*(*int32)(unsafe.Add(a, uint32(i)+4)) = 6416
	*(*uint8)(unsafe.Add(a, uint32(i)+48)) = uint8(eH)
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 1056964608
	aU = *(*int32)(unsafe.Add(a, _consts[81]))
	*(*int32)(unsafe.Add(a, uint32(i)+28)) = aU
	aV = aU * 12
	if aV == 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	aW = Fn1061(m, aV)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(i))) = aW
	if aW == 0 {
		goto bu
	}
	aX = aW
bv:
	Y = aX
bw:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int64)(unsafe.Add(a, uint32(Y))) = 2147483649
	*(*int32)(unsafe.Add(a, uint32(Y+8))) = 0
	cd = Y + 12
	if uint32(cd) < uint32(aV+aX) {
		Y = cd
		goto bw
	}
	aY = 0
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = aY
	*(*int32)(unsafe.Add(a, uint32(i)+24)) = aY
	eJ = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+49)) = uint8(eJ)
	*(*int32)(unsafe.Add(a, uint32(i)+32)) = base.I32_trunc_sat_f32_s(base.F32_mul(base.F32_convert_i32_s(aU), float32(0.5)))
	eK = *(*int32)(unsafe.Add(a, uint32(l1)))
	if aY < eK {
		goto G
	}
	Z = i
	goto E
bs:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	Z = 0
	goto E
G:
	m.StepsLeft = b - 1
	Fn1062(m, i)
	a = m.M
	b = m.StepsLeft
	goto a2
bu:
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto G
bt:
	cc = 25542640
	*(*int32)(unsafe.Add(a, uint32(i))) = cc
	aX = cc
	goto bv
a3:
	m.StepsLeft = b - 1
	Fn10644(m, d)
	a = m.M
	b = m.StepsLeft
	goto a
a4:
	aa = d + 27
	goto n
f:
	m.StepsLeft = b - 1
	G = Fn10588(m)
	a = m.M
	b = m.StepsLeft
	fa = m.G0
	r = fa - 80
	m.G0 = r
	m.StepsLeft = b - 1
	fb = Fn899(m, G, 25906504, 25891924, 0)
	a = m.M
	b = m.StepsLeft
	if fb != 0 {
		goto bx
	}
	a8 = 0
	*(*int32)(unsafe.Add(a, uint32(r)+76)) = a8
	fd = 2
	*(*uint16)(unsafe.Add(a, uint32(r)+16)) = uint16(fd)
	cH = 25837860
	*(*int32)(unsafe.Add(a, uint32(r)+12)) = cH
	cI = 4
	m.StepsLeft = b - 1
	ac = Fn8750(m, r+12, G+cI, a8)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	ad = Fn10816(m, ac, r+76)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ac))) = cH
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(r)+16)))
	if fe&cI == a8 {
		s = ad
		goto g
	}
	ff = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	cJ = ff - 4
	fg = *(*int32)(unsafe.Add(a, uint32(cJ)))
	cK = fg - 1
	*(*int32)(unsafe.Add(a, uint32(cJ))) = cK
	if cK != 0 {
		s = ad
		goto g
	}
	fh = *(*int32)(unsafe.Add(a, uint32(ac)+16))
	cL = fh - 4
	if cL == 25542640 {
		s = ad
		goto g
	}
	m.StepsLeft = b - 1
	Fn1062(m, cL)
	a = m.M
	b = m.StepsLeft
	s = ad
g:
	m.G0 = r + 80
	if s != 0 {
		goto by
	}
bz:
	fn = *(*int32)(unsafe.Add(a, uint32(G)))
	fo = *(*int32)(unsafe.Add(a, uint32(fn)+4))
	m.StepsLeft = b - 1
	m.T0[fo].(func(*base.Module, int32))(m, G)
	a = m.M
	b = m.StepsLeft
	goto a
aw:
	cf = d + 4
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(cf)+4)))
	switch eN {
	case 0:
		ci = 8637602
		goto H
	case 1:
		goto bA
	case 2:
		goto bB
	default:
	}
	m.StepsLeft = b - 1
	Fn10872(m)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
I:
	ab = 0
	*(*int32)(unsafe.Add(a, uint32(c)+104)) = ab
	*(*int32)(unsafe.Add(a, uint32(c)+56)) = 40
	ck = c + 61
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = ck
	*(*uint16)(unsafe.Add(a, uint32(c)+60)) = uint16(ab)
	eP = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eP <= ab {
		goto bC
	}
	cl = ck
	cm = ab
bD:
	*(*int32)(unsafe.Add(a, uint32(c)+128)) = cm
	*(*int32)(unsafe.Add(a, uint32(c)+124)) = cl
	aZ = 0
	*(*int32)(unsafe.Add(a, uint32(c)+184)) = aZ
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = 40
	*(*uint16)(unsafe.Add(a, uint32(c)+140)) = uint16(aZ)
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = c + 141
	fQ = *(*int64)(unsafe.Add(a, uint32(c)+124))
	*(*int64)(unsafe.Add(a, uint32(c)+24)) = fQ
	cn = m.G0
	j = cn + -64
	m.G0 = j
	eS = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eS <= aZ {
		goto bE
	}
bF:
	m.G0 = j - -64
	eU = *(*int32)(unsafe.Add(a, uint32(l1)))
	if eU <= 0 {
		goto bG
	}
bH:
	m.StepsLeft = b - 1
	Fn10644(m, d)
	a = m.M
	b = m.StepsLeft
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if e2 == 0 {
		goto J
	}
	cx = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if cx == 25542640 {
		goto J
	}
	m.StepsLeft = b - 1
	Fn1062(m, cx)
	a = m.M
	b = m.StepsLeft
J:
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if e3 == 0 {
		goto a
	}
	cy = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cy == 25542640 {
		goto a
	}
	m.StepsLeft = b - 1
	Fn1062(m, cy)
	a = m.M
	b = m.StepsLeft
	goto a
H:
	cj = ci
	goto I
bA:
	ci = d + 23
	goto H
bB:
	eO = *(*int32)(unsafe.Add(a, uint32(cf)+28))
	cg = *(*int32)(unsafe.Add(a, uint32(eO)+4))
	if cg != 0 {
		goto bI
	}
	ch = 8637602
bJ:
	cj = ch
	goto I
bI:
	ch = cg
	goto bJ
bC:
	*(*int32)(unsafe.Add(a, uint32(c)+132)) = 25543276
	*(*int32)(unsafe.Add(a, uint32(c)+136)) = c + 52
	m.StepsLeft = b - 1
	Fn8515(m, cj, c+132, l1)
	a = m.M
	b = m.StepsLeft
	eQ = *(*int32)(unsafe.Add(a, uint32(c)+104))
	eR = *(*int32)(unsafe.Add(a, uint32(c)+52))
	cl = eR
	cm = eQ
	goto bD
bE:
	q = 0
	*(*uint8)(unsafe.Add(a, uint32(j)+60)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(j)+52)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(j)+48)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(j)+40)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(j)+28)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(j)+24)) = uint8(q)
	*(*uint8)(unsafe.Add(a, uint32(j)+16)) = uint8(q)
	a0 = c + 132
	if a0 != 0 {
		goto bK
	}
bL:
	dC = *(*int64)(unsafe.Add(a, uint32(c+24)))
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dC
	*(*int64)(unsafe.Add(a, uint32(j))) = dC
	a1 = 0
	if a0 != 0 {
		goto bM
	}
	co = a1
bN:
	cp = 0
	m.StepsLeft = b - 1
	Fn8631(m, j, a1, a1, co, cp, cp, l1)
	a = m.M
	b = m.StepsLeft
	goto bF
bK:
	eT = 1
	*(*uint8)(unsafe.Add(a, uint32(j)+36)) = uint8(eT)
	*(*int32)(unsafe.Add(a, uint32(j)+32)) = a0
	*(*int32)(unsafe.Add(a, uint32(j)+28)) = 25543276
	goto bL
bM:
	co = cn + -36
	goto bN
bO:
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+140)))
	if e4 == 0 {
		goto K
	}
	cz = *(*int32)(unsafe.Add(a, uint32(c)+132))
	if cz == 25542640 {
		goto K
	}
	m.StepsLeft = b - 1
	Fn1062(m, cz)
	a = m.M
	b = m.StepsLeft
K:
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+60)))
	if e5 == 0 {
		goto f
	}
	cA = *(*int32)(unsafe.Add(a, uint32(c)+52))
	if cA == 25542640 {
		goto f
	}
	m.StepsLeft = b - 1
	Fn1062(m, cA)
	a = m.M
	b = m.StepsLeft
	goto f
bG:
	eV = *(*int32)(unsafe.Add(a, uint32(c)+184))
	*(*int32)(unsafe.Add(a, uint32(c)+120)) = eV
	eW = *(*int32)(unsafe.Add(a, uint32(c)+132))
	*(*int32)(unsafe.Add(a, uint32(c)+116)) = eW
	fR = *(*int64)(unsafe.Add(a, uint32(c)+116))
	*(*int64)(unsafe.Add(a, uint32(c)+16)) = fR
	cq = c + 16
	E = *(*int32)(unsafe.Add(a, uint32(cq)+4))
	if E == 0 {
		goto bP
	}
	a3 = *(*int32)(unsafe.Add(a, uint32(l)))
	cs = 0
	if base.B2i32(a3 == cs)|base.B2i32(a3 == 25542640) == cs {
		goto bQ
	}
bR:
	ct = E + 1
	if ct == 0 {
		goto bS
	}
	m.StepsLeft = b - 1
	a4 = Fn1061(m, ct)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l))) = a4
	if a4 == 0 {
		goto L
	}
	cv = a4
bT:
	if E != 0 {
		goto bU
	}
bV:
	eY = *(*int32)(unsafe.Add(a, uint32(l)))
	eZ = 0
	*(*uint8)(unsafe.Add(a, uint32(eY+E))) = uint8(eZ)
L:
	e0 = *(*int32)(unsafe.Add(a, uint32(l)))
	cw = 0
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+184))
	if base.B2i32(e0 == cw)^base.B2i32(e1 != cw) != 0 {
		goto bO
	}
	*(*int32)(unsafe.Add(a, uint32(l1))) = 7
	goto bH
bP:
	a2 = *(*int32)(unsafe.Add(a, uint32(l)))
	cr = 0
	if base.B2i32(a2 == cr)|base.B2i32(a2 == 25542640) == cr {
		goto bW
	}
bX:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto L
bW:
	m.StepsLeft = b - 1
	Fn1062(m, a2)
	a = m.M
	b = m.StepsLeft
	goto bX
bQ:
	m.StepsLeft = b - 1
	Fn1062(m, a3)
	a = m.M
	b = m.StepsLeft
	goto bR
bS:
	cu = 25542640
	*(*int32)(unsafe.Add(a, uint32(l))) = cu
	cv = cu
	goto bT
bU:
	eX = *(*int32)(unsafe.Add(a, uint32(cq)))
	base.MemoryCopy(m, cv, eX, E)
	goto bV
ax:
	a5 = *(*int32)(unsafe.Add(a, uint32(l)))
	cC = 0
	if base.B2i32(a5 == cC)|base.B2i32(a5 == 25542640) == cC {
		goto bY
	}
bZ:
	*(*int32)(unsafe.Add(a, uint32(l))) = 0
	goto B
bY:
	m.StepsLeft = b - 1
	Fn1062(m, a5)
	a = m.M
	b = m.StepsLeft
	goto bZ
ay:
	m.StepsLeft = b - 1
	Fn1062(m, a6)
	a = m.M
	b = m.StepsLeft
	goto az
aA:
	cF = 25542640
	*(*int32)(unsafe.Add(a, uint32(l))) = cF
	cG = cF
	goto aB
aC:
	e6 = *(*int32)(unsafe.Add(a, uint32(cB)))
	base.MemoryCopy(m, cG, e6, F)
	goto aD
bx:
	fc = *(*int32)(unsafe.Add(a, uint32(G)+116))
	s = fc
	goto g
by:
	*(*int32)(unsafe.Add(a, uint32(c)+52)) = 25837860
	a9 = 0
b0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	cM = a9 + 2
	fi = int32(*(*uint16)(unsafe.Add(a, uint32(a9+s))))
	if fi != 0 {
		a9 = cM
		goto b0
	}
	cN = 1
	ae = (cM - 2) >> (uint(cN) % 32)
	if ae <= 1023 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(c)+60)) = ae
	cO = 65512
b2:
	*(*int32)(unsafe.Add(a, uint32(c)+68)) = s
	*(*uint16)(unsafe.Add(a, uint32(c)+56)) = uint16(cO)
	*(*int32)(unsafe.Add(a, uint32(c)+64)) = ae + cN
	H = c + 52
	m.StepsLeft = b - 1
	Fn10645(m, d, H)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H))) = 25837860
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(H)+4)))
	if fj&4 == 0 {
		goto r
	}
	fk = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cP = fk - 4
	fl = *(*int32)(unsafe.Add(a, uint32(cP)))
	cQ = fl - 1
	*(*int32)(unsafe.Add(a, uint32(cP))) = cQ
	if cQ != 0 {
		goto r
	}
	fm = *(*int32)(unsafe.Add(a, uint32(H)+16))
	cR = fm - 4
	if cR == 25542640 {
		goto r
	}
	m.StepsLeft = b - 1
	Fn1062(m, cR)
	a = m.M
	b = m.StepsLeft
r:
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = s
	goto bz
b1:
	cO = ae<<5 | 8
	goto b2
av:
	y = 0
	K = ba
	goto e
A:
	if (k^n)&3 != 0 {
		goto b3
	}
	if k&3 == 0 {
		w = k
		x = n
		goto h
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(c0)
	if c0 == 0 {
		goto c
	}
	c1 = 1
	c2 = n + c1
	bb = k + c1
	if bb&3 == 0 {
		goto b4
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(bb))))
	*(*uint8)(unsafe.Add(a, uint32(c2))) = uint8(c3)
	if c3 == 0 {
		goto c
	}
	c4 = 2
	c5 = n + c4
	bc = k + c4
	if bc&3 == 0 {
		goto b5
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(bc))))
	*(*uint8)(unsafe.Add(a, uint32(c5))) = uint8(c6)
	if c6 == 0 {
		goto c
	}
	bd = 3
	c7 = n + bd
	be = k + bd
	if be&bd == 0 {
		goto b6
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(be))))
	*(*uint8)(unsafe.Add(a, uint32(c7))) = uint8(c8)
	if c8 == 0 {
		goto c
	}
	c9 = 4
	w = k + c9
	x = n + c9
h:
	af = *(*int32)(unsafe.Add(a, uint32(w)))
	da = -2139062144
	if (16843008-af|af)&da != da {
		bh = w
		ah = af
		ai = x
		goto M
	}
	db = w
	dc = af
	bf = x
b7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bf))) = dc
	dd = 4
	de = bf + dd
	bg = db + dd
	ag = *(*int32)(unsafe.Add(a, uint32(bg)))
	df = -2139062144
	if (16843008-ag|ag)&df == df {
		db = bg
		dc = ag
		bf = de
		goto b7
	}
	bh = bg
	ah = ag
	ai = de
M:
	*(*uint8)(unsafe.Add(a, uint32(ai))) = uint8(ah)
	if ah&255 == 0 {
		goto c
	}
	bi = bh + 1
	dg = ai
b8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dh = 1
	di = dg + dh
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(bi))))
	*(*uint8)(unsafe.Add(a, uint32(di))) = uint8(dj)
	if dj != 0 {
		bi = bi + dh
		dg = di
		goto b8
	}
c:
	fA = *(*int32)(unsafe.Add(a, uint32(l1)))
	if 0 < fA {
		y = n
		K = ba
		goto e
	}
	m.StepsLeft = b - 1
	t = Fn1061(m, 16)
	a = m.M
	b = m.StepsLeft
	if t == 0 {
		dm = n
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(t)+4)) = 1
	*(*int32)(unsafe.Add(a, uint32(t))) = d
	fB = m.G0
	dk = 16
	I = fB - dk
	m.G0 = I
	m.StepsLeft = b - 1
	Fn913(m, I)
	a = m.M
	b = m.StepsLeft
	fT = *(*int64)(unsafe.Add(a, uint32(I)))
	fU = *(*int64)(unsafe.Add(a, uint32(I)+8))
	m.G0 = I + dk
	dD = 1000
	fV = base.I64_div_s(fU, dD)
	*(*float64)(unsafe.Add(a, uint32(t)+8)) = base.F64_convert_i64_s(fT*dD + fV)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = t
	fC = *(*int32)(unsafe.Add(a, _consts[79]))
	*(*int32)(unsafe.Add(a, uint32(p)+24)) = n
	*(*int32)(unsafe.Add(a, uint32(p)+20)) = t
	m.StepsLeft = b - 1
	Fn8594(m, p+28, fC, p+16, p+12, 3, l1)
	a = m.M
	b = m.StepsLeft
	fD = *(*int32)(unsafe.Add(a, uint32(l1)))
	if fD <= 0 {
		z = t
		goto d
	}
	y = n
	K = t
	goto e
b3:
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(k))))
	bh = k
	ah = fz
	ai = n
	goto M
b4:
	w = bb
	x = c2
	goto h
b5:
	w = bc
	x = c5
	goto h
b6:
	w = be
	x = c7
	goto h
af:
	m.StepsLeft = b - 1
	Fn1062(m, y)
	a = m.M
	b = m.StepsLeft
	goto ag
ah:
	z = 0
	goto d
ab:
	fJ = m.G0
	dp = 16
	L = fJ - dp
	m.G0 = L
	m.StepsLeft = b - 1
	Fn913(m, L)
	a = m.M
	b = m.StepsLeft
	fZ = *(*int64)(unsafe.Add(a, uint32(L)))
	f0 = *(*int64)(unsafe.Add(a, uint32(L)+8))
	m.G0 = L + dp
	dF = 1000
	f1 = base.I64_div_s(f0, dF)
	N = -1
s:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	A = *(*int32)(unsafe.Add(a, _consts[79]))
	fK = *(*int32)(unsafe.Add(a, uint32(A)+28))
	dq = N
	bj = N * 12
b9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	O = dq + 1
	if fK <= O {
		goto ca
	}
	dr = *(*int32)(unsafe.Add(a, uint32(A)))
	ds = 12
	dt = bj + ds
	fL = *(*int32)(unsafe.Add(a, uint32(dr+bj+ds)))
	if fL < 0 {
		dq = O
		bj = dt
		goto b9
	}
	aj = dt + dr
	bk = aj + 4
	du = *(*int32)(unsafe.Add(a, uint32(bk)))
	fM = *(*int32)(unsafe.Add(a, uint32(du)+4))
	if 0 < fM {
		N = O
		goto s
	}
	f2 = *(*float64)(unsafe.Add(a, uint32(du)+8))
	if base.F64_gt(base.F64_sub(base.F64_convert_i64_s(fZ*dF+f1), f2), float64(180000)) == 0 {
		N = O
		goto s
	}
	fN = *(*int32)(unsafe.Add(a, uint32(A)+24))
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = fN - 1
	dv = *(*int32)(unsafe.Add(a, uint32(bk)))
	dw = *(*int32)(unsafe.Add(a, uint32(A)+16))
	if dw == 0 {
		goto N
	}
	dx = *(*int32)(unsafe.Add(a, uint32(aj+8)))
	if dx == 0 {
		goto N
	}
	m.StepsLeft = b - 1
	m.T0[dw].(func(*base.Module, int32))(m, dx)
	a = m.M
	b = m.StepsLeft
N:
	dy = *(*int32)(unsafe.Add(a, uint32(A)+20))
	bl = 0
	if base.B2i32(dy == bl)|base.B2i32(dv == bl) == bl {
		goto cb
	}
cc:
	*(*int32)(unsafe.Add(a, uint32(aj))) = -2147483648
	dz = 0
	*(*int32)(unsafe.Add(a, uint32(bk))) = dz
	*(*int32)(unsafe.Add(a, uint32(aj+8))) = dz
	N = O
	goto s
ca:
	*(*int32)(unsafe.Add(a, _consts[82])) = 0
	goto ac
cb:
	m.StepsLeft = b - 1
	m.T0[dy].(func(*base.Module, int32))(m, dv)
	a = m.M
	b = m.StepsLeft
	goto cc
}
