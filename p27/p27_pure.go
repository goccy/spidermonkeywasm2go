//go:build !arm64 && !amd64

package p27

import (
	base "github.com/goccy/spidermonkeywasm2go/base"
	_ "github.com/goccy/spidermonkeywasm2go/p26"
	"math"
	"sync/atomic"
	"unsafe"
)

func Fn533(m *base.Module, l0 int32, l1 int32) int32 {
	a := m.M
	var L, N, O, P, Q, R, S, T, U, V, W, X, Y, Z, aa, ab int32
	var ac, ad, ae, af, ag, ah, ai, aj, ak, al, am, an, ao, ap, aq, ar int32
	var as, at, au, av, aw, ax, ay, az, aA, aB, aC, aD, aE, aF, aG, aH int32
	var aI, aJ, aK, aL, aM, aN, aO, aP, aQ, aR, aS, aT, aU, aV, aW, aX int32
	var aY, aZ, a0, a1, a2, a3, a4, a5, a6, a7, a8, a9, ba, bb, bc, bd int32
	var be, bf, bg, bh, bi, bj, bk, bl, bm, bn, bo, bp, bq, br, bs, bt int32
	var bu, bv, bw, bx, by, bz, bA, bB, bC, bD, bE, bF, bG, c, d, e int32
	var bH, bI, bJ, f, bK, bL, bM, g, bN, bO, bP, bQ, bR, h, bS, bT int32
	var bU, bV, bW, i, j, k, bX, l, n, o, bY, bZ, b0, b1, b2, b3 int32
	var b4, b5, b6, b7, b8, b9, ca, cb, cc, cd, ce, cf, cg, ch, ci, cj int32
	var ck, cl, cm, p, cn, co, cp, q, cq, cr, cs, ct, cu, cv, cw, cx int32
	var cy, cz, cA, cB, cC, cD, cE, cF, r, cG, cH, cI, cJ, cK, cL, s int32
	var cM, cN, cO, cP, cQ, cR, cS, cT, cU, cV, cW, cX, cY, cZ, c0, c1 int32
	var c2, c3, c4, c5, c6, c7, c8, c9, da, db, dc, t, dd, de, df, dg int32
	var dh, di, dj, dk, dl, dm, dn, do, dp, dq, dr, ds, dt, du, dv, dw int32
	var dx, dy, u, dz, dA, dB, dC, dD, v, w, x, dE, dF, dG, dH, dI int32
	var dJ, dK, dL, dM, dN, dO, dP, dQ, dR, dS, dT, dU, dV, dW, dX, dY int32
	var dZ, d0, d1, d2, d3, d4, d5, d6, d7, d8, d9, ea, y, eb, ec, ed int32
	var ee, ef, eg, eh, ei, ej, ek, el, em, en, eo, ep, eq, er, es, et int32
	var eu, ev, ew, ex, ey, ez, eA, eB, eC, eD, eE, eF, eG, eH, eI, eJ int32
	var eK, eL, eM, eN, eO, eP, eQ, eR, eS, eT, eU, eV, eW, eX, eY, eZ int32
	var e0, e1, e2, e3, e4, e5, e6, e7, e8, e9, fa, fb, fc, fd, fe, ff int32
	var fg, fh, fi, fj, fk, fl, fm, fn, fo, fp, fq, fr, fs, ft, fu, fv int32
	var fw, fx, fy, fz, fA, fB, fC, fD, fE, fF, fG, fH, fI, fJ, fK, fL int32
	var fM, fN, fO, fP, fQ, fR, fS, fT, fU, fV, fW, fX, fY, fZ, f0, f1 int32
	var f2, f3, f4, f5, f6, f7, f8, f9, ga, gb, gc, gd, ge, gf, gg, gh int32
	var gi, gj, gk, gl, gm, gn, gp, gq, gr, gs, gt, gu, gv, gw, gx, gy int32
	var gz, gA, gB, gC, gD, gE, gF, gG, gH, gI, gJ, gK, gL, gM, gN, gO int32
	var gP, gQ, z, gR, gS, gT, gU, gV, A, gW, gX, gY, gZ, g0, g1, g2 int32
	var g3, g4, g5, g6, g7, g8, B, C, D, g9, ha, hb, hc, hd, he, hf int32
	var hg, hh, hi, hj, hk, hl, hm, hn, ho, hp, hq, hr, hs, ht, hu, hv int32
	var hw, hx, hy, hz, hA, hB, hC, hD, hE, hF, hG, hH, hI, hJ, hK, hL int32
	var hM, hN, hO, hP, hQ, hR, hS, hT, hU, hV, hW, hX, hY, hZ, h0, h1 int32
	var h2, h3, h4, h5, h6, h7, h8, h9, ia, ib, ic, id, ie, ig, ih, ii int32
	var ij, ik, il, im, in, io, ip, iq, ir, is, it, iu, iv, iw, ix, iy int32
	var iz, iA, iB, iC, iD, iE, iF, iG, iH, E, iI, iJ, iK, iL, iM, iN int32
	var iO, iP, iQ, iR, iS, iT, iU, iV, iW, iX, iY, iZ, i0, i1, i2, i3 int32
	var i4, i5, i6, i7, i8, i9, ja, jb, jc, jd, je, jf, jg, jh, ji, F int32
	var jj, jk, jl, jm, jn, jo, jp, jq, jr, js, jt, ju, jv, jw, jx, jy int32
	var jz, jA, jB, jC, jD, jE, jF, jG, jH, jI, jJ, jK, jL, jM, jN, jO int32
	var jP, jQ, jR, jS, jT, jU, jV, jW, jX, jY, jZ, j0, j1, j2, j3, j4 int32
	var j5, j6, j7, j8, j9, ka, kb, kc, kd, ke, kf, kg, kh, ki, kj, kk int32
	var kl, km, kn, ko, kp, kq, kr, ks, kt, ku, kv, kw, kx, ky, kz, kA int32
	var kB, kC, kD, kE, kF, kG, kH, kI, kJ, kK, kL, kM, kN, kO, kP, kQ int32
	var kR, kS, kT, kU, kV, kW, kX, kY, kZ, k0, k1, k2, k3, k4, k5, k6 int32
	var k7, k8, k9, la, G, lb, lc, ld, le, lf, lg, lh, li, lj, lk, ll int32
	var lm, ln, lo, lp, H, lq, lr, ls, lt, lu, lv, lw, lx, ly, lz, lA int32
	var lB, lC, lD, lE, lF, lG, lH, lI, lJ, I, lK, lL, lM, lN, lO, lP int32
	var lQ, lR, lS, lT, lU, lV, lW, lX, lY, lZ, l2, l3, l4, l5, J, l6 int32
	var l7, l8, l9, ma, mb, mc, md, me, mf, mg, mh, mi, mj, mk, ml, mm int32
	var mn, mo, mp, mq, mr, ms, mt, mu, mv, mw, mx, my, mz, mA, mB, mC int32
	var mD, mE, mF, mG, mH, K, mI, mJ, mK, mL, mM, mN, mO, mP, mQ, mR int32
	var mS, mT, mU, mV, mW, mX, mY, mZ, m0, m1, m2, m3, m4, m5, m6, m7 int32
	var m8, m9, na, nb, nc, nd, ne, b int32
	switch l1 - 4 {
	case 0:
		goto N
	case 1:
		goto O
	default:
	case 19:
		goto P
	case 24:
		goto Q
	}
b:
	return 0
d:
	switch l1 - 2 {
	case 0:
		goto R
	case 1:
		goto S
	case 2:
		goto T
	case 3:
		goto U
	case 4:
		goto V
	case 5:
		goto W
	case 6:
		goto X
	case 7:
		goto Y
	case 8:
		goto Z
	case 9:
		goto aa
	case 10:
		goto ab
	case 11:
		goto ac
	case 12:
		goto ad
	case 13:
		goto ae
	default:
	case 15:
		goto af
	case 16:
		goto ag
	case 17:
		goto ah
	case 18:
		goto ai
	case 19:
		goto aj
	case 21:
		goto ak
	case 26:
		goto al
	}
a:
	b = 0
c:
	return b
N:
	aQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if aQ != 67 {
		goto b
	}
	aR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aR != 87 {
		goto b
	}
	aS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aS != 67 {
		goto b
	}
	aT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if aT == 70 {
		goto d
	}
	goto b
P:
	at = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if at != 67 {
		goto b
	}
	au = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if au != 104 {
		goto b
	}
	av = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if av != 97 {
		goto b
	}
	aw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if aw != 110 {
		goto b
	}
	ax = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ax != 103 {
		goto b
	}
	ay = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if ay != 101 {
		goto b
	}
	az = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if az != 115 {
		goto b
	}
	aA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if aA != 95 {
		goto b
	}
	aB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aB != 87 {
		goto b
	}
	aC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if aC != 104 {
		goto b
	}
	aD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if aD != 101 {
		goto b
	}
	aE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if aE != 110 {
		goto b
	}
	aF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if aF != 95 {
		goto b
	}
	aG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if aG != 67 {
		goto b
	}
	aH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if aH != 97 {
		goto b
	}
	aI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if aI != 115 {
		goto b
	}
	aJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if aJ != 101 {
		goto b
	}
	aK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if aK != 102 {
		goto b
	}
	aL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if aL != 111 {
		goto b
	}
	aM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if aM != 108 {
		goto b
	}
	aN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if aN != 100 {
		goto b
	}
	aO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if aO != 101 {
		goto b
	}
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if aP == 100 {
		goto d
	}
	goto b
O:
	ao = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if ao != 67 {
		goto b
	}
	ap = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ap != 87 {
		goto b
	}
	aq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aq != 75 {
		goto b
	}
	ar = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if ar != 67 {
		goto b
	}
	as = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if as == 70 {
		goto d
	}
	goto b
Q:
	L = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if L != 67 {
		goto b
	}
	N = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if N != 104 {
		goto b
	}
	O = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if O != 97 {
		goto b
	}
	P = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if P != 110 {
		goto b
	}
	Q = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if Q != 103 {
		goto b
	}
	R = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if R != 101 {
		goto b
	}
	S = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if S != 115 {
		goto b
	}
	T = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if T != 95 {
		goto b
	}
	U = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if U != 87 {
		goto b
	}
	V = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if V != 104 {
		goto b
	}
	W = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if W != 101 {
		goto b
	}
	X = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if X != 110 {
		goto b
	}
	Y = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if Y != 95 {
		goto b
	}
	Z = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if Z != 78 {
		goto b
	}
	aa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if aa != 70 {
		goto b
	}
	ab = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if ab != 75 {
		goto b
	}
	ac = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ac != 67 {
		goto b
	}
	ad = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if ad != 95 {
		goto b
	}
	ae = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if ae != 67 {
		goto b
	}
	af = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if af != 97 {
		goto b
	}
	ag = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if ag != 115 {
		goto b
	}
	ah = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if ah != 101 {
		goto b
	}
	ai = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if ai != 102 {
		goto b
	}
	aj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	if aj != 111 {
		goto b
	}
	ak = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if ak != 108 {
		goto b
	}
	al = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if al != 100 {
		goto b
	}
	am = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if am != 101 {
		goto b
	}
	an = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if an != 100 {
		goto b
	}
	goto d
f:
	b = 22704096
	goto c
g:
	b = 22747680
	goto c
h:
	b = 22730244
	goto c
i:
	b = 22751436
	goto c
j:
	b = 22761172
	goto c
k:
	b = 22731648
	goto c
l:
	b = 22725104
	goto c
m:
	b = 22730744
	goto c
n:
	b = 22742716
	goto c
o:
	b = 22751692
	goto c
p:
	b = 22730860
	goto c
q:
	b = 22759272
	goto c
r:
	b = 22714532
	goto c
s:
	b = 22707916
	goto c
t:
	b = 22750772
	goto c
u:
	b = 22748632
	goto c
am:
	mZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if mZ != 110 {
		goto a
	}
	m0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if m0 != 105 {
		goto a
	}
	m1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if m1 != 102 {
		goto a
	}
	m2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if m2 != 105 {
		goto a
	}
	m3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if m3 != 101 {
		goto a
	}
	m4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if m4 != 100 {
		goto a
	}
	m5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if m5 != 95 {
		goto a
	}
	m6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if m6 != 73 {
		goto a
	}
	m7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if m7 != 100 {
		goto a
	}
	m8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if m8 != 101 {
		goto a
	}
	m9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if m9 != 111 {
		goto a
	}
	na = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if na != 103 {
		goto a
	}
	nb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if nb != 114 {
		goto a
	}
	nc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if nc != 97 {
		goto a
	}
	nd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if nd != 112 {
		goto a
	}
	ne = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if ne == 104 {
		goto j
	}
	goto a
e:
	b = 22732892
	goto c
af:
	mI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch mI - 83 {
	case 0:
		goto an
	default:
		goto a
	case 2:
		goto am
	}
ao:
	mz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if mz != 95 {
		goto a
	}
	mA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if mA != 67 {
		goto a
	}
	mB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if mB != 111 {
		goto a
	}
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if mC != 110 {
		goto a
	}
	mD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if mD != 116 {
		goto a
	}
	mE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if mE != 105 {
		goto a
	}
	mF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if mF != 110 {
		goto a
	}
	mG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if mG != 117 {
		goto a
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if mH == 101 {
		goto ap
	}
	K = 0
aq:
	b = K
	goto c
ar:
	mp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if mp != 104 {
		goto a
	}
	mq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if mq != 105 {
		goto a
	}
	mr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if mr != 116 {
		goto a
	}
	ms = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ms != 101 {
		goto a
	}
	mt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if mt != 95 {
		goto a
	}
	mu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if mu != 83 {
		goto a
	}
	mv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if mv != 112 {
		goto a
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if mw != 97 {
		goto a
	}
	mx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if mx != 99 {
		goto a
	}
	my = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if my == 101 {
		goto k
	}
	goto a
as:
	mf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if mf != 111 {
		goto a
	}
	mg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if mg != 102 {
		goto a
	}
	mh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if mh != 116 {
		goto a
	}
	mi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if mi != 95 {
		goto a
	}
	mj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if mj != 68 {
		goto a
	}
	mk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if mk != 111 {
		goto a
	}
	ml = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ml != 116 {
		goto a
	}
	mm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if mm != 116 {
		goto a
	}
	mn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if mn != 101 {
		goto a
	}
	mo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if mo == 100 {
		goto o
	}
	goto a
v:
	b = 22730572
	goto c
aa:
	l5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch l5 - 73 {
	case 0:
		goto at
	default:
		goto a
	case 10:
		goto as
	case 14:
		goto ar
	}
w:
	b = 22731572
	goto c
ai:
	lq = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch lq - 73 {
	case 0:
		goto au
	default:
		goto a
	case 11:
		goto av
	}
aw:
	lj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if lj != 68 {
		goto a
	}
	lk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if lk != 95 {
		goto a
	}
	ll = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if ll != 83 {
		goto a
	}
	lm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if lm != 116 {
		goto a
	}
	ln = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if ln != 97 {
		goto a
	}
	lo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if lo != 114 {
		goto a
	}
	lp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if lp == 116 {
		goto ax
	}
	H = 0
ay:
	b = H
	goto c
x:
	b = 22738108
	goto c
X:
	lb = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch lb - 69 {
	case 0:
		goto az
	default:
		goto a
	case 4:
		goto aw
	}
aA:
	k5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if k5 != 97 {
		goto a
	}
	k6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if k6 != 100 {
		goto a
	}
	k7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if k7 != 105 {
		goto a
	}
	k8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if k8 != 99 {
		goto a
	}
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if k9 != 97 {
		goto a
	}
	la = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if la == 108 {
		goto aB
	}
	G = 0
aC:
	b = G
	goto c
y:
	b = 22730428
	goto c
W:
	kM = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch kM - 69 {
	case 0:
		goto aD
	default:
		goto a
	case 2:
		goto aE
	case 11:
		goto aF
	case 13:
		goto aA
	}
aj:
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	if kr != 69 {
		goto a
	}
	ks = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ks != 120 {
		goto a
	}
	kt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if kt != 116 {
		goto a
	}
	ku = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if ku != 101 {
		goto a
	}
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if kv != 110 {
		goto a
	}
	kw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if kw != 100 {
		goto a
	}
	kx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if kx != 101 {
		goto a
	}
	ky = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ky != 100 {
		goto a
	}
	kz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if kz != 95 {
		goto a
	}
	kA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if kA != 80 {
		goto a
	}
	kB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if kB != 105 {
		goto a
	}
	kC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if kC != 99 {
		goto a
	}
	kD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if kD != 116 {
		goto a
	}
	kE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if kE != 111 {
		goto a
	}
	kF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if kF != 103 {
		goto a
	}
	kG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if kG != 114 {
		goto a
	}
	kH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if kH != 97 {
		goto a
	}
	kI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if kI != 112 {
		goto a
	}
	kJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if kJ != 104 {
		goto a
	}
	kK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if kK != 105 {
		goto a
	}
	kL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if kL != 99 {
		goto a
	}
	goto u
ag:
	jB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch jB - 69 {
	case 0:
		goto aG
	default:
		goto a
	case 13:
		goto aH
	case 17:
		goto aI
	}
z:
	b = 22742764
	goto c
aJ:
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if jj != 97 {
		goto a
	}
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if jk != 116 {
		goto a
	}
	jl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if jl != 116 {
		goto a
	}
	jm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if jm != 101 {
		goto a
	}
	jn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if jn != 114 {
		goto a
	}
	jo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if jo != 110 {
		goto a
	}
	jp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if jp != 95 {
		goto a
	}
	jq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if jq != 87 {
		goto a
	}
	jr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if jr != 104 {
		goto a
	}
	js = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if js != 105 {
		goto a
	}
	jt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if jt != 116 {
		goto a
	}
	ju = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ju != 101 {
		goto a
	}
	jv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if jv != 95 {
		goto a
	}
	jw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if jw != 83 {
		goto a
	}
	jx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if jx != 112 {
		goto a
	}
	jy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if jy != 97 {
		goto a
	}
	jz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if jz != 99 {
		goto a
	}
	jA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if jA != 101 {
		goto a
	}
	goto z
aK:
	i1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if i1 != 68 {
		goto a
	}
	i2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if i2 != 83 {
		goto a
	}
	i3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if i3 != 95 {
		goto a
	}
	i4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if i4 != 66 {
		goto a
	}
	i5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if i5 != 105 {
		goto a
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if i6 != 110 {
		goto a
	}
	i7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if i7 != 97 {
		goto a
	}
	i8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if i8 != 114 {
		goto a
	}
	i9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if i9 != 121 {
		goto a
	}
	ja = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if ja != 95 {
		goto a
	}
	jb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if jb != 79 {
		goto a
	}
	jc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if jc != 112 {
		goto a
	}
	jd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if jd != 101 {
		goto a
	}
	je = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if je != 114 {
		goto a
	}
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if jf != 97 {
		goto a
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if jg != 116 {
		goto a
	}
	jh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if jh != 111 {
		goto a
	}
	ji = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if ji == 114 {
		goto aL
	}
	F = 0
aM:
	b = F
	goto c
A:
	b = 22697660
	goto c
ah:
	iI = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch iI - 69 {
	case 0:
		goto aN
	default:
		goto a
	case 4:
		goto aK
	case 11:
		goto aJ
	}
aO:
	iA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if iA != 73 {
		goto a
	}
	iB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if iB != 68 {
		goto a
	}
	iC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if iC != 95 {
		goto a
	}
	iD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if iD != 83 {
		goto a
	}
	iE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if iE != 116 {
		goto a
	}
	iF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if iF != 97 {
		goto a
	}
	iG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if iG != 114 {
		goto a
	}
	iH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if iH == 116 {
		goto aP
	}
	E = 0
aQ:
	b = E
	goto c
B:
	b = 22737832
	goto c
aR:
	is = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if is != 112 {
		goto a
	}
	it = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if it != 112 {
		goto a
	}
	iu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if iu != 101 {
		goto a
	}
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if iv != 114 {
		goto a
	}
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if iw != 99 {
		goto a
	}
	ix = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if ix != 97 {
		goto a
	}
	iy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if iy != 115 {
		goto a
	}
	iz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if iz != 101 {
		goto a
	}
	goto B
C:
	b = 22693240
	goto c
aS:
	ik = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ik != 111 {
		goto a
	}
	il = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if il != 119 {
		goto a
	}
	im = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if im != 101 {
		goto a
	}
	in = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if in != 114 {
		goto a
	}
	io = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if io != 99 {
		goto a
	}
	ip = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if ip != 97 {
		goto a
	}
	iq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if iq != 115 {
		goto a
	}
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ir != 101 {
		goto a
	}
	goto C
D:
	b = 22730624
	goto c
Y:
	h2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch h2 - 68 {
	case 0:
		goto aT
	default:
		goto a
	case 4:
		goto aU
	case 8:
		goto aS
	case 17:
		goto aR
	case 20:
		goto aO
	}
al:
	g9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch g9 - 67 {
	case 0:
		goto aV
	case 1:
		goto aW
	default:
		goto a
	}
aX:
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if g8 != 68 {
		goto a
	}
	B = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if B == 83 {
		goto aY
	}
	C = 0
aZ:
	if B == 67 {
		goto a0
	}
	D = C
a1:
	b = D
	goto c
a2:
	g7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g7 != 97 {
		goto a
	}
	goto t
a3:
	g6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g6 == 112 {
		goto g
	}
	goto a
E:
	b = 22755548
	goto c
S:
	gW = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch gW - 67 {
	case 0:
		goto a4
	case 1:
		goto a5
	case 2:
		goto a6
	default:
		goto a
	case 5:
		goto a7
	case 6:
		goto aX
	case 9:
		goto a8
	}
a9:
	gR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if gR != 97 {
		goto a
	}
	gS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if gS != 112 {
		goto a
	}
	gT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if gT != 112 {
		goto a
	}
	gU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if gU != 101 {
		goto a
	}
	gV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if gV == 100 {
		goto ba
	}
	A = 0
bb:
	b = A
	goto c
bc:
	gM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if gM != 111 {
		goto a
	}
	gN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if gN != 108 {
		goto a
	}
	gO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if gO != 100 {
		goto a
	}
	gP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if gP != 101 {
		goto a
	}
	gQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if gQ == 100 {
		goto bd
	}
	z = 0
be:
	b = z
	goto c
bf:
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if gD != 112 {
		goto a
	}
	gE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if gE != 112 {
		goto a
	}
	gF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if gF != 101 {
		goto a
	}
	gG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if gG != 114 {
		goto a
	}
	gH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if gH != 99 {
		goto a
	}
	gI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if gI != 97 {
		goto a
	}
	gJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if gJ != 115 {
		goto a
	}
	gK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if gK != 101 {
		goto a
	}
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if gL != 100 {
		goto a
	}
	goto s
bg:
	gu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if gu != 105 {
		goto a
	}
	gv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if gv != 116 {
		goto a
	}
	gw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if gw != 108 {
		goto a
	}
	gx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if gx != 101 {
		goto a
	}
	gy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if gy != 99 {
		goto a
	}
	gz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if gz != 97 {
		goto a
	}
	gA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if gA != 115 {
		goto a
	}
	gB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if gB != 101 {
		goto a
	}
	gC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if gC != 100 {
		goto a
	}
	goto r
bh:
	gk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if gk != 111 {
		goto a
	}
	gl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if gl != 119 {
		goto a
	}
	gm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if gm != 101 {
		goto a
	}
	gn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if gn != 114 {
		goto a
	}
	gp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if gp != 99 {
		goto a
	}
	gq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if gq != 97 {
		goto a
	}
	gr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if gr != 115 {
		goto a
	}
	gs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if gs != 101 {
		goto a
	}
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if gt != 100 {
		goto a
	}
	goto q
bi:
	gg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if gg != 97 {
		goto a
	}
	gh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if gh != 115 {
		goto a
	}
	gi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if gi != 101 {
		goto a
	}
	gj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	switch gj - 102 {
	case 0:
		goto bc
	default:
		goto a
	case 7:
		goto a9
	}
F:
	b = 22714812
	goto c
ak:
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch fk - 67 {
	case 0:
		goto bj
	default:
		goto a
	case 9:
		goto bk
	case 11:
		goto bl
	}
bm:
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if fj != 83 {
		goto a
	}
	goto p
bn:
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if fi != 68 {
		goto a
	}
	goto o
bo:
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if fh != 73 {
		goto a
	}
	goto n
bp:
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if fg != 73 {
		goto a
	}
	goto m
G:
	b = 22710716
	goto c
R:
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch fe - 67 {
	case 0:
		goto bq
	case 1:
		goto bp
	default:
		goto a
	case 15:
		goto bo
	case 16:
		goto bn
	case 19:
		goto bm
	}
H:
	b = 22714628
	goto c
br:
	e1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if e1 != 117 {
		goto a
	}
	e2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if e2 != 111 {
		goto a
	}
	e3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if e3 != 116 {
		goto a
	}
	e4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if e4 != 97 {
		goto a
	}
	e5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if e5 != 116 {
		goto a
	}
	e6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if e6 != 105 {
		goto a
	}
	e7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if e7 != 111 {
		goto a
	}
	e8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if e8 != 110 {
		goto a
	}
	e9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if e9 != 95 {
		goto a
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if fa != 77 {
		goto a
	}
	fb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if fb != 97 {
		goto a
	}
	fc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if fc != 114 {
		goto a
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if fd != 107 {
		goto a
	}
	goto H
bs:
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if eO != 97 {
		goto a
	}
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if eP != 116 {
		goto a
	}
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if eQ != 116 {
		goto a
	}
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if eR != 101 {
		goto a
	}
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if eS != 114 {
		goto a
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if eT != 110 {
		goto a
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if eU != 95 {
		goto a
	}
	eV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if eV != 83 {
		goto a
	}
	eW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if eW != 121 {
		goto a
	}
	eX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if eX != 110 {
		goto a
	}
	eY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if eY != 116 {
		goto a
	}
	eZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if eZ != 97 {
		goto a
	}
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if e0 != 120 {
		goto a
	}
	goto y
I:
	b = 22714652
	goto c
ad:
	en = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch en - 67 {
	case 0:
		goto bt
	default:
		goto a
	case 2:
		goto bu
	case 13:
		goto bs
	case 14:
		goto br
	}
ac:
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch dY - 66 {
	case 0:
		goto bv
	default:
		goto a
	case 5:
		goto bw
	}
bx:
	dT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if dT != 83 {
		goto a
	}
	dU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if dU != 112 {
		goto a
	}
	dV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if dV != 97 {
		goto a
	}
	dW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dW != 99 {
		goto a
	}
	dX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if dX != 101 {
		goto a
	}
	goto k
by:
	dO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if dO != 97 {
		goto a
	}
	dP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if dP != 116 {
		goto a
	}
	dQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if dQ != 95 {
		goto a
	}
	dR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dR != 87 {
		goto a
	}
	dS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if dS != 83 {
		goto a
	}
	goto z
J:
	b = 22761196
	goto c
V:
	dz = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch dz - 66 {
	case 0:
		goto bz
	default:
		goto a
	case 5:
		goto bA
	case 8:
		goto bB
	case 14:
		goto by
	case 21:
		goto bx
	}
ab:
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch c1 - 66 {
	case 0:
		goto bC
	default:
		goto a
	case 8:
		goto bD
	case 22:
		goto bE
	}
bF:
	cY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if cY != 100 {
		goto a
	}
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if cZ != 101 {
		goto a
	}
	c0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if c0 != 111 {
		goto a
	}
	goto j
bG:
	cV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if cV != 114 {
		goto a
	}
	cW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if cW != 101 {
		goto a
	}
	cX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cX != 115 {
		goto a
	}
	goto i
bH:
	cS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if cS != 97 {
		goto a
	}
	cT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if cT != 115 {
		goto a
	}
	cU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cU != 101 {
		goto a
	}
	goto A
K:
	b = 22730820
	goto c
bI:
	cP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if cP != 111 {
		goto a
	}
	cQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if cQ != 109 {
		goto a
	}
	cR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cR != 112 {
		goto a
	}
	goto K
bJ:
	cM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if cM != 75 {
		goto a
	}
	cN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if cN != 67 {
		goto a
	}
	cO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cO != 70 {
		goto a
	}
	goto h
bK:
	cJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if cJ != 115 {
		goto a
	}
	cK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if cK != 101 {
		goto a
	}
	cL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cL == 100 {
		goto bL
	}
	s = 0
bM:
	b = s
	goto c
bN:
	r = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if r == 73 {
		goto bF
	}
	if r != 112 {
		goto a
	}
	cG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if cG != 112 {
		goto a
	}
	cH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if cH != 101 {
		goto a
	}
	cI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cI != 114 {
		goto a
	}
	goto B
bO:
	cC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if cC != 84 {
		goto a
	}
	cD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if cD != 101 {
		goto a
	}
	cE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if cE != 114 {
		goto a
	}
	cF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cF != 109 {
		goto a
	}
	goto e
bP:
	cy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if cy != 77 {
		goto a
	}
	cz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if cz != 97 {
		goto a
	}
	cA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if cA != 114 {
		goto a
	}
	cB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cB != 107 {
		goto a
	}
	goto H
bQ:
	cu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if cu != 67 {
		goto a
	}
	cv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if cv != 104 {
		goto a
	}
	cw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if cw != 97 {
		goto a
	}
	cx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cx != 114 {
		goto a
	}
	goto F
bR:
	cq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if cq != 111 {
		goto a
	}
	cr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if cr != 119 {
		goto a
	}
	cs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if cs != 101 {
		goto a
	}
	ct = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ct != 114 {
		goto a
	}
	goto C
bS:
	p = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch p - 66 {
	case 0:
		goto bH
	case 1:
		goto bI
	case 2, 3, 4, 5, 6, 7, 8, 9, 10, 11, 12, 13:
		goto a
	case 14:
		goto bG
	default:
	}
	if p != 109 {
		goto a
	}
	cn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if cn != 111 {
		goto a
	}
	co = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if co != 106 {
		goto a
	}
	cp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cp == 105 {
		goto bT
	}
	q = 0
bU:
	b = q
	goto c
bV:
	cm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch cm - 87 {
	case 0:
		goto bJ
	default:
		goto a
	case 10:
		goto bK
	}
L:
	b = 22742692
	goto c
U:
	ch = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch ch - 65 {
	case 0:
		goto bW
	default:
		goto a
	case 2:
		goto bV
	case 4:
		goto bS
	case 11:
		goto bR
	case 13:
		goto bQ
	case 16:
		goto bP
	case 18:
		goto bO
	case 20:
		goto bN
	}
Z:
	bY = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch bY - 65 {
	case 0:
		goto bX
	default:
		goto a
	case 3:
		goto bY
	}
bZ:
	bX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bX != 83 {
		goto a
	}
	l = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if l == 84 {
		goto b0
	}
	n = 0
b1:
	if l == 66 {
		goto b2
	}
	o = n
b3:
	b = o
	goto c
b4:
	bV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bV != 73 {
		goto a
	}
	bW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bW != 68 {
		goto a
	}
	i = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if i == 83 {
		goto b5
	}
	j = 0
b6:
	if i == 67 {
		goto b7
	}
	k = j
b8:
	b = k
	goto c
b9:
	bS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bS != 101 {
		goto a
	}
	bT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bT != 114 {
		goto a
	}
	bU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if bU != 109 {
		goto a
	}
	goto w
ca:
	bP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bP != 97 {
		goto a
	}
	bQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bQ != 116 {
		goto a
	}
	bR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if bR == 104 {
		goto cb
	}
	h = 0
cc:
	b = h
	goto c
cd:
	g = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if g == 68 {
		goto bZ
	}
	if g != 100 {
		goto a
	}
	bN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bN != 101 {
		goto a
	}
	bO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if bO != 111 {
		goto a
	}
	goto v
ce:
	bK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bK != 77 {
		goto a
	}
	bL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bL != 111 {
		goto a
	}
	bM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if bM != 100 {
		goto a
	}
	goto I
cf:
	bH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bH != 97 {
		goto a
	}
	bI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bI != 115 {
		goto a
	}
	bJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if bJ == 104 {
		goto cg
	}
	f = 0
ch:
	b = f
	goto c
ci:
	bF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bF != 87 {
		goto a
	}
	bG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bG != 67 {
		goto a
	}
	c = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if c == 77 {
		goto cj
	}
	d = 0
ck:
	if c == 70 {
		goto cl
	}
	e = d
cm:
	b = e
	goto c
M:
	b = 22725140
	goto c
T:
	bB = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch bB - 65 {
	case 0:
		goto cn
	default:
		goto a
	case 2:
		goto ci
	case 3:
		goto cf
	case 4:
		goto ce
	case 8:
		goto cd
	case 12:
		goto ca
	case 19:
		goto b9
	case 23:
		goto b4
	}
ae:
	aU = int32(*(*uint8)(unsafe.Add(a, uint32(l0))))
	switch aU - 65 {
	case 0:
		goto co
	default:
		goto a
	case 4:
		goto cp
	case 6:
	}
	bn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bn != 114 {
		goto a
	}
	bo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bo != 97 {
		goto a
	}
	bp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if bp != 112 {
		goto a
	}
	bq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bq != 104 {
		goto a
	}
	br = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if br != 101 {
		goto a
	}
	bs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if bs != 109 {
		goto a
	}
	bt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bt != 101 {
		goto a
	}
	bu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bu != 95 {
		goto a
	}
	bv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bv != 69 {
		goto a
	}
	bw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if bw != 120 {
		goto a
	}
	bx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if bx != 116 {
		goto a
	}
	by = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if by != 101 {
		goto a
	}
	bz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if bz != 110 {
		goto a
	}
	bA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if bA != 100 {
		goto a
	}
	goto f
cp:
	a9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if a9 != 109 {
		goto a
	}
	ba = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if ba != 111 {
		goto a
	}
	bb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if bb != 106 {
		goto a
	}
	bc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if bc != 105 {
		goto a
	}
	bd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if bd != 95 {
		goto a
	}
	be = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if be != 67 {
		goto a
	}
	bf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if bf != 111 {
		goto a
	}
	bg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if bg != 109 {
		goto a
	}
	bh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if bh != 112 {
		goto a
	}
	bi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if bi != 111 {
		goto a
	}
	bj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if bj != 110 {
		goto a
	}
	bk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if bk != 101 {
		goto a
	}
	bl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if bl != 110 {
		goto a
	}
	bm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if bm != 116 {
		goto a
	}
	goto K
co:
	aV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if aV != 83 {
		goto a
	}
	aW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if aW != 67 {
		goto a
	}
	aX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if aX != 73 {
		goto a
	}
	aY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if aY != 73 {
		goto a
	}
	aZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if aZ != 95 {
		goto a
	}
	a0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if a0 != 72 {
		goto a
	}
	a1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if a1 != 101 {
		goto a
	}
	a2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if a2 != 120 {
		goto a
	}
	a3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if a3 != 95 {
		goto a
	}
	a4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if a4 != 68 {
		goto a
	}
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if a5 != 105 {
		goto a
	}
	a6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if a6 != 103 {
		goto a
	}
	a7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if a7 != 105 {
		goto a
	}
	a8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if a8 != 116 {
		goto a
	}
	goto M
cn:
	bC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bC != 72 {
		goto a
	}
	bD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if bD != 101 {
		goto a
	}
	bE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if bE != 120 {
		goto a
	}
	goto M
cj:
	d = 22749436
	goto ck
cl:
	e = 22755488
	goto cm
cg:
	f = 22750932
	goto ch
cb:
	h = 22761060
	goto cc
b5:
	j = 22697404
	goto b6
b7:
	k = 22747616
	goto b8
b0:
	n = 22689160
	goto b1
b2:
	o = 22751472
	goto b3
bY:
	b8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if b8 != 101 {
		goto a
	}
	b9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if b9 != 112 {
		goto a
	}
	ca = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if ca != 114 {
		goto a
	}
	cb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cb != 101 {
		goto a
	}
	cc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if cc != 99 {
		goto a
	}
	cd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if cd != 97 {
		goto a
	}
	ce = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ce != 116 {
		goto a
	}
	cf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if cf != 101 {
		goto a
	}
	cg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if cg != 100 {
		goto a
	}
	goto g
bX:
	bZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if bZ != 108 {
		goto a
	}
	b0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if b0 != 112 {
		goto a
	}
	b1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if b1 != 104 {
		goto a
	}
	b2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if b2 != 97 {
		goto a
	}
	b3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if b3 != 98 {
		goto a
	}
	b4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if b4 != 101 {
		goto a
	}
	b5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if b5 != 116 {
		goto a
	}
	b6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if b6 != 105 {
		goto a
	}
	b7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if b7 != 99 {
		goto a
	}
	goto L
bW:
	ci = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ci != 108 {
		goto a
	}
	cj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if cj != 112 {
		goto a
	}
	ck = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if ck != 104 {
		goto a
	}
	cl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if cl != 97 {
		goto a
	}
	goto L
bT:
	q = 22760196
	goto bU
bL:
	s = 22733856
	goto bM
bE:
	do = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if do != 73 {
		goto a
	}
	dp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if dp != 68 {
		goto a
	}
	dq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if dq != 95 {
		goto a
	}
	dr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dr != 67 {
		goto a
	}
	ds = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if ds != 111 {
		goto a
	}
	dt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if dt != 110 {
		goto a
	}
	du = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if du != 116 {
		goto a
	}
	dv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dv != 105 {
		goto a
	}
	dw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if dw != 110 {
		goto a
	}
	dx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if dx != 117 {
		goto a
	}
	dy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if dy == 101 {
		goto cq
	}
	u = 0
cr:
	b = u
	goto c
bD:
	dd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if dd != 111 {
		goto a
	}
	de = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if de != 105 {
		goto a
	}
	df = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if df != 110 {
		goto a
	}
	dg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dg != 95 {
		goto a
	}
	dh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if dh != 67 {
		goto a
	}
	di = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if di != 111 {
		goto a
	}
	dj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if dj != 110 {
		goto a
	}
	dk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if dk != 116 {
		goto a
	}
	dl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if dl != 114 {
		goto a
	}
	dm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if dm != 111 {
		goto a
	}
	dn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if dn != 108 {
		goto a
	}
	goto J
bC:
	c2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if c2 != 105 {
		goto a
	}
	c3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if c3 != 100 {
		goto a
	}
	c4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if c4 != 105 {
		goto a
	}
	c5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if c5 != 95 {
		goto a
	}
	c6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if c6 != 67 {
		goto a
	}
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if c7 != 111 {
		goto a
	}
	c8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if c8 != 110 {
		goto a
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if c9 != 116 {
		goto a
	}
	da = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if da != 114 {
		goto a
	}
	db = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if db != 111 {
		goto a
	}
	dc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if dc == 108 {
		goto cs
	}
	t = 0
ct:
	b = t
	goto c
cs:
	t = 22714852
	goto ct
cq:
	u = 22747616
	goto cr
bB:
	dJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if dJ != 111 {
		goto a
	}
	dK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if dK != 105 {
		goto a
	}
	dL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if dL != 110 {
		goto a
	}
	dM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dM != 95 {
		goto a
	}
	dN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if dN != 67 {
		goto a
	}
	goto J
bA:
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if dE != 114 {
		goto a
	}
	dF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if dF != 95 {
		goto a
	}
	dG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if dG != 69 {
		goto a
	}
	dH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dH != 120 {
		goto a
	}
	dI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if dI == 116 {
		goto f
	}
	goto a
bz:
	dA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if dA != 105 {
		goto a
	}
	dB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if dB != 100 {
		goto a
	}
	dC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if dC != 105 {
		goto a
	}
	dD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if dD != 95 {
		goto a
	}
	v = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if v == 77 {
		goto cu
	}
	w = 0
cv:
	if v == 67 {
		goto cw
	}
	x = w
cx:
	b = x
	goto c
cu:
	w = 22732348
	goto cv
cw:
	x = 22714852
	goto cx
bw:
	eb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if eb != 114 {
		goto a
	}
	ec = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if ec != 97 {
		goto a
	}
	ed = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if ed != 112 {
		goto a
	}
	ee = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ee != 104 {
		goto a
	}
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if ef != 101 {
		goto a
	}
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if eg != 109 {
		goto a
	}
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if eh != 101 {
		goto a
	}
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ei != 95 {
		goto a
	}
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if ej != 66 {
		goto a
	}
	ek = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if ek != 97 {
		goto a
	}
	el = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if el != 115 {
		goto a
	}
	em = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if em != 101 {
		goto a
	}
	goto l
bv:
	dZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if dZ != 105 {
		goto a
	}
	d0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if d0 != 100 {
		goto a
	}
	d1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if d1 != 105 {
		goto a
	}
	d2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if d2 != 95 {
		goto a
	}
	d3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if d3 != 77 {
		goto a
	}
	d4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if d4 != 105 {
		goto a
	}
	d5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if d5 != 114 {
		goto a
	}
	d6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if d6 != 114 {
		goto a
	}
	d7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if d7 != 111 {
		goto a
	}
	d8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if d8 != 114 {
		goto a
	}
	d9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if d9 != 101 {
		goto a
	}
	ea = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ea == 100 {
		goto cy
	}
	y = 0
cz:
	b = y
	goto c
cy:
	y = 22732348
	goto cz
bu:
	eB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if eB != 109 {
		goto a
	}
	eC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if eC != 111 {
		goto a
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if eD != 106 {
		goto a
	}
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if eE != 105 {
		goto a
	}
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if eF != 95 {
		goto a
	}
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if eG != 77 {
		goto a
	}
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if eH != 111 {
		goto a
	}
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if eI != 100 {
		goto a
	}
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if eJ != 105 {
		goto a
	}
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if eK != 102 {
		goto a
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if eL != 105 {
		goto a
	}
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if eM != 101 {
		goto a
	}
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if eN != 114 {
		goto a
	}
	goto I
bt:
	eo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if eo != 97 {
		goto a
	}
	ep = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if ep != 115 {
		goto a
	}
	eq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if eq != 101 {
		goto a
	}
	er = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if er != 95 {
		goto a
	}
	es = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if es != 73 {
		goto a
	}
	et = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if et != 103 {
		goto a
	}
	eu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if eu != 110 {
		goto a
	}
	ev = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ev != 111 {
		goto a
	}
	ew = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if ew != 114 {
		goto a
	}
	ex = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if ex != 97 {
		goto a
	}
	ey = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if ey != 98 {
		goto a
	}
	ez = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if ez != 108 {
		goto a
	}
	eA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if eA != 101 {
		goto a
	}
	goto G
bq:
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ff != 73 {
		goto a
	}
	goto G
bl:
	fU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if fU != 111 {
		goto a
	}
	fV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if fV != 110 {
		goto a
	}
	fW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if fW != 99 {
		goto a
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if fX != 104 {
		goto a
	}
	fY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if fY != 97 {
		goto a
	}
	fZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if fZ != 114 {
		goto a
	}
	f0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if f0 != 97 {
		goto a
	}
	f1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if f1 != 99 {
		goto a
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if f2 != 116 {
		goto a
	}
	f3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if f3 != 101 {
		goto a
	}
	f4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if f4 != 114 {
		goto a
	}
	f5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if f5 != 95 {
		goto a
	}
	f6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if f6 != 67 {
		goto a
	}
	f7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if f7 != 111 {
		goto a
	}
	f8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if f8 != 100 {
		goto a
	}
	f9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if f9 != 101 {
		goto a
	}
	ga = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if ga != 95 {
		goto a
	}
	gb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if gb != 80 {
		goto a
	}
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if gc != 111 {
		goto a
	}
	gd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if gd != 105 {
		goto a
	}
	ge = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if ge != 110 {
		goto a
	}
	gf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if gf != 116 {
		goto a
	}
	goto F
bk:
	fy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if fy != 111 {
		goto a
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if fz != 103 {
		goto a
	}
	fA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if fA != 105 {
		goto a
	}
	fB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if fB != 99 {
		goto a
	}
	fC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if fC != 97 {
		goto a
	}
	fD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if fD != 108 {
		goto a
	}
	fE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if fE != 95 {
		goto a
	}
	fF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if fF != 79 {
		goto a
	}
	fG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if fG != 114 {
		goto a
	}
	fH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if fH != 100 {
		goto a
	}
	fI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if fI != 101 {
		goto a
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if fJ != 114 {
		goto a
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if fK != 95 {
		goto a
	}
	fL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if fL != 69 {
		goto a
	}
	fM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if fM != 120 {
		goto a
	}
	fN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if fN != 99 {
		goto a
	}
	fO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if fO != 101 {
		goto a
	}
	fP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if fP != 112 {
		goto a
	}
	fQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if fQ != 116 {
		goto a
	}
	fR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if fR != 105 {
		goto a
	}
	fS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if fS != 111 {
		goto a
	}
	fT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if fT != 110 {
		goto a
	}
	goto E
bj:
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if fl != 104 {
		goto a
	}
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if fm != 97 {
		goto a
	}
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if fn != 110 {
		goto a
	}
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if fo != 103 {
		goto a
	}
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if fp != 101 {
		goto a
	}
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if fq != 115 {
		goto a
	}
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if fr != 95 {
		goto a
	}
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if fs != 87 {
		goto a
	}
	ft = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if ft != 104 {
		goto a
	}
	fu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if fu != 101 {
		goto a
	}
	fv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if fv != 110 {
		goto a
	}
	fw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if fw != 95 {
		goto a
	}
	fx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	switch fx - 67 {
	case 0:
		goto bi
	default:
		goto a
	case 9:
		goto bh
	case 17:
		goto bg
	case 18:
		goto bf
	}
bd:
	z = 22755488
	goto be
ba:
	A = 22749436
	goto bb
a8:
	g4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if g4 != 79 {
		goto a
	}
	g5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g5 != 69 {
		goto a
	}
	goto E
a7:
	g2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if g2 != 101 {
		goto a
	}
	g3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g3 != 120 {
		goto a
	}
	goto D
a6:
	g0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if g0 != 120 {
		goto a
	}
	g1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if g1 != 116 {
		goto a
	}
	goto x
a5:
	gZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	switch gZ - 101 {
	case 0:
		goto a3
	default:
		goto a
	case 4:
		goto a2
	}
a4:
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if gX != 87 {
		goto a
	}
	gY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	switch gY - 76 {
	case 0:
		goto q
	default:
		goto a
	case 8:
		goto r
	case 9:
		goto s
	}
aY:
	C = 22701780
	goto aZ
a0:
	D = 22719664
	goto a1
aW:
	hB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if hB != 101 {
		goto a
	}
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if hC != 102 {
		goto a
	}
	hD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if hD != 97 {
		goto a
	}
	hE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if hE != 117 {
		goto a
	}
	hF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if hF != 108 {
		goto a
	}
	hG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if hG != 116 {
		goto a
	}
	hH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if hH != 95 {
		goto a
	}
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if hI != 73 {
		goto a
	}
	hJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if hJ != 103 {
		goto a
	}
	hK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if hK != 110 {
		goto a
	}
	hL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if hL != 111 {
		goto a
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if hM != 114 {
		goto a
	}
	hN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if hN != 97 {
		goto a
	}
	hO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if hO != 98 {
		goto a
	}
	hP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if hP != 108 {
		goto a
	}
	hQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if hQ != 101 {
		goto a
	}
	hR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if hR != 95 {
		goto a
	}
	hS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if hS != 67 {
		goto a
	}
	hT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if hT != 111 {
		goto a
	}
	hU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if hU != 100 {
		goto a
	}
	hV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if hV != 101 {
		goto a
	}
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if hW != 95 {
		goto a
	}
	hX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	if hX != 80 {
		goto a
	}
	hY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if hY != 111 {
		goto a
	}
	hZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if hZ != 105 {
		goto a
	}
	h0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if h0 != 110 {
		goto a
	}
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if h1 == 116 {
		goto m
	}
	goto a
aV:
	ha = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ha != 104 {
		goto a
	}
	hb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if hb != 97 {
		goto a
	}
	hc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if hc != 110 {
		goto a
	}
	hd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if hd != 103 {
		goto a
	}
	he = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if he != 101 {
		goto a
	}
	hf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if hf != 115 {
		goto a
	}
	hg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if hg != 95 {
		goto a
	}
	hh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if hh != 87 {
		goto a
	}
	hi = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if hi != 104 {
		goto a
	}
	hj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if hj != 101 {
		goto a
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if hk != 110 {
		goto a
	}
	hl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if hl != 95 {
		goto a
	}
	hm = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if hm != 78 {
		goto a
	}
	hn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if hn != 70 {
		goto a
	}
	ho = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if ho != 75 {
		goto a
	}
	hp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if hp != 67 {
		goto a
	}
	hq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if hq != 95 {
		goto a
	}
	hr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if hr != 67 {
		goto a
	}
	hs = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if hs != 97 {
		goto a
	}
	ht = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+20)))
	if ht != 115 {
		goto a
	}
	hu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+21)))
	if hu != 101 {
		goto a
	}
	hv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+22)))
	if hv != 102 {
		goto a
	}
	hw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+23)))
	if hw != 111 {
		goto a
	}
	hx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+24)))
	if hx != 108 {
		goto a
	}
	hy = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+25)))
	if hy != 100 {
		goto a
	}
	hz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+26)))
	if hz != 101 {
		goto a
	}
	hA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+27)))
	if hA == 100 {
		goto h
	}
	goto a
aU:
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ib != 101 {
		goto a
	}
	ic = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if ic != 120 {
		goto a
	}
	id = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if id != 95 {
		goto a
	}
	ie = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if ie != 68 {
		goto a
	}
	ig = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if ig != 105 {
		goto a
	}
	ih = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if ih != 103 {
		goto a
	}
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if ii != 105 {
		goto a
	}
	ij = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ij != 116 {
		goto a
	}
	goto D
aT:
	h3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if h3 != 105 {
		goto a
	}
	h4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if h4 != 97 {
		goto a
	}
	h5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if h5 != 99 {
		goto a
	}
	h6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if h6 != 114 {
		goto a
	}
	h7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if h7 != 105 {
		goto a
	}
	h8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if h8 != 116 {
		goto a
	}
	h9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if h9 != 105 {
		goto a
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ia == 99 {
		goto t
	}
	goto a
aP:
	E = 22697404
	goto aQ
aN:
	iJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if iJ != 109 {
		goto a
	}
	iK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if iK != 111 {
		goto a
	}
	iL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if iL != 106 {
		goto a
	}
	iM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if iM != 105 {
		goto a
	}
	iN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if iN != 95 {
		goto a
	}
	iO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if iO != 77 {
		goto a
	}
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if iP != 111 {
		goto a
	}
	iQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if iQ != 100 {
		goto a
	}
	iR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if iR != 105 {
		goto a
	}
	iS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if iS != 102 {
		goto a
	}
	iT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if iT != 105 {
		goto a
	}
	iU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if iU != 101 {
		goto a
	}
	iV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if iV != 114 {
		goto a
	}
	iW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if iW != 95 {
		goto a
	}
	iX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if iX != 66 {
		goto a
	}
	iY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if iY != 97 {
		goto a
	}
	iZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if iZ != 115 {
		goto a
	}
	i0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if i0 != 101 {
		goto a
	}
	goto A
aL:
	F = 22751472
	goto aM
aI:
	ka = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if ka != 97 {
		goto a
	}
	kb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if kb != 114 {
		goto a
	}
	kc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if kc != 105 {
		goto a
	}
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if kd != 97 {
		goto a
	}
	ke = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if ke != 116 {
		goto a
	}
	kf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if kf != 105 {
		goto a
	}
	kg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if kg != 111 {
		goto a
	}
	kh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if kh != 110 {
		goto a
	}
	ki = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if ki != 95 {
		goto a
	}
	kj = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if kj != 83 {
		goto a
	}
	kk = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if kk != 101 {
		goto a
	}
	kl = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if kl != 108 {
		goto a
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if km != 101 {
		goto a
	}
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if kn != 99 {
		goto a
	}
	ko = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if ko != 116 {
		goto a
	}
	kp = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if kp != 111 {
		goto a
	}
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if kq == 114 {
		goto p
	}
	goto a
aH:
	jT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if jT != 101 {
		goto a
	}
	jU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if jU != 103 {
		goto a
	}
	jV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if jV != 105 {
		goto a
	}
	jW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if jW != 111 {
		goto a
	}
	jX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if jX != 110 {
		goto a
	}
	jY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if jY != 97 {
		goto a
	}
	jZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if jZ != 108 {
		goto a
	}
	j0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if j0 != 95 {
		goto a
	}
	j1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if j1 != 73 {
		goto a
	}
	j2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if j2 != 110 {
		goto a
	}
	j3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if j3 != 100 {
		goto a
	}
	j4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if j4 != 105 {
		goto a
	}
	j5 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if j5 != 99 {
		goto a
	}
	j6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if j6 != 97 {
		goto a
	}
	j7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if j7 != 116 {
		goto a
	}
	j8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if j8 != 111 {
		goto a
	}
	j9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if j9 == 114 {
		goto n
	}
	goto a
aG:
	jC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if jC != 109 {
		goto a
	}
	jD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if jD != 111 {
		goto a
	}
	jE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if jE != 106 {
		goto a
	}
	jF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if jF != 105 {
		goto a
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if jG != 95 {
		goto a
	}
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if jH != 80 {
		goto a
	}
	jI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if jI != 114 {
		goto a
	}
	jJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if jJ != 101 {
		goto a
	}
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if jK != 115 {
		goto a
	}
	jL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if jL != 101 {
		goto a
	}
	jM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if jM != 110 {
		goto a
	}
	jN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if jN != 116 {
		goto a
	}
	jO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if jO != 97 {
		goto a
	}
	jP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if jP != 116 {
		goto a
	}
	jQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if jQ != 105 {
		goto a
	}
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if jR != 111 {
		goto a
	}
	jS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if jS == 110 {
		goto i
	}
	goto a
aF:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if kZ != 97 {
		goto a
	}
	k0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if k0 != 116 {
		goto a
	}
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if k1 != 95 {
		goto a
	}
	k2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if k2 != 83 {
		goto a
	}
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if k3 != 121 {
		goto a
	}
	k4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if k4 != 110 {
		goto a
	}
	goto y
aE:
	kT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if kT != 114 {
		goto a
	}
	kU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if kU != 95 {
		goto a
	}
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if kV != 66 {
		goto a
	}
	kW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if kW != 97 {
		goto a
	}
	kX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if kX != 115 {
		goto a
	}
	kY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if kY == 101 {
		goto l
	}
	goto a
aD:
	kN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if kN != 120 {
		goto a
	}
	kO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if kO != 116 {
		goto a
	}
	kP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if kP != 80 {
		goto a
	}
	kQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if kQ != 105 {
		goto a
	}
	kR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if kR != 99 {
		goto a
	}
	kS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if kS == 116 {
		goto u
	}
	goto a
aB:
	G = 22714688
	goto aC
az:
	lc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if lc != 120 {
		goto a
	}
	ld = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if ld != 116 {
		goto a
	}
	le = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if le != 101 {
		goto a
	}
	lf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if lf != 110 {
		goto a
	}
	lg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if lg != 100 {
		goto a
	}
	lh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if lh != 101 {
		goto a
	}
	li = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if li != 114 {
		goto a
	}
	goto x
ax:
	H = 22701780
	goto ay
av:
	lK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if lK != 101 {
		goto a
	}
	lL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if lL != 114 {
		goto a
	}
	lM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if lM != 109 {
		goto a
	}
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if lN != 105 {
		goto a
	}
	lO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if lO != 110 {
		goto a
	}
	lP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if lP != 97 {
		goto a
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if lQ != 108 {
		goto a
	}
	lR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if lR != 95 {
		goto a
	}
	lS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if lS != 80 {
		goto a
	}
	lT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if lT != 117 {
		goto a
	}
	lU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if lU != 110 {
		goto a
	}
	lV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if lV != 99 {
		goto a
	}
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if lW != 116 {
		goto a
	}
	lX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if lX != 117 {
		goto a
	}
	lY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if lY != 97 {
		goto a
	}
	lZ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if lZ != 116 {
		goto a
	}
	l2 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if l2 != 105 {
		goto a
	}
	l3 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if l3 != 111 {
		goto a
	}
	l4 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if l4 != 110 {
		goto a
	}
	goto w
au:
	lr = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if lr != 68 {
		goto a
	}
	ls = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if ls != 83 {
		goto a
	}
	lt = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if lt != 95 {
		goto a
	}
	lu = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if lu != 84 {
		goto a
	}
	lv = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if lv != 114 {
		goto a
	}
	lw = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if lw != 105 {
		goto a
	}
	lx = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if lx != 110 {
		goto a
	}
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if ly != 97 {
		goto a
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if lz != 114 {
		goto a
	}
	lA = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if lA != 121 {
		goto a
	}
	lB = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if lB != 95 {
		goto a
	}
	lC = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if lC != 79 {
		goto a
	}
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if lD != 112 {
		goto a
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if lE != 101 {
		goto a
	}
	lF = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if lF != 114 {
		goto a
	}
	lG = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if lG != 97 {
		goto a
	}
	lH = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+17)))
	if lH != 116 {
		goto a
	}
	lI = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+18)))
	if lI != 111 {
		goto a
	}
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+19)))
	if lJ == 114 {
		goto cA
	}
	I = 0
cB:
	b = I
	goto c
cA:
	I = 22689160
	goto cB
at:
	J = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if J == 68 {
		goto ao
	}
	if J != 100 {
		goto a
	}
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if l6 != 101 {
		goto a
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if l7 != 111 {
		goto a
	}
	l8 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if l8 != 103 {
		goto a
	}
	l9 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if l9 != 114 {
		goto a
	}
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if ma != 97 {
		goto a
	}
	mb = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if mb != 112 {
		goto a
	}
	mc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if mc != 104 {
		goto a
	}
	md = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if md != 105 {
		goto a
	}
	me = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if me != 99 {
		goto a
	}
	goto v
ap:
	K = 22719664
	goto aq
an:
	mJ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+1)))
	if mJ != 101 {
		goto a
	}
	mK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+2)))
	if mK != 110 {
		goto a
	}
	mL = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+3)))
	if mL != 116 {
		goto a
	}
	mM = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+4)))
	if mM != 101 {
		goto a
	}
	mN = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+5)))
	if mN != 110 {
		goto a
	}
	mO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+6)))
	if mO != 99 {
		goto a
	}
	mP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+7)))
	if mP != 101 {
		goto a
	}
	mQ = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if mQ != 95 {
		goto a
	}
	mR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+9)))
	if mR != 84 {
		goto a
	}
	mS = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+10)))
	if mS != 101 {
		goto a
	}
	mT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+11)))
	if mT != 114 {
		goto a
	}
	mU = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+12)))
	if mU != 109 {
		goto a
	}
	mV = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+13)))
	if mV != 105 {
		goto a
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+14)))
	if mW != 110 {
		goto a
	}
	mX = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+15)))
	if mX != 97 {
		goto a
	}
	mY = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+16)))
	if mY != 108 {
		goto a
	}
	goto e
	goto e
}
func Fn3076(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32, l4 int32, l5 int32) int32 {
	c := m.StepsLeft
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	a := m.M
	var jW, cX, eI, jX, jY, jZ, d, e, k, l, q, i, j, h, u, v int32
	var r, s, z, eJ, j0, j1, cY, j2, j3, j4, j5, j6, j7, j8, j9, bt int32
	var ka, eK, kb, kc, eL, kd, ke, eM, bu, eN, cg, kf, w, bv, at, kg int32
	var kh, ki, eO, kj, eP, kk, kl, a4, km, eQ, bw, kn, cZ, bx, ko, c0 int32
	var eR, eS, kp, eT, eU, kq, kr, ks, aa, eV, kt, eW, eX, ab, eY, ku int32
	var kv, eZ, kw, kx, e0, e1, e2, e3, e4, au, ky, kz, e5, kA, kB, A int32
	var ac, kC, b, c1, e6, e7, kD, e8, kE, kF, e9, G, c2, a5, fa, av int32
	var fb, fc, aw, fd, kG, kH, c3, kI, kJ, kK, kL, kM, kN, kO, kP, by int32
	var ax, kQ, kR, kS, fe, H, ff, c4, kT, c5, c6, ay, kU, fg, kV, fh int32
	var ad, ch, fi, fj, c7, bz, fk, fl, P, Q, fm, az, fn, kW, kX, c8 int32
	var kY, kZ, k0, k1, k2, k3, k4, k5, bA, fo, fp, aA, aB, k6, k7, k8 int32
	var fq, fr, fs, k9, ft, la, fu, fv, a6, ci, E, fw, c9, lb, cj, bB int32
	var lc, fx, ld, da, db, aC, a7, fy, fz, fA, aD, fB, fC, dc, le, lf int32
	var fD, fE, lg, lh, li, lj, fF, lk, fG, ll, lm, dd, fH, ln, lo, de int32
	var lp, lq, lr, ls, lt, lu, lv, lw, bC, a8, bD, lx, aE, ck, ly, fI int32
	var df, fJ, lz, fK, fL, lA, fM, dg, fN, lB, fO, fP, dh, cl, fQ, di int32
	var fR, dj, lC, lD, bE, cm, fS, fT, lE, bF, lF, fU, dk, I, fV, aF int32
	var aG, fW, fX, fY, lG, fZ, f0, dl, f1, a9, aH, f2, f3, lH, lI, f4 int32
	var f5, dm, f6, J, lJ, dn, do, f7, cn, lK, lL, f8, f9, ga, lM, lN int32
	var lO, dp, dq, gb, ba, g, gc, gd, aI, ge, gf, co, gg, lP, lQ, dr int32
	var lR, lS, lT, lU, lV, lW, lX, lY, bG, bb, bH, lZ, aJ, cp, l6, gh int32
	var gi, ds, l7, gj, gk, l8, gl, gm, dt, l9, gn, gp, du, cq, gq, f int32
	var B, R, ma, F, mb, mc, gr, gs, dv, md, bI, gt, gu, gv, dw, gw int32
	var me, mf, gx, gy, mg, dx, gz, cr, gA, gB, dy, dz, gC, gD, mh, gE int32
	var gF, gG, gH, gI, dA, gJ, dB, dC, gK, gL, gM, gN, mi, gO, gP, gQ int32
	var dD, gR, bJ, bK, dE, gS, mj, mk, dF, gT, ml, mm, mn, dG, gU, mo int32
	var mp, mq, mr, ms, mt, mu, mv, dH, mw, S, mx, my, mz, mA, mB, mC int32
	var mD, mE, gV, dI, mF, mG, bL, cs, gW, gX, mH, bM, mI, gY, o, gZ int32
	var dJ, mJ, mK, g0, g1, mL, g2, g3, g4, mM, mN, mO, g5, mP, g6, mQ int32
	var mR, dK, bN, mS, mT, mU, mV, g7, K, ct, C, mW, dL, dM, dN, mX int32
	var x, g8, cu, aK, mY, mZ, m0, g9, m1, ha, hb, hc, hd, m2, he, m3 int32
	var m4, m5, cv, hf, hg, hh, hi, m6, m7, hj, bc, hk, cw, hl, cx, dO int32
	var hm, hn, ho, cy, aL, hp, m8, m9, dP, na, nb, nc, nd, ne, nf, ng int32
	var nh, bO, bd, bP, ni, aM, cz, nj, hq, hr, dQ, nk, hs, ht, nl, hu int32
	var hv, dR, nm, hw, hx, dS, cA, hy, dT, aN, hz, nn, no, dU, np, nq int32
	var nr, ns, nt, nu, nv, nw, bQ, nx, L, be, ny, nz, hA, nA, hB, n int32
	var hC, bf, hD, nB, nC, hE, dV, dW, dX, hF, nD, nE, nF, nG, nH, nI int32
	var hG, nJ, nK, T, hH, nL, nM, nN, nO, nP, dY, hI, nQ, nR, nS, dZ int32
	var nT, nU, hJ, nV, d0, N, hK, aO, aP, hL, hM, hN, nW, hO, hP, d1 int32
	var hQ, bg, aQ, hR, hS, nX, nY, hT, hU, d2, hV, O, nZ, d3, n0, cB int32
	var d4, n1, y, hW, cC, aR, n2, n3, n4, hX, n5, hY, hZ, h0, h1, n6 int32
	var h2, n7, n8, n9, cD, h3, h4, h5, h6, oa, ob, h7, h8, bh, h9, ia int32
	var cE, ib, cF, d5, ic, id, ie, cG, ae, ig, ih, oc, od, d6, oe, of int32
	var og, oh, oi, oj, ok, ol, bR, bi, bS, om, aS, cH, on, ii, d7, ij int32
	var oo, ik, il, op, im, d8, in, oq, io, ip, d9, cI, iq, cJ, aT, ir int32
	var or, os, ea, ot, ou, ov, ow, ox, oy, oz, oA, bT, oB, oC, is, oD int32
	var oE, oF, oG, oH, it, oI, eb, oJ, oK, oL, oM, oN, oO, iu, iv, iw int32
	var oP, af, ec, oQ, ed, oR, oS, oT, oU, oV, oW, ix, iy, iz, ee, iA int32
	var iB, iC, iD, iE, iF, iG, cK, iH, ef, ag, cL, iI, iJ, iK, eg, bU int32
	var iL, iM, U, V, iN, aU, iO, oX, oY, eh, oZ, o0, o1, o2, o3, o4 int32
	var o5, o6, bV, iP, iQ, bj, bk, o7, o8, iR, ei, iS, iT, o9, ej, iU int32
	var pa, pb, pc, pd, pe, iV, iW, pf, pg, ph, pi, pj, pk, iX, ek, pl int32
	var pm, pn, po, iY, iZ, i0, pp, pq, i1, i2, i3, pr, ps, el, pt, pu int32
	var i4, i5, bW, i6, bX, i7, aV, i8, pv, pw, em, px, py, pz, pA, pB int32
	var pC, pD, pE, bY, i9, aW, pF, pG, pH, ja, pI, pJ, pK, pL, pM, en int32
	var pN, pO, jb, jc, bZ, b0, b1, b2, b3, bl, bm, bn, b4, b5, b6, b7 int32
	var bo, jd, pP, pQ, je, pR, W, aX, jf, pS, pT, eo, pU, pV, pW, pX int32
	var pY, pZ, p0, p1, b8, p2, p3, p4, p5, cM, jg, D, jh, b9, ji, ca int32
	var cN, p6, ep, p7, p8, p9, qa, qb, qc, qd, qe, qf, qg, p, jj, bp int32
	var jk, qh, qi, jl, eq, er, es, jm, qj, qk, ql, qm, qn, jn, cb, cO int32
	var qo, et, qp, qq, qr, qs, qt, qu, qv, qw, qx, qy, t, jo, cP, qz int32
	var qA, jp, eu, jq, jr, js, qB, qC, qD, qE, qF, jt, ju, cc, cQ, qG int32
	var ev, qH, qI, qJ, qK, qL, qM, qN, qO, qP, qQ, jv, qR, qS, qT, qU int32
	var qV, jw, qW, qX, qY, qZ, jx, q0, q1, q2, q3, q4, cR, jy, ah, ai int32
	var aj, ak, al, am, an, ao, ap, X, aq, ar, as, jz, jA, jB, jC, jD int32
	var jE, jF, ew, jG, ex, jH, jI, jJ, jK, jL, cd, ce int32
	var cf, jM, bq, jN, q5, ey, q6, q7, aY, cS, q8, q9, Y, ez, ra, eA int64
	var aZ, a0, eB, rb, jO, rc, rd, cT, eC, re, br, eD, eE, rf, rg, cU int64
	var cV, rh, a1, jP, cW, ri, rj, Z, eF, rk, eG, bs, a2, rl, rm, a3 int64
	var jQ, eH, jR, jS, jT, jU, jV int64
	_, _, _, _ = kt, nK, nT, oH
	jW = m.G0
	cX = jW - 16
	m.G0 = cX
	eI = *(*int32)(unsafe.Add(a, uint32(l4)))
	if eI == 0 {
		goto a1
	}
	jX = *(*int32)(unsafe.Add(a, uint32(l5)+4))
	jY = *(*int32)(unsafe.Add(a, uint32(l5)))
	jZ = *(*int32)(unsafe.Add(a, uint32(l4)+4))
	d = l0
	e = l1
	k = l2
	l = l3
	q = jZ
	i = 0
	j = jY
	h = cX
	u = jX
	v = eI
	r = l3 + 24
	s = l3 + 12
a2:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	z = *(*int32)(unsafe.Add(a, uint32(q)))
	switch int32(uint32(z) >> 28) {
	case 0:
		goto a3
	case 1, 2:
		goto a4
	case 3:
		goto a5
	case 4:
		goto a6
	case 5:
		goto a7
	case 6:
		goto a8
	case 7:
		goto a9
	case 8:
		goto ba
	default:
		jz = d
		jA = e
		jB = k
		jC = l
		jD = q
		jE = i
		jF = j
		ew = h
		jG = u
		ex = v
		jH = r
		jI = s
	}
bb:
	jJ = 4
	jK = 1
	jL = jE + jK
	if ex != jL {
		d = jz
		e = jA
		k = jB
		l = jC
		q = jD + jJ
		i = jL
		j = jF
		h = ew
		u = jG + jJ
		v = ex
		r = jH
		s = jI
		goto a2
	}
	cd = jK
	ce = ew
E:
	m.G0 = ce + 16
	m.StepsLeft = c
	return cd
b:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8618512
	base.Wasm_trap_unreachable()
	for {
	}
c:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619069
	base.Wasm_trap_unreachable()
	for {
	}
a1:
	cd = 1
	ce = cX
	goto E
g:
	*(*int32)(unsafe.Add(a, uint32(X))) = an
	jz = ah
	jA = ai
	jB = aj
	jC = ak
	jD = al
	jE = am
	jF = ao
	ew = ap
	jG = X
	ex = aq
	jH = ar
	jI = as
	goto bb
al:
	if uint32(j) <= uint32(i) {
		goto c
	}
	ah = d
	ai = e
	aj = k
	ak = l
	al = q
	am = i
	an = jy | 1
	ao = j
	ap = h
	X = u
	aq = v
	ar = r
	as = s
	goto g
X:
	if cR != 0 {
		jy = cR
		goto al
	}
	cd = 0
	ce = h
	goto E
bc:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8591006
	base.Wasm_trap_unreachable()
	for {
	}
ba:
	if uint32(j) <= uint32(i) {
		goto c
	}
	q1 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	q2 = *(*int32)(unsafe.Add(a, uint32(q1)+72))
	q3 = *(*int32)(unsafe.Add(a, uint32(q2+56)))
	q4 = *(*int32)(unsafe.Add(a, uint32(q3)+832))
	ah = d
	ai = e
	aj = k
	ak = l
	al = q
	am = i
	an = q4 | 7
	ao = j
	ap = h
	X = u
	aq = v
	ar = r
	as = s
	goto g
a9:
	if uint32(j) <= uint32(i) {
		goto c
	}
	qX = *(*int32)(unsafe.Add(a, uint32(l)+16))
	qY = *(*int32)(unsafe.Add(a, uint32(l)+36))
	qZ = *(*int32)(unsafe.Add(a, uint32(l)+8))
	if qZ == 1 {
		goto bd
	}
	jx = qX + (z&268435455-qY)<<2
be:
	q0 = *(*int32)(unsafe.Add(a, uint32(jx)))
	ah = d
	ai = e
	aj = k
	ak = l
	al = q
	am = i
	an = q0
	ao = j
	ap = h
	X = u
	aq = v
	ar = r
	as = s
	goto g
a8:
	if uint32(j) <= uint32(i) {
		goto c
	}
	qT = *(*int32)(unsafe.Add(a, uint32(l)+28))
	qU = *(*int32)(unsafe.Add(a, uint32(l)+40))
	qV = *(*int32)(unsafe.Add(a, uint32(l)+20))
	if qV == 1 {
		goto bf
	}
	jw = qT + (z&268435455-qU)<<2
bg:
	qW = *(*int32)(unsafe.Add(a, uint32(jw)))
	ah = d
	ai = e
	aj = k
	ak = l
	al = q
	am = i
	an = qW | 7
	ao = j
	ap = h
	X = u
	aq = v
	ar = r
	as = s
	goto g
a7:
	jd = z & 268435455
	pP = *(*int32)(unsafe.Add(a, uint32(k)+116))
	if uint32(pP) <= uint32(jd) {
		goto c
	}
	pQ = *(*int32)(unsafe.Add(a, uint32(k)+120))
	je = pQ + jd<<3
	pR = m.G0
	W = pR - 16
	m.G0 = W
	aX = *(*int32)(unsafe.Add(a, uint32(je)))
	if aX&-268435456 == 268435456 {
		goto bh
	}
	eo = aX & -268238848
	if eo != 537001984 {
		goto bi
	}
	pY = *(*int32)(unsafe.Add(a, uint32(d)+112))
	pZ = *(*int32)(unsafe.Add(a, uint32(pY)+uint32(_consts[1])))
	b8 = pZ + aX&65535<<2
F:
	p2 = *(*int32)(unsafe.Add(a, uint32(d)+24))
	p3 = *(*int32)(unsafe.Add(a, uint32(b8)))
	*(*int32)(unsafe.Add(a, uint32(d)+24)) = W + 4
	*(*int32)(unsafe.Add(a, uint32(W)+4)) = d + 24
	*(*int32)(unsafe.Add(a, uint32(W)+12)) = p3
	*(*int32)(unsafe.Add(a, uint32(W)+8)) = p2
	p4 = *(*int32)(unsafe.Add(a, uint32(je)+4))
	p5 = m.G0
	cM = p5 - 16
	m.G0 = cM
	jg = 8637760
	m.StepsLeft = c - 1
	D = Fn5544(m, d, 1, jg, jg)
	a = m.M
	c = m.StepsLeft
	if D != 0 {
		goto bj
	}
bk:
	jv = 16
	m.G0 = cM + jv
	qR = *(*int32)(unsafe.Add(a, uint32(W)+4))
	qS = *(*int32)(unsafe.Add(a, uint32(W)+8))
	*(*int32)(unsafe.Add(a, uint32(qR))) = qS
	m.G0 = W + jv
	if D == 0 {
		goto bl
	}
	if uint32(i) < uint32(j) {
		ah = d
		ai = e
		aj = k
		ak = l
		al = q
		am = i
		an = D
		ao = j
		ap = h
		X = u
		aq = v
		ar = r
		as = s
		goto g
	}
	goto c
a6:
	e5 = z & 268435455
	kA = *(*int32)(unsafe.Add(a, uint32(k)+132))
	if uint32(kA) <= uint32(e5) {
		goto c
	}
	kB = *(*int32)(unsafe.Add(a, uint32(k)+136))
	A = kB + e5<<4
	ac = 0
	jN = 0
	kC = m.G0
	b = kC - 112
	m.G0 = b
	c1 = int32(*(*uint8)(unsafe.Add(a, uint32(A)+8)))
	switch c1 & 7 {
	case 0:
		goto bm
	case 1:
		goto bn
	case 2:
		goto bo
	case 3:
		goto bp
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
a5:
	eK = z & 268435455
	kb = *(*int32)(unsafe.Add(a, uint32(k)+124))
	if uint32(kb) <= uint32(eK) {
		goto c
	}
	kc = *(*int32)(unsafe.Add(a, uint32(k)+128))
	eL = kc + eK<<4
	cf = *(*int64)(unsafe.Add(a, uint32(eL)))
	kd = int32(*(*uint8)(unsafe.Add(a, uint32(eL)+8)))
	if kd == 0 {
		goto bq
	}
	jM = cf >> 63
	bq = cf ^ jM - jM
	eQ = 1
	if bq == 0 {
		goto br
	}
	kt = base.B2i32(uint64(bq) < 4294967296)
	if uint64(bq) < 4294967296 {
		goto bs
	}
	eW = 2
bt:
	eX = 0
	m.StepsLeft = c - 1
	ab = Fn5350(m, d, eW, eX, eQ)
	a = m.M
	c = m.StepsLeft
	if ab == eX {
		e4 = 0
		goto bu
	}
	eY = ab + 8
	ku = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	kv = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if uint32(kv) < 3 {
		goto bv
	}
	eZ = ku
bw:
	*(*uint32)(unsafe.Add(a, uint32(eZ))) = uint32(bq)
	if uint64(bq) < 4294967296 {
		goto bx
	}
	kw = *(*int32)(unsafe.Add(a, uint32(ab)+8))
	kx = *(*int32)(unsafe.Add(a, uint32(ab)+4))
	if uint32(kx) < 3 {
		goto by
	}
	e0 = kw
bz:
	e1 = e0
	e2 = base.I32_wrap_i64(int64(uint64(bq) >> 32))
	e3 = ab
bA:
	*(*int32)(unsafe.Add(a, uint32(e1)+4)) = e2
	e4 = e3
bu:
	au = e4
am:
	if base.B2i32(au == 0)|base.B2i32(0 <= cf) != 0 {
		cR = au
		goto X
	}
	ky = *(*int32)(unsafe.Add(a, uint32(au)))
	kz = ky | 8
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(au))), uint32(kz))
	jy = au
	goto al
a3:
	if uint32(i) < uint32(j) {
		ah = d
		ai = e
		aj = k
		ak = l
		al = q
		am = i
		an = 6
		ao = j
		ap = h
		X = u
		aq = v
		ar = r
		as = s
		goto g
	}
	goto c
a4:
	if z&-268435456 == 268435456 {
		goto bB
	}
	cY = z & -268238848
	if cY != 537001984 {
		goto bC
	}
	j6 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	j7 = *(*int32)(unsafe.Add(a, uint32(j6)+uint32(_consts[1])))
	bt = j7 + z&65535<<2
G:
	if uint32(j) <= uint32(i) {
		goto c
	}
	ka = *(*int32)(unsafe.Add(a, uint32(bt)))
	ah = d
	ai = e
	aj = k
	ak = l
	al = q
	am = i
	an = ka | 2
	ao = j
	ap = h
	X = u
	aq = v
	ar = r
	as = s
	goto g
bB:
	eJ = z & 268435455
	j0 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(j0) <= uint32(eJ) {
		goto b
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(e)))
	bt = j1 + eJ<<2
	goto G
bD:
	j8 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	j9 = *(*int32)(unsafe.Add(a, uint32(j8)+uint32(_consts[1])))
	bt = j9 + z&255<<2 + 17408
	goto G
bC:
	if cY == 536936448 {
		j4 = *(*int32)(unsafe.Add(a, uint32(d)+112))
		j5 = *(*int32)(unsafe.Add(a, uint32(j4)+uint32(_consts[1])))
		bt = j5 + z&255<<2 + 16384
		goto G
	}
	if cY != 536870912 {
		goto bD
	}
	j2 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	j3 = *(*int32)(unsafe.Add(a, uint32(j2)+uint32(_consts[2])))
	bt = j3 + z&65535<<2
	goto G
bq:
	ke = 0
	*(*uint8)(unsafe.Add(a, uint32(h)+15)) = uint8(ke)
	eM = base.I32_wrap_i64(int64(uint64(cf) >> 32))
	*(*int32)(unsafe.Add(a, uint32(h)+4)) = eM
	bu = 1
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = eM + base.I32_wrap_i64(cf)<<(uint(bu)%32)
	eN = h + 4
	cg = h + 15
	kf = m.G0
	w = kf - 32
	m.G0 = w
	bv = *(*int32)(unsafe.Add(a, uint32(eN)+4))
	at = *(*int32)(unsafe.Add(a, uint32(eN)))
	if uint32(bv-at) < 6 {
		goto an
	}
	kg = int32(*(*uint16)(unsafe.Add(a, uint32(at))))
	if kg != 48 {
		goto an
	}
	kh = int32(*(*uint16)(unsafe.Add(a, uint32(at)+2)))
	switch kh - 66 {
	case 0, 32:
		goto bE
	default:
	case 13, 45:
		goto bF
	case 22, 54:
		goto bG
	}
an:
	*(*int32)(unsafe.Add(a, uint32(w)+4)) = bv
	*(*int32)(unsafe.Add(a, uint32(w))) = at
	m.StepsLeft = c - 1
	kl = Fn5392(m, d, w, 10, 0, cg, bu)
	a = m.M
	c = m.StepsLeft
	a4 = kl
Y:
	m.G0 = w + 32
	if a4 == 0 {
		cR = a4
		goto X
	}
	km = int32(*(*uint8)(unsafe.Add(a, uint32(h)+15)))
	if km&1 != 0 {
		goto bc
	}
	cR = a4
	goto X
bF:
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = bv
	*(*int32)(unsafe.Add(a, uint32(w)+8)) = at + 4
	eP = 8
	m.StepsLeft = c - 1
	kk = Fn5392(m, d, w+eP, eP, 0, cg, bu)
	a = m.M
	c = m.StepsLeft
	a4 = kk
	goto Y
bG:
	*(*int32)(unsafe.Add(a, uint32(w)+20)) = bv
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = at + 4
	eO = 16
	m.StepsLeft = c - 1
	kj = Fn5392(m, d, w+eO, eO, 0, cg, bu)
	a = m.M
	c = m.StepsLeft
	a4 = kj
	goto Y
bE:
	*(*int32)(unsafe.Add(a, uint32(w)+28)) = bv
	*(*int32)(unsafe.Add(a, uint32(w)+24)) = at + 4
	m.StepsLeft = c - 1
	ki = Fn5392(m, d, w+24, 2, 0, cg, bu)
	a = m.M
	c = m.StepsLeft
	a4 = ki
	goto Y
br:
	bw = *(*int32)(unsafe.Add(a, uint32(d)+84))
	kn = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+1313)))
	if uint32(eQ) < uint32(kn) {
		goto bH
	}
	m.StepsLeft = c - 1
	ks = Fn3396(m, d, 42)
	a = m.M
	c = m.StepsLeft
	aa = ks
Z:
	if aa == 0 {
		goto bI
	}
	*(*int64)(unsafe.Add(a, uint32(aa)+8)) = 0
	eV = 0
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(aa))), uint32(eV))
	e1 = aa
	e2 = eV
	e3 = aa
	goto bA
bH:
	cZ = bw + 1424
	bx = *(*int32)(unsafe.Add(a, uint32(d)+80))
	ko = *(*int32)(unsafe.Add(a, uint32(bx)+4))
	c0 = *(*int32)(unsafe.Add(a, uint32(bx)))
	eR = c0 + 24
	if !(uint32(eR) <= uint32(ko)) {
		m.StepsLeft = c - 1
		kr = Fn3395(m, d, 1, 42, 16, cZ)
		a = m.M
		c = m.StepsLeft
		aa = kr
		goto Z
	}
	*(*int32)(unsafe.Add(a, uint32(bx))) = eR
	eS = 1
	*(*int32)(unsafe.Add(a, uint32(c0))) = cZ | eS
	kp = *(*int32)(unsafe.Add(a, uint32(bw)+1440))
	eT = kp + eS
	*(*int32)(unsafe.Add(a, uint32(bw)+1440)) = eT
	eU = c0 + 8
	if eT != 200 {
		aa = eU
		goto Z
	}
	kq = *(*int32)(unsafe.Add(a, uint32(bx)+156))
	*(*int32)(unsafe.Add(a, uint32(bw)+1432)) = kq
	*(*int32)(unsafe.Add(a, uint32(bx)+156)) = cZ
	aa = eU
	goto Z
bI:
	au = 0
	goto am
bs:
	eW = 1
	goto bt
bv:
	eZ = eY
	goto bw
bx:
	au = ab
	goto am
by:
	e0 = eY
	goto bz
bJ:
	if uint32(bo) < 8 {
		goto bK
	}
	if uint32(bl) < uint32(bm) {
		ah = bZ
		ai = b0
		aj = b1
		ak = b2
		al = b3
		am = bl
		an = bo
		ao = bm
		ap = bn
		X = b4
		aq = b5
		ar = b6
		as = b7
		goto g
	}
	goto c
h:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
l:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8602543
	base.Wasm_trap_unreachable()
	for {
	}
v:
	m.G0 = b + 112
	goto bJ
ao:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25358512
	pN = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pO = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(pN))) = pO
	jb = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if jb != 8 {
		goto bL
	}
bM:
	if en != 0 {
		goto bN
	}
	jc = 6
bO:
	bZ = d
	b0 = e
	b1 = k
	b2 = l
	b3 = q
	bl = i
	bm = j
	bn = h
	b4 = u
	b5 = v
	b6 = r
	b7 = s
	bo = jc
	goto v
d:
	pI = *(*int32)(unsafe.Add(a, uint32(b)+92))
	pJ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m.StepsLeft = c - 1
	pK = Fn1191(m, d, pI, pJ, 1)
	a = m.M
	c = m.StepsLeft
	pL = *(*int32)(unsafe.Add(a, uint32(b)+40))
	pM = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(pL))) = pM
	en = pK
	goto ao
bP:
	bW = 0
bQ:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(G) < uint32(bW) {
		goto h
	}
	i6 = int32(*(*uint8)(unsafe.Add(a, 1)))
	if 6 < uint32(i6) {
		goto d
	}
	bX = bW + 5
	if uint32(G) < uint32(bX) {
		goto d
	}
	switch i6 - 1 {
	case 0:
		goto bR
	case 1:
		goto bS
	case 2:
		aW = bX
		a3 = -532575944704
		goto m
	case 3:
		goto bT
	case 4:
		goto bU
	case 5:
		goto bV
	default:
		goto l
	}
ap:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25358512
	pt = *(*int32)(unsafe.Add(a, uint32(b)+76))
	pu = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(pt))) = pu
	i4 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	if i4 != 8 {
		goto bW
	}
bX:
	if el != 0 {
		goto bY
	}
	i5 = 6
bZ:
	bZ = d
	b0 = e
	b1 = k
	b2 = l
	b3 = q
	bl = i
	bm = j
	bn = h
	b4 = u
	b5 = v
	b6 = r
	b7 = s
	bo = i5
	goto v
aq:
	m.StepsLeft = c - 1
	iG = Fn1191(m, d, iD, iE, 1)
	a = m.M
	c = m.StepsLeft
	cK = d + 12
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+36)) = iG
	iH = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 28
	*(*int32)(unsafe.Add(a, uint32(b)+32)) = iH
	if iG != 0 {
		goto b0
	}
	i1 = iH
	i2 = cK
	i3 = ac
b1:
	*(*int32)(unsafe.Add(a, uint32(i2))) = i1
	pr = *(*int32)(unsafe.Add(a, uint32(b)+40))
	ps = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(pr))) = ps
	el = i3
	goto ap
bo:
	g7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if g7 != 0 {
		goto b2
	}
	K = 1
b3:
	ct = *(*int32)(unsafe.Add(a, uint32(A)+12))
	C = *(*int32)(unsafe.Add(a, uint32(A)))
	if c1&8 == 0 {
		goto b4
	}
	eE = base.I64_extend_i32_u(C) | base.I64_extend_i32_u(K)<<32
	d0 = 0
	if ct == d0 {
		d3 = 9
		goto ar
	}
	N = base.I32_wrap_i64(eE)
	if 4294967296 <= uint64(eE) {
		goto b5
	}
	bg = 0
	aQ = d0
b6:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(N) < uint32(bg+1) {
		O = aQ
		goto e
	}
	if uint32(N) < uint32(bg) {
		goto as
	}
	hR = int32(*(*uint8)(unsafe.Add(a, 1)))
	if 6 < uint32(hR) {
		O = aQ
		goto e
	}
	hS = bg + 5
	if uint32(N) < uint32(hS) {
		O = aQ
		goto e
	}
	nX = 1
	nY = *(*int32)(unsafe.Add(a, 1))
	switch hR - nX {
	case 0:
		goto b7
	case 1:
		goto b8
	default:
		d2 = hS
	}
at:
	hV = aQ + int32(uint32(nY^-1)>>31)
	if uint32(hV) < 17 {
		bg = d2
		aQ = hV
		goto b6
	}
b9:
	d3 = 25
ar:
	n0 = d3 & 255
	cB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = cB
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(n0)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	d4 = b + 72
	n1 = m.G0
	y = n1 - 16
	m.G0 = y
	hW = int32(*(*uint8)(unsafe.Add(a, uint32(d4)+8)))
	if hW == 45 {
		goto ca
	}
	cC = hW
cb:
	switch cC - 2 {
	case 0:
		aR = cB
		goto j
	default:
	case 3:
		goto cc
	case 7:
		goto cd
	case 11:
		goto ce
	case 15:
		goto cf
	case 19:
		goto cg
	case 23:
		goto ch
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
bp:
	fv = *(*int32)(unsafe.Add(a, uint32(A)+4))
	if fv != 0 {
		goto ci
	}
	a6 = 1
cj:
	ci = *(*int32)(unsafe.Add(a, uint32(A)+12))
	E = *(*int32)(unsafe.Add(a, uint32(A)))
	if c1&8 == 0 {
		goto ck
	}
	eB = base.I64_extend_i32_u(E) | base.I64_extend_i32_u(a6)<<32
	dk = 0
	if ci == dk {
		dn = 9
		goto au
	}
	I = base.I32_wrap_i64(eB)
	if 4294967296 <= uint64(eB) {
		goto cl
	}
	a9 = 0
	aH = dk
cm:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(I) < uint32(a9+1) {
		J = aH
		goto f
	}
	if uint32(I) < uint32(a9) {
		goto av
	}
	f2 = int32(*(*uint8)(unsafe.Add(a, 1)))
	if 6 < uint32(f2) {
		J = aH
		goto f
	}
	f3 = a9 + 5
	if uint32(I) < uint32(f3) {
		J = aH
		goto f
	}
	lH = 1
	lI = *(*int32)(unsafe.Add(a, 1))
	switch f2 - lH {
	case 0:
		goto cn
	case 1:
		goto co
	default:
		dm = f3
	}
aw:
	f6 = aH + int32(uint32(lI^-1)>>31)
	if uint32(f6) < 17 {
		a9 = dm
		aH = f6
		goto cm
	}
cp:
	dn = 25
au:
	do = dn & 255
	f7 = 0
	if base.B2i32(28 <= uint32(do))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(do)%32))&1 == f7) == f7 {
		goto cq
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
bn:
	H = *(*int32)(unsafe.Add(a, uint32(A)))
	ff = *(*int32)(unsafe.Add(a, uint32(A)+4))
	c4 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	kT = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = 0
	c5 = 1
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d | c5
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25358512
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d + 56
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kT
	c6 = int32(uint32(c4) >> (uint(c5) % 32))
	if ff != 0 {
		goto cr
	}
	ay = c5
cs:
	if 2 <= uint32(c4) {
		goto ct
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	ft = d + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = ft
	la = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = la
	fu = 0
	iB = fu
	iC = fu
	iD = ac
	iE = 8
	iF = ft
	jP = jN
	goto aq
bm:
	e6 = *(*int32)(unsafe.Add(a, uint32(A)+12))
	q5 = int64(*(*uint32)(unsafe.Add(a, uint32(A))))
	e7 = *(*int32)(unsafe.Add(a, uint32(A)+4))
	kD = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = b + 76
	e8 = 0
	*(*int32)(unsafe.Add(a, uint32(b)+96)) = e8
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = d | 1
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25358512
	*(*int64)(unsafe.Add(a, uint32(b)+88)) = 8
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d + 56
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = kD
	if e6 != 0 {
		goto cu
	}
cv:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + 52
	kF = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kF
	if e7 != 0 {
		goto cw
	}
	e9 = 1
cx:
	ey = base.I64_extend_i32_u(e9)<<32 | q5
	G = base.I32_wrap_i64(ey)
	if G == 0 {
		goto d
	}
	if uint64(ey) < 4294967296 {
		goto bP
	}
	c2 = base.I32_wrap_i64(int64(uint64(ey) >> 32))
	a5 = 0
cy:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(G) < uint32(a5) {
		goto h
	}
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(a5+c2))))
	if 6 < uint32(fa) {
		goto d
	}
	av = a5 + 5
	if uint32(G) < uint32(av) {
		goto d
	}
	switch fa - 1 {
	case 0:
		goto cz
	case 1:
		goto cA
	case 2:
		ax = av
		aY = -532575944704
		goto n
	case 3:
		goto cB
	case 4:
		goto cC
	case 5:
		goto cD
	default:
		goto l
	}
cu:
	m.StepsLeft = c - 1
	kE = Fn1167(m, b+84, e6)
	a = m.M
	c = m.StepsLeft
	if kE == 0 {
		en = e8
		goto ao
	}
	goto cv
cw:
	e9 = e7
	goto cx
n:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = aY
	kQ = *(*int32)(unsafe.Add(a, uint32(b)+88))
	kR = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(kQ+kR<<3))) = aY
	kS = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fe = 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = kS + fe
	if uint32(ax+fe) <= uint32(G) {
		a5 = ax
		goto cy
	}
	goto d
cB:
	ax = av
	aY = -523986010112
	goto n
cD:
	ax = av
	aY = -515396075520
	goto n
cC:
	ax = av
	aY = -515396075519
	goto n
cA:
	fc = a5 + 9
	if uint32(G) < uint32(fc) {
		goto d
	}
	aw = *(*int32)(unsafe.Add(a, uint32(av+c2)))
	if aw&-268435456 == 268435456 {
		goto cE
	}
	c3 = aw & -268238848
	if c3 != 537001984 {
		goto cF
	}
	kM = *(*int32)(unsafe.Add(a, uint32(d)+112))
	kN = *(*int32)(unsafe.Add(a, uint32(kM)+uint32(_consts[1])))
	by = kN + aw&65535<<2
H:
	q7 = int64(*(*uint32)(unsafe.Add(a, uint32(by))))
	ax = fc
	aY = q7 | -489626271744
	goto n
cz:
	fb = a5 + 13
	if uint32(G) < uint32(fb) {
		goto d
	}
	q6 = *(*int64)(unsafe.Add(a, uint32(av+c2)))
	ax = fb
	aY = q6
	goto n
cE:
	fd = aw & 268435455
	kG = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(kG) <= uint32(fd) {
		goto b
	}
	kH = *(*int32)(unsafe.Add(a, uint32(e)))
	by = kH + fd<<2
	goto H
cG:
	kO = *(*int32)(unsafe.Add(a, uint32(d)+112))
	kP = *(*int32)(unsafe.Add(a, uint32(kO)+uint32(_consts[1])))
	by = kP + aw&255<<2 + 17408
	goto H
cF:
	if c3 == 536936448 {
		kK = *(*int32)(unsafe.Add(a, uint32(d)+112))
		kL = *(*int32)(unsafe.Add(a, uint32(kK)+uint32(_consts[1])))
		by = kL + aw&255<<2 + 16384
		goto H
	}
	if c3 != 536870912 {
		goto cG
	}
	kI = *(*int32)(unsafe.Add(a, uint32(d)+112))
	kJ = *(*int32)(unsafe.Add(a, uint32(kI)+uint32(_consts[2])))
	by = kJ + aw&65535<<2
	goto H
cr:
	ay = ff
	goto cs
ct:
	m.StepsLeft = c - 1
	kU = Fn1167(m, b+84, c6)
	a = m.M
	c = m.StepsLeft
	if kU == 0 {
		el = ac
		goto ap
	}
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	fg = d + 52
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = fg
	kV = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = kV
	fh = 0
	ad = fh
	ch = fh
	fi = c6
	cS = jN
cH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fj = ad + 1
	if uint32(H) < uint32(fj) {
		P = ad
		Q = ch
		Y = cS
		goto I
	}
	if uint32(ad) <= uint32(H) {
		goto cI
	}
	goto h
cJ:
	k9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	iB = aA
	iC = aB
	iD = fr
	iE = k9
	iF = fg
	jP = aZ
	goto aq
o:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a0
	k6 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	k7 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(k6+k7<<3))) = a0
	k8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	fq = 1
	fr = k8 + fq
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = fr
	fs = fi - fq
	if fs != 0 {
		ad = aA
		ch = aB
		fi = fs
		cS = aZ
		goto cH
	}
	goto cJ
ax:
	aA = fo
	aB = fp
	aZ = eA
	a0 = eA
	goto o
cK:
	aA = P
	aB = Q
	aZ = Y
	a0 = -515396075520
	goto o
cL:
	aA = P
	aB = Q
	aZ = Y
	a0 = -515396075519
	goto o
cM:
	aA = P
	aB = Q
	aZ = Y
	a0 = -523986010112
	goto o
ay:
	az = base.I32_wrap_i64(ez)
	if az&-268435456 == 268435456 {
		goto cN
	}
	c8 = az & -268238848
	if c8 != 537001984 {
		goto cO
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	k3 = *(*int32)(unsafe.Add(a, uint32(k2)+uint32(_consts[1])))
	bA = k3 + az&65535<<2
J:
	ra = int64(*(*uint32)(unsafe.Add(a, uint32(bA))))
	aA = fm
	aB = 2
	aZ = ez
	a0 = ra | -489626271744
	goto o
I:
	switch Q&255 - 1 {
	case 0:
		fo = P
		fp = Q
		eA = Y
		goto ax
	case 1:
		fm = P
		ez = Y
		goto ay
	case 2:
		aA = P
		aB = Q
		aZ = Y
		a0 = -532575944704
		goto o
	case 3:
		goto cM
	case 4:
		goto cL
	case 5:
		goto cK
	default:
		goto l
	}
az:
	P = fj
	Q = ch
	Y = cS
	goto I
cI:
	c7 = int32(*(*uint8)(unsafe.Add(a, uint32(ad+ay))))
	if 6 < uint32(c7) {
		goto az
	}
	bz = ad + 5
	if uint32(H) < uint32(bz) {
		goto az
	}
	switch c7 - 1 {
	case 0:
		goto cP
	case 1:
		goto cQ
	default:
		P = bz
		Q = c7
		Y = 0
		goto I
	}
cR:
	q9 = int64(*(*uint32)(unsafe.Add(a, uint32(bz+ay))))
	fm = fl
	ez = q9
	goto ay
aA:
	P = bz
	Q = ch
	Y = cS
	goto I
cQ:
	fl = ad + 9
	if uint32(fl) <= uint32(H) {
		goto cR
	}
	goto aA
cP:
	fk = ad + 13
	if uint32(H) < uint32(fk) {
		goto aA
	}
	q8 = *(*int64)(unsafe.Add(a, uint32(bz+ay)))
	fo = fk
	fp = 1
	eA = q8
	goto ax
cN:
	fn = az & 268435455
	kW = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(kW) <= uint32(fn) {
		goto b
	}
	kX = *(*int32)(unsafe.Add(a, uint32(e)))
	bA = kX + fn<<2
	goto J
cS:
	k4 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	k5 = *(*int32)(unsafe.Add(a, uint32(k4)+uint32(_consts[1])))
	bA = k5 + az&255<<2 + 17408
	goto J
cO:
	if c8 == 536936448 {
		k0 = *(*int32)(unsafe.Add(a, uint32(d)+112))
		k1 = *(*int32)(unsafe.Add(a, uint32(k0)+uint32(_consts[1])))
		bA = k1 + az&255<<2 + 16384
		goto J
	}
	if c8 != 536870912 {
		goto cS
	}
	kY = *(*int32)(unsafe.Add(a, uint32(d)+112))
	kZ = *(*int32)(unsafe.Add(a, uint32(kY)+uint32(_consts[2])))
	bA = kZ + az&65535<<2
	goto J
ci:
	a6 = fv
	goto cj
K:
	mS = *(*int32)(unsafe.Add(a, uint32(b)))
	mT = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(mS))) = mT
	mU = *(*int32)(unsafe.Add(a, uint32(b)+40))
	mV = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(mU))) = mV
	if bN == 0 {
		bZ = d
		b0 = e
		b1 = k
		b2 = l
		b3 = q
		bl = i
		bm = j
		bn = h
		b4 = u
		b5 = v
		b6 = r
		b7 = s
		bo = 6
		goto v
	}
	bZ = d
	b0 = e
	b1 = k
	b2 = l
	b3 = q
	bl = i
	bm = j
	bn = h
	b4 = u
	b5 = v
	b6 = r
	b7 = s
	bo = bN | 5
	goto v
ck:
	if ci == 0 {
		cj = 4
		goto aB
	}
	fw = 16
	if uint32(fw) < uint32(ci) {
		cj = fw
		goto aB
	}
	c9 = int32(*(*uint8)(unsafe.Add(a, uint32(ci)+uint32(_consts[3]))))
	if base.B2i32(27 < uint32(c9))|base.B2i32(int32(base.Ui32(int32(250539775))>>(uint(c9)%32))&1 == 0) != 0 {
		goto cT
	}
	lb = *(*int32)(unsafe.Add(a, uint32(c9<<2)+uint32(_consts[4])))
	cj = lb
aB:
	bB = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + 44
	lc = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lc
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = bB
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = bB
	fx = 48
	*(*int32)(unsafe.Add(a, uint32(b))) = d + fx
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	ld = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = ld
	da = b + 8
	db = b + fx
	aC = bB
	a7 = bB
cU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fy = aC + 1
	if uint32(E) < uint32(fy) {
		goto w
	}
	if uint32(E) < uint32(aC) {
		goto h
	}
	fz = int32(*(*uint8)(unsafe.Add(a, uint32(aC+a6))))
	if 6 < uint32(fz) {
		goto w
	}
	fA = aC + 5
	if uint32(E) < uint32(fA) {
		goto w
	}
	aD = *(*int32)(unsafe.Add(a, uint32(fy+a6)))
	switch fz - 1 {
	case 0:
		goto cV
	case 1:
		goto cW
	default:
		dd = fA
	}
aC:
	if aD&1879048192 == 268435456 {
		goto cX
	}
	de = aD & 1879244800
	if de != 537001984 {
		goto cY
	}
	lt = *(*int32)(unsafe.Add(a, uint32(d)+112))
	lu = *(*int32)(unsafe.Add(a, uint32(lt)+uint32(_consts[1])))
	bC = lu + aD&65535<<2
L:
	a8 = *(*int32)(unsafe.Add(a, uint32(bC)))
	bD = *(*int32)(unsafe.Add(a, uint32(a8)))
	if bD&512 == 0 {
		di = a8
		goto aD
	}
	if bD&2048 != 0 {
		goto cZ
	}
	lx = *(*int32)(unsafe.Add(a, uint32(a8)+8))
	if bD&64 != 0 {
		goto c0
	}
	aE = lx
c1:
	ck = *(*int32)(unsafe.Add(a, uint32(a8)+4))
	if bD&1024 != 0 {
		goto c2
	}
	lA = int32(*(*uint16)(unsafe.Add(a, uint32(aE))))
	fM = (lA + 208) & 255
	if uint32(ck) < 2 {
		cl = fM
		goto aa
	}
	dg = aE + 2
	fN = fM
c3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lB = int32(*(*uint16)(unsafe.Add(a, uint32(dg))))
	fO = fN*10 + (lB+208)&255
	fP = dg + 2
	if uint32(fP) < uint32(aE+ck<<1) {
		dg = fP
		fN = fO
		goto c3
	}
	dh = fO
c4:
	if dh < 0 {
		di = a8
		goto aD
	}
	cl = dh
aa:
	fQ = 1
	di = cl<<(uint(fQ)%32) | fQ
aD:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = di
	fR = b + 60
	dj = b + 28
	lC = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if uint32(a7) < uint32(lC) {
		goto c5
	}
	if uint32(a7) < 16777215 {
		goto c6
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607612
	base.Wasm_trap_unreachable()
	for {
	}
cT:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604827
	base.Wasm_trap_unreachable()
	for {
	}
c7:
	goto b
c8:
	bN = 0
	goto K
w:
	dc = *(*int32)(unsafe.Add(a, uint32(d)+88))
	le = *(*int32)(unsafe.Add(a, uint32(dc)+72))
	lf = *(*int32)(unsafe.Add(a, uint32(le+56)))
	fD = *(*int32)(unsafe.Add(a, uint32(lf)+12))
	fE = *(*int32)(unsafe.Add(a, uint32(b)+28))
	lg = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if lg == 0 {
		goto c9
	}
	li = *(*int32)(unsafe.Add(a, uint32(b)+60))
	lj = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = fD
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25457504
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d + 56
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = lj
	m.StepsLeft = c - 1
	fF = Fn5879(m, d, 25377512, dc, b+84)
	a = m.M
	c = m.StepsLeft
	if fF != 0 {
		goto da
	}
	fG = 0
db:
	ll = *(*int32)(unsafe.Add(a, uint32(b)+76))
	lm = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(ll))) = lm
	bN = fG
	goto K
cV:
	fC = aC + 13
	if uint32(fC) <= uint32(E) {
		dd = fC
		goto aC
	}
	goto w
cW:
	fB = aC + 9
	if uint32(E) < uint32(fB) {
		goto w
	}
	dd = fB
	goto aC
c9:
	m.StepsLeft = c - 1
	lh = Fn5881(m, d, 25377512, dc, fD, cj, fE)
	a = m.M
	c = m.StepsLeft
	bN = lh
	goto K
da:
	m.StepsLeft = c - 1
	lk = Fn5880(m, d, fF, cj, db, li, fE, 0)
	a = m.M
	c = m.StepsLeft
	fG = lk
	goto db
cX:
	fH = aD & 268435455
	ln = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(ln) <= uint32(fH) {
		goto c7
	}
	lo = *(*int32)(unsafe.Add(a, uint32(e)))
	bC = lo + fH<<2
	goto L
dc:
	lv = *(*int32)(unsafe.Add(a, uint32(d)+112))
	lw = *(*int32)(unsafe.Add(a, uint32(lv)+uint32(_consts[1])))
	bC = lw + aD&255<<2 + 17408
	goto L
cY:
	if de == 536936448 {
		lr = *(*int32)(unsafe.Add(a, uint32(d)+112))
		ls = *(*int32)(unsafe.Add(a, uint32(lr)+uint32(_consts[1])))
		bC = ls + aD&255<<2 + 16384
		goto L
	}
	if de != 536870912 {
		goto dc
	}
	lp = *(*int32)(unsafe.Add(a, uint32(d)+112))
	lq = *(*int32)(unsafe.Add(a, uint32(lp)+uint32(_consts[2])))
	bC = lq + aD&65535<<2
	goto L
cZ:
	cl = int32(uint32(bD) >> 16)
	goto aa
c0:
	aE = a8 + 8
	goto c1
c2:
	ly = int32(*(*uint8)(unsafe.Add(a, uint32(aE))))
	fI = (ly - 48) & 255
	if uint32(ck) < 2 {
		cl = fI
		goto aa
	}
	df = aE + 1
	fJ = fI
dd:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	lz = int32(*(*uint8)(unsafe.Add(a, uint32(df))))
	fK = fJ*10 + (lz-48)&255
	fL = df + 1
	if uint32(fL) < uint32(ck+aE) {
		df = fL
		fJ = fK
		goto dd
	}
	dh = fK
	goto c4
aE:
	if fU != 0 {
		aC = dd
		a7 = a7 + 1
		goto cU
	}
	goto c8
c5:
	m.StepsLeft = c - 1
	lD = Fn5464(m, d, db, fR, da, 7, a7, dj)
	a = m.M
	c = m.StepsLeft
	fU = lD
	goto aE
c6:
	bE = *(*int32)(unsafe.Add(a, uint32(dj)))
	cm = *(*int32)(unsafe.Add(a, uint32(da)))
	if cm&1 == 0 {
		goto de
	}
df:
	bF = bE | 4
M:
	*(*int32)(unsafe.Add(a, uint32(dj))) = bF | 16
	m.StepsLeft = c - 1
	lF = Fn5461(m, d, db, fR, da, 7|a7<<8)
	a = m.M
	c = m.StepsLeft
	fU = lF
	goto aE
de:
	fS = cm & 6
	if fS != 0 {
		goto dg
	}
	lE = int32(*(*uint8)(unsafe.Add(a, uint32(cm)+1)))
	if lE&2 == 0 {
		bF = bE
		goto M
	}
	goto df
dg:
	if fS != 4 {
		bF = bE
		goto M
	}
	fT = *(*int32)(unsafe.Add(a, uint32(cm&-8)+4))
	if base.B2i32(9 < uint32(fT))|base.B2i32(int32(1)<<(uint(fT)%32)&769 == 0) != 0 {
		bF = bE
		goto M
	}
	bF = bE | 8
	goto M
ab:
	bN = dK
	goto K
av:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
f:
	lJ = int32(*(*uint8)(unsafe.Add(a, uint32(J)+uint32(_consts[3]))))
	dn = lJ
	goto au
cl:
	fV = base.I32_wrap_i64(int64(uint64(eB) >> 32))
	aF = 0
	aG = dk
dh:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	fW = aF + 1
	if uint32(I) < uint32(fW) {
		J = aG
		goto f
	}
	if uint32(I) < uint32(aF) {
		goto av
	}
	fX = int32(*(*uint8)(unsafe.Add(a, uint32(aF+fV))))
	if 6 < uint32(fX) {
		J = aG
		goto f
	}
	fY = aF + 5
	if uint32(I) < uint32(fY) {
		J = aG
		goto f
	}
	lG = *(*int32)(unsafe.Add(a, uint32(fW+fV)))
	switch fX - 1 {
	case 0:
		goto di
	case 1:
		goto dj
	default:
		dl = fY
	}
aF:
	f1 = aG + int32(uint32(lG^-1)>>31)
	if uint32(f1) < 17 {
		aF = dl
		aG = f1
		goto dh
	}
	goto cp
dj:
	f0 = aF + 9
	if uint32(I) < uint32(f0) {
		J = aG
		goto f
	}
	dl = f0
	goto aF
di:
	fZ = aF + 13
	if uint32(I) < uint32(fZ) {
		J = aG
		goto f
	}
	dl = fZ
	goto aF
cn:
	f5 = a9 + 13
	if uint32(I) < uint32(f5) {
		J = aH
		goto f
	}
	dm = f5
	goto aw
co:
	f4 = a9 + 9
	if uint32(f4) <= uint32(I) {
		dm = f4
		goto aw
	}
	J = aH
	goto f
cq:
	cn = 0
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + 44
	lK = *(*int32)(unsafe.Add(a, uint32(d)+44))
	*(*int32)(unsafe.Add(a, uint32(d)+44)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = lK
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = cn
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = cn
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 48
	lL = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = lL
	f8 = 2
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f8
	f9 = *(*int32)(unsafe.Add(a, uint32(do<<(uint(f8)%32))+uint32(_consts[4])))
	if E == cn {
		goto dk
	}
	dp = b + 8
	dq = b + 48
	gb = 1
	ba = 0
	g = ac
dl:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(ba) <= uint32(E) {
		goto dm
	}
	goto h
dn:
	dK = 0
	goto ab
do:
	mN = *(*int32)(unsafe.Add(a, uint32(b)+60))
	mO = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = b + 76
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = g0
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25457504
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d + 56
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = mO
	m.StepsLeft = c - 1
	g5 = Fn5879(m, d, 25377512, dJ, b+84)
	a = m.M
	c = m.StepsLeft
	if g5 != 0 {
		goto dp
	}
	g6 = 0
dq:
	mQ = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mR = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(mQ))) = mR
	dK = g6
	goto ab
aG:
	m.StepsLeft = c - 1
	mM = Fn5881(m, d, 25377512, g3, g2, f9, g4)
	a = m.M
	c = m.StepsLeft
	dK = mM
	goto ab
dk:
	ga = *(*int32)(unsafe.Add(a, uint32(d)+88))
	lM = *(*int32)(unsafe.Add(a, uint32(ga)+72))
	lN = *(*int32)(unsafe.Add(a, uint32(lM+56)))
	lO = *(*int32)(unsafe.Add(a, uint32(lN)+12))
	g2 = lO
	g3 = ga
	g4 = ac
	goto aG
dr:
	dJ = *(*int32)(unsafe.Add(a, uint32(d)+88))
	mJ = *(*int32)(unsafe.Add(a, uint32(dJ)+72))
	mK = *(*int32)(unsafe.Add(a, uint32(mJ+56)))
	g0 = *(*int32)(unsafe.Add(a, uint32(mK)+12))
	g1 = *(*int32)(unsafe.Add(a, uint32(b)+28))
	mL = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if mL != 0 {
		goto do
	}
	g2 = g0
	g3 = dJ
	g4 = g1
	goto aG
x:
	goto dr
a:
	gZ = co + 1
	if uint32(gZ) <= uint32(E) {
		gb = gZ
		ba = co
		g = o
		goto dl
	}
	goto x
p:
	gV = b + 60
	dI = b + 28
	mF = int32(*(*uint8)(unsafe.Add(a, _consts[5])))
	if uint32(g) < uint32(mF) {
		goto ds
	}
	if uint32(g) < 16777215 {
		goto dt
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8607612
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	gc = int32(*(*uint8)(unsafe.Add(a, uint32(ba+a6))))
	if 6 < uint32(gc) {
		goto x
	}
	gd = ba + 5
	if uint32(E) < uint32(gd) {
		goto x
	}
	aI = *(*int32)(unsafe.Add(a, uint32(gb+a6)))
	switch gc - 1 {
	case 0:
		goto du
	case 1:
		goto dv
	default:
		co = gd
	}
aH:
	if aI&1879048192 == 268435456 {
		goto dw
	}
	dr = aI & 1879244800
	if dr != 537001984 {
		goto dx
	}
	lV = *(*int32)(unsafe.Add(a, uint32(d)+112))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+uint32(_consts[1])))
	bG = lW + aI&65535<<2
N:
	bb = *(*int32)(unsafe.Add(a, uint32(bG)))
	bH = *(*int32)(unsafe.Add(a, uint32(bb)))
	if bH&512 == 0 {
		f = bb
		goto aI
	}
	if bH&2048 != 0 {
		goto dy
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(bb)+8))
	if bH&64 != 0 {
		goto dz
	}
	aJ = lZ
dA:
	cp = *(*int32)(unsafe.Add(a, uint32(bb)+4))
	if bH&1024 != 0 {
		goto dB
	}
	l8 = int32(*(*uint16)(unsafe.Add(a, uint32(aJ))))
	gl = (l8 + 208) & 255
	if uint32(cp) < 2 {
		cq = gl
		goto ac
	}
	gm = gl
	dt = aJ + 2
dC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l9 = int32(*(*uint16)(unsafe.Add(a, uint32(dt))))
	gn = gm*10 + (l9+208)&255
	gp = dt + 2
	if uint32(gp) < uint32(aJ+cp<<1) {
		gm = gn
		dt = gp
		goto dC
	}
	du = gn
dD:
	if du < 0 {
		f = bb
		goto aI
	}
	cq = du
ac:
	gq = 1
	f = cq<<(uint(gq)%32) | gq
aI:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = f
	B = *(*int32)(unsafe.Add(a, uint32(b)+48))
	if B == 0 {
		goto p
	}
	R = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ma = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	if ma&64 == 0 {
		goto aJ
	}
	F = *(*int32)(unsafe.Add(a, uint32(B)+40))
	if F == 0 {
		goto aJ
	}
	mb = *(*int32)(unsafe.Add(a, uint32(F)))
	if f != mb {
		goto dE
	}
	gr = F
dF:
	gs = *(*int32)(unsafe.Add(a, uint32(gr)+4))
	if gs != 0 {
		dG = gs
		goto aK
	}
	goto p
dv:
	gf = ba + 9
	if uint32(E) < uint32(gf) {
		goto x
	}
	co = gf
	goto aH
du:
	ge = ba + 13
	if uint32(ge) <= uint32(E) {
		co = ge
		goto aH
	}
	goto x
dw:
	gg = aI & 268435455
	lP = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(lP) <= uint32(gg) {
		goto b
	}
	lQ = *(*int32)(unsafe.Add(a, uint32(e)))
	bG = lQ + gg<<2
	goto N
dG:
	lX = *(*int32)(unsafe.Add(a, uint32(d)+112))
	lY = *(*int32)(unsafe.Add(a, uint32(lX)+uint32(_consts[1])))
	bG = lY + aI&255<<2 + 17408
	goto N
dx:
	if dr == 536936448 {
		lT = *(*int32)(unsafe.Add(a, uint32(d)+112))
		lU = *(*int32)(unsafe.Add(a, uint32(lT)+uint32(_consts[1])))
		bG = lU + aI&255<<2 + 16384
		goto N
	}
	if dr != 536870912 {
		goto dG
	}
	lR = *(*int32)(unsafe.Add(a, uint32(d)+112))
	lS = *(*int32)(unsafe.Add(a, uint32(lR)+uint32(_consts[2])))
	bG = lS + aI&65535<<2
	goto N
dy:
	cq = int32(uint32(bH) >> 16)
	goto ac
dz:
	aJ = bb + 8
	goto dA
dB:
	l6 = int32(*(*uint8)(unsafe.Add(a, uint32(aJ))))
	gh = (l6 - 48) & 255
	if uint32(cp) < 2 {
		cq = gh
		goto ac
	}
	gi = gh
	ds = aJ + 1
dH:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(ds))))
	gj = gi*10 + (l7-48)&255
	gk = ds + 1
	if uint32(gk) < uint32(cp+aJ) {
		gi = gj
		ds = gk
		goto dH
	}
	du = gj
	goto dD
aJ:
	if R == 0 {
		goto i
	}
	mo = *(*int32)(unsafe.Add(a, uint32(B)+4))
	if mo == f {
		o = g
		goto a
	}
	if R == 1 {
		goto i
	}
	mp = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if mp == f {
		o = g
		goto a
	}
	if uint32(R) < 3 {
		goto i
	}
	mq = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if mq == f {
		o = g
		goto a
	}
	if R == 3 {
		goto i
	}
	mr = *(*int32)(unsafe.Add(a, uint32(B)+16))
	if mr == f {
		o = g
		goto a
	}
	if uint32(R) < 5 {
		goto i
	}
	ms = *(*int32)(unsafe.Add(a, uint32(B)+20))
	if ms == f {
		o = g
		goto a
	}
	if R == 5 {
		goto i
	}
	mt = *(*int32)(unsafe.Add(a, uint32(B)+24))
	if mt == f {
		o = g
		goto a
	}
	if uint32(R) < 7 {
		goto i
	}
	mu = *(*int32)(unsafe.Add(a, uint32(B)+28))
	if mu == f {
		o = g
		goto a
	}
	if R == 7 {
		goto i
	}
	mv = *(*int32)(unsafe.Add(a, uint32(B)+32))
	if mv == f {
		o = g
		goto a
	}
i:
	dH = B
dI:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	mw = int32(*(*uint8)(unsafe.Add(a, uint32(dH))))
	if mw&16 == 0 {
		goto p
	}
	S = *(*int32)(unsafe.Add(a, uint32(dH)+36))
	mx = *(*int32)(unsafe.Add(a, uint32(S)+4))
	if mx == f {
		o = g
		goto a
	}
	my = *(*int32)(unsafe.Add(a, uint32(S)+8))
	if my == f {
		o = g
		goto a
	}
	mz = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if mz == f {
		o = g
		goto a
	}
	mA = *(*int32)(unsafe.Add(a, uint32(S)+16))
	if mA == f {
		o = g
		goto a
	}
	mB = *(*int32)(unsafe.Add(a, uint32(S)+20))
	if mB == f {
		o = g
		goto a
	}
	mC = *(*int32)(unsafe.Add(a, uint32(S)+24))
	if mC == f {
		o = g
		goto a
	}
	mD = *(*int32)(unsafe.Add(a, uint32(S)+28))
	if mD == f {
		o = g
		goto a
	}
	mE = *(*int32)(unsafe.Add(a, uint32(S)+32))
	if mE != f {
		dH = S
		goto dI
	}
	o = g
	goto a
aK:
	gU = dG & -8
	if base.B2i32(gU == 0)|base.B2i32(B == gU)&base.B2i32(uint32(R) <= uint32(dG&7)) != 0 {
		goto p
	}
	o = g
	goto a
dJ:
	dv = b + 72
	md = *(*int32)(unsafe.Add(a, uint32(F)+28))
	if md == 0 {
		goto dK
	}
	bI = *(*int32)(unsafe.Add(a, uint32(F)+24))
	gt = int32(*(*uint8)(unsafe.Add(a, uint32(F)+16)))
	gu = 32 - gt
	if bI != 0 {
		goto dL
	}
	gv = 0
dM:
	dw = bI + gv<<2
	gw = f & 7
	if gw != 0 {
		goto dN
	}
	mf = *(*int32)(unsafe.Add(a, uint32(f)))
	gx = 192
	if mf&gx == gx {
		goto dO
	}
	gy = 20
dP:
	mg = *(*int32)(unsafe.Add(a, uint32(f+gy)))
	dx = mg
aL:
	gz = dx * -1640531527
	if uint32(gz) <= 1 {
		goto dQ
	}
	cr = gz & -2
dR:
	gA = int32(uint32(cr) >> (uint(gt) % 32))
	gB = gA << 2
	dy = dw + gB
	dz = gB + bI
	gC = *(*int32)(unsafe.Add(a, uint32(dz)))
	if gC == 0 {
		bJ = dy
		bK = dz
		goto O
	}
	if cr == gC&-2 {
		goto dS
	}
dT:
	gE = -1
	gF = int32(int64(gE<<(uint(gu)%32)) ^ int64(gE))
	gG = gF & (gA + 1)
	gH = gG << 2
	gI = dw + gH
	dA = gH + bI
	gJ = *(*int32)(unsafe.Add(a, uint32(dA)))
	if gJ == 0 {
		bJ = gI
		bK = dA
		goto O
	}
	dB = 2
	dC = gI
	gK = gJ
	gL = dA
	gM = gG
dU:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if cr == gK&-2 {
		goto dV
	}
dW:
	gO = (dB + gM) & gF
	gP = gO << 2
	gQ = dw + gP
	dD = gP + bI
	gR = *(*int32)(unsafe.Add(a, uint32(dD)))
	if gR != 0 {
		dB = dB + 1
		dC = gQ
		gK = gR
		gL = dD
		gM = gO
		goto dU
	}
	bJ = gQ
	bK = dD
O:
	*(*int32)(unsafe.Add(a, uint32(dv)+4)) = bK
	*(*int32)(unsafe.Add(a, uint32(dv))) = bJ
dX:
	rb = *(*int64)(unsafe.Add(a, uint32(F)))
	*(*int64)(unsafe.Add(a, uint32(F)+8)) = rb
	jO = *(*int64)(unsafe.Add(a, uint32(b)+72))
	*(*int32)(unsafe.Add(a, uint32(F))) = f
	dE = 0
	gS = base.I32_wrap_i64(jO)
	if gS == dE {
		dF = dE
		goto aM
	}
	mj = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(int64(uint64(jO)>>32)))))
	if uint32(mj) < 2 {
		dF = dE
		goto aM
	}
	mk = *(*int32)(unsafe.Add(a, uint32(gS)))
	dF = mk
aM:
	*(*int32)(unsafe.Add(a, uint32(F)+4)) = dF
	gT = *(*int32)(unsafe.Add(a, uint32(b)+72))
	if gT == 0 {
		goto p
	}
	ml = *(*int32)(unsafe.Add(a, uint32(b)+76))
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	if uint32(mm) < 2 {
		goto p
	}
	mn = *(*int32)(unsafe.Add(a, uint32(gT)))
	dG = mn
	goto aK
dE:
	mc = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if mc != f {
		goto dJ
	}
	gr = F + 8
	goto dF
dK:
	*(*int64)(unsafe.Add(a, uint32(dv))) = 0
	goto dX
dL:
	gv = int32(1) << (uint(gu) % 32)
	goto dM
dN:
	if gw != 4 {
		dx = f * -1640531527
		goto aL
	}
	me = *(*int32)(unsafe.Add(a, uint32(f^4)+8))
	dx = me
	goto aL
dO:
	gy = 28
	goto dP
dQ:
	cr = -2
	goto dR
dS:
	gD = *(*int32)(unsafe.Add(a, uint32(dy)))
	mh = *(*int32)(unsafe.Add(a, uint32(gD&-8+gD&7<<2)+4))
	if mh == f {
		bJ = dy
		bK = dz
		goto O
	}
	goto dT
dV:
	gN = *(*int32)(unsafe.Add(a, uint32(dC)))
	mi = *(*int32)(unsafe.Add(a, uint32(gN&-8+gN&7<<2)+4))
	if mi == f {
		bJ = dC
		bK = gL
		goto O
	}
	goto dW
aN:
	if gY == 0 {
		goto dn
	}
	o = g + 1
	goto a
ds:
	m.StepsLeft = c - 1
	mG = Fn5464(m, d, dq, gV, dp, 7, g, dI)
	a = m.M
	c = m.StepsLeft
	gY = mG
	goto aN
dt:
	bL = *(*int32)(unsafe.Add(a, uint32(dI)))
	cs = *(*int32)(unsafe.Add(a, uint32(dp)))
	if cs&1 == 0 {
		goto dY
	}
dZ:
	bM = bL | 4
P:
	*(*int32)(unsafe.Add(a, uint32(dI))) = bM | 16
	m.StepsLeft = c - 1
	mI = Fn5461(m, d, dq, gV, dp, 7|g<<8)
	a = m.M
	c = m.StepsLeft
	gY = mI
	goto aN
dY:
	gW = cs & 6
	if gW != 0 {
		goto d0
	}
	mH = int32(*(*uint8)(unsafe.Add(a, uint32(cs)+1)))
	if mH&2 == 0 {
		bM = bL
		goto P
	}
	goto dZ
d0:
	if gW != 4 {
		bM = bL
		goto P
	}
	gX = *(*int32)(unsafe.Add(a, uint32(cs&-8)+4))
	if base.B2i32(9 < uint32(gX))|base.B2i32(int32(1)<<(uint(gX)%32)&769 == 0) != 0 {
		bM = bL
		goto P
	}
	bM = bL | 8
	goto P
dp:
	m.StepsLeft = c - 1
	mP = Fn5880(m, d, g5, f9, dq, mN, g1, 0)
	a = m.M
	c = m.StepsLeft
	g6 = mP
	goto dq
b2:
	K = g7
	goto b3
aO:
	if ee != 0 {
		goto d1
	}
	iA = 6
d2:
	bZ = d
	b0 = e
	b1 = k
	b2 = l
	b3 = q
	bl = i
	bm = j
	bn = h
	b4 = u
	b5 = v
	b6 = r
	b7 = s
	bo = iA
	goto v
aP:
	*(*int32)(unsafe.Add(a, uint32(iz))) = iy
	ee = ix
	goto aO
ad:
	oR = *(*int32)(unsafe.Add(a, uint32(b)+72))
	oS = *(*int32)(unsafe.Add(a, uint32(b)+76))
	*(*int32)(unsafe.Add(a, uint32(oR))) = oS
	oT = *(*int32)(unsafe.Add(a, uint32(b)))
	oU = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(oT))) = oU
	oV = *(*int32)(unsafe.Add(a, uint32(b)+40))
	oW = *(*int32)(unsafe.Add(a, uint32(b)+44))
	ix = ed
	iy = oW
	iz = oV
	goto aP
d3:
	ed = 0
	goto ad
d4:
	oP = m.G0
	af = oP - 1056
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 8579281
	ec = af + 32
	m.StepsLeft = c - 1
	Fn3720(m, ec, 8452071, af+16)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(af))) = ec
	oQ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = c - 1
	Fn973(m, oQ, 8631474, af)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = ec
	base.Wasm_trap_unreachable()
	for {
	}
b4:
	if ct == 0 {
		dL = 9
		goto aQ
	}
	if 16 < uint32(ct) {
		dL = 25
		goto aQ
	}
	mW = int32(*(*uint8)(unsafe.Add(a, uint32(ct)+uint32(_consts[3]))))
	dL = mW
aQ:
	dM = 0
	*(*int32)(unsafe.Add(a, uint32(b)+84)) = dM
	*(*uint8)(unsafe.Add(a, uint32(b)+80)) = uint8(dL)
	*(*int64)(unsafe.Add(a, uint32(b)+72)) = 1
	dN = b + 72
	mX = m.G0
	x = mX - 16
	m.G0 = x
	g8 = int32(*(*uint8)(unsafe.Add(a, uint32(dN)+8)))
	if g8 == 45 {
		goto d5
	}
	cu = g8
d6:
	switch cu - 2 {
	case 0:
		aK = dM
		goto k
	default:
	case 3:
		goto d7
	case 7:
		goto d8
	case 11:
		goto d9
	case 15:
		goto ea
	case 19:
		goto eb
	case 23:
		goto ec
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604776
	base.Wasm_trap_unreachable()
	for {
	}
ed:
	hh = d + 12
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = hh
	*(*int32)(unsafe.Add(a, uint32(b)+48)) = cv
	hi = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = hi
	if cv == 0 {
		ix = dM
		iy = hi
		iz = hh
		goto aP
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = 2
	*(*int32)(unsafe.Add(a, uint32(b))) = d + 48
	m6 = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = m6
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = d + 52
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = -523986010112
	m7 = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = dN
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = m7
	if C == 0 {
		ed = cv
		goto ad
	}
	hj = 1
	bc = 0
ee:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(C) < uint32(bc) {
		goto h
	}
	hk = int32(*(*uint8)(unsafe.Add(a, uint32(bc+K))))
	if 6 < uint32(hk) {
		goto y
	}
	cw = bc + 5
	if uint32(C) < uint32(cw) {
		goto y
	}
	hl = *(*int32)(unsafe.Add(a, uint32(hj+K)))
	if hl < 0 {
		goto ef
	}
	cx = 1
eg:
	dO = hl & 2147483647
	hm = hk - 1
	switch hm {
	case 0:
		goto eh
	case 1:
		goto ei
	default:
	}
	cy = cw
	cT = 0
	eC = base.I64_extend_i32_u(dO) | base.I64_extend_i32_u(cx)<<32
aR:
	aL = base.I32_wrap_i64(eC)
	if aL&-268435456 == 268435456 {
		goto ej
	}
	dP = aL & -268238848
	if dP != 537001984 {
		goto ek
	}
	ne = *(*int32)(unsafe.Add(a, uint32(d)+112))
	nf = *(*int32)(unsafe.Add(a, uint32(ne)+uint32(_consts[1])))
	bO = nf + aL&65535<<2
Q:
	bd = *(*int32)(unsafe.Add(a, uint32(bO)))
	bP = *(*int32)(unsafe.Add(a, uint32(bd)))
	if bP&512 == 0 {
		dT = bd
		goto aS
	}
	if bP&2048 != 0 {
		goto el
	}
	ni = *(*int32)(unsafe.Add(a, uint32(bd)+8))
	if bP&64 != 0 {
		goto em
	}
	aM = ni
en:
	cz = *(*int32)(unsafe.Add(a, uint32(bd)+4))
	if bP&1024 != 0 {
		goto eo
	}
	nl = int32(*(*uint16)(unsafe.Add(a, uint32(aM))))
	hu = (nl + 208) & 255
	if uint32(cz) < 2 {
		cA = hu
		goto ae
	}
	hv = hu
	dR = aM + 2
ep:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	nm = int32(*(*uint16)(unsafe.Add(a, uint32(dR))))
	hw = hv*10 + (nm+208)&255
	hx = dR + 2
	if uint32(hx) < uint32(aM+cz<<1) {
		hv = hw
		dR = hx
		goto ep
	}
	dS = hw
eq:
	if dS < 0 {
		dT = bd
		goto aS
	}
	cA = dS
ae:
	hy = 1
	dT = cA<<(uint(hy)%32) | hy
aS:
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = dT
	switch hm {
	case 0:
		goto er
	case 1:
		goto es
	case 2:
		br = -532575944704
		goto q
	case 3:
		goto et
	case 4:
		goto eu
	case 5:
		goto ev
	default:
		goto l
	}
k:
	mY = *(*int32)(unsafe.Add(a, uint32(d)+88))
	mZ = *(*int32)(unsafe.Add(a, uint32(mY)+72))
	m0 = *(*int32)(unsafe.Add(a, uint32(mZ+56)))
	g9 = *(*int32)(unsafe.Add(a, uint32(m0+aK<<2)+876))
	if g9 != 0 {
		goto ew
	}
	m.StepsLeft = c - 1
	ha = Fn5434(m, d, cu)
	a = m.M
	c = m.StepsLeft
	hb = d + 20
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = hb
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = ha
	hc = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x + 4
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = hc
	if ha == 0 {
		goto ex
	}
	hd = x + 12
ey:
	m2 = *(*int32)(unsafe.Add(a, uint32(dN)))
	he = 0
	m.StepsLeft = c - 1
	m3 = Fn1633(m, d, cu, base.B2i32(m2 != he), hd, he)
	a = m.M
	c = m.StepsLeft
	m4 = *(*int32)(unsafe.Add(a, uint32(x)+4))
	m5 = *(*int32)(unsafe.Add(a, uint32(x)+8))
	cv = m3
	hf = m5
	hg = m4
ez:
	*(*int32)(unsafe.Add(a, uint32(hg))) = hf
	m.G0 = x + 16
	goto ed
d7:
	aK = 1
	goto k
ec:
	aK = 6
	goto k
eb:
	aK = 5
	goto k
ea:
	aK = 4
	goto k
d9:
	aK = 3
	goto k
d8:
	aK = 2
	goto k
d5:
	cu = 2
	goto d6
ex:
	cv = 0
	hf = hc
	hg = hb
	goto ez
ew:
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = g9
	*(*int32)(unsafe.Add(a, uint32(x)+4)) = d + 20
	m1 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = x + 4
	*(*int32)(unsafe.Add(a, uint32(x)+8)) = m1
	hd = x + 12
	goto ey
eA:
	nV = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ed = nV
	goto ad
y:
	goto eA
ef:
	cx = 2
	goto eg
ei:
	ho = bc + 9
	if uint32(C) < uint32(ho) {
		goto y
	}
	rd = int64(*(*uint32)(unsafe.Add(a, uint32(cw+K))))
	cy = ho
	cT = rd
	eC = base.I64_extend_i32_u(dO) | base.I64_extend_i32_u(cx)<<32
	goto aR
eh:
	hn = bc + 13
	if uint32(C) < uint32(hn) {
		goto y
	}
	rc = *(*int64)(unsafe.Add(a, uint32(cw+K)))
	cy = hn
	cT = rc
	eC = base.I64_extend_i32_u(dO) | base.I64_extend_i32_u(cx)<<32
	goto aR
ej:
	hp = aL & 268435455
	m8 = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(m8) <= uint32(hp) {
		goto b
	}
	m9 = *(*int32)(unsafe.Add(a, uint32(e)))
	bO = m9 + hp<<2
	goto Q
eB:
	ng = *(*int32)(unsafe.Add(a, uint32(d)+112))
	nh = *(*int32)(unsafe.Add(a, uint32(ng)+uint32(_consts[1])))
	bO = nh + aL&255<<2 + 17408
	goto Q
ek:
	if dP == 536936448 {
		nc = *(*int32)(unsafe.Add(a, uint32(d)+112))
		nd = *(*int32)(unsafe.Add(a, uint32(nc)+uint32(_consts[1])))
		bO = nd + aL&255<<2 + 16384
		goto Q
	}
	if dP != 536870912 {
		goto eB
	}
	na = *(*int32)(unsafe.Add(a, uint32(d)+112))
	nb = *(*int32)(unsafe.Add(a, uint32(na)+uint32(_consts[2])))
	bO = nb + aL&65535<<2
	goto Q
el:
	cA = int32(uint32(bP) >> 16)
	goto ae
em:
	aM = bd + 8
	goto en
eo:
	nj = int32(*(*uint8)(unsafe.Add(a, uint32(aM))))
	hq = (nj - 48) & 255
	if uint32(cz) < 2 {
		cA = hq
		goto ae
	}
	hr = hq
	dQ = aM + 1
eC:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	nk = int32(*(*uint8)(unsafe.Add(a, uint32(dQ))))
	hs = hr*10 + (nk-48)&255
	ht = dQ + 1
	if uint32(ht) < uint32(cz+aM) {
		hr = hs
		dQ = ht
		goto eC
	}
	dS = hs
	goto eq
q:
	*(*int64)(unsafe.Add(a, uint32(b)+80)) = br
	m.StepsLeft = c - 1
	nx = Fn5893(m, d, b+48, b+8, 7, b+60)
	a = m.M
	c = m.StepsLeft
	if nx == 0 {
		goto d3
	}
	L = *(*int32)(unsafe.Add(a, uint32(b)+60))
	be = *(*int32)(unsafe.Add(a, uint32(b)+48))
	ny = *(*int32)(unsafe.Add(a, uint32(be)))
	nz = *(*int32)(unsafe.Add(a, uint32(ny)+4))
	hA = int32(uint32(nz)>>6) & 31
	if uint32(L) < uint32(hA) {
		goto eD
	}
	nA = *(*int32)(unsafe.Add(a, uint32(be)+8))
	hB = nA + (L-hA)<<3
eE:
	eD = *(*int64)(unsafe.Add(a, uint32(b)+80))
	*(*int64)(unsafe.Add(a, uint32(hB))) = eD
	if uint64(eD) < 18446743571198377984 {
		goto r
	}
	n = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eD)&-1048576)))
	if n == 0 {
		goto r
	}
	hC = *(*int32)(unsafe.Add(a, uint32(n)+188))
	if hC != be {
		goto af
	}
	bf = *(*int32)(unsafe.Add(a, uint32(n)+192))
	if uint32(L) < uint32(bf) {
		goto eF
	}
	nC = *(*int32)(unsafe.Add(a, uint32(n)+196))
	hE = nC + bf
	if uint32(hE) < uint32(L) {
		goto af
	}
	dV = hE
	dW = L + 1
eG:
	if uint32(L) < uint32(bf) {
		goto eH
	}
	dX = bf
eI:
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = dX
	if uint32(dW) < uint32(dV) {
		goto eJ
	}
	hF = dW
eK:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = hF - dX
r:
	hJ = cy + 1
	if uint32(hJ) <= uint32(C) {
		hj = hJ
		bc = cy
		goto ee
	}
	goto y
er:
	br = cT
	goto q
ev:
	br = -515396075520
	goto q
eu:
	br = -515396075519
	goto q
et:
	br = -523986010112
	goto q
es:
	aN = base.I32_wrap_i64(cT)
	if aN&-268435456 == 268435456 {
		goto eL
	}
	dU = aN & -268238848
	if dU != 537001984 {
		goto eM
	}
	nt = *(*int32)(unsafe.Add(a, uint32(d)+112))
	nu = *(*int32)(unsafe.Add(a, uint32(nt)+uint32(_consts[1])))
	bQ = nu + aN&65535<<2
R:
	re = int64(*(*uint32)(unsafe.Add(a, uint32(bQ))))
	br = re | -489626271744
	goto q
eL:
	hz = aN & 268435455
	nn = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(nn) <= uint32(hz) {
		goto b
	}
	no = *(*int32)(unsafe.Add(a, uint32(e)))
	bQ = no + hz<<2
	goto R
eN:
	nv = *(*int32)(unsafe.Add(a, uint32(d)+112))
	nw = *(*int32)(unsafe.Add(a, uint32(nv)+uint32(_consts[1])))
	bQ = nw + aN&255<<2 + 17408
	goto R
eM:
	if dU == 536936448 {
		nr = *(*int32)(unsafe.Add(a, uint32(d)+112))
		ns = *(*int32)(unsafe.Add(a, uint32(nr)+uint32(_consts[1])))
		bQ = ns + aN&255<<2 + 16384
		goto R
	}
	if dU != 536870912 {
		goto eN
	}
	np = *(*int32)(unsafe.Add(a, uint32(d)+112))
	nq = *(*int32)(unsafe.Add(a, uint32(np)+uint32(_consts[2])))
	bQ = nq + aN&65535<<2
	goto R
eD:
	hB = be + L<<3 + 16
	goto eE
af:
	nD = int32(*(*uint8)(unsafe.Add(a, uint32(n)+273)))
	if nD != 1 {
		goto r
	}
	nE = *(*int32)(unsafe.Add(a, uint32(be&-1048576)))
	if nE != 0 {
		goto r
	}
	if hC != 0 {
		goto eO
	}
eP:
	*(*int32)(unsafe.Add(a, uint32(n)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(n)+192)) = L
	*(*int32)(unsafe.Add(a, uint32(n)+188)) = be
	nG = *(*int32)(unsafe.Add(a, uint32(n)+172))
	nH = *(*int32)(unsafe.Add(a, uint32(n)+184))
	if uint32(nG) < uint32(nH) {
		goto r
	}
	nI = int32(*(*uint8)(unsafe.Add(a, uint32(n)+272)))
	if nI == 0 {
		goto eQ
	}
eR:
	T = *(*int32)(unsafe.Add(a, uint32(n)+256))
	hH = *(*int32)(unsafe.Add(a, uint32(T)+144))
	nL = *(*int32)(unsafe.Add(a, uint32(hH)))
	nM = *(*int32)(unsafe.Add(a, uint32(nL)+968))
	if nM == 3 {
		goto aT
	}
	nN = *(*int32)(unsafe.Add(a, uint32(T)+204))
	if nN != 99 {
		goto aT
	}
	nO = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T)+208)) = nO
	nP = *(*int32)(unsafe.Add(a, uint32(T)+20))
	dY = nP - 1
	hI = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if uint32(hI) <= uint32(dY) {
		goto eS
	}
	nQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	nR = *(*int32)(unsafe.Add(a, uint32(nQ+dY<<2)))
	*(*int32)(unsafe.Add(a, uint32(T)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(T))) = nR - -1048576
	nS = *(*int32)(unsafe.Add(a, uint32(hH)))
	dZ = *(*int32)(unsafe.Add(a, uint32(nS)+68))
	nT = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(dZ)+1260)), base.Ui32(int32(1))))
	nU = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(dZ)+1276)), uint32(nU))
	m.StepsLeft = c - 1
	Fn7353(m, dZ)
	a = m.M
	c = m.StepsLeft
aT:
	goto r
eF:
	hD = L + 1
	if uint32(hD) < uint32(bf) {
		goto af
	}
	nB = *(*int32)(unsafe.Add(a, uint32(n)+196))
	dV = nB + bf
	dW = hD
	goto eG
eH:
	dX = L
	goto eI
eJ:
	hF = dV
	goto eK
eO:
	m.StepsLeft = c - 1
	nF = Fn1126(m, n+160, n+188)
	a = m.M
	c = m.StepsLeft
	if nF == 0 {
		goto d4
	}
	goto eP
eQ:
	hG = 1
	*(*uint8)(unsafe.Add(a, uint32(n)+272)) = uint8(hG)
	nJ = *(*int32)(unsafe.Add(a, uint32(n)+252))
	nK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(nJ)+2284)), base.Ui32(hG)))
	goto eR
eS:
	m.StepsLeft = c - 1
	Fn10874(m, dY, hI)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
as:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8614368
	base.Wasm_trap_unreachable()
	for {
	}
e:
	nZ = int32(*(*uint8)(unsafe.Add(a, uint32(O)+uint32(_consts[3]))))
	d3 = nZ
	goto ar
b5:
	hK = base.I32_wrap_i64(int64(uint64(eE) >> 32))
	aO = 0
	aP = d0
eT:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	hL = aO + 1
	if uint32(N) < uint32(hL) {
		O = aP
		goto e
	}
	if uint32(N) < uint32(aO) {
		goto as
	}
	hM = int32(*(*uint8)(unsafe.Add(a, uint32(aO+hK))))
	if 6 < uint32(hM) {
		O = aP
		goto e
	}
	hN = aO + 5
	if uint32(N) < uint32(hN) {
		O = aP
		goto e
	}
	nW = *(*int32)(unsafe.Add(a, uint32(hL+hK)))
	switch hM - 1 {
	case 0:
		goto eU
	case 1:
		goto eV
	default:
		d1 = hN
	}
aU:
	hQ = aP + int32(uint32(nW^-1)>>31)
	if uint32(hQ) < 17 {
		aO = d1
		aP = hQ
		goto eT
	}
	goto b9
eV:
	hP = aO + 9
	if uint32(N) < uint32(hP) {
		O = aP
		goto e
	}
	d1 = hP
	goto aU
eU:
	hO = aO + 13
	if uint32(N) < uint32(hO) {
		O = aP
		goto e
	}
	d1 = hO
	goto aU
b7:
	hU = bg + 13
	if uint32(N) < uint32(hU) {
		O = aQ
		goto e
	}
	d2 = hU
	goto at
b8:
	hT = bg + 9
	if uint32(hT) <= uint32(N) {
		d2 = hT
		goto at
	}
	O = aQ
	goto e
eW:
	h5 = d + 12
	*(*int32)(unsafe.Add(a, uint32(b))) = h5
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = cD
	h6 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = h6
	if cD != 0 {
		goto eX
	}
	iu = cB
	iv = h6
	iw = h5
eY:
	*(*int32)(unsafe.Add(a, uint32(iw))) = iv
	ee = iu
	goto aO
j:
	n2 = *(*int32)(unsafe.Add(a, uint32(d)+88))
	n3 = *(*int32)(unsafe.Add(a, uint32(n2)+72))
	n4 = *(*int32)(unsafe.Add(a, uint32(n3+56)))
	hX = *(*int32)(unsafe.Add(a, uint32(n4+aR<<2)+876))
	if hX != 0 {
		goto eZ
	}
	m.StepsLeft = c - 1
	hY = Fn5434(m, d, cC)
	a = m.M
	c = m.StepsLeft
	hZ = d + 20
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = hZ
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = hY
	h0 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y + 4
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = h0
	if hY == 0 {
		goto e0
	}
	h1 = y + 12
e1:
	n6 = *(*int32)(unsafe.Add(a, uint32(d4)))
	h2 = 0
	m.StepsLeft = c - 1
	n7 = Fn1633(m, d, cC, base.B2i32(n6 != h2), h1, h2)
	a = m.M
	c = m.StepsLeft
	n8 = *(*int32)(unsafe.Add(a, uint32(y)+4))
	n9 = *(*int32)(unsafe.Add(a, uint32(y)+8))
	cD = n7
	h3 = n9
	h4 = n8
e2:
	*(*int32)(unsafe.Add(a, uint32(h4))) = h3
	m.G0 = y + 16
	goto eW
cc:
	aR = 1
	goto j
ch:
	aR = 6
	goto j
cg:
	aR = 5
	goto j
cf:
	aR = 4
	goto j
ce:
	aR = 3
	goto j
cd:
	aR = 2
	goto j
ca:
	cC = 2
	goto cb
e0:
	cD = 0
	h3 = h0
	h4 = hZ
	goto e2
eZ:
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = hX
	*(*int32)(unsafe.Add(a, uint32(y)+4)) = d + 20
	n5 = *(*int32)(unsafe.Add(a, uint32(d)+20))
	*(*int32)(unsafe.Add(a, uint32(d)+20)) = y + 4
	*(*int32)(unsafe.Add(a, uint32(y)+8)) = n5
	h1 = y + 12
	goto e1
eX:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = 2
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d + 48
	oa = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = oa
	*(*int32)(unsafe.Add(a, uint32(b)+40)) = d + 52
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = -523986010112
	ob = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b + 40
	*(*int32)(unsafe.Add(a, uint32(b)+44)) = ob
	if C == 0 {
		eb = cD
		goto ag
	}
	h7 = b + 8
	h8 = b + 68
	bh = cB
	h9 = 1
e3:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	if uint32(C) < uint32(bh) {
		goto h
	}
	ia = int32(*(*uint8)(unsafe.Add(a, uint32(bh+K))))
	if 6 < uint32(ia) {
		goto z
	}
	cE = bh + 5
	if uint32(C) < uint32(cE) {
		goto z
	}
	ib = *(*int32)(unsafe.Add(a, uint32(h9+K)))
	if ib < 0 {
		goto e4
	}
	cF = 1
e5:
	d5 = ib & 2147483647
	ic = ia - 1
	switch ic {
	case 0:
		goto e6
	case 1:
		goto e7
	default:
	}
	cG = cE
	cU = 0
	cV = base.I64_extend_i32_u(d5) | base.I64_extend_i32_u(cF)<<32
aV:
	ae = base.I32_wrap_i64(cV)
	if cV&12884901888 == 8589934592 {
		goto e8
	}
	if ae&-268435456 == 268435456 {
		goto e9
	}
	d6 = ae & -268238848
	if d6 != 537001984 {
		goto fa
	}
	oi = *(*int32)(unsafe.Add(a, uint32(d)+112))
	oj = *(*int32)(unsafe.Add(a, uint32(oi)+uint32(_consts[1])))
	bR = oj + ae&65535<<2
S:
	bi = *(*int32)(unsafe.Add(a, uint32(bR)))
	bS = *(*int32)(unsafe.Add(a, uint32(bi)))
	if bS&512 == 0 {
		cJ = bi
		goto ah
	}
	if bS&2048 != 0 {
		goto fb
	}
	om = *(*int32)(unsafe.Add(a, uint32(bi)+8))
	if bS&64 != 0 {
		goto fc
	}
	aS = om
fd:
	cH = *(*int32)(unsafe.Add(a, uint32(bi)+4))
	if bS&1024 != 0 {
		goto fe
	}
	op = int32(*(*uint16)(unsafe.Add(a, uint32(aS))))
	im = (op + 208) & 255
	if uint32(cH) < 2 {
		cI = im
		goto ai
	}
	d8 = aS + 2
	in = im
ff:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oq = int32(*(*uint16)(unsafe.Add(a, uint32(d8))))
	io = in*10 + (oq+208)&255
	ip = d8 + 2
	if uint32(ip) < uint32(aS+cH<<1) {
		d8 = ip
		in = io
		goto ff
	}
	d9 = io
fg:
	if d9 < 0 {
		cJ = bi
		goto ah
	}
	cI = d9
ai:
	iq = 1
	cJ = cI<<(uint(iq)%32) | iq
ah:
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = cJ
	switch ic {
	case 0:
		goto fh
	case 1:
		goto fi
	case 2:
		a1 = -532575944704
		goto s
	case 3:
		goto fj
	case 4:
		goto fk
	case 5:
		goto fl
	default:
		goto l
	}
ag:
	oJ = *(*int32)(unsafe.Add(a, uint32(b)+40))
	oK = *(*int32)(unsafe.Add(a, uint32(b)+44))
	*(*int32)(unsafe.Add(a, uint32(oJ))) = oK
	oL = *(*int32)(unsafe.Add(a, uint32(b)+60))
	oM = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(oL))) = oM
	oN = *(*int32)(unsafe.Add(a, uint32(b)+4))
	oO = *(*int32)(unsafe.Add(a, uint32(b)))
	iu = eb
	iv = oN
	iw = oO
	goto eY
fm:
	oI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	eb = oI
	goto ag
z:
	goto fm
e4:
	cF = 2
	goto e5
e7:
	ie = bh + 9
	if uint32(C) < uint32(ie) {
		goto z
	}
	rg = int64(*(*uint32)(unsafe.Add(a, uint32(cE+K))))
	cG = ie
	cU = rg
	cV = base.I64_extend_i32_u(d5) | base.I64_extend_i32_u(cF)<<32
	goto aV
e6:
	id = bh + 13
	if uint32(C) < uint32(id) {
		goto z
	}
	rf = *(*int64)(unsafe.Add(a, uint32(cE+K)))
	cG = id
	cU = rf
	cV = base.I64_extend_i32_u(d5) | base.I64_extend_i32_u(cF)<<32
	goto aV
e8:
	ig = 1
	cJ = ae<<(uint(ig)%32) | ig
	goto ah
e9:
	ih = ae & 268435455
	oc = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(oc) <= uint32(ih) {
		goto b
	}
	od = *(*int32)(unsafe.Add(a, uint32(e)))
	bR = od + ih<<2
	goto S
fn:
	ok = *(*int32)(unsafe.Add(a, uint32(d)+112))
	ol = *(*int32)(unsafe.Add(a, uint32(ok)+uint32(_consts[1])))
	bR = ol + ae&255<<2 + 17408
	goto S
fa:
	if d6 == 536936448 {
		og = *(*int32)(unsafe.Add(a, uint32(d)+112))
		oh = *(*int32)(unsafe.Add(a, uint32(og)+uint32(_consts[1])))
		bR = oh + ae&255<<2 + 16384
		goto S
	}
	if d6 != 536870912 {
		goto fn
	}
	oe = *(*int32)(unsafe.Add(a, uint32(d)+112))
	of = *(*int32)(unsafe.Add(a, uint32(oe)+uint32(_consts[2])))
	bR = of + ae&65535<<2
	goto S
fb:
	cI = int32(uint32(bS) >> 16)
	goto ai
fc:
	aS = bi + 8
	goto fd
fe:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(aS))))
	ii = (on - 48) & 255
	if uint32(cH) < 2 {
		cI = ii
		goto ai
	}
	d7 = aS + 1
	ij = ii
fo:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	oo = int32(*(*uint8)(unsafe.Add(a, uint32(d7))))
	ik = ij*10 + (oo-48)&255
	il = d7 + 1
	if uint32(il) < uint32(cH+aS) {
		d7 = il
		ij = ik
		goto fo
	}
	d9 = ik
	goto fg
s:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a1
	*(*int32)(unsafe.Add(a, uint32(b)+28)) = -1
	oB = *(*int32)(unsafe.Add(a, uint32(d)+56))
	*(*int32)(unsafe.Add(a, uint32(d)+56)) = d4 | 4
	*(*int64)(unsafe.Add(a, uint32(b)+104)) = a1
	*(*int64)(unsafe.Add(a, uint32(b)+92)) = 0
	oC = 127
	*(*uint16)(unsafe.Add(a, uint32(b)+88)) = uint16(oC)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25358768
	*(*int32)(unsafe.Add(a, uint32(b)+76)) = d + 56
	*(*int32)(unsafe.Add(a, uint32(b)+80)) = oB
	is = b + 28
	m.StepsLeft = c - 1
	oD = Fn7000(m, d, h7, h8, b+88, is)
	a = m.M
	c = m.StepsLeft
	oE = *(*int32)(unsafe.Add(a, uint32(b)+76))
	oF = *(*int32)(unsafe.Add(a, uint32(b)+80))
	*(*int32)(unsafe.Add(a, uint32(oE))) = oF
	if oD != 0 {
		goto fp
	}
fq:
	eb = 0
	goto ag
fh:
	a1 = cU
	goto s
fl:
	a1 = -515396075520
	goto s
fk:
	a1 = -515396075519
	goto s
fj:
	a1 = -523986010112
	goto s
fi:
	aT = base.I32_wrap_i64(cU)
	if aT&-268435456 == 268435456 {
		goto fr
	}
	ea = aT & -268238848
	if ea != 537001984 {
		goto fs
	}
	ox = *(*int32)(unsafe.Add(a, uint32(d)+112))
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+uint32(_consts[1])))
	bT = oy + aT&65535<<2
T:
	rh = int64(*(*uint32)(unsafe.Add(a, uint32(bT))))
	a1 = rh | -489626271744
	goto s
fr:
	ir = aT & 268435455
	or = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(or) <= uint32(ir) {
		goto b
	}
	os = *(*int32)(unsafe.Add(a, uint32(e)))
	bT = os + ir<<2
	goto T
ft:
	oz = *(*int32)(unsafe.Add(a, uint32(d)+112))
	oA = *(*int32)(unsafe.Add(a, uint32(oz)+uint32(_consts[1])))
	bT = oA + aT&255<<2 + 17408
	goto T
fs:
	if ea == 536936448 {
		ov = *(*int32)(unsafe.Add(a, uint32(d)+112))
		ow = *(*int32)(unsafe.Add(a, uint32(ov)+uint32(_consts[1])))
		bT = ow + aT&255<<2 + 16384
		goto T
	}
	if ea != 536870912 {
		goto ft
	}
	ot = *(*int32)(unsafe.Add(a, uint32(d)+112))
	ou = *(*int32)(unsafe.Add(a, uint32(ot)+uint32(_consts[2])))
	bT = ou + aT&65535<<2
	goto T
fu:
	it = cG + 1
	if uint32(it) <= uint32(C) {
		bh = cG
		h9 = it
		goto e3
	}
	goto z
fp:
	oG = *(*int32)(unsafe.Add(a, uint32(b)+28))
	if oG == 0 {
		goto fu
	}
	m.StepsLeft = c - 1
	oH = Fn1070(m, is, d, h7, h8)
	a = m.M
	c = m.StepsLeft
	goto fq
d1:
	iA = ee
	goto d2
b0:
	ef = 0
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ef
	if 2 <= uint32(c4) {
		goto fv
	}
	iT = ef
fw:
	o9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	m.StepsLeft = c - 1
	ej = Fn1191(m, d, iT, o9, 1)
	a = m.M
	c = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = cK
	*(*int32)(unsafe.Add(a, uint32(b)+24)) = ej
	iU = *(*int32)(unsafe.Add(a, uint32(d)+12))
	*(*int32)(unsafe.Add(a, uint32(d)+12)) = b + 16
	*(*int32)(unsafe.Add(a, uint32(b)+20)) = iU
	if ej != 0 {
		goto fx
	}
	iY = iU
	iZ = cK
	i0 = ac
fy:
	*(*int32)(unsafe.Add(a, uint32(iZ))) = iY
	pp = *(*int32)(unsafe.Add(a, uint32(b)+28))
	pq = *(*int32)(unsafe.Add(a, uint32(b)+32))
	i1 = pq
	i2 = pp
	i3 = i0
	goto b1
fv:
	ag = iB
	cL = iC
	iI = ef
	iJ = c6
	cW = jP
fz:
	c--
	if c < 0 {
		c = base.StepsOut(m, c)
	}
	iK = ag + 1
	if uint32(H) < uint32(iK) {
		U = ag
		V = cL
		Z = cW
		goto U
	}
	if uint32(ag) <= uint32(H) {
		goto fA
	}
	goto h
fB:
	iT = ei
	goto fw
t:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a2
	o7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	*(*int64)(unsafe.Add(a, uint32(o7+iI<<3))) = a2
	o8 = *(*int32)(unsafe.Add(a, uint32(b)+92))
	iR = 1
	ei = o8 + iR
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = ei
	iS = iJ - iR
	if iS != 0 {
		ag = bj
		cL = bk
		iI = ei
		iJ = iS
		cW = bs
		goto fz
	}
	goto fB
aW:
	bj = iP
	bk = iQ
	bs = eG
	a2 = eG
	goto t
fC:
	bj = U
	bk = V
	bs = Z
	a2 = -515396075520
	goto t
fD:
	bj = U
	bk = V
	bs = Z
	a2 = -515396075519
	goto t
fE:
	bj = U
	bk = V
	bs = Z
	a2 = -523986010112
	goto t
aX:
	aU = base.I32_wrap_i64(eF)
	if aU&-268435456 == 268435456 {
		goto fF
	}
	eh = aU & -268238848
	if eh != 537001984 {
		goto fG
	}
	o3 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	o4 = *(*int32)(unsafe.Add(a, uint32(o3)+uint32(_consts[1])))
	bV = o4 + aU&65535<<2
V:
	rk = int64(*(*uint32)(unsafe.Add(a, uint32(bV))))
	bj = iN
	bk = 2
	bs = eF
	a2 = rk | -489626271744
	goto t
U:
	switch V&255 - 1 {
	case 0:
		iP = U
		iQ = V
		eG = Z
		goto aW
	case 1:
		iN = U
		eF = Z
		goto aX
	case 2:
		bj = U
		bk = V
		bs = Z
		a2 = -532575944704
		goto t
	case 3:
		goto fE
	case 4:
		goto fD
	case 5:
		goto fC
	default:
		goto l
	}
aY:
	U = iK
	V = cL
	Z = cW
	goto U
fA:
	eg = int32(*(*uint8)(unsafe.Add(a, uint32(ag+ay))))
	if 6 < uint32(eg) {
		goto aY
	}
	bU = ag + 5
	if uint32(H) < uint32(bU) {
		goto aY
	}
	switch eg - 1 {
	case 0:
		goto fH
	case 1:
		goto fI
	default:
		U = bU
		V = eg
		Z = 0
		goto U
	}
fJ:
	rj = int64(*(*uint32)(unsafe.Add(a, uint32(bU+ay))))
	iN = iM
	eF = rj
	goto aX
aZ:
	U = bU
	V = cL
	Z = cW
	goto U
fI:
	iM = ag + 9
	if uint32(iM) <= uint32(H) {
		goto fJ
	}
	goto aZ
fH:
	iL = ag + 13
	if uint32(H) < uint32(iL) {
		goto aZ
	}
	ri = *(*int64)(unsafe.Add(a, uint32(bU+ay)))
	iP = iL
	iQ = 1
	eG = ri
	goto aW
fF:
	iO = aU & 268435455
	oX = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(oX) <= uint32(iO) {
		goto b
	}
	oY = *(*int32)(unsafe.Add(a, uint32(e)))
	bV = oY + iO<<2
	goto V
fK:
	o5 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)+uint32(_consts[1])))
	bV = o6 + aU&255<<2 + 17408
	goto V
fG:
	if eh == 536936448 {
		o1 = *(*int32)(unsafe.Add(a, uint32(d)+112))
		o2 = *(*int32)(unsafe.Add(a, uint32(o1)+uint32(_consts[1])))
		bV = o2 + aU&255<<2 + 16384
		goto V
	}
	if eh != 536870912 {
		goto fK
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(d)+112))
	o0 = *(*int32)(unsafe.Add(a, uint32(oZ)+uint32(_consts[2])))
	bV = o0 + aU&65535<<2
	goto V
fx:
	pa = *(*int32)(unsafe.Add(a, uint32(d)+52))
	*(*int32)(unsafe.Add(a, uint32(d)+52)) = b
	*(*int32)(unsafe.Add(a, uint32(b))) = iF
	*(*int32)(unsafe.Add(a, uint32(b)+4)) = pa
	*(*int64)(unsafe.Add(a, uint32(b)+8)) = base.I64_extend_i32_u(ej) | -498216206336
	pb = *(*int32)(unsafe.Add(a, uint32(d)+112))
	pc = *(*int32)(unsafe.Add(a, uint32(pb)+uint32(_consts[2])))
	pd = *(*int32)(unsafe.Add(a, uint32(pc)+1500))
	*(*int32)(unsafe.Add(a, uint32(b)+60)) = d + 48
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = pd
	pe = *(*int32)(unsafe.Add(a, uint32(d)+48))
	*(*int32)(unsafe.Add(a, uint32(d)+48)) = b + 60
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = pe
	iV = b + 36
	iW = 0
	m.StepsLeft = c - 1
	pf = Fn6838(m, d, iV, b+68, b+8, iW)
	a = m.M
	c = m.StepsLeft
	pg = *(*int32)(unsafe.Add(a, uint32(b)+60))
	ph = *(*int32)(unsafe.Add(a, uint32(b)+64))
	*(*int32)(unsafe.Add(a, uint32(pg))) = ph
	if pf == iW {
		ek = ac
		goto a0
	}
	m.StepsLeft = c - 1
	pi = Fn6844(m, d, b+24, 1)
	a = m.M
	c = m.StepsLeft
	if pi == 0 {
		ek = ac
		goto a0
	}
	m.StepsLeft = c - 1
	pj = Fn6844(m, d, iV, 1)
	a = m.M
	c = m.StepsLeft
	pk = *(*int32)(unsafe.Add(a, uint32(b)+36))
	if pj != 0 {
		goto fL
	}
	iX = 0
fM:
	ek = iX
a0:
	pl = *(*int32)(unsafe.Add(a, uint32(b)))
	pm = *(*int32)(unsafe.Add(a, uint32(b)+4))
	*(*int32)(unsafe.Add(a, uint32(pl))) = pm
	pn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	po = *(*int32)(unsafe.Add(a, uint32(b)+20))
	iY = po
	iZ = pn
	i0 = ek
	goto fy
fL:
	iX = pk
	goto fM
bW:
	m.StepsLeft = c - 1
	Fn1062(m, i4)
	a = m.M
	c = m.StepsLeft
	goto bX
bY:
	i5 = el
	goto bZ
m:
	*(*int64)(unsafe.Add(a, uint32(b)+48)) = a3
	pF = *(*int32)(unsafe.Add(a, uint32(b)+88))
	pG = *(*int32)(unsafe.Add(a, uint32(b)+92))
	*(*int64)(unsafe.Add(a, uint32(pF+pG<<3))) = a3
	pH = *(*int32)(unsafe.Add(a, uint32(b)+92))
	ja = 1
	*(*int32)(unsafe.Add(a, uint32(b)+92)) = pH + ja
	if uint32(aW+ja) <= uint32(G) {
		bW = aW
		goto bQ
	}
	goto d
bR:
	i9 = bW + 13
	if uint32(G) < uint32(i9) {
		goto d
	}
	rm = *(*int64)(unsafe.Add(a, 1))
	aW = i9
	a3 = rm
	goto m
bS:
	i7 = bW + 9
	if uint32(G) < uint32(i7) {
		goto d
	}
	aV = *(*int32)(unsafe.Add(a, 1))
	if aV&-268435456 == 268435456 {
		goto fN
	}
	em = aV & -268238848
	if em != 537001984 {
		goto fO
	}
	pB = *(*int32)(unsafe.Add(a, uint32(d)+112))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)+uint32(_consts[1])))
	bY = pC + aV&65535<<2
W:
	rl = int64(*(*uint32)(unsafe.Add(a, uint32(bY))))
	aW = i7
	a3 = rl | -489626271744
	goto m
bU:
	aW = bX
	a3 = -515396075519
	goto m
bV:
	aW = bX
	a3 = -515396075520
	goto m
bT:
	aW = bX
	a3 = -523986010112
	goto m
fN:
	i8 = aV & 268435455
	pv = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(pv) <= uint32(i8) {
		goto b
	}
	pw = *(*int32)(unsafe.Add(a, uint32(e)))
	bY = pw + i8<<2
	goto W
fP:
	pD = *(*int32)(unsafe.Add(a, uint32(d)+112))
	pE = *(*int32)(unsafe.Add(a, uint32(pD)+uint32(_consts[1])))
	bY = pE + aV&255<<2 + 17408
	goto W
fO:
	if em == 536936448 {
		pz = *(*int32)(unsafe.Add(a, uint32(d)+112))
		pA = *(*int32)(unsafe.Add(a, uint32(pz)+uint32(_consts[1])))
		bY = pA + aV&255<<2 + 16384
		goto W
	}
	if em != 536870912 {
		goto fP
	}
	px = *(*int32)(unsafe.Add(a, uint32(d)+112))
	py = *(*int32)(unsafe.Add(a, uint32(px)+uint32(_consts[2])))
	bY = py + aV&65535<<2
	goto W
bL:
	m.StepsLeft = c - 1
	Fn1062(m, jb)
	a = m.M
	c = m.StepsLeft
	goto bM
bN:
	jc = en
	goto bO
bK:
	cd = 0
	ce = bn
	goto E
bh:
	jf = aX & 268435455
	pS = *(*int32)(unsafe.Add(a, uint32(e)+4))
	if uint32(pS) <= uint32(jf) {
		goto b
	}
	pT = *(*int32)(unsafe.Add(a, uint32(e)))
	b8 = pT + jf<<2
	goto F
fQ:
	p0 = *(*int32)(unsafe.Add(a, uint32(d)+112))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+uint32(_consts[1])))
	b8 = p1 + aX&255<<2 + 17408
	goto F
bi:
	if eo == 536936448 {
		pW = *(*int32)(unsafe.Add(a, uint32(d)+112))
		pX = *(*int32)(unsafe.Add(a, uint32(pW)+uint32(_consts[1])))
		b8 = pX + aX&255<<2 + 16384
		goto F
	}
	if eo != 536870912 {
		goto fQ
	}
	pU = *(*int32)(unsafe.Add(a, uint32(d)+112))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+uint32(_consts[2])))
	b8 = pV + aX&65535<<2
	goto F
bj:
	jh = *(*int32)(unsafe.Add(a, uint32(W+12)))
	*(*int64)(unsafe.Add(a, uint32(cM)+8)) = -523986010112
	b9 = 3
	ji = D + 40
	jQ = *(*int64)(unsafe.Add(a, uint32(ji)))
	if uint64(jQ) < 18446743571198377984 {
		goto A
	}
	ca = base.I32_wrap_i64(jQ)
	cN = ca & -1048576
	p6 = *(*int32)(unsafe.Add(a, uint32(cN)))
	if p6 != 0 {
		goto A
	}
	ep = *(*int32)(unsafe.Add(a, uint32(cN)+32))
	p7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ep)+8))))
	if p7 == 0 {
		goto A
	}
	p8 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cN+int32(uint32(ca)>>6)&16380-192)))))
	if int32(uint32(p8)>>(uint(int32(uint32(ca)>>3))%32))&1 != 0 {
		goto A
	}
	p9 = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+16)))
	if p9 == 1 {
		goto fR
	}
fS:
	qe = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	qf = int32(*(*uint8)(unsafe.Add(a, uint32(ca&-4096)+4)))
	qg = *(*int32)(unsafe.Add(a, uint32(qf<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, qe, ca, qg)
	a = m.M
	c = m.StepsLeft
A:
	eH = *(*int64)(unsafe.Add(a, uint32(cM+8)))
	*(*int64)(unsafe.Add(a, uint32(ji))) = eH
	if uint64(eH) < 18446743571198377984 {
		goto u
	}
	p = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(eH)&-1048576)))
	if p == 0 {
		goto u
	}
	jj = *(*int32)(unsafe.Add(a, uint32(p)+188))
	if jj != D {
		goto aj
	}
	bp = *(*int32)(unsafe.Add(a, uint32(p)+192))
	if uint32(b9) < uint32(bp) {
		goto fT
	}
	qi = *(*int32)(unsafe.Add(a, uint32(p)+196))
	jl = qi + bp
	if uint32(jl) < uint32(b9) {
		goto aj
	}
	eq = 4
	er = jl
fU:
	if uint32(b9) < uint32(bp) {
		goto fV
	}
	es = bp
fW:
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = es
	if uint32(eq) < uint32(er) {
		goto fX
	}
	jm = eq
fY:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = jm - es
fZ:
	jn = D + 24
	jR = *(*int64)(unsafe.Add(a, uint32(jn)))
	if uint64(jR) < 18446743571198377984 {
		goto B
	}
	cb = base.I32_wrap_i64(jR)
	cO = cb & -1048576
	qo = *(*int32)(unsafe.Add(a, uint32(cO)))
	if qo != 0 {
		goto B
	}
	et = *(*int32)(unsafe.Add(a, uint32(cO)+32))
	qp = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(et)+8))))
	if qp == 0 {
		goto B
	}
	qq = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cO+int32(uint32(cb)>>6)&16380-192)))))
	if int32(uint32(qq)>>(uint(int32(uint32(cb)>>3))%32))&1 != 0 {
		goto B
	}
	qr = int32(*(*uint8)(unsafe.Add(a, uint32(et)+16)))
	if qr == 1 {
		goto f0
	}
f1:
	qw = *(*int32)(unsafe.Add(a, uint32(et)+4))
	qx = int32(*(*uint8)(unsafe.Add(a, uint32(cb&-4096)+4)))
	qy = *(*int32)(unsafe.Add(a, uint32(qx<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, qw, cb, qy)
	a = m.M
	c = m.StepsLeft
B:
	*(*int64)(unsafe.Add(a, uint32(jn))) = base.I64_extend_i32_u(jh) | -489626271744
	t = *(*int32)(unsafe.Add(a, uint32(jh&-1048576)))
	if t == 0 {
		goto C
	}
	jo = *(*int32)(unsafe.Add(a, uint32(t)+188))
	if jo != D {
		goto ak
	}
	cP = *(*int32)(unsafe.Add(a, uint32(t)+192))
	if 2 <= uint32(cP) {
		goto f2
	}
	qA = *(*int32)(unsafe.Add(a, uint32(t)+196))
	jp = qA + cP
	if jp == 0 {
		goto ak
	}
	eu = jp
f3:
	jq = base.B2i32(cP != 0)
	*(*int32)(unsafe.Add(a, uint32(t)+192)) = jq
	jr = 2
	if uint32(eu) <= uint32(jr) {
		goto f4
	}
	js = eu
f5:
	*(*int32)(unsafe.Add(a, uint32(t)+196)) = js - jq
f6:
	jt = D + 32
	jS = -541165879296
	jT = *(*int64)(unsafe.Add(a, uint32(jt)))
	if jT&-4294967296 != jS {
		goto f7
	}
	jU = jT & 4294967040
f8:
	*(*int64)(unsafe.Add(a, uint32(jt))) = base.I64_extend_i32_u(p4)&255 | jU | -541165879296
	ju = D + 16
	jV = *(*int64)(unsafe.Add(a, uint32(ju)))
	if uint64(jV) < 18446743571198377984 {
		goto D
	}
	cc = base.I32_wrap_i64(jV)
	cQ = cc & -1048576
	qG = *(*int32)(unsafe.Add(a, uint32(cQ)))
	if qG != 0 {
		goto D
	}
	ev = *(*int32)(unsafe.Add(a, uint32(cQ)+32))
	qH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ev)+8))))
	if qH == 0 {
		goto D
	}
	qI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cQ+int32(uint32(cc)>>6)&16380-192)))))
	if int32(uint32(qI)>>(uint(int32(uint32(cc)>>3))%32))&1 != 0 {
		goto D
	}
	qJ = int32(*(*uint8)(unsafe.Add(a, uint32(ev)+16)))
	if qJ == 1 {
		goto f9
	}
ga:
	qO = *(*int32)(unsafe.Add(a, uint32(ev)+4))
	qP = int32(*(*uint8)(unsafe.Add(a, uint32(cc&-4096)+4)))
	qQ = *(*int32)(unsafe.Add(a, uint32(qP<<2)+uint32(_consts[7])))
	m.StepsLeft = c - 1
	Fn3508(m, qO, cc, qQ)
	a = m.M
	c = m.StepsLeft
D:
	*(*int64)(unsafe.Add(a, uint32(ju))) = -541165879296
	goto bk
fR:
	qa = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	qb = *(*int32)(unsafe.Add(a, uint32(qa)+68))
	qc = m.G1
	qd = *(*int32)(unsafe.Add(a, uint32(qc+172)))
	if qb != qd {
		goto A
	}
	goto fS
gb:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
u:
	goto fZ
aj:
	qj = int32(*(*uint8)(unsafe.Add(a, uint32(p)+273)))
	if qj != 1 {
		goto u
	}
	qk = *(*int32)(unsafe.Add(a, uint32(D&-1048576)))
	if qk != 0 {
		goto u
	}
	if jj != 0 {
		goto gc
	}
gd:
	*(*int32)(unsafe.Add(a, uint32(p)+196)) = 1
	*(*int32)(unsafe.Add(a, uint32(p)+192)) = b9
	*(*int32)(unsafe.Add(a, uint32(p)+188)) = D
	qm = *(*int32)(unsafe.Add(a, uint32(p)+172))
	qn = *(*int32)(unsafe.Add(a, uint32(p)+184))
	if uint32(qm) < uint32(qn) {
		goto u
	}
	m.StepsLeft = c - 1
	Fn3388(m, p, 21)
	a = m.M
	c = m.StepsLeft
	goto u
fT:
	jk = 4
	if uint32(jk) < uint32(bp) {
		goto aj
	}
	qh = *(*int32)(unsafe.Add(a, uint32(p)+196))
	eq = jk
	er = qh + bp
	goto fU
fV:
	es = b9
	goto fW
fX:
	jm = er
	goto fY
gc:
	m.StepsLeft = c - 1
	ql = Fn1126(m, p+160, p+188)
	a = m.M
	c = m.StepsLeft
	if ql == 0 {
		goto gb
	}
	goto gd
f0:
	qs = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	qt = *(*int32)(unsafe.Add(a, uint32(qs)+68))
	qu = m.G1
	qv = *(*int32)(unsafe.Add(a, uint32(qu+172)))
	if qt != qv {
		goto B
	}
	goto f1
ge:
	m.StepsLeft = c - 1
	Fn6691(m, 8579281)
	a = m.M
	c = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
C:
	goto f6
ak:
	qB = int32(*(*uint8)(unsafe.Add(a, uint32(t)+273)))
	if qB != 1 {
		goto C
	}
	qC = *(*int32)(unsafe.Add(a, uint32(D&-1048576)))
	if qC != 0 {
		goto C
	}
	if jo != 0 {
		goto gf
	}
gg:
	*(*int64)(unsafe.Add(a, uint32(t)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(t)+188)) = D
	qE = *(*int32)(unsafe.Add(a, uint32(t)+172))
	qF = *(*int32)(unsafe.Add(a, uint32(t)+184))
	if uint32(qE) < uint32(qF) {
		goto C
	}
	m.StepsLeft = c - 1
	Fn3388(m, t, 21)
	a = m.M
	c = m.StepsLeft
	goto C
f2:
	if cP != 2 {
		goto ak
	}
	qz = *(*int32)(unsafe.Add(a, uint32(t)+196))
	eu = qz + 2
	goto f3
f4:
	js = jr
	goto f5
gf:
	m.StepsLeft = c - 1
	qD = Fn1126(m, t+160, t+188)
	a = m.M
	c = m.StepsLeft
	if qD == 0 {
		goto ge
	}
	goto gg
f7:
	jU = jS
	goto f8
f9:
	qK = *(*int32)(unsafe.Add(a, uint32(cQ)+4))
	qL = *(*int32)(unsafe.Add(a, uint32(qK)+68))
	qM = m.G1
	qN = *(*int32)(unsafe.Add(a, uint32(qM+172)))
	if qL != qN {
		goto D
	}
	goto ga
bl:
	cd = 0
	ce = h
	goto E
bf:
	jw = r
	goto bg
bd:
	jx = s
	goto be
}
func Fn3105(m *base.Module, l0 int32, l1 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var bB, dj, aN, dk, o4, o5, bC, hs, dl, o6, o7, ht, hu, e, c, o8 int32
	var dm, o9, pa, pb, pc, l, aO, aa, dn, do, ab, bD, ac, pd, aA, pe int32
	var dp, hv, pf, hw, pg, ph, hx, hy, hz, hA, hB, dq, ad, bE, pi, pj int32
	var bF, dr, ds, dt, pk, pl, du, pm, pn, I, hC, po, hD, pp, pq, hE int32
	var pr, ps, pt, pu, pv, hF, pw, dv, px, py, dw, pz, bG, aP, pA, dx int32
	var hG, pB, hH, pC, pD, hI, hJ, hK, hL, hM, dy, ae, hN, af, hO, pE int32
	var hP, hQ, pF, pG, pH, hR, pI, pJ, pK, pL, pM, dz, aB, pN, pO, pP int32
	var pQ, dA, pR, pS, pT, pU, pV, pW, pX, pY, pZ, p0, p1, p2, p3, p4 int32
	var dB, p5, bH, bI, p6, p7, p8, p9, aC, dC, aD, hS, aQ, aR, qa, dD int32
	var qb, qc, bJ, qd, qe, bK, dE, dF, dG, qf, qg, dH, qh, qi, u, qj int32
	var qk, hT, hU, ql, qm, hV, qn, qo, qp, qq, qr, aS, dI, hW, hX, hY int32
	var hZ, dJ, h0, h1, dK, qs, h, h2, dL, qt, dM, bL, h3, h4, h5, h6 int32
	var qu, qv, h7, qw, qx, qy, qz, h8, qA, qB, qC, dN, h9, bM, qD, qE int32
	var bN, dO, dP, dQ, qF, qG, dR, qH, qI, J, qJ, qK, qL, ia, bO, qM int32
	var qN, bP, dS, dT, dU, qO, qP, dV, qQ, qR, v, qS, qT, ib, qU, qV int32
	var ic, qW, qX, qY, qZ, q0, B, q1, q2, q3, q4, dW, q5, q6, q7, q8 int32
	var q9, ra, dX, rb, id, rc, rd, ie, re, rf, ig, rg, ih, aT, dY, ii int32
	var ij, ik, dZ, rh, bQ, d0, ri, d1, il, im, in, aE, bR, io, rj, ip int32
	var bS, rk, iq, ir, rl, is, ag, rm, it, aU, iu, iv, iw, d2, rn, bT int32
	var d3, ro, d4, ix, iy, iz, iA, rp, rq, rr, iB, aV, d5, iC, iD, iE int32
	var d6, rs, bU, d7, rt, d8, iF, iG, iH, ah, d9, iI, iJ, aW, ru, rv int32
	var rw, iK, rx, iL, iM, ry, iN, V, rz, iO, rA, rB, iP, rC, rD, iQ int32
	var rE, iR, aX, iS, iT, iU, ea, rF, bV, eb, rG, ec, iV, iW, iX, iY int32
	var rH, rI, rJ, iZ, aY, i0, i1, i2, ed, rK, bW, ee, rL, ef, i3, i4 int32
	var i5, i6, rM, i7, rN, rO, i8, rP, rQ, i9, rR, ja, aZ, jb, jc, jd int32
	var eg, rS, bX, eh, rT, ei, je, jf, jg, jh, rU, rV, rW, rX, rY, rZ int32
	var g, bY, bZ, W, ai, R, a0, ji, aj, r0, aF, r1, ej, jj, r2, jk int32
	var r3, r4, jl, jm, jn, jo, jp, ek, ak, b0, r5, r6, b1, el, em, en int32
	var r7, r8, eo, K, jq, r9, jr, sa, sb, js, sc, sd, se, sf, sg, ep int32
	var sh, b2, jt, si, eq, sj, al, a1, sk, er, ju, sl, jv, sm, sn, jw int32
	var jx, jy, jz, jA, es, aG, jB, jC, b3, jD, et, so, b4, sp, sq, b5 int32
	var eu, ev, ew, sr, ss, ex, q, st, su, jE, sv, sw, jF, sx, sy, sz int32
	var sA, sB, sC, jG, jH, sD, sE, a2, sF, sG, ey, sH, sI, sJ, sK, ez int32
	var b6, aH, sL, sM, sN, sO, jI, jJ, aI, sP, eA, jK, sQ, jL, sR, sS int32
	var jM, jN, jO, jP, jQ, eB, am, b7, sT, sU, b8, eC, eD, eE, sV, sW int32
	var eF, sX, sY, L, jR, sZ, jS, s0, s1, jT, jU, s2, s3, s4, s5, s6 int32
	var a3, b9, s7, s8, aJ, s9, jV, ta, tb, an, jW, jX, tc, eG, jY, td int32
	var jZ, te, tf, j0, j1, j2, j3, j4, eH, ao, ca, tg, th, cb, eI, eJ int32
	var eK, ti, tj, eL, tk, tl, N, j5, tm, j6, tn, to, j7, j8, tp, tq int32
	var tr, ts, tt, a4, cc, tu, tv, tw, tx, ty, X, tz, ap, j9, ka, tA int32
	var eM, kb, tB, kc, tC, tD, kd, ke, kf, kg, kh, eN, aq, tE, cd, tF int32
	var tG, ce, eO, eP, eQ, tH, tI, eR, tJ, tK, C, ki, tL, kj, tM, tN int32
	var kk, tO, tP, tQ, tR, tS, kl, tT, cf, tU, km, a5, kn, ko, kp, eS int32
	var tV, cg, eT, tW, eU, kq, kr, ks, kt, tX, ku, a6, kv, kw, kx, eV int32
	var tY, ch, eW, tZ, eX, ky, kz, kA, kB, t0, t1, t2, t3, eY, t4, t5 int32
	var t6, kC, t7, t8, kD, t9, ua, kE, ub, uc, ud, ue, kF, uf, ug, kG int32
	var kH, uh, kI, ui, uj, aK, kJ, uk, ul, um, kK, un, uo, up, uq, ur int32
	var ci, us, ut, kL, uu, uv, kM, kN, uw, ux, kO, kP, cj, uy, uz, ck int32
	var eZ, e0, e1, uA, uB, e2, uC, uD, O, uE, uF, kQ, kR, uG, uH, kS int32
	var uI, uJ, uK, uL, uM, e3, kT, uN, uO, uP, uQ, uR, uS, cl, uT, uU int32
	var uV, uW, e4, uX, uY, uZ, u0, u1, u2, u3, u4, u5, u6, kU, a7, kV int32
	var kW, kX, e5, u7, cm, e6, u8, e7, kY, kZ, k0, k1, u9, va, vb, vc int32
	var e8, vd, k2, a8, k3, k4, k5, e9, ve, cn, fa, vf, fb, k6, k7, k8 int32
	var k9, vg, vh, vi, vj, fc, vk, vl, vm, la, a9, lb, lc, ld, fd, vn int32
	var co, fe, vo, ff, le, lf, lg, lh, vp, vq, vr, vs, fg, vt, vu, vv int32
	var vw, vx, vy, fh, vz, li, ba, lj, lk, ll, fi, vA, cp, fj, vB, fk int32
	var lm, ln, lo, lp, vC, vD, vE, vF, fl, vG, vH, vI, vJ, vK, vL, vM int32
	var vN, cq, vO, vP, vQ, vR, vS, vT, cr, vU, lq, bb, lr, ls, lt, fm int32
	var vV, cs, fn, vW, fo, lu, lv, lw, lx, vX, vY, vZ, v0, v1, v2, v3 int32
	var v4, v5, v6, ct, v7, v8, v9, wa, fp, wb, wc, wd, we, wf, fq, wg int32
	var wh, wi, wj, wk, wl, fr, wm, ly, bc, lz, lA, lB, fs, wn, cu, ft int32
	var wo, fu, lC, lD, lE, lF, wp, wq, wr, ws, fv, wt, wu, wv, ww, wx int32
	var wy, cv, wz, wA, wB, lG, wC, wD, lH, wE, wF, lI, wG, wH, wI, wJ int32
	var fw, wK, wL, wM, wN, fx, wO, wP, wQ, wR, fy, wS, wT, wU, wV, lJ int32
	var lK, wW, wX, lL, lM, wY, lN, cw, wZ, w0, cx, fz, fA, fB, w1, w2 int32
	var fC, w3, w4, w, w5, w6, lO, lP, lQ, w7, w8, lR, w9, xa, xb, xc int32
	var xd, fD, lS, xe, xf, fE, xg, lT, xh, lU, xi, ar, as, fF, lV, xj int32
	var fG, lW, xk, lX, xl, xm, lY, lZ, l2, l3, l4, fH, at, xn, cy, xo int32
	var xp, cz, fI, fJ, fK, xq, xr, fL, D, l5, xs, l6, xt, xu, l7, xv int32
	var xw, xx, xy, xz, l8, l9, cA, xA, xB, cB, fM, fN, fO, xC, xD, fP int32
	var P, ma, mb, xE, mc, xF, xG, md, me, xH, xI, xJ, xK, xL, xM, xN int32
	var cC, xO, xP, xQ, xR, xS, xT, xU, mf, bd, mg, mh, mi, fQ, xV, cD int32
	var fR, xW, fS, mj, mk, ml, mm, xX, mn, be, mo, mp, mq, fT, xY, cE int32
	var fU, xZ, fV, mr, ms, mt, mu, x0, mv, bf, mw, mx, my, fW, x1, cF int32
	var fX, x2, fY, mz, mA, mB, mC, x3, mD, bg, mE, mF, mG, fZ, x4, cG int32
	var f0, x5, f1, mH, mI, mJ, mK, x6, mL, bh, mM, mN, mO, f2, x7, cH int32
	var f3, x8, f4, mP, mQ, mR, mS, x9, mT, bi, mU, mV, mW, f5, ya, cI int32
	var f6, yb, f7, mX, mY, mZ, m0, yc, m1, bj, m2, m3, m4, f8, yd, cJ int32
	var f9, ye, ga, m5, m6, m7, m8, yf, yg, yh, yi, f, gb, m9, na, gc int32
	var nb, yj, cK, gd, yk, ge, nc, nd, ne, r, Y, bk, cL, au, Q, S int32
	var nf, yl, Z, cM, aL, ng, cN, ym, yn, cO, gf, gg, gh, yo, yp, gi int32
	var yq, yr, s, ys, nh, yt, ni, yu, yv, nj, nk, yw, yx, yy, yz, yA int32
	var yB, yC, yD, cP, nl, nm, gj, bl, yE, i, nn, gk, yF, gl, cQ, no int32
	var np, nq, nr, yG, yH, ns, yI, yJ, yK, yL, nt, yM, yN, yO, gm, cR int32
	var yP, yQ, cS, gn, gp, gq, yR, yS, gr, yT, yU, n, yV, yW, nu, nv int32
	var yX, yY, nw, yZ, y0, y1, y2, y3, y4, y5, bm, cT, cU, bn, gs, bo int32
	var nx, ny, y6, nz, nA, gt, nB, gu, E, nC, y7, y8, y9, bp, x, nD int32
	var gv, za, j, nE, gw, zb, gx, cV, nF, nG, nH, nI, zc, zd, nJ, ze int32
	var zf, zg, zh, nK, zi, zj, zk, gy, cW, zl, zm, cX, gz, gA, gB, zn int32
	var zo, gC, o, zp, zq, nL, nM, zr, zs, nN, zt, zu, zv, zw, zx, zy int32
	var nO, gD, nP, cY, gE, zz, zA, zB, nQ, zC, zD, zE, zF, zG, nR, zH int32
	var nS, nT, zI, bq, nU, nV, nW, cZ, nX, nY, zJ, zK, zL, gF, zM, nZ int32
	var zN, zO, c0, n0, n1, n2, br, F, n3, gG, zP, k, n4, gH, zQ, gI int32
	var c1, n5, n6, n7, n8, zR, zS, n9, zT, zU, zV, zW, oa, zX, zY, zZ int32
	var gJ, c2, z0, z1, c3, gK, gL, gM, z2, z3, gN, p, z4, z5, ob, oc int32
	var z6, z7, od, z8, z9, Aa, Ab, Ac, Ad, oe, of, c4, og, oh, oi, oj int32
	var ok, Ae, G, H, y, Af, Ag, ol, om, on, Ah, Ai, bs, bt, gO, Aj int32
	var oo, Ak, Al, aM, Am, An, Ao, Ap, Aq, op, bu, gP, oq, or, os, gQ int32
	var Ar, c5, gR, As, gS, ot, ou, ov, c6, bv, gT, ow, ox, bw, bx, At int32
	var z, Au, by, gU, oy, Av, gV, oz, oA, Aw, gW, oB, Ax, Ay, oC, oD int32
	var Az, bz, oE, oF, oG, c7, av, oH, c8, c9, AA, AB, da, gX, gY, gZ int32
	var AC, AD, g0, AE, AF, t, AG, AH, oI, oJ, AI, AJ, oK, AK, AL, AM int32
	var AN, AO, g1, oL, oM, oN, g2, AP, g3, AQ, oO, AR, db, AS, AT, dc int32
	var g4, g5, g6, AU, AV, g7, AW, AX, A, AY, AZ, oP, oQ, oR, A0, A1 int32
	var oS, A2, A3, A4, A5, A6, aw, A7, A8, A9, Ba, g8, Bb, Bc, Bd, Be int32
	var g9, Bf, Bg, Bh, Bi, ha, Bj, Bk, Bl, Bm, hb, Bn, Bo, Bp, Bq, hc int32
	var Br, Bs, Bt, Bu, hd, Bv, Bw, Bx, By, he, Bz, BA, BB, BC, hf, BD int32
	var oT, bA, oU, oV, oW, hg, BE, dd, hh, BF, hi, oX, oY, oZ, o0, d int32
	var hj, BG int32
	var hk, hl, T, o1, hm, hn, ho, hp, hq, hr, BH, BI, ax, ay, az, BJ float64
	var BK, BL, BM, U, BN, BO, BP float64
	var BQ, BR, BS, BT, de, o2, df, BU, BV, BW, BX, BY, BZ, B0, o3, B1 int64
	var B2, B3, B4, B5, B6, B7, B8, B9, Ca, Cb, Cc, Cd, dg, Ce, dh, Cf int64
	var di, Cg, Ch, Ci int64
	bB = 0
	dj = m.G0
	aN = *(*int32)(unsafe.Add(a, uint32(l0)))
	dk = *(*int32)(unsafe.Add(a, uint32(aN)+100))
	if dk == bB {
		goto ca
	}
	o5 = *(*int32)(unsafe.Add(a, uint32(dk)+104))
	*(*int32)(unsafe.Add(a, uint32(dk)+104)) = o5 + 1
	bC = *(*int32)(unsafe.Add(a, uint32(l0)))
	hs = *(*int32)(unsafe.Add(a, uint32(bC)+92))
	dl = *(*int32)(unsafe.Add(a, uint32(aN)+100))
	if dl == 0 {
		ht = bC
		hu = hs
		goto L
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(dl)+104))
	o7 = *(*int32)(unsafe.Add(a, uint32(dl)+108))
	if uint32(o7) <= uint32(o6) {
		dm = bC
		goto M
	}
	if uint32(hs) < uint32(dj) {
		goto N
	}
	dm = bC
M:
	o9 = 1
	*(*uint8)(unsafe.Add(a, uint32(dm)+72)) = uint8(o9)
	d = 0
a:
	hj = *(*int32)(unsafe.Add(a, uint32(aN)+100))
	if hj != 0 {
		goto cb
	}
cc:
	m.G0 = dj
	m.StepsLeft = b
	return d
cd:
	BD = m.G0
	oT = 16
	bA = BD - oT
	m.G0 = bA
	oU = c + oT
	oV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if oV != 0 {
		goto ce
	}
	oZ = oU
cf:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = oZ
	o0 = 1
cg:
	m.G0 = bA + 16
	d = o0
	goto a
ch:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8604618
	base.Wasm_trap_unreachable()
	for {
	}
ci:
	Bz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Bz == 0 {
		goto O
	}
	m.StepsLeft = b - 1
	BA = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if BA != 0 {
		goto O
	}
	hf = 0
P:
	d = hf
	goto a
cj:
	Bv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Bv == 0 {
		goto Q
	}
	m.StepsLeft = b - 1
	Bw = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if Bw != 0 {
		goto Q
	}
	he = 0
R:
	d = he
	goto a
ck:
	Br = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Br == 0 {
		goto S
	}
	m.StepsLeft = b - 1
	Bs = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if Bs != 0 {
		goto S
	}
	hd = 0
T:
	d = hd
	goto a
cl:
	Bn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Bn == 0 {
		goto U
	}
	m.StepsLeft = b - 1
	Bo = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if Bo != 0 {
		goto U
	}
	hc = 0
V:
	d = hc
	goto a
cm:
	Bj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Bj == 0 {
		goto W
	}
	m.StepsLeft = b - 1
	Bk = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if Bk != 0 {
		goto W
	}
	hb = 0
X:
	d = hb
	goto a
cn:
	Bf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Bf == 0 {
		goto Y
	}
	m.StepsLeft = b - 1
	Bg = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if Bg != 0 {
		goto Y
	}
	ha = 0
Z:
	d = ha
	goto a
co:
	Bb = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if Bb == 0 {
		goto aa
	}
	m.StepsLeft = b - 1
	Bc = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if Bc != 0 {
		goto aa
	}
	g9 = 0
ab:
	d = g9
	goto a
cp:
	A7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if A7 == 0 {
		goto ac
	}
	m.StepsLeft = b - 1
	A8 = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if A8 != 0 {
		goto ac
	}
	g8 = 0
ad:
	d = g8
	goto a
cq:
	Aq = m.G0
	op = 16
	bu = Aq - op
	m.G0 = bu
	gP = *(*int32)(unsafe.Add(a, uint32(l1)))
	oq = gP + op
	or = *(*int32)(unsafe.Add(a, uint32(gP)+16))
	if or != 0 {
		goto cr
	}
	ov = oq
cs:
	*(*int32)(unsafe.Add(a, uint32(gP)+20)) = ov
	c6 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	bv = *(*int32)(unsafe.Add(a, uint32(l1)))
	gT = bv + 16
	ow = *(*int32)(unsafe.Add(a, uint32(bv)+16))
	if ow != 0 {
		goto ct
	}
	oN = gT
cu:
	*(*int32)(unsafe.Add(a, uint32(bv)+20)) = oN
	g2 = 1
	AP = *(*int32)(unsafe.Add(a, uint32(bv)+24))
	if 2 < uint32(AP) {
		aw = g2
		goto f
	}
	g3 = *(*int32)(unsafe.Add(a, uint32(gT)))
	AQ = int32(*(*uint16)(unsafe.Add(a, uint32(g3))))
	if AQ != 1034 {
		aw = g2
		goto f
	}
	oO = *(*int32)(unsafe.Add(a, uint32(g3)+12))
	AR = int32(*(*uint16)(unsafe.Add(a, uint32(oO))))
	if AR != 1034 {
		aw = g2
		goto f
	}
	BN = *(*float64)(unsafe.Add(a, uint32(oO)+16))
	BO = *(*float64)(unsafe.Add(a, uint32(g3)+16))
	db = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	AS = *(*int32)(unsafe.Add(a, uint32(db)+32))
	if uint32(AS) <= 31 {
		goto cv
	}
	dc = *(*int32)(unsafe.Add(a, uint32(db)+4))
	if dc == 0 {
		goto ae
	}
	g4 = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	g5 = (0-g4)&7 + g4
	g6 = g5 + 32
	AU = *(*int32)(unsafe.Add(a, uint32(dc)+8))
	if base.B2i32(uint32(AU) < uint32(g6))|base.B2i32(uint32(g6) < uint32(g4)) != 0 {
		goto ae
	}
	*(*int32)(unsafe.Add(a, uint32(dc)+4)) = g6
	if g5 != 0 {
		A = g5
		goto af
	}
ae:
	m.StepsLeft = b - 1
	AV = Fn2611(m, db, 32)
	a = m.M
	b = m.StepsLeft
	g7 = AV
cw:
	if g7 != 0 {
		A = g7
		goto af
	}
	AW = *(*int32)(unsafe.Add(a, uint32(c6)))
	AX = 1
	*(*uint8)(unsafe.Add(a, uint32(AW)+73)) = uint8(AX)
	aw = 0
f:
	m.G0 = bu + 16
	d = aw
	goto a
cx:
	m.StepsLeft = b - 1
	Ap = Fn3118(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = Ap
	goto a
cy:
	m.StepsLeft = b - 1
	Ao = Fn3118(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = Ao
	goto a
cz:
	m.StepsLeft = b - 1
	An = Fn3118(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = An
	goto a
cA:
	m.StepsLeft = b - 1
	Am = Fn3118(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = Am
	goto a
cB:
	yi = m.G0
	f = yi - 128
	m.G0 = f
	gb = *(*int32)(unsafe.Add(a, uint32(l1)))
	m9 = gb + 16
	na = *(*int32)(unsafe.Add(a, uint32(gb)+16))
	if na != 0 {
		goto cC
	}
	ne = m9
cD:
	*(*int32)(unsafe.Add(a, uint32(gb)+20)) = ne
	r = *(*int32)(unsafe.Add(a, uint32(l1)))
	Y = r + 16
	bk = *(*int32)(unsafe.Add(a, uint32(r)+16))
	cL = bk + 12
	au = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	Q = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	S = *(*int32)(unsafe.Add(a, uint32(l0)))
	nf = int32(*(*uint16)(unsafe.Add(a, uint32(bk))))
	if nf == 1034 {
		goto cE
	}
	nm = *(*int32)(unsafe.Add(a, uint32(cL)))
	if nm != 0 {
		bm = cL
		cT = bk
		cU = nf
		bn = nm
		goto r
	}
	bs = bk
	bt = Y
s:
	*(*int32)(unsafe.Add(a, uint32(r)+20)) = bs + 12
	gO = 1
	Aj = *(*int32)(unsafe.Add(a, uint32(r)+24))
	if Aj != gO {
		aM = gO
		goto h
	}
	oo = *(*int32)(unsafe.Add(a, uint32(bt)))
	Ak = *(*int32)(unsafe.Add(a, uint32(l1)))
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)+12))
	*(*int32)(unsafe.Add(a, uint32(oo)+12)) = Al
	*(*int32)(unsafe.Add(a, uint32(l1))) = oo
	aM = gO
h:
	m.G0 = f + 128
	d = aM
	goto a
cF:
	m.StepsLeft = b - 1
	yh = Fn3118(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = yh
	goto a
cG:
	m.StepsLeft = b - 1
	yg = Fn3118(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = yg
	goto a
cH:
	m.StepsLeft = b - 1
	yf = Fn3118(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = yf
	goto a
cI:
	yc = m.G0
	m1 = 16
	bj = yc - m1
	m.G0 = bj
	m2 = c + m1
	m3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if m3 != 0 {
		goto cJ
	}
	m7 = m2
cK:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = m7
	m8 = 1
cL:
	m.G0 = bj + 16
	d = m8
	goto a
cM:
	x9 = m.G0
	mT = 16
	bi = x9 - mT
	m.G0 = bi
	mU = c + mT
	mV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if mV != 0 {
		goto cN
	}
	mZ = mU
cO:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = mZ
	m0 = 1
cP:
	m.G0 = bi + 16
	d = m0
	goto a
cQ:
	x6 = m.G0
	mL = 16
	bh = x6 - mL
	m.G0 = bh
	mM = c + mL
	mN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if mN != 0 {
		goto cR
	}
	mR = mM
cS:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = mR
	mS = 1
cT:
	m.G0 = bh + 16
	d = mS
	goto a
cU:
	x3 = m.G0
	mD = 16
	bg = x3 - mD
	m.G0 = bg
	mE = c + mD
	mF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if mF != 0 {
		goto cV
	}
	mJ = mE
cW:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = mJ
	mK = 1
cX:
	m.G0 = bg + 16
	d = mK
	goto a
cY:
	x0 = m.G0
	mv = 16
	bf = x0 - mv
	m.G0 = bf
	mw = c + mv
	mx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if mx != 0 {
		goto cZ
	}
	mB = mw
c0:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = mB
	mC = 1
c1:
	m.G0 = bf + 16
	d = mC
	goto a
c2:
	xX = m.G0
	mn = 16
	be = xX - mn
	m.G0 = be
	mo = c + mn
	mp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if mp != 0 {
		goto c3
	}
	mt = mo
c4:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = mt
	mu = 1
c5:
	m.G0 = be + 16
	d = mu
	goto a
c6:
	xU = m.G0
	mf = 16
	bd = xU - mf
	m.G0 = bd
	mg = c + mf
	mh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if mh != 0 {
		goto c7
	}
	ml = mg
c8:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ml
	mm = 1
c9:
	m.G0 = bd + 16
	d = mm
	goto a
da:
	m.StepsLeft = b - 1
	xT = Fn3117(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = xT
	goto a
db:
	m.StepsLeft = b - 1
	xS = Fn3117(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = xS
	goto a
dc:
	m.StepsLeft = b - 1
	xR = Fn3117(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = xR
	goto a
dd:
	xP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if xP == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	xQ = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if xQ != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
de:
	m.StepsLeft = b - 1
	xO = Fn3113(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = xO
	goto a
df:
	fE = *(*int32)(unsafe.Add(a, uint32(l1)))
	xg = *(*int32)(unsafe.Add(a, uint32(fE)+16))
	if xg != 0 {
		goto dg
	}
	ar = fE
	as = 0
dh:
	fF = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	lV = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	xj = int32(*(*uint16)(unsafe.Add(a, uint32(as))))
	switch xj - 1034 {
	case 0:
		goto di
	case 1:
		goto dj
	case 2, 4:
		goto dk
	default:
	case 8, 13:
		fH = 0
		goto ag
	case 9, 10, 11:
		goto dl
	case 84:
		goto dm
	}
ah:
	fH = 2
ag:
	at = fH
i:
	if at == 2 {
		goto dn
	}
	cy = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	xo = *(*int32)(unsafe.Add(a, uint32(cy)+32))
	if uint32(xo) <= 15 {
		goto do
	}
	cz = *(*int32)(unsafe.Add(a, uint32(cy)+4))
	if cz == 0 {
		goto ai
	}
	fI = *(*int32)(unsafe.Add(a, uint32(cz)+4))
	fJ = (0-fI)&7 + fI
	fK = fJ + 16
	xq = *(*int32)(unsafe.Add(a, uint32(cz)+8))
	if base.B2i32(uint32(xq) < uint32(fK))|base.B2i32(uint32(fK) < uint32(fI)) != 0 {
		goto ai
	}
	*(*int32)(unsafe.Add(a, uint32(cz)+4)) = fK
	if fJ != 0 {
		D = fJ
		goto aj
	}
ai:
	m.StepsLeft = b - 1
	xr = Fn2611(m, cy, 16)
	a = m.M
	b = m.StepsLeft
	fL = xr
dp:
	if fL != 0 {
		D = fL
		goto aj
	}
dq:
	xM = *(*int32)(unsafe.Add(a, uint32(fF)))
	xN = 1
	*(*uint8)(unsafe.Add(a, uint32(xM)+73)) = uint8(xN)
	cC = 0
y:
	d = cC
	goto a
dr:
	xe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if xe == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	xf = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if xf != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
ds:
	wU = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	wV = Fn3105(m, l0, wU+16)
	a = m.M
	b = m.StepsLeft
	if wV == 0 {
		fD = bB
		goto z
	}
	lJ = 1
	lK = *(*int32)(unsafe.Add(a, uint32(l1)))
	wW = *(*int32)(unsafe.Add(a, uint32(lK)+16))
	wX = int32(*(*uint16)(unsafe.Add(a, uint32(wW))))
	lL = wX - 1034
	lM = lL & 65535
	if base.B2i32(13 < uint32(lM))|base.B2i32(int32(base.Ui32(int32(10007))>>(uint(lM)%32))&lJ == 0) != 0 {
		fD = lJ
		goto z
	}
	wY = *(*int32)(unsafe.Add(a, uint32(lL&65535<<2)+uint32(_consts[8])))
	lN = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cw = *(*int32)(unsafe.Add(a, uint32(lN)+4))
	wZ = *(*int32)(unsafe.Add(a, uint32(cw)+32))
	if uint32(wZ) <= 23 {
		goto dt
	}
	cx = *(*int32)(unsafe.Add(a, uint32(cw)+4))
	if cx == 0 {
		goto ak
	}
	fz = *(*int32)(unsafe.Add(a, uint32(cx)+4))
	fA = (0-fz)&7 + fz
	fB = fA + 24
	w1 = *(*int32)(unsafe.Add(a, uint32(cx)+8))
	if base.B2i32(uint32(w1) < uint32(fB))|base.B2i32(uint32(fB) < uint32(fz)) != 0 {
		goto ak
	}
	*(*int32)(unsafe.Add(a, uint32(cx)+4)) = fB
	if fA != 0 {
		w = fA
		goto al
	}
ak:
	m.StepsLeft = b - 1
	w2 = Fn2611(m, cw, 24)
	a = m.M
	b = m.StepsLeft
	fC = w2
du:
	if fC != 0 {
		w = fC
		goto al
	}
	w3 = *(*int32)(unsafe.Add(a, uint32(lN)))
	w4 = 1
	*(*uint8)(unsafe.Add(a, uint32(w3)+73)) = uint8(w4)
	lS = 0
dv:
	d = lS
	goto a
dw:
	wS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if wS == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	wT = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if wT != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
dx:
	wO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if wO == 0 {
		goto am
	}
	m.StepsLeft = b - 1
	wP = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if wP != 0 {
		goto am
	}
	fy = 0
an:
	d = fy
	goto a
dy:
	wK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if wK == 0 {
		goto ao
	}
	m.StepsLeft = b - 1
	wL = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if wL != 0 {
		goto ao
	}
	fx = 0
ap:
	d = fx
	goto a
dz:
	wG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if wG == 0 {
		goto aq
	}
	m.StepsLeft = b - 1
	wH = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if wH != 0 {
		goto aq
	}
	fw = 0
ar:
	d = fw
	goto a
dA:
	wB = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if wB == 1063 {
		goto as
	}
	lG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	wC = int32(*(*uint8)(unsafe.Add(a, uint32(lG)+2)))
	if wC&1 == 0 {
		goto as
	}
	wD = int32(*(*uint16)(unsafe.Add(a, uint32(lG))))
	if wD != 1047 {
		goto dB
	}
as:
	lH = 0
	m.StepsLeft = b - 1
	wE = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if wE == lH {
		lI = lH
		goto dC
	}
dB:
	m.StepsLeft = b - 1
	wF = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	lI = wF
dC:
	d = lI
	goto a
dD:
	wz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if wz == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	wA = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if wA != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
dE:
	wt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if wt == 0 {
		goto at
	}
	m.StepsLeft = b - 1
	wu = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if wu != 0 {
		goto at
	}
	cv = 0
A:
	d = cv
	goto a
dF:
	wp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if wp == 0 {
		goto au
	}
	m.StepsLeft = b - 1
	wq = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if wq != 0 {
		goto au
	}
	fv = 0
av:
	d = fv
	goto a
dG:
	wm = m.G0
	ly = 16
	bc = wm - ly
	m.G0 = bc
	lz = c + ly
	lA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if lA != 0 {
		goto dH
	}
	lE = lz
dI:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = lE
	lF = 1
dJ:
	m.G0 = bc + 16
	d = lF
	goto a
dK:
	wi = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if wi == 0 {
		goto aw
	}
	m.StepsLeft = b - 1
	wj = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if wj != 0 {
		goto aw
	}
	fr = 0
ax:
	d = fr
	goto a
dL:
	wg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if wg == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	wh = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if wh != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
dM:
	wc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if wc == 0 {
		goto ay
	}
	m.StepsLeft = b - 1
	wd = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if wd != 0 {
		goto ay
	}
	fq = 0
az:
	d = fq
	goto a
dN:
	m.StepsLeft = b - 1
	wb = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	d = wb
	goto a
dO:
	v7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v7 == 0 {
		goto aA
	}
	m.StepsLeft = b - 1
	v8 = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if v8 != 0 {
		goto aA
	}
	fp = 0
aB:
	d = fp
	goto a
dP:
	v1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if v1 == 0 {
		goto aC
	}
	m.StepsLeft = b - 1
	v2 = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if v2 != 0 {
		goto aC
	}
	ct = 0
B:
	d = ct
	goto a
dQ:
	vZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if vZ == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	v0 = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if v0 != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
dR:
	vX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if vX == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	vY = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if vY != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
dS:
	vU = m.G0
	lq = 16
	bb = vU - lq
	m.G0 = bb
	lr = c + lq
	ls = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ls != 0 {
		goto dT
	}
	lw = lr
dU:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = lw
	lx = 1
dV:
	m.G0 = bb + 16
	d = lx
	goto a
dW:
	vO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if vO == 0 {
		goto aD
	}
	m.StepsLeft = b - 1
	vP = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if vP != 0 {
		goto aD
	}
	cr = 0
C:
	d = cr
	goto a
dX:
	vI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if vI == 0 {
		goto aE
	}
	m.StepsLeft = b - 1
	vJ = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if vJ != 0 {
		goto aE
	}
	cq = 0
D:
	d = cq
	goto a
dY:
	vG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if vG == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	vH = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if vH != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
dZ:
	vC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if vC == 0 {
		goto aF
	}
	m.StepsLeft = b - 1
	vD = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if vD != 0 {
		goto aF
	}
	fl = 0
aG:
	d = fl
	goto a
d0:
	vz = m.G0
	li = 16
	ba = vz - li
	m.G0 = ba
	lj = c + li
	lk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if lk != 0 {
		goto d1
	}
	lo = lj
d2:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = lo
	lp = 1
d3:
	m.G0 = ba + 16
	d = lp
	goto a
d4:
	vv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if vv == 0 {
		goto aH
	}
	m.StepsLeft = b - 1
	vw = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if vw != 0 {
		goto aH
	}
	fh = 0
aI:
	d = fh
	goto a
d5:
	vt = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if vt == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	vu = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if vu != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
d6:
	vp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if vp == 0 {
		goto aJ
	}
	m.StepsLeft = b - 1
	vq = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if vq != 0 {
		goto aJ
	}
	fg = 0
aK:
	d = fg
	goto a
d7:
	vm = m.G0
	la = 16
	a9 = vm - la
	m.G0 = a9
	lb = c + la
	lc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if lc != 0 {
		goto d8
	}
	lg = lb
d9:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = lg
	lh = 1
ea:
	m.G0 = a9 + 16
	d = lh
	goto a
eb:
	vk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if vk == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	vl = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if vl != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
ec:
	vg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if vg == 0 {
		goto aL
	}
	m.StepsLeft = b - 1
	vh = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if vh != 0 {
		goto aL
	}
	fc = 0
aM:
	d = fc
	goto a
ed:
	vd = m.G0
	k2 = 16
	a8 = vd - k2
	m.G0 = a8
	k3 = c + k2
	k4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if k4 != 0 {
		goto ee
	}
	k8 = k3
ef:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k8
	k9 = 1
eg:
	m.G0 = a8 + 16
	d = k9
	goto a
eh:
	u9 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u9 == 0 {
		goto aN
	}
	m.StepsLeft = b - 1
	va = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if va != 0 {
		goto aN
	}
	e8 = 0
aO:
	d = e8
	goto a
ei:
	u6 = m.G0
	kU = 16
	a7 = u6 - kU
	m.G0 = a7
	kV = c + kU
	kW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if kW != 0 {
		goto ej
	}
	k0 = kV
ek:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = k0
	k1 = 1
el:
	m.G0 = a7 + 16
	d = k1
	goto a
em:
	m.StepsLeft = b - 1
	u5 = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	d = u5
	goto a
en:
	u3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u3 == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	u4 = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if u4 != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
eo:
	u1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if u1 == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	u2 = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if u2 != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
ep:
	uZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uZ == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	u0 = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if u0 != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
eq:
	uX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uX == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	uY = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if uY != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
er:
	uT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uT == 0 {
		goto aP
	}
	m.StepsLeft = b - 1
	uU = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if uU != 0 {
		goto aP
	}
	e4 = 0
aQ:
	d = e4
	goto a
es:
	uN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if uN == 0 {
		goto aR
	}
	m.StepsLeft = b - 1
	uO = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if uO != 0 {
		goto aR
	}
	cl = 0
E:
	d = cl
	goto a
et:
	kL = 0
	uu = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	uv = Fn3105(m, l0, uu+16)
	a = m.M
	b = m.StepsLeft
	if uv == kL {
		e3 = kL
		goto F
	}
	kM = 1
	kN = *(*int32)(unsafe.Add(a, uint32(l1)))
	uw = *(*int32)(unsafe.Add(a, uint32(kN)+16))
	ux = int32(*(*uint16)(unsafe.Add(a, uint32(uw))))
	kO = ux - 1034
	if base.B2i32(13 < uint32(kO))|base.B2i32(kM<<(uint(kO)%32)&12055 == 0) != 0 {
		e3 = kM
		goto F
	}
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	cj = *(*int32)(unsafe.Add(a, uint32(kP)+4))
	uy = *(*int32)(unsafe.Add(a, uint32(cj)+32))
	if uint32(uy) <= 15 {
		goto eu
	}
	ck = *(*int32)(unsafe.Add(a, uint32(cj)+4))
	if ck == 0 {
		goto aS
	}
	eZ = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	e0 = (0-eZ)&7 + eZ
	e1 = e0 + 16
	uA = *(*int32)(unsafe.Add(a, uint32(ck)+8))
	if base.B2i32(uint32(uA) < uint32(e1))|base.B2i32(uint32(e1) < uint32(eZ)) != 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = e1
	if e0 != 0 {
		O = e0
		goto aT
	}
aS:
	m.StepsLeft = b - 1
	uB = Fn2611(m, cj, 16)
	a = m.M
	b = m.StepsLeft
	e2 = uB
ev:
	if e2 != 0 {
		O = e2
		goto aT
	}
	uC = *(*int32)(unsafe.Add(a, uint32(kP)))
	uD = 1
	*(*uint8)(unsafe.Add(a, uint32(uC)+73)) = uint8(uD)
	kT = 0
ew:
	d = kT
	goto a
ex:
	us = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if us == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	ut = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if ut != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
ey:
	kF = 0
	uf = *(*int32)(unsafe.Add(a, uint32(l1)))
	m.StepsLeft = b - 1
	ug = Fn3105(m, l0, uf+16)
	a = m.M
	b = m.StepsLeft
	if ug == kF {
		ci = kF
		goto G
	}
	kG = *(*int32)(unsafe.Add(a, uint32(l1)))
	kH = *(*int32)(unsafe.Add(a, uint32(kG)+16))
	uh = int32(*(*uint16)(unsafe.Add(a, uint32(kH))))
	if uh != 1014 {
		ci = 1
		goto G
	}
	kI = 0
	ui = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	uj = *(*int32)(unsafe.Add(a, uint32(kG)+4))
	m.StepsLeft = b - 1
	aK = Fn2751(m, ui, uj, kH)
	a = m.M
	b = m.StepsLeft
	if aK == kI {
		ci = kI
		goto G
	}
	kJ = 1
	uk = int32(*(*uint8)(unsafe.Add(a, uint32(aK)+2)))
	ul = *(*int32)(unsafe.Add(a, uint32(l1)))
	um = int32(*(*uint8)(unsafe.Add(a, uint32(ul)+2)))
	kK = uk&-2 | um&kJ
	*(*uint8)(unsafe.Add(a, uint32(aK)+2)) = uint8(kK)
	un = *(*int32)(unsafe.Add(a, uint32(l1)))
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(un)+2)))
	up = uo&2 | kK&253
	*(*uint8)(unsafe.Add(a, uint32(aK)+2)) = uint8(up)
	uq = *(*int32)(unsafe.Add(a, uint32(l1)))
	ur = *(*int32)(unsafe.Add(a, uint32(uq)+12))
	*(*int32)(unsafe.Add(a, uint32(aK)+12)) = ur
	*(*int32)(unsafe.Add(a, uint32(l1))) = aK
	ci = kJ
G:
	d = ci
	goto a
ez:
	ud = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ud == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	ue = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if ue != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
eA:
	ub = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ub == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	uc = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if uc != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
eB:
	t6 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if t6 == 1063 {
		goto aU
	}
	kC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(kC)+2)))
	if t7&1 == 0 {
		goto aU
	}
	t8 = int32(*(*uint16)(unsafe.Add(a, uint32(kC))))
	if t8 != 1047 {
		goto eC
	}
aU:
	kD = 0
	m.StepsLeft = b - 1
	t9 = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if t9 == kD {
		kE = kD
		goto eD
	}
eC:
	m.StepsLeft = b - 1
	ua = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	kE = ua
eD:
	d = kE
	goto a
eE:
	t4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t4 == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	t5 = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if t5 != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
eF:
	t0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if t0 == 0 {
		goto aV
	}
	m.StepsLeft = b - 1
	t1 = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if t1 != 0 {
		goto aV
	}
	eY = 0
aW:
	d = eY
	goto a
eG:
	tX = m.G0
	ku = 16
	a6 = tX - ku
	m.G0 = a6
	kv = c + ku
	kw = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if kw != 0 {
		goto eH
	}
	kA = kv
eI:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kA
	kB = 1
eJ:
	m.G0 = a6 + 16
	d = kB
	goto a
eK:
	tU = m.G0
	km = 16
	a5 = tU - km
	m.G0 = a5
	kn = c + km
	ko = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if ko != 0 {
		goto eL
	}
	ks = kn
eM:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = ks
	kt = 1
eN:
	m.G0 = a5 + 16
	d = kt
	goto a
eO:
	cc = *(*int32)(unsafe.Add(a, uint32(l1)))
	tu = *(*int32)(unsafe.Add(a, uint32(cc)+16))
	if tu == 0 {
		goto aX
	}
	m.StepsLeft = b - 1
	tv = Fn3105(m, l0, cc+16)
	a = m.M
	b = m.StepsLeft
	if tv != 0 {
		goto aX
	}
	cf = 0
H:
	d = cf
	goto a
eP:
	b9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	s7 = *(*int32)(unsafe.Add(a, uint32(b9)+16))
	if s7 == 0 {
		goto aY
	}
	m.StepsLeft = b - 1
	s8 = Fn3105(m, l0, b9+16)
	a = m.M
	b = m.StepsLeft
	if s8 != 0 {
		goto aY
	}
	a4 = 0
t:
	d = a4
	goto a
eQ:
	b6 = *(*int32)(unsafe.Add(a, uint32(l1)))
	aH = b6 + 16
	sL = *(*int32)(unsafe.Add(a, uint32(b6)+16))
	if sL == 0 {
		goto aZ
	}
	m.StepsLeft = b - 1
	sM = Fn3105(m, l0, aH)
	a = m.M
	b = m.StepsLeft
	if sM != 0 {
		goto aZ
	}
	a3 = 0
u:
	d = a3
	goto a
eR:
	sH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if sH == 0 {
		goto a0
	}
	m.StepsLeft = b - 1
	sI = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if sI != 0 {
		goto a0
	}
	ez = 0
a1:
	d = ez
	goto a
eS:
	rZ = m.G0
	g = rZ - 32
	m.G0 = g
	bY = *(*int32)(unsafe.Add(a, uint32(l0)))
	bZ = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	W = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	ai = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	*(*int32)(unsafe.Add(a, uint32(g)+12)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+8)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+4)) = bZ
	*(*int32)(unsafe.Add(a, uint32(g))) = bY
	R = l1
eT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bY
	ji = 16
	aj = a0 + ji
	m.StepsLeft = b - 1
	r0 = Fn3105(m, g+ji, aj)
	a = m.M
	b = m.StepsLeft
	if r0 == 0 {
		goto v
	}
	aF = *(*int32)(unsafe.Add(a, uint32(aj)))
	r1 = int32(*(*uint16)(unsafe.Add(a, uint32(aF))))
	switch r1 - 1034 {
	case 0:
		goto eU
	case 1:
		goto eV
	case 2, 4:
		goto eW
	default:
	case 8, 13:
		ek = 0
		goto a2
	case 9, 10, 11:
		goto eX
	case 84:
		goto eY
	}
a3:
	ek = 2
a2:
	ak = ek
j:
	if ak != 2 {
		goto eZ
	}
e0:
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bY
	ep = a0 + 20
	m.StepsLeft = b - 1
	sh = Fn3105(m, g+16, ep)
	a = m.M
	b = m.StepsLeft
	if sh == 0 {
		goto v
	}
	b2 = a0 + 24
	jt = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	if jt == 0 {
		goto e1
	}
	si = int32(*(*uint16)(unsafe.Add(a, uint32(jt))))
	if si == 1049 {
		al = b2
		goto a4
	}
	*(*int32)(unsafe.Add(a, uint32(g)+28)) = ai
	*(*int32)(unsafe.Add(a, uint32(g)+24)) = W
	*(*int32)(unsafe.Add(a, uint32(g)+20)) = bZ
	*(*int32)(unsafe.Add(a, uint32(g)+16)) = bY
	eq = 0
	m.StepsLeft = b - 1
	sj = Fn3105(m, g+16, b2)
	a = m.M
	b = m.StepsLeft
	if sj == eq {
		ey = eq
		goto a5
	}
	al = eq
a4:
	a1 = *(*int32)(unsafe.Add(a, uint32(aj)))
	sk = int32(*(*uint16)(unsafe.Add(a, uint32(a1))))
	switch sk - 1034 {
	case 0:
		goto e2
	case 1:
		goto e3
	case 2, 4:
		goto e4
	default:
	case 8, 13:
		es = 0
		goto a6
	case 9, 10, 11:
		goto e5
	case 84:
		goto e6
	}
a7:
	es = 2
a6:
	aG = es
k:
	switch aG {
	case 0:
		jB = b2
		jC = ep
		goto e7
	default:
	case 2:
		a2 = al
		goto I
	}
	jB = ep
	jC = b2
e7:
	b3 = *(*int32)(unsafe.Add(a, uint32(jC)))
	jD = *(*int32)(unsafe.Add(a, uint32(jB)))
	if jD != 0 {
		goto e8
	}
e9:
	if b3 == 0 {
		goto fa
	}
	if al != 0 {
		goto fb
	}
	jH = 0
fc:
	sD = *(*int32)(unsafe.Add(a, uint32(R)))
	sE = *(*int32)(unsafe.Add(a, uint32(sD)+12))
	*(*int32)(unsafe.Add(a, uint32(b3)+12)) = sE
	*(*int32)(unsafe.Add(a, uint32(R))) = b3
	a2 = jH
I:
	if a2 != 0 {
		R = a2
		goto eT
	}
	ey = 1
a5:
	m.G0 = g + 32
	d = ey
	goto a
fd:
	m.StepsLeft = b - 1
	rY = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	d = rY
	goto a
fe:
	rW = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if rW == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	rX = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if rX != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
ff:
	rU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if rU == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	rV = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if rV != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
fg:
	rR = m.G0
	ja = 16
	aZ = rR - ja
	m.G0 = aZ
	jb = c + ja
	jc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if jc != 0 {
		goto fh
	}
	jg = jb
fi:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = jg
	jh = 1
fj:
	m.G0 = aZ + 16
	d = jh
	goto a
fk:
	rM = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if rM == 1063 {
		goto a8
	}
	i7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rN = int32(*(*uint8)(unsafe.Add(a, uint32(i7)+2)))
	if rN&1 == 0 {
		goto a8
	}
	rO = int32(*(*uint16)(unsafe.Add(a, uint32(i7))))
	if rO != 1047 {
		goto fl
	}
a8:
	i8 = 0
	m.StepsLeft = b - 1
	rP = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if rP == i8 {
		i9 = i8
		goto fm
	}
fl:
	m.StepsLeft = b - 1
	rQ = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	i9 = rQ
fm:
	d = i9
	goto a
fn:
	rJ = m.G0
	iZ = 16
	aY = rJ - iZ
	m.G0 = aY
	i0 = c + iZ
	i1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if i1 != 0 {
		goto fo
	}
	i5 = i0
fp:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = i5
	i6 = 1
fq:
	m.G0 = aY + 16
	d = i6
	goto a
fr:
	rH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if rH == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	rI = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if rI != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
fs:
	rE = m.G0
	iR = 16
	aX = rE - iR
	m.G0 = aX
	iS = c + iR
	iT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if iT != 0 {
		goto ft
	}
	iX = iS
fu:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iX
	iY = 1
fv:
	m.G0 = aX + 16
	d = iY
	goto a
fw:
	rz = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if rz == 1063 {
		goto a9
	}
	iO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rA = int32(*(*uint8)(unsafe.Add(a, uint32(iO)+2)))
	if rA&1 == 0 {
		goto a9
	}
	rB = int32(*(*uint16)(unsafe.Add(a, uint32(iO))))
	if rB != 1047 {
		goto fx
	}
a9:
	iP = 0
	m.StepsLeft = b - 1
	rC = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if rC == iP {
		iQ = iP
		goto fy
	}
fx:
	m.StepsLeft = b - 1
	rD = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	iQ = rD
fy:
	d = iQ
	goto a
fz:
	rr = m.G0
	iB = 16
	aV = rr - iB
	m.G0 = aV
	d5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	iC = d5 + iB
	iD = *(*int32)(unsafe.Add(a, uint32(d5)+16))
	if iD != 0 {
		goto fA
	}
	iH = iC
fB:
	*(*int32)(unsafe.Add(a, uint32(d5)+20)) = iH
	ah = 1
	d9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	iI = *(*int32)(unsafe.Add(a, uint32(d9)+28))
	if iI&2 == 0 {
		V = ah
		goto e
	}
	iJ = *(*int32)(unsafe.Add(a, uint32(d9)+16))
	if iJ != 0 {
		goto fC
	}
fD:
	*(*int32)(unsafe.Add(a, uint32(d9)+28)) = iI & -3
	V = ah
e:
	m.G0 = aV + 16
	d = V
	goto a
fE:
	rp = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if rp == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	rq = Fn3105(m, l0, c+24)
	a = m.M
	b = m.StepsLeft
	if rq != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
fF:
	rm = m.G0
	it = 16
	aU = rm - it
	m.G0 = aU
	iu = c + it
	iv = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if iv != 0 {
		goto fG
	}
	iz = iu
fH:
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = iz
	iA = 1
fI:
	m.G0 = aU + 16
	d = iA
	goto a
fJ:
	rg = m.G0
	ih = 16
	aT = rg - ih
	m.G0 = aT
	dY = *(*int32)(unsafe.Add(a, uint32(l1)))
	ii = dY + ih
	ij = *(*int32)(unsafe.Add(a, uint32(dY)+16))
	if ij != 0 {
		goto fK
	}
	in = ii
fL:
	*(*int32)(unsafe.Add(a, uint32(dY)+20)) = in
	aE = 1
	bR = *(*int32)(unsafe.Add(a, uint32(l1)))
	io = *(*int32)(unsafe.Add(a, uint32(bR)+28))
	if io&2 == 0 {
		ag = aE
		goto g
	}
	rj = *(*int32)(unsafe.Add(a, uint32(bR)+24))
	if rj == 0 {
		ag = aE
		goto g
	}
	ip = *(*int32)(unsafe.Add(a, uint32(bR)+16))
	if ip != 0 {
		goto fM
	}
fN:
	*(*int32)(unsafe.Add(a, uint32(bR)+28)) = io & -3
	ag = aE
g:
	m.G0 = aT + 16
	d = ag
	goto a
fO:
	rb = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	if rb == 1063 {
		goto ba
	}
	id = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rc = int32(*(*uint8)(unsafe.Add(a, uint32(id)+2)))
	if rc&1 == 0 {
		goto ba
	}
	rd = int32(*(*uint16)(unsafe.Add(a, uint32(id))))
	if rd != 1047 {
		goto fP
	}
ba:
	ie = 0
	m.StepsLeft = b - 1
	re = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if re == ie {
		ig = ie
		goto fQ
	}
fP:
	m.StepsLeft = b - 1
	rf = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	ig = rf
fQ:
	d = ig
	goto a
fR:
	q7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if q7 == 0 {
		goto bb
	}
	m.StepsLeft = b - 1
	q8 = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if q8 != 0 {
		goto bb
	}
	dX = 0
bc:
	d = dX
	goto a
fS:
	q5 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if q5 == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	q6 = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if q6 != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
fT:
	q1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if q1 == 0 {
		goto bd
	}
	m.StepsLeft = b - 1
	q2 = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if q2 != 0 {
		goto bd
	}
	dW = 0
be:
	d = dW
	goto a
fU:
	p5 = m.G0
	bH = p5 - 16
	m.G0 = bH
	bI = *(*int32)(unsafe.Add(a, uint32(l1)))
	p6 = *(*int32)(unsafe.Add(a, uint32(bI)+16))
	if p6 == 0 {
		goto bf
	}
	m.StepsLeft = b - 1
	p7 = Fn3105(m, l0, bI+16)
	a = m.M
	b = m.StepsLeft
	if p7 != 0 {
		goto bf
	}
	B = bB
b:
	m.G0 = bH + 16
	d = B
	goto a
fV:
	p1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if p1 == 0 {
		goto bg
	}
	m.StepsLeft = b - 1
	p2 = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if p2 != 0 {
		goto bg
	}
	dB = 0
bh:
	d = dB
	goto a
fW:
	pZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if pZ == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	p0 = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if p0 != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
fX:
	pX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if pX == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	pY = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if pY != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
fY:
	pV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if pV == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	pW = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if pW != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
fZ:
	pT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if pT == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	pU = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if pU != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
f0:
	m.StepsLeft = b - 1
	pS = Fn3113(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = pS
	goto a
f1:
	m.StepsLeft = b - 1
	pR = Fn3113(m, l0, l1)
	a = m.M
	b = m.StepsLeft
	d = pR
	goto a
f2:
	pN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if pN == 0 {
		goto bi
	}
	m.StepsLeft = b - 1
	pO = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if pO != 0 {
		goto bi
	}
	dA = 0
bj:
	d = dA
	goto a
f3:
	pc = m.G0
	l = pc - 16
	m.G0 = l
	aO = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	aa = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	dn = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	do = *(*int32)(unsafe.Add(a, uint32(l0)))
	ab = l1
f4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bD = *(*int32)(unsafe.Add(a, uint32(ab)))
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(l))) = do
	ac = bD + 16
	m.StepsLeft = b - 1
	pd = Fn3105(m, l, ac)
	a = m.M
	b = m.StepsLeft
	if pd == 0 {
		goto f5
	}
	aA = *(*int32)(unsafe.Add(a, uint32(ac)))
	pe = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	switch pe - 1034 {
	case 0:
		goto f6
	case 1:
		goto f7
	case 2, 4:
		goto f8
	default:
	case 8, 13:
		dq = 0
		goto bk
	case 9, 10, 11:
		goto f9
	case 84:
		goto ga
	}
bl:
	dq = 2
bk:
	ad = dq
l:
	if ad != 2 {
		goto gb
	}
gc:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(l))) = do
	hF = bD + 20
	m.StepsLeft = b - 1
	pw = Fn3105(m, l, hF)
	a = m.M
	b = m.StepsLeft
	if pw == 0 {
		goto gd
	}
	dv = bD + 24
	px = *(*int32)(unsafe.Add(a, uint32(bD)+24))
	py = int32(*(*uint16)(unsafe.Add(a, uint32(px))))
	if py != 1004 {
		goto ge
	}
	bG = dv
gf:
	aP = *(*int32)(unsafe.Add(a, uint32(ac)))
	pA = int32(*(*uint16)(unsafe.Add(a, uint32(aP))))
	switch pA - 1034 {
	case 0:
		goto gg
	case 1:
		goto gh
	case 2, 4:
		goto gi
	default:
	case 8, 13:
		dy = 0
		goto bm
	case 9, 10, 11:
		goto gj
	case 84:
		goto gk
	}
bn:
	dy = 2
bm:
	ae = dy
m:
	if ae == 2 {
		goto gl
	}
	if ae != 0 {
		goto gm
	}
	hN = hF
gn:
	af = *(*int32)(unsafe.Add(a, uint32(hN)))
	hO = 0
	if bG != 0 {
		goto gp
	}
	hQ = hO
gq:
	if af == 0 {
		aB = hO
		goto n
	}
	pF = int32(*(*uint8)(unsafe.Add(a, uint32(af)+2)))
	pG = *(*int32)(unsafe.Add(a, uint32(ab)))
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(pG)+2)))
	hR = pF&-2 | pH&1
	*(*uint8)(unsafe.Add(a, uint32(af)+2)) = uint8(hR)
	pI = *(*int32)(unsafe.Add(a, uint32(ab)))
	pJ = int32(*(*uint8)(unsafe.Add(a, uint32(pI)+2)))
	pK = pJ&2 | hR&253
	*(*uint8)(unsafe.Add(a, uint32(af)+2)) = uint8(pK)
	pL = *(*int32)(unsafe.Add(a, uint32(ab)))
	pM = *(*int32)(unsafe.Add(a, uint32(pL)+12))
	*(*int32)(unsafe.Add(a, uint32(af)+12)) = pM
	*(*int32)(unsafe.Add(a, uint32(ab))) = af
	dz = hQ
gr:
	if dz != 0 {
		ab = dz
		goto f4
	}
	aB = 1
n:
	m.G0 = l + 16
	d = aB
	goto a
gs:
	pa = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if pa == 0 {
		d = e
		goto a
	}
	m.StepsLeft = b - 1
	pb = Fn3105(m, l0, c+16)
	a = m.M
	b = m.StepsLeft
	if pb != 0 {
		d = e
		goto a
	}
	d = 0
	goto a
N:
	e = 1
	c = *(*int32)(unsafe.Add(a, uint32(l1)))
	o8 = int32(*(*uint16)(unsafe.Add(a, uint32(c))))
	switch o8 - 1001 {
	case 0, 12, 23, 29, 30, 31, 33, 34, 35, 37, 40, 41, 42, 43, 44, 54, 55, 71, 72, 91, 107:
		d = e
		goto a
	case 1:
		goto gs
	case 2:
		goto cd
	case 3:
		goto f3
	case 4, 5:
		goto f2
	case 6:
		goto f1
	case 7:
		goto f0
	case 8:
		goto fZ
	case 9:
		goto fY
	case 10:
		goto fX
	case 11:
		goto fW
	case 13, 14:
		goto fV
	case 15:
		goto fU
	case 16, 17:
		goto fT
	case 18:
		goto fS
	case 19, 20:
		goto fR
	case 21:
		goto fO
	case 22:
		goto fJ
	case 24:
		goto fF
	case 25:
		goto fE
	case 26:
		goto fz
	case 27:
		goto fw
	case 28:
		goto fs
	case 32:
		goto fr
	case 36:
		goto fn
	case 38:
		goto fk
	case 39:
		goto fg
	case 45:
		goto ff
	case 46:
		goto fe
	case 47:
		goto fd
	case 48:
		goto eS
	case 49, 50:
		goto eR
	case 51:
		goto eQ
	case 52:
		goto eP
	case 53:
		goto eO
	case 56, 57:
		goto eK
	case 58, 59:
		goto eG
	case 60:
		goto eF
	case 61:
		goto eE
	case 62:
		goto eB
	case 63:
		goto eA
	case 64:
		goto ez
	case 65:
		goto ey
	case 66:
		goto ex
	case 67:
		goto et
	case 68:
		goto es
	case 69:
		goto er
	case 70:
		goto eq
	case 73:
		goto ep
	case 74:
		goto eo
	case 75:
		goto en
	case 76:
		goto em
	case 77:
		goto ei
	case 78:
		goto eh
	case 79:
		goto ed
	case 80:
		goto ec
	case 81:
		goto eb
	case 82:
		goto d7
	case 83, 84:
		goto d6
	case 85:
		goto d5
	case 86, 87:
		goto d4
	case 88:
		goto d0
	case 89:
		goto dZ
	case 90:
		goto dY
	case 92:
		goto dX
	case 93, 94:
		goto dW
	case 95:
		goto dS
	case 96:
		goto dR
	case 97:
		goto dQ
	case 98:
		goto dP
	case 99:
		goto dO
	case 100:
		goto dN
	case 101:
		goto dM
	case 102:
		goto dL
	case 103:
		goto dK
	case 104:
		goto dG
	case 105:
		goto dF
	case 106:
		goto dE
	case 108:
		goto dD
	case 109:
		goto dA
	case 110:
		goto dz
	case 111, 112:
		goto dy
	case 113, 114:
		goto dx
	case 115:
		goto dw
	case 116:
		goto ds
	case 117:
		goto dr
	case 118:
		goto df
	case 119:
		goto de
	case 120:
		goto dd
	case 121:
		goto dc
	case 122:
		goto db
	case 123:
		goto da
	case 124, 125:
		goto c6
	case 126, 127:
		goto c2
	case 128, 129:
		goto cY
	case 130, 131:
		goto cU
	case 132, 133:
		goto cQ
	case 134, 135:
		goto cM
	case 136, 137:
		goto cI
	case 138:
		goto cH
	case 139:
		goto cG
	case 140:
		goto cF
	case 141:
		goto cB
	case 142:
		goto cA
	case 143:
		goto cz
	case 144:
		goto cy
	case 145:
		goto cx
	case 146:
		goto cq
	case 147, 148:
		goto cp
	case 149, 150:
		goto co
	case 151, 152:
		goto cn
	case 153, 154:
		goto cm
	case 155, 156:
		goto cl
	case 157, 158:
		goto ck
	case 159, 160:
		goto cj
	case 161, 162:
		goto ci
	default:
		goto ch
	}
L:
	if uint32(dj) <= uint32(hu) {
		dm = ht
		goto M
	}
	goto N
ca:
	o4 = *(*int32)(unsafe.Add(a, uint32(aN)+92))
	ht = aN
	hu = o4
	goto L
f5:
	aB = 0
	goto n
gt:
	m.StepsLeft = b - 1
	Fn10874(m, dp, hv)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ga:
	hx = aA
gu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hy = *(*int32)(unsafe.Add(a, uint32(hx)+16))
	hz = int32(*(*uint16)(unsafe.Add(a, uint32(hy))))
	if hz == 1118 {
		hx = hy
		goto gu
	}
	hA = hz - 1034
	if 13 < uint32(hA) {
		goto bl
	}
	hB = 1
	if hB<<(uint(hA)%32)&12055 != 0 {
		dq = hB
		goto bk
	}
	goto bl
f9:
	ad = 1
	goto l
f8:
	ph = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	ad = base.B2i32(ph == 536871024)
	goto l
f7:
	dp = *(*int32)(unsafe.Add(a, uint32(aA)+16))
	hv = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if uint32(hv) <= uint32(dp) {
		goto gt
	}
	pf = *(*int32)(unsafe.Add(a, uint32(aa)))
	hw = pf + dp<<4
	pg = int32(*(*uint8)(unsafe.Add(a, uint32(hw)+8)))
	BQ = *(*int64)(unsafe.Add(a, uint32(hw)))
	ad = pg & base.B2i32(BQ == 0)
	goto l
f6:
	hk = *(*float64)(unsafe.Add(a, uint32(aA)+16))
	if base.F64_eq(hk, float64(0)) == 0 {
		ad = base.F64_ne(hk, hk)
		goto l
	}
	ad = 1
	goto l
gb:
	bE = *(*int32)(unsafe.Add(a, uint32(aO)+4))
	pi = *(*int32)(unsafe.Add(a, uint32(bE)+32))
	if uint32(pi) <= 15 {
		goto gv
	}
	bF = *(*int32)(unsafe.Add(a, uint32(bE)+4))
	if bF == 0 {
		goto bo
	}
	dr = *(*int32)(unsafe.Add(a, uint32(bF)+4))
	ds = (0-dr)&7 + dr
	dt = ds + 16
	pk = *(*int32)(unsafe.Add(a, uint32(bF)+8))
	if base.B2i32(uint32(pk) < uint32(dt))|base.B2i32(uint32(dt) < uint32(dr)) != 0 {
		goto bo
	}
	*(*int32)(unsafe.Add(a, uint32(bF)+4)) = dt
	if ds != 0 {
		I = ds
		goto bp
	}
bo:
	m.StepsLeft = b - 1
	pl = Fn2611(m, bE, 16)
	a = m.M
	b = m.StepsLeft
	du = pl
gw:
	if du != 0 {
		I = du
		goto bp
	}
	pm = *(*int32)(unsafe.Add(a, uint32(aO)))
	pn = 1
	*(*uint8)(unsafe.Add(a, uint32(pm)+73)) = uint8(pn)
	aB = 0
	goto n
bp:
	if ad != 0 {
		goto gx
	}
	hC = 1042
gy:
	*(*uint16)(unsafe.Add(a, uint32(I))) = uint16(hC)
	po = int32(*(*uint8)(unsafe.Add(a, uint32(I)+2)))
	hD = po & -8
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(hD)
	BR = *(*int64)(unsafe.Add(a, uint32(aA)+4))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(I)+4)) = BR
	pp = *(*int32)(unsafe.Add(a, uint32(ac)))
	pq = int32(*(*uint8)(unsafe.Add(a, uint32(pp)+2)))
	hE = pq&1 | hD
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(hE)
	pr = *(*int32)(unsafe.Add(a, uint32(ac)))
	ps = int32(*(*uint8)(unsafe.Add(a, uint32(pr)+2)))
	pt = ps&2 | hE
	*(*uint8)(unsafe.Add(a, uint32(I)+2)) = uint8(pt)
	pu = *(*int32)(unsafe.Add(a, uint32(ac)))
	pv = *(*int32)(unsafe.Add(a, uint32(pu)+12))
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = pv
	*(*int32)(unsafe.Add(a, uint32(ac))) = I
	goto gc
gv:
	m.StepsLeft = b - 1
	pj = Fn2612(m, bE, 16)
	a = m.M
	b = m.StepsLeft
	du = pj
	goto gw
gx:
	hC = 1043
	goto gy
gd:
	aB = 0
	goto n
ge:
	*(*int32)(unsafe.Add(a, uint32(l)+12)) = aO
	*(*int32)(unsafe.Add(a, uint32(l)+8)) = aa
	*(*int32)(unsafe.Add(a, uint32(l)+4)) = dn
	*(*int32)(unsafe.Add(a, uint32(l))) = do
	dw = 0
	m.StepsLeft = b - 1
	pz = Fn3105(m, l, dv)
	a = m.M
	b = m.StepsLeft
	if pz == dw {
		aB = dw
		goto n
	}
	bG = dw
	goto gf
gz:
	m.StepsLeft = b - 1
	Fn10874(m, dx, hG)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gk:
	hI = aP
gA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hJ = *(*int32)(unsafe.Add(a, uint32(hI)+16))
	hK = int32(*(*uint16)(unsafe.Add(a, uint32(hJ))))
	if hK == 1118 {
		hI = hJ
		goto gA
	}
	hL = hK - 1034
	if 13 < uint32(hL) {
		goto bn
	}
	hM = 1
	if hM<<(uint(hL)%32)&12055 != 0 {
		dy = hM
		goto bm
	}
	goto bn
gj:
	ae = 1
	goto m
gi:
	pD = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	ae = base.B2i32(pD == 536871024)
	goto m
gh:
	dx = *(*int32)(unsafe.Add(a, uint32(aP)+16))
	hG = *(*int32)(unsafe.Add(a, uint32(aa)+4))
	if uint32(hG) <= uint32(dx) {
		goto gz
	}
	pB = *(*int32)(unsafe.Add(a, uint32(aa)))
	hH = pB + dx<<4
	pC = int32(*(*uint8)(unsafe.Add(a, uint32(hH)+8)))
	BS = *(*int64)(unsafe.Add(a, uint32(hH)))
	ae = pC & base.B2i32(BS == 0)
	goto m
gg:
	hl = *(*float64)(unsafe.Add(a, uint32(aP)+16))
	if base.F64_eq(hl, float64(0)) == 0 {
		ae = base.F64_ne(hl, hl)
		goto m
	}
	ae = 1
	goto m
gl:
	dz = bG
	goto gr
gm:
	hN = dv
	goto gn
gp:
	pE = *(*int32)(unsafe.Add(a, uint32(bG)))
	if pE == af {
		goto gB
	}
	hP = 0
gC:
	hQ = hP
	goto gq
gB:
	hP = ab
	goto gC
bi:
	pP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if pP == 0 {
		goto gD
	}
	m.StepsLeft = b - 1
	pQ = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if pQ == 0 {
		dA = 0
		goto bj
	}
gD:
	dA = 1
	goto bj
bg:
	p3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if p3 == 0 {
		goto gE
	}
	m.StepsLeft = b - 1
	p4 = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if p4 == 0 {
		dB = 0
		goto bh
	}
gE:
	dB = 1
	goto bh
bf:
	p8 = *(*int32)(unsafe.Add(a, uint32(bI)+20))
	if p8 == 0 {
		goto gF
	}
	m.StepsLeft = b - 1
	p9 = Fn3105(m, l0, bI+20)
	a = m.M
	b = m.StepsLeft
	if p9 == 0 {
		B = bB
		goto b
	}
gF:
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	dC = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	aD = *(*int32)(unsafe.Add(a, uint32(l1)))
	hS = *(*int32)(unsafe.Add(a, uint32(aD)+16))
	aQ = 1
	aR = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	qa = int32(*(*uint16)(unsafe.Add(a, uint32(aR))))
	switch qa - 1034 {
	case 0:
		goto gG
	default:
		B = aQ
		goto b
	case 2:
		goto gH
	}
bq:
	bM = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	qD = *(*int32)(unsafe.Add(a, uint32(bM)+32))
	if uint32(qD) <= 23 {
		goto gI
	}
	bN = *(*int32)(unsafe.Add(a, uint32(bM)+4))
	if bN == 0 {
		goto br
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bN)+4))
	dP = (0-dO)&7 + dO
	dQ = dP + 24
	qF = *(*int32)(unsafe.Add(a, uint32(bN)+8))
	if base.B2i32(uint32(qF) < uint32(dQ))|base.B2i32(uint32(dQ) < uint32(dO)) != 0 {
		goto br
	}
	*(*int32)(unsafe.Add(a, uint32(bN)+4)) = dQ
	if dP != 0 {
		J = dP
		goto bs
	}
br:
	m.StepsLeft = b - 1
	qG = Fn2611(m, bM, 24)
	a = m.M
	b = m.StepsLeft
	dR = qG
gJ:
	if dR != 0 {
		J = dR
		goto bs
	}
	qH = *(*int32)(unsafe.Add(a, uint32(aC)))
	qI = 1
	*(*uint8)(unsafe.Add(a, uint32(qH)+73)) = uint8(qI)
	B = 0
	goto b
gK:
	if dD == 0 {
		B = aQ
		goto b
	}
	h9 = dD
	goto bq
gG:
	T = *(*float64)(unsafe.Add(a, uint32(aR)+16))
	de = base.I64_reinterpret_f64(T)
	aS = base.I32_wrap_i64(int64(uint64(de)>>52)) & 2047
	if base.B2i32(uint32(aS) < 1023)|base.B2i32(1106 < uint32(aS)) != 0 {
		goto gL
	}
	dI = (aS - 1023) & 65535
	hW = 52
	if 1076 <= uint32(aS) {
		goto gM
	}
	o2 = int64(uint64(de) >> (uint(base.I64_extend_i32_u(hW-dI)) % 64))
gN:
	hX = base.I32_wrap_i64(o2)
	hY = 1
	hZ = hY << (uint(dI) % 32)
	if uint32(aS) < 1055 {
		goto gO
	}
	dJ = hX
gP:
	if de < 0 {
		goto gQ
	}
	h0 = dJ
gR:
	o1 = base.F64_convert_i32_u(h0)
gS:
	if base.F64_eq(o1, T) != 0 {
		B = aQ
		goto b
	}
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	dK = 0
	qs = m.G0
	h = qs - 48
	m.G0 = h
	if base.B2i32(base.F64_ge(T, float64(-2.147483648e+09)) == dK)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(T)&9223372036854775807))|(base.B2i32(base.F64_le(T, float64(2.147483647e+09)) == dK)|base.F64_ne(T, base.F64_trunc(T))) == dK {
		goto gT
	}
	df = 0
	*(*int64)(unsafe.Add(a, uint32(h)+24)) = df
	*(*int64)(unsafe.Add(a, uint32(h)+16)) = df
	*(*int64)(unsafe.Add(a, uint32(h)+8)) = df
	*(*int64)(unsafe.Add(a, uint32(h))) = df
	qx = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if qx&1 != 0 {
		goto bt
	}
	m.StepsLeft = b - 1
	qy = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if qy == 0 {
		goto bt
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = 6
	*(*int64)(unsafe.Add(a, _consts[10])) = 94489280506
	qz = 101
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(qz)
	*(*int32)(unsafe.Add(a, _consts[12])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[13])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[14])) = 9
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
bt:
	*(*int64)(unsafe.Add(a, uint32(h)+40)) = 32
	*(*int32)(unsafe.Add(a, uint32(h)+36)) = h
	m.StepsLeft = b - 1
	Fn10886(m, T, h+36)
	a = m.M
	b = m.StepsLeft
	h8 = *(*int32)(unsafe.Add(a, uint32(h)+44))
	qA = *(*int32)(unsafe.Add(a, uint32(h)+36))
	qB = 0
	*(*uint8)(unsafe.Add(a, uint32(h8+qA))) = uint8(qB)
	m.StepsLeft = b - 1
	qC = Fn3173(m, dC, h1, h, h8)
	a = m.M
	b = m.StepsLeft
	dN = qC
gU:
	m.G0 = h + 48
	if dN != 0 {
		h9 = dN
		goto bq
	}
	B = 0
	goto b
gH:
	dD = *(*int32)(unsafe.Add(a, uint32(aR)+16))
	m.StepsLeft = b - 1
	qb = Fn3181(m, dC, dD, bH+12)
	a = m.M
	b = m.StepsLeft
	if qb == 0 {
		goto gK
	}
	qc = *(*int32)(unsafe.Add(a, uint32(bH)+12))
	bJ = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	qd = *(*int32)(unsafe.Add(a, uint32(bJ)+32))
	if uint32(qd) <= 31 {
		goto gV
	}
	bK = *(*int32)(unsafe.Add(a, uint32(bJ)+4))
	if bK == 0 {
		goto bu
	}
	dE = *(*int32)(unsafe.Add(a, uint32(bK)+4))
	dF = (0-dE)&7 + dE
	dG = dF + 32
	qf = *(*int32)(unsafe.Add(a, uint32(bK)+8))
	if base.B2i32(uint32(qf) < uint32(dG))|base.B2i32(uint32(dG) < uint32(dE)) != 0 {
		goto bu
	}
	*(*int32)(unsafe.Add(a, uint32(bK)+4)) = dG
	if dF != 0 {
		u = dF
		goto bv
	}
bu:
	m.StepsLeft = b - 1
	qg = Fn2611(m, bJ, 32)
	a = m.M
	b = m.StepsLeft
	dH = qg
gW:
	if dH != 0 {
		u = dH
		goto bv
	}
	qh = *(*int32)(unsafe.Add(a, uint32(aC)))
	qi = 1
	*(*uint8)(unsafe.Add(a, uint32(qh)+73)) = uint8(qi)
	B = 0
	goto b
bv:
	qj = 1034
	*(*uint16)(unsafe.Add(a, uint32(u))) = uint16(qj)
	qk = int32(*(*uint8)(unsafe.Add(a, uint32(u)+2)))
	hT = qk & -8
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(hT)
	BT = *(*int64)(unsafe.Add(a, uint32(aR)+4))
	hU = 0
	*(*int32)(unsafe.Add(a, uint32(u)+24)) = hU
	*(*float64)(unsafe.Add(a, uint32(u)+16)) = base.F64_convert_i32_u(qc)
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = hU
	*(*int64)(unsafe.Add(a, uint32(u)+4)) = BT
	ql = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	qm = int32(*(*uint8)(unsafe.Add(a, uint32(ql)+2)))
	hV = qm&1 | hT
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(hV)
	qn = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(qn)+2)))
	qp = qo&2 | hV
	*(*uint8)(unsafe.Add(a, uint32(u)+2)) = uint8(qp)
	qq = *(*int32)(unsafe.Add(a, uint32(aD)+20))
	qr = *(*int32)(unsafe.Add(a, uint32(qq)+12))
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = qr
	*(*int32)(unsafe.Add(a, uint32(aD)+20)) = u
	B = aQ
	goto b
gV:
	m.StepsLeft = b - 1
	qe = Fn2612(m, bJ, 32)
	a = m.M
	b = m.StepsLeft
	dH = qe
	goto gW
gL:
	o1 = float64(0)
	goto gS
gM:
	o2 = de << (uint(base.I64_extend_i32_u(dI-hW)) % 64)
	goto gN
gO:
	dJ = int32(int64(hX&(hZ-hY)) + int64(hZ))
	goto gP
gQ:
	h0 = 0 - dJ
	goto gR
gT:
	h2 = 0
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = h2
	*(*int64)(unsafe.Add(a, uint32(h))) = 0
	dL = base.I32_trunc_sat_f64_s(T)
	if dL < h2 {
		goto gX
	}
	dM = h
	bL = dL
gY:
	h3 = h + 12
	h4 = h3 - dM
	if h4 <= 9 {
		goto gZ
	}
g0:
	m.StepsLeft = b - 1
	qv = Fn622(m, dM, bL)
	a = m.M
	b = m.StepsLeft
	h7 = qv
g1:
	m.StepsLeft = b - 1
	qw = Fn3173(m, dC, h1, h, h7-h)
	a = m.M
	b = m.StepsLeft
	dN = qw
	goto gU
gX:
	qt = 45
	*(*uint8)(unsafe.Add(a, uint32(h))) = uint8(qt)
	dM = h | 1
	bL = 0 - dL
	goto gY
gZ:
	h5 = 1
	h6 = int32(uint32((32-base.I32_clz(bL|h5))*1233) >> 12)
	qu = *(*int32)(unsafe.Add(a, uint32(h6<<2)+uint32(_consts[16])))
	if h4 < h6-base.B2i32(uint32(bL) < uint32(qu))+h5 {
		h7 = h3
		goto g1
	}
	goto g0
bs:
	qJ = 1013
	*(*uint16)(unsafe.Add(a, uint32(J))) = uint16(qJ)
	qK = int32(*(*uint8)(unsafe.Add(a, uint32(J)+2)))
	qL = qK & 248
	*(*uint8)(unsafe.Add(a, uint32(J)+2)) = uint8(qL)
	BU = *(*int64)(unsafe.Add(a, uint32(aR)+4))
	ia = 0
	*(*uint8)(unsafe.Add(a, uint32(J)+20)) = uint8(ia)
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = h9
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = ia
	*(*int64)(unsafe.Add(a, uint32(J)+4)) = BU
	bO = *(*int32)(unsafe.Add(a, uint32(aC)+4))
	qM = *(*int32)(unsafe.Add(a, uint32(bO)+32))
	if uint32(qM) <= 23 {
		goto g2
	}
	bP = *(*int32)(unsafe.Add(a, uint32(bO)+4))
	if bP == 0 {
		goto bw
	}
	dS = *(*int32)(unsafe.Add(a, uint32(bP)+4))
	dT = (0-dS)&7 + dS
	dU = dT + 24
	qO = *(*int32)(unsafe.Add(a, uint32(bP)+8))
	if base.B2i32(uint32(qO) < uint32(dU))|base.B2i32(uint32(dU) < uint32(dS)) != 0 {
		goto bw
	}
	*(*int32)(unsafe.Add(a, uint32(bP)+4)) = dU
	if dT != 0 {
		v = dT
		goto bx
	}
bw:
	m.StepsLeft = b - 1
	qP = Fn2611(m, bO, 24)
	a = m.M
	b = m.StepsLeft
	dV = qP
g3:
	if dV != 0 {
		v = dV
		goto bx
	}
	qQ = *(*int32)(unsafe.Add(a, uint32(aC)))
	qR = 1
	*(*uint8)(unsafe.Add(a, uint32(qQ)+73)) = uint8(qR)
	B = 0
	goto b
gI:
	m.StepsLeft = b - 1
	qE = Fn2612(m, bM, 24)
	a = m.M
	b = m.StepsLeft
	dR = qE
	goto gJ
bx:
	BV = int64(*(*uint32)(unsafe.Add(a, uint32(hS)+4)))
	BW = int64(*(*uint32)(unsafe.Add(a, uint32(J)+8)))
	qS = 1014
	*(*uint16)(unsafe.Add(a, uint32(v))) = uint16(qS)
	*(*int32)(unsafe.Add(a, uint32(v)+20)) = J
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = hS
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = 0
	qT = int32(*(*uint8)(unsafe.Add(a, uint32(v)+2)))
	ib = qT & -8
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(ib)
	*(*int64)(unsafe.Add(a, uint32(v)+4)) = BV | BW<<32
	qU = *(*int32)(unsafe.Add(a, uint32(l1)))
	qV = int32(*(*uint8)(unsafe.Add(a, uint32(qU)+2)))
	ic = qV&1 | ib
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(ic)
	qW = *(*int32)(unsafe.Add(a, uint32(l1)))
	qX = int32(*(*uint8)(unsafe.Add(a, uint32(qW)+2)))
	qY = qX&2 | ic
	*(*uint8)(unsafe.Add(a, uint32(v)+2)) = uint8(qY)
	qZ = *(*int32)(unsafe.Add(a, uint32(l1)))
	q0 = *(*int32)(unsafe.Add(a, uint32(qZ)+12))
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = q0
	*(*int32)(unsafe.Add(a, uint32(l1))) = v
	B = aQ
	goto b
g2:
	m.StepsLeft = b - 1
	qN = Fn2612(m, bO, 24)
	a = m.M
	b = m.StepsLeft
	dV = qN
	goto g3
bd:
	q3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if q3 == 0 {
		goto g4
	}
	m.StepsLeft = b - 1
	q4 = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if q4 == 0 {
		dW = 0
		goto be
	}
g4:
	dW = 1
	goto be
bb:
	q9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if q9 == 0 {
		goto g5
	}
	m.StepsLeft = b - 1
	ra = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if ra == 0 {
		dX = 0
		goto bc
	}
g5:
	dX = 1
	goto bc
g6:
	ag = 0
	goto g
fK:
	ik = ij
	dZ = ii
g7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aT)+12)) = ik
	m.StepsLeft = b - 1
	rh = Fn3105(m, l0, aT+12)
	a = m.M
	b = m.StepsLeft
	if rh == 0 {
		goto g6
	}
	bQ = *(*int32)(unsafe.Add(a, uint32(aT)+12))
	d0 = *(*int32)(unsafe.Add(a, uint32(dZ)))
	if bQ == d0 {
		goto g8
	}
	ri = *(*int32)(unsafe.Add(a, uint32(d0)+12))
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = ri
	*(*int32)(unsafe.Add(a, uint32(dZ))) = bQ
	d1 = bQ
g9:
	il = d1 + 12
	im = *(*int32)(unsafe.Add(a, uint32(d1)+12))
	if im != 0 {
		ik = im
		dZ = il
		goto g7
	}
	in = il
	goto fL
g8:
	d1 = d0
	goto g9
fM:
	bS = ip
ha:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	rk = int32(*(*uint16)(unsafe.Add(a, uint32(bS))))
	iq = rk - 1023
	if 22 < uint32(iq) {
		ag = aE
		goto g
	}
	ir = int32(1) << (uint(iq) % 32)
	if ir&7907328 != 0 {
		goto hb
	}
	if ir&17 == 0 {
		ag = aE
		goto g
	}
	rl = int32(*(*uint8)(unsafe.Add(a, uint32(bS)+28)))
	if rl&2 != 0 {
		ag = aE
		goto g
	}
hb:
	is = *(*int32)(unsafe.Add(a, uint32(bS)+12))
	if is != 0 {
		bS = is
		goto ha
	}
	goto fN
hc:
	iA = 0
	goto fI
fG:
	iw = iv
	d2 = iu
hd:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aU)+12)) = iw
	m.StepsLeft = b - 1
	rn = Fn3105(m, l0, aU+12)
	a = m.M
	b = m.StepsLeft
	if rn == 0 {
		goto hc
	}
	bT = *(*int32)(unsafe.Add(a, uint32(aU)+12))
	d3 = *(*int32)(unsafe.Add(a, uint32(d2)))
	if bT == d3 {
		goto he
	}
	ro = *(*int32)(unsafe.Add(a, uint32(d3)+12))
	*(*int32)(unsafe.Add(a, uint32(bT)+12)) = ro
	*(*int32)(unsafe.Add(a, uint32(d2))) = bT
	d4 = bT
hf:
	ix = d4 + 12
	iy = *(*int32)(unsafe.Add(a, uint32(d4)+12))
	if iy != 0 {
		iw = iy
		d2 = ix
		goto hd
	}
	iz = ix
	goto fH
he:
	d4 = d3
	goto hf
hg:
	V = 0
	goto e
fA:
	iE = iD
	d6 = iC
hh:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aV)+12)) = iE
	m.StepsLeft = b - 1
	rs = Fn3105(m, l0, aV+12)
	a = m.M
	b = m.StepsLeft
	if rs == 0 {
		goto hg
	}
	bU = *(*int32)(unsafe.Add(a, uint32(aV)+12))
	d7 = *(*int32)(unsafe.Add(a, uint32(d6)))
	if bU == d7 {
		goto hi
	}
	rt = *(*int32)(unsafe.Add(a, uint32(d7)+12))
	*(*int32)(unsafe.Add(a, uint32(bU)+12)) = rt
	*(*int32)(unsafe.Add(a, uint32(d6))) = bU
	d8 = bU
hj:
	iF = d8 + 12
	iG = *(*int32)(unsafe.Add(a, uint32(d8)+12))
	if iG != 0 {
		iE = iG
		d6 = iF
		goto hh
	}
	iH = iF
	goto fB
hi:
	d8 = d7
	goto hj
fC:
	aW = iJ
hk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ru = int32(*(*uint16)(unsafe.Add(a, uint32(aW))))
	if ru != 1005 {
		V = ah
		goto e
	}
	rv = *(*int32)(unsafe.Add(a, uint32(aW)+16))
	rw = int32(*(*uint16)(unsafe.Add(a, uint32(rv))))
	if rw == 1033 {
		V = ah
		goto e
	}
	iK = *(*int32)(unsafe.Add(a, uint32(aW)+20))
	rx = int32(*(*uint16)(unsafe.Add(a, uint32(iK))))
	iL = rx - 1023
	if 22 < uint32(iL) {
		V = ah
		goto e
	}
	iM = int32(1) << (uint(iL) % 32)
	if iM&7907328 != 0 {
		goto hl
	}
	if iM&17 == 0 {
		V = ah
		goto e
	}
	ry = int32(*(*uint8)(unsafe.Add(a, uint32(iK)+28)))
	if ry&2 != 0 {
		V = ah
		goto e
	}
hl:
	iN = *(*int32)(unsafe.Add(a, uint32(aW)+12))
	if iN != 0 {
		aW = iN
		goto hk
	}
	goto fD
hm:
	iY = 0
	goto fv
ft:
	iU = iT
	ea = iS
hn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aX)+12)) = iU
	m.StepsLeft = b - 1
	rF = Fn3105(m, l0, aX+12)
	a = m.M
	b = m.StepsLeft
	if rF == 0 {
		goto hm
	}
	bV = *(*int32)(unsafe.Add(a, uint32(aX)+12))
	eb = *(*int32)(unsafe.Add(a, uint32(ea)))
	if bV == eb {
		goto ho
	}
	rG = *(*int32)(unsafe.Add(a, uint32(eb)+12))
	*(*int32)(unsafe.Add(a, uint32(bV)+12)) = rG
	*(*int32)(unsafe.Add(a, uint32(ea))) = bV
	ec = bV
hp:
	iV = ec + 12
	iW = *(*int32)(unsafe.Add(a, uint32(ec)+12))
	if iW != 0 {
		iU = iW
		ea = iV
		goto hn
	}
	iX = iV
	goto fu
ho:
	ec = eb
	goto hp
hq:
	i6 = 0
	goto fq
fo:
	i2 = i1
	ed = i0
hr:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = i2
	m.StepsLeft = b - 1
	rK = Fn3105(m, l0, aY+12)
	a = m.M
	b = m.StepsLeft
	if rK == 0 {
		goto hq
	}
	bW = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	ee = *(*int32)(unsafe.Add(a, uint32(ed)))
	if bW == ee {
		goto hs
	}
	rL = *(*int32)(unsafe.Add(a, uint32(ee)+12))
	*(*int32)(unsafe.Add(a, uint32(bW)+12)) = rL
	*(*int32)(unsafe.Add(a, uint32(ed))) = bW
	ef = bW
ht:
	i3 = ef + 12
	i4 = *(*int32)(unsafe.Add(a, uint32(ef)+12))
	if i4 != 0 {
		i2 = i4
		ed = i3
		goto hr
	}
	i5 = i3
	goto fp
hs:
	ef = ee
	goto ht
hu:
	jh = 0
	goto fj
fh:
	jd = jc
	eg = jb
hv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(aZ)+12)) = jd
	m.StepsLeft = b - 1
	rS = Fn3105(m, l0, aZ+12)
	a = m.M
	b = m.StepsLeft
	if rS == 0 {
		goto hu
	}
	bX = *(*int32)(unsafe.Add(a, uint32(aZ)+12))
	eh = *(*int32)(unsafe.Add(a, uint32(eg)))
	if bX == eh {
		goto hw
	}
	rT = *(*int32)(unsafe.Add(a, uint32(eh)+12))
	*(*int32)(unsafe.Add(a, uint32(bX)+12)) = rT
	*(*int32)(unsafe.Add(a, uint32(eg))) = bX
	ei = bX
hx:
	je = ei + 12
	jf = *(*int32)(unsafe.Add(a, uint32(ei)+12))
	if jf != 0 {
		jd = jf
		eg = je
		goto hv
	}
	jg = je
	goto fi
hw:
	ei = eh
	goto hx
v:
	ey = 0
	goto a5
by:
	sF = *(*int32)(unsafe.Add(a, uint32(ai)))
	sG = 1
	*(*uint8)(unsafe.Add(a, uint32(sF)+73)) = uint8(sG)
	goto v
hy:
	m.StepsLeft = b - 1
	Fn10874(m, ej, jj)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eY:
	jl = aF
hz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jm = *(*int32)(unsafe.Add(a, uint32(jl)+16))
	jn = int32(*(*uint16)(unsafe.Add(a, uint32(jm))))
	if jn == 1118 {
		jl = jm
		goto hz
	}
	jo = jn - 1034
	if 13 < uint32(jo) {
		goto a3
	}
	jp = 1
	if jp<<(uint(jo)%32)&12055 != 0 {
		ek = jp
		goto a2
	}
	goto a3
eX:
	ak = 1
	goto j
eW:
	r4 = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	ak = base.B2i32(r4 == 536871024)
	goto j
eV:
	ej = *(*int32)(unsafe.Add(a, uint32(aF)+16))
	jj = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if uint32(jj) <= uint32(ej) {
		goto hy
	}
	r2 = *(*int32)(unsafe.Add(a, uint32(W)))
	jk = r2 + ej<<4
	r3 = int32(*(*uint8)(unsafe.Add(a, uint32(jk)+8)))
	BX = *(*int64)(unsafe.Add(a, uint32(jk)))
	ak = r3 & base.B2i32(BX == 0)
	goto j
eU:
	hm = *(*float64)(unsafe.Add(a, uint32(aF)+16))
	if base.F64_eq(hm, float64(0)) == 0 {
		ak = base.F64_ne(hm, hm)
		goto j
	}
	ak = 1
	goto j
eZ:
	b0 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	r5 = *(*int32)(unsafe.Add(a, uint32(b0)+32))
	if uint32(r5) <= 15 {
		goto hA
	}
	b1 = *(*int32)(unsafe.Add(a, uint32(b0)+4))
	if b1 == 0 {
		goto bz
	}
	el = *(*int32)(unsafe.Add(a, uint32(b1)+4))
	em = (0-el)&7 + el
	en = em + 16
	r7 = *(*int32)(unsafe.Add(a, uint32(b1)+8))
	if base.B2i32(uint32(r7) < uint32(en))|base.B2i32(uint32(en) < uint32(el)) != 0 {
		goto bz
	}
	*(*int32)(unsafe.Add(a, uint32(b1)+4)) = en
	if em != 0 {
		K = em
		goto hB
	}
bz:
	m.StepsLeft = b - 1
	r8 = Fn2611(m, b0, 16)
	a = m.M
	b = m.StepsLeft
	eo = r8
hC:
	if eo == 0 {
		goto by
	}
	K = eo
hB:
	if ak != 0 {
		goto hD
	}
	jq = 1042
hE:
	*(*uint16)(unsafe.Add(a, uint32(K))) = uint16(jq)
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(K)+2)))
	jr = r9 & -8
	*(*uint8)(unsafe.Add(a, uint32(K)+2)) = uint8(jr)
	BY = *(*int64)(unsafe.Add(a, uint32(aF)+4))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(K)+4)) = BY
	sa = *(*int32)(unsafe.Add(a, uint32(aj)))
	sb = int32(*(*uint8)(unsafe.Add(a, uint32(sa)+2)))
	js = sb&1 | jr
	*(*uint8)(unsafe.Add(a, uint32(K)+2)) = uint8(js)
	sc = *(*int32)(unsafe.Add(a, uint32(aj)))
	sd = int32(*(*uint8)(unsafe.Add(a, uint32(sc)+2)))
	se = sd&2 | js
	*(*uint8)(unsafe.Add(a, uint32(K)+2)) = uint8(se)
	sf = *(*int32)(unsafe.Add(a, uint32(aj)))
	sg = *(*int32)(unsafe.Add(a, uint32(sf)+12))
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = sg
	*(*int32)(unsafe.Add(a, uint32(aj))) = K
	goto e0
hA:
	m.StepsLeft = b - 1
	r6 = Fn2612(m, b0, 16)
	a = m.M
	b = m.StepsLeft
	eo = r6
	goto hC
hD:
	jq = 1043
	goto hE
e1:
	al = 0
	goto a4
hF:
	m.StepsLeft = b - 1
	Fn10874(m, er, ju)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
e6:
	jw = a1
hG:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jx = *(*int32)(unsafe.Add(a, uint32(jw)+16))
	jy = int32(*(*uint16)(unsafe.Add(a, uint32(jx))))
	if jy == 1118 {
		jw = jx
		goto hG
	}
	jz = jy - 1034
	if 13 < uint32(jz) {
		goto a7
	}
	jA = 1
	if jA<<(uint(jz)%32)&12055 != 0 {
		es = jA
		goto a6
	}
	goto a7
e5:
	aG = 1
	goto k
e4:
	sn = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	aG = base.B2i32(sn == 536871024)
	goto k
e3:
	er = *(*int32)(unsafe.Add(a, uint32(a1)+16))
	ju = *(*int32)(unsafe.Add(a, uint32(W)+4))
	if uint32(ju) <= uint32(er) {
		goto hF
	}
	sl = *(*int32)(unsafe.Add(a, uint32(W)))
	jv = sl + er<<4
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(jv)+8)))
	BZ = *(*int64)(unsafe.Add(a, uint32(jv)))
	aG = sm & base.B2i32(BZ == 0)
	goto k
e2:
	hn = *(*float64)(unsafe.Add(a, uint32(a1)+16))
	if base.F64_eq(hn, float64(0)) == 0 {
		aG = base.F64_ne(hn, hn)
		goto k
	}
	aG = 1
	goto k
bA:
	if et == 0 {
		goto v
	}
	a2 = al
	goto I
e8:
	m.StepsLeft = b - 1
	et = Fn3120(m, g, jD, g+16)
	a = m.M
	b = m.StepsLeft
	if et == 0 {
		goto bA
	}
	so = int32(*(*uint8)(unsafe.Add(a, uint32(g)+16)))
	if et&so != 0 {
		goto bA
	}
	goto e9
fa:
	b4 = *(*int32)(unsafe.Add(a, uint32(ai)+4))
	sp = *(*int32)(unsafe.Add(a, uint32(b4)+32))
	if uint32(sp) <= 31 {
		goto hH
	}
	b5 = *(*int32)(unsafe.Add(a, uint32(b4)+4))
	if b5 == 0 {
		goto bB
	}
	eu = *(*int32)(unsafe.Add(a, uint32(b5)+4))
	ev = (0-eu)&7 + eu
	ew = ev + 32
	sr = *(*int32)(unsafe.Add(a, uint32(b5)+8))
	if base.B2i32(uint32(sr) < uint32(ew))|base.B2i32(uint32(ew) < uint32(eu)) != 0 {
		goto bB
	}
	*(*int32)(unsafe.Add(a, uint32(b5)+4)) = ew
	if ev != 0 {
		q = ev
		goto hI
	}
bB:
	m.StepsLeft = b - 1
	ss = Fn2611(m, b4, 32)
	a = m.M
	b = m.StepsLeft
	ex = ss
hJ:
	if ex == 0 {
		goto by
	}
	q = ex
hI:
	st = 1025
	*(*uint16)(unsafe.Add(a, uint32(q))) = uint16(st)
	su = int32(*(*uint8)(unsafe.Add(a, uint32(q)+2)))
	jE = su & -8
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(jE)
	B0 = *(*int64)(unsafe.Add(a, uint32(a0)+4))
	o3 = 0
	*(*int64)(unsafe.Add(a, uint32(q)+24)) = o3
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = q + 16
	*(*int64)(unsafe.Add(a, uint32(q)+12)) = o3
	*(*int64)(unsafe.Add(a, uint32(q)+4)) = B0
	sv = *(*int32)(unsafe.Add(a, uint32(R)))
	sw = int32(*(*uint8)(unsafe.Add(a, uint32(sv)+2)))
	jF = sw&1 | jE
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(jF)
	sx = *(*int32)(unsafe.Add(a, uint32(R)))
	sy = int32(*(*uint8)(unsafe.Add(a, uint32(sx)+2)))
	sz = sy&2 | jF
	*(*uint8)(unsafe.Add(a, uint32(q)+2)) = uint8(sz)
	sA = *(*int32)(unsafe.Add(a, uint32(R)))
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+12))
	*(*int32)(unsafe.Add(a, uint32(q)+12)) = sB
	*(*int32)(unsafe.Add(a, uint32(R))) = q
	a2 = al
	goto I
hH:
	m.StepsLeft = b - 1
	sq = Fn2612(m, b4, 32)
	a = m.M
	b = m.StepsLeft
	ex = sq
	goto hJ
fb:
	sC = *(*int32)(unsafe.Add(a, uint32(al)))
	if sC == b3 {
		goto hK
	}
	jG = 0
hL:
	jH = jG
	goto fc
hK:
	jG = R
	goto hL
a0:
	sJ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if sJ == 0 {
		goto hM
	}
	m.StepsLeft = b - 1
	sK = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if sK == 0 {
		ez = 0
		goto a1
	}
hM:
	ez = 1
	goto a1
aZ:
	sN = *(*int32)(unsafe.Add(a, uint32(b6)+20))
	if sN == 0 {
		goto hN
	}
	m.StepsLeft = b - 1
	sO = Fn3105(m, l0, b6+20)
	a = m.M
	b = m.StepsLeft
	if sO == 0 {
		a3 = 0
		goto u
	}
hN:
	jI = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jJ = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	aI = *(*int32)(unsafe.Add(a, uint32(aH)))
	sP = int32(*(*uint16)(unsafe.Add(a, uint32(aI))))
	switch sP - 1034 {
	case 0:
		goto hO
	case 1:
		goto hP
	case 2, 4:
		goto hQ
	default:
	case 8, 13:
		eB = 0
		goto bC
	case 9, 10, 11:
		goto hR
	case 84:
		goto hS
	}
bD:
	eB = 2
bC:
	am = eB
o:
	if am == 2 {
		a3 = 1
		goto u
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(jI)+4))
	sT = *(*int32)(unsafe.Add(a, uint32(b7)+32))
	if uint32(sT) <= 15 {
		goto hT
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(b7)+4))
	if b8 == 0 {
		goto bE
	}
	eC = *(*int32)(unsafe.Add(a, uint32(b8)+4))
	eD = (0-eC)&7 + eC
	eE = eD + 16
	sV = *(*int32)(unsafe.Add(a, uint32(b8)+8))
	if base.B2i32(uint32(sV) < uint32(eE))|base.B2i32(uint32(eE) < uint32(eC)) != 0 {
		goto bE
	}
	*(*int32)(unsafe.Add(a, uint32(b8)+4)) = eE
	if eD != 0 {
		L = eD
		goto bF
	}
bE:
	m.StepsLeft = b - 1
	sW = Fn2611(m, b7, 16)
	a = m.M
	b = m.StepsLeft
	eF = sW
hU:
	if eF != 0 {
		L = eF
		goto bF
	}
	sX = *(*int32)(unsafe.Add(a, uint32(jI)))
	sY = 1
	*(*uint8)(unsafe.Add(a, uint32(sX)+73)) = uint8(sY)
	a3 = 0
	goto u
hV:
	m.StepsLeft = b - 1
	Fn10874(m, eA, jK)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hS:
	jM = aI
hW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	jN = *(*int32)(unsafe.Add(a, uint32(jM)+16))
	jO = int32(*(*uint16)(unsafe.Add(a, uint32(jN))))
	if jO == 1118 {
		jM = jN
		goto hW
	}
	jP = jO - 1034
	if 13 < uint32(jP) {
		goto bD
	}
	jQ = 1
	if jQ<<(uint(jP)%32)&12055 != 0 {
		eB = jQ
		goto bC
	}
	goto bD
hR:
	am = 1
	goto o
hQ:
	sS = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	am = base.B2i32(sS == 536871024)
	goto o
hP:
	eA = *(*int32)(unsafe.Add(a, uint32(aI)+16))
	jK = *(*int32)(unsafe.Add(a, uint32(jJ)+4))
	if uint32(jK) <= uint32(eA) {
		goto hV
	}
	sQ = *(*int32)(unsafe.Add(a, uint32(jJ)))
	jL = sQ + eA<<4
	sR = int32(*(*uint8)(unsafe.Add(a, uint32(jL)+8)))
	B1 = *(*int64)(unsafe.Add(a, uint32(jL)))
	am = sR & base.B2i32(B1 == 0)
	goto o
hO:
	ho = *(*float64)(unsafe.Add(a, uint32(aI)+16))
	if base.F64_eq(ho, float64(0)) == 0 {
		am = base.F64_ne(ho, ho)
		goto o
	}
	am = 1
	goto o
bF:
	if am != 0 {
		goto hX
	}
	jR = 1042
hY:
	*(*uint16)(unsafe.Add(a, uint32(L))) = uint16(jR)
	sZ = int32(*(*uint8)(unsafe.Add(a, uint32(L)+2)))
	jS = sZ & -8
	*(*uint8)(unsafe.Add(a, uint32(L)+2)) = uint8(jS)
	B2 = *(*int64)(unsafe.Add(a, uint32(aI)+4))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(L)+4)) = B2
	s0 = *(*int32)(unsafe.Add(a, uint32(aH)))
	s1 = int32(*(*uint8)(unsafe.Add(a, uint32(s0)+2)))
	jT = 1
	jU = s1&jT | jS
	*(*uint8)(unsafe.Add(a, uint32(L)+2)) = uint8(jU)
	s2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	s3 = int32(*(*uint8)(unsafe.Add(a, uint32(s2)+2)))
	s4 = s3&2 | jU
	*(*uint8)(unsafe.Add(a, uint32(L)+2)) = uint8(s4)
	s5 = *(*int32)(unsafe.Add(a, uint32(aH)))
	s6 = *(*int32)(unsafe.Add(a, uint32(s5)+12))
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = s6
	*(*int32)(unsafe.Add(a, uint32(aH))) = L
	a3 = jT
	goto u
hT:
	m.StepsLeft = b - 1
	sU = Fn2612(m, b7, 16)
	a = m.M
	b = m.StepsLeft
	eF = sU
	goto hU
hX:
	jR = 1043
	goto hY
aY:
	aJ = b9 + 20
	s9 = *(*int32)(unsafe.Add(a, uint32(b9)+20))
	if s9 != 0 {
		goto hZ
	}
	an = 0
h0:
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	jX = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	tc = int32(*(*uint16)(unsafe.Add(a, uint32(an))))
	switch tc - 1034 {
	case 0:
		goto h1
	case 1:
		goto h2
	case 2, 4:
		goto h3
	default:
	case 8, 13:
		eH = 0
		goto bG
	case 9, 10, 11:
		goto h4
	case 84:
		goto h5
	}
bH:
	eH = 2
bG:
	ao = eH
p:
	if ao == 2 {
		a4 = 1
		goto t
	}
	ca = *(*int32)(unsafe.Add(a, uint32(jW)+4))
	tg = *(*int32)(unsafe.Add(a, uint32(ca)+32))
	if uint32(tg) <= 15 {
		goto h6
	}
	cb = *(*int32)(unsafe.Add(a, uint32(ca)+4))
	if cb == 0 {
		goto bI
	}
	eI = *(*int32)(unsafe.Add(a, uint32(cb)+4))
	eJ = (0-eI)&7 + eI
	eK = eJ + 16
	ti = *(*int32)(unsafe.Add(a, uint32(cb)+8))
	if base.B2i32(uint32(ti) < uint32(eK))|base.B2i32(uint32(eK) < uint32(eI)) != 0 {
		goto bI
	}
	*(*int32)(unsafe.Add(a, uint32(cb)+4)) = eK
	if eJ != 0 {
		N = eJ
		goto bJ
	}
bI:
	m.StepsLeft = b - 1
	tj = Fn2611(m, ca, 16)
	a = m.M
	b = m.StepsLeft
	eL = tj
h7:
	if eL != 0 {
		N = eL
		goto bJ
	}
	tk = *(*int32)(unsafe.Add(a, uint32(jW)))
	tl = 1
	*(*uint8)(unsafe.Add(a, uint32(tk)+73)) = uint8(tl)
	a4 = 0
	goto t
hZ:
	jV = 0
	m.StepsLeft = b - 1
	ta = Fn3105(m, l0, aJ)
	a = m.M
	b = m.StepsLeft
	if ta == jV {
		a4 = jV
		goto t
	}
	tb = *(*int32)(unsafe.Add(a, uint32(aJ)))
	an = tb
	goto h0
h8:
	m.StepsLeft = b - 1
	Fn10874(m, eG, jY)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
h5:
	j0 = an
h9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	j1 = *(*int32)(unsafe.Add(a, uint32(j0)+16))
	j2 = int32(*(*uint16)(unsafe.Add(a, uint32(j1))))
	if j2 == 1118 {
		j0 = j1
		goto h9
	}
	j3 = j2 - 1034
	if 13 < uint32(j3) {
		goto bH
	}
	j4 = 1
	if j4<<(uint(j3)%32)&12055 != 0 {
		eH = j4
		goto bG
	}
	goto bH
h4:
	ao = 1
	goto p
h3:
	tf = *(*int32)(unsafe.Add(a, uint32(an)+16))
	ao = base.B2i32(tf == 536871024)
	goto p
h2:
	eG = *(*int32)(unsafe.Add(a, uint32(an)+16))
	jY = *(*int32)(unsafe.Add(a, uint32(jX)+4))
	if uint32(jY) <= uint32(eG) {
		goto h8
	}
	td = *(*int32)(unsafe.Add(a, uint32(jX)))
	jZ = td + eG<<4
	te = int32(*(*uint8)(unsafe.Add(a, uint32(jZ)+8)))
	B3 = *(*int64)(unsafe.Add(a, uint32(jZ)))
	ao = te & base.B2i32(B3 == 0)
	goto p
h1:
	hp = *(*float64)(unsafe.Add(a, uint32(an)+16))
	if base.F64_eq(hp, float64(0)) == 0 {
		ao = base.F64_ne(hp, hp)
		goto p
	}
	ao = 1
	goto p
bJ:
	if ao != 0 {
		goto ia
	}
	j5 = 1042
ib:
	*(*uint16)(unsafe.Add(a, uint32(N))) = uint16(j5)
	tm = int32(*(*uint8)(unsafe.Add(a, uint32(N)+2)))
	j6 = tm & -8
	*(*uint8)(unsafe.Add(a, uint32(N)+2)) = uint8(j6)
	B4 = *(*int64)(unsafe.Add(a, uint32(an)+4))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(N)+4)) = B4
	tn = *(*int32)(unsafe.Add(a, uint32(aJ)))
	to = int32(*(*uint8)(unsafe.Add(a, uint32(tn)+2)))
	j7 = 1
	j8 = to&j7 | j6
	*(*uint8)(unsafe.Add(a, uint32(N)+2)) = uint8(j8)
	tp = *(*int32)(unsafe.Add(a, uint32(aJ)))
	tq = int32(*(*uint8)(unsafe.Add(a, uint32(tp)+2)))
	tr = tq&2 | j8
	*(*uint8)(unsafe.Add(a, uint32(N)+2)) = uint8(tr)
	ts = *(*int32)(unsafe.Add(a, uint32(aJ)))
	tt = *(*int32)(unsafe.Add(a, uint32(ts)+12))
	*(*int32)(unsafe.Add(a, uint32(N)+12)) = tt
	*(*int32)(unsafe.Add(a, uint32(aJ))) = N
	a4 = j7
	goto t
h6:
	m.StepsLeft = b - 1
	th = Fn2612(m, ca, 16)
	a = m.M
	b = m.StepsLeft
	eL = th
	goto h7
ia:
	j5 = 1043
	goto ib
aX:
	tw = *(*int32)(unsafe.Add(a, uint32(cc)+20))
	if tw == 0 {
		goto ic
	}
	m.StepsLeft = b - 1
	tx = Fn3105(m, l0, cc+20)
	a = m.M
	b = m.StepsLeft
	if tx == 0 {
		cf = 0
		goto H
	}
ic:
	ty = *(*int32)(unsafe.Add(a, uint32(l1)))
	X = *(*int32)(unsafe.Add(a, uint32(ty)+16))
	tz = int32(*(*uint16)(unsafe.Add(a, uint32(X))))
	if tz != 1095 {
		goto w
	}
	ap = *(*int32)(unsafe.Add(a, uint32(X)+20))
	if ap == 0 {
		goto w
	}
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+8))
	tA = int32(*(*uint16)(unsafe.Add(a, uint32(ap))))
	switch tA - 1034 {
	case 0:
		goto id
	case 1:
		goto ie
	case 2, 4:
		goto ig
	default:
	case 8, 13:
		eN = 0
		goto bK
	case 9, 10, 11:
		goto ih
	case 84:
		goto ii
	}
bL:
	eN = 2
bK:
	aq = eN
q:
	if aq == 2 {
		goto ij
	}
	cd = *(*int32)(unsafe.Add(a, uint32(j9)+4))
	tF = *(*int32)(unsafe.Add(a, uint32(cd)+32))
	if uint32(tF) <= 15 {
		goto ik
	}
	ce = *(*int32)(unsafe.Add(a, uint32(cd)+4))
	if ce == 0 {
		goto bM
	}
	eO = *(*int32)(unsafe.Add(a, uint32(ce)+4))
	eP = (0-eO)&7 + eO
	eQ = eP + 16
	tH = *(*int32)(unsafe.Add(a, uint32(ce)+8))
	if base.B2i32(uint32(tH) < uint32(eQ))|base.B2i32(uint32(eQ) < uint32(eO)) != 0 {
		goto bM
	}
	*(*int32)(unsafe.Add(a, uint32(ce)+4)) = eQ
	if eP != 0 {
		C = eP
		goto bN
	}
bM:
	m.StepsLeft = b - 1
	tI = Fn2611(m, cd, 16)
	a = m.M
	b = m.StepsLeft
	eR = tI
il:
	if eR != 0 {
		C = eR
		goto bN
	}
	tJ = *(*int32)(unsafe.Add(a, uint32(j9)))
	tK = 1
	*(*uint8)(unsafe.Add(a, uint32(tJ)+73)) = uint8(tK)
	cf = 0
	goto H
w:
	cf = 1
	goto H
bO:
	tT = int32(*(*uint16)(unsafe.Add(a, uint32(kl))))
	if tT != 1042 {
		goto w
	}
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = 0
	goto w
im:
	m.StepsLeft = b - 1
	Fn10874(m, eM, kb)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ii:
	kd = ap
in:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ke = *(*int32)(unsafe.Add(a, uint32(kd)+16))
	kf = int32(*(*uint16)(unsafe.Add(a, uint32(ke))))
	if kf == 1118 {
		kd = ke
		goto in
	}
	kg = kf - 1034
	if 13 < uint32(kg) {
		goto bL
	}
	kh = 1
	if kh<<(uint(kg)%32)&12055 != 0 {
		eN = kh
		goto bK
	}
	goto bL
ih:
	aq = 1
	goto q
ig:
	tD = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	aq = base.B2i32(tD == 536871024)
	goto q
ie:
	eM = *(*int32)(unsafe.Add(a, uint32(ap)+16))
	kb = *(*int32)(unsafe.Add(a, uint32(ka)+4))
	if uint32(kb) <= uint32(eM) {
		goto im
	}
	tB = *(*int32)(unsafe.Add(a, uint32(ka)))
	kc = tB + eM<<4
	tC = int32(*(*uint8)(unsafe.Add(a, uint32(kc)+8)))
	B5 = *(*int64)(unsafe.Add(a, uint32(kc)))
	aq = tC & base.B2i32(B5 == 0)
	goto q
id:
	hq = *(*float64)(unsafe.Add(a, uint32(ap)+16))
	if base.F64_eq(hq, float64(0)) == 0 {
		aq = base.F64_ne(hq, hq)
		goto q
	}
	aq = 1
	goto q
ij:
	tE = *(*int32)(unsafe.Add(a, uint32(X)+20))
	kl = tE
	goto bO
bN:
	if aq != 0 {
		goto io
	}
	ki = 1042
ip:
	*(*uint16)(unsafe.Add(a, uint32(C))) = uint16(ki)
	tL = int32(*(*uint8)(unsafe.Add(a, uint32(C)+2)))
	kj = tL & -8
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(kj)
	B6 = *(*int64)(unsafe.Add(a, uint32(ap)+4))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(C)+4)) = B6
	tM = *(*int32)(unsafe.Add(a, uint32(X)+20))
	tN = int32(*(*uint8)(unsafe.Add(a, uint32(tM)+2)))
	kk = tN&1 | kj
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(kk)
	tO = *(*int32)(unsafe.Add(a, uint32(X)+20))
	tP = int32(*(*uint8)(unsafe.Add(a, uint32(tO)+2)))
	tQ = tP&2 | kk
	*(*uint8)(unsafe.Add(a, uint32(C)+2)) = uint8(tQ)
	tR = *(*int32)(unsafe.Add(a, uint32(X)+20))
	tS = *(*int32)(unsafe.Add(a, uint32(tR)+12))
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = tS
	*(*int32)(unsafe.Add(a, uint32(X)+20)) = C
	kl = C
	goto bO
ik:
	m.StepsLeft = b - 1
	tG = Fn2612(m, cd, 16)
	a = m.M
	b = m.StepsLeft
	eR = tG
	goto il
io:
	ki = 1043
	goto ip
iq:
	kt = 0
	goto eN
eL:
	kp = ko
	eS = kn
ir:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a5)+12)) = kp
	m.StepsLeft = b - 1
	tV = Fn3105(m, l0, a5+12)
	a = m.M
	b = m.StepsLeft
	if tV == 0 {
		goto iq
	}
	cg = *(*int32)(unsafe.Add(a, uint32(a5)+12))
	eT = *(*int32)(unsafe.Add(a, uint32(eS)))
	if cg == eT {
		goto is
	}
	tW = *(*int32)(unsafe.Add(a, uint32(eT)+12))
	*(*int32)(unsafe.Add(a, uint32(cg)+12)) = tW
	*(*int32)(unsafe.Add(a, uint32(eS))) = cg
	eU = cg
it:
	kq = eU + 12
	kr = *(*int32)(unsafe.Add(a, uint32(eU)+12))
	if kr != 0 {
		kp = kr
		eS = kq
		goto ir
	}
	ks = kq
	goto eM
is:
	eU = eT
	goto it
iu:
	kB = 0
	goto eJ
eH:
	kx = kw
	eV = kv
iv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a6)+12)) = kx
	m.StepsLeft = b - 1
	tY = Fn3105(m, l0, a6+12)
	a = m.M
	b = m.StepsLeft
	if tY == 0 {
		goto iu
	}
	ch = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	eW = *(*int32)(unsafe.Add(a, uint32(eV)))
	if ch == eW {
		goto iw
	}
	tZ = *(*int32)(unsafe.Add(a, uint32(eW)+12))
	*(*int32)(unsafe.Add(a, uint32(ch)+12)) = tZ
	*(*int32)(unsafe.Add(a, uint32(eV))) = ch
	eX = ch
ix:
	ky = eX + 12
	kz = *(*int32)(unsafe.Add(a, uint32(eX)+12))
	if kz != 0 {
		kx = kz
		eV = ky
		goto iv
	}
	kA = ky
	goto eI
iw:
	eX = eW
	goto ix
aV:
	t2 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if t2 == 0 {
		goto iy
	}
	m.StepsLeft = b - 1
	t3 = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if t3 == 0 {
		eY = 0
		goto aW
	}
iy:
	eY = 1
	goto aW
F:
	kT = e3
	goto ew
aT:
	uE = 1042
	*(*uint16)(unsafe.Add(a, uint32(O))) = uint16(uE)
	uF = int32(*(*uint8)(unsafe.Add(a, uint32(O)+2)))
	kQ = uF & -8
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(kQ)
	B7 = *(*int64)(unsafe.Add(a, uint32(kN)+4))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(O)+4)) = B7
	kR = 1
	uG = *(*int32)(unsafe.Add(a, uint32(l1)))
	uH = int32(*(*uint8)(unsafe.Add(a, uint32(uG)+2)))
	kS = uH&kR | kQ
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(kS)
	uI = *(*int32)(unsafe.Add(a, uint32(l1)))
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(uI)+2)))
	uK = uJ&2 | kS
	*(*uint8)(unsafe.Add(a, uint32(O)+2)) = uint8(uK)
	uL = *(*int32)(unsafe.Add(a, uint32(l1)))
	uM = *(*int32)(unsafe.Add(a, uint32(uL)+12))
	*(*int32)(unsafe.Add(a, uint32(O)+12)) = uM
	*(*int32)(unsafe.Add(a, uint32(l1))) = O
	e3 = kR
	goto F
eu:
	m.StepsLeft = b - 1
	uz = Fn2612(m, cj, 16)
	a = m.M
	b = m.StepsLeft
	e2 = uz
	goto ev
aR:
	uP = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uP == 0 {
		goto iz
	}
	m.StepsLeft = b - 1
	uQ = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if uQ == 0 {
		cl = 0
		goto E
	}
iz:
	uR = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if uR == 0 {
		goto iA
	}
	m.StepsLeft = b - 1
	uS = Fn3105(m, l0, c+24)
	a = m.M
	b = m.StepsLeft
	if uS == 0 {
		cl = 0
		goto E
	}
iA:
	cl = 1
	goto E
aP:
	uV = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if uV == 0 {
		goto iB
	}
	m.StepsLeft = b - 1
	uW = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if uW == 0 {
		e4 = 0
		goto aQ
	}
iB:
	e4 = 1
	goto aQ
iC:
	k1 = 0
	goto el
ej:
	kX = kW
	e5 = kV
iD:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a7)+12)) = kX
	m.StepsLeft = b - 1
	u7 = Fn3105(m, l0, a7+12)
	a = m.M
	b = m.StepsLeft
	if u7 == 0 {
		goto iC
	}
	cm = *(*int32)(unsafe.Add(a, uint32(a7)+12))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)))
	if cm == e6 {
		goto iE
	}
	u8 = *(*int32)(unsafe.Add(a, uint32(e6)+12))
	*(*int32)(unsafe.Add(a, uint32(cm)+12)) = u8
	*(*int32)(unsafe.Add(a, uint32(e5))) = cm
	e7 = cm
iF:
	kY = e7 + 12
	kZ = *(*int32)(unsafe.Add(a, uint32(e7)+12))
	if kZ != 0 {
		kX = kZ
		e5 = kY
		goto iD
	}
	k0 = kY
	goto ek
iE:
	e7 = e6
	goto iF
aN:
	vb = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if vb == 0 {
		goto iG
	}
	m.StepsLeft = b - 1
	vc = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if vc == 0 {
		e8 = 0
		goto aO
	}
iG:
	e8 = 1
	goto aO
iH:
	k9 = 0
	goto eg
ee:
	k5 = k4
	e9 = k3
iI:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a8)+12)) = k5
	m.StepsLeft = b - 1
	ve = Fn3105(m, l0, a8+12)
	a = m.M
	b = m.StepsLeft
	if ve == 0 {
		goto iH
	}
	cn = *(*int32)(unsafe.Add(a, uint32(a8)+12))
	fa = *(*int32)(unsafe.Add(a, uint32(e9)))
	if cn == fa {
		goto iJ
	}
	vf = *(*int32)(unsafe.Add(a, uint32(fa)+12))
	*(*int32)(unsafe.Add(a, uint32(cn)+12)) = vf
	*(*int32)(unsafe.Add(a, uint32(e9))) = cn
	fb = cn
iK:
	k6 = fb + 12
	k7 = *(*int32)(unsafe.Add(a, uint32(fb)+12))
	if k7 != 0 {
		k5 = k7
		e9 = k6
		goto iI
	}
	k8 = k6
	goto ef
iJ:
	fb = fa
	goto iK
aL:
	vi = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if vi == 0 {
		goto iL
	}
	m.StepsLeft = b - 1
	vj = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if vj == 0 {
		fc = 0
		goto aM
	}
iL:
	fc = 1
	goto aM
iM:
	lh = 0
	goto ea
d8:
	ld = lc
	fd = lb
iN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(a9)+12)) = ld
	m.StepsLeft = b - 1
	vn = Fn3105(m, l0, a9+12)
	a = m.M
	b = m.StepsLeft
	if vn == 0 {
		goto iM
	}
	co = *(*int32)(unsafe.Add(a, uint32(a9)+12))
	fe = *(*int32)(unsafe.Add(a, uint32(fd)))
	if co == fe {
		goto iO
	}
	vo = *(*int32)(unsafe.Add(a, uint32(fe)+12))
	*(*int32)(unsafe.Add(a, uint32(co)+12)) = vo
	*(*int32)(unsafe.Add(a, uint32(fd))) = co
	ff = co
iP:
	le = ff + 12
	lf = *(*int32)(unsafe.Add(a, uint32(ff)+12))
	if lf != 0 {
		ld = lf
		fd = le
		goto iN
	}
	lg = le
	goto d9
iO:
	ff = fe
	goto iP
aJ:
	vr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if vr == 0 {
		goto iQ
	}
	m.StepsLeft = b - 1
	vs = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if vs == 0 {
		fg = 0
		goto aK
	}
iQ:
	fg = 1
	goto aK
aH:
	vx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if vx == 0 {
		goto iR
	}
	m.StepsLeft = b - 1
	vy = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if vy == 0 {
		fh = 0
		goto aI
	}
iR:
	fh = 1
	goto aI
iS:
	lp = 0
	goto d3
d1:
	ll = lk
	fi = lj
iT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(ba)+12)) = ll
	m.StepsLeft = b - 1
	vA = Fn3105(m, l0, ba+12)
	a = m.M
	b = m.StepsLeft
	if vA == 0 {
		goto iS
	}
	cp = *(*int32)(unsafe.Add(a, uint32(ba)+12))
	fj = *(*int32)(unsafe.Add(a, uint32(fi)))
	if cp == fj {
		goto iU
	}
	vB = *(*int32)(unsafe.Add(a, uint32(fj)+12))
	*(*int32)(unsafe.Add(a, uint32(cp)+12)) = vB
	*(*int32)(unsafe.Add(a, uint32(fi))) = cp
	fk = cp
iV:
	lm = fk + 12
	ln = *(*int32)(unsafe.Add(a, uint32(fk)+12))
	if ln != 0 {
		ll = ln
		fi = lm
		goto iT
	}
	lo = lm
	goto d2
iU:
	fk = fj
	goto iV
aF:
	vE = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if vE == 0 {
		goto iW
	}
	m.StepsLeft = b - 1
	vF = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if vF == 0 {
		fl = 0
		goto aG
	}
iW:
	fl = 1
	goto aG
aE:
	vK = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if vK == 0 {
		goto iX
	}
	m.StepsLeft = b - 1
	vL = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if vL == 0 {
		cq = 0
		goto D
	}
iX:
	vM = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if vM == 0 {
		goto iY
	}
	m.StepsLeft = b - 1
	vN = Fn3105(m, l0, c+24)
	a = m.M
	b = m.StepsLeft
	if vN == 0 {
		cq = 0
		goto D
	}
iY:
	cq = 1
	goto D
aD:
	vQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if vQ == 0 {
		goto iZ
	}
	m.StepsLeft = b - 1
	vR = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if vR == 0 {
		cr = 0
		goto C
	}
iZ:
	vS = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if vS == 0 {
		goto i0
	}
	m.StepsLeft = b - 1
	vT = Fn3105(m, l0, c+24)
	a = m.M
	b = m.StepsLeft
	if vT == 0 {
		cr = 0
		goto C
	}
i0:
	cr = 1
	goto C
i1:
	lx = 0
	goto dV
dT:
	lt = ls
	fm = lr
i2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bb)+12)) = lt
	m.StepsLeft = b - 1
	vV = Fn3105(m, l0, bb+12)
	a = m.M
	b = m.StepsLeft
	if vV == 0 {
		goto i1
	}
	cs = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(fm)))
	if cs == fn {
		goto i3
	}
	vW = *(*int32)(unsafe.Add(a, uint32(fn)+12))
	*(*int32)(unsafe.Add(a, uint32(cs)+12)) = vW
	*(*int32)(unsafe.Add(a, uint32(fm))) = cs
	fo = cs
i4:
	lu = fo + 12
	lv = *(*int32)(unsafe.Add(a, uint32(fo)+12))
	if lv != 0 {
		lt = lv
		fm = lu
		goto i2
	}
	lw = lu
	goto dU
i3:
	fo = fn
	goto i4
aC:
	v3 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v3 == 0 {
		goto i5
	}
	m.StepsLeft = b - 1
	v4 = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if v4 == 0 {
		ct = 0
		goto B
	}
i5:
	v5 = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if v5 == 0 {
		goto i6
	}
	m.StepsLeft = b - 1
	v6 = Fn3105(m, l0, c+24)
	a = m.M
	b = m.StepsLeft
	if v6 == 0 {
		ct = 0
		goto B
	}
i6:
	ct = 1
	goto B
aA:
	v9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if v9 == 0 {
		goto i7
	}
	m.StepsLeft = b - 1
	wa = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if wa == 0 {
		fp = 0
		goto aB
	}
i7:
	fp = 1
	goto aB
ay:
	we = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if we == 0 {
		goto i8
	}
	m.StepsLeft = b - 1
	wf = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if wf == 0 {
		fq = 0
		goto az
	}
i8:
	fq = 1
	goto az
aw:
	wk = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if wk == 0 {
		goto i9
	}
	m.StepsLeft = b - 1
	wl = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if wl == 0 {
		fr = 0
		goto ax
	}
i9:
	fr = 1
	goto ax
ja:
	lF = 0
	goto dJ
dH:
	lB = lA
	fs = lz
jb:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bc)+12)) = lB
	m.StepsLeft = b - 1
	wn = Fn3105(m, l0, bc+12)
	a = m.M
	b = m.StepsLeft
	if wn == 0 {
		goto ja
	}
	cu = *(*int32)(unsafe.Add(a, uint32(bc)+12))
	ft = *(*int32)(unsafe.Add(a, uint32(fs)))
	if cu == ft {
		goto jc
	}
	wo = *(*int32)(unsafe.Add(a, uint32(ft)+12))
	*(*int32)(unsafe.Add(a, uint32(cu)+12)) = wo
	*(*int32)(unsafe.Add(a, uint32(fs))) = cu
	fu = cu
jd:
	lC = fu + 12
	lD = *(*int32)(unsafe.Add(a, uint32(fu)+12))
	if lD != 0 {
		lB = lD
		fs = lC
		goto jb
	}
	lE = lC
	goto dI
jc:
	fu = ft
	goto jd
au:
	wr = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if wr == 0 {
		goto je
	}
	m.StepsLeft = b - 1
	ws = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if ws == 0 {
		fv = 0
		goto av
	}
je:
	fv = 1
	goto av
at:
	wv = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if wv == 0 {
		goto jf
	}
	m.StepsLeft = b - 1
	ww = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if ww == 0 {
		cv = 0
		goto A
	}
jf:
	wx = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if wx == 0 {
		goto jg
	}
	m.StepsLeft = b - 1
	wy = Fn3105(m, l0, c+24)
	a = m.M
	b = m.StepsLeft
	if wy == 0 {
		cv = 0
		goto A
	}
jg:
	cv = 1
	goto A
aq:
	wI = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if wI == 0 {
		goto jh
	}
	m.StepsLeft = b - 1
	wJ = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if wJ == 0 {
		fw = 0
		goto ar
	}
jh:
	fw = 1
	goto ar
ao:
	wM = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if wM == 0 {
		goto ji
	}
	m.StepsLeft = b - 1
	wN = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if wN == 0 {
		fx = 0
		goto ap
	}
ji:
	fx = 1
	goto ap
am:
	wQ = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if wQ == 0 {
		goto jj
	}
	m.StepsLeft = b - 1
	wR = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if wR == 0 {
		fy = 0
		goto an
	}
jj:
	fy = 1
	goto an
z:
	lS = fD
	goto dv
al:
	w5 = 1036
	*(*uint16)(unsafe.Add(a, uint32(w))) = uint16(w5)
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(w)+2)))
	lO = w6 & -8
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(lO)
	B8 = *(*int64)(unsafe.Add(a, uint32(lK)+4))
	lP = 0
	*(*uint8)(unsafe.Add(a, uint32(w)+20)) = uint8(lP)
	*(*int32)(unsafe.Add(a, uint32(w)+16)) = wY
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = lP
	*(*int64)(unsafe.Add(a, uint32(w)+4)) = B8
	lQ = 1
	w7 = *(*int32)(unsafe.Add(a, uint32(l1)))
	w8 = int32(*(*uint8)(unsafe.Add(a, uint32(w7)+2)))
	lR = w8&lQ | lO
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(lR)
	w9 = *(*int32)(unsafe.Add(a, uint32(l1)))
	xa = int32(*(*uint8)(unsafe.Add(a, uint32(w9)+2)))
	xb = xa&2 | lR
	*(*uint8)(unsafe.Add(a, uint32(w)+2)) = uint8(xb)
	xc = *(*int32)(unsafe.Add(a, uint32(l1)))
	xd = *(*int32)(unsafe.Add(a, uint32(xc)+12))
	*(*int32)(unsafe.Add(a, uint32(w)+12)) = xd
	*(*int32)(unsafe.Add(a, uint32(l1))) = w
	fD = lQ
	goto z
dt:
	m.StepsLeft = b - 1
	w0 = Fn2612(m, cw, 24)
	a = m.M
	b = m.StepsLeft
	fC = w0
	goto du
dg:
	lT = 0
	m.StepsLeft = b - 1
	xh = Fn3105(m, l0, fE+16)
	a = m.M
	b = m.StepsLeft
	if xh == lT {
		cC = lT
		goto y
	}
	lU = *(*int32)(unsafe.Add(a, uint32(l1)))
	xi = *(*int32)(unsafe.Add(a, uint32(lU)+16))
	ar = lU
	as = xi
	goto dh
bP:
	l9 = int32(*(*uint16)(unsafe.Add(a, uint32(l8))))
	if l9&65534 != 1042 {
		cC = 1
		goto y
	}
	cA = *(*int32)(unsafe.Add(a, uint32(fF)+4))
	xA = *(*int32)(unsafe.Add(a, uint32(cA)+32))
	if uint32(xA) <= 15 {
		goto jk
	}
	cB = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	if cB == 0 {
		goto bQ
	}
	fM = *(*int32)(unsafe.Add(a, uint32(cB)+4))
	fN = (0-fM)&7 + fM
	fO = fN + 16
	xC = *(*int32)(unsafe.Add(a, uint32(cB)+8))
	if base.B2i32(uint32(xC) < uint32(fO))|base.B2i32(uint32(fO) < uint32(fM)) != 0 {
		goto bQ
	}
	*(*int32)(unsafe.Add(a, uint32(cB)+4)) = fO
	if fN != 0 {
		P = fN
		goto bR
	}
bQ:
	m.StepsLeft = b - 1
	xD = Fn2611(m, cA, 16)
	a = m.M
	b = m.StepsLeft
	fP = xD
jl:
	if fP != 0 {
		P = fP
		goto bR
	}
	goto dq
jm:
	m.StepsLeft = b - 1
	Fn10874(m, fG, lW)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
dm:
	lY = as
jn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	lZ = *(*int32)(unsafe.Add(a, uint32(lY)+16))
	l2 = int32(*(*uint16)(unsafe.Add(a, uint32(lZ))))
	if l2 == 1118 {
		lY = lZ
		goto jn
	}
	l3 = l2 - 1034
	if 13 < uint32(l3) {
		goto ah
	}
	l4 = 1
	if l4<<(uint(l3)%32)&12055 != 0 {
		fH = l4
		goto ag
	}
	goto ah
dl:
	at = 1
	goto i
dk:
	xm = *(*int32)(unsafe.Add(a, uint32(as)+16))
	at = base.B2i32(xm == 536871024)
	goto i
dj:
	fG = *(*int32)(unsafe.Add(a, uint32(as)+16))
	lW = *(*int32)(unsafe.Add(a, uint32(lV)+4))
	if uint32(lW) <= uint32(fG) {
		goto jm
	}
	xk = *(*int32)(unsafe.Add(a, uint32(lV)))
	lX = xk + fG<<4
	xl = int32(*(*uint8)(unsafe.Add(a, uint32(lX)+8)))
	B9 = *(*int64)(unsafe.Add(a, uint32(lX)))
	at = xl & base.B2i32(B9 == 0)
	goto i
di:
	hr = *(*float64)(unsafe.Add(a, uint32(as)+16))
	if base.F64_eq(hr, float64(0)) == 0 {
		at = base.F64_ne(hr, hr)
		goto i
	}
	at = 1
	goto i
dn:
	xn = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	l8 = xn
	goto bP
aj:
	if at != 0 {
		goto jo
	}
	l5 = 1042
jp:
	*(*uint16)(unsafe.Add(a, uint32(D))) = uint16(l5)
	xs = int32(*(*uint8)(unsafe.Add(a, uint32(D)+2)))
	l6 = xs & -8
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(l6)
	Ca = *(*int64)(unsafe.Add(a, uint32(as)+4))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(D)+4)) = Ca
	xt = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	xu = int32(*(*uint8)(unsafe.Add(a, uint32(xt)+2)))
	l7 = xu&1 | l6
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(l7)
	xv = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	xw = int32(*(*uint8)(unsafe.Add(a, uint32(xv)+2)))
	xx = xw&2 | l7
	*(*uint8)(unsafe.Add(a, uint32(D)+2)) = uint8(xx)
	xy = *(*int32)(unsafe.Add(a, uint32(ar)+16))
	xz = *(*int32)(unsafe.Add(a, uint32(xy)+12))
	*(*int32)(unsafe.Add(a, uint32(D)+12)) = xz
	*(*int32)(unsafe.Add(a, uint32(ar)+16)) = D
	l8 = D
	goto bP
do:
	m.StepsLeft = b - 1
	xp = Fn2612(m, cy, 16)
	a = m.M
	b = m.StepsLeft
	fL = xp
	goto dp
jo:
	l5 = 1043
	goto jp
bR:
	ma = 1042
	if l9 == ma {
		goto jq
	}
	mb = ma
jr:
	*(*uint16)(unsafe.Add(a, uint32(P))) = uint16(mb)
	xE = int32(*(*uint8)(unsafe.Add(a, uint32(P)+2)))
	mc = xE & -8
	*(*uint8)(unsafe.Add(a, uint32(P)+2)) = uint8(mc)
	Cb = *(*int64)(unsafe.Add(a, uint32(ar)+4))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = 0
	*(*int64)(unsafe.Add(a, uint32(P)+4)) = Cb
	xF = *(*int32)(unsafe.Add(a, uint32(l1)))
	xG = int32(*(*uint8)(unsafe.Add(a, uint32(xF)+2)))
	md = 1
	me = xG&md | mc
	*(*uint8)(unsafe.Add(a, uint32(P)+2)) = uint8(me)
	xH = *(*int32)(unsafe.Add(a, uint32(l1)))
	xI = int32(*(*uint8)(unsafe.Add(a, uint32(xH)+2)))
	xJ = xI&2 | me
	*(*uint8)(unsafe.Add(a, uint32(P)+2)) = uint8(xJ)
	xK = *(*int32)(unsafe.Add(a, uint32(l1)))
	xL = *(*int32)(unsafe.Add(a, uint32(xK)+12))
	*(*int32)(unsafe.Add(a, uint32(P)+12)) = xL
	*(*int32)(unsafe.Add(a, uint32(l1))) = P
	cC = md
	goto y
jk:
	m.StepsLeft = b - 1
	xB = Fn2612(m, cA, 16)
	a = m.M
	b = m.StepsLeft
	fP = xB
	goto jl
jq:
	mb = 1043
	goto jr
js:
	mm = 0
	goto c9
c7:
	mi = mh
	fQ = mg
jt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bd)+12)) = mi
	m.StepsLeft = b - 1
	xV = Fn3105(m, l0, bd+12)
	a = m.M
	b = m.StepsLeft
	if xV == 0 {
		goto js
	}
	cD = *(*int32)(unsafe.Add(a, uint32(bd)+12))
	fR = *(*int32)(unsafe.Add(a, uint32(fQ)))
	if cD == fR {
		goto ju
	}
	xW = *(*int32)(unsafe.Add(a, uint32(fR)+12))
	*(*int32)(unsafe.Add(a, uint32(cD)+12)) = xW
	*(*int32)(unsafe.Add(a, uint32(fQ))) = cD
	fS = cD
jv:
	mj = fS + 12
	mk = *(*int32)(unsafe.Add(a, uint32(fS)+12))
	if mk != 0 {
		mi = mk
		fQ = mj
		goto jt
	}
	ml = mj
	goto c8
ju:
	fS = fR
	goto jv
jw:
	mu = 0
	goto c5
c3:
	mq = mp
	fT = mo
jx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(be)+12)) = mq
	m.StepsLeft = b - 1
	xY = Fn3105(m, l0, be+12)
	a = m.M
	b = m.StepsLeft
	if xY == 0 {
		goto jw
	}
	cE = *(*int32)(unsafe.Add(a, uint32(be)+12))
	fU = *(*int32)(unsafe.Add(a, uint32(fT)))
	if cE == fU {
		goto jy
	}
	xZ = *(*int32)(unsafe.Add(a, uint32(fU)+12))
	*(*int32)(unsafe.Add(a, uint32(cE)+12)) = xZ
	*(*int32)(unsafe.Add(a, uint32(fT))) = cE
	fV = cE
jz:
	mr = fV + 12
	ms = *(*int32)(unsafe.Add(a, uint32(fV)+12))
	if ms != 0 {
		mq = ms
		fT = mr
		goto jx
	}
	mt = mr
	goto c4
jy:
	fV = fU
	goto jz
jA:
	mC = 0
	goto c1
cZ:
	my = mx
	fW = mw
jB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bf)+12)) = my
	m.StepsLeft = b - 1
	x1 = Fn3105(m, l0, bf+12)
	a = m.M
	b = m.StepsLeft
	if x1 == 0 {
		goto jA
	}
	cF = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	fX = *(*int32)(unsafe.Add(a, uint32(fW)))
	if cF == fX {
		goto jC
	}
	x2 = *(*int32)(unsafe.Add(a, uint32(fX)+12))
	*(*int32)(unsafe.Add(a, uint32(cF)+12)) = x2
	*(*int32)(unsafe.Add(a, uint32(fW))) = cF
	fY = cF
jD:
	mz = fY + 12
	mA = *(*int32)(unsafe.Add(a, uint32(fY)+12))
	if mA != 0 {
		my = mA
		fW = mz
		goto jB
	}
	mB = mz
	goto c0
jC:
	fY = fX
	goto jD
jE:
	mK = 0
	goto cX
cV:
	mG = mF
	fZ = mE
jF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bg)+12)) = mG
	m.StepsLeft = b - 1
	x4 = Fn3105(m, l0, bg+12)
	a = m.M
	b = m.StepsLeft
	if x4 == 0 {
		goto jE
	}
	cG = *(*int32)(unsafe.Add(a, uint32(bg)+12))
	f0 = *(*int32)(unsafe.Add(a, uint32(fZ)))
	if cG == f0 {
		goto jG
	}
	x5 = *(*int32)(unsafe.Add(a, uint32(f0)+12))
	*(*int32)(unsafe.Add(a, uint32(cG)+12)) = x5
	*(*int32)(unsafe.Add(a, uint32(fZ))) = cG
	f1 = cG
jH:
	mH = f1 + 12
	mI = *(*int32)(unsafe.Add(a, uint32(f1)+12))
	if mI != 0 {
		mG = mI
		fZ = mH
		goto jF
	}
	mJ = mH
	goto cW
jG:
	f1 = f0
	goto jH
jI:
	mS = 0
	goto cT
cR:
	mO = mN
	f2 = mM
jJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bh)+12)) = mO
	m.StepsLeft = b - 1
	x7 = Fn3105(m, l0, bh+12)
	a = m.M
	b = m.StepsLeft
	if x7 == 0 {
		goto jI
	}
	cH = *(*int32)(unsafe.Add(a, uint32(bh)+12))
	f3 = *(*int32)(unsafe.Add(a, uint32(f2)))
	if cH == f3 {
		goto jK
	}
	x8 = *(*int32)(unsafe.Add(a, uint32(f3)+12))
	*(*int32)(unsafe.Add(a, uint32(cH)+12)) = x8
	*(*int32)(unsafe.Add(a, uint32(f2))) = cH
	f4 = cH
jL:
	mP = f4 + 12
	mQ = *(*int32)(unsafe.Add(a, uint32(f4)+12))
	if mQ != 0 {
		mO = mQ
		f2 = mP
		goto jJ
	}
	mR = mP
	goto cS
jK:
	f4 = f3
	goto jL
jM:
	m0 = 0
	goto cP
cN:
	mW = mV
	f5 = mU
jN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bi)+12)) = mW
	m.StepsLeft = b - 1
	ya = Fn3105(m, l0, bi+12)
	a = m.M
	b = m.StepsLeft
	if ya == 0 {
		goto jM
	}
	cI = *(*int32)(unsafe.Add(a, uint32(bi)+12))
	f6 = *(*int32)(unsafe.Add(a, uint32(f5)))
	if cI == f6 {
		goto jO
	}
	yb = *(*int32)(unsafe.Add(a, uint32(f6)+12))
	*(*int32)(unsafe.Add(a, uint32(cI)+12)) = yb
	*(*int32)(unsafe.Add(a, uint32(f5))) = cI
	f7 = cI
jP:
	mX = f7 + 12
	mY = *(*int32)(unsafe.Add(a, uint32(f7)+12))
	if mY != 0 {
		mW = mY
		f5 = mX
		goto jN
	}
	mZ = mX
	goto cO
jO:
	f7 = f6
	goto jP
jQ:
	m8 = 0
	goto cL
cJ:
	m4 = m3
	f8 = m2
jR:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bj)+12)) = m4
	m.StepsLeft = b - 1
	yd = Fn3105(m, l0, bj+12)
	a = m.M
	b = m.StepsLeft
	if yd == 0 {
		goto jQ
	}
	cJ = *(*int32)(unsafe.Add(a, uint32(bj)+12))
	f9 = *(*int32)(unsafe.Add(a, uint32(f8)))
	if cJ == f9 {
		goto jS
	}
	ye = *(*int32)(unsafe.Add(a, uint32(f9)+12))
	*(*int32)(unsafe.Add(a, uint32(cJ)+12)) = ye
	*(*int32)(unsafe.Add(a, uint32(f8))) = cJ
	ga = cJ
jT:
	m5 = ga + 12
	m6 = *(*int32)(unsafe.Add(a, uint32(ga)+12))
	if m6 != 0 {
		m4 = m6
		f8 = m5
		goto jR
	}
	m7 = m5
	goto cK
jS:
	ga = f9
	goto jT
bS:
	aM = 0
	goto h
cC:
	gc = m9
	nb = na
jU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = nb
	m.StepsLeft = b - 1
	yj = Fn3105(m, l0, f+8)
	a = m.M
	b = m.StepsLeft
	if yj == 0 {
		goto bS
	}
	cK = *(*int32)(unsafe.Add(a, uint32(f)+8))
	gd = *(*int32)(unsafe.Add(a, uint32(gc)))
	if cK == gd {
		goto jV
	}
	yk = *(*int32)(unsafe.Add(a, uint32(gd)+12))
	*(*int32)(unsafe.Add(a, uint32(cK)+12)) = yk
	*(*int32)(unsafe.Add(a, uint32(gc))) = cK
	ge = cK
jW:
	nc = ge + 12
	nd = *(*int32)(unsafe.Add(a, uint32(ge)+12))
	if nd != 0 {
		gc = nc
		nb = nd
		goto jU
	}
	ne = nc
	goto cD
jV:
	ge = gd
	goto jW
r:
	if cU != 1036 {
		goto jX
	}
	if bn == 0 {
		bs = cT
		bt = Y
		goto s
	}
	nz = bm
	nA = Y
jY:
	gt = f + 32
	nB = f + 116
	gu = nz
	E = nA
jZ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nC = 0
	*(*uint8)(unsafe.Add(a, uint32(f)+124)) = uint8(nC)
	*(*uint8)(unsafe.Add(a, uint32(f)+8)) = uint8(nC)
	y7 = *(*int32)(unsafe.Add(a, uint32(gu)))
	y8 = *(*int32)(unsafe.Add(a, uint32(E)))
	y9 = *(*int32)(unsafe.Add(a, uint32(y8)+16))
	bp = y7
	x = gu
j0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nD = int32(*(*uint16)(unsafe.Add(a, uint32(bp))))
	if nD != 1034 {
		goto j1
	}
	ay = *(*float64)(unsafe.Add(a, uint32(bp)+16))
	gv = 0
	za = m.G0
	j = za - 48
	m.G0 = j
	if base.B2i32(base.F64_ge(ay, float64(-2.147483648e+09)) == gv)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(ay)&9223372036854775807))|(base.B2i32(base.F64_le(ay, float64(2.147483647e+09)) == gv)|base.F64_ne(ay, base.F64_trunc(ay))) == gv {
		goto j2
	}
	dh = 0
	*(*int64)(unsafe.Add(a, uint32(j)+24)) = dh
	*(*int64)(unsafe.Add(a, uint32(j)+16)) = dh
	*(*int64)(unsafe.Add(a, uint32(j)+8)) = dh
	*(*int64)(unsafe.Add(a, uint32(j))) = dh
	zf = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if zf&1 != 0 {
		goto bT
	}
	m.StepsLeft = b - 1
	zg = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if zg == 0 {
		goto bT
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = 6
	*(*int64)(unsafe.Add(a, _consts[10])) = 94489280506
	zh = 101
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(zh)
	*(*int32)(unsafe.Add(a, _consts[12])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[13])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[14])) = 9
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
bT:
	*(*int64)(unsafe.Add(a, uint32(j)+40)) = 32
	*(*int32)(unsafe.Add(a, uint32(j)+36)) = j
	m.StepsLeft = b - 1
	Fn10886(m, ay, j+36)
	a = m.M
	b = m.StepsLeft
	nK = *(*int32)(unsafe.Add(a, uint32(j)+44))
	zi = *(*int32)(unsafe.Add(a, uint32(j)+36))
	zj = 0
	*(*uint8)(unsafe.Add(a, uint32(nK+zi))) = uint8(zj)
	m.StepsLeft = b - 1
	zk = Fn3173(m, Q, S, j, nK)
	a = m.M
	b = m.StepsLeft
	gy = zk
j3:
	m.G0 = j + 48
	if gy == 0 {
		goto j4
	}
	cW = *(*int32)(unsafe.Add(a, uint32(au)+4))
	zl = *(*int32)(unsafe.Add(a, uint32(cW)+32))
	if uint32(zl) <= 23 {
		goto j5
	}
	cX = *(*int32)(unsafe.Add(a, uint32(cW)+4))
	if cX == 0 {
		goto bU
	}
	gz = *(*int32)(unsafe.Add(a, uint32(cX)+4))
	gA = (0-gz)&7 + gz
	gB = gA + 24
	zn = *(*int32)(unsafe.Add(a, uint32(cX)+8))
	if base.B2i32(uint32(zn) < uint32(gB))|base.B2i32(uint32(gB) < uint32(gz)) != 0 {
		goto bU
	}
	*(*int32)(unsafe.Add(a, uint32(cX)+4)) = gB
	if gA != 0 {
		o = gA
		goto j6
	}
bU:
	m.StepsLeft = b - 1
	zo = Fn2611(m, cW, 24)
	a = m.M
	b = m.StepsLeft
	gC = zo
j7:
	if gC == 0 {
		oi = x
		oj = E
		goto j8
	}
	o = gC
j6:
	zp = 1036
	*(*uint16)(unsafe.Add(a, uint32(o))) = uint16(zp)
	zq = int32(*(*uint8)(unsafe.Add(a, uint32(o)+2)))
	nL = zq & -8
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(nL)
	Cf = *(*int64)(unsafe.Add(a, uint32(bp)+4))
	nM = 0
	*(*uint8)(unsafe.Add(a, uint32(o)+20)) = uint8(nM)
	*(*int32)(unsafe.Add(a, uint32(o)+16)) = gy
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = nM
	*(*int64)(unsafe.Add(a, uint32(o)+4)) = Cf
	zr = *(*int32)(unsafe.Add(a, uint32(x)))
	zs = int32(*(*uint8)(unsafe.Add(a, uint32(zr)+2)))
	nN = zs&1 | nL
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(nN)
	zt = *(*int32)(unsafe.Add(a, uint32(x)))
	zu = int32(*(*uint8)(unsafe.Add(a, uint32(zt)+2)))
	zv = zu&2 | nN
	*(*uint8)(unsafe.Add(a, uint32(o)+2)) = uint8(zv)
	zw = *(*int32)(unsafe.Add(a, uint32(x)))
	zx = *(*int32)(unsafe.Add(a, uint32(zw)+12))
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = zx
	*(*int32)(unsafe.Add(a, uint32(x))) = o
	zy = int32(*(*uint16)(unsafe.Add(a, uint32(o))))
	nO = zy
	gD = o
j9:
	nP = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	if nO&65535 != 1036 {
		bq = x
		nU = gD
		nV = nP
		goto ka
	}
	if nP != 0 {
		goto kb
	}
	cY = 0
	*(*int32)(unsafe.Add(a, uint32(nB))) = cY
	*(*uint8)(unsafe.Add(a, uint32(nB)+4)) = uint8(cY)
	*(*int32)(unsafe.Add(a, uint32(f)+8)) = cY
	gE = 1
	*(*int32)(unsafe.Add(a, uint32(f)+112)) = gE
	*(*int64)(unsafe.Add(a, uint32(f)+24)) = 343597383680
	*(*int32)(unsafe.Add(a, uint32(f)+16)) = 25954156
	*(*int32)(unsafe.Add(a, uint32(f)+12)) = S
	*(*uint8)(unsafe.Add(a, uint32(f)+124)) = uint8(gE)
	*(*int32)(unsafe.Add(a, uint32(f)+20)) = gt
	m.StepsLeft = b - 1
	zz = Fn3185(m, Q, f+8, y9)
	a = m.M
	b = m.StepsLeft
	if zz == cY {
		G = x
		H = gE
		y = E
		goto c
	}
	zA = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	if zA == 0 {
		goto kc
	}
	zB = *(*int32)(unsafe.Add(a, uint32(x)))
	nQ = zB
kd:
	zC = *(*int32)(unsafe.Add(a, uint32(nQ)+16))
	m.StepsLeft = b - 1
	zD = Fn3185(m, Q, f+8, zC)
	a = m.M
	b = m.StepsLeft
	if zD == 0 {
		goto ke
	}
	zE = *(*int32)(unsafe.Add(a, uint32(E)))
	zF = *(*int32)(unsafe.Add(a, uint32(x)))
	zG = *(*int32)(unsafe.Add(a, uint32(zF)+12))
	*(*int32)(unsafe.Add(a, uint32(zE)+12)) = zG
	nR = *(*int32)(unsafe.Add(a, uint32(E)))
	zH = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = zH - 1
	nS = nR + 12
	nT = *(*int32)(unsafe.Add(a, uint32(nR)+12))
	if nT != 0 {
		bp = nT
		x = nS
		goto j0
	}
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	bq = nS
	nU = 0
	nV = zI
ka:
	if nV&255 != 0 {
		goto kf
	}
	c0 = nU
kg:
	n0 = 12
	if c0 == 0 {
		goto kh
	}
	n1 = c0 + 12
	n2 = *(*int32)(unsafe.Add(a, uint32(c0)+12))
	if n2 == 0 {
		goto ki
	}
	br = n2
	F = n1
kj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	n3 = int32(*(*uint16)(unsafe.Add(a, uint32(br))))
	if n3 != 1034 {
		goto kk
	}
	az = *(*float64)(unsafe.Add(a, uint32(br)+16))
	gG = 0
	zP = m.G0
	k = zP - 48
	m.G0 = k
	if base.B2i32(base.F64_ge(az, float64(-2.147483648e+09)) == gG)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(az)&9223372036854775807))|(base.B2i32(base.F64_le(az, float64(2.147483647e+09)) == gG)|base.F64_ne(az, base.F64_trunc(az))) == gG {
		goto kl
	}
	di = 0
	*(*int64)(unsafe.Add(a, uint32(k)+24)) = di
	*(*int64)(unsafe.Add(a, uint32(k)+16)) = di
	*(*int64)(unsafe.Add(a, uint32(k)+8)) = di
	*(*int64)(unsafe.Add(a, uint32(k))) = di
	zU = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if zU&1 != 0 {
		goto bV
	}
	m.StepsLeft = b - 1
	zV = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if zV == 0 {
		goto bV
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = 6
	*(*int64)(unsafe.Add(a, _consts[10])) = 94489280506
	zW = 101
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(zW)
	*(*int32)(unsafe.Add(a, _consts[12])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[13])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[14])) = 9
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
bV:
	*(*int64)(unsafe.Add(a, uint32(k)+40)) = 32
	*(*int32)(unsafe.Add(a, uint32(k)+36)) = k
	m.StepsLeft = b - 1
	Fn10886(m, az, k+36)
	a = m.M
	b = m.StepsLeft
	oa = *(*int32)(unsafe.Add(a, uint32(k)+44))
	zX = *(*int32)(unsafe.Add(a, uint32(k)+36))
	zY = 0
	*(*uint8)(unsafe.Add(a, uint32(oa+zX))) = uint8(zY)
	m.StepsLeft = b - 1
	zZ = Fn3173(m, Q, S, k, oa)
	a = m.M
	b = m.StepsLeft
	gJ = zZ
km:
	m.G0 = k + 48
	if gJ == 0 {
		goto kn
	}
	c2 = *(*int32)(unsafe.Add(a, uint32(au)+4))
	z0 = *(*int32)(unsafe.Add(a, uint32(c2)+32))
	if uint32(z0) <= 23 {
		goto ko
	}
	c3 = *(*int32)(unsafe.Add(a, uint32(c2)+4))
	if c3 == 0 {
		goto bW
	}
	gK = *(*int32)(unsafe.Add(a, uint32(c3)+4))
	gL = (0-gK)&7 + gK
	gM = gL + 24
	z2 = *(*int32)(unsafe.Add(a, uint32(c3)+8))
	if base.B2i32(uint32(z2) < uint32(gM))|base.B2i32(uint32(gM) < uint32(gK)) != 0 {
		goto bW
	}
	*(*int32)(unsafe.Add(a, uint32(c3)+4)) = gM
	if gL != 0 {
		p = gL
		goto bX
	}
bW:
	m.StepsLeft = b - 1
	z3 = Fn2611(m, c2, 24)
	a = m.M
	b = m.StepsLeft
	gN = z3
kp:
	if gN != 0 {
		p = gN
		goto bX
	}
	oi = F
	oj = F
j8:
	ok = 1
	Ae = *(*int32)(unsafe.Add(a, uint32(au)))
	*(*uint8)(unsafe.Add(a, uint32(Ae)+73)) = uint8(ok)
	G = oi
	H = ok
	y = oj
c:
	Af = int32(*(*uint8)(unsafe.Add(a, uint32(f)+124)))
	if Af == 0 {
		goto x
	}
	Ag = *(*int32)(unsafe.Add(a, uint32(f)+112))
	switch Ag - 1 {
	case 0:
		goto kq
	case 1:
		goto kr
	default:
	}
x:
	if H != 0 {
		goto ks
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(G)))
	if Ah != 0 {
		gu = G
		E = y
		goto jZ
	}
kt:
	Ai = *(*int32)(unsafe.Add(a, uint32(y)))
	bs = Ai
	bt = y
	goto s
ku:
	gj = int32(*(*uint16)(unsafe.Add(a, uint32(Z))))
	if ng != 1036 {
		goto kv
	}
	if gj != 1034 {
		goto kw
	}
	bl = 0
	ax = *(*float64)(unsafe.Add(a, uint32(Z)+16))
	yE = m.G0
	i = yE - 48
	m.G0 = i
	if base.B2i32(base.F64_ge(ax, float64(-2.147483648e+09)) == bl)|base.B2i32(9218868437227405311 < uint64(base.I64_reinterpret_f64(ax)&9223372036854775807))|(base.B2i32(base.F64_le(ax, float64(2.147483647e+09)) == bl)|base.F64_ne(ax, base.F64_trunc(ax))) == bl {
		goto kx
	}
	dg = 0
	*(*int64)(unsafe.Add(a, uint32(i)+24)) = dg
	*(*int64)(unsafe.Add(a, uint32(i)+16)) = dg
	*(*int64)(unsafe.Add(a, uint32(i)+8)) = dg
	*(*int64)(unsafe.Add(a, uint32(i))) = dg
	yJ = base.AtomicLoad32_8u(m, int32(25959620), int32(0))
	if yJ&1 != 0 {
		goto bY
	}
	m.StepsLeft = b - 1
	yK = Fn894(m, 25959620)
	a = m.M
	b = m.StepsLeft
	if yK == 0 {
		goto bY
	}
	*(*int64)(unsafe.Add(a, _consts[9])) = 6
	*(*int64)(unsafe.Add(a, _consts[10])) = 94489280506
	yL = 101
	*(*uint8)(unsafe.Add(a, _consts[11])) = uint8(yL)
	*(*int32)(unsafe.Add(a, _consts[12])) = 8554022
	*(*int32)(unsafe.Add(a, _consts[13])) = 8395519
	*(*int32)(unsafe.Add(a, _consts[14])) = 9
	*(*int32)(unsafe.Add(a, _consts[15])) = 0
	m.StepsLeft = b - 1
	Fn895(m, 25959620)
	a = m.M
	b = m.StepsLeft
bY:
	*(*int64)(unsafe.Add(a, uint32(i)+40)) = 32
	*(*int32)(unsafe.Add(a, uint32(i)+36)) = i
	m.StepsLeft = b - 1
	Fn10886(m, ax, i+36)
	a = m.M
	b = m.StepsLeft
	nt = *(*int32)(unsafe.Add(a, uint32(i)+44))
	yM = *(*int32)(unsafe.Add(a, uint32(i)+36))
	yN = 0
	*(*uint8)(unsafe.Add(a, uint32(nt+yM))) = uint8(yN)
	m.StepsLeft = b - 1
	yO = Fn3173(m, Q, S, i, nt)
	a = m.M
	b = m.StepsLeft
	gm = yO
ky:
	m.G0 = i + 48
	if gm == 0 {
		aM = bl
		goto h
	}
	cR = *(*int32)(unsafe.Add(a, uint32(au)+4))
	yP = *(*int32)(unsafe.Add(a, uint32(cR)+32))
	if uint32(yP) <= 23 {
		goto kz
	}
	cS = *(*int32)(unsafe.Add(a, uint32(cR)+4))
	if cS == 0 {
		goto bZ
	}
	gn = *(*int32)(unsafe.Add(a, uint32(cS)+4))
	gp = (0-gn)&7 + gn
	gq = gp + 24
	yR = *(*int32)(unsafe.Add(a, uint32(cS)+8))
	if base.B2i32(uint32(yR) < uint32(gq))|base.B2i32(uint32(gq) < uint32(gn)) != 0 {
		goto bZ
	}
	*(*int32)(unsafe.Add(a, uint32(cS)+4)) = gq
	if gp != 0 {
		n = gp
		goto b0
	}
bZ:
	m.StepsLeft = b - 1
	yS = Fn2611(m, cR, 24)
	a = m.M
	b = m.StepsLeft
	gr = yS
kA:
	if gr != 0 {
		n = gr
		goto b0
	}
	yT = *(*int32)(unsafe.Add(a, uint32(au)))
	yU = 1
	*(*uint8)(unsafe.Add(a, uint32(yT)+73)) = uint8(yU)
	aM = bl
	goto h
cE:
	yl = *(*int32)(unsafe.Add(a, uint32(cL)))
	Z = bk
	cM = cL
	aL = yl
kB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ng = int32(*(*uint16)(unsafe.Add(a, uint32(aL))))
	if ng != 1034 {
		goto ku
	}
	Cc = int64(*(*uint32)(unsafe.Add(a, uint32(aL)+8)))
	Cd = int64(*(*uint32)(unsafe.Add(a, uint32(Z)+4)))
	BH = *(*float64)(unsafe.Add(a, uint32(aL)+16))
	BI = *(*float64)(unsafe.Add(a, uint32(Z)+16))
	cN = *(*int32)(unsafe.Add(a, uint32(au)+4))
	ym = *(*int32)(unsafe.Add(a, uint32(cN)+32))
	if uint32(ym) <= 31 {
		goto kC
	}
	cO = *(*int32)(unsafe.Add(a, uint32(cN)+4))
	if cO == 0 {
		goto b1
	}
	gf = *(*int32)(unsafe.Add(a, uint32(cO)+4))
	gg = (0-gf)&7 + gf
	gh = gg + 32
	yo = *(*int32)(unsafe.Add(a, uint32(cO)+8))
	if base.B2i32(uint32(yo) < uint32(gh))|base.B2i32(uint32(gh) < uint32(gf)) != 0 {
		goto b1
	}
	*(*int32)(unsafe.Add(a, uint32(cO)+4)) = gh
	if gg != 0 {
		s = gg
		goto b2
	}
b1:
	m.StepsLeft = b - 1
	yp = Fn2611(m, cN, 32)
	a = m.M
	b = m.StepsLeft
	gi = yp
kD:
	if gi != 0 {
		s = gi
		goto b2
	}
	yq = *(*int32)(unsafe.Add(a, uint32(au)))
	yr = 1
	*(*uint8)(unsafe.Add(a, uint32(yq)+73)) = uint8(yr)
	aM = 0
	goto h
kE:
	bs = cP
	bt = Y
	goto s
b2:
	ys = 1034
	*(*uint16)(unsafe.Add(a, uint32(s))) = uint16(ys)
	nh = 0
	*(*int32)(unsafe.Add(a, uint32(s)+24)) = nh
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = nh
	*(*float64)(unsafe.Add(a, uint32(s)+16)) = base.F64_add(BI, BH)
	yt = int32(*(*uint8)(unsafe.Add(a, uint32(s)+2)))
	ni = yt & -8
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(ni)
	*(*int64)(unsafe.Add(a, uint32(s)+4)) = Cc<<32 | Cd
	yu = *(*int32)(unsafe.Add(a, uint32(r)+16))
	yv = int32(*(*uint8)(unsafe.Add(a, uint32(yu)+2)))
	nj = 1
	nk = yv&nj | ni
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(nk)
	yw = *(*int32)(unsafe.Add(a, uint32(r)+16))
	yx = int32(*(*uint8)(unsafe.Add(a, uint32(yw)+2)))
	yy = yx&2 | nk
	*(*uint8)(unsafe.Add(a, uint32(s)+2)) = uint8(yy)
	yz = *(*int32)(unsafe.Add(a, uint32(r)+16))
	yA = *(*int32)(unsafe.Add(a, uint32(yz)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = yA
	*(*int32)(unsafe.Add(a, uint32(r)+16)) = s
	yB = *(*int32)(unsafe.Add(a, uint32(cM)))
	yC = *(*int32)(unsafe.Add(a, uint32(yB)+12))
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = yC
	yD = *(*int32)(unsafe.Add(a, uint32(r)+24))
	*(*int32)(unsafe.Add(a, uint32(r)+24)) = yD - nj
	cP = *(*int32)(unsafe.Add(a, uint32(r)+16))
	nl = *(*int32)(unsafe.Add(a, uint32(cP)+12))
	if nl != 0 {
		Z = cP
		cM = cP + 12
		aL = nl
		goto kB
	}
	goto kE
kC:
	m.StepsLeft = b - 1
	yn = Fn2612(m, cN, 32)
	a = m.M
	b = m.StepsLeft
	gi = yn
	goto kD
kv:
	bm = cM
	cT = Z
	cU = gj
	bn = aL
	goto r
kw:
	bm = cM
	cT = Z
	cU = gj
	bn = aL
	goto r
kx:
	nn = 0
	*(*int32)(unsafe.Add(a, uint32(i)+8)) = nn
	*(*int64)(unsafe.Add(a, uint32(i))) = 0
	gk = base.I32_trunc_sat_f64_s(ax)
	if gk < nn {
		goto kF
	}
	gl = i
	cQ = gk
kG:
	no = i + 12
	np = no - gl
	if np <= 9 {
		goto kH
	}
kI:
	m.StepsLeft = b - 1
	yH = Fn622(m, gl, cQ)
	a = m.M
	b = m.StepsLeft
	ns = yH
kJ:
	m.StepsLeft = b - 1
	yI = Fn3173(m, Q, S, i, ns-i)
	a = m.M
	b = m.StepsLeft
	gm = yI
	goto ky
kF:
	yF = 45
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(yF)
	gl = i | 1
	cQ = 0 - gk
	goto kG
kH:
	nq = 1
	nr = int32(uint32((32-base.I32_clz(cQ|nq))*1233) >> 12)
	yG = *(*int32)(unsafe.Add(a, uint32(nr<<2)+uint32(_consts[16])))
	if np < nr-base.B2i32(uint32(cQ) < uint32(yG))+nq {
		ns = no
		goto kJ
	}
	goto kI
b0:
	yV = 1036
	*(*uint16)(unsafe.Add(a, uint32(n))) = uint16(yV)
	yW = int32(*(*uint8)(unsafe.Add(a, uint32(n)+2)))
	nu = yW & -8
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(nu)
	Ce = *(*int64)(unsafe.Add(a, uint32(Z)+4))
	nv = 0
	*(*uint8)(unsafe.Add(a, uint32(n)+20)) = uint8(nv)
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = gm
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = nv
	*(*int64)(unsafe.Add(a, uint32(n)+4)) = Ce
	yX = *(*int32)(unsafe.Add(a, uint32(Y)))
	yY = int32(*(*uint8)(unsafe.Add(a, uint32(yX)+2)))
	nw = yY&1 | nu
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(nw)
	yZ = *(*int32)(unsafe.Add(a, uint32(Y)))
	y0 = int32(*(*uint8)(unsafe.Add(a, uint32(yZ)+2)))
	y1 = y0&2 | nw
	*(*uint8)(unsafe.Add(a, uint32(n)+2)) = uint8(y1)
	y2 = *(*int32)(unsafe.Add(a, uint32(Y)))
	y3 = *(*int32)(unsafe.Add(a, uint32(y2)+12))
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = y3
	*(*int32)(unsafe.Add(a, uint32(Y))) = n
	y4 = *(*int32)(unsafe.Add(a, uint32(n)+12))
	y5 = int32(*(*uint16)(unsafe.Add(a, uint32(n))))
	bm = n + 12
	cT = n
	cU = y5
	bn = y4
	goto r
kz:
	m.StepsLeft = b - 1
	yQ = Fn2612(m, cR, 24)
	a = m.M
	b = m.StepsLeft
	gr = yQ
	goto kA
jX:
	gs = bm
	bo = bn
kK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nx = *(*int32)(unsafe.Add(a, uint32(bo)+12))
	if nx == 0 {
		goto kL
	}
	ny = bo + 12
	y6 = int32(*(*uint16)(unsafe.Add(a, uint32(bo))))
	if y6 != 1036 {
		gs = ny
		bo = nx
		goto kK
	}
	nz = ny
	nA = gs
	goto jY
kL:
	bs = bo
	bt = gs
	goto s
kc:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
j1:
	nO = nD
	gD = bp
	goto j9
j2:
	nE = 0
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = nE
	*(*int64)(unsafe.Add(a, uint32(j))) = 0
	gw = base.I32_trunc_sat_f64_s(ay)
	if gw < nE {
		goto kM
	}
	gx = j
	cV = gw
kN:
	nF = j + 12
	nG = nF - gx
	if nG <= 9 {
		goto kO
	}
kP:
	m.StepsLeft = b - 1
	zd = Fn622(m, gx, cV)
	a = m.M
	b = m.StepsLeft
	nJ = zd
kQ:
	m.StepsLeft = b - 1
	ze = Fn3173(m, Q, S, j, nJ-j)
	a = m.M
	b = m.StepsLeft
	gy = ze
	goto j3
kM:
	zb = 45
	*(*uint8)(unsafe.Add(a, uint32(j))) = uint8(zb)
	gx = j | 1
	cV = 0 - gw
	goto kN
kO:
	nH = 1
	nI = int32(uint32((32-base.I32_clz(cV|nH))*1233) >> 12)
	zc = *(*int32)(unsafe.Add(a, uint32(nI<<2)+uint32(_consts[16])))
	if nG < nI-base.B2i32(uint32(cV) < uint32(zc))+nH {
		nJ = nF
		goto kQ
	}
	goto kP
j4:
	G = x
	H = 1
	y = E
	goto c
j5:
	m.StepsLeft = b - 1
	zm = Fn2612(m, cW, 24)
	a = m.M
	b = m.StepsLeft
	gC = zm
	goto j7
kb:
	nQ = gD
	goto kd
ke:
	G = x
	H = 1
	y = E
	goto c
kf:
	nW = *(*int32)(unsafe.Add(a, uint32(f)+24))
	cZ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+120)))
	if nW == cZ {
		nZ = 536871024
		goto b3
	}
	nX = nW - cZ
	nY = *(*int32)(unsafe.Add(a, uint32(f)+20))
	zJ = *(*int32)(unsafe.Add(a, uint32(f)+112))
	if zJ == 1 {
		goto kR
	}
	m.StepsLeft = b - 1
	zL = Fn3179(m, Q, S, nY+cZ<<1, nX)
	a = m.M
	b = m.StepsLeft
	gF = zL
kS:
	zM = int32(*(*uint8)(unsafe.Add(a, uint32(f)+120)))
	*(*int32)(unsafe.Add(a, uint32(f)+24)) = zM
	if gF != 0 {
		nZ = gF
		goto b3
	}
	G = bq
	H = 1
	y = E
	goto c
b3:
	zN = *(*int32)(unsafe.Add(a, uint32(E)))
	*(*int32)(unsafe.Add(a, uint32(zN)+16)) = nZ
	zO = *(*int32)(unsafe.Add(a, uint32(bq)))
	c0 = zO
	goto kg
kR:
	m.StepsLeft = b - 1
	zK = Fn3173(m, Q, S, cZ+nY, nX)
	a = m.M
	b = m.StepsLeft
	gF = zK
	goto kS
kh:
	G = bq
	H = n0
	y = E
	goto c
ki:
	G = n1
	H = n0
	y = bq
	goto c
kT:
	G = c4
	H = og
	y = F
	goto c
b4:
	c4 = of + 12
	og = 0
	if oe == 1036 {
		G = c4
		H = og
		y = F
		goto c
	}
	oh = *(*int32)(unsafe.Add(a, uint32(c4)))
	if oh != 0 {
		br = oh
		F = c4
		goto kj
	}
	goto kT
kk:
	oe = n3
	of = br
	goto b4
kl:
	n4 = 0
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = n4
	*(*int64)(unsafe.Add(a, uint32(k))) = 0
	gH = base.I32_trunc_sat_f64_s(az)
	if gH < n4 {
		goto kU
	}
	gI = k
	c1 = gH
kV:
	n5 = k + 12
	n6 = n5 - gI
	if n6 <= 9 {
		goto kW
	}
kX:
	m.StepsLeft = b - 1
	zS = Fn622(m, gI, c1)
	a = m.M
	b = m.StepsLeft
	n9 = zS
kY:
	m.StepsLeft = b - 1
	zT = Fn3173(m, Q, S, k, n9-k)
	a = m.M
	b = m.StepsLeft
	gJ = zT
	goto km
kU:
	zQ = 45
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(zQ)
	gI = k | 1
	c1 = 0 - gH
	goto kV
kW:
	n7 = 1
	n8 = int32(uint32((32-base.I32_clz(c1|n7))*1233) >> 12)
	zR = *(*int32)(unsafe.Add(a, uint32(n8<<2)+uint32(_consts[16])))
	if n6 < n8-base.B2i32(uint32(c1) < uint32(zR))+n7 {
		n9 = n5
		goto kY
	}
	goto kX
kn:
	G = F
	H = 1
	y = F
	goto c
bX:
	z4 = 1036
	*(*uint16)(unsafe.Add(a, uint32(p))) = uint16(z4)
	z5 = int32(*(*uint8)(unsafe.Add(a, uint32(p)+2)))
	ob = z5 & -8
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(ob)
	Cg = *(*int64)(unsafe.Add(a, uint32(br)+4))
	oc = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(oc)
	*(*int32)(unsafe.Add(a, uint32(p)+16)) = gJ
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = oc
	*(*int64)(unsafe.Add(a, uint32(p)+4)) = Cg
	z6 = *(*int32)(unsafe.Add(a, uint32(F)))
	z7 = int32(*(*uint8)(unsafe.Add(a, uint32(z6)+2)))
	od = z7&1 | ob
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(od)
	z8 = *(*int32)(unsafe.Add(a, uint32(F)))
	z9 = int32(*(*uint8)(unsafe.Add(a, uint32(z8)+2)))
	Aa = z9&2 | od
	*(*uint8)(unsafe.Add(a, uint32(p)+2)) = uint8(Aa)
	Ab = *(*int32)(unsafe.Add(a, uint32(F)))
	Ac = *(*int32)(unsafe.Add(a, uint32(Ab)+12))
	*(*int32)(unsafe.Add(a, uint32(p)+12)) = Ac
	*(*int32)(unsafe.Add(a, uint32(F))) = p
	Ad = int32(*(*uint16)(unsafe.Add(a, uint32(p))))
	oe = Ad
	of = p
	goto b4
ko:
	m.StepsLeft = b - 1
	z1 = Fn2612(m, c2, 24)
	a = m.M
	b = m.StepsLeft
	gN = z1
	goto kp
b5:
	m.StepsLeft = b - 1
	Fn1062(m, on)
	a = m.M
	b = m.StepsLeft
	goto x
kr:
	om = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if om == gt {
		goto x
	}
	on = om
	goto b5
kq:
	ol = *(*int32)(unsafe.Add(a, uint32(f)+20))
	if ol != gt {
		on = ol
		goto b5
	}
	goto x
ks:
	if H == 12 {
		goto kt
	}
	goto bS
kZ:
	aw = 0
	goto f
cr:
	os = or
	gQ = oq
k0:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bu)+12)) = os
	m.StepsLeft = b - 1
	Ar = Fn3105(m, l0, bu+12)
	a = m.M
	b = m.StepsLeft
	if Ar == 0 {
		goto kZ
	}
	c5 = *(*int32)(unsafe.Add(a, uint32(bu)+12))
	gR = *(*int32)(unsafe.Add(a, uint32(gQ)))
	if c5 == gR {
		goto k1
	}
	As = *(*int32)(unsafe.Add(a, uint32(gR)+12))
	*(*int32)(unsafe.Add(a, uint32(c5)+12)) = As
	*(*int32)(unsafe.Add(a, uint32(gQ))) = c5
	gS = c5
k2:
	ot = gS + 12
	ou = *(*int32)(unsafe.Add(a, uint32(gS)+12))
	if ou != 0 {
		os = ou
		gQ = ot
		goto k0
	}
	ov = ot
	goto cs
k1:
	gS = gR
	goto k2
ct:
	ox = *(*int32)(unsafe.Add(a, uint32(l0)+4))
	bw = ow
	bx = gT
k3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	At = int32(*(*uint16)(unsafe.Add(a, uint32(bw))))
	if At != 1036 {
		goto k4
	}
	z = *(*int32)(unsafe.Add(a, uint32(bw)+16))
	Au = m.G0
	by = Au - 16
	m.G0 = by
	if z&-268435456 == 268435456 {
		goto k5
	}
	gW = z & -268238848
	if gW != 537001984 {
		goto k6
	}
	bz = int32(uint32(z) >> 6)
	oE = bz & 255
	if uint32(oE) <= 9 {
		goto k7
	}
	if uint32(oE) <= 35 {
		c7 = bz + 87
		goto J
	}
	oF = bz & 255
	if uint32(oF) <= 61 {
		c7 = bz + 29
		goto J
	}
	if oF == 62 {
		goto k8
	}
	oG = 95
k9:
	c7 = oG
J:
	*(*uint8)(unsafe.Add(a, uint32(by)+14)) = uint8(c7)
	av = z & 63
	if uint32(av) <= 9 {
		goto la
	}
	if uint32(av) <= 35 {
		c8 = av + 87
		goto K
	}
	if uint32(av) <= 61 {
		c8 = av + 29
		goto K
	}
	if av == 62 {
		goto lb
	}
	oH = 95
lc:
	c8 = oH
K:
	*(*uint8)(unsafe.Add(a, uint32(by)+15)) = uint8(c8)
	m.StepsLeft = b - 1
	BM = Fn1801(m, by+14, 2)
	a = m.M
	b = m.StepsLeft
	U = BM
d:
	m.G0 = by + 16
	c9 = *(*int32)(unsafe.Add(a, uint32(c6)+4))
	AA = *(*int32)(unsafe.Add(a, uint32(c9)+32))
	if uint32(AA) <= 31 {
		goto ld
	}
	da = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	if da == 0 {
		goto b6
	}
	gX = *(*int32)(unsafe.Add(a, uint32(da)+4))
	gY = (0-gX)&7 + gX
	gZ = gY + 32
	AC = *(*int32)(unsafe.Add(a, uint32(da)+8))
	if base.B2i32(uint32(AC) < uint32(gZ))|base.B2i32(uint32(gZ) < uint32(gX)) != 0 {
		goto b6
	}
	*(*int32)(unsafe.Add(a, uint32(da)+4)) = gZ
	if gY != 0 {
		t = gY
		goto b7
	}
b6:
	m.StepsLeft = b - 1
	AD = Fn2611(m, c9, 32)
	a = m.M
	b = m.StepsLeft
	g0 = AD
le:
	if g0 != 0 {
		t = g0
		goto b7
	}
	AE = *(*int32)(unsafe.Add(a, uint32(c6)))
	AF = 1
	*(*uint8)(unsafe.Add(a, uint32(AE)+73)) = uint8(AF)
	aw = 0
	goto f
lf:
	oN = oL
	goto cu
b8:
	oL = g1 + 12
	oM = *(*int32)(unsafe.Add(a, uint32(g1)+12))
	if oM != 0 {
		bw = oM
		bx = oL
		goto k3
	}
	goto lf
k4:
	g1 = bw
	goto b8
lg:
	m.StepsLeft = b - 1
	Fn10874(m, gU, oy)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
k5:
	gU = z & 268435455
	oy = *(*int32)(unsafe.Add(a, uint32(ox)+36))
	if uint32(oy) <= uint32(gU) {
		goto lg
	}
	Av = *(*int32)(unsafe.Add(a, uint32(ox)+32))
	gV = *(*int32)(unsafe.Add(a, uint32(Av+gU<<2)))
	oz = gV + 12
	oA = *(*int32)(unsafe.Add(a, uint32(gV)+4))
	Aw = int32(*(*uint8)(unsafe.Add(a, uint32(gV)+8)))
	if Aw&1 != 0 {
		m.StepsLeft = b - 1
		BK = Fn1803(m, oz, oA)
		a = m.M
		b = m.StepsLeft
		U = BK
		goto d
	}
	m.StepsLeft = b - 1
	BJ = Fn1801(m, oz, oA)
	a = m.M
	b = m.StepsLeft
	U = BJ
	goto d
lh:
	U = base.F64_convert_i32_u(z & 255)
	goto d
k6:
	if gW != 536936448 {
		goto li
	}
	oC = 255
	oD = 48
	if uint32((z-oD)&oC) <= 9 {
		U = base.F64_convert_i32_u(z&oC - oD)
		goto d
	}
	if 0 <= base.I32_extend8_s(z) {
		goto lj
	}
	if z&255 != 160 {
		goto b9
	}
	U = float64(0)
	goto d
li:
	if gW != 536870912 {
		goto lh
	}
	oB = z & 65535 * 12
	Ax = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[17])))
	Ay = *(*int32)(unsafe.Add(a, uint32(oB)+uint32(_consts[18])))
	m.StepsLeft = b - 1
	BL = Fn1801(m, Ax, Ay)
	a = m.M
	b = m.StepsLeft
	U = BL
	goto d
b9:
	U = math.Float64frombits(uint64(0x7ff8000000000000))
	goto d
lj:
	Az = int32(*(*uint8)(unsafe.Add(a, uint32(z&127)+uint32(_consts[19]))))
	if Az == 0 {
		goto b9
	}
	U = float64(0)
	goto d
k7:
	c7 = bz | 48
	goto J
k8:
	oG = 36
	goto k9
la:
	c8 = av | 48
	goto K
lb:
	oH = 36
	goto lc
b7:
	AG = 1034
	*(*uint16)(unsafe.Add(a, uint32(t))) = uint16(AG)
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(t)+2)))
	oI = AH & -8
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(oI)
	Ch = *(*int64)(unsafe.Add(a, uint32(bw)+4))
	oJ = 0
	*(*int32)(unsafe.Add(a, uint32(t)+24)) = oJ
	*(*float64)(unsafe.Add(a, uint32(t)+16)) = U
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = oJ
	*(*int64)(unsafe.Add(a, uint32(t)+4)) = Ch
	AI = *(*int32)(unsafe.Add(a, uint32(bx)))
	AJ = int32(*(*uint8)(unsafe.Add(a, uint32(AI)+2)))
	oK = AJ&1 | oI
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(oK)
	AK = *(*int32)(unsafe.Add(a, uint32(bx)))
	AL = int32(*(*uint8)(unsafe.Add(a, uint32(AK)+2)))
	AM = AL&2 | oK
	*(*uint8)(unsafe.Add(a, uint32(t)+2)) = uint8(AM)
	AN = *(*int32)(unsafe.Add(a, uint32(bx)))
	AO = *(*int32)(unsafe.Add(a, uint32(AN)+12))
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = AO
	*(*int32)(unsafe.Add(a, uint32(bx))) = t
	g1 = t
	goto b8
ld:
	m.StepsLeft = b - 1
	AB = Fn2612(m, c9, 32)
	a = m.M
	b = m.StepsLeft
	g0 = AB
	goto le
af:
	AY = 1034
	*(*uint16)(unsafe.Add(a, uint32(A))) = uint16(AY)
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(A)+2)))
	oP = AZ & -8
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(oP)
	Ci = *(*int64)(unsafe.Add(a, uint32(bv)+4))
	oQ = 0
	*(*int32)(unsafe.Add(a, uint32(A)+24)) = oQ
	m.StepsLeft = b - 1
	BP = Fn1677(m, BO, BN)
	a = m.M
	b = m.StepsLeft
	*(*float64)(unsafe.Add(a, uint32(A)+16)) = BP
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = oQ
	*(*int64)(unsafe.Add(a, uint32(A)+4)) = Ci
	oR = 1
	A0 = *(*int32)(unsafe.Add(a, uint32(l1)))
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(A0)+2)))
	oS = A1&oR | oP
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(oS)
	A2 = *(*int32)(unsafe.Add(a, uint32(l1)))
	A3 = int32(*(*uint8)(unsafe.Add(a, uint32(A2)+2)))
	A4 = A3&2 | oS
	*(*uint8)(unsafe.Add(a, uint32(A)+2)) = uint8(A4)
	A5 = *(*int32)(unsafe.Add(a, uint32(l1)))
	A6 = *(*int32)(unsafe.Add(a, uint32(A5)+12))
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = A6
	*(*int32)(unsafe.Add(a, uint32(l1))) = A
	aw = oR
	goto f
cv:
	m.StepsLeft = b - 1
	AT = Fn2612(m, db, 32)
	a = m.M
	b = m.StepsLeft
	g7 = AT
	goto cw
ac:
	A9 = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if A9 == 0 {
		goto lk
	}
	m.StepsLeft = b - 1
	Ba = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if Ba == 0 {
		g8 = 0
		goto ad
	}
lk:
	g8 = 1
	goto ad
aa:
	Bd = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Bd == 0 {
		goto ll
	}
	m.StepsLeft = b - 1
	Be = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if Be == 0 {
		g9 = 0
		goto ab
	}
ll:
	g9 = 1
	goto ab
Y:
	Bh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Bh == 0 {
		goto lm
	}
	m.StepsLeft = b - 1
	Bi = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if Bi == 0 {
		ha = 0
		goto Z
	}
lm:
	ha = 1
	goto Z
W:
	Bl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Bl == 0 {
		goto ln
	}
	m.StepsLeft = b - 1
	Bm = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if Bm == 0 {
		hb = 0
		goto X
	}
ln:
	hb = 1
	goto X
U:
	Bp = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Bp == 0 {
		goto lo
	}
	m.StepsLeft = b - 1
	Bq = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if Bq == 0 {
		hc = 0
		goto V
	}
lo:
	hc = 1
	goto V
S:
	Bt = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Bt == 0 {
		goto lp
	}
	m.StepsLeft = b - 1
	Bu = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if Bu == 0 {
		hd = 0
		goto T
	}
lp:
	hd = 1
	goto T
Q:
	Bx = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if Bx == 0 {
		goto lq
	}
	m.StepsLeft = b - 1
	By = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if By == 0 {
		he = 0
		goto R
	}
lq:
	he = 1
	goto R
O:
	BB = *(*int32)(unsafe.Add(a, uint32(c)+20))
	if BB == 0 {
		goto lr
	}
	m.StepsLeft = b - 1
	BC = Fn3105(m, l0, c+20)
	a = m.M
	b = m.StepsLeft
	if BC == 0 {
		hf = 0
		goto P
	}
lr:
	hf = 1
	goto P
ls:
	o0 = 0
	goto cg
ce:
	oW = oV
	hg = oU
lt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	*(*int32)(unsafe.Add(a, uint32(bA)+12)) = oW
	m.StepsLeft = b - 1
	BE = Fn3105(m, l0, bA+12)
	a = m.M
	b = m.StepsLeft
	if BE == 0 {
		goto ls
	}
	dd = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	hh = *(*int32)(unsafe.Add(a, uint32(hg)))
	if dd == hh {
		goto lu
	}
	BF = *(*int32)(unsafe.Add(a, uint32(hh)+12))
	*(*int32)(unsafe.Add(a, uint32(dd)+12)) = BF
	*(*int32)(unsafe.Add(a, uint32(hg))) = dd
	hi = dd
lv:
	oX = hi + 12
	oY = *(*int32)(unsafe.Add(a, uint32(hi)+12))
	if oY != 0 {
		oW = oY
		hg = oX
		goto lt
	}
	oZ = oX
	goto cf
lu:
	hi = hh
	goto lv
cb:
	BG = *(*int32)(unsafe.Add(a, uint32(hj)+104))
	*(*int32)(unsafe.Add(a, uint32(hj)+104)) = BG - 1
	goto cc
}
func Fn3442(m *base.Module, l0 int32, l1 int32, l2 int32) {
	var dG uint32
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var dH, rC, dI, aq, rD, ho, dJ, dK, dL, rE, ar, dM, rF, be, ci, hp int32
	var rG, q, p, rH, l, bf, r, ag, U, hq, hr, hs, rI, rJ, rK, rL int32
	var rM, rN, rO, rP, dN, ht, hu, rQ, rR, cj, ck, hv, hw, rS, as, V int32
	var cl, hx, dO, rT, rU, rV, rW, rX, rY, rZ, r0, r1, hy, dP, hz, bg int32
	var r2, r3, s, r4, bh, hA, dQ, hB, cm, hC, hD, hE, hF, dR, hG, hH int32
	var hI, r5, hJ, hK, hL, hM, hN, dS, dT, dU, hO, r6, hP, hQ, hR, dV int32
	var dW, hS, r7, r8, hT, hU, r9, sa, cn, sb, hV, sc, at, au, hW, dX int32
	var sd, se, sf, sg, sh, si, sj, sk, sl, hX, dY, hY, bi, sm, sn, t int32
	var so, bj, hZ, dZ, h0, co, h1, h2, h3, h4, d0, h5, h6, h7, sp, h8 int32
	var h9, ia, ib, ic, d1, d2, d3, id, sq, ie, ig, ih, d4, d5, ii, sr int32
	var ss, ij, ik, st, su, cp, sv, sw, il, av, aw, im, d6, sx, sy, sz int32
	var sA, sB, sC, sD, sE, sF, in, d7, io, bk, sG, sH, u, sI, bl, ip int32
	var d8, iq, cq, ir, is, it, iu, d9, iv, iw, ix, sJ, iy, iz, iA, iB int32
	var iC, ea, eb, ec, iD, sK, iE, iF, iG, ed, ee, iH, sL, sM, iI, iJ int32
	var sN, sO, cr, sP, sQ, iK, ax, iL, sR, c, ah, bm, ef, sS, N, eg int32
	var eh, ai, ay, iM, bn, sT, sU, v, sV, bo, iN, ei, iO, cs, iP, iQ int32
	var iR, iS, ej, iT, iU, iV, sW, iW, iX, iY, iZ, i0, ek, el, em, i1 int32
	var sX, i2, i3, i4, en, eo, i5, sY, sZ, i6, i7, s0, s1, ct, s2, w int32
	var cu, s3, ep, s4, s5, s6, s7, s8, s9, ta, tb, tc, az, td, aA, i8 int32
	var te, i9, cv, ja, tf, eq, jb, tg, jc, jd, je, th, er, jf, ti, jg int32
	var jh, tj, tk, tl, tm, tn, bp, to, tp, x, tq, bq, ji, es, jj, cw int32
	var jk, jl, jm, jn, et, jo, jp, jq, tr, jr, js, jt, ju, jv, eu, ev int32
	var ew, jw, ts, jx, jy, jz, ex, ey, jA, tt, tu, jB, jC, tv, tw, cx int32
	var tx, ty, tz, jD, jE, ez, eA, cy, jF, jG, jH, jI, cz, jJ, jK, jL int32
	var tA, aB, W, cA, jM, eB, tB, tC, tD, tE, tF, tG, tH, tI, tJ, jN int32
	var eC, jO, br, tK, tL, y, tM, bs, jP, eD, jQ, cB, jR, jS, jT, jU int32
	var eE, jV, jW, jX, tN, jY, jZ, j0, j1, j2, eF, eG, eH, j3, tO, j4 int32
	var j5, j6, eI, eJ, j7, tP, tQ, j8, j9, tR, tS, cC, tT, ka, tU, kb int32
	var eK, aj, tV, cD, bt, eL, kc, tW, bu, cE, tX, cF, tY, kd, ke, eM int32
	var aC, tZ, t0, t1, t2, t3, t4, e, j, eN, t5, t6, eO, kf, eP, eQ int32
	var kg, kh, ki, t7, t8, t9, ua, ub, uc, ud, kj, kk, kl, km, bv, aD int32
	var eR, kn, bw, ue, uf, z, ug, bx, ko, eS, kp, cG, kq, kr, ks, kt int32
	var eT, ku, kv, kw, uh, kx, ky, kz, kA, kB, eU, eV, eW, kC, ui, kD int32
	var kE, kF, eX, eY, kG, uj, uk, kH, kI, ul, um, cH, un, aE, aF, kJ int32
	var uo, kK, cI, kL, up, eZ, kM, uq, kN, kO, kP, ur, e0, kQ, us, kR int32
	var kS, ut, uu, uv, uw, ux, kT, kU, kV, aG, kW, uy, uz, e1, kX, uA int32
	var by, aH, e2, kY, bz, uB, uC, A, uD, bA, kZ, e3, k0, cJ, k1, k2 int32
	var k3, k4, e4, k5, k6, k7, uE, k8, k9, la, lb, lc, e5, e6, e7, ld int32
	var uF, le, lf, lg, e8, e9, lh, uG, uH, li, lj, uI, uJ, cK, uK, aI int32
	var aJ, lk, uL, ll, cL, lm, uM, fa, ln, uN, lo, lp, lq, uO, fb, lr int32
	var uP, ls, lt, uQ, uR, uS, uT, uU, lu, lv, uV, lw, fc, lx, aK, aL int32
	var cM, ly, fd, uW, uX, uY, uZ, u0, u1, u2, u3, u4, lz, lA, bB, u5 int32
	var u6, B, u7, bC, lB, fe, lC, cN, lD, lE, lF, lG, ff, lH, lI, lJ int32
	var u8, lK, lL, lM, lN, lO, fg, fh, fi, lP, u9, lQ, lR, lS, fj, fk int32
	var lT, va, vb, lU, lV, vc, vd, cO, ve, lW, vf, cP, lX, vg, lY, lZ int32
	var vh, vi, vj, vk, fl, cQ, vl, l3, vm, vn, vo, vp, X, fm, vq, vr int32
	var aM, bD, fn, O, fo, fp, ak, aN, l4, bE, vs, vt, C, vu, bF, l5 int32
	var fq, l6, cR, l7, l8, l9, ma, fr, mb, mc, md, vv, me, mf, mg, mh int32
	var mi, fs, ft, fu, mj, vw, mk, ml, mm, fv, fw, mn, vx, vy, mo, mp int32
	var vz, vA, cS, vB, D, cT, vC, fx, vD, vE, vF, vG, vH, vI, vJ, vK int32
	var vL, aO, vM, aP, mq, vN, mr, cU, ms, vO, fy, mt, vP, mu, mv, mw int32
	var vQ, fz, mx, vR, my, mz, vS, vT, vU, vV, vW, bG, vX, vY, E, vZ int32
	var bH, mA, fA, mB, cV, mC, mD, mE, mF, fB, mG, mH, mI, v0, mJ, mK int32
	var mL, mM, mN, fC, fD, fE, mO, v1, mP, mQ, mR, fF, fG, mS, v2, v3 int32
	var mT, mU, v4, v5, cW, v6, v7, v8, mV, mW, fH, fI, cX, mX, mY, mZ int32
	var m0, cY, m1, m2, m3, m4, aQ, Y, cZ, m5, fJ, v9, wa, wb, wc, wd int32
	var we, wf, wg, wh, m6, fK, m7, bI, wi, wj, F, wk, bJ, m8, fL, m9 int32
	var c0, na, nb, nc, nd, fM, ne, nf, ng, wl, nh, ni, nj, nk, nl, fN int32
	var fO, fP, nm, wm, nn, no, np, fQ, fR, nq, wn, wo, nr, ns, wp, wq int32
	var c1, wr, nt, ws, fS, bK, wt, fT, wu, nu, wv, ww, wx, wy, wz, nv int32
	var fU, nw, nx, wA, ny, nz, nA, nB, c2, aR, wB, aS, nC, bL, wC, nD int32
	var nE, nF, wD, fV, wE, wF, wG, wH, wI, fW, G, nG, wJ, nH, wK, nI int32
	var nJ, Z, nK, wL, wM, wN, wO, wP, wQ, wR, fX, c3, wS, wT, fY, aT int32
	var nL, wU, wV, wW, wX, wY, fZ, c4, wZ, f0, f1, f2, nM, w0, w1, nN int32
	var w2, w3, w4, w5, w6, w7, w8, w9, nO, nP, xa, xb, xc, xd, xe, nQ int32
	var nR, xf, aa, nS, bM, c5, nT, xg, xh, nU, nV, xi, f3, xj, xk, xl int32
	var al, bN, n, bO, am, xm, c6, bP, f4, xn, c7, bQ, xo, c8, xp, xq int32
	var P, an, ab, d, aU, nW, nX, nY, xr, bR, xs, xt, xu, xv, xw, f5 int32
	var f6, ao, nZ, bS, c9, xx, f7, xy, xz, xA, xB, xC, xD, xE, xF, xG int32
	var f, n0, da, xH, xI, n1, f8, n2, n3, n4, xJ, xK, xL, xM, xN, xO int32
	var n5, xP, xQ, Q, n6, xR, xS, xT, xU, xV, f9, n7, xW, xX, xY, ga int32
	var xZ, x0, aV, n8, bT, db, x1, gb, x2, x3, x4, x5, x6, x7, x8, x9 int32
	var ya, g, n9, yb, yc, yd, gc, oa, ob, ye, yf, yg, yh, yi, yj, oc int32
	var yk, yl, R, od, ym, yn, yo, yp, yq, gd, oe, yr, ys, yt, ge, yu int32
	var yv, bU, dc, yw, gf, yx, yy, yz, yA, yB, yC, yD, yE, yF, bV, dd int32
	var yG, gg, yH, yI, yJ, yK, yL, yM, yN, yO, yP, of, og, yQ, yR, yS int32
	var yT, yU, yV, oh, oi, oj, bW, ac, gh, gi, ap, ok, bX, de, yW, gj int32
	var yX, yY, yZ, y0, y1, y2, y3, y4, y5, h, ol, df, y6, y7, om, gk int32
	var on, oo, op, y8, y9, za, zb, zc, zd, oq, ze, zf, S, or, zg, zh int32
	var zi, zj, zk, gl, os, zl, zm, zn, gm, zo, zp, aW, ot, bY, dg, zq int32
	var gn, zr, zs, zt, zu, zv, zw, zx, zy, zz, i, ou, zA, zB, zC, gp int32
	var ov, ow, zD, zE, zF, zG, zH, zI, ox, zJ, zK, T, oy, zL, zM, zN int32
	var zO, zP, gq, oz, zQ, zR, zS, gr, zT, zU, bZ, dh, zV, gs, zW, zX int32
	var zY, zZ, z0, z1, z2, z3, z4, b0, di, z5, gt, z6, z7, z8, z9, Aa int32
	var Ab, Ac, Ad, Ae, b1, Af, gu, gv, gw, oA, Ag, Ah, oB, Ai, Aj, Ak int32
	var Al, Am, An, Ao, Ap, oC, oD, Aq, Ar, As, At, Au, gx, H, k, b2 int32
	var oE, Av, Aw, o, aX, dj, gy, oF, oG, dk, b3, oH, oI, b4, aY, gz int32
	var oJ, b5, Ax, Ay, I, Az, b6, oK, gA, oL, dl, oM, oN, oO, oP, gB int32
	var oQ, oR, oS, AA, oT, oU, oV, oW, oX, gC, gD, gE, oY, AB, oZ, o0 int32
	var o1, gF, gG, o2, AC, AD, o3, o4, AE, AF, dm, AG, aZ, a0, o5, AH int32
	var o6, dn, o7, AI, gH, o8, AJ, o9, pa, pb, AK, gI, pc, AL, pd, pe int32
	var AM, AN, AO, AP, AQ, pf, pg, ph, pi, AR, a1, a2, a3, pj, gJ, AS int32
	var AT, AU, AV, AW, AX, AY, AZ, A0, pk, gK, pl, b7, A1, A2, J, A3 int32
	var b8, pm, gL, pn, do, po, pp, pq, pr, gM, ps, pt, pu, A4, pv, pw int32
	var px, py, pz, gN, gO, gP, pA, A5, pB, pC, pD, gQ, gR, pE, A6, A7 int32
	var pF, pG, A8, A9, dp, Ba, pH, pI, Bb, b9, a4, gS, pJ, ca, Bc, Bd int32
	var K, Be, cb, pK, gT, pL, dq, pM, pN, pO, pP, gU, pQ, pR, pS, Bf int32
	var pT, pU, pV, pW, pX, gV, gW, gX, pY, Bg, pZ, p0, p1, gY, gZ, p2 int32
	var Bh, Bi, p3, p4, Bj, Bk, dr, Bl, a5, a6, p5, Bm, p6, ds, p7, Bn int32
	var g0, p8, Bo, p9, qa, qb, Bp, g1, qc, Bq, qd, qe, Br, Bs, Bt, Bu int32
	var Bv, qf, qg, g2, qh, qi, Bw, a7, a8, a9, qj, g3, Bx, By, Bz, BA int32
	var BB, BC, BD, BE, BF, qk, g4, ql, cc, BG, BH, L, BI, cd, qm, g5 int32
	var qn, dt, qo, qp, qq, qr, g6, qs, qt, qu, BJ, qv, qw, qx, qy, qz int32
	var g7, g8, g9, qA, BK, qB, qC, qD, ha, hb, qE, BL, BM, qF, qG, BN int32
	var BO, du, BP, qH, BQ, hc, dv, BR, qI, BS, qJ, ba, bb, qK, BT, qL int32
	var dw, qM, BU, hd, qN, BV, qO, qP, qQ, BW, he, qR, BX, qS, qT, BY int32
	var BZ, B0, B1, B2, B3, B4, qU, qV, qW, B5, qX, qY, ad, qZ, B6, B7 int32
	var B8, B9, Ca, Cb, Cc, hf, dx, Cd, Ce, hg, bc, q0, Cf, Cg, Ch, Ci int32
	var Cj, hh, dy, Ck, hi, hj, hk, q1, Cl, Cm, Cn, Co, Cp, Cq, Cr, Cs int32
	var q2, q3, Ct, Cu, Cv, Cw, Cx, q4, q5, Cy, q6, q7, Cz, CA, CB, CC int32
	var q8, bd, dz, CD, hl, CE, ae, hm, CF, q9, CG, dA, CH, CI, af, hn int32
	var CJ int32
	var ra, rb, rc, rd, re, CK, CL, CM, rf, CN, CO, rg, rh, ri, CP, rj int64
	var rk, rl, rm, dB, dC, rn, dD, ce, cf, ro, rp, rq, rr, CQ, CR, rs int64
	var CS, dE, rt, dF, cg, ch, ru, rv, rw, rx, ry, rz, rA, rB int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = sb, sv, sP, s2, tx, tT, t9, ua, un, uK, ve, vj, vk, vm, vo, vB
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = v6, wr, wG, xl, xQ, xZ, yl, yu, zf, zo, zK, zT, AG, Ba, Bl, BP
	dH = 0
	rC = m.G0
	dI = rC - 80
	m.G0 = dI
	*(*uint8)(unsafe.Add(a, uint32(l2)+2322)) = uint8(dH)
	aq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rD = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+8)))
	if aq != 0 {
		goto aZ
	}
	ho = dH
a0:
	dJ = ho << 2
	dK = aq + dJ
	dL = dK + dJ
	if aq == 0 {
		goto a1
	}
	rE = *(*int32)(unsafe.Add(a, uint32(aq)))
	if 1 < uint32(rE) {
		be = dK
		ci = aq
		goto U
	}
	ar = aq + 4
a2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dM = ar + dJ
	if uint32(dL) <= uint32(dM) {
		be = dM
		ci = ar
		goto U
	}
	rF = *(*int32)(unsafe.Add(a, uint32(ar)))
	if uint32(rF) < 2 {
		ar = ar + 4
		goto a2
	}
	be = dM
	ci = ar
U:
	hp = *(*int32)(unsafe.Add(a, uint32(l1)+4))
	if be == dL {
		al = l0
		bN = l1
		n = dI
		bO = hp
		goto L
	}
	rG = m.G1
	q = l0
	p = l1
	rH = l2
	l = be
	bf = ci
	r = dI
	ag = dH
	U = hp
	hq = dL
	hr = rG + 172
a3:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	hs = *(*int32)(unsafe.Add(a, uint32(l)))
	rI = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(rI)
	if hs == 0 {
		goto a4
	}
	rL = *(*int32)(unsafe.Add(a, uint32(p)))
	rM = *(*int32)(unsafe.Add(a, uint32(rL)+12))
	m.StepsLeft = b - 1
	rN = m.T0[rM].(func(*base.Module, int32, int32, int32) int32)(m, p, l, 8395782)
	a = m.M
	b = m.StepsLeft
	rO = *(*int32)(unsafe.Add(a, uint32(l)))
	rP = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(rP)
	if rN != 0 {
		ax = rO
		goto ad
	}
	dN = 16
	ht = hs + dN
	ra = *(*int64)(unsafe.Add(a, uint32(ht)))
	if ra&-4294967296 == -523986010112 {
		goto a5
	}
	hu = base.I32_wrap_i64(ra) + dN
a6:
	*(*int64)(unsafe.Add(a, uint32(hu)+40)) = -515396075520
	rQ = *(*int32)(unsafe.Add(a, uint32(ht)))
	rR = m.G0
	cj = rR - 16
	m.G0 = cj
	rb = *(*int64)(unsafe.Add(a, uint32(rQ+32)))
	if rb&-4294967296 == -523986010112 {
		goto ae
	}
	ck = base.I32_wrap_i64(rb)
	if ck == 0 {
		goto ae
	}
	hv = *(*int32)(unsafe.Add(a, uint32(ck)+4))
	if hv != 0 {
		goto a7
	}
a8:
	*(*int32)(unsafe.Add(a, uint32(ck)+4)) = 0
ae:
	m.G0 = cj + 16
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(bf))))
	if sc&1 != 0 {
		goto a9
	}
	il = 0
	*(*int32)(unsafe.Add(a, uint32(bf))) = il
	av = *(*int32)(unsafe.Add(a, uint32(l)))
	if av == il {
		goto b
	}
	aw = av & -1048576
	im = *(*int32)(unsafe.Add(a, uint32(aw)))
	if im == 0 {
		goto ba
	}
	bk = im
bb:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	sG = int32(*(*uint8)(unsafe.Add(a, uint32(bk)+273)))
	if sG != 1 {
		goto b
	}
	sH = *(*int32)(unsafe.Add(a, uint32(bk)+156))
	if l == sH {
		goto bc
	}
	u = bk + 128
	sI = *(*int32)(unsafe.Add(a, uint32(u)+12))
	if sI == 0 {
		goto b
	}
	bl = *(*int32)(unsafe.Add(a, uint32(u)+8))
	ip = -2
	d8 = *(*int32)(unsafe.Add(a, uint32(r+4)))
	iq = d8 * -480352335
	if uint32(iq) <= 1 {
		goto bd
	}
	cq = iq & ip
be:
	ir = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	is = int32(uint32(cq) >> (uint(ir) % 32))
	it = is << 2
	iu = bl + it
	d9 = *(*int32)(unsafe.Add(a, uint32(iu)))
	if d9 == 0 {
		goto b
	}
	iv = 32 - ir
	if bl != 0 {
		goto bf
	}
	iw = 0
bg:
	ix = bl + iw<<2
	if cq == d9&-2 {
		goto bh
	}
bi:
	iy = -1
	iz = int32(int64(iy<<(uint(iv)%32)) ^ int64(iy))
	iA = iz & (is + 1)
	iB = bl + iA<<2
	iC = *(*int32)(unsafe.Add(a, uint32(iB)))
	if iC == 0 {
		goto b
	}
	ea = 2
	eb = iC
	ec = iA
	iD = iB
bj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cq == eb&-2 {
		goto bk
	}
bl:
	iE = (ea + ec) & iz
	iF = bl + iE<<2
	iG = *(*int32)(unsafe.Add(a, uint32(iF)))
	if iG != 0 {
		ea = ea + 1
		eb = iG
		ec = iE
		iD = iF
		goto bj
	}
b:
	sQ = *(*int32)(unsafe.Add(a, uint32(q)+20))
	iK = 1
	*(*int32)(unsafe.Add(a, uint32(q)+20)) = sQ - iK
	aa = iK
x:
	nS = 4
	bM = l + nS
	c5 = bf + nS
bm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(hq) <= uint32(bM) {
		goto bn
	}
	nT = 4
	xg = *(*int32)(unsafe.Add(a, uint32(c5)))
	if uint32(xg) < 2 {
		bM = bM + nT
		c5 = c5 + nT
		goto bm
	}
bn:
	if bM != hq {
		l = bM
		bf = c5
		ag = aa
		goto a3
	}
	if aa == 0 {
		al = q
		bN = p
		n = r
		bO = U
		goto L
	}
	xh = *(*int32)(unsafe.Add(a, uint32(q)+20))
	nU = xh << 2
	if 12 <= uint32(nU) {
		goto bo
	}
	f3 = 4
bp:
	xj = *(*int32)(unsafe.Add(a, uint32(q)+16))
	if xj == 0 {
		al = q
		bN = p
		n = r
		bO = U
		goto L
	}
	xk = int32(*(*uint8)(unsafe.Add(a, uint32(q)+8)))
	if int32(uint32(f3)>>(uint(32-xk)%32)) != 0 {
		al = q
		bN = p
		n = r
		bO = U
		goto L
	}
	m.StepsLeft = b - 1
	xl = Fn3454(m, q, f3, 0)
	a = m.M
	b = m.StepsLeft
	al = q
	bN = p
	n = r
	bO = U
L:
	am = *(*int32)(unsafe.Add(a, uint32(al)+48))
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = am
	xm = int32(*(*uint8)(unsafe.Add(a, uint32(al)+40)))
	if am != 0 {
		goto bq
	}
	c6 = 0
br:
	bP = am + c6<<2
	*(*int32)(unsafe.Add(a, uint32(n)+16)) = bP
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bP
	f4 = bP + c6*24
	*(*int32)(unsafe.Add(a, uint32(n)+12)) = f4
	if am == 0 {
		c8 = bP
		goto af
	}
	xn = *(*int32)(unsafe.Add(a, uint32(am)))
	if 1 < uint32(xn) {
		c8 = bP
		goto af
	}
	c7 = am + 4
	bQ = c6<<2 + am + 24
bs:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(f4) <= uint32(bQ) {
		goto bt
	}
	xo = *(*int32)(unsafe.Add(a, uint32(c7)))
	if uint32(xo) < 2 {
		c7 = c7 + 4
		bQ = bQ + 24
		goto bs
	}
bt:
	*(*int32)(unsafe.Add(a, uint32(n)+8)) = c7
	*(*int32)(unsafe.Add(a, uint32(n)+4)) = bQ
	c8 = bQ
af:
	xp = 0
	*(*uint16)(unsafe.Add(a, uint32(n)+24)) = uint16(xp)
	*(*int32)(unsafe.Add(a, uint32(n)+20)) = al + 32
	if c8 != f4 {
		goto bu
	}
	hl = n
bv:
	m.StepsLeft = b - 1
	Fn3457(m, hl+4)
	a = m.M
	b = m.StepsLeft
	m.G0 = hl + 80
	m.StepsLeft = b
	return
aZ:
	ho = int32(1) << (uint(32-rD) % 32)
	goto a0
a1:
	be = dK
	ci = 0
	goto U
M:
	CI = m.G0
	af = CI - 1056
	m.G0 = af
	*(*int32)(unsafe.Add(a, uint32(af)+16)) = 8579281
	hn = af + 32
	m.StepsLeft = b - 1
	Fn3720(m, hn, 8452071, af+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(af)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(af)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(af))) = hn
	CJ = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, CJ, 8631474, af)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = hn
	base.Wasm_trap_unreachable()
	for {
	}
V:
	q9 = 0
	CG = m.G0
	dA = CG - 16
	m.G0 = dA
	*(*int32)(unsafe.Add(a, uint32(dA)+4)) = q9
	*(*int32)(unsafe.Add(a, uint32(dA))) = q9
	m.StepsLeft = b - 1
	CH = Fn10873(m, 8584077, dA)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = CH
	base.Wasm_trap_unreachable()
	for {
	}
bw:
	goto V
ad:
	iL = 0
	*(*uint8)(unsafe.Add(a, uint32(r)+4)) = uint8(iL)
	sR = m.G0
	c = sR - 80
	m.G0 = c
	rc = *(*int64)(unsafe.Add(a, uint32(ax+32)))
	if rc&-4294967296 != -523986010112 {
		goto bx
	}
	ah = iL
by:
	bm = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	ef = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	if ef == 0 {
		goto bz
	}
	sS = m.G1
	N = bm
	eg = bm
	eh = ef
	ai = bm
bA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ay = *(*int32)(unsafe.Add(a, uint32(ai)))
	rd = *(*int64)(unsafe.Add(a, uint32(ay+32)))
	if base.B2i32(rd&-4294967296 == -523986010112)|base.B2i32(rd&4294967295 == 0) == 0 {
		goto bB
	}
	ez = N
	eA = eg
	cy = eh
bC:
	jF = ai + 4
	jG = eA + cy<<2
	if jF != jG {
		N = ez
		eg = eA
		eh = cy
		ai = jF
		goto bA
	}
	jH = ez
	jI = cy
	cz = jG
bD:
	jJ = cz - jH
	jK = 0
	jL = jK - jJ
	if jL < jK {
		goto bE
	}
	kb = jI
bF:
	*(*int32)(unsafe.Add(a, uint32(ah)+8)) = kb - jJ>>2
	re = *(*int64)(unsafe.Add(a, uint32(ax+24)))
	eK = base.I32_wrap_i64(re)
	aj = *(*int32)(unsafe.Add(a, uint32(eK)+16))
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = aj
	tV = int32(*(*uint8)(unsafe.Add(a, uint32(eK)+8)))
	if aj != 0 {
		goto bG
	}
	cD = 0
bH:
	bt = aj + cD<<2
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = bt
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bt
	eL = bt + cD<<5
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = eL
	if re&-4294967296 != -523986010112 {
		goto bI
	}
	kc = 0
bJ:
	if aj == 0 {
		cF = bt
		goto ag
	}
	tW = *(*int32)(unsafe.Add(a, uint32(aj)))
	if 1 < uint32(tW) {
		cF = bt
		goto ag
	}
	bu = cD<<2 + aj + 32
	cE = aj + 4
bK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(eL) <= uint32(bu) {
		goto bL
	}
	tX = *(*int32)(unsafe.Add(a, uint32(cE)))
	if uint32(tX) < 2 {
		bu = bu + 32
		cE = cE + 4
		goto bK
	}
bL:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = cE
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = bu
	cF = bu
ag:
	tY = 0
	*(*uint16)(unsafe.Add(a, uint32(c)+24)) = uint16(tY)
	*(*int32)(unsafe.Add(a, uint32(c)+20)) = kc
	if cF != eL {
		goto bM
	}
bN:
	m.StepsLeft = b - 1
	Fn1435(m, c+4)
	a = m.M
	b = m.StepsLeft
	ri = *(*int64)(unsafe.Add(a, uint32(ax+24)))
	aS = base.I32_wrap_i64(ri)
	nC = *(*int32)(unsafe.Add(a, uint32(aS)+20))
	if nC == 0 {
		goto bO
	}
	nE = nC << 2
	if 12 <= uint32(nE) {
		goto bP
	}
	fV = 4
bQ:
	wE = *(*int32)(unsafe.Add(a, uint32(aS)+16))
	if wE == 0 {
		goto W
	}
	wF = int32(*(*uint8)(unsafe.Add(a, uint32(aS)+8)))
	if int32(uint32(fV)>>(uint(32-wF)%32)) != 0 {
		goto W
	}
	m.StepsLeft = b - 1
	wG = Fn1425(m, aS, fV, 0)
	a = m.M
	b = m.StepsLeft
W:
	m.G0 = c + 80
	wH = int32(*(*uint8)(unsafe.Add(a, uint32(r)+4)))
	if wH == 1 {
		goto bR
	}
bS:
	rj = *(*int64)(unsafe.Add(a, uint32(ax+16)))
	fW = base.I32_wrap_i64(rj)
	if rj&-4294967296 != -523986010112 {
		goto bT
	}
	G = 0
bU:
	rk = *(*int64)(unsafe.Add(a, uint32(G+32)))
	if rk&-4294967296 == -523986010112 {
		aa = ag
		goto x
	}
	nG = base.I32_wrap_i64(rk)
	if nG == 0 {
		aa = ag
		goto x
	}
	wJ = *(*int32)(unsafe.Add(a, uint32(nG)+4))
	if wJ == 0 {
		aa = ag
		goto x
	}
	nH = G + 40
	wK = *(*int32)(unsafe.Add(a, uint32(nH)))
	if wK != 0 {
		aa = ag
		goto x
	}
	rl = *(*int64)(unsafe.Add(a, uint32(G+48)))
	rm = *(*int64)(unsafe.Add(a, uint32(G+24)))
	if rm&-4294967296 == -523986010112 {
		fZ = 0
		goto ah
	}
	nI = 0
	nJ = base.I32_wrap_i64(rm)
	if nJ == nI {
		fZ = nI
		goto ah
	}
	Z = nJ
bV:
	dG++
	if dG&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	nK = *(*int32)(unsafe.Add(a, uint32(Z)))
	wL = int32(*(*uint8)(unsafe.Add(a, uint32(nK)+4)))
	if wL&48 != 0 {
		goto bW
	}
	wM = *(*int32)(unsafe.Add(a, uint32(Z)+8))
	wN = *(*int32)(unsafe.Add(a, uint32(wM)+4))
	if wN != 25437567 {
		goto bX
	}
	wO = *(*int32)(unsafe.Add(a, uint32(Z&-1048576)+4))
	wP = *(*int32)(unsafe.Add(a, uint32(wO)+672))
	wQ = *(*int32)(unsafe.Add(a, uint32(nK)))
	wR = *(*int32)(unsafe.Add(a, uint32(wQ)))
	if wP == wR {
		goto bY
	}
	fX = 0
	c3 = *(*int32)(unsafe.Add(a, uint32(Z+16)))
	if c3 == fX {
		aT = fX
		goto N
	}
	wS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c3)))))
	if wS&1 != 0 {
		goto bZ
	}
	fY = c3
b0:
	if fY != 0 {
		Z = fY
		goto bV
	}
	aT = fX
N:
	nL = *(*int32)(unsafe.Add(a, uint32(aT)))
	wU = int32(*(*uint8)(unsafe.Add(a, uint32(nL)+4)))
	if wU&48 == 0 {
		goto b1
	}
b2:
	wW = *(*int32)(unsafe.Add(a, uint32(nL)))
	wX = *(*int32)(unsafe.Add(a, uint32(wW)+4))
	wY = *(*int32)(unsafe.Add(a, uint32(wX)+72))
	fZ = wY
ah:
	c4 = G & -1048576
	wZ = *(*int32)(unsafe.Add(a, uint32(c4)))
	if wZ != 0 {
		goto q
	}
	f0 = int32(uint32(G) >> 3)
	f1 = int32(1) << (uint(f0) % 32)
	f2 = c4 - -64
	nM = int32(uint32(G)>>8) & 4095 << 2
	w0 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f2+nM-256)))))
	if f1&w0 != 0 {
		goto q
	}
	w1 = *(*int32)(unsafe.Add(a, uint32(fW)))
	nN = *(*int32)(unsafe.Add(a, uint32(w1&-1048576)+32))
	w2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(nN)+8))))
	if w2 != 0 {
		goto b3
	}
	w8 = *(*int32)(unsafe.Add(a, uint32(nN)+12))
	if w8 == 1 {
		goto q
	}
	w9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f2+int32(uint32(f0)>>3)&16380-256)))))
	if w9&f1 != 0 {
		goto q
	}
	nO = 1
	nP = f0&131071 + nO
	xa = 0
	xb = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f2+int32(uint32(nP)>>3)&32764-256)))))
	if int32(uint32(xb)>>(uint(nP)%32))&nO == xa {
		goto q
	}
	xc = *(*int32)(unsafe.Add(a, uint32(U)+3444))
	if xc == 0 {
		goto bw
	}
	xd = *(*int32)(unsafe.Add(a, uint32(U)+3440))
	xe = *(*int32)(unsafe.Add(a, uint32(xd)))
	m.StepsLeft = b - 1
	Fn3524(m, xe, G)
	a = m.M
	b = m.StepsLeft
q:
	nQ = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[20])))
	if nQ != 0 {
		goto b4
	}
b5:
	*(*int64)(unsafe.Add(a, uint32(nH))) = -515396075519
	aa = ag
	goto x
a4:
	rJ = *(*int32)(unsafe.Add(a, uint32(l)))
	rK = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(rK)
	ax = rJ
	goto ad
a5:
	hu = dN
	goto a6
a7:
	hw = *(*int32)(unsafe.Add(a, uint32(ck)))
	rS = m.G1
	as = hw
b6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	V = *(*int32)(unsafe.Add(a, uint32(as)))
	if V == 0 {
		goto c
	}
	cl = V & -1048576
	hx = *(*int32)(unsafe.Add(a, uint32(cl)))
	if hx == 0 {
		goto b7
	}
	bg = hx
b8:
	*(*int32)(unsafe.Add(a, uint32(cj)+12)) = as
	r2 = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+273)))
	if r2 != 1 {
		goto c
	}
	r3 = *(*int32)(unsafe.Add(a, uint32(bg)+156))
	if r3 == as {
		goto b9
	}
	s = bg + 128
	r4 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	if r4 == 0 {
		goto c
	}
	bh = *(*int32)(unsafe.Add(a, uint32(s)+8))
	hA = -2
	dQ = *(*int32)(unsafe.Add(a, uint32(cj+12)))
	hB = dQ * -480352335
	if uint32(hB) <= 1 {
		goto ca
	}
	cm = hB & hA
cb:
	hC = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	hD = int32(uint32(cm) >> (uint(hC) % 32))
	hE = hD << 2
	hF = bh + hE
	dR = *(*int32)(unsafe.Add(a, uint32(hF)))
	if dR == 0 {
		goto c
	}
	hG = 32 - hC
	if bh != 0 {
		goto cc
	}
	hH = 0
cd:
	hI = bh + hH<<2
	if cm == dR&-2 {
		goto ce
	}
cf:
	hJ = -1
	hK = int32(int64(hJ<<(uint(hG)%32)) ^ int64(hJ))
	hL = hK & (hD + 1)
	hM = bh + hL<<2
	hN = *(*int32)(unsafe.Add(a, uint32(hM)))
	if hN == 0 {
		goto c
	}
	dS = 2
	dT = hN
	dU = hL
	hO = hM
cg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cm == dT&-2 {
		goto ch
	}
ci:
	hP = (dS + dU) & hK
	hQ = bh + hP<<2
	hR = *(*int32)(unsafe.Add(a, uint32(hQ)))
	if hR != 0 {
		dS = dS + 1
		dT = hR
		dU = hP
		hO = hQ
		goto cg
	}
c:
	hV = as + 4
	if uint32(hV) < uint32(hw+hv<<2) {
		as = hV
		goto b6
	}
	goto a8
b7:
	dO = *(*int32)(unsafe.Add(a, uint32(cl)+32))
	rT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dO)+8))))
	if rT == 0 {
		goto c
	}
	rU = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cl+int32(uint32(V)>>6)&16380-192)))))
	if int32(uint32(rU)>>(uint(int32(uint32(V)>>3))%32))&1 != 0 {
		dP = V
		goto ai
	}
	rV = int32(*(*uint8)(unsafe.Add(a, uint32(dO)+16)))
	if rV == 1 {
		goto cj
	}
ck:
	rZ = *(*int32)(unsafe.Add(a, uint32(dO)+4))
	r0 = int32(*(*uint8)(unsafe.Add(a, uint32(V&-4096)+4)))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, rZ, V, r1)
	a = m.M
	b = m.StepsLeft
	hy = *(*int32)(unsafe.Add(a, uint32(as)))
	if hy == 0 {
		goto c
	}
	dP = hy
ai:
	hz = *(*int32)(unsafe.Add(a, uint32(dP&-1048576)))
	if hz == 0 {
		goto c
	}
	bg = hz
	goto b8
cj:
	rW = *(*int32)(unsafe.Add(a, uint32(cl)+4))
	rX = *(*int32)(unsafe.Add(a, uint32(rW)+68))
	rY = *(*int32)(unsafe.Add(a, uint32(rS+172)))
	if rX != rY {
		dP = V
		goto ai
	}
	goto ck
b9:
	*(*int32)(unsafe.Add(a, uint32(bg)+156)) = 0
	goto c
ca:
	cm = hA
	goto cb
cc:
	hH = int32(1) << (uint(hG) % 32)
	goto cd
aj:
	if uint32(dV) < 2 {
		goto c
	}
	if dV&1 != 0 {
		goto cl
	}
	*(*int32)(unsafe.Add(a, uint32(dW))) = 0
cm:
	r8 = *(*int32)(unsafe.Add(a, uint32(s)+12))
	hT = 1
	hU = r8 - hT
	*(*int32)(unsafe.Add(a, uint32(s)+12)) = hU
	r9 = int32(*(*uint8)(unsafe.Add(a, uint32(s))))
	sa = *(*int32)(unsafe.Add(a, uint32(s)+8))
	if sa != 0 {
		goto cn
	}
	cn = 0
co:
	if base.B2i32(uint32(cn) < 5)|base.B2i32(uint32(int32(uint32(cn)>>2)) < uint32(hU)) != 0 {
		goto c
	}
	m.StepsLeft = b - 1
	sb = Fn1135(m, s, int32(uint32(cn)>>1))
	a = m.M
	b = m.StepsLeft
	goto c
ce:
	r5 = *(*int32)(unsafe.Add(a, uint32(hE+hI)))
	if r5 == dQ {
		dV = dR
		dW = hF
		goto aj
	}
	goto cf
ch:
	r6 = *(*int32)(unsafe.Add(a, uint32(hI+dU<<2)))
	if r6 == dQ {
		dV = dT
		dW = hO
		goto aj
	}
	goto ci
cl:
	hS = 1
	*(*int32)(unsafe.Add(a, uint32(dW))) = hS
	r7 = *(*int32)(unsafe.Add(a, uint32(s)+16))
	*(*int32)(unsafe.Add(a, uint32(s)+16)) = r7 + hS
	goto cm
cn:
	cn = hT << (uint(32-r9) % 32)
	goto co
a9:
	*(*int32)(unsafe.Add(a, uint32(bf))) = 1
	at = *(*int32)(unsafe.Add(a, uint32(l)))
	if at == 0 {
		goto d
	}
	au = at & -1048576
	hW = *(*int32)(unsafe.Add(a, uint32(au)))
	if hW == 0 {
		goto cp
	}
	bi = hW
cq:
	*(*int32)(unsafe.Add(a, uint32(r)+4)) = l
	sm = int32(*(*uint8)(unsafe.Add(a, uint32(bi)+273)))
	if sm != 1 {
		goto d
	}
	sn = *(*int32)(unsafe.Add(a, uint32(bi)+156))
	if l == sn {
		goto cr
	}
	t = bi + 128
	so = *(*int32)(unsafe.Add(a, uint32(t)+12))
	if so == 0 {
		goto d
	}
	bj = *(*int32)(unsafe.Add(a, uint32(t)+8))
	hZ = -2
	dZ = *(*int32)(unsafe.Add(a, uint32(r+4)))
	h0 = dZ * -480352335
	if uint32(h0) <= 1 {
		goto cs
	}
	co = h0 & hZ
ct:
	h1 = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	h2 = int32(uint32(co) >> (uint(h1) % 32))
	h3 = h2 << 2
	h4 = bj + h3
	d0 = *(*int32)(unsafe.Add(a, uint32(h4)))
	if d0 == 0 {
		goto d
	}
	h5 = 32 - h1
	if bj != 0 {
		goto cu
	}
	h6 = 0
cv:
	h7 = bj + h6<<2
	if co == d0&-2 {
		goto cw
	}
cx:
	h8 = -1
	h9 = int32(int64(h8<<(uint(h5)%32)) ^ int64(h8))
	ia = h9 & (h2 + 1)
	ib = bj + ia<<2
	ic = *(*int32)(unsafe.Add(a, uint32(ib)))
	if ic == 0 {
		goto d
	}
	d1 = 2
	d2 = ic
	d3 = ia
	id = ib
cy:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if co == d2&-2 {
		goto cz
	}
cA:
	ie = (d1 + d3) & h9
	ig = bj + ie<<2
	ih = *(*int32)(unsafe.Add(a, uint32(ig)))
	if ih != 0 {
		d1 = d1 + 1
		d2 = ih
		d3 = ie
		id = ig
		goto cy
	}
d:
	sw = *(*int32)(unsafe.Add(a, uint32(q)+24))
	*(*int32)(unsafe.Add(a, uint32(q)+24)) = sw + 1
	goto b
cp:
	dX = *(*int32)(unsafe.Add(a, uint32(au)+32))
	sd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dX)+8))))
	if sd == 0 {
		goto d
	}
	se = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(au+int32(uint32(at)>>6)&16380-192)))))
	if int32(uint32(se)>>(uint(int32(uint32(at)>>3))%32))&1 != 0 {
		dY = au
		goto ak
	}
	sf = int32(*(*uint8)(unsafe.Add(a, uint32(dX)+16)))
	if sf == 1 {
		goto cB
	}
cC:
	sj = *(*int32)(unsafe.Add(a, uint32(dX)+4))
	sk = int32(*(*uint8)(unsafe.Add(a, uint32(at&-4096)+4)))
	sl = *(*int32)(unsafe.Add(a, uint32(sk<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, sj, at, sl)
	a = m.M
	b = m.StepsLeft
	hX = *(*int32)(unsafe.Add(a, uint32(l)))
	if hX == 0 {
		goto d
	}
	dY = hX & -1048576
ak:
	hY = *(*int32)(unsafe.Add(a, uint32(dY)))
	if hY == 0 {
		goto d
	}
	bi = hY
	goto cq
cB:
	sg = *(*int32)(unsafe.Add(a, uint32(au)+4))
	sh = *(*int32)(unsafe.Add(a, uint32(sg)+68))
	si = *(*int32)(unsafe.Add(a, uint32(hr)))
	if sh != si {
		dY = au
		goto ak
	}
	goto cC
cr:
	*(*int32)(unsafe.Add(a, uint32(bi)+156)) = 0
	goto d
cs:
	co = hZ
	goto ct
cu:
	h6 = int32(1) << (uint(h5) % 32)
	goto cv
al:
	if uint32(d4) < 2 {
		goto d
	}
	if d4&1 != 0 {
		goto cD
	}
	*(*int32)(unsafe.Add(a, uint32(d5))) = 0
cE:
	ss = *(*int32)(unsafe.Add(a, uint32(t)+12))
	ij = 1
	ik = ss - ij
	*(*int32)(unsafe.Add(a, uint32(t)+12)) = ik
	st = int32(*(*uint8)(unsafe.Add(a, uint32(t))))
	su = *(*int32)(unsafe.Add(a, uint32(t)+8))
	if su != 0 {
		goto cF
	}
	cp = 0
cG:
	if base.B2i32(uint32(cp) < 5)|base.B2i32(uint32(int32(uint32(cp)>>2)) < uint32(ik)) != 0 {
		goto d
	}
	m.StepsLeft = b - 1
	sv = Fn1135(m, t, int32(uint32(cp)>>1))
	a = m.M
	b = m.StepsLeft
	goto d
cw:
	sp = *(*int32)(unsafe.Add(a, uint32(h3+h7)))
	if sp == dZ {
		d4 = d0
		d5 = h4
		goto al
	}
	goto cx
cz:
	sq = *(*int32)(unsafe.Add(a, uint32(h7+d3<<2)))
	if sq == dZ {
		d4 = d2
		d5 = id
		goto al
	}
	goto cA
cD:
	ii = 1
	*(*int32)(unsafe.Add(a, uint32(d5))) = ii
	sr = *(*int32)(unsafe.Add(a, uint32(t)+16))
	*(*int32)(unsafe.Add(a, uint32(t)+16)) = sr + ii
	goto cE
cF:
	cp = ij << (uint(32-st) % 32)
	goto cG
ba:
	d6 = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	sx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(d6)+8))))
	if sx == 0 {
		goto b
	}
	sy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(aw+int32(uint32(av)>>6)&16380-192)))))
	if int32(uint32(sy)>>(uint(int32(uint32(av)>>3))%32))&1 != 0 {
		d7 = aw
		goto am
	}
	sz = int32(*(*uint8)(unsafe.Add(a, uint32(d6)+16)))
	if sz == 1 {
		goto cH
	}
cI:
	sD = *(*int32)(unsafe.Add(a, uint32(d6)+4))
	sE = int32(*(*uint8)(unsafe.Add(a, uint32(av&-4096)+4)))
	sF = *(*int32)(unsafe.Add(a, uint32(sE<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, sD, av, sF)
	a = m.M
	b = m.StepsLeft
	in = *(*int32)(unsafe.Add(a, uint32(l)))
	if in == 0 {
		goto b
	}
	d7 = in & -1048576
am:
	io = *(*int32)(unsafe.Add(a, uint32(d7)))
	if io == 0 {
		goto b
	}
	bk = io
	goto bb
cH:
	sA = *(*int32)(unsafe.Add(a, uint32(aw)+4))
	sB = *(*int32)(unsafe.Add(a, uint32(sA)+68))
	sC = *(*int32)(unsafe.Add(a, uint32(hr)))
	if sB != sC {
		d7 = aw
		goto am
	}
	goto cI
bc:
	*(*int32)(unsafe.Add(a, uint32(bk)+156)) = 0
	goto b
bd:
	cq = ip
	goto be
bf:
	iw = int32(1) << (uint(iv) % 32)
	goto bg
an:
	if uint32(ed) < 2 {
		goto b
	}
	if ed&1 != 0 {
		goto cJ
	}
	*(*int32)(unsafe.Add(a, uint32(ee))) = 0
cK:
	sM = *(*int32)(unsafe.Add(a, uint32(u)+12))
	iI = 1
	iJ = sM - iI
	*(*int32)(unsafe.Add(a, uint32(u)+12)) = iJ
	sN = int32(*(*uint8)(unsafe.Add(a, uint32(u))))
	sO = *(*int32)(unsafe.Add(a, uint32(u)+8))
	if sO != 0 {
		goto cL
	}
	cr = 0
cM:
	if base.B2i32(uint32(cr) < 5)|base.B2i32(uint32(int32(uint32(cr)>>2)) < uint32(iJ)) != 0 {
		goto b
	}
	m.StepsLeft = b - 1
	sP = Fn1135(m, u, int32(uint32(cr)>>1))
	a = m.M
	b = m.StepsLeft
	goto b
bh:
	sJ = *(*int32)(unsafe.Add(a, uint32(it+ix)))
	if sJ == d8 {
		ed = d9
		ee = iu
		goto an
	}
	goto bi
bk:
	sK = *(*int32)(unsafe.Add(a, uint32(ix+ec<<2)))
	if sK == d8 {
		ed = eb
		ee = iD
		goto an
	}
	goto bl
cJ:
	iH = 1
	*(*int32)(unsafe.Add(a, uint32(ee))) = iH
	sL = *(*int32)(unsafe.Add(a, uint32(u)+16))
	*(*int32)(unsafe.Add(a, uint32(u)+16)) = sL + iH
	goto cK
cL:
	cr = iI << (uint(32-sN) % 32)
	goto cM
bx:
	ah = base.I32_wrap_i64(rc)
	goto by
bz:
	jH = bm
	jI = 0
	cz = bm + ef<<2
	goto bD
bB:
	if N != ai {
		goto cN
	}
	jD = eg
	jE = eh
cO:
	ez = N + 4
	eA = jD
	cy = jE
	goto bC
cN:
	iM = 0
	*(*int32)(unsafe.Add(a, uint32(ai))) = iM
	if ay == iM {
		goto i
	}
	bn = *(*int32)(unsafe.Add(a, uint32(ay&-1048576)))
	if bn == 0 {
		goto i
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = ai
	sT = int32(*(*uint8)(unsafe.Add(a, uint32(bn)+273)))
	if sT != 1 {
		goto i
	}
	sU = *(*int32)(unsafe.Add(a, uint32(bn)+156))
	if sU == ai {
		goto cP
	}
	v = bn + 128
	sV = *(*int32)(unsafe.Add(a, uint32(v)+12))
	if sV == 0 {
		goto i
	}
	bo = *(*int32)(unsafe.Add(a, uint32(v)+8))
	iN = -2
	ei = *(*int32)(unsafe.Add(a, uint32(c+4)))
	iO = ei * -480352335
	if uint32(iO) <= 1 {
		goto cQ
	}
	cs = iO & iN
cR:
	iP = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	iQ = int32(uint32(cs) >> (uint(iP) % 32))
	iR = iQ << 2
	iS = bo + iR
	ej = *(*int32)(unsafe.Add(a, uint32(iS)))
	if ej == 0 {
		goto i
	}
	iT = 32 - iP
	if bo != 0 {
		goto cS
	}
	iU = 0
cT:
	iV = bo + iU<<2
	if cs == ej&-2 {
		goto cU
	}
cV:
	iW = -1
	iX = int32(int64(iW<<(uint(iT)%32)) ^ int64(iW))
	iY = iX & (iQ + 1)
	iZ = bo + iY<<2
	i0 = *(*int32)(unsafe.Add(a, uint32(iZ)))
	if i0 == 0 {
		goto i
	}
	ek = 2
	el = i0
	em = iY
	i1 = iZ
cW:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cs == el&-2 {
		goto cX
	}
cY:
	i2 = (ek + em) & iX
	i3 = bo + i2<<2
	i4 = *(*int32)(unsafe.Add(a, uint32(i3)))
	if i4 != 0 {
		ek = ek + 1
		el = i4
		em = i2
		i1 = i3
		goto cW
	}
i:
	w = *(*int32)(unsafe.Add(a, uint32(N)))
	if w == 0 {
		goto B
	}
	cu = w & -1048576
	s3 = *(*int32)(unsafe.Add(a, uint32(cu)))
	if s3 != 0 {
		goto B
	}
	ep = *(*int32)(unsafe.Add(a, uint32(cu)+32))
	s4 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(ep)+8))))
	if s4 == 0 {
		goto B
	}
	s5 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cu+int32(uint32(w)>>6)&16380-192)))))
	if int32(uint32(s5)>>(uint(int32(uint32(w)>>3))%32))&1 != 0 {
		goto B
	}
	s6 = int32(*(*uint8)(unsafe.Add(a, uint32(ep)+16)))
	if s6 == 1 {
		goto cZ
	}
c0:
	ta = *(*int32)(unsafe.Add(a, uint32(ep)+4))
	tb = int32(*(*uint8)(unsafe.Add(a, uint32(w&-4096)+4)))
	tc = *(*int32)(unsafe.Add(a, uint32(tb<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, ta, w, tc)
	a = m.M
	b = m.StepsLeft
B:
	*(*int32)(unsafe.Add(a, uint32(N))) = ay
	if ay == 0 {
		goto ao
	}
	az = *(*int32)(unsafe.Add(a, uint32(ay&-1048576)))
	if az == 0 {
		goto ao
	}
	if w != 0 {
		goto c1
	}
c2:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	aA = az + 128
	i8 = c + 4
	te = int32(*(*uint8)(unsafe.Add(a, uint32(az)+273)))
	if te != 1 {
		goto j
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(i8)))
	cv = *(*int32)(unsafe.Add(a, uint32(az)+256))
	ja = *(*int32)(unsafe.Add(a, uint32(cv)+12))
	if ja != 0 {
		goto c3
	}
c4:
	je = *(*int32)(unsafe.Add(a, uint32(cv)+84))
	if je != 0 {
		goto c5
	}
c6:
	tj = *(*int32)(unsafe.Add(a, uint32(aA)+28))
	if tj != 0 {
		goto c7
	}
c8:
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = 0
	tl = *(*int32)(unsafe.Add(a, uint32(i8)))
	*(*int32)(unsafe.Add(a, uint32(aA)+28)) = tl
	tm = *(*int32)(unsafe.Add(a, uint32(aA)+12))
	tn = *(*int32)(unsafe.Add(a, uint32(aA)+24))
	if uint32(tm) < uint32(tn) {
		goto j
	}
	m.StepsLeft = b - 1
	Fn3388(m, az, 20)
	a = m.M
	b = m.StepsLeft
j:
	ty = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	tz = *(*int32)(unsafe.Add(a, uint32(ah)+4))
	jD = tz
	jE = ty
	goto cO
cP:
	*(*int32)(unsafe.Add(a, uint32(bn)+156)) = 0
	goto i
cQ:
	cs = iN
	goto cR
cS:
	iU = int32(1) << (uint(iT) % 32)
	goto cT
ap:
	if uint32(en) < 2 {
		goto i
	}
	if en&1 != 0 {
		goto c9
	}
	*(*int32)(unsafe.Add(a, uint32(eo))) = 0
da:
	sZ = *(*int32)(unsafe.Add(a, uint32(v)+12))
	i6 = 1
	i7 = sZ - i6
	*(*int32)(unsafe.Add(a, uint32(v)+12)) = i7
	s0 = int32(*(*uint8)(unsafe.Add(a, uint32(v))))
	s1 = *(*int32)(unsafe.Add(a, uint32(v)+8))
	if s1 != 0 {
		goto db
	}
	ct = 0
dc:
	if base.B2i32(uint32(ct) < 5)|base.B2i32(uint32(int32(uint32(ct)>>2)) < uint32(i7)) != 0 {
		goto i
	}
	m.StepsLeft = b - 1
	s2 = Fn1135(m, v, int32(uint32(ct)>>1))
	a = m.M
	b = m.StepsLeft
	goto i
cU:
	sW = *(*int32)(unsafe.Add(a, uint32(iR+iV)))
	if sW == ei {
		en = ej
		eo = iS
		goto ap
	}
	goto cV
cX:
	sX = *(*int32)(unsafe.Add(a, uint32(iV+em<<2)))
	if sX == ei {
		en = el
		eo = i1
		goto ap
	}
	goto cY
c9:
	i5 = 1
	*(*int32)(unsafe.Add(a, uint32(eo))) = i5
	sY = *(*int32)(unsafe.Add(a, uint32(v)+16))
	*(*int32)(unsafe.Add(a, uint32(v)+16)) = sY + i5
	goto da
db:
	ct = i6 << (uint(32-s0) % 32)
	goto dc
cZ:
	s7 = *(*int32)(unsafe.Add(a, uint32(cu)+4))
	s8 = *(*int32)(unsafe.Add(a, uint32(s7)+68))
	s9 = *(*int32)(unsafe.Add(a, uint32(sS+172)))
	if s8 != s9 {
		goto B
	}
	goto c0
ao:
	if w == 0 {
		goto j
	}
	bp = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if bp == 0 {
		goto j
	}
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = N
	to = int32(*(*uint8)(unsafe.Add(a, uint32(bp)+273)))
	if to != 1 {
		goto j
	}
	tp = *(*int32)(unsafe.Add(a, uint32(bp)+156))
	if N == tp {
		goto dd
	}
	x = bp + 128
	tq = *(*int32)(unsafe.Add(a, uint32(x)+12))
	if tq == 0 {
		goto y
	}
	bq = *(*int32)(unsafe.Add(a, uint32(x)+8))
	ji = -2
	es = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jj = es * -480352335
	if uint32(jj) <= 1 {
		goto de
	}
	cw = jj & ji
df:
	jk = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	jl = int32(uint32(cw) >> (uint(jk) % 32))
	jm = jl << 2
	jn = bq + jm
	et = *(*int32)(unsafe.Add(a, uint32(jn)))
	if et == 0 {
		goto y
	}
	jo = 32 - jk
	if bq != 0 {
		goto dg
	}
	jp = 0
dh:
	jq = bq + jp<<2
	if cw == et&-2 {
		goto di
	}
dj:
	jr = -1
	js = int32(int64(jr<<(uint(jo)%32)) ^ int64(jr))
	jt = js & (jl + 1)
	ju = bq + jt<<2
	jv = *(*int32)(unsafe.Add(a, uint32(ju)))
	if jv == 0 {
		goto y
	}
	eu = 2
	ev = jv
	ew = jt
	jw = ju
dk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cw == ev&-2 {
		goto dl
	}
dm:
	jx = (eu + ew) & js
	jy = bq + jx<<2
	jz = *(*int32)(unsafe.Add(a, uint32(jy)))
	if jz != 0 {
		eu = eu + 1
		ev = jz
		ew = jx
		jw = jy
		goto dk
	}
y:
	goto j
c1:
	td = *(*int32)(unsafe.Add(a, uint32(w&-1048576)))
	if td != 0 {
		goto j
	}
	goto c2
dn:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
c3:
	tf = *(*int32)(unsafe.Add(a, uint32(cv)+8))
	eq = tf
	jb = ja << 2
do:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	tg = *(*int32)(unsafe.Add(a, uint32(eq)))
	if uint32(i9-tg) <= 1048575 {
		goto j
	}
	jc = 4
	jd = jb - jc
	if jd != 0 {
		eq = eq + jc
		jb = jd
		goto do
	}
	goto c4
c5:
	th = *(*int32)(unsafe.Add(a, uint32(cv)+80))
	er = th
	jf = je << 2
dp:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ti = *(*int32)(unsafe.Add(a, uint32(er)))
	if uint32(i9-ti) <= 1048575 {
		goto j
	}
	jg = 4
	jh = jf - jg
	if jh != 0 {
		er = er + jg
		jf = jh
		goto dp
	}
	goto c6
c7:
	m.StepsLeft = b - 1
	tk = Fn1535(m, aA, az+156)
	a = m.M
	b = m.StepsLeft
	if tk == 0 {
		goto dn
	}
	goto c8
dd:
	*(*int32)(unsafe.Add(a, uint32(bp)+156)) = 0
	goto j
de:
	cw = ji
	goto df
dg:
	jp = int32(1) << (uint(jo) % 32)
	goto dh
aq:
	if uint32(ex) < 2 {
		goto y
	}
	if ex&1 != 0 {
		goto dq
	}
	*(*int32)(unsafe.Add(a, uint32(ey))) = 0
dr:
	tu = *(*int32)(unsafe.Add(a, uint32(x)+12))
	jB = 1
	jC = tu - jB
	*(*int32)(unsafe.Add(a, uint32(x)+12)) = jC
	tv = int32(*(*uint8)(unsafe.Add(a, uint32(x))))
	tw = *(*int32)(unsafe.Add(a, uint32(x)+8))
	if tw != 0 {
		goto ds
	}
	cx = 0
dt:
	if base.B2i32(uint32(cx) < 5)|base.B2i32(uint32(int32(uint32(cx)>>2)) < uint32(jC)) != 0 {
		goto y
	}
	m.StepsLeft = b - 1
	tx = Fn1135(m, x, int32(uint32(cx)>>1))
	a = m.M
	b = m.StepsLeft
	goto y
di:
	tr = *(*int32)(unsafe.Add(a, uint32(jm+jq)))
	if tr == es {
		ex = et
		ey = jn
		goto aq
	}
	goto dj
dl:
	ts = *(*int32)(unsafe.Add(a, uint32(jq+ew<<2)))
	if ts == es {
		ex = ev
		ey = jw
		goto aq
	}
	goto dm
dq:
	jA = 1
	*(*int32)(unsafe.Add(a, uint32(ey))) = jA
	tt = *(*int32)(unsafe.Add(a, uint32(x)+16))
	*(*int32)(unsafe.Add(a, uint32(x)+16)) = tt + jA
	goto dr
ds:
	cx = jB << (uint(32-tv) % 32)
	goto dt
bE:
	tA = m.G1
	aB = jL + cz
du:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	W = *(*int32)(unsafe.Add(a, uint32(aB)))
	if W == 0 {
		goto e
	}
	cA = W & -1048576
	jM = *(*int32)(unsafe.Add(a, uint32(cA)))
	if jM == 0 {
		goto dv
	}
	br = jM
dw:
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aB
	tK = int32(*(*uint8)(unsafe.Add(a, uint32(br)+273)))
	if tK != 1 {
		goto e
	}
	tL = *(*int32)(unsafe.Add(a, uint32(br)+156))
	if tL == aB {
		goto dx
	}
	y = br + 128
	tM = *(*int32)(unsafe.Add(a, uint32(y)+12))
	if tM == 0 {
		goto e
	}
	bs = *(*int32)(unsafe.Add(a, uint32(y)+8))
	jP = -2
	eD = *(*int32)(unsafe.Add(a, uint32(c+4)))
	jQ = eD * -480352335
	if uint32(jQ) <= 1 {
		goto dy
	}
	cB = jQ & jP
dz:
	jR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	jS = int32(uint32(cB) >> (uint(jR) % 32))
	jT = jS << 2
	jU = bs + jT
	eE = *(*int32)(unsafe.Add(a, uint32(jU)))
	if eE == 0 {
		goto e
	}
	jV = 32 - jR
	if bs != 0 {
		goto dA
	}
	jW = 0
dB:
	jX = bs + jW<<2
	if cB == eE&-2 {
		goto dC
	}
dD:
	jY = -1
	jZ = int32(int64(jY<<(uint(jV)%32)) ^ int64(jY))
	j0 = jZ & (jS + 1)
	j1 = bs + j0<<2
	j2 = *(*int32)(unsafe.Add(a, uint32(j1)))
	if j2 == 0 {
		goto e
	}
	eF = 2
	eG = j2
	eH = j0
	j3 = j1
dE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cB == eG&-2 {
		goto dF
	}
dG:
	j4 = (eF + eH) & jZ
	j5 = bs + j4<<2
	j6 = *(*int32)(unsafe.Add(a, uint32(j5)))
	if j6 != 0 {
		eF = eF + 1
		eG = j6
		eH = j4
		j3 = j5
		goto dE
	}
e:
	ka = aB + 4
	if uint32(ka) < uint32(cz) {
		aB = ka
		goto du
	}
	tU = *(*int32)(unsafe.Add(a, uint32(ah)+8))
	kb = tU
	goto bF
dv:
	eB = *(*int32)(unsafe.Add(a, uint32(cA)+32))
	tB = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(eB)+8))))
	if tB == 0 {
		goto e
	}
	tC = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cA+int32(uint32(W)>>6)&16380-192)))))
	if int32(uint32(tC)>>(uint(int32(uint32(W)>>3))%32))&1 != 0 {
		eC = W
		goto ar
	}
	tD = int32(*(*uint8)(unsafe.Add(a, uint32(eB)+16)))
	if tD == 1 {
		goto dH
	}
dI:
	tH = *(*int32)(unsafe.Add(a, uint32(eB)+4))
	tI = int32(*(*uint8)(unsafe.Add(a, uint32(W&-4096)+4)))
	tJ = *(*int32)(unsafe.Add(a, uint32(tI<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, tH, W, tJ)
	a = m.M
	b = m.StepsLeft
	jN = *(*int32)(unsafe.Add(a, uint32(aB)))
	if jN == 0 {
		goto e
	}
	eC = jN
ar:
	jO = *(*int32)(unsafe.Add(a, uint32(eC&-1048576)))
	if jO == 0 {
		goto e
	}
	br = jO
	goto dw
dH:
	tE = *(*int32)(unsafe.Add(a, uint32(cA)+4))
	tF = *(*int32)(unsafe.Add(a, uint32(tE)+68))
	tG = *(*int32)(unsafe.Add(a, uint32(tA+172)))
	if tF != tG {
		eC = W
		goto ar
	}
	goto dI
dx:
	*(*int32)(unsafe.Add(a, uint32(br)+156)) = 0
	goto e
dy:
	cB = jP
	goto dz
dA:
	jW = int32(1) << (uint(jV) % 32)
	goto dB
as:
	if uint32(eI) < 2 {
		goto e
	}
	if eI&1 != 0 {
		goto dJ
	}
	*(*int32)(unsafe.Add(a, uint32(eJ))) = 0
dK:
	tQ = *(*int32)(unsafe.Add(a, uint32(y)+12))
	j8 = 1
	j9 = tQ - j8
	*(*int32)(unsafe.Add(a, uint32(y)+12)) = j9
	tR = int32(*(*uint8)(unsafe.Add(a, uint32(y))))
	tS = *(*int32)(unsafe.Add(a, uint32(y)+8))
	if tS != 0 {
		goto dL
	}
	cC = 0
dM:
	if base.B2i32(uint32(cC) < 5)|base.B2i32(uint32(int32(uint32(cC)>>2)) < uint32(j9)) != 0 {
		goto e
	}
	m.StepsLeft = b - 1
	tT = Fn1135(m, y, int32(uint32(cC)>>1))
	a = m.M
	b = m.StepsLeft
	goto e
dC:
	tN = *(*int32)(unsafe.Add(a, uint32(jT+jX)))
	if tN == eD {
		eI = eE
		eJ = jU
		goto as
	}
	goto dD
dF:
	tO = *(*int32)(unsafe.Add(a, uint32(jX+eH<<2)))
	if tO == eD {
		eI = eG
		eJ = j3
		goto as
	}
	goto dG
dJ:
	j7 = 1
	*(*int32)(unsafe.Add(a, uint32(eJ))) = j7
	tP = *(*int32)(unsafe.Add(a, uint32(y)+16))
	*(*int32)(unsafe.Add(a, uint32(y)+16)) = tP + j7
	goto dK
dL:
	cC = j8 << (uint(32-tR) % 32)
	goto dM
bG:
	cD = int32(1) << (uint(32-tV) % 32)
	goto bH
bI:
	kc = eK
	goto bJ
bM:
	kd = m.G1
	ke = kd + 160
	eM = kd + 172
	aC = cF
dN:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	CK = *(*int64)(unsafe.Add(a, uint32(aC)))
	tZ = 1
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(tZ)
	if uint64(CK) <= 18446743571198377983 {
		goto dO
	}
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = p
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = 8476886
	CM = *(*int64)(unsafe.Add(a, uint32(aC)))
	*(*int64)(unsafe.Add(a, uint32(c)+64)) = CM
	t1 = 1
	*(*uint8)(unsafe.Add(a, uint32(c)+63)) = uint8(t1)
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = c + 63
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = c + 72
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = c + 76
	m.StepsLeft = b - 1
	Fn3522(m, c+40, c - -64, c+28)
	a = m.M
	b = m.StepsLeft
	t2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+48)))
	if t2 == 0 {
		goto at
	}
	rf = *(*int64)(unsafe.Add(a, uint32(c)+40))
	CN = *(*int64)(unsafe.Add(a, uint32(c)+64))
	if rf == CN {
		goto at
	}
	*(*int64)(unsafe.Add(a, uint32(aC))) = rf
at:
	t3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+63)))
	CO = *(*int64)(unsafe.Add(a, uint32(aC)))
	t4 = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(t4)
	if t3 != 0 {
		rg = CO
		goto au
	}
	e = *(*int32)(unsafe.Add(a, uint32(c)+4))
	j = *(*int32)(unsafe.Add(a, uint32(ax+32)))
	eN = *(*int32)(unsafe.Add(a, uint32(j)+8))
	if eN != 0 {
		goto dP
	}
	eO = *(*int32)(unsafe.Add(a, uint32(j)+12))
	kf = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if uint32(kf) <= uint32(eO) {
		kV = eO
		aG = kf
		goto av
	}
	eP = *(*int32)(unsafe.Add(a, uint32(j)+4))
	eQ = j + 16
	kg = 0
	if base.B2i32(eP == eQ)|base.B2i32(eP == kg) == kg {
		goto dQ
	}
dR:
	ub = *(*int32)(unsafe.Add(a, uint32(e)+8))
	*(*int32)(unsafe.Add(a, uint32(j))) = ub
	*(*int32)(unsafe.Add(a, uint32(e)+8)) = 0
	uc = *(*int32)(unsafe.Add(a, uint32(e)+16))
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = uc
	ud = *(*int32)(unsafe.Add(a, uint32(e)+20))
	*(*int32)(unsafe.Add(a, uint32(j)+12)) = ud
	kj = *(*int32)(unsafe.Add(a, uint32(e)+12))
	kk = e + 24
	if kj == kk {
		goto dS
	}
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = kj
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = kk
	*(*int64)(unsafe.Add(a, uint32(e)+16)) = 4294967296
O:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+20))
	cQ = *(*int32)(unsafe.Add(a, uint32(c)+8))
	vl = int32(*(*uint8)(unsafe.Add(a, uint32(cQ))))
	if vl&1 != 0 {
		goto dT
	}
	*(*int32)(unsafe.Add(a, uint32(cQ))) = 0
	m.StepsLeft = b - 1
	vo = Fn1414(m, e)
	a = m.M
	b = m.StepsLeft
dU:
	fU = fl
	nw = e
	nx = cQ
dV:
	wA = *(*int32)(unsafe.Add(a, uint32(fU)+20))
	ny = 1
	*(*int32)(unsafe.Add(a, uint32(fU)+20)) = wA - ny
	*(*uint8)(unsafe.Add(a, uint32(c)+25)) = uint8(ny)
	nz = nw
	nA = nx
dW:
	nB = *(*int32)(unsafe.Add(a, uint32(c)+12))
	c2 = nA + 4
	aR = nz + 32
dX:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(nB) <= uint32(aR) {
		goto dY
	}
	wB = *(*int32)(unsafe.Add(a, uint32(c2)))
	if uint32(wB) < 2 {
		c2 = c2 + 4
		aR = aR + 32
		goto dX
	}
dY:
	*(*int32)(unsafe.Add(a, uint32(c)+8)) = c2
	*(*int32)(unsafe.Add(a, uint32(c)+4)) = aR
	if aR != nB {
		aC = aR
		goto dN
	}
	goto bN
au:
	if rg&-4294967296 == -485331304448 {
		goto dZ
	}
d0:
	aM = *(*int32)(unsafe.Add(a, uint32(c)+4))
	bD = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	fn = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	if fn == 0 {
		goto d1
	}
	O = bD
	fo = bD
	fp = fn
	ak = bD
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aN = *(*int32)(unsafe.Add(a, uint32(ak)))
	rh = *(*int64)(unsafe.Add(a, uint32(aN+32)))
	if base.B2i32(rh&-4294967296 == -523986010112)|base.B2i32(rh&4294967295 == 0) == 0 {
		goto d3
	}
	fH = O
	fI = fo
	cX = fp
d4:
	mX = ak + 4
	mY = fI + cX<<2
	if mX != mY {
		O = fH
		fo = fI
		fp = cX
		ak = mX
		goto d2
	}
	mZ = fH
	m0 = cX
	cY = mY
d5:
	m1 = cY - mZ
	m2 = m1 >> 2
	m3 = 0
	m4 = m3 - m1
	if m4 < m3 {
		goto d6
	}
	fS = m0
d7:
	*(*int32)(unsafe.Add(a, uint32(aM)+16)) = fS - m2
	bK = *(*int32)(unsafe.Add(a, uint32(c)+8))
	if fS != m2 {
		goto d8
	}
	fT = *(*int32)(unsafe.Add(a, uint32(c)+20))
	wu = int32(*(*uint8)(unsafe.Add(a, uint32(bK))))
	if wu&1 != 0 {
		goto d9
	}
	*(*int32)(unsafe.Add(a, uint32(bK))) = 0
	wy = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	wz = Fn1414(m, wy)
	a = m.M
	b = m.StepsLeft
	nv = wz
ea:
	fU = fT
	nw = nv
	nx = bK
	goto dV
dO:
	CL = *(*int64)(unsafe.Add(a, uint32(aC)))
	t0 = 0
	*(*uint8)(unsafe.Add(a, uint32(p)+20)) = uint8(t0)
	rg = CL
	goto au
eb:
	vp = m.G0
	X = vp - 1056
	m.G0 = X
	*(*int32)(unsafe.Add(a, uint32(X)+16)) = 8487268
	fm = X + 32
	m.StepsLeft = b - 1
	Fn3720(m, fm, 8452071, X+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(X)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(X)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(X))) = fm
	vq = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, vq, 8631474, X)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = fm
	base.Wasm_trap_unreachable()
	for {
	}
av:
	kW = *(*int32)(unsafe.Add(a, uint32(e)+12))
	if uint32(kV) < uint32(eN+aG) {
		goto ec
	}
	e1 = eN
ed:
	if aG != 0 {
		goto ee
	}
	lw = e1
ef:
	*(*int32)(unsafe.Add(a, uint32(j)+8)) = lw + aG
	fc = *(*int32)(unsafe.Add(a, uint32(e)+12))
	lx = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if lx != 0 {
		goto eg
	}
	cP = fc
eh:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 0
	lX = e + 24
	if cP == lX {
		goto O
	}
	if cP != 0 {
		goto ei
	}
ej:
	*(*int32)(unsafe.Add(a, uint32(e)+20)) = 1
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = lX
	goto O
dP:
	t5 = *(*int32)(unsafe.Add(a, uint32(j)+12))
	t6 = *(*int32)(unsafe.Add(a, uint32(e)+16))
	kV = t5
	aG = t6
	goto av
dQ:
	kh = eO << 2
	ki = *(*int32)(unsafe.Add(a, uint32(j)))
	t7 = *(*int32)(unsafe.Add(a, uint32(ke)))
	t8 = *(*int32)(unsafe.Add(a, uint32(t7)+16))
	if t8 == 5 {
		goto ek
	}
el:
	ua = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ki)+48)), base.Ui32(kh)))
	m.StepsLeft = b - 1
	Fn1062(m, eP)
	a = m.M
	b = m.StepsLeft
	goto dR
ek:
	t9 = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(ki)+56)), base.Ui32(kh)))
	goto el
dS:
	*(*int32)(unsafe.Add(a, uint32(j)+4)) = eQ
	kl = *(*int32)(unsafe.Add(a, uint32(e)+16))
	if kl == 0 {
		goto O
	}
	km = *(*int32)(unsafe.Add(a, uint32(e)+12))
	bv = eQ
	aD = km
em:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eR = *(*int32)(unsafe.Add(a, uint32(aD)))
	*(*int32)(unsafe.Add(a, uint32(aD))) = 0
	if eR != 0 {
		goto en
	}
	*(*int32)(unsafe.Add(a, uint32(bv))) = 0
aw:
	kT = 4
	kU = aD + kT
	if uint32(kU) < uint32(km+kl<<2) {
		bv = bv + kT
		aD = kU
		goto em
	}
	goto O
en:
	kn = eR & -1048576
	bw = *(*int32)(unsafe.Add(a, uint32(kn)))
	if bw == 0 {
		goto m
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aD
	ue = int32(*(*uint8)(unsafe.Add(a, uint32(bw)+273)))
	if ue != 1 {
		goto m
	}
	uf = *(*int32)(unsafe.Add(a, uint32(bw)+156))
	if uf == aD {
		goto eo
	}
	z = bw + 128
	ug = *(*int32)(unsafe.Add(a, uint32(z)+12))
	if ug == 0 {
		goto m
	}
	bx = *(*int32)(unsafe.Add(a, uint32(z)+8))
	ko = -2
	eS = *(*int32)(unsafe.Add(a, uint32(c+40)))
	kp = eS * -480352335
	if uint32(kp) <= 1 {
		goto ep
	}
	cG = kp & ko
eq:
	kq = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	kr = int32(uint32(cG) >> (uint(kq) % 32))
	ks = kr << 2
	kt = bx + ks
	eT = *(*int32)(unsafe.Add(a, uint32(kt)))
	if eT == 0 {
		goto m
	}
	ku = 32 - kq
	if bx != 0 {
		goto er
	}
	kv = 0
es:
	kw = bx + kv<<2
	if cG == eT&-2 {
		goto et
	}
eu:
	kx = -1
	ky = int32(int64(kx<<(uint(ku)%32)) ^ int64(kx))
	kz = ky & (kr + 1)
	kA = bx + kz<<2
	kB = *(*int32)(unsafe.Add(a, uint32(kA)))
	if kB == 0 {
		goto m
	}
	eU = 2
	eV = kB
	eW = kz
	kC = kA
ev:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cG == eV&-2 {
		goto ew
	}
ex:
	kD = (eU + eW) & ky
	kE = bx + kD<<2
	kF = *(*int32)(unsafe.Add(a, uint32(kE)))
	if kF != 0 {
		eU = eU + 1
		eV = kF
		eW = kD
		kC = kE
		goto ev
	}
m:
	*(*int32)(unsafe.Add(a, uint32(bv))) = eR
	aE = *(*int32)(unsafe.Add(a, uint32(kn)))
	if aE == 0 {
		goto aw
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = bv
	aF = aE + 128
	kJ = c + 40
	uo = int32(*(*uint8)(unsafe.Add(a, uint32(aE)+273)))
	if uo != 1 {
		goto P
	}
	kK = *(*int32)(unsafe.Add(a, uint32(kJ)))
	cI = *(*int32)(unsafe.Add(a, uint32(aE)+256))
	kL = *(*int32)(unsafe.Add(a, uint32(cI)+12))
	if kL != 0 {
		goto ey
	}
ez:
	kP = *(*int32)(unsafe.Add(a, uint32(cI)+84))
	if kP != 0 {
		goto eA
	}
eB:
	ut = *(*int32)(unsafe.Add(a, uint32(aF)+28))
	if ut != 0 {
		goto eC
	}
eD:
	*(*int32)(unsafe.Add(a, uint32(aF)+28)) = 0
	uv = *(*int32)(unsafe.Add(a, uint32(kJ)))
	*(*int32)(unsafe.Add(a, uint32(aF)+28)) = uv
	uw = *(*int32)(unsafe.Add(a, uint32(aF)+12))
	ux = *(*int32)(unsafe.Add(a, uint32(aF)+24))
	if uint32(uw) < uint32(ux) {
		goto P
	}
	m.StepsLeft = b - 1
	Fn3388(m, aE, 20)
	a = m.M
	b = m.StepsLeft
P:
	goto aw
eo:
	*(*int32)(unsafe.Add(a, uint32(bw)+156)) = 0
	goto m
ep:
	cG = ko
	goto eq
er:
	kv = int32(1) << (uint(ku) % 32)
	goto es
ax:
	if uint32(eX) < 2 {
		goto m
	}
	if eX&1 != 0 {
		goto eE
	}
	*(*int32)(unsafe.Add(a, uint32(eY))) = 0
eF:
	uk = *(*int32)(unsafe.Add(a, uint32(z)+12))
	kH = 1
	kI = uk - kH
	*(*int32)(unsafe.Add(a, uint32(z)+12)) = kI
	ul = int32(*(*uint8)(unsafe.Add(a, uint32(z))))
	um = *(*int32)(unsafe.Add(a, uint32(z)+8))
	if um != 0 {
		goto eG
	}
	cH = 0
eH:
	if base.B2i32(uint32(cH) < 5)|base.B2i32(uint32(int32(uint32(cH)>>2)) < uint32(kI)) != 0 {
		goto m
	}
	m.StepsLeft = b - 1
	un = Fn1135(m, z, int32(uint32(cH)>>1))
	a = m.M
	b = m.StepsLeft
	goto m
et:
	uh = *(*int32)(unsafe.Add(a, uint32(ks+kw)))
	if uh == eS {
		eX = eT
		eY = kt
		goto ax
	}
	goto eu
ew:
	ui = *(*int32)(unsafe.Add(a, uint32(kw+eW<<2)))
	if ui == eS {
		eX = eV
		eY = kC
		goto ax
	}
	goto ex
eE:
	kG = 1
	*(*int32)(unsafe.Add(a, uint32(eY))) = kG
	uj = *(*int32)(unsafe.Add(a, uint32(z)+16))
	*(*int32)(unsafe.Add(a, uint32(z)+16)) = uj + kG
	goto eF
eG:
	cH = kH << (uint(32-ul) % 32)
	goto eH
eI:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ey:
	up = *(*int32)(unsafe.Add(a, uint32(cI)+8))
	eZ = up
	kM = kL << 2
eJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uq = *(*int32)(unsafe.Add(a, uint32(eZ)))
	if uint32(kK-uq) <= 1048575 {
		goto P
	}
	kN = 4
	kO = kM - kN
	if kO != 0 {
		eZ = eZ + kN
		kM = kO
		goto eJ
	}
	goto ez
eA:
	ur = *(*int32)(unsafe.Add(a, uint32(cI)+80))
	e0 = ur
	kQ = kP << 2
eK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	us = *(*int32)(unsafe.Add(a, uint32(e0)))
	if uint32(kK-us) <= 1048575 {
		goto P
	}
	kR = 4
	kS = kQ - kR
	if kS != 0 {
		e0 = e0 + kR
		kQ = kS
		goto eK
	}
	goto eB
eC:
	m.StepsLeft = b - 1
	uu = Fn1535(m, aF, aE+156)
	a = m.M
	b = m.StepsLeft
	if uu == 0 {
		goto eI
	}
	goto eD
ec:
	m.StepsLeft = b - 1
	uy = Fn1421(m, j, aG)
	a = m.M
	b = m.StepsLeft
	if uy == 0 {
		goto eb
	}
	uz = *(*int32)(unsafe.Add(a, uint32(j)+8))
	e1 = uz
	goto ed
ee:
	kX = 2
	uA = *(*int32)(unsafe.Add(a, uint32(j)+4))
	by = uA + e1<<(uint(kX)%32)
	aH = kW
eL:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	e2 = *(*int32)(unsafe.Add(a, uint32(aH)))
	*(*int32)(unsafe.Add(a, uint32(aH))) = 0
	if e2 != 0 {
		goto eM
	}
	*(*int32)(unsafe.Add(a, uint32(by))) = 0
ay:
	lu = 4
	lv = aH + lu
	if uint32(lv) < uint32(kW+aG<<(uint(kX)%32)) {
		by = by + lu
		aH = lv
		goto eL
	}
	uV = *(*int32)(unsafe.Add(a, uint32(j)+8))
	lw = uV
	goto ef
eM:
	kY = e2 & -1048576
	bz = *(*int32)(unsafe.Add(a, uint32(kY)))
	if bz == 0 {
		goto n
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aH
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+273)))
	if uB != 1 {
		goto n
	}
	uC = *(*int32)(unsafe.Add(a, uint32(bz)+156))
	if uC == aH {
		goto eN
	}
	A = bz + 128
	uD = *(*int32)(unsafe.Add(a, uint32(A)+12))
	if uD == 0 {
		goto n
	}
	bA = *(*int32)(unsafe.Add(a, uint32(A)+8))
	kZ = -2
	e3 = *(*int32)(unsafe.Add(a, uint32(c+40)))
	k0 = e3 * -480352335
	if uint32(k0) <= 1 {
		goto eO
	}
	cJ = k0 & kZ
eP:
	k1 = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	k2 = int32(uint32(cJ) >> (uint(k1) % 32))
	k3 = k2 << 2
	k4 = bA + k3
	e4 = *(*int32)(unsafe.Add(a, uint32(k4)))
	if e4 == 0 {
		goto n
	}
	k5 = 32 - k1
	if bA != 0 {
		goto eQ
	}
	k6 = 0
eR:
	k7 = bA + k6<<2
	if cJ == e4&-2 {
		goto eS
	}
eT:
	k8 = -1
	k9 = int32(int64(k8<<(uint(k5)%32)) ^ int64(k8))
	la = k9 & (k2 + 1)
	lb = bA + la<<2
	lc = *(*int32)(unsafe.Add(a, uint32(lb)))
	if lc == 0 {
		goto n
	}
	e5 = 2
	e6 = lc
	e7 = la
	ld = lb
eU:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cJ == e6&-2 {
		goto eV
	}
eW:
	le = (e5 + e7) & k9
	lf = bA + le<<2
	lg = *(*int32)(unsafe.Add(a, uint32(lf)))
	if lg != 0 {
		e5 = e5 + 1
		e6 = lg
		e7 = le
		ld = lf
		goto eU
	}
n:
	*(*int32)(unsafe.Add(a, uint32(by))) = e2
	aI = *(*int32)(unsafe.Add(a, uint32(kY)))
	if aI == 0 {
		goto ay
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = by
	aJ = aI + 128
	lk = c + 40
	uL = int32(*(*uint8)(unsafe.Add(a, uint32(aI)+273)))
	if uL != 1 {
		goto Q
	}
	ll = *(*int32)(unsafe.Add(a, uint32(lk)))
	cL = *(*int32)(unsafe.Add(a, uint32(aI)+256))
	lm = *(*int32)(unsafe.Add(a, uint32(cL)+12))
	if lm != 0 {
		goto eX
	}
eY:
	lq = *(*int32)(unsafe.Add(a, uint32(cL)+84))
	if lq != 0 {
		goto eZ
	}
e0:
	uQ = *(*int32)(unsafe.Add(a, uint32(aJ)+28))
	if uQ != 0 {
		goto e1
	}
e2:
	*(*int32)(unsafe.Add(a, uint32(aJ)+28)) = 0
	uS = *(*int32)(unsafe.Add(a, uint32(lk)))
	*(*int32)(unsafe.Add(a, uint32(aJ)+28)) = uS
	uT = *(*int32)(unsafe.Add(a, uint32(aJ)+12))
	uU = *(*int32)(unsafe.Add(a, uint32(aJ)+24))
	if uint32(uT) < uint32(uU) {
		goto Q
	}
	m.StepsLeft = b - 1
	Fn3388(m, aI, 20)
	a = m.M
	b = m.StepsLeft
Q:
	goto ay
eN:
	*(*int32)(unsafe.Add(a, uint32(bz)+156)) = 0
	goto n
eO:
	cJ = kZ
	goto eP
eQ:
	k6 = int32(1) << (uint(k5) % 32)
	goto eR
az:
	if uint32(e8) < 2 {
		goto n
	}
	if e8&1 != 0 {
		goto e3
	}
	*(*int32)(unsafe.Add(a, uint32(e9))) = 0
e4:
	uH = *(*int32)(unsafe.Add(a, uint32(A)+12))
	li = 1
	lj = uH - li
	*(*int32)(unsafe.Add(a, uint32(A)+12)) = lj
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(A))))
	uJ = *(*int32)(unsafe.Add(a, uint32(A)+8))
	if uJ != 0 {
		goto e5
	}
	cK = 0
e6:
	if base.B2i32(uint32(cK) < 5)|base.B2i32(uint32(int32(uint32(cK)>>2)) < uint32(lj)) != 0 {
		goto n
	}
	m.StepsLeft = b - 1
	uK = Fn1135(m, A, int32(uint32(cK)>>1))
	a = m.M
	b = m.StepsLeft
	goto n
eS:
	uE = *(*int32)(unsafe.Add(a, uint32(k3+k7)))
	if uE == e3 {
		e8 = e4
		e9 = k4
		goto az
	}
	goto eT
eV:
	uF = *(*int32)(unsafe.Add(a, uint32(k7+e7<<2)))
	if uF == e3 {
		e8 = e6
		e9 = ld
		goto az
	}
	goto eW
e3:
	lh = 1
	*(*int32)(unsafe.Add(a, uint32(e9))) = lh
	uG = *(*int32)(unsafe.Add(a, uint32(A)+16))
	*(*int32)(unsafe.Add(a, uint32(A)+16)) = uG + lh
	goto e4
e5:
	cK = li << (uint(32-uI) % 32)
	goto e6
e7:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
eX:
	uM = *(*int32)(unsafe.Add(a, uint32(cL)+8))
	fa = uM
	ln = lm << 2
e8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uN = *(*int32)(unsafe.Add(a, uint32(fa)))
	if uint32(ll-uN) <= 1048575 {
		goto Q
	}
	lo = 4
	lp = ln - lo
	if lp != 0 {
		fa = fa + lo
		ln = lp
		goto e8
	}
	goto eY
eZ:
	uO = *(*int32)(unsafe.Add(a, uint32(cL)+80))
	fb = uO
	lr = lq << 2
e9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uP = *(*int32)(unsafe.Add(a, uint32(fb)))
	if uint32(ll-uP) <= 1048575 {
		goto Q
	}
	ls = 4
	lt = lr - ls
	if lt != 0 {
		fb = fb + ls
		lr = lt
		goto e9
	}
	goto e0
e1:
	m.StepsLeft = b - 1
	uR = Fn1535(m, aJ, aI+156)
	a = m.M
	b = m.StepsLeft
	if uR == 0 {
		goto e7
	}
	goto e2
eg:
	aK = fc
fa:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	aL = *(*int32)(unsafe.Add(a, uint32(aK)))
	if aL == 0 {
		goto a
	}
	cM = aL & -1048576
	ly = *(*int32)(unsafe.Add(a, uint32(cM)))
	if ly == 0 {
		goto fb
	}
	bB = ly
fc:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aK
	u5 = int32(*(*uint8)(unsafe.Add(a, uint32(bB)+273)))
	if u5 != 1 {
		goto a
	}
	u6 = *(*int32)(unsafe.Add(a, uint32(bB)+156))
	if u6 == aK {
		goto fd
	}
	B = bB + 128
	u7 = *(*int32)(unsafe.Add(a, uint32(B)+12))
	if u7 == 0 {
		goto a
	}
	bC = *(*int32)(unsafe.Add(a, uint32(B)+8))
	lB = -2
	fe = *(*int32)(unsafe.Add(a, uint32(c+40)))
	lC = fe * -480352335
	if uint32(lC) <= 1 {
		goto fe
	}
	cN = lC & lB
ff:
	lD = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	lE = int32(uint32(cN) >> (uint(lD) % 32))
	lF = lE << 2
	lG = bC + lF
	ff = *(*int32)(unsafe.Add(a, uint32(lG)))
	if ff == 0 {
		goto a
	}
	lH = 32 - lD
	if bC != 0 {
		goto fg
	}
	lI = 0
fh:
	lJ = bC + lI<<2
	if cN == ff&-2 {
		goto fi
	}
fj:
	lK = -1
	lL = int32(int64(lK<<(uint(lH)%32)) ^ int64(lK))
	lM = lL & (lE + 1)
	lN = bC + lM<<2
	lO = *(*int32)(unsafe.Add(a, uint32(lN)))
	if lO == 0 {
		goto a
	}
	fg = 2
	fh = lO
	fi = lM
	lP = lN
fk:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cN == fh&-2 {
		goto fl
	}
fm:
	lQ = (fg + fi) & lL
	lR = bC + lQ<<2
	lS = *(*int32)(unsafe.Add(a, uint32(lR)))
	if lS != 0 {
		fg = fg + 1
		fh = lS
		fi = lQ
		lP = lR
		goto fk
	}
a:
	lW = aK + 4
	if uint32(lW) < uint32(fc+lx<<2) {
		aK = lW
		goto fa
	}
	vf = *(*int32)(unsafe.Add(a, uint32(e)+12))
	cP = vf
	goto eh
fb:
	fd = *(*int32)(unsafe.Add(a, uint32(cM)+32))
	uW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fd)+8))))
	if uW == 0 {
		goto a
	}
	uX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cM+int32(uint32(aL)>>6)&16380-192)))))
	if int32(uint32(uX)>>(uint(int32(uint32(aL)>>3))%32))&1 != 0 {
		goto a
	}
	uY = int32(*(*uint8)(unsafe.Add(a, uint32(fd)+16)))
	if uY == 1 {
		goto fn
	}
fo:
	u2 = *(*int32)(unsafe.Add(a, uint32(fd)+4))
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(aL&-4096)+4)))
	u4 = *(*int32)(unsafe.Add(a, uint32(u3<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, u2, aL, u4)
	a = m.M
	b = m.StepsLeft
	lz = *(*int32)(unsafe.Add(a, uint32(aK)))
	if lz == 0 {
		goto a
	}
	lA = *(*int32)(unsafe.Add(a, uint32(lz&-1048576)))
	if lA == 0 {
		goto a
	}
	bB = lA
	goto fc
fn:
	uZ = *(*int32)(unsafe.Add(a, uint32(cM)+4))
	u0 = *(*int32)(unsafe.Add(a, uint32(uZ)+68))
	u1 = *(*int32)(unsafe.Add(a, uint32(eM)))
	if u0 != u1 {
		goto a
	}
	goto fo
fd:
	*(*int32)(unsafe.Add(a, uint32(bB)+156)) = 0
	goto a
fe:
	cN = lB
	goto ff
fg:
	lI = int32(1) << (uint(lH) % 32)
	goto fh
aA:
	if uint32(fj) < 2 {
		goto a
	}
	if fj&1 != 0 {
		goto fp
	}
	*(*int32)(unsafe.Add(a, uint32(fk))) = 0
fq:
	vb = *(*int32)(unsafe.Add(a, uint32(B)+12))
	lU = 1
	lV = vb - lU
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = lV
	vc = int32(*(*uint8)(unsafe.Add(a, uint32(B))))
	vd = *(*int32)(unsafe.Add(a, uint32(B)+8))
	if vd != 0 {
		goto fr
	}
	cO = 0
fs:
	if base.B2i32(uint32(cO) < 5)|base.B2i32(uint32(int32(uint32(cO)>>2)) < uint32(lV)) != 0 {
		goto a
	}
	m.StepsLeft = b - 1
	ve = Fn1135(m, B, int32(uint32(cO)>>1))
	a = m.M
	b = m.StepsLeft
	goto a
fi:
	u8 = *(*int32)(unsafe.Add(a, uint32(lF+lJ)))
	if u8 == fe {
		fj = ff
		fk = lG
		goto aA
	}
	goto fj
fl:
	u9 = *(*int32)(unsafe.Add(a, uint32(lJ+fi<<2)))
	if u9 == fe {
		fj = fh
		fk = lP
		goto aA
	}
	goto fm
fp:
	lT = 1
	*(*int32)(unsafe.Add(a, uint32(fk))) = lT
	va = *(*int32)(unsafe.Add(a, uint32(B)+16))
	*(*int32)(unsafe.Add(a, uint32(B)+16)) = va + lT
	goto fq
fr:
	cO = lU << (uint(32-vc) % 32)
	goto fs
ei:
	vg = *(*int32)(unsafe.Add(a, uint32(e)+20))
	lY = vg << 2
	lZ = *(*int32)(unsafe.Add(a, uint32(e)+8))
	vh = *(*int32)(unsafe.Add(a, uint32(ke)))
	vi = *(*int32)(unsafe.Add(a, uint32(vh)+16))
	if vi == 5 {
		goto ft
	}
fu:
	vk = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(lZ)+48)), base.Ui32(lY)))
	m.StepsLeft = b - 1
	Fn1062(m, cP)
	a = m.M
	b = m.StepsLeft
	goto ej
ft:
	vj = int32(base.AtomicRmwSubU32((*uint32)(unsafe.Add(a, uint32(lZ)+56)), base.Ui32(lY)))
	goto fu
dT:
	l3 = 1
	*(*int32)(unsafe.Add(a, uint32(cQ))) = l3
	m.StepsLeft = b - 1
	vm = Fn1414(m, e)
	a = m.M
	b = m.StepsLeft
	vn = *(*int32)(unsafe.Add(a, uint32(fl)+24))
	*(*int32)(unsafe.Add(a, uint32(fl)+24)) = vn + l3
	goto dU
dZ:
	vr = 1
	*(*uint8)(unsafe.Add(a, uint32(r+4))) = uint8(vr)
	goto d0
d1:
	mZ = bD
	m0 = 0
	cY = bD + fn<<2
	goto d5
d3:
	if O != ak {
		goto fv
	}
	mV = fo
	mW = fp
fw:
	fH = O + 4
	fI = mV
	cX = mW
	goto d4
fv:
	l4 = 0
	*(*int32)(unsafe.Add(a, uint32(ak))) = l4
	if aN == l4 {
		goto k
	}
	bE = *(*int32)(unsafe.Add(a, uint32(aN&-1048576)))
	if bE == 0 {
		goto k
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = ak
	vs = int32(*(*uint8)(unsafe.Add(a, uint32(bE)+273)))
	if vs != 1 {
		goto k
	}
	vt = *(*int32)(unsafe.Add(a, uint32(bE)+156))
	if vt == ak {
		goto fx
	}
	C = bE + 128
	vu = *(*int32)(unsafe.Add(a, uint32(C)+12))
	if vu == 0 {
		goto k
	}
	bF = *(*int32)(unsafe.Add(a, uint32(C)+8))
	l5 = -2
	fq = *(*int32)(unsafe.Add(a, uint32(c+40)))
	l6 = fq * -480352335
	if uint32(l6) <= 1 {
		goto fy
	}
	cR = l6 & l5
fz:
	l7 = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	l8 = int32(uint32(cR) >> (uint(l7) % 32))
	l9 = l8 << 2
	ma = bF + l9
	fr = *(*int32)(unsafe.Add(a, uint32(ma)))
	if fr == 0 {
		goto k
	}
	mb = 32 - l7
	if bF != 0 {
		goto fA
	}
	mc = 0
fB:
	md = bF + mc<<2
	if cR == fr&-2 {
		goto fC
	}
fD:
	me = -1
	mf = int32(int64(me<<(uint(mb)%32)) ^ int64(me))
	mg = mf & (l8 + 1)
	mh = bF + mg<<2
	mi = *(*int32)(unsafe.Add(a, uint32(mh)))
	if mi == 0 {
		goto k
	}
	fs = 2
	ft = mi
	fu = mg
	mj = mh
fE:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cR == ft&-2 {
		goto fF
	}
fG:
	mk = (fs + fu) & mf
	ml = bF + mk<<2
	mm = *(*int32)(unsafe.Add(a, uint32(ml)))
	if mm != 0 {
		fs = fs + 1
		ft = mm
		fu = mk
		mj = ml
		goto fE
	}
k:
	D = *(*int32)(unsafe.Add(a, uint32(O)))
	if D == 0 {
		goto C
	}
	cT = D & -1048576
	vC = *(*int32)(unsafe.Add(a, uint32(cT)))
	if vC != 0 {
		goto C
	}
	fx = *(*int32)(unsafe.Add(a, uint32(cT)+32))
	vD = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fx)+8))))
	if vD == 0 {
		goto C
	}
	vE = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cT+int32(uint32(D)>>6)&16380-192)))))
	if int32(uint32(vE)>>(uint(int32(uint32(D)>>3))%32))&1 != 0 {
		goto C
	}
	vF = int32(*(*uint8)(unsafe.Add(a, uint32(fx)+16)))
	if vF == 1 {
		goto fH
	}
fI:
	vJ = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	vK = int32(*(*uint8)(unsafe.Add(a, uint32(D&-4096)+4)))
	vL = *(*int32)(unsafe.Add(a, uint32(vK<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, vJ, D, vL)
	a = m.M
	b = m.StepsLeft
C:
	*(*int32)(unsafe.Add(a, uint32(O))) = aN
	if aN == 0 {
		goto aB
	}
	aO = *(*int32)(unsafe.Add(a, uint32(aN&-1048576)))
	if aO == 0 {
		goto aB
	}
	if D != 0 {
		goto fJ
	}
fK:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = O
	aP = aO + 128
	mq = c + 40
	vN = int32(*(*uint8)(unsafe.Add(a, uint32(aO)+273)))
	if vN != 1 {
		goto l
	}
	mr = *(*int32)(unsafe.Add(a, uint32(mq)))
	cU = *(*int32)(unsafe.Add(a, uint32(aO)+256))
	ms = *(*int32)(unsafe.Add(a, uint32(cU)+12))
	if ms != 0 {
		goto fL
	}
fM:
	mw = *(*int32)(unsafe.Add(a, uint32(cU)+84))
	if mw != 0 {
		goto fN
	}
fO:
	vS = *(*int32)(unsafe.Add(a, uint32(aP)+28))
	if vS != 0 {
		goto fP
	}
fQ:
	*(*int32)(unsafe.Add(a, uint32(aP)+28)) = 0
	vU = *(*int32)(unsafe.Add(a, uint32(mq)))
	*(*int32)(unsafe.Add(a, uint32(aP)+28)) = vU
	vV = *(*int32)(unsafe.Add(a, uint32(aP)+12))
	vW = *(*int32)(unsafe.Add(a, uint32(aP)+24))
	if uint32(vV) < uint32(vW) {
		goto l
	}
	m.StepsLeft = b - 1
	Fn3388(m, aO, 20)
	a = m.M
	b = m.StepsLeft
l:
	v7 = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	v8 = *(*int32)(unsafe.Add(a, uint32(aM)+12))
	mV = v8
	mW = v7
	goto fw
fx:
	*(*int32)(unsafe.Add(a, uint32(bE)+156)) = 0
	goto k
fy:
	cR = l5
	goto fz
fA:
	mc = int32(1) << (uint(mb) % 32)
	goto fB
aC:
	if uint32(fv) < 2 {
		goto k
	}
	if fv&1 != 0 {
		goto fR
	}
	*(*int32)(unsafe.Add(a, uint32(fw))) = 0
fS:
	vy = *(*int32)(unsafe.Add(a, uint32(C)+12))
	mo = 1
	mp = vy - mo
	*(*int32)(unsafe.Add(a, uint32(C)+12)) = mp
	vz = int32(*(*uint8)(unsafe.Add(a, uint32(C))))
	vA = *(*int32)(unsafe.Add(a, uint32(C)+8))
	if vA != 0 {
		goto fT
	}
	cS = 0
fU:
	if base.B2i32(uint32(cS) < 5)|base.B2i32(uint32(int32(uint32(cS)>>2)) < uint32(mp)) != 0 {
		goto k
	}
	m.StepsLeft = b - 1
	vB = Fn1135(m, C, int32(uint32(cS)>>1))
	a = m.M
	b = m.StepsLeft
	goto k
fC:
	vv = *(*int32)(unsafe.Add(a, uint32(l9+md)))
	if vv == fq {
		fv = fr
		fw = ma
		goto aC
	}
	goto fD
fF:
	vw = *(*int32)(unsafe.Add(a, uint32(md+fu<<2)))
	if vw == fq {
		fv = ft
		fw = mj
		goto aC
	}
	goto fG
fR:
	mn = 1
	*(*int32)(unsafe.Add(a, uint32(fw))) = mn
	vx = *(*int32)(unsafe.Add(a, uint32(C)+16))
	*(*int32)(unsafe.Add(a, uint32(C)+16)) = vx + mn
	goto fS
fT:
	cS = mo << (uint(32-vz) % 32)
	goto fU
fH:
	vG = *(*int32)(unsafe.Add(a, uint32(cT)+4))
	vH = *(*int32)(unsafe.Add(a, uint32(vG)+68))
	vI = *(*int32)(unsafe.Add(a, uint32(eM)))
	if vH != vI {
		goto C
	}
	goto fI
aB:
	if D == 0 {
		goto l
	}
	bG = *(*int32)(unsafe.Add(a, uint32(D&-1048576)))
	if bG == 0 {
		goto l
	}
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = O
	vX = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+273)))
	if vX != 1 {
		goto l
	}
	vY = *(*int32)(unsafe.Add(a, uint32(bG)+156))
	if O == vY {
		goto fV
	}
	E = bG + 128
	vZ = *(*int32)(unsafe.Add(a, uint32(E)+12))
	if vZ == 0 {
		goto z
	}
	bH = *(*int32)(unsafe.Add(a, uint32(E)+8))
	mA = -2
	fA = *(*int32)(unsafe.Add(a, uint32(c+40)))
	mB = fA * -480352335
	if uint32(mB) <= 1 {
		goto fW
	}
	cV = mB & mA
fX:
	mC = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	mD = int32(uint32(cV) >> (uint(mC) % 32))
	mE = mD << 2
	mF = bH + mE
	fB = *(*int32)(unsafe.Add(a, uint32(mF)))
	if fB == 0 {
		goto z
	}
	mG = 32 - mC
	if bH != 0 {
		goto fY
	}
	mH = 0
fZ:
	mI = bH + mH<<2
	if cV == fB&-2 {
		goto f0
	}
f1:
	mJ = -1
	mK = int32(int64(mJ<<(uint(mG)%32)) ^ int64(mJ))
	mL = mK & (mD + 1)
	mM = bH + mL<<2
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	if mN == 0 {
		goto z
	}
	fC = 2
	fD = mN
	fE = mL
	mO = mM
f2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if cV == fD&-2 {
		goto f3
	}
f4:
	mP = (fC + fE) & mK
	mQ = bH + mP<<2
	mR = *(*int32)(unsafe.Add(a, uint32(mQ)))
	if mR != 0 {
		fC = fC + 1
		fD = mR
		fE = mP
		mO = mQ
		goto f2
	}
z:
	goto l
fJ:
	vM = *(*int32)(unsafe.Add(a, uint32(D&-1048576)))
	if vM != 0 {
		goto l
	}
	goto fK
f5:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
fL:
	vO = *(*int32)(unsafe.Add(a, uint32(cU)+8))
	fy = vO
	mt = ms << 2
f6:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vP = *(*int32)(unsafe.Add(a, uint32(fy)))
	if uint32(mr-vP) <= 1048575 {
		goto l
	}
	mu = 4
	mv = mt - mu
	if mv != 0 {
		fy = fy + mu
		mt = mv
		goto f6
	}
	goto fM
fN:
	vQ = *(*int32)(unsafe.Add(a, uint32(cU)+80))
	fz = vQ
	mx = mw << 2
f7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	vR = *(*int32)(unsafe.Add(a, uint32(fz)))
	if uint32(mr-vR) <= 1048575 {
		goto l
	}
	my = 4
	mz = mx - my
	if mz != 0 {
		fz = fz + my
		mx = mz
		goto f7
	}
	goto fO
fP:
	m.StepsLeft = b - 1
	vT = Fn1535(m, aP, aO+156)
	a = m.M
	b = m.StepsLeft
	if vT == 0 {
		goto f5
	}
	goto fQ
fV:
	*(*int32)(unsafe.Add(a, uint32(bG)+156)) = 0
	goto l
fW:
	cV = mA
	goto fX
fY:
	mH = int32(1) << (uint(mG) % 32)
	goto fZ
aD:
	if uint32(fF) < 2 {
		goto z
	}
	if fF&1 != 0 {
		goto f8
	}
	*(*int32)(unsafe.Add(a, uint32(fG))) = 0
f9:
	v3 = *(*int32)(unsafe.Add(a, uint32(E)+12))
	mT = 1
	mU = v3 - mT
	*(*int32)(unsafe.Add(a, uint32(E)+12)) = mU
	v4 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	v5 = *(*int32)(unsafe.Add(a, uint32(E)+8))
	if v5 != 0 {
		goto ga
	}
	cW = 0
gb:
	if base.B2i32(uint32(cW) < 5)|base.B2i32(uint32(int32(uint32(cW)>>2)) < uint32(mU)) != 0 {
		goto z
	}
	m.StepsLeft = b - 1
	v6 = Fn1135(m, E, int32(uint32(cW)>>1))
	a = m.M
	b = m.StepsLeft
	goto z
f0:
	v0 = *(*int32)(unsafe.Add(a, uint32(mE+mI)))
	if v0 == fA {
		fF = fB
		fG = mF
		goto aD
	}
	goto f1
f3:
	v1 = *(*int32)(unsafe.Add(a, uint32(mI+fE<<2)))
	if v1 == fA {
		fF = fD
		fG = mO
		goto aD
	}
	goto f4
f8:
	mS = 1
	*(*int32)(unsafe.Add(a, uint32(fG))) = mS
	v2 = *(*int32)(unsafe.Add(a, uint32(E)+16))
	*(*int32)(unsafe.Add(a, uint32(E)+16)) = v2 + mS
	goto f9
ga:
	cW = mT << (uint(32-v4) % 32)
	goto gb
d6:
	aQ = m4 + cY
gc:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Y = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if Y == 0 {
		goto f
	}
	cZ = Y & -1048576
	m5 = *(*int32)(unsafe.Add(a, uint32(cZ)))
	if m5 == 0 {
		goto gd
	}
	bI = m5
ge:
	*(*int32)(unsafe.Add(a, uint32(c)+40)) = aQ
	wi = int32(*(*uint8)(unsafe.Add(a, uint32(bI)+273)))
	if wi != 1 {
		goto f
	}
	wj = *(*int32)(unsafe.Add(a, uint32(bI)+156))
	if wj == aQ {
		goto gf
	}
	F = bI + 128
	wk = *(*int32)(unsafe.Add(a, uint32(F)+12))
	if wk == 0 {
		goto f
	}
	bJ = *(*int32)(unsafe.Add(a, uint32(F)+8))
	m8 = -2
	fL = *(*int32)(unsafe.Add(a, uint32(c+40)))
	m9 = fL * -480352335
	if uint32(m9) <= 1 {
		goto gg
	}
	c0 = m9 & m8
gh:
	na = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	nb = int32(uint32(c0) >> (uint(na) % 32))
	nc = nb << 2
	nd = bJ + nc
	fM = *(*int32)(unsafe.Add(a, uint32(nd)))
	if fM == 0 {
		goto f
	}
	ne = 32 - na
	if bJ != 0 {
		goto gi
	}
	nf = 0
gj:
	ng = bJ + nf<<2
	if c0 == fM&-2 {
		goto gk
	}
gl:
	nh = -1
	ni = int32(int64(nh<<(uint(ne)%32)) ^ int64(nh))
	nj = ni & (nb + 1)
	nk = bJ + nj<<2
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	if nl == 0 {
		goto f
	}
	fN = 2
	fO = nl
	fP = nj
	nm = nk
gm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if c0 == fO&-2 {
		goto gn
	}
gp:
	nn = (fN + fP) & ni
	no = bJ + nn<<2
	np = *(*int32)(unsafe.Add(a, uint32(no)))
	if np != 0 {
		fN = fN + 1
		fO = np
		fP = nn
		nm = no
		goto gm
	}
f:
	nt = aQ + 4
	if uint32(nt) < uint32(cY) {
		aQ = nt
		goto gc
	}
	ws = *(*int32)(unsafe.Add(a, uint32(aM)+16))
	fS = ws
	goto d7
gd:
	fJ = *(*int32)(unsafe.Add(a, uint32(cZ)+32))
	v9 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(fJ)+8))))
	if v9 == 0 {
		goto f
	}
	wa = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(cZ+int32(uint32(Y)>>6)&16380-192)))))
	if int32(uint32(wa)>>(uint(int32(uint32(Y)>>3))%32))&1 != 0 {
		fK = Y
		goto aE
	}
	wb = int32(*(*uint8)(unsafe.Add(a, uint32(fJ)+16)))
	if wb == 1 {
		goto gq
	}
gr:
	wf = *(*int32)(unsafe.Add(a, uint32(fJ)+4))
	wg = int32(*(*uint8)(unsafe.Add(a, uint32(Y&-4096)+4)))
	wh = *(*int32)(unsafe.Add(a, uint32(wg<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, wf, Y, wh)
	a = m.M
	b = m.StepsLeft
	m6 = *(*int32)(unsafe.Add(a, uint32(aQ)))
	if m6 == 0 {
		goto f
	}
	fK = m6
aE:
	m7 = *(*int32)(unsafe.Add(a, uint32(fK&-1048576)))
	if m7 == 0 {
		goto f
	}
	bI = m7
	goto ge
gq:
	wc = *(*int32)(unsafe.Add(a, uint32(cZ)+4))
	wd = *(*int32)(unsafe.Add(a, uint32(wc)+68))
	we = *(*int32)(unsafe.Add(a, uint32(eM)))
	if wd != we {
		fK = Y
		goto aE
	}
	goto gr
gf:
	*(*int32)(unsafe.Add(a, uint32(bI)+156)) = 0
	goto f
gg:
	c0 = m8
	goto gh
gi:
	nf = int32(1) << (uint(ne) % 32)
	goto gj
aF:
	if uint32(fQ) < 2 {
		goto f
	}
	if fQ&1 != 0 {
		goto gs
	}
	*(*int32)(unsafe.Add(a, uint32(fR))) = 0
gt:
	wo = *(*int32)(unsafe.Add(a, uint32(F)+12))
	nr = 1
	ns = wo - nr
	*(*int32)(unsafe.Add(a, uint32(F)+12)) = ns
	wp = int32(*(*uint8)(unsafe.Add(a, uint32(F))))
	wq = *(*int32)(unsafe.Add(a, uint32(F)+8))
	if wq != 0 {
		goto gu
	}
	c1 = 0
gv:
	if base.B2i32(uint32(c1) < 5)|base.B2i32(uint32(int32(uint32(c1)>>2)) < uint32(ns)) != 0 {
		goto f
	}
	m.StepsLeft = b - 1
	wr = Fn1135(m, F, int32(uint32(c1)>>1))
	a = m.M
	b = m.StepsLeft
	goto f
gk:
	wl = *(*int32)(unsafe.Add(a, uint32(nc+ng)))
	if wl == fL {
		fQ = fM
		fR = nd
		goto aF
	}
	goto gl
gn:
	wm = *(*int32)(unsafe.Add(a, uint32(ng+fP<<2)))
	if wm == fL {
		fQ = fO
		fR = nm
		goto aF
	}
	goto gp
gs:
	nq = 1
	*(*int32)(unsafe.Add(a, uint32(fR))) = nq
	wn = *(*int32)(unsafe.Add(a, uint32(F)+16))
	*(*int32)(unsafe.Add(a, uint32(F)+16)) = wn + nq
	goto gt
gu:
	c1 = nr << (uint(32-wp) % 32)
	goto gv
d8:
	wt = *(*int32)(unsafe.Add(a, uint32(c)+4))
	nz = wt
	nA = bK
	goto dW
d9:
	nu = 1
	*(*int32)(unsafe.Add(a, uint32(bK))) = nu
	wv = *(*int32)(unsafe.Add(a, uint32(c)+4))
	m.StepsLeft = b - 1
	ww = Fn1414(m, wv)
	a = m.M
	b = m.StepsLeft
	wx = *(*int32)(unsafe.Add(a, uint32(fT)+24))
	*(*int32)(unsafe.Add(a, uint32(fT)+24)) = wx + nu
	nv = ww
	goto ea
bO:
	if ri&-4294967296 != -523986010112 {
		goto gw
	}
	bL = 0
gx:
	wC = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	m.StepsLeft = b - 1
	Fn1062(m, wC)
	a = m.M
	b = m.StepsLeft
	nD = 0
	*(*int32)(unsafe.Add(a, uint32(bL)+16)) = nD
	CP = *(*int64)(unsafe.Add(a, uint32(bL)+8))
	*(*int64)(unsafe.Add(a, uint32(bL)+8)) = CP&-256 + 286
	*(*int32)(unsafe.Add(a, uint32(aS)+24)) = nD
	goto W
gw:
	bL = aS
	goto gx
bP:
	nF = 1
	wD = base.I32_div_u_s(nE|2, int32(3))
	fV = nF << (uint(0-base.I32_clz(wD-nF)) % 32)
	goto bQ
bR:
	wI = 1
	*(*uint8)(unsafe.Add(a, uint32(rH)+2322)) = uint8(wI)
	goto bS
bT:
	G = fW
	goto bU
bW:
	aT = Z
	goto N
bX:
	aT = Z
	goto N
bY:
	aT = Z
	goto N
bZ:
	wT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c3)))))
	fY = wT & -8
	goto b0
b1:
	wV = *(*int32)(unsafe.Add(a, uint32(aT)+8))
	if wV == 25436536 {
		aa = ag
		goto x
	}
	goto b2
b3:
	w3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c4+nM-192)))))
	if w3&f1 != 0 {
		goto q
	}
	w4 = *(*int32)(unsafe.Add(a, uint32(c4)+32))
	w5 = *(*int32)(unsafe.Add(a, uint32(w4)+4))
	w6 = int32(*(*uint8)(unsafe.Add(a, uint32(G&-4096)+4)))
	w7 = *(*int32)(unsafe.Add(a, uint32(w6<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, w5, fW, w7)
	a = m.M
	b = m.StepsLeft
	goto q
b4:
	if rl&-4294967296 != -523986010112 {
		goto gy
	}
	nR = 0
gz:
	xf = *(*int32)(unsafe.Add(a, uint32(U)+uint32(_consts[21])))
	m.StepsLeft = b - 1
	m.T0[nQ].(func(*base.Module, int32, int32, int32))(m, nR, fZ, xf)
	a = m.M
	b = m.StepsLeft
	goto b5
gy:
	nR = base.I32_wrap_i64(rl)
	goto gz
bo:
	nV = 1
	xi = base.I32_div_u_s(nU|2, int32(3))
	f3 = nV << (uint(0-base.I32_clz(xi-nV)) % 32)
	goto bp
bq:
	c6 = int32(1) << (uint(32-xm) % 32)
	goto br
gA:
	CE = m.G0
	ae = CE - 1056
	m.G0 = ae
	*(*int32)(unsafe.Add(a, uint32(ae)+16)) = 8467431
	hm = ae + 32
	m.StepsLeft = b - 1
	Fn3720(m, hm, 8452071, ae+16)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ae)+8)) = 1669
	*(*int32)(unsafe.Add(a, uint32(ae)+4)) = 8466099
	*(*int32)(unsafe.Add(a, uint32(ae))) = hm
	CF = *(*int32)(unsafe.Add(a, _consts[6]))
	m.StepsLeft = b - 1
	Fn973(m, CF, 8631474, ae)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, _consts[0])) = hm
	base.Wasm_trap_unreachable()
	for {
	}
bu:
	xq = m.G1
	P = bN
	an = c8
	ab = xq + 172
	d = n
	aU = bO
gB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dB = *(*int64)(unsafe.Add(a, uint32(an)+8))
	dC = base.I64_extend_i32_u(an + 9)
	if dB == dC {
		goto gC
	}
	nW = base.I32_wrap_i64(dB)
	if dB&1 == 0 {
		goto gD
	}
	nX = nW & -2
gE:
	nY = nX
	rn = dB
gF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	dD = *(*int64)(unsafe.Add(a, uint32(nY)))
	xr = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+20)) = uint8(xr)
	bR = base.I32_wrap_i64(rn) & -2
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bR
	if bR == 0 {
		goto gG
	}
	xt = *(*int32)(unsafe.Add(a, uint32(P)))
	xu = *(*int32)(unsafe.Add(a, uint32(xt)+12))
	m.StepsLeft = b - 1
	xv = m.T0[xu].(func(*base.Module, int32, int32, int32) int32)(m, P, d+40, 8521682)
	a = m.M
	b = m.StepsLeft
	xw = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+20)) = uint8(xw)
	if xv != 0 {
		goto X
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = bR
	f5 = bR + 16
	ce = *(*int64)(unsafe.Add(a, uint32(f5)))
	if ce&-4294967296 == -523986010112 {
		goto X
	}
	f6 = bR + 24
	cf = *(*int64)(unsafe.Add(a, uint32(f6)))
	ao = base.I32_wrap_i64(ce)
	if ao&1 == 0 {
		goto gH
	}
	*(*int64)(unsafe.Add(a, uint32(ao&-2)+8)) = cf
r:
	aV = base.I32_wrap_i64(cf)
	if aV&1 == 0 {
		goto gI
	}
	*(*int64)(unsafe.Add(a, uint32(aV&-2))) = ce
s:
	rq = *(*int64)(unsafe.Add(a, uint32(f5)))
	if uint64(rq) < 18446743571198377984 {
		goto D
	}
	bU = base.I32_wrap_i64(rq)
	dc = bU & -1048576
	yw = *(*int32)(unsafe.Add(a, uint32(dc)))
	if yw != 0 {
		goto D
	}
	gf = *(*int32)(unsafe.Add(a, uint32(dc)+32))
	yx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gf)+8))))
	if yx == 0 {
		goto D
	}
	yy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dc+int32(uint32(bU)>>6)&16380-192)))))
	if int32(uint32(yy)>>(uint(int32(uint32(bU)>>3))%32))&1 != 0 {
		goto D
	}
	yz = int32(*(*uint8)(unsafe.Add(a, uint32(gf)+16)))
	if yz == 1 {
		goto gJ
	}
gK:
	yD = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	yE = int32(*(*uint8)(unsafe.Add(a, uint32(bU&-4096)+4)))
	yF = *(*int32)(unsafe.Add(a, uint32(yE<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, yD, bU, yF)
	a = m.M
	b = m.StepsLeft
D:
	*(*int64)(unsafe.Add(a, uint32(f5))) = -523986010112
	rr = *(*int64)(unsafe.Add(a, uint32(f6)))
	if uint64(rr) < 18446743571198377984 {
		goto E
	}
	bV = base.I32_wrap_i64(rr)
	dd = bV & -1048576
	yG = *(*int32)(unsafe.Add(a, uint32(dd)))
	if yG != 0 {
		goto E
	}
	gg = *(*int32)(unsafe.Add(a, uint32(dd)+32))
	yH = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gg)+8))))
	if yH == 0 {
		goto E
	}
	yI = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dd+int32(uint32(bV)>>6)&16380-192)))))
	if int32(uint32(yI)>>(uint(int32(uint32(bV)>>3))%32))&1 != 0 {
		goto E
	}
	yJ = int32(*(*uint8)(unsafe.Add(a, uint32(gg)+16)))
	if yJ == 1 {
		goto gL
	}
gM:
	yN = *(*int32)(unsafe.Add(a, uint32(gg)+4))
	yO = int32(*(*uint8)(unsafe.Add(a, uint32(bV&-4096)+4)))
	yP = *(*int32)(unsafe.Add(a, uint32(yO<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, yN, bV, yP)
	a = m.M
	b = m.StepsLeft
E:
	*(*int64)(unsafe.Add(a, uint32(f6))) = -523986010112
X:
	of = base.I32_wrap_i64(dD)
	if dD&1 == 0 {
		goto gN
	}
	og = of & -2
gO:
	if dD != dC {
		nY = og
		rn = dD
		goto gF
	}
gC:
	CQ = *(*int64)(unsafe.Add(a, uint32(an)))
	yQ = 1
	*(*uint8)(unsafe.Add(a, uint32(P)+20)) = uint8(yQ)
	if uint64(CQ) <= 18446743571198377983 {
		goto gP
	}
	*(*int32)(unsafe.Add(a, uint32(d)+76)) = P
	*(*int32)(unsafe.Add(a, uint32(d)+72)) = 8424552
	CR = *(*int64)(unsafe.Add(a, uint32(an)))
	*(*int64)(unsafe.Add(a, uint32(d)+64)) = CR
	yS = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+63)) = uint8(yS)
	*(*int32)(unsafe.Add(a, uint32(d)+36)) = d + 63
	*(*int32)(unsafe.Add(a, uint32(d)+32)) = d + 72
	*(*int32)(unsafe.Add(a, uint32(d)+28)) = d + 76
	m.StepsLeft = b - 1
	Fn3522(m, d+40, d - -64, d+28)
	a = m.M
	b = m.StepsLeft
	yT = int32(*(*uint8)(unsafe.Add(a, uint32(d)+48)))
	if yT == 0 {
		goto aG
	}
	rs = *(*int64)(unsafe.Add(a, uint32(d)+40))
	CS = *(*int64)(unsafe.Add(a, uint32(d)+64))
	if rs == CS {
		goto aG
	}
	*(*int64)(unsafe.Add(a, uint32(an))) = rs
aG:
	yU = int32(*(*uint8)(unsafe.Add(a, uint32(d)+63)))
	yV = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+20)) = uint8(yV)
	if yU != 0 {
		goto aH
	}
	dE = *(*int64)(unsafe.Add(a, uint32(an+8)))
	if dC != dE {
		goto gQ
	}
gR:
	Cz = *(*int32)(unsafe.Add(a, uint32(d)+20))
	m.StepsLeft = b - 1
	Fn3456(m, Cz, d+4)
	a = m.M
	b = m.StepsLeft
	CA = 1
	*(*uint8)(unsafe.Add(a, uint32(d)+25)) = uint8(CA)
aH:
	CB = *(*int32)(unsafe.Add(a, uint32(d)+4))
	CC = *(*int32)(unsafe.Add(a, uint32(d)+8))
	q8 = *(*int32)(unsafe.Add(a, uint32(d)+12))
	bd = CB + 24
	dz = CC + 4
gS:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if uint32(q8) <= uint32(bd) {
		goto gT
	}
	CD = *(*int32)(unsafe.Add(a, uint32(dz)))
	if uint32(CD) < 2 {
		bd = bd + 24
		dz = dz + 4
		goto gS
	}
gT:
	*(*int32)(unsafe.Add(a, uint32(d)+8)) = dz
	*(*int32)(unsafe.Add(a, uint32(d)+4)) = bd
	if q8 != bd {
		an = bd
		goto gB
	}
	hl = d
	goto bv
gD:
	nX = nW + 16
	goto gE
gG:
	xs = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+20)) = uint8(xs)
	goto X
gH:
	nZ = ao + 24
	ro = *(*int64)(unsafe.Add(a, uint32(nZ)))
	if uint64(ro) < 18446743571198377984 {
		goto F
	}
	bS = base.I32_wrap_i64(ro)
	c9 = bS & -1048576
	xx = *(*int32)(unsafe.Add(a, uint32(c9)))
	if xx != 0 {
		goto F
	}
	f7 = *(*int32)(unsafe.Add(a, uint32(c9)+32))
	xy = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(f7)+8))))
	if xy == 0 {
		goto F
	}
	xz = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(c9+int32(uint32(bS)>>6)&16380-192)))))
	if int32(uint32(xz)>>(uint(int32(uint32(bS)>>3))%32))&1 != 0 {
		goto F
	}
	xA = int32(*(*uint8)(unsafe.Add(a, uint32(f7)+16)))
	if xA == 1 {
		goto gU
	}
gV:
	xE = *(*int32)(unsafe.Add(a, uint32(f7)+4))
	xF = int32(*(*uint8)(unsafe.Add(a, uint32(bS&-4096)+4)))
	xG = *(*int32)(unsafe.Add(a, uint32(xF<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, xE, bS, xG)
	a = m.M
	b = m.StepsLeft
F:
	*(*int64)(unsafe.Add(a, uint32(nZ))) = cf
	if uint64(cf) < 18446743571198377984 {
		goto r
	}
	f = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(cf)&-1048576)))
	if f == 0 {
		goto r
	}
	n0 = *(*int32)(unsafe.Add(a, uint32(f)+188))
	if n0 != ao {
		goto Y
	}
	da = *(*int32)(unsafe.Add(a, uint32(f)+192))
	if 2 <= uint32(da) {
		goto gW
	}
	xI = *(*int32)(unsafe.Add(a, uint32(f)+196))
	n1 = xI + da
	if n1 == 0 {
		goto Y
	}
	f8 = n1
gX:
	n2 = base.B2i32(da != 0)
	*(*int32)(unsafe.Add(a, uint32(f)+192)) = n2
	n3 = 2
	if uint32(f8) <= uint32(n3) {
		goto gY
	}
	n4 = f8
gZ:
	*(*int32)(unsafe.Add(a, uint32(f)+196)) = n4 - n2
	goto r
gU:
	xB = *(*int32)(unsafe.Add(a, uint32(c9)+4))
	xC = *(*int32)(unsafe.Add(a, uint32(xB)+68))
	xD = *(*int32)(unsafe.Add(a, uint32(ab)))
	if xC != xD {
		goto F
	}
	goto gV
Y:
	xJ = int32(*(*uint8)(unsafe.Add(a, uint32(f)+273)))
	if xJ != 1 {
		goto r
	}
	xK = *(*int32)(unsafe.Add(a, uint32(ao&-1048576)))
	if xK != 0 {
		goto r
	}
	if n0 != 0 {
		goto g0
	}
g1:
	*(*int64)(unsafe.Add(a, uint32(f)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(f)+188)) = ao
	xM = *(*int32)(unsafe.Add(a, uint32(f)+172))
	xN = *(*int32)(unsafe.Add(a, uint32(f)+184))
	if uint32(xM) < uint32(xN) {
		goto r
	}
	xO = int32(*(*uint8)(unsafe.Add(a, uint32(f)+272)))
	if xO == 0 {
		goto g2
	}
g3:
	Q = *(*int32)(unsafe.Add(a, uint32(f)+256))
	n6 = *(*int32)(unsafe.Add(a, uint32(Q)+144))
	xR = *(*int32)(unsafe.Add(a, uint32(n6)))
	xS = *(*int32)(unsafe.Add(a, uint32(xR)+968))
	if xS == 3 {
		goto aI
	}
	xT = *(*int32)(unsafe.Add(a, uint32(Q)+204))
	if xT != 99 {
		goto aI
	}
	xU = *(*int32)(unsafe.Add(a, uint32(Q)))
	*(*int32)(unsafe.Add(a, uint32(Q)+208)) = xU
	xV = *(*int32)(unsafe.Add(a, uint32(Q)+20))
	f9 = xV - 1
	n7 = *(*int32)(unsafe.Add(a, uint32(Q)+12))
	if uint32(n7) <= uint32(f9) {
		goto g4
	}
	xW = *(*int32)(unsafe.Add(a, uint32(Q)+8))
	xX = *(*int32)(unsafe.Add(a, uint32(xW+f9<<2)))
	*(*int32)(unsafe.Add(a, uint32(Q)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(Q))) = xX - -1048576
	xY = *(*int32)(unsafe.Add(a, uint32(n6)))
	ga = *(*int32)(unsafe.Add(a, uint32(xY)+68))
	xZ = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ga)+1260)), base.Ui32(int32(1))))
	x0 = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ga)+1276)), uint32(x0))
	m.StepsLeft = b - 1
	Fn7353(m, ga)
	a = m.M
	b = m.StepsLeft
aI:
	goto r
gW:
	if da != 2 {
		goto Y
	}
	xH = *(*int32)(unsafe.Add(a, uint32(f)+196))
	f8 = xH + 2
	goto gX
gY:
	n4 = n3
	goto gZ
g0:
	m.StepsLeft = b - 1
	xL = Fn1126(m, f+160, f+188)
	a = m.M
	b = m.StepsLeft
	if xL == 0 {
		goto M
	}
	goto g1
g2:
	n5 = 1
	*(*uint8)(unsafe.Add(a, uint32(f)+272)) = uint8(n5)
	xP = *(*int32)(unsafe.Add(a, uint32(f)+252))
	xQ = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(xP)+2284)), base.Ui32(n5)))
	goto g3
g4:
	m.StepsLeft = b - 1
	Fn10874(m, f9, n7)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gI:
	n8 = aV + 16
	rp = *(*int64)(unsafe.Add(a, uint32(n8)))
	if uint64(rp) < 18446743571198377984 {
		goto G
	}
	bT = base.I32_wrap_i64(rp)
	db = bT & -1048576
	x1 = *(*int32)(unsafe.Add(a, uint32(db)))
	if x1 != 0 {
		goto G
	}
	gb = *(*int32)(unsafe.Add(a, uint32(db)+32))
	x2 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gb)+8))))
	if x2 == 0 {
		goto G
	}
	x3 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(db+int32(uint32(bT)>>6)&16380-192)))))
	if int32(uint32(x3)>>(uint(int32(uint32(bT)>>3))%32))&1 != 0 {
		goto G
	}
	x4 = int32(*(*uint8)(unsafe.Add(a, uint32(gb)+16)))
	if x4 == 1 {
		goto g5
	}
g6:
	x8 = *(*int32)(unsafe.Add(a, uint32(gb)+4))
	x9 = int32(*(*uint8)(unsafe.Add(a, uint32(bT&-4096)+4)))
	ya = *(*int32)(unsafe.Add(a, uint32(x9<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, x8, bT, ya)
	a = m.M
	b = m.StepsLeft
G:
	*(*int64)(unsafe.Add(a, uint32(n8))) = ce
	if uint64(ce) < 18446743571198377984 {
		goto s
	}
	g = *(*int32)(unsafe.Add(a, uint32(ao&-1048576)))
	if g == 0 {
		goto s
	}
	n9 = *(*int32)(unsafe.Add(a, uint32(g)+188))
	if n9 != aV {
		goto g7
	}
	yb = *(*int32)(unsafe.Add(a, uint32(g)+192))
	switch yb {
	case 0:
		goto g8
	case 1:
		goto g9
	default:
	}
g7:
	ye = int32(*(*uint8)(unsafe.Add(a, uint32(g)+273)))
	if ye != 1 {
		goto s
	}
	yf = *(*int32)(unsafe.Add(a, uint32(aV&-1048576)))
	if yf != 0 {
		goto s
	}
	if n9 != 0 {
		goto ha
	}
hb:
	*(*int64)(unsafe.Add(a, uint32(g)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(g)+188)) = aV
	yh = *(*int32)(unsafe.Add(a, uint32(g)+172))
	yi = *(*int32)(unsafe.Add(a, uint32(g)+184))
	if uint32(yh) < uint32(yi) {
		goto s
	}
	yj = int32(*(*uint8)(unsafe.Add(a, uint32(g)+272)))
	if yj == 0 {
		goto hc
	}
hd:
	R = *(*int32)(unsafe.Add(a, uint32(g)+256))
	od = *(*int32)(unsafe.Add(a, uint32(R)+144))
	ym = *(*int32)(unsafe.Add(a, uint32(od)))
	yn = *(*int32)(unsafe.Add(a, uint32(ym)+968))
	if yn == 3 {
		goto aJ
	}
	yo = *(*int32)(unsafe.Add(a, uint32(R)+204))
	if yo != 99 {
		goto aJ
	}
	yp = *(*int32)(unsafe.Add(a, uint32(R)))
	*(*int32)(unsafe.Add(a, uint32(R)+208)) = yp
	yq = *(*int32)(unsafe.Add(a, uint32(R)+20))
	gd = yq - 1
	oe = *(*int32)(unsafe.Add(a, uint32(R)+12))
	if uint32(oe) <= uint32(gd) {
		goto he
	}
	yr = *(*int32)(unsafe.Add(a, uint32(R)+8))
	ys = *(*int32)(unsafe.Add(a, uint32(yr+gd<<2)))
	*(*int32)(unsafe.Add(a, uint32(R)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(R))) = ys - -1048576
	yt = *(*int32)(unsafe.Add(a, uint32(od)))
	ge = *(*int32)(unsafe.Add(a, uint32(yt)+68))
	yu = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(ge)+1260)), base.Ui32(int32(1))))
	yv = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(ge)+1276)), uint32(yv))
	m.StepsLeft = b - 1
	Fn7353(m, ge)
	a = m.M
	b = m.StepsLeft
aJ:
	goto s
g5:
	x5 = *(*int32)(unsafe.Add(a, uint32(db)+4))
	x6 = *(*int32)(unsafe.Add(a, uint32(x5)+68))
	x7 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if x6 != x7 {
		goto G
	}
	goto g6
aK:
	*(*int32)(unsafe.Add(a, uint32(g)+192)) = 0
	oa = 1
	if uint32(gc) <= uint32(oa) {
		goto hf
	}
	ob = gc
hg:
	*(*int32)(unsafe.Add(a, uint32(g)+196)) = ob
	goto s
g8:
	yd = *(*int32)(unsafe.Add(a, uint32(g)+196))
	gc = yd
	goto aK
g9:
	yc = *(*int32)(unsafe.Add(a, uint32(g)+196))
	gc = yc + 1
	goto aK
hf:
	ob = oa
	goto hg
ha:
	m.StepsLeft = b - 1
	yg = Fn1126(m, g+160, g+188)
	a = m.M
	b = m.StepsLeft
	if yg == 0 {
		goto M
	}
	goto hb
hc:
	oc = 1
	*(*uint8)(unsafe.Add(a, uint32(g)+272)) = uint8(oc)
	yk = *(*int32)(unsafe.Add(a, uint32(g)+252))
	yl = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(yk)+2284)), base.Ui32(oc)))
	goto hd
he:
	m.StepsLeft = b - 1
	Fn10874(m, gd, oe)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
gJ:
	yA = *(*int32)(unsafe.Add(a, uint32(dc)+4))
	yB = *(*int32)(unsafe.Add(a, uint32(yA)+68))
	yC = *(*int32)(unsafe.Add(a, uint32(ab)))
	if yB != yC {
		goto D
	}
	goto gK
gL:
	yK = *(*int32)(unsafe.Add(a, uint32(dd)+4))
	yL = *(*int32)(unsafe.Add(a, uint32(yK)+68))
	yM = *(*int32)(unsafe.Add(a, uint32(ab)))
	if yL != yM {
		goto E
	}
	goto gM
gN:
	og = of + 16
	goto gO
gP:
	yR = 0
	*(*uint8)(unsafe.Add(a, uint32(P)+20)) = uint8(yR)
	goto aH
gQ:
	oh = base.I32_wrap_i64(dE)
	if dE&1 == 0 {
		goto hh
	}
	oi = oh & -2
hi:
	oj = oi
	rt = dE
hj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bW = base.I32_wrap_i64(rt)
	dF = *(*int64)(unsafe.Add(a, uint32(oj)))
	ac = bW & -2
	gh = ac + 16
	cg = *(*int64)(unsafe.Add(a, uint32(gh)))
	if cg&-4294967296 != -523986010112 {
		goto hk
	}
hl:
	b1 = bW & -1048576
	Af = *(*int32)(unsafe.Add(a, uint32(b1)))
	if Af != 0 {
		goto t
	}
	gu = int32(uint32(bW) >> 3)
	gv = int32(1) << (uint(gu) % 32)
	gw = b1 - -64
	oA = int32(uint32(bW)>>8) & 4095 << 2
	Ag = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gw+oA-256)))))
	if gv&Ag != 0 {
		goto t
	}
	Ah = *(*int32)(unsafe.Add(a, uint32(ac)))
	oB = *(*int32)(unsafe.Add(a, uint32(Ah&-1048576)+32))
	Ai = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(oB)+8))))
	if Ai != 0 {
		goto hm
	}
	Ao = *(*int32)(unsafe.Add(a, uint32(oB)+12))
	if Ao == 1 {
		goto t
	}
	Ap = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gw+int32(uint32(gu)>>3)&16380-256)))))
	if Ap&gv != 0 {
		goto t
	}
	oC = 1
	oD = gu&131071 + oC
	Aq = 0
	Ar = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gw+int32(uint32(oD)>>3)&32764-256)))))
	if int32(uint32(Ar)>>(uint(oD)%32))&oC == Aq {
		goto t
	}
	As = *(*int32)(unsafe.Add(a, uint32(aU)+3444))
	if As == 0 {
		goto V
	}
	At = *(*int32)(unsafe.Add(a, uint32(aU)+3440))
	Au = *(*int32)(unsafe.Add(a, uint32(At)))
	m.StepsLeft = b - 1
	Fn3524(m, Au, ac)
	a = m.M
	b = m.StepsLeft
t:
	ry = *(*int64)(unsafe.Add(a, uint32(ac+32)))
	gx = base.I32_wrap_i64(ry)
	if ry&-4294967296 != -523986010112 {
		goto hn
	}
	H = 0
ho:
	rz = *(*int64)(unsafe.Add(a, uint32(H+32)))
	k = base.I32_wrap_i64(rz)
	if rz&-4294967296 != -523986010112 {
		goto hp
	}
	b2 = 0
hq:
	oE = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	Av = *(*int32)(unsafe.Add(a, uint32(k)+8))
	if oE == Av {
		goto hr
	}
	qI = oE
hs:
	BS = *(*int32)(unsafe.Add(a, uint32(k)))
	qJ = BS + qI<<2
	*(*int32)(unsafe.Add(a, uint32(qJ))) = ac
	if ac == 0 {
		goto A
	}
	ba = *(*int32)(unsafe.Add(a, uint32(b1)))
	if ba == 0 {
		goto A
	}
	*(*int32)(unsafe.Add(a, uint32(d)+40)) = qJ
	bb = ba + 128
	qK = d + 40
	BT = int32(*(*uint8)(unsafe.Add(a, uint32(ba)+273)))
	if BT != 1 {
		goto A
	}
	qL = *(*int32)(unsafe.Add(a, uint32(qK)))
	dw = *(*int32)(unsafe.Add(a, uint32(ba)+256))
	qM = *(*int32)(unsafe.Add(a, uint32(dw)+12))
	if qM != 0 {
		goto ht
	}
hu:
	qQ = *(*int32)(unsafe.Add(a, uint32(dw)+84))
	if qQ != 0 {
		goto hv
	}
hw:
	BY = *(*int32)(unsafe.Add(a, uint32(bb)+28))
	if BY != 0 {
		goto hx
	}
hy:
	*(*int32)(unsafe.Add(a, uint32(bb)+28)) = 0
	B0 = *(*int32)(unsafe.Add(a, uint32(qK)))
	*(*int32)(unsafe.Add(a, uint32(bb)+28)) = B0
	B1 = *(*int32)(unsafe.Add(a, uint32(bb)+12))
	B2 = *(*int32)(unsafe.Add(a, uint32(bb)+24))
	if uint32(B1) < uint32(B2) {
		goto A
	}
	m.StepsLeft = b - 1
	Fn3388(m, ba, 20)
	a = m.M
	b = m.StepsLeft
A:
	B3 = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	*(*int32)(unsafe.Add(a, uint32(b2)+4)) = B3 + 1
	B4 = *(*int32)(unsafe.Add(a, uint32(gx)))
	qU = *(*int32)(unsafe.Add(a, uint32(B4&-1048576)+32))
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+12))
	if 4294967292 < uint32(qV-4) {
		goto Z
	}
	qW = H + 40
	B5 = *(*int32)(unsafe.Add(a, uint32(qW)))
	if B5 != 0 {
		goto Z
	}
	rA = *(*int64)(unsafe.Add(a, uint32(H+48)))
	rB = *(*int64)(unsafe.Add(a, uint32(H+24)))
	if rB&-4294967296 == -523986010112 {
		hh = 0
		goto aL
	}
	qX = 0
	qY = base.I32_wrap_i64(rB)
	if qY == qX {
		hh = qX
		goto aL
	}
	ad = qY
hz:
	dG++
	if dG&8191 == 0 {
		base.SpinRelax()
	}
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	qZ = *(*int32)(unsafe.Add(a, uint32(ad)))
	B6 = int32(*(*uint8)(unsafe.Add(a, uint32(qZ)+4)))
	if B6&48 != 0 {
		goto hA
	}
	B7 = *(*int32)(unsafe.Add(a, uint32(ad)+8))
	B8 = *(*int32)(unsafe.Add(a, uint32(B7)+4))
	if B8 != 25437567 {
		goto hB
	}
	B9 = *(*int32)(unsafe.Add(a, uint32(ad&-1048576)+4))
	Ca = *(*int32)(unsafe.Add(a, uint32(B9)+672))
	Cb = *(*int32)(unsafe.Add(a, uint32(qZ)))
	Cc = *(*int32)(unsafe.Add(a, uint32(Cb)))
	if Ca == Cc {
		goto hC
	}
	hf = 0
	dx = *(*int32)(unsafe.Add(a, uint32(ad+16)))
	if dx == hf {
		bc = hf
		goto R
	}
	Cd = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dx)))))
	if Cd&1 != 0 {
		goto hD
	}
	hg = dx
hE:
	if hg != 0 {
		ad = hg
		goto hz
	}
	bc = hf
R:
	q0 = *(*int32)(unsafe.Add(a, uint32(bc)))
	Cf = int32(*(*uint8)(unsafe.Add(a, uint32(q0)+4)))
	if Cf&48 == 0 {
		goto hF
	}
hG:
	Ch = *(*int32)(unsafe.Add(a, uint32(q0)))
	Ci = *(*int32)(unsafe.Add(a, uint32(Ch)+4))
	Cj = *(*int32)(unsafe.Add(a, uint32(Ci)+72))
	hh = Cj
aL:
	dy = H & -1048576
	Ck = *(*int32)(unsafe.Add(a, uint32(dy)))
	if Ck != 0 {
		goto u
	}
	hi = int32(uint32(H) >> 3)
	hj = int32(1) << (uint(hi) % 32)
	hk = dy - -64
	q1 = int32(uint32(H)>>8) & 4095 << 2
	Cl = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hk+q1-256)))))
	if hj&Cl != 0 {
		goto u
	}
	Cm = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(qU)+8))))
	if Cm != 0 {
		goto hH
	}
	if qV == 1 {
		goto u
	}
	Cs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hk+int32(uint32(hi)>>3)&16380-256)))))
	if Cs&hj != 0 {
		goto u
	}
	q2 = 1
	q3 = hi&131071 + q2
	Ct = 0
	Cu = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(hk+int32(uint32(q3)>>3)&32764-256)))))
	if int32(uint32(Cu)>>(uint(q3)%32))&q2 == Ct {
		goto u
	}
	Cv = *(*int32)(unsafe.Add(a, uint32(aU)+3444))
	if Cv == 0 {
		goto V
	}
	Cw = *(*int32)(unsafe.Add(a, uint32(aU)+3440))
	Cx = *(*int32)(unsafe.Add(a, uint32(Cw)))
	m.StepsLeft = b - 1
	Fn3524(m, Cx, H)
	a = m.M
	b = m.StepsLeft
u:
	q4 = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[20])))
	if q4 != 0 {
		goto hI
	}
hJ:
	*(*int64)(unsafe.Add(a, uint32(qW))) = -515396075519
Z:
	q6 = base.I32_wrap_i64(dF)
	if dF&1 == 0 {
		goto hK
	}
	q7 = q6 & -2
hL:
	if dF != dC {
		oj = q7
		rt = dF
		goto hj
	}
	goto gR
hh:
	oi = oh + 16
	goto hi
hk:
	gi = ac + 24
	ch = *(*int64)(unsafe.Add(a, uint32(gi)))
	ap = base.I32_wrap_i64(cg)
	if ap&1 == 0 {
		goto hM
	}
	*(*int64)(unsafe.Add(a, uint32(ap&-2)+8)) = ch
v:
	aW = base.I32_wrap_i64(ch)
	if aW&1 == 0 {
		goto hN
	}
	*(*int64)(unsafe.Add(a, uint32(aW&-2))) = cg
w:
	rw = *(*int64)(unsafe.Add(a, uint32(gh)))
	if uint64(rw) < 18446743571198377984 {
		goto H
	}
	bZ = base.I32_wrap_i64(rw)
	dh = bZ & -1048576
	zV = *(*int32)(unsafe.Add(a, uint32(dh)))
	if zV != 0 {
		goto H
	}
	gs = *(*int32)(unsafe.Add(a, uint32(dh)+32))
	zW = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gs)+8))))
	if zW == 0 {
		goto H
	}
	zX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dh+int32(uint32(bZ)>>6)&16380-192)))))
	if int32(uint32(zX)>>(uint(int32(uint32(bZ)>>3))%32))&1 != 0 {
		goto H
	}
	zY = int32(*(*uint8)(unsafe.Add(a, uint32(gs)+16)))
	if zY == 1 {
		goto hO
	}
hP:
	z2 = *(*int32)(unsafe.Add(a, uint32(gs)+4))
	z3 = int32(*(*uint8)(unsafe.Add(a, uint32(bZ&-4096)+4)))
	z4 = *(*int32)(unsafe.Add(a, uint32(z3<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, z2, bZ, z4)
	a = m.M
	b = m.StepsLeft
H:
	*(*int64)(unsafe.Add(a, uint32(gh))) = -523986010112
	rx = *(*int64)(unsafe.Add(a, uint32(gi)))
	if uint64(rx) < 18446743571198377984 {
		goto I
	}
	b0 = base.I32_wrap_i64(rx)
	di = b0 & -1048576
	z5 = *(*int32)(unsafe.Add(a, uint32(di)))
	if z5 != 0 {
		goto I
	}
	gt = *(*int32)(unsafe.Add(a, uint32(di)+32))
	z6 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gt)+8))))
	if z6 == 0 {
		goto I
	}
	z7 = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(di+int32(uint32(b0)>>6)&16380-192)))))
	if int32(uint32(z7)>>(uint(int32(uint32(b0)>>3))%32))&1 != 0 {
		goto I
	}
	z8 = int32(*(*uint8)(unsafe.Add(a, uint32(gt)+16)))
	if z8 == 1 {
		goto hQ
	}
hR:
	Ac = *(*int32)(unsafe.Add(a, uint32(gt)+4))
	Ad = int32(*(*uint8)(unsafe.Add(a, uint32(b0&-4096)+4)))
	Ae = *(*int32)(unsafe.Add(a, uint32(Ad<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, Ac, b0, Ae)
	a = m.M
	b = m.StepsLeft
I:
	*(*int64)(unsafe.Add(a, uint32(gi))) = -523986010112
	goto hl
hM:
	ok = ap + 24
	ru = *(*int64)(unsafe.Add(a, uint32(ok)))
	if uint64(ru) < 18446743571198377984 {
		goto J
	}
	bX = base.I32_wrap_i64(ru)
	de = bX & -1048576
	yW = *(*int32)(unsafe.Add(a, uint32(de)))
	if yW != 0 {
		goto J
	}
	gj = *(*int32)(unsafe.Add(a, uint32(de)+32))
	yX = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gj)+8))))
	if yX == 0 {
		goto J
	}
	yY = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(de+int32(uint32(bX)>>6)&16380-192)))))
	if int32(uint32(yY)>>(uint(int32(uint32(bX)>>3))%32))&1 != 0 {
		goto J
	}
	yZ = int32(*(*uint8)(unsafe.Add(a, uint32(gj)+16)))
	if yZ == 1 {
		goto hS
	}
hT:
	y3 = *(*int32)(unsafe.Add(a, uint32(gj)+4))
	y4 = int32(*(*uint8)(unsafe.Add(a, uint32(bX&-4096)+4)))
	y5 = *(*int32)(unsafe.Add(a, uint32(y4<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, y3, bX, y5)
	a = m.M
	b = m.StepsLeft
J:
	*(*int64)(unsafe.Add(a, uint32(ok))) = ch
	if uint64(ch) < 18446743571198377984 {
		goto v
	}
	h = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(ch)&-1048576)))
	if h == 0 {
		goto v
	}
	ol = *(*int32)(unsafe.Add(a, uint32(h)+188))
	if ol != ap {
		goto aa
	}
	df = *(*int32)(unsafe.Add(a, uint32(h)+192))
	if 2 <= uint32(df) {
		goto hU
	}
	y7 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	om = y7 + df
	if om == 0 {
		goto aa
	}
	gk = om
hV:
	on = base.B2i32(df != 0)
	*(*int32)(unsafe.Add(a, uint32(h)+192)) = on
	oo = 2
	if uint32(gk) <= uint32(oo) {
		goto hW
	}
	op = gk
hX:
	*(*int32)(unsafe.Add(a, uint32(h)+196)) = op - on
	goto v
hS:
	y0 = *(*int32)(unsafe.Add(a, uint32(de)+4))
	y1 = *(*int32)(unsafe.Add(a, uint32(y0)+68))
	y2 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if y1 != y2 {
		goto J
	}
	goto hT
aa:
	y8 = int32(*(*uint8)(unsafe.Add(a, uint32(h)+273)))
	if y8 != 1 {
		goto v
	}
	y9 = *(*int32)(unsafe.Add(a, uint32(ap&-1048576)))
	if y9 != 0 {
		goto v
	}
	if ol != 0 {
		goto hY
	}
hZ:
	*(*int64)(unsafe.Add(a, uint32(h)+192)) = 4294967297
	*(*int32)(unsafe.Add(a, uint32(h)+188)) = ap
	zb = *(*int32)(unsafe.Add(a, uint32(h)+172))
	zc = *(*int32)(unsafe.Add(a, uint32(h)+184))
	if uint32(zb) < uint32(zc) {
		goto v
	}
	zd = int32(*(*uint8)(unsafe.Add(a, uint32(h)+272)))
	if zd == 0 {
		goto h0
	}
h1:
	S = *(*int32)(unsafe.Add(a, uint32(h)+256))
	or = *(*int32)(unsafe.Add(a, uint32(S)+144))
	zg = *(*int32)(unsafe.Add(a, uint32(or)))
	zh = *(*int32)(unsafe.Add(a, uint32(zg)+968))
	if zh == 3 {
		goto aM
	}
	zi = *(*int32)(unsafe.Add(a, uint32(S)+204))
	if zi != 99 {
		goto aM
	}
	zj = *(*int32)(unsafe.Add(a, uint32(S)))
	*(*int32)(unsafe.Add(a, uint32(S)+208)) = zj
	zk = *(*int32)(unsafe.Add(a, uint32(S)+20))
	gl = zk - 1
	os = *(*int32)(unsafe.Add(a, uint32(S)+12))
	if uint32(os) <= uint32(gl) {
		goto h2
	}
	zl = *(*int32)(unsafe.Add(a, uint32(S)+8))
	zm = *(*int32)(unsafe.Add(a, uint32(zl+gl<<2)))
	*(*int32)(unsafe.Add(a, uint32(S)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(S))) = zm - -1048576
	zn = *(*int32)(unsafe.Add(a, uint32(or)))
	gm = *(*int32)(unsafe.Add(a, uint32(zn)+68))
	zo = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(gm)+1260)), base.Ui32(int32(1))))
	zp = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(gm)+1276)), uint32(zp))
	m.StepsLeft = b - 1
	Fn7353(m, gm)
	a = m.M
	b = m.StepsLeft
aM:
	goto v
hU:
	if df != 2 {
		goto aa
	}
	y6 = *(*int32)(unsafe.Add(a, uint32(h)+196))
	gk = y6 + 2
	goto hV
hW:
	op = oo
	goto hX
hY:
	m.StepsLeft = b - 1
	za = Fn1126(m, h+160, h+188)
	a = m.M
	b = m.StepsLeft
	if za == 0 {
		goto M
	}
	goto hZ
h0:
	oq = 1
	*(*uint8)(unsafe.Add(a, uint32(h)+272)) = uint8(oq)
	ze = *(*int32)(unsafe.Add(a, uint32(h)+252))
	zf = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(ze)+2284)), base.Ui32(oq)))
	goto h1
h2:
	m.StepsLeft = b - 1
	Fn10874(m, gl, os)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hN:
	ot = aW + 16
	rv = *(*int64)(unsafe.Add(a, uint32(ot)))
	if uint64(rv) < 18446743571198377984 {
		goto K
	}
	bY = base.I32_wrap_i64(rv)
	dg = bY & -1048576
	zq = *(*int32)(unsafe.Add(a, uint32(dg)))
	if zq != 0 {
		goto K
	}
	gn = *(*int32)(unsafe.Add(a, uint32(dg)+32))
	zr = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gn)+8))))
	if zr == 0 {
		goto K
	}
	zs = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dg+int32(uint32(bY)>>6)&16380-192)))))
	if int32(uint32(zs)>>(uint(int32(uint32(bY)>>3))%32))&1 != 0 {
		goto K
	}
	zt = int32(*(*uint8)(unsafe.Add(a, uint32(gn)+16)))
	if zt == 1 {
		goto h3
	}
h4:
	zx = *(*int32)(unsafe.Add(a, uint32(gn)+4))
	zy = int32(*(*uint8)(unsafe.Add(a, uint32(bY&-4096)+4)))
	zz = *(*int32)(unsafe.Add(a, uint32(zy<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, zx, bY, zz)
	a = m.M
	b = m.StepsLeft
K:
	*(*int64)(unsafe.Add(a, uint32(ot))) = cg
	if uint64(cg) < 18446743571198377984 {
		goto w
	}
	i = *(*int32)(unsafe.Add(a, uint32(ap&-1048576)))
	if i == 0 {
		goto w
	}
	ou = *(*int32)(unsafe.Add(a, uint32(i)+188))
	if ou != aW {
		goto h5
	}
	zA = *(*int32)(unsafe.Add(a, uint32(i)+192))
	switch zA {
	case 0:
		goto h6
	case 1:
		goto h7
	default:
	}
h5:
	zD = int32(*(*uint8)(unsafe.Add(a, uint32(i)+273)))
	if zD != 1 {
		goto w
	}
	zE = *(*int32)(unsafe.Add(a, uint32(aW&-1048576)))
	if zE != 0 {
		goto w
	}
	if ou != 0 {
		goto h8
	}
h9:
	*(*int64)(unsafe.Add(a, uint32(i)+192)) = 4294967296
	*(*int32)(unsafe.Add(a, uint32(i)+188)) = aW
	zG = *(*int32)(unsafe.Add(a, uint32(i)+172))
	zH = *(*int32)(unsafe.Add(a, uint32(i)+184))
	if uint32(zG) < uint32(zH) {
		goto w
	}
	zI = int32(*(*uint8)(unsafe.Add(a, uint32(i)+272)))
	if zI == 0 {
		goto ia
	}
ib:
	T = *(*int32)(unsafe.Add(a, uint32(i)+256))
	oy = *(*int32)(unsafe.Add(a, uint32(T)+144))
	zL = *(*int32)(unsafe.Add(a, uint32(oy)))
	zM = *(*int32)(unsafe.Add(a, uint32(zL)+968))
	if zM == 3 {
		goto aN
	}
	zN = *(*int32)(unsafe.Add(a, uint32(T)+204))
	if zN != 99 {
		goto aN
	}
	zO = *(*int32)(unsafe.Add(a, uint32(T)))
	*(*int32)(unsafe.Add(a, uint32(T)+208)) = zO
	zP = *(*int32)(unsafe.Add(a, uint32(T)+20))
	gq = zP - 1
	oz = *(*int32)(unsafe.Add(a, uint32(T)+12))
	if uint32(oz) <= uint32(gq) {
		goto ic
	}
	zQ = *(*int32)(unsafe.Add(a, uint32(T)+8))
	zR = *(*int32)(unsafe.Add(a, uint32(zQ+gq<<2)))
	*(*int32)(unsafe.Add(a, uint32(T)+204)) = 21
	*(*int32)(unsafe.Add(a, uint32(T))) = zR - -1048576
	zS = *(*int32)(unsafe.Add(a, uint32(oy)))
	gr = *(*int32)(unsafe.Add(a, uint32(zS)+68))
	zT = int32(base.AtomicRmwOrU32((*uint32)(unsafe.Add(a, uint32(gr)+1260)), base.Ui32(int32(1))))
	zU = -1
	atomic.StoreUint32((*uint32)(unsafe.Add(a, uint32(gr)+1276)), uint32(zU))
	m.StepsLeft = b - 1
	Fn7353(m, gr)
	a = m.M
	b = m.StepsLeft
aN:
	goto w
h3:
	zu = *(*int32)(unsafe.Add(a, uint32(dg)+4))
	zv = *(*int32)(unsafe.Add(a, uint32(zu)+68))
	zw = *(*int32)(unsafe.Add(a, uint32(ab)))
	if zv != zw {
		goto K
	}
	goto h4
aO:
	*(*int32)(unsafe.Add(a, uint32(i)+192)) = 0
	ov = 1
	if uint32(gp) <= uint32(ov) {
		goto id
	}
	ow = gp
ie:
	*(*int32)(unsafe.Add(a, uint32(i)+196)) = ow
	goto w
h6:
	zC = *(*int32)(unsafe.Add(a, uint32(i)+196))
	gp = zC
	goto aO
h7:
	zB = *(*int32)(unsafe.Add(a, uint32(i)+196))
	gp = zB + 1
	goto aO
id:
	ow = ov
	goto ie
h8:
	m.StepsLeft = b - 1
	zF = Fn1126(m, i+160, i+188)
	a = m.M
	b = m.StepsLeft
	if zF == 0 {
		goto M
	}
	goto h9
ia:
	ox = 1
	*(*uint8)(unsafe.Add(a, uint32(i)+272)) = uint8(ox)
	zJ = *(*int32)(unsafe.Add(a, uint32(i)+252))
	zK = int32(base.AtomicRmwAddU32((*uint32)(unsafe.Add(a, uint32(zJ)+2284)), base.Ui32(ox)))
	goto ib
ic:
	m.StepsLeft = b - 1
	Fn10874(m, gq, oz)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
hO:
	zZ = *(*int32)(unsafe.Add(a, uint32(dh)+4))
	z0 = *(*int32)(unsafe.Add(a, uint32(zZ)+68))
	z1 = *(*int32)(unsafe.Add(a, uint32(ab)))
	if z0 != z1 {
		goto H
	}
	goto hP
hQ:
	z9 = *(*int32)(unsafe.Add(a, uint32(di)+4))
	Aa = *(*int32)(unsafe.Add(a, uint32(z9)+68))
	Ab = *(*int32)(unsafe.Add(a, uint32(ab)))
	if Aa != Ab {
		goto I
	}
	goto hR
hm:
	Aj = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(b1+oA-192)))))
	if Aj&gv != 0 {
		goto t
	}
	Ak = *(*int32)(unsafe.Add(a, uint32(b1)+32))
	Al = *(*int32)(unsafe.Add(a, uint32(Ak)+4))
	Am = int32(*(*uint8)(unsafe.Add(a, uint32(bW&-4096)+4)))
	An = *(*int32)(unsafe.Add(a, uint32(Am<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, Al, ac, An)
	a = m.M
	b = m.StepsLeft
	goto t
hn:
	H = gx
	goto ho
hp:
	b2 = k
	goto hq
hr:
	Aw = m.G0
	o = Aw - 16
	m.G0 = o
	aX = *(*int32)(unsafe.Add(a, uint32(k)))
	if aX == k+12 {
		dk = 2
		goto aP
	}
	dj = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if dj == 0 {
		dk = 1
		goto aP
	}
	if 268435455 < uint32(dj) {
		dv = 0
		goto ab
	}
	gy = 1
	oF = 3
	oG = dj << (uint(oF) % 32)
	dk = dj<<(uint(gy)%32) | base.B2i32(uint32(oF) < uint32(gy<<(uint(0-base.I32_clz(oG-gy))%32)-oG))
aP:
	m.StepsLeft = b - 1
	b3 = Fn1061(m, dk<<2)
	a = m.M
	b = m.StepsLeft
	if k+12 == aX {
		goto ig
	}
	pI = 0
	if b3 == pI {
		dv = pI
		goto ab
	}
	Bb = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if Bb == 0 {
		hc = aX
		goto aQ
	}
	b9 = b3
	a4 = aX
ih:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gS = *(*int32)(unsafe.Add(a, uint32(a4)))
	*(*int32)(unsafe.Add(a, uint32(a4))) = 0
	if gS != 0 {
		goto ii
	}
	*(*int32)(unsafe.Add(a, uint32(b9))) = 0
aR:
	qf = 4
	qg = a4 + qf
	g2 = *(*int32)(unsafe.Add(a, uint32(k)))
	qh = *(*int32)(unsafe.Add(a, uint32(k)+4))
	qi = g2 + qh<<2
	if uint32(qg) < uint32(qi) {
		b9 = b9 + qf
		a4 = qg
		goto ih
	}
	if qh == 0 {
		goto ij
	}
	Bw = m.G1
	a7 = g2
ik:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a8 = *(*int32)(unsafe.Add(a, uint32(a7)))
	if a8 == 0 {
		goto g
	}
	a9 = a8 & -1048576
	qj = *(*int32)(unsafe.Add(a, uint32(a9)))
	if qj == 0 {
		goto il
	}
	cc = qj
im:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a7
	BG = int32(*(*uint8)(unsafe.Add(a, uint32(cc)+273)))
	if BG != 1 {
		goto g
	}
	BH = *(*int32)(unsafe.Add(a, uint32(cc)+156))
	if BH == a7 {
		goto in
	}
	L = cc + 128
	BI = *(*int32)(unsafe.Add(a, uint32(L)+12))
	if BI == 0 {
		goto g
	}
	cd = *(*int32)(unsafe.Add(a, uint32(L)+8))
	qm = -2
	g5 = *(*int32)(unsafe.Add(a, uint32(o+12)))
	qn = g5 * -480352335
	if uint32(qn) <= 1 {
		goto io
	}
	dt = qn & qm
ip:
	qo = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	qp = int32(uint32(dt) >> (uint(qo) % 32))
	qq = qp << 2
	qr = cd + qq
	g6 = *(*int32)(unsafe.Add(a, uint32(qr)))
	if g6 == 0 {
		goto g
	}
	qs = 32 - qo
	if cd != 0 {
		goto iq
	}
	qt = 0
ir:
	qu = cd + qt<<2
	if dt == g6&-2 {
		goto is
	}
it:
	qv = -1
	qw = int32(int64(qv<<(uint(qs)%32)) ^ int64(qv))
	qx = qw & (qp + 1)
	qy = cd + qx<<2
	qz = *(*int32)(unsafe.Add(a, uint32(qy)))
	if qz == 0 {
		goto g
	}
	g7 = 2
	g8 = qz
	g9 = qx
	qA = qy
iu:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dt == g8&-2 {
		goto iv
	}
iw:
	qB = (g7 + g9) & qw
	qC = cd + qB<<2
	qD = *(*int32)(unsafe.Add(a, uint32(qC)))
	if qD != 0 {
		g7 = g7 + 1
		g8 = qD
		g9 = qB
		qA = qC
		goto iu
	}
g:
	qH = a7 + 4
	if uint32(qH) < uint32(qi) {
		a7 = qH
		goto ik
	}
	BQ = *(*int32)(unsafe.Add(a, uint32(k)))
	hc = BQ
aQ:
	m.StepsLeft = b - 1
	Fn1062(m, hc)
	a = m.M
	b = m.StepsLeft
ac:
	*(*int32)(unsafe.Add(a, uint32(k)+8)) = dk
	*(*int32)(unsafe.Add(a, uint32(k))) = b3
	dv = 1
ab:
	m.G0 = o + 16
	if dv == 0 {
		goto gA
	}
	BR = *(*int32)(unsafe.Add(a, uint32(b2)+4))
	qI = BR
	goto hs
ig:
	oH = 0
	if b3 == oH {
		dv = oH
		goto ab
	}
	oI = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if oI == 0 {
		goto ac
	}
	b4 = b3
	aY = aX
ix:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	gz = *(*int32)(unsafe.Add(a, uint32(aY)))
	*(*int32)(unsafe.Add(a, uint32(aY))) = 0
	if gz != 0 {
		goto iy
	}
	*(*int32)(unsafe.Add(a, uint32(b4))) = 0
aS:
	pf = 4
	pg = aY + pf
	if uint32(pg) < uint32(aX+oI<<2) {
		b4 = b4 + pf
		aY = pg
		goto ix
	}
	ph = *(*int32)(unsafe.Add(a, uint32(k)+4))
	if ph == 0 {
		goto ac
	}
	pi = *(*int32)(unsafe.Add(a, uint32(k)))
	AR = m.G1
	a1 = pi
iz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a2 = *(*int32)(unsafe.Add(a, uint32(a1)))
	if a2 == 0 {
		goto h
	}
	a3 = a2 & -1048576
	pj = *(*int32)(unsafe.Add(a, uint32(a3)))
	if pj == 0 {
		goto iA
	}
	b7 = pj
iB:
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a1
	A1 = int32(*(*uint8)(unsafe.Add(a, uint32(b7)+273)))
	if A1 != 1 {
		goto h
	}
	A2 = *(*int32)(unsafe.Add(a, uint32(b7)+156))
	if A2 == a1 {
		goto iC
	}
	J = b7 + 128
	A3 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	if A3 == 0 {
		goto h
	}
	b8 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	pm = -2
	gL = *(*int32)(unsafe.Add(a, uint32(o+12)))
	pn = gL * -480352335
	if uint32(pn) <= 1 {
		goto iD
	}
	do = pn & pm
iE:
	po = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	pp = int32(uint32(do) >> (uint(po) % 32))
	pq = pp << 2
	pr = b8 + pq
	gM = *(*int32)(unsafe.Add(a, uint32(pr)))
	if gM == 0 {
		goto h
	}
	ps = 32 - po
	if b8 != 0 {
		goto iF
	}
	pt = 0
iG:
	pu = b8 + pt<<2
	if do == gM&-2 {
		goto iH
	}
iI:
	pv = -1
	pw = int32(int64(pv<<(uint(ps)%32)) ^ int64(pv))
	px = pw & (pp + 1)
	py = b8 + px<<2
	pz = *(*int32)(unsafe.Add(a, uint32(py)))
	if pz == 0 {
		goto h
	}
	gN = 2
	gO = pz
	gP = px
	pA = py
iJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if do == gO&-2 {
		goto iK
	}
iL:
	pB = (gN + gP) & pw
	pC = b8 + pB<<2
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	if pD != 0 {
		gN = gN + 1
		gO = pD
		gP = pB
		pA = pC
		goto iJ
	}
h:
	pH = a1 + 4
	if uint32(pH) < uint32(pi+ph<<2) {
		a1 = pH
		goto iz
	}
	goto ac
iy:
	oJ = gz & -1048576
	b5 = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if b5 == 0 {
		goto o
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = aY
	Ax = int32(*(*uint8)(unsafe.Add(a, uint32(b5)+273)))
	if Ax != 1 {
		goto o
	}
	Ay = *(*int32)(unsafe.Add(a, uint32(b5)+156))
	if Ay == aY {
		goto iM
	}
	I = b5 + 128
	Az = *(*int32)(unsafe.Add(a, uint32(I)+12))
	if Az == 0 {
		goto o
	}
	b6 = *(*int32)(unsafe.Add(a, uint32(I)+8))
	oK = -2
	gA = *(*int32)(unsafe.Add(a, uint32(o+12)))
	oL = gA * -480352335
	if uint32(oL) <= 1 {
		goto iN
	}
	dl = oL & oK
iO:
	oM = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	oN = int32(uint32(dl) >> (uint(oM) % 32))
	oO = oN << 2
	oP = b6 + oO
	gB = *(*int32)(unsafe.Add(a, uint32(oP)))
	if gB == 0 {
		goto o
	}
	oQ = 32 - oM
	if b6 != 0 {
		goto iP
	}
	oR = 0
iQ:
	oS = b6 + oR<<2
	if dl == gB&-2 {
		goto iR
	}
iS:
	oT = -1
	oU = int32(int64(oT<<(uint(oQ)%32)) ^ int64(oT))
	oV = oU & (oN + 1)
	oW = b6 + oV<<2
	oX = *(*int32)(unsafe.Add(a, uint32(oW)))
	if oX == 0 {
		goto o
	}
	gC = 2
	gD = oX
	gE = oV
	oY = oW
iT:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dl == gD&-2 {
		goto iU
	}
iV:
	oZ = (gC + gE) & oU
	o0 = b6 + oZ<<2
	o1 = *(*int32)(unsafe.Add(a, uint32(o0)))
	if o1 != 0 {
		gC = gC + 1
		gD = o1
		gE = oZ
		oY = o0
		goto iT
	}
o:
	*(*int32)(unsafe.Add(a, uint32(b4))) = gz
	aZ = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if aZ == 0 {
		goto aS
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b4
	a0 = aZ + 128
	o5 = o + 12
	AH = int32(*(*uint8)(unsafe.Add(a, uint32(aZ)+273)))
	if AH != 1 {
		goto S
	}
	o6 = *(*int32)(unsafe.Add(a, uint32(o5)))
	dn = *(*int32)(unsafe.Add(a, uint32(aZ)+256))
	o7 = *(*int32)(unsafe.Add(a, uint32(dn)+12))
	if o7 != 0 {
		goto iW
	}
iX:
	pb = *(*int32)(unsafe.Add(a, uint32(dn)+84))
	if pb != 0 {
		goto iY
	}
iZ:
	AM = *(*int32)(unsafe.Add(a, uint32(a0)+28))
	if AM != 0 {
		goto i0
	}
i1:
	*(*int32)(unsafe.Add(a, uint32(a0)+28)) = 0
	AO = *(*int32)(unsafe.Add(a, uint32(o5)))
	*(*int32)(unsafe.Add(a, uint32(a0)+28)) = AO
	AP = *(*int32)(unsafe.Add(a, uint32(a0)+12))
	AQ = *(*int32)(unsafe.Add(a, uint32(a0)+24))
	if uint32(AP) < uint32(AQ) {
		goto S
	}
	m.StepsLeft = b - 1
	Fn3388(m, aZ, 20)
	a = m.M
	b = m.StepsLeft
S:
	goto aS
iM:
	*(*int32)(unsafe.Add(a, uint32(b5)+156)) = 0
	goto o
iN:
	dl = oK
	goto iO
iP:
	oR = int32(1) << (uint(oQ) % 32)
	goto iQ
aT:
	if uint32(gF) < 2 {
		goto o
	}
	if gF&1 != 0 {
		goto i2
	}
	*(*int32)(unsafe.Add(a, uint32(gG))) = 0
i3:
	AD = *(*int32)(unsafe.Add(a, uint32(I)+12))
	o3 = 1
	o4 = AD - o3
	*(*int32)(unsafe.Add(a, uint32(I)+12)) = o4
	AE = int32(*(*uint8)(unsafe.Add(a, uint32(I))))
	AF = *(*int32)(unsafe.Add(a, uint32(I)+8))
	if AF != 0 {
		goto i4
	}
	dm = 0
i5:
	if base.B2i32(uint32(dm) < 5)|base.B2i32(uint32(int32(uint32(dm)>>2)) < uint32(o4)) != 0 {
		goto o
	}
	m.StepsLeft = b - 1
	AG = Fn1135(m, I, int32(uint32(dm)>>1))
	a = m.M
	b = m.StepsLeft
	goto o
iR:
	AA = *(*int32)(unsafe.Add(a, uint32(oO+oS)))
	if AA == gA {
		gF = gB
		gG = oP
		goto aT
	}
	goto iS
iU:
	AB = *(*int32)(unsafe.Add(a, uint32(oS+gE<<2)))
	if AB == gA {
		gF = gD
		gG = oY
		goto aT
	}
	goto iV
i2:
	o2 = 1
	*(*int32)(unsafe.Add(a, uint32(gG))) = o2
	AC = *(*int32)(unsafe.Add(a, uint32(I)+16))
	*(*int32)(unsafe.Add(a, uint32(I)+16)) = AC + o2
	goto i3
i4:
	dm = o3 << (uint(32-AE) % 32)
	goto i5
i6:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
iW:
	AI = *(*int32)(unsafe.Add(a, uint32(dn)+8))
	gH = AI
	o8 = o7 << 2
i7:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AJ = *(*int32)(unsafe.Add(a, uint32(gH)))
	if uint32(o6-AJ) <= 1048575 {
		goto S
	}
	o9 = 4
	pa = o8 - o9
	if pa != 0 {
		gH = gH + o9
		o8 = pa
		goto i7
	}
	goto iX
iY:
	AK = *(*int32)(unsafe.Add(a, uint32(dn)+80))
	gI = AK
	pc = pb << 2
i8:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	AL = *(*int32)(unsafe.Add(a, uint32(gI)))
	if uint32(o6-AL) <= 1048575 {
		goto S
	}
	pd = 4
	pe = pc - pd
	if pe != 0 {
		gI = gI + pd
		pc = pe
		goto i8
	}
	goto iZ
i0:
	m.StepsLeft = b - 1
	AN = Fn1535(m, a0, aZ+156)
	a = m.M
	b = m.StepsLeft
	if AN == 0 {
		goto i6
	}
	goto i1
iA:
	gJ = *(*int32)(unsafe.Add(a, uint32(a3)+32))
	AS = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(gJ)+8))))
	if AS == 0 {
		goto h
	}
	AT = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a3+int32(uint32(a2)>>6)&16380-192)))))
	if int32(uint32(AT)>>(uint(int32(uint32(a2)>>3))%32))&1 != 0 {
		gK = a3
		goto aU
	}
	AU = int32(*(*uint8)(unsafe.Add(a, uint32(gJ)+16)))
	if AU == 1 {
		goto i9
	}
ja:
	AY = *(*int32)(unsafe.Add(a, uint32(gJ)+4))
	AZ = int32(*(*uint8)(unsafe.Add(a, uint32(a2&-4096)+4)))
	A0 = *(*int32)(unsafe.Add(a, uint32(AZ<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, AY, a2, A0)
	a = m.M
	b = m.StepsLeft
	pk = *(*int32)(unsafe.Add(a, uint32(a1)))
	if pk == 0 {
		goto h
	}
	gK = pk & -1048576
aU:
	pl = *(*int32)(unsafe.Add(a, uint32(gK)))
	if pl == 0 {
		goto h
	}
	b7 = pl
	goto iB
i9:
	AV = *(*int32)(unsafe.Add(a, uint32(a3)+4))
	AW = *(*int32)(unsafe.Add(a, uint32(AV)+68))
	AX = *(*int32)(unsafe.Add(a, uint32(AR+172)))
	if AW != AX {
		gK = a3
		goto aU
	}
	goto ja
iC:
	*(*int32)(unsafe.Add(a, uint32(b7)+156)) = 0
	goto h
iD:
	do = pm
	goto iE
iF:
	pt = int32(1) << (uint(ps) % 32)
	goto iG
aV:
	if uint32(gQ) < 2 {
		goto h
	}
	if gQ&1 != 0 {
		goto jb
	}
	*(*int32)(unsafe.Add(a, uint32(gR))) = 0
jc:
	A7 = *(*int32)(unsafe.Add(a, uint32(J)+12))
	pF = 1
	pG = A7 - pF
	*(*int32)(unsafe.Add(a, uint32(J)+12)) = pG
	A8 = int32(*(*uint8)(unsafe.Add(a, uint32(J))))
	A9 = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if A9 != 0 {
		goto jd
	}
	dp = 0
je:
	if base.B2i32(uint32(dp) < 5)|base.B2i32(uint32(int32(uint32(dp)>>2)) < uint32(pG)) != 0 {
		goto h
	}
	m.StepsLeft = b - 1
	Ba = Fn1135(m, J, int32(uint32(dp)>>1))
	a = m.M
	b = m.StepsLeft
	goto h
iH:
	A4 = *(*int32)(unsafe.Add(a, uint32(pq+pu)))
	if A4 == gL {
		gQ = gM
		gR = pr
		goto aV
	}
	goto iI
iK:
	A5 = *(*int32)(unsafe.Add(a, uint32(pu+gP<<2)))
	if A5 == gL {
		gQ = gO
		gR = pA
		goto aV
	}
	goto iL
jb:
	pE = 1
	*(*int32)(unsafe.Add(a, uint32(gR))) = pE
	A6 = *(*int32)(unsafe.Add(a, uint32(J)+16))
	*(*int32)(unsafe.Add(a, uint32(J)+16)) = A6 + pE
	goto jc
jd:
	dp = pF << (uint(32-A8) % 32)
	goto je
ii:
	pJ = gS & -1048576
	ca = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if ca == 0 {
		goto p
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = a4
	Bc = int32(*(*uint8)(unsafe.Add(a, uint32(ca)+273)))
	if Bc != 1 {
		goto p
	}
	Bd = *(*int32)(unsafe.Add(a, uint32(ca)+156))
	if Bd == a4 {
		goto jf
	}
	K = ca + 128
	Be = *(*int32)(unsafe.Add(a, uint32(K)+12))
	if Be == 0 {
		goto p
	}
	cb = *(*int32)(unsafe.Add(a, uint32(K)+8))
	pK = -2
	gT = *(*int32)(unsafe.Add(a, uint32(o+12)))
	pL = gT * -480352335
	if uint32(pL) <= 1 {
		goto jg
	}
	dq = pL & pK
jh:
	pM = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	pN = int32(uint32(dq) >> (uint(pM) % 32))
	pO = pN << 2
	pP = cb + pO
	gU = *(*int32)(unsafe.Add(a, uint32(pP)))
	if gU == 0 {
		goto p
	}
	pQ = 32 - pM
	if cb != 0 {
		goto ji
	}
	pR = 0
jj:
	pS = cb + pR<<2
	if dq == gU&-2 {
		goto jk
	}
jl:
	pT = -1
	pU = int32(int64(pT<<(uint(pQ)%32)) ^ int64(pT))
	pV = pU & (pN + 1)
	pW = cb + pV<<2
	pX = *(*int32)(unsafe.Add(a, uint32(pW)))
	if pX == 0 {
		goto p
	}
	gV = 2
	gW = pX
	gX = pV
	pY = pW
jm:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if dq == gW&-2 {
		goto jn
	}
jo:
	pZ = (gV + gX) & pU
	p0 = cb + pZ<<2
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)))
	if p1 != 0 {
		gV = gV + 1
		gW = p1
		gX = pZ
		pY = p0
		goto jm
	}
p:
	*(*int32)(unsafe.Add(a, uint32(b9))) = gS
	a5 = *(*int32)(unsafe.Add(a, uint32(pJ)))
	if a5 == 0 {
		goto aR
	}
	*(*int32)(unsafe.Add(a, uint32(o)+12)) = b9
	a6 = a5 + 128
	p5 = o + 12
	Bm = int32(*(*uint8)(unsafe.Add(a, uint32(a5)+273)))
	if Bm != 1 {
		goto T
	}
	p6 = *(*int32)(unsafe.Add(a, uint32(p5)))
	ds = *(*int32)(unsafe.Add(a, uint32(a5)+256))
	p7 = *(*int32)(unsafe.Add(a, uint32(ds)+12))
	if p7 != 0 {
		goto jp
	}
jq:
	qb = *(*int32)(unsafe.Add(a, uint32(ds)+84))
	if qb != 0 {
		goto jr
	}
js:
	Br = *(*int32)(unsafe.Add(a, uint32(a6)+28))
	if Br != 0 {
		goto jt
	}
ju:
	*(*int32)(unsafe.Add(a, uint32(a6)+28)) = 0
	Bt = *(*int32)(unsafe.Add(a, uint32(p5)))
	*(*int32)(unsafe.Add(a, uint32(a6)+28)) = Bt
	Bu = *(*int32)(unsafe.Add(a, uint32(a6)+12))
	Bv = *(*int32)(unsafe.Add(a, uint32(a6)+24))
	if uint32(Bu) < uint32(Bv) {
		goto T
	}
	m.StepsLeft = b - 1
	Fn3388(m, a5, 20)
	a = m.M
	b = m.StepsLeft
T:
	goto aR
jf:
	*(*int32)(unsafe.Add(a, uint32(ca)+156)) = 0
	goto p
jg:
	dq = pK
	goto jh
ji:
	pR = int32(1) << (uint(pQ) % 32)
	goto jj
aW:
	if uint32(gY) < 2 {
		goto p
	}
	if gY&1 != 0 {
		goto jv
	}
	*(*int32)(unsafe.Add(a, uint32(gZ))) = 0
jw:
	Bi = *(*int32)(unsafe.Add(a, uint32(K)+12))
	p3 = 1
	p4 = Bi - p3
	*(*int32)(unsafe.Add(a, uint32(K)+12)) = p4
	Bj = int32(*(*uint8)(unsafe.Add(a, uint32(K))))
	Bk = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if Bk != 0 {
		goto jx
	}
	dr = 0
jy:
	if base.B2i32(uint32(dr) < 5)|base.B2i32(uint32(int32(uint32(dr)>>2)) < uint32(p4)) != 0 {
		goto p
	}
	m.StepsLeft = b - 1
	Bl = Fn1135(m, K, int32(uint32(dr)>>1))
	a = m.M
	b = m.StepsLeft
	goto p
jk:
	Bf = *(*int32)(unsafe.Add(a, uint32(pO+pS)))
	if Bf == gT {
		gY = gU
		gZ = pP
		goto aW
	}
	goto jl
jn:
	Bg = *(*int32)(unsafe.Add(a, uint32(pS+gX<<2)))
	if Bg == gT {
		gY = gW
		gZ = pY
		goto aW
	}
	goto jo
jv:
	p2 = 1
	*(*int32)(unsafe.Add(a, uint32(gZ))) = p2
	Bh = *(*int32)(unsafe.Add(a, uint32(K)+16))
	*(*int32)(unsafe.Add(a, uint32(K)+16)) = Bh + p2
	goto jw
jx:
	dr = p3 << (uint(32-Bj) % 32)
	goto jy
jz:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
jp:
	Bn = *(*int32)(unsafe.Add(a, uint32(ds)+8))
	g0 = Bn
	p8 = p7 << 2
jA:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bo = *(*int32)(unsafe.Add(a, uint32(g0)))
	if uint32(p6-Bo) <= 1048575 {
		goto T
	}
	p9 = 4
	qa = p8 - p9
	if qa != 0 {
		g0 = g0 + p9
		p8 = qa
		goto jA
	}
	goto jq
jr:
	Bp = *(*int32)(unsafe.Add(a, uint32(ds)+80))
	g1 = Bp
	qc = qb << 2
jB:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	Bq = *(*int32)(unsafe.Add(a, uint32(g1)))
	if uint32(p6-Bq) <= 1048575 {
		goto T
	}
	qd = 4
	qe = qc - qd
	if qe != 0 {
		g1 = g1 + qd
		qc = qe
		goto jB
	}
	goto js
jt:
	m.StepsLeft = b - 1
	Bs = Fn1535(m, a6, a5+156)
	a = m.M
	b = m.StepsLeft
	if Bs == 0 {
		goto jz
	}
	goto ju
ij:
	hc = g2
	goto aQ
il:
	g3 = *(*int32)(unsafe.Add(a, uint32(a9)+32))
	Bx = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(g3)+8))))
	if Bx == 0 {
		goto g
	}
	By = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(a9+int32(uint32(a8)>>6)&16380-192)))))
	if int32(uint32(By)>>(uint(int32(uint32(a8)>>3))%32))&1 != 0 {
		g4 = a9
		goto aX
	}
	Bz = int32(*(*uint8)(unsafe.Add(a, uint32(g3)+16)))
	if Bz == 1 {
		goto jC
	}
jD:
	BD = *(*int32)(unsafe.Add(a, uint32(g3)+4))
	BE = int32(*(*uint8)(unsafe.Add(a, uint32(a8&-4096)+4)))
	BF = *(*int32)(unsafe.Add(a, uint32(BE<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, BD, a8, BF)
	a = m.M
	b = m.StepsLeft
	qk = *(*int32)(unsafe.Add(a, uint32(a7)))
	if qk == 0 {
		goto g
	}
	g4 = qk & -1048576
aX:
	ql = *(*int32)(unsafe.Add(a, uint32(g4)))
	if ql == 0 {
		goto g
	}
	cc = ql
	goto im
jC:
	BA = *(*int32)(unsafe.Add(a, uint32(a9)+4))
	BB = *(*int32)(unsafe.Add(a, uint32(BA)+68))
	BC = *(*int32)(unsafe.Add(a, uint32(Bw+172)))
	if BB != BC {
		g4 = a9
		goto aX
	}
	goto jD
in:
	*(*int32)(unsafe.Add(a, uint32(cc)+156)) = 0
	goto g
io:
	dt = qm
	goto ip
iq:
	qt = int32(1) << (uint(qs) % 32)
	goto ir
aY:
	if uint32(ha) < 2 {
		goto g
	}
	if ha&1 != 0 {
		goto jE
	}
	*(*int32)(unsafe.Add(a, uint32(hb))) = 0
jF:
	BM = *(*int32)(unsafe.Add(a, uint32(L)+12))
	qF = 1
	qG = BM - qF
	*(*int32)(unsafe.Add(a, uint32(L)+12)) = qG
	BN = int32(*(*uint8)(unsafe.Add(a, uint32(L))))
	BO = *(*int32)(unsafe.Add(a, uint32(L)+8))
	if BO != 0 {
		goto jG
	}
	du = 0
jH:
	if base.B2i32(uint32(du) < 5)|base.B2i32(uint32(int32(uint32(du)>>2)) < uint32(qG)) != 0 {
		goto g
	}
	m.StepsLeft = b - 1
	BP = Fn1135(m, L, int32(uint32(du)>>1))
	a = m.M
	b = m.StepsLeft
	goto g
is:
	BJ = *(*int32)(unsafe.Add(a, uint32(qq+qu)))
	if BJ == g5 {
		ha = g6
		hb = qr
		goto aY
	}
	goto it
iv:
	BK = *(*int32)(unsafe.Add(a, uint32(qu+g9<<2)))
	if BK == g5 {
		ha = g8
		hb = qA
		goto aY
	}
	goto iw
jE:
	qE = 1
	*(*int32)(unsafe.Add(a, uint32(hb))) = qE
	BL = *(*int32)(unsafe.Add(a, uint32(L)+16))
	*(*int32)(unsafe.Add(a, uint32(L)+16)) = BL + qE
	goto jF
jG:
	du = qF << (uint(32-BN) % 32)
	goto jH
jI:
	m.StepsLeft = b - 1
	Fn6691(m, 8579281)
	a = m.M
	b = m.StepsLeft
	base.Wasm_trap_unreachable()
	for {
	}
ht:
	BU = *(*int32)(unsafe.Add(a, uint32(dw)+8))
	hd = BU
	qN = qM << 2
jJ:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BV = *(*int32)(unsafe.Add(a, uint32(hd)))
	if uint32(qL-BV) <= 1048575 {
		goto A
	}
	qO = 4
	qP = qN - qO
	if qP != 0 {
		hd = hd + qO
		qN = qP
		goto jJ
	}
	goto hu
hv:
	BW = *(*int32)(unsafe.Add(a, uint32(dw)+80))
	he = BW
	qR = qQ << 2
jK:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	BX = *(*int32)(unsafe.Add(a, uint32(he)))
	if uint32(qL-BX) <= 1048575 {
		goto A
	}
	qS = 4
	qT = qR - qS
	if qT != 0 {
		he = he + qS
		qR = qT
		goto jK
	}
	goto hw
hx:
	m.StepsLeft = b - 1
	BZ = Fn1535(m, bb, ba+156)
	a = m.M
	b = m.StepsLeft
	if BZ == 0 {
		goto jI
	}
	goto hy
hA:
	bc = ad
	goto R
hB:
	bc = ad
	goto R
hC:
	bc = ad
	goto R
hD:
	Ce = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dx)))))
	hg = Ce & -8
	goto hE
hF:
	Cg = *(*int32)(unsafe.Add(a, uint32(bc)+8))
	if Cg == 25436536 {
		goto Z
	}
	goto hG
hH:
	Cn = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(dy+q1-192)))))
	if Cn&hj != 0 {
		goto u
	}
	Co = *(*int32)(unsafe.Add(a, uint32(dy)+32))
	Cp = *(*int32)(unsafe.Add(a, uint32(Co)+4))
	Cq = int32(*(*uint8)(unsafe.Add(a, uint32(H&-4096)+4)))
	Cr = *(*int32)(unsafe.Add(a, uint32(Cq<<2)+uint32(_consts[7])))
	m.StepsLeft = b - 1
	Fn3508(m, Cp, gx, Cr)
	a = m.M
	b = m.StepsLeft
	goto u
hI:
	if rA&-4294967296 != -523986010112 {
		goto jL
	}
	q5 = 0
jM:
	Cy = *(*int32)(unsafe.Add(a, uint32(aU)+uint32(_consts[21])))
	m.StepsLeft = b - 1
	m.T0[q4].(func(*base.Module, int32, int32, int32))(m, q5, hh, Cy)
	a = m.M
	b = m.StepsLeft
	goto hJ
jL:
	q5 = base.I32_wrap_i64(rA)
	goto jM
hK:
	q7 = q6 + 16
	goto hL
}
func Fn4806(m *base.Module, l0 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var l, hz, c, aP, hA, aQ, hB, hC, aR, hD, cG, cH, d, cI, hE, cJ int32
	var aS, cK, aT, hF, ai, aj, cL, cM, cN, ak, cO, cP, cQ, cR, hG, hH int32
	var T, hI, hJ, U, i, aU, hK, aV, cS, aW, hL, aX, cT, hM, aY, hN int32
	var cU, x, cV, hO, hP, hQ, cW, hR, hS, hT, cX, hU, hV, aZ, hW, hX int32
	var hY, cY, hZ, h0, h1, h2, f, h3, j, h4, h5, t, h6, al, h7, cZ int32
	var h8, c0, am, c1, h9, c2, c3, c4, F, ia, ib, c5, ic, id, ie, ig int32
	var u, c6, an, ih, ii, c7, ij, ik, il, im, in, io, ip, iq, ir, V int32
	var c8, c9, da, a0, is, db, it, W, iu, iv, iw, dc, a1, dd, ix, iy int32
	var iz, iA, iB, iC, iD, ao, de, iE, iF, iG, df, iH, iI, iJ, dg, iK int32
	var iL, a2, iM, iN, iO, dh, iP, iQ, iR, iS, iT, di, iU, iV, iW, dj int32
	var iX, iY, iZ, dk, i0, i1, i2, dl, i3, i4, dm, i5, i6, a3, i7, i8 int32
	var i9, dn, ja, do, dp, a4, dq, dr, jb, jc, o, jd, a5, je, jf, jg int32
	var jh, ji, jj, a6, a7, a8, ds, jk, jl, jm, dt, jn, jo, jp, du, jq int32
	var jr, a9, js, jt, ju, dv, jv, jw, jx, jy, jz, dw, dx, jA, jB, jC int32
	var dy, jD, jE, jF, jG, jH, jI, jJ, jK, dz, dA, jL, jM, jN, dB, jO int32
	var jP, jQ, dC, jR, jS, ba, jT, jU, jV, dD, jW, jX, jY, jZ, ap, j0 int32
	var j1, dE, bb, bc, dF, j2, j3, j4, dG, j5, j6, j7, dH, j8, j9, bd int32
	var ka, kb, kc, dI, kd, ke, kf, kg, kh, dJ, dK, ki, kj, kk, dL, kl int32
	var km, kn, dM, ko, be, kp, kq, p, G, H, bf, bg, kr, dN, ks, kt int32
	var dO, ku, kv, kw, dP, dQ, bh, kx, ky, dR, kz, kA, kB, dS, kC, kD int32
	var kE, dT, kF, kG, bi, kH, kI, kJ, dU, kK, kL, kM, kN, kO, dV, kP int32
	var kQ, kR, dW, kS, kT, kU, I, dX, aq, ar, kV, kW, kX, kY, dY, dZ int32
	var kZ, d0, bj, k0, d1, k1, d2, bk, as, k2, bl, k3, d3, bm, r, d4 int32
	var d5, d6, k4, J, bn, bo, bp, k5, k6, bq, k7, k8, k9, d7, br, bs int32
	var la, bt, at, au, lb, lc, q, av, d8, ld, le, lf, d9, y, ea, lg int32
	var aw, lh, li, lj, lk, bu, bv, ll, lm, ln, lo, lp, eb, bw, ec, lq int32
	var lr, ls, ed, lt, lu, lv, ee, lw, lx, bx, ly, lz, lA, ef, lB, lC int32
	var lD, lE, lF, eg, lG, lH, lI, eh, lJ, lK, lL, ei, ej, k, lM, by int32
	var X, bz, lN, ek, el, em, bA, lO, en, ax, lP, lQ, K, bB, bC, bD int32
	var lR, lS, bE, lT, lU, lV, bF, bG, lW, bH, ay, az, lX, lY, eo, ep int32
	var lZ, l1, l2, eq, l3, l4, l5, er, l6, l7, bI, l8, l9, ma, es, mb int32
	var mc, md, me, mf, aA, et, mg, mh, mi, eu, mj, mk, ml, ev, mm, mn int32
	var bJ, mo, mp, mq, ew, mr, ms, mt, mu, mv, ex, mw, mx, my, ey, mz int32
	var mA, mB, ez, mC, mD, bK, mE, mF, mG, eA, mH, mI, mJ, mK, mL, mM int32
	var eB, aB, eC, aC, mN, eD, mO, mP, eE, mQ, mR, mS, eF, mT, mU, bL int32
	var mV, mW, mX, eG, mY, mZ, m0, m1, m2, m3, m4, eH, m5, m6, m7, eI int32
	var m8, m9, bM, na, nb, nc, eJ, nd, ne, nf, ng, nh, ni, nj, nk, nl int32
	var eK, z, eL, nm, aD, nn, no, np, nq, bN, bO, nr, ns, nt, nu, nv int32
	var eM, nw, nx, ny, eN, eO, nz, nA, nB, eP, nC, nD, nE, eQ, nF, nG int32
	var bP, nH, nI, nJ, eR, nK, nL, nM, nN, nO, bQ, eS, nP, nQ, nR, eT int32
	var nS, nT, nU, eU, nV, nW, bR, nX, nY, nZ, eV, n0, n1, n2, n3, n4 int32
	var eW, n5, n6, n7, eX, n8, n9, oa, g, bS, ob, oc, od, oe, eY, of int32
	var og, eZ, oh, e0, oi, oj, ok, ol, om, on, L, Y, oo, op, oq, or int32
	var os, ot, ou, ov, ow, e1, ox, oy, oz, oA, e2, oB, bT, e3, oC, bU int32
	var oD, oE, e4, oF, oG, oH, bV, e5, oI, oJ, oK, oL, oM, oN, e6, oO int32
	var oP, oQ, oR, oS, oT, e7, oU, oV, e8, e9, oW, fa, bW, bX, fb, oX int32
	var oY, oZ, fc, o0, o1, o2, fd, o3, o4, bY, o5, o6, o7, fe, o8, o9 int32
	var pa, pb, pc, ff, pd, pe, pf, fg, pg, ph, pi, aE, pj, fh, h, Z int32
	var pk, pl, pm, pn, N, fi, po, pp, bZ, O, aa, pq, pr, aF, ps, pt int32
	var fj, pu, b0, pv, pw, fk, px, fl, py, b1, pz, pA, fm, A, aG, pB int32
	var pC, pD, pE, pF, pG, pH, fn, pI, b2, b3, pJ, pK, fo, pL, fp, pM int32
	var fq, fr, pN, ab, pO, pP, pQ, pR, pS, fs, pT, s, b4, pU, pV, ft int32
	var pW, fu, pX, b5, fv, fw, pY, pZ, p0, p1, b6, p2, fx, p3, fy, p4 int32
	var p5, p6, p7, p8, p9, qa, qb, b7, qc, qd, fz, qe, fA, qf, qg, qh int32
	var fB, fC, qi, qj, qk, fD, ql, qm, qn, fE, qo, qp, b8, qq, qr, qs int32
	var fF, qt, qu, qv, qw, qx, fG, qy, qz, qA, qB, qC, fH, fI, qD, qE int32
	var qF, fJ, qG, qH, qI, fK, qJ, qK, b9, qL, qM, qN, fL, qO, qP, qQ int32
	var qR, qS, fM, ca, cb, qT, fN, cc, qU, qV, fO, qW, fP, qX, aH, qY int32
	var qZ, fQ, cd, fR, q0, q1, q2, fS, q3, q4, q5, fT, q6, q7, ce, q8 int32
	var q9, ra, fU, rb, rc, rd, re, rf, fV, fW, fX, rg, rh, ri, fY, rj int32
	var rk, rl, fZ, rm, rn, cf, ro, rp, rq, f0, rr, rs, rt, ru, rv, f1 int32
	var cg, f2, rw, ch, f3, rx, ry, rz, f4, rA, rB, rC, f5, rD, rE, ci int32
	var rF, rG, rH, f6, rI, rJ, rK, rL, rM, f7, f8, f9, ga, rN, rO, rP int32
	var gb, rQ, rR, rS, gc, gd, aI, rT, B, ge, rU, rV, rW, gf, rX, rY int32
	var rZ, r0, r1, r2, r3, r4, r5, r6, r7, r8, r9, aJ, gg, sa, sb, sc int32
	var sd, se, cj, gh, sf, sg, sh, gi, si, sj, sk, gj, sl, sm, ck, sn int32
	var so, sp, gk, sq, sr, ss, st, su, gl, P, gm, sv, sw, sx, gn, sy int32
	var sz, sA, sB, sC, sD, sE, cl, sF, sG, gp, C, gq, sH, sI, sJ, gr int32
	var sK, aK, gs, sL, sM, sN, gt, sO, sP, sQ, gu, sR, sS, cm, sT, sU int32
	var sV, gv, sW, sX, sY, sZ, s0, gw, gx, s1, s2, s3, gy, s4, s5, s6 int32
	var gz, s7, s8, cn, s9, ta, tb, gA, tc, td, te, tf, tg, th, gB, ti int32
	var tj, tk, tl, gC, tm, gD, co, cp, gE, tn, to, tp, gF, tq, tr, ts int32
	var gG, tt, tu, cq, tv, tw, tx, gH, ty, tz, tA, tB, tC, gI, tD, tE int32
	var tF, gJ, tG, tH, tI, gK, tJ, gL, cr, cs, gM, tK, tL, tM, gN, tN int32
	var tO, tP, gO, tQ, tR, ct, tS, tT, tU, gP, tV, tW, tX, tY, tZ, gQ int32
	var gR, t0, t1, t2, gS, t3, t4, t5, gT, gU, gV, t6, t7, gW, t8, gX int32
	var cu, cv, gY, t9, ua, ub, gZ, uc, ud, ue, g0, uf, ug, cw, uh, ui int32
	var uj, g1, uk, ul, um, un, uo, g2, up, uq, ur, g3, us, ut, uu, cx int32
	var uv, e, ac, g4, uw, g5, cy, ux, g6, uy, uz, uA, uB, ad, uC, uD int32
	var uE, g7, g8, g9, ha, hb, hc, uF, hd, uG, he, uH, uI, uJ, hf, D int32
	var uK, uL, hg, hh, uM, uN, uO, uP, uQ, uR, aL, cz, uS, hi, uT, uU int32
	var uV, uW, uX, uY, uZ, hj, ae, Q, R, cA, u0, hk, E, hl, u1, u2 int32
	var aM, u3, u4, u5, hm, v, n, u6, u7, af, u8, u9 int32
	var w, ag, hn, ho, S, aN, hp, cB, hq, hr, cC, cD, hs, ht, hu, hv int64
	var cE, hw, hx, hy, cF, va, vb int64
	var aO, ah float64
	_, _ = hA, h7
	l = 0
	hz = m.G0
	c = hz - 48
	m.G0 = c
	aP = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	hA = base.B2i32(aP == 7)
	if aP == 7 {
		goto an
	}
	aQ = 3
ao:
	hB = *(*int32)(unsafe.Add(a, uint32(l0)+72))
	*(*int32)(unsafe.Add(a, uint32(l0)+72)) = aQ + hB
	hC = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = aQ + hC
	*(*int32)(unsafe.Add(a, uint32(c)+36)) = 2
	aR = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	hD = *(*int32)(unsafe.Add(a, uint32(aR)+48))
	*(*int32)(unsafe.Add(a, uint32(aR)+48)) = c + 28
	*(*int32)(unsafe.Add(a, uint32(c)+28)) = aR + 48
	*(*int32)(unsafe.Add(a, uint32(c)+32)) = hD
	cG = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	cH = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	d = c + 36
	cI = c + 27
	hE = 0
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(hE)
	w = *(*int64)(unsafe.Add(a, uint32(cH)))
	ag = w & -4294967296
	if ag|4294967296 == -493921239040 {
		goto o
	}
	if ag == -541165879296 {
		goto ap
	}
	if 18446743528248705023 < uint64(w) {
		goto w
	}
	aO = base.F64_reinterpret_i64(w)
	cJ = 0
	if base.B2i32(base.F64_ge(aO, float64(-9.223372036854776e+18)) == cJ)|base.B2i32(9218868437227405311 < uint64(w&9223372036854775807))|base.B2i32(base.F64_le(aO, float64(9.223372036854775e+18)) == cJ) != 0 {
		goto w
	}
	hn = base.I64_trunc_sat_f64_s(aO)
	if 4294967294 < uint64(hn) {
		goto w
	}
	if base.F64_eq(aO, base.F64_convert_i64_s(hn)) != 0 {
		goto o
	}
w:
	if ag == -541165879296 {
		goto G
	}
	if ag != -485331304448 {
		goto aq
	}
	cO = base.I32_wrap_i64(w) | 4
	*(*int32)(unsafe.Add(a, uint32(d))) = cO
	T = cO
x:
	switch T & 7 {
	case 0:
		goto ar
	default:
	case 4:
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	U = 1
p:
	if U == 0 {
		goto as
	}
	hM = *(*int32)(unsafe.Add(a, uint32(l0)+312))
	ho = *(*int64)(unsafe.Add(a, uint32(hM)))
	if ho&-4294967296 != -498216206336 {
		af = l
		goto q
	}
	aY = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	hN = *(*int32)(unsafe.Add(a, uint32(aY)+12))
	cU = 12
	*(*int32)(unsafe.Add(a, uint32(aY)+12)) = c + cU
	*(*uint32)(unsafe.Add(a, uint32(c)+20)) = uint32(ho)
	*(*int32)(unsafe.Add(a, uint32(c)+12)) = aY + cU
	*(*int32)(unsafe.Add(a, uint32(c)+16)) = hN
	x = l0 + 16
	cV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	hO = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if cV == hO {
		goto at
	}
	cW = cV
au:
	hR = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	hS = 0
	*(*uint8)(unsafe.Add(a, uint32(cW+hR))) = uint8(hS)
	hT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cX = hT + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = cX
	aZ = cX
av:
	hW = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if hW == aZ {
		goto aw
	}
	cY = aZ
ax:
	hZ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	h0 = 0
	*(*uint8)(unsafe.Add(a, uint32(cY+hZ))) = uint8(h0)
	h1 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = h1 + 1
ay:
	if aP == 7 {
		goto az
	}
	f = 2
aA:
	h3 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = h3 + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	j = *(*int32)(unsafe.Add(a, uint32(c)+20))
	h4 = *(*int32)(unsafe.Add(a, uint32(j)))
	h5 = *(*int32)(unsafe.Add(a, uint32(h4)))
	t = *(*int32)(unsafe.Add(a, uint32(h5)))
	if base.B2i32(uint32(t) < 25493792)|base.B2i32(25494656 <= uint32(t)) != 0 {
		goto i
	}
	h6 = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	S = *(*int64)(unsafe.Add(a, uint32(h6)))
	if 18446743536838639615 < uint64(S) {
		goto i
	}
	al = 25494368
	h7 = base.B2i32(uint32(t) < uint32(al))
	if uint32(t) < uint32(al) {
		goto aB
	}
	cZ = al
aC:
	h8 = base.B2i32(uint32(t) < 25494080)
	if uint32(t) < 25494080 {
		goto aD
	}
	c0 = cZ
aE:
	am = base.I32_div_s(t-c0, int32(24))
	if uint32(t) < uint32(al) {
		goto aF
	}
	c1 = 1
aG:
	if c1 == 0 {
		goto i
	}
	if 14 < uint32(am) {
		goto I
	}
	h9 = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	aN = *(*int64)(unsafe.Add(a, uint32(h9)))
	c2 = int32(1) << (uint(am) % 32)
	if c2&27135 == 0 {
		goto aH
	}
	if base.B2i32(aN&-17179869184 == -532575944704)|base.B2i32(uint64(aN) < 18446743536838639616) != 0 {
		goto y
	}
	hp = aN & -4294967296
	if hp == -489626271744 {
		goto y
	}
	if hp != -515396075520 {
		goto i
	}
y:
	if 18446743532543672320 <= uint64(S) {
		goto aI
	}
	if 18446743528248705023 < uint64(S) {
		goto k
	}
	ah = base.F64_reinterpret_i64(S)
	c3 = 0
	if base.B2i32(base.F64_ge(ah, float64(-9.223372036854776e+18)) == c3)|base.B2i32(9218868437227405311 < uint64(S&9223372036854775807))|(base.B2i32(base.F64_le(ah, float64(9.223372036854775e+18)) == c3)|base.F64_ne(ah, base.F64_trunc(ah))) != 0 {
		goto k
	}
	cB = base.I64_trunc_sat_f64_s(ah)
aJ:
	if cB < 0 {
		goto k
	}
	c4 = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if c4 != 0 {
		W = c4
		goto r
	}
	F = 0
	ia = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ib = int32(*(*uint8)(unsafe.Add(a, uint32(ia-16))))
	if ib&8 != 0 {
		u = F
		goto g
	}
	hq = *(*int64)(unsafe.Add(a, uint32(j+16)))
	if hq&-4294967296 == -515396075520 {
		u = F
		goto g
	}
	c5 = base.I32_wrap_i64(hq)
	if c5 == 0 {
		u = F
		goto g
	}
	hr = *(*int64)(unsafe.Add(a, uint32(c5+40)))
	if base.B2i32(hr&8 == 0) == 0 {
		goto aK
	}
	if hr&16 == 0 {
		u = F
		goto g
	}
	ic = *(*int32)(unsafe.Add(a, uint32(j+24)))
	if ic != 0 {
		u = F
		goto g
	}
	id = *(*int32)(unsafe.Add(a, uint32(j+32)))
	if id != 0 {
		u = F
		goto g
	}
	ie = *(*int32)(unsafe.Add(a, uint32(j+56)))
	if ie != 0 {
		u = 1
		goto g
	}
	ig = *(*int32)(unsafe.Add(a, uint32(j - -64)))
	u = base.B2i32(ig != 0)
g:
	c6 = u
aL:
	if c6 != 0 {
		goto k
	}
	an = 0
	ih = *(*int32)(unsafe.Add(a, uint32(j)+12))
	ii = int32(*(*uint8)(unsafe.Add(a, uint32(ih-16))))
	if ii&8 == an {
		W = an
		goto r
	}
	c7 = *(*int32)(unsafe.Add(a, uint32(j+16)))
	ij = *(*int32)(unsafe.Add(a, uint32(c7)))
	ik = *(*int32)(unsafe.Add(a, uint32(ij)))
	il = *(*int32)(unsafe.Add(a, uint32(ik)))
	if il != 25489056 {
		W = an
		goto r
	}
	im = *(*int32)(unsafe.Add(a, uint32(j+48)))
	if im == 0 {
		W = an
		goto r
	}
	in = *(*int32)(unsafe.Add(a, uint32(c7+16)))
	io = int32(atomic.LoadUint32((*uint32)(unsafe.Add(a, uint32(in)+8))))
	ip = *(*int32)(unsafe.Add(a, uint32(j+32)))
	iq = *(*int32)(unsafe.Add(a, uint32(j)))
	ir = *(*int32)(unsafe.Add(a, uint32(iq)))
	V = *(*int32)(unsafe.Add(a, uint32(ir)))
	if base.B2i32(uint32(V) < 25493792)|base.B2i32(25494656 <= uint32(V)) != 0 {
		goto aM
	}
	c8 = 25494368
	if uint32(V) < uint32(c8) {
		goto aN
	}
	c9 = c8
aO:
	if uint32(V) < 25494080 {
		goto aP
	}
	da = c9
aQ:
	a0 = base.I32_div_s(V-da, int32(24))
	if base.B2i32(14 < uint32(a0))|base.B2i32(int32(base.Ui32(int32(28671))>>(uint(a0)%32))&1 == 0) != 0 {
		goto aR
	}
	is = *(*int32)(unsafe.Add(a, uint32(a0<<2)+uint32(_consts[22])))
	db = is
aS:
	it = base.I32_div_u_s(io-ip, db)
	W = it
r:
	if uint64(base.I64_extend_i32_u(W)) <= uint64(cB) {
		goto k
	}
	dc = 8414006
	a1 = 0
aT:
	dd = 0
	ix = *(*int32)(unsafe.Add(a, uint32(j)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, dd, ix, 4, dd, 20)
	a = m.M
	b = m.StepsLeft
	iy = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	m.StepsLeft = b - 1
	iz = Fn4807(m, l0, f, iy, am)
	a = m.M
	b = m.StepsLeft
	iA = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	m.StepsLeft = b - 1
	iB = Fn4731(m, l0, iA, 1, a1)
	a = m.M
	b = m.StepsLeft
	iC = *(*int32)(unsafe.Add(a, uint32(j)))
	iD = *(*int32)(unsafe.Add(a, uint32(iC)))
	ao = *(*int32)(unsafe.Add(a, uint32(iD)))
	de = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if de == iE {
		goto aU
	}
	df = de
aV:
	iH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iI = 223
	*(*uint8)(unsafe.Add(a, uint32(df+iH))) = uint8(iI)
	iJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dg = iJ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dg
	a2 = dg
aW:
	iM = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if iM == a2 {
		goto aX
	}
	dh = a2
aY:
	iP = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	iQ = 0
	*(*uint8)(unsafe.Add(a, uint32(dh+iP))) = uint8(iQ)
	iR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = iR + 1
aZ:
	iT = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = iT + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	di = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	iU = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if di == iU {
		goto a0
	}
	dj = di
a1:
	iX = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(dj+iX))) = uint8(am)
	iY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = iY + 1
a2:
	m.StepsLeft = b - 1
	Fn4706(m, l0, iB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, iz)
	a = m.M
	b = m.StepsLeft
	dk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	i0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dk == i0 {
		goto a3
	}
	dl = dk
a4:
	i3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(dl+i3))) = uint8(a1)
	i4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dm = i4 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dm
	a3 = dm
a5:
	i7 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if i7 == a3 {
		goto a6
	}
	dn = a3
a7:
	ja = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	do = 2
	if uint32(ao) < 25494368 {
		goto a8
	}
	dp = do
a9:
	if uint32(ao) < 25494080 {
		goto ba
	}
	a4 = dp
bb:
	if 25494080 <= uint32(ao) {
		goto bc
	}
	dq = 0
bd:
	if 25493792 <= uint32(ao) {
		goto be
	}
	dr = a4
bf:
	*(*uint8)(unsafe.Add(a, uint32(dn+ja))) = uint8(dr)
	jb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jb + 1
bg:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = dc
	n = 1
b:
	u6 = *(*int32)(unsafe.Add(a, uint32(c)+12))
	u7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(u6))) = u7
	af = n
q:
	u8 = *(*int32)(unsafe.Add(a, uint32(c)+28))
	u9 = *(*int32)(unsafe.Add(a, uint32(c)+32))
	*(*int32)(unsafe.Add(a, uint32(u8))) = u9
	m.G0 = c + 48
	m.StepsLeft = b
	return af
an:
	aQ = 2
	goto ao
s:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8619908
	base.Wasm_trap_unreachable()
	for {
	}
t:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8583248
	base.Wasm_trap_unreachable()
	for {
	}
o:
	U = 1
	goto p
J:
	m.StepsLeft = b - 1
	hG = Fn6727(m, cG, cH, d)
	a = m.M
	b = m.StepsLeft
	if hG == 0 {
		goto bh
	}
	hH = *(*int32)(unsafe.Add(a, uint32(d)))
	T = hH
	goto x
G:
	cP = base.I32_wrap_i64(w)
	if cP < 0 {
		goto J
	}
	cQ = 1
	cR = cP<<(uint(cQ)%32) | cQ
	*(*int32)(unsafe.Add(a, uint32(d))) = cR
	T = cR
	goto x
ap:
	if w&2147483648 == 0 {
		goto o
	}
	goto G
aq:
	if ag != -489626271744 {
		goto J
	}
	aS = base.I32_wrap_i64(w)
	cK = *(*int32)(unsafe.Add(a, uint32(aS)))
	if cK&8 == 0 {
		goto bi
	}
	ai = aS
	aj = cK
bj:
	if aj&512 == 0 {
		ak = ai
		goto K
	}
	if aj&2048 != 0 {
		goto bk
	}
	m.StepsLeft = b - 1
	cL = Fn5967(m, ai)
	a = m.M
	b = m.StepsLeft
	if cL < 0 {
		ak = ai
		goto K
	}
	cM = cL
bl:
	cN = 1
	ak = cM<<(uint(cN)%32) | cN
K:
	*(*int32)(unsafe.Add(a, uint32(d))) = ak
	T = ak
	goto x
bi:
	m.StepsLeft = b - 1
	aT = Fn6706(m, cG, aS)
	a = m.M
	b = m.StepsLeft
	if aT != 0 {
		hF = *(*int32)(unsafe.Add(a, uint32(aT)))
		ai = aT
		aj = hF
		goto bj
	}
	U = 0
	goto p
bk:
	cM = int32(uint32(aj) >> 16)
	goto bl
bh:
	U = 0
	goto p
H:
	hJ = 1
	*(*uint8)(unsafe.Add(a, uint32(cI))) = uint8(hJ)
	goto o
ar:
	hI = int32(*(*uint8)(unsafe.Add(a, uint32(T)+1)))
	if hI&2 == 0 {
		goto H
	}
	*(*int32)(unsafe.Add(a, uint32(d))) = 2
	U = 1
	goto p
as:
	i = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	*(*int32)(unsafe.Add(a, uint32(i)+1100)) = 0
	aU = i + 1104
	hK = *(*int32)(unsafe.Add(a, uint32(i)+1104))
	if aU == hK {
		goto bm
	}
bn:
	*(*int64)(unsafe.Add(a, uint32(i)+1120)) = -523986010112
	aW = i + 1128
	hL = *(*int32)(unsafe.Add(a, uint32(i)+1128))
	if aW == hL {
		goto bo
	}
bp:
	*(*int32)(unsafe.Add(a, uint32(i)+1140)) = 0
	af = l
	goto q
bm:
	*(*int64)(unsafe.Add(a, uint32(i)+1120)) = -523986010112
	aV = *(*int32)(unsafe.Add(a, uint32(i)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+1104)) = aV + 3936
	cS = *(*int32)(unsafe.Add(a, uint32(aV)+3940))
	*(*int32)(unsafe.Add(a, uint32(i)+1108)) = cS
	*(*int32)(unsafe.Add(a, uint32(cS))) = aU
	*(*int32)(unsafe.Add(a, uint32(aV)+3940)) = aU
	goto bn
bo:
	*(*int32)(unsafe.Add(a, uint32(i)+1140)) = 0
	aX = *(*int32)(unsafe.Add(a, uint32(i)+112))
	*(*int32)(unsafe.Add(a, uint32(i)+1128)) = aX + 3816
	cT = *(*int32)(unsafe.Add(a, uint32(aX)+3820))
	*(*int32)(unsafe.Add(a, uint32(i)+1132)) = cT
	*(*int32)(unsafe.Add(a, uint32(cT))) = aW
	*(*int32)(unsafe.Add(a, uint32(aX)+3820)) = aW
	goto bp
bq:
	hU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(hU)
	hV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	aZ = hV
	goto av
at:
	m.StepsLeft = b - 1
	hP = Fn11088(m, x, 1, 64)
	a = m.M
	b = m.StepsLeft
	if hP == 0 {
		goto bq
	}
	hQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cW = hQ
	goto au
br:
	h2 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(h2)
	goto ay
aw:
	m.StepsLeft = b - 1
	hX = Fn11088(m, x, 1, 64)
	a = m.M
	b = m.StepsLeft
	if hX == 0 {
		goto br
	}
	hY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cY = hY
	goto ax
az:
	f = 1
	goto aA
i:
	o = c + 20
	jd = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	a5 = int32(*(*uint8)(unsafe.Add(a, uint32(jd))))
	je = int32(*(*uint8)(unsafe.Add(a, uint32(a5<<3)+uint32(_consts[23]))))
	if je&1 != 0 {
		goto bs
	}
	jG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if jG != 1 {
		goto L
	}
bt:
	eY = 0
	*(*int32)(unsafe.Add(a, uint32(c)+44)) = eY
	*(*uint8)(unsafe.Add(a, uint32(c)+40)) = uint8(eY)
	of = *(*int32)(unsafe.Add(a, uint32(c)+20))
	og = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	eZ = Fn4808(m, l0, of, og, c+40)
	a = m.M
	b = m.StepsLeft
	switch eZ - 1 {
	case 0:
		goto bu
	case 1:
		n = eZ
		goto b
	default:
	}
	oh = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	e0 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if base.B2i32(oh != 1)|base.B2i32(e0 != 7) == 0 {
		goto bv
	}
	if e0 == 7 {
		goto M
	}
	ol = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	om = *(*int32)(unsafe.Add(a, uint32(c)+36))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, ol, om)
	a = m.M
	b = m.StepsLeft
M:
	on = int32(*(*uint8)(unsafe.Add(a, uint32(c)+44)))
	if on == 0 {
		goto s
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+20))
	Y = *(*int32)(unsafe.Add(a, uint32(L)))
	oo = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	op = int32(*(*uint8)(unsafe.Add(a, uint32(oo))))
	if uint32((op+51)&255) < 254 {
		goto z
	}
	oq = *(*int32)(unsafe.Add(a, uint32(Y)))
	or = *(*int32)(unsafe.Add(a, uint32(oq)))
	if or != 25511608 {
		goto z
	}
	os = *(*int32)(unsafe.Add(a, uint32(L+16)))
	ot = *(*int32)(unsafe.Add(a, uint32(os)))
	ou = *(*int32)(unsafe.Add(a, uint32(ot)))
	ov = *(*int32)(unsafe.Add(a, uint32(ou)))
	ow = int32(*(*uint8)(unsafe.Add(a, uint32(ov)+6)))
	if ow&2 == 0 {
		goto z
	}
	e1 = 0
	m.StepsLeft = b - 1
	Fn11169(m, l0, e1, L, 6, e1, 56)
	a = m.M
	b = m.StepsLeft
bw:
	oC = *(*int32)(unsafe.Add(a, uint32(c)+40))
	bU = int32(uint32(oC) >> 8)
	oD = *(*int32)(unsafe.Add(a, uint32(L)))
	oE = *(*int32)(unsafe.Add(a, uint32(oD)+4))
	e4 = int32(uint32(oE)>>6) & 31
	if uint32(bU) < uint32(e4) {
		goto bx
	}
	m.StepsLeft = b - 1
	Fn11170(m, l0, 0, (bU-e4)<<3, f, 126)
	a = m.M
	b = m.StepsLeft
by:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8410158
	n = 1
	goto b
aB:
	cZ = 25494080
	goto aC
aD:
	c0 = 25493792
	goto aE
aF:
	c1 = h8
	goto aG
I:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aH:
	if c2&1536 == 0 {
		goto I
	}
	if aN&-4294967296 == -493921239040 {
		goto y
	}
	goto i
k:
	iu = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	iv = int32(*(*uint8)(unsafe.Add(a, uint32(iu))))
	iw = int32(*(*uint8)(unsafe.Add(a, uint32(iv<<3)+uint32(_consts[23]))))
	if iw&2 != 0 {
		goto i
	}
	dc = 8572314
	a1 = 1
	goto aT
aI:
	cB = base.I64_extend32_s(S)
	goto aJ
aK:
	c6 = 1
	goto aL
aR:
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
aM:
	db = 1
	goto aS
aN:
	c9 = 25494080
	goto aO
aP:
	da = 25493792
	goto aQ
bz:
	iK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(iK)
	iL = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a2 = iL
	goto aW
aU:
	m.StepsLeft = b - 1
	iF = Fn11088(m, x, 1, 64)
	a = m.M
	b = m.StepsLeft
	if iF == 0 {
		goto bz
	}
	iG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	df = iG
	goto aV
bA:
	iS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(iS)
	goto aZ
aX:
	m.StepsLeft = b - 1
	iN = Fn11088(m, x, 1, 64)
	a = m.M
	b = m.StepsLeft
	if iN == 0 {
		goto bA
	}
	iO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dh = iO
	goto aY
bB:
	iZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(iZ)
	goto a2
a0:
	m.StepsLeft = b - 1
	iV = Fn11088(m, x, 1, 64)
	a = m.M
	b = m.StepsLeft
	if iV == 0 {
		goto bB
	}
	iW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dj = iW
	goto a1
bC:
	i5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(i5)
	i6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a3 = i6
	goto a5
a3:
	m.StepsLeft = b - 1
	i1 = Fn11088(m, x, 1, 64)
	a = m.M
	b = m.StepsLeft
	if i1 == 0 {
		goto bC
	}
	i2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dl = i2
	goto a4
bD:
	jc = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(jc)
	goto bg
a6:
	m.StepsLeft = b - 1
	i8 = Fn11088(m, x, 1, 64)
	a = m.M
	b = m.StepsLeft
	if i8 == 0 {
		goto bD
	}
	i9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dn = i9
	goto a7
a8:
	dp = 1
	goto a9
ba:
	a4 = do
	goto bb
bc:
	dq = a4
	goto bd
be:
	dr = dq
	goto bf
L:
	ko = 65535
	*(*uint16)(unsafe.Add(a, uint32(c)+10)) = uint16(ko)
	be = 1
	kp = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	m.StepsLeft = b - 1
	kq = Fn4735(m, l0, kp, be, c+40, c+10)
	a = m.M
	b = m.StepsLeft
	if kq != 0 {
		goto bE
	}
	od = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(od))) = oe
	af = 0
	goto q
A:
	jH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+27)))
	if jH != 0 {
		goto bt
	}
	jI = *(*int32)(unsafe.Add(a, uint32(o)))
	jJ = *(*int32)(unsafe.Add(a, uint32(jI)))
	jK = int32(*(*uint8)(unsafe.Add(a, uint32(jJ)+4)))
	if jK&48 == 0 {
		goto bF
	}
	dM = l
bG:
	if dM == 0 {
		goto L
	}
	n = 1
	goto b
bs:
	jf = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if jf != 1 {
		goto A
	}
	jg = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if jg != 8 {
		goto A
	}
	jh = *(*int32)(unsafe.Add(a, uint32(c)+20))
	ji = *(*int32)(unsafe.Add(a, uint32(jh)))
	jj = int32(*(*uint8)(unsafe.Add(a, uint32(ji)+4)))
	if jj&48 == 0 {
		goto A
	}
	a6 = 1
	switch a5 - 79 {
	case 0, 2:
		a7 = a6
		goto N
	case 1:
		goto bH
	default:
	}
	switch a5 - 202 {
	case 0, 2:
		a7 = a6
		goto N
	default:
	}
bH:
	a7 = 0
N:
	a8 = l0 + 16
	ds = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jk = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ds == jk {
		goto bI
	}
	dt = ds
bJ:
	jn = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jo = 116
	*(*uint8)(unsafe.Add(a, uint32(dt+jn))) = uint8(jo)
	jp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	du = jp + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = du
	a9 = du
bK:
	js = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if js == a9 {
		goto bL
	}
	dv = a9
bM:
	jv = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jw = 0
	*(*uint8)(unsafe.Add(a, uint32(dv+jv))) = uint8(jw)
	jx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jx + 1
bN:
	jz = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dw = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = jz + dw
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, dw)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, f)
	a = m.M
	b = m.StepsLeft
	dx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jA = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dx == jA {
		goto bO
	}
	dy = dx
bP:
	jD = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(dy+jD))) = uint8(a7)
	jE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jE + 1
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8413625
	n = a6
	goto b
bR:
	jq = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(jq)
	jr = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	a9 = jr
	goto bK
bI:
	m.StepsLeft = b - 1
	jl = Fn11088(m, a8, 1, 64)
	a = m.M
	b = m.StepsLeft
	if jl == 0 {
		goto bR
	}
	jm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dt = jm
	goto bJ
bS:
	jy = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(jy)
	goto bN
bL:
	m.StepsLeft = b - 1
	jt = Fn11088(m, a8, 1, 64)
	a = m.M
	b = m.StepsLeft
	if jt == 0 {
		goto bS
	}
	ju = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dv = ju
	goto bM
bT:
	jF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(jF)
	goto bQ
bO:
	m.StepsLeft = b - 1
	jB = Fn11088(m, a8, 1, 64)
	a = m.M
	b = m.StepsLeft
	if jB == 0 {
		goto bT
	}
	jC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dy = jC
	goto bP
bF:
	dz = l0 + 16
	dA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	jL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dA == jL {
		goto bU
	}
	dB = dA
bV:
	jO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jP = 47
	*(*uint8)(unsafe.Add(a, uint32(dB+jO))) = uint8(jP)
	jQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dC = jQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dC
	ba = dC
bW:
	jT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if jT == ba {
		goto bX
	}
	dD = ba
bY:
	jW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	jX = 0
	*(*uint8)(unsafe.Add(a, uint32(dD+jW))) = uint8(jX)
	jY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = jY + 1
bZ:
	ap = 1
	j0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = j0 + ap
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	j1 = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	dE = int32(*(*uint8)(unsafe.Add(a, uint32(j1))))
	switch dE - 79 {
	case 0, 2:
		bb = ap
		goto O
	case 1:
		goto b0
	default:
	}
	switch dE - 202 {
	case 0, 2:
		bb = ap
		goto O
	default:
	}
b0:
	bb = 0
O:
	bc = l0 + 16
	dF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	j2 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dF == j2 {
		goto b1
	}
	dG = dF
b2:
	j5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	j6 = 241
	*(*uint8)(unsafe.Add(a, uint32(dG+j5))) = uint8(j6)
	j7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dH = j7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dH
	bd = dH
b3:
	ka = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ka == bd {
		goto b4
	}
	dI = bd
b5:
	kd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ke = 0
	*(*uint8)(unsafe.Add(a, uint32(dI+kd))) = uint8(ke)
	kf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kf + 1
b6:
	kh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	dJ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = kh + dJ
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, dJ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, f)
	a = m.M
	b = m.StepsLeft
	dK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ki = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dK == ki {
		goto b7
	}
	dL = dK
b8:
	kl = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(dL+kl))) = uint8(bb)
	km = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = km + 1
b9:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8413433
	dM = ap
	goto bG
ca:
	jR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(jR)
	jS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ba = jS
	goto bW
bU:
	m.StepsLeft = b - 1
	jM = Fn11088(m, dz, 1, 64)
	a = m.M
	b = m.StepsLeft
	if jM == 0 {
		goto ca
	}
	jN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dB = jN
	goto bV
cb:
	jZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(jZ)
	goto bZ
bX:
	m.StepsLeft = b - 1
	jU = Fn11088(m, dz, 1, 64)
	a = m.M
	b = m.StepsLeft
	if jU == 0 {
		goto cb
	}
	jV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dD = jV
	goto bY
cc:
	j8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(j8)
	j9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bd = j9
	goto b3
b1:
	m.StepsLeft = b - 1
	j3 = Fn1773(m, bc, 1)
	a = m.M
	b = m.StepsLeft
	if j3 == 0 {
		goto cc
	}
	j4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dG = j4
	goto b2
cd:
	kg = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(kg)
	goto b6
b4:
	m.StepsLeft = b - 1
	kb = Fn1773(m, bc, 1)
	a = m.M
	b = m.StepsLeft
	if kb == 0 {
		goto cd
	}
	kc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dI = kc
	goto b5
ce:
	kn = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(kn)
	goto b9
b7:
	m.StepsLeft = b - 1
	kj = Fn1773(m, bc, 1)
	a = m.M
	b = m.StepsLeft
	if kj == 0 {
		goto ce
	}
	kk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dL = kk
	goto b8
bE:
	p = *(*int32)(unsafe.Add(a, uint32(c)+40))
	G = int32(*(*uint16)(unsafe.Add(a, uint32(c)+10)))
	H = 0
	bf = *(*int32)(unsafe.Add(a, uint32(o)))
	bg = *(*int32)(unsafe.Add(a, uint32(bf)))
	kr = int32(*(*uint8)(unsafe.Add(a, uint32(bg)+4)))
	if kr&16 == H {
		I = H
		goto l
	}
	dN = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ks = *(*int32)(unsafe.Add(a, uint32(dN-12)))
	if uint32(ks) <= uint32(p) {
		I = H
		goto l
	}
	cC = *(*int64)(unsafe.Add(a, uint32(dN+p<<3)))
	kt = base.B2i32(cC&-4294967296 == -506806140928)
	if kt&base.B2i32(base.I32_wrap_i64(cC) != 1) != 0 {
		goto t
	}
	if cC&-4294967296 == -506806140928 {
		I = H
		goto l
	}
	dO = *(*int32)(unsafe.Add(a, uint32(bg)+8))
	if dO&32 != 0 {
		I = H
		goto l
	}
	if dO&2 != 0 {
		goto cf
	}
cg:
	dP = 0
	m.StepsLeft = b - 1
	Fn11169(m, l0, dP, bg, 4, dP, 20)
	a = m.M
	b = m.StepsLeft
	dQ = 16
	bh = l0 + dQ
	kx = *(*int32)(unsafe.Add(a, uint32(bf)+12))
	ky = *(*int32)(unsafe.Add(a, uint32(kx-dQ)))
	dR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dR == kz {
		goto ch
	}
	dS = dR
ci:
	kC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kD = 130
	*(*uint8)(unsafe.Add(a, uint32(dS+kC))) = uint8(kD)
	kE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dT = kE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = dT
	bi = dT
cj:
	kH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if kH == bi {
		goto ck
	}
	dU = bi
cl:
	kK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	kL = 0
	*(*uint8)(unsafe.Add(a, uint32(dU+kK))) = uint8(kL)
	kM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kM + 1
cm:
	kO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = kO + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, f)
	a = m.M
	b = m.StepsLeft
	dV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	kP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if dV == kP {
		goto cn
	}
	dW = dV
co:
	kS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(dW+kS))) = uint8(base.B2i32(ky&128 == 0))
	kT = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = kT + 1
cp:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8413926
	I = 1
l:
	if I != 0 {
		bS = be
		goto B
	}
	dX = 0
	aq = *(*int32)(unsafe.Add(a, uint32(o)))
	ar = *(*int32)(unsafe.Add(a, uint32(aq)))
	kV = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+4)))
	if kV&16 == dX {
		goto e
	}
	kW = *(*int32)(unsafe.Add(a, uint32(l0)+320))
	cD = *(*int64)(unsafe.Add(a, uint32(kW)))
	kX = base.B2i32(cD&-4294967296 == -506806140928)
	if kX&base.B2i32(base.I32_wrap_i64(cD) != 1) == 0 {
		goto cq
	}
	goto t
B:
	ob = *(*int32)(unsafe.Add(a, uint32(c)+12))
	oc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	*(*int32)(unsafe.Add(a, uint32(ob))) = oc
	af = bS
	goto q
cf:
	ku = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	kv = int32(*(*uint8)(unsafe.Add(a, uint32(ku))))
	kw = *(*int32)(unsafe.Add(a, uint32(kv<<3)+uint32(_consts[24])))
	if kw&131072 != 0 {
		I = H
		goto l
	}
	goto cg
cr:
	kF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(kF)
	kG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bi = kG
	goto cj
ch:
	m.StepsLeft = b - 1
	kA = Fn11088(m, bh, 1, 64)
	a = m.M
	b = m.StepsLeft
	if kA == 0 {
		goto cr
	}
	kB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dS = kB
	goto ci
cs:
	kN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(kN)
	goto cm
ck:
	m.StepsLeft = b - 1
	kI = Fn11088(m, bh, 1, 64)
	a = m.M
	b = m.StepsLeft
	if kI == 0 {
		goto cs
	}
	kJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dU = kJ
	goto cl
ct:
	kU = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(kU)
	goto cp
cn:
	m.StepsLeft = b - 1
	kQ = Fn11088(m, bh, 1, 64)
	a = m.M
	b = m.StepsLeft
	if kQ == 0 {
		goto ct
	}
	kR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	dW = kR
	goto co
P:
	if ej != 0 {
		bS = be
		goto B
	}
	k = 0
	lM = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	by = int32(*(*uint8)(unsafe.Add(a, uint32(lM))))
	if uint32((by-82)&255) < 254 {
		g = k
		goto a
	}
	X = *(*int32)(unsafe.Add(a, uint32(o)))
	bz = *(*int32)(unsafe.Add(a, uint32(X)))
	lN = int32(*(*uint8)(unsafe.Add(a, uint32(bz)+4)))
	ek = 0
	if base.B2i32(lN&16 == ek)|base.B2i32(p < ek) != 0 {
		g = k
		goto a
	}
	el = *(*int32)(unsafe.Add(a, uint32(bz)+8))
	if el&2 != 0 {
		g = k
		goto a
	}
	em = *(*int32)(unsafe.Add(a, uint32(X)+12))
	bA = em - 16
	lO = *(*int32)(unsafe.Add(a, uint32(bA)+4))
	if uint32(p) < uint32(lO) {
		goto cu
	}
cv:
	en = *(*int32)(unsafe.Add(a, uint32(bz)))
	ax = *(*int32)(unsafe.Add(a, uint32(en)))
	if ax != 25358736 {
		goto cw
	}
	lP = *(*int32)(unsafe.Add(a, uint32(bA)+12))
	if uint32(p) < uint32(lP) {
		goto Q
	}
	lQ = int32(*(*uint8)(unsafe.Add(a, uint32(bA))))
	if lQ&2 != 0 {
		g = k
		goto a
	}
Q:
	K = ax
	bB = en
	bC = el
R:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if K == 25358736 {
		goto S
	}
	bD = *(*int32)(unsafe.Add(a, uint32(K)+8))
	if bD != 0 {
		goto cx
	}
cy:
	bE = *(*int32)(unsafe.Add(a, uint32(K)+20))
	if bE != 0 {
		goto cz
	}
cA:
	if bC&65536 != 0 {
		goto S
	}
	lV = *(*int32)(unsafe.Add(a, uint32(K)+4))
	if lV&1 != 0 {
		g = k
		goto a
	}
S:
	bF = *(*int32)(unsafe.Add(a, uint32(bB)+8))
	if bF != 0 {
		goto cB
	}
	m.StepsLeft = b - 1
	Fn11171(m, l0, 0, base.B2i32(ax != 25358736), 25)
	a = m.M
	b = m.StepsLeft
	eo = l0 + 16
	ep = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lZ = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ep == lZ {
		goto cC
	}
	eq = ep
cD:
	l3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	l4 = 75
	*(*uint8)(unsafe.Add(a, uint32(eq+l3))) = uint8(l4)
	l5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	er = l5 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = er
	bI = er
cE:
	l8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if l8 == bI {
		goto cF
	}
	es = bI
cG:
	mb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mc = 0
	*(*uint8)(unsafe.Add(a, uint32(es+mb))) = uint8(mc)
	md = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = md + 1
cH:
	mf = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = mf + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, G)
	a = m.M
	b = m.StepsLeft
	aA = l0 + 16
	et = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if et == mg {
		goto cI
	}
	eu = et
cJ:
	mj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mk = 45
	*(*uint8)(unsafe.Add(a, uint32(eu+mj))) = uint8(mk)
	ml = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ev = ml + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ev
	bJ = ev
cK:
	mo = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if mo == bJ {
		goto cL
	}
	ew = bJ
cM:
	mr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ms = 0
	*(*uint8)(unsafe.Add(a, uint32(ew+mr))) = uint8(ms)
	mt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mt + 1
cN:
	mv = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = mv + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ex = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mw = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ex == mw {
		goto cO
	}
	ey = ex
cP:
	mz = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mA = 72
	*(*uint8)(unsafe.Add(a, uint32(ey+mz))) = uint8(mA)
	mB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ez = mB + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ez
	bK = ez
cQ:
	mE = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if mE == bK {
		goto cR
	}
	eA = bK
cS:
	mH = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mI = 0
	*(*uint8)(unsafe.Add(a, uint32(eA+mH))) = uint8(mI)
	mJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = mJ + 1
cT:
	mL = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = mL + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, G)
	a = m.M
	b = m.StepsLeft
	mM = *(*int32)(unsafe.Add(a, uint32(X)))
	eB = 0
	aB = l0 + 16
	eC = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	aC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	mN = *(*int32)(unsafe.Add(a, uint32(mM)))
	eD = *(*int32)(unsafe.Add(a, uint32(mN)+8))
	if eD != 0 {
		goto cU
	}
	if eC == aC {
		goto cV
	}
	eH = aC
cW:
	m5 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	m6 = 24
	*(*uint8)(unsafe.Add(a, uint32(eH+m5))) = uint8(m6)
	m7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eI = m7 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eI
	bM = eI
cX:
	na = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if na == bM {
		goto cY
	}
	eJ = bM
cZ:
	nd = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ne = 0
	*(*uint8)(unsafe.Add(a, uint32(eJ+nd))) = uint8(ne)
	nf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nf + 1
c0:
	nh = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = nh + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, eB)
	a = m.M
	b = m.StepsLeft
c1:
	ni = int32(*(*uint8)(unsafe.Add(a, uint32(by<<3)+uint32(_consts[23]))))
	if ni&1 != 0 {
		goto c2
	}
c3:
	nw = *(*int32)(unsafe.Add(a, uint32(X)))
	nx = *(*int32)(unsafe.Add(a, uint32(nw)))
	ny = *(*int32)(unsafe.Add(a, uint32(nx)))
	if ny == 25358736 {
		goto c4
	}
c5:
	bQ = l0 + 16
	eS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nP = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if eS == nP {
		goto c6
	}
	eT = eS
c7:
	nS = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nT = 242
	*(*uint8)(unsafe.Add(a, uint32(eT+nS))) = uint8(nT)
	nU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eU = nU + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eU
	bR = eU
c8:
	nX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if nX == bR {
		goto c9
	}
	eV = bR
da:
	n0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	n1 = 0
	*(*uint8)(unsafe.Add(a, uint32(eV+n0))) = uint8(n1)
	n2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n2 + 1
db:
	n4 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = n4 + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, f)
	a = m.M
	b = m.StepsLeft
	eW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	n5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if eW == n5 {
		goto dc
	}
	eX = eW
dd:
	n8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(eX+n8))) = uint8(base.B2i32(by == 81))
	n9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = n9 + 1
de:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8413809
	g = 1
a:
	bS = g
	goto B
e:
	ej = 0
	goto P
df:
	kZ = int32(*(*uint8)(unsafe.Add(a, uint32(ar)+8)))
	if kZ&2 != 0 {
		goto e
	}
	d0 = *(*int32)(unsafe.Add(a, uint32(aq)+12))
	bj = d0 - 16
	k0 = *(*int32)(unsafe.Add(a, uint32(bj)+8))
	d1 = *(*int32)(unsafe.Add(a, uint32(bj)+4))
	k1 = base.B2i32(uint32(d1) <= uint32(p))
	if uint32(d1) <= uint32(p) {
		bk = dX
		goto T
	}
	hs = *(*int64)(unsafe.Add(a, uint32(d0+p<<3)))
	ht = hs & -4294967296
	d2 = base.B2i32(ht == -506806140928)
	if base.I32_wrap_i64(hs) == 1 {
		bk = d2
		goto T
	}
	if ht == -506806140928 {
		goto t
	}
	bk = d2
T:
	as = k1 & base.B2i32(uint32(p) <= uint32(k0))
	if bk|as == 0 {
		goto e
	}
	k2 = *(*int32)(unsafe.Add(a, uint32(ar)))
	bl = *(*int32)(unsafe.Add(a, uint32(k2)))
	if base.B2i32(bl == 25358736)&as != 0 {
		goto dg
	}
dh:
	if base.B2i32(uint32(bl) < 25494656)&base.B2i32(25493792 <= uint32(bl)) != 0 {
		goto e
	}
	d3 = *(*int32)(unsafe.Add(a, uint32(dY<<3)+uint32(_consts[24])))
	bm = int32(uint32(d3&131072) >> 17)
	r = 0
	d4 = *(*int32)(unsafe.Add(a, uint32(aq)))
	d5 = *(*int32)(unsafe.Add(a, uint32(d4)+8))
	if d5&4 != 0 {
		q = r
		goto c
	}
	d6 = *(*int32)(unsafe.Add(a, uint32(d4)))
	k4 = *(*int32)(unsafe.Add(a, uint32(d6)))
	J = k4
	bn = d5
	bo = d6
U:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	if J != 25358736 {
		goto di
	}
	if bm == 0 {
		goto C
	}
	av = 1
D:
	if av == 0 {
		goto e
	}
	d8 = 0
	m.StepsLeft = b - 1
	Fn11169(m, l0, d8, ar, 4, d8, 20)
	a = m.M
	b = m.StepsLeft
	if d3&65536 != 0 {
		goto dj
	}
dk:
	bw = l0 + 16
	ec = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ec == lq {
		goto dl
	}
	ed = ec
dm:
	lt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lu = 131
	*(*uint8)(unsafe.Add(a, uint32(ed+lt))) = uint8(lu)
	lv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ee = lv + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ee
	bx = ee
dn:
	ly = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ly == bx {
		goto do
	}
	ef = bx
dp:
	lB = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	lC = 0
	*(*uint8)(unsafe.Add(a, uint32(ef+lB))) = uint8(lC)
	lD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lD + 1
dq:
	lF = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = lF + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, G)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, f)
	a = m.M
	b = m.StepsLeft
	eg = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	lG = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if eg == lG {
		goto dr
	}
	eh = eg
ds:
	lJ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(eh+lJ))) = uint8(as)
	lK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = lK + 1
dt:
	if as != 0 {
		goto du
	}
	ei = 8512860
dv:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = ei
	ej = 1
	goto P
cq:
	if cD&-4294967296 == -506806140928 {
		goto e
	}
	kY = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	dY = int32(*(*uint8)(unsafe.Add(a, uint32(kY))))
	dZ = (dY - 63) & 255
	if base.B2i32(13 <= uint32(dZ))|base.B2i32(int32(base.Ui32(int32(5449))>>(uint(dZ)%32))&1 == 0) != 0 {
		goto df
	}
	goto e
dg:
	k3 = int32(*(*uint8)(unsafe.Add(a, uint32(bj))))
	if k3&2 != 0 {
		goto e
	}
	goto dh
c:
	av = q
	goto D
dw:
	q = r
	goto c
C:
	br = *(*int32)(unsafe.Add(a, uint32(bo)+8))
	if br == 0 {
		goto dx
	}
	bs = *(*int32)(unsafe.Add(a, uint32(br)))
	la = int32(*(*uint8)(unsafe.Add(a, uint32(bs)+4)))
	if la&16 == 0 {
		q = r
		goto c
	}
	bt = *(*int32)(unsafe.Add(a, uint32(bs)))
	at = *(*int32)(unsafe.Add(a, uint32(bt)))
	if base.B2i32(25493792 <= uint32(at))&base.B2i32(uint32(at) < 25494656) != 0 {
		q = r
		goto c
	}
	au = *(*int32)(unsafe.Add(a, uint32(bs)+8))
	if au&4 != 0 {
		q = r
		goto c
	}
	if au&32 == 0 {
		J = at
		bn = au
		bo = bt
		goto U
	}
	lb = *(*int32)(unsafe.Add(a, uint32(br)+12))
	lc = *(*int32)(unsafe.Add(a, uint32(lb-12)))
	if lc == 0 {
		J = at
		bn = au
		bo = bt
		goto U
	}
	goto dw
dy:
	q = base.B2i32(d7 != 0)
	goto c
di:
	bp = *(*int32)(unsafe.Add(a, uint32(J)+8))
	if bp != 0 {
		goto dz
	}
dA:
	bq = *(*int32)(unsafe.Add(a, uint32(J)+20))
	if bq != 0 {
		goto dB
	}
dC:
	k9 = int32(*(*uint8)(unsafe.Add(a, uint32(J)+4)))
	if k9&1 == 0 {
		goto dD
	}
	d7 = bn & 65536
	if bm|base.B2i32(d7 == 0) != 0 {
		goto dy
	}
	goto C
dz:
	k5 = *(*int32)(unsafe.Add(a, uint32(bp)))
	if k5 != 0 {
		q = r
		goto c
	}
	k6 = *(*int32)(unsafe.Add(a, uint32(bp)+16))
	if k6 != 0 {
		q = r
		goto c
	}
	goto dA
dB:
	k7 = *(*int32)(unsafe.Add(a, uint32(bq)))
	if k7 != 0 {
		q = r
		goto c
	}
	k8 = *(*int32)(unsafe.Add(a, uint32(bq)+16))
	if k8 != 0 {
		q = r
		goto c
	}
	goto dC
dD:
	if bm == 0 {
		goto C
	}
	av = 1
	goto D
dx:
	av = 1
	goto D
dj:
	ld = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	le = *(*int32)(unsafe.Add(a, uint32(aq)))
	lf = *(*int32)(unsafe.Add(a, uint32(le)))
	d9 = *(*int32)(unsafe.Add(a, uint32(lf)+8))
	if d9 != 0 {
		goto dE
	}
V:
	goto dk
dE:
	y = d9
dF:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ea = *(*int32)(unsafe.Add(a, uint32(ld)+88))
	lg = *(*int32)(unsafe.Add(a, uint32(ea)+72))
	aw = *(*int32)(unsafe.Add(a, uint32(lg+56)))
	lh = *(*int32)(unsafe.Add(a, uint32(aw)+12))
	if lh == y {
		goto dG
	}
	li = *(*int32)(unsafe.Add(a, uint32(aw)+32))
	if li == 0 {
		goto W
	}
	lj = *(*int32)(unsafe.Add(a, uint32(aw)+36))
	if y != lj {
		goto W
	}
	bu = 23
	bv = 1148
X:
	ll = *(*int32)(unsafe.Add(a, uint32(bv+ea)+4))
	if ll == 0 {
		m.StepsLeft = b - 1
		Fn4745(m, l0, bu)
		a = m.M
		b = m.StepsLeft
		goto V
	}
dH:
	m.StepsLeft = b - 1
	lm = Fn4770(m, l0, y, 0)
	a = m.M
	b = m.StepsLeft
	ln = *(*int32)(unsafe.Add(a, uint32(y)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, lm, ln)
	a = m.M
	b = m.StepsLeft
	lo = *(*int32)(unsafe.Add(a, uint32(y)))
	lp = *(*int32)(unsafe.Add(a, uint32(lo)))
	eb = *(*int32)(unsafe.Add(a, uint32(lp)+8))
	if eb != 0 {
		y = eb
		goto dF
	}
	goto V
dG:
	bu = 22
	bv = 1140
	goto X
W:
	lk = *(*int32)(unsafe.Add(a, uint32(aw)+84))
	if y != lk {
		goto dH
	}
	bu = 24
	bv = 1156
	goto X
dI:
	lw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(lw)
	lx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bx = lx
	goto dn
dl:
	m.StepsLeft = b - 1
	lr = Fn11088(m, bw, 1, 64)
	a = m.M
	b = m.StepsLeft
	if lr == 0 {
		goto dI
	}
	ls = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ed = ls
	goto dm
dJ:
	lE = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(lE)
	goto dq
do:
	m.StepsLeft = b - 1
	lz = Fn11088(m, bw, 1, 64)
	a = m.M
	b = m.StepsLeft
	if lz == 0 {
		goto dJ
	}
	lA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ef = lA
	goto dp
dK:
	lL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(lL)
	goto dt
dr:
	m.StepsLeft = b - 1
	lH = Fn11088(m, bw, 1, 64)
	a = m.M
	b = m.StepsLeft
	if lH == 0 {
		goto dK
	}
	lI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eh = lI
	goto ds
du:
	ei = 8413910
	goto dv
cu:
	hu = *(*int64)(unsafe.Add(a, uint32(em+p<<3)))
	hv = hu & -4294967296
	if base.B2i32(base.I32_wrap_i64(hu) != 1)&base.B2i32(hv == -506806140928) != 0 {
		goto t
	}
	if hv != -506806140928 {
		g = k
		goto a
	}
	goto cv
cw:
	if ax == 25377512 {
		goto Q
	}
	g = k
	goto a
cx:
	lR = *(*int32)(unsafe.Add(a, uint32(bD)))
	if lR != 0 {
		g = k
		goto a
	}
	lS = *(*int32)(unsafe.Add(a, uint32(bD)+16))
	if lS != 0 {
		g = k
		goto a
	}
	goto cy
cz:
	lT = *(*int32)(unsafe.Add(a, uint32(bE)))
	if lT != 0 {
		g = k
		goto a
	}
	lU = *(*int32)(unsafe.Add(a, uint32(bE)+16))
	if lU != 0 {
		g = k
		goto a
	}
	goto cA
cB:
	bG = *(*int32)(unsafe.Add(a, uint32(bF)))
	lW = int32(*(*uint8)(unsafe.Add(a, uint32(bG)+4)))
	if lW&16 == 0 {
		g = k
		goto a
	}
	bH = *(*int32)(unsafe.Add(a, uint32(bG)))
	ay = *(*int32)(unsafe.Add(a, uint32(bH)))
	if base.B2i32(25493792 <= uint32(ay))&base.B2i32(uint32(ay) < 25494656) != 0 {
		g = k
		goto a
	}
	az = *(*int32)(unsafe.Add(a, uint32(bG)+8))
	if az&4 != 0 {
		g = k
		goto a
	}
	if az&32 == 0 {
		K = ay
		bB = bH
		bC = az
		goto R
	}
	lX = *(*int32)(unsafe.Add(a, uint32(bF)+12))
	lY = *(*int32)(unsafe.Add(a, uint32(lX-12)))
	if lY == 0 {
		K = ay
		bB = bH
		bC = az
		goto R
	}
	g = k
	goto a
dL:
	l6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(l6)
	l7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bI = l7
	goto cE
cC:
	m.StepsLeft = b - 1
	l1 = Fn1773(m, eo, 1)
	a = m.M
	b = m.StepsLeft
	if l1 == 0 {
		goto dL
	}
	l2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eq = l2
	goto cD
dM:
	me = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(me)
	goto cH
cF:
	m.StepsLeft = b - 1
	l9 = Fn1773(m, eo, 1)
	a = m.M
	b = m.StepsLeft
	if l9 == 0 {
		goto dM
	}
	ma = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	es = ma
	goto cG
dN:
	mm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(mm)
	mn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bJ = mn
	goto cK
cI:
	m.StepsLeft = b - 1
	mh = Fn11088(m, aA, 1, 64)
	a = m.M
	b = m.StepsLeft
	if mh == 0 {
		goto dN
	}
	mi = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eu = mi
	goto cJ
dO:
	mu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(mu)
	goto cN
cL:
	m.StepsLeft = b - 1
	mp = Fn11088(m, aA, 1, 64)
	a = m.M
	b = m.StepsLeft
	if mp == 0 {
		goto dO
	}
	mq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ew = mq
	goto cM
dP:
	mC = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(mC)
	mD = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bK = mD
	goto cQ
cO:
	m.StepsLeft = b - 1
	mx = Fn11088(m, aA, 1, 64)
	a = m.M
	b = m.StepsLeft
	if mx == 0 {
		goto dP
	}
	my = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ey = my
	goto cP
dQ:
	mK = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(mK)
	goto cT
cR:
	m.StepsLeft = b - 1
	mF = Fn11088(m, aA, 1, 64)
	a = m.M
	b = m.StepsLeft
	if mF == 0 {
		goto dQ
	}
	mG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eA = mG
	goto cS
cU:
	if eC == aC {
		goto dR
	}
	eE = aC
dS:
	mQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mR = 23
	*(*uint8)(unsafe.Add(a, uint32(eE+mQ))) = uint8(mR)
	mS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eF = mS + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eF
	bL = eF
dT:
	mV = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if mV == bL {
		goto dU
	}
	eG = bL
dV:
	mY = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	mZ = 0
	*(*uint8)(unsafe.Add(a, uint32(eG+mY))) = uint8(mZ)
	m0 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = m0 + 1
dW:
	m2 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = m2 + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, eB)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(eD), 6)
	a = m.M
	b = m.StepsLeft
	goto c1
dX:
	mT = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(mT)
	mU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bL = mU
	goto dT
dR:
	m.StepsLeft = b - 1
	mO = Fn1773(m, aB, 1)
	a = m.M
	b = m.StepsLeft
	if mO == 0 {
		goto dX
	}
	mP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eE = mP
	goto dS
dY:
	m1 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(m1)
	goto dW
dU:
	m.StepsLeft = b - 1
	mW = Fn1773(m, aB, 1)
	a = m.M
	b = m.StepsLeft
	if mW == 0 {
		goto dY
	}
	mX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eG = mX
	goto dV
dZ:
	m8 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(m8)
	m9 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bM = m9
	goto cX
cV:
	m.StepsLeft = b - 1
	m3 = Fn1773(m, aB, 1)
	a = m.M
	b = m.StepsLeft
	if m3 == 0 {
		goto dZ
	}
	m4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eH = m4
	goto cW
d0:
	ng = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ng)
	goto c0
cY:
	m.StepsLeft = b - 1
	nb = Fn1773(m, aB, 1)
	a = m.M
	b = m.StepsLeft
	if nb == 0 {
		goto d0
	}
	nc = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eJ = nc
	goto cZ
c2:
	nj = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	nk = *(*int32)(unsafe.Add(a, uint32(X)))
	nl = *(*int32)(unsafe.Add(a, uint32(nk)))
	eK = *(*int32)(unsafe.Add(a, uint32(nl)+8))
	if eK != 0 {
		goto d1
	}
Y:
	goto c3
d1:
	z = eK
d2:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = *(*int32)(unsafe.Add(a, uint32(nj)+88))
	nm = *(*int32)(unsafe.Add(a, uint32(eL)+72))
	aD = *(*int32)(unsafe.Add(a, uint32(nm+56)))
	nn = *(*int32)(unsafe.Add(a, uint32(aD)+12))
	if nn == z {
		goto d3
	}
	no = *(*int32)(unsafe.Add(a, uint32(aD)+32))
	if no == 0 {
		goto Z
	}
	np = *(*int32)(unsafe.Add(a, uint32(aD)+36))
	if z != np {
		goto Z
	}
	bN = 23
	bO = 1148
aa:
	nr = *(*int32)(unsafe.Add(a, uint32(bO+eL)+4))
	if nr == 0 {
		m.StepsLeft = b - 1
		Fn4745(m, l0, bN)
		a = m.M
		b = m.StepsLeft
		goto Y
	}
d4:
	m.StepsLeft = b - 1
	ns = Fn4770(m, l0, z, 0)
	a = m.M
	b = m.StepsLeft
	nt = *(*int32)(unsafe.Add(a, uint32(z)))
	m.StepsLeft = b - 1
	Fn4701(m, l0, ns, nt)
	a = m.M
	b = m.StepsLeft
	nu = *(*int32)(unsafe.Add(a, uint32(z)))
	nv = *(*int32)(unsafe.Add(a, uint32(nu)))
	eM = *(*int32)(unsafe.Add(a, uint32(nv)+8))
	if eM != 0 {
		z = eM
		goto d2
	}
	goto Y
d3:
	bN = 22
	bO = 1140
	goto aa
Z:
	nq = *(*int32)(unsafe.Add(a, uint32(aD)+84))
	if z != nq {
		goto d4
	}
	bN = 24
	bO = 1156
	goto aa
c4:
	eN = l0 + 16
	eO = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	nz = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if eO == nz {
		goto d5
	}
	eP = eO
d6:
	nC = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nD = 74
	*(*uint8)(unsafe.Add(a, uint32(eP+nC))) = uint8(nD)
	nE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eQ = nE + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = eQ
	bP = eQ
d7:
	nH = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if nH == bP {
		goto d8
	}
	eR = bP
d9:
	nK = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	nL = 0
	*(*uint8)(unsafe.Add(a, uint32(eR+nK))) = uint8(nL)
	nM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = nM + 1
ea:
	nO = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = nO + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, G)
	a = m.M
	b = m.StepsLeft
	goto c5
eb:
	nF = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(nF)
	nG = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bP = nG
	goto d7
d5:
	m.StepsLeft = b - 1
	nA = Fn11088(m, eN, 1, 64)
	a = m.M
	b = m.StepsLeft
	if nA == 0 {
		goto eb
	}
	nB = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eP = nB
	goto d6
ec:
	nN = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(nN)
	goto ea
d8:
	m.StepsLeft = b - 1
	nI = Fn11088(m, eN, 1, 64)
	a = m.M
	b = m.StepsLeft
	if nI == 0 {
		goto ec
	}
	nJ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eR = nJ
	goto d9
ed:
	nV = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(nV)
	nW = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bR = nW
	goto c8
c6:
	m.StepsLeft = b - 1
	nQ = Fn11088(m, bQ, 1, 64)
	a = m.M
	b = m.StepsLeft
	if nQ == 0 {
		goto ed
	}
	nR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eT = nR
	goto c7
ee:
	n3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(n3)
	goto db
c9:
	m.StepsLeft = b - 1
	nY = Fn11088(m, bQ, 1, 64)
	a = m.M
	b = m.StepsLeft
	if nY == 0 {
		goto ee
	}
	nZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eV = nZ
	goto da
ef:
	oa = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(oa)
	goto de
dc:
	m.StepsLeft = b - 1
	n6 = Fn11088(m, bQ, 1, 64)
	a = m.M
	b = m.StepsLeft
	if n6 == 0 {
		goto ef
	}
	n7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	eX = n7
	goto dd
ab:
	uv = m.G0
	e = uv - 48
	m.G0 = e
	ac = *(*int32)(unsafe.Add(a, uint32(o)))
	g4 = *(*int32)(unsafe.Add(a, uint32(ac)))
	uw = int32(*(*uint8)(unsafe.Add(a, uint32(g4)+4)))
	if uw&16 == 0 {
		goto d
	}
	g5 = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	cy = *(*int32)(unsafe.Add(a, uint32(d)))
	ux = *(*int32)(unsafe.Add(a, uint32(g4)))
	g6 = *(*int32)(unsafe.Add(a, uint32(ux)))
	if base.B2i32(g6 != 25515568)&base.B2i32(g6 != 25515592) != 0 {
		goto ac
	}
	uy = *(*int32)(unsafe.Add(a, uint32(g5)+112))
	uz = *(*int32)(unsafe.Add(a, uint32(uy)+uint32(_consts[2])))
	uA = *(*int32)(unsafe.Add(a, uint32(uz+1480)))
	if cy != uA {
		goto ac
	}
	vb = *(*int64)(unsafe.Add(a, uint32(ac+16)))
	if vb&304 != 288 {
		goto d
	}
	m.StepsLeft = b - 1
	Fn6986(m, e+8, ac, cy)
	a = m.M
	b = m.StepsLeft
	uB = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if uB == 0 {
		goto ad
	}
d:
	v = 0
h:
	m.G0 = e + 48
	if v == 0 {
		goto eg
	}
	*(*int32)(unsafe.Add(a, uint32(l0)+324)) = 1
	n = 3
	goto b
ae:
	bV = 0
	e5 = *(*int32)(unsafe.Add(a, uint32(o)))
	oI = *(*int32)(unsafe.Add(a, uint32(e5)))
	oJ = *(*int32)(unsafe.Add(a, uint32(oI)))
	oK = *(*int32)(unsafe.Add(a, uint32(oJ)))
	if oK != 25358736 {
		aE = bV
		goto E
	}
	oL = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	oM = *(*int32)(unsafe.Add(a, uint32(oL)+112))
	oN = *(*int32)(unsafe.Add(a, uint32(oM)+uint32(_consts[2])))
	e6 = *(*int32)(unsafe.Add(a, uint32(oN)+1004))
	oO = *(*int32)(unsafe.Add(a, uint32(d)))
	if e6 != oO {
		aE = bV
		goto E
	}
	oP = *(*int32)(unsafe.Add(a, uint32(e5)+12))
	oQ = int32(*(*uint8)(unsafe.Add(a, uint32(oP-16))))
	if oQ&2 != 0 {
		aE = bV
		goto E
	}
	oR = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if oR != 7 {
		goto eh
	}
ei:
	oT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+306)))
	if oT == 1 {
		goto ej
	}
	e8 = 0
	m.StepsLeft = b - 1
	Fn11171(m, l0, e8, e8, 25)
	a = m.M
	b = m.StepsLeft
ek:
	e9 = 1
	oW = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	fa = int32(*(*uint8)(unsafe.Add(a, uint32(oW))))
	switch fa - 79 {
	case 0, 2:
		bW = e9
		goto af
	case 1:
		goto el
	default:
	}
	switch fa - 202 {
	case 0, 2:
		bW = e9
		goto af
	default:
	}
el:
	bW = 0
af:
	bX = l0 + 16
	fb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	oX = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if fb == oX {
		goto em
	}
	fc = fb
en:
	o0 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o1 = 239
	*(*uint8)(unsafe.Add(a, uint32(fc+o0))) = uint8(o1)
	o2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fd = o2 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fd
	bY = fd
eo:
	o5 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if o5 == bY {
		goto ep
	}
	fe = bY
eq:
	o8 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	o9 = 0
	*(*uint8)(unsafe.Add(a, uint32(fe+o8))) = uint8(o9)
	pa = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = pa + 1
er:
	pc = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = pc + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	ff = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	pd = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ff == pd {
		goto es
	}
	fg = ff
et:
	pg = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(fg+pg))) = uint8(bW)
	ph = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ph + 1
eu:
	m.StepsLeft = b - 1
	Fn4706(m, l0, f)
	a = m.M
	b = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8489248
	aE = 1
E:
	if aE != 0 {
		goto ev
	}
	pj = m.G0
	fh = 16
	h = pj - fh
	m.G0 = h
	Z = 0
	*(*int32)(unsafe.Add(a, uint32(h)+12)) = Z
	*(*int32)(unsafe.Add(a, uint32(h)+8)) = Z
	*(*uint8)(unsafe.Add(a, uint32(h)+4)) = uint8(Z)
	pk = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	pl = *(*int32)(unsafe.Add(a, uint32(o)))
	pm = *(*int32)(unsafe.Add(a, uint32(d)))
	pn = m.G0
	N = pn - fh
	m.G0 = N
	*(*uint16)(unsafe.Add(a, uint32(N)+12)) = uint16(Z)
	fi = h + 12
	m.StepsLeft = b - 1
	po = Fn6859(m, pk, pl, pm, fi, N+8)
	a = m.M
	b = m.StepsLeft
	if po == Z {
		A = l
		goto j
	}
	pp = int32(*(*uint8)(unsafe.Add(a, uint32(N)+12)))
	if pp != 1 {
		A = l
		goto j
	}
	bZ = *(*int32)(unsafe.Add(a, uint32(N)+8))
	if bZ&8 == 0 {
		A = l
		goto j
	}
	O = int32(uint32(bZ) >> 8)
	aa = *(*int32)(unsafe.Add(a, uint32(fi)))
	pq = *(*int32)(unsafe.Add(a, uint32(aa)))
	pr = *(*int32)(unsafe.Add(a, uint32(pq)+4))
	aF = int32(uint32(pr)>>6) & 31
	ps = base.B2i32(uint32(aF) <= uint32(O))
	if ps == 0 {
		goto ew
	}
	pt = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fj = pt + (O-aF)<<3
ex:
	pu = *(*int32)(unsafe.Add(a, uint32(fj)))
	b0 = *(*int32)(unsafe.Add(a, uint32(pu)+4))
	if b0 == 0 {
		goto F
	}
	pv = *(*int32)(unsafe.Add(a, uint32(b0)))
	pw = *(*int32)(unsafe.Add(a, uint32(pv)))
	fk = *(*int32)(unsafe.Add(a, uint32(pw)))
	if base.B2i32(fk != 25515568)&base.B2i32(fk != 25515592) != 0 {
		goto F
	}
	cE = *(*int64)(unsafe.Add(a, uint32(b0+16)))
	if base.B2i32(24641535 < uint32(base.I32_wrap_i64(cE)))|base.B2i32(cE&7 == 3) != 0 {
		goto F
	}
	if cE&224 != 0 {
		goto ey
	}
F:
	if uint32(aF) <= uint32(O) {
		goto ez
	}
	fl = aa + O<<3 + 16
eA:
	py = *(*int32)(unsafe.Add(a, uint32(fl)))
	b1 = *(*int32)(unsafe.Add(a, uint32(py)+4))
	if b1 == 0 {
		A = l
		goto j
	}
	pz = *(*int32)(unsafe.Add(a, uint32(b1)))
	pA = *(*int32)(unsafe.Add(a, uint32(pz)))
	fm = *(*int32)(unsafe.Add(a, uint32(pA)))
	if base.B2i32(fm != 25515568)&base.B2i32(fm != 25515592) != 0 {
		A = l
		goto j
	}
	hw = *(*int64)(unsafe.Add(a, uint32(b1+16)))
	if base.B2i32(hw&224 != 0)|base.B2i32(hw&7 == 3) != 0 {
		A = l
		goto j
	}
ey:
	*(*int64)(unsafe.Add(a, uint32(h+4))) = base.I64_extend_i32_u(bZ) | 4294967296
	A = 1
j:
	m.G0 = N + 16
	if A != 0 {
		goto eB
	}
	gd = l
eC:
	m.G0 = h + 16
	if gd != 0 {
		goto eD
	}
	aI = 0
	rT = m.G0
	B = rT - 16
	m.G0 = B
	ge = *(*int32)(unsafe.Add(a, uint32(o)))
	rU = *(*int32)(unsafe.Add(a, uint32(ge&-1048576)+4))
	rV = *(*int32)(unsafe.Add(a, uint32(rU)+672))
	rW = *(*int32)(unsafe.Add(a, uint32(ge)))
	gf = *(*int32)(unsafe.Add(a, uint32(rW)))
	rX = *(*int32)(unsafe.Add(a, uint32(gf)))
	if rV != rX {
		C = aI
		goto m
	}
	rY = *(*int32)(unsafe.Add(a, uint32(gf)+4))
	rZ = *(*int32)(unsafe.Add(a, uint32(rY)+72))
	r0 = *(*int32)(unsafe.Add(a, uint32(l0)+292))
	r1 = *(*int32)(unsafe.Add(a, uint32(r0)))
	r2 = *(*int32)(unsafe.Add(a, uint32(r1)+12))
	r3 = *(*int32)(unsafe.Add(a, uint32(r2)))
	r4 = *(*int32)(unsafe.Add(a, uint32(r3)))
	r5 = *(*int32)(unsafe.Add(a, uint32(r4)+4))
	r6 = *(*int32)(unsafe.Add(a, uint32(r5)+72))
	if rZ != r6 {
		C = aI
		goto m
	}
	r7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if r7 == 1 {
		C = aI
		goto m
	}
	r8 = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	r9 = *(*int32)(unsafe.Add(a, uint32(r8)+88))
	aJ = *(*int32)(unsafe.Add(a, uint32(r9)+72))
	gg = 0
	*(*int32)(unsafe.Add(a, uint32(B)+12)) = gg
	*(*uint8)(unsafe.Add(a, uint32(B)+8)) = uint8(gg)
	sa = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	sb = Fn4808(m, l0, aJ, sa, B+8)
	a = m.M
	b = m.StepsLeft
	switch sb - 1 {
	case 0:
		C = aI
		goto m
	case 1:
		goto eE
	default:
	}
	sc = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if sc != 7 {
		goto eF
	}
eG:
	m.StepsLeft = b - 1
	Fn11171(m, l0, 0, 12, 25)
	a = m.M
	b = m.StepsLeft
	cj = l0 + 16
	gh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	sf = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if gh == sf {
		goto eH
	}
	gi = gh
eI:
	si = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sj = 105
	*(*uint8)(unsafe.Add(a, uint32(gi+si))) = uint8(sj)
	sk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gj = sk + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gj
	ck = gj
eJ:
	sn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if sn == ck {
		goto eK
	}
	gk = ck
eL:
	sq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sr = 0
	*(*uint8)(unsafe.Add(a, uint32(gk+sq))) = uint8(sr)
	ss = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ss + 1
eM:
	su = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	gl = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = su + gl
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	P = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = P + gl
	m.StepsLeft = b - 1
	Fn4706(m, l0, P)
	a = m.M
	b = m.StepsLeft
	gm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	sv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if gm == sv {
		goto eN
	}
	gn = gm
eO:
	sy = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sz = 0
	*(*uint8)(unsafe.Add(a, uint32(gn+sy))) = uint8(sz)
	sA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = sA + 1
eP:
	m.StepsLeft = b - 1
	Fn11169(m, l0, P, aJ, 6, 0, 56)
	a = m.M
	b = m.StepsLeft
	sC = *(*int32)(unsafe.Add(a, uint32(aJ)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, P, sC, 4, 0, 20)
	a = m.M
	b = m.StepsLeft
	sD = int32(*(*uint8)(unsafe.Add(a, uint32(B)+12)))
	if sD == 0 {
		goto s
	}
	sE = *(*int32)(unsafe.Add(a, uint32(B)+8))
	cl = int32(uint32(sE) >> 8)
	sF = *(*int32)(unsafe.Add(a, uint32(aJ)))
	sG = *(*int32)(unsafe.Add(a, uint32(sF)+4))
	gp = int32(uint32(sG)>>6) & 31
	if uint32(cl) < uint32(gp) {
		goto eQ
	}
	m.StepsLeft = b - 1
	Fn11170(m, l0, P, (cl-gp)<<3, f, 126)
	a = m.M
	b = m.StepsLeft
eR:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8410028
	C = 1
m:
	m.G0 = B + 16
	if C != 0 {
		n = C
		goto b
	}
	gq = 0
	sH = *(*int32)(unsafe.Add(a, uint32(o)))
	sI = *(*int32)(unsafe.Add(a, uint32(sH)))
	sJ = int32(*(*uint8)(unsafe.Add(a, uint32(sI)+4)))
	if sJ&48 == gq {
		goto eS
	}
	gT = gq
eT:
	if gT != 0 {
		goto eU
	}
	gU = 1
	gV = 0
	t6 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if t6 != gU {
		cx = gV
		goto ag
	}
	t7 = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if t7 != 7 {
		cx = gV
		goto ag
	}
	gW = 1
	t8 = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	gX = int32(*(*uint8)(unsafe.Add(a, uint32(t8))))
	switch gX - 79 {
	case 0, 2:
		cu = gW
		goto ah
	case 1:
		goto eV
	default:
	}
	switch gX - 202 {
	case 0, 2:
		cu = gW
		goto ah
	default:
	}
eV:
	cu = 0
ah:
	va = int64(*(*uint32)(unsafe.Add(a, uint32(d))))
	cv = l0 + 16
	gY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if gY == t9 {
		goto eW
	}
	gZ = gY
eX:
	uc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ud = 115
	*(*uint8)(unsafe.Add(a, uint32(gZ+uc))) = uint8(ud)
	ue = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g0 = ue + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = g0
	cw = g0
eY:
	uh = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if uh == cw {
		goto eZ
	}
	g1 = cw
e0:
	uk = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	ul = 0
	*(*uint8)(unsafe.Add(a, uint32(g1+uk))) = uint8(ul)
	um = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = um + 1
e1:
	uo = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = uo + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, va, 11)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, f)
	a = m.M
	b = m.StepsLeft
	g2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	up = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if g2 == up {
		goto e2
	}
	g3 = g2
e3:
	us = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(g3+us))) = uint8(cu)
	ut = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = ut + 1
e4:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8410098
	cx = 1
ag:
	if cx != 0 {
		n = gU
		goto b
	}
	goto ab
bu:
	oF = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	oG = int32(*(*uint8)(unsafe.Add(a, uint32(oF))))
	oH = int32(*(*uint8)(unsafe.Add(a, uint32(oG<<3)+uint32(_consts[23]))))
	if oH&1 == 0 {
		goto ab
	}
	goto ae
bv:
	oi = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	oj = int32(*(*uint8)(unsafe.Add(a, uint32(oi))))
	ok = int32(*(*uint8)(unsafe.Add(a, uint32(oj<<3)+uint32(_consts[23]))))
	if ok&1 == 0 {
		goto M
	}
	goto ae
z:
	ox = int32(*(*uint8)(unsafe.Add(a, uint32(Y)+9)))
	if ox&128 == 0 {
		bT = Y
		goto ai
	}
	oy = *(*int32)(unsafe.Add(a, uint32(Y)))
	oz = *(*int32)(unsafe.Add(a, uint32(oy)))
	oA = int32(*(*uint8)(unsafe.Add(a, uint32(oz)+6)))
	if oA&2 != 0 {
		bT = Y
		goto ai
	}
	e2 = 0
	m.StepsLeft = b - 1
	Fn11169(m, l0, e2, L, 6, e2, 56)
	a = m.M
	b = m.StepsLeft
	oB = *(*int32)(unsafe.Add(a, uint32(L)))
	bT = oB
ai:
	e3 = 0
	m.StepsLeft = b - 1
	Fn11169(m, l0, e3, bT, 4, e3, 20)
	a = m.M
	b = m.StepsLeft
	goto bw
bx:
	m.StepsLeft = b - 1
	Fn11170(m, l0, 0, bU<<3+16, f, 125)
	a = m.M
	b = m.StepsLeft
	goto by
eh:
	oS = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, oS, e6)
	a = m.M
	b = m.StepsLeft
	goto ei
ej:
	e7 = 0
	oU = *(*int32)(unsafe.Add(a, uint32(o)))
	oV = *(*int32)(unsafe.Add(a, uint32(oU)))
	m.StepsLeft = b - 1
	Fn11169(m, l0, e7, oV, 4, e7, 20)
	a = m.M
	b = m.StepsLeft
	goto ek
e5:
	o3 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(o3)
	o4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	bY = o4
	goto eo
em:
	m.StepsLeft = b - 1
	oY = Fn11088(m, bX, 1, 64)
	a = m.M
	b = m.StepsLeft
	if oY == 0 {
		goto e5
	}
	oZ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fc = oZ
	goto en
e6:
	pb = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(pb)
	goto er
ep:
	m.StepsLeft = b - 1
	o6 = Fn11088(m, bX, 1, 64)
	a = m.M
	b = m.StepsLeft
	if o6 == 0 {
		goto e6
	}
	o7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fe = o7
	goto eq
e7:
	pi = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(pi)
	goto eu
es:
	m.StepsLeft = b - 1
	pe = Fn11088(m, bX, 1, 64)
	a = m.M
	b = m.StepsLeft
	if pe == 0 {
		goto e7
	}
	pf = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fg = pf
	goto et
ev:
	n = 1
	goto b
ew:
	fj = aa + O<<3 + 16
	goto ex
ez:
	px = *(*int32)(unsafe.Add(a, uint32(aa)+8))
	fl = px + (O-aF)<<3
	goto eA
eB:
	aG = *(*int32)(unsafe.Add(a, uint32(o)))
	pB = *(*int32)(unsafe.Add(a, uint32(aG)))
	pC = *(*int32)(unsafe.Add(a, uint32(pB)))
	pD = *(*int32)(unsafe.Add(a, uint32(pC)))
	pE = int32(*(*uint8)(unsafe.Add(a, uint32(pD)+6)))
	if pE&2 == 0 {
		ab = l
		goto u
	}
	pF = *(*int32)(unsafe.Add(a, uint32(aG+56)))
	pG = *(*int32)(unsafe.Add(a, uint32(pF)+840))
	if pG == 0 {
		ab = l
		goto u
	}
	pH = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if pH == 0 {
		goto s
	}
	fn = 1
	pI = *(*int32)(unsafe.Add(a, uint32(h)+4))
	b2 = int32(uint32(pI) >> 8)
	b3 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	pJ = *(*int32)(unsafe.Add(a, uint32(b3)))
	pK = *(*int32)(unsafe.Add(a, uint32(pJ)+4))
	fo = int32(uint32(pK)>>6) & 31
	if uint32(b2) < uint32(fo) {
		goto e8
	}
	pL = *(*int32)(unsafe.Add(a, uint32(b3)+8))
	fp = pL + (b2-fo)<<3
e9:
	pM = *(*int32)(unsafe.Add(a, uint32(fp)))
	fq = *(*int32)(unsafe.Add(a, uint32(pM)+4))
	fr = *(*int32)(unsafe.Add(a, uint32(fq+16)))
	if fr&224|base.B2i32(fr&7 == 6) != 0 {
		ab = fn
		goto u
	}
	hx = int64(*(*uint32)(unsafe.Add(a, uint32(fq+32))))
	if hx == 0 {
		ab = fn
		goto u
	}
	pN = int32(*(*uint8)(unsafe.Add(a, uint32(base.I32_wrap_i64(hx))+8)))
	ab = base.B2i32(pN&14 != 0)
u:
	pO = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	if pO != 7 {
		goto fa
	}
fb:
	pR = int32(*(*uint8)(unsafe.Add(a, uint32(h)+8)))
	if pR == 0 {
		goto s
	}
	pS = *(*int32)(unsafe.Add(a, uint32(h)+12))
	fs = *(*int32)(unsafe.Add(a, uint32(h)+4))
	m.StepsLeft = b - 1
	Fn4741(m, l0, aG, pS, d, fs, 0, 1)
	a = m.M
	b = m.StepsLeft
	pT = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	s = int32(uint32(fs) >> 8)
	b4 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	pU = *(*int32)(unsafe.Add(a, uint32(b4)))
	pV = *(*int32)(unsafe.Add(a, uint32(pU)+4))
	ft = int32(uint32(pV)>>6) & 31
	if uint32(s) < uint32(ft) {
		goto fc
	}
	pW = *(*int32)(unsafe.Add(a, uint32(b4)+8))
	fu = pW + (s-ft)<<3
fd:
	if pT != 0 {
		goto f
	}
	pX = *(*int32)(unsafe.Add(a, uint32(fu)))
	b5 = *(*int32)(unsafe.Add(a, uint32(pX)+4))
	fv = *(*int32)(unsafe.Add(a, uint32(b5+16)))
	if fv&224|base.B2i32(fv&7 == 6) != 0 {
		goto f
	}
	hy = int64(*(*uint32)(unsafe.Add(a, uint32(b5+32))))
	if hy == 0 {
		goto f
	}
	fw = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	pY = *(*int32)(unsafe.Add(a, uint32(fw)+88))
	pZ = *(*int32)(unsafe.Add(a, uint32(b5)))
	p0 = *(*int32)(unsafe.Add(a, uint32(pZ)))
	p1 = *(*int32)(unsafe.Add(a, uint32(p0)+4))
	if pY != p1 {
		goto f
	}
	b6 = base.I32_wrap_i64(hy)
	p2 = *(*int32)(unsafe.Add(a, uint32(b6)+8))
	if p2&15 != 1 {
		goto f
	}
	fx = *(*int32)(unsafe.Add(a, uint32(aG)))
	p3 = *(*int32)(unsafe.Add(a, uint32(fx)))
	fy = *(*int32)(unsafe.Add(a, uint32(p3)))
	p4 = *(*int32)(unsafe.Add(a, uint32(fy)+4))
	if p4&524304 != 16 {
		goto f
	}
	p5 = *(*int32)(unsafe.Add(a, uint32(fx)+4))
	if p5&2000 == 16 {
		goto f
	}
	p6 = int32(*(*uint16)(unsafe.Add(a, uint32(b6)+4)))
	p7 = int32(*(*uint16)(unsafe.Add(a, uint32(b6)+6)))
	p8 = *(*int32)(unsafe.Add(a, uint32(fw)+112))
	p9 = *(*int32)(unsafe.Add(a, uint32(p8)+344))
	qa = *(*int32)(unsafe.Add(a, uint32(p9)))
	m.StepsLeft = b - 1
	qb = m.T0[qa].(func(*base.Module, int32, int32, int32) int32)(m, fy, p6, p7)
	a = m.M
	b = m.StepsLeft
	if qb == 0 {
		goto f
	}
	b7 = *(*int32)(unsafe.Add(a, uint32(h)+12))
	qc = *(*int32)(unsafe.Add(a, uint32(b7)))
	qd = *(*int32)(unsafe.Add(a, uint32(qc)+4))
	fz = int32(uint32(qd)>>6) & 31
	if uint32(s) < uint32(fz) {
		goto fe
	}
	qe = *(*int32)(unsafe.Add(a, uint32(b7)+8))
	fA = qe + (s-fz)<<3
ff:
	qf = *(*int32)(unsafe.Add(a, uint32(fA)))
	qg = *(*int32)(unsafe.Add(a, uint32(qf)+4))
	qh = *(*int32)(unsafe.Add(a, uint32(qg+32)))
	fB = l0 + 16
	fC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qi = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if fC == qi {
		goto fg
	}
	fD = fC
fh:
	ql = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qm = 238
	*(*uint8)(unsafe.Add(a, uint32(fD+ql))) = uint8(qm)
	qn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fE = qn + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fE
	b8 = fE
fi:
	qq = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if qq == b8 {
		goto fj
	}
	fF = b8
fk:
	qt = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qu = 0
	*(*uint8)(unsafe.Add(a, uint32(fF+qt))) = uint8(qu)
	qv = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qv + 1
fl:
	qx = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	fG = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = qx + fG
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(qh), fG)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, f)
	a = m.M
	b = m.StepsLeft
	gc = 8458092
fm:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = gc
	gd = 1
	goto eC
e8:
	fp = b3 + b2<<3 + 16
	goto e9
fa:
	pP = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	pQ = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, pP, pQ)
	a = m.M
	b = m.StepsLeft
	goto fb
fc:
	fu = b4 + s<<3 + 16
	goto fd
f:
	if ab != 0 {
		goto fn
	}
	cb = 0
fo:
	qT = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	fN = *(*int32)(unsafe.Add(a, uint32(qT)+88))
	cc = *(*int32)(unsafe.Add(a, uint32(h)+12))
	qU = *(*int32)(unsafe.Add(a, uint32(cc)))
	qV = *(*int32)(unsafe.Add(a, uint32(qU)+4))
	fO = int32(uint32(qV)>>6) & 31
	if uint32(s) < uint32(fO) {
		goto fp
	}
	qW = *(*int32)(unsafe.Add(a, uint32(cc)+8))
	fP = qW + (s-fO)<<3
fq:
	qX = *(*int32)(unsafe.Add(a, uint32(fP)))
	aH = *(*int32)(unsafe.Add(a, uint32(qX)+4))
	qY = *(*int32)(unsafe.Add(a, uint32(aH)))
	qZ = *(*int32)(unsafe.Add(a, uint32(qY)))
	fQ = *(*int32)(unsafe.Add(a, uint32(qZ)+4))
	cF = *(*int64)(unsafe.Add(a, uint32(aH+16)))
	if cF&224 == 0 {
		goto fr
	}
	fV = int32(*(*uint16)(unsafe.Add(a, uint32(l0)+274)))
	if fV == 65535 {
		goto fs
	}
	f2 = fV
ft:
	rw = 1
	*(*uint8)(unsafe.Add(a, uint32(l0)+273)) = uint8(rw)
	ch = l0 + 16
	f3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rx = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if f3 == rx {
		goto fu
	}
	f4 = f3
fv:
	rA = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rB = 236
	*(*uint8)(unsafe.Add(a, uint32(f4+rA))) = uint8(rB)
	rC = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f5 = rC + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = f5
	ci = f5
fw:
	rF = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if rF == ci {
		goto fx
	}
	f6 = ci
fy:
	rI = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rJ = 0
	*(*uint8)(unsafe.Add(a, uint32(f6+rI))) = uint8(rJ)
	rK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rK + 1
fz:
	rM = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = rM + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, cb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, f2)
	a = m.M
	b = m.StepsLeft
	f7 = base.I32_wrap_i64(cF)
	f8 = ch
	f9 = base.B2i32(fQ == fN)
fA:
	m.StepsLeft = b - 1
	Fn4706(m, l0, f)
	a = m.M
	b = m.StepsLeft
	ga = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rN = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ga == rN {
		goto fB
	}
	gb = ga
fC:
	rQ = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(gb+rQ))) = uint8(f9)
	rR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rR + 1
fD:
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(f7), 0)
	a = m.M
	b = m.StepsLeft
	gc = 8458110
	goto fm
fe:
	fA = b7 + s<<3 + 16
	goto ff
fE:
	qo = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(qo)
	qp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b8 = qp
	goto fi
fg:
	m.StepsLeft = b - 1
	qj = Fn11088(m, fB, 1, 64)
	a = m.M
	b = m.StepsLeft
	if qj == 0 {
		goto fE
	}
	qk = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fD = qk
	goto fh
fF:
	qw = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(qw)
	goto fl
fj:
	m.StepsLeft = b - 1
	qr = Fn11088(m, fB, 1, 64)
	a = m.M
	b = m.StepsLeft
	if qr == 0 {
		goto fF
	}
	qs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fF = qs
	goto fk
fn:
	qy = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	qz = *(*int32)(unsafe.Add(a, uint32(qy)+88))
	qA = *(*int32)(unsafe.Add(a, uint32(qz)+72))
	qB = *(*int32)(unsafe.Add(a, uint32(qA+56)))
	qC = *(*int32)(unsafe.Add(a, uint32(qB)+840))
	fH = l0 + 16
	fI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	qD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if fI == qD {
		goto fG
	}
	fJ = fI
fH:
	qG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qH = 101
	*(*uint8)(unsafe.Add(a, uint32(fJ+qG))) = uint8(qH)
	qI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fK = qI + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fK
	b9 = fK
fI:
	qL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if qL == b9 {
		goto fJ
	}
	fL = b9
fK:
	qO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	qP = 0
	*(*uint8)(unsafe.Add(a, uint32(fL+qO))) = uint8(qP)
	qQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = qQ + 1
fL:
	qS = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	fM = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = qS + fM
	ca = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = ca + fM
	m.StepsLeft = b - 1
	Fn4706(m, l0, ca)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(qC), 5)
	a = m.M
	b = m.StepsLeft
	cb = ca
	goto fo
fM:
	qJ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(qJ)
	qK = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	b9 = qK
	goto fI
fG:
	m.StepsLeft = b - 1
	qE = Fn1773(m, fH, 1)
	a = m.M
	b = m.StepsLeft
	if qE == 0 {
		goto fM
	}
	qF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fJ = qF
	goto fH
fN:
	qR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(qR)
	goto fL
fJ:
	m.StepsLeft = b - 1
	qM = Fn1773(m, fH, 1)
	a = m.M
	b = m.StepsLeft
	if qM == 0 {
		goto fN
	}
	qN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fL = qN
	goto fK
fp:
	fP = cc + s<<3 + 16
	goto fq
fr:
	cd = l0 + 16
	fR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	q0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if fR == q0 {
		goto fO
	}
	fS = fR
fP:
	q3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	q4 = 235
	*(*uint8)(unsafe.Add(a, uint32(fS+q3))) = uint8(q4)
	q5 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fT = q5 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fT
	ce = fT
fQ:
	q8 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if q8 == ce {
		goto fR
	}
	fU = ce
fS:
	rb = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rc = 0
	*(*uint8)(unsafe.Add(a, uint32(fU+rb))) = uint8(rc)
	rd = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rd + 1
fT:
	rf = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = rf + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, cb)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(aH), 5)
	a = m.M
	b = m.StepsLeft
	f7 = base.I32_wrap_i64(cF)
	f8 = cd
	f9 = base.B2i32(fQ == fN)
	goto fA
fU:
	q6 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(q6)
	q7 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ce = q7
	goto fQ
fO:
	m.StepsLeft = b - 1
	q1 = Fn11088(m, cd, 1, 64)
	a = m.M
	b = m.StepsLeft
	if q1 == 0 {
		goto fU
	}
	q2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fS = q2
	goto fP
fV:
	re = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(re)
	goto fT
fR:
	m.StepsLeft = b - 1
	q9 = Fn11088(m, cd, 1, 64)
	a = m.M
	b = m.StepsLeft
	if q9 == 0 {
		goto fV
	}
	ra = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fU = ra
	goto fS
fs:
	fW = l0 + 16
	fX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	rg = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if fX == rg {
		goto fW
	}
	fY = fX
fX:
	rj = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rk = 101
	*(*uint8)(unsafe.Add(a, uint32(fY+rj))) = uint8(rk)
	rl = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fZ = rl + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = fZ
	cf = fZ
fY:
	ro = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if ro == cf {
		goto fZ
	}
	f0 = cf
f0:
	rr = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	rs = 0
	*(*uint8)(unsafe.Add(a, uint32(f0+rr))) = uint8(rs)
	rt = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = rt + 1
f1:
	rv = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	f1 = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = rv + f1
	cg = *(*int32)(unsafe.Add(a, uint32(l0)+64))
	*(*int32)(unsafe.Add(a, uint32(l0)+64)) = cg + f1
	m.StepsLeft = b - 1
	Fn4706(m, l0, cg)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(aH), 5)
	a = m.M
	b = m.StepsLeft
	f2 = cg
	goto ft
f2:
	rm = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(rm)
	rn = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cf = rn
	goto fY
fW:
	m.StepsLeft = b - 1
	rh = Fn1773(m, fW, 1)
	a = m.M
	b = m.StepsLeft
	if rh == 0 {
		goto f2
	}
	ri = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	fY = ri
	goto fX
f3:
	ru = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(ru)
	goto f1
fZ:
	m.StepsLeft = b - 1
	rp = Fn1773(m, fW, 1)
	a = m.M
	b = m.StepsLeft
	if rp == 0 {
		goto f3
	}
	rq = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f0 = rq
	goto f0
f4:
	rD = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(rD)
	rE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ci = rE
	goto fw
fu:
	m.StepsLeft = b - 1
	ry = Fn11088(m, ch, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ry == 0 {
		goto f4
	}
	rz = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f4 = rz
	goto fv
f5:
	rL = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(rL)
	goto fz
fx:
	m.StepsLeft = b - 1
	rG = Fn11088(m, ch, 1, 64)
	a = m.M
	b = m.StepsLeft
	if rG == 0 {
		goto f5
	}
	rH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	f6 = rH
	goto fy
f6:
	rS = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(rS)
	goto fD
fB:
	m.StepsLeft = b - 1
	rO = Fn11088(m, f8, 1, 64)
	a = m.M
	b = m.StepsLeft
	if rO == 0 {
		goto f6
	}
	rP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gb = rP
	goto fC
eD:
	n = 1
	goto b
eE:
	C = 2
	goto m
eF:
	sd = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	se = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, sd, se)
	a = m.M
	b = m.StepsLeft
	goto eG
f7:
	sl = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(sl)
	sm = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ck = sm
	goto eJ
eH:
	m.StepsLeft = b - 1
	sg = Fn1773(m, cj, 1)
	a = m.M
	b = m.StepsLeft
	if sg == 0 {
		goto f7
	}
	sh = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gi = sh
	goto eI
f8:
	st = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(st)
	goto eM
eK:
	m.StepsLeft = b - 1
	so = Fn1773(m, cj, 1)
	a = m.M
	b = m.StepsLeft
	if so == 0 {
		goto f8
	}
	sp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gk = sp
	goto eL
f9:
	sB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(sB)
	goto eP
eN:
	m.StepsLeft = b - 1
	sw = Fn1773(m, cj, 1)
	a = m.M
	b = m.StepsLeft
	if sw == 0 {
		goto f9
	}
	sx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gn = sx
	goto eO
eQ:
	m.StepsLeft = b - 1
	Fn11170(m, l0, P, cl<<3+16, f, 125)
	a = m.M
	b = m.StepsLeft
	goto eR
eS:
	gr = 1
	sK = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	aK = l0 + 16
	gs = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	sL = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if gs == sL {
		goto ga
	}
	gt = gs
gb:
	sO = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sP = 47
	*(*uint8)(unsafe.Add(a, uint32(gt+sO))) = uint8(sP)
	sQ = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gu = sQ + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gu
	cm = gu
gc:
	sT = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if sT == cm {
		goto gd
	}
	gv = cm
ge:
	sW = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	sX = 0
	*(*uint8)(unsafe.Add(a, uint32(gv+sW))) = uint8(sX)
	sY = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = sY + 1
gf:
	s0 = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = s0 + 1
	gw = 0
	m.StepsLeft = b - 1
	Fn4706(m, l0, gw)
	a = m.M
	b = m.StepsLeft
	if base.B2i32(sK == gr) == gw {
		goto gg
	}
gh:
	th = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+304)))
	gB = base.B2i32(th == 7)
	if gB == 0 {
		goto gi
	}
gj:
	if gB == 0 {
		goto gk
	}
gl:
	tl = *(*int32)(unsafe.Add(a, uint32(d)))
	gC = 1
	tm = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	gD = int32(*(*uint8)(unsafe.Add(a, uint32(tm))))
	switch gD - 79 {
	case 0, 2:
		co = gC
		goto aj
	case 1:
		goto gm
	default:
	}
	switch gD - 202 {
	case 0, 2:
		co = gC
		goto aj
	default:
	}
gm:
	co = 0
aj:
	cp = l0 + 16
	gE = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	tn = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if gE == tn {
		goto gn
	}
	gF = gE
gp:
	tq = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tr = 240
	*(*uint8)(unsafe.Add(a, uint32(gF+tq))) = uint8(tr)
	ts = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gG = ts + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gG
	cq = gG
gq:
	tv = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if tv == cq {
		goto gr
	}
	gH = cq
gs:
	ty = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tz = 0
	*(*uint8)(unsafe.Add(a, uint32(gH+ty))) = uint8(tz)
	tA = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = tA + 1
gt:
	tC = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = tC + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4707(m, l0, base.I64_extend_i32_u(tl), 11)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, f)
	a = m.M
	b = m.StepsLeft
	gI = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	tD = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if gI == tD {
		goto gu
	}
	gJ = gI
gv:
	tG = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(gJ+tG))) = uint8(co)
	tH = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = tH + 1
ak:
	*(*int32)(unsafe.Add(a, uint32(l0)+308)) = 8394557
	gT = gr
	goto eT
gw:
	sR = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(sR)
	sS = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cm = sS
	goto gc
ga:
	m.StepsLeft = b - 1
	sM = Fn11088(m, aK, 1, 64)
	a = m.M
	b = m.StepsLeft
	if sM == 0 {
		goto gw
	}
	sN = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gt = sN
	goto gb
gx:
	sZ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(sZ)
	goto gf
gd:
	m.StepsLeft = b - 1
	sU = Fn11088(m, aK, 1, 64)
	a = m.M
	b = m.StepsLeft
	if sU == 0 {
		goto gx
	}
	sV = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gv = sV
	goto ge
gg:
	gx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	s1 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if gx == s1 {
		goto gy
	}
	gy = gx
gz:
	s4 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	s5 = 55
	*(*uint8)(unsafe.Add(a, uint32(gy+s4))) = uint8(s5)
	s6 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gz = s6 + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gz
	cn = gz
gA:
	s9 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if s9 == cn {
		goto gB
	}
	gA = cn
gC:
	tc = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	td = 0
	*(*uint8)(unsafe.Add(a, uint32(gA+tc))) = uint8(td)
	te = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = te + 1
gD:
	tg = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = tg + 1
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	goto gh
gE:
	s7 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(s7)
	s8 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cn = s8
	goto gA
gy:
	m.StepsLeft = b - 1
	s2 = Fn11088(m, aK, 1, 64)
	a = m.M
	b = m.StepsLeft
	if s2 == 0 {
		goto gE
	}
	s3 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gy = s3
	goto gz
gF:
	tf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(tf)
	goto gD
gB:
	m.StepsLeft = b - 1
	ta = Fn11088(m, aK, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ta == 0 {
		goto gF
	}
	tb = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gA = tb
	goto gC
gG:
	gK = 1
	tJ = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	gL = int32(*(*uint8)(unsafe.Add(a, uint32(tJ))))
	switch gL - 79 {
	case 0, 2:
		cr = gK
		goto al
	case 1:
		goto gH
	default:
	}
	switch gL - 202 {
	case 0, 2:
		cr = gK
		goto al
	default:
	}
gH:
	cr = 0
al:
	cs = l0 + 16
	gM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	tK = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if gM == tK {
		goto gI
	}
	gN = gM
gJ:
	tN = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tO = 241
	*(*uint8)(unsafe.Add(a, uint32(gN+tN))) = uint8(tO)
	tP = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gO = tP + 1
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = gO
	ct = gO
gK:
	tS = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if tS == ct {
		goto gL
	}
	gP = ct
gM:
	tV = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	tW = 0
	*(*uint8)(unsafe.Add(a, uint32(gP+tV))) = uint8(tW)
	tX = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = tX + 1
gN:
	tZ = *(*int32)(unsafe.Add(a, uint32(l0)+68))
	gQ = 1
	*(*int32)(unsafe.Add(a, uint32(l0)+68)) = tZ + gQ
	m.StepsLeft = b - 1
	Fn4706(m, l0, 0)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, gQ)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b - 1
	Fn4706(m, l0, f)
	a = m.M
	b = m.StepsLeft
	gR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	t0 = *(*int32)(unsafe.Add(a, uint32(l0)+24))
	if gR == t0 {
		goto gO
	}
	gS = gR
gP:
	t3 = *(*int32)(unsafe.Add(a, uint32(l0)+16))
	*(*uint8)(unsafe.Add(a, uint32(gS+t3))) = uint8(cr)
	t4 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	*(*int32)(unsafe.Add(a, uint32(l0)+20)) = t4 + 1
gQ:
	goto ak
gi:
	ti = int32(*(*uint8)(unsafe.Add(a, uint32(l0)+305)))
	if ti != 0 {
		goto gG
	}
	goto gj
gk:
	tj = *(*int32)(unsafe.Add(a, uint32(l0)+316))
	tk = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn4732(m, l0, 1, tj, tk)
	a = m.M
	b = m.StepsLeft
	goto gl
gR:
	tt = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(tt)
	tu = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cq = tu
	goto gq
gn:
	m.StepsLeft = b - 1
	to = Fn11088(m, cp, 1, 64)
	a = m.M
	b = m.StepsLeft
	if to == 0 {
		goto gR
	}
	tp = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gF = tp
	goto gp
gS:
	tB = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(tB)
	goto gt
gr:
	m.StepsLeft = b - 1
	tw = Fn11088(m, cp, 1, 64)
	a = m.M
	b = m.StepsLeft
	if tw == 0 {
		goto gS
	}
	tx = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gH = tx
	goto gs
gT:
	tI = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(tI)
	goto ak
gu:
	m.StepsLeft = b - 1
	tE = Fn11088(m, cp, 1, 64)
	a = m.M
	b = m.StepsLeft
	if tE == 0 {
		goto gT
	}
	tF = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gJ = tF
	goto gv
gU:
	tQ = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(tQ)
	tR = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	ct = tR
	goto gK
gI:
	m.StepsLeft = b - 1
	tL = Fn1773(m, cs, 1)
	a = m.M
	b = m.StepsLeft
	if tL == 0 {
		goto gU
	}
	tM = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gN = tM
	goto gJ
gV:
	tY = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(tY)
	goto gN
gL:
	m.StepsLeft = b - 1
	tT = Fn1773(m, cs, 1)
	a = m.M
	b = m.StepsLeft
	if tT == 0 {
		goto gV
	}
	tU = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gP = tU
	goto gM
gW:
	t5 = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(t5)
	goto gQ
gO:
	m.StepsLeft = b - 1
	t1 = Fn1773(m, cs, 1)
	a = m.M
	b = m.StepsLeft
	if t1 == 0 {
		goto gW
	}
	t2 = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gS = t2
	goto gP
eU:
	n = 1
	goto b
gX:
	uf = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(uf)
	ug = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	cw = ug
	goto eY
eW:
	m.StepsLeft = b - 1
	ua = Fn11088(m, cv, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ua == 0 {
		goto gX
	}
	ub = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	gZ = ub
	goto eX
gY:
	un = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(un)
	goto e1
eZ:
	m.StepsLeft = b - 1
	ui = Fn11088(m, cv, 1, 64)
	a = m.M
	b = m.StepsLeft
	if ui == 0 {
		goto gY
	}
	uj = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g1 = uj
	goto e0
gZ:
	uu = 0
	*(*uint8)(unsafe.Add(a, uint32(l0)+60)) = uint8(uu)
	goto e4
e2:
	m.StepsLeft = b - 1
	uq = Fn11088(m, cv, 1, 64)
	a = m.M
	b = m.StepsLeft
	if uq == 0 {
		goto gZ
	}
	ur = *(*int32)(unsafe.Add(a, uint32(l0)+20))
	g3 = ur
	goto e3
ad:
	g7 = *(*int32)(unsafe.Add(a, uint32(ac)))
	g8 = *(*int32)(unsafe.Add(a, uint32(g7)+8))
	if g8&18433 != 0 {
		goto d
	}
	g9 = *(*int32)(unsafe.Add(a, uint32(g7)))
	ha = *(*int32)(unsafe.Add(a, uint32(g9)))
	hb = *(*int32)(unsafe.Add(a, uint32(ha)+8))
	hc = 0
	if base.B2i32(hb == hc)|base.B2i32(ha == 25358736) == hc {
		goto g0
	}
g1:
	if g8&2 != 0 {
		goto g2
	}
g3:
	he = 1
	uH = *(*int32)(unsafe.Add(a, uint32(l0)+296))
	uI = int32(*(*uint8)(unsafe.Add(a, uint32(uH))))
	uJ = int32(*(*uint8)(unsafe.Add(a, uint32(uI<<3)+uint32(_consts[23]))))
	if uJ&2 != 0 {
		v = he
		goto h
	}
	hf = *(*int32)(unsafe.Add(a, uint32(g9)+8))
	if hf == 0 {
		v = he
		goto h
	}
	D = hf
g4:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	uK = *(*int32)(unsafe.Add(a, uint32(D)))
	uL = *(*int32)(unsafe.Add(a, uint32(uK)+4))
	hg = uL & 16
	hh = int32(uint32(hg) >> 4)
	if hg == 0 {
		v = hh
		goto h
	}
	uM = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	uN = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	Fn6985(m, e+24, D, uM, uN)
	a = m.M
	b = m.StepsLeft
	uO = int32(*(*uint8)(unsafe.Add(a, uint32(e)+28)))
	if uO != 0 {
		goto g5
	}
g6:
	uQ = *(*int32)(unsafe.Add(a, uint32(D)))
	uR = *(*int32)(unsafe.Add(a, uint32(uQ)))
	aL = *(*int32)(unsafe.Add(a, uint32(uR)))
	cz = *(*int32)(unsafe.Add(a, uint32(aL)+8))
	if cz == 0 {
		Q = aL
		goto v
	}
	uS = *(*int32)(unsafe.Add(a, uint32(cz)+16))
	if uS == 0 {
		Q = aL
		goto v
	}
	hi = *(*int32)(unsafe.Add(a, uint32(cz)+20))
	if hi != 0 {
		goto g7
	}
	ae = aL
g8:
	if ae == 25515568 {
		Q = ae
		goto v
	}
	if ae != 25515592 {
		goto d
	}
	Q = ae
v:
	if base.B2i32(uint32(Q) < 25493792)|base.B2i32(25494656 <= uint32(Q)) != 0 {
		goto n
	}
	R = *(*int32)(unsafe.Add(a, uint32(d)))
	if R&1 != 0 {
		goto d
	}
	if R&6 != 0 {
		goto n
	}
	cA = *(*int32)(unsafe.Add(a, uint32(R)+4))
	if cA == 0 {
		goto n
	}
	u0 = *(*int32)(unsafe.Add(a, uint32(R)+8))
	hk = *(*int32)(unsafe.Add(a, uint32(R)))
	if hk&64 != 0 {
		goto g9
	}
	E = u0
ha:
	hl = hk & 1024
	if hl != 0 {
		goto hb
	}
	u2 = int32(*(*uint16)(unsafe.Add(a, uint32(E))))
	aM = u2
hc:
	if uint32((aM-48)&65535) < 10 {
		goto am
	}
	switch aM - 73 {
	case 0, 5:
		goto am
	case 1, 2, 3, 4:
		goto n
	default:
	}
	if aM != 45 {
		goto n
	}
am:
	if hl != 0 {
		goto hd
	}
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+36)) = E + cA<<1
	m.StepsLeft = b - 1
	Fn6193(m, e+8, e+32)
	a = m.M
	b = m.StepsLeft
he:
	u3 = int32(*(*uint8)(unsafe.Add(a, uint32(e)+16)))
	if u3 != 0 {
		goto d
	}
n:
	u4 = *(*int32)(unsafe.Add(a, uint32(D)))
	u5 = *(*int32)(unsafe.Add(a, uint32(u4)))
	hm = *(*int32)(unsafe.Add(a, uint32(u5)+8))
	if hm != 0 {
		D = hm
		goto g4
	}
	v = hh
	goto h
ac:
	ad = 0
	*(*uint16)(unsafe.Add(a, uint32(e)+12)) = uint16(ad)
	m.StepsLeft = b - 1
	uC = Fn6860(m, g5, ac, cy, e+8)
	a = m.M
	b = m.StepsLeft
	if uC == ad {
		v = ad
		goto h
	}
	uD = int32(*(*uint8)(unsafe.Add(a, uint32(e)+12)))
	if uD != 0 {
		v = ad
		goto h
	}
	uE = int32(*(*uint8)(unsafe.Add(a, uint32(e)+13)))
	if uE == 2 {
		v = ad
		goto h
	}
	goto ad
g0:
	uF = *(*int32)(unsafe.Add(a, uint32(hb)))
	if uF != 0 {
		goto d
	}
	goto g1
g2:
	hd = *(*int32)(unsafe.Add(a, uint32(d)))
	if hd&7 != 4 {
		goto d
	}
	uG = *(*int32)(unsafe.Add(a, uint32(hd&-8)+4))
	if uG != -3 {
		goto d
	}
	goto g3
g5:
	uP = int32(*(*uint8)(unsafe.Add(a, uint32(e)+24)))
	if uP&24 != 0 {
		goto d
	}
	goto g6
g7:
	uT = *(*int32)(unsafe.Add(a, uint32(l0)+288))
	uU = *(*int32)(unsafe.Add(a, uint32(uT)+112))
	uV = *(*int32)(unsafe.Add(a, uint32(uU)+uint32(_consts[2])))
	uW = *(*int32)(unsafe.Add(a, uint32(d)))
	m.StepsLeft = b - 1
	uX = m.T0[hi].(func(*base.Module, int32, int32, int32) int32)(m, uV, uW, D)
	a = m.M
	b = m.StepsLeft
	uY = *(*int32)(unsafe.Add(a, uint32(D)))
	uZ = *(*int32)(unsafe.Add(a, uint32(uY)))
	hj = *(*int32)(unsafe.Add(a, uint32(uZ)))
	if uX == 0 {
		Q = hj
		goto v
	}
	ae = hj
	goto g8
g9:
	E = R + 8
	goto ha
hb:
	u1 = int32(*(*uint8)(unsafe.Add(a, uint32(E))))
	aM = u1
	goto hc
hd:
	*(*int32)(unsafe.Add(a, uint32(e)+40)) = E
	*(*int32)(unsafe.Add(a, uint32(e)+44)) = cA + E
	m.StepsLeft = b - 1
	Fn6195(m, e+8, e+40)
	a = m.M
	b = m.StepsLeft
	goto he
eg:
	n = 0
	goto b
}
func Fn6239(m *base.Module, l0 int32, l1 int32, l2 int32, l3 int32) int32 {
	b := m.StepsLeft
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	a := m.M
	var y, Q, ee, ef, eg, eh, a0, ei, a1, a2, ej, a3, R, a4, e, d int32
	var ek, el, S, a5, a6, a7, em, a8, a9, g, ba, h, en, bb, eo, T int32
	var ep, eq, er, es, et, eu, bc, bd, be, bf, bg, i, bh, j, ev, bi int32
	var ew, U, ex, ey, ez, eA, eB, eC, bj, bk, bl, bm, bn, k, bo, l int32
	var eD, bp, eE, bq, eF, br, eG, V, eH, eI, eJ, eK, bs, bt, bu, bv int32
	var bw, n, bx, o, eL, by, eM, bz, eN, bA, eO, W, eP, eQ, eR, eS int32
	var bB, bC, bD, X, bE, Y, bF, bG, z, bH, bI, bJ, bK, Z, C, aa int32
	var bL, bM, bN, bO, ab, bP, bQ, bR, bS, ac, bT, ad, bU, D, ae, bV int32
	var bW, bX, bY, af, bZ, b0, b1, b2, ag, b3, ah, b4, E, ai, b5, b6 int32
	var b7, b8, aj, b9, ca, cb, cc, cd, ce, ak, cf, al, eT, cg, ch, ci int32
	var cj, am, ck, an, eU, cl, cm, cn, co, ao, cp, ap, eV, cq, cr, cs int32
	var ct, aq, cu, ar, eW, cv, cw, cx, f, eX, eY, as, cy, cz, cA, eZ int32
	var e0, J, e1, e2, A, cB, F, e3, cC, cD, e4, e5, e6, e7, e8, e9 int32
	var at, K, c, cE, fa, fb, au, cF, cG, cH, fc, cI, cJ, cK, cL, cM int32
	var cN, cO, cP, p, cQ, q, fd, cR, fe, cS, ff, cT, fg, av, fh, fi int32
	var fj, fk, cU, cV, cW, r, cX, s, fl, cY, fm, cZ, fn, c0, fo, aw int32
	var fp, fq, fr, fs, c1, c2, c3, t, c4, u, ft, c5, fu, ax, fv, fw int32
	var fx, fy, fz, fA, c6, c7, c8, v, c9, w, fB, da, fC, ay, fD, fE int32
	var fF, fG, fH, fI, db, dc, dd, de, az, aA, df, dg, B, dh, di, dj int32
	var dk, aB, dl, G, aC, dm, dn, do, dp, aD, dq, dr, ds, dt, aE, du int32
	var aF, H, aG, dv, dw, dx, dy, aH, dz, aI, dA, dB, aJ, dC, aK, I int32
	var aL, dD, dE, dF, dG, aM, dH, aN, dI, dJ, x, dK, dL, aO, aP, dM int32
	var fJ, dN, dO, dP, dQ, aQ, aR, dR, fK, dS, dT, dU, dV, aS, aT, dW int32
	var fL, dX, dY, dZ, d0, aU, aV, d1, fM, d2, d3 int32
	var aW, aX, d4, d5, aY, d6, L, d7, N, d8, d9, ea, aZ, eb, O, ec int64
	var P, ed int64
	var fN, fO float32
	y = 1
	if l2 == 0 {
		x = y
		goto c
	}
	aW = *(*int64)(unsafe.Add(a, uint32(l0+16)))
	if aW&-4294967296 != -498216206336 {
		goto h
	}
	Q = l1 + 16
	aX = *(*int64)(unsafe.Add(a, uint32(Q)))
	if aX&-4294967296 != -498216206336 {
		goto h
	}
	ee = *(*int32)(unsafe.Add(a, uint32(l0)+12))
	ef = int32(*(*uint8)(unsafe.Add(a, uint32(ee-16))))
	if ef&8 == 0 {
		goto i
	}
	eg = *(*int32)(unsafe.Add(a, uint32(l1)+12))
	eh = int32(*(*uint8)(unsafe.Add(a, uint32(eg-16))))
	if eh&8 == 0 {
		goto i
	}
	a0 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aW)+16)))
	ei = int32(*(*uint8)(unsafe.Add(a, uint32(a0))))
	if ei != 0 {
		goto u
	}
	a1 = 24
v:
	a2 = *(*int32)(unsafe.Add(a, uint32(base.I32_wrap_i64(aX)+16)))
	ej = int32(*(*uint8)(unsafe.Add(a, uint32(a2))))
	if ej != 0 {
		goto w
	}
	a3 = 24
x:
	if a0+a1 != a2+a3 {
		R = Q
		goto e
	}
j:
	d9 = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if d9&-4294967296 != -523986010112 {
		goto y
	}
	cx = 0
z:
	f = cx + l3
	eX = *(*int32)(unsafe.Add(a, uint32(l1)))
	eY = *(*int32)(unsafe.Add(a, uint32(eX)))
	as = *(*int32)(unsafe.Add(a, uint32(eY)))
	cy = 25494368
	if uint32(as) < uint32(cy) {
		goto A
	}
	cz = cy
B:
	if uint32(as) < 25494080 {
		goto C
	}
	cA = cz
D:
	eZ = base.I32_div_s(as-cA, int32(24))
	switch eZ {
	case 0, 1, 8:
		goto E
	case 2, 3, 11:
		J = 2
		goto d
	case 4, 5, 6:
		goto F
	case 7, 9, 10, 13:
		goto G
	default:
	case 14:
		goto H
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599653
	base.Wasm_trap_unreachable()
	for {
	}
b:
	m.StepsLeft = b
	return 1
a:
	m.StepsLeft = b - 1
	Fn1062(m, c)
	a = m.M
	b = m.StepsLeft
	m.StepsLeft = b
	return 1
k:
	aU = dZ
	aV = d0
	d1 = cJ
I:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fM = *(*int32)(unsafe.Add(a, uint32(aU)))
	*(*uint8)(unsafe.Add(a, uint32(aV))) = uint8(fM)
	d2 = 1
	d3 = d1 - d2
	if d3 != 0 {
		aU = aU + 4
		aV = aV + d2
		d1 = d3
		goto I
	}
	goto a
l:
	aS = dU
	aT = dV
	dW = cL
J:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fL = *(*int32)(unsafe.Add(a, uint32(aS)))
	*(*uint8)(unsafe.Add(a, uint32(aT))) = uint8(fL)
	dX = 1
	dY = dW - dX
	if dY != 0 {
		aS = aS + 4
		aT = aT + dX
		dW = dY
		goto J
	}
	goto a
m:
	aQ = dP
	aR = dQ
	dR = cN
K:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fK = int32(*(*uint8)(unsafe.Add(a, uint32(aQ))))
	*(*uint8)(unsafe.Add(a, uint32(aR))) = uint8(fK)
	dS = 1
	dT = dR - dS
	if dT != 0 {
		aQ = aQ + 2
		aR = aR + dS
		dR = dT
		goto K
	}
	goto a
n:
	aO = dK
	aP = dL
	dM = cP
L:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fJ = int32(*(*uint8)(unsafe.Add(a, uint32(aO))))
	*(*uint8)(unsafe.Add(a, uint32(aP))) = uint8(fJ)
	dN = 1
	dO = dM - dN
	if dO != 0 {
		aO = aO + 2
		aP = aP + dN
		dM = dO
		goto L
	}
	goto a
c:
	m.StepsLeft = b
	return x
e:
	d4 = *(*int64)(unsafe.Add(a, uint32(l0+40)))
	if d4&-4294967296 != -523986010112 {
		goto M
	}
	a4 = 0
N:
	e = a4 + l3
	d5 = *(*int64)(unsafe.Add(a, uint32(R)+24))
	if d5&-4294967296 != -523986010112 {
		goto O
	}
	d = 0
P:
	ek = *(*int32)(unsafe.Add(a, uint32(l1)))
	el = *(*int32)(unsafe.Add(a, uint32(ek)))
	S = *(*int32)(unsafe.Add(a, uint32(el)))
	a5 = 25494368
	if uint32(S) < uint32(a5) {
		goto Q
	}
	a6 = a5
R:
	if uint32(S) < 25494080 {
		goto S
	}
	a7 = a6
T:
	em = base.I32_div_s(S-a7, int32(24))
	switch em {
	case 0, 1, 8:
		goto U
	case 2:
		goto V
	case 3:
		goto W
	case 4:
		goto X
	case 5:
		goto Y
	case 6:
		goto Z
	case 7:
		goto aa
	default:
	case 11:
		goto ab
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
h:
	if l0 == l1 {
		goto j
	}
	R = l1 + 16
	goto e
i:
	if base.I32_wrap_i64(aW) == base.I32_wrap_i64(aX) {
		goto j
	}
	R = Q
	goto e
u:
	a1 = 96
	goto v
w:
	a3 = 96
	goto x
M:
	a4 = base.I32_wrap_i64(d4)
	goto N
O:
	d = base.I32_wrap_i64(d5)
	goto P
o:
	aq = cs
	cu = a9
	ar = ct
ac:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eW = *(*int32)(unsafe.Add(a, uint32(ar)))
	*(*uint8)(unsafe.Add(a, uint32(aq))) = uint8(eW)
	cv = 1
	cw = cu - cv
	if cw != 0 {
		aq = aq + cv
		cu = cw
		ar = ar + 4
		goto ac
	}
	x = y
	goto c
p:
	ao = cn
	cp = bg
	ap = co
ad:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eV = *(*int32)(unsafe.Add(a, uint32(ap)))
	*(*uint8)(unsafe.Add(a, uint32(ao))) = uint8(eV)
	cq = 1
	cr = cp - cq
	if cr != 0 {
		ao = ao + cq
		cp = cr
		ap = ap + 4
		goto ad
	}
	x = y
	goto c
q:
	am = ci
	ck = bn
	an = cj
ae:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eU = int32(*(*uint8)(unsafe.Add(a, uint32(an))))
	*(*uint8)(unsafe.Add(a, uint32(am))) = uint8(eU)
	cl = 1
	cm = ck - cl
	if cm != 0 {
		am = am + cl
		ck = cm
		an = an + 2
		goto ae
	}
	x = y
	goto c
r:
	ak = cd
	cf = bw
	al = ce
af:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eT = int32(*(*uint8)(unsafe.Add(a, uint32(al))))
	*(*uint8)(unsafe.Add(a, uint32(ak))) = uint8(eT)
	cg = 1
	ch = cf - cg
	if ch != 0 {
		ak = ak + cg
		cf = ch
		al = al + 2
		goto af
	}
	x = y
	goto c
aa:
	ag = e
	b3 = l2
	ah = d
ag:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	b4 = 0
	N = *(*int64)(unsafe.Add(a, uint32(ah)))
	E = base.I32_wrap_i64(int64(uint64(N)>>52)) & 2047
	if base.B2i32(uint32(E) < 1023)|base.B2i32(1082 < uint32(E)) == b4 {
		goto ah
	}
	ca = b4
ai:
	cb = 1
	*(*uint8)(unsafe.Add(a, uint32(ag))) = uint8(ca)
	cc = b3 - cb
	if cc != 0 {
		ag = ag + cb
		b3 = cc
		ah = ah + 8
		goto ag
	}
	goto b
Z:
	ac = e
	bT = l2
	ad = d
aj:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bU = 0
	fN = *(*float32)(unsafe.Add(a, uint32(ad)))
	L = base.I64_reinterpret_f64(base.F64_promote_f32(fN))
	D = base.I32_wrap_i64(int64(uint64(L)>>52)) & 2047
	if base.B2i32(uint32(D) < 1023)|base.B2i32(1082 < uint32(D)) == bU {
		goto ak
	}
	b0 = bU
al:
	b1 = 1
	*(*uint8)(unsafe.Add(a, uint32(ac))) = uint8(b0)
	b2 = bT - b1
	if b2 != 0 {
		ac = ac + b1
		bT = b2
		ad = ad + 4
		goto aj
	}
	goto b
ab:
	X = e
	bE = l2
	Y = d
am:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	bF = int32(*(*uint16)(unsafe.Add(a, uint32(Y))))
	bG = bF << 16 & -2147483648
	z = bF & 32767
	if z != 0 {
		goto an
	}
	Z = bG
ao:
	C = int32(uint32(Z)>>20) & 2047
	if base.B2i32(uint32(C) < 1023)|base.B2i32(1082 < uint32(C)) == 0 {
		goto ap
	}
	bQ = 0
aq:
	bR = 1
	*(*uint8)(unsafe.Add(a, uint32(X))) = uint8(bQ)
	bS = bE - bR
	if bS != 0 {
		X = X + bR
		bE = bS
		Y = Y + 2
		goto am
	}
	goto b
U:
	if l2 == 0 {
		x = y
		goto c
	}
	base.MemoryCopy(m, e, d, l2)
	goto b
V:
	bv = 7
	bw = l2 & bv
	if uint32(l2-1) < uint32(bv) {
		cd = e
		ce = d
		goto r
	}
	n = e
	bx = l2 & -8
	o = d
ar:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eL = int32(*(*uint8)(unsafe.Add(a, uint32(o))))
	*(*uint8)(unsafe.Add(a, uint32(n))) = uint8(eL)
	by = 2
	eM = int32(*(*uint8)(unsafe.Add(a, uint32(o+by))))
	*(*uint8)(unsafe.Add(a, uint32(n+1))) = uint8(eM)
	bz = 4
	eN = int32(*(*uint8)(unsafe.Add(a, uint32(o+bz))))
	*(*uint8)(unsafe.Add(a, uint32(n+by))) = uint8(eN)
	bA = 6
	eO = int32(*(*uint8)(unsafe.Add(a, uint32(o+bA))))
	*(*uint8)(unsafe.Add(a, uint32(n+3))) = uint8(eO)
	W = 8
	eP = int32(*(*uint8)(unsafe.Add(a, uint32(o+W))))
	*(*uint8)(unsafe.Add(a, uint32(n+bz))) = uint8(eP)
	eQ = int32(*(*uint8)(unsafe.Add(a, uint32(o+10))))
	*(*uint8)(unsafe.Add(a, uint32(n+5))) = uint8(eQ)
	eR = int32(*(*uint8)(unsafe.Add(a, uint32(o+12))))
	*(*uint8)(unsafe.Add(a, uint32(n+bA))) = uint8(eR)
	eS = int32(*(*uint8)(unsafe.Add(a, uint32(o+14))))
	*(*uint8)(unsafe.Add(a, uint32(n+7))) = uint8(eS)
	bB = n + W
	bC = o + 16
	bD = bx - W
	if bD != 0 {
		n = bB
		bx = bD
		o = bC
		goto ar
	}
	if bw != 0 {
		cd = bB
		ce = bC
		goto r
	}
	goto b
W:
	bm = 7
	bn = l2 & bm
	if uint32(l2-1) < uint32(bm) {
		ci = e
		cj = d
		goto q
	}
	k = e
	bo = l2 & -8
	l = d
as:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	eD = int32(*(*uint8)(unsafe.Add(a, uint32(l))))
	*(*uint8)(unsafe.Add(a, uint32(k))) = uint8(eD)
	bp = 2
	eE = int32(*(*uint8)(unsafe.Add(a, uint32(l+bp))))
	*(*uint8)(unsafe.Add(a, uint32(k+1))) = uint8(eE)
	bq = 4
	eF = int32(*(*uint8)(unsafe.Add(a, uint32(l+bq))))
	*(*uint8)(unsafe.Add(a, uint32(k+bp))) = uint8(eF)
	br = 6
	eG = int32(*(*uint8)(unsafe.Add(a, uint32(l+br))))
	*(*uint8)(unsafe.Add(a, uint32(k+3))) = uint8(eG)
	V = 8
	eH = int32(*(*uint8)(unsafe.Add(a, uint32(l+V))))
	*(*uint8)(unsafe.Add(a, uint32(k+bq))) = uint8(eH)
	eI = int32(*(*uint8)(unsafe.Add(a, uint32(l+10))))
	*(*uint8)(unsafe.Add(a, uint32(k+5))) = uint8(eI)
	eJ = int32(*(*uint8)(unsafe.Add(a, uint32(l+12))))
	*(*uint8)(unsafe.Add(a, uint32(k+br))) = uint8(eJ)
	eK = int32(*(*uint8)(unsafe.Add(a, uint32(l+14))))
	*(*uint8)(unsafe.Add(a, uint32(k+7))) = uint8(eK)
	bs = k + V
	bt = l + 16
	bu = bo - V
	if bu != 0 {
		k = bs
		bo = bu
		l = bt
		goto as
	}
	if bn != 0 {
		ci = bs
		cj = bt
		goto q
	}
	goto b
X:
	bf = 7
	bg = l2 & bf
	if uint32(l2-1) < uint32(bf) {
		cn = e
		co = d
		goto p
	}
	i = e
	bh = l2 & -8
	j = d
at:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ev = *(*int32)(unsafe.Add(a, uint32(j)))
	*(*uint8)(unsafe.Add(a, uint32(i))) = uint8(ev)
	bi = 4
	ew = *(*int32)(unsafe.Add(a, uint32(j+bi)))
	*(*uint8)(unsafe.Add(a, uint32(i+1))) = uint8(ew)
	U = 8
	ex = *(*int32)(unsafe.Add(a, uint32(j+U)))
	*(*uint8)(unsafe.Add(a, uint32(i+2))) = uint8(ex)
	ey = *(*int32)(unsafe.Add(a, uint32(j+12)))
	*(*uint8)(unsafe.Add(a, uint32(i+3))) = uint8(ey)
	ez = *(*int32)(unsafe.Add(a, uint32(j+16)))
	*(*uint8)(unsafe.Add(a, uint32(i+bi))) = uint8(ez)
	eA = *(*int32)(unsafe.Add(a, uint32(j+20)))
	*(*uint8)(unsafe.Add(a, uint32(i+5))) = uint8(eA)
	eB = *(*int32)(unsafe.Add(a, uint32(j+24)))
	*(*uint8)(unsafe.Add(a, uint32(i+6))) = uint8(eB)
	eC = *(*int32)(unsafe.Add(a, uint32(j+28)))
	*(*uint8)(unsafe.Add(a, uint32(i+7))) = uint8(eC)
	bj = i + U
	bk = j + 32
	bl = bh - U
	if bl != 0 {
		i = bj
		bh = bl
		j = bk
		goto at
	}
	if bg != 0 {
		cn = bj
		co = bk
		goto p
	}
	goto b
Y:
	a8 = 7
	a9 = l2 & a8
	if uint32(l2-1) < uint32(a8) {
		cs = e
		ct = d
		goto o
	}
	g = e
	ba = l2 & -8
	h = d
au:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	en = *(*int32)(unsafe.Add(a, uint32(h)))
	*(*uint8)(unsafe.Add(a, uint32(g))) = uint8(en)
	bb = 4
	eo = *(*int32)(unsafe.Add(a, uint32(h+bb)))
	*(*uint8)(unsafe.Add(a, uint32(g+1))) = uint8(eo)
	T = 8
	ep = *(*int32)(unsafe.Add(a, uint32(h+T)))
	*(*uint8)(unsafe.Add(a, uint32(g+2))) = uint8(ep)
	eq = *(*int32)(unsafe.Add(a, uint32(h+12)))
	*(*uint8)(unsafe.Add(a, uint32(g+3))) = uint8(eq)
	er = *(*int32)(unsafe.Add(a, uint32(h+16)))
	*(*uint8)(unsafe.Add(a, uint32(g+bb))) = uint8(er)
	es = *(*int32)(unsafe.Add(a, uint32(h+20)))
	*(*uint8)(unsafe.Add(a, uint32(g+5))) = uint8(es)
	et = *(*int32)(unsafe.Add(a, uint32(h+24)))
	*(*uint8)(unsafe.Add(a, uint32(g+6))) = uint8(et)
	eu = *(*int32)(unsafe.Add(a, uint32(h+28)))
	*(*uint8)(unsafe.Add(a, uint32(g+7))) = uint8(eu)
	bc = g + T
	bd = h + 32
	be = ba - T
	if be != 0 {
		g = bc
		ba = be
		h = bd
		goto au
	}
	if a9 != 0 {
		cs = bc
		ct = bd
		goto o
	}
	goto b
Q:
	a6 = 25494080
	goto R
S:
	a7 = 25493792
	goto T
an:
	bH = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(z)))%32)) | int64(bG))
	if uint32(z) <= 1023 {
		goto av
	}
	bJ = z
	bK = bH
aw:
	Z = bK + bJ<<10
	goto ao
av:
	bI = base.I32_clz(z) - 21
	bJ = z << (uint(bI) % 32)
	bK = bH - bI<<20
	goto aw
ap:
	aY = base.I64_extend_i32_u(Z) << 32
	aa = (C - 1023) & 65535
	bL = 52
	if 1076 <= uint32(C) {
		goto ax
	}
	d6 = int64(uint64(aY) >> (uint(base.I64_extend_i32_u(bL-aa)) % 64))
ay:
	bM = base.I32_wrap_i64(d6)
	bN = 1
	bO = bN << (uint(aa) % 32)
	if uint32(C) < 1031 {
		goto az
	}
	ab = bM
aA:
	if aY < 0 {
		goto aB
	}
	bP = ab
aC:
	bQ = bP
	goto aq
ax:
	d6 = aY << (uint(base.I64_extend_i32_u(aa-bL)) % 64)
	goto ay
az:
	ab = int32(int64(bM&(bO-bN)) + int64(bO))
	goto aA
aB:
	bP = 0 - ab
	goto aC
ak:
	ae = (D - 1023) & 65535
	bV = 52
	if 1076 <= uint32(D) {
		goto aD
	}
	d7 = int64(uint64(L) >> (uint(base.I64_extend_i32_u(bV-ae)) % 64))
aE:
	bW = base.I32_wrap_i64(d7)
	bX = 1
	bY = bX << (uint(ae) % 32)
	if uint32(D) < 1031 {
		goto aF
	}
	af = bW
aG:
	if L < 0 {
		goto aH
	}
	bZ = af
aI:
	b0 = bZ
	goto al
aD:
	d7 = L << (uint(base.I64_extend_i32_u(ae-bV)) % 64)
	goto aE
aF:
	af = int32(int64(bW&(bY-bX)) + int64(bY))
	goto aG
aH:
	bZ = 0 - af
	goto aI
ah:
	ai = (E - 1023) & 65535
	b5 = 52
	if 1076 <= uint32(E) {
		goto aJ
	}
	d8 = int64(uint64(N) >> (uint(base.I64_extend_i32_u(b5-ai)) % 64))
aK:
	b6 = base.I32_wrap_i64(d8)
	b7 = 1
	b8 = b7 << (uint(ai) % 32)
	if uint32(E) < 1031 {
		goto aL
	}
	aj = b6
aM:
	if N < 0 {
		goto aN
	}
	b9 = aj
aO:
	ca = b9
	goto ai
aJ:
	d8 = N << (uint(base.I64_extend_i32_u(ai-b5)) % 64)
	goto aK
aL:
	aj = int32(int64(b6&(b8-b7)) + int64(b8))
	goto aM
aN:
	b9 = 0 - aj
	goto aO
y:
	cx = base.I32_wrap_i64(d9)
	goto z
d:
	e1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	e2 = *(*int32)(unsafe.Add(a, uint32(e1&-1048576)+32))
	A = l2 * J
	m.StepsLeft = b - 1
	cB = Fn1061(m, A)
	a = m.M
	b = m.StepsLeft
	if cB == 0 {
		goto aP
	}
	c = cB
aQ:
	if A != 0 {
		goto aR
	}
aS:
	fa = *(*int32)(unsafe.Add(a, uint32(l1)))
	fb = *(*int32)(unsafe.Add(a, uint32(fa)))
	au = *(*int32)(unsafe.Add(a, uint32(fb)))
	cF = 25494368
	if uint32(au) < uint32(cF) {
		goto aT
	}
	cG = cF
aU:
	if uint32(au) < 25494080 {
		goto aV
	}
	cH = cG
aW:
	fc = base.I32_div_s(au-cH, int32(24))
	switch fc {
	case 0, 1, 8:
		goto a
	case 2:
		goto aX
	case 3:
		goto aY
	case 4:
		goto aZ
	case 5:
		goto a0
	case 6:
		goto a1
	case 7:
		goto a2
	default:
	case 11:
		goto a3
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8599443
	base.Wasm_trap_unreachable()
	for {
	}
F:
	J = 4
	goto d
H:
	J = 16
	goto d
G:
	J = 8
	goto d
E:
	if l2 == 0 {
		x = y
		goto c
	}
	e0 = *(*int32)(unsafe.Add(a, uint32(l1+40)))
	base.MemoryCopy(m, f, e0, l2)
	goto b
A:
	cz = 25494080
	goto B
C:
	cA = 25493792
	goto D
aP:
	F = 0
	e3 = m.G1
	cC = *(*int32)(unsafe.Add(a, uint32(e3+172)))
	cD = *(*int32)(unsafe.Add(a, uint32(e2)))
	e4 = *(*int32)(unsafe.Add(a, uint32(cD)+68))
	if cC != e4 {
		at = F
		goto f
	}
	e5 = *(*int32)(unsafe.Add(a, uint32(cC)+112))
	e6 = *(*int32)(unsafe.Add(a, uint32(e5)+968))
	if e6 != 0 {
		at = F
		goto f
	}
	m.StepsLeft = b - 1
	Fn3511(m, cD+832)
	a = m.M
	b = m.StepsLeft
	switch F {
	case 0:
		goto a4
	case 1:
		goto a5
	case 2:
		goto a6
	default:
	}
	*(*int32)(unsafe.Add(a, _consts[0])) = 8623015
	base.Wasm_trap_unreachable()
	for {
	}
g:
	if K == 0 {
		x = F
		goto c
	}
	c = K
	goto aQ
f:
	K = at
	goto g
a4:
	m.StepsLeft = b - 1
	e9 = Fn1061(m, A)
	a = m.M
	b = m.StepsLeft
	at = e9
	goto f
a6:
	m.StepsLeft = b - 1
	e8 = Fn1064(m, F, A)
	a = m.M
	b = m.StepsLeft
	K = e8
	goto g
a5:
	m.StepsLeft = b - 1
	e7 = Fn1063(m, A, 1)
	a = m.M
	b = m.StepsLeft
	K = e7
	goto g
aR:
	ea = *(*int64)(unsafe.Add(a, uint32(l1+40)))
	if ea&-4294967296 != -523986010112 {
		goto a7
	}
	cE = 0
a8:
	base.MemoryCopy(m, c, cE, A)
	goto aS
a7:
	cE = base.I32_wrap_i64(ea)
	goto a8
a2:
	aJ = c
	dC = l2
	aK = f
a9:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	P = *(*int64)(unsafe.Add(a, uint32(aJ)))
	I = base.I32_wrap_i64(int64(uint64(P)>>52)) & 2047
	if uint32(I) < 1023 {
		aN = 0
		goto s
	}
	if 1082 < uint32(I) {
		aN = 0
		goto s
	}
	aL = (I - 1023) & 65535
	dD = 52
	if 1076 <= uint32(I) {
		goto ba
	}
	ed = int64(uint64(P) >> (uint(base.I64_extend_i32_u(dD-aL)) % 64))
bb:
	dE = base.I32_wrap_i64(ed)
	dF = 1
	dG = dF << (uint(aL) % 32)
	if uint32(I) < 1031 {
		goto bc
	}
	aM = dE
bd:
	if P < 0 {
		goto be
	}
	dH = aM
bf:
	aN = dH
s:
	dI = 1
	*(*uint8)(unsafe.Add(a, uint32(aK))) = uint8(aN)
	dJ = dC - dI
	if dJ != 0 {
		aJ = aJ + 8
		dC = dJ
		aK = aK + dI
		goto a9
	}
	goto a
a1:
	aE = c
	du = l2
	aF = f
bg:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fO = *(*float32)(unsafe.Add(a, uint32(aE)))
	O = base.I64_reinterpret_f64(base.F64_promote_f32(fO))
	H = base.I32_wrap_i64(int64(uint64(O)>>52)) & 2047
	if uint32(H) < 1023 {
		aI = 0
		goto t
	}
	if 1082 < uint32(H) {
		aI = 0
		goto t
	}
	aG = (H - 1023) & 65535
	dv = 52
	if 1076 <= uint32(H) {
		goto bh
	}
	ec = int64(uint64(O) >> (uint(base.I64_extend_i32_u(dv-aG)) % 64))
bi:
	dw = base.I32_wrap_i64(ec)
	dx = 1
	dy = dx << (uint(aG) % 32)
	if uint32(H) < 1031 {
		goto bj
	}
	aH = dw
bk:
	if O < 0 {
		goto bl
	}
	dz = aH
bm:
	aI = dz
t:
	dA = 1
	*(*uint8)(unsafe.Add(a, uint32(aF))) = uint8(aI)
	dB = du - dA
	if dB != 0 {
		aE = aE + 4
		du = dB
		aF = aF + dA
		goto bg
	}
	goto a
a3:
	de = l2
	az = f
	aA = c
bn:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	df = int32(*(*uint16)(unsafe.Add(a, uint32(aA))))
	dg = df << 16 & -2147483648
	B = df & 32767
	if B != 0 {
		goto bo
	}
	aB = dg
bp:
	dl = 0
	G = int32(uint32(aB)>>20) & 2047
	if base.B2i32(uint32(G) < 1023)|base.B2i32(1082 < uint32(G)) == dl {
		goto bq
	}
	dr = dl
br:
	ds = 1
	*(*uint8)(unsafe.Add(a, uint32(az))) = uint8(dr)
	dt = de - ds
	if dt != 0 {
		de = dt
		az = az + ds
		aA = aA + 2
		goto bn
	}
	goto a
bs:
	v = c
	c9 = l2 & -8
	w = f
bt:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fB = *(*int32)(unsafe.Add(a, uint32(v)))
	*(*uint8)(unsafe.Add(a, uint32(w))) = uint8(fB)
	da = 4
	fC = *(*int32)(unsafe.Add(a, uint32(v+da)))
	*(*uint8)(unsafe.Add(a, uint32(w+1))) = uint8(fC)
	ay = 8
	fD = *(*int32)(unsafe.Add(a, uint32(v+ay)))
	*(*uint8)(unsafe.Add(a, uint32(w+2))) = uint8(fD)
	fE = *(*int32)(unsafe.Add(a, uint32(v+12)))
	*(*uint8)(unsafe.Add(a, uint32(w+3))) = uint8(fE)
	fF = *(*int32)(unsafe.Add(a, uint32(v+16)))
	*(*uint8)(unsafe.Add(a, uint32(w+da))) = uint8(fF)
	fG = *(*int32)(unsafe.Add(a, uint32(v+20)))
	*(*uint8)(unsafe.Add(a, uint32(w+5))) = uint8(fG)
	fH = *(*int32)(unsafe.Add(a, uint32(v+24)))
	*(*uint8)(unsafe.Add(a, uint32(w+6))) = uint8(fH)
	fI = *(*int32)(unsafe.Add(a, uint32(v+28)))
	*(*uint8)(unsafe.Add(a, uint32(w+7))) = uint8(fI)
	db = w + ay
	dc = v + 32
	dd = c9 - ay
	if dd != 0 {
		v = dc
		c9 = dd
		w = db
		goto bt
	}
	if cJ != 0 {
		dZ = dc
		d0 = db
		goto k
	}
	goto a
bu:
	t = c
	c4 = l2 & -8
	u = f
bv:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	ft = *(*int32)(unsafe.Add(a, uint32(t)))
	*(*uint8)(unsafe.Add(a, uint32(u))) = uint8(ft)
	c5 = 4
	fu = *(*int32)(unsafe.Add(a, uint32(t+c5)))
	*(*uint8)(unsafe.Add(a, uint32(u+1))) = uint8(fu)
	ax = 8
	fv = *(*int32)(unsafe.Add(a, uint32(t+ax)))
	*(*uint8)(unsafe.Add(a, uint32(u+2))) = uint8(fv)
	fw = *(*int32)(unsafe.Add(a, uint32(t+12)))
	*(*uint8)(unsafe.Add(a, uint32(u+3))) = uint8(fw)
	fx = *(*int32)(unsafe.Add(a, uint32(t+16)))
	*(*uint8)(unsafe.Add(a, uint32(u+c5))) = uint8(fx)
	fy = *(*int32)(unsafe.Add(a, uint32(t+20)))
	*(*uint8)(unsafe.Add(a, uint32(u+5))) = uint8(fy)
	fz = *(*int32)(unsafe.Add(a, uint32(t+24)))
	*(*uint8)(unsafe.Add(a, uint32(u+6))) = uint8(fz)
	fA = *(*int32)(unsafe.Add(a, uint32(t+28)))
	*(*uint8)(unsafe.Add(a, uint32(u+7))) = uint8(fA)
	c6 = u + ax
	c7 = t + 32
	c8 = c4 - ax
	if c8 != 0 {
		t = c7
		c4 = c8
		u = c6
		goto bv
	}
	if cL != 0 {
		dU = c7
		dV = c6
		goto l
	}
	goto a
bw:
	r = c
	cX = l2 & -8
	s = f
bx:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fl = int32(*(*uint8)(unsafe.Add(a, uint32(r))))
	*(*uint8)(unsafe.Add(a, uint32(s))) = uint8(fl)
	cY = 2
	fm = int32(*(*uint8)(unsafe.Add(a, uint32(r+cY))))
	*(*uint8)(unsafe.Add(a, uint32(s+1))) = uint8(fm)
	cZ = 4
	fn = int32(*(*uint8)(unsafe.Add(a, uint32(r+cZ))))
	*(*uint8)(unsafe.Add(a, uint32(s+cY))) = uint8(fn)
	c0 = 6
	fo = int32(*(*uint8)(unsafe.Add(a, uint32(r+c0))))
	*(*uint8)(unsafe.Add(a, uint32(s+3))) = uint8(fo)
	aw = 8
	fp = int32(*(*uint8)(unsafe.Add(a, uint32(r+aw))))
	*(*uint8)(unsafe.Add(a, uint32(s+cZ))) = uint8(fp)
	fq = int32(*(*uint8)(unsafe.Add(a, uint32(r+10))))
	*(*uint8)(unsafe.Add(a, uint32(s+5))) = uint8(fq)
	fr = int32(*(*uint8)(unsafe.Add(a, uint32(r+12))))
	*(*uint8)(unsafe.Add(a, uint32(s+c0))) = uint8(fr)
	fs = int32(*(*uint8)(unsafe.Add(a, uint32(r+14))))
	*(*uint8)(unsafe.Add(a, uint32(s+7))) = uint8(fs)
	c1 = s + aw
	c2 = r + 16
	c3 = cX - aw
	if c3 != 0 {
		r = c2
		cX = c3
		s = c1
		goto bx
	}
	if cN != 0 {
		dP = c2
		dQ = c1
		goto m
	}
	goto a
aX:
	cO = 7
	cP = l2 & cO
	if uint32(l2-1) < uint32(cO) {
		goto by
	}
	p = c
	cQ = l2 & -8
	q = f
bz:
	b--
	if b < 0 {
		b = base.StepsOut(m, b)
	}
	fd = int32(*(*uint8)(unsafe.Add(a, uint32(p))))
	*(*uint8)(unsafe.Add(a, uint32(q))) = uint8(fd)
	cR = 2
	fe = int32(*(*uint8)(unsafe.Add(a, uint32(p+cR))))
	*(*uint8)(unsafe.Add(a, uint32(q+1))) = uint8(fe)
	cS = 4
	ff = int32(*(*uint8)(unsafe.Add(a, uint32(p+cS))))
	*(*uint8)(unsafe.Add(a, uint32(q+cR))) = uint8(ff)
	cT = 6
	fg = int32(*(*uint8)(unsafe.Add(a, uint32(p+cT))))
	*(*uint8)(unsafe.Add(a, uint32(q+3))) = uint8(fg)
	av = 8
	fh = int32(*(*uint8)(unsafe.Add(a, uint32(p+av))))
	*(*uint8)(unsafe.Add(a, uint32(q+cS))) = uint8(fh)
	fi = int32(*(*uint8)(unsafe.Add(a, uint32(p+10))))
	*(*uint8)(unsafe.Add(a, uint32(q+5))) = uint8(fi)
	fj = int32(*(*uint8)(unsafe.Add(a, uint32(p+12))))
	*(*uint8)(unsafe.Add(a, uint32(q+cT))) = uint8(fj)
	fk = int32(*(*uint8)(unsafe.Add(a, uint32(p+14))))
	*(*uint8)(unsafe.Add(a, uint32(q+7))) = uint8(fk)
	cU = q + av
	cV = p + 16
	cW = cQ - av
	if cW != 0 {
		p = cV
		cQ = cW
		q = cU
		goto bz
	}
	if cP != 0 {
		dK = cV
		dL = cU
		goto n
	}
	goto a
aY:
	cM = 7
	cN = l2 & cM
	if uint32(cM) <= uint32(l2-1) {
		goto bw
	}
	dP = c
	dQ = f
	goto m
aZ:
	cK = 7
	cL = l2 & cK
	if uint32(cK) <= uint32(l2-1) {
		goto bu
	}
	dU = c
	dV = f
	goto l
a0:
	cI = 7
	cJ = l2 & cI
	if uint32(cI) <= uint32(l2-1) {
		goto bs
	}
	dZ = c
	d0 = f
	goto k
aT:
	cG = 25494080
	goto aU
aV:
	cH = 25493792
	goto aW
by:
	dK = c
	dL = f
	goto n
bo:
	dh = int32(int64(int32(1056964608)<<(uint(base.B2i32(31743 < uint32(B)))%32)) | int64(dg))
	if uint32(B) <= 1023 {
		goto bA
	}
	dj = dh
	dk = B
bB:
	aB = dj + dk<<10
	goto bp
bA:
	di = base.I32_clz(B) - 21
	dj = dh - di<<20
	dk = B << (uint(di) % 32)
	goto bB
bq:
	aZ = base.I64_extend_i32_u(aB) << 32
	aC = (G - 1023) & 65535
	dm = 52
	if 1076 <= uint32(G) {
		goto bC
	}
	eb = int64(uint64(aZ) >> (uint(base.I64_extend_i32_u(dm-aC)) % 64))
bD:
	dn = base.I32_wrap_i64(eb)
	do = 1
	dp = do << (uint(aC) % 32)
	if uint32(G) < 1031 {
		goto bE
	}
	aD = dn
bF:
	if aZ < 0 {
		goto bG
	}
	dq = aD
bH:
	dr = dq
	goto br
bC:
	eb = aZ << (uint(base.I64_extend_i32_u(aC-dm)) % 64)
	goto bD
bE:
	aD = int32(int64(dn&(dp-do)) + int64(dp))
	goto bF
bG:
	dq = 0 - aD
	goto bH
bh:
	ec = O << (uint(base.I64_extend_i32_u(aG-dv)) % 64)
	goto bi
bj:
	aH = int32(int64(dw&(dy-dx)) + int64(dy))
	goto bk
bl:
	dz = 0 - aH
	goto bm
ba:
	ed = P << (uint(base.I64_extend_i32_u(aL-dD)) % 64)
	goto bb
bc:
	aM = int32(int64(dE&(dG-dF)) + int64(dG))
	goto bd
be:
	dH = 0 - aM
	goto bf
}
func Fn9853(m *base.Module, l0 int32) {
	d := m.StepsLeft
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	a := m.M
	var m6, Jy, b, Jz, JA, JB, gN, JC, c, JD, bW, JE, JF, f, JG, JH int32
	var bX, gO, m7, bY, bZ, m8, m9, JI, na, gP, nb, JJ, JK, nc, gQ, nd int32
	var JL, ne, nf, ng, nh, JM, JN, gR, aB, JO, ni, nj, nk, JP, JQ, JR int32
	var gS, JS, JT, nl, JU, nm, JV, nn, JW, no, JX, JY, b0, JZ, J0, g int32
	var J1, J2, b1, gT, np, b2, b3, nq, nr, J3, ns, gU, nt, J4, J5, nu int32
	var gV, nv, J6, nw, nx, ny, nz, J7, J8, gW, aC, J9, nA, nB, nC, Ka int32
	var Kb, Kc, gX, Kd, Ke, nD, Kf, nE, Kg, nF, nG, nH, Kh, Ki, b4, Kj int32
	var Kk, h, Kl, Km, b5, gY, nI, b6, b7, nJ, nK, Kn, nL, gZ, nM, Ko int32
	var Kp, nN, g0, nO, Kq, nP, nQ, nR, nS, Kr, Ks, g1, aD, Kt, nT, nU int32
	var nV, Ku, Kv, Kw, g2, Kx, Ky, nW, Kz, nX, KA, nY, KB, nZ, KC, KD int32
	var b8, KE, KF, i, KG, KH, b9, g3, n0, ca, cb, n1, n2, KI, n3, g4 int32
	var n4, KJ, KK, n5, g5, n6, KL, n7, n8, n9, oa, KM, KN, g6, aE, KO int32
	var ob, oc, od, KP, KQ, KR, g7, KS, KT, oe, KU, of, KV, og, KW, oh int32
	var KX, KY, cc, KZ, K0, j, K1, K2, cd, g8, oi, ce, cf, oj, ok, K3 int32
	var ol, g9, om, K4, K5, on, ha, oo, K6, op, oq, or, os, K7, K8, hb int32
	var aF, K9, ot, ou, ov, La, Lb, Lc, hc, Ld, Le, ow, Lf, ox, Lg, oy int32
	var Lh, oz, Li, Lj, cg, Lk, Ll, k, Lm, Ln, ch, hd, oA, ci, cj, oB int32
	var oC, Lo, oD, he, oE, Lp, Lq, oF, hf, oG, Lr, oH, oI, oJ, oK, Ls int32
	var Lt, hg, aG, Lu, oL, oM, oN, Lv, Lw, Lx, hh, Ly, Lz, oO, LA, oP int32
	var LB, oQ, LC, oR, LD, LE, ck, LF, LG, l, LH, LI, cl, hi, oS, cm int32
	var cn, oT, oU, LJ, oV, hj, oW, LK, LL, oX, hk, oY, LM, oZ, o0, o1 int32
	var o2, LN, LO, hl, aH, LP, o3, o4, o5, LQ, LR, LS, hm, LT, LU, o6 int32
	var LV, o7, LW, o8, LX, o9, LY, LZ, co, L0, L2, n, L3, L5, cp, hn int32
	var pa, cq, cr, pb, pc, L7, pd, ho, pe, Ma, Mb, pf, hp, pg, Mc, ph int32
	var pi, pj, pk, Md, Me, hq, aI, Mf, pl, pm, pn, Mg, Mh, Mi, hr, Mj int32
	var Mk, po, Ml, pp, Mm, pq, Mn, pr, Mo, Mp, cs, Mq, Mr, o, Ms, Mt int32
	var ct, hs, ps, cu, cv, pt, pu, Mu, pv, ht, pw, Mv, Mw, px, hu, py int32
	var Mx, pz, pA, pB, pC, My, Mz, hv, aJ, MA, pD, pE, pF, MB, MC, MD int32
	var hw, ME, MF, pG, MG, pH, MH, pI, MI, pJ, MJ, MK, cw, ML, MM, p int32
	var MN, MO, cx, hx, pK, cy, cz, pL, pM, MP, pN, hy, pO, MQ, MR, pP int32
	var hz, pQ, MS, pR, pS, pT, pU, MT, MU, hA, aK, MV, pV, pW, pX, MW int32
	var MX, MY, hB, MZ, M0, pY, M1, pZ, M2, p0, M3, p1, M4, M5, cA, M6 int32
	var M7, q, M8, M9, cB, hC, p2, cC, cD, p3, p4, Na, p5, hD, p6, Nb int32
	var Nc, p7, hE, p8, Nd, p9, qa, qb, qc, Ne, Nf, hF, aL, Ng, qd, qe int32
	var qf, Nh, Ni, Nj, hG, Nk, Nl, qg, Nm, qh, Nn, qi, No, qj, Np, Nq int32
	var cE, Nr, Ns, r, Nt, Nu, cF, hH, qk, cG, cH, ql, qm, Nv, qn, hI int32
	var qo, Nw, Nx, qp, hJ, qq, Ny, qr, qs, qt, qu, Nz, NA, hK, aM, NB int32
	var qv, qw, qx, NC, ND, NE, hL, NF, NG, qy, NH, qz, NI, qA, NJ, qB int32
	var NK, NL, cI, NM, NN, s, NO, NP, cJ, hM, qC, cK, cL, qD, qE, NQ int32
	var qF, hN, qG, NR, NS, qH, hO, qI, NT, qJ, qK, qL, qM, NU, NV, hP int32
	var aN, NW, qN, qO, qP, NX, NY, NZ, hQ, N0, N1, qQ, N2, qR, N3, qS int32
	var N4, qT, N5, N6, cM, N7, N8, t, N9, Oa, cN, hR, qU, cO, cP, qV int32
	var qW, Ob, qX, hS, qY, Oc, Od, qZ, hT, q0, Oe, q1, q2, q3, q4, Of int32
	var Og, hU, aO, Oh, q5, q6, q7, Oi, Oj, Ok, hV, Ol, Om, q8, On, q9 int32
	var Oo, ra, Op, rb, Oq, Or, cQ, Os, Ot, u, Ou, Ov, cR, hW, rc, cS int32
	var cT, rd, re, Ow, rf, hX, rg, Ox, Oy, rh, hY, ri, Oz, rj, rk, rl int32
	var rm, OA, OB, hZ, aP, OC, rn, ro, rp, OD, OE, OF, h0, OG, OH, rq int32
	var OI, rr, OJ, rs, OK, rt, h1, OL, OM, cU, ON, OO, v, OP, OQ, cV int32
	var h2, ru, cW, cX, rv, rw, OR, rx, h3, ry, OS, OT, rz, h4, rA, OU int32
	var rB, rC, rD, rE, OV, OW, h5, aQ, OX, rF, rG, rH, OY, OZ, O0, h6 int32
	var O1, O2, rI, O3, rJ, O4, rK, O5, rL, O6, O7, cY, O8, O9, w, Pa int32
	var Pb, cZ, h7, rM, c0, c1, rN, rO, Pc, rP, h8, rQ, Pd, Pe, rR, h9 int32
	var rS, Pf, rT, rU, rV, rW, Pg, Ph, ia, aR, Pi, rX, rY, rZ, Pj, Pk int32
	var Pl, ib, Pm, Pn, r0, Po, r1, Pp, r2, Pq, r3, Pr, Ps, c2, Pt, Pu int32
	var x, Pv, Pw, c3, ic, r4, c4, c5, r5, r6, Px, r7, id, r8, Py, Pz int32
	var r9, ie, sa, PA, sb, sc, sd, se, PB, PC, ig, aS, PD, sf, sg, sh int32
	var PE, PF, PG, ih, PH, PI, si, PJ, sj, PK, sk, PL, sl, PM, PN, c6 int32
	var PO, PP, y, PQ, PR, c7, ii, sm, c8, c9, sn, so, PS, sp, ij, sq int32
	var PT, PU, sr, ik, ss, PV, st, su, sv, sw, PW, PX, il, aT, PY, sx int32
	var sy, sz, PZ, P0, P1, im, P2, P3, sA, P4, sB, P5, sC, P6, sD, P7 int32
	var P8, da, P9, Qa, z, Qb, Qc, db, in, sE, dc, dd, sF, sG, Qd, sH int32
	var io, sI, Qe, Qf, sJ, ip, sK, Qg, sL, sM, sN, sO, Qh, Qi, iq, aU int32
	var Qj, sP, sQ, sR, Qk, Ql, Qm, ir, Qn, Qo, sS, Qp, sT, Qq, sU, Qr int32
	var sV, Qs, Qt, de, Qu, Qv, A, Qw, Qx, df, is, sW, dg, dh, sX, sY int32
	var Qy, sZ, it, s0, Qz, QA, s1, iu, s2, QB, s3, s4, s5, s6, QC, QD int32
	var iv, aV, QE, s7, s8, s9, QF, QG, QH, iw, QI, QJ, ta, QK, tb, QL int32
	var tc, QM, td, QN, QO, di, QP, QQ, B, QR, QS, dj, ix, te, dk, dl int32
	var tf, tg, QT, th, iy, ti, QU, QV, tj, iz, tk, QW, tl, tm, tn, to int32
	var QX, QY, iA, aW, QZ, tp, tq, tr, Q0, Q1, Q2, iB, Q3, Q4, ts, Q5 int32
	var tt, Q6, tu, Q7, tv, Q8, Q9, dm, Ra, Rb, C, Rc, Rd, dn, iC, tw int32
	var do, dp, tx, ty, Re, tz, iD, tA, Rf, Rg, tB, iE, tC, Rh, tD, tE int32
	var tF, tG, Ri, Rj, iF, aX, Rk, tH, tI, tJ, Rl, Rm, Rn, iG, Ro, Rp int32
	var tK, Rq, tL, Rr, tM, Rs, tN, Rt, Ru, dq, Rv, Rw, D, Rx, Ry, dr int32
	var iH, tO, ds, dt, tP, tQ, Rz, tR, iI, tS, RA, RB, tT, iJ, tU, RC int32
	var tV, tW, tX, tY, RD, RE, iK, aY, RF, tZ, t0, t1, RG, RH, RI, iL int32
	var RJ, RK, t2, RL, t3, RM, t4, RN, t5, RO, RP, du, RQ, RR, E, RS int32
	var RT, dv, iM, t6, dw, dx, t7, t8, RU, t9, iN, ua, RV, RW, ub, iO int32
	var uc, RX, ud, ue, uf, ug, RY, RZ, iP, aZ, R0, uh, ui, uj, R1, R2 int32
	var R3, iQ, R4, R5, uk, R6, ul, R7, um, R8, un, R9, Sa, dy, Sb, Sc int32
	var F, Sd, Se, dz, iR, uo, dA, dB, up, uq, Sf, ur, iS, us, Sg, Sh int32
	var ut, iT, uu, Si, uv, uw, ux, uy, Sj, Sk, iU, a0, Sl, uz, uA, uB int32
	var Sm, Sn, So, iV, Sp, Sq, uC, Sr, uD, Ss, uE, St, uF, Su, Sv, dC int32
	var Sw, Sx, G, Sy, Sz, dD, iW, uG, dE, dF, uH, uI, SA, uJ, iX, uK int32
	var SB, SC, uL, iY, uM, SD, uN, uO, uP, uQ, SE, SF, iZ, a1, SG, uR int32
	var uS, uT, SH, SI, SJ, i0, SK, SL, uU, SM, uV, SN, uW, SO, uX, uY int32
	var SP, SQ, dG, SR, SS, H, ST, SU, dH, i1, uZ, dI, dJ, u0, u1, SV int32
	var u2, i2, u3, SW, SX, u4, i3, u5, SY, u6, u7, u8, u9, SZ, S0, i4 int32
	var a2, S1, va, vb, vc, S2, S3, S4, i5, S5, S6, vd, S7, ve, S8, vf int32
	var S9, vg, Ta, Tb, dK, Tc, Td, I, Te, Tf, dL, i6, vh, dM, dN, vi int32
	var vj, Tg, vk, i7, vl, Th, Ti, vm, i8, vn, Tj, vo, vp, vq, vr, Tk int32
	var Tl, i9, a3, Tm, vs, vt, vu, Tn, To, Tp, ja, Tq, Tr, vv, Ts, vw int32
	var Tt, vx, Tu, vy, Tv, Tw, dO, Tx, Ty, J, Tz, TA, dP, jb, vz, dQ int32
	var dR, vA, vB, TB, vC, jc, vD, TC, TD, vE, jd, vF, TE, vG, vH, vI int32
	var vJ, TF, TG, je, a4, TH, vK, vL, vM, TI, TJ, TK, jf, TL, TM, vN int32
	var TN, vO, TO, vP, TP, vQ, TQ, TR, dS, TS, TT, K, TU, TV, dT, jg int32
	var vR, dU, dV, vS, vT, TW, vU, jh, vV, TX, TY, vW, ji, vX, TZ, vY int32
	var vZ, v0, v1, T0, T1, jj, a5, T2, v2, v3, v4, T3, T4, T5, jk, T6 int32
	var T7, v5, T8, v6, T9, v7, Ua, v8, v9, Ub, Uc, dW, Ud, Ue, L, Uf int32
	var Ug, dX, jl, wa, dY, dZ, wb, wc, Uh, wd, jm, we, Ui, Uj, wf, jn int32
	var wg, Uk, wh, wi, wj, wk, Ul, Um, jo, a6, Un, wl, wm, wn, Uo, Up int32
	var Uq, jp, Ur, Us, wo, Ut, wp, Uu, wq, Uv, wr, Uw, Ux, d0, Uy, Uz int32
	var N, UA, UB, d1, jq, ws, d2, d3, wt, wu, UC, wv, jr, ww, UD, UE int32
	var wx, js, wy, UF, wz, wA, wB, wC, UG, UH, jt, a7, UI, wD, wE, wF int32
	var UJ, UK, UL, ju, UM, UN, wG, UO, wH, UP, wI, UQ, wJ, UR, US, d4 int32
	var UT, UU, O, UV, UW, d5, jv, wK, d6, d7, wL, wM, UX, wN, jw, wO int32
	var UY, UZ, wP, jx, wQ, U0, wR, wS, wT, wU, U1, U2, jy, a8, U3, wV int32
	var wW, wX, U4, U5, U6, jz, U7, U8, wY, U9, wZ, Va, w0, Vb, w1, Vc int32
	var Vd, d8, Ve, Vf, P, Vg, Vh, d9, jA, w2, ea, eb, w3, w4, Vi, w5 int32
	var jB, w6, Vj, Vk, w7, jC, w8, Vl, w9, xa, xb, xc, Vm, Vn, jD, a9 int32
	var Vo, xd, xe, xf, Vp, Vq, Vr, jE, Vs, Vt, xg, Vu, xh, Vv, xi, Vw int32
	var xj, Vx, Vy, ec, Vz, VA, Q, VB, VC, ed, jF, xk, ee, ef, xl, xm int32
	var VD, xn, jG, xo, VE, VF, xp, jH, xq, VG, xr, xs, xt, xu, VH, VI int32
	var jI, ba, VJ, xv, xw, xx, VK, VL, VM, jJ, VN, VO, xy, VP, xz, VQ int32
	var xA, VR, xB, VS, VT, eg, VU, VV, R, VW, VX, eh, jK, xC, ei, ej int32
	var xD, xE, VY, xF, jL, xG, VZ, V0, xH, jM, xI, V1, xJ, xK, xL, xM int32
	var V2, V3, jN, bb, V4, xN, xO, xP, V5, V6, V7, jO, V8, V9, xQ, Wa int32
	var xR, Wb, xS, Wc, xT, Wd, We, ek, Wf, Wg, S, Wh, Wi, el, jP, xU int32
	var em, en, xV, xW, Wj, xX, jQ, xY, Wk, Wl, xZ, jR, x0, Wm, x1, x2 int32
	var x3, x4, Wn, Wo, jS, bc, Wp, x5, x6, x7, Wq, Wr, Ws, jT, Wt, Wu int32
	var x8, Wv, x9, Ww, ya, Wx, yb, Wy, Wz, eo, WA, WB, T, WC, WD, ep int32
	var jU, yc, eq, er, yd, ye, WE, yf, jV, yg, WF, WG, yh, jW, yi, WH int32
	var yj, yk, yl, ym, WI, WJ, jX, bd, WK, yn, yo, yp, WL, WM, WN, jY int32
	var WO, WP, yq, WQ, yr, WR, ys, WS, yt, WT, WU, es, WV, WW, U, WX int32
	var WY, et, jZ, yu, eu, ev, yv, yw, WZ, yx, j0, yy, W0, W1, yz, j1 int32
	var yA, W2, yB, yC, yD, yE, W3, W4, j2, be, W5, yF, yG, yH, W6, W7 int32
	var W8, j3, W9, Xa, yI, Xb, yJ, Xc, yK, Xd, yL, Xe, Xf, ew, Xg, Xh int32
	var V, Xi, Xj, ex, j4, yM, ey, ez, yN, yO, Xk, yP, j5, yQ, Xl, Xm int32
	var yR, j6, yS, Xn, yT, yU, yV, yW, Xo, Xp, j7, bf, Xq, yX, yY, yZ int32
	var Xr, Xs, Xt, j8, Xu, Xv, y0, Xw, y1, Xx, y2, Xy, y3, Xz, XA, eA int32
	var XB, XC, W, XD, XE, eB, j9, y4, eC, eD, y5, y6, XF, y7, ka, y8 int32
	var XG, XH, y9, kb, za, XI, zb, zc, zd, ze, XJ, XK, kc, bg, XL, zf int32
	var zg, zh, XM, XN, XO, kd, XP, XQ, zi, XR, zj, XS, zk, XT, zl, zm int32
	var XU, XV, eE, XW, XX, X, XY, XZ, eF, ke, zn, eG, eH, zo, zp, X0 int32
	var zq, kf, zr, X1, X2, zs, kg, zt, X3, zu, zv, zw, zx, X4, X5, kh int32
	var bh, X6, zy, zz, zA, X7, X8, X9, ki, Ya, Yb, zB, Yc, zC, Yd, zD int32
	var Ye, zE, Yf, Yg, eI, Yh, Yi, Y, Yj, Yk, eJ, kj, zF, eK, eL, zG int32
	var zH, Yl, zI, kk, zJ, Ym, Yn, zK, kl, zL, Yo, zM, zN, zO, zP, Yp int32
	var Yq, km, bi, Yr, zQ, zR, zS, Ys, Yt, Yu, kn, Yv, Yw, zT, Yx, zU int32
	var Yy, zV, Yz, zW, YA, YB, eM, YC, YD, Z, YE, YF, eN, ko, zX, eO int32
	var eP, zY, zZ, YG, z0, kp, z1, YH, YI, z2, kq, z3, YJ, z4, z5, z6 int32
	var z7, YK, YL, kr, bj, YM, z8, z9, Aa, YN, YO, YP, ks, YQ, YR, Ab int32
	var YS, Ac, YT, Ad, YU, Ae, YV, YW, eQ, YX, YY, aa, YZ, Y0, eR, kt int32
	var Af, eS, eT, Ag, Ah, Y1, Ai, ku, Aj, Y2, Y3, Ak, kv, Al, Y4, Am int32
	var An, Ao, Ap, Y5, Y6, kw, bk, Y7, Aq, Ar, As, Y8, Y9, Za, kx, Zb int32
	var Zc, At, Zd, Au, Ze, Av, Zf, Aw, Zg, Zh, eU, Zi, Zj, ab, Zk, Zl int32
	var eV, ky, Ax, eW, eX, Ay, Az, Zm, AA, kz, AB, Zn, Zo, AC, kA, AD int32
	var Zp, AE, AF, AG, AH, Zq, Zr, kB, bl, Zs, AI, AJ, AK, Zt, Zu, Zv int32
	var kC, Zw, Zx, AL, Zy, AM, Zz, AN, ZA, AO, ZB, ZC, eY, ZD, ZE, ac int32
	var ZF, ZG, eZ, kD, AP, e0, e1, AQ, AR, ZH, AS, kE, AT, ZI, ZJ, AU int32
	var kF, AV, ZK, AW, AX, AY, AZ, ZL, ZM, kG, bm, ZN, A0, A1, A2, ZO int32
	var ZP, ZQ, kH, ZR, ZS, A3, ZT, A4, ZU, A5, ZV, ZW, A6, ZX, ZY, e2 int32
	var ZZ, Z0, ad, Z1, Z2, e3, kI, A7, e4, e5, A8, A9, Z3, Ba, kJ, Bb int32
	var Z4, Z5, Bc, kK, Bd, Z6, Be, Bf, Bg, Bh, Z7, Z8, kL, bn, Z9, Bi int32
	var Bj, Bk, aaa, aab, aac, kM, aad, aae, Bl, aaf, Bm, aag, Bn, aah, Bo, aai int32
	var aaj, e6, aak, aal, ae, aam, aan, e7, kN, Bp, e8, e9, Bq, Br, aao, Bs int32
	var kO, Bt, aap, aaq, Bu, kP, Bv, aar, Bw, Bx, By, Bz, aas, aat, kQ, bo int32
	var aau, BA, BB, BC, aav, aaw, aax, kR, aay, aaz, BD, aaA, BE, aaB, BF, aaC int32
	var BG, BH, aaD, aaE, fa, aaF, aaG, af, aaH, aaI, fb, kS, BI, fc, fd, BJ int32
	var BK, aaJ, BL, kT, BM, aaK, aaL, BN, kU, BO, aaM, BP, BQ, BR, BS, aaN int32
	var aaO, kV, bp, aaP, BT, BU, BV, aaQ, aaR, aaS, kW, aaT, aaU, BW, aaV, BX int32
	var aaW, BY, aaX, BZ, aaY, aaZ, fe, aa0, aa1, ag, aa2, aa3, ff, kX, B0, fg int32
	var fh, B1, B2, aa4, B3, kY, B4, aa5, aa6, B5, kZ, B6, aa7, B7, B8, B9 int32
	var Ca, aa8, aa9, k0, bq, aba, Cb, Cc, Cd, abb, abc, abd, k1, abe, abf, Ce int32
	var abg, Cf, abh, Cg, abi, Ch, abj, abk, fi, abl, abm, ah, abn, abo, fj, k2 int32
	var Ci, fk, fl, Cj, Ck, abp, Cl, k3, Cm, abq, abr, Cn, k4, Co, abs, Cp int32
	var Cq, Cr, Cs, abt, abu, k5, br, abv, Ct, Cu, Cv, abw, abx, aby, k6, abz int32
	var abA, Cw, abB, Cx, abC, Cy, abD, Cz, abE, abF, fm, abG, abH, ai, abI, abJ int32
	var fn, k7, CA, fo, fp, CB, CC, abK, CD, k8, CE, abL, abM, CF, k9, CG int32
	var abN, CH, CI, CJ, CK, abO, abP, la, bs, abQ, CL, CM, CN, abR, abS, abT int32
	var lb, abU, abV, CO, abW, CP, abX, CQ, abY, CR, abZ, ab0, fq, ab1, ab2, aj int32
	var ab3, ab4, fr, lc, CS, fs, ft, CT, CU, ab5, CV, ld, CW, ab6, ab7, CX int32
	var le, CY, ab8, CZ, C0, C1, C2, ab9, aca, lf, bt, acb, C3, C4, C5, acc int32
	var acd, ace, lg, acf, acg, C6, ach, C7, aci, C8, acj, C9, Da, ack, acl, fu int32
	var acm, acn, ak, aco, acp, fv, lh, Db, fw, fx, Dc, Dd, acq, De, li, Df int32
	var acr, acs, Dg, lj, Dh, act, Di, Dj, Dk, Dl, acu, acv, lk, bu, acw, Dm int32
	var Dn, Do, acx, acy, acz, ll, acA, acB, Dp, acC, Dq, acD, Dr, acE, Ds, acF int32
	var acG, fy, acH, acI, al, acJ, acK, fz, lm, Dt, fA, fB, Du, Dv, acL, Dw int32
	var ln, Dx, acM, acN, Dy, lo, Dz, acO, DA, DB, DC, DD, acP, acQ, lp, bv int32
	var acR, DE, DF, DG, acS, acT, acU, lq, acV, acW, DH, acX, DI, acY, DJ, acZ int32
	var ac0, lr, ac1, ac2, fC, ac3, ac4, am, ac5, ac6, fD, ls, DK, fE, fF, DL int32
	var DM, ac7, DN, lt, DO, ac8, ac9, DP, lu, DQ, ada, DR, DS, DT, DU, adb int32
	var adc, lv, bw, add, DV, DW, DX, ade, adf, adg, lw, adh, adi, DY, adj, DZ int32
	var adk, D0, D1, D2, adl, adm, fG, adn, ado, an, adp, adq, fH, lx, D3, fI int32
	var fJ, D4, D5, adr, D6, ly, D7, ads, adt, D8, lz, D9, adu, Ea, Eb, Ec int32
	var Ed, adv, adw, lA, bx, adx, Ee, Ef, Eg, ady, adz, adA, lB, adB, adC, Eh int32
	var adD, Ei, adE, Ej, adF, Ek, adG, adH, fK, adI, adJ, ao, adK, adL, fL, lC int32
	var El, fM, fN, Em, En, adM, Eo, lD, Ep, adN, adO, Eq, lE, Er, adP, Es int32
	var Et, Eu, Ev, adQ, adR, lF, by, adS, Ew, Ex, Ey, adT, adU, adV, lG, adW int32
	var adX, Ez, adY, EA, adZ, EB, ad0, EC, ad1, ad2, fO, ad3, ad4, ap, ad5, ad6 int32
	var fP, lH, ED, fQ, fR, EE, EF, ad7, EG, lI, EH, ad8, ad9, EI, lJ, EJ int32
	var aea, EK, EL, EM, EN, aeb, aec, lK, bz, aed, EO, EP, EQ, aee, aef, aeg int32
	var lL, aeh, aei, ER, aej, ES, aek, ET, EU, EV, ael, aem, fS, aen, aeo, aq int32
	var aep, aeq, fT, lM, EW, fU, fV, EX, EY, aer, EZ, lN, E0, aes, aet, E1 int32
	var lO, E2, aeu, E3, E4, E5, E6, aev, aew, lP, bA, aex, E7, E8, E9, aey int32
	var aez, aeA, lQ, aeB, aeC, Fa, aeD, Fb, aeE, Fc, Fd, Fe, aeF, aeG, fW, aeH int32
	var aeI, ar, aeJ, aeK, fX, lR, Ff, fY, fZ, Fg, Fh, aeL, Fi, lS, Fj, aeM int32
	var aeN, Fk, lT, Fl, aeO, Fm, Fn, Fo, Fp, aeP, aeQ, lU, bB, aeR, Fq, Fr int32
	var Fs, aeS, aeT, aeU, lV, aeV, aeW, Ft, aeX, Fu, aeY, Fv, Fw, Fx, aeZ, ae0 int32
	var f0, ae1, ae2, as, ae3, ae4, f1, lW, Fy, f2, f3, Fz, FA, ae5, FB, lX int32
	var FC, ae6, ae7, FD, lY, FE, ae8, FF, FG, FH, FI, ae9, afa, lZ, bC, afb int32
	var FJ, FK, FL, afc, afd, afe, l1, aff, afg, FM, afh, FN, afi, FO, FP, FQ int32
	var afj, afk, f4, afl, afm, at, afn, afo, f5, l2, FR, f6, f7, FS, FT, afp int32
	var FU, l3, FV, afq, afr, FW, l4, FX, afs, FY, FZ, F0, F1, aft, afu, l5 int32
	var bD, afv, F2, F3, F4, afw, afx, afy, l6, afz, afA, F5, afB, F6, afC, F7 int32
	var F8, F9, afD, afE, f8, afF, afG, au, afH, afI, f9, l7, Ga, ga, gb, Gb int32
	var Gc, afJ, Gd, l8, Ge, afK, afL, Gf, l9, Gg, afM, Gh, Gi, Gj, Gk, afN int32
	var afO, ma, bE, afP, Gl, Gm, Gn, afQ, afR, afS, mb, afT, afU, Go, afV, Gp int32
	var afW, Gq, Gr, Gs, afX, afY, gc, afZ, af0, av, af1, af2, gd, mc, Gt, ge int32
	var gf, Gu, Gv, af3, Gw, md, Gx, af4, af5, Gy, me, Gz, af6, GA, GB, GC int32
	var GD, af7, af8, mf, bF, af9, GE, GF, GG, aga, agb, agc, mg, agd, age, GH int32
	var agf, GI, agg, GJ, agh, GK, agi, agj, gg, agk, agl, aw, agm, agn, gh, mh int32
	var GL, gi, gj, GM, GN, ago, GO, mi, GP, agp, agq, GQ, mj, GR, agr, GS int32
	var GT, GU, GV, ags, agt, mk, bG, agu, GW, GX, GY, agv, agw, agx, ml, agy int32
	var agz, GZ, agA, G1, agB, G2, G3, G4, agC, agD, gk, agE, agF, ax, agG, agH int32
	var gl, mm, G5, gm, gn, G6, G7, agI, G8, mn, G9, agJ, agK, Ha, mo, Hb int32
	var agL, Hc, Hd, He, Hf, agM, agN, mp, bH, agO, Hg, Hh, Hi, agP, agQ, agR int32
	var mq, agS, agT, Hj, agU, Hk, agV, Hl, agW, Hm, agX, agY, gp, agZ, ag0, ay int32
	var ag1, ag2, gq, mr, Hn, gr, gs, Ho, Hp, ag3, Hq, ms, Hr, ag4, ag5, Hs int32
	var mt, Ht, ag6, Hu, Hv, Hw, Hx, ag7, ag8, mu, bI, ag9, Hy, Hz, HA, aha int32
	var ahb, ahc, mv, ahd, ahe, HB, ahf, HC, ahg, HD, HE, HF, ahh, ahi, gt, ahj int32
	var ahk, az, ahl, ahm, gu, mw, HG, gv, gw, HH, HI, ahn, HJ, mx, HK, aho int32
	var ahp, HL, my, HM, ahq, HN, HO, HP, HQ, ahr, ahs, mz, bJ, aht, HR, HS int32
	var HT, ahu, ahv, ahw, mA, ahx, ahy, HU, ahz, HV, ahA, HW, ahB, HX, ahC, ahD int32
	var gx, ahE, ahF, aA, ahG, ahH, gy, mB, HY, gz, gA, HZ, H0, ahI, H1, mC int32
	var H2, ahJ, ahK, H3, mD, H4, ahL, H5, H6, H7, H8, ahM, ahN, mE, bK, ahO int32
	var H9, Ia, Ib, ahP, ahQ, ahR, mF, ahS, ahT, Ic, ahU, Id, ahV, Ie, ahW, ahX int32
	var ahY, bN, ahZ, e, ah0, ah1, If, Ig, Ih, Ii, ah2, ah3, Ij, bL, Ik, ah4 int32
	var ah5, gB, ah6, bO, bP, ah7, Il, ah8, mG, bQ, ah9, Im, In, gC, Io, Ip int32
	var Iq, mH, mI, Ir, Is, aia, It, bR, Iu, Iv, Iw, Ix, aib, mJ, mK, Iy int32
	var aic, gD, aid, bS, bT, aie, Iz, aif, mL, IA, IB, gE, IC, ID, IE, IF int32
	var IG, mM, IH, mN, bU, II, mO, mP, mQ, mR, IJ, aig, IK, aih, mS, mT int32
	var aii, mU, IL, aij, IM, aik, IN, IO, mV, mW, mX, IP, IQ, IR, mY, IS int32
	var mZ, ail, aim, ain, IT, aio, IU, aip, IV, IW, aiq, gF, air, ais, IX, ait int32
	var IY, aiu, IZ, m0, I0, I1, aiv, gG, aiw, I2, I3, aix, I4, aiy, aiz, gH int32
	var aiA, aiB, I5, aiC, I6, aiD, I7, gI, aiE, aiF, I8, aiG, I9, aiH, Ja, aiI int32
	var aiJ, aiK, bM, Jb, gJ, gK, aiL, Jc, aiM, Jd, aiN, Je, aiO, Jf, Jg, aiP int32
	var aiQ, Jh, aiR, Ji, aiS, Jj, aiT, aiU, Jk, aiV, Jl, aiW, Jm, m1, Jn, aiX int32
	var bV, Jo, aiY, aiZ, gL, Jp, gM, ai0, m2, ai1, m3, ai2, ai3, Jq, ai4, Jr int32
	var ai5, Js, m4, Jt, Ju, ai6, ai7, Jv, ai8, Jw, ai9, Jx, aja int32
	var m5 int64
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = JC, JM, JP, JX, J7, Ka, Kh, Kr, Ku, KC, KM, KP, KX, K7, La, Li
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Ls, Lv, LD, LN, LQ, LY, Md, Mg, Mo, My, MB, MJ, MT, MW, M4, Ne
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Nh, Np, Nz, NC, NK, NU, NX, N5, Of, Oi, Oq, OA, OD, OL, OV, OY
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = O6, Pg, Pj, Pr, PB, PE, PM, PW, PZ, P7, Qh, Qk, Qs, QC, QF, QN
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = QX, Q0, Q8, Ri, Rl, Rt, RD, RG, RO, RY, R1, R9, Sj, Sm, Su, SE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = SH, SP, SZ, S2, Ta, Tk, Tn, Tv, TF, TI, TQ, T0, T3, Ub, Ul, Uo
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Uw, UG, UJ, UR, U1, U4, Vc, Vm, Vp, Vx, VH, VK, VS, V2, V5, Wd
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = Wn, Wq, Wy, WI, WL, WT, W3, W6, Xe, Xo, Xr, Xz, XJ, XM, XU, X4
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = X7, Yf, Yp, Ys, YA, YK, YN, YV, Y5, Y8, Zg, Zq, Zt, ZB, ZL, ZO
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ZX, Z7, aaa, aai, aas, aav, aaD, aaN, aaQ, aaY, aa8, abb, abj, abt, abw, abE
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = abO, abR, abZ, ab9, acc, ack, acu, acx, acF, acP, acS, ac1, adb, ade, adl, adv
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = ady, adG, adQ, adT, ad1, aeb, aee, ael, aev, aey, aeF, aeP, aeS, aeZ, ae9, afc
	_, _, _, _, _, _, _, _, _, _, _, _, _, _, _, _ = afj, aft, afw, afD, afN, afQ, afX, af7, aga, agi, ags, agv, agC, agM, agP, agX
	_, _, _, _, _, _, _, _, _, _ = ag7, aha, ahh, ahr, ahu, ahC, ahM, ahP, ail, aiy
	m6 = 0
	Jy = m.G0
	b = Jy - 160
	m.G0 = b
	*(*int32)(unsafe.Add(a, _consts[25])) = 5738
	*(*int32)(unsafe.Add(a, _consts[26])) = 1363
	m5 = 0
	*(*int64)(unsafe.Add(a, uint32(b)+136)) = m5
	Jz = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+76)) = uint16(Jz)
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25837860
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25891000
	*(*int32)(unsafe.Add(a, uint32(b)+68)) = m6
	*(*int64)(unsafe.Add(a, uint32(b)+144)) = m5
	*(*int64)(unsafe.Add(a, uint32(b)+152)) = m5
	JA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if m6 < JA {
		goto b
	}
	JB = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(JB)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	gN = 0
	m.StepsLeft = d - 1
	JC = Fn8749(m, b, 25890022, gN, 13)
	a = m.M
	d = m.StepsLeft
	c = b - -64
	JD = m.G0
	bW = JD - 16
	m.G0 = bW
	JE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if gN < JE {
		goto c
	}
	JF = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < JF {
		gS = 30
		goto bQ
	}
	f = *(*int32)(unsafe.Add(a, uint32(c)+80))
	JG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if f != JG {
		goto ei
	}
	if f != 0 {
		goto ej
	}
	bX = 1024
ek:
	if 536870911 < uint32(bX) {
		goto el
	}
	gO = bX << 3
em:
	if gO == 0 {
		goto en
	}
	m.StepsLeft = d - 1
	m7 = Fn1061(m, gO)
	a = m.M
	d = m.StepsLeft
	if m7 == 0 {
		goto eo
	}
	bY = m7
ep:
	bZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if f <= 0 {
		goto bR
	}
	m8 = f << 3
	if m8 == 0 {
		goto bR
	}
	base.MemoryCopy(m, bY, bZ, m8)
bR:
	m9 = 0
	if base.B2i32(bZ == m9)|base.B2i32(bZ == 25542640) == m9 {
		goto eq
	}
	na = f
er:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = bX
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = bY
	gP = na
	nb = bY
es:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = gP + 1
	JJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < JJ {
		goto c
	}
	JK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nc = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if nc < 0 {
		goto et
	}
	gQ = nc >> 5
eu:
	if 65535 < gQ {
		gS = 8
		goto bQ
	}
	nd = nb + gP<<3
	JL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ne = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if ne < 0 {
		goto ev
	}
	nf = ne >> 5
ew:
	*(*int32)(unsafe.Add(a, uint32(nd))) = nf
	*(*uint16)(unsafe.Add(a, uint32(bW)+14)) = uint16(gQ)
	ng = c + 8
	nh = 0
	m.StepsLeft = d - 1
	JM = Fn8749(m, ng, bW+14, nh, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(nd)+4)) = gN
	JN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gR = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if gR < nh {
		goto ex
	}
	aB = gR >> 5
ey:
	if aB != 0 {
		goto ez
	}
eA:
	JQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < JQ {
		goto c
	}
	JR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if JR&1 == 0 {
		goto c
	}
eo:
	gS = 7
bQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = gS
c:
	m.G0 = bW + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	JS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if JS&4 == 0 {
		goto aw
	}
	JT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nl = JT - 4
	JU = *(*int32)(unsafe.Add(a, uint32(nl)))
	nm = JU - 1
	*(*int32)(unsafe.Add(a, uint32(nl))) = nm
	if nm != 0 {
		goto aw
	}
	JV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nn = JV - 4
	if nn == 25542640 {
		goto aw
	}
	m.StepsLeft = d - 1
	Fn1062(m, nn)
	a = m.M
	d = m.StepsLeft
aw:
	JW = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(JW)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	no = 0
	m.StepsLeft = d - 1
	JX = Fn8749(m, b, 25889996, no, 12)
	a = m.M
	d = m.StepsLeft
	JY = m.G0
	b0 = JY - 16
	m.G0 = b0
	JZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if no < JZ {
		goto d
	}
	J0 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < J0 {
		gX = 30
		goto bS
	}
	g = *(*int32)(unsafe.Add(a, uint32(c)+80))
	J1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if g != J1 {
		goto eB
	}
	if g != 0 {
		goto eC
	}
	b1 = 1024
eD:
	if 536870911 < uint32(b1) {
		goto eE
	}
	gT = b1 << 3
eF:
	if gT == 0 {
		goto eG
	}
	m.StepsLeft = d - 1
	np = Fn1061(m, gT)
	a = m.M
	d = m.StepsLeft
	if np == 0 {
		goto eH
	}
	b2 = np
eI:
	b3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if g <= 0 {
		goto bT
	}
	nq = g << 3
	if nq == 0 {
		goto bT
	}
	base.MemoryCopy(m, b2, b3, nq)
bT:
	nr = 0
	if base.B2i32(b3 == nr)|base.B2i32(b3 == 25542640) == nr {
		goto eJ
	}
	ns = g
eK:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b2
	gU = ns
	nt = b2
eL:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = gU + 1
	J4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < J4 {
		goto d
	}
	J5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nu = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if nu < 0 {
		goto eM
	}
	gV = nu >> 5
eN:
	if 65535 < gV {
		gX = 8
		goto bS
	}
	nv = nt + gU<<3
	J6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nw = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if nw < 0 {
		goto eO
	}
	nx = nw >> 5
eP:
	*(*int32)(unsafe.Add(a, uint32(nv))) = nx
	*(*uint16)(unsafe.Add(a, uint32(b0)+14)) = uint16(gV)
	ny = c + 8
	nz = 0
	m.StepsLeft = d - 1
	J7 = Fn8749(m, ny, b0+14, nz, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(nv)+4)) = 1
	J8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gW = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if gW < nz {
		goto eQ
	}
	aC = gW >> 5
eR:
	if aC != 0 {
		goto eS
	}
eT:
	Kb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Kb {
		goto d
	}
	Kc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Kc&1 == 0 {
		goto d
	}
eH:
	gX = 7
bS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = gX
d:
	m.G0 = b0 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Kd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Kd&4 == 0 {
		goto ax
	}
	Ke = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nD = Ke - 4
	Kf = *(*int32)(unsafe.Add(a, uint32(nD)))
	nE = Kf - 1
	*(*int32)(unsafe.Add(a, uint32(nD))) = nE
	if nE != 0 {
		goto ax
	}
	Kg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nF = Kg - 4
	if nF == 25542640 {
		goto ax
	}
	m.StepsLeft = d - 1
	Fn1062(m, nF)
	a = m.M
	d = m.StepsLeft
ax:
	nG = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(nG)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	nH = 0
	m.StepsLeft = d - 1
	Kh = Fn8749(m, b, 25890074, nH, 10)
	a = m.M
	d = m.StepsLeft
	Ki = m.G0
	b4 = Ki - 16
	m.G0 = b4
	Kj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if nH < Kj {
		goto e
	}
	Kk = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Kk {
		g2 = 30
		goto bU
	}
	h = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Kl = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if h != Kl {
		goto eU
	}
	if h != 0 {
		goto eV
	}
	b5 = 1024
eW:
	if 536870911 < uint32(b5) {
		goto eX
	}
	gY = b5 << 3
eY:
	if gY == 0 {
		goto eZ
	}
	m.StepsLeft = d - 1
	nI = Fn1061(m, gY)
	a = m.M
	d = m.StepsLeft
	if nI == 0 {
		goto e0
	}
	b6 = nI
e1:
	b7 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if h <= 0 {
		goto bV
	}
	nJ = h << 3
	if nJ == 0 {
		goto bV
	}
	base.MemoryCopy(m, b6, b7, nJ)
bV:
	nK = 0
	if base.B2i32(b7 == nK)|base.B2i32(b7 == 25542640) == nK {
		goto e2
	}
	nL = h
e3:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b5
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = b6
	gZ = nL
	nM = b6
e4:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = gZ + 1
	Ko = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Ko {
		goto e
	}
	Kp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	nN = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if nN < 0 {
		goto e5
	}
	g0 = nN >> 5
e6:
	if 65535 < g0 {
		g2 = 8
		goto bU
	}
	nO = nM + gZ<<3
	Kq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	nP = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if nP < 0 {
		goto e7
	}
	nQ = nP >> 5
e8:
	*(*int32)(unsafe.Add(a, uint32(nO))) = nQ
	*(*uint16)(unsafe.Add(a, uint32(b4)+14)) = uint16(g0)
	nR = c + 8
	nS = 0
	m.StepsLeft = d - 1
	Kr = Fn8749(m, nR, b4+14, nS, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(nO)+4)) = nG
	Ks = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g1 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if g1 < nS {
		goto e9
	}
	aD = g1 >> 5
fa:
	if aD != 0 {
		goto fb
	}
fc:
	Kv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Kv {
		goto e
	}
	Kw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Kw&1 == 0 {
		goto e
	}
e0:
	g2 = 7
bU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g2
e:
	m.G0 = b4 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Kx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Kx&4 == 0 {
		goto ay
	}
	Ky = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nW = Ky - 4
	Kz = *(*int32)(unsafe.Add(a, uint32(nW)))
	nX = Kz - 1
	*(*int32)(unsafe.Add(a, uint32(nW))) = nX
	if nX != 0 {
		goto ay
	}
	KA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	nY = KA - 4
	if nY == 25542640 {
		goto ay
	}
	m.StepsLeft = d - 1
	Fn1062(m, nY)
	a = m.M
	d = m.StepsLeft
ay:
	KB = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(KB)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	nZ = 0
	m.StepsLeft = d - 1
	KC = Fn8749(m, b, 25890050, nZ, 11)
	a = m.M
	d = m.StepsLeft
	KD = m.G0
	b8 = KD - 16
	m.G0 = b8
	KE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if nZ < KE {
		goto f
	}
	KF = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < KF {
		g7 = 30
		goto bW
	}
	i = *(*int32)(unsafe.Add(a, uint32(c)+80))
	KG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if i != KG {
		goto fd
	}
	if i != 0 {
		goto fe
	}
	b9 = 1024
ff:
	if 536870911 < uint32(b9) {
		goto fg
	}
	g3 = b9 << 3
fh:
	if g3 == 0 {
		goto fi
	}
	m.StepsLeft = d - 1
	n0 = Fn1061(m, g3)
	a = m.M
	d = m.StepsLeft
	if n0 == 0 {
		goto fj
	}
	ca = n0
fk:
	cb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if i <= 0 {
		goto bX
	}
	n1 = i << 3
	if n1 == 0 {
		goto bX
	}
	base.MemoryCopy(m, ca, cb, n1)
bX:
	n2 = 0
	if base.B2i32(cb == n2)|base.B2i32(cb == 25542640) == n2 {
		goto fl
	}
	n3 = i
fm:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = b9
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ca
	g4 = n3
	n4 = ca
fn:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g4 + 1
	KJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < KJ {
		goto f
	}
	KK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	n5 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if n5 < 0 {
		goto fo
	}
	g5 = n5 >> 5
fp:
	if 65535 < g5 {
		g7 = 8
		goto bW
	}
	n6 = n4 + g4<<3
	KL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	n7 = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if n7 < 0 {
		goto fq
	}
	n8 = n7 >> 5
fr:
	*(*int32)(unsafe.Add(a, uint32(n6))) = n8
	*(*uint16)(unsafe.Add(a, uint32(b8)+14)) = uint16(g5)
	n9 = c + 8
	oa = 0
	m.StepsLeft = d - 1
	KM = Fn8749(m, n9, b8+14, oa, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(n6)+4)) = 3
	KN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	g6 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if g6 < oa {
		goto fs
	}
	aE = g6 >> 5
ft:
	if aE != 0 {
		goto fu
	}
fv:
	KQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < KQ {
		goto f
	}
	KR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if KR&1 == 0 {
		goto f
	}
fj:
	g7 = 7
bW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = g7
f:
	m.G0 = b8 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	KS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if KS&4 == 0 {
		goto az
	}
	KT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oe = KT - 4
	KU = *(*int32)(unsafe.Add(a, uint32(oe)))
	of = KU - 1
	*(*int32)(unsafe.Add(a, uint32(oe))) = of
	if of != 0 {
		goto az
	}
	KV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	og = KV - 4
	if og == 25542640 {
		goto az
	}
	m.StepsLeft = d - 1
	Fn1062(m, og)
	a = m.M
	d = m.StepsLeft
az:
	KW = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(KW)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	oh = 0
	m.StepsLeft = d - 1
	KX = Fn8749(m, b, 25890500, oh, 15)
	a = m.M
	d = m.StepsLeft
	KY = m.G0
	cc = KY - 16
	m.G0 = cc
	KZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if oh < KZ {
		goto g
	}
	K0 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < K0 {
		hc = 30
		goto bY
	}
	j = *(*int32)(unsafe.Add(a, uint32(c)+80))
	K1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if j != K1 {
		goto fw
	}
	if j != 0 {
		goto fx
	}
	cd = 1024
fy:
	if 536870911 < uint32(cd) {
		goto fz
	}
	g8 = cd << 3
fA:
	if g8 == 0 {
		goto fB
	}
	m.StepsLeft = d - 1
	oi = Fn1061(m, g8)
	a = m.M
	d = m.StepsLeft
	if oi == 0 {
		goto fC
	}
	ce = oi
fD:
	cf = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if j <= 0 {
		goto bZ
	}
	oj = j << 3
	if oj == 0 {
		goto bZ
	}
	base.MemoryCopy(m, ce, cf, oj)
bZ:
	ok = 0
	if base.B2i32(cf == ok)|base.B2i32(cf == 25542640) == ok {
		goto fE
	}
	ol = j
fF:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cd
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ce
	g9 = ol
	om = ce
fG:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = g9 + 1
	K4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < K4 {
		goto g
	}
	K5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	on = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if on < 0 {
		goto fH
	}
	ha = on >> 5
fI:
	if 65535 < ha {
		hc = 8
		goto bY
	}
	oo = om + g9<<3
	K6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	op = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if op < 0 {
		goto fJ
	}
	oq = op >> 5
fK:
	*(*int32)(unsafe.Add(a, uint32(oo))) = oq
	*(*uint16)(unsafe.Add(a, uint32(cc)+14)) = uint16(ha)
	or = c + 8
	os = 0
	m.StepsLeft = d - 1
	K7 = Fn8749(m, or, cc+14, os, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(oo)+4)) = 4
	K8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hb = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if hb < os {
		goto fL
	}
	aF = hb >> 5
fM:
	if aF != 0 {
		goto fN
	}
fO:
	Lb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Lb {
		goto g
	}
	Lc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Lc&1 == 0 {
		goto g
	}
fC:
	hc = 7
bY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = hc
g:
	m.G0 = cc + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Ld = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Ld&4 == 0 {
		goto aA
	}
	Le = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ow = Le - 4
	Lf = *(*int32)(unsafe.Add(a, uint32(ow)))
	ox = Lf - 1
	*(*int32)(unsafe.Add(a, uint32(ow))) = ox
	if ox != 0 {
		goto aA
	}
	Lg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oy = Lg - 4
	if oy == 25542640 {
		goto aA
	}
	m.StepsLeft = d - 1
	Fn1062(m, oy)
	a = m.M
	d = m.StepsLeft
aA:
	Lh = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Lh)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	oz = 0
	m.StepsLeft = d - 1
	Li = Fn8749(m, b, 25890532, oz, 9)
	a = m.M
	d = m.StepsLeft
	Lj = m.G0
	cg = Lj - 16
	m.G0 = cg
	Lk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if oz < Lk {
		goto h
	}
	Ll = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Ll {
		hh = 30
		goto b0
	}
	k = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Lm = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if k != Lm {
		goto fP
	}
	if k != 0 {
		goto fQ
	}
	ch = 1024
fR:
	if 536870911 < uint32(ch) {
		goto fS
	}
	hd = ch << 3
fT:
	if hd == 0 {
		goto fU
	}
	m.StepsLeft = d - 1
	oA = Fn1061(m, hd)
	a = m.M
	d = m.StepsLeft
	if oA == 0 {
		goto fV
	}
	ci = oA
fW:
	cj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if k <= 0 {
		goto b1
	}
	oB = k << 3
	if oB == 0 {
		goto b1
	}
	base.MemoryCopy(m, ci, cj, oB)
b1:
	oC = 0
	if base.B2i32(cj == oC)|base.B2i32(cj == 25542640) == oC {
		goto fX
	}
	oD = k
fY:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ch
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ci
	he = oD
	oE = ci
fZ:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = he + 1
	Lp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Lp {
		goto h
	}
	Lq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	oF = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if oF < 0 {
		goto f0
	}
	hf = oF >> 5
f1:
	if 65535 < hf {
		hh = 8
		goto b0
	}
	oG = oE + he<<3
	Lr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	oH = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if oH < 0 {
		goto f2
	}
	oI = oH >> 5
f3:
	*(*int32)(unsafe.Add(a, uint32(oG))) = oI
	*(*uint16)(unsafe.Add(a, uint32(cg)+14)) = uint16(hf)
	oJ = c + 8
	oK = 0
	m.StepsLeft = d - 1
	Ls = Fn8749(m, oJ, cg+14, oK, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(oG)+4)) = 5
	Lt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hg = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if hg < oK {
		goto f4
	}
	aG = hg >> 5
f5:
	if aG != 0 {
		goto f6
	}
f7:
	Lw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Lw {
		goto h
	}
	Lx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Lx&1 == 0 {
		goto h
	}
fV:
	hh = 7
b0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = hh
h:
	m.G0 = cg + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Ly = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Ly&4 == 0 {
		goto aB
	}
	Lz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oO = Lz - 4
	LA = *(*int32)(unsafe.Add(a, uint32(oO)))
	oP = LA - 1
	*(*int32)(unsafe.Add(a, uint32(oO))) = oP
	if oP != 0 {
		goto aB
	}
	LB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	oQ = LB - 4
	if oQ == 25542640 {
		goto aB
	}
	m.StepsLeft = d - 1
	Fn1062(m, oQ)
	a = m.M
	d = m.StepsLeft
aB:
	LC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(LC)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	oR = 0
	m.StepsLeft = d - 1
	LD = Fn8749(m, b, 25890116, oR, 7)
	a = m.M
	d = m.StepsLeft
	LE = m.G0
	ck = LE - 16
	m.G0 = ck
	LF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if oR < LF {
		goto i
	}
	LG = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < LG {
		hm = 30
		goto b2
	}
	l = *(*int32)(unsafe.Add(a, uint32(c)+80))
	LH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if l != LH {
		goto f8
	}
	if l != 0 {
		goto f9
	}
	cl = 1024
ga:
	if 536870911 < uint32(cl) {
		goto gb
	}
	hi = cl << 3
gc:
	if hi == 0 {
		goto gd
	}
	m.StepsLeft = d - 1
	oS = Fn1061(m, hi)
	a = m.M
	d = m.StepsLeft
	if oS == 0 {
		goto ge
	}
	cm = oS
gf:
	cn = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if l <= 0 {
		goto b3
	}
	oT = l << 3
	if oT == 0 {
		goto b3
	}
	base.MemoryCopy(m, cm, cn, oT)
b3:
	oU = 0
	if base.B2i32(cn == oU)|base.B2i32(cn == 25542640) == oU {
		goto gg
	}
	oV = l
gh:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cl
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cm
	hj = oV
	oW = cm
gi:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hj + 1
	LK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < LK {
		goto i
	}
	LL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	oX = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if oX < 0 {
		goto gj
	}
	hk = oX >> 5
gk:
	if 65535 < hk {
		hm = 8
		goto b2
	}
	oY = oW + hj<<3
	LM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	oZ = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if oZ < 0 {
		goto gl
	}
	o0 = oZ >> 5
gm:
	*(*int32)(unsafe.Add(a, uint32(oY))) = o0
	*(*uint16)(unsafe.Add(a, uint32(ck)+14)) = uint16(hk)
	o1 = c + 8
	o2 = 0
	m.StepsLeft = d - 1
	LN = Fn8749(m, o1, ck+14, o2, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(oY)+4)) = 6
	LO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hl = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if hl < o2 {
		goto gn
	}
	aH = hl >> 5
gp:
	if aH != 0 {
		goto gq
	}
gr:
	LR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < LR {
		goto i
	}
	LS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if LS&1 == 0 {
		goto i
	}
ge:
	hm = 7
b2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = hm
i:
	m.G0 = ck + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	LT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if LT&4 == 0 {
		goto aC
	}
	LU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o6 = LU - 4
	LV = *(*int32)(unsafe.Add(a, uint32(o6)))
	o7 = LV - 1
	*(*int32)(unsafe.Add(a, uint32(o6))) = o7
	if o7 != 0 {
		goto aC
	}
	LW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	o8 = LW - 4
	if o8 == 25542640 {
		goto aC
	}
	m.StepsLeft = d - 1
	Fn1062(m, o8)
	a = m.M
	d = m.StepsLeft
aC:
	LX = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(LX)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	o9 = 0
	m.StepsLeft = d - 1
	LY = Fn8749(m, b, 25890132, o9, 8)
	a = m.M
	d = m.StepsLeft
	LZ = m.G0
	co = LZ - 16
	m.G0 = co
	L0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if o9 < L0 {
		goto j
	}
	L2 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < L2 {
		hr = 30
		goto b4
	}
	n = *(*int32)(unsafe.Add(a, uint32(c)+80))
	L3 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if n != L3 {
		goto gs
	}
	if n != 0 {
		goto gt
	}
	cp = 1024
gu:
	if 536870911 < uint32(cp) {
		goto gv
	}
	hn = cp << 3
gw:
	if hn == 0 {
		goto gx
	}
	m.StepsLeft = d - 1
	pa = Fn1061(m, hn)
	a = m.M
	d = m.StepsLeft
	if pa == 0 {
		goto gy
	}
	cq = pa
gz:
	cr = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if n <= 0 {
		goto b5
	}
	pb = n << 3
	if pb == 0 {
		goto b5
	}
	base.MemoryCopy(m, cq, cr, pb)
b5:
	pc = 0
	if base.B2i32(cr == pc)|base.B2i32(cr == 25542640) == pc {
		goto gA
	}
	pd = n
gB:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cp
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cq
	ho = pd
	pe = cq
gC:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ho + 1
	Ma = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Ma {
		goto j
	}
	Mb = *(*int32)(unsafe.Add(a, uint32(b)+8))
	pf = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if pf < 0 {
		goto gD
	}
	hp = pf >> 5
gE:
	if 65535 < hp {
		hr = 8
		goto b4
	}
	pg = pe + ho<<3
	Mc = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ph = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if ph < 0 {
		goto gF
	}
	pi = ph >> 5
gG:
	*(*int32)(unsafe.Add(a, uint32(pg))) = pi
	*(*uint16)(unsafe.Add(a, uint32(co)+14)) = uint16(hp)
	pj = c + 8
	pk = 0
	m.StepsLeft = d - 1
	Md = Fn8749(m, pj, co+14, pk, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(pg)+4)) = 7
	Me = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hq = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if hq < pk {
		goto gH
	}
	aI = hq >> 5
gI:
	if aI != 0 {
		goto gJ
	}
gK:
	Mh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Mh {
		goto j
	}
	Mi = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Mi&1 == 0 {
		goto j
	}
gy:
	hr = 7
b4:
	*(*int32)(unsafe.Add(a, uint32(l0))) = hr
j:
	m.G0 = co + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Mj = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Mj&4 == 0 {
		goto aD
	}
	Mk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	po = Mk - 4
	Ml = *(*int32)(unsafe.Add(a, uint32(po)))
	pp = Ml - 1
	*(*int32)(unsafe.Add(a, uint32(po))) = pp
	if pp != 0 {
		goto aD
	}
	Mm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pq = Mm - 4
	if pq == 25542640 {
		goto aD
	}
	m.StepsLeft = d - 1
	Fn1062(m, pq)
	a = m.M
	d = m.StepsLeft
aD:
	Mn = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Mn)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	pr = 0
	m.StepsLeft = d - 1
	Mo = Fn8749(m, b, 25889956, pr, 17)
	a = m.M
	d = m.StepsLeft
	Mp = m.G0
	cs = Mp - 16
	m.G0 = cs
	Mq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if pr < Mq {
		goto k
	}
	Mr = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Mr {
		hw = 30
		goto b6
	}
	o = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Ms = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if o != Ms {
		goto gL
	}
	if o != 0 {
		goto gM
	}
	ct = 1024
gN:
	if 536870911 < uint32(ct) {
		goto gO
	}
	hs = ct << 3
gP:
	if hs == 0 {
		goto gQ
	}
	m.StepsLeft = d - 1
	ps = Fn1061(m, hs)
	a = m.M
	d = m.StepsLeft
	if ps == 0 {
		goto gR
	}
	cu = ps
gS:
	cv = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if o <= 0 {
		goto b7
	}
	pt = o << 3
	if pt == 0 {
		goto b7
	}
	base.MemoryCopy(m, cu, cv, pt)
b7:
	pu = 0
	if base.B2i32(cv == pu)|base.B2i32(cv == 25542640) == pu {
		goto gT
	}
	pv = o
gU:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ct
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cu
	ht = pv
	pw = cu
gV:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ht + 1
	Mv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Mv {
		goto k
	}
	Mw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	px = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if px < 0 {
		goto gW
	}
	hu = px >> 5
gX:
	if 65535 < hu {
		hw = 8
		goto b6
	}
	py = pw + ht<<3
	Mx = *(*int32)(unsafe.Add(a, uint32(c)+16))
	pz = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if pz < 0 {
		goto gY
	}
	pA = pz >> 5
gZ:
	*(*int32)(unsafe.Add(a, uint32(py))) = pA
	*(*uint16)(unsafe.Add(a, uint32(cs)+14)) = uint16(hu)
	pB = c + 8
	pC = 0
	m.StepsLeft = d - 1
	My = Fn8749(m, pB, cs+14, pC, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(py)+4)) = 9
	Mz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hv = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if hv < pC {
		goto g0
	}
	aJ = hv >> 5
g1:
	if aJ != 0 {
		goto g2
	}
g3:
	MC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < MC {
		goto k
	}
	MD = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if MD&1 == 0 {
		goto k
	}
gR:
	hw = 7
b6:
	*(*int32)(unsafe.Add(a, uint32(l0))) = hw
k:
	m.G0 = cs + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	ME = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ME&4 == 0 {
		goto aE
	}
	MF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pG = MF - 4
	MG = *(*int32)(unsafe.Add(a, uint32(pG)))
	pH = MG - 1
	*(*int32)(unsafe.Add(a, uint32(pG))) = pH
	if pH != 0 {
		goto aE
	}
	MH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pI = MH - 4
	if pI == 25542640 {
		goto aE
	}
	m.StepsLeft = d - 1
	Fn1062(m, pI)
	a = m.M
	d = m.StepsLeft
aE:
	MI = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(MI)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	pJ = 0
	m.StepsLeft = d - 1
	MJ = Fn8749(m, b, 25890176, pJ, 19)
	a = m.M
	d = m.StepsLeft
	MK = m.G0
	cw = MK - 16
	m.G0 = cw
	ML = *(*int32)(unsafe.Add(a, uint32(l0)))
	if pJ < ML {
		goto l
	}
	MM = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < MM {
		hB = 30
		goto b8
	}
	p = *(*int32)(unsafe.Add(a, uint32(c)+80))
	MN = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if p != MN {
		goto g4
	}
	if p != 0 {
		goto g5
	}
	cx = 1024
g6:
	if 536870911 < uint32(cx) {
		goto g7
	}
	hx = cx << 3
g8:
	if hx == 0 {
		goto g9
	}
	m.StepsLeft = d - 1
	pK = Fn1061(m, hx)
	a = m.M
	d = m.StepsLeft
	if pK == 0 {
		goto ha
	}
	cy = pK
hb:
	cz = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if p <= 0 {
		goto b9
	}
	pL = p << 3
	if pL == 0 {
		goto b9
	}
	base.MemoryCopy(m, cy, cz, pL)
b9:
	pM = 0
	if base.B2i32(cz == pM)|base.B2i32(cz == 25542640) == pM {
		goto hc
	}
	pN = p
hd:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cx
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cy
	hy = pN
	pO = cy
he:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hy + 1
	MQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < MQ {
		goto l
	}
	MR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	pP = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if pP < 0 {
		goto hf
	}
	hz = pP >> 5
hg:
	if 65535 < hz {
		hB = 8
		goto b8
	}
	pQ = pO + hy<<3
	MS = *(*int32)(unsafe.Add(a, uint32(c)+16))
	pR = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if pR < 0 {
		goto hh
	}
	pS = pR >> 5
hi:
	*(*int32)(unsafe.Add(a, uint32(pQ))) = pS
	*(*uint16)(unsafe.Add(a, uint32(cw)+14)) = uint16(hz)
	pT = c + 8
	pU = 0
	m.StepsLeft = d - 1
	MT = Fn8749(m, pT, cw+14, pU, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(pQ)+4)) = 10
	MU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hA = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if hA < pU {
		goto hj
	}
	aK = hA >> 5
hk:
	if aK != 0 {
		goto hl
	}
hm:
	MX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < MX {
		goto l
	}
	MY = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if MY&1 == 0 {
		goto l
	}
ha:
	hB = 7
b8:
	*(*int32)(unsafe.Add(a, uint32(l0))) = hB
l:
	m.G0 = cw + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	MZ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if MZ&4 == 0 {
		goto aF
	}
	M0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	pY = M0 - 4
	M1 = *(*int32)(unsafe.Add(a, uint32(pY)))
	pZ = M1 - 1
	*(*int32)(unsafe.Add(a, uint32(pY))) = pZ
	if pZ != 0 {
		goto aF
	}
	M2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	p0 = M2 - 4
	if p0 == 25542640 {
		goto aF
	}
	m.StepsLeft = d - 1
	Fn1062(m, p0)
	a = m.M
	d = m.StepsLeft
aF:
	M3 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(M3)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	p1 = 0
	m.StepsLeft = d - 1
	M4 = Fn8749(m, b, 25890258, p1, 27)
	a = m.M
	d = m.StepsLeft
	M5 = m.G0
	cA = M5 - 16
	m.G0 = cA
	M6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if p1 < M6 {
		goto m
	}
	M7 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < M7 {
		hG = 30
		goto ca
	}
	q = *(*int32)(unsafe.Add(a, uint32(c)+80))
	M8 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if q != M8 {
		goto hn
	}
	if q != 0 {
		goto ho
	}
	cB = 1024
hp:
	if 536870911 < uint32(cB) {
		goto hq
	}
	hC = cB << 3
hr:
	if hC == 0 {
		goto hs
	}
	m.StepsLeft = d - 1
	p2 = Fn1061(m, hC)
	a = m.M
	d = m.StepsLeft
	if p2 == 0 {
		goto ht
	}
	cC = p2
hu:
	cD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if q <= 0 {
		goto cb
	}
	p3 = q << 3
	if p3 == 0 {
		goto cb
	}
	base.MemoryCopy(m, cC, cD, p3)
cb:
	p4 = 0
	if base.B2i32(cD == p4)|base.B2i32(cD == 25542640) == p4 {
		goto hv
	}
	p5 = q
hw:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cB
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cC
	hD = p5
	p6 = cC
hx:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hD + 1
	Nb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Nb {
		goto m
	}
	Nc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	p7 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if p7 < 0 {
		goto hy
	}
	hE = p7 >> 5
hz:
	if 65535 < hE {
		hG = 8
		goto ca
	}
	p8 = p6 + hD<<3
	Nd = *(*int32)(unsafe.Add(a, uint32(c)+16))
	p9 = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if p9 < 0 {
		goto hA
	}
	qa = p9 >> 5
hB:
	*(*int32)(unsafe.Add(a, uint32(p8))) = qa
	*(*uint16)(unsafe.Add(a, uint32(cA)+14)) = uint16(hE)
	qb = c + 8
	qc = 0
	m.StepsLeft = d - 1
	Ne = Fn8749(m, qb, cA+14, qc, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(p8)+4)) = 11
	Nf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hF = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if hF < qc {
		goto hC
	}
	aL = hF >> 5
hD:
	if aL != 0 {
		goto hE
	}
hF:
	Ni = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Ni {
		goto m
	}
	Nj = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Nj&1 == 0 {
		goto m
	}
ht:
	hG = 7
ca:
	*(*int32)(unsafe.Add(a, uint32(l0))) = hG
m:
	m.G0 = cA + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Nk = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Nk&4 == 0 {
		goto aG
	}
	Nl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qg = Nl - 4
	Nm = *(*int32)(unsafe.Add(a, uint32(qg)))
	qh = Nm - 1
	*(*int32)(unsafe.Add(a, uint32(qg))) = qh
	if qh != 0 {
		goto aG
	}
	Nn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qi = Nn - 4
	if qi == 25542640 {
		goto aG
	}
	m.StepsLeft = d - 1
	Fn1062(m, qi)
	a = m.M
	d = m.StepsLeft
aG:
	No = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(No)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	qj = 0
	m.StepsLeft = d - 1
	Np = Fn8749(m, b, 25890314, qj, 23)
	a = m.M
	d = m.StepsLeft
	Nq = m.G0
	cE = Nq - 16
	m.G0 = cE
	Nr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if qj < Nr {
		goto n
	}
	Ns = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Ns {
		hL = 30
		goto cc
	}
	r = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Nt = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if r != Nt {
		goto hG
	}
	if r != 0 {
		goto hH
	}
	cF = 1024
hI:
	if 536870911 < uint32(cF) {
		goto hJ
	}
	hH = cF << 3
hK:
	if hH == 0 {
		goto hL
	}
	m.StepsLeft = d - 1
	qk = Fn1061(m, hH)
	a = m.M
	d = m.StepsLeft
	if qk == 0 {
		goto hM
	}
	cG = qk
hN:
	cH = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if r <= 0 {
		goto cd
	}
	ql = r << 3
	if ql == 0 {
		goto cd
	}
	base.MemoryCopy(m, cG, cH, ql)
cd:
	qm = 0
	if base.B2i32(cH == qm)|base.B2i32(cH == 25542640) == qm {
		goto hO
	}
	qn = r
hP:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cF
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cG
	hI = qn
	qo = cG
hQ:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hI + 1
	Nw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Nw {
		goto n
	}
	Nx = *(*int32)(unsafe.Add(a, uint32(b)+8))
	qp = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if qp < 0 {
		goto hR
	}
	hJ = qp >> 5
hS:
	if 65535 < hJ {
		hL = 8
		goto cc
	}
	qq = qo + hI<<3
	Ny = *(*int32)(unsafe.Add(a, uint32(c)+16))
	qr = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if qr < 0 {
		goto hT
	}
	qs = qr >> 5
hU:
	*(*int32)(unsafe.Add(a, uint32(qq))) = qs
	*(*uint16)(unsafe.Add(a, uint32(cE)+14)) = uint16(hJ)
	qt = c + 8
	qu = 0
	m.StepsLeft = d - 1
	Nz = Fn8749(m, qt, cE+14, qu, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(qq)+4)) = 12
	NA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hK = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if hK < qu {
		goto hV
	}
	aM = hK >> 5
hW:
	if aM != 0 {
		goto hX
	}
hY:
	ND = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ND {
		goto n
	}
	NE = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if NE&1 == 0 {
		goto n
	}
hM:
	hL = 7
cc:
	*(*int32)(unsafe.Add(a, uint32(l0))) = hL
n:
	m.G0 = cE + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	NF = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if NF&4 == 0 {
		goto aH
	}
	NG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qy = NG - 4
	NH = *(*int32)(unsafe.Add(a, uint32(qy)))
	qz = NH - 1
	*(*int32)(unsafe.Add(a, uint32(qy))) = qz
	if qz != 0 {
		goto aH
	}
	NI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qA = NI - 4
	if qA == 25542640 {
		goto aH
	}
	m.StepsLeft = d - 1
	Fn1062(m, qA)
	a = m.M
	d = m.StepsLeft
aH:
	NJ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(NJ)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	qB = 0
	m.StepsLeft = d - 1
	NK = Fn8749(m, b, 25888698, qB, 21)
	a = m.M
	d = m.StepsLeft
	NL = m.G0
	cI = NL - 16
	m.G0 = cI
	NM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if qB < NM {
		goto o
	}
	NN = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < NN {
		hQ = 30
		goto ce
	}
	s = *(*int32)(unsafe.Add(a, uint32(c)+80))
	NO = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if s != NO {
		goto hZ
	}
	if s != 0 {
		goto h0
	}
	cJ = 1024
h1:
	if 536870911 < uint32(cJ) {
		goto h2
	}
	hM = cJ << 3
h3:
	if hM == 0 {
		goto h4
	}
	m.StepsLeft = d - 1
	qC = Fn1061(m, hM)
	a = m.M
	d = m.StepsLeft
	if qC == 0 {
		goto h5
	}
	cK = qC
h6:
	cL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if s <= 0 {
		goto cf
	}
	qD = s << 3
	if qD == 0 {
		goto cf
	}
	base.MemoryCopy(m, cK, cL, qD)
cf:
	qE = 0
	if base.B2i32(cL == qE)|base.B2i32(cL == 25542640) == qE {
		goto h7
	}
	qF = s
h8:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cJ
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cK
	hN = qF
	qG = cK
h9:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hN + 1
	NR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < NR {
		goto o
	}
	NS = *(*int32)(unsafe.Add(a, uint32(b)+8))
	qH = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if qH < 0 {
		goto ia
	}
	hO = qH >> 5
ib:
	if 65535 < hO {
		hQ = 8
		goto ce
	}
	qI = qG + hN<<3
	NT = *(*int32)(unsafe.Add(a, uint32(c)+16))
	qJ = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if qJ < 0 {
		goto ic
	}
	qK = qJ >> 5
id:
	*(*int32)(unsafe.Add(a, uint32(qI))) = qK
	*(*uint16)(unsafe.Add(a, uint32(cI)+14)) = uint16(hO)
	qL = c + 8
	qM = 0
	m.StepsLeft = d - 1
	NU = Fn8749(m, qL, cI+14, qM, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(qI)+4)) = 13
	NV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hP = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if hP < qM {
		goto ie
	}
	aN = hP >> 5
ig:
	if aN != 0 {
		goto ih
	}
ii:
	NY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < NY {
		goto o
	}
	NZ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if NZ&1 == 0 {
		goto o
	}
h5:
	hQ = 7
ce:
	*(*int32)(unsafe.Add(a, uint32(l0))) = hQ
o:
	m.G0 = cI + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	N0 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if N0&4 == 0 {
		goto aI
	}
	N1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qQ = N1 - 4
	N2 = *(*int32)(unsafe.Add(a, uint32(qQ)))
	qR = N2 - 1
	*(*int32)(unsafe.Add(a, uint32(qQ))) = qR
	if qR != 0 {
		goto aI
	}
	N3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	qS = N3 - 4
	if qS == 25542640 {
		goto aI
	}
	m.StepsLeft = d - 1
	Fn1062(m, qS)
	a = m.M
	d = m.StepsLeft
aI:
	N4 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(N4)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	qT = 0
	m.StepsLeft = d - 1
	N5 = Fn8749(m, b, 25888742, qT, 19)
	a = m.M
	d = m.StepsLeft
	N6 = m.G0
	cM = N6 - 16
	m.G0 = cM
	N7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if qT < N7 {
		goto p
	}
	N8 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < N8 {
		hV = 30
		goto cg
	}
	t = *(*int32)(unsafe.Add(a, uint32(c)+80))
	N9 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if t != N9 {
		goto ij
	}
	if t != 0 {
		goto ik
	}
	cN = 1024
il:
	if 536870911 < uint32(cN) {
		goto im
	}
	hR = cN << 3
in:
	if hR == 0 {
		goto io
	}
	m.StepsLeft = d - 1
	qU = Fn1061(m, hR)
	a = m.M
	d = m.StepsLeft
	if qU == 0 {
		goto ip
	}
	cO = qU
iq:
	cP = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if t <= 0 {
		goto ch
	}
	qV = t << 3
	if qV == 0 {
		goto ch
	}
	base.MemoryCopy(m, cO, cP, qV)
ch:
	qW = 0
	if base.B2i32(cP == qW)|base.B2i32(cP == 25542640) == qW {
		goto ir
	}
	qX = t
is:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cN
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cO
	hS = qX
	qY = cO
it:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hS + 1
	Oc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Oc {
		goto p
	}
	Od = *(*int32)(unsafe.Add(a, uint32(b)+8))
	qZ = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if qZ < 0 {
		goto iu
	}
	hT = qZ >> 5
iv:
	if 65535 < hT {
		hV = 8
		goto cg
	}
	q0 = qY + hS<<3
	Oe = *(*int32)(unsafe.Add(a, uint32(c)+16))
	q1 = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if q1 < 0 {
		goto iw
	}
	q2 = q1 >> 5
ix:
	*(*int32)(unsafe.Add(a, uint32(q0))) = q2
	*(*uint16)(unsafe.Add(a, uint32(cM)+14)) = uint16(hT)
	q3 = c + 8
	q4 = 0
	m.StepsLeft = d - 1
	Of = Fn8749(m, q3, cM+14, q4, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(q0)+4)) = 14
	Og = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hU = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if hU < q4 {
		goto iy
	}
	aO = hU >> 5
iz:
	if aO != 0 {
		goto iA
	}
iB:
	Oj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Oj {
		goto p
	}
	Ok = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Ok&1 == 0 {
		goto p
	}
ip:
	hV = 7
cg:
	*(*int32)(unsafe.Add(a, uint32(l0))) = hV
p:
	m.G0 = cM + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Ol = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Ol&4 == 0 {
		goto aJ
	}
	Om = *(*int32)(unsafe.Add(a, uint32(b)+16))
	q8 = Om - 4
	On = *(*int32)(unsafe.Add(a, uint32(q8)))
	q9 = On - 1
	*(*int32)(unsafe.Add(a, uint32(q8))) = q9
	if q9 != 0 {
		goto aJ
	}
	Oo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ra = Oo - 4
	if ra == 25542640 {
		goto aJ
	}
	m.StepsLeft = d - 1
	Fn1062(m, ra)
	a = m.M
	d = m.StepsLeft
aJ:
	Op = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Op)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	rb = 0
	m.StepsLeft = d - 1
	Oq = Fn8749(m, b, 25888782, rb, 18)
	a = m.M
	d = m.StepsLeft
	Or = m.G0
	cQ = Or - 16
	m.G0 = cQ
	Os = *(*int32)(unsafe.Add(a, uint32(l0)))
	if rb < Os {
		goto q
	}
	Ot = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Ot {
		h0 = 30
		goto ci
	}
	u = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Ou = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if u != Ou {
		goto iC
	}
	if u != 0 {
		goto iD
	}
	cR = 1024
iE:
	if 536870911 < uint32(cR) {
		goto iF
	}
	hW = cR << 3
iG:
	if hW == 0 {
		goto iH
	}
	m.StepsLeft = d - 1
	rc = Fn1061(m, hW)
	a = m.M
	d = m.StepsLeft
	if rc == 0 {
		goto iI
	}
	cS = rc
iJ:
	cT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if u <= 0 {
		goto cj
	}
	rd = u << 3
	if rd == 0 {
		goto cj
	}
	base.MemoryCopy(m, cS, cT, rd)
cj:
	re = 0
	if base.B2i32(cT == re)|base.B2i32(cT == 25542640) == re {
		goto iK
	}
	rf = u
iL:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cR
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cS
	hX = rf
	rg = cS
iM:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = hX + 1
	Ox = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Ox {
		goto q
	}
	Oy = *(*int32)(unsafe.Add(a, uint32(b)+8))
	rh = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if rh < 0 {
		goto iN
	}
	hY = rh >> 5
iO:
	if 65535 < hY {
		h0 = 8
		goto ci
	}
	ri = rg + hX<<3
	Oz = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rj = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if rj < 0 {
		goto iP
	}
	rk = rj >> 5
iQ:
	*(*int32)(unsafe.Add(a, uint32(ri))) = rk
	*(*uint16)(unsafe.Add(a, uint32(cQ)+14)) = uint16(hY)
	rl = c + 8
	rm = 0
	m.StepsLeft = d - 1
	OA = Fn8749(m, rl, cQ+14, rm, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ri)+4)) = 15
	OB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	hZ = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if hZ < rm {
		goto iR
	}
	aP = hZ >> 5
iS:
	if aP != 0 {
		goto iT
	}
iU:
	OE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < OE {
		goto q
	}
	OF = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if OF&1 == 0 {
		goto q
	}
iI:
	h0 = 7
ci:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h0
q:
	m.G0 = cQ + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	OG = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if OG&4 == 0 {
		goto aK
	}
	OH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rq = OH - 4
	OI = *(*int32)(unsafe.Add(a, uint32(rq)))
	rr = OI - 1
	*(*int32)(unsafe.Add(a, uint32(rq))) = rr
	if rr != 0 {
		goto aK
	}
	OJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rs = OJ - 4
	if rs == 25542640 {
		goto aK
	}
	m.StepsLeft = d - 1
	Fn1062(m, rs)
	a = m.M
	d = m.StepsLeft
aK:
	OK = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(OK)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	rt = 0
	h1 = 16
	m.StepsLeft = d - 1
	OL = Fn8749(m, b, 25888820, rt, h1)
	a = m.M
	d = m.StepsLeft
	OM = m.G0
	cU = OM - h1
	m.G0 = cU
	ON = *(*int32)(unsafe.Add(a, uint32(l0)))
	if rt < ON {
		goto r
	}
	OO = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < OO {
		h6 = 30
		goto ck
	}
	v = *(*int32)(unsafe.Add(a, uint32(c)+80))
	OP = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if v != OP {
		goto iV
	}
	if v != 0 {
		goto iW
	}
	cV = 1024
iX:
	if 536870911 < uint32(cV) {
		goto iY
	}
	h2 = cV << 3
iZ:
	if h2 == 0 {
		goto i0
	}
	m.StepsLeft = d - 1
	ru = Fn1061(m, h2)
	a = m.M
	d = m.StepsLeft
	if ru == 0 {
		goto i1
	}
	cW = ru
i2:
	cX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if v <= 0 {
		goto cl
	}
	rv = v << 3
	if rv == 0 {
		goto cl
	}
	base.MemoryCopy(m, cW, cX, rv)
cl:
	rw = 0
	if base.B2i32(cX == rw)|base.B2i32(cX == 25542640) == rw {
		goto i3
	}
	rx = v
i4:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cV
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = cW
	h3 = rx
	ry = cW
i5:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h3 + 1
	OS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < OS {
		goto r
	}
	OT = *(*int32)(unsafe.Add(a, uint32(b)+8))
	rz = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if rz < 0 {
		goto i6
	}
	h4 = rz >> 5
i7:
	if 65535 < h4 {
		h6 = 8
		goto ck
	}
	rA = ry + h3<<3
	OU = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rB = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if rB < 0 {
		goto i8
	}
	rC = rB >> 5
i9:
	*(*int32)(unsafe.Add(a, uint32(rA))) = rC
	*(*uint16)(unsafe.Add(a, uint32(cU)+14)) = uint16(h4)
	rD = c + 8
	rE = 0
	m.StepsLeft = d - 1
	OV = Fn8749(m, rD, cU+14, rE, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(rA)+4)) = h1
	OW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	h5 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if h5 < rE {
		goto ja
	}
	aQ = h5 >> 5
jb:
	if aQ != 0 {
		goto jc
	}
jd:
	OZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < OZ {
		goto r
	}
	O0 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if O0&1 == 0 {
		goto r
	}
i1:
	h6 = 7
ck:
	*(*int32)(unsafe.Add(a, uint32(l0))) = h6
r:
	m.G0 = cU + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	O1 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if O1&4 == 0 {
		goto aL
	}
	O2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rI = O2 - 4
	O3 = *(*int32)(unsafe.Add(a, uint32(rI)))
	rJ = O3 - 1
	*(*int32)(unsafe.Add(a, uint32(rI))) = rJ
	if rJ != 0 {
		goto aL
	}
	O4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	rK = O4 - 4
	if rK == 25542640 {
		goto aL
	}
	m.StepsLeft = d - 1
	Fn1062(m, rK)
	a = m.M
	d = m.StepsLeft
aL:
	O5 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(O5)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	rL = 0
	m.StepsLeft = d - 1
	O6 = Fn8749(m, b, 25888854, rL, 23)
	a = m.M
	d = m.StepsLeft
	O7 = m.G0
	cY = O7 - 16
	m.G0 = cY
	O8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if rL < O8 {
		goto s
	}
	O9 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < O9 {
		ib = 30
		goto cm
	}
	w = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Pa = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if w != Pa {
		goto je
	}
	if w != 0 {
		goto jf
	}
	cZ = 1024
jg:
	if 536870911 < uint32(cZ) {
		goto jh
	}
	h7 = cZ << 3
ji:
	if h7 == 0 {
		goto jj
	}
	m.StepsLeft = d - 1
	rM = Fn1061(m, h7)
	a = m.M
	d = m.StepsLeft
	if rM == 0 {
		goto jk
	}
	c0 = rM
jl:
	c1 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if w <= 0 {
		goto cn
	}
	rN = w << 3
	if rN == 0 {
		goto cn
	}
	base.MemoryCopy(m, c0, c1, rN)
cn:
	rO = 0
	if base.B2i32(c1 == rO)|base.B2i32(c1 == 25542640) == rO {
		goto jm
	}
	rP = w
jn:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = cZ
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c0
	h8 = rP
	rQ = c0
jo:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = h8 + 1
	Pd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Pd {
		goto s
	}
	Pe = *(*int32)(unsafe.Add(a, uint32(b)+8))
	rR = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if rR < 0 {
		goto jp
	}
	h9 = rR >> 5
jq:
	if 65535 < h9 {
		ib = 8
		goto cm
	}
	rS = rQ + h8<<3
	Pf = *(*int32)(unsafe.Add(a, uint32(c)+16))
	rT = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if rT < 0 {
		goto jr
	}
	rU = rT >> 5
js:
	*(*int32)(unsafe.Add(a, uint32(rS))) = rU
	*(*uint16)(unsafe.Add(a, uint32(cY)+14)) = uint16(h9)
	rV = c + 8
	rW = 0
	m.StepsLeft = d - 1
	Pg = Fn8749(m, rV, cY+14, rW, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(rS)+4)) = 17
	Ph = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ia = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ia < rW {
		goto jt
	}
	aR = ia >> 5
ju:
	if aR != 0 {
		goto jv
	}
jw:
	Pk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Pk {
		goto s
	}
	Pl = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Pl&1 == 0 {
		goto s
	}
jk:
	ib = 7
cm:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ib
s:
	m.G0 = cY + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Pm = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Pm&4 == 0 {
		goto aM
	}
	Pn = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r0 = Pn - 4
	Po = *(*int32)(unsafe.Add(a, uint32(r0)))
	r1 = Po - 1
	*(*int32)(unsafe.Add(a, uint32(r0))) = r1
	if r1 != 0 {
		goto aM
	}
	Pp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	r2 = Pp - 4
	if r2 == 25542640 {
		goto aM
	}
	m.StepsLeft = d - 1
	Fn1062(m, r2)
	a = m.M
	d = m.StepsLeft
aM:
	Pq = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Pq)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	r3 = 0
	m.StepsLeft = d - 1
	Pr = Fn8749(m, b, 25888902, r3, 22)
	a = m.M
	d = m.StepsLeft
	Ps = m.G0
	c2 = Ps - 16
	m.G0 = c2
	Pt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if r3 < Pt {
		goto t
	}
	Pu = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Pu {
		ih = 30
		goto co
	}
	x = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Pv = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if x != Pv {
		goto jx
	}
	if x != 0 {
		goto jy
	}
	c3 = 1024
jz:
	if 536870911 < uint32(c3) {
		goto jA
	}
	ic = c3 << 3
jB:
	if ic == 0 {
		goto jC
	}
	m.StepsLeft = d - 1
	r4 = Fn1061(m, ic)
	a = m.M
	d = m.StepsLeft
	if r4 == 0 {
		goto jD
	}
	c4 = r4
jE:
	c5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if x <= 0 {
		goto cp
	}
	r5 = x << 3
	if r5 == 0 {
		goto cp
	}
	base.MemoryCopy(m, c4, c5, r5)
cp:
	r6 = 0
	if base.B2i32(c5 == r6)|base.B2i32(c5 == 25542640) == r6 {
		goto jF
	}
	r7 = x
jG:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c3
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c4
	id = r7
	r8 = c4
jH:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = id + 1
	Py = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Py {
		goto t
	}
	Pz = *(*int32)(unsafe.Add(a, uint32(b)+8))
	r9 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if r9 < 0 {
		goto jI
	}
	ie = r9 >> 5
jJ:
	if 65535 < ie {
		ih = 8
		goto co
	}
	sa = r8 + id<<3
	PA = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sb = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if sb < 0 {
		goto jK
	}
	sc = sb >> 5
jL:
	*(*int32)(unsafe.Add(a, uint32(sa))) = sc
	*(*uint16)(unsafe.Add(a, uint32(c2)+14)) = uint16(ie)
	sd = c + 8
	se = 0
	m.StepsLeft = d - 1
	PB = Fn8749(m, sd, c2+14, se, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(sa)+4)) = 18
	PC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ig = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ig < se {
		goto jM
	}
	aS = ig >> 5
jN:
	if aS != 0 {
		goto jO
	}
jP:
	PF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < PF {
		goto t
	}
	PG = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if PG&1 == 0 {
		goto t
	}
jD:
	ih = 7
co:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ih
t:
	m.G0 = c2 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	PH = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if PH&4 == 0 {
		goto aN
	}
	PI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	si = PI - 4
	PJ = *(*int32)(unsafe.Add(a, uint32(si)))
	sj = PJ - 1
	*(*int32)(unsafe.Add(a, uint32(si))) = sj
	if sj != 0 {
		goto aN
	}
	PK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sk = PK - 4
	if sk == 25542640 {
		goto aN
	}
	m.StepsLeft = d - 1
	Fn1062(m, sk)
	a = m.M
	d = m.StepsLeft
aN:
	PL = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(PL)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	sl = 0
	m.StepsLeft = d - 1
	PM = Fn8749(m, b, 25888948, sl, 26)
	a = m.M
	d = m.StepsLeft
	PN = m.G0
	c6 = PN - 16
	m.G0 = c6
	PO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if sl < PO {
		goto u
	}
	PP = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < PP {
		im = 30
		goto cq
	}
	y = *(*int32)(unsafe.Add(a, uint32(c)+80))
	PQ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if y != PQ {
		goto jQ
	}
	if y != 0 {
		goto jR
	}
	c7 = 1024
jS:
	if 536870911 < uint32(c7) {
		goto jT
	}
	ii = c7 << 3
jU:
	if ii == 0 {
		goto jV
	}
	m.StepsLeft = d - 1
	sm = Fn1061(m, ii)
	a = m.M
	d = m.StepsLeft
	if sm == 0 {
		goto jW
	}
	c8 = sm
jX:
	c9 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if y <= 0 {
		goto cr
	}
	sn = y << 3
	if sn == 0 {
		goto cr
	}
	base.MemoryCopy(m, c8, c9, sn)
cr:
	so = 0
	if base.B2i32(c9 == so)|base.B2i32(c9 == 25542640) == so {
		goto jY
	}
	sp = y
jZ:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = c7
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = c8
	ij = sp
	sq = c8
j0:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ij + 1
	PT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < PT {
		goto u
	}
	PU = *(*int32)(unsafe.Add(a, uint32(b)+8))
	sr = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if sr < 0 {
		goto j1
	}
	ik = sr >> 5
j2:
	if 65535 < ik {
		im = 8
		goto cq
	}
	ss = sq + ij<<3
	PV = *(*int32)(unsafe.Add(a, uint32(c)+16))
	st = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if st < 0 {
		goto j3
	}
	su = st >> 5
j4:
	*(*int32)(unsafe.Add(a, uint32(ss))) = su
	*(*uint16)(unsafe.Add(a, uint32(c6)+14)) = uint16(ik)
	sv = c + 8
	sw = 0
	m.StepsLeft = d - 1
	PW = Fn8749(m, sv, c6+14, sw, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(ss)+4)) = 19
	PX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	il = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if il < sw {
		goto j5
	}
	aT = il >> 5
j6:
	if aT != 0 {
		goto j7
	}
j8:
	P0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < P0 {
		goto u
	}
	P1 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if P1&1 == 0 {
		goto u
	}
jW:
	im = 7
cq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = im
u:
	m.G0 = c6 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	P2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if P2&4 == 0 {
		goto aO
	}
	P3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sA = P3 - 4
	P4 = *(*int32)(unsafe.Add(a, uint32(sA)))
	sB = P4 - 1
	*(*int32)(unsafe.Add(a, uint32(sA))) = sB
	if sB != 0 {
		goto aO
	}
	P5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sC = P5 - 4
	if sC == 25542640 {
		goto aO
	}
	m.StepsLeft = d - 1
	Fn1062(m, sC)
	a = m.M
	d = m.StepsLeft
aO:
	P6 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(P6)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	sD = 0
	m.StepsLeft = d - 1
	P7 = Fn8749(m, b, 25889002, sD, 24)
	a = m.M
	d = m.StepsLeft
	P8 = m.G0
	da = P8 - 16
	m.G0 = da
	P9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if sD < P9 {
		goto v
	}
	Qa = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Qa {
		ir = 30
		goto cs
	}
	z = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Qb = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if z != Qb {
		goto j9
	}
	if z != 0 {
		goto ka
	}
	db = 1024
kb:
	if 536870911 < uint32(db) {
		goto kc
	}
	in = db << 3
kd:
	if in == 0 {
		goto ke
	}
	m.StepsLeft = d - 1
	sE = Fn1061(m, in)
	a = m.M
	d = m.StepsLeft
	if sE == 0 {
		goto kf
	}
	dc = sE
kg:
	dd = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if z <= 0 {
		goto ct
	}
	sF = z << 3
	if sF == 0 {
		goto ct
	}
	base.MemoryCopy(m, dc, dd, sF)
ct:
	sG = 0
	if base.B2i32(dd == sG)|base.B2i32(dd == 25542640) == sG {
		goto kh
	}
	sH = z
ki:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = db
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dc
	io = sH
	sI = dc
kj:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = io + 1
	Qe = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Qe {
		goto v
	}
	Qf = *(*int32)(unsafe.Add(a, uint32(b)+8))
	sJ = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if sJ < 0 {
		goto kk
	}
	ip = sJ >> 5
kl:
	if 65535 < ip {
		ir = 8
		goto cs
	}
	sK = sI + io<<3
	Qg = *(*int32)(unsafe.Add(a, uint32(c)+16))
	sL = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if sL < 0 {
		goto km
	}
	sM = sL >> 5
kn:
	*(*int32)(unsafe.Add(a, uint32(sK))) = sM
	*(*uint16)(unsafe.Add(a, uint32(da)+14)) = uint16(ip)
	sN = c + 8
	sO = 0
	m.StepsLeft = d - 1
	Qh = Fn8749(m, sN, da+14, sO, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(sK)+4)) = 20
	Qi = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iq = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if iq < sO {
		goto ko
	}
	aU = iq >> 5
kp:
	if aU != 0 {
		goto kq
	}
kr:
	Ql = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Ql {
		goto v
	}
	Qm = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Qm&1 == 0 {
		goto v
	}
kf:
	ir = 7
cs:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ir
v:
	m.G0 = da + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Qn = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Qn&4 == 0 {
		goto aP
	}
	Qo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sS = Qo - 4
	Qp = *(*int32)(unsafe.Add(a, uint32(sS)))
	sT = Qp - 1
	*(*int32)(unsafe.Add(a, uint32(sS))) = sT
	if sT != 0 {
		goto aP
	}
	Qq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	sU = Qq - 4
	if sU == 25542640 {
		goto aP
	}
	m.StepsLeft = d - 1
	Fn1062(m, sU)
	a = m.M
	d = m.StepsLeft
aP:
	Qr = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Qr)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	sV = 0
	m.StepsLeft = d - 1
	Qs = Fn8749(m, b, 25889052, sV, 23)
	a = m.M
	d = m.StepsLeft
	Qt = m.G0
	de = Qt - 16
	m.G0 = de
	Qu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if sV < Qu {
		goto w
	}
	Qv = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Qv {
		iw = 30
		goto cu
	}
	A = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Qw = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if A != Qw {
		goto ks
	}
	if A != 0 {
		goto kt
	}
	df = 1024
ku:
	if 536870911 < uint32(df) {
		goto kv
	}
	is = df << 3
kw:
	if is == 0 {
		goto kx
	}
	m.StepsLeft = d - 1
	sW = Fn1061(m, is)
	a = m.M
	d = m.StepsLeft
	if sW == 0 {
		goto ky
	}
	dg = sW
kz:
	dh = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if A <= 0 {
		goto cv
	}
	sX = A << 3
	if sX == 0 {
		goto cv
	}
	base.MemoryCopy(m, dg, dh, sX)
cv:
	sY = 0
	if base.B2i32(dh == sY)|base.B2i32(dh == 25542640) == sY {
		goto kA
	}
	sZ = A
kB:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = df
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dg
	it = sZ
	s0 = dg
kC:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = it + 1
	Qz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Qz {
		goto w
	}
	QA = *(*int32)(unsafe.Add(a, uint32(b)+8))
	s1 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if s1 < 0 {
		goto kD
	}
	iu = s1 >> 5
kE:
	if 65535 < iu {
		iw = 8
		goto cu
	}
	s2 = s0 + it<<3
	QB = *(*int32)(unsafe.Add(a, uint32(c)+16))
	s3 = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if s3 < 0 {
		goto kF
	}
	s4 = s3 >> 5
kG:
	*(*int32)(unsafe.Add(a, uint32(s2))) = s4
	*(*uint16)(unsafe.Add(a, uint32(de)+14)) = uint16(iu)
	s5 = c + 8
	s6 = 0
	m.StepsLeft = d - 1
	QC = Fn8749(m, s5, de+14, s6, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(s2)+4)) = 21
	QD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iv = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if iv < s6 {
		goto kH
	}
	aV = iv >> 5
kI:
	if aV != 0 {
		goto kJ
	}
kK:
	QG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < QG {
		goto w
	}
	QH = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if QH&1 == 0 {
		goto w
	}
ky:
	iw = 7
cu:
	*(*int32)(unsafe.Add(a, uint32(l0))) = iw
w:
	m.G0 = de + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	QI = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if QI&4 == 0 {
		goto aQ
	}
	QJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ta = QJ - 4
	QK = *(*int32)(unsafe.Add(a, uint32(ta)))
	tb = QK - 1
	*(*int32)(unsafe.Add(a, uint32(ta))) = tb
	if tb != 0 {
		goto aQ
	}
	QL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tc = QL - 4
	if tc == 25542640 {
		goto aQ
	}
	m.StepsLeft = d - 1
	Fn1062(m, tc)
	a = m.M
	d = m.StepsLeft
aQ:
	QM = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(QM)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	td = 0
	m.StepsLeft = d - 1
	QN = Fn8749(m, b, 25889100, td, 21)
	a = m.M
	d = m.StepsLeft
	QO = m.G0
	di = QO - 16
	m.G0 = di
	QP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if td < QP {
		goto x
	}
	QQ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < QQ {
		iB = 30
		goto cw
	}
	B = *(*int32)(unsafe.Add(a, uint32(c)+80))
	QR = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if B != QR {
		goto kL
	}
	if B != 0 {
		goto kM
	}
	dj = 1024
kN:
	if 536870911 < uint32(dj) {
		goto kO
	}
	ix = dj << 3
kP:
	if ix == 0 {
		goto kQ
	}
	m.StepsLeft = d - 1
	te = Fn1061(m, ix)
	a = m.M
	d = m.StepsLeft
	if te == 0 {
		goto kR
	}
	dk = te
kS:
	dl = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if B <= 0 {
		goto cx
	}
	tf = B << 3
	if tf == 0 {
		goto cx
	}
	base.MemoryCopy(m, dk, dl, tf)
cx:
	tg = 0
	if base.B2i32(dl == tg)|base.B2i32(dl == 25542640) == tg {
		goto kT
	}
	th = B
kU:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dj
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dk
	iy = th
	ti = dk
kV:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = iy + 1
	QU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < QU {
		goto x
	}
	QV = *(*int32)(unsafe.Add(a, uint32(b)+8))
	tj = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if tj < 0 {
		goto kW
	}
	iz = tj >> 5
kX:
	if 65535 < iz {
		iB = 8
		goto cw
	}
	tk = ti + iy<<3
	QW = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tl = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if tl < 0 {
		goto kY
	}
	tm = tl >> 5
kZ:
	*(*int32)(unsafe.Add(a, uint32(tk))) = tm
	*(*uint16)(unsafe.Add(a, uint32(di)+14)) = uint16(iz)
	tn = c + 8
	to = 0
	m.StepsLeft = d - 1
	QX = Fn8749(m, tn, di+14, to, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(tk)+4)) = 22
	QY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iA = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if iA < to {
		goto k0
	}
	aW = iA >> 5
k1:
	if aW != 0 {
		goto k2
	}
k3:
	Q1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Q1 {
		goto x
	}
	Q2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Q2&1 == 0 {
		goto x
	}
kR:
	iB = 7
cw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = iB
x:
	m.G0 = di + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Q3 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Q3&4 == 0 {
		goto aR
	}
	Q4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ts = Q4 - 4
	Q5 = *(*int32)(unsafe.Add(a, uint32(ts)))
	tt = Q5 - 1
	*(*int32)(unsafe.Add(a, uint32(ts))) = tt
	if tt != 0 {
		goto aR
	}
	Q6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tu = Q6 - 4
	if tu == 25542640 {
		goto aR
	}
	m.StepsLeft = d - 1
	Fn1062(m, tu)
	a = m.M
	d = m.StepsLeft
aR:
	Q7 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Q7)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	tv = 0
	m.StepsLeft = d - 1
	Q8 = Fn8749(m, b, 25889144, tv, 25)
	a = m.M
	d = m.StepsLeft
	Q9 = m.G0
	dm = Q9 - 16
	m.G0 = dm
	Ra = *(*int32)(unsafe.Add(a, uint32(l0)))
	if tv < Ra {
		goto y
	}
	Rb = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Rb {
		iG = 30
		goto cy
	}
	C = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Rc = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if C != Rc {
		goto k4
	}
	if C != 0 {
		goto k5
	}
	dn = 1024
k6:
	if 536870911 < uint32(dn) {
		goto k7
	}
	iC = dn << 3
k8:
	if iC == 0 {
		goto k9
	}
	m.StepsLeft = d - 1
	tw = Fn1061(m, iC)
	a = m.M
	d = m.StepsLeft
	if tw == 0 {
		goto la
	}
	do = tw
lb:
	dp = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if C <= 0 {
		goto cz
	}
	tx = C << 3
	if tx == 0 {
		goto cz
	}
	base.MemoryCopy(m, do, dp, tx)
cz:
	ty = 0
	if base.B2i32(dp == ty)|base.B2i32(dp == 25542640) == ty {
		goto lc
	}
	tz = C
ld:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dn
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = do
	iD = tz
	tA = do
le:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = iD + 1
	Rf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Rf {
		goto y
	}
	Rg = *(*int32)(unsafe.Add(a, uint32(b)+8))
	tB = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if tB < 0 {
		goto lf
	}
	iE = tB >> 5
lg:
	if 65535 < iE {
		iG = 8
		goto cy
	}
	tC = tA + iD<<3
	Rh = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tD = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if tD < 0 {
		goto lh
	}
	tE = tD >> 5
li:
	*(*int32)(unsafe.Add(a, uint32(tC))) = tE
	*(*uint16)(unsafe.Add(a, uint32(dm)+14)) = uint16(iE)
	tF = c + 8
	tG = 0
	m.StepsLeft = d - 1
	Ri = Fn8749(m, tF, dm+14, tG, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(tC)+4)) = 23
	Rj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iF = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if iF < tG {
		goto lj
	}
	aX = iF >> 5
lk:
	if aX != 0 {
		goto ll
	}
lm:
	Rm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Rm {
		goto y
	}
	Rn = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Rn&1 == 0 {
		goto y
	}
la:
	iG = 7
cy:
	*(*int32)(unsafe.Add(a, uint32(l0))) = iG
y:
	m.G0 = dm + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Ro = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Ro&4 == 0 {
		goto aS
	}
	Rp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tK = Rp - 4
	Rq = *(*int32)(unsafe.Add(a, uint32(tK)))
	tL = Rq - 1
	*(*int32)(unsafe.Add(a, uint32(tK))) = tL
	if tL != 0 {
		goto aS
	}
	Rr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	tM = Rr - 4
	if tM == 25542640 {
		goto aS
	}
	m.StepsLeft = d - 1
	Fn1062(m, tM)
	a = m.M
	d = m.StepsLeft
aS:
	Rs = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Rs)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	tN = 0
	m.StepsLeft = d - 1
	Rt = Fn8749(m, b, 25890368, tN, 19)
	a = m.M
	d = m.StepsLeft
	Ru = m.G0
	dq = Ru - 16
	m.G0 = dq
	Rv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if tN < Rv {
		goto z
	}
	Rw = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Rw {
		iL = 30
		goto cA
	}
	D = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Rx = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if D != Rx {
		goto ln
	}
	if D != 0 {
		goto lo
	}
	dr = 1024
lp:
	if 536870911 < uint32(dr) {
		goto lq
	}
	iH = dr << 3
lr:
	if iH == 0 {
		goto ls
	}
	m.StepsLeft = d - 1
	tO = Fn1061(m, iH)
	a = m.M
	d = m.StepsLeft
	if tO == 0 {
		goto lt
	}
	ds = tO
lu:
	dt = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if D <= 0 {
		goto cB
	}
	tP = D << 3
	if tP == 0 {
		goto cB
	}
	base.MemoryCopy(m, ds, dt, tP)
cB:
	tQ = 0
	if base.B2i32(dt == tQ)|base.B2i32(dt == 25542640) == tQ {
		goto lv
	}
	tR = D
lw:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dr
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ds
	iI = tR
	tS = ds
lx:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = iI + 1
	RA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < RA {
		goto z
	}
	RB = *(*int32)(unsafe.Add(a, uint32(b)+8))
	tT = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if tT < 0 {
		goto ly
	}
	iJ = tT >> 5
lz:
	if 65535 < iJ {
		iL = 8
		goto cA
	}
	tU = tS + iI<<3
	RC = *(*int32)(unsafe.Add(a, uint32(c)+16))
	tV = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if tV < 0 {
		goto lA
	}
	tW = tV >> 5
lB:
	*(*int32)(unsafe.Add(a, uint32(tU))) = tW
	*(*uint16)(unsafe.Add(a, uint32(dq)+14)) = uint16(iJ)
	tX = c + 8
	tY = 0
	m.StepsLeft = d - 1
	RD = Fn8749(m, tX, dq+14, tY, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(tU)+4)) = 24
	RE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iK = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if iK < tY {
		goto lC
	}
	aY = iK >> 5
lD:
	if aY != 0 {
		goto lE
	}
lF:
	RH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < RH {
		goto z
	}
	RI = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if RI&1 == 0 {
		goto z
	}
lt:
	iL = 7
cA:
	*(*int32)(unsafe.Add(a, uint32(l0))) = iL
z:
	m.G0 = dq + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	RJ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if RJ&4 == 0 {
		goto aT
	}
	RK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t2 = RK - 4
	RL = *(*int32)(unsafe.Add(a, uint32(t2)))
	t3 = RL - 1
	*(*int32)(unsafe.Add(a, uint32(t2))) = t3
	if t3 != 0 {
		goto aT
	}
	RM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	t4 = RM - 4
	if t4 == 25542640 {
		goto aT
	}
	m.StepsLeft = d - 1
	Fn1062(m, t4)
	a = m.M
	d = m.StepsLeft
aT:
	RN = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(RN)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	t5 = 0
	m.StepsLeft = d - 1
	RO = Fn8749(m, b, 25889196, t5, 9)
	a = m.M
	d = m.StepsLeft
	RP = m.G0
	du = RP - 16
	m.G0 = du
	RQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if t5 < RQ {
		goto A
	}
	RR = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < RR {
		iQ = 30
		goto cC
	}
	E = *(*int32)(unsafe.Add(a, uint32(c)+80))
	RS = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if E != RS {
		goto lG
	}
	if E != 0 {
		goto lH
	}
	dv = 1024
lI:
	if 536870911 < uint32(dv) {
		goto lJ
	}
	iM = dv << 3
lK:
	if iM == 0 {
		goto lL
	}
	m.StepsLeft = d - 1
	t6 = Fn1061(m, iM)
	a = m.M
	d = m.StepsLeft
	if t6 == 0 {
		goto lM
	}
	dw = t6
lN:
	dx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if E <= 0 {
		goto cD
	}
	t7 = E << 3
	if t7 == 0 {
		goto cD
	}
	base.MemoryCopy(m, dw, dx, t7)
cD:
	t8 = 0
	if base.B2i32(dx == t8)|base.B2i32(dx == 25542640) == t8 {
		goto lO
	}
	t9 = E
lP:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dv
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dw
	iN = t9
	ua = dw
lQ:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = iN + 1
	RV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < RV {
		goto A
	}
	RW = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ub = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ub < 0 {
		goto lR
	}
	iO = ub >> 5
lS:
	if 65535 < iO {
		iQ = 8
		goto cC
	}
	uc = ua + iN<<3
	RX = *(*int32)(unsafe.Add(a, uint32(c)+16))
	ud = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if ud < 0 {
		goto lT
	}
	ue = ud >> 5
lU:
	*(*int32)(unsafe.Add(a, uint32(uc))) = ue
	*(*uint16)(unsafe.Add(a, uint32(du)+14)) = uint16(iO)
	uf = c + 8
	ug = 0
	m.StepsLeft = d - 1
	RY = Fn8749(m, uf, du+14, ug, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(uc)+4)) = 25
	RZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iP = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if iP < ug {
		goto lV
	}
	aZ = iP >> 5
lW:
	if aZ != 0 {
		goto lX
	}
lY:
	R2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < R2 {
		goto A
	}
	R3 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if R3&1 == 0 {
		goto A
	}
lM:
	iQ = 7
cC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = iQ
A:
	m.G0 = du + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	R4 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if R4&4 == 0 {
		goto aU
	}
	R5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	uk = R5 - 4
	R6 = *(*int32)(unsafe.Add(a, uint32(uk)))
	ul = R6 - 1
	*(*int32)(unsafe.Add(a, uint32(uk))) = ul
	if ul != 0 {
		goto aU
	}
	R7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	um = R7 - 4
	if um == 25542640 {
		goto aU
	}
	m.StepsLeft = d - 1
	Fn1062(m, um)
	a = m.M
	d = m.StepsLeft
aU:
	R8 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(R8)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	un = 0
	m.StepsLeft = d - 1
	R9 = Fn8749(m, b, 25889216, un, 10)
	a = m.M
	d = m.StepsLeft
	Sa = m.G0
	dy = Sa - 16
	m.G0 = dy
	Sb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if un < Sb {
		goto B
	}
	Sc = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Sc {
		iV = 30
		goto cE
	}
	F = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Sd = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if F != Sd {
		goto lZ
	}
	if F != 0 {
		goto l0
	}
	dz = 1024
l1:
	if 536870911 < uint32(dz) {
		goto l2
	}
	iR = dz << 3
l3:
	if iR == 0 {
		goto l4
	}
	m.StepsLeft = d - 1
	uo = Fn1061(m, iR)
	a = m.M
	d = m.StepsLeft
	if uo == 0 {
		goto l5
	}
	dA = uo
l6:
	dB = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if F <= 0 {
		goto cF
	}
	up = F << 3
	if up == 0 {
		goto cF
	}
	base.MemoryCopy(m, dA, dB, up)
cF:
	uq = 0
	if base.B2i32(dB == uq)|base.B2i32(dB == 25542640) == uq {
		goto l7
	}
	ur = F
l8:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dz
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dA
	iS = ur
	us = dA
l9:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = iS + 1
	Sg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Sg {
		goto B
	}
	Sh = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ut = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ut < 0 {
		goto ma
	}
	iT = ut >> 5
mb:
	if 65535 < iT {
		iV = 8
		goto cE
	}
	uu = us + iS<<3
	Si = *(*int32)(unsafe.Add(a, uint32(c)+16))
	uv = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if uv < 0 {
		goto mc
	}
	uw = uv >> 5
md:
	*(*int32)(unsafe.Add(a, uint32(uu))) = uw
	*(*uint16)(unsafe.Add(a, uint32(dy)+14)) = uint16(iT)
	ux = c + 8
	uy = 0
	m.StepsLeft = d - 1
	Sj = Fn8749(m, ux, dy+14, uy, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(uu)+4)) = 26
	Sk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iU = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if iU < uy {
		goto me
	}
	a0 = iU >> 5
mf:
	if a0 != 0 {
		goto mg
	}
mh:
	Sn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Sn {
		goto B
	}
	So = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if So&1 == 0 {
		goto B
	}
l5:
	iV = 7
cE:
	*(*int32)(unsafe.Add(a, uint32(l0))) = iV
B:
	m.G0 = dy + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Sp = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Sp&4 == 0 {
		goto aV
	}
	Sq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	uC = Sq - 4
	Sr = *(*int32)(unsafe.Add(a, uint32(uC)))
	uD = Sr - 1
	*(*int32)(unsafe.Add(a, uint32(uC))) = uD
	if uD != 0 {
		goto aV
	}
	Ss = *(*int32)(unsafe.Add(a, uint32(b)+16))
	uE = Ss - 4
	if uE == 25542640 {
		goto aV
	}
	m.StepsLeft = d - 1
	Fn1062(m, uE)
	a = m.M
	d = m.StepsLeft
aV:
	St = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(St)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	uF = 0
	m.StepsLeft = d - 1
	Su = Fn8749(m, b, 25889238, uF, 10)
	a = m.M
	d = m.StepsLeft
	Sv = m.G0
	dC = Sv - 16
	m.G0 = dC
	Sw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uF < Sw {
		goto C
	}
	Sx = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Sx {
		i0 = 30
		goto cG
	}
	G = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Sy = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if G != Sy {
		goto mi
	}
	if G != 0 {
		goto mj
	}
	dD = 1024
mk:
	if 536870911 < uint32(dD) {
		goto ml
	}
	iW = dD << 3
mm:
	if iW == 0 {
		goto mn
	}
	m.StepsLeft = d - 1
	uG = Fn1061(m, iW)
	a = m.M
	d = m.StepsLeft
	if uG == 0 {
		goto mo
	}
	dE = uG
mp:
	dF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if G <= 0 {
		goto cH
	}
	uH = G << 3
	if uH == 0 {
		goto cH
	}
	base.MemoryCopy(m, dE, dF, uH)
cH:
	uI = 0
	if base.B2i32(dF == uI)|base.B2i32(dF == 25542640) == uI {
		goto mq
	}
	uJ = G
mr:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dD
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dE
	iX = uJ
	uK = dE
ms:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = iX + 1
	SB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < SB {
		goto C
	}
	SC = *(*int32)(unsafe.Add(a, uint32(b)+8))
	uL = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if uL < 0 {
		goto mt
	}
	iY = uL >> 5
mu:
	if 65535 < iY {
		i0 = 8
		goto cG
	}
	uM = uK + iX<<3
	SD = *(*int32)(unsafe.Add(a, uint32(c)+16))
	uN = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if uN < 0 {
		goto mv
	}
	uO = uN >> 5
mw:
	*(*int32)(unsafe.Add(a, uint32(uM))) = uO
	*(*uint16)(unsafe.Add(a, uint32(dC)+14)) = uint16(iY)
	uP = c + 8
	uQ = 0
	m.StepsLeft = d - 1
	SE = Fn8749(m, uP, dC+14, uQ, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(uM)+4)) = 27
	SF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	iZ = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if iZ < uQ {
		goto mx
	}
	a1 = iZ >> 5
my:
	if a1 != 0 {
		goto mz
	}
mA:
	SI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < SI {
		goto C
	}
	SJ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if SJ&1 == 0 {
		goto C
	}
mo:
	i0 = 7
cG:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i0
C:
	m.G0 = dC + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	SK = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if SK&4 == 0 {
		goto aW
	}
	SL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	uU = SL - 4
	SM = *(*int32)(unsafe.Add(a, uint32(uU)))
	uV = SM - 1
	*(*int32)(unsafe.Add(a, uint32(uU))) = uV
	if uV != 0 {
		goto aW
	}
	SN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	uW = SN - 4
	if uW == 25542640 {
		goto aW
	}
	m.StepsLeft = d - 1
	Fn1062(m, uW)
	a = m.M
	d = m.StepsLeft
aW:
	SO = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(SO)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	uX = 0
	uY = 16
	m.StepsLeft = d - 1
	SP = Fn8749(m, b, 25889260, uX, uY)
	a = m.M
	d = m.StepsLeft
	SQ = m.G0
	dG = SQ - uY
	m.G0 = dG
	SR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if uX < SR {
		goto D
	}
	SS = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < SS {
		i5 = 30
		goto cI
	}
	H = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ST = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if H != ST {
		goto mB
	}
	if H != 0 {
		goto mC
	}
	dH = 1024
mD:
	if 536870911 < uint32(dH) {
		goto mE
	}
	i1 = dH << 3
mF:
	if i1 == 0 {
		goto mG
	}
	m.StepsLeft = d - 1
	uZ = Fn1061(m, i1)
	a = m.M
	d = m.StepsLeft
	if uZ == 0 {
		goto mH
	}
	dI = uZ
mI:
	dJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if H <= 0 {
		goto cJ
	}
	u0 = H << 3
	if u0 == 0 {
		goto cJ
	}
	base.MemoryCopy(m, dI, dJ, u0)
cJ:
	u1 = 0
	if base.B2i32(dJ == u1)|base.B2i32(dJ == 25542640) == u1 {
		goto mJ
	}
	u2 = H
mK:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dH
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dI
	i2 = u2
	u3 = dI
mL:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i2 + 1
	SW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < SW {
		goto D
	}
	SX = *(*int32)(unsafe.Add(a, uint32(b)+8))
	u4 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if u4 < 0 {
		goto mM
	}
	i3 = u4 >> 5
mN:
	if 65535 < i3 {
		i5 = 8
		goto cI
	}
	u5 = u3 + i2<<3
	SY = *(*int32)(unsafe.Add(a, uint32(c)+16))
	u6 = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if u6 < 0 {
		goto mO
	}
	u7 = u6 >> 5
mP:
	*(*int32)(unsafe.Add(a, uint32(u5))) = u7
	*(*uint16)(unsafe.Add(a, uint32(dG)+14)) = uint16(i3)
	u8 = c + 8
	u9 = 0
	m.StepsLeft = d - 1
	SZ = Fn8749(m, u8, dG+14, u9, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(u5)+4)) = 28
	S0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i4 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if i4 < u9 {
		goto mQ
	}
	a2 = i4 >> 5
mR:
	if a2 != 0 {
		goto mS
	}
mT:
	S3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < S3 {
		goto D
	}
	S4 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if S4&1 == 0 {
		goto D
	}
mH:
	i5 = 7
cI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = i5
D:
	m.G0 = dG + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	S5 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if S5&4 == 0 {
		goto aX
	}
	S6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	vd = S6 - 4
	S7 = *(*int32)(unsafe.Add(a, uint32(vd)))
	ve = S7 - 1
	*(*int32)(unsafe.Add(a, uint32(vd))) = ve
	if ve != 0 {
		goto aX
	}
	S8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	vf = S8 - 4
	if vf == 25542640 {
		goto aX
	}
	m.StepsLeft = d - 1
	Fn1062(m, vf)
	a = m.M
	d = m.StepsLeft
aX:
	S9 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(S9)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	vg = 0
	m.StepsLeft = d - 1
	Ta = Fn8749(m, b, 25889294, vg, 15)
	a = m.M
	d = m.StepsLeft
	Tb = m.G0
	dK = Tb - 16
	m.G0 = dK
	Tc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if vg < Tc {
		goto E
	}
	Td = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Td {
		ja = 30
		goto cK
	}
	I = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Te = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if I != Te {
		goto mU
	}
	if I != 0 {
		goto mV
	}
	dL = 1024
mW:
	if 536870911 < uint32(dL) {
		goto mX
	}
	i6 = dL << 3
mY:
	if i6 == 0 {
		goto mZ
	}
	m.StepsLeft = d - 1
	vh = Fn1061(m, i6)
	a = m.M
	d = m.StepsLeft
	if vh == 0 {
		goto m0
	}
	dM = vh
m1:
	dN = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if I <= 0 {
		goto cL
	}
	vi = I << 3
	if vi == 0 {
		goto cL
	}
	base.MemoryCopy(m, dM, dN, vi)
cL:
	vj = 0
	if base.B2i32(dN == vj)|base.B2i32(dN == 25542640) == vj {
		goto m2
	}
	vk = I
m3:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dL
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dM
	i7 = vk
	vl = dM
m4:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = i7 + 1
	Th = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Th {
		goto E
	}
	Ti = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vm = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if vm < 0 {
		goto m5
	}
	i8 = vm >> 5
m6:
	if 65535 < i8 {
		ja = 8
		goto cK
	}
	vn = vl + i7<<3
	Tj = *(*int32)(unsafe.Add(a, uint32(c)+16))
	vo = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if vo < 0 {
		goto m7
	}
	vp = vo >> 5
m8:
	*(*int32)(unsafe.Add(a, uint32(vn))) = vp
	*(*uint16)(unsafe.Add(a, uint32(dK)+14)) = uint16(i8)
	vq = c + 8
	vr = 0
	m.StepsLeft = d - 1
	Tk = Fn8749(m, vq, dK+14, vr, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(vn)+4)) = 29
	Tl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	i9 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if i9 < vr {
		goto m9
	}
	a3 = i9 >> 5
na:
	if a3 != 0 {
		goto nb
	}
nc:
	To = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < To {
		goto E
	}
	Tp = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Tp&1 == 0 {
		goto E
	}
m0:
	ja = 7
cK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ja
E:
	m.G0 = dK + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Tq = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Tq&4 == 0 {
		goto aY
	}
	Tr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	vv = Tr - 4
	Ts = *(*int32)(unsafe.Add(a, uint32(vv)))
	vw = Ts - 1
	*(*int32)(unsafe.Add(a, uint32(vv))) = vw
	if vw != 0 {
		goto aY
	}
	Tt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	vx = Tt - 4
	if vx == 25542640 {
		goto aY
	}
	m.StepsLeft = d - 1
	Fn1062(m, vx)
	a = m.M
	d = m.StepsLeft
aY:
	Tu = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Tu)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	vy = 0
	m.StepsLeft = d - 1
	Tv = Fn8749(m, b, 25890438, vy, 5)
	a = m.M
	d = m.StepsLeft
	Tw = m.G0
	dO = Tw - 16
	m.G0 = dO
	Tx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if vy < Tx {
		goto F
	}
	Ty = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Ty {
		jf = 30
		goto cM
	}
	J = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Tz = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if J != Tz {
		goto nd
	}
	if J != 0 {
		goto ne
	}
	dP = 1024
nf:
	if 536870911 < uint32(dP) {
		goto ng
	}
	jb = dP << 3
nh:
	if jb == 0 {
		goto ni
	}
	m.StepsLeft = d - 1
	vz = Fn1061(m, jb)
	a = m.M
	d = m.StepsLeft
	if vz == 0 {
		goto nj
	}
	dQ = vz
nk:
	dR = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if J <= 0 {
		goto cN
	}
	vA = J << 3
	if vA == 0 {
		goto cN
	}
	base.MemoryCopy(m, dQ, dR, vA)
cN:
	vB = 0
	if base.B2i32(dR == vB)|base.B2i32(dR == 25542640) == vB {
		goto nl
	}
	vC = J
nm:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dP
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dQ
	jc = vC
	vD = dQ
nn:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jc + 1
	TC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < TC {
		goto F
	}
	TD = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vE = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if vE < 0 {
		goto no
	}
	jd = vE >> 5
np:
	if 65535 < jd {
		jf = 8
		goto cM
	}
	vF = vD + jc<<3
	TE = *(*int32)(unsafe.Add(a, uint32(c)+16))
	vG = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if vG < 0 {
		goto nq
	}
	vH = vG >> 5
nr:
	*(*int32)(unsafe.Add(a, uint32(vF))) = vH
	*(*uint16)(unsafe.Add(a, uint32(dO)+14)) = uint16(jd)
	vI = c + 8
	vJ = 0
	m.StepsLeft = d - 1
	TF = Fn8749(m, vI, dO+14, vJ, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(vF)+4)) = 30
	TG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	je = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if je < vJ {
		goto ns
	}
	a4 = je >> 5
nt:
	if a4 != 0 {
		goto nu
	}
nv:
	TJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < TJ {
		goto F
	}
	TK = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if TK&1 == 0 {
		goto F
	}
nj:
	jf = 7
cM:
	*(*int32)(unsafe.Add(a, uint32(l0))) = jf
F:
	m.G0 = dO + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	TL = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if TL&4 == 0 {
		goto aZ
	}
	TM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	vN = TM - 4
	TN = *(*int32)(unsafe.Add(a, uint32(vN)))
	vO = TN - 1
	*(*int32)(unsafe.Add(a, uint32(vN))) = vO
	if vO != 0 {
		goto aZ
	}
	TO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	vP = TO - 4
	if vP == 25542640 {
		goto aZ
	}
	m.StepsLeft = d - 1
	Fn1062(m, vP)
	a = m.M
	d = m.StepsLeft
aZ:
	TP = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(TP)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	vQ = 0
	m.StepsLeft = d - 1
	TQ = Fn8749(m, b, 25889326, vQ, 17)
	a = m.M
	d = m.StepsLeft
	TR = m.G0
	dS = TR - 16
	m.G0 = dS
	TS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if vQ < TS {
		goto G
	}
	TT = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < TT {
		jk = 30
		goto cO
	}
	K = *(*int32)(unsafe.Add(a, uint32(c)+80))
	TU = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if K != TU {
		goto nw
	}
	if K != 0 {
		goto nx
	}
	dT = 1024
ny:
	if 536870911 < uint32(dT) {
		goto nz
	}
	jg = dT << 3
nA:
	if jg == 0 {
		goto nB
	}
	m.StepsLeft = d - 1
	vR = Fn1061(m, jg)
	a = m.M
	d = m.StepsLeft
	if vR == 0 {
		goto nC
	}
	dU = vR
nD:
	dV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if K <= 0 {
		goto cP
	}
	vS = K << 3
	if vS == 0 {
		goto cP
	}
	base.MemoryCopy(m, dU, dV, vS)
cP:
	vT = 0
	if base.B2i32(dV == vT)|base.B2i32(dV == 25542640) == vT {
		goto nE
	}
	vU = K
nF:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dT
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dU
	jh = vU
	vV = dU
nG:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jh + 1
	TX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < TX {
		goto G
	}
	TY = *(*int32)(unsafe.Add(a, uint32(b)+8))
	vW = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if vW < 0 {
		goto nH
	}
	ji = vW >> 5
nI:
	if 65535 < ji {
		jk = 8
		goto cO
	}
	vX = vV + jh<<3
	TZ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	vY = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if vY < 0 {
		goto nJ
	}
	vZ = vY >> 5
nK:
	*(*int32)(unsafe.Add(a, uint32(vX))) = vZ
	*(*uint16)(unsafe.Add(a, uint32(dS)+14)) = uint16(ji)
	v0 = c + 8
	v1 = 0
	m.StepsLeft = d - 1
	T0 = Fn8749(m, v0, dS+14, v1, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(vX)+4)) = 31
	T1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jj = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if jj < v1 {
		goto nL
	}
	a5 = jj >> 5
nM:
	if a5 != 0 {
		goto nN
	}
nO:
	T4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < T4 {
		goto G
	}
	T5 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if T5&1 == 0 {
		goto G
	}
nC:
	jk = 7
cO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = jk
G:
	m.G0 = dS + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	T6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if T6&4 == 0 {
		goto a0
	}
	T7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v5 = T7 - 4
	T8 = *(*int32)(unsafe.Add(a, uint32(v5)))
	v6 = T8 - 1
	*(*int32)(unsafe.Add(a, uint32(v5))) = v6
	if v6 != 0 {
		goto a0
	}
	T9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	v7 = T9 - 4
	if v7 == 25542640 {
		goto a0
	}
	m.StepsLeft = d - 1
	Fn1062(m, v7)
	a = m.M
	d = m.StepsLeft
a0:
	Ua = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Ua)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	v8 = 0
	v9 = 16
	m.StepsLeft = d - 1
	Ub = Fn8749(m, b, 25889362, v8, v9)
	a = m.M
	d = m.StepsLeft
	Uc = m.G0
	dW = Uc - v9
	m.G0 = dW
	Ud = *(*int32)(unsafe.Add(a, uint32(l0)))
	if v8 < Ud {
		goto H
	}
	Ue = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Ue {
		jp = 30
		goto cQ
	}
	L = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Uf = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if L != Uf {
		goto nP
	}
	if L != 0 {
		goto nQ
	}
	dX = 1024
nR:
	if 536870911 < uint32(dX) {
		goto nS
	}
	jl = dX << 3
nT:
	if jl == 0 {
		goto nU
	}
	m.StepsLeft = d - 1
	wa = Fn1061(m, jl)
	a = m.M
	d = m.StepsLeft
	if wa == 0 {
		goto nV
	}
	dY = wa
nW:
	dZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if L <= 0 {
		goto cR
	}
	wb = L << 3
	if wb == 0 {
		goto cR
	}
	base.MemoryCopy(m, dY, dZ, wb)
cR:
	wc = 0
	if base.B2i32(dZ == wc)|base.B2i32(dZ == 25542640) == wc {
		goto nX
	}
	wd = L
nY:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = dX
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = dY
	jm = wd
	we = dY
nZ:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jm + 1
	Ui = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Ui {
		goto H
	}
	Uj = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wf = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if wf < 0 {
		goto n0
	}
	jn = wf >> 5
n1:
	if 65535 < jn {
		jp = 8
		goto cQ
	}
	wg = we + jm<<3
	Uk = *(*int32)(unsafe.Add(a, uint32(c)+16))
	wh = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if wh < 0 {
		goto n2
	}
	wi = wh >> 5
n3:
	*(*int32)(unsafe.Add(a, uint32(wg))) = wi
	*(*uint16)(unsafe.Add(a, uint32(dW)+14)) = uint16(jn)
	wj = c + 8
	wk = 0
	m.StepsLeft = d - 1
	Ul = Fn8749(m, wj, dW+14, wk, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(wg)+4)) = 32
	Um = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jo = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if jo < wk {
		goto n4
	}
	a6 = jo >> 5
n5:
	if a6 != 0 {
		goto n6
	}
n7:
	Up = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Up {
		goto H
	}
	Uq = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Uq&1 == 0 {
		goto H
	}
nV:
	jp = 7
cQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = jp
H:
	m.G0 = dW + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Ur = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Ur&4 == 0 {
		goto a1
	}
	Us = *(*int32)(unsafe.Add(a, uint32(b)+16))
	wo = Us - 4
	Ut = *(*int32)(unsafe.Add(a, uint32(wo)))
	wp = Ut - 1
	*(*int32)(unsafe.Add(a, uint32(wo))) = wp
	if wp != 0 {
		goto a1
	}
	Uu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	wq = Uu - 4
	if wq == 25542640 {
		goto a1
	}
	m.StepsLeft = d - 1
	Fn1062(m, wq)
	a = m.M
	d = m.StepsLeft
a1:
	Uv = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Uv)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	wr = 0
	m.StepsLeft = d - 1
	Uw = Fn8749(m, b, 25889396, wr, 20)
	a = m.M
	d = m.StepsLeft
	Ux = m.G0
	d0 = Ux - 16
	m.G0 = d0
	Uy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if wr < Uy {
		goto I
	}
	Uz = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Uz {
		ju = 30
		goto cS
	}
	N = *(*int32)(unsafe.Add(a, uint32(c)+80))
	UA = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if N != UA {
		goto n8
	}
	if N != 0 {
		goto n9
	}
	d1 = 1024
oa:
	if 536870911 < uint32(d1) {
		goto ob
	}
	jq = d1 << 3
oc:
	if jq == 0 {
		goto od
	}
	m.StepsLeft = d - 1
	ws = Fn1061(m, jq)
	a = m.M
	d = m.StepsLeft
	if ws == 0 {
		goto oe
	}
	d2 = ws
of:
	d3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if N <= 0 {
		goto cT
	}
	wt = N << 3
	if wt == 0 {
		goto cT
	}
	base.MemoryCopy(m, d2, d3, wt)
cT:
	wu = 0
	if base.B2i32(d3 == wu)|base.B2i32(d3 == 25542640) == wu {
		goto og
	}
	wv = N
oh:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = d1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d2
	jr = wv
	ww = d2
oi:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jr + 1
	UD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < UD {
		goto I
	}
	UE = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wx = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if wx < 0 {
		goto oj
	}
	js = wx >> 5
ok:
	if 65535 < js {
		ju = 8
		goto cS
	}
	wy = ww + jr<<3
	UF = *(*int32)(unsafe.Add(a, uint32(c)+16))
	wz = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if wz < 0 {
		goto ol
	}
	wA = wz >> 5
om:
	*(*int32)(unsafe.Add(a, uint32(wy))) = wA
	*(*uint16)(unsafe.Add(a, uint32(d0)+14)) = uint16(js)
	wB = c + 8
	wC = 0
	m.StepsLeft = d - 1
	UG = Fn8749(m, wB, d0+14, wC, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(wy)+4)) = 33
	UH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jt = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if jt < wC {
		goto on
	}
	a7 = jt >> 5
oo:
	if a7 != 0 {
		goto op
	}
oq:
	UK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < UK {
		goto I
	}
	UL = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if UL&1 == 0 {
		goto I
	}
oe:
	ju = 7
cS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ju
I:
	m.G0 = d0 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	UM = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if UM&4 == 0 {
		goto a2
	}
	UN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	wG = UN - 4
	UO = *(*int32)(unsafe.Add(a, uint32(wG)))
	wH = UO - 1
	*(*int32)(unsafe.Add(a, uint32(wG))) = wH
	if wH != 0 {
		goto a2
	}
	UP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	wI = UP - 4
	if wI == 25542640 {
		goto a2
	}
	m.StepsLeft = d - 1
	Fn1062(m, wI)
	a = m.M
	d = m.StepsLeft
a2:
	UQ = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(UQ)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	wJ = 0
	m.StepsLeft = d - 1
	UR = Fn8749(m, b, 25889438, wJ, 19)
	a = m.M
	d = m.StepsLeft
	US = m.G0
	d4 = US - 16
	m.G0 = d4
	UT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if wJ < UT {
		goto J
	}
	UU = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < UU {
		jz = 30
		goto cU
	}
	O = *(*int32)(unsafe.Add(a, uint32(c)+80))
	UV = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if O != UV {
		goto or
	}
	if O != 0 {
		goto os
	}
	d5 = 1024
ot:
	if 536870911 < uint32(d5) {
		goto ou
	}
	jv = d5 << 3
ov:
	if jv == 0 {
		goto ow
	}
	m.StepsLeft = d - 1
	wK = Fn1061(m, jv)
	a = m.M
	d = m.StepsLeft
	if wK == 0 {
		goto ox
	}
	d6 = wK
oy:
	d7 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if O <= 0 {
		goto cV
	}
	wL = O << 3
	if wL == 0 {
		goto cV
	}
	base.MemoryCopy(m, d6, d7, wL)
cV:
	wM = 0
	if base.B2i32(d7 == wM)|base.B2i32(d7 == 25542640) == wM {
		goto oz
	}
	wN = O
oA:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = d5
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = d6
	jw = wN
	wO = d6
oB:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jw + 1
	UY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < UY {
		goto J
	}
	UZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	wP = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if wP < 0 {
		goto oC
	}
	jx = wP >> 5
oD:
	if 65535 < jx {
		jz = 8
		goto cU
	}
	wQ = wO + jw<<3
	U0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	wR = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if wR < 0 {
		goto oE
	}
	wS = wR >> 5
oF:
	*(*int32)(unsafe.Add(a, uint32(wQ))) = wS
	*(*uint16)(unsafe.Add(a, uint32(d4)+14)) = uint16(jx)
	wT = c + 8
	wU = 0
	m.StepsLeft = d - 1
	U1 = Fn8749(m, wT, d4+14, wU, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(wQ)+4)) = 34
	U2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jy = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if jy < wU {
		goto oG
	}
	a8 = jy >> 5
oH:
	if a8 != 0 {
		goto oI
	}
oJ:
	U5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < U5 {
		goto J
	}
	U6 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if U6&1 == 0 {
		goto J
	}
ox:
	jz = 7
cU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = jz
J:
	m.G0 = d4 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	U7 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if U7&4 == 0 {
		goto a3
	}
	U8 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	wY = U8 - 4
	U9 = *(*int32)(unsafe.Add(a, uint32(wY)))
	wZ = U9 - 1
	*(*int32)(unsafe.Add(a, uint32(wY))) = wZ
	if wZ != 0 {
		goto a3
	}
	Va = *(*int32)(unsafe.Add(a, uint32(b)+16))
	w0 = Va - 4
	if w0 == 25542640 {
		goto a3
	}
	m.StepsLeft = d - 1
	Fn1062(m, w0)
	a = m.M
	d = m.StepsLeft
a3:
	Vb = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Vb)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	w1 = 0
	m.StepsLeft = d - 1
	Vc = Fn8749(m, b, 25889478, w1, 17)
	a = m.M
	d = m.StepsLeft
	Vd = m.G0
	d8 = Vd - 16
	m.G0 = d8
	Ve = *(*int32)(unsafe.Add(a, uint32(l0)))
	if w1 < Ve {
		goto K
	}
	Vf = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Vf {
		jE = 30
		goto cW
	}
	P = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Vg = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if P != Vg {
		goto oK
	}
	if P != 0 {
		goto oL
	}
	d9 = 1024
oM:
	if 536870911 < uint32(d9) {
		goto oN
	}
	jA = d9 << 3
oO:
	if jA == 0 {
		goto oP
	}
	m.StepsLeft = d - 1
	w2 = Fn1061(m, jA)
	a = m.M
	d = m.StepsLeft
	if w2 == 0 {
		goto oQ
	}
	ea = w2
oR:
	eb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if P <= 0 {
		goto cX
	}
	w3 = P << 3
	if w3 == 0 {
		goto cX
	}
	base.MemoryCopy(m, ea, eb, w3)
cX:
	w4 = 0
	if base.B2i32(eb == w4)|base.B2i32(eb == 25542640) == w4 {
		goto oS
	}
	w5 = P
oT:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = d9
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ea
	jB = w5
	w6 = ea
oU:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jB + 1
	Vj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Vj {
		goto K
	}
	Vk = *(*int32)(unsafe.Add(a, uint32(b)+8))
	w7 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if w7 < 0 {
		goto oV
	}
	jC = w7 >> 5
oW:
	if 65535 < jC {
		jE = 8
		goto cW
	}
	w8 = w6 + jB<<3
	Vl = *(*int32)(unsafe.Add(a, uint32(c)+16))
	w9 = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if w9 < 0 {
		goto oX
	}
	xa = w9 >> 5
oY:
	*(*int32)(unsafe.Add(a, uint32(w8))) = xa
	*(*uint16)(unsafe.Add(a, uint32(d8)+14)) = uint16(jC)
	xb = c + 8
	xc = 0
	m.StepsLeft = d - 1
	Vm = Fn8749(m, xb, d8+14, xc, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(w8)+4)) = 35
	Vn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jD = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if jD < xc {
		goto oZ
	}
	a9 = jD >> 5
o0:
	if a9 != 0 {
		goto o1
	}
o2:
	Vq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Vq {
		goto K
	}
	Vr = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Vr&1 == 0 {
		goto K
	}
oQ:
	jE = 7
cW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = jE
K:
	m.G0 = d8 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Vs = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Vs&4 == 0 {
		goto a4
	}
	Vt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	xg = Vt - 4
	Vu = *(*int32)(unsafe.Add(a, uint32(xg)))
	xh = Vu - 1
	*(*int32)(unsafe.Add(a, uint32(xg))) = xh
	if xh != 0 {
		goto a4
	}
	Vv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	xi = Vv - 4
	if xi == 25542640 {
		goto a4
	}
	m.StepsLeft = d - 1
	Fn1062(m, xi)
	a = m.M
	d = m.StepsLeft
a4:
	Vw = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Vw)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	xj = 0
	m.StepsLeft = d - 1
	Vx = Fn8749(m, b, 25889514, xj, 18)
	a = m.M
	d = m.StepsLeft
	Vy = m.G0
	ec = Vy - 16
	m.G0 = ec
	Vz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if xj < Vz {
		goto L
	}
	VA = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < VA {
		jJ = 30
		goto cY
	}
	Q = *(*int32)(unsafe.Add(a, uint32(c)+80))
	VB = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if Q != VB {
		goto o3
	}
	if Q != 0 {
		goto o4
	}
	ed = 1024
o5:
	if 536870911 < uint32(ed) {
		goto o6
	}
	jF = ed << 3
o7:
	if jF == 0 {
		goto o8
	}
	m.StepsLeft = d - 1
	xk = Fn1061(m, jF)
	a = m.M
	d = m.StepsLeft
	if xk == 0 {
		goto o9
	}
	ee = xk
pa:
	ef = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Q <= 0 {
		goto cZ
	}
	xl = Q << 3
	if xl == 0 {
		goto cZ
	}
	base.MemoryCopy(m, ee, ef, xl)
cZ:
	xm = 0
	if base.B2i32(ef == xm)|base.B2i32(ef == 25542640) == xm {
		goto pb
	}
	xn = Q
pc:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ed
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ee
	jG = xn
	xo = ee
pd:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jG + 1
	VE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < VE {
		goto L
	}
	VF = *(*int32)(unsafe.Add(a, uint32(b)+8))
	xp = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if xp < 0 {
		goto pe
	}
	jH = xp >> 5
pf:
	if 65535 < jH {
		jJ = 8
		goto cY
	}
	xq = xo + jG<<3
	VG = *(*int32)(unsafe.Add(a, uint32(c)+16))
	xr = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if xr < 0 {
		goto pg
	}
	xs = xr >> 5
ph:
	*(*int32)(unsafe.Add(a, uint32(xq))) = xs
	*(*uint16)(unsafe.Add(a, uint32(ec)+14)) = uint16(jH)
	xt = c + 8
	xu = 0
	m.StepsLeft = d - 1
	VH = Fn8749(m, xt, ec+14, xu, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(xq)+4)) = 36
	VI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jI = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if jI < xu {
		goto pi
	}
	ba = jI >> 5
pj:
	if ba != 0 {
		goto pk
	}
pl:
	VL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < VL {
		goto L
	}
	VM = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if VM&1 == 0 {
		goto L
	}
o9:
	jJ = 7
cY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = jJ
L:
	m.G0 = ec + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	VN = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if VN&4 == 0 {
		goto a5
	}
	VO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	xy = VO - 4
	VP = *(*int32)(unsafe.Add(a, uint32(xy)))
	xz = VP - 1
	*(*int32)(unsafe.Add(a, uint32(xy))) = xz
	if xz != 0 {
		goto a5
	}
	VQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	xA = VQ - 4
	if xA == 25542640 {
		goto a5
	}
	m.StepsLeft = d - 1
	Fn1062(m, xA)
	a = m.M
	d = m.StepsLeft
a5:
	VR = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(VR)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	xB = 0
	m.StepsLeft = d - 1
	VS = Fn8749(m, b, 25889552, xB, 17)
	a = m.M
	d = m.StepsLeft
	VT = m.G0
	eg = VT - 16
	m.G0 = eg
	VU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if xB < VU {
		goto M
	}
	VV = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < VV {
		jO = 30
		goto c0
	}
	R = *(*int32)(unsafe.Add(a, uint32(c)+80))
	VW = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if R != VW {
		goto pm
	}
	if R != 0 {
		goto pn
	}
	eh = 1024
po:
	if 536870911 < uint32(eh) {
		goto pp
	}
	jK = eh << 3
pq:
	if jK == 0 {
		goto pr
	}
	m.StepsLeft = d - 1
	xC = Fn1061(m, jK)
	a = m.M
	d = m.StepsLeft
	if xC == 0 {
		goto ps
	}
	ei = xC
pt:
	ej = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if R <= 0 {
		goto c1
	}
	xD = R << 3
	if xD == 0 {
		goto c1
	}
	base.MemoryCopy(m, ei, ej, xD)
c1:
	xE = 0
	if base.B2i32(ej == xE)|base.B2i32(ej == 25542640) == xE {
		goto pu
	}
	xF = R
pv:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eh
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ei
	jL = xF
	xG = ei
pw:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jL + 1
	VZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < VZ {
		goto M
	}
	V0 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	xH = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if xH < 0 {
		goto px
	}
	jM = xH >> 5
py:
	if 65535 < jM {
		jO = 8
		goto c0
	}
	xI = xG + jL<<3
	V1 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	xJ = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if xJ < 0 {
		goto pz
	}
	xK = xJ >> 5
pA:
	*(*int32)(unsafe.Add(a, uint32(xI))) = xK
	*(*uint16)(unsafe.Add(a, uint32(eg)+14)) = uint16(jM)
	xL = c + 8
	xM = 0
	m.StepsLeft = d - 1
	V2 = Fn8749(m, xL, eg+14, xM, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(xI)+4)) = 37
	V3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jN = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if jN < xM {
		goto pB
	}
	bb = jN >> 5
pC:
	if bb != 0 {
		goto pD
	}
pE:
	V6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < V6 {
		goto M
	}
	V7 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if V7&1 == 0 {
		goto M
	}
ps:
	jO = 7
c0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = jO
M:
	m.G0 = eg + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	V8 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if V8&4 == 0 {
		goto a6
	}
	V9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	xQ = V9 - 4
	Wa = *(*int32)(unsafe.Add(a, uint32(xQ)))
	xR = Wa - 1
	*(*int32)(unsafe.Add(a, uint32(xQ))) = xR
	if xR != 0 {
		goto a6
	}
	Wb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	xS = Wb - 4
	if xS == 25542640 {
		goto a6
	}
	m.StepsLeft = d - 1
	Fn1062(m, xS)
	a = m.M
	d = m.StepsLeft
a6:
	Wc = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Wc)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	xT = 0
	m.StepsLeft = d - 1
	Wd = Fn8749(m, b, 25889588, xT, 9)
	a = m.M
	d = m.StepsLeft
	We = m.G0
	ek = We - 16
	m.G0 = ek
	Wf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if xT < Wf {
		goto N
	}
	Wg = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Wg {
		jT = 30
		goto c2
	}
	S = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Wh = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if S != Wh {
		goto pF
	}
	if S != 0 {
		goto pG
	}
	el = 1024
pH:
	if 536870911 < uint32(el) {
		goto pI
	}
	jP = el << 3
pJ:
	if jP == 0 {
		goto pK
	}
	m.StepsLeft = d - 1
	xU = Fn1061(m, jP)
	a = m.M
	d = m.StepsLeft
	if xU == 0 {
		goto pL
	}
	em = xU
pM:
	en = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if S <= 0 {
		goto c3
	}
	xV = S << 3
	if xV == 0 {
		goto c3
	}
	base.MemoryCopy(m, em, en, xV)
c3:
	xW = 0
	if base.B2i32(en == xW)|base.B2i32(en == 25542640) == xW {
		goto pN
	}
	xX = S
pO:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = el
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = em
	jQ = xX
	xY = em
pP:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jQ + 1
	Wk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Wk {
		goto N
	}
	Wl = *(*int32)(unsafe.Add(a, uint32(b)+8))
	xZ = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if xZ < 0 {
		goto pQ
	}
	jR = xZ >> 5
pR:
	if 65535 < jR {
		jT = 8
		goto c2
	}
	x0 = xY + jQ<<3
	Wm = *(*int32)(unsafe.Add(a, uint32(c)+16))
	x1 = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if x1 < 0 {
		goto pS
	}
	x2 = x1 >> 5
pT:
	*(*int32)(unsafe.Add(a, uint32(x0))) = x2
	*(*uint16)(unsafe.Add(a, uint32(ek)+14)) = uint16(jR)
	x3 = c + 8
	x4 = 0
	m.StepsLeft = d - 1
	Wn = Fn8749(m, x3, ek+14, x4, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(x0)+4)) = 38
	Wo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jS = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if jS < x4 {
		goto pU
	}
	bc = jS >> 5
pV:
	if bc != 0 {
		goto pW
	}
pX:
	Wr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Wr {
		goto N
	}
	Ws = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Ws&1 == 0 {
		goto N
	}
pL:
	jT = 7
c2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = jT
N:
	m.G0 = ek + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Wt = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Wt&4 == 0 {
		goto a7
	}
	Wu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	x8 = Wu - 4
	Wv = *(*int32)(unsafe.Add(a, uint32(x8)))
	x9 = Wv - 1
	*(*int32)(unsafe.Add(a, uint32(x8))) = x9
	if x9 != 0 {
		goto a7
	}
	Ww = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ya = Ww - 4
	if ya == 25542640 {
		goto a7
	}
	m.StepsLeft = d - 1
	Fn1062(m, ya)
	a = m.M
	d = m.StepsLeft
a7:
	Wx = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Wx)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	yb = 0
	m.StepsLeft = d - 1
	Wy = Fn8749(m, b, 25889608, yb, 11)
	a = m.M
	d = m.StepsLeft
	Wz = m.G0
	eo = Wz - 16
	m.G0 = eo
	WA = *(*int32)(unsafe.Add(a, uint32(l0)))
	if yb < WA {
		goto O
	}
	WB = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < WB {
		jY = 30
		goto c4
	}
	T = *(*int32)(unsafe.Add(a, uint32(c)+80))
	WC = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if T != WC {
		goto pY
	}
	if T != 0 {
		goto pZ
	}
	ep = 1024
p0:
	if 536870911 < uint32(ep) {
		goto p1
	}
	jU = ep << 3
p2:
	if jU == 0 {
		goto p3
	}
	m.StepsLeft = d - 1
	yc = Fn1061(m, jU)
	a = m.M
	d = m.StepsLeft
	if yc == 0 {
		goto p4
	}
	eq = yc
p5:
	er = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if T <= 0 {
		goto c5
	}
	yd = T << 3
	if yd == 0 {
		goto c5
	}
	base.MemoryCopy(m, eq, er, yd)
c5:
	ye = 0
	if base.B2i32(er == ye)|base.B2i32(er == 25542640) == ye {
		goto p6
	}
	yf = T
p7:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ep
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eq
	jV = yf
	yg = eq
p8:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = jV + 1
	WF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < WF {
		goto O
	}
	WG = *(*int32)(unsafe.Add(a, uint32(b)+8))
	yh = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if yh < 0 {
		goto p9
	}
	jW = yh >> 5
qa:
	if 65535 < jW {
		jY = 8
		goto c4
	}
	yi = yg + jV<<3
	WH = *(*int32)(unsafe.Add(a, uint32(c)+16))
	yj = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if yj < 0 {
		goto qb
	}
	yk = yj >> 5
qc:
	*(*int32)(unsafe.Add(a, uint32(yi))) = yk
	*(*uint16)(unsafe.Add(a, uint32(eo)+14)) = uint16(jW)
	yl = c + 8
	ym = 0
	m.StepsLeft = d - 1
	WI = Fn8749(m, yl, eo+14, ym, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(yi)+4)) = 39
	WJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	jX = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if jX < ym {
		goto qd
	}
	bd = jX >> 5
qe:
	if bd != 0 {
		goto qf
	}
qg:
	WM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < WM {
		goto O
	}
	WN = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if WN&1 == 0 {
		goto O
	}
p4:
	jY = 7
c4:
	*(*int32)(unsafe.Add(a, uint32(l0))) = jY
O:
	m.G0 = eo + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	WO = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if WO&4 == 0 {
		goto a8
	}
	WP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	yq = WP - 4
	WQ = *(*int32)(unsafe.Add(a, uint32(yq)))
	yr = WQ - 1
	*(*int32)(unsafe.Add(a, uint32(yq))) = yr
	if yr != 0 {
		goto a8
	}
	WR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ys = WR - 4
	if ys == 25542640 {
		goto a8
	}
	m.StepsLeft = d - 1
	Fn1062(m, ys)
	a = m.M
	d = m.StepsLeft
a8:
	WS = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(WS)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	yt = 0
	m.StepsLeft = d - 1
	WT = Fn8749(m, b, 25889632, yt, 10)
	a = m.M
	d = m.StepsLeft
	WU = m.G0
	es = WU - 16
	m.G0 = es
	WV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if yt < WV {
		goto P
	}
	WW = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < WW {
		j3 = 30
		goto c6
	}
	U = *(*int32)(unsafe.Add(a, uint32(c)+80))
	WX = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if U != WX {
		goto qh
	}
	if U != 0 {
		goto qi
	}
	et = 1024
qj:
	if 536870911 < uint32(et) {
		goto qk
	}
	jZ = et << 3
ql:
	if jZ == 0 {
		goto qm
	}
	m.StepsLeft = d - 1
	yu = Fn1061(m, jZ)
	a = m.M
	d = m.StepsLeft
	if yu == 0 {
		goto qn
	}
	eu = yu
qo:
	ev = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if U <= 0 {
		goto c7
	}
	yv = U << 3
	if yv == 0 {
		goto c7
	}
	base.MemoryCopy(m, eu, ev, yv)
c7:
	yw = 0
	if base.B2i32(ev == yw)|base.B2i32(ev == 25542640) == yw {
		goto qp
	}
	yx = U
qq:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = et
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eu
	j0 = yx
	yy = eu
qr:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = j0 + 1
	W0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < W0 {
		goto P
	}
	W1 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	yz = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if yz < 0 {
		goto qs
	}
	j1 = yz >> 5
qt:
	if 65535 < j1 {
		j3 = 8
		goto c6
	}
	yA = yy + j0<<3
	W2 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	yB = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if yB < 0 {
		goto qu
	}
	yC = yB >> 5
qv:
	*(*int32)(unsafe.Add(a, uint32(yA))) = yC
	*(*uint16)(unsafe.Add(a, uint32(es)+14)) = uint16(j1)
	yD = c + 8
	yE = 0
	m.StepsLeft = d - 1
	W3 = Fn8749(m, yD, es+14, yE, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(yA)+4)) = 40
	W4 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j2 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if j2 < yE {
		goto qw
	}
	be = j2 >> 5
qx:
	if be != 0 {
		goto qy
	}
qz:
	W7 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < W7 {
		goto P
	}
	W8 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if W8&1 == 0 {
		goto P
	}
qn:
	j3 = 7
c6:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j3
P:
	m.G0 = es + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	W9 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if W9&4 == 0 {
		goto a9
	}
	Xa = *(*int32)(unsafe.Add(a, uint32(b)+16))
	yI = Xa - 4
	Xb = *(*int32)(unsafe.Add(a, uint32(yI)))
	yJ = Xb - 1
	*(*int32)(unsafe.Add(a, uint32(yI))) = yJ
	if yJ != 0 {
		goto a9
	}
	Xc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	yK = Xc - 4
	if yK == 25542640 {
		goto a9
	}
	m.StepsLeft = d - 1
	Fn1062(m, yK)
	a = m.M
	d = m.StepsLeft
a9:
	Xd = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Xd)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	yL = 0
	m.StepsLeft = d - 1
	Xe = Fn8749(m, b, 25889654, yL, 15)
	a = m.M
	d = m.StepsLeft
	Xf = m.G0
	ew = Xf - 16
	m.G0 = ew
	Xg = *(*int32)(unsafe.Add(a, uint32(l0)))
	if yL < Xg {
		goto Q
	}
	Xh = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Xh {
		j8 = 30
		goto c8
	}
	V = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Xi = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if V != Xi {
		goto qA
	}
	if V != 0 {
		goto qB
	}
	ex = 1024
qC:
	if 536870911 < uint32(ex) {
		goto qD
	}
	j4 = ex << 3
qE:
	if j4 == 0 {
		goto qF
	}
	m.StepsLeft = d - 1
	yM = Fn1061(m, j4)
	a = m.M
	d = m.StepsLeft
	if yM == 0 {
		goto qG
	}
	ey = yM
qH:
	ez = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if V <= 0 {
		goto c9
	}
	yN = V << 3
	if yN == 0 {
		goto c9
	}
	base.MemoryCopy(m, ey, ez, yN)
c9:
	yO = 0
	if base.B2i32(ez == yO)|base.B2i32(ez == 25542640) == yO {
		goto qI
	}
	yP = V
qJ:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ex
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ey
	j5 = yP
	yQ = ey
qK:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = j5 + 1
	Xl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Xl {
		goto Q
	}
	Xm = *(*int32)(unsafe.Add(a, uint32(b)+8))
	yR = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if yR < 0 {
		goto qL
	}
	j6 = yR >> 5
qM:
	if 65535 < j6 {
		j8 = 8
		goto c8
	}
	yS = yQ + j5<<3
	Xn = *(*int32)(unsafe.Add(a, uint32(c)+16))
	yT = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if yT < 0 {
		goto qN
	}
	yU = yT >> 5
qO:
	*(*int32)(unsafe.Add(a, uint32(yS))) = yU
	*(*uint16)(unsafe.Add(a, uint32(ew)+14)) = uint16(j6)
	yV = c + 8
	yW = 0
	m.StepsLeft = d - 1
	Xo = Fn8749(m, yV, ew+14, yW, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(yS)+4)) = 41
	Xp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	j7 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if j7 < yW {
		goto qP
	}
	bf = j7 >> 5
qQ:
	if bf != 0 {
		goto qR
	}
qS:
	Xs = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Xs {
		goto Q
	}
	Xt = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Xt&1 == 0 {
		goto Q
	}
qG:
	j8 = 7
c8:
	*(*int32)(unsafe.Add(a, uint32(l0))) = j8
Q:
	m.G0 = ew + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Xu = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Xu&4 == 0 {
		goto ba
	}
	Xv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y0 = Xv - 4
	Xw = *(*int32)(unsafe.Add(a, uint32(y0)))
	y1 = Xw - 1
	*(*int32)(unsafe.Add(a, uint32(y0))) = y1
	if y1 != 0 {
		goto ba
	}
	Xx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	y2 = Xx - 4
	if y2 == 25542640 {
		goto ba
	}
	m.StepsLeft = d - 1
	Fn1062(m, y2)
	a = m.M
	d = m.StepsLeft
ba:
	Xy = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Xy)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	y3 = 0
	m.StepsLeft = d - 1
	Xz = Fn8749(m, b, 25889686, y3, 22)
	a = m.M
	d = m.StepsLeft
	XA = m.G0
	eA = XA - 16
	m.G0 = eA
	XB = *(*int32)(unsafe.Add(a, uint32(l0)))
	if y3 < XB {
		goto R
	}
	XC = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < XC {
		kd = 30
		goto da
	}
	W = *(*int32)(unsafe.Add(a, uint32(c)+80))
	XD = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if W != XD {
		goto qT
	}
	if W != 0 {
		goto qU
	}
	eB = 1024
qV:
	if 536870911 < uint32(eB) {
		goto qW
	}
	j9 = eB << 3
qX:
	if j9 == 0 {
		goto qY
	}
	m.StepsLeft = d - 1
	y4 = Fn1061(m, j9)
	a = m.M
	d = m.StepsLeft
	if y4 == 0 {
		goto qZ
	}
	eC = y4
q0:
	eD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if W <= 0 {
		goto db
	}
	y5 = W << 3
	if y5 == 0 {
		goto db
	}
	base.MemoryCopy(m, eC, eD, y5)
db:
	y6 = 0
	if base.B2i32(eD == y6)|base.B2i32(eD == 25542640) == y6 {
		goto q1
	}
	y7 = W
q2:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eB
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eC
	ka = y7
	y8 = eC
q3:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ka + 1
	XG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < XG {
		goto R
	}
	XH = *(*int32)(unsafe.Add(a, uint32(b)+8))
	y9 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if y9 < 0 {
		goto q4
	}
	kb = y9 >> 5
q5:
	if 65535 < kb {
		kd = 8
		goto da
	}
	za = y8 + ka<<3
	XI = *(*int32)(unsafe.Add(a, uint32(c)+16))
	zb = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if zb < 0 {
		goto q6
	}
	zc = zb >> 5
q7:
	*(*int32)(unsafe.Add(a, uint32(za))) = zc
	*(*uint16)(unsafe.Add(a, uint32(eA)+14)) = uint16(kb)
	zd = c + 8
	ze = 0
	m.StepsLeft = d - 1
	XJ = Fn8749(m, zd, eA+14, ze, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(za)+4)) = 42
	XK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kc = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if kc < ze {
		goto q8
	}
	bg = kc >> 5
q9:
	if bg != 0 {
		goto ra
	}
rb:
	XN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < XN {
		goto R
	}
	XO = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if XO&1 == 0 {
		goto R
	}
qZ:
	kd = 7
da:
	*(*int32)(unsafe.Add(a, uint32(l0))) = kd
R:
	m.G0 = eA + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	XP = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if XP&4 == 0 {
		goto bb
	}
	XQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	zi = XQ - 4
	XR = *(*int32)(unsafe.Add(a, uint32(zi)))
	zj = XR - 1
	*(*int32)(unsafe.Add(a, uint32(zi))) = zj
	if zj != 0 {
		goto bb
	}
	XS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	zk = XS - 4
	if zk == 25542640 {
		goto bb
	}
	m.StepsLeft = d - 1
	Fn1062(m, zk)
	a = m.M
	d = m.StepsLeft
bb:
	XT = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(XT)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	zl = 0
	zm = 16
	m.StepsLeft = d - 1
	XU = Fn8749(m, b, 25889732, zl, zm)
	a = m.M
	d = m.StepsLeft
	XV = m.G0
	eE = XV - zm
	m.G0 = eE
	XW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if zl < XW {
		goto S
	}
	XX = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < XX {
		ki = 30
		goto dc
	}
	X = *(*int32)(unsafe.Add(a, uint32(c)+80))
	XY = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if X != XY {
		goto rc
	}
	if X != 0 {
		goto rd
	}
	eF = 1024
re:
	if 536870911 < uint32(eF) {
		goto rf
	}
	ke = eF << 3
rg:
	if ke == 0 {
		goto rh
	}
	m.StepsLeft = d - 1
	zn = Fn1061(m, ke)
	a = m.M
	d = m.StepsLeft
	if zn == 0 {
		goto ri
	}
	eG = zn
rj:
	eH = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if X <= 0 {
		goto dd
	}
	zo = X << 3
	if zo == 0 {
		goto dd
	}
	base.MemoryCopy(m, eG, eH, zo)
dd:
	zp = 0
	if base.B2i32(eH == zp)|base.B2i32(eH == 25542640) == zp {
		goto rk
	}
	zq = X
rl:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eF
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eG
	kf = zq
	zr = eG
rm:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kf + 1
	X1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < X1 {
		goto S
	}
	X2 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	zs = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if zs < 0 {
		goto rn
	}
	kg = zs >> 5
ro:
	if 65535 < kg {
		ki = 8
		goto dc
	}
	zt = zr + kf<<3
	X3 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	zu = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if zu < 0 {
		goto rp
	}
	zv = zu >> 5
rq:
	*(*int32)(unsafe.Add(a, uint32(zt))) = zv
	*(*uint16)(unsafe.Add(a, uint32(eE)+14)) = uint16(kg)
	zw = c + 8
	zx = 0
	m.StepsLeft = d - 1
	X4 = Fn8749(m, zw, eE+14, zx, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(zt)+4)) = 43
	X5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kh = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if kh < zx {
		goto rr
	}
	bh = kh >> 5
rs:
	if bh != 0 {
		goto rt
	}
ru:
	X8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < X8 {
		goto S
	}
	X9 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if X9&1 == 0 {
		goto S
	}
ri:
	ki = 7
dc:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ki
S:
	m.G0 = eE + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Ya = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Ya&4 == 0 {
		goto bc
	}
	Yb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	zB = Yb - 4
	Yc = *(*int32)(unsafe.Add(a, uint32(zB)))
	zC = Yc - 1
	*(*int32)(unsafe.Add(a, uint32(zB))) = zC
	if zC != 0 {
		goto bc
	}
	Yd = *(*int32)(unsafe.Add(a, uint32(b)+16))
	zD = Yd - 4
	if zD == 25542640 {
		goto bc
	}
	m.StepsLeft = d - 1
	Fn1062(m, zD)
	a = m.M
	d = m.StepsLeft
bc:
	Ye = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Ye)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	zE = 0
	m.StepsLeft = d - 1
	Yf = Fn8749(m, b, 25889766, zE, 27)
	a = m.M
	d = m.StepsLeft
	Yg = m.G0
	eI = Yg - 16
	m.G0 = eI
	Yh = *(*int32)(unsafe.Add(a, uint32(l0)))
	if zE < Yh {
		goto T
	}
	Yi = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Yi {
		kn = 30
		goto de
	}
	Y = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Yj = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if Y != Yj {
		goto rv
	}
	if Y != 0 {
		goto rw
	}
	eJ = 1024
rx:
	if 536870911 < uint32(eJ) {
		goto ry
	}
	kj = eJ << 3
rz:
	if kj == 0 {
		goto rA
	}
	m.StepsLeft = d - 1
	zF = Fn1061(m, kj)
	a = m.M
	d = m.StepsLeft
	if zF == 0 {
		goto rB
	}
	eK = zF
rC:
	eL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Y <= 0 {
		goto df
	}
	zG = Y << 3
	if zG == 0 {
		goto df
	}
	base.MemoryCopy(m, eK, eL, zG)
df:
	zH = 0
	if base.B2i32(eL == zH)|base.B2i32(eL == 25542640) == zH {
		goto rD
	}
	zI = Y
rE:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eJ
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eK
	kk = zI
	zJ = eK
rF:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kk + 1
	Ym = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Ym {
		goto T
	}
	Yn = *(*int32)(unsafe.Add(a, uint32(b)+8))
	zK = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if zK < 0 {
		goto rG
	}
	kl = zK >> 5
rH:
	if 65535 < kl {
		kn = 8
		goto de
	}
	zL = zJ + kk<<3
	Yo = *(*int32)(unsafe.Add(a, uint32(c)+16))
	zM = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if zM < 0 {
		goto rI
	}
	zN = zM >> 5
rJ:
	*(*int32)(unsafe.Add(a, uint32(zL))) = zN
	*(*uint16)(unsafe.Add(a, uint32(eI)+14)) = uint16(kl)
	zO = c + 8
	zP = 0
	m.StepsLeft = d - 1
	Yp = Fn8749(m, zO, eI+14, zP, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(zL)+4)) = 44
	Yq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	km = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if km < zP {
		goto rK
	}
	bi = km >> 5
rL:
	if bi != 0 {
		goto rM
	}
rN:
	Yt = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Yt {
		goto T
	}
	Yu = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Yu&1 == 0 {
		goto T
	}
rB:
	kn = 7
de:
	*(*int32)(unsafe.Add(a, uint32(l0))) = kn
T:
	m.G0 = eI + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Yv = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Yv&4 == 0 {
		goto bd
	}
	Yw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	zT = Yw - 4
	Yx = *(*int32)(unsafe.Add(a, uint32(zT)))
	zU = Yx - 1
	*(*int32)(unsafe.Add(a, uint32(zT))) = zU
	if zU != 0 {
		goto bd
	}
	Yy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	zV = Yy - 4
	if zV == 25542640 {
		goto bd
	}
	m.StepsLeft = d - 1
	Fn1062(m, zV)
	a = m.M
	d = m.StepsLeft
bd:
	Yz = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Yz)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	zW = 0
	m.StepsLeft = d - 1
	YA = Fn8749(m, b, 25889822, zW, 13)
	a = m.M
	d = m.StepsLeft
	YB = m.G0
	eM = YB - 16
	m.G0 = eM
	YC = *(*int32)(unsafe.Add(a, uint32(l0)))
	if zW < YC {
		goto U
	}
	YD = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < YD {
		ks = 30
		goto dg
	}
	Z = *(*int32)(unsafe.Add(a, uint32(c)+80))
	YE = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if Z != YE {
		goto rO
	}
	if Z != 0 {
		goto rP
	}
	eN = 1024
rQ:
	if 536870911 < uint32(eN) {
		goto rR
	}
	ko = eN << 3
rS:
	if ko == 0 {
		goto rT
	}
	m.StepsLeft = d - 1
	zX = Fn1061(m, ko)
	a = m.M
	d = m.StepsLeft
	if zX == 0 {
		goto rU
	}
	eO = zX
rV:
	eP = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if Z <= 0 {
		goto dh
	}
	zY = Z << 3
	if zY == 0 {
		goto dh
	}
	base.MemoryCopy(m, eO, eP, zY)
dh:
	zZ = 0
	if base.B2i32(eP == zZ)|base.B2i32(eP == 25542640) == zZ {
		goto rW
	}
	z0 = Z
rX:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eN
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eO
	kp = z0
	z1 = eO
rY:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kp + 1
	YH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < YH {
		goto U
	}
	YI = *(*int32)(unsafe.Add(a, uint32(b)+8))
	z2 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if z2 < 0 {
		goto rZ
	}
	kq = z2 >> 5
r0:
	if 65535 < kq {
		ks = 8
		goto dg
	}
	z3 = z1 + kp<<3
	YJ = *(*int32)(unsafe.Add(a, uint32(c)+16))
	z4 = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if z4 < 0 {
		goto r1
	}
	z5 = z4 >> 5
r2:
	*(*int32)(unsafe.Add(a, uint32(z3))) = z5
	*(*uint16)(unsafe.Add(a, uint32(eM)+14)) = uint16(kq)
	z6 = c + 8
	z7 = 0
	m.StepsLeft = d - 1
	YK = Fn8749(m, z6, eM+14, z7, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(z3)+4)) = 45
	YL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kr = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if kr < z7 {
		goto r3
	}
	bj = kr >> 5
r4:
	if bj != 0 {
		goto r5
	}
r6:
	YO = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < YO {
		goto U
	}
	YP = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if YP&1 == 0 {
		goto U
	}
rU:
	ks = 7
dg:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ks
U:
	m.G0 = eM + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	YQ = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if YQ&4 == 0 {
		goto be
	}
	YR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Ab = YR - 4
	YS = *(*int32)(unsafe.Add(a, uint32(Ab)))
	Ac = YS - 1
	*(*int32)(unsafe.Add(a, uint32(Ab))) = Ac
	if Ac != 0 {
		goto be
	}
	YT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Ad = YT - 4
	if Ad == 25542640 {
		goto be
	}
	m.StepsLeft = d - 1
	Fn1062(m, Ad)
	a = m.M
	d = m.StepsLeft
be:
	YU = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(YU)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Ae = 0
	m.StepsLeft = d - 1
	YV = Fn8749(m, b, 25889850, Ae, 24)
	a = m.M
	d = m.StepsLeft
	YW = m.G0
	eQ = YW - 16
	m.G0 = eQ
	YX = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Ae < YX {
		goto V
	}
	YY = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < YY {
		kx = 30
		goto di
	}
	aa = *(*int32)(unsafe.Add(a, uint32(c)+80))
	YZ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aa != YZ {
		goto r7
	}
	if aa != 0 {
		goto r8
	}
	eR = 1024
r9:
	if 536870911 < uint32(eR) {
		goto sa
	}
	kt = eR << 3
sb:
	if kt == 0 {
		goto sc
	}
	m.StepsLeft = d - 1
	Af = Fn1061(m, kt)
	a = m.M
	d = m.StepsLeft
	if Af == 0 {
		goto sd
	}
	eS = Af
se:
	eT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aa <= 0 {
		goto dj
	}
	Ag = aa << 3
	if Ag == 0 {
		goto dj
	}
	base.MemoryCopy(m, eS, eT, Ag)
dj:
	Ah = 0
	if base.B2i32(eT == Ah)|base.B2i32(eT == 25542640) == Ah {
		goto sf
	}
	Ai = aa
sg:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eR
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eS
	ku = Ai
	Aj = eS
sh:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ku + 1
	Y2 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Y2 {
		goto V
	}
	Y3 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Ak = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if Ak < 0 {
		goto si
	}
	kv = Ak >> 5
sj:
	if 65535 < kv {
		kx = 8
		goto di
	}
	Al = Aj + ku<<3
	Y4 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Am = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if Am < 0 {
		goto sk
	}
	An = Am >> 5
sl:
	*(*int32)(unsafe.Add(a, uint32(Al))) = An
	*(*uint16)(unsafe.Add(a, uint32(eQ)+14)) = uint16(kv)
	Ao = c + 8
	Ap = 0
	m.StepsLeft = d - 1
	Y5 = Fn8749(m, Ao, eQ+14, Ap, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Al)+4)) = 46
	Y6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kw = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if kw < Ap {
		goto sm
	}
	bk = kw >> 5
sn:
	if bk != 0 {
		goto so
	}
sp:
	Y9 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Y9 {
		goto V
	}
	Za = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Za&1 == 0 {
		goto V
	}
sd:
	kx = 7
di:
	*(*int32)(unsafe.Add(a, uint32(l0))) = kx
V:
	m.G0 = eQ + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Zb = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Zb&4 == 0 {
		goto bf
	}
	Zc = *(*int32)(unsafe.Add(a, uint32(b)+16))
	At = Zc - 4
	Zd = *(*int32)(unsafe.Add(a, uint32(At)))
	Au = Zd - 1
	*(*int32)(unsafe.Add(a, uint32(At))) = Au
	if Au != 0 {
		goto bf
	}
	Ze = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Av = Ze - 4
	if Av == 25542640 {
		goto bf
	}
	m.StepsLeft = d - 1
	Fn1062(m, Av)
	a = m.M
	d = m.StepsLeft
bf:
	Zf = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Zf)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Aw = 0
	m.StepsLeft = d - 1
	Zg = Fn8749(m, b, 25889900, Aw, 12)
	a = m.M
	d = m.StepsLeft
	Zh = m.G0
	eU = Zh - 16
	m.G0 = eU
	Zi = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Aw < Zi {
		goto W
	}
	Zj = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Zj {
		kC = 30
		goto dk
	}
	ab = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Zk = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ab != Zk {
		goto sq
	}
	if ab != 0 {
		goto sr
	}
	eV = 1024
ss:
	if 536870911 < uint32(eV) {
		goto st
	}
	ky = eV << 3
su:
	if ky == 0 {
		goto sv
	}
	m.StepsLeft = d - 1
	Ax = Fn1061(m, ky)
	a = m.M
	d = m.StepsLeft
	if Ax == 0 {
		goto sw
	}
	eW = Ax
sx:
	eX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ab <= 0 {
		goto dl
	}
	Ay = ab << 3
	if Ay == 0 {
		goto dl
	}
	base.MemoryCopy(m, eW, eX, Ay)
dl:
	Az = 0
	if base.B2i32(eX == Az)|base.B2i32(eX == 25542640) == Az {
		goto sy
	}
	AA = ab
sz:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eV
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = eW
	kz = AA
	AB = eW
sA:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kz + 1
	Zn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Zn {
		goto W
	}
	Zo = *(*int32)(unsafe.Add(a, uint32(b)+8))
	AC = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if AC < 0 {
		goto sB
	}
	kA = AC >> 5
sC:
	if 65535 < kA {
		kC = 8
		goto dk
	}
	AD = AB + kz<<3
	Zp = *(*int32)(unsafe.Add(a, uint32(c)+16))
	AE = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if AE < 0 {
		goto sD
	}
	AF = AE >> 5
sE:
	*(*int32)(unsafe.Add(a, uint32(AD))) = AF
	*(*uint16)(unsafe.Add(a, uint32(eU)+14)) = uint16(kA)
	AG = c + 8
	AH = 0
	m.StepsLeft = d - 1
	Zq = Fn8749(m, AG, eU+14, AH, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(AD)+4)) = 47
	Zr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kB = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if kB < AH {
		goto sF
	}
	bl = kB >> 5
sG:
	if bl != 0 {
		goto sH
	}
sI:
	Zu = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Zu {
		goto W
	}
	Zv = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if Zv&1 == 0 {
		goto W
	}
sw:
	kC = 7
dk:
	*(*int32)(unsafe.Add(a, uint32(l0))) = kC
W:
	m.G0 = eU + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Zw = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if Zw&4 == 0 {
		goto bg
	}
	Zx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	AL = Zx - 4
	Zy = *(*int32)(unsafe.Add(a, uint32(AL)))
	AM = Zy - 1
	*(*int32)(unsafe.Add(a, uint32(AL))) = AM
	if AM != 0 {
		goto bg
	}
	Zz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	AN = Zz - 4
	if AN == 25542640 {
		goto bg
	}
	m.StepsLeft = d - 1
	Fn1062(m, AN)
	a = m.M
	d = m.StepsLeft
bg:
	ZA = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ZA)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	AO = 0
	m.StepsLeft = d - 1
	ZB = Fn8749(m, b, 25889926, AO, 14)
	a = m.M
	d = m.StepsLeft
	ZC = m.G0
	eY = ZC - 16
	m.G0 = eY
	ZD = *(*int32)(unsafe.Add(a, uint32(l0)))
	if AO < ZD {
		goto X
	}
	ZE = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < ZE {
		kH = 30
		goto dm
	}
	ac = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ZF = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ac != ZF {
		goto sJ
	}
	if ac != 0 {
		goto sK
	}
	eZ = 1024
sL:
	if 536870911 < uint32(eZ) {
		goto sM
	}
	kD = eZ << 3
sN:
	if kD == 0 {
		goto sO
	}
	m.StepsLeft = d - 1
	AP = Fn1061(m, kD)
	a = m.M
	d = m.StepsLeft
	if AP == 0 {
		goto sP
	}
	e0 = AP
sQ:
	e1 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ac <= 0 {
		goto dn
	}
	AQ = ac << 3
	if AQ == 0 {
		goto dn
	}
	base.MemoryCopy(m, e0, e1, AQ)
dn:
	AR = 0
	if base.B2i32(e1 == AR)|base.B2i32(e1 == 25542640) == AR {
		goto sR
	}
	AS = ac
sS:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = eZ
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e0
	kE = AS
	AT = e0
sT:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kE + 1
	ZI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ZI {
		goto X
	}
	ZJ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	AU = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if AU < 0 {
		goto sU
	}
	kF = AU >> 5
sV:
	if 65535 < kF {
		kH = 8
		goto dm
	}
	AV = AT + kE<<3
	ZK = *(*int32)(unsafe.Add(a, uint32(c)+16))
	AW = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if AW < 0 {
		goto sW
	}
	AX = AW >> 5
sX:
	*(*int32)(unsafe.Add(a, uint32(AV))) = AX
	*(*uint16)(unsafe.Add(a, uint32(eY)+14)) = uint16(kF)
	AY = c + 8
	AZ = 0
	m.StepsLeft = d - 1
	ZL = Fn8749(m, AY, eY+14, AZ, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(AV)+4)) = 48
	ZM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kG = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if kG < AZ {
		goto sY
	}
	bm = kG >> 5
sZ:
	if bm != 0 {
		goto s0
	}
s1:
	ZP = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ZP {
		goto X
	}
	ZQ = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ZQ&1 == 0 {
		goto X
	}
sP:
	kH = 7
dm:
	*(*int32)(unsafe.Add(a, uint32(l0))) = kH
X:
	m.G0 = eY + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	ZR = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ZR&4 == 0 {
		goto bh
	}
	ZS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A3 = ZS - 4
	ZT = *(*int32)(unsafe.Add(a, uint32(A3)))
	A4 = ZT - 1
	*(*int32)(unsafe.Add(a, uint32(A3))) = A4
	if A4 != 0 {
		goto bh
	}
	ZU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	A5 = ZU - 4
	if A5 == 25542640 {
		goto bh
	}
	m.StepsLeft = d - 1
	Fn1062(m, A5)
	a = m.M
	d = m.StepsLeft
bh:
	ZV = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ZV {
		goto b
	}
	ZW = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ZW)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	A6 = 0
	m.StepsLeft = d - 1
	ZX = Fn8749(m, b, 25890552, A6, 19)
	a = m.M
	d = m.StepsLeft
	ZY = m.G0
	e2 = ZY - 16
	m.G0 = e2
	ZZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if A6 < ZZ {
		goto Y
	}
	Z0 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < Z0 {
		kM = 30
		goto do
	}
	ad = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Z1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ad != Z1 {
		goto s2
	}
	if ad != 0 {
		goto s3
	}
	e3 = 1024
s4:
	if 536870911 < uint32(e3) {
		goto s5
	}
	kI = e3 << 3
s6:
	if kI == 0 {
		goto s7
	}
	m.StepsLeft = d - 1
	A7 = Fn1061(m, kI)
	a = m.M
	d = m.StepsLeft
	if A7 == 0 {
		goto s8
	}
	e4 = A7
s9:
	e5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ad <= 0 {
		goto dp
	}
	A8 = ad << 3
	if A8 == 0 {
		goto dp
	}
	base.MemoryCopy(m, e4, e5, A8)
dp:
	A9 = 0
	if base.B2i32(e5 == A9)|base.B2i32(e5 == 25542640) == A9 {
		goto ta
	}
	Ba = ad
tb:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = e3
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e4
	kJ = Ba
	Bb = e4
tc:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kJ + 1
	Z4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < Z4 {
		goto Y
	}
	Z5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Bc = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if Bc < 0 {
		goto td
	}
	kK = Bc >> 5
te:
	if 65535 < kK {
		kM = 8
		goto do
	}
	Bd = Bb + kJ<<3
	Z6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Be = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if Be < 0 {
		goto tf
	}
	Bf = Be >> 5
tg:
	*(*int32)(unsafe.Add(a, uint32(Bd))) = Bf
	*(*uint16)(unsafe.Add(a, uint32(e2)+14)) = uint16(kK)
	Bg = c + 8
	Bh = 0
	m.StepsLeft = d - 1
	Z7 = Fn8749(m, Bg, e2+14, Bh, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Bd)+4)) = 49
	Z8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kL = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if kL < Bh {
		goto th
	}
	bn = kL >> 5
ti:
	if bn != 0 {
		goto tj
	}
tk:
	aab = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < aab {
		goto Y
	}
	aac = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aac&1 == 0 {
		goto Y
	}
s8:
	kM = 7
do:
	*(*int32)(unsafe.Add(a, uint32(l0))) = kM
Y:
	m.G0 = e2 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	aad = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aad&4 == 0 {
		goto bi
	}
	aae = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Bl = aae - 4
	aaf = *(*int32)(unsafe.Add(a, uint32(Bl)))
	Bm = aaf - 1
	*(*int32)(unsafe.Add(a, uint32(Bl))) = Bm
	if Bm != 0 {
		goto bi
	}
	aag = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Bn = aag - 4
	if Bn == 25542640 {
		goto bi
	}
	m.StepsLeft = d - 1
	Fn1062(m, Bn)
	a = m.M
	d = m.StepsLeft
bi:
	aah = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aah)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Bo = 0
	m.StepsLeft = d - 1
	aai = Fn8749(m, b, 25890592, Bo, 12)
	a = m.M
	d = m.StepsLeft
	aaj = m.G0
	e6 = aaj - 16
	m.G0 = e6
	aak = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Bo < aak {
		goto Z
	}
	aal = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < aal {
		kR = 30
		goto dq
	}
	ae = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aam = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ae != aam {
		goto tl
	}
	if ae != 0 {
		goto tm
	}
	e7 = 1024
tn:
	if 536870911 < uint32(e7) {
		goto to
	}
	kN = e7 << 3
tp:
	if kN == 0 {
		goto tq
	}
	m.StepsLeft = d - 1
	Bp = Fn1061(m, kN)
	a = m.M
	d = m.StepsLeft
	if Bp == 0 {
		goto tr
	}
	e8 = Bp
ts:
	e9 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ae <= 0 {
		goto dr
	}
	Bq = ae << 3
	if Bq == 0 {
		goto dr
	}
	base.MemoryCopy(m, e8, e9, Bq)
dr:
	Br = 0
	if base.B2i32(e9 == Br)|base.B2i32(e9 == 25542640) == Br {
		goto tt
	}
	Bs = ae
tu:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = e7
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = e8
	kO = Bs
	Bt = e8
tv:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kO + 1
	aap = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < aap {
		goto Z
	}
	aaq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Bu = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if Bu < 0 {
		goto tw
	}
	kP = Bu >> 5
tx:
	if 65535 < kP {
		kR = 8
		goto dq
	}
	Bv = Bt + kO<<3
	aar = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Bw = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if Bw < 0 {
		goto ty
	}
	Bx = Bw >> 5
tz:
	*(*int32)(unsafe.Add(a, uint32(Bv))) = Bx
	*(*uint16)(unsafe.Add(a, uint32(e6)+14)) = uint16(kP)
	By = c + 8
	Bz = 0
	m.StepsLeft = d - 1
	aas = Fn8749(m, By, e6+14, Bz, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Bv)+4)) = 50
	aat = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kQ = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if kQ < Bz {
		goto tA
	}
	bo = kQ >> 5
tB:
	if bo != 0 {
		goto tC
	}
tD:
	aaw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < aaw {
		goto Z
	}
	aax = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aax&1 == 0 {
		goto Z
	}
tr:
	kR = 7
dq:
	*(*int32)(unsafe.Add(a, uint32(l0))) = kR
Z:
	m.G0 = e6 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	aay = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aay&4 == 0 {
		goto bj
	}
	aaz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	BD = aaz - 4
	aaA = *(*int32)(unsafe.Add(a, uint32(BD)))
	BE = aaA - 1
	*(*int32)(unsafe.Add(a, uint32(BD))) = BE
	if BE != 0 {
		goto bj
	}
	aaB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	BF = aaB - 4
	if BF == 25542640 {
		goto bj
	}
	m.StepsLeft = d - 1
	Fn1062(m, BF)
	a = m.M
	d = m.StepsLeft
bj:
	aaC = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aaC)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	BG = 0
	BH = 16
	m.StepsLeft = d - 1
	aaD = Fn8749(m, b, 25890618, BG, BH)
	a = m.M
	d = m.StepsLeft
	aaE = m.G0
	fa = aaE - BH
	m.G0 = fa
	aaF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if BG < aaF {
		goto aa
	}
	aaG = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < aaG {
		kW = 30
		goto ds
	}
	af = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aaH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if af != aaH {
		goto tE
	}
	if af != 0 {
		goto tF
	}
	fb = 1024
tG:
	if 536870911 < uint32(fb) {
		goto tH
	}
	kS = fb << 3
tI:
	if kS == 0 {
		goto tJ
	}
	m.StepsLeft = d - 1
	BI = Fn1061(m, kS)
	a = m.M
	d = m.StepsLeft
	if BI == 0 {
		goto tK
	}
	fc = BI
tL:
	fd = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if af <= 0 {
		goto dt
	}
	BJ = af << 3
	if BJ == 0 {
		goto dt
	}
	base.MemoryCopy(m, fc, fd, BJ)
dt:
	BK = 0
	if base.B2i32(fd == BK)|base.B2i32(fd == 25542640) == BK {
		goto tM
	}
	BL = af
tN:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fb
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fc
	kT = BL
	BM = fc
tO:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kT + 1
	aaK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < aaK {
		goto aa
	}
	aaL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	BN = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if BN < 0 {
		goto tP
	}
	kU = BN >> 5
tQ:
	if 65535 < kU {
		kW = 8
		goto ds
	}
	BO = BM + kT<<3
	aaM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	BP = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if BP < 0 {
		goto tR
	}
	BQ = BP >> 5
tS:
	*(*int32)(unsafe.Add(a, uint32(BO))) = BQ
	*(*uint16)(unsafe.Add(a, uint32(fa)+14)) = uint16(kU)
	BR = c + 8
	BS = 0
	m.StepsLeft = d - 1
	aaN = Fn8749(m, BR, fa+14, BS, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(BO)+4)) = 51
	aaO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	kV = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if kV < BS {
		goto tT
	}
	bp = kV >> 5
tU:
	if bp != 0 {
		goto tV
	}
tW:
	aaR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < aaR {
		goto aa
	}
	aaS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aaS&1 == 0 {
		goto aa
	}
tK:
	kW = 7
ds:
	*(*int32)(unsafe.Add(a, uint32(l0))) = kW
aa:
	m.G0 = fa + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	aaT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aaT&4 == 0 {
		goto bk
	}
	aaU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	BW = aaU - 4
	aaV = *(*int32)(unsafe.Add(a, uint32(BW)))
	BX = aaV - 1
	*(*int32)(unsafe.Add(a, uint32(BW))) = BX
	if BX != 0 {
		goto bk
	}
	aaW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	BY = aaW - 4
	if BY == 25542640 {
		goto bk
	}
	m.StepsLeft = d - 1
	Fn1062(m, BY)
	a = m.M
	d = m.StepsLeft
bk:
	aaX = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aaX)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	BZ = 0
	m.StepsLeft = d - 1
	aaY = Fn8749(m, b, 25890652, BZ, 4)
	a = m.M
	d = m.StepsLeft
	aaZ = m.G0
	fe = aaZ - 16
	m.G0 = fe
	aa0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if BZ < aa0 {
		goto ab
	}
	aa1 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < aa1 {
		k1 = 30
		goto du
	}
	ag = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aa2 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ag != aa2 {
		goto tX
	}
	if ag != 0 {
		goto tY
	}
	ff = 1024
tZ:
	if 536870911 < uint32(ff) {
		goto t0
	}
	kX = ff << 3
t1:
	if kX == 0 {
		goto t2
	}
	m.StepsLeft = d - 1
	B0 = Fn1061(m, kX)
	a = m.M
	d = m.StepsLeft
	if B0 == 0 {
		goto t3
	}
	fg = B0
t4:
	fh = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ag <= 0 {
		goto dv
	}
	B1 = ag << 3
	if B1 == 0 {
		goto dv
	}
	base.MemoryCopy(m, fg, fh, B1)
dv:
	B2 = 0
	if base.B2i32(fh == B2)|base.B2i32(fh == 25542640) == B2 {
		goto t5
	}
	B3 = ag
t6:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = ff
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fg
	kY = B3
	B4 = fg
t7:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = kY + 1
	aa5 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < aa5 {
		goto ab
	}
	aa6 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	B5 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if B5 < 0 {
		goto t8
	}
	kZ = B5 >> 5
t9:
	if 65535 < kZ {
		k1 = 8
		goto du
	}
	B6 = B4 + kY<<3
	aa7 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	B7 = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if B7 < 0 {
		goto ua
	}
	B8 = B7 >> 5
ub:
	*(*int32)(unsafe.Add(a, uint32(B6))) = B8
	*(*uint16)(unsafe.Add(a, uint32(fe)+14)) = uint16(kZ)
	B9 = c + 8
	Ca = 0
	m.StepsLeft = d - 1
	aa8 = Fn8749(m, B9, fe+14, Ca, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(B6)+4)) = 52
	aa9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k0 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if k0 < Ca {
		goto uc
	}
	bq = k0 >> 5
ud:
	if bq != 0 {
		goto ue
	}
uf:
	abc = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < abc {
		goto ab
	}
	abd = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if abd&1 == 0 {
		goto ab
	}
t3:
	k1 = 7
du:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k1
ab:
	m.G0 = fe + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	abe = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if abe&4 == 0 {
		goto bl
	}
	abf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Ce = abf - 4
	abg = *(*int32)(unsafe.Add(a, uint32(Ce)))
	Cf = abg - 1
	*(*int32)(unsafe.Add(a, uint32(Ce))) = Cf
	if Cf != 0 {
		goto bl
	}
	abh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Cg = abh - 4
	if Cg == 25542640 {
		goto bl
	}
	m.StepsLeft = d - 1
	Fn1062(m, Cg)
	a = m.M
	d = m.StepsLeft
bl:
	abi = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(abi)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Ch = 0
	m.StepsLeft = d - 1
	abj = Fn8749(m, b, 25890662, Ch, 5)
	a = m.M
	d = m.StepsLeft
	abk = m.G0
	fi = abk - 16
	m.G0 = fi
	abl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Ch < abl {
		goto ac
	}
	abm = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < abm {
		k6 = 30
		goto dw
	}
	ah = *(*int32)(unsafe.Add(a, uint32(c)+80))
	abn = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ah != abn {
		goto ug
	}
	if ah != 0 {
		goto uh
	}
	fj = 1024
ui:
	if 536870911 < uint32(fj) {
		goto uj
	}
	k2 = fj << 3
uk:
	if k2 == 0 {
		goto ul
	}
	m.StepsLeft = d - 1
	Ci = Fn1061(m, k2)
	a = m.M
	d = m.StepsLeft
	if Ci == 0 {
		goto um
	}
	fk = Ci
un:
	fl = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ah <= 0 {
		goto dx
	}
	Cj = ah << 3
	if Cj == 0 {
		goto dx
	}
	base.MemoryCopy(m, fk, fl, Cj)
dx:
	Ck = 0
	if base.B2i32(fl == Ck)|base.B2i32(fl == 25542640) == Ck {
		goto uo
	}
	Cl = ah
up:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fj
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fk
	k3 = Cl
	Cm = fk
uq:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = k3 + 1
	abq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < abq {
		goto ac
	}
	abr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Cn = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if Cn < 0 {
		goto ur
	}
	k4 = Cn >> 5
us:
	if 65535 < k4 {
		k6 = 8
		goto dw
	}
	Co = Cm + k3<<3
	abs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Cp = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if Cp < 0 {
		goto ut
	}
	Cq = Cp >> 5
uu:
	*(*int32)(unsafe.Add(a, uint32(Co))) = Cq
	*(*uint16)(unsafe.Add(a, uint32(fi)+14)) = uint16(k4)
	Cr = c + 8
	Cs = 0
	m.StepsLeft = d - 1
	abt = Fn8749(m, Cr, fi+14, Cs, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Co)+4)) = 53
	abu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	k5 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if k5 < Cs {
		goto uv
	}
	br = k5 >> 5
uw:
	if br != 0 {
		goto ux
	}
uy:
	abx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < abx {
		goto ac
	}
	aby = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aby&1 == 0 {
		goto ac
	}
um:
	k6 = 7
dw:
	*(*int32)(unsafe.Add(a, uint32(l0))) = k6
ac:
	m.G0 = fi + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	abz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if abz&4 == 0 {
		goto bm
	}
	abA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Cw = abA - 4
	abB = *(*int32)(unsafe.Add(a, uint32(Cw)))
	Cx = abB - 1
	*(*int32)(unsafe.Add(a, uint32(Cw))) = Cx
	if Cx != 0 {
		goto bm
	}
	abC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Cy = abC - 4
	if Cy == 25542640 {
		goto bm
	}
	m.StepsLeft = d - 1
	Fn1062(m, Cy)
	a = m.M
	d = m.StepsLeft
bm:
	abD = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(abD)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Cz = 0
	m.StepsLeft = d - 1
	abE = Fn8749(m, b, 25890674, Cz, 8)
	a = m.M
	d = m.StepsLeft
	abF = m.G0
	fm = abF - 16
	m.G0 = fm
	abG = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Cz < abG {
		goto ad
	}
	abH = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < abH {
		lb = 30
		goto dy
	}
	ai = *(*int32)(unsafe.Add(a, uint32(c)+80))
	abI = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ai != abI {
		goto uz
	}
	if ai != 0 {
		goto uA
	}
	fn = 1024
uB:
	if 536870911 < uint32(fn) {
		goto uC
	}
	k7 = fn << 3
uD:
	if k7 == 0 {
		goto uE
	}
	m.StepsLeft = d - 1
	CA = Fn1061(m, k7)
	a = m.M
	d = m.StepsLeft
	if CA == 0 {
		goto uF
	}
	fo = CA
uG:
	fp = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ai <= 0 {
		goto dz
	}
	CB = ai << 3
	if CB == 0 {
		goto dz
	}
	base.MemoryCopy(m, fo, fp, CB)
dz:
	CC = 0
	if base.B2i32(fp == CC)|base.B2i32(fp == 25542640) == CC {
		goto uH
	}
	CD = ai
uI:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fn
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fo
	k8 = CD
	CE = fo
uJ:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = k8 + 1
	abL = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < abL {
		goto ad
	}
	abM = *(*int32)(unsafe.Add(a, uint32(b)+8))
	CF = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if CF < 0 {
		goto uK
	}
	k9 = CF >> 5
uL:
	if 65535 < k9 {
		lb = 8
		goto dy
	}
	CG = CE + k8<<3
	abN = *(*int32)(unsafe.Add(a, uint32(c)+16))
	CH = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if CH < 0 {
		goto uM
	}
	CI = CH >> 5
uN:
	*(*int32)(unsafe.Add(a, uint32(CG))) = CI
	*(*uint16)(unsafe.Add(a, uint32(fm)+14)) = uint16(k9)
	CJ = c + 8
	CK = 0
	m.StepsLeft = d - 1
	abO = Fn8749(m, CJ, fm+14, CK, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(CG)+4)) = 54
	abP = *(*int32)(unsafe.Add(a, uint32(b)+8))
	la = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if la < CK {
		goto uO
	}
	bs = la >> 5
uP:
	if bs != 0 {
		goto uQ
	}
uR:
	abS = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < abS {
		goto ad
	}
	abT = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if abT&1 == 0 {
		goto ad
	}
uF:
	lb = 7
dy:
	*(*int32)(unsafe.Add(a, uint32(l0))) = lb
ad:
	m.G0 = fm + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	abU = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if abU&4 == 0 {
		goto bn
	}
	abV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	CO = abV - 4
	abW = *(*int32)(unsafe.Add(a, uint32(CO)))
	CP = abW - 1
	*(*int32)(unsafe.Add(a, uint32(CO))) = CP
	if CP != 0 {
		goto bn
	}
	abX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	CQ = abX - 4
	if CQ == 25542640 {
		goto bn
	}
	m.StepsLeft = d - 1
	Fn1062(m, CQ)
	a = m.M
	d = m.StepsLeft
bn:
	abY = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(abY)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	CR = 0
	m.StepsLeft = d - 1
	abZ = Fn8749(m, b, 25890692, CR, 13)
	a = m.M
	d = m.StepsLeft
	ab0 = m.G0
	fq = ab0 - 16
	m.G0 = fq
	ab1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if CR < ab1 {
		goto ae
	}
	ab2 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < ab2 {
		lg = 30
		goto dA
	}
	aj = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ab3 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aj != ab3 {
		goto uS
	}
	if aj != 0 {
		goto uT
	}
	fr = 1024
uU:
	if 536870911 < uint32(fr) {
		goto uV
	}
	lc = fr << 3
uW:
	if lc == 0 {
		goto uX
	}
	m.StepsLeft = d - 1
	CS = Fn1061(m, lc)
	a = m.M
	d = m.StepsLeft
	if CS == 0 {
		goto uY
	}
	fs = CS
uZ:
	ft = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aj <= 0 {
		goto dB
	}
	CT = aj << 3
	if CT == 0 {
		goto dB
	}
	base.MemoryCopy(m, fs, ft, CT)
dB:
	CU = 0
	if base.B2i32(ft == CU)|base.B2i32(ft == 25542640) == CU {
		goto u0
	}
	CV = aj
u1:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fr
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fs
	ld = CV
	CW = fs
u2:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ld + 1
	ab6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ab6 {
		goto ae
	}
	ab7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	CX = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if CX < 0 {
		goto u3
	}
	le = CX >> 5
u4:
	if 65535 < le {
		lg = 8
		goto dA
	}
	CY = CW + ld<<3
	ab8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	CZ = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if CZ < 0 {
		goto u5
	}
	C0 = CZ >> 5
u6:
	*(*int32)(unsafe.Add(a, uint32(CY))) = C0
	*(*uint16)(unsafe.Add(a, uint32(fq)+14)) = uint16(le)
	C1 = c + 8
	C2 = 0
	m.StepsLeft = d - 1
	ab9 = Fn8749(m, C1, fq+14, C2, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(CY)+4)) = 55
	aca = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lf = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if lf < C2 {
		goto u7
	}
	bt = lf >> 5
u8:
	if bt != 0 {
		goto u9
	}
va:
	acd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < acd {
		goto ae
	}
	ace = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ace&1 == 0 {
		goto ae
	}
uY:
	lg = 7
dA:
	*(*int32)(unsafe.Add(a, uint32(l0))) = lg
ae:
	m.G0 = fq + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	acf = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if acf&4 == 0 {
		goto bo
	}
	acg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C6 = acg - 4
	ach = *(*int32)(unsafe.Add(a, uint32(C6)))
	C7 = ach - 1
	*(*int32)(unsafe.Add(a, uint32(C6))) = C7
	if C7 != 0 {
		goto bo
	}
	aci = *(*int32)(unsafe.Add(a, uint32(b)+16))
	C8 = aci - 4
	if C8 == 25542640 {
		goto bo
	}
	m.StepsLeft = d - 1
	Fn1062(m, C8)
	a = m.M
	d = m.StepsLeft
bo:
	acj = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(acj)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	C9 = 0
	Da = 16
	m.StepsLeft = d - 1
	ack = Fn8749(m, b, 25890720, C9, Da)
	a = m.M
	d = m.StepsLeft
	acl = m.G0
	fu = acl - Da
	m.G0 = fu
	acm = *(*int32)(unsafe.Add(a, uint32(l0)))
	if C9 < acm {
		goto af
	}
	acn = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < acn {
		ll = 30
		goto dC
	}
	ak = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aco = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ak != aco {
		goto vb
	}
	if ak != 0 {
		goto vc
	}
	fv = 1024
vd:
	if 536870911 < uint32(fv) {
		goto ve
	}
	lh = fv << 3
vf:
	if lh == 0 {
		goto vg
	}
	m.StepsLeft = d - 1
	Db = Fn1061(m, lh)
	a = m.M
	d = m.StepsLeft
	if Db == 0 {
		goto vh
	}
	fw = Db
vi:
	fx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ak <= 0 {
		goto dD
	}
	Dc = ak << 3
	if Dc == 0 {
		goto dD
	}
	base.MemoryCopy(m, fw, fx, Dc)
dD:
	Dd = 0
	if base.B2i32(fx == Dd)|base.B2i32(fx == 25542640) == Dd {
		goto vj
	}
	De = ak
vk:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fv
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fw
	li = De
	Df = fw
vl:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = li + 1
	acr = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < acr {
		goto af
	}
	acs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Dg = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if Dg < 0 {
		goto vm
	}
	lj = Dg >> 5
vn:
	if 65535 < lj {
		ll = 8
		goto dC
	}
	Dh = Df + li<<3
	act = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Di = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if Di < 0 {
		goto vo
	}
	Dj = Di >> 5
vp:
	*(*int32)(unsafe.Add(a, uint32(Dh))) = Dj
	*(*uint16)(unsafe.Add(a, uint32(fu)+14)) = uint16(lj)
	Dk = c + 8
	Dl = 0
	m.StepsLeft = d - 1
	acu = Fn8749(m, Dk, fu+14, Dl, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Dh)+4)) = 56
	acv = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lk = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if lk < Dl {
		goto vq
	}
	bu = lk >> 5
vr:
	if bu != 0 {
		goto vs
	}
vt:
	acy = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < acy {
		goto af
	}
	acz = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if acz&1 == 0 {
		goto af
	}
vh:
	ll = 7
dC:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ll
af:
	m.G0 = fu + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	acA = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if acA&4 == 0 {
		goto bp
	}
	acB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Dp = acB - 4
	acC = *(*int32)(unsafe.Add(a, uint32(Dp)))
	Dq = acC - 1
	*(*int32)(unsafe.Add(a, uint32(Dp))) = Dq
	if Dq != 0 {
		goto bp
	}
	acD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Dr = acD - 4
	if Dr == 25542640 {
		goto bp
	}
	m.StepsLeft = d - 1
	Fn1062(m, Dr)
	a = m.M
	d = m.StepsLeft
bp:
	acE = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(acE)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Ds = 0
	m.StepsLeft = d - 1
	acF = Fn8749(m, b, 25890754, Ds, 5)
	a = m.M
	d = m.StepsLeft
	acG = m.G0
	fy = acG - 16
	m.G0 = fy
	acH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Ds < acH {
		goto ag
	}
	acI = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < acI {
		lq = 30
		goto dE
	}
	al = *(*int32)(unsafe.Add(a, uint32(c)+80))
	acJ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if al != acJ {
		goto vu
	}
	if al != 0 {
		goto vv
	}
	fz = 1024
vw:
	if 536870911 < uint32(fz) {
		goto vx
	}
	lm = fz << 3
vy:
	if lm == 0 {
		goto vz
	}
	m.StepsLeft = d - 1
	Dt = Fn1061(m, lm)
	a = m.M
	d = m.StepsLeft
	if Dt == 0 {
		goto vA
	}
	fA = Dt
vB:
	fB = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if al <= 0 {
		goto dF
	}
	Du = al << 3
	if Du == 0 {
		goto dF
	}
	base.MemoryCopy(m, fA, fB, Du)
dF:
	Dv = 0
	if base.B2i32(fB == Dv)|base.B2i32(fB == 25542640) == Dv {
		goto vC
	}
	Dw = al
vD:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fz
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fA
	ln = Dw
	Dx = fA
vE:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ln + 1
	acM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < acM {
		goto ag
	}
	acN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Dy = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if Dy < 0 {
		goto vF
	}
	lo = Dy >> 5
vG:
	if 65535 < lo {
		lq = 8
		goto dE
	}
	Dz = Dx + ln<<3
	acO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	DA = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if DA < 0 {
		goto vH
	}
	DB = DA >> 5
vI:
	*(*int32)(unsafe.Add(a, uint32(Dz))) = DB
	*(*uint16)(unsafe.Add(a, uint32(fy)+14)) = uint16(lo)
	DC = c + 8
	DD = 0
	m.StepsLeft = d - 1
	acP = Fn8749(m, DC, fy+14, DD, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Dz)+4)) = 57
	acQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lp = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if lp < DD {
		goto vJ
	}
	bv = lp >> 5
vK:
	if bv != 0 {
		goto vL
	}
vM:
	acT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < acT {
		goto ag
	}
	acU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if acU&1 == 0 {
		goto ag
	}
vA:
	lq = 7
dE:
	*(*int32)(unsafe.Add(a, uint32(l0))) = lq
ag:
	m.G0 = fy + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	acV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if acV&4 == 0 {
		goto bq
	}
	acW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	DH = acW - 4
	acX = *(*int32)(unsafe.Add(a, uint32(DH)))
	DI = acX - 1
	*(*int32)(unsafe.Add(a, uint32(DH))) = DI
	if DI != 0 {
		goto bq
	}
	acY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	DJ = acY - 4
	if DJ == 25542640 {
		goto bq
	}
	m.StepsLeft = d - 1
	Fn1062(m, DJ)
	a = m.M
	d = m.StepsLeft
bq:
	acZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < acZ {
		goto b
	}
	ac0 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ac0)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	lr = 0
	m.StepsLeft = d - 1
	ac1 = Fn8749(m, b, 25890766, lr, 1)
	a = m.M
	d = m.StepsLeft
	ac2 = m.G0
	fC = ac2 - 16
	m.G0 = fC
	ac3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if lr < ac3 {
		goto ah
	}
	ac4 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < ac4 {
		lw = 30
		goto dG
	}
	am = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ac5 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if am != ac5 {
		goto vN
	}
	if am != 0 {
		goto vO
	}
	fD = 1024
vP:
	if 536870911 < uint32(fD) {
		goto vQ
	}
	ls = fD << 3
vR:
	if ls == 0 {
		goto vS
	}
	m.StepsLeft = d - 1
	DK = Fn1061(m, ls)
	a = m.M
	d = m.StepsLeft
	if DK == 0 {
		goto vT
	}
	fE = DK
vU:
	fF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if am <= 0 {
		goto dH
	}
	DL = am << 3
	if DL == 0 {
		goto dH
	}
	base.MemoryCopy(m, fE, fF, DL)
dH:
	DM = 0
	if base.B2i32(fF == DM)|base.B2i32(fF == 25542640) == DM {
		goto vV
	}
	DN = am
vW:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fD
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fE
	lt = DN
	DO = fE
vX:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lt + 1
	ac8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ac8 {
		goto ah
	}
	ac9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	DP = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if DP < 0 {
		goto vY
	}
	lu = DP >> 5
vZ:
	if 65535 < lu {
		lw = 8
		goto dG
	}
	DQ = DO + lt<<3
	ada = *(*int32)(unsafe.Add(a, uint32(c)+16))
	DR = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if DR < 0 {
		goto v0
	}
	DS = DR >> 5
v1:
	*(*int32)(unsafe.Add(a, uint32(DQ))) = DS
	*(*uint16)(unsafe.Add(a, uint32(fC)+14)) = uint16(lu)
	DT = c + 8
	DU = 0
	m.StepsLeft = d - 1
	adb = Fn8749(m, DT, fC+14, DU, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(DQ)+4)) = lr
	adc = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lv = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if lv < DU {
		goto v2
	}
	bw = lv >> 5
v3:
	if bw != 0 {
		goto v4
	}
v5:
	adf = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < adf {
		goto ah
	}
	adg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if adg&1 == 0 {
		goto ah
	}
vT:
	lw = 7
dG:
	*(*int32)(unsafe.Add(a, uint32(l0))) = lw
ah:
	m.G0 = fC + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	adh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if adh&4 == 0 {
		goto br
	}
	adi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	DY = adi - 4
	adj = *(*int32)(unsafe.Add(a, uint32(DY)))
	DZ = adj - 1
	*(*int32)(unsafe.Add(a, uint32(DY))) = DZ
	if DZ != 0 {
		goto br
	}
	adk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	D0 = adk - 4
	if D0 == 25542640 {
		goto br
	}
	m.StepsLeft = d - 1
	Fn1062(m, D0)
	a = m.M
	d = m.StepsLeft
br:
	D1 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(D1)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	D2 = 0
	m.StepsLeft = d - 1
	adl = Fn8749(m, b, 25890770, D2, D1)
	a = m.M
	d = m.StepsLeft
	adm = m.G0
	fG = adm - 16
	m.G0 = fG
	adn = *(*int32)(unsafe.Add(a, uint32(l0)))
	if D2 < adn {
		goto ai
	}
	ado = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < ado {
		lB = 30
		goto dI
	}
	an = *(*int32)(unsafe.Add(a, uint32(c)+80))
	adp = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if an != adp {
		goto v6
	}
	if an != 0 {
		goto v7
	}
	fH = 1024
v8:
	if 536870911 < uint32(fH) {
		goto v9
	}
	lx = fH << 3
wa:
	if lx == 0 {
		goto wb
	}
	m.StepsLeft = d - 1
	D3 = Fn1061(m, lx)
	a = m.M
	d = m.StepsLeft
	if D3 == 0 {
		goto wc
	}
	fI = D3
wd:
	fJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if an <= 0 {
		goto dJ
	}
	D4 = an << 3
	if D4 == 0 {
		goto dJ
	}
	base.MemoryCopy(m, fI, fJ, D4)
dJ:
	D5 = 0
	if base.B2i32(fJ == D5)|base.B2i32(fJ == 25542640) == D5 {
		goto we
	}
	D6 = an
wf:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fH
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fI
	ly = D6
	D7 = fI
wg:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ly + 1
	ads = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ads {
		goto ai
	}
	adt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	D8 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if D8 < 0 {
		goto wh
	}
	lz = D8 >> 5
wi:
	if 65535 < lz {
		lB = 8
		goto dI
	}
	D9 = D7 + ly<<3
	adu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Ea = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if Ea < 0 {
		goto wj
	}
	Eb = Ea >> 5
wk:
	*(*int32)(unsafe.Add(a, uint32(D9))) = Eb
	*(*uint16)(unsafe.Add(a, uint32(fG)+14)) = uint16(lz)
	Ec = c + 8
	Ed = 0
	m.StepsLeft = d - 1
	adv = Fn8749(m, Ec, fG+14, Ed, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(D9)+4)) = 1
	adw = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lA = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if lA < Ed {
		goto wl
	}
	bx = lA >> 5
wm:
	if bx != 0 {
		goto wn
	}
wo:
	adz = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < adz {
		goto ai
	}
	adA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if adA&1 == 0 {
		goto ai
	}
wc:
	lB = 7
dI:
	*(*int32)(unsafe.Add(a, uint32(l0))) = lB
ai:
	m.G0 = fG + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	adB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if adB&4 == 0 {
		goto bs
	}
	adC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Eh = adC - 4
	adD = *(*int32)(unsafe.Add(a, uint32(Eh)))
	Ei = adD - 1
	*(*int32)(unsafe.Add(a, uint32(Eh))) = Ei
	if Ei != 0 {
		goto bs
	}
	adE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Ej = adE - 4
	if Ej == 25542640 {
		goto bs
	}
	m.StepsLeft = d - 1
	Fn1062(m, Ej)
	a = m.M
	d = m.StepsLeft
bs:
	adF = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(adF)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Ek = 0
	m.StepsLeft = d - 1
	adG = Fn8749(m, b, 25890776, Ek, 1)
	a = m.M
	d = m.StepsLeft
	adH = m.G0
	fK = adH - 16
	m.G0 = fK
	adI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Ek < adI {
		goto aj
	}
	adJ = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < adJ {
		lG = 30
		goto dK
	}
	ao = *(*int32)(unsafe.Add(a, uint32(c)+80))
	adK = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ao != adK {
		goto wp
	}
	if ao != 0 {
		goto wq
	}
	fL = 1024
wr:
	if 536870911 < uint32(fL) {
		goto ws
	}
	lC = fL << 3
wt:
	if lC == 0 {
		goto wu
	}
	m.StepsLeft = d - 1
	El = Fn1061(m, lC)
	a = m.M
	d = m.StepsLeft
	if El == 0 {
		goto wv
	}
	fM = El
ww:
	fN = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ao <= 0 {
		goto dL
	}
	Em = ao << 3
	if Em == 0 {
		goto dL
	}
	base.MemoryCopy(m, fM, fN, Em)
dL:
	En = 0
	if base.B2i32(fN == En)|base.B2i32(fN == 25542640) == En {
		goto wx
	}
	Eo = ao
wy:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fL
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fM
	lD = Eo
	Ep = fM
wz:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lD + 1
	adN = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < adN {
		goto aj
	}
	adO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Eq = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if Eq < 0 {
		goto wA
	}
	lE = Eq >> 5
wB:
	if 65535 < lE {
		lG = 8
		goto dK
	}
	Er = Ep + lD<<3
	adP = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Es = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if Es < 0 {
		goto wC
	}
	Et = Es >> 5
wD:
	*(*int32)(unsafe.Add(a, uint32(Er))) = Et
	*(*uint16)(unsafe.Add(a, uint32(fK)+14)) = uint16(lE)
	Eu = c + 8
	Ev = 0
	m.StepsLeft = d - 1
	adQ = Fn8749(m, Eu, fK+14, Ev, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Er)+4)) = 6
	adR = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lF = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if lF < Ev {
		goto wE
	}
	by = lF >> 5
wF:
	if by != 0 {
		goto wG
	}
wH:
	adU = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < adU {
		goto aj
	}
	adV = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if adV&1 == 0 {
		goto aj
	}
wv:
	lG = 7
dK:
	*(*int32)(unsafe.Add(a, uint32(l0))) = lG
aj:
	m.G0 = fK + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	adW = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if adW&4 == 0 {
		goto bt
	}
	adX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Ez = adX - 4
	adY = *(*int32)(unsafe.Add(a, uint32(Ez)))
	EA = adY - 1
	*(*int32)(unsafe.Add(a, uint32(Ez))) = EA
	if EA != 0 {
		goto bt
	}
	adZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	EB = adZ - 4
	if EB == 25542640 {
		goto bt
	}
	m.StepsLeft = d - 1
	Fn1062(m, EB)
	a = m.M
	d = m.StepsLeft
bt:
	ad0 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ad0)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	EC = 0
	m.StepsLeft = d - 1
	ad1 = Fn8749(m, b, 25890780, EC, 5)
	a = m.M
	d = m.StepsLeft
	ad2 = m.G0
	fO = ad2 - 16
	m.G0 = fO
	ad3 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if EC < ad3 {
		goto ak
	}
	ad4 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < ad4 {
		lL = 30
		goto dM
	}
	ap = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ad5 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ap != ad5 {
		goto wI
	}
	if ap != 0 {
		goto wJ
	}
	fP = 1024
wK:
	if 536870911 < uint32(fP) {
		goto wL
	}
	lH = fP << 3
wM:
	if lH == 0 {
		goto wN
	}
	m.StepsLeft = d - 1
	ED = Fn1061(m, lH)
	a = m.M
	d = m.StepsLeft
	if ED == 0 {
		goto wO
	}
	fQ = ED
wP:
	fR = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ap <= 0 {
		goto dN
	}
	EE = ap << 3
	if EE == 0 {
		goto dN
	}
	base.MemoryCopy(m, fQ, fR, EE)
dN:
	EF = 0
	if base.B2i32(fR == EF)|base.B2i32(fR == 25542640) == EF {
		goto wQ
	}
	EG = ap
wR:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fP
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fQ
	lI = EG
	EH = fQ
wS:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lI + 1
	ad8 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ad8 {
		goto ak
	}
	ad9 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	EI = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if EI < 0 {
		goto wT
	}
	lJ = EI >> 5
wU:
	if 65535 < lJ {
		lL = 8
		goto dM
	}
	EJ = EH + lI<<3
	aea = *(*int32)(unsafe.Add(a, uint32(c)+16))
	EK = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if EK < 0 {
		goto wV
	}
	EL = EK >> 5
wW:
	*(*int32)(unsafe.Add(a, uint32(EJ))) = EL
	*(*uint16)(unsafe.Add(a, uint32(fO)+14)) = uint16(lJ)
	EM = c + 8
	EN = 0
	m.StepsLeft = d - 1
	aeb = Fn8749(m, EM, fO+14, EN, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(EJ)+4)) = 8
	aec = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lK = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if lK < EN {
		goto wX
	}
	bz = lK >> 5
wY:
	if bz != 0 {
		goto wZ
	}
w0:
	aef = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < aef {
		goto ak
	}
	aeg = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aeg&1 == 0 {
		goto ak
	}
wO:
	lL = 7
dM:
	*(*int32)(unsafe.Add(a, uint32(l0))) = lL
ak:
	m.G0 = fO + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	aeh = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aeh&4 == 0 {
		goto bu
	}
	aei = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ER = aei - 4
	aej = *(*int32)(unsafe.Add(a, uint32(ER)))
	ES = aej - 1
	*(*int32)(unsafe.Add(a, uint32(ER))) = ES
	if ES != 0 {
		goto bu
	}
	aek = *(*int32)(unsafe.Add(a, uint32(b)+16))
	ET = aek - 4
	if ET == 25542640 {
		goto bu
	}
	m.StepsLeft = d - 1
	Fn1062(m, ET)
	a = m.M
	d = m.StepsLeft
bu:
	EU = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(EU)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	EV = 0
	m.StepsLeft = d - 1
	ael = Fn8749(m, b, 25890792, EV, EU)
	a = m.M
	d = m.StepsLeft
	aem = m.G0
	fS = aem - 16
	m.G0 = fS
	aen = *(*int32)(unsafe.Add(a, uint32(l0)))
	if EV < aen {
		goto al
	}
	aeo = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < aeo {
		lQ = 30
		goto dO
	}
	aq = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aep = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aq != aep {
		goto w1
	}
	if aq != 0 {
		goto w2
	}
	fT = 1024
w3:
	if 536870911 < uint32(fT) {
		goto w4
	}
	lM = fT << 3
w5:
	if lM == 0 {
		goto w6
	}
	m.StepsLeft = d - 1
	EW = Fn1061(m, lM)
	a = m.M
	d = m.StepsLeft
	if EW == 0 {
		goto w7
	}
	fU = EW
w8:
	fV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aq <= 0 {
		goto dP
	}
	EX = aq << 3
	if EX == 0 {
		goto dP
	}
	base.MemoryCopy(m, fU, fV, EX)
dP:
	EY = 0
	if base.B2i32(fV == EY)|base.B2i32(fV == 25542640) == EY {
		goto w9
	}
	EZ = aq
xa:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fT
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fU
	lN = EZ
	E0 = fU
xb:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lN + 1
	aes = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < aes {
		goto al
	}
	aet = *(*int32)(unsafe.Add(a, uint32(b)+8))
	E1 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if E1 < 0 {
		goto xc
	}
	lO = E1 >> 5
xd:
	if 65535 < lO {
		lQ = 8
		goto dO
	}
	E2 = E0 + lN<<3
	aeu = *(*int32)(unsafe.Add(a, uint32(c)+16))
	E3 = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if E3 < 0 {
		goto xe
	}
	E4 = E3 >> 5
xf:
	*(*int32)(unsafe.Add(a, uint32(E2))) = E4
	*(*uint16)(unsafe.Add(a, uint32(fS)+14)) = uint16(lO)
	E5 = c + 8
	E6 = 0
	m.StepsLeft = d - 1
	aev = Fn8749(m, E5, fS+14, E6, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(E2)+4)) = 25
	aew = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lP = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if lP < E6 {
		goto xg
	}
	bA = lP >> 5
xh:
	if bA != 0 {
		goto xi
	}
xj:
	aez = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < aez {
		goto al
	}
	aeA = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aeA&1 == 0 {
		goto al
	}
w7:
	lQ = 7
dO:
	*(*int32)(unsafe.Add(a, uint32(l0))) = lQ
al:
	m.G0 = fS + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	aeB = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aeB&4 == 0 {
		goto bv
	}
	aeC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fa = aeC - 4
	aeD = *(*int32)(unsafe.Add(a, uint32(Fa)))
	Fb = aeD - 1
	*(*int32)(unsafe.Add(a, uint32(Fa))) = Fb
	if Fb != 0 {
		goto bv
	}
	aeE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fc = aeE - 4
	if Fc == 25542640 {
		goto bv
	}
	m.StepsLeft = d - 1
	Fn1062(m, Fc)
	a = m.M
	d = m.StepsLeft
bv:
	Fd = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Fd)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Fe = 0
	m.StepsLeft = d - 1
	aeF = Fn8749(m, b, 25890798, Fe, Fd)
	a = m.M
	d = m.StepsLeft
	aeG = m.G0
	fW = aeG - 16
	m.G0 = fW
	aeH = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Fe < aeH {
		goto am
	}
	aeI = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < aeI {
		lV = 30
		goto dQ
	}
	ar = *(*int32)(unsafe.Add(a, uint32(c)+80))
	aeJ = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ar != aeJ {
		goto xk
	}
	if ar != 0 {
		goto xl
	}
	fX = 1024
xm:
	if 536870911 < uint32(fX) {
		goto xn
	}
	lR = fX << 3
xo:
	if lR == 0 {
		goto xp
	}
	m.StepsLeft = d - 1
	Ff = Fn1061(m, lR)
	a = m.M
	d = m.StepsLeft
	if Ff == 0 {
		goto xq
	}
	fY = Ff
xr:
	fZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ar <= 0 {
		goto dR
	}
	Fg = ar << 3
	if Fg == 0 {
		goto dR
	}
	base.MemoryCopy(m, fY, fZ, Fg)
dR:
	Fh = 0
	if base.B2i32(fZ == Fh)|base.B2i32(fZ == 25542640) == Fh {
		goto xs
	}
	Fi = ar
xt:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = fX
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = fY
	lS = Fi
	Fj = fY
xu:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lS + 1
	aeM = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < aeM {
		goto am
	}
	aeN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Fk = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if Fk < 0 {
		goto xv
	}
	lT = Fk >> 5
xw:
	if 65535 < lT {
		lV = 8
		goto dQ
	}
	Fl = Fj + lS<<3
	aeO = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Fm = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if Fm < 0 {
		goto xx
	}
	Fn = Fm >> 5
xy:
	*(*int32)(unsafe.Add(a, uint32(Fl))) = Fn
	*(*uint16)(unsafe.Add(a, uint32(fW)+14)) = uint16(lT)
	Fo = c + 8
	Fp = 0
	m.StepsLeft = d - 1
	aeP = Fn8749(m, Fo, fW+14, Fp, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Fl)+4)) = 26
	aeQ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lU = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if lU < Fp {
		goto xz
	}
	bB = lU >> 5
xA:
	if bB != 0 {
		goto xB
	}
xC:
	aeT = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < aeT {
		goto am
	}
	aeU = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if aeU&1 == 0 {
		goto am
	}
xq:
	lV = 7
dQ:
	*(*int32)(unsafe.Add(a, uint32(l0))) = lV
am:
	m.G0 = fW + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	aeV = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aeV&4 == 0 {
		goto bw
	}
	aeW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Ft = aeW - 4
	aeX = *(*int32)(unsafe.Add(a, uint32(Ft)))
	Fu = aeX - 1
	*(*int32)(unsafe.Add(a, uint32(Ft))) = Fu
	if Fu != 0 {
		goto bw
	}
	aeY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Fv = aeY - 4
	if Fv == 25542640 {
		goto bw
	}
	m.StepsLeft = d - 1
	Fn1062(m, Fv)
	a = m.M
	d = m.StepsLeft
bw:
	Fw = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Fw)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Fx = 0
	m.StepsLeft = d - 1
	aeZ = Fn8749(m, b, 25890804, Fx, Fw)
	a = m.M
	d = m.StepsLeft
	ae0 = m.G0
	f0 = ae0 - 16
	m.G0 = f0
	ae1 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Fx < ae1 {
		goto an
	}
	ae2 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < ae2 {
		l1 = 30
		goto dS
	}
	as = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ae3 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if as != ae3 {
		goto xD
	}
	if as != 0 {
		goto xE
	}
	f1 = 1024
xF:
	if 536870911 < uint32(f1) {
		goto xG
	}
	lW = f1 << 3
xH:
	if lW == 0 {
		goto xI
	}
	m.StepsLeft = d - 1
	Fy = Fn1061(m, lW)
	a = m.M
	d = m.StepsLeft
	if Fy == 0 {
		goto xJ
	}
	f2 = Fy
xK:
	f3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if as <= 0 {
		goto dT
	}
	Fz = as << 3
	if Fz == 0 {
		goto dT
	}
	base.MemoryCopy(m, f2, f3, Fz)
dT:
	FA = 0
	if base.B2i32(f3 == FA)|base.B2i32(f3 == 25542640) == FA {
		goto xL
	}
	FB = as
xM:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f1
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f2
	lX = FB
	FC = f2
xN:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = lX + 1
	ae6 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ae6 {
		goto an
	}
	ae7 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	FD = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if FD < 0 {
		goto xO
	}
	lY = FD >> 5
xP:
	if 65535 < lY {
		l1 = 8
		goto dS
	}
	FE = FC + lX<<3
	ae8 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	FF = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if FF < 0 {
		goto xQ
	}
	FG = FF >> 5
xR:
	*(*int32)(unsafe.Add(a, uint32(FE))) = FG
	*(*uint16)(unsafe.Add(a, uint32(f0)+14)) = uint16(lY)
	FH = c + 8
	FI = 0
	m.StepsLeft = d - 1
	ae9 = Fn8749(m, FH, f0+14, FI, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(FE)+4)) = 28
	afa = *(*int32)(unsafe.Add(a, uint32(b)+8))
	lZ = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if lZ < FI {
		goto xS
	}
	bC = lZ >> 5
xT:
	if bC != 0 {
		goto xU
	}
xV:
	afd = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < afd {
		goto an
	}
	afe = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if afe&1 == 0 {
		goto an
	}
xJ:
	l1 = 7
dS:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l1
an:
	m.G0 = f0 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	aff = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if aff&4 == 0 {
		goto bx
	}
	afg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	FM = afg - 4
	afh = *(*int32)(unsafe.Add(a, uint32(FM)))
	FN = afh - 1
	*(*int32)(unsafe.Add(a, uint32(FM))) = FN
	if FN != 0 {
		goto bx
	}
	afi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	FO = afi - 4
	if FO == 25542640 {
		goto bx
	}
	m.StepsLeft = d - 1
	Fn1062(m, FO)
	a = m.M
	d = m.StepsLeft
bx:
	FP = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(FP)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	FQ = 0
	m.StepsLeft = d - 1
	afj = Fn8749(m, b, 25890810, FQ, FP)
	a = m.M
	d = m.StepsLeft
	afk = m.G0
	f4 = afk - 16
	m.G0 = f4
	afl = *(*int32)(unsafe.Add(a, uint32(l0)))
	if FQ < afl {
		goto ao
	}
	afm = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < afm {
		l6 = 30
		goto dU
	}
	at = *(*int32)(unsafe.Add(a, uint32(c)+80))
	afn = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if at != afn {
		goto xW
	}
	if at != 0 {
		goto xX
	}
	f5 = 1024
xY:
	if 536870911 < uint32(f5) {
		goto xZ
	}
	l2 = f5 << 3
x0:
	if l2 == 0 {
		goto x1
	}
	m.StepsLeft = d - 1
	FR = Fn1061(m, l2)
	a = m.M
	d = m.StepsLeft
	if FR == 0 {
		goto x2
	}
	f6 = FR
x3:
	f7 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if at <= 0 {
		goto dV
	}
	FS = at << 3
	if FS == 0 {
		goto dV
	}
	base.MemoryCopy(m, f6, f7, FS)
dV:
	FT = 0
	if base.B2i32(f7 == FT)|base.B2i32(f7 == 25542640) == FT {
		goto x4
	}
	FU = at
x5:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f5
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = f6
	l3 = FU
	FV = f6
x6:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l3 + 1
	afq = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < afq {
		goto ao
	}
	afr = *(*int32)(unsafe.Add(a, uint32(b)+8))
	FW = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if FW < 0 {
		goto x7
	}
	l4 = FW >> 5
x8:
	if 65535 < l4 {
		l6 = 8
		goto dU
	}
	FX = FV + l3<<3
	afs = *(*int32)(unsafe.Add(a, uint32(c)+16))
	FY = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if FY < 0 {
		goto x9
	}
	FZ = FY >> 5
ya:
	*(*int32)(unsafe.Add(a, uint32(FX))) = FZ
	*(*uint16)(unsafe.Add(a, uint32(f4)+14)) = uint16(l4)
	F0 = c + 8
	F1 = 0
	m.StepsLeft = d - 1
	aft = Fn8749(m, F0, f4+14, F1, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(FX)+4)) = 39
	afu = *(*int32)(unsafe.Add(a, uint32(b)+8))
	l5 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if l5 < F1 {
		goto yb
	}
	bD = l5 >> 5
yc:
	if bD != 0 {
		goto yd
	}
ye:
	afx = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < afx {
		goto ao
	}
	afy = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if afy&1 == 0 {
		goto ao
	}
x2:
	l6 = 7
dU:
	*(*int32)(unsafe.Add(a, uint32(l0))) = l6
ao:
	m.G0 = f4 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	afz = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if afz&4 == 0 {
		goto by
	}
	afA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F5 = afA - 4
	afB = *(*int32)(unsafe.Add(a, uint32(F5)))
	F6 = afB - 1
	*(*int32)(unsafe.Add(a, uint32(F5))) = F6
	if F6 != 0 {
		goto by
	}
	afC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	F7 = afC - 4
	if F7 == 25542640 {
		goto by
	}
	m.StepsLeft = d - 1
	Fn1062(m, F7)
	a = m.M
	d = m.StepsLeft
by:
	F8 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(F8)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	F9 = 0
	m.StepsLeft = d - 1
	afD = Fn8749(m, b, 25890816, F9, F8)
	a = m.M
	d = m.StepsLeft
	afE = m.G0
	f8 = afE - 16
	m.G0 = f8
	afF = *(*int32)(unsafe.Add(a, uint32(l0)))
	if F9 < afF {
		goto ap
	}
	afG = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < afG {
		mb = 30
		goto dW
	}
	au = *(*int32)(unsafe.Add(a, uint32(c)+80))
	afH = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if au != afH {
		goto yf
	}
	if au != 0 {
		goto yg
	}
	f9 = 1024
yh:
	if 536870911 < uint32(f9) {
		goto yi
	}
	l7 = f9 << 3
yj:
	if l7 == 0 {
		goto yk
	}
	m.StepsLeft = d - 1
	Ga = Fn1061(m, l7)
	a = m.M
	d = m.StepsLeft
	if Ga == 0 {
		goto yl
	}
	ga = Ga
ym:
	gb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if au <= 0 {
		goto dX
	}
	Gb = au << 3
	if Gb == 0 {
		goto dX
	}
	base.MemoryCopy(m, ga, gb, Gb)
dX:
	Gc = 0
	if base.B2i32(gb == Gc)|base.B2i32(gb == 25542640) == Gc {
		goto yn
	}
	Gd = au
yo:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = f9
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ga
	l8 = Gd
	Ge = ga
yp:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = l8 + 1
	afK = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < afK {
		goto ap
	}
	afL = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Gf = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if Gf < 0 {
		goto yq
	}
	l9 = Gf >> 5
yr:
	if 65535 < l9 {
		mb = 8
		goto dW
	}
	Gg = Ge + l8<<3
	afM = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Gh = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if Gh < 0 {
		goto ys
	}
	Gi = Gh >> 5
yt:
	*(*int32)(unsafe.Add(a, uint32(Gg))) = Gi
	*(*uint16)(unsafe.Add(a, uint32(f8)+14)) = uint16(l9)
	Gj = c + 8
	Gk = 0
	m.StepsLeft = d - 1
	afN = Fn8749(m, Gj, f8+14, Gk, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Gg)+4)) = 40
	afO = *(*int32)(unsafe.Add(a, uint32(b)+8))
	ma = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if ma < Gk {
		goto yu
	}
	bE = ma >> 5
yv:
	if bE != 0 {
		goto yw
	}
yx:
	afR = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < afR {
		goto ap
	}
	afS = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if afS&1 == 0 {
		goto ap
	}
yl:
	mb = 7
dW:
	*(*int32)(unsafe.Add(a, uint32(l0))) = mb
ap:
	m.G0 = f8 + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	afT = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if afT&4 == 0 {
		goto bz
	}
	afU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Go = afU - 4
	afV = *(*int32)(unsafe.Add(a, uint32(Go)))
	Gp = afV - 1
	*(*int32)(unsafe.Add(a, uint32(Go))) = Gp
	if Gp != 0 {
		goto bz
	}
	afW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Gq = afW - 4
	if Gq == 25542640 {
		goto bz
	}
	m.StepsLeft = d - 1
	Fn1062(m, Gq)
	a = m.M
	d = m.StepsLeft
bz:
	Gr = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Gr)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Gs = 0
	m.StepsLeft = d - 1
	afX = Fn8749(m, b, 25890822, Gs, Gr)
	a = m.M
	d = m.StepsLeft
	afY = m.G0
	gc = afY - 16
	m.G0 = gc
	afZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Gs < afZ {
		goto aq
	}
	af0 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < af0 {
		mg = 30
		goto dY
	}
	av = *(*int32)(unsafe.Add(a, uint32(c)+80))
	af1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if av != af1 {
		goto yy
	}
	if av != 0 {
		goto yz
	}
	gd = 1024
yA:
	if 536870911 < uint32(gd) {
		goto yB
	}
	mc = gd << 3
yC:
	if mc == 0 {
		goto yD
	}
	m.StepsLeft = d - 1
	Gt = Fn1061(m, mc)
	a = m.M
	d = m.StepsLeft
	if Gt == 0 {
		goto yE
	}
	ge = Gt
yF:
	gf = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if av <= 0 {
		goto dZ
	}
	Gu = av << 3
	if Gu == 0 {
		goto dZ
	}
	base.MemoryCopy(m, ge, gf, Gu)
dZ:
	Gv = 0
	if base.B2i32(gf == Gv)|base.B2i32(gf == 25542640) == Gv {
		goto yG
	}
	Gw = av
yH:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gd
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = ge
	md = Gw
	Gx = ge
yI:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = md + 1
	af4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < af4 {
		goto aq
	}
	af5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Gy = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if Gy < 0 {
		goto yJ
	}
	me = Gy >> 5
yK:
	if 65535 < me {
		mg = 8
		goto dY
	}
	Gz = Gx + md<<3
	af6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	GA = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if GA < 0 {
		goto yL
	}
	GB = GA >> 5
yM:
	*(*int32)(unsafe.Add(a, uint32(Gz))) = GB
	*(*uint16)(unsafe.Add(a, uint32(gc)+14)) = uint16(me)
	GC = c + 8
	GD = 0
	m.StepsLeft = d - 1
	af7 = Fn8749(m, GC, gc+14, GD, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Gz)+4)) = 41
	af8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mf = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if mf < GD {
		goto yN
	}
	bF = mf >> 5
yO:
	if bF != 0 {
		goto yP
	}
yQ:
	agb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < agb {
		goto aq
	}
	agc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if agc&1 == 0 {
		goto aq
	}
yE:
	mg = 7
dY:
	*(*int32)(unsafe.Add(a, uint32(l0))) = mg
aq:
	m.G0 = gc + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	agd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if agd&4 == 0 {
		goto bA
	}
	age = *(*int32)(unsafe.Add(a, uint32(b)+16))
	GH = age - 4
	agf = *(*int32)(unsafe.Add(a, uint32(GH)))
	GI = agf - 1
	*(*int32)(unsafe.Add(a, uint32(GH))) = GI
	if GI != 0 {
		goto bA
	}
	agg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	GJ = agg - 4
	if GJ == 25542640 {
		goto bA
	}
	m.StepsLeft = d - 1
	Fn1062(m, GJ)
	a = m.M
	d = m.StepsLeft
bA:
	agh = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(agh)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	GK = 0
	m.StepsLeft = d - 1
	agi = Fn8749(m, b, 25890828, GK, 3)
	a = m.M
	d = m.StepsLeft
	agj = m.G0
	gg = agj - 16
	m.G0 = gg
	agk = *(*int32)(unsafe.Add(a, uint32(l0)))
	if GK < agk {
		goto ar
	}
	agl = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < agl {
		ml = 30
		goto d0
	}
	aw = *(*int32)(unsafe.Add(a, uint32(c)+80))
	agm = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aw != agm {
		goto yR
	}
	if aw != 0 {
		goto yS
	}
	gh = 1024
yT:
	if 536870911 < uint32(gh) {
		goto yU
	}
	mh = gh << 3
yV:
	if mh == 0 {
		goto yW
	}
	m.StepsLeft = d - 1
	GL = Fn1061(m, mh)
	a = m.M
	d = m.StepsLeft
	if GL == 0 {
		goto yX
	}
	gi = GL
yY:
	gj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aw <= 0 {
		goto d1
	}
	GM = aw << 3
	if GM == 0 {
		goto d1
	}
	base.MemoryCopy(m, gi, gj, GM)
d1:
	GN = 0
	if base.B2i32(gj == GN)|base.B2i32(gj == 25542640) == GN {
		goto yZ
	}
	GO = aw
y0:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gh
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gi
	mi = GO
	GP = gi
y1:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mi + 1
	agp = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < agp {
		goto ar
	}
	agq = *(*int32)(unsafe.Add(a, uint32(b)+8))
	GQ = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if GQ < 0 {
		goto y2
	}
	mj = GQ >> 5
y3:
	if 65535 < mj {
		ml = 8
		goto d0
	}
	GR = GP + mi<<3
	agr = *(*int32)(unsafe.Add(a, uint32(c)+16))
	GS = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if GS < 0 {
		goto y4
	}
	GT = GS >> 5
y5:
	*(*int32)(unsafe.Add(a, uint32(GR))) = GT
	*(*uint16)(unsafe.Add(a, uint32(gg)+14)) = uint16(mj)
	GU = c + 8
	GV = 0
	m.StepsLeft = d - 1
	ags = Fn8749(m, GU, gg+14, GV, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(GR)+4)) = 42
	agt = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mk = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if mk < GV {
		goto y6
	}
	bG = mk >> 5
y7:
	if bG != 0 {
		goto y8
	}
y9:
	agw = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < agw {
		goto ar
	}
	agx = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if agx&1 == 0 {
		goto ar
	}
yX:
	ml = 7
d0:
	*(*int32)(unsafe.Add(a, uint32(l0))) = ml
ar:
	m.G0 = gg + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	agy = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if agy&4 == 0 {
		goto bB
	}
	agz = *(*int32)(unsafe.Add(a, uint32(b)+16))
	GZ = agz - 4
	agA = *(*int32)(unsafe.Add(a, uint32(GZ)))
	G1 = agA - 1
	*(*int32)(unsafe.Add(a, uint32(GZ))) = G1
	if G1 != 0 {
		goto bB
	}
	agB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	G2 = agB - 4
	if G2 == 25542640 {
		goto bB
	}
	m.StepsLeft = d - 1
	Fn1062(m, G2)
	a = m.M
	d = m.StepsLeft
bB:
	G3 = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(G3)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	G4 = 0
	m.StepsLeft = d - 1
	agC = Fn8749(m, b, 25890836, G4, G3)
	a = m.M
	d = m.StepsLeft
	agD = m.G0
	gk = agD - 16
	m.G0 = gk
	agE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if G4 < agE {
		goto as
	}
	agF = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < agF {
		mq = 30
		goto d2
	}
	ax = *(*int32)(unsafe.Add(a, uint32(c)+80))
	agG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ax != agG {
		goto za
	}
	if ax != 0 {
		goto zb
	}
	gl = 1024
zc:
	if 536870911 < uint32(gl) {
		goto zd
	}
	mm = gl << 3
ze:
	if mm == 0 {
		goto zf
	}
	m.StepsLeft = d - 1
	G5 = Fn1061(m, mm)
	a = m.M
	d = m.StepsLeft
	if G5 == 0 {
		goto zg
	}
	gm = G5
zh:
	gn = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ax <= 0 {
		goto d3
	}
	G6 = ax << 3
	if G6 == 0 {
		goto d3
	}
	base.MemoryCopy(m, gm, gn, G6)
d3:
	G7 = 0
	if base.B2i32(gn == G7)|base.B2i32(gn == 25542640) == G7 {
		goto zi
	}
	G8 = ax
zj:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gl
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gm
	mn = G8
	G9 = gm
zk:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mn + 1
	agJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < agJ {
		goto as
	}
	agK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Ha = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if Ha < 0 {
		goto zl
	}
	mo = Ha >> 5
zm:
	if 65535 < mo {
		mq = 8
		goto d2
	}
	Hb = G9 + mn<<3
	agL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Hc = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if Hc < 0 {
		goto zn
	}
	Hd = Hc >> 5
zo:
	*(*int32)(unsafe.Add(a, uint32(Hb))) = Hd
	*(*uint16)(unsafe.Add(a, uint32(gk)+14)) = uint16(mo)
	He = c + 8
	Hf = 0
	m.StepsLeft = d - 1
	agM = Fn8749(m, He, gk+14, Hf, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Hb)+4)) = 43
	agN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mp = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if mp < Hf {
		goto zp
	}
	bH = mp >> 5
zq:
	if bH != 0 {
		goto zr
	}
zs:
	agQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < agQ {
		goto as
	}
	agR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if agR&1 == 0 {
		goto as
	}
zg:
	mq = 7
d2:
	*(*int32)(unsafe.Add(a, uint32(l0))) = mq
as:
	m.G0 = gk + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	agS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if agS&4 == 0 {
		goto bC
	}
	agT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Hj = agT - 4
	agU = *(*int32)(unsafe.Add(a, uint32(Hj)))
	Hk = agU - 1
	*(*int32)(unsafe.Add(a, uint32(Hj))) = Hk
	if Hk != 0 {
		goto bC
	}
	agV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Hl = agV - 4
	if Hl == 25542640 {
		goto bC
	}
	m.StepsLeft = d - 1
	Fn1062(m, Hl)
	a = m.M
	d = m.StepsLeft
bC:
	agW = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(agW)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	Hm = 0
	m.StepsLeft = d - 1
	agX = Fn8749(m, b, 25890842, Hm, 3)
	a = m.M
	d = m.StepsLeft
	agY = m.G0
	gp = agY - 16
	m.G0 = gp
	agZ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Hm < agZ {
		goto at
	}
	ag0 = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < ag0 {
		mv = 30
		goto d4
	}
	ay = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ag1 = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if ay != ag1 {
		goto zt
	}
	if ay != 0 {
		goto zu
	}
	gq = 1024
zv:
	if 536870911 < uint32(gq) {
		goto zw
	}
	mr = gq << 3
zx:
	if mr == 0 {
		goto zy
	}
	m.StepsLeft = d - 1
	Hn = Fn1061(m, mr)
	a = m.M
	d = m.StepsLeft
	if Hn == 0 {
		goto zz
	}
	gr = Hn
zA:
	gs = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if ay <= 0 {
		goto d5
	}
	Ho = ay << 3
	if Ho == 0 {
		goto d5
	}
	base.MemoryCopy(m, gr, gs, Ho)
d5:
	Hp = 0
	if base.B2i32(gs == Hp)|base.B2i32(gs == 25542640) == Hp {
		goto zB
	}
	Hq = ay
zC:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gq
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gr
	ms = Hq
	Hr = gr
zD:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = ms + 1
	ag4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ag4 {
		goto at
	}
	ag5 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	Hs = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if Hs < 0 {
		goto zE
	}
	mt = Hs >> 5
zF:
	if 65535 < mt {
		mv = 8
		goto d4
	}
	Ht = Hr + ms<<3
	ag6 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	Hu = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if Hu < 0 {
		goto zG
	}
	Hv = Hu >> 5
zH:
	*(*int32)(unsafe.Add(a, uint32(Ht))) = Hv
	*(*uint16)(unsafe.Add(a, uint32(gp)+14)) = uint16(mt)
	Hw = c + 8
	Hx = 0
	m.StepsLeft = d - 1
	ag7 = Fn8749(m, Hw, gp+14, Hx, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(Ht)+4)) = 44
	ag8 = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mu = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if mu < Hx {
		goto zI
	}
	bI = mu >> 5
zJ:
	if bI != 0 {
		goto zK
	}
zL:
	ahb = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ahb {
		goto at
	}
	ahc = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ahc&1 == 0 {
		goto at
	}
zz:
	mv = 7
d4:
	*(*int32)(unsafe.Add(a, uint32(l0))) = mv
at:
	m.G0 = gp + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	ahd = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ahd&4 == 0 {
		goto bD
	}
	ahe = *(*int32)(unsafe.Add(a, uint32(b)+16))
	HB = ahe - 4
	ahf = *(*int32)(unsafe.Add(a, uint32(HB)))
	HC = ahf - 1
	*(*int32)(unsafe.Add(a, uint32(HB))) = HC
	if HC != 0 {
		goto bD
	}
	ahg = *(*int32)(unsafe.Add(a, uint32(b)+16))
	HD = ahg - 4
	if HD == 25542640 {
		goto bD
	}
	m.StepsLeft = d - 1
	Fn1062(m, HD)
	a = m.M
	d = m.StepsLeft
bD:
	HE = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(HE)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	HF = 0
	m.StepsLeft = d - 1
	ahh = Fn8749(m, b, 25890850, HF, HE)
	a = m.M
	d = m.StepsLeft
	ahi = m.G0
	gt = ahi - 16
	m.G0 = gt
	ahj = *(*int32)(unsafe.Add(a, uint32(l0)))
	if HF < ahj {
		goto au
	}
	ahk = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < ahk {
		mA = 30
		goto d6
	}
	az = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ahl = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if az != ahl {
		goto zM
	}
	if az != 0 {
		goto zN
	}
	gu = 1024
zO:
	if 536870911 < uint32(gu) {
		goto zP
	}
	mw = gu << 3
zQ:
	if mw == 0 {
		goto zR
	}
	m.StepsLeft = d - 1
	HG = Fn1061(m, mw)
	a = m.M
	d = m.StepsLeft
	if HG == 0 {
		goto zS
	}
	gv = HG
zT:
	gw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if az <= 0 {
		goto d7
	}
	HH = az << 3
	if HH == 0 {
		goto d7
	}
	base.MemoryCopy(m, gv, gw, HH)
d7:
	HI = 0
	if base.B2i32(gw == HI)|base.B2i32(gw == 25542640) == HI {
		goto zU
	}
	HJ = az
zV:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gu
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gv
	mx = HJ
	HK = gv
zW:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mx + 1
	aho = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < aho {
		goto au
	}
	ahp = *(*int32)(unsafe.Add(a, uint32(b)+8))
	HL = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if HL < 0 {
		goto zX
	}
	my = HL >> 5
zY:
	if 65535 < my {
		mA = 8
		goto d6
	}
	HM = HK + mx<<3
	ahq = *(*int32)(unsafe.Add(a, uint32(c)+16))
	HN = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if HN < 0 {
		goto zZ
	}
	HO = HN >> 5
z0:
	*(*int32)(unsafe.Add(a, uint32(HM))) = HO
	*(*uint16)(unsafe.Add(a, uint32(gt)+14)) = uint16(my)
	HP = c + 8
	HQ = 0
	m.StepsLeft = d - 1
	ahr = Fn8749(m, HP, gt+14, HQ, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(HM)+4)) = 45
	ahs = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mz = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if mz < HQ {
		goto z1
	}
	bJ = mz >> 5
z2:
	if bJ != 0 {
		goto z3
	}
z4:
	ahv = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ahv {
		goto au
	}
	ahw = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ahw&1 == 0 {
		goto au
	}
zS:
	mA = 7
d6:
	*(*int32)(unsafe.Add(a, uint32(l0))) = mA
au:
	m.G0 = gt + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	ahx = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ahx&4 == 0 {
		goto bE
	}
	ahy = *(*int32)(unsafe.Add(a, uint32(b)+16))
	HU = ahy - 4
	ahz = *(*int32)(unsafe.Add(a, uint32(HU)))
	HV = ahz - 1
	*(*int32)(unsafe.Add(a, uint32(HU))) = HV
	if HV != 0 {
		goto bE
	}
	ahA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	HW = ahA - 4
	if HW == 25542640 {
		goto bE
	}
	m.StepsLeft = d - 1
	Fn1062(m, HW)
	a = m.M
	d = m.StepsLeft
bE:
	ahB = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ahB)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	HX = 0
	m.StepsLeft = d - 1
	ahC = Fn8749(m, b, 25890856, HX, 3)
	a = m.M
	d = m.StepsLeft
	ahD = m.G0
	gx = ahD - 16
	m.G0 = gx
	ahE = *(*int32)(unsafe.Add(a, uint32(l0)))
	if HX < ahE {
		goto av
	}
	ahF = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if 0 < ahF {
		mF = 30
		goto d8
	}
	aA = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ahG = *(*int32)(unsafe.Add(a, uint32(c)+76))
	if aA != ahG {
		goto z5
	}
	if aA != 0 {
		goto z6
	}
	gy = 1024
z7:
	if 536870911 < uint32(gy) {
		goto z8
	}
	mB = gy << 3
z9:
	if mB == 0 {
		goto Aa
	}
	m.StepsLeft = d - 1
	HY = Fn1061(m, mB)
	a = m.M
	d = m.StepsLeft
	if HY == 0 {
		goto Ab
	}
	gz = HY
Ac:
	gA = *(*int32)(unsafe.Add(a, uint32(c)+72))
	if aA <= 0 {
		goto d9
	}
	HZ = aA << 3
	if HZ == 0 {
		goto d9
	}
	base.MemoryCopy(m, gz, gA, HZ)
d9:
	H0 = 0
	if base.B2i32(gA == H0)|base.B2i32(gA == 25542640) == H0 {
		goto Ad
	}
	H1 = aA
Ae:
	*(*int32)(unsafe.Add(a, uint32(c)+76)) = gy
	*(*int32)(unsafe.Add(a, uint32(c)+72)) = gz
	mC = H1
	H2 = gz
Af:
	*(*int32)(unsafe.Add(a, uint32(c)+80)) = mC + 1
	ahJ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ahJ {
		goto av
	}
	ahK = *(*int32)(unsafe.Add(a, uint32(b)+8))
	H3 = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if H3 < 0 {
		goto Ag
	}
	mD = H3 >> 5
Ah:
	if 65535 < mD {
		mF = 8
		goto d8
	}
	H4 = H2 + mC<<3
	ahL = *(*int32)(unsafe.Add(a, uint32(c)+16))
	H5 = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if H5 < 0 {
		goto Ai
	}
	H6 = H5 >> 5
Aj:
	*(*int32)(unsafe.Add(a, uint32(H4))) = H6
	*(*uint16)(unsafe.Add(a, uint32(gx)+14)) = uint16(mD)
	H7 = c + 8
	H8 = 0
	m.StepsLeft = d - 1
	ahM = Fn8749(m, H7, gx+14, H8, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(H4)+4)) = 46
	ahN = *(*int32)(unsafe.Add(a, uint32(b)+8))
	mE = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if mE < H8 {
		goto Ak
	}
	bK = mE >> 5
Al:
	if bK != 0 {
		goto Am
	}
An:
	ahQ = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ahQ {
		goto av
	}
	ahR = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ahR&1 == 0 {
		goto av
	}
Ab:
	mF = 7
d8:
	*(*int32)(unsafe.Add(a, uint32(l0))) = mF
av:
	m.G0 = gx + 16
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	ahS = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ahS&4 == 0 {
		goto bF
	}
	ahT = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Ic = ahT - 4
	ahU = *(*int32)(unsafe.Add(a, uint32(Ic)))
	Id = ahU - 1
	*(*int32)(unsafe.Add(a, uint32(Ic))) = Id
	if Id != 0 {
		goto bF
	}
	ahV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Ie = ahV - 4
	if Ie == 25542640 {
		goto bF
	}
	m.StepsLeft = d - 1
	Fn1062(m, Ie)
	a = m.M
	d = m.StepsLeft
bF:
	ahW = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ahW {
		goto b
	}
	ahX = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(ahX)
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	ahY = m.G0
	bN = ahY - 16
	m.G0 = bN
	ahZ = m.G0
	e = ahZ - 144
	m.G0 = e
	ah0 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < ah0 {
		goto a
	}
	ah1 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	If = 0
	Ig = *(*int32)(unsafe.Add(a, uint32(c)+92))
	if If < Ig {
		goto Ao
	}
	Ih = If
Ap:
	if Ih != 0 {
		goto a
	}
	if Ig == 0 {
		goto Aq
	}
Ar:
	*(*int32)(unsafe.Add(a, uint32(c)+92)) = 0
	m0 = 1024
	I0 = *(*int32)(unsafe.Add(a, uint32(c)+16))
	if I0 <= m0 {
		goto As
	}
	I1 = I0
At:
	aiv = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if 0 <= aiv {
		goto Au
	}
	gG = I1
Av:
	aiw = *(*int32)(unsafe.Add(a, uint32(c)+88))
	if aiw < gG {
		goto Aw
	}
Ax:
	aix = *(*int32)(unsafe.Add(a, uint32(c)+80))
	I4 = 0
	m.StepsLeft = d - 1
	aiy = Fn9610(m, c, I4, aix, I4)
	a = m.M
	d = m.StepsLeft
	aiz = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if aiz != 0 {
		goto a
	}
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
a:
	m.G0 = e + 144
	aiI = *(*int32)(unsafe.Add(a, uint32(l0)))
	if aiI <= 0 {
		goto Ay
	}
Az:
	m.G0 = bN + 16
	aiY = *(*int32)(unsafe.Add(a, uint32(l0)))
	if 0 < aiY {
		goto ea
	}
	aiZ = *(*int32)(unsafe.Add(a, uint32(b)+8))
	gL = int32(*(*int16)(unsafe.Add(a, uint32(b)+4)))
	if gL < 0 {
		goto AA
	}
	Jp = gL >> 5
AB:
	gM = Jp << 1
	if gM != 0 {
		goto AC
	}
	m2 = 25542640
AD:
	*(*int32)(unsafe.Add(a, _consts[27])) = m2
	if gL&17 != 0 {
		m3 = 0
		goto eb
	}
	if gL&2 != 0 {
		m3 = b + 6
		goto eb
	}
	ai1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	m3 = ai1
eb:
	if gM == 0 {
		goto ea
	}
	base.MemoryCopy(m, m2, m3, gM)
ea:
	*(*int32)(unsafe.Add(a, uint32(b))) = 25837860
	ai2 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+4)))
	if ai2&4 == 0 {
		goto b
	}
	ai3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Jq = ai3 - 4
	ai4 = *(*int32)(unsafe.Add(a, uint32(Jq)))
	Jr = ai4 - 1
	*(*int32)(unsafe.Add(a, uint32(Jq))) = Jr
	if Jr != 0 {
		goto b
	}
	ai5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Js = ai5 - 4
	if Js == 25542640 {
		goto b
	}
	m.StepsLeft = d - 1
	Fn1062(m, Js)
	a = m.M
	d = m.StepsLeft
b:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25891000
	m4 = *(*int32)(unsafe.Add(a, uint32(b)+136))
	Jt = 0
	if base.B2i32(m4 == Jt)|base.B2i32(m4 == 25542640) == Jt {
		goto AE
	}
AF:
	Ju = *(*int32)(unsafe.Add(a, uint32(b)+148))
	if Ju != 25542640 {
		goto AG
	}
AH:
	*(*int32)(unsafe.Add(a, uint32(b)+72)) = 25837860
	ai6 = int32(*(*uint8)(unsafe.Add(a, uint32(b)+76)))
	if ai6&4 == 0 {
		goto bG
	}
	ai7 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Jv = ai7 - 4
	ai8 = *(*int32)(unsafe.Add(a, uint32(Jv)))
	Jw = ai8 - 1
	*(*int32)(unsafe.Add(a, uint32(Jv))) = Jw
	if Jw != 0 {
		goto bG
	}
	ai9 = *(*int32)(unsafe.Add(a, uint32(b)+88))
	Jx = ai9 - 4
	if Jx == 25542640 {
		goto bG
	}
	m.StepsLeft = d - 1
	Fn1062(m, Jx)
	a = m.M
	d = m.StepsLeft
bG:
	*(*int32)(unsafe.Add(a, uint32(b)+64)) = 25883640
	aja = *(*int32)(unsafe.Add(a, uint32(b)+68))
	m.StepsLeft = d - 1
	Fn8591(m, aja)
	a = m.M
	d = m.StepsLeft
	m.G0 = b + 160
	m.StepsLeft = d
	return
ei:
	JH = *(*int32)(unsafe.Add(a, uint32(c)+72))
	gP = f
	nb = JH
	goto es
ej:
	bX = f << 2
	goto ek
el:
	gO = -1
	goto em
en:
	bY = 25542640
	goto ep
eq:
	m.StepsLeft = d - 1
	Fn1062(m, bZ)
	a = m.M
	d = m.StepsLeft
	JI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	na = JI
	goto er
et:
	gQ = JK
	goto eu
ev:
	nf = JL
	goto ew
ex:
	aB = JN
	goto ey
ez:
	JO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if gR&2 != 0 {
		goto AI
	}
	ni = JO
AJ:
	nj = 0
	if nj < aB {
		goto AK
	}
	nk = nj
AL:
	m.StepsLeft = d - 1
	JP = Fn8749(m, ng, ni, aB>>31&aB, nk)
	a = m.M
	d = m.StepsLeft
	goto eA
AI:
	ni = b + 6
	goto AJ
AK:
	nk = aB
	goto AL
eB:
	J2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	gU = g
	nt = J2
	goto eL
eC:
	b1 = g << 2
	goto eD
eE:
	gT = -1
	goto eF
eG:
	b2 = 25542640
	goto eI
eJ:
	m.StepsLeft = d - 1
	Fn1062(m, b3)
	a = m.M
	d = m.StepsLeft
	J3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ns = J3
	goto eK
eM:
	gV = J5
	goto eN
eO:
	nx = J6
	goto eP
eQ:
	aC = J8
	goto eR
eS:
	J9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if gW&2 != 0 {
		goto AM
	}
	nA = J9
AN:
	nB = 0
	if nB < aC {
		goto AO
	}
	nC = nB
AP:
	m.StepsLeft = d - 1
	Ka = Fn8749(m, ny, nA, aC>>31&aC, nC)
	a = m.M
	d = m.StepsLeft
	goto eT
AM:
	nA = b + 6
	goto AN
AO:
	nC = aC
	goto AP
eU:
	Km = *(*int32)(unsafe.Add(a, uint32(c)+72))
	gZ = h
	nM = Km
	goto e4
eV:
	b5 = h << 2
	goto eW
eX:
	gY = -1
	goto eY
eZ:
	b6 = 25542640
	goto e1
e2:
	m.StepsLeft = d - 1
	Fn1062(m, b7)
	a = m.M
	d = m.StepsLeft
	Kn = *(*int32)(unsafe.Add(a, uint32(c)+80))
	nL = Kn
	goto e3
e5:
	g0 = Kp
	goto e6
e7:
	nQ = Kq
	goto e8
e9:
	aD = Ks
	goto fa
fb:
	Kt = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g1&2 != 0 {
		goto AQ
	}
	nT = Kt
AR:
	nU = 0
	if nU < aD {
		goto AS
	}
	nV = nU
AT:
	m.StepsLeft = d - 1
	Ku = Fn8749(m, nR, nT, aD>>31&aD, nV)
	a = m.M
	d = m.StepsLeft
	goto fc
AQ:
	nT = b + 6
	goto AR
AS:
	nV = aD
	goto AT
fd:
	KH = *(*int32)(unsafe.Add(a, uint32(c)+72))
	g4 = i
	n4 = KH
	goto fn
fe:
	b9 = i << 2
	goto ff
fg:
	g3 = -1
	goto fh
fi:
	ca = 25542640
	goto fk
fl:
	m.StepsLeft = d - 1
	Fn1062(m, cb)
	a = m.M
	d = m.StepsLeft
	KI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	n3 = KI
	goto fm
fo:
	g5 = KK
	goto fp
fq:
	n8 = KL
	goto fr
fs:
	aE = KN
	goto ft
fu:
	KO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if g6&2 != 0 {
		goto AU
	}
	ob = KO
AV:
	oc = 0
	if oc < aE {
		goto AW
	}
	od = oc
AX:
	m.StepsLeft = d - 1
	KP = Fn8749(m, n9, ob, aE>>31&aE, od)
	a = m.M
	d = m.StepsLeft
	goto fv
AU:
	ob = b + 6
	goto AV
AW:
	od = aE
	goto AX
fw:
	K2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	g9 = j
	om = K2
	goto fG
fx:
	cd = j << 2
	goto fy
fz:
	g8 = -1
	goto fA
fB:
	ce = 25542640
	goto fD
fE:
	m.StepsLeft = d - 1
	Fn1062(m, cf)
	a = m.M
	d = m.StepsLeft
	K3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ol = K3
	goto fF
fH:
	ha = K5
	goto fI
fJ:
	oq = K6
	goto fK
fL:
	aF = K8
	goto fM
fN:
	K9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hb&2 != 0 {
		goto AY
	}
	ot = K9
AZ:
	ou = 0
	if ou < aF {
		goto A0
	}
	ov = ou
A1:
	m.StepsLeft = d - 1
	La = Fn8749(m, or, ot, aF>>31&aF, ov)
	a = m.M
	d = m.StepsLeft
	goto fO
AY:
	ot = b + 6
	goto AZ
A0:
	ov = aF
	goto A1
fP:
	Ln = *(*int32)(unsafe.Add(a, uint32(c)+72))
	he = k
	oE = Ln
	goto fZ
fQ:
	ch = k << 2
	goto fR
fS:
	hd = -1
	goto fT
fU:
	ci = 25542640
	goto fW
fX:
	m.StepsLeft = d - 1
	Fn1062(m, cj)
	a = m.M
	d = m.StepsLeft
	Lo = *(*int32)(unsafe.Add(a, uint32(c)+80))
	oD = Lo
	goto fY
f0:
	hf = Lq
	goto f1
f2:
	oI = Lr
	goto f3
f4:
	aG = Lt
	goto f5
f6:
	Lu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hg&2 != 0 {
		goto A2
	}
	oL = Lu
A3:
	oM = 0
	if oM < aG {
		goto A4
	}
	oN = oM
A5:
	m.StepsLeft = d - 1
	Lv = Fn8749(m, oJ, oL, aG>>31&aG, oN)
	a = m.M
	d = m.StepsLeft
	goto f7
A2:
	oL = b + 6
	goto A3
A4:
	oN = aG
	goto A5
f8:
	LI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	hj = l
	oW = LI
	goto gi
f9:
	cl = l << 2
	goto ga
gb:
	hi = -1
	goto gc
gd:
	cm = 25542640
	goto gf
gg:
	m.StepsLeft = d - 1
	Fn1062(m, cn)
	a = m.M
	d = m.StepsLeft
	LJ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	oV = LJ
	goto gh
gj:
	hk = LL
	goto gk
gl:
	o0 = LM
	goto gm
gn:
	aH = LO
	goto gp
gq:
	LP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hl&2 != 0 {
		goto A6
	}
	o3 = LP
A7:
	o4 = 0
	if o4 < aH {
		goto A8
	}
	o5 = o4
A9:
	m.StepsLeft = d - 1
	LQ = Fn8749(m, o1, o3, aH>>31&aH, o5)
	a = m.M
	d = m.StepsLeft
	goto gr
A6:
	o3 = b + 6
	goto A7
A8:
	o5 = aH
	goto A9
gs:
	L5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ho = n
	pe = L5
	goto gC
gt:
	cp = n << 2
	goto gu
gv:
	hn = -1
	goto gw
gx:
	cq = 25542640
	goto gz
gA:
	m.StepsLeft = d - 1
	Fn1062(m, cr)
	a = m.M
	d = m.StepsLeft
	L7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	pd = L7
	goto gB
gD:
	hp = Mb
	goto gE
gF:
	pi = Mc
	goto gG
gH:
	aI = Me
	goto gI
gJ:
	Mf = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hq&2 != 0 {
		goto Ba
	}
	pl = Mf
Bb:
	pm = 0
	if pm < aI {
		goto Bc
	}
	pn = pm
Bd:
	m.StepsLeft = d - 1
	Mg = Fn8749(m, pj, pl, aI>>31&aI, pn)
	a = m.M
	d = m.StepsLeft
	goto gK
Ba:
	pl = b + 6
	goto Bb
Bc:
	pn = aI
	goto Bd
gL:
	Mt = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ht = o
	pw = Mt
	goto gV
gM:
	ct = o << 2
	goto gN
gO:
	hs = -1
	goto gP
gQ:
	cu = 25542640
	goto gS
gT:
	m.StepsLeft = d - 1
	Fn1062(m, cv)
	a = m.M
	d = m.StepsLeft
	Mu = *(*int32)(unsafe.Add(a, uint32(c)+80))
	pv = Mu
	goto gU
gW:
	hu = Mw
	goto gX
gY:
	pA = Mx
	goto gZ
g0:
	aJ = Mz
	goto g1
g2:
	MA = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hv&2 != 0 {
		goto Be
	}
	pD = MA
Bf:
	pE = 0
	if pE < aJ {
		goto Bg
	}
	pF = pE
Bh:
	m.StepsLeft = d - 1
	MB = Fn8749(m, pB, pD, aJ>>31&aJ, pF)
	a = m.M
	d = m.StepsLeft
	goto g3
Be:
	pD = b + 6
	goto Bf
Bg:
	pF = aJ
	goto Bh
g4:
	MO = *(*int32)(unsafe.Add(a, uint32(c)+72))
	hy = p
	pO = MO
	goto he
g5:
	cx = p << 2
	goto g6
g7:
	hx = -1
	goto g8
g9:
	cy = 25542640
	goto hb
hc:
	m.StepsLeft = d - 1
	Fn1062(m, cz)
	a = m.M
	d = m.StepsLeft
	MP = *(*int32)(unsafe.Add(a, uint32(c)+80))
	pN = MP
	goto hd
hf:
	hz = MR
	goto hg
hh:
	pS = MS
	goto hi
hj:
	aK = MU
	goto hk
hl:
	MV = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hA&2 != 0 {
		goto Bi
	}
	pV = MV
Bj:
	pW = 0
	if pW < aK {
		goto Bk
	}
	pX = pW
Bl:
	m.StepsLeft = d - 1
	MW = Fn8749(m, pT, pV, aK>>31&aK, pX)
	a = m.M
	d = m.StepsLeft
	goto hm
Bi:
	pV = b + 6
	goto Bj
Bk:
	pX = aK
	goto Bl
hn:
	M9 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	hD = q
	p6 = M9
	goto hx
ho:
	cB = q << 2
	goto hp
hq:
	hC = -1
	goto hr
hs:
	cC = 25542640
	goto hu
hv:
	m.StepsLeft = d - 1
	Fn1062(m, cD)
	a = m.M
	d = m.StepsLeft
	Na = *(*int32)(unsafe.Add(a, uint32(c)+80))
	p5 = Na
	goto hw
hy:
	hE = Nc
	goto hz
hA:
	qa = Nd
	goto hB
hC:
	aL = Nf
	goto hD
hE:
	Ng = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hF&2 != 0 {
		goto Bm
	}
	qd = Ng
Bn:
	qe = 0
	if qe < aL {
		goto Bo
	}
	qf = qe
Bp:
	m.StepsLeft = d - 1
	Nh = Fn8749(m, qb, qd, aL>>31&aL, qf)
	a = m.M
	d = m.StepsLeft
	goto hF
Bm:
	qd = b + 6
	goto Bn
Bo:
	qf = aL
	goto Bp
hG:
	Nu = *(*int32)(unsafe.Add(a, uint32(c)+72))
	hI = r
	qo = Nu
	goto hQ
hH:
	cF = r << 2
	goto hI
hJ:
	hH = -1
	goto hK
hL:
	cG = 25542640
	goto hN
hO:
	m.StepsLeft = d - 1
	Fn1062(m, cH)
	a = m.M
	d = m.StepsLeft
	Nv = *(*int32)(unsafe.Add(a, uint32(c)+80))
	qn = Nv
	goto hP
hR:
	hJ = Nx
	goto hS
hT:
	qs = Ny
	goto hU
hV:
	aM = NA
	goto hW
hX:
	NB = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hK&2 != 0 {
		goto Bq
	}
	qv = NB
Br:
	qw = 0
	if qw < aM {
		goto Bs
	}
	qx = qw
Bt:
	m.StepsLeft = d - 1
	NC = Fn8749(m, qt, qv, aM>>31&aM, qx)
	a = m.M
	d = m.StepsLeft
	goto hY
Bq:
	qv = b + 6
	goto Br
Bs:
	qx = aM
	goto Bt
hZ:
	NP = *(*int32)(unsafe.Add(a, uint32(c)+72))
	hN = s
	qG = NP
	goto h9
h0:
	cJ = s << 2
	goto h1
h2:
	hM = -1
	goto h3
h4:
	cK = 25542640
	goto h6
h7:
	m.StepsLeft = d - 1
	Fn1062(m, cL)
	a = m.M
	d = m.StepsLeft
	NQ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	qF = NQ
	goto h8
ia:
	hO = NS
	goto ib
ic:
	qK = NT
	goto id
ie:
	aN = NV
	goto ig
ih:
	NW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hP&2 != 0 {
		goto Bu
	}
	qN = NW
Bv:
	qO = 0
	if qO < aN {
		goto Bw
	}
	qP = qO
Bx:
	m.StepsLeft = d - 1
	NX = Fn8749(m, qL, qN, aN>>31&aN, qP)
	a = m.M
	d = m.StepsLeft
	goto ii
Bu:
	qN = b + 6
	goto Bv
Bw:
	qP = aN
	goto Bx
ij:
	Oa = *(*int32)(unsafe.Add(a, uint32(c)+72))
	hS = t
	qY = Oa
	goto it
ik:
	cN = t << 2
	goto il
im:
	hR = -1
	goto in
io:
	cO = 25542640
	goto iq
ir:
	m.StepsLeft = d - 1
	Fn1062(m, cP)
	a = m.M
	d = m.StepsLeft
	Ob = *(*int32)(unsafe.Add(a, uint32(c)+80))
	qX = Ob
	goto is
iu:
	hT = Od
	goto iv
iw:
	q2 = Oe
	goto ix
iy:
	aO = Og
	goto iz
iA:
	Oh = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hU&2 != 0 {
		goto By
	}
	q5 = Oh
Bz:
	q6 = 0
	if q6 < aO {
		goto BA
	}
	q7 = q6
BB:
	m.StepsLeft = d - 1
	Oi = Fn8749(m, q3, q5, aO>>31&aO, q7)
	a = m.M
	d = m.StepsLeft
	goto iB
By:
	q5 = b + 6
	goto Bz
BA:
	q7 = aO
	goto BB
iC:
	Ov = *(*int32)(unsafe.Add(a, uint32(c)+72))
	hX = u
	rg = Ov
	goto iM
iD:
	cR = u << 2
	goto iE
iF:
	hW = -1
	goto iG
iH:
	cS = 25542640
	goto iJ
iK:
	m.StepsLeft = d - 1
	Fn1062(m, cT)
	a = m.M
	d = m.StepsLeft
	Ow = *(*int32)(unsafe.Add(a, uint32(c)+80))
	rf = Ow
	goto iL
iN:
	hY = Oy
	goto iO
iP:
	rk = Oz
	goto iQ
iR:
	aP = OB
	goto iS
iT:
	OC = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if hZ&2 != 0 {
		goto BC
	}
	rn = OC
BD:
	ro = 0
	if ro < aP {
		goto BE
	}
	rp = ro
BF:
	m.StepsLeft = d - 1
	OD = Fn8749(m, rl, rn, aP>>31&aP, rp)
	a = m.M
	d = m.StepsLeft
	goto iU
BC:
	rn = b + 6
	goto BD
BE:
	rp = aP
	goto BF
iV:
	OQ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h3 = v
	ry = OQ
	goto i5
iW:
	cV = v << 2
	goto iX
iY:
	h2 = -1
	goto iZ
i0:
	cW = 25542640
	goto i2
i3:
	m.StepsLeft = d - 1
	Fn1062(m, cX)
	a = m.M
	d = m.StepsLeft
	OR = *(*int32)(unsafe.Add(a, uint32(c)+80))
	rx = OR
	goto i4
i6:
	h4 = OT
	goto i7
i8:
	rC = OU
	goto i9
ja:
	aQ = OW
	goto jb
jc:
	OX = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if h5&2 != 0 {
		goto BG
	}
	rF = OX
BH:
	rG = 0
	if rG < aQ {
		goto BI
	}
	rH = rG
BJ:
	m.StepsLeft = d - 1
	OY = Fn8749(m, rD, rF, aQ>>31&aQ, rH)
	a = m.M
	d = m.StepsLeft
	goto jd
BG:
	rF = b + 6
	goto BH
BI:
	rH = aQ
	goto BJ
je:
	Pb = *(*int32)(unsafe.Add(a, uint32(c)+72))
	h8 = w
	rQ = Pb
	goto jo
jf:
	cZ = w << 2
	goto jg
jh:
	h7 = -1
	goto ji
jj:
	c0 = 25542640
	goto jl
jm:
	m.StepsLeft = d - 1
	Fn1062(m, c1)
	a = m.M
	d = m.StepsLeft
	Pc = *(*int32)(unsafe.Add(a, uint32(c)+80))
	rP = Pc
	goto jn
jp:
	h9 = Pe
	goto jq
jr:
	rU = Pf
	goto js
jt:
	aR = Ph
	goto ju
jv:
	Pi = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ia&2 != 0 {
		goto BK
	}
	rX = Pi
BL:
	rY = 0
	if rY < aR {
		goto BM
	}
	rZ = rY
BN:
	m.StepsLeft = d - 1
	Pj = Fn8749(m, rV, rX, aR>>31&aR, rZ)
	a = m.M
	d = m.StepsLeft
	goto jw
BK:
	rX = b + 6
	goto BL
BM:
	rZ = aR
	goto BN
jx:
	Pw = *(*int32)(unsafe.Add(a, uint32(c)+72))
	id = x
	r8 = Pw
	goto jH
jy:
	c3 = x << 2
	goto jz
jA:
	ic = -1
	goto jB
jC:
	c4 = 25542640
	goto jE
jF:
	m.StepsLeft = d - 1
	Fn1062(m, c5)
	a = m.M
	d = m.StepsLeft
	Px = *(*int32)(unsafe.Add(a, uint32(c)+80))
	r7 = Px
	goto jG
jI:
	ie = Pz
	goto jJ
jK:
	sc = PA
	goto jL
jM:
	aS = PC
	goto jN
jO:
	PD = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ig&2 != 0 {
		goto BO
	}
	sf = PD
BP:
	sg = 0
	if sg < aS {
		goto BQ
	}
	sh = sg
BR:
	m.StepsLeft = d - 1
	PE = Fn8749(m, sd, sf, aS>>31&aS, sh)
	a = m.M
	d = m.StepsLeft
	goto jP
BO:
	sf = b + 6
	goto BP
BQ:
	sh = aS
	goto BR
jQ:
	PR = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ij = y
	sq = PR
	goto j0
jR:
	c7 = y << 2
	goto jS
jT:
	ii = -1
	goto jU
jV:
	c8 = 25542640
	goto jX
jY:
	m.StepsLeft = d - 1
	Fn1062(m, c9)
	a = m.M
	d = m.StepsLeft
	PS = *(*int32)(unsafe.Add(a, uint32(c)+80))
	sp = PS
	goto jZ
j1:
	ik = PU
	goto j2
j3:
	su = PV
	goto j4
j5:
	aT = PX
	goto j6
j7:
	PY = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if il&2 != 0 {
		goto BS
	}
	sx = PY
BT:
	sy = 0
	if sy < aT {
		goto BU
	}
	sz = sy
BV:
	m.StepsLeft = d - 1
	PZ = Fn8749(m, sv, sx, aT>>31&aT, sz)
	a = m.M
	d = m.StepsLeft
	goto j8
BS:
	sx = b + 6
	goto BT
BU:
	sz = aT
	goto BV
j9:
	Qc = *(*int32)(unsafe.Add(a, uint32(c)+72))
	io = z
	sI = Qc
	goto kj
ka:
	db = z << 2
	goto kb
kc:
	in = -1
	goto kd
ke:
	dc = 25542640
	goto kg
kh:
	m.StepsLeft = d - 1
	Fn1062(m, dd)
	a = m.M
	d = m.StepsLeft
	Qd = *(*int32)(unsafe.Add(a, uint32(c)+80))
	sH = Qd
	goto ki
kk:
	ip = Qf
	goto kl
km:
	sM = Qg
	goto kn
ko:
	aU = Qi
	goto kp
kq:
	Qj = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if iq&2 != 0 {
		goto BW
	}
	sP = Qj
BX:
	sQ = 0
	if sQ < aU {
		goto BY
	}
	sR = sQ
BZ:
	m.StepsLeft = d - 1
	Qk = Fn8749(m, sN, sP, aU>>31&aU, sR)
	a = m.M
	d = m.StepsLeft
	goto kr
BW:
	sP = b + 6
	goto BX
BY:
	sR = aU
	goto BZ
ks:
	Qx = *(*int32)(unsafe.Add(a, uint32(c)+72))
	it = A
	s0 = Qx
	goto kC
kt:
	df = A << 2
	goto ku
kv:
	is = -1
	goto kw
kx:
	dg = 25542640
	goto kz
kA:
	m.StepsLeft = d - 1
	Fn1062(m, dh)
	a = m.M
	d = m.StepsLeft
	Qy = *(*int32)(unsafe.Add(a, uint32(c)+80))
	sZ = Qy
	goto kB
kD:
	iu = QA
	goto kE
kF:
	s4 = QB
	goto kG
kH:
	aV = QD
	goto kI
kJ:
	QE = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if iv&2 != 0 {
		goto B0
	}
	s7 = QE
B1:
	s8 = 0
	if s8 < aV {
		goto B2
	}
	s9 = s8
B3:
	m.StepsLeft = d - 1
	QF = Fn8749(m, s5, s7, aV>>31&aV, s9)
	a = m.M
	d = m.StepsLeft
	goto kK
B0:
	s7 = b + 6
	goto B1
B2:
	s9 = aV
	goto B3
kL:
	QS = *(*int32)(unsafe.Add(a, uint32(c)+72))
	iy = B
	ti = QS
	goto kV
kM:
	dj = B << 2
	goto kN
kO:
	ix = -1
	goto kP
kQ:
	dk = 25542640
	goto kS
kT:
	m.StepsLeft = d - 1
	Fn1062(m, dl)
	a = m.M
	d = m.StepsLeft
	QT = *(*int32)(unsafe.Add(a, uint32(c)+80))
	th = QT
	goto kU
kW:
	iz = QV
	goto kX
kY:
	tm = QW
	goto kZ
k0:
	aW = QY
	goto k1
k2:
	QZ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if iA&2 != 0 {
		goto B4
	}
	tp = QZ
B5:
	tq = 0
	if tq < aW {
		goto B6
	}
	tr = tq
B7:
	m.StepsLeft = d - 1
	Q0 = Fn8749(m, tn, tp, aW>>31&aW, tr)
	a = m.M
	d = m.StepsLeft
	goto k3
B4:
	tp = b + 6
	goto B5
B6:
	tr = aW
	goto B7
k4:
	Rd = *(*int32)(unsafe.Add(a, uint32(c)+72))
	iD = C
	tA = Rd
	goto le
k5:
	dn = C << 2
	goto k6
k7:
	iC = -1
	goto k8
k9:
	do = 25542640
	goto lb
lc:
	m.StepsLeft = d - 1
	Fn1062(m, dp)
	a = m.M
	d = m.StepsLeft
	Re = *(*int32)(unsafe.Add(a, uint32(c)+80))
	tz = Re
	goto ld
lf:
	iE = Rg
	goto lg
lh:
	tE = Rh
	goto li
lj:
	aX = Rj
	goto lk
ll:
	Rk = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if iF&2 != 0 {
		goto B8
	}
	tH = Rk
B9:
	tI = 0
	if tI < aX {
		goto Ca
	}
	tJ = tI
Cb:
	m.StepsLeft = d - 1
	Rl = Fn8749(m, tF, tH, aX>>31&aX, tJ)
	a = m.M
	d = m.StepsLeft
	goto lm
B8:
	tH = b + 6
	goto B9
Ca:
	tJ = aX
	goto Cb
ln:
	Ry = *(*int32)(unsafe.Add(a, uint32(c)+72))
	iI = D
	tS = Ry
	goto lx
lo:
	dr = D << 2
	goto lp
lq:
	iH = -1
	goto lr
ls:
	ds = 25542640
	goto lu
lv:
	m.StepsLeft = d - 1
	Fn1062(m, dt)
	a = m.M
	d = m.StepsLeft
	Rz = *(*int32)(unsafe.Add(a, uint32(c)+80))
	tR = Rz
	goto lw
ly:
	iJ = RB
	goto lz
lA:
	tW = RC
	goto lB
lC:
	aY = RE
	goto lD
lE:
	RF = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if iK&2 != 0 {
		goto Cc
	}
	tZ = RF
Cd:
	t0 = 0
	if t0 < aY {
		goto Ce
	}
	t1 = t0
Cf:
	m.StepsLeft = d - 1
	RG = Fn8749(m, tX, tZ, aY>>31&aY, t1)
	a = m.M
	d = m.StepsLeft
	goto lF
Cc:
	tZ = b + 6
	goto Cd
Ce:
	t1 = aY
	goto Cf
lG:
	RT = *(*int32)(unsafe.Add(a, uint32(c)+72))
	iN = E
	ua = RT
	goto lQ
lH:
	dv = E << 2
	goto lI
lJ:
	iM = -1
	goto lK
lL:
	dw = 25542640
	goto lN
lO:
	m.StepsLeft = d - 1
	Fn1062(m, dx)
	a = m.M
	d = m.StepsLeft
	RU = *(*int32)(unsafe.Add(a, uint32(c)+80))
	t9 = RU
	goto lP
lR:
	iO = RW
	goto lS
lT:
	ue = RX
	goto lU
lV:
	aZ = RZ
	goto lW
lX:
	R0 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if iP&2 != 0 {
		goto Cg
	}
	uh = R0
Ch:
	ui = 0
	if ui < aZ {
		goto Ci
	}
	uj = ui
Cj:
	m.StepsLeft = d - 1
	R1 = Fn8749(m, uf, uh, aZ>>31&aZ, uj)
	a = m.M
	d = m.StepsLeft
	goto lY
Cg:
	uh = b + 6
	goto Ch
Ci:
	uj = aZ
	goto Cj
lZ:
	Se = *(*int32)(unsafe.Add(a, uint32(c)+72))
	iS = F
	us = Se
	goto l9
l0:
	dz = F << 2
	goto l1
l2:
	iR = -1
	goto l3
l4:
	dA = 25542640
	goto l6
l7:
	m.StepsLeft = d - 1
	Fn1062(m, dB)
	a = m.M
	d = m.StepsLeft
	Sf = *(*int32)(unsafe.Add(a, uint32(c)+80))
	ur = Sf
	goto l8
ma:
	iT = Sh
	goto mb
mc:
	uw = Si
	goto md
me:
	a0 = Sk
	goto mf
mg:
	Sl = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if iU&2 != 0 {
		goto Ck
	}
	uz = Sl
Cl:
	uA = 0
	if uA < a0 {
		goto Cm
	}
	uB = uA
Cn:
	m.StepsLeft = d - 1
	Sm = Fn8749(m, ux, uz, a0>>31&a0, uB)
	a = m.M
	d = m.StepsLeft
	goto mh
Ck:
	uz = b + 6
	goto Cl
Cm:
	uB = a0
	goto Cn
mi:
	Sz = *(*int32)(unsafe.Add(a, uint32(c)+72))
	iX = G
	uK = Sz
	goto ms
mj:
	dD = G << 2
	goto mk
ml:
	iW = -1
	goto mm
mn:
	dE = 25542640
	goto mp
mq:
	m.StepsLeft = d - 1
	Fn1062(m, dF)
	a = m.M
	d = m.StepsLeft
	SA = *(*int32)(unsafe.Add(a, uint32(c)+80))
	uJ = SA
	goto mr
mt:
	iY = SC
	goto mu
mv:
	uO = SD
	goto mw
mx:
	a1 = SF
	goto my
mz:
	SG = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if iZ&2 != 0 {
		goto Co
	}
	uR = SG
Cp:
	uS = 0
	if uS < a1 {
		goto Cq
	}
	uT = uS
Cr:
	m.StepsLeft = d - 1
	SH = Fn8749(m, uP, uR, a1>>31&a1, uT)
	a = m.M
	d = m.StepsLeft
	goto mA
Co:
	uR = b + 6
	goto Cp
Cq:
	uT = a1
	goto Cr
mB:
	SU = *(*int32)(unsafe.Add(a, uint32(c)+72))
	i2 = H
	u3 = SU
	goto mL
mC:
	dH = H << 2
	goto mD
mE:
	i1 = -1
	goto mF
mG:
	dI = 25542640
	goto mI
mJ:
	m.StepsLeft = d - 1
	Fn1062(m, dJ)
	a = m.M
	d = m.StepsLeft
	SV = *(*int32)(unsafe.Add(a, uint32(c)+80))
	u2 = SV
	goto mK
mM:
	i3 = SX
	goto mN
mO:
	u7 = SY
	goto mP
mQ:
	a2 = S0
	goto mR
mS:
	S1 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i4&2 != 0 {
		goto Cs
	}
	va = S1
Ct:
	vb = 0
	if vb < a2 {
		goto Cu
	}
	vc = vb
Cv:
	m.StepsLeft = d - 1
	S2 = Fn8749(m, u8, va, a2>>31&a2, vc)
	a = m.M
	d = m.StepsLeft
	goto mT
Cs:
	va = b + 6
	goto Ct
Cu:
	vc = a2
	goto Cv
mU:
	Tf = *(*int32)(unsafe.Add(a, uint32(c)+72))
	i7 = I
	vl = Tf
	goto m4
mV:
	dL = I << 2
	goto mW
mX:
	i6 = -1
	goto mY
mZ:
	dM = 25542640
	goto m1
m2:
	m.StepsLeft = d - 1
	Fn1062(m, dN)
	a = m.M
	d = m.StepsLeft
	Tg = *(*int32)(unsafe.Add(a, uint32(c)+80))
	vk = Tg
	goto m3
m5:
	i8 = Ti
	goto m6
m7:
	vp = Tj
	goto m8
m9:
	a3 = Tl
	goto na
nb:
	Tm = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if i9&2 != 0 {
		goto Cw
	}
	vs = Tm
Cx:
	vt = 0
	if vt < a3 {
		goto Cy
	}
	vu = vt
Cz:
	m.StepsLeft = d - 1
	Tn = Fn8749(m, vq, vs, a3>>31&a3, vu)
	a = m.M
	d = m.StepsLeft
	goto nc
Cw:
	vs = b + 6
	goto Cx
Cy:
	vu = a3
	goto Cz
nd:
	TA = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jc = J
	vD = TA
	goto nn
ne:
	dP = J << 2
	goto nf
ng:
	jb = -1
	goto nh
ni:
	dQ = 25542640
	goto nk
nl:
	m.StepsLeft = d - 1
	Fn1062(m, dR)
	a = m.M
	d = m.StepsLeft
	TB = *(*int32)(unsafe.Add(a, uint32(c)+80))
	vC = TB
	goto nm
no:
	jd = TD
	goto np
nq:
	vH = TE
	goto nr
ns:
	a4 = TG
	goto nt
nu:
	TH = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if je&2 != 0 {
		goto CA
	}
	vK = TH
CB:
	vL = 0
	if vL < a4 {
		goto CC
	}
	vM = vL
CD:
	m.StepsLeft = d - 1
	TI = Fn8749(m, vI, vK, a4>>31&a4, vM)
	a = m.M
	d = m.StepsLeft
	goto nv
CA:
	vK = b + 6
	goto CB
CC:
	vM = a4
	goto CD
nw:
	TV = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jh = K
	vV = TV
	goto nG
nx:
	dT = K << 2
	goto ny
nz:
	jg = -1
	goto nA
nB:
	dU = 25542640
	goto nD
nE:
	m.StepsLeft = d - 1
	Fn1062(m, dV)
	a = m.M
	d = m.StepsLeft
	TW = *(*int32)(unsafe.Add(a, uint32(c)+80))
	vU = TW
	goto nF
nH:
	ji = TY
	goto nI
nJ:
	vZ = TZ
	goto nK
nL:
	a5 = T1
	goto nM
nN:
	T2 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if jj&2 != 0 {
		goto CE
	}
	v2 = T2
CF:
	v3 = 0
	if v3 < a5 {
		goto CG
	}
	v4 = v3
CH:
	m.StepsLeft = d - 1
	T3 = Fn8749(m, v0, v2, a5>>31&a5, v4)
	a = m.M
	d = m.StepsLeft
	goto nO
CE:
	v2 = b + 6
	goto CF
CG:
	v4 = a5
	goto CH
nP:
	Ug = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jm = L
	we = Ug
	goto nZ
nQ:
	dX = L << 2
	goto nR
nS:
	jl = -1
	goto nT
nU:
	dY = 25542640
	goto nW
nX:
	m.StepsLeft = d - 1
	Fn1062(m, dZ)
	a = m.M
	d = m.StepsLeft
	Uh = *(*int32)(unsafe.Add(a, uint32(c)+80))
	wd = Uh
	goto nY
n0:
	jn = Uj
	goto n1
n2:
	wi = Uk
	goto n3
n4:
	a6 = Um
	goto n5
n6:
	Un = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if jo&2 != 0 {
		goto CI
	}
	wl = Un
CJ:
	wm = 0
	if wm < a6 {
		goto CK
	}
	wn = wm
CL:
	m.StepsLeft = d - 1
	Uo = Fn8749(m, wj, wl, a6>>31&a6, wn)
	a = m.M
	d = m.StepsLeft
	goto n7
CI:
	wl = b + 6
	goto CJ
CK:
	wn = a6
	goto CL
n8:
	UB = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jr = N
	ww = UB
	goto oi
n9:
	d1 = N << 2
	goto oa
ob:
	jq = -1
	goto oc
od:
	d2 = 25542640
	goto of
og:
	m.StepsLeft = d - 1
	Fn1062(m, d3)
	a = m.M
	d = m.StepsLeft
	UC = *(*int32)(unsafe.Add(a, uint32(c)+80))
	wv = UC
	goto oh
oj:
	js = UE
	goto ok
ol:
	wA = UF
	goto om
on:
	a7 = UH
	goto oo
op:
	UI = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if jt&2 != 0 {
		goto CM
	}
	wD = UI
CN:
	wE = 0
	if wE < a7 {
		goto CO
	}
	wF = wE
CP:
	m.StepsLeft = d - 1
	UJ = Fn8749(m, wB, wD, a7>>31&a7, wF)
	a = m.M
	d = m.StepsLeft
	goto oq
CM:
	wD = b + 6
	goto CN
CO:
	wF = a7
	goto CP
or:
	UW = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jw = O
	wO = UW
	goto oB
os:
	d5 = O << 2
	goto ot
ou:
	jv = -1
	goto ov
ow:
	d6 = 25542640
	goto oy
oz:
	m.StepsLeft = d - 1
	Fn1062(m, d7)
	a = m.M
	d = m.StepsLeft
	UX = *(*int32)(unsafe.Add(a, uint32(c)+80))
	wN = UX
	goto oA
oC:
	jx = UZ
	goto oD
oE:
	wS = U0
	goto oF
oG:
	a8 = U2
	goto oH
oI:
	U3 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if jy&2 != 0 {
		goto CQ
	}
	wV = U3
CR:
	wW = 0
	if wW < a8 {
		goto CS
	}
	wX = wW
CT:
	m.StepsLeft = d - 1
	U4 = Fn8749(m, wT, wV, a8>>31&a8, wX)
	a = m.M
	d = m.StepsLeft
	goto oJ
CQ:
	wV = b + 6
	goto CR
CS:
	wX = a8
	goto CT
oK:
	Vh = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jB = P
	w6 = Vh
	goto oU
oL:
	d9 = P << 2
	goto oM
oN:
	jA = -1
	goto oO
oP:
	ea = 25542640
	goto oR
oS:
	m.StepsLeft = d - 1
	Fn1062(m, eb)
	a = m.M
	d = m.StepsLeft
	Vi = *(*int32)(unsafe.Add(a, uint32(c)+80))
	w5 = Vi
	goto oT
oV:
	jC = Vk
	goto oW
oX:
	xa = Vl
	goto oY
oZ:
	a9 = Vn
	goto o0
o1:
	Vo = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if jD&2 != 0 {
		goto CU
	}
	xd = Vo
CV:
	xe = 0
	if xe < a9 {
		goto CW
	}
	xf = xe
CX:
	m.StepsLeft = d - 1
	Vp = Fn8749(m, xb, xd, a9>>31&a9, xf)
	a = m.M
	d = m.StepsLeft
	goto o2
CU:
	xd = b + 6
	goto CV
CW:
	xf = a9
	goto CX
o3:
	VC = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jG = Q
	xo = VC
	goto pd
o4:
	ed = Q << 2
	goto o5
o6:
	jF = -1
	goto o7
o8:
	ee = 25542640
	goto pa
pb:
	m.StepsLeft = d - 1
	Fn1062(m, ef)
	a = m.M
	d = m.StepsLeft
	VD = *(*int32)(unsafe.Add(a, uint32(c)+80))
	xn = VD
	goto pc
pe:
	jH = VF
	goto pf
pg:
	xs = VG
	goto ph
pi:
	ba = VI
	goto pj
pk:
	VJ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if jI&2 != 0 {
		goto CY
	}
	xv = VJ
CZ:
	xw = 0
	if xw < ba {
		goto C0
	}
	xx = xw
C1:
	m.StepsLeft = d - 1
	VK = Fn8749(m, xt, xv, ba>>31&ba, xx)
	a = m.M
	d = m.StepsLeft
	goto pl
CY:
	xv = b + 6
	goto CZ
C0:
	xx = ba
	goto C1
pm:
	VX = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jL = R
	xG = VX
	goto pw
pn:
	eh = R << 2
	goto po
pp:
	jK = -1
	goto pq
pr:
	ei = 25542640
	goto pt
pu:
	m.StepsLeft = d - 1
	Fn1062(m, ej)
	a = m.M
	d = m.StepsLeft
	VY = *(*int32)(unsafe.Add(a, uint32(c)+80))
	xF = VY
	goto pv
px:
	jM = V0
	goto py
pz:
	xK = V1
	goto pA
pB:
	bb = V3
	goto pC
pD:
	V4 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if jN&2 != 0 {
		goto C2
	}
	xN = V4
C3:
	xO = 0
	if xO < bb {
		goto C4
	}
	xP = xO
C5:
	m.StepsLeft = d - 1
	V5 = Fn8749(m, xL, xN, bb>>31&bb, xP)
	a = m.M
	d = m.StepsLeft
	goto pE
C2:
	xN = b + 6
	goto C3
C4:
	xP = bb
	goto C5
pF:
	Wi = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jQ = S
	xY = Wi
	goto pP
pG:
	el = S << 2
	goto pH
pI:
	jP = -1
	goto pJ
pK:
	em = 25542640
	goto pM
pN:
	m.StepsLeft = d - 1
	Fn1062(m, en)
	a = m.M
	d = m.StepsLeft
	Wj = *(*int32)(unsafe.Add(a, uint32(c)+80))
	xX = Wj
	goto pO
pQ:
	jR = Wl
	goto pR
pS:
	x2 = Wm
	goto pT
pU:
	bc = Wo
	goto pV
pW:
	Wp = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if jS&2 != 0 {
		goto C6
	}
	x5 = Wp
C7:
	x6 = 0
	if x6 < bc {
		goto C8
	}
	x7 = x6
C9:
	m.StepsLeft = d - 1
	Wq = Fn8749(m, x3, x5, bc>>31&bc, x7)
	a = m.M
	d = m.StepsLeft
	goto pX
C6:
	x5 = b + 6
	goto C7
C8:
	x7 = bc
	goto C9
pY:
	WD = *(*int32)(unsafe.Add(a, uint32(c)+72))
	jV = T
	yg = WD
	goto p8
pZ:
	ep = T << 2
	goto p0
p1:
	jU = -1
	goto p2
p3:
	eq = 25542640
	goto p5
p6:
	m.StepsLeft = d - 1
	Fn1062(m, er)
	a = m.M
	d = m.StepsLeft
	WE = *(*int32)(unsafe.Add(a, uint32(c)+80))
	yf = WE
	goto p7
p9:
	jW = WG
	goto qa
qb:
	yk = WH
	goto qc
qd:
	bd = WJ
	goto qe
qf:
	WK = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if jX&2 != 0 {
		goto Da
	}
	yn = WK
Db:
	yo = 0
	if yo < bd {
		goto Dc
	}
	yp = yo
Dd:
	m.StepsLeft = d - 1
	WL = Fn8749(m, yl, yn, bd>>31&bd, yp)
	a = m.M
	d = m.StepsLeft
	goto qg
Da:
	yn = b + 6
	goto Db
Dc:
	yp = bd
	goto Dd
qh:
	WY = *(*int32)(unsafe.Add(a, uint32(c)+72))
	j0 = U
	yy = WY
	goto qr
qi:
	et = U << 2
	goto qj
qk:
	jZ = -1
	goto ql
qm:
	eu = 25542640
	goto qo
qp:
	m.StepsLeft = d - 1
	Fn1062(m, ev)
	a = m.M
	d = m.StepsLeft
	WZ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	yx = WZ
	goto qq
qs:
	j1 = W1
	goto qt
qu:
	yC = W2
	goto qv
qw:
	be = W4
	goto qx
qy:
	W5 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j2&2 != 0 {
		goto De
	}
	yF = W5
Df:
	yG = 0
	if yG < be {
		goto Dg
	}
	yH = yG
Dh:
	m.StepsLeft = d - 1
	W6 = Fn8749(m, yD, yF, be>>31&be, yH)
	a = m.M
	d = m.StepsLeft
	goto qz
De:
	yF = b + 6
	goto Df
Dg:
	yH = be
	goto Dh
qA:
	Xj = *(*int32)(unsafe.Add(a, uint32(c)+72))
	j5 = V
	yQ = Xj
	goto qK
qB:
	ex = V << 2
	goto qC
qD:
	j4 = -1
	goto qE
qF:
	ey = 25542640
	goto qH
qI:
	m.StepsLeft = d - 1
	Fn1062(m, ez)
	a = m.M
	d = m.StepsLeft
	Xk = *(*int32)(unsafe.Add(a, uint32(c)+80))
	yP = Xk
	goto qJ
qL:
	j6 = Xm
	goto qM
qN:
	yU = Xn
	goto qO
qP:
	bf = Xp
	goto qQ
qR:
	Xq = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if j7&2 != 0 {
		goto Di
	}
	yX = Xq
Dj:
	yY = 0
	if yY < bf {
		goto Dk
	}
	yZ = yY
Dl:
	m.StepsLeft = d - 1
	Xr = Fn8749(m, yV, yX, bf>>31&bf, yZ)
	a = m.M
	d = m.StepsLeft
	goto qS
Di:
	yX = b + 6
	goto Dj
Dk:
	yZ = bf
	goto Dl
qT:
	XE = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ka = W
	y8 = XE
	goto q3
qU:
	eB = W << 2
	goto qV
qW:
	j9 = -1
	goto qX
qY:
	eC = 25542640
	goto q0
q1:
	m.StepsLeft = d - 1
	Fn1062(m, eD)
	a = m.M
	d = m.StepsLeft
	XF = *(*int32)(unsafe.Add(a, uint32(c)+80))
	y7 = XF
	goto q2
q4:
	kb = XH
	goto q5
q6:
	zc = XI
	goto q7
q8:
	bg = XK
	goto q9
ra:
	XL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if kc&2 != 0 {
		goto Dm
	}
	zf = XL
Dn:
	zg = 0
	if zg < bg {
		goto Do
	}
	zh = zg
Dp:
	m.StepsLeft = d - 1
	XM = Fn8749(m, zd, zf, bg>>31&bg, zh)
	a = m.M
	d = m.StepsLeft
	goto rb
Dm:
	zf = b + 6
	goto Dn
Do:
	zh = bg
	goto Dp
rc:
	XZ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	kf = X
	zr = XZ
	goto rm
rd:
	eF = X << 2
	goto re
rf:
	ke = -1
	goto rg
rh:
	eG = 25542640
	goto rj
rk:
	m.StepsLeft = d - 1
	Fn1062(m, eH)
	a = m.M
	d = m.StepsLeft
	X0 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	zq = X0
	goto rl
rn:
	kg = X2
	goto ro
rp:
	zv = X3
	goto rq
rr:
	bh = X5
	goto rs
rt:
	X6 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if kh&2 != 0 {
		goto Dq
	}
	zy = X6
Dr:
	zz = 0
	if zz < bh {
		goto Ds
	}
	zA = zz
Dt:
	m.StepsLeft = d - 1
	X7 = Fn8749(m, zw, zy, bh>>31&bh, zA)
	a = m.M
	d = m.StepsLeft
	goto ru
Dq:
	zy = b + 6
	goto Dr
Ds:
	zA = bh
	goto Dt
rv:
	Yk = *(*int32)(unsafe.Add(a, uint32(c)+72))
	kk = Y
	zJ = Yk
	goto rF
rw:
	eJ = Y << 2
	goto rx
ry:
	kj = -1
	goto rz
rA:
	eK = 25542640
	goto rC
rD:
	m.StepsLeft = d - 1
	Fn1062(m, eL)
	a = m.M
	d = m.StepsLeft
	Yl = *(*int32)(unsafe.Add(a, uint32(c)+80))
	zI = Yl
	goto rE
rG:
	kl = Yn
	goto rH
rI:
	zN = Yo
	goto rJ
rK:
	bi = Yq
	goto rL
rM:
	Yr = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if km&2 != 0 {
		goto Du
	}
	zQ = Yr
Dv:
	zR = 0
	if zR < bi {
		goto Dw
	}
	zS = zR
Dx:
	m.StepsLeft = d - 1
	Ys = Fn8749(m, zO, zQ, bi>>31&bi, zS)
	a = m.M
	d = m.StepsLeft
	goto rN
Du:
	zQ = b + 6
	goto Dv
Dw:
	zS = bi
	goto Dx
rO:
	YF = *(*int32)(unsafe.Add(a, uint32(c)+72))
	kp = Z
	z1 = YF
	goto rY
rP:
	eN = Z << 2
	goto rQ
rR:
	ko = -1
	goto rS
rT:
	eO = 25542640
	goto rV
rW:
	m.StepsLeft = d - 1
	Fn1062(m, eP)
	a = m.M
	d = m.StepsLeft
	YG = *(*int32)(unsafe.Add(a, uint32(c)+80))
	z0 = YG
	goto rX
rZ:
	kq = YI
	goto r0
r1:
	z5 = YJ
	goto r2
r3:
	bj = YL
	goto r4
r5:
	YM = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if kr&2 != 0 {
		goto Dy
	}
	z8 = YM
Dz:
	z9 = 0
	if z9 < bj {
		goto DA
	}
	Aa = z9
DB:
	m.StepsLeft = d - 1
	YN = Fn8749(m, z6, z8, bj>>31&bj, Aa)
	a = m.M
	d = m.StepsLeft
	goto r6
Dy:
	z8 = b + 6
	goto Dz
DA:
	Aa = bj
	goto DB
r7:
	Y0 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ku = aa
	Aj = Y0
	goto sh
r8:
	eR = aa << 2
	goto r9
sa:
	kt = -1
	goto sb
sc:
	eS = 25542640
	goto se
sf:
	m.StepsLeft = d - 1
	Fn1062(m, eT)
	a = m.M
	d = m.StepsLeft
	Y1 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Ai = Y1
	goto sg
si:
	kv = Y3
	goto sj
sk:
	An = Y4
	goto sl
sm:
	bk = Y6
	goto sn
so:
	Y7 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if kw&2 != 0 {
		goto DC
	}
	Aq = Y7
DD:
	Ar = 0
	if Ar < bk {
		goto DE
	}
	As = Ar
DF:
	m.StepsLeft = d - 1
	Y8 = Fn8749(m, Ao, Aq, bk>>31&bk, As)
	a = m.M
	d = m.StepsLeft
	goto sp
DC:
	Aq = b + 6
	goto DD
DE:
	As = bk
	goto DF
sq:
	Zl = *(*int32)(unsafe.Add(a, uint32(c)+72))
	kz = ab
	AB = Zl
	goto sA
sr:
	eV = ab << 2
	goto ss
st:
	ky = -1
	goto su
sv:
	eW = 25542640
	goto sx
sy:
	m.StepsLeft = d - 1
	Fn1062(m, eX)
	a = m.M
	d = m.StepsLeft
	Zm = *(*int32)(unsafe.Add(a, uint32(c)+80))
	AA = Zm
	goto sz
sB:
	kA = Zo
	goto sC
sD:
	AF = Zp
	goto sE
sF:
	bl = Zr
	goto sG
sH:
	Zs = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if kB&2 != 0 {
		goto DG
	}
	AI = Zs
DH:
	AJ = 0
	if AJ < bl {
		goto DI
	}
	AK = AJ
DJ:
	m.StepsLeft = d - 1
	Zt = Fn8749(m, AG, AI, bl>>31&bl, AK)
	a = m.M
	d = m.StepsLeft
	goto sI
DG:
	AI = b + 6
	goto DH
DI:
	AK = bl
	goto DJ
sJ:
	ZG = *(*int32)(unsafe.Add(a, uint32(c)+72))
	kE = ac
	AT = ZG
	goto sT
sK:
	eZ = ac << 2
	goto sL
sM:
	kD = -1
	goto sN
sO:
	e0 = 25542640
	goto sQ
sR:
	m.StepsLeft = d - 1
	Fn1062(m, e1)
	a = m.M
	d = m.StepsLeft
	ZH = *(*int32)(unsafe.Add(a, uint32(c)+80))
	AS = ZH
	goto sS
sU:
	kF = ZJ
	goto sV
sW:
	AX = ZK
	goto sX
sY:
	bm = ZM
	goto sZ
s0:
	ZN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if kG&2 != 0 {
		goto DK
	}
	A0 = ZN
DL:
	A1 = 0
	if A1 < bm {
		goto DM
	}
	A2 = A1
DN:
	m.StepsLeft = d - 1
	ZO = Fn8749(m, AY, A0, bm>>31&bm, A2)
	a = m.M
	d = m.StepsLeft
	goto s1
DK:
	A0 = b + 6
	goto DL
DM:
	A2 = bm
	goto DN
s2:
	Z2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	kJ = ad
	Bb = Z2
	goto tc
s3:
	e3 = ad << 2
	goto s4
s5:
	kI = -1
	goto s6
s7:
	e4 = 25542640
	goto s9
ta:
	m.StepsLeft = d - 1
	Fn1062(m, e5)
	a = m.M
	d = m.StepsLeft
	Z3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Ba = Z3
	goto tb
td:
	kK = Z5
	goto te
tf:
	Bf = Z6
	goto tg
th:
	bn = Z8
	goto ti
tj:
	Z9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if kL&2 != 0 {
		goto DO
	}
	Bi = Z9
DP:
	Bj = 0
	if Bj < bn {
		goto DQ
	}
	Bk = Bj
DR:
	m.StepsLeft = d - 1
	aaa = Fn8749(m, Bg, Bi, bn>>31&bn, Bk)
	a = m.M
	d = m.StepsLeft
	goto tk
DO:
	Bi = b + 6
	goto DP
DQ:
	Bk = bn
	goto DR
tl:
	aan = *(*int32)(unsafe.Add(a, uint32(c)+72))
	kO = ae
	Bt = aan
	goto tv
tm:
	e7 = ae << 2
	goto tn
to:
	kN = -1
	goto tp
tq:
	e8 = 25542640
	goto ts
tt:
	m.StepsLeft = d - 1
	Fn1062(m, e9)
	a = m.M
	d = m.StepsLeft
	aao = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Bs = aao
	goto tu
tw:
	kP = aaq
	goto tx
ty:
	Bx = aar
	goto tz
tA:
	bo = aat
	goto tB
tC:
	aau = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if kQ&2 != 0 {
		goto DS
	}
	BA = aau
DT:
	BB = 0
	if BB < bo {
		goto DU
	}
	BC = BB
DV:
	m.StepsLeft = d - 1
	aav = Fn8749(m, By, BA, bo>>31&bo, BC)
	a = m.M
	d = m.StepsLeft
	goto tD
DS:
	BA = b + 6
	goto DT
DU:
	BC = bo
	goto DV
tE:
	aaI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	kT = af
	BM = aaI
	goto tO
tF:
	fb = af << 2
	goto tG
tH:
	kS = -1
	goto tI
tJ:
	fc = 25542640
	goto tL
tM:
	m.StepsLeft = d - 1
	Fn1062(m, fd)
	a = m.M
	d = m.StepsLeft
	aaJ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	BL = aaJ
	goto tN
tP:
	kU = aaL
	goto tQ
tR:
	BQ = aaM
	goto tS
tT:
	bp = aaO
	goto tU
tV:
	aaP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if kV&2 != 0 {
		goto DW
	}
	BT = aaP
DX:
	BU = 0
	if BU < bp {
		goto DY
	}
	BV = BU
DZ:
	m.StepsLeft = d - 1
	aaQ = Fn8749(m, BR, BT, bp>>31&bp, BV)
	a = m.M
	d = m.StepsLeft
	goto tW
DW:
	BT = b + 6
	goto DX
DY:
	BV = bp
	goto DZ
tX:
	aa3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	kY = ag
	B4 = aa3
	goto t7
tY:
	ff = ag << 2
	goto tZ
t0:
	kX = -1
	goto t1
t2:
	fg = 25542640
	goto t4
t5:
	m.StepsLeft = d - 1
	Fn1062(m, fh)
	a = m.M
	d = m.StepsLeft
	aa4 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	B3 = aa4
	goto t6
t8:
	kZ = aa6
	goto t9
ua:
	B8 = aa7
	goto ub
uc:
	bq = aa9
	goto ud
ue:
	aba = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k0&2 != 0 {
		goto D0
	}
	Cb = aba
D1:
	Cc = 0
	if Cc < bq {
		goto D2
	}
	Cd = Cc
D3:
	m.StepsLeft = d - 1
	abb = Fn8749(m, B9, Cb, bq>>31&bq, Cd)
	a = m.M
	d = m.StepsLeft
	goto uf
D0:
	Cb = b + 6
	goto D1
D2:
	Cd = bq
	goto D3
ug:
	abo = *(*int32)(unsafe.Add(a, uint32(c)+72))
	k3 = ah
	Cm = abo
	goto uq
uh:
	fj = ah << 2
	goto ui
uj:
	k2 = -1
	goto uk
ul:
	fk = 25542640
	goto un
uo:
	m.StepsLeft = d - 1
	Fn1062(m, fl)
	a = m.M
	d = m.StepsLeft
	abp = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Cl = abp
	goto up
ur:
	k4 = abr
	goto us
ut:
	Cq = abs
	goto uu
uv:
	br = abu
	goto uw
ux:
	abv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if k5&2 != 0 {
		goto D4
	}
	Ct = abv
D5:
	Cu = 0
	if Cu < br {
		goto D6
	}
	Cv = Cu
D7:
	m.StepsLeft = d - 1
	abw = Fn8749(m, Cr, Ct, br>>31&br, Cv)
	a = m.M
	d = m.StepsLeft
	goto uy
D4:
	Ct = b + 6
	goto D5
D6:
	Cv = br
	goto D7
uz:
	abJ = *(*int32)(unsafe.Add(a, uint32(c)+72))
	k8 = ai
	CE = abJ
	goto uJ
uA:
	fn = ai << 2
	goto uB
uC:
	k7 = -1
	goto uD
uE:
	fo = 25542640
	goto uG
uH:
	m.StepsLeft = d - 1
	Fn1062(m, fp)
	a = m.M
	d = m.StepsLeft
	abK = *(*int32)(unsafe.Add(a, uint32(c)+80))
	CD = abK
	goto uI
uK:
	k9 = abM
	goto uL
uM:
	CI = abN
	goto uN
uO:
	bs = abP
	goto uP
uQ:
	abQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if la&2 != 0 {
		goto D8
	}
	CL = abQ
D9:
	CM = 0
	if CM < bs {
		goto Ea
	}
	CN = CM
Eb:
	m.StepsLeft = d - 1
	abR = Fn8749(m, CJ, CL, bs>>31&bs, CN)
	a = m.M
	d = m.StepsLeft
	goto uR
D8:
	CL = b + 6
	goto D9
Ea:
	CN = bs
	goto Eb
uS:
	ab4 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ld = aj
	CW = ab4
	goto u2
uT:
	fr = aj << 2
	goto uU
uV:
	lc = -1
	goto uW
uX:
	fs = 25542640
	goto uZ
u0:
	m.StepsLeft = d - 1
	Fn1062(m, ft)
	a = m.M
	d = m.StepsLeft
	ab5 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	CV = ab5
	goto u1
u3:
	le = ab7
	goto u4
u5:
	C0 = ab8
	goto u6
u7:
	bt = aca
	goto u8
u9:
	acb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if lf&2 != 0 {
		goto Ec
	}
	C3 = acb
Ed:
	C4 = 0
	if C4 < bt {
		goto Ee
	}
	C5 = C4
Ef:
	m.StepsLeft = d - 1
	acc = Fn8749(m, C1, C3, bt>>31&bt, C5)
	a = m.M
	d = m.StepsLeft
	goto va
Ec:
	C3 = b + 6
	goto Ed
Ee:
	C5 = bt
	goto Ef
vb:
	acp = *(*int32)(unsafe.Add(a, uint32(c)+72))
	li = ak
	Df = acp
	goto vl
vc:
	fv = ak << 2
	goto vd
ve:
	lh = -1
	goto vf
vg:
	fw = 25542640
	goto vi
vj:
	m.StepsLeft = d - 1
	Fn1062(m, fx)
	a = m.M
	d = m.StepsLeft
	acq = *(*int32)(unsafe.Add(a, uint32(c)+80))
	De = acq
	goto vk
vm:
	lj = acs
	goto vn
vo:
	Dj = act
	goto vp
vq:
	bu = acv
	goto vr
vs:
	acw = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if lk&2 != 0 {
		goto Eg
	}
	Dm = acw
Eh:
	Dn = 0
	if Dn < bu {
		goto Ei
	}
	Do = Dn
Ej:
	m.StepsLeft = d - 1
	acx = Fn8749(m, Dk, Dm, bu>>31&bu, Do)
	a = m.M
	d = m.StepsLeft
	goto vt
Eg:
	Dm = b + 6
	goto Eh
Ei:
	Do = bu
	goto Ej
vu:
	acK = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ln = al
	Dx = acK
	goto vE
vv:
	fz = al << 2
	goto vw
vx:
	lm = -1
	goto vy
vz:
	fA = 25542640
	goto vB
vC:
	m.StepsLeft = d - 1
	Fn1062(m, fB)
	a = m.M
	d = m.StepsLeft
	acL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Dw = acL
	goto vD
vF:
	lo = acN
	goto vG
vH:
	DB = acO
	goto vI
vJ:
	bv = acQ
	goto vK
vL:
	acR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if lp&2 != 0 {
		goto Ek
	}
	DE = acR
El:
	DF = 0
	if DF < bv {
		goto Em
	}
	DG = DF
En:
	m.StepsLeft = d - 1
	acS = Fn8749(m, DC, DE, bv>>31&bv, DG)
	a = m.M
	d = m.StepsLeft
	goto vM
Ek:
	DE = b + 6
	goto El
Em:
	DG = bv
	goto En
vN:
	ac6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lt = am
	DO = ac6
	goto vX
vO:
	fD = am << 2
	goto vP
vQ:
	ls = -1
	goto vR
vS:
	fE = 25542640
	goto vU
vV:
	m.StepsLeft = d - 1
	Fn1062(m, fF)
	a = m.M
	d = m.StepsLeft
	ac7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	DN = ac7
	goto vW
vY:
	lu = ac9
	goto vZ
v0:
	DS = ada
	goto v1
v2:
	bw = adc
	goto v3
v4:
	add = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if lv&2 != 0 {
		goto Eo
	}
	DV = add
Ep:
	DW = 0
	if DW < bw {
		goto Eq
	}
	DX = DW
Er:
	m.StepsLeft = d - 1
	ade = Fn8749(m, DT, DV, bw>>31&bw, DX)
	a = m.M
	d = m.StepsLeft
	goto v5
Eo:
	DV = b + 6
	goto Ep
Eq:
	DX = bw
	goto Er
v6:
	adq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ly = an
	D7 = adq
	goto wg
v7:
	fH = an << 2
	goto v8
v9:
	lx = -1
	goto wa
wb:
	fI = 25542640
	goto wd
we:
	m.StepsLeft = d - 1
	Fn1062(m, fJ)
	a = m.M
	d = m.StepsLeft
	adr = *(*int32)(unsafe.Add(a, uint32(c)+80))
	D6 = adr
	goto wf
wh:
	lz = adt
	goto wi
wj:
	Eb = adu
	goto wk
wl:
	bx = adw
	goto wm
wn:
	adx = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if lA&2 != 0 {
		goto Es
	}
	Ee = adx
Et:
	Ef = 0
	if Ef < bx {
		goto Eu
	}
	Eg = Ef
Ev:
	m.StepsLeft = d - 1
	ady = Fn8749(m, Ec, Ee, bx>>31&bx, Eg)
	a = m.M
	d = m.StepsLeft
	goto wo
Es:
	Ee = b + 6
	goto Et
Eu:
	Eg = bx
	goto Ev
wp:
	adL = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lD = ao
	Ep = adL
	goto wz
wq:
	fL = ao << 2
	goto wr
ws:
	lC = -1
	goto wt
wu:
	fM = 25542640
	goto ww
wx:
	m.StepsLeft = d - 1
	Fn1062(m, fN)
	a = m.M
	d = m.StepsLeft
	adM = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Eo = adM
	goto wy
wA:
	lE = adO
	goto wB
wC:
	Et = adP
	goto wD
wE:
	by = adR
	goto wF
wG:
	adS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if lF&2 != 0 {
		goto Ew
	}
	Ew = adS
Ex:
	Ex = 0
	if Ex < by {
		goto Ey
	}
	Ey = Ex
Ez:
	m.StepsLeft = d - 1
	adT = Fn8749(m, Eu, Ew, by>>31&by, Ey)
	a = m.M
	d = m.StepsLeft
	goto wH
Ew:
	Ew = b + 6
	goto Ex
Ey:
	Ey = by
	goto Ez
wI:
	ad6 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lI = ap
	EH = ad6
	goto wS
wJ:
	fP = ap << 2
	goto wK
wL:
	lH = -1
	goto wM
wN:
	fQ = 25542640
	goto wP
wQ:
	m.StepsLeft = d - 1
	Fn1062(m, fR)
	a = m.M
	d = m.StepsLeft
	ad7 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	EG = ad7
	goto wR
wT:
	lJ = ad9
	goto wU
wV:
	EL = aea
	goto wW
wX:
	bz = aec
	goto wY
wZ:
	aed = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if lK&2 != 0 {
		goto EA
	}
	EO = aed
EB:
	EP = 0
	if EP < bz {
		goto EC
	}
	EQ = EP
ED:
	m.StepsLeft = d - 1
	aee = Fn8749(m, EM, EO, bz>>31&bz, EQ)
	a = m.M
	d = m.StepsLeft
	goto w0
EA:
	EO = b + 6
	goto EB
EC:
	EQ = bz
	goto ED
w1:
	aeq = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lN = aq
	E0 = aeq
	goto xb
w2:
	fT = aq << 2
	goto w3
w4:
	lM = -1
	goto w5
w6:
	fU = 25542640
	goto w8
w9:
	m.StepsLeft = d - 1
	Fn1062(m, fV)
	a = m.M
	d = m.StepsLeft
	aer = *(*int32)(unsafe.Add(a, uint32(c)+80))
	EZ = aer
	goto xa
xc:
	lO = aet
	goto xd
xe:
	E4 = aeu
	goto xf
xg:
	bA = aew
	goto xh
xi:
	aex = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if lP&2 != 0 {
		goto EE
	}
	E7 = aex
EF:
	E8 = 0
	if E8 < bA {
		goto EG
	}
	E9 = E8
EH:
	m.StepsLeft = d - 1
	aey = Fn8749(m, E5, E7, bA>>31&bA, E9)
	a = m.M
	d = m.StepsLeft
	goto xj
EE:
	E7 = b + 6
	goto EF
EG:
	E9 = bA
	goto EH
xk:
	aeK = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lS = ar
	Fj = aeK
	goto xu
xl:
	fX = ar << 2
	goto xm
xn:
	lR = -1
	goto xo
xp:
	fY = 25542640
	goto xr
xs:
	m.StepsLeft = d - 1
	Fn1062(m, fZ)
	a = m.M
	d = m.StepsLeft
	aeL = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Fi = aeL
	goto xt
xv:
	lT = aeN
	goto xw
xx:
	Fn = aeO
	goto xy
xz:
	bB = aeQ
	goto xA
xB:
	aeR = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if lU&2 != 0 {
		goto EI
	}
	Fq = aeR
EJ:
	Fr = 0
	if Fr < bB {
		goto EK
	}
	Fs = Fr
EL:
	m.StepsLeft = d - 1
	aeS = Fn8749(m, Fo, Fq, bB>>31&bB, Fs)
	a = m.M
	d = m.StepsLeft
	goto xC
EI:
	Fq = b + 6
	goto EJ
EK:
	Fs = bB
	goto EL
xD:
	ae4 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	lX = as
	FC = ae4
	goto xN
xE:
	f1 = as << 2
	goto xF
xG:
	lW = -1
	goto xH
xI:
	f2 = 25542640
	goto xK
xL:
	m.StepsLeft = d - 1
	Fn1062(m, f3)
	a = m.M
	d = m.StepsLeft
	ae5 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	FB = ae5
	goto xM
xO:
	lY = ae7
	goto xP
xQ:
	FG = ae8
	goto xR
xS:
	bC = afa
	goto xT
xU:
	afb = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if lZ&2 != 0 {
		goto EM
	}
	FJ = afb
EN:
	FK = 0
	if FK < bC {
		goto EO
	}
	FL = FK
EP:
	m.StepsLeft = d - 1
	afc = Fn8749(m, FH, FJ, bC>>31&bC, FL)
	a = m.M
	d = m.StepsLeft
	goto xV
EM:
	FJ = b + 6
	goto EN
EO:
	FL = bC
	goto EP
xW:
	afo = *(*int32)(unsafe.Add(a, uint32(c)+72))
	l3 = at
	FV = afo
	goto x6
xX:
	f5 = at << 2
	goto xY
xZ:
	l2 = -1
	goto x0
x1:
	f6 = 25542640
	goto x3
x4:
	m.StepsLeft = d - 1
	Fn1062(m, f7)
	a = m.M
	d = m.StepsLeft
	afp = *(*int32)(unsafe.Add(a, uint32(c)+80))
	FU = afp
	goto x5
x7:
	l4 = afr
	goto x8
x9:
	FZ = afs
	goto ya
yb:
	bD = afu
	goto yc
yd:
	afv = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if l5&2 != 0 {
		goto EQ
	}
	F2 = afv
ER:
	F3 = 0
	if F3 < bD {
		goto ES
	}
	F4 = F3
ET:
	m.StepsLeft = d - 1
	afw = Fn8749(m, F0, F2, bD>>31&bD, F4)
	a = m.M
	d = m.StepsLeft
	goto ye
EQ:
	F2 = b + 6
	goto ER
ES:
	F4 = bD
	goto ET
yf:
	afI = *(*int32)(unsafe.Add(a, uint32(c)+72))
	l8 = au
	Ge = afI
	goto yp
yg:
	f9 = au << 2
	goto yh
yi:
	l7 = -1
	goto yj
yk:
	ga = 25542640
	goto ym
yn:
	m.StepsLeft = d - 1
	Fn1062(m, gb)
	a = m.M
	d = m.StepsLeft
	afJ = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Gd = afJ
	goto yo
yq:
	l9 = afL
	goto yr
ys:
	Gi = afM
	goto yt
yu:
	bE = afO
	goto yv
yw:
	afP = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if ma&2 != 0 {
		goto EU
	}
	Gl = afP
EV:
	Gm = 0
	if Gm < bE {
		goto EW
	}
	Gn = Gm
EX:
	m.StepsLeft = d - 1
	afQ = Fn8749(m, Gj, Gl, bE>>31&bE, Gn)
	a = m.M
	d = m.StepsLeft
	goto yx
EU:
	Gl = b + 6
	goto EV
EW:
	Gn = bE
	goto EX
yy:
	af2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	md = av
	Gx = af2
	goto yI
yz:
	gd = av << 2
	goto yA
yB:
	mc = -1
	goto yC
yD:
	ge = 25542640
	goto yF
yG:
	m.StepsLeft = d - 1
	Fn1062(m, gf)
	a = m.M
	d = m.StepsLeft
	af3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Gw = af3
	goto yH
yJ:
	me = af5
	goto yK
yL:
	GB = af6
	goto yM
yN:
	bF = af8
	goto yO
yP:
	af9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if mf&2 != 0 {
		goto EY
	}
	GE = af9
EZ:
	GF = 0
	if GF < bF {
		goto E0
	}
	GG = GF
E1:
	m.StepsLeft = d - 1
	aga = Fn8749(m, GC, GE, bF>>31&bF, GG)
	a = m.M
	d = m.StepsLeft
	goto yQ
EY:
	GE = b + 6
	goto EZ
E0:
	GG = bF
	goto E1
yR:
	agn = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mi = aw
	GP = agn
	goto y1
yS:
	gh = aw << 2
	goto yT
yU:
	mh = -1
	goto yV
yW:
	gi = 25542640
	goto yY
yZ:
	m.StepsLeft = d - 1
	Fn1062(m, gj)
	a = m.M
	d = m.StepsLeft
	ago = *(*int32)(unsafe.Add(a, uint32(c)+80))
	GO = ago
	goto y0
y2:
	mj = agq
	goto y3
y4:
	GT = agr
	goto y5
y6:
	bG = agt
	goto y7
y8:
	agu = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if mk&2 != 0 {
		goto E2
	}
	GW = agu
E3:
	GX = 0
	if GX < bG {
		goto E4
	}
	GY = GX
E5:
	m.StepsLeft = d - 1
	agv = Fn8749(m, GU, GW, bG>>31&bG, GY)
	a = m.M
	d = m.StepsLeft
	goto y9
E2:
	GW = b + 6
	goto E3
E4:
	GY = bG
	goto E5
za:
	agH = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mn = ax
	G9 = agH
	goto zk
zb:
	gl = ax << 2
	goto zc
zd:
	mm = -1
	goto ze
zf:
	gm = 25542640
	goto zh
zi:
	m.StepsLeft = d - 1
	Fn1062(m, gn)
	a = m.M
	d = m.StepsLeft
	agI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	G8 = agI
	goto zj
zl:
	mo = agK
	goto zm
zn:
	Hd = agL
	goto zo
zp:
	bH = agN
	goto zq
zr:
	agO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if mp&2 != 0 {
		goto E6
	}
	Hg = agO
E7:
	Hh = 0
	if Hh < bH {
		goto E8
	}
	Hi = Hh
E9:
	m.StepsLeft = d - 1
	agP = Fn8749(m, He, Hg, bH>>31&bH, Hi)
	a = m.M
	d = m.StepsLeft
	goto zs
E6:
	Hg = b + 6
	goto E7
E8:
	Hi = bH
	goto E9
zt:
	ag2 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	ms = ay
	Hr = ag2
	goto zD
zu:
	gq = ay << 2
	goto zv
zw:
	mr = -1
	goto zx
zy:
	gr = 25542640
	goto zA
zB:
	m.StepsLeft = d - 1
	Fn1062(m, gs)
	a = m.M
	d = m.StepsLeft
	ag3 = *(*int32)(unsafe.Add(a, uint32(c)+80))
	Hq = ag3
	goto zC
zE:
	mt = ag5
	goto zF
zG:
	Hv = ag6
	goto zH
zI:
	bI = ag8
	goto zJ
zK:
	ag9 = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if mu&2 != 0 {
		goto Fa
	}
	Hy = ag9
Fb:
	Hz = 0
	if Hz < bI {
		goto Fc
	}
	HA = Hz
Fd:
	m.StepsLeft = d - 1
	aha = Fn8749(m, Hw, Hy, bI>>31&bI, HA)
	a = m.M
	d = m.StepsLeft
	goto zL
Fa:
	Hy = b + 6
	goto Fb
Fc:
	HA = bI
	goto Fd
zM:
	ahm = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mx = az
	HK = ahm
	goto zW
zN:
	gu = az << 2
	goto zO
zP:
	mw = -1
	goto zQ
zR:
	gv = 25542640
	goto zT
zU:
	m.StepsLeft = d - 1
	Fn1062(m, gw)
	a = m.M
	d = m.StepsLeft
	ahn = *(*int32)(unsafe.Add(a, uint32(c)+80))
	HJ = ahn
	goto zV
zX:
	my = ahp
	goto zY
zZ:
	HO = ahq
	goto z0
z1:
	bJ = ahs
	goto z2
z3:
	aht = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if mz&2 != 0 {
		goto Fe
	}
	HR = aht
Ff:
	HS = 0
	if HS < bJ {
		goto Fg
	}
	HT = HS
Fh:
	m.StepsLeft = d - 1
	ahu = Fn8749(m, HP, HR, bJ>>31&bJ, HT)
	a = m.M
	d = m.StepsLeft
	goto z4
Fe:
	HR = b + 6
	goto Ff
Fg:
	HT = bJ
	goto Fh
z5:
	ahH = *(*int32)(unsafe.Add(a, uint32(c)+72))
	mC = aA
	H2 = ahH
	goto Af
z6:
	gy = aA << 2
	goto z7
z8:
	mB = -1
	goto z9
Aa:
	gz = 25542640
	goto Ac
Ad:
	m.StepsLeft = d - 1
	Fn1062(m, gA)
	a = m.M
	d = m.StepsLeft
	ahI = *(*int32)(unsafe.Add(a, uint32(c)+80))
	H1 = ahI
	goto Ae
Ag:
	mD = ahK
	goto Ah
Ai:
	H6 = ahL
	goto Aj
Ak:
	bK = ahN
	goto Al
Am:
	ahO = *(*int32)(unsafe.Add(a, uint32(b)+16))
	if mE&2 != 0 {
		goto Fi
	}
	H9 = ahO
Fj:
	Ia = 0
	if Ia < bK {
		goto Fk
	}
	Ib = Ia
Fl:
	m.StepsLeft = d - 1
	ahP = Fn8749(m, H7, H9, bK>>31&bK, Ib)
	a = m.M
	d = m.StepsLeft
	goto An
Fi:
	H9 = b + 6
	goto Fj
Fk:
	Ib = bK
	goto Fl
Ao:
	Ih = ah1
	goto Ap
ec:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 1
	gH = e + 16
	*(*int32)(unsafe.Add(a, uint32(gH))) = 25837860
	aiA = int32(*(*uint8)(unsafe.Add(a, uint32(gH)+4)))
	if aiA&4 == 0 {
		goto bH
	}
	aiB = *(*int32)(unsafe.Add(a, uint32(gH)+16))
	I5 = aiB - 4
	aiC = *(*int32)(unsafe.Add(a, uint32(I5)))
	I6 = aiC - 1
	*(*int32)(unsafe.Add(a, uint32(I5))) = I6
	if I6 != 0 {
		goto bH
	}
	aiD = *(*int32)(unsafe.Add(a, uint32(gH)+16))
	I7 = aiD - 4
	if I7 == 25542640 {
		goto bH
	}
	m.StepsLeft = d - 1
	Fn1062(m, I7)
	a = m.M
	d = m.StepsLeft
bH:
	gI = e + 80
	*(*int32)(unsafe.Add(a, uint32(gI))) = 25837860
	aiE = int32(*(*uint8)(unsafe.Add(a, uint32(gI)+4)))
	if aiE&4 == 0 {
		goto bI
	}
	aiF = *(*int32)(unsafe.Add(a, uint32(gI)+16))
	I8 = aiF - 4
	aiG = *(*int32)(unsafe.Add(a, uint32(I8)))
	I9 = aiG - 1
	*(*int32)(unsafe.Add(a, uint32(I8))) = I9
	if I9 != 0 {
		goto bI
	}
	aiH = *(*int32)(unsafe.Add(a, uint32(gI)+16))
	Ja = aiH - 4
	if Ja == 25542640 {
		goto bI
	}
	m.StepsLeft = d - 1
	Fn1062(m, Ja)
	a = m.M
	d = m.StepsLeft
bI:
	goto a
Aq:
	Ii = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if Ii == 0 {
		goto Fm
	}
	ah2 = int32(*(*uint8)(unsafe.Add(a, uint32(c)+12)))
	if ah2&1 != 0 {
		goto Fn
	}
	ah3 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	Ij = 8
	bL = c + Ij
	Ik = 0
	m.StepsLeft = d - 1
	Fn8607(m, ah3, Ii, Ij, 5739, bL, Ik, l0)
	a = m.M
	d = m.StepsLeft
	ah4 = *(*int32)(unsafe.Add(a, uint32(l0)))
	if Ik < ah4 {
		goto a
	}
	ah5 = *(*int32)(unsafe.Add(a, uint32(c)+72))
	gB = *(*int32)(unsafe.Add(a, uint32(ah5)))
	ah6 = *(*int32)(unsafe.Add(a, uint32(bL)+8))
	bO = int32(*(*int16)(unsafe.Add(a, uint32(bL)+4)))
	if bO < 0 {
		goto Fo
	}
	bP = bO >> 5
Fp:
	if uint32(gB) < uint32(bP) {
		goto Fq
	}
	mG = 65535
Fr:
	bQ = e + 80
	ah9 = m.G0
	Im = gB + 1
	if Im < bP {
		goto Fs
	}
	In = bP
Ft:
	if -1 <= gB {
		goto Fu
	}
	gC = 0
Fv:
	if bO&17 == 0 {
		goto Fw
	}
Fx:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 25837860
	Ir = e + 84
	Is = bL + gC<<1 + 6
Fy:
	aia = 1
	*(*uint16)(unsafe.Add(a, uint32(Ir))) = uint16(aia)
	It = 0
	Iv = Is
	Iw = It
	Ix = It
Fz:
	*(*int32)(unsafe.Add(a, uint32(bQ)+12)) = Ix
	*(*int32)(unsafe.Add(a, uint32(bQ)+16)) = Iw
	*(*int32)(unsafe.Add(a, uint32(ah9-16)+12)) = Iv
	aib = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if 2 <= aib {
		goto FA
	}
FB:
	gF = e + 80
	*(*int32)(unsafe.Add(a, uint32(gF))) = 25837860
	air = int32(*(*uint8)(unsafe.Add(a, uint32(gF)+4)))
	if air&4 == 0 {
		goto bJ
	}
	ais = *(*int32)(unsafe.Add(a, uint32(gF)+16))
	IX = ais - 4
	ait = *(*int32)(unsafe.Add(a, uint32(IX)))
	IY = ait - 1
	*(*int32)(unsafe.Add(a, uint32(IX))) = IY
	if IY != 0 {
		goto bJ
	}
	aiu = *(*int32)(unsafe.Add(a, uint32(gF)+16))
	IZ = aiu - 4
	if IZ == 25542640 {
		goto bJ
	}
	m.StepsLeft = d - 1
	Fn1062(m, IZ)
	a = m.M
	d = m.StepsLeft
bJ:
	goto Ar
Fm:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 8
	goto a
Fn:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	goto a
Fo:
	bP = ah6
	goto Fp
Fq:
	ah7 = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if bO&2 != 0 {
		goto FC
	}
	Il = ah7
FD:
	ah8 = int32(*(*uint16)(unsafe.Add(a, uint32(gB<<1+Il))))
	mG = ah8
	goto Fr
FC:
	Il = c + 14
	goto FD
Fs:
	In = Im
	goto Ft
Fu:
	gC = In
	goto Fv
FE:
	if mG < mI {
		goto FF
	}
	bR = mI
FG:
	if uint32(bR) <= 1023 {
		goto FH
	}
	*(*int32)(unsafe.Add(a, uint32(bQ)+8)) = bR
	Iu = 65512
FI:
	*(*uint16)(unsafe.Add(a, uint32(Iq))) = uint16(Iu)
	Iv = mH
	Iw = mH
	Ix = bR
	goto Fz
ed:
	*(*int32)(unsafe.Add(a, uint32(bQ))) = 25837860
	Iq = e + 84
	mH = Ip + gC<<1
	mI = bP - gC
	if 0 <= mI {
		goto FE
	}
	Ir = Iq
	Is = mH
	goto Fy
Fw:
	if bO&2 != 0 {
		goto FJ
	}
	Io = *(*int32)(unsafe.Add(a, uint32(bL)+16))
	if Io != 0 {
		Ip = Io
		goto ed
	}
	goto Fx
FJ:
	Ip = c + 14
	goto ed
FF:
	bR = mG
	goto FG
FH:
	Iu = bR<<5 | 8
	goto FI
FA:
	mJ = c + 14
	mK = 8
	Iy = 1
FK:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	aic = *(*int32)(unsafe.Add(a, uint32(c)+72))
	gD = *(*int32)(unsafe.Add(a, uint32(aic+mK)))
	aid = *(*int32)(unsafe.Add(a, uint32(c)+16))
	bS = int32(*(*int16)(unsafe.Add(a, uint32(c)+12)))
	if bS < 0 {
		goto FL
	}
	bT = bS >> 5
FM:
	if uint32(gD) < uint32(bT) {
		goto FN
	}
	mL = 65535
FO:
	IA = gD + 1
	if IA < bT {
		goto FP
	}
	IB = bT
FQ:
	if -1 <= gD {
		goto FR
	}
	gE = 0
FS:
	if bS&17 == 0 {
		goto FT
	}
FU:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25837860
	ID = 1
	IE = 0
	mO = mJ + gE<<(uint(ID)%32)
	mP = IE
	mQ = IE
	mR = ID
ee:
	*(*int32)(unsafe.Add(a, uint32(e)+32)) = mQ
	*(*uint16)(unsafe.Add(a, uint32(e)+20)) = uint16(mR)
	*(*int32)(unsafe.Add(a, uint32(e)+28)) = mP
	*(*int32)(unsafe.Add(a, uint32(e)+12)) = mO
	IJ = int32(*(*uint16)(unsafe.Add(a, uint32(e)+84)))
	if IJ&1 != 0 {
		goto FV
	}
	IK = int32(*(*uint16)(unsafe.Add(a, uint32(e)+20)))
	if IK&1 != 0 {
		goto bK
	}
	aih = *(*int32)(unsafe.Add(a, uint32(e)+88))
	mS = base.I32_extend16_s(IJ)
	if mS < 0 {
		goto FW
	}
	mT = mS >> 5
FX:
	aii = *(*int32)(unsafe.Add(a, uint32(e)+24))
	mU = base.I32_extend16_s(IK)
	if mU < 0 {
		goto FY
	}
	IL = mU >> 5
FZ:
	if mT != IL {
		goto bK
	}
	aij = *(*int32)(unsafe.Add(a, uint32(e)+96))
	if mS&2 != 0 {
		goto F0
	}
	IM = aij
F1:
	aik = *(*int32)(unsafe.Add(a, uint32(e)+32))
	if mU&2 != 0 {
		goto F2
	}
	IN = aik
F3:
	IO = mT << 1
	mV = 0
	if IO == mV {
		mZ = mV
		goto ef
	}
	mW = IM
	mX = IN
	IP = IO
F4:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	IQ = int32(*(*uint8)(unsafe.Add(a, uint32(mW))))
	IR = int32(*(*uint8)(unsafe.Add(a, uint32(mX))))
	if IQ == IR {
		goto F5
	}
	mZ = IQ - IR
ef:
	if mZ == 0 {
		goto ec
	}
bK:
	m.StepsLeft = d - 1
	ail = Fn8750(m, e+80, e+16, 1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25837860
	aim = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if aim&4 == 0 {
		goto bL
	}
	ain = *(*int32)(unsafe.Add(a, uint32(e)+32))
	IT = ain - 4
	aio = *(*int32)(unsafe.Add(a, uint32(IT)))
	IU = aio - 1
	*(*int32)(unsafe.Add(a, uint32(IT))) = IU
	if IU != 0 {
		goto bL
	}
	aip = *(*int32)(unsafe.Add(a, uint32(e)+32))
	IV = aip - 4
	if IV == 25542640 {
		goto bL
	}
	m.StepsLeft = d - 1
	Fn1062(m, IV)
	a = m.M
	d = m.StepsLeft
bL:
	IW = Iy + 1
	aiq = *(*int32)(unsafe.Add(a, uint32(c)+80))
	if IW < aiq {
		mK = mK + 8
		Iy = IW
		goto FK
	}
	goto FB
FL:
	bT = aid
	goto FM
FN:
	aie = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if bS&2 != 0 {
		goto F6
	}
	Iz = aie
F7:
	aif = int32(*(*uint16)(unsafe.Add(a, uint32(gD<<1+Iz))))
	mL = aif
	goto FO
F6:
	Iz = mJ
	goto F7
FP:
	IB = IA
	goto FQ
FR:
	gE = IB
	goto FS
eg:
	*(*int32)(unsafe.Add(a, uint32(e)+16)) = 25837860
	IG = 1
	mM = IF + gE<<(uint(IG)%32)
	IH = 0
	mN = bT - gE
	if mN < IH {
		goto F8
	}
	if mL < mN {
		goto F9
	}
	bU = mN
Ga:
	if uint32(bU) <= 1023 {
		goto Gb
	}
	*(*int32)(unsafe.Add(a, uint32(e)+24)) = bU
	II = 65512
Gc:
	mO = mM
	mP = bU
	mQ = mM
	mR = II
	goto ee
FT:
	if bS&2 != 0 {
		IF = mJ
		goto eg
	}
	IC = *(*int32)(unsafe.Add(a, uint32(c)+24))
	if IC != 0 {
		IF = IC
		goto eg
	}
	goto FU
F8:
	mO = mM
	mP = 0
	mQ = IH
	mR = IG
	goto ee
F9:
	bU = mL
	goto Ga
Gb:
	II = bU<<5 | 8
	goto Gc
FV:
	aig = int32(*(*uint8)(unsafe.Add(a, uint32(e)+20)))
	if aig&1 == 0 {
		goto bK
	}
	goto ec
FW:
	mT = aih
	goto FX
FY:
	IL = aii
	goto FZ
F0:
	IM = e + 86
	goto F1
F2:
	IN = e + 22
	goto F3
F5:
	mY = 1
	IS = IP - mY
	if IS != 0 {
		mW = mW + mY
		mX = mX + mY
		IP = IS
		goto F4
	}
	mZ = mV
	goto ef
As:
	I1 = m0
	goto At
Au:
	gG = m0
	goto Av
Aw:
	I2 = *(*int32)(unsafe.Add(a, uint32(c)+84))
	if I2 != 25542640 {
		goto Gd
	}
Ge:
	m.StepsLeft = d - 1
	I3 = Fn1061(m, gG<<1)
	a = m.M
	d = m.StepsLeft
	*(*int32)(unsafe.Add(a, uint32(c)+84)) = I3
	if I3 == 0 {
		goto Gf
	}
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = gG
	goto Ax
Gd:
	m.StepsLeft = d - 1
	Fn1062(m, I2)
	a = m.M
	d = m.StepsLeft
	goto Ge
Gf:
	*(*int32)(unsafe.Add(a, uint32(l0))) = 7
	*(*int32)(unsafe.Add(a, uint32(c)+88)) = 0
	goto a
Ay:
	aiJ = *(*int32)(unsafe.Add(a, uint32(c)+84))
	aiK = *(*int32)(unsafe.Add(a, uint32(c)+88))
	bM = *(*int32)(unsafe.Add(a, uint32(c)+92))
	Jb = aiJ + (aiK-bM)<<1
	*(*int32)(unsafe.Add(a, uint32(bN)+12)) = Jb
	gJ = int32(*(*uint16)(unsafe.Add(a, uint32(b)+4)))
	if gJ&16 == 0 {
		goto Gg
	}
bM:
	*(*int32)(unsafe.Add(a, uint32(bN)+8)) = Jb
	goto Az
Gg:
	gK = *(*int32)(unsafe.Add(a, uint32(bN+12)))
	if gK == 0 {
		goto Gh
	}
	Jf = -1
	Jg = base.B2i32(bM == Jf)
	if Jg&1|base.B2i32(bM < Jf) == 0 {
		goto Gi
	}
Gj:
	if gJ&4 == 0 {
		goto bN
	}
	aiQ = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Jh = aiQ - 4
	aiR = *(*int32)(unsafe.Add(a, uint32(Jh)))
	Ji = aiR - 1
	*(*int32)(unsafe.Add(a, uint32(Jh))) = Ji
	if Ji != 0 {
		goto bN
	}
	aiS = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Jj = aiS - 4
	if Jj == 25542640 {
		goto bN
	}
	m.StepsLeft = d - 1
	Fn1062(m, Jj)
	a = m.M
	d = m.StepsLeft
bN:
	aiT = 1
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aiT)
	*(*int64)(unsafe.Add(a, uint32(b)+12)) = 0
	goto bM
Gh:
	if gJ&4 == 0 {
		goto bO
	}
	aiL = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Jc = aiL - 4
	aiM = *(*int32)(unsafe.Add(a, uint32(Jc)))
	Jd = aiM - 1
	*(*int32)(unsafe.Add(a, uint32(Jc))) = Jd
	if Jd != 0 {
		goto bO
	}
	aiN = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Je = aiN - 4
	if Je == 25542640 {
		goto bO
	}
	m.StepsLeft = d - 1
	Fn1062(m, Je)
	a = m.M
	d = m.StepsLeft
bO:
	aiO = 2
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(aiO)
	goto bM
eh:
	if gJ&4 == 0 {
		goto bP
	}
	aiU = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Jk = aiU - 4
	aiV = *(*int32)(unsafe.Add(a, uint32(Jk)))
	Jl = aiV - 1
	*(*int32)(unsafe.Add(a, uint32(Jk))) = Jl
	if Jl != 0 {
		goto bP
	}
	aiW = *(*int32)(unsafe.Add(a, uint32(b)+16))
	Jm = aiW - 4
	if Jm == 25542640 {
		goto bP
	}
	m.StepsLeft = d - 1
	Fn1062(m, Jm)
	a = m.M
	d = m.StepsLeft
bP:
	if bM == -1 {
		goto Gk
	}
	bV = bM
Gl:
	if bV <= 1023 {
		goto Gm
	}
	*(*int32)(unsafe.Add(a, uint32(b)+8)) = bV
	Jo = 65512
Gn:
	*(*int32)(unsafe.Add(a, uint32(b)+16)) = gK
	*(*uint16)(unsafe.Add(a, uint32(b)+4)) = uint16(Jo)
	*(*int32)(unsafe.Add(a, uint32(b)+12)) = bV + 0
	goto bM
Gi:
	if Jg|1 != 0 {
		goto eh
	}
	aiP = int32(*(*uint16)(unsafe.Add(a, uint32(gK+bM<<1))))
	if aiP == 0 {
		goto eh
	}
	goto Gj
Gk:
	m1 = 0
Go:
	d--
	if d < 0 {
		d = base.StepsOut(m, d)
	}
	Jn = m1 + 2
	aiX = int32(*(*uint16)(unsafe.Add(a, uint32(gK+m1))))
	if aiX != 0 {
		m1 = Jn
		goto Go
	}
	bV = (Jn - 2) >> 1
	goto Gl
Gm:
	Jo = bV<<5 | 8
	goto Gn
AA:
	Jp = aiZ
	goto AB
AC:
	m.StepsLeft = d - 1
	ai0 = Fn1061(m, gM)
	a = m.M
	d = m.StepsLeft
	m2 = ai0
	goto AD
AE:
	m.StepsLeft = d - 1
	Fn1062(m, m4)
	a = m.M
	d = m.StepsLeft
	goto AF
AG:
	m.StepsLeft = d - 1
	Fn1062(m, Ju)
	a = m.M
	d = m.StepsLeft
	goto AH
}
